package main

import (
	"math"
	"sort"
)

func raaGapGen(m *Mesh, c *SFBCtx) {
	a := float64(c.Age)
	m.SetMat(MatPaint)
	raaPrismN(m, 0.5, 0.5, 0, 0.12, 0.45, 0.42, 8, raaWallD, raaWall)
	raaPrismN(m, 0.5, 0.5, 0.12, 1.1+0.08*a, 0.16, 0.09, 8, raaWall, raaWall)
	raaPrismN(m, 0.5, 0.5, 0.5, 0.06, 0.17, 0.17, 8, c.PC, c.PC)
	top := 1.22 + 0.08*a
	raaPrismN(m, 0.5, 0.5, top, 0.06, 0.12, 0.42, 8, raaRoof, raaRoof)
	m.SetMat(MatFlat)
	raaPrismN(m, 0.5, 0.5, top+0.06, 0.005, 0.25, 0.25, 8, raaBlack, raaBlack)
	n0 := len(m.cur.F)
	raaRingZ(m, 0.5, 0.5, top+0.06, 0.3, 0.38, 0.012, 8, c.Glow)
	raaGlowFrom(m, n0)
	m.SetMat(MatMetal)
	m.Tube(v3(0.5, 0.5, top+0.06), v3(0.5, 0.5, top+0.42), 0.012, 4, raaGun)
	m.GlowDot(c.Glow, v3(0.5, 0.5, top+0.44), 0.04)
}

func raaPillbox(m *Mesh, c *SFBCtx) {
	m.SetMat(MatFerro)
	raaPrismN(m, 0.5, 0.5, 0, 0.3, 0.46, 0.36, 8, raaConcD, raaConc)
	raaPrismN(m, 0.5, 0.5, 0.3, 0.06, 0.36, 0.3, 8, raaConcD, raaConc)
	m.SetMat(MatFlat)
	for i := 0; i < 3; i++ {
		an := float64(i-1) * math.Pi / 4
		p := v3(0.5+math.Cos(an)*0.42, 0.5+math.Sin(an)*0.42, 0.2)
		t := v3(-math.Sin(an), math.Cos(an), 0)
		m.Face(raaBlack, p.Sub(t.Mul(0.1)), p.Add(t.Mul(0.1)), p.Add(t.Mul(0.1)).Add(v3(0, 0, 0.05)), p.Sub(t.Mul(0.1)).Add(v3(0, 0, 0.05)))
	}
	raaBarrel(m, v3(0.85, 0.5, 0.225), v3(1, 0, 0), 0.2, 0.018, raaGun, false)
	m.Face(c.PC, v3(0.47, 0.5-0.22, 0.362), v3(0.53, 0.5-0.22, 0.362), v3(0.53, 0.5+0.22, 0.362), v3(0.47, 0.5+0.22, 0.362))
}

func raaPrismTower(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	cx, cy := s/2, s/2
	raaPad(m, c, 0.2, 0.2, s-0.2, s-0.2, 0.06)
	m.SetMat(MatPaint)
	raaPrismN(m, cx, cy, 0.06, 0.3, 0.6, 0.45, 8, raaWallD, raaWall)
	raaPrismN(m, cx, cy, 0.36, 1.5+0.1*a, 0.26, 0.12, 6, raaWall, raaWall)
	raaPrismN(m, cx, cy, 0.7, 0.06, 0.24, 0.23, 6, c.PC, c.PC)
	for i := 0; i < 3; i++ {
		an := float64(i) * 2 * math.Pi / 3
		d := v3(math.Cos(an), math.Sin(an), 0)
		f := Frame{v3(cx, cy, 0.9).Add(d.Mul(0.2)), v3(0, 0, 1), d, v3(0, 0, 1).Cross(d).Mul(-1)}
		m.Extrude(Frame{f.O, d, v3(0, 0, 1).Cross(d), v3(0, 0, 1)}, [][2]float64{{-0.05, -0.55}, {0.1, -0.5}, {0.02, 0.9}, {-0.05, 0.95}}, -0.015, 0.015, 0.005, raaRoof, raaRoof)
		_ = f
	}
	top := 1.86 + 0.1*a
	for i := 0; i < 3; i++ {
		an := float64(i)*2*math.Pi/3 + math.Pi/3
		m.SetMat(MatMetal)
		m.Tube(v3(cx, cy, top-0.1), v3(cx+math.Cos(an)*0.22, cy+math.Sin(an)*0.22, top+0.2), 0.02, 4, raaGun)
	}
	glow := raaPrism
	m.SetMat(MatCrystal)
	n0 := len(m.cur.F)
	m.LatheAxis(v3(cx, cy, top), v3(0, 0, 1), 0.55, [][2]float64{{0, 0.04}, {0.4, 0.24}, {0.62, 0.22}, {1, 0.0}}, 8, glow, true)
	raaGlowFrom(m, n0)
	raaAlphaFrom(m, n0, 0.88)
}

func raaPatriot(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	cx, cy := s/2, s/2
	raaPad(m, c, 0.12, 0.12, s-0.12, s-0.12, 0.06)
	m.SetMat(MatPaint)
	raaPrismN(m, cx, cy, 0.06, 0.2, 0.55, 0.5, 8, raaWallD, raaRoof)
	raaPrismN(m, cx, cy, 0.26, 0.15, 0.3, 0.26, 8, raaWall, raaWall)
	yaw := 0.6 + 0.3*a
	tf := WorldFrame().At(cx, cy, 0.55).Yaw(yaw)
	m.BevelBox(tf, 0.2, 0.22, 0.12, 0.03, raaWall, raaWall)
	for _, d := range []float64{-1, 1} {
		pf := tf.At(0.05, d*0.3, 0.12).Pitch(0.55)
		m.SetMat(MatPaint)
		m.BevelBox(pf, 0.36, 0.12, 0.12, 0.02, raaSteel, raaSteel.Scale(1.1))
		m.SetMat(MatFlat)
		for i := 0; i < 4; i++ {
			y, z := float64(i%2)*0.11-0.055, float64(i/2)*0.11-0.055
			m.LatheAxis(pf.P(0.36, y, z), pf.X, 0.004, [][2]float64{{0, 0.04}, {1, 0.04}}, 6, raaBlack, true)
		}
		m.Face(c.PC, pf.P(-0.3, d*0.122, -0.05), pf.P(0.3, d*0.122, -0.05), pf.P(0.3, d*0.122, 0.05), pf.P(-0.3, d*0.122, 0.05))
	}
	m.SetMat(MatPaint)
	m.BevelBox(tf.At(-0.25, 0, 0.25).Pitch(-0.3), 0.02, 0.18, 0.14, 0.008, raaRoof, raaRoof)
}

func raaGrandCannon(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	cx, cy := s/2, s/2
	raaPad(m, c, 0.05, 0.05, s-0.05, s-0.05, 0.08)
	m.SetMat(MatFerro)
	raaPrismN(m, cx, cy, 0.08, 0.55, 1.85, 1.55, 8, raaConcD, raaConc)
	raaPrismN(m, cx, cy, 0.63, 0.12, 1.55, 1.45, 8, raaConcD, raaConc)
	m.SetMat(MatFlat)
	for i := 0; i < 8; i++ {
		an := float64(i)*math.Pi/4 + math.Pi/8
		p := v3(cx+math.Cos(an)*1.72, cy+math.Sin(an)*1.72, 0.4)
		t := v3(-math.Sin(an), math.Cos(an), 0)
		m.Face(raaBlack, p.Sub(t.Mul(0.18)), p.Add(t.Mul(0.18)), p.Add(t.Mul(0.18)).Add(v3(0, 0, 0.06)), p.Sub(t.Mul(0.18)).Add(v3(0, 0, 0.06)))
	}
	yaw := 0.25 * a
	tf := WorldFrame().At(cx, cy, 0.75).Yaw(yaw)
	raaHull(m, tf, []raaHS{{X: -0.85, W: 1.3, Zb: 0, Zt: 0.55, Top: 0.8}, {X: 0.3, W: 1.4, Zb: 0, Zt: 0.65, Top: 0.76}, {X: 0.75, W: 0.9, Zb: 0.02, Zt: 0.45, Top: 0.7}}, raaWall)
	for _, d := range []float64{-1, 1} {
		m.Face(c.PC, tf.P(-0.7, d*0.69, 0.2), tf.P(0.3, d*0.705, 0.2), tf.P(0.3, d*0.69, 0.35), tf.P(-0.7, d*0.675, 0.35))
	}
	m.SetMat(MatPaint)
	m.BevelBox(tf.At(0.78, 0, 0.3), 0.12, 0.3, 0.2, 0.04, raaWallD, raaWall)
	raaBarrel(m, tf.P(0.85, 0, 0.32), tf.X.Add(v3(0, 0, 0.08)), 2.6, 0.12, raaSteel, true)
	raaHatch(m, tf.P(-0.4, 0.3, 0.6), 0.12, raaWall)
	m.SetMat(MatMetal)
	m.Tube(tf.P(-0.6, -0.4, 0.55), tf.P(-0.62, -0.42, 1.2), 0.012, 4, raaBlack)
	raaFlag(m, v3(0.35, 0.35, 0.08), 1.0, c.PC)
}

