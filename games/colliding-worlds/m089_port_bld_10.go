package main

import (
	"math"
)

func arcIloHeavyFactory(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.06*a
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.04, 0.04, s-0.04, s-0.04, 0.06, true, yel)
	k := s / 4
	x0, x1, y0, y1 := 0.18*k, 1.75*k, 0.3*k, 2.55*k
	H1 := 1.55 * g
	xgnHall(m, x0, y0, x1, y1, 0.06, H1, xgnWall, c.Sec, pc)
	xgnRoofRim(m, x0, y0, x1, y1, H1, c.Sec)
	H2 := H1 + 0.42*g
	m.SetMat(MatPaint)
	m.Extrude(Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{x0 + 0.2, H1}, {x1 - 0.2, H1}, {x1 - 0.35, H2}, {x0 + 0.35, H2}}, y0+0.25, y1-0.25, 0.02, xgnWdk, c.Sec)
	xgnWins(m, v3(x0+0.45, y1-0.25+0.004, H1+0.12), v3(1, 0, 0), v3(0, 1, 0), 3, 0.3, 0.2, 0.12, xgnWin)
	dw, dh := 0.62*k, 1.25*g
	df := Frame{v3(x1, (y0+y1)/2, 0.06), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	xgnShutter(m, df, dw, dh, yel)
	hccEagle(m, Frame{df.P(0, 0.004, dh+0.18), df.X, df.Z, df.Y}, 0.3, hccIloEagle)
	m.SetMat(MatMetal)
	for i := 0; i < 3; i++ {
		x := x0 + 0.35 + float64(i)*0.42
		m.BevelBox(W.At(x, y1+0.18, 0.06+0.25), 0.04, 0.04, 0.25, 0.01, hccGun, hccGun)
	}
	m.BevelBox(W.At(x0+0.77, y1+0.18, 0.56), 0.5, 0.06, 0.02, 0.006, hccGun, hccGun)
	for i := 0; i < 3; i++ {
		m.Tube(v3(x0+0.3, y1+0.14+float64(i)*0.05, 0.6+0.03*float64(i%2)), v3(x0+1.25, y1+0.14+float64(i)*0.05, 0.6+0.03*float64(i%2)), 0.022, 6, hccGun.Scale(1.2))
	}
	m.SetMat(MatPaint)
	xgnStack(m, v3(x0+0.35, y0+0.4, H1), 0.07, 0.55+0.1*a, hccGun, yel)
	xgnVent(m, v3(x0+0.9, y0+0.45, H1), 0.16, 0.12)
	xgnMast(m, v3(x1-0.45, y0+0.6, H2), 0.5+0.1*a)
	xgnFlag(m, v3(x0+0.5, y1-0.45, H2), 0.55, pc)
	sx0, sx1, sy0, sy1 := 2.2*k, 3.55*k, 2.25*k, 3.65*k
	sh := 2.35 * g
	for _, q := range [][2]float64{{sx0, sy0}, {sx1, sy0}, {sx0, sy1}} {
		hccLattice(m, v3(q[0], q[1], 0.06), v3(q[0], q[1], sh), 0.13, yel)
		m.SetMat(MatPaint)
		m.BevelBox(W.At(q[0], q[1], 0.09), 0.09, 0.09, 0.03, 0.01, xgnWdk, xgnWdk)
	}
	for _, z := range []float64{sh * 0.42, sh * 0.78} {
		for _, e := range [][4]float64{{sx0, sy0, sx1, sy0}, {sx0, sy0, sx0, sy1}} {
			a0, b0 := v3(e[0], e[1], z), v3(e[2], e[3], z)
			f := FrameAlong(a0, b0, v3(0, 0, 1))
			l := b0.Sub(a0).Len()
			m.SetMat(MatGrate)
			m.BevelBox(f.At(l/2, 0, 0), l/2, 0.09, 0.015, 0.004, hexc(0x5a5e5c), hexc(0x6a6e6a))
		}
		m.SetMat(MatPaint)
		xgnRail(m, []V3{v3(sx1, sy0, z), v3(sx0, sy0, z), v3(sx0, sy1, z)}, 0.12, 0.3, yel)
	}
	hccLattice(m, v3(sx0, sy0, sh), v3(sx1, sy0, sh), 0.12, yel)
	hccLattice(m, v3(sx0, sy0, sh), v3(sx0, sy1, sh), 0.12, yel)
	hccLattice(m, v3(sx1, sy0, sh), v3(sx0+0.55, sy1-0.55, sh), 0.1, yel)
	m.SetMat(MatFlat)
	for _, q := range [][2]float64{{sx1, sy0}, {sx0, sy0}, {sx0, sy1}} {
		m.GlowDot(hccLamp, v3(q[0], q[1], sh+0.1), 0.04)
	}
	m.SetMat(MatPaint)
	jx, jy := (sx0+sx1)/2, (sy0+sy1)/2
	jf := W.At(jx, jy, 0.06).Yaw(0.75)
	hip := 1.2 * g
	for _, d := range []float64{-1, 1} {
		h := jf.P(0, d*0.24, hip)
		kn := jf.P(0.18, d*0.3, hip*0.52)
		ft := jf.P(0.02, d*0.3, 0.04)
		m.SetMat(MatPaint)
		m.BevelBox(FrameAlong(h, kn, v3(0, 0, 1)).At(h.Sub(kn).Len()/2, 0, 0), h.Sub(kn).Len()/2+0.04, 0.1, 0.09, 0.03, hccIloPaint, hccIloPaint)
		m.BevelBox(FrameAlong(kn, ft, v3(0, 0, 1)).At(kn.Sub(ft).Len()/2, 0, 0), kn.Sub(ft).Len()/2, 0.08, 0.08, 0.02, hccIloPaint.Scale(0.9), hccIloPaint)
		m.SetMat(MatMetal)
		m.LatheAxis(kn.Add(jf.Y.Mul(-0.09)), jf.Y, 0.18, [][2]float64{{0, 0.07}, {1, 0.07}}, 8, hccGun, true)
		m.SetMat(MatPaint)
		m.BevelBox(Frame{ft.Add(v3(0, 0, 0.03)), jf.X, jf.Y, jf.Z}, 0.2, 0.12, 0.04, 0.02, hccGun, hccGun)
	}
	body := jf.At(0, 0, hip+0.2)
	m.BevelBox(body, 0.34, 0.36, 0.22, 0.05, hccIloPaint, hccIloPaint.Scale(1.05))
	m.BevelBox(body.At(0.3, 0, 0.05), 0.08, 0.22, 0.1, 0.03, hccIloPaint.Scale(0.85), hccIloPaint)
	m.SetMat(MatGlass)
	m.BevelBox(body.At(0.39, 0, 0.08), 0.01, 0.15, 0.04, 0.005, xgnGlass, xgnGlass)
	m.SetMat(MatPaint)
	m.BevelBox(body.At(0, 0.365, 0), 0.25, 0.008, 0.06, 0.004, pc, pc)
	gb := body.At(-0.05, 0, 0.24)
	m.BevelBox(gb, 0.22, 0.3, 0.07, 0.02, hccGun, hccIloPaint)
	m.SetMat(MatMetal)
	for i, d := range []float64{-0.18, 0, 0.18} {
		if i == 2 && c.Age < 2 {
			continue
		}
		p0 := gb.P(0, d, 0.05)
		dir := gb.X.Mul(0.55).Add(v3(0, 0, 0.84)).Norm()
		m.Tube(p0, p0.Add(dir.Mul(0.95)), 0.045, 8, hccGun)
		m.LatheAxis(p0.Add(dir.Mul(0.85)), dir, 0.14, [][2]float64{{0, 0.06}, {1, 0.065}}, 8, hccBlack, true)
	}
	if c.Age < 2 {
		hp := v3(jx+0.1, jy-0.35, sh-0.05)
		m.Tube(hp, hp.Add(v3(0, 0, -0.5)), 0.006, 3, hccBlack)
		m.Tube(hp.Add(v3(-0.4, 0, -0.52)), hp.Add(v3(0.4, 0, -0.52)), 0.045, 8, hccGun)
	}
	m.SetMat(MatPaint)
	tf := W.At(2.85*k, 1.15*k, 0.06)
	m.SetMat(MatMetal)
	m.BevelBox(tf.At(0, 0, 0.07), 0.78, 0.45, 0.06, 0.02, hccGun, hccGun.Scale(1.1))
	for _, x := range []float64{-0.55, -0.3, 0.3, 0.55} {
		for _, d := range []float64{-1, 1} {
			m.Wheel(tf, tf.P(x, d*0.44, 0.07), 0.07, 0.06, 8, hccTrack, hccGun)
		}
	}
	m.SetMat(MatPaint)
	hull := [][2]float64{{-0.6, 0.13}, {0.48, 0.13}, {0.66, 0.24}, {0.6, 0.38}, {-0.55, 0.4}}
	m.Extrude(tf, hull, -0.34, 0.34, 0.03, hccIloPaint, hccIloPaint.Scale(1.06))
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(tf.At(0, d*0.4, 0.24), 0.62, 0.09, 0.11, 0.04, hccTrack, hccTrack)
	}
	m.SetMat(MatPaint)
	if c.Age >= 1 {
		tu := tf.At(-0.05, 0, 0.4)
		m.ExtrudeZ(tu, [][2]float64{{-0.3, -0.24}, {0.18, -0.26}, {0.32, -0.12}, {0.32, 0.12}, {0.18, 0.26}, {-0.3, 0.24}}, 0, 0.16, 0.03, hccIloPaint, hccIloPaint.Scale(1.05))
		m.SetMat(MatMetal)
		for _, d := range []float64{-0.08, 0.08} {
			m.Tube(tu.P(0.3, d, 0.08), tu.P(0.95, d, 0.08), 0.03, 8, hccGun)
		}
		m.SetMat(MatPaint)
	}
	m.SetMat(MatFlat)
	for _, y := range []float64{0.35 * k, 1.3 * k} {
		m.Face(yel, v3(1.95*k, y, 0.062), v3(s-0.12, y, 0.062), v3(s-0.12, y+0.05, 0.062), v3(1.95*k, y+0.05, 0.062))
	}
	m.SetMat(MatPaint)
	xgnLamp(m, v3(x1+0.004, y0+0.15, 0.9), v3(1, 0, 0))
	xgnLamp(m, v3(x1+0.004, y1-0.15, 0.9), v3(1, 0, 0))
	if c.Age >= 2 {
		xgnTank(m, v3(x0+0.3, 3.55*k, 0.06), 0.18, 0.55, xgnWall.Scale(1.05), yel)
	}
}

func arcIloDockCrane(m *Mesh, c *SFBCtx, h float64) {
	a := float64(c.Age)
	yel := c.Acc
	W := WorldFrame()
	b := v3(2.45, 0.42, h)
	m.SetMat(MatPaint)
	m.LatheAxis(b, v3(0, 0, 1), 0.12, [][2]float64{{0, 0.24}, {1, 0.2}}, 12, xgnWdk, true)
	top := b.Add(v3(0, 0, 1.15+0.08*a))
	hccLattice(m, b.Add(v3(0, 0, 0.12)), top, 0.16, yel)
	m.BevelBox(W.At(top.X, top.Y, top.Z+0.06), 0.16, 0.16, 0.08, 0.02, xgnWdk, yel)
	m.BevelBox(W.At(top.X+0.12, top.Y+0.12, top.Z-0.06), 0.1, 0.1, 0.08, 0.02, xgnWall, c.Sec)
	m.SetMat(MatGlass)
	m.BevelBox(W.At(top.X+0.2, top.Y+0.2, top.Z-0.05), 0.04, 0.06, 0.04, 0.008, xgnGlass, xgnGlass)
	m.SetMat(MatPaint)
	an := 1.35 + 0.1*math.Sin(a)
	d := v3(math.Cos(an), math.Sin(an), 0)
	tip := top.Add(d.Mul(1.45)).Add(v3(0, 0, 0.35))
	hccLattice(m, top.Add(v3(0, 0, 0.1)), tip, 0.12, yel)
	back := top.Add(d.Mul(-0.45)).Add(v3(0, 0, 0.1))
	hccLattice(m, top.Add(v3(0, 0, 0.1)), back, 0.11, yel)
	m.BevelBox(W.At(back.X, back.Y, back.Z-0.06).Yaw(an), 0.12, 0.14, 0.1, 0.02, hccConc.Scale(0.8), hccConc)
	m.SetMat(MatMetal)
	m.Tube(top.Add(v3(0, 0, 0.45)), tip, 0.007, 3, hccBlack)
	m.Tube(top.Add(v3(0, 0, 0.45)), back, 0.007, 3, hccBlack)
	m.Tube(top.Add(v3(0, 0, 0.1)), top.Add(v3(0, 0, 0.48)), 0.02, 5, hccGun)
	m.Tube(tip, tip.Add(v3(0, 0, -0.75)), 0.006, 3, hccBlack)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(tip.X, tip.Y, tip.Z-0.8), 0.05, 0.05, 0.04, 0.01, yel, yel)
	m.GlowDot(xgnRed, tip.Add(v3(0, 0, 0.06)), 0.03)
}

func arcIloPenStock(m *Mesh, c *SFBCtx) {
	W := WorldFrame()
	m.SetMat(MatSkin)
	for i, q := range [][3]float64{{1.0, 2.15, 0.4}, {1.75, 2.35, 2.6}, {2.35, 1.85, 1.3}} {
		f := W.At(q[0], q[1], 0.03).Yaw(q[2])
		col := ternRGB(i%2 == 0, hexc(0x6a4a32), hexc(0xd8d0c0))
		m.BevelBox(f.At(0, 0, 0.2), 0.17, 0.08, 0.07, 0.03, col, col.Scale(1.06))
		m.BevelBox(f.At(0.2, 0, 0.25), 0.06, 0.05, 0.05, 0.02, col.Scale(0.9), col)
		for _, x := range []float64{-0.12, 0.12} {
			for _, d := range []float64{-1, 1} {
				m.BevelBox(f.At(x, d*0.05, 0.07), 0.018, 0.018, 0.07, 0.006, col.Scale(0.8), col.Scale(0.8))
			}
		}
		if i == 1 {
			m.BevelBox(f.At(-0.02, 0.081, 0.21), 0.07, 0.002, 0.04, 0.001, hexc(0x3a2a20), hexc(0x3a2a20))
		}
	}
	m.SetMat(MatPaint)
}

func ardUArmory(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	xhuUSlab(m, cx, cy, s*0.47, s*0.47, 0.06, true)
	hx := cx - s*0.3
	top := xhuUHall(m, c, hx, cy, s*0.26, s*0.86, 0.5+0.04*age, 0.06, 1)
	fr := xhuWall(v3(hx+s*0.13, cy, 0.06), v3(0, 1, 0), v3(1, 0, 0))
	xhuUWins(m, fr, -s*0.38, s*0.38, 0.36, 0.08, 0.05, 7, hhlUAmber)
	xhuUDoor(m, fr.At(s*0.28, 0, 0), 0.34, 0.28, c)
	hhlUEagle(m, Frame{fr.P(-s*0.2, 0.004, 0.2), fr.X, fr.Y.Mul(-1), fr.Z}, 0.1, xhuUWhite)
	tp := v3(hx-s*0.02, cy-s*0.3, top)
	ardTruss(m, tp, 0.05, 0.6+0.06*age, 4, hhlUGunL)
	xhuUDish(m, tp.Add(v3(0, 0, 0.6+0.06*age)), 0.06, 0.24, v3(0.6, 0.5, 0.6))
	xhuUAntenna(m, v3(hx, cy+s*0.32, top+0.018), 0.5+0.08*age)
	dx, dy := cx+s*0.14, cy-s*0.04
	dw := s * 0.3
	m.SetMat(MatFerro)
	m.BevelBox(W.At(dx, dy, 0.06+0.08), dw, dw, 0.08, 0.02, hhlUConc.Scale(0.88), hhlUConc)
	hhlHazard(m, Frame{v3(dx+dw, dy, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, -dw*0.9, dw*0.9, 0.08, 0.2, 0.002, 12)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			hp := v3(dx-dw*0.62+float64(i)*dw*0.62, dy-dw*0.62+float64(j)*dw*0.62, 0.22)
			open := (i == 1 && j == 2) || (i == 2 && j == 0 && c.Age >= 1)
			m.SetMat(MatMetal)
			if open {
				m.SetMat(MatFlat)
				m.Face(xhuUDark, hp.Add(v3(-0.1, -0.1, 0.002)), hp.Add(v3(0.1, -0.1, 0.002)), hp.Add(v3(0.1, 0.1, 0.002)), hp.Add(v3(-0.1, 0.1, 0.002)))
				m.SetMat(MatMetal)
				m.BevelBox(Frame{hp.Add(v3(-0.1, 0, 0.1)), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}, 0.1, 0.1, 0.012, 0.004, hhlUSteel.Scale(0.8), hhlUSteel)
				m.LatheAxis(hp, v3(0, 0, 1), 0.28, [][2]float64{{0, 0.05}, {0.7, 0.05}, {1, 0.0}}, 8, xhuUWhite, true)
				m.SetMat(MatPaint)
				m.LatheAxis(hp.Add(v3(0, 0, 0.14)), v3(0, 0, 1), 0.03, [][2]float64{{0, 0.052}, {1, 0.052}}, 8, xhuUYel, false)
			} else {
				m.BevelBox(W.At(hp.X, hp.Y, hp.Z+0.012), 0.1, 0.1, 0.012, 0.004, hhlUSteel.Scale(0.75), hhlUSteel.Scale(0.9))
				m.Groove(hp.Add(v3(-0.09, 0, 0.026)), hp.Add(v3(0.09, 0, 0.026)), v3(0, 0, 1), 0.01, xhuUDark)
			}
		}
	}
	pp := v3(cx+s*0.3, cy+s*0.36, 0.06)
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(pp.X, pp.Y, pp.Z), secOctC(s*0.24, s*0.2, s*0.05), 0, 0.012, 0.004, hexc(0x4e524c), hexc(0x5a5e58))
	xhuUPadMark(m, pp.Add(v3(0, 0, 0.012)), s*0.09, 6)
	xhuUFlag(m, v3(cx+s*0.44, cy-s*0.42, 0.06), 0.9+0.08*age, c.PC)
	xhuULamp(m, v3(cx+s*0.44, cy+s*0.12, 0.06), 0.5, math.Pi)
}

func ardUPen(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	m.SetMat(MatGround)
	m.BevelBox(W.At(cx, cy, 0.02), s*0.47, s*0.47, 0.02, 0.008, hexc(0x6a5038), hexc(0x7a5e40))
	pts := []V3{v3(cx-s*0.45, cy-s*0.45, 0.04), v3(cx+s*0.45, cy-s*0.45, 0.04), v3(cx+s*0.45, cy+s*0.45, 0.04), v3(cx-s*0.45, cy+s*0.45, 0.04), v3(cx-s*0.45, cy-s*0.45, 0.04)}
	for i := 0; i+1 < len(pts); i++ {
		var line []V3
		for k := 0; k <= 4; k++ {
			line = append(line, lerp3(pts[i], pts[i+1], float64(k)/4))
		}
		xhuURail(m, line, 0.14, hexc(0x5a4a38))
	}
	sx, sy := cx-s*0.22, cy
	m.SetMat(MatMetal)
	for _, x := range []float64{-0.18, 0.18} {
		for _, y := range []float64{-0.32, 0, 0.32} {
			h := 0.42 - x*0.4
			m.Tube(v3(sx+x*s, sy+y*s, 0.04), v3(sx+x*s, sy+y*s, 0.04+h), 0.015, 5, hhlUGun)
		}
	}
	rf := FrameAlong(v3(sx-s*0.21, sy, 0.04+0.5), v3(sx+s*0.21, sy, 0.04+0.36), v3(0, 0, 1))
	rl := s * 0.42
	m.SetMat(MatPaint)
	m.BevelBox(rf.At(rl/2, 0, 0.01), rl/2+0.04, s*0.36, 0.015, 0.006, c.Main, c.Main.Scale(1.1))
	for i := 1; i < 5; i++ {
		y := -s*0.36 + float64(i)*s*0.72/5
		m.Groove(rf.P(0, y, 0.026), rf.P(rl, y, 0.026), rf.Z, 0.01, c.Main.Scale(0.65))
	}
	m.SetMat(MatPlank)
	m.BevelBox(W.At(sx+s*0.05, sy, 0.1), 0.06, s*0.26, 0.05, 0.01, hexc(0x7a5a3a), hexc(0x8a6a48))
	m.SetMat(MatThatch)
	for i := 0; i < 3+c.Age; i++ {
		p := v3(sx-s*0.12+float64(i%2)*0.14, sy-s*0.25+float64(i/2)*0.16, 0.04+float64(i%3/2)*0.1)
		m.BevelBox(W.At(p.X, p.Y, p.Z+0.05), 0.07, 0.05, 0.05, 0.015, hexc(0xc8a858), hexc(0xd8b868))
	}
	wp := v3(cx+s*0.3, cy-s*0.3, 0.04)
	exu := 0.85 + 0.06*age
	ardTruss(m, wp, 0.05, exu, 4, hhlUGunL)
	hub := wp.Add(v3(0.08, 0, exu+0.04))
	m.SetMat(MatMetal)
	m.Tube(wp.Add(v3(0, 0, exu)), hub, 0.012, 5, hhlUGun)
	for k := 0; k < 6; k++ {
		a := float64(k)/6*2*math.Pi + 0.3
		d := v3(0, math.Cos(a), math.Sin(a))
		m.BevelBox(Frame{hub.Add(d.Mul(0.13)), d, v3(1, 0, 0), d.Cross(v3(1, 0, 0)).Mul(-1)}, 0.12, 0.005, 0.03, 0.002, xhuUWhite, xhuUWhite)
	}
	m.BevelBox(W.At(hub.X-0.1, hub.Y, hub.Z), 0.08, 0.005, 0.05, 0.002, c.Main, c.Main)
	m.SetMat(MatMetal)
	m.BevelBox(W.At(cx+s*0.3, cy-s*0.1, 0.1), 0.16, 0.06, 0.05, 0.01, hhlUSteel.Scale(0.8), hhlUSteel)
	m.SetMat(MatFlat)
	m.Face(hexc(0x5a8ab0), v3(cx+s*0.3-0.14, cy-s*0.1-0.045, 0.151), v3(cx+s*0.3+0.14, cy-s*0.1-0.045, 0.151), v3(cx+s*0.3+0.14, cy-s*0.1+0.045, 0.151), v3(cx+s*0.3-0.14, cy-s*0.1+0.045, 0.151))
	xhuUTank(m, v3(cx+s*0.32, cy+s*0.32, 0.04), 0.1, 0.5+0.05*age, hexc(0xb0b4a8))
	m.SetMat(MatMetal)
	m.LatheAxis(v3(cx+s*0.32, cy+s*0.32, 0.54+0.05*age), v3(0, 0, 1), 0.1, [][2]float64{{0, 0.1}, {1, 0.02}}, 12, hexc(0xb0b4a8), true)
}

func ardUDropBase(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	xhuUSlab(m, cx, cy, s*0.47, s*0.47, 0.06, true)
	blk, blkL := hexc(0x2a2c2e), hexc(0x3c3e40)
	bp := v3(cx-s*0.06, cy-s*0.04, 0.06)
	up := W.At(bp.X, bp.Y, bp.Z).Pitch(math.Pi / 2)
	m.SetMat(MatPaint)
	m.LoftF(up, []float64{0, 0.5, 0.56}, [][][2]float64{secOctC(s*0.4, s*0.4, s*0.12), secOctC(s*0.3, s*0.3, s*0.09), secOctC(s*0.28, s*0.28, s*0.08)}, blk, true)
	m.SetMat(MatFlat)
	for _, q := range [][2]float64{{1, 0}, {0, 1}} {
		n, t := v3(q[0], q[1], 0), v3(-q[1], q[0], 0)
		o := bp.Add(n.Mul(s * 0.175)).Add(v3(0, 0, 0.32))
		m.Glow(hexc(0xd04030), o.Add(t.Mul(-0.12)), o.Add(t.Mul(0.12)), o.Add(t.Mul(0.12)).Add(v3(0, 0, 0.04)), o.Add(t.Mul(-0.12)).Add(v3(0, 0, 0.04)))
	}
	xhuUAntenna(m, bp.Add(v3(0.05, 0.05, 0.56)), 0.55+0.08*age)
	gh := 1.15 + 0.1*age
	for k := 0; k < 4; k++ {
		a := float64(k)/4*2*math.Pi + math.Pi/4
		o := v3(math.Cos(a), math.Sin(a), 0)
		g := bp.Add(o.Mul(s * 0.34))
		ardTruss(m, g, 0.045, gh, 5, blkL)
		m.SetMat(MatMetal)
		m.BevelBox(W.At(g.X, g.Y, g.Z+gh+0.02), 0.07, 0.07, 0.02, 0.006, blk, blkL)
		pp := g.Add(o.Mul(-0.13))
		pz := g.Z + gh*0.3
		m.SetMat(MatPaint)
		m.LatheAxis(v3(pp.X, pp.Y, pz), v3(0, 0, 1), 0.5, [][2]float64{{0, 0.06}, {0.15, 0.11}, {0.7, 0.1}, {1, 0.03}}, 6, hexc(0x3a3e40), true)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff9040), v3(pp.X, pp.Y, pz-0.01), 0.04)
		m.SetMat(MatPaint)
		for _, d := range []float64{-1, 1} {
			t := v3(-o.Y, o.X, 0).Mul(d)
			m.BevelBox(Frame{v3(pp.X, pp.Y, pz+0.08).Add(t.Mul(0.11)), v3(0, 0, 1), t, t.Cross(v3(0, 0, 1))}, 0.08, 0.04, 0.006, 0.002, blkL, blkL)
		}
		m.Face(c.PC, v3(pp.X, pp.Y, pz+0.3).Add(o.Mul(0.104)), v3(pp.X, pp.Y, pz+0.3).Add(o.Mul(0.104)).Add(v3(-o.Y, o.X, 0).Mul(0.05)), v3(pp.X, pp.Y, pz+0.36).Add(o.Mul(0.1)).Add(v3(-o.Y, o.X, 0).Mul(0.05)), v3(pp.X, pp.Y, pz+0.36).Add(o.Mul(0.1)))
		m.SetMat(MatMetal)
		m.Tube(g.Add(v3(0, 0, gh)), v3(pp.X, pp.Y, pz+0.5), 0.008, 4, hhlUGun)
	}
	hp := v3(cx+s*0.36, cy+s*0.04, 0.06)
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(hp.X, hp.Y, hp.Z), secOctC(s*0.2, s*0.3, s*0.05), 0, 0.012, 0.004, hexc(0x3a3c3a), hexc(0x464846))
	xhuUPadMark(m, hp.Add(v3(0, 0, 0.012)), s*0.09, 6)
	xhuUFlag(m, v3(cx-s*0.44, cy+s*0.44, 0.06), 0.85+0.06*age, blk.Mix(c.PC, 0.4))
}

func ardWRelay(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	W := WorldFrame()
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	bx, by := s*0.36, s*0.4
	xwmBBunker(m, p, bx, by, 0.08, s*0.5, s*0.4, 0.5, p.Wall)
	fr, _ := xwmBWall(bx, by, s*0.5, s*0.5, 0)
	fr.O.Z = 0.08
	ardWEmblem(m, c, p, fr, 0, 0.3, 0.12)
	top := 0.58
	dc := v3(bx, by, top+0.6+0.05*p.A)
	m.SetMat(MatMetal)
	for _, e := range []float64{-1, 1} {
		m.BevelBox(W.At(bx, by+e*0.32, top+0.3), 0.05, 0.04, 0.3+0.03*p.A, 0.01, hwiGun, hwiSteel)
	}
	m.Tube(dc.Add(v3(0, -0.34, 0)), dc.Add(v3(0, 0.34, 0)), 0.03, 6, hwiGun)
	d := v3(0.75, 0.25, 0.62).Norm()
	R := s * 0.3
	m.LatheAxis(dc.Sub(d.Mul(R*0.12)), d, R*0.38, [][2]float64{{0, R * 0.12}, {0.3, R * 0.5}, {0.7, R * 0.85}, {1, R}}, 12, hwiSteel.Scale(1.1), false)
	m.LatheAxis(dc.Sub(d.Mul(R*0.13)), d, 0.02, [][2]float64{{0, R * 0.3}, {1, R * 0.3}}, 12, hwiGun, true)
	tip := dc.Add(d.Mul(R * 0.7))
	u := d.Cross(v3(0, 0, 1)).Norm()
	w := d.Cross(u).Norm()
	for k := 0; k < 3; k++ {
		a := float64(k) / 3 * 2 * math.Pi
		q := dc.Add(d.Mul(R * 0.2)).Add(u.Mul(math.Cos(a) * R * 0.7)).Add(w.Mul(math.Sin(a) * R * 0.7))
		m.Tube(q, tip, 0.01, 4, hwiGun)
	}
	m.LatheAxis(tip, d, 0.12, [][2]float64{{0, 0.04}, {1, 0.02}}, 6, p.Roof, true)
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xff3020), tip.Add(d.Mul(0.13)), 0.025)
	for i, q := range [][2]float64{{0.1, 0.1}, {0.1, 0.72}, {0.62, 0.1}} {
		xwmBMast(m, p, v3(q[0]*s, q[1]*s, 0.08), 0.9+0.15*float64(i%2)+0.08*p.A, i == 1)
	}
	for i, q := range [][2]float64{{0.78, 0.36}, {0.62, 0.8}} {
		pc := v3(q[0]*s, q[1]*s, 0)
		xwmBPad(m, p, pc.X, pc.Y, 0.1, s*0.13)
		xwmBDropPod(m, p, pc.Add(v3(0, 0, 0.11)), 0.72, i == 1)
	}
}

func ardWGrox(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	W := WorldFrame()
	m.SetMat(MatGround)
	m.ExtrudeZ(W.At(s/2, s/2, 0), secOctC(s*0.96, s*0.96, s*0.08), 0, 0.05, 0.015, hexc(0x5a4632), hexc(0x6a5238))
	cs := []V3{v3(s*0.05, s*0.05, 0.05), v3(s*0.95, s*0.05, 0.05), v3(s*0.95, s*0.95, 0.05), v3(s*0.05, s*0.95, 0.05)}
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		a, b := cs[i], cs[(i+1)%4]
		n := 5
		for k := 0; k <= n; k++ {
			q := lerp3(a, b, float64(k)/float64(n))
			m.Tube(q, q.Add(v3(0, 0, 0.2)), 0.012, 4, hwiGun)
		}
		for _, z := range []float64{0.1, 0.18} {
			m.Tube(a.Add(v3(0, 0, z)), b.Add(v3(0, 0, z)), 0.008, 4, hwiSteel)
		}
	}
	sx := s * 0.28
	m.SetMat(MatMetal)
	for _, x := range []float64{-0.16, 0.16} {
		for _, y := range []float64{0.2, 0.5, 0.8} {
			h := 0.5 - x*0.6
			m.BevelBox(W.At(sx+x*s, y*s, 0.05+h/2), 0.025, 0.025, h/2, 0.006, hwiGun, hwiSteel)
		}
	}
	rf := FrameAlong(v3(sx-s*0.2, s/2, 0.05+0.62), v3(sx+s*0.2, s/2, 0.05+0.42), v3(0, 0, 1))
	rl := v3(sx+s*0.2, s/2, 0.47).Sub(v3(sx-s*0.2, s/2, 0.67)).Len()
	m.SetMat(MatPaint)
	m.BevelBox(rf.At(rl/2, 0, 0.012), rl/2+0.03, s*0.36, 0.016, 0.006, p.Roof, p.Roof.Scale(1.08))
	for i := 1; i < 6; i++ {
		y := -s*0.36 + float64(i)*s*0.72/6
		m.Groove(rf.P(0, y, 0.029), rf.P(rl, y, 0.029), rf.Z, 0.01, p.Roof.Scale(0.6))
	}
	m.SetMat(MatCut)
	m.BevelBox(W.At(sx+s*0.06, s/2, 0.11), 0.07, s*0.26, 0.06, 0.012, p.Stone, p.Stone.Scale(1.05))
	m.SetMat(MatFlat)
	m.Face(hexc(0x6a7a3a), v3(sx+s*0.06-0.05, s/2-s*0.24, 0.171), v3(sx+s*0.06+0.05, s/2-s*0.24, 0.171), v3(sx+s*0.06+0.05, s/2+s*0.24, 0.171), v3(sx+s*0.06-0.05, s/2+s*0.24, 0.171))
	m.SetMat(MatThatch)
	for i := 0; i < 3+c.Age; i++ {
		q := v3(sx-s*0.1+float64(i%2)*0.13, s*0.28+float64(i/2)*0.15, 0.05+float64(i%3/2)*0.09)
		m.BevelBox(W.At(q.X, q.Y, q.Z+0.045), 0.06, 0.05, 0.045, 0.015, hexc(0xb89a50), hexc(0xc8aa60))
	}
	for i, q := range [][3]float64{{0.66, 0.36, 0.5}, {0.7, 0.7, -2.3}} {
		ardWGroxBeast(m, v3(q[0]*s, q[1]*s, 0.05), q[2], 0.55+0.05*float64(i))
	}
	b := v3(s*0.86, s*0.14, 0.05)
	m.SetMat(MatMetal)
	m.LatheAxis(b, v3(0, 0, 1), 0.55+0.05*p.A, [][2]float64{{0, 0.1}, {0.85, 0.1}, {1, 0.03}}, 8, p.Wall.Scale(1.05), true)
	m.LatheAxis(b.Add(v3(0, 0, 0.28)), v3(0, 0, 1), 0.03, [][2]float64{{0, 0.104}, {1, 0.104}}, 8, p.Roof, false)
	pp := v3(s*0.86, s*0.88, 0.05)
	m.Tube(pp, pp.Add(v3(0, 0, 0.3)), 0.02, 5, hwiGun)
	m.Tube(pp.Add(v3(0, 0, 0.3)), pp.Add(v3(-0.12, 0, 0.26)), 0.012, 4, hwiGun)
	m.SetMat(MatCut)
	m.BevelBox(W.At(pp.X-0.16, pp.Y, 0.09), 0.08, 0.05, 0.04, 0.01, p.Stone, p.Stone)
}

func ardWGroxBeast(m *Mesh, p V3, yaw, l float64) {
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(yaw)
	skin, dk := hexc(0x7a6a52), hexc(0x5a4a38)
	m.SetMat(MatSkin)
	m.LoftF(f, []float64{-l * 0.42, -l * 0.15, l * 0.15, l * 0.32}, [][][2]float64{hwiSecZ(secOctC(l*0.18, l*0.16, l*0.05), l*0.2), hwiSecZ(secOctC(l*0.34, l*0.3, l*0.09), l*0.24), hwiSecZ(secOctC(l*0.36, l*0.32, l*0.1), l*0.25), hwiSecZ(secOctC(l*0.24, l*0.22, l*0.07), l*0.24)}, skin, true)
	m.BevelBox(f.At(l*0.42, 0, l*0.22), l*0.1, l*0.12, l*0.07, l*0.03, skin.Scale(1.05), skin)
	m.SetMat(MatChitin)
	m.BevelBox(f.At(l*0.4, 0, l*0.3), l*0.06, l*0.17, l*0.025, l*0.01, dk, dk.Scale(1.2))
	m.SetMat(MatSkin)
	for _, q := range [][2]float64{{0.2, 1}, {0.2, -1}, {-0.22, 1}, {-0.22, -1}} {
		a := f.P(l*q[0], q[1]*l*0.13, l*0.14)
		m.Tube(a, a.Add(v3(0, 0, -l*0.14)), l*0.045, 6, dk)
	}
	m.Tube(f.P(-l*0.42, 0, l*0.2), f.P(-l*0.62, 0.05, l*0.08), l*0.04, 6, skin.Scale(0.95))
}

