package main

import "math"

func (c *mapCtx) frostwardSites251() {

	c.landmark(.529, .621, .161, mkFrostward, 24, .66)
	for _, site := range []struct {
		x, y, span, solid float64
		k                 int8
		v                 int
	}{
		{.421, .262, .085, .49, mkIceVault251, 0},
		{.548, .477, .083, .55, mkIceSonu251, 0},
		{.324, .653, .087, .52, mkIceForge251, 0},
		{.756, .268, .100, .54, mkIceLists251, 0},
		{.746, .391, .095, .44, mkIceBabebek251, 0},
		{.853, .751, .080, .48, mkIceOutpost251, 0},
		{.132, .465, .060, .39, mkIceHarbor251, 1},
		{.208, .469, .054, .38, mkIceHarbor251, 0},
		{.239, .377, .064, .43, mkIceHarbor251, 2},
	} {
		c.landmark(site.x, site.y, site.span, site.k, site.v, site.solid)
	}

	for j, r := range iceRidges251 {
		for i := 1; i < len(r.line); i++ {
			a, b := r.line[i-1], r.line[i]
			mid := icePoint251{(a.x + b.x) / 2, (a.y + b.y) / 2}
			h := frostwardCell251(mid.x, mid.y)
			if !h.cliff {
				continue
			}
			size := math.Min(.082, math.Max(.043, math.Hypot(b.x-a.x, b.y-a.y)*.99))
			heading := iceHeading251(b.x-a.x, b.y-a.y, 16)

			if j == 1 && i%2 == 0 {
				size *= .88
			}
			c.landmark(mid.x, mid.y, size, mkIceCliff251, heading, 0)
		}
	}
}

func iceHeading251(dx, dy float64, steps int) int {
	i := int(math.Round(math.Atan2(dy, dx) * float64(steps) / (2 * math.Pi)))
	return (i + steps) % steps
}

func (c *mapCtx) frostwardWorks251() {

	type defense struct {
		line []icePoint251
		gate int
	}
	lines := []defense{
		{[]icePoint251{{.310, .302}, {.380, .314}, {.434, .327}, {.478, .341}, {.580, .343}, {.632, .333}, {.678, .309}}, 3},
		{[]icePoint251{{.146, .636}, {.214, .646}, {.276, .676}, {.341, .687}, {.411, .713}, {.498, .742}, {.526, .761}}, 4},
		{[]icePoint251{{.576, .505}, {.603, .528}, {.621, .563}, {.704, .609}, {.763, .594}, {.830, .548}, {.879, .566}}, 2},

		{[]icePoint251{{.442, .570}, {.471, .553}, {.488, .539}, {.568, .540}, {.599, .557}, {.617, .583}}, 2},
		{[]icePoint251{{.401, .750}, {.446, .776}, {.483, .807}, {.584, .809}, {.618, .774}, {.641, .737}, {.654, .700}}, 2},
	}
	s := float64(c.n)
	var gates []megaObj
	for _, f := range lines {
		for i := 1; i < len(f.line); i++ {
			a, b := f.line[i-1], f.line[i]
			dx, dy := (b.x-a.x)*s, (b.y-a.y)*s
			length := math.Hypot(dx, dy)
			n := max(1, int(math.Round(length/(s*.049))))
			kind := mkPlaguehostWall
			isGate := i-1 == f.gate
			if isGate {
				kind = mkPlaguehostGate
				n = 1
			}
			heading := iceHeading251(dx, dy, 32)
			for j := 0; j < n; j++ {
				t := (float64(j) + .5) / float64(n)
				fp := max(3, int(math.Round(length/float64(n))))
				if isGate {
					fp = max(10, fp)
				}
				c.marker(a.x*s+t*dx, a.y*s+t*dy, fp, kind, 24+heading, 0)
				o := c.g.megas[len(c.g.megas)-1]
				c.frostwardBarrier251(o, false)
				if isGate {
					gates = append(gates, o)
				}
			}
		}
	}

	for _, gate := range gates {
		c.frostwardBarrier251(gate, true)
	}
}

func (c *mapCtx) frostwardBarrier251(o megaObj, open bool) {
	fp := float64(o.FP)
	cx, cy := float64(o.X)+fp/2, float64(o.Y)+fp/2
	sn, cs := math.Sincos(float64(o.V-24) * math.Pi / 16)
	r := int(math.Ceil(fp*.65)) + 4
	for y := max(0, int(cy)-r); y < min(c.n, int(cy)+r+1); y++ {
		for x := max(0, int(cx)-r); x < min(c.n, int(cx)+r+1); x++ {
			dx, dy := float64(x)+.5-cx, float64(y)+.5-cy
			along, across := math.Abs(dx*cs+dy*sn), math.Abs(-dx*sn+dy*cs)
			i := c.m.I(x, y)
			if open {
				if along <= fp*.153 && across <= math.Max(3.5, fp*.31) && isLandT(c.m.T[i]) {
					c.m.Occ[i] = 0
					c.m.T[i] = TDirt
					c.lanes[i] = true
				}
				continue
			}
			if along <= fp*.5+.67 && across <= math.Max(.80, fp*.103) && (o.K != mkPlaguehostGate || along > fp*.153) {
				c.m.Occ[i] = megaOcc
				c.lanes[i] = false
			}
		}
	}
}

