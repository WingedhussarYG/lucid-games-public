package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func relicWant(np int) int {
	return max(1, (np+1)/2)
}

func (g *Game) placeRelics(starts []Pt, resv []bool) {
	m := g.Map
	n := m.W
	np := len(starts)
	before := g.relics
	g.islandRelics(starts, resv)
	target := max(5, relicWant(np))

	for _, far := range []float64{22, 16, 11} {
		for g.relics-before < target {
			ok := false
			for try := 0; try < 140; try++ {
				x, y := 4+g.rng.Intn(n-8), 4+g.rng.Intn(n-8)
				good := true
				for _, s := range starts {
					if math.Hypot(float64(s.X-x), float64(s.Y-y)) < far {
						good = false
						break
					}
				}
				if good && g.freeLand(x, y, resv) && g.AddNature(NRelic, x, y, 0) != nil {
					g.relics++
					ok = true
					break
				}
			}
			if !ok {
				break
			}
		}
	}

	for try := 0; try < 2000 && g.relics < relicWant(np); try++ {
		x, y := 2+g.rng.Intn(n-4), 2+g.rng.Intn(n-4)
		if g.freeLand(x, y, resv) && g.AddNature(NRelic, x, y, 0) != nil {
			g.relics++
		}
	}
}

func landLabels(m *Map) []int32 {
	c := make([]int32, len(m.T))
	var k int32
	var st []int
	for i := range m.T {
		if m.T[i] == TWater || c[i] != 0 {
			continue
		}
		k++
		c[i] = k
		st = append(st[:0], i)
		for len(st) > 0 {
			j := st[len(st)-1]
			st = st[:len(st)-1]
			x, y := j%m.W, j/m.W
			for _, d := range dirs8[:4] {
				nx, ny := x+d[0], y+d[1]
				if m.In(nx, ny) {
					q := m.I(nx, ny)
					if m.T[q] != TWater && c[q] == 0 {
						c[q] = k
						st = append(st, q)
					}
				}
			}
		}
	}
	return c
}

func (g *Game) islandRelics(starts []Pt, resv []bool) {
	m := g.Map
	if len(starts) < 2 {
		return
	}
	lab := landLabels(m)
	compOf := func(s Pt) int32 {
		cx, cy := s.X+2, s.Y+2
		for r := 0; r < 6; r++ {
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					if m.In(cx+dx, cy+dy) {
						if v := lab[m.I(cx+dx, cy+dy)]; v != 0 {
							return v
						}
					}
				}
			}
		}
		return 0
	}
	comps := map[int32][]int{}
	var order []int32
	for i, s := range starts {
		c := compOf(s)
		if c == 0 {
			continue
		}
		if _, ok := comps[c]; !ok {
			order = append(order, c)
		}
		comps[c] = append(comps[c], i)
	}
	if len(order) < 2 {
		return
	}

	has := map[int32]bool{}
	for _, e := range g.Kuli {
		if e.T == ENature && e.NK == NRelic && !e.Dead && m.In(int(e.X), int(e.Y)) {
			has[lab[m.I(int(e.X), int(e.Y))]] = true
		}
	}
	for _, c := range order {
		if has[c] {
			continue
		}
		s := starts[comps[c][g.rng.Intn(len(comps[c]))]]
		if p, ok := g.relicSpotFrom(s, starts, resv, 10, 22, true); ok {
			if g.AddNature(NRelic, p.X, p.Y, 0) != nil {
				g.relics++
				continue
			}
		}
		if p, ok := g.relicSpotFrom(s, starts, resv, 6, 45, false); ok && g.AddNature(NRelic, p.X, p.Y, 0) != nil {
			g.relics++
		}
	}
}

func (g *Game) relicSpotFrom(s Pt, starts []Pt, resv []bool, d0, d1 int32, strict bool) (Pt, bool) {
	m := g.Map
	dist := make([]int32, len(m.T))
	for i := range dist {
		dist[i] = -1
	}
	var q []int
	for y := s.Y - 1; y <= s.Y+4; y++ {
		for x := s.X - 1; x <= s.X+4; x++ {
			if (x == s.X-1 || x == s.X+4 || y == s.Y-1 || y == s.Y+4) && m.Passable(x, y, false) {
				dist[m.I(x, y)] = 0
				q = append(q, m.I(x, y))
			}
		}
	}
	var cand []Pt
	for k := 0; k < len(q); k++ {
		j := q[k]
		x, y := j%m.W, j/m.W
		if dist[j] > d1 {
			break
		}
		if dist[j] >= d0 {
			ok := true
			for _, o := range starts {
				if math.Hypot(float64(o.X+2-x), float64(o.Y+2-y)) < 9 {
					ok = false
					break
				}
			}
			t := m.T[j]
			if ok && t != TWater && t != TShallow && t != TForest && m.Occ[j] == 0 && (!strict || !resv[j]) && x > 2 && y > 2 && x < m.W-3 && y < m.H-3 {
				cand = append(cand, Pt{x, y})
			}
		}
		for _, d := range dirs8[:4] {
			nx, ny := x+d[0], y+d[1]
			if m.Passable(nx, ny, false) && dist[m.I(nx, ny)] < 0 {
				dist[m.I(nx, ny)] = dist[j] + 1
				q = append(q, m.I(nx, ny))
			}
		}
	}
	if len(cand) == 0 {
		return Pt{}, false
	}
	return cand[g.rng.Intn(len(cand))], true
}

var miniRelics []fpt

func (r *Renderer) drawMiniRelics(dst *ebiten.Image, x, y, w, h, n float64) {
	if len(miniRelics) == 0 {
		return
	}
	s := math.Max(3, math.Min(4.5, w/n*1.7))
	pulse := 0.5 + 0.5*math.Sin(r.clock*5)
	ffr := s + 2 + 2*pulse
	for _, p := range miniRelics {
		px, py := x+w/2+(p.X-p.Y)/n*w/2, y+(p.X+p.Y)/n*h/2
		vector.FillCircle(dst, float32(px), float32(py), float32(ffr/2+1), color.NRGBA{255, 250, 210, uint8(50 + 70*pulse)}, true)
		vector.FillRect(dst, float32(px-s/2-1), float32(py-s/2-1), float32(s+2), float32(s+2), color.NRGBA{0, 0, 0, 235}, false)
		vector.FillRect(dst, float32(px-s/2), float32(py-s/2), float32(s), float32(s), color.NRGBA{255, 255, 255, 255}, false)
	}
}