func ardWRegiment(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	W := WorldFrame()
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	h := 0.6 + 0.04*p.A
	for _, y := range []float64{s * 0.2, s * 0.62} {
		xwmBBox(m, p, s*0.32, y, 0.08, s*0.46, s*0.18, h, true)
		fr, hl := xwmBWall(s*0.32, y, s*0.46, s*0.18, 1)
		fr.O.Z = 0.08
		for i := 0; i < 4; i++ {
			hwiWindow(m, fr, -hl*0.75+float64(i)*hl*0.5, h*0.35, 0.06, h*0.3, p.Stone, p.Win, false)
		}
		ff, _ := xwmBWall(s*0.32, y, s*0.46, s*0.18, 0)
		ff.O.Z = 0.08
		ardWEmblem(m, c, p, ff, 0, h*0.6, 0.09)
	}
	xwmBBox(m, p, s*0.32, s*0.41, 0.08, s*0.2, s*0.26, h*0.85, true)
	tx, ty := s*0.3, s*0.41
	th := 1.1 + 0.1*p.A
	xwmBTowerW(m, p, tx, ty, 0.08+h*0.85, 0.3, th, 0, true, true)
	tz := 0.08 + h*0.85 + th + 0.05
	for i, q := range [][2]float64{{-0.08, -0.06}, {0.06, 0.07}, {0.07, -0.08}} {
		xwmBMast(m, p, v3(tx+q[0], ty+q[1], tz), 0.45+0.15*float64(i), i == 0)
	}
	for i := 0; i < 3; i++ {
		b := v3(s*0.66, s*(0.3+0.2*float64(i)), 0.08)
		m.SetMat(MatMetal)
		m.Tube(b, b.Add(v3(0, 0, 1.0+0.08*p.A)), 0.012, 5, hwiGun)
		m.GlowDot(p.Gold, b.Add(v3(0, 0, 1.02+0.08*p.A)), 0.02)
		hwiBanner(m, Frame{b.Add(v3(0, 0, 0.98+0.08*p.A)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.14, 0.38, ternRGB(i == 1, p.Roof, p.PC), p.Gold)
	}
	ardSub(m, func(sm *Mesh) {
		hwiTrooptrack(sm, &SFCtx{PC: c.PC, F: c.F}, 1)
	}, v3(s*0.84, s*0.52, 0.08), math.Pi*0.55, s*0.3)
	m.SetMat(MatCloth)
	for i := 0; i < 7; i++ {
		a := float64(i) / 6 * math.Pi / 2
		q := v3(s*0.92-math.Cos(a)*s*0.2, s*0.08+math.Sin(a)*s*0.2, 0.08)
		m.BevelBox(W.At(q.X, q.Y, q.Z+0.04).Yaw(a+math.Pi/2), 0.06, 0.04, 0.035, 0.015, hexc(0x8a7c58), hexc(0x9a8c66))
	}
}

func ardWSTankGate(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	W := WorldFrame()
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	gx := s * 0.42
	vf := Frame{v3(gx-s*0.2, s/2, 0.08), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	m.SetMat(MatCut)
	m.Extrude(vf, hwiArch(s*0.5, 0.85+0.04*p.A, 6), -s*0.2, s*0.2, 0.02, p.Wall, p.Wall.Scale(1.05))
	m.SetMat(MatPaint)
	m.Extrude(vf, hwiArch(s*0.53, 0.89+0.04*p.A, 6), -s*0.18, s*0.18, 0.01, p.Roof, p.Roof.Scale(0.85))
	th := 1.5 + 0.1*p.A
	for _, e := range []float64{-1, 1} {
		xwmBTowerW(m, p, gx, s/2+e*s*0.3, 0.08, 0.36, th, 0.55, false, true)
	}
	af := Frame{v3(gx, s/2, 0.08), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	m.SetMat(MatCut)
	m.Extrude(af, [][2]float64{{-s * 0.26, 0}, {s * 0.26, 0}, {s * 0.26, th * 0.82}, {0, th * 0.95}, {-s * 0.26, th * 0.82}}, -0.08, 0.04, 0.015, p.Wall, p.Wall.Scale(1.05))
	m.SetMat(MatFlat)
	var door []V3
	for _, q := range hwiArch(s*0.36, th*0.56, 6) {
		door = append(door, af.P(q[0], 0.045, q[1]))
	}
	m.Face(hexc(0x141216), door...)
	m.SetMat(MatPaint)
	m.Extrude(Frame{af.P(0, 0.04, 0), af.X, af.Y, af.Z}, hwiArch(s*0.4, th*0.6, 6), 0, 0.012, 0.004, p.Gold, p.Gold)
	hwiRose(m, af.At(0, 0.04, 0), 0, th*0.74, 0.12, p.Stone, hexc(0xff7050))
	ardSub(m, func(sm *Mesh) {
		hwiExorcist(sm, &SFCtx{PC: c.PC, F: c.F}, 1)
	}, v3(gx+s*0.26, s/2, 0.08), 0, s*0.34)
	rb := v3(s*0.82, s*0.16, 0.08)
	m.SetMat(MatMetal)
	m.BevelBox(W.At(rb.X, rb.Y, rb.Z+0.05), 0.12, 0.08, 0.05, 0.01, hwiGun, hwiSteel)
	for i := 0; i < 6; i++ {
		x := rb.X - 0.1 + float64(i)*0.04
		hh := 0.25 + 0.05*float64(i%3)
		m.LatheAxis(v3(x, rb.Y, rb.Z+0.1), v3(0, 0, 1), hh, [][2]float64{{0, 0.016}, {1, 0.016}}, 6, hwiBrass, true)
	}
	xwmBBrazier(m, p, v3(s*0.86, s*0.86, 0.08), 0.45, hexc(0xffb040))
	xwmBBrazier(m, p, v3(s*0.86, s*0.6, 0.08), 0.45, hexc(0xffb040))
}

var ardBlds = map[string]map[BKind]func(m *Mesh, c *SFBCtx){}

func ardReg(key string, k BKind, fn func(m *Mesh, c *SFBCtx)) {
	if ardBlds[key] == nil {
		ardBlds[key] = map[BKind]func(m *Mesh, c *SFBCtx){}
	}
	ardBlds[key][k] = fn
}

func ardBld(m *Mesh, k BKind, c *SFBCtx) bool {
	if c == nil || c.F == nil {
		return false
	}
	if fn := ardBlds[c.F.Key][k]; fn != nil {
		fn(m, c)
		return true
	}
	return false
}

func ardSub(m *Mesh, draw func(sm *Mesh), p V3, yaw, ith float64) {
	sm := NewMesh()
	sm.ZBuf = true
	draw(sm)
	ca, sa := math.Cos(yaw), math.Sin(yaw)
	sm.Transform(func(q V3) V3 {
		q = q.Mul(ith)
		return v3(p.X+q.X*ca-q.Y*sa, p.Y+q.X*sa+q.Y*ca, p.Z+q.Z)
	})
	m.Append(sm)
}

func ardTruss(m *Mesh, p V3, w, h float64, n int, col RGB) {
	m.SetMat(MatMetal)
	cs := [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}
	for _, o := range cs {
		q := p.Add(v3(o[0]*w, o[1]*w, 0))
		m.Tube(q, q.Add(v3(0, 0, h)), w*0.16+0.004, 4, col)
	}
	for k := 0; k < n; k++ {
		z0, z1 := float64(k)*h/float64(n), float64(k+1)*h/float64(n)
		for i := 0; i < 4; i++ {
			a, b := cs[i], cs[(i+1)%4]
			if i%2 == k%2 {
				a, b = b, a
			}
			m.Tube(p.Add(v3(a[0]*w, a[1]*w, z0)), p.Add(v3(b[0]*w, b[1]*w, z1)), w*0.08+0.003, 4, col.Scale(0.85))
		}
	}
	m.SetMat(MatPaint)
}

func ardUContainer(m *Mesh, p V3, yaw, l, w, h float64, col, pc RGB) {
	f := xhuW().At(p.X, p.Y, p.Z+h/2).Yaw(yaw)
	m.SetMat(MatPaint)
	m.BevelBox(f, l/2, w/2, h/2, 0.008, col, col.Scale(1.08))
	n := max(4, int(l/0.06))
	for i := 1; i < n; i++ {
		x := -l/2 + l*float64(i)/float64(n)
		for _, e := range []float64{-1, 1} {
			m.Groove(f.P(x, e*(w/2+0.001), -h/2+0.012), f.P(x, e*(w/2+0.001), h/2-0.012), f.Y.Mul(e), 0.006, col.Scale(0.7))
		}
	}
	m.Groove(f.P(l/2+0.001, 0, -h/2+0.01), f.P(l/2+0.001, 0, h/2-0.01), f.X, 0.006, col.Scale(0.55))
	m.Face(pc, f.P(-l*0.3, w/2+0.002, h*0.15), f.P(l*0.3, w/2+0.002, h*0.15), f.P(l*0.3, w/2+0.002, h*0.3), f.P(-l*0.3, w/2+0.002, h*0.3))
}

func ardUHeavyPad(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	xhuUSlab(m, cx, cy, s*0.47, s*0.47, 0.05, true)
	dx, dy := cx+s*0.1, cy+s*0.06
	hw, hd, dz := s*0.33, s*0.36, 0.22
	m.SetMat(MatMetal)
	for _, e := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}, {0, -1}, {0, 1}} {
		p := v3(dx+e[0]*(hw-0.05), dy+e[1]*(hd-0.05), 0.05)
		m.BevelBox(W.At(p.X, p.Y, (dz+0.05)/2), 0.03, 0.03, (dz-0.05)/2+0.02, 0.006, hhlUGun, hhlUGunL)
	}
	for _, e := range []float64{-1, 1} {
		m.Tube(v3(dx-hw+0.05, dy+e*(hd-0.05), 0.06), v3(dx, dy+e*(hd-0.05), dz-0.02), 0.008, 4, hhlUGun)
		m.Tube(v3(dx+hw-0.05, dy+e*(hd-0.05), 0.06), v3(dx, dy+e*(hd-0.05), dz-0.02), 0.008, 4, hhlUGun)
	}
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(dx, dy, dz), secOctC(hw*2, hd*2, s*0.08), 0, 0.04, 0.01, hexc(0x4e524c), hexc(0x5a5e58))
	hhlHazard(m, Frame{v3(dx+hw, dy, dz), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, -hd+s*0.08, hd-s*0.08, 0.005, 0.035, 0.002, 12)
	hhlHazard(m, Frame{v3(dx, dy+hd, dz), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, -hw+s*0.08, hw-s*0.08, 0.005, 0.035, 0.002, 12)
	xhuUPadMark(m, v3(dx, dy, dz+0.04), math.Min(hw, hd)*0.92, 10)
	rp := Frame{v3(dx-hw, dy-hd*0.45, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	m.SetMat(MatMetal)
	m.Extrude(rp, [][2]float64{{-0.12, 0.05}, {0.12, 0.05}, {0.12, dz + 0.04}, {-0.12, dz + 0.04}}, 0, 0.02, 0.004, hhlUSteel.Scale(0.8), hhlUSteel)
	m.Extrude(rp, [][2]float64{{-0.12, 0.05}, {0.12, 0.05}, {0.12, 0.06}, {-0.12, 0.06}}, 0, 0.32, 0.004, hhlUSteel.Scale(0.8), hhlUSteel)
	ramp := []V3{v3(dx-hw, dy-hd*0.45-0.12, dz+0.04), v3(dx-hw, dy-hd*0.45+0.12, dz+0.04), v3(dx-hw-0.34, dy-hd*0.45+0.12, 0.06), v3(dx-hw-0.34, dy-hd*0.45-0.12, 0.06)}
	m.Face(hhlUSteel.Scale(0.9), ramp...)
	pl := s * 0.62
	ardSub(m, func(sm *Mesh) {
		hhlLifter(sm, &SFCtx{PC: c.PC, F: c.F}, 1)
	}, v3(dx+s*0.02, dy, dz+0.04+pl*0.05), math.Pi*0.08, pl)
	cols := []RGB{c.Main, hexc(0x8a4a32), xhuUTan, hexc(0x4a5a6a)}
	nc := 3 + c.Age
	for i := 0; i < nc; i++ {
		row, lay := i%3, i/3
		p := v3(cx-s*0.36+float64(lay%2)*0.005, cy-s*0.3+float64(row)*s*0.17, 0.05+float64(lay)*0.15)
		ardUContainer(m, p, math.Pi/2, s*0.3, s*0.14, 0.15, cols[(i*3+lay)%4], c.PC)
	}
	rs := W.At(cx+s*0.36, cy-s*0.36, 0.05).Yaw(math.Pi * 0.75)
	m.SetMat(MatPaint)
	m.BevelBox(rs.At(0, 0, 0.06), 0.13, 0.06, 0.035, 0.01, xhuUYel, xhuUYel.Scale(1.1))
	m.BevelBox(rs.At(-0.06, 0.03, 0.13), 0.04, 0.035, 0.04, 0.008, xhuUYel.Scale(0.9), xhuUYel)
	m.SetMat(MatFlat)
	m.Face(hhlUGlass, rs.P(-0.019, 0.0, 0.11), rs.P(-0.019, 0.06, 0.11), rs.P(-0.019, 0.06, 0.16), rs.P(-0.019, 0.0, 0.16))
	m.SetMat(MatPaint)
	arm := FrameAlong(rs.P(-0.08, -0.02, 0.1), rs.P(0.2, -0.02, 0.36), v3(0, 0, 1))
	m.BevelBox(arm.At(0.19, 0, 0), 0.2, 0.025, 0.025, 0.006, xhuUYel, xhuUYel.Scale(1.1))
	m.BevelBox(W.At(arm.P(0.38, 0, 0).X, arm.P(0.38, 0, 0).Y, arm.P(0.38, 0, 0).Z-0.02).Yaw(math.Pi*0.75), 0.02, 0.1, 0.015, 0.004, hhlUGun, hhlUGunL)
	for _, q := range [][2]float64{{0.08, 1}, {-0.08, 1}, {0.08, -1}, {-0.08, -1}} {
		m.LatheAxis(rs.P(q[0], q[1]*0.065, 0.03), rs.Y.Mul(q[1]), 0.02, [][2]float64{{0, 0.03}, {1, 0.03}}, 8, hhlUTire, true)
	}
	xhuULamp(m, v3(cx-s*0.12, cy+s*0.43, 0.05), 0.75+0.05*float64(c.Age), -math.Pi*0.4)
	xhuULamp(m, v3(cx+s*0.43, cy-s*0.1, 0.05), 0.6, math.Pi)
}

func ardUHullSec(w, h, zd float64) [][2]float64 {
	return [][2]float64{{0, zd - h}, {w * 0.32, zd - h*0.55}, {w * 0.5, zd - h*0.1}, {w * 0.5, zd}, {-w * 0.5, zd}, {-w * 0.5, zd - h*0.1}, {-w * 0.32, zd - h*0.55}}
}

func ardUShipyard(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	dz := 0.12
	conc := hhlUConc
	m.SetMat(MatFerro)
	for i := 0; i < 5; i++ {
		x := cx - s*0.44 + float64(i)*s*0.22
		for _, y := range []float64{cy - s*0.44, cy - s*0.16, cy + s*0.16, cy + s*0.44} {
			if x < cx-s*0.2 || math.Abs(y-cy) > s*0.3 {
				m.BevelBox(W.At(x, y, (dz-0.18)/2), 0.035, 0.035, (dz+0.18)/2, 0.01, conc.Scale(0.75), conc.Scale(0.8))
			}
		}
	}
	m.BevelBox(W.At(cx-s*0.33, cy, dz-0.03), s*0.15, s*0.47, 0.035, 0.01, conc.Scale(0.9), conc)
	for _, e := range []float64{-1, 1} {
		m.BevelBox(W.At(cx+s*0.12, cy+e*s*0.38, dz-0.03), s*0.32, s*0.085, 0.035, 0.01, conc.Scale(0.9), conc)
		hhlHazard(m, Frame{v3(cx+s*0.12, cy+e*(s*0.38-s*0.085), 0), v3(1, 0, 0).Mul(-e), v3(0, -e, 0), v3(0, 0, 1)}, -s*0.3, s*0.3, dz-0.055, dz-0.01, 0.0015, 14)
		for i := 0; i < 3; i++ {
			p := v3(cx-s*0.08+float64(i)*s*0.18, cy+e*(s*0.31), dz+0.005)
			m.SetMat(MatMetal)
			m.LatheAxis(p, v3(0, 0, 1), 0.05, [][2]float64{{0, 0.022}, {0.6, 0.016}, {0.8, 0.026}, {1, 0.026}}, 6, hhlUGun, true)
			m.SetMat(MatFerro)
		}
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cx+s*0.44, cy, dz+0.03), 0.03, s*0.3, 0.025, 0.008, xhuUYel, xhuUYel.Scale(1.1))
	bl := s * 0.6
	bw := s * 0.2
	hf := Frame{v3(cx+s*0.12, cy, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	gray, grayL := hexc(0x6a7076), hexc(0x868c90)
	xs := []float64{-bl / 2, -bl * 0.3, bl * 0.15, bl * 0.38, bl / 2}
	secs := [][][2]float64{ardUHullSec(bw*0.85, 0.12, 0.1), ardUHullSec(bw, 0.13, 0.11), ardUHullSec(bw, 0.13, 0.11), ardUHullSec(bw*0.55, 0.12, 0.12), ardUHullSec(0.01, 0.06, 0.13)}
	m.SetMat(MatPaint)
	m.LoftF(hf, xs, secs, gray, true)
	m.Groove(hf.P(-bl*0.45, bw*0.5+0.002, 0.09), hf.P(bl*0.3, bw*0.5+0.002, 0.09), v3(0, 1, 0), 0.008, gray.Scale(0.6))
	m.Face(c.PC, hf.P(bl*0.05, bw*0.5+0.003, 0.065), hf.P(bl*0.25, bw*0.5+0.003, 0.065), hf.P(bl*0.25, bw*0.5+0.003, 0.085), hf.P(bl*0.05, bw*0.5+0.003, 0.085))
	m.Extrude(Frame{hf.P(-bl*0.08, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-bl * 0.16, 0.11}, {bl * 0.12, 0.11}, {bl * 0.06, 0.2}, {-bl * 0.14, 0.2}}, -bw*0.32, bw*0.32, 0.01, gray, grayL)
	m.Extrude(Frame{hf.P(-bl*0.1, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-bl * 0.08, 0.2}, {bl * 0.06, 0.2}, {bl * 0.02, 0.27}, {-bl * 0.07, 0.27}}, -bw*0.22, bw*0.22, 0.008, gray, grayL)
	m.SetMat(MatFlat)
	m.Face(hhlUGlass, hf.P(bl*0.0, -bw*0.2, 0.235), hf.P(bl*0.0, bw*0.2, 0.235), hf.P(-bl*0.02, bw*0.2, 0.26), hf.P(-bl*0.02, -bw*0.2, 0.26))
	m.SetMat(MatMetal)
	m.Tube(hf.P(-bl*0.12, 0, 0.27), hf.P(-bl*0.12, 0, 0.45), 0.008, 4, hhlUGun)
	m.Tube(hf.P(-bl*0.12, -0.06, 0.4), hf.P(-bl*0.12, 0.06, 0.4), 0.006, 4, hhlUGun)
	tp := hf.P(bl*0.24, 0, 0.11)
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(tp.X, tp.Y, tp.Z), secOctC(0.11, 0.1, 0.03), 0, 0.05, 0.008, gray, grayL)
	m.SetMat(MatMetal)
	m.Tube(tp.Add(v3(0.03, 0, 0.03)), tp.Add(v3(0.17, 0, 0.05)), 0.01, 6, hhlUGun)
	kp := v3(cx-s*0.33, cy+s*0.3, dz+0.005)
	th := 1.0 + 0.08*float64(c.Age)
	ardTruss(m, kp, 0.05, th, 6, xhuUYel)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(kp.X, kp.Y, kp.Z+th+0.06), 0.07, 0.07, 0.06, 0.012, xhuUYel, xhuUYel.Scale(1.1))
	m.SetMat(MatFlat)
	m.Face(hhlUGlass, kp.Add(v3(0.071, -0.05, th+0.05)), kp.Add(v3(0.071, 0.05, th+0.05)), kp.Add(v3(0.071, 0.05, th+0.1)), kp.Add(v3(0.071, -0.05, th+0.1)))
	m.SetMat(MatPaint)
	jy := -0.55
	jd := v3(math.Cos(jy), math.Sin(jy), 0)
	jf := Frame{kp.Add(v3(0, 0, th+0.16)), jd, v3(-jd.Y, jd.X, 0), v3(0, 0, 1)}
	m.BevelBox(jf.At(s*0.2, 0, 0), s*0.36, 0.035, 0.035, 0.008, xhuUYel, xhuUYel.Scale(1.1))
	hhlHazard(m, Frame{jf.P(s*0.2, 0.036, 0), jd, jf.Y, v3(0, 0, 1)}, -s*0.3, s*0.3, -0.025, 0.025, 0, 16)
	m.BevelBox(jf.At(-s*0.2, 0, -0.02), 0.08, 0.06, 0.05, 0.01, hhlUConc.Scale(0.7), hhlUConc.Scale(0.8))
	m.SetMat(MatMetal)
	m.Tube(jf.P(0, 0, 0.03), jf.P(0, 0, 0.16), 0.008, 4, hhlUGun)
	m.Tube(jf.P(0, 0, 0.16), jf.P(s*0.5, 0, 0.03), 0.005, 4, hhlUGun)
	m.Tube(jf.P(0, 0, 0.16), jf.P(-s*0.18, 0, 0.03), 0.005, 4, hhlUGun)
	tr := jf.P(s*0.42, 0, -0.04)
	m.BevelBox(W.At(tr.X, tr.Y, tr.Z), 0.04, 0.04, 0.02, 0.006, hhlUGun, hhlUGunL)
	m.Tube(tr, tr.Add(v3(0, 0, -th*0.55)), 0.004, 4, hhlUGun)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(tr.X, tr.Y, tr.Z-th*0.57), 0.08, 0.05, 0.012, 0.004, c.Main, c.Main.Scale(1.1))
	hp := W.At(cx-s*0.36, cy-s*0.3, dz)
	m.BevelBox(hp.At(0, 0, 0.12), 0.11, 0.13, 0.12, 0.015, c.Main, c.Main.Scale(1.1))
	m.BevelBox(hp.At(0, 0, 0.25), 0.12, 0.14, 0.012, 0.005, c.Main.Scale(0.7), c.Main.Scale(0.8))
	xhuUWins(m, xhuWall(hp.P(0.11, 0, 0), v3(0, 1, 0), v3(1, 0, 0)), -0.09, 0.09, 0.17, 0.05, 0.035, 3, hhlUAmber)
	hhlUEagle(m, Frame{hp.P(0, 0.131, 0.1), v3(-1, 0, 0), v3(0, -1, 0), v3(0, 0, 1)}, 0.06, xhuUWhite)
	xhuUAntenna(m, hp.P(-0.05, -0.05, 0.262), 0.32)
	xhuUTank(m, v3(cx-s*0.4, cy-s*0.02, dz), 0.06, 0.2, hexc(0x8a8f72))
	xhuUTank(m, v3(cx-s*0.27, cy-s*0.06, dz), 0.05, 0.16, hexc(0x9a7a3a))
	for i := 0; i < 1+c.Age; i++ {
		xhuUCrate(m, v3(cx-s*0.24, cy-s*0.12+float64(i%2)*0.12, dz+float64(i/2)*0.1), 0, 0.05, 0.05, 0.05, c.Main, c.PC)
	}
	for _, e := range []float64{-1, 1} {
		p := v3(cx+s*0.5, cy+e*s*0.36, -0.02)
		m.SetMat(MatPaint)
		m.LatheAxis(p, v3(0, 0, 1), 0.13, [][2]float64{{0, 0.05}, {0.3, 0.045}, {0.5, 0.02}, {1, 0.012}}, 6, ternRGB(e > 0, hexc(0x2a8a3a), hexc(0xc04020)), true)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xfff0a0), p.Add(v3(0, 0, 0.15)), 0.02)
	}
}

func ardUVehicleDepot(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	xhuUSlab(m, cx, cy, s*0.47, s*0.47, 0.06, true)
	ln, wd, h := s*0.4, s*0.84, 0.46+0.04*age
	hc := v3(cx-s*0.24, cy, 0)
	top := xhuUHall(m, c, hc.X, hc.Y, ln, wd, h, 0.06, 1)
	fr := xhuWall(v3(hc.X+ln/2, hc.Y, 0.06), v3(0, 1, 0), v3(1, 0, 0))
	for _, d := range []float64{-1, 1} {
		xhuUDoor(m, fr.At(d*wd*0.24, 0, 0), wd*0.36, h*0.74, c)
	}
	m.SetMat(MatPaint)
	m.BevelBox(fr.At(0, 0.02, h*0.45), 0.025, 0.02, h*0.45, 0.005, c.Main.Scale(0.62), c.Main.Scale(0.7))
	kp := v3(hc.X-ln*0.12, hc.Y-wd*0.3, top)
	m.BevelBox(W.At(kp.X, kp.Y, kp.Z+0.13), ln*0.3, wd*0.16, 0.13, 0.015, c.Main, c.Main.Scale(1.1))
	m.BevelBox(W.At(kp.X, kp.Y, kp.Z+0.27), ln*0.32, wd*0.17, 0.014, 0.005, c.Main.Scale(0.7), c.Main.Scale(0.8))
	m.SetMat(MatFlat)
	m.Face(hhlUGlass, v3(kp.X+ln*0.3+0.002, kp.Y-wd*0.13, kp.Z+0.14), v3(kp.X+ln*0.3+0.002, kp.Y+wd*0.13, kp.Z+0.14), v3(kp.X+ln*0.3+0.002, kp.Y+wd*0.13, kp.Z+0.22), v3(kp.X+ln*0.3+0.002, kp.Y-wd*0.13, kp.Z+0.22))
	m.Face(hhlUGlass, v3(kp.X-ln*0.25, kp.Y+wd*0.16+0.002, kp.Z+0.14), v3(kp.X+ln*0.25, kp.Y+wd*0.16+0.002, kp.Z+0.14), v3(kp.X+ln*0.25, kp.Y+wd*0.16+0.002, kp.Z+0.22), v3(kp.X-ln*0.25, kp.Y+wd*0.16+0.002, kp.Z+0.22))
	hhlUEagle(m, Frame{fr.P(wd*0.15, 0.004, h*0.9), fr.X, fr.Y.Mul(-1), fr.Z}, 0.08, xhuUWhite)
	xhuUAntenna(m, v3(kp.X-0.04, kp.Y-0.04, kp.Z+0.285), 0.38+0.06*age)
	for i := 0; i < 2+c.Age/2; i++ {
		xhuUVent(m, v3(hc.X-ln*0.2+float64(i%2)*ln*0.3, hc.Y+wd*0.05+float64(i/2)*wd*0.22, top+0.018), 0.06, c)
	}
	lp := v3(cx+s*0.2, cy+s*0.12, 0.06)
	lz := 0.14 + 0.02*age
	m.SetMat(MatPaint)
	m.BevelBox(W.At(lp.X, lp.Y, lp.Z+0.008), s*0.2, s*0.15, 0.01, 0.003, hexc(0x4e524c), hexc(0x55595a))
	m.SetMat(MatMetal)
	for _, e := range []float64{-1, 1} {
		m.Tube(v3(lp.X-s*0.12, lp.Y+e*s*0.08, lp.Z+0.02), v3(lp.X+s*0.12, lp.Y+e*s*0.08, lp.Z+lz), 0.012, 4, xhuUYel)
		m.Tube(v3(lp.X+s*0.12, lp.Y+e*s*0.08, lp.Z+0.02), v3(lp.X-s*0.12, lp.Y+e*s*0.08, lp.Z+lz), 0.012, 4, xhuUYel)
		m.BevelBox(W.At(lp.X, lp.Y+e*s*0.08, lp.Z+lz+0.012), s*0.16, 0.03, 0.012, 0.004, xhuUYel.Scale(0.9), xhuUYel)
	}
	wl := s * 0.36
	ardSub(m, func(sm *Mesh) {
		hhlBuggy(sm, &SFCtx{PC: c.PC, F: c.F}, 1, false)
	}, v3(lp.X, lp.Y, lp.Z+lz+0.024), math.Pi*0.5, wl)
	for i := 0; i < 3; i++ {
		p := v3(cx+s*0.4, cy-s*0.38+float64(i)*0.0, 0.06+float64(i)*0.035)
		m.LatheAxis(p, v3(0, 0, 1), 0.035, [][2]float64{{0, 0.06}, {0.5, 0.065}, {1, 0.06}}, 10, hhlUTire, true)
	}
	fp := W.At(cx+s*0.38, cy-s*0.18, 0.06)
	m.SetMat(MatPaint)
	m.BevelBox(fp.At(0, 0, 0.1), 0.04, 0.05, 0.1, 0.01, hexc(0x9a3a2a), hexc(0xaa4a3a))
	m.SetMat(MatFlat)
	m.Glow(hhlUAmber, fp.P(0.041, -0.03, 0.12), fp.P(0.041, 0.03, 0.12), fp.P(0.041, 0.03, 0.16), fp.P(0.041, -0.03, 0.16))
	m.SetMat(MatMetal)
	m.Tube(fp.P(0.03, 0.04, 0.14), fp.P(0.08, 0.1, 0.06), 0.006, 4, hhlUTire)
	xhuUCrate(m, v3(cx+s*0.06, cy-s*0.38, 0.06), 0, 0.06, 0.04, 0.04, hexc(0x9a3a2a), c.PC)
	xhuUTank(m, v3(cx-s*0.0, cy+s*0.42, 0.06), 0.04, 0.12, hexc(0x4a5a3a))
	xhuULamp(m, v3(cx+s*0.45, cy+s*0.42, 0.06), 0.5, math.Pi*1.2)
}

func ardUAssembly(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	xhuUSlab(m, cx, cy, s*0.47, s*0.47, 0.06, true)
	top := xhuUHall(m, c, cx-s*0.36, cy, s*0.18, s*0.86, 0.36, 0.06, 0)
	xhuUWins(m, xhuWall(v3(cx-s*0.27, cy, 0.06), v3(0, 1, 0), v3(1, 0, 0)), -s*0.35, s*0.35, 0.25, 0.07, 0.04, 6, hhlUAmber)
	sp := v3(cx-s*0.38, cy-s*0.36, top-0.05)
	m.SetMat(MatMetal)
	m.LatheAxis(sp, v3(0, 0, 1), 0.9+0.1*age, [][2]float64{{0, 0.07}, {0.85, 0.055}, {0.9, 0.065}, {1, 0.065}}, 8, hhlUGunL, true)
	m.SetMat(MatFlat)
	m.Face(xhuUDark, sp.Add(v3(-0.04, -0.04, 0.91+0.1*age)), sp.Add(v3(0.04, -0.04, 0.91+0.1*age)), sp.Add(v3(0.04, 0.04, 0.91+0.1*age)), sp.Add(v3(-0.04, 0.04, 0.91+0.1*age)))
	hhlHazard(m, Frame{sp.Add(v3(0.06, 0, 0)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, -0.05, 0.05, 0.7+0.1*age, 0.78+0.1*age, 0.001, 4)
	fx0, fx1 := cx-s*0.2, cx+s*0.42
	fy := s * 0.4
	fh := 1.0 + 0.08*age
	steel, steelL := c.Main.Scale(0.85), c.Main.Scale(1.05)
	m.SetMat(MatPaint)
	for _, x := range []float64{fx0, fx1} {
		for _, e := range []float64{-1, 1} {
			m.BevelBox(W.At(x, cy+e*fy, 0.06+fh/2), 0.045, 0.045, fh/2, 0.01, steel, steelL)
			m.BevelBox(W.At(x, cy+e*fy, 0.08), 0.07, 0.07, 0.02, 0.006, hhlUGun, hhlUGunL)
		}
	}
	for _, e := range []float64{-1, 1} {
		m.BevelBox(W.At((fx0+fx1)/2, cy+e*fy, 0.06+fh+0.04), (fx1-fx0)/2+0.06, 0.05, 0.04, 0.01, steel, steelL)
		hhlHazard(m, Frame{v3((fx0+fx1)/2, cy+e*fy+e*0.051, 0.06+fh+0.04), v3(e, 0, 0), v3(0, e, 0), v3(0, 0, 1)}, -(fx1-fx0)*0.4, (fx1-fx0)*0.4, -0.03, 0.03, 0, 14)
	}
	bx := cx + s*0.12
	m.BevelBox(W.At(bx, cy, 0.06+fh+0.12), 0.06, fy+0.05, 0.045, 0.01, hhlUGunL, hhlUSteel)
	m.SetMat(MatMetal)
	m.BevelBox(W.At(bx, cy-s*0.06, 0.06+fh+0.05), 0.07, 0.07, 0.035, 0.01, hhlUGun, hhlUGunL)
	m.Tube(v3(bx, cy-s*0.06, 0.06+fh+0.02), v3(bx, cy-s*0.06, 0.6), 0.005, 4, hhlUGun)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(bx, cy-s*0.06, 0.58), 0.14, 0.1, 0.012, 0.004, c.Main, c.Main.Scale(1.1))
	ap := v3(cx+s*0.12, cy+s*0.02, 0.06)
	m.SetMat(MatMetal)
	m.BevelBox(W.At(ap.X, ap.Y, ap.Z+0.04), s*0.26, s*0.17, 0.04, 0.01, hhlUGun, hhlUGunL)
	hhlHazard(m, Frame{v3(ap.X+s*0.26+0.001, ap.Y, ap.Z), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, -s*0.16, s*0.16, 0.01, 0.07, 0, 10)
	tl := s * 0.44
	ardSub(m, func(sm *Mesh) {
		hhlTrk(sm, &SFCtx{PC: c.PC, F: c.F}, 1)
	}, v3(ap.X, ap.Y, ap.Z+0.08), 0.15, tl)
	m.SetMat(MatMetal)
	wb := v3(ap.X-s*0.04, ap.Y+s*0.26, 0.06)
	m.LatheAxis(wb, v3(0, 0, 1), 0.08, [][2]float64{{0, 0.05}, {1, 0.04}}, 8, xhuUYel.Scale(0.9), true)
	j1 := wb.Add(v3(0.02, -0.04, 0.3))
	j2 := ap.Add(v3(0.02, s*0.1, 0.3))
	m.Tube(wb.Add(v3(0, 0, 0.08)), j1, 0.02, 6, xhuUYel)
	m.Tube(j1, j2, 0.016, 6, xhuUYel)
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xbfe8ff), j2.Add(v3(0, 0, -0.02)), 0.03)
	m.GlowDot(hexc(0xfff0a0), j2.Add(v3(0.02, -0.02, -0.05)), 0.015)
	for i := 0; i < 3+c.Age; i++ {
		m.SetMat(MatPaint)
		m.BevelBox(W.At(cx+s*0.36, cy-s*0.36, 0.07+float64(i)*0.024).Yaw(0.08*float64(i)), 0.1, 0.07, 0.011, 0.004, c.Main.Scale(0.9+0.05*float64(i%2)), c.Main.Scale(1.05))
	}
	for i := 0; i < 3; i++ {
		m.SetMat(MatMetal)
		m.LatheAxis(v3(cx-s*0.12+float64(i)*0.09, cy+s*0.43, 0.11), v3(0, 1, 0), 0.04, [][2]float64{{0, 0.05}, {1, 0.05}}, 10, hhlUGun, true)
	}
	xhuULamp(m, v3(cx+s*0.46, cy+s*0.46, 0.06), 0.55, math.Pi*1.25)
}

func ardUFieldArmory(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	xhuUSlab(m, cx, cy, s*0.47, s*0.47, 0.05, true)
	bc := v3(cx-s*0.1, cy-s*0.08, 0)
	bl, bw, bh := s*0.62, s*0.56, 0.42+0.03*age
	berm := hexc(0x6e6a4c)
	sec := [][2]float64{{-bw / 2, 0.05}, {bw / 2, 0.05}, {bw * 0.22, 0.05 + bh}, {-bw * 0.22, 0.05 + bh}}
	body := Frame{v3(bc.X, bc.Y, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	m.SetMat(MatGround)
	m.Extrude(body, sec, -bl/2, bl/2, 0.03, berm, berm.Scale(1.1))
	m.SetMat(MatFerro)
	ff := Frame{v3(bc.X+bl/2, bc.Y, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	m.Extrude(Frame{ff.O, v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-bw * 0.42, 0.05}, {bw * 0.42, 0.05}, {bw * 0.25, 0.05 + bh + 0.04}, {-bw * 0.25, 0.05 + bh + 0.04}}, -0.06, 0.02, 0.01, hhlUConc.Scale(0.9), hhlUConc)
	m.SetMat(MatMetal)
	m.BevelBox(ff.At(0, 0.07, 0.05+bh*0.36), bw*0.17, 0.03, bh*0.36, 0.01, hhlUSteel.Scale(0.75), hhlUSteel)
	m.Groove(ff.P(0, 0.101, 0.07), ff.P(0, 0.101, 0.05+bh*0.7), ff.Y, 0.01, xhuUDark)
	for _, e := range []float64{-1, 1} {
		m.Stud(ff.P(e*bw*0.1, 0.1, 0.05+bh*0.4), ff.Y, 0.03, 0.02, hhlUGun)
	}
	hhlHazard(m, ff, -bw*0.2, bw*0.2, 0.05+bh*0.74, 0.05+bh*0.8, 0.071, 8)
	m.SetMat(MatPaint)
	hhlUEagle(m, Frame{ff.P(0, 0.025, 0.05+bh*0.9), ff.X, ff.Y.Mul(-1), ff.Z}, 0.08, xhuUWhite)
	xhuUSandbags(m, v3(bc.X-bl*0.42, bc.Y+bw*0.2, 0.05+bh), v3(bc.X+bl*0.42, bc.Y+bw*0.2, 0.05+bh))
	for _, x := range []float64{-0.3, 0.3} {
		vp := v3(bc.X+bl*x, bc.Y-bw*0.12, 0.05+bh)
		m.SetMat(MatMetal)
		m.LatheAxis(vp, v3(0, 0, 1), 0.12, [][2]float64{{0, 0.025}, {0.7, 0.025}, {0.75, 0.06}, {1, 0.02}}, 8, hhlUGunL, true)
	}
	mp := W.At(bc.X-bl*0.05, bc.Y-bw*0.04, 0.05+bh).Yaw(0.2)
	m.SetMat(MatPaint)
	m.BevelBox(mp.At(0, 0, 0.04), 0.06, 0.06, 0.04, 0.01, hhlUGun, hhlUGunL)
	pod := Frame{mp.P(0, 0, 0.12), mp.X, mp.Y, mp.Z}.Pitch(0.5)
	m.BevelBox(pod, 0.1, 0.13, 0.07, 0.012, c.Main, c.Main.Scale(1.1))
	m.SetMat(MatFlat)
	for i := 0; i < 3; i++ {
		for j := 0; j < 2; j++ {
			q := pod.P(0.101, -0.08+float64(i)*0.08, -0.03+float64(j)*0.06)
			m.Face(xhuUDark, q.Add(pod.Y.Mul(-0.025)).Add(pod.Z.Mul(-0.02)), q.Add(pod.Y.Mul(0.025)).Add(pod.Z.Mul(-0.02)), q.Add(pod.Y.Mul(0.025)).Add(pod.Z.Mul(0.02)), q.Add(pod.Y.Mul(-0.025)).Add(pod.Z.Mul(0.02)))
		}
	}
	ry := cy + s*0.36
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cx, ry, 0.056), s*0.44, s*0.08, 0.006, 0.002, hexc(0x5a5a48), hexc(0x62624e))
	for i := 0; i < 2+min(c.Age, 2); i++ {
		tp := v3(cx-s*0.38+float64(i)*s*0.12, ry, 0.06)
		m.SetMat(MatMetal)
		m.Tube(tp, tp.Add(v3(0, 0, 0.2)), 0.007, 4, hhlUGun)
		m.SetMat(MatPaint)
		m.BevelBox(W.At(tp.X, tp.Y, tp.Z+0.24), 0.012, 0.05, 0.06, 0.003, xhuUWhite, xhuUWhite)
		m.SetMat(MatFlat)
		m.Face(hexc(0xb02a20), tp.Add(v3(0.013, -0.02, 0.22)), tp.Add(v3(0.013, 0.02, 0.22)), tp.Add(v3(0.013, 0.02, 0.26)), tp.Add(v3(0.013, -0.02, 0.26)))
	}
	xhuUSandbags(m, v3(cx+s*0.22, ry-s*0.07, 0.056), v3(cx+s*0.22, ry+s*0.07, 0.056))
	gp := W.At(cx+s*0.36, cy-s*0.3, 0.05).Yaw(math.Pi * 0.6)
	m.SetMat(MatPaint)
	m.ExtrudeZ(gp, secOctC(0.2, 0.2, 0.05), 0, 0.06, 0.01, hhlUConc.Scale(0.85), hhlUConc)
	m.BevelBox(gp.At(0, 0, 0.12), 0.07, 0.06, 0.05, 0.01, c.Main, c.Main.Scale(1.1))
	m.SetMat(MatMetal)
	for _, e := range []float64{-1, 1} {
		m.Tube(gp.P(0.05, e*0.025, 0.13), gp.P(0.26, e*0.025, 0.16), 0.012, 6, hhlUGun)
	}
	ca, cb := v3(bc.X+bl*0.2, bc.Y+bw*0.45, 0.12), v3(cx+s*0.36, cy+s*0.12, 0.16)
	cl := cb.Sub(ca).Len()
	cv := FrameAlong(ca, cb, v3(0, 0, 1))
	m.SetMat(MatMetal)
	m.BevelBox(cv.At(cl/2, 0, 0), cl/2, 0.04, 0.01, 0.004, hhlUGun, hhlUSteel)
	for _, t := range []float64{0.1, 0.5, 0.9} {
		q := lerp3(ca, cb, t)
		m.Tube(q, v3(q.X, q.Y, 0.05), 0.008, 4, hhlUGun)
	}
	for i := 0; i < 2+c.Age; i++ {
		xhuUCrate(m, v3(cx+s*0.4-float64(i%2)*0.12, cy+s*0.08+float64(i/2)*0.0, 0.05+float64(i/2)*0.1), 0, 0.05, 0.045, 0.05, hhlUOliveD, c.PC)
	}
	xhuULamp(m, v3(cx-s*0.44, cy+s*0.44, 0.05), 0.55, -math.Pi*0.25)
}

func ardWPal(c *SFBCtx) xwmBP {
	key := ""
	if c.F != nil {
		key = c.F.Key
	}
	base := xwmBP{PC: c.PC, Age: c.Age, A: float64(c.Age), Win: hwiWin, Glow: hexc(0xffb050)}
	switch key {
	case "guard":
		base.Stone, base.Wall, base.Dark = hexc(0x8c8a7c), hexc(0x6e7058), hexc(0x3e4034)
		base.Roof, base.Trim, base.Gold = c.Main.Scale(0.85), hwiBrass, hwiBrass
		return base
	case "eltha":
		base.Stone, base.Wall, base.Dark = hexc(0xb4ae9e), hwiMarble.Scale(0.95), hexc(0x2a2a30)
		base.Roof, base.Trim, base.Gold = hwiRoofDk.Scale(1.4), hwiSoBGold, hwiSoBGold
		return base
	}
	return xwmBPal(c)
}

func ardWEmblem(m *Mesh, c *SFBCtx, p xwmBP, fr Frame, x, z, s float64) {
	key := ""
	if c.F != nil {
		key = c.F.Key
	}
	g := Frame{fr.P(x, 0.01, z), fr.X, fr.Y, fr.Z}
	old := m.SetMat(MatPaint)
	switch key {
	case "guard":
		hwiCrest(m, g, s, s*0.08, p.Gold)
	case "eltha":
		hwiFleur(m, g.At(0, 0, -s*0.4), s, s*0.08, p.Gold)
	default:
		xwmBEmblem(m, p, fr, x, z, s)
	}
	m.SetMat(old)
}

func ardWLog(m *Mesh, p, ax V3, l, r float64, bark RGB) {
	ax = ax.Norm()
	b := p.Sub(ax.Mul(l / 2))
	m.SetMat(MatBark)
	m.LatheAxis(b, ax, l, [][2]float64{{0, r}, {1, r}}, 8, bark, false)
	m.SetMat(MatPlank)
	for _, e := range []float64{0, 1} {
		m.LatheAxis(b.Add(ax.Mul(l*e-0.002+0.004*e)), ax.Mul(1-2*e), 0.002, [][2]float64{{0, r * 0.98}, {1, r * 0.98}}, 8, hexc(0xc8a070), true)
	}
}

func ardWYard(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	W := WorldFrame()
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	z0 := 0.08
	hx, hy := s*0.36, s*0.42
	L, Wd, H := s*0.6, s*0.5, 0.5+0.04*p.A
	m.SetMat(MatCut)
	for _, x := range []float64{-L / 2, 0, L / 2} {
		for _, e := range []float64{-1, 1} {
			m.BevelBox(W.At(hx+x*0.92, hy+e*Wd*0.44, z0+H/2), 0.035, 0.035, H/2, 0.01, p.Stone, p.Stone.Scale(1.05))
		}
	}
	xwmBRoof(m, p, W.At(hx, hy, z0+H), L, Wd, 0.22, 0.06, false)
	bark := hexc(0x5a4632)
	for row, n := range []int{4, 3, 2} {
		for i := 0; i < n; i++ {
			y := hy - float64(n-1)*0.065 + float64(i)*0.13
			ardWLog(m, v3(hx, y, z0+0.065+float64(row)*0.11), v3(1, 0, 0), L*0.85, 0.06, bark.Scale(0.9+0.05*float64((i+row)%3)))
		}
	}
	m.SetMat(MatLeaf)
	for i := 0; i < 2+c.Age; i++ {
		q := v3(s*0.8-float64(i%2)*0.2, s*0.24+float64(i/2)*0.2, z0)
		m.BevelBox(W.At(q.X, q.Y, q.Z+0.07).Yaw(0.3*float64(i)), 0.08, 0.06, 0.07, 0.03, hexc(0x5a7a3a), hexc(0x6a8a44))
		m.SetMat(MatMetal)
		m.BevelBox(W.At(q.X, q.Y, q.Z+0.07).Yaw(0.3*float64(i)), 0.082, 0.012, 0.072, 0.004, hwiGun, hwiGun)
		m.SetMat(MatLeaf)
	}
	kp := v3(s*0.66, s*0.7, z0)
	m.SetMat(MatMetal)
	m.LatheAxis(kp, v3(0, 0, 1), 0.08, [][2]float64{{0, 0.12}, {1, 0.1}}, 8, hwiGun, true)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(kp.X, kp.Y, kp.Z+0.14).Yaw(0.6), 0.09, 0.07, 0.06, 0.015, p.Roof, p.Roof.Scale(1.08))
	j1 := kp.Add(v3(0, 0, 0.55+0.04*p.A))
	j2 := v3(hx+L*0.2, hy+Wd*0.6, z0+0.5)
	m.SetMat(MatMetal)
	m.Tube(kp.Add(v3(0, 0, 0.18)), j1, 0.03, 6, hwiSteel)
	m.Tube(j1, j2, 0.025, 6, hwiSteel)
	m.Tube(j2, j2.Add(v3(0, 0, -0.16)), 0.008, 4, hwiGun)
	for _, e := range []float64{-1, 1} {
		m.Tube(j2.Add(v3(0, 0, -0.16)), j2.Add(v3(e*0.07, 0, -0.26)), 0.01, 4, hwiGun)
	}
	ardWLog(m, j2.Add(v3(0, 0, -0.26)), v3(0.2, 1, 0), 0.38, 0.05, bark)
	gp := v3(s*0.24, s*0.8, z0)
	xwmBBox(m, p, gp.X, gp.Y, z0, 0.36, 0.3, 0.3, true)
	m.SetMat(MatMetal)
	m.LatheAxis(gp.Add(v3(0, 0, 0.32)), v3(0, 0, 1), 0.2, [][2]float64{{0, 0.06}, {1, 0.16}}, 8, hwiGun, true)
	xwmBStack(m, p, gp.Add(v3(-0.1, -0.08, 0.32)), 0.035, 0.4+0.05*p.A, true)
	fr, _ := xwmBWall(gp.X, gp.Y, 0.36, 0.3, 0)
	fr.O.Z = z0
	ardWEmblem(m, c, p, fr, 0, 0.18, 0.08)
	xwmBMast(m, p, v3(s*0.12, s*0.12, z0), 0.8+0.08*p.A, true)
}

func ardWGranary(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	W := WorldFrame()
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	z0 := 0.08
	type silo struct{ x, y, r, h float64 }
	ss := []silo{{0.3, 0.34, 0.2, 1.05}, {0.62, 0.26, 0.16, 0.85}, {0.3, 0.68, 0.16, 0.8}}
	if c.Age >= 2 {
		ss[0].h += 0.15
	}
	var tops []V3
	for i, q := range ss {
		b := v3(q.x*s, q.y*s, z0)
		h := q.h + 0.05*p.A
		m.SetMat(MatCut)
		m.LatheAxis(b, v3(0, 0, 1), h, [][2]float64{{0, q.r * 1.12}, {0.06, q.r * 1.12}, {0.08, q.r}, {1, q.r}}, 8, p.Wall.Scale(1-0.04*float64(i)), false)
		m.SetMat(MatMetal)
		for _, t := range []float64{0.3, 0.6, 0.9} {
			m.LatheAxis(b.Add(v3(0, 0, h*t)), v3(0, 0, 1), 0.035, [][2]float64{{0, q.r * 1.04}, {1, q.r * 1.04}}, 8, p.Dark, false)
		}
		m.SetMat(MatPaint)
		m.LatheAxis(b.Add(v3(0, 0, h)), v3(0, 0, 1), q.r*1.3, [][2]float64{{0, q.r * 1.14}, {0.15, q.r * 1.08}, {1, 0}}, 8, p.Roof, true)
		m.SetMat(MatMetal)
		m.Tube(b.Add(v3(0, 0, h+q.r*1.25)), b.Add(v3(0, 0, h+q.r*1.25+0.14)), 0.01, 4, p.Gold)
		m.GlowDot(p.Gold, b.Add(v3(0, 0, h+q.r*1.25+0.15)), 0.02)
		fr := Frame{b.Add(v3(q.r*0.93, q.r*0.37, 0)), v3(-0.37, 0.93, 0), v3(0.93, 0.37, 0), v3(0, 0, 1)}
		m.SetMat(MatPaint)
		m.BevelBox(fr.At(0, 0.012, 0.22), 0.06, 0.012, 0.09, 0.006, p.Dark, p.Dark)
		tops = append(tops, b.Add(v3(0, 0, h*0.82)))
	}
	for i := 1; i < len(tops); i++ {
		a, b := tops[0], tops[i]
		f := FrameAlong(a, b, v3(0, 0, 1))
		l := b.Sub(a).Len()
		m.SetMat(MatPaint)
		m.BevelBox(f.At(l/2, 0, 0), l/2, 0.05, 0.045, 0.01, p.Wall.Scale(0.9), p.Roof)
	}
	hp := v3(s*0.78, s*0.66, z0)
	m.SetMat(MatMetal)
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Tube(hp.Add(v3(d[0]*0.1, d[1]*0.1, 0)), hp.Add(v3(d[0]*0.09, d[1]*0.09, 0.3)), 0.016, 4, hwiGun)
	}
	m.LatheAxis(hp.Add(v3(0, 0, 0.22)), v3(0, 0, 1), 0.28, [][2]float64{{0, 0.05}, {0.6, 0.18}, {1, 0.2}}, 8, hexc(0x5a5048), true)
	m.TubePath([]V3{hp.Add(v3(-0.05, -0.05, 0.45)), v3(s*0.62, s*0.4, z0+0.55), tops[1]}, 0.025, 0.025, 6, hwiSteel)
	m.SetMat(MatCloth)
	for i := 0; i < 3+c.Age; i++ {
		q := v3(s*0.82-float64(i%3)*0.12, s*0.88-float64(i/3)*0.1, z0+float64(i/3)*0.06)
		m.BevelBox(W.At(q.X, q.Y, q.Z+0.04).Yaw(0.4*float64(i)), 0.06, 0.04, 0.035, 0.02, hexc(0xc8b088), hexc(0xd8c098))
	}
	ox, oy := s*0.76, s*0.2
	xwmBBox(m, p, ox, oy, z0, 0.34, 0.28, 0.32, true)
	fr, _ := xwmBWall(ox, oy, 0.34, 0.28, 0)
	fr.O.Z = z0
	ardWEmblem(m, c, p, fr, 0, 0.2, 0.08)
	xwmBMast(m, p, v3(ox-0.08, oy-0.06, z0+0.34), 0.5+0.06*p.A, false)
}

