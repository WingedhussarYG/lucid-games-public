package main

import "math"

// 시작 위치와 사건 좌표에 맞춘 전장. 도로는 숲을 비우지만 물·산봉우리를 지우지 않는다.
func bruceTerrain54(c *mapCtx, mission int) {
	p := func(x, y float64) fpt { return fpt{c.sc(x), c.sc(y)} }
	road := func(points ...fpt) {
		for k := 1; k < len(points); k++ {
			a, b := points[k-1], points[k]
			steps := int(math.Hypot(b.X-a.X, b.Y-a.Y)*2) + 1
			for j := 0; j <= steps; j++ {
				f := float64(j) / float64(steps)
				c.stamp(a.X+(b.X-a.X)*f, a.Y+(b.Y-a.Y)*f, 3.5, TDirt, func(t Terrain) bool { return !t.Water() })
			}
		}
	}
	switch mission {
	case 0:
		c.peakRidge(p(.62, .10), p(.62, .51), 4, 1, true)
		road(p(.25, .72), p(.46, .5), p(.3, .3), p(.15, .18))
		road(p(.78, .72), p(.46, .5), p(.52, .22))
	case 1:
		c.blob(c.sc(.58), c.sc(.62), c.sc(.15), TWater, .15)
		c.raise(c.sc(.48), c.sc(.3), 20, .35)
		road(p(.18, .68), p(.27, .45), p(.48, .3), p(.74, .5))
	case 2:
		// 습지와 도랑 사이의 중앙 통로. 무작위 지상 연결이 뚫지 못하게 한다.
		for y := 0; y < c.n; y++ {
			for x := int(c.sc(.46)); x <= int(c.sc(.54)); x++ {
				if y < int(c.sc(.465)) || y > int(c.sc(.535)) {
					c.set(x, y, TWater)
				}
			}
		}
		road(p(.23, .5), p(.77, .5))
	case 3:
		c.raise(c.sc(.62), c.sc(.3), 28, .25)
		road(p(.18, .65), p(.27, .25), p(.73, .27))
		road(p(.18, .65), p(.77, .72), p(.73, .27))
	case 4:
		c.peakRidge(p(.48, .27), p(.48, .99), 4, 0, false)
		c.raise(c.sc(.72), c.sc(.57), 30, .55)
		road(p(.18, .7), p(.28, .2), p(.48, .15), p(.72, .25), p(.72, .57))
	case 5:
		c.river([]fpt{p(.55, 0), p(.58, .35), p(.54, .65), p(.62, 1)}, 2, 0, TWater)
		c.fords = append(c.fords, [3]float64{c.sc(.57), c.sc(.36), 8}, [3]float64{c.sc(.55), c.sc(.65), 8})
		road(p(.23, .4), p(.42, .23), p(.57, .36), p(.77, .55))
		road(p(.23, .4), p(.55, .65), p(.7, .8), p(.77, .55))
	case 6:
		for y := int(c.sc(.82)); y < c.n; y++ {
			for x := 0; x < c.n; x++ {
				c.set(x, y, TWater)
			}
		}
		road(p(.18, .28), p(.35, .45), p(.76, .38))
		road(p(.35, .45), p(.32, .77), p(.75, .78), p(.76, .38))
	case 7:
		c.peakRidge(p(.52, .29), p(.52, .49), 3, 0, false)
		c.peakRidge(p(.52, .59), p(.52, .88), 3, 0, false)
		c.raise(c.sc(.65), c.sc(.45), 28, .65)
		road(p(.18, .62), p(.3, .2), p(.5, .18), p(.72, .45))
		road(p(.18, .62), p(.52, .54), p(.72, .45), p(.78, .78))
	case 8:
		c.river([]fpt{p(.48, 0), p(.51, .36), p(.46, .65), p(.51, 1)}, 2, 0, TWater)
		c.fords = append(c.fords, [3]float64{c.sc(.5), c.sc(.25), 8}, [3]float64{c.sc(.47), c.sc(.7), 8})
		road(p(.2, .15), p(.2, .25), p(.5, .25), p(.73, .2), p(.87, .48), p(.73, .73))
		road(p(.73, .73), p(.47, .7), p(.2, .25))
	}
}
