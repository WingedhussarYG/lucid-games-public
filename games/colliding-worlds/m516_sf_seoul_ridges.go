package main

import (
	"math"
	"math/rand"
)

const seoulRidgesFlag = "seoul_ridges_251"

var seoulRidgeSpine = [][3]float64{
	{.040, .517, .069}, {.070, .435, .108}, {.099, .361, .142},
	{.122, .299, .162}, {.111, .229, .141}, {.110, .164, .115},
	{.173, .119, .111}, {.235, .106, .104}, {.315, .081, .130},
	{.395, .087, .149}, {.483, .078, .174}, {.563, .068, .147},
	{.633, .075, .125}, {.702, .062, .093}, {.768, .044, .063},
}

func (g *Game) placeSeoulRidges(lanes []bool) {
	m := g.Map
	if m.Kind != "p_kolari" || g.Flags[seoulRidgesFlag] || m.W != m.H || len(m.Relief) != (m.W+1)*(m.H+1) {
		return
	}
	g.Flags[seoulRidgesFlag] = true
	for _, o := range g.megas {
		if o.K == mkMount {
			return
		}
	}
	n := m.W
	legacy := lanes == nil
	if legacy {
		lanes = g.savedSeoulLanes()
	}
	keep := make([]bool, n*n)
	for i := range keep {
		keep[i] = lanes[i] || m.Occ[i] != 0 || m.T[i] == TDirt || !isLandT(m.T[i])
	}
	for _, o := range g.megas {
		x, y, f := int(o.X), int(o.Y), int(o.FP)
		seoulReserve(m, keep, x-1, y-1, x+f, y+f)
	}
	if legacy {
		for _, e := range g.Kuli {
			if e.Dead || e.In != 0 {
				continue
			}
			x, y := int(e.X), int(e.Y)
			switch {
			case e.T == EBuilding && e.BK == BTownCenter:
				seoulReserve(m, keep, x-6, y-6, x+10, y+10)
			case e.T == EBuilding:
				seoulReserve(m, keep, x-2, y-2, x+e.fw()+1, y+e.fh()+1)
			case e.T == EUnit || m.In(x, y) && m.Occ[m.I(x, y)] == 0:
				seoulReserve(m, keep, x-1, y-1, x+1, y+1)
			}
			if e.Moving {
				for _, p := range e.Path[clampi(e.PathI, 0, len(e.Path)):] {
					seoulReserve(m, keep, p.X-1, p.Y-1, p.X+1, p.Y+1)
				}
				x, y = int(e.GoalX), int(e.GoalY)
				seoulReserve(m, keep, x-1, y-1, x+1, y+1)
			}
		}
	}
	first := len(g.megas)
	index := 0
	for i, b := range seoulRidgeSpine[1:] {
		a := seoulRidgeSpine[i]
		dx, dy := b[0]-a[0], b[1]-a[1]
		length := math.Hypot(dx, dy)
		steps := max(1, int(math.Round(length/.042)))
		last := steps - 1
		if i == len(seoulRidgeSpine)-2 {
			last = steps
		}
		for step := 0; step <= last; step++ {
			t := float64(step) / float64(steps)
			x, y := (a[0]+t*dx)*float64(n), (a[1]+t*dy)*float64(n)
			span := a[2] + t*(b[2]-a[2])
			fp := clampi(2*int(math.Round(span*float64(n)/2)), 6, 28)
			level := int8(clampi(int(math.Round((span-.068)*28)), 0, 3))

			g.fitSeoulPeak(keep, first, x, y, dy/length, -dx/length, fp, level, index, legacy)
			index++
		}
	}
}

func seoulReserve(m *Map, keep []bool, x0, y0, x1, y1 int) {
	for y := max(0, y0); y <= min(m.H-1, y1); y++ {
		for x := max(0, x0); x <= min(m.W-1, x1); x++ {
			keep[m.I(x, y)] = true
		}
	}
}

func (g *Game) savedSeoulLanes() []bool {
	m := *g.Map
	m.T = append([]Terrain(nil), m.T...)
	m.Occ = make([]int32, len(m.T))
	for i, v := range g.Map.Occ {
		if v == megaOcc {
			m.Occ[i] = v
		}
	}
	c := mapCtx{m: &m, n: m.W, lanes: make([]bool, len(m.T))}
	for _, e := range g.Kuli {
		if e.T == EBuilding && e.BK == BTownCenter && !e.Dead && m.In(int(e.X)+2, int(e.Y)+2) {
			c.starts = append(c.starts, Pt{int(e.X), int(e.Y)})
		}
	}
	if len(c.starts) > 1 {
		c.namedLanes()
	}
	return c.lanes
}

