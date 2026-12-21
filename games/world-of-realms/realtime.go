package main

import (
	"bytes"
	"math"
	"math/bits"
	"slices"
	"sync"
)

// Scratch data only. No tick, RNG, save or game-rule changes.
type realmSpatial struct {
	touched []int
	rows    []uint64
	stride  int
	marks   []uint32
	stamp   uint32
	busy    bool
	allies  [][]*Player
	sight   uint64
}

func (g *Game) beginGrid() {
	s := &g.fast
	n := (g.Map.W + 63) / 64
	if len(g.grid) != g.Map.W*g.Map.H || s.stride != n || len(s.rows) != n*g.Map.H {
		g.grid = make([][]int32, g.Map.W*g.Map.H)
		s.stride = n
		s.rows = make([]uint64, n*g.Map.H)
	} else {
		for _, i := range s.touched {
			g.grid[i] = g.grid[i][:0]
		}
		clear(s.rows)
	}
	s.touched = s.touched[:0]
	if g.nextID >= len(s.marks) && g.nextID < 1<<20 {
		s.marks = make([]uint32, max(256, (g.nextID+1)*2))
	}
}

func (g *Game) addGrid(x, y int, id int32) {
	i := g.Map.I(x, y)
	if len(g.grid[i]) == 0 {
		s := &g.fast
		s.touched = append(s.touched, i)
		s.rows[y*s.stride+x/64] |= 1 << uint(x&63)
	}
	g.grid[i] = append(g.grid[i], id)
}

// Same order as a row-major scan, including the first cell of a multi-cell
// building. A nested callback cannot overwrite the outer query's marks.
func (g *Game) near(x, y, r float64, f func(*Ent) bool) {
	x0, y0 := max(0, int(x-r)-1), max(0, int(y-r)-1)
	x1, y1 := min(g.Map.W-1, int(x+r)+1), min(g.Map.H-1, int(y+r)+1)
	s := &g.fast
	if x0 > x1 || y0 > y1 || len(s.rows) == 0 {
		return
	}
	var marks []uint32
	var stamp uint32
	if !s.busy {
		s.busy = true
		defer func() { s.busy = false }()
		s.stamp++
		if s.stamp == 0 {
			clear(s.marks)
			s.stamp = 1
		}
		marks, stamp = s.marks, s.stamp
	}
	var overflow map[int32]bool
	for ty := y0; ty <= y1; ty++ {
		for block := x0 / 64; block <= x1/64; block++ {
			mask := s.rows[ty*s.stride+block]
			if block == x0/64 {
				mask &= ^uint64(0) << uint(x0&63)
			}
			if block == x1/64 {
				mask &= ^uint64(0) >> uint(63-(x1&63))
			}
			for ; mask != 0; mask &= mask - 1 {
				tx := block*64 + bits.TrailingZeros64(mask)
				for _, id := range g.grid[g.Map.I(tx, ty)] {
					if uint(id) < uint(len(marks)) {
						if marks[id] == stamp {
							continue
						}
						marks[id] = stamp
					} else {
						if overflow == nil {
							overflow = map[int32]bool{}
						}
						if overflow[id] {
							continue
						}
						overflow[id] = true
					}
					if e := g.byID[int(id)]; e != nil && !e.Dead && f(e) {
						return
					}
				}
			}
		}
	}
}

// Re-evaluate diplomacy on every visibility pass. Keep the separate spy pass
// after this one so even asymmetric campaign treaties retain their meaning.
func (g *Game) prepareSight() {
	s := &g.fast
	s.sight++
	if len(s.allies) != len(g.P) {
		s.allies = make([][]*Player, len(g.P))
	}
	for j, p := range g.P {
		a := s.allies[j][:0]
		for _, q := range g.P {
			if q.ID != p.ID && (g.S.Campaign != nil && g.Allied(q.ID, p.ID) || g.S.Campaign == nil && q.Team == p.Team && p.Team != 0) {
				a = append(a, q)
			}
		}
		s.allies[j] = a
	}
}

type realmWear struct {
	x, y  float64
	size  int
	paved bool
}

