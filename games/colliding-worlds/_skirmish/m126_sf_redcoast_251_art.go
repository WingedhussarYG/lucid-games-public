package main

import "math"

func redcoastMesh251(m *Mesh, v int) bool {
	if v < redcoastCapital251 || v > redcoastPalm251 {
		return false
	}
	c := city27Art{m: NewMesh(), variant: v}
	c.m.Begin(1)
	scale := .01
	shift := v3(0, 0, 0)
	switch v {
	case redcoastCapital251:
		c.hold()
		c.longhouse(-24, 5, .4, .45, 12, 9, 9)
		c.longhouse(23, 6, .4, -.42, 14, 9, 10)
		c.coastTent(-17, -19, 0, .27, 7, 9, 2)
		c.coastTent(18, -21, 0, -.35, 7, 8, 2)
		c.totem(-13, 15, 0, 11)
		c.brazier(13, 15, 0, 1.8)
		scale = .014
	case redcoastGate251:
		redcoastSouthGate251(&c)
	case redcoastTotems251:
		redcoastStiltHut251(&c, -16, -6, 13, 7, hexc(0x486e78))
		redcoastStiltHut251(&c, 17, 1, 10, 4, hexc(0x985a57))
		redcoastMask251(&c, 1, 19, 19)
		c.brazier(4, 9, 0, 1.6)
		scale = .014
	case redcoastRidge251:
		c.longhouse(-9, 3, 0, .23, 22, 17, 17)
		c.coastTent(17, -14, 0, -.39, 9, 12, 2)
		redcoastWatch251(&c, -18, -22, 18, 8)
		c.gateTower(24, 12, 0, 4.4, 13)
		c.totem(12, 20, 0, 12)
		c.brazier(1, 17, 0, 1.5)
		scale = .014
	case redcoastFort251:
		redcoastWestFort251(&c)
	case redcoastStilts251:
		redcoastStiltHut251(&c, -18, -3, 14, 8, hexc(0x477d80))
		redcoastStiltHut251(&c, 17, -12, 10, 6, hexc(0xa16a62))
		redcoastMask251(&c, 6, 12, 17)
		redcoastPier251(&c, 22, 12)
		redcoastPalmTree251(&c, -27, 15, 24, .42)
		scale = .014
	case redcoastAtoll251:
		redcoastStiltHut251(&c, 5, -9, 16, 10, hexc(0x387e83))
		for i := 0; i < 4; i++ {
			a := 2*math.Pi*float64(i)/4 + .23
			redcoastMask251(&c, 7+18*math.Cos(a), 8+15*math.Sin(a), 10+float64(i%2)*3)
		}
		redcoastPalmTree251(&c, -22, -11, 29, -.7)
		redcoastPalmTree251(&c, 25, 12, 24, .65)
		c.brazier(4, 9, 0, 1.75)
		scale = .014
	case redcoastCamp251:
		redcoastRockMouth251(&c, -12, -10, false)
		c.coastTent(12, 9, 0, .26, 9, 10, 1)
		for i := 0; i < 3; i++ {
			x, y := float64(7+i*7), float64(-9+i*2)
			c.post(v3(x, y, 0), v3(x, y, 8), .75, .55, city27Oak)
			c.beam(v3(x-2.5, y, 5.7), v3(x+2.5, y, 5.7), 1.1, 1, city27Bone)
			c.tier(x, y, 6.4, 1.5, 1.2, 2, 6, hexc(0xb98c53))
		}
		scale = .014
	case redcoastCrag251:
		redcoastRockMouth251(&c, 0, 0, true)
		scale = .020
	case redcoastMesa251:
		c.bluff(-9, 0, 0, 34, 23, 20, .29)
		c.bluff(6, -5, 10, 22, 17, 18, .6)
		c.bluff(26, 10, 0, 12, 9, 10, .97)
		c.bluff(-27, 12, 0, 10, 8, 6, .2)
	case redcoastRavine251:
		for _, d := range []float64{-1, 1} {
			c.bluff(d*25, -4, 0, 13, 34, 21+.8*d, .5+.2*d)
			c.bluff(d*26, -13, 12, 10, 18, 20+3*d, .8-.2*d)
			c.bluff(d*22, 19, 0, 9, 11, 10, .2)
		}
	case redcoastMast251:
		c.windTowers()

		shift = v3(3.5, 24, -8.8)
		scale = .016
	case redcoastBridge251:
		c.m.SetMat(MatPlank)
		for i := -13; i <= 13; i++ {
			x := float64(i) * 3.43
			z := 4.6 * (1 - math.Pow(float64(i)/14, 2))
			c.block(x, 0, z, 3.34, 20, 1.1, hexc(0x996d45))
			if i%4 == 0 {
				for _, d := range []float64{-1, 1} {
					c.post(v3(x, d*9, -1), v3(x, d*9, z+4.8), .75, .48, city27Oak)
				}
			}
		}
		for _, d := range []float64{-1, 1} {
			for i := -3; i < 3; i++ {
				x0, x1 := float64(4*i), float64(4*i+4)
				p := func(x float64) V3 { return v3(x*3.43, d*9, 4.6*(1-math.Pow(x/14, 2))+4.4) }
				c.post(p(x0), p(x1), .28, .28, hexc(0xaa9468))
			}
		}
	case redcoastPalm251:
		redcoastPalmTree251(&c, -13, 1, 30, -.4)
		redcoastPalmTree251(&c, 12, -6, 24, .71)
		redcoastPalmTree251(&c, 8, 10, 17, .12)
		scale = .020
	}
	c.m.Transform(func(p V3) V3 { return p.Add(shift).Mul(scale) })
	m.Parts = append(m.Parts, c.m.Parts...)
	m.ZBuf = true
	return true
}