func ardWListenTower(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	cx, cy := s/2-0.1, s/2-0.1
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	xwmBBunker(m, p, cx, cy, 0.08, 1.1, 0.84, 0.4, p.Wall)
	th := 0.8 + 0.1*p.A
	xwmBTowerW(m, p, cx, cy, 0.48, 0.52, th, 0.45, false, true)
	fr, _ := xwmBWall(cx, cy, 0.52, 0.52, 0)
	fr.O.Z = 0.48
	ardWEmblem(m, c, p, fr, 0, th*0.35, 0.11)
	xwmBMast(m, p, v3(cx+0.2, cy-0.2, 0.48), th+0.3, true)
	q := v3(s*0.8, s*0.8, 0.08)
	m.SetMat(MatRock)
	for i := 0; i < 4+c.Age; i++ {
		a := float64(i) * 1.4
		o := q.Add(v3(math.Cos(a)*0.12, math.Sin(a)*0.12, 0.05+0.03*float64(i%2)))
		m.BevelBox(WorldFrame().At(o.X, o.Y, o.Z).Yaw(a), 0.06, 0.05, 0.045, 0.02, hexc(0x8a7a58).Scale(0.85+0.05*float64(i%3)), hexc(0x9a8a68))
	}
	xwmBCandles(m, v3(s*0.2, s*0.82, 0.08), 0.2, 4)
}

func ardWContainer(m *Mesh, p V3, yaw, l, w, h float64, col, pc RGB) {
	f := WorldFrame().At(p.X, p.Y, p.Z+h/2).Yaw(yaw)
	m.SetMat(MatPaint)
	m.BevelBox(f, l/2, w/2, h/2, 0.01, col, col.Scale(1.08))
	n := max(4, int(l/0.08))
	for i := 1; i < n; i++ {
		x := -l/2 + l*float64(i)/float64(n)
		m.Groove(f.P(x, w/2+0.001, -h/2+0.015), f.P(x, w/2+0.001, h/2-0.015), f.Y, 0.008, col.Scale(0.65))
	}
	m.Face(pc, f.P(-l*0.35, w/2+0.002, h*0.18), f.P(l*0.35, w/2+0.002, h*0.18), f.P(l*0.35, w/2+0.002, h*0.32), f.P(-l*0.35, w/2+0.002, h*0.32))
	m.SetMat(MatMetal)
	m.Groove(f.P(l/2+0.001, 0, -h/2+0.01), f.P(l/2+0.001, 0, h/2-0.01), f.X, 0.01, hwiGun)
}

func ardWDepot(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	W := WorldFrame()
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	z0 := 0.08
	pc := v3(s*0.66, s*0.62, 0)
	pr := s * 0.27
	xwmBPad(m, p, pc.X, pc.Y, z0+0.04, pr)
	ardWLander(m, p, v3(pc.X, pc.Y, z0+0.05), 0.75, s*0.36)
	cols := []RGB{p.Roof.Scale(0.9), hexc(0x4a5040), hexc(0x6a5a3a), p.Wall.Scale(0.8)}
	nl := 2 + min(c.Age, 1)
	for lay := 0; lay < nl; lay++ {
		for i := 0; i < 4-lay; i++ {
			y := s*0.14 + float64(i)*s*0.2 + float64(lay)*s*0.1
			ardWContainer(m, v3(s*0.2, y, z0+float64(lay)*0.2), math.Pi/2, s*0.18, s*0.16, 0.2, cols[(i+lay*3)%4], p.PC)
		}
	}
	gx := s * 0.2
	gh := 0.75 + 0.06*p.A
	m.SetMat(MatMetal)
	for _, y := range []float64{s * 0.06, s * 0.94} {
		for _, dx := range []float64{-0.18, 0.18} {
			m.BevelBox(W.At(gx+dx, y, z0+gh/2), 0.03, 0.03, gh/2, 0.008, hexc(0xc8a020), hexc(0xd8b030))
		}
		m.BevelBox(W.At(gx, y, z0+0.1), 0.2, 0.035, 0.03, 0.008, hwiGun, hwiGun)
	}
	for _, dx := range []float64{-0.18, 0.18} {
		m.BevelBox(W.At(gx+dx, s/2, z0+gh+0.04), 0.04, s*0.46, 0.04, 0.01, hexc(0xc8a020), hexc(0xd8b030))
	}
	m.BevelBox(W.At(gx, s*0.62, z0+gh+0.02), 0.22, 0.06, 0.035, 0.01, hwiGun, hwiSteel)
	m.Tube(v3(gx, s*0.62, z0+gh), v3(gx, s*0.62, z0+0.72), 0.006, 4, hwiGun)
	ardWContainer(m, v3(gx, s*0.62, z0+0.52), math.Pi/2, s*0.16, s*0.14, 0.18, cols[1], p.PC)
	ox, oy := s*0.74, s*0.16
	xwmBBox(m, p, ox, oy, z0, 0.5, 0.36, 0.42, true)
	xwmBRoof(m, p, W.At(ox, oy, z0+0.42), 0.5, 0.36, 0.16, 0.04, true)
	fr, _ := xwmBWall(ox, oy, 0.5, 0.36, 0)
	fr.O.Z = z0
	ardWEmblem(m, c, p, fr, 0, 0.3, 0.09)
	fy, hl := xwmBWall(ox, oy, 0.5, 0.36, 1)
	fy.O.Z = z0
	for i := 0; i < 2; i++ {
		hwiWindow(m, fy, -hl*0.5+float64(i)*hl, 0.2, 0.06, 0.12, p.Stone, p.Win, false)
	}
	xwmBMast(m, p, v3(ox-0.15, oy-0.1, z0+0.6), 0.5+0.06*p.A, true)
	xwmBCrates(m, p, v3(s*0.9, s*0.38, z0), 0.12, 3+min(c.Age, 1))
}

func ardWLander(m *Mesh, p xwmBP, base V3, yaw, l float64) {
	f := WorldFrame().At(base.X, base.Y, base.Z).Yaw(yaw)
	w, h := l*0.36, l*0.42
	hull := hexc(0x5c6064)
	m.SetMat(MatPaint)
	m.Extrude(f, [][2]float64{{-l / 2, 0.1}, {l * 0.3, 0.1}, {l / 2, h * 0.45}, {l * 0.34, h}, {-l * 0.42, h}, {-l / 2, h * 0.8}}, -w/2, w/2, 0.03, hull, hull.Scale(1.12))
	m.BevelBox(f.At(-l*0.05, 0, h+0.02), l*0.32, w*0.16, 0.03, 0.01, p.Roof, p.Roof.Scale(1.1))
	m.SetMat(MatFlat)
	m.Face(hexc(0x203038), f.P(l*0.44, -w*0.36, h*0.55), f.P(l*0.44, w*0.36, h*0.55), f.P(l*0.36, w*0.36, h*0.92), f.P(l*0.36, -w*0.36, h*0.92))
	m.SetMat(MatPaint)
	for _, e := range []float64{-1, 1} {
		wp := [][2]float64{{l * 0.12, e * w / 2}, {-l * 0.3, e * (w/2 + l*0.5)}, {-l * 0.42, e * (w/2 + l*0.48)}, {-l * 0.3, e * w / 2}}
		if e < 0 {
			for i, j := 0, len(wp)-1; i < j; i, j = i+1, j-1 {
				wp[i], wp[j] = wp[j], wp[i]
			}
		}
		m.ExtrudeZ(f.At(0, 0, h*0.42), wp, 0, 0.04, 0.01, hull.Scale(0.9), hull.Scale(1.05))
		m.Face(p.PC, f.P(-l*0.28, e*(w/2+l*0.42), h*0.42+0.042), f.P(-l*0.36, e*(w/2+l*0.44), h*0.42+0.042), f.P(-l*0.33, e*(w/2+l*0.3), h*0.42+0.042), f.P(-l*0.25, e*(w/2+l*0.28), h*0.42+0.042))
		ep := f.P(-l*0.2, e*(w/2+0.06), h*0.5)
		m.SetMat(MatMetal)
		m.LatheAxis(ep.Add(f.X.Mul(l*0.18)), f.X.Mul(-1), l*0.42, [][2]float64{{0, 0.05}, {0.2, 0.08}, {0.9, 0.075}, {1, 0.06}}, 8, hwiGun, true)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0x9ad0ff), ep.Add(f.X.Mul(-l*0.25)), 0.05)
		m.SetMat(MatPaint)
	}
	m.Extrude(Frame{f.P(-l*0.36, 0, h), f.X, f.Y, f.Z}, [][2]float64{{-l * 0.12, 0}, {l * 0.08, 0}, {-l * 0.08, h * 0.6}, {-l * 0.16, h * 0.6}}, -0.02, 0.02, 0.008, hull, p.Roof)
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{0.3, 1}, {0.3, -1}, {-0.3, 1}, {-0.3, -1}} {
		a := f.P(l*q[0], q[1]*w*0.4, 0.12)
		m.Tube(a, a.Add(f.Y.Mul(q[1]*0.06)).Add(v3(0, 0, -0.11)), 0.015, 4, hwiGun)
	}
}

func ardWOct(m *Mesh, p xwmBP, cx, cy, z, w, h float64, col RGB) float64 {
	W := WorldFrame().At(cx, cy, z)
	m.SetMat(MatCut)
	m.ExtrudeZ(W, secOctC(w, w, w*0.29), 0, h, 0.02, col, col.Scale(1.05))
	m.ExtrudeZ(W, secOctC(w+0.06, w+0.06, (w+0.06)*0.29), h-0.04, h+0.02, 0.01, p.Dark, p.Wall.Scale(0.9))
	return z + h + 0.02
}

func ardWGantry(m *Mesh, a, b V3, h float64, col RGB, rope bool) {
	m.SetMat(MatMetal)
	W := WorldFrame()
	for _, q := range []V3{a, b} {
		m.BevelBox(W.At(q.X, q.Y, q.Z+h/2), 0.035, 0.035, h/2, 0.008, col, col.Scale(1.1))
	}
	f := FrameAlong(a.Add(v3(0, 0, h)), b.Add(v3(0, 0, h)), v3(0, 0, 1))
	l := b.Sub(a).Len()
	m.BevelBox(f.At(l/2, 0, 0.03), l/2+0.05, 0.04, 0.04, 0.01, col, col.Scale(1.1))
	if rope {
		mid := lerp3(a, b, 0.5).Add(v3(0, 0, h))
		m.Tube(mid, mid.Add(v3(0, 0, -h*0.45)), 0.006, 4, hwiGun)
		m.BevelBox(W.At(mid.X, mid.Y, mid.Z-h*0.47), 0.03, 0.03, 0.02, 0.006, hwiGun, hwiSteel)
	}
}

func ardWForgeTemple(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	krs := p.Krs
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	cx, cy := s*0.42, s*0.42
	z := ardWOct(m, p, cx, cy, 0.08, s*0.62, 0.55+0.04*p.A, p.Wall)
	z = ardWOct(m, p, cx, cy, z, s*0.46, 0.38, p.Wall.Scale(0.95))
	z = ardWOct(m, p, cx, cy, z, s*0.3, 0.26+0.04*p.A, p.Wall.Scale(0.9))
	for side := 0; side < 2; side++ {
		fr, hl := xwmBWall(cx, cy, s*0.62, s*0.62, side)
		fr.O.Z = 0.08
		for _, x := range []float64{-hl * 0.55, hl * 0.55} {
			hwiButtress(m, fr, x, 0.14, 0.52, 0.12, 0.08, p.Wall.Scale(0.94), p.Wall)
		}
		if side == 1 {
			hwiWindow(m, fr, 0, 0.28, 0.1, 0.2, p.Stone, p.Glow, false)
		}
	}
	ff, _ := xwmBWall(cx, cy, s*0.62, s*0.62, 0)
	ff.O.Z = 0.08 - 0.14
	xwmBGate(m, p, ff, 0, 0.5, 0.42, 1)
	tf := hwiWallFrame(v3(cx+s*0.04, cy, z), v3(0, 1, 0), v3(1, 0, 0))
	m.SetMat(MatCut)
	m.BevelBox(WorldFrame().At(cx, cy, z+0.05), s*0.1, s*0.1, 0.05, 0.01, p.Stone, p.Stone)
	cogCol := hwiBrass
	if krs {
		cogCol = hwiAshSilver
	}
	xwmBCog(m, tf, 0, 0.32+0.03*p.A, 0.26+0.02*p.A, 10, cogCol, hwiBone)
	if krs {
		hwiKrsI(m, Frame{tf.P(0, 0.06, 0.32+0.03*p.A), tf.X, tf.Y, tf.Z}, 0.1, 0.012, p.Gold)
	}
	for _, e := range []float64{-1, 1} {
		xwmBStack(m, p, v3(cx-s*0.14, cy+e*s*0.14, z-0.4), 0.045, 0.75+0.08*p.A, true)
	}
	dp := v3(s*0.78, s*0.72, 0.08)
	ardWGantry(m, dp.Add(v3(-0.28, -0.26, 0)), dp.Add(v3(-0.28, 0.26, 0)), 1.2+0.05*p.A, hexc(0xc8a020), false)
	ardWGantry(m, dp.Add(v3(0.28, -0.26, 0)), dp.Add(v3(0.28, 0.26, 0)), 1.2+0.05*p.A, hexc(0xc8a020), false)
	m.SetMat(MatMetal)
	m.BevelBox(WorldFrame().At(dp.X, dp.Y, 0.1), 0.24, 0.24, 0.02, 0.006, hwiGun, hwiSteel)
	opt := xwmIronhulkOpt{Armor: xwmRed, Trim: xwmCream, R: xwdAssault, L: xwdFist}
	if krs {
		opt = xwmIronhulkOpt{Armor: xwmSil, Trim: xwmAshGld, R: xwdAssault, L: xwdFist}
	}
	ardSub(m, func(sm *Mesh) {
		xwmIronhulk(sm, &SFCtx{PC: c.PC, F: c.F}, 1, opt)
	}, dp.Add(v3(0, 0, 0.12)), math.Pi*0.75, 0.88)
	xwmBPipes(m, []V3{dp.Add(v3(-0.2, -0.1, 1.0)), dp.Add(v3(-0.05, -0.05, 0.75)), dp.Add(v3(-0.02, 0, 0.55))}, v3(0, 1, 0), 0.015, 3, hwiGun)
	xwmBCrates(m, p, v3(s*0.86, s*0.2, 0.08), 0.12, 3)
}

func ardWArsenal(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	W := WorldFrame()
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	cx, cy := s*0.4, s*0.42
	bw, bd, bh := s*0.56, s*0.6, 0.62+0.05*p.A
	xwmBBox(m, p, cx, cy, 0.08, bw, bd, bh, true)
	zt := 0.08 + bh + 0.02
	cs := []V3{v3(cx+bw/2, cy-bd/2, zt), v3(cx+bw/2, cy+bd/2, zt), v3(cx-bw/2, cy+bd/2, zt), v3(cx-bw/2, cy-bd/2, zt)}
	m.SetMat(MatCut)
	for i := 0; i < 4; i++ {
		a, b := cs[i], cs[(i+1)%4]
		out := lerp3(a, b, 0.5).Sub(v3(cx, cy, zt)).Norm()
		xwmBCrenLine(m, a, b, out, 5, 0.07, p.Wall, p.Wall.Scale(1.06))
	}
	m.BevelBox(W.At(cx, cy, zt-0.01), bw/2-0.04, bd/2-0.04, 0.015, 0.005, p.Stone.Scale(0.85), p.Stone.Scale(0.9))
	for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
		xwmBTowerW(m, p, cx+q[0]*bw/2, cy+q[1]*bd/2, 0.08, 0.26, bh+0.25, 0, true, q[0] > 0 || q[1] > 0)
	}
	ff, _ := xwmBWall(cx, cy, bw, bd, 0)
	ff.O.Z = 0.08 - 0.14
	xwmBGate(m, p, ff, 0, 0.4, 0.45, 0)
	ff.O.Z = 0.08
	ardWEmblem(m, c, p, ff, 0, bh*0.82, 0.12)
	xwmBStack(m, p, v3(cx-bw*0.25, cy-bd*0.2, zt), 0.05, 0.55+0.06*p.A, true)
	rx, ry := s*0.82, s*0.5
	m.SetMat(MatMetal)
	m.BevelBox(W.At(rx, ry, 0.12), 0.06, s*0.3, 0.035, 0.008, hwiGun, hwiSteel)
	for i := 0; i < 7; i++ {
		y := ry - s*0.27 + float64(i)*s*0.09
		b := v3(rx, y, 0.155)
		m.LatheAxis(b, v3(0, 0, 1), 0.22, [][2]float64{{0, 0.03}, {0.55, 0.03}, {0.62, 0.028}, {1, 0.004}}, 8, ternRGB(i%2 == 0, hwiBrass, hwiBrass.Scale(0.85)), true)
		m.LatheAxis(b.Add(v3(0, 0, 0.12)), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.0285}, {1, 0.0285}}, 8, hexc(0x3a2a20), false)
	}
	gx, gy := s*0.62, s*0.86
	m.Tube(v3(gx-0.2, gy, 0.42), v3(gx+0.2, gy, 0.42), 0.012, 5, hwiGun)
	for _, e := range []float64{-1, 1} {
		m.Tube(v3(gx+e*0.2, gy, 0.08), v3(gx+e*0.2, gy, 0.44), 0.015, 5, hwiGun)
	}
	for i := 0; i < 3; i++ {
		q := v3(gx-0.12+float64(i)*0.12, gy+0.03, 0.26)
		m.SetMat(MatPaint)
		m.BevelBox(W.At(q.X, q.Y, q.Z).Pitch(-0.1), 0.025, 0.03, 0.14, 0.008, hexc(0x2e2c28), p.Roof)
	}
	xwmBCrates(m, p, v3(s*0.86, s*0.14, 0.08), 0.13, 4)
}

func ardWHeavyCult(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	W := WorldFrame()
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	tx := s * 0.2
	th := 1.5 + 0.1*p.A
	for _, y := range []float64{s * 0.18, s * 0.82} {
		xwmBTowerW(m, p, tx, y, 0.08, 0.5, th, 0.5, true, true)
	}
	bz := 0.08 + th*0.72
	xwmBBox(m, p, tx, s/2, bz, 0.36, s*0.56, 0.22, true)
	gf := hwiWallFrame(v3(tx+0.18, s/2, bz-0.6), v3(0, 1, 0), v3(1, 0, 0))
	xwmBCog(m, gf, 0, 0.55, 0.62+0.04*p.A, 14, hwiBrass, hwiBone)
	ap := v3(s*0.62, s*0.5, 0.08)
	m.SetMat(MatMetal)
	m.BevelBox(W.At(ap.X, ap.Y, ap.Z+0.04), s*0.28, s*0.2, 0.04, 0.01, hwiGun, hwiSteel)
	m.SetMat(MatFlat)
	for i := 0; i < 10; i++ {
		y0 := ap.Y - s*0.2 + float64(i)*s*0.04
		m.Face(ternRGB(i%2 == 0, hexc(0xe0b020), hexc(0x1a1a1a)), v3(ap.X+s*0.28+0.002, y0, 0.09), v3(ap.X+s*0.28+0.002, y0+s*0.04, 0.09), v3(ap.X+s*0.28+0.002, y0+s*0.04, 0.155), v3(ap.X+s*0.28+0.002, y0, 0.155))
	}
	ardSub(m, func(sm *Mesh) {
		xwmHeavytrack(sm, &SFCtx{PC: c.PC, F: c.F}, 1, xwmRed, xwmCream, 0)
	}, ap.Add(v3(0, 0, 0.08)), 0, s*0.42)
	ardWGantry(m, v3(ap.X+s*0.06, s*0.08, 0.08), v3(ap.X+s*0.06, s*0.92, 0.08), 1.25+0.06*p.A, hexc(0xc8a020), true)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(ap.X+s*0.06, s*0.5, 0.08+1.25*0.5), 0.16, 0.1, 0.015, 0.005, xwmRed, xwmRed.Scale(1.1))
	xwmBPipes(m, []V3{v3(tx+0.25, s*0.2, 0.6), v3(s*0.4, s*0.22, 0.35), v3(ap.X-s*0.2, s*0.3, 0.14)}, v3(0, 0, 1), 0.018, 3, hwiGun)
	for i := 0; i < 2+min(c.Age, 2); i++ {
		b := v3(s*0.88, s*0.12+float64(i)*0.16, 0.08)
		m.SetMat(MatMetal)
		m.LatheAxis(b, v3(0, 0, 1), 0.2, [][2]float64{{0, 0.06}, {1, 0.06}}, 8, ternRGB(i%2 == 0, hexc(0x6a3a2a), hwiGun), true)
	}
}

func ardWTribunal(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	W := WorldFrame()
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.1)
	m.SetMat(MatCut)
	for i := 0; i < 3; i++ {
		w := s*0.78 - float64(i)*0.12
		m.ExtrudeZ(W.At(s*0.5-float64(i)*0.04, s/2, 0), secOctC(w, s*0.82-float64(i)*0.1, 0.04), 0.1+float64(i)*0.06, 0.16+float64(i)*0.06, 0.01, p.Stone.Scale(0.95), p.Stone)
	}
	z0 := 0.28
	bx := s * 0.38
	xwmBBox(m, p, bx, s/2, z0, s*0.4, s*0.66, 0.85+0.05*p.A, true)
	xwmBTowerW(m, p, s*0.24, s/2, z0, 0.42, 1.55+0.12*p.A, 0.6, false, true)
	px := bx + s*0.2 + 0.18
	ch := 0.8 + 0.05*p.A
	m.SetMat(MatMarble)
	for i := 0; i < 6; i++ {
		y := s/2 - s*0.28 + float64(i)*s*0.112
		b := v3(px, y, z0)
		m.LatheAxis(b, v3(0, 0, 1), ch, [][2]float64{{0, 0.06}, {0.05, 0.06}, {0.06, 0.045}, {0.94, 0.04}, {0.95, 0.06}, {1, 0.06}}, 8, p.Wall.Scale(1.08), true)
	}
	m.SetMat(MatCut)
	m.BevelBox(W.At(px, s/2, z0+ch+0.05), 0.12, s*0.33, 0.05, 0.01, p.Stone, p.Stone.Scale(1.05))
	m.Extrude(Frame{v3(px, s/2, z0+ch+0.1), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-s * 0.33, 0}, {s * 0.33, 0}, {0, 0.34}}, -0.1, 0.12, 0.01, p.Wall, p.Roof)
	pf := hwiWallFrame(v3(px+0.12, s/2, z0+ch+0.1), v3(0, 1, 0), v3(1, 0, 0))
	hwiKrsI(m, Frame{pf.P(0, 0.01, 0.15), pf.X, pf.Y, pf.Z}, 0.14, 0.015, p.Gold)
	fr, _ := xwmBWall(bx, s/2, s*0.4, s*0.66, 0)
	fr.O.Z = z0 - 0.14
	xwmBGate(m, p, fr, 0, 0.36, 0.55, 0)
	for _, e := range []float64{-1, 1} {
		ob := v3(s*0.86, s/2+e*s*0.36, 0.1)
		m.SetMat(MatCut)
		m.ExtrudeZ(WorldFrame().At(ob.X, ob.Y, ob.Z), secOctC(0.2, 0.2, 0.05), 0, 0.12, 0.01, p.Stone.Scale(0.9), p.Stone)
		m.LoftF(WorldFrame().At(ob.X, ob.Y, ob.Z+0.12).Pitch(math.Pi/2), []float64{0, 0.7, 0.82}, [][][2]float64{secOctC(0.12, 0.12, 0.02), secOctC(0.08, 0.08, 0.015), secOctC(0.006, 0.006, 0.001)}, p.Wall, true)
		of := hwiWallFrame(v3(ob.X+0.05, ob.Y, ob.Z+0.12), v3(0, 1, 0), v3(1, 0, 0))
		hwiKrsI(m, Frame{of.P(0, 0.005, 0.38), of.X, of.Y, of.Z}, 0.07, 0.01, p.Gold)
		xwmBBrazier(m, p, v3(s*0.9, s/2+e*s*0.2, 0.1), 0.35, hexc(0x9ad0ff))
	}
}

