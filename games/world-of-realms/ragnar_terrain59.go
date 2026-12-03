package main

import "math"

func ragnarTerrain59(c *mapCtx, m *Mission) {
	n := float64(c.n)
	for i, t := range c.g.Map.T {
		if t.Water() {
			c.g.Map.T[i] = TGrass
		}
	}
	if m.MI == 0 || m.MI == 2 || m.MI == 3 {
		for y := int(n * .68); y < c.n; y++ {
			for x := 0; x < c.n; x++ {
				c.set(x, y, TWater)
			}
		}
	} else if m.MI == 1 {
		// A navigable continuous Seine. No automatic land bridge can seal it.
		for y := int(n * .43); y <= int(n*.57); y++ {
			for x := 0; x < c.n; x++ {
				c.set(x, y, TWater)
			}
		}
	} else {
		c.raise(n*.50, n*.49, 22, .28)
		if m.MI == 6 {
			c.river([]fpt{{n * .55, 0}, {n * .55, n * .6}, {n * .66, n}}, 2, 0, TWater)
			c.fords = append(c.fords, [3]float64{n * .55, n * .16, 9}, [3]float64{n * .55, n * .4, 9}, [3]float64{n * .55, n * .57, 9})
		}
	}
	points := []fpt{regionAt(c.n, m.scn.AtS)}
	for _, f := range m.facs {
		points = append(points, regionAt(c.n, f.At))
	}
	for _, at := range m.ragnarPoints59() {
		points = append(points, regionAt(c.n, at))
	}
	for _, p := range points {
		c.stamp(p.X, p.Y, 8, TDirt, func(t Terrain) bool { return !t.Water() })
	}
	// Clear several routes, retaining river banks and a broad band of natural forest.
	for k := 1; k < len(points); k++ {
		a, b := points[0], points[k]
		steps := int(math.Hypot(b.X-a.X, b.Y-a.Y)*2) + 1
		for j := 0; j <= steps; j++ {
			f := float64(j) / float64(steps)
			c.stamp(a.X+(b.X-a.X)*f, a.Y+(b.Y-a.Y)*f, 3, TDirt, func(t Terrain) bool { return !t.Water() })
		}
	}
}
