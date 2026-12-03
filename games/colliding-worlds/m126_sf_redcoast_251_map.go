package main

import "math"

const (
	redcoastCapital251 = 16 + iota
	redcoastGate251
	redcoastTotems251
	redcoastRidge251
	redcoastFort251
	redcoastStilts251
	redcoastAtoll251
	redcoastCamp251
	redcoastCrag251
	redcoastMesa251
	redcoastRavine251
	redcoastMast251
	redcoastBridge251
	redcoastPalm251
)

type redcoastSite251 struct {
	x, y, span float64
	kind       int
	solid      float64
}

var redcoastSites251 = [...]redcoastSite251{
	{.381, .080, .156, redcoastCapital251, .57}, {.397, .166, .165, redcoastGate251, 0},
	{.279, .115, .086, redcoastTotems251, .51}, {.522, .077, .087, redcoastMast251, .36},
	{.506, .470, .085, redcoastRidge251, .64}, {.652, .614, .086, redcoastFort251, .69},
	{.592, .751, .080, redcoastStilts251, .52}, {.805, .77, .077, redcoastAtoll251, .42},
	{.891, .87, .055, redcoastPalm251, .22}, {.647, .864, .035, redcoastPalm251, .2},
	{.306, .645, .075, redcoastCamp251, .40}, {.554, .113, .046, redcoastCrag251, .65},
	{.215, .242, .068, redcoastMesa251, .60}, {.267, .240, .042, redcoastRavine251, 0},
	{.537, .218, .057, redcoastRavine251, 0}, {.562, .264, .036, redcoastMesa251, .60},
	{.626, .372, .061, redcoastMesa251, .53}, {.443, .578, .052, redcoastRavine251, 0},
	{.257, .711, .055, redcoastMesa251, .57}, {.400, .758, .042, redcoastMesa251, .57},
	{.040, .618, .057, redcoastRavine251, 0}, {.121, .473, .082, redcoastBridge251, 0},
}

func (c *mapCtx) buildRedcoast251() {
	m, n := c.m, c.n
	s := float64(n)
	m.Relief = make([]uint8, (n+1)*(n+1))
	c.lanes = make([]bool, n*n)
	for y := 0; y <= n; y++ {
		for x := 0; x <= n; x++ {
			z, _ := redcoastGround251(float64(x)/s, float64(y)/s)
			m.Relief[y*(n+1)+x] = uint8(math.Min(248, math.Round(12*s*z)))
		}
	}
	forest := newNoise(c.r, 41, 4.8)
	mainland := make([]bool, n*n)
	roads := make([]bool, n*n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			i := m.I(x, y)
			u, v := (float64(x)+.5)/s, (float64(y)+.5)/s
			_, t := redcoastGround251(u, v)
			d, k := redcoastLand251(u, v)
			mainland[i] = d >= 0 && k == 1
			if isLandT(t) {
				roads[i] = redcoastRoad251(u, v) < math.Max(.011, 1.08/s)
				if roads[i] {
					t = TGrass2
					c.lanes[i] = true
				} else if t != TSand {

					cut := .771
					if (u < .36 && v > .33 && v < .54) || k >= 3 {
						cut = .682
					}
					if forest.at(float64(x), float64(y)) > cut {
						t = TForest
					}
				}
			}
			m.T[i] = t
		}
	}
	c.g.shoreline()
	for _, p := range redcoastSites251 {
		c.landmark(p.x, p.y, p.span, mkTifelit, p.kind, p.solid)
		if p.kind == redcoastGate251 || p.kind == redcoastRavine251 {
			o := c.g.megas[len(c.g.megas)-1]
			fp := int(o.FP)
			for y := 0; y < fp; y++ {
				for x := 0; x < fp; x++ {
					u, v := (float64(x)+.5)/float64(fp)-.5, (float64(y)+.5)/float64(fp)-.5

					gate := p.kind == redcoastGate251 && math.Abs(u) > .115 && math.Abs(u) < .46 && math.Abs(v+.22*math.Max(0, math.Abs(u)-.18)) < .097
					ravel := p.kind == redcoastRavine251 && math.Abs(math.Abs(u)-.25) < .105 && math.Abs(v) < .28
					if gate || ravel {
						m.Occ[m.I(int(o.X)+x, int(o.Y)+y)] = megaOcc
					}
				}
			}
		}
	}

	anchor := -1
	best := math.Inf(1)
	for i, on := range mainland {
		if !on || m.Occ[i] != 0 || !isLandT(m.T[i]) {
			continue
		}
		d := math.Hypot(float64(i%n)+.5-.55*s, float64(i/n)+.5-.46*s)
		if d < best {
			best, anchor = d, i
		}
	}
	connected := make([]bool, n*n)
	if anchor >= 0 {
		connected[anchor] = true
		q := []int{anchor}
		for h := 0; h < len(q); h++ {
			k := q[h]
			x, y := k%n, k/n
			for _, dir := range dirs8[:4] {
				u, v := x+dir[0], y+dir[1]
				if !m.In(u, v) {
					continue
				}
				j := m.I(u, v)
				if mainland[j] && m.Occ[j] == 0 && isLandT(m.T[j]) && !connected[j] {
					connected[j] = true
					q = append(q, j)
				}
			}
		}
	}
	c.redcoastStarts251(connected)
	c.redcoastJoinRoads251(roads)
	c.namedLanes()
	c.smoothRelief()
}

func (c *mapCtx) redcoastJoinRoads251(roads []bool) {
	m, n := c.m, c.n
	next := make([]int, n*n)
	q := make([]int, 0, n*n)
	for i, on := range roads {
		next[i] = -1
		if on && m.Occ[i] == 0 && isLandT(m.T[i]) {
			q = append(q, i)
			next[i] = i
		}
	}
	for h := 0; h < len(q); h++ {
		i := q[h]
		x, y := i%n, i/n
		for _, dir := range dirs8[:4] {
			u, v := x+dir[0], y+dir[1]
			if !m.In(u, v) {
				continue
			}
			j := m.I(u, v)
			if next[j] < 0 && m.Occ[j] == 0 && isLandT(m.T[j]) {
				next[j] = i
				q = append(q, j)
			}
		}
	}
	for _, s := range c.starts {
		at := m.I(s.X+2, s.Y+2)
		for next[at] >= 0 && next[at] != at {
			x, y := at%n, at/n
			for _, dv := range [][2]int{{0, 0}, {1, 0}, {0, 1}} {
				u, v := x+dv[0], y+dv[1]
				if !m.In(u, v) {
					continue
				}
				j := m.I(u, v)
				if m.Occ[j] == 0 && isLandT(m.T[j]) {
					m.T[j] = TGrass2
					c.lanes[j] = true
				}
			}
			at = next[at]
		}
	}
}
