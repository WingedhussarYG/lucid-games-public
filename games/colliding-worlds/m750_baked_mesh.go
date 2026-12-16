package main

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/binary"
	"io"
	"math"
	"os"
	"sync"
)

// Baked unit models. The unit shapes come from the v2 concept meshes: an offline tool turns the
// concept generator's output into one compact pack per faction (web/game/meshes/u_<faction>.cwm),
// and the game swaps them in for the older code-built models. A pack is fetched the first time one
// of its units is drawn; until it arrives (or if it is missing) the code-built model is used.
//
// The baked mesh is fitted to the bounds of the code-built model it replaces, so sizes, selection
// rings, flight heights and muzzle positions stay where they were.
//
// Concept axes: +X forward, +Y left, +Z up; origin at the footprint centre on the ground.

//go:embed assets/baked-index.bin
var bakedIndexBin []byte // u32 count, then (u32 unitID, u8 pack) sorted by id; u8 packs, then (u8 len, name)

var bakedOff = os.Getenv("CW_BAKED_OFF") != ""

type bakedColor struct {
	c     RGB
	glow  bool
	class uint8
	team  float64
}

type bakedGroup struct {
	kind  uint8 // 0 static, 1 leg, 2 wing
	phase float64
	pivot V3
}

type bakedSub struct {
	group, color uint8
	smooth       bool
	v            []uint16 // xyz quantised in the unit's bounds
	t            []uint16
}

type bakedUnit struct {
	lo, size   V3
	stationary bool
	living     bool
	colors     []bakedColor
	groups     []bakedGroup
	subs       []bakedSub
	dinosaur   *kkrRig
}

type bakedPack struct {
	state int // 1 loading, 2 loaded, 3 failed
	units map[int]*bakedUnit
}

type bakedFit struct {
	lo, hi V3
	own    bool
}

var (
	bakedMu     sync.Mutex
	bakedPackOf map[int]string
	bakedPacks  = map[string]*bakedPack{}
	bakedGen    int // bumped whenever a pack arrives; the renderer then rebuilds its unit sprites
	bakedFits   = map[int]bakedFit{}
)

// bakedCodeDrawn: factions whose units are drawn in code only, so their pack is neither listed nor
// fetched (세르니아 연방 since the 2026-12-12 remodel, m760_public_sernia.go; its old pack was
// still downloaded for nothing whenever a Sernian player was in the game).
var bakedCodeDrawn = map[string]bool{"synod": true}

func bakedIndexLoad() {
	if bakedPackOf != nil {
		return
	}
	bakedPackOf = map[int]string{}
	b := bakedIndexBin
	if len(b) < 4 {
		return
	}
	n := int(binary.LittleEndian.Uint32(b))
	p := 4 + n*5
	if len(b) < p+1 {
		return
	}
	np := int(b[p])
	p++
	names := make([]string, 0, np)
	for i := 0; i < np && p < len(b); i++ {
		l := int(b[p])
		if p+1+l > len(b) {
			return
		}
		names = append(names, string(b[p+1:p+1+l]))
		p += 1 + l
	}
	for i := 0; i < n; i++ {
		o := 4 + i*5
		if k := int(b[o+4]); k < len(names) && !bakedCodeDrawn[names[k]] {
			bakedPackOf[int(binary.LittleEndian.Uint32(b[o:]))] = names[k]
		}
	}
}

// bakedRequest starts loading a faction's pack (no-op when it is known already).
func bakedRequest(pack string) {
	if bakedOff || pack == "" {
		return
	}
	bakedMu.Lock()
	if bakedPacks[pack] != nil {
		bakedMu.Unlock()
		return
	}
	bakedPacks[pack] = &bakedPack{state: 1}
	bakedMu.Unlock()
	bakedFetch(pack, func(raw []byte) {
		units := bakedParse(raw)
		if pack == "kakaruku" {
			for id, u := range units {
				if kind, ok := kkrDinoKind(id); ok {
					kkrBindRig(u, kind)
				}
			}
		}
		bakedMu.Lock()
		if units == nil {
			bakedPacks[pack].state = 3
		} else {
			bakedPacks[pack].units, bakedPacks[pack].state = units, 2
			bakedGen++
		}
		bakedMu.Unlock()
	})
}

// bakedLookup returns the baked model of a unit, or nil when there is none (yet).
func bakedLookup(id int) *bakedUnit {
	if bakedOff {
		return nil
	}
	bakedIndexLoad()
	pack, ok := bakedPackOf[id]
	if !ok {
		return nil
	}
	bakedMu.Lock()
	p := bakedPacks[pack]
	bakedMu.Unlock()
	if p == nil {
		bakedRequest(pack)
		bakedMu.Lock()
		p = bakedPacks[pack]
		bakedMu.Unlock()
	}
	if p == nil || p.state != 2 {
		return nil
	}
	return p.units[id]
}

