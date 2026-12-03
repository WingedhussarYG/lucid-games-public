package main

import "math"

func kabuBalloonSky() *Mesh {
	m := NewMesh()
	m.ZBuf = true
	for i := 0; i < 7; i++ {
		a := float64(i) * 2.4
		r := 0.9 * math.Sqrt(float64(i))
		p := v3(math.Cos(a)*r, math.Sin(a)*r, 0.3*math.Sin(float64(i)*1.7))
		m.SetMat(MatCloth)
		f := WorldFrame().At(p.X, p.Y, p.Z+0.4).Pitch(math.Pi / 2)
		m.LoftF(f, []float64{0, 0.25, 0.55, 0.75}, [][][2]float64{secOctC(0.2, 0.2, 0.06), secOctC(0.62, 0.62, 0.18), secOctC(0.6, 0.6, 0.18), secOctC(0.22, 0.22, 0.06)}, ternRGB(i%2 == 0, kabuWhite, hexc(0xe8dcc0)), true)
		m.SetMat(MatMetal)
		kabuTube(m, p.Add(v3(0, 0, 0.42)), p.Add(v3(0, 0, 0.05)), 0.01, 4, kabuJoint)
		kabuHull(m, WorldFrame().At(p.X, p.Y, p.Z), []float64{-0.15, -0.1, 0.1, 0.18}, []float64{0.06, 0.12, 0.12, 0.04}, []float64{0.06, 0.12, 0.12, 0.04}, []float64{0, 0, 0, 0},
			func(w, h float64) [][2]float64 { return kabuHex(w, h, 0.35) }, kabuSteel)
		m.SetMat(MatPaint)
		kabuSun(m, v3(p.X, p.Y-0.31, p.Z+0.8), v3(0, -1, 0), v3(0, 0, 1), 0.18, 8, kabuRed)
	}
	return m
}

func kabuFinalSky() *Mesh {
	m := NewMesh()
	m.ZBuf = true
	for i := 0; i < 5; i++ {
		k := float64((i + 1) / 2)
		s := float64(1 - 2*(i%2))
		if i == 0 {
			s = 0
		}
		o := v3(-k*0.9, s*k*0.9, 0)
		f := WorldFrame().At(o.X, o.Y, o.Z)
		m.SetMat(MatPaint)
		kabuHull(m, f, []float64{-0.6, -0.4, 0.3, 0.6}, []float64{0.1, 0.16, 0.16, 0.06}, []float64{0.1, 0.16, 0.16, 0.06}, []float64{0, 0, 0, 0},
			func(w, h float64) [][2]float64 { return kabuHex(w, h, 0.35) }, kabuWhite)
		kabuPlan(m, f, [][2]float64{{0.15, -0.75}, {0.25, -0.75}, {0.35, 0.75}, {0.15, 0.75}}, -0.015, 0.015, kabuWhite, kabuWhite)
		kabuPlan(m, f, [][2]float64{{-0.55, -0.25}, {-0.45, -0.25}, {-0.45, 0.25}, {-0.55, 0.25}}, -0.01, 0.01, kabuWhite, kabuWhite)
		kabuFin(m, f.P(-0.5, 0, 0.05), f.P(-0.6, 0, 0.25), v3(0, 1, 0), 0.12, 0.015, kabuWhite)
		kabuSun(m, f.P(0.25, -0.5, 0.016), v3(0, 0, 1), v3(1, 0, 0), 0.12, 8, kabuRed)
		kabuSun(m, f.P(0.25, 0.5, 0.016), v3(0, 0, 1), v3(1, 0, 0), 0.12, 8, kabuRed)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff9040), f.P(-0.62, 0, 0), 0.1)
		m.SetMat(MatPaint)
	}
	return m
}
