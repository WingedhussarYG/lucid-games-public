package main

import (
	"math"
)

func xwmBld(m *Mesh, k BKind, c *SFBCtx) bool {
	krs := c.F != nil && c.F.Key == "krasia"
	switch k {
	case BHouse:
		xwmBPlasmaGen(m, c)
	case BLumber:
		xwmBListen(m, c, 0)
	case BMining:
		xwmBListen(m, c, 1)
	case BMill:
		xwmBListen(m, c, 2)
	case BStable:
		xwmBMachineCult(m, c)
	case BSiege:
		if krs {
			xwmBForge(m, c)
		} else {
			xwmBFactory(m, c, false)
		}
	case BSpecA:
		xwmBFactory(m, c, true)
	case BCastle:
		if krs {
			xwmBTribunal(m, c)
		} else {
			xwmBRelay(m, c)
		}
	case BAirbase:
		if krs {
			xwmBAstropath(m, c)
		} else {
			xwmBLanding(m, c)
		}
	case BDefInf:
		xwmBTurret(m, c, 0)
	case BDefVeh:
		xwmBTurret(m, c, 1)
	case BDefAir:
		xwmBTurret(m, c, 2)
	default:
		return xwmBld2(m, k, c)
	}
	return true
}

func xwmBGlowRing(m *Mesh, c V3, r, h float64, n int, col RGB) {
	for i := 0; i < n; i++ {
		a0 := float64(i) / float64(n) * 2 * math.Pi
		a1 := float64(i+1) / float64(n) * 2 * math.Pi
		p0 := c.Add(v3(math.Cos(a0)*r, math.Sin(a0)*r, 0))
		p1 := c.Add(v3(math.Cos(a1)*r, math.Sin(a1)*r, 0))
		m.Glow(col, p0, p1, p1.Add(v3(0, 0, h)), p0.Add(v3(0, 0, h)))
	}
}

func xwmBPlasmaGen(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	cx, cy := s/2, s/2
	glow := hexc(0x9fe0ff)
	if p.Krs {
		glow = hexc(0xc0a0ff)
	}
	xwmBPlinth(m, p, cx, cy, s*0.96, s*0.96, 0.1)
	xwmBBunker(m, p, cx, cy, 0.1, s*0.74, s*0.6, 0.26, p.Wall.Scale(0.95))
	z0 := 0.36
	H := 0.72 + 0.1*p.A
	r := s * 0.2
	core := hexc(0x4a4a4c)
	if p.Krs {
		core = hwiAshSilver.Scale(0.85)
	}
	m.SetMat(MatMetal)
	m.LatheAxis(v3(cx, cy, z0), v3(0, 0, 1), H, [][2]float64{{0, r * 1.18}, {0.07, r * 1.18}, {0.09, r}, {0.91, r}, {0.93, r * 1.14}, {1, r * 1.14}}, 16, core, true)
	m.SetMat(MatFlat)
	xwmBGlowRing(m, v3(cx, cy, z0+H*0.3), r*1.01, H*0.1, 16, glow)
	xwmBGlowRing(m, v3(cx, cy, z0+H*0.6), r*1.01, H*0.1, 16, glow)
	m.SetMat(MatPaint)
	for i := 0; i < 8; i++ {
		a := (float64(i) + 0.5) / 8 * 2 * math.Pi
		d := v3(math.Cos(a), math.Sin(a), 0)
		f := Frame{v3(cx, cy, z0+H/2).Add(d.Mul(r)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}
		m.BevelBox(f, 0.035, 0.03, H*0.44, 0.01, p.Roof.Scale(0.9), p.Roof)
	}
	m.LatheAxis(v3(cx, cy, z0+H), v3(0, 0, 1), r*0.7, [][2]float64{{0, r * 1.14}, {0.35, r * 1.02}, {0.75, r * 0.62}, {1, r * 0.26}}, 16, p.Roof, true)
	xwmBStack(m, p, v3(cx, cy, z0+H+r*0.6), r*0.2, 0.3+0.06*p.A, false)
	m.SetMat(MatFlat)
	m.GlowDot(glow, v3(cx, cy, z0+H+r*0.6+0.34+0.06*p.A), r*0.18)
	n := 2 + c.Age
	if n > 4 {
		n = 4
	}
	for i, q := range [][2]float64{{1, 1}, {-1, 1}, {1, -1}, {-1, -1}}[:n] {
		_ = i
		b := v3(cx+q[0]*s*0.34, cy+q[1]*s*0.34, 0.1)
		ph := 0.75 + 0.08*p.A
		m.SetMat(MatMetal)
		m.LatheAxis(b, v3(0, 0, 1), ph, [][2]float64{{0, 0.08}, {0.1, 0.07}, {0.12, 0.04}, {0.9, 0.04}, {0.92, 0.065}, {1, 0.05}}, 8, hwiGun, true)
		m.SetMat(MatFlat)
		for k := 0; k < 3; k++ {
			m.Torus(b.Add(v3(0, 0, ph*(0.3+0.2*float64(k)))), v3(0, 0, 1), 0.055, 0.014, 8, 3, glow)
		}
		m.SetMat(MatMetal)
		top := b.Add(v3(0, 0, ph*0.85))
		in := v3(cx+q[0]*r*0.9, cy+q[1]*r*0.9, z0+H*0.8)
		m.TubePath([]V3{top, top.Add(v3(-q[0]*0.08, -q[1]*0.08, 0.06)), in}, 0.022, 0.022, 6, hwiSteel)
	}
	ff := hwiWallFrame(v3(cx+r*1.0, cy+r*0.45, z0), v3(-0.4, 1, 0), v3(1, 0.4, 0))
	m.SetMat(MatPaint)
	m.BevelBox(Frame{ff.P(0, 0.02, H*0.45), ff.X, ff.Y, ff.Z}, 0.16, 0.02, 0.16, 0.01, p.Wall, p.Wall.Scale(1.05))
	xwmBEmblem(m, p, Frame{ff.O.Add(ff.Y.Mul(0.04)), ff.X, ff.Y, ff.Z}, 0, H*0.47, 0.14)
	g, _ := xwmBWall(cx, cy, s*0.74, s*0.74, 0)
	g.O.Z = 0.1
	m.SetMat(MatMetal)
	m.BevelBox(Frame{g.P(0, -0.04, 0.12), g.X, g.Y, g.Z}, 0.14, 0.04, 0.11, 0.015, hexc(0x3a3c40), hexc(0x4a4c50))
	m.GlowDot(glow, g.P(0, 0.005, 0.2), 0.02)
}

func xwmBListen(m *Mesh, c *SFBCtx, v int) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	cx, cy := s/2-0.12, s/2-0.12
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	xwmBBunker(m, p, cx, cy, 0.08, 1.12, 0.86, 0.42, p.Wall)
	th := 0.85 + 0.12*p.A
	xwmBTower(m, p, cx, cy, 0.5, 0.56, th, 0, true)
	fr, _ := xwmBWall(cx, cy, 0.56, 0.56, 1)
	fr.O.Z = 0.5
	xwmBEmblem(m, p, fr, 0, th*0.3, 0.13)
	xwmBMast(m, p, v3(cx-0.1, cy-0.05, 0.5+th+0.05), 0.55, true)
	m.SetMat(MatPaint)
	b := WorldFrame().At(cx+0.1, cy+0.12, 0.5+th+0.05)
	m.BevelBox(b.At(0, 0, 0.06), 0.1, 0.08, 0.06, 0.015, p.Roof, p.Roof)
	m.GlowDot(hexc(0xff3020), b.P(0.1, 0, 0.08), 0.015)
	if c.Age >= 1 {
		gp := v3(cx+0.32, cy+0.32, 0.5)
		m.SetMat(MatMetal)
		m.LatheAxis(gp, v3(0, 0, 1), 0.06, [][2]float64{{0, 0.11}, {1, 0.1}}, 10, hwiGun, true)
		gf := WorldFrame().At(gp.X, gp.Y, gp.Z+0.12).Yaw(math.Pi / 4)
		m.SetMat(MatPaint)
		m.BevelBox(gf.At(-0.02, 0, 0), 0.08, 0.09, 0.05, 0.015, p.Wall, p.Wall.Scale(1.05))
		hwiHeavyAutogun(m, xwmBDummy(p), gf.At(0.08, 0, 0), 1.0, c.Age >= 2)
	}
	q := v3(s*0.82, s*0.32, 0.08)
	q2 := v3(s*0.3, s*0.84, 0.08)
	switch v {
	case 0:
		xwmBCrates(m, p, q, 0.18, 4)
		m.SetMat(MatMetal)
		m.Tube(q2, q2.Add(v3(0, 0, 0.7)), 0.03, 6, hwiGun)
		m.Tube(q2.Add(v3(0, 0, 0.68)), q2.Add(v3(0.3, -0.1, 0.62)), 0.02, 5, hwiGun)
		m.Tube(q2.Add(v3(0.29, -0.1, 0.62)), q2.Add(v3(0.29, -0.1, 0.35)), 0.006, 4, hwiSteel)
		m.SetMat(MatPaint)
		m.BevelBox(WorldFrame().At(q2.X+0.29, q2.Y-0.1, q2.Z+0.3), 0.06, 0.06, 0.05, 0.01, hexc(0x4a5040), hexc(0x5a6050))
	case 1:
		m.SetMat(MatMetal)
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.Tube(q.Add(v3(d[0]*0.14, d[1]*0.14, 0)), q.Add(v3(d[0]*0.12, d[1]*0.12, 0.35)), 0.02, 5, hwiGun)
		}
		m.LatheAxis(q.Add(v3(0, 0, 0.25)), v3(0, 0, 1), 0.35, [][2]float64{{0, 0.06}, {0.6, 0.22}, {1, 0.24}}, 8, hexc(0x5a5048), true)
		m.SetMat(MatScrap)
		ore := hexc(0x8a7a58)
		for i := 0; i < 5; i++ {
			a := float64(i) * 1.3
			o := q2.Add(v3(math.Cos(a)*0.12, math.Sin(a)*0.12, 0.05))
			m.Ellipsoid(o.Add(v3(-0.06, 0, 0)), o.Add(v3(0.06, 0, 0.03)), 0.07, 6, ore.Scale(0.85+0.05*float64(i)))
		}
		m.SetMat(MatMetal)
		m.TubePath([]V3{q.Add(v3(0, 0, 0.25)), q.Add(v3(-0.1, 0.3, 0.15)), q2.Add(v3(0.2, -0.1, 0.12))}, 0.04, 0.04, 6, hwiGun)
	default:
		for _, o := range []V3{q, q.Add(v3(-0.3, 0.05, 0))} {
			m.SetMat(MatPaint)
			m.LatheAxis(o, v3(0, 0, 1), 0.62, [][2]float64{{0, 0.13}, {0.85, 0.13}, {0.95, 0.1}, {1, 0.05}}, 10, p.Wall.Scale(1.05), true)
			m.SetMat(MatMetal)
			for _, z := range []float64{0.15, 0.4} {
				m.Torus(o.Add(v3(0, 0, z)), v3(0, 0, 1), 0.133, 0.012, 10, 3, hwiGun)
			}
		}
		m.TubePath([]V3{q.Add(v3(-0.1, 0.05, 0.5)), q.Add(v3(-0.2, 0.3, 0.55)), v3(cx+0.4, cy+0.2, 0.38)}, 0.025, 0.025, 6, hwiSteel)
		xwmBCrates(m, p, q2, 0.15, 3)
	}
}

func xwmBMachineCult(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	xwmBPlinth(m, p, s/2, s/2, s*0.97, s*0.97, 0.1)
	cx, cy := s/2-0.12, s/2-0.16
	L, W := 2.2, 1.7
	H := 0.92 + 0.08*p.A
	rh := 0.72
	xwmBHall(m, p, cx, cy, 0.1, L, W, H, rh, 3, 2, false)
	ff, _ := xwmBWall(cx, cy, L, W, 0)
	ff.O.Z = 0.1
	xwmBCog(m, ff, 0, H+rh*0.34, 0.33, 10, p.Gold, p.Dark)
	if p.Krs {
		xwmBEmblem(m, p, ff, 0, H-0.03, 0.12)
	}
	for i, q := range [][2]float64{{-0.6, -0.45}, {-0.15, -0.5}} {
		xwmBStack(m, p, v3(cx+q[0], cy+q[1], 0.1+H+0.1), 0.08, 0.9+0.15*p.A-0.15*float64(i), true)
	}
	b := v3(cx+0.6, cy+W/2+0.22, 0.1)
	m.SetMat(MatMetal)
	m.BevelBox(WorldFrame().At(b.X, b.Y, b.Z+0.5), 0.05, 0.05, 0.5, 0.015, hwiGun, hwiGun.Scale(1.2))
	m.Tube(b.Add(v3(0, 0, 0.98)), b.Add(v3(0.55, 0.1, 0.8)), 0.03, 6, p.Gold.Scale(0.8))
	m.Tube(b.Add(v3(0.53, 0.1, 0.8)), b.Add(v3(0.53, 0.1, 0.45)), 0.007, 4, hwiSteel)
	m.BevelBox(WorldFrame().At(b.X+0.53, b.Y+0.1, b.Z+0.42), 0.04, 0.04, 0.03, 0.01, hwiGun, hwiGun)
	xwmBPipes(m, []V3{v3(cx-0.3, cy+W/2+0.02, 0.4), v3(cx-0.3, cy+W/2+0.12, 0.3), v3(cx+0.2, cy+W/2+0.14, 0.2)}, v3(0, 0, 1), 0.022, 3, hwiSteel)
	if c.Age >= 2 {
		xwmBTower(m, p, cx+L/2-0.05, cy-W/2+0.05, 0.1, 0.42, H+0.5, 0.45*float64(c.Age-1), true)
	}
	m.SetMat(MatPaint)
	xwmBCrates(m, p, v3(s*0.88, s*0.86, 0.1), 0.13, 3)
}

func xwmBRelay(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	xwmBPlinth(m, p, s/2, s/2, s*0.97, s*0.97, 0.12)
	cx, cy := s*0.4, s*0.4
	w := s * 0.5
	H := 1.0
	xwmBBox(m, p, cx, cy, 0.12, w, w, H, true)
	for side := 0; side < 2; side++ {
		fr, hl := xwmBWall(cx, cy, w, w, side)
		fr.O.Z = 0.12
		for _, x := range []float64{-hl * 0.8, hl * 0.8} {
			hwiButtress(m, fr, x, 0.14, H*0.9, 0.2, 0.11, p.Wall.Scale(0.94), p.Wall)
		}
		if side == 0 {
			for _, x := range []float64{-hl * 0.4, 0, hl * 0.4} {
				hwiWindow(m, fr, x, 0.36, 0.09, 0.36, p.Stone, p.Win, true)
			}
		} else {
			xwmBGate(m, p, fr, 0, 0.42, 0.55, 0)
			xwmBEmblem(m, p, fr, 0, H-0.18, 0.24)
		}
	}
	hwiCrenels(m, WorldFrame().At(cx, cy, 0.12+H+0.02), secOctC(w+0.06, w+0.06, w*0.05), 0, 4, 0.07, p.Wall, p.Wall.Scale(1.06))
	tz := 0.12 + H
	th := 1.1 + 0.25*p.A
	xwmBTower(m, p, cx-0.1, cy-0.1, tz, 0.62, th, 0, true)
	top := v3(cx-0.1, cy-0.1, tz+th+0.05)
	m.SetMat(MatMetal)
	m.LatheAxis(top, v3(0, 0, 1), 1.0+0.15*p.A, [][2]float64{{0, 0.14}, {0.2, 0.1}, {0.5, 0.05}, {1, 0.015}}, 6, hwiGun, true)
	for i, z := range []float64{0.25, 0.5, 0.72} {
		w := 0.32 - 0.08*float64(i)
		m.Tube(top.Add(v3(-w, w, z)), top.Add(v3(w, -w, z)), 0.012, 4, hwiGun)
		m.Tube(top.Add(v3(-w, -w, z)), top.Add(v3(w, w, z)), 0.012, 4, hwiGun)
	}
	m.GlowDot(hexc(0xff3020), top.Add(v3(0, 0, 1.05+0.15*p.A)), 0.04)
	nd := 1 + c.Age/2
	for i := 0; i < nd; i++ {
		a := 0.8 + float64(i)*2.2
		d := v3(math.Cos(a), math.Sin(a), 0)
		base := top.Add(d.Mul(0.06)).Add(v3(0, 0, 0.15+0.22*float64(i)))
		ax := d.Mul(0.55).Add(v3(0, 0, 0.8)).Norm()
		m.SetMat(MatMetal)
		m.Tube(base, base.Add(d.Mul(0.2)), 0.02, 5, hwiGun)
		m.SetMat(MatPaint)
		m.LatheAxis(base.Add(d.Mul(0.2)), ax, 0.12, [][2]float64{{0, 0.03}, {0.3, 0.2}, {1, 0.34}}, 14, hexc(0xb8bcc0), true)
		m.SetMat(MatMetal)
		m.Tube(base.Add(d.Mul(0.2)), base.Add(d.Mul(0.2)).Add(ax.Mul(0.3)), 0.01, 4, hwiGun)
		m.GlowDot(hexc(0xff6030), base.Add(d.Mul(0.2)).Add(ax.Mul(0.31)), 0.02)
	}
	for i, q := range [][2]float64{{s * 0.82, s * 0.3}, {s * 0.3, s * 0.82}} {
		xwmBPad(m, p, q[0], q[1], 0.16, 0.42)
		if i == 0 {
			xwmBDropPod(m, p, v3(q[0], q[1], 0.16), 0.55, true)
		}
	}
	if c.Age >= 2 {
		for _, q := range [][2]float64{{1, 0}, {0, 1}} {
			bp := v3(cx+q[0]*(w/2+0.38), cy+q[1]*(w/2+0.38), 0.12)
			wt := v3(cx+q[0]*(w/2+0.01), cy+q[1]*(w/2+0.01), 0.12+H*0.8)
			bp = bp.Add(v3(-q[1]*0.45, -q[0]*0.45, 0))
			wt = wt.Add(v3(-q[1]*0.45, -q[0]*0.45, 0))
			hwiFlyingButtress(m, bp, wt, H*0.6, 0.08, p.Wall.Scale(0.95), p.Wall)
		}
	}
}

func xwmBDropPod(m *Mesh, p xwmBP, base V3, h float64, open bool) {
	old := m.SetMat(MatPaint)
	col := p.Roof
	if p.Krs {
		col = hwiAshSilver
	}
	r := h * 0.36
	m.LatheAxis(base, v3(0, 0, 1), h, [][2]float64{{0, r * 0.5}, {0.55, r * 0.45}, {0.6, r * 0.75}, {0.75, r * 0.7}, {1, r * 0.2}}, 8, col, true)
	m.SetMat(MatMetal)
	m.LatheAxis(base.Add(v3(0, 0, h*0.98)), v3(0, 0, 1), h*0.12, [][2]float64{{0, r * 0.18}, {1, r * 0.08}}, 6, hwiGun, true)
	m.SetMat(MatPaint)
	for i := 0; i < 5; i++ {
		a := float64(i)/5*2*math.Pi + 0.3
		d := v3(math.Cos(a), math.Sin(a), 0)
		sd := v3(-d.Y, d.X, 0)
		var f Frame
		if open {
			f = Frame{base.Add(d.Mul(r * 1.5)).Add(v3(0, 0, 0.04)), d, sd, v3(0, 0, 1)}
			f = f.Pitch(-0.15)
			m.BevelBox(f, r*0.95, r*0.48, 0.02, 0.01, col, col.Scale(1.05))
			m.BevelBox(f.At(0, 0, 0.022), r*0.85, r*0.06, 0.004, 0.002, p.Trim, p.Trim)
		} else {
			f = Frame{base.Add(d.Mul(r * 0.75)).Add(v3(0, 0, h*0.32)), v3(0, 0, 1), sd, d}
			m.BevelBox(f, h*0.3, r*0.48, 0.02, 0.01, col, col.Scale(1.05))
		}
		m.SetMat(MatMetal)
		fb := Frame{base.Add(d.Mul(r * 0.7)).Add(v3(0, 0, h*0.72)), d, sd, v3(0, 0, 1)}
		m.BevelBox(fb, r*0.3, 0.012, h*0.12, 0.005, hwiGun, hwiGun)
		m.SetMat(MatPaint)
	}
	if open {
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xffd890), base.Add(v3(0, 0, h*0.3)), r*0.3)
	}
	m.SetMat(old)
}

func xwmBLanding(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	xwmBPlinth(m, p, s/2, s/2, s*0.97, s*0.97, 0.08)
	px, py := s*0.56, s*0.56
	pr := s * 0.38
	m.SetMat(MatCut)
	for i := 0; i < 8; i++ {
		a := (float64(i) + 0.5) / 8 * 2 * math.Pi
		q := v3(px+math.Cos(a)*pr*0.82, py+math.Sin(a)*pr*0.82, 0.08)
		m.BevelBox(WorldFrame().At(q.X, q.Y, 0.08+0.13), 0.08, 0.08, 0.13, 0.02, p.Wall, p.Wall)
	}
	xwmBPad(m, p, px, py, 0.42, pr)
	m.SetMat(MatMetal)
	rf := FrameAlong(v3(px+pr*0.9, py, 0.42), v3(px+pr*0.9+0.55, py, 0.08), v3(0, 0, 1))
	m.BevelBox(rf.At(0.32, 0, -0.02), 0.33, 0.28, 0.025, 0.01, hexc(0x4a4c50), hexc(0x56585c))
	tx, ty := s*0.14, s*0.14
	th := 1.3 + 0.2*p.A
	xwmBTower(m, p, tx+0.1, ty+0.1, 0.08, 0.5, th, 0, false)
	m.SetMat(MatMetal)
	m.ExtrudeZ(WorldFrame().At(tx+0.1, ty+0.1, 0.08+th), secOctC(0.72, 0.72, 0.2), 0, 0.22, 0.02, hexc(0x4a4c50), hexc(0x56585c))
	m.SetMat(MatFlat)
	xwmBGlowRing(m, v3(tx+0.1, ty+0.1, 0.08+th+0.06), 0.365, 0.1, 8, hexc(0x9ad0ff))
	m.SetMat(MatPaint)
	m.LatheAxis(v3(tx+0.1, ty+0.1, 0.08+th+0.22), v3(0, 0, 1), 0.16, [][2]float64{{0, 0.38}, {1, 0.05}}, 8, p.Roof, true)
	xwmBMast(m, p, v3(tx+0.1, ty+0.1, 0.08+th+0.36), 0.5, true)
	for i := 0; i <= min(2, c.Age); i++ {
		q := v3(s*0.12+0.36*float64(i), s*0.88, 0.08)
		m.SetMat(MatMetal)
		m.LatheAxis(q, v3(0, 0, 1), 0.42, [][2]float64{{0, 0.13}, {0.85, 0.13}, {1, 0.07}}, 10, hexc(0x5a5c50), true)
		m.SetMat(MatPaint)
		m.Torus(q.Add(v3(0, 0, 0.28)), v3(0, 0, 1), 0.133, 0.015, 10, 3, p.Roof)
	}
	xwmBPipes(m, []V3{v3(s*0.15, s*0.82, 0.3), v3(s*0.3, s*0.72, 0.2), v3(px-pr*0.5, py+pr*0.3, 0.3)}, v3(0, 0, 1), 0.02, 2, hwiSteel)
	for _, q := range [][2]float64{{s * 0.94, s * 0.2}, {s * 0.2, s * 0.94}, {s * 0.94, s * 0.94}} {
		b := v3(q[0], q[1], 0.08)
		m.SetMat(MatMetal)
		m.Tube(b, b.Add(v3(0, 0, 0.42)), 0.025, 6, hwiGun)
		m.GlowDot(hexc(0xffa030), b.Add(v3(0, 0, 0.45)), 0.04)
	}
	xwmBCrates(m, p, v3(s*0.9, s*0.6, 0.08), 0.12, 2+c.Age)
	fr, _ := xwmBWall(tx+0.1, ty+0.1, 0.5, 0.5, 1)
	fr.O.Z = 0.08
	xwmBEmblem(m, p, fr, 0, th*0.45, 0.14)
}

func xwmBFactory(m *Mesh, c *SFBCtx, heavy bool) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	xwmBPlinth(m, p, s/2, s/2, s*0.97, s*0.97, 0.1)
	cx, cy := s*0.42, s*0.36
	L, W := 2.6, 2.0
	H := 1.05 + 0.08*p.A
	rh := 0.85
	xwmBHall(m, p, cx, cy, 0.1, L, W, H, rh, 4, 2, false)
	ff, _ := xwmBWall(cx, cy, L, W, 0)
	ff.O.Z = 0.1
	cr := 0.3
	if heavy {
		cr = 0.38
	}
	xwmBCog(m, ff, 0, H+rh*0.36, cr, 12, p.Gold, p.Dark)
	for i := 0; i < 3; i++ {
		xwmBStack(m, p, v3(cx-0.9+0.4*float64(i), cy-0.6, 0.1+H+0.15), 0.09, 0.95+0.12*p.A, true)
	}
	if heavy {
		for _, y := range []float64{-W/2 + 0.12, W/2 - 0.12} {
			xwmBTower(m, p, cx+L/2+0.05, cy+y, 0.1, 0.36, H+0.6, 0.55+0.1*p.A, true)
		}
	}
	gy := cy + W/2 + 0.65
	gx0, gx1 := cx-0.85, cx+0.85
	gh := 1.05
	m.SetMat(MatMetal)
	for _, x := range []float64{gx0, gx1} {
		for _, dy := range []float64{-0.45, 0.45} {
			m.BevelBox(WorldFrame().At(x, gy+dy, 0.1+gh/2), 0.045, 0.045, gh/2, 0.012, p.Gold.Scale(0.75), p.Gold.Scale(0.85))
		}
		m.BevelBox(WorldFrame().At(x, gy, 0.1+gh), 0.05, 0.5, 0.05, 0.012, p.Gold.Scale(0.75), p.Gold.Scale(0.85))
	}
	for _, dy := range []float64{-0.45, 0.45} {
		m.BevelBox(WorldFrame().At(cx, gy+dy, 0.1+gh), 0.9, 0.04, 0.045, 0.012, hwiGun, hwiGun.Scale(1.2))
	}
	m.BevelBox(WorldFrame().At(cx+0.1, gy, 0.1+gh-0.07), 0.08, 0.5, 0.03, 0.01, hwiGun, hwiGun.Scale(1.2))
	m.Tube(v3(cx+0.1, gy, 0.1+gh-0.1), v3(cx+0.1, gy, 0.1+0.62), 0.008, 4, hwiSteel)
	hl, hw, hh := 0.62, 0.36, 0.2
	if heavy {
		hl, hw, hh = 0.72, 0.42, 0.22
	}
	hf := WorldFrame().At(cx, gy, 0.1)
	col := p.Roof
	if p.Krs {
		col = hwiAshSilver
	}
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		if heavy {
			m.Extrude(Frame{hf.P(0, d*hw, 0), hf.X, hf.Y, hf.Z}, [][2]float64{{-hl, 0.05}, {hl * 0.75, 0.05}, {hl, hh * 1.4}, {hl * 0.8, hh * 1.9}, {-hl * 0.9, hh * 1.9}, {-hl, hh * 1.2}}, -0.1, 0.1, 0.02, col, col.Scale(1.05))
		} else {
			m.BevelBox(hf.At(0, d*hw, hh*0.75), hl, 0.09, hh*0.7, 0.02, hexc(0x3a3836), hexc(0x4a4846))
		}
	}
	m.BevelBox(hf.At(-0.05, 0, hh*1.4), hl*0.85, hw-0.05, hh*0.65, 0.025, col, col.Scale(1.06))
	m.SetMat(MatMetal)
	m.BevelBox(hf.At(-0.05, 0, hh*2.1), hl*0.5, hw*0.5, 0.04, 0.01, hwiGun, hwiGun.Scale(1.2))
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xfff0a0), hf.P(hl*0.4, hw-0.02, hh*1.6), 0.05)
	m.GlowDot(hexc(0xffc060), hf.P(-hl*0.3, hw+0.02, hh*1.2), 0.035)
	xwmBCrates(m, p, v3(s*0.9, s*0.9, 0.1), 0.12, 3)
	if p.Krs {
		xwmBEmblem(m, p, ff, 0, H-0.05, 0.16)
	}
}

func xwmBForge(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	xwmBPlinth(m, p, s/2, s/2, s*0.97, s*0.97, 0.1)
	k := s / 4
	cx, cy := s*0.45, s*0.45
	xwmBHall(m, p, cx, cy-0.55*k, 0.1, 2.6*k, 1.3*k, 0.9+0.08*p.A, 0.6*k, 4, 2, false)
	xwmBHall(m, p, cx-0.35*k, cy+0.75*k, 0.1, 1.8*k, 1.0*k, 0.75, 0.5*k, 3, 1, true)
	ff, _ := xwmBWall(cx, cy-0.55*k, 2.6*k, 1.3*k, 0)
	ff.O.Z = 0.1
	xwmBEmblem(m, p, ff, 0, 0.9+0.08*p.A+0.25*k, 0.2*k)
	fx, fy := cx+0.75*k, cy+0.65*k
	fh := 1.0 + 0.15*p.A
	m.SetMat(MatCut)
	m.LatheAxis(v3(fx, fy, 0.1), v3(0, 0, 1), fh, [][2]float64{{0, 0.42 * k}, {0.12, 0.4 * k}, {0.15, 0.36 * k}, {0.8, 0.32 * k}, {0.85, 0.36 * k}, {1, 0.34 * k}}, 12, p.Wall, true)
	m.SetMat(MatFlat)
	xwmBGlowRing(m, v3(fx, fy, 0.1+0.32), 0.375*k, 0.12, 12, hexc(0xff8030))
	m.SetMat(MatPaint)
	m.LatheAxis(v3(fx, fy, 0.1+fh), v3(0, 0, 1), 0.3, [][2]float64{{0, 0.36 * k}, {1, 0.12 * k}}, 12, p.Roof, true)
	xwmBStack(m, p, v3(fx, fy, 0.1+fh+0.25), 0.1*k, 0.6+0.1*p.A, true)
	fr := hwiWallFrame(v3(fx+0.3*k, fy+0.18*k, 0), v3(-0.5, 1, 0), v3(1, 0.5, 0))
	m.SetMat(MatFlat)
	m.Glow(hexc(0xff7020), fr.P(-0.12*k, 0.05*k, 0.16), fr.P(0.12*k, 0.05*k, 0.16), fr.P(0.1*k, 0.05*k, 0.38), fr.P(-0.1*k, 0.05*k, 0.38))
	xwmBPipes(m, []V3{v3(fx-0.2*k, fy-0.3*k, 0.9), v3(fx-0.5*k, fy-0.6*k, 1.0), v3(cx-0.2*k, cy-0.5*k, 1.15)}, v3(0, 0, 1), 0.025, 2, hwiSteel)
	xwmBCrates(m, p, v3(s*0.9, s*0.18, 0.1), 0.13, 4)
	rb := v3(s*0.92, s*0.62, 0.1)
	m.SetMat(MatMetal)
	m.BevelBox(WorldFrame().At(rb.X, rb.Y, rb.Z+0.2), 0.03, 0.25, 0.2, 0.01, hwiGun, hwiGun)
	for i := 0; i < 4; i++ {
		y := rb.Y - 0.18 + 0.12*float64(i)
		m.BevelBox(WorldFrame().At(rb.X+0.04, y, rb.Z+0.24).Pitch(-1.3), 0.12, 0.018, 0.022, 0.006, hwiGun.Scale(1.3), hwiGun.Scale(1.4))
	}
}

func xwmBTurret(m *Mesh, c *SFBCtx, w int) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	cx, cy := s/2, s/2
	xwmBPlinth(m, p, cx, cy, s*0.94, s*0.94, 0.07)
	bw := s * 0.78
	bh := 0.32 + 0.08*s
	xwmBBunker(m, p, cx, cy, 0.07, bw, bw*0.74, bh, p.Wall)
	top := v3(cx, cy, 0.07+bh)
	m.SetMat(MatMetal)
	m.LatheAxis(top, v3(0, 0, 1), 0.06, [][2]float64{{0, bw * 0.32}, {1, bw * 0.3}}, 12, hwiGun, true)
	gf := WorldFrame().At(top.X, top.Y, top.Z+0.06).Yaw(math.Pi / 4)
	col := p.Roof
	if p.Krs {
		col = hwiAshSilver
	}
	ith := s * 0.5
	if s < 1.5 {
		ith = 0.7
	}
	m.SetMat(MatPaint)
	switch w {
	case 0:
		k := ith*1.2 + 0.1
		m.Extrude(gf, [][2]float64{{-0.22 * k, 0}, {0.16 * k, 0}, {0.24 * k, 0.12 * k}, {0.12 * k, 0.24 * k}, {-0.22 * k, 0.22 * k}}, -0.17*k, 0.17*k, 0.015, col, col.Scale(1.06))
		m.SetMat(MatMetal)
		m.BevelBox(gf.At(0.05*k, 0, 0.245*k), 0.06*k, 0.06*k, 0.02*k, 0.006, hwiGun, hwiGun.Scale(1.2))
		for _, y := range []float64{-0.09, 0.09} {
			hwiHeavyAutogun(m, xwmBDummy(p), gf.At(0.2*k, y*k, 0.12*k), 1.5*k, false)
		}
		m.SetMat(MatPaint)
		for _, d := range []float64{-1, 1} {
			m.Face(p.PC, gf.P(-0.2*k, d*0.171*k, 0.05*k), gf.P(0.14*k, d*0.171*k, 0.05*k), gf.P(0.14*k, d*0.171*k, 0.1*k), gf.P(-0.2*k, d*0.171*k, 0.1*k))
		}
	case 1:
		m.Extrude(Frame{gf.O, gf.X, gf.Y, gf.Z}, [][2]float64{{-0.3 * ith, 0}, {0.28 * ith, 0}, {0.34 * ith, 0.1 * ith}, {0.2 * ith, 0.26 * ith}, {-0.3 * ith, 0.26 * ith}}, -0.22*ith, 0.22*ith, 0.02, col, col.Scale(1.06))
		if p.Krs {
			for _, y := range []float64{-0.1, 0.1} {
				xwmPsycannon(m, xwmBDummy(p), gf.At(0.28*ith, y*ith, 0.13*ith), p.Gold)
			}
		} else {
			xwmLasTwin(m, xwmBDummy(p), gf.At(0.3*ith, 0, 0.13*ith), 1.6*ith+0.4, 2)
		}
		m.SetMat(MatPaint)
		for _, d := range []float64{-1, 1} {
			m.Face(p.PC, gf.P(-0.25*ith, d*0.221*ith, 0.06*ith), gf.P(0.2*ith, d*0.221*ith, 0.06*ith), gf.P(0.2*ith, d*0.221*ith, 0.12*ith), gf.P(-0.25*ith, d*0.221*ith, 0.12*ith))
		}
	default:
		xwmMissileBox(m, xwmBDummy(p), gf, col, p.Trim, 1.4*ith+0.3, 0.7)
		m.SetMat(MatMetal)
		d := top.Add(v3(-0.15*ith, -0.25*ith, 0.1))
		m.Tube(d, d.Add(v3(0, 0, 0.35*ith)), 0.015, 5, hwiGun)
		m.LatheAxis(d.Add(v3(0, 0, 0.35*ith)), v3(0.4, 0.4, 0.8).Norm(), 0.06, [][2]float64{{0, 0.02}, {0.3, 0.1 * ith}, {1, 0.16 * ith}}, 12, hexc(0xb8bcc0), true)
	}
	fr, _ := xwmBWall(cx, cy, bw, bw, 1)
	fr.O.Z = 0.07
	in := (bw - bw*0.74) / 2 * 0.45
	fr.O = fr.O.Sub(fr.Y.Mul(in))
	if s >= 1.5 {
		xwmBEmblem(m, p, fr, 0, bh*0.45, 0.12)
	}
}

func xwmBld2(m *Mesh, k BKind, c *SFBCtx) bool {
	krs := c.F != nil && c.F.Key == "krasia"
	switch k {
	case BFarm:
		xwmBFarm(m, c)
	case BDock:
		xwmBDock(m, c)
	case BBlacksmith:
		if krs {
			xwmBLibrary(m, c)
		} else {
			xwmBForge(m, c)
		}
	case BUniversity:
		if krs {
			xwmBArchive(m, c)
		} else {
			xwmBLibrary(m, c)
		}
	case BMarket:
		xwmBDepot(m, c)
	case BMonastery:
		if krs {
			xwmBVault(m, c)
		} else {
			xwmBArtifact(m, c)
		}
	case BTower:
		if krs {
			xwmBIcon(m, c)
		} else {
			xwmBWatch(m, c)
		}
	case BNursery:
		xwmBPen(m, c)
	case BSpecB:
		xwmBGiantForge(m, c)
	case BBarracks:
		if !krs {
			return false
		}
		xwmBWatchPost(m, c)
	default:
		return xwmBld3(m, k, c)
	}
	return true
}