func ardWTankBays(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	W := WorldFrame()
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	bx := s * 0.3
	bw, bd, bh := s*0.4, s*0.86, 0.85+0.05*p.A
	xwmBBox(m, p, bx, s/2, 0.08, bw, bd, bh, true)
	m.SetMat(MatCut)
	m.BevelBox(W.At(bx, s/2, 0.08+bh+0.03), bw/2-0.02, bd/2-0.02, 0.02, 0.006, p.Stone.Scale(0.85), p.Stone.Scale(0.9))
	ff, hl := xwmBWall(bx, s/2, bw, bd, 0)
	ff.O.Z = 0.08 - 0.14
	for i := 0; i < 3; i++ {
		y := -hl + hl*2*(float64(i)+0.5)/3
		xwmBGate(m, p, ff, y, 0.62, 0.46, 1)
	}
	ff.O.Z = 0.08
	for i := 0; i <= 3; i++ {
		y := -hl + hl*2*float64(i)/3
		hwiButtress(m, ff, y, 0.14, bh*0.95, 0.14, 0.08, p.Wall.Scale(0.94), p.Wall)
	}
	ardWEmblem(m, c, p, ff, 0, bh*0.86, 0.1)
	m.SetMat(MatCloth)
	for i := 0; i < 8; i++ {
		y := s*0.1 + float64(i)*s*0.1
		m.BevelBox(W.At(bx+bw/2-0.06, y, 0.08+bh+0.09), 0.04, 0.05, 0.03, 0.015, hexc(0x8a7c58), hexc(0x9a8c66))
	}
	for _, y := range []float64{s * 0.25, s * 0.6} {
		xwmBStack(m, p, v3(bx-bw*0.2, y, 0.08+bh+0.05), 0.04, 0.22, false)
	}
	xwmBMast(m, p, v3(bx-bw*0.3, s*0.85, 0.08+bh+0.05), 0.75+0.06*p.A, true)
	ardSub(m, func(sm *Mesh) {
		xwgRuss(sm, &SFCtx{PC: c.PC, F: c.F}, 1, xwgRBattle, xwgSpHB)
	}, v3(s*0.68, s*0.48, 0.08), 0.25, s*0.4)
	m.SetMat(MatMetal)
	for i := 0; i < 2+min(c.Age, 1); i++ {
		q := v3(s*0.9, s*0.15+float64(i)*s*0.3, 0.08)
		for k := 0; k < 3; k++ {
			a := float64(k) / 3 * math.Pi
			d := v3(math.Cos(a)*0.12, math.Sin(a)*0.12, 0.1)
			m.Tube(q.Sub(d).Add(v3(0, 0, 0.1)), q.Add(d).Add(v3(0, 0, 0.0)), 0.015, 4, hwiGun)
		}
	}
	for i := 0; i < 3; i++ {
		b := v3(s*0.62+float64(i)*0.1, s*0.9, 0.08)
		m.LatheAxis(b, v3(0, 0, 1), 0.14, [][2]float64{{0, 0.045}, {1, 0.045}}, 8, ternRGB(i%2 == 0, hexc(0x6a3a2a), hexc(0x4a5040)), true)
	}
	xwmBCrates(m, p, v3(s*0.66, s*0.1, 0.08), 0.12, 3)
}

func ardWSManufactorum(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	bx, by := s*0.36, s*0.44
	bw, bd, bh := s*0.58, s*0.74, 0.55+0.04*p.A
	xwmBBox(m, p, bx, by, 0.08, bw, bd, bh, true)
	zt := 0.08 + bh + 0.02
	n := 3
	for i := 0; i < n; i++ {
		x0 := bx - bw/2 + float64(i)*bw/float64(n)
		x1 := x0 + bw/float64(n)
		rh := 0.3
		f := Frame{v3(0, by, 0), v3(1, 0, 0), v3(0, -1, 0), v3(0, 0, 1)}
		m.SetMat(MatPaint)
		m.Extrude(f, [][2]float64{{x0, zt}, {x1, zt}, {x1, zt + rh}, {x1 - 0.04, zt + rh}}, -bd/2+0.02, bd/2-0.02, 0.012, p.Roof, p.Roof.Scale(0.85))
		m.SetMat(MatFlat)
		m.Glow(p.Win.Scale(0.85), v3(x1+0.002, by-bd*0.42, zt+0.05), v3(x1+0.002, by+bd*0.42, zt+0.05), v3(x1+0.002, by+bd*0.42, zt+rh-0.05), v3(x1+0.002, by-bd*0.42, zt+rh-0.05))
	}
	for i := 0; i < 3; i++ {
		xwmBStack(m, p, v3(bx-bw*0.4, by-bd*0.35+float64(i)*bd*0.3, zt), 0.045, 0.6+0.1*float64(i%2)+0.06*p.A, true)
	}
	ff, _ := xwmBWall(bx, by, bw, bd, 0)
	ff.O.Z = 0.08 - 0.14
	xwmBGate(m, p, ff, -bd*0.1, 0.6, 0.42, 1)
	ff.O.Z = 0.08
	ardWEmblem(m, c, p, ff, bd*0.3, bh*0.55, 0.12)
	kp := v3(bx+bw*0.2, by+bd/2+0.15, 0.08)
	m.SetMat(MatMetal)
	m.LatheAxis(kp, v3(0, 0, 1), 0.9+0.05*p.A, [][2]float64{{0, 0.06}, {1, 0.04}}, 8, hwiGun, true)
	tip := v3(s*0.82, s*0.7, 0.9)
	m.Tube(kp.Add(v3(0, 0, 0.9+0.05*p.A)), tip, 0.025, 6, hexc(0xc8a020))
	m.Tube(tip, tip.Add(v3(0, 0, -0.35)), 0.006, 4, hwiGun)
	ardSub(m, func(sm *Mesh) {
		xwgVowBoxtrack(sm, &SFCtx{PC: c.PC, F: c.F}, 1, true)
	}, v3(s*0.8, s*0.42, 0.08), math.Pi*0.1, s*0.32)
	for i := 0; i < 2; i++ {
		b := v3(s*0.88, s*0.9-float64(i)*0.12, 0.08)
		m.SetMat(MatMetal)
		m.LatheAxis(b, v3(0, 0, 1), 0.16, [][2]float64{{0, 0.05}, {1, 0.05}}, 8, hexc(0x6a3a2a), true)
	}
}

func ardWCloister(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	W := WorldFrame()
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	cx, cy := s/2, s/2
	R := s * 0.38
	wd := s * 0.16
	h := 0.42 + 0.04*p.A
	type wing struct {
		c       V3
		l, w    float64
		ax, out V3
	}
	ws := []wing{{v3(cx+R, cy, 0), R * 2, wd, v3(0, 1, 0), v3(1, 0, 0)}, {v3(cx, cy+R, 0), R * 2, wd, v3(-1, 0, 0), v3(0, 1, 0)}, {v3(cx-R, cy, 0), R * 2, wd, v3(0, -1, 0), v3(-1, 0, 0)}, {v3(cx, cy-R, 0), R * 2, wd, v3(1, 0, 0), v3(0, -1, 0)}}
	for wi, w := range ws {
		o := w.c.Add(w.out.Mul(wd * 0.4))
		f := Frame{o, w.ax, w.out, v3(0, 0, 1)}
		m.SetMat(MatCut)
		m.BevelBox(f.At(0, 0, 0.08+h/2), w.l/2, 0.04, h/2, 0.01, p.Wall, p.Wall.Scale(1.05))
		in := w.c.Add(w.out.Mul(-wd * 0.45))
		fi := Frame{in, w.ax, w.out.Mul(-1), v3(0, 0, 1)}
		na := 5
		for i := 0; i <= na; i++ {
			x := -w.l/2 + 0.04 + (w.l-0.08)*float64(i)/float64(na)
			m.BevelBox(fi.At(x, 0, 0.08+h*0.42), 0.03, 0.03, h*0.42, 0.008, p.Stone, p.Stone.Scale(1.05))
		}
		m.BevelBox(fi.At(0, 0, 0.08+h*0.9), w.l/2, 0.035, h*0.1, 0.008, p.Wall, p.Wall.Scale(1.05))
		for i := 0; i < na; i++ {
			x := -w.l/2 + 0.04 + (w.l-0.08)*(float64(i)+0.5)/float64(na)
			m.SetMat(MatCut)
			m.Extrude(Frame{fi.P(x, 0.036, 0.08+h*0.55), fi.X, fi.Y, fi.Z}, hwiArch((w.l-0.08)/float64(na)-0.06, h*0.3, 4), 0, 0.01, 0.004, p.Stone.Scale(0.9), p.Stone)
		}
		m.SetMat(MatPaint)
		rf := Frame{w.c.Add(v3(0, 0, 0.08+h)), w.ax, w.out, v3(0, 0, 1)}
		m.Extrude(Frame{rf.O, rf.Y.Mul(-1), rf.X, rf.Z}, [][2]float64{{-wd * 0.6, 0}, {wd * 0.6, 0.12}, {wd * 0.6, 0.16}, {-wd * 0.6, 0.04}}, -w.l/2-0.04, w.l/2+0.04, 0.01, p.Roof, p.Roof.Scale(0.85))
		if wi == 0 {
			ardWEmblem(m, c, p, Frame{o.Add(w.out.Mul(0.041)), w.ax, w.out, v3(0, 0, 1)}, 0, h*0.55, 0.1)
		}
	}
	for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
		xwmBTowerW(m, p, cx+q[0]*R, cy+q[1]*R, 0.08, 0.2, h+0.2, 0.35+0.04*p.A, false, false)
	}
	m.SetMat(MatMarble)
	m.ExtrudeZ(W.At(cx, cy, 0.08), secOctC(R*1.4, R*1.4, R*0.3), 0, 0.02, 0.005, p.Stone.Scale(1.05), p.Wall)
	hwiSaintStatue(m, v3(cx, cy, 0.1), 0.6+0.05*p.A, p.Wall.Scale(1.05), p.Gold)
	for _, q := range [][2]float64{{0.18, 0.18}, {-0.18, -0.18}} {
		b := v3(cx+q[0]*s, cy+q[1]*s, 0.1)
		m.SetMat(MatCut)
		m.LatheAxis(b, v3(0, 0, 1), 0.1, [][2]float64{{0, 0.05}, {0.6, 0.04}, {0.8, 0.09}, {1, 0.1}}, 8, p.Stone, true)
		m.SetMat(MatFlat)
		m.Face(hexc(0x7ab0d8), b.Add(v3(-0.06, -0.06, 0.101)), b.Add(v3(0.06, -0.06, 0.101)), b.Add(v3(0.06, 0.06, 0.101)), b.Add(v3(-0.06, 0.06, 0.101)))
	}
}

func ardWTriptych(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	W := WorldFrame()
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	m.SetMat(MatCut)
	for i := 0; i < 2; i++ {
		m.ExtrudeZ(W.At(s*0.46-float64(i)*0.06, s/2, 0), secOctC(s*0.62-float64(i)*0.14, s*0.8-float64(i)*0.1, 0.03), 0.08+float64(i)*0.07, 0.15+float64(i)*0.07, 0.01, p.Stone.Scale(0.95), p.Stone)
	}
	z0 := 0.22
	sx := s * 0.32
	panels := []struct{ y, w, h float64 }{{-s * 0.27, s * 0.2, 1.0}, {0, s * 0.26, 1.45 + 0.1*p.A}, {s * 0.27, s * 0.2, 1.0}}
	for i, q := range panels {
		f := Frame{v3(sx, s/2+q.y, z0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		m.SetMat(MatCut)
		m.Extrude(f, hwiArch(q.w, q.h, 5), -0.06, 0.04, 0.012, p.Wall, p.Wall.Scale(1.05))
		m.SetMat(MatPaint)
		m.Extrude(f, hwiArch(q.w*0.86, q.h*0.92, 5), 0.04, 0.05, 0.004, p.Gold, p.Gold)
		m.SetMat(MatFlat)
		glass := []RGB{hexc(0xff6040), hexc(0xffc050), hexc(0x6090ff)}[i%3]
		var in []V3
		for _, pt := range hwiArch(q.w*0.7, q.h*0.8, 5) {
			in = append(in, f.P(pt[0], 0.052, pt[1]+q.h*0.04))
		}
		m.Glow(glass.Scale(0.85), in...)
		m.SetMat(MatPaint)
		hwiSpire(m, f.P(0, -0.01, q.h), 0.05, 0.32, 6, p.Roof)
	}
	cf := Frame{v3(sx+0.06, s/2, z0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	hwiCrest(m, Frame{cf.P(0, 0.01, 0.95), cf.X, cf.Y, cf.Z}, 0.16, 0.015, p.Gold)
	ax := s * 0.52
	m.SetMat(MatMarble)
	m.BevelBox(W.At(ax, s/2, z0+0.12), 0.1, s*0.18, 0.12, 0.01, p.Wall.Scale(1.05), p.Wall)
	m.SetMat(MatCloth)
	m.BevelBox(W.At(ax+0.02, s/2, z0+0.245), 0.11, s*0.12, 0.008, 0.003, hwiRoofDk.Scale(1.3), hwiRoofDk.Scale(1.5))
	xwmBCandles(m, v3(ax, s/2-s*0.12, z0+0.25), 0.12, 4)
	xwmBCandles(m, v3(ax, s/2+s*0.12, z0+0.25), 0.12, 4)
	for _, e := range []float64{-1, 1} {
		xwmBBrazier(m, p, v3(s*0.72, s/2+e*s*0.3, 0.08), 0.55+0.04*p.A, hexc(0xffb040))
	}
	for _, e := range []float64{-1, 1} {
		b := v3(s*0.72, s/2+e*s*0.1, 0.08)
		m.SetMat(MatCut)
		m.BevelBox(W.At(b.X, b.Y, b.Z+0.06), 0.06, 0.05, 0.06, 0.02, p.Stone.Scale(1.05), p.Stone)
		m.BevelBox(W.At(b.X-0.02, b.Y, b.Z+0.16).Pitch(0.3), 0.04, 0.045, 0.06, 0.02, p.Stone.Scale(1.05), p.Stone)
		m.LatheAxis(b.Add(v3(-0.04, 0, 0.23)), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.025}, {0.5, 0.03}, {1, 0.01}}, 6, p.Stone.Scale(1.05), true)
	}
}

func ardWReliquary(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	W := WorldFrame()
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	cx, cy := s/2, s/2
	m.SetMat(MatCut)
	for i := 0; i < 2; i++ {
		w := s*0.66 - float64(i)*0.16
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(w, w, w*0.25), 0.08+float64(i)*0.07, 0.15+float64(i)*0.07, 0.01, p.Stone.Scale(0.95), p.Stone)
	}
	z0 := 0.22
	kl, kw, kh := s*0.32, s*0.2, 0.3
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cx, cy, z0+kh/2), kl/2, kw/2, kh/2, 0.015, hexc(0x8a6a2a), p.Gold)
	m.BevelBox(W.At(cx, cy, z0+0.02), kl/2+0.02, kw/2+0.02, 0.02, 0.005, p.Gold, p.Gold)
	xwmBRoof(m, xwmBP{Roof: p.Gold, Wall: p.Gold, Dark: p.Gold.Scale(0.8)}, W.At(cx, cy, z0+kh), kl, kw, 0.14, 0.03, true)
	m.SetMat(MatFlat)
	for i := 0; i < 3; i++ {
		x := cx - kl*0.3 + float64(i)*kl*0.3
		m.Glow(hexc(0xffe0a0), v3(x-0.03, cy+kw/2+0.002, z0+0.08), v3(x+0.03, cy+kw/2+0.002, z0+0.08), v3(x+0.03, cy+kw/2+0.002, z0+0.22), v3(x-0.03, cy+kw/2+0.002, z0+0.22))
	}
	R := s * 0.27
	ch := 0.95 + 0.05*p.A
	for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
		b := v3(cx+q[0]*R, cy+q[1]*R, z0)
		m.SetMat(MatCut)
		m.ExtrudeZ(W.At(b.X, b.Y, b.Z), secOctC(0.1, 0.1, 0.03), 0, ch, 0.01, p.Wall, p.Wall.Scale(1.05))
		m.SetMat(MatPaint)
		hwiSpire(m, b.Add(v3(0, 0, ch+0.12)), 0.04, 0.28, 6, p.Roof)
	}
	for side := 0; side < 4; side++ {
		a := float64(side) * math.Pi / 2
		o := v3(math.Cos(a), math.Sin(a), 0)
		t := v3(-o.Y, o.X, 0)
		f := Frame{v3(cx, cy, z0+ch*0.55).Add(o.Mul(R)), t, o, v3(0, 0, 1)}
		m.SetMat(MatCut)
		m.Extrude(f, [][2]float64{{-R, ch * 0.42}, {R, ch * 0.42}, {R, ch * 0.5}, {-R, ch * 0.5}}, -0.04, 0.04, 0.008, p.Wall, p.Wall.Scale(1.05))
		m.SetMat(MatPaint)
		m.Extrude(f, [][2]float64{{-R + 0.05, 0}, {-R + 0.05, ch * 0.42}, {0, ch * 0.42}, {0, ch * 0.3}}, -0.02, 0.02, 0.005, p.Gold.Scale(0.9), p.Gold)
		m.Extrude(f, [][2]float64{{R - 0.05, 0}, {0, ch * 0.3}, {0, ch * 0.42}, {R - 0.05, ch * 0.42}}, -0.02, 0.02, 0.005, p.Gold.Scale(0.9), p.Gold)
	}
	m.SetMat(MatPaint)
	rz := z0 + ch + 0.06
	apex := v3(cx, cy, rz+0.5+0.04*p.A)
	rq := [][2]float64{{1, 1}, {-1, 1}, {-1, -1}, {1, -1}}
	for i := 0; i < 4; i++ {
		a, b := rq[i], rq[(i+1)%4]
		pa, pb := v3(cx+a[0]*R*1.12, cy+a[1]*R*1.12, rz), v3(cx+b[0]*R*1.12, cy+b[1]*R*1.12, rz)
		m.Face(p.Roof.Scale(0.9+0.1*float64(i%2)), pa, pb, apex)
	}
	m.Face(p.Roof.Scale(0.7), v3(cx+R*1.12, cy+R*1.12, rz), v3(cx+R*1.12, cy-R*1.12, rz), v3(cx-R*1.12, cy-R*1.12, rz), v3(cx-R*1.12, cy+R*1.12, rz))
	hwiFleurTop(m, v3(cx, cy, z0+ch+0.58+0.04*p.A), 0.12, p.Gold)
	for _, q := range [][2]float64{{0.42, 0.42}, {0.42, -0.42}, {-0.42, 0.42}, {-0.42, -0.42}} {
		xwmBCandles(m, v3(cx+q[0]*s, cy+q[1]*s, 0.08), 0.14, 3)
	}
}

func ardWHereticus(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := ardWPal(c)
	s := c.S
	W := WorldFrame()
	dark := xwmBP{Stone: hexc(0x4a4648), Wall: hexc(0x2e2c30), Dark: hexc(0x141216), Roof: hexc(0x5a1418), Trim: p.Gold, Gold: p.Gold, Win: hexc(0xff4020), Glow: hexc(0xff4020), PC: p.PC, Age: p.Age, A: p.A}
	xwmBPlinth(m, dark, s/2, s/2, s*0.96, s*0.96, 0.08)
	tx, ty := s*0.26, s*0.3
	th := 1.9 + 0.15*p.A
	xwmBTowerW(m, dark, tx, ty, 0.08, 0.62, th, 0, true, true)
	for k := 0; k < 8; k++ {
		a := float64(k) / 8 * 2 * math.Pi
		o := v3(math.Cos(a), math.Sin(a), 0)
		xpcSpike(m, v3(tx, ty, 0.08+th+0.1).Add(o.Mul(0.3)), v3(tx, ty, 0.08+th+0.32).Add(o.Mul(0.36)), 0.025, hwiGun)
	}
	fr, _ := xwmBWall(tx, ty, 0.62, 0.62, 0)
	fr.O.Z = 0.08
	hwiKrsI(m, Frame{fr.P(0, 0.02, th*0.62), fr.X, fr.Y, fr.Z}, 0.16, 0.015, p.Gold)
	gx, gy := s*0.3, s*0.7
	xwmBBox(m, dark, gx, gy, 0.08, s*0.42, s*0.42, 0.55, true)
	m.SetMat(MatCut)
	m.BevelBox(W.At(gx, gy, 0.08+0.6), s*0.2, s*0.2, 0.02, 0.006, dark.Stone, dark.Stone)
	for side := 0; side < 2; side++ {
		f2, hl := xwmBWall(gx, gy, s*0.42, s*0.42, side)
		f2.O.Z = 0.08
		for i := 0; i < 3; i++ {
			x := -hl*0.6 + float64(i)*hl*0.6
			m.SetMat(MatFlat)
			m.Glow(hexc(0xc02810), f2.P(x-0.05, 0.004, 0.28), f2.P(x+0.05, 0.004, 0.28), f2.P(x+0.05, 0.004, 0.42), f2.P(x-0.05, 0.004, 0.42))
			m.SetMat(MatMetal)
			for _, dx := range []float64{-0.03, 0, 0.03} {
				m.Tube(f2.P(x+dx, 0.01, 0.28), f2.P(x+dx, 0.01, 0.42), 0.005, 4, hwiGun)
			}
		}
	}
	ap := v3(tx+0.3, ty+0.05, 0.08+th*0.75)
	tip := v3(s*0.72, s*0.34, 0.08+th*0.78)
	m.SetMat(MatMetal)
	m.Tube(ap, tip, 0.03, 6, hwiGun)
	m.Tube(v3(tx+0.3, ty+0.05, 0.08+th*0.5), lerp3(ap, tip, 0.4), 0.02, 4, hwiGun)
	for i, t := range []float64{0.55, 0.95} {
		h := lerp3(ap, tip, t)
		cz := h.Z - 0.35 - 0.1*float64(i)
		m.Tube(h, v3(h.X, h.Y, cz+0.2), 0.005, 4, hwiGun)
		for k := 0; k < 6; k++ {
			a := float64(k) / 6 * 2 * math.Pi
			q := v3(h.X+math.Cos(a)*0.08, h.Y+math.Sin(a)*0.08, cz)
			m.Tube(q, q.Add(v3(0, 0, 0.2)), 0.006, 4, hwiGun)
		}
		m.LatheAxis(v3(h.X, h.Y, cz+0.2), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.09}, {1, 0.02}}, 6, hwiGun, true)
		m.LatheAxis(v3(h.X, h.Y, cz-0.01), v3(0, 0, 1), 0.015, [][2]float64{{0, 0.09}, {1, 0.09}}, 6, hwiGun, true)
	}
	fp := v3(s*0.74, s*0.66, 0.08)
	bark := hexc(0x4a3626)
	for k := 0; k < 6; k++ {
		a := float64(k) / 6 * math.Pi
		ardWLog(m, fp.Add(v3(0, 0, 0.05+0.03*float64(k%2))), v3(math.Cos(a), math.Sin(a), 0.15), 0.42, 0.035, bark)
	}
	m.SetMat(MatPlank)
	m.BevelBox(W.At(fp.X, fp.Y, fp.Z+0.45), 0.03, 0.03, 0.45, 0.008, bark, bark.Scale(1.1))
	m.BevelBox(W.At(fp.X, fp.Y, fp.Z+0.75), 0.03, 0.14, 0.025, 0.008, bark, bark.Scale(1.1))
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xff6020), fp.Add(v3(0, 0, 0.15)), 0.14)
	m.GlowDot(hexc(0xffb040), fp.Add(v3(0.02, 0.02, 0.28)), 0.09)
	m.GlowDot(hexc(0xffe080), fp.Add(v3(0, 0, 0.38)), 0.05)
	for _, e := range []float64{-1, 1} {
		b := v3(s*0.9, s/2+e*s*0.38, 0.08)
		m.SetMat(MatMetal)
		m.Tube(b, b.Add(v3(0, 0, 0.95)), 0.012, 5, hwiGun)
		hwiBanner(m, Frame{b.Add(v3(0, 0, 0.9)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.16, 0.5, hexc(0x8a1418), p.Gold)
	}
}

func hccHazard(m *Mesh, o, u, v, nrm V3, L, H float64, n int, a, b RGB) {
	u, v = u.Norm(), v.Norm()
	off := nrm.Norm().Mul(0.003)
	w := L / float64(n)
	sk := H * 0.7
	cl := func(x float64) float64 {
		return math.Max(0, math.Min(L, x))
	}
	p := func(x, y float64) V3 {
		return o.Add(off).Add(u.Mul(x)).Add(v.Mul(y))
	}
	for i := -1; i < n; i++ {
		col := a
		if (i+2)%2 == 1 {
			col = b
		}
		x0 := float64(i) * w
		m.Face(col, p(cl(x0), 0), p(cl(x0+w), 0), p(cl(x0+w+sk), H), p(cl(x0+sk), H))
	}
}

func hccAlpha(m *Mesh, from int, a float64) {
	for i := from; i < len(m.cur.F); i++ {
		m.cur.F[i].Alpha = a
	}
}

func hccGlowFrom(m *Mesh, from int) {
	for i := from; i < len(m.cur.F); i++ {
		m.cur.F[i].Glow = true
	}
}

func hccUpFrame(o V3) Frame {
	return Frame{o, v3(0, 0, 1), v3(1, 0, 0), v3(0, 1, 0)}
}

func hccLattice(m *Mesh, a, b V3, w float64, col RGB) {
	f := FrameAlong(a, b, v3(0, 0, 1))
	l := b.Sub(a).Len()
	h := w / 2
	cs := [][2]float64{{-h, -h}, {h, -h}, {h, h}, {-h, h}}
	for _, q := range cs {
		m.Tube(f.P(0, q[0], q[1]), f.P(l, q[0], q[1]), w*0.09, 4, col)
	}
	n := int(l / w)
	for i := 0; i < n; i++ {
		x0, x1 := l*float64(i)/float64(n), l*float64(i+1)/float64(n)
		for j := range cs {
			p, q := cs[j], cs[(j+1)%len(cs)]
			m.Tube(f.P(x0, p[0], p[1]), f.P(x1, q[0], q[1]), w*0.05, 4, col)
		}
	}
}

var (
	hccIloPaint = hexc(0x7d806a)
	hccIloPlate = hexc(0x8e99a3)
	hccIloEagle = hexc(0xd0a640)
)

func hccEagle(m *Mesh, f Frame, s float64, col RGB) {
	P := func(x, y float64) V3 {
		return f.P(x*s, y*s, 0.002)
	}
	m.Face(col, P(0, 0.36), P(0.09, 0.06), P(0, -0.42), P(-0.09, 0.06))
	m.Face(col, P(-0.05, 0.32), P(0.05, 0.32), P(0.08, 0.44), P(-0.02, 0.5))
	m.Face(col, P(-0.07, -0.34), P(0.07, -0.34), P(0.13, -0.56), P(-0.13, -0.56))
	for _, d := range []float64{-1, 1} {
		m.Face(col, P(d*0.06, 0.16), P(d*0.5, 0.46), P(d*0.56, 0.3), P(d*0.08, 0.0))
		m.Face(col, P(d*0.08, 0.0), P(d*0.5, 0.24), P(d*0.48, 0.09), P(d*0.08, -0.12))
		m.Face(col, P(d*0.07, -0.12), P(d*0.42, 0.02), P(d*0.36, -0.1), P(d*0.05, -0.26))
	}
}

func hccIloYard(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.06*a
	W := WorldFrame()
	wall := hexc(0x8a8e8c)
	wdk := hexc(0x5c605e)
	steel := c.Sec
	yel := c.Acc
	pc := c.PC
	m.SetMat(MatCut)
	m.BevelBox(W.At(s/2, s/2, 0.04), s/2-0.04, s/2-0.04, 0.04, 0.03, hccConc, hccConc.Scale(1.04))
	m.SetMat(MatPaint)
	hccHazard(m, v3(s-0.08, 0.3, 0.0815), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1), s-0.6, 0.08, 14, yel, hccBlack)
	x0, x1, y0, y1 := 0.35, 2.95, 0.55, 3.55
	h1 := 1.0 * g
	m.SetMat(MatPaint)
	m.BevelBox(W.At((x0+x1)/2, (y0+y1)/2, 0.08+h1/2), (x1-x0)/2, (y1-y0)/2, h1/2, 0.04, wall, wall.Scale(1.05))
	m.BevelBox(W.At(1.45, 1.75, h1+0.08+0.22*g), 0.95, 1.05, 0.22*g, 0.035, steel, steel.Scale(1.1))
	m.SetMat(MatPaint)
	for _, z := range []float64{0.4 * g, 0.75 * g} {
		m.Groove(v3(x1+0.001, y0+0.1, z), v3(x1+0.001, y1-0.1, z), v3(1, 0, 0), 0.02, wdk)
		m.Groove(v3(x0+0.1, y1+0.001, z), v3(x1-0.1, y1+0.001, z), v3(0, 1, 0), 0.02, wdk)
	}
	m.BevelBox(W.At((x0+x1)/2, y1+0.005, h1+0.03), (x1-x0)/2-0.03, 0.02, 0.035, 0.008, pc, pc)
	m.BevelBox(W.At(x1+0.005, (y0+y1)/2, h1+0.03), 0.02, (y1-y0)/2-0.03, 0.035, 0.008, pc, pc)
	df := Frame{v3(x1, 2.05, 0.08), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	m.BevelBox(df.At(0, 0.02, 0.36*g), 0.75, 0.03, 0.36*g, 0.02, wdk, wdk)
	m.SetMat(MatGrate)
	m.BevelBox(df.At(0, 0.04, 0.32*g), 0.66, 0.012, 0.32*g, 0.004, hexc(0x6a6e6a), hexc(0x6a6e6a))
	m.SetMat(MatPaint)
	hccHazard(m, df.P(-0.75, 0.055, 0.66*g), df.X, df.Z, df.Y, 1.5, 0.07, 12, yel, hccBlack)
	for _, d := range []float64{-1, 1} {
		hccHazard(m, df.P(d*0.72-0.035, 0.055, 0.0), df.Z, df.X, df.Y, 0.66*g, 0.07, 6, yel, hccBlack)
	}
	m.GlowDot(hexc(0xffb030), df.P(0.85, 0.06, 0.75*g), 0.05)
	m.SetMat(MatFlat)
	for _, y := range []float64{0.8, 1.0} {
		m.Glow(hexc(0xffe0a0), v3(x1+0.003, y, 0.55*g), v3(x1+0.003, y+0.12, 0.55*g), v3(x1+0.003, y+0.12, 0.7*g), v3(x1+0.003, y, 0.7*g))
	}
	m.Glow(c.Glow, v3(2.4+0.0035, 0.7, h1+0.2), v3(2.4+0.0035, 2.8, h1+0.2), v3(2.4+0.0035, 2.8, h1+0.3), v3(2.4+0.0035, 0.7, h1+0.3))
	m.SetMat(MatPaint)
	rz := h1 + 0.08 + 0.44*g
	hccEagle(m, Frame{v3(1.45, 1.75, rz), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, 1.25, hccIloEagle)
	m.SetMat(MatGrate)
	for _, q := range [][2]float64{{0.6, 3.0}, {1.1, 3.0}} {
		m.BevelBox(W.At(q[0], q[1], h1+0.14), 0.18, 0.2, 0.06, 0.02, wdk, hexc(0x4a4e4c))
	}
	m.SetMat(MatPaint)
	tx, ty := 0.75, 0.95
	th := 0.75 + 0.18*a
	tb := h1 + 0.08 + 0.44*g
	m.LatheAxis(v3(tx, ty, tb), v3(0, 0, 1), th, [][2]float64{{0, 0.26}, {0.8, 0.22}, {1, 0.22}}, 12, wall, false)
	m.SetMat(MatGlass)
	m.LatheAxis(v3(tx, ty, tb+th), v3(0, 0, 1), 0.2, [][2]float64{{0, 0.3}, {1, 0.34}}, 12, hexc(0x2c4a60), false)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(tx, ty, tb+th+0.2), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.36}, {0.6, 0.36}, {1, 0.2}}, 12, steel, true)
	m.SetMat(MatMetal)
	dp := v3(tx, ty, tb+th+0.4)
	m.Tube(v3(tx, ty, tb+th+0.28), dp, 0.03, 6, hccGun)
	m.LatheAxis(dp, v3(0.6, -0.4, 0.7).Norm(), 0.14, [][2]float64{{0, 0.02}, {0.4, 0.2}, {1, 0.34}}, 14, hexc(0xc4c6c0), true)
	m.Tube(dp, dp.Add(v3(0.6, -0.4, 0.7).Norm().Mul(0.32)), 0.012, 4, hccGun)
	for i, q := range [][2]float64{{2.6, 0.75}, {2.6, 3.3}} {
		hh := 0.9 + 0.2*a + float64(i)*0.15
		hccLattice(m, v3(q[0], q[1], h1+0.08), v3(q[0], q[1], h1+0.08+hh), 0.1, hccGun)
		m.GlowDot(hexc(0xff3020), v3(q[0], q[1], h1+0.12+hh), 0.04)
		if i == 0 {
			m.BevelBox(W.At(q[0], q[1], h1+0.12+hh).Yaw(float64(c.Age)*0.4), 0.04, 0.3, 0.06, 0.01, hexc(0xb0b2ac), hexc(0xc0c2bc))
		}
	}
	bx, by := 3.35, 0.75
	m.SetMat(MatPaint)
	m.LatheAxis(v3(bx, by, 0.08), v3(0, 0, 1), 0.3, [][2]float64{{0, 0.42}, {0.7, 0.38}, {1, 0.34}}, 14, steel, true)
	m.LatheAxis(v3(bx, by, 0.36), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.37}, {1, 0.37}}, 14, yel, true)
	cf := W.At(bx, by, 0.6).Yaw(2.0)
	m.BevelBox(cf, 0.34, 0.24, 0.18, 0.05, yel.Scale(0.9), yel)
	m.SetMat(MatGlass)
	m.BevelBox(cf.At(0.3, -0.08, 0.04), 0.05, 0.12, 0.09, 0.02, hexc(0x2c4a60), hexc(0x2c4a60))
	m.SetMat(MatCut)
	m.BevelBox(cf.At(-0.3, 0.1, -0.02), 0.08, 0.2, 0.14, 0.02, hccConc.Scale(0.8), hccConc)
	m.SetMat(MatMetal)
	reach := 1.0 + 0.1*a
	p0 := v3(bx-0.05, by+0.1, 0.78)
	p1 := v3(bx-0.25, by+0.6, 2.7*g)
	p2 := lerp3(p1, v3(2.9, 2.7, 2.3*g), reach)
	hccLattice(m, p0, p1, 0.24, yel)
	hccLattice(m, p1, p2, 0.18, yel)
	m.SetMat(MatPaint)
	m.Sphere(p1.X, p1.Y, p1.Z, 0.12, 10, steel)
	m.SetMat(MatMetal)
	m.Tube(v3(bx+0.15, by-0.05, 0.7), lerp3(p0, p1, 0.55), 0.06, 8, hccGun)
	m.Tube(v3(bx+0.15, by-0.05, 0.7), lerp3(v3(bx+0.15, by-0.05, 0.7), lerp3(p0, p1, 0.55), 0.55), 0.085, 8, yel.Scale(0.8))
	hk := v3(p2.X, p2.Y, 1.35*g)
	m.Tube(p2, hk, 0.012, 4, hccBlack)
	m.BevelBox(W.At(hk.X, hk.Y, hk.Z-0.05), 0.08, 0.06, 0.05, 0.015, yel.Scale(0.8), yel)
	m.SetMat(MatCut)
	m.BevelBox(W.At(hk.X, hk.Y, hk.Z-0.3).Yaw(0.6), 0.32, 0.16, 0.08, 0.02, hccConc.Scale(0.92), hccConc)
	m.SetMat(MatPaint)
	if c.Age >= 1 {
		m.BevelBox(W.At(0.35, 0.2+0.0, 0.3), 0.25, 0.15, 0.22, 0.03, wall.Scale(0.95), wall)
	}
	m.SetMat(MatPaint)
	for i := 0; i < 1+c.Age; i++ {
		p := v3(3.55-float64(i)*0.32, 3.55, 0.08)
		m.LatheAxis(p, v3(0, 0, 1), 0.36, [][2]float64{{0, 0.13}, {0.1, 0.14}, {0.9, 0.14}, {1, 0.11}}, 12, []RGB{steel, wall, steel, wall}[i%4], true)
		m.LatheAxis(p.Add(v3(0, 0, 0.16)), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.143}, {1, 0.143}}, 12, yel, false)
	}
	m.SetMat(MatMetal)
	fp := v3(2.75, 2.2, rz)
	m.Tube(fp, fp.Add(v3(0, 0, 0.7)), 0.015, 5, hccGun)
	m.SetMat(MatCloth)
	m.Face(pc, fp.Add(v3(0, 0, 0.69)), fp.Add(v3(0.04, 0.32, 0.66)), fp.Add(v3(0.04, 0.32, 0.46)), fp.Add(v3(0, 0, 0.49)))
}

