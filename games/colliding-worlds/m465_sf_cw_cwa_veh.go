package main

type sofiHS struct{ X, W, Zb, Zt, Top, Mid float64 }

func sofiHullSec(s sofiHS) [][2]float64 {
	a := s.W / 2
	mid := s.Mid
	if mid == 0 {
		mid = 0.45
	}
	top := s.Top
	if top == 0 {
		top = 0.88
	}
	zm := s.Zb + (s.Zt-s.Zb)*mid
	return [][2]float64{{-a * 0.9, s.Zb}, {a * 0.9, s.Zb}, {a, zm}, {a * top, s.Zt}, {-a * top, s.Zt}, {-a, zm}}
}

func sofiHull(m *Mesh, f Frame, ss []sofiHS, col RGB) {
	xs := make([]float64, len(ss))
	secs := make([][][2]float64, len(ss))
	for i, s := range ss {
		xs[i], secs[i] = s.X, sofiHullSec(s)
	}
	m.SetMat(MatPaint)
	m.LoftF(f, xs, secs, col, true)
}

func sofiHatch(m *Mesh, p V3, r float64, col RGB) {
	m.SetMat(MatPaint)
	sofiBeamtankN(m, p.X, p.Y, p.Z, r*0.35, r, r*0.9, 8, col.Scale(0.9), col)
	m.SetMat(MatMetal)
	m.BevelBox(sofiFr(p.X, p.Y, p.Z+r*0.4), r*0.5, r*0.08, r*0.08, 0.002, sofiGun, sofiGun)
}

func sofiIFVM(m *Mesh, c *SFCtx) {
	m.ZBuf = true
	paint := sofiSteelL
	dk := sofiSteelD
	W := WorldFrame()
	for _, x := range []float64{-0.55, 0.52} {
		for _, d := range []float64{-1, 1} {
			sofiWheel(m, x, d*0.42, 0.22, 0.17)
		}
	}
	sofiHull(m, W, []sofiHS{{X: -0.88, W: 0.7, Zb: 0.2, Zt: 0.62, Top: 0.86}, {X: -0.8, W: 0.76, Zb: 0.16, Zt: 0.66}, {X: 0.3, W: 0.76, Zb: 0.16, Zt: 0.66}, {X: 0.62, W: 0.74, Zb: 0.18, Zt: 0.5, Top: 0.84}, {X: 0.9, W: 0.66, Zb: 0.24, Zt: 0.34, Top: 0.8}}, paint)

	for _, d := range []float64{-1, 1} {
		for _, x := range []float64{-0.55, 0.52} {
			m.SetMat(MatPaint)
			m.Extrude(Frame{v3(0, d*0.41, 0), v3(1, 0, 0), v3(0, d, 0), v3(0, 0, 1)}, [][2]float64{{x - 0.3, 0.4}, {x - 0.22, 0.48}, {x + 0.22, 0.48}, {x + 0.3, 0.4}, {x + 0.27, 0.38}, {x - 0.27, 0.38}}, -0.06, 0.06, 0.01, dk, paint)
		}

		m.Groove(v3(-0.25, d*0.382, 0.24), v3(-0.25, d*0.382, 0.6), v3(0, d, 0), 0.01, sofiSeam)
		m.Groove(v3(0.1, d*0.382, 0.24), v3(0.1, d*0.382, 0.6), v3(0, d, 0), 0.01, sofiSeam)
		sofiPanelPC(m, c, Frame{v3(-0.4, d*0.381, 0.54), v3(1, 0, 0), v3(0, d, 0), v3(0, 0, 1)}, 0.32, 0.035)
	}

	m.SetMat(MatGlass)
	m.Face(sofiGlass, v3(0.64, -0.22, 0.52), v3(0.64, 0.22, 0.52), v3(0.36, 0.24, 0.655), v3(0.36, -0.24, 0.655))
	m.SetMat(MatPaint)
	m.Groove(v3(0.66, -0.3, 0.5), v3(0.66, 0.3, 0.5), v3(0.5, 0, 1), 0.01, sofiSeam)
	sofiLamps(m, 0.86, 0.22, 0.32, 0.9)
	sofiTow(m, 0.92, 0.18, 0.24)

	m.SetMat(MatPaint)
	m.BevelBox(sofiFr(-0.885, 0, 0.42), 0.012, 0.18, 0.16, 0.006, dk, dk)
	m.SetMat(MatMetal)
	for _, z := range []float64{0.26, 0.34, 0.42} {
		m.Tube(v3(-0.9, 0.22, z), v3(-0.9, 0.3, z), 0.006, 4, sofiGun)
	}
	sofiExhaust(m, -0.6, -0.24, 0.665, 0.8)
	sofiHatch(m, v3(-0.45, 0.15, 0.66), 0.07, paint)

	tf := W.At(-0.12, 0, 0.66)
	sofiHull(m, tf, []sofiHS{{X: -0.24, W: 0.38, Zb: 0, Zt: 0.12}, {X: 0.18, W: 0.36, Zb: 0, Zt: 0.13, Top: 0.7}, {X: 0.26, W: 0.24, Zb: 0.01, Zt: 0.09, Top: 0.7}}, paint)
	for _, d := range []float64{-1, 1} {
		pf := tf.At(0.02, d*0.27, 0.14).Pitch(-0.12)
		m.SetMat(MatPaint)
		m.BevelBox(pf, 0.2, 0.08, 0.07, 0.02, paint, paint.Scale(1.05))
		m.BevelBox(pf.At(0.21, 0, 0), 0.012, 0.075, 0.065, 0.006, dk, dk)
		m.SetMat(MatFlat)
		for i := 0; i < 4; i++ {
			y, z := float64(i%2)*0.07-0.035, float64(i/2)*0.06-0.03
			m.LatheAxis(pf.P(0.222, y, z), pf.X, 0.004, [][2]float64{{0, 0.022}, {1, 0.022}}, 6, sofiBlack, true)
		}
		sofiPanelPC(m, c, Frame{pf.P(-0.05, d*0.081, 0), pf.X, pf.Y.Mul(d), pf.Z}, 0.12, 0.04)
		m.SetMat(MatMetal)
		m.Tube(tf.P(0.0, d*0.17, 0.08), tf.P(0.0, d*0.2, 0.12), 0.02, 6, sofiGun)
	}
	m.SetMat(MatPaint)
	m.BevelBox(tf.At(0.05, 0, 0.17), 0.06, 0.05, 0.04, 0.012, dk, paint)
	m.SetMat(MatGlass)
	m.BevelBox(tf.At(0.11, 0, 0.17), 0.006, 0.035, 0.022, 0.003, hexc(0xff5030), hexc(0xff5030))
	sofiAntenna(m, tf.P(-0.2, -0.12, 0.12), 0.45)
	if c.Fight && c.Atk > 0.5 {
		m.GlowDot(hexc(0xffc060), tf.P(0.26, 0.27, 0.12), 0.07)
	}
}
