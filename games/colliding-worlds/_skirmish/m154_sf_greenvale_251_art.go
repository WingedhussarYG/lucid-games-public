package main

import "math"

func tusevoArt251(m *Mesh, o megaObj) bool {
	if o.K != mkRainkeep && (o.K < mkTusevoVillage251 || o.K > mkTusevoGarrison251) {
		return false
	}
	if o.K == mkRainkeep && o.V == 0 {
		return false
	}
	c := city27Art{m: NewMesh(), variant: int(o.V)}
	switch o.K {
	case mkRainkeep:
		tusevoCity251(&c)
	case mkTusevoVillage251:
		tusevoVillage251(&c)
	case mkTusevoAbbey251:
		tusevoAbbey251(&c)
	case mkTusevoLogging251:
		tusevoLogging251(&c)
	case mkTusevoTower251:
		tusevoTower251(&c, int(o.V))
	case mkTusevoFarm251:
		tusevoFarm251(&c, int(o.V))
	case mkTusevoCairn251:
		tusevoCairn251(&c)
	case mkTusevoBridge251:
		tusevoBridge251(&c, int(o.V))
	case mkTusevoRock251:
		tusevoRidge251(&c, int(o.V))
	case mkTusevoMine251:
		tusevoMine251(&c)
	case mkTusevoGarrison251:
		tusevoGarrison251(&c)
	}
	c.m.Transform(func(p V3) V3 { return p.Mul(.01) })
	m.ZBuf = true
	m.Parts = append(m.Parts, c.m.Parts...)
	return true
}