func xwmBFarm(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	W := WorldFrame().At(s/2, s/2, 0)
	m.SetMat(MatCut)
	m.ExtrudeZ(W, secOctC(s*0.97, s*0.97, 0.1), 0, 0.05, 0.02, p.Stone.Scale(0.85), p.Stone)
	m.SetMat(MatStone)
	soil := hexc(0x5a4632)
	m.ExtrudeZ(W, secOctC(s*0.9, s*0.9, 0.08), 0.05, 0.07, 0.005, soil, soil)
	crop := hexc(0x5a8a3a)
	if p.Krs {
		crop = hexc(0x6a8a4a)
	}
	n := 6
	for i := 0; i < n; i++ {
		y := 0.3 + (s-0.6)*float64(i)/float64(n-1)
		f := WorldFrame().At(s*0.46, y, 0.07)
		m.SetMat(MatMetal)
		m.BevelBox(f.At(0, 0, 0.05), s*0.36, 0.12, 0.05, 0.015, hexc(0x4a4c50), hexc(0x56585c))
		m.SetMat(MatCloth)
		m.BevelBox(f.At(0, 0, 0.11), s*0.35, 0.1, 0.03, 0.02, crop.Scale(0.85+0.04*float64(i%3)), crop.Scale(1.1))
		if c.Age >= 2 && i%2 == 0 {
			m.SetMat(MatFlat)
			for k := -2; k <= 2; k++ {
				m.GlowDot(hexc(0xd0ff90), f.P(float64(k)*s*0.14, 0, 0.42), 0.025)
			}
		}
	}
	m.SetMat(MatMetal)
	m.Tube(v3(s*0.86, 0.25, 0.12), v3(s*0.86, s-0.25, 0.12), 0.025, 6, hwiSteel)
	gx := s * 0.3
	if c.Age >= 1 {
		gx = s * 0.55
	}
	for _, y := range []float64{0.12, s - 0.12} {
		m.BevelBox(WorldFrame().At(gx, y, 0.32), 0.035, 0.035, 0.27, 0.01, p.Gold.Scale(0.7), p.Gold.Scale(0.8))
	}
	m.BevelBox(WorldFrame().At(gx, s/2, 0.6), 0.04, s/2-0.1, 0.035, 0.01, hwiGun, hwiGun.Scale(1.2))
	m.SetMat(MatFlat)
	for i := 1; i < 6; i++ {
		m.GlowDot(hexc(0xa0d0ff).Scale(0.8), v3(gx, 0.12+(s-0.24)*float64(i)/6, 0.54), 0.018)
	}
	q := v3(s*0.12, s*0.12, 0.07)
	m.SetMat(MatPaint)
	m.BevelBox(WorldFrame().At(q.X+0.05, q.Y+0.05, q.Z+0.16), 0.16, 0.16, 0.16, 0.03, p.Wall, p.Roof)
	xwmBStack(m, p, q.Add(v3(-0.02, 0.1, 0.32)), 0.04, 0.3, false)
	m.SetMat(MatMetal)
	m.LatheAxis(q.Add(v3(0.3, -0.02, 0)), v3(0, 0, 1), 0.36, [][2]float64{{0, 0.1}, {0.85, 0.1}, {1, 0.05}}, 8, hexc(0x5a5c50), true)
	b := v3(s*0.92, s*0.92, 0.07)
	m.Tube(b, b.Add(v3(0, 0, 0.75)), 0.015, 5, hwiGun)
	hwiBanner(m, Frame{b.Add(v3(0, 0, 0.72)), v3(-0.7, 0.7, 0), v3(0.7, 0.7, 0), v3(0, 0, 1)}, 0.22, 0.4, p.PC, p.Gold)
}

func xwmBDock(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	qf := WorldFrame().At(s/2, s*0.24, 0)
	m.SetMat(MatCut)
	m.ExtrudeZ(qf, secOctC(s*0.96, s*0.44, 0.08), -0.1, 0.2, 0.02, p.Stone.Scale(0.85), p.Stone)
	fr, hl := xwmBWall(s/2, s*0.24, s*0.96, s*0.44, 1)
	for i := -3; i <= 3; i++ {
		x := float64(i) * hl * 0.28
		m.Groove(fr.P(x, 0.001, -0.1), fr.P(x, 0.001, 0.18), fr.Y, 0.012, p.Stone.Scale(0.6))
	}
	m.SetMat(MatMetal)
	px := s * 0.55
	for _, y := range []float64{s * 0.6, s * 0.8} {
		for _, dx := range []float64{-0.32, 0.32} {
			m.Tube(v3(px+dx, y, -0.1), v3(px+dx, y, 0.15), 0.04, 6, hwiGun)
		}
	}
	m.BevelBox(WorldFrame().At(px, s*0.68, 0.17), 0.4, s*0.28, 0.03, 0.01, hexc(0x4a4c50), hexc(0x5a5c60))
	for _, dx := range []float64{-0.4, 0.4} {
		m.Tube(v3(px+dx, s*0.42, 0.24), v3(px+dx, s*0.95, 0.24), 0.012, 4, p.Gold.Scale(0.8))
		for i := 0; i < 4; i++ {
			y := s*0.45 + s*0.16*float64(i)
			m.Tube(v3(px+dx, y, 0.2), v3(px+dx, y, 0.25), 0.012, 4, hwiGun)
		}
	}
	for _, q := range [][2]float64{{s * 0.15, s * 0.43}, {s * 0.95, s * 0.43}, {px - 0.35, s * 0.95}} {
		m.LatheAxis(v3(q[0], q[1], 0.18), v3(0, 0, 1), 0.1, [][2]float64{{0, 0.04}, {0.6, 0.03}, {0.8, 0.045}, {1, 0.04}}, 6, hwiGun, true)
	}
	nc := 1
	if c.Age >= 2 {
		nc = 2
	}
	for i := 0; i < nc; i++ {
		b := v3(s*0.22+0.8*float64(i), s*0.2, 0.2)
		h := 1.1 + 0.1*p.A
		m.SetMat(MatMetal)
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.Tube(b.Add(v3(d[0]*0.12, d[1]*0.12, 0)), b.Add(v3(d[0]*0.06, d[1]*0.06, h)), 0.018, 4, p.Gold.Scale(0.75))
		}
		for _, z := range []float64{0.3, 0.6, 0.9} {
			r := 0.12 - 0.06*z/h
			m.Tube(b.Add(v3(-r, -r, z)), b.Add(v3(r, r, z)), 0.01, 4, hwiGun)
			m.Tube(b.Add(v3(-r, r, z)), b.Add(v3(r, -r, z)), 0.01, 4, hwiGun)
		}
		m.BevelBox(WorldFrame().At(b.X, b.Y, b.Z+h+0.05), 0.1, 0.1, 0.06, 0.015, p.Roof, p.Roof)
		tip := b.Add(v3(0.35, 0.75, h-0.1))
		m.Tube(b.Add(v3(0, 0, h+0.03)), tip, 0.025, 5, p.Gold.Scale(0.8))
		m.Tube(b.Add(v3(0, 0, h+0.03)), b.Add(v3(-0.12, -0.25, h-0.05)), 0.025, 5, p.Gold.Scale(0.8))
		m.Tube(tip, tip.Add(v3(0, 0, -0.5)), 0.006, 4, hwiSteel)
		m.BevelBox(WorldFrame().At(tip.X, tip.Y, tip.Z-0.55), 0.06, 0.06, 0.05, 0.01, hexc(0x4a5040), hexc(0x5a6050))
	}
	tx, ty := s*0.86, s*0.24
	th := 0.9 + 0.15*p.A
	xwmBTower(m, p, tx, ty, 0.2, 0.42, th, 0, false)
	m.SetMat(MatFlat)
	xwmBGlowRing(m, v3(tx, ty, 0.2+th+0.05), 0.15, 0.14, 8, hexc(0xfff0b0))
	m.SetMat(MatPaint)
	m.LatheAxis(v3(tx, ty, 0.2+th+0.19), v3(0, 0, 1), 0.25, [][2]float64{{0, 0.24}, {1, 0.02}}, 8, p.Roof, true)
	ff, _ := xwmBWall(tx, ty, 0.42, 0.42, 0)
	ff.O.Z = 0.2
	xwmBEmblem(m, p, ff, 0, th*0.4, 0.12)
	xwmBCrates(m, p, v3(s*0.5, s*0.12, 0.2), 0.12, 3)
}

func xwmBLibrary(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.1)
	cx, cy := s*0.47, s*0.47
	w := s * 0.62
	H := 0.95
	xwmBBox(m, p, cx, cy, 0.1, w, w, H, true)
	psy := hexc(0x6ab0ff)
	for side := 0; side < 2; side++ {
		fr, hl := xwmBWall(cx, cy, w, w, side)
		fr.O.Z = 0.1
		for _, x := range []float64{-hl * 0.55, hl * 0.55} {
			hwiButtress(m, fr, x, 0.14, H*0.9, 0.16, 0.1, p.Wall.Scale(0.94), p.Wall)
		}
		if side == 0 {
			hwiWindow(m, fr, 0, 0.3, 0.16, 0.48, p.Stone, psy, true)
			for _, x := range []float64{-hl * 0.8, hl * 0.8} {
				hwiWindow(m, fr, x, 0.35, 0.07, 0.3, p.Stone, p.Win, false)
			}
		} else {
			xwmBGate(m, p, fr, 0, 0.36, 0.5, 0)
			xwmBBook(m, fr, 0, H-0.2, 0.16, p)
		}
	}
	dz := 0.1 + H + 0.02
	dr := w * 0.33
	m.SetMat(MatCut)
	m.LatheAxis(v3(cx, cy, dz), v3(0, 0, 1), 0.3, [][2]float64{{0, dr * 1.1}, {0.15, dr}, {1, dr}}, 16, p.Wall, true)
	m.SetMat(MatFlat)
	for i := 0; i < 8; i++ {
		a := float64(i)/8*2*math.Pi + 0.2
		d := v3(math.Cos(a), math.Sin(a), 0)
		sd := v3(-d.Y, d.X, 0)
		o := v3(cx, cy, dz).Add(d.Mul(dr + 0.004))
		m.Glow(psy, o.Add(sd.Mul(-0.04)).Add(v3(0, 0, 0.08)), o.Add(sd.Mul(0.04)).Add(v3(0, 0, 0.08)), o.Add(sd.Mul(0.04)).Add(v3(0, 0, 0.22)), o.Add(v3(0, 0, 0.26)), o.Add(sd.Mul(-0.04)).Add(v3(0, 0, 0.22)))
	}
	dome := p.Roof
	if p.Krs {
		dome = hexc(0x4a5060)
	}
	m.SetMat(MatPaint)
	dh := 0.45 + 0.08*p.A
	m.LatheAxis(v3(cx, cy, dz+0.3), v3(0, 0, 1), dh, [][2]float64{{0, dr * 1.06}, {0.3, dr * 0.95}, {0.6, dr * 0.72}, {0.85, dr * 0.4}, {1, dr * 0.14}}, 16, dome, true)
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		d := v3(math.Cos(a), math.Sin(a), 0)
		pts := []V3{}
		for _, q := range [][2]float64{{0, 1.07}, {0.3, 0.96}, {0.6, 0.73}, {0.85, 0.41}} {
			pts = append(pts, v3(cx, cy, dz+0.3+dh*q[0]).Add(d.Mul(dr*q[1])))
		}
		m.TubePath(pts, 0.012, 0.012, 4, p.Gold.Scale(0.8))
	}
	lt := v3(cx, cy, dz+0.3+dh)
	m.SetMat(MatMetal)
	m.LatheAxis(lt, v3(0, 0, 1), 0.2, [][2]float64{{0, 0.07}, {0.7, 0.06}, {1, 0.01}}, 8, p.Gold.Scale(0.85), true)
	m.GlowDot(psy, lt.Add(v3(0, 0, 0.1)), 0.05)
	for _, q := range [][2]float64{{1, -1}, {-1, 1}, {1, 1}} {
		if q[0] > 0 && q[1] > 0 && c.Age < 2 {
			continue
		}
		xwmBTower(m, p, cx+q[0]*w/2, cy+q[1]*w/2, 0.1, 0.32, H+0.25+0.08*p.A, 0.35+0.08*p.A, false)
	}
	m.SetMat(MatMetal)
	l := v3(s*0.88, s*0.88, 0.1)
	m.Tube(l, l.Add(v3(0, 0, 0.25)), 0.02, 5, p.Gold.Scale(0.7))
	m.BevelBox(WorldFrame().At(l.X, l.Y, l.Z+0.27).Pitch(0.4), 0.06, 0.08, 0.01, 0.004, hwiBone, hwiBone)
	xwmBCandles(m, v3(s*0.88, s*0.6, 0.1), 0.12, 5)
}

func xwmBBook(m *Mesh, fr Frame, x, z, s float64, p xwmBP) {
	old := m.SetMat(MatPaint)
	g := Frame{fr.P(x, 0.01, z), fr.X, fr.Y, fr.Z}
	blue := hexc(0x2a4a9a)
	if p.Krs {
		blue = hexc(0x5a1418)
	}
	m.Extrude(g, [][2]float64{{-s, -s * 0.35}, {0, -s * 0.5}, {s, -s * 0.35}, {s, s * 0.35}, {0, s * 0.2}, {-s, s * 0.35}}, 0, s*0.08, s*0.02, blue, blue)
	m.Extrude(g, [][2]float64{{-s * 0.9, -s * 0.26}, {0, -s * 0.4}, {s * 0.9, -s * 0.26}, {s * 0.9, s * 0.28}, {0, s * 0.14}, {-s * 0.9, s * 0.28}}, s*0.08, s*0.12, s*0.01, hwiBone, hwiBone)
	m.SetMat(MatMetal)
	m.Extrude(g, [][2]float64{{-s * 0.06, -s * 0.9}, {s * 0.06, -s * 0.9}, {s * 0.05, s * 0.7}, {0, s * 0.9}, {-s * 0.05, s * 0.7}}, s*0.12, s*0.16, s*0.01, hwiSteel, hwiSteel.Scale(1.2))
	m.Extrude(g, [][2]float64{{-s * 0.3, -s * 0.62}, {s * 0.3, -s * 0.62}, {s * 0.3, -s * 0.54}, {-s * 0.3, -s * 0.54}}, s*0.12, s*0.17, s*0.01, p.Gold, p.Gold)
	m.SetMat(old)
}

func xwmBArchive(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.1)
	cx, cy := s*0.45, s*0.45
	z := 0.1
	ws := []float64{s * 0.66, s * 0.48, s * 0.32}
	hs := []float64{0.7, 0.6 + 0.08*p.A, 0.55 + 0.1*p.A}
	for i := range ws {
		w, h := ws[i], hs[i]
		xwmBBox(m, p, cx, cy, z, w, w, h, true)
		for side := 0; side < 2; side++ {
			fr, hl := xwmBWall(cx, cy, w, w, side)
			fr.O.Z = z
			nwin := 3 - i
			for k := 0; k < nwin; k++ {
				x := -hl*0.6 + 1.2*hl*(float64(k)+0.5)/float64(nwin)
				if nwin == 1 {
					x = 0
				}
				hwiWindow(m, fr, x, h*0.32, 0.07, h*0.42, p.Stone, p.Win, false)
			}
			if i == 0 {
				if side == 1 {
					xwmBGate(m, p, fr, hl*0.55, 0.26, 0.38, 0)
				}
				m.SetMat(MatCloth)
				for _, x := range []float64{-hl * 0.85, hl * 0.85} {
					m.Face(hexc(0xd8ccaa), fr.P(x-0.06, 0.02, h-0.1), fr.P(x+0.06, 0.02, h-0.1), fr.P(x+0.06, 0.02, h-0.55), fr.P(x, 0.02, h-0.6), fr.P(x-0.06, 0.02, h-0.55))
					hwiPurity(m, fr.P(x, 0.03, h-0.12), fr.Y, 0.045)
				}
			}
		}
		if i < 2 {
			hwiCrenels(m, WorldFrame().At(cx, cy, z+h+0.02), secOctC(w+0.04, w+0.04, w*0.05), 0, 3-i, 0.06, p.Wall, p.Wall.Scale(1.06))
		}
		z += h + 0.02
	}
	m.SetMat(MatPaint)
	hwiSpire(m, v3(cx, cy, z), ws[2]*0.4, 0.7+0.1*p.A, 8, p.Roof)
	fr, _ := xwmBWall(cx, cy, ws[1], ws[1], 1)
	fr.O.Z = 0.1 + hs[0] + 0.02
	xwmBEmblem(m, p, fr, 0, hs[1]*0.75, 0.13)
	r := v3(s*0.9, s*0.7, 0.1)
	m.SetMat(MatMetal)
	m.BevelBox(WorldFrame().At(r.X, r.Y, r.Z+0.2), 0.08, 0.28, 0.2, 0.01, hexc(0x3a2e22), hexc(0x4a3e30))
	m.SetMat(MatCloth)
	for i := 0; i < 3; i++ {
		for k := 0; k < 4; k++ {
			q := r.Add(v3(0.06, -0.21+0.14*float64(k), 0.08+0.12*float64(i)))
			m.LatheAxis(q, v3(1, 0, 0), 0.05, [][2]float64{{0, 0.03}, {1, 0.03}}, 6, hexc(0xd8ccaa), true)
		}
	}
	xwmBCandles(m, v3(s*0.88, s*0.3, 0.1), 0.12, 4)
}

func xwmBDepot(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	xwmBPlinth(m, p, s/2, s/2, s*0.97, s*0.97, 0.1)
	cx, cy := s*0.42, s*0.25
	xwmBHall(m, p, cx, cy, 0.1, s*0.75, s*0.4, 0.85, 0.55, 4, 2, false)
	ff, _ := xwmBWall(cx, cy, s*0.75, s*0.4, 0)
	ff.O.Z = 0.1
	xwmBEmblem(m, p, ff, 0, 1.15, 0.17)
	cols := []RGB{hexc(0x5a6048), p.Roof.Scale(0.85), hexc(0x4a5260), hexc(0x6a5a40)}
	n := 3 + c.Age
	for i := 0; i < n; i++ {
		x := s*0.3 + 0.62*float64(i%3)
		y := s * (0.58 + 0.14*float64((i/3)%2))
		z := 0.1 + 0.25*float64(i/6)
		f := WorldFrame().At(x, y, z+0.13)
		col := cols[i%4]
		m.SetMat(MatPaint)
		m.BevelBox(f, 0.27, 0.13, 0.12, 0.012, col, col.Scale(1.08))
		m.SetMat(MatMetal)
		for k := -2; k <= 2; k++ {
			m.Groove(f.P(float64(k)*0.1, 0.131, -0.11), f.P(float64(k)*0.1, 0.131, 0.11), v3(0, 1, 0), 0.012, col.Scale(0.6))
		}
	}
	gx0, gx1 := s*0.18, s*0.86
	gy := s * 0.65
	m.SetMat(MatMetal)
	for _, x := range []float64{gx0, gx1} {
		for _, dy := range []float64{-0.32, 0.32} {
			m.BevelBox(WorldFrame().At(x, gy+dy, 0.1+0.5), 0.035, 0.035, 0.5, 0.01, p.Gold.Scale(0.75), p.Gold.Scale(0.85))
		}
	}
	for _, dy := range []float64{-0.32, 0.32} {
		m.BevelBox(WorldFrame().At((gx0+gx1)/2, gy+dy, 1.1), (gx1-gx0)/2+0.04, 0.035, 0.04, 0.01, hwiGun, hwiGun.Scale(1.2))
	}
	tx := s * 0.5
	m.BevelBox(WorldFrame().At(tx, gy, 1.06), 0.07, 0.38, 0.03, 0.01, hwiGun, hwiGun.Scale(1.2))
	m.Tube(v3(tx, gy, 1.03), v3(tx, gy, 0.75), 0.006, 4, hwiSteel)
	m.BevelBox(WorldFrame().At(tx, gy, 0.72), 0.06, 0.12, 0.025, 0.008, hexc(0xd8a818), hexc(0xd8a818))
	ctx, cty := s*0.14, s*0.86
	th := 1.4 + 0.15*p.A
	xwmBTower(m, p, ctx, cty, 0.1, 0.42, th, 0.5, true)
	for side := 0; side < 2; side++ {
		fr, _ := xwmBWall(ctx, cty, 0.42, 0.42, side)
		fr.O.Z = 0.1
		o := fr.P(0, 0.012, th-0.25)
		m.SetMat(MatPaint)
		m.LatheAxis(o, fr.Y, 0.012, [][2]float64{{0, 0.13}, {1, 0.12}}, 14, hwiBone, true)
		m.SetMat(MatMetal)
		m.Torus(o.Add(fr.Y.Mul(0.012)), fr.Y, 0.125, 0.012, 14, 3, p.Gold)
		m.Tube(o.Add(fr.Y.Mul(0.016)), o.Add(fr.Y.Mul(0.016)).Add(fr.Z.Mul(0.09)), 0.008, 4, hwiBlk)
		m.Tube(o.Add(fr.Y.Mul(0.016)), o.Add(fr.Y.Mul(0.016)).Add(fr.X.Mul(0.06)), 0.008, 4, hwiBlk)
	}
	xwmBPad(m, p, s*0.82, s*0.88, 0.14, 0.3)
	xwmBCrates(m, p, v3(s*0.82, s*0.88, 0.14), 0.1, 2)
}

func xwmBArtifact(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	cx, cy := s/2, s/2
	W := WorldFrame().At(cx, cy, 0)
	m.SetMat(MatCut)
	for i := 0; i < 3; i++ {
		w := s*0.96 - 0.32*float64(i)
		m.ExtrudeZ(W, secOctC(w, w, w*0.28), 0.1*float64(i), 0.1*float64(i+1), 0.015, p.Stone.Scale(0.9+0.04*float64(i)), p.Stone.Scale(1.02))
	}
	z := 0.3
	hw := 0.62
	ph := 1.25
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		b := v3(cx+q[0]*hw, cy+q[1]*hw, z)
		m.SetMat(MatCut)
		m.BevelBox(WorldFrame().At(b.X, b.Y, z+0.06), 0.1, 0.1, 0.06, 0.015, p.Stone, p.Stone)
		m.LatheAxis(b.Add(v3(0, 0, 0.12)), v3(0, 0, 1), ph-0.12, [][2]float64{{0, 0.06}, {0.9, 0.055}, {0.94, 0.08}, {1, 0.085}}, 8, p.Wall, true)
	}
	for side := 0; side < 2; side++ {
		fr, _ := xwmBWall(cx, cy, hw*2, hw*2, side)
		fr.O.Z = z
		m.SetMat(MatCut)
		prof := [][2]float64{{-hw, ph - 0.05}, {hw, ph - 0.05}, {hw, ph + 0.28}, {-hw, ph + 0.28}}
		arch := hwiArchH(hw*1.7, ph*0.42, 5)
		_ = prof
		g := Frame{fr.P(0, 0, ph-0.42), fr.X, fr.Y, fr.Z}
		for i := 2; i < len(arch)-1; i++ {
			a, b := arch[i], arch[i+1]
			m.BevelBox(FrameAlong(g.P(a[0], 0, a[1]), g.P(b[0], 0, b[1]), fr.Y).At(math.Hypot(b[0]-a[0], b[1]-a[1])/2, 0, 0), math.Hypot(b[0]-a[0], b[1]-a[1])/2+0.02, 0.05, 0.04, 0.01, p.Wall, p.Wall)
		}
		m.Extrude(Frame{fr.P(0, -0.03, ph), fr.X, fr.Y, fr.Z}, [][2]float64{{-hw - 0.05, 0}, {hw + 0.05, 0}, {0, 0.55}}, 0, 0.06, 0.015, p.Wall, p.Wall.Scale(1.05))
		hwiRose(m, Frame{fr.P(0, 0.03, ph), fr.X, fr.Y, fr.Z}, 0, 0.2, 0.1, p.Stone, p.Win)
	}
	m.SetMat(MatCut)
	m.ExtrudeZ(WorldFrame().At(cx, cy, z+ph), secOctC(hw*2+0.16, hw*2+0.16, 0.1), 0, 0.08, 0.015, p.Dark, p.Wall.Scale(0.9))
	m.SetMat(MatPaint)
	sh := 1.0 + 0.2*p.A
	m.LatheAxis(v3(cx, cy, z+ph+0.08), v3(0, 0, 1), sh, [][2]float64{{0, hw * 1.25}, {0.12, hw * 1.05}, {1, 0}}, 4, p.Roof, true)
	m.SetMat(MatMetal)
	m.LatheAxis(v3(cx, cy, z+ph+0.08+sh*0.95), v3(0, 0, 1), 0.25, [][2]float64{{0, 0.04}, {0.5, 0.02}, {0.6, 0.06}, {0.7, 0.02}, {1, 0.01}}, 6, p.Gold, true)
	if c.Age >= 2 {
		for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			hwiSpire(m, v3(cx+q[0]*hw, cy+q[1]*hw, z+ph+0.08), 0.07, 0.4, 6, p.Roof)
		}
	}
	xwmBStatue(m, p, v3(cx+0.2, cy-0.22, z), 1.15, math.Pi/4, hexc(0xc8c0a8), p.Gold, false)
	m.SetMat(MatPaint)
	rf := WorldFrame().At(cx-0.22, cy+0.3, z+0.12).Yaw(math.Pi / 4)
	m.BevelBox(rf, 0.16, 0.1, 0.12, 0.02, p.Gold.Scale(0.85), p.Gold)
	m.LatheAxis(rf.P(0, 0, 0.12), rf.Y, 0.001, [][2]float64{{0, 0.1}, {1, 0.1}}, 8, p.Gold, true)
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xfff0c0), rf.P(0, 0, 0.27), 0.06)
	xwmBCandles(m, v3(cx+0.62, cy-0.15, z), 0.1, 5)
	xwmBCandles(m, v3(cx-0.15, cy+0.62, z), 0.1, 5)
	for _, q := range [][2]float64{{s * 0.92, s * 0.12}, {s * 0.12, s * 0.92}} {
		b := v3(q[0], q[1], 0.1)
		m.SetMat(MatMetal)
		m.Tube(b, b.Add(v3(0, 0, 1.0)), 0.015, 5, hwiGun)
		hwiBanner(m, Frame{b.Add(v3(0, 0, 0.95)), v3(-0.7, 0.7, 0), v3(0.7, 0.7, 0), v3(0, 0, 1)}, 0.24, 0.55, p.PC, p.Gold)
	}
}

func xwmBVault(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	cx, cy := s*0.47, s*0.47
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.12)
	w := s * 0.58
	H := 0.75
	xwmBBox(m, p, cx, cy, 0.12, w, w, H, true)
	m.SetMat(MatMetal)
	rf := WorldFrame().At(cx, cy, 0.12+H+0.02).Pitch(math.Pi / 2)
	m.LoftF(rf, []float64{0, 0.35, 0.42}, [][][2]float64{secOctC(w+0.06, w+0.06, 0.1), secOctC(w*0.5, w*0.5, 0.08), secOctC(w*0.46, w*0.46, 0.07)}, hwiAshSilver.Scale(0.8), true)
	for side := 0; side < 2; side++ {
		fr, _ := xwmBWall(cx, cy, w, w, side)
		fr.O.Z = 0.12
		if side == 0 {
			o := fr.P(0, 0.02, 0.42)
			m.SetMat(MatMetal)
			m.LatheAxis(o, fr.Y, 0.05, [][2]float64{{0, 0.36}, {0.4, 0.34}, {1, 0.3}}, 20, hwiAshSilver.Scale(0.9), true)
			m.Torus(o.Add(fr.Y.Mul(0.05)), fr.Y, 0.25, 0.025, 20, 4, p.Gold)
			for i := 0; i < 6; i++ {
				a := float64(i) / 6 * math.Pi
				d := fr.X.Mul(math.Cos(a)).Add(fr.Z.Mul(math.Sin(a)))
				m.Tube(o.Add(fr.Y.Mul(0.06)).Sub(d.Mul(0.24)), o.Add(fr.Y.Mul(0.06)).Add(d.Mul(0.24)), 0.018, 4, hwiGun)
			}
			m.LatheAxis(o.Add(fr.Y.Mul(0.05)), fr.Y, 0.05, [][2]float64{{0, 0.07}, {1, 0.05}}, 10, p.Gold, true)
			for _, d := range []float64{-1, 1} {
				a := o.Add(fr.Y.Mul(0.09)).Add(fr.X.Mul(-0.3 * d)).Add(fr.Z.Mul(0.3))
				b := o.Add(fr.Y.Mul(0.09)).Add(fr.X.Mul(0.3 * d)).Add(fr.Z.Mul(-0.3))
				for k := 0; k < 7; k++ {
					q := lerp3(a, b, (float64(k)+0.5)/7)
					m.Torus(q, b.Sub(a).Norm().Cross(fr.Y).Norm(), 0.035, 0.01, 6, 3, hwiGun.Scale(1.4))
				}
			}
			hwiPurity(m, o.Add(fr.Y.Mul(0.1)).Add(fr.Z.Mul(0.12)), fr.Y, 0.07)
			hwiPurity(m, o.Add(fr.Y.Mul(0.1)).Add(fr.X.Mul(0.2)), fr.Y, 0.055)
		} else {
			xwmBEmblem(m, p, fr, 0, H*0.55, 0.22)
		}
	}
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		b := v3(cx+q[0]*(w/2+0.22), cy+q[1]*(w/2+0.22), 0.12)
		ph := 0.7 + 0.1*p.A
		m.SetMat(MatCut)
		m.BevelBox(WorldFrame().At(b.X, b.Y, b.Z+0.06), 0.09, 0.09, 0.06, 0.015, p.Stone, p.Stone)
		m.SetMat(MatMetal)
		m.LatheAxis(b.Add(v3(0, 0, 0.12)), v3(0, 0, 1), ph, [][2]float64{{0, 0.05}, {0.8, 0.04}, {0.85, 0.07}, {1, 0.06}}, 6, hwiAshSilver.Scale(0.85), true)
		m.SetMat(MatCrystal)
		m.LatheAxis(b.Add(v3(0, 0, 0.12+ph)), v3(0, 0, 1), 0.22, [][2]float64{{0, 0.02}, {0.4, 0.06}, {1, 0}}, 6, hwiPsy, true)
		m.SetMat(MatFlat)
		m.GlowDot(hwiPsy, b.Add(v3(0, 0, 0.22+ph)), 0.06)
	}
}

func xwmBWatch(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	cx, cy := s/2, s/2
	xwmBPlinth(m, p, cx, cy, s*0.96, s*0.96, 0.08)
	th := 1.55 + 0.15*p.A
	xwmBTower(m, p, cx, cy, 0.08, 0.56, th, 0, false)
	top := 0.08 + th + 0.05
	m.SetMat(MatCut)
	W := WorldFrame().At(cx, cy, top)
	m.LoftF(W.At(0, 0, -0.18).Pitch(math.Pi/2), []float64{0, 0.18}, [][][2]float64{secOctC(0.6, 0.6, 0.17), secOctC(0.82, 0.82, 0.24)}, p.Wall.Scale(0.95), false)
	m.ExtrudeZ(W, secOctC(0.82, 0.82, 0.24), 0, 0.05, 0.01, p.Dark, p.Wall.Scale(0.9))
	hwiCrenels(m, W.At(0, 0, 0.05), secOctC(0.8, 0.8, 0.23), 0, 1, 0.065, p.Wall, p.Wall.Scale(1.06))
	gf := W.At(0.05, 0.05, 0.2).Yaw(math.Pi / 4)
	m.SetMat(MatPaint)
	m.BevelBox(gf.At(-0.05, 0, 0), 0.1, 0.09, 0.06, 0.015, p.Roof, p.Roof)
	hwiHeavyAutogun(m, xwmBDummy(p), gf.At(0.06, 0, 0.0), 1.2, c.Age >= 2)
	b := W.P(-0.25, -0.25, 0.05)
	m.SetMat(MatMetal)
	m.Tube(b, b.Add(v3(0, 0, 0.55)), 0.012, 5, hwiGun)
	m.SetMat(MatCloth)
	m.Face(p.PC, b.Add(v3(0, 0, 0.54)), b.Add(v3(0.16, 0.1, 0.52)), b.Add(v3(0.16, 0.1, 0.4)), b.Add(v3(0, 0, 0.4)))
	fr, _ := xwmBWall(cx, cy, 0.56, 0.56, 1)
	fr.O.Z = 0.08
	xwmBEmblem(m, p, fr, 0, th*0.3, 0.12)
}

func xwmBIcon(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	cx, cy := s/2, s/2
	W := WorldFrame().At(cx, cy, 0)
	m.SetMat(MatCut)
	m.ExtrudeZ(W, secOctC(s*0.96, s*0.96, 0.25), 0, 0.08, 0.015, p.Stone.Scale(0.88), p.Stone)
	m.ExtrudeZ(W, secOctC(s*0.7, s*0.7, 0.18), 0.08, 0.18, 0.015, p.Stone, p.Stone.Scale(1.05))
	ph := 1.0 + 0.15*p.A
	pw := 0.34
	m.ExtrudeZ(W, secOctC(0.46, 0.46, 0.13), 0.18, 0.32, 0.015, p.Stone, p.Stone.Scale(1.05))
	m.LoftF(W.At(0, 0, 0.32).Pitch(math.Pi/2), []float64{0, ph}, [][][2]float64{secOctC(pw, pw, 0.1), secOctC(pw*0.82, pw*0.82, 0.08)}, p.Wall, true)
	m.ExtrudeZ(W, secOctC(0.46, 0.46, 0.13), 0.32+ph, 0.4+ph, 0.015, p.Dark, p.Wall.Scale(0.9))
	for side := 0; side < 2; side++ {
		fr, _ := xwmBWall(cx, cy, pw*0.9, pw*0.9, side)
		fr.O.Z = 0.32
		xwmBEmblem(m, p, fr, 0, ph*0.6, 0.1)
		hwiPurity(m, fr.P(0, 0.01, ph*0.3), fr.Y, 0.04)
		m.SetMat(MatPaint)
		m.BevelBox(Frame{fr.P(0, 0.0, ph*0.86), fr.X, fr.Y, fr.Z}, pw*0.36, 0.012, 0.025, 0.005, p.Trim, p.Trim)
	}
	xwmBStatue(m, p, v3(cx, cy, 0.4+ph), 0.62, math.Pi/4, hwiAshSilver, p.Gold, true)
	xwmBBrazier(m, p, v3(cx+s*0.36, cy-s*0.3, 0.08), 0.32, hwiPsy)
	xwmBBrazier(m, p, v3(cx-s*0.3, cy+s*0.36, 0.08), 0.32, hwiPsy)
}

func xwmBld3(m *Mesh, k BKind, c *SFBCtx) bool {
	krs := c.F != nil && c.F.Key == "krasia"
	switch k {
	case BWonder:
		if krs {
			xwmBEmperor(m, c)
		} else {
			xwmBFortress(m, c)
		}
	default:
		return false
	}
	return true
}

func xwmBPen(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	W := WorldFrame().At(s/2, s/2, 0)
	m.SetMat(MatCut)
	m.ExtrudeZ(W, secOctC(s*0.97, s*0.97, 0.1), 0, 0.05, 0.02, p.Stone.Scale(0.85), p.Stone)
	m.SetMat(MatStone)
	m.ExtrudeZ(W, secOctC(s*0.9, s*0.9, 0.08), 0.05, 0.065, 0.005, hexc(0x5a4a38), hexc(0x5a4a38))
	in := 0.14
	pts := [][2]float64{{in, in}, {s - in, in}, {s - in, s - in}, {in, s - in}}
	m.SetMat(MatMetal)
	post := hexc(0x4a4846)
	for i := range pts {
		a, b := pts[i], pts[(i+1)%4]
		l := math.Hypot(b[0]-a[0], b[1]-a[1])
		n := int(l / 0.45)
		for k := 0; k <= n; k++ {
			t := float64(k) / float64(n)
			x, y := a[0]+(b[0]-a[0])*t, a[1]+(b[1]-a[1])*t
			if i == 1 && math.Abs(y-s/2) < 0.3 {
				continue
			}
			m.Tube(v3(x, y, 0.05), v3(x, y, 0.42), 0.022, 5, post)
		}
		for _, z := range []float64{0.2, 0.36} {
			if i == 1 {
				m.Tube(v3(a[0], a[1], z), v3(a[0], s/2-0.3, z), 0.014, 4, post)
				m.Tube(v3(a[0], s/2+0.3, z), v3(b[0], b[1], z), 0.014, 4, post)
			} else {
				m.Tube(v3(a[0], a[1], z), v3(b[0], b[1], z), 0.014, 4, post)
			}
		}
	}
	gx := s - in
	for _, d := range []float64{-1, 1} {
		m.BevelBox(WorldFrame().At(gx, s/2+d*0.32, 0.38), 0.04, 0.04, 0.33, 0.01, p.Wall, p.Wall)
	}
	m.BevelBox(WorldFrame().At(gx, s/2, 0.72), 0.05, 0.4, 0.04, 0.01, p.Roof, p.Roof)
	hwiSkull(m, v3(gx+0.05, s/2, 0.72), v3(1, 0, 0), 0.06, hwiBone)
	sl := 1.1 + 0.1*p.A
	xwmBHall(m, p, 0.2+sl/2, 0.68, 0.065, sl, 0.85, 0.55, 0.42, 2, 1, false)
	m.SetMat(MatCut)
	m.BevelBox(WorldFrame().At(s*0.66, s*0.72, 0.12), 0.45, 0.1, 0.06, 0.02, p.Stone, p.Stone.Scale(1.05))
	m.SetMat(MatFlat)
	m.Face(hexc(0x3a4a58), v3(s*0.66-0.42, s*0.72-0.07, 0.181), v3(s*0.66+0.42, s*0.72-0.07, 0.181), v3(s*0.66+0.42, s*0.72+0.07, 0.181), v3(s*0.66-0.42, s*0.72+0.07, 0.181))
	m.SetMat(MatCloth)
	hay := hexc(0xa08a48)
	for i := 0; i < 4; i++ {
		a := float64(i) * 1.7
		o := v3(s*0.3+math.Cos(a)*0.12, s*0.82+math.Sin(a)*0.1, 0.08)
		m.Ellipsoid(o.Add(v3(-0.1, 0, 0)), o.Add(v3(0.1, 0, 0.04)), 0.09, 6, hay.Scale(0.9+0.05*float64(i)))
	}
	m.SetMat(MatMetal)
	q := v3(s*0.85, s*0.18, 0.065)
	m.LatheAxis(q, v3(0, 0, 1), 0.6, [][2]float64{{0, 0.15}, {0.75, 0.15}, {0.9, 0.12}, {1, 0.05}}, 10, hexc(0x5a5c50), true)
	m.SetMat(MatPaint)
	m.Torus(q.Add(v3(0, 0, 0.35)), v3(0, 0, 1), 0.153, 0.015, 10, 3, p.Roof)
}