func raaChronosphere(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	cx, cy := s/2, s/2
	raaPad(m, c, 0.05, 0.05, s-0.05, s-0.05, 0.06)
	m.SetMat(MatPaint)
	raaPrismN(m, cx, cy, 0.06, 0.3, 1.8, 1.6, 8, raaWallD, raaWall)
	raaPrismN(m, cx, cy, 0.36, 0.08, 1.2, 1.1, 8, raaRoof, raaRoof)
	for i := 0; i < 4; i++ {
		an := float64(i) * math.Pi / 2
		d := v3(math.Cos(an), math.Sin(an), 0)
		f := Frame{v3(cx, cy, 0), d, v3(0, 0, 1).Cross(d), v3(0, 0, 1)}
		m.Extrude(f, [][2]float64{{1.55, 0.36}, {1.95, 0.06}, {1.95, 0.06}, {1.55, 0.06}}, -0.22, 0.22, 0.01, raaWall, raaWallD)
	}
	for i := 0; i < 4; i++ {
		an := float64(i)*math.Pi/2 + math.Pi/4
		x, y := cx+math.Cos(an)*1.35, cy+math.Sin(an)*1.35
		m.SetMat(MatPaint)
		raaPrismN(m, x, y, 0.36, 1.2+0.1*a, 0.14, 0.09, 6, raaWall, raaRoof)
		raaPrismN(m, x, y, 0.9, 0.05, 0.13, 0.12, 6, c.PC, c.PC)
		m.GlowDot(raaPhase, v3(x, y, 1.6+0.1*a), 0.08)
	}
	ctr := v3(cx, cy, 1.55+0.05*a)
	R := 0.85
	m.SetMat(MatMetal)
	for i := 0; i < 3; i++ {
		an := float64(i) * 2 * math.Pi / 3
		m.Tube(v3(cx+math.Cos(an)*0.9, cy+math.Sin(an)*0.9, 0.44), ctr.Add(v3(math.Cos(an)*0.4, math.Sin(an)*0.4, -R*0.8)), 0.05, 6, raaGun)
	}
	m.SetMat(MatPaint)
	n0 := len(m.cur.F)
	m.LatheAxis(ctr.Add(v3(0, 0, -R)), v3(0, 0, 1), 2*R, [][2]float64{{0, 0.0}, {0.12, R * 0.62}, {0.3, R * 0.94}, {0.5, R}, {0.7, R * 0.94}, {0.88, R * 0.62}, {1, 0.0}}, 8, hexc(0x9aa8b8), true)
	_ = n0
	n1 := len(m.cur.F)
	raaRingZ(m, ctr.X, ctr.Y, ctr.Z-0.03, R*0.98, R*1.02, 0.06, 8, raaPhase)
	raaGlowFrom(m, n1)
	m.SetMat(MatMetal)
	m.Torus(ctr, v3(math.Sin(0.5+0.2*a), 0, math.Cos(0.5+0.2*a)), R*1.25, 0.05, 12, 4, raaYel)
	m.Torus(ctr, v3(0, math.Sin(-0.7), math.Cos(-0.7)), R*1.35, 0.045, 12, 4, raaSteel)
	raaEagle(m, Frame{v3(cx+1.62, cy, 0.24), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.14, raaBlue, raaWhite)
}

func raaWeatherCtrl(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	cx, cy := s/2, s/2
	raaPad(m, c, 0.05, 0.05, s-0.05, s-0.05, 0.06)
	m.SetMat(MatPaint)
	raaPrismN(m, cx, cy, 0.06, 0.5, 1.7, 1.5, 8, raaWallD, raaWall)
	raaPrismN(m, cx, cy, 0.56, 0.9, 0.85, 0.7, 8, raaWall, raaRoof)
	raaPrismN(m, cx, cy, 1.0, 0.07, 0.83, 0.8, 8, c.PC, c.PC)
	raaWinRow(m, Frame{v3(cx+1.55, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, cy-0.7, 0.3, 0.2, 0.14, 4, 0.38, true)
	top := v3(cx, cy, 2.6+0.12*a)
	for i := 0; i < 4; i++ {
		an := float64(i)*math.Pi/2 + math.Pi/4
		b := v3(cx+math.Cos(an)*1.3, cy+math.Sin(an)*1.3, 0.56)
		mid := v3(cx+math.Cos(an)*1.25, cy+math.Sin(an)*1.25, 1.8)
		tp := v3(cx+math.Cos(an)*0.45, cy+math.Sin(an)*0.45, top.Z-0.1)
		path := Spline([]V3{b, mid, tp}, 4)
		m.SweepF(path, v3(0, 0, 1), func(i int, t float64) [][2]float64 {
			return secOctC(0.16-0.08*t, 0.16-0.08*t, 0.04)
		}, raaWallD, true)
	}
	m.SetMat(MatMetal)
	m.Torus(top, v3(0, 0, 1), 0.5, 0.06, 12, 4, raaSteel)
	n0 := len(m.cur.F)
	m.LatheAxis(v3(cx, cy, 1.46), v3(0, 0, 1), top.Z-1.46, [][2]float64{{0, 0.18}, {1, 0.08}}, 6, c.Glow, true)
	raaGlowFrom(m, n0)
	raaAlphaFrom(m, n0, 0.6)
	m.SetMat(MatFlat)
	n1 := len(m.cur.F)
	for i := 0; i < 5; i++ {
		an := float64(i) * 1.3
		p := top.Add(v3(math.Cos(an)*0.35, math.Sin(an)*0.35, 0.3+float64(i%2)*0.1))
		raaPrismN(m, p.X, p.Y, p.Z, 0.12, 0.35+0.05*a, 0.25, 6, hexc(0x4a5060), hexc(0x5a6070))
	}
	raaAlphaFrom(m, n1, 0.75)
	if c.Age >= 2 {
		n2 := len(m.cur.F)
		p := top.Add(v3(0.2, -0.1, 0.25))
		m.Face(hexc(0xe0f0ff), p, p.Add(v3(0.1, 0, -0.25)), p.Add(v3(0.03, 0, -0.25)), p.Add(v3(0.12, 0, -0.55)), p.Add(v3(-0.02, 0, -0.22)), p.Add(v3(0.04, 0, -0.22)))
		raaGlowFrom(m, n2)
	}
}

func raaRobotCtrl(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	raaPad(m, c, 0.05, 0.05, s-0.05, s-0.05, 0.06)
	raaBlock(m, 1.6, 2.0, 0.06, 0.75, 1.25, 1.6, raaWall, raaRoof)
	raaRoofEdge(m, 0.35, 0.4, 2.85, 3.6, 0.75, raaWallD)
	n0 := len(m.cur.F)
	m.SetMat(MatGlass)
	m.Face(c.Glow, v3(2.855, 0.7, 0.3), v3(2.855, 3.3, 0.3), v3(2.855, 3.3, 0.55), v3(2.855, 0.7, 0.55))
	raaGlowFrom(m, n0)
	m.Face(c.PC, v3(2.856, 0.5, 0.6), v3(2.856, 3.5, 0.6), v3(2.856, 3.5, 0.66), v3(2.856, 0.5, 0.66))
	for i, q := range [][2]float64{{0.8, 0.9}, {0.8, 3.1}} {
		hh := 1.2 + 0.15*a + float64(i)*0.2
		hccLattice(m, v3(q[0], q[1], 0.75), v3(q[0], q[1], 0.75+hh), 0.14, raaGun)
		m.GlowDot(hexc(0xff3020), v3(q[0], q[1], 0.8+hh), 0.05)
	}
	for i, q := range [][2]float64{{1.6, 1.4}, {1.9, 2.3}, {1.4, 3.0}} {
		m.SetMat(MatMetal)
		m.Tube(v3(q[0], q[1], 0.75), v3(q[0], q[1], 0.95), 0.04, 6, raaGun)
		raaDish(m, v3(q[0], q[1], 0.98), v3(math.Cos(float64(i)*2+a), math.Sin(float64(i)*2+a), 1.2), 0.28, raaWall)
	}
	b := v3(3.4, 0.7, 0.06)
	m.SetMat(MatPaint)
	raaPrismN(m, b.X, b.Y, b.Z, 0.15, 0.2, 0.18, 6, raaYel, raaYel)
	e := b.Add(v3(-0.1, 0.2, 0.9))
	t := e.Add(v3(0.3, 0.5, -0.3))
	m.HDLimb(b.Add(v3(0, 0, 0.15)), e, v3(1, 0, 0), 0.12, 0.12, 0.1, 0.1, 0.09, 0.09, 0.03, raaYel)
	m.HDLimb(e, t, v3(0, 0, 1), 0.09, 0.09, 0.08, 0.08, 0.07, 0.07, 0.02, raaYel)
	m.SetMat(MatMetal)
	m.BevelBox(raaFr(t.X, t.Y, t.Z-0.05), 0.05, 0.08, 0.05, 0.01, raaGun, raaGun)
}

func raaBootCamp(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	raaPad(m, c, 0.05, 0.05, s-0.05, s-0.05, 0.06)
	m.SetMat(MatPaint)
	prof := [][2]float64{{0.3, 0.06}, {2.2, 0.06}, {2.45, 0.7}, {2.1, 0.95 + 0.05*a}, {1.2, 1.05 + 0.05*a}, {0.45, 0.85}, {0.3, 0.6}}
	m.Extrude(Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, prof, 0.35, 2.35, 0.03, raaCw3W, raaCw3W)
	m.SetMat(MatGlass)
	m.Face(raaGlass, v3(2.245, 0.5, 0.12), v3(2.245, 2.2, 0.12), v3(2.465, 2.2, 0.68), v3(2.465, 0.5, 0.68))
	m.Face(c.PC, v3(2.1, 0.34, 0.96), v3(1.2, 0.34, 1.06), v3(1.2, 0.34, 0.98), v3(2.1, 0.34, 0.88))
	m.Face(c.PC, v3(2.1, 2.36, 0.96), v3(1.2, 2.36, 1.06), v3(1.2, 2.36, 0.98), v3(2.1, 2.36, 0.88))
	m.SetMat(MatPlank)
	for i := 0; i < 3; i++ {
		m.BevelBox(raaFr(0.6+float64(i)*0.6, 2.7, 0.2), 0.12, 0.03, 0.14, 0.01, hexc(0x8a6a4a), hexc(0x9a7a5a))
	}
	raaFlag(m, v3(0.3, 0.3, 0.06), 1.0, c.PC)
	raaEagle(m, Frame{v3(1.3, 0.34, 0.6), v3(1, 0, 0), v3(0, -1, 0), v3(0, 0, 1)}, 0.15, raaBlue, raaWhite)
}

func raaArmorFac(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	raaPad(m, c, 0.05, 0.05, s-0.05, s-0.05, 0.06)
	m.SetMat(MatPaint)
	prof := [][2]float64{{0.3, 0.06}, {3.4, 0.06}, {3.4, 0.85}, {3.0, 1.25 + 0.06*a}, {0.8, 1.25 + 0.06*a}, {0.3, 0.85}}
	m.Extrude(Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, prof, 0.35, 3.65, 0.04, raaCw3W, raaCw3W)
	raaDoor(m, Frame{v3(3.4, 1.0, 0.06), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0, 2.0, 0.65)
	n0 := len(m.cur.F)
	for _, y := range []float64{0.34, 3.66} {
		m.Face(c.Glow, v3(0.5, y, 0.7), v3(3.2, y, 0.7), v3(3.2, y, 0.76), v3(0.5, y, 0.76))
	}
	raaGlowFrom(m, n0)
	for _, y := range []float64{0.34, 3.66} {
		m.Face(c.PC, v3(0.5, y, 0.5), v3(3.2, y, 0.5), v3(3.2, y, 0.6), v3(0.5, y, 0.6))
	}
	for i := 0; i < 5; i++ {
		x := 1.0 + float64(i)*0.45
		m.SetMat(MatPaint)
		m.BevelBox(raaFr(x, 2.0, 1.32+0.06*a).Roll(0.0).Pitch(-0.4), 0.04, 1.4, 0.08, 0.015, raaSteel, raaSteel)
	}
}

func raaLiberty(m *Mesh, c *SFBCtx) {
	s := c.S
	a := float64(c.Age)
	cx, cy := s/2, s/2
	green := hexc(0x6aa890)
	gdk := hexc(0x4a8070)
	stone := hexc(0xc8c0b0)
	var star [][2]float64
	for i := 0; i < 22; i++ {
		an := float64(i) * math.Pi / 11
		r := 3.7
		if i%2 == 1 {
			r = 2.9
		}
		star = append(star, [2]float64{cx + math.Cos(an)*r, cy + math.Sin(an)*r})
	}
	m.SetMat(MatCut)
	m.ExtrudeZ(WorldFrame(), star, 0, 0.35, 0.04, hexc(0x9a9284), hexc(0x7a8a5a))
	m.SetMat(MatCut)
	m.BevelBox(raaFr(cx, cy, 0.6), 1.3, 1.3, 0.25, 0.04, stone, stone)
	m.BevelBox(raaFr(cx, cy, 1.4), 1.0, 1.0, 0.55, 0.04, stone, stone)
	m.BevelBox(raaFr(cx, cy, 2.05), 1.1, 1.1, 0.1, 0.03, stone.Scale(0.95), stone)
	m.BevelBox(raaFr(cx, cy, 2.4), 0.85, 0.85, 0.25, 0.03, stone, stone)
	for _, d := range []float64{-1, 1} {
		m.SetMat(MatFlat)
		m.Face(hexc(0x5a5448), v3(cx+d*1.004, cy-0.3, 1.0), v3(cx+d*1.004, cy+0.3, 1.0), v3(cx+d*1.004, cy+0.3, 1.6), v3(cx+d*1.004, cy-0.3, 1.6))
	}
	m.Face(c.PC, v3(cx+1.104, cy-0.6, 2.0), v3(cx+1.104, cy+0.6, 2.0), v3(cx+1.104, cy+0.6, 2.1), v3(cx+1.104, cy-0.6, 2.1))
	base := v3(cx, cy, 2.65)
	H := 3.0 + 0.1*a
	m.SetMat(MatPaint)
	up := Frame{base, v3(0, 0, 1), v3(1, 0, 0), v3(0, 1, 0)}
	sec := func(w, d float64) [][2]float64 {
		return secOctC(w, d, w*0.3)
	}
	m.LoftF(up, []float64{0, 0.15 * H, 0.45 * H, 0.62 * H, 0.72 * H}, [][][2]float64{sec(0.95, 0.95), sec(0.8, 0.85), sec(0.62, 0.7), sec(0.55, 0.6), sec(0.42, 0.45)}, green, true)
	for i := 0; i < 6; i++ {
		an := float64(i)*math.Pi/3 + 0.3
		p0 := base.Add(v3(math.Cos(an)*0.45, math.Sin(an)*0.45, 0.05))
		p1 := base.Add(v3(math.Cos(an)*0.3, math.Sin(an)*0.3, 0.6*H))
		m.Groove(p0, p1, v3(math.Cos(an), math.Sin(an), 0), 0.03, gdk)
	}
	sh := base.Add(v3(0, 0, 0.74*H))
	m.BevelBox(raaFr(sh.X, sh.Y, sh.Z), 0.18, 0.32, 0.1, 0.06, green, green)
	head := sh.Add(v3(0.02, 0, 0.26))
	m.LatheAxis(sh.Add(v3(0.02, 0, 0.08)), v3(0, 0, 1), 0.3, [][2]float64{{0, 0.08}, {0.3, 0.13}, {0.7, 0.13}, {1, 0.05}}, 8, green, true)
	for i := 0; i < 7; i++ {
		an := -math.Pi/2 + float64(i)*math.Pi/6
		p := head.Add(v3(math.Cos(an)*0.12, math.Sin(an)*0.12, 0.08))
		xpcSpike(m, p, p.Add(v3(math.Cos(an)*0.28, math.Sin(an)*0.28, 0.12)), 0.035, green)
	}
	shR := sh.Add(v3(0, -0.28, 0.04))
	el := shR.Add(v3(0.04, -0.08, 0.45))
	hand := el.Add(v3(0.02, -0.02, 0.45))
	m.HDLimb(shR, el, v3(1, 0, 0), 0.16, 0.16, 0.13, 0.13, 0.11, 0.11, 0.04, green)
	m.HDLimb(el, hand, v3(1, 0, 0), 0.11, 0.11, 0.1, 0.1, 0.09, 0.09, 0.03, green)
	m.LatheAxis(hand, v3(0, 0, 1), 0.3, [][2]float64{{0, 0.05}, {0.6, 0.07}, {0.8, 0.14}, {1, 0.15}}, 8, gdk, true)
	n0 := len(m.cur.F)
	m.LatheAxis(hand.Add(v3(0, 0, 0.3)), v3(0, 0, 1), 0.32, [][2]float64{{0, 0.13}, {0.5, 0.1}, {1, 0.0}}, 6, hexc(0xffc040), true)
	raaGlowFrom(m, n0)
	shL := sh.Add(v3(0, 0.28, 0))
	elL := shL.Add(v3(0.12, 0.05, -0.4))
	m.HDLimb(shL, elL, v3(1, 0, 0), 0.15, 0.15, 0.12, 0.12, 0.1, 0.1, 0.03, green)
	m.BevelBox(Frame{elL.Add(v3(0.14, 0.02, 0.12)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}.Pitch(-0.3), 0.06, 0.16, 0.26, 0.02, green, green)
}

var (
	raaGrey   = hexc(0x86909a)
	raaSteel  = hexc(0x6c7884)
	raaBlue   = hexc(0x2f5fae)
	raaNavy   = hexc(0x1e2e4a)
	raaWhite  = hexc(0xdfe4ea)
	raaGun    = hexc(0x34383e)
	raaBlack  = hexc(0x15171a)
	raaTrack  = hexc(0x2a2b2d)
	raaRubber = hexc(0x1c1d1f)
	raaConc   = hexc(0xb4b2aa)
	raaConcD  = hexc(0x8a8880)
	raaGlass  = hexc(0x4a7ea8)
	raaPrism  = hexc(0x9ae4ff)
	raaPhase  = hexc(0x70c8ff)
	raaCryo   = hexc(0xb0f0ff)
	raaLamp   = hexc(0xfff0b8)
	raaOlive  = hexc(0x5a6650)
	raaKhaki  = hexc(0x8a8466)
	raaSkin   = hexc(0xd2a080)
)

func raaFr(x, y, z float64) Frame {
	return WorldFrame().At(x, y, z)
}

func raaGlowFrom(m *Mesh, from int) {
	for i := from; i < len(m.cur.F); i++ {
		m.cur.F[i].Glow = true
	}
}

func raaAlphaFrom(m *Mesh, from int, a float64) {
	for i := from; i < len(m.cur.F); i++ {
		m.cur.F[i].Alpha = a
	}
}

func raaPrismN(m *Mesh, cx, cy, z0, h, r0, r1 float64, n int, side, top RGB) {
	ph := math.Pi / float64(n)
	for i := 0; i < n; i++ {
		a0 := float64(i)*2*math.Pi/float64(n) + ph
		a1 := float64(i+1)*2*math.Pi/float64(n) + ph
		p0, p1 := v3(cx+math.Cos(a0)*r0, cy+math.Sin(a0)*r0, z0), v3(cx+math.Cos(a1)*r0, cy+math.Sin(a1)*r0, z0)
		q0, q1 := v3(cx+math.Cos(a0)*r1, cy+math.Sin(a0)*r1, z0+h), v3(cx+math.Cos(a1)*r1, cy+math.Sin(a1)*r1, z0+h)
		m.Face(side, p0, p1, q1, q0)
	}
	pts := make([]V3, n)
	for i := 0; i < n; i++ {
		a := float64(i)*2*math.Pi/float64(n) + ph
		pts[n-1-i] = v3(cx+math.Cos(a)*r1, cy+math.Sin(a)*r1, z0+h)
	}
	m.Face(top, pts...)
}

func raaRingZ(m *Mesh, cx, cy, z, ri, ro, t float64, n int, col RGB) {
	for i := 0; i < n; i++ {
		a0 := float64(i) * 2 * math.Pi / float64(n)
		a1 := float64(i+1) * 2 * math.Pi / float64(n)
		c0, s0 := math.Cos(a0), math.Sin(a0)
		c1, s1 := math.Cos(a1), math.Sin(a1)
		o0, o1 := v3(cx+c0*ro, cy+s0*ro, z+t), v3(cx+c1*ro, cy+s1*ro, z+t)
		i0, i1 := v3(cx+c0*ri, cy+s0*ri, z+t), v3(cx+c1*ri, cy+s1*ri, z+t)
		m.Face(col, i0, i1, o1, o0)
		m.Face(col.Scale(0.85), v3(cx+c0*ro, cy+s0*ro, z), v3(cx+c1*ro, cy+s1*ro, z), o1, o0)
		m.Face(col.Scale(0.75), v3(cx+c1*ri, cy+s1*ri, z), v3(cx+c0*ri, cy+s0*ri, z), i0, i1)
	}
}

func raaEagle(m *Mesh, f Frame, s float64, bg, fg RGB) {
	P := func(x, z float64) V3 {
		return f.P(x*s, 0, z*s)
	}
	oct := [][2]float64{}
	for i := 0; i < 8; i++ {
		a := float64(i)*math.Pi/4 + math.Pi/8
		oct = append(oct, [2]float64{math.Cos(a), math.Sin(a)})
	}
	pts := make([]V3, 8)
	for i, q := range oct {
		pts[i] = P(q[0], q[1])
	}
	m.Face(bg, pts...)
	o := f.Y.Mul(0.003 * s)
	Q := func(x, z float64) V3 {
		return P(x, z).Add(o)
	}
	for _, d := range []float64{-1, 1} {
		m.Face(fg, Q(0.05*d, 0.15), Q(0.78*d, 0.5), Q(0.62*d, 0.22), Q(0.7*d, 0.2), Q(0.5*d, -0.02), Q(0.56*d, -0.06), Q(0.12*d, -0.12))
	}
	m.Face(fg, Q(-0.14, 0.2), Q(0.14, 0.2), Q(0.12, -0.45), Q(0, -0.6), Q(-0.12, -0.45))
	m.Face(fg, Q(-0.09, 0.2), Q(0.09, 0.2), Q(0.1, 0.42), Q(0, 0.5), Q(-0.12, 0.38))
}

func raaTernC(c bool, a, b RGB) RGB {
	if c {
		return a
	}
	return b
}

func raaBarrel(m *Mesh, a, d V3, l, r float64, col RGB, brake bool) V3 {
	d = d.Norm()
	m.SetMat(MatMetal)
	m.LatheAxis(a, d, l, [][2]float64{{0, r * 1.35}, {0.12, r * 1.15}, {0.2, r}, {1, r * 0.92}}, 8, col, true)
	if brake {
		m.LatheAxis(a.Add(d.Mul(l*0.94)), d, l*0.12, [][2]float64{{0, r * 1.5}, {1, r * 1.45}}, 6, col.Scale(0.85), true)
		return a.Add(d.Mul(l * 1.06))
	}
	return a.Add(d.Mul(l))
}

func raaPad(m *Mesh, c *SFBCtx, x0, y0, x1, y1, h float64) {
	m.SetMat(MatFerro)
	m.BevelBox(raaFr((x0+x1)/2, (y0+y1)/2, h/2), (x1-x0)/2, (y1-y0)/2, h/2, math.Min(0.04, h*0.4), raaConcD, raaConc)
}

func raaWinRow(m *Mesh, f Frame, x0, z, w, h float64, n int, sp float64, glow bool) {
	for i := 0; i < n; i++ {
		x := x0 + float64(i)*sp
		m.SetMat(MatGlass)
		n0 := len(m.cur.F)
		m.Face(raaGlass, f.P(x, 0.004, z-h/2), f.P(x+w, 0.004, z-h/2), f.P(x+w, 0.004, z+h/2), f.P(x, 0.004, z+h/2))
		if glow {
			raaGlowFrom(m, n0)
		}
		m.SetMat(MatPaint)
		m.Face(raaNavy, f.P(x-0.01, 0.003, z-h/2-0.012), f.P(x+w+0.01, 0.003, z-h/2-0.012), f.P(x+w+0.01, 0.003, z-h/2), f.P(x-0.01, 0.003, z-h/2))
	}
}

func raaDoor(m *Mesh, f Frame, x0, x1, h float64) {
	m.SetMat(MatGrate)
	m.Face(hexc(0x4a4e54), f.P(x0, 0.006, 0.02), f.P(x1, 0.006, 0.02), f.P(x1, 0.006, h), f.P(x0, 0.006, h))
	m.SetMat(MatFlat)
	for z := 0.08; z < h-0.02; z += 0.09 {
		m.Face(hexc(0x2e3238), f.P(x0, 0.008, z), f.P(x1, 0.008, z), f.P(x1, 0.008, z+0.012), f.P(x0, 0.008, z+0.012))
	}
	hccHazard(m, f.P(x0-0.04, 0.01, h), f.X, f.Z, f.Y, x1-x0+0.08, 0.06, 8, hexc(0xe8c030), raaBlack)
}

func raaFlag(m *Mesh, p V3, h float64, pc RGB) {
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), 0.012, 6, hexc(0xc8ccd0))
	m.SetMat(MatCloth)
	top := p.Add(v3(0, 0, h-0.02))
	m.Face(pc, top, top.Add(v3(0.02, 0.22, 0.01)), top.Add(v3(0.0, 0.24, -0.13)), top.Add(v3(0, 0, -0.14)))
	m.Face(pc.Scale(0.85), top, top.Add(v3(0, 0, -0.14)), top.Add(v3(0.0, 0.24, -0.13)), top.Add(v3(0.02, 0.22, 0.01)))
}

func raaDish(m *Mesh, p, ax V3, R float64, col RGB) {
	ax = ax.Norm()
	m.SetMat(MatPaint)
	m.LatheAxis(p, ax, R*0.32, [][2]float64{{0, R * 0.12}, {0.5, R * 0.62}, {1, R}}, 8, col, false)
	m.LatheAxis(p.Add(ax.Mul(R*0.33)), ax.Mul(-1), R*0.3, [][2]float64{{0, R * 0.98}, {0.6, R * 0.55}, {1, R * 0.1}}, 8, col.Scale(0.8), false)
	m.SetMat(MatMetal)
	m.Tube(p.Add(ax.Mul(R*0.1)), p.Add(ax.Mul(R*0.75)), R*0.03, 4, raaGun)
	m.BevelBox(Frame{p.Add(ax.Mul(R * 0.78)), ax, ax.Cross(v3(0, 0, 1)).Norm(), v3(0, 0, 1)}, R*0.05, R*0.05, R*0.05, R*0.02, raaGun, raaGun)
}

func raaRoofEdge(m *Mesh, x0, y0, x1, y1, z float64, col RGB) {
	m.SetMat(MatPaint)
	k := 0.03
	m.BevelBox(raaFr((x0+x1)/2, y0+k/2, z+0.02), (x1-x0)/2, k/2, 0.02, 0.008, col, col)
	m.BevelBox(raaFr((x0+x1)/2, y1-k/2, z+0.02), (x1-x0)/2, k/2, 0.02, 0.008, col, col)
	m.BevelBox(raaFr(x0+k/2, (y0+y1)/2, z+0.02), k/2, (y1-y0)/2, 0.02, 0.008, col, col)
	m.BevelBox(raaFr(x1-k/2, (y0+y1)/2, z+0.02), k/2, (y1-y0)/2, 0.02, 0.008, col, col)
}

func raaVents(m *Mesh, x, y, z float64, n int, sp float64) {
	for i := 0; i < n; i++ {
		f := raaFr(x+float64(i)*sp, y, z+0.035)
		m.SetMat(MatPaint)
		m.BevelBox(f, 0.06, 0.06, 0.035, 0.01, raaSteel, raaSteel.Scale(1.1))
		m.SetMat(MatGrate)
		m.Face(raaBlack, f.P(-0.045, -0.045, 0.036), f.P(0.045, -0.045, 0.036), f.P(0.045, 0.045, 0.036), f.P(-0.045, 0.045, 0.036))
	}
}

func raaBlock(m *Mesh, x, y, z0, z1, hx, hy float64, side, top RGB) Frame {
	f := raaFr(x, y, (z0+z1)/2)
	m.SetMat(MatPaint)
	m.BevelBox(f, hx, hy, (z1-z0)/2, math.Min(0.03, math.Min(hx, hy)*0.2), side, top)
	return f
}

type raaHS struct{ X, W, Zb, Zt, Top, Mid float64 }

func raaHullSec(s raaHS) [][2]float64 {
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

func raaHull(m *Mesh, f Frame, ss []raaHS, col RGB) {
	xs := make([]float64, len(ss))
	secs := make([][][2]float64, len(ss))
	for i, s := range ss {
		xs[i], secs[i] = s.X, raaHullSec(s)
	}
	m.SetMat(MatPaint)
	m.LoftF(f, xs, secs, col, true)
}

func raaHatch(m *Mesh, p V3, r float64, col RGB) {
	m.SetMat(MatPaint)
	raaPrismN(m, p.X, p.Y, p.Z, r*0.35, r, r*0.9, 8, col.Scale(0.9), col)
	m.SetMat(MatMetal)
	m.BevelBox(raaFr(p.X, p.Y, p.Z+r*0.4), r*0.5, r*0.08, r*0.08, 0.002, raaGun, raaGun)
}

var raaCw3W = hexc(0xb2bcc8)

func raaWallMesh(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	h := 0.75
	if fort {
		h = 1.0
	}
	m.SetMat(MatFerro)
	raaPrismN(m, 0.5, 0.5, 0, h+0.08, 0.2, 0.17, 8, raaConcD, raaConc)
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		ax, ay := float64(dirs8[d][0])*0.5, float64(dirs8[d][1])*0.5
		l := math.Hypot(ax, ay)
		dir := v3(ax/l, ay/l, 0)
		mid := v3(0.5+ax/2, 0.5+ay/2, 0)
		fr := Frame{mid, dir, v3(-dir.Y, dir.X, 0), v3(0, 0, 1)}
		m.SetMat(MatFerro)
		m.Extrude(Frame{fr.O, fr.Y, fr.X.Mul(-1), fr.Z}, [][2]float64{{-0.14, 0}, {0.14, 0}, {0.1, h}, {-0.1, h}}, -l/2, l/2, 0.02, raaConcD, raaConc)
		m.SetMat(MatPaint)
		m.BevelBox(fr.At(0, 0, h+0.02), l/2, 0.12, 0.025, 0.01, raaWallD, raaWall)
		for _, s := range []float64{-1, 1} {
			p := fr.P(-l/2, s*0.125, h*0.62)
			q := fr.P(l/2, s*0.125, h*0.62)
			m.Face(pc, p, q, q.Add(v3(0, 0, 0.06)), p.Add(v3(0, 0, 0.06)))
		}
	}
	return m
}

func raaGateMesh(f *SFFaction, pc RGB, axis int, open bool, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	L := float64(gateLen(BGate))
	h := 1.05
	if fort {
		h = 1.3
	}
	P := func(u, v, z float64) V3 {
		if axis == 1 {
			return v3(v, u, z)
		}
		return v3(u, v, z)
	}
	fr := Frame{P(0, 0, 0), P(1, 0, 0), P(0, 1, 0), v3(0, 0, 1)}
	for _, u := range []float64{0.35, L - 0.35} {
		m.SetMat(MatFerro)
		m.BevelBox(fr.At(u, 0.5, h/2), 0.3, 0.32, h/2, 0.04, raaConcD, raaConc)
		m.SetMat(MatPaint)
		m.BevelBox(fr.At(u, 0.5, h+0.04), 0.32, 0.34, 0.04, 0.015, raaWallD, raaWall)
		m.GlowDot(hexc(0xffb030), fr.P(u, 0.5, h+0.12), 0.05)
	}
	dz := 0.0
	if open {
		dz = h - 0.25
	}
	m.SetMat(MatPaint)
	m.BevelBox(fr.At(L/2, 0.5, dz+(h-0.2)/2), L/2-0.65, 0.06, (h-0.2)/2, 0.02, raaSteel, raaSteel)
	hccHazard(m, fr.P(0.65, 0.435, dz+h-0.3), fr.X, v3(0, 0, 1), fr.Y.Mul(-1), L-1.3, 0.08, 8, raaYel, raaBlack)
	m.Face(pc, fr.P(0.65, 0.437, dz+0.2), fr.P(L-0.65, 0.437, dz+0.2), fr.P(L-0.65, 0.437, dz+0.28), fr.P(0.65, 0.437, dz+0.28))
	return m
}

var (
	raeWhite  = hexc(0xe6e8ec)
	raeRed    = hexc(0xc41e2a)
	raeSilver = hexc(0xa9afba)
	raeSteel  = hexc(0x6c727e)
	raeDark   = hexc(0x262931)
	raeGlowC  = hexc(0x5ad6ff)
	raePsi    = hexc(0xd070ff)
)

var (
	raeRoofC  = hexc(0x3c4656)
	raeWallC  = hexc(0xe4e6ea)
	raePadC   = hexc(0x9a9ea6)
	raePillar = hexc(0xb02028)
	raeWinC   = hexc(0x1e3448)
)

var raeBldFns = map[BKind]func(m *Mesh, c *SFBCtx){}

func raePad(m *Mesh, c *SFBCtx, x0, y0, x1, y1, h float64) {
	k := math.Min(x1-x0, y1-y0) * 0.12
	m.SetMat(MatFerro)
	raePlan(m, WorldFrame(), [][2]float64{{x0 + k, y0}, {x1 - k, y0}, {x1, y0 + k}, {x1, y1 - k}, {x1 - k, y1}, {x0 + k, y1}, {x0, y1 - k}, {x0, y0 + k}}, 0, h, raePadC, raePadC.Scale(1.06))
	m.SetMat(MatPaint)
	raePlan(m, WorldFrame(), [][2]float64{{x0 + k, y0 - 0.01}, {x1 - k, y0 - 0.01}, {x1 + 0.01, y0 + k}, {x1 + 0.01, y1 - k}, {x1 - k, y1 + 0.01}, {x0 + k, y1 + 0.01}, {x0 - 0.01, y1 - k}, {x0 - 0.01, y0 + k}}, h*0.3, h*0.6, raeRed, raeRed)
}

func raeRoof(m *Mesh, cx, cy, z, hw, hd, h, lift float64, col RGB) {
	ov := 1.18
	ex, ey := hw*ov, hd*ov
	eave := []V3{v3(cx-ex, cy-ey, z+lift), v3(cx, cy-ey, z), v3(cx+ex, cy-ey, z+lift), v3(cx+ex, cy, z), v3(cx+ex, cy+ey, z+lift), v3(cx, cy+ey, z), v3(cx-ex, cy+ey, z+lift), v3(cx-ex, cy, z)}
	mw, md := hw*0.78, hd*0.78
	mz := z + h*0.42
	mid := []V3{v3(cx-mw, cy-md, mz+lift*0.3), v3(cx, cy-md, mz), v3(cx+mw, cy-md, mz+lift*0.3), v3(cx+mw, cy, mz), v3(cx+mw, cy+md, mz+lift*0.3), v3(cx, cy+md, mz), v3(cx-mw, cy+md, mz+lift*0.3), v3(cx-mw, cy, mz)}
	rl := math.Max(0, hw-hd) * 0.8
	rz := z + h
	r0, r1 := v3(cx-rl, cy, rz), v3(cx+rl, cy, rz)
	top := []V3{r0, v3(cx, cy, rz), r1, r1, r1, v3(cx, cy, rz), r0, r0}
	m.SetMat(MatTile)
	for i := 0; i < 8; i++ {
		j := (i + 1) % 8
		m.Face(col, eave[i], eave[j], mid[j], mid[i])
		m.Face(col.Scale(1.06), mid[i], mid[j], top[j], top[i])
	}
	m.SetMat(MatPaint)
	under := make([]V3, 8)
	for i, p := range eave {
		under[i] = p.Add(v3(0, 0, -0.05))
	}
	for i := 0; i < 8; i++ {
		j := (i + 1) % 8
		m.Face(col.Scale(0.7), eave[j], eave[i], under[i], under[j])
	}
	rev := make([]V3, 8)
	for i := range under {
		rev[i] = under[7-i]
	}
	m.Face(hexc(0x2a2c30), rev...)
	m.SetMat(MatPaint)
	for i := 0; i < 8; i += 2 {
		j := (i + 2) % 8
		for k := 1; k < 6; k++ {
			u := float64(k) / 6
			a := raeLerp(eave[i], eave[j], u)
			b := raeLerp(mid[i], mid[j], u)
			n := faceNormal([]V3{eave[i], eave[j], mid[j]})
			m.Groove(a.Add(n.Mul(0.004)), b.Add(n.Mul(0.004)), n, 0.012, col.Scale(0.72))
		}
	}
	for i := 0; i < 8; i++ {
		j := (i + 1) % 8
		e := eave[j].Sub(eave[i])
		L := e.Len()
		nr := e.Cross(v3(0, 0, 1)).Norm().Mul(-1)
		cnt := int(L / 0.09)
		for k := 1; k < cnt; k++ {
			p := raeLerp(eave[i], eave[j], float64(k)/float64(cnt)).Add(nr.Mul(0.002)).Add(v3(0, 0, -0.012))
			t := e.Norm().Mul(0.014)
			m.Face(hexc(0x22242a), p.Sub(t), p.Add(t), p.Add(t).Add(v3(0, 0, -0.026)), p.Sub(t).Add(v3(0, 0, -0.026)))
		}
	}
	for _, i := range []int{0, 2, 4, 6} {
		o := v3(cx, cy, z)
		d := eave[i].Sub(o)
		d.Z = 0
		raeFin(m, eave[i].Add(v3(0, 0, 0.01)), eave[i].Add(d.Norm().Mul(h*0.18)).Add(v3(0, 0, h*0.22)), v3(-d.Y, d.X, 0), h*0.12, h*0.05, col.Scale(0.85))
	}
	if rl > 0.02 {
		raeBox(m, Frame{v3(cx, cy, rz+0.02), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, rl+0.04, 0.035, 0.03, col.Scale(0.8))
		for _, s := range []float64{-1, 1} {
			raeFin(m, v3(cx+s*rl, cy, rz+0.03), v3(cx+s*(rl+0.06), cy, rz+0.16), v3(0, 1, 0), 0.06, 0.03, raeGold)
		}
	}
}

func raeHall(m *Mesh, x0, y0, x1, y1, z0, z1 float64, wall RGB, win bool) {
	m.SetMat(MatPaint)
	raePlan(m, WorldFrame(), [][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}, z0, z1, wall, wall.Scale(0.95))
	h := z1 - z0
	for _, y := range []float64{y0 - 0.002, y1 + 0.002} {
		n := v3(0, ternF(y < y0, -1, 1), 0)
		for x := x0 + 0.35; x < x1-0.2; x += 0.35 {
			raeSeamLine(m, v3(x, y, z0+0.04), v3(x, y, z1-0.04), n, 0.012)
		}
		m.Face(raeRed, v3(x0, y, z0+h*0.06), v3(x1, y, z0+h*0.06), v3(x1, y, z0+h*0.14), v3(x0, y, z0+h*0.14))
		if win {
			m.SetMat(MatGlass)
			m.Face(raeWinC, v3(x0+0.12, y, z0+h*0.6), v3(x1-0.12, y, z0+h*0.6), v3(x1-0.12, y, z0+h*0.78), v3(x0+0.12, y, z0+h*0.78))
			m.SetMat(MatPaint)
		}
	}
	for _, x := range []float64{x0 - 0.002, x1 + 0.002} {
		m.Face(raeRed, v3(x, y0, z0+h*0.06), v3(x, y1, z0+h*0.06), v3(x, y1, z0+h*0.14), v3(x, y0, z0+h*0.14))
	}
}

func raeHallTrim(m *Mesh, c *SFBCtx, x0, y0, x1, y1, z0, z1 float64) {
	h := z1 - z0
	m.SetMat(MatPaint)
	for _, p := range [][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
		raeBox(m, WorldFrame().At(p[0], p[1], z0+h/2), 0.035, 0.035, h/2, raeSilver)
	}
	m.SetMat(MatStone)
	raePlan(m, WorldFrame(), [][2]float64{{x0 - 0.03, y0 - 0.03}, {x1 + 0.03, y0 - 0.03}, {x1 + 0.03, y1 + 0.03}, {x0 - 0.03, y1 + 0.03}}, z0, z0+0.05, hexc(0x8a8478), hexc(0x9a9488))
	m.SetMat(MatPaint)
	for _, y := range []float64{y0 - 0.004, y1 + 0.004} {
		for x := x0 + 0.18; x < x1-0.1; x += 0.13 {
			m.Face(raeSilver, v3(x-0.008, y, z0+h*0.6), v3(x+0.008, y, z0+h*0.6), v3(x+0.008, y, z0+h*0.78), v3(x-0.008, y, z0+h*0.78))
		}
	}
	m.SetMat(MatFlat)
	for _, p := range [][3]float64{{x0, y0, -1}, {x1, y1, 1}} {
		raeGlowBar(m, v3(p[0]+0.04*p[2], p[1]-0.04*p[2]*0, z0+0.08), v3(p[0]+0.04*p[2], p[1], z1-0.05), v3(p[2], 0, 0), 0.015, c.Glow.Scale(0.85))
	}
	m.SetMat(MatPaint)
}

func raeNanoSeam(m *Mesh, c *SFBCtx, a, b, n V3) {
	m.SetMat(MatFlat)
	raeGlowBar(m, a, b, n, 0.025, c.Glow)
	m.SetMat(MatPaint)
}

func raeBanner(m *Mesh, c *SFBCtx, p V3, h float64) {
	m.SetMat(MatMetal)
	raeTube(m, p, p.Add(v3(0, 0, h)), 0.015, 6, raeJoint)
	m.SetMat(MatCloth)
	f := WorldFrame().At(p.X+0.012, p.Y, p.Z+h*0.45)
	raeBox(m, f.At(0, 0.09, h*0.25), 0.006, 0.08, h*0.25, c.PC)
	m.SetMat(MatPaint)
	m.Face(raeWhite, f.P(0.007, 0.03, h*0.42), f.P(0.007, 0.15, h*0.42), f.P(0.007, 0.15, h*0.48), f.P(0.007, 0.03, h*0.48))
	raeSun(m, f.P(0.0075, 0.09, h*0.25), v3(1, 0, 0), v3(0, 0, 1), 0.06, 8, raeRed)
}

func raeDish(m *Mesh, c *SFBCtx, p V3, r float64) {
	m.SetMat(MatMetal)
	raeTube(m, p, p.Add(v3(0, 0, r*1.2)), r*0.08, 6, raeJoint)
	ax := v3(0.6, 0.3, 0.75).Norm()
	cc := p.Add(v3(0, 0, r*1.3))
	m.LatheAxis(cc.Sub(ax.Mul(r*0.25)), ax, r*0.3, [][2]float64{{0, r * 0.15}, {0.6, r * 0.8}, {1, r}}, 8, raeSilver, false)
	m.SetMat(MatFlat)
	m.GlowDot(c.Glow, cc.Add(ax.Mul(r*0.3)), r*0.1)
	m.SetMat(MatPaint)
}

func raeCrane(m *Mesh, c *SFBCtx, p, q V3, w float64) {
	m.SetMat(MatMetal)
	raeBox(m, Frame{p, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, w*1.2, w*1.2, w*0.6, raeJoint)
	el := raeLerp(p, q, 0.5).Add(v3(0, 0, q.Sub(p).Len()*0.35))
	m.SetMat(MatPaint)
	m.HDLimb(p.Add(v3(0, 0, w*0.5)), el, v3(0, 0, 1), w*1.2, w, w, w*0.9, w*0.8, w*0.8, w*0.2, raeWhite)
	m.SetMat(MatMetal)
	m.Sphere(el.X, el.Y, el.Z, w*0.6, 6, raeJoint)
	m.SetMat(MatPaint)
	m.HDLimb(el, q, v3(0, 0, 1), w*0.9, w*0.8, w*0.8, w*0.7, w*0.6, w*0.6, w*0.15, raeWhite)
	m.SetMat(MatFlat)
	m.GlowDot(c.Glow, q, w*0.7)
	m.SetMat(MatPaint)
}

func raeConYard(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	a := float64(c.Age)
	raePad(m, c, 0.05, 0.05, S-0.05, S-0.05, 0.1)
	raeHall(m, 0.9, 0.7, 3.0, 3.3, 0.1, 1.0, raeWallC, true)
	raeHallTrim(m, c, 0.9, 0.7, 3.0, 3.3, 0.1, 1.0)
	raeRoof(m, 1.95, 2.0, 1.0, 1.05, 1.3, 0.5, 0.12, raeRoofC)
	raeHall(m, 1.35, 1.3, 2.55, 2.7, 1.25, 1.75, raeWallC, true)
	raeHallTrim(m, c, 1.35, 1.3, 2.55, 2.7, 1.25, 1.75)
	raeRoof(m, 1.95, 2.0, 1.75, 0.6, 0.7, 0.42+0.08*a, 0.1, raeRoofC)
	if c.Age >= 2 {
		raeHall(m, 1.65, 1.7, 2.25, 2.3, 2.1+0.08*a, 2.4+0.08*a, raeWallC, false)
		raeHallTrim(m, c, 1.65, 1.7, 2.25, 2.3, 2.1+0.08*a, 2.4+0.08*a)
		raeRoof(m, 1.95, 2.0, 2.4+0.08*a, 0.3, 0.3, 0.3, 0.08, raeRoofC)
	}
	m.SetMat(MatGrate)
	raeBox(m, WorldFrame().At(3.01, 2.0, 0.48), 0.02, 0.55, 0.36, hexc(0x5a606a))
	m.SetMat(MatPaint)
	for _, y := range []float64{1.43, 2.57} {
		raeBox(m, WorldFrame().At(3.05, y, 0.55), 0.06, 0.06, 0.45, raePillar)
	}
	raeBox(m, WorldFrame().At(3.06, 2.0, 0.98), 0.08, 0.66, 0.05, raePillar)
	raeNanoSeam(m, c, v3(3.035, 1.47, 0.14), v3(3.035, 1.47, 0.82), v3(1, 0, 0))
	raeNanoSeam(m, c, v3(3.035, 2.53, 0.14), v3(3.035, 2.53, 0.82), v3(1, 0, 0))
	raeNanoSeam(m, c, v3(3.035, 1.47, 0.84), v3(3.035, 2.53, 0.84), v3(1, 0, 0))
	raeSun(m, v3(0.898, 2.0, 0.62), v3(-1, 0, 0), v3(0, 0, 1), 0.32, 12, raeRed)
	m.Face(c.PC, v3(3.003, 0.7, 0.84), v3(3.003, 3.3, 0.84), v3(3.003, 3.3, 0.92), v3(3.003, 0.7, 0.92))
	m.Face(c.PC, v3(0.9, 3.303, 0.84), v3(3.0, 3.303, 0.84), v3(3.0, 3.303, 0.92), v3(0.9, 3.303, 0.92))
	for i, p := range [][2]float64{{3.45, 0.7}, {3.45, 3.3}, {0.45, 0.55}} {
		if i == 2 && c.Age < 1 {
			continue
		}
		f := WorldFrame().At(p[0], p[1], 0.1)
		raePlan(m, f, [][2]float64{{-0.3, -0.17}, {0, -0.34}, {0.3, -0.17}, {0.3, 0.17}, {0, 0.34}, {-0.3, 0.17}}, 0, 0.06, raeSilver, raeSilver)
		m.SetMat(MatFlat)
		m.Glow(c.Glow.Scale(0.85), f.P(-0.2, -0.11, 0.065), f.P(0, -0.23, 0.065), f.P(0.2, -0.11, 0.065), f.P(0.2, 0.11, 0.065), f.P(0, 0.23, 0.065), f.P(-0.2, 0.11, 0.065))
		m.SetMat(MatPaint)
	}
	raeCrane(m, c, v3(0.5, 3.45, 0.1), v3(1.2, 3.7, 1.2+0.1*a), 0.09)
	if c.Age >= 1 {
		raeCrane(m, c, v3(0.5, 1.35, 0.1), v3(0.95, 0.4, 1.0), 0.08)
	}
	raeDish(m, c, v3(2.3, 2.6, 2.17+0.08*a), 0.22)
	raeBanner(m, c, v3(3.6, 1.6, 0.1), 1.3)
	raeBanner(m, c, v3(3.6, 2.4, 0.1), 1.3)
	raeToro(m, v3(3.7, 1.15, 0.1), 1.3)
	raeToro(m, v3(3.7, 2.85, 0.1), 1.3)
	raeGreeble(m, 0.25, 0.8, 1.8, 3.2, 0.1, 2.0, 6, 101, c.Glow)
	for _, d := range []float64{0.2, 3.8} {
		raeNanoSeam(m, c, v3(0.6, d, 0.102), v3(3.4, d, 0.102), v3(0, 0, 1))
	}
	raeRivets(m, v3(0.9, 0.698, 0.2), v3(3.0, 0.698, 0.2), v3(0, -1, 0), 14, 0.018)
}

func raePowerGen(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	cx, cy := S/2, S/2
	a := float64(c.Age)
	raePad(m, c, 0.06, 0.06, S-0.06, S-0.06, 0.08)
	f := WorldFrame().At(cx, cy, 0.08)
	raePlan(m, f, [][2]float64{{-0.75, -0.42}, {0, -0.84}, {0.75, -0.42}, {0.75, 0.42}, {0, 0.84}, {-0.75, 0.42}}, 0, 0.22, raeWallC, raeSilver)
	H := 1.4 + 0.1*a
	m.SetMat(MatMetal)
	m.LatheAxis(v3(cx, cy, 0.3), v3(0, 0, 1), H, [][2]float64{{0, 0.3}, {0.1, 0.24}, {0.9, 0.22}, {1, 0.28}}, 8, raeSteel, true)
	m.SetMat(MatFlat)
	for k := 0; k < 3; k++ {
		z := 0.45 + float64(k)*H*0.3
		m.LatheAxis(v3(cx, cy, z), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.232}, {1, 0.232}}, 8, c.Glow, false)
	}
	m.SetMat(MatPaint)
	for k := 0; k < 3; k++ {
		z := 0.55 + float64(k)*H*0.3
		for i := 0; i < 6; i++ {
			ang := float64(i)/6*2*math.Pi + float64(k)*0.5
			d := v3(math.Cos(ang), math.Sin(ang), 0)
			t := v3(-d.Y, d.X, 0)
			p := v3(cx, cy, z).Add(d.Mul(0.42))
			fr := Frame{p, t, d, v3(0, 0, 1)}.Roll(0.5)
			col := raeWhite
			if i == 0 {
				col = c.PC
			}
			raeBox(m, fr, 0.2, 0.025, 0.12, col)
		}
		m.SetMat(MatMetal)
		m.Torus(v3(cx, cy, z-0.13), v3(0, 0, 1), 0.42, 0.025, 12, 4, raeSilver)
		m.SetMat(MatPaint)
	}
	raeRoof(m, cx, cy, 0.3+H, 0.32, 0.32, 0.3, 0.06, raeRoofC)
	m.SetMat(MatMetal)
	raeTube(m, v3(cx, cy, 0.6+H), v3(cx, cy, 0.95+H), 0.02, 6, raeRed)
	m.SetMat(MatPaint)
	raeBox(m, WorldFrame().At(0.4, 1.55, 0.38), 0.18, 0.2, 0.16, raeSilver)
	raeBox(m, WorldFrame().At(0.4, 1.55, 0.5), 0.185, 0.205, 0.03, c.PC)
	raeSun(m, v3(cx+0.751, cy, 0.19), v3(1, 0, 0), v3(0, 0, 1), 0.1, 8, raeRed)
	raeRivets(m, v3(cx-0.7, cy-0.45, 0.2), v3(cx+0.7, cy-0.45, 0.2), v3(0, -1, 0), 10, 0.016)
	m.SetMat(MatMetal)
	m.TubePath(Spline([]V3{v3(0.4, 1.35, 0.5), v3(0.6, 1.2, 0.6), v3(cx-0.25, cy+0.1, 0.55)}, 4), 0.025, 0.025, 6, raeJoint)
	m.SetMat(MatPaint)
	raeGreeble(m, 0.2, 0.6, 0.2, 0.6, 0.08, 1.4, 4, 103, c.Glow)
}

func raeDojo(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	raePad(m, c, 0.05, 0.05, S-0.05, S-0.05, 0.08)
	raeHall(m, 0.4, 0.45, 2.3, 2.55, 0.08, 0.85, raeWallC, true)
	raeHallTrim(m, c, 0.4, 0.45, 2.3, 2.55, 0.08, 0.85)
	raeRoof(m, 1.35, 1.5, 0.85, 0.95, 1.05, 0.4, 0.12, raeRoofC)
	raeHall(m, 0.75, 0.85, 1.95, 2.15, 1.05, 1.3, raeWallC, false)
	raeHallTrim(m, c, 0.75, 0.85, 1.95, 2.15, 1.05, 1.3)
	raeRoof(m, 1.35, 1.5, 1.3, 0.6, 0.65, 0.38, 0.1, raeRoofC)
	if c.Age >= 2 {
		raeHall(m, 0.4, 2.55, 0.85, 2.95, 0.08, 1.4, raeWallC, true)
		raeHallTrim(m, c, 0.4, 2.55, 0.85, 2.95, 0.08, 1.4)
		raeRoof(m, 0.62, 2.75, 1.4, 0.22, 0.2, 0.25, 0.06, raeRoofC)
	}
	for _, y := range []float64{0.95, 2.05} {
		raeBox(m, WorldFrame().At(2.55, y, 0.5), 0.05, 0.05, 0.42, raePillar)
	}
	raeBox(m, WorldFrame().At(2.55, 1.5, 0.95), 0.06, 0.72, 0.04, raePillar)
	raeBox(m, WorldFrame().At(2.55, 1.5, 0.82), 0.04, 0.62, 0.03, raePillar)
	m.SetMat(MatGrate)
	raeBox(m, WorldFrame().At(2.31, 1.5, 0.4), 0.015, 0.35, 0.3, hexc(0x4a3a30))
	m.SetMat(MatPaint)
	raeSun(m, v3(2.302, 1.5, 0.74), v3(1, 0, 0), v3(0, 0, 1), 0.13, 10, raeRed)
	m.Face(c.PC, v3(2.302, 0.45, 0.66), v3(2.302, 0.8, 0.66), v3(2.302, 0.8, 0.74), v3(2.302, 0.45, 0.74))
	m.Face(c.PC, v3(2.302, 2.2, 0.66), v3(2.302, 2.55, 0.66), v3(2.302, 2.55, 0.74), v3(2.302, 2.2, 0.74))
	raeNanoSeam(m, c, v3(1.35, 0.448, 0.12), v3(1.35, 0.448, 0.8), v3(0, -1, 0))
	raeNanoSeam(m, c, v3(1.35, 2.552, 0.12), v3(1.35, 2.552, 0.8), v3(0, 1, 0))
	raeBanner(m, c, v3(2.8, 0.4, 0.08), 1.0)
	raeBanner(m, c, v3(2.8, 2.6, 0.08), 1.0)
	raeToro(m, v3(2.75, 1.05, 0.08), 1.1)
	raeToro(m, v3(2.75, 1.95, 0.08), 1.1)
	for i := 0; i < 3; i++ {
		m.SetMat(MatStone)
		raePlan(m, WorldFrame().At(2.45+float64(i)*0.18, 1.5+0.05*float64(i%2), 0.08), [][2]float64{{-0.07, -0.05}, {0.06, -0.06}, {0.08, 0.03}, {-0.05, 0.06}}, 0, 0.02, hexc(0x8a8478), hexc(0x9a9488))
	}
	m.SetMat(MatPlank)
	raeBox(m, WorldFrame().At(0.25, 2.75, 0.35), 0.03, 0.2, 0.25, hexc(0x5a3e28))
	for k := 0; k < 3; k++ {
		raeKatana(m, v3(0.29, 2.6+float64(k)*0.12, 0.2), v3(0, 0, 1), 0.3, 0.8, false)
	}
	m.SetMat(MatPaint)
}

func raeMechaBay(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	a := float64(c.Age)
	raePad(m, c, 0.05, 0.05, S-0.05, S-0.05, 0.08)
	W := WorldFrame()
	H := 1.25 + 0.08*a
	m.SetMat(MatPaint)
	raeSlab(m, W.At(0, 1.35, 0), [][2]float64{{0.3, 0.08}, {2.6, 0.08}, {2.6, H * 0.85}, {2.3, H}, {0.3, H}}, 2.1, raeWallC)
	for _, y := range []float64{0.3, 2.4} {
		m.Face(raeRed, v3(0.3, y+ternF(y < 1, -0.001, 0.001), 0.14), v3(2.6, y+ternF(y < 1, -0.001, 0.001), 0.14), v3(2.6, y+ternF(y < 1, -0.001, 0.001), 0.22), v3(0.3, y+ternF(y < 1, -0.001, 0.001), 0.22))
		for x := 0.6; x < 2.5; x += 0.4 {
			raeSeamLine(m, v3(x, y+ternF(y < 1, -0.002, 0.002), 0.25), v3(x, y+ternF(y < 1, -0.002, 0.002), H-0.05), v3(0, ternF(y < 1, -1, 1), 0), 0.012)
		}
	}
	m.SetMat(MatGrate)
	raeBox(m, W.At(2.605, 1.35, 0.5), 0.01, 0.65, 0.42, hexc(0x5a606a))
	m.SetMat(MatPaint)
	raeNanoSeam(m, c, v3(2.615, 0.68, 0.1), v3(2.615, 0.68, 0.95), v3(1, 0, 0))
	raeNanoSeam(m, c, v3(2.615, 2.02, 0.1), v3(2.615, 2.02, 0.95), v3(1, 0, 0))
	raeNanoSeam(m, c, v3(2.615, 0.68, 0.96), v3(2.615, 2.02, 0.96), v3(1, 0, 0))
	m.Face(c.PC, v3(2.603, 0.35, H*0.78), v3(2.603, 2.35, H*0.78), v3(2.603, 2.35, H*0.84), v3(2.603, 0.35, H*0.84))
	m.SetMat(MatPaint)
	arch := [][2]float64{{0.25, H}, {2.65, H}, {2.65, H + 0.12}, {2.3, H + 0.32}, {1.45, H + 0.42}, {0.6, H + 0.32}, {0.25, H + 0.12}}
	raeSlab(m, W.At(0, 1.35, 0), arch, 2.2, raeSilver)
	m.SetMat(MatFlat)
	for _, y := range []float64{0.75, 1.35, 1.95} {
		raeGlowBar(m, v3(0.65, y, H+0.326), v3(2.25, y, H+0.326), v3(0, 0, 1), 0.06, c.Glow.Scale(0.8))
	}
	m.SetMat(MatPaint)
	raeBox(m, W.At(1.45, 1.35, H+0.43), 0.85, 0.06, 0.02, c.PC)
	for _, y := range []float64{0.22, 2.48} {
		m.SetMat(MatTile)
		raeSlab(m, W.At(0, y, 0), [][2]float64{{0.2, H - 0.08}, {2.7, H - 0.08}, {2.75, H + 0.02}, {0.15, H + 0.02}}, 0.18, raeRoofC)
	}
	m.SetMat(MatPaint)
	raeSun(m, v3(1.3, 0.298, H*0.55), v3(0, -1, 0), v3(0, 0, 1), 0.25, 12, raeRed)
	raeBox(m, W.At(2.75, 0.3, 0.6), 0.14, 0.14, 0.52, raeSilver)
	raeCrane(m, c, v3(2.75, 0.3, 1.12), v3(2.95, 1.0, 0.75), 0.06)
	raeBox(m, W.At(2.75, 2.7, 0.6), 0.14, 0.14, 0.52, raeSilver)
	raeCrane(m, c, v3(2.75, 2.7, 1.12), v3(2.95, 2.0, 0.75), 0.06)
	m.SetMat(MatPaint)
	raeLeg(m, v3(2.85, 1.5, 0.75), v3(3.0, 1.5, 0.45), v3(2.88, 1.5, 0.12), 0.6, raeWhite, raeJoint)
	raeBanner(m, c, v3(0.2, 0.2, 0.08), 1.0)
	for _, y := range []float64{1.0, 1.7} {
		m.Face(c.PC, v3(2.62, y-0.04, 0.085), v3(2.95, y-0.04, 0.085), v3(2.95, y+0.04, 0.085), v3(2.62, y+0.04, 0.085))
	}
	raeGreeble(m, 0.4, 2.4, 0.1, 0.25, 0.08, 1.6, 6, 107, c.Glow)
	raeRivets(m, v3(0.3, 0.295, H*0.4), v3(2.6, 0.295, H*0.4), v3(0, -1, 0), 16, 0.018)
}

func raeRefinery(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	raePad(m, c, 0.04, 0.04, S-0.04, S-0.04, 0.08)
	raeHall(m, 0.15, 0.2, 1.15, 1.8, 0.08, 0.9, raeWallC, true)
	raeHallTrim(m, c, 0.15, 0.2, 1.15, 1.8, 0.08, 0.9)
	raeRoof(m, 0.65, 1.0, 0.9, 0.5, 0.8, 0.32, 0.08, raeRoofC)
	W := WorldFrame()
	m.SetMat(MatPaint)
	raeSlab(m, W.At(0, 1.0, 0), [][2]float64{{1.15, 0.08}, {1.85, 0.08}, {1.85, 0.2}, {1.15, 0.55}}, 0.9, raeSilver)
	m.SetMat(MatFlat)
	m.Face(raeSeam, v3(1.2, 0.62, 0.56), v3(1.2, 1.38, 0.56), v3(1.75, 1.38, 0.27), v3(1.75, 0.62, 0.27))
	m.SetMat(MatPaint)
	raePlan(m, W.At(0.35, 0.4, 0), [][2]float64{{-0.12, -0.12}, {0.12, -0.12}, {0.16, 0}, {0.12, 0.12}, {-0.12, 0.12}, {-0.16, 0}}, 0.9, 1.7+0.1*float64(c.Age), raeSilver, raeSteel)
	raeBox(m, W.At(0.35, 0.4, 1.5), 0.17, 0.17, 0.04, c.PC)
	for _, y := range []float64{1.5, 0.5} {
		m.SetMat(MatMetal)
		m.LatheAxis(v3(1.55, y, 0.6), v3(0, 0, 1), 0.5, [][2]float64{{0, 0.2}, {0.8, 0.2}, {1, 0.12}}, 8, raeSilver, true)
		m.SetMat(MatFlat)
		m.LatheAxis(v3(1.55, y, 0.85), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.205}, {1, 0.205}}, 8, c.Glow, false)
		m.SetMat(MatPaint)
	}
	m.SetMat(MatRock)
	for i := 0; i < 4; i++ {
		m.BevelBox(W.At(1.7+0.05*float64(i%2), 0.9+0.12*float64(i), 0.14), 0.1, 0.09, 0.06, 0.03, hexc(0xc0a050), hexc(0xd8bc60))
	}
	m.SetMat(MatPaint)
	m.Face(c.PC, v3(1.152, 0.3, 0.72), v3(1.152, 1.7, 0.72), v3(1.152, 1.7, 0.8), v3(1.152, 0.3, 0.8))
	m.SetMat(MatMetal)
	for i := 0; i < 6; i++ {
		x := 1.2 + float64(i)*0.1
		raeTube(m, v3(x, 0.62, 0.3), v3(x, 1.38, 0.3), 0.02, 6, raeSteel)
	}
	m.SetMat(MatPaint)
	raeGreeble(m, 0.2, 1.1, 0.25, 1.75, 0.9, 1.2, 0, 109, c.Glow)
	raeRivets(m, v3(0.15, 0.198, 0.5), v3(1.15, 0.198, 0.5), v3(0, -1, 0), 8, 0.016)
}

func raeDocks(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	W := WorldFrame()
	m.SetMat(MatPaint)
	for _, y := range []float64{0.15, 2.25} {
		raePlan(m, W, [][2]float64{{0.1, y}, {2.9, y}, {2.9, y + 0.6}, {0.1, y + 0.6}}, -0.1, 0.12, raeSilver, raeWallC)
		m.Face(c.PC, v3(0.1, y+ternF(y < 1, -0.001, 0.601), 0.0), v3(2.9, y+ternF(y < 1, -0.001, 0.601), 0.0), v3(2.9, y+ternF(y < 1, -0.001, 0.601), 0.08), v3(0.1, y+ternF(y < 1, -0.001, 0.601), 0.08))
	}
	raePlan(m, W, [][2]float64{{0.1, 0.75}, {0.6, 0.75}, {0.6, 2.25}, {0.1, 2.25}}, -0.1, 0.12, raeSilver, raeWallC)
	for _, y := range []float64{1.0, 2.0} {
		raeNanoSeam(m, c, v3(0.6, y, 0.02), v3(2.9, y, 0.02), v3(0, 0, 1))
	}
	gx := 1.6 + 0.3*float64(c.Age%2)
	for _, y := range []float64{0.45, 2.55} {
		raeBox(m, W.At(gx, y, 0.75), 0.07, 0.07, 0.65, raeWhite)
	}
	raeBox(m, W.At(gx, 1.5, 1.42), 0.09, 1.15, 0.07, raeWhite)
	raeBox(m, W.At(gx, 1.5, 1.5), 0.1, 1.16, 0.015, c.PC)
	raeBox(m, W.At(gx, 1.3, 1.3), 0.08, 0.12, 0.08, raeJoint)
	m.SetMat(MatMetal)
	raeTube(m, v3(gx, 1.3, 1.22), v3(gx, 1.3, 0.6), 0.01, 4, raeJoint)
	m.SetMat(MatPaint)
	m.SetMat(MatMetal)
	raeTube(m, v3(0.9, 1.5, 0.08), v3(2.6, 1.5, 0.08), 0.03, 6, raeSteel)
	for x := 1.0; x < 2.6; x += 0.3 {
		w := 0.32 * math.Sin(math.Pi*(x-0.8)/1.9)
		for _, d := range []float64{-1, 1} {
			raeTube(m, v3(x, 1.5, 0.08), v3(x, 1.5+d*w, 0.32), 0.015, 4, raeSteel)
		}
	}
	m.SetMat(MatPaint)
	if c.Age >= 1 {
		raeCrane(m, c, v3(0.35, 0.4, 0.12), v3(1.1, 0.95, 0.9), 0.06)
	}
	raeHall(m, 0.15, 2.3, 1.0, 2.8, 0.12, 0.6, raeWallC, true)
	raeHallTrim(m, c, 0.15, 2.3, 1.0, 2.8, 0.12, 0.6)
	raeRoof(m, 0.575, 2.55, 0.6, 0.42, 0.25, 0.22, 0.06, raeRoofC)
	raePlan(m, W.At(2.75, 0.4, 0), [][2]float64{{-0.1, -0.1}, {0.1, -0.1}, {0.13, 0}, {0.1, 0.1}, {-0.1, 0.1}, {-0.13, 0}}, 0.12, 1.3, raeWhite, raeWhite)
	raeRoof(m, 2.75, 0.4, 1.3, 0.13, 0.13, 0.15, 0.04, raeRoofC)
	m.SetMat(MatFlat)
	m.GlowDot(raeRed, v3(2.75, 0.4, 1.5), 0.05)
	m.SetMat(MatMetal)
	for _, p := range [][2]float64{{2.85, 0.2}, {2.85, 2.8}, {0.2, 0.2}} {
		raeTube(m, v3(p[0], p[1], 0.12), v3(p[0], p[1], 0.25), 0.04, 6, raeJoint)
	}
	m.SetMat(MatPaint)
	_ = S
	m.SetMat(MatPlank)
	for i := 0; i < 4; i++ {
		m.BevelBox(WorldFrame().At(2.3+float64(i%2)*0.2, 2.45+float64(i/2)*0.2, 0.2), 0.08, 0.08, 0.08, 0.01, hexc(0x8a6a48), hexc(0xa07a50))
	}
	m.SetMat(MatPaint)
	for _, y := range []float64{0.15, 2.85} {
		raeRivets(m, v3(0.2, y, 0.05), v3(2.8, y, 0.05), v3(0, ternF(y < 1, -1, 1), 0), 16, 0.016)
	}
	raeToro(m, v3(0.3, 2.95, 0.12), 0.9)
}

func raeMainframe(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	a := float64(c.Age)
	raePad(m, c, 0.05, 0.05, S-0.05, S-0.05, 0.08)
	raeHall(m, 0.4, 0.4, 2.6, 2.6, 0.08, 0.45, raeWallC, false)
	raeHallTrim(m, c, 0.4, 0.4, 2.6, 2.6, 0.08, 0.45)
	for i, p := range [][3]float64{{1.5, 1.5, 1.9 + 0.12*a}, {0.85, 0.85, 1.3}, {0.85, 2.15, 1.3}, {2.15, 0.85, 1.1}} {
		if i == 3 && c.Age < 2 {
			continue
		}
		r := []float64{0.42, 0.3, 0.3, 0.26}[i]
		f := WorldFrame().At(p[0], p[1], 0)
		hex := [][2]float64{{-r, 0}, {-r * 0.5, -r * 0.87}, {r * 0.5, -r * 0.87}, {r, 0}, {r * 0.5, r * 0.87}, {-r * 0.5, r * 0.87}}
		raePlan(m, f, hex, 0.45, p[2], raeWallC, raeSilver)
		m.SetMat(MatFlat)
		for z := 0.6; z < p[2]-0.1; z += 0.22 {
			for k := 0; k < 6; k++ {
				q0, q1 := hex[k], hex[(k+1)%6]
				n := v3((q0[0]+q1[0])/2, (q0[1]+q1[1])/2, 0).Norm()
				o := n.Mul(0.004)
				m.Glow(c.Glow.Scale(0.9), f.P(q0[0], q0[1], z).Add(o), f.P(q1[0], q1[1], z).Add(o), f.P(q1[0], q1[1], z+0.04).Add(o), f.P(q0[0], q0[1], z+0.04).Add(o))
			}
		}
		m.SetMat(MatPaint)
		raeRoof(m, p[0], p[1], p[2], r*0.8, r*0.8, r*0.6, r*0.15, raeRoofC)
		if i == 0 {
			m.SetMat(MatMetal)
			raeTube(m, v3(p[0], p[1], p[2]+r*0.6), v3(p[0], p[1], p[2]+r*0.6+0.5), 0.02, 6, raeSilver)
			m.Torus(v3(p[0], p[1], p[2]+r*0.6+0.35), v3(0, 0, 1), 0.12, 0.012, 10, 4, raeSilver)
			m.SetMat(MatFlat)
			m.GlowDot(c.Glow, v3(p[0], p[1], p[2]+r*0.6+0.52), 0.04)
			m.SetMat(MatPaint)
		}
	}
	raeBox(m, WorldFrame().At(1.18, 1.18, 1.0), 0.32, 0.06, 0.05, raeSilver)
	raeBox(m, WorldFrame().At(1.18, 1.82, 1.0), 0.32, 0.06, 0.05, raeSilver)
	for _, y := range []float64{1.1, 1.9} {
		raeBox(m, WorldFrame().At(2.68, y, 0.35), 0.04, 0.04, 0.3, raePillar)
	}
	raeBox(m, WorldFrame().At(2.68, 1.5, 0.66), 0.05, 0.5, 0.03, raePillar)
	m.Face(c.PC, v3(2.602, 0.5, 0.3), v3(2.602, 2.5, 0.3), v3(2.602, 2.5, 0.38), v3(2.602, 0.5, 0.38))
	raeDish(m, c, v3(2.35, 2.35, 0.45), 0.25)
	raeGreeble(m, 0.5, 2.5, 0.5, 2.5, 0.45, 1.8, 10, 111, c.Glow)
	raeRivets(m, v3(0.4, 0.398, 0.3), v3(2.6, 0.398, 0.3), v3(0, -1, 0), 14, 0.016)
}

func raeToro(m *Mesh, p V3, s float64) {
	W := WorldFrame()
	st := hexc(0x9a968c)
	m.SetMat(MatStone)
	raeBox(m, W.At(p.X, p.Y, p.Z+0.03*s), 0.09*s, 0.09*s, 0.03*s, st)
	raeTube(m, v3(p.X, p.Y, p.Z+0.06*s), v3(p.X, p.Y, p.Z+0.26*s), 0.035*s, 6, st)
	raeBox(m, W.At(p.X, p.Y, p.Z+0.28*s), 0.07*s, 0.07*s, 0.02*s, st)
	raeBox(m, W.At(p.X, p.Y, p.Z+0.34*s), 0.055*s, 0.055*s, 0.045*s, st.Scale(0.95))
	m.SetMat(MatFlat)
	for _, d := range []V3{v3(1, 0, 0), v3(-1, 0, 0), v3(0, 1, 0), v3(0, -1, 0)} {
		m.GlowDot(hexc(0xffd890), v3(p.X, p.Y, p.Z+0.34*s).Add(d.Mul(0.057*s)), 0.018*s)
	}
	m.SetMat(MatStone)
	raePlan(m, W.At(p.X, p.Y, p.Z+0.385*s), [][2]float64{{-0.11 * s, 0}, {0, -0.11 * s}, {0.11 * s, 0}, {0, 0.11 * s}}, 0, 0.04*s, st, st.Scale(1.05))
	raeFin(m, v3(p.X, p.Y, p.Z+0.42*s), v3(p.X, p.Y, p.Z+0.48*s), v3(1, 0, 0), 0.03*s, 0.03*s, st)
	m.SetMat(MatPaint)
}

func raeDepot(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	raePad(m, c, 0.05, 0.05, S-0.05, S-0.05, 0.08)
	raeHall(m, 0.15, 0.15, 0.9, 1.0, 0.08, 0.6, raeWallC, true)
	raeHallTrim(m, c, 0.15, 0.15, 0.9, 1.0, 0.08, 0.6)
	raeRoof(m, 0.525, 0.575, 0.6, 0.38, 0.42, 0.25, 0.06, raeRoofC)
	for i, p := range [][3]float64{{1.3, 0.45, 0.08}, {1.6, 0.8, 0.08}, {1.3, 1.15, 0.08}, {1.45, 0.8, 0.4}, {0.6, 1.5, 0.08}, {1.0, 1.55, 0.08}} {
		if i == 5 && c.Age < 1 {
			continue
		}
		f := WorldFrame().At(p[0], p[1], p[2])
		raeHull(m, f, []float64{-0.16, -0.12, 0.12, 0.16}, []float64{0.2, 0.3, 0.3, 0.2}, []float64{0.2, 0.3, 0.3, 0.2}, []float64{0.15, 0.15, 0.15, 0.15}, func(w, h float64) [][2]float64 {
			return raeHex(w, h, 0.3)
		}, ternRGB(i%2 == 0, raeWhite, raeSilver))
		raeNanoSeam(m, c, f.P(0.0, -0.151, 0.06), f.P(0.0, -0.151, 0.24), v3(0, -1, 0))
	}
	raeBox(m, WorldFrame().At(0.525, 1.001, 0.45), 0.3, 0.004, 0.04, c.PC)
	raeCrane(m, c, v3(1.75, 1.6, 0.08), v3(1.4, 1.1, 0.9), 0.05)
	raeRivets(m, v3(0.15, 0.148, 0.3), v3(0.9, 0.148, 0.3), v3(0, -1, 0), 6, 0.014)
	raeGreeble(m, 1.2, 1.8, 0.2, 0.4, 0.08, 1.2, 4, 113, c.Glow)
}

func raeStorehouse(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	raePad(m, c, 0.05, 0.05, S-0.05, S-0.05, 0.08)
	raeHall(m, 0.25, 0.3, 1.45, 1.7, 0.08, 0.8, raeWallC, false)
	raeHallTrim(m, c, 0.25, 0.3, 1.45, 1.7, 0.08, 0.8)
	raeRoof(m, 0.85, 1.0, 0.8, 0.6, 0.7, 0.35, 0.06, raeRoofC)
	m.SetMat(MatPlank)
	raeBox(m, WorldFrame().At(1.455, 1.0, 0.36), 0.012, 0.22, 0.26, hexc(0x3a2a20))
	m.SetMat(MatPaint)
	m.Face(c.PC, v3(1.453, 0.3, 0.62), v3(1.453, 1.7, 0.62), v3(1.453, 1.7, 0.7), v3(1.453, 0.3, 0.7))
	raeSun(m, v3(0.85, 0.298, 0.5), v3(0, -1, 0), v3(0, 0, 1), 0.18, 10, raeRed)
	m.SetMat(MatPlank)
	for i, p := range [][2]float64{{1.7, 0.4}, {1.75, 0.65}, {1.7, 1.55}} {
		if i == 2 && c.Age < 1 {
			continue
		}
		m.BevelBox(WorldFrame().At(p[0], p[1], 0.17), 0.1, 0.1, 0.09, 0.01, hexc(0x8a6a48), hexc(0xa07a50))
	}
	m.SetMat(MatPaint)
	raeToro(m, v3(1.7, 1.2, 0.08), 0.9)
	raeRivets(m, v3(0.25, 0.298, 0.3), v3(1.45, 0.298, 0.3), v3(0, -1, 0), 8, 0.014)
}

func raePaddy(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	W := WorldFrame()
	for i := 0; i < 3; i++ {
		y0 := 0.05 + float64(i)*(S-0.1)/3
		y1 := y0 + (S-0.1)/3 - 0.04
		z := 0.04 + float64(i)*0.07
		m.SetMat(MatGround)
		raePlan(m, W, [][2]float64{{0.05, y0}, {S - 0.05, y0}, {S - 0.05, y1}, {0.05, y1}}, 0, z+0.04, hexc(0x6a5034), hexc(0x7a5e3c))
		m.SetMat(MatFlat)
		m.Face(hexc(0x5a8aa0), v3(0.12, y0+0.07, z+0.045), v3(S-0.12, y0+0.07, z+0.045), v3(S-0.12, y1-0.07, z+0.045), v3(0.12, y1-0.07, z+0.045))
		m.SetMat(MatLeaf)
		for x := 0.25; x < S-0.15; x += 0.22 {
			for y := y0 + 0.17; y < y1-0.1; y += 0.2 {
				h := 0.1 + 0.03*float64(c.Age)
				g := hexc(0x6aa040)
				if c.Age >= 3 {
					g = hexc(0xc8b040)
				}
				m.Face(g, v3(x-0.025, y, z+0.045), v3(x+0.025, y, z+0.045), v3(x, y+0.01, z+0.045+h))
				m.Face(g.Scale(0.85), v3(x, y-0.025, z+0.045), v3(x, y+0.025, z+0.045), v3(x+0.01, y, z+0.045+h))
			}
		}
	}
	m.SetMat(MatPlank)
	p := v3(S*0.5, S*0.5, 0.2)
	raeTube(m, p, p.Add(v3(0, 0, 0.5)), 0.015, 4, hexc(0x6a4a30))
	raeTube(m, p.Add(v3(0, -0.15, 0.38)), p.Add(v3(0, 0.15, 0.38)), 0.012, 4, hexc(0x6a4a30))
	m.SetMat(MatCloth)
	raeBox(m, WorldFrame().At(p.X, p.Y, p.Z+0.34), 0.04, 0.06, 0.06, c.PC)
	m.SetMat(MatPlaster)
	raeBox(m, WorldFrame().At(p.X, p.Y, p.Z+0.47), 0.05, 0.05, 0.04, hexc(0xd8c8a0))
	m.SetMat(MatPaint)
}

func raePen(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	m.SetMat(MatGround)
	raePlan(m, WorldFrame(), [][2]float64{{0.05, 0.05}, {S - 0.05, 0.05}, {S - 0.05, S - 0.05}, {0.05, S - 0.05}}, 0, 0.04, hexc(0x7a6040), hexc(0x8a7048))
	m.SetMat(MatPlank)
	post := func(x, y float64) {
		raeBox(m, WorldFrame().At(x, y, 0.22), 0.025, 0.025, 0.2, hexc(0x5a3e28))
	}
	for t := 0.15; t <= S-0.15; t += 0.45 {
		post(t, 0.12)
		post(t, S-0.12)
		post(0.12, t)
		post(S-0.12, t)
	}
	for _, z := range []float64{0.18, 0.32} {
		raeBox(m, WorldFrame().At(S/2, 0.12, z), S/2-0.1, 0.012, 0.02, hexc(0x6a4a30))
		raeBox(m, WorldFrame().At(S/2, S-0.12, z), S/2-0.1, 0.012, 0.02, hexc(0x6a4a30))
		raeBox(m, WorldFrame().At(0.12, S/2, z), 0.012, S/2-0.1, 0.02, hexc(0x6a4a30))
	}
	m.SetMat(MatPaint)
	raeHall(m, 1.9, 0.3, 2.8, 1.5, 0.04, 0.6, raeWallC, false)
	raeHallTrim(m, c, 1.9, 0.3, 2.8, 1.5, 0.04, 0.6)
	raeRoof(m, 2.35, 0.9, 0.6, 0.45, 0.6, 0.28, 0.06, raeRoofC)
	m.Face(c.PC, v3(1.898, 0.3, 0.45), v3(1.898, 1.5, 0.45), v3(1.898, 1.5, 0.52), v3(1.898, 0.3, 0.52))
	m.SetMat(MatPlank)
	raeBox(m, WorldFrame().At(1.2, 2.3, 0.1), 0.4, 0.08, 0.06, hexc(0x6a4a30))
	m.SetMat(MatPaint)
}

func raeHarbor(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	raePad(m, c, 0.05, 0.05, S-0.05, S-0.05, 0.08)
	raeHall(m, 0.4, 0.4, 2.0, 2.4, 0.08, 0.95, raeWallC, true)
	raeHallTrim(m, c, 0.4, 0.4, 2.0, 2.4, 0.08, 0.95)
	raeRoof(m, 1.2, 1.4, 0.95, 0.8, 1.0, 0.45, 0.1, raeRoofC)
	raeHall(m, 0.8, 0.9, 1.6, 1.9, 1.2, 1.45, raeWallC, false)
	raeHallTrim(m, c, 0.8, 0.9, 1.6, 1.9, 1.2, 1.45)
	raeRoof(m, 1.2, 1.4, 1.45, 0.4, 0.5, 0.3, 0.08, raeRoofC)
	m.Face(c.PC, v3(2.003, 0.4, 0.78), v3(2.003, 2.4, 0.78), v3(2.003, 2.4, 0.86), v3(2.003, 0.4, 0.86))
	for _, p := range [][2]float64{{3.0, 0.9}, {3.0, 2.6}} {
		f := WorldFrame().At(p[0], p[1], 0.08)
		raePlan(m, f, [][2]float64{{-0.5, -0.29}, {0, -0.58}, {0.5, -0.29}, {0.5, 0.29}, {0, 0.58}, {-0.5, 0.29}}, 0, 0.05, raeSilver, raeSilver)
		m.SetMat(MatFlat)
		m.Glow(c.Glow.Scale(0.7), f.P(-0.35, -0.2, 0.055), f.P(0, -0.4, 0.055), f.P(0.35, -0.2, 0.055), f.P(0.35, 0.2, 0.055), f.P(0, 0.4, 0.055), f.P(-0.35, 0.2, 0.055))
		m.SetMat(MatPaint)
	}
	raeTorii(m, v3(3.6, 1.75, 0.08), 0.55, 0.9, 1)
	for i := 0; i < 3+c.Age; i++ {
		f := WorldFrame().At(0.6+float64(i%3)*0.45, 3.2+float64(i/3)*0.35, 0.08)
		raeHull(m, f, []float64{-0.18, -0.14, 0.14, 0.18}, []float64{0.18, 0.28, 0.28, 0.18}, []float64{0.18, 0.26, 0.26, 0.18}, []float64{0.14, 0.14, 0.14, 0.14}, func(w, h float64) [][2]float64 {
			return raeHex(w, h, 0.3)
		}, ternRGB(i%2 == 0, c.PC, raeSilver))
	}
	raeToro(m, v3(2.2, 0.35, 0.08), 1.1)
	raeToro(m, v3(2.2, 3.65, 0.08), 1.1)
	raeGreeble(m, 2.3, 3.7, 1.55, 1.95, 0.08, 1.6, 6, 117, c.Glow)
}

func raeTorii(m *Mesh, p V3, w, h float64, axis int) {
	q := func(u, z float64) V3 {
		if axis == 1 {
			return p.Add(v3(0, u, z))
		}
		return p.Add(v3(u, 0, z))
	}
	m.SetMat(MatPaint)
	for _, u := range []float64{-w * 0.8, w * 0.8} {
		raeTube(m, q(u, 0), q(u*0.95, h), 0.045, 8, raePillar)
	}
	ax := v3(1, 0, 0)
	if axis == 1 {
		ax = v3(0, 1, 0)
	}
	side := v3(-ax.Y, ax.X, 0)
	raeBox(m, Frame{q(0, h*0.78), ax, side, v3(0, 0, 1)}, w*0.9, 0.035, 0.03, raePillar)
	raeSlab(m, Frame{q(0, h), side, ax, v3(0, 0, 1)}.Yaw(math.Pi/2), [][2]float64{{-w * 1.15, 0.06}, {-w, -0.02}, {w, -0.02}, {w * 1.15, 0.06}, {w * 1.1, 0.1}, {-w * 1.1, 0.1}}, 0.08, hexc(0x24242a))
	raeBox(m, Frame{q(0, h*0.95), ax, side, v3(0, 0, 1)}, w, 0.04, 0.035, raePillar)
}

func raeBunkerBld(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	W := WorldFrame()
	oct := [][2]float64{{0.15, 0.05}, {0.85, 0.05}, {0.95, 0.15}, {0.95, 0.85}, {0.85, 0.95}, {0.15, 0.95}, {0.05, 0.85}, {0.05, 0.15}}
	m.SetMat(MatFerro)
	raePlan(m, W, oct, 0, 0.32, hexc(0x8a8e94), hexc(0x9aa0a6))
	m.SetMat(MatFlat)
	for i := 0; i < 8; i++ {
		a, b := oct[i], oct[(i+1)%8]
		n := v3(b[1]-a[1], -(b[0] - a[0]), 0).Norm()
		mx, my := (a[0]+b[0])/2, (a[1]+b[1])/2
		t := v3(b[0]-a[0], b[1]-a[1], 0).Norm()
		o := v3(mx, my, 0.2).Add(n.Mul(0.003))
		m.Face(raeSeam, o.Sub(t.Mul(0.12)), o.Add(t.Mul(0.12)), o.Add(t.Mul(0.12)).Add(v3(0, 0, 0.05)), o.Sub(t.Mul(0.12)).Add(v3(0, 0, 0.05)))
	}
	m.SetMat(MatPaint)
	in := polyInset(oct, 0.06)
	raePlan(m, W, in, 0.32, 0.42, raeWhite, raeWhite)
	raeBox(m, W.At(0.5, 0.5, 0.33), 0.44, 0.44, 0.02, c.PC)
	raeSun(m, v3(0.5, 0.5, 0.421), v3(0, 0, 1), v3(1, 0, 0), 0.18, 10, raeRed)
	for i := 0; i < 8; i++ {
		a := float64(i)/8*2*math.Pi + math.Pi/8
		m.Stud(v3(0.5+math.Cos(a)*0.36, 0.5+math.Sin(a)*0.36, 0.425), v3(0, 0, 1), 0.02, 0.012, raeSilver)
	}
	raeAntenna(m, v3(0.3, 0.3, 0.42), 0.3, raeRed)
}

func raeDefender(m *Mesh, c *SFBCtx, air bool) {
	m.ZBuf = true
	S := c.S
	cx, cy := S/2, S/2
	k := S * 0.85
	if !air {
		k = 1.0
	}
	W := WorldFrame()
	f := W.At(cx, cy, 0)
	r := 0.42 * k
	raePlan(m, f, [][2]float64{{-r, 0}, {-r * 0.5, -r * 0.87}, {r * 0.5, -r * 0.87}, {r, 0}, {r * 0.5, r * 0.87}, {-r * 0.5, r * 0.87}}, 0, 0.12*k, raePadC, raeSilver)
	m.SetMat(MatMetal)
	m.LatheAxis(v3(cx, cy, 0.12*k), v3(0, 0, 1), 0.3*k, [][2]float64{{0, 0.2 * k}, {1, 0.14 * k}}, 8, raeSteel, true)
	m.SetMat(MatPaint)
	tz := 0.45 * k
	yaw := 0.4
	tf := W.At(cx, cy, tz).Yaw(yaw)
	raeHull(m, tf, []float64{-0.25 * k, -0.18 * k, 0.15 * k, 0.28 * k}, []float64{0.3 * k, 0.4 * k, 0.4 * k, 0.24 * k}, []float64{0.2 * k, 0.26 * k, 0.24 * k, 0.14 * k}, []float64{0, 0, 0, -0.02 * k}, func(w, h float64) [][2]float64 {
		return raeHex(w, h, 0.3)
	}, raeWhite)
	raeBox(m, tf.At(-0.05*k, 0, 0.13*k), 0.12*k, 0.15*k, 0.015*k, c.PC)
	m.SetMat(MatFlat)
	raeEye(m, tf.P(0.282*k, 0, 0), tf.X, 0.04*k, c.Glow)
	m.SetMat(MatPaint)
	pitch := 0.0
	if air {
		pitch = 1.0
	}
	for _, d := range []float64{-1, 1} {
		gf := tf.At(0.02*k, d*0.26*k, 0).Pitch(pitch)
		raeBox(m, gf, 0.12*k, 0.05*k, 0.06*k, raeSilver)
		for i := 0; i < 3; i++ {
			a := float64(i)/3*2*math.Pi + float64(c.Age)*0.3
			o := gf.P(0.1*k, math.Cos(a)*0.025*k, math.Sin(a)*0.025*k)
			raeBarrel(m, o, o.Add(gf.X.Mul(0.32*k)), 0.01*k, raeJoint, false)
		}
		if air {
			pf := tf.At(-0.12*k, d*0.3*k, 0.12*k).Pitch(1.0)
			raeMissilePod(m, pf, 0.1*k, 0.05*k, 0.07*k, 2, 2, raeWhite.Scale(0.9))
			m.SetMat(MatMetal)
			raeTube(m, tf.P(-0.12*k, d*0.18*k, 0.05*k), pf.O, 0.025*k, 6, raeJoint)
			m.SetMat(MatPaint)
		}
	}
	raeRivets(m, tf.P(-0.2*k, -0.2*k, 0.0), tf.P(0.15*k, -0.2*k, 0.0), tf.Y.Mul(-1), 5, 0.014*k)
	raeRivets(m, tf.P(-0.2*k, 0.2*k, 0.0), tf.P(0.15*k, 0.2*k, 0.0), tf.Y, 5, 0.014*k)
	m.SetMat(MatMetal)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		m.Stud(v3(cx+math.Cos(a)*r*0.8, cy+math.Sin(a)*r*0.8, 0.121*k), v3(0, 0, 1), 0.02*k, 0.012*k, raeSilver)
	}
	m.SetMat(MatPaint)
	raeAntenna(m, tf.P(-0.2*k, 0.1*k, 0.13*k), 0.35*k, raeRed)
}

