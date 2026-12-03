package main

import (
	"math"
)

func xsbBld2(m *Mesh, k BKind, c *SFBCtx, st *xsbSt) bool {
	switch k {
	case BDock:
		xsbShipyard(m, c, st)
	case BMarket:
		xsbSpaceport(m, c, st)
	case BAirbase:
		xsbAirbase(m, c, st)
	case BCastle:
		xsbFortress(m, c, st)
	case BMonastery:
		switch st.F {
		case 0:
			xsbMassassi(m, c, st)
		case 1:
			xsbNRTemple(m, c, st)
		default:
			xsbAhchTo(m, c, st)
		}
	case BWonder:
		if st.F == 2 {
			xsbTakodana(m, c, st)
		} else {
			xsbMonument(m, c, st)
		}
	case BWall, BGate:
		return xsbWallGate(m, k, c, st)
	default:
		return false
	}
	return true
}

func xsbCtrlTower(m *Mesh, st *xsbSt, p V3, h float64, pc RGB) {
	W := xsbW()
	switch st.F {
	case 0:
		m.SetMat(MatCut)
		m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, 0.24}, {0.15, 0.2}, {1, 0.15}}, 14, st.Base, true)
		m.SetMat(MatPaint)
		m.LatheAxis(p.Add(v3(0, 0, h*0.5)), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.18}, {1, 0.18}}, 14, st.Band, false)
	case 1:
		m.SetMat(MatPaint)
		m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, 0.22}, {0.1, 0.15}, {1, 0.11}}, 14, st.Wall, true)
		for _, t := range []float64{0.35, 0.7} {
			m.LatheAxis(p.Add(v3(0, 0, h*t)), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.15 - 0.04*t}, {1, 0.15 - 0.04*t}}, 14, st.Band, false)
		}
	default:
		xsbLattice(m, st, p, 0.2, 0.1, h, hexc(0x4a4a40))
	}
	cp := p.Add(v3(0, 0, h))
	m.SetMat(MatPaint)
	col := ternRGB(st.F == 2, st.Wall2, st.Wall)
	m.LatheAxis(cp, v3(0, 0, 1), 0.28, [][2]float64{{0, 0.12}, {0.25, 0.25}, {0.8, 0.25}, {1, 0.18}}, 8, col, true)
	m.SetMat(MatGlass)
	m.LatheAxis(cp.Add(v3(0, 0, 0.1)), v3(0, 0, 1), 0.1, [][2]float64{{0, 0.252}, {1, 0.252}}, 8, ternRGB(st.F == 1, st.Glas, st.Win.Scale(0.6)), false)
	m.SetMat(MatPaint)
	m.LatheAxis(cp.Add(v3(0, 0, 0.05)), v3(0, 0, 1), 0.03, [][2]float64{{0, 0.253}, {1, 0.253}}, 8, ternRGB(st.F == 1, st.Band, pc), false)
	rp := cp.Add(v3(0, 0, 0.28))
	m.SetMat(MatMetal)
	m.Tube(rp, rp.Add(v3(0, 0, 0.12)), 0.015, 6, st.Metal)
	m.BevelBox(W.At(rp.X, rp.Y, rp.Z+0.13).Yaw(0.9), 0.03, 0.2, 0.03, 0.01, st.Metal, st.Metal.Scale(1.2))
	m.SetMat(MatPaint)
	m.GlowDot(hs1Warn, rp.Add(v3(0, 0, 0.18)), 0.025)
}

func xsbFreighter(m *Mesh, p V3, d, yaw float64, pc RGB) {
	f := xsbW().At(p.X, p.Y, p.Z).Yaw(yaw)
	hull := hexc(0xcfccc4)
	r := d / 2
	m.SetMat(MatPaint)
	m.LatheAxis(f.P(0, 0, 0.02*d), f.Z, 0.16*d, [][2]float64{{0, r * 0.6}, {0.25, r * 0.97}, {0.5, r}, {0.75, r * 0.95}, {1, r * 0.55}}, 24, hull, true)
	for _, s := range []float64{-1, 1} {
		m.Extrude(Frame{f.P(0, s*0.12*d, 0.1*d), f.X, f.Z.Mul(-1), f.Y}, [][2]float64{{0.3 * d, -0.05 * d}, {0.72 * d, -0.06 * d}, {0.72 * d, 0.03 * d}, {0.3 * d, 0.06 * d}}, -0.012*d, 0.012*d, 0.004, hull.Scale(0.95), hull)
		m.BevelBox(f.At(0.5*d, s*0.12*d, 0.1*d), 0.21*d, 0.07*d, 0.035*d, 0.01*d, hull.Scale(0.95), hull)
	}
	cf := FrameAlong(f.P(0.05*d, -0.45*d, 0.1*d), f.P(0.5*d, -0.55*d, 0.1*d), f.Z)
	m.LatheAxis(cf.O, cf.X, 0.42*d, [][2]float64{{0, 0.06 * d}, {0.8, 0.06 * d}, {1, 0.04 * d}}, 12, hull, true)
	m.SetMat(MatGlass)
	m.Sphere(cf.P(0.42*d, 0, 0).X, cf.P(0.42*d, 0, 0).Y, cf.P(0.42*d, 0, 0).Z, 0.045*d, 10, hexc(0x2a3440))
	m.SetMat(MatPaint)
	m.LatheAxis(f.P(0.05*d, -0.12*d, 0.18*d), v3(0.2, -0.2, 1).Norm(), 0.03*d, [][2]float64{{0, 0.01}, {1, 0.1 * d}}, 12, hexc(0xe0ded8), true)
	m.LatheAxis(f.P(-0.05*d, 0.05*d, 0.18*d), f.Z, 0.05*d, [][2]float64{{0, 0.08 * d}, {1, 0.05 * d}}, 12, hexc(0x8a8a88), true)
	for i := 0; i < 7; i++ {
		a := math.Pi*0.75 + float64(i)/6*math.Pi*0.5
		q := f.P(math.Cos(a)*r*0.98, math.Sin(a)*r*0.98, 0.1*d)
		m.GlowDot(hexc(0x90d8ff), q, 0.035*d)
	}
	m.Face(pc, f.P(-0.1*d, 0.2*d, 0.181*d), f.P(0.2*d, 0.2*d, 0.181*d), f.P(0.2*d, 0.3*d, 0.17*d), f.P(-0.1*d, 0.3*d, 0.17*d))
	m.SetMat(MatMetal)
	for _, a := range []float64{0.6, 2.6, 4.4} {
		q := f.P(math.Cos(a)*r*0.5, math.Sin(a)*r*0.5, 0.03*d)
		m.Tube(q, v3(q.X, q.Y, p.Z), 0.012*d, 4, hexc(0x5a5a5a))
	}
	m.SetMat(MatPaint)
}

func xsbShipyard(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	W := xsbW()
	deck := ternRGB(st.F == 1, hexc(0xc4c6c8), ternRGB(st.F == 0, hexc(0xa89470), hexc(0x6a6650)))
	m.SetMat(ternMat(st.F == 2, MatGrate, MatCut))
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.96, s*0.96, s*0.12), -0.06, 0.1, 0.02, deck.Scale(0.85), deck)
	m.SetMat(MatPaint)
	sy := cy - 0.04*s
	m.SetMat(MatGlass)
	m.Face(hexc(0x24404c), v3(cx-0.4*s, sy-0.2*s, 0.102), v3(cx+0.48*s, sy-0.2*s, 0.102), v3(cx+0.48*s, sy+0.2*s, 0.102), v3(cx-0.4*s, sy+0.2*s, 0.102))
	m.SetMat(MatPaint)
	hc := ternRGB(st.F == 1, st.Wall, ternRGB(st.F == 0, hexc(0xc8b890), hexc(0x8a8a72)))
	hf := xsbW().At(cx-0.05*s, sy, 0.12)
	m.LoftF(hf, []float64{-0.3 * s, -0.1 * s, 0.15 * s, 0.32 * s}, [][][2]float64{hs1SecZ(0.18*s, 0.12, 0.04, 0.05), hs1SecZ(0.24*s, 0.16, 0.05, 0.07), hs1SecZ(0.22*s, 0.15, 0.05, 0.07), hs1SecZ(0.06*s, 0.1, 0.02, 0.06)}, hc, true)
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		x := cx + 0.12*s + float64(i)*0.07*s
		m.Torus(v3(x, sy, 0.22), v3(1, 0, 0), 0.1, 0.01, 10, 4, st.Metal.Scale(0.7))
	}
	m.SetMat(MatPaint)
	xsbQuonset(m, st, cx-0.46*s, cx+0.02*s, sy, 0.1, 0.24*s+0.02*age)
	xsbCrane(m, st, v3(cx+0.25*s, sy+0.3*s, 0.1), 0.85+0.1*age, 0.6, -1.9)
	if c.Age >= 1 {
		xsbCrane(m, st, v3(cx+0.3*s, sy-0.32*s, 0.1), 0.7+0.1*age, 0.5, 2.0)
	}
	for i := 0; i < 4; i++ {
		y := cy - 0.38*s + float64(i)*0.25*s
		m.SetMat(MatMetal)
		m.LatheAxis(v3(cx+0.45*s, y, 0.1), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.035}, {0.7, 0.03}, {0.8, 0.045}, {1, 0.04}}, 8, hexc(0x3a3a38), true)
		m.SetMat(MatPaint)
	}
	xsbLamp(m, st, v3(cx+0.42*s, cy+0.42*s, 0.1), 0.4)
	xsbLamp(m, st, v3(cx-0.42*s, cy+0.42*s, 0.1), 0.4)
	hs1Crates(m, v3(cx-0.2*s, cy+0.36*s, 0.1), ternRGB(st.F == 2, hexc(0x5a5a3a), hexc(0x8a7458)))
	_, fy := xsbFaces(cx-0.22*s, sy, 0.1, 0.24*s, 0.24*s)
	xsbEmblem(m, st, fy.At(0, 0.06, 0.32), 0.1, c.PC)
}

func xsbSpaceport(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	z0 := xsbGround(m, c, st, 0.96)
	pp := v3(cx+0.12*s, cy+0.1*s, z0)
	xsbPad(m, st, pp, 0.33*s, c.PC)
	xsbFreighter(m, pp.Add(v3(0, 0, 0.16)), 0.42*s, 0.5, c.PC)
	bx, by := cx-0.3*s, cy-0.2*s
	xsbBerm(m, st, bx, by, z0, 0.15*s, 0.22*s, 0.5, 81)
	top := xsbBlock(m, st, bx, by, z0, 0.15*s, 0.22*s, 0.5+0.05*age)
	ff, fy := xsbFaces(bx, by, z0, 0.15*s, 0.22*s)
	xsbDoor(m, st, ff, 0, 0.14, 0.32)
	xsbWin(m, st, fy, 0, 0.3, 0.12, 0.05)
	xsbEmblem(m, st, ff.At(0.18*s, 0.004, 0.35), 0.09, c.PC)
	xsbDish(m, st, v3(bx, by-0.1*s, top-0.04), 0.12, 0.16, v3(0.4, 0.6, 0.7))
	xsbCtrlTower(m, st, v3(cx+0.32*s, cy-0.33*s, z0), 1.2+0.15*age, c.PC)
	cc := []RGB{hexc(0x8a6a4a), hexc(0x5a6a7a), st.Band, hexc(0x6a7050)}
	for i := 0; i < 3+min(c.Age, 2); i++ {
		x := cx - 0.36*s + float64(i%3)*0.17
		y := cy + 0.38*s
		z := z0 + float64(i/3)*0.14
		xsbCargo(m, st, v3(x, y, z), 0.07, 0.11, 0.07, 0, cc[i%4])
	}
	xsbLamp(m, st, v3(cx+0.46*s, cy+0.46*s, z0), 0.35)
	xsbLamp(m, st, v3(cx-0.1*s, cy+0.46*s, z0), 0.35)
}

func xsbAirbase(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	z0 := xsbGround(m, c, st, 0.96)
	hy := cy - 0.24*s
	R := 0.22*s + 0.02*age
	xsbQuonset(m, st, cx-0.46*s, cx+0.08*s, hy, z0, R)
	ff := xsbWallF(v3(cx+0.08*s, hy, z0), v3(1, 0, 0))
	xsbDoor(m, st, ff, 0, R*0.7, R*0.95)
	xsbEmblem(m, st, ff.At(0, 0.01, R*1.15), 0.1, c.PC)
	p1 := v3(cx+0.28*s, cy-0.18*s, z0)
	p2 := v3(cx+0.05*s, cy+0.26*s, z0)
	xsbPad(m, st, p1, 0.17*s, c.PC)
	xsbPad(m, st, p2, 0.21*s, c.PC)
	hull := hexc(0xe4e2dc)
	acc := ternRGB(st.F == 2, hexc(0xd9782a), hexc(0xc83a30))
	hs1Sub(m, func(sm *Mesh) {
		hs3XWing(sm, &SFCtx{PC: c.PC}, 1, st.F == 2, hull, c.PC, acc)
	}, func(q V3) V3 {
		q = q.Mul(0.36 * s)
		ca, sa := math.Cos(2.3), math.Sin(2.3)
		return v3(p2.X+q.X*ca-q.Y*sa, p2.Y+q.X*sa+q.Y*ca, p2.Z+0.1+q.Z)
	})
	if c.Age >= 2 {
		hs1Sub(m, func(sm *Mesh) {
			hs3XWing(sm, &SFCtx{PC: c.PC}, 1, st.F == 2, hull, c.PC, acc)
		}, func(q V3) V3 {
			q = q.Mul(0.3 * s)
			ca, sa := math.Cos(-2.6), math.Sin(-2.6)
			return v3(p1.X+q.X*ca-q.Y*sa, p1.Y+q.X*sa+q.Y*ca, p1.Z+0.1+q.Z)
		})
	}
	xsbCtrlTower(m, st, v3(cx-0.34*s, cy+0.3*s, z0), 1.0+0.15*age, c.PC)
	xsbTankH(m, st, v3(cx-0.15*s, cy+0.02*s, z0+0.15), 0.5, 0.12, v3(1, 0, 0))
	hs1Crates(m, v3(cx+0.42*s, cy+0.42*s, z0), ternRGB(st.F == 2, hexc(0x5a5a3a), hexc(0x8a7458)))
}

func xsbFortress(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	W := xsbW()
	z0 := xsbGround(m, c, st, 0.97)
	e := 0.4 * s
	exu := 0.55 + 0.06*age
	wallC := ternRGB(st.F == 0, st.Base, st.Wall)
	for i := 0; i < 4; i++ {
		a := float64(i) * math.Pi / 2
		n := v3(math.Cos(a), math.Sin(a), 0)
		f := xsbWallF(v3(cx, cy, z0).Add(n.Mul(e)), n)
		prof := [][2]float64{{-0.12, 0}, {0.12, 0}, {0.06, exu}, {-0.08, exu}}
		m.SetMat(ternMat(st.F == 0, MatCut, ternMat(st.F == 2, MatFerro, MatPaint)))
		if i == 0 {
			for _, d := range []float64{-1, 1} {
				m.Extrude(Frame{f.O, f.Y, f.X, f.Z}, prof, d*0.17*s, d*(e-0.1), 0.02, wallC, wallC.Scale(1.05))
			}
		} else {
			m.Extrude(Frame{f.O, f.Y, f.X, f.Z}, prof, -(e - 0.1), e-0.1, 0.02, wallC, wallC.Scale(1.05))
		}
		m.SetMat(MatPaint)
		if st.F != 2 {
			m.Extrude(Frame{f.O.Add(n.Mul(0.004)), f.Y, f.X, f.Z}, [][2]float64{{0.09, exu * 0.5}, {0.115, exu * 0.5}, {0.11, exu*0.5 + 0.06}, {0.085, exu*0.5 + 0.06}}, -(e - 0.1), e-0.1, 0.004, st.Band, st.Band)
		}
	}
	gf := xsbWallF(v3(cx+e, cy, z0), v3(1, 0, 0))
	for _, d := range []float64{-1, 1} {
		m.BevelBox(gf.At(d*0.2*s, 0, exu/2+0.12), 0.06*s, 0.15, exu/2+0.12, 0.03, wallC.Scale(0.95), wallC)
	}
	m.BevelBox(gf.At(0, 0, exu+0.12), 0.26*s, 0.13, 0.08, 0.02, wallC, wallC.Scale(1.05))
	xsbDoor(m, st, gf.At(0, 0.1, 0), 0, 0.14*s, exu+0.02)
	xsbEmblem(m, st, gf.At(0, 0.14, exu+0.12), 0.13, c.PC)
	if st.F == 2 {
		hs3Hill(m, cx-0.27*s, cy-0.12*s, 0.2*s, 0.3*s, z0+exu+0.45, st.Base2, st.Base.Scale(1.1), 91)
	}
	switch st.F {
	case 0:
		xsbQuonset(m, st, cx-0.28*s, cx+0.12*s, cy, z0, 0.26*s+0.02*age)
		xsbDish(m, st, v3(cx-0.1*s, cy-0.05*s, z0+0.08+0.26*s), 0.2, 0.28+0.04*age, v3(0.5, 0.5, 0.75))
		m.SetMat(MatCloth)
		xsbNet(m, cx-0.25*s, cy-0.28*s, z0+exu+0.02, 0.1*s, 0.08*s, 3)
	case 1:
		xsbBlock(m, st, cx-0.08*s, cy, z0, 0.2*s, 0.22*s, 0.6+0.05*age)
		tp := v3(cx-0.08*s, cy, z0)
		H := 1.9 + 0.2*age
		m.SetMat(MatPaint)
		m.LatheAxis(tp, v3(0, 0, 1), H, [][2]float64{{0, 0.42}, {0.4, 0.34}, {0.85, 0.28}, {1, 0.3}}, 16, st.Wall, true)
		for _, t := range []float64{0.45, 0.65, 0.92} {
			m.LatheAxis(tp.Add(v3(0, 0, H*t)), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.42 - 0.14*t + 0.008}, {1, 0.42 - 0.14*t + 0.008}}, 16, st.Band, false)
		}
		m.SetMat(MatGlass)
		m.LatheAxis(tp.Add(v3(0, 0, H*0.76)), v3(0, 0, 1), 0.1, [][2]float64{{0, 0.315}, {1, 0.31}}, 16, st.Glas, false)
		xsbGunHead(m, st, tp.Add(v3(0, 0, H)), 1.1, 1, c.PC)
	default:
		bx, by := cx-0.08*s, cy+0.02*s
		xsbBlock(m, st, bx, by, z0, 0.2*s, 0.2*s, 0.5+0.05*age)
		xsbDoor(m, st, xsbWallF(v3(bx+0.2*s, by, z0), v3(1, 0, 0)), 0, 0.14*s, 0.42)
		xsbDish(m, st, v3(cx-0.25*s, cy-0.2*s, z0+exu+0.3), 0.15, 0.25+0.03*age, v3(0.5, 0.5, 0.75))
		hs1Mast(m, v3(cx-0.05*s, cy-0.12*s, z0+0.6), 0.9, st.Metal)
	}
	for i, q := range [][2]float64{{1, 1}, {1, -1}, {-1, -1}, {-1, 1}} {
		tp := v3(cx+q[0]*e, cy+q[1]*e, z0)
		th := exu + 0.25 + 0.05*age
		m.SetMat(ternMat(st.F == 0, MatCut, ternMat(st.F == 2, MatFerro, MatPaint)))
		m.LatheAxis(tp, v3(0, 0, 1), th, [][2]float64{{0, 0.34}, {0.2, 0.3}, {1, 0.28}}, 16, wallC, true)
		m.SetMat(MatPaint)
		m.LatheAxis(tp.Add(v3(0, 0, th*0.6)), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.292}, {1, 0.29}}, 16, st.Band, false)
		xsbGunHead(m, st, tp.Add(v3(0, 0, th)), 0.85, 0, c.PC)
		if i == 0 {
			hs1Flag(m, tp.Add(v3(-0.2, -0.2, th)), 0.5, c.PC)
		}
	}
	_ = W
}

func xsbMassassi(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	W := xsbW()
	stone := hexc(0x8a8070)
	m.SetMat(MatGround)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.98, s*0.98, s*0.2), 0, 0.03, 0.01, hexc(0x5a6a38), hexc(0x6a7a40))
	z := 0.03
	tiers := 4
	th := 0.42 + 0.03*age
	for i := 0; i < tiers; i++ {
		hw := s * (0.44 - 0.085*float64(i))
		m.SetMat(MatStone)
		m.LoftF(W.At(cx, cy, z).Pitch(math.Pi/2), []float64{0, th}, [][][2]float64{secOctC(2*hw, 2*hw, 0.03), secOctC(2*hw-0.12, 2*hw-0.12, 0.03)}, stone.Scale(1-0.03*float64(i)), true)
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(2*hw-0.08, 2*hw-0.08, 0.02), z+th, z+th+0.04, 0.01, stone.Scale(0.9), stone.Scale(1.05))
		z += th + 0.04
	}
	m.SetMat(MatStone)
	m.BevelBox(W.At(cx, cy, z+0.22), 0.3, 0.38, 0.22, 0.03, stone.Scale(0.95), stone)
	m.BevelBox(W.At(cx, cy, z+0.47), 0.36, 0.44, 0.04, 0.015, stone.Scale(0.9), stone.Scale(1.05))
	m.SetMat(MatFlat)
	m.BevelBox(W.At(cx+0.3, cy, z+0.17), 0.012, 0.12, 0.15, 0.01, hexc(0x1a1612), hexc(0x1a1612))
	f0 := xsbWallF(v3(cx+s*0.44, cy, 0.03), v3(1, 0, 0))
	m.SetMat(MatFlat)
	m.Face(hexc(0x161410), f0.P(-0.42, 0.01, 0), f0.P(0.42, 0.01, 0), f0.P(0.42, 0.01, th*0.95), f0.P(-0.42, 0.01, th*0.95))
	m.SetMat(MatPaint)
	m.GlowDot(st.Win, f0.P(-0.3, 0.02, th*0.5), 0.04)
	m.GlowDot(st.Win, f0.P(0.3, 0.02, th*0.5), 0.04)
	m.SetMat(MatStone)
	for i := 0; i < 5; i++ {
		x := cx + s*0.36 - float64(i)*0.08
		zz := 0.03 + th + 0.04 + float64(i)*0.07
		m.BevelBox(W.At(x+0.15, cy+s*0.3, zz-0.03), 0.06, 0.14, 0.035, 0.008, stone.Scale(0.95), stone.Scale(1.05))
	}
	m.SetMat(MatLeaf)
	for i := 0; i < 9; i++ {
		a := float64(i) * 2.4
		t := i % tiers
		hw := s * (0.44 - 0.085*float64(t))
		zz := 0.03 + float64(t)*(th+0.04) + th*0.6
		x := cx + math.Cos(a)*hw*0.98
		y := cy + math.Sin(a)*hw*0.98
		m.Ellipsoid(v3(x, y, zz+0.08), v3(x, y, zz-0.12), 0.06, 6, hexc(0x3a6a2a))
	}
	m.SetMat(MatPaint)
	hs1Flag(m, v3(cx+0.25, cy+0.3, z+0.51), 0.45, c.PC)
	hs1Starbird(m, Frame{f0.P(0, 0.012, th+0.25), f0.X, f0.Y, f0.Z}, 0.16, c.PC, st.Fg)
	for i, q := range [][2]float64{{0.06, 0.08}, {0.94, 0.1}, {0.08, 0.92}, {0.92, 0.93}} {
		xsbTree(m, st, q[0]*s, q[1]*s, 0.03, 0.9+0.15*float64(i%2), i)
	}
}

func xsbNRTemple(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	W := xsbW()
	m.SetMat(MatCut)
	z := 0.0
	for i := 0; i < 3; i++ {
		hw := s * (0.48 - 0.05*float64(i))
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(2*hw, 2*hw, hw*0.25), z, z+0.08, 0.015, ternRGB(i == 0, st.Base2, st.Base), st.Base.Scale(1.06))
		z += 0.08
	}
	m.SetMat(MatPaint)
	bx, by := cx-0.06*s, cy
	hx, hy, h := 0.26*s, 0.22*s, 0.7+0.06*age
	plan := xsbRRect(hx, hy, 0.06, 2)
	m.ExtrudeZ(W.At(bx, by, 0), plan, z, z+h, 0.02, st.Wall, st.Wall)
	m.ExtrudeZ(W.At(bx, by, 0), polyInset(plan, -0.008), z+h-0.08, z+h-0.04, 0.004, st.Band, st.Band)
	f := Frame{v3(bx, by, z+h), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	var prof [][2]float64
	for i := 0; i <= 12; i++ {
		a := float64(i) / 12 * math.Pi
		prof = append(prof, [2]float64{math.Cos(a) * hy * 1.04, math.Sin(a) * hy * 0.9})
	}
	m.Extrude(f, prof, -hx-0.02, hx+0.25, 0.015, st.Roof, st.Wall)
	for _, x := range []float64{-hx + 0.05, 0, hx - 0.05, hx + 0.22} {
		var rib [][2]float64
		for i := 0; i <= 12; i++ {
			a := float64(i) / 12 * math.Pi
			rib = append(rib, [2]float64{math.Cos(a) * (hy*1.04 + 0.02), math.Sin(a) * (hy*0.9 + 0.02)})
		}
		for i := 12; i >= 0; i-- {
			a := float64(i) / 12 * math.Pi
			rib = append(rib, [2]float64{math.Cos(a) * (hy * 1.0), math.Sin(a) * (hy * 0.86)})
		}
		m.Extrude(f, rib, x-0.02, x+0.02, 0.004, st.Band, st.Band)
	}
	fx := bx + hx + 0.2
	for _, y := range []float64{-0.75, -0.25, 0.25, 0.75} {
		p := v3(fx, by+y*hy*0.95, z)
		m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, 0.06}, {0.06, 0.045}, {0.94, 0.045}, {1, 0.06}}, 10, st.Wall, true)
	}
	ff := xsbWallF(v3(bx+hx, by, z), v3(1, 0, 0))
	xsbDoor(m, st, ff, 0, 0.16, h*0.62)
	ef := Frame{v3(fx+0.05, by, z+h+hy*0.42), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	hs1Disc(m, ef, 0, 0.17, 0.012, 20, st.Band)
	P := func(a, b float64) V3 {
		return ef.P(a, 0.014, b)
	}
	m.Face(st.Fg, P(-0.012, -0.13), P(0.012, -0.13), P(0.012, 0.13), P(-0.012, 0.13))
	for _, d := range []float64{-1, 1} {
		m.Face(st.Fg, P(d*0.03, -0.04), P(d*0.14, 0.02), P(d*0.12, 0.08), P(d*0.03, 0.0))
	}
	_, fy := xsbFaces(bx, by, z, hx, hy)
	for _, a := range []float64{-0.6, 0, 0.6} {
		xsbWin(m, st, fy, a*hx, h*0.5, 0.05, 0.16)
	}
	for _, d := range []float64{-1, 1} {
		tp := v3(cx-0.3*s, cy+d*0.34*s, z)
		H := 1.5 + 0.2*age
		m.LatheAxis(tp, v3(0, 0, 1), H, [][2]float64{{0, 0.13}, {0.15, 0.09}, {0.9, 0.05}, {1, 0.01}}, 12, st.Wall, true)
		m.LatheAxis(tp.Add(v3(0, 0, H*0.5)), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.077}, {1, 0.075}}, 12, st.Band, false)
		m.GlowDot(st.Win, tp.Add(v3(0, 0, H*0.92)), 0.05)
	}
	hs1Flag(m, v3(cx+0.42*s, cy+0.42*s, 0.08), 0.8, c.PC)
	hs1Flag(m, v3(cx+0.42*s, cy-0.42*s, 0.08), 0.8, c.PC)
}

func xsbBeehive(m *Mesh, p V3, r, h, a float64, col RGB) {
	m.SetMat(MatStone)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r}, {0.3, r * 0.95}, {0.6, r * 0.75}, {0.85, r * 0.42}, {1, r * 0.08}}, 12, col, true)
	m.SetMat(MatFlat)
	d := v3(math.Cos(a), math.Sin(a), 0)
	q := p.Add(d.Mul(r * 0.96))
	m.BevelBox(Frame{q.Add(v3(0, 0, h*0.2)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}, 0.02, r*0.25, h*0.2, 0.01, hexc(0x141210), hexc(0x141210))
	m.SetMat(MatPaint)
}

func xsbAhchTo(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	W := xsbW()
	rock := hexc(0x6e6c66)
	stone := hexc(0x8a877e)
	m.SetMat(MatRock)
	var p [][2]float64
	for i := 0; i < 16; i++ {
		a := float64(i) / 16 * 2 * math.Pi
		r := s * 0.47 * (0.9 + 0.1*math.Sin(float64(i)*2.3))
		p = append(p, [2]float64{math.Cos(a) * r, math.Sin(a) * r})
	}
	m.ExtrudeZ(W.At(cx, cy, 0), p, 0, 0.12, 0.04, rock.Scale(0.9), rock)
	hs3Hill(m, cx-0.1*s, cy-0.08*s, 0.4*s, 0.38*s, 0.75+0.08*age, hexc(0x5a7a3a), rock, 7)
	xsbBeehive(m, v3(cx-0.15*s, cy-0.12*s, 0.55+0.06*age), 0.32, 0.5+0.05*age, 0.6, stone.Scale(0.95))
	huts := [][4]float64{{0.25, 0.22, 0.2, 0.36}, {0.32, -0.12, 0.17, 0.3}, {-0.05, 0.33, 0.18, 0.32}, {0.12, -0.36, 0.15, 0.27}}
	for i, q := range huts {
		if i >= 2+c.Age {
			break
		}
		x, y := cx+q[0]*s, cy+q[1]*s
		r := math.Hypot(q[0]*s+0.1*s, q[1]*s+0.08*s)
		zb := 0.12 + math.Max(0, (0.75+0.08*age)*math.Cos(math.Min(1, r/(0.42*s))*math.Pi/2)*0.85-0.05)
		xsbBeehive(m, v3(x, y, zb), q[2], q[3], math.Atan2(q[1], q[0]), stone)
	}
	m.SetMat(MatStone)
	for i := 0; i < 6; i++ {
		t := float64(i) / 5
		x := cx + 0.44*s - t*0.3*s
		y := cy + 0.05*s - t*0.05*s
		z := 0.12 + t*0.4
		m.BevelBox(W.At(x, y, z), 0.05, 0.1, 0.03, 0.01, stone.Scale(0.9), stone)
	}
	for i := 0; i < 8; i++ {
		a := -0.3 + float64(i)*0.22
		r := 0.3 * s
		x, y := cx+math.Cos(a)*r, cy+math.Sin(a)*r
		hz := 0.12 + (0.75+0.08*age)*math.Cos(math.Min(1, (r+0.05*s)/(0.42*s))*math.Pi/2)*0.75
		m.BevelBox(W.At(x, y, hz).Yaw(a+math.Pi/2), 0.07, 0.035, 0.05, 0.015, stone.Scale(0.85), stone)
	}
	m.SetMat(MatPaint)
	hs1Flag(m, v3(cx+0.4*s, cy-0.25*s, 0.12), 0.5, c.PC)
	hs1Starbird(m, Frame{v3(cx+0.46*s, cy+0.2*s, 0.28), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.1, c.PC, st.Fg)
}

func xsbMonument(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	W := xsbW()
	pillar := ternRGB(st.F == 1, st.Wall, hexc(0xc8b08a))
	m.SetMat(MatCut)
	z := 0.0
	for i := 0; i < 3; i++ {
		r := s * (0.48 - 0.06*float64(i))
		m.LatheAxis(v3(cx, cy, z), v3(0, 0, 1), 0.1, [][2]float64{{0, r}, {1, r}}, 32, ternRGB(i%2 == 0, st.Base, st.Base.Scale(1.06)), true)
		z += 0.1
	}
	if st.F == 1 {
		m.SetMat(MatFlat)
		m.LatheAxis(v3(cx, cy, z), v3(0, 0, 1), 0.004, [][2]float64{{0, s * 0.3}, {1, s * 0.3}}, 32, st.Band, true)
		m.LatheAxis(v3(cx, cy, z+0.002), v3(0, 0, 1), 0.004, [][2]float64{{0, s * 0.28}, {1, s * 0.28}}, 32, st.Base, true)
	}
	H := 3.3 + 0.25*age
	apex := v3(cx, cy, z+H)
	m.SetMat(ternMat(st.F == 1, MatPaint, MatCut))
	for i := 0; i < 3; i++ {
		a := float64(i)*2*math.Pi/3 + math.Pi/6
		b := v3(cx+math.Cos(a)*s*0.3, cy+math.Sin(a)*s*0.3, z)
		f := FrameAlong(b, apex, v3(0, 0, 1))
		L := apex.Sub(b).Len()
		m.LoftF(f, []float64{0, L * 0.5, L * 0.97}, [][][2]float64{secOctC(0.62, 0.62, 0.14), secOctC(0.46, 0.46, 0.11), secOctC(0.28, 0.28, 0.07)}, pillar, true)
		for _, t := range []float64{0.3, 0.6} {
			w := 0.62 - 0.34*t + 0.03
			m.LoftF(f, []float64{L*t - 0.05, L*t + 0.05}, [][][2]float64{secOctC(w, w, 0.12), secOctC(w, w, 0.12)}, st.Band, true)
		}
		m.LatheAxis(b.Add(v3(0, 0, -0.01)), v3(0, 0, 1), 0.2, [][2]float64{{0, 0.34}, {1, 0.3}}, 8, st.Base.Scale(0.95), true)
	}
	m.SetMat(MatPaint)
	n := v3(1, 1, 0).Norm()
	df := Frame{apex.Add(v3(0, 0, 0.75)), v3(-n.Y, n.X, 0), n, v3(0, 0, 1)}
	m.LatheAxis(apex, v3(0, 0, 1), 0.3, [][2]float64{{0, 0.16}, {1, 0.1}}, 10, pillar.Scale(0.9), true)
	hs1Disc(m, df, -0.08, 1.02, 0.07, 28, ternRGB(st.F == 1, st.Band, st.Rib))
	hs1Starbird(m, df, 0.9, c.PC, st.Fg)
	if st.F == 1 {
		k0 := len(m.cur.F)
		m.SetMat(MatFlat)
		m.LatheAxis(v3(cx, cy, z), v3(0, 0, 1), H*0.8, [][2]float64{{0, 0.12}, {0.9, 0.08}, {1, 0.02}}, 10, st.Win, true)
		for i := k0; i < len(m.cur.F); i++ {
			m.cur.F[i].Glow = true
			m.cur.F[i].Alpha = 0.7
		}
		m.SetMat(MatPaint)
	}
	for _, q := range [][3]float64{{0.36, -0.14, 2.4}, {-0.14, 0.36, -0.8}} {
		bp := v3(cx+q[0]*s, cy+q[1]*s, z)
		m.SetMat(MatCut)
		m.BevelBox(W.At(bp.X, bp.Y, z+0.2), 0.16, 0.16, 0.2, 0.03, st.Base.Scale(0.95), st.Base)
		m.SetMat(MatPaint)
		yaw := q[2]
		hs1Sub(m, func(sm *Mesh) {
			hs3XWing(sm, &SFCtx{PC: c.PC}, 1, false, ternRGB(st.F == 1, hexc(0xe8eaec), hexc(0xd8ccb0)), c.PC, hexc(0xc83a30))
		}, func(p V3) V3 {
			p = p.Mul(1.1)
			ca, sa := math.Cos(yaw), math.Sin(yaw)
			p = v3(p.X*math.Cos(0.5)-p.Z*math.Sin(0.5), p.Y, p.X*math.Sin(0.5)+p.Z*math.Cos(0.5))
			return v3(bp.X+p.X*ca-p.Y*sa, bp.Y+p.X*sa+p.Y*ca, z+0.7+p.Z)
		})
		m.SetMat(MatMetal)
		m.Tube(v3(bp.X, bp.Y, z+0.4), v3(bp.X, bp.Y, z+0.6), 0.03, 6, st.Metal)
		m.SetMat(MatPaint)
	}
	for _, q := range [][2]float64{{0.42, 0.3}, {0.3, 0.42}} {
		hs1Flag(m, v3(cx+q[0]*s, cy+q[1]*s, z), 0.9+0.1*age, c.PC)
	}
}

func xsbTakodana(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	W := xsbW()
	stone := hexc(0x8a7a64)
	rock := hexc(0x6a665c)
	m.SetMat(MatRock)
	var p [][2]float64
	for i := 0; i < 18; i++ {
		a := float64(i) / 18 * 2 * math.Pi
		r := s * 0.47 * (0.9 + 0.1*math.Sin(float64(i)*1.7+0.4))
		p = append(p, [2]float64{math.Cos(a) * r, math.Sin(a) * r})
	}
	m.ExtrudeZ(W.At(cx, cy, 0), p, 0, 0.35, 0.08, rock.Scale(0.9), hexc(0x5d7a38))
	z0 := 0.35
	m.SetMat(MatStone)
	m.BevelBox(W.At(cx-0.02*s, cy, z0+0.55), 0.26*s, 0.3*s, 0.55, 0.04, stone, stone.Scale(1.05))
	towers := [][4]float64{{-0.18, -0.16, 0.12, 3.9}, {0.12, -0.24, 0.1, 2.6}, {-0.22, 0.22, 0.1, 2.2}, {0.16, 0.2, 0.085, 1.8}}
	for i, t := range towers {
		x, y := cx+t[0]*s, cy+t[1]*s
		hw := t[2] * s
		h := t[3] + 0.2*age*float64(1-i%2)
		m.SetMat(MatStone)
		nseg := 3
		for k := 0; k < nseg; k++ {
			z1 := z0 + h*float64(k)/float64(nseg)
			z2 := z0 + h*float64(k+1)/float64(nseg)
			w := hw * (1 - 0.08*float64(k))
			off := 0.03 * math.Sin(float64(i*3+k))
			m.BevelBox(W.At(x+off, y-off, (z1+z2)/2).Yaw(0.05*float64(k-1)), w, w*0.92, (z2-z1)/2, 0.03, stone.Scale(0.95+0.04*float64(k%2)), stone)
		}
		zt := z0 + h
		w := hw * (1 - 0.08*float64(nseg-1))
		m.BevelBox(W.At(x, y, zt+0.04), w+0.05, w*0.92+0.05, 0.05, 0.02, stone.Scale(0.9), stone)
		for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}, {0, 1}, {1, 0}} {
			m.BevelBox(W.At(x+q[0]*(w+0.02), y+q[1]*(w*0.92+0.02), zt+0.14), 0.045, 0.045, 0.06, 0.012, stone.Scale(0.92), stone)
		}
		for k := 0; k < 3; k++ {
			zz := z0 + h*(0.3+0.22*float64(k))
			m.Glow(st.Win.Scale(0.8), v3(x+w+0.002, y-0.04, zz), v3(x+w+0.002, y+0.04, zz), v3(x+w+0.002, y+0.04, zz+0.12), v3(x+w+0.002, y-0.04, zz+0.12))
		}
		flag := []RGB{c.PC, hexc(0xc83a30), hexc(0x3a7ac8), hexc(0xd8a030)}[i]
		hs1Flag(m, v3(x, y, zt+0.08), 0.45, flag)
	}
	tt := towers[0]
	tp := v3(cx+tt[0]*s, cy+tt[1]*s, z0+tt[3]+0.2*age+0.1)
	hs1Mast(m, tp, 0.9, st.Metal)
	n := v3(1, 1, 0).Norm()
	hs1Starbird(m, Frame{tp.Add(v3(n.X*0.32, n.Y*0.32, 0.5)), v3(-n.Y, n.X, 0), n, v3(0, 0, 1)}, 0.3, c.PC, hexc(0xd9782a))
	m.SetMat(MatStone)
	for _, q := range [][2]int{{0, 1}, {0, 2}} {
		a, b := towers[q[0]], towers[q[1]]
		pa := v3(cx+a[0]*s, cy+a[1]*s, z0+1.5)
		pb := v3(cx+b[0]*s, cy+b[1]*s, z0+1.5)
		f := FrameAlong(pa, pb, v3(0, 0, 1))
		L := pb.Sub(pa).Len()
		m.BevelBox(f.At(L/2, 0, 0), L/2, 0.09, 0.06, 0.02, stone.Scale(0.88), stone)
	}
	ff := xsbWallF(v3(cx-0.02*s+0.26*s, cy, z0), v3(1, 0, 0))
	hs1ArchDoor(m, ff, 0, 0.3, 0.75, stone.Scale(0.8), hexc(0x1e1a14))
	m.SetMat(MatStone)
	for i := 0; i < 4; i++ {
		m.BevelBox(W.At(cx+0.3*s+float64(i)*0.1, cy, z0-0.04-float64(i)*0.08), 0.06, 0.4, 0.04, 0.01, stone.Scale(0.9), stone)
	}
	sp := v3(cx+0.38*s, cy+0.3*s, z0)
	m.BevelBox(W.At(sp.X, sp.Y, z0+0.12), 0.1, 0.1, 0.12, 0.02, stone.Scale(0.9), stone)
	m.LatheAxis(sp.Add(v3(0, 0, 0.24)), v3(0, 0, 1), 0.45, [][2]float64{{0, 0.09}, {0.5, 0.07}, {0.75, 0.05}, {0.8, 0.07}, {1, 0.02}}, 10, stone.Scale(1.05), true)
	m.SetMat(MatPaint)
	for i, q := range [][2]float64{{0.08, 0.1}, {0.9, 0.08}, {0.06, 0.88}} {
		xsbTree(m, st, q[0]*s, q[1]*s, 0, 1.1+0.2*float64(i%2), i+3)
	}
}