func hccIloBarracks(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.06*a
	W := WorldFrame()
	wall := hexc(0x7c8070)
	wdk := hexc(0x50544a)
	roof := c.Sec
	yel := c.Acc
	pc := c.PC
	m.SetMat(MatCut)
	m.BevelBox(W.At(s/2, s/2, 0.035), s/2-0.04, s/2-0.04, 0.035, 0.025, hccConc, hccConc.Scale(1.04))
	x0, x1, y0, y1 := 0.35, 2.0, 0.3, 1.95
	h := 1.05 * g
	m.SetMat(MatPaint)
	m.BevelBox(W.At((x0+x1)/2, (y0+y1)/2, 0.07+h/2), (x1-x0)/2, (y1-y0)/2, h/2, 0.035, wall, wall.Scale(1.05))
	m.SetMat(MatPaint)
	m.BevelBox(W.At((x0+x1)/2, (y0+y1)/2, 0.07+h+0.03), (x1-x0)/2+0.04, (y1-y0)/2+0.04, 0.03, 0.012, roof, roof.Scale(1.1))
	m.Groove(v3(x1+0.001, y0+0.08, 0.07+h*0.5), v3(x1+0.001, y1-0.08, 0.07+h*0.5), v3(1, 0, 0), 0.02, wdk)
	m.BevelBox(W.At(x1+0.004, (y0+y1)/2, 0.07+h-0.08), 0.02, (y1-y0)/2-0.03, 0.03, 0.008, pc, pc)
	m.BevelBox(W.At((x0+x1)/2, y1+0.004, 0.07+h-0.08), (x1-x0)/2-0.03, 0.02, 0.03, 0.008, pc, pc)
	m.SetMat(MatFlat)
	for _, y := range []float64{0.45, 0.7, 1.55, 1.8} {
		for _, z := range []float64{0.3 * g, 0.75 * g} {
			m.Glow(hexc(0xffe0a0), v3(x1+0.003, y-0.06, z), v3(x1+0.003, y+0.06, z), v3(x1+0.003, y+0.06, z+0.13), v3(x1+0.003, y-0.06, z+0.13))
		}
	}
	for _, x := range []float64{0.6, 1.0, 1.4, 1.8} {
		m.Glow(hexc(0xffe0a0), v3(x-0.06, y1+0.003, 0.75*g), v3(x+0.06, y1+0.003, 0.75*g), v3(x+0.06, y1+0.003, 0.75*g+0.13), v3(x-0.06, y1+0.003, 0.75*g+0.13))
	}
	m.SetMat(MatPaint)
	df := Frame{v3(x1, 1.125, 0.07), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	m.BevelBox(df.At(0, 0.025, 0.25), 0.24, 0.03, 0.25, 0.015, wdk, wdk)
	m.SetMat(MatGrate)
	m.BevelBox(df.At(0, 0.045, 0.22), 0.19, 0.01, 0.22, 0.004, hexc(0x5a5e58), hexc(0x5a5e58))
	m.SetMat(MatPaint)
	hccHazard(m, df.P(-0.24, 0.056, 0.47), df.X, df.Z, df.Y, 0.48, 0.05, 6, yel, hccBlack)
	m.SetMat(MatMetal)
	m.Tube(df.P(0, 0.03, 0.56), df.P(0, 0.1, 0.56), 0.035, 8, hccGun)
	m.GlowDot(hexc(0xffc040), df.P(0, 0.105, 0.56), 0.035)
	m.SetMat(MatPaint)
	hccEagle(m, Frame{df.P(0, 0.002, 0.8*g), df.X, df.Z, df.Y}, 0.36, hccIloEagle)
	m.SetMat(MatCut)
	m.Extrude(Frame{v3(x1, 1.125, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{0, 0.07}, {0.45, 0.07}, {0, 0.14}}, -0.22, 0.22, 0.01, hccConc.Scale(0.95), hccConc)
	m.SetMat(MatCloth)
	exuHDSandbags(m, v3(2.25, 0.35, 0.07), v3(2.6, 0.9, 0.07), 3, hexc(0x9a8a62))
	exuHDSandbags(m, v3(2.6, 1.35, 0.07), v3(2.25, 1.9, 0.07), 3, hexc(0x9a8a62))
	m.SetMat(MatMetal)
	qy := 2.45
	var arch [][2]float64
	for i := 0; i <= 10; i++ {
		t := math.Pi * float64(i) / 10
		arch = append(arch, [2]float64{math.Cos(t) * 0.42, 0.07 + math.Sin(t)*0.42})
	}
	qf := Frame{v3(0, qy, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	qx1 := 1.55 + 0.25*a
	m.Extrude(qf, arch, 0.3, qx1, 0.02, hexc(0x8c9088), wall.Scale(0.9))
	for i := 1; i < 6+c.Age; i++ {
		x := 0.3 + (qx1-0.3)*float64(i)/float64(6+c.Age)
		for k := 0; k < 10; k++ {
			p0, p1 := arch[k], arch[k+1]
			n := v3(0, (p0[0]+p1[0])/2, (p0[1]+p1[1])/2-0.07).Norm()
			m.Groove(v3(x, qy+p0[0]*1.005, p0[1]*1.005), v3(x, qy+p1[0]*1.005, p1[1]*1.005), n, 0.015, wdk)
		}
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(qx1+0.005, qy, 0.27), 0.015, 0.14, 0.2, 0.01, wdk, wdk)
	m.GlowDot(hexc(0xffc040), v3(qx1+0.03, qy, 0.52), 0.03)
	rz := 0.07 + h + 0.06
	m.SetMat(MatMetal)
	fp := v3(0.55, 0.55, rz)
	m.Tube(fp, fp.Add(v3(0, 0, 0.75)), 0.015, 5, hccGun)
	m.SetMat(MatCloth)
	m.Face(pc, fp.Add(v3(0, 0, 0.74)), fp.Add(v3(0.3, 0.05, 0.71)), fp.Add(v3(0.3, 0.05, 0.52)), fp.Add(v3(0, 0, 0.55)))
	m.SetMat(MatMetal)
	m.Tube(v3(1.75, 1.7, rz), v3(1.75, 1.7, rz+0.6+0.15*a), 0.01, 4, hccGun)
	m.GlowDot(hexc(0xff3020), v3(1.75, 1.7, rz+0.62+0.15*a), 0.03)
	m.SetMat(MatGrate)
	m.BevelBox(W.At(1.0, 1.4, rz+0.06), 0.18, 0.18, 0.06, 0.02, wdk, hexc(0x44483f))
	if c.Age >= 2 {
		m.SetMat(MatPaint)
		m.BevelBox(W.At(1.6, 0.6, rz+0.2), 0.2, 0.2, 0.2, 0.025, wall, wall.Scale(1.05))
		m.BevelBox(W.At(1.6, 0.6, rz+0.43), 0.25, 0.25, 0.03, 0.01, roof, roof)
		m.SetMat(MatMetal)
		m.LatheAxis(v3(1.82, 0.6, rz+0.3), v3(1, -0.3, -0.3).Norm(), 0.08, [][2]float64{{0, 0.04}, {1, 0.055}}, 10, hccGun, true)
		m.GlowDot(hexc(0xfff4d0), v3(1.82, 0.6, rz+0.3).Add(v3(1, -0.3, -0.3).Norm().Mul(0.085)), 0.045)
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(2.6, 2.55, 0.17), 0.16, 0.12, 0.1, 0.015, roof.Scale(0.9), roof)
	m.BevelBox(W.At(2.7, 2.2, 0.15), 0.1, 0.1, 0.08, 0.012, wall.Scale(0.85), wall.Scale(0.95))
}

var (
	hdnSpice = hexc(0xe07a28)
)

func hdnRivets(m *Mesh, a, b, n V3, sp, r float64, c RGB) {
	k := int(b.Sub(a).Len() / sp)
	for i := 0; i <= k; i++ {
		m.Stud(lerp3(a, b, float64(i)/math.Max(1, float64(k))), n, r, r*0.7, c)
	}
}

func hdnRoundRect(x0, y0, x1, y1, r float64, k int) [][2]float64 {
	var out [][2]float64
	cs := [][3]float64{{x1 - r, y0 + r, -math.Pi / 2}, {x1 - r, y1 - r, 0}, {x0 + r, y1 - r, math.Pi / 2}, {x0 + r, y0 + r, math.Pi}}
	for _, q := range cs {
		for i := 0; i <= k; i++ {
			a := q[2] + float64(i)/float64(k)*math.Pi/2
			out = append(out, [2]float64{q[0] + math.Cos(a)*r, q[1] + math.Sin(a)*r})
		}
	}
	return out
}

func hdnArchProf(w, h float64, k int) [][2]float64 {
	r := w / 2
	out := [][2]float64{{-r, 0}, {r, 0}}
	for i := 0; i <= k; i++ {
		a := float64(i) / float64(k) * math.Pi
		out = append(out, [2]float64{math.Cos(a) * r, h + math.Sin(a)*r})
	}
	return out
}

func hdnWall(o, along, out V3) Frame {
	return Frame{o, along.Norm(), out.Norm(), v3(0, 0, 1)}
}

func hdnBand(m *Mesh, a, b, up, n V3, h, e float64, col RGB) {
	o := n.Norm().Mul(e)
	m.Face(col, a.Add(o), b.Add(o), b.Add(up.Mul(h)).Add(o), a.Add(up.Mul(h)).Add(o))
}

func hdnMark(m *Mesh, kind int, o, n, du V3, s float64) {
	rypMark(m, kind, o, n, du, s)
	m.Begin(1)
}

func hdnSpikeF(m *Mesh, p, d V3, l, r float64, c RGB) {
	m.LatheAxis(p, d.Norm(), l, [][2]float64{{0, r}, {0.25, r * 0.85}, {1, 0}}, 4, c, true)
}

func hdnHazard(m *Mesh, f Frame, x0, x1, z0, z1, e float64, n int) {
	old := m.SetMat(MatFlat)
	w := (x1 - x0) / float64(n)
	sh := (z1 - z0) * 0.6
	for i := 0; i < n; i++ {
		a := x0 + float64(i)*w
		col := hexc(0xd8a818)
		if i%2 == 1 {
			col = hexc(0x161616)
		}
		b := math.Min(x1, a+w)
		m.Face(col, f.P(a, e, z0), f.P(b, e, z0), f.P(math.Min(x1, b+sh), e, z1), f.P(math.Min(x1, a+sh), e, z1))
	}
	m.SetMat(old)
}

func hdnArcBand(m *Mesh, o V3, r0, r1, z0, z1, a0, a1 float64, n int, col RGB, glow bool) {
	for i := 0; i < n; i++ {
		a := a0 + (a1-a0)*float64(i)/float64(n)
		b := a0 + (a1-a0)*float64(i+1)/float64(n)
		ca, sa := math.Cos(a), math.Sin(a)
		cb, sb := math.Cos(b), math.Sin(b)
		p := []V3{o.Add(v3(ca*r0, sa*r0, z0)), o.Add(v3(cb*r0, sb*r0, z0)), o.Add(v3(cb*r1, sb*r1, z1)), o.Add(v3(ca*r1, sa*r1, z1))}
		if glow {
			m.Glow(col, p...)
		} else {
			m.Face(col, p...)
		}
	}
}

var (
	hdnCapCream = hexc(0xdcd6c4)
	hdnCapTeal  = hexc(0x2f6a6e)
	hdnCapSuit  = hexc(0x2c5262)
	hdnCapSteel = hexc(0x8a96a2)
	hdnCapBlue  = hexc(0x9ad8ff)
)

func hdnTaper(m *Mesh, cx, cy, z0, z1, wx0, wy0, wx1, wy1, ch0, ch1 float64, side, top RGB) {
	f := Frame{v3(cx, cy, z0), v3(0, 0, 1), v3(0, 1, 0), v3(1, 0, 0)}
	m.LoftF(f, []float64{0, z1 - z0}, [][][2]float64{secOctC(wy0, wx0, ch0), secOctC(wy1, wx1, ch1)}, side, false)
	sec := secOctC(wy1, wx1, ch1)
	pts := make([]V3, len(sec))
	for i, q := range sec {
		pts[i] = v3(cx+q[1], cy+q[0], z1)
	}
	m.Face(top, pts...)
}

func hdnSlope(o, along, out V3, hh, lean float64) Frame {
	out = out.Norm()
	return Frame{o, along.Norm(), out.Mul(hh).Add(v3(0, 0, lean)).Norm(), v3(0, 0, hh).Sub(out.Mul(lean)).Norm()}
}

func hdnArchDoor(m *Mesh, f Frame, w, h, depth float64, door, frame RGB) {
	m.Extrude(Frame{f.O, f.X, f.Y, f.Z}, hdnArchProf(w, h, 10), 0, depth*0.4, 0.004, door, door)
	r := w / 2
	t := w * 0.09
	for _, d := range []float64{-1, 1} {
		m.BevelBox(f.At(d*(r+t/2), depth*0.5, h/2), t/2, depth/2, h/2, t*0.2, frame, frame)
	}
	k := 9
	for i := 0; i < k; i++ {
		a := math.Pi * (float64(i) + 0.5) / float64(k)
		p := f.P(math.Cos(a)*(r+t/2), depth*0.5, h+math.Sin(a)*(r+t/2))
		g := Frame{p, f.X.Mul(-math.Sin(a)).Add(f.Z.Mul(math.Cos(a))), f.Y, f.X.Mul(math.Cos(a)).Add(f.Z.Mul(math.Sin(a)))}
		m.BevelBox(g, (r+t/2)*math.Pi/float64(k)/2*1.08, depth/2, t/2, t*0.2, frame, frame)
	}
	for i := 1; i < 5; i++ {
		z := h * float64(i) / 5
		m.Groove(f.P(-r*0.95, depth*0.4+0.001, z), f.P(r*0.95, depth*0.4+0.001, z), f.Y, w*0.015, door.Scale(0.6))
	}
}

func hdnBanner(m *Mesh, f Frame, x, z, w, h, e float64, cloth, trim RGB) {
	old := m.SetMat(MatCloth)
	m.Face(cloth, f.P(x-w/2, e, z), f.P(x+w/2, e, z), f.P(x+w/2, e, z-h), f.P(x, e, z-h-w*0.4), f.P(x-w/2, e, z-h))
	m.Face(trim, f.P(x-w/2, e+0.002, z), f.P(x+w/2, e+0.002, z), f.P(x+w/2, e+0.002, z-w*0.12), f.P(x-w/2, e+0.002, z-w*0.12))
	m.SetMat(MatMetal)
	m.Tube(f.P(x-w*0.6, e+0.01, z+0.01), f.P(x+w*0.6, e+0.01, z+0.01), w*0.04, 6, trim)
	m.SetMat(old)
}

func hdnFlagPole(m *Mesh, base V3, h, fl float64, dir V3, pole, cloth RGB) V3 {
	old := m.SetMat(MatMetal)
	m.Tube(base, base.Add(v3(0, 0, h)), 0.018, 6, pole)
	m.Sphere(base.X, base.Y, base.Z+h+0.02, 0.03, 8, pole)
	m.SetMat(MatCloth)
	top := base.Add(v3(0, 0, h-0.02))
	d := dir.Norm().Mul(fl)
	m.Face(cloth, top, top.Add(d).Add(v3(0, 0, -0.03)), top.Add(d).Add(v3(0, 0, -fl*0.58)), top.Add(v3(0, 0, -fl*0.6)))
	m.SetMat(old)
	return top
}

func hdnCapYard(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.1*a
	W := WorldFrame()
	cream, teal, gold, pc := hexc(0xe6e0cc), hexc(0x2f6a78), hexc(0xc9a23a), c.PC
	conc := hexc(0xb4ae9e)
	cx, cy := s/2, s/2
	m.SetMat(MatFerro)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.97, s*0.97, s*0.2), 0, 0.1, 0.03, conc, conc.Scale(1.05))
	m.SetMat(MatFlat)
	for _, y := range []float64{1.2, 2.3} {
		m.Face(hexc(0xd8b040), v3(3.0, y, 0.102), v3(3.85, y, 0.102), v3(3.85, y+0.05, 0.102), v3(3.0, y+0.05, 0.102))
	}
	m.SetMat(MatPaint)
	H := 0.85 * g
	plan := hdnRoundRect(0.35, 0.45, 2.95, 3.0, 0.55, 4)
	m.ExtrudeZ(W, polyInset(plan, -0.03), 0.1, 0.22, 0.02, teal, teal)
	m.ExtrudeZ(W, plan, 0.22, H, 0.03, cream, cream)
	m.ExtrudeZ(W, polyInset(plan, -0.035), H, H+0.06, 0.015, gold, gold)
	m.ExtrudeZ(W, polyInset(plan, 0.04), H+0.06, H+0.1, 0.02, cream.Scale(0.95), cream.Scale(1.02))
	df := hdnWall(v3(2.95, 1.75, 0.1), v3(0, 1, 0), v3(1, 0, 0))
	hdnArchDoor(m, df, 0.92, 0.26, 0.06, hexc(0x3a3e40), teal)
	for _, x := range []float64{-0.72, 0.72} {
		hdnBanner(m, df, x, H-0.17, 0.22, 0.36, 0.012, pc, gold)
		hdnMark(m, rypHawk2, df.P(x, 0.016, H-0.36), df.Y, df.X, 0.16)
		m.SetMat(MatPaint)
	}
	m.SetMat(MatPaint)
	for i := 0; i < 5; i++ {
		x := 0.95 + float64(i)*0.32
		p := v3(x, 3.0, 0.55*g)
		m.LatheAxis(p.Add(v3(0, -0.01, 0)), v3(0, 1, 0), 0.03, [][2]float64{{0, 0.085}, {1, 0.08}}, 12, teal, true)
		m.Glow(hexc(0xffe0a0), circ3(p.Add(v3(0, 0.022, 0)), v3(1, 0, 0), v3(0, 0, 1), 0.06, 10)...)
	}
	dc := v3(1.25, 1.6, H+0.1)
	m.LatheAxis(dc, v3(0, 0, 1), 0.05, [][2]float64{{0, 0.8}, {1, 0.78}}, 22, gold, true)
	m.LatheAxis(dc.Add(v3(0, 0, 0.05)), v3(0, 0, 1), 0.62, [][2]float64{{0, 0.76}, {0.3, 0.73}, {0.55, 0.64}, {0.75, 0.5}, {0.9, 0.32}, {1, 0.06}}, 22, teal, true)
	m.SetMat(MatMetal)
	m.LatheAxis(dc.Add(v3(0, 0, 0.64)), v3(0, 0, 1), 0.12, [][2]float64{{0, 0.1}, {1, 0.08}}, 10, gold, true)
	m.SetMat(MatFlat)
	hdnArcBand(m, dc.Add(v3(0, 0, 0.64)), 0.101, 0.099, 0.03, 0.08, 0, 2*math.Pi, 10, hdnCapBlue, true)
	m.SetMat(MatPaint)
	fp := hdnFlagPole(m, dc.Add(v3(0, 0, 0.76)), 0.5, 0.36, v3(1, 1, 0), hdnGun, hexc(0x2f6a3a))
	hdnMark(m, rypHawk2, fp.Add(v3(0.13, 0.13, -0.11)), v3(1, -1, 0).Norm(), v3(1, 1, 0).Norm(), 0.17)
	if c.Age >= 1 {
		d2 := v3(2.35, 2.45, H+0.1)
		m.LatheAxis(d2, v3(0, 0, 1), 0.04, [][2]float64{{0, 0.36}, {1, 0.35}}, 16, gold, true)
		m.LatheAxis(d2.Add(v3(0, 0, 0.04)), v3(0, 0, 1), 0.3, [][2]float64{{0, 0.34}, {0.4, 0.3}, {0.75, 0.2}, {1, 0.04}}, 16, teal, true)
	}
	tx, ty := 2.55, 0.85
	th := 1.5 * g
	m.LatheAxis(v3(tx, ty, 0.1), v3(0, 0, 1), th, [][2]float64{{0, 0.36}, {0.08, 0.34}, {0.75, 0.29}, {1, 0.3}}, 18, cream, true)
	m.LatheAxis(v3(tx, ty, 0.1), v3(0, 0, 1), 0.12, [][2]float64{{0, 0.38}, {1, 0.37}}, 18, teal, true)
	for _, z := range []float64{0.45, 0.8} {
		if z*g > th-0.3 {
			continue
		}
		m.SetMat(MatFlat)
		hdnArcBand(m, v3(tx, ty, 0.1), 0.335-0.06*z, 0.33-0.06*z, z*g, z*g+0.07, -0.6, 2.2, 8, hexc(0xffe0a0), true)
		m.SetMat(MatPaint)
	}
	tt := v3(tx, ty, 0.1+th)
	m.LatheAxis(tt, v3(0, 0, 1), 0.06, [][2]float64{{0, 0.42}, {1, 0.42}}, 18, gold, true)
	m.LatheAxis(tt.Add(v3(0, 0, 0.06)), v3(0, 0, 1), 0.2, [][2]float64{{0, 0.38}, {1, 0.36}}, 18, teal.Scale(0.9), true)
	m.SetMat(MatFlat)
	hdnArcBand(m, tt.Add(v3(0, 0, 0.06)), 0.385, 0.365, 0.03, 0.17, 0, 2*math.Pi, 18, hexc(0x2a5a72), false)
	m.SetMat(MatPaint)
	m.LatheAxis(tt.Add(v3(0, 0, 0.26)), v3(0, 0, 1), 0.16, [][2]float64{{0, 0.38}, {0.5, 0.3}, {1, 0.06}}, 18, cream, true)
	m.SetMat(MatMetal)
	m.Tube(tt.Add(v3(0, 0, 0.4)), tt.Add(v3(0, 0, 0.75+0.08*a)), 0.012, 6, hdnGun)
	m.GlowDot(hexc(0xff4030), tt.Add(v3(0, 0, 0.77+0.08*a)), 0.03)
	cb := v3(0.85, 2.6, H+0.1)
	m.LatheAxis(cb, v3(0, 0, 1), 0.16, [][2]float64{{0, 0.24}, {1, 0.22}}, 14, teal.Scale(0.9), true)
	m.BevelBox(W.At(cb.X, cb.Y, cb.Z+0.3), 0.12, 0.12, 0.16, 0.03, teal, teal)
	j1 := cb.Add(v3(0.35, 0.3, 1.35+0.15*a))
	j2 := j1.Add(v3(1.35, 0.75, -0.5))
	for _, seg := range [][2]V3{{cb.Add(v3(0, 0, 0.35)), j1}, {j1, j2}} {
		f := FrameAlong(seg[0], seg[1], v3(0, 0, 1))
		l := seg[1].Sub(seg[0]).Len()
		m.BevelBox(f.At(l/2, 0, 0), l/2, 0.08, 0.1, 0.02, teal, teal.Scale(1.08))
		m.Groove(f.P(0.08, 0.0811, 0), f.P(l-0.08, 0.0811, 0), f.Y, 0.025, teal.Scale(0.6))
		m.Groove(f.P(0.08, -0.0811, 0), f.P(l-0.08, -0.0811, 0), f.Y, 0.025, teal.Scale(0.6))
		m.BevelBox(f.At(l/2, 0, 0.101), l/2-0.1, 0.05, 0.004, 0.002, hexc(0xd8b040), hexc(0xd8b040))
	}
	m.SetMat(MatMetal)
	for _, p := range []V3{cb.Add(v3(0, 0, 0.35)), j1, j2} {
		m.LatheAxis(p.Add(v3(0, -0.09, 0)), v3(0, 1, 0), 0.18, [][2]float64{{0, 0.07}, {1, 0.07}}, 10, hdnCapSteel, true)
	}
	m.Tube(cb.Add(v3(0.12, 0.05, 0.4)), lerp3(cb.Add(v3(0, 0, 0.35)), j1, 0.6).Add(v3(0, 0, -0.07)), 0.025, 6, hdnCapSteel)
	m.Tube(j2, j2.Add(v3(0, 0, -0.4)), 0.008, 4, hdnGun)
	cl := j2.Add(v3(0, 0, -0.42))
	m.LatheAxis(cl, v3(0, 0, 1), 0.06, [][2]float64{{0, 0.07}, {1, 0.06}}, 10, hdnCapSteel, true)
	for k := 0; k < 3; k++ {
		an := float64(k) * 2 * math.Pi / 3
		dv := v3(math.Cos(an), math.Sin(an), 0)
		m.Tube(cl, cl.Add(dv.Mul(0.1)).Add(v3(0, 0, -0.08)), 0.014, 4, hdnGun)
		m.Tube(cl.Add(dv.Mul(0.1)).Add(v3(0, 0, -0.08)), cl.Add(dv.Mul(0.06)).Add(v3(0, 0, -0.17)), 0.012, 4, hdnGun)
	}
	m.SetMat(MatPaint)
	if c.Age >= 2 {
		rp := v3(2.2, 1.0, H+0.1)
		m.SetMat(MatMetal)
		m.Tube(rp, rp.Add(v3(0, 0, 0.3)), 0.025, 6, hdnGun)
		m.LatheAxis(rp.Add(v3(0, 0, 0.3)), v3(0.5, 0.4, 0.75).Norm(), 0.1, [][2]float64{{0, 0.02}, {0.5, 0.14}, {1, 0.22}}, 14, hexc(0xd8dcd8), true)
		m.SetMat(MatPaint)
	}
	if c.Age >= 3 {
		ap := hdnRoundRect(0.35, 3.1, 1.6, 3.8, 0.25, 3)
		m.ExtrudeZ(W, ap, 0.1, 0.55, 0.02, cream, cream)
		m.ExtrudeZ(W, polyInset(ap, -0.02), 0.55, 0.6, 0.01, gold, gold)
		m.ExtrudeZ(W, polyInset(ap, 0.04), 0.6, 0.63, 0.01, cream.Scale(0.95), cream.Scale(1.02))
		for i := 0; i < 3; i++ {
			m.Glow(hexc(0xffe0a0), v3(0.6+float64(i)*0.35, 3.801, 0.28), v3(0.75+float64(i)*0.35, 3.801, 0.28), v3(0.75+float64(i)*0.35, 3.801, 0.42), v3(0.6+float64(i)*0.35, 3.801, 0.42))
		}
	}
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{3.7, 0.7}, {3.7, 2.8}} {
		m.Tube(v3(q[0], q[1], 0.1), v3(q[0], q[1], 0.5), 0.02, 6, hdnGun)
		m.GlowDot(hdnLamp, v3(q[0], q[1], 0.52), 0.035)
	}
	m.SetMat(MatPaint)
}

func circ3(o, u, v V3, r float64, n int) []V3 {
	pts := make([]V3, n)
	for i := range pts {
		a := 2 * math.Pi * float64(i) / float64(n)
		pts[i] = o.Add(u.Mul(math.Cos(a) * r)).Add(v.Mul(math.Sin(a) * r))
	}
	return pts
}

func hdnCapBarracks(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.1*a
	W := WorldFrame()
	cream, teal, gold, pc := hexc(0xe6e0cc), hexc(0x2f6a78), hexc(0xc9a23a), c.PC
	conc := hexc(0xb4ae9e)
	m.SetMat(MatFerro)
	m.ExtrudeZ(W, hdnRoundRect(0.06, 0.06, s-0.06, s-0.06, 0.3, 3), 0, 0.07, 0.02, conc, conc.Scale(1.05))
	m.SetMat(MatPaint)
	H := 0.68 * g
	x0, x1, y0, y1 := 0.35, 2.15, 0.3, 2.7
	plan := hdnRoundRect(x0, y0, x1, y1, 0.18, 3)
	m.ExtrudeZ(W, polyInset(plan, -0.025), 0.07, 0.16, 0.015, teal, teal)
	m.ExtrudeZ(W, plan, 0.16, H, 0.025, cream, cream)
	m.ExtrudeZ(W, polyInset(plan, -0.02), H, H+0.04, 0.01, gold, gold)
	ridge := 0.24 * g
	m.SetMat(MatTile)
	m.Extrude(W, [][2]float64{{x0 - 0.07, H + 0.02}, {x1 + 0.07, H + 0.02}, {x1 + 0.07, H + 0.05}, {(x0 + x1) / 2, H + 0.03 + ridge}, {x0 - 0.07, H + 0.05}}, y0-0.06, y1+0.06, 0.015, teal, teal)
	m.SetMat(MatPaint)
	m.Extrude(W, [][2]float64{{(x0+x1)/2 - 0.05, H + 0.015 + ridge}, {(x0+x1)/2 + 0.05, H + 0.015 + ridge}, {(x0 + x1) / 2, H + 0.065 + ridge}}, y0-0.08, y1+0.08, 0.01, gold, gold)
	df := hdnWall(v3(x1, 0, 0.16), v3(0, 1, 0), v3(1, 0, 0))
	for _, y := range []float64{0.9, 2.1} {
		hdnArchDoor(m, df.At(y, 0, 0), 0.4, 0.12, 0.04, hexc(0x3a3e40), teal)
	}
	for _, y := range []float64{0.9, 2.1} {
		hood := W.At(x1+0.09, y, 0.16+0.12+0.2+0.06).Pitch(-0.25)
		m.BevelBox(hood, 0.1, 0.3, 0.015, 0.008, teal, teal.Scale(1.05))
		m.BevelBox(hood.At(0.095, 0, -0.01), 0.008, 0.3, 0.02, 0.004, pc, pc)
	}
	hdnMark(m, rypHawk2, df.P(1.5, 0.012, H*0.5), df.Y, df.X, 0.24)
	m.SetMat(MatPaint)
	hdnBand(m, v3(x1+0.001, 0.4, H-0.08), v3(x1+0.001, 2.6, H-0.08), v3(0, 0, 1), v3(1, 0, 0), 0.045, 0.002, pc)
	for i := 0; i < 4; i++ {
		p := v3(0.6+float64(i)*0.42, y1, H*0.55)
		m.LatheAxis(p.Add(v3(0, -0.01, 0)), v3(0, 1, 0), 0.025, [][2]float64{{0, 0.07}, {1, 0.066}}, 12, teal, true)
		m.Glow(hexc(0xffe0a0), circ3(p.Add(v3(0, 0.017, 0)), v3(1, 0, 0), v3(0, 0, 1), 0.05, 10)...)
	}
	towers := [][2]float64{{1.25, 0.75}}
	if c.Age >= 2 {
		towers = append(towers, [2]float64{1.25, 2.25})
	}
	for _, q := range towers {
		b := v3(q[0], q[1], H+0.2)
		m.LatheAxis(b, v3(0, 0, 1), 0.42*g, [][2]float64{{0, 0.17}, {1, 0.15}}, 14, cream, true)
		m.SetMat(MatFlat)
		hdnArcBand(m, b, 0.156, 0.155, 0.3*g, 0.38*g, 0, 2*math.Pi, 14, hexc(0x2a5a72), false)
		m.SetMat(MatPaint)
		m.LatheAxis(b.Add(v3(0, 0, 0.42*g)), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.19}, {1, 0.19}}, 14, gold, true)
		m.LatheAxis(b.Add(v3(0, 0, 0.46*g)), v3(0, 0, 1), 0.16, [][2]float64{{0, 0.19}, {0.5, 0.14}, {1, 0.03}}, 14, teal, true)
	}
	fp := hdnFlagPole(m, v3(2.7, 0.35, 0.07), 1.0*g, 0.36, v3(0, 1, 0), hdnGun, hexc(0x2f6a3a))
	hdnMark(m, rypHawk2, fp.Add(v3(0.006, 0.18, -0.11)), v3(1, 0, 0), v3(0, 1, 0), 0.17)
	m.SetMat(MatCloth)
	m.Face(pc, fp.Add(v3(0, 0, -0.3)), fp.Add(v3(0, 0.22, -0.36)), fp.Add(v3(0, 0, -0.42)))
	m.SetMat(MatPaint)
	if c.Age >= 3 {
		for i := 0; i < 3; i++ {
			p := v3(2.75, 1.3+float64(i)*0.45, 0.07)
			m.SetMat(MatMetal)
			m.Tube(p, p.Add(v3(0, 0, 0.32)), 0.012, 4, hdnGun)
			m.SetMat(MatFlat)
			m.LatheAxis(p.Add(v3(-0.01, 0, 0.32)), v3(1, 0, 0), 0.015, [][2]float64{{0, 0.08}, {1, 0.08}}, 12, hexc(0xe8e4d8), true)
			m.LatheAxis(p.Add(v3(0.006, 0, 0.32)), v3(1, 0, 0), 0.006, [][2]float64{{0, 0.045}, {1, 0.045}}, 12, hexc(0xc03028), true)
			m.SetMat(MatPaint)
		}
	}
}