func raeWaveTower(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	cx, cy := S/2, S/2
	raePad(m, c, 0.08, 0.08, S-0.08, S-0.08, 0.08)
	W := WorldFrame()
	H := 2.1 + 0.1*float64(c.Age)
	f := W.At(cx, cy, 0)
	hex := func(r float64) [][2]float64 {
		return [][2]float64{{-r, 0}, {-r * 0.5, -r * 0.87}, {r * 0.5, -r * 0.87}, {r, 0}, {r * 0.5, r * 0.87}, {-r * 0.5, r * 0.87}}
	}
	raePlan(m, f, hex(0.6), 0.08, 0.35, raeWallC, raeSilver)
	m.Face(c.PC, v3(cx+0.601, cy-0.2, 0.2), v3(cx+0.601, cy+0.2, 0.2), v3(cx+0.601, cy+0.2, 0.28), v3(cx+0.601, cy-0.2, 0.28))
	m.LoftF(W.At(cx, cy, 0.35).Pitch(math.Pi/2), []float64{0, H * 0.5, H - 0.35}, [][][2]float64{hex(0.34), hex(0.24), hex(0.2)}, raeWhite, true)
	m.SetMat(MatFlat)
	for k := 0; k < 4; k++ {
		z := 0.6 + float64(k)*0.35
		m.LatheAxis(v3(cx, cy, z), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.32 - 0.03*float64(k)}, {1, 0.32 - 0.03*float64(k)}}, 6, c.Glow.Scale(0.8), false)
	}
	m.SetMat(MatPaint)
	dc := v3(cx+0.1, cy, H+0.1)
	ax := v3(math.Cos(0.3), 0, math.Sin(0.3))
	df := FrameAlong(dc, dc.Add(ax), v3(0, 0, 1))
	m.LatheAxis(dc.Sub(ax.Mul(0.08)), ax, 0.08, [][2]float64{{0, 0.5}, {0.6, 0.52}, {1, 0.48}}, 8, raeWhite, true)
	m.SetMat(MatFlat)
	for i := 0; i < 8; i++ {
		a0 := float64(i)/8*2*math.Pi + math.Pi/8
		a1 := a0 + math.Pi/4
		for _, rr := range []float64{0.42, 0.28} {
			m.Glow(c.Glow, df.P(0.004, math.Cos(a0)*rr, math.Sin(a0)*rr), df.P(0.004, math.Cos(a1)*rr, math.Sin(a1)*rr), df.P(0.004, math.Cos(a1)*(rr-0.035), math.Sin(a1)*(rr-0.035)), df.P(0.004, math.Cos(a0)*(rr-0.035), math.Sin(a0)*(rr-0.035)))
		}
	}
	m.SetMat(MatMetal)
	raeFin(m, df.P(0.02, 0, 0), df.P(0.42, 0, 0), v3(0, 1, 0), 0.1, 0.1, raeSilver)
	raeBox(m, W.At(cx-0.1, cy, H-0.05), 0.2, 0.2, 0.12, raeJoint)
	m.SetMat(MatPaint)
	raeRivets(m, v3(cx-0.55, cy-0.2, 0.3), v3(cx-0.55, cy+0.2, 0.3), v3(-1, 0, 0), 5, 0.016)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		raeTube(m, v3(cx-0.1, cy+d*0.25, 0.35), v3(cx-0.05, cy+d*0.12, H-0.1), 0.03, 6, raeJoint)
	}
	m.SetMat(MatPaint)
}