func (c *mapCtx) frostwardBases251() {
	n := c.n
	s := n + 1
	mainland := skirmishMainland251(c.m)
	block := make([]int, s*s)
	for y := 0; y < n; y++ {
		row := 0
		for x := 0; x < n; x++ {
			if !mainland[y*n+x] {
				row++
			}
			block[(y+1)*s+x+1] = block[y*s+x+1] + row
		}
	}
	target := min(26, max(16, int(math.Round(float64(n)*.207))))
	var placed []Pt
	pad := 7
	for ; pad >= 4; pad-- {
		var pool []Pt
		for y := pad + 1; y < n-pad-1; y++ {
			for x := pad + 1; x < n-pad-1; x++ {
				a, b, u, v := x-pad, y-pad, x+pad+1, y+pad+1
				if block[v*s+u]-block[v*s+a]-block[b*s+u]+block[b*s+a] == 0 {
					pool = append(pool, Pt{x, y})
				}
			}
		}
		placed = c.iceChooseBases251(pool, 2*pad+1, target)
		if len(placed) != 0 {
			break
		}
	}
	if len(placed) == 0 {
		c.namedStarts()
		return
	}

	for id, p := range placed {
		c.starts[id] = Pt{p.X - 2, p.Y - 2}
		h := float64(c.m.Relief[p.Y*s+p.X])
		margin := pad + 4
		for dy := -margin; dy <= margin; dy++ {
			for dx := -margin; dx <= margin; dx++ {
				x, y := p.X+dx, p.Y+dy
				if !c.m.In(x, y) || !mainland[y*n+x] {
					continue
				}
				d := max(abs(dx), abs(dy))
				if d <= pad {
					c.lanes[y*n+x] = true
					if c.m.T[y*n+x] == TForest {
						c.m.T[y*n+x] = TSnow
					}
				}
				if d >= margin {
					continue
				}
				i := y*s + x
				w := reliefClamp(float64(margin-d) / 4)
				c.m.Relief[i] = uint8(math.Round(w*h + (1-w)*float64(c.m.Relief[i])))
			}
		}
	}
}

func (c *mapCtx) iceChooseBases251(pool []Pt, minGap, target int) []Pt {
	players := len(c.order)
	if len(pool) < players || players == 0 {
		return nil
	}
	var best []Pt
	bestGap, bestDrift := -1, math.Inf(1)

	for trial := 0; trial < players+30; trial++ {
		nearest := make([]int, len(pool))
		for i := range nearest {
			nearest[i] = c.n
		}
		set := make([]Pt, 0, players)
		gap := c.n
		for step := 0; step < players; step++ {
			want := c.starts[c.order[(trial+step)%players]]
			index := -1
			score := math.Inf(1)
			for j, p := range pool {
				if nearest[j] < minGap {
					continue
				}
				d := math.Hypot(float64(p.X-want.X-2), float64(p.Y-want.Y-2))
				value := d + float64(max(0, target-nearest[j]))*100
				if trial >= players {
					if step == 0 {
						index = (trial - players) * (len(pool) - 1) / 29
						break
					}
					value = -float64(nearest[j]) + .0001*d
				}
				if value < score {
					index, score = j, value
				}
			}
			if index < 0 {
				break
			}
			p := pool[index]
			gap = min(gap, nearest[index])
			set = append(set, p)
			for j, q := range pool {
				nearest[j] = min(nearest[j], max(abs(q.X-p.X), abs(q.Y-p.Y)))
			}
		}
		if len(set) != players {
			continue
		}
		assigned := make([]Pt, players)
		drift := 0.
		for step := 0; step < players; step++ {
			id := c.order[(trial+step)%players]
			want := c.starts[id]
			chosen, distance := 0, math.Inf(1)
			for i, p := range set {
				d := math.Hypot(float64(p.X-want.X-2), float64(p.Y-want.Y-2))
				if d < distance {
					chosen, distance = i, d
				}
			}
			drift += distance
			assigned[id] = set[chosen]
			set[chosen] = set[len(set)-1]
			set = set[:len(set)-1]
		}
		ranked := min(target, gap)
		if ranked > bestGap || ranked == bestGap && drift < bestDrift {
			bestGap, bestDrift, best = ranked, drift, assigned
		}
		if trial+1 >= players && bestGap == target {
			break
		}
	}
	return best
}