func xwmBGiantForge(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	xwmBPlinth(m, p, s/2, s/2, s*0.97, s*0.97, 0.12)
	gh := 3.3 + 0.2*p.A
	in := 0.42
	ys := []float64{in, s - in}
	xs := []float64{in, s - in}
	frame := p.Gold.Scale(0.72)
	for _, x := range xs {
		for _, y := range ys {
			m.SetMat(MatMetal)
			for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
				m.Tube(v3(x+d[0]*0.13, y+d[1]*0.13, 0.12), v3(x+d[0]*0.13, y+d[1]*0.13, gh), 0.025, 4, frame)
			}
			nz := 6
			for k := 1; k <= nz; k++ {
				z := 0.12 + (gh-0.12)*float64(k)/float64(nz)
				z0 := 0.12 + (gh-0.12)*float64(k-1)/float64(nz)
				m.BevelBox(WorldFrame().At(x, y, z), 0.15, 0.15, 0.02, 0.006, hwiGun, hwiGun.Scale(1.2))
				m.Tube(v3(x+0.13, y-0.13, z0), v3(x+0.13, y+0.13, z), 0.012, 4, frame)
				m.Tube(v3(x+0.13, y+0.13, z0), v3(x-0.13, y+0.13, z), 0.012, 4, frame)
			}
			m.SetMat(MatFlat)
			m.GlowDot(hexc(0xff3020), v3(x, y, gh+0.05), 0.04)
		}
	}
	m.SetMat(MatMetal)
	for _, x := range xs {
		m.BevelBox(WorldFrame().At(x, s/2, gh+0.04), 0.07, s/2-in+0.15, 0.06, 0.012, hwiGun, hwiGun.Scale(1.2))
	}
	tx := s/2 + 0.2
	m.BevelBox(WorldFrame().At(tx, s/2, gh+0.13), s/2-in+0.15, 0.08, 0.05, 0.012, p.Gold.Scale(0.85), p.Gold)
	m.BevelBox(WorldFrame().At(tx, s/2+0.3, gh+0.06), 0.12, 0.1, 0.06, 0.012, hwiGun, hwiGun.Scale(1.2))
	m.Tube(v3(tx, s/2+0.3, gh), v3(tx, s/2+0.3, gh-0.9+0.2*p.A), 0.01, 4, hwiSteel)
	for _, z := range []float64{1.2, 2.2} {
		m.BevelBox(WorldFrame().At(s-in, s/2, z), 0.12, s/2-in-0.1, 0.02, 0.006, hexc(0x4a4c50), hexc(0x5a5c60))
		m.BevelBox(WorldFrame().At(s/2, s-in, z+0.3), s/2-in-0.1, 0.12, 0.02, 0.006, hexc(0x4a4c50), hexc(0x5a5c60))
	}
	col := p.Roof
	if p.Krs {
		col = hwiAshSilver
	}
	cx, cy := s/2, s/2
	dk := hexc(0x3a3a3c)
	for _, d := range []float64{-1, 1} {
		hip := v3(cx-0.05, cy+d*0.42, 1.7)
		knee := v3(cx+0.2, cy+d*0.5, 0.95)
		ank := v3(cx-0.02, cy+d*0.5, 0.32)
		m.SetMat(MatMetal)
		m.HDLimb(hip, knee, v3(1, 0, 0), 0.16, 0.18, 0.13, 0.15, 0.14, 0.16, 0.03, dk)
		m.HDLimb(knee, ank, v3(1, 0, 0), 0.12, 0.13, 0.1, 0.11, 0.11, 0.12, 0.03, dk)
		m.SetMat(MatPaint)
		kf := FrameAlong(knee.Add(v3(0.12, 0, 0.15)), knee.Add(v3(0.16, 0, -0.25)), v3(1, 0, 0))
		m.BevelBox(kf, 0.2, 0.17, 0.06, 0.02, col, col.Scale(1.06))
		sf := FrameAlong(knee.Add(v3(0.1, 0, -0.15)), ank.Add(v3(0.12, 0, 0.1)), v3(1, 0, 0))
		m.BevelBox(sf.At(0.25, 0, 0), 0.28, 0.15, 0.05, 0.02, col, col.Scale(1.06))
		m.SetMat(MatMetal)
		m.BevelBox(WorldFrame().At(ank.X+0.08, ank.Y, 0.22), 0.3, 0.2, 0.1, 0.03, dk, dk.Scale(1.2))
		for _, t := range []float64{-0.12, 0, 0.12} {
			m.BevelBox(WorldFrame().At(ank.X+0.4, ank.Y+t, 0.18), 0.08, 0.05, 0.06, 0.02, dk, dk.Scale(1.2))
		}
	}
	if c.Age >= 1 {
		m.SetMat(MatMetal)
		m.BevelBox(WorldFrame().At(cx-0.05, cy, 1.82), 0.3, 0.55, 0.16, 0.04, dk, dk.Scale(1.2))
		m.SetMat(MatPaint)
		m.BevelBox(WorldFrame().At(cx+0.22, cy, 1.72), 0.06, 0.32, 0.2, 0.02, col, col.Scale(1.06))
	}
	if c.Age >= 2 {
		m.SetMat(MatPaint)
		tf := WorldFrame().At(cx-0.05, cy, 2.35)
		m.LoftF(tf.At(0, 0, -0.35).Pitch(math.Pi/2), []float64{0, 0.4, 0.7}, [][][2]float64{secOctC(0.7, 0.5, 0.12), secOctC(0.95, 0.75, 0.2), secOctC(0.9, 0.7, 0.2)}, col, true)
		m.SetMat(MatFlat)
		m.Glow(hwiWin, tf.P(0.38, -0.12, 0.05), tf.P(0.38, 0.12, 0.05), tf.P(0.38, 0.12, 0.18), tf.P(0.38, -0.12, 0.18))
		m.SetMat(MatPaint)
		hwiCrest(m, Frame{tf.P(0.38, 0, 0.2), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.22, 0.02, p.Gold)
	}
	if c.Age >= 3 {
		m.SetMat(MatPaint)
		m.BevelBox(WorldFrame().At(cx+0.12, cy, 2.85), 0.16, 0.14, 0.12, 0.04, col, col.Scale(1.06))
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0x60ff60), v3(cx+0.29, cy-0.06, 2.88), 0.025)
		m.GlowDot(hexc(0x60ff60), v3(cx+0.29, cy+0.06, 2.88), 0.025)
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			m.LatheAxis(v3(cx-0.05, cy+d*0.48, 2.55), v3(0, d, 0), 0.2, [][2]float64{{0, 0.16}, {1, 0.14}}, 8, dk, true)
		}
	}
	m.SetMat(MatFlat)
	for i, q := range [][3]float64{{0.3, 0.45, 1.3}, {0.1, -0.5, 0.8}, {0.0, 0.3, 2.0}} {
		if i > c.Age {
			break
		}
		o := v3(cx+q[0], cy+q[1], q[2])
		m.GlowDot(hexc(0xfff0a0), o, 0.05)
		m.GlowDot(hexc(0xffa040), o.Add(v3(0.04, 0.02, -0.05)), 0.03)
	}
	fr := hwiWallFrame(v3(s-in+0.15, in, 0), v3(0, 1, 0), v3(1, 0, 0))
	xwmBCog(m, fr, 0, 1.6, 0.26, 10, p.Gold, p.Dark)
}

func xwmBWatchPost(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	xwmBPlinth(m, p, s/2, s/2, s*0.97, s*0.97, 0.1)
	cx, cy := s*0.42, s*0.42
	L, W := 2.0, 1.5
	H := 0.95
	xwmBHall(m, p, cx, cy, 0.1, L, W, H, 0.7, 3, 1, true)
	tx, ty := cx+L/2-0.18, cy+W/2+0.05
	th := 1.7 + 0.2*p.A
	xwmBTower(m, p, tx, ty, 0.1, 0.56, th, 0.75+0.1*p.A, true)
	fr, _ := xwmBWall(tx, ty, 0.56, 0.56, 1)
	fr.O.Z = 0.1
	xwmBEmblem(m, p, fr, 0, th*0.5, 0.2)
	ff, _ := xwmBWall(tx, ty, 0.56, 0.56, 0)
	ff.O.Z = 0.1
	hwiBanner(m, Frame{ff.P(0, 0.02, th-0.12), ff.X, ff.Y, ff.Z}, 0.24, 0.7, p.Trim, p.Gold)
	sf, hl := xwmBWall(cx, cy, L, W, 1)
	sf.O.Z = 0.1
	hwiBanner(m, Frame{sf.P(-hl*0.75, 0.04, H-0.1), sf.X, sf.Y, sf.Z}, 0.2, 0.5, p.PC, p.Gold)
	gx := cx + L/2 + 0.25
	for _, d := range []float64{-1, 1} {
		xwmBBrazier(m, p, v3(gx, cy+d*0.38, 0.1), 0.38, hwiPsy)
	}
}

func xwmBTribunal(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	xwmBPlinth(m, p, s/2, s/2, s*0.97, s*0.97, 0.12)
	cx, cy := s*0.42, s*0.45
	m.SetMat(MatCut)
	m.ExtrudeZ(WorldFrame().At(cx, cy, 0), secOctC(2.9, 2.6, 0.1), 0.12, 0.3, 0.02, p.Stone, p.Stone.Scale(1.05))
	L, W := 2.4, 1.9
	H := 1.35
	xwmBHall(m, p, cx, cy, 0.3, L, W, H, 1.0, 4, 1, true)
	ff, _ := xwmBWall(cx, cy, L, W, 0)
	ff.O.Z = 0.3
	xwmBEmblem(m, p, ff, 0, H-0.12, 0.2)
	th := 2.0 + 0.25*p.A
	for _, d := range []float64{-1, 1} {
		xwmBTower(m, p, cx+L/2-0.1, cy+d*(W/2+0.05), 0.3, 0.62, th, 0.95+0.15*p.A, true)
		tf, _ := xwmBWall(cx+L/2-0.1, cy+d*(W/2+0.05), 0.62, 0.62, 0)
		tf.O.Z = 0.3
		hwiWindow(m, tf, 0, th*0.25, 0.08, th*0.2, p.Stone, p.Win, false)
		hwiBanner(m, Frame{tf.P(0, 0.02, th-0.3), tf.X, tf.Y, tf.Z}, 0.22, 0.6, p.Trim, p.Gold)
	}
	m.SetMat(MatCut)
	for i := 0; i < 3; i++ {
		x := cx + L/2 + 0.12 + 0.12*float64(i)
		m.BevelBox(WorldFrame().At(x, cy, 0.3-0.06*float64(i)-0.03), 0.06, 0.45, 0.03+0.03*float64(2-i), 0.01, p.Stone, p.Stone.Scale(1.05))
	}
	for _, d := range []float64{-1, 1} {
		xwmBBrazier(m, p, v3(cx+L/2+0.5, cy+d*0.62, 0.12), 0.42, hwiPsy)
	}
	if c.Age >= 2 {
		sf, hl := xwmBWall(cx, cy, L, W, 1)
		for _, x := range []float64{-hl * 0.4, hl * 0.2} {
			bp := sf.P(x, 0.45, 0.12)
			wt := sf.P(x, 0.01, 0.3+H-0.15)
			hwiFlyingButtress(m, bp, wt, H*0.65, 0.08, p.Wall.Scale(0.95), p.Wall)
		}
	}
}

func xwmBAstropath(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	xwmBPlinth(m, p, s/2, s/2, s*0.97, s*0.97, 0.1)
	cx, cy := s*0.38, s*0.38
	w := 1.9
	H := 0.95
	W := WorldFrame().At(cx, cy, 0.1)
	m.SetMat(MatCut)
	m.ExtrudeZ(W, secOctC(w+0.08, w+0.08, w*0.3), 0, 0.14, 0.02, p.Stone.Scale(0.9), p.Stone)
	m.ExtrudeZ(W, secOctC(w, w, w*0.29), 0.14, H, 0.02, p.Wall, p.Wall.Scale(1.05))
	m.ExtrudeZ(W, secOctC(w+0.08, w+0.08, w*0.3), H-0.05, H+0.03, 0.012, p.Dark, p.Wall.Scale(0.9))
	green := hexc(0x50e070)
	for side := 0; side < 2; side++ {
		fr, hl := xwmBWall(cx, cy, w, w, side)
		fr.O.Z = 0.1
		for _, x := range []float64{-hl * 0.35, hl * 0.35} {
			hwiWindow(m, fr, x, 0.3, 0.09, 0.4, p.Stone, green, true)
		}
		if side == 1 {
			xwmBGate(m, p, fr, 0, 0.3, 0.45, 0)
		}
		m.SetMat(MatPaint)
		m.BevelBox(Frame{fr.P(0, 0.012, H-0.12), fr.X, fr.Y, fr.Z}, hl*0.42, 0.012, 0.035, 0.006, p.Trim, p.Trim)
	}
	dz := 0.1 + H + 0.03
	dr := w*0.42 + 0.04*p.A
	m.SetMat(MatCrystal)
	m.LatheAxis(v3(cx, cy, dz), v3(0, 0, 1), dr*0.95, [][2]float64{{0, dr}, {0.3, dr * 0.95}, {0.6, dr * 0.8}, {0.85, dr * 0.5}, {1, dr * 0.12}}, 16, green.Scale(0.75), true)
	m.SetMat(MatFlat)
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		d := v3(math.Cos(a), math.Sin(a), 0)
		var pts []V3
		for _, q := range [][2]float64{{0, 1.01}, {0.3, 0.96}, {0.6, 0.81}, {0.85, 0.51}, {1, 0.13}} {
			pts = append(pts, v3(cx, cy, dz+dr*0.95*q[0]).Add(d.Mul(dr*q[1])))
		}
		m.TubePath(pts, 0.016, 0.016, 4, p.Gold.Scale(0.8))
	}
	m.GlowDot(hexc(0xa0ffb0), v3(cx, cy, dz+dr*0.4), dr*0.35)
	m.SetMat(MatMetal)
	m.LatheAxis(v3(cx, cy, dz+dr*0.93), v3(0, 0, 1), 0.3, [][2]float64{{0, 0.1}, {0.6, 0.07}, {1, 0.01}}, 8, p.Gold, true)
	ns := 2 + c.Age
	for i := 0; i < ns && i < 4; i++ {
		a := []float64{0, math.Pi / 2, math.Pi / 4, -math.Pi / 4}[i]
		d := v3(math.Cos(a), math.Sin(a), 0)
		b := v3(cx, cy, 0.1).Add(d.Mul(w * 0.52))
		m.SetMat(MatCut)
		m.ExtrudeZ(WorldFrame().At(b.X, b.Y, 0), secOctC(0.2, 0.2, 0.06), 0.1, 0.1+H+0.35, 0.01, p.Wall, p.Wall)
		m.SetMat(MatPaint)
		hwiSpire(m, b.Add(v3(0, 0, H+0.35)), 0.11, 0.5, 6, p.Roof)
	}
	xwmBEmblem(m, p, Frame{v3(cx+w/2+0.02, cy, 0.1), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0, H*0.62, 0.14)
	xwmBPad(m, p, s*0.8, s*0.8, 0.16, 0.52)
	xwmBCrates(m, p, v3(s*0.94, s*0.5, 0.1), 0.12, 3)
	xwmBMast(m, p, v3(s*0.12, s*0.86, 0.1), 1.3, true)
}

func xwmBFortress(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	xwmBPlinth(m, p, s/2, s/2, s*0.98, s*0.98, 0.16)
	exu := 0.85
	wt := 0.32
	in := 0.55
	for side := 0; side < 4; side++ {
		var f Frame
		var hl float64
		switch side {
		case 0:
			f, hl = WorldFrame().At(s-in, s/2, 0.16), s/2-in
			f.X, f.Y = v3(0, 1, 0), v3(1, 0, 0)
		case 1:
			f, hl = WorldFrame().At(s/2, s-in, 0.16), s/2-in
			f.X, f.Y = v3(-1, 0, 0), v3(0, 1, 0)
		case 2:
			f, hl = WorldFrame().At(in, s/2, 0.16), s/2-in
			f.X, f.Y = v3(0, -1, 0), v3(-1, 0, 0)
		default:
			f, hl = WorldFrame().At(s/2, in, 0.16), s/2-in
			f.X, f.Y = v3(1, 0, 0), v3(0, -1, 0)
		}
		f.Z = v3(0, 0, 1)
		m.SetMat(MatCut)
		m.BevelBox(f.At(0, 0, exu/2), hl, wt/2, exu/2, 0.03, p.Wall, p.Wall.Scale(1.05))
		if side < 2 {
			m.LoftF(f.At(0, wt/2, 0).Pitch(0), []float64{-hl, hl}, [][][2]float64{{{-0.02, 0}, {0.12, 0}, {0, 0.35}, {-0.02, 0.35}}, {{-0.02, 0}, {0.12, 0}, {0, 0.35}, {-0.02, 0.35}}}, p.Stone, true)
			xwmBCrenLine(m, f.P(-hl, wt/2-0.04, exu), f.P(hl, wt/2-0.04, exu), f.Y, 4, 0.1, p.Wall, p.Wall.Scale(1.06))
			m.SetMat(MatPaint)
			m.BevelBox(f.At(0, wt/2+0.01, exu-0.12), hl, 0.01, 0.035, 0.005, p.Roof, p.Roof)
			gf := Frame{f.P(0, wt/2, 0), f.X, f.Y, f.Z}
			xwmBGate(m, p, gf, 0, 0.6, 0.62, 0)
			for _, d := range []float64{-1, 1} {
				m.SetMat(MatCut)
				m.BevelBox(f.At(d*0.55, 0.05, (exu+0.35)/2), 0.18, wt/2+0.07, (exu+0.35)/2, 0.02, p.Wall, p.Wall.Scale(1.05))
				m.SetMat(MatPaint)
				hwiSpire(m, f.P(d*0.55, 0.05, exu+0.35), 0.16, 0.45, 8, p.Roof)
			}
			xwmBEmblem(m, p, Frame{f.P(0, wt/2+0.02, 0), f.X, f.Y, f.Z}, 0, exu+0.12, 0.42)
		}
	}
	for _, q := range [][2]float64{{s - in, in}, {s - in, s - in}, {in, s - in}} {
		th := 1.35 + 0.1*p.A
		xwmBTowerW(m, p, q[0], q[1], 0.16, 0.85, th, 0.9+0.15*p.A, false, false)
	}
	cx, cy := s*0.46, s*0.46
	kw := 3.0
	kh := 1.45
	xwmBBox(m, p, cx, cy, 0.16, kw, kw, kh, true)
	for side := 0; side < 2; side++ {
		fr, hl := xwmBWall(cx, cy, kw, kw, side)
		fr.O.Z = 0.16
		for _, x := range []float64{-hl * 0.85, hl * 0.85} {
			hwiButtress(m, fr, x, 0.14, kh*0.9, 0.22, 0.13, p.Wall.Scale(0.94), p.Wall)
		}
		for _, x := range []float64{0} {
			hwiWindow(m, fr, x, 0.5, 0.14, 0.6, p.Stone, p.Win, true)
		}
	}
	kz := 0.16 + kh
	m.SetMat(MatCut)
	m.ExtrudeZ(WorldFrame().At(cx, cy, kz), secOctC(kw+0.06, kw+0.06, 0.15), 0, 0.06, 0.015, p.Dark, p.Wall.Scale(0.9))
	xwmBCrenLine(m, v3(cx+kw/2, cy-kw/2, kz+0.06), v3(cx+kw/2, cy+kw/2, kz+0.06), v3(1, 0, 0), 4, 0.1, p.Wall, p.Wall.Scale(1.06))
	xwmBCrenLine(m, v3(cx+kw/2, cy+kw/2, kz+0.06), v3(cx-kw/2, cy+kw/2, kz+0.06), v3(0, 1, 0), 4, 0.1, p.Wall, p.Wall.Scale(1.06))
	xwmBHall(m, p, cx+0.15, cy+0.2, kz+0.06, 2.2, 1.3, 1.0, 0.85, 2, 1, true)
	bx, by := cx-0.75, cy-0.75
	bh := 1.9 + 0.3*p.A
	xwmBTowerW(m, p, bx, by, kz+0.06, 0.9, bh, 0, false, false)
	for side := 0; side < 2; side++ {
		fr, _ := xwmBWall(bx, by, 0.9, 0.9, side)
		fr.O.Z = kz + 0.06
		hwiWindow(m, fr, 0, bh*0.18, 0.12, bh*0.3, p.Stone, p.Win, true)
		if side == 1 {
			hwiRose(m, fr, 0, bh*0.72, 0.16, p.Stone, hexc(0xff9a50))
		}
	}
	m.SetMat(MatPaint)
	sp := 1.7 + 0.35*p.A
	m.LatheAxis(v3(bx, by, kz+0.06+bh+0.05), v3(0, 0, 1), sp, [][2]float64{{0, 0.42}, {0.08, 0.44}, {0.12, 0.36}, {1, 0}}, 8, p.Roof, true)
	m.SetMat(MatMetal)
	m.Tube(v3(bx, by, kz+bh+sp*0.95), v3(bx, by, kz+bh+sp+0.4), 0.02, 5, p.Gold)
	m.GlowDot(hexc(0xff3020), v3(bx, by, kz+bh+sp+0.42), 0.05)
	for _, q := range [][2]float64{{1, -1}, {-1, 1}} {
		hwiSpire(m, v3(bx+q[0]*0.45, by+q[1]*0.45, kz+0.06+bh+0.05), 0.12, 0.6, 6, p.Roof)
	}
	for _, q := range [][2]float64{{1, -1}, {-1, 1}} {
		xwmBTower(m, p, cx+q[0]*kw/2, cy+q[1]*kw/2, kz, 0.42, 0.58, 0.75+0.1*p.A, false)
	}
	lp := v3(s-in-0.1, in+1.4, 0.16+exu)
	m.SetMat(MatMetal)
	m.LatheAxis(lp, v3(0, 0, 1), 0.12, [][2]float64{{0, 0.3}, {1, 0.26}}, 10, hwiGun, true)
	lf := FrameAlong(lp.Add(v3(0, 0, 0.25)), lp.Add(v3(0.3, 0.2, 1.3)), v3(0, 0, 1))
	m.SetMat(MatPaint)
	m.BevelBox(lf.At(0.1, 0, 0), 0.25, 0.2, 0.18, 0.03, p.Roof, p.Roof)
	m.SetMat(MatMetal)
	m.Tube(lf.P(0.3, 0, 0), lf.P(1.2, 0, 0), 0.06, 8, hwiGun)
	for _, t := range []float64{0.45, 0.7, 0.95} {
		m.Tube(lf.P(t, 0, 0), lf.P(t+0.06, 0, 0), 0.09, 8, hwiGun.Scale(1.3))
	}
	if c.Age >= 3 {
		np := v3(in+1.3, s-in-0.9, 0.16)
		m.SetMat(MatCut)
		m.ExtrudeZ(WorldFrame().At(np.X, np.Y, 0), secOctC(0.8, 0.8, 0.2), 0.16, 0.36, 0.02, p.Stone, p.Stone.Scale(1.05))
		m.SetMat(MatMetal)
		m.LatheAxis(np.Add(v3(0, 0, 0.2)), v3(0, 0, 1), 1.0, [][2]float64{{0, 0.12}, {0.8, 0.12}, {1, 0}}, 10, hexc(0xd8d0c0), true)
		for i := 0; i < 4; i++ {
			a := float64(i) / 4 * 2 * math.Pi
			d := v3(math.Cos(a), math.Sin(a), 0)
			m.BevelBox(Frame{np.Add(v3(0, 0, 0.35)).Add(d.Mul(0.14)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}, 0.06, 0.01, 0.12, 0.004, p.Roof, p.Roof)
		}
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff3020), np.Add(v3(0.4, 0.4, 0.4)), 0.04)
	}
}

func xwmBEmperor(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	cx, cy := s/2, s/2
	W := WorldFrame().At(cx, cy, 0)
	m.SetMat(MatCut)
	for i := 0; i < 3; i++ {
		w := s*0.97 - 0.9*float64(i)
		m.ExtrudeZ(W, secOctC(w, w, w*0.25), 0.15*float64(i), 0.15*float64(i+1), 0.02, p.Stone.Scale(0.88+0.05*float64(i)), p.Stone.Scale(1.02))
	}
	bw := 2.6
	bh := 1.3
	xwmBBox(m, p, cx, cy, 0.45, bw, bw, bh, true)
	for side := 0; side < 2; side++ {
		fr, hl := xwmBWall(cx, cy, bw, bw, side)
		fr.O.Z = 0.45
		for _, x := range []float64{-hl * 0.85, hl * 0.85} {
			hwiButtress(m, fr, x, 0.14, bh*0.92, 0.2, 0.14, p.Wall.Scale(0.94), p.Wall)
		}
		xwmBEmblem(m, p, fr, 0, bh*0.5, 0.4)
		for _, x := range []float64{-hl * 0.5, hl * 0.5} {
			hwiPurity(m, fr.P(x, 0.02, bh*0.75), fr.Y, 0.1)
		}
	}
	top := 0.45 + bh + 0.02
	m.SetMat(MatPaint)
	m.ExtrudeZ(WorldFrame().At(cx, cy, top), secOctC(bw*0.9, bw*0.9, 0.3), 0, 0.1, 0.02, p.Gold.Scale(0.8), p.Gold)
	tb := Frame{v3(cx-0.75, cy-0.75, top+0.1), v3(0.7071, -0.7071, 0), v3(0.7071, 0.7071, 0), v3(0, 0, 1)}
	m.SetMat(MatPaint)
	m.Extrude(tb, hwiArchH(1.5, 2.9+0.15*p.A, 6), -0.12, 0.12, 0.03, p.Gold.Scale(0.75), p.Gold.Scale(0.9))
	m.Extrude(tb, hwiArchH(1.1, 2.4+0.12*p.A, 6), 0.12, 0.16, 0.01, p.Trim.Scale(0.8), p.Trim)
	for _, d := range []float64{-1, 1} {
		b := tb.P(d*0.85, 0, 0)
		m.SetMat(MatCut)
		m.ExtrudeZ(WorldFrame().At(b.X, b.Y, 0), secOctC(0.24, 0.24, 0.07), top+0.1, top+1.9+0.2*p.A, 0.01, p.Gold.Scale(0.7), p.Gold.Scale(0.8))
		m.SetMat(MatPaint)
		hwiSpire(m, v3(b.X, b.Y, top+1.9+0.2*p.A), 0.14, 0.7+0.15*p.A, 6, p.Gold.Scale(0.85))
	}
	xwmBPipes(m, []V3{tb.P(-0.4, -0.15, 2.2), tb.P(-0.6, -0.4, 1.4), tb.P(-0.9, -0.5, 0.1)}, v3(0, 0, 1), 0.04, 3, hwiGun)
	xwmBAt(m, v3(cx+0.1, cy+0.1, top+0.1), 2.6/1.3, math.Pi/4, func(tm *Mesh) {
		xwmPA(tm, &SFCtx{PC: p.PC}, xwmPAOpt{H: 1.3, Armor: hexc(0xd8b048), Trim: hexc(0xf0d070), Eye: hexc(0xfff0c0), Head: 1, Hair: hexc(0x2a2018), Skin: hexc(0xe0c0a0), Laurel: true, Cape: hexc(0x9a1818), R: xwSword, Blade: hexc(0xffe0a0), Seals: true, Gold: true, PadCol: hexc(0xf0d070), Pack: 2, Emblem: 0})
	})
	hp := v3(cx+0.02, cy+0.02, top+0.1+2.45)
	ax := v3(0.7071, 0.7071, 0)
	m.SetMat(MatMetal)
	m.Torus(hp, ax, 0.36, 0.03, 16, 4, p.Gold)
	m.SetMat(MatFlat)
	for i := 0; i < 12; i++ {
		a := float64(i) / 12 * 2 * math.Pi
		d := v3(-0.7071, 0.7071, 0).Mul(math.Cos(a)).Add(v3(0, 0, 1).Mul(math.Sin(a)))
		sd := ax.Cross(d).Norm()
		b := hp.Add(d.Mul(0.38))
		m.Glow(hexc(0xffe8a0), b.Add(sd.Mul(0.035)), b.Add(d.Mul(0.22)), b.Add(sd.Mul(-0.035)))
	}
	for _, q := range [][2]float64{{1, -1}, {-1, 1}, {1, 1}} {
		b := v3(cx+q[0]*1.75, cy+q[1]*1.75, 0.3)
		xwmBBrazier(m, p, b, 0.55, hexc(0xffa040))
	}
	for _, q := range [][2]float64{{1, -0.4}, {-0.4, 1}} {
		b := v3(cx+q[0]*(bw/2+0.25), cy+q[1]*(bw/2+0.25), 0.45)
		m.SetMat(MatMetal)
		m.Tube(b, b.Add(v3(0, 0, 1.5)), 0.025, 5, hwiGun)
		hwiBanner(m, Frame{b.Add(v3(0, 0, 1.45)), v3(-0.7, 0.7, 0), v3(0.7, 0.7, 0), v3(0, 0, 1)}, 0.36, 0.9, p.Trim, p.Gold)
	}
	xwmBCandles(m, v3(cx+bw/2+0.4, cy+0.6, 0.45), 0.16, 6)
	xwmBCandles(m, v3(cx+0.6, cy+bw/2+0.4, 0.45), 0.16, 6)
}

const (
	xwNone = iota
	xwAutogun
	xwPistol
	xwChain
	xwSword
	xwHammer
	xwCrozius
	xwStaff
	xwAxe
	xwMissile
	xwSniper
	xwShotgun
	xwHalberd
	xwPsycan
	xwIncin
	xwNarth
	xwShield
	xwFist
	xwOmni
	xwHAutogun
	xwLasCan
	xwPlasma
)

var (
	xwmBRRed   = hexc(0x8a1c1c)
	xwmBRCream = hexc(0xc9b98a)
	xwmBlood   = hexc(0x5a0e0e)
	xwmGlowF   = hexc(0xffd070)
)

type xwmPAOpt struct {
	H           float64
	Armor, Trim RGB
	Eye         RGB
	Head        int
	Hair, Skin  RGB
	Crest       RGB
	Laurel      bool
	Hood        bool
	Pack        int
	R, L        int
	Blade       RGB
	Cape        RGB
	Tabard      RGB
	Servo       int
	Seals       bool
	Emblem      int
	Banner      RGB
	Wrist       bool
	Gold        bool
	Ghost       bool
	PadCol      RGB
	Bulk        float64
}

func xwmTwoHand(w int) bool {
	switch w {
	case xwAutogun, xwHammer, xwStaff, xwSniper, xwShotgun, xwHalberd, xwPsycan, xwIncin, xwOmni, xwHAutogun, xwPlasma, xwMissile, xwLasCan:
		return true
	}
	return false
}

func xwmPA(m *Mesh, c *SFCtx, o xwmPAOpt) {
	m.ZBuf = true
	t := o.H
	if t == 0 {
		t = 1.15
	}
	ak := o.Armor
	trim := o.Trim
	if trim == (RGB{}) {
		trim = xwmBRCream
	}
	eye := o.Eye
	if eye == (RGB{}) {
		eye = hexc(0x50ff60)
	}
	pad := o.PadCol
	if pad == (RGB{}) {
		pad = c.PC
	}
	gold := hwiGold
	if o.Emblem == 1 {
		gold = hwiAshGold
	}
	W := WorldFrame()
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		hwiLegPA(m, v3(0, d*0.074, 0.43), c.Walk*0.4*d, 0.18, 0.17, 1.0, ak, hwiJoint)
	}
	m.SetMat(MatFlat)
	m.ExtrudeZ(W, secOctC(0.19, 0.27, 0.05), 0.45, 0.505, 0.012, hwiBlk, hwiBlk)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(0.1, 0, 0.478), 0.01, 0.035, 0.026, 0.006, gold, gold)
	m.BevelBox(W.At(0.075, 0, 0.415).Pitch(0.15), 0.018, 0.045, 0.05, 0.012, ak, ak)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(W.At(0.0, d*0.14, 0.4).Roll(-d*0.25), 0.08, 0.012, 0.065, 0.01, ak, ak)
		if o.Gold {
			m.Face(gold, v3(-0.08, d*0.154, 0.35), v3(0.08, d*0.154, 0.35), v3(0.08, d*0.157, 0.37), v3(-0.08, d*0.157, 0.37))
		}
	}
	if o.Tabard != (RGB{}) {
		m.SetMat(MatCloth)
		stp := c.Walk * 0.04
		m.Face(o.Tabard, v3(0.09, -0.055, 0.46), v3(0.09, 0.055, 0.46), v3(0.12+stp, 0.06, 0.22), v3(0.13+stp, 0, 0.18), v3(0.12+stp, -0.06, 0.22))
		m.Face(gold, v3(0.12+stp, 0.06, 0.22), v3(0.13+stp, 0, 0.18), v3(0.12+stp, -0.06, 0.22), v3(0.118+stp, -0.058, 0.24), v3(0.128+stp, 0, 0.202), v3(0.118+stp, 0.058, 0.24))
		m.SetMat(MatPaint)
	}
	m.SetMat(MatFlat)
	m.ExtrudeZ(W, secOctC(0.17, 0.24, 0.05), 0.5, 0.59, 0.01, hwiJoint, hwiJoint)
	for i := 0; i < 3; i++ {
		m.BevelBox(W.At(0.0, 0, 0.515+float64(i)*0.027), 0.088, 0.122, 0.006, 0.003, hwiBlk, hwiBlk)
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(0.0, 0, 0.685), 0.1, 0.145, 0.105, 0.038, ak, ak)
	m.BevelBox(W.At(0.088, 0, 0.71).Pitch(-0.12), 0.028, 0.125, 0.075, 0.02, ak.Scale(1.05), ak.Scale(1.05))
	if o.Emblem == 4 {
		hwiSkull(m, v3(0.118, 0, 0.72), v3(1, 0, 0.1), 0.035, hwiBone)
		hwiCrest(m, Frame{v3(0.114, 0, 0.75), v3(0, -1, 0), v3(1, 0, 0.12).Norm(), v3(0, 0, 1)}, 0.12, 0.008, gold)
	} else {
		hwiCrest(m, Frame{v3(0.117, 0, 0.725), v3(0, -1, 0), v3(1, 0, 0.12).Norm(), v3(0, 0, 1)}, 0.12, 0.01, gold)
	}
	if o.Gold {
		m.BevelBox(W.At(0.105, 0, 0.64).Pitch(-0.12), 0.006, 0.12, 0.008, 0.003, gold, gold)
		m.BevelBox(W.At(0.0, 0, 0.785), 0.095, 0.14, 0.006, 0.003, gold, gold)
	}
	if o.Seals {
		hwiPurity(m, v3(0.12, 0.07, 0.66), v3(1, 0, 0.1), 0.018)
	}
	m.LatheAxis(v3(0.005, 0, 0.785), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.094}, {1, 0.08}}, 14, ak.Scale(0.95), true)
	if o.Pack == 3 || o.Hood {
		col := ak
		if o.Hood {
			col = hexc(0x6a7080)
		}
		hf := Frame{v3(-0.07, 0, 0.8), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
		h := 0.17
		if o.Hood {
			h = 0.24
		}
		w := 0.09
		if o.Hood {
			w = 0.07
		}
		m.Extrude(hf, [][2]float64{{-w, 0}, {w, 0}, {w * 0.9, h * 0.6}, {w * 0.45, h}, {-w * 0.45, h}, {-w * 0.9, h * 0.6}}, 0, 0.03, 0.01, col, col)
		if o.Hood {
			m.SetMat(MatFlat)
			for _, q := range [][2]float64{{-0.06, 0.12}, {0, 0.2}, {0.06, 0.12}, {-0.03, 0.06}, {0.03, 0.06}} {
				m.GlowDot(hwiPsy, hf.P(q[0], 0.035, q[1]), 0.014)
			}
			m.SetMat(MatPaint)
		} else {
			m.Extrude(Frame{v3(-0.069, 0, 0.8), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.07, 0.14}, {0.07, 0.14}, {0.035, 0.168}, {-0.035, 0.168}}, -0.004, 0.0, 0.002, gold, gold)
		}
	} else {
		m.BevelBox(W.At(-0.065, 0, 0.84), 0.025, 0.085, 0.05, 0.015, ak, ak)
	}
	xwmPAHead(m, c, o, ak, eye, gold)
	for _, d := range []float64{-1, 1} {
		base := v3(-0.005, d*0.162*math.Max(1, o.Bulk), 0.765)
		ax := v3(0, d*0.78, 0.63).Norm()
		hwiPauldron(m, base, ax, 0.112, 0.105, ak, pad)
		if o.Gold {
			m.LatheAxis(base.Add(ax.Mul(0.035)), ax, 0.012, [][2]float64{{0, 0.11}, {1, 0.107}}, 18, gold, false)
		}
		xwmPadEmblem(m, base, ax, d, o.Emblem, trim, gold)
	}
	xwmPAArms(m, c, o, ak, gold)
	xwmPAPack(m, c, o, ak, gold)
	if o.Cape != (RGB{}) {
		xwmCape(m, c, v3(-0.17, 0, 0.8), 0.17, 0.74, o.Cape, gold)
	}
	if o.Banner != (RGB{}) {
		xwmBackBanner(m, c, v3(-0.21, 0, 0.8), 0.72, o.Banner, trim, gold)
	}
	if o.Servo > 0 {
		xwmServoArms(m, c, v3(-0.2, 0, 0.78), o.Servo)
	}
	if o.Ghost {
		m.SetMat(MatFlat)
		for i := 0; i < 7; i++ {
			a := float64(i) * 2.4
			x, y := math.Cos(a)*0.17, math.Sin(a)*0.2
			z := 0.15 + float64(i%4)*0.18
			fl := hexc(0x50ff90).Scale(0.85 + 0.1*float64(i%2))
			m.Glow(fl, v3(x-0.05, y, z), v3(x+0.05, y, z), v3(x+0.01, y+0.01, z+0.2+0.04*float64(i%3)))
			m.Glow(fl, v3(x, y-0.05, z), v3(x, y+0.05, z), v3(x-0.01, y, z+0.16))
		}
		m.SetMat(MatPaint)
	}
	m.Transform(func(p V3) V3 {
		return p.Mul(t)
	})
}