func xsbWallGate(m *Mesh, k BKind, c *SFBCtx, st *xsbSt) bool {
	return false
}

type xsbSt struct {
	F                                   int
	Wall, Wall2, Roof, Rib, Band        RGB
	Base, Base2, Metal, Dark, Win, Glas RGB
	Fg                                  RGB
}

var xsbStyles = map[string]*xsbSt{"reconcorps": {F: 1, Wall: hexc(0xe4e6e8), Wall2: hexc(0xd8ccb0), Roof: hexc(0xd2d6da), Rib: hexc(0xa8aeb4), Band: hexc(0x2f5fa8), Base: hexc(0xb4b6b8), Base2: hexc(0x929498), Metal: hexc(0x9aa0a8), Dark: hexc(0x22262c), Win: hexc(0x9ad8ff), Glas: hexc(0x2a4a6a), Fg: hexc(0xf4f4f0)}, "resistance": {F: 2, Wall: hexc(0xa89a78), Wall2: hexc(0x7b7d63), Roof: hexc(0x6a6c46), Rib: hexc(0x4e4a34), Band: hexc(0xd9782a), Base: hexc(0x6e5a40), Base2: hexc(0x5d7a38), Metal: hexc(0x8a8878), Dark: hexc(0x262620), Win: hexc(0xffb060), Glas: hexc(0x2a2a24), Fg: hexc(0xf0e0c8)}}

func xsbStyle(key string) *xsbSt {
	if s := xsbStyles[key]; s != nil {
		return s
	}
	return xsbStyles["rebels"]
}

func xsbW() Frame {
	return WorldFrame()
}

func xsbRRect(hx, hy, r float64, n int) [][2]float64 {
	var p [][2]float64
	for k := 0; k < 4; k++ {
		sx := []float64{1, -1, -1, 1}[k]
		sy := []float64{1, 1, -1, -1}[k]
		a0 := float64(k) * math.Pi / 2
		for i := 0; i <= n; i++ {
			a := a0 + float64(i)/float64(n)*math.Pi/2
			p = append(p, [2]float64{sx*(hx-r) + math.Cos(a)*r, sy*(hy-r) + math.Sin(a)*r})
		}
	}
	return p
}

func xsbWallF(p, n V3) Frame {
	n = v3(n.X, n.Y, 0).Norm()
	return Frame{p, v3(-n.Y, n.X, 0), n, v3(0, 0, 1)}
}

func xsbGround(m *Mesh, c *SFBCtx, st *xsbSt, k float64) float64 {
	s := c.S
	cx, cy := s/2, s/2
	W := xsbW().At(cx, cy, 0)
	switch st.F {
	case 0:
		m.SetMat(MatCut)
		m.ExtrudeZ(W, secOctC(s*k, s*k, s*k*0.18), 0, 0.08, 0.03, st.Base, st.Base.Scale(1.06))
		m.SetMat(MatPaint)
		return 0.08
	case 1:
		m.SetMat(MatCut)
		m.ExtrudeZ(W, secOctC(s*k, s*k, s*k*0.22), 0, 0.05, 0.02, st.Base2, st.Base2)
		m.ExtrudeZ(W, secOctC(s*k-0.08, s*k-0.08, s*k*0.2), 0.05, 0.07, 0.01, st.Base, st.Base.Scale(1.08))
		m.SetMat(MatFlat)
		ring := secOctC(s*k-0.2, s*k-0.2, s*k*0.19)
		for i := range ring {
			a, b := ring[i], ring[(i+1)%len(ring)]
			m.Groove(W.P(a[0], a[1], 0.071), W.P(b[0], b[1], 0.071), v3(0, 0, 1), 0.025, st.Band)
		}
		m.SetMat(MatPaint)
		return 0.07
	}
	var p [][2]float64
	for i := 0; i < 14; i++ {
		a := float64(i) / 14 * 2 * math.Pi
		r := s * k * 0.5 * (0.93 + 0.07*math.Sin(float64(i)*2.7+1.3))
		x, y := math.Cos(a)*r, math.Sin(a)*r
		x = math.Max(-s*k*0.5, math.Min(s*k*0.5, x*1.18))
		y = math.Max(-s*k*0.5, math.Min(s*k*0.5, y*1.18))
		p = append(p, [2]float64{x, y})
	}
	m.SetMat(MatGround)
	m.ExtrudeZ(W, p, 0, 0.05, 0.02, st.Base.Scale(0.85), st.Base)
	m.SetMat(MatLeaf)
	for i, q := range [][3]float64{{-0.36, 0.3, 0.16}, {0.32, -0.38, 0.12}, {-0.3, -0.34, 0.1}, {0.38, 0.36, 0.09}} {
		var g [][2]float64
		for j := 0; j < 7; j++ {
			a := float64(j) / 7 * 2 * math.Pi
			r := s * q[2] * (0.8 + 0.2*math.Sin(float64(j+i)*1.9))
			g = append(g, [2]float64{q[0]*s + math.Cos(a)*r, q[1]*s + math.Sin(a)*r*0.8})
		}
		m.ExtrudeZ(W, g, 0.04, 0.062, 0.008, st.Base2.Scale(0.85), st.Base2)
	}
	m.SetMat(MatPaint)
	return 0.05
}

func xsbBlock(m *Mesh, st *xsbSt, cx, cy, z0, hx, hy, h float64) float64 {
	W := xsbW().At(cx, cy, 0)
	z1 := z0 + h
	switch st.F {
	case 0:
		plan := xsbRRect(hx, hy, math.Min(hx, hy)*0.28, 3)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W, plan, z0, z1, 0.02, st.Wall, st.Wall.Scale(0.95))
		m.ExtrudeZ(W, polyInset(plan, -0.012), z0+0.06, z0+0.11, 0.005, st.Band, st.Band)
		m.ExtrudeZ(W, polyInset(plan, -0.01), z1-0.07, z1-0.045, 0.004, st.Rib, st.Rib)
		along := hx >= hy
		R := ternF(along, hy, hx) * 1.06
		lo := ternF(along, hx, hy) + 0.03
		f := Frame{v3(cx, cy, z1), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		if !along {
			f = Frame{v3(cx, cy, z1), v3(1, 0, 0), v3(0, -1, 0), v3(0, 0, 1)}
		}
		a0 := 0.32
		dz := math.Sin(a0) * R
		var prof [][2]float64
		for i := 0; i <= 10; i++ {
			a := a0 + float64(i)/10*(math.Pi-2*a0)
			prof = append(prof, [2]float64{math.Cos(a) * R, math.Sin(a)*R - dz})
		}
		m.Extrude(f, prof, -lo, lo, 0.012, st.Roof.Scale(0.95), st.Roof)
		n := int(lo/0.35) + 1
		for j := 0; j <= n; j++ {
			x := -lo + 0.06 + (2*lo-0.12)*float64(j)/float64(n)
			var rib [][2]float64
			for i := 0; i <= 10; i++ {
				a := a0 + float64(i)/10*(math.Pi-2*a0)
				rib = append(rib, [2]float64{math.Cos(a) * (R + 0.022), math.Sin(a)*(R+0.022) - dz})
			}
			for i := 10; i >= 0; i-- {
				a := a0 + float64(i)/10*(math.Pi-2*a0)
				rib = append(rib, [2]float64{math.Cos(a) * (R - 0.01), math.Sin(a)*(R-0.01) - dz})
			}
			m.Extrude(f, rib, x-0.022, x+0.022, 0.005, st.Rib, st.Rib)
		}
		return z1 + R - dz
	case 1:
		plan := xsbRRect(hx, hy, math.Min(hx, hy)*0.4, 4)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W, plan, z0, z1, 0.02, st.Wall, st.Wall.Scale(0.97))
		m.ExtrudeZ(W, polyInset(plan, -0.01), z0+0.04, z0+0.08, 0.004, st.Band, st.Band)
		m.SetMat(MatGlass)
		m.ExtrudeZ(W, polyInset(plan, -0.006), z0+h*0.5, z0+h*0.5+math.Min(0.14, h*0.22), 0.004, st.Glas, st.Glas)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W, polyInset(plan, -0.008), z1-0.05, z1-0.03, 0.004, st.Band, st.Band)
		m.ExtrudeZ(W, polyInset(plan, 0.05), z1, z1+0.01, 0.004, st.Roof, st.Roof.Scale(0.96))
		m.ExtrudeZ(W, plan, z1, z1+0.05, 0.01, st.Wall, st.Wall)
		m.ExtrudeZ(W, polyInset(plan, 0.04), z1+0.0, z1+0.052, 0.005, st.Wall.Scale(0.9), st.Roof)
		return z1 + 0.05
	}
	m.SetMat(MatFerro)
	m.BevelBox(W.At(0, 0, z0+h/2), hx, hy, h/2, 0.05, st.Wall, st.Wall.Scale(1.04))
	m.SetMat(MatPaint)
	m.BevelBox(W.At(0, 0, z0+0.1), hx+0.006, hy+0.006, 0.03, 0.01, st.Band, st.Band)
	m.SetMat(MatMetal)
	m.BevelBox(W.At(0, 0, z1+0.025), hx+0.05, hy+0.05, 0.03, 0.015, st.Roof, st.Roof.Scale(1.05))
	xsbNet(m, cx+hx*0.25, cy+hy*0.2, z1+0.06, hx*0.6, hy*0.65, int(cx*7+cy*3))
	m.SetMat(MatPaint)
	return z1 + 0.055
}

func xsbBerm(m *Mesh, st *xsbSt, cx, cy, z0, hx, hy, h float64, seed int) {
	if st.F != 2 {
		return
	}
	hs3Hill(m, cx-hx*0.95, cy+hy*0.05, hx*0.75, hy*1.55, z0+h*1.4, st.Base2, st.Base.Scale(1.1), seed)
	hs3Hill(m, cx-hx*0.05, cy-hy*0.98, hx*1.5, hy*0.7, z0+h*1.3, st.Base2, st.Base.Scale(1.1), seed+3)
}

func xsbNet(m *Mesh, cx, cy, z, hx, hy float64, seed int) {
	m.SetMat(MatCloth)
	n := 5
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if (i*7+j*3+seed)%5 == 0 {
				continue
			}
			x0 := cx - hx + 2*hx*float64(i)/float64(n)
			y0 := cy - hy + 2*hy*float64(j)/float64(n)
			x1, y1 := x0+2*hx/float64(n), y0+2*hy/float64(n)
			dz := 0.012 * math.Sin(float64(i*3+j*5+seed))
			col := hexc(0x4e5a30).Mix(hexc(0x6a6a3c), 0.5+0.5*math.Sin(float64(i+j*2+seed)))
			m.Face(col, v3(x0, y0, z+dz), v3(x1, y0, z+dz*0.5), v3(x1, y1, z-dz*0.3), v3(x0, y1, z))
		}
	}
	m.SetMat(MatPaint)
}

func xsbQuonset(m *Mesh, st *xsbSt, x0, x1, cy, z0, R float64) {
	hw := 0.08
	col, cap := st.Roof, st.Wall
	if st.F == 2 {
		col, cap = hexc(0x6a6a48), hexc(0x7a7a58)
	}
	m.SetMat(ternMat(st.F == 2, MatScrap, MatPaint))
	hs1Quonset(m, x0, x1, cy, z0, R, hw, col, cap)
	m.SetMat(MatPaint)
	n := int((x1-x0)/0.45) + 1
	var xs []float64
	for i := 0; i <= n; i++ {
		xs = append(xs, x0+0.05+(x1-x0-0.1)*float64(i)/float64(n))
	}
	hs1QRibs(m, xs, cy, z0, R, hw, ternRGB(st.F == 1, st.Band, st.Rib))
	if st.F == 0 {
		for _, d := range []float64{-1, 1} {
			m.BevelBox(xsbW().At((x0+x1)/2, cy+d*(R+0.004), z0+0.1), (x1-x0)/2-0.05, 0.008, 0.025, 0.004, st.Band, st.Band)
		}
	}
	if st.F == 2 {
		hs3Hill(m, (x0+x1)/2-0.1, cy-R*0.7, (x1-x0)*0.55, R*0.8, R*0.75, st.Base2, st.Base.Scale(1.1), int(x0*10))
	}
}

func xsbDoor(m *Mesh, st *xsbSt, f Frame, a, hw, h float64) {
	switch st.F {
	case 0:
		hs1ArchDoor(m, f, a, hw, h, st.Rib, st.Dark)
		m.BevelBox(f.At(a, 0.016, h*0.42), hw*0.86, 0.008, h*0.42, 0.006, hexc(0x8a8478), hexc(0x9a9488))
		for i := 1; i < 5; i++ {
			z := h * 0.84 * float64(i) / 5
			m.Groove(f.P(a-hw*0.84, 0.026, z), f.P(a+hw*0.84, 0.026, z), f.Y, 0.008, hexc(0x5a564c))
		}
	case 1:
		m.SetMat(MatPaint)
		m.BevelBox(f.At(a, 0.006, h/2+0.02), hw+0.05, 0.012, h/2+0.04, 0.008, st.Band, st.Band)
		m.SetMat(MatGlass)
		m.BevelBox(f.At(a, 0.014, h/2), hw, 0.01, h/2, 0.004, st.Glas, st.Glas)
		m.SetMat(MatFlat)
		m.BevelBox(f.At(a, 0.026, h/2), 0.006, 0.004, h/2, 0.002, st.Wall, st.Wall)
		m.SetMat(MatPaint)
		dp := math.Min(hw*0.5+0.06, 0.14)
		m.BevelBox(f.At(a, dp, h+0.08), hw+0.1, dp, 0.015, 0.008, st.Wall, st.Wall)
	default:
		m.SetMat(MatPaint)
		m.BevelBox(f.At(a, 0.008, h/2+0.02), hw+0.05, 0.014, h/2+0.04, 0.008, hexc(0x2a2a26), hexc(0x2a2a26))
		for i := 0; i < 6; i++ {
			z := h * float64(i) / 6
			col := ternRGB(i%2 == 0, st.Band, hexc(0x1e1e1a))
			for _, d := range []float64{-1, 1} {
				m.Face(col, f.P(a+d*(hw+0.045), 0.024, z), f.P(a+d*(hw+0.005), 0.024, z+0.03), f.P(a+d*(hw+0.005), 0.024, z+h/6+0.03), f.P(a+d*(hw+0.045), 0.024, z+h/6))
			}
		}
		m.SetMat(MatScrap)
		m.BevelBox(f.At(a, 0.018, h/2), hw, 0.008, h/2, 0.004, st.Wall2, st.Wall2)
		m.SetMat(MatPaint)
		for i := 1; i < 6; i++ {
			z := h * float64(i) / 6
			m.Groove(f.P(a-hw, 0.027, z), f.P(a+hw, 0.027, z), f.Y, 0.008, st.Wall2.Scale(0.6))
		}
	}
}

func xsbWin(m *Mesh, st *xsbSt, f Frame, a, z, w, h float64) {
	m.SetMat(MatPaint)
	fr := ternRGB(st.F == 1, st.Band, ternRGB(st.F == 0, st.Rib, hexc(0x2a2a26)))
	m.BevelBox(f.At(a, 0.006, z), w+0.02, 0.01, h+0.02, math.Min(w, h)*0.5, fr, fr)
	m.Glow(st.Win.Scale(0.85), f.P(a-w, 0.018, z-h), f.P(a+w, 0.018, z-h), f.P(a+w, 0.018, z+h), f.P(a-w, 0.018, z+h))
}

func xsbEmblem(m *Mesh, st *xsbSt, f Frame, r float64, pc RGB) {
	if st.F == 1 {
		hs1Disc(m, f, -0.004, r*1.18, 0.012, 20, st.Band)
	}
	hs1Starbird(m, f, r, pc, st.Fg)
}

func xsbDish(m *Mesh, st *xsbSt, p V3, ph, r float64, ax V3) {
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, ph)), math.Max(0.018, r*0.12), 8, st.Metal.Scale(0.8))
	top := p.Add(v3(0, 0, ph))
	ax = ax.Norm()
	m.LatheAxis(top, ax, r*0.45, [][2]float64{{0, 0.02}, {0.35, r * 0.6}, {1, r}}, 18, ternRGB(st.F == 2, hexc(0xb0aa94), hexc(0xe2ded2)), true)
	m.Tube(top, top.Add(ax.Mul(r*0.85)), 0.006, 4, st.Metal.Scale(0.7))
	m.GlowDot(hs1Warn, top.Add(ax.Mul(r*0.88)), 0.018)
	m.SetMat(MatPaint)
}

func xsbTankV(m *Mesh, st *xsbSt, p V3, r, h float64) {
	col := ternRGB(st.F == 2, st.Wall2, ternRGB(st.F == 1, st.Wall, hexc(0xc8b890)))
	m.SetMat(ternMat(st.F == 2, MatScrap, MatPaint))
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r * 1.04}, {0.05, r}, {0.86, r}, {0.94, r * 0.8}, {1, r * 0.3}}, 16, col, true)
	m.SetMat(MatPaint)
	for _, t := range []float64{0.22, 0.7} {
		m.LatheAxis(p.Add(v3(0, 0, h*t)), v3(0, 0, 1), 0.035, [][2]float64{{0, r + 0.008}, {1, r + 0.008}}, 16, st.Band, false)
	}
	m.SetMat(MatMetal)
	for _, t := range []float64{-0.08, 0.08} {
		m.Tube(p.Add(v3(r*0.98, t, 0)), p.Add(v3(r*0.98, t, h*0.86)), 0.008, 4, st.Metal)
	}
	for i := 1; i < int(h/0.1); i++ {
		z := float64(i) * 0.1
		m.Tube(p.Add(v3(r*0.98, -0.08, z)), p.Add(v3(r*0.98, 0.08, z)), 0.006, 4, st.Metal)
	}
	m.SetMat(MatPaint)
}

func xsbTankH(m *Mesh, st *xsbSt, p V3, L, r float64, ax V3) {
	ax = ax.Norm()
	col := ternRGB(st.F == 2, st.Wall2, hexc(0xb8b0a0))
	m.SetMat(MatPaint)
	m.LatheAxis(p.Sub(ax.Mul(L/2)), ax, L, [][2]float64{{0, r * 0.5}, {0.08, r}, {0.92, r}, {1, r * 0.5}}, 14, col, true)
	m.LatheAxis(p.Sub(ax.Mul(0.03)), ax, 0.06, [][2]float64{{0, r + 0.006}, {1, r + 0.006}}, 14, st.Band, false)
	side := v3(-ax.Y, ax.X, 0)
	for _, t := range []float64{-0.32, 0.32} {
		q := p.Add(ax.Mul(t * L))
		m.BevelBox(Frame{v3(q.X, q.Y, (q.Z-r)/2+0.02), ax, side, v3(0, 0, 1)}, 0.03, r*0.8, math.Max(0.02, (q.Z-r)/2), 0.008, st.Rib, st.Rib)
	}
}

func xsbStack(m *Mesh, st *xsbSt, p V3, r, h float64) {
	m.SetMat(MatMetal)
	col := ternRGB(st.F == 1, st.Wall.Scale(0.92), st.Metal.Scale(0.85))
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r * 1.25}, {0.1, r}, {0.92, r * 0.92}, {1, r}}, 12, col, true)
	m.LatheAxis(p.Add(v3(0, 0, h*0.75)), v3(0, 0, 1), 0.04, [][2]float64{{0, r * 0.95}, {1, r * 0.95}}, 12, st.Band, false)
	m.SetMat(MatFlat)
	m.LatheAxis(p.Add(v3(0, 0, h-0.004)), v3(0, 0, 1), 0.01, [][2]float64{{0, r * 0.75}, {1, r * 0.75}}, 12, hexc(0x141414), true)
	m.SetMat(MatPaint)
}

func xsbPad(m *Mesh, st *xsbSt, p V3, r float64, pc RGB) {
	W := xsbW().At(p.X, p.Y, 0)
	col := ternRGB(st.F == 1, hexc(0xc8cacc), ternRGB(st.F == 0, hexc(0x9a9488), hexc(0x6e6c5e)))
	m.SetMat(MatFerro)
	m.ExtrudeZ(W, secOctC(2*r, 2*r, r*0.42), p.Z, p.Z+0.04, 0.012, col.Scale(0.85), col)
	m.SetMat(MatFlat)
	m.LatheAxis(v3(p.X, p.Y, p.Z+0.04), v3(0, 0, 1), 0.004, [][2]float64{{0, r * 0.7}, {1, r * 0.7}}, 24, ternRGB(st.F == 1, st.Band, hexc(0xe8c040)), true)
	m.LatheAxis(v3(p.X, p.Y, p.Z+0.0445), v3(0, 0, 1), 0.004, [][2]float64{{0, r * 0.62}, {1, r * 0.62}}, 24, col, true)
	m.LatheAxis(v3(p.X, p.Y, p.Z+0.0445), v3(0, 0, 1), 0.006, [][2]float64{{0, r * 0.16}, {1, r * 0.16}}, 16, pc, true)
	m.SetMat(MatPaint)
	for i := 0; i < 8; i++ {
		a := float64(i)/8*2*math.Pi + math.Pi/8
		m.GlowDot(ternRGB(i%2 == 0, hexc(0xffe0a0), hexc(0x80c0ff)), v3(p.X+math.Cos(a)*r*0.86, p.Y+math.Sin(a)*r*0.86, p.Z+0.055), 0.022)
	}
}

func xsbCrane(m *Mesh, st *xsbSt, p V3, h, L, yaw float64) {
	col := ternRGB(st.F == 1, st.Band, ternRGB(st.F == 0, hexc(0xc89a40), st.Band))
	m.SetMat(MatMetal)
	w := 0.05
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Tube(p.Add(v3(q[0]*w, q[1]*w, 0)), p.Add(v3(q[0]*w, q[1]*w, h)), 0.01, 4, col)
	}
	for i := 0; i < int(h/0.16); i++ {
		z := 0.08 + float64(i)*0.16
		m.Tube(p.Add(v3(-w, -w, z)), p.Add(v3(w, w, z+0.12)), 0.006, 4, col.Scale(0.85))
		m.Tube(p.Add(v3(w, -w, z)), p.Add(v3(-w, w, z+0.12)), 0.006, 4, col.Scale(0.85))
	}
	d := v3(math.Cos(yaw), math.Sin(yaw), 0)
	top := p.Add(v3(0, 0, h))
	m.SetMat(MatPaint)
	m.BevelBox(FrameAlong(top.Sub(d.Mul(0.25)), top.Add(d.Mul(L)), v3(0, 0, 1)).At((L+0.25)/2, 0, 0.03), (L+0.25)/2, 0.035, 0.03, 0.01, col, col)
	m.BevelBox(Frame{top.Sub(d.Mul(0.22)).Add(v3(0, 0, -0.02)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}, 0.06, 0.06, 0.06, 0.015, hexc(0x4a4a46), hexc(0x5a5a56))
	m.BevelBox(Frame{top.Add(v3(0, 0, 0.1)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}, 0.05, 0.05, 0.05, 0.012, st.Wall, st.Wall)
	hook := top.Add(d.Mul(L * 0.85))
	m.SetMat(MatMetal)
	m.Tube(hook, hook.Add(v3(0, 0, -h*0.45)), 0.004, 4, hexc(0x3a3a3a))
	m.BevelBox(xsbW().At(hook.X, hook.Y, hook.Z-h*0.45-0.02), 0.025, 0.025, 0.02, 0.006, hexc(0x3a3a3a), hexc(0x4a4a4a))
	m.SetMat(MatPaint)
}

func xsbFence(m *Mesh, st *xsbSt, a, b V3, h float64) {
	col := ternRGB(st.F == 1, st.Wall.Scale(0.85), st.Rib)
	m.SetMat(MatMetal)
	n := int(b.Sub(a).Len()/0.3) + 1
	for i := 0; i <= n; i++ {
		p := lerp3(a, b, float64(i)/float64(n))
		m.Tube(p, p.Add(v3(0, 0, h)), 0.012, 5, col)
	}
	for _, t := range []float64{0.45, 0.9} {
		m.Tube(a.Add(v3(0, 0, h*t)), b.Add(v3(0, 0, h*t)), 0.008, 4, ternRGB(st.F == 1, st.Band, col.Scale(1.2)))
	}
	m.SetMat(MatPaint)
}

func xsbFan(m *Mesh, st *xsbSt, p V3, r float64) {
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), 0.06, [][2]float64{{0, r * 1.12}, {1, r * 1.05}}, 14, st.Metal, true)
	m.SetMat(MatFlat)
	m.LatheAxis(p.Add(v3(0, 0, 0.061)), v3(0, 0, 1), 0.002, [][2]float64{{0, r * 0.95}, {1, r * 0.95}}, 14, hexc(0x181818), true)
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + 0.4
		m.BevelBox(xsbW().At(p.X+math.Cos(a)*r*0.45, p.Y+math.Sin(a)*r*0.45, p.Z+0.065).Yaw(a).Roll(0.4), r*0.45, r*0.13, 0.006, 0.003, st.Metal.Scale(1.1), st.Metal.Scale(1.2))
	}
	m.Stud(p.Add(v3(0, 0, 0.07)), v3(0, 0, 1), r*0.18, 0.02, st.Metal.Scale(0.8))
	m.SetMat(MatPaint)
}

func xsbPipes(m *Mesh, st *xsbSt, a, b V3, n int, r, dz float64) {
	m.SetMat(MatMetal)
	for i := 0; i < n; i++ {
		o := v3(0, 0, float64(i)*dz)
		m.Tube(a.Add(o), b.Add(o), r, 8, []RGB{st.Metal, st.Rib, st.Metal.Scale(0.8)}[i%3])
	}
	m.SetMat(MatPaint)
}

func xsbCargo(m *Mesh, st *xsbSt, p V3, hx, hy, hz, yaw float64, col RGB) {
	f := xsbW().At(p.X, p.Y, p.Z+hz).Yaw(yaw)
	m.SetMat(MatPaint)
	m.BevelBox(f, hx, hy, hz, 0.012, col, col.Scale(1.06))
	for i := 1; i < 4; i++ {
		x := -hx + 2*hx*float64(i)/4
		m.Groove(f.P(x, hy+0.002, -hz+0.01), f.P(x, hy+0.002, hz-0.01), f.Y, 0.008, col.Scale(0.7))
		m.Groove(f.P(x, -hy-0.002, -hz+0.01), f.P(x, -hy-0.002, hz-0.01), f.Y.Mul(-1), 0.008, col.Scale(0.7))
	}
	m.BevelBox(f.At(hx+0.004, 0, 0), 0.004, hy*0.8, hz*0.8, 0.002, col.Scale(0.8), col.Scale(0.8))
}

func xsbRocks(m *Mesh, p V3, r float64, n int, col RGB, seed int) {
	m.SetMat(MatRock)
	for i := 0; i < n; i++ {
		a := float64(i*137+seed) * 0.11
		d := r * (0.2 + 0.7*math.Abs(math.Sin(float64(i*31+seed))))
		q := p.Add(v3(math.Cos(a)*d, math.Sin(a)*d, 0))
		rr := r * (0.22 + 0.12*math.Abs(math.Cos(float64(i*17+seed))))
		m.Ellipsoid(q.Add(v3(-rr*0.6, 0, rr*0.35)), q.Add(v3(rr*0.6, 0, rr*0.45)), rr*0.75, 7, col.Scale(0.85+0.2*math.Abs(math.Sin(float64(i+seed)))))
	}
	m.SetMat(MatPaint)
}

func xsbLamp(m *Mesh, st *xsbSt, p V3, h float64) {
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), 0.01, 5, st.Metal.Scale(0.8))
	m.SetMat(MatPaint)
	m.GlowDot(st.Win, p.Add(v3(0, 0, h+0.015)), 0.025)
}

func xsbLattice(m *Mesh, st *xsbSt, p V3, w0, w1, h float64, col RGB) {
	m.SetMat(MatMetal)
	cs := [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}
	for _, q := range cs {
		m.Tube(p.Add(v3(q[0]*w0, q[1]*w0, 0)), p.Add(v3(q[0]*w1, q[1]*w1, h)), 0.012, 4, col)
	}
	n := int(h/0.22) + 1
	for i := 0; i < n; i++ {
		t0, t1 := float64(i)/float64(n), float64(i+1)/float64(n)
		w0i, w1i := w0+(w1-w0)*t0, w0+(w1-w0)*t1
		for k := 0; k < 4; k++ {
			a, b := cs[k], cs[(k+1)%4]
			m.Tube(p.Add(v3(a[0]*w0i, a[1]*w0i, h*t0)), p.Add(v3(b[0]*w1i, b[1]*w1i, h*t1)), 0.006, 3, col.Scale(0.85))
		}
	}
	m.SetMat(MatPaint)
}

func xsbGunHead(m *Mesh, st *xsbSt, p V3, k float64, kind int, pc RGB) {
	W := xsbW()
	hull := ternRGB(st.F == 1, st.Wall, ternRGB(st.F == 0, st.Wall, st.Wall2))
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), 0.06*k, [][2]float64{{0, 0.3 * k}, {1, 0.28 * k}}, 18, st.Metal.Scale(0.75), true)
	m.SetMat(MatPaint)
	switch kind {
	case 0:
		m.LatheAxis(p.Add(v3(0, 0, 0.05*k)), v3(0, 0, 1), 0.3*k, [][2]float64{{0, 0.25 * k}, {0.55, 0.24 * k}, {0.85, 0.18 * k}, {1, 0.06 * k}}, 18, hull, true)
		m.LatheAxis(p.Add(v3(0, 0, 0.12*k)), v3(0, 0, 1), 0.04*k, [][2]float64{{0, 0.252 * k}, {1, 0.252 * k}}, 18, ternRGB(st.F == 1, st.Band, pc), false)
		m.SetMat(MatGlass)
		m.BevelBox(W.At(p.X+0.2*k, p.Y, p.Z+0.26*k).Pitch(-0.3), 0.025*k, 0.1*k, 0.03*k, 0.01*k, st.Glas, st.Glas)
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			a := p.Add(v3(0.15*k, d*0.13*k, 0.18*k))
			m.BevelBox(W.At(a.X, a.Y, a.Z), 0.08*k, 0.04*k, 0.04*k, 0.012*k, st.Metal.Scale(0.6), st.Metal.Scale(0.7))
			m.Tube(a, a.Add(v3(0.42*k, 0, 0)), 0.018*k, 8, hexc(0x2a2c30))
			m.Tube(a.Add(v3(0.36*k, 0, 0)), a.Add(v3(0.44*k, 0, 0)), 0.026*k, 8, hexc(0x3a3c40))
		}
	case 1:
		m.BevelBox(W.At(p.X, p.Y, p.Z+0.2*k), 0.3*k, 0.26*k, 0.15*k, 0.06*k, hull, hull.Scale(1.04))
		m.BevelBox(W.At(p.X+0.22*k, p.Y, p.Z+0.2*k).Pitch(0.5), 0.1*k, 0.24*k, 0.1*k, 0.03*k, hull.Scale(0.95), hull)
		m.BevelBox(W.At(p.X-0.05*k, p.Y, p.Z+0.36*k), 0.12*k, 0.1*k, 0.025*k, 0.01*k, st.Metal, st.Metal)
		m.BevelBox(W.At(p.X, p.Y+0.265*k, p.Z+0.2*k), 0.2*k, 0.006, 0.04*k, 0.004, ternRGB(st.F == 1, st.Band, pc), ternRGB(st.F == 1, st.Band, pc))
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			a := p.Add(v3(0.25*k, d*0.08*k, 0.2*k))
			m.LatheAxis(a, v3(1, 0, 0), 0.6*k, [][2]float64{{0, 0.05 * k}, {0.15, 0.045 * k}, {0.85, 0.035 * k}, {0.88, 0.05 * k}, {1, 0.05 * k}}, 10, hexc(0x2e3034), true)
		}
	default:
		m.BevelBox(W.At(p.X, p.Y, p.Z+0.14*k), 0.2*k, 0.2*k, 0.1*k, 0.04*k, hull, hull)
		for _, d := range []float64{-1, 1} {
			pf := W.At(p.X+0.02*k, p.Y+d*0.24*k, p.Z+0.3*k).Pitch(0.75)
			m.BevelBox(pf, 0.22*k, 0.1*k, 0.12*k, 0.025*k, hull.Scale(0.96), hull)
			m.BevelBox(pf.At(0, d*0.101*k, 0), 0.16*k, 0.004, 0.03*k, 0.003, ternRGB(st.F == 1, st.Band, pc), ternRGB(st.F == 1, st.Band, pc))
			m.SetMat(MatFlat)
			for i := 0; i < 3; i++ {
				for j := 0; j < 2; j++ {
					q := pf.P(0.225*k, (float64(i)-1)*0.06*k, (float64(j)-0.5)*0.11*k)
					m.LatheAxis(q, pf.X, 0.006, [][2]float64{{0, 0.022 * k}, {1, 0.022 * k}}, 8, hexc(0x141414), true)
					m.GlowDot(hexc(0xff6030), q.Add(pf.X.Mul(0.004)), 0.01*k)
				}
			}
			m.SetMat(MatPaint)
		}
	}
	m.SetMat(MatPaint)
}

func xsbTree(m *Mesh, st *xsbSt, x, y, z, h float64, seed int) {
	if st.F == 2 {
		hs3Tree(m, x, y, h, seed)
		return
	}
	m.SetMat(MatBark)
	m.Tube(v3(x, y, z), v3(x+0.03, y, z+h), 0.03, 6, hexc(0x6a5038))
	m.SetMat(MatLeaf)
	for i := 0; i < 3; i++ {
		a := float64(i*2+seed) * 1.3
		q := v3(x+0.03+math.Cos(a)*0.08, y+math.Sin(a)*0.08, z+h-0.02+0.03*float64(i))
		m.Ellipsoid(q.Add(v3(-0.14, 0, 0)), q.Add(v3(0.14, 0, 0.02)), 0.09, 8, hexc(0x3a6a2a).Scale(0.9+0.1*float64(i)))
	}
	m.SetMat(MatPaint)
}

