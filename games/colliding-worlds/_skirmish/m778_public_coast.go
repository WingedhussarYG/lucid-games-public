package main

import "math"

// 적갈빛 연안은 원래 물가의 교량·야자수·암반 표식과 요새 표식을 구분한다.
func (a sitePainter) coast(o megaObj) bool {
	m := a.m
	switch o.V {
	case redcoastCrag251, redcoastMesa251, redcoastRavine251:
		for i := -2; i <= 2; i++ {
			t := float64(i)
			y := .12 * math.Sin(2*t+float64(o.V))
			h := .4 - .114*math.Abs(t)
			if o.V == redcoastMesa251 {
				h = .231
			}
			if o.V == redcoastRavine251 {
				y = math.Copysign(.243, t)
				h = .14
			}
			quarry27Rock(m, WorldFrame().At(t*.132, y, 0), .172, .174, h, t+float64(o.V), a.stone, a.trim)
		}
	case redcoastPalm251:
		a.palm(-.167, .067, .55, 0)
		a.palm(.137, -.17, .433, 1)
		quarry27Rock(m, WorldFrame().At(.157, .174, 0), .112, .085, .108, 3, a.stone, a.trim)
	case redcoastBridge251:
		m.SetMat(MatPlank)
		m.Box(-.43, -.122, .106, .43, .122, .15, a.wood, a.wood)
		for _, x := range []float64{-.311, 0, .311} {
			a.courses(x-.04, -.143, x+.04, .143, 0, .11, 2, 3)
		}
		a.span()
	case redcoastStilts251, redcoastAtoll251, redcoastTotems251, redcoastCamp251:
		for j := -1; j <= 1; j++ {
			x := .251 * float64(j)
			y := .14 * math.Sin(float64(int(o.V)+j)*2)
			for _, s := range []float64{-1, 1} {
				for _, d := range []float64{-1, 1} {
					m.Cylinder(x+s*.083, y+d*.087, 0, .127, .011, 8, a.wood)
				}
			}
			m.Box(x-.109, y-.117, .108, x+.109, y+.117, .124, a.wood, a.trim)
			m.Box(x-.091, y-.091, .124, x+.091, y+.091, .239, a.stone, a.trim)
			a.tiles(x-.113, y-.115, x+.113, y+.115, .239, .112, 4)
			a.openings(x-.091, y-.091, x+.091, y+.091, .124, .115, 2, 1)
		}
		if o.V == redcoastStilts251 || o.V == redcoastAtoll251 {
			a.palm(-.275, .251, .38, 2)
		}
		if o.V == redcoastTotems251 {
			a.turret(0, .322, 0, .416, .045, 4, 9)
		}
	case redcoastMast251:
		m.Box(-.34, -.30, .03, .30, -.06, .08, a.stone, a.trim)
		m.Box(-.30, -.08, .04, -.16, .34, .09, a.stone, a.trim)
		m.Box(.02, -.23, .08, .22, -.11, .21, a.stone, a.slate)
		m.Rod(v3(-.24, .17, .08), v3(-.24, .17, .43), .018, .013, 6, a.wood)
		a.harbour()
		for j := 0; j < 3; j++ {
			x := float64(j)*.193 - .196
			a.turret(x, .133, 0, .157, .048, 2, 9)
			a.pennant(x, .133, .149, .251+.058*float64(j), a.slate)
		}
	default:
		return false
	}
	return true
}
func (a sitePainter) palm(x, y, h float64, v int) {
	m := a.m
	m.SetMat(MatBark)
	at := func(t float64) V3 { return v3(x+.13*h*t*t, y+.08*h*math.Sin(t*3.2), t*h) }
	for j := 0; j < 12; j++ {
		t := float64(j) / 12
		m.Rod(at(t), at(t+1./12), h*(.067-.026*t), h*(.056-.025*t), 7, a.wood.Scale(.85+.083*float64(j%4)))
	}
	m.SetMat(MatLeaf)
	for j := 0; j < 11; j++ {
		th := 2.4*float64(j) + float64(v)
		d := v3(math.Cos(th), math.Sin(th), 0)
		side := v3(-d.Y, d.X, 0)
		point := func(t, s float64) V3 {
			q := at(1).Add(d.Mul(t * h * .59)).Add(side.Mul(s * .128 * h * math.Sin(t*math.Pi)))
			q.Z += h*t*(.417+.147*float64(j%3)-.774*t) - math.Abs(s)*.032*h
			return q
		}
		for i := 0; i < 6; i++ {
			t := float64(i) / 6
			for _, s := range []float64{-1, 1} {
				m.Face(hexc(0x4e7946).Scale(.96+.106*s+.043*float64(i)), point(t, 0), point(t+.074, s), point(t+.143, s), point(t+1./6, 0))
			}
		}
	}
}