func xwmPAHead(m *Mesh, c *SFCtx, o xwmPAOpt, ak, eye, gold RGB) {
	W := WorldFrame()
	hz := 0.85
	switch o.Head {
	case 1:
		skin := o.Skin
		if skin == (RGB{}) {
			skin = hexc(0xd0a080)
		}
		hair := o.Hair
		if hair == (RGB{}) {
			hair = hexc(0x3a2a1a)
		}
		m.SetMat(MatSkin)
		m.Ellipsoid(v3(0.02, 0, hz-0.005), v3(0.02, 0, hz+0.1), 0.05, 10, skin)
		m.BevelBox(W.At(0.055, 0, hz+0.01), 0.015, 0.034, 0.03, 0.01, skin.Scale(0.95), skin)
		m.BevelBox(W.At(0.068, 0, hz+0.045), 0.008, 0.008, 0.012, 0.003, skin.Scale(0.9), skin)
		m.SetMat(MatFlat)
		for _, d := range []float64{-1, 1} {
			m.BevelBox(W.At(0.064, d*0.018, hz+0.06), 0.004, 0.009, 0.004, 0.001, hexc(0x201810), hexc(0x201810))
		}
		m.SetMat(MatFur)
		m.Ellipsoid(v3(0.005, 0, hz+0.06), v3(0.0, 0, hz+0.11), 0.053, 10, hair)
		m.SetMat(MatPaint)
		if o.Laurel {
			m.Torus(v3(0.01, 0, hz+0.085), v3(0, 0, 1), 0.052, 0.008, 12, 4, gold)
		}
	case 2:
		bone := hwiBone
		m.LatheAxis(v3(0.0, 0, hz), v3(0, 0, 1), 0.095, [][2]float64{{0, 0.058}, {0.35, 0.063}, {0.7, 0.056}, {1, 0.024}}, 16, bone, true)
		m.BevelBox(W.At(0.05, 0, hz+0.02), 0.022, 0.044, 0.03, 0.012, bone.Scale(0.95), bone)
		m.SetMat(MatFlat)
		for _, d := range []float64{-1, 1} {
			e := v3(0.068, d*0.022, hz+0.045)
			m.BevelBox(W.At(e.X, e.Y, e.Z), 0.008, 0.016, 0.014, 0.004, hexc(0x101010), hexc(0x101010))
			m.GlowDot(hexc(0xff3020), e.Add(v3(0.006, 0, 0)), 0.008)
		}
		for _, y := range []float64{-0.018, -0.006, 0.006, 0.018} {
			m.Groove(v3(0.073, y, hz+0.02), v3(0.073, y, hz-0.005), v3(1, 0, 0), 0.004, hexc(0x302820))
		}
		m.SetMat(MatPaint)
	case 3:
		m.LatheAxis(v3(0.0, 0, hz), v3(0, 0, 1), 0.09, [][2]float64{{0, 0.058}, {0.35, 0.062}, {0.7, 0.054}, {1, 0.022}}, 16, ak, true)
		m.LatheAxis(v3(0.0, 0, hz+0.055), v3(0, 0, 1), 0.01, [][2]float64{{0, 0.059}, {1, 0.057}}, 16, gold, true)
		m.BevelBox(W.At(0.048, 0, hz+0.025), 0.022, 0.046, 0.036, 0.012, ak.Scale(0.95), ak)
		m.SetMat(MatFlat)
		m.Extrude(W.At(0.06, 0, hz+0.012), [][2]float64{{0.0, 0.012}, {0.03, -0.01}, {0.0, -0.036}}, -0.02, 0.02, 0.004, hexc(0x3a3c40), hexc(0x3a3c40))
		for _, d := range []float64{-1, 1} {
			e := v3(0.071, d*0.022, hz+0.04)
			m.Tube(e.Add(v3(-0.006, 0, 0)), e, 0.013, 10, hwiBlk)
			m.GlowDot(eye, e.Add(v3(0.002, 0, 0)), 0.011)
		}
		m.SetMat(MatPaint)
	default:
		m.LatheAxis(v3(0.0, 0, hz), v3(0, 0, 1), 0.09, [][2]float64{{0, 0.058}, {0.35, 0.062}, {0.7, 0.054}, {1, 0.022}}, 16, ak, true)
		m.BevelBox(W.At(0.048, 0, hz+0.025), 0.022, 0.046, 0.036, 0.012, ak.Scale(0.95), ak)
		m.SetMat(MatFlat)
		m.Extrude(W.At(0.06, 0, hz+0.012), [][2]float64{{0.0, 0.012}, {0.032, -0.012}, {0.0, -0.04}}, -0.022, 0.022, 0.004, hexc(0x3a3a3c), hexc(0x3a3a3c))
		for _, y := range []float64{-0.011, 0, 0.011} {
			m.Groove(v3(0.078, y, hz+0.012), v3(0.088, y, hz-0.012), v3(1, 0, -0.75), 0.004, hwiBlk)
		}
		for _, d := range []float64{-1, 1} {
			e := v3(0.071, d*0.022, hz+0.04)
			m.Tube(e.Add(v3(-0.006, 0, 0)), e, 0.013, 10, hwiBlk)
			m.GlowDot(eye, e.Add(v3(0.002, 0, 0)), 0.01)
			m.LatheAxis(v3(0.005, d*0.055, hz+0.03), v3(0, d, 0), 0.016, [][2]float64{{0, 0.02}, {1, 0.016}}, 10, hwiJoint, true)
		}
		m.SetMat(MatPaint)
	}
	if o.Crest != (RGB{}) && o.Head != 1 {
		m.SetMat(MatCloth)
		m.Extrude(W.At(0, 0, hz+0.085), [][2]float64{{-0.075, 0}, {0.05, 0}, {0.035, 0.055}, {-0.02, 0.06}, {-0.07, 0.035}}, -0.009, 0.009, 0.003, o.Crest, o.Crest)
		m.SetMat(MatPaint)
	}
}

func xwmPadEmblem(m *Mesh, base, ax V3, d float64, kind int, trim, gold RGB) {
	ctr := base.Add(ax.Mul(0.094))
	side := v3(1, 0, 0)
	up := ax.Cross(side).Norm()
	if up.Z < 0 {
		up = up.Mul(-1)
	}
	ef := Frame{ctr, side, ax, up}
	switch {
	case kind == 1:
		if d > 0 {
			hwiKrsI(m, ef, 0.05, 0.008, gold)
		} else {
			m.Extrude(ef, [][2]float64{{-0.04, -0.03}, {0.04, -0.03}, {0.04, 0.02}, {-0.04, 0.02}}, 0, 0.008, 0.003, gold.Scale(0.85), gold)
			m.Extrude(ef, [][2]float64{{-0.007, -0.055}, {0.007, -0.055}, {0.007, 0.045}, {0, 0.062}, {-0.007, 0.045}}, 0.008, 0.015, 0.002, hwiSteel.Scale(1.35), hwiSteel.Scale(1.35))
		}
	case d > 0 || kind == 0:
		if d > 0 {
			m.LatheAxis(ctr, ax, 0.012, [][2]float64{{0, 0.045}, {1, 0.042}}, 14, trim, true)
			m.Stud(ctr.Add(ax.Mul(0.012)), ax, 0.02, 0.006, xwmBlood)
		} else {
			m.Extrude(ef, [][2]float64{{-0.035, -0.02}, {0, 0.03}, {0.035, -0.02}, {0.02, -0.02}, {0, 0.008}, {-0.02, -0.02}}, 0, 0.008, 0.002, trim.Scale(0.9), trim)
		}
	case kind == 2:
		m.LatheAxis(ctr, ax, 0.01, [][2]float64{{0, 0.045}, {1, 0.042}}, 14, hwiBone, true)
		m.Extrude(ef, [][2]float64{{-0.008, -0.035}, {0.008, -0.035}, {0.008, 0.035}, {-0.008, 0.035}}, 0.01, 0.016, 0.002, hexc(0xc01818), hexc(0xc01818))
		m.Extrude(ef, [][2]float64{{-0.03, -0.008}, {0.03, -0.008}, {0.03, 0.008}, {-0.03, 0.008}}, 0.01, 0.016, 0.002, hexc(0xc01818), hexc(0xc01818))
	case kind == 3:
		m.LatheAxis(ctr, ax, 0.012, [][2]float64{{0, 0.04}, {1, 0.038}}, 10, hwiSteel, true)
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			m.BevelBox(Frame{ef.P(math.Cos(a)*0.045, 0.006, math.Sin(a)*0.045), ef.X, ef.Y, ef.Z}.Roll(0).Yaw(0), 0.008, 0.006, 0.008, 0.002, hwiSteel, hwiSteel)
		}
		m.Stud(ctr.Add(ax.Mul(0.012)), ax, 0.018, 0.006, hwiBone)
	case kind == 4:
		hwiSkull(m, ctr.Add(ax.Mul(0.012)), ax, 0.028, hwiBone)
	case kind == 5:
		m.LatheAxis(ctr, ax, 0.01, [][2]float64{{0, 0.04}, {1, 0.038}}, 12, trim, true)
		m.Stud(ctr.Add(ax.Mul(0.01)), ax, 0.022, 0.01, hwiBlk)
	}
}

func xwmGauntlet(m *Mesh, hd V3, af Frame, ak RGB) {
	m.BevelBox(Frame{hd.Add(af.X.Mul(0.015)), af.X, af.Y, af.Z}, 0.032, 0.03, 0.034, 0.012, ak.Scale(0.9), ak)
}

func xwmPAArms(m *Mesh, c *SFCtx, o xwmPAOpt, ak, gold RGB) {
	atk := 0.0
	if c.Fight {
		atk = c.Atk
	}
	type arm struct{ el, hd V3 }
	var R, L arm
	two := xwmTwoHand(o.R)
	switch {
	case o.R == xwAutogun || o.R == xwShotgun || o.R == xwSniper || o.R == xwPlasma:
		R = arm{v3(0.03, -0.175, 0.58), v3(0.15, -0.06, 0.6)}
		L = arm{v3(0.08, 0.17, 0.62), v3(0.26, 0.045, 0.632)}
	case o.R == xwPsycan || o.R == xwIncin || o.R == xwHAutogun:
		R = arm{v3(-0.02, -0.19, 0.58), v3(0.08, -0.1, 0.5)}
		L = arm{v3(0.08, 0.18, 0.57), v3(0.22, 0.03, 0.53)}
	case o.R == xwMissile || o.R == xwLasCan:
		R = arm{v3(0.02, -0.22, 0.62), v3(0.1, -0.2, 0.76)}
		L = arm{v3(0.1, 0.08, 0.62), v3(0.24, -0.12, 0.82)}
	case o.R == xwHalberd || o.R == xwStaff || o.R == xwHammer || o.R == xwOmni:
		R = arm{v3(0.04, -0.18, 0.58), v3(0.18, -0.08, 0.55)}
		L = arm{v3(0.08, 0.19, 0.62), v3(0.2, 0.07, 0.7)}
	default:
		up := 1 - atk
		if c.Fight {
			R = arm{v3(0.03+0.08*atk, -0.22, 0.66+0.14*up), v3(0.1+0.16*atk, -0.17, 0.6+0.32*up)}
		} else {
			R = arm{v3(0.03, -0.2, 0.6), v3(0.15, -0.15, 0.56)}
		}
		switch o.L {
		case xwPistol, xwNarth:
			L = arm{v3(0.12, 0.18, 0.66), v3(0.27, 0.12, 0.7)}
		case xwShield:
			L = arm{v3(0.08, 0.22, 0.6), v3(0.18, 0.2, 0.62)}
		case xwFist:
			L = arm{v3(0.06, 0.22, 0.57), v3(0.16+0.06*atk, 0.2, 0.52)}
		default:
			L = arm{v3(0.02, 0.21, 0.6), v3(0.06, 0.22, 0.45)}
		}
	}
	var fr [2]Frame
	for i, d := range []float64{-1, 1} {
		a := R
		if d > 0 {
			a = L
		}
		sh := v3(0.0, d*0.165, 0.73)
		m.SetMat(MatFlat)
		m.Sphere(a.el.X, a.el.Y, a.el.Z, 0.036, 8, hwiJoint)
		m.SetMat(MatPaint)
		m.HDLimb(sh, a.el, v3(0, 0, 1), 0.078, 0.082, 0.08, 0.085, 0.07, 0.075, 0.022, ak)
		af := m.HDLimb(a.el, a.hd, v3(0, 0, 1), 0.07, 0.074, 0.085, 0.088, 0.072, 0.076, 0.022, ak)
		if o.Gold {
			m.LatheAxis(lerp3(a.el, a.hd, 0.75), af.X, 0.015, [][2]float64{{0, 0.046}, {1, 0.046}}, 8, gold, true)
		}
		fr[i] = af
		if !(d > 0 && o.L == xwFist) && !(d < 0 && o.R == xwFist) {
			xwmGauntlet(m, a.hd, af, ak)
		}
	}
	W := WorldFrame()
	if two {
		switch o.R {
		case xwAutogun:
			xwmAutogun(m, c, W.At(0.11, -0.01, 0.6), 1, o.Seals)
		case xwShotgun:
			xwmAutogun(m, c, W.At(0.11, -0.01, 0.6), 0.85, false)
		case xwSniper:
			xwmSniper(m, c, W.At(0.11, -0.01, 0.61))
		case xwPlasma:
			xwmArcGun(m, c, W.At(0.11, -0.01, 0.6))
		case xwPsycan:
			xwmPsycannon(m, c, W.At(0.1, -0.03, 0.5), gold)
		case xwIncin:
			hwiFlamer(m, c, W.At(0.16, -0.03, 0.5), 1.25)
		case xwHAutogun:
			hwiHeavyAutogun(m, c, W.At(0.13, -0.03, 0.5), 1.1, false)
		case xwMissile, xwLasCan:
			xwmLauncher(m, c, W.At(0.0, -0.2, 0.84), o.R == xwLasCan)
		case xwHalberd, xwStaff, xwHammer, xwOmni:
			dir := L.hd.Sub(R.hd).Norm()
			tilt := atk * 0.7
			dir = dir.Add(v3(tilt, 0, -tilt*0.4)).Norm()
			a, b := R.hd.Sub(dir.Mul(0.32)), R.hd.Add(dir.Mul(0.8))
			switch o.R {
			case xwHalberd:
				hwiHalberd(m, a, b, gold)
			case xwStaff:
				xwmStaff(m, a, b, gold, o.Blade)
			case xwHammer:
				xwmHammer(m, c, R.hd.Sub(dir.Mul(0.2)), R.hd.Add(dir.Mul(0.55)), gold)
			case xwOmni:
				xwmAxeHead(m, a, b, hwiSteel, gold, hexc(0x2a2a2a))
			}
		}
	} else {
		bd := v3(0.3, -0.38, 0.88).Norm()
		if c.Fight {
			bd = lerp3(v3(-0.35, -0.05, 0.94), v3(0.95, 0, -0.25), atk).Norm()
		}
		h := R.hd.Add(fr[0].X.Mul(0.01))
		switch o.R {
		case xwChain:
			xwmChainsword(m, h, bd, ak)
		case xwSword:
			xwmPowerSword(m, h, bd, gold, o.Blade)
		case xwCrozius:
			xwmCrozius(m, h, bd, gold)
		case xwHammer:
			xwmHammer(m, c, h.Sub(bd.Mul(0.08)), h.Add(bd.Mul(0.36)), gold)
		case xwAxe:
			xwmAxeHead(m, h.Sub(bd.Mul(0.06)), h.Add(bd.Mul(0.32)), hwiSteel, gold, o.Blade)
		case xwPistol:
			xwmPistol(m, c, Frame{R.hd.Add(v3(0.02, 0, 0.02)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)})
		case xwFist:
			xwmPowerFist(m, c, Frame{R.hd.Add(fr[0].X.Mul(0.04)), fr[0].X, fr[0].Y, fr[0].Z}, ak, gold)
		}
		switch o.L {
		case xwPistol:
			xwmPistol(m, c, Frame{L.hd.Add(v3(0.02, 0, 0.02)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)})
		case xwShield:
			xwmStormShield(m, L.hd.Add(v3(0.05, 0.03, 0.0)), ak, gold, c.PC)
		case xwFist:
			xwmPowerFist(m, c, Frame{L.hd.Add(fr[1].X.Mul(0.04)), fr[1].X, fr[1].Y, fr[1].Z}, ak, gold)
		case xwNarth:
			xwmNarthecium(m, fr[1], L.el, L.hd)
		}
	}
	if o.Wrist {
		hwiStormAutogun(m, c, Frame{lerp3(L.el, L.hd, 0.55).Add(v3(0, 0, 0.05)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.75)
	}
}

func xwmPAPack(m *Mesh, c *SFCtx, o xwmPAOpt, ak, gold RGB) {
	W := WorldFrame()
	switch o.Pack {
	case 2:
		return
	case 1, 4:
		pk := W.At(-0.17, 0, 0.73)
		m.BevelBox(pk, 0.06, 0.12, 0.12, 0.03, ak, ak)
		m.BevelBox(pk.At(-0.04, 0, 0.06), 0.03, 0.1, 0.05, 0.02, ak.Scale(0.9), ak)
		m.SetMat(MatMetal)
		fly := c.Anim == 1 || c.Fight
		for _, d := range []float64{-1, 1} {
			b := pk.P(-0.03, d*0.1, -0.06)
			ax := v3(-0.35, d*0.15, -1).Norm()
			m.LatheAxis(b, ax, 0.15, [][2]float64{{0, 0.035}, {0.6, 0.04}, {0.85, 0.05}, {1, 0.054}}, 12, hwiJoint, true)
			m.LatheAxis(b.Add(ax.Mul(-0.06)), ax, 0.08, [][2]float64{{0, 0.044}, {1, 0.044}}, 12, hwiSteel, true)
			if fly {
				m.GlowDot(hexc(0xffb050), b.Add(ax.Mul(0.18)), 0.04)
				m.GlowDot(hexc(0xfff0a0), b.Add(ax.Mul(0.155)), 0.025)
			}
		}
		m.SetMat(MatPaint)
		if o.Pack == 4 {
			for _, d := range []float64{-1, 1} {
				wf := Frame{pk.P(-0.02, d*0.1, 0.06), v3(-0.35, 0, 1).Norm(), v3(0, d, 0), v3(1, 0, 0.35).Norm()}
				m.Extrude(Frame{wf.O, wf.X, wf.Z, wf.Y}, [][2]float64{{0, 0}, {0.18, 0.02}, {0.26, 0.06}, {0.1, 0.07}}, -0.008, 0.008, 0.003, ak, ak)
				m.GlowDot(hwiPsy, wf.P(0.2, 0, 0.04), 0.015)
			}
		} else {
			for _, d := range []float64{-1, 1} {
				m.BevelBox(pk.At(0.0, d*0.135, 0.06).Roll(d*0.4), 0.05, 0.012, 0.07, 0.008, ak.Scale(0.9), ak)
			}
		}
	default:
		pk := W.At(-0.155, 0, 0.735)
		m.BevelBox(pk, 0.055, 0.13, 0.1, 0.03, ak, ak)
		m.BevelBox(pk.At(-0.05, 0, 0.0), 0.012, 0.07, 0.07, 0.008, ak.Scale(0.85), ak.Scale(0.9))
		m.SetMat(MatMetal)
		ring := hwiSteel
		if o.Pack == 3 {
			ring = gold.Scale(0.85)
		}
		for _, d := range []float64{-1, 1} {
			b := pk.P(-0.035, d*0.07, 0.055)
			ax := v3(-0.7, 0, 1).Norm()
			m.LatheAxis(b, ax, 0.08, [][2]float64{{0, 0.032}, {0.8, 0.033}, {1, 0.03}}, 12, hwiJoint, true)
			m.LatheAxis(b.Add(ax.Mul(0.065)), ax, 0.024, [][2]float64{{0, 0.036}, {1, 0.036}}, 12, ring, true)
			m.SetMat(MatFlat)
			m.LatheAxis(b.Add(ax.Mul(0.089)), ax, 0.002, [][2]float64{{0, 0.026}, {1, 0.026}}, 10, hwiBlk, true)
			m.SetMat(MatMetal)
		}
		m.SetMat(MatPaint)
	}
}

func xwmAutogun(m *Mesh, c *SFCtx, bf Frame, s float64, seal bool) {
	gun := hexc(0x26241f)
	old := m.SetMat(MatMetal)
	S := func(x float64) float64 {
		return x * s
	}
	m.BevelBox(bf.At(S(0.1), 0, 0), S(0.105), 0.024, 0.038, 0.009, gun, gun.Scale(1.2))
	m.BevelBox(bf.At(S(0.06), 0, 0.048), S(0.055), 0.011, 0.012, 0.004, gun.Scale(1.1), gun.Scale(1.3))
	m.BevelBox(bf.At(S(0.235), 0, 0.012), S(0.035), 0.02, 0.024, 0.007, gun, gun.Scale(1.2))
	m.Tube(bf.P(S(0.27), 0, 0.012), bf.P(S(0.31), 0, 0.012), 0.013, 10, gun.Scale(0.9))
	m.BevelBox(bf.At(S(-0.04), 0, -0.005), S(0.04), 0.02, 0.03, 0.008, gun, gun.Scale(1.2))
	m.BevelBox(bf.At(0.0, 0, -0.06).Pitch(-0.3), 0.015, 0.016, 0.035, 0.005, gun, gun)
	mag := [][2]float64{{S(0.07), -0.03}, {S(0.105), -0.03}, {S(0.092), -0.085}, {S(0.066), -0.125}, {S(0.04), -0.118}, {S(0.068), -0.08}}
	m.Extrude(bf, mag, -0.013, 0.013, 0.004, gun.Scale(1.1), gun.Scale(1.1))
	m.SetMat(MatPaint)
	m.BevelBox(bf.At(S(0.16), 0, 0), 0.03, 0.0255, 0.03, 0.006, hwiBrass, hwiBrass)
	if seal {
		hwiPurity(m, bf.P(S(0.12), 0.026, 0.02), v3(0, 1, 0), 0.014)
	}
	if c.Fight && c.Atk > 0.4 {
		m.GlowDot(xwmGlowF, bf.P(S(0.33), 0, 0.012), 0.04)
	}
	m.SetMat(old)
}

func xwmSniper(m *Mesh, c *SFCtx, bf Frame) {
	gun := hexc(0x2a2620)
	wood := hexc(0x4a3420)
	old := m.SetMat(MatMetal)
	m.BevelBox(bf.At(0.08, 0, 0), 0.1, 0.018, 0.026, 0.006, gun, gun.Scale(1.2))
	m.BevelBox(bf.At(-0.06, 0, -0.01), 0.07, 0.016, 0.03, 0.006, wood, wood.Scale(1.2))
	m.Tube(bf.P(0.17, 0, 0.008), bf.P(0.42, 0, 0.008), 0.008, 8, gun)
	m.LatheAxis(bf.P(0.03, 0, 0.045), v3(1, 0, 0), 0.11, [][2]float64{{0, 0.014}, {0.2, 0.011}, {0.8, 0.011}, {1, 0.016}}, 10, hwiBlk, true)
	m.GlowDot(hexc(0x80ff80), bf.P(0.141, 0, 0.045), 0.006)
	m.BevelBox(bf.At(0.06, 0, -0.045), 0.015, 0.012, 0.025, 0.004, gun, gun)
	if c.Fight && c.Atk > 0.4 {
		m.GlowDot(xwmGlowF, bf.P(0.44, 0, 0.008), 0.03)
	}
	m.SetMat(old)
}

func xwmArcGun(m *Mesh, c *SFCtx, bf Frame) {
	gun := hexc(0x26241f)
	old := m.SetMat(MatMetal)
	m.BevelBox(bf.At(0.06, 0, 0), 0.09, 0.026, 0.04, 0.01, gun, gun.Scale(1.2))
	m.LatheAxis(bf.P(0.14, 0, 0.01), v3(1, 0, 0), 0.14, [][2]float64{{0, 0.03}, {0.8, 0.03}, {1, 0.022}}, 10, gun.Scale(1.2), true)
	m.SetMat(MatFlat)
	for i := 0; i < 3; i++ {
		m.GlowDot(hexc(0x60c0ff), bf.P(0.16+float64(i)*0.04, 0, 0.042), 0.012)
	}
	if c.Fight && c.Atk > 0.4 {
		m.GlowDot(hexc(0x90e0ff), bf.P(0.3, 0, 0.01), 0.05)
	}
	m.SetMat(old)
}

func xwmPsycannon(m *Mesh, c *SFCtx, f Frame, gold RGB) {
	old := m.SetMat(MatMetal)
	m.BevelBox(f.At(0, 0, 0), 0.09, 0.05, 0.05, 0.014, hwiSteel, hwiSteel.Scale(1.2))
	m.Tube(f.P(0.08, 0, 0.01), f.P(0.32, 0, 0.01), 0.018, 10, hwiSteel.Scale(1.15))
	for _, x := range []float64{0.12, 0.19, 0.26} {
		m.LatheAxis(f.P(x, 0, 0.01), v3(1, 0, 0), 0.015, [][2]float64{{0, 0.026}, {1, 0.026}}, 10, gold.Scale(0.85), true)
	}
	m.LatheAxis(f.P(0.31, 0, 0.01), v3(1, 0, 0), 0.04, [][2]float64{{0, 0.024}, {0.5, 0.03}, {1, 0.027}}, 10, gold, true)
	m.BevelBox(f.At(-0.02, 0, -0.07), 0.035, 0.035, 0.03, 0.008, gold.Scale(0.8), gold)
	if c.Fight && c.Atk > 0.5 {
		m.GlowDot(hwiPsy, f.P(0.37, 0, 0.01), 0.045)
	}
	m.SetMat(old)
}

func xwmLauncher(m *Mesh, c *SFCtx, f Frame, las bool) {
	old := m.SetMat(MatMetal)
	if las {
		m.BevelBox(f.At(0, 0, 0), 0.12, 0.04, 0.045, 0.012, hwiGun, hwiGun.Scale(1.2))
		m.Tube(f.P(0.1, 0, 0.0), f.P(0.36, 0, 0.0), 0.016, 10, hwiGun)
		for i := 0; i < 3; i++ {
			x := 0.2 + float64(i)*0.04
			m.Tube(f.P(x, 0, 0), f.P(x+0.015, 0, 0), 0.026, 10, hwiGun.Scale(1.25))
		}
		m.BevelBox(f.At(-0.03, 0.0, 0.06), 0.06, 0.03, 0.02, 0.006, hwiBrass, hwiBrass)
		if c.Fight && c.Atk > 0.5 {
			m.GlowDot(hexc(0xff4030), f.P(0.38, 0, 0), 0.04)
		}
	} else {
		m.LatheAxis(f.P(-0.16, 0, 0), v3(1, 0, 0), 0.42, [][2]float64{{0, 0.05}, {0.05, 0.045}, {0.95, 0.045}, {1, 0.052}}, 12, hwiGun, true)
		m.SetMat(MatFlat)
		m.LatheAxis(f.P(0.261, 0, 0), v3(1, 0, 0), 0.002, [][2]float64{{0, 0.036}, {1, 0.036}}, 10, hexc(0x0a0a0a), true)
		m.SetMat(MatMetal)
		m.BevelBox(f.At(0.02, 0.055, 0.02), 0.04, 0.014, 0.025, 0.006, hwiGun.Scale(1.2), hwiGun.Scale(1.3))
		m.GlowDot(hexc(0xff3020), f.P(0.06, 0.07, 0.025), 0.006)
		m.BevelBox(f.At(-0.04, 0, -0.06), 0.018, 0.02, 0.03, 0.005, hwiGun, hwiGun)
		if c.Fight && c.Atk > 0.5 {
			m.GlowDot(hexc(0xffb050), f.P(0.3, 0, 0), 0.05)
			m.GlowDot(hexc(0xd0d0d0), f.P(-0.22, 0, 0), 0.05)
		}
	}
	m.SetMat(old)
}

func xwmPistol(m *Mesh, c *SFCtx, f Frame) {
	gun := hexc(0x26241f)
	old := m.SetMat(MatMetal)
	m.BevelBox(f.At(0.04, 0, 0.01), 0.06, 0.016, 0.022, 0.006, gun, gun.Scale(1.2))
	m.Tube(f.P(0.1, 0, 0.012), f.P(0.13, 0, 0.012), 0.009, 8, gun.Scale(0.9))
	m.BevelBox(f.At(0.0, 0, -0.03).Pitch(-0.25), 0.012, 0.012, 0.03, 0.004, gun, gun)
	m.BevelBox(f.At(0.05, 0, 0.0), 0.012, 0.017, 0.016, 0.003, hwiBrass, hwiBrass)
	if c.Fight && c.Atk > 0.4 {
		m.GlowDot(xwmGlowF, f.P(0.15, 0, 0.012), 0.03)
	}
	m.SetMat(old)
}

func xwmHandFrame(h, bd V3) Frame {
	side := bd.Cross(v3(1, 0, 0))
	if side.Len() < 1e-3 {
		side = v3(0, 1, 0)
	}
	side = side.Norm()
	return Frame{h, bd, side, bd.Cross(side).Norm()}
}

func xwmHilt(m *Mesh, f Frame, gold RGB) {
	old := m.SetMat(MatMetal)
	m.Tube(f.P(-0.06, 0, 0), f.P(0.03, 0, 0), 0.011, 8, hwiBlk)
	m.Sphere(f.P(-0.065, 0, 0).X, f.P(-0.065, 0, 0).Y, f.P(-0.065, 0, 0).Z, 0.016, 6, gold)
	m.BevelBox(f.At(0.04, 0, 0), 0.012, 0.05, 0.016, 0.005, gold, gold)
	m.SetMat(old)
}

func xwmChainsword(m *Mesh, h, bd V3, ak RGB) {
	f := xwmHandFrame(h, bd)
	xwmHilt(m, f, hwiSteel)
	old := m.SetMat(MatMetal)
	m.BevelBox(f.At(0.13, 0, 0.0), 0.08, 0.02, 0.034, 0.01, ak.Scale(0.9), ak)
	m.Extrude(Frame{f.P(0.05, 0, 0), f.X, f.Z, f.Y}, [][2]float64{{0.05, -0.028}, {0.42, -0.028}, {0.46, 0.0}, {0.42, 0.034}, {0.05, 0.034}}, -0.009, 0.009, 0.002, hwiSteel, hwiSteel.Scale(1.2))
	for i := 0; i < 12; i++ {
		x := 0.1 + float64(i)*0.03
		m.BevelBox(f.At(x+0.05, 0, 0.038), 0.008, 0.011, 0.007, 0.002, hwiGun, hwiGun)
	}
	m.SetMat(old)
}

func xwmPowerSword(m *Mesh, h, bd V3, gold, glow RGB) {
	if glow == (RGB{}) {
		glow = hexc(0x9ad8ff)
	}
	f := xwmHandFrame(h, bd)
	xwmHilt(m, f, gold)
	old := m.SetMat(MatMetal)
	m.Extrude(Frame{f.P(0.05, 0, 0), f.X, f.Z, f.Y}, [][2]float64{{0, -0.026}, {0.42, -0.02}, {0.5, 0}, {0.42, 0.02}, {0, 0.026}}, -0.006, 0.006, 0.002, hwiSteel.Scale(1.4), hwiSteel.Scale(1.5))
	m.SetMat(MatFlat)
	m.Glow(glow, f.P(0.06, 0.0066, -0.012), f.P(0.48, 0.0066, -0.003), f.P(0.48, 0.0066, 0.003), f.P(0.06, 0.0066, 0.012))
	m.Glow(glow, f.P(0.06, -0.0066, 0.012), f.P(0.48, -0.0066, 0.003), f.P(0.48, -0.0066, -0.003), f.P(0.06, -0.0066, -0.012))
	m.SetMat(old)
}

func xwmCrozius(m *Mesh, h, bd V3, gold RGB) {
	f := xwmHandFrame(h, bd)
	old := m.SetMat(MatMetal)
	m.Tube(f.P(-0.08, 0, 0), f.P(0.3, 0, 0), 0.011, 8, hwiBlk)
	m.Sphere(f.P(-0.085, 0, 0).X, f.P(-0.085, 0, 0).Y, f.P(-0.085, 0, 0).Z, 0.016, 6, gold)
	hwiCrest(m, Frame{f.P(0.3, -0.006, 0), f.Z, f.Y, f.X}, 0.1, 0.012, gold)
	m.Sphere(f.P(0.31, 0, 0).X, f.P(0.31, 0, 0).Y, f.P(0.31, 0, 0).Z, 0.022, 8, gold)
	m.SetMat(old)
}

func xwmHammer(m *Mesh, c *SFCtx, a, b V3, gold RGB) {
	old := m.SetMat(MatMetal)
	dir := b.Sub(a).Norm()
	m.Tube(a, b, 0.013, 8, hwiBlk)
	for _, t := range []float64{0.04, 0.5} {
		p := lerp3(a, b, t)
		m.Tube(p, p.Add(dir.Mul(0.025)), 0.018, 8, gold)
	}
	f := xwmHandFrame(b, dir)
	m.BevelBox(f.At(0, 0, 0), 0.06, 0.06, 0.12, 0.018, hwiSteel.Scale(0.9), hwiSteel)
	for _, z := range []float64{-0.1, 0.1} {
		m.BevelBox(f.At(0, 0, z), 0.066, 0.066, 0.02, 0.006, gold, gold)
	}
	hwiCrest(m, Frame{f.P(0.0, 0.062, 0), f.Z, f.Y, f.X}, 0.05, 0.006, gold)
	if c.Fight && c.Atk > 0.4 {
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0x90c8ff), f.P(0, 0, 0.13), 0.06)
		m.GlowDot(hexc(0x90c8ff), f.P(0, 0, -0.13), 0.04)
	}
	m.SetMat(old)
}