func raeNanoHive(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	cx, cy := S/2, S/2
	raePad(m, c, 0.05, 0.05, S-0.05, S-0.05, 0.08)
	W := WorldFrame()
	hex := func(r float64) [][2]float64 {
		return [][2]float64{{-r, 0}, {-r * 0.5, -r * 0.87}, {r * 0.5, -r * 0.87}, {r, 0}, {r * 0.5, r * 0.87}, {-r * 0.5, r * 0.87}}
	}
	raePlan(m, W.At(cx, cy, 0), hex(1.3), 0.08, 0.3, raeWallC, raeSilver)
	rs := []float64{1.0, 0.92, 0.7, 0.36}
	zs := []float64{0.3, 0.75, 1.15, 1.4}
	ring := func(i int) []V3 {
		var out []V3
		for k := 0; k < 6; k++ {
			a := float64(k)/6*2*math.Pi + float64(i)*math.Pi/6
			out = append(out, v3(cx+math.Cos(a)*rs[i], cy+math.Sin(a)*rs[i], zs[i]))
		}
		return out
	}
	for i := 0; i < 3; i++ {
		lo, hi := ring(i), ring(i+1)
		for k := 0; k < 6; k++ {
			j := (k + 1) % 6
			col := raeWhite.Scale(0.95 + 0.05*float64((k+i)%2))
			m.Face(col, lo[k], lo[j], hi[k])
			m.Face(col.Scale(0.95), lo[j], hi[j], hi[k])
			m.SetMat(MatFlat)
			n := lo[k].Add(lo[j]).Add(hi[k]).Mul(1.0 / 3).Sub(v3(cx, cy, 0.2)).Norm()
			raeGlowBar(m, lo[j], hi[k], n, 0.02, c.Glow)
			m.SetMat(MatPaint)
		}
	}
	top := ring(3)
	m.Face(raeSilver, top...)
	m.SetMat(MatFlat)
	m.GlowDot(c.Glow, v3(cx, cy, 1.42), 0.12)
	m.SetMat(MatPaint)
	for k := 0; k < 6; k++ {
		a := float64(k) / 6 * 2 * math.Pi
		p := v3(cx+math.Cos(a)*1.18, cy+math.Sin(a)*1.18, 0.3)
		m.SetMat(MatPaint)
		raeBox(m, Frame{p.Add(v3(0, 0, 0.25)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.06, 0.06, 0.25, ternRGB(k == 0, c.PC, raeSilver))
		m.SetMat(MatFlat)
		m.GlowDot(c.Glow, p.Add(v3(0, 0, 0.54)), 0.05)
	}
	m.SetMat(MatPaint)
	raeSun(m, v3(cx+1.301, cy, 0.19), v3(1, 0, 0), v3(0, 0, 1), 0.1, 8, raeRed)
	raeGreeble(m, cx-1.1, cx-0.4, cy-0.4, cy+0.4, 0.3, 1.6, 0, 119, c.Glow)
	for k := 0; k < 6; k++ {
		a := float64(k)/6*2*math.Pi + math.Pi/6
		m.Stud(v3(cx+math.Cos(a)*1.25, cy+math.Sin(a)*1.25, 0.301), v3(0, 0, 1), 0.03, 0.02, raeSilver)
	}
}

func raeDecimator(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	cx, cy := S/2, S/2
	a := float64(c.Age)
	raePad(m, c, 0.05, 0.05, S-0.05, S-0.05, 0.1)
	W := WorldFrame()
	oct := func(r float64) [][2]float64 {
		var out [][2]float64
		for k := 0; k < 8; k++ {
			t := float64(k)/8*2*math.Pi + math.Pi/8
			out = append(out, [2]float64{math.Cos(t) * r, math.Sin(t) * r})
		}
		return out
	}
	raePlan(m, W.At(cx, cy, 0), oct(1.5), 0.1, 0.4, raeWallC, raeSilver)
	H := 2.6 + 0.15*a
	m.LoftF(W.At(cx, cy, 0.4).Pitch(math.Pi/2), []float64{0, 0.6, H - 0.6, H - 0.4}, [][][2]float64{oct(0.6), oct(0.42), oct(0.3), oct(0.38)}, raeWhite, true)
	m.SetMat(MatFlat)
	for k := 0; k < 8; k += 2 {
		t := float64(k)/8*2*math.Pi + math.Pi/8 + math.Pi/8
		n := v3(math.Cos(t), math.Sin(t), 0)
		raeGlowBar(m, v3(cx, cy, 0.5).Add(n.Mul(0.555)), v3(cx, cy, H-0.3).Add(n.Mul(0.28)), n, 0.05, raePsi)
	}
	m.SetMat(MatPaint)
	for k := 0; k < 4; k++ {
		t := float64(k)/4*2*math.Pi + math.Pi/4
		d := v3(math.Cos(t), math.Sin(t), 0)
		b := v3(cx, cy, 0.4).Add(d.Mul(1.25))
		el := v3(cx, cy, H*0.6).Add(d.Mul(1.05))
		tip := v3(cx, cy, H+0.2).Add(d.Mul(0.55))
		m.HDLimb(b, el, d, 0.26, 0.2, 0.2, 0.16, 0.16, 0.12, 0.04, raeSilver)
		m.HDLimb(el, tip, d, 0.18, 0.14, 0.14, 0.11, 0.1, 0.08, 0.03, raeSilver)
		m.SetMat(MatFlat)
		m.GlowDot(raePsi, tip, 0.08)
		m.SetMat(MatPaint)
		raeBox(m, Frame{b.Add(v3(0, 0, 0.05)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}, 0.22, 0.18, 0.08, ternRGB(k == 0, c.PC, raeWhite))
	}
	o := v3(cx, cy, H+0.45)
	r := 0.42
	pts := []V3{o.Add(v3(r, 0, 0)), o.Add(v3(0, r, 0)), o.Add(v3(-r, 0, 0)), o.Add(v3(0, -r, 0))}
	up, dn := o.Add(v3(0, 0, r*1.2)), o.Add(v3(0, 0, -r*1.2))
	m.SetMat(MatFlat)
	for k := 0; k < 4; k++ {
		j := (k + 1) % 4
		m.Glow(raePsi.Scale(1-0.1*float64(k%2)), pts[k], pts[j], up)
		m.Glow(raePsi.Scale(0.85-0.1*float64(k%2)), pts[j], pts[k], dn)
	}
	m.SetMat(MatMetal)
	m.Torus(o, v3(0, 0, 1), 0.62, 0.035, 12, 4, raeSilver)
	m.SetMat(MatPaint)
	for _, p := range [][2]float64{{0.35, 0.35}, {S - 0.35, 0.35}, {0.35, S - 0.35}, {S - 0.35, S - 0.35}} {
		raeBox(m, W.At(p[0], p[1], 0.5), 0.07, 0.07, 0.4, raePillar)
	}
	for k := 0; k < 8; k++ {
		t := float64(k)/8*2*math.Pi + math.Pi/8
		m.Stud(v3(cx+math.Cos(t)*1.35, cy+math.Sin(t)*1.35, 0.401), v3(0, 0, 1), 0.035, 0.02, raeSilver)
	}
	raeGreeble(m, 0.3, 1.0, 1.6, 2.4, 0.1, 1.8, 6, 121, c.Glow)
}

func raePalace(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	W := WorldFrame()
	m.SetMat(MatStone)
	raeSlab(m, W.At(0, S/2, 0), [][2]float64{{0.05, 0}, {S - 0.05, 0}, {S - 0.25, 0.4}, {0.25, 0.4}}, S-0.1, hexc(0x8a8478))
	m.SetMat(MatPaint)
	raeHall(m, 0.6, 0.7, 3.3, 3.3, 0.4, 1.15, raeWallC, true)
	raeHallTrim(m, c, 0.6, 0.7, 3.3, 3.3, 0.4, 1.15)
	raeRoof(m, 1.95, 2.0, 1.15, 1.2, 1.15, 0.45, 0.14, raeRoofC)
	raeHall(m, 1.1, 1.2, 2.8, 2.8, 1.4, 1.9, raeWallC, true)
	raeHallTrim(m, c, 1.1, 1.2, 2.8, 2.8, 1.4, 1.9)
	raeRoof(m, 1.95, 2.0, 1.9, 0.75, 0.7, 0.4, 0.12, raeRoofC)
	raeHall(m, 1.55, 1.65, 2.35, 2.35, 2.12, 2.45, raeWallC, false)
	raeHallTrim(m, c, 1.55, 1.65, 2.35, 2.35, 2.12, 2.45)
	raeRoof(m, 1.95, 2.0, 2.45, 0.4, 0.38, 0.4, 0.1, raeRoofC)
	for _, s := range []float64{-1, 1} {
		raeFin(m, v3(1.95+s*0.12, 2.0, 2.85), v3(1.95+s*0.22, 2.0, 3.05), v3(0, 1, 0), 0.08, 0.05, raeGold)
	}
	for _, y := range []float64{1.4, 2.6} {
		raeBox(m, W.At(3.45, y, 0.75), 0.05, 0.05, 0.36, raePillar)
	}
	raeBox(m, W.At(3.45, 2.0, 1.12), 0.07, 0.72, 0.04, raePillar)
	raeSun(m, v3(3.302, 2.0, 0.85), v3(1, 0, 0), v3(0, 0, 1), 0.22, 16, raeGold)
	m.Face(c.PC, v3(3.302, 0.7, 1.0), v3(3.302, 1.5, 1.0), v3(3.302, 1.5, 1.08), v3(3.302, 0.7, 1.08))
	m.Face(c.PC, v3(3.302, 2.5, 1.0), v3(3.302, 3.3, 1.0), v3(3.302, 3.3, 1.08), v3(3.302, 2.5, 1.08))
	for _, p := range [][2]float64{{0.45, 0.45}, {0.45, 3.55}} {
		raeHall(m, p[0]-0.25, p[1]-0.25, p[0]+0.25, p[1]+0.25, 0.4, 1.3, raeWallC, true)
		raeHallTrim(m, c, p[0]-0.25, p[1]-0.25, p[0]+0.25, p[1]+0.25, 0.4, 1.3)
		raeRoof(m, p[0], p[1], 1.3, 0.25, 0.25, 0.3, 0.08, raeRoofC)
	}
	if c.Age >= 3 {
		raeBanner(m, c, v3(3.7, 0.6, 0.4), 1.2)
		raeBanner(m, c, v3(3.7, 3.4, 0.4), 1.2)
	}
	raeToro(m, v3(3.75, 1.2, 0.4), 1.2)
	raeToro(m, v3(3.75, 2.8, 0.4), 1.2)
	for i := 0; i < 3; i++ {
		m.SetMat(MatStone)
		raePlan(m, WorldFrame(), [][2]float64{{3.65 + float64(i)*0.1, 1.6}, {3.75 + float64(i)*0.1, 1.6}, {3.75 + float64(i)*0.1, 2.4}, {3.65 + float64(i)*0.1, 2.4}}, 0, 0.4-float64(i)*0.13, hexc(0x8a8478), hexc(0x9a9488))
	}
	m.SetMat(MatPaint)
}

func raeKeep(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	S := c.S
	W := WorldFrame()
	cx, cy := S/2, S/2
	raePad(m, c, 0.1, 0.1, S-0.1, S-0.1, 0.12)
	m.SetMat(MatStone)
	m.LoftF(W.At(cx, cy, 0.12).Pitch(math.Pi/2), []float64{0, 0.5, 1.0, 1.3}, [][][2]float64{secOctC(4.6, 4.6, 0.4), secOctC(4.1, 4.1, 0.35), secOctC(3.75, 3.75, 0.3), secOctC(3.65, 3.65, 0.28)}, hexc(0x8a8478), true)
	m.SetMat(MatPaint)
	z := 1.42
	w := 1.55
	for i := 0; i < 5; i++ {
		h := 0.62 - 0.05*float64(i)
		raeHall(m, cx-w, cy-w*0.9, cx+w, cy+w*0.9, z, z+h, raeWallC, true)
		raeHallTrim(m, c, cx-w, cy-w*0.9, cx+w, cy+w*0.9, z, z+h)
		raeRoof(m, cx, cy, z+h, w*0.98, w*0.88, 0.32+0.04*float64(i), 0.16, raeRoofC)
		if i < 4 {
			for _, s := range []float64{-1, 1} {
				p := v3(cx+s*w*1.05, cy, z+h+0.12)
				raeSlab(m, Frame{p, v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.35, 0}, {0.35, 0}, {0, 0.3}}, 0.12, raeRoofC.Scale(1.05))
				m.Face(raeWallC, p.Add(v3(s*0.065, -0.25, 0.02)), p.Add(v3(s*0.065, 0.25, 0.02)), p.Add(v3(s*0.065, 0, 0.22)))
			}
		}
		if i == 1 {
			raeSun(m, v3(cx+w+0.003, cy, z+h*0.45), v3(1, 0, 0), v3(0, 0, 1), 0.25, 16, raeGold)
		}
		z += h + 0.36 + 0.04*float64(i)
		w *= 0.8
	}
	for _, s := range []float64{-1, 1} {
		raeFin(m, v3(cx+s*0.25, cy, z+0.02), v3(cx+s*0.4, cy, z+0.35), v3(0, 1, 0), 0.12, 0.08, raeGold)
	}
	m.Face(c.PC, v3(cx+2.36, cy-1.0, 0.6), v3(cx+2.36, cy+1.0, 0.6), v3(cx+2.34, cy+1.0, 0.75), v3(cx+2.34, cy-1.0, 0.75))
	for _, y := range []float64{0.4, S - 0.4} {
		raeHall(m, 0.4, y-0.06, S-0.4, y+0.06, 0.12, 0.42, raeWallC, false)
		raeRoof(m, S/2, y, 0.42, S/2-0.4, 0.06, 0.06, 0.02, raeRoofC)
	}
	raeTorii(m, v3(S-0.45, cy, 0.12), 0.7, 1.2, 1)
	for _, p := range [][2]float64{{S - 0.9, 0.9}, {S - 0.9, S - 0.9}} {
		raeSakura(m, v3(p[0], p[1], 0.12), 1.5, c.Age)
	}
	for _, p := range [][2]float64{{S - 1.2, cy - 1.4}, {S - 1.2, cy + 1.4}, {S - 0.7, cy - 0.6}, {S - 0.7, cy + 0.6}} {
		raeToro(m, v3(p[0], p[1], 0.12), 1.8)
	}
}

func raeSakura(m *Mesh, p V3, s float64, age int) {
	m.SetMat(MatBark)
	path := []V3{p, p.Add(v3(0.1*s, 0.05*s, 0.35*s)), p.Add(v3(0.05*s, 0.15*s, 0.65*s))}
	m.TubePath(Spline(path, 3), 0.06*s, 0.035*s, 6, hexc(0x4a3028))
	m.SetMat(MatCloth)
	for i := 0; i < 5; i++ {
		a := float64(i) * 2.4
		c := p.Add(v3(math.Cos(a)*0.22*s+0.05*s, math.Sin(a)*0.22*s+0.1*s, (0.7+0.1*float64(i%2))*s))
		r := (0.22 + 0.04*float64(i%3)) * s
		col := hexc(0xf0b0c8).Mix(hexc(0xffe0ea), 0.2*float64(i%3))
		pts := []V3{c.Add(v3(r, 0, 0)), c.Add(v3(0, r, 0)), c.Add(v3(-r, 0, 0)), c.Add(v3(0, -r, 0))}
		up, dn := c.Add(v3(0, 0, r*0.8)), c.Add(v3(0, 0, -r*0.6))
		for k := 0; k < 4; k++ {
			j := (k + 1) % 4
			m.Face(col, pts[k], pts[j], up)
			m.Face(col.Scale(0.85), pts[j], pts[k], dn)
		}
	}
	m.SetMat(MatPaint)
}

func raeKatana(m *Mesh, a, d V3, L, s float64, beam bool) {
	d = d.Norm()
	up := v3(0, 0, 1)
	if math.Abs(d.Z) > 0.9 {
		up = v3(1, 0, 0)
	}
	f := FrameAlong(a, a.Add(d), up)
	m.SetMat(MatCloth)
	raeTube(m, f.P(-0.08*s, 0, 0), f.P(0, 0, 0), 0.011*s, 6, hexc(0x20202a))
	m.SetMat(MatMetal)
	m.LatheAxis(f.P(0, 0, 0), f.X, 0.006*s, [][2]float64{{0, 0.022 * s}, {1, 0.022 * s}}, 8, raeGold, true)
	if L <= 0 {
		m.SetMat(MatPaint)
		return
	}
	pr := [][2]float64{{0.006 * s, -0.008 * s}, {L, -0.002 * s}, {L * 1.03, 0.007 * s}, {L * 0.5, 0.011 * s}, {0.006 * s, 0.009 * s}}
	if beam {
		m.SetMat(MatFlat)
		n0 := len(m.cur.F)
		m.Extrude(f, pr, -0.003*s, 0.003*s, 0, raeGlowC, raeGlowC.Mix(hexc(0xffffff), 0.5))
		for i := n0; i < len(m.cur.F); i++ {
			m.cur.F[i].Glow = true
		}
	} else {
		m.Extrude(f, pr, -0.003*s, 0.003*s, 0.001*s, hexc(0xd8dce4), hexc(0xf0f4f8))
	}
	m.SetMat(MatPaint)
}

var (
	raeJoint = hexc(0x30343e)
	raeUnder = hexc(0x2c3038)
	raeSeam  = hexc(0x1c1e24)
	raeGold  = hexc(0xd8b048)
	raeVisor = hexc(0x40e0ff)
)

func raeBox(m *Mesh, f Frame, hx, hy, hz float64, col RGB) {
	bv := math.Min(hx, math.Min(hy, hz)) * 0.3
	m.BevelBox(f, hx, hy, hz, bv, col, col.Scale(1.04))
}

func raeSlab(m *Mesh, f Frame, prof [][2]float64, w float64, col RGB) {
	m.Extrude(f, prof, -w/2, w/2, math.Min(w*0.3, 0.02), col, col.Scale(1.05))
}

func raePlan(m *Mesh, f Frame, prof [][2]float64, z0, z1 float64, col, top RGB) {
	m.ExtrudeZ(f, prof, z0, z1, math.Min((z1-z0)*0.3, 0.03), col, top)
}

func raeFin(m *Mesh, base, tip, side V3, w, th float64, col RGB) {
	d := tip.Sub(base)
	s := side.Norm()
	u := d.Cross(s).Norm().Mul(w / 2)
	t := s.Mul(th / 2)
	a0, a1 := base.Add(u).Add(t), base.Sub(u).Add(t)
	b0, b1 := base.Add(u).Sub(t), base.Sub(u).Sub(t)
	tp, tn := tip.Add(t.Mul(0.3)), tip.Sub(t.Mul(0.3))
	m.Face(col, a0, a1, tp)
	m.Face(col, b1, b0, tn)
	m.Face(col.Scale(0.9), a0, tp, tn, b0)
	m.Face(col.Scale(0.85), a1, b1, tn, tp)
	m.Face(col.Scale(0.8), a0, b0, b1, a1)
}

func raeTube(m *Mesh, a, b V3, r float64, n int, col RGB) {
	m.LatheAxis(a, b.Sub(a).Norm(), b.Sub(a).Len(), [][2]float64{{0, r}, {1, r}}, n, col, true)
}

func raeBarrel(m *Mesh, a, b V3, r float64, col RGB, muzzle bool) {
	d := b.Sub(a).Norm()
	L := b.Sub(a).Len()
	m.SetMat(MatMetal)
	m.LatheAxis(a, d, L, [][2]float64{{0, r * 1.35}, {0.12, r * 1.35}, {0.14, r}, {0.9, r}, {0.92, r * 1.25}, {1, r * 1.2}}, 8, col, true)
	if muzzle {
		m.SetMat(MatFlat)
		m.LatheAxis(b.Sub(d.Mul(0.002)), d, 0.004, [][2]float64{{0, r * 0.7}, {1, r * 0.7}}, 8, raeSeam, true)
	}
	m.SetMat(MatPaint)
}

func raeSun(m *Mesh, c, nrm, up V3, r float64, n int, col RGB) {
	nrm = nrm.Norm()
	u := up.Sub(nrm.Mul(up.Dot(nrm))).Norm()
	v := nrm.Cross(u).Norm()
	o := c.Add(nrm.Mul(0.002))
	pt := func(a, rr float64) V3 {
		return o.Add(u.Mul(math.Cos(a) * rr)).Add(v.Mul(math.Sin(a) * rr))
	}
	var disc []V3
	for i := 0; i < 10; i++ {
		disc = append(disc, pt(float64(i)/10*2*math.Pi, r*0.36))
	}
	m.Face(col, disc...)
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*2*math.Pi + math.Pi/float64(n)*0.5
		w := math.Pi / float64(n) * 0.5
		m.Face(col, pt(a-w*0.5, r*0.38), pt(a+w*0.5, r*0.38), pt(a+w, r), pt(a-w, r))
	}
}

func raeGlowBar(m *Mesh, a, b, nrm V3, w float64, col RGB) {
	nrm = nrm.Norm()
	d := b.Sub(a).Norm()
	s := nrm.Cross(d).Norm().Mul(w / 2)
	o := nrm.Mul(0.002)
	m.Glow(col, a.Add(o).Sub(s), b.Add(o).Sub(s), b.Add(o).Add(s), a.Add(o).Add(s))
}

func raeSeamLine(m *Mesh, a, b, nrm V3, w float64) {
	m.Groove(a, b, nrm, w, raeSeam)
}

func raeHex(w, h, k float64) [][2]float64 {
	a, b := w/2, h/2
	return [][2]float64{{-a * (1 - k), -b}, {a * (1 - k), -b}, {a, 0}, {a * (1 - k), b}, {-a * (1 - k), b}, {-a, 0}}
}

func raeHull(m *Mesh, f Frame, xs, ws, hs, zs []float64, sec func(w, h float64) [][2]float64, col RGB) {
	secs := make([][][2]float64, len(xs))
	for i := range xs {
		s := sec(ws[i], hs[i])
		out := make([][2]float64, len(s))
		for j, q := range s {
			out[j] = [2]float64{q[0], q[1] + zs[i]}
		}
		secs[i] = out
	}
	m.LoftF(f, xs, secs, col, true)
}

func raeLeg(m *Mesh, hip, knee, ank V3, s float64, armor, joint RGB) {
	fwd := v3(1, 0, 0)
	m.SetMat(MatMetal)
	raeTube(m, hip.Add(v3(0, -s*0.12, 0)), hip.Add(v3(0, s*0.12, 0)), s*0.11, 8, joint)
	m.SetMat(MatPaint)
	m.HDLimb(hip, knee, fwd, s*0.2, s*0.22, s*0.22, s*0.24, s*0.15, s*0.17, s*0.05, armor)
	m.SetMat(MatMetal)
	raeTube(m, knee.Add(v3(0, -s*0.1, 0)), knee.Add(v3(0, s*0.1, 0)), s*0.09, 8, joint)
	m.SetMat(MatPaint)
	sf := m.HDLimb(knee, ank, fwd, s*0.16, s*0.2, s*0.2, s*0.24, s*0.13, s*0.16, s*0.045, armor)
	kp := knee.Add(sf.Z.Mul(s * 0.12))
	raeFin(m, kp.Add(v3(0, 0, -s*0.12)), kp.Add(v3(s*0.12, 0, s*0.14)), v3(0, 1, 0), s*0.2, s*0.06, armor.Scale(1.05))
	ft := WorldFrame().At(ank.X+s*0.08, ank.Y, math.Max(s*0.05, ank.Z-s*0.08))
	raePlan(m, ft, [][2]float64{{-s * 0.18, -s * 0.12}, {s * 0.22, -s * 0.1}, {s * 0.3, 0}, {s * 0.22, s * 0.1}, {-s * 0.18, s * 0.12}}, -s*0.06, s*0.05, joint, armor)
}

func raeEye(m *Mesh, c, nrm V3, r float64, col RGB) {
	nrm = nrm.Norm()
	u := v3(0, 0, 1).Sub(nrm.Mul(nrm.Z)).Norm()
	if u.Len() < 0.1 {
		u = v3(1, 0, 0)
	}
	v := nrm.Cross(u).Norm()
	o := c.Add(nrm.Mul(0.002))
	var pts []V3
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		pts = append(pts, o.Add(u.Mul(math.Cos(a)*r)).Add(v.Mul(math.Sin(a)*r)))
	}
	m.Glow(col, pts...)
}

func raeMissilePod(m *Mesh, f Frame, hx, hy, hz float64, n, k int, col RGB) {
	raeBox(m, f, hx, hy, hz, col)
	m.SetMat(MatFlat)
	for i := 0; i < n; i++ {
		for j := 0; j < k; j++ {
			y := -hy*0.7 + hy*1.4*(float64(i)+0.5)/float64(n)
			z := -hz*0.7 + hz*1.4*(float64(j)+0.5)/float64(k)
			r := math.Min(hy/float64(n), hz/float64(k)) * 0.55
			p := f.P(hx+0.002, y, z)
			m.Face(raeSeam, p.Add(f.Y.Mul(-r)).Add(f.Z.Mul(-r)), p.Add(f.Y.Mul(r)).Add(f.Z.Mul(-r)), p.Add(f.Y.Mul(r)).Add(f.Z.Mul(r)), p.Add(f.Y.Mul(-r)).Add(f.Z.Mul(r)))
		}
	}
	m.SetMat(MatPaint)
}

func raeLerp(a, b V3, t float64) V3 {
	return a.Add(b.Sub(a).Mul(t))
}

func raeVent(m *Mesh, f Frame, hx, hy float64, n int) {
	m.SetMat(MatFlat)
	o := f.Z.Mul(0.002)
	m.Face(raeSeam, f.P(-hx, -hy, 0).Add(o), f.P(hx, -hy, 0).Add(o), f.P(hx, hy, 0).Add(o), f.P(-hx, hy, 0).Add(o))
	m.SetMat(MatMetal)
	for i := 0; i < n; i++ {
		x := -hx + hx*2*(float64(i)+0.5)/float64(n)
		m.BevelBox(Frame{f.P(x, 0, 0.004), f.X, f.Y, f.Z}, hx/float64(n)*0.35, hy*0.95, 0.004, 0.001, raeSteel, raeSilver)
	}
	m.SetMat(MatPaint)
}

func raeAntenna(m *Mesh, p V3, h float64, tip RGB) {
	m.SetMat(MatMetal)
	raeTube(m, p, p.Add(v3(-h*0.15, 0, h)), h*0.012+0.003, 4, raeJoint)
	m.SetMat(MatFlat)
	m.GlowDot(tip, p.Add(v3(-h*0.15, 0, h)), h*0.025+0.006)
	m.SetMat(MatPaint)
}

func raeRivets(m *Mesh, a, b, nrm V3, n int, r float64) {
	m.SetMat(MatMetal)
	for i := 0; i < n; i++ {
		u := (float64(i) + 0.5) / float64(n)
		m.Stud(raeLerp(a, b, u), nrm, r, r*0.6, raeSilver)
	}
	m.SetMat(MatPaint)
}

func raeGreeble(m *Mesh, x0, x1, y0, y1, z, k float64, n, seed int, glow RGB) {
	h := func(i int) float64 {
		return math.Abs(math.Sin(float64(seed*97+i*31) * 1.37))
	}
	for i := 0; i < n; i++ {
		x := x0 + (x1-x0)*h(i*3)
		y := y0 + (y1-y0)*h(i*3+1)
		f := WorldFrame().At(x, y, z)
		switch int(h(i*3+2)*5) % 5 {
		case 0:
			m.SetMat(MatPaint)
			raeBox(m, f.At(0, 0, 0.025*k), 0.06*k, 0.04*k, 0.025*k, raeSilver)
			raeSeamLine(m, f.P(0, -0.04*k, 0.05*k+0.001), f.P(0, 0.04*k, 0.05*k+0.001), v3(0, 0, 1), 0.004*k)
		case 1:
			raeVent(m, f, 0.07*k, 0.05*k, 4)
		case 2:
			m.SetMat(MatMetal)
			for _, d := range []float64{-1, 1} {
				raeTube(m, f.P(-0.08*k, d*0.02*k, 0.015*k), f.P(0.08*k, d*0.02*k, 0.015*k), 0.012*k, 6, raeSteel)
			}
			m.SetMat(MatPaint)
		case 3:
			m.SetMat(MatMetal)
			m.LatheAxis(f.O, v3(0, 0, 1), 0.012*k, [][2]float64{{0, 0.05 * k}, {1, 0.045 * k}}, 8, raeSteel, true)
			m.Stud(f.P(0, 0, 0.012*k), v3(0, 0, 1), 0.012*k, 0.008*k, raeJoint)
			m.SetMat(MatPaint)
		default:
			m.SetMat(MatMetal)
			raeBox(m, f.At(0, 0, 0.02*k), 0.025*k, 0.025*k, 0.02*k, raeJoint)
			m.SetMat(MatFlat)
			m.GlowDot(glow, f.P(0, 0, 0.045*k), 0.012*k)
			m.SetMat(MatPaint)
		}
	}
}

func raeWall(m *Mesh, pc RGB, mask int, fort bool) {
	m.ZBuf = true
	h := 0.75
	if fort {
		h = 1.0
	}
	ctr := v3(0.5, 0.5, 0)
	for _, q := range xgnWallDirs(mask) {
		d, l := q[0], q[1].X
		side := v3(-d.Y, d.X, 0)
		f := Frame{ctr.Add(d.Mul(l / 2)), d, side, v3(0, 0, 1)}
		m.SetMat(MatStone)
		m.Extrude(Frame{f.O, f.Y, f.X, f.Z}, [][2]float64{{-0.17, 0}, {0.17, 0}, {0.14, 0.18}, {-0.14, 0.18}}, -l/2, l/2, 0.015, hexc(0x8a8478), hexc(0x9a9488))
		m.SetMat(MatPaint)
		m.Extrude(Frame{f.O, f.Y, f.X, f.Z}, [][2]float64{{-0.11, 0.18}, {0.11, 0.18}, {0.1, h - 0.08}, {-0.1, h - 0.08}}, -l/2, l/2, 0.01, raeWallC, raeWallC)
		m.SetMat(MatTile)
		m.Extrude(Frame{f.O, f.Y, f.X, f.Z}, [][2]float64{{-0.17, h - 0.1}, {0.17, h - 0.1}, {0.0, h + 0.04}}, -l/2, l/2, 0.005, raeRoofC, raeRoofC)
		m.SetMat(MatPaint)
		for _, s := range []float64{-1, 1} {
			m.Face(pc, f.P(-l/2+0.03, s*0.102, h*0.55), f.P(l/2-0.03, s*0.102, h*0.55), f.P(l/2-0.03, s*0.101, h*0.63), f.P(-l/2+0.03, s*0.101, h*0.63))
		}
	}
	m.SetMat(MatPaint)
	raeBox(m, WorldFrame().At(0.5, 0.5, (h+0.1)/2), 0.15, 0.15, (h+0.1)/2, raeSilver)
	raeRoof(m, 0.5, 0.5, h+0.1, 0.14, 0.14, 0.12, 0.03, raeRoofC)
	m.SetMat(MatFlat)
	for _, a := range []float64{0, math.Pi / 2, math.Pi, -math.Pi / 2} {
		n := v3(math.Cos(a), math.Sin(a), 0)
		raeGlowBar(m, v3(0.5, 0.5, 0.25).Add(n.Mul(0.151)), v3(0.5, 0.5, h-0.05).Add(n.Mul(0.151)), n, 0.02, raeGlowC)
	}
}

func raeGate(m *Mesh, pc RGB, axis int, open, fort bool) {
	m.ZBuf = true
	L := float64(gateLen(BGate))
	h := 1.05
	if fort {
		h = 1.3
	}
	P := func(u, v, z float64) V3 {
		if axis == 1 {
			return v3(v, u, z)
		}
		return v3(u, v, z)
	}
	f := Frame{P(0, 0.5, 0), P(1, 0, 0), P(0, 1, 0), v3(0, 0, 1)}
	m.SetMat(MatPaint)
	for _, u := range []float64{0.35, L - 0.35} {
		raeBox(m, Frame{f.P(u, 0, h/2), f.X, f.Y, f.Z}, 0.3, 0.3, h/2, raeWallC)
		raeBox(m, Frame{f.P(u, 0, 0.1), f.X, f.Y, f.Z}, 0.32, 0.32, 0.1, hexc(0x8a8478))
		c := f.P(u, 0, h)
		raeRoof(m, c.X, c.Y, h, 0.3, 0.3, 0.22, 0.06, raeRoofC)
		m.SetMat(MatFlat)
		m.GlowDot(raeRed, c.Add(v3(0, 0, 0.26)), 0.04)
		m.SetMat(MatPaint)
		for _, s := range []float64{-1, 1} {
			m.Face(pc, f.P(u-0.25, s*0.301, h*0.6), f.P(u+0.25, s*0.301, h*0.6), f.P(u+0.25, s*0.301, h*0.68), f.P(u-0.25, s*0.301, h*0.68))
		}
	}
	raeBox(m, Frame{f.P(L/2, 0, h-0.1), f.X, f.Y, f.Z}, L/2-0.3, 0.2, 0.08, raePillar)
	for _, s := range []float64{-1, 1} {
		raeSun(m, f.P(L/2, s*0.201, h-0.1), f.Y.Mul(s), v3(0, 0, 1), 0.07, 8, raeGold)
	}
	dz := 0.0
	if open {
		dz = h - 0.35
	}
	m.SetMat(MatPaint)
	raeBox(m, Frame{f.P(L/2, 0, dz/2+(h-0.2)/2), f.X, f.Y, f.Z}, L/2-0.66, 0.05, math.Max(0.03, (h-0.2-dz)/2), raeWhite)
	m.SetMat(MatFlat)
	raeGlowBar(m, f.P(0.68, 0.052, 0.05), f.P(L-0.68, 0.052, 0.05), f.Y, 0.02, raeGlowC)
	m.SetMat(MatPaint)
}

func rasPad(m *Mesh, x0, y0, x1, y1, h float64) {
	W := WorldFrame()
	m.SetMat(MatCut)
	m.BevelBox(W.At((x0+x1)/2, (y0+y1)/2, h/2), (x1-x0)/2, (y1-y0)/2, h/2, math.Min(0.025, h*0.5), rasConcDk, rasConc)
	m.SetMat(MatPaint)
}

func rasHall(m *Mesh, x0, y0, x1, y1, z0, z1 float64, wall RGB, brick bool) {
	W := WorldFrame()
	if brick {
		m.SetMat(MatCut)
	} else {
		m.SetMat(MatPaint)
	}
	m.BevelBox(W.At((x0+x1)/2, (y0+y1)/2, (z0+z1)/2), (x1-x0)/2, (y1-y0)/2, (z1-z0)/2, 0.02, wall, wall.Scale(1.05))
	m.SetMat(MatPaint)
	dk := wall.Scale(0.62)
	h := z1 - z0
	m.BevelBox(W.At((x0+x1)/2, (y0+y1)/2, z0+0.05), (x1-x0)/2+0.012, (y1-y0)/2+0.012, 0.05, 0.01, rasConcDk, rasConcDk)
	for x := x0 + 0.3; x < x1-0.15; x += 0.42 {
		m.BevelBox(W.At(x, y1+0.008, (z0+z1)/2+0.02), 0.022, 0.012, h/2-0.01, 0.006, wall.Scale(0.85), wall.Scale(0.85))
	}
	for y := y0 + 0.3; y < y1-0.15; y += 0.42 {
		m.BevelBox(W.At(x1+0.008, y, (z0+z1)/2+0.02), 0.012, 0.022, h/2-0.01, 0.006, wall.Scale(0.85), wall.Scale(0.85))
	}
	if h > 0.35 {
		m.Groove(v3(x1+0.002, y0+0.04, z0+h*0.45), v3(x1+0.002, y1-0.04, z0+h*0.45), v3(1, 0, 0), 0.012, dk.Scale(1.1))
		m.Groove(v3(x0+0.04, y1+0.002, z0+h*0.45), v3(x1-0.04, y1+0.002, z0+h*0.45), v3(0, 1, 0), 0.012, dk.Scale(1.1))
	}
	m.Groove(v3(x1+0.002, y0+0.04, z1-0.06), v3(x1+0.002, y1-0.04, z1-0.06), v3(1, 0, 0), 0.02, dk)
	m.Groove(v3(x0+0.04, y1+0.002, z1-0.06), v3(x1-0.04, y1+0.002, z1-0.06), v3(0, 1, 0), 0.02, dk)
}

func rasGable(m *Mesh, x0, y0, x1, y1, z, rh float64, roof, wall RGB) {
	ym := (y0 + y1) / 2
	o := 0.04
	m.SetMat(MatPaint)
	for _, x := range []float64{x0 + 0.01, x1 - 0.01} {
		m.Face(wall, v3(x, y0, z), v3(x, y1, z), v3(x, ym, z+rh))
		m.Face(wall, v3(x, y1, z), v3(x, y0, z), v3(x, ym, z+rh))
	}
	for _, s := range []float64{-1, 1} {
		ye := ym + s*((y1-y0)/2+o)
		a := v3(x0-o, ye, z-0.02)
		b := v3(x1+o, ye, z-0.02)
		cc := v3(x1+o, ym, z+rh+0.02)
		d := v3(x0-o, ym, z+rh+0.02)
		if s > 0 {
			m.Face(roof, a, b, cc, d)
		} else {
			m.Face(roof, b, a, d, cc)
		}
		m.Face(roof.Scale(0.6), a, b, b.Add(v3(0, 0, -0.04)), a.Add(v3(0, 0, -0.04)))
		n := int((x1 - x0) / 0.16)
		for i := 1; i < n; i++ {
			t := float64(i) / float64(n)
			p0 := lerp3(a, b, t).Add(v3(0, 0, 0.004))
			p1 := lerp3(d, cc, t).Add(v3(0, 0, 0.004))
			m.Tube(p0, p1, 0.006, 3, roof.Scale(0.78))
		}
	}
	m.Tube(v3(x0-o, ym, z+rh+0.025), v3(x1+o, ym, z+rh+0.025), 0.018, 6, roof.Scale(0.7))
}

func rasFlatRoof(m *Mesh, x0, y0, x1, y1, z float64, roof RGB) {
	W := WorldFrame()
	m.SetMat(MatPaint)
	m.BevelBox(W.At((x0+x1)/2, (y0+y1)/2, z+0.012), (x1-x0)/2-0.03, (y1-y0)/2-0.03, 0.012, 0.004, roof, roof)
	xgnRoofRim(m, x0, y0, x1, y1, z, rasConcDk)
}