func xsbWallSeg(m *Mesh, st *xsbSt, pc RGB, f Frame, hl, h float64, seed int, fort bool) {
	switch st.F {
	case 0:
		m.SetMat(MatStone)
		m.LoftF(f, []float64{-hl, hl}, [][][2]float64{{{-0.17, 0}, {0.17, 0}, {0.13, 0.2}, {-0.13, 0.2}}, {{-0.17, 0}, {0.17, 0}, {0.13, 0.2}, {-0.13, 0.2}}}, st.Base, true)
		m.SetMat(MatPaint)
		m.BevelBox(f.At(0, 0, 0.2+(h-0.2)/2), hl, 0.085, (h-0.2)/2, 0.015, st.Wall, st.Wall)
		n := int(math.Max(1, math.Round(hl*2/0.28)))
		for i := 0; i <= n; i++ {
			x := -hl + 2*hl*float64(i)/float64(n)
			m.BevelBox(f.At(x, 0, 0.2+(h-0.2)/2), 0.018, 0.1, (h-0.2)/2+0.01, 0.006, st.Rib, st.Rib)
		}
		for _, d := range []float64{-1, 1} {
			m.BevelBox(f.At(0, d*0.087, h-0.1), hl, 0.003, 0.025, 0.002, st.Band, st.Band)
			for i := 0; i < n; i++ {
				x := -hl + 2*hl*(float64(i)+0.5)/float64(n)
				m.Groove(f.P(x-0.1, d*0.086, 0.4), f.P(x+0.1, d*0.086, 0.4), f.Y.Mul(d), 0.004, st.Wall.Scale(0.8))
			}
		}
		m.SetMat(MatCloth)
		m.Glow(pc, f.P(-hl*0.6, 0.0885, h*0.62), f.P(hl*0.2, 0.0885, h*0.62), f.P(hl*0.2, 0.0885, h*0.66), f.P(-hl*0.6, 0.0885, h*0.66))
		m.SetMat(MatPaint)
		m.BevelBox(f.At(0, 0, h+0.015), hl+0.005, 0.11, 0.018, 0.008, st.Rib, st.Rib.Scale(1.15))
		if fort {
			m.SetMat(MatCloth)
			k := int(math.Max(2, math.Round(hl*2/0.13)))
			for i := 0; i < k; i++ {
				x := -hl + 2*hl*(float64(i)+0.5)/float64(k)
				m.Ellipsoid(f.P(x-0.045, 0.05, h+0.06), f.P(x+0.045, 0.05, h+0.06), 0.03, 6, hexc(0xb8a47a))
			}
			m.SetMat(MatPaint)
		}
	case 1:
		m.SetMat(MatStone)
		m.BevelBox(f.At(0, 0, 0.03), hl, 0.15, 0.03, 0.01, st.Base, st.Base)
		m.SetMat(MatPaint)
		sec := func() [][2]float64 {
			return [][2]float64{{-0.1, 0.06}, {0.1, 0.06}, {0.1, h - 0.06}, {0.08, h - 0.015}, {0.04, h}, {-0.04, h}, {-0.08, h - 0.015}, {-0.1, h - 0.06}}
		}
		m.LoftF(f, []float64{-hl, hl}, [][][2]float64{sec(), sec()}, st.Wall, true)
		for _, d := range []float64{-1, 1} {
			m.SetMat(MatGlass)
			m.BevelBox(f.At(0, d*0.101, h*0.66), hl*0.96, 0.003, 0.035, 0.002, st.Glas, st.Glas)
			m.SetMat(MatPaint)
			m.BevelBox(f.At(0, d*0.101, h*0.45), hl, 0.003, 0.012, 0.002, st.Band, st.Band)
			n := int(math.Max(1, math.Round(hl*2/0.3)))
			for i := 0; i <= n; i++ {
				x := -hl + 2*hl*float64(i)/float64(n)
				m.Groove(f.P(x, d*0.1, 0.08), f.P(x, d*0.1, h-0.05), f.Y.Mul(d), 0.004, st.Rib)
			}
		}
		m.Glow(pc, f.P(-hl*0.7, 0.1015, h*0.3), f.P(hl*0.1, 0.1015, h*0.3), f.P(hl*0.1, 0.1015, h*0.34), f.P(-hl*0.7, 0.1015, h*0.34))
		if fort {
			m.SetMat(MatMetal)
			for _, d := range []float64{-1, 1} {
				m.Tube(f.P(-hl, d*0.08, h+0.06), f.P(hl, d*0.08, h+0.06), 0.008, 5, st.Metal)
			}
			m.SetMat(MatPaint)
		}
	default:
		m.SetMat(MatStone)
		bh := h * 0.38
		m.LoftF(f, []float64{-hl - 0.02, hl + 0.02}, [][][2]float64{{{-0.25, 0}, {0.25, 0}, {0.13, bh}, {-0.13, bh}}, {{-0.25, 0}, {0.25, 0}, {0.13, bh}, {-0.13, bh}}}, st.Base, true)
		m.SetMat(MatCloth)
		for _, d := range []float64{-1, 1} {
			m.Face(st.Base2, f.P(-hl-0.02, d*0.25, 0.002), f.P(hl+0.02, d*0.25, 0.002), f.P(hl+0.02, d*0.16, bh*0.75), f.P(-hl-0.02, d*0.16, bh*0.75))
		}
		m.SetMat(MatCut)
		m.BevelBox(f.At(0, 0, bh+(h-bh)/2-0.02), hl, 0.1, (h-bh)/2+0.02, 0.012, st.Wall, st.Wall)
		n := int(math.Max(1, math.Round(hl*2/0.22)))
		for _, d := range []float64{-1, 1} {
			for i := 1; i < n; i++ {
				x := -hl + 2*hl*float64(i)/float64(n)
				m.Groove(f.P(x, d*0.101, bh), f.P(x, d*0.101, h-0.02), f.Y.Mul(d), 0.006, st.Wall.Scale(0.7))
			}
			m.Groove(f.P(-hl, d*0.101, (bh+h)/2), f.P(hl, d*0.101, (bh+h)/2), f.Y.Mul(d), 0.005, st.Wall.Scale(0.75))
		}
		m.SetMat(MatPaint)
		m.BevelBox(f.At(0, 0, h+0.01), hl+0.01, 0.12, 0.022, 0.008, st.Roof, st.Roof.Scale(1.08))
		m.BevelBox(f.At(hl*0.3, 0.102, h*0.75), hl*0.25, 0.003, 0.02, 0.002, st.Band, st.Band)
		m.Glow(pc, f.P(-hl*0.7, 0.1025, h*0.6), f.P(-hl*0.1, 0.1025, h*0.6), f.P(-hl*0.1, 0.1025, h*0.64), f.P(-hl*0.7, 0.1025, h*0.64))
		if fort || seed%2 == 0 {
			c := f.P(0, 0, h+0.035)
			xsbNet(m, c.X, c.Y, c.Z, math.Max(0.12, math.Abs(f.X.X)*hl), math.Max(0.12, math.Abs(f.X.Y)*hl), seed)
		}
	}
}

func xsbWallPost(m *Mesh, st *xsbSt, pc RGB, cx, cy, h float64) {
	W := WorldFrame().At(cx, cy, 0)
	switch st.F {
	case 0:
		m.SetMat(MatStone)
		m.ExtrudeZ(W, secOctC(0.38, 0.38, 0.05), 0, 0.22, 0.015, st.Base, st.Base.Scale(1.05))
		m.SetMat(MatPaint)
		m.ExtrudeZ(W, secOctC(0.28, 0.28, 0.04), 0.22, h+0.08, 0.015, st.Wall2, st.Wall)
		m.ExtrudeZ(W, secOctC(0.32, 0.32, 0.04), h+0.08, h+0.12, 0.01, st.Rib, st.Rib.Scale(1.15))
		m.BevelBox(W.At(0, 0, h-0.06), 0.142, 0.142, 0.022, 0.004, st.Band, st.Band)
		xsbLamp(m, st, v3(cx, cy, h+0.12), 0.1)
	case 1:
		m.SetMat(MatStone)
		m.LatheAxis(v3(cx, cy, 0), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.2}, {1, 0.19}}, 16, st.Base, true)
		m.SetMat(MatPaint)
		m.LatheAxis(v3(cx, cy, 0.06), v3(0, 0, 1), h+0.08, [][2]float64{{0, 0.15}, {0.85, 0.15}, {0.95, 0.13}, {1, 0.08}}, 16, st.Wall, true)
		m.LatheAxis(v3(cx, cy, h*0.62), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.152}, {1, 0.152}}, 16, st.Glas, false)
		m.LatheAxis(v3(cx, cy, h*0.45), v3(0, 0, 1), 0.02, [][2]float64{{0, 0.152}, {1, 0.152}}, 16, st.Band, false)
		m.GlowDot(hexc(0x9ad8ff), v3(cx, cy, h+0.17), 0.04)
	default:
		m.SetMat(MatCut)
		m.BevelBox(W.At(0, 0, (h+0.1)/2), 0.17, 0.17, (h+0.1)/2, 0.02, st.Wall, st.Wall)
		m.Groove(v3(cx+0.171, cy-0.12, h*0.5), v3(cx+0.171, cy+0.12, h*0.5), v3(1, 0, 0), 0.006, st.Wall.Scale(0.7))
		m.SetMat(MatPaint)
		m.BevelBox(W.At(0, 0, h+0.12), 0.19, 0.19, 0.025, 0.008, st.Roof, st.Roof.Scale(1.08))
		m.SetMat(MatFlat)
		m.BevelBox(W.At(0.171, 0, h-0.05), 0.004, 0.09, 0.015, 0.002, hexc(0x141410), hexc(0x141410))
		m.SetMat(MatCloth)
		for i, a := range []float64{0.3, 1.9, 3.6, 5.0} {
			p := v3(cx+math.Cos(a)*0.2, cy+math.Sin(a)*0.2, 0.04+float64(i%2)*0.05)
			m.Ellipsoid(p.Add(v3(-0.04, 0, 0)), p.Add(v3(0.04, 0, 0)), 0.035, 6, hexc(0x8a7a56))
		}
		m.SetMat(MatPaint)
		m.BevelBox(W.At(0, 0.171, h*0.7), 0.1, 0.004, 0.03, 0.002, st.Band, st.Band)
	}
	m.SetMat(MatPaint)
}

func xsbWallMesh(st *xsbSt, pc RGB, mask int, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	h := 0.8
	if fort {
		h = 1.05
	}
	cx, cy := 0.5, 0.5
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		ax, ay := float64(dirs8[d][0])*0.5, float64(dirs8[d][1])*0.5
		l := math.Hypot(ax, ay)
		dir := v3(ax/l, ay/l, 0)
		fr := Frame{v3(cx, cy, 0).Add(dir.Mul(l / 2)), dir, v3(-dir.Y, dir.X, 0), v3(0, 0, 1)}
		xsbWallSeg(m, st, pc, fr, l/2+0.01, h, d, fort)
	}
	xsbWallPost(m, st, pc, cx, cy, h)
	return m
}

func xsbGateTower(m *Mesh, st *xsbSt, pc RGB, fr Frame, x, h float64) {
	p := fr.P(x, 0, 0)
	tf := Frame{p, fr.X, fr.Y, fr.Z}
	switch st.F {
	case 0:
		m.SetMat(MatStone)
		m.BevelBox(tf.At(0, 0, 0.14), 0.36, 0.4, 0.14, 0.03, st.Base, st.Base.Scale(1.05))
		m.SetMat(MatPaint)
		m.BevelBox(tf.At(0, 0, 0.28+(h-0.2)/2), 0.3, 0.34, (h-0.2)/2, 0.03, st.Wall, st.Wall)
		for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
			m.BevelBox(tf.At(q[0]*0.29, q[1]*0.33, 0.28+(h-0.2)/2), 0.025, 0.025, (h-0.2)/2+0.01, 0.006, st.Rib, st.Rib)
		}
		for _, y := range []float64{-1, 1} {
			m.BevelBox(tf.At(0, y*0.341, 0.28+(h-0.2)/2), 0.018, 0.004, (h-0.2)/2, 0.002, st.Rib, st.Rib)
		}
		m.BevelBox(tf.At(0, 0, h+0.1), 0.33, 0.37, 0.025, 0.01, st.Rib, st.Rib.Scale(1.15))
		m.LoftF(tf.At(0, 0, h+0.12), []float64{-0.18, 0.18}, [][][2]float64{xsbArch(0.36, 0.14, 0.18, 0, 6), xsbArch(0.36, 0.14, 0.18, 0, 6)}, st.Roof, true)
		for _, y := range []float64{-1, 1} {
			m.BevelBox(tf.At(0.0, y*0.345, h*0.7), 0.25, 0.004, 0.03, 0.002, st.Band, st.Band)
		}
		xsbLamp(m, st, tf.P(0.2, 0.2, h+0.12), 0.12)
	case 1:
		m.SetMat(MatStone)
		m.LatheAxis(p, v3(0, 0, 1), 0.06, [][2]float64{{0, 0.42}, {1, 0.4}}, 18, st.Base, true)
		m.SetMat(MatPaint)
		m.LatheAxis(p.Add(v3(0, 0, 0.06)), v3(0, 0, 1), h+0.25, [][2]float64{{0, 0.34}, {0.8, 0.33}, {0.9, 0.31}, {1, 0.18}}, 18, st.Wall, true)
		m.SetMat(MatGlass)
		m.LatheAxis(p.Add(v3(0, 0, h*0.72)), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.334}, {1, 0.332}}, 18, st.Glas, false)
		m.SetMat(MatPaint)
		m.LatheAxis(p.Add(v3(0, 0, h*0.5)), v3(0, 0, 1), 0.03, [][2]float64{{0, 0.336}, {1, 0.336}}, 18, st.Band, false)
		m.GlowDot(hexc(0x9ad8ff), p.Add(v3(0, 0, h+0.35)), 0.05)
		hs1Mast(m, p.Add(v3(0, 0, h+0.3)), 0.2, st.Metal)
	default:
		m.SetMat(MatStone)
		m.LoftF(tf, []float64{-0.42, 0.42}, [][][2]float64{{{-0.5, 0}, {0.5, 0}, {0.36, h * 0.4}, {-0.36, h * 0.4}}, {{-0.5, 0}, {0.5, 0}, {0.36, h * 0.4}, {-0.36, h * 0.4}}}, st.Base, true)
		m.SetMat(MatCut)
		m.BevelBox(tf.At(0, 0, h*0.4+(h*0.6+0.15)/2-0.02), 0.32, 0.34, (h*0.6+0.15)/2, 0.02, st.Wall, st.Wall)
		m.SetMat(MatFlat)
		for _, y := range []float64{-1, 1} {
			m.BevelBox(tf.At(0, y*0.341, h*0.85), 0.16, 0.004, 0.02, 0.002, hexc(0x141410), hexc(0x141410))
		}
		m.SetMat(MatPaint)
		m.BevelBox(tf.At(0, 0, h+0.17), 0.35, 0.37, 0.03, 0.01, st.Roof, st.Roof.Scale(1.08))
		c := tf.P(0, 0, h+0.21)
		xsbNet(m, c.X, c.Y, c.Z, 0.3, 0.3, int(x*7))
		hs1Mast(m, tf.P(-0.2, 0.2, h+0.2), 0.25, st.Metal)
	}
	m.SetMat(MatPaint)
}

func xsbGateMesh(st *xsbSt, pc RGB, axis int, open bool, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	L := float64(gateLen(BGate))
	h := 1.1
	if fort {
		h = 1.35
	}
	var fr Frame
	if axis == 1 {
		fr = Frame{v3(0.5, 0, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	} else {
		fr = Frame{v3(0, 0.5, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	}
	for _, x := range []float64{0.4, L - 0.4} {
		xsbGateTower(m, st, pc, fr, x, h)
	}
	m.SetMat(ternMat(st.F == 2, MatCut, MatPaint))
	m.BevelBox(fr.At(L/2, 0, h-0.12), L/2-0.68, 0.24, 0.12, 0.02, ternRGB(st.F == 0, st.Wall2, st.Wall), st.Wall)
	m.SetMat(MatPaint)
	m.BevelBox(fr.At(L/2, 0, h+0.02), L/2-0.66, 0.26, 0.025, 0.01, ternRGB(st.F == 1, st.Rib, ternRGB(st.F == 0, st.Rib, st.Roof)), st.Roof)
	for _, y := range []float64{-1, 1} {
		m.BevelBox(fr.At(L/2, y*0.241, h-0.12), L/2-0.75, 0.003, 0.03, 0.002, st.Band, st.Band)
		xsbEmblem(m, st, Frame{fr.P(L/2, y*0.245, h-0.12), fr.X.Mul(y), fr.Y.Mul(y), fr.Z}, 0.09, pc)
	}
	w := L/2 - 0.75
	dh := h - 0.24
	switch st.F {
	case 0:
		dz := 0.0
		if open {
			dz = dh * 0.88
		}
		m.BevelBox(fr.At(L/2, 0, dz+dh/2), w, 0.06, dh/2, 0.01, hexc(0x8a7a5a), st.Wall)
		for i := 0; i < 5; i++ {
			z := dz + dh*(0.12+0.18*float64(i))
			for _, y := range []float64{-1, 1} {
				m.Groove(fr.P(L/2-w, y*0.061, z), fr.P(L/2+w, y*0.061, z), fr.Y.Mul(y), 0.008, hexc(0x5a4a34))
			}
		}
		for i := 0; i < 8; i++ {
			x0 := L/2 - w + 2*w*float64(i)/8
			col := ternRGB(i%2 == 0, st.Band, hexc(0x2a2620))
			for _, y := range []float64{-1, 1} {
				m.Face(col, fr.P(x0, y*0.062, dz+0.02), fr.P(x0+2*w/8, y*0.062, dz+0.02), fr.P(x0+2*w/8+0.06, y*0.062, dz+0.14), fr.P(x0+0.06, y*0.062, dz+0.14))
			}
		}
	case 1:
		m.SetMat(MatMetal)
		for _, x := range []float64{L/2 - w, L/2 + w} {
			m.BevelBox(fr.At(x, 0, dh/2), 0.04, 0.1, dh/2, 0.01, st.Metal, st.Metal)
		}
		m.SetMat(MatPaint)
		if !open {
			g := hexc(0x6ab8ff)
			for _, y := range []float64{-0.01, 0.01} {
				m.Glow(g.Scale(0.75), fr.P(L/2-w+0.04, y, 0.02), fr.P(L/2+w-0.04, y, 0.02), fr.P(L/2+w-0.04, y, dh), fr.P(L/2-w+0.04, y, dh))
			}
			for i := 1; i < 4; i++ {
				z := dh * float64(i) / 4
				m.GlowDot(g, fr.P(L/2, 0, z), 0.04)
			}
		}
		m.BevelBox(fr.At(L/2, 0, 0.015), w, 0.12, 0.015, 0.005, st.Base, st.Base)
	default:
		off := 0.0
		if open {
			off = w * 0.92
		}
		for _, s := range []float64{-1, 1} {
			cxp := L/2 + s*(w/2+off)
			m.BevelBox(fr.At(cxp, 0, dh/2), w/2-0.01, 0.08, dh/2, 0.012, st.Roof, st.Roof.Scale(1.06))
			for _, y := range []float64{-1, 1} {
				m.Groove(fr.P(cxp-w*0.4, y*0.081, dh*0.5), fr.P(cxp+w*0.4, y*0.081, dh*0.5), fr.Y.Mul(y), 0.01, st.Rib)
				m.BevelBox(fr.At(cxp, y*0.082, dh*0.8), w*0.3, 0.003, 0.025, 0.002, st.Band, st.Band)
			}
		}
	}
	return m
}

type xscSty struct {
	K                                  int
	Wall, Trim, Roof, Acc, Glass, Base RGB
	Metal, Dark, Glow, Ground          RGB
	WallM, BaseM                       Mat
	Name                               string
}

var (
	xscRep = &xscSty{K: 0, Wall: hexc(0xe8e8e6), Trim: hexc(0xd4d6d8), Roof: hexc(0xd8dadc), Acc: hexc(0x9e2a2b), Glass: hexc(0x5a8ab0), Base: hexc(0xd0d2d4), Metal: hexc(0x9a9ea4), Dark: hexc(0x4a4e54), Glow: hexc(0x9ad0ff), Ground: hexc(0x8a8c88), WallM: MatPaint, BaseM: MatCeramic, Name: "republic"}
	xscNab = &xscSty{K: 1, Wall: hexc(0xece4cf), Trim: hexc(0xf4f0e6), Roof: hexc(0x5e9c8c), Acc: hexc(0xd8aa3a), Glass: hexc(0x2a4470), Base: hexc(0xf0ebe0), Metal: hexc(0xd8dee4), Dark: hexc(0x4a4438), Glow: hexc(0xffe8a0), Ground: hexc(0xb8a888), WallM: MatCut, BaseM: MatMarble, Name: "gavin"}
	xscGun = &xscSty{K: 2, Wall: hexc(0xd8d0e0), Trim: hexc(0xbeb4c8), Roof: hexc(0xa8e0f4), Acc: hexc(0xe07a48), Glass: hexc(0x60f0d0), Base: hexc(0xe07a48), Metal: hexc(0x8a9a86), Dark: hexc(0x3a3040), Glow: hexc(0x70ffd8), Ground: hexc(0x4a5a3a), WallM: MatCeramic, BaseM: MatCeramic, Name: "kakaruku"}
)

var xscUp = v3(0, 0, 1)

func xscPetal(rx, ry, wav float64, k, n int) [][2]float64 {
	var out [][2]float64
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		f := 1 + wav*math.Cos(a*float64(k))
		out = append(out, [2]float64{math.Cos(a) * rx * f, math.Sin(a) * ry * f})
	}
	return out
}

func xscBase(m *Mesh, s *xscSty, cx, cy, hx, hy float64) float64 {
	W := WorldFrame()
	switch s.K {
	case 0:
		m.SetMat(MatCeramic)
		rr := math.Min(hx, hy) * 0.35
		m.ExtrudeZ(W.At(cx, cy, 0), hs1RoundRect(hx, hy, rr, 3), 0, 0.05, 0.012, s.Base.Scale(0.95), s.Base)
		m.ExtrudeZ(W.At(cx, cy, 0), hs1RoundRect(hx-0.07, hy-0.07, rr*0.85, 3), 0.05, 0.1, 0.012, s.Base.Scale(0.92), s.Base.Scale(0.98))
		m.SetMat(MatPaint)
		return 0.1
	case 1:
		m.SetMat(MatMarble)
		m.BevelBox(W.At(cx, cy, 0.04), hx, hy, 0.04, 0.012, s.Base.Scale(0.95), s.Base)
		m.BevelBox(W.At(cx, cy, 0.105), hx-0.06, hy-0.06, 0.025, 0.01, s.Base.Scale(0.97), s.Base)
		m.SetMat(MatMetal)
		m.BevelBox(W.At(cx, cy, 0.08), hx+0.004, hy+0.004, 0.006, 0.002, s.Acc, s.Acc)
		m.SetMat(MatPaint)
		return 0.13
	default:
		m.SetMat(MatMud)
		m.ExtrudeZ(W.At(cx, cy, 0), xscPetal(hx*1.02, hy*1.02, 0.02, 7, 28), 0, 0.03, 0.015, s.Ground, s.Ground.Scale(1.1))
		m.SetMat(MatCeramic)
		m.ExtrudeZ(W.At(cx, cy, 0), xscPetal(hx*0.94, hy*0.94, 0.035, 6, 28), 0.02, 0.08, 0.025, s.Base.Scale(0.85), s.Base)
		m.ExtrudeZ(W.At(cx, cy, 0), xscPetal(hx*0.8, hy*0.8, 0.02, 6, 28), 0.07, 0.11, 0.015, s.Wall.Scale(0.85), s.Wall.Scale(0.95))
		m.SetMat(MatPaint)
		return 0.11
	}
}

func xscWin(m *Mesh, s *xscSty, f Frame, x, z, w, h float64, lit bool) {
	switch s.K {
	case 0:
		m.SetMat(MatPaint)
		m.BevelBox(f.At(x, 0.004, z+h/2), w/2+0.02, 0.006, h/2+0.02, 0.006, s.Trim, s.Trim)
		m.SetMat(MatGlass)
		g := s.Glass
		if lit {
			g = s.Glow.Scale(0.8)
		}
		k0 := len(m.cur.F)
		m.BevelBox(f.At(x, 0.01, z+h/2), w/2, 0.006, h/2, math.Min(w, h)*0.3, g, g)
		if lit {
			hs2GlowFrom(m, k0)
		}
		m.SetMat(MatPaint)
	case 1:
		hs2NabArch(m, f, x, z, w, math.Max(0.01, h-w/2), lit)
	default:
		r := math.Min(w, h) / 2
		c := f.P(x, 0.0, z+r)
		m.SetMat(MatPaint)
		m.Torus(c, f.Y, r*1.05, r*0.2, 12, 5, s.Acc)
		m.SetMat(MatFlat)
		m.LatheAxis(c.Sub(f.Y.Mul(0.01)), f.Y, 0.014, [][2]float64{{0, r}, {1, r}}, 12, s.Glass.Scale(0.8), true)
		hs2GlowFrom(m, len(m.cur.F)-13)
		m.SetMat(MatPaint)
	}
}

func xscDoor(m *Mesh, s *xscSty, pc RGB, f Frame, x, w, h float64) {
	switch s.K {
	case 0:
		m.SetMat(MatPaint)
		m.BevelBox(f.At(x, 0.02, h/2+0.02), w/2+0.05, 0.03, h/2+0.04, 0.02, s.Acc, s.Acc)
		m.SetMat(MatFlat)
		m.BevelBox(f.At(x, 0.04, h/2), w/2, 0.02, h/2, 0.01, hexc(0x3a4048), hexc(0x3a4048))
		m.BevelBox(f.At(x, 0.062, h/2), 0.004, 0.003, h/2-0.01, 0.002, s.Trim, s.Trim)
		m.SetMat(MatPaint)
		for _, d := range []float64{-1, 1} {
			m.BevelBox(f.At(x+d*(w/2+0.09), 0.012, h*0.55), 0.022, 0.014, h*0.55, 0.006, pc, pc)
		}
	case 1:
		hs2NabArch(m, f, x, 0, w, h-w/2, false)
		m.SetMat(MatMetal)
		m.BevelBox(f.At(x, 0.036, (h-w/2)*0.5+0.01), w*0.4, 0.004, (h-w/2)*0.5+0.01, 0.003, s.Acc.Scale(0.85), s.Acc)
		m.SetMat(MatCloth)
		m.Face(pc, f.P(x-w*0.45, 0.045, h+w*0.25), f.P(x+w*0.45, 0.045, h+w*0.25), f.P(x+w*0.45, 0.045, h+w*0.05), f.P(x, 0.045, h-w*0.05), f.P(x-w*0.45, 0.045, h+w*0.05))
		m.SetMat(MatPaint)
	default:
		r := w / 2
		c := f.P(x, 0, r*0.9)
		m.SetMat(MatFlat)
		m.LatheAxis(c.Sub(f.Y.Mul(0.02)), f.Y, 0.04, [][2]float64{{0, r}, {1, r}}, 14, hexc(0x203038), true)
		m.SetMat(MatCeramic)
		m.Torus(c.Add(f.Y.Mul(0.02)), f.Y, r*1.04, r*0.16, 14, 6, s.Wall.Scale(0.95))
		m.SetMat(MatCloth)
		p := c.Add(f.Z.Mul(r * 1.3)).Add(f.Y.Mul(0.03))
		m.Face(pc, p.Add(f.X.Mul(-r*0.6)), p.Add(f.X.Mul(r*0.6)), p.Add(f.X.Mul(r*0.6)).Add(f.Z.Mul(-r*0.5)), p.Add(f.Z.Mul(-r*0.7)), p.Add(f.X.Mul(-r*0.6)).Add(f.Z.Mul(-r*0.5)))
		m.SetMat(MatPaint)
	}
}

func xscDome(m *Mesh, s *xscSty, p V3, r, h float64) {
	switch s.K {
	case 0:
		m.SetMat(MatPaint)
		m.LatheAxis(p, xscUp, h, [][2]float64{{0, r}, {0.25, r * 0.97}, {0.55, r * 0.8}, {0.8, r * 0.52}, {0.95, r * 0.22}, {1, 0}}, 20, s.Wall, false)
		hs2Ring(m, p.Add(v3(0, 0, h*0.2)), xscUp, r*0.95, 0.03, 20, s.Acc)
		m.LatheAxis(p.Add(v3(0, 0, h*0.92)), xscUp, h*0.25, [][2]float64{{0, r * 0.1}, {1, r * 0.06}}, 8, s.Trim, true)
	case 1:
		hs2NabDome(m, p, r, h, 8, r > 0.3, r*0.6)
	default:
		hs2GunShellHall(m, p, r*0.7, h*0.85, 8, 0, s.Acc)
		hs2GunBubbleDome(m, p, r, -r*0.12, 20, 0.32)
	}
}

func xscTank(m *Mesh, s *xscSty, p V3, r, h float64) {
	switch s.K {
	case 0:
		m.SetMat(MatPaint)
		m.LatheAxis(p, xscUp, h, [][2]float64{{0, r}, {0.85, r}, {0.95, r * 0.8}, {1, r * 0.3}}, 18, s.Wall, true)
		for _, z := range []float64{0.2, 0.7} {
			hs2Ring(m, p.Add(v3(0, 0, h*z)), xscUp, r*1.01, 0.04, 18, xscTC(z < 0.5, s.Acc, s.Trim))
		}
		m.SetMat(MatMetal)
		m.Tube(p.Add(v3(r*0.72, r*0.72, 0.02)), p.Add(v3(r*0.72, r*0.72, h*0.9)), 0.008, 4, s.Metal)
	case 1:
		m.SetMat(MatCut)
		m.LatheAxis(p, xscUp, h, [][2]float64{{0, r}, {1, r}}, 18, s.Wall, false)
		m.SetMat(MatMarble)
		for _, z := range []float64{0, 0.5, 0.98} {
			hs2Ring(m, p.Add(v3(0, 0, h*z)), xscUp, r*1.04, 0.035, 18, s.Trim)
		}
		hs2NabDome(m, p.Add(v3(0, 0, h)), r, r*0.85, 6, false, r*0.5)
	default:
		m.SetMat(MatCeramic)
		m.LatheAxis(p, xscUp, h, [][2]float64{{0, r * 0.6}, {0.15, r}, {0.55, r * 1.02}, {0.85, r * 0.75}, {1, 0}}, 16, s.Wall, false)
		for _, z := range []float64{0.2, 0.45} {
			hs2Ring(m, p.Add(v3(0, 0, h*z)), xscUp, r*1.02, 0.03, 16, s.Acc)
		}
		m.GlowDot(s.Glow, p.Add(v3(0, 0, h*1.0)), r*0.15)
	}
	m.SetMat(MatPaint)
}

func xscDish(m *Mesh, s *xscSty, p V3, h, r float64, dir V3) {
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), r*0.12, 8, s.Metal)
	top := p.Add(v3(0, 0, h))
	m.Sphere(top.X, top.Y, top.Z, r*0.18, 8, s.Metal.Scale(0.9))
	d := dir.Norm()
	col := xscTC(s.K == 1, s.Trim, s.Wall)
	m.SetMat(MatPaint)
	m.LatheAxis(top.Add(d.Mul(r*0.05)), d, r*0.45, [][2]float64{{0, r * 0.12}, {0.4, r * 0.6}, {1, r}}, 16, col, true)
	hs2Ring(m, top.Add(d.Mul(r*0.47)), d, r*1.01, r*0.08, 16, xscTC(s.K == 2, s.Acc, xscTC(s.K == 1, s.Acc, s.Acc)))
	m.SetMat(MatMetal)
	m.Tube(top.Add(d.Mul(r*0.3)), top.Add(d.Mul(r*0.9)), r*0.04, 4, s.Metal)
	m.GlowDot(s.Glow, top.Add(d.Mul(r*0.92)), r*0.08)
	m.SetMat(MatPaint)
}

func xscPad(m *Mesh, s *xscSty, p V3, r float64) {
	switch s.K {
	case 0:
		m.SetMat(MatCeramic)
		m.LatheAxis(p, xscUp, 0.04, [][2]float64{{0, r}, {1, r * 0.97}}, 24, s.Trim, true)
		m.SetMat(MatPaint)
		hs2Ring(m, p.Add(v3(0, 0, 0.042)), xscUp, r*0.8, 0.004, 24, s.Acc)
		m.LatheAxis(p.Add(v3(0, 0, 0.04)), xscUp, 0.004, [][2]float64{{0, r * 0.8}, {1, r * 0.8}}, 24, s.Acc, true)
		m.LatheAxis(p.Add(v3(0, 0, 0.044)), xscUp, 0.003, [][2]float64{{0, r * 0.7}, {1, r * 0.7}}, 24, s.Trim, true)
		m.BevelBox(WorldFrame().At(p.X, p.Y, 0.048), r*0.35, r*0.06, 0.003, 0.002, s.Acc, s.Acc)
	case 1:
		m.SetMat(MatMarble)
		m.LatheAxis(p, xscUp, 0.05, [][2]float64{{0, r}, {1, r * 0.97}}, 24, s.Base, true)
		m.SetMat(MatMetal)
		hs2Ring(m, p.Add(v3(0, 0, 0.052)), xscUp, r*0.85, 0.004, 24, s.Acc)
		m.LatheAxis(p.Add(v3(0, 0, 0.05)), xscUp, 0.004, [][2]float64{{0, r * 0.86}, {1, r * 0.86}}, 24, s.Acc, true)
		m.SetMat(MatMarble)
		m.LatheAxis(p.Add(v3(0, 0, 0.054)), xscUp, 0.003, [][2]float64{{0, r * 0.78}, {1, r * 0.78}}, 24, s.Base, true)
	default:
		m.SetMat(MatCeramic)
		m.ExtrudeZ(WorldFrame().At(p.X, p.Y, 0), xscPetal(r, r, 0.04, 8, 24), 0, 0.05, 0.02, s.Base.Scale(0.85), s.Wall.Scale(0.9))
	}
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		m.GlowDot(s.Glow, p.Add(v3(math.Cos(a)*r*0.92, math.Sin(a)*r*0.92, 0.06)), 0.02)
	}
	m.SetMat(MatPaint)
}

func xscStack(m *Mesh, s *xscSty, p V3, r, h float64) {
	switch s.K {
	case 0:
		m.SetMat(MatPaint)
		m.LatheAxis(p, xscUp, h, [][2]float64{{0, r * 1.2}, {0.15, r}, {1, r * 0.9}}, 12, s.Wall, false)
		hs2Ring(m, p.Add(v3(0, 0, h*0.82)), xscUp, r*0.93, 0.04, 12, s.Acc)
		m.SetMat(MatFlat)
		m.LatheAxis(p.Add(v3(0, 0, h-0.01)), xscUp, 0.012, [][2]float64{{0, r * 0.7}, {1, r * 0.7}}, 12, hexc(0x202224), true)
	case 1:
		m.SetMat(MatCut)
		m.LatheAxis(p, xscUp, h, [][2]float64{{0, r}, {1, r * 0.92}}, 12, s.Wall, false)
		m.SetMat(MatMetal)
		m.LatheAxis(p.Add(v3(0, 0, h)), xscUp, r*0.6, [][2]float64{{0, r * 1.1}, {0.5, r * 1.15}, {1, r * 0.5}}, 12, s.Roof, true)
		hs2Ring(m, p.Add(v3(0, 0, h-0.02)), xscUp, r*1.02, 0.03, 12, s.Acc)
	default:
		hs2GunStalk(m, p, p.Add(v3(0, 0, h)), p.Add(v3(0.05, 0.05, h*0.5)), r, r*0.75)
		m.SetMat(MatFlat)
		m.LatheAxis(p.Add(v3(0, 0, h-0.005)), xscUp, 0.01, [][2]float64{{0, r * 0.55}, {1, r * 0.55}}, 10, hexc(0x1a2a20), true)
	}
	m.SetMat(MatPaint)
}

func xscCrystal(m *Mesh, p V3, k float64, col RGB) {
	m.SetMat(MatCrystal)
	k0 := len(m.cur.F)
	for i := 0; i < 5; i++ {
		a := float64(i) * 1.26
		q := p.Add(v3(math.Cos(a)*k*0.25, math.Sin(a)*k*0.25, 0))
		ax := v3(math.Cos(a)*0.35, math.Sin(a)*0.35, 1).Norm()
		if i == 0 {
			q, ax = p, xscUp
		}
		l := k * ternF(i == 0, 1, 0.6)
		m.LatheAxis(q, ax, l, [][2]float64{{0, k * 0.1}, {0.75, k * 0.12}, {1, 0}}, 6, col, true)
	}
	hs2GlowFrom(m, k0)
	m.SetMat(MatPaint)
}