func tusevoCity251(c *city27Art) {
	stone, trim := city27Stone, city27Trim
	c.m.SetMat(MatStone)

	c.floor(.02, 1.28, hexc(0x596464), hexc(0x497884), [2]float64{-28, -27}, [2]float64{-14, -43}, [2]float64{21, -47}, [2]float64{41, -34}, [2]float64{46, -5}, [2]float64{40, 19}, [2]float64{23, 29}, [2]float64{-4, 28}, [2]float64{-24, 16})
	districts := [][][2]float64{
		{{-24, -25}, {-15, -38}, {-1, -40}, {1, -26}, {-5, -22}, {-19, -20}},
		{{-20, -16}, {-4, -20}, {4, -19}, {5, -10}, {-4, -2}, {-20, -1}, {-23, -7}},
		{{5, -39}, {19, -43}, {32, -37}, {39, -28}, {32, -17}, {12, -16}, {5, -23}},
		{{10, -12}, {31, -14}, {39, -18}, {41, -7}, {36, 1}, {20, 1}, {9, -3}},
		{{-20, 3}, {-6, 3}, {2, 8}, {3, 18}, {-2, 24}, {-15, 19}, {-21, 13}},
		{{0, .5}, {8, -6}, {18, 4}, {21, 16}, {18, 26}, {6, 25}, {5, 15}, {6, 5}},
		{{22, 5}, {37, 4}, {40, 12}, {34, 19}, {23, 24}, {25, 15}},
	}
	for j, p := range districts {
		c.floor(1.30, .97, hexc(0x798782), []RGB{hexc(0xa89b82), hexc(0xb8aa8d), hexc(0xac9d88)}[j%3], p...)
	}
	for _, b := range [][3]float64{{-12, 1, 0}, {2, -23, -.45}, {7, -12, -.74}, {18, 2, -.60}, {3, 6, .68}, {23, 15, 1.45}} {
		f := WorldFrame().At(b[0], b[1], 1.43).Yaw(b[2])
		c.boxAt(f, 0, 0, .91, 2.55, 5.6, .48, trim)
		for _, d := range []float64{-1, 1} {
			c.boxAt(f, d*1.27, 0, 1.35, .24, 5.75, .50, stone)
		}
	}
	c.harbour()
	c.keep()
	c.cathedral()
	c.heroGate()

	for _, h := range [][6]float64{
		{-18, -28, .27, 6.9, 5, 4.0}, {-13, -32, .11, 5.8, 4.4, 4.6}, {-5, -35, -.20, 6.1, 4.2, 4.4},
		{-15, 5, .36, 5.8, 3.6, 3.8}, {-18, 10, .1, 5.4, 3.9, 4.5}, {-10, 5, .14, 5.1, 3.7, 3.6},
		{8, 13, -.11, 4.5, 3.4, 3.8}, {16, 17, .35, 5.1, 3.8, 4.2}, {11, 21, -.15, 4.7, 3.3, 3.6},
		{30, 8, .35, 6.7, 4, 4.8}, {25, 7, -.10, 4.8, 3.7, 3.6}, {34, 10, 1.22, 5.7, 4.1, 3.8},
		{29, -4, -.23, 5.6, 3.8, 4.3}, {35, -10, 1.35, 6.7, 3.6, 4.7}, {19, -5, .08, 5.8, 3.8, 3.5},
	} {
		col := city27Slate
		switch {
		case h[1] < -20:
			col = hexc(0x78675c)
		case h[0] < 0:
			col = hexc(0x695e94)
		case h[0] > 23:
			col = hexc(0x806b62)
		}
		c.stormHouse(h[0], h[1], 2.29, h[2], h[3], h[4], h[5], col)
	}

	c.stormTower(-9.1, 15.4, 2.25, 3.0, 12.4, false)
	for _, p := range [][4]float64{{14.2, 3.55, 3.08, .8}, {15.0, 3.45, 1.22, 4.3}, {19.1, 1.22, .10, 2.2}} {
		c.tier(-9.1, 15.4, p[0], p[1], p[2], p[3], 10, hexc(0x68618e))
	}
	c.tier(-9.1, 15.4, 15.0, 3.52, 3.43, .37, 10, city27Gold)

	c.stormHouse(-1.0, -29.2, 2.3, -.18, 6.6, 5.0, 4.4, hexc(0x677379))
	for _, p := range [][2]float64{{-3, -30.6}, {1.1, -31.3}} {
		c.tier(p[0], p[1], 2.25, 1.00, .77, 9.15, 8, hexc(0x706458))
		c.tier(p[0], p[1], 10.8, 1, .94, .66, 8, city27Iron)
	}

	for j := 0; j < 4; j++ {
		f := WorldFrame().At(8.5+float64(j%2)*4.35, 6.9+float64(j/2)*2.65, 2.29)
		c.boxAt(f, 0, 0, 0, 2.8, 1.85, .50, city27Oak)
		for _, d := range []float64{-1, 1} {
			c.post(f.P(d*1.32, 0, .45), f.P(d*1.32, 0, 2.18), .10, .08, city27Oak)
		}
		c.gable(f.At(0, 0, 2.16), 3.4, 2.35, .68, []RGB{hexc(0x4a79a4), hexc(0xb8884a)}[j%2], city27Oak)
	}
	c.m.SetMat(MatStone)
	segments := [][][2]float64{
		{{-20, 15}, {-12, 23}, {-1, 28}, {8.8, 26}},
		{{19.3, 26}, {27, 26.5}, {40, 18}, {44, 1}, {41, -28}, {30, -39}, {17, -44}},
		{{-21, -25}, {-13, -38}, {1, -42}},
	}
	for _, line := range segments {
		for i := 1; i < len(line); i++ {
			a, b := line[i-1], line[i]
			c.wall(v3(a[0], a[1], 2.1), v3(b[0], b[1], 2.1), 4.8, 1.75, false)
			if i < len(line)-1 {
				c.stormTower(b[0], b[1], 2.2, 1.58, 5.8, false)
			}
		}
	}
}