func (g *Game) fitSeoulPeak(keep []bool, first int, x, y, ox, oy float64, size int, level int8, index int, legacy bool) {
	m := g.Map
	for _, fraction := range []float64{1, .79, .60} {
		fp := max(6, 2*int(math.Round(float64(size)*fraction/2)))
		rad := float64(fp) / 2
		for _, shift := range []float64{0, .28, .55, .84, 1.10} {
			d := shift * float64(size)
			sx := clampi(int(math.Round(x+d*ox-rad)), 0, m.W-fp)
			sy := clampi(int(math.Round(y+d*oy-rad)), 0, m.H-fp)
			cx, cy := float64(sx)+rad, float64(sy)+rad
			close := false
			for _, p := range g.megas[first:] {
				pr := float64(p.FP) / 2
				if math.Hypot(cx-float64(p.X)-pr, cy-float64(p.Y)-pr) < .26*(rad+pr) {
					close = true
					break
				}
			}
			if close {
				continue
			}
			free := true
			for j := max(0, sy-1); j < min(m.H, sy+fp+1) && free; j++ {
				for i := max(0, sx-1); i < min(m.W, sx+fp+1); i++ {
					if keep[m.I(i, j)] && math.Hypot(float64(i)+.5-cx, float64(j)+.5-cy) <= rad*1.05+.5 {
						free = false
						break
					}
				}
			}
			if !free {
				continue
			}
			o := megaObj{X: int16(sx), Y: int16(sy), FP: int8(fp), K: mkMount, H: level, V: int8(index % 4)}
			var added []Pt
			for _, p := range megaCells(o) {
				q := m.I(p.X, p.Y)
				if m.Occ[q] == 0 {
					m.Occ[q] = megaOcc
					added = append(added, p)
				}
			}
			if len(added) == 0 {
				continue
			}
			if legacy && !seoulRimConnected(m, added) {
				for _, p := range added {
					m.Occ[m.I(p.X, p.Y)] = 0
				}
				continue
			}
			g.megas = append(g.megas, o)
			return
		}
	}
}

func seoulRimConnected(m *Map, added []Pt) bool {
	rim := map[int]bool{}
	for _, p := range added {
		for _, d := range dirs8[:4] {
			x, y := p.X+d[0], p.Y+d[1]
			if m.In(x, y) && m.Occ[m.I(x, y)] == 0 && isLandT(m.T[m.I(x, y)]) {
				rim[m.I(x, y)] = true
			}
		}
	}
	if len(rim) < 2 {
		return true
	}
	var queue []int
	seen := make([]bool, len(m.T))
	for q := range rim {
		queue = append(queue, q)
		seen[q] = true
		delete(rim, q)
		break
	}
	for j := 0; j < len(queue) && len(rim) > 0; j++ {
		for _, d := range dirs8[:4] {
			x, y := queue[j]%m.W+d[0], queue[j]/m.W+d[1]
			if !m.In(x, y) {
				continue
			}
			q := m.I(x, y)
			if !seen[q] && m.Occ[q] == 0 && isLandT(m.T[q]) {
				seen[q] = true
				delete(rim, q)
				queue = append(queue, q)
			}
		}
	}
	return len(rim) == 0
}

func seoulWoodedSlopes(m *Mesh, radius, hp float64, surface func(float64, float64) float64, r *rand.Rand) {
	old := m.SetMat(MatLeaf)
	defer m.SetMat(old)
	for i := 0; i < 16; i++ {
		a := (float64(i) + r.Float64()*.6) * 2 * math.Pi / 16
		dist := (.49 + .31*r.Float64()) * radius
		for j := 0; j < 3; j++ {
			x := math.Cos(a)*dist + (r.Float64()-.5)*.23*radius
			y := math.Sin(a)*dist + (r.Float64()-.5)*.23*radius
			z := surface(x, y)
			if z/hp > .57 || math.Hypot(x, y) > .88*radius {
				continue
			}
			w := (.095 + .075*r.Float64()) * radius
			crown := v3(x, y, z+hp*.052+w*.17)
			col := hexc(0x314d37).Mix(hexc(0x697143), r.Float64()*.84)
			var edge [7]V3
			for k := range edge {
				t := a + 2*math.Pi*float64(k)/float64(len(edge))
				d := w * (.83 + .3*r.Float64())
				px, py := x+math.Cos(t)*d, y+math.Sin(t)*d
				edge[k] = v3(px, py, surface(px, py)+.009*hp)
			}
			for k, p := range edge {
				m.Face(col.Scale(.94+.07*r.Float64()), p, edge[(k+1)%len(edge)], crown)
			}
		}
	}
}