func xscFence(m *Mesh, s *xscSty, pts []V3, h float64) {
	col := xscTC(s.K == 0, s.Trim, xscTC(s.K == 1, s.Trim, s.Acc))
	m.SetMat(ternMat(s.K == 1, MatMarble, MatPaint))
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		l := b.Sub(a).Len()
		n := max(1, int(l/0.3))
		for k := 0; k <= n; k++ {
			p := lerp3(a, b, float64(k)/float64(n))
			if s.K == 2 {
				m.LatheAxis(p, xscUp, h, [][2]float64{{0, 0.025}, {0.8, 0.02}, {1, 0}}, 5, col, false)
			} else {
				m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z+h/2), 0.02, 0.02, h/2, 0.006, col, col)
			}
		}
		f := FrameAlong(a, b, xscUp)
		for _, z := range []float64{h * 0.45, h * 0.85} {
			if s.K == 2 {
				m.Tube(a.Add(v3(0, 0, z)), b.Add(v3(0, 0, z)), 0.01, 5, col.Scale(0.9))
			} else {
				m.BevelBox(f.At(l/2, 0, z), l/2, 0.01, 0.012, 0.004, col.Scale(0.95), col)
			}
		}
	}
	m.SetMat(MatPaint)
}

func xscEmblem(m *Mesh, s *xscSty, f Frame, x, z, r float64) {
	g := Frame{f.P(x, 0.005, z), f.X, f.Y, f.Z}
	switch s.K {
	case 0:
		hs1RepWheel(m, g, r, s.Acc, s.Wall)
	case 1:
		m.SetMat(MatMetal)
		hs1Disc(m, g, 0, r, 0.012, 16, s.Acc)
		hs1Disc(m, g, 0.012, r*0.7, 0.006, 16, s.Glass)
		m.Stud(g.O.Add(g.Y.Mul(0.02)), g.Y, r*0.3, 0.01, s.Acc)
	default:
		m.SetMat(MatPaint)
		m.Torus(g.O, g.Y, r, r*0.18, 14, 5, s.Acc)
		m.GlowDot(s.Glow, g.O.Add(g.Y.Mul(0.01)), r*0.4)
	}
	m.SetMat(MatPaint)
}

func xscGlowRing(m *Mesh, c, ax V3, r, w float64, col RGB) {
	m.SetMat(MatFlat)
	k := len(m.cur.F)
	m.Torus(c, ax, r, w, 16, 5, col)
	hs2GlowFrom(m, k)
	m.SetMat(MatPaint)
}

func xscTC(c bool, a, b RGB) RGB {
	if c {
		return a
	}
	return b
}

func ternV3(b bool, x, y V3) V3 {
	if b {
		return x
	}
	return y
}

var (
	xseBWall  = hexc(0x2e2a32)
	xseBWall2 = hexc(0x3e3844)
	xseBWinC  = hexc(0xff4a30)
	xseBFire  = hexc(0xff8030)
	xseBDk    = hexc(0x0e0a0c)
)

func xseBBase(m *Mesh, cx, cy, w, d, h float64) {
	m.SetMat(MatMarble)
	m.ExtrudeZ(WorldFrame().At(cx, cy, 0), secOctC(w, d, math.Min(w, d)*0.1), 0, h, 0.03, xseBWall2, xseBWall2.Scale(1.1))
	m.SetMat(MatPaint)
	hs3Batter(m, cx, cy, w/2+0.005, d/2+0.005, h*0.55, h*0.85, 0, math.Min(w, d)*0.05, hs3BSGold, false)
}

func xseBWin(m *Mesh, p, n V3, w, h float64) {
	n = v3(n.X, n.Y, 0).Norm()
	u := v3(-n.Y, n.X, 0).Mul(w / 2)
	q := p.Add(n.Mul(0.008))
	m.SetMat(MatFlat)
	m.Glow(xseBWinC.Scale(0.8), q.Sub(u), q.Add(u), q.Add(u).Add(v3(0, 0, h*0.78)), q.Add(v3(0, 0, h)), q.Sub(u).Add(v3(0, 0, h*0.78)))
	m.SetMat(MatPaint)
	m.BevelBox(Frame{q.Add(v3(0, 0, -0.012)), u.Norm(), n, v3(0, 0, 1)}, w/2+0.02, 0.012, 0.01, 0.004, hs3BSGold.Scale(0.85), hs3BSGold)
}

func xseBWins(m *Mesh, cx, cy, hx, hy, z, h float64, n int, skip bool) {
	ww := math.Min(0.1, h*0.22)
	for k := 0; k < n; k++ {
		t := (float64(k) + 0.5) / float64(n)
		s := -0.75 + 1.5*t
		if !(skip && math.Abs(s) < 0.25) {
			xseBWin(m, v3(cx+hx-0.012, cy+s*hy, z+h*0.28), v3(1, 0, 0), ww, h*0.42)
		}
		xseBWin(m, v3(cx+s*hx, cy+hy-0.012, z+h*0.28), v3(0, 1, 0), ww, h*0.42)
	}
}

func xseBDoor(m *Mesh, p V3, w, h float64) {
	W := WorldFrame()
	m.SetMat(MatPaint)
	m.BevelBox(W.At(p.X, p.Y, p.Z+h/2), 0.035, w+0.05, h/2+0.03, 0.012, hs3BSGold.Scale(0.85), hs3BSGold)
	m.Extrude(Frame{p.Add(v3(0.02, 0, h)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-w - 0.05, 0}, {w + 0.05, 0}, {0, w * 0.8}}, -0.02, 0.02, 0.005, hs3BSGold.Scale(0.85), hs3BSGold)
	m.SetMat(MatFlat)
	m.BevelBox(W.At(p.X+0.03, p.Y, p.Z+h/2-0.02), 0.02, w-0.02, h/2-0.03, 0.008, xseBDk, xseBDk)
	m.Glow(xseBWinC.Scale(0.5), p.Add(v3(0.052, -w+0.06, 0.02)), p.Add(v3(0.052, w-0.06, 0.02)), p.Add(v3(0.052, w-0.06, h-0.08)), p.Add(v3(0.052, -w+0.06, h-0.08)))
}

func xseBObelisk(m *Mesh, p V3, h, r float64) {
	m.SetMat(MatMarble)
	m.ExtrudeZ(WorldFrame().At(p.X, p.Y, p.Z), secOctC(r*2.8, r*2.8, r*0.5), 0, r, 0.02, xseBWall2, hs3BSGold)
	hs3Batter(m, p.X, p.Y, r, r, p.Z+r, p.Z+r+h, r*0.45, r*0.15, xseBWall, false)
	m.SetMat(MatPaint)
	m.LatheAxis(p.Add(v3(0, 0, r+h)), v3(0, 0, 1), r*1.2, [][2]float64{{0, r * 0.7}, {1, 0}}, 4, hs3BSGold, true)
	m.SetMat(MatFlat)
	m.Glow(xseBWinC.Scale(0.7), p.Add(v3(r*0.97, -r*0.25, r+h*0.2)), p.Add(v3(r*0.97, r*0.25, r+h*0.2)), p.Add(v3(r*0.6, r*0.12, r+h*0.8)), p.Add(v3(r*0.6, -r*0.12, r+h*0.8)))
	m.GlowDot(xseBWinC, p.Add(v3(0, 0, r+h+r*1.35)), r*0.3)
}

func xseBBrazier(m *Mesh, p V3, h float64) {
	m.SetMat(MatPaint)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, h * 0.2}, {0.2, h * 0.12}, {0.8, h * 0.12}, {1, h * 0.27}}, 10, hs3BSGold.Scale(0.8), true)
	m.SetMat(MatFlat)
	m.GlowDot(xseBFire, p.Add(v3(0, 0, h*1.12)), h*0.2)
}

func xseBBanner(m *Mesh, p, n V3, w, h float64, pc RGB) {
	n = n.Norm()
	u := v3(-n.Y, n.X, 0).Mul(w / 2)
	q := p.Add(n.Mul(0.012))
	m.SetMat(MatCloth)
	m.Face(pc, q.Sub(u), q.Add(u), q.Add(u).Add(v3(0, 0, -h*0.82)), q.Add(v3(0, 0, -h)), q.Sub(u).Add(v3(0, 0, -h*0.82)))
	m.Face(hs3BSGold, q.Sub(u).Add(n.Mul(0.002)), q.Add(u).Add(n.Mul(0.002)), q.Add(u).Add(v3(0, 0, -0.04)).Add(n.Mul(0.002)), q.Sub(u).Add(v3(0, 0, -0.04)).Add(n.Mul(0.002)))
	m.SetMat(MatPaint)
}

func xseBSpire(m *Mesh, p V3, r, h float64) {
	m.SetMat(MatMarble)
	hs3Batter(m, p.X, p.Y, r, r, p.Z, p.Z+h, r*0.4, r*0.15, xseBWall2, true)
	m.SetMat(MatPaint)
	m.ExtrudeZ(WorldFrame().At(p.X, p.Y, p.Z+h), secOctC(r*1.4, r*1.4, r*0.2), 0, r*0.15, 0.01, hs3BSGold.Scale(0.9), hs3BSGold)
	m.LatheAxis(p.Add(v3(0, 0, h+r*0.15)), v3(0, 0, 1), r*1.5, [][2]float64{{0, r * 0.4}, {0.3, r * 0.3}, {1, 0}}, 8, hs3BSGold, true)
	m.SetMat(MatFlat)
	for _, n := range []V3{v3(1, 0, 0), v3(0, 1, 0)} {
		sd := v3(-n.Y, n.X, 0)
		m.Glow(xseBWinC.Scale(0.7), p.Add(n.Mul(r+0.004)).Add(sd.Mul(-r*0.15)).Add(v3(0, 0, h*0.12)), p.Add(n.Mul(r+0.004)).Add(sd.Mul(r*0.15)).Add(v3(0, 0, h*0.12)), p.Add(n.Mul(r*0.62+0.004)).Add(sd.Mul(r*0.08)).Add(v3(0, 0, h*0.9)), p.Add(n.Mul(r*0.62+0.004)).Add(sd.Mul(-r*0.08)).Add(v3(0, 0, h*0.9)))
	}
	m.GlowDot(xseBWinC, p.Add(v3(0, 0, h+r*1.75)), r*0.25)
}

func xseBDome(m *Mesh, p V3, r float64, col RGB) {
	m.SetMat(MatPaint)
	m.LatheAxis(p, v3(0, 0, 1), r*0.12, [][2]float64{{0, r * 1.08}, {1, r * 1.05}}, 16, hs3BSGold.Scale(0.85), true)
	hs2Dome(m, p.Add(v3(0, 0, r*0.12)), v3(0, 0, 1), r, r*0.85, 16, 0.4, col)
	m.LatheAxis(p.Add(v3(0, 0, r*0.95)), v3(0, 0, 1), r*0.5, [][2]float64{{0, r * 0.1}, {0.4, r * 0.06}, {1, 0}}, 8, hs3BSGold, true)
}

func xseBTank(m *Mesh, p V3, r, h float64) {
	m.SetMat(MatPaint)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r * 1.05}, {0.05, r}, {1, r}}, 16, xseBWall2, false)
	hs2Ring(m, p.Add(v3(0, 0, h*0.25)), v3(0, 0, 1), r*1.02, 0.035, 16, hs3BSGold.Scale(0.85))
	hs2Ring(m, p.Add(v3(0, 0, h*0.7)), v3(0, 0, 1), r*1.02, 0.05, 16, hs3BSRed)
	hs2Dome(m, p.Add(v3(0, 0, h)), v3(0, 0, 1), r, r*0.55, 16, 0, hs3BSGold.Scale(0.85))
}

func xseBPad(m *Mesh, p V3, r float64) {
	m.SetMat(MatMarble)
	m.LatheAxis(p, v3(0, 0, 1), 0.06, [][2]float64{{0, r * 1.02}, {1, r}}, 24, xseBWall, true)
	m.SetMat(MatPaint)
	m.Torus(p.Add(v3(0, 0, 0.062)), v3(0, 0, 1), r*0.85, r*0.025, 24, 3, hs3BSGold)
	m.Torus(p.Add(v3(0, 0, 0.062)), v3(0, 0, 1), r*0.55, r*0.015, 24, 3, hs3BSRed)
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		m.GlowDot(xseBWinC, p.Add(v3(math.Cos(a)*r*0.94, math.Sin(a)*r*0.94, 0.075)), 0.03)
	}
	hs3BSEmblem(m, p.Add(v3(0, 0, 0.065)), v3(0, 0, 1), r*0.35)
}

func xseBLamp(m *Mesh, p V3, h float64) {
	m.SetMat(MatPaint)
	m.Tube(p, p.Add(v3(0, 0, h)), 0.02, 6, xseBWall2)
	m.LatheAxis(p.Add(v3(0, 0, h)), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.03}, {0.5, 0.045}, {1, 0}}, 6, hs3BSGold, true)
	m.GlowDot(xseBWinC, p.Add(v3(0, 0, h+0.03)), 0.035)
}

func xseBRail(m *Mesh, a, b V3, h float64) {
	n := int(b.Sub(a).Len()/0.3) + 1
	m.SetMat(MatPaint)
	for i := 0; i <= n; i++ {
		q := lerp3(a, b, float64(i)/float64(n))
		m.Tube(q, q.Add(v3(0, 0, h)), 0.014, 5, xseBWall2)
		m.Stud(q.Add(v3(0, 0, h)), v3(0, 0, 1), 0.022, 0.02, hs3BSGold)
	}
	m.Tube(a.Add(v3(0, 0, h)), b.Add(v3(0, 0, h)), 0.01, 5, hs3BSGold.Scale(0.9))
	m.Tube(a.Add(v3(0, 0, h*0.5)), b.Add(v3(0, 0, h*0.5)), 0.007, 4, hs3BSGold.Scale(0.8))
}

func xseBCrates(m *Mesh, p V3, yaw float64) {
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(yaw)
	for i, q := range [][3]float64{{0, 0, 0}, {0, 0.22, 0}, {0.02, 0.1, 0.2}} {
		cf := f.At(q[0], q[1], q[2]+0.1)
		m.SetMat(MatPaint)
		m.BevelBox(cf, 0.1, 0.1, 0.1, 0.012, xseBWall2.Scale(1.1), xseBWall2.Scale(1.2))
		m.BevelBox(cf, 0.102, 0.102, 0.016, 0.004, hs3BSGold.Scale(0.8), hs3BSGold.Scale(0.85))
		if i < 2 {
			hs3BSEmblem(m, cf.P(0.104, 0, 0.03), f.X, 0.05)
		}
	}
}

func xseBGround(m *Mesh, s float64) {
	m.SetMat(MatMarble)
	m.BevelBox(WorldFrame().At(s/2, s/2, 0.025), s*0.49, s*0.49, 0.025, 0.01, xseBWall2, xseBWall2.Scale(1.05))
	m.SetMat(MatPaint)
	hs3Batter(m, s/2, s/2, s*0.49+0.004, s*0.49+0.004, 0.03, 0.05, 0, 0.02, hs3BSGold.Scale(0.85), false)
}

func xseBHouse(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.06*a
	xseBBase(m, s/2, s/2, s*0.92, s*0.92, 0.08)
	cx, cy := s*0.46, s*0.48
	h1 := 0.55 * g
	hs3BSTier(m, cx, cy, 0.6, 0.62, 0.08, h1, xseBWall)
	xseBWins(m, cx, cy, 0.6-0.015, 0.62-0.015, 0.08, h1, 3, true)
	z := 0.08 + h1 + 0.045
	if c.Age >= 1 {
		h2 := 0.35 * g
		hs3BSTier(m, cx-0.08, cy, 0.38, 0.42, z, h2, xseBWall)
		xseBWins(m, cx-0.08, cy, 0.38-0.012, 0.42-0.012, z, h2, 2, false)
		z += h2 + 0.045
	}
	xseBSpire(m, v3(cx-0.15, cy-0.1, z), 0.08, 0.35+0.08*a)
	xseBDoor(m, v3(cx+0.6, cy, 0.08), 0.13, 0.36)
	xseBBanner(m, v3(cx+0.6, cy+0.38, 0.08+h1-0.04), v3(1, 0, 0), 0.14, 0.3, c.PC)
	xseBBrazier(m, v3(s*0.9, s*0.25, 0.08), 0.24)
	xseBBrazier(m, v3(s*0.9, s*0.72, 0.08), 0.24)
}

func xseBCarbon(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	xseBGround(m, s)
	cx, cy := s*0.4, s*0.5
	hx, hy := 0.55, 0.7
	h := 0.8 + 0.05*a
	for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
		p := v3(cx+q[0]*(hx-0.06), cy+q[1]*(hy-0.06), 0.05)
		m.SetMat(MatMarble)
		m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, 0.07}, {0.08, 0.05}, {0.92, 0.05}, {1, 0.07}}, 8, xseBWall2, true)
		m.SetMat(MatPaint)
		hs2Ring(m, p.Add(v3(0, 0, h*0.85)), v3(0, 0, 1), 0.055, 0.03, 8, hs3BSGold)
	}
	m.SetMat(MatMarble)
	m.BevelBox(W.At(cx, cy, 0.05+h+0.05), hx+0.05, hy+0.05, 0.05, 0.015, xseBWall, xseBWall.Scale(1.1))
	m.SetMat(MatPaint)
	hs3Batter(m, cx, cy, hx+0.06, hy+0.06, 0.05+h+0.08, 0.05+h+0.12, 0, 0.05, hs3BSGold, false)
	hs3Batter(m, cx, cy, hx+0.055, hy+0.055, 0.05+h+0.02, 0.05+h+0.06, 0, 0.05, hs3BSRed, false)
	m.SetMat(MatMarble)
	m.LatheAxis(v3(cx, cy, 0.05+h+0.12), v3(0, 0, 1), 0.3, [][2]float64{{0, 0.35}, {1, 0.05}}, 4, xseBWall2, true)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cx, cy, 0.05+0.22), 0.28, 0.32, 0.22, 0.03, xseBWall2, xseBWall2.Scale(1.1))
	m.LatheAxis(v3(cx-0.2, cy, 0.05+0.55), v3(1, 0, 0), 0.4, [][2]float64{{0, 0.15}, {0.1, 0.17}, {0.9, 0.17}, {1, 0.15}}, 14, xseBWall, true)
	hs2Ring(m, v3(cx, cy, 0.05+0.55), v3(1, 0, 0), 0.175, 0.05, 14, hs3BSGold.Scale(0.85))
	m.SetMat(MatFlat)
	m.BevelBox(W.At(cx+0.285, cy, 0.05+0.18), 0.01, 0.18, 0.1, 0.005, xseBDk, xseBDk)
	m.Glow(xseBFire.Scale(0.9), v3(cx+0.297, cy-0.15, 0.05+0.1), v3(cx+0.297, cy+0.15, 0.05+0.1), v3(cx+0.297, cy+0.15, 0.05+0.26), v3(cx+0.297, cy-0.15, 0.05+0.26))
	xseBTank(m, v3(s*0.82, s*0.82, 0.05), 0.12, 1.1+0.1*a)
	m.SetMat(MatFlat)
	m.GlowDot(xseBFire, v3(s*0.82, s*0.82, 0.05+1.2+0.1*a), 0.06)
	m.SetMat(MatRock)
	for i := 0; i < 6; i++ {
		q := v3(s*0.72+0.12*float64(i%3), s*0.18+0.1*float64(i/3), 0.05)
		hs2Blob(m, q, 0.1, 0.1+0.04*float64(i%3), 7, xseWCarbon.Scale(0.9+0.1*float64(i%2)))
	}
	xseBCrates(m, v3(s*0.1, s*0.12, 0.05), 0.2)
	xseBBanner(m, v3(cx+hx+0.05, cy-0.4, 0.05+h+0.08), v3(1, 0, 0), 0.14, 0.32, c.PC)
}

func xseBOre(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	xseBGround(m, s)
	cx, cy := s*0.38, s*0.42
	h := 0.55 + 0.05*a
	hs3BSTier(m, cx, cy, 0.5, 0.52, 0.05, h, xseBWall)
	xseBWins(m, cx, cy, 0.49, 0.51, 0.05, h, 2, true)
	xseBDoor(m, v3(cx+0.5, cy, 0.05), 0.16, 0.36)
	xseBBanner(m, v3(cx+0.5, cy-0.36, 0.05+h-0.05), v3(1, 0, 0), 0.12, 0.28, c.PC)
	hp := v3(s*0.78, s*0.72, 0.05)
	m.SetMat(MatPaint)
	for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
		m.Tube(hp.Add(v3(q[0]*0.15, q[1]*0.15, 0)), hp.Add(v3(q[0]*0.13, q[1]*0.13, 0.6)), 0.022, 5, xseBWall2)
	}
	m.LatheAxis(hp.Add(v3(0, 0, 0.45)), v3(0, 0, 1), 0.42, [][2]float64{{0, 0.06}, {0.5, 0.2}, {1, 0.26}}, 8, hs3BSGold.Scale(0.75), false)
	m.SetMat(MatRock)
	hs2Blob(m, hp.Add(v3(0, 0, 0.78)), 0.2, 0.12, 8, xseWOre)
	a0, a1 := hp.Add(v3(0, 0, 0.42)), v3(cx+0.3, cy+0.5, 0.05+h-0.05)
	cf := FrameAlong(a0, a1, v3(0, 0, 1))
	L := a1.Sub(a0).Len()
	m.SetMat(MatPaint)
	m.BevelBox(cf.At(L/2, 0, 0), L/2, 0.08, 0.03, 0.01, xseBWall2, xseBWall2.Scale(1.2))
	m.BevelBox(cf.At(L/2, 0, 0.032), L/2, 0.085, 0.006, 0.003, hs3BSGold.Scale(0.8), hs3BSGold.Scale(0.8))
	m.SetMat(MatRock)
	for i := 0; i < 5; i++ {
		q := v3(s*0.72+0.12*float64(i%3), s*0.2+0.12*float64(i/3), 0.05)
		hs2Blob(m, q, 0.12, 0.12+0.03*float64(i%2), 7, xseWOre.Scale(0.85+0.1*float64(i%3)))
	}
	vp := v3(s*0.14, s*0.86, 0.05)
	m.SetMat(MatMarble)
	m.BevelBox(W.At(vp.X, vp.Y, 0.05+0.08), 0.16, 0.16, 0.08, 0.015, xseBWall2, hs3BSGold)
	m.SetMat(MatCrystal)
	n0 := len(m.cur.F)
	for i := 0; i < 5; i++ {
		q := vp.Add(v3(-0.08+0.04*float64(i), -0.05+0.04*float64(i%3), 0.16))
		m.LatheAxis(q, v3(0.12*float64(i%2)-0.06, 0.05, 1).Norm(), 0.15+0.04*float64(i%2), [][2]float64{{0, 0.035}, {0.7, 0.04}, {1, 0}}, 6, xseWNova, true)
	}
	hs2GlowFrom(m, n0)
	m.SetMat(MatGlass)
	n1 := len(m.cur.F)
	m.BevelBox(W.At(vp.X, vp.Y, 0.05+0.28), 0.15, 0.15, 0.12, 0.01, hexc(0x6a8aa0), hexc(0x7a9ab0))
	hs2AlphaFrom(m, n1, 0.35)
}

func xseBFood(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	xseBGround(m, s)
	cx, cy := s*0.36, s*0.4
	h := 0.6 + 0.05*a
	hs3BSTier(m, cx, cy, 0.5, 0.55, 0.05, h, xseBWall)
	xseBWins(m, cx, cy, 0.49, 0.54, 0.05, h, 3, true)
	xseBDoor(m, v3(cx+0.5, cy, 0.05), 0.2, 0.4)
	m.SetMat(MatMarble)
	m.LatheAxis(v3(cx, cy, 0.05+h+0.05), v3(0, 0, 1), 0.25, [][2]float64{{0, 0.38}, {1, 0.04}}, 4, xseBWall2, true)
	for i, p := range []V3{v3(s*0.8, s*0.62, 0.05), v3(s*0.45, s*0.84, 0.05)} {
		hh := 0.95 + 0.08*a - 0.12*float64(i)
		xseBTank(m, p, 0.2, hh)
		m.SetMat(MatPaint)
		m.Tube(p.Add(v3(0, 0, hh*0.85)), v3(cx, cy, hh*0.85), 0.03, 8, hs3BSGold.Scale(0.8))
	}
	m.SetMat(MatPaint)
	for i, q := range []V3{v3(s*0.82, s*0.16, 0.05), v3(s*0.82, s*0.28, 0.05), v3(s*0.82, s*0.22, 0.18)} {
		m.BevelBox(W.At(q.X, q.Y, q.Z+0.065).Yaw(0.1*float64(i)), 0.06, 0.06, 0.065, 0.01, hexc(0x6a4a3a), hexc(0x7a5a44))
	}
	xseBBanner(m, v3(cx+0.5, cy-0.38, 0.05+h-0.05), v3(1, 0, 0), 0.12, 0.3, c.PC)
}

func xseBFarm(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := WorldFrame()
	m.SetMat(MatGround)
	m.BevelBox(W.At(s/2, s/2, 0.015), s*0.49, s*0.49, 0.015, 0.01, hexc(0x3a3028), hexc(0x40362c))
	nr := 4 + ternI(c.Age >= 2, 1, 0)
	for i := 0; i < nr; i++ {
		y := s*0.14 + float64(i)*(s*0.72)/float64(nr-1)
		m.SetMat(MatMarble)
		m.BevelBox(W.At(s*0.5, y, 0.08), s*0.38, 0.12, 0.06, 0.015, xseBWall2, hexc(0x3a2c22))
		m.SetMat(MatPaint)
		m.BevelBox(W.At(s*0.5, y, 0.138), s*0.38+0.005, 0.125, 0.006, 0.003, hs3BSGold.Scale(0.8), hs3BSGold.Scale(0.85))
		m.SetMat(MatLeaf)
		for j := 0; j < 7; j++ {
			x := s*0.18 + float64(j)*s*0.64/6
			hs2Blob(m, v3(x, y, 0.14), 0.08, 0.13+0.04*float64((i+j)%3), 6, hs2YamLeaf.Scale(0.85+0.08*float64((i*3+j)%3)))
		}
	}
	m.SetMat(MatFlat)
	m.Face(xseZWater, v3(s*0.06, s*0.06, 0.032), v3(s*0.94, s*0.06, 0.032), v3(s*0.94, s*0.09, 0.032), v3(s*0.06, s*0.09, 0.032))
	for _, q := range [][2]float64{{0.04, 0.04}, {0.96, 0.04}, {0.96, 0.96}, {0.04, 0.96}} {
		xseBLamp(m, v3(s*q[0], s*q[1], 0.03), 0.5)
	}
	m.SetMat(MatPaint)
	m.Tube(v3(s*0.96, s*0.96, 0.5), v3(s*0.96, s*0.96, 0.85), 0.012, 5, hs3BSGold)
	m.SetMat(MatCloth)
	m.Face(c.PC, v3(s*0.96, s*0.96, 0.85), v3(s*0.96, s*0.8, 0.82), v3(s*0.96, s*0.8, 0.7), v3(s*0.96, s*0.96, 0.72))
}

func xseBDock(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	m.SetMat(MatFlat)
	m.Face(xseZWater, v3(0.05, 0.05, 0.005), v3(s-0.05, 0.05, 0.005), v3(s-0.05, s-0.05, 0.005), v3(0.05, s-0.05, 0.005))
	dz := 0.22
	m.SetMat(MatMarble)
	m.BevelBox(W.At(s*0.16, s*0.5, dz-0.05), s*0.14, s*0.46, 0.05, 0.01, xseBWall2, xseBWall2.Scale(1.1))
	for _, y := range []float64{s * 0.12, s * 0.88} {
		m.BevelBox(W.At(s*0.6, y, dz-0.05), s*0.36, 0.17, 0.05, 0.01, xseBWall2, xseBWall2.Scale(1.1))
		m.SetMat(MatPaint)
		m.BevelBox(W.At(s*0.6, y, dz-0.02), s*0.36+0.004, 0.174, 0.012, 0.004, hs3BSGold.Scale(0.85), hs3BSGold.Scale(0.85))
		m.SetMat(MatMarble)
	}
	for _, x := range []float64{0.3, 0.55, 0.8, 0.95} {
		for _, y := range []float64{0.06, 0.18, 0.82, 0.94} {
			m.LatheAxis(v3(s*x, s*y, -0.1), v3(0, 0, 1), dz, [][2]float64{{0, 0.045}, {1, 0.045}}, 8, xseBWall, true)
		}
	}
	dcx, dcy := s*0.55, s*0.5
	hb := 0.9 + 0.08*a
	for _, x := range []float64{-0.7, -0.23, 0.23, 0.7} {
		for _, d := range []float64{-1, 1} {
			m.SetMat(MatMarble)
			m.LatheAxis(v3(dcx+x, dcy+d*0.82, dz), v3(0, 0, 1), hb, [][2]float64{{0, 0.06}, {0.1, 0.045}, {0.9, 0.045}, {1, 0.06}}, 8, xseBWall2, true)
		}
	}
	hs3BSTier(m, dcx, dcy, 0.85, 0.9, dz+hb, 0.12, xseBWall)
	m.SetMat(MatMarble)
	m.LatheAxis(v3(dcx, dcy, dz+hb+0.16), v3(0, 0, 1), 0.4+0.05*a, [][2]float64{{0, 0.95}, {1, 0.1}}, 4, xseBWall2, true)
	xseBSpire(m, v3(dcx, dcy, dz+hb+0.5+0.05*a), 0.07, 0.3)
	m.SetMat(MatPaint)
	m.LoftF(WorldFrame().At(dcx, dcy, 0.08), []float64{-0.7, -0.5, 0.2, 0.75}, [][][2]float64{secOctC(0.3, 0.18, 0.06), secOctC(0.44, 0.26, 0.08), secOctC(0.4, 0.24, 0.08), secOctC(0.04, 0.06, 0.01)}, xseBWall2, true)
	m.BevelBox(WorldFrame().At(dcx-0.1, dcy, 0.24), 0.35, 0.215, 0.012, 0.004, hs3BSGold.Scale(0.85), hs3BSGold.Scale(0.85))
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		x := dcx - 0.4 + float64(i)*0.25
		m.TubePath([]V3{v3(x, dcy-0.22, 0.3), v3(x, dcy-0.18, 0.45), v3(x, dcy+0.18, 0.45), v3(x, dcy+0.22, 0.3)}, 0.012, 0.012, 4, hs3Steel)
	}
	for i, q := range [][2]float64{{0.88, 0.12}, {0.88, 0.88}} {
		if i == 1 && c.Age < 1 {
			continue
		}
		p := v3(s*q[0], s*q[1], dz)
		h := 1.25 + 0.1*a - 0.1*float64(i)
		d := v3(-0.4, ternF(i == 0, 1, -1), 0).Norm()
		m.SetMat(MatPaint)
		m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, 0.09}, {1, 0.06}}, 8, xseBWall2, true)
		hs2Ring(m, p.Add(v3(0, 0, h*0.5)), v3(0, 0, 1), 0.08, 0.04, 8, hs3BSGold.Scale(0.85))
		m.Tube(p.Add(v3(0, 0, h)).Sub(d.Mul(0.3)), p.Add(v3(0, 0, h)).Add(d.Mul(0.85)), 0.035, 6, hs3BSGold.Scale(0.8))
		m.BevelBox(Frame{p.Add(v3(0, 0, h-0.02)).Sub(d.Mul(0.3)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}, 0.07, 0.07, 0.06, 0.01, xseBWall, xseBWall)
		hk := p.Add(v3(0, 0, h)).Add(d.Mul(0.75))
		m.Tube(hk, hk.Add(v3(0, 0, -h*0.5)), 0.005, 4, hs2Black)
		xseBCrates(m, hk.Add(v3(-0.1, -0.1, -h*0.5-0.2)), 0)
	}
	xseBLamp(m, v3(s*0.96, s*0.3, dz), 0.45)
	xseBLamp(m, v3(s*0.96, s*0.7, dz), 0.45)
	for _, d := range []float64{-1, 1} {
		xseBBanner(m, v3(dcx+0.7, dcy+d*0.82, dz+hb-0.02), v3(1, 0, 0), 0.14, 0.38, c.PC)
	}
}

func xseBMech(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.07*a
	W := WorldFrame()
	xseBBase(m, s/2, s/2, s*0.96, s*0.96, 0.1)
	cx, cy := s*0.4, s*0.46
	h1, h2 := 0.85*g, 0.4*g
	hs3BSTier(m, cx, cy, 0.95, 0.9, 0.1, h1, xseBWall)
	hs3BSTier(m, cx-0.1, cy, 0.7, 0.65, 0.1+h1+0.045, h2, xseBWall)
	xseBWins(m, cx, cy, 0.94, 0.89, 0.1, h1, 4, true)
	xseBWins(m, cx-0.1, cy, 0.69, 0.64, 0.1+h1+0.045, h2, 3, false)
	tz := 0.1 + h1 + h2 + 0.09
	xseBDome(m, v3(cx-0.25, cy-0.2, tz), 0.22, xseBWall2)
	xseBRail(m, v3(cx+0.55, cy-0.6, tz), v3(cx+0.55, cy+0.6, tz), 0.12)
	xseBDoor(m, v3(cx+0.95, cy, 0.1), 0.42, 0.62)
	hs3BSEmblem(m, v3(cx+0.95-0.06*0.5+0.02, cy, 0.1+h1*0.88), v3(1, 0, 0.1), 0.15)
	xseBBanner(m, v3(cx+0.95, cy+0.65, 0.1+h1-0.05), v3(1, 0, 0), 0.16, 0.45, c.PC)
	xseBBanner(m, v3(cx+0.95, cy-0.65, 0.1+h1-0.05), v3(1, 0, 0), 0.16, 0.45, c.PC)
	gy := s * 0.92
	gh := 1.2 + 0.08*a
	m.SetMat(MatPaint)
	for _, x := range []float64{s * 0.2, s * 0.7} {
		m.BevelBox(W.At(x, gy, 0.1+gh/2), 0.05, 0.05, gh/2, 0.01, xseBWall2, xseBWall2)
		m.Stud(v3(x, gy, 0.1+gh+0.05), v3(0, 0, 1), 0.06, 0.04, hs3BSGold)
	}
	m.BevelBox(W.At(s*0.45, gy, 0.1+gh), s*0.27, 0.05, 0.05, 0.01, hs3BSGold.Scale(0.8), hs3BSGold.Scale(0.85))
	ep := v3(s*0.48, gy, 0.1+0.55)
	m.Tube(v3(ep.X, ep.Y, 0.1+gh), ep.Add(v3(0, 0, 0.18)), 0.006, 4, hs2Black)
	m.LatheAxis(ep.Add(v3(-0.22, 0, 0)), v3(1, 0, 0), 0.44, [][2]float64{{0, 0.1}, {0.15, 0.15}, {0.85, 0.15}, {1, 0.12}}, 12, xseBWall2, true)
	hs2Ring(m, ep, v3(1, 0, 0), 0.155, 0.05, 12, hs3BSRed)
	xseBBrazier(m, v3(s*0.92, s*0.15, 0.1), 0.28)
	xseBBrazier(m, v3(s*0.92, s*0.78, 0.1), 0.28)
}

func xseBWar(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.07*a
	W := WorldFrame()
	xseBBase(m, s/2, s/2, s*0.96, s*0.96, 0.1)
	cx, cy := s*0.38, s*0.45
	h := 0.85 * g
	hs3BSTier(m, cx, cy, 0.8, 0.75, 0.1, h, xseBWall)
	xseBWins(m, cx, cy, 0.79, 0.74, 0.1, h, 3, true)
	xseBDoor(m, v3(cx+0.8, cy, 0.1), 0.25, 0.48)
	hs3BSEmblem(m, v3(cx+0.8-0.02, cy, 0.1+h*0.82), v3(1, 0, 0.1), 0.13)
	xseBBanner(m, v3(cx+0.8, cy+0.5, 0.1+h-0.05), v3(1, 0, 0), 0.14, 0.4, c.PC)
	tz := 0.1 + h + 0.045
	for i := 0; i < 2; i++ {
		p := v3(cx-0.35+0.3*float64(i), cy-0.3+0.4*float64(i), tz)
		hh := 0.65 + 0.15*float64(i) + 0.1*a
		m.SetMat(MatMarble)
		hs3Batter(m, p.X, p.Y, 0.12, 0.12, p.Z, p.Z+hh, 0.03, 0.03, xseBWall2, false)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(p.X, p.Y, p.Z+hh), secOctC(0.3, 0.3, 0.06), 0, 0.05, 0.01, hs3BSGold.Scale(0.85), hs3BSGold)
		m.SetMat(MatFlat)
		m.LatheAxis(p.Add(v3(0, 0, hh+0.05)), v3(0, 0, 1), 0.01, [][2]float64{{0, 0.08}, {1, 0.08}}, 8, xseBFire, true)
		m.GlowDot(xseBFire, p.Add(v3(0, 0, hh+0.1)), 0.07)
	}
	ap := v3(s*0.88, s*0.25, 0.1)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(ap.X, ap.Y, ap.Z+0.1), 0.08, 0.06, 0.1, 0.01, xseBWall2, xseBWall2)
	m.Extrude(Frame{ap.Add(v3(0, 0, 0.2)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.16, 0}, {0.1, 0}, {0.2, 0.06}, {0.1, 0.09}, {-0.16, 0.09}}, -0.06, 0.06, 0.01, hs3BSGold.Scale(0.75), hs3BSGold.Scale(0.85))
	m.SetMat(MatFlat)
	m.GlowDot(xseBFire, ap.Add(v3(0.02, 0, 0.32)), 0.04)
	rp := v3(s*0.9, s*0.72, 0.1)
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		m.Tube(rp.Add(v3(0, d*0.22, 0)), rp.Add(v3(0, d*0.22, 0.45)), 0.018, 5, xseBWall2)
	}
	m.Tube(rp.Add(v3(0, -0.24, 0.42)), rp.Add(v3(0, 0.24, 0.42)), 0.014, 5, hs3BSGold)
	for i := 0; i < 4; i++ {
		y := -0.15 + 0.1*float64(i)
		m.Tube(rp.Add(v3(0.05, y, 0.02)), rp.Add(v3(-0.04, y, 0.5)), 0.018, 6, hs3Gun)
	}
	dp := v3(s*0.62, s*0.9, 0.1)
	m.Tube(dp, dp.Add(v3(0, 0, 0.45)), 0.015, 5, xseBWall2)
	m.BevelBox(W.At(dp.X, dp.Y, dp.Z+0.4), 0.06, 0.1, 0.09, 0.03, hs3BSArmor, hs3BSArmor)
	m.LatheAxis(dp.Add(v3(0, 0, 0.5)), v3(0, 0, 1), 0.12, [][2]float64{{0, 0.06}, {0.6, 0.065}, {1, 0.02}}, 10, hs3BSArmor, true)
	m.Glow(hs3BSVisor, dp.Add(v3(0.062, -0.04, 0.56)), dp.Add(v3(0.062, 0.04, 0.56)), dp.Add(v3(0.062, 0.04, 0.575)), dp.Add(v3(0.062, -0.04, 0.575)))
}