func hdnHkYard(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.1*a
	W := WorldFrame()
	black, iron, red, pc := hdnHkBlack, hdnHkIron, hdnHkRed, c.PC
	cx, cy := s/2, s/2
	m.SetMat(MatMetal)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.98, s*0.98, 0.25), 0, 0.1, 0.02, hexc(0x34343a), hexc(0x3a3a40))
	m.SetMat(MatPaint)
	z0, z1 := 0.1, 1.05*g
	bx, by := 1.85, 1.9
	hdnTaper(m, bx, by, z0, z1, 2.9, 2.9, 2.2, 2.2, 0.35, 0.25, black, black.Scale(1.1))
	for _, face := range []int{0, 1} {
		var f Frame
		lean := (2.9 - 2.2) / 2
		hh := z1 - z0
		if face == 0 {
			f = Frame{v3(bx+1.45, by, z0), v3(0, 1, 0), v3(hh, 0, lean).Norm(), v3(-lean, 0, hh).Norm()}
		} else {
			f = Frame{v3(bx, by+1.45, z0), v3(-1, 0, 0), v3(0, hh, lean).Norm(), v3(0, -lean, hh).Norm()}
		}
		sl := math.Hypot(hh, lean)
		for _, u := range []float64{0.33, 0.66} {
			w := 1.1 - 0.35*u
			m.Groove(f.P(-w, 0.002, u*sl), f.P(w, 0.002, u*sl), f.Y, 0.02, hexc(0x0e0e10))
		}
		for _, x := range []float64{-0.45, 0.45} {
			m.Groove(f.P(x, 0.002, 0.05), f.P(x*0.85, 0.002, sl-0.05), f.Y, 0.02, hexc(0x0e0e10))
		}
		hdnRivets(m, f.P(-1.0, 0.004, sl*0.95), f.P(1.0, 0.004, sl*0.95), f.Y, 0.16, 0.022, iron)
		hdnRivets(m, f.P(-1.12, 0.004, 0.08), f.P(1.12, 0.004, 0.08), f.Y, 0.16, 0.022, iron)
		for _, x := range []float64{-0.95, 0.95} {
			m.Glow(hdnHkGlow, f.P(x-0.05, 0.006, sl*0.8), f.P(x+0.05, 0.006, sl*0.8), f.P(x+0.05, 0.006, sl*0.86), f.P(x-0.05, 0.006, sl*0.86))
		}
		if face == 0 {
			m.BevelBox(f.At(0, 0.02, 0.36), 0.6, 0.03, 0.38, 0.03, red.Scale(0.8), red)
			m.BevelBox(f.At(0, 0.05, 0.33), 0.5, 0.012, 0.32, 0.01, hexc(0x2c2c30), hexc(0x2c2c30))
			for i := 1; i < 9; i++ {
				m.Groove(f.P(-0.49, 0.063, 0.02+float64(i)*0.07), f.P(0.49, 0.063, 0.02+float64(i)*0.07), f.Y, 0.012, hexc(0x121214))
			}
			for i := 0; i < 9; i++ {
				x := -0.54 + float64(i)*0.12
				m.Extrude(Frame{f.P(x+0.06, 0.04, 0.66), f.X, f.Y, f.Z}, [][2]float64{{-0.05, 0}, {0.05, 0}, {0, -0.11}}, -0.025, 0.025, 0.005, iron.Scale(1.25), iron.Scale(1.25))
			}
			hdnHazard(m, Frame{f.P(-0.6, 0.055, -0.01), f.X, f.Y, f.Z}, 0, 1.2, 0, 0.06, 0.0, 11)
			for _, x := range []float64{-0.68, 0.68} {
				m.GlowDot(hdnHkGlow, f.P(x, 0.06, 0.7), 0.04)
			}
		} else {
			m.SetMat(MatCloth)
			m.Face(red, f.P(-0.32, 0.012, sl*0.92), f.P(0.32, 0.012, sl*0.92), f.P(0.32, 0.012, sl*0.25), f.P(0, 0.012, sl*0.12), f.P(-0.32, 0.012, sl*0.25))
			m.Face(pc, f.P(-0.32, 0.016, sl*0.92), f.P(0.32, 0.016, sl*0.92), f.P(0.32, 0.016, sl*0.86), f.P(-0.32, 0.016, sl*0.86))
			m.SetMat(MatPaint)
			hdnMark(m, rypGriffin2, f.P(0, 0.02, sl*0.55), f.Y, f.X, 0.42)
			m.SetMat(MatPaint)
		}
	}
	m.ExtrudeZ(W.At(bx, by, 0), secOctC(2.26, 2.26, 0.26), z1-0.06, z1+0.02, 0.01, red, red.Scale(0.9))
	m.ExtrudeZ(W.At(bx, by, 0), secOctC(2.12, 2.12, 0.24), z1+0.02, z1+0.04, 0.01, black, black.Scale(1.1))
	tz1 := z1 + 0.55*g
	hdnTaper(m, bx-0.3, by-0.3, z1, tz1, 1.4, 1.4, 1.1, 1.1, 0.2, 0.15, black.Scale(1.05), black.Scale(1.15))
	for _, d := range []float64{-1, 1} {
		m.Glow(hdnHkGlow, v3(bx-0.3+0.62, by-0.3+d*0.3-0.05, z1+0.3*g), v3(bx-0.3+0.62, by-0.3+d*0.3+0.05, z1+0.3*g), v3(bx-0.3+0.6, by-0.3+d*0.3+0.05, z1+0.42*g), v3(bx-0.3+0.6, by-0.3+d*0.3-0.05, z1+0.42*g))
	}
	hdnRivets(m, v3(bx-0.3+0.56, by-0.3-0.4, tz1-0.05), v3(bx-0.3+0.56, by-0.3+0.4, tz1-0.05), v3(1, 0, 0.2), 0.14, 0.02, iron)
	for i, q := range [][2]float64{{-0.42, 0.2}, {0.0, 0.3}, {0.4, 0.15}} {
		x, y := bx-0.3+q[0], by-0.3+q[1]
		h := (0.55 + 0.12*float64(i%2)) * g
		m.SetMat(MatMetal)
		m.BevelBox(W.At(x, y, tz1+h/2), 0.13, 0.13, h/2, 0.03, iron.Scale(0.75), iron)
		m.BevelBox(W.At(x, y, tz1+h-0.05), 0.15, 0.15, 0.05, 0.02, black, black)
		m.SetMat(MatFlat)
		m.Face(hexc(0x0a0a0a), v3(x-0.1, y-0.1, tz1+h+0.001), v3(x+0.1, y-0.1, tz1+h+0.001), v3(x+0.1, y+0.1, tz1+h+0.001), v3(x-0.1, y+0.1, tz1+h+0.001))
		m.GlowDot(hexc(0xff6020), v3(x, y, tz1+h+0.02), 0.07)
		m.SetMat(MatPaint)
	}
	cb := v3(0.75, 3.0, z1)
	m.SetMat(MatMetal)
	m.LatheAxis(cb.Add(v3(0, 0, -0.3)), v3(0, 0, 1), 0.5, [][2]float64{{0, 0.24}, {1, 0.2}}, 8, iron, true)
	j1 := cb.Add(v3(0.75, 0.25, 1.1+0.12*a))
	j2 := j1.Add(v3(1.1, 0.3, -0.45))
	for _, seg := range [][2]V3{{cb.Add(v3(0, 0, 0.2)), j1}, {j1, j2}} {
		f := FrameAlong(seg[0], seg[1], v3(0, 0, 1))
		l := seg[1].Sub(seg[0]).Len()
		m.SetMat(MatPaint)
		m.BevelBox(f.At(l/2, 0, 0), l/2, 0.08, 0.09, 0.015, black, black.Scale(1.1))
		hdnHazard(m, Frame{f.P(0.1, 0.081, -0.05), f.X, f.Y, f.Z}, 0, l-0.2, 0, 0.1, 0.0, int(l/0.12)+1)
		hdnRivets(m, f.P(0.06, 0, 0.092), f.P(l-0.06, 0, 0.092), f.Z, 0.14, 0.016, iron)
	}
	m.SetMat(MatMetal)
	for _, p := range []V3{cb.Add(v3(0, 0, 0.2)), j1, j2} {
		m.LatheAxis(p.Add(v3(0, -0.11, 0)), v3(0, 1, 0), 0.22, [][2]float64{{0, 0.09}, {1, 0.09}}, 8, iron, true)
	}
	m.Tube(cb.Add(v3(0.15, 0.0, 0.3)), lerp3(cb.Add(v3(0, 0, 0.2)), j1, 0.55).Add(v3(0, 0, -0.09)), 0.035, 6, iron.Scale(1.2))
	m.Tube(j2, j2.Add(v3(0, 0, -0.5)), 0.01, 4, hdnGun)
	hk := j2.Add(v3(0, 0, -0.5))
	m.BevelBox(W.At(hk.X, hk.Y, hk.Z-0.04), 0.06, 0.04, 0.04, 0.01, iron, iron)
	m.TubePath(Spline([]V3{hk.Add(v3(0, 0, -0.08)), hk.Add(v3(0, 0, -0.2)), hk.Add(v3(0.08, 0, -0.26)), hk.Add(v3(0.14, 0, -0.2)), hk.Add(v3(0.13, 0, -0.14))}, 3), 0.025, 0.012, 6, iron.Scale(1.2))
	m.SetMat(MatPaint)
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		p := v3(bx+q[0]*1.2, by+q[1]*1.2, 0.35)
		hdnSpikeF(m, p, v3(q[0], q[1], 0.55), 0.9+0.1*a, 0.13, iron.Scale(1.15))
	}
	if c.Age >= 1 {
		for _, y := range []float64{0.35, 0.75} {
			m.SetMat(MatMetal)
			m.LatheAxis(v3(3.65, y, 0.1), v3(0, 0, 1), 0.6, [][2]float64{{0, 0.17}, {0.1, 0.18}, {0.9, 0.18}, {1, 0.12}}, 12, iron.Scale(0.85), true)
			m.SetMat(MatPaint)
			hdnBand(m, v3(3.65+0.18, y-0.06, 0.4), v3(3.65+0.18, y+0.06, 0.4), v3(0, 0, 1), v3(1, 0, 0), 0.06, 0.004, red)
		}
	}
	if c.Age >= 2 {
		mb := v3(bx-0.75, by-0.75, tz1)
		m.SetMat(MatMetal)
		for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.Tube(mb.Add(v3(q[0]*0.08, q[1]*0.08, 0)), mb.Add(v3(q[0]*0.02, q[1]*0.02, 0.9)), 0.012, 4, hdnGun)
		}
		m.Tube(mb.Add(v3(0, 0, 0.9)), mb.Add(v3(0, 0, 1.2)), 0.01, 4, hdnGun)
		m.GlowDot(hdnHkGlow, mb.Add(v3(0, 0, 1.22)), 0.04)
		m.SetMat(MatPaint)
	}
}

func hdnHkBarracks(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.1*a
	W := WorldFrame()
	black, iron, red, pc := hdnHkBlack, hdnHkIron, hdnHkRed, c.PC
	conc := hexc(0x323236)
	m.SetMat(MatMetal)
	m.ExtrudeZ(W, [][2]float64{{0.05, 0.05}, {s - 0.05, 0.05}, {s - 0.05, s - 0.05}, {0.05, s - 0.05}}, 0, 0.07, 0.015, hexc(0x34343a), hexc(0x3a3a40))
	bx, by := 1.3, 1.2
	H := 0.62 * g
	m.SetMat(MatFerro)
	hdnTaper(m, bx, by, 0.07, H, 2.2, 2.0, 1.8, 1.6, 0.2, 0.15, conc, conc.Scale(1.1))
	m.SetMat(MatPaint)
	zs := 0.07 + (H-0.07)*0.62
	for _, face := range []int{0, 1} {
		var f Frame
		hh := H - 0.07
		lean := 0.2
		if face == 0 {
			f = Frame{v3(bx+1.1, by, 0.07), v3(0, 1, 0), v3(hh, 0, lean).Norm(), v3(-lean, 0, hh).Norm()}
		} else {
			f = Frame{v3(bx, by+1.0, 0.07), v3(-1, 0, 0), v3(0, hh, lean).Norm(), v3(0, -lean, hh).Norm()}
		}
		sl := math.Hypot(hh, 0.2)
		u := (zs - 0.07) / hh * sl
		segs := [][2]float64{{-0.72, -0.25}, {0.25, 0.72}}
		if face == 1 {
			segs = [][2]float64{{-0.6, 0.6}}
		}
		for _, seg := range segs {
			m.Glow(hdnHkGlow, f.P(seg[0], 0.004, u), f.P(seg[1], 0.004, u), f.P(seg[1], 0.004, u+0.035), f.P(seg[0], 0.004, u+0.035))
			m.BevelBox(f.At((seg[0]+seg[1])/2, 0.03, u+0.065), (seg[1]-seg[0])/2+0.03, 0.035, 0.012, 0.008, iron, iron)
		}
		hdnRivets(m, f.P(-0.85, 0.004, sl*0.93), f.P(0.85, 0.004, sl*0.93), f.Y, 0.14, 0.018, iron)
		if face == 0 {
			m.BevelBox(f.At(0, 0.03, 0.2), 0.2, 0.03, 0.2, 0.02, iron, iron)
			m.BevelBox(f.At(0, 0.06, 0.19), 0.16, 0.012, 0.17, 0.008, hexc(0x26262a), hexc(0x26262a))
			m.Groove(f.P(0, 0.073, 0.03), f.P(0, 0.073, 0.35), f.Y, 0.012, hexc(0x0e0e10))
			hdnRivets(m, f.P(-0.13, 0.073, 0.32), f.P(0.13, 0.073, 0.32), f.Y, 0.065, 0.012, iron.Scale(1.2))
			hdnHazard(m, Frame{f.P(-0.22, 0.062, -0.005), f.X, f.Y, f.Z}, 0, 0.44, 0, 0.04, 0, 6)
			hdnMark(m, rypGriffin2, f.P(0, 0.012, sl*0.84), f.Y, f.X, 0.2)
			m.SetMat(MatPaint)
		}
	}
	m.SetMat(MatGrate)
	m.Face(hexc(0x1c1c1e), v3(bx+0.2, by-0.5, H+0.002), v3(bx+0.7, by-0.5, H+0.002), v3(bx+0.7, by-0.1, H+0.002), v3(bx+0.2, by-0.1, H+0.002))
	m.SetMat(MatPaint)
	m.LatheAxis(v3(bx+0.45, by+0.35, H), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.15}, {1, 0.13}}, 12, iron, true)
	tb := v3(bx-0.5, by-0.4, H)
	th := 0.6 * g
	hdnTaper(m, tb.X, tb.Y, H, H+th, 0.42, 0.42, 0.32, 0.32, 0.06, 0.05, black, black.Scale(1.1))
	m.ExtrudeZ(W.At(tb.X, tb.Y, 0), secOctC(0.48, 0.48, 0.08), H+th, H+th+0.05, 0.01, iron, iron)
	m.Glow(hdnHkGlow.Scale(0.9), v3(tb.X+0.161, tb.Y-0.08, H+th-0.16), v3(tb.X+0.161, tb.Y+0.08, H+th-0.16), v3(tb.X+0.161, tb.Y+0.08, H+th-0.1), v3(tb.X+0.161, tb.Y-0.08, H+th-0.1))
	sp := v3(tb.X+0.1, tb.Y+0.1, H+th+0.12)
	m.SetMat(MatMetal)
	m.Tube(v3(tb.X, tb.Y, H+th+0.05), sp, 0.02, 6, hdnGun)
	ld := v3(1, 0.6, -0.35).Norm()
	m.LatheAxis(sp, ld, 0.12, [][2]float64{{0, 0.05}, {1, 0.07}}, 10, iron, true)
	m.GlowDot(hexc(0xff5030), sp.Add(ld.Mul(0.125)), 0.06)
	m.SetMat(MatPaint)
	hdnFlagPole(m, v3(tb.X-0.1, tb.Y-0.1, H+th+0.05), 0.45, 0.25, v3(0, 1, 0), hdnGun, pc)
	chim := []float64{0.0}
	if c.Age >= 2 {
		chim = append(chim, 0.35)
	}
	for _, dx := range chim {
		p := v3(bx-0.1+dx, by+0.55, H)
		m.SetMat(MatMetal)
		m.LatheAxis(p, v3(0, 0, 1), 0.5, [][2]float64{{0, 0.09}, {1, 0.08}}, 10, iron.Scale(0.8), true)
		m.GlowDot(hexc(0xff6020), p.Add(v3(0, 0, 0.51)), 0.05)
		m.SetMat(MatPaint)
	}
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		p := v3(bx+q[0]*1.0, by+q[1]*0.9, 0.25)
		hdnSpikeF(m, p, v3(q[0], q[1], 0.6), 0.55, 0.08, iron.Scale(1.15))
	}
	if c.Age >= 2 {
		y0, y1, x0, x1 := 2.35, 2.9, 0.3, 2.6
		m.SetMat(MatMetal)
		for i := 0; i <= 12; i++ {
			x := x0 + (x1-x0)*float64(i)/12
			m.Tube(v3(x, y1, 0.07), v3(x, y1, 0.55), 0.012, 4, iron)
		}
		for i := 0; i <= 3; i++ {
			y := y0 + (y1-y0)*float64(i)/3
			m.Tube(v3(x1, y, 0.07), v3(x1, y, 0.55), 0.012, 4, iron)
			m.Tube(v3(x0, y, 0.07), v3(x0, y, 0.55), 0.012, 4, iron)
		}
		for _, z := range []float64{0.3, 0.55} {
			m.Tube(v3(x0, y1, z), v3(x1, y1, z), 0.016, 4, iron)
			m.Tube(v3(x1, y0, z), v3(x1, y1, z), 0.016, 4, iron)
			m.Tube(v3(x0, y0, z), v3(x0, y1, z), 0.016, 4, iron)
		}
		m.SetMat(MatPaint)
		m.BevelBox(W.At(1.45, 2.62, 0.18), 0.05, 0.05, 0.11, 0.01, red, red)
	} else {
		for i, q := range [][2]float64{{0.7, 2.6}, {1.0, 2.62}, {0.85, 2.6}} {
			z := 0.07 + ternF(i == 2, 0.16, 0)
			m.BevelBox(W.At(q[0], q[1], z+0.08), 0.13, 0.12, 0.08, 0.015, hexc(0x3a3a2e), hexc(0x4a4a3a))
		}
	}
}

func hdnCorBase(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.1*a
	W := WorldFrame()
	white, white2, gold, red, pc := hexc(0xece4d0), hexc(0xf6f0e2), hdnCorGold, hdnCorRed, c.PC
	win := hexc(0xffd890)
	m.SetMat(MatMarble)
	m.ExtrudeZ(W, [][2]float64{{0.05, 0.05}, {s - 0.05, 0.05}, {s - 0.05, s - 0.05}, {0.05, s - 0.05}}, 0, 0.08, 0.02, white.Scale(0.92), white)
	m.ExtrudeZ(W, [][2]float64{{0.2, 0.2}, {3.2, 0.2}, {3.2, s - 0.2}, {0.2, s - 0.2}}, 0.08, 0.14, 0.015, white.Scale(0.95), white2)
	H := 0.78 * g
	m.ExtrudeZ(W, [][2]float64{{0.75, 0.95}, {2.9, 0.95}, {2.9, 3.05}, {0.75, 3.05}}, 0.14, H, 0.02, white, white2)
	m.SetMat(MatPaint)
	m.ExtrudeZ(W, [][2]float64{{0.72, 0.92}, {2.93, 0.92}, {2.93, 3.08}, {0.72, 3.08}}, H-0.16, H-0.1, 0.008, red, red)
	m.ExtrudeZ(W, [][2]float64{{0.7, 0.9}, {2.95, 0.9}, {2.95, 3.1}, {0.7, 3.1}}, H, H+0.06, 0.012, gold, gold)
	m.SetMat(MatMarble)
	m.ExtrudeZ(W, [][2]float64{{0.78, 0.98}, {2.87, 0.98}, {2.87, 3.02}, {0.78, 3.02}}, H+0.06, H+0.08, 0.006, white2, white.Scale(0.97))
	m.SetMat(MatPaint)
	for _, wy := range [][2]float64{{0.28, 0.95}, {3.05, 3.72}} {
		m.SetMat(MatMarble)
		m.ExtrudeZ(W, [][2]float64{{1.0, wy[0]}, {2.6, wy[0]}, {2.6, wy[1]}, {1.0, wy[1]}}, 0.14, 0.52*g, 0.02, white, white2)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W, [][2]float64{{0.98, wy[0] - 0.02}, {2.62, wy[0] - 0.02}, {2.62, wy[1] + 0.02}, {0.98, wy[1] + 0.02}}, 0.52*g, 0.56*g, 0.01, gold, gold)
		m.SetMat(MatMarble)
		m.ExtrudeZ(W, [][2]float64{{1.04, wy[0] + 0.04}, {2.56, wy[0] + 0.04}, {2.56, wy[1] - 0.04}, {1.04, wy[1] - 0.04}}, 0.56*g, 0.575*g, 0.005, white2, white.Scale(0.97))
		m.SetMat(MatPaint)
		dc := v3(1.8, (wy[0]+wy[1])/2, 0.56*g)
		m.LatheAxis(dc, v3(0, 0, 1), 0.1, [][2]float64{{0, 0.24}, {1, 0.23}}, 16, white2, true)
		m.LatheAxis(dc.Add(v3(0, 0, 0.1)), v3(0, 0, 1), 0.26, [][2]float64{{0, 0.24}, {0.35, 0.22}, {0.7, 0.15}, {1, 0.02}}, 16, gold, true)
		m.Tube(dc.Add(v3(0, 0, 0.35)), dc.Add(v3(0, 0, 0.48)), 0.012, 6, gold)
		for i := 0; i < 3; i++ {
			y := wy[0] + 0.15 + float64(i)*0.19
			m.Glow(win, v3(2.601, y, 0.25), v3(2.601, y+0.08, 0.25), v3(2.601, y+0.08, 0.42*g), v3(2.601, y+0.04, 0.45*g), v3(2.601, y, 0.42*g))
		}
	}
	tx0, tx1, ty0, ty1 := 1.45, 2.35, 1.55, 2.45
	TH := H + 1.25*g
	m.SetMat(MatMarble)
	m.ExtrudeZ(W, [][2]float64{{tx0, ty0}, {tx1, ty0}, {tx1, ty1}, {tx0, ty1}}, H, TH, 0.015, white, white2)
	m.SetMat(MatPaint)
	for _, q := range [][2]float64{{tx0, ty0}, {tx1, ty0}, {tx1, ty1}, {tx0, ty1}} {
		m.BevelBox(W.At(q[0], q[1], (H+TH)/2), 0.035, 0.035, (TH-H)/2, 0.01, gold, gold)
	}
	m.ExtrudeZ(W, [][2]float64{{tx0 - 0.06, ty0 - 0.06}, {tx1 + 0.06, ty0 - 0.06}, {tx1 + 0.06, ty1 + 0.06}, {tx0 - 0.06, ty1 + 0.06}}, TH, TH+0.08, 0.015, gold, gold.Scale(0.9))
	for _, face := range []int{0, 1} {
		for i := 0; i < 3; i++ {
			u := 0.2 + float64(i)*0.25
			z0, z1 := H+0.35*g, TH-0.35
			if face == 0 {
				y := ty0 + u*(ty1-ty0)
				m.Glow(win, v3(tx1+0.001, y-0.045, z0), v3(tx1+0.001, y+0.045, z0), v3(tx1+0.001, y+0.045, z1), v3(tx1+0.001, y, z1+0.06), v3(tx1+0.001, y-0.045, z1))
			} else {
				x := tx1 - u*(tx1-tx0)
				m.Glow(win, v3(x+0.045, ty1+0.001, z0), v3(x-0.045, ty1+0.001, z0), v3(x-0.045, ty1+0.001, z1), v3(x, ty1+0.001, z1+0.06), v3(x+0.045, ty1+0.001, z1))
			}
		}
	}
	bf0 := hdnWall(v3(tx1, (ty0+ty1)/2, 0), v3(0, 1, 0), v3(1, 0, 0))
	bf1 := hdnWall(v3((tx0+tx1)/2, ty1, 0), v3(-1, 0, 0), v3(0, 1, 0))
	for _, bf := range []Frame{bf0, bf1} {
		for _, x := range []float64{-0.34, 0.34} {
			hdnBanner(m, bf, x, TH-0.08, 0.16, 0.65*g, 0.01, red, pc)
		}
	}
	dc := v3((tx0+tx1)/2, (ty0+ty1)/2, TH+0.08)
	m.SetMat(MatMarble)
	m.LatheAxis(dc, v3(0, 0, 1), 0.18, [][2]float64{{0, 0.4}, {1, 0.38}}, 18, white2, true)
	m.SetMat(MatPaint)
	for i := 0; i < 8; i++ {
		an := float64(i) * math.Pi / 4
		m.Glow(win, circ3(dc.Add(v3(math.Cos(an)*0.385, math.Sin(an)*0.385, 0.09)), v3(-math.Sin(an), math.Cos(an), 0), v3(0, 0, 1), 0.04, 6)...)
	}
	m.LatheAxis(dc.Add(v3(0, 0, 0.18)), v3(0, 0, 1), 0.48, [][2]float64{{0, 0.42}, {0.3, 0.4}, {0.6, 0.32}, {0.85, 0.18}, {1, 0.03}}, 20, gold, true)
	m.SetMat(MatMetal)
	m.LatheAxis(dc.Add(v3(0, 0, 0.64)), v3(0, 0, 1), 0.22, [][2]float64{{0, 0.05}, {0.4, 0.06}, {0.6, 0.03}, {1, 0.0}}, 8, gold, true)
	m.SetMat(MatPaint)
	hdnFlagPole(m, dc.Add(v3(0.25, -0.25, 0.3)), 0.55+0.1*a, 0.4, v3(1, -0.4, 0), gold, red)
	px := 3.05
	m.SetMat(MatMarble)
	for i := 0; i < 8; i++ {
		y := 1.02 + float64(i)*0.28
		m.LatheAxis(v3(px, y, 0.14), v3(0, 0, 1), H-0.14, [][2]float64{{0, 0.075}, {0.06, 0.06}, {0.9, 0.05}, {1, 0.07}}, 10, white2, true)
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(px-0.05, 2.0, H+0.03), 0.18, 1.08, 0.04, 0.01, gold, gold)
	m.SetMat(MatMarble)
	m.Extrude(Frame{v3(px-0.05, 2.0, H+0.07), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-1.1, 0}, {1.1, 0}, {0, 0.42}}, -0.16, 0.16, 0.012, white, white2)
	m.SetMat(MatPaint)
	hdnMark(m, rypLion2, v3(px+0.12, 2.0, H+0.2), v3(1, 0, 0), v3(0, 1, 0), 0.24)
	m.SetMat(MatPaint)
	m.SetMat(MatMarble)
	for i := 0; i < 4; i++ {
		x0 := 3.2 + float64(i)*0.16
		z := 0.14 - float64(i)*0.035
		m.ExtrudeZ(W, [][2]float64{{x0, 1.05}, {x0 + 0.16, 1.05}, {x0 + 0.16, 2.95}, {x0, 2.95}}, 0.0, z, 0.008, white, white2)
	}
	m.SetMat(MatCloth)
	for i := 0; i < 4; i++ {
		x0 := 3.2 + float64(i)*0.16
		z := 0.14 - float64(i)*0.035
		m.Face(red, v3(x0, 1.8, z+0.002), v3(x0+0.16, 1.8, z+0.002), v3(x0+0.16, 2.2, z+0.002), v3(x0, 2.2, z+0.002))
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(2.905, 2.0, 0.38), 0.01, 0.22, 0.24, 0.005, hexc(0x5a4020), hexc(0x5a4020))
	m.BevelBox(W.At(2.915, 2.0, 0.64), 0.015, 0.26, 0.025, 0.005, gold, gold)
	for _, seg := range [][4]float64{{0.1, 0.1, 0.1, 3.9}, {0.1, 0.1, 3.9, 0.1}} {
		f := FrameAlong(v3(seg[0], seg[1], 0.08), v3(seg[2], seg[3], 0.08), v3(0, 0, 1))
		l := math.Hypot(seg[2]-seg[0], seg[3]-seg[1])
		m.SetMat(MatMarble)
		m.BevelBox(f.At(l/2, 0, 0.1), l/2, 0.04, 0.1, 0.01, white, white2)
		m.SetMat(MatPaint)
		m.BevelBox(f.At(l/2, 0, 0.21), l/2+0.01, 0.05, 0.012, 0.005, gold, gold)
	}
	if c.Age >= 3 {
		for _, y := range []float64{0.5, 3.5} {
			m.ExtrudeZ(W.At(3.6, y, 0), secOctC(0.22, 0.22, 0.04), 0.08, 0.2, 0.01, white, white2)
			m.LatheAxis(v3(3.6, y, 0.2), v3(0, 0, 1), 0.85, [][2]float64{{0, 0.07}, {0.9, 0.045}, {1, 0}}, 4, gold, true)
		}
	}
}

func hdnCorSardBarracks(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.1*a
	W := WorldFrame()
	stone, dk, gold, red, pc := hexc(0x48453f), hexc(0x2a2826), hdnCorGold, hdnCorRed, c.PC
	slit := hdnCorEye
	cx, cy := s/2, s/2
	m.SetMat(MatRock)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.98, s*0.98, 0.45), 0, 0.12, 0.05, hexc(0x4a4440), hexc(0x555048))
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.86, s*0.86, 0.35), 0.12, 0.2, 0.03, hexc(0x44403c), hexc(0x4e4a44))
	H := 1.05 * g
	m.SetMat(MatCut)
	hdnTaper(m, cx-0.05, cy-0.05, 0.2, H, 2.2, 2.2, 1.8, 1.8, 0.3, 0.25, stone, stone.Scale(1.1))
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(cx-0.05, cy-0.05, 0), secOctC(1.86, 1.86, 0.26), H-0.1, H-0.05, 0.008, gold, gold)
	m.SetMat(MatCut)
	m.ExtrudeZ(W.At(cx-0.05, cy-0.05, 0), secOctC(1.84, 1.84, 0.26), H-0.05, H, 0.008, stone, stone.Scale(1.1))
	sec := secOctC(1.8, 1.8, 0.25)
	for i := range sec {
		j := (i + 1) % len(sec)
		for k := 0; k < 3; k++ {
			t := (float64(k) + 0.5) / 3
			q := [2]float64{sec[i][0] + (sec[j][0]-sec[i][0])*t, sec[i][1] + (sec[j][1]-sec[i][1])*t}
			ang := math.Atan2(sec[j][1]-sec[i][1], sec[j][0]-sec[i][0])
			m.SetMat(MatCut)
			m.BevelBox(W.At(cx-0.05+q[1], cy-0.05+q[0], H+0.07).Yaw(math.Pi/2-ang), 0.07, 0.04, 0.07, 0.01, stone, stone.Scale(1.08))
		}
	}
	m.SetMat(MatPaint)
	for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}} {
		p := v3(cx-0.05+q[0]*0.8, cy-0.05+q[1]*0.8, 0.2)
		d := v3(q[0], q[1], 0).Norm()
		f := Frame{p, d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}
		m.SetMat(MatCut)
		m.Extrude(f, [][2]float64{{0, 0}, {0.5, 0}, {0.18, 0.75 * g}, {0, 0.9 * g}}, -0.12, 0.12, 0.02, dk, stone)
		m.SetMat(MatPaint)
	}
	hh := H - 0.2
	df := hdnSlope(v3(cx-0.05+1.1, cy-0.05, 0.2), v3(0, 1, 0), v3(1, 0, 0), hh, 0.2)
	door := [][2]float64{{-0.14, 0}, {0.14, 0}, {0.14, 0.5 * g}, {0, 0.66 * g}, {-0.14, 0.5 * g}}
	m.Extrude(df, door, 0.0, 0.03, 0.004, hexc(0x0c0c0c), hexc(0x0c0c0c))
	frame := [][2]float64{{-0.19, -0.01}, {0.19, -0.01}, {0.19, 0.53 * g}, {0, 0.72 * g}, {-0.19, 0.53 * g}}
	m.Extrude(df, frame, -0.02, 0.012, 0.004, gold, gold)
	m.Glow(slit, df.P(-0.12, 0.032, 0.0), df.P(0.12, 0.032, 0.0), df.P(0.12, 0.032, 0.03), df.P(-0.12, 0.032, 0.03))
	hdnMark(m, rypLion2, df.P(0, 0.03, 0.83*g), df.Y, df.X, 0.22)
	m.SetMat(MatPaint)
	for _, face := range []int{0, 1} {
		var f Frame
		if face == 0 {
			f = df
		} else {
			f = hdnSlope(v3(cx-0.05, cy-0.05+1.1, 0.2), v3(-1, 0, 0), v3(0, 1, 0), hh, 0.2)
		}
		for _, x := range []float64{-0.6, -0.4, 0.4, 0.6} {
			if face == 1 && math.Abs(x) < 0.5 {
				x *= 0.25
			}
			m.Glow(slit, f.P(x-0.018, 0.004, 0.35*g), f.P(x+0.018, 0.004, 0.35*g), f.P(x+0.018, 0.004, 0.62*g), f.P(x-0.018, 0.004, 0.62*g))
		}
		if face == 0 {
			for _, x := range []float64{-0.42, 0.42} {
				hdnBanner(m, f, x, 0.9*g, 0.17, 0.5*g, 0.02, red, pc)
			}
		} else {
			hdnBanner(m, f, 0, 0.9*g, 0.2, 0.48*g, 0.02, red, pc)
			hdnMark(m, rypLion2, f.P(0, 0.03, 0.62*g), f.Y, f.X, 0.13)
			m.SetMat(MatPaint)
		}
	}
	for _, q := range [][3]float64{{0.62, -0.55, 0.7}, {0.62, 0.55, 0.7}, {-0.45, -0.45, 1.05}} {
		p := v3(cx-0.05+q[0], cy-0.05+q[1], H)
		h := q[2] * g
		m.SetMat(MatCut)
		hdnTaper(m, p.X, p.Y, H, H+h*0.55, 0.36, 0.36, 0.3, 0.3, 0.06, 0.05, stone.Scale(0.95), stone)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(p.X, p.Y, 0), secOctC(0.34, 0.34, 0.06), H+h*0.55, H+h*0.55+0.05, 0.01, gold, gold)
		m.LatheAxis(v3(p.X, p.Y, H+h*0.55+0.05), v3(0, 0, 1), h*0.6, [][2]float64{{0, 0.21}, {0.2, 0.17}, {1, 0}}, 4, dk, true)
		m.Glow(slit, v3(p.X+0.151, p.Y-0.025, H+h*0.25), v3(p.X+0.151, p.Y+0.025, H+h*0.25), v3(p.X+0.151, p.Y+0.025, H+h*0.45), v3(p.X+0.151, p.Y-0.025, H+h*0.45))
	}
	hdnFlagPole(m, v3(cx-0.5, cy-0.5, H+1.05*g*0.55+0.05+1.05*g*0.6-0.05), 0.4, 0.3, v3(1, 1, 0), gold, red)
	if c.Age >= 2 {
		for _, y := range []float64{cy - 0.55, cy + 0.45} {
			p := v3(cx+1.25, y, 0.2)
			m.SetMat(MatCut)
			m.LatheAxis(p, v3(0, 0, 1), 0.22, [][2]float64{{0, 0.07}, {0.7, 0.05}, {1, 0.09}}, 8, dk, true)
			m.SetMat(MatPaint)
			m.GlowDot(hexc(0xff8030), p.Add(v3(0, 0, 0.26)), 0.06)
		}
	}
}

func hdnCorPalace(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.1*a
	W := WorldFrame()
	white, white2, gold, red, pc := hexc(0xece4d0), hexc(0xf6f0e2), hdnCorGold, hdnCorRed, c.PC
	cx, cy := s/2, s/2
	sq := func(in float64) [][2]float64 {
		return [][2]float64{{in, in}, {s - in, in}, {s - in, s - in}, {in, s - in}}
	}
	zs := []float64{0.0, 0.42 * g, 0.78 * g, 1.08 * g}
	ins := []float64{0.3, 0.6, 0.95}
	notch := func(in float64) [][2]float64 {
		return [][2]float64{{in, in}, {s - in, in}, {s - in, cy - 0.47 - in*0.0}, {s - ins[1], cy - 0.47}, {s - ins[1], cy + 0.47}, {s - in, cy + 0.47}, {s - in, s - in}, {in, s - in}}
	}
	for i := 0; i < 3; i++ {
		pl := func(d float64) [][2]float64 {
			if i == 0 {
				return polyInset(notch(ins[0]), d)
			}
			return sq(ins[i] + d)
		}
		m.SetMat(MatMarble)
		m.ExtrudeZ(W, pl(0), zs[i], zs[i+1]-0.05, 0.02, white, white2)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W, pl(-0.02), zs[i+1]-0.05, zs[i+1], 0.008, gold, gold.Scale(0.9))
		if i == 0 {
			m.ExtrudeZ(W, pl(-0.01), zs[1]-0.15, zs[1]-0.09, 0.006, red, red)
		}
		m.SetMat(MatMarble)
		m.ExtrudeZ(W, pl(0.05), zs[i+1], zs[i+1]+0.012, 0.004, white2, white.Scale(0.97))
	}
	pz := zs[3] + 0.012
	m.SetMat(MatPaint)
	ph := 1.05 * g
	hdnTaper(m, cx, cy, pz, pz+ph, 1.9, 1.9, 0.36, 0.36, 0.01, 0.01, gold.Scale(0.92), gold)
	for _, face := range []int{0, 1} {
		run := (1.9 - 0.36) / 2
		hz := ph
		var o, du, up V3
		if face == 0 {
			o, du, up = v3(cx+0.95, cy, pz), v3(0, 1, 0), v3(-run, 0, hz)
		} else {
			o, du, up = v3(cx, cy+0.95, pz), v3(-1, 0, 0), v3(0, -run, hz)
		}
		n := du.Cross(up).Norm()
		if n.X+n.Y < 0 {
			n = n.Mul(-1)
		}
		e := n.Mul(0.012)
		m.Face(red, o.Add(du.Mul(-0.22)).Add(up.Mul(0.06)).Add(e), o.Add(du.Mul(0.22)).Add(up.Mul(0.06)).Add(e), o.Add(du.Mul(0.08)).Add(up.Mul(0.8)).Add(e), o.Add(du.Mul(-0.08)).Add(up.Mul(0.8)).Add(e))
		hdnMark(m, rypLion2, o.Add(up.Mul(0.4)).Add(n.Mul(0.016)), n, du, 0.2)
		m.SetMat(MatPaint)
	}
	m.LatheAxis(v3(cx, cy, pz+ph), v3(0, 0, 1), 0.1, [][2]float64{{0, 0.15}, {1, 0.12}}, 4, gold.Scale(0.85), true)
	m.LatheAxis(v3(cx, cy, pz+ph+0.1), v3(0, 0, 1), 0.85+0.1*a, [][2]float64{{0, 0.08}, {0.88, 0.055}, {1, 0}}, 4, gold.Scale(1.1), true)
	m.GlowDot(hexc(0xffd070), v3(cx, cy, pz+ph+1.0+0.1*a), 0.06)
	nst := 6
	run := (s - 0.02 - (s - ins[1])) / float64(nst)
	for i := 0; i < nst; i++ {
		x0 := s - 0.02 - float64(i+1)*run
		z := zs[2] * float64(i+1) / float64(nst)
		m.SetMat(MatMarble)
		m.ExtrudeZ(W, [][2]float64{{x0, cy - 0.45}, {x0 + run, cy - 0.45}, {x0 + run, cy + 0.45}, {x0, cy + 0.45}}, 0, z, 0.008, white, white2)
		m.SetMat(MatCloth)
		m.Face(red, v3(x0, cy-0.17, z+0.002), v3(x0+run, cy-0.17, z+0.002), v3(x0+run, cy+0.17, z+0.002), v3(x0, cy+0.17, z+0.002))
	}
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		y := cy + d*0.6
		m.SetMat(MatMarble)
		m.ExtrudeZ(W, [][2]float64{{s - 0.3, y - 0.1}, {s - 0.04, y - 0.1}, {s - 0.04, y + 0.1}, {s - 0.3, y + 0.1}}, 0, 0.2, 0.01, white, white2)
		m.SetMat(MatMetal)
		m.Ellipsoid(v3(s-0.29, y, 0.28), v3(s-0.07, y, 0.28), 0.065, 10, gold)
		m.Sphere(s-0.09, y, 0.35, 0.058, 10, gold)
		m.LatheAxis(v3(s-0.13, y, 0.34), v3(1, 0, 0), 0.07, [][2]float64{{0, 0.066}, {1, 0.045}}, 10, gold.Scale(0.9), true)
		for _, e := range []float64{-0.035, 0.035} {
			m.Tube(v3(s-0.12, y+e, 0.22), v3(s-0.04, y+e, 0.22), 0.02, 6, gold)
		}
	}
	m.SetMat(MatPaint)
	m.SetMat(MatMarble)
	col := [][2]float64{{0, 0.055}, {0.06, 0.045}, {0.92, 0.038}, {1, 0.055}}
	for i := 0; i < 9; i++ {
		u := 0.42 + float64(i)*0.395
		if math.Abs(u-cy) > 0.75 {
			m.LatheAxis(v3(s-0.16, u, 0.0), v3(0, 0, 1), zs[1]-0.06, col, 8, white2, true)
		}
		m.LatheAxis(v3(u, s-0.16, 0.0), v3(0, 0, 1), zs[1]-0.06, col, 8, white2, true)
	}
	m.SetMat(MatPaint)
	for _, seg := range [][4]float64{{s - 0.16, 0.3, s - 0.16, cy - 0.7}, {s - 0.16, cy + 0.7, s - 0.16, s - 0.3}, {0.3, s - 0.16, s - 0.16, s - 0.16}} {
		f := FrameAlong(v3(seg[0], seg[1], 0), v3(seg[2], seg[3], 0), v3(0, 0, 1))
		l := math.Hypot(seg[2]-seg[0], seg[3]-seg[1])
		m.BevelBox(f.At(l/2, 0, zs[1]-0.04), l/2+0.05, 0.08, 0.04, 0.008, gold, gold.Scale(0.9))
	}
	f0 := hdnWall(v3(s-ins[1], cy, 0), v3(0, 1, 0), v3(1, 0, 0))
	f1 := hdnWall(v3(cx, s-ins[1], 0), v3(-1, 0, 0), v3(0, 1, 0))
	for _, bf := range []Frame{f0, f1} {
		for _, x := range []float64{-0.75, 0.75} {
			hdnBanner(m, bf, x, zs[2]-0.08, 0.2, zs[2]-zs[1]-0.25, 0.01, red, pc)
		}
	}
	for _, q := range [][2]float64{{0.32, 0.32}, {s - 0.32, 0.32}, {0.32, s - 0.32}, {s - 0.32, s - 0.32}} {
		m.SetMat(MatMarble)
		m.LatheAxis(v3(q[0], q[1], zs[1]), v3(0, 0, 1), 0.25, [][2]float64{{0, 0.13}, {1, 0.11}}, 8, white2, true)
		m.SetMat(MatPaint)
		m.LatheAxis(v3(q[0], q[1], zs[1]+0.25), v3(0, 0, 1), 0.7*g, [][2]float64{{0, 0.12}, {0.15, 0.1}, {1, 0}}, 8, gold, true)
		hdnFlagPole(m, v3(q[0], q[1], zs[1]+0.25+0.5*g), 0.4, 0.22, v3(1, 1, 0), gold, red)
	}
}

