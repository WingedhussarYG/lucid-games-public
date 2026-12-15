package main

import "math"

func redcoastStiltHut251(c *city27Art, x, y, r, h float64, hide RGB) {
	c.m.SetMat(MatLog)
	for i := 0; i < 6; i++ {
		a := float64(i)*math.Pi/3 + .22
		co, si := math.Cos(a), math.Sin(a)
		c.post(v3(x+co*r*.91, y+si*r*.88, 0), v3(x+co*r*.68, y+si*r*.68, h+4.8), r*.086, r*.058, city27Oak)
	}
	c.tier(x, y, h-.85, r*.93, r*1.07, 1.3, 8, hexc(0xa28153))
	f := WorldFrame().At(x, y, h)
	c.m.SetMat(MatPlank)
	c.skin(f, 8, []city27Ring{{r * .83, r * .77, .4}, {r * .74, r * .68, 5}}, hexc(0x856a48), false)
	c.m.SetMat(MatCloth)
	var lower, mid, cap [8]V3
	for i := range lower {
		a := float64(i)*math.Pi/4 + .22
		co, si := math.Cos(a), math.Sin(a)
		skirt := 1.25
		if i%2 == 0 {
			skirt = 1.43
		}
		lower[i] = f.P(r*skirt*co, r*skirt*.90*si, 3.2+math.Mod(float64(i), 2)*2.5)
		mid[i] = f.P(r*.54*co-.06*r, r*.54*si, 8+r*.32)
		cap[i] = f.P(r*.09*co-.12*r, r*.09*si, 11+r*.64)
	}
	for i := range lower {
		j := (i + 1) % len(lower)
		c.m.Face(hide.Scale(.85+.04*float64(i%4)), lower[i], lower[j], mid[j], mid[i])
		c.m.Face(hide.Scale(1.02), mid[i], mid[j], cap[j], cap[i])
		c.post(lower[i], mid[i], .28, .17, hexc(0xc0ac7c))
	}
	c.m.Face(hide, cap[:]...)
	for _, d := range []float64{-1, 1} {
		c.tusk(f.P(d*r*.72, r*.66, 2), f.P(d*r*.92, r*.67, 7), f.P(d*r*.89, r*.70, 11), r*.082, false)
	}
	for i := 0; i < 4; i++ {
		c.block(x, y+r*.81+float64(i)*1.75, math.Max(0, h-1.7*float64(i)-1.2), r*.68, 2.2, 1.15, city27Oak)
	}
}
func redcoastMask251(c *city27Art, x, y, h float64) {
	c.m.SetMat(MatLog)
	c.post(v3(x, y, 0), v3(x, y, h), h*.087, h*.053, city27Oak)
	f := WorldFrame().At(x, y+.2, h*.55)
	face := [][2]float64{{0, -.34 * h}, {-.19 * h, -.11 * h}, {-.21 * h, .21 * h}, {0, .36 * h}, {.21 * h, .21 * h}, {.19 * h, -.11 * h}}
	c.m.Extrude(f, face, -.08*h, .08*h, .01*h, hexc(0x426364), hexc(0x65a5a0))
	for _, d := range []float64{-1, 1} {
		c.m.Face(hexc(0xf3bc65), f.P(d*h*.025, h*.091, h*.054), f.P(d*h*.167, h*.091, h*.102), f.P(d*h*.12, h*.091, h*.015))
		c.tusk(f.P(d*.14*h, .04*h, -.12*h), f.P(d*.21*h, .08*h, -.03*h), f.P(d*.25*h, .09*h, .11*h), .034*h, false)
		c.m.Face(hexc(0xa75b4b), f.P(d*.03*h, 0, .24*h), f.P(d*.26*h, 0, .53*h), f.P(d*.12*h, 0, .22*h))
	}
}
func redcoastPalmTree251(c *city27Art, x, y, h, turn float64) {
	c.m.SetMat(MatLog)
	start := v3(x, y, 0)
	elbow := v3(x+math.Cos(turn)*h*.075, y+math.Sin(turn)*h*.075, h*.45)
	top := v3(x+math.Cos(turn)*h*.18, y+math.Sin(turn)*h*.18, h)
	c.post(start, elbow, h*.060, h*.047, hexc(0x886d49))
	c.post(elbow, top, h*.047, h*.035, hexc(0xa08050))
	c.m.SetMat(MatLeaf)
	for j := 0; j < 9; j++ {
		a := float64(j)*2*math.Pi/9 + turn
		out := v3(math.Cos(a), math.Sin(a), 0)
		side := v3(-out.Y, out.X, 0)
		mid := top.Add(out.Mul(h * .27)).Add(v3(0, 0, h*.085))
		tip := top.Add(out.Mul(h * (.46 + .04*float64(j%2)))).Add(v3(0, 0, -h*(.14+.04*float64(j%3))))
		c.m.Face(hexc(0x486e42), top, mid.Add(side.Mul(h*.055)), tip, mid)
		c.m.Face(hexc(0x618c50), top, mid, tip, mid.Sub(side.Mul(h*.067)))
		for k := 1; k <= 4; k++ {
			t := float64(k) / 5
			p := lerp3(mid, tip, t)
			for _, d := range []float64{-1, 1} {
				c.m.Face(hexc(0x537a48), p, lerp3(p, tip, .20), p.Add(out.Mul(h*.056)).Add(side.Mul(d*h*.080*(1-.42*t))).Add(v3(0, 0, -.035*h)))
			}
		}
	}
}
func redcoastPier251(c *city27Art, x, y float64) {
	c.m.SetMat(MatPlank)
	for i := 0; i < 7; i++ {
		c.block(x, y+float64(i)*2.3, 2.4, 8, 2.2, .9, city27Oak)
		if i%3 == 0 {
			for _, d := range []float64{-1, 1} {
				c.post(v3(x+3.2*d, y+float64(i)*2.3, -.2), v3(x+3.2*d, y+float64(i)*2.3, 5), .48, .38, hexc(0xa38356))
			}
		}
	}

	q := func(u, v, z float64) V3 { return v3(x+6+u, y+7+v, z) }
	a, b := q(0, -8, 2.8), q(.5, 9, 2.9)
	left, right := q(-2.3, 0, 2.2), q(2.3, 0, 2.2)
	mid := q(0, 0, .32)
	c.m.Face(city27Oak, a, left, mid)
	c.m.Face(hexc(0x65513e), a, mid, right)
	c.m.Face(city27Oak, left, b, mid)
	c.m.Face(hexc(0x65513e), mid, b, right)
	c.beam(q(-1.9, 0, 1.7), q(1.9, 0, 1.7), 1.2, .42, city27Oak)
}
func redcoastRockMouth251(c *city27Art, x, y float64, skull bool) {
	for _, d := range []float64{-1, 1} {
		c.bluff(x+13*d, y, 0, 8, 13, 15+.9*d, .4+.3*d)
		c.bluff(x+12*d, y-6, 7, 7.8, 9, 12, .2)
	}
	c.bluff(x, y-10, 11, 17, 8.8, 10, .66)
	c.m.SetMat(MatRock)
	f := WorldFrame().At(x, y, 0)
	c.m.Face(hexc(0x241d1a), f.P(-9.2, 1, .1), f.P(9.2, 1, .1), f.P(7.8, 1, 8.8), f.P(3.5, 1, 13.8), f.P(-4.2, 1, 13), f.P(-8.6, 1, 8))
	if skull {
		c.m.Extrude(f, [][2]float64{{-15, 13}, {-7, 12}, {0, 15}, {7, 12}, {15, 13}, {12, 18}, {0, 21}, {-12, 18}}, -.4, 5.6, .5, hexc(0x9c7254), hexc(0xb18a68))
		for _, d := range []float64{-1, 1} {
			c.tusk(f.P(d*10, 5.3, 13.8), f.P(d*10.3, 6.9, 8), f.P(d*8.3, 7.4, 5), 1.5, false)
			c.m.Face(hexc(0x382b25), f.P(d*2, 5.75, 16), f.P(d*10, 5.75, 17.6), f.P(d*7.4, 5.75, 14.7))
		}
	}
}