func xwmStaff(m *Mesh, a, b V3, gold, glow RGB) {
	if glow == (RGB{}) {
		glow = hwiPsy
	}
	old := m.SetMat(MatMetal)
	dir := b.Sub(a).Norm()
	m.Tube(a, b, 0.011, 8, hexc(0x2a2a3a))
	for _, t := range []float64{0.1, 0.45, 0.8} {
		p := lerp3(a, b, t)
		m.Tube(p, p.Add(dir.Mul(0.02)), 0.016, 8, gold)
	}
	f := xwmHandFrame(b, dir)
	hwiCrest(m, Frame{f.P(0.0, -0.005, 0), f.Z, f.Y, f.X}, 0.08, 0.01, gold)
	hwiSkull(m, b.Add(dir.Mul(0.04)), f.Z, 0.03, hwiBone)
	m.SetMat(MatFlat)
	m.GlowDot(glow, b.Add(dir.Mul(0.1)), 0.03)
	m.SetMat(old)
}

func xwmAxeHead(m *Mesh, a, b V3, steel, gold, glow RGB) {
	old := m.SetMat(MatMetal)
	dir := b.Sub(a).Norm()
	m.Tube(a, b, 0.012, 8, hwiBlk)
	m.Tube(lerp3(a, b, 0.05), lerp3(a, b, 0.1), 0.017, 8, gold)
	f := xwmHandFrame(b, dir)
	blade := [][2]float64{{-0.1, 0}, {-0.02, 0.012}, {0.05, 0.02}, {0.09, 0.13}, {0.0, 0.11}, {-0.12, 0.13}, {-0.08, 0.03}}
	m.Extrude(Frame{f.O, f.X, f.Y, f.Z}, blade, -0.006, 0.006, 0.002, steel.Scale(1.3), steel.Scale(1.45))
	m.BevelBox(f.At(-0.03, 0, 0), 0.04, 0.018, 0.022, 0.006, gold, gold)
	if glow != (RGB{}) {
		m.SetMat(MatFlat)
		m.Glow(glow, f.P(0.085, 0.0065, 0.125), f.P(0.0, 0.0065, 0.105), f.P(-0.11, 0.0065, 0.125), f.P(0.0, 0.0065, 0.115))
	}
	m.SetMat(old)
}

func xwmPowerFist(m *Mesh, c *SFCtx, pf Frame, ak, gold RGB) {
	m.BevelBox(pf, 0.06, 0.055, 0.06, 0.02, ak, ak.Scale(1.05))
	old := m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		y := -0.036 + float64(i)*0.024
		m.BevelBox(pf.At(0.075, y, -0.008), 0.02, 0.01, 0.04, 0.006, hwiGun, hwiGun.Scale(1.2))
	}
	m.BevelBox(pf.At(0.03, -0.06, -0.015), 0.03, 0.012, 0.024, 0.006, hwiGun, hwiGun.Scale(1.2))
	m.SetMat(MatPaint)
	m.BevelBox(pf.At(0.0, 0, 0.065), 0.04, 0.04, 0.01, 0.006, gold, gold)
	if c.Fight && c.Atk > 0.3 {
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0x80c8ff), pf.P(0.1, 0, -0.01), 0.06)
	}
	m.SetMat(old)
}

func xwmStormShield(m *Mesh, p V3, ak, gold, pc RGB) {
	f := Frame{p, v3(0, -1, 0), v3(1, 0.25, 0).Norm(), v3(0, 0, 1)}
	sh := [][2]float64{{-0.09, 0.14}, {0.09, 0.14}, {0.1, -0.04}, {0.06, -0.14}, {0, -0.18}, {-0.06, -0.14}, {-0.1, -0.04}}
	m.Extrude(f, sh, -0.01, 0.012, 0.006, pc, pc)
	m.Extrude(f, polyInset(sh, 0.015), 0.012, 0.02, 0.004, ak.Scale(0.9), ak)
	cross := [][2]float64{{-0.015, 0.1}, {0.015, 0.1}, {0.015, 0.02}, {0.07, 0.02}, {0.07, -0.01}, {0.015, -0.01}, {0.015, -0.12}, {-0.015, -0.12}, {-0.015, -0.01}, {-0.07, -0.01}, {-0.07, 0.02}, {-0.015, 0.02}}
	m.Extrude(f, cross, 0.02, 0.028, 0.003, gold.Scale(0.85), gold)
}

func xwmNarthecium(m *Mesh, af Frame, el, hd V3) {
	p := lerp3(el, hd, 0.65).Add(af.Z.Mul(-0.045))
	f := Frame{p, af.X, af.Y, af.Z}
	old := m.SetMat(MatMetal)
	m.BevelBox(f, 0.06, 0.035, 0.022, 0.008, hwiSteel.Scale(1.2), hwiSteel.Scale(1.3))
	m.SetMat(MatGlass)
	for _, y := range []float64{-0.02, 0, 0.02} {
		m.LatheAxis(f.P(-0.02, y, -0.02), f.Z.Mul(-1), 0.03, [][2]float64{{0, 0.007}, {1, 0.007}}, 6, hexc(0xd02020), true)
	}
	m.SetMat(MatMetal)
	m.Tube(f.P(0.05, 0, 0), f.P(0.13, 0, -0.005), 0.006, 6, hwiSteel.Scale(1.4))
	m.LatheAxis(f.P(0.13, 0, -0.005), f.X, 0.035, [][2]float64{{0, 0.01}, {1, 0}}, 6, hwiSteel.Scale(1.5), true)
	m.SetMat(old)
}

func xwmCape(m *Mesh, c *SFCtx, top V3, hw, l float64, col, trim RGB) {
	old := m.SetMat(MatCloth)
	stp := c.Walk * 0.03
	if c.Anim == 1 {
		stp -= 0.04
	}
	a0, a1 := top.Add(v3(0, -hw, 0)), top.Add(v3(0, hw, 0))
	mid := top.Add(v3(-0.03, 0, 0))
	b0 := top.Add(v3(-0.12+stp, -hw*1.35, -l))
	b1 := top.Add(v3(-0.12+stp, hw*1.35, -l))
	bm := top.Add(v3(-0.16+stp, 0, -l*1.02))
	m.Face(col, a0, mid, bm, b0)
	m.Face(col.Scale(0.88), mid, a1, b1, bm)
	m.Face(col.Scale(0.7), b0, bm, mid, a0)
	m.Face(col.Scale(0.62), bm, b1, a1, mid)
	dn := v3(0, 0, 0.03)
	m.Face(trim, b0, bm, bm.Add(dn), b0.Add(dn))
	m.Face(trim, bm, b1, b1.Add(dn), bm.Add(dn))
	m.SetMat(old)
}