var (
	hdnCorWhite = hexc(0xece4d0)
	hdnCorGold  = hexc(0xc9a227)
	hdnCorRed   = hexc(0x8e1b1b)
	hdnCorSuit  = hexc(0x222226)
	hdnCorPlate = hexc(0x55555c)
	hdnCorEye   = hexc(0xff2a14)
)

var (
	hdnHkBlack = hexc(0x26262a)
	hdnHkIron  = hexc(0x45484e)
	hdnHkRed   = hexc(0x7e1616)
	hdnHkGlow  = hexc(0xff3a1e)
	hdnHkPlasm = hexc(0x70ff60)
)

func hhlScale(m *Mesh, s float64) {
	m.Transform(func(p V3) V3 {
		return p.Mul(s)
	})
}

func hhlRivets(m *Mesh, a, b, n V3, sp, r float64, c RGB) {
	l := b.Sub(a).Len()
	k := int(l / sp)
	for i := 0; i <= k; i++ {
		m.Stud(lerp3(a, b, float64(i)/math.Max(1, float64(k))), n, r, r*0.7, c)
	}
}

func hhlHazard(m *Mesh, f Frame, x0, x1, z0, z1, y float64, n int) {
	old := m.SetMat(MatPaint)
	w := (x1 - x0) / float64(n)
	sk := (z1 - z0) * 0.6
	for i := 0; i < n; i++ {
		a := x0 + float64(i)*w
		col := hexc(0xd9a521)
		if i%2 == 1 {
			col = hexc(0x1c1c1c)
		}
		b0, b1 := a, math.Min(x1, a+w)
		t0, t1 := math.Max(x0, a-sk), math.Max(x0, math.Min(x1, a+w-sk))
		m.Face(col, f.P(b0, y, z0), f.P(b1, y, z0), f.P(t1, y, z1), f.P(t0, y, z1))
	}
	m.SetMat(old)
}

func hhlNoise(a, b, seed float64) float64 {
	v := math.Sin(a*12.9898+b*78.233+seed*37.719) * 43758.5453
	v -= math.Floor(v)
	return v*2 - 1
}

func hhlLump(m *Mesh, c V3, rx, ry, rz float64, nu, nv int, amp, seed float64, col RGB, flat bool) {
	pt := func(i, j int) V3 {
		th := float64(i) / float64(nu) * 2 * math.Pi
		ph := float64(j)/float64(nv)*math.Pi - math.Pi/2
		k := 1.0
		if j > 0 && j < nv {
			ii := i % nu
			k = 1 + amp*(0.6*hhlNoise(float64(ii), float64(j), seed)+0.4*math.Sin(th*3+seed)*math.Cos(ph*2))
		}
		z := math.Sin(ph) * rz * k
		if flat && z < 0 {
			z *= 0.25
		}
		return v3(c.X+math.Cos(th)*math.Cos(ph)*rx*k, c.Y+math.Sin(th)*math.Cos(ph)*ry*k, c.Z+z)
	}
	for j := 0; j < nv; j++ {
		for i := 0; i < nu; i++ {
			a, b, cc, d := pt(i, j), pt(i+1, j), pt(i+1, j+1), pt(i, j+1)
			switch {
			case j == 0:
				m.Face(col, a, cc, d)
			case j == nv-1:
				m.Face(col, a, b, d)
			default:
				m.Face(col, a, b, cc, d)
			}
		}
	}
}

func hhlTendril(m *Mesh, pts []V3, r0, r1 float64, n int, col RGB) {
	m.TubePath(Spline(pts, 4), r0, r1, n, col)
}

var (
	hhlFFlesh  = hexc(0xc8b07a)
	hhlFFleshD = hexc(0x8a6a40)
	hhlFFleshL = hexc(0xe0cc98)
	hhlFRot    = hexc(0x6a4a2a)
	hhlFGreen  = hexc(0x9aa84a)
	hhlFPus    = hexc(0xe6ee9a)
	hhlFOrange = hexc(0xd08a3a)
)

func hhlFPustule(m *Mesh, p V3, r float64, col RGB) {
	old := m.SetMat(MatSkin)
	m.Sphere(p.X, p.Y, p.Z, r, 8, col)
	m.SetMat(MatFlat)
	m.GlowDot(hhlFPus, p.Add(v3(0, 0, r*0.6)), r*0.45)
	m.SetMat(old)
}

func hhlInfestHog(m *Mesh, c *SFCtx, gt Frame) {
	fl, fd := hhlFFlesh, hhlFFleshD
	m.SetMat(MatSkin)
	hhlLump(m, v3(0.3, 0.05, 0.29), 0.14, 0.12, 0.07, 12, 7, 0.3, 21, fl, false)
	hhlLump(m, v3(0.42, -0.06, 0.24), 0.08, 0.09, 0.07, 10, 6, 0.3, 22, fd.Mix(fl, 0.5), false)
	hhlLump(m, v3(-0.3, 0, 0.27), 0.17, 0.16, 0.1, 12, 7, 0.3, 23, fl.Mix(fd, 0.3), false)
	hhlLump(m, v3(-0.42, 0.12, 0.25), 0.09, 0.08, 0.08, 10, 6, 0.3, 24, fd, false)
	hhlLump(m, gt.O.Add(v3(-0.04, 0, -0.04)), 0.08, 0.09, 0.14, 10, 7, 0.22, 27, fl, false)
	for k := 0; k < 3; k++ {
		a := float64(k-1) * 0.6
		p := gt.O.Add(v3(0, 0, 0.08))
		hhlTendril(m, []V3{p, p.Add(v3(0.08, math.Sin(a)*0.08, 0.1)), p.Add(v3(0.18, math.Sin(a)*0.15, 0.06))}, 0.02, 0.004, 5, fd)
	}
	for _, d := range []float64{-1, 1} {
		for i := 0; i < 3; i++ {
			x := -0.38 + float64(i)*0.32
			p := v3(x, d*0.16, 0.3)
			hhlTendril(m, []V3{p, p.Add(v3(0.03, d*0.1, 0.0)), p.Add(v3(0.06, d*0.15, -0.12)), p.Add(v3(0.04, d*0.16, -0.2))}, 0.022, 0.006, 6, fd.Mix(fl, float64(i)*0.3))
		}
		hhlFPustule(m, v3(0.2, d*0.12, 0.33), 0.025, fl.Mix(hhlFGreen, 0.3))
		hhlFPustule(m, v3(-0.2, d*0.13, 0.36), 0.03, fl.Mix(hhlFGreen, 0.3))
	}
	hhlLump(m, v3(-0.04, 0.08, 0.3), 0.06, 0.06, 0.09, 10, 6, 0.25, 31, fl, false)
	hhlTendril(m, []V3{v3(-0.02, 0.08, 0.36), v3(0.04, 0.08, 0.4), v3(0.05, 0.06, 0.34)}, 0.02, 0.008, 5, fd)
	m.SetMat(MatPaint)
	m.Face(c.PC, v3(0.36, 0.03, 0.3015), v3(0.22, 0.03, 0.315), v3(0.22, 0.075, 0.315), v3(0.36, 0.075, 0.3015))
}

var (
	hhlUOlive  = hexc(0x6a7450)
	hhlUOliveD = hexc(0x4e5739)
	hhlUOliveL = hexc(0x86915f)
	hhlUFat    = hexc(0x5f6848)
	hhlUArmor  = hexc(0x59633f)
	hhlUWeb    = hexc(0x3c4230)
	hhlUBoot   = hexc(0x2c2822)
	hhlUSkin   = hexc(0xc49a7e)
	hhlUGun    = hexc(0x33373a)
	hhlUGunL   = hexc(0x50565a)
	hhlUTire   = hexc(0x222322)
	hhlUVisor  = hexc(0x1a262c)
	hhlUGlass  = hexc(0x22343c)
	hhlUAmber  = hexc(0xffc46a)
	hhlUConc   = hexc(0x9a9a8e)
	hhlUSteel  = hexc(0x80868a)
)

func hhlSecOct(w, h, ch, zc float64) [][2]float64 {
	s := secOctC(w, h, ch)
	for i := range s {
		s[i][1] += zc
	}
	return s
}

func hhlLoftC(m *Mesh, f Frame, xs []float64, secs [][][2]float64, col func(i, j int) RGB, capEnds bool) {
	for i := 1; i < len(xs); i++ {
		a, b := secs[i-1], secs[i]
		n := len(a)
		for j := 0; j < n; j++ {
			k := (j + 1) % n
			m.Face(col(i-1, j), f.P(xs[i-1], a[j][0], a[j][1]), f.P(xs[i-1], a[k][0], a[k][1]), f.P(xs[i], b[k][0], b[k][1]), f.P(xs[i], b[j][0], b[j][1]))
		}
	}
	if capEnds {
		for _, i := range []int{0, len(xs) - 1} {
			pts := make([]V3, len(secs[i]))
			for j, q := range secs[i] {
				pts[j] = f.P(xs[i], q[0], q[1])
			}
			m.Face(col(max(0, i-1), -1), pts...)
		}
	}
}

func hhlTrk(m *Mesh, c *SFCtx, L float64) {
	hhlTrkK(m, c, L, 0)
}

func hhlTrkK(m *Mesh, c *SFCtx, L float64, kind int) {
	m.ZBuf = true
	W := WorldFrame()
	paint, dk, lt := hhlUOlive, hhlUOliveD, hhlUOliveL
	if kind == 2 {
		paint, dk, lt = paint.Mix(hexc(0x7a6040), 0.45), dk.Mix(hexc(0x4a3420), 0.4), lt.Mix(hexc(0x9a8058), 0.45)
	}
	pc := c.PC
	trk := hexc(0x2e302e)
	phase := 0.0
	if c.Anim == 1 {
		phase = c.Walk * 0.5
	}
	s := 0.95
	P := func(x, y, z float64) V3 {
		return v3(x*s, y*s, z*s)
	}
	for _, fx := range []float64{1, -1} {
		for _, d := range []float64{-1, 1} {
			cx := fx * 0.27
			raw := [][2]float64{{-0.17, 0.03}, {0.11, 0.03}, {0.2, 0.11}, {0.2, 0.15}, {0.16, 0.19}, {-0.17, 0.19}, {-0.2, 0.16}, {-0.2, 0.07}}
			path := make([][2]float64, len(raw))
			for i, q := range raw {
				x := q[0]
				if fx < 0 {
					x = -x
				}
				path[i] = [2]float64{(cx + x) * s, q[1] * s}
			}
			if fx < 0 {
				for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
					path[i], path[j] = path[j], path[i]
				}
			}
			ya, yb := d*0.235*s, d*0.365*s
			if d < 0 {
				ya, yb = yb, ya
			}
			m.SetMat(MatMetal)
			m.TrackLoop(W, path, ya, yb, 0.022*s, 0.034*s, phase, trk)
			for _, wx := range []float64{-0.13, -0.04, 0.05} {
				x := cx + wx*fx
				m.Wheel(W, P(x, d*0.3, 0.075), 0.045*s, 0.11*s, 10, trk.Scale(1.3), hhlUSteel.Scale(0.7))
			}
			m.Wheel(W, P(cx+fx*0.155, d*0.3, 0.13), 0.04*s, 0.11*s, 10, trk.Scale(1.3), hhlUSteel.Scale(0.7))
			m.SetMat(MatPaint)
			sk := [][2]float64{{(cx - 0.19*fx) * s, 0.12 * s}, {(cx + 0.18*fx) * s, 0.12 * s}, {(cx + 0.21*fx) * s, 0.17 * s}, {(cx + 0.17*fx) * s, 0.215 * s}, {(cx - 0.2*fx) * s, 0.215 * s}}
			if fx < 0 {
				for i, j := 0, len(sk)-1; i < j; i, j = i+1, j-1 {
					sk[i], sk[j] = sk[j], sk[i]
				}
			}
			sa, sb := d*0.362*s, d*0.38*s
			if d < 0 {
				sa, sb = sb, sa
			}
			m.Extrude(W, sk, sa, sb, 0.004*s, paint, paint)
			m.Face(pc, P(cx-0.17*fx, d*0.3805, 0.18), P(cx+0.15*fx, d*0.3805, 0.18), P(cx+0.165*fx, d*0.3805, 0.195), P(cx-0.17*fx, d*0.3805, 0.195))
			m.BevelBox(W.At(cx*s-0.015*fx*s, d*0.3*s, 0.222*s), 0.18*s, 0.085*s, 0.012*s, 0.006*s, dk, paint)
			m.BevelBox(W.At((cx+0.19*fx)*s, d*0.3*s, 0.2*s).Pitch(fx*0.7), 0.03*s, 0.085*s, 0.01*s, 0.005*s, dk, paint)
			hhlRivets(m, P(cx-0.15, d*0.385, 0.222), P(cx+0.13, d*0.385, 0.222), v3(0, d, 0), 0.05*s, 0.006*s, dk)
			m.SetMat(MatMetal)
			m.BevelBox(W.At(cx*s, d*0.225*s, 0.12*s), 0.05*s, 0.025*s, 0.025*s, 0.008*s, hhlUGun, hhlUGunL)
		}
	}
	m.SetMat(MatPaint)
	hull := [][2]float64{{-0.47 * s, 0.07 * s}, {0.38 * s, 0.07 * s}, {0.5 * s, 0.13 * s}, {0.5 * s, 0.165 * s}, {0.34 * s, 0.24 * s}, {-0.44 * s, 0.25 * s}, {-0.48 * s, 0.2 * s}}
	m.Extrude(W, hull, -0.225*s, 0.225*s, 0.014*s, paint, lt)
	gl := FrameAlong(P(0.5, 0, 0.165), P(0.34, 0, 0.24), v3(0, 0, 1))
	gn := gl.Z
	m.BevelBox(gl.At(0.09*s, 0, 0.005*s), 0.07*s, 0.18*s, 0.006*s, 0.003*s, paint.Scale(1.05), lt)
	for _, d := range []float64{-1, 1} {
		hhlRivets(m, gl.P(0.03*s, d*0.17*s, 0.012*s), gl.P(0.15*s, d*0.17*s, 0.012*s), gn, 0.04*s, 0.005*s, dk)
		lp := P(0.505, d*0.15, 0.15)
		m.SetMat(MatMetal)
		m.BevelBox(W.At(lp.X-0.01*s, lp.Y, lp.Z), 0.014*s, 0.03*s, 0.014*s, 0.005*s, hhlUGun, hhlUGun)
		m.GlowDot(hexc(0xfff2c8), lp.Add(v3(0.006*s, d*0.01*s, 0)), 0.011*s)
		m.GlowDot(hexc(0xfff2c8), lp.Add(v3(0.006*s, -d*0.012*s, 0)), 0.011*s)
		m.Tube(P(0.49, d*0.08, 0.1), P(0.53, d*0.08, 0.1), 0.012*s, 6, hhlUGun)
		m.SetMat(MatPaint)
	}
	for _, d := range []float64{-1, 1} {
		n := v3(0, d, 0)
		m.Groove(P(-0.42, d*0.2265, 0.2), P(0.36, d*0.2265, 0.2), n, 0.005*s, dk)
		m.Groove(P(-0.05, d*0.2265, 0.09), P(-0.05, d*0.2265, 0.24), n, 0.005*s, dk)
	}
	m.SetMat(MatGrate)
	m.Face(hexc(0x2c2e2c), P(-0.44, -0.16, 0.2515), P(-0.27, -0.16, 0.2505), P(-0.27, 0.16, 0.2505), P(-0.44, 0.16, 0.2515))
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		b := P(-0.485, d*0.12, 0.18)
		m.LatheAxis(b, v3(-1, 0, 0), 0.025*s, [][2]float64{{0, 0.022 * s}, {1, 0.025 * s}}, 10, hhlUGun, true)
		m.SetMat(MatFlat)
		m.LatheAxis(b.Add(v3(-0.026*s, 0, 0)), v3(-1, 0, 0), 0.001, [][2]float64{{0, 0.017 * s}, {1, 0.017 * s}}, 10, hexc(0x101010), true)
		m.SetMat(MatMetal)
	}
	m.SetMat(MatPaint)
	tf := W.At(-0.08*s, 0, 0.25*s)
	if c.Fight {
		tf = tf.At(-c.Atk*0.006*s, 0, 0)
	}
	plan := [][2]float64{{-0.19 * s, -0.15 * s}, {0.07 * s, -0.165 * s}, {0.2 * s, -0.085 * s}, {0.2 * s, 0.085 * s}, {0.07 * s, 0.165 * s}, {-0.19 * s, 0.15 * s}, {-0.23 * s, 0.1 * s}, {-0.23 * s, -0.1 * s}}
	m.LatheAxis(tf.P(0, 0, -0.005*s), v3(0, 0, 1), 0.012*s, [][2]float64{{0, 0.15 * s}, {1, 0.15 * s}}, 16, dk, false)
	m.ExtrudeZ(tf, plan, 0, 0.085*s, 0.014*s, paint, lt)
	top := polyInset(plan, 0.03*s)
	m.ExtrudeZ(tf.At(0, 0, 0.085*s), top, 0, 0.022*s, 0.008*s, paint.Scale(0.97), lt)
	for _, d := range []float64{-1, 1} {
		m.Face(pc, tf.P(-0.17*s, d*0.1525*s, 0.035*s), tf.P(0.06*s, d*0.1675*s, 0.035*s), tf.P(0.06*s, d*0.1675*s, 0.055*s), tf.P(-0.17*s, d*0.1525*s, 0.055*s))
		hhlRivets(m, tf.P(-0.16*s, d*0.152*s, 0.072*s), tf.P(0.05*s, d*0.166*s, 0.072*s), v3(0, d, 0), 0.04*s, 0.005*s, dk)
	}
	m.LatheAxis(tf.P(-0.07*s, 0.05*s, 0.105*s), v3(0, 0, 1), 0.018*s, [][2]float64{{0, 0.045 * s}, {1, 0.04 * s}}, 12, dk, true)
	m.SetMat(MatMetal)
	m.BevelBox(tf.At(-0.07*s, 0.05*s, 0.13*s), 0.012*s, 0.025*s, 0.008*s, 0.003*s, hhlUGlass, hhlUGlass.Scale(1.6))
	m.Tube(tf.P(-0.19*s, -0.1*s, 0.1*s), tf.P(-0.21*s, -0.1*s, 0.36*s), 0.004*s, 4, hhlUGun)
	m.SetMat(MatPaint)
	mf := tf.At(0.205*s, 0, 0.05*s)
	m.BevelBox(mf, 0.03*s, 0.06*s, 0.04*s, 0.012*s, dk, paint)
	m.SetMat(MatMetal)
	rec := 0.0
	if c.Fight {
		rec = c.Atk * 0.03 * s
	}
	offs := []float64{0}
	if kind == 1 {
		offs = []float64{-0.05 * s, 0.05 * s}
		m.SetMat(MatPaint)
		m.BevelBox(mf.At(0, 0, 0), 0.034*s, 0.1*s, 0.045*s, 0.012*s, dk, paint)
		m.SetMat(MatMetal)
	}
	var mb V3
	for _, oy := range offs {
		b0 := mf.P(0.02*s-rec, oy, 0.004*s)
		m.LatheAxis(b0, v3(1, 0, 0), 0.17*s, [][2]float64{{0, 0.036 * s}, {0.6, 0.034 * s}, {1, 0.028 * s}}, 12, hhlUGun, true)
		m.Tube(b0.Add(v3(0.17*s, 0, 0)), b0.Add(v3(0.58*s, 0, 0)), 0.02*s, 12, hhlUGun)
		m.LatheAxis(b0.Add(v3(0.32*s, 0, 0)), v3(1, 0, 0), 0.06*s, [][2]float64{{0, 0.02 * s}, {0.2, 0.028 * s}, {0.8, 0.028 * s}, {1, 0.02 * s}}, 12, hhlUGunL, true)
		mb = b0.Add(v3(0.6*s, 0, 0))
		m.BevelBox(W.At(mb.X, mb.Y, mb.Z), 0.032*s, 0.03*s, 0.024*s, 0.008*s, hhlUGun, hhlUGunL)
		m.SetMat(MatFlat)
		m.Face(hexc(0x0c0c0c), mb.Add(v3(0.0325*s, -0.014*s, -0.014*s)), mb.Add(v3(0.0325*s, 0.014*s, -0.014*s)), mb.Add(v3(0.0325*s, 0.014*s, 0.014*s)), mb.Add(v3(0.0325*s, -0.014*s, 0.014*s)))
		for _, d := range []float64{-1, 1} {
			m.Face(hexc(0x0c0c0c), mb.Add(v3(-0.012*s, d*0.0305*s, -0.012*s)), mb.Add(v3(0.012*s, d*0.0305*s, -0.012*s)), mb.Add(v3(0.012*s, d*0.0305*s, 0.012*s)), mb.Add(v3(-0.012*s, d*0.0305*s, 0.012*s)))
		}
		m.SetMat(MatMetal)
	}
	if kind == 1 {
		m.SetMat(MatPaint)
		for _, d := range []float64{-1, 1} {
			m.BevelBox(W.At(-0.02*s, d*0.235*s, 0.2*s), 0.36*s, 0.012*s, 0.04*s, 0.006*s, dk, paint)
			m.BevelBox(tf.At(-0.02*s, d*0.17*s, 0.05*s), 0.18*s, 0.012*s, 0.05*s, 0.006*s, dk, paint)
		}
		m.SetMat(MatMetal)
		hp := tf.P(-0.1*s, -0.07*s, 0.13*s)
		m.BevelBox(W.At(hp.X, hp.Y, hp.Z), 0.03*s, 0.02*s, 0.02*s, 0.006*s, hhlUGun, hhlUGunL)
		m.Tube(hp, hp.Add(v3(0.14*s, 0, 0)), 0.007*s, 6, hhlUGun)
	}
	cg := mf.P(0.01*s, -0.075*s, -0.005*s)
	m.BevelBox(W.At(cg.X, cg.Y, cg.Z), 0.03*s, 0.018*s, 0.02*s, 0.006*s, hhlUGun, hhlUGunL)
	m.Tube(cg, cg.Add(v3(0.12*s, 0, 0)), 0.006*s, 6, hhlUGun)
	if c.Fight && c.Atk > 0.6 {
		m.GlowDot(hexc(0xffd080), mb.Add(v3(0.07*s, 0, 0)), 0.05*s)
	}
	hhlScale(m, L)
}

func hhlLifter(m *Mesh, c *SFCtx, L float64) {
	m.ZBuf = true
	W := WorldFrame()
	paint, dk, lt := hexc(0x66704f), hexc(0x464e3a), hexc(0x7c8762)
	pc := c.PC
	glass := hhlUGlass
	fly := c.Anim == 1 || c.Fight
	m.SetMat(MatPaint)
	bodyW := 0.115
	m.Extrude(W, [][2]float64{{-0.24, -0.1}, {0.345, -0.1}, {0.345, 0.11}, {-0.2, 0.11}, {-0.24, 0.07}}, -bodyW, bodyW, 0.03, paint, lt)
	m.BevelBox(W.At(0.0, 0, -0.1), 0.2, 0.1, 0.008, 0.004, dk, dk)
	xs := []float64{0.33, 0.4, 0.46, 0.51}
	secs := [][][2]float64{hhlSecOct(0.23, 0.21, 0.035, 0.005), hhlSecOct(0.22, 0.19, 0.045, -0.005), hhlSecOct(0.19, 0.14, 0.045, -0.025), hhlSecOct(0.13, 0.075, 0.03, -0.042)}
	hhlLoftC(m, W, xs, secs, func(i, j int) RGB {
		if j < 0 {
			return dk
		}
		if (i == 1 || i == 2) && j >= 3 && j <= 5 {
			return glass
		}
		if i == 1 && (j == 2 || j == 6) {
			return glass
		}
		if j == 0 || j == 1 || j == 7 {
			return dk
		}
		return paint
	}, true)
	for _, k := range []int{3, 5} {
		for i := 1; i <= 2; i++ {
			a, b := secs[i][k], secs[i+1][k]
			m.Groove(v3(xs[i], a[0]*1.02, a[1]*1.02), v3(xs[i+1], b[0]*1.02, b[1]*1.02), v3(0.4, 0, 1), 0.007, dk)
		}
	}
	m.Groove(v3(xs[2], -0.075, secs[2][4][1]+0.003), v3(xs[2], 0.075, secs[2][4][1]+0.003), v3(0.5, 0, 1), 0.007, dk)
	for _, d := range []float64{-1, 1} {
		y := d * (bodyW + 0.0006)
		n := v3(0, d, 0)
		m.Groove(v3(-0.21, y, -0.065), v3(0.32, y, -0.065), n, 0.006, dk)
		m.Groove(v3(-0.21, y, 0.075), v3(0.32, y, 0.075), n, 0.006, dk)
		for _, x := range []float64{-0.15, 0.27} {
			m.Groove(v3(x, y, -0.065), v3(x, y, 0.075), n, 0.006, dk)
		}
		m.Groove(v3(0.0, y, -0.065), v3(0.0, y, 0.075), n, 0.005, dk)
		m.SetMat(MatMetal)
		for i := 0; i < 2; i++ {
			x := 0.07 + float64(i)*0.08
			m.Face(glass, v3(x, y, 0.02), v3(x+0.035, y, 0.02), v3(x+0.035, y, 0.05), v3(x, y, 0.05))
		}
		m.SetMat(MatPaint)
		m.Face(pc, v3(0.36, d*0.1105, -0.03), v3(0.45, d*0.0955, -0.055), v3(0.45, d*0.0955, -0.035), v3(0.36, d*0.1105, -0.005))
		m.Face(pc, v3(-0.14, y, -0.05), v3(-0.02, y, -0.05), v3(-0.02, y, -0.03), v3(-0.14, y, -0.03))
	}
	m.BevelBox(W.At(0.05, 0, 0.115), 0.2, 0.055, 0.012, 0.008, dk, paint)
	m.SetMat(MatGrate)
	m.Face(hexc(0x2a2c28), v3(0.12, -0.04, 0.1275), v3(0.2, -0.04, 0.1275), v3(0.2, 0.04, 0.1275), v3(0.12, 0.04, 0.1275))
	m.SetMat(MatFlat)
	m.Face(hexc(0x141614), v3(-0.2405, -0.088, -0.085), v3(-0.2405, 0.088, -0.085), v3(-0.2405, 0.088, 0.03), v3(-0.2405, -0.088, 0.03))
	m.SetMat(MatPaint)
	ramp := 0.12
	if !fly {
		ramp = 0.6
	}
	rf := W.At(-0.24, 0, -0.095).Pitch(-ramp)
	m.BevelBox(rf.At(-0.065, 0, 0), 0.065, 0.088, 0.008, 0.004, dk, paint)
	tb := W
	m.LoftF(tb, []float64{-0.2, -0.4, -0.6}, [][][2]float64{hhlSecOct(0.17, 0.1, 0.03, 0.065), hhlSecOct(0.13, 0.075, 0.025, 0.1), hhlSecOct(0.09, 0.05, 0.018, 0.12)}, paint, true)
	m.BevelBox(W.At(-0.555, 0, 0.12), 0.045, 0.15, 0.007, 0.003, paint, lt)
	for _, d := range []float64{-1, 1} {
		ff := W.At(-0.55, d*0.03, 0.13).Roll(-d * 0.45)
		fin := [][2]float64{{0.055, 0}, {-0.05, 0}, {-0.085, 0.14}, {-0.035, 0.14}}
		m.Extrude(ff, fin, -0.007, 0.007, 0.003, paint, paint)
		for _, e := range []float64{-1, 1} {
			m.Face(pc, ff.P(-0.035, e*0.0075, 0.14), ff.P(-0.085, e*0.0075, 0.14), ff.P(-0.072, e*0.0075, 0.09), ff.P(-0.016, e*0.0075, 0.09))
		}
		m.Face(pc, v3(-0.53, d*0.12, 0.1275), v3(-0.6, d*0.12, 0.1275), v3(-0.6, d*0.15, 0.1275), v3(-0.53, d*0.15, 0.1275))
	}
	for _, d := range []float64{-1, 1} {
		m.SetMat(MatPaint)
		m.BevelBox(W.At(0.04, d*0.17, 0.055).Roll(-d*0.1), 0.065, 0.065, 0.013, 0.005, dk, paint)
		for _, e := range [][4]float64{{0.04, 0.255, 0.035, 0.058}, {-0.32, 0.098, 0.075, 0.042}} {
			R := e[3]
			ln := 0.25
			if e[0] < 0 {
				ln = 0.16
			}
			a := v3(e[0]+ln/2, d*e[1], e[2])
			m.LatheAxis(a, v3(-1, 0, 0), ln, [][2]float64{{0, R * 0.78}, {0.1, R}, {0.82, R}, {1, R * 0.86}}, 16, paint, true)
			m.LatheAxis(a.Add(v3(-ln*0.3, 0, 0)), v3(-1, 0, 0), ln*0.1, [][2]float64{{0, R * 1.04}, {1, R * 1.04}}, 16, dk, false)
			m.SetMat(MatFlat)
			m.LatheAxis(a.Add(v3(0.002, 0, 0)), v3(-1, 0, 0), 0.004, [][2]float64{{0, R * 0.62}, {1, R * 0.62}}, 16, hexc(0x121212), true)
			m.SetMat(MatMetal)
			nz := v3(-1, 0, -0.35).Norm()
			if !fly {
				nz = v3(-0.4, 0, -1).Norm()
			}
			m.LatheAxis(a.Add(v3(-ln, 0, 0)), nz, 0.035, [][2]float64{{0, R * 0.86}, {1, R * 0.72}}, 14, hhlUGun, true)
			if fly {
				m.GlowDot(hexc(0x9ad0ff), a.Add(v3(-ln, 0, 0)).Add(nz.Mul(0.045)), R*0.6)
			}
			m.SetMat(MatPaint)
		}
		m.Face(pc, v3(0.13, d*0.255, 0.0935), v3(0.04, d*0.255, 0.0935), v3(0.04, d*(0.255+0.03), 0.088), v3(0.13, d*(0.255+0.03), 0.088))
	}
	m.SetMat(MatMetal)
	ball := v3(0.44, 0, -0.088)
	m.LatheAxis(ball.Add(v3(-0.035, 0, 0)), v3(1, 0, 0), 0.065, [][2]float64{{0, 0.026}, {0.5, 0.034}, {1, 0.024}}, 12, hhlUGun, true)
	m.Tube(ball, ball.Add(v3(0.12, 0, 0)), 0.01, 8, hhlUGun)
	m.LatheAxis(ball.Add(v3(0.09, 0, 0)), v3(1, 0, 0), 0.03, [][2]float64{{0, 0.016}, {1, 0.016}}, 8, hhlUGunL, true)
	if c.Fight && c.Atk > 0.5 {
		m.GlowDot(hexc(0xffd070), ball.Add(v3(0.14, 0, 0)), 0.03)
	}
	m.GlowDot(hexc(0xff4030), v3(0.04, 0.315, 0.035), 0.009)
	m.GlowDot(hexc(0x50ff70), v3(0.04, -0.315, 0.035), 0.009)
	m.GlowDot(hexc(0xfff2c8), v3(0.42, 0, -0.1), 0.012)
	hhlScale(m, L)
}

func hhlCrewBust(m *Mesh, p V3, s float64, pc RGB) {
	W := WorldFrame()
	m.SetMat(MatCloth)
	m.BevelBox(W.At(p.X, p.Y, p.Z+0.07*s), 0.05*s, 0.075*s, 0.075*s, 0.03*s, hhlUFat, hhlUFat)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(p.X+0.01*s, p.Y, p.Z+0.1*s), 0.055*s, 0.08*s, 0.05*s, 0.025*s, hhlUArmor, hhlUArmor)
	for _, d := range []float64{-1, 1} {
		m.LatheAxis(v3(p.X, p.Y+d*0.07*s, p.Z+0.13*s), v3(0, d*0.6, 0.8).Norm(), 0.03*s, [][2]float64{{0, 0.045 * s}, {1, 0.02 * s}}, 10, pc, true)
	}
	m.SetMat(MatSkin)
	m.Sphere(p.X+0.01*s, p.Y, p.Z+0.2*s, 0.045*s, 10, hhlUSkin)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(p.X+0.005*s, p.Y, p.Z+0.2*s), v3(0, 0, 1), 0.055*s, [][2]float64{{0, 0.056 * s}, {0.5, 0.05 * s}, {1, 0}}, 12, hhlUArmor, false)
	m.SetMat(MatMetal)
	m.BevelBox(W.At(p.X+0.045*s, p.Y, p.Z+0.205*s), 0.008*s, 0.032*s, 0.012*s, 0.005*s, hhlUVisor, hhlUVisor.Scale(1.4))
}

func hhlBuggy(m *Mesh, c *SFCtx, L float64, infected bool) {
	hhlBuggyK(m, c, L, infected, 0)
}