func rasStack(m *Mesh, p V3, r, h float64, band RGB) {
	m.SetMat(MatCut)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r * 1.18}, {0.06, r}, {1, r * 0.78}}, 8, rasConc, false)
	m.SetMat(MatPaint)
	for i, t := range []float64{0.66, 0.82} {
		col := band
		if i == 1 {
			col = hexc(0xd8d4c8)
		}
		rr := r * (1 - 0.22*t) * 1.02
		m.LatheAxis(p.Add(v3(0, 0, h*t)), v3(0, 0, 1), h*0.08, [][2]float64{{0, rr}, {1, rr * 0.98}}, 8, col, false)
	}
	m.LatheAxis(p.Add(v3(0, 0, h*0.96)), v3(0, 0, 1), h*0.05, [][2]float64{{0, r * 0.8}, {1, r * 0.8}}, 8, hccBlack, true)
}

func rasShutter(m *Mesh, f Frame, hw, h float64, frame RGB) {
	m.SetMat(MatPaint)
	m.BevelBox(f.At(0, 0.018, h/2+0.02), hw+0.05, 0.026, h/2+0.045, 0.01, frame, frame)
	m.SetMat(MatGrate)
	m.BevelBox(f.At(0, 0.034, h/2), hw, 0.012, h/2, 0.004, hexc(0x5c5a54), hexc(0x5c5a54))
	m.SetMat(MatPaint)
	n := int(h / 0.07)
	for i := 1; i < n; i++ {
		z := h * float64(i) / float64(n)
		m.Groove(f.P(-hw, 0.047, z), f.P(hw, 0.047, z), f.Y, 0.008, hexc(0x3e3c38))
	}
	hccHazard(m, f.P(-hw-0.05, 0.046, h+0.01), f.X, f.Z, f.Y, 2*hw+0.1, 0.05, int(hw*12)+4, rasGold, hccBlack)
	m.GlowDot(hexc(0xff4020), f.P(0, 0.06, h+0.1), 0.03)
}

func rasWinRow(m *Mesh, p, u, n V3, k int, sp, w, h float64) {
	u, n = u.Norm(), n.Norm()
	for i := 0; i < k; i++ {
		a := p.Add(u.Mul(float64(i) * sp))
		m.SetMat(MatPaint)
		f := Frame{a.Add(u.Mul(w / 2)).Add(v3(0, 0, h/2)), u, n, v3(0, 0, 1)}
		m.BevelBox(f.At(0, 0.004, 0), w/2+0.018, 0.008, h/2+0.018, 0.004, rasConcDk, rasConcDk)
		m.SetMat(MatFlat)
		o := n.Mul(0.0135)
		m.Glow(rasWin, a.Add(o), a.Add(u.Mul(w)).Add(o), a.Add(u.Mul(w)).Add(v3(0, 0, h)).Add(o), a.Add(v3(0, 0, h)).Add(o))
		m.Face(rasConcDk, a.Add(u.Mul(w/2-0.004)).Add(o.Mul(1.1)), a.Add(u.Mul(w/2+0.004)).Add(o.Mul(1.1)), a.Add(u.Mul(w/2+0.004)).Add(v3(0, 0, h)).Add(o.Mul(1.1)), a.Add(u.Mul(w/2-0.004)).Add(v3(0, 0, h)).Add(o.Mul(1.1)))
	}
	m.SetMat(MatPaint)
}

func rasFlag(m *Mesh, p V3, h float64, pc RGB) {
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), 0.014, 6, rasGun)
	m.Sphere(p.X, p.Y, p.Z+h+0.012, 0.022, 6, rasGold)
	m.SetMat(MatCloth)
	a, b := p.Add(v3(0, 0, h-0.02)), p.Add(v3(0.03, 0.34, h-0.05))
	cc, d := p.Add(v3(0.03, 0.34, h-0.25)), p.Add(v3(0, 0, h-0.22))
	m.Face(pc, a, b, cc, d)
	m.Face(pc.Scale(0.8), b, a, d, cc)
	rasStar(m, lerp3(a, cc, 0.32).Add(v3(0.012, 0, 0)), v3(1, -0.05, 0), v3(0, 0, 1), 0.035, rasGold)
	m.SetMat(MatPaint)
}

func rasEmblem(m *Mesh, p, n V3, r float64, pc RGB) {
	n = n.Norm()
	up := v3(0, 0, 1)
	m.SetMat(MatPaint)
	m.LatheAxis(p, n, 0.02, [][2]float64{{0, r * 1.12}, {1, r}}, 10, rasGold.Scale(0.8), true)
	m.LatheAxis(p.Add(n.Mul(0.012)), n, 0.012, [][2]float64{{0, r * 0.94}, {1, r * 0.94}}, 10, pc, true)
	rasStar(m, p.Add(n.Mul(0.026)), n, up, r*0.75, rasGold)
}

func rasLattice(m *Mesh, a, b V3, w float64, col RGB) {
	m.SetMat(MatMetal)
	hccLattice(m, a, b, w, col)
	m.SetMat(MatPaint)
}

func rasTowerCrane(m *Mesh, p V3, h, yaw, L float64, col RGB) {
	rasLattice(m, p, p.Add(v3(0, 0, h)), 0.12, col)
	top := p.Add(v3(0, 0, h))
	d := v3(math.Cos(yaw), math.Sin(yaw), 0)
	rasLattice(m, top.Sub(d.Mul(L*0.3)), top.Add(d.Mul(L)), 0.09, col)
	m.SetMat(MatPaint)
	W := WorldFrame()
	cw := top.Sub(d.Mul(L * 0.27))
	m.BevelBox(W.At(cw.X, cw.Y, cw.Z-0.06).Yaw(yaw), 0.08, 0.07, 0.06, 0.012, rasConcDk, rasConcDk)
	m.BevelBox(W.At(top.X, top.Y, top.Z-0.03).Yaw(yaw), 0.07, 0.06, 0.055, 0.012, rasRedP, rasRedP)
	m.SetMat(MatGlass)
	m.BevelBox(W.At(top.X, top.Y, top.Z-0.03).Yaw(yaw).At(0.062, 0, 0.01), 0.012, 0.045, 0.03, 0.004, rasGlass, rasGlass)
	m.SetMat(MatMetal)
	tip := top.Add(d.Mul(L * 0.85))
	m.Tube(tip, tip.Add(v3(0, 0, -h*0.55)), 0.005, 3, rasGun)
	m.BevelBox(W.At(tip.X, tip.Y, tip.Z-h*0.55-0.03), 0.03, 0.03, 0.03, 0.008, rasGold, rasGold)
	m.Tube(top.Add(v3(0, 0, 0.0)), top.Add(v3(0, 0, 0.28)), 0.012, 4, col)
	m.Tube(top.Add(v3(0, 0, 0.28)), top.Add(d.Mul(L*0.9)), 0.004, 3, rasGun)
	m.Tube(top.Add(v3(0, 0, 0.28)), cw, 0.004, 3, rasGun)
	m.GlowDot(hexc(0xff3020), top.Add(v3(0, 0, 0.3)), 0.022)
	m.SetMat(MatPaint)
}

func rasTankV(m *Mesh, p V3, r, h float64, body, band RGB) {
	m.SetMat(MatPaint)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r * 1.03}, {0.04, r}, {0.86, r}, {0.95, r * 0.82}, {1, r * 0.45}}, 8, body, true)
	m.LatheAxis(p.Add(v3(0, 0, h*0.6)), v3(0, 0, 1), h*0.07, [][2]float64{{0, r * 1.02}, {1, r * 1.02}}, 8, band, false)
	for k := 0; k < 8; k++ {
		a := float64(k)*math.Pi/4 + math.Pi/8
		m.Tube(p.Add(v3(math.Cos(a)*r*1.0, math.Sin(a)*r*1.0, 0.02)), p.Add(v3(math.Cos(a)*r*1.0, math.Sin(a)*r*1.0, h*0.86)), 0.008, 3, body.Scale(0.75))
	}
}

func rasSandbags(m *Mesh, pts []V3, k int) {
	m.SetMat(MatCloth)
	col := hexc(0x8a7c58)
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		l := b.Sub(a).Len()
		n := int(l/0.11) + 1
		f := FrameAlong(a, b, v3(0, 0, 1))
		for r := 0; r < k; r++ {
			off := 0.0
			if r%2 == 1 {
				off = 0.5
			}
			for j := 0; j < n; j++ {
				t := (float64(j) + off) / float64(n)
				if t > 1 {
					continue
				}
				q := lerp3(a, b, t)
				cc := col.Scale(0.92 + 0.08*float64((i+j+r)%3))
				m.BevelBox(Frame{q.Add(v3(0, 0, 0.03+float64(r)*0.05)), f.X, f.Y, f.Z}, 0.055, 0.04, 0.026, 0.018, cc, cc.Scale(1.05))
			}
		}
	}
	m.SetMat(MatPaint)
}

func rasPipeRun(m *Mesh, pts []V3, r float64, col RGB) {
	xgnPipe(m, pts, r, col)
}

func rasLoudspeaker(m *Mesh, p V3, h float64) {
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), 0.01, 4, rasGun)
	for _, a := range []float64{0.3, 1.9} {
		d := v3(math.Cos(a), math.Sin(a), -0.2).Norm()
		q := p.Add(v3(0, 0, h-0.02))
		m.LatheAxis(q, d, 0.08, [][2]float64{{0, 0.012}, {1, 0.04}}, 6, rasSteelLt, false)
	}
	m.SetMat(MatPaint)
}

func rasKremlinTower(m *Mesh, p V3, h, r float64) {
	brick := hexc(0x9a3a2a)
	m.SetMat(MatCut)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r * 1.08}, {0.08, r}, {1, r * 0.92}}, 8, brick, true)
	m.SetMat(MatPaint)
	for _, t := range []float64{0.45, 0.98} {
		m.LatheAxis(p.Add(v3(0, 0, h*t)), v3(0, 0, 1), h*0.05, [][2]float64{{0, r * 0.96}, {1, r * 0.96}}, 8, hexc(0xe8e0d0), false)
	}
	m.SetMat(MatFlat)
	for k := 0; k < 4; k++ {
		an := float64(k)*math.Pi/2 + math.Pi/8
		q := p.Add(v3(math.Cos(an)*r*0.95, math.Sin(an)*r*0.95, h*0.65))
		t := v3(-math.Sin(an), math.Cos(an), 0)
		m.Glow(rasWin.Scale(0.85), q.Sub(t.Mul(r*0.18)), q.Add(t.Mul(r*0.18)), q.Add(t.Mul(r*0.18)).Add(v3(0, 0, h*0.15)), q.Sub(t.Mul(r*0.18)).Add(v3(0, 0, h*0.15)))
	}
	m.SetMat(MatPaint)
	m.LatheAxis(p.Add(v3(0, 0, h)), v3(0, 0, 1), h*0.9, [][2]float64{{0, r * 1.0}, {0.15, r * 0.85}, {1, 0.01}}, 8, hexc(0x3a6a4a), true)
	sp := p.Add(v3(0, 0, h*1.9+r*0.3))
	rasStar(m, sp, v3(1, 0, 0), v3(0, 0, 1), r*0.55, hexc(0xff3020))
	rasStar(m, sp, v3(0, 1, 0), v3(0, 0, 1), r*0.55, hexc(0xff3020))
	m.GlowDot(hexc(0xff4030), sp, r*0.25)
}

var rasBldFns = map[BKind]func(m *Mesh, c *SFBCtx){}

func rasConYard(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.06*a
	pc := c.PC
	rasPad(m, 0.05, 0.05, 3.95, 3.95, 0.07)
	h1 := 0.95 * g
	rasHall(m, 0.3, 0.35, 2.5, 3.65, 0.07, h1, rasBrick, true)
	rasGable(m, 0.3, 0.35, 2.5, 3.65, h1, 0.45*g, pc, rasBrick.Scale(0.9))
	rasWinRow(m, v3(0.45, 3.658, h1*0.45), v3(1, 0, 0), v3(0, 1, 0), 4, 0.5, 0.22, 0.2)
	rasEmblem(m, v3(2.512, 2.0, h1*0.6), v3(1, 0, 0), 0.22, pc)
	h2 := 0.6 * g
	rasHall(m, 2.5, 0.8, 3.7, 3.2, 0.07, h2, rasConc, false)
	rasFlatRoof(m, 2.5, 0.8, 3.7, 3.2, h2, rasSteelDk)
	rasShutter(m, Frame{v3(3.7, 2.0, 0.07), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.62, h2*0.72, rasSteel)
	m.BevelBox(WorldFrame().At(3.705, 2.0, h2-0.06), 0.008, 1.18, 0.04, 0.004, pc, pc)
	m.BevelBox(WorldFrame().At(3.1, 3.205, h2-0.06), 0.6, 0.008, 0.04, 0.004, pc, pc)
	hccHazard(m, v3(3.75, 1.25, 0.072), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1), 1.5, 0.16, 10, rasGold, hccBlack)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(1.4, 1.2, h1+0.05), v3(0, 0, 1), 0.12, [][2]float64{{0, 0.3}, {1, 0.26}}, 8, rasSteelDk, true)
	rasTowerCrane(m, v3(1.4, 1.2, h1+0.17), 0.9*g, 0.5+0.3*a, 2.0, hexc(0xc89a30))
	rasStack(m, v3(0.6, 3.2, h1), 0.13, 0.9*g, pc)
	if c.Age >= 2 {
		rasStack(m, v3(0.6, 2.75, h1), 0.11, 0.75*g, pc)
	}
	if c.Age >= 3 {
		xgnDish(m, v3(3.3, 1.1, h2+0.12), v3(0.5, -0.3, 0.8), 0.22, rasSteelLt)
		m.SetMat(MatMetal)
		m.Tube(v3(3.3, 1.1, h2), v3(3.3, 1.1, h2+0.12), 0.02, 6, rasGun)
	}
	for i := 0; i < 3; i++ {
		xgnCrate(m, v3(3.55-float64(i)*0.22, 3.6, 0.07), 0.07, 0.2*float64(i), hexc(0x5a5a40))
	}
	rasFlag(m, v3(3.6, 0.45, 0.07), 0.9*g, pc)
	rasLight(m, v3(3.71, 0.85, h2*0.8), 0.025, rasWin)
	rasKremlinTower(m, v3(3.5, 3.5, 0.07), 0.75*g, 0.2)
	xgnVent(m, v3(2.9, 1.3, h2), 0.12, 0.1)
	xgnVent(m, v3(3.3, 2.6, h2), 0.1, 0.12)
	rasTankV(m, v3(2.75, 2.6, h2), 0.13, 0.26, rasConc, pc)
}

func rasReactor(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	pc := c.PC
	W := WorldFrame()
	rasPad(m, 0.04, 0.04, 1.96, 1.96, 0.06)
	if c.K == BRANuclear {
		m.SetMat(MatCut)
		prof := [][2]float64{{0, 0.42}, {0.25, 0.32}, {0.7, 0.27}, {0.88, 0.29}, {1, 0.31}}
		m.LatheAxis(v3(0.6, 1.35, 0.06), v3(0, 0, 1), 1.35, prof, 12, hexc(0xb0aca0), false)
		m.SetMat(MatFlat)
		m.LatheAxis(v3(0.6, 1.35, 1.38), v3(0, 0, 1), 0.01, [][2]float64{{0, 0.3}, {1, 0.3}}, 12, hexc(0x2a2a28), true)
		m.SetMat(MatPaint)
		m.LatheAxis(v3(0.6, 1.35, 1.16), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.287}, {1, 0.297}}, 12, pc, false)
		rasHall(m, 0.9, 0.2, 1.85, 1.0, 0.06, 0.42, rasConc, false)
		m.SetMat(MatPaint)
		m.LatheAxis(v3(1.35, 0.6, 0.42), v3(0, 0, 1), 0.45, [][2]float64{{0, 0.38}, {0.35, 0.35}, {0.7, 0.24}, {1, 0.02}}, 8, rasSteelLt, true)
		m.LatheAxis(v3(1.35, 0.6, 0.42), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.39}, {1, 0.38}}, 8, pc, false)
		rasStack(m, v3(1.6, 1.55, 0.06), 0.08, 1.1, pc)
		p := v3(1.852, 0.6, 0.26)
		m.LatheAxis(p, v3(1, 0, 0), 0.01, [][2]float64{{0, 0.1}, {1, 0.1}}, 10, rasGold, true)
		for k := 0; k < 3; k++ {
			an := float64(k)*2*math.Pi/3 + math.Pi/2
			q := p.Add(v3(0.012, 0, 0))
			m.Face(hccBlack, q.Add(v3(0, math.Cos(an-0.45)*0.085, math.Sin(an-0.45)*0.085)), q.Add(v3(0, math.Cos(an)*0.02, math.Sin(an)*0.02)), q.Add(v3(0, math.Cos(an+0.45)*0.085, math.Sin(an+0.45)*0.085)))
		}
		rasPipeRun(m, []V3{v3(0.9, 0.9, 0.2), v3(0.8, 1.1, 0.2), v3(0.8, 1.1, 0.12)}, 0.04, rasSteel)
		rasHall(m, 1.15, 1.15, 1.9, 1.85, 0.06, 0.38, rasBrick, true)
		rasFlatRoof(m, 1.15, 1.15, 1.9, 1.85, 0.38, rasRoof)
		rasWinRow(m, v3(1.903, 1.25, 0.2), v3(0, 1, 0), v3(1, 0, 0), 3, 0.2, 0.12, 0.1)
		xgnVent(m, v3(1.5, 1.5, 0.38), 0.1, 0.12)
		for _, y := range []float64{0.25, 0.75} {
			m.BevelBox(W.At(1.9, y-0.05, 0.14), 0.05, 0.08, 0.08, 0.015, rasSteel, rasSteelLt)
			m.SetMat(MatCeramic)
			m.LatheAxis(v3(1.9, y-0.05, 0.22), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.02}, {0.4, 0.028}, {1, 0.01}}, 6, hexc(0xc87850), true)
			m.SetMat(MatPaint)
		}
		rasRadSign(m, v3(1.903, 1.6, 0.25), v3(1, 0, 0), 0.06)
		m.SetMat(MatFlat)
		for i := 0; i < 3; i++ {
			q := v3(0.6+0.05*float64(i), 1.35, 1.45+0.12*float64(i))
			m.GlowDot(hexc(0xe8ecf0), q, 0.1+0.04*float64(i))
		}
		m.SetMat(MatPaint)
		rasStar(m, v3(1.35, 0.6, 0.9), v3(1, 0, 0.4), v3(0, 0, 1), 0.08, rasGold)
		return
	}
	m.SetMat(MatCut)
	m.LatheAxis(v3(1.0, 1.0, 0.06), v3(0, 0, 1), 0.55, [][2]float64{{0, 0.74}, {0.1, 0.7}, {0.85, 0.66}, {1, 0.6}}, 8, rasConc, true)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(1.0, 1.0, 0.44), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.672}, {1, 0.66}}, 8, pc, false)
	for k := 0; k < 4; k++ {
		an := float64(k)*math.Pi/2 + math.Pi/4
		f := W.At(1.0+math.Cos(an)*0.7, 1.0+math.Sin(an)*0.7, 0.3).Yaw(an)
		m.BevelBox(f, 0.1, 0.07, 0.24, 0.02, rasConcDk, rasConcDk)
	}
	m.LatheAxis(v3(1.0, 1.0, 0.61), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.6}, {1, 0.45}}, 8, rasSteelDk, true)
	for k := 0; k < 4; k++ {
		an := float64(k)*math.Pi/2 + math.Pi/4
		q := v3(1.0+math.Cos(an)*0.7, 1.0+math.Sin(an)*0.7, 0.54)
		rasArcCoil(m, q, 0.28, 0.05, 2, false)
		m.SetMat(MatFlat)
		n0 := len(m.cur.F)
		top := q.Add(v3(0, 0, 0.3))
		mid := lerp3(top, v3(1.0, 1.0, 1.35), 0.5).Add(v3(0.03*math.Sin(an*3), 0.03*math.Cos(an*2), 0.05))
		for _, seg := range [][2]V3{{top, mid}, {mid, v3(1.0, 1.0, 1.35)}} {
			m.Tube(seg[0], seg[1], 0.006, 3, rasArcB)
		}
		hccGlowFrom(m, n0)
		m.SetMat(MatPaint)
	}
	rasArcCoil(m, v3(1.0, 1.0, 0.69), 0.85, 0.16, 5, true)
	for _, q := range [][2]float64{{0.55, 0.6}, {1.45, 1.4}} {
		rasArcCoil(m, v3(q[0], q[1], 0.06), 0.62, 0.08, 3, false)
	}
	rasShutter(m, Frame{v3(1.62, 1.0, 0.06), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.16, 0.28, rasSteel)
	rasEmblem(m, v3(1.0, 1.68, 0.3), v3(0, 1, 0), 0.1, pc)
	for _, y := range []float64{0.25, 1.75} {
		m.BevelBox(W.At(1.75, y, 0.17), 0.1, 0.1, 0.11, 0.02, rasSteel, rasSteel.Scale(1.1))
		m.SetMat(MatCeramic)
		m.LatheAxis(v3(1.75, y, 0.28), v3(0, 0, 1), 0.1, [][2]float64{{0, 0.025}, {0.3, 0.035}, {0.6, 0.025}, {1, 0.012}}, 6, hexc(0xc87850), true)
		m.SetMat(MatPaint)
		m.Tube(v3(1.75, y, 0.38), v3(1.0, 1.0, 0.62), 0.005, 3, hccBlack)
	}
	m.GlowDot(rasArcB, v3(1.0, 1.0, 1.6), 0.08)
}

func rasBarracks(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.06*a
	pc := c.PC
	W := WorldFrame()
	rasPad(m, 0.05, 0.05, 2.95, 2.95, 0.06)
	h := 0.62 * g
	rasHall(m, 0.3, 0.35, 2.2, 2.65, 0.06, h, rasConc, false)
	rasGable(m, 0.3, 0.35, 2.2, 2.65, h, 0.36*g, pc, rasConc.Scale(0.92))
	rasWinRow(m, v3(0.45, 2.658, h*0.42), v3(1, 0, 0), v3(0, 1, 0), 4, 0.42, 0.18, 0.16)
	rasHall(m, 2.2, 1.05, 2.6, 1.95, 0.06, h*0.85, rasBrick, true)
	rasFlatRoof(m, 2.2, 1.05, 2.6, 1.95, h*0.85, rasRoof)
	m.SetMat(MatFlat)
	m.Face(hexc(0x1c1a18), v3(2.605, 1.28, 0.08), v3(2.605, 1.72, 0.08), v3(2.605, 1.72, h*0.62), v3(2.605, 1.28, h*0.62))
	m.SetMat(MatPaint)
	m.BevelBox(W.At(2.61, 1.5, h*0.66), 0.012, 0.26, 0.02, 0.005, pc, pc)
	rasStar(m, v3(2.21, 1.5, h+0.06), v3(1, 0, 0), v3(0, 0, 1), 0.14, rasGold)
	rasSandbags(m, []V3{v3(2.75, 0.3, 0.06), v3(2.85, 0.95, 0.06)}, 2)
	rasSandbags(m, []V3{v3(2.85, 2.05, 0.06), v3(2.75, 2.7, 0.06)}, 2)
	rasSandbags(m, []V3{v3(0.4, 2.85, 0.06), v3(1.8, 2.85, 0.06)}, 2)
	rasLoudspeaker(m, v3(2.65, 0.4, 0.06), 0.7*g)
	rasFlag(m, v3(2.7, 2.75, 0.06), 1.15*g, pc)
	if c.Age >= 2 {
		p := v3(0.55, 0.55, 0.06)
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.SetMat(MatMetal)
			m.Tube(p.Add(v3(d[0]*0.12, d[1]*0.12, 0)), p.Add(v3(d[0]*0.08, d[1]*0.08, 0.95)), 0.014, 4, rasSteelDk)
		}
		m.SetMat(MatPaint)
		m.BevelBox(W.At(p.X, p.Y, 1.05), 0.14, 0.14, 0.1, 0.02, rasSteel, pc)
		m.GlowDot(rasWin, v3(p.X+0.15, p.Y, 1.05), 0.03)
	}
}

func rasRefinery(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.07*a
	pc := c.PC
	W := WorldFrame()
	rasPad(m, 0.04, 0.04, 1.96, 1.96, 0.06)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(0.62, 1.2, 0.06), v3(0, 0, 1), 0.9*g, [][2]float64{{0, 0.5}, {0.08, 0.46}, {0.7, 0.42}, {0.78, 0.44}, {0.82, 0.36}, {1, 0.08}}, 8, rasRedP.Scale(0.9), true)
	m.LatheAxis(v3(0.62, 1.2, 0.06+0.55*g), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.445}, {1, 0.44}}, 8, pc, false)
	m.SetMat(MatFlat)
	for k := 0; k < 3; k++ {
		an := -0.3 + float64(k)*0.55
		p := v3(0.62+math.Cos(an)*0.435, 1.2+math.Sin(an)*0.435, 0.32*g)
		n := v3(math.Cos(an), math.Sin(an), 0)
		t := v3(-math.Sin(an), math.Cos(an), 0)
		m.Glow(hexc(0xffa040), p.Sub(t.Mul(0.05)).Add(n.Mul(0.01)), p.Add(t.Mul(0.05)).Add(n.Mul(0.01)), p.Add(t.Mul(0.05)).Add(v3(0, 0, 0.16)).Add(n.Mul(0.01)), p.Sub(t.Mul(0.05)).Add(v3(0, 0, 0.16)).Add(n.Mul(0.01)))
	}
	m.SetMat(MatPaint)
	rasHall(m, 0.2, 0.15, 1.0, 0.65, 0.06, 0.42*g, rasBrick, true)
	rasFlatRoof(m, 0.2, 0.15, 1.0, 0.65, 0.42*g, rasSteelDk)
	rasWinRow(m, v3(1.003, 0.22, 0.2), v3(0, 1, 0), v3(1, 0, 0), 2, 0.22, 0.14, 0.12)
	m.SetMat(MatPaint)
	m.Extrude(Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{1.1, 0.06}, {1.94, 0.06}, {1.94, 0.12}, {1.35, 0.22}, {1.1, 0.22}}, 0.75, 1.8, 0.015, rasConcDk, rasSteelDk)
	m.SetMat(MatGrate)
	m.Face(hexc(0x4a4842), v3(1.14, 0.9, 0.224), v3(1.34, 0.9, 0.224), v3(1.34, 1.65, 0.224), v3(1.14, 1.65, 0.224))
	m.SetMat(MatPaint)
	hccHazard(m, v3(1.36, 0.76, 0.225), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1), 1.02, 0.05, 8, rasGold, hccBlack)
	m.SetMat(MatMetal)
	f := FrameAlong(v3(1.2, 1.25, 0.24), v3(0.95, 1.2, 0.7*g), v3(0, 0, 1))
	m.BevelBox(Frame{lerp3(v3(1.2, 1.25, 0.24), v3(0.95, 1.2, 0.7*g), 0.5), f.X, f.Y, f.Z}, v3(1.2, 1.25, 0.24).Sub(v3(0.95, 1.2, 0.7*g)).Len()/2, 0.07, 0.04, 0.01, rasSteel, rasSteelLt)
	m.SetMat(MatPaint)
	rasStack(m, v3(0.3, 1.75, 0.06), 0.07, 1.0*g, pc)
	m.SetMat(MatCrystal)
	for i := 0; i < 4; i++ {
		p := v3(1.65+0.08*float64(i%2), 0.3+0.1*float64(i), 0.06)
		m.LatheAxis(p, v3(0, 0, 1), 0.09, [][2]float64{{0, 0.07}, {1, 0.01}}, 5, hexc(0xc8a030), true)
	}
	m.SetMat(MatPaint)
	rasEmblem(m, v3(0.62, 1.72, 0.32*g), v3(0, 1, 0), 0.09, pc)
	_ = W
}

func rasFactory(m *Mesh, c *SFBCtx, heavy bool) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.05*a
	pc := c.PC
	W := WorldFrame()
	S := c.S
	rasPad(m, 0.05, 0.05, S-0.05, S-0.05, 0.07)
	x0, x1 := 0.25, S-0.35
	y0, y1 := 0.25, S*0.68
	hw := (y1 - y0) / 2
	ym := (y0 + y1) / 2
	exu := 0.45 * g
	rh := hw * 0.85 * g
	var prof [][2]float64
	for k := 0; k <= 6; k++ {
		an := math.Pi * float64(k) / 6
		prof = append(prof, [2]float64{ym + math.Cos(an)*hw, exu + math.Sin(an)*rh})
	}
	prof = append(prof, [2]float64{y0, 0.07}, [2]float64{y1, 0.07})
	ring := append([][2]float64{{y1, 0.07}}, prof[:7]...)
	ring = append(ring, [2]float64{y0, 0.07})
	f := Frame{v3(x1, 0, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	m.SetMat(MatPaint)
	m.Extrude(f, ring, 0, x1-x0, 0.02, rasSteel, rasConc)
	n := int((x1 - x0) / 0.2)
	for i := 0; i <= n; i++ {
		x := x1 - (x1-x0)*float64(i)/float64(n)
		for k := 0; k < 6; k++ {
			p0, p1 := prof[k], prof[k+1]
			grow := 1.012
			q0 := v3(x, ym+(p0[0]-ym)*grow, exu+(p0[1]-exu)*grow+0.004)
			q1 := v3(x, ym+(p1[0]-ym)*grow, exu+(p1[1]-exu)*grow+0.004)
			m.Tube(q0, q1, 0.01, 3, rasSteelDk)
		}
	}
	for k := 1; k < 5; k++ {
		p0, p1 := prof[k], prof[k+1]
		col := pc
		if k == 1 || k == 4 {
			col = rasSteel.Scale(1.08)
		}
		gr := 1.008
		a0 := v3(x1-0.02, ym+(p0[0]-ym)*gr, exu+(p0[1]-exu)*gr)
		a1 := v3(x0+0.02, ym+(p0[0]-ym)*gr, exu+(p0[1]-exu)*gr)
		b0 := v3(x1-0.02, ym+(p1[0]-ym)*gr, exu+(p1[1]-exu)*gr)
		b1 := v3(x0+0.02, ym+(p1[0]-ym)*gr, exu+(p1[1]-exu)*gr)
		m.Face(col, a0, b0, b1, a1)
	}
	dh := 0.55 * g
	if heavy {
		dh = 0.7 * g
	}
	rasShutter(m, Frame{v3(x1, ym, 0.07), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, hw*0.7, dh, rasSteelDk)
	rasStar(m, v3(x1+0.03, ym, dh+0.32*g), v3(1, 0, 0), v3(0, 0, 1), 0.16, rasGold)
	hccHazard(m, v3(x1+0.05, y0+0.1, 0.072), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1), 2*hw-0.2, 0.18, 12, rasGold, hccBlack)
	rasHall(m, x0+0.2, y1, x1-0.3, S-0.25, 0.07, 0.5*g, rasBrick, true)
	rasFlatRoof(m, x0+0.2, y1, x1-0.3, S-0.25, 0.5*g, rasSteelDk)
	rasWinRow(m, v3(x0+0.35, S-0.247, 0.26*g), v3(1, 0, 0), v3(0, 1, 0), int((x1-x0-0.6)/0.36), 0.36, 0.16, 0.14)
	rasStack(m, v3(x0+0.45, (y1+S-0.25)/2, 0.5*g), 0.09, 0.85*g, pc)
	rasStack(m, v3(x0+0.85, (y1+S-0.25)/2, 0.5*g), 0.08, 0.7*g, pc)
	if heavy {
		for _, y := range []float64{y0 - 0.12, y1 + 0.06} {
			rasLattice(m, v3(S-0.18, y, 0.07), v3(S-0.18, y, 1.25*g), 0.08, hexc(0xc89a30))
		}
		rasLattice(m, v3(S-0.18, y0-0.12, 1.25*g), v3(S-0.18, y1+0.06, 1.25*g), 0.08, hexc(0xc89a30))
		m.SetMat(MatMetal)
		m.Tube(v3(S-0.18, ym+0.3, 1.2*g), v3(S-0.18, ym+0.3, 0.75*g), 0.006, 3, rasGun)
		m.BevelBox(W.At(S-0.18, ym+0.3, 0.72*g), 0.04, 0.04, 0.04, 0.01, rasGold, rasGold)
		m.SetMat(MatPaint)
	}
	if c.Age >= 2 {
		for i := 0; i < 2; i++ {
			xgnVent(m, v3(x0+0.6+float64(i)*0.7, ym, exu+rh-0.01), 0.1, 0.12)
		}
	}
	rasLight(m, v3(x1+0.02, y0+0.05, dh+0.1), 0.025, rasWin)
	rasLight(m, v3(x1+0.02, y1-0.05, dh+0.1), 0.025, rasWin)
}

func rasSentry(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	pc := c.PC
	m.SetMat(MatCut)
	m.LatheAxis(v3(0.5, 0.5, 0), v3(0, 0, 1), 0.22, [][2]float64{{0, 0.46}, {0.6, 0.42}, {1, 0.36}}, 8, rasConc, true)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(0.5, 0.5, 0.22), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.25}, {1, 0.24}}, 8, rasSteelDk, true)
	f := WorldFrame().At(0.5, 0.5, 0.38)
	m.LoftF(f.At(-0.2, 0, 0), []float64{0, 0.08, 0.3, 0.38}, [][][2]float64{secOctC(0.26, 0.18, 0.06), secOctC(0.34, 0.24, 0.08), secOctC(0.32, 0.22, 0.08), secOctC(0.22, 0.14, 0.05)}, pc, true)
	m.BevelBox(f.At(-0.02, 0, 0.12), 0.12, 0.1, 0.02, 0.01, rasSteel, rasSteel)
	for _, y := range []float64{-0.05, 0.05} {
		b := rasBarrel(m, f.P(0.16, y, 0.0), v3(1, 0, 0), 0.32, 0.018, rasGun, false)
		m.SetMat(MatMetal)
		m.Tube(b.Sub(v3(0.08, 0, 0)), b, 0.026, 6, rasGun)
		m.SetMat(MatPaint)
	}
	rasStar(m, f.P(0.02, 0.124, 0.0), v3(0, 1, 0), v3(0, 0, 1), 0.06, rasGold)
	rasSandbags(m, []V3{v3(0.92, 0.15, 0.0), v3(0.95, 0.85, 0.0)}, 1)
}

func rasCoilDef(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	pc := c.PC
	W := WorldFrame()
	rasPad(m, 0.12, 0.12, 1.88, 1.88, 0.05)
	m.SetMat(MatCut)
	m.LatheAxis(v3(1, 1, 0.05), v3(0, 0, 1), 0.2, [][2]float64{{0, 0.62}, {1, 0.5}}, 8, rasConcDk, true)
	m.SetMat(MatPaint)
	for k := 0; k < 4; k++ {
		an := float64(k)*math.Pi/2 + math.Pi/4
		a := v3(1+math.Cos(an)*0.62, 1+math.Sin(an)*0.62, 0.05)
		b := v3(1+math.Cos(an)*0.16, 1+math.Sin(an)*0.16, 0.85)
		m.HDLimb(a, b, v3(0, 0, 1), 0.12, 0.1, 0.09, 0.08, 0.07, 0.06, 0.02, rasSteelDk)
		m.BevelBox(W.At(a.X, a.Y, 0.1).Yaw(an), 0.1, 0.08, 0.06, 0.02, pc, pc)
	}
	m.LatheAxis(v3(1, 1, 0.25), v3(0, 0, 1), 0.65, [][2]float64{{0, 0.3}, {0.5, 0.2}, {1, 0.14}}, 8, rasSteel, true)
	rasArcCoil(m, v3(1, 1, 0.85), 0.85+0.06*float64(c.Age), 0.2, 6, true)
	rasEmblem(m, v3(1.28, 1, 0.5), v3(1, 0, 0), 0.07, pc)
}