func tusevoYard251(c *city27Art, col RGB) {
	c.m.SetMat(MatStone)
	c.floor(.02, .52, col.Scale(.8), col, [2]float64{-40, -12}, [2]float64{-26, -31}, [2]float64{17, -34}, [2]float64{41, -15}, [2]float64{38, 17}, [2]float64{16, 29}, [2]float64{-30, 26})
}
func tusevoFence251(c *city27Art, ax, ay, bx, by float64, n int) {
	a, b := v3(ax, ay, .5), v3(bx, by, .5)
	c.m.SetMat(MatPlank)
	for i := 0; i <= n; i++ {
		p := lerp3(a, b, float64(i)/float64(n))
		c.post(p, p.Add(v3(0, 0, 4.2)), .63, .53, city27Oak)
	}
	for _, h := range []float64{1.4, 3.1} {
		c.beam(a.Add(v3(0, 0, h)), b.Add(v3(0, 0, h)), .57, .47, city27Oak)
	}
}

func tusevoVillage251(c *city27Art) {
	tusevoYard251(c, hexc(0x95875e))

	c.stormHouse(-8, -11, .6, .18, 28, 15, 13.0, hexc(0x4d637a))
	c.stormHouse(1, -5, .6, 1.64, 16, 13, 11.0, hexc(0x586c77))
	c.stormHouse(25, 3, .6, -.50, 14, 11, 8, hexc(0x805846))
	c.m.SetMat(MatStone)
	c.tier(-23, 8, .57, 3.3, 3.0, 2.72, 9, city27Stone)
	c.tier(-23, 8, 3.28, 3.11, 3.11, .54, 9, city27Trim)
	c.tier(-23, 8, 3.72, 2.27, 2.27, .15, 9, hexc(0x385659))
	for _, d := range []float64{-1, 1} {
		c.post(v3(-23+3*d, 8, 2.61), v3(-23+3*d, 8, 8.1), .4, .37, city27Oak)
	}
	c.gable(WorldFrame().At(-23, 8, 8.1), 8.2, 7, 2.3, city27Slate, city27Oak)
	c.floor(.58, .18, city27Shade, hexc(0x75654e), [2]float64{14, 8}, [2]float64{31, 6}, [2]float64{35, 13}, [2]float64{28, 18}, [2]float64{14, 15})
	c.block(21, 12, .78, 4.8, 3.7, 3.3, hexc(0x4f4c48))
	c.tier(22, 12, 4.10, 1.06, .77, .48, 8, hexc(0xc5803f))
	tusevoFence251(c, -36, -10, -32, 13, 4)
}

func tusevoAbbey251(c *city27Art) {
	tusevoYard251(c, hexc(0x8c9268))
	c.m.SetMat(MatCut)
	f := WorldFrame().At(-1, -2, .58)
	c.boxAt(f, 0, 0, 0, 20, 32, 12, city27Stone)
	c.gable(f.At(0, 0, 12), 22, 34, 8, city27Slate, city27Trim)
	c.boxAt(f, 0, -8, 0, 32, 10.5, 9.2, city27Stone)
	c.gable(f.At(0, -8, 9.2).Yaw(math.Pi/2), 12, 34, 5.1, city27Slate, city27Trim)
	for _, d := range []float64{-1, 1} {
		for _, y := range []float64{-10, 0, 10} {
			q := f.At(10.1*d, y, 0).Yaw(d * math.Pi / 2)
			c.boxAt(q, 0, 0, 0, 1.45, 3.15, 8.4, city27Trim)
			c.lancet(q, 2.8, .08, 3.1, 1.92, 4.9, city27Glass)
		}
	}
	c.stormTower(-9, 10, .6, 3.45, 14.7, true)
	c.stormTower(5, 11, .6, 4.0, 18.8, true)
	c.arch(f.At(0, 16.1, .1), 2.9, .9, 2.3, 3.7, 3.0, city27Trim)
	for _, p := range [][2]float64{{-24, -8}, {-24, 4}, {-16, -18}} {
		c.stormHouse(p[0], p[1], .6, .20, 10, 7.7, 5.3, hexc(0x64758b))
	}
	tusevoFence251(c, 16, -22, 28, 1, 4)
}