func xseBYacht(m *Mesh, p V3, L, yaw float64, pc RGB) {
	f := WorldFrame().At(p.X, p.Y, p.Z+0.2*L).Yaw(yaw)
	m.SetMat(MatPaint)
	m.LoftF(f, []float64{-0.5 * L, -0.4 * L, 0.1 * L, 0.5 * L}, [][][2]float64{secOctC(0.42*L, 0.16*L, 0.05*L), secOctC(0.5*L, 0.2*L, 0.06*L), secOctC(0.4*L, 0.18*L, 0.05*L), secOctC(0.04*L, 0.03*L, 0.01*L)}, xseBWall2, true)
	m.Groove(f.P(-0.42*L, 0, 0.1*L), f.P(0.4*L, 0, 0.06*L), v3(0, 0, 1), 0.04*L, hs3BSGold)
	m.Groove(f.P(-0.4*L, 0.2*L, 0.0), f.P(0.3*L, 0.1*L, 0.0), f.Y, 0.03*L, pc)
	m.SetMat(MatGlass)
	m.LatheAxis(f.P(0.0, 0, 0.08*L), v3(0, 0, 1), 0.08*L, [][2]float64{{0, 0.1 * L}, {1, 0.03 * L}}, 12, hexc(0x5a2a2a), true)
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		m.LoftF(f.At(-0.15*L, d*0.24*L, 0), []float64{-0.25 * L, 0.2 * L}, [][][2]float64{secOctC(0.06*L, 0.03*L, 0.01*L), secOctC(0.02*L, 0.01*L, 0.004*L)}, xseBWall, true)
		m.Tube(f.P(-0.55*L, d*0.12*L, 0), f.P(-0.42*L, d*0.12*L, 0), 0.07*L, 10, xseBWall)
		m.SetMat(MatFlat)
		m.GlowDot(xseBWinC, f.P(-0.56*L, d*0.12*L, 0), 0.06*L)
		m.SetMat(MatPaint)
		m.Tube(f.P(-0.1*L, d*0.12*L, -0.05*L), f.P(-0.1*L, d*0.14*L, -0.2*L), 0.015*L, 5, hs3Gun)
	}
	m.Tube(f.P(0.25*L, 0, -0.04*L), f.P(0.25*L, 0, -0.2*L), 0.015*L, 5, hs3Gun)
}

func xseBPort(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	xseBBase(m, s/2, s/2, s*0.97, s*0.97, 0.08)
	pp := v3(s*0.6, s*0.58, 0.08)
	xseBPad(m, pp, 1.3)
	xseBYacht(m, pp.Add(v3(0, 0, 0.06)), 1.9, 0.6, c.PC)
	cx, cy := s*0.17, s*0.4
	h := 0.75 + 0.06*a
	hs3BSTier(m, cx, cy, 0.38, 0.55, 0.08, h, xseBWall)
	xseBWins(m, cx, cy, 0.37, 0.54, 0.08, h, 2, true)
	xseBDoor(m, v3(cx+0.38, cy, 0.08), 0.2, 0.42)
	tp := v3(s*0.14, s*0.86, 0.08)
	th := 1.8 + 0.15*a
	m.SetMat(MatMarble)
	hs3Batter(m, tp.X, tp.Y, 0.18, 0.18, tp.Z, tp.Z+th, 0.06, 0.04, xseBWall2, false)
	m.SetMat(MatPaint)
	m.LatheAxis(tp.Add(v3(0, 0, th)), v3(0, 0, 1), 0.22, [][2]float64{{0, 0.15}, {0.25, 0.3}, {1, 0.28}}, 12, xseBWall, true)
	m.SetMat(MatFlat)
	n0 := len(m.cur.F)
	hs2Ring(m, tp.Add(v3(0, 0, th+0.13)), v3(0, 0, 1), 0.29, 0.07, 12, xseBWinC.Scale(0.7))
	hs2GlowFrom(m, n0)
	xseBDome(m, tp.Add(v3(0, 0, th+0.22)), 0.26, hs3BSGold)
	xseBBanner(m, tp.Add(v3(0.13, 0.13, th*0.85)), v3(1, 1, 0), 0.14, 0.42, c.PC)
	xseBCrates(m, v3(s*0.55, s*0.07, 0.08), 0)
	if c.Age >= 2 {
		xseBCrates(m, v3(s*0.9, s*0.12, 0.08), 1.2)
	}
	xseBTank(m, v3(s*0.92, s*0.92, 0.08), 0.15, 0.55)
}

func xseBTemple(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	rock := hexc(0x5a3030)
	rock2 := hexc(0x3a2224)
	m.SetMat(MatRock)
	m.ExtrudeZ(W.At(s/2, s/2, 0), [][2]float64{{-1.35, -1.1}, {-0.4, -1.4}, {0.9, -1.3}, {1.4, -0.6}, {1.35, 0.8}, {0.7, 1.4}, {-0.6, 1.35}, {-1.4, 0.5}}, 0, 0.18, 0.04, rock2, rock)
	C := v3(s*0.44, s*0.46, 0.18)
	m.LatheAxis(C, v3(0, 0, 1), 1.0+0.1*a, [][2]float64{{0, 0.85}, {0.4, 0.75}, {0.75, 0.55}, {1, 0.3}}, 7, rock2.Scale(1.1), true)
	for i, q := range [][3]float64{{0, 0, 2.3}, {-0.5, 0.45, 1.6}, {0.45, -0.5, 1.5}} {
		p := C.Add(v3(q[0], q[1], 0.5))
		h := q[2] + 0.2*a
		tip := p.Add(v3(0.08*float64(i%2), -0.06, h))
		m.SetMat(MatRock)
		m.LatheAxis(p, tip.Sub(p).Norm(), h, [][2]float64{{0, 0.32}, {0.3, 0.24}, {0.6, 0.2}, {0.85, 0.1}, {1, 0}}, 6, ternRGB(i == 0, rock, rock2.Scale(1.2)), true)
		m.SetMat(MatFlat)
		m.GlowDot(xseBWinC, lerp3(p, tip, 0.62).Add(v3(0.16, 0.08, 0)), 0.045)
		m.GlowDot(xseBWinC, lerp3(p, tip, 0.35).Add(v3(0.12, 0.2, 0)), 0.04)
	}
	m.SetMat(MatFlat)
	m.Extrude(Frame{C.Add(v3(0.78, 0, 0)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.22, 0}, {0.22, 0}, {0.16, 0.38}, {0, 0.5}, {-0.16, 0.38}}, -0.1, 0.06, 0, xseBDk, xseBDk)
	m.Glow(xseBWinC.Scale(0.45), C.Add(v3(0.845, -0.15, 0.02)), C.Add(v3(0.845, 0.15, 0.02)), C.Add(v3(0.845, 0.1, 0.35)), C.Add(v3(0.845, -0.1, 0.35)))
	xseBBanner(m, C.Add(v3(0.75, 0.42, 0.62)), v3(1, 0.3, 0), 0.14, 0.38, c.PC)
	xseBBanner(m, C.Add(v3(0.75, -0.42, 0.62)), v3(1, -0.3, 0), 0.14, 0.38, c.PC)
	cp := v3(s*0.86, s*0.55, 0.18)
	m.SetMat(MatMetal)
	for i := 0; i < 3; i++ {
		ang := float64(i) * 2 * math.Pi / 3
		m.Tube(cp.Add(v3(math.Cos(ang)*0.16, math.Sin(ang)*0.16, 0)), cp.Add(v3(math.Cos(ang)*0.12, math.Sin(ang)*0.12, 0.18)), 0.015, 4, hs3Gun)
	}
	m.LatheAxis(cp.Add(v3(0, 0, 0.12)), v3(0, 0, 1), 0.18, [][2]float64{{0, 0.06}, {0.4, 0.17}, {1, 0.15}}, 12, hexc(0x24201c), true)
	m.SetMat(MatFlat)
	n0 := len(m.cur.F)
	m.LatheAxis(cp.Add(v3(0, 0, 0.29)), v3(0, 0, 1), 0.01, [][2]float64{{0, 0.14}, {1, 0.14}}, 12, bsMagic.Scale(0.8), true)
	hs2GlowFrom(m, n0)
	n1 := len(m.cur.F)
	for i := 0; i < 3; i++ {
		m.Ellipsoid(cp.Add(v3(0.02*float64(i), -0.02*float64(i), 0.36+0.18*float64(i))), cp.Add(v3(0.04*float64(i), 0.02, 0.44+0.2*float64(i))), 0.1-0.02*float64(i), 8, bsMagic.Scale(0.7))
	}
	hs2GlowFrom(m, n1)
	hs2AlphaFrom(m, n1, 0.45)
	m.SetMat(MatCeramic)
	for _, d := range []float64{-1, 1} {
		b := v3(s*0.9, s*0.5+d*0.55, 0.18)
		m.TubePath(Spline([]V3{b, b.Add(v3(0.05, d*0.05, 0.35)), b.Add(v3(-0.05, d*0.15, 0.6)), b.Add(v3(-0.15, d*0.1, 0.7))}, 3), 0.05, 0.01, 6, hexc(0xd8ccb0))
	}
}

func xseBResearch(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.07*a
	W := WorldFrame()
	xseBBase(m, s/2, s/2, s*0.96, s*0.96, 0.1)
	cx, cy := s*0.38, s*0.42
	z := 0.1
	for i, w := range []float64{0.6, 0.45, 0.32} {
		h := []float64{0.6, 0.5, 0.42}[i] * g
		hs3BSTier(m, cx, cy, w, w, z, h, xseBWall)
		xseBWins(m, cx, cy, w-0.012, w-0.012, z, h, 3-i/2, i == 0)
		z += h + 0.045
	}
	xseBDome(m, v3(cx, cy, z), 0.3, hs3BSGold)
	m.SetMat(MatPaint)
	m.Tube(v3(cx, cy, z+0.2), v3(cx+0.4, cy+0.25, z+0.55), 0.045, 10, xseBWall2)
	hs2Ring(m, v3(cx+0.38, cy+0.24, z+0.53), v3(0.4, 0.25, 0.35), 0.055, 0.04, 10, hs3BSGold)
	xseBDoor(m, v3(cx+0.6, cy, 0.1), 0.16, 0.4)
	xseBBanner(m, v3(cx+0.6, cy+0.38, 0.1+0.55*g), v3(1, 0, 0), 0.13, 0.36, c.PC)
	c2 := v3(s*0.8, s*0.78, 0.1)
	hs3BSTier(m, c2.X, c2.Y, 0.36, 0.36, 0.1, 0.5, xseBWall)
	xseBWins(m, c2.X, c2.Y, 0.35, 0.35, 0.1, 0.5, 2, false)
	m.SetMat(MatPaint)
	dp := v3(c2.X, c2.Y, 0.1+0.55)
	m.Tube(dp, dp.Add(v3(0, 0, 0.25)), 0.03, 6, xseBWall2)
	m.LatheAxis(dp.Add(v3(0, 0, 0.3)), v3(0.5, 0.3, 0.8).Norm(), 0.12, [][2]float64{{0, 0.04}, {0.6, 0.22}, {1, 0.28}}, 16, hs3BSGold.Scale(0.8), true)
	m.GlowDot(xseBWinC, dp.Add(v3(0.1, 0.06, 0.45)), 0.025)
	xseBRail(m, v3(s*0.92, s*0.1, 0.1), v3(s*0.92, s*0.55, 0.1), 0.18)
	_ = W
}

func xseBHeavy(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.07*a
	W := WorldFrame()
	xseBBase(m, s/2, s/2, s*0.97, s*0.97, 0.1)
	cx, cy := s*0.38, s*0.42
	h1, h2 := 1.0*g, 0.45*g
	hs3BSTier(m, cx, cy, 1.2, 1.1, 0.1, h1, xseBWall)
	hs3BSTier(m, cx-0.15, cy-0.1, 0.85, 0.8, 0.1+h1+0.045, h2, xseBWall)
	xseBWins(m, cx, cy, 1.19, 1.09, 0.1, h1, 5, true)
	xseBDoor(m, v3(cx+1.2, cy, 0.1), 0.5, 0.75)
	hs3BSEmblem(m, v3(cx+1.2-0.02, cy, 0.1+h1*0.88), v3(1, 0, 0.1), 0.16)
	xseBBanner(m, v3(cx+1.2, cy+0.8, 0.1+h1-0.05), v3(1, 0, 0), 0.16, 0.5, c.PC)
	xseBBanner(m, v3(cx+1.2, cy-0.8, 0.1+h1-0.05), v3(1, 0, 0), 0.16, 0.5, c.PC)
	tz := 0.1 + h1 + h2 + 0.09
	for i := 0; i < 2; i++ {
		p := v3(cx-0.6+0.4*float64(i), cy-0.5, tz)
		hh := 0.6 + 0.1*a
		xseBTank(m, p, 0.1, hh)
		m.SetMat(MatFlat)
		m.GlowDot(xseBFire, p.Add(v3(0, 0, hh+0.08)), 0.06)
	}
	gy := s * 0.88
	gh := 1.2 + 0.1*a
	m.SetMat(MatPaint)
	for _, x := range []float64{s * 0.2, s * 0.8} {
		m.BevelBox(W.At(x, gy, 0.1+gh/2), 0.06, 0.06, gh/2, 0.01, xseBWall2, xseBWall2)
		m.Stud(v3(x, gy, 0.1+gh+0.06), v3(0, 0, 1), 0.07, 0.05, hs3BSGold)
	}
	m.BevelBox(W.At(s*0.5, gy, 0.1+gh), s*0.32, 0.06, 0.06, 0.01, hs3BSGold.Scale(0.8), hs3BSGold.Scale(0.85))
	m.BevelBox(W.At(s*0.5, gy, 0.1+0.12), 0.45, 0.22, 0.12, 0.015, xseBWall2, xseBWall2.Scale(1.15))
	m.LatheAxis(v3(s*0.5-0.55, gy, 0.1+0.38), v3(1, 0, 0), 1.15, [][2]float64{{0, 0.1}, {0.25, 0.09}, {0.3, 0.065}, {0.95, 0.055}, {1, 0.07}}, 12, xseBWall, true)
	hs2Ring(m, v3(s*0.5-0.3, gy, 0.1+0.38), v3(1, 0, 0), 0.1, 0.05, 12, hs3BSGold)
	m.Tube(v3(s*0.5, gy, 0.1+gh-0.06), v3(s*0.5, gy, 0.1+0.5), 0.006, 4, hs2Black)
}

func xseBFort(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.07*a
	W := WorldFrame()
	xseBBase(m, s/2, s/2, s*0.98, s*0.98, 0.08)
	exu := 0.6 * g
	for _, e := range [][4]float64{{0.35, 0.35, s - 0.35, 0.35}, {s - 0.35, 0.35, s - 0.35, s - 0.35}, {s - 0.35, s - 0.35, 0.35, s - 0.35}, {0.35, s - 0.35, 0.35, 0.35}} {
		p0, p1 := v3(e[0], e[1], 0.08), v3(e[2], e[3], 0.08)
		f := FrameAlong(p0, p1, v3(0, 0, 1))
		L := p1.Sub(p0).Len()
		m.SetMat(MatMarble)
		m.Extrude(Frame{f.O, f.Y, f.X, f.Z}, [][2]float64{{-0.17, 0}, {0.17, 0}, {0.12, exu}, {-0.12, exu}}, 0, L, 0.02, xseBWall, xseBWall.Scale(1.15))
		m.SetMat(MatPaint)
		m.Extrude(Frame{f.O, f.Y, f.X, f.Z}, [][2]float64{{-0.151, exu * 0.6}, {0.151, exu * 0.6}, {0.146, exu * 0.68}, {-0.146, exu * 0.68}}, 0, L, 0.005, hs3BSRed, hs3BSRed)
		for t := 0.12; t < L-0.1; t += 0.22 {
			m.BevelBox(f.At(t, 0.07, exu+0.05), 0.05, 0.035, 0.05, 0.008, hs3BSGold.Scale(0.85), hs3BSGold)
		}
	}
	for _, q := range [][2]float64{{0.35, 0.35}, {s - 0.35, 0.35}, {s - 0.35, s - 0.35}, {0.35, s - 0.35}} {
		th := exu + 0.6 + 0.1*a
		p := v3(q[0], q[1], 0.08)
		m.SetMat(MatMarble)
		hs3Batter(m, p.X, p.Y, 0.28, 0.28, p.Z, p.Z+th, 0.06, 0.05, xseBWall2, true)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(p.X, p.Y, p.Z+th), secOctC(0.5, 0.5, 0.08), 0, 0.05, 0.012, hs3BSGold.Scale(0.85), hs3BSGold)
		m.LatheAxis(p.Add(v3(0, 0, th+0.05)), v3(0, 0, 1), 0.3, [][2]float64{{0, 0.16}, {1, 0}}, 4, hs3BSGold, true)
		m.GlowDot(xseBWinC, p.Add(v3(0, 0, th+0.38)), 0.035)
		xseBWin(m, v3(p.X+0.25, p.Y, p.Z+th*0.55), v3(1, 0, 0), 0.08, 0.18)
		xseBWin(m, v3(p.X, p.Y+0.25, p.Z+th*0.55), v3(0, 1, 0), 0.08, 0.18)
		xseBBanner(m, v3(p.X+0.255, p.Y-0.14, p.Z+th*0.45), v3(1, 0, 0), 0.1, 0.25, c.PC)
	}
	cx, cy := s*0.47, s*0.47
	z := 0.08
	for i, w := range []float64{0.95, 0.72, 0.5} {
		h := []float64{0.65, 0.5, 0.42}[i] * g
		hs3BSTier(m, cx, cy, w, w, z, h, xseBWall)
		xseBWins(m, cx, cy, w-0.012, w-0.012, z, h, 4-i, i == 0)
		z += h + 0.045
	}
	xseBSpire(m, v3(cx, cy, z), 0.2, 0.9+0.2*a)
	hs3BSEmblem(m, v3(cx+0.72-0.01, cy, 0.08+0.65*g+0.045+0.25*g), v3(1, 0, 0.1), 0.2)
	xseBDoor(m, v3(cx+0.95, cy, 0.08), 0.22, 0.45)
	xseBDoor(m, v3(s-0.35+0.12, s*0.5, 0.08), 0.26, 0.5)
	xseBBrazier(m, v3(s-0.12, s*0.5-0.45, 0.08), 0.28)
	xseBBrazier(m, v3(s-0.12, s*0.5+0.45, 0.08), 0.28)
}

func xseBSentry(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	C := v3(s/2, s/2, 0)
	m.SetMat(MatMarble)
	m.ExtrudeZ(WorldFrame().At(C.X, C.Y, 0), secOctC(0.76, 0.76, 0.16), 0, 0.1, 0.02, xseBWall2, hs3BSGold.Scale(0.85))
	H := 1.9 + 0.15*a
	hs3Batter(m, C.X, C.Y, 0.2, 0.2, 0.1, 0.1+H, 0.08, 0.05, xseBWall, false)
	m.SetMat(MatPaint)
	hs2Ring(m, v3(C.X, C.Y, 0.1+H*0.3), v3(0, 0, 1), 0.2, 0.05, 4, hs3BSRed)
	tz := 0.1 + H
	m.LatheAxis(v3(C.X, C.Y, tz), v3(0, 0, 1), 0.26, [][2]float64{{0, 0.14}, {0.2, 0.26}, {1, 0.24}}, 12, xseBWall2, true)
	m.SetMat(MatFlat)
	n0 := len(m.cur.F)
	hs2Ring(m, v3(C.X, C.Y, tz+0.15), v3(0, 0, 1), 0.245, 0.07, 12, xseBWinC.Scale(0.75))
	hs2GlowFrom(m, n0)
	xseBDome(m, v3(C.X, C.Y, tz+0.26), 0.24, hs3BSGold)
	m.SetMat(MatPaint)
	d := v3(1, 0.6, -0.3).Norm()
	sp := v3(C.X+0.27, C.Y+0.15, tz+0.08)
	m.LatheAxis(sp, d, 0.12, [][2]float64{{0, 0.04}, {1, 0.06}}, 10, hs3BSGold.Scale(0.8), true)
	m.GlowDot(hexc(0xfff0d0), sp.Add(d.Mul(0.13)), 0.05)
	xseBBanner(m, v3(C.X+0.18, C.Y, 0.1+H*0.8), v3(1, 0, 0), 0.12, 0.35, c.PC)
}

func xseBMonument(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.06*a
	xseBBase(m, s/2, s/2, s*0.96, s*0.96, 0.18)
	cx, cy := s*0.47, s*0.5
	z := 0.18
	ws := []float64{2.9, 2.35, 1.8, 1.3, 0.85}
	for i, w := range ws {
		h := (0.75 - 0.08*float64(i)) * g
		hs3BSTier(m, cx, cy, w, w, z, h, xseBWall)
		xseBWins(m, cx, cy, w-0.012, w-0.012, z, h, 7-i, i < 2)
		z += h + 0.045
	}
	xseBSpire(m, v3(cx, cy, z), 0.45, 2.0+0.3*a)
	hs3BSEmblem(m, v3(cx+ws[1]-0.01, cy, 0.18+0.75*g+0.045+0.35*g), v3(1, 0, 0.12), 0.65)
	m.SetMat(MatMarble)
	for i := 0; i < 4; i++ {
		x := cx + 2.9 + 0.16*float64(3-i)
		m.BevelBox(WorldFrame().At(x+0.08, cy, 0.18+0.05*float64(i)), 0.08+0.16*float64(3-i), 0.75, 0.05*float64(i+1), 0.01, xseBWall2, xseBWall2.Scale(1.1))
	}
	m.SetMat(MatCloth)
	m.Face(hs3BSRed, v3(cx+2.88, cy-0.3, 0.385), v3(cx+3.6, cy-0.3, 0.2), v3(cx+3.6, cy+0.3, 0.2), v3(cx+2.88, cy+0.3, 0.385))
	xseBDoor(m, v3(cx+2.9, cy, 0.18), 0.4, 0.62)
	for _, d := range []float64{-1, 1} {
		for k := 0; k < 2; k++ {
			xseBBanner(m, v3(cx+2.9, cy+d*(0.95+0.8*float64(k)), 0.18+0.7*g), v3(1, 0, 0), 0.25, 0.6, c.PC)
		}
		for k := 0; k < 3; k++ {
			xseBBrazier(m, v3(cx+3.35, cy+d*(0.95+0.6*float64(k)), 0.18), 0.4)
		}
	}
	for _, q := range [][2]float64{{0.45, 0.45}, {0.45, 7.55}, {7.55, 0.45}, {7.55, 7.55}} {
		xseBObelisk(m, v3(q[0]*s/8, q[1]*s/8, 0.18), 2.6+0.4*a, 0.24)
	}
}

func xseBAir(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.06*a
	xseBBase(m, s/2, s/2, s*0.97, s*0.97, 0.08)
	cx, cy := s*0.3, s*0.3
	h := 0.85 * g
	hs3BSTier(m, cx, cy, 0.95, 0.8, 0.08, h, xseBWall)
	xseBWins(m, cx, cy, 0.94, 0.79, 0.08, h, 4, true)
	xseBDoor(m, v3(cx+0.95, cy, 0.08), 0.5, 0.6)
	xseBBanner(m, v3(cx+0.95, cy+0.6, 0.08+h-0.05), v3(1, 0, 0), 0.14, 0.4, c.PC)
	m.SetMat(MatMarble)
	m.LatheAxis(v3(cx, cy, 0.08+h+0.045), v3(0, 0, 1), 0.3, [][2]float64{{0, 1.0}, {1, 0.1}}, 4, xseBWall2, true)
	xseBPad(m, v3(s*0.74, s*0.7, 0.08), 0.85)
	xseBPad(m, v3(s*0.8, s*0.2, 0.08), 0.55)
	if c.Age >= 1 {
		xseBPad(m, v3(s*0.28, s*0.8, 0.08), 0.55)
	}
	tp := v3(s*0.08, s*0.92, 0.08)
	th := 1.3 + 0.12*a
	m.SetMat(MatMarble)
	hs3Batter(m, tp.X, tp.Y, 0.14, 0.14, tp.Z, tp.Z+th, 0.04, 0.03, xseBWall2, false)
	m.SetMat(MatPaint)
	m.LatheAxis(tp.Add(v3(0, 0, th)), v3(0, 0, 1), 0.16, [][2]float64{{0, 0.12}, {0.3, 0.22}, {1, 0.2}}, 12, xseBWall, true)
	m.SetMat(MatFlat)
	n0 := len(m.cur.F)
	hs2Ring(m, tp.Add(v3(0, 0, th+0.1)), v3(0, 0, 1), 0.21, 0.05, 12, xseBWinC.Scale(0.7))
	hs2GlowFrom(m, n0)
	xseBDome(m, tp.Add(v3(0, 0, th+0.16)), 0.18, hs3BSGold)
	xseBCrates(m, v3(s*0.5, s*0.92, 0.08), 0.3)
}

func xseBNursery(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	m.SetMat(MatGround)
	m.BevelBox(W.At(s/2, s/2, 0.015), s*0.49, s*0.49, 0.015, 0.01, hexc(0x3a3028), hexc(0x463a2e))
	for _, e := range [][4]float64{{0.05, 0.05, 0.95, 0.05}, {0.95, 0.05, 0.95, 0.95}, {0.95, 0.95, 0.05, 0.95}, {0.05, 0.95, 0.05, 0.05}, {0.5, 0.05, 0.5, 0.6}} {
		xseBRail(m, v3(s*e[0], s*e[1], 0.03), v3(s*e[2], s*e[3], 0.03), 0.26)
	}
	cx, cy := s*0.25, s*0.3
	hs3BSTier(m, cx, cy, 0.3, 0.32, 0.03, 0.55+0.04*a, xseBWall)
	xseBWins(m, cx, cy, 0.29, 0.31, 0.03, 0.55, 1, true)
	xseBDoor(m, v3(cx+0.3, cy, 0.03), 0.1, 0.3)
	m.SetMat(MatMarble)
	m.LatheAxis(v3(cx, cy, 0.03+0.6+0.04*a), v3(0, 0, 1), 0.25, [][2]float64{{0, 0.36}, {1, 0.03}}, 4, xseBWall2, true)
	xseBBanner(m, v3(cx+0.3, cy-0.2, 0.5), v3(1, 0, 0), 0.1, 0.24, c.PC)
	for i, q := range []V3{v3(s*0.75, s*0.25, 0.03), v3(s*0.75, s*0.6, 0.03)} {
		if i == 1 && c.Age < 1 {
			continue
		}
		m.SetMat(MatPaint)
		m.BevelBox(W.At(q.X, q.Y, q.Z+0.03), 0.3, 0.22, 0.03, 0.01, xseBWall2, xseBWall2)
		m.BevelBox(W.At(q.X, q.Y, q.Z+0.5), 0.31, 0.23, 0.025, 0.01, hs3BSGold.Scale(0.8), hs3BSGold.Scale(0.85))
		for k := 0; k <= 6; k++ {
			x := q.X - 0.28 + float64(k)*0.56/6
			m.Tube(v3(x, q.Y+0.21, q.Z+0.05), v3(x, q.Y+0.21, q.Z+0.48), 0.008, 4, hs3Gun)
		}
		for k := 0; k <= 4; k++ {
			y := q.Y - 0.2 + float64(k)*0.4/4
			m.Tube(v3(q.X+0.29, y, q.Z+0.05), v3(q.X+0.29, y, q.Z+0.48), 0.008, 4, hs3Gun)
		}
		m.SetMat(MatFur)
		m.Ellipsoid(v3(q.X-0.12, q.Y, q.Z+0.14), v3(q.X+0.12, q.Y, q.Z+0.14), 0.08, 8, hexc(0x3a3436))
		m.GlowDot(hexc(0xffc040), v3(q.X+0.14, q.Y+0.03, q.Z+0.18), 0.012)
	}
	m.SetMat(MatPaint)
	m.LatheAxis(v3(s*0.3, s*0.78, 0.03), v3(0, 0, 1), 0.1, [][2]float64{{0, 0.1}, {0.3, 0.14}, {1, 0.18}}, 12, hs3BSGold.Scale(0.8), true)
	xseBLamp(m, v3(s*0.08, s*0.92, 0.03), 0.6)
}

func xseBTurret(m *Mesh, k BKind, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	C := v3(s/2, s/2, 0)
	ith := 1.0
	if k != BDefInf {
		ith = 1.55
	}
	m.SetMat(MatMarble)
	m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(0.9*ith, 0.9*ith, 0.22*ith), 0, 0.06, 0.01, xseBWall2, hs3BSGold.Scale(0.85))
	bh := (0.4 + 0.03*a) * ith
	if k == BDefVeh {
		bh *= 0.8
	}
	hs3Batter(m, C.X, C.Y, 0.32*ith, 0.32*ith, 0.06, 0.06+bh, 0.06*ith, 0.07*ith, xseBWall, true)
	m.SetMat(MatPaint)
	hs3Batter(m, C.X, C.Y, 0.3*ith, 0.3*ith, 0.06+bh*0.62, 0.06+bh*0.72, 0.01, 0.065*ith, c.PC, false)
	hs3Batter(m, C.X, C.Y, 0.27*ith, 0.27*ith, 0.06+bh-0.01, 0.06+bh+0.02, 0, 0.06*ith, hs3BSGold, false)
	tz := v3(C.X, C.Y, 0.06+bh+0.02)
	fwd := v3(1, 0.4, 0).Norm()
	tf := Frame{tz, fwd, v3(-fwd.Y, fwd.X, 0), v3(0, 0, 1)}
	m.SetMat(MatMetal)
	m.LatheAxis(tz, v3(0, 0, 1), 0.04*ith, [][2]float64{{0, 0.22 * ith}, {1, 0.2 * ith}}, 14, hs3Gun, true)
	switch k {
	case BDefInf:
		m.SetMat(MatPaint)
		m.LoftF(tf.At(0, 0, 0.13), []float64{-0.16, -0.1, 0.12, 0.2}, [][][2]float64{secOctC(0.2, 0.14, 0.05), secOctC(0.28, 0.18, 0.06), secOctC(0.26, 0.16, 0.06), secOctC(0.14, 0.08, 0.03)}, hs3BSArmor, true)
		m.SetMat(MatFlat)
		m.Glow(hs3BSVisor, tf.P(0.19, -0.08, 0.15), tf.P(0.19, 0.08, 0.15), tf.P(0.16, 0.09, 0.18), tf.P(0.16, -0.09, 0.18))
		m.SetMat(MatMetal)
		for _, y := range []float64{-0.07, 0.07} {
			m.Tube(tf.P(0.12, y, 0.1), tf.P(0.48, y, 0.11), 0.018, 8, hs3Gun)
			hs2Ring(m, tf.P(0.42, y, 0.108), fwd, 0.024, 0.04, 8, hs3BSGold)
		}
	case BDefVeh:
		m.SetMat(MatPaint)
		m.LoftF(tf.At(0, 0, 0.06*ith), []float64{-0.24 * ith, -0.16 * ith, 0.12 * ith, 0.26 * ith}, [][][2]float64{secOctC(0.28*ith, 0.16*ith, 0.05*ith), secOctC(0.42*ith, 0.22*ith, 0.07*ith), secOctC(0.4*ith, 0.2*ith, 0.07*ith), secOctC(0.18*ith, 0.1*ith, 0.03*ith)}, hs3BSArmor, true)
		m.Groove(tf.P(-0.2*ith, 0, 0.17*ith), tf.P(0.22*ith, 0, 0.16*ith), v3(0, 0, 1), 0.03*ith, hs3BSRed)
		hs3BSEmblem(m, tf.P(-0.05*ith, 0.215*ith, 0.07*ith), tf.Y, 0.05*ith)
		m.SetMat(MatMetal)
		for _, y := range []float64{-0.07, 0.07} {
			b := tf.P(0.2*ith, y*ith, 0.07*ith)
			m.Tube(b, b.Add(fwd.Mul(0.55*ith)), 0.035*ith, 10, hs3Gun)
			m.LatheAxis(b.Add(fwd.Mul(0.5*ith)), fwd, 0.08*ith, [][2]float64{{0, 0.05 * ith}, {1, 0.045 * ith}}, 10, hs3BSGold.Scale(0.85), true)
		}
	default:
		m.SetMat(MatPaint)
		for _, d := range []float64{-1, 1} {
			m.BevelBox(tf.At(0, d*0.2*ith, 0.12*ith), 0.07*ith, 0.025*ith, 0.12*ith, 0.01, hs3BSArmor, hs3BSArmor)
		}
		lf := tf.At(0, 0, 0.2*ith).Pitch(0.8)
		m.BevelBox(lf, 0.18*ith, 0.16*ith, 0.13*ith, 0.02, hs3BSArmor, hs3BSArmor.Scale(1.1))
		for _, y := range []float64{-0.08, 0.08} {
			for _, z := range []float64{-0.065, 0.065} {
				b := lf.P(0.24*ith, y*ith, z*ith)
				m.SetMat(MatMetal)
				m.Tube(lf.P(-0.2*ith, y*ith, z*ith), b, 0.05*ith, 10, hs3BSArmor.Scale(1.1))
				hs2Ring(m, b.Sub(lf.X.Mul(0.02)), lf.X, 0.052*ith, 0.025, 10, hs3BSGold)
				m.SetMat(MatFlat)
				m.LatheAxis(b, lf.X, 0.005, [][2]float64{{0, 0.04 * ith}, {1, 0.04 * ith}}, 10, xseBDk, true)
				m.GlowDot(xseBWinC, b.Add(lf.X.Mul(0.006)), 0.02*ith)
			}
		}
	}
}

func xseBPower(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	C := v3(s/2, s/2, 0)
	xseBBase(m, C.X, C.Y, s*0.85, s*0.85, 0.1)
	m.SetMat(MatMarble)
	m.ExtrudeZ(WorldFrame().At(C.X, C.Y, 0.1), secOctC(2.0, 2.0, 0.55), 0, 0.15, 0.03, xseBWall, xseBWall.Scale(1.15))
	z := 0.25
	H := 2.2 + 0.15*a
	m.SetMat(MatPaint)
	m.LoftF(Frame{v3(C.X, C.Y, z), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}, []float64{0, H * 0.1, H}, [][][2]float64{secOctC(1.1, 1.1, 0.3), secOctC(0.9, 0.9, 0.25), secOctC(0.6, 0.6, 0.17)}, hs3BSArmor, true)
	m.SetMat(MatFlat)
	for i := 0; i < 3; i++ {
		t := 0.3 + 0.22*float64(i)
		w := 0.45 - 0.15*t
		n0 := len(m.cur.F)
		hs3Batter(m, C.X, C.Y, w+0.012, w+0.012, z+H*t, z+H*t+0.07, 0, w*0.28, xseBWinC.Scale(0.8), false)
		hs2GlowFrom(m, n0)
	}
	m.SetMat(MatPaint)
	hs3Batter(m, C.X, C.Y, 0.45, 0.45, z+H*0.14, z+H*0.2, 0.01, 0.12, c.PC, false)
	for i := 0; i < 4; i++ {
		ang := float64(i)*math.Pi/2 + math.Pi/4
		d := v3(math.Cos(ang), math.Sin(ang), 0)
		f := Frame{v3(C.X, C.Y, z), d, v3(0, 0, 1), v3(-d.Y, d.X, 0)}
		m.Extrude(f, [][2]float64{{0.5, 0}, {1.25, 0}, {1.25, 0.15}, {0.55, 1.0}, {0.5, 1.0}}, -0.04, 0.04, 0.01, hs3BSGold.Scale(0.75), hs3BSGold.Scale(0.85))
	}
	tz := z + H
	for i := 0; i < 4; i++ {
		ang := float64(i) * math.Pi / 2
		d := v3(math.Cos(ang), math.Sin(ang), 0)
		m.TubePath(Spline([]V3{v3(C.X, C.Y, tz).Add(d.Mul(0.22)), v3(C.X, C.Y, tz+0.25).Add(d.Mul(0.32)), v3(C.X, C.Y, tz+0.5).Add(d.Mul(0.18))}, 3), 0.035, 0.015, 6, hs3BSGold)
	}
	m.SetMat(MatFlat)
	n0 := len(m.cur.F)
	m.Sphere(C.X, C.Y, tz+0.4, 0.18, 12, hexc(0xff5a40))
	hs2GlowFrom(m, n0)
	m.GlowDot(xseBWinC, v3(C.X, C.Y, tz+0.4), 0.28)
	for _, q := range []V3{v3(s*0.86, s*0.3, 0.1), v3(s*0.3, s*0.86, 0.1)} {
		xseBObelisk(m, q, 0.7+0.1*a, 0.12)
		m.SetMat(MatPaint)
		m.TubePath(Spline([]V3{q.Add(v3(0, 0, 0.12)), lerp3(q, v3(C.X, C.Y, 0.1), 0.5).Add(v3(0, 0, 0.05)), v3(C.X, C.Y, z+0.2).Add(q.Sub(C).Norm().Mul(0.55))}, 3), 0.03, 0.03, 6, hs3Gun)
	}
}