func bakedParse(gz []byte) map[int]*bakedUnit {
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(zr, 64<<20))
	if err != nil || len(b) < 8 || string(b[:4]) != "CWM2" {
		return nil
	}
	le := binary.LittleEndian
	n := int(le.Uint32(b[4:]))
	if n < 0 || 8+12*n > len(b) {
		return nil
	}
	out := make(map[int]*bakedUnit, n)
	for i := 0; i < n; i++ {
		o := 8 + 12*i
		id, off, ln := int(le.Uint32(b[o:])), int(le.Uint32(b[o+4:])), int(le.Uint32(b[o+8:]))
		if off < 0 || ln < 0 || off+ln > len(b) {
			return nil
		}
		if u := bakedParseUnit(b[off : off+ln]); u != nil {
			out[id] = u
		}
	}
	return out
}

func bakedParseUnit(b []byte) (u *bakedUnit) {
	defer func() {
		if recover() != nil { // truncated blob: fall back to the code-built model
			u = nil
		}
	}()
	le := binary.LittleEndian
	f := func(o int) float64 { return float64(math.Float32frombits(le.Uint32(b[o:]))) }
	u = &bakedUnit{lo: v3(f(0), f(4), f(8)), size: v3(f(12), f(16), f(20))}
	p := 24
	u.stationary, u.living = b[p]&1 != 0, b[p]&2 != 0
	p++
	nc := int(b[p])
	p++
	for i := 0; i < nc; i++ {
		u.colors = append(u.colors, bakedColor{c: RGB{float64(b[p]) / 255, float64(b[p+1]) / 255, float64(b[p+2]) / 255},
			glow: b[p+3]&1 != 0, class: b[p+3] >> 1, team: float64(b[p+4]) / 255})
		p += 5
	}
	ng := int(b[p])
	p++
	q := func(o int, size, lo float64) float64 { return lo + float64(le.Uint16(b[o:]))/65535*size }
	for i := 0; i < ng; i++ {
		u.groups = append(u.groups, bakedGroup{kind: b[p], phase: float64(int8(b[p+1])),
			pivot: v3(q(p+2, u.size.X, u.lo.X), q(p+4, u.size.Y, u.lo.Y), q(p+6, u.size.Z, u.lo.Z))})
		p += 8
	}
	ns := int(le.Uint16(b[p:]))
	p += 2
	for i := 0; i < ns; i++ {
		s := bakedSub{group: b[p], color: b[p+1], smooth: b[p+2] != 0}
		nv, nt := int(le.Uint16(b[p+3:])), int(le.Uint16(b[p+5:]))
		p += 7
		if int(s.group) >= len(u.groups) || int(s.color) >= len(u.colors) {
			return nil
		}
		// vertices: per axis, zigzag deltas split into byte planes (low, high, bit 16), in first-use order
		s.v = make([]uint16, nv*3)
		for k := 0; k < 3; k++ {
			o, prev := p+k*nv*3, 0
			for j := 0; j < nv; j++ {
				z := int(b[o+j]) | int(b[o+nv+j])<<8 | int(b[o+2*nv+j]&1)<<16
				prev += (z >> 1) ^ -(z & 1)
				s.v[j*3+k] = uint16(prev)
			}
		}
		p += nv * 9
		// indices: varints of (high-water mark - index); 0 introduces the next new vertex
		end := p + 4 + int(le.Uint32(b[p:]))
		p += 4
		s.t = make([]uint16, nt*3)
		hwm := 0
		for j := range s.t {
			c, sh := 0, 0
			for {
				x := b[p]
				p++
				c |= int(x&127) << sh
				if x < 128 {
					break
				}
				sh += 7
			}
			if c == 0 {
				s.t[j] = uint16(hwm)
				hwm++
			} else {
				s.t[j] = uint16(hwm - c)
			}
			if int(s.t[j]) >= nv || c > hwm {
				return nil
			}
		}
		if p != end {
			return nil
		}
		u.subs = append(u.subs, s)
	}
	return u
}

var bakedMats = [16]Mat{MatPaint, MatMetal, MatPaint, MatPaint, MatFlat, MatFlat, MatGlass, MatCloth, MatPlank, MatFlat, MatSkin, MatCloth, MatChitin, MatFur, MatPaint, MatPaint}

func bakedBounds(m *Mesh) (lo, hi V3, ok bool) {
	lo, hi = v3(math.Inf(1), math.Inf(1), math.Inf(1)), v3(math.Inf(-1), math.Inf(-1), math.Inf(-1))
	for _, pt := range m.Parts {
		for i := range pt.F {
			for _, p := range pt.F[i].P {
				lo = v3(math.Min(lo.X, p.X), math.Min(lo.Y, p.Y), math.Min(lo.Z, p.Z))
				hi = v3(math.Max(hi.X, p.X), math.Max(hi.Y, p.Y), math.Max(hi.Z, p.Z))
				ok = true
			}
		}
	}
	return
}