func tusevoLogging251(c *city27Art) {
	tusevoYard251(c, hexc(0x897958))
	c.stormHouse(-12, -10, .55, -.19, 23, 14, 8.4, hexc(0x76644a))
	c.stormHouse(-24, 5, .55, .42, 13, 8, 6.9, hexc(0x707467))
	c.m.SetMat(MatPlank)

	for j := 0; j < 2; j++ {
		for i := 0; i < 5-j; i++ {
			y := float64(i)*3.7 - float64(j)*1.66 - 8
			z := 2.39 + float64(j)*3.2
			a, b := v3(7, y, z), v3(32-float64(i%2)*2, y+2.2, z)
			c.post(a, b, 1.86, 1.76, hexc(0x66533b))
			c.post(b, b.Add(v3(.18, .016, 0)), 1.65, 1.65, hexc(0xbb9a60))
		}
	}
	for _, p := range []V3{v3(4, 12, .5), v3(16, 12, .5)} {
		c.post(p, p.Add(v3(0, 0, 15)), 1.15, .80, city27Oak)
	}
	c.beam(v3(2, 12, 15), v3(23, 12, 19), 1.55, 1.55, city27Oak)
	c.beam(v3(5, 12, 6), v3(15, 12, 16.7), .94, .90, city27Oak)
	c.post(v3(21, 12, 18.3), v3(21, 12, 7.8), .15, .15, city27Iron)
}

func tusevoTower251(c *city27Art, variant int) {
	c.m.SetMat(MatStone)
	c.tier(0, 0, 0, 18, 15, 2, 10, city27Shade)
	if variant == 0 {
		c.stormTower(0, 0, 2, 10, 46, true)
		c.tier(0, 0, 40, 12.3, 13.1, 2.3, 10, hexc(0xada183))
		for _, d := range []float64{-1, 1} {
			c.stormHouse(11*d, 4, .9, .15*d, 9.2, 8.5, 7.6, hexc(0x62628b))
		}
	} else {
		c.stormTower(0, 0, 2, 11, 34, false)
		c.stormHouse(-10, 4, .7, .25, 10, 9, 7.2, city27Slate)
		c.banner(WorldFrame().At(0, 11, 28), 4.2, 9, false)
	}
}

func tusevoFarm251(c *city27Art, variant int) {
	tusevoYard251(c, hexc(0x928259))
	c.stormHouse(-15, -13, .57, -.20, 19, 12, 8.3, []RGB{hexc(0x7c6353), hexc(0x787267), hexc(0x99725a)}[variant%3])
	c.m.SetMat(MatPlank)
	for j := 0; j < 4; j++ {
		x := float64(j)*7 + 2
		c.block(x, 3, 0, 4.7, 30, .70, hexc(0x685342))
		if variant == 1 {
			for _, d := range []float64{-1, 1} {
				c.post(v3(x, 3+d*15, .6), v3(x, 3+d*15, 5.4), .5, .42, city27Oak)
			}
			c.beam(v3(x, -12, 4.2), v3(x, 18, 4.2), .22, .22, city27Iron)
		}
		for i := 0; i < 6; i++ {
			y := -9.5 + float64(i)*4.6
			col := []RGB{hexc(0xaca557), hexc(0x556744), hexc(0xb77a36)}[variant%3]
			h := []float64{2.0, 3.9, 1.7}[variant%3]
			c.tier(x, y, .68, 1.48, 1.12, h, 6, col)
		}
	}
	tusevoFence251(c, -34, 16, -8, 23, 4)
	tusevoFence251(c, 28, -17, 30, 14, 4)
}

func tusevoCairn251(c *city27Art) {
	c.m.SetMat(MatStone)
	c.tier(0, 0, 0, 16.5, 14.2, 3.6, 7, hexc(0x82765d))
	for i := 0; i < 5; i++ {
		a := 2*math.Pi*float64(i)/5 + .4
		c.tier(math.Cos(a)*7.4, math.Sin(a)*7.4, 3.5, 3.6, 2.0, 4.9+float64(i%3)*1.4, 6, hexc(0x9a957c))
	}
	c.tier(0, 0, 3.5, 4.8, 3.2, 19.4, 5, hexc(0xb1ada1))
	c.tier(0, 0, 22.8, 3.25, .75, 3.4, 5, hexc(0xc1bcb1))
}

