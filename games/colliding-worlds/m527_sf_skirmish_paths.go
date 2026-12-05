package main

import "math"

func (c *mapCtx) namedStarts() {
	n := c.n
	m := c.m
	stride := n + 1
	var mainland []bool
	switch m.Kind {
	case "p_fogarof", "p_buturov", "p_fepesep", "p_podugap":
		mainland = skirmishMainland251(m)
	}
	sum := make([]int, stride*stride)
	for y := 0; y < n; y++ {
		row := 0
		for x := 0; x < n; x++ {
			i := m.I(x, y)
			if m.Occ[i] != 0 || !isLandT(m.T[i]) || mainland != nil && !mainland[i] {
				row++
			}
			sum[(y+1)*stride+x+1] = sum[y*stride+x+1] + row
		}
	}
	obstacle := func(x, y, r int) int {
		a, b := x-r, y-r
		u, v := x+r+1, y+r+1
		return sum[v*stride+u] - sum[b*stride+u] - sum[v*stride+a] + sum[b*stride+a]
	}
	chosen := []Pt{}
	pad := 7
	for _, id := range c.order {
		desired := c.starts[id]
		best := Pt{}
		score := math.Inf(1)
		for y := pad + 1; y < n-pad-1; y++ {
			for x := pad + 1; x < n-pad-1; x++ {
				if obstacle(x, y, pad) != 0 {
					continue
				}
				penalty := 0.
				for _, p := range chosen {
					d := math.Hypot(float64(x-p.X), float64(y-p.Y))
					penalty += 300 * math.Max(0, math.Min(24, float64(n)*.20)-d)
				}
				d := math.Hypot(float64(x-desired.X-2), float64(y-desired.Y-2)) + penalty
				if d < score {
					score = d
					best = Pt{x, y}
				}
			}
		}
		chosen = append(chosen, best)
		c.starts[id] = Pt{best.X - 2, best.Y - 2}
	}
	for _, p := range chosen {
		h := float64(m.Relief[p.Y*stride+p.X])
		for dy := -11; dy <= 11; dy++ {
			for dx := -11; dx <= 11; dx++ {
				x, y := p.X+dx, p.Y+dy
				if !m.In(x, y) {
					continue
				}
				d := max(abs(dx), abs(dy))
				i := m.I(x, y)
				if d <= pad {
					if m.T[i] == TForest {
						m.T[i] = c.clearTile()
					}
					c.lanes[i] = true
				}
				if d >= 11 {
					continue
				}
				j := y*stride + x
				weight := reliefClamp(float64(11-d) / 4)
				m.Relief[j] = uint8(math.Round(h*weight + float64(m.Relief[j])*(1-weight)))
			}
		}
	}
}
func (c *mapCtx) clearTile() Terrain {
	switch c.m.Kind {
	case "p_podugap", wolfKey:
		return TSnow
	case "p_kolari", "p_tegokeb":
		return TGrass2
	}
	return TGrass
}
func (c *mapCtx) districtRoad(x, y float64) bool {
	key := c.m.Kind
	wx := x + .016*math.Sin(y*13)
	wy := y + .011*math.Sin(x*15+.6)
	pitch := .092
	if key == "p_tegokeb" {
		pitch = .118
	}
	grid := func(t float64) bool { return math.Abs(t/pitch-math.Round(t/pitch))*pitch < .011 }
	return grid(wx) || grid(wy) || math.Abs(x-.79*y-.06) < .012 || math.Abs(x+.50*y-.88) < .009
}
func (c *mapCtx) namedDistricts() {
	m, n := c.m, c.n
	key := m.Kind
	if key != "p_kolari" && key != "p_tegokeb" {
		return
	}
	s := float64(n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			i := m.I(x, y)
			if m.Occ[i] != 0 {
				continue
			}
			u, v := float64(x)/s, float64(y)/s
			if key == "p_kolari" && m.Relief[y*(n+1)+x] > uint8(math.Min(240, s*.019*12)) {
				continue
			}
			if c.districtRoad(u, v) {
				m.T[i] = TDirt
				c.lanes[i] = true
			}
		}
	}
	pitch := .092
	kind := mkSeoulBlock
	if key == "p_tegokeb" {
		pitch = .118
		kind = mkStuttgartBlock
	}
	for row := 0; float64(row+1)*pitch < 1.05; row++ {
		for col := 0; float64(col+1)*pitch < 1.05; col++ {
			y := (.5 + float64(row)) * pitch
			x := (.5+float64(col))*pitch - .016*math.Sin(y*13)
			y -= .011 * math.Sin(x*15+.6)
			fp := int(math.Round(s * pitch * (.52 + .09*c.r.Float64())))
			px, py := int(x*s), int(y*s)
			if px < fp/2+2 || py < fp/2+2 || px >= n-fp/2-2 || py >= n-fp/2-2 {
				continue
			}
			clear := true
			for dy := -fp / 2; dy <= fp/2 && clear; dy++ {
				for dx := -fp / 2; dx <= fp/2; dx++ {
					i := m.I(px+dx, py+dy)
					if m.Occ[i] != 0 || c.lanes[i] {
						clear = false
						break
					}
				}
			}
			if !clear || key == "p_kolari" && m.Relief[py*(n+1)+px] > uint8(math.Min(235, s*.016*12)) {
				continue
			}
			c.marker(float64(px)+.5, float64(py)+.5, fp, kind, (row*9+col*5)%12, .87)
		}
	}
}

