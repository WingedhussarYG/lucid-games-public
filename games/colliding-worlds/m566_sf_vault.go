package main

import "math"

func orvaneTempleObj(n int, big bool) megaObj {

	h := 3 * soridasTempleSpan(n)
	if !big {
		h /= 2
	}
	fp := (h + 1) / 2
	if big && fp%2 != n%2 {
		fp++
	}
	return megaObj{X: int16((n - fp) / 2), Y: int16((n - fp) / 2), FP: int8(fp), K: mkOrvane, H: int8(h), Big: big}
}

func soridasTempleSpan(n int) int {
	if n < 140 {
		return 10
	}
	return 12
}

func orvaneCells(o megaObj) []Pt {
	half := float64(o.H) / 4
	c := float64(o.FP) / 2
	var cells []Pt
	for y := 0; y < int(o.FP); y++ {
		for x := 0; x < int(o.FP); x++ {
			dx, dy := math.Abs(float64(x)+.5-c), math.Abs(float64(y)+.5-c)
			if math.Max(dx, dy) <= half && dx+dy <= 1.60*half {
				cells = append(cells, Pt{int(o.X) + x, int(o.Y) + y})
			}
		}
	}
	return cells
}

func (mp *megaPlacer) orvaneClearings(o megaObj) {
	for _, p := range []struct{ x, y, rad int }{
		{int(o.X) - 3, mp.n / 2, 2}, {mp.n / 2, int(o.Y+int16(o.FP)) + 3, 2},
	} {
		mp.orvaneKeep(p.x, p.y, p.rad)
	}
	if mp.g.S.Mode == "koth" {
		mp.orvaneKeep(int(o.X)+int(o.FP)+6, mp.n/2, 6)
	}
}

func (mp *megaPlacer) orvaneKeep(cx, cy, rad int) {
	for y := cy - rad; y <= cy+rad; y++ {
		for x := cx - rad; x <= cx+rad; x++ {
			if mp.m.In(x, y) {
				mp.keep[mp.m.I(x, y)] = true
			}
		}
	}
}

func (c *mapCtx) orvaneStarts(o megaObj) {
	center, radius := float64(c.n)/2, float64(o.FP)/2+13
	allowed := func(x, y int) bool {
		if math.Hypot(float64(x)-center, float64(y)-center) < radius {
			return false
		}
		return c.g.S.Mode != "koth" || math.Hypot(float64(x)-float64(int(o.X)+int(o.FP)+6), float64(y)-center) >= 12
	}
	for i, s := range c.starts {
		if allowed(s.X+2, s.Y+2) {
			continue
		}
		best, score := s, math.Inf(1)
		for y := 7; y < c.n-7; y++ {
			for x := 7; x < c.n-7; x++ {
				if !allowed(x, y) || !isLandT(c.at(x, y)) {
					continue
				}
				d := math.Hypot(float64(x-2-s.X), float64(y-2-s.Y))
				for j, other := range c.starts {
					if i != j {
						d += 20 * math.Max(0, 22-math.Hypot(float64(x-2-other.X), float64(y-2-other.Y)))
					}
				}
				if d < score {
					best, score = Pt{x - 2, y - 2}, d
				}
			}
		}
		c.starts[i] = best
	}
}

func (c *mapCtx) orvaneTemples() {
	o := orvaneTempleObj(c.n, true)
	c.orvaneStarts(o)
	mp := &megaPlacer{g: c.g, m: c.m, n: c.n, starts: c.starts, clear: 15,
		keep: make([]bool, len(c.m.T)), space: make([]int16, len(c.m.T))}
	mp.orvaneClearings(o)
	mp.base, mp.reach = mp.conn()
	mp.commit(o, megaCells(o), 6, 0)

	n := clampi(int(math.Round(float64(c.n*c.n)/4700)), 3, 8)
	small := orvaneTempleObj(c.n, false)
	start := c.r.Float64() * 2 * math.Pi
	placed := 0
	for i := 0; i < n; i++ {
		for j := 0; j < 55; j++ {
			a := start + (float64(i)+c.r.Float64()*.85)*2*math.Pi/float64(n)
			d := float64(c.n) * (.23 + .37*c.r.Float64())
			small.X = int16(math.Floor(c.c + math.Cos(a)*d - float64(small.FP)/2))
			small.Y = int16(math.Floor(c.c + math.Sin(a)*d - float64(small.FP)/2))
			if mp.try(small, 6, 0) {
				placed++
				break
			}
		}
	}
	for y := 3; y < c.n-int(small.FP)-2 && placed < n; y += 3 {
		for x := 3; x < c.n-int(small.FP)-2 && placed < n; x += 3 {
			small.X, small.Y = int16(x), int16(y)
			if mp.try(small, 6, 0) {
				placed++
			}
		}
	}
}