// bakedFitFor: the bounds of the code-built model this unit used to have (idle pose), measured once.
func bakedFitFor(id int, old func() *Mesh) (bakedFit, bool) {
	bakedMu.Lock()
	ft, ok := bakedFits[id]
	bakedMu.Unlock()
	if ok {
		return ft, ft.hi.X > ft.lo.X
	}
	om := old()
	lo, hi, good := bakedBounds(om)
	if !good || hi.X-lo.X < 1e-6 || hi.Y-lo.Y < 1e-6 || hi.Z-lo.Z < 1e-6 {
		ft = bakedFit{}
	} else {
		ft = bakedFit{lo: lo, hi: hi, own: om.Own}
	}
	bakedMu.Lock()
	bakedFits[id] = ft
	bakedMu.Unlock()
	return ft, ft.hi.X > ft.lo.X
}

// bakedEmit writes the baked model into m, posed for the walk/attack frame in c and fitted to ft.
func bakedEmit(m *Mesh, u *bakedUnit, c *SFCtx, ft bakedFit) {
	od := ft.hi.Sub(ft.lo)
	// one uniform scale: the geometric mean of the three size ratios, kept inside the old footprint
	s := math.Cbrt(od.X / u.size.X * od.Y / u.size.Y * od.Z / u.size.Z)
	s = math.Min(s, 1.3*math.Min(od.X/u.size.X, math.Min(od.Y/u.size.Y, od.Z/u.size.Z))+1e-9)
	cx, cy := (ft.lo.X+ft.hi.X)/2, (ft.lo.Y+ft.hi.Y)/2
	bx, by := u.lo.X+u.size.X/2, u.lo.Y+u.size.Y/2
	lean, recoil := 0.0, 0.0
	if !u.stationary {
		if u.living {
			lean = c.Atk * 0.11
		} else {
			recoil = c.Atk * 0.035 * u.size.X
		}
	}
	sl, cl := math.Sin(lean), math.Cos(lean)
	m.ZBuf = true
	if u.dinosaur != nil {
		// Transform the sockets with the body. The soles stay in the ground plane.
		u.dinosaur.draw(m, c, func(p V3) V3 {
			x, z := p.X-bx, p.Z-u.lo.Z
			return v3(cx+s*(x*cl+z*sl), cy+s*(p.Y-by), ft.lo.Z+s*(-x*sl+z*cl))
		}, ft.lo.Z, s, cx-bx*s)
	}
	for i := range u.subs {
		sb := &u.subs[i]
		g := u.groups[sb.group]
		col := u.colors[sb.color]
		cc := col.c
		if !col.glow {
			cc = cc.Scale(0.86) // the renderer brightens textured materials; keep the concept's mid tones
		}
		if col.team > 0 {
			k := col.team
			if u.living && col.team < 0.9 && (col.class == 3 || col.class == 12) {
				k *= 0.35 // hide and scales keep the concept's colour; the player colour is only a tint
			}
			cc = cc.Mix(c.PC, k)
		}
		ang := 0.0
		if !u.stationary {
			switch g.kind {
			case 1:
				ang = g.phase * c.Walk * 0.42
			case 2:
				ang = g.phase * (c.Walk*0.34 + c.Atk*0.12)
			}
		}
		sa, ca := math.Sin(ang), math.Cos(ang)
		pts := make([]V3, len(sb.v)/3)
		for j := range pts {
			p := v3(u.lo.X+float64(sb.v[j*3])/65535*u.size.X, u.lo.Y+float64(sb.v[j*3+1])/65535*u.size.Y, u.lo.Z+float64(sb.v[j*3+2])/65535*u.size.Z)
			if ang != 0 {
				d := p.Sub(g.pivot)
				if g.kind == 1 { // swing about the hip, around the left-right axis
					p = g.pivot.Add(v3(d.X*ca+d.Z*sa, d.Y, -d.X*sa+d.Z*ca))
				} else { // flap about the wing root, around the front-back axis
					p = g.pivot.Add(v3(d.X, d.Y*ca-d.Z*sa, d.Y*sa+d.Z*ca))
				}
			}
			if lean != 0 {
				x, z := p.X-bx, p.Z-u.lo.Z
				p = v3(bx+x*cl+z*sl, p.Y, u.lo.Z-x*sl+z*cl)
			}
			p.X -= recoil
			pts[j] = v3(cx+(p.X-bx)*s, cy+(p.Y-by)*s, ft.lo.Z+(p.Z-u.lo.Z)*s)
		}
		pt := m.Begin(1)
		if !sb.smooth {
			pt.Crease = 0.94
		}
		m.SetMat(bakedMats[col.class&15])
		pt.F = make([]Face, 0, len(sb.t)/3)
		tri := make([]V3, len(sb.t)) // one backing array for all the triangles of this part
		for j := 0; j+2 < len(sb.t); j += 3 {
			tri[j], tri[j+1], tri[j+2] = pts[sb.t[j]], pts[sb.t[j+1]], pts[sb.t[j+2]]
			pt.F = append(pt.F, Face{P: tri[j : j+3 : j+3], C: cc, Alpha: 1, M: m.M, Glow: col.glow})
		}
	}
	m.Begin(1)
}