func xwmBackBanner(m *Mesh, c *SFCtx, base V3, h float64, col, trim, gold RGB) {
	old := m.SetMat(MatMetal)
	top := base.Add(v3(-0.02, 0, h))
	m.Tube(base, top, 0.012, 6, hwiGun)
	m.Tube(top.Add(v3(0, -0.16, -0.02)), top.Add(v3(0, 0.16, -0.02)), 0.01, 6, gold)
	hwiCrest(m, Frame{top.Add(v3(0, 0, 0.03)), v3(0, -1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.08, 0.01, gold)
	m.SetMat(MatCloth)
	stp := c.Walk * 0.02
	f := Frame{top.Add(v3(-0.005, 0, -0.03)), v3(0, -1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	P := func(x, z float64) V3 {
		return f.P(x, 0, z).Add(v3(-stp*(-z), 0, 0))
	}
	m.Face(col, P(-0.15, 0), P(0.15, 0), P(0.15, -0.42), P(0, -0.5), P(-0.15, -0.42))
	m.Face(col.Scale(0.75), P(-0.15, -0.42), P(0, -0.5), P(0.15, -0.42), P(0.15, 0), P(-0.15, 0))
	m.Face(trim, f.P(-0.15, 0.003, -0.04), f.P(0.15, 0.003, -0.04), f.P(0.15, 0.003, -0.07), f.P(-0.15, 0.003, -0.07))
	m.SetMat(MatPaint)
	m.LatheAxis(f.P(0, 0.003, -0.22), f.Y, 0.006, [][2]float64{{0, 0.07}, {1, 0.066}}, 14, trim, true)
	m.LatheAxis(f.P(0, 0.009, -0.22), f.Y, 0.006, [][2]float64{{0, 0.035}, {1, 0.032}}, 10, xwmBlood, true)
	m.SetMat(old)
}

func xwmServoArms(m *Mesh, c *SFCtx, base V3, n int) {
	old := m.SetMat(MatMetal)
	m.BevelBox(WorldFrame().At(base.X, base.Y, base.Z), 0.05, 0.1, 0.08, 0.02, hwiSteel, hwiSteel.Scale(1.1))
	for i := 0; i < n; i++ {
		d := []float64{-1, 1, 0}[i%3]
		stp := c.Atk * 0.04 * d
		p0 := base.Add(v3(0.0, d*0.07, 0.06))
		p1 := p0.Add(v3(-0.02, d*0.1, 0.2))
		p2 := p1.Add(v3(0.22+stp, d*0.06, 0.02))
		if d == 0 {
			p1 = p0.Add(v3(-0.04, 0, 0.26))
			p2 = p1.Add(v3(0.24, 0, 0.06))
		}
		m.Tube(p0, p1, 0.016, 6, hwiSteel)
		m.Tube(p1, p2, 0.013, 6, hwiSteel.Scale(1.15))
		m.Sphere(p1.X, p1.Y, p1.Z, 0.022, 6, hwiJoint)
		f := FrameAlong(p1, p2, v3(0, 0, 1))
		switch i % 3 {
		case 0:
			for _, s := range []float64{-1, 1} {
				m.Tube(p2, p2.Add(f.X.Mul(0.06)).Add(f.Y.Mul(s*0.025)), 0.007, 5, hwiGun)
			}
		case 1:
			m.LatheAxis(p2, f.X, 0.05, [][2]float64{{0, 0.014}, {1, 0.004}}, 6, hwiBrass, true)
			if c.Fight {
				m.GlowDot(hexc(0x80d0ff), p2.Add(f.X.Mul(0.06)), 0.02)
			}
		default:
			m.LatheAxis(p2, f.X, 0.07, [][2]float64{{0, 0.016}, {1, 0}}, 6, hwiSteel.Scale(1.3), true)
		}
	}
	m.SetMat(old)
}

var (
	xwmRed    = hexc(0x8a1c1c)
	xwmCream  = hexc(0xc9b98a)
	xwmSil    = hexc(0xa8b0b8)
	xwmAshGld = hexc(0xd8c070)
	xwmAshRed = hexc(0xa01820)
)

func xwmLasTwin(m *Mesh, c *SFCtx, f Frame, s float64, n int) {
	old := m.SetMat(MatMetal)
	for i := 0; i < n; i++ {
		y := (float64(i) - float64(n-1)/2) * 0.05 * s
		m.BevelBox(f.At(0.02*s, y, 0), 0.07*s, 0.02*s, 0.026*s, 0.006*s, hwiGun, hwiGun.Scale(1.2))
		m.Tube(f.P(0.08*s, y, 0), f.P(0.3*s, y, 0), 0.011*s, 8, hwiGun)
		for k := 0; k < 3; k++ {
			x := 0.14*s + float64(k)*0.035*s
			m.Tube(f.P(x, y, 0), f.P(x+0.014*s, y, 0), 0.018*s, 8, hwiGun.Scale(1.25))
		}
		if c.Fight && c.Atk > 0.5 {
			m.GlowDot(hexc(0xff4030), f.P(0.32*s, y, 0), 0.03*s)
		}
	}
	m.BevelBox(f.At(-0.03*s, 0, 0.035*s), 0.04*s, 0.02*s, 0.012*s, 0.004*s, hwiBrass, hwiBrass)
	m.SetMat(old)
}

func xwmAssaultCannon(m *Mesh, c *SFCtx, f Frame, s float64, twin bool) {
	old := m.SetMat(MatMetal)
	ys := []float64{0}
	if twin {
		ys = []float64{-0.04, 0.04}
	}
	for _, y := range ys {
		m.BevelBox(f.At(0, y*s, 0), 0.06*s, 0.028*s, 0.03*s, 0.008*s, hwiGun, hwiGun.Scale(1.2))
		m.LatheAxis(f.P(0.06*s, y*s, 0), f.X, 0.2*s, [][2]float64{{0, 0.022 * s}, {0.1, 0.018 * s}, {0.9, 0.018 * s}, {1, 0.022 * s}}, 6, hwiGun.Scale(1.1), true)
		for _, x := range []float64{0.08, 0.24} {
			m.LatheAxis(f.P(x*s, y*s, 0), f.X, 0.02*s, [][2]float64{{0, 0.026 * s}, {1, 0.026 * s}}, 8, hwiGun.Scale(1.3), true)
		}
		if c.Fight && c.Atk > 0.4 {
			m.GlowDot(xwmGlowF, f.P(0.29*s, y*s, 0), 0.035*s)
		}
	}
	m.SetMat(old)
}

func xwmFlamestorm(m *Mesh, c *SFCtx, f Frame, s float64) {
	old := m.SetMat(MatMetal)
	m.LatheAxis(f.P(-0.02*s, 0, 0), f.X, 0.22*s, [][2]float64{{0, 0.04 * s}, {0.5, 0.035 * s}, {0.8, 0.03 * s}, {0.9, 0.04 * s}, {1, 0.036 * s}}, 10, hwiGun, true)
	m.LatheAxis(f.P(-0.04*s, 0, -0.05*s), f.X, 0.14*s, [][2]float64{{0, 0.025 * s}, {0.1, 0.03 * s}, {0.9, 0.03 * s}, {1, 0.025 * s}}, 10, hwiBrass, true)
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0x60a0ff), f.P(0.205*s, 0, 0), 0.012*s)
	if c.Fight && c.Atk > 0.3 {
		for i := 1; i <= 3; i++ {
			t := float64(i)
			m.GlowDot(hexc(0xffa030), f.P((0.22+0.09*t)*s, 0, -0.01*t*s), (0.04+0.025*t)*s)
		}
	}
	m.SetMat(old)
}

func xwmHurricane(m *Mesh, c *SFCtx, f Frame, s float64) {
	for _, z := range []float64{-0.05, 0, 0.05} {
		hwiStormAutogun(m, c, f.At(0, 0, z*s), s*0.9)
	}
}

func xwmMissileBox(m *Mesh, c *SFCtx, f Frame, col, trim RGB, s, el float64) {
	dk := col.Scale(0.72)
	m.LatheAxis(f.P(0, 0, 0), v3(0, 0, 1), 0.03, [][2]float64{{0, 0.15}, {1, 0.14}}, 14, dk, true)
	m.BevelBox(f.At(0, 0, 0.06), 0.06, 0.1, 0.035, 0.01, dk, col)
	bf := Frame{f.P(0.02, 0, 0.1+0.1*s), v3(math.Cos(el), 0, math.Sin(el)), v3(0, 1, 0), v3(-math.Sin(el), 0, math.Cos(el))}
	m.BevelBox(bf, 0.16*s, 0.17*s, 0.08*s, 0.015, col, col.Scale(1.06))
	m.BevelBox(bf.At(0, 0, 0.081*s), 0.15*s, 0.012, 0.004, 0.002, trim, trim)
	for _, d := range []float64{-1, 1} {
		m.Face(c.PC, bf.P(-0.14*s, d*0.1705*s, -0.02), bf.P(0.12*s, d*0.1705*s, -0.02), bf.P(0.12*s, d*0.1705*s, 0.02), bf.P(-0.14*s, d*0.1705*s, 0.02))
	}
	m.SetMat(MatFlat)
	n := 4
	if s > 1.1 {
		n = 5
	}
	for i := 0; i < n; i++ {
		for j := 0; j < 2; j++ {
			y := (float64(i) - float64(n-1)/2) * 0.3 * s / float64(n)
			z := (float64(j) - 0.5) * 0.08 * s
			p := bf.P(0.161*s, y, z)
			r := 0.022 * s
			m.Face(hexc(0x141414), p.Add(bf.Y.Mul(-r)).Add(bf.Z.Mul(-r)), p.Add(bf.Y.Mul(r)).Add(bf.Z.Mul(-r)), p.Add(bf.Y.Mul(r)).Add(bf.Z.Mul(r)), p.Add(bf.Y.Mul(-r)).Add(bf.Z.Mul(r)))
			if c.Fight && c.Atk > 0.6 && (i+j)%3 == 0 {
				m.GlowDot(hexc(0xffb050), p.Add(bf.X.Mul(0.04)), 0.03*s)
			}
		}
	}
	m.SetMat(MatPaint)
}

func xwmHeavytrack(m *Mesh, c *SFCtx, L float64, col, trim RGB, v int) {
	m.ZBuf = true
	W := WorldFrame()
	paint, dk := col, col.Scale(0.7)
	m.SetMat(MatPaint)
	path := [][2]float64{{-0.42, 0.03}, {0.32, 0.03}, {0.5, 0.2}, {0.53, 0.3}, {0.47, 0.37}, {-0.43, 0.37}, {-0.5, 0.3}, {-0.5, 0.15}}
	plate := polyInset(path, 0.03)
	phase := 0.0
	if c.Anim == 1 {
		phase = c.Walk * 0.5
	}
	for _, d := range []float64{-1, 1} {
		ya, yb := d*0.23, d*0.38
		if d < 0 {
			ya, yb = yb, ya
		}
		m.SetMat(MatMetal)
		m.TrackLoop(W, path, ya, yb, 0.026, 0.04, phase, hwiGun)
		m.SetMat(MatPaint)
		pa, pb := d*0.235, d*0.37
		if d < 0 {
			pa, pb = pb, pa
		}
		m.Extrude(W, plate, pa, pb, 0.01, paint, paint)
		outer := polyInset(plate, 0.025)
		oa, ob := d*0.37, d*0.378
		if d < 0 {
			oa, ob = ob, oa
		}
		m.Extrude(W, outer, oa, ob, 0.003, paint.Scale(1.04), paint.Scale(1.04))
		n := v3(0, d, 0)
		for i := range outer {
			j := (i + 1) % len(outer)
			a := v3(outer[i][0], d*0.379, outer[i][1])
			b := v3(outer[j][0], d*0.379, outer[j][1])
			if a.Sub(b).Len() > 0.12 {
				exuHDRivets(m, lerp3(a, b, 0.05), lerp3(a, b, 0.95), n, 0.07, 0.006, trim)
			}
		}
		m.Face(c.PC, v3(-0.42, d*0.2, 0.3405), v3(0.44, d*0.2, 0.3405), v3(0.44, d*0.37, 0.3405), v3(-0.42, d*0.37, 0.3405))
		m.Groove(v3(-0.1, d*0.38, 0.06), v3(-0.1, d*0.38, 0.33), n, 0.006, dk)
		m.Groove(v3(0.22, d*0.38, 0.06), v3(0.22, d*0.38, 0.33), n, 0.006, dk)
	}
	hull := [][2]float64{{-0.48, 0.08}, {0.42, 0.08}, {0.52, 0.18}, {0.42, 0.42}, {0.2, 0.45}, {-0.44, 0.45}, {-0.48, 0.4}}
	m.Extrude(W, hull, -0.235, 0.235, 0.014, paint, paint)
	rf := FrameAlong(v3(0.52, 0, 0.18), v3(0.42, 0, 0.42), v3(1, 0, 0.3))
	m.BevelBox(rf.At(0.13, 0, -0.004), 0.11, 0.17, 0.008, 0.004, dk, dk)
	exuICrestX(m, v3(0.49, 0, 0.3), 0.11, hwiGold)
	for _, y := range []float64{-0.16, 0.16} {
		m.Groove(rf.P(0.02, y, -0.0125), rf.P(0.24, y, -0.0125), rf.Z.Mul(-1), 0.006, dk.Scale(0.6))
	}
	m.BevelBox(W.At(-0.3, 0, 0.48), 0.13, 0.19, 0.04, 0.012, paint, paint.Scale(1.04))
	m.SetMat(MatGrate)
	m.BevelBox(W.At(-0.3, 0, 0.521), 0.1, 0.15, 0.003, 0.001, hexc(0x2a2a2a), hexc(0x3a3a3a))
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		b := v3(-0.47, d*0.15, 0.4)
		m.Tube(b, b.Add(v3(-0.02, 0, 0.16)), 0.022, 10, hwiGun)
		m.SetMat(MatFlat)
		m.LatheAxis(b.Add(v3(-0.02, 0, 0.16)), v3(0, 0, 1), 0.002, [][2]float64{{0, 0.015}, {1, 0.015}}, 8, hexc(0x0c0c0c), true)
		m.SetMat(MatMetal)
		hwiSmoke(m, v3(0.3, d*0.2, 0.45), d)
	}
	for _, d := range []float64{-1, 1} {
		lp := v3(0.5, d*0.3, 0.33)
		m.LatheAxis(lp.Add(v3(-0.03, 0, 0)), v3(1, 0, 0), 0.04, [][2]float64{{0, 0.02}, {1, 0.024}}, 10, hwiGun, true)
		m.GlowDot(hwiLamp, lp.Add(v3(0.012, 0, 0)), 0.015)
	}
	m.SetMat(MatPaint)
	hwiHatch(m, v3(0.02, 0.1, 0.45), 0.05, paint)
	for _, d := range []float64{-1, 1} {
		sp := v3(0.05, d*0.38, 0.22)
		m.Extrude(Frame{sp, v3(1, 0, 0), v3(0, d, 0), v3(0, 0, 1)}, [][2]float64{{-0.12, -0.08}, {0.08, -0.08}, {0.13, -0.03}, {0.13, 0.06}, {0.06, 0.1}, {-0.12, 0.1}}, 0, 0.07, 0.012, paint, paint.Scale(1.04))
		m.BevelBox(W.At(sp.X+0.0, sp.Y+d*0.071, sp.Z+0.01), 0.1, 0.004, 0.06, 0.003, trim, trim)
		gf := Frame{sp.Add(v3(0.13, d*0.035, 0.02)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		switch v {
		case 1:
			xwmHurricane(m, c, gf.At(0.02, 0, 0), 0.6)
		case 2:
			xwmFlamestorm(m, c, gf, 0.75)
		case 4:
			hwiHeavyAutogun(m, c, gf.At(0.03, 0, 0), 0.6, true)
		case 6:
			xwmLasTwin(m, c, gf, 0.75, 3)
		default:
			xwmLasTwin(m, c, gf, 0.75, 2)
		}
	}
	tp := v3(0.15, 0, 0.45)
	m.SetMat(MatPaint)
	m.LatheAxis(tp, v3(0, 0, 1), 0.03, [][2]float64{{0, 0.07}, {1, 0.065}}, 12, dk, true)
	tf := Frame{tp.Add(v3(0.0, 0, 0.06)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	switch v {
	case 1, 2:
		m.BevelBox(tf.At(0, 0, 0), 0.06, 0.07, 0.035, 0.01, paint, paint)
		xwmAssaultCannon(m, c, tf.At(0.05, 0, 0), 0.6, true)
	case 3:
		xwmMissileBox(m, c, W.At(-0.1, 0, 0.45), paint, trim, 1.0, 0.5)
		hwiHeavyAutogun(m, c, tf, 0.5, true)
	case 4:
		hwiHeavyAutogun(m, c, tf, 0.6, true)
		hwiHeavyAutogun(m, c, Frame{v3(-0.15, 0.12, 0.55), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.5, true)
		m.SetMat(MatMetal)
		for _, q := range [][2]float64{{-0.4, -0.15}, {-0.4, 0.15}, {-0.2, -0.17}} {
			m.Tube(v3(q[0], q[1], 0.52), v3(q[0]-0.04, q[1], 1.0), 0.005, 4, hwiGun)
		}
		m.LatheAxis(v3(-0.18, -0.08, 0.52), v3(0.3, 0, 1).Norm(), 0.03, [][2]float64{{0, 0.01}, {0.4, 0.05}, {1, 0.08}}, 12, trim, false)
	case 5:
		hwiHeavyAutogun(m, c, tf, 0.6, true)
		m.SetMat(MatPaint)
		m.BevelBox(W.At(0.47, 0, 0.3), 0.07, 0.14, 0.1, 0.02, paint, paint)
		m.SetMat(MatMetal)
		rc := 0.0
		if c.Fight {
			rc = c.Atk * 0.03
		}
		g := v3(0.52-rc, 0, 0.3)
		m.LatheAxis(g, v3(1, 0, 0), 0.16, [][2]float64{{0, 0.07}, {0.6, 0.065}, {0.75, 0.08}, {1, 0.075}}, 14, hwiGun, true)
		m.SetMat(MatFlat)
		m.LatheAxis(g.Add(v3(0.161, 0, 0)), v3(1, 0, 0), 0.002, [][2]float64{{0, 0.045}, {1, 0.045}}, 12, hexc(0x0a0a0a), true)
		if c.Fight && c.Atk > 0.55 {
			m.GlowDot(hexc(0xffc070), g.Add(v3(0.21, 0, 0)), 0.08)
		}
	case 6:
		xwmLasTwin(m, c, tf, 0.7, 2)
		for _, d := range []float64{-1, 1} {
			xwmLasTwin(m, c, Frame{v3(0.48, d*0.12, 0.25), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.55, 1)
		}
	default:
		hwiHeavyAutogun(m, c, tf, 0.6, true)
	}
	m.SetMat(MatPaint)
	m.Transform(func(p V3) V3 {
		return v3(p.X*L, p.Y*L, p.Z*L*0.88)
	})
}

const (
	xwdAssault = iota
	xwdFist
	xwdPlasma
	xwdMissile
	xwdFlamer
	xwdHammer
	xwdPsycan
	xwdDoom
	xwdLascan
)

type xwmIronhulkOpt struct {
	Armor, Trim, Dark RGB
	R, L              int
	Ironclad          bool
	Venerable         bool
	Shoulder          bool
	Cape              RGB
	GK                bool
	Eye               RGB
}

func xwmIronhulk(m *Mesh, c *SFCtx, H float64, o xwmIronhulkOpt) {
	m.ZBuf = true
	W := WorldFrame()
	ak, gold := o.Armor, hwiGold
	if o.GK {
		gold = hwiAshGold
	}
	dk := o.Dark
	if dk == (RGB{}) {
		dk = hexc(0x3a3a3e)
	}
	eye := o.Eye
	if eye == (RGB{}) {
		eye = hexc(0x50ff60)
	}
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		ph := c.Walk * 0.3 * d
		hip := v3(-0.02, d*0.17, 0.4)
		knee := v3(0.05+math.Sin(ph)*0.08, d*0.2, 0.24)
		ank := v3(math.Sin(ph)*0.1, d*0.21, 0.08)
		m.SetMat(MatFlat)
		m.Sphere(hip.X, hip.Y, hip.Z, 0.07, 8, hwiJoint)
		m.Sphere(knee.X, knee.Y, knee.Z, 0.06, 8, hwiJoint)
		m.SetMat(MatPaint)
		tf := m.HDLimb(hip, knee, v3(1, 0, 0), 0.16, 0.16, 0.17, 0.17, 0.14, 0.14, 0.035, dk)
		sf := m.HDLimb(knee, ank, v3(1, 0, 0), 0.14, 0.14, 0.15, 0.15, 0.13, 0.13, 0.032, dk)
		th := 0.022
		if o.Ironclad {
			th = 0.034
		}
		m.BevelBox(Frame{lerp3(hip, knee, 0.45).Add(tf.Z.Mul(0.085)), tf.X, tf.Y, tf.Z}, 0.1, 0.1, th, 0.016, ak, ak)
		m.BevelBox(Frame{lerp3(knee, ank, 0.5).Add(sf.Z.Mul(0.075)), sf.X, sf.Y, sf.Z}, 0.07, 0.085, th*0.9, 0.014, ak, ak)
		m.BevelBox(Frame{knee.Add(tf.Z.Mul(0.065)), tf.X, tf.Y, tf.Z}, 0.05, 0.07, 0.02, 0.014, ak.Scale(1.06), ak.Scale(1.06))
		if o.Ironclad {
			exuHDRivets(m, lerp3(knee, ank, 0.2).Add(sf.Z.Mul(0.11)), lerp3(knee, ank, 0.8).Add(sf.Z.Mul(0.11)), sf.Z, 0.035, 0.008, o.Trim)
		}
		m.SetMat(MatMetal)
		m.Tube(hip.Add(v3(-0.06, d*0.05, 0)), ank.Add(v3(-0.05, d*0.04, 0.06)), 0.012, 6, hwiSteel)
		m.SetMat(MatPaint)
		for _, a := range []float64{-0.35, 0.35} {
			dir := v3(math.Cos(a), math.Sin(a), 0)
			m.BevelBox(Frame{ank.Add(dir.Mul(0.08)).Add(v3(0, 0, -0.05)), dir, v3(-dir.Y, dir.X, 0), v3(0, 0, 1)}, 0.08, 0.04, 0.03, 0.012, ak.Scale(0.85), ak)
		}
		m.BevelBox(W.At(ank.X-0.07, ank.Y, 0.03), 0.05, 0.04, 0.028, 0.01, ak.Scale(0.85), ak)
		m.BevelBox(W.At(ank.X, ank.Y, 0.06), 0.06, 0.06, 0.035, 0.015, dk, dk)
	}
	m.BevelBox(W.At(-0.02, 0, 0.43), 0.12, 0.2, 0.05, 0.02, dk, dk)
	m.SetMat(MatFlat)
	m.LatheAxis(v3(-0.01, 0, 0.47), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.16}, {1, 0.15}}, 14, hwiJoint, true)
	m.SetMat(MatPaint)
	z0 := 0.5
	m.LoftF(W, []float64{-0.2, -0.14, 0.18, 0.23}, [][][2]float64{hwiSecZ(secOctC(0.38, 0.34, 0.08), z0+0.2), hwiSecZ(secOctC(0.44, 0.4, 0.09), z0+0.2), hwiSecZ(secOctC(0.44, 0.4, 0.09), z0+0.2), hwiSecZ(secOctC(0.38, 0.34, 0.08), z0+0.21)}, ak, true)
	if o.Ironclad {
		for _, d := range []float64{-1, 1} {
			m.BevelBox(W.At(0.0, d*0.225, z0+0.2), 0.17, 0.018, 0.15, 0.012, ak.Scale(0.92), ak)
			exuHDRivets(m, v3(-0.14, d*0.244, z0+0.32), v3(0.14, d*0.244, z0+0.32), v3(0, d, 0), 0.05, 0.009, o.Trim)
			exuHDRivets(m, v3(-0.14, d*0.244, z0+0.08), v3(0.14, d*0.244, z0+0.08), v3(0, d, 0), 0.05, 0.009, o.Trim)
		}
	}
	sf := Frame{v3(0.232, 0, z0+0.2), v3(0, -1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	sarc := ak.Scale(0.9)
	if o.Venerable {
		sarc = gold.Scale(0.9)
	}
	m.Extrude(sf, [][2]float64{{-0.15, -0.14}, {0.15, -0.14}, {0.17, 0.12}, {0.1, 0.16}, {-0.1, 0.16}, {-0.17, 0.12}}, 0, 0.012, 0.004, gold.Scale(0.85), gold)
	m.Extrude(sf, [][2]float64{{-0.13, -0.12}, {0.13, -0.12}, {0.15, 0.11}, {0.09, 0.14}, {-0.09, 0.14}, {-0.15, 0.11}}, 0.012, 0.018, 0.003, sarc, sarc.Scale(1.05))
	ef := Frame{sf.P(0, 0.018, 0), sf.X, sf.Y, sf.Z}
	if o.GK {
		m.Extrude(ef, [][2]float64{{-0.07, -0.05}, {0.07, -0.05}, {0.07, 0.04}, {-0.07, 0.04}}, 0, 0.01, 0.003, gold.Scale(0.85), gold)
		m.Extrude(Frame{sf.P(0, 0.028, 0), sf.X, sf.Y, sf.Z}, [][2]float64{{-0.012, -0.1}, {0.012, -0.1}, {0.012, 0.08}, {0, 0.11}, {-0.012, 0.08}}, 0, 0.008, 0.002, hwiSteel.Scale(1.4), hwiSteel.Scale(1.4))
	} else {
		hwiCrest(m, ef.At(0, 0, 0.05), 0.13, 0.012, gold)
		m.LatheAxis(ef.P(0, 0, -0.04), ef.Y, 0.01, [][2]float64{{0, 0.05}, {1, 0.047}}, 14, xwmBRCream, true)
		m.Stud(ef.P(0, 0.01, -0.04), ef.Y, 0.026, 0.01, xwmBlood)
	}
	if o.Venerable || o.GK {
		hwiPurity(m, sf.P(-0.12, 0.02, 0.08), v3(1, 0, 0), 0.025)
		hwiPurity(m, sf.P(0.12, 0.02, 0.08), v3(1, 0, 0), 0.025)
	}
	cloth := o.Cape
	if cloth == (RGB{}) {
		cloth = o.Trim
	}
	m.SetMat(MatCloth)
	stp := c.Walk * 0.03
	m.Face(cloth, sf.P(-0.12, 0.01, -0.14), sf.P(0.12, 0.01, -0.14), sf.P(0.13, 0.03+stp, -0.36), sf.P(0, 0.035+stp, -0.42), sf.P(-0.13, 0.03+stp, -0.36))
	m.Face(gold, sf.P(0.13, 0.031+stp, -0.36), sf.P(0, 0.036+stp, -0.42), sf.P(-0.13, 0.031+stp, -0.36), sf.P(-0.13, 0.031+stp, -0.33), sf.P(0, 0.036+stp, -0.39), sf.P(0.13, 0.031+stp, -0.33))
	if o.Cape != (RGB{}) && o.Venerable {
		xwmCape(m, c, v3(-0.2, 0, z0+0.4), 0.2, z0+0.3, o.Cape, gold)
	}
	m.SetMat(MatPaint)
	hz := z0 + 0.42
	m.LatheAxis(v3(0.12, 0, hz-0.02), v3(0, 0, 1), 0.09, [][2]float64{{0, 0.075}, {0.5, 0.075}, {0.85, 0.06}, {1, 0.02}}, 14, ak, true)
	m.BevelBox(W.At(0.18, 0, hz+0.02), 0.03, 0.055, 0.035, 0.012, ak.Scale(0.95), ak)
	m.SetMat(MatFlat)
	for _, d := range []float64{-1, 1} {
		m.GlowDot(eye, v3(0.21, d*0.03, hz+0.035), 0.012)
	}
	m.SetMat(MatPaint)
	if o.GK || o.Venerable {
		m.LatheAxis(v3(0.12, 0, hz+0.04), v3(0, 0, 1), 0.012, [][2]float64{{0, 0.076}, {1, 0.074}}, 14, gold, true)
	}
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		b := v3(-0.17, d*0.11, z0+0.36)
		m.Tube(b, b.Add(v3(-0.04, 0, 0.2)), 0.03, 10, dk)
		m.LatheAxis(b.Add(v3(-0.03, 0, 0.14)), v3(-0.2, 0, 1).Norm(), 0.06, [][2]float64{{0, 0.036}, {1, 0.036}}, 10, gold.Scale(0.8), true)
	}
	m.SetMat(MatPaint)
	if o.Shoulder {
		mp := W.At(-0.06, 0.13, z0+0.44)
		m.BevelBox(mp, 0.08, 0.06, 0.05, 0.012, ak, ak.Scale(1.05))
		m.SetMat(MatFlat)
		for _, y := range []float64{-0.025, 0.025} {
			m.LatheAxis(mp.P(0.075, y, 0.0), v3(1, 0, 0), 0.008, [][2]float64{{0, 0.018}, {1, 0.018}}, 8, hexc(0x141414), true)
			m.LatheAxis(mp.P(0.082, y, 0.0), v3(1, 0, 0), 0.03, [][2]float64{{0, 0.014}, {1, 0}}, 8, hexc(0xa03020), true)
		}
		m.SetMat(MatPaint)
	}
	lift := c.Atk * 0.04
	for _, d := range []float64{-1, 1} {
		sh := v3(0.0, d*0.22, z0+0.28)
		m.LatheAxis(sh.Add(v3(0, -d*0.04, 0)), v3(0, d, 0), 0.1, [][2]float64{{0, 0.11}, {0.7, 0.105}, {1, 0.08}}, 14, ak, true)
		m.LatheAxis(sh.Add(v3(0, d*0.03, 0)), v3(0, d, 0), 0.025, [][2]float64{{0, 0.115}, {1, 0.115}}, 14, c.PC, false)
		ab := sh.Add(v3(0.04, d*0.08, -0.1))
		w := o.R
		if d > 0 {
			w = o.L
		}
		xwmIronhulkArm(m, c, ab, w, ak, dk, gold, lift)
	}
	m.Transform(func(p V3) V3 {
		return p.Mul(H)
	})
}

func xwmIronhulkArm(m *Mesh, c *SFCtx, ab V3, w int, ak, dk, gold RGB, lift float64) {
	W := WorldFrame()
	fire := c.Fight && c.Atk > 0.5
	switch w {
	case xwdFist, xwdDoom, xwdHammer:
		m.BevelBox(W.At(ab.X, ab.Y, ab.Z), 0.09, 0.07, 0.08, 0.02, ak, ak)
		fp := W.At(ab.X+0.12+c.Atk*0.06, ab.Y, ab.Z-0.08+lift)
		if w == xwdHammer {
			m.BevelBox(fp, 0.07, 0.07, 0.07, 0.02, ak, ak)
			m.SetMat(MatMetal)
			m.BevelBox(fp.At(0.12, 0, -0.02), 0.06, 0.1, 0.09, 0.02, hwiSteel.Scale(0.9), hwiSteel)
			m.BevelBox(fp.At(0.12, 0, -0.02), 0.064, 0.104, 0.02, 0.006, gold, gold)
			m.SetMat(MatPaint)
			if c.Fight && c.Atk > 0.3 {
				m.GlowDot(hexc(0x80c8ff), fp.P(0.2, 0, -0.02), 0.07)
			}
			return
		}
		m.BevelBox(fp, 0.09, 0.08, 0.085, 0.025, ak, ak.Scale(1.05))
		m.SetMat(MatMetal)
		for i := 0; i < 4; i++ {
			y := -0.05 + float64(i)*0.033
			m.BevelBox(fp.At(0.11, y, -0.02), 0.03, 0.014, 0.065, 0.008, dk, dk.Scale(1.3))
		}
		m.BevelBox(fp.At(0.05, -0.085, -0.03), 0.04, 0.016, 0.03, 0.008, dk, dk.Scale(1.3))
		m.SetMat(MatPaint)
		m.BevelBox(fp.At(0.0, 0, 0.09), 0.07, 0.07, 0.012, 0.008, gold, gold)
		hwiStormAutogun(m, c, Frame{fp.P(0.02, 0, 0.12), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.9)
		if c.Fight && c.Atk > 0.3 {
			col := hexc(0x80c8ff)
			if w == xwdDoom {
				col = hwiPsy
			}
			m.SetMat(MatFlat)
			m.GlowDot(col, fp.P(0.15, 0, -0.02), 0.08)
			m.SetMat(MatPaint)
		}
	case xwdFlamer:
		m.BevelBox(W.At(ab.X, ab.Y, ab.Z), 0.09, 0.07, 0.08, 0.02, ak, ak)
		hwiFlamer(m, c, W.At(ab.X+0.1, ab.Y, ab.Z-0.02+lift), 1.3)
	default:
		m.BevelBox(W.At(ab.X, ab.Y, ab.Z), 0.12, 0.07, 0.08, 0.02, ak, ak)
		m.SetMat(MatMetal)
		g := ab.Add(v3(0.12, 0, -0.01+lift))
		switch w {
		case xwdAssault:
			xwmAssaultCannon(m, c, Frame{g, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 1.25, false)
		case xwdPlasma:
			m.LatheAxis(g, v3(1, 0, 0), 0.26, [][2]float64{{0, 0.055}, {0.2, 0.05}, {0.85, 0.045}, {1, 0.055}}, 12, dk, true)
			m.SetMat(MatFlat)
			for i := 0; i < 4; i++ {
				x := 0.06 + float64(i)*0.045
				m.LatheAxis(g.Add(v3(x, 0, 0)), v3(1, 0, 0), 0.018, [][2]float64{{0, 0.052}, {1, 0.052}}, 12, hexc(0x3a9aff), false)
			}
			if fire {
				m.GlowDot(hexc(0x90e0ff), g.Add(v3(0.3, 0, 0)), 0.07)
			}
		case xwdMissile:
			m.BevelBox(W.At(g.X+0.08, g.Y, g.Z), 0.12, 0.08, 0.07, 0.015, ak, ak.Scale(1.05))
			m.SetMat(MatFlat)
			for _, y := range []float64{-0.04, 0, 0.04} {
				for _, z := range []float64{-0.03, 0.03} {
					m.LatheAxis(g.Add(v3(0.2, y, z)), v3(1, 0, 0), 0.004, [][2]float64{{0, 0.016}, {1, 0.016}}, 8, hexc(0x141414), true)
				}
			}
			if fire {
				m.GlowDot(hexc(0xffb050), g.Add(v3(0.25, 0, 0)), 0.05)
			}
		case xwdPsycan:
			m.LatheAxis(g, v3(1, 0, 0), 0.08, [][2]float64{{0, 0.05}, {1, 0.045}}, 12, dk, true)
			m.Tube(g.Add(v3(0.08, 0, 0)), g.Add(v3(0.3, 0, 0)), 0.026, 12, hwiSteel.Scale(1.2))
			for i := 0; i < 4; i++ {
				x := 0.1 + float64(i)*0.045
				m.LatheAxis(g.Add(v3(x, 0, 0)), v3(1, 0, 0), 0.015, [][2]float64{{0, 0.036}, {1, 0.036}}, 12, gold.Scale(0.85), true)
			}
			m.LatheAxis(g.Add(v3(0.3, 0, 0)), v3(1, 0, 0), 0.05, [][2]float64{{0, 0.03}, {0.4, 0.042}, {1, 0.038}}, 12, gold, true)
			if fire {
				m.GlowDot(hwiPsy, g.Add(v3(0.38, 0, 0)), 0.05)
			}
		case xwdLascan:
			xwmLasTwin(m, c, Frame{g, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 1.1, 2)
		}
		m.SetMat(MatPaint)
	}
}

func xwmWallPal(f *SFFaction, pc RGB) xwmBP {
	return xwmBPal(&SFBCtx{F: f, PC: pc, Age: 2})
}

func xwmWallMesh(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	p := xwmWallPal(f, pc)
	h := 0.8
	if fort {
		h = 1.05
	}
	cx, cy := 0.5, 0.5
	band := p.Roof
	if p.Krs {
		band = hwiAshSilver
	}
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		ax, ay := float64(dirs8[d][0])*0.5, float64(dirs8[d][1])*0.5
		l := math.Hypot(ax, ay)
		dir := v3(ax/l, ay/l, 0)
		sd := v3(-dir.Y, dir.X, 0)
		fr := Frame{v3(cx, cy, 0).Add(dir.Mul(l / 2)), dir, sd, v3(0, 0, 1)}
		m.SetMat(MatCut)
		m.LoftF(fr, []float64{-l / 2, l/2 + 0.02}, [][][2]float64{{{-0.16, 0}, {0.16, 0}, {0.12, 0.25}, {0.12, h}, {-0.12, h}, {-0.12, 0.25}}, {{-0.16, 0}, {0.16, 0}, {0.12, 0.25}, {0.12, h}, {-0.12, h}, {-0.12, 0.25}}}, p.Wall, true)
		for _, s := range []float64{-1, 1} {
			m.Groove(fr.P(-l/2, s*0.121, h*0.55), fr.P(l/2, s*0.121, h*0.55), sd.Mul(s), 0.012, p.Wall.Scale(0.6))
			m.SetMat(MatPaint)
			m.BevelBox(fr.At(0, s*0.125, h-0.1), l/2, 0.006, 0.03, 0.004, band, band)
			m.SetMat(MatCut)
		}
		m.BevelBox(fr.At(0, 0, h+0.015), l/2+0.01, 0.14, 0.02, 0.006, p.Dark, p.Wall.Scale(0.9))
		n := int(math.Max(1, math.Round(l/0.25)))
		for i := 0; i < n; i++ {
			x := -l/2 + l*(float64(i)+0.5)/float64(n)
			m.BevelBox(fr.At(x+0.06, 0, h+0.035+0.05), 0.05, 0.12, 0.05, 0.01, p.Wall, p.Wall.Scale(1.06))
		}
	}
	m.SetMat(MatCut)
	W := WorldFrame().At(cx, cy, 0)
	m.ExtrudeZ(W, secOctC(0.38, 0.38, 0.06), 0, 0.12, 0.015, p.Stone.Scale(0.9), p.Stone)
	m.ExtrudeZ(W, secOctC(0.32, 0.32, 0.05), 0.12, h+0.12, 0.015, p.Wall, p.Wall.Scale(1.05))
	m.ExtrudeZ(W, secOctC(0.38, 0.38, 0.06), h+0.12, h+0.17, 0.012, p.Dark, p.Wall.Scale(0.9))
	m.SetMat(MatPaint)
	hwiSpire(m, v3(cx, cy, h+0.17), 0.12, 0.3, 6, p.Roof)
	hwiSkull(m, v3(cx+0.165, cy, h-0.05), v3(1, 0, 0), 0.04, hwiBone)
	hwiSkull(m, v3(cx, cy+0.165, h-0.05), v3(0, 1, 0), 0.04, hwiBone)
	return m
}

func xwmGateMesh(f *SFFaction, pc RGB, axis int, open bool, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	p := xwmWallPal(f, pc)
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
		c := fr.P(x, 0, 0)
		xwmBTower(m, p, c.X, c.Y, 0, 0.7, h+0.25, 0.5, true)
	}
	af := Frame{fr.P(L/2, 0.12, 0), fr.X, fr.Y, fr.Z}
	m.SetMat(MatCut)
	m.Extrude(af, [][2]float64{{-L/2 + 0.7, 0}, {-L/2 + 0.75, 0}, {-L/2 + 0.75, h * 0.2}, {0, h * 0.85}, {L/2 - 0.75, h * 0.2}, {L/2 - 0.75, 0}, {L/2 - 0.7, 0}, {L/2 - 0.7, h}, {-L/2 + 0.7, h}}, -0.24, 0, 0.015, p.Wall, p.Wall.Scale(1.05))
	m.BevelBox(fr.At(L/2, 0, h+0.03), L/2-0.68, 0.16, 0.03, 0.008, p.Dark, p.Wall.Scale(0.9))
	xwmBCrenLine(m, fr.P(0.75, 0.12, h+0.06), fr.P(L-0.75, 0.12, h+0.06), fr.Y, 6, 0.08, p.Wall, p.Wall.Scale(1.06))
	dz := 0.0
	if open {
		dz = h * 0.62
	}
	m.SetMat(MatMetal)
	for i := 0; i < 7; i++ {
		x := L/2 - 1.05 + 2.1*float64(i)/6
		m.Tube(fr.P(x, 0, dz), fr.P(x, 0, dz+h*0.8), 0.022, 4, hwiGun)
	}
	for _, z := range []float64{0.2, 0.45, 0.7} {
		m.Tube(fr.P(L/2-1.08, 0, dz+h*z), fr.P(L/2+1.08, 0, dz+h*z), 0.018, 4, hwiGun)
	}
	ef := Frame{fr.P(L/2, 0.13, 0), fr.X, fr.Y, fr.Z}
	xwmBEmblem(m, p, ef, 0, h*0.9, 0.3)
	m.SetMat(MatPaint)
	col := p.Roof
	if p.Krs {
		col = p.Trim
	}
	m.BevelBox(fr.At(L/2, 0.125, h-0.08), L/2-0.75, 0.006, 0.03, 0.004, col, col)
	return m
}

func xwoOkWarcryBanner(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	xwoOkPad(m, cx, cy, s*0.9, s*0.9)
	m.SetMat(MatCloth)
	for i := 0; i < 9; i++ {
		a := float64(i) / 9 * 2 * math.Pi
		m.BevelBox(WorldFrame().At(cx+math.Cos(a)*0.55, cy+math.Sin(a)*0.55, 0.1).Yaw(a+math.Pi/2), 0.15, 0.08, 0.06, 0.04, hexc(0x8a7a5a), hexc(0x9a8a68))
	}
	m.SetMat(MatScrap)
	for i := 0; i < 7; i++ {
		a := float64(i)/7*2*math.Pi + 0.3
		o := v3(math.Cos(a), math.Sin(a), 0)
		p := v3(cx+o.X*0.3, cy+o.Y*0.3, 0.26)
		f := Frame{p, v3(-o.Y, o.X, 0), o, v3(0, 0, 1)}.Roll(0.35)
		hwcScrap(m, f, 0.13, 0.22+0.04*xwoRnd(i, 1), 0.012, xwoOkCols[i%5], true)
	}
	H := 3.0 + 0.15*ag
	b := v3(cx, cy, 0.05)
	top := v3(cx-0.06, cy+0.04, H)
	m.SetMat(MatMetal)
	m.Tube(b, top, 0.065, 8, xwoPlank)
	for _, t := range []float64{0.15, 0.45, 0.75} {
		m.LatheAxis(lerp3(b, top, t), top.Sub(b).Norm(), 0.06, [][2]float64{{0, 0.075}, {1, 0.075}}, 8, hwcOkIron.Scale(1.2), false)
	}
	u := v3(-1, 1, 0).Norm()
	nrm := v3(1, 1, 0).Norm()
	bt := lerp3(b, top, 0.9)
	hwcBanner(m, bt, u, 1.15, 1.55, c.PC, xwoPlank)
	m.SetMat(MatFlat)
	hwcGlyph(m, bt.Add(v3(0, 0, -0.62)).Add(nrm.Mul(0.004)), u, v3(0, 0, 1), 0.36, 0.001, hwcOkBlack)
	m.SetMat(MatPaint)
	hwcChecks(m, bt.Add(u.Mul(-0.57)).Add(v3(0, 0, -1.32)).Add(nrm.Mul(0.003)), bt.Add(u.Mul(0.57)).Add(v3(0, 0, -1.32)).Add(nrm.Mul(0.003)), nrm, v3(0, 0, 1), 0.05, hwcOkYellow, hwcOkBlack)
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		e := bt.Add(u.Mul(d * 0.66))
		hwcSkull(m, e.Add(v3(0, 0, 0.06)), nrm, 0.07, xwoBone)
		hwcChain(m, e, e.Add(v3(0, 0, -0.5)).Add(u.Mul(d*0.02)), 0.0, 0.05, hwcOkIron.Scale(1.2))
		hwcSkull(m, e.Add(v3(0, 0, -0.58)), nrm, 0.055, xwoBone)
	}
	m.SetMat(MatPaint)
	gp := top.Add(v3(0, 0, 0.28))
	hwcGlyph(m, gp, u, v3(0, 0, 1), 0.26, 0.04, xwoBone)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		hwcHorn(m, []V3{gp.Add(u.Mul(d * 0.18)).Add(v3(0, 0, 0.1)), gp.Add(u.Mul(d * 0.34)).Add(v3(0, 0, 0.28)), gp.Add(u.Mul(d * 0.3)).Add(v3(0, 0, 0.5))}, 0.04, 6, xwoBone.Scale(0.9))
	}
	hwcSpike(m, top.Add(v3(0, 0, 0.5)), v3(0, 0, 1), 0.25, 0.03, hwcOkIron.Scale(1.3))
	if c.Age >= 1 {
		xwoOkFlag(m, v3(cx+0.55, cy-0.45, 0.05), 1.3, c.PC, v3(1, 0.3, 0), 0.35)
		xwoOkFlag(m, v3(cx-0.5, cy+0.55, 0.05), 1.1, hwcOkRed, v3(0.3, 1, 0), 0.3)
	}
	if c.Age >= 2 {
		xwoOkBigShoota(m, v3(cx+0.42, cy+0.42, 0.42), v3(1, -0.3, 0), 0.36, false)
	}
	xwoOkDrum(m, v3(cx-0.62, cy-0.15, 0.05), 0.08, 0.22, hwcOkRed)
	xwoOkCrate(m, v3(cx+0.1, cy-0.7, 0.05), 0.08, 0.3)
}

func xwoOkScrapPile(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	xwoOkPad(m, cx, cy, s*0.92, s*0.92)
	hc := v3(cx+0.15, cy+0.1, 0.05)
	R := 0.62 + 0.04*ag
	Hh := 0.55 + 0.08*ag
	m.SetMat(MatFlat)
	m.Dome(hc.X, hc.Y, hc.Z, R*0.72, Hh*0.7, 10, hexc(0x5a4434))
	n := 28 + 3*c.Age
	for i := 0; i < n; i++ {
		a := xwoRnd(i, 2) * 2 * math.Pi
		r := math.Sqrt(xwoRnd(i, 3)) * R
		z := Hh * math.Sqrt(math.Max(0, 1-(r*r)/(R*R)))
		p := hc.Add(v3(math.Cos(a)*r, math.Sin(a)*r, z))
		f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(xwoRnd(i, 4) * 3).Pitch((xwoRnd(i, 5) - 0.5) * 1.2).Roll((xwoRnd(i, 6) - 0.5) * 1.2)
		switch i % 6 {
		case 0:
			m.SetMat(MatMetal)
			m.Wheel(f, f.O, 0.1, 0.05, 10, hexc(0x222020), hwcOkIron)
		case 1:
			xwoOkDrum(m, p.Add(v3(0, 0, -0.05)), 0.06, 0.16, xwoOkCols[i%5])
		default:
			m.SetMat(MatScrap)
			m.BevelBox(f, 0.12+0.08*xwoRnd(i, 7), 0.014, 0.09+0.06*xwoRnd(i, 8), 0.006, xwoOkCols[i%5], xwoOkCols[i%5].Scale(1.1))
		}
	}
	m.SetMat(MatMetal)
	xwoGear(m, Frame{hc.Add(v3(0, 0, Hh+0.05)), v3(1, 0, 0), v3(1, 1, 0.6).Norm(), v3(-1, 1, 0).Norm()}, 0.16, 8, 0.03, hwcOkIron.Scale(1.15))
	cranes := 1
	if c.Age >= 2 {
		cranes = 2
	}
	for k := 0; k < cranes; k++ {
		b := v3(cx-0.6, cy-0.55, 0.05)
		dir := v3(1, 0.8, 0).Norm()
		if k == 1 {
			b = v3(cx+0.65, cy-0.6, 0.05)
			dir = v3(-0.4, 1, 0).Norm()
		}
		top := xwoOkScaffold(m, b, 1.5+0.1*ag, 0.14, v3(0, 0, 0))
		m.SetMat(MatPlank)
		m.BevelBox(WorldFrame().At(top.X, top.Y, top.Z), 0.14, 0.14, 0.02, 0.006, xwoPlank, xwoPlank)
		m.SetMat(MatMetal)
		tip := top.Add(dir.Mul(0.95)).Add(v3(0, 0, 0.2))
		m.Tube(top.Add(v3(0, 0, 0.05)), tip, 0.03, 6, hwcOkIron)
		m.Tube(top.Add(dir.Mul(-0.25)).Add(v3(0, 0, 0.05)), top.Add(v3(0, 0, 0.05)), 0.03, 6, hwcOkIron)
		xwoOkDrum(m, top.Add(dir.Mul(-0.3)).Add(v3(0, 0, 0.0)), 0.07, 0.14, hwcOkIron.Scale(0.8))
		m.Tube(top.Add(v3(0, 0, 0.05)), top.Add(v3(0, 0, 0.4)), 0.02, 5, xwoPlank)
		m.Tube(top.Add(v3(0, 0, 0.4)), tip, 0.008, 4, hwcOkIron.Scale(1.3))
		hwcChain(m, tip, tip.Add(v3(0, 0, -0.75)), 0, 0.045, hwcOkIron.Scale(1.25))
		mg := tip.Add(v3(0, 0, -0.85))
		m.LatheAxis(mg, v3(0, 0, 1), 0.08, [][2]float64{{0, 0.15}, {0.6, 0.15}, {1, 0.04}}, 12, hwcOkRed.Scale(0.85), true)
	}
	m.SetMat(MatScrap)
	for i := 0; i < 5; i++ {
		p := v3(cx-0.7+1.4*xwoRnd(i, 9), cy+0.55+0.3*xwoRnd(i, 10), 0.06)
		m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z).Yaw(xwoRnd(i, 11)*3), 0.1, 0.07, 0.008, 0.004, xwoOkCols[(i+1)%5], xwoOkCols[(i+1)%5])
	}
	xwoOkFlag(m, v3(cx+0.75, cy+0.7, 0.05), 0.9+0.1*ag, c.PC, v3(1, 1, 0), 0.28)
}

func xwoGear(m *Mesh, f Frame, r float64, n int, th float64, col RGB) {
	var prof [][2]float64
	for i := 0; i < n; i++ {
		a0 := float64(i) / float64(n) * 2 * math.Pi
		da := 2 * math.Pi / float64(n)
		for _, q := range [][2]float64{{0, 0.8}, {0.18, 1}, {0.45, 1}, {0.62, 0.8}} {
			a := a0 + q[0]*da
			prof = append(prof, [2]float64{math.Cos(a) * r * q[1], math.Sin(a) * r * q[1]})
		}
	}
	m.Extrude(f, prof, -th/2, th/2, th*0.25, col.Scale(0.85), col)
	m.LatheAxis(f.O.Sub(f.Y.Mul(th*0.7)), f.Y, th*1.4, [][2]float64{{0, r * 0.25}, {1, r * 0.25}}, 8, col.Scale(0.7), true)
}

func xwoOkListen(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	W := WorldFrame()
	xwoOkPad(m, cx, cy, s*0.9, s*0.9)
	m.SetMat(MatMetal)
	m.Torus(v3(cx, cy, 0.06), v3(0, 0, 1), 0.78, 0.025, 20, 4, hwcOkIron)
	H := 1.1 + 0.15*ag
	m.SetMat(MatScrap)
	m.LatheAxis(v3(cx, cy, 0.05), v3(0, 0, 1), H, [][2]float64{{0, 0.6}, {0.6, 0.48}, {1, 0.42}}, 8, hwcOkRust, true)
	for i := 0; i < 8; i++ {
		a := (float64(i) + 0.5) / 8 * 2 * math.Pi
		o := v3(math.Cos(a), math.Sin(a), 0)
		if o.X+o.Y < -0.5 {
			continue
		}
		f := Frame{v3(cx, cy, 0).Add(o.Mul(0.56)).Add(v3(0, 0, 0.35+0.25*float64(i%2))), v3(-o.Y, o.X, 0), o, v3(0, 0, 1)}.Roll(0.12)
		hwcScrap(m, f, 0.17, 0.18, 0.014, xwoOkCols[i%5], true)
	}
	m.SetMat(MatFlat)
	for _, a := range []float64{0.3, 1.2} {
		o := v3(math.Cos(a), math.Sin(a), 0)
		p := v3(cx, cy, 0).Add(o.Mul(0.5)).Add(v3(0, 0, 0.82))
		t := v3(-o.Y, o.X, 0)
		m.Glow(hexc(0xffa030), p.Add(t.Mul(-0.08)), p.Add(t.Mul(0.08)), p.Add(t.Mul(0.07)).Add(v3(0, 0, 0.05)), p.Add(t.Mul(-0.07)).Add(v3(0, 0, 0.05)))
	}
	tz := 0.05 + H
	m.SetMat(MatPlank)
	m.BevelBox(W.At(cx, cy, tz+0.02), 0.5, 0.5, 0.025, 0.01, xwoPlank, xwoPlank.Scale(1.1))
	m.SetMat(MatScrap)
	hwcScrap(m, Frame{v3(cx+0.5, cy, tz+0.12), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}.Pitch(0.08), 0.42, 0.1, 0.012, xwoOkCols[1], true)
	hwcScrap(m, Frame{v3(cx, cy+0.5, tz+0.12), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}.Pitch(-0.06), 0.42, 0.1, 0.012, xwoOkCols[3], true)
	m.SetMat(MatPaint)
	hwcChecks(m, v3(cx+0.515, cy-0.4, tz+0.1), v3(cx+0.515, cy+0.4, tz+0.1), v3(1, 0, 0), v3(0, 0, 1), 0.05, hwcOkYellow, hwcOkBlack)
	nrm := v3(1, 1, 0).Norm()
	xwoOkBigShoota(m, v3(cx+0.15, cy+0.15, tz+0.38), v3(-0.2, 1, 0), 0.5, false)
	if c.Age >= 2 {
		xwoOkBigShoota(m, v3(cx+0.25, cy-0.2, tz+0.36), v3(1, -0.3, 0), 0.45, false)
	}
	ap := v3(cx-0.3, cy-0.3, tz)
	m.SetMat(MatMetal)
	m.Tube(ap, ap.Add(v3(0.04, 0, 1.0+0.1*ag)), 0.02, 5, hwcOkIron)
	for _, z := range []float64{0.5, 0.8} {
		m.Tube(ap.Add(v3(-0.12, 0, z)), ap.Add(v3(0.16, 0, z+0.02)), 0.008, 4, hwcOkIron.Scale(1.2))
	}
	m.Tube(ap.Add(v3(0.04, 0, 1.0+0.1*ag)), v3(cx-0.65, cy+0.2, 0.06), 0.004, 3, hwcOkIron.Scale(1.4))
	m.GlowDot(hwcOkEye, ap.Add(v3(0.04, 0, 1.03+0.1*ag)), 0.04)
	m.SetMat(MatPaint)
	gp := v3(cx, cy, 0).Add(nrm.Mul(0.58)).Add(v3(0, 0, 0.55))
	hwcGlyph(m, gp, v3(-1, 1, 0), v3(0, 0.3, 1), 0.18, 0.025, xwoBone)
	m.SetMat(MatCloth)
	for i := 0; i < 10; i++ {
		a := float64(i) / 10 * 2 * math.Pi
		m.BevelBox(W.At(cx+math.Cos(a)*0.72, cy+math.Sin(a)*0.72, 0.1).Yaw(a+math.Pi/2), 0.13, 0.07, 0.055, 0.035, hexc(0x8a7a5a), hexc(0x9a8a68))
	}
	xwoOkFlag(m, v3(cx+0.3, cy-0.35, tz), 0.6+0.1*ag, c.PC, v3(1, 0.2, 0), 0.26)
}

func xwoOkGrubButcher(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	W := WorldFrame()
	xwoOkPad(m, cx, cy, s*0.92, s*0.92)
	rz := xwoOkShack(m, cx-0.3, cy-0.25, 0.05, 0.42, 0.45, 0.7+0.06*ag, 0.22, 0, 1, true)
	xwoOkChimney(m, v3(cx-0.5, cy-0.45, rz+0.1), 0.4+0.05*ag, 0.04)
	m.SetMat(MatMetal)
	x0 := cx + 0.12
	x1 := cx + 0.62
	for _, y := range []float64{cy - 0.6, cy + 0.35} {
		m.Tube(v3(x1, y, 0.05), v3(x1, y, 0.85), 0.025, 5, xwoPlank)
	}
	xwoEva(m, v3(x1+0.05, cy-0.66, 0.84), v3(x1+0.05, cy+0.42, 0.84), v3(x0, cy+0.42, 0.95), v3(x0, cy-0.66, 0.95), 5, hwcOkIron)
	m.Tube(v3(x1-0.04, cy-0.6, 0.78), v3(x1-0.04, cy+0.35, 0.78), 0.018, 5, hwcOkIron)
	m.SetMat(MatSkin)
	for i := 0; i < 3; i++ {
		y := cy - 0.45 + float64(i)*0.32
		h := v3(x1-0.04, y, 0.78)
		m.Tube(h, h.Add(v3(0, 0, -0.1)), 0.006, 3, hwcOkIron.Scale(1.3))
		m.Ellipsoid(h.Add(v3(0, 0, -0.42)), h.Add(v3(0, 0, -0.1)), 0.1-0.01*float64(i), 8, xwoGrubR.Scale(0.85+0.1*float64(i%2)))
		m.Tube(h.Add(v3(0, 0, -0.42)), h.Add(v3(0.03, 0.04, -0.52)), 0.02, 4, xwoGrubR.Scale(0.6))
	}
	bp := v3(cx+0.45, cy+0.6, 0.05)
	m.SetMat(MatBark)
	m.LatheAxis(bp, v3(0, 0, 1), 0.22, [][2]float64{{0, 0.15}, {1, 0.14}}, 10, xwoPlank.Scale(0.9), true)
	m.SetMat(MatMetal)
	cf := Frame{bp.Add(v3(0, 0, 0.3)), v3(0.3, 0, 1).Norm(), v3(0, 1, 0), v3(-1, 0, 0.3).Norm()}
	m.Extrude(cf, [][2]float64{{0, -0.05}, {0.14, -0.06}, {0.16, 0.06}, {0, 0.05}}, -0.006, 0.006, 0.002, hexc(0x8a847a), hexc(0xb0aaa0))
	m.Tube(cf.P(-0.12, 0, 0), cf.P(0, 0, 0), 0.012, 5, xwoPlank.Scale(0.6))
	m.SetMat(MatPaint)
	for i := 0; i < 5; i++ {
		p := v3(cx-0.65+0.08*float64(i%3), cy+0.55+0.07*float64(i/3), 0.07+0.04*float64(i/3))
		m.Tube(p, p.Add(v3(0.12*math.Cos(float64(i)*1.7), 0.12*math.Sin(float64(i)*1.7), 0)), 0.014, 4, xwoBone)
	}
	xwoOkDrum(m, v3(cx+0.75, cy-0.75, 0.05), 0.09, 0.22, hwcOkRed.Scale(0.7))
	xwoOkDrum(m, v3(cx+0.6, cy-0.82, 0.05), 0.08, 0.2, hwcOkIron)
	if c.Age >= 2 {
		hwcSkull(m, v3(cx-0.3, cy+0.22, rz+0.12), v3(0, 1, 0), 0.09, xwoBone)
	}
	xwoOkFlag(m, v3(cx-0.75, cy+0.2, 0.05), 1.3+0.1*ag, c.PC, v3(1, 1, 0), 0.28)
	_ = W
}

func xwoOkGrubFarm(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	W := WorldFrame()
	m.SetMat(MatGround)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.96, s*0.96, 0.1), 0, 0.04, 0.01, xwoMud.Scale(0.85), hexc(0x5a4428))
	h := s * 0.46
	m.SetMat(MatMetal)
	k := 0
	for _, e := range [][4]float64{{-1, -1, 1, -1}, {1, -1, 1, 1}, {1, 1, -1, 1}, {-1, 1, -1, -1}} {
		a := v3(cx+e[0]*h, cy+e[1]*h, 0.04)
		b := v3(cx+e[2]*h, cy+e[3]*h, 0.04)
		n := 5
		for i := 0; i <= n; i++ {
			p := lerp3(a, b, float64(i)/float64(n))
			m.Tube(p, p.Add(v3(0, 0, 0.36)), 0.022, 5, xwoPlank)
		}
		d := b.Sub(a).Norm()
		out := v3(d.Y, -d.X, 0)
		for i := 0; i < n; i++ {
			t0, t1 := float64(i)/float64(n), float64(i+1)/float64(n)
			if e[1] == 1 && e[3] == 1 && i == 2 {
				continue
			}
			mid := lerp3(a, b, (t0+t1)/2).Add(out.Mul(0.02)).Add(v3(0, 0, 0.2+0.03*xwoRnd(k, 1)))
			m.SetMat(MatScrap)
			hwcScrap(m, Frame{mid, d, out, v3(0, 0, 1)}.Pitch((xwoRnd(k, 2)-0.5)*0.2), h/float64(n)*0.95, 0.1, 0.008, xwoOkCols[k%5], k%2 == 0)
			m.SetMat(MatMetal)
			k++
		}
	}
	xwoOkShack(m, cx-h+0.32, cy-h+0.3, 0.04, 0.26, 0.24, 0.5+0.05*ag, 0.15, 1, 2, false)
	for i := 0; i < 7+c.Age; i++ {
		p := v3(cx-0.6+1.4*xwoRnd(i, 3), cy-0.2+0.9*xwoRnd(i, 4), 0.04)
		hh := 0.08 + 0.1*xwoRnd(i, 5)
		m.SetMat(MatSkin)
		m.LatheAxis(p, v3(0, 0, 1), hh, [][2]float64{{0, 0.025}, {1, 0.02}}, 6, hexc(0xe0d6b8), false)
		m.Dome(p.X, p.Y, p.Z+hh, 0.05+0.04*xwoRnd(i, 6), 0.05, 8, []RGB{xwoFungus, hexc(0x7a5a8a), hexc(0x8a7a50)}[i%3])
	}
	tp := v3(cx+0.35, cy-0.55, 0.12)
	m.SetMat(MatMetal)
	m.LatheAxis(tp.Add(v3(-0.3, 0, 0)), v3(1, 0, 0), 0.6, [][2]float64{{0, 0.08}, {1, 0.08}}, 10, hwcOkIron, true)
	m.SetMat(MatFlat)
	m.Face(hexc(0x4a3018), tp.Add(v3(-0.29, -0.075, 0.04)), tp.Add(v3(0.29, -0.075, 0.04)), tp.Add(v3(0.29, 0.075, 0.04)), tp.Add(v3(-0.29, 0.075, 0.04)))
	sq := [][3]float64{{0.35, 0.25, 0.3}, {-0.1, 0.45, 2.2}, {0.55, -0.2, 3.6}, {-0.35, 0.05, 5.0}}
	for i, q := range sq {
		if i >= 2+c.Age {
			break
		}
		r := 0.2 + 0.05*xwoRnd(i, 7)
		xwoGrub(m, v3(cx+q[0], cy+q[1], 0.04), v3(math.Cos(q[2]), math.Sin(q[2]), 0), r, xwoGrubR.Mix(hexc(0xd06a20), xwoRnd(i, 8)*0.5), 0.3+0.5*xwoRnd(i, 9))
	}
	xwoOkFlag(m, v3(cx+0.25, cy+h, 0.04), 0.85, c.PC, v3(1, 0.4, 0), 0.24)
}

func xwoOkDock(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	W := WorldFrame()
	m.SetMat(MatGround)
	m.ExtrudeZ(W.At(s/2, s*0.24, 0), secOctC(s*0.96, s*0.46, 0.08), -0.1, 0.12, 0.02, xwoMud, xwoMud.Scale(1.15))
	px := s * 0.55
	m.SetMat(MatMetal)
	for _, y := range []float64{s * 0.5, s * 0.72, s * 0.94} {
		for _, dx := range []float64{-0.45, 0.45} {
			m.Tube(v3(px+dx, y, -0.15), v3(px+dx, y, 0.2), 0.04, 6, xwoPlank.Scale(0.8))
		}
	}
	m.SetMat(MatPlank)
	for i := 0; i < 9; i++ {
		y := s*0.46 + float64(i)*s*0.058
		m.BevelBox(W.At(px+0.02*xwoRnd(i, 1), y, 0.2).Yaw((xwoRnd(i, 2)-0.5)*0.08), 0.5, s*0.026, 0.02, 0.006, xwoPlank.Scale(0.9+0.2*xwoRnd(i, 3)), xwoPlank.Scale(1+0.15*xwoRnd(i, 3)))
	}
	rz := xwoOkShack(m, s*0.3, s*0.22, 0.12, 0.5, 0.42, 0.65+0.06*ag, 0.2, 1, 3, true)
	xwoOkChimney(m, v3(s*0.15, s*0.12, rz+0.1), 0.35, 0.04)
	if c.Age >= 2 {
		xwoOkShack(m, s*0.78, s*0.2, 0.12, 0.3, 0.3, 0.5, 0.15, 0, 1, false)
	}
	cb := v3(px+0.38, s*0.88, 0.2)
	m.SetMat(MatMetal)
	m.Tube(cb, cb.Add(v3(0, 0, 1.0+0.1*ag)), 0.035, 6, xwoPlank)
	tip := cb.Add(v3(-0.75, 0.2, 1.1+0.1*ag))
	m.Tube(cb.Add(v3(0, 0, 0.85)), tip, 0.025, 6, hwcOkIron)
	m.Tube(cb.Add(v3(0, 0, 1.0+0.1*ag)), tip, 0.008, 4, hwcOkIron.Scale(1.3))
	hwcChain(m, tip, tip.Add(v3(0, 0, -0.6)), 0, 0.04, hwcOkIron.Scale(1.25))
	hwcSpike(m, tip.Add(v3(0, 0, -0.62)), v3(0.3, 0, 1), 0.08, 0.02, hwcOkIron.Scale(1.3))
	for i, q := range [][2]float64{{px - 0.7, s * 0.8}, {px + 0.7, s * 0.6}} {
		xwoOkDrum(m, v3(q[0], q[1], -0.05), 0.08, 0.18, []RGB{hwcOkRed, hwcOkYellow}[i])
	}
	m.SetMat(MatMetal)
	for _, y := range []float64{s * 0.55, s * 0.9} {
		m.Tube(v3(px-0.42, y, 0.22), v3(px-0.42, y, 0.32), 0.03, 6, hwcOkIron)
	}
	if c.Age >= 1 {
		xwoOkBigShoota(m, v3(px+0.2, s*0.52, 0.42), v3(1, -0.3, 0), 0.32, false)
		m.SetMat(MatMetal)
		m.Tube(v3(px+0.2, s*0.52, 0.22), v3(px+0.2, s*0.52, 0.3), 0.05, 6, hwcOkIron)
	}
	xwoOkCrate(m, v3(px-0.25, s*0.6, 0.22), 0.07, 0.4)
	xwoOkCrate(m, v3(px-0.2, s*0.68, 0.22), 0.06, 0.1)
	xwoOkFlag(m, v3(px-0.4, s*0.95, 0.2), 0.9+0.1*ag, c.PC, v3(1, 0.3, 0), 0.28)
}