func tusevoBridge251(c *city27Art, variant int) {
	angle := []float64{-.075, 1.31, .25}[variant%3]
	f := WorldFrame().Yaw(angle)
	c.m.SetMat(MatStone)
	for _, x := range []float64{-24, 0, 24} {
		c.arch(f.At(x, 0, 0), 9.4, 2.6, 20, 1.0, 5.2, city27Stone)
	}
	c.boxAt(f, 0, 0, 7.8, 77, 21.6, 1.85, city27Stone)
	for _, d := range []float64{-1, 1} {
		c.boxAt(f, 0, d*10.15, 9.60, 76, 1.18, 2.05, city27Trim)
		for _, x := range []float64{-36, -12, 12, 36} {
			c.boxAt(f, x, d*10.1, 9.62, 2.2, 2.2, 2.85, city27Trim)
		}
	}
}

func tusevoCrag251(c *city27Art, x, y, rx, ry, h, phase float64) {
	c.m.SetMat(MatStone)
	var base, shoulder [9]V3
	for j := range base {
		a := 2*math.Pi*float64(j)/float64(len(base)) + phase
		s := 1 + .13*math.Sin(3.2*a+phase)
		base[j] = v3(x+rx*math.Cos(a)*s, y+ry*math.Sin(a)*s, .08)
		shoulder[j] = v3(x+rx*(.51*math.Cos(a)+.09), y+ry*.55*math.Sin(a), h*(.50+.24*math.Sin(2*a+phase)))
	}
	peak := v3(x+rx*.14, y-ry*.19, h)
	for j, p := range base {
		k := (j + 1) % len(base)
		dark := hexc(0x686e5a).Mix(hexc(0x92927b), .48+.29*math.Sin(float64(j)+phase))
		c.m.Face(dark, p, base[k], shoulder[k], shoulder[j])
		c.m.Face(dark.Mix(hexc(0xb7b09e), .57), shoulder[j], shoulder[k], peak)
	}
}
func tusevoRidge251(c *city27Art, variant int) {
	a := float64(variant) * .39
	tusevoCrag251(c, -6, 2, 30, 21, 23+float64(variant)*1.5, a)
	tusevoCrag251(c, 14, 5, 18, 17, 15, a+.63)
	tusevoCrag251(c, -19, -7, 15, 17, 15, a+.45)
}
func tusevoMine251(c *city27Art) {
	tusevoCrag251(c, -2, -6, 33, 23, 20, .36)
	c.m.SetMat(MatPlank)

	c.block(0, 11, 1, 12.7, 2.5, 8, hexc(0x352f28))
	for _, d := range []float64{-1, 1} {
		c.beam(v3(d*7.3, 12, 0), v3(d*6.0, 12, 10.3), 1.7, 1.8, city27Oak)
		c.beam(v3(d*3.2, 11, .6), v3(d*3.2, 29, .6), .30, .4, city27Iron)
	}
	c.beam(v3(-8.0, 12, 10), v3(8.0, 12, 10), 1.95, 2.2, city27Oak)
	for j := 0; j < 6; j++ {
		c.block(0, 13.0+float64(j)*2.6, .20, 8.5, .66, .42, city27Oak)
	}
}
func tusevoGarrison251(c *city27Art) {
	tusevoYard251(c, hexc(0x8b8e76))
	c.stormHouse(4, -7, .6, -.07, 23, 14, 11, city27Slate)
	c.stormTower(-9, -11, .6, 7.2, 21.2, false)
	c.stormTower(13, -11, .6, 5.9, 17.0, false)
	for _, s := range [][4]float64{{-24, -14, -24, 12}, {-24, 12, -4, 16}, {7, 16, 24, 11}, {24, 11, 24, -12}} {
		c.wall(v3(s[0], s[1], .59), v3(s[2], s[3], .59), 5.0, 1.7, false)
	}
	c.arch(WorldFrame().At(1.5, 16, .60), 3.1, .92, 2.5, 3.6, 2.6, city27Trim)
}