func rasFlakCannon(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	pc := c.PC
	W := WorldFrame()
	m.SetMat(MatCut)
	m.LatheAxis(v3(1, 1, 0), v3(0, 0, 1), 0.18, [][2]float64{{0, 0.9}, {0.7, 0.86}, {1, 0.8}}, 8, rasConc, true)
	m.SetMat(MatPaint)
	var ring []V3
	for k := 0; k <= 6; k++ {
		an := -math.Pi*0.15 + float64(k)*math.Pi*1.3/6 + math.Pi*0.6
		ring = append(ring, v3(1+math.Cos(an)*0.8, 1+math.Sin(an)*0.8, 0.18))
	}
	rasSandbags(m, ring, 2)
	m.LatheAxis(v3(1, 1, 0.18), v3(0, 0, 1), 0.12, [][2]float64{{0, 0.42}, {1, 0.38}}, 8, rasSteelDk, true)
	f := W.At(1, 1, 0.42).Yaw(0.3)
	for _, y := range []float64{-0.2, 0.2} {
		m.Extrude(Frame{f.P(0, y, -0.12), f.X, f.Y, f.Z}, [][2]float64{{-0.22, 0}, {0.18, 0}, {0.08, 0.32}, {-0.12, 0.32}}, -0.035, 0.035, 0.01, pc, pc)
	}
	el := f.At(0, 0, 0.18).Pitch(-1.0)
	m.BevelBox(el, 0.16, 0.16, 0.1, 0.03, rasSteel, rasSteelLt)
	for _, y := range []float64{-0.08, 0.08} {
		b := rasBarrel(m, el.P(0.12, y, 0.02), el.X, 0.62, 0.028, rasGun, true)
		_ = b
	}
	m.BevelBox(el.At(-0.05, 0, 0.12), 0.08, 0.1, 0.03, 0.01, rasSteelDk, rasSteelDk)
	rasStar(m, f.P(0, 0.236, 0.05), f.Y, v3(0, 0, 1), 0.06, rasGold)
	for i := 0; i < 2; i++ {
		xgnCrate(m, v3(0.4+0.2*float64(i), 1.65, 0.18), 0.05, 0.3, hexc(0x5a5a40))
	}
}

func rasRadar(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.06*a
	pc := c.PC
	W := WorldFrame()
	rasPad(m, 0.05, 0.05, 2.95, 2.95, 0.06)
	h := 0.5 * g
	rasHall(m, 0.3, 0.3, 1.8, 2.7, 0.06, h, rasConc, false)
	rasFlatRoof(m, 0.3, 0.3, 1.8, 2.7, h, rasRoof)
	rasWinRow(m, v3(1.803, 0.5, h*0.45), v3(0, 1, 0), v3(1, 0, 0), 5, 0.42, 0.2, 0.14)
	rasShutter(m, Frame{v3(1.0, 2.7, 0.06), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.25, 0.3, rasSteel)
	p := v3(2.25, 1.2, 0.06)
	th := 1.35 * g
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.SetMat(MatMetal)
		m.Tube(p.Add(v3(d[0]*0.32, d[1]*0.32, 0)), p.Add(v3(d[0]*0.1, d[1]*0.1, th)), 0.022, 5, rasSteelDk)
		m.SetMat(MatPaint)
		m.BevelBox(W.At(p.X+d[0]*0.32, p.Y+d[1]*0.32, 0.1), 0.06, 0.06, 0.05, 0.01, rasConcDk, rasConcDk)
	}
	for _, t := range []float64{0.3, 0.6, 0.85} {
		r := 0.32 - 0.22*t
		var sq []V3
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}, {-1, -1}} {
			sq = append(sq, p.Add(v3(d[0]*r, d[1]*r, th*t)))
		}
		m.SetMat(MatMetal)
		for i := 0; i+1 < len(sq); i++ {
			m.Tube(sq[i], sq[i+1], 0.012, 4, rasSteelDk)
		}
	}
	m.SetMat(MatPaint)
	top := p.Add(v3(0, 0, th))
	m.BevelBox(W.At(top.X, top.Y, top.Z+0.06), 0.16, 0.16, 0.06, 0.02, pc, pc)
	yaw := 0.6 + 0.7*a
	rf := W.At(top.X, top.Y, top.Z+0.34).Yaw(yaw).Pitch(-0.25)
	m.SetMat(MatMetal)
	m.Tube(top.Add(v3(0, 0, 0.12)), top.Add(v3(0, 0, 0.3)), 0.03, 6, rasGun)
	m.SetMat(MatGrate)
	m.BevelBox(rf, 0.04, 0.5, 0.2, 0.012, rasSteelLt, rasSteelLt)
	m.SetMat(MatPaint)
	m.BevelBox(rf.At(-0.05, 0, 0), 0.03, 0.06, 0.06, 0.01, rasSteelDk, rasSteelDk)
	m.GlowDot(hexc(0xff3020), top.Add(v3(0, 0, 0.6)), 0.03)
	xgnDish(m, v3(0.7, 0.8, h+0.04), v3(0.4, 0.2, 0.9), 0.2, rasSteelLt)
	rasEmblem(m, v3(1.05, 2.71, h*0.72), v3(0, 1, 0), 0.12, pc)
}

func rasBunker(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	pc := c.PC
	m.SetMat(MatCut)
	m.LatheAxis(v3(0.5, 0.5, 0), v3(0, 0, 1), 0.42, [][2]float64{{0, 0.5}, {0.15, 0.48}, {0.7, 0.44}, {0.85, 0.38}, {1, 0.3}}, 8, rasConc, true)
	m.SetMat(MatFlat)
	for k := 0; k < 8; k++ {
		an := float64(k) * math.Pi / 4
		n := v3(math.Cos(an), math.Sin(an), 0)
		t := v3(-math.Sin(an), math.Cos(an), 0)
		q := v3(0.5, 0.5, 0.25).Add(n.Mul(0.45))
		m.Face(hexc(0x141210), q.Sub(t.Mul(0.1)), q.Add(t.Mul(0.1)), q.Add(t.Mul(0.1)).Add(v3(0, 0, 0.05)), q.Sub(t.Mul(0.1)).Add(v3(0, 0, 0.05)))
	}
	m.SetMat(MatPaint)
	m.LatheAxis(v3(0.5, 0.5, 0.42), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.3}, {1, 0.26}}, 8, pc, true)
	rasStarZ(m, v3(0.5, 0.5, 0.462), 0.16, rasGold)
	m.SetMat(MatMetal)
	m.Tube(v3(0.3, 0.6, 0.42), v3(0.3, 0.6, 0.85), 0.006, 3, rasGun)
	m.SetMat(MatPaint)
	rasSandbags(m, []V3{v3(0.92, 0.2, 0), v3(0.92, 0.8, 0)}, 1)
}

func rasIronCurtain(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.05*a
	pc := c.PC
	W := WorldFrame()
	red := hexc(0xff3020)
	rasPad(m, 0.05, 0.05, 3.95, 3.95, 0.07)
	cx, cy := 1.9, 1.9
	m.SetMat(MatCut)
	m.LatheAxis(v3(cx, cy, 0.07), v3(0, 0, 1), 0.3, [][2]float64{{0, 1.55}, {0.7, 1.5}, {1, 1.35}}, 8, rasConcDk, true)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(cx, cy, 0.37), v3(0, 0, 1), 0.08, [][2]float64{{0, 1.36}, {1, 1.3}}, 8, pc, true)
	m.LatheAxis(v3(cx, cy, 0.45), v3(0, 0, 1), 0.95*g, [][2]float64{{0, 0.85}, {0.3, 0.82}, {0.65, 0.62}, {0.9, 0.3}, {1, 0.05}}, 8, rasSteelDk, true)
	n0 := len(m.cur.F)
	m.SetMat(MatFlat)
	m.LatheAxis(v3(cx, cy, 0.45+0.3*g), v3(0, 0, 1), 0.07, [][2]float64{{0, 0.828}, {1, 0.81}}, 8, red, false)
	hccGlowFrom(m, n0)
	m.SetMat(MatPaint)
	for k := 0; k < 4; k++ {
		an := float64(k)*math.Pi/2 + math.Pi/4
		d := v3(math.Cos(an), math.Sin(an), 0)
		pts := []V3{v3(cx, cy, 0.37).Add(d.Mul(1.25)), v3(cx, cy, 0.9*g).Add(d.Mul(1.2)), v3(cx, cy, 1.45*g).Add(d.Mul(0.85)), v3(cx, cy, 1.7*g).Add(d.Mul(0.35))}
		path := Spline(pts, 4)
		xpcArmor(m, path, d.Mul(-1), func(t float64) [][2]float64 {
			w := 0.2 - 0.1*t
			h := 0.12 - 0.05*t
			return [][2]float64{{-w, -h}, {w, -h}, {w * 1.1, 0}, {w, h}, {-w, h}, {-w * 1.1, 0}}
		}, 3, 0.05, rasSteel, rasSteelDk)
		m.GlowDot(red, pts[3].Add(v3(0, 0, -0.04)), 0.04)
		m.BevelBox(W.At(pts[0].X, pts[0].Y, 0.48).Yaw(an), 0.18, 0.16, 0.12, 0.03, rasSteelDk, pc)
	}
	m.GlowDot(red, v3(cx, cy, 1.42*g), 0.16)
	m.GlowDot(hexc(0xffa080), v3(cx, cy, 1.42*g), 0.08)
	rasHall(m, 3.2, 3.0, 3.85, 3.85, 0.07, 0.45, rasBrick, true)
	rasFlatRoof(m, 3.2, 3.0, 3.85, 3.85, 0.45, rasSteelDk)
	rasWinRow(m, v3(3.853, 3.1, 0.22), v3(0, 1, 0), v3(1, 0, 0), 2, 0.32, 0.18, 0.12)
	rasPipeRun(m, []V3{v3(3.2, 3.3, 0.25), v3(2.9, 3.0, 0.25), v3(2.6, 2.6, 0.4)}, 0.05, rasSteel)
	for _, q := range [][2]float64{{3.7, 0.3}, {0.3, 3.7}} {
		m.SetMat(MatMetal)
		m.Tube(v3(q[0], q[1], 0.07), v3(q[0], q[1], 0.5), 0.015, 4, rasGun)
		m.GlowDot(red, v3(q[0], q[1], 0.52), 0.035)
	}
	m.SetMat(MatPaint)
}

func rasSilo(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	pc := c.PC
	W := WorldFrame()
	rasPad(m, 0.05, 0.05, 3.95, 3.95, 0.07)
	cx, cy := 2.1, 1.7
	m.SetMat(MatCut)
	m.BevelBox(W.At(cx, cy, 0.17), 1.25, 1.25, 0.1, 0.04, rasConc, rasConc)
	m.SetMat(MatFlat)
	m.Face(hexc(0x101010), v3(cx-0.55, cy-0.55, 0.272), v3(cx+0.55, cy-0.55, 0.272), v3(cx+0.55, cy+0.55, 0.272), v3(cx-0.55, cy+0.55, 0.272))
	m.SetMat(MatPaint)
	open := 0.18 + 0.04*a
	for _, s := range []float64{-1, 1} {
		f := W.At(cx, cy+s*(0.3+open), 0.3)
		m.BevelBox(f, 0.62, 0.3, 0.03, 0.01, rasSteel, rasSteel.Scale(1.05))
		hccHazard(m, f.P(-0.6, -s*0.27, 0.031), v3(1, 0, 0), v3(0, s, 0), v3(0, 0, 1), 1.2, 0.06, 10, rasGold, hccBlack)
		for i := -2; i <= 2; i++ {
			m.Groove(f.P(float64(i)*0.22, -0.28, 0.0305), f.P(float64(i)*0.22, 0.28, 0.0305), v3(0, 0, 1), 0.012, rasSteelDk)
		}
	}
	mz := 0.25 + 0.12*a
	m.LatheAxis(v3(cx, cy, 0.0), v3(0, 0, 1), 0.62+mz, [][2]float64{{0, 0.2}, {0.55, 0.2}, {0.8, 0.15}, {1, 0.01}}, 8, hexc(0xd8d4c8), true)
	m.LatheAxis(v3(cx, cy, 0.3+mz*0.6), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.203}, {1, 0.2}}, 8, pc, false)
	rasStar(m, v3(cx+0.2, cy, 0.25+mz*0.5), v3(1, 0, 0), v3(0, 0, 1), 0.07, rasGold)
	for _, s := range []float64{-1, 1} {
		for _, x := range []float64{cx - 0.5, cx + 0.5} {
			m.SetMat(MatMetal)
			m.Tube(v3(x, cy+s*0.95, 0.27), v3(x, cy+s*0.95, 0.62), 0.03, 6, rasSteelLt)
			m.SetMat(MatPaint)
			m.BevelBox(WorldFrame().At(x, cy+s*0.95, 0.66), 0.07, 0.07, 0.05, 0.01, rasGold, rasGold)
		}
	}
	rasHall(m, 3.0, 2.9, 3.85, 3.85, 0.07, 0.4, rasConc, false)
	rasFlatRoof(m, 3.0, 2.9, 3.85, 3.85, 0.4, rasRoof)
	rasShutter(m, Frame{v3(3.85, 3.35, 0.07), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.18, 0.26, rasSteel)
	xgnMast(m, v3(3.3, 3.2, 0.42), 0.5)
	p := v3(3.35, 2.892, 0.25)
	m.LatheAxis(p, v3(0, -1, 0), 0.01, [][2]float64{{0, 0.11}, {1, 0.11}}, 10, rasGold, true)
	for k := 0; k < 3; k++ {
		an := float64(k)*2*math.Pi/3 + math.Pi/2
		q := p.Add(v3(0, -0.012, 0))
		m.Face(hccBlack, q.Add(v3(math.Cos(an+0.45)*0.09, 0, math.Sin(an+0.45)*0.09)), q.Add(v3(math.Cos(an)*0.02, 0, math.Sin(an)*0.02)), q.Add(v3(math.Cos(an-0.45)*0.09, 0, math.Sin(an-0.45)*0.09)))
	}
	for i, q := range [][2]float64{{0.5, 3.3}, {1.05, 3.5}} {
		m.SetMat(MatPaint)
		m.LatheAxis(v3(q[0]-0.3, q[1], 0.25), v3(1, 0, 0), 0.6, [][2]float64{{0, 0.06}, {0.1, 0.18}, {0.9, 0.18}, {1, 0.06}}, 8, rasTernC(i == 0, rasSteelLt, rasGold.Scale(0.8)), true)
		m.BevelBox(W.At(q[0], q[1], 0.12), 0.25, 0.1, 0.05, 0.01, rasConcDk, rasConcDk)
	}
	for _, q := range [][2]float64{{0.6, 0.5}, {3.6, 0.5}, {0.6, 2.6}} {
		m.SetMat(MatMetal)
		m.Tube(v3(q[0], q[1], 0.07), v3(q[0], q[1], 0.45), 0.014, 4, rasGun)
		m.GlowDot(hexc(0xff3020), v3(q[0], q[1], 0.47), 0.03)
	}
	m.SetMat(MatPaint)
}

func rasTernC(b bool, x, y RGB) RGB {
	if b {
		return x
	}
	return y
}

func rasBattleLab(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.06*a
	pc := c.PC
	rasPad(m, 0.05, 0.05, 2.95, 2.95, 0.06)
	h := 0.5 * g
	rasHall(m, 0.25, 0.25, 2.75, 2.75, 0.06, h, rasBrick, true)
	rasFlatRoof(m, 0.25, 0.25, 2.75, 2.75, h, rasSteelDk)
	rasWinRow(m, v3(2.753, 0.45, h*0.4), v3(0, 1, 0), v3(1, 0, 0), 5, 0.44, 0.2, 0.16)
	rasWinRow(m, v3(0.45, 2.753, h*0.4), v3(1, 0, 0), v3(0, 1, 0), 5, 0.44, 0.2, 0.16)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(1.4, 1.4, h), v3(0, 0, 1), 0.12, [][2]float64{{0, 0.95}, {1, 0.9}}, 8, pc, true)
	m.SetMat(MatGlass)
	n0 := len(m.cur.F)
	m.LatheAxis(v3(1.4, 1.4, h+0.12), v3(0, 0, 1), 0.65*g, [][2]float64{{0, 0.86}, {0.4, 0.78}, {0.75, 0.52}, {1, 0.12}}, 8, hexc(0x3a6478), true)
	hccAlpha(m, n0, 0.85)
	m.SetMat(MatMetal)
	for k := 0; k < 8; k++ {
		an := float64(k)*math.Pi/4 + math.Pi/8
		var pts []V3
		for _, q := range [][2]float64{{0, 0.87}, {0.4, 0.79}, {0.75, 0.53}, {1, 0.13}} {
			pts = append(pts, v3(1.4+math.Cos(an)*q[1], 1.4+math.Sin(an)*q[1], h+0.12+q[0]*0.65*g))
		}
		for i := 0; i+1 < len(pts); i++ {
			m.Tube(pts[i], pts[i+1], 0.014, 4, rasSteelDk)
		}
	}
	m.GlowDot(rasArcB, v3(1.4, 1.4, h+0.35), 0.22)
	top := h + 0.12 + 0.65*g
	m.Tube(v3(1.4, 1.4, top-0.05), v3(1.4, 1.4, top+0.55*g), 0.03, 6, rasSteelLt)
	m.SetMat(MatPaint)
	rasArcCoil(m, v3(1.4, 1.4, top+0.2), 0.45*g, 0.07, 3, true)
	xgnDish(m, v3(2.4, 0.55, h+0.05), v3(0.3, -0.4, 0.85), 0.2, rasSteelLt)
	rasPipeRun(m, []V3{v3(0.5, 2.5, h), v3(0.5, 2.5, h+0.2), v3(0.9, 2.1, h+0.2)}, 0.04, rasSteel)
	rasEmblem(m, v3(1.5, 2.755, h*0.78), v3(0, 1, 0), 0.1, pc)
}

func rasDepot(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	pc := c.PC
	W := WorldFrame()
	rasPad(m, 0.05, 0.05, 2.95, 2.95, 0.06)
	cx, cy := 1.25, 1.35
	m.SetMat(MatPaint)
	m.LatheAxis(v3(cx, cy, 0.06), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.95}, {1, 0.92}}, 8, rasSteelDk, true)
	m.SetMat(MatGrate)
	m.LatheAxis(v3(cx, cy, 0.14), v3(0, 0, 1), 0.01, [][2]float64{{0, 0.7}, {1, 0.7}}, 8, hexc(0x55534c), true)
	m.SetMat(MatPaint)
	for k := 0; k < 8; k++ {
		an := float64(k)*math.Pi/4 + math.Pi/8
		p := v3(cx+math.Cos(an)*0.82, cy+math.Sin(an)*0.82, 0.141)
		col := rasGold
		if k%2 == 1 {
			col = hccBlack
		}
		m.BevelBox(W.At(p.X, p.Y, p.Z).Yaw(an+math.Pi/2), 0.24, 0.05, 0.004, 0.002, col, col)
	}
	for _, y := range []float64{cy - 1.0, cy + 1.0} {
		m.BevelBox(W.At(cx, y, 0.55), 0.08, 0.08, 0.5, 0.02, pc, rasSteel)
	}
	m.BevelBox(W.At(cx, cy, 1.08), 0.1, 1.1, 0.07, 0.02, rasSteel, rasSteelLt)
	hccHazard(m, v3(cx+0.102, cy-1.05, 1.03), v3(0, 1, 0), v3(0, 0, 1), v3(1, 0, 0), 2.1, 0.08, 14, rasGold, hccBlack)
	m.SetMat(MatMetal)
	sh := v3(cx, cy+0.35, 1.0)
	el := v3(cx+0.25, cy+0.2, 0.7)
	hd := v3(cx+0.15, cy-0.05, 0.42)
	m.HDLimb(sh, el, v3(0, 0, 1), 0.07, 0.07, 0.06, 0.06, 0.05, 0.05, 0.015, rasGold)
	m.HDLimb(el, hd, v3(0, 0, 1), 0.05, 0.05, 0.05, 0.05, 0.04, 0.04, 0.012, rasGold)
	m.GlowDot(hexc(0x9ad0ff), hd.Add(v3(0, 0, -0.04)), 0.03)
	m.SetMat(MatPaint)
	rasHall(m, 2.3, 0.3, 2.85, 2.7, 0.06, 0.55, rasBrick, true)
	rasGable(m, 2.3, 0.3, 2.85, 2.7, 0.55, 0.18, pc, rasBrick)
	rasShutter(m, Frame{v3(2.3, 1.5, 0.06), v3(0, -1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, 0.3, 0.36, rasSteel)
	rasShutter(m, Frame{v3(2.85, 1.5, 0.06), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.3, 0.36, rasSteel)
	for i := 0; i < 3; i++ {
		m.LatheAxis(v3(0.35+float64(i)*0.2, 2.7, 0.06), v3(0, 0, 1), 0.2, [][2]float64{{0, 0.07}, {1, 0.07}}, 8, hexc(0x5a4a30), true)
	}
}

func rasIndustrial(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.06*a
	pc := c.PC
	W := WorldFrame()
	rasPad(m, 0.04, 0.04, 1.96, 1.96, 0.06)
	h := 0.5 * g
	rasHall(m, 0.15, 0.2, 1.45, 1.85, 0.06, h, rasBrick, true)
	for i := 0; i < 3; i++ {
		x0 := 0.15 + float64(i)*0.433
		prof := [][2]float64{{x0, h}, {x0 + 0.433, h}, {x0 + 0.433, h + 0.22*g}}
		m.Extrude(Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, prof, 0.22, 1.83, 0.01, pc, pc.Scale(0.85))
		m.SetMat(MatGlass)
		m.Face(rasWin.Scale(0.8), v3(x0+0.436, 0.25, h+0.02), v3(x0+0.436, 1.8, h+0.02), v3(x0+0.436, 1.8, h+0.2*g), v3(x0+0.436, 0.25, h+0.2*g))
		m.SetMat(MatPaint)
	}
	for i, y := range []float64{0.45, 0.9, 1.35} {
		rasStack(m, v3(0.3, y, h), 0.07, (0.7+0.12*float64(i%2))*g, pc)
	}
	p := v3(1.0, 1.852, h*0.55)
	m.LatheAxis(p, v3(0, 1, 0), 0.02, [][2]float64{{0, 0.15}, {1, 0.15}}, 12, rasGold.Scale(0.85), true)
	for k := 0; k < 8; k++ {
		an := float64(k) * math.Pi / 4
		m.BevelBox(Frame{p.Add(v3(math.Cos(an)*0.16, 0.01, math.Sin(an)*0.16)), v3(math.Cos(an), 0, math.Sin(an)), v3(0, 1, 0), v3(-math.Sin(an), 0, math.Cos(an))}, 0.03, 0.012, 0.025, 0.005, rasGold.Scale(0.85), rasGold)
	}
	rasStar(m, p.Add(v3(0, 0.022, 0)), v3(0, 1, 0), v3(0, 0, 1), 0.09, pc)
	for i := 0; i < 3; i++ {
		m.BevelBox(W.At(1.72, 0.4+0.12*float64(i), 0.08+0.04*float64(i%2)), 0.18, 0.05, 0.02, 0.005, hexc(0x6a5030), hexc(0x7a6040))
	}
	for i := 0; i < 2; i++ {
		m.LatheAxis(v3(1.7, 1.4+0.2*float64(i), 0.06), v3(0, 0, 1), 0.18, [][2]float64{{0, 0.07}, {1, 0.07}}, 8, rasSteel, true)
	}
	rasShutter(m, Frame{v3(1.45, 1.0, 0.06), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.25, 0.34, rasSteel)
}

func rasGrain(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.06*a
	pc := c.PC
	W := WorldFrame()
	rasPad(m, 0.04, 0.04, 1.96, 1.96, 0.05)
	for i, y := range []float64{0.45, 1.0, 1.55} {
		h := (1.0 + 0.06*float64(i%2)) * g
		m.SetMat(MatCut)
		m.LatheAxis(v3(0.55, y, 0.05), v3(0, 0, 1), h, [][2]float64{{0, 0.28}, {0.92, 0.27}, {1, 0.16}}, 8, rasConc, true)
		m.SetMat(MatPaint)
		m.LatheAxis(v3(0.55, y, 0.05+h*0.8), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.276}, {1, 0.275}}, 8, pc, false)
	}
	rasHall(m, 1.0, 0.7, 1.55, 1.3, 0.05, 1.35*g, rasBrick, true)
	rasGable(m, 1.0, 0.7, 1.55, 1.3, 1.35*g, 0.14, pc, rasBrick)
	m.SetMat(MatMetal)
	m.BevelBox(W.At(0.85, 1.0, 1.15*g), 0.25, 0.06, 0.04, 0.01, rasSteel, rasSteel)
	m.SetMat(MatPaint)
	rasShutter(m, Frame{v3(1.55, 1.0, 0.05), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.18, 0.3, rasSteel)
	rasStar(m, v3(1.555, 1.0, 0.95*g), v3(1, 0, 0), v3(0, 0, 1), 0.1, rasGold)
	m.SetMat(MatCloth)
	for i := 0; i < 4; i++ {
		m.BevelBox(W.At(1.75, 0.3+0.12*float64(i), 0.09), 0.06, 0.05, 0.04, 0.025, hexc(0xc8b080), hexc(0xd8c090))
	}
	m.SetMat(MatPaint)
}

func rasFarm(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	W := WorldFrame()
	S := c.S
	m.SetMat(MatGround)
	m.BevelBox(W.At(S/2, S/2, 0.015), S/2-0.05, S/2-0.05, 0.015, 0.01, hexc(0x5e4a32), hexc(0x6e5a3a))
	m.SetMat(MatCloth)
	for i := 0; i < 7; i++ {
		y := 0.32 + float64(i)*0.39
		col := hexc(0xc8a848)
		if i%3 == 1 {
			col = hexc(0x9aa848)
		}
		m.Extrude(Frame{v3(0, y, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{0.2, 0.03}, {S - 0.2, 0.03}, {S - 0.2, 0.1}, {0.2, 0.1}}, -0.1, 0.1, 0.03, col.Scale(0.85), col)
	}
	m.SetMat(MatMetal)
	for i := 0; i <= 6; i++ {
		t := 0.08 + float64(i)/6*(S-0.16)
		for _, q := range [][2]float64{{t, 0.08}, {0.08, t}} {
			m.Tube(v3(q[0], q[1], 0), v3(q[0], q[1], 0.16), 0.01, 4, hexc(0x5a4a30))
		}
	}
	m.Tube(v3(0.08, 0.08, 0.13), v3(S-0.08, 0.08, 0.13), 0.008, 4, hexc(0x5a4a30))
	m.Tube(v3(0.08, 0.08, 0.13), v3(0.08, S-0.08, 0.13), 0.008, 4, hexc(0x5a4a30))
	m.SetMat(MatPaint)
}

func rasBarn(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	pc := c.PC
	W := WorldFrame()
	S := c.S
	m.SetMat(MatGround)
	m.BevelBox(W.At(S/2, S/2, 0.02), S/2-0.05, S/2-0.05, 0.02, 0.01, hexc(0x6a5a3e), hexc(0x7a6a48))
	wood := hexc(0x7a3022)
	m.SetMat(MatCloth)
	m.BevelBox(W.At(0.9, 1.9, 0.33), 0.62, 0.7, 0.3, 0.02, wood, wood)
	m.SetMat(MatPaint)
	for x := 0.35; x < 1.5; x += 0.09 {
		m.Groove(v3(x, 2.601, 0.06), v3(x, 2.601, 0.6), v3(0, 1, 0), 0.008, wood.Scale(0.7))
	}
	rasGable(m, 0.28, 1.2, 1.52, 2.6, 0.63, 0.35, pc, wood)
	m.Face(hexc(0xe8e0d0), v3(1.522, 1.65, 0.05), v3(1.522, 2.15, 0.05), v3(1.522, 2.15, 0.48), v3(1.522, 1.65, 0.48))
	m.SetMat(MatFlat)
	m.Face(hexc(0x2a1a14), v3(1.525, 1.7, 0.05), v3(1.525, 2.1, 0.05), v3(1.525, 2.1, 0.44), v3(1.525, 1.7, 0.44))
	m.SetMat(MatCloth)
	for i := 0; i < 3; i++ {
		m.LatheAxis(v3(2.4, 0.5+0.3*float64(i), 0.18), v3(1, 0, 0), 0.25, [][2]float64{{0, 0.12}, {0.5, 0.14}, {1, 0.12}}, 8, hexc(0xd8b860), true)
	}
	m.SetMat(MatMetal)
	wd := hexc(0x6a5030)
	for i := 0; i <= 8; i++ {
		t := 0.1 + float64(i)/8*(S-0.2)
		for _, q := range [][2]float64{{t, 0.1}, {S - 0.1, t}} {
			m.Tube(v3(q[0], q[1], 0.03), v3(q[0], q[1], 0.28), 0.014, 4, wd)
		}
	}
	m.Tube(v3(0.1, 0.1, 0.24), v3(S-0.1, 0.1, 0.24), 0.01, 4, wd)
	m.Tube(v3(S-0.1, 0.1, 0.24), v3(S-0.1, S-0.1, 0.24), 0.01, 4, wd)
	m.Tube(v3(0.1, 0.1, 0.14), v3(S-0.1, 0.1, 0.14), 0.01, 4, wd)
	m.Tube(v3(S-0.1, 0.1, 0.14), v3(S-0.1, S-0.1, 0.14), 0.01, 4, wd)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(2.0, 1.6, 0.1), 0.25, 0.08, 0.05, 0.01, hexc(0x5a4a30), hexc(0x3a5a6a))
}

func rasDock(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.05*a
	pc := c.PC
	W := WorldFrame()
	S := c.S
	for _, y := range []float64{0.35, S - 0.35} {
		m.SetMat(MatPaint)
		m.BevelBox(W.At(S/2, y, 0.06), S/2-0.1, 0.28, 0.12, 0.03, rasSteelDk, rasConc)
		hccHazard(m, v3(0.15, y+ternF(y < 1, 0.28, -0.28), 0.181), v3(1, 0, 0), v3(0, ternF(y < 1, -1, 1), 0), v3(0, 0, 1), S-0.3, 0.05, 16, rasGold, hccBlack)
		for x := 0.4; x < S-0.2; x += 0.6 {
			m.LatheAxis(v3(x, y, 0.18), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.04}, {1, 0.035}}, 6, rasGun, true)
		}
	}
	m.BevelBox(W.At(0.3, S/2, 0.07), 0.22, S/2-0.1, 0.13, 0.03, rasSteelDk, rasConc)
	rasHall(m, 0.12, 0.9, 0.55, 2.1, 0.2, 0.75*g, rasBrick, true)
	rasFlatRoof(m, 0.12, 0.9, 0.55, 2.1, 0.75*g, rasRoof)
	rasWinRow(m, v3(0.553, 1.0, 0.5*g), v3(0, 1, 0), v3(1, 0, 0), 3, 0.38, 0.18, 0.12)
	cr := hexc(0xc89a30)
	x := 1.6 + 0.2*a
	for _, y := range []float64{0.35, S - 0.35} {
		rasLattice(m, v3(x, y, 0.18), v3(x, y, 1.3*g), 0.1, cr)
	}
	rasLattice(m, v3(x, 0.3, 1.3*g), v3(x, S-0.3, 1.3*g), 0.12, cr)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(x, 1.1, 1.22*g), 0.1, 0.12, 0.08, 0.02, pc, pc)
	m.SetMat(MatMetal)
	m.Tube(v3(x, 1.1, 1.14*g), v3(x, 1.1, 0.5), 0.006, 3, rasGun)
	m.BevelBox(W.At(x, 1.1, 0.47), 0.04, 0.04, 0.03, 0.01, rasGold, rasGold)
	m.SetMat(MatPaint)
	rasStar(m, v3(0.535, S/2, 0.9*g), v3(1, 0, 0), v3(0, 0, 1), 0.12, rasGold)
	for _, y := range []float64{0.12, S - 0.12} {
		m.GlowDot(hexc(0xff3020), v3(S-0.15, y, 0.24), 0.03)
	}
}