func xwoOkMekShop(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	W := WorldFrame()
	xwoOkPad(m, cx, cy, s*0.95, s*0.95)
	gx, gy := cx-0.2, cy-0.15
	hx, hy, h := 0.8, 0.95, 1.05+0.08*ag
	m.SetMat(MatScrap)
	m.BevelBox(W.At(gx, gy, 0.05+h/2), hx, hy, h/2, 0.025, hwcOkRust, hwcOkRust)
	fx := gx + hx + 0.005
	m.SetMat(MatFlat)
	m.Face(hexc(0x1a1208), v3(fx, gy-0.6, 0.06), v3(fx, gy+0.6, 0.06), v3(fx, gy+0.6, 0.8), v3(fx, gy-0.6, 0.8))
	m.SetMat(MatMetal)
	for i := 0; i < 5; i++ {
		z := 0.62 + float64(i)*0.04
		m.BevelBox(W.At(fx+0.01, gy, z), 0.012, 0.6, 0.02, 0.006, hwcOkIron.Scale(1.1-0.04*float64(i%2)), hwcOkIron)
	}
	m.SetMat(MatPaint)
	hwcChecks(m, v3(fx+0.02, gy-0.62, 0.06), v3(fx+0.02, gy-0.62, 0.8), v3(1, 0, 0), v3(0, -1, 0), 0.05, hwcOkYellow, hwcOkBlack)
	hwcChecks(m, v3(fx+0.02, gy+0.72, 0.06), v3(fx+0.02, gy+0.72, 0.8), v3(1, 0, 0), v3(0, -1, 0), 0.05, hwcOkYellow, hwcOkBlack)
	for k := 0; k < 3; k++ {
		hwcScrap(m, Frame{v3(gx-0.5+float64(k)*0.5, gy+hy+0.005, 0.35+0.25*float64(k%2)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}.Pitch(0.05*float64(k-1)), 0.22, 0.2, 0.01, xwoOkCols[(k+1)%5], true)
	}
	rz := 0.05 + h
	for i := 0; i < 2; i++ {
		x0 := gx - hx - 0.06 + float64(i)*(hx+0.06)
		x1 := x0 + hx + 0.06
		xwoEva(m, v3(x1, gy-hy-0.06, rz), v3(x1, gy+hy+0.06, rz), v3(x0, gy+hy+0.06, rz+0.38), v3(x0, gy-hy-0.06, rz+0.38), 8, hwcOkIron.Scale(1.05))
		m.SetMat(MatScrap)
		m.Face(hwcOkRust.Scale(0.85), v3(x0, gy-hy, rz), v3(x0, gy+hy, rz), v3(x0, gy+hy, rz+0.36), v3(x0, gy-hy, rz+0.36))
		for _, yy := range []float64{gy - hy, gy + hy} {
			m.Face(hwcOkRust.Scale(0.9), v3(x1, yy, rz), v3(x0, yy, rz), v3(x0, yy, rz+0.36))
		}
	}
	gp := v3(fx+0.03, gy, rz+0.32)
	m.SetMat(MatMetal)
	xwoGear(m, Frame{gp, v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.32, 10, 0.05, hwcOkYellow.Scale(0.9))
	m.SetMat(MatPaint)
	hwcGlyph(m, gp.Add(v3(0.035, 0, 0)), v3(0, 1, 0), v3(0, 0, 1), 0.13, 0.015, hwcOkBlack)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		a := gp.Add(v3(0.05, d*0.45, -0.3))
		b := gp.Add(v3(0.05, -d*0.45, 0.3))
		m.Tube(a, b, 0.022, 5, hwcOkIron.Scale(1.3))
		m.Torus(b, v3(1, 0, 0), 0.05, 0.016, 8, 4, hwcOkIron.Scale(1.3))
	}
	cb := v3(gx-0.4, gy-0.5, rz+0.38)
	m.Tube(cb.Add(v3(0, 0, -0.38)), cb.Add(v3(0, 0, 0.6+0.1*ag)), 0.035, 6, hwcOkIron)
	tip := cb.Add(v3(1.45, 0.5, 0.55+0.1*ag))
	m.Tube(cb.Add(v3(0, 0, 0.45)), tip, 0.028, 6, hwcOkIron.Scale(1.1))
	m.Tube(cb.Add(v3(0, 0, 0.6+0.1*ag)), tip, 0.007, 4, hwcOkIron.Scale(1.3))
	hwcChain(m, tip, tip.Add(v3(0, 0, -0.9)), 0, 0.045, hwcOkIron.Scale(1.25))
	hwcSpike(m, tip.Add(v3(0, 0, -0.95)), v3(0.4, 0, 1), 0.1, 0.025, hwcOkIron.Scale(1.3))
	xwoOkChimney(m, v3(gx-0.55, gy+0.5, rz+0.2), 0.5+0.05*ag, 0.05)
	xwoOkChimney(m, v3(gx-0.2, gy+0.65, rz+0.15), 0.35, 0.04)
	wb := v3(cx+0.95, cy+0.8, 0.05)
	m.SetMat(MatPlank)
	m.BevelBox(W.At(wb.X, wb.Y, wb.Z+0.22), 0.25, 0.12, 0.02, 0.006, xwoPlank, xwoPlank.Scale(1.1))
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Tube(wb.Add(v3(q[0]*0.22, q[1]*0.1, 0)), wb.Add(v3(q[0]*0.22, q[1]*0.1, 0.21)), 0.012, 4, hwcOkIron)
	}
	m.BevelBox(W.At(wb.X, wb.Y, wb.Z+0.31), 0.1, 0.07, 0.07, 0.02, xwoGunM, hwcOkIron)
	m.Wheel(Frame{v3(cx+0.95, cy+0.3, 0.2), v3(1, 0, 0), v3(0.3, 0.2, 1).Norm(), v3(0, 1, 0)}, v3(cx+0.95, cy+0.3, 0.12), 0.16, 0.08, 12, hexc(0x222020), hwcOkIron)
	m.Wheel(Frame{v3(cx+0.9, cy-0.95, 0.2), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, v3(cx+0.95, cy-0.95, 0.2), 0.16, 0.09, 12, hexc(0x222020), hwcOkIron)
	xwoOkDrum(m, v3(cx+1.15, cy-0.6, 0.05), 0.08, 0.22, hwcOkRed)
	if c.Age >= 2 {
		xwoOkShack(m, cx+0.75, cy+1.05, 0.05, 0.38, 0.22, 0.55, 0.15, 0, 2, false)
	}
	xwoOkFlag(m, v3(gx+hx-0.1, gy+hy-0.1, rz+0.3), 0.7+0.1*ag, c.PC, v3(1, 1, 0), 0.3)
}

func xwoOkPileOGuns(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	xwoOkPad(m, cx, cy, s*0.9, s*0.9)
	R := 1.0
	H := 1.2 + 0.12*ag
	m.SetMat(MatFlat)
	m.LatheAxis(v3(cx, cy, 0.05), v3(0, 0, 1), H, [][2]float64{{0, R * 0.7}, {0.4, R * 0.5}, {0.8, R * 0.22}, {1, 0.1}}, 10, hexc(0x6a4a30), false)
	n := 30 + 4*c.Age
	for i := 0; i < n; i++ {
		a := xwoRnd(i, 1) * 2 * math.Pi
		t := xwoRnd(i, 2)
		r := R * (1 - t) * 0.95
		z := 0.05 + H*t*0.98
		o := v3(math.Cos(a), math.Sin(a), 0)
		p := v3(cx, cy, z).Add(o.Mul(r))
		dir := o.Mul(0.8).Add(v3(0, 0, 0.6)).Add(v3(-o.Y, o.X, 0).Mul((xwoRnd(i, 3) - 0.5) * 1.6)).Norm()
		f := FrameAlong(p, p.Add(dir), v3(0, 0, 1)).Roll((xwoRnd(i, 4) - 0.5) * 2)
		xwoOkGunProp(m, f, 0.6+0.25*xwoRnd(i, 5), i%5%3)
	}
	top := v3(cx, cy, 0.05+H)
	m.SetMat(MatMetal)
	m.Tube(top.Add(v3(0, 0, -0.3)), top.Add(v3(0, 0, 1.4+0.1*ag)), 0.04, 6, xwoPlank)
	m.SetMat(MatPaint)
	gp := top.Add(v3(0, 0, 1.0+0.1*ag))
	hwcGlyph(m, gp, v3(-1, 1, 0), v3(0, 0, 1), 0.24, 0.035, xwoBone)
	xwoOkBigShoota(m, top.Add(v3(0.05, 0.05, 0.55)), v3(1, -0.3, 0.3), 0.4, false)
	xwoOkFlag(m, top.Add(v3(0, 0, 1.1+0.1*ag)), 0.5, c.PC, v3(1, -0.3, 0), 0.3)
	for i, q := range [][2]float64{{1.15, 0.6}, {1.2, 0.35}, {0.6, 1.2}, {-0.9, 1.1}, {1.1, -0.9}} {
		if i%2 == 0 {
			xwoOkCrate(m, v3(cx+q[0], cy+q[1], 0.05), 0.08, float64(i)*0.6)
		} else {
			xwoOkDrum(m, v3(cx+q[0], cy+q[1], 0.05), 0.08, 0.22, xwoOkCols[i%5])
		}
	}
}

func xwoOkBld2(m *Mesh, k BKind, c *SFBCtx) bool {
	switch k {
	case BMarket:
		xwoOkMarket(m, c)
	case BMonastery:
		xwoOkWeirdTower(m, c)
	case BUniversity:
		xwoOkOrkyFort(m, c)
	case BSiege:
		xwoOkBuildaPit(m, c)
	case BCastle:
		xwoOkBossFort(m, c)
	case BTower:
		xwoOkWatch(m, c)
	case BDefInf:
		xwoOkShootaNest(m, c)
	case BDefVeh:
		xwoOkBoomPlat(m, c)
	case BDefAir:
		xwoOkFlakTower(m, c)
	default:
		return xwoOkBld3(m, k, c)
	}
	return true
}

func xwoOkStall(m *Mesh, p, dir V3, w float64, cl RGB, kind int) {
	f := FrameAlong(p, p.Add(dir), v3(0, 0, 1))
	m.SetMat(MatPlank)
	m.BevelBox(f.At(0, 0, 0.18), 0.12, w, 0.13, 0.01, xwoPlank, xwoPlank.Scale(1.12))
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{0.18, -1}, {0.18, 1}, {-0.3, -1}, {-0.3, 1}} {
		h := 0.55
		if q[0] < 0 {
			h = 0.7
		}
		m.Tube(f.P(q[0], q[1]*w, 0), f.P(q[0], q[1]*w, h), 0.016, 4, xwoPlank)
	}
	m.SetMat(MatCloth)
	m.Face(cl, f.P(0.26, -w-0.05, 0.53), f.P(0.26, w+0.05, 0.53), f.P(-0.36, w+0.05, 0.72), f.P(-0.36, -w-0.05, 0.72))
	for i := 0; i < 4; i++ {
		y := -w + (float64(i)+0.5)*w/2
		m.Face(cl.Scale(0.8), f.P(0.26, y-0.08, 0.53), f.P(0.26, y+0.08, 0.53), f.P(0.27, y, 0.46))
	}
	switch kind {
	case 0:
		for i := 0; i < 3; i++ {
			xwoOkGunProp(m, f.At(0.02, -w*0.6+float64(i)*w*0.6, 0.33).Yaw(1.57+0.3*float64(i-1)), 0.24, i%3)
		}
	case 1:
		m.SetMat(MatSkin)
		for i := 0; i < 3; i++ {
			q := f.P(0.02, -w*0.6+float64(i)*w*0.6, 0.36)
			m.Ellipsoid(q.Add(f.X.Mul(-0.06)), q.Add(f.X.Mul(0.06)), 0.05, 8, xwoGrubR.Scale(0.85))
		}
	default:
		m.SetMat(MatPaint)
		for i := 0; i < 9; i++ {
			q := f.P(-0.04+0.08*xwoRnd(i, 1), -w*0.7+1.4*w*xwoRnd(i, 2), 0.31)
			hwcSpike(m, q, v3(xwoRnd(i, 3)-0.5, xwoRnd(i, 4)-0.5, 1), 0.06, 0.015, hwcOkTooth)
		}
	}
}

func xwoOkMarket(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	xwoOkPad(m, cx, cy, s*0.94, s*0.94)
	cols := []RGB{hwcOkRed, hwcOkYellow, c.PC, hexc(0x6a5a3a)}
	pos := [][3]float64{{-1.1, -0.2, 0}, {0.1, -1.15, 1.57}, {-0.6, 1.0, -0.9}, {1.05, 0.9, -2.3}}
	for i, q := range pos {
		if i == 3 && c.Age < 2 {
			break
		}
		d := v3(math.Cos(q[2]), math.Sin(q[2]), 0)
		xwoOkStall(m, v3(cx+q[0], cy+q[1], 0.05), d, 0.38, cols[i], i%3)
	}
	m.SetMat(MatMetal)
	pb := v3(cx+0.2, cy+0.15, 0.05)
	H := 1.3 + 0.1*ag
	m.Tube(pb, pb.Add(v3(0, 0, H)), 0.04, 6, xwoPlank)
	m.Tube(pb.Add(v3(-0.25, 0.25, H-0.05)), pb.Add(v3(0.25, -0.25, H-0.05)), 0.02, 5, xwoPlank)
	tf := Frame{pb.Add(v3(0, 0, H+0.05)), v3(-1, 1, 0).Norm(), v3(1, 1, 0).Norm(), v3(0, 0, 1)}
	m.SetMat(MatPaint)
	sz := 0.32 + 0.04*ag
	m.Extrude(Frame{tf.O, tf.X, tf.Y, tf.Z}, [][2]float64{{-0.5 * sz, 0}, {-0.42 * sz, 0.5 * sz}, {0, 0.6 * sz}, {0.42 * sz, 0.5 * sz}, {0.5 * sz, 0}, {0.2 * sz, -0.9 * sz}, {0.05 * sz, -0.3 * sz}, {-0.1 * sz, -0.9 * sz}}, -0.025, 0.025, 0.01, hwcOkTooth.Scale(0.85), hwcOkTooth)
	for i := 0; i < 14+3*c.Age; i++ {
		a := xwoRnd(i, 5) * 2 * math.Pi
		r := 0.25 * math.Sqrt(xwoRnd(i, 6))
		q := v3(pb.X+math.Cos(a)*r+0.2, pb.Y+math.Sin(a)*r-0.25, 0.05+0.06*(1-r/0.25))
		hwcSpike(m, q, v3(xwoRnd(i, 7)-0.5, xwoRnd(i, 8)-0.5, 0.8), 0.07, 0.018, hwcOkTooth)
	}
	for i, q := range [][2]float64{{1.4, -0.5}, {1.5, -0.2}, {-1.4, -1.3}, {-1.5, 0.9}} {
		if i%2 == 0 {
			xwoOkDrum(m, v3(cx+q[0], cy+q[1], 0.05), 0.08, 0.22, xwoOkCols[i])
		} else {
			xwoOkCrate(m, v3(cx+q[0], cy+q[1], 0.05), 0.08, float64(i))
		}
	}
	xwoOkFlag(m, v3(cx+1.6, cy+1.5, 0.05), 1.1, c.PC, v3(1, 0.2, 0), 0.3)
	xwoOkFlag(m, v3(cx-1.6, cy-1.6, 0.05), 0.9, hwcOkYellow, v3(1, 0.3, 0), 0.26)
}

func xwoOkWeirdTower(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	xwoOkPad(m, cx, cy, s*0.9, s*0.9)
	xwoOkShack(m, cx-0.35, cy-0.35, 0.05, 0.4, 0.38, 0.55, 0.15, 1, 4, true)
	H := 1.5 + 0.12*ag
	top := xwoOkScaffold(m, v3(cx+0.15, cy+0.15, 0.05), H, 0.32, v3(0.02, -0.02, 0))
	xwoOkDeck(m, top, 0.3, 1, false)
	m.SetMat(MatMetal)
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		p := top.Add(v3(math.Cos(a)*0.24, math.Sin(a)*0.24, 0.03))
		m.Tube(p, p.Add(v3(-math.Cos(a)*0.06, -math.Sin(a)*0.06, 0.5)), 0.012, 4, hwcOkIron.Scale(1.2))
	}
	m.Torus(top.Add(v3(0, 0, 0.53)), v3(0, 0, 1), 0.18, 0.02, 10, 4, hwcOkIron.Scale(1.2))
	g := hexc(0x60ff40)
	orb := top.Add(v3(0, 0, 0.28))
	m.GlowDot(g, orb, 0.17)
	m.SetMat(MatFlat)
	m.Sphere(orb.X, orb.Y, orb.Z, 0.12, 8, g.Scale(0.9))
	cu := hexc(0xb06a30)
	m.SetMat(MatMetal)
	m.Tube(top.Add(v3(0, 0, 0.53)), top.Add(v3(0, 0, 1.15+0.1*ag)), 0.025, 6, cu)
	for k := 0; k < 4; k++ {
		m.Torus(top.Add(v3(0, 0, 0.65+0.1*float64(k))), v3(0, 0, 1), 0.07, 0.018, 10, 4, cu.Scale(1.1))
	}
	hwcSpike(m, top.Add(v3(0, 0, 1.15+0.1*ag)), v3(0, 0, 1), 0.25, 0.025, cu.Scale(1.2))
	m.SetMat(MatFlat)
	for k := 0; k < 2+c.Age; k++ {
		a := orb
		b := v3(cx+0.15+0.5*math.Cos(float64(k)*2.3), cy+0.15+0.5*math.Sin(float64(k)*2.3), 0.4+0.5*float64(k%3))
		hwnArc(m, a, b, 0.03, k*7+c.Age, g)
	}
	hwcChain(m, v3(cx+0.75, cy+0.7, 0.3), lerp3(v3(cx+0.15, cy+0.15, 0.05), top, 0.3).Add(v3(0.3, 0.3, 0)), 0.15, 0.05, hwcOkIron.Scale(1.2))
	m.SetMat(MatMetal)
	m.Tube(v3(cx+0.75, cy+0.7, 0.05), v3(cx+0.75, cy+0.7, 0.35), 0.03, 5, xwoPlank)
	xwoOkFlag(m, v3(cx-0.7, cy+0.5, 0.05), 1.2+0.1*ag, c.PC, v3(1, 1, 0), 0.28)
}

func xwoOkOrkyFort(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	W := WorldFrame()
	xwoOkPad(m, cx, cy, s*0.94, s*0.94)
	z := 0.05
	hx, hy := 0.85, 0.8
	nl := 3 + c.Age/2
	ox, oy := cx-0.05, cy-0.05
	for l := 0; l < nl; l++ {
		h := 0.9 - 0.08*float64(l)
		m.SetMat(MatScrap)
		m.BevelBox(W.At(ox, oy, z+h/2).Yaw(0.06*float64(l%2*2-1)), hx, hy, h/2, 0.025, xwoOkCols[(l+1)%5].Mix(hwcOkRust, 0.5), hwcOkRust)
		for k := 0; k < 2; k++ {
			t := -0.45 + 0.9*float64(k)
			hwcScrap(m, Frame{v3(ox+hx+0.01, oy+t*hy, z+h*0.5), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}.Pitch(0.06*float64(k*2-1)), hy*0.3, h*0.3, 0.012, xwoOkCols[(k+l)%5], true)
			hwcScrap(m, Frame{v3(ox+t*hx, oy+hy+0.01, z+h*0.45), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}.Pitch(-0.05*float64(k*2-1)), hx*0.3, h*0.3, 0.012, xwoOkCols[(k+l+2)%5], true)
		}
		m.SetMat(MatPaint)
		hwcChecks(m, v3(ox+hx+0.02, oy-hy*0.9, z+h-0.1), v3(ox+hx+0.02, oy+hy*0.9, z+h-0.1), v3(1, 0, 0), v3(0, 0, 1), 0.05, hwcOkYellow, hwcOkBlack)
		m.SetMat(MatFlat)
		for _, y := range []float64{-0.3, 0.3} {
			p := v3(ox+hx+0.025, oy+y, z+h*0.62)
			m.Glow(hexc(0xffa030), p.Add(v3(0, -0.06, 0)), p.Add(v3(0, 0.06, 0)), p.Add(v3(0, 0.05, 0.05)), p.Add(v3(0, -0.05, 0.05)))
		}
		m.SetMat(MatMetal)
		hwcSpikeRow(m, v3(ox+hx, oy-hy, z+h), v3(ox+hx, oy+hy, z+h), v3(0.7, 0, 0.7), 5, 0.12, 0.018, hwcOkIron.Scale(1.3))
		z += h
		hx *= 0.78
		hy *= 0.78
		ox -= 0.06
		oy += 0.04
	}
	xwoOkDeck(m, v3(ox, oy, z+0.02), hx+0.08, 2, true)
	xwoOkBigShoota(m, v3(ox+hx*0.6, oy+hy*0.3, z+0.3), v3(1, 0.4, 0), 0.4, false)
	xwoOkBigShoota(m, v3(ox+hx*0.2, oy+hy*0.7, z+0.3), v3(0.4, 1, 0), 0.4, false)
	m.SetMat(MatPaint)
	hwcGlyph(m, v3(cx+0.84, cy-0.05, 1.0), v3(0, 1, 0), v3(0, 0, 1), 0.38, 0.04, xwoBone)
	sb := v3(cx+0.95, cy+0.95, 0.05)
	top := xwoOkScaffold(m, sb, z*0.7, 0.18, v3(-0.03, -0.03, 0))
	xwoOkDeck(m, top, 0.18, 3, false)
	m.SetMat(MatMetal)
	for i := 0; i < 8; i++ {
		t := float64(i) / 8
		p := lerp3(sb.Add(v3(0.2, -0.12, 0)), top.Add(v3(0.15, -0.1, 0)), t)
		m.Tube(p, p.Add(v3(0, 0.2, 0)), 0.01, 4, xwoPlank.Scale(0.9))
	}
	xwoOkChimney(m, v3(cx-0.6, cy-0.5, 0.95), 0.6+0.1*ag, 0.05)
	xwoOkFlag(m, v3(ox-hx*0.5, oy-hy*0.5, z+0.02), 1.0, c.PC, v3(1, 1, 0), 0.34)
	xwoOkFlag(m, v3(cx+0.4, cy-0.85, 0.95), 0.8, hwcOkRed, v3(1, 0, 0), 0.26)
	xwoOkStakes(m, cx, cy, s*0.46, 14, math.Pi/4)
}

func xwoOkBuildaPit(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	W := WorldFrame()
	xwoOkPad(m, cx, cy, s*0.96, s*0.96)
	pw, ph := 1.3, 1.0
	m.SetMat(MatGround)
	m.Face(hexc(0x3a2c1c), v3(cx-pw, cy-ph, 0.052), v3(cx+pw, cy-ph, 0.052), v3(cx+pw, cy+ph, 0.052), v3(cx-pw, cy+ph, 0.052))
	m.SetMat(MatPlank)
	for _, e := range [][4]float64{{-1, -1, 1, -1}, {-1, -1, -1, 1}} {
		a := v3(cx+e[0]*pw, cy+e[1]*ph, 0.05)
		b := v3(cx+e[2]*pw, cy+e[3]*ph, 0.05)
		m.Face(xwoPlank.Scale(0.7), a, b, b.Add(v3(0, 0, 0.18)), a.Add(v3(0, 0, 0.18)))
	}
	for k := 0; k < 1+c.Age/2; k++ {
		wp := v3(cx-0.25+0.0*float64(k), cy-0.35+0.75*float64(k), 0.06)
		f := W.At(wp.X, wp.Y, wp.Z).Yaw(0.1)
		m.SetMat(MatMetal)
		m.BevelBox(f.At(0, 0, 0.28), 0.7, 0.28, 0.06, 0.02, hwcOkIron, hwcOkIron.Scale(1.1))
		for _, x := range []float64{-0.55, 0, 0.5} {
			for _, d := range []float64{-1, 1} {
				m.Wheel(f, f.P(x, d*0.34, 0.18), 0.17, 0.09, 10, hexc(0x222020), hwcOkIron)
			}
		}
		for i := 0; i < 4; i++ {
			x := -0.55 + float64(i)*0.36
			m.Tube(f.P(x, -0.25, 0.34), f.P(x, -0.25, 0.7), 0.02, 4, hwcOkIron.Scale(1.2))
			m.Tube(f.P(x, 0.25, 0.34), f.P(x, 0.25, 0.7), 0.02, 4, hwcOkIron.Scale(1.2))
			m.Tube(f.P(x, -0.25, 0.7), f.P(x, 0.25, 0.7), 0.02, 4, hwcOkIron.Scale(1.2))
		}
		m.SetMat(MatScrap)
		hwcScrap(m, f.At(0.45, 0.27, 0.5), 0.25, 0.15, 0.012, xwoOkCols[3], true)
		hwcScrap(m, f.At(0.72, 0, 0.42).Yaw(1.57).Roll(-0.5), 0.22, 0.12, 0.012, xwoOkCols[0], true)
		m.GlowDot(hexc(0xfff0a0), f.P(0.1, 0.3, 0.6), 0.05)
		m.GlowDot(hexc(0xffc040), f.P(0.13, 0.33, 0.58), 0.03)
	}
	H := 2.2 + 0.15*ag
	t1 := xwoOkScaffold(m, v3(cx-0.1, cy-ph-0.25, 0.05), H, 0.16, v3(0, 0, 0))
	t2 := xwoOkScaffold(m, v3(cx-0.1, cy+ph+0.25, 0.05), H, 0.16, v3(0, 0, 0))
	m.SetMat(MatMetal)
	m.BevelBox(FrameAlong(t1, t2, v3(0, 0, 1)).At(t1.Sub(t2).Len()/2, 0, 0.05), t1.Sub(t2).Len()/2+0.15, 0.06, 0.07, 0.02, hwcOkIron, hwcOkIron.Scale(1.1))
	trol := lerp3(t1, t2, 0.35).Add(v3(0, 0, -0.02))
	m.BevelBox(W.At(trol.X, trol.Y, trol.Z), 0.1, 0.1, 0.06, 0.02, hwcOkYellow.Scale(0.8), hwcOkYellow)
	hwcChain(m, trol.Add(v3(0, 0, -0.06)), trol.Add(v3(0, 0, -1.3)), 0, 0.05, hwcOkIron.Scale(1.25))
	hwcSpike(m, trol.Add(v3(0, 0, -1.35)), v3(0.4, 0, 1), 0.1, 0.025, hwcOkIron.Scale(1.3))
	m.SetMat(MatPaint)
	hwcChecks(m, t1.Add(v3(0.065, 0.1, 0.0)), t2.Add(v3(0.065, -0.1, 0.0)), v3(1, 0, 0), v3(0, 0, 1), 0.05, hwcOkYellow, hwcOkBlack)
	m.SetMat(MatScrap)
	for i := 0; i < 4; i++ {
		m.BevelBox(W.At(cx+1.55, cy-0.9+0.08*float64(i), 0.08+0.03*float64(i)).Yaw(0.2*float64(i)), 0.25, 0.18, 0.012, 0.005, xwoOkCols[i], xwoOkCols[i])
	}
	xwoOkDrum(m, v3(cx+1.55, cy+0.5, 0.05), 0.09, 0.24, hwcOkRed)
	xwoOkDrum(m, v3(cx+1.6, cy+0.75, 0.05), 0.09, 0.24, hwcOkIron)
	xwoOkCrate(m, v3(cx-1.5, cy+1.45, 0.05), 0.1, 0.3)
	xwoOkShack(m, cx-1.35, cy-1.45, 0.05, 0.35, 0.28, 0.5, 0.14, 1, 0, false)
	xwoOkFlag(m, t2, 0.6, c.PC, v3(1, 0.3, 0), 0.32)
}

func xwoOkWatch(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	xwoOkPad(m, cx, cy, s*0.95, s*0.95)
	top := xwoOkScaffold(m, v3(cx, cy, 0.05), 1.8+0.12*ag, 0.3, v3(0.02, -0.02, 0))
	xwoOkDeck(m, top, 0.3, 0, true)
	xwoOkBigShoota(m, top.Add(v3(0.12, 0.12, 0.2)), v3(1, -0.35, 0), 0.34+0.03*ag, false)
	xwoOkFlag(m, top.Add(v3(-0.25, -0.25, 0.32)), 0.45, c.PC, v3(1, 0.2, 0), 0.22)
	m.SetMat(MatPaint)
	hwcGlyph(m, top.Add(v3(0.32, 0, -0.25)), v3(0, 1, 0), v3(0, 0, 1), 0.12, 0.02, xwoBone)
}

func xwoOkShootaNest(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	xwoOkPad(m, cx, cy, s*0.95, s*0.95)
	m.SetMat(MatCloth)
	for l := 0; l < 2; l++ {
		for i := 0; i < 8; i++ {
			a := (float64(i) + 0.5*float64(l)) / 8 * 2 * math.Pi
			m.BevelBox(WorldFrame().At(cx+math.Cos(a)*0.36, cy+math.Sin(a)*0.36, 0.1+0.1*float64(l)).Yaw(a+math.Pi/2), 0.13, 0.07, 0.05, 0.035, hexc(0x8a7a5a), hexc(0x9a8a68))
		}
	}
	m.SetMat(MatScrap)
	for i := 0; i < 3; i++ {
		a := float64(i)*0.7 - 0.6
		o := v3(math.Cos(a+math.Pi/4), math.Sin(a+math.Pi/4), 0)
		hwcScrap(m, Frame{v3(cx, cy, 0.3).Add(o.Mul(0.42)), v3(-o.Y, o.X, 0), o, v3(0, 0, 1)}.Roll(0.25), 0.12, 0.16, 0.012, xwoOkCols[i], true)
	}
	m.SetMat(MatMetal)
	m.Tube(v3(cx, cy, 0.05), v3(cx, cy, 0.5), 0.05, 6, hwcOkIron)
	xwoOkBigShoota(m, v3(cx, cy, 0.62), v3(1, -0.4, 0.1), 0.42+0.04*ag, false)
	xwoOkCrate(m, v3(cx-0.25, cy-0.15, 0.05), 0.06, 0.4)
	if c.Age >= 1 {
		xwoOkFlag(m, v3(cx-0.3, cy+0.3, 0.05), 0.95, c.PC, v3(1, 0.3, 0), 0.2)
	}
}

func xwoOkBoomPlat(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	W := WorldFrame()
	xwoOkPad(m, cx, cy, s*0.95, s*0.95)
	m.SetMat(MatPlank)
	m.BevelBox(W.At(cx, cy, 0.2), 0.75, 0.75, 0.15, 0.02, xwoPlank.Scale(0.85), xwoPlank)
	m.SetMat(MatScrap)
	hwcScrap(m, Frame{v3(cx+0.76, cy, 0.2), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.7, 0.13, 0.012, xwoOkCols[0], true)
	hwcScrap(m, Frame{v3(cx, cy+0.76, 0.2), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.7, 0.13, 0.012, xwoOkCols[2], true)
	m.SetMat(MatPaint)
	hwcChecks(m, v3(cx+0.775, cy-0.65, 0.3), v3(cx+0.775, cy+0.65, 0.3), v3(1, 0, 0), v3(0, 0, 1), 0.05, hwcOkYellow, hwcOkBlack)
	m.SetMat(MatMetal)
	xwoGear(m, Frame{v3(cx, cy, 0.38), v3(1, 0, 0), v3(0, 0, 1), v3(0, -1, 0)}, 0.42, 14, 0.05, hwcOkIron)
	gf := FrameAlong(v3(cx, cy, 0.7), v3(cx+1, cy+0.35, 0.95), v3(0, 0, 1))
	m.SetMat(MatScrap)
	m.BevelBox(gf.At(-0.1, 0, -0.1), 0.35, 0.28, 0.2, 0.04, hwcOkRust, hwcOkRust.Scale(1.1))
	L := 1.0 + 0.1*ag
	m.SetMat(MatMetal)
	m.LatheAxis(gf.P(0.1, 0, 0), gf.X, L, [][2]float64{{0, 0.17}, {0.2, 0.15}, {0.85, 0.13}, {0.86, 0.17}, {1, 0.17}}, 12, xwoGunM, true)
	m.SetMat(MatFlat)
	m.LatheAxis(gf.P(0.1+L, 0, 0), gf.X, 0.005, [][2]float64{{0, 0.11}, {1, 0.11}}, 10, hwcHole, true)
	m.SetMat(MatMetal)
	for _, t := range []float64{0.3, 0.6} {
		m.LatheAxis(gf.P(0.1+L*t, 0, 0), gf.X, 0.05, [][2]float64{{0, 0.16}, {1, 0.16}}, 12, hwcOkIron.Scale(1.2), false)
	}
	m.SetMat(MatPaint)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * math.Pi
		m.Face(hwcOkRed, gf.P(0.1+L*0.86, math.Cos(a)*0.171, math.Sin(a)*0.171), gf.P(0.1+L, math.Cos(a)*0.171, math.Sin(a)*0.171), gf.P(0.1+L, math.Cos(a+0.25)*0.171, math.Sin(a+0.25)*0.171), gf.P(0.1+L*0.86, math.Cos(a+0.25)*0.171, math.Sin(a+0.25)*0.171))
	}
	m.SetMat(MatMetal)
	for i := 0; i < 5; i++ {
		p := v3(cx-0.45+0.12*float64(i%3), cy-0.5+0.1*float64(i/3), 0.35+0.1*float64(i/3))
		m.LatheAxis(p, v3(0, 1, 0), 0.25, [][2]float64{{0, 0.06}, {0.7, 0.06}, {1, 0.01}}, 8, hwcOkYellow.Scale(0.7), true)
	}
	xwoOkCrate(m, v3(cx-0.5, cy+0.4, 0.35), 0.08, 0.2)
	xwoOkFlag(m, v3(cx-0.6, cy-0.6, 0.35), 0.9+0.1*ag, c.PC, v3(1, 0.3, 0), 0.24)
}

func xwoOkFlakTower(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	xwoOkPad(m, cx, cy, s*0.92, s*0.92)
	m.SetMat(MatCloth)
	for i := 0; i < 10; i++ {
		a := float64(i) / 10 * 2 * math.Pi
		m.BevelBox(WorldFrame().At(cx+math.Cos(a)*0.7, cy+math.Sin(a)*0.7, 0.1).Yaw(a+math.Pi/2), 0.13, 0.07, 0.055, 0.035, hexc(0x8a7a5a), hexc(0x9a8a68))
	}
	top := xwoOkScaffold(m, v3(cx, cy, 0.05), 1.55+0.12*ag, 0.4, v3(0, 0, 0))
	xwoOkDeck(m, top, 0.4, 3, false)
	m.SetMat(MatMetal)
	m.LatheAxis(top.Add(v3(0, 0, 0.03)), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.28}, {1, 0.26}}, 12, hwcOkIron, true)
	gf := FrameAlong(top.Add(v3(0, 0, 0.32)), top.Add(v3(0.5, 0.5, 1.1)), v3(0, 0, 1))
	m.SetMat(MatScrap)
	m.BevelBox(gf, 0.16, 0.2, 0.12, 0.03, hwcOkRust, hwcOkRust.Scale(1.1))
	m.SetMat(MatMetal)
	for _, y := range []float64{-0.13, -0.05, 0.05, 0.13} {
		m.Tube(gf.P(0.1, y, 0.04), gf.P(0.7, y, 0.04), 0.025, 6, xwoGunM)
		m.LatheAxis(gf.P(0.6, y, 0.04), gf.X, 0.1, [][2]float64{{0, 0.035}, {1, 0.035}}, 6, xwoGunM.Scale(1.2), true)
	}
	for _, d := range []float64{-1, 1} {
		m.LatheAxis(gf.P(-0.05, d*0.22, -0.08), gf.Y.Mul(d), 0.08, [][2]float64{{0, 0.12}, {1, 0.12}}, 10, hwcOkIron.Scale(1.1), true)
	}
	m.SetMat(MatPaint)
	m.BevelBox(gf.At(0, 0, 0.125), 0.12, 0.18, 0.01, 0.005, hwcOkRed, hwcOkRed)
	dp := top.Add(v3(-0.3, -0.3, 0.1))
	m.SetMat(MatMetal)
	m.Tube(dp, dp.Add(v3(0, 0, 0.45)), 0.02, 5, hwcOkIron)
	m.LatheAxis(dp.Add(v3(0, 0, 0.45)), v3(-0.5, -0.4, 0.7).Norm(), 0.1, [][2]float64{{0, 0.03}, {0.5, 0.15}, {1, 0.22}}, 12, hwcOkIron.Scale(1.2), false)
	xwoOkDrum(m, top.Add(v3(0.25, -0.28, 0.03)), 0.06, 0.15, hwcOkYellow)
	xwoOkFlag(m, top.Add(v3(-0.36, 0.3, 0.03)), 0.55, c.PC, v3(1, 0.4, 0), 0.24)
}

