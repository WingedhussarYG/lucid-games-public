package main

import "math"

func (m *Map) landComp() []int32 {
	if len(m.comp) == len(m.T) {
		return m.comp
	}
	c := make([]int32, len(m.T))
	n := int32(0)
	var stack []int
	for i := range m.T {
		if m.T[i] == TWater || len(m.Relief) > 0 && m.Occ[i] == megaOcc || c[i] != 0 {
			continue
		}
		n++
		c[i] = n
		stack = append(stack[:0], i)
		for len(stack) > 0 {
			j := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			x, y := j%m.W, j/m.W
			for _, d := range dirs8[:4] {
				nx, ny := x+d[0], y+d[1]
				if !m.In(nx, ny) {
					continue
				}
				k := m.I(nx, ny)
				if m.T[k] != TWater && (len(m.Relief) == 0 || m.Occ[k] != megaOcc) && c[k] == 0 {
					c[k] = n
					stack = append(stack, k)
				}
			}
		}
	}
	m.comp = c
	return c
}

func (m *Map) landAt(x, y int) int32 {
	c := m.landComp()
	if m.In(x, y) {
		if v := c[m.I(x, y)]; v != 0 {
			return v
		}
	}
	for _, d := range dirs8 {
		if m.In(x+d[0], y+d[1]) {
			if v := c[m.I(x+d[0], y+d[1])]; v != 0 {
				return v
			}
		}
	}
	return 0
}

func (m *Map) sameLand(ax, ay, bx, by int) bool {
	a, b := m.landAt(ax, ay), m.landAt(bx, by)
	return a == 0 || b == 0 || a == b
}

type homeReach struct {
	t float64
	d []int32
}

func (g *Game) homeDist(p *Player) ([]int32, *Ent) {
	tc := g.townCenter(p.ID)
	if tc == nil {
		return nil, nil
	}
	if g.reachC == nil {
		g.reachC = map[int]*homeReach{}
	}
	if h := g.reachC[p.ID]; h != nil && g.Time-h.t < 15 && len(h.d) == len(g.Map.T) {
		return h.d, tc
	}
	m := g.Map
	d := make([]int32, len(m.T))
	for i := range d {
		d[i] = -1
	}
	var q []int
	x0, y0, w, h := int(tc.X), int(tc.Y), tc.fw(), tc.fh()
	for y := y0 - 1; y <= y0+h; y++ {
		for x := x0 - 1; x <= x0+w; x++ {
			if (x == x0-1 || x == x0+w || y == y0-1 || y == y0+h) && m.Passable(x, y, false) {
				d[m.I(x, y)] = 0
				q = append(q, m.I(x, y))
			}
		}
	}
	for k := 0; k < len(q); k++ {
		j := q[k]
		x, y := j%m.W, j/m.W
		for _, dd := range dirs8[:4] {
			nx, ny := x+dd[0], y+dd[1]
			if m.Passable(nx, ny, false) && d[m.I(nx, ny)] < 0 {
				d[m.I(nx, ny)] = d[j] + 1
				q = append(q, m.I(nx, ny))
			}
		}
	}
	g.reachC[p.ID] = &homeReach{g.Time, d}
	return d, tc
}

func (g *Game) walkOK(p *Player, x, y, w, h int) bool {
	d, tc := g.homeDist(p)
	if d == nil {
		return true
	}
	m := g.Map
	straight := math.Hypot(float64(x)+float64(w)/2-tc.CX(), float64(y)+float64(h)/2-tc.CY())
	limit := int32(2.5*straight + 15)
	for yy := y - 1; yy <= y+h; yy++ {
		for xx := x - 1; xx <= x+w; xx++ {
			if m.In(xx, yy) {
				if v := d[m.I(xx, yy)]; v >= 0 && v <= limit {
					return true
				}
			}
		}
	}
	return false
}