func rasMarket(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.05*a
	pc := c.PC
	rasPad(m, 0.05, 0.05, 3.95, 3.95, 0.06)
	rasHall(m, 0.25, 0.3, 1.6, 3.7, 0.06, 0.7*g, rasBrick, true)
	rasGable(m, 0.25, 0.3, 1.6, 3.7, 0.7*g, 0.4, pc, rasBrick)
	rasWinRow(m, v3(0.4, 3.703, 0.35*g), v3(1, 0, 0), v3(0, 1, 0), 3, 0.42, 0.2, 0.18)
	rasShutter(m, Frame{v3(1.6, 1.2, 0.06), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.4, 0.45, rasSteel)
	rasShutter(m, Frame{v3(1.6, 2.6, 0.06), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.4, 0.45, rasSteel)
	rasStar(m, v3(1.605, 1.9, 0.7*g), v3(1, 0, 0), v3(0, 0, 1), 0.14, rasGold)
	rasHall(m, 2.4, 2.6, 3.7, 3.7, 0.06, 0.5*g, rasConc, false)
	rasFlatRoof(m, 2.4, 2.6, 3.7, 3.7, 0.5*g, rasSteelDk)
	rasWinRow(m, v3(2.55, 3.703, 0.25*g), v3(1, 0, 0), v3(0, 1, 0), 3, 0.38, 0.18, 0.14)
	rasTowerCrane(m, v3(2.4, 1.0, 0.06), 1.1*g, 2.6, 1.2, hexc(0xc89a30))
	for i := 0; i < 6; i++ {
		xgnCrate(m, v3(2.4+float64(i%3)*0.35, 1.6+float64(i/3)*0.4, 0.06), 0.1, 0.1*float64(i), []RGB{hexc(0x5a5a40), hexc(0x7a3a2a), hexc(0x3a4a5a)}[i%3])
	}
	for i := 0; i < 3; i++ {
		m.LatheAxis(v3(3.5, 0.5+0.25*float64(i), 0.06), v3(0, 0, 1), 0.22, [][2]float64{{0, 0.09}, {0.5, 0.1}, {1, 0.09}}, 8, rasSteel, true)
	}
	rasFlag(m, v3(3.7, 2.4, 0.06), 1.0*g, pc)
}

func rasCloning(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.05*a
	pc := c.PC
	W := WorldFrame()
	rasPad(m, 0.05, 0.05, 2.95, 2.95, 0.06)
	h := 0.62 * g
	rasHall(m, 0.25, 0.25, 1.3, 2.75, 0.06, h, rasConc, false)
	rasFlatRoof(m, 0.25, 0.25, 1.3, 2.75, h, rasRoof)
	rasWinRow(m, v3(0.4, 2.753, h*0.45), v3(1, 0, 0), v3(0, 1, 0), 2, 0.45, 0.2, 0.16)
	for i := 0; i < 4; i++ {
		y := 0.55 + float64(i)*0.62
		x := 1.95
		m.SetMat(MatPaint)
		m.LatheAxis(v3(x, y, 0.06), v3(0, 0, 1), 0.14, [][2]float64{{0, 0.3}, {1, 0.27}}, 8, rasSteelDk, true)
		m.LatheAxis(v3(x, y, 0.2+0.75*g), v3(0, 0, 1), 0.12, [][2]float64{{0, 0.27}, {0.6, 0.25}, {1, 0.12}}, 8, rasSteelDk, true)
		m.SetMat(MatFlat)
		n0 := len(m.cur.F)
		m.LatheAxis(v3(x, y, 0.2), v3(0, 0, 1), 0.75*g, [][2]float64{{0, 0.24}, {1, 0.24}}, 8, hexc(0x60e070), true)
		hccAlpha(m, n0, 0.72)
		hccGlowFrom(m, n0)
		m.SetMat(MatSkin)
		sk := hexc(0x305a30)
		m.BevelBox(W.At(x, y, 0.6*g), 0.05, 0.08, 0.18*g, 0.03, sk, sk)
		m.Sphere(x, y, 0.86*g, 0.055, 6, sk)
		m.SetMat(MatPaint)
		for k := 0; k < 4; k++ {
			an := float64(k)*math.Pi/2 + math.Pi/4
			m.Tube(v3(x+math.Cos(an)*0.25, y+math.Sin(an)*0.25, 0.2), v3(x+math.Cos(an)*0.25, y+math.Sin(an)*0.25, 0.2+0.75*g), 0.012, 4, rasSteel)
		}
		rasPipeRun(m, []V3{v3(x-0.2, y, 0.2+0.85*g), v3(1.3, y, 0.2+0.85*g)}, 0.03, rasSteel)
	}
	m.BevelBox(W.At(1.95, 1.5, 0.12), 0.32, 1.25, 0.04, 0.01, pc, rasSteel)
	rasEmblem(m, v3(1.31, 1.5, h*0.6), v3(1, 0, 0), 0.12, pc)
}

func rasAirfield(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.05*a
	pc := c.PC
	W := WorldFrame()
	rasPad(m, 0.05, 0.05, 3.95, 3.95, 0.08)
	m.SetMat(MatFlat)
	m.Face(hexc(0x4a4842), v3(0.3, 0.3, 0.082), v3(3.0, 0.3, 0.082), v3(3.0, 2.7, 0.082), v3(0.3, 2.7, 0.082))
	m.SetMat(MatPaint)
	for _, q := range [][2]float64{{0.95, 0.95}, {2.3, 0.95}, {0.95, 2.05}, {2.3, 2.05}} {
		for i := 0; i < 16; i++ {
			a0, a1 := float64(i)*math.Pi/8, float64(i+1)*math.Pi/8
			p := func(an, r float64) V3 {
				return v3(q[0]+math.Cos(an)*r, q[1]+math.Sin(an)*r, 0.085)
			}
			m.Face(rasGold, p(a0, 0.4), p(a1, 0.4), p(a1, 0.46), p(a0, 0.46))
		}
		rasStarZ(m, v3(q[0], q[1], 0.086), 0.2, pc)
	}
	var prof [][2]float64
	prof = append(prof, [2]float64{3.7, 0.08})
	for k := 0; k <= 6; k++ {
		an := math.Pi * float64(k) / 6
		prof = append(prof, [2]float64{2.9 + math.Cos(an)*0.8, 0.08 + math.Sin(an)*0.65*g})
	}
	prof = append(prof, [2]float64{2.1, 0.08})
	m.Extrude(Frame{v3(0, 3.85, 0), v3(1, 0, 0), v3(0, -1, 0), v3(0, 0, 1)}, prof, 0, 0.85, 0.02, rasSteel, rasConc)
	m.SetMat(MatFlat)
	m.Face(hexc(0x141210), v3(2.3, 2.995, 0.09), v3(3.5, 2.995, 0.09), v3(3.5, 2.995, 0.5*g), v3(2.3, 2.995, 0.5*g))
	m.SetMat(MatPaint)
	p := v3(3.5, 0.55, 0.08)
	m.SetMat(MatCut)
	m.LatheAxis(p, v3(0, 0, 1), 1.0*g, [][2]float64{{0, 0.24}, {1, 0.18}}, 8, rasConc, true)
	m.SetMat(MatPaint)
	m.LatheAxis(p.Add(v3(0, 0, 1.0*g)), v3(0, 0, 1), 0.25, [][2]float64{{0, 0.2}, {0.2, 0.3}, {0.8, 0.3}, {1, 0.22}}, 8, pc, true)
	m.SetMat(MatGlass)
	m.LatheAxis(p.Add(v3(0, 0, 1.06*g)), v3(0, 0, 1), 0.12, [][2]float64{{0, 0.305}, {1, 0.305}}, 8, hexc(0x8ac0d8), false)
	m.SetMat(MatPaint)
	xgnMast(m, p.Add(v3(0, 0, 1.0*g+0.25)), 0.35)
	m.BevelBox(W.At(0.15, 1.5, 0.25), 0.06, 1.2, 0.18, 0.02, rasConcDk, rasConc)
	m.GlowDot(rasWin, v3(3.0, 0.3, 0.1), 0.03)
	m.GlowDot(rasWin, v3(3.0, 2.7, 0.1), 0.03)
}

func rasKremlin(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.05*a
	pc := c.PC
	W := WorldFrame()
	brick := hexc(0x9a3a2a)
	green := hexc(0x3a6a4a)
	rasPad(m, 0.05, 0.05, 3.95, 3.95, 0.06)
	yel := hexc(0xd8c070)
	rasHall(m, 0.5, 0.5, 2.6, 2.6, 0.06, 0.62*g, yel, false)
	m.SetMat(MatPaint)
	rasGable(m, 0.5, 0.5, 2.6, 2.6, 0.62*g, 0.3, green, yel)
	for i := 0; i < 7; i++ {
		y := 0.65 + float64(i)*0.3
		m.BevelBox(W.At(2.61, y, 0.34*g), 0.012, 0.025, 0.25*g, 0.005, hexc(0xf0ece0), hexc(0xf0ece0))
		m.BevelBox(W.At(0.65+float64(i)*0.3, 2.61, 0.34*g), 0.025, 0.012, 0.25*g, 0.005, hexc(0xf0ece0), hexc(0xf0ece0))
	}
	rasWinRow(m, v3(2.613, 0.72, 0.3*g), v3(0, 1, 0), v3(1, 0, 0), 6, 0.3, 0.1, 0.16)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(1.55, 1.55, 0.62*g+0.2), v3(0, 0, 1), 0.45, [][2]float64{{0, 0.3}, {0.5, 0.28}, {0.8, 0.18}, {1, 0.02}}, 8, green, true)
	rasFlag(m, v3(1.55, 1.55, 0.62*g+0.6), 0.5, pc)
	wall := func(a, b V3) {
		f := FrameAlong(a, b, v3(0, 0, 1))
		l := b.Sub(a).Len()
		m.SetMat(MatCut)
		m.BevelBox(Frame{lerp3(a, b, 0.5).Add(v3(0, 0, 0.25)), f.X, f.Y, f.Z}, l/2, 0.1, 0.2, 0.01, brick, brick)
		n := int(l / 0.16)
		for i := 0; i < n; i++ {
			q := lerp3(a, b, (float64(i)+0.5)/float64(n)).Add(v3(0, 0, 0.45))
			m.Extrude(Frame{q, f.X, f.Y, f.Z}, [][2]float64{{-0.045, 0}, {0.045, 0}, {0.045, 0.08}, {0.0, 0.05}, {-0.045, 0.08}}, -0.06, 0.06, 0.005, brick, brick)
		}
		m.SetMat(MatPaint)
	}
	wall(v3(3.75, 0.3, 0.06), v3(3.75, 3.75, 0.06))
	wall(v3(0.3, 3.75, 0.06), v3(3.75, 3.75, 0.06))
	tower := func(p V3, h, r float64, star bool) {
		m.SetMat(MatCut)
		m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r}, {1, r * 0.9}}, 8, brick, true)
		m.SetMat(MatPaint)
		m.LatheAxis(p.Add(v3(0, 0, h)), v3(0, 0, 1), 0.05, [][2]float64{{0, r * 1.05}, {1, r * 1.05}}, 8, hexc(0xe8e0d0), true)
		m.LatheAxis(p.Add(v3(0, 0, h+0.05)), v3(0, 0, 1), h*0.7, [][2]float64{{0, r * 0.95}, {1, 0.01}}, 8, green, true)
		if star {
			sp := p.Add(v3(0, 0, h+0.05+h*0.7+0.08))
			rasStar(m, sp, v3(1, 0, 0), v3(0, 0, 1), 0.1, hexc(0xff3020))
			rasStar(m, sp, v3(0, 1, 0), v3(0, 0, 1), 0.1, hexc(0xff3020))
			m.GlowDot(hexc(0xff4030), sp, 0.04)
		}
	}
	tower(v3(3.75, 0.3, 0.06), 0.7*g, 0.18, false)
	tower(v3(0.3, 3.75, 0.06), 0.7*g, 0.18, false)
	tower(v3(3.75, 3.75, 0.06), 0.8*g, 0.2, true)
	p := v3(3.75, 1.9, 0.06)
	m.SetMat(MatCut)
	m.BevelBox(W.At(p.X, p.Y, 0.55*g), 0.24, 0.24, 0.5*g, 0.02, brick, brick)
	m.BevelBox(W.At(p.X, p.Y, 1.15*g), 0.18, 0.18, 0.12*g, 0.02, brick, brick)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(p.X+0.185, p.Y, 1.15*g), v3(1, 0, 0), 0.01, [][2]float64{{0, 0.11}, {1, 0.11}}, 12, hexc(0x1a1a1a), true)
	m.LatheAxis(v3(p.X+0.196, p.Y, 1.15*g), v3(1, 0, 0), 0.004, [][2]float64{{0, 0.09}, {1, 0.09}}, 12, rasGold, true)
	tower(v3(p.X, p.Y, 1.27*g), 0.3*g, 0.14, true)
	m.SetMat(MatFlat)
	m.Face(hexc(0x1a1210), v3(p.X+0.242, p.Y-0.1, 0.06), v3(p.X+0.242, p.Y+0.1, 0.06), v3(p.X+0.242, p.Y+0.1, 0.36), v3(p.X+0.242, p.Y-0.1, 0.36))
	m.SetMat(MatPaint)
}

func rasOnion(m *Mesh, p V3, r, h float64, n int, twist float64, ca, cb RGB) {
	prof := [][2]float64{{0, 0.72}, {0.18, 1.0}, {0.38, 1.06}, {0.58, 0.86}, {0.78, 0.42}, {0.92, 0.12}, {1, 0.0}}
	pt := func(k, j int) V3 {
		t := prof[k][0]
		an := 2*math.Pi*float64(j)/float64(n) + twist*t
		rr := r * prof[k][1]
		return p.Add(v3(math.Cos(an)*rr, math.Sin(an)*rr, t*h))
	}
	for k := 0; k+1 < len(prof); k++ {
		for j := 0; j < n; j++ {
			col := ca
			if j%2 == 1 {
				col = cb
			}
			if k+1 == len(prof)-1 {
				m.Face(col, pt(k, j), pt(k, j+1), pt(k+1, j))
				continue
			}
			m.Face(col, pt(k, j), pt(k, j+1), pt(k+1, j+1), pt(k+1, j))
		}
	}
	m.SetMat(MatMetal)
	m.Tube(p.Add(v3(0, 0, h*0.98)), p.Add(v3(0, 0, h+r*0.9)), r*0.05, 4, rasGold)
	m.Tube(p.Add(v3(-r*0.25, 0, h+r*0.6)), p.Add(v3(r*0.25, 0, h+r*0.6)), r*0.04, 4, rasGold)
	m.SetMat(MatPaint)
}

func rasStBasil(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1.25 + 0.04*a
	pc := c.PC
	W := WorldFrame()
	brick := hexc(0xa8402e)
	white := hexc(0xf0e8d8)
	m.SetMat(MatStone)
	m.BevelBox(W.At(4, 4, 0.05), 3.85, 3.85, 0.05, 0.02, hexc(0x6a645c), hexc(0x7a746a))
	m.SetMat(MatPaint)
	m.BevelBox(W.At(4, 4, 0.18), 3.0, 3.0, 0.08, 0.02, brick.Scale(0.85), white)
	cx, cy := 4.0, 4.0
	m.SetMat(MatCut)
	m.LatheAxis(v3(cx, cy, 0.26), v3(0, 0, 1), 2.0*g, [][2]float64{{0, 1.05}, {0.45, 0.9}, {0.55, 0.76}, {1, 0.64}}, 8, brick, true)
	m.SetMat(MatPaint)
	for _, t := range []float64{0.4, 0.7, 0.98} {
		m.LatheAxis(v3(cx, cy, 0.26+2.0*g*t), v3(0, 0, 1), 0.07, [][2]float64{{0, 0.92 - 0.26*t}, {1, 0.92 - 0.26*t}}, 8, white, false)
	}
	top := 0.26 + 2.0*g
	m.LatheAxis(v3(cx, cy, top), v3(0, 0, 1), 1.6*g, [][2]float64{{0, 0.68}, {1, 0.03}}, 8, hexc(0xd8b040).Scale(0.9), true)
	for k := 0; k < 8; k++ {
		an := float64(k)*math.Pi/4 + math.Pi/8
		m.Tube(v3(cx+math.Cos(an)*0.62, cy+math.Sin(an)*0.62, top+0.05), v3(cx+math.Cos(an)*0.05, cy+math.Sin(an)*0.05, top+1.5*g), 0.025, 3, hexc(0x2a7a4a))
	}
	rasOnion(m, v3(cx, cy, top+1.55*g), 0.24, 0.5, 8, 1.2, rasGold, rasGold.Scale(0.8))
	cols := [][2]RGB{{hexc(0xc82a20), white}, {hexc(0x2a8a4a), hexc(0xe8c840)}, {hexc(0x2a5ab0), white}, {hexc(0xe0a020), hexc(0x2a8a4a)}, {hexc(0xc82a20), hexc(0x2a8a4a)}, {hexc(0x2a8a4a), white}, {hexc(0xe0a020), hexc(0xc82a20)}, {hexc(0x2a5ab0), hexc(0xe8c840)}}
	for k := 0; k < 8; k++ {
		an := float64(k)*math.Pi/4 + 0.2
		big := k%2 == 0
		d := 2.15
		if !big {
			d = 1.9
		}
		p := v3(cx+math.Cos(an)*d, cy+math.Sin(an)*d, 0.26)
		h := 1.2 * g
		r := 0.52
		if !big {
			h, r = 0.95*g, 0.38
		}
		m.SetMat(MatCut)
		m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r * 1.15}, {0.5, r}, {1, r * 0.82}}, 8, brick, true)
		m.SetMat(MatPaint)
		m.LatheAxis(p.Add(v3(0, 0, h*0.62)), v3(0, 0, 1), 0.05, [][2]float64{{0, r * 1.01}, {1, r * 1.0}}, 8, white, false)
		m.LatheAxis(p.Add(v3(0, 0, h)), v3(0, 0, 1), 0.12, [][2]float64{{0, r * 0.86}, {1, r * 0.7}}, 8, white, true)
		rasOnion(m, p.Add(v3(0, 0, h+0.12)), r*0.95, r*2.0, 10, 1.6, cols[k][0], cols[k][1])
		n := v3(math.Cos(an), math.Sin(an), 0)
		q := p.Add(n.Mul(r * 0.98)).Add(v3(0, 0, h*0.35))
		t := v3(-n.Y, n.X, 0)
		m.SetMat(MatFlat)
		m.Glow(rasWin.Scale(0.85), q.Sub(t.Mul(0.05)), q.Add(t.Mul(0.05)), q.Add(t.Mul(0.05)).Add(v3(0, 0, 0.18)), q.Sub(t.Mul(0.05)).Add(v3(0, 0, 0.18)))
		m.SetMat(MatPaint)
	}
	for i := 0; i < 3; i++ {
		m.BevelBox(W.At(6.7+float64(i)*0.12, 4, 0.2-float64(i)*0.05), 0.07, 0.6, 0.04, 0.01, white, white)
	}
	rasFlag(m, v3(7.3, 2.0, 0.1), 1.4, pc)
	rasFlag(m, v3(7.3, 6.0, 0.1), 1.4, pc)
}

var (
	rasSteel   = hexc(0x7c785a)
	rasSteelDk = hexc(0x4a4834)
	rasSteelLt = hexc(0xa09c80)
	rasGun     = hexc(0x2e2e2c)
	rasTrack   = hexc(0x2a2826)
	rasGold    = hexc(0xd8b040)
	rasRedP    = hexc(0x8e2a20)
	rasConc    = hexc(0x8c867a)
	rasConcDk  = hexc(0x6a655a)
	rasBrick   = hexc(0x7a3a2c)
	rasRoof    = hexc(0x7c2a22)
	rasWin     = hexc(0xffd890)
	rasGlass   = hexc(0x2a3c48)
	rasKhaki   = hexc(0x6a6648)
	rasKhakiDk = hexc(0x4c4a34)
	rasBoot    = hexc(0x1e1c1a)
	rasSkin    = hexc(0xc89a7a)
	rasArcB    = hexc(0x9ad8ff)
)

func rasStar(m *Mesh, o, n, up V3, r float64, col RGB) {
	n, up = n.Norm(), up.Norm()
	rt := up.Cross(n).Norm()
	o = o.Add(n.Mul(0.0025))
	pt := func(k int, rr float64) V3 {
		a := math.Pi/2 + float64(k)*math.Pi/5
		return o.Add(rt.Mul(math.Cos(a) * rr)).Add(up.Mul(math.Sin(a) * rr))
	}
	in := r * 0.4
	for k := 0; k < 10; k += 2 {
		m.Face(col, pt(k+9, in), pt(k+1, in), pt(k, r))
		m.Face(col, o, pt(k+1, in), pt(k+9, in))
	}
}

func rasStarZ(m *Mesh, o V3, r float64, col RGB) {
	rasStar(m, o, v3(0, 0, 1), v3(1, 0, 0), r, col)
}

func rasBarrel(m *Mesh, a, dir V3, l, r float64, col RGB, brake bool) V3 {
	d := dir.Norm()
	b := a.Add(d.Mul(l))
	m.SetMat(MatMetal)
	m.Tube(a, b, r, 8, col)
	m.Tube(a, a.Add(d.Mul(l*0.22)), r*1.45, 8, col.Scale(1.1))
	if brake {
		m.Tube(b.Sub(d.Mul(r*2.6)), b, r*1.55, 8, col.Scale(0.9))
	}
	m.SetMat(MatPaint)
	return b
}

func rasArcCoil(m *Mesh, p V3, h, r float64, n int, glow bool) {
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r * 0.5}, {1, r * 0.32}}, 8, rasSteelDk, false)
	for i := 0; i < n; i++ {
		t := 0.12 + 0.72*float64(i)/float64(max(1, n-1))
		rr := r * (1.15 - 0.45*t)
		col := hexc(0x5a5850)
		if i%2 == 1 {
			col = hexc(0x8a5a32)
		}
		m.LatheAxis(p.Add(v3(0, 0, h*t)), v3(0, 0, 1), r*0.16, [][2]float64{{0, rr * 0.86}, {0.35, rr}, {0.65, rr}, {1, rr * 0.86}}, 8, col, true)
	}
	top := p.Add(v3(0, 0, h))
	m.Torus(top.Add(v3(0, 0, -r*0.15)), v3(0, 0, 1), r*0.62, r*0.14, 8, 5, rasSteelLt)
	m.Sphere(top.X, top.Y, top.Z+r*0.15, r*0.42, 8, rasSteelLt)
	if glow {
		m.GlowDot(rasArcB, top.Add(v3(0, 0, r*0.15)), r*0.6)
	} else {
		m.GlowDot(rasArcB.Scale(0.7), top.Add(v3(0, 0, r*0.15)), r*0.25)
	}
	m.SetMat(MatPaint)
}

func rasLight(m *Mesh, p V3, r float64, col RGB) {
	m.GlowDot(col, p, r)
}

func rasRadSign(m *Mesh, p, n V3, r float64) {
	n = n.Norm()
	up := v3(0, 0, 1)
	rt := up.Cross(n).Norm()
	o := p.Add(n.Mul(0.003))
	a, b, cc := o.Add(up.Mul(r)), o.Add(rt.Mul(-r*0.87)).Add(up.Mul(-r*0.5)), o.Add(rt.Mul(r*0.87)).Add(up.Mul(-r*0.5))
	m.Face(hccBlack, a, b, cc)
	m.Face(hccBlack, a, cc, b)
	in := 0.78
	a2, b2, c2 := lerp3(o, a, in).Add(n.Mul(0.001)), lerp3(o, b, in).Add(n.Mul(0.001)), lerp3(o, cc, in).Add(n.Mul(0.001))
	m.Face(rasGold, a2, b2, c2)
	m.Face(rasGold, a2, c2, b2)
	q := o.Add(n.Mul(0.002))
	for k := 0; k < 3; k++ {
		an := float64(k)*2*math.Pi/3 + math.Pi/2
		d1 := rt.Mul(math.Cos(an - 0.45)).Add(up.Mul(math.Sin(an - 0.45)))
		d2 := rt.Mul(math.Cos(an + 0.45)).Add(up.Mul(math.Sin(an + 0.45)))
		m.Face(hccBlack, q.Add(d1.Mul(r*0.36)), q.Add(d2.Mul(r*0.36)), q.Add(rt.Mul(math.Cos(an)*r*0.08)).Add(up.Mul(math.Sin(an)*r*0.08)))
	}
}

func rasWallM(m *Mesh, pc RGB, mask int, fort bool) {
	m.ZBuf = true
	h := 0.75
	if fort {
		h = 1.0
	}
	ctr := v3(0.5, 0.5, 0)
	for _, q := range xgnWallDirs(mask) {
		d, l := q[0], q[1].X
		f := Frame{ctr.Add(d.Mul(l / 2)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}
		m.SetMat(MatCut)
		m.Extrude(Frame{f.O, f.Y, f.X, f.Z}, [][2]float64{{-0.2, 0}, {0.2, 0}, {0.15, h}, {-0.15, h}}, -l/2, l/2, 0.015, rasConc, rasConc.Scale(1.04))
		n := int(math.Max(1, math.Round(l/0.22)))
		for i := 0; i < n; i++ {
			t := -l/2 + l*(float64(i)+0.5)/float64(n)
			m.BevelBox(Frame{f.P(t, 0, h+0.06), f.X, f.Y, f.Z}, l/float64(n)*0.32, 0.15, 0.06, 0.012, rasConcDk, rasConc)
		}
		m.SetMat(MatPaint)
		for _, s := range []float64{-1, 1} {
			m.Face(pc, f.P(-l/2+0.02, s*0.188, h*0.42), f.P(l/2-0.02, s*0.188, h*0.42), f.P(l/2-0.02, s*0.18, h*0.52), f.P(-l/2+0.02, s*0.18, h*0.52))
		}
	}
	m.SetMat(MatCut)
	m.BevelBox(WorldFrame().At(0.5, 0.5, (h+0.16)/2), 0.21, 0.21, (h+0.16)/2, 0.03, rasConcDk, rasConc)
	m.SetMat(MatPaint)
	m.BevelBox(WorldFrame().At(0.5, 0.5, h+0.18), 0.17, 0.17, 0.03, 0.01, rasRoof, rasRoof)
	rasStarZ(m, v3(0.5, 0.5, h+0.212), 0.1, rasGold)
}

func rasGateM(m *Mesh, pc RGB, axis int, open, fort bool) {
	m.ZBuf = true
	L := float64(gateLen(BGate))
	h := 1.1
	if fort {
		h = 1.35
	}
	P := func(u, v, z float64) V3 {
		if axis == 1 {
			return v3(v, u, z)
		}
		return v3(u, v, z)
	}
	f := Frame{P(0, 0.5, 0), P(1, 0, 0), P(0, 1, 0), v3(0, 0, 1)}
	m.SetMat(MatCut)
	for _, u := range []float64{0.4, L - 0.4} {
		m.BevelBox(Frame{f.P(u, 0, h/2+0.05), f.X, f.Y, f.Z}, 0.36, 0.34, h/2+0.05, 0.04, rasConcDk, rasConc)
		m.BevelBox(Frame{f.P(u, 0, h+0.14), f.X, f.Y, f.Z}, 0.3, 0.28, 0.05, 0.02, rasRoof, rasRoof)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff4020), f.P(u, 0, h+0.24), 0.05)
		m.SetMat(MatCut)
	}
	m.BevelBox(Frame{f.P(L/2, 0, h-0.1), f.X, f.Y, f.Z}, L/2-0.1, 0.28, 0.12, 0.03, rasConcDk, rasConc)
	m.SetMat(MatPaint)
	for _, s := range []float64{-1, 1} {
		rasStar(m, f.P(L/2, s*0.285, h-0.1), f.Y.Mul(s), v3(0, 0, 1), 0.1, rasGold)
		m.Face(pc, f.P(0.1, s*0.342, h*0.55), f.P(0.7, s*0.342, h*0.55), f.P(0.7, s*0.342, h*0.66), f.P(0.1, s*0.342, h*0.66))
	}
	dz := 0.0
	if open {
		dz = h - 0.3
	}
	m.SetMat(MatGrate)
	m.BevelBox(Frame{f.P(L/2, 0, dz/2+(h-0.22)/2), f.X, f.Y, f.Z}, L/2-0.78, 0.05, math.Max(0.03, (h-0.22-dz)/2), 0.01, rasSteel, rasSteel)
	m.SetMat(MatPaint)
}

func rayHeadSec(w, f, b float64) [][2]float64 {
	return [][2]float64{{0, f}, {w * 0.74, f * 0.78}, {w, f * 0.08}, {w * 0.8, -b * 0.7}, {0, -b}, {-w * 0.8, -b * 0.7}, {-w, f * 0.08}, {-w * 0.74, f * 0.78}}
}

func ithStyle(fn func(m *Mesh, k BKind, c *SFBCtx) bool) func(m *Mesh, k BKind, c *SFBCtx) bool {
	return func(m *Mesh, k BKind, c *SFBCtx) bool {
		if !fn(m, k, c) {
			return false
		}
		ithLiftHidden(m)
		return true
	}
}

type ithFI struct {
	pi, fi int
	c, n   V3
	area   float64
	lo, hi V3
	ord    int
}

func ithDrawOrder(m *Mesh) [][]int {
	type pr struct {
		i int
		d float64
	}
	var ps []pr
	for i, pt := range m.Parts {
		if len(pt.F) == 0 {
			continue
		}
		var c V3
		n := 0
		for _, f := range pt.F {
			for _, p := range f.P {
				c = c.Add(p)
				n++
			}
		}
		ps = append(ps, pr{i, c.Mul(1 / float64(n)).Dot(viewDir)})
	}
	sort.SliceStable(ps, func(a, b int) bool {
		la, lb := m.Parts[ps[a].i].Layer, m.Parts[ps[b].i].Layer
		if la != lb {
			return la < lb
		}
		return ps[a].d < ps[b].d
	})
	ord := make([][]int, len(m.Parts))
	k := 0
	for _, p := range ps {
		F := m.Parts[p.i].F
		idx := make([]int, len(F))
		dep := make([]float64, len(F))
		for j := range idx {
			idx[j] = j
			dep[j] = centroid(F[j].P).Dot(viewDir)
		}
		sort.SliceStable(idx, func(a, b int) bool {
			return dep[idx[a]] < dep[idx[b]]
		})
		ord[p.i] = make([]int, len(F))
		for _, j := range idx {
			ord[p.i][j] = k
			k++
		}
	}
	return ord
}

func ithFaceArea(pts []V3) float64 {
	a := 0.0
	for i := 1; i+1 < len(pts); i++ {
		a += pts[i].Sub(pts[0]).Cross(pts[i+1].Sub(pts[0])).Len() / 2
	}
	return a
}

func ithInPoly(poly []V3, c, u, v, p V3) bool {
	px, py := p.Sub(c).Dot(u), p.Sub(c).Dot(v)
	in := false
	n := len(poly)
	for i, j := 0, n-1; i < n; j, i = i, i+1 {
		xi, yi := poly[i].Sub(c).Dot(u), poly[i].Sub(c).Dot(v)
		xj, yj := poly[j].Sub(c).Dot(u), poly[j].Sub(c).Dot(v)
		if (yi > py) != (yj > py) && px < (xj-xi)*(py-yi)/(yj-yi)+xi {
			in = !in
		}
	}
	return in
}

func ithHidden(m *Mesh) map[[2]int]int {
	ord := ithDrawOrder(m)
	var all []ithFI
	for pi, pt := range m.Parts {
		for fi := range pt.F {
			f := &pt.F[fi]
			if len(f.P) < 3 {
				continue
			}
			a := ithFaceArea(f.P)
			if a < 0.0003 {
				continue
			}
			lo, hi := f.P[0], f.P[0]
			for _, p := range f.P {
				lo = v3(math.Min(lo.X, p.X), math.Min(lo.Y, p.Y), math.Min(lo.Z, p.Z))
				hi = v3(math.Max(hi.X, p.X), math.Max(hi.Y, p.Y), math.Max(hi.Z, p.Z))
			}
			all = append(all, ithFI{pi, fi, centroid(f.P), faceNormal(f.P), a, lo, hi, ord[pi][fi]})
		}
	}
	var walls []int
	for i := range all {
		w := &all[i]
		if m.Parts[w.pi].F[w.fi].Alpha < 1 || w.area < 0.006 {
			continue
		}
		if w.n.Dot(viewDir) < 0 {
			w.n = w.n.Mul(-1)
		}
		if w.n.Dot(viewDir) >= 0.08 {
			walls = append(walls, i)
		}
	}
	out := map[[2]int]int{}
	const mg = 0.07
	for di := range all {
		d := &all[di]
		for _, wi := range walls {
			w := &all[wi]
			if w.ord <= d.ord || w.area < d.area*1.5 {
				continue
			}
			if d.hi.X < w.lo.X-mg || d.lo.X > w.hi.X+mg || d.hi.Y < w.lo.Y-mg || d.lo.Y > w.hi.Y+mg || d.hi.Z < w.lo.Z-mg || d.lo.Z > w.hi.Z+mg {
				continue
			}
			if math.Abs(w.n.Dot(d.n)) < 0.95 {
				continue
			}
			dist := d.c.Sub(w.c).Dot(w.n)
			if dist < 0.0008 || dist > 0.06 {
				continue
			}
			W := m.Parts[w.pi].F[w.fi].P
			u := W[1].Sub(W[0]).Norm()
			v := w.n.Cross(u).Norm()
			D := m.Parts[d.pi].F[d.fi].P
			hit := ithInPoly(W, w.c, u, v, d.c)
			for _, p := range D {
				if !hit && ithInPoly(W, w.c, u, v, lerp3(p, d.c, 0.2)) {
					hit = true
				}
			}
			if !hit || ithSolidBack(m, all, d, w.n, dist) || ithBlocked(m, all, d, w) {
				continue
			}
			out[[2]int{d.pi, d.fi}] = w.pi
			break
		}
	}
	return out
}

func ithBlocked(m *Mesh, all []ithFI, d, w *ithFI) bool {
	o := d.c.Add(viewDir.Mul(0.004))
	for i := range all {
		e := &all[i]
		if e == d || e == w {
			continue
		}
		F := &m.Parts[e.pi].F[e.fi]
		if F.Alpha < 1 {
			continue
		}
		if math.Abs(e.n.Dot(w.n)) > 0.95 {
			if de := e.c.Sub(w.c).Dot(w.n); de > -0.01 && de < 0.07 {
				continue
			}
		}
		den := e.n.Dot(viewDir)
		if math.Abs(den) < 1e-6 {
			continue
		}
		t := e.c.Sub(o).Dot(e.n) / den
		if t < 0.002 {
			continue
		}
		p := o.Add(viewDir.Mul(t))
		if p.X < e.lo.X-0.001 || p.X > e.hi.X+0.001 || p.Y < e.lo.Y-0.001 || p.Y > e.hi.Y+0.001 || p.Z < e.lo.Z-0.001 || p.Z > e.hi.Z+0.001 {
			continue
		}
		u := F.P[1].Sub(F.P[0]).Norm()
		if ithInPoly(F.P, e.c, u, e.n.Cross(u).Norm(), p) {
			return true
		}
	}
	return false
}

func ithSolidBack(m *Mesh, all []ithFI, d *ithFI, wn V3, dist float64) bool {
	for i := range all {
		e := &all[i]
		if e.pi != d.pi || e.fi == d.fi || e.area < d.area*0.6 || e.area > d.area*1.6 || math.Abs(e.n.Dot(wn)) < 0.95 {
			continue
		}
		de := e.c.Sub(d.c).Dot(wn)
		if de < 0.003 || de > 0.8 {
			continue
		}
		if e.c.Sub(d.c).Sub(wn.Mul(de)).Len() < math.Sqrt(d.area)*0.5 {
			return true
		}
	}
	return false
}

func ithLiftHidden(m *Mesh) {
	for pass := 0; pass < 3; pass++ {
		h := ithHidden(m)
		if len(h) == 0 {
			return
		}
		keys := make([][2]int, 0, len(h))
		for k := range h {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(a, b int) bool {
			if keys[a][0] != keys[b][0] {
				return keys[a][0] < keys[b][0]
			}
			return keys[a][1] < keys[b][1]
		})
		groups := map[int]*Part{}
		var order []int
		drop := map[[2]int]bool{}
		for _, k := range keys {
			wp := h[k]
			np := groups[wp]
			if np == nil {
				L := m.Parts[wp].Layer
				if pass == 2 {
					L++
				}
				np = &Part{Layer: L, NoShad: m.Parts[k[0]].NoShad}
				groups[wp] = np
				order = append(order, wp)
			}
			np.F = append(np.F, m.Parts[k[0]].F[k[1]])
			drop[k] = true
		}
		for pi, pt := range m.Parts {
			kept := pt.F[:0:0]
			for fi, f := range pt.F {
				if !drop[[2]int{pi, fi}] {
					kept = append(kept, f)
				}
			}
			pt.F = kept
		}
		sort.Ints(order)
		for _, wp := range order {
			m.Parts = append(m.Parts, groups[wp])
		}
	}
}

func ternV(c bool, a, b V3) V3 {
	if c {
		return a
	}
	return b
}

type gdmSpot struct{ x, y, z float64 }

func (b *gdmB) spots(fs []gdmFaceInfo, r float64, roofOK bool) []gdmSpot {
	var out []gdmSpot
	lim := 0.46 - r
	cand := [][2]float64{{lim, lim}, {lim, -lim}, {-lim, lim}, {lim, 0}, {0, lim}, {lim, lim * 0.5}, {lim * 0.5, lim}, {lim, -lim * 0.5}, {-lim * 0.5, lim}, {-lim, -lim}, {-lim, 0}, {0, -lim}}
	for _, c := range cand {
		if gdmFree(fs, c[0], c[1], r, 0.04) {
			out = append(out, gdmSpot{c[0], c[1], b.groundAt(fs, c[0], c[1])})
		}
	}
	if roofOK {
		for _, f := range gdmFreeRoofs(fs, 2*r+0.02) {
			for _, d := range [][2]float64{{0.25, -0.25}, {-0.25, 0.25}, {0, 0}} {
				x, y := f.c.X+d[0]*f.sx, f.c.Y+d[1]*f.sy
				if math.Abs(x-f.c.X)+r < f.sx/2 && math.Abs(y-f.c.Y)+r < f.sy/2 && gdmFree(fs, x, y, r, f.c.Z+0.005) {
					out = append(out, gdmSpot{x, y, f.c.Z})
				}
			}
		}
	}
	return out
}

func (b *gdmB) put(r float64, roofOK bool, fn func(x, y, z, s float64)) bool {
	for _, s := range []float64{1, 0.7} {
		fs := b.faces()
		sp := b.spots(fs, r*s, roofOK)
		if len(sp) > 0 {
			fn(sp[0].x, sp[0].y, sp[0].z, s)
			return true
		}
	}
	return false
}

func (b *gdmB) fed() bool {
	return b.c.F.Key == "sn_league"
}

func (b *gdmB) duv() bool {
	return b.c.F.Key == "sn_rebels"
}