func (c *mapCtx) namedLanes() {
	m, n := c.m, c.n
	src := m.I(c.starts[0].X+2, c.starts[0].Y+2)
	parent := make([]int, n*n)
	for i := range parent {
		parent[i] = -1
	}
	parent[src] = src
	queue := []int{src}
	for head := 0; head < len(queue); head++ {
		j := queue[head]
		x, y := j%n, j/n
		for _, d := range dirs8[:4] {
			u, v := x+d[0], y+d[1]
			if !m.In(u, v) {
				continue
			}
			i := m.I(u, v)
			if parent[i] < 0 && m.Occ[i] == 0 && isLandT(m.T[i]) {
				parent[i] = j
				queue = append(queue, i)
			}
		}
	}
	for _, s := range c.starts {
		i := m.I(s.X+2, s.Y+2)
		for i != src && parent[i] >= 0 {
			x, y := i%n, i/n
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					u, v := x+dx, y+dy
					if !m.In(u, v) {
						continue
					}
					j := m.I(u, v)
					if m.Occ[j] != 0 || !isLandT(m.T[j]) {
						continue
					}
					c.lanes[j] = true
					if m.T[j] == TForest {
						m.T[j] = c.clearTile()
					}
				}
			}
			i = parent[i]
		}
	}
}
func (c *mapCtx) smoothRelief() {

	n := c.n + 1
	h := c.m.Relief
	lower := func(i, j int) {
		if int(h[i]) > int(h[j])+4 {
			h[i] = h[j] + 4
		}
	}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			i := y*n + x
			if x > 0 {
				lower(i, i-1)
			}
			if y > 0 {
				lower(i, i-n)
			}
		}
	}
	for y := n - 1; y >= 0; y-- {
		for x := n - 1; x >= 0; x-- {
			i := y*n + x
			if x+1 < n {
				lower(i, i+1)
			}
			if y+1 < n {
				lower(i, i+n)
			}
		}
	}
}
func (m *Map) groundZ(x, y float64) float64 {
	if m == nil || len(m.Relief) != (m.W+1)*(m.H+1) {
		return 0
	}
	x = math.Max(0, math.Min(x, float64(m.W)))
	y = math.Max(0, math.Min(y, float64(m.H)))
	ix, iy := min(m.W-1, int(x)), min(m.H-1, int(y))
	a, b := x-float64(ix), y-float64(iy)
	stride := m.W + 1
	i := iy*stride + ix
	h0, h1, h2 := float64(m.Relief[i]), float64(m.Relief[i+1]), float64(m.Relief[i+stride])
	if a+b <= 1 {
		return (h0 + (h1-h0)*a + (h2-h0)*b) / 12
	}
	h3 := float64(m.Relief[i+stride+1])
	return (h3 + (h2-h3)*(1-a) + (h1-h3)*(1-b)) / 12
}

func namedMonumentPosition(g *Game, center int) (int, int) {
	m := g.Map
	for r := 0; r < center-4; r++ {
		for j := -r; j <= r; j++ {
			for i := -r; i <= r; i++ {
				if abs(i) < r && abs(j) < r {
					continue
				}
				x, y := center+i, center+j
				free := true
				for dy := -4; dy <= 4 && free; dy++ {
					for dx := -4; dx <= 4; dx++ {
						a, b := x+dx, y+dy
						if !m.In(a, b) {
							free = false
							break
						}
						q := m.I(a, b)
						id := m.Occ[q]
						e := g.byID[int(id)]
						if id == megaOcc || !isLandT(m.T[q]) || e != nil && e.T == EBuilding {
							free = false
							break
						}
					}
				}
				if free {
					return x, y
				}
			}
		}
	}
	return center, center
}
