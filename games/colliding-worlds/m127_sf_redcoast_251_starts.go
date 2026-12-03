package main

import "math"

func (c *mapCtx) redcoastStarts251(connected []bool) {
	n := c.n
	stride := n + 1
	sum := make([]int, stride*stride)
	for y := 0; y < n; y++ {
		row := 0
		for x := 0; x < n; x++ {
			if !connected[y*n+x] {
				row++
			}
			sum[(y+1)*stride+x+1] = sum[y*stride+x+1] + row
		}
	}
	space := func(x, y, r int) bool {
		a, b, u, v := x-r, y-r, x+r+1, y+r+1
		return sum[v*stride+u]-sum[b*stride+u]-sum[v*stride+a]+sum[b*stride+a] == 0
	}
	pad := min(7, max(5, n/23))
	pool := []Pt{}
	for ; pad >= 3; pad-- {
		for y := 8; y < n-8; y++ {
			for x := 8; x < n-8; x++ {
				if space(x, y, pad) {
					pool = append(pool, Pt{x, y})
				}
			}
		}
		if len(pool) >= len(c.starts) {
			break
		}
		pool = pool[:0]
	}
	if len(pool) == 0 {
		return
	}
	count := len(c.order)
	target := math.Min(24, float64(n)*.18)
	bestMin, bestTravel := -1., math.Inf(1)
	var chosen []Pt

	for trial := 0; trial < count*2; trial++ {
		picked := make([]Pt, count)
		used := []Pt{}
		least, travel := target, 0.
		for step := 0; step < count; step++ {
			id := c.order[(trial+step)%count]
			desired := c.starts[id]
			index := -1
			bestScore := math.Inf(1)
			for j, p := range pool {
				close := target
				for _, q := range used {
					close = math.Min(close, math.Hypot(float64(p.X-q.X), float64(p.Y-q.Y)))
				}
				d := math.Hypot(float64(p.X-desired.X-2), float64(p.Y-desired.Y-2))
				score := d + 1500*(target-close)
				if trial >= count && step > 0 {
					minDist := math.Inf(1)
					for _, q := range used {
						minDist = math.Min(minDist, math.Hypot(float64(p.X-q.X), float64(p.Y-q.Y)))
					}
					score = .08*d - minDist
				}
				if score < bestScore {
					bestScore, index = score, j
				}
			}
			p := pool[index]
			for _, q := range used {
				least = math.Min(least, math.Hypot(float64(p.X-q.X), float64(p.Y-q.Y)))
			}
			travel += math.Hypot(float64(p.X-desired.X-2), float64(p.Y-desired.Y-2))
			used = append(used, p)
			picked[id] = p
		}
		if least > bestMin+.0001 || (math.Abs(least-bestMin) <= .0001 && travel < bestTravel) {
			bestMin, bestTravel, chosen = least, travel, picked
		}
		if least >= target-.001 && trial >= count {
			break
		}
	}
	for id, p := range chosen {
		c.starts[id] = Pt{p.X - 2, p.Y - 2}
		flat := float64(c.m.Relief[p.Y*stride+p.X])
		for dy := -pad - 3; dy <= pad+3; dy++ {
			for dx := -pad - 3; dx <= pad+3; dx++ {
				x, y := p.X+dx, p.Y+dy
				if !c.m.In(x, y) || !connected[y*n+x] {
					continue
				}
				d := max(abs(dx), abs(dy))
				if d <= pad {
					if c.m.T[y*n+x] == TForest {
						c.m.T[y*n+x] = TGrass
					}
					c.lanes[y*n+x] = true
				}
				if d >= pad+3 {
					continue
				}
				j := y*stride + x
				w := reliefClamp(float64(pad+3-d) / 3)
				c.m.Relief[j] = uint8(math.Round(flat*w + float64(c.m.Relief[j])*(1-w)))
			}
		}
	}
}