func hhlBuggyK(m *Mesh, c *SFCtx, L float64, infected bool, kind int) {
	m.ZBuf = true
	W := WorldFrame()
	paint, dk, lt := hhlUOlive, hhlUOliveD, hhlUOliveL
	pc := c.PC
	if infected {
		paint, dk, lt = paint.Mix(hexc(0x7a6040), 0.45), dk.Mix(hexc(0x4a3420), 0.4), lt.Mix(hexc(0x9a8058), 0.45)
	}
	spin := 0.0
	if c.Anim == 1 {
		spin = c.Walk
	}
	for _, wx := range []float64{0.3, -0.3} {
		for _, d := range []float64{-1, 1} {
			fva := v3(wx, d*0.245, 0.115)
			m.SetMat(MatFlat)
			m.Wheel(W, fva, 0.115, 0.085, 14, hhlUTire, hhlUSteel.Scale(0.8))
			for k := 0; k < 10; k++ {
				a := (float64(k) + spin) / 10 * 2 * math.Pi
				p := fva.Add(v3(math.Cos(a)*0.113, 0, math.Sin(a)*0.113))
				m.BevelBox(Frame{p, v3(-math.Sin(a), 0, math.Cos(a)), v3(0, 1, 0), v3(math.Cos(a), 0, math.Sin(a))}, 0.016, 0.04, 0.008, 0, hhlUTire.Scale(1.2), hhlUTire.Scale(1.2))
			}
			m.SetMat(MatMetal)
			m.LatheAxis(fva.Add(v3(0, d*0.043, 0)), v3(0, d, 0), 0.006, [][2]float64{{0, 0.045}, {1, 0.04}}, 10, hhlUSteel, true)
			m.BevelBox(W.At(wx*0.85, d*0.15, 0.12), 0.07, 0.06, 0.012, 0.005, hhlUGun, hhlUGunL)
			m.Tube(v3(wx*0.9, d*0.12, 0.2), v3(wx*0.95, d*0.2, 0.13), 0.012, 6, hhlUSteel)
		}
	}
	m.SetMat(MatMetal)
	m.BevelBox(W.At(0, 0, 0.14), 0.42, 0.11, 0.03, 0.01, hhlUGun, hhlUGunL)
	m.SetMat(MatPaint)
	hood := [][2]float64{{0.08, 0.17}, {0.44, 0.17}, {0.5, 0.21}, {0.48, 0.255}, {0.36, 0.3}, {0.1, 0.32}, {0.08, 0.3}}
	m.Extrude(W, hood, -0.165, 0.165, 0.012, paint, lt)
	for _, d := range []float64{-1, 1} {
		m.Face(pc, v3(0.36, d*0.03, 0.3015), v3(0.12, d*0.03, 0.3215), v3(0.12, d*0.075, 0.3215), v3(0.36, d*0.075, 0.3015))
		m.SetMat(MatGrate)
		m.Face(hexc(0x2a2c28), v3(0.4, d*0.02, 0.2855), v3(0.28, d*0.02, 0.3085), v3(0.28, d*0.13, 0.3085), v3(0.4, d*0.13, 0.2855))
		m.SetMat(MatPaint)
	}
	for _, wx := range []float64{0.3, -0.3} {
		for _, d := range []float64{-1, 1} {
			var arch [][2]float64
			const n = 9
			for k := 0; k <= n; k++ {
				a := 0.15 + float64(k)/n*(math.Pi-0.3)
				arch = append(arch, [2]float64{wx + math.Cos(a)*0.165, 0.115 + math.Sin(a)*0.15})
			}
			for k := n; k >= 0; k-- {
				a := 0.15 + float64(k)/n*(math.Pi-0.3)
				arch = append(arch, [2]float64{wx + math.Cos(a)*0.145, 0.115 + math.Sin(a)*0.13})
			}
			ya, yb := d*0.185, d*0.318
			if d < 0 {
				ya, yb = yb, ya
			}
			m.Extrude(W, arch, ya, yb, 0.006, paint, lt)
			m.Face(dk, v3(wx-0.12, d*0.3185, 0.245), v3(wx+0.12, d*0.3185, 0.245), v3(wx+0.1, d*0.3185, 0.258), v3(wx-0.1, d*0.3185, 0.258))
		}
	}
	m.SetMat(MatMetal)
	m.BevelBox(W.At(0.505, 0, 0.165), 0.02, 0.19, 0.028, 0.008, hhlUGun, hhlUGunL)
	m.LatheAxis(v3(0.52, -0.06, 0.165), v3(0, 1, 0), 0.12, [][2]float64{{0, 0.022}, {1, 0.022}}, 10, hhlUGunL, true)
	m.Tube(v3(0.53, 0, 0.165), v3(0.56, 0, 0.14), 0.006, 6, hhlUGunL)
	for _, d := range []float64{-1, 1} {
		m.GlowDot(hexc(0xfff2c8), v3(0.5, d*0.12, 0.225), 0.014)
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(-0.02, 0, 0.19), 0.12, 0.17, 0.018, 0.006, dk, dk)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(W.At(-0.02, d*0.165, 0.235), 0.12, 0.012, 0.035, 0.006, paint, lt)
		m.SetMat(MatCloth)
		m.BevelBox(W.At(-0.04, d*0.08, 0.225), 0.045, 0.055, 0.02, 0.01, hexc(0x3a3a30), hexc(0x44443a))
		m.BevelBox(W.At(-0.085, d*0.08, 0.28).Pitch(-0.2), 0.014, 0.05, 0.06, 0.008, hexc(0x3a3a30), hexc(0x44443a))
		m.SetMat(MatMetal)
		m.Tube(v3(0.1, d*0.16, 0.31), v3(0.06, d*0.16, 0.41), 0.008, 6, hhlUGun)
	}
	m.Tube(v3(0.06, -0.16, 0.41), v3(0.06, 0.16, 0.41), 0.008, 6, hhlUGun)
	m.Tube(v3(0.08, 0.08, 0.3), v3(0.03, 0.08, 0.33), 0.006, 6, hhlUGun)
	m.Torus(v3(0.03, 0.08, 0.335), v3(0.6, 0, 0.8).Norm(), 0.03, 0.005, 10, 4, hhlUGun)
	m.SetMat(MatPaint)
	bed := [][2]float64{{-0.47, 0.17}, {-0.12, 0.17}, {-0.12, 0.28}, {-0.44, 0.28}, {-0.48, 0.25}}
	m.Extrude(W, bed, -0.17, 0.17, 0.01, paint, lt)
	m.BevelBox(W.At(-0.47, 0, 0.27), 0.012, 0.15, 0.015, 0.005, dk, dk)
	m.SetMat(MatMetal)
	gp := v3(-0.28, 0, 0.28)
	if kind != 4 {
		m.LatheAxis(gp, v3(0, 0, 1), 0.12, [][2]float64{{0, 0.035}, {0.2, 0.025}, {1, 0.02}}, 10, hhlUGun, true)
	}
	gt := W.At(gp.X+0.02, 0, gp.Z+0.15)
	if !infected && kind != 0 {
		xhuHogGun(m, c, gt, kind)
		if kind != 4 {
			hhlCrewBust(m, v3(-0.4, 0, 0.27), 0.95, pc)
		}
		hhlCrewBust(m, v3(-0.05, 0.08, 0.21), 0.9, pc)
	}
	if !infected && kind == 0 {
		m.BevelBox(gt, 0.06, 0.035, 0.03, 0.01, hhlUGun, hhlUGunL)
		m.BevelBox(gt.At(-0.01, 0.05, -0.01), 0.035, 0.018, 0.035, 0.008, hhlUOliveD, hhlUOlive)
		spinA := 0.0
		if c.Fight {
			spinA = c.Atk * 2
		}
		for k := 0; k < 3; k++ {
			a := spinA + float64(k)*2*math.Pi/3
			o := v3(0, math.Cos(a)*0.012, math.Sin(a)*0.012)
			m.Tube(gt.P(0.05, 0, 0).Add(o), gt.P(0.24, 0, 0).Add(o), 0.007, 6, hhlUGun)
		}
		m.LatheAxis(gt.P(0.18, 0, 0), v3(1, 0, 0), 0.015, [][2]float64{{0, 0.022}, {1, 0.022}}, 10, hhlUGunL, true)
		m.SetMat(MatPaint)
		for _, d := range []float64{-1, 1} {
			sf := gt.At(0.07, d*0.06, 0.02).Yaw(d * 0.35)
			m.BevelBox(sf, 0.006, 0.055, 0.05, 0.003, dk, paint)
			m.Face(pc, sf.P(0.0065, -0.045, 0.02), sf.P(0.0065, 0.045, 0.02), sf.P(0.0065, 0.045, 0.035), sf.P(0.0065, -0.045, 0.035))
		}
		if c.Fight && c.Atk > 0.4 {
			m.GlowDot(hexc(0xffd070), gt.P(0.27, 0, 0), 0.04)
		}
		hhlCrewBust(m, v3(-0.4, 0, 0.27), 0.95, pc)
		hhlCrewBust(m, v3(-0.05, 0.08, 0.21), 0.9, pc)
	}
	if infected {
		hhlInfestHog(m, c, gt)
	}
	hhlScale(m, L)
}

func hhlUSocket(m *Mesh, p V3, yaw float64, c *SFBCtx) {
	m.SetMat(MatFerro)
	m.ExtrudeZ(WorldFrame().At(p.X, p.Y, p.Z), secOctC(0.42, 0.42, 0.1), 0, 0.1, 0.02, hhlUConc, hhlUConc.Scale(1.05))
	m.SetMat(MatPaint)
	tf := WorldFrame().At(p.X, p.Y, p.Z+0.1).Yaw(yaw)
	m.LatheAxis(tf.O, v3(0, 0, 1), 0.08, [][2]float64{{0, 0.13}, {1, 0.11}}, 12, hhlUOliveD, true)
	m.BevelBox(tf.At(0.02, 0, 0.14), 0.09, 0.08, 0.05, 0.02, hhlUOlive, hhlUOliveL)
	m.SetMat(MatMetal)
	for _, y := range []float64{-0.03, 0.03} {
		m.Tube(tf.P(0.1, y, 0.14), tf.P(0.3, y, 0.14), 0.012, 6, hhlUGun)
	}
	m.Face(c.PC, tf.P(-0.07, 0.0805, 0.11), tf.P(0.08, 0.0805, 0.11), tf.P(0.08, 0.0805, 0.15), tf.P(-0.07, 0.0805, 0.15))
}

func hhlUEagle(m *Mesh, f Frame, r float64, col RGB) {
	old := m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		w := [][2]float64{{0, 0.1 * r}, {d * 0.95 * r, 0.55 * r}, {d * 0.85 * r, 0.3 * r}, {d * 0.6 * r, 0.22 * r}, {d * 0.5 * r, 0.02 * r}, {d * 0.12 * r, -0.2 * r}}
		if d < 0 {
			for i, j := 0, len(w)-1; i < j; i, j = i+1, j-1 {
				w[i], w[j] = w[j], w[i]
			}
		}
		m.Extrude(f, w, 0, 0.012*r, 0.004*r, col, col)
	}
	m.Extrude(f, [][2]float64{{-0.16 * r, 0.3 * r}, {0.16 * r, 0.3 * r}, {0.16 * r, -0.2 * r}, {0, -0.42 * r}, {-0.16 * r, -0.2 * r}}, -0.004*r, 0.02*r, 0.004*r, col.Scale(0.85), col.Scale(0.85))
	m.SetMat(old)
}

func hhlFirebase(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	age := c.Age
	W := WorldFrame()
	paint, dk, lt := c.Main, c.Main.Scale(0.72), c.Main.Scale(1.15)
	conc := hhlUConc
	pc := c.PC
	cx, cy := s/2, s/2
	m.SetMat(MatFerro)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.95, s*0.95, s*0.2), 0, 0.1, 0.04, conc.Scale(0.95), conc)
	m.SetMat(MatPaint)
	hhlHazard(m, Frame{v3(cx+s*0.475, cy, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, -s*0.28, s*0.28, 0.03, 0.08, 0.001, 14)
	bw := s * (0.56 + 0.02*float64(age))
	H := 0.95 + 0.12*float64(age)
	up := W.At(cx, cy, 0.1).Pitch(math.Pi / 2)
	m.LoftF(up, []float64{0, 0.25, H}, [][][2]float64{secOctC(bw*1.1, bw*1.1, bw*0.24), secOctC(bw, bw, bw*0.22), secOctC(bw*0.88, bw*0.88, bw*0.19)}, paint, false)
	roofZ := 0.1 + H
	m.ExtrudeZ(W.At(cx, cy, roofZ), secOctC(bw*0.9, bw*0.9, bw*0.19), 0, 0.05, 0.015, dk, paint.Scale(0.95))
	half := bw / 2
	for _, face := range []int{0, 1} {
		var fr Frame
		if face == 0 {
			fr = Frame{v3(cx+half, cy, 0.1), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		} else {
			fr = Frame{v3(cx, cy+half, 0.1), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		}
		lean := (bw*1.0 - bw*0.88) / 2 / (H - 0.25)
		wp := func(x, z float64) V3 {
			o := 0.0
			if z > 0.25 {
				o = -(z - 0.25) * lean
			} else {
				o = (0.25 - z) / 0.25 * bw * 0.05
			}
			return fr.P(x, o+0.004, z)
		}
		wl := half - bw*0.22
		for _, z := range []float64{0.42, H * 0.72} {
			m.Groove(wp(-wl, z), wp(wl, z), fr.Y, 0.014, dk)
		}
		for _, x := range []float64{-wl * 0.5, wl * 0.5} {
			m.Groove(wp(x, 0.28), wp(x, H-0.05), fr.Y.Add(v3(0, 0, 0.15)), 0.014, dk)
		}
		for _, z := range []float64{0.34, H - 0.08} {
			for i := 0; i <= 6; i++ {
				x := -wl + float64(i)/6*2*wl
				m.Stud(wp(x, z), fr.Y.Add(v3(0, 0, 0.1)), 0.012, 0.008, dk)
			}
		}
		if face == 0 {
			m.BevelBox(Frame{fr.P(0, 0.09, 0.4), fr.X, fr.Y, fr.Z}, 0.36, 0.06, 0.3, 0.025, dk, dk)
			m.BevelBox(Frame{fr.P(0, 0.12, 0.38), fr.X, fr.Y, fr.Z}, 0.3, 0.03, 0.26, 0.01, hhlUSteel.Scale(0.8), hhlUSteel)
			m.Groove(fr.P(0, 0.151, 0.13), fr.P(0, 0.151, 0.63), fr.Y, 0.012, hexc(0x202020))
			hhlHazard(m, fr, -0.3, 0.3, 0.12, 0.2, 0.152, 10)
			m.GlowDot(hhlUAmber, fr.P(-0.25, 0.155, 0.7), 0.025)
			m.GlowDot(hhlUAmber, fr.P(0.25, 0.155, 0.7), 0.025)
			m.SetMat(MatFerro)
			m.Extrude(Frame{fr.O, fr.Y, fr.X.Mul(-1), fr.Z}, [][2]float64{{0.05, 0.0}, {0.55, 0.0}, {0.05, 0.1}}, -0.32, 0.32, 0.01, conc.Scale(0.9), conc)
			m.SetMat(MatPaint)
		} else {
			hhlUEagle(m, Frame{wp(0, H*0.55).Add(fr.Y.Mul(0.006)), fr.X, fr.Y.Mul(-1), fr.Z}, 0.32, hexc(0xd8d4c0))
			m.SetMat(MatFlat)
			for i := 0; i < 4; i++ {
				x := -wl + 0.05 + float64(i)*(2*wl-0.1)/3.0
				if math.Abs(x) < 0.3 {
					continue
				}
				m.Glow(hhlUAmber, wp(x-0.05, 0.5), wp(x+0.05, 0.5), wp(x+0.05, 0.64), wp(x-0.05, 0.64))
			}
			m.SetMat(MatPaint)
		}
	}
	th := 0.42 + 0.14*float64(age)
	tw := bw * 0.46
	tf := W.At(cx-bw*0.08, cy-bw*0.08, roofZ+0.05)
	m.LoftF(tf.Pitch(math.Pi/2), []float64{0, th * 0.7, th * 0.7, th}, [][][2]float64{secOctC(tw, tw, tw*0.22), secOctC(tw*0.92, tw*0.92, tw*0.2), secOctC(tw*1.12, tw*1.12, tw*0.24), secOctC(tw*1.12, tw*1.12, tw*0.24)}, paint, false)
	m.SetMat(MatMetal)
	glass := secOctC(tw*1.04, tw*1.04, tw*0.23)
	gtop := secOctC(tw*1.12, tw*1.12, tw*0.24)
	for j := range glass {
		k := (j + 1) % len(glass)
		a0, b0 := glass[j], glass[k]
		a1, b1 := gtop[j], gtop[k]
		m.Face(hhlUGlass, tf.P(a0[1], a0[0], th*0.72), tf.P(b0[1], b0[0], th*0.72), tf.P(b1[1], b1[0], th*0.93), tf.P(a1[1], a1[0], th*0.93))
	}
	m.SetMat(MatFlat)
	for _, q := range [][2]float64{{1, 0}, {0, 1}} {
		p := tf.P(q[0]*tw*0.535, q[1]*tw*0.535, th*0.82)
		m.Glow(hhlUAmber.Scale(0.9), p.Add(v3(-q[1]*0.08, -q[0]*0.08, -0.015)), p.Add(v3(q[1]*0.08, q[0]*0.08, -0.015)), p.Add(v3(q[1]*0.08, q[0]*0.08, 0.015)), p.Add(v3(-q[1]*0.08, -q[0]*0.08, 0.015)))
	}
	m.SetMat(MatPaint)
	m.ExtrudeZ(tf.At(0, 0, th), secOctC(tw*1.18, tw*1.18, tw*0.25), 0, 0.04, 0.012, dk, paint)
	m.SetMat(MatMetal)
	tt := tf.At(0, 0, th+0.04)
	dp := tt.P(-tw*0.2, tw*0.2, 0.12)
	m.Tube(tt.P(-tw*0.2, tw*0.2, 0), dp, 0.02, 8, hhlUGun)
	m.LatheAxis(dp, v3(0.55, 0.45, 0.7).Norm(), 0.08, [][2]float64{{0, 0.015}, {0.35, 0.1}, {1, 0.16}}, 16, hexc(0xb8bcb4), true)
	m.Tube(dp, dp.Add(v3(0.55, 0.45, 0.7).Norm().Mul(0.14)), 0.006, 4, hhlUGun)
	for i, h := range []float64{0.55 + 0.12*float64(age), 0.35} {
		b := tt.P(tw*0.25, -tw*0.2+float64(i)*tw*0.18, 0)
		m.Tube(b, b.Add(v3(0, 0, h)), 0.008, 5, hhlUGun)
		m.Tube(b.Add(v3(-0.05, 0, h*0.6)), b.Add(v3(0.05, 0, h*0.6)), 0.005, 4, hhlUGun)
		m.GlowDot(hexc(0xff3020), b.Add(v3(0, 0, h+0.01)), 0.018)
	}
	pz := 0.55 + 0.1*float64(age)
	pp := v3(cx-s*0.27, cy+s*0.2, 0)
	if age >= 1 {
		pp = v3(cx-s*0.25, cy+s*0.25, 0)
	}
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.BevelBox(W.At(pp.X+q[0]*0.22, pp.Y+q[1]*0.22, pz/2), 0.035, 0.035, pz/2, 0.01, hhlUGun, hhlUGunL)
	}
	m.SetMat(MatPaint)
	pad := W.At(pp.X, pp.Y, pz)
	m.ExtrudeZ(pad, secOctC(0.7, 0.7, 0.16), 0, 0.05, 0.015, dk, hexc(0x5a5e58))
	m.SetMat(MatFlat)
	hz := pz + 0.0505
	white := hexc(0xe0dccc)
	m.Face(white, pad.P(-0.12, -0.13, 0.0505), pad.P(-0.07, -0.13, 0.0505), pad.P(-0.07, 0.13, 0.0505), pad.P(-0.12, 0.13, 0.0505))
	m.Face(white, pad.P(0.07, -0.13, 0.0505), pad.P(0.12, -0.13, 0.0505), pad.P(0.12, 0.13, 0.0505), pad.P(0.07, 0.13, 0.0505))
	m.Face(white, pad.P(-0.07, -0.025, 0.0505), pad.P(0.07, -0.025, 0.0505), pad.P(0.07, 0.025, 0.0505), pad.P(-0.07, 0.025, 0.0505))
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		m.GlowDot(hhlUAmber, v3(pp.X+math.Cos(a)*0.3, pp.Y+math.Sin(a)*0.3, hz+0.01), 0.018)
	}
	m.SetMat(MatPaint)
	m.SetMat(MatMetal)
	for i := 0; i < 2+min(age, 2); i++ {
		p := v3(cx+s*0.36-float64(i)*0.13, cy-s*0.38, 0.1)
		m.LatheAxis(p, v3(0, 0, 1), 0.18, [][2]float64{{0, 0.055}, {0.1, 0.06}, {0.9, 0.06}, {1, 0.05}}, 10, []RGB{hexc(0x8a8f72), hexc(0x6a7056), hexc(0x9a7a3a), hexc(0x6a7056)}[i%4], true)
	}
	m.SetMat(MatPaint)
	for i, q := range [][3]float64{{0.38, 0.34, 0}, {0.38, 0.22, 0}, {0.38, 0.28, 1}} {
		_ = i
		m.BevelBox(W.At(cx+s*q[0], cy+s*q[1], 0.16+q[2]*0.12), 0.07, 0.055, 0.06, 0.012, hhlUOliveD, hhlUOlive)
	}
	m.SetMat(MatMetal)
	fp := v3(cx+half*0.75, cy+half*0.75, roofZ+0.05)
	m.Tube(fp, fp.Add(v3(0, 0, 0.5)), 0.008, 5, hhlUGun)
	m.SetMat(MatCloth)
	m.Face(pc, fp.Add(v3(0, 0, 0.49)), fp.Add(v3(0.12, -0.14, 0.47)), fp.Add(v3(0.12, -0.14, 0.36)), fp.Add(v3(0, 0, 0.36)))
	m.SetMat(MatPaint)
	for _, q := range [][2]float64{{0.22, -0.22}, {0.25, 0.05}} {
		p := W.At(cx+bw*q[0], cy+bw*q[1], roofZ+0.05)
		m.BevelBox(p.At(0, 0, 0.05), 0.08, 0.08, 0.05, 0.015, dk, lt)
		m.SetMat(MatGrate)
		m.Face(hexc(0x2a2c28), p.P(-0.06, -0.06, 0.1005), p.P(0.06, -0.06, 0.1005), p.P(0.06, 0.06, 0.1005), p.P(-0.06, 0.06, 0.1005))
		m.SetMat(MatPaint)
	}
	if age >= 2 {
		for _, q := range [][3]float64{{0.42, -0.42, -0.8}, {0.42, 0.42, 0.8}} {
			hhlUSocket(m, v3(cx+s*q[0]*0.95, cy+s*q[1]*0.95, 0.0), q[2], c)
		}
	}
	if age >= 3 {
		hhlUSocket(m, v3(cx-s*0.42*0.95, cy-s*0.42*0.95, 0), math.Pi+0.8, c)
	}
}

func hhlUBarracks(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	age := c.Age
	W := WorldFrame()
	paint, dk, lt := c.Main, c.Main.Scale(0.72), c.Main.Scale(1.15)
	pc := c.PC
	cx, cy := s/2, s/2
	m.SetMat(MatFerro)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.94, s*0.8, s*0.08), 0, 0.07, 0.02, hhlUConc.Scale(0.95), hhlUConc)
	ln := s * (0.7 + 0.03*float64(age))
	wd := s * 0.46
	h := 0.62 + 0.06*float64(age)
	sec := [][2]float64{{-wd / 2, 0.07}, {wd / 2, 0.07}, {wd/2 - 0.06, h}, {0.05, h + 0.12}, {-0.05, h + 0.12}, {-wd/2 + 0.06, h}}
	bf := Frame{v3(cx-ln/2, cy, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	_ = bf
	m.SetMat(MatPaint)
	body := Frame{v3(cx, cy, 0), v3(0, 1, 0), v3(1, 0, 0).Mul(-1), v3(0, 0, 1)}
	m.Extrude(body, sec, -ln/2, ln/2, 0.025, paint, lt)
	for i := 0; i < 3; i++ {
		x := cx - ln*0.3 + float64(i)*ln*0.3
		m.BevelBox(W.At(x, cy, h+0.15), 0.07, 0.1, 0.035, 0.012, dk, lt)
		m.SetMat(MatGrate)
		m.Face(hexc(0x2a2c28), v3(x-0.055, cy-0.08, h+0.186), v3(x+0.055, cy-0.08, h+0.186), v3(x+0.055, cy+0.08, h+0.186), v3(x-0.055, cy+0.08, h+0.186))
		m.SetMat(MatPaint)
	}
	fx := cx + ln/2
	fr := Frame{v3(fx, cy, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	m.BevelBox(fr.At(0, 0.02, 0.34), wd*0.36, 0.03, 0.27, 0.015, dk, dk)
	m.SetMat(MatMetal)
	m.BevelBox(fr.At(0, 0.035, 0.32), wd*0.3, 0.02, 0.24, 0.006, hhlUSteel.Scale(0.75), hhlUSteel)
	for i := 0; i < 7; i++ {
		z := 0.12 + float64(i)*0.065
		m.Groove(fr.P(-wd*0.29, 0.056, z), fr.P(wd*0.29, 0.056, z), fr.Y, 0.008, hexc(0x3a3c3a))
	}
	hhlHazard(m, fr, -wd*0.36, wd*0.36, 0.6, 0.66, 0.05, 10)
	m.GlowDot(hhlUAmber, fr.P(-wd*0.3, 0.06, 0.7), 0.022)
	m.GlowDot(hhlUAmber, fr.P(wd*0.3, 0.06, 0.7), 0.022)
	hhlUEagle(m, Frame{fr.P(0, 0.002, h-0.02), fr.X, fr.Y.Mul(-1), fr.Z}, 0.16, hexc(0xd8d4c0))
	m.SetMat(MatPaint)
	sy := cy + wd/2
	lean := 0.06 / (h - 0.07)
	sp := func(x, z float64) V3 {
		return v3(x, sy-(z-0.07)*lean+0.004, z)
	}
	m.SetMat(MatFlat)
	for i := 0; i < 5; i++ {
		x := cx - ln*0.4 + float64(i)*ln*0.2
		if i == 2 {
			continue
		}
		m.Glow(hhlUAmber, sp(x-0.07, 0.38), sp(x+0.07, 0.38), sp(x+0.07, 0.48), sp(x-0.07, 0.48))
	}
	m.SetMat(MatPaint)
	for i := 0; i <= 4; i++ {
		x := cx - ln/2 + 0.05 + float64(i)*(ln-0.1)/4
		m.Groove(sp(x, 0.1), sp(x, h-0.04), v3(0, 1, lean), 0.012, dk)
	}
	m.Groove(sp(cx-ln/2+0.03, 0.3), sp(cx+ln/2-0.03, 0.3), v3(0, 1, lean), 0.012, dk)
	dp := sp(cx, 0.07)
	m.BevelBox(W.At(dp.X, dp.Y+0.02, 0.28), 0.11, 0.03, 0.2, 0.012, dk, dk)
	m.BevelBox(W.At(dp.X, dp.Y+0.035, 0.26), 0.085, 0.015, 0.17, 0.006, hhlUSteel.Scale(0.75), hhlUSteel)
	m.SetMat(MatFerro)
	for i := 0; i < 2; i++ {
		m.BevelBox(W.At(dp.X, dp.Y+0.1+float64(i)*0.05, 0.1-float64(i)*0.03), 0.13, 0.04, 0.03-float64(i)*0.005, 0.006, hhlUConc, hhlUConc.Scale(1.05))
	}
	m.SetMat(MatPaint)
	m.SetMat(MatMetal)
	ap := v3(cx-ln*0.38, cy-wd*0.2, h+0.05)
	m.Tube(ap, ap.Add(v3(0, 0, 0.45+0.1*float64(age))), 0.007, 5, hhlUGun)
	m.GlowDot(hexc(0xff3020), ap.Add(v3(0, 0, 0.46+0.1*float64(age))), 0.016)
	fp := v3(fx+0.12, cy+wd*0.55, 0.07)
	m.Tube(fp, fp.Add(v3(0, 0, 0.75)), 0.008, 5, hhlUGun)
	m.SetMat(MatCloth)
	m.Face(pc, fp.Add(v3(0, 0, 0.74)), fp.Add(v3(-0.1, 0.12, 0.72)), fp.Add(v3(-0.1, 0.12, 0.6)), fp.Add(v3(0, 0, 0.6)))
	m.SetMat(MatPaint)
	m.Face(pc, fr.P(-wd/2+0.06, 0.003, h-0.06), fr.P(wd/2-0.06, 0.003, h-0.06), fr.P(wd/2-0.06, 0.003, h-0.01), fr.P(-wd/2+0.06, 0.003, h-0.01))
	for _, d := range []float64{-1, 1} {
		for r := 0; r < 2; r++ {
			for i := 0; i < 3; i++ {
				p := v3(fx+0.22, cy+d*(wd*0.25+float64(i)*0.09+float64(r%2)*0.045), 0.09+float64(r)*0.04)
				m.SetMat(MatCloth)
				m.BevelBox(W.At(p.X, p.Y, p.Z), 0.032, 0.042, 0.02, 0.014, hexc(0x8a7c58), hexc(0x9a8c66))
			}
		}
	}
	if age >= 2 {
		m.SetMat(MatPaint)
		for i, q := range [][3]float64{{-0.4, -0.38, 0}, {-0.28, -0.38, 0}, {-0.34, -0.38, 1}} {
			_ = i
			m.BevelBox(W.At(cx+s*q[0], cy+s*q[1], 0.13+q[2]*0.11), 0.055, 0.05, 0.055, 0.01, hhlUOliveD, hhlUOlive)
		}
	}
}

var (
	hs1Gun   = hexc(0x2c2e32)
	hs1Black = hexc(0x141518)
	hs1Lamp  = hexc(0xfff0c8)
	hs1Warn  = hexc(0xff3020)
)

func hs1Rivets(m *Mesh, a, b, n V3, sp, r float64, c RGB) {
	l := b.Sub(a).Len()
	k := int(l / sp)
	for i := 0; i <= k; i++ {
		m.Stud(lerp3(a, b, float64(i)/math.Max(1, float64(k))), n, r, r*0.7, c)
	}
}

func hs1VF(x, y, z float64) Frame {
	return Frame{v3(x, y, z), v3(0, 0, 1), v3(0, 1, 0), v3(1, 0, 0)}
}

func hs1Sec(wy, dx, ch, ox float64) [][2]float64 {
	s := secOctC(wy, dx, ch)
	for i := range s {
		s[i][1] += ox
	}
	return s
}

func hs1SecZ(w, h, ch, zc float64) [][2]float64 {
	s := secOctC(w, h, ch)
	for i := range s {
		s[i][1] += zc
	}
	return s
}

func hs1Slab(m *Mesh, cx, cy, z0, z1, wy0, dx0, wy1, dx1, ch float64, col RGB) {
	m.LoftF(hs1VF(cx, cy, z0), []float64{0, z1 - z0}, [][][2]float64{hs1Sec(wy0, dx0, ch, 0), hs1Sec(wy1, dx1, ch, 0)}, col, true)
}

func hs1Wall(p, n V3, lean float64) Frame {
	n = v3(n.X, n.Y, 0).Norm()
	along := v3(-n.Y, n.X, 0)
	up := n.Mul(-lean).Add(v3(0, 0, 1)).Norm()
	out := n.Add(v3(0, 0, lean)).Norm()
	return Frame{p, along, out, up}
}

func hs1Disc(m *Mesh, f Frame, o, r, t float64, n int, col RGB) {
	m.LatheAxis(f.O.Add(f.Y.Mul(o)), f.Y, t, [][2]float64{{0, r}, {1, r}}, n, col, true)
}

func hs1Flag(m *Mesh, p V3, h float64, pc RGB) {
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), 0.014, 6, hexc(0x5a5c60))
	m.Stud(p.Add(v3(0, 0, h)), v3(0, 0, 1), 0.02, 0.02, hexc(0x8a8c90))
	m.SetMat(MatCloth)
	m.Face(pc, p.Add(v3(0, 0, h-0.02)), p.Add(v3(0.2, -0.2, h-0.04)), p.Add(v3(0.2, -0.2, h-0.2)), p.Add(v3(0, 0, h-0.2)))
	m.SetMat(MatPaint)
}

func hs1Mast(m *Mesh, p V3, h float64, col RGB) {
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), 0.012, 5, col)
	m.Tube(p.Add(v3(0, 0, h*0.6)), p.Add(v3(0, 0, h*0.62)), 0.03, 6, col)
	m.GlowDot(hs1Warn, p.Add(v3(0, 0, h+0.015)), 0.022)
	m.SetMat(MatPaint)
}

func hs1Crates(m *Mesh, p V3, col RGB) {
	m.SetMat(MatPaint)
	m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z+0.07), 0.09, 0.07, 0.07, 0.012, col.Scale(0.9), col)
	m.BevelBox(WorldFrame().At(p.X+0.03, p.Y-0.02, p.Z+0.19).Yaw(0.4), 0.06, 0.05, 0.05, 0.01, col.Scale(0.85), col.Scale(0.95))
	m.BevelBox(WorldFrame().At(p.X-0.05, p.Y+0.13, p.Z+0.05), 0.05, 0.05, 0.05, 0.01, col.Scale(0.8), col.Scale(0.9))
}

func hs1Sub(m *Mesh, draw func(s *Mesh), tf func(V3) V3) {
	s := NewMesh()
	s.ZBuf = true
	s.SetMat(MatPaint)
	draw(s)
	s.Transform(tf)
	m.Append(s)
	m.Begin(1)
}

func hs1ImpCog(m *Mesh, f Frame, r float64) {
	dk, lt := hexc(0x1a1b1e), hexc(0xb4b8be)
	m.SetMat(MatPaint)
	hs1Disc(m, f, 0, r, 0.012, 18, dk)
	hs1Disc(m, f, 0.012, r*0.8, 0.006, 18, lt)
	hs1Disc(m, f, 0.018, r*0.62, 0.006, 18, dk)
	hs1Disc(m, f, 0.024, r*0.2, 0.006, 12, lt)
	for k := 0; k < 6; k++ {
		a := float64(k)*math.Pi/3 + math.Pi/6
		dir := f.X.Mul(math.Cos(a)).Add(f.Z.Mul(math.Sin(a)))
		ctr := f.O.Add(f.Y.Mul(0.027)).Add(dir.Mul(r * 0.42))
		m.BevelBox(Frame{ctr, dir, f.Y, dir.Cross(f.Y)}, r*0.22, 0.004, r*0.06, 0.002, lt, lt)
	}
}

func hs1EmpBanner(m *Mesh, f Frame, a, z1, w, h float64, pc RGB) {
	m.SetMat(MatCloth)
	o := 0.012
	m.Face(pc, f.P(a-w/2, o, z1), f.P(a+w/2, o, z1), f.P(a+w/2, o, z1-h), f.P(a, o, z1-h-w*0.4), f.P(a-w/2, o, z1-h))
	m.Face(hexc(0x1a1b1e), f.P(a-w/2, o+0.002, z1-0.02), f.P(a+w/2, o+0.002, z1-0.02), f.P(a+w/2, o+0.002, z1-0.06), f.P(a-w/2, o+0.002, z1-0.06))
	m.SetMat(MatPaint)
	hs1Disc(m, Frame{f.P(a, o, z1-h*0.45), f.X, f.Y, f.Z}, 0.002, w*0.3, 0.004, 12, hexc(0x1a1b1e))
	hs1Disc(m, Frame{f.P(a, o, z1-h*0.45), f.X, f.Y, f.Z}, 0.006, w*0.2, 0.003, 12, hexc(0xb4b8be))
}

func hs1Starbird(m *Mesh, f Frame, r float64, col, fg RGB) {
	m.SetMat(MatPaint)
	hs1Disc(m, f, 0, r, 0.01, 18, col)
	o := 0.0115
	P := func(a, b float64) V3 {
		return f.O.Add(f.X.Mul(a * r)).Add(f.Y.Mul(o)).Add(f.Z.Mul(b * r))
	}
	m.Face(fg, P(0, 0.82), P(0.1, -0.1), P(0, -0.62), P(-0.1, -0.1))
	for _, d := range []float64{-1, 1} {
		m.Face(fg, P(d*0.08, -0.6), P(d*0.42, -0.3), P(d*0.66, 0.1), P(d*0.62, 0.55), P(d*0.5, 0.2), P(d*0.3, -0.12), P(d*0.06, -0.38))
	}
}

func hs1Quonset(m *Mesh, x0, x1, cy, z0, R, hw float64, col, cap RGB) {
	f := Frame{v3(0, cy, z0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	prof := [][2]float64{{R, 0}}
	for i := 0; i <= 12; i++ {
		a := float64(i) / 12 * math.Pi
		prof = append(prof, [2]float64{math.Cos(a) * R, hw + math.Sin(a)*R})
	}
	prof = append(prof, [2]float64{-R, 0})
	m.Extrude(f, prof, x0, x1, 0.02, col, cap)
}

func hs1QRibs(m *Mesh, xs []float64, cy, z0, R, hw float64, col RGB) {
	f := Frame{v3(0, cy, z0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	for _, x := range xs {
		var prof [][2]float64
		for i := 0; i <= 12; i++ {
			a := float64(i) / 12 * math.Pi
			prof = append(prof, [2]float64{math.Cos(a) * (R + 0.03), hw + math.Sin(a)*(R+0.03)})
		}
		prof = append(prof, [2]float64{-R - 0.03, 0}, [2]float64{-R + 0.005, 0})
		for i := 12; i >= 0; i-- {
			a := float64(i) / 12 * math.Pi
			prof = append(prof, [2]float64{math.Cos(a) * (R - 0.005), hw + math.Sin(a)*(R-0.005)})
		}
		prof = append(prof, [2]float64{R - 0.005, 0}, [2]float64{R + 0.03, 0})
		m.Extrude(f, prof, x-0.025, x+0.025, 0.006, col, col)
	}
}

func hs1ArchDoor(m *Mesh, f Frame, a, hw, h float64, frame, door RGB) {
	arch := func(w, hh, o float64) []V3 {
		pts := []V3{f.P(a-w, o, 0), f.P(a+w, o, 0)}
		zc := math.Max(hh-w, 0)
		for i := 0; i <= 8; i++ {
			an := math.Pi * float64(i) / 8
			pts = append(pts, f.P(a+math.Cos(an)*w, o, zc+math.Sin(an)*w))
		}
		return pts
	}
	m.SetMat(MatPaint)
	m.Face(frame, arch(hw+0.05, h+0.05, 0.006)...)
	m.SetMat(MatFlat)
	m.Face(door, arch(hw, h, 0.012)...)
	m.SetMat(MatPaint)
}