func (b *gdmB) eTruck(x, y, z, s, yaw float64) {
	c, sn := math.Cos(yaw), math.Sin(yaw)
	P := func(u, v, w float64) V3 {
		return v3(x+(u*c-v*sn)*s, y+(u*sn+v*c)*s, z+w*s)
	}
	fr := func(u, v, w float64) Frame {
		f := WorldFrame().Yaw(yaw)
		f.O = P(u, v, w)
		return f
	}
	body := b.main.Scale(0.95)
	b.m.BevelBox(fr(0, 0, 0.016), 0.09*s, 0.04*s, 0.012*s, 0.004*s, b.dark.Scale(1.3), b.dark.Scale(1.4))
	b.m.BevelBox(fr(-0.02, 0, 0.045), 0.065*s, 0.038*s, 0.025*s, 0.006*s, body, body.Scale(1.08))
	b.m.BevelBox(fr(0.06, 0, 0.04), 0.03*s, 0.036*s, 0.02*s, 0.008*s, b.sec, b.sec.Scale(1.1))
	b.m.Glow(b.win, P(0.091, -0.03, 0.035), P(0.091, 0.03, 0.035), P(0.091, 0.03, 0.052), P(0.091, -0.03, 0.052))
	for _, v := range []float64{-1, 1} {
		b.m.GlowDot(hexc(0xfff0c0), P(0.091, v*0.03, 0.022), 0.006*s)
		b.m.GlowDot(hexc(0xff4030), P(-0.091, v*0.03, 0.025), 0.005*s)
		for i := 0; i < 3; i++ {
			b.m.BevelBox(fr(-0.06+float64(i)*0.04, v*0.0385, 0.045), 0.002*s, 0.002*s, 0.022*s, 0, body.Scale(0.75), body.Scale(0.75))
		}
	}
	b.m.GlowDot(b.glow.Scale(0.8), P(0, 0, 0.004), 0.03*s)
}

func (b *gdmB) eGantry(x, y, z, s, w, h float64) {
	yel := hexc(0xe8c23a)
	if b.duv() {
		yel = b.sec
	}
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			b.m.BevelBox(WorldFrame().At(x+sx*w*s, y+sy*0.05*s, z+h*s/2), 0.008*s, 0.008*s, h*s/2, 0.002, b.metal, b.metal)
		}
		b.m.Rod(v3(x+sx*w*s, y-0.05*s, z+h*s*0.4), v3(x+sx*w*s, y+0.05*s, z+h*s*0.7), 0.004*s, 0.004*s, 4, b.metal)
		b.m.Rod(v3(x+sx*w*s, y+0.05*s, z+h*s*0.4), v3(x+sx*w*s, y-0.05*s, z+h*s*0.7), 0.004*s, 0.004*s, 4, b.metal)
	}
	b.m.BevelBox(WorldFrame().At(x, y, z+h*s), (w+0.015)*s, 0.06*s, 0.012*s, 0.003, yel, yel.Scale(1.1))
	for i := 0; i < 6; i++ {
		xx := x - w*s + 2*w*s*(float64(i)+0.5)/6
		b.m.BevelBox(WorldFrame().At(xx, y, z+h*s+0.013*s), 0.01*s, 0.061*s, 0.002*s, 0, ternRGB(i%2 == 0, yel, hexc(0x23262b)), yel)
	}
	b.m.BevelBox(WorldFrame().At(x+w*s*0.3, y, z+h*s-0.02*s), 0.02*s, 0.025*s, 0.012*s, 0.003, b.dark.Scale(1.5), b.dark.Scale(1.5))
	b.m.Rod(v3(x+w*s*0.3, y, z+h*s-0.03*s), v3(x+w*s*0.3, y, z+h*s*0.45), 0.002*s, 0.002*s, 4, b.metal)
	b.m.BevelBox(WorldFrame().At(x+w*s*0.3, y, z+h*s*0.42), 0.012*s, 0.012*s, 0.01*s, 0.003, yel, yel)
	b.m.GlowDot(hexc(0xff8a30), v3(x+w*s, y+0.05*s, z+h*s+0.02*s), 0.007*s)
}

func (b *gdmB) eContainers(x, y, z, s float64) {
	cols := []RGB{b.sec, hexc(0x8a8f7c), b.main.Scale(0.9), hexc(0xc87848)}
	if b.duv() {
		cols = []RGB{b.sec, hexc(0x55684a), hexc(0x6a3c54), hexc(0x8a8a70)}
	} else if !b.fed() {
		cols = []RGB{b.sec, hexc(0x58a888), hexc(0x8a8fa8), hexc(0xc87848)}
	}
	for i, p := range [][3]float64{{0, -0.035, 0}, {0, 0.035, 0}, {0.005, -0.035, 1}} {
		c := cols[i%len(cols)]
		cx, cy, cz := x+p[0]*s, y+p[1]*s, z+p[2]*0.05*s
		b.m.BevelBox(WorldFrame().At(cx, cy, cz+0.025*s), 0.07*s, 0.03*s, 0.025*s, 0.003*s, c, c.Scale(1.1))
		for j := 0; j < 7; j++ {
			xx := cx - 0.06*s + 0.02*s*float64(j)
			for _, sy := range []float64{-1, 1} {
				b.m.Groove(v3(xx, cy+sy*0.0301*s, cz+0.004*s), v3(xx, cy+sy*0.0301*s, cz+0.046*s), v3(0, sy, 0), 0.004*s, c.Scale(0.7))
			}
		}
		b.m.BevelBox(WorldFrame().At(cx+0.0705*s, cy, cz+0.025*s), 0.002*s, 0.026*s, 0.022*s, 0, c.Scale(0.8), c.Scale(0.8))
	}
}

func (b *gdmB) eMSRack(x, y, z, s float64) {
	h := 0.3 * s
	w := 0.07 * s
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			b.m.BevelBox(WorldFrame().At(x+sx*w, y+sy*w, z+h/2), 0.007*s, 0.007*s, h/2, 0.002, b.metal, b.metal)
		}
	}
	for i := 1; i <= 3; i++ {
		zz := z + h*float64(i)/3.2
		for _, sy := range []float64{-1, 1} {
			b.m.BevelBox(WorldFrame().At(x, y+sy*w, zz), w+0.008*s, 0.012*s, 0.004*s, 0, b.dark.Scale(1.6), b.dark.Scale(1.8))
			b.m.Rod(v3(x-w, y+sy*(w+0.012*s), zz+0.02*s), v3(x+w, y+sy*(w+0.012*s), zz+0.02*s), 0.0025*s, 0.0025*s, 4, hexc(0xe8c23a))
		}
		b.m.GlowDot(hexc(0xfff4c0), v3(x+w, y+w, zz+0.01*s), 0.006*s)
	}
	leg := b.main.Scale(1.05)
	if b.duv() {
		leg = hexc(0x6f9a5c)
	}
	b.m.BevelBox(WorldFrame().At(x, y, z+h*0.72), 0.03*s, 0.03*s, 0.06*s, 0.008*s, leg, leg.Scale(1.1))
	b.m.BevelBox(WorldFrame().At(x+0.004*s, y, z+h*0.5), 0.026*s, 0.026*s, 0.02*s, 0.006*s, b.dark.Scale(1.8), b.dark.Scale(1.8))
	b.m.BevelBox(WorldFrame().At(x, y, z+h*0.3), 0.032*s, 0.034*s, 0.06*s, 0.008*s, leg, leg.Scale(1.1))
	b.m.BevelBox(WorldFrame().At(x+0.015*s, y, z+0.02*s), 0.05*s, 0.035*s, 0.02*s, 0.006*s, b.sec, b.sec.Scale(1.1))
	b.m.GlowDot(hexc(0x9af0ff), v3(x+0.02*s, y-0.04*s, z+h*0.55), 0.01*s)
}

func (b *gdmB) eRadar(x, y, z, s float64) {
	b.m.BevelBox(WorldFrame().At(x, y, z+0.015*s), 0.03*s, 0.03*s, 0.015*s, 0.005*s, b.dark.Scale(1.6), b.dark.Scale(1.7))
	b.m.Rod(v3(x, y, z+0.03*s), v3(x, y, z+0.14*s), 0.008*s, 0.006*s, 8, b.metal)
	b.m.BevelBox(WorldFrame().At(x, y, z+0.15*s).Yaw(0.6), 0.008*s, 0.07*s, 0.018*s, 0.002*s, b.main, b.main.Scale(1.1))
	rf := WorldFrame().Yaw(0.6)
	rf.O = v3(x, y, z+0.15*s)
	for i := 0; i < 5; i++ {
		zz := -0.015*s + float64(i)*0.0075*s
		b.m.Groove(rf.P(0.0085*s, -0.065*s, zz), rf.P(0.0085*s, 0.065*s, zz), rf.X, 0.002*s, b.metal)
	}
	b.dish(x+0.03*s, y+0.03*s, z+0.03*s, 0.05*s, 0.03*s, 0.7)
	b.m.GlowDot(hexc(0xff4030), v3(x, y, z+0.172*s), 0.007*s)
}

func (b *gdmB) eCooling(x, y, z, s float64) {
	r, h := 0.07*s, 0.22*s
	col := b.main.Scale(0.92)
	b.m.Lathe(x, y, z, h, [][2]float64{{0, r}, {0.15, r * 0.92}, {0.5, r * 0.7}, {0.8, r * 0.72}, {1, r * 0.8}}, 14, col, false)
	b.m.Lathe(x, y, z+h-0.008*s, 0.012*s, [][2]float64{{0, r * 0.82}, {1, r * 0.82}}, 14, b.sec, false)
	b.m.Lathe(x, y, z, 0.02*s, [][2]float64{{0, r * 1.05}, {1, r * 0.98}}, 14, b.dark.Scale(1.5), false)
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		b.m.Rod(v3(x+math.Cos(a)*r, y+math.Sin(a)*r, z), v3(x+math.Cos(a)*r*0.95, y+math.Sin(a)*r*0.95, z+0.03*s), 0.004*s, 0.004*s, 4, b.metal)
	}
	for _, t := range []float64{0.3, 0.6} {
		rr := r * (0.92 - 0.25*t)
		b.m.Lathe(x, y, z+h*t, 0.004*s, [][2]float64{{0, rr + 0.002}, {1, rr + 0.002}}, 14, col.Scale(0.75), false)
	}
	var ring []V3
	for i := 0; i < 12; i++ {
		a := float64(i) / 12 * 2 * math.Pi
		ring = append(ring, v3(x+math.Cos(a)*r*0.76, y+math.Sin(a)*r*0.76, z+h-0.004*s))
	}
	b.m.Glow(b.glow.Scale(0.5), ring...)
}

func (b *gdmB) eTransformer(x, y, z, s float64) {
	b.m.BevelBox(WorldFrame().At(x, y, z+0.006*s), 0.05*s, 0.04*s, 0.006*s, 0.002, b.dark.Scale(1.6), b.dark.Scale(1.7))
	b.m.BevelBox(WorldFrame().At(x, y, z+0.04*s), 0.035*s, 0.028*s, 0.028*s, 0.004*s, b.metal.Scale(0.9), b.metal)
	for i := 0; i < 5; i++ {
		xx := x - 0.028*s + 0.014*s*float64(i)
		for _, sy := range []float64{-1, 1} {
			b.m.BevelBox(WorldFrame().At(xx, y+sy*0.034*s, z+0.04*s), 0.002*s, 0.007*s, 0.024*s, 0, b.metal.Scale(0.8), b.metal.Scale(0.8))
		}
	}
	for i := -1; i <= 1; i++ {
		p := v3(x+float64(i)*0.02*s, y, z+0.068*s)
		b.m.Lathe(p.X, p.Y, p.Z, 0.03*s, [][2]float64{{0, 0.006 * s}, {0.25, 0.008 * s}, {0.35, 0.005 * s}, {0.55, 0.008 * s}, {0.65, 0.005 * s}, {0.85, 0.007 * s}, {1, 0.003 * s}}, 8, hexc(0xc87848), true)
	}
	b.m.BevelBox(WorldFrame().At(x+0.036*s, y, z+0.04*s), 0.001*s, 0.012*s, 0.01*s, 0, hexc(0xe8c23a), hexc(0xe8c23a))
}

func (b *gdmB) eFuelTanks(x, y, z, s float64) {
	for _, sy := range []float64{-1, 1} {
		yy := y + sy*0.035*s
		for _, sx := range []float64{-1, 1} {
			b.m.BevelBox(WorldFrame().At(x+sx*0.045*s, yy, z+0.012*s), 0.006*s, 0.028*s, 0.012*s, 0.002, b.dark.Scale(1.6), b.dark.Scale(1.6))
		}
		b.m.LatheAxis(v3(x-0.075*s, yy, z+0.045*s), v3(1, 0, 0), 0.15*s, [][2]float64{{0, 0.015 * s}, {0.06, 0.028 * s}, {0.94, 0.028 * s}, {1, 0.015 * s}}, 12, b.main.Scale(0.95), true)
		for _, t := range []float64{0.3, 0.7} {
			b.m.LatheAxis(v3(x-0.075*s+0.15*s*t, yy, z+0.045*s), v3(1, 0, 0), 0.005*s, [][2]float64{{0, 0.0295 * s}, {1, 0.0295 * s}}, 12, b.sec, false)
		}
	}
	b.m.Rod(v3(x+0.075*s, y-0.035*s, z+0.045*s), v3(x+0.095*s, y-0.035*s, z+0.045*s), 0.005*s, 0.005*s, 6, b.metal)
	b.m.Rod(v3(x+0.095*s, y-0.035*s, z+0.045*s), v3(x+0.095*s, y+0.035*s, z+0.045*s), 0.005*s, 0.005*s, 6, b.metal)
	b.m.Rod(v3(x+0.095*s, y, z+0.045*s), v3(x+0.095*s, y, z), 0.005*s, 0.005*s, 6, b.metal)
	b.m.GlowDot(hexc(0xff4030), v3(x, y+0.035*s, z+0.078*s), 0.005*s)
}

func (b *gdmB) eAmmo(x, y, z, s float64) {
	box := hexc(0x5a6648)
	if b.fed() {
		box = hexc(0x6a7a8a)
	}
	for i := 0; i < 4; i++ {
		xx, yy := x+float64(i%2)*0.04*s-0.02*s, y+float64(i/2)*0.03*s-0.015*s
		b.m.BevelBox(WorldFrame().At(xx, yy, z+0.012*s), 0.018*s, 0.013*s, 0.012*s, 0.002*s, box, box.Scale(1.15))
		b.m.BevelBox(WorldFrame().At(xx, yy-0.0131*s, z+0.012*s), 0.008*s, 0.001*s, 0.004*s, 0, hexc(0xe8c23a), hexc(0xe8c23a))
	}
	b.m.BevelBox(WorldFrame().At(x, y, z+0.034*s), 0.016*s, 0.012*s, 0.01*s, 0.002*s, box, box.Scale(1.15))
	for i := 0; i < 5; i++ {
		px, py := x+0.05*s, y-0.03*s+float64(i)*0.015*s
		b.m.Lathe(px, py, z, 0.05*s, [][2]float64{{0, 0.006 * s}, {0.7, 0.006 * s}, {1, 0.001}}, 8, hexc(0xc8a048), true)
	}
}

func (b *gdmB) eObservatory(x, y, z, s float64) {
	r := 0.05 * s
	b.m.Lathe(x, y, z, 0.04*s, [][2]float64{{0, r * 1.1}, {1, r * 1.05}}, 12, b.main.Scale(0.9), true)
	b.m.Lathe(x, y, z+0.04*s, r, [][2]float64{{0, r}, {0.4, r * 0.92}, {0.75, r * 0.66}, {1, 0.001}}, 14, b.sec.Mix(hexc(0xffffff), 0.3), false)
	b.m.BevelBox(WorldFrame().At(x+r*0.55, y, z+0.04*s+r*0.55).Pitch(-0.75), 0.005*s, 0.012*s, r*0.55, 0, b.dark, b.dark)
	b.m.Rod(v3(x+r*0.2, y, z+0.06*s), v3(x+r*0.9, y, z+0.075*s+r*0.5), 0.008*s, 0.006*s, 8, b.metal)
	b.m.GlowDot(b.glow, v3(x+r*0.92, y, z+0.077*s+r*0.5), 0.006*s)
}

func (b *gdmB) ePylon(x, y, z, s float64) {
	n := 8
	if !b.fed() && !b.duv() {
		n = 6
	}
	b.m.Lathe(x, y, z, 0.03*s, [][2]float64{{0, 0.035 * s}, {1, 0.028 * s}}, n, b.dark.Scale(1.6), true)
	b.m.Lathe(x, y, z+0.03*s, 0.16*s, [][2]float64{{0, 0.014 * s}, {0.9, 0.011 * s}, {1, 0.004 * s}}, n, b.metal, true)
	for i := 0; i < 3; i++ {
		b.m.Torus(v3(x, y, z+0.07*s+float64(i)*0.035*s), v3(0, 0, 1), 0.022*s, 0.005*s, 10, 4, ternRGB(b.duv(), hexc(0xdcb04a), hexc(0xc87848)))
	}
	b.m.GlowDot(b.glow, v3(x, y, z+0.195*s), 0.012*s)
	if b.duv() {
		b.spike(v3(x, y, z+0.19*s), v3(0, 0, 1), 0.05*s, 0.008*s, b.sec)
	}
}

func (b *gdmB) ePad(x, y, z, s float64) {
	r := 0.085 * s
	n := 12
	if !b.fed() && !b.duv() {
		n = 6
	}
	b.m.Lathe(x, y, z, 0.012*s, [][2]float64{{0, r * 1.04}, {1, r}}, n, b.dark.Scale(1.7), true)
	b.m.Lathe(x, y, z+0.0125*s, 0.001, [][2]float64{{0, r * 0.85}, {1, r * 0.78}}, n, hexc(0xe8c23a), false)
	for _, a := range []float64{0, math.Pi / 2} {
		b.m.BevelBox(WorldFrame().At(x, y, z+0.013*s).Yaw(a), r*0.55, 0.007*s, 0.001, 0, b.main.Scale(1.1), b.main.Scale(1.1))
	}
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		b.m.GlowDot(ternRGB(i%2 == 0, b.glow, hexc(0xff5030)), v3(x+math.Cos(a)*r*0.95, y+math.Sin(a)*r*0.95, z+0.016*s), 0.006*s)
	}
}

func (b *gdmB) eConveyor(x, y, z, s float64) {
	l := 0.12 * s
	b.m.BevelBox(WorldFrame().At(x, y, z+0.05*s), l, 0.018*s, 0.006*s, 0.002, b.dark.Scale(1.4), b.dark.Scale(1.2))
	b.m.BevelBox(WorldFrame().At(x, y, z+0.057*s), l, 0.015*s, 0.002*s, 0, hexc(0x2a2c30), hexc(0x2a2c30))
	for i := 0; i <= 4; i++ {
		xx := x - l + 2*l*float64(i)/4
		for _, sy := range []float64{-1, 1} {
			b.m.Rod(v3(xx, y+sy*0.016*s, z), v3(xx, y+sy*0.016*s, z+0.046*s), 0.003*s, 0.003*s, 4, b.metal)
		}
		b.m.LatheAxis(v3(xx, y-0.019*s, z+0.05*s), v3(0, 1, 0), 0.038*s, [][2]float64{{0, 0.005 * s}, {1, 0.005 * s}}, 8, b.metal.Scale(1.2), true)
	}
	for i := 0; i < 3; i++ {
		b.m.BevelBox(WorldFrame().At(x-l*0.6+float64(i)*l*0.6, y, z+0.068*s), 0.012*s, 0.011*s, 0.009*s, 0.002*s, hexc(0x6b5a48), hexc(0x7b6a58))
	}
}

func (b *gdmB) eHut(x, y, z, s float64) {
	b.box(x, y, z, 0.05*s, 0.04*s, 0.06*s, b.main.Scale(0.95))
	b.box(x, y, z+0.06*s, 0.055*s, 0.045*s, 0.008*s, b.sec)
	b.winX(x+0.051*s, y-0.025*s, y+0.025*s, z+0.038*s, 0.008*s, 2)
	b.doorY(y+0.041*s, x, z, 0.012*s, 0.035*s, b.sec)
	b.m.Rod(v3(x-0.05*s, y-0.02*s, z+0.02*s), v3(x-0.1*s, y-0.02*s, z+0.02*s), 0.006*s, 0.006*s, 6, b.metal)
	b.ventCap(x-0.02*s, y-0.01*s, z+0.068*s)
}

func (b *gdmB) eBarrierRow(x, y, z, s float64) {
	for i := 0; i < 4; i++ {
		b.barrier(x, y-0.06*s+float64(i)*0.04*s, z, math.Pi/2, b.c.F.Key)
	}
}

func gdmBExtra(b *gdmB, k BKind) {
	gdmBHand(b, k)
	defer b.edgeLine()
	yaw := 0.3
	truck := func() {
		b.put(0.06, false, func(x, y, z, s float64) {
			b.eTruck(x, y, z, s, yaw)
		})
	}
	gantry := func() {
		b.put(0.08, false, func(x, y, z, s float64) {
			b.eGantry(x, y, z, s, 0.07, 0.18)
		})
	}
	cont := func() {
		b.put(0.075, true, func(x, y, z, s float64) {
			b.eContainers(x, y, z, s)
		})
	}
	rack := func() {
		b.put(0.085, false, func(x, y, z, s float64) {
			b.eMSRack(x, y, z, s)
		})
	}
	radar := func() {
		b.put(0.05, true, func(x, y, z, s float64) {
			b.eRadar(x, y, z, s)
		})
	}
	cool := func() {
		b.put(0.075, false, func(x, y, z, s float64) {
			b.eCooling(x, y, z, s)
		})
	}
	trans := func() {
		b.put(0.055, true, func(x, y, z, s float64) {
			b.eTransformer(x, y, z, s)
		})
	}
	fuel := func() {
		b.put(0.08, true, func(x, y, z, s float64) {
			b.eFuelTanks(x, y, z, s)
		})
	}
	ammo := func() {
		b.put(0.06, true, func(x, y, z, s float64) {
			b.eAmmo(x, y, z, s)
		})
	}
	obs := func() {
		b.put(0.06, true, func(x, y, z, s float64) {
			b.eObservatory(x, y, z, s)
		})
	}
	pylon := func() {
		b.put(0.04, true, func(x, y, z, s float64) {
			b.ePylon(x, y, z, s)
		})
	}
	pad := func() {
		b.put(0.09, true, func(x, y, z, s float64) {
			b.ePad(x, y, z, s)
		})
	}
	conv := func() {
		b.put(0.12, false, func(x, y, z, s float64) {
			b.eConveyor(x, y, z, s)
		})
	}
	hut := func() {
		b.put(0.07, false, func(x, y, z, s float64) {
			b.eHut(x, y, z, s)
		})
	}
	bars := func() {
		b.put(0.07, false, func(x, y, z, s float64) {
			b.eBarrierRow(x, y, z, s)
		})
	}
	switch k {
	case BTownCenter:
		radar()
		pad()
		truck()
		trans()
	case BHouse:
		radar()
		hut()
		fuel()
	case BLumber:
		conv()
		truck()
		cont()
	case BMining:
		conv()
		truck()
		trans()
	case BMill:
		truck()
		cont()
		hut()
	case BFarm, BPasture, BFishTrap:
		hut()
		fuel()
		radar()
	case BDock:
		fuel()
		cont()
		hut()
		ammo()
	case BBarracks:
		rack()
		ammo()
		bars()
	case BStable:
		rack()
		gantry()
		truck()
		ammo()
		trans()
	case BBlacksmith:
		rack()
		cont()
		trans()
	case BMarket:
		cont()
		truck()
		gantry()
		cont()
		hut()
	case BMonastery:
		pylon()
		obs()
		radar()
		trans()
	case BUniversity:
		obs()
		radar()
		trans()
	case BSiege:
		ammo()
		gantry()
		truck()
	case BCastle, BKrepost:
		radar()
		ammo()
		pad()
		fuel()
	case BTower, BDefInf, BDefVeh, BDefAir:
		ammo()
		radar()
		bars()
	case BWonder:
		gdmWonderGrow(b)
	case BAirbase:
		pad()
		fuel()
		truck()
		radar()
		hut()
		cont()
	case BTech:
		pylon()
		trans()
		cool()
	case BShieldGen:
		pylon()
		pylon()
		trans()
	case BPowerGen:
		cool()
		trans()
		trans()
	default:
		radar()
		cont()
	}
}

func gdmWonderGrow(b *gdmB) {
	b.put(0.05, true, func(x, y, z, s float64) {
		b.eRadar(x, y, z, s)
	})
	if b.age >= 1 {
		b.put(0.05, false, func(x, y, z, s float64) {
			b.eTransformer(x, y, z, s)
		})
		b.put(0.04, false, func(x, y, z, s float64) {
			b.ePylon(x, y, z, s)
		})
	}
	if b.age >= 2 {
		b.put(0.09, false, func(x, y, z, s float64) {
			b.ePad(x, y, z, s)
		})
		b.put(0.06, false, func(x, y, z, s float64) {
			b.eTruck(x, y, z, s, 0.4)
		})
		b.put(0.04, false, func(x, y, z, s float64) {
			b.ePylon(x, y, z, s)
		})
	}
	if b.age >= 3 {
		b.put(0.075, false, func(x, y, z, s float64) {
			b.eFuelTanks(x, y, z, s)
		})
		b.put(0.06, false, func(x, y, z, s float64) {
			b.eObservatory(x, y, z, s)
		})
		b.put(0.06, false, func(x, y, z, s float64) {
			b.eAmmo(x, y, z, s)
		})
	}
}

func (b *gdmB) eBoat(x, y, z, l float64) {
	hull := b.main.Scale(0.95)
	f := WorldFrame().At(x, y, z+0.02)
	secs := [][][2]float64{secOctC(0.06, 0.03, 0.01), secOctC(0.1, 0.045, 0.015), secOctC(0.1, 0.045, 0.015), secOctC(0.02, 0.03, 0.008)}
	xs := []float64{-l * 0.5, -l * 0.35, l * 0.3, l * 0.5}
	if b.c.F.Key == "sn_council" {
		for _, s := range []float64{-1, 1} {
			b.m.LoftF(f.At(0, s*0.035, 0), xs, [][][2]float64{secOctC(0.03, 0.03, 0.008), secOctC(0.04, 0.04, 0.01), secOctC(0.04, 0.04, 0.01), secOctC(0.01, 0.02, 0.004)}, hull, true)
		}
		b.m.BevelBox(f.At(0, 0, 0.024), l*0.4, 0.05, 0.006, 0.002, b.sec, b.sec)
	} else {
		b.m.LoftF(f, xs, secs, hull, true)
		b.m.BevelBox(f.At(0, 0, 0.0235), l*0.42, 0.04, 0.002, 0, b.sec.Scale(0.8), b.sec.Scale(0.9))
	}
	for i := 1; i < 6; i++ {
		xx := -l*0.4 + l*0.8*float64(i)/6
		for _, s := range []float64{-1, 1} {
			b.m.Groove(f.P(xx, s*0.0505, -0.015), f.P(xx, s*0.0505, 0.018), v3(0, s, 0), 0.003, gdmLineCol(hull))
		}
	}
	b.m.BevelBox(f.At(-l*0.08, 0, 0.045), 0.04, 0.03, 0.02, 0.005, hull, hull.Scale(1.1))
	b.m.BevelBox(f.At(-l*0.05, 0, 0.072), 0.022, 0.026, 0.01, 0.004, hull.Scale(1.05), hull.Scale(1.1))
	b.m.Glow(b.win, f.P(-l*0.05+0.0225, -0.02, 0.066), f.P(-l*0.05+0.0225, 0.02, 0.066), f.P(-l*0.05+0.0225, 0.02, 0.077), f.P(-l*0.05+0.0225, -0.02, 0.077))
	b.m.Rod(f.P(-l*0.1, 0, 0.082), f.P(-l*0.1, 0, 0.14), 0.003, 0.002, 4, b.metal)
	b.m.BevelBox(f.At(-l*0.1, 0, 0.125), 0.003, 0.022, 0.004, 0, b.metal, b.metal)
	b.m.Lathe(f.O.X+l*0.22, f.O.Y, f.O.Z+0.025, 0.012, [][2]float64{{0, 0.018}, {1, 0.014}}, 10, b.metal.Scale(0.9), true)
	b.m.Rod(f.P(l*0.22, 0, 0.032), f.P(l*0.36, 0, 0.038), 0.004, 0.003, 6, b.metal)
	b.m.GlowDot(hexc(0xff3a30), f.P(l*0.1, 0.05, 0.03), 0.006)
	b.m.GlowDot(hexc(0x40ff70), f.P(l*0.1, -0.05, 0.03), 0.006)
	if b.duv() {
		b.spike(f.P(-l*0.05, 0, 0.082), v3(0, 0, 1), 0.04, 0.008, b.sec)
		b.m.GlowDot(hexc(0xff5e9b), f.P(-l*0.05+0.024, 0, 0.06), 0.006)
	}
}

func (b *gdmB) quay(y, s, z float64) {
	for i := 0; i < 7; i++ {
		x := -0.4 + float64(i)*0.13
		b.m.Torus(v3(x, y+s*0.004, z-0.03), v3(0, 1, 0), 0.018, 0.007, 8, 4, hexc(0x26282c))
		b.m.Lathe(x+0.06, y-s*0.025, z, 0.025, [][2]float64{{0, 0.01}, {0.5, 0.008}, {0.75, 0.012}, {1, 0.01}}, 8, b.metal.Scale(0.85), true)
		if i%2 == 0 {
			b.m.GlowDot(ternRGB(s > 0, hexc(0xff4030), hexc(0x40ff70)), v3(x, y-s*0.05, z+0.008), 0.007)
		}
	}
}

func gdmBHand(b *gdmB, k BKind) {
	fac := b.c.F.Key
	switch k {
	case BDock:
		switch fac {
		case "sn_league":
			b.quay(-0.26, 1, 0.07)
			b.quay(0.26, -1, 0.07)
			b.eBoat(0.27, 0.0, 0.0, 0.34)
		case "sn_rebels":
			b.quay(-0.29, 1, 0.07)
			b.quay(0.29, -1, 0.07)
			b.eGantry(0.36, 0, 0.0, 1, 0.06, 0.26)
		default:
			b.quay(-0.27, 1, 0.06)
			b.quay(0.27, -1, 0.06)
			b.eBoat(0.24, -0.02, 0.0, 0.3)
		}
	case BFarm, BPasture, BFishTrap:
		b.growFrames(fac)
	case BTech:
		if fac == "sn_rebels" {
			for _, p := range [][2]float64{{0, 0.27}, {-0.27, 0}, {0, -0.27}, {0.3, 0.3}, {-0.3, -0.3}, {0.3, -0.3}, {-0.3, 0.3}} {
				b.genPod(p[0], p[1], 0.13)
			}
			b.eRadar(0.3, 0, 0.17, 0.7)
		}
	case BMonastery:
		if fac == "sn_rebels" {
			for _, p := range [][2]float64{{0.27, -0.27}, {-0.27, 0.27}} {
				b.ePylon(p[0], p[1], 0.11, 1.3)
			}
			b.genPod(0.27, 0.0, 0.11)
		}
	}
}

func (b *gdmB) edgeLine() {
	fs := b.faces()
	for dir := 0; dir < 2; dir++ {
		var prev V3
		have := false
		for i := 0; i <= 11; i++ {
			u := -0.44 + 0.08*float64(i)
			x, y := 0.465, u
			if dir == 1 {
				x, y = u, 0.465
			}
			if !gdmFree(fs, x, y, 0.012, 0.045) {
				have = false
				continue
			}
			z := b.groundAt(fs, x, y)
			p := v3(x, y, z)
			b.m.Lathe(x, y, z, 0.035, [][2]float64{{0, 0.007}, {0.8, 0.007}, {0.9, 0.009}, {1, 0.006}}, 8, ternRGB(b.fed(), hexc(0xe8c23a), b.sec), true)
			if i%2 == 0 {
				b.m.GlowDot(ternRGB(b.duv(), hexc(0xff7a6a), b.glow), v3(x, y, z+0.038), 0.006)
			}
			if have {
				b.m.Rod(prev.Add(v3(0, 0, 0.022)), p.Add(v3(0, 0, 0.022)), 0.003, 0.003, 4, b.metal)
			}
			prev, have = p, true
		}
	}
}

func (b *gdmB) genPod(x, y, z float64) {
	b.stack(x, y, z, 8, math.Pi/8, b.main.Scale(0.9), [2]float64{0, 0.05}, [2]float64{0.1, 0.05}, [2]float64{0.13, 0.03}, [2]float64{0.15, 0.012})
	for i := 0; i < 3; i++ {
		b.m.Lathe(x, y, z+0.02+float64(i)*0.03, 0.008, [][2]float64{{0, 0.053}, {1, 0.053}}, 12, hexc(0xc87848), false)
	}
	b.m.GlowDot(b.glow, v3(x+0.05, y, z+0.06), 0.012)
	b.m.GlowDot(b.glow, v3(x, y+0.05, z+0.06), 0.012)
	path := []V3{v3(x, y, z+0.11), v3(x*0.6, y*0.6, z+0.16), v3(x*0.2, y*0.2, z+0.14)}
	for i := 0; i+1 < len(path); i++ {
		b.m.Rod(path[i], path[i+1], 0.01, 0.01, 6, b.metal.Scale(0.8))
	}
	if b.duv() {
		b.spike(v3(x, y, z+0.15), v3(0, 0, 1), 0.05, 0.01, b.sec)
	}
}

func (b *gdmB) growFrames(fac string) {
	lamp := hexc(0xffd8f0)
	if fac == "sn_league" {
		lamp = hexc(0xfff0c0)
	}
	switch fac {
	case "sn_council":
		for i := 0; i < 6; i++ {
			a := float64(i)*math.Pi/3 + math.Pi/6
			x, y := 0.3*math.Cos(a), 0.3*math.Sin(a)
			b.m.Rod(v3(x, y, 0.02), v3(x, y, 0.2), 0.005, 0.005, 6, b.metal)
			b.m.BevelBox(WorldFrame().At(x, y, 0.2).Yaw(a), 0.008, 0.05, 0.004, 0.001, b.metal, b.metal)
			for j := -1; j <= 1; j++ {
				b.m.GlowDot(lamp, v3(x-math.Sin(a)*0.035*float64(j), y+math.Cos(a)*0.035*float64(j), 0.193), 0.007)
			}
			b.m.Rod(v3(0, 0, 0.14), v3(x*0.7, y*0.7, 0.1), 0.004, 0.004, 4, b.metal.Scale(0.8))
		}
	default:
		ys := []float64{-0.36, -0.12, 0.12, 0.36}
		if fac == "sn_rebels" {
			ys = []float64{-0.32, 0, 0.32}
		}
		for _, y := range ys {
			for _, x := range []float64{-0.465, 0.465} {
				b.m.BevelBox(WorldFrame().At(x, y, 0.12), 0.006, 0.006, 0.1, 0.002, b.metal, b.metal)
			}
			b.m.BevelBox(WorldFrame().At(0, y, 0.22), 0.47, 0.006, 0.005, 0.001, b.metal.Scale(0.9), b.metal)
			for i := 0; i < 8; i++ {
				b.m.GlowDot(lamp, v3(-0.41+float64(i)*0.117, y, 0.212), 0.008)
			}
		}
	}
	b.put(0.06, false, func(x, y, z, s float64) {
		b.tank(x, y, z, 0.14*s, 0.05*s, b.main, b.sec)
		b.pipe(v3(x, y, z+0.02*s), v3(x-0.06*s, y, z+0.02*s), 0.006*s, b.metal)
	})
}