type realmDrawWork struct {
	land      []Terrain
	buildings []realmWear
	items     []drawItem
	lastMap   []byte
	sight     uint64
	viewer    *Player
	meshes    map[sprKey]*Mesh
	meshBytes int
}

// Compare the exact inputs to the pavement pass, including a transition
// to an empty map, ownership changes and buildings relocated by scripts.
func (w *realmDrawWork) wearChanged(g *Game) bool {
	changed := false
	n := 0
	for _, e := range g.Ents {
		if e.T != EBuilding || e.Dead || isFieldK(e.BK) || wallFam(e.BK) != 0 {
			continue
		}
		b := realmWear{e.CX(), e.CY(), e.Size, paveK[e.BK] && e.Owner >= 0 && g.P[e.Owner].Age >= 2}
		if n == len(w.buildings) {
			w.buildings = append(w.buildings, b)
			changed = true
		} else if b != w.buildings[n] {
			w.buildings[n] = b
			changed = true
		}
		n++
	}
	changed = changed || n != len(w.buildings)
	w.buildings = w.buildings[:n]
	return changed
}

// A campaign can edit terrain without a notification. Retain a copy of
// the terrain IDs independently of the packed texture and of Game.dirty.
func (r *Renderer) changedMap(g *Game) bool {
	p := g.P[g.Human]
	w := &r.work
	landChanged := !slices.Equal(w.land, g.Map.T)
	wearChanged := w.wearChanged(g)
	sightChanged := g.dirty || p != w.viewer || g.fast.sight != w.sight
	if !landChanged && !wearChanged && !sightChanged {
		return false
	}
	if landChanged {
		w.land = append(w.land[:0], g.Map.T...)
		for i, t := range g.Map.T {
			r.mapPix[i*4] = byte(t)
		}
	}
	if wearChanged || w.viewer == nil {
		r.updateWear(g)
	}
	if sightChanged {
		r.updateFog(g)
	}
	g.dirty = false
	w.viewer, w.sight = p, g.fast.sight
	if bytes.Equal(w.lastMap, r.mapPix) {
		return false
	}
	w.lastMap = append(w.lastMap[:0], r.mapPix...)
	return true
}

// Only nature and ground-cover geometry is immutable across zoom buckets.
// Keep the complete world, habitat, pose, variant and seasonal key. Retain
// bounded geometry for this map alone. Pixel rasterization is still per zoom.
func (r *Renderer) modelForSprite(k sprKey, build func() *Mesh) *Mesh {
	if k.nature.zone == 0 {
		return build()
	}
	k.zb = 0
	w := &r.work
	if m := w.meshes[k]; m != nil {
		return m
	}
	m := build()
	if m == nil {
		return nil
	}
	size := 128 + cap(m.Parts)*8
	for _, p := range m.Parts {
		size += 64 + cap(p.F)*128
		for _, f := range p.F {
			size += cap(f.P)*24 + cap(f.VA)*8
		}
	}
	if size+w.meshBytes <= 24<<20 {
		if w.meshes == nil {
			w.meshes = make(map[sprKey]*Mesh)
		}
		w.meshes[k] = m
		w.meshBytes += size
	}
	return m
}

// Keep the original resolution and sample count. Scratch buffers are released
// after both WritePixels calls. The largest transient sprites are not retained.
var realmRasterPool sync.Pool

func takeRealmRaster(w, h int, eps float64) *swRaster {
	r, _ := realmRasterPool.Get().(*swRaster)
	n := w * h
	if r == nil || cap(r.z) < n {
		return newSWRaster(w, h, eps)
	}
	r.w, r.h, r.eps, r.decEps = w, h, eps, eps
	r.z, r.col, r.dep = r.z[:n], r.col[:4*n], r.dep[:4*n]
	clear(r.col)
	clear(r.dep)
	for i := range r.z {
		r.z[i] = float32(math.Inf(-1))
	}
	return r
}
func releaseRealmRaster(r *swRaster) {
	if cap(r.z) <= 2<<20 {
		realmRasterPool.Put(r)
	}
}