func xseWallMesh(k int, pc RGB, mask int, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	if mask == 0 {
		mask = 1 | 4
	}
	h := 0.8
	if fort {
		h = 1.05
	}
	C := v3(0.5, 0.5, 0)
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		ax, ay := float64(dirs8[d][0])*0.5, float64(dirs8[d][1])*0.5
		l := math.Hypot(ax, ay)
		dir := v3(ax/l, ay/l, 0)
		sd := v3(-dir.Y, dir.X, 0)
		fr := Frame{C.Add(dir.Mul(l / 2)), dir, sd, v3(0, 0, 1)}
		switch k {
		case 0:
			xseYamWallArm(m, fr, l, h, fort)
		case 1:
			xseZWallArm(m, fr, l, h, fort, d)
		default:
			xseBWallArm(m, fr, l, h, fort)
		}
	}
	switch k {
	case 0:
		m.SetMat(MatLog)
		m.LatheAxis(C, v3(0, 0, 1), h+0.22, [][2]float64{{0, 0.15}, {0.9, 0.13}, {1, 0.11}}, 10, hs2YamWoodD, true)
		m.SetMat(MatMetal)
		hs2Ring(m, C.Add(v3(0, 0, h*0.35)), v3(0, 0, 1), 0.138, 0.04, 10, hs2YamMetal)
		m.SetMat(MatPaint)
		hs2Ring(m, C.Add(v3(0, 0, h*0.72)), v3(0, 0, 1), 0.132, 0.05, 10, pc)
		m.SetMat(MatBark)
		m.LatheAxis(C.Add(v3(0, 0, h+0.2)), v3(0, 0, 1), 0.18, [][2]float64{{0, 0.17}, {0.4, 0.11}, {1, 0}}, 10, hs2YamBark, true)
		m.SetMat(MatFlat)
		m.GlowDot(hs2YamLamp, C.Add(v3(0.1, 0.1, h+0.05)), 0.04)
	case 1:
		m.SetMat(MatPaint)
		m.BevelBox(WorldFrame().At(C.X, C.Y, (h+0.18)/2), 0.13, 0.13, (h+0.18)/2, 0.02, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.5))
		m.SetMat(MatMetal)
		hs2Ring(m, C.Add(v3(0, 0, h*0.5)), v3(0, 0, 1), 0.14, 0.05, 4, hs2ZnBrass.Scale(0.8))
		m.SetMat(MatPaint)
		hs2Ring(m, C.Add(v3(0, 0, h*0.8)), v3(0, 0, 1), 0.135, 0.06, 4, pc)
		m.SetMat(MatFlat)
		m.LatheAxis(C.Add(v3(0, 0, h+0.18)), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.06}, {1, 0.05}}, 8, hs2ZnBlack, true)
		m.GlowDot(hs2ZnGlow, C.Add(v3(0, 0, h+0.27)), 0.05)
	default:
		m.SetMat(MatMarble)
		m.ExtrudeZ(WorldFrame().At(C.X, C.Y, 0), secOctC(0.36, 0.36, 0.06), 0, 0.1, 0.015, xseBWall2, hs3BSGold.Scale(0.85))
		hs3Batter(m, C.X, C.Y, 0.14, 0.14, 0.1, h+0.18, 0.04, 0.03, xseBWall, false)
		m.SetMat(MatPaint)
		hs3Batter(m, C.X, C.Y, 0.135, 0.135, h*0.55, h*0.65, 0.005, 0.03, pc, false)
		m.LatheAxis(C.Add(v3(0, 0, h+0.18)), v3(0, 0, 1), 0.2, [][2]float64{{0, 0.12}, {1, 0}}, 4, hs3BSGold, true)
		m.SetMat(MatFlat)
		m.GlowDot(xseBWinC, C.Add(v3(0, 0, h+0.4)), 0.03)
	}
	return m
}

func xseYamWallArm(m *Mesh, fr Frame, l, h float64, fort bool) {
	n := int(math.Max(2, math.Round(l/0.12)))
	for i := 0; i < n; i++ {
		x := -l/2 + l*(float64(i)+0.5)/float64(n)
		hh := h * (0.92 + 0.08*float64((i*7)%3)/2)
		p := fr.P(x, 0.01*float64(i%2*2-1), 0)
		m.SetMat(MatLog)
		m.LatheAxis(p, v3(0, 0, 1), hh, [][2]float64{{0, 0.058}, {0.88, 0.055}, {0.9, 0.05}, {1, 0.0}}, 7, hs2YamWood.Scale(0.92+0.06*float64(i%3)), true)
	}
	m.SetMat(MatFlat)
	for _, z := range []float64{0.25, 0.62} {
		for _, s := range []float64{-1, 1} {
			m.Tube(fr.P(-l/2, s*0.06, h*z), fr.P(l/2, s*0.06, h*z), 0.014, 5, xseWVine)
		}
	}
	if fort {
		m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			m.BevelBox(fr.At(0, s*0.065, h*0.45), l/2, 0.006, 0.03, 0.003, hs2YamMetal, hs2YamMetal)
		}
		m.SetMat(MatLog)
		m.Tube(fr.P(-l/2, -0.12, 0.0), fr.P(0, -0.07, h*0.55), 0.03, 6, hs2YamWoodD)
	}
}

func xseZWallArm(m *Mesh, fr Frame, l, h float64, fort bool, seed int) {
	m.SetMat(MatPaint)
	th := ternF(fort, 0.11, 0.08)
	m.LoftF(fr, []float64{-l / 2, l/2 + 0.02}, [][][2]float64{{{-th - 0.04, 0}, {th + 0.04, 0}, {th, 0.18}, {th, h}, {-th, h}, {-th, 0.18}}, {{-th - 0.04, 0}, {th + 0.04, 0}, {th, 0.18}, {th, h}, {-th, h}, {-th, 0.18}}}, hs2ZnGreen, true)
	for _, s := range []float64{-1, 1} {
		m.SetMat(MatScrap)
		x := -l*0.2 + 0.1*float64((seed+int(s+1))%3)
		m.BevelBox(fr.At(x, s*(th+0.004), h*0.5), l*0.18, 0.006, h*0.2, 0.003, ternRGB(seed%2 == 0, hs2ZnRust, hs2ZnGreen.Scale(0.8)), hs2ZnRust)
		m.SetMat(MatMetal)
		m.BevelBox(fr.At(0, s*(th+0.002), h*0.2), l/2, 0.006, 0.025, 0.003, hs2ZnBrass.Scale(0.8), hs2ZnBrass)
		hs2ZnRivets(m, fr.P(-l/2+0.04, s*(th+0.003), h*0.85), fr.P(l/2-0.04, s*(th+0.003), h*0.85), fr.Y.Mul(s), 0.1, 0.01, hs2ZnBrass.Scale(0.8))
		m.SetMat(MatFlat)
		m.Groove(fr.P(-l/2, s*(th+0.002), h*0.62), fr.P(l/2, s*(th+0.002), h*0.62), fr.Y.Mul(s), 0.01, hs2ZnBlack)
	}
	m.SetMat(MatMetal)
	m.Tube(fr.P(-l/2, 0, h+0.08), fr.P(l/2, 0, h+0.08), 0.008, 4, hs2ZnSteel)
	n := int(math.Max(1, math.Round(l/0.2)))
	for i := 0; i < n; i++ {
		x := -l/2 + l*(float64(i)+0.5)/float64(n)
		m.Tube(fr.P(x, 0, h), fr.P(x, 0, h+0.1), 0.01, 4, hs2ZnSteel.Scale(0.8))
		m.Tube(fr.P(x-0.05, -0.04, h+0.05), fr.P(x+0.05, 0.04, h+0.1), 0.005, 3, hs2ZnSteel)
	}
}

func xseBWallArm(m *Mesh, fr Frame, l, h float64, fort bool) {
	m.SetMat(MatMarble)
	th := ternF(fort, 0.13, 0.1)
	m.LoftF(fr, []float64{-l / 2, l/2 + 0.02}, [][][2]float64{{{-th - 0.05, 0}, {th + 0.05, 0}, {th, h}, {-th, h}}, {{-th - 0.05, 0}, {th + 0.05, 0}, {th, h}, {-th, h}}}, xseBWall, true)
	m.SetMat(MatPaint)
	for _, s := range []float64{-1, 1} {
		w := th + 0.05*(1-0.55)
		m.BevelBox(fr.At(0, s*(w+0.004), h*0.55), l/2, 0.006, 0.03, 0.003, hs3BSRed, hs3BSRed)
	}
	m.BevelBox(fr.At(0, 0, h+0.015), l/2+0.01, th+0.025, 0.015, 0.005, hs3BSGold.Scale(0.85), hs3BSGold)
	n := int(math.Max(1, math.Round(l/0.22)))
	m.SetMat(MatMarble)
	for i := 0; i < n; i++ {
		x := -l/2 + l*(float64(i)+0.5)/float64(n)
		m.BevelBox(fr.At(x, 0, h+0.07), 0.045, th, 0.04, 0.008, xseBWall2, hs3BSGold.Scale(0.8))
	}
}

func xseGateMesh(k int, pc RGB, axis int, open, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	L := float64(gateLen(BGate))
	h := 1.1
	if fort {
		h = 1.35
	}
	var fr Frame
	if axis == 1 {
		fr = Frame{v3(0.5, 0, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	} else {
		fr = Frame{v3(0, 0.5, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	}
	dz := 0.0
	if open {
		dz = h * 0.65
	}
	gw := L/2 - 0.75
	switch k {
	case 0:
		for _, x := range []float64{0.4, L - 0.4} {
			c := fr.P(x, 0, 0)
			m.SetMat(MatLog)
			m.LatheAxis(c, v3(0, 0, 1), h+0.3, [][2]float64{{0, 0.38}, {1, 0.34}}, 14, hs2YamWood, false)
			m.SetMat(MatFlat)
			m.Torus(c.Add(v3(0, 0, (h+0.3)*0.3)), v3(0, 0, 1), 0.39, 0.018, 14, 5, xseWVine)
			m.SetMat(MatMetal)
			hs2Ring(m, c.Add(v3(0, 0, (h+0.3)*0.65)), v3(0, 0, 1), 0.355, 0.05, 14, hs2YamMetal)
			xseWCone(m, c.Add(v3(0, 0, h+0.3)), 0.48, 0.55, 14, 5)
			xseWWin(m, c.Add(fr.Y.Mul(0.35)).Add(v3(0, 0, h*0.7)), fr.Y, 0.06)
			m.SetMat(MatPaint)
			m.Face(pc, c.Add(fr.Y.Mul(0.37)).Add(fr.X.Mul(-0.1)).Add(v3(0, 0, h*0.5)), c.Add(fr.Y.Mul(0.37)).Add(fr.X.Mul(0.1)).Add(v3(0, 0, h*0.5)), c.Add(fr.Y.Mul(0.37)).Add(fr.X.Mul(0.1)).Add(v3(0, 0, h*0.15)), c.Add(fr.Y.Mul(0.37)).Add(v3(0, 0, h*0.08)), c.Add(fr.Y.Mul(0.37)).Add(fr.X.Mul(-0.1)).Add(v3(0, 0, h*0.15)))
		}
		m.SetMat(MatLog)
		for _, s := range []float64{-0.12, 0.12} {
			m.Tube(fr.P(0.75, s, h), fr.P(L-0.75, s, h), 0.05, 7, hs2YamWoodD)
		}
		m.SetMat(MatPlank)
		m.BevelBox(fr.At(L/2, 0, h+0.06), gw+0.05, 0.16, 0.02, 0.006, hs2YamWood, hs2YamWood.Scale(1.1))
		m.SetMat(MatPlank)
		n := 9
		for i := 0; i < n; i++ {
			x := L/2 - gw + 2*gw*(float64(i)+0.5)/float64(n)
			m.BevelBox(fr.At(x, 0, dz+h*0.42), gw/float64(n)-0.005, 0.03, h*0.42, 0.006, hs2YamWood.Scale(0.95+0.05*float64(i%2)), hs2YamWood)
		}
		m.SetMat(MatMetal)
		for _, z := range []float64{0.2, 0.62} {
			m.BevelBox(fr.At(L/2, 0, dz+h*z), gw, 0.035, 0.025, 0.006, hs2YamMetal, hs2YamMetal)
		}
	case 1:
		for _, x := range []float64{0.4, L - 0.4} {
			c := fr.P(x, 0, 0)
			hs2ZnBox(m, c, 0.36, 0.36, h+0.25, hs2ZnGreen, int(x*10))
			m.SetMat(MatPaint)
			m.BevelBox(WorldFrame().At(c.X, c.Y, h+0.29), 0.4, 0.4, 0.04, 0.01, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.4))
			xseZAntennas(m, c.Add(v3(-0.1, -0.1, h+0.33)), 2, 0.3)
			m.SetMat(MatFlat)
			m.GlowDot(hs2ZnGlow, c.Add(fr.Y.Mul(0.38)).Add(v3(0, 0, h+0.1)), 0.05)
			m.SetMat(MatCloth)
			p := c.Add(fr.Y.Mul(0.37)).Add(v3(0, 0, h*0.85))
			u := fr.X.Mul(0.1)
			m.Face(pc, p.Sub(u), p.Add(u), p.Add(u).Add(v3(0, 0, -0.4)), p.Add(v3(0, 0, -0.48)), p.Sub(u).Add(v3(0, 0, -0.4)))
		}
		m.SetMat(MatPaint)
		m.BevelBox(fr.At(L/2, 0, h+0.08), gw+0.05, 0.2, 0.08, 0.02, hs2ZnGreen.Scale(0.9), hs2ZnGreen)
		m.SetMat(MatFlat)
		k := 12
		for i := 0; i < k; i++ {
			a := L/2 - gw + 2*gw*float64(i)/float64(k)
			col := ternRGB(i%2 == 0, hexc(0xe0a020), hexc(0x1a1a1a))
			for _, s := range []float64{-1, 1} {
				m.Face(col, fr.P(a, s*0.202, h+0.02), fr.P(a+2*gw/float64(k), s*0.202, h+0.02), fr.P(a+2*gw/float64(k)*0.7, s*0.202, h+0.1), fr.P(a-2*gw/float64(k)*0.3, s*0.202, h+0.1))
			}
		}
		hs2ZnHook(m, fr.P(L/2, 0.21, h+0.08), fr.Y, 0.08, hs2ZnBrass)
		m.SetMat(MatMetal)
		m.BevelBox(fr.At(L/2, 0, dz+h*0.48), gw, 0.04, h*0.48, 0.01, hs2ZnSteel.Scale(0.7), hs2ZnSteel.Scale(0.8))
		for i := 1; i < 10; i++ {
			z := dz + h*0.96*float64(i)/10
			for _, s := range []float64{-1, 1} {
				m.Groove(fr.P(L/2-gw, s*0.042, z), fr.P(L/2+gw, s*0.042, z), fr.Y.Mul(s), 0.012, hs2ZnBlack)
			}
		}
	default:
		for _, x := range []float64{0.4, L - 0.4} {
			c := fr.P(x, 0, 0)
			m.SetMat(MatMarble)
			m.ExtrudeZ(WorldFrame().At(c.X, c.Y, 0), secOctC(0.76, 0.76, 0.1), 0, 0.12, 0.02, xseBWall2, hs3BSGold.Scale(0.85))
			hs3BSTier(m, c.X, c.Y, 0.32, 0.32, 0.12, h*0.7, xseBWall)
			xseBSpire(m, c.Add(v3(0, 0, 0.12+h*0.7+0.045)), 0.2, h*0.5)
			xseBWin(m, c.Add(fr.Y.Mul(0.31)).Add(v3(0, 0, h*0.35)), fr.Y, 0.08, 0.2)
			xseBBanner(m, c.Add(fr.Y.Mul(0.3)).Add(v3(0, 0, 0.12+h*0.62)), fr.Y, 0.14, 0.3, pc)
		}
		af := Frame{fr.P(L/2, 0.12, 0), fr.X, fr.Y, fr.Z}
		m.SetMat(MatMarble)
		m.Extrude(af, [][2]float64{{-gw - 0.05, 0}, {-gw, 0}, {-gw, h * 0.6}, {0, h * 0.85}, {gw, h * 0.6}, {gw, 0}, {gw + 0.05, 0}, {gw + 0.05, h}, {-gw - 0.05, h}}, -0.24, 0, 0.015, xseBWall, xseBWall.Scale(1.1))
		m.SetMat(MatPaint)
		m.BevelBox(fr.At(L/2, 0, h+0.02), gw+0.1, 0.15, 0.02, 0.006, hs3BSGold.Scale(0.85), hs3BSGold)
		for _, s := range []float64{-1, 1} {
			m.BevelBox(fr.At(L/2, s*0.125, h*0.9), gw+0.05, 0.006, 0.03, 0.003, hs3BSRed, hs3BSRed)
		}
		hs3BSEmblem(m, fr.P(L/2, 0.135, h*0.9), fr.Y, 0.14)
		m.SetMat(MatPaint)
		m.BevelBox(fr.At(L/2, 0, dz+h*0.36), gw-0.02, 0.035, h*0.36, 0.01, xseBWall2, xseBWall2)
		for _, s := range []float64{-1, 1} {
			m.BevelBox(fr.At(L/2, s*0.037, dz+h*0.36), gw-0.04, 0.004, h*0.33, 0.003, hs3BSGold.Scale(0.75), hs3BSGold)
			m.BevelBox(fr.At(L/2, s*0.04, dz+h*0.36), gw-0.08, 0.004, h*0.29, 0.003, xseBWall, xseBWall)
		}
	}
	return m
}

var (
	xseWVine   = hexc(0x5a6a30)
	xseWDirt   = hexc(0x4a3a26)
	xseWHole   = hexc(0x1a120a)
	xseWCarbon = hexc(0x3a3430)
	xseWOre    = hexc(0x8a8478)
	xseWNova   = hexc(0x60c8ff)
	xseWWater  = hexc(0x3a5a6a)
)

func xseWCone(m *Mesh, p V3, r, h float64, n, nl int) {
	m.SetMat(MatBark)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r}, {0.12, r * 0.84}, {0.4, r * 0.55}, {0.75, r * 0.24}, {1, 0.03}}, n, hs2YamBark.Scale(0.85), true)
	m.SetMat(MatLog)
	m.Torus(p.Add(v3(0, 0, 0.012)), v3(0, 0, 1), r*0.985, math.Max(0.018, r*0.025), n, 5, hs2YamWoodD)
	m.SetMat(MatLeaf)
	for i := 0; i < nl; i++ {
		a := float64(i)/float64(nl)*2*math.Pi + 0.3
		d := v3(math.Cos(a), math.Sin(a), 0)
		q := p.Add(d.Mul(r * 0.86)).Add(v3(0, 0, h*0.1))
		m.Ellipsoid(q.Add(d.Mul(-r*0.22)).Add(v3(0, 0, h*0.1)), q.Add(d.Mul(r*0.16)).Add(v3(0, 0, -h*0.05)), r*0.09, 6, hs2YamLeaf.Scale(0.9+0.08*float64(i%3)))
	}
}

func xseWWin(m *Mesh, p, d V3, r float64) {
	d = d.Norm()
	m.SetMat(MatFlat)
	n0 := len(m.cur.F)
	m.LatheAxis(p.Sub(d.Mul(0.01)), d, 0.02, [][2]float64{{0, r}, {1, r}}, 10, hs2YamLamp.Scale(0.8), true)
	hs2GlowFrom(m, n0)
	m.SetMat(MatLog)
	m.Torus(p.Add(d.Mul(0.012)), d, r*1.08, r*0.2, 10, 5, hs2YamWoodD)
}

var (
	xseZLit   = hexc(0x9aff70)
	xseZRed   = hexc(0xff3020)
	xseZCont  = []RGB{hexc(0x7a3a24), hexc(0x3a4a5a), hexc(0x8a7a3a), hexc(0x4a5a3a)}
	xseZWater = hexc(0x2e4652)
	xseZDirt  = hexc(0x4a3c2c)
)

func xseZBase(m *Mesh, x0, y0, x1, y1, h float64) {
	m.SetMat(MatScrap)
	m.BevelBox(WorldFrame().At((x0+x1)/2, (y0+y1)/2, h/2), (x1-x0)/2, (y1-y0)/2, h/2, 0.02, hs2ZnRust.Scale(0.8), hs2ZnRust.Scale(0.95))
	m.SetMat(MatFlat)
	for i := 1; i < 3; i++ {
		t := float64(i) / 3
		m.Groove(v3(x0+(x1-x0)*t, y0+0.03, h+0.002), v3(x0+(x1-x0)*t, y1-0.03, h+0.002), v3(0, 0, 1), 0.012, hs2ZnRust.Scale(0.5))
		m.Groove(v3(x0+0.03, y0+(y1-y0)*t, h+0.002), v3(x1-0.03, y0+(y1-y0)*t, h+0.002), v3(0, 0, 1), 0.012, hs2ZnRust.Scale(0.5))
	}
}

func xseZFX(x float64) Frame {
	return Frame{v3(x, 0, 0), v3(0, -1, 0), v3(1, 0, 0), v3(0, 0, 1)}
}

func xseZFY(y float64) Frame {
	return Frame{v3(0, y, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
}

func xseZWinX(m *Mesh, x, y, z, w, h float64, lit bool) {
	hs2ZnWindow(m, xseZFX(x), -y, z, w, h, lit)
}

func xseZWinY(m *Mesh, y, x, z, w, h float64, lit bool) {
	hs2ZnWindow(m, xseZFY(y), x, z, w, h, lit)
}

func xseZRoof(m *Mesh, ctr V3, hx, hy float64, kind int, col RGB) float64 {
	rf := Frame{ctr, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.SetMat(MatPaint)
	switch kind {
	case 0:
		r := math.Min(0.55, hx*0.6)
		m.Extrude(rf, [][2]float64{{-hx - 0.04, 0}, {hx + 0.04, 0}, {hx + 0.04, 0.1}, {-hx * 0.3, r}, {-hx - 0.04, r}}, -hy-0.04, hy+0.04, 0.02, col.Scale(0.8), col.Scale(0.9))
		return r
	case 1:
		m.BevelBox(rf.At(0, 0, 0.03), hx+0.03, hy+0.03, 0.03, 0.012, col.Scale(0.8), col.Scale(0.85))
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			m.BevelBox(rf.At(0, d*(hy+0.01), 0.1), hx+0.03, 0.025, 0.05, 0.008, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.5))
			m.BevelBox(rf.At(d*(hx+0.01), 0, 0.1), 0.025, hy+0.03, 0.05, 0.008, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.5))
		}
		return 0.15
	default:
		var prof [][2]float64
		for i := 0; i <= 8; i++ {
			a := float64(i) / 8 * math.Pi
			prof = append(prof, [2]float64{-math.Cos(a) * (hy + 0.04), math.Sin(a) * hy * 0.55})
		}
		m.Extrude(Frame{ctr, v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, prof, -hx-0.04, hx+0.04, 0.02, col.Scale(0.8), col.Scale(0.88))
		m.SetMat(MatFlat)
		for i := 1; i < 8; i++ {
			a := float64(i) / 8 * math.Pi
			y, z := -math.Cos(a)*(hy+0.045), math.Sin(a)*hy*0.55+0.004
			m.Groove(ctr.Add(v3(-hx, y, z)), ctr.Add(v3(hx, y, z)), v3(0, -math.Cos(a), math.Sin(a)), 0.01, col.Scale(0.5))
		}
		return hy * 0.55
	}
}

func xseZShed(m *Mesh, ctr V3, hx, hy, h float64, roof, seed int, col RGB) float64 {
	hs2ZnBox(m, ctr, hx, hy, h, col, seed)
	m.SetMat(MatFlat)
	z := ctr.Z + h - 0.13
	m.Glow(hs2ZnGlow.Scale(0.75), v3(ctr.X-hx+0.05, ctr.Y+hy+0.012, z), v3(ctr.X+hx-0.05, ctr.Y+hy+0.012, z), v3(ctr.X+hx-0.05, ctr.Y+hy+0.012, z+0.03), v3(ctr.X-hx+0.05, ctr.Y+hy+0.012, z+0.03))
	m.Glow(hs2ZnGlow.Scale(0.75), v3(ctr.X+hx+0.012, ctr.Y+hy-0.05, z), v3(ctr.X+hx+0.012, ctr.Y-hy+0.05, z), v3(ctr.X+hx+0.012, ctr.Y-hy+0.05, z+0.03), v3(ctr.X+hx+0.012, ctr.Y+hy-0.05, z+0.03))
	return ctr.Z + h + xseZRoof(m, ctr.Add(v3(0, 0, h)), hx, hy, roof, col)
}

func xseZShutter(m *Mesh, f Frame, x, z0, w, h float64) {
	m.SetMat(MatMetal)
	m.BevelBox(Frame{f.P(x, 0.02, z0+h/2), f.X, f.Y, f.Z}, w+0.04, 0.025, h/2+0.03, 0.012, hs2ZnBlack.Scale(1.2), hs2ZnBlack.Scale(1.4))
	m.BevelBox(Frame{f.P(x, 0.03, z0+h/2-0.02), f.X, f.Y, f.Z}, w, 0.02, h/2-0.02, 0.006, hs2ZnSteel.Scale(0.7), hs2ZnSteel.Scale(0.8))
	n := int(h / 0.09)
	for i := 1; i < n; i++ {
		z := z0 + float64(i)*h/float64(n)
		m.Groove(f.P(x-w+0.02, 0.052, z), f.P(x+w-0.02, 0.052, z), f.Y, 0.01, hs2ZnBlack)
	}
	m.SetMat(MatFlat)
	k := int(w*2/0.1 + 0.5)
	for i := 0; i < k; i++ {
		a := x - w + float64(i)*2*w/float64(k)
		col := ternRGB(i%2 == 0, hexc(0xe0a020), hexc(0x1a1a1a))
		m.Face(col, f.P(a, 0.052, z0+h+0.005), f.P(a+2*w/float64(k), 0.052, z0+h+0.005), f.P(a+2*w/float64(k)*0.7, 0.052, z0+h+0.045), f.P(a-2*w/float64(k)*0.3, 0.052, z0+h+0.045))
	}
	m.GlowDot(hs2ZnGlow, f.P(x-w-0.08, 0.06, z0+h-0.02), 0.035)
	m.GlowDot(hs2ZnGlow, f.P(x+w+0.08, 0.06, z0+h-0.02), 0.035)
}

func xseZDoor(m *Mesh, f Frame, x, z0 float64) {
	m.SetMat(MatMetal)
	m.BevelBox(Frame{f.P(x, 0.015, z0+0.22), f.X, f.Y, f.Z}, 0.13, 0.02, 0.23, 0.008, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.5))
	m.BevelBox(Frame{f.P(x, 0.028, z0+0.2), f.X, f.Y, f.Z}, 0.1, 0.012, 0.2, 0.005, hs2ZnSteel.Scale(0.75), hs2ZnSteel.Scale(0.8))
	m.Stud(f.P(x+0.06, 0.04, z0+0.2), f.Y, 0.012, 0.01, hs2ZnBrass)
	m.SetMat(MatFlat)
	m.GlowDot(hs2ZnGlow, f.P(x, 0.05, z0+0.5), 0.028)
}

func xseZBanner(m *Mesh, f Frame, x, z, w, h float64, pc RGB) {
	m.SetMat(MatCloth)
	p := f.P(x, 0.035, z)
	u := f.X.Mul(w / 2)
	m.Face(pc, p.Sub(u), p.Add(u), p.Add(u).Add(v3(0, 0, -h*0.85)), p.Add(v3(0, 0, -h)), p.Sub(u).Add(v3(0, 0, -h*0.85)))
	m.SetMat(MatMetal)
	m.Tube(p.Sub(u.Mul(1.15)), p.Add(u.Mul(1.15)), 0.012, 5, hs2ZnBrass.Scale(0.8))
}

func xseZStack(m *Mesh, p V3, h, r float64) {
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r * 1.1}, {0.8, r * 0.9}, {0.85, r}, {1, r}}, 12, hs2ZnSteel.Scale(0.7), false)
	hs2Ring(m, p.Add(v3(0, 0, h*0.45)), v3(0, 0, 1), r*1.02, 0.04, 12, hs2ZnBrass.Scale(0.8))
	m.SetMat(MatFlat)
	m.LatheAxis(p.Add(v3(0, 0, h-0.02)), v3(0, 0, 1), 0.02, [][2]float64{{0, r * 0.85}, {1, r * 0.85}}, 12, hs2Black, true)
	m.GlowDot(hs2ZnGlow, p.Add(v3(0, 0, h+0.01)), r*0.6)
}

func xseZAntennas(m *Mesh, p V3, n int, h float64) {
	m.SetMat(MatMetal)
	for i := 0; i < n; i++ {
		q := p.Add(v3(0.09*float64(i%3)-0.09, 0.08*float64(i/3)-0.04*float64(i%2), 0))
		hh := h * (0.75 + 0.3*float64((i*7)%3)/2)
		m.Tube(q, q.Add(v3(0.015*float64(i%2), 0, hh)), 0.011, 5, hs2ZnSteel)
		if i%2 == 0 {
			m.Tube(q.Add(v3(-0.07, 0, hh*0.72)), q.Add(v3(0.07, 0, hh*0.72)), 0.007, 4, hs2ZnSteel)
		}
		m.GlowDot(xseZRed, q.Add(v3(0.015*float64(i%2), 0, hh+0.01)), 0.018)
	}
}

func xseZTank(m *Mesh, p V3, r, h float64, col RGB) {
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r * 0.95}, {0.04, r}, {0.86, r}, {0.94, r * 0.8}, {1, r * 0.3}}, 16, col, true)
	hs2Ring(m, p.Add(v3(0, 0, h*0.3)), v3(0, 0, 1), r*1.02, 0.04, 16, hs2ZnBrass.Scale(0.8))
	hs2Ring(m, p.Add(v3(0, 0, h*0.7)), v3(0, 0, 1), r*1.02, 0.04, 16, hs2ZnBlack.Scale(1.3))
	d := v3(1, 1, 0).Norm()
	for _, s := range []float64{-1, 1} {
		o := p.Add(d.Mul(r + 0.03)).Add(v3(-d.Y, d.X, 0).Mul(s * 0.05))
		m.Tube(o, o.Add(v3(0, 0, h*0.9)), 0.008, 4, hs2ZnSteel)
	}
	for z := 0.1; z < h*0.9; z += 0.1 {
		o := p.Add(d.Mul(r + 0.03)).Add(v3(0, 0, z))
		m.Tube(o.Add(v3(-d.Y, d.X, 0).Mul(-0.05)), o.Add(v3(-d.Y, d.X, 0).Mul(0.05)), 0.006, 4, hs2ZnSteel)
	}
}

func xseZCrane(m *Mesh, p, d V3, h, L float64) {
	d = v3(d.X, d.Y, 0).Norm()
	sd := v3(-d.Y, d.X, 0)
	m.SetMat(MatMetal)
	m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z+0.04), 0.14, 0.14, 0.04, 0.01, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.4))
	cs := []V3{d.Mul(0.07), sd.Mul(0.07).Sub(d.Mul(0.04)), sd.Mul(-0.07).Sub(d.Mul(0.04))}
	for _, o := range cs {
		m.Tube(p.Add(o), p.Add(o).Add(v3(0, 0, h)), 0.012, 5, hs2ZnBrass.Scale(0.75))
	}
	for z := 0.15; z < h; z += 0.18 {
		for i := range cs {
			m.Tube(p.Add(cs[i]).Add(v3(0, 0, z)), p.Add(cs[(i+1)%3]).Add(v3(0, 0, z+0.09)), 0.006, 4, hs2ZnBrass.Scale(0.7))
		}
	}
	top := p.Add(v3(0, 0, h))
	m.BevelBox(Frame{top.Add(v3(0, 0, 0.05)), d, sd, v3(0, 0, 1)}, 0.1, 0.08, 0.06, 0.01, hs2ZnGreen, hs2ZnGreen.Scale(1.1))
	m.Tube(top.Add(d.Mul(-0.35)).Add(v3(0, 0, 0.1)), top.Add(d.Mul(L)).Add(v3(0, 0, 0.1)), 0.03, 6, hs2ZnBrass.Scale(0.8))
	m.Tube(top.Add(v3(0, 0, 0.28)), top.Add(d.Mul(L*0.9)).Add(v3(0, 0, 0.12)), 0.008, 4, hs2ZnSteel)
	m.Tube(top.Add(v3(0, 0, 0.28)), top.Add(d.Mul(-0.3)).Add(v3(0, 0, 0.12)), 0.008, 4, hs2ZnSteel)
	m.Tube(top, top.Add(v3(0, 0, 0.3)), 0.012, 5, hs2ZnSteel)
	m.BevelBox(Frame{top.Add(d.Mul(-0.32)).Add(v3(0, 0, 0.04)), d, sd, v3(0, 0, 1)}, 0.08, 0.09, 0.07, 0.01, hs2ZnBlack.Scale(1.2), hs2ZnBlack.Scale(1.3))
	hk := top.Add(d.Mul(L * 0.85))
	m.Tube(hk.Add(v3(0, 0, 0.1)), hk.Add(v3(0, 0, -h*0.45)), 0.005, 4, hs2Black)
	m.SetMat(MatPaint)
	m.BevelBox(Frame{hk.Add(v3(0, 0, -h*0.45-0.08)), d, sd, v3(0, 0, 1)}, 0.12, 0.08, 0.08, 0.01, xseZCont[1], xseZCont[1].Scale(1.1))
	m.GlowDot(xseZRed, top.Add(v3(0, 0, 0.31)), 0.02)
}

func xseZDish(m *Mesh, p, d V3, r float64) {
	d = d.Norm()
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, r*0.8)), r*0.12, 6, hs2ZnSteel.Scale(0.8))
	c := p.Add(v3(0, 0, r*0.9))
	m.LatheAxis(c, d, r*0.35, [][2]float64{{0, r * 0.12}, {0.6, r * 0.75}, {1, r}}, 16, hexc(0xa8a8a0), true)
	m.Tube(c.Add(d.Mul(r*0.2)), c.Add(d.Mul(r*0.85)), r*0.03, 4, hs2ZnSteel)
	m.GlowDot(xseZRed, c.Add(d.Mul(r*0.88)), r*0.06)
}

func xseZPipeRun(m *Mesh, a, b V3, r float64, col RGB) {
	m.SetMat(MatMetal)
	m.Tube(a, b, r, 8, col)
	n := int(b.Sub(a).Len()/0.45) + 1
	for i := 0; i <= n; i++ {
		q := lerp3(a, b, float64(i)/float64(n))
		hs2Ring(m, q, b.Sub(a), r*1.25, r*0.8, 8, hs2ZnBlack.Scale(1.3))
		if q.Z > 0.05 {
			m.Tube(q.Sub(v3(0, 0, r)), v3(q.X, q.Y, 0.05), r*0.4, 4, hs2ZnSteel.Scale(0.8))
		}
	}
}

func xseZLamp(m *Mesh, p V3, h float64) {
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), 0.018, 5, hs2ZnSteel.Scale(0.8))
	m.LatheAxis(p.Add(v3(0, 0, h)), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.03}, {1, 0.04}}, 8, hs2ZnBlack.Scale(1.3), true)
	m.GlowDot(hs2ZnGlow, p.Add(v3(0, 0, h+0.07)), 0.035)
}

func xseZFence(m *Mesh, a, b V3, h float64) {
	d := b.Sub(a)
	L := d.Len()
	f := FrameAlong(a, b, v3(0, 0, 1))
	n := int(L/0.4) + 1
	m.SetMat(MatMetal)
	for i := 0; i <= n; i++ {
		q := lerp3(a, b, float64(i)/float64(n))
		m.Tube(q, q.Add(v3(0, 0, h+0.04)), 0.016, 5, hs2ZnSteel.Scale(0.8))
	}
	m.SetMat(MatScrap)
	for i := 0; i < n; i++ {
		t := (float64(i) + 0.5) / float64(n)
		col := ternRGB(i%3 == 1, hs2ZnRust, hs2ZnGreen.Scale(0.85))
		m.BevelBox(f.At(L*t, 0, h*0.5+0.02*float64(i%2)), L/float64(n)*0.48, 0.008, h*0.38, 0.004, col, col.Scale(1.1))
	}
	m.SetMat(MatMetal)
	m.Tube(a.Add(v3(0, 0, h)), b.Add(v3(0, 0, h)), 0.01, 4, hs2ZnSteel)
}

func xseZPad(m *Mesh, p V3, r float64) {
	m.SetMat(MatScrap)
	m.ExtrudeZ(WorldFrame().At(p.X, p.Y, p.Z), secOctC(2*r, 2*r, r*0.3), 0, 0.06, 0.015, hs2ZnBlack.Scale(1.4), hs2ZnSteel.Scale(0.62))
	m.SetMat(MatFlat)
	m.Torus(p.Add(v3(0, 0, 0.062)), v3(0, 0, 1), r*0.72, r*0.03, 24, 3, hexc(0xe0a020))
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		d := v3(math.Cos(a), math.Sin(a), 0)
		m.Groove(p.Add(d.Mul(r*0.15)).Add(v3(0, 0, 0.063)), p.Add(d.Mul(r*0.5)).Add(v3(0, 0, 0.063)), v3(0, 0, 1), r*0.06, hexc(0xe0a020))
		m.GlowDot(hs2ZnGlow, p.Add(d.Mul(r*0.86)).Add(v3(0, 0, 0.08)), 0.03)
	}
}

