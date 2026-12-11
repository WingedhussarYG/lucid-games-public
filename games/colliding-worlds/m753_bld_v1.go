package main

import (
	_ "embed"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Building design v1. The v1 building concepts keep each building's current form and add three
// kinds of structure on chosen faces of it:
//
//	A  a layered facade skin with a stepped plinth and upper course (growth layers and veins on grown buildings)
//	B  a roof layer, eave line and stiffening frame
//	C  roof plant: a pipe run on its own support frames
//
// assets/bld-v1.tsv lists, per faction / mode (rts or city) / kind, the face count of the mesh the
// concept was drawn from and the faces each structure sits on. Where the game's mesh still has that
// face count the listed faces are used; otherwise faces of the same sort are picked by size.
//
//	faction \t mode \t kind \t faces \t style(0 built, 1 grown, 2 keep as is) \t A faces \t B faces \t C faces
//
//go:embed assets/bld-v1.tsv
var bldV1TSV string

var bldV1Off = os.Getenv("CW_BLDV1_OFF") != ""

type bldV1Rec struct {
	faces, style int
	a, b, c      []int
}

var (
	bldV1Once sync.Once
	bldV1Tab  map[string]*bldV1Rec
	// bldV1Stat counts, for the audit sheet, how many buildings used the listed faces
	bldV1Stat [2]int
)

func bldV1Load() {
	bldV1Once.Do(func() {
		bldV1Tab = map[string]*bldV1Rec{}
		ints := func(s string) []int {
			var out []int
			for _, w := range strings.Split(s, ",") {
				if n, err := strconv.Atoi(w); err == nil {
					out = append(out, n)
				}
			}
			return out
		}
		for _, ln := range strings.Split(bldV1TSV, "\n") {
			f := strings.Split(ln, "\t")
			if len(f) < 8 {
				continue
			}
			r := &bldV1Rec{a: ints(f[5]), b: ints(f[6]), c: ints(f[7])}
			r.faces, _ = strconv.Atoi(f[3])
			r.style, _ = strconv.Atoi(f[4])
			bldV1Tab[f[0]+"/"+f[1]+"/"+f[2]] = r
		}
	})
}

// bldV1Apply adds the v1 structures to a finished building mesh. mode is "rts" or "city".
func bldV1Apply(m *Mesh, civ *CivData, mode string, kind int) *Mesh {
	if bldV1Off || m == nil || civ == nil || civ.SF == nil {
		return m
	}
	bldV1Load()
	rec := bldV1Tab[civ.SF.Key+"/"+mode+"/"+strconv.Itoa(kind)]
	if rec == nil || rec.style == 2 {
		return m
	}
	var faces []*Face
	for _, pt := range m.Parts {
		for i := range pt.F {
			faces = append(faces, &pt.F[i])
		}
	}
	if len(faces) == 0 {
		return m
	}
	lo, hi := meshBounds(m)
	ctr := lo.Add(hi).Mul(0.5)
	span := math.Max(hi.X-lo.X, hi.Y-lo.Y)
	if span < 1e-6 {
		return m
	}
	type cand struct {
		f    *Face
		n    V3
		area float64
	}
	mk := func(f *Face) (cand, bool) {
		if len(f.P) < 3 || f.Glow || f.Alpha < 0.99 {
			return cand{}, false
		}
		n := faceNormal(f.P)
		if n.Len() < 0.5 {
			return cand{}, false
		}
		c := centroid(f.P)
		if d := c.Sub(ctr); n.X*d.X+n.Y*d.Y+n.Z*d.Z*0.2 < 0 && math.Abs(n.Z) < 0.5 {
			n = n.Mul(-1)
		}
		if math.Abs(n.Z) >= 0.5 && n.Z < 0 {
			n = n.Mul(-1)
		}
		a := 0.0
		for i := 1; i+1 < len(f.P); i++ {
			a += f.P[i].Sub(f.P[0]).Cross(f.P[i+1].Sub(f.P[0])).Len() / 2
		}
		return cand{f, n, a}, a > span*span*0.0015
	}
	var walls, roofs []cand
	exact := rec.faces == len(faces)
	if exact {
		bldV1Stat[0]++
	} else {
		bldV1Stat[1]++
	}
	pick := func(idx []int, wall bool) []cand {
		var out []cand
		if exact {
			for _, i := range idx {
				if i >= 0 && i < len(faces) {
					if c, ok := mk(faces[i]); ok {
						out = append(out, c)
					}
				}
			}
			if len(out)*2 >= len(idx) {
				return out
			}
		}
		// the mesh changed since the concept was drawn: take the largest faces of the same sort
		if walls == nil && roofs == nil {
			for _, f := range faces {
				if c, ok := mk(f); ok {
					if math.Abs(c.n.Z) < 0.5 {
						if centroid(f.P).Z > lo.Z+(hi.Z-lo.Z)*0.08 {
							walls = append(walls, c)
						}
					} else if centroid(f.P).Z > lo.Z+(hi.Z-lo.Z)*0.3 {
						roofs = append(roofs, c)
					}
				}
			}
			sort.SliceStable(walls, func(i, j int) bool { return walls[i].area > walls[j].area })
			sort.SliceStable(roofs, func(i, j int) bool { return roofs[i].area > roofs[j].area })
		}
		src := roofs
		if wall {
			src = walls
		}
		return src[:min(len(src), len(idx))]
	}
	pal := civ.SF.Pal
	metal := pal.Metal
	if metal == (RGB{}) {
		metal = hexc(0x8a8f94)
	}
	add := NewMesh()
	add.Parts = add.Parts[:0]
	slab := func(mat Mat, col RGB, o, u, v, n V3, u0, u1, v0, v1, t float64) {
		add.SetMat(mat)
		P := func(a, b, c float64) V3 { return o.Add(u.Mul(a)).Add(v.Mul(b)).Add(n.Mul(c)) }
		add.Face(col, P(u0, v0, t), P(u1, v0, t), P(u1, v1, t), P(u0, v1, t))
		side := col.Scale(0.82)
		add.Face(side, P(u0, v0, 0), P(u1, v0, 0), P(u1, v0, t), P(u0, v0, t))
		add.Face(side, P(u0, v1, 0), P(u1, v1, 0), P(u1, v1, t), P(u0, v1, t))
		add.Face(side, P(u0, v0, 0), P(u0, v1, 0), P(u0, v1, t), P(u0, v0, t))
		add.Face(side, P(u1, v0, 0), P(u1, v1, 0), P(u1, v1, t), P(u1, v0, t))
	}
	frame := func(c cand) (o, u, v V3, u0, u1, v0, v1 float64) {
		if math.Abs(c.n.Z) < 0.5 {
			u = v3(-c.n.Y, c.n.X, 0).Norm()
			v = c.n.Cross(u).Norm()
			if v.Z < 0 {
				v = v.Mul(-1)
			}
		} else {
			u = v3(1, 0, 0).Sub(c.n.Mul(c.n.X)).Norm()
			v = c.n.Cross(u).Norm()
		}
		o = centroid(c.f.P)
		u0, u1, v0, v1 = math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
		for _, p := range c.f.P {
			d := p.Sub(o)
			u0, u1 = math.Min(u0, d.Dot(u)), math.Max(u1, d.Dot(u))
			v0, v1 = math.Min(v0, d.Dot(v)), math.Max(v1, d.Dot(v))
		}
		return
	}
	facade := func(c cand) {
		o, u, v, u0, u1, v0, v1 := frame(c)
		w, h := u1-u0, v1-v0
		if w < span*0.04 || h < span*0.04 {
			return
		}
		t := math.Min(span*0.012, 0.07*math.Min(w, h))
		add.Begin(2)
		base := c.f.C
		if rec.style == 1 { // grown buildings: a growth layer and vertical veins that follow the wall
			slab(c.f.M, base.Scale(1.06), o, u, v, c.n, u0+0.08*w, u1-0.08*w, v0+0.05*h, v1-0.3*h, t*0.8)
			for _, k := range []float64{0.22, 0.5, 0.78} {
				x := u0 + k*w
				slab(c.f.M, base.Scale(0.8), o, u, v, c.n, x-0.025*w, x+0.025*w, v0, v1-0.06*h, t*1.9)
			}
			return
		}
		if c.area < 0.8*w*h { // a gable or other non-rectangular wall: only the plinth fits inside it
			slab(c.f.M, base.Scale(0.74), o, u, v, c.n, u0, u1, v0, v0+0.1*h, t*1.7)
			return
		}
		// the skin is an open frame over the wall (end piers and a string course), so that the
		// windows and doors of the wall behind it stay visible
		skin := base.Scale(1.07).Mix(pal.Sec, 0.12)
		pw := math.Min(0.07*w, 0.35*h)
		slab(c.f.M, skin, o, u, v, c.n, u0, u0+pw, v0+0.1*h, v1-0.07*h, t)
		slab(c.f.M, skin, o, u, v, c.n, u1-pw, u1, v0+0.1*h, v1-0.07*h, t)
		if h > 3*pw {
			slab(c.f.M, skin, o, u, v, c.n, u0+pw, u1-pw, v0+0.53*h, v0+0.57*h, t*0.8)
		}
		slab(c.f.M, base.Scale(0.74), o, u, v, c.n, u0, u1, v0, v0+0.1*h, t*1.7)
		slab(c.f.M, base.Scale(0.9).Mix(metal, 0.25), o, u, v, c.n, u0, u1, v1-0.07*h, v1, t*1.35)
	}
	roof := func(c cand) {
		o, u, v, u0, u1, v0, v1 := frame(c)
		w, h := u1-u0, v1-v0
		if w < span*0.04 || h < span*0.04 {
			return
		}
		t := math.Min(span*0.012, 0.08*math.Min(w, h))
		add.Begin(2)
		base := c.f.C
		if rec.style == 1 { // a ridge of skin along the roof and its ties
			slab(c.f.M, base.Scale(0.84), o, u, v, c.n, u0+0.04*w, u1-0.04*w, (v0+v1)/2-0.05*h, (v0+v1)/2+0.05*h, t*1.8)
			for _, k := range []float64{0.25, 0.75} {
				x := u0 + k*w
				slab(c.f.M, base.Scale(0.78), o, u, v, c.n, x-0.03*w, x+0.03*w, v0+0.08*h, v1-0.08*h, t*1.2)
			}
			return
		}
		if c.area < 0.8*w*h { // a hipped or cut roof plane: only a ridge strip fits inside it
			slab(c.f.M, base.Scale(0.9).Mix(metal, 0.25), o, u, v, c.n, u0+0.3*w, u1-0.3*w, (v0+v1)/2-0.04*h, (v0+v1)/2+0.04*h, t*1.3)
			return
		}
		e := 0.07 * math.Min(w, h)
		rim := base.Scale(0.86).Mix(metal, 0.3)
		slab(c.f.M, base.Scale(1.05), o, u, v, c.n, u0+2.2*e, u1-2.2*e, v0+2.2*e, v1-2.2*e, t) // roof layer
		slab(MatMetal, rim, o, u, v, c.n, u0, u1, v0, v0+e, t*1.5)                             // eave line
		slab(MatMetal, rim, o, u, v, c.n, u0, u1, v1-e, v1, t*1.5)
		slab(MatMetal, rim, o, u, v, c.n, u0, u0+e, v0+e, v1-e, t*1.5)
		slab(MatMetal, rim, o, u, v, c.n, u1-e, u1, v0+e, v1-e, t*1.5)
		if w > 4*e { // stiffening frame across the layer
			slab(MatMetal, rim.Scale(0.9), o, u, v, c.n, (u0+u1)/2-e*0.4, (u0+u1)/2+e*0.4, v0+e, v1-e, t*1.25)
		}
	}
	plant := func(c cand) {
		o, u, v, u0, u1, v0, v1 := frame(c)
		w, h := u1-u0, v1-v0
		if w < span*0.05 || h < span*0.05 {
			return
		}
		if h > w { // run the pipe along the long side
			u, v, u0, u1, v0, v1, w, h = v, u, v0, v1, u0, u1, h, w
		}
		r := math.Min(span*0.014, 0.06*h)
		y := v0 + 0.3*h
		z := r * 3.2
		add.Begin(2)
		add.SetMat(MatMetal)
		P := func(a, b, cz float64) V3 { return o.Add(u.Mul(a)).Add(v.Mul(b)).Add(c.n.Mul(cz)) }
		add.Rod(P(u0+0.12*w, y, z), P(u1-0.12*w, y, z), r, r, 8, metal.Scale(0.92))
		add.Rod(P(u1-0.12*w, y, z), P(u1-0.12*w, y, 0), r, r, 8, metal.Scale(0.92))
		for _, k := range []float64{0.2, 0.5, 0.8} { // each support stands on its own feet
			x := u0 + 0.12*w + k*0.76*w
			for _, s := range []float64{-1.8, 1.8} {
				add.Rod(P(x, y+s*r, 0), P(x, y+s*r, z+r*1.3), r*0.35, r*0.35, 4, metal.Scale(0.6))
			}
			add.Rod(P(x, y-1.8*r, z+r*1.3), P(x, y+1.8*r, z+r*1.3), r*0.35, r*0.35, 4, metal.Scale(0.6))
		}
	}
	for _, c := range pick(rec.a, true) {
		if math.Abs(c.n.Z) < 0.5 {
			facade(c)
		} else {
			roof(c)
		}
	}
	for _, c := range pick(rec.b, false) {
		if math.Abs(c.n.Z) < 0.5 {
			facade(c)
		} else {
			roof(c)
		}
	}
	for _, c := range pick(rec.c, false) {
		if math.Abs(c.n.Z) >= 0.5 {
			plant(c)
		}
	}
	if len(add.Parts) > 0 {
		cur := m.cur
		m.Parts = append(m.Parts, add.Parts...)
		m.cur = cur
	}
	return m
}