func redcoastSouthGate251(c *city27Art) {
	for _, d := range []float64{-1, 1} {
		c.wall(v3(45*d, -8, 0), v3(26*d, -1, 0), 12, 6, true)
		c.gateTower(22*d, 0, 0, 8.5, 25)
		c.gateTower(42*d, -7, 0, 4.7, 13)
		c.tusk(v3(18*d, 7, 3), v3(13*d, 10, 16), v3(9*d, 10, 25), 1.65, false)
		c.tusk(v3(30*d, 1, 14), v3(33*d, 3, 23), v3(34*d, 3, 30), 1.35, true)
		c.brazier(12.8*d, 8, 0, 1.6)
	}
	c.m.SetMat(MatMetal)
	top := hexc(0x7b776a)
	c.m.Extrude(WorldFrame(), [][2]float64{{-24, 19}, {-16, 17}, {-8, 20}, {0, 19}, {8, 20}, {16, 17}, {24, 19}, {23, 25}, {13, 25}, {0, 28}, {-13, 25}, {-23, 25}}, -4.2, 4.2, .40, city27Iron, top)
	f := WorldFrame().At(0, 4.45, 24)
	c.banner(f, 5, 5.4, true)
}

func redcoastWatch251(c *city27Art, x, y, h, r float64) {
	c.m.SetMat(MatLog)
	for _, a := range []float64{-1, 1} {
		for _, b := range []float64{-1, 1} {
			c.post(v3(x+a*r, y+b*r, 0), v3(x+a*r*.75, y+b*r*.75, h+4), .86, .55, city27Oak)
		}
		c.beam(v3(x-r, y+a*r, 1), v3(x+r*.78, y+a*r*.78, h-1), .9, .86, city27Oak)
	}
	c.block(x, y, h, 2*r+2, 2*r+2, 1.5, hexc(0xa48153))
	for _, d := range []float64{-1, 1} {
		c.beam(v3(x-r, y+d*r, h+3), v3(x+r, y+d*r, h+3), .8, .8, city27Oak)
	}
	c.tier(x, y, h+7, r*1.52, r*.24, 5, 5, city27Hide)
	c.post(v3(x, y, h+8), v3(x, y, h+17), .50, .20, city27Bone)
}
func redcoastWestFort251(c *city27Art) {
	c.m.SetMat(MatCut)
	wall, shade := hexc(0x9b9a88), hexc(0x75796f)
	c.block(-5, -7, 0, 35, 26, 23, wall)
	c.block(-5, -7, 21.7, 36.8, 27.2, 2.3, shade)
	for _, p := range [][3]float64{{-24, -21, 28}, {15, -20, 22}, {-23, 8, 18}} {
		x, y, h := p[0], p[1], p[2]
		c.tier(x, y, 0, 6.1, 5.4, h, 8, wall)
		c.tier(x, y, h-1.7, 6.3, 6.3, 2.4, 8, shade)
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			c.block(x+5.3*math.Cos(a), y+5.3*math.Sin(a), h, 2.3, 2.3, 2.5, wall)
		}
	}
	for _, x := range []float64{-18, -11, -4, 3, 10} {
		c.block(x, -20, 24, 3.1, 2.8, 3.4, wall)
	}
	c.arch(WorldFrame().At(7, 16, 0), 5.4, 2.0, 4, 6.3, 4.5, wall)
	c.wall(v3(-25, 18, 0), v3(-2, 16, 0), 7.8, 4, false)
	c.wall(v3(18, 16, 0), v3(27, 6, 0), 4.7, 3.5, false)
	c.m.SetMat(MatCloth)
	c.m.Face(hexc(0x3c696c), v3(-10, 6.2, 19.3), v3(-3, 6.2, 19.3), v3(-3, 6.2, 13.3), v3(-6.1, 6.5, 10.4), v3(-10, 6.2, 13.3))
	c.m.SetMat(MatRock)
	for i := 0; i < 6; i++ {
		x, y := 19+float64(i%3)*2.9, 9+float64(i/3)*3.2
		c.block(x, y, 0, 3.5, 2.5, 2.1, shade)
	}
	c.m.Transform(func(p V3) V3 { return p.Mul(1.38) })
}