func xseZBarrels(m *Mesh, p V3, n int) {
	m.SetMat(MatMetal)
	for i := 0; i < n; i++ {
		q := p.Add(v3(float64(i%2)*0.13, float64(i/2)*0.13, 0))
		col := ternRGB(i%3 == 0, hs2ZnRust, ternRGB(i%3 == 1, hs2ZnGreen, hexc(0x3a4a5a)))
		m.LatheAxis(q, v3(0, 0, 1), 0.17, [][2]float64{{0, 0.055}, {0.1, 0.06}, {0.9, 0.06}, {1, 0.055}}, 10, col, true)
		hs2Ring(m, q.Add(v3(0, 0, 0.085)), v3(0, 0, 1), 0.062, 0.015, 10, col.Scale(0.7))
	}
}

func xseZGround(m *Mesh, s float64, col RGB) {
	m.SetMat(MatGround)
	m.BevelBox(WorldFrame().At(s/2, s/2, 0.015), s*0.49, s*0.49, 0.015, 0.01, col, col.Scale(1.06))
}

func xseZHouse(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	zb := 0.06
	xseZBase(m, 0.06, 0.06, s-0.06, s-0.06, zb)
	ctr := v3(s*0.44, s*0.46, zb)
	hx, hy, h := 0.58, 0.5, 0.7+0.04*a
	top := xseZShed(m, ctr, hx, hy, h, 0, 11, hs2ZnGreen)
	hs2ZnPipes(m, v3(ctr.X+0.45, ctr.Y-0.42, zb+h+0.12), v3(ctr.X-0.2, ctr.Y-0.42, top+0.06), v3(0, 1, 0), 3, 0.028)
	xseZAntennas(m, v3(ctr.X-0.42, ctr.Y+0.3, top), 2+c.Age, 0.35+0.05*a)
	lit := c.Age >= 1
	xseZDoor(m, xseZFY(ctr.Y+hy), ctr.X+0.22, zb)
	xseZWinY(m, ctr.Y+hy, ctr.X-0.25, zb+0.42, 0.2, 0.15, lit)
	xseZWinX(m, ctr.X+hx, ctr.Y+0.15, zb+0.42, 0.22, 0.15, lit)
	xseZWinX(m, ctr.X+hx, ctr.Y-0.25, zb+0.42, 0.18, 0.15, false)
	xseZBanner(m, xseZFY(ctr.Y+hy), ctr.X+0.45, zb+h-0.06, 0.12, 0.3, c.PC)
	hs2ZnHook(m, v3(ctr.X+hx+0.01, ctr.Y-0.05, zb+h*0.78), v3(1, 0, 0), 0.08, hs2ZnBrass)
	if c.Age >= 2 {
		c2 := v3(ctr.X-0.15, ctr.Y-0.1, zb+h+0.02)
		xseZShed(m, c2, 0.3, 0.28, 0.32, 1, 13, hs2ZnGreen.Scale(0.92))
		xseZWinY(m, c2.Y+0.28, c2.X, c2.Z+0.17, 0.16, 0.1, true)
	}
	hs2ZnContainers(m, v3(s*0.86, s*0.3, zb), v3(0, 1, 0), xseZCont[1:])
	xseZBarrels(m, v3(s*0.12, s*0.86, zb), 3)
	xseZTank(m, v3(s*0.86, s*0.86, zb), 0.13, 0.4, hs2ZnSteel.Scale(0.85))
}

func xseZCarbon(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	zb := 0.05
	xseZBase(m, 0.05, 0.05, s-0.05, s-0.05, zb)
	cx, cy := s*0.36, s*0.5
	hx, hy := 0.5, 0.72
	h := 0.85 + 0.05*a
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
		p := v3(cx+q[0]*(hx-0.05), cy+q[1]*(hy-0.05), zb)
		m.BevelBox(W.At(p.X, p.Y, zb+h/2), 0.04, 0.04, h/2, 0.01, hs2ZnBlack.Scale(1.4), hs2ZnBlack.Scale(1.5))
	}
	m.BevelBox(W.At(cx, cy+hy-0.05, zb+h-0.04), hx, 0.04, 0.04, 0.01, hs2ZnBlack.Scale(1.4), hs2ZnBlack.Scale(1.5))
	m.BevelBox(W.At(cx+hx-0.05, cy, zb+h-0.04), 0.04, hy, 0.04, 0.01, hs2ZnBlack.Scale(1.4), hs2ZnBlack.Scale(1.5))
	xseZRoof(m, v3(cx, cy, zb+h), hx, hy, 0, hs2ZnGreen)
	hs2ZnPipes(m, v3(cx+0.35, cy-0.5, zb+h+0.12), v3(cx-0.3, cy-0.5, zb+h+0.42), v3(0, 1, 0), 2, 0.03)
	hs2ZnBox(m, v3(cx-hx+0.06, cy, zb), 0.05, hy-0.05, h-0.08, hs2ZnGreen.Scale(0.85), 2)
	m.SetMat(MatMetal)
	cf := FrameAlong(v3(cx-0.2, cy-0.1, zb+0.25), v3(s*0.82, s*0.42, zb+0.55), v3(0, 0, 1))
	L := v3(s*0.82, s*0.42, zb+0.55).Sub(v3(cx-0.2, cy-0.1, zb+0.25)).Len()
	m.BevelBox(cf.At(L/2, 0, 0), L/2, 0.1, 0.03, 0.01, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.2))
	m.SetMat(MatFlat)
	for i := 0; i < 6; i++ {
		t := (float64(i) + 0.5) / 6 * L
		m.SetMat(MatRock)
		m.Ellipsoid(cf.P(t-0.04, 0, 0.05), cf.P(t+0.04, 0.02, 0.06), 0.035, 6, xseWCarbon)
	}
	m.SetMat(MatMetal)
	for _, t := range []float64{0.3, 0.7} {
		p := cf.P(L*t, 0, -0.03)
		m.Tube(p, v3(p.X, p.Y, zb), 0.02, 5, hs2ZnSteel)
	}
	gp := v3(s*0.8, s*0.36, zb)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(W.At(gp.X+d*0.22, gp.Y, gp.Z+0.18), 0.04, 0.16, 0.18, 0.01, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.4))
	}
	m.LatheAxis(v3(gp.X-0.28, gp.Y, gp.Z+0.42), v3(1, 0, 0), 0.56, [][2]float64{{0, 0.17}, {0.08, 0.2}, {0.92, 0.2}, {1, 0.17}}, 16, hs2ZnGreen.Scale(0.95), true)
	for _, t := range []float64{0.12, 0.5, 0.88} {
		hs2Ring(m, v3(gp.X-0.28+0.56*t, gp.Y, gp.Z+0.42), v3(1, 0, 0), 0.205, 0.035, 16, hs2ZnBrass.Scale(0.8))
	}
	m.LatheAxis(v3(gp.X, gp.Y, gp.Z+0.58), v3(0, 0, 1), 0.22, [][2]float64{{0, 0.08}, {1, 0.2}}, 4, hs2ZnSteel.Scale(0.8), false)
	m.SetMat(MatFlat)
	m.GlowDot(hs2ZnGlow, v3(gp.X+0.3, gp.Y, gp.Z+0.42), 0.04)
	xseZStack(m, v3(s*0.86, s*0.68, zb), 0.85+0.12*a, 0.07)
	m.SetMat(MatRock)
	for i := 0; i < 7; i++ {
		q := v3(s*0.66+0.12*float64(i%3), s*0.82+0.08*float64(i/3), zb)
		hs2Blob(m, q, 0.1+0.02*float64(i%2), 0.1+0.04*float64(i%3), 7, xseWCarbon.Scale(0.9+0.1*float64(i%3)))
	}
	xseZBanner(m, xseZFY(cy+hy), cx+0.25, zb+h-0.06, 0.14, 0.32, c.PC)
	xseZBarrels(m, v3(s*0.12, s*0.12, zb), 2)
}

func xseZOre(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	zb := 0.05
	xseZBase(m, 0.05, 0.05, s-0.05, s-0.05, zb)
	ctr := v3(s*0.38, s*0.42, zb)
	hx, hy, h := 0.48, 0.5, 0.62+0.04*a
	top := xseZShed(m, ctr, hx, hy, h, 1, 17, hs2ZnGreen)
	xseZShutter(m, xseZFY(ctr.Y+hy), ctr.X, zb, 0.22, 0.38)
	xseZWinX(m, ctr.X+hx, ctr.Y, zb+0.42, 0.24, 0.14, c.Age >= 1)
	xseZBanner(m, xseZFY(ctr.Y+hy), ctr.X-0.36, zb+h-0.05, 0.12, 0.28, c.PC)
	xseZAntennas(m, v3(ctr.X-0.3, ctr.Y-0.25, top), 2+c.Age/2, 0.3)
	hp := v3(s*0.78, s*0.3, zb)
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
		m.Tube(hp.Add(v3(q[0]*0.15, q[1]*0.15, 0)), hp.Add(v3(q[0]*0.13, q[1]*0.13, 0.6)), 0.02, 5, hs2ZnBlack.Scale(1.4))
	}
	m.SetMat(MatScrap)
	m.LatheAxis(hp.Add(v3(0, 0, 0.45)), v3(0, 0, 1), 0.42, [][2]float64{{0, 0.06}, {0.5, 0.2}, {1, 0.25}}, 4, hs2ZnRust.Scale(1.05), false)
	m.SetMat(MatRock)
	hs2Blob(m, hp.Add(v3(0, 0, 0.78)), 0.2, 0.12, 8, xseWOre)
	m.SetMat(MatMetal)
	a0, a1 := hp.Add(v3(0, 0, 0.42)), v3(ctr.X+hx-0.05, ctr.Y-0.15, top-0.05)
	cf := FrameAlong(a0, a1, v3(0, 0, 1))
	L := a1.Sub(a0).Len()
	m.BevelBox(cf.At(L/2, 0, 0), L/2, 0.08, 0.03, 0.01, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.2))
	m.Tube(cf.P(L*0.5, 0, -0.03), v3(cf.P(L*0.5, 0, 0).X, cf.P(L*0.5, 0, 0).Y, zb), 0.02, 5, hs2ZnSteel)
	m.SetMat(MatRock)
	for i := 0; i < 5; i++ {
		q := v3(s*0.7+0.13*float64(i%3), s*0.72+0.12*float64(i/3), zb)
		hs2Blob(m, q, 0.12, 0.12+0.03*float64(i%2), 7, xseWOre.Scale(0.85+0.1*float64(i%3)))
	}
	bp := v3(s*0.86, s*0.88, zb)
	m.SetMat(MatMetal)
	m.BevelBox(W.At(bp.X, bp.Y, zb+0.1), 0.14, 0.12, 0.1, 0.015, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.4))
	m.SetMat(MatCrystal)
	n0 := len(m.cur.F)
	for i := 0; i < 4; i++ {
		q := bp.Add(v3(-0.07+0.05*float64(i), -0.04+0.03*float64(i%2), 0.18))
		m.LatheAxis(q, v3(0.15*float64(i%2)-0.07, 0.05, 1).Norm(), 0.12+0.03*float64(i%2), [][2]float64{{0, 0.03}, {0.7, 0.035}, {1, 0}}, 6, xseWNova, true)
	}
	hs2GlowFrom(m, n0)
	xseZCrane(m, v3(ctr.X+0.25, ctr.Y+0.3, top-0.1), v3(1, 0.4, 0), 0.4, 0.45)
}

func xseZFood(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	zb := 0.05
	xseZBase(m, 0.05, 0.05, s-0.05, s-0.05, zb)
	ctr := v3(s*0.36, s*0.5, zb)
	hx, hy, h := 0.46, 0.58, 0.66+0.04*a
	top := xseZShed(m, ctr, hx, hy, h, 0, 19, hs2ZnGreen)
	xseZShutter(m, xseZFY(ctr.Y+hy), ctr.X+0.05, zb, 0.24, 0.42)
	xseZWinX(m, ctr.X+hx, ctr.Y+0.25, zb+0.45, 0.2, 0.14, c.Age >= 1)
	xseZWinX(m, ctr.X+hx, ctr.Y-0.3, zb+0.45, 0.2, 0.14, false)
	m.SetMat(MatMetal)
	for i, q := range []V3{v3(ctr.X+0.25, ctr.Y-0.2, zb+h+0.12), v3(ctr.X+0.25, ctr.Y+0.25, zb+h+0.12)} {
		m.LatheAxis(q, v3(0, 0, 1), 0.12, [][2]float64{{0, 0.09}, {1, 0.09}}, 10, hs2ZnSteel.Scale(0.85), false)
		m.SetMat(MatGrate)
		m.LatheAxis(q.Add(v3(0, 0, 0.12)), v3(0, 0, 1), 0.005, [][2]float64{{0, 0.085}, {1, 0.085}}, 10, hs2ZnBlack, true)
		m.SetMat(MatMetal)
		_ = i
	}
	_ = top
	for i, p := range []V3{v3(s*0.8, s*0.3, zb), v3(s*0.8, s*0.66, zb)} {
		hh := 1.0 + 0.1*a - 0.12*float64(i)
		xseZTank(m, p, 0.2, hh, ternRGB(i == 0, hs2ZnSteel.Scale(0.9), hs2ZnGreen.Scale(1.05)))
		m.SetMat(MatMetal)
		m.Tube(p.Add(v3(-0.18, 0, hh*0.85)), v3(ctr.X+hx, p.Y, hh*0.85), 0.035, 8, hs2ZnBrass.Scale(0.8))
	}
	m.SetMat(MatPaint)
	W := WorldFrame()
	for i, q := range []V3{v3(s*0.6, s*0.9, zb), v3(s*0.72, s*0.9, zb), v3(s*0.66, s*0.9, zb+0.13)} {
		m.BevelBox(W.At(q.X, q.Y, q.Z+0.065).Yaw(0.1*float64(i)), 0.06, 0.06, 0.065, 0.01, hexc(0x8a6a3a), hexc(0x9a7a4a))
	}
	xseZBanner(m, xseZFY(ctr.Y+hy), ctr.X-0.33, zb+h-0.05, 0.12, 0.3, c.PC)
	hs2ZnHook(m, v3(ctr.X+hx+0.01, ctr.Y, zb+h*0.8), v3(1, 0, 0), 0.08, hs2ZnBrass)
}

func xseZFarm(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := WorldFrame()
	xseZGround(m, s, xseZDirt)
	nr := 6
	for i := 0; i < nr; i++ {
		y := s*0.14 + float64(i)*(s*0.72)/float64(nr-1)
		m.SetMat(MatMetal)
		m.BevelBox(W.At(s*0.52, y, 0.07), s*0.36, 0.08, 0.05, 0.01, hs2ZnSteel.Scale(0.7), hs2ZnBlack.Scale(1.3))
		m.SetMat(MatLeaf)
		for j := 0; j < 7; j++ {
			x := s*0.2 + float64(j)*s*0.64/6
			hs2Blob(m, v3(x, y, 0.11), 0.07, 0.12+0.03*float64((i+j)%3), 6, hs2YamLeaf.Scale(0.9+0.08*float64((i*3+j)%3)))
		}
	}
	m.SetMat(MatMetal)
	m.Tube(v3(s*0.12, s*0.1, 0.14), v3(s*0.12, s*0.9, 0.14), 0.025, 6, hs2ZnBrass.Scale(0.75))
	xseZFence(m, v3(s*0.04, s*0.97, 0.03), v3(s*0.96, s*0.97, 0.03), 0.22)
	xseZFence(m, v3(s*0.97, s*0.04, 0.03), v3(s*0.97, s*0.96, 0.03), 0.22)
	xseZTank(m, v3(s*0.1, s*0.08, 0.03), 0.12, 0.42, hs2ZnSteel.Scale(0.85))
	m.SetMat(MatMetal)
	m.BevelBox(W.At(s*0.1, s*0.22, 0.12), 0.07, 0.07, 0.09, 0.01, hs2ZnGreen, hs2ZnGreen.Scale(1.1))
	m.Tube(v3(s*0.1, s*0.22, 0.3), v3(s*0.1, s*0.22, 0.7), 0.012, 5, hs2ZnSteel)
	m.SetMat(MatCloth)
	m.Face(c.PC, v3(s*0.1, s*0.22, 0.7), v3(s*0.1, s*0.42, 0.66), v3(s*0.1, s*0.42, 0.56), v3(s*0.1, s*0.22, 0.58))
	if c.Age >= 2 {
		for _, y := range []float64{s * 0.3, s * 0.7} {
			xseZLamp(m, v3(s*0.9, y, 0.03), 0.6)
		}
	}
}

func xseZDock(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	m.SetMat(MatFlat)
	m.Face(xseZWater, v3(0.05, 0.05, 0.005), v3(s-0.05, 0.05, 0.005), v3(s-0.05, s-0.05, 0.005), v3(0.05, s-0.05, 0.005))
	dz := 0.22
	m.SetMat(MatScrap)
	m.BevelBox(W.At(s*0.16, s*0.5, dz), s*0.14, s*0.46, 0.04, 0.01, hs2ZnRust.Scale(0.85), hs2ZnSteel.Scale(0.65))
	for _, y := range []float64{s * 0.12, s * 0.88} {
		m.BevelBox(W.At(s*0.6, y, dz), s*0.36, 0.17, 0.04, 0.01, hs2ZnRust.Scale(0.85), hs2ZnSteel.Scale(0.65))
	}
	m.SetMat(MatMetal)
	for _, x := range []float64{0.06, 0.3, 0.55, 0.8, 0.95} {
		for _, y := range []float64{0.06, 0.18, 0.82, 0.94} {
			if x < 0.25 || y < 0.2 || y > 0.8 {
				m.LatheAxis(v3(s*x, s*y, -0.1), v3(0, 0, 1), dz+0.08, [][2]float64{{0, 0.04}, {1, 0.04}}, 6, hs2ZnBlack.Scale(1.3), true)
			}
		}
	}
	dcx, dcy := s*0.55, s*0.5
	hb := 0.95 + 0.08*a
	for _, x := range []float64{-0.75, -0.25, 0.25, 0.75} {
		for _, d := range []float64{-1, 1} {
			m.BevelBox(W.At(dcx+x, dcy+d*0.82, dz+hb/2), 0.04, 0.04, hb/2, 0.01, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.4))
		}
	}
	xseZRoof(m, v3(dcx, dcy, dz+hb), 0.82, 0.82, 2, hs2ZnGreen)
	m.SetMat(MatMetal)
	m.TubePath(Spline([]V3{v3(dcx-0.7, dcy, 0.2), v3(dcx-0.2, dcy, 0.08), v3(dcx+0.4, dcy, 0.1), v3(dcx+0.8, dcy, 0.3)}, 3), 0.035, 0.03, 6, hs2ZnSteel)
	for i := 0; i < 6; i++ {
		x := dcx - 0.55 + float64(i)*0.24
		w := 0.32 - 0.03*math.Abs(float64(i)-2.5)
		m.TubePath(Spline([]V3{v3(x, dcy-w, 0.42), v3(x, dcy-w*0.8, 0.18), v3(x, dcy, 0.1), v3(x, dcy+w*0.8, 0.18), v3(x, dcy+w, 0.42)}, 2), 0.016, 0.016, 5, hs2ZnBrass.Scale(0.7))
	}
	m.SetMat(MatPaint)
	m.Extrude(Frame{v3(dcx, dcy, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.7, 0.2}, {-0.1, 0.08}, {-0.1, 0.42}, {-0.7, 0.42}}, -0.3, 0.3, 0.02, hs2ZnGreen.Scale(0.85), hs2ZnGreen)
	xseZCrane(m, v3(s*0.88, s*0.12, dz), v3(-0.4, 1, 0), 1.3+0.1*a, 0.9)
	if c.Age >= 1 {
		xseZCrane(m, v3(s*0.88, s*0.88, dz), v3(-0.4, -1, 0), 1.15+0.1*a, 0.8)
	}
	hs2ZnContainers(m, v3(s*0.14, s*0.3, dz+0.04), v3(0, 1, 0), xseZCont)
	xseZLamp(m, v3(s*0.95, s*0.2, dz), 0.45)
	xseZLamp(m, v3(s*0.95, s*0.8, dz), 0.45)
	m.SetMat(MatCloth)
	for _, d := range []float64{-1, 1} {
		p := v3(dcx+0.75, dcy+d*0.86, dz+hb-0.02)
		m.Face(c.PC, p.Add(v3(0, -0.1, 0)), p.Add(v3(0, 0.1, 0)), p.Add(v3(0, 0.1, -0.35)), p.Add(v3(0, 0, -0.42)), p.Add(v3(0, -0.1, -0.35)))
	}
	hs2ZnHook(m, v3(dcx+0.86, dcy, dz+hb+0.25), v3(1, 0, 0), 0.14, hs2ZnBrass)
}

func xseZMech(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	zb := 0.06
	xseZBase(m, 0.05, 0.05, s-0.05, s-0.05, zb)
	ctr := v3(s*0.42, s*0.44, zb)
	hx, hy, h := 0.95, 0.75, 1.05+0.08*a
	top := xseZShed(m, ctr, hx, hy, h, 2, 23, hs2ZnGreen)
	xseZShutter(m, xseZFY(ctr.Y+hy), ctr.X+0.1, zb, 0.45, 0.78)
	xseZBanner(m, xseZFY(ctr.Y+hy), ctr.X-0.62, zb+h-0.06, 0.16, 0.42, c.PC)
	hs2ZnHook(m, v3(ctr.X+0.1, ctr.Y+hy+0.02, zb+h*0.9), v3(0, 1, 0), 0.12, hs2ZnBrass)
	lit := c.Age >= 2
	for _, y := range []float64{ctr.Y + 0.35, ctr.Y - 0.05, ctr.Y - 0.45} {
		xseZWinX(m, ctr.X+hx, y, zb+h*0.68, 0.22, 0.16, lit)
	}
	m.SetMat(MatMetal)
	for _, x := range []float64{-0.45, 0.35} {
		q := v3(ctr.X+x, ctr.Y, top-0.02)
		m.LatheAxis(q, v3(0, 0, 1), 0.14, [][2]float64{{0, 0.12}, {1, 0.11}}, 12, hs2ZnSteel.Scale(0.85), false)
		m.SetMat(MatGrate)
		m.LatheAxis(q.Add(v3(0, 0, 0.14)), v3(0, 0, 1), 0.005, [][2]float64{{0, 0.105}, {1, 0.105}}, 12, hs2ZnBlack, true)
		m.SetMat(MatMetal)
	}
	gx := s * 0.9
	gh := 1.25 + 0.08*a
	for _, y := range []float64{s * 0.2, s * 0.72} {
		m.BevelBox(W.At(gx, y, zb+gh/2), 0.04, 0.04, gh/2, 0.01, hs2ZnBrass.Scale(0.7), hs2ZnBrass.Scale(0.75))
	}
	m.BevelBox(W.At(gx, s*0.46, zb+gh), 0.05, s*0.3, 0.05, 0.01, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.4))
	ep := v3(gx, s*0.42, zb+0.55)
	m.Tube(v3(ep.X, ep.Y, zb+gh), ep.Add(v3(0, 0, 0.18)), 0.006, 4, hs2Black)
	m.LatheAxis(ep.Add(v3(0.0, -0.22, 0)), v3(0, 1, 0), 0.44, [][2]float64{{0, 0.1}, {0.15, 0.15}, {0.85, 0.15}, {1, 0.12}}, 12, hs2ZnSteel.Scale(0.85), true)
	hs2Ring(m, ep, v3(0, 1, 0), 0.155, 0.05, 12, hs2ZnBrass.Scale(0.8))
	xseZShed(m, v3(s*0.12, s*0.82, zb), 0.12, 0.12, 0.5, 1, 29, hs2ZnGreen.Scale(0.9))
	xseZStack(m, v3(ctr.X-0.7, ctr.Y-0.5, top-0.25), 0.55+0.1*a, 0.07)
	hs2ZnContainers(m, v3(s*0.72, s*0.92, zb), v3(1, 0, 0), xseZCont[2:])
}

func xseZWar(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	zb := 0.06
	xseZBase(m, 0.05, 0.05, s-0.05, s-0.05, zb)
	ctr := v3(s*0.38, s*0.42, zb)
	hx, hy, h := 0.8, 0.7, 0.9+0.07*a
	top := xseZShed(m, ctr, hx, hy, h, 0, 31, hs2ZnGreen)
	xseZShutter(m, xseZFY(ctr.Y+hy), ctr.X+0.2, zb, 0.34, 0.55)
	xseZBanner(m, xseZFY(ctr.Y+hy), ctr.X-0.45, zb+h-0.06, 0.14, 0.38, c.PC)
	for _, y := range []float64{ctr.Y + 0.3, ctr.Y - 0.3} {
		xseZWinX(m, ctr.X+hx, y, zb+h*0.65, 0.24, 0.16, c.Age >= 1)
	}
	hs2ZnHook(m, v3(ctr.X+hx+0.01, ctr.Y, zb+h*0.32), v3(1, 0, 0), 0.1, hs2ZnBrass)
	for i := 0; i < 2+c.Age/2; i++ {
		xseZStack(m, v3(ctr.X-0.55+0.28*float64(i), ctr.Y-0.4+0.15*float64(i%2), top-0.3), 0.6+0.15*float64(i%2)+0.1*a, 0.08)
	}
	hs2ZnPipes(m, v3(ctr.X+0.7, ctr.Y+0.55, zb+h+0.1), v3(ctr.X-0.1, ctr.Y+0.55, top-0.05), v3(0, 1, 0), 3, 0.03)
	pp := v3(s*0.86, s*0.3, zb)
	m.SetMat(MatMetal)
	m.BevelBox(W.At(pp.X, pp.Y, zb+0.08), 0.2, 0.2, 0.08, 0.015, hs2ZnBlack.Scale(1.3), hs2ZnSteel.Scale(0.7))
	for _, d := range []float64{-1, 1} {
		m.Tube(pp.Add(v3(0, d*0.16, 0.16)), pp.Add(v3(0, d*0.16, 0.8)), 0.035, 8, hs2ZnSteel)
	}
	m.BevelBox(W.At(pp.X, pp.Y, zb+0.82), 0.12, 0.22, 0.06, 0.01, hs2ZnGreen, hs2ZnGreen.Scale(1.1))
	m.Tube(pp.Add(v3(0, 0, 0.76)), pp.Add(v3(0, 0, 0.45)), 0.05, 8, hs2ZnBrass.Scale(0.85))
	m.BevelBox(W.At(pp.X, pp.Y, zb+0.4), 0.14, 0.14, 0.04, 0.01, hs2ZnSteel.Scale(0.8), hs2ZnSteel)
	m.SetMat(MatFlat)
	m.GlowDot(hs2ZnGlow, pp.Add(v3(0, 0, 0.2)), 0.05)
	rp := v3(s*0.85, s*0.75, zb)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.Tube(rp.Add(v3(0, d*0.22, 0)), rp.Add(v3(0, d*0.22, 0.45)), 0.018, 5, hs2ZnBlack.Scale(1.4))
	}
	m.Tube(rp.Add(v3(0, -0.24, 0.42)), rp.Add(v3(0, 0.24, 0.42)), 0.014, 5, hs2ZnBlack.Scale(1.4))
	for i := 0; i < 4; i++ {
		y := -0.15 + 0.1*float64(i)
		m.Tube(rp.Add(v3(0.05, y, 0.02)), rp.Add(v3(-0.04, y, 0.5)), 0.018, 6, hs2Gun)
	}
	m.SetMat(MatPaint)
	for i := 0; i < 4; i++ {
		m.BevelBox(W.At(s*0.62, s*0.9, zb+0.02+0.035*float64(i)).Yaw(0.15*float64(i%2)), 0.2, 0.12, 0.016, 0.006, hs2ZnGreen.Scale(0.9+0.05*float64(i%2)), hs2ZnGreen.Scale(1.05))
	}
}

func xseZFreighter(m *Mesh, p V3, L float64, yaw float64, pc RGB) {
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(yaw)
	hull := hexc(0x9a968c)
	m.SetMat(MatPaint)
	m.LatheAxis(f.P(0, 0, 0.08*L), v3(0, 0, 1), 0.2*L, [][2]float64{{0, 0.38 * L}, {0.4, 0.42 * L}, {0.7, 0.36 * L}, {1, 0.18 * L}}, 24, hull, true)
	m.LatheAxis(f.P(0, 0, 0.08*L), v3(0, 0, -1), 0.06*L, [][2]float64{{0, 0.38 * L}, {1, 0.28 * L}}, 24, hull.Scale(0.85), true)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(f.At(0.48*L, d*0.12*L, 0.15*L), 0.18*L, 0.07*L, 0.04*L, 0.02*L, hull, hull.Scale(1.05))
	}
	m.Tube(f.P(0.15*L, -0.35*L, 0.17*L), f.P(0.45*L, -0.48*L, 0.17*L), 0.06*L, 10, hull)
	m.SetMat(MatGlass)
	m.LatheAxis(f.P(0.45*L, -0.48*L, 0.17*L), f.X.Mul(0.9).Add(f.Y.Mul(-0.4)).Norm(), 0.06*L, [][2]float64{{0, 0.06 * L}, {1, 0.02 * L}}, 10, hexc(0x3a4a58), true)
	m.SetMat(MatMetal)
	m.LatheAxis(f.P(-0.05*L, 0.1*L, 0.28*L), v3(0, 0, 1), 0.04*L, [][2]float64{{0, 0.08 * L}, {1, 0.06 * L}}, 10, hs2ZnSteel, true)
	m.Tube(f.P(-0.05*L, 0.1*L, 0.31*L), f.P(0.12*L, 0.12*L, 0.33*L), 0.012*L, 5, hs2Gun)
	xseZDish(m, f.P(-0.15*L, -0.18*L, 0.26*L), f.X.Add(v3(0, 0, 0.6)), 0.09*L)
	m.SetMat(MatFlat)
	m.Glow(hexc(0x8ab8ff), f.P(-0.36*L, -0.25*L, 0.14*L), f.P(-0.36*L, 0.25*L, 0.14*L), f.P(-0.33*L, 0.25*L, 0.2*L), f.P(-0.33*L, -0.25*L, 0.2*L))
	m.SetMat(MatPaint)
	m.Groove(f.P(0.0, -0.3*L, 0.25*L), f.P(0.3*L, -0.1*L, 0.24*L), v3(0, 0, 1), 0.04*L, pc)
}

func xseZPort(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	zb := 0.05
	xseZBase(m, 0.05, 0.05, s-0.05, s-0.05, zb)
	pp := v3(s*0.6, s*0.58, zb)
	xseZPad(m, pp, 1.25)
	xseZFreighter(m, pp.Add(v3(0, 0, 0.12)), 1.75, 0.5, c.PC)
	ctr := v3(s*0.17, s*0.42, zb)
	top := xseZShed(m, ctr, 0.38, 0.58, 0.85+0.06*a, 0, 37, hs2ZnGreen)
	xseZShutter(m, xseZFX(ctr.X+0.38), -ctr.Y+0.05, zb, 0.2, 0.42)
	_ = top
	tp := v3(s*0.14, s*0.86, zb)
	th := 1.7 + 0.15*a
	m.SetMat(MatMetal)
	m.LatheAxis(tp, v3(0, 0, 1), th, [][2]float64{{0, 0.2}, {0.15, 0.15}, {1, 0.12}}, 8, hs2ZnGreen.Scale(0.95), false)
	hs2Ring(m, tp.Add(v3(0, 0, th*0.4)), v3(0, 0, 1), 0.145, 0.04, 8, hs2ZnBrass.Scale(0.8))
	m.LatheAxis(tp.Add(v3(0, 0, th)), v3(0, 0, 1), 0.28, [][2]float64{{0, 0.15}, {0.2, 0.3}, {0.8, 0.3}, {1, 0.2}}, 12, hs2ZnBlack.Scale(1.4), true)
	m.SetMat(MatFlat)
	n0 := len(m.cur.F)
	m.LatheAxis(tp.Add(v3(0, 0, th+0.08)), v3(0, 0, 1), 0.12, [][2]float64{{0, 0.305}, {1, 0.305}}, 12, xseZLit.Scale(0.5), false)
	hs2GlowFrom(m, n0)
	xseZAntennas(m, tp.Add(v3(0, 0, th+0.28)), 3, 0.35)
	xseZDish(m, tp.Add(v3(0.12, -0.1, th+0.28)), v3(1, -0.3, 0.8), 0.18)
	xseZBanner(m, Frame{tp.Add(v3(0.15, 0.1, 0)), v3(0.7, -0.7, 0).Norm(), v3(0.7, 0.7, 0).Norm(), v3(0, 0, 1)}, 0, th*0.85, 0.14, 0.4, c.PC)
	hs2ZnContainers(m, v3(s*0.5, s*0.08, zb), v3(1, 0, 0), xseZCont)
	if c.Age >= 2 {
		hs2ZnContainers(m, v3(s*0.88, s*0.12, zb), v3(0, 1, 0), xseZCont[1:])
	}
	xseZTank(m, v3(s*0.92, s*0.92, zb), 0.17, 0.6, hs2ZnSteel.Scale(0.85))
	hs2ZnHook(m, v3(ctr.X+0.39, ctr.Y-0.32, zb+0.65), v3(1, 0, 0), 0.1, hs2ZnBrass)
}

func xseZTemple(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	xseZBase(m, 0.05, 0.05, s-0.05, s-0.05, 0.06)
	blk := hexc(0x1e201c)
	C := v3(s*0.46, s*0.46, 0.06)
	m.SetMat(MatScrap)
	m.ExtrudeZ(W.At(C.X, C.Y, C.Z), secOctC(1.9, 1.9, 0.4), 0, 0.12, 0.02, hs2ZnRust.Scale(0.7), hs2ZnRust.Scale(0.85))
	m.SetMat(MatMetal)
	m.ExtrudeZ(W.At(C.X, C.Y, C.Z+0.12), secOctC(1.5, 1.5, 0.32), 0, 0.12, 0.02, blk, blk.Scale(1.3))
	z := C.Z + 0.24
	H := 1.9 + 0.25*a
	m.SetMat(MatPaint)
	m.LoftF(Frame{v3(C.X, C.Y, z), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}, []float64{0, H * 0.35, H * 0.38, H * 0.7, H * 0.73, H}, [][][2]float64{secOctC(0.9, 0.9, 0.25), secOctC(0.72, 0.72, 0.2), secOctC(0.62, 0.62, 0.18), secOctC(0.46, 0.46, 0.13), secOctC(0.38, 0.38, 0.11), secOctC(0.08, 0.08, 0.02)}, blk, true)
	m.SetMat(MatMetal)
	for _, t := range []float64{0.36, 0.715} {
		hs2Ring(m, v3(C.X, C.Y, z+H*t), v3(0, 0, 1), 0.38-0.1*t, 0.04, 8, hs2ZnBrass.Scale(0.75))
	}
	m.SetMat(MatFlat)
	for _, d := range []V3{v3(1, 0, 0), v3(0, 1, 0)} {
		for i := 0; i < 5; i++ {
			t := 0.08 + 0.16*float64(i)
			w := 0.45 - 0.37*t
			p := v3(C.X, C.Y, z+H*t).Add(d.Mul(w + 0.01))
			m.GlowDot(hs2ZnGlow, p, 0.035)
		}
		m.Glow(hs2ZnGlow.Scale(0.7), v3(C.X, C.Y, z+0.05).Add(d.Mul(0.455)).Add(v3(d.Y, d.X, 0).Mul(-0.06)), v3(C.X, C.Y, z+0.05).Add(d.Mul(0.455)).Add(v3(d.Y, d.X, 0).Mul(0.06)), v3(C.X, C.Y, z+H*0.33).Add(d.Mul(0.37)).Add(v3(d.Y, d.X, 0).Mul(0.03)), v3(C.X, C.Y, z+H*0.33).Add(d.Mul(0.37)).Add(v3(d.Y, d.X, 0).Mul(-0.03)))
	}
	m.GlowDot(hexc(0xff3010), v3(C.X, C.Y, z+H+0.06), 0.06)
	hs2ZnHook(m, v3(C.X+0.25, C.Y+0.25, z+H*0.55), v3(1, 1, 0), 0.12, hs2ZnBrass)
	m.SetMat(MatFlat)
	m.Extrude(Frame{v3(C.X+0.452, C.Y, z), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.14, 0}, {0.14, 0}, {0.14, 0.38}, {0, 0.5}, {-0.14, 0.38}}, -0.02, 0.01, 0, hexc(0x100808), hexc(0x100808))
	m.Glow(hexc(0xff4020).Scale(0.5), v3(C.X+0.465, C.Y-0.1, z+0.02), v3(C.X+0.465, C.Y+0.1, z+0.02), v3(C.X+0.465, C.Y+0.1, z+0.35), v3(C.X+0.465, C.Y-0.1, z+0.35))
	xseZBanner(m, xseZFX(C.X+0.46), -(C.Y + 0.28), z+0.7, 0.12, 0.35, c.PC)
	xseZBanner(m, xseZFX(C.X+0.46), -(C.Y - 0.28), z+0.7, 0.12, 0.35, c.PC)
	for _, q := range []V3{v3(s*0.15, s*0.85, 0.06), v3(s*0.85, s*0.15, 0.06)} {
		m.SetMat(MatPaint)
		m.BevelBox(W.At(q.X, q.Y, q.Z+0.2), 0.16, 0.16, 0.2, 0.02, blk, blk.Scale(1.2))
		m.LatheAxis(q.Add(v3(0, 0, 0.4)), v3(0, 0, 1), 0.25, [][2]float64{{0, 0.16}, {1, 0}}, 4, blk.Scale(1.1), true)
		m.SetMat(MatCrystal)
		n0 := len(m.cur.F)
		m.BevelBox(W.At(q.X, q.Y, q.Z+0.75).Yaw(0.6).Pitch(0.6), 0.05, 0.05, 0.05, 0.005, hexc(0xff3020), hexc(0xff5030))
		hs2GlowFrom(m, n0)
	}
	for _, d := range []float64{-1, 1} {
		bp := v3(C.X+0.85, C.Y+d*0.42, 0.06)
		m.SetMat(MatMetal)
		m.LatheAxis(bp, v3(0, 0, 1), 0.32, [][2]float64{{0, 0.07}, {0.2, 0.035}, {0.8, 0.035}, {1, 0.08}}, 8, hs2ZnBlack.Scale(1.4), true)
		m.GlowDot(hs2ZnGlow, bp.Add(v3(0, 0, 0.36)), 0.06)
	}
}