func xwoOkBossFort(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	W := WorldFrame()
	xwoOkPad(m, cx, cy, s*0.98, s*0.98)
	R := s * 0.42
	exu := 0.75 + 0.05*ag
	corners := [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}
	for i := 0; i < 4; i++ {
		a := corners[i]
		b := corners[(i+1)%4]
		pa := v3(cx+a[0]*R, cy+a[1]*R, 0.05)
		pb := v3(cx+b[0]*R, cy+b[1]*R, 0.05)
		d := pb.Sub(pa).Norm()
		out := v3(d.Y, -d.X, 0)
		l := pb.Sub(pa).Len()
		mid := lerp3(pa, pb, 0.5)
		front := out.X+out.Y > 0.5
		m.SetMat(MatScrap)
		m.BevelBox(Frame{mid.Add(v3(0, 0, exu/2)), d, out, v3(0, 0, 1)}, l/2, 0.12, exu/2, 0.02, hwcOkRust, hwcOkRust.Scale(1.1))
		if front {
			for k := 0; k < 4; k++ {
				t := (float64(k) + 0.5) / 4
				if out.Y > 0.5 && (k == 1 || k == 2) {
					continue
				}
				p := lerp3(pa, pb, t).Add(out.Mul(0.13)).Add(v3(0, 0, exu*(0.4+0.2*float64(k%2))))
				hwcScrap(m, Frame{p, d, out, v3(0, 0, 1)}.Pitch(0.05*float64(k%3-1)), l*0.1, exu*0.25, 0.012, xwoOkCols[(k+i)%5], true)
			}
			m.SetMat(MatPaint)
			hwcChecks(m, pa.Add(out.Mul(0.135)).Add(v3(0, 0, exu-0.12)).Add(d.Mul(0.2)), pb.Add(out.Mul(0.135)).Add(v3(0, 0, exu-0.12)).Add(d.Mul(-0.2)), out, v3(0, 0, 1), 0.05, hwcOkYellow, hwcOkBlack)
		}
		m.SetMat(MatMetal)
		hwcSpikeRow(m, pa.Add(v3(0, 0, exu)).Add(d.Mul(0.2)), pb.Add(v3(0, 0, exu)).Add(d.Mul(-0.2)), out.Mul(0.4).Add(v3(0, 0, 1)), 6, 0.16, 0.02, hwcOkIron.Scale(1.3))
	}
	gfr := Frame{v3(cx, cy+R+0.13, 0.05), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.SetMat(MatMetal)
	m.BevelBox(Frame{gfr.P(0, 0.02, 0.4), gfr.X, gfr.Y, gfr.Z}, 0.38, 0.05, 0.42, 0.02, hwcOkIron.Scale(0.85), hwcOkIron)
	m.SetMat(MatFlat)
	m.Face(hexc(0x1a1008), gfr.P(-0.3, 0.075, 0.06), gfr.P(0.3, 0.075, 0.06), gfr.P(0.3, 0.075, 0.7), gfr.P(-0.3, 0.075, 0.7))
	for i := 0; i < 6; i++ {
		x := -0.25 + float64(i)*0.1
		m.Face(hwcOkTooth, gfr.P(x-0.045, 0.08, 0.7), gfr.P(x+0.045, 0.08, 0.7), gfr.P(x, 0.08, 0.5))
		m.Face(hwcOkTooth, gfr.P(x+0.005, 0.08, 0.06), gfr.P(x+0.095, 0.08, 0.06), gfr.P(x+0.05, 0.08, 0.24))
	}
	m.SetMat(MatPaint)
	hwcGlyph(m, gfr.P(0, 0.08, 0.98), gfr.X, gfr.Z, 0.2, 0.03, hwcOkYellow)
	for i, q := range corners {
		p := v3(cx+q[0]*R, cy+q[1]*R, 0.05)
		th := 1.4 + 0.15*ag + 0.15*float64(i%2)
		m.SetMat(MatScrap)
		m.LatheAxis(p, v3(0.03*q[0], 0.03*q[1], 1).Norm(), th, [][2]float64{{0, 0.34}, {0.85, 0.28}, {0.86, 0.36}, {1, 0.36}}, 8, xwoOkCols[i].Mix(hwcOkRust, 0.6), true)
		tp := p.Add(v3(0.03*q[0]*th, 0.03*q[1]*th, th))
		m.SetMat(MatMetal)
		hwcSpikeRow(m, tp.Add(v3(-0.3, 0, 0)), tp.Add(v3(0.3, 0, 0)), v3(q[0]*0.3, q[1]*0.3, 1), 3, 0.15, 0.02, hwcOkIron.Scale(1.3))
		if q[0]+q[1] >= 0 {
			xwoOkBigShoota(m, tp.Add(v3(q[0]*0.05, q[1]*0.05, 0.18)), v3(q[0]+0.5, q[1]+0.5, 0), 0.35, false)
		}
	}
	kh := 1.6 + 0.2*ag
	kx, ky := cx-0.25, cy-0.25
	m.SetMat(MatScrap)
	m.BevelBox(W.At(kx, ky, 0.05+kh/2).Yaw(0.05), 0.85, 0.8, kh/2, 0.03, hwcOkIron, hwcOkIron.Scale(1.1))
	for k := 0; k < 3; k++ {
		hwcScrap(m, Frame{v3(kx+0.86, ky-0.5+0.5*float64(k), 0.05+kh*(0.4+0.2*float64(k%2))), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}.Pitch(0.06*float64(k-1)), 0.22, 0.25, 0.012, xwoOkCols[(k+3)%5], true)
		hwcScrap(m, Frame{v3(kx-0.5+0.5*float64(k), ky+0.81, 0.05+kh*(0.35+0.25*float64((k+1)%2))), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}.Pitch(-0.05*float64(k-1)), 0.22, 0.25, 0.012, xwoOkCols[k%5], true)
	}
	m.SetMat(MatFlat)
	for _, y := range []float64{-0.35, 0.05, 0.4} {
		p := v3(kx+0.87, ky+y, 0.05+kh*0.75)
		m.Glow(hexc(0xffa030), p.Add(v3(0, -0.07, 0)), p.Add(v3(0, 0.07, 0)), p.Add(v3(0, 0.06, 0.06)), p.Add(v3(0, -0.06, 0.06)))
	}
	tz := 0.05 + kh
	m.SetMat(MatScrap)
	m.BevelBox(W.At(kx-0.1, ky-0.1, tz+0.15), 0.55, 0.5, 0.15, 0.02, hwcOkRust, hwcOkRust.Scale(1.1))
	m.SetMat(MatPaint)
	th := v3(kx+0.0, ky+0.0, tz+0.3)
	m.BevelBox(W.At(th.X, th.Y, th.Z+0.12), 0.15, 0.2, 0.12, 0.02, hwcOkRed.Scale(0.8), hwcOkRed)
	m.BevelBox(W.At(th.X-0.13, th.Y, th.Z+0.42), 0.04, 0.22, 0.32, 0.015, hwcOkRed.Scale(0.8), hwcOkRed)
	for _, d := range []float64{-1, 1} {
		hwcHorn(m, []V3{th.Add(v3(-0.13, d*0.2, 0.7)), th.Add(v3(-0.1, d*0.38, 0.85)), th.Add(v3(0.0, d*0.4, 1.05))}, 0.04, 6, xwoBone)
	}
	hwcSkull(m, th.Add(v3(-0.1, 0, 0.82)), v3(1, 1, 0), 0.09, xwoBone)
	gp := v3(kx-0.4, ky-0.4, tz+1.2+0.1*ag)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.Tube(gp.Add(v3(-0.25*d, 0.25*d, -1.0)), gp.Add(v3(-0.25*d, 0.25*d, 0.1)), 0.03, 6, xwoPlank)
	}
	m.SetMat(MatPaint)
	hwcGlyph(m, gp.Add(v3(0.02, 0.02, 0.25)), v3(-1, 1, 0), v3(0, 0, 1), 0.5, 0.06, xwoBone)
	cf := FrameAlong(v3(kx+0.6, ky+0.2, tz+0.45), v3(kx+1.6, ky+1.0, tz+0.75), v3(0, 0, 1))
	m.SetMat(MatScrap)
	m.BevelBox(cf, 0.25, 0.2, 0.15, 0.03, hwcOkRust, hwcOkRust)
	m.SetMat(MatMetal)
	m.LatheAxis(cf.P(0.2, 0, 0), cf.X, 0.95, [][2]float64{{0, 0.12}, {0.85, 0.1}, {0.86, 0.13}, {1, 0.13}}, 10, xwoGunM, true)
	xwoOkFlag(m, v3(kx-0.75, ky+0.65, tz), 1.1+0.1*ag, c.PC, v3(1, 1, 0), 0.4)
	xwoOkFlag(m, v3(kx+0.7, ky-0.7, tz), 0.9, c.PC, v3(1, 0, 0), 0.32)
	if c.Age >= 2 {
		xwoOkFlag(m, v3(cx+R, cy-R, 1.6+0.15*ag), 0.7, hwcOkRed, v3(1, 0.3, 0), 0.28)
		xwoOkFlag(m, v3(cx-R, cy+R, 1.75+0.15*ag), 0.7, hwcOkRed, v3(0.3, 1, 0), 0.28)
	}
	xwoOkChimney(m, v3(kx-0.6, ky-0.55, tz), 0.6+0.1*ag, 0.06)
}

func xwoOkBld3(m *Mesh, k BKind, c *SFBCtx) bool {
	switch k {
	case BWonder:
		xwoOkTechTree(m, c)
	case BAirbase:
		xwoOkBommaTower(m, c)
	case BNursery:
		xwoOkGrubPen(m, c)
	case BSpecA:
		xwoOkGorkWorks(m, c)
	case BSpecB:
		xwoOkTellyporta(m, c)
	default:
		return false
	}
	return true
}

func xwoOkTechTree(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	W := WorldFrame()
	xwoOkPad(m, cx, cy, s*0.96, s*0.96)
	m.SetMat(MatScrap)
	m.BevelBox(W.At(cx, cy, 0.25), 2.6, 2.6, 0.2, 0.04, hwcOkRust, hwcOkRust.Scale(1.1))
	m.BevelBox(W.At(cx-0.2, cy-0.2, 0.6).Yaw(0.08), 1.7, 1.7, 0.18, 0.04, hwcOkIron, hwcOkIron.Scale(1.1))
	for _, e := range [][2]float64{{1, 0}, {0, 1}} {
		o := v3(e[0], e[1], 0)
		t := v3(-e[1], e[0], 0)
		for k := 0; k < 4; k++ {
			p := v3(cx, cy, 0.25).Add(o.Mul(2.61)).Add(t.Mul(-1.8 + 1.2*float64(k)))
			hwcScrap(m, Frame{p, t, o, v3(0, 0, 1)}, 0.4, 0.12, 0.012, xwoOkCols[(k+int(e[0]))%5], true)
		}
		m.SetMat(MatPaint)
		hwcChecks(m, v3(cx, cy, 0.38).Add(o.Mul(2.62)).Add(t.Mul(-2.4)), v3(cx, cy, 0.38).Add(o.Mul(2.62)).Add(t.Mul(2.4)), o, v3(0, 0, 1), 0.07, hwcOkYellow, hwcOkBlack)
		m.SetMat(MatScrap)
		for st := 0; st < 3; st++ {
			p := v3(cx, cy, 0.08+0.12*float64(st)).Add(o.Mul(2.75 - 0.2*float64(st)))
			m.BevelBox(Frame{p, t, o, v3(0, 0, 1)}, 0.5, 0.12, 0.06, 0.015, hwcOkIron.Scale(0.9), hwcOkIron)
		}
	}
	base := v3(cx-0.2, cy-0.2, 0.75)
	H := 3.5 + 0.25*ag
	for k := 0; k < 5; k++ {
		a0 := float64(k) / 5 * 2 * math.Pi
		var pts []V3
		for i := 0; i <= 6; i++ {
			t := float64(i) / 6
			a := a0 + t*2.2
			r := 0.32 - 0.12*t
			pts = append(pts, base.Add(v3(math.Cos(a)*r, math.Sin(a)*r, t*H)))
		}
		m.SetMat(MatMetal)
		m.TubePath(Spline(pts, 2), 0.15, 0.1, 7, []RGB{hwcOkIron, hwcOkRust, xwoOkCols[2], hwcOkIron.Scale(1.2), hwcOkRust.Scale(0.85)}[k])
	}
	for _, t := range []float64{0.15, 0.4, 0.65} {
		m.LatheAxis(base.Add(v3(0, 0, H*t)), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.4 - 0.12*t}, {1, 0.4 - 0.12*t}}, 10, hwcOkIron.Scale(1.25), false)
	}
	nb := 10 + 2*c.Age
	for i := 0; i < nb; i++ {
		a := float64(i)/float64(nb)*2*math.Pi + 0.4
		o := v3(math.Cos(a), math.Sin(a), 0)
		z0 := H * (0.45 + 0.4*xwoRnd(i, 1))
		l := 1.3 + 0.8*xwoRnd(i, 2)
		p0 := base.Add(v3(0, 0, z0))
		p1 := p0.Add(o.Mul(l * 0.5)).Add(v3(0, 0, l*0.35))
		p2 := p0.Add(o.Mul(l)).Add(v3(0, 0, l*0.4+0.3*xwoRnd(i, 3)))
		m.SetMat(MatMetal)
		m.TubePath(Spline([]V3{p0, p1, p2}, 3), 0.11, 0.06, 6, xwoOkCols[i%5].Mix(hwcOkIron, 0.5))
		switch i % 4 {
		case 0:
			xwoGear(m, Frame{p2, o, v3(-o.Y, o.X, 0), v3(0, 0, 1)}.Yaw(0.6), 0.34, 8, 0.06, hwcOkYellow.Scale(0.85))
		case 1:
			xwoOkGunProp(m, FrameAlong(p2, p2.Add(o).Add(v3(0, 0, 0.3)), v3(0, 0, 1)), 0.8, i%3)
		case 2:
			m.LatheAxis(p2, v3(0, 0, -1), 0.12, [][2]float64{{0, 0.03}, {1, 0.03}}, 6, hwcOkIron, false)
			m.GlowDot(hexc(0xffe080), p2.Add(v3(0, 0, -0.25)), 0.2)
			m.SetMat(MatFlat)
			q := p2.Add(v3(0, 0, -0.25))
			m.Sphere(q.X, q.Y, q.Z, 0.14, 8, hexc(0xfff0b0))
		default:
			xwoOkFlag(m, p2, 0.7, c.PC, o, 0.45)
		}
	}
	top := base.Add(v3(0, 0, H))
	u := v3(-1, 1, 0).Norm()
	nrm := v3(1, 1, 0).Norm()
	m.SetMat(MatScrap)
	m.BevelBox(Frame{top.Add(v3(0, 0, 0.25)), u, nrm, v3(0, 0, 1)}, 0.55, 0.3, 0.3, 0.05, hwcOkRust, hwcOkRust)
	m.SetMat(MatPaint)
	fp := top.Add(v3(0, 0, 0.75)).Add(nrm.Mul(0.15))
	hwcGlyph(m, fp, u, v3(0, 0, 1), 0.85, 0.16, hexc(0x5a8a30))
	for _, d := range []float64{-1, 1} {
		m.GlowDot(hwcOkEye, fp.Add(u.Mul(d*0.27)).Add(v3(0, 0, 0.25)).Add(nrm.Mul(0.1)), 0.1)
		hwcHorn(m, []V3{fp.Add(u.Mul(d * 0.55)).Add(v3(0, 0, 0.4)), fp.Add(u.Mul(d * 0.95)).Add(v3(0, 0, 0.75)), fp.Add(u.Mul(d * 0.85)).Add(v3(0, 0, 1.3))}, 0.12, 7, xwoBone)
	}
	xwoOkFlag(m, top.Add(v3(-0.2, -0.2, 0.5)), 1.4+0.2*ag, c.PC, v3(1, 0.2, 0), 0.6)
	xwoOkStakes(m, cx, cy, s*0.46, 24, math.Pi/4)
	for i, q := range [][2]float64{{2.0, 2.1}, {2.2, 1.8}, {-2.3, 2.0}, {2.1, -2.2}} {
		xwoOkDrum(m, v3(cx+q[0], cy+q[1], 0.45), 0.1, 0.26, xwoOkCols[i])
	}
}

func xwoOkBommaTower(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	W := WorldFrame()
	xwoOkPad(m, cx, cy, s*0.96, s*0.96)
	tb := v3(cx-1.1, cy-1.0, 0.05)
	top := xwoOkScaffold(m, tb, 3.0+0.2*ag, 0.32, v3(0.01, 0, 0))
	m.SetMat(MatScrap)
	m.BevelBox(W.At(top.X, top.Y, top.Z+0.25), 0.4, 0.4, 0.25, 0.02, hwcOkRust, hwcOkRust)
	m.SetMat(MatFlat)
	for _, e := range [][2]float64{{1, 0}, {0, 1}} {
		p := top.Add(v3(e[0]*0.405, e[1]*0.405, 0.3))
		t := v3(-e[1], e[0], 0)
		m.Glow(hexc(0xffc860), p.Add(t.Mul(-0.3)), p.Add(t.Mul(0.3)), p.Add(t.Mul(0.3)).Add(v3(0, 0, 0.12)), p.Add(t.Mul(-0.3)).Add(v3(0, 0, 0.12)))
	}
	xwoEva(m, top.Add(v3(0.5, -0.5, 0.5)), top.Add(v3(0.5, 0.5, 0.5)), top.Add(v3(-0.5, 0.5, 0.7)), top.Add(v3(-0.5, -0.5, 0.7)), 6, hwcOkIron)
	m.SetMat(MatMetal)
	ws := top.Add(v3(-0.35, 0.35, 0.65))
	m.Tube(ws, ws.Add(v3(0, 0, 0.5)), 0.012, 4, hwcOkIron)
	m.SetMat(MatCloth)
	m.LatheAxis(ws.Add(v3(0, 0, 0.45)), v3(1, 0.3, -0.2).Norm(), 0.35, [][2]float64{{0, 0.07}, {1, 0.03}}, 8, hwcOkRed, false)
	m.SetMat(MatMetal)
	sp := top.Add(v3(0.35, 0.35, 0.62))
	m.LatheAxis(sp, v3(1, 1, 0.5).Norm(), 0.12, [][2]float64{{0, 0.05}, {1, 0.08}}, 10, hwcOkIron, false)
	m.GlowDot(hexc(0xfff4c0), sp.Add(v3(1, 1, 0.5).Norm().Mul(0.13)), 0.08)
	cw := v3(cx-1.0, cy+0.85, 0.05)
	rb := v3(cx+1.75, cy+0.85, 1.3+0.1*ag)
	d := rb.Sub(cw).Norm()
	rz := v3(-d.Z, 0, d.X)
	rf := Frame{lerp3(cw, rb, 0.5), d, v3(0, 1, 0), rz}
	m.SetMat(MatScrap)
	m.BevelBox(rf, rb.Sub(cw).Len()/2, 0.6, 0.05, 0.015, hwcOkIron.Scale(0.9), hwcOkIron.Scale(1.05))
	m.SetMat(MatPaint)
	hwcChecks(m, cw.Add(v3(0, 0.61, 0.0)), rb.Add(v3(0, 0.61, 0.0)), v3(0, 1, 0), rz, 0.07, hwcOkYellow, hwcOkBlack)
	m.SetMat(MatMetal)
	for _, t := range []float64{0.3, 0.55, 0.8, 0.98} {
		p := lerp3(cw, rb, t)
		for _, dy := range []float64{-0.5, 0.5} {
			m.Tube(v3(p.X, p.Y+dy, 0.05), v3(p.X, p.Y+dy, p.Z-0.03), 0.04, 5, xwoPlank)
		}
		m.Tube(v3(p.X, p.Y-0.5, p.Z*0.5), v3(p.X, p.Y+0.5, p.Z*0.5), 0.025, 4, xwoPlank.Scale(0.85))
	}
	k := 1.7
	bp := lerp3(cw, rb, 0.55).Add(rz.Mul(0.3))
	bf := Frame{bp, d.Mul(k), v3(0, k, 0), rz.Mul(k)}
	m.SetMat(MatPaint)
	m.LoftF(bf, []float64{-0.55, -0.3, 0.2, 0.42, 0.5}, [][][2]float64{xwoEll(0.05, 0.05, 0), xwoEll(0.12, 0.12, 0), xwoEll(0.14, 0.14, 0), xwoEll(0.12, 0.12, 0), xwoEll(0.06, 0.06, 0)}, hwcOkRed, true)
	m.BevelBox(bf.At(0.05, 0, -0.02), 0.13, 0.6, 0.018, 0.006, hwcOkRed.Scale(0.9), hwcOkRed)
	m.BevelBox(bf.At(-0.48, 0, 0.0), 0.06, 0.22, 0.012, 0.004, hwcOkRed.Scale(0.9), c.PC)
	m.BevelBox(bf.At(-0.48, 0, 0.1), 0.06, 0.01, 0.1, 0.004, c.PC, c.PC)
	m.SetMat(MatPaint)
	hwcChecks(m, bf.P(0.3, 0.6, -0.001), bf.P(0.3, -0.6, -0.001), rz, d, 0.05, hwcOkYellow, hwcOkBlack)
	m.SetMat(MatFlat)
	for _, dd := range []float64{-1, 1} {
		m.Face(hwcOkTooth, bf.P(0.44, dd*0.03, -0.02), bf.P(0.44, dd*0.11, -0.02), bf.P(0.47, dd*0.07, -0.08))
	}
	m.SetMat(MatGlass)
	m.Ellipsoid(bf.P(0.0, 0, 0.1), bf.P(0.22, 0, 0.1), 0.07*k, 8, hexc(0x5a8aa0))
	m.SetMat(MatMetal)
	m.LatheAxis(bf.P(0.5, 0, 0), d, 0.03*k, [][2]float64{{0, 0.04 * k}, {1, 0.02 * k}}, 6, hwcOkIron, true)
	m.BevelBox(bf.At(0.52, 0, 0), 0.01, 0.2, 0.015, 0.003, hwcOkIron, hwcOkIron)
	for i := 0; i < 4+c.Age; i++ {
		p := v3(cx+0.6+0.32*float64(i%3), cy-1.2+0.3*float64(i/3), 0.14)
		m.SetMat(MatMetal)
		m.LatheAxis(p.Add(v3(-0.22, 0, 0)), v3(1, 0, 0), 0.45, [][2]float64{{0, 0.02}, {0.2, 0.08}, {0.75, 0.085}, {1, 0.0}}, 8, hwcOkIron.Scale(0.9), false)
		m.SetMat(MatPaint)
		m.Face(hwcOkYellow, p.Add(v3(-0.22, -0.1, 0)), p.Add(v3(-0.1, 0, 0)), p.Add(v3(-0.22, 0.1, 0)))
	}
	xwoOkDrum(m, v3(cx+1.6, cy-0.4, 0.05), 0.09, 0.24, hwcOkRed)
	xwoOkDrum(m, v3(cx+1.5, cy-0.15, 0.05), 0.09, 0.24, hwcOkYellow)
	xwoOkFlag(m, top.Add(v3(0.3, -0.35, 0.65)), 0.6, c.PC, v3(1, 0.3, 0), 0.32)
}

func xwoOkGrubPen(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	W := WorldFrame()
	xwoOkPad(m, cx, cy, s*0.94, s*0.94)
	for k, q := range [][2]float64{{-0.6, -0.55}, {0.55, -0.6}} {
		p := v3(cx+q[0], cy+q[1], 0.05)
		m.SetMat(MatPlank)
		m.BevelBox(W.At(p.X, p.Y, p.Z+0.04), 0.38, 0.34, 0.04, 0.01, xwoPlank, xwoPlank.Scale(1.1))
		m.SetMat(MatScrap)
		m.BevelBox(W.At(p.X, p.Y, p.Z+0.66), 0.4, 0.36, 0.03, 0.01, hwcOkRust, hwcOkRust)
		m.SetMat(MatMetal)
		for i := 0; i < 7; i++ {
			t := -0.34 + float64(i)*0.113
			m.Tube(p.Add(v3(0.37, t, 0.08)), p.Add(v3(0.37, t, 0.63)), 0.01, 4, hwcOkIron.Scale(1.2))
			m.Tube(p.Add(v3(t*1.1, 0.33, 0.08)), p.Add(v3(t*1.1, 0.33, 0.63)), 0.01, 4, hwcOkIron.Scale(1.2))
		}
		xwoGrub(m, p.Add(v3(0, 0, 0.08)), v3(1, 0.5+float64(k), 0), 0.17, xwoGrubR.Mix(hexc(0x9a3a6a), 0.4*float64(k)), 0.7)
	}
	post := v3(cx+0.2, cy+0.35, 0.05)
	m.SetMat(MatMetal)
	m.Tube(post, post.Add(v3(0, 0, 0.5)), 0.035, 6, xwoPlank)
	bs := v3(cx-0.35, cy+0.55, 0.05)
	xwoGrub(m, bs, v3(1, -0.3, 0), 0.3+0.03*ag, xwoGrubR.Scale(0.9), 0.5)
	hwcChain(m, post.Add(v3(0, 0, 0.4)), bs.Add(v3(0.1, -0.05, 0.3)), 0.12, 0.045, hwcOkIron.Scale(1.25))
	xwoOkDrum(m, v3(cx+0.75, cy+0.55, 0.05), 0.1, 0.16, hwcOkIron)
	m.SetMat(MatPaint)
	for i := 0; i < 4; i++ {
		p := v3(cx+0.55+0.08*float64(i), cy+0.85, 0.07)
		m.Tube(p, p.Add(v3(0.1*math.Cos(float64(i)*2), 0.1*math.Sin(float64(i)*2), 0)), 0.014, 4, xwoBone)
	}
	xwoOkStakes(m, cx, cy, s*0.45, 14, math.Pi/4)
	xwoOkFlag(m, v3(cx-0.05, cy-0.15, 0.05), 1.0+0.1*ag, c.PC, v3(1, 1, 0), 0.26)
}

func xwoOkGorkWorks(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	W := WorldFrame()
	xwoOkPad(m, cx, cy, s*0.96, s*0.96)
	fx, fy := cx-0.3, cy-0.3
	hx, hy, h := 1.2, 1.1, 1.3+0.1*ag
	m.SetMat(MatScrap)
	m.BevelBox(W.At(fx, fy, 0.05+h/2), hx, hy, h/2, 0.03, hwcOkRust, hwcOkRust)
	for k := 0; k < 4; k++ {
		t := -0.75 + 0.5*float64(k)
		hwcScrap(m, Frame{v3(fx+t*hx, fy+hy+0.01, 0.05+h*(0.3+0.3*float64(k%2))), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}.Pitch(0.05*float64(k%3-1)), 0.24, 0.22, 0.012, xwoOkCols[k%5], true)
	}
	rz := 0.05 + h
	for i := 0; i < 3; i++ {
		x0 := fx - hx + float64(i)*2*hx/3
		x1 := x0 + 2*hx/3
		xwoEva(m, v3(x1, fy-hy-0.05, rz), v3(x1, fy+hy+0.05, rz), v3(x0, fy+hy+0.05, rz+0.4), v3(x0, fy-hy-0.05, rz+0.4), 8, hwcOkIron)
		m.SetMat(MatFlat)
		m.Glow(hexc(0xd08a40).Scale(0.7), v3(x0+0.005, fy-hy, rz+0.04), v3(x0+0.005, fy+hy, rz+0.04), v3(x0+0.005, fy+hy, rz+0.34), v3(x0+0.005, fy-hy, rz+0.34))
		m.SetMat(MatScrap)
		m.Face(hwcOkRust.Scale(0.9), v3(x1, fy+hy, rz), v3(x0, fy+hy, rz), v3(x0, fy+hy, rz+0.38))
	}
	gx := fx + hx + 0.01
	m.SetMat(MatPaint)
	hwcGlyph(m, v3(gx+0.03, fy+0.35, 0.05+h*0.62), v3(0, 1, 0), v3(0, 0, 1), 0.42, 0.04, hexc(0x4e7a24))
	m.GlowDot(hwcOkEye, v3(gx+0.08, fy+0.35-0.13, 0.05+h*0.62+0.12), 0.05)
	m.GlowDot(hwcOkEye, v3(gx+0.08, fy+0.35+0.13, 0.05+h*0.62+0.12), 0.05)
	m.SetMat(MatMetal)
	m.BevelBox(W.At(gx+0.02, fy-0.55, 0.35), 0.04, 0.32, 0.3, 0.015, hwcOkIron.Scale(0.8), hwcOkIron)
	m.SetMat(MatFlat)
	m.Glow(hexc(0xff6020), v3(gx+0.065, fy-0.8, 0.08), v3(gx+0.065, fy-0.3, 0.08), v3(gx+0.065, fy-0.3, 0.55), v3(gx+0.065, fy-0.8, 0.55))
	m.Glow(hexc(0xffc040), v3(gx+0.07, fy-0.7, 0.1), v3(gx+0.07, fy-0.4, 0.1), v3(gx+0.07, fy-0.45, 0.35), v3(gx+0.07, fy-0.65, 0.35))
	m.SetMat(MatPaint)
	hwcChecks(m, v3(gx+0.03, fy-hy*0.95, 0.05+h-0.12), v3(gx+0.03, fy+hy*0.95, 0.05+h-0.12), v3(1, 0, 0), v3(0, 0, 1), 0.06, hwcOkYellow, hwcOkBlack)
	for i := 0; i < 3; i++ {
		xwoOkChimney(m, v3(fx-0.8+0.55*float64(i), fy-0.7, rz+0.2), 0.8+0.2*float64(i%2)+0.1*ag, 0.08)
	}
	ca := v3(cx+1.55, cy+1.35, 0.15)
	cb := v3(fx+0.3, fy+hy+0.05, rz-0.05)
	d := cb.Sub(ca).Norm()
	side := v3(0, 0, 1).Cross(d).Norm()
	cf := Frame{lerp3(ca, cb, 0.5), d, side, d.Cross(side)}
	m.SetMat(MatMetal)
	m.BevelBox(cf, cb.Sub(ca).Len()/2, 0.14, 0.03, 0.01, hexc(0x2a2828), hwcOkIron)
	for i := 0; i < 5; i++ {
		p := lerp3(ca, cb, 0.1+0.2*float64(i))
		m.SetMat(MatScrap)
		m.BevelBox(Frame{p.Add(cf.Z.Mul(0.06)), d, side, cf.Z}.Yaw(xwoRnd(i, 1)), 0.06, 0.06, 0.03, 0.01, xwoOkCols[i%5], xwoOkCols[i%5])
		if i%2 == 0 {
			m.SetMat(MatMetal)
			m.Tube(v3(p.X, p.Y, 0.05), p.Add(v3(0, 0, -0.03)), 0.025, 4, xwoPlank)
		}
	}
	m.SetMat(MatScrap)
	m.Dome(ca.X+0.1, ca.Y+0.1, 0.05, 0.4, 0.35, 8, hwcOkRust.Scale(0.8))
	for i := 0; i < 6; i++ {
		p := v3(ca.X+0.1+0.3*math.Cos(float64(i)), ca.Y+0.1+0.3*math.Sin(float64(i)), 0.2)
		m.BevelBox(W.At(p.X, p.Y, p.Z).Yaw(float64(i)).Pitch(0.5), 0.1, 0.012, 0.08, 0.005, xwoOkCols[i%5], xwoOkCols[i%5])
	}
	xwoOkDrum(m, v3(cx+1.6, cy-0.6, 0.05), 0.1, 0.26, hwcOkRed)
	xwoOkDrum(m, v3(cx+1.65, cy-0.3, 0.05), 0.1, 0.26, hwcOkIron)
	xwoOkFlag(m, v3(fx+hx-0.15, fy+hy-0.15, rz+0.35), 0.8, c.PC, v3(1, 1, 0), 0.34)
}

func xwoOkTellyporta(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	cx, cy := s/2, s/2
	W := WorldFrame()
	xwoOkPad(m, cx, cy, s*0.96, s*0.96)
	m.SetMat(MatScrap)
	m.BevelBox(W.At(cx, cy, 0.15), 1.5, 1.2, 0.1, 0.03, hwcOkIron, hwcOkIron.Scale(1.1))
	m.SetMat(MatPaint)
	hwcChecks(m, v3(cx+1.51, cy-1.1, 0.12), v3(cx+1.51, cy+1.1, 0.12), v3(1, 0, 0), v3(0, 0, 1), 0.06, hwcOkYellow, hwcOkBlack)
	u := v3(-1, 1, 0).Norm()
	nrm := v3(1, 1, 0).Norm()
	R := 1.35 + 0.1*ag
	ctr := v3(cx-0.1, cy-0.1, 0.25+R+0.05)
	m.SetMat(MatScrap)
	segs := 12
	for i := 0; i < segs; i++ {
		a0 := float64(i) / float64(segs) * 2 * math.Pi
		a1 := float64(i+1) / float64(segs) * 2 * math.Pi
		p0 := ctr.Add(u.Mul(math.Cos(a0) * R)).Add(v3(0, 0, math.Sin(a0)*R))
		p1 := ctr.Add(u.Mul(math.Cos(a1) * R)).Add(v3(0, 0, math.Sin(a1)*R))
		f := FrameAlong(p0, p1, nrm)
		m.BevelBox(f.At(p1.Sub(p0).Len()/2, 0, 0), p1.Sub(p0).Len()/2+0.04, 0.16, 0.14, 0.03, xwoOkCols[i%5].Mix(hwcOkRust, 0.4), xwoOkCols[i%5])
		m.SetMat(MatMetal)
		m.Stud(p0.Add(nrm.Mul(0.17)), nrm, 0.03, 0.02, hwcOkIron.Scale(1.3))
		m.SetMat(MatScrap)
	}
	for _, d := range []float64{-1, 1} {
		p := ctr.Add(u.Mul(d * R * 0.75)).Add(v3(0, 0, -R*0.66))
		m.BevelBox(Frame{v3(p.X, p.Y, 0.25+(p.Z-0.25)/2), u, nrm, v3(0, 0, 1)}, 0.14, 0.18, (p.Z-0.25)/2+0.05, 0.03, hwcOkRust, hwcOkRust)
	}
	g := hexc(0x60ff60)
	m.SetMat(MatFlat)
	for k := 0; k < 3; k++ {
		r := R * (0.85 - 0.25*float64(k))
		var pts []V3
		for i := 0; i < 16; i++ {
			a := float64(i) / 16 * 2 * math.Pi
			pts = append(pts, ctr.Add(u.Mul(math.Cos(a)*r)).Add(v3(0, 0, math.Sin(a)*r)).Add(nrm.Mul(0.01*float64(k))))
		}
		m.Glow(g.Scale(0.5+0.2*float64(k)), pts...)
	}
	for k := 0; k < 3; k++ {
		var pts []V3
		for i := 0; i <= 10; i++ {
			t := float64(i) / 10
			a := float64(k)*2.1 + t*4
			r := R * 0.8 * (1 - t*0.9)
			pts = append(pts, ctr.Add(u.Mul(math.Cos(a)*r)).Add(v3(0, 0, math.Sin(a)*r)).Add(nrm.Mul(0.04)))
		}
		hwnGlowTube(m, pts, 0.03, hexc(0xc0ffa0), 1)
	}
	cu := hexc(0xb06a30)
	for _, d := range []float64{-1, 1} {
		b := ctr.Add(u.Mul(d * (R + 0.55))).Add(nrm.Mul(0.3))
		b.Z = 0.25
		m.SetMat(MatMetal)
		m.Tube(b, b.Add(v3(0, 0, 1.6+0.1*ag)), 0.05, 6, hwcOkIron)
		for k := 0; k < 5; k++ {
			m.Torus(b.Add(v3(0, 0, 0.7+0.15*float64(k))), v3(0, 0, 1), 0.12, 0.03, 10, 4, cu)
		}
		m.LatheAxis(b.Add(v3(0, 0, 1.6+0.1*ag)), v3(0, 0, 1), 0.1, [][2]float64{{0, 0.12}, {1, 0.05}}, 8, cu.Scale(1.2), true)
		m.SetMat(MatFlat)
		hwnArc(m, b.Add(v3(0, 0, 1.4)), ctr.Add(u.Mul(d*R*0.9)).Add(v3(0, 0, 0.3)), 0.035, int(d+2)*5+c.Age, g)
	}
	rz := xwoOkShack(m, cx-1.0, cy-1.25, 0.05, 0.42, 0.3, 0.6, 0.15, 0, 3, false)
	xwoOkChimney(m, v3(cx-1.2, cy-1.35, rz+0.08), 0.4, 0.045)
	m.SetMat(MatMetal)
	for k := 0; k < 3; k++ {
		a := v3(cx-0.6, cy-1.05+0.08*float64(k), 0.4)
		b := ctr.Add(u.Mul(-R * 0.9)).Add(v3(0, 0, -R*0.4+0.1*float64(k)))
		mid := lerp3(a, b, 0.5).Add(v3(0, 0, -0.25))
		m.TubePath(Spline([]V3{a, mid, b}, 3), 0.025, 0.025, 5, hexc(0x1a1818))
	}
	xwoOkFlag(m, ctr.Add(v3(0, 0, R+0.1)), 0.7, c.PC, nrm, 0.36)
}