func xseZResearch(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	zb := 0.06
	xseZBase(m, 0.05, 0.05, s-0.05, s-0.05, zb)
	c1 := v3(s*0.36, s*0.4, zb)
	top := xseZShed(m, c1, 0.62, 0.6, 1.15+0.08*a, 1, 41, hs2ZnGreen)
	xseZDoor(m, xseZFY(c1.Y+0.6), c1.X+0.2, zb)
	for _, x := range []float64{c1.X - 0.3, c1.X + 0.45} {
		xseZWinY(m, c1.Y+0.6, x, zb+0.75, 0.2, 0.18, true)
	}
	for _, y := range []float64{c1.Y + 0.3, c1.Y - 0.3} {
		xseZWinX(m, c1.X+0.62, y, zb+0.75, 0.22, 0.18, true)
		xseZWinX(m, c1.X+0.62, y, zb+0.35, 0.22, 0.14, c.Age >= 1)
	}
	xseZBanner(m, xseZFY(c1.Y+0.6), c1.X-0.05, zb+1.1, 0.14, 0.32, c.PC)
	m.SetMat(MatMetal)
	m.LatheAxis(v3(c1.X-0.1, c1.Y-0.05, top-0.05), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.36}, {1, 0.34}}, 16, hs2ZnBlack.Scale(1.3), true)
	m.SetMat(MatGlass)
	hs2Dome(m, v3(c1.X-0.1, c1.Y-0.05, top+0.03), v3(0, 0, 1), 0.32, 0.3, 16, 0, hexc(0x5a8a6a))
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		a := float64(i) * math.Pi / 4
		d := v3(math.Cos(a), math.Sin(a), 0)
		m.TubePath([]V3{v3(c1.X-0.1, c1.Y-0.05, top+0.03).Add(d.Mul(0.325)), v3(c1.X-0.1, c1.Y-0.05, top+0.03+0.31), v3(c1.X-0.1, c1.Y-0.05, top+0.03).Add(d.Mul(-0.325))}, 0.01, 0.01, 4, hs2ZnBrass.Scale(0.75))
	}
	c2 := v3(s*0.8, s*0.72, zb)
	t2 := xseZShed(m, c2, 0.38, 0.4, 0.6, 0, 43, hs2ZnGreen.Scale(0.92))
	xseZWinX(m, c2.X+0.38, c2.Y, zb+0.38, 0.2, 0.14, true)
	xseZDish(m, v3(c2.X-0.1, c2.Y-0.1, t2-0.1), v3(0.6, 0.5, 0.8), 0.28+0.03*a)
	xseZAntennas(m, v3(c1.X+0.35, c1.Y+0.3, top), 3+c.Age, 0.4)
	xseZTank(m, v3(s*0.86, s*0.2, zb), 0.15, 0.55, hs2ZnSteel.Scale(0.85))
	xseZPipeRun(m, v3(s*0.86-0.15, s*0.2, 0.35), v3(c1.X+0.62, s*0.2, 0.35), 0.03, hs2ZnBrass.Scale(0.75))
}

func xseZHeavy(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	zb := 0.06
	xseZBase(m, 0.05, 0.05, s-0.05, s-0.05, zb)
	ctr := v3(s*0.38, s*0.4, zb)
	hx, hy, h := 1.2, 1.0, 1.25+0.1*a
	top := xseZShed(m, ctr, hx, hy, h, 0, 47, hs2ZnGreen)
	xseZShutter(m, xseZFY(ctr.Y+hy), ctr.X+0.15, zb, 0.6, 0.95)
	xseZBanner(m, xseZFY(ctr.Y+hy), ctr.X-0.85, zb+h-0.06, 0.18, 0.5, c.PC)
	hs2ZnHook(m, v3(ctr.X+0.15, ctr.Y+hy+0.02, zb+h*0.88), v3(0, 1, 0), 0.13, hs2ZnBrass)
	for _, y := range []float64{ctr.Y + 0.55, ctr.Y, ctr.Y - 0.55} {
		xseZWinX(m, ctr.X+hx, y, zb+h*0.7, 0.26, 0.18, c.Age >= 2)
	}
	xseZStack(m, v3(ctr.X-0.9, ctr.Y-0.6, top-0.2), 0.7+0.1*a, 0.1)
	xseZStack(m, v3(ctr.X-0.6, ctr.Y-0.75, top-0.25), 0.55+0.1*a, 0.08)
	hs2ZnPipes(m, v3(ctr.X+1.0, ctr.Y-0.8, zb+h+0.12), v3(ctr.X-0.2, ctr.Y-0.8, top-0.02), v3(0, 1, 0), 4, 0.035)
	gh := h + 0.25
	for _, y := range []float64{s * 0.12, s * 0.7} {
		m.SetMat(MatMetal)
		m.BevelBox(W.At(s*0.92, y, zb+gh/2), 0.05, 0.05, gh/2, 0.01, hs2ZnBrass.Scale(0.7), hs2ZnBrass.Scale(0.75))
		m.BevelBox(W.At(ctr.X+0.2, y, zb+gh), s*0.92-ctr.X-0.2, 0.05, 0.05, 0.01, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.4))
	}
	m.BevelBox(W.At(s*0.82, s*0.41, zb+gh+0.06), 0.06, s*0.32, 0.05, 0.01, hs2ZnBrass.Scale(0.8), hs2ZnBrass.Scale(0.85))
	m.BevelBox(W.At(s*0.82, s*0.36, zb+gh-0.04), 0.1, 0.1, 0.08, 0.01, hs2ZnGreen, hs2ZnGreen.Scale(1.1))
	m.Tube(v3(s*0.82, s*0.36, zb+gh-0.1), v3(s*0.82, s*0.36, zb+0.75), 0.006, 4, hs2Black)
	jp := v3(s*0.82, s*0.36, zb)
	m.SetMat(MatMetal)
	m.BevelBox(W.At(jp.X, jp.Y, zb+0.12), 0.25, 0.4, 0.12, 0.015, hs2ZnBlack.Scale(1.3), hs2ZnSteel.Scale(0.7))
	m.LatheAxis(jp.Add(v3(0, -0.45, 0.42)), v3(0, 1, 0), 1.0, [][2]float64{{0, 0.1}, {0.25, 0.09}, {0.3, 0.07}, {0.95, 0.06}, {1, 0.075}}, 12, hs2ZnGreen.Scale(0.9), true)
	hs2Ring(m, jp.Add(v3(0, -0.25, 0.42)), v3(0, 1, 0), 0.105, 0.05, 12, hs2ZnBrass.Scale(0.8))
	m.BevelBox(W.At(jp.X, jp.Y-0.42, zb+0.42), 0.14, 0.12, 0.14, 0.02, hs2ZnGreen, hs2ZnGreen.Scale(1.1))
	m.SetMat(MatPaint)
	for i := 0; i < 3; i++ {
		m.BevelBox(W.At(s*0.55+0.2*float64(i), s*0.92, zb+0.07), 0.08, 0.06, 0.07, 0.01, hexc(0x5a5a3a), hexc(0x6a6a44))
	}
}

func xseZFort(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	xseZBase(m, 0.03, 0.03, s-0.03, s-0.03, 0.06)
	zb := 0.06
	exu := 0.62 + 0.06*a
	gr := hs2ZnGreen
	for _, e := range [][4]float64{{0.35, 0.35, s - 0.35, 0.35}, {s - 0.35, 0.35, s - 0.35, s - 0.35}, {s - 0.35, s - 0.35, 0.35, s - 0.35}, {0.35, s - 0.35, 0.35, 0.35}} {
		p0, p1 := v3(e[0], e[1], zb), v3(e[2], e[3], zb)
		f := FrameAlong(p0, p1, v3(0, 0, 1))
		L := p1.Sub(p0).Len()
		m.SetMat(MatPaint)
		m.Extrude(Frame{f.O, f.Y, f.X, f.Z}, [][2]float64{{-0.18, 0}, {0.18, 0}, {0.12, exu}, {-0.12, exu}}, 0, L, 0.02, gr.Scale(0.9), gr)
		m.SetMat(MatMetal)
		for t := 0.1; t < L-0.1; t += 0.24 {
			m.BevelBox(f.At(t, 0.08, exu+0.06), 0.06, 0.035, 0.06, 0.008, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.5))
		}
		m.SetMat(MatScrap)
		m.BevelBox(f.At(L*0.3, -0.16, exu*0.45), 0.2, 0.012, 0.14, 0.005, hs2ZnRust, hs2ZnRust.Scale(1.1))
		hs2ZnRivets(m, f.P(0.2, -0.155, exu*0.85), f.P(L-0.2, -0.155, exu*0.85), f.Y.Mul(-1), 0.16, 0.014, hs2ZnBrass.Scale(0.8))
	}
	for _, q := range [][2]float64{{0.35, 0.35}, {s - 0.35, 0.35}, {s - 0.35, s - 0.35}, {0.35, s - 0.35}} {
		p := v3(q[0], q[1], zb)
		th := exu + 0.35 + 0.05*a
		m.SetMat(MatPaint)
		m.LatheAxis(p, v3(0, 0, 1), th, [][2]float64{{0, 0.34}, {0.8, 0.3}, {1, 0.3}}, 12, gr.Scale(0.95), true)
		hs2Ring(m, p.Add(v3(0, 0, th*0.6)), v3(0, 0, 1), 0.31, 0.06, 12, c.PC)
		m.SetMat(MatMetal)
		hs2Ring(m, p.Add(v3(0, 0, th*0.3)), v3(0, 0, 1), 0.33, 0.04, 12, hs2ZnBrass.Scale(0.8))
		m.LatheAxis(p.Add(v3(0, 0, th)), v3(0, 0, 1), 0.14, [][2]float64{{0, 0.22}, {1, 0.18}}, 12, hs2ZnBlack.Scale(1.3), true)
		d := v3(1, 1, 0).Norm()
		for _, o := range []float64{-0.05, 0.05} {
			b := p.Add(v3(0, 0, th+0.08)).Add(v3(-d.Y, d.X, 0).Mul(o))
			m.Tube(b, b.Add(d.Mul(0.42)), 0.025, 6, hs2Gun)
		}
	}
	ctr := v3(s*0.46, s*0.46, zb)
	hh := 1.5 + 0.15*a
	top := xseZShed(m, ctr, 0.85, 0.85, hh, 0, 53, gr)
	hs2ZnPipes(m, v3(ctr.X+0.7, ctr.Y-0.6, zb+hh+0.12), v3(ctr.X-0.4, ctr.Y-0.6, top-0.02), v3(0, 1, 0), 4, 0.035)
	xseZStack(m, v3(ctr.X-0.6, ctr.Y-0.1, top-0.1), 0.7+0.1*a, 0.09)
	xseZStack(m, v3(ctr.X-0.35, ctr.Y+0.2, top-0.2), 0.55+0.1*a, 0.08)
	xseZAntennas(m, v3(ctr.X-0.55, ctr.Y+0.55, top), 3+c.Age, 0.5)
	hs2ZnHook(m, v3(ctr.X+0.1, ctr.Y+0.86, zb+hh*0.75), v3(0, 1, 0), 0.24, hs2ZnBrass)
	xseZShutter(m, xseZFY(ctr.Y+0.85), ctr.X+0.1, zb, 0.32, 0.6)
	for _, y := range []float64{ctr.Y + 0.4, ctr.Y - 0.4} {
		xseZWinX(m, ctr.X+0.85, y, zb+hh*0.72, 0.22, 0.16, c.Age >= 1)
	}
	xseZBanner(m, xseZFX(ctr.X+0.85), -ctr.Y, zb+hh-0.05, 0.18, 0.55, c.PC)
	gf := xseZFY(s - 0.35 + 0.15)
	m.SetMat(MatMetal)
	m.BevelBox(Frame{gf.P(s*0.5, 0.02, zb+0.3), gf.X, gf.Y, gf.Z}, 0.3, 0.06, 0.3, 0.015, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.4))
	xseZShutter(m, xseZFY(s-0.35+0.2), s*0.5, zb, 0.24, 0.48)
	_ = W
}

func xseZSentry(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	C := v3(s/2, s/2, 0)
	m.SetMat(MatScrap)
	m.BevelBox(W.At(C.X, C.Y, 0.04), 0.36, 0.36, 0.04, 0.01, hs2ZnRust.Scale(0.8), hs2ZnRust.Scale(0.95))
	H := 2.0 + 0.15*a
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
		m.Tube(C.Add(v3(q[0]*0.28, q[1]*0.28, 0.08)), C.Add(v3(q[0]*0.13, q[1]*0.13, H)), 0.022, 5, hs2ZnBrass.Scale(0.7))
	}
	for z := 0.3; z < H-0.1; z += 0.35 {
		t := z / H
		w := 0.28 - 0.15*t
		w2 := 0.28 - 0.15*(z+0.35)/H
		for i, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			n := [][2]float64{{1, -1}, {1, 1}, {-1, 1}, {-1, -1}}[i]
			m.Tube(C.Add(v3(q[0]*w, q[1]*w, z)), C.Add(v3(n[0]*w2, n[1]*w2, z+0.35)), 0.008, 4, hs2ZnSteel.Scale(0.8))
		}
	}
	cz := H
	m.SetMat(MatPaint)
	m.BevelBox(W.At(C.X, C.Y, cz+0.03), 0.3, 0.3, 0.03, 0.01, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.4))
	m.BevelBox(W.At(C.X, C.Y, cz+0.22), 0.24, 0.24, 0.16, 0.02, hs2ZnGreen, hs2ZnGreen.Scale(1.05))
	hs2Ring(m, v3(C.X, C.Y, cz+0.1), v3(0, 0, 1), 0.25, 0.04, 4, c.PC)
	xseZWinX(m, C.X+0.24, C.Y, cz+0.25, 0.28, 0.1, true)
	xseZWinY(m, C.Y+0.24, C.X, cz+0.25, 0.28, 0.1, true)
	xseZRoof(m, v3(C.X, C.Y, cz+0.38), 0.24, 0.24, 0, hs2ZnGreen)
	m.SetMat(MatMetal)
	d := v3(1, 0.6, -0.3).Norm()
	sp := v3(C.X+0.3, C.Y+0.2, cz+0.12)
	m.LatheAxis(sp, d, 0.12, [][2]float64{{0, 0.04}, {1, 0.06}}, 10, hs2ZnBlack.Scale(1.4), true)
	m.GlowDot(hexc(0xfff0b0), sp.Add(d.Mul(0.13)), 0.05)
	xseZAntennas(m, v3(C.X-0.1, C.Y-0.1, cz+0.45), 2, 0.45)
	xseZDish(m, v3(C.X+0.1, C.Y+0.1, cz+0.42), v3(1, 1, 0.6), 0.14)
}

func xseZMonument(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	C := v3(s/2, s/2, 0)
	z := 0.0
	for i, w := range []float64{3.7, 3.0, 2.3} {
		h := 0.22 - 0.03*float64(i)
		m.SetMat(MatScrap)
		m.ExtrudeZ(W.At(C.X, C.Y, z), secOctC(2*w, 2*w, w*0.25), 0, h, 0.03, hs2ZnRust.Scale(0.75+0.05*float64(i)), hs2ZnSteel.Scale(0.6))
		m.SetMat(MatFlat)
		m.Glow(hs2ZnGlow.Scale(0.7), v3(C.X+w*0.995, C.Y-w*0.6, z+h*0.5), v3(C.X+w*0.995, C.Y+w*0.6, z+h*0.5), v3(C.X+w*0.995, C.Y+w*0.6, z+h*0.5+0.03), v3(C.X+w*0.995, C.Y-w*0.6, z+h*0.5+0.03))
		m.Glow(hs2ZnGlow.Scale(0.7), v3(C.X-w*0.6, C.Y+w*0.995, z+h*0.5), v3(C.X+w*0.6, C.Y+w*0.995, z+h*0.5), v3(C.X+w*0.6, C.Y+w*0.995, z+h*0.5+0.03), v3(C.X-w*0.6, C.Y+w*0.995, z+h*0.5+0.03))
		z += h
	}
	H := 5.2 + 0.4*a
	m.SetMat(MatPaint)
	m.LoftF(Frame{v3(C.X, C.Y, z), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}, []float64{0, H * 0.1, H * 0.55, H * 0.6, H}, [][][2]float64{secOctC(2.0, 2.0, 0.5), secOctC(1.6, 1.6, 0.42), secOctC(1.05, 1.05, 0.28), secOctC(1.25, 1.25, 0.34), secOctC(0.75, 0.75, 0.2)}, hs2ZnGreen.Scale(0.9), true)
	m.SetMat(MatMetal)
	for _, t := range []float64{0.1, 0.3, 0.6, 0.85} {
		w := 0.8 - 0.32*t
		hs2Ring(m, v3(C.X, C.Y, z+H*t), v3(0, 0, 1), w+0.05, 0.1, 8, hs2ZnBrass.Scale(0.8))
	}
	m.SetMat(MatFlat)
	for _, d := range []V3{v3(1, 0, 0), v3(0, 1, 0)} {
		sd := v3(-d.Y, d.X, 0)
		for _, o := range []float64{-0.15, 0.15} {
			m.Glow(hs2ZnGlow.Scale(0.8), v3(C.X, C.Y, z+H*0.12).Add(d.Mul(0.78)).Add(sd.Mul(o-0.025)), v3(C.X, C.Y, z+H*0.12).Add(d.Mul(0.78)).Add(sd.Mul(o+0.025)), v3(C.X, C.Y, z+H*0.52).Add(d.Mul(0.56)).Add(sd.Mul(o*0.7+0.02)), v3(C.X, C.Y, z+H*0.52).Add(d.Mul(0.56)).Add(sd.Mul(o*0.7-0.02)))
		}
	}
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		ang := float64(i)*math.Pi/2 + math.Pi/4
		d := v3(math.Cos(ang), math.Sin(ang), 0)
		m.Tube(C.Add(d.Mul(2.1)).Add(v3(0, 0, z)), C.Add(d.Mul(0.6)).Add(v3(0, 0, z+H*0.45)), 0.08, 8, hs2ZnSteel.Scale(0.8))
		hs2Ring(m, C.Add(d.Mul(1.6)).Add(v3(0, 0, z+H*0.12)), d.Mul(-1.55).Add(v3(0, 0, H*0.45)), 0.085, 0.08, 8, hs2ZnBrass.Scale(0.8))
	}
	tz := z + H + 0.9
	m.SetMat(MatMetal)
	m.Tube(v3(C.X, C.Y, z+H), v3(C.X, C.Y, tz-0.7), 0.1, 8, hs2ZnSteel.Scale(0.8))
	nd := v3(1, 1, 0).Norm()
	hs2ZnHook(m, v3(C.X, C.Y, tz+0.2), nd, 1.1, hs2ZnBrass)
	hs2ZnHook(m, v3(C.X, C.Y, tz+0.2), nd.Mul(-1), 1.1, hs2ZnBrass)
	m.SetMat(MatFlat)
	m.GlowDot(hs2ZnGlow, v3(C.X, C.Y, tz+1.05), 0.12)
	for _, d := range []V3{v3(1, 0, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, -1, 0)} {
		p := v3(C.X, C.Y, z+H*0.58).Add(d.Mul(0.64))
		sd := v3(-d.Y, d.X, 0).Mul(0.18)
		m.SetMat(MatCloth)
		m.Face(c.PC, p.Sub(sd), p.Add(sd), p.Add(sd).Add(v3(0, 0, -0.9)), p.Add(v3(0, 0, -1.05)), p.Sub(sd).Add(v3(0, 0, -0.9)))
	}
	hs2ZnContainers(m, v3(C.X+1.6, C.Y-0.9, z), v3(0, 1, 0), xseZCont)
	hs2ZnContainers(m, v3(C.X-0.9, C.Y+1.6, z), v3(1, 0, 0), xseZCont[1:])
	hs2ZnContainers(m, v3(C.X+1.55, C.Y+1.1, z), v3(1, -1, 0).Norm(), xseZCont[2:])
	xseZCrane(m, v3(C.X-1.6, C.Y-1.6, z), v3(1, 0.3, 0), 2.4+0.2*a, 1.5)
	xseZCrane(m, v3(C.X+1.7, C.Y+1.7, 0.22), v3(-0.2, -1, 0), 2.0+0.2*a, 1.3)
	for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
		xseZLamp(m, C.Add(v3(q[0]*3.45, q[1]*3.45, 0.22)), 0.7)
	}
}

func xseZAir(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	zb := 0.05
	xseZBase(m, 0.05, 0.05, s-0.05, s-0.05, zb)
	ctr := v3(s*0.3, s*0.3, zb)
	top := xseZShed(m, ctr, 0.95, 0.75, 0.95+0.06*a, 2, 59, hs2ZnGreen)
	xseZShutter(m, xseZFY(ctr.Y+0.75), ctr.X+0.1, zb, 0.55, 0.7)
	xseZShutter(m, xseZFX(ctr.X+0.95), -ctr.Y, zb, 0.45, 0.6)
	xseZBanner(m, xseZFY(ctr.Y+0.75), ctr.X-0.75, zb+0.85, 0.14, 0.35, c.PC)
	_ = top
	xseZPad(m, v3(s*0.75, s*0.72, zb), 0.8)
	if c.Age >= 1 {
		xseZPad(m, v3(s*0.3, s*0.8, zb), 0.55)
	}
	xseZPad(m, v3(s*0.8, s*0.22, zb), 0.55)
	tp := v3(s*0.9, s*0.45, zb)
	th := 1.3 + 0.12*a
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
		m.Tube(tp.Add(v3(q[0]*0.12, q[1]*0.12, 0)), tp.Add(v3(q[0]*0.08, q[1]*0.08, th)), 0.02, 5, hs2ZnBrass.Scale(0.7))
	}
	m.BevelBox(WorldFrame().At(tp.X, tp.Y, tp.Z+th+0.12), 0.2, 0.2, 0.12, 0.02, hs2ZnGreen, hs2ZnGreen.Scale(1.05))
	xseZWinX(m, tp.X+0.2, tp.Y, tp.Z+th+0.13, 0.26, 0.09, true)
	xseZWinY(m, tp.Y+0.2, tp.X, tp.Z+th+0.13, 0.26, 0.09, true)
	xseZRoof(m, v3(tp.X, tp.Y, tp.Z+th+0.24), 0.2, 0.2, 1, hs2ZnGreen)
	xseZAntennas(m, v3(tp.X, tp.Y, tp.Z+th+0.38), 2, 0.35)
	xseZTank(m, v3(s*0.1, s*0.9, zb), 0.15, 0.5, hs2ZnSteel.Scale(0.85))
	xseZPipeRun(m, v3(s*0.1+0.15, s*0.9, 0.12), v3(s*0.55, s*0.9, 0.12), 0.03, hs2ZnBrass.Scale(0.75))
}

func xseZNursery(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	xseZGround(m, s, xseZDirt.Scale(1.1))
	xseZFence(m, v3(s*0.05, s*0.05, 0.03), v3(s*0.95, s*0.05, 0.03), 0.28)
	xseZFence(m, v3(s*0.95, s*0.05, 0.03), v3(s*0.95, s*0.95, 0.03), 0.28)
	xseZFence(m, v3(s*0.95, s*0.95, 0.03), v3(s*0.05, s*0.95, 0.03), 0.28)
	xseZFence(m, v3(s*0.05, s*0.95, 0.03), v3(s*0.05, s*0.05, 0.03), 0.28)
	xseZFence(m, v3(s*0.5, s*0.05, 0.03), v3(s*0.5, s*0.6, 0.03), 0.24)
	ctr := v3(s*0.25, s*0.3, 0.03)
	xseZShed(m, ctr, 0.3, 0.32, 0.6+0.04*a, 0, 61, hs2ZnGreen)
	xseZDoor(m, xseZFY(ctr.Y+0.32), ctr.X+0.05, 0.03)
	xseZBanner(m, xseZFX(ctr.X+0.3), -ctr.Y, 0.58, 0.12, 0.28, c.PC)
	for i, q := range []V3{v3(s*0.75, s*0.25, 0.03), v3(s*0.75, s*0.6, 0.03)} {
		if i == 1 && c.Age < 1 {
			continue
		}
		m.SetMat(MatMetal)
		m.BevelBox(W.At(q.X, q.Y, q.Z+0.03), 0.3, 0.22, 0.03, 0.01, hs2ZnBlack.Scale(1.3), hs2ZnSteel.Scale(0.6))
		m.BevelBox(W.At(q.X, q.Y, q.Z+0.5), 0.3, 0.22, 0.025, 0.01, hs2ZnBlack.Scale(1.3), hs2ZnGreen)
		for k := 0; k <= 6; k++ {
			x := q.X - 0.28 + float64(k)*0.56/6
			m.Tube(v3(x, q.Y+0.21, q.Z+0.05), v3(x, q.Y+0.21, q.Z+0.48), 0.008, 4, hs2ZnSteel)
		}
		for k := 0; k <= 4; k++ {
			y := q.Y - 0.2 + float64(k)*0.4/4
			m.Tube(v3(q.X+0.29, y, q.Z+0.05), v3(q.X+0.29, y, q.Z+0.48), 0.008, 4, hs2ZnSteel)
		}
		m.SetMat(MatFur)
		m.Ellipsoid(v3(q.X-0.12, q.Y, q.Z+0.14), v3(q.X+0.12, q.Y, q.Z+0.14), 0.08, 8, hexc(0x3a3a3c))
		m.GlowDot(hexc(0xffc040), v3(q.X+0.14, q.Y+0.03, q.Z+0.18), 0.012)
	}
	m.SetMat(MatMetal)
	m.BevelBox(W.At(s*0.3, s*0.78, 0.1), 0.3, 0.08, 0.06, 0.01, hs2ZnSteel.Scale(0.7), hs2ZnBlack.Scale(1.3))
	m.SetMat(MatLeaf)
	m.BevelBox(W.At(s*0.3, s*0.78, 0.155), 0.27, 0.06, 0.01, 0.004, hexc(0x6a5a2a), hexc(0x7a6a34))
	xseZLamp(m, v3(s*0.08, s*0.92, 0.03), 0.6)
	xseZBarrels(m, v3(s*0.08, s*0.6, 0.03), 2)
}

func xseZTurret(m *Mesh, k BKind, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	C := v3(s/2, s/2, 0)
	ith := 1.0
	if k != BDefInf {
		ith = 1.55
	}
	m.SetMat(MatScrap)
	m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(0.9*ith, 0.9*ith, 0.2*ith), 0, 0.05, 0.01, hs2ZnRust.Scale(0.8), hs2ZnRust.Scale(0.95))
	bh := (0.38 + 0.03*a) * ith
	if k == BDefVeh {
		bh *= 0.85
	}
	m.SetMat(MatPaint)
	if k == BDefVeh {
		m.ExtrudeZ(W.At(C.X, C.Y, 0.05), secOctC(0.7*ith, 0.7*ith, 0.2*ith), 0, bh, 0.02, hs2ZnGreen, hs2ZnGreen.Scale(1.05))
	} else {
		m.BevelBox(W.At(C.X, C.Y, 0.05+bh/2), 0.28*ith, 0.28*ith, bh/2, 0.02, hs2ZnGreen, hs2ZnGreen.Scale(1.05))
	}
	hs2Ring(m, v3(C.X, C.Y, 0.05+bh*0.7), v3(0, 0, 1), 0.3*ith, 0.04*ith, ternI(k == BDefVeh, 8, 4), c.PC)
	m.SetMat(MatScrap)
	m.BevelBox(W.At(C.X+0.29*ith, C.Y-0.06, 0.05+bh*0.4), 0.012, 0.12*ith, bh*0.22, 0.004, hs2ZnRust, hs2ZnRust.Scale(1.1))
	hs2ZnRivets(m, v3(C.X+0.29*ith, C.Y-0.25*ith, 0.05+bh*0.85), v3(C.X+0.29*ith, C.Y+0.25*ith, 0.05+bh*0.85), v3(1, 0, 0), 0.08, 0.01, hs2ZnBrass.Scale(0.8))
	tz := v3(C.X, C.Y, 0.05+bh)
	fwd := v3(1, 0.4, 0).Norm()
	tf := Frame{tz, fwd, v3(-fwd.Y, fwd.X, 0), v3(0, 0, 1)}
	m.SetMat(MatMetal)
	m.LatheAxis(tz, v3(0, 0, 1), 0.05*ith, [][2]float64{{0, 0.24 * ith}, {1, 0.22 * ith}}, 14, hs2ZnBlack.Scale(1.3), true)
	switch k {
	case BDefInf:
		m.SetMat(MatPaint)
		m.BevelBox(tf.At(0, 0, 0.14), 0.16, 0.15, 0.09, 0.03, hs2ZnGreen.Scale(0.95), hs2ZnGreen.Scale(1.05))
		m.SetMat(MatGrate)
		hs2ZnWindow(m, Frame{tf.P(0.16, 0, 0), tf.Y.Mul(-1), tf.X, tf.Z}, 0, 0.18, 0.12, 0.04, true)
		m.SetMat(MatMetal)
		for _, y := range []float64{-0.07, 0.07} {
			m.Tube(tf.P(0.14, y, 0.11), tf.P(0.48, y, 0.12), 0.018, 8, hs2Gun)
			hs2Ring(m, tf.P(0.26, y, 0.115), fwd, 0.025, 0.04, 8, hs2ZnBrass.Scale(0.8))
		}
		xseZAntennas(m, tf.P(-0.1, 0.08, 0.23), 1, 0.25)
	case BDefVeh:
		m.SetMat(MatPaint)
		m.LoftF(tf.At(0, 0, 0.06*ith), []float64{-0.24 * ith, -0.18 * ith, 0.15 * ith, 0.24 * ith}, [][][2]float64{secOctC(0.3*ith, 0.16*ith, 0.05*ith), secOctC(0.42*ith, 0.22*ith, 0.06*ith), secOctC(0.42*ith, 0.22*ith, 0.06*ith), secOctC(0.32*ith, 0.15*ith, 0.05*ith)}, hs2ZnGreen, true)
		m.SetMat(MatScrap)
		m.BevelBox(tf.At(0, 0.215*ith, 0.17*ith), 0.16*ith, 0.012, 0.06*ith, 0.004, hs2ZnRust, hs2ZnRust.Scale(1.1))
		m.SetMat(MatMetal)
		for _, y := range []float64{-0.07, 0.07} {
			b := tf.P(0.22*ith, y*ith, 0.17*ith)
			m.Tube(b, b.Add(fwd.Mul(0.5*ith)), 0.04*ith, 10, hs2Gun)
			m.LatheAxis(b.Add(fwd.Mul(0.44*ith)), fwd, 0.1*ith, [][2]float64{{0, 0.055 * ith}, {1, 0.055 * ith}}, 10, hs2ZnSteel.Scale(0.7), true)
			hs2Ring(m, b.Add(fwd.Mul(0.1*ith)), fwd, 0.05*ith, 0.04, 10, hs2ZnBrass.Scale(0.8))
		}
		m.SetMat(MatFlat)
		m.GlowDot(hs2ZnGlow, tf.P(-0.2*ith, 0, 0.2*ith), 0.03)
	default:
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			m.BevelBox(tf.At(0, d*0.22*ith, 0.14*ith), 0.07*ith, 0.025*ith, 0.12*ith, 0.01, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.4))
		}
		for _, d := range []float64{-1, 1} {
			lf := tf.At(0, d*0.12*ith, 0.22*ith).Pitch(0.8)
			m.SetMat(MatPaint)
			m.BevelBox(lf, 0.2*ith, 0.085*ith, 0.12*ith, 0.015, hs2ZnGreen.Scale(0.95), hs2ZnGreen.Scale(1.05))
			m.SetMat(MatFlat)
			for _, y := range []float64{-0.04, 0.04} {
				for _, z := range []float64{-0.06, 0.0, 0.06} {
					m.LatheAxis(lf.P(0.2*ith, y*ith, z*ith), lf.X, 0.005, [][2]float64{{0, 0.022 * ith}, {1, 0.022 * ith}}, 8, hexc(0x1a1a14), true)
					m.GlowDot(hexc(0xff6020), lf.P(0.205*ith, y*ith, z*ith), 0.012*ith)
				}
			}
		}
		m.SetMat(MatMetal)
		xseZDish(m, tf.P(-0.12*ith, 0, 0.1*ith), v3(-0.3, 0.5, 0.8), 0.12*ith)
	}
}

func xseZPower(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	C := v3(s/2, s/2, 0)
	xseZBase(m, 0.15, 0.15, s-0.15, s-0.15, 0.06)
	z := 0.06
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(C.X, C.Y, z), secOctC(2.2, 2.2, 0.6), 0, 0.18, 0.03, hs2ZnBlack.Scale(1.3), hs2ZnSteel.Scale(0.6))
	z += 0.18
	H := 2.1 + 0.15*a
	m.SetMat(MatMetal)
	m.LatheAxis(v3(C.X, C.Y, z), v3(0, 0, 1), H, [][2]float64{{0, 0.6}, {0.08, 0.5}, {0.9, 0.42}, {1, 0.36}}, 16, hs2ZnGreen.Scale(0.95), true)
	m.SetMat(MatFlat)
	for i := 0; i < 3; i++ {
		t := 0.25 + 0.25*float64(i)
		n0 := len(m.cur.F)
		hs2Ring(m, v3(C.X, C.Y, z+H*t), v3(0, 0, 1), 0.5-0.08*t+0.01, 0.07, 16, hs2ZnGlow)
		hs2GlowFrom(m, n0)
	}
	m.SetMat(MatPaint)
	hs2Ring(m, v3(C.X, C.Y, z+H*0.12), v3(0, 0, 1), 0.495, 0.08, 16, c.PC)
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		ang := float64(i)*math.Pi/2 + math.Pi/4
		d := v3(math.Cos(ang), math.Sin(ang), 0)
		f := Frame{v3(C.X, C.Y, z), d, v3(0, 0, 1), v3(-d.Y, d.X, 0)}
		m.Extrude(f, [][2]float64{{0.45, 0}, {1.3, 0}, {1.3, 0.18}, {0.5, 1.1}, {0.45, 1.1}}, -0.05, 0.05, 0.01, hs2ZnSteel.Scale(0.75), hs2ZnSteel.Scale(0.8))
	}
	tz := z + H
	for i := 0; i < 4; i++ {
		ang := float64(i) * math.Pi / 2
		d := v3(math.Cos(ang), math.Sin(ang), 0)
		m.TubePath(Spline([]V3{v3(C.X, C.Y, tz).Add(d.Mul(0.3)), v3(C.X, C.Y, tz+0.25).Add(d.Mul(0.38)), v3(C.X, C.Y, tz+0.5).Add(d.Mul(0.22))}, 3), 0.04, 0.02, 6, hs2ZnBrass.Scale(0.8))
	}
	m.SetMat(MatFlat)
	n0 := len(m.cur.F)
	m.Sphere(C.X, C.Y, tz+0.42, 0.2, 12, hexc(0xffb050))
	hs2GlowFrom(m, n0)
	m.GlowDot(hs2ZnGlow, v3(C.X, C.Y, tz+0.42), 0.3)
	for _, q := range []V3{v3(s*0.86, s*0.3, 0.06), v3(s*0.3, s*0.86, 0.06)} {
		m.SetMat(MatPaint)
		m.BevelBox(W.At(q.X, q.Y, q.Z+0.22), 0.18, 0.18, 0.22, 0.02, hs2ZnGreen, hs2ZnGreen.Scale(1.05))
		m.SetMat(MatMetal)
		for k := -1; k <= 1; k++ {
			m.LatheAxis(q.Add(v3(float64(k)*0.1, 0, 0.44)), v3(0, 0, 1), 0.16, [][2]float64{{0, 0.03}, {0.3, 0.045}, {0.5, 0.03}, {0.7, 0.045}, {1, 0.02}}, 8, hexc(0xc8b890), true)
		}
		m.TubePath(Spline([]V3{q.Add(v3(0, 0, 0.1)), lerp3(q, v3(C.X, C.Y, 0.08), 0.5).Add(v3(0, 0, 0.0)), v3(C.X, C.Y, z+0.3).Add(q.Sub(C).Norm().Mul(0.5))}, 3), 0.035, 0.035, 6, hs2Black)
	}
	xseZTank(m, v3(s*0.2, s*0.2, 0.06), 0.2, 0.75, hs2ZnSteel.Scale(0.85))
	xseZLamp(m, v3(s*0.88, s*0.88, 0.06), 0.6)
}
