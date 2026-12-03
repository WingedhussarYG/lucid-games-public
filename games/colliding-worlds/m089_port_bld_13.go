package main

import (
	"math"
)

func xhuUGenerator(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	paint, dk, lt := c.Main, c.Main.Scale(0.72), c.Main.Scale(1.12)
	cx, cy := s/2, s/2
	xhuUSlab(m, cx, cy, s*0.46, s*0.46, 0.06, true)
	hx, hy, hz := s*0.27, s*0.2, 0.2
	bf := W.At(cx-s*0.04, cy-s*0.02, 0.06+hz)
	m.SetMat(MatPaint)
	m.BevelBox(bf, hx, hy, hz, 0.06, paint, lt)
	m.BevelBox(bf.At(0, 0, -hz+0.035), hx+0.012, hy+0.012, 0.035, 0.01, dk, dk)
	fr := xhuWall(bf.P(hx, 0, -hz), v3(0, 1, 0), v3(1, 0, 0))
	m.SetMat(MatGrate)
	m.Face(xhuUDark, fr.P(-hy*0.7, 0.003, 0.08), fr.P(hy*0.7, 0.003, 0.08), fr.P(hy*0.7, 0.003, 0.28), fr.P(-hy*0.7, 0.003, 0.28))
	m.SetMat(MatFlat)
	m.Glow(hhlUAmber.Scale(0.8), fr.P(-hy*0.6, 0.005, 0.11), fr.P(hy*0.6, 0.005, 0.11), fr.P(hy*0.6, 0.005, 0.14), fr.P(-hy*0.6, 0.005, 0.14))
	m.SetMat(MatPaint)
	sfr := xhuWall(bf.P(0, hy, -hz), v3(-1, 0, 0), v3(0, 1, 0))
	for _, x := range []float64{-hx * 0.5, 0, hx * 0.5} {
		m.Groove(sfr.P(x, 0.002, 0.04), sfr.P(x, 0.002, 2*hz-0.07), sfr.Y, 0.01, dk)
	}
	hhlRivets(m, sfr.P(-hx+0.05, 0.003, 2*hz-0.09), sfr.P(hx-0.05, 0.003, 2*hz-0.09), sfr.Y, 0.07, 0.01, dk)
	hhlUEagle(m, Frame{sfr.P(-hx*0.25, 0.006, hz), sfr.X, sfr.Y.Mul(-1), sfr.Z}, 0.12, xhuUWhite)
	nt := 2
	if c.Age >= 2 {
		nt = 3
	}
	top := 0.06 + 2*hz
	for i := 0; i < nt; i++ {
		y := cy - s*0.02 + (float64(i)-float64(nt-1)/2)*0.21
		a := v3(cx-s*0.04-hx*0.85, y, top+0.1)
		L := hx * 1.7
		m.SetMat(MatPaint)
		m.LatheAxis(a, v3(1, 0, 0), L, [][2]float64{{0, 0.07}, {0.06, 0.09}, {0.94, 0.09}, {1, 0.07}}, 14, paint.Scale(0.95), true)
		m.SetMat(MatMetal)
		for k := 0; k < 6; k++ {
			m.LatheAxis(a.Add(v3(L*(0.15+0.14*float64(k)), 0, 0)), v3(1, 0, 0), 0.025, [][2]float64{{0, 0.097}, {1, 0.097}}, 14, hhlUGun, false)
		}
		m.SetMat(MatFlat)
		m.LatheAxis(a.Add(v3(L, 0, 0)), v3(1, 0, 0), 0.004, [][2]float64{{0, 0.05}, {1, 0.05}}, 14, xhuUBlue, true)
		m.Face(xhuUBlue, a.Add(v3(L+0.0045, -0.04, -0.01)), a.Add(v3(L+0.0045, 0.04, -0.01)), a.Add(v3(L+0.0045, 0.04, 0.01)), a.Add(v3(L+0.0045, -0.04, 0.01)))
		m.SetMat(MatMetal)
		for _, t := range []float64{0.2, 0.8} {
			m.BevelBox(W.At(a.X+L*t, y, top+0.045), 0.03, 0.07, 0.045, 0.01, hhlUGun, hhlUGunL)
		}
	}
	for i := 0; i < 2; i++ {
		p := v3(cx-s*0.18+float64(i)*s*0.2, cy+s*0.33, 0.06)
		m.SetMat(MatPaint)
		m.BevelBox(W.At(p.X, p.Y, p.Z+0.11), 0.09, 0.07, 0.11, 0.015, hhlUGun.Mix(paint, 0.4), lt)
		m.SetMat(MatGrate)
		m.Face(xhuUDark, p.Add(v3(-0.07, 0.0705, 0.04)), p.Add(v3(0.07, 0.0705, 0.04)), p.Add(v3(0.07, 0.0705, 0.17)), p.Add(v3(-0.07, 0.0705, 0.17)))
		m.SetMat(MatCeramic)
		for _, dx := range []float64{-0.045, 0.045} {
			b := p.Add(v3(dx, 0, 0.22))
			for k := 0; k < 4; k++ {
				m.LatheAxis(b.Add(v3(0, 0, float64(k)*0.03)), v3(0, 0, 1), 0.02, [][2]float64{{0, 0.022}, {0.5, 0.03}, {1, 0.018}}, 8, hexc(0xe8e4d8), true)
			}
		}
		m.SetMat(MatMetal)
		m.Tube(p.Add(v3(0, -0.07, 0.15)), v3(p.X, cy-s*0.02+hy, 0.25), 0.012, 5, hhlUGun)
	}
	if c.Age >= 1 {
		p := W.At(cx+s*0.3, cy-s*0.28, 0.06)
		m.SetMat(MatPaint)
		m.BevelBox(p.At(0, 0, 0.09), 0.12, 0.12, 0.09, 0.02, dk, paint)
		m.SetMat(MatGrate)
		m.LatheAxis(p.P(0, 0, 0.18), v3(0, 0, 1), 0.004, [][2]float64{{0, 0.095}, {1, 0.095}}, 14, hexc(0x2a2c28), true)
		m.SetMat(MatMetal)
		for k := 0; k < 4; k++ {
			a := float64(k) * math.Pi / 2
			m.BevelBox(p.At(math.Cos(a)*0.045, math.Sin(a)*0.045, 0.19).Yaw(a), 0.045, 0.012, 0.004, 0, hhlUGunL, hhlUGunL)
		}
	}
	xhuUAntenna(m, v3(cx-s*0.3, cy-s*0.2, top), 0.35+0.08*float64(c.Age))
	xhuULamp(m, v3(cx+s*0.42, cy+s*0.42, 0.06), 0.4, -2.4)
}

func xhuUSupplyPad(m *Mesh, c *SFBCtx, heavy bool) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	pc := c.PC
	xhuUSlab(m, cx, cy, s*0.47, s*0.47, 0.06, true)
	pp := v3(cx+s*0.17, cy+s*0.15, 0.06)
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(pp.X, pp.Y, pp.Z), secOctC(s*0.46, s*0.46, s*0.1), 0, 0.012, 0.004, hexc(0x4e524c), hexc(0x5a5e58))
	xhuUPadMark(m, pp.Add(v3(0, 0, 0.012)), s*0.21, 8)
	cols := []RGB{c.Main, xhuUTan, c.Main.Scale(0.85), hexc(0x7a7a6a)}
	n := 3 + c.Age
	if heavy {
		n += 3
	}
	for i := 0; i < n; i++ {
		row := i % 3
		lay := i / 3
		x := cx - s*0.3 + float64(row)*s*0.13
		y := cy - s*0.3 + float64(lay%2)*s*0.17
		z := 0.06 + float64(lay/2)*0.2
		xhuUCrate(m, v3(x, y, z), 0, s*0.055, s*0.075, 0.1, cols[(i*7)%4], pc)
	}
	for i := 0; i < 4; i++ {
		p := v3(cx+s*0.36-float64(i%2)*0.09, cy-s*0.36+float64(i/2)*0.09, 0.06)
		xhuUTank(m, p, 0.04, 0.12, []RGB{hexc(0x9a3a2a), hexc(0x4a5a3a), hexc(0x9a7a3a), hexc(0x4a4e52)}[i])
	}
	cranes := [][2]float64{{-0.08, -0.32}}
	if heavy {
		cranes = append(cranes, [2]float64{-0.36, 0.08})
	}
	for ci, q := range cranes {
		base := v3(cx+s*q[0], cy+s*q[1], 0.06)
		h := 0.95 + 0.1*float64(c.Age)
		span := s * 0.26
		ax := v3(0, 1, 0)
		if ci == 1 {
			ax = v3(1, 0, 0)
		}
		m.SetMat(MatMetal)
		for _, e := range []float64{-1, 1} {
			leg := base.Add(ax.Mul(e * span))
			for _, o := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
				p := leg.Add(v3(o[0]*0.035, o[1]*0.035, 0))
				m.Tube(p, p.Add(v3(0, 0, h)), 0.008, 4, xhuUYel)
			}
			for k := 0; k < 4; k++ {
				z0, z1 := float64(k)*h/4, float64(k+1)*h/4
				m.Tube(leg.Add(v3(-0.035, 0.035*e, z0)), leg.Add(v3(0.035, 0.035*e, z1)), 0.005, 4, xhuUYel.Scale(0.85))
				m.Tube(leg.Add(v3(0.035, -0.035, z0)), leg.Add(v3(0.035, 0.035, z1)), 0.005, 4, xhuUYel.Scale(0.85))
			}
		}
		m.SetMat(MatPaint)
		mid := base.Add(v3(0, 0, h+0.04))
		bf := Frame{mid, ax, ax.Cross(v3(0, 0, 1)).Mul(-1), v3(0, 0, 1)}
		m.BevelBox(bf, span+0.06, 0.05, 0.045, 0.01, xhuUYel, xhuUYel.Scale(1.1))
		hhlHazard(m, Frame{mid, ax, ax.Cross(v3(0, 0, 1)), v3(0, 0, 1)}, -span*0.6, span*0.6, -0.04, 0.04, 0.0505, 10)
		tr := mid.Add(ax.Mul(span * 0.2))
		m.SetMat(MatMetal)
		m.BevelBox(Frame{tr.Add(v3(0, 0, -0.07)), ax, bf.Y, v3(0, 0, 1)}, 0.05, 0.06, 0.03, 0.01, hhlUGun, hhlUGunL)
		m.Tube(tr.Add(v3(0, 0, -0.1)), tr.Add(v3(0, 0, -h*0.55)), 0.004, 4, hhlUGun)
		m.BevelBox(W.At(tr.X, tr.Y, tr.Z-h*0.57), 0.03, 0.03, 0.02, 0.006, xhuUYel, xhuUYel)
		if ci == 0 {
			xhuUCrate(m, v3(tr.X, tr.Y, tr.Z-h*0.57-0.21), 0.3, s*0.06, s*0.08, 0.09, xhuUTan, pc)
		}
		m.BevelBox(Frame{mid.Add(ax.Mul(-span - 0.02)).Add(v3(0, 0, 0.09)), ax, bf.Y, v3(0, 0, 1)}, 0.06, 0.06, 0.05, 0.012, c.Main, c.Main.Scale(1.1))
		m.SetMat(MatFlat)
		m.Face(hhlUGlass, mid.Add(ax.Mul(-span+0.042)).Add(v3(0.05, 0.04, 0.06)), mid.Add(ax.Mul(-span+0.042)).Add(v3(-0.05, 0.04, 0.06)), mid.Add(ax.Mul(-span+0.042)).Add(v3(-0.05, 0.04, 0.12)), mid.Add(ax.Mul(-span+0.042)).Add(v3(0.05, 0.04, 0.12)))
		m.GlowDot(xhuURed, mid.Add(v3(0, 0, 0.06)), 0.015)
	}
	kp := W.At(cx+s*0.38, cy+s*0.38, 0.06)
	m.SetMat(MatPaint)
	m.BevelBox(kp.At(0, 0, 0.13), 0.08, 0.08, 0.13, 0.015, c.Main, c.Main.Scale(1.1))
	m.BevelBox(kp.At(0, 0, 0.27), 0.095, 0.095, 0.015, 0.006, c.Main.Scale(0.7), c.Main.Scale(0.8))
	m.SetMat(MatFlat)
	for _, q := range [][2]float64{{1, 0}, {0, 1}} {
		n, t := v3(q[0], q[1], 0), v3(-q[1], q[0], 0)
		o := kp.O.Add(n.Mul(0.0815))
		m.Glow(hhlUAmber.Scale(0.85), o.Add(t.Mul(-0.055)).Add(v3(0, 0, 0.16)), o.Add(t.Mul(0.055)).Add(v3(0, 0, 0.16)), o.Add(t.Mul(0.055)).Add(v3(0, 0, 0.22)), o.Add(t.Mul(-0.055)).Add(v3(0, 0, 0.22)))
	}
	xhuUAntenna(m, kp.P(-0.04, -0.04, 0.285), 0.3)
	if heavy {
		fp := W.At(cx+s*0.02, cy-s*0.05, 0.06).Yaw(0.6)
		m.SetMat(MatPaint)
		m.BevelBox(fp.At(0, 0, 0.06), 0.07, 0.045, 0.04, 0.012, xhuUYel, xhuUYel.Scale(1.1))
		m.SetMat(MatMetal)
		m.Tube(fp.P(0.07, -0.03, 0.02), fp.P(0.07, -0.03, 0.2), 0.006, 4, hhlUGun)
		m.Tube(fp.P(0.07, 0.03, 0.02), fp.P(0.07, 0.03, 0.2), 0.006, 4, hhlUGun)
		m.BevelBox(fp.At(0.11, 0, 0.03), 0.04, 0.035, 0.004, 0.001, hhlUGun, hhlUGun)
		for _, q := range [][2]float64{{0.04, 1}, {-0.04, 1}, {0.04, -1}, {-0.04, -1}} {
			m.LatheAxis(fp.P(q[0], q[1]*0.05, 0.022), fp.Y.Mul(q[1]), 0.015, [][2]float64{{0, 0.022}, {1, 0.022}}, 8, hhlUTire, true)
		}
	}
}

func xhuUFoodDepot(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	xhuUSlab(m, cx, cy, s*0.46, s*0.46, 0.05, true)
	ln, wd := s*0.62, s*0.44
	hc := v3(cx+s*0.05, cy+s*0.08, 0)
	xhuUHall(m, c, hc.X, hc.Y, ln, wd, 0.55, 0.05, 2)
	fr := xhuWall(v3(hc.X+ln/2, hc.Y, 0.05), v3(0, 1, 0), v3(1, 0, 0))
	m.SetMat(MatPaint)
	m.BevelBox(fr.At(0, -0.012, 0.25), wd*0.48, 0.012, 0.25, 0.006, c.Main.Scale(0.85), c.Main)
	xhuUDoor(m, fr, wd*0.5, 0.3, c)
	xhuUWins(m, fr, -wd*0.4, -wd*0.3, 0.4, 0.05, 0.05, 1, hhlUAmber)
	hhlUEagle(m, Frame{fr.P(wd*0.32, 0.004, 0.42), fr.X, fr.Y.Mul(-1), fr.Z}, 0.07, xhuUWhite)
	for i := 0; i < 2; i++ {
		p := v3(cx-s*0.3, cy-s*0.28+float64(i)*s*0.3, 0.05)
		h := 0.85 + 0.1*float64(c.Age)
		m.SetMat(MatMetal)
		m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, 0.15}, {0.85, 0.15}, {0.93, 0.13}, {1, 0.03}}, 14, hexc(0xa8aca0), true)
		for _, t := range []float64{0.2, 0.45, 0.7} {
			m.LatheAxis(p.Add(v3(0, 0, h*t)), v3(0, 0, 1), 0.018, [][2]float64{{0, 0.155}, {1, 0.155}}, 14, hexc(0x7a7e74), false)
		}
		m.Face(c.PC, p.Add(v3(0.151, -0.05, h*0.5)), p.Add(v3(0.151, 0.05, h*0.5)), p.Add(v3(0.151, 0.05, h*0.6)), p.Add(v3(0.151, -0.05, h*0.6)))
		for k := 0; k < 8; k++ {
			z := 0.1 + float64(k)*h*0.1
			m.Tube(p.Add(v3(0.1, 0.12, z)), p.Add(v3(0.12, 0.09, z)), 0.004, 3, hhlUGun)
		}
		m.Tube(p.Add(v3(0.03, 0, h)), v3(hc.X-ln*0.2, hc.Y-wd*0.2, 0.55), 0.025, 6, hhlUSteel.Scale(0.8))
	}
	for i := 0; i < 2+c.Age; i++ {
		xhuUCrate(m, v3(cx+s*0.35, cy-s*0.3+float64(i)*0.14, 0.05), 0, 0.06, 0.055, 0.06, xhuUTan, c.PC)
	}
	xhuULamp(m, v3(cx+s*0.42, cy+s*0.42, 0.05), 0.42, -2.4)
	_ = W
}

func xhuUFarm(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	m.SetMat(MatFerro)
	for _, q := range [][4]float64{{cx, cy - s*0.47, s * 0.47, 0.025}, {cx, cy + s*0.47, s * 0.47, 0.025}} {
		m.BevelBox(W.At(q[0], q[1], 0.04), q[2], q[3], 0.04, 0.01, hhlUConc.Scale(0.9), hhlUConc)
	}
	for _, x := range []float64{cx - s*0.47, cx + s*0.47} {
		m.BevelBox(W.At(x, cy, 0.04), 0.025, s*0.47, 0.04, 0.01, hhlUConc.Scale(0.9), hhlUConc)
	}
	m.SetMat(MatGround)
	m.BevelBox(W.At(cx, cy, 0.02), s*0.45, s*0.45, 0.02, 0.005, hexc(0x5a4632), hexc(0x6a5238))
	nr := 7
	crop := []RGB{hexc(0x6a8a3a), hexc(0x8a9a40), hexc(0xb0a050)}[min(2, c.Age)]
	for i := 0; i < nr; i++ {
		y := cy - s*0.4 + float64(i)*s*0.8/float64(nr-1)
		m.SetMat(MatGround)
		m.Extrude(Frame{v3(cx, y, 0.04), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.07, 0}, {0.07, 0}, {0.035, 0.05}, {-0.035, 0.05}}, -s*0.42, s*0.42, 0.004, hexc(0x4a3828), hexc(0x5a4430))
		m.SetMat(MatLeaf)
		for k := 0; k < 9; k++ {
			x := cx - s*0.4 + float64(k)*s*0.1
			m.LatheAxis(v3(x, y, 0.08), v3(0, 0, 1), 0.07+0.02*float64(c.Age), [][2]float64{{0, 0.02}, {0.5, 0.045}, {1, 0.012}}, 6, crop.Scale(0.9+0.15*hhlNoise(float64(k), float64(i), 3)), true)
		}
		if i < nr-1 {
			m.SetMat(MatMetal)
			yy := y + s*0.4/float64(nr-1)
			m.Tube(v3(cx-s*0.43, yy, 0.05), v3(cx+s*0.43, yy, 0.05), 0.008, 5, hhlUSteel.Scale(0.8))
			for k := 0; k < 4; k++ {
				p := v3(cx-s*0.3+float64(k)*s*0.2, yy, 0.05)
				m.Tube(p, p.Add(v3(0, 0, 0.06)), 0.005, 4, hhlUGun)
				m.SetMat(MatFlat)
				m.GlowDot(hexc(0x8ad0ff), p.Add(v3(0, 0, 0.07)), 0.01)
				m.SetMat(MatMetal)
			}
		}
	}
	m.SetMat(MatMetal)
	for _, x := range []float64{cx - s*0.46, cx + s*0.46} {
		m.BevelBox(W.At(x, cy, 0.09), 0.012, s*0.46, 0.012, 0.004, hhlUGun, hhlUGunL)
	}
	hy := cy + s*0.1 - 0.1*float64(c.Age)
	for _, x := range []float64{cx - s*0.46, cx + s*0.46} {
		m.SetMat(MatPaint)
		m.BevelBox(W.At(x, hy, 0.2), 0.03, 0.07, 0.11, 0.01, xhuUYel, xhuUYel.Scale(1.1))
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			m.LatheAxis(v3(x-0.025, hy+d*0.05, 0.11), v3(1, 0, 0), 0.05, [][2]float64{{0, 0.022}, {1, 0.022}}, 8, hhlUGun, true)
		}
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cx, hy, 0.33), s*0.47, 0.06, 0.035, 0.01, xhuUYel, xhuUYel.Scale(1.1))
	hhlHazard(m, Frame{v3(cx, hy+0.06, 0), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, -s*0.4, s*0.4, 0.3, 0.36, 0.0015, 16)
	m.BevelBox(W.At(cx+s*0.05, hy, 0.25), 0.12, 0.08, 0.06, 0.015, c.Main, c.Main.Scale(1.1))
	m.SetMat(MatFlat)
	m.Glow(hhlUAmber, v3(cx-0.05+s*0.05, hy+0.081, 0.24), v3(cx+0.05+s*0.05, hy+0.081, 0.24), v3(cx+0.05+s*0.05, hy+0.081, 0.28), v3(cx-0.05+s*0.05, hy+0.081, 0.28))
	m.SetMat(MatMetal)
	for k := 0; k < 5; k++ {
		x := cx - s*0.3 + float64(k)*s*0.15
		m.Tube(v3(x, hy, 0.3), v3(x, hy, 0.13), 0.008, 4, hhlUGun)
	}
	bp := W.At(cx-s*0.36, cy-s*0.36, 0.04)
	m.SetMat(MatPaint)
	m.BevelBox(bp.At(0, 0, 0.12), 0.1, 0.1, 0.12, 0.015, c.Main, c.Main.Scale(1.1))
	xhuUWins(m, xhuWall(bp.P(0.1, 0, 0), v3(0, 1, 0), v3(1, 0, 0)), -0.06, 0.06, 0.15, 0.04, 0.04, 2, hhlUAmber)
	xhuUTank(m, v3(cx-s*0.36, cy-s*0.12, 0.04), 0.08, 0.3, hexc(0x8a9a9a))
	m.SetMat(MatFlat)
	m.Face(c.PC, v3(cx-s*0.36+0.081, cy-s*0.12-0.03, 0.2), v3(cx-s*0.36+0.081, cy-s*0.12+0.03, 0.2), v3(cx-s*0.36+0.081, cy-s*0.12+0.03, 0.26), v3(cx-s*0.36+0.081, cy-s*0.12-0.03, 0.26))
}

func xhuUDock(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	dz := 0.14
	m.SetMat(MatFerro)
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			x, y := cx-s*0.4+float64(i)*s*0.8/3, cy-s*0.4+float64(j)*s*0.8/3
			m.LatheAxis(v3(x, y, -0.15), v3(0, 0, 1), dz+0.15, [][2]float64{{0, 0.05}, {1, 0.05}}, 8, hhlUConc.Scale(0.8), false)
		}
	}
	m.BevelBox(W.At(cx, cy, dz-0.03), s*0.46, s*0.46, 0.035, 0.012, hhlUConc.Scale(0.9), hhlUConc)
	hhlHazard(m, Frame{v3(cx+s*0.46, cy, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, -s*0.42, s*0.42, dz-0.055, dz-0.01, 0.0015, 14)
	hc := v3(cx-s*0.12, cy-s*0.05, 0)
	ln, wd := s*0.52, s*0.6
	xhuUHall(m, c, hc.X, hc.Y, ln, wd, 0.6+0.06*float64(c.Age), dz, 0)
	fr := xhuWall(v3(hc.X+ln/2, hc.Y, dz), v3(0, 1, 0), v3(1, 0, 0))
	xhuUDoor(m, fr, wd*0.62, 0.42, c)
	hhlUEagle(m, Frame{fr.P(0, 0.004, 0.6), fr.X, fr.Y.Mul(-1), fr.Z}, 0.1, xhuUWhite)
	sfr := xhuWall(v3(hc.X, hc.Y+wd/2, dz), v3(-1, 0, 0), v3(0, 1, 0))
	xhuUWins(m, sfr, -ln*0.4, ln*0.4, 0.4, 0.06, 0.05, 4, hhlUAmber)
	kp := v3(cx+s*0.34, cy-s*0.32, dz)
	m.SetMat(MatPaint)
	m.LatheAxis(kp, v3(0, 0, 1), 0.08, [][2]float64{{0, 0.11}, {1, 0.1}}, 12, xhuUYel.Scale(0.8), true)
	kf := W.At(kp.X, kp.Y, kp.Z+0.08).Yaw(2.3)
	m.BevelBox(kf.At(-0.02, 0, 0.08), 0.08, 0.07, 0.08, 0.015, xhuUYel, xhuUYel.Scale(1.1))
	m.SetMat(MatFlat)
	m.Face(hhlUGlass, kf.P(0.061, -0.05, 0.08), kf.P(0.061, 0.05, 0.08), kf.P(0.061, 0.05, 0.14), kf.P(0.061, -0.05, 0.14))
	m.SetMat(MatPaint)
	boom := FrameAlong(kf.P(0.02, 0, 0.12), kf.P(0.6, 0, 0.75), v3(0, 0, 1))
	m.BevelBox(boom.At(0.4, 0, 0), 0.42, 0.03, 0.03, 0.008, xhuUYel, xhuUYel.Scale(1.1))
	hhlHazard(m, Frame{boom.P(0.4, 0, 0), boom.X, boom.Y, boom.Z}, -0.3, 0.3, -0.02, 0.02, 0.0305, 10)
	tip := boom.P(0.8, 0, 0)
	m.SetMat(MatMetal)
	m.Tube(tip, tip.Add(v3(0, 0, -0.45)), 0.004, 4, hhlUGun)
	m.BevelBox(W.At(tip.X, tip.Y, tip.Z-0.47), 0.025, 0.025, 0.02, 0.006, xhuUYel, xhuUYel)
	for i := 0; i < 4; i++ {
		p := v3(cx+s*0.43, cy-s*0.15+float64(i)*s*0.15, dz)
		m.SetMat(MatMetal)
		m.LatheAxis(p, v3(0, 0, 1), 0.06, [][2]float64{{0, 0.025}, {0.6, 0.018}, {0.8, 0.03}, {1, 0.03}}, 8, hhlUGun, true)
	}
	for _, q := range [][2]float64{{0.55, -0.4}, {0.55, 0.42}} {
		p := v3(cx+s*q[0], cy+s*q[1], -0.02)
		m.SetMat(MatPaint)
		m.LatheAxis(p, v3(0, 0, 1), 0.14, [][2]float64{{0, 0.06}, {0.3, 0.05}, {0.5, 0.02}, {1, 0.015}}, 10, hexc(0xc04020), true)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xfff0a0), p.Add(v3(0, 0, 0.16)), 0.02)
	}
	xhuUTank(m, v3(cx-s*0.36, cy+s*0.36, dz), 0.08, 0.28, hexc(0x8a8f72))
	xhuUTank(m, v3(cx-s*0.18, cy+s*0.38, dz), 0.06, 0.2, hexc(0x9a7a3a))
	for i := 0; i < 2+c.Age; i++ {
		xhuUCrate(m, v3(cx+s*0.2, cy+s*0.3-float64(i%2)*0.13, dz+float64(i/2)*0.12), 0, 0.06, 0.055, 0.06, c.Main, c.PC)
	}
	xhuUAntenna(m, v3(hc.X-ln*0.35, hc.Y-wd*0.3, dz+0.62+0.06*float64(c.Age)+0.07), 0.35)
}

func xhuUGarage(m *Mesh, c *SFBCtx, heavy bool) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	xhuUSlab(m, cx, cy, s*0.47, s*0.47, 0.06, true)
	ln, wd, h := s*0.6, s*0.5, 0.62+0.05*age
	hc := v3(cx-s*0.12, cy-s*0.12, 0)
	if heavy {
		ln, wd, h = s*0.66, s*0.56, 0.78+0.06*age
		hc = v3(cx-s*0.1, cy-s*0.1, 0)
	}
	top := xhuUHall(m, c, hc.X, hc.Y, ln, wd, h, 0.06, 1)
	fr := xhuWall(v3(hc.X+ln/2, hc.Y, 0.06), v3(0, 1, 0), v3(1, 0, 0))
	if heavy {
		for _, d := range []float64{-1, 1} {
			xhuUDoor(m, fr.At(d*wd*0.23, 0, 0), wd*0.36, h*0.66, c)
		}
	} else {
		xhuUDoor(m, fr, wd*0.66, h*0.62, c)
	}
	hhlUEagle(m, Frame{fr.P(0, 0.004, h*0.86), fr.X, fr.Y.Mul(-1), fr.Z}, 0.11, xhuUWhite)
	m.Face(c.PC, fr.P(-wd*0.45, 0.004, h*0.78), fr.P(-wd*0.2, 0.004, h*0.78), fr.P(-wd*0.2, 0.004, h*0.83), fr.P(-wd*0.45, 0.004, h*0.83))
	m.Face(c.PC, fr.P(wd*0.2, 0.004, h*0.78), fr.P(wd*0.45, 0.004, h*0.78), fr.P(wd*0.45, 0.004, h*0.83), fr.P(wd*0.2, 0.004, h*0.83))
	k := 0.06
	sfr := Frame{v3(hc.X, hc.Y+wd/2-k*h*0.6, 0.06), v3(-1, 0, 0), v3(0, 1, k).Norm(), v3(0, -k, 1).Norm()}
	xhuUWins(m, sfr, -ln*0.42, ln*0.42, h*0.62, 0.07, 0.05, 5, hhlUAmber)
	for i := 0; i < 2+c.Age/2; i++ {
		xhuUVent(m, v3(hc.X-ln*0.3+float64(i)*ln*0.25, hc.Y-wd*0.15, top+0.018), 0.07, c)
	}
	xhuUAntenna(m, v3(hc.X-ln*0.38, hc.Y+wd*0.3, top+0.018), 0.4+0.08*age)
	bay := v3(cx+s*0.22, cy+s*0.3, 0.06)
	bw := s * 0.2
	if heavy {
		bay = v3(cx+s*0.28, cy+s*0.33, 0.06)
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(bay.X, bay.Y, bay.Z+0.004), bw, s*0.13, 0.006, 0.002, hexc(0x4e524c), hexc(0x55595a))
	hhlHazard(m, Frame{bay.Add(v3(0, 0, 0.0105)), v3(1, 0, 0), v3(0, 0, -1), v3(0, 1, 0)}, -bw, bw, -s*0.13, -s*0.1, 0, 12)
	gh := 0.55 + 0.05*age
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		for _, e := range []float64{-1, 1} {
			p := bay.Add(v3(d*bw*0.9, e*s*0.11, 0))
			m.BevelBox(W.At(p.X, p.Y, p.Z+gh/2), 0.02, 0.02, gh/2, 0.006, xhuUYel, xhuUYel)
		}
		m.BevelBox(W.At(bay.X+d*bw*0.9, bay.Y, bay.Z+gh), 0.022, s*0.12, 0.022, 0.006, xhuUYel, xhuUYel)
	}
	m.BevelBox(W.At(bay.X, bay.Y, bay.Z+gh+0.03), bw*0.95, 0.03, 0.022, 0.006, xhuUYel.Scale(0.9), xhuUYel)
	m.Tube(v3(bay.X, bay.Y, bay.Z+gh), v3(bay.X, bay.Y, bay.Z+gh*0.55), 0.004, 4, hhlUGun)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(bay.X, bay.Y, bay.Z+gh*0.45), 0.09, 0.06, 0.06, 0.015, hhlUGun, hhlUGunL)
	m.SetMat(MatMetal)
	m.LatheAxis(v3(bay.X+0.09, bay.Y, bay.Z+gh*0.45), v3(1, 0, 0), 0.04, [][2]float64{{0, 0.035}, {1, 0.03}}, 8, hhlUSteel, true)
	for i := 0; i < 2; i++ {
		xhuUCrate(m, v3(bay.X-bw-0.08, bay.Y-0.06+float64(i)*0.12, 0.06), 0, 0.05, 0.05, 0.05, hexc(0x9a3a2a).Mix(c.Main, float64(i)*0.6), c.PC)
	}
	xhuUTank(m, v3(cx+s*0.42, cy-s*0.42, 0.06), 0.04, 0.12, hexc(0x9a3a2a))
	xhuUTank(m, v3(cx+s*0.42, cy-s*0.33, 0.06), 0.04, 0.12, hexc(0x4a5a3a))
	if heavy {
		gx := hc.X + ln/2 + s*0.1
		gh2 := h + 0.3 + 0.05*age
		m.SetMat(MatMetal)
		for _, e := range []float64{-1, 1} {
			p := v3(gx, cy+e*s*0.42, 0.06)
			for _, o := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
				q := p.Add(v3(o[0]*0.04, o[1]*0.04, 0))
				m.Tube(q, q.Add(v3(0, 0, gh2)), 0.009, 4, xhuUYel)
			}
			for kk := 0; kk < 5; kk++ {
				z0, z1 := float64(kk)*gh2/5, float64(kk+1)*gh2/5
				m.Tube(p.Add(v3(0.04, -0.04, z0)), p.Add(v3(0.04, 0.04, z1)), 0.005, 4, xhuUYel.Scale(0.85))
			}
		}
		m.SetMat(MatPaint)
		m.BevelBox(W.At(gx, cy, 0.06+gh2+0.05), 0.06, s*0.45, 0.05, 0.012, xhuUYel, xhuUYel.Scale(1.1))
		hhlHazard(m, Frame{v3(gx+0.061, cy, 0.06+gh2+0.05), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, -s*0.35, s*0.35, -0.035, 0.035, 0, 18)
		m.SetMat(MatMetal)
		m.BevelBox(W.At(gx, cy-s*0.1, 0.06+gh2-0.02), 0.07, 0.07, 0.04, 0.01, hhlUGun, hhlUGunL)
		m.Tube(v3(gx, cy-s*0.1, 0.06+gh2-0.06), v3(gx, cy-s*0.1, 0.35), 0.005, 4, hhlUGun)
		m.SetMat(MatPaint)
		m.BevelBox(W.At(gx, cy-s*0.1, 0.3), 0.12, 0.08, 0.012, 0.004, c.Main, c.Main.Scale(1.1))
		for i := 0; i < 4; i++ {
			m.BevelBox(W.At(cx+s*0.32, cy-s*0.3, 0.07+float64(i)*0.025).Yaw(0.1*float64(i)), 0.13, 0.09, 0.011, 0.004, c.Main.Scale(0.9+0.05*float64(i%2)), c.Main.Scale(1.05))
		}
	}
	xhuULamp(m, v3(cx+s*0.45, cy+s*0.08, 0.06), 0.5, math.Pi*0.85)
}

func xhuUAirPad(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	paint, dk, lt := c.Main, c.Main.Scale(0.72), c.Main.Scale(1.12)
	xhuUSlab(m, cx, cy, s*0.47, s*0.47, 0.05, false)
	pc0 := v3(cx+s*0.08, cy+s*0.08, 0)
	pw := s * 0.66
	pz := 0.28 + 0.03*age
	m.SetMat(MatPaint)
	up := W.At(pc0.X, pc0.Y, 0.05).Pitch(math.Pi / 2)
	m.LoftF(up, []float64{0, pz - 0.1}, [][][2]float64{secOctC(pw*0.8, pw*0.8, pw*0.2), secOctC(pw*0.72, pw*0.72, pw*0.18)}, dk, false)
	m.ExtrudeZ(W.At(pc0.X, pc0.Y, pz-0.06), secOctC(pw, pw, pw*0.22), 0, 0.07, 0.02, paint, hexc(0x55594f))
	for k := 0; k < 8; k++ {
		a := float64(k)/8*2*math.Pi + math.Pi/8
		d := v3(math.Cos(a), math.Sin(a), 0)
		b := pc0.Add(d.Mul(pw * 0.36)).Add(v3(0, 0, 0.05))
		m.BevelBox(Frame{lerp3(b, pc0.Add(d.Mul(pw*0.47)).Add(v3(0, 0, pz-0.07)), 0.5), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}.Pitch(-0.7), 0.1, 0.02, 0.02, 0.006, dk, paint)
	}
	xhuUPadMark(m, pc0.Add(v3(0, 0, pz+0.011)), pw*0.4, 12)
	for _, q := range [][2]float64{{1, 0}, {0, 1}} {
		n := v3(q[0], q[1], 0)
		t := v3(-q[1], q[0], 0)
		o := pc0.Add(n.Mul(pw/2 + 0.0015))
		hhlHazard(m, Frame{o, t, n, v3(0, 0, 1)}, -pw*0.28, pw*0.28, pz-0.05, pz, 0, 12)
	}
	tp := v3(cx-s*0.33, cy-s*0.33, 0.05)
	th := 0.95 + 0.15*age
	m.SetMat(MatPaint)
	m.LoftF(W.At(tp.X, tp.Y, tp.Z).Pitch(math.Pi/2), []float64{0, th * 0.15, th}, [][][2]float64{secOctC(0.34, 0.34, 0.08), secOctC(0.26, 0.26, 0.06), secOctC(0.2, 0.2, 0.05)}, paint, false)
	for k := 0; k < 4; k++ {
		m.Groove(v3(tp.X+0.105, tp.Y-0.06, tp.Z+th*0.2+float64(k)*th*0.18), v3(tp.X+0.105, tp.Y+0.06, tp.Z+th*0.2+float64(k)*th*0.18), v3(1, 0, 0), 0.008, dk)
	}
	cab := W.At(tp.X, tp.Y, tp.Z+th)
	cw := 0.4
	m.LoftF(cab.Pitch(math.Pi/2), []float64{0, 0.06, 0.06, 0.2, 0.2, 0.25}, [][][2]float64{secOctC(0.22, 0.22, 0.05), secOctC(cw*0.9, cw*0.9, cw*0.2), secOctC(cw*0.9, cw*0.9, cw*0.2), secOctC(cw, cw, cw*0.22), secOctC(cw*1.04, cw*1.04, cw*0.23), secOctC(cw*0.7, cw*0.7, cw*0.16)}, paint, true)
	g0, g1 := secOctC(cw*0.92, cw*0.92, cw*0.205), secOctC(cw*1.0, cw*1.0, cw*0.22)
	m.SetMat(MatGlass)
	for j := range g0 {
		k := (j + 1) % len(g0)
		m.Face(hhlUGlass.Scale(1.3), cab.P(g0[j][1], g0[j][0], 0.075), cab.P(g0[k][1], g0[k][0], 0.075), cab.P(g1[k][1], g1[k][0], 0.185), cab.P(g1[j][1], g1[j][0], 0.185))
	}
	m.SetMat(MatFlat)
	m.GlowDot(hhlUAmber, cab.P(cw*0.48, cw*0.1, 0.12), 0.02)
	xhuUDish(m, cab.P(-0.08, 0.08, 0.25), 0.1, 0.12, v3(0.6, 0.5, 0.6))
	xhuUAntenna(m, cab.P(0.06, -0.08, 0.25), 0.35+0.08*age)
	xhuUHall(m, c, cx-s*0.3, cy+s*0.3, s*0.3, s*0.24, 0.32, 0.05, 2)
	m.SetMat(MatFlat)
	hf := xhuWall(v3(cx-s*0.15, cy+s*0.3, 0.05), v3(0, 1, 0), v3(1, 0, 0))
	m.Face(xhuUDark, hf.P(-s*0.08, 0.002, 0), hf.P(s*0.08, 0.002, 0), hf.P(s*0.08, 0.002, 0.2), hf.P(-s*0.08, 0.002, 0.2))
	tk := W.At(cx+s*0.38, cy-s*0.32, 0.05).Yaw(math.Pi / 2)
	m.SetMat(MatPaint)
	m.BevelBox(tk.At(0.09, 0, 0.06), 0.04, 0.05, 0.04, 0.01, paint, lt)
	m.SetMat(MatMetal)
	m.LatheAxis(tk.P(-0.12, 0, 0.07), tk.X, 0.16, [][2]float64{{0, 0.035}, {0.1, 0.045}, {0.9, 0.045}, {1, 0.035}}, 10, hexc(0x9a7a3a), true)
	for _, q := range [][2]float64{{0.09, 1}, {-0.07, 1}, {0.09, -1}, {-0.07, -1}} {
		m.LatheAxis(tk.P(q[0], q[1]*0.04, 0.02), tk.Y.Mul(q[1]), 0.015, [][2]float64{{0, 0.022}, {1, 0.022}}, 8, hhlUTire, true)
	}
	wp := v3(cx+s*0.44, cy+s*0.44, 0.05)
	m.Tube(wp, wp.Add(v3(0, 0, 0.5)), 0.007, 4, hhlUGun)
	m.SetMat(MatCloth)
	m.LatheAxis(wp.Add(v3(0, 0, 0.47)), v3(-0.7, -0.6, -0.2).Norm(), 0.14, [][2]float64{{0, 0.03}, {1, 0.015}}, 8, hexc(0xe07020), false)
	m.SetMat(MatPaint)
	_ = lt
}

func xhuUReactor(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	paint, dk := c.Main, c.Main.Scale(0.72)
	ct := v3(cx, cy, 0)
	xhuUOct(m, ct, s*0.92, 0.07)
	xhuUOct(m, ct.Add(v3(0, 0, 0.07)), s*0.62, 0.08)
	hhlHazard(m, Frame{v3(cx+s*0.31, cy, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, -s*0.12, s*0.12, 0.08, 0.14, 0.0015, 8)
	R := s * 0.2
	H := 1.25 + 0.2*age
	b := ct.Add(v3(0, 0, 0.15))
	m.SetMat(MatPaint)
	m.LatheAxis(b, v3(0, 0, 1), H, [][2]float64{{0, R * 1.15}, {0.08, R * 1.1}, {0.12, R}, {0.88, R}, {0.93, R * 1.05}, {1, R * 0.95}}, 16, paint, false)
	m.LatheAxis(b.Add(v3(0, 0, H)), v3(0, 0, 1), R*0.55, [][2]float64{{0, R * 0.95}, {0.5, R * 0.75}, {1, R * 0.3}}, 16, dk, true)
	m.SetMat(MatMetal)
	for k := 0; k < 12; k++ {
		a := float64(k) / 12 * 2 * math.Pi
		d := v3(math.Cos(a), math.Sin(a), 0)
		m.BevelBox(Frame{b.Add(d.Mul(R + 0.012)).Add(v3(0, 0, H*0.5)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}, 0.014, 0.02, H*0.36, 0.006, hhlUGun, hhlUGunL)
	}
	m.SetMat(MatFlat)
	for i, t := range []float64{0.22, 0.5, 0.78} {
		if i == 1 && c.Age == 0 {
			continue
		}
		z := b.Z + H*t
		for k := 0; k < 16; k++ {
			a0, a1 := float64(k)/16*2*math.Pi, float64(k+1)/16*2*math.Pi
			r := R + 0.03
			m.Glow(xhuUBlue, v3(cx+math.Cos(a0)*r, cy+math.Sin(a0)*r, z-0.025), v3(cx+math.Cos(a1)*r, cy+math.Sin(a1)*r, z-0.025), v3(cx+math.Cos(a1)*r, cy+math.Sin(a1)*r, z+0.025), v3(cx+math.Cos(a0)*r, cy+math.Sin(a0)*r, z+0.025))
		}
	}
	m.GlowDot(xhuUBlue, b.Add(v3(0, 0, H+R*0.55)), 0.04)
	m.SetMat(MatPaint)
	m.LatheAxis(b.Add(v3(0, 0, H*0.92)), v3(0, 0, 1), 0.05, [][2]float64{{0, R*1.05 + 0.002}, {1, R*1.05 + 0.002}}, 16, c.PC, false)
	for k := 0; k < 4; k++ {
		a := float64(k)/4*2*math.Pi + math.Pi/4
		d := v3(math.Cos(a), math.Sin(a), 0)
		hb := ct.Add(d.Mul(s * 0.38))
		m.SetMat(MatPaint)
		m.BevelBox(Frame{hb.Add(v3(0, 0, 0.14)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}, 0.08, 0.09, 0.07, 0.015, dk, paint)
		m.SetMat(MatMetal)
		pts := []V3{b.Add(d.Mul(R + 0.03)).Add(v3(0, 0, H*0.35)), b.Add(d.Mul(R + 0.12)).Add(v3(0, 0, H*0.3)), hb.Add(d.Mul(-0.06)).Add(v3(0, 0, 0.3)), hb.Add(v3(0, 0, 0.21))}
		m.TubePath(Spline(pts, 4), 0.028, 0.028, 8, hhlUSteel.Scale(0.85))
		m.SetMat(MatGrate)
		m.Face(xhuUDark, hb.Add(d.Mul(0.081)).Add(v3(-d.Y*0.06, d.X*0.06, 0.09)), hb.Add(d.Mul(0.081)).Add(v3(d.Y*0.06, -d.X*0.06, 0.09)), hb.Add(d.Mul(0.081)).Add(v3(d.Y*0.06, -d.X*0.06, 0.19)), hb.Add(d.Mul(0.081)).Add(v3(-d.Y*0.06, d.X*0.06, 0.19)))
	}
	if c.Age >= 2 {
		for _, q := range [][2]float64{{-0.36, 0.1}, {0.1, -0.36}} {
			p := v3(cx+s*q[0], cy+s*q[1], 0.07)
			m.SetMat(MatFerro)
			m.LatheAxis(p, v3(0, 0, 1), 0.55, [][2]float64{{0, 0.16}, {0.6, 0.11}, {1, 0.13}}, 14, hhlUConc, false)
			m.SetMat(MatFlat)
			m.LatheAxis(p.Add(v3(0, 0, 0.5)), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.12}, {1, 0.12}}, 14, xhuUDark, true)
		}
	}
	kp := W.At(cx+s*0.36, cy+s*0.36, 0.07)
	m.SetMat(MatPaint)
	m.BevelBox(kp.At(0, 0, 0.12), 0.09, 0.09, 0.12, 0.015, paint, paint.Scale(1.1))
	xhuUWins(m, xhuWall(kp.P(0.09, 0, 0), v3(0, 1, 0), v3(1, 0, 0)), -0.06, 0.06, 0.16, 0.04, 0.04, 2, xhuUBlue)
	xhuUWins(m, xhuWall(kp.P(0, 0.09, 0), v3(-1, 0, 0), v3(0, 1, 0)), -0.06, 0.06, 0.16, 0.04, 0.04, 2, xhuUBlue)
	xhuUAntenna(m, kp.P(0, 0, 0.24), 0.3)
	_ = W
}

func xhuUFieldArmory(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	xhuUSlab(m, cx, cy, s*0.47, s*0.47, 0.06, true)
	ln, wd, h := s*0.56, s*0.5, 0.6+0.05*age
	hc := v3(cx-s*0.14, cy-s*0.12, 0)
	top := xhuUHall(m, c, hc.X, hc.Y, ln, wd, h, 0.06, 1)
	fr := xhuWall(v3(hc.X+ln/2, hc.Y, 0.06), v3(0, 1, 0), v3(1, 0, 0))
	xhuUDoor(m, fr, wd*0.55, h*0.6, c)
	hhlUEagle(m, Frame{fr.P(0, 0.004, h*0.83), fr.X, fr.Y.Mul(-1), fr.Z}, 0.1, xhuUWhite)
	sfr := xhuWall(v3(hc.X, hc.Y+wd/2-0.02, 0.06), v3(-1, 0, 0), v3(0, 1, 0.06))
	xhuUWins(m, sfr, -ln*0.4, ln*0.4, h*0.65, 0.06, 0.04, 4, hhlUAmber)
	xhuUDish(m, v3(hc.X-ln*0.15, hc.Y-wd*0.1, top+0.018), 0.15, 0.22, v3(0.5, 0.6, 0.65))
	xhuUAntenna(m, v3(hc.X-ln*0.4, hc.Y+wd*0.35, top+0.018), 0.45+0.08*age)
	cw := v3(cx+s*0.25, cy+s*0.27, 0.06)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cw.X, cw.Y, cw.Z+0.004), s*0.2, s*0.17, 0.006, 0.002, hexc(0x4e524c), hexc(0x55595a))
	hhlHazard(m, Frame{cw.Add(v3(s*0.2+0.001, 0, 0)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, -s*0.17, s*0.17, 0, 0.012, 0, 10)
	nr := 1 + min(c.Age, 2)
	for i := 0; i < nr; i++ {
		y := cw.Y - s*0.1 + float64(i)*s*0.1
		m.SetMat(MatMetal)
		for _, dx := range []float64{-0.12, 0.12} {
			m.BevelBox(W.At(cw.X+dx, y, cw.Z+0.06), 0.012, 0.05, 0.06, 0.004, hhlUGun, hhlUGunL)
		}
		for k := 0; k < 3; k++ {
			p := v3(cw.X-0.17, y-0.035+float64(k)*0.035, cw.Z+0.14)
			m.LatheAxis(p, v3(1, 0, 0), 0.32, [][2]float64{{0, 0.014}, {0.8, 0.016}, {0.92, 0.014}, {1, 0.002}}, 8, hexc(0xd8d8cc), true)
			m.SetMat(MatPaint)
			m.LatheAxis(p.Add(v3(0.22, 0, 0)), v3(1, 0, 0), 0.03, [][2]float64{{0, 0.0165}, {1, 0.0165}}, 8, xhuUYel, false)
			m.SetMat(MatMetal)
		}
	}
	for i := 0; i < 3; i++ {
		p := v3(cx+s*0.42, cy-s*0.05-float64(i)*0.1, 0.1)
		m.SetMat(MatMetal)
		m.LatheAxis(p.Add(v3(-0.12, 0, 0)), v3(1, 0, 0), 0.24, [][2]float64{{0, 0.01}, {0.15, 0.035}, {0.7, 0.04}, {1, 0.02}}, 10, hhlUOliveD, true)
		m.SetMat(MatPaint)
		m.BevelBox(W.At(p.X-0.13, p.Y, p.Z), 0.015, 0.035, 0.035, 0.002, hhlUOliveD, hhlUOliveD)
		m.BevelBox(W.At(p.X, p.Y, 0.07), 0.02, 0.035, 0.012, 0.004, hhlUGun, hhlUGun)
	}
	for i := 0; i < 3+c.Age; i++ {
		xhuUCrate(m, v3(cx-s*0.4+float64(i%3)*0.13, cy+s*0.38, 0.06+float64(i/3)*0.1), 0, 0.055, 0.045, 0.05, hhlUOliveD, c.PC)
	}
	xhuULamp(m, v3(cx+s*0.45, cy-s*0.25, 0.06), 0.5, math.Pi*0.8)
}

func xhuUShuttle(m *Mesh, p V3, yaw, L float64, pc RGB) {
	f := xhuW().At(p.X, p.Y, p.Z).Yaw(yaw)
	exu, gy, or := hexc(0xc8c8c0), hexc(0x8a8c88), hexc(0xd0702a)
	m.SetMat(MatPaint)
	xs := []float64{-0.5 * L, -0.35 * L, 0.2 * L, 0.38 * L, 0.5 * L}
	secs := [][][2]float64{hhlSecOct(0.22*L, 0.16*L, 0.04*L, 0.2*L), hhlSecOct(0.26*L, 0.2*L, 0.05*L, 0.2*L), hhlSecOct(0.26*L, 0.2*L, 0.05*L, 0.2*L), hhlSecOct(0.2*L, 0.15*L, 0.05*L, 0.19*L), hhlSecOct(0.08*L, 0.06*L, 0.02*L, 0.17*L)}
	hhlLoftC(m, f, xs, secs, func(i, j int) RGB {
		if i == 3 && j >= 3 && j <= 5 {
			return hhlUGlass
		}
		if j == 0 || j == 1 {
			return gy
		}
		return exu
	}, true)
	m.Face(or, f.P(-0.3*L, 0.1305*L, 0.2*L), f.P(0.2*L, 0.1305*L, 0.2*L), f.P(0.2*L, 0.1305*L, 0.23*L), f.P(-0.3*L, 0.1305*L, 0.23*L))
	m.Face(pc, f.P(-0.3*L, 0.1305*L, 0.15*L), f.P(-0.1*L, 0.1305*L, 0.15*L), f.P(-0.1*L, 0.1305*L, 0.18*L), f.P(-0.3*L, 0.1305*L, 0.18*L))
	for _, d := range []float64{-1, 1} {
		m.BevelBox(f.At(-0.1*L, d*0.2*L, 0.16*L), 0.14*L, 0.08*L, 0.015*L, 0.006*L, gy, exu)
		m.SetMat(MatMetal)
		e := f.P(-0.28*L, d*0.24*L, 0.17*L)
		m.LatheAxis(e, f.X.Mul(-1), 0.24*L, [][2]float64{{0, 0.05 * L}, {0.15, 0.06 * L}, {1, 0.05 * L}}, 12, gy, true)
		m.SetMat(MatFlat)
		m.LatheAxis(e.Add(f.X.Mul(-0.24*L)), f.X.Mul(-1), 0.002, [][2]float64{{0, 0.035 * L}, {1, 0.035 * L}}, 12, hexc(0x203040), true)
		m.SetMat(MatPaint)
		m.BevelBox(f.At(-0.05*L, d*0.08*L, 0.04*L), 0.03*L, 0.01*L, 0.05*L, 0.004*L, gy, gy)
	}
	m.Extrude(Frame{f.P(-0.42*L, 0, 0.28*L), f.X, f.Y, f.Z}, [][2]float64{{0.1 * L, 0}, {-0.08 * L, 0}, {-0.12 * L, 0.16 * L}, {-0.04 * L, 0.16 * L}}, -0.01*L, 0.01*L, 0.004*L, exu, exu)
	m.Face(or, f.P(-0.12*L-0.42*L, 0.0105*L, 0.44*L), f.P(-0.04*L-0.42*L, 0.0105*L, 0.44*L), f.P(-0.06*L-0.42*L, 0.0105*L, 0.4*L), f.P(-0.13*L-0.42*L, 0.0105*L, 0.4*L))
}

func xhuUSpaceport(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	xhuUSlab(m, cx, cy, s*0.47, s*0.47, 0.06, true)
	pp := v3(cx+s*0.15, cy+s*0.12, 0.06)
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(pp.X, pp.Y, pp.Z), secOctC(s*0.5, s*0.5, s*0.12), 0, 0.012, 0.004, hexc(0x4e524c), hexc(0x5a5e58))
	xhuUPadMark(m, pp.Add(v3(0, 0, 0.012)), s*0.23, 10)
	xhuUShuttle(m, pp.Add(v3(0, 0, 0.012)), 0.6, s*0.42, c.PC)
	tc := v3(cx-s*0.22, cy-s*0.12, 0)
	ln, wd := s*0.36, s*0.4
	top := xhuUHall(m, c, tc.X, tc.Y, ln, wd, 0.55+0.05*age, 0.06, 1)
	fr := xhuWall(v3(tc.X+ln/2, tc.Y, 0.06), v3(0, 1, 0), v3(1, 0, 0))
	xhuUWins(m, fr, -wd*0.4, wd*0.4, 0.38, 0.09, 0.12, 4, hexc(0x9ad0e0))
	xhuUWins(m, fr, -wd*0.4, wd*0.4, 0.13, 0.09, 0.08, 4, hhlUAmber)
	sfr := xhuWall(v3(tc.X, tc.Y+wd/2-0.02, 0.06), v3(-1, 0, 0), v3(0, 1, 0.06))
	xhuUWins(m, sfr, -ln*0.4, ln*0.4, 0.38, 0.09, 0.12, 3, hexc(0x9ad0e0))
	tp := v3(tc.X-ln*0.2, tc.Y-wd*0.2, top)
	m.SetMat(MatPaint)
	m.LoftF(W.At(tp.X, tp.Y, tp.Z).Pitch(math.Pi/2), []float64{0, 0.5 + 0.1*age}, [][][2]float64{secOctC(0.2, 0.2, 0.05), secOctC(0.16, 0.16, 0.04)}, c.Main, false)
	cab := W.At(tp.X, tp.Y, tp.Z+0.5+0.1*age)
	m.LoftF(cab.Pitch(math.Pi/2), []float64{0, 0.04, 0.16, 0.2}, [][][2]float64{secOctC(0.2, 0.2, 0.05), secOctC(0.32, 0.32, 0.07), secOctC(0.36, 0.36, 0.08), secOctC(0.26, 0.26, 0.06)}, c.Main, true)
	m.SetMat(MatGlass)
	g0, g1 := secOctC(0.33, 0.33, 0.072), secOctC(0.365, 0.365, 0.081)
	for j := range g0 {
		k := (j + 1) % len(g0)
		m.Face(hhlUGlass.Scale(1.4), cab.P(g0[j][1], g0[j][0], 0.05), cab.P(g0[k][1], g0[k][0], 0.05), cab.P(g1[k][1], g1[k][0], 0.15), cab.P(g1[j][1], g1[j][0], 0.15))
	}
	xhuUAntenna(m, cab.P(0, 0, 0.2), 0.35)
	cols := []RGB{hexc(0xa04a30), hexc(0x3a6a8a), xhuUTan, hexc(0x6a7a4a), hexc(0xb08a30)}
	for i := 0; i < 5+c.Age*2; i++ {
		x := cx + s*0.38 - float64(i%2)*0.2
		y := cy - s*0.38 + float64((i/2)%3)*0.17
		z := 0.06 + float64(i/6)*0.14
		xhuUCrate(m, v3(x, y, z), math.Pi/2, 0.075, 0.18*0.5, 0.07, cols[i%5], c.PC)
	}
	xhuUTank(m, v3(cx-s*0.42, cy+s*0.3, 0.06), 0.09, 0.32, hexc(0xb0b0a8))
	xhuUTank(m, v3(cx-s*0.42, cy+s*0.42, 0.06), 0.06, 0.22, hexc(0xb0b0a8))
	xhuULamp(m, v3(cx+s*0.45, cy-s*0.1, 0.06), 0.55, math.Pi*0.85)
	xhuULamp(m, v3(cx-s*0.1, cy+s*0.45, 0.06), 0.55, -math.Pi*0.6)
}

func xhuForerMono(m *Mesh, p V3, w, h float64, glow RGB) {
	silver, sd := hexc(0xa9adb3), hexc(0x7c8188)
	f := xhuW().At(p.X, p.Y, p.Z).Yaw(0.5)
	m.SetMat(MatMetal)
	prof := [][2]float64{{-w * 0.5, 0}, {w * 0.5, 0}, {w * 0.42, h * 0.75}, {w * 0.1, h}, {-w * 0.2, h * 0.92}, {-w * 0.45, h * 0.5}}
	m.Extrude(f, prof, -w*0.18, w*0.18, w*0.04, sd, silver)
	m.Extrude(f.At(0, 0, 0).Yaw(math.Pi/2), [][2]float64{{-w * 0.3, 0}, {w * 0.3, 0}, {w * 0.2, h * 0.6}, {-w * 0.05, h * 0.7}, {-w * 0.28, h * 0.4}}, -w*0.12, w*0.12, w*0.03, sd, silver)
	m.SetMat(MatFlat)
	for _, e := range []float64{-1, 1} {
		y := e * (w*0.18 + 0.002)
		m.Glow(glow, f.P(-w*0.04, y, h*0.1), f.P(w*0.04, y, h*0.1), f.P(w*0.04, y, h*0.85), f.P(-w*0.04, y, h*0.85))
		m.Glow(glow, f.P(-w*0.3, y, h*0.45), f.P(w*0.3, y, h*0.45), f.P(w*0.3, y, h*0.48), f.P(-w*0.3, y, h*0.48))
		m.Glow(glow, f.P(-w*0.35, y, h*0.25), f.P(-w*0.28, y, h*0.25), f.P(-w*0.28, y, h*0.42), f.P(-w*0.35, y, h*0.42))
	}
	m.GlowDot(glow, f.P(w*0.1, 0, h*1.02), w*0.08)
}

func xhuURelicLab(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	xhuUSlab(m, cx, cy, s*0.47, s*0.47, 0.05, true)
	mc := v3(cx-s*0.06, cy-s*0.06, 0.05)
	m.SetMat(MatRock)
	for k := 0; k < 9; k++ {
		a := float64(k)/9*2*math.Pi + 0.3
		p := mc.Add(v3(math.Cos(a)*s*0.24, math.Sin(a)*s*0.24, 0))
		hhlLump(m, p, 0.12, 0.1, 0.08, 8, 4, 0.25, float64(k)+3, hexc(0x8a7e6a), true)
	}
	mh := 1.4 + 0.25*age
	xhuForerMono(m, mc, s*0.3, mh, hexc(0x6ad2ff))
	m.SetMat(MatMetal)
	r := s * 0.2
	sh := mh * 0.8
	corners := []V3{mc.Add(v3(-r, -r, 0)), mc.Add(v3(r, -r, 0)), mc.Add(v3(r, r, 0)), mc.Add(v3(-r, r, 0))}
	for i, p := range corners {
		q := corners[(i+1)%4]
		m.Tube(p, p.Add(v3(0, 0, sh)), 0.01, 4, xhuUYel)
		for k := 1; k <= 3; k++ {
			z := sh * float64(k) / 3
			m.Tube(p.Add(v3(0, 0, z)), q.Add(v3(0, 0, z)), 0.007, 4, xhuUYel)
		}
		m.Tube(p.Add(v3(0, 0, 0.05)), q.Add(v3(0, 0, sh/3)), 0.005, 4, xhuUYel.Scale(0.85))
	}
	for k := 1; k <= 3; k++ {
		z := sh * float64(k) / 3
		m.SetMat(MatGrate)
		m.Face(hexc(0x5a5c58), mc.Add(v3(r-0.1, -r, z+0.003)), mc.Add(v3(r+0.02, -r, z+0.003)), mc.Add(v3(r+0.02, r, z+0.003)), mc.Add(v3(r-0.1, r, z+0.003)))
		m.SetMat(MatMetal)
	}
	for i, q := range [][2]float64{{0.3, -0.3}, {-0.3, 0.32}} {
		hc := v3(cx+s*q[0], cy+s*q[1], 0)
		ln, wd := s*0.3, s*0.2
		if i == 1 {
			ln, wd = s*0.2, s*0.3
		}
		xhuUHall(m, c, hc.X, hc.Y, ln, wd, 0.36, 0.05, 1)
		xhuUWins(m, xhuWall(v3(hc.X+ln/2, hc.Y, 0.05), v3(0, 1, 0), v3(1, 0, 0)), -wd*0.35, wd*0.35, 0.26, 0.05, 0.05, 2, hexc(0x9ae0ff))
		xhuUWins(m, xhuWall(v3(hc.X, hc.Y+wd/2-0.01, 0.05), v3(-1, 0, 0), v3(0, 1, 0)), -ln*0.35, ln*0.35, 0.26, 0.05, 0.05, 2, hexc(0x9ae0ff))
		m.SetMat(MatMetal)
		m.Tube(v3(hc.X, hc.Y, 0.08), mc.Add(v3(0, 0, 0.03)), 0.01, 4, hhlUGun)
	}
	for k := 0; k < 2+c.Age; k++ {
		a := float64(k)*2.1 + 0.8
		p := mc.Add(v3(math.Cos(a)*s*0.36, math.Sin(a)*s*0.36, 0))
		m.SetMat(MatMetal)
		m.Tube(p, p.Add(v3(0, 0, 0.18)), 0.008, 4, hhlUGun)
		m.BevelBox(xhuW().At(p.X, p.Y, p.Z+0.2), 0.03, 0.03, 0.025, 0.008, hhlUGunL, hhlUSteel)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0x6ad2ff), p.Add(v3(0, 0, 0.23)), 0.012)
	}
	xhuULamp(m, v3(cx+s*0.42, cy+s*0.1, 0.05), 0.7, math.Pi)
	xhuULamp(m, v3(cx+s*0.1, cy+s*0.42, 0.05), 0.7, -math.Pi/2)
	_ = W
}

func xhuULab(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	xhuUSlab(m, cx, cy, s*0.47, s*0.47, 0.06, true)
	hc := v3(cx-s*0.08, cy-s*0.1, 0)
	ln, wd := s*0.56, s*0.5
	top := xhuUHall(m, c, hc.X, hc.Y, ln, wd, 0.5+0.04*age, 0.06, 1)
	fr := xhuWall(v3(hc.X+ln/2, hc.Y, 0.06), v3(0, 1, 0), v3(1, 0, 0))
	xhuUDoor(m, fr.At(-wd*0.2, 0, 0), wd*0.3, 0.28, c)
	xhuUWins(m, fr, wd*0.0, wd*0.45, 0.3, 0.06, 0.08, 2, hexc(0x9ae0ff))
	sfr := xhuWall(v3(hc.X, hc.Y+wd/2-0.02, 0.06), v3(-1, 0, 0), v3(0, 1, 0.06))
	xhuUWins(m, sfr, -ln*0.42, ln*0.42, 0.3, 0.07, 0.08, 5, hexc(0x9ae0ff))
	dc := v3(hc.X-ln*0.08, hc.Y-wd*0.05, top+0.018)
	R := s * 0.17
	m.SetMat(MatPaint)
	m.LatheAxis(dc, v3(0, 0, 1), 0.05, [][2]float64{{0, R * 1.12}, {1, R * 1.05}}, 16, c.Main.Scale(0.75), true)
	m.SetMat(MatGlass)
	prof := [][2]float64{}
	for k := 0; k <= 6; k++ {
		a := float64(k) / 6 * math.Pi / 2
		prof = append(prof, [2]float64{math.Sin(a), R * math.Cos(a)})
	}
	m.LatheAxis(dc.Add(v3(0, 0, 0.05)), v3(0, 0, 1), R*(0.85+0.1*age), prof, 16, hexc(0x5a8aa0), false)
	m.SetMat(MatMetal)
	for k := 0; k < 4; k++ {
		a := float64(k) / 4 * math.Pi
		var pts []V3
		for j := 0; j <= 8; j++ {
			t := float64(j)/8*math.Pi - math.Pi/2
			pts = append(pts, dc.Add(v3(math.Cos(a)*math.Sin(t)*R*1.01, math.Sin(a)*math.Sin(t)*R*1.01, 0.05+math.Cos(t)*R*(0.85+0.1*age)*1.01)))
		}
		m.SweepF(pts, v3(0, 0, 1), func(int, float64) [][2]float64 {
			return secOctC(0.015, 0.012, 0.004)
		}, hhlUGun, false)
	}
	for i := 0; i < 3; i++ {
		p := v3(cx+s*0.3, cy+s*0.12+float64(i)*s*0.12-s*0.12, 0.06)
		m.SetMat(MatMetal)
		m.LatheAxis(p, v3(0, 0, 1), 0.06, [][2]float64{{0, 0.075}, {1, 0.075}}, 12, hhlUGun, true)
		m.SetMat(MatGlass)
		m.LatheAxis(p.Add(v3(0, 0, 0.06)), v3(0, 0, 1), 0.3, [][2]float64{{0, 0.06}, {1, 0.06}}, 12, hexc(0x8ad8ff), false)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xdcefff), p.Add(v3(0, 0, 0.21)), 0.035)
		m.SetMat(MatMetal)
		m.LatheAxis(p.Add(v3(0, 0, 0.36)), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.075}, {1, 0.06}}, 12, hhlUGun, true)
		m.Tube(p.Add(v3(-0.05, 0, 0.38)), v3(hc.X+ln/2, p.Y, 0.4), 0.012, 5, hhlUSteel)
	}
	for k := 0; k < 2+c.Age; k++ {
		xhuUAntenna(m, v3(hc.X-ln*0.4+float64(k)*0.12, hc.Y+wd*0.35, top+0.018), 0.3+0.06*float64(k%2))
	}
	xhuUDish(m, v3(cx-s*0.38, cy+s*0.38, 0.06), 0.25, 0.16, v3(0.4, 0.5, 0.75))
	_ = W
}

func xhuUArmory(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	paint, dk := c.Main, c.Main.Scale(0.72)
	xhuUSlab(m, cx, cy, s*0.47, s*0.47, 0.07, true)
	b1 := v3(cx-s*0.04, cy-s*0.04, 0.07)
	w1 := s * 0.66
	h1 := 0.5 + 0.05*age
	up := W.At(b1.X, b1.Y, b1.Z).Pitch(math.Pi / 2)
	m.SetMat(MatPaint)
	m.LoftF(up, []float64{0, h1}, [][][2]float64{secOctC(w1, w1, w1*0.12), secOctC(w1*0.9, w1*0.9, w1*0.11)}, paint, false)
	m.ExtrudeZ(W.At(b1.X, b1.Y, b1.Z+h1), secOctC(w1*0.92, w1*0.92, w1*0.11), 0, 0.04, 0.012, dk, paint.Scale(0.95))
	w2 := w1 * 0.62
	h2 := 0.45 + 0.08*age
	b2 := v3(b1.X-w1*0.1, b1.Y-w1*0.1, b1.Z+h1+0.04)
	m.LoftF(W.At(b2.X, b2.Y, b2.Z).Pitch(math.Pi/2), []float64{0, h2}, [][][2]float64{secOctC(w2, w2, w2*0.14), secOctC(w2*0.86, w2*0.86, w2*0.12)}, paint, false)
	m.ExtrudeZ(W.At(b2.X, b2.Y, b2.Z+h2), secOctC(w2*0.88, w2*0.88, w2*0.12), 0, 0.04, 0.012, dk, paint.Scale(0.95))
	top2 := b2.Z + h2 + 0.04
	for _, q := range [][2]float64{{1, 0}, {0, 1}} {
		n, t := v3(q[0], q[1], 0), v3(-q[1], q[0], 0)
		lean := w1 * 0.05 / h1
		o := b1.Add(n.Mul(w1 / 2))
		wp := func(x, z float64) V3 {
			return o.Add(t.Mul(x)).Add(n.Mul(0.004 - z*lean)).Add(v3(0, 0, z))
		}
		nn := n.Add(v3(0, 0, lean))
		for _, x := range []float64{-w1 * 0.3, -w1 * 0.15, w1 * 0.15, w1 * 0.3} {
			m.Groove(wp(x, 0.04), wp(x, h1-0.03), nn, 0.012, dk)
		}
		hhlRivets(m, wp(-w1*0.36, h1-0.06), wp(w1*0.36, h1-0.06), nn, 0.08, 0.011, dk)
		if q[0] == 1 {
			fr := Frame{wp(0, 0), t, n, v3(0, 0, 1)}
			xhuUDoor(m, fr, w1*0.28, h1*0.65, c)
		} else {
			hhlUEagle(m, Frame{wp(0, h1*0.55), t, n.Mul(-1), v3(0, 0, 1)}, 0.2, xhuUWhite)
			m.Face(c.PC, wp(-w1*0.36, h1*0.15), wp(-w1*0.16, h1*0.15), wp(-w1*0.16, h1*0.22), wp(-w1*0.36, h1*0.22))
			m.Face(c.PC, wp(w1*0.16, h1*0.15), wp(w1*0.36, h1*0.15), wp(w1*0.36, h1*0.22), wp(w1*0.16, h1*0.22))
		}
		o2 := b2.Add(n.Mul(w2/2 + 0.004))
		fr2 := Frame{o2, t, n, v3(0, 0, 1)}
		xhuUWins(m, fr2, -w2*0.3, w2*0.3, h2*0.6, 0.07, 0.05, 3, hhlUAmber)
	}
	mz := b1.Z + h1 + 0.04
	for i := 0; i < 3; i++ {
		for j := 0; j < 2+min(c.Age, 2); j++ {
			p := v3(b1.X+w1*0.3-float64(j)*0.13, b1.Y+w1*0.06+float64(i)*0.13, mz)
			m.SetMat(MatPaint)
			m.BevelBox(W.At(p.X, p.Y, p.Z+0.015), 0.055, 0.055, 0.015, 0.006, dk, hhlUGun.Mix(paint, 0.3))
			m.Groove(p.Add(v3(-0.045, 0, 0.0305)), p.Add(v3(0.045, 0, 0.0305)), v3(0, 0, 1), 0.006, xhuUDark)
		}
	}
	xhuUDish(m, v3(b2.X-w2*0.15, b2.Y+w2*0.15, top2), 0.12, 0.18, v3(0.6, 0.4, 0.7))
	xhuUAntenna(m, v3(b2.X+w2*0.2, b2.Y-w2*0.2, top2), 0.6+0.1*age)
	xhuUAntenna(m, v3(b2.X-w2*0.25, b2.Y-w2*0.25, top2), 0.4)
	xhuUFlag(m, v3(b2.X+w2*0.3, b2.Y+w2*0.3, top2), 0.55, c.PC)
	if c.Age >= 1 {
		hhlUSocket(m, v3(cx+s*0.4, cy+s*0.4, 0.07), 0.8, c)
	}
	if c.Age >= 3 {
		hhlUSocket(m, v3(cx+s*0.4, cy-s*0.4, 0.07), -0.8, c)
		hhlUSocket(m, v3(cx-s*0.4, cy+s*0.4, 0.07), 2.3, c)
	}
}

func xhuUWatchTower(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	H := 1.7 + 0.15*age
	xhuUOct(m, v3(cx, cy, 0), s*0.9, 0.05)
	r0, r1 := s*0.36, s*0.2
	leg := func(i int, t float64) V3 {
		q := [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}[i%4]
		r := r0 + (r1-r0)*t
		return v3(cx+q[0]*r, cy+q[1]*r, 0.05+H*t)
	}
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		m.Tube(leg(i, 0), leg(i, 1), 0.02, 6, hhlUGun)
		m.BevelBox(W.At(leg(i, 0).X, leg(i, 0).Y, 0.08), 0.04, 0.04, 0.03, 0.01, hhlUConc.Scale(0.8), hhlUConc)
		for k := 0; k < 4; k++ {
			t0, t1 := float64(k)/4, float64(k+1)/4
			m.Tube(leg(i, t0), leg(i+1, t1), 0.007, 4, hhlUGunL)
			m.Tube(leg(i+1, t0), leg(i, t1), 0.007, 4, hhlUGunL)
			m.Tube(leg(i, t1), leg(i+1, t1), 0.008, 4, hhlUGun)
		}
	}
	for k := 0; k < 12; k++ {
		t := float64(k) / 12
		a, b := leg(1, t), leg(2, t)
		m.Tube(lerp3(a, b, 0.42), lerp3(a, b, 0.58), 0.004, 3, hhlUSteel)
	}
	cz := 0.05 + H
	cw := r1*2 + 0.12
	m.SetMat(MatGrate)
	m.BevelBox(W.At(cx, cy, cz+0.01), cw/2+0.06, cw/2+0.06, 0.012, 0.004, hexc(0x5a5c58), hexc(0x6a6c68))
	xhuURail(m, []V3{v3(cx+cw/2+0.05, cy-cw/2-0.05, cz+0.02), v3(cx+cw/2+0.05, cy+cw/2+0.05, cz+0.02), v3(cx-cw/2-0.05, cy+cw/2+0.05, cz+0.02)}, 0.1, xhuUYel)
	m.SetMat(MatPaint)
	m.LoftF(W.At(cx, cy, cz+0.02).Pitch(math.Pi/2), []float64{0, 0.12, 0.12, 0.27, 0.27, 0.3}, [][][2]float64{secOctC(cw, cw, cw*0.2), secOctC(cw, cw, cw*0.2), secOctC(cw*0.94, cw*0.94, cw*0.19), secOctC(cw*1.02, cw*1.02, cw*0.2), secOctC(cw*1.1, cw*1.1, cw*0.22), secOctC(cw*1.1, cw*1.1, cw*0.22)}, c.Main, true)
	g0, g1 := secOctC(cw*0.95, cw*0.95, cw*0.19), secOctC(cw*1.01, cw*1.01, cw*0.2)
	m.SetMat(MatFlat)
	for j := range g0 {
		k := (j + 1) % len(g0)
		m.Glow(hhlUAmber.Scale(0.7), v3(cx+g0[j][1], cy+g0[j][0], cz+0.16), v3(cx+g0[k][1], cy+g0[k][0], cz+0.16), v3(cx+g1[k][1], cy+g1[k][0], cz+0.24), v3(cx+g1[j][1], cy+g1[j][0], cz+0.24))
	}
	m.SetMat(MatPaint)
	m.Face(c.PC, v3(cx+cw/2+0.001, cy-cw*0.3, cz+0.04), v3(cx+cw/2+0.001, cy+cw*0.3, cz+0.04), v3(cx+cw/2+0.001, cy+cw*0.3, cz+0.09), v3(cx+cw/2+0.001, cy-cw*0.3, cz+0.09))
	tz := cz + 0.32
	m.SetMat(MatMetal)
	m.LatheAxis(v3(cx, cy, tz), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.05}, {1, 0.04}}, 10, hhlUGun, true)
	sl := FrameAlong(v3(cx, cy, tz+0.09), v3(cx+1, cy+0.7, tz-0.3), v3(0, 0, 1))
	m.LatheAxis(sl.O.Sub(sl.X.Mul(0.05)), sl.X, 0.1, [][2]float64{{0, 0.035}, {0.7, 0.05}, {1, 0.055}}, 12, hhlUGunL, false)
	m.SetMat(MatFlat)
	m.LatheAxis(sl.O.Add(sl.X.Mul(0.045)), sl.X, 0.004, [][2]float64{{0, 0.05}, {1, 0.05}}, 12, hexc(0xfff4d0), true)
	xhuUAntenna(m, v3(cx-cw*0.3, cy-cw*0.3, tz), 0.3+0.06*age)
	xhuUSandbags(m, v3(cx+r0+0.12, cy-r0, 0.05), v3(cx+r0+0.12, cy+r0, 0.05))
	xhuUSandbags(m, v3(cx-r0, cy+r0+0.12, 0.05), v3(cx+r0, cy+r0+0.12, 0.05))
}

func xhuUGroundMAC(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	paint, dk, lt := c.Main, c.Main.Scale(0.72), c.Main.Scale(1.12)
	ct := v3(cx, cy, 0)
	xhuUOct(m, ct, s*0.96, 0.1)
	xhuUOct(m, ct.Add(v3(0, 0, 0.1)), s*0.7, 0.18)
	for _, q := range [][2]float64{{1, 0}, {0, 1}} {
		n, t := v3(q[0], q[1], 0), v3(-q[1], q[0], 0)
		for k := 0; k < 4; k++ {
			p := ct.Add(n.Mul(s*0.35 + 0.06*float64(3-k)))
			m.SetMat(MatFerro)
			m.BevelBox(Frame{p.Add(v3(0, 0, 0.1+0.045*float64(k)+0.02)), n, t, v3(0, 0, 1)}, 0.06, s*0.08, 0.02+0.0225*float64(k), 0.006, hhlUConc.Scale(0.9), hhlUConc)
		}
	}
	tz := 0.28
	m.SetMat(MatPaint)
	m.LatheAxis(ct.Add(v3(0, 0, tz)), v3(0, 0, 1), 0.3, [][2]float64{{0, s * 0.26}, {0.6, s * 0.25}, {1, s * 0.22}}, 20, dk, true)
	m.LatheAxis(ct.Add(v3(0, 0, tz+0.12)), v3(0, 0, 1), 0.04, [][2]float64{{0, s*0.255 + 0.003}, {1, s*0.255 + 0.003}}, 20, c.PC, false)
	yaw := 3 * math.Pi / 4
	gf := W.At(cx, cy, tz+0.3).Yaw(yaw)
	for _, d := range []float64{-1, 1} {
		m.Extrude(Frame{gf.P(0, d*s*0.12, 0), gf.X, gf.Y, gf.Z}, [][2]float64{{-s * 0.18, 0}, {s * 0.12, 0}, {s * 0.06, s * 0.2}, {-s * 0.06, s * 0.22}, {-s * 0.16, s * 0.12}}, -0.08, 0.08, 0.02, paint, lt)
		m.SetMat(MatMetal)
		m.LatheAxis(gf.P(0, d*s*0.12, s*0.16), gf.Y.Mul(d), 0.12, [][2]float64{{0, 0.18}, {1, 0.16}}, 14, hhlUGun, true)
		m.SetMat(MatPaint)
	}
	el := 0.62 + 0.05*age
	bf := gf.At(0, 0, s*0.16).Pitch(el)
	bl := s * (0.62 + 0.04*age)
	bw := s * 0.085
	m.BevelBox(bf.At(bl*0.25, 0, 0), bl*0.62, bw, bw*1.1, bw*0.25, paint, lt)
	m.BevelBox(bf.At(-bl*0.38, 0, 0), bl*0.12, bw*1.25, bw*1.35, bw*0.3, dk, paint)
	for k := 0; k < 7; k++ {
		x := -bl*0.2 + float64(k)*bl*0.13
		m.SetMat(MatMetal)
		m.BevelBox(bf.At(x, 0, 0), 0.035, bw*1.12, bw*1.22, 0.01, hhlUGun, hhlUGunL)
		m.SetMat(MatFlat)
		for _, d := range []float64{-1, 1} {
			p := bf.P(x+bl*0.065, d*(bw+0.002), 0)
			m.Glow(xhuUBlue, p.Add(bf.X.Mul(-0.03)).Add(bf.Z.Mul(-bw*0.5)), p.Add(bf.X.Mul(0.03)).Add(bf.Z.Mul(-bw*0.5)), p.Add(bf.X.Mul(0.03)).Add(bf.Z.Mul(bw*0.5)), p.Add(bf.X.Mul(-0.03)).Add(bf.Z.Mul(bw*0.5)))
		}
	}
	m.SetMat(MatPaint)
	mp := bf.At(bl*0.87, 0, 0)
	m.BevelBox(mp, 0.06, bw*1.3, bw*1.4, 0.02, dk, paint)
	m.SetMat(MatFlat)
	m.Face(hexc(0x0a0a0a), mp.P(0.061, -bw*0.7, -bw*0.8), mp.P(0.061, bw*0.7, -bw*0.8), mp.P(0.061, bw*0.7, bw*0.8), mp.P(0.061, -bw*0.7, bw*0.8))
	m.GlowDot(xhuUBlue, mp.P(0.065, 0, 0), bw*0.4)
	for k := 0; k < 4; k++ {
		x := -bl*0.25 + float64(k)*bl*0.27
		m.Groove(bf.P(x, -bw*0.9, bw*1.101), bf.P(x, bw*0.9, bw*1.101), bf.Z, 0.02, dk)
	}
	m.Face(c.PC, bf.P(bl*0.55, -bw*0.6, bw*1.102), bf.P(bl*0.75, -bw*0.6, bw*1.102), bf.P(bl*0.75, bw*0.6, bw*1.102), bf.P(bl*0.55, bw*0.6, bw*1.102))
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		a := gf.P(s*0.14, d*s*0.06, -0.05)
		b := bf.P(bl*0.12, d*bw*0.8, -bw*1.0)
		m.Tube(a, lerp3(a, b, 0.55), 0.06, 10, hhlUGun)
		m.Tube(lerp3(a, b, 0.5), b, 0.035, 10, hhlUSteel)
	}
	for k := 0; k < 6+c.Age*2; k++ {
		a := float64(k)/float64(6+c.Age*2)*2*math.Pi + 0.2
		if math.Abs(math.Remainder(a-yaw, 2*math.Pi)) < 0.5 {
			continue
		}
		p := ct.Add(v3(math.Cos(a)*s*0.41, math.Sin(a)*s*0.41, 0.1))
		m.SetMat(MatMetal)
		m.LatheAxis(p, v3(0, 0, 1), 0.55, [][2]float64{{0, 0.16}, {0.05, 0.18}, {0.9, 0.18}, {1, 0.12}}, 12, hexc(0x8a8f93), true)
		m.SetMat(MatFlat)
		m.LatheAxis(p.Add(v3(0, 0, 0.42)), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.185}, {1, 0.185}}, 12, xhuUBlue, false)
	}
	for _, q := range [][2]float64{{-0.36, -0.12}, {-0.12, -0.36}} {
		p := v3(cx+s*q[0], cy+s*q[1], 0.28)
		m.SetMat(MatFerro)
		m.LatheAxis(p, v3(0, 0, 1), 1.2+0.2*age, [][2]float64{{0, 0.42}, {0.6, 0.3}, {1, 0.34}}, 16, hhlUConc, false)
		m.SetMat(MatFlat)
		m.LatheAxis(p.Add(v3(0, 0, 1.1+0.2*age)), v3(0, 0, 1), 0.1, [][2]float64{{0, 0.32}, {1, 0.32}}, 16, xhuUDark, true)
	}
	hc := v3(cx+s*0.3, cy+s*0.3, 0)
	xhuUHall(m, c, hc.X, hc.Y, s*0.16, s*0.16, 0.5, 0.28, 1)
	xhuUWins(m, xhuWall(v3(hc.X+s*0.08, hc.Y, 0.28), v3(0, 1, 0), v3(1, 0, 0)), -s*0.06, s*0.06, 0.35, 0.08, 0.06, 3, hhlUAmber)
	xhuUWins(m, xhuWall(v3(hc.X, hc.Y+s*0.08-0.02, 0.28), v3(-1, 0, 0), v3(0, 1, 0)), -s*0.06, s*0.06, 0.35, 0.08, 0.06, 3, hhlUAmber)
	xhuUAntenna(m, v3(hc.X, hc.Y, 0.8), 0.6)
	xhuUFlag(m, v3(hc.X-s*0.05, hc.Y+s*0.05, 0.8), 0.6, c.PC)
	for _, q := range [][2]float64{{0.47, -0.2}, {-0.2, 0.47}, {0.47, 0.25}, {0.25, 0.47}} {
		xhuULamp(m, v3(cx+s*q[0], cy+s*q[1], 0.1), 0.9, math.Atan2(-q[1], -q[0]))
	}
}

func xhuUPen(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	m.SetMat(MatGround)
	m.BevelBox(W.At(cx, cy, 0.015), s*0.47, s*0.47, 0.015, 0.005, hexc(0x6a5a40), hexc(0x7a6a48))
	r := s * 0.45
	var pts []V3
	for k := 0; k <= 16; k++ {
		t := float64(k) / 16 * 4
		side := int(t)
		f := t - float64(side)
		var p V3
		switch side {
		case 0:
			p = v3(cx-r+2*r*f, cy-r, 0.03)
		case 1:
			p = v3(cx+r, cy-r+2*r*f, 0.03)
		case 2:
			p = v3(cx+r-2*r*f, cy+r, 0.03)
		default:
			p = v3(cx-r, cy+r-2*r*f, 0.03)
		}
		if k == 16 {
			p = v3(cx-r, cy-r, 0.03)
		}
		pts = append(pts, p)
	}
	m.SetMat(MatBark)
	for i, p := range pts {
		m.BevelBox(W.At(p.X, p.Y, p.Z+0.11), 0.018, 0.018, 0.11, 0.005, hexc(0x6a5030), hexc(0x7a6038))
		if i > 0 {
			q := pts[i-1]
			for _, z := range []float64{0.09, 0.18} {
				d := p.Sub(q)
				m.BevelBox(Frame{lerp3(q, p, 0.5).Add(v3(0, 0, z)), d.Norm(), v3(-d.Norm().Y, d.Norm().X, 0), v3(0, 0, 1)}, d.Len()/2, 0.008, 0.012, 0.003, hexc(0x7a6038), hexc(0x8a7040))
			}
		}
	}
	xhuUHall(m, c, cx-s*0.18, cy-s*0.2, s*0.4, s*0.32, 0.4, 0.03, 2)
	fr := xhuWall(v3(cx-s*0.18+s*0.2, cy-s*0.2, 0.03), v3(0, 1, 0), v3(1, 0, 0))
	m.SetMat(MatFlat)
	m.Face(xhuUDark, fr.P(-0.09, 0.002, 0), fr.P(0.09, 0.002, 0), fr.P(0.09, 0.002, 0.22), fr.P(-0.09, 0.002, 0.22))
	m.GlowDot(hhlUAmber, fr.P(0, 0.01, 0.27), 0.018)
	p := v3(cx-s*0.36, cy+s*0.3, 0.03)
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), 0.75, [][2]float64{{0, 0.11}, {0.8, 0.11}, {1, 0.02}}, 12, hexc(0xa8aca0), true)
	m.Face(c.PC, p.Add(v3(0.111, -0.04, 0.4)), p.Add(v3(0.111, 0.04, 0.4)), p.Add(v3(0.111, 0.04, 0.48)), p.Add(v3(0.111, -0.04, 0.48)))
	m.SetMat(MatMetal)
	m.BevelBox(W.At(cx+s*0.2, cy+s*0.1, 0.07), 0.16, 0.05, 0.04, 0.01, hhlUGunL, hhlUSteel)
	m.SetMat(MatFlat)
	m.Face(hexc(0x5a8aa0), v3(cx+s*0.2-0.14, cy+s*0.1-0.035, 0.111), v3(cx+s*0.2+0.14, cy+s*0.1-0.035, 0.111), v3(cx+s*0.2+0.14, cy+s*0.1+0.035, 0.111), v3(cx+s*0.2-0.14, cy+s*0.1+0.035, 0.111))
	m.SetMat(MatThatch)
	for i := 0; i < 3+c.Age; i++ {
		m.BevelBox(W.At(cx+s*0.3-float64(i%2)*0.14, cy-s*0.3, 0.07+float64(i/2)*0.08), 0.06, 0.045, 0.04, 0.012, hexc(0xc8b060), hexc(0xd8c070))
	}
}

func xhuUTurret(m *Mesh, c *SFBCtx, kind int) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	paint, dk, lt := c.Main, c.Main.Scale(0.72), c.Main.Scale(1.12)
	w := math.Min(s*0.66, 1.15)
	bh := 0.2 + 0.03*float64(c.Age)
	top := xhuUBunker(m, c, v3(cx, cy, 0), w, bh)
	m.SetMat(MatMetal)
	m.LatheAxis(v3(cx, cy, top), v3(0, 0, 1), 0.06, [][2]float64{{0, w * 0.3}, {1, w * 0.26}}, 14, hhlUGun, true)
	tf := xhuW().At(cx, cy, top+0.06).Yaw(math.Pi / 4)
	ts := w * 1.55
	m.SetMat(MatPaint)
	switch kind {
	case 0:
		plan := [][2]float64{{-0.18 * ts, -0.15 * ts}, {0.12 * ts, -0.15 * ts}, {0.22 * ts, -0.08 * ts}, {0.22 * ts, 0.08 * ts}, {0.12 * ts, 0.15 * ts}, {-0.18 * ts, 0.15 * ts}}
		m.ExtrudeZ(tf, plan, 0, 0.18*ts, 0.02*ts, paint, lt)
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			b := tf.P(0.2*ts, d*0.06*ts, 0.09*ts)
			m.LatheAxis(b, tf.X, 0.12*ts, [][2]float64{{0, 0.035 * ts}, {1, 0.03 * ts}}, 10, hhlUGun, true)
			m.Tube(b, b.Add(tf.X.Mul(0.4*ts)), 0.016*ts, 8, hhlUGun)
			m.LatheAxis(b.Add(tf.X.Mul(0.32*ts)), tf.X, 0.08*ts, [][2]float64{{0, 0.024 * ts}, {1, 0.024 * ts}}, 8, hhlUGunL, true)
		}
		m.SetMat(MatPaint)
		for _, d := range []float64{-1, 1} {
			sf := tf.At(0.17*ts, d*0.17*ts, 0.11*ts).Yaw(d * 0.3)
			m.BevelBox(sf, 0.012*ts, 0.07*ts, 0.09*ts, 0.005*ts, dk, paint)
		}
		m.SetMat(MatMetal)
		m.BevelBox(tf.At(-0.05*ts, 0.2*ts, 0.07*ts), 0.07*ts, 0.04*ts, 0.05*ts, 0.01*ts, hhlUOliveD, hhlUOlive)
	case 1:
		m.BevelBox(tf.At(-0.02*ts, 0, 0.09*ts), 0.2*ts, 0.14*ts, 0.09*ts, 0.025*ts, paint, lt)
		m.SetMat(MatMetal)
		b := tf.P(0.15*ts, 0, 0.11*ts)
		m.BevelBox(Frame{b.Add(tf.X.Mul(0.32 * ts)), tf.X, tf.Y, tf.Z}, 0.34*ts, 0.04*ts, 0.025*ts, 0.008*ts, hhlUGun, hhlUGunL)
		for k := 0; k < 5; k++ {
			p := b.Add(tf.X.Mul((0.08 + 0.13*float64(k)) * ts))
			m.BevelBox(Frame{p, tf.X, tf.Y, tf.Z}, 0.02*ts, 0.055*ts, 0.04*ts, 0.006*ts, hhlUGun.Scale(0.8), hhlUGunL)
			m.SetMat(MatFlat)
			m.Glow(xhuUBlue, p.Add(tf.Y.Mul(0.0555*ts)).Add(tf.Z.Mul(-0.025*ts)).Add(tf.X.Mul(-0.015*ts)), p.Add(tf.Y.Mul(0.0555*ts)).Add(tf.Z.Mul(-0.025*ts)).Add(tf.X.Mul(0.015*ts)), p.Add(tf.Y.Mul(0.0555*ts)).Add(tf.Z.Mul(0.025*ts)).Add(tf.X.Mul(0.015*ts)), p.Add(tf.Y.Mul(0.0555*ts)).Add(tf.Z.Mul(0.025*ts)).Add(tf.X.Mul(-0.015*ts)))
			m.SetMat(MatMetal)
		}
		m.GlowDot(xhuUBlue, b.Add(tf.X.Mul(0.67*ts)), 0.02*ts)
		for _, d := range []float64{-1, 1} {
			m.LatheAxis(tf.P(-0.2*ts, d*0.09*ts, 0.04*ts), v3(0, 0, 1), 0.16*ts, [][2]float64{{0, 0.04 * ts}, {1, 0.04 * ts}}, 10, hexc(0x8a8f93), true)
		}
	default:
		m.BevelBox(tf.At(0, 0, 0.06*ts), 0.1*ts, 0.1*ts, 0.06*ts, 0.02*ts, dk, paint)
		pf := tf.At(0, 0, 0.22*ts).Pitch(0.45)
		for _, d := range []float64{-1, 1} {
			pp := pf.At(0, d*0.14*ts, 0)
			m.SetMat(MatPaint)
			m.BevelBox(pp, 0.2*ts, 0.1*ts, 0.1*ts, 0.02*ts, paint, lt)
			m.Face(c.PC, pp.P(-0.2*ts, d*0.1005*ts, -0.03*ts), pp.P(0.1*ts, d*0.1005*ts, -0.03*ts), pp.P(0.1*ts, d*0.1005*ts, 0.0), pp.P(-0.2*ts, d*0.1005*ts, 0.0))
			m.SetMat(MatFlat)
			for i := 0; i < 3; i++ {
				for j := 0; j < 3; j++ {
					q := pp.P(0.2005*ts, (float64(i)-1)*0.06*ts, (float64(j)-1)*0.06*ts)
					m.LatheAxis(q, pf.X, 0.002, [][2]float64{{0, 0.022 * ts}, {1, 0.022 * ts}}, 8, xhuUDark, true)
					m.GlowDot(hexc(0xff6030), q.Add(pf.X.Mul(-0.001)), 0.008*ts)
				}
			}
		}
		m.SetMat(MatMetal)
		m.Tube(pf.P(0, -0.25*ts, 0), pf.P(0, 0.25*ts, 0), 0.03*ts, 8, hhlUGun)
		m.BevelBox(tf.At(-0.12*ts, 0, 0.32*ts), 0.03*ts, 0.06*ts, 0.04*ts, 0.01*ts, hhlUGunL, hhlUSteel)
	}
	m.SetMat(MatPaint)
}

func xhuUSpecOps(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	xhuUSlab(m, cx, cy, s*0.47, s*0.47, 0.06, true)
	dc := *c
	dc.Main = hexc(0x3a3e42)
	hc := v3(cx-s*0.14, cy-s*0.12, 0)
	ln, wd := s*0.5, s*0.48
	top := xhuUHall(m, &dc, hc.X, hc.Y, ln, wd, 0.55+0.05*age, 0.06, 1)
	fr := xhuWall(v3(hc.X+ln/2, hc.Y, 0.06), v3(0, 1, 0), v3(1, 0, 0))
	xhuUDoor(m, fr, wd*0.5, 0.34, &dc)
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xff4020), fr.P(-wd*0.35, 0.01, 0.42), 0.02)
	m.GlowDot(hexc(0xff4020), fr.P(wd*0.35, 0.01, 0.42), 0.02)
	sfr := xhuWall(v3(hc.X, hc.Y+wd/2-0.02, 0.06), v3(-1, 0, 0), v3(0, 1, 0.06))
	xhuUWins(m, sfr, -ln*0.4, ln*0.4, 0.4, 0.06, 0.035, 4, hexc(0xff7040))
	m.SetMat(MatPaint)
	hhlUEagle(m, Frame{fr.P(0, 0.004, 0.5), fr.X, fr.Y.Mul(-1), fr.Z}, 0.1, hexc(0xc8c4b4))
	xhuUAntenna(m, v3(hc.X-ln*0.35, hc.Y-wd*0.3, top+0.018), 0.5+0.08*age)
	xhuUDish(m, v3(hc.X+ln*0.1, hc.Y-wd*0.15, top+0.018), 0.1, 0.13, v3(0.5, 0.5, 0.7))
	np := 3 + min(c.Age, 2)
	for i := 0; i < np; i++ {
		a := float64(i)*1.3 + 0.2
		p := v3(cx+s*0.22+math.Cos(a)*s*0.16, cy+s*0.22+math.Sin(a)*s*0.16, 0.06)
		tilt := 0.15 * hhlNoise(float64(i), 1, 2)
		pf := W.At(p.X, p.Y, p.Z-0.04).Yaw(a).Pitch(math.Pi/2 + tilt)
		m.SetMat(MatFlat)
		m.ExtrudeZ(W.At(p.X, p.Y, p.Z), secOctC(0.3, 0.3, 0.08), 0, 0.004, 0.001, hexc(0x2a2622), hexc(0x2a2622))
		m.SetMat(MatPaint)
		ph := 0.62
		m.LoftF(pf, []float64{0, 0.08, ph * 0.75, ph}, [][][2]float64{secOctC(0.14, 0.14, 0.04), secOctC(0.2, 0.2, 0.055), secOctC(0.2, 0.2, 0.055), secOctC(0.1, 0.1, 0.03)}, hexc(0x4a4e52), true)
		m.SetMat(MatMetal)
		m.LatheAxis(pf.P(ph, 0, 0), pf.X, 0.05, [][2]float64{{0, 0.02}, {1, 0.012}}, 8, hhlUGun, true)
		m.SetMat(MatFlat)
		m.Face(xhuUDark, pf.P(0.12, -0.055, 0.1005), pf.P(0.44, -0.055, 0.1005), pf.P(0.44, 0.055, 0.1005), pf.P(0.12, 0.055, 0.1005))
		m.SetMat(MatPaint)
		m.BevelBox(pf.At(0.24, 0, 0.21).Pitch(0.9), 0.15, 0.06, 0.008, 0.002, hexc(0x4a4e52), hexc(0x5a5e62))
		m.Face(c.PC, pf.P(ph*0.8, -0.1005, -0.04), pf.P(ph*0.8, -0.1005, 0.04), pf.P(ph*0.7, -0.1005, 0.04), pf.P(ph*0.7, -0.1005, -0.04))
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff6020), pf.P(ph*0.62, 0.101, 0), 0.014)
	}
	xhuULamp(m, v3(cx+s*0.45, cy-s*0.2, 0.06), 0.5, math.Pi*0.8)
	xhuUSandbags(m, v3(cx+s*0.45, cy+s*0.02, 0.06), v3(cx+s*0.45, cy+s*0.42, 0.06))
}

func xhuUUplink(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	W := xhuW()
	cx, cy := s/2, s/2
	age := float64(c.Age)
	xhuUSlab(m, cx, cy, s*0.47, s*0.47, 0.06, true)
	hc := v3(cx-s*0.25, cy-s*0.22, 0)
	ln, wd := s*0.36, s*0.32
	xhuUHall(m, c, hc.X, hc.Y, ln, wd, 0.5, 0.06, 1)
	xhuUWins(m, xhuWall(v3(hc.X+ln/2, hc.Y, 0.06), v3(0, 1, 0), v3(1, 0, 0)), -wd*0.35, wd*0.35, 0.34, 0.07, 0.06, 3, hhlUAmber)
	xhuUWins(m, xhuWall(v3(hc.X, hc.Y+wd/2-0.02, 0.06), v3(-1, 0, 0), v3(0, 1, 0.06)), -ln*0.35, ln*0.35, 0.34, 0.07, 0.06, 3, hhlUAmber)
	xhuUDoor(m, xhuWall(v3(hc.X+ln/2, hc.Y, 0.06), v3(0, 1, 0), v3(1, 0, 0)).At(0, 0, 0), wd*0.3, 0.2, c)
	dp := v3(cx+s*0.12, cy+s*0.12, 0.06)
	m.SetMat(MatPaint)
	m.LoftF(W.At(dp.X, dp.Y, dp.Z).Pitch(math.Pi/2), []float64{0, 0.12, 0.7}, [][][2]float64{secOctC(0.56, 0.56, 0.12), secOctC(0.48, 0.48, 0.1), secOctC(0.3, 0.3, 0.07)}, c.Main, false)
	m.SetMat(MatMetal)
	pz := dp.Z + 0.7
	m.LatheAxis(v3(dp.X, dp.Y, pz), v3(0, 0, 1), 0.12, [][2]float64{{0, 0.16}, {1, 0.14}}, 14, hhlUGun, true)
	R := s * (0.2 + 0.025*age)
	dir := v3(-0.2, 0.45, 0.87).Norm()
	dc := v3(dp.X, dp.Y, pz+0.2)
	m.LatheAxis(dc.Sub(dir.Mul(0.08)), dir, 0.1, [][2]float64{{0, 0.1}, {1, 0.08}}, 10, hhlUGun, true)
	m.LatheAxis(dc, dir, R*0.4, [][2]float64{{0, R * 0.12}, {0.2, R * 0.45}, {0.55, R * 0.8}, {1, R}}, 24, hexc(0xd0d2c8), false)
	m.LatheAxis(dc.Sub(dir.Mul(0.01)), dir, R*0.4, [][2]float64{{0, R * 0.12}, {0.2, R * 0.45}, {0.55, R * 0.8}, {1, R}}, 24, hexc(0x9a9c94), false)
	m.LatheAxis(dc.Add(dir.Mul(R*0.4)), dir, 0.02, [][2]float64{{0, R * 1.0}, {1, R * 1.01}}, 24, c.PC, false)
	fh := dc.Add(dir.Mul(R * 0.85))
	f := FrameAlong(dc, fh, v3(0, 0, 1))
	for k := 0; k < 4; k++ {
		a := float64(k) * math.Pi / 2
		e := dc.Add(dir.Mul(R * 0.38)).Add(f.Y.Mul(math.Cos(a) * R * 0.92)).Add(f.Z.Mul(math.Sin(a) * R * 0.92))
		m.Tube(e, fh, 0.012, 4, hhlUGun)
	}
	m.LatheAxis(fh.Sub(dir.Mul(0.08)), dir, 0.14, [][2]float64{{0, 0.05}, {0.6, 0.04}, {1, 0.07}}, 10, hhlUGunL, true)
	m.SetMat(MatFlat)
	m.GlowDot(hhlUAmber, fh.Add(dir.Mul(0.07)), 0.035)
	if c.Age >= 2 {
		xhuUDish(m, v3(cx+s*0.38, cy-s*0.3, 0.06), 0.3, 0.18, v3(0.3, 0.6, 0.7))
	}
	for k := 0; k < 3+c.Age; k++ {
		xhuUAntenna(m, v3(cx-s*0.42+float64(k)*0.13, cy+s*0.42, 0.06), 0.5+0.1*float64(k%2))
	}
	for i := 0; i < 2; i++ {
		xhuUCrate(m, v3(cx+s*0.4, cy+s*0.1+float64(i)*0.13, 0.06), 0, 0.06, 0.05, 0.06, hhlUGun.Mix(c.Main, 0.5), c.PC)
	}
	xhuURail(m, []V3{v3(cx+s*0.46, cy-s*0.46, 0.06), v3(cx+s*0.46, cy, 0.06), v3(cx+s*0.46, cy+s*0.46, 0.06), v3(cx, cy+s*0.46, 0.06), v3(cx-s*0.46, cy+s*0.46, 0.06)}, 0.16, hhlUGunL)
}

func xhuHogGun(m *Mesh, c *SFCtx, gt Frame, kind int) {
	W := WorldFrame()
	pc := c.PC
	paint, dk := hhlUOlive, hhlUOliveD
	fire := c.Fight && c.Atk > 0.4
	switch kind {
	case 1, 3:
		m.SetMat(MatMetal)
		m.BevelBox(gt.At(0.0, 0, 0), 0.07, 0.04, 0.035, 0.01, hhlUGun, hhlUGunL)
		m.BevelBox(gt.At(0.16, 0, 0.005), 0.13, 0.026, 0.026, 0.008, hhlUGun, hhlUGunL)
		for i := 0; i < 4; i++ {
			x := 0.08 + float64(i)*0.05
			m.BevelBox(gt.At(x, 0, 0.005), 0.012, 0.032, 0.032, 0.005, hhlUGunL, hhlUGunL)
			m.SetMat(MatFlat)
			m.Glow(hexc(0x7ad8ff), gt.P(x-0.008, 0.0325, -0.01), gt.P(x+0.008, 0.0325, -0.01), gt.P(x+0.008, 0.0325, 0.02), gt.P(x-0.008, 0.0325, 0.02))
			m.Glow(hexc(0x7ad8ff), gt.P(x+0.008, -0.0325, -0.01), gt.P(x-0.008, -0.0325, -0.01), gt.P(x-0.008, -0.0325, 0.02), gt.P(x+0.008, -0.0325, 0.02))
			m.SetMat(MatMetal)
		}
		m.BevelBox(gt.At(0.3, 0, 0.005), 0.02, 0.03, 0.03, 0.006, hhlUGun, hhlUGunL)
		m.SetMat(MatFlat)
		m.Face(hexc(0x8ae0ff), gt.P(0.321, -0.012, -0.007), gt.P(0.321, 0.012, -0.007), gt.P(0.321, 0.012, 0.017), gt.P(0.321, -0.012, 0.017))
		m.SetMat(MatPaint)
		for _, d := range []float64{-1, 1} {
			sf := gt.At(0.03, d*0.055, 0.02).Yaw(d * 0.25)
			m.BevelBox(sf, 0.006, 0.045, 0.05, 0.003, dk, paint)
			m.Face(pc, sf.P(0.0065, -0.035, 0.02), sf.P(0.0065, 0.035, 0.02), sf.P(0.0065, 0.035, 0.035), sf.P(0.0065, -0.035, 0.035))
		}
		if fire {
			m.SetMat(MatFlat)
			m.GlowDot(hexc(0xbff0ff), gt.P(0.36, 0, 0.005), 0.05)
		}
		if kind == 3 {
			m.SetMat(MatPaint)
			arm := hexc(0x5a5e52)
			m.BevelBox(W.At(0.3, 0, 0.315).Pitch(0.12), 0.12, 0.13, 0.01, 0.005, arm, arm.Scale(1.1))
			hhlRivets(m, v3(0.2, -0.12, 0.33), v3(0.4, -0.12, 0.31), v3(0, 0, 1), 0.05, 0.007, dk)
			hhlRivets(m, v3(0.2, 0.12, 0.33), v3(0.4, 0.12, 0.31), v3(0, 0, 1), 0.05, 0.007, dk)
			for _, d := range []float64{-1, 1} {
				m.BevelBox(W.At(-0.3, d*0.175, 0.31), 0.17, 0.008, 0.045, 0.004, arm, arm.Scale(1.1))
				m.BevelBox(W.At(-0.02, d*0.2, 0.24), 0.11, 0.008, 0.05, 0.004, arm, arm.Scale(1.1))
				m.Face(pc, v3(-0.42, d*0.184, 0.3), v3(-0.18, d*0.184, 0.3), v3(-0.18, d*0.184, 0.325), v3(-0.42, d*0.184, 0.325))
			}
			m.BevelBox(W.At(0.53, 0, 0.2), 0.012, 0.2, 0.05, 0.006, arm, arm)
		}
	case 2:
		m.SetMat(MatMetal)
		m.BevelBox(gt.At(0.0, 0, 0), 0.065, 0.045, 0.035, 0.012, hexc(0x4a4c46), hexc(0x5a5c56))
		for _, y := range []float64{-0.022, 0.022} {
			m.LatheAxis(gt.P(0.06, y, 0.0), v3(1, 0, 0), 0.17, [][2]float64{{0, 0.016}, {0.7, 0.013}, {0.85, 0.017}, {1, 0.014}}, 10, hhlUGun, true)
		}
		for _, d := range []float64{-1, 1} {
			p := W.At(-0.42, d*0.07, 0.24)
			m.LatheAxis(p.O, v3(0, 0, 1), 0.16, [][2]float64{{0, 0.035}, {0.1, 0.05}, {0.9, 0.05}, {1, 0.03}}, 12, hexc(0x9a3a1e), true)
			m.LatheAxis(p.O.Add(v3(0, 0, 0.1)), v3(0, 0, 1), 0.02, [][2]float64{{0, 0.052}, {1, 0.052}}, 12, hexc(0xd9a521), false)
		}
		m.Tube(v3(-0.42, 0, 0.38), gt.P(-0.04, 0, -0.02), 0.01, 6, hexc(0x2a2a28))
		m.SetMat(MatPaint)
		sf := gt.At(0.05, 0, 0.045)
		m.BevelBox(sf, 0.006, 0.07, 0.03, 0.003, dk, paint)
		m.Face(pc, sf.P(0.0065, -0.06, 0.0), sf.P(0.0065, 0.06, 0.0), sf.P(0.0065, 0.06, 0.015), sf.P(0.0065, -0.06, 0.015))
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff8a20), gt.P(0.24, 0, -0.01), 0.01)
		if fire {
			for i := 0; i < 5; i++ {
				m.GlowDot(hexc(0xff7a22).Mix(hexc(0xfff0b0), 0.5-float64(i)*0.1), gt.P(0.27+float64(i)*0.07, 0, -float64(i)*0.01), 0.025+float64(i)*0.014)
			}
		}
	case 4:
		m.SetMat(MatMetal)
		cage := hhlUGun
		for _, d := range []float64{-1, 1} {
			m.Tube(v3(0.1, d*0.16, 0.3), v3(0.04, d*0.15, 0.44), 0.01, 6, cage)
			m.Tube(v3(0.04, d*0.15, 0.44), v3(-0.3, d*0.15, 0.44), 0.01, 6, cage)
			m.Tube(v3(-0.3, d*0.15, 0.44), v3(-0.44, d*0.15, 0.28), 0.01, 6, cage)
			m.Tube(v3(-0.12, d*0.16, 0.24), v3(-0.12, d*0.15, 0.44), 0.01, 6, cage)
		}
		for _, x := range []float64{0.04, -0.12, -0.3} {
			m.Tube(v3(x, -0.15, 0.44), v3(x, 0.15, 0.44), 0.01, 6, cage)
		}
		m.SetMat(MatFlat)
		m.Wheel(W, v3(-0.3, 0, 0.32), 0.09, 0.06, 12, hhlUTire, hhlUSteel.Scale(0.8))
		m.SetMat(MatMetal)
		m.Tube(v3(-0.42, -0.12, 0.28), v3(-0.45, -0.13, 0.62), 0.004, 4, hhlUGun)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xfff2c8), v3(0.05, -0.1, 0.45), 0.014)
		m.GlowDot(hexc(0xfff2c8), v3(0.05, 0.1, 0.45), 0.014)
		m.SetMat(MatPaint)
		m.Face(pc, v3(-0.32, -0.12, 0.452), v3(-0.18, -0.12, 0.452), v3(-0.18, 0.12, 0.452), v3(-0.32, 0.12, 0.452))
		m.Face(pc, v3(-0.32, 0.12, 0.452), v3(-0.18, 0.12, 0.452), v3(-0.18, -0.12, 0.452), v3(-0.32, -0.12, 0.452))
	}
	m.SetMat(MatPaint)
}

func xhuWallMask(mask int) int {
	if mask&255 == 0 {
		return 1 | 4
	}
	return mask
}

func xhuUWallHD(m *Mesh, pc RGB, mask int, fort bool) {
	m.ZBuf = true
	h := 0.8
	if fort {
		h = 1.05
	}
	paint, dk, lt := hhlUOlive, hhlUOliveD, hhlUOliveL
	W := WorldFrame()
	m.SetMat(MatFerro)
	m.BevelBox(W.At(0.5, 0.5, 0.04), 0.2, 0.2, 0.04, 0.015, hhlUConc, hhlUConc)
	m.SetMat(MatPaint)
	m.LoftF(W.At(0.5, 0.5, 0.08).Pitch(math.Pi/2), []float64{0, h - 0.05, h + 0.02}, [][][2]float64{secOctC(0.3, 0.3, 0.07), secOctC(0.25, 0.25, 0.06), secOctC(0.22, 0.22, 0.05)}, paint, true)
	m.SetMat(MatFlat)
	m.GlowDot(hhlUAmber, v3(0.5, 0.5, h+0.12), 0.03)
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		ax, ay := float64(dirs8[d][0])*0.5, float64(dirs8[d][1])*0.5
		l := math.Hypot(ax, ay)
		dir := v3(ax/l, ay/l, 0)
		side := v3(-dir.Y, dir.X, 0)
		mid := v3(0.5+ax/2, 0.5+ay/2, 0)
		f := Frame{mid, dir, side, v3(0, 0, 1)}
		m.SetMat(MatFerro)
		m.BevelBox(f.At(0, 0, 0.04), l/2, 0.17, 0.04, 0.012, hhlUConc.Scale(0.95), hhlUConc)
		m.SetMat(MatPaint)
		m.Extrude(Frame{mid, side, dir.Mul(-1), v3(0, 0, 1)}, [][2]float64{{-0.13, 0.08}, {0.13, 0.08}, {0.09, h}, {-0.09, h}}, -l/2, l/2, 0.012, paint, lt)
		for _, s := range []float64{-1, 1} {
			n := side.Mul(s).Add(v3(0, 0, 0.18)).Norm()
			p := func(x, z float64) V3 {
				k := (z - 0.08) / (h - 0.08)
				return mid.Add(dir.Mul(x)).Add(side.Mul(s * (0.13 - 0.04*k + 0.002))).Add(v3(0, 0, z))
			}
			nx := max(1, int(l/0.25))
			for i := 1; i < nx; i++ {
				x := -l/2 + l*float64(i)/float64(nx)
				m.Groove(p(x, 0.12), p(x, h-0.06), n, 0.008, dk)
			}
			m.Face(pc, p(-l/2+0.02, h*0.55), p(l/2-0.02, h*0.55), p(l/2-0.02, h*0.62), p(-l/2+0.02, h*0.62))
			hhlRivets(m, p(-l/2+0.05, h-0.08), p(l/2-0.05, h-0.08), n, 0.08, 0.008, dk)
		}
		m.BevelBox(f.At(0, 0, h+0.01), l/2, 0.1, 0.015, 0.006, dk, paint)
		hhlHazard(m, Frame{mid.Add(side.Mul(0.135)), dir, side, v3(0, 0, 1)}, -l/2+0.02, l/2-0.02, 0.085, 0.12, 0.0, max(4, int(l*12)))
		if fort {
			m.SetMat(MatMetal)
			for _, x := range []float64{-l / 4, l / 4} {
				b := mid.Add(dir.Mul(x)).Add(v3(0, 0, h+0.02))
				m.Tube(b, b.Add(v3(0, 0, 0.15)), 0.008, 4, hhlUGun)
			}
			m.Tube(mid.Add(dir.Mul(-l/2)).Add(v3(0, 0, h+0.14)), mid.Add(dir.Mul(l/2)).Add(v3(0, 0, h+0.14)), 0.004, 4, hhlUGun)
			m.Tube(mid.Add(dir.Mul(-l/2)).Add(v3(0, 0, h+0.08)), mid.Add(dir.Mul(l/2)).Add(v3(0, 0, h+0.08)), 0.004, 4, hhlUGun)
		}
	}
	m.SetMat(MatPaint)
}

func xhuUGateHD(m *Mesh, pc RGB, axis int, open, fort bool) {
	m.ZBuf = true
	L := float64(gateLen(BGate))
	h := 1.1
	if fort {
		h = 1.35
	}
	paint, dk, lt := hhlUOlive, hhlUOliveD, hhlUOliveL
	f := Frame{v3(0, 0.5, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	if axis == 1 {
		f = Frame{v3(0.5, 0, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	}
	m.SetMat(MatFerro)
	m.BevelBox(f.At(L/2, 0, 0.03), L/2-0.02, 0.3, 0.03, 0.01, hhlUConc.Scale(0.95), hhlUConc)
	for _, x := range []float64{0.4, L - 0.4} {
		m.SetMat(MatPaint)
		up := f.At(x, 0, 0.06).Pitch(math.Pi / 2)
		m.LoftF(up, []float64{0, h * 0.85, h + 0.1}, [][][2]float64{secOctC(0.62, 0.55, 0.15), secOctC(0.56, 0.5, 0.13), secOctC(0.5, 0.45, 0.12)}, paint, true)
		for _, s := range []float64{-1, 1} {
			m.Face(pc, f.P(x-0.2, s*0.276, h*0.5), f.P(x+0.2, s*0.276, h*0.5), f.P(x+0.2, s*0.272, h*0.58), f.P(x-0.2, s*0.272, h*0.58))
		}
		m.SetMat(MatFlat)
		m.GlowDot(hhlUAmber, f.P(x, 0, h+0.2), 0.035)
		if fort {
			m.SetMat(MatMetal)
			m.Tube(f.P(x, 0, h+0.16), f.P(x+0.25, 0.1, h+0.2), 0.015, 6, hhlUGun)
		}
	}
	m.SetMat(MatPaint)
	m.BevelBox(f.At(L/2, 0, h-0.06), L/2-0.6, 0.2, 0.08, 0.02, dk, paint)
	hhlHazard(m, Frame{f.P(L/2, 0.201, 0), f.X, f.Y, f.Z}, -(L/2 - 0.65), L/2-0.65, h-0.12, h-0.02, 0.0, 16)
	hhlHazard(m, Frame{f.P(L/2, -0.201, 0), f.X.Mul(-1), f.Y.Mul(-1), f.Z}, -(L/2 - 0.65), L/2-0.65, h-0.12, h-0.02, 0.0, 16)
	dz := 0.0
	if open {
		dz = h - 0.3
	}
	dh := h - 0.2 - dz*0.98
	if dh > 0.02 {
		m.SetMat(MatMetal)
		m.BevelBox(f.At(L/2, 0, 0.06+dz+dh/2), L/2-0.62, 0.08, dh/2, 0.01, hhlUSteel.Scale(0.75), hhlUSteel)
		nz := max(2, int(dh/0.1))
		for i := 1; i < nz; i++ {
			z := 0.06 + dz + dh*float64(i)/float64(nz)
			for _, s := range []float64{-1, 1} {
				m.Groove(f.P(0.64, s*0.081, z), f.P(L-0.64, s*0.081, z), f.Y.Mul(s), 0.01, hexc(0x3a3c3a))
			}
		}
		for _, s := range []float64{-1, 1} {
			zc := 0.06 + dz + dh*0.5
			m.Face(pc, f.P(L/2-0.4, s*0.082, zc-0.03), f.P(L/2+0.4, s*0.082, zc-0.03), f.P(L/2+0.4, s*0.082, zc+0.03), f.P(L/2-0.4, s*0.082, zc+0.03))
		}
	}
	_ = lt
	m.SetMat(MatPaint)
}

func xpcScaleSec(pts [][2]float64, k float64) [][2]float64 {
	out := make([][2]float64, len(pts))
	for i, q := range pts {
		out[i] = [2]float64{q[0] * k, q[1] * k}
	}
	return out
}

func xpcArmor(m *Mesh, path []V3, up V3, sec func(t float64) [][2]float64, n int, gap float64, col, core RGB) {
	N := len(path)
	tAt := func(i int) float64 {
		return float64(i) / float64(N-1)
	}
	m.SweepF(path, up, func(i int, t float64) [][2]float64 {
		return xpcScaleSec(sec(t), 0.9)
	}, core, true)
	for k := 0; k < n; k++ {
		a := float64(k)/float64(n) + gap*0.5
		b := float64(k+1)/float64(n) - gap*0.5
		if k == 0 {
			a = 0
		}
		if k == n-1 {
			b = 1
		}
		i0 := int(math.Round(a * float64(N-1)))
		i1 := int(math.Round(b * float64(N-1)))
		if i1-i0 < 1 {
			continue
		}
		m.SweepF(path[i0:i1+1], up, func(i int, _ float64) [][2]float64 {
			return sec(tAt(i0 + i))
		}, col, true)
	}
}

func xpcSpike(m *Mesh, a, b V3, w float64, col RGB) {
	path := []V3{a, a.Add(b.Sub(a).Mul(0.5)), b}
	m.SweepF(path, v3(0, 0, 1), func(i int, t float64) [][2]float64 {
		r := w * (1 - t*0.97)
		return [][2]float64{{0, -r * 0.8}, {r, 0}, {0, r * 0.8}, {-r, 0}}
	}, col, true)
}

func xsaHouse(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	z0 := xsaPlinth(m, st, s/2, s/2, s*0.9, s*0.9)
	cx, cy := s*0.47, s*0.5
	hx, hy, in := 0.66, 0.62, 0.09
	z1 := z0 + 0.6 + 0.04*st.Age
	zt := xsaBlock(m, st, cx, cy, hx, hy, z0, z1, in)
	fx := xsaFace(cx, cy, hx, hy, z0, z1, in, 0)
	fy := xsaFace(cx, cy, hx, hy, z0, z1, in, 1)
	xsaDoor(m, st, fx, -0.18, 0.28, 0.38)
	xsaSlit(m, st, fx, 0.32, 0.36, 0.3, 0.06)
	xsaSlit(m, st, fy, 0.25, 0.38, 0.5, 0.06)
	xsaEmblem(m, st, fy, -0.32, 0.3, 0.12)
	xsaBanner(m, st, fx, 0.32, 0.55, 0.12, 0.22)
	zr := xsaRoofCap(m, st, cx-0.08, cy, 0.34, 0.3, zt, 0.2)
	xsaMast(m, st, v3(cx-0.3, cy-0.36, zt), 0.42)
	xsaLamp(m, v3(cx+hx-in, cy+hy-in, zt+0.02))
	xsaLamp(m, v3(cx+hx-in, cy-hy+in, zt+0.02))
	_ = zr
	if st.A >= 1 {
		xsaVent(m, st, v3(cx+0.38, cy+0.32, zt), 0.1, 0.08)
	}
	if st.A >= 2 {
		z2 := xsaBlock(m, st, cx-0.35, cy-0.62, 0.3, 0.22, z0, z0+0.38, 0.05)
		xsaVent(m, st, v3(cx-0.35, cy-0.62, z2), 0.08, 0.06)
	}
	if st.K != 2 {
		hs1Crates(m, v3(s*0.86, s*0.2, z0), st.Edge.Scale(1.3))
	}
}

func xsaMill(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	z0 := xsaPlinth(m, st, s/2, s/2, s*0.92, s*0.92)
	cx, cy := s*0.38, s*0.5
	hx, hy, in := 0.5, 0.7, 0.08
	z1 := z0 + 0.62 + 0.04*st.Age
	zt := xsaBlock(m, st, cx, cy, hx, hy, z0, z1, in)
	fx := xsaFace(cx, cy, hx, hy, z0, z1, in, 0)
	fy := xsaFace(cx, cy, hx, hy, z0, z1, in, 1)
	xsaDoor(m, st, fy, 0.05, 0.5, 0.4)
	xsaSlit(m, st, fx, 0, 0.4, 0.8, 0.06)
	xsaEmblem(m, st, fx, -0.4, 0.22, 0.11)
	xsaVent(m, st, v3(cx-0.1, cy+0.2, zt), 0.16, 0.12)
	xsaVent(m, st, v3(cx-0.1, cy-0.25, zt), 0.12, 0.1)
	xsaMast(m, st, v3(cx-0.25, cy-0.5, zt), 0.35)
	xsaLamp(m, v3(cx+hx-in, cy+hy-in, zt+0.02))
	th := 0.9 + 0.06*st.Age
	for i, y := range []float64{0.5, 1.22} {
		p := v3(1.5, y, z0)
		xsaTank(m, st, p, 0.24, th-float64(i)*0.1)
		m.SetMat(MatMetal)
		m.Tube(p.Add(v3(-0.2, 0, th*0.75)), v3(cx+hx-in*0.8, y, z0+0.5), 0.03, 8, st.Edge)
		m.SetMat(MatPaint)
	}
	m.BevelBox(xsaW().At(1.5, 0.86, z0+0.03), 0.3, 0.68, 0.03, 0.01, st.Edge, st.Edge)
	if st.K == 2 {
		xsaBanner(m, st, fx, 0.42, 0.55, 0.12, 0.22)
	} else {
		xsaBanner(m, st, fy, -0.45, 0.55, 0.12, 0.22)
	}
}

func xsaLumber(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	W := xsaW()
	z0 := xsaPlinth(m, st, s/2, s/2, s*0.92, s*0.92)
	cx, cy := s*0.3, s*0.36
	zt := xsaBlock(m, st, cx, cy, 0.36, 0.42, z0, z0+0.62+0.04*st.Age, 0.06)
	fx := xsaFace(cx, cy, 0.36, 0.42, z0, z0+0.62, 0.06, 0)
	xsaDoor(m, st, fx, 0.1, 0.22, 0.34)
	xsaSlit(m, st, fx, -0.22, 0.42, 0.18, 0.05)
	xsaLamp(m, v3(cx+0.3, cy+0.36, zt+0.02))
	rz := z0 + 0.72
	px0, px1, py0, py1 := 0.75, 1.75, 0.95, 1.75
	m.SetMat(MatMetal)
	for _, x := range []float64{px0, px1} {
		for _, y := range []float64{py0, py1} {
			m.BevelBox(W.At(x, y, (z0+rz)/2), 0.035, 0.035, (rz-z0)/2, 0.01, st.Edge, st.Edge)
		}
	}
	m.SetMat(MatPaint)
	roof := ternRGB(st.K == 2, st.Wall, st.Wall2)
	m.Extrude(Frame{v3(0, (py0+py1)/2, rz), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{px0 - 0.12, 0}, {px1 + 0.15, 0}, {px1 + 0.1, 0.06}, {px0 - 0.08, 0.1}}, -(py1-py0)/2-0.12, (py1-py0)/2+0.12, 0.015, roof, roof.Scale(1.05))
	m.BevelBox(W.At((px0+px1)/2, py1+0.12, rz+0.03), (px1-px0)/2+0.12, 0.012, 0.03, 0.006, ternRGB(st.K == 2, st.Trim, st.Band), st.Band)
	if st.K == 2 {
		m.Glow(xsaRed, v3(px1+0.155, py0-0.1, rz+0.02), v3(px1+0.155, py1+0.1, rz+0.02), v3(px1+0.155, py1+0.1, rz+0.04), v3(px1+0.155, py0-0.1, rz+0.04))
	}
	gp := v3(1.5, 0.45, z0+0.22)
	sn := ternRGB(st.K == 2, st.Wall2, hexc(0xd8dce0))
	m.LatheAxis(gp.Add(v3(-0.32, 0, 0)), v3(1, 0, 0), 0.64, [][2]float64{{0, 0.16}, {0.08, 0.2}, {0.92, 0.2}, {1, 0.16}}, 16, sn, true)
	for _, t := range []float64{-0.18, 0, 0.18} {
		m.LatheAxis(gp.Add(v3(t-0.015, 0, 0)), v3(1, 0, 0), 0.03, [][2]float64{{0, 0.205}, {1, 0.205}}, 16, st.Edge, false)
	}
	gl := ternRGB(st.K == 2, xsaRed, hexc(0x9ad8ff))
	m.Glow(gl, gp.Add(v3(-0.25, 0.205, -0.05)), gp.Add(v3(0.25, 0.205, -0.05)), gp.Add(v3(0.25, 0.205, 0.03)), gp.Add(v3(-0.25, 0.205, 0.03)))
	m.BevelBox(W.At(gp.X, gp.Y, z0+0.04), 0.3, 0.16, 0.04, 0.01, st.Edge, st.Edge)
	m.LatheAxis(gp.Add(v3(0, 0, 0.16)), v3(0, 0, 1), 0.16, [][2]float64{{0, 0.06}, {1, 0.15}}, 8, st.Edge, true)
	xsaStack(m, st, v3(0.55, 0.28, zt), 0.07, 0.5)
	m.SetMat(MatRock)
	cc := hexc(0x3a3430)
	for i := 0; i < 7; i++ {
		a := float64(i) * 2.4
		x := 1.15 + 0.25*math.Cos(a)*float64(i%3)/2
		y := 1.38 + 0.2*math.Sin(a)*float64(i%3)/2
		r := 0.11 - 0.008*float64(i)
		m.rock(x, y, z0, r, r*1.2, a, 6, cc.Scale(0.9+0.05*float64(i%3)), i+3)
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(1.55, 1.35, z0+0.1), 0.18, 0.12, 0.05, 0.015, st.Edge, st.Wall2)
	for i := 0; i < 3; i++ {
		m.SetMat(MatRock)
		m.rock(1.5+0.07*float64(i), 1.33, z0+0.15, 0.06, 0.06, float64(i), 5, cc, 11+i)
	}
	m.SetMat(MatPaint)
	xsaBanner(m, st, fx, -0.24, 0.32, 0.1, 0.18)
}

func xsaMining(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	z0 := xsaPlinth(m, st, s/2, s/2, s*0.92, s*0.92)
	cx, cy := s*0.36, s*0.46
	hx, hy, in := 0.48, 0.62, 0.08
	z1 := z0 + 0.55 + 0.04*st.Age
	zt := xsaBlock(m, st, cx, cy, hx, hy, z0, z1, in)
	fx := xsaFace(cx, cy, hx, hy, z0, z1, in, 0)
	fy := xsaFace(cx, cy, hx, hy, z0, z1, in, 1)
	xsaDoor(m, st, fy, 0.0, 0.36, 0.34)
	xsaSlit(m, st, fx, 0.25, 0.36, 0.4, 0.05)
	xsaEmblem(m, st, fx, -0.3, 0.26, 0.11)
	cp := v3(cx-0.05, cy-0.1, zt)
	m.LatheAxis(cp, v3(0, 0, 1), 0.08, [][2]float64{{0, 0.24}, {1, 0.2}}, 14, st.Edge, true)
	gh := 0.38 + 0.04*st.Age
	m.SetMat(MatCrystal)
	cr := ternRGB(st.K == 2, hexc(0xff5040), hexc(0x60b8ff))
	for i := 0; i < 4; i++ {
		a := float64(i) * 1.7
		b := cp.Add(v3(math.Cos(a)*0.05, math.Sin(a)*0.05, 0.09))
		t := b.Add(v3(math.Cos(a)*0.05, math.Sin(a)*0.05, gh*(0.55+0.1*float64(i%2))))
		k0 := len(m.cur.F)
		m.LatheAxis(b, t.Sub(b).Norm(), t.Sub(b).Len(), [][2]float64{{0, 0.04}, {0.7, 0.045}, {1, 0}}, 6, cr, true)
		for j := k0; j < len(m.cur.F); j++ {
			m.cur.F[j].Glow = true
		}
	}
	m.SetMat(MatGlass)
	k0 := len(m.cur.F)
	m.LatheAxis(cp.Add(v3(0, 0, 0.08)), v3(0, 0, 1), gh, [][2]float64{{0, 0.17}, {0.85, 0.17}, {1, 0.1}}, 14, hexc(0x9ab8d0), true)
	for i := k0; i < len(m.cur.F); i++ {
		m.cur.F[i].Alpha = 0.4
	}
	m.SetMat(MatPaint)
	m.LatheAxis(cp.Add(v3(0, 0, 0.08+gh)), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.12}, {1, 0.08}}, 12, st.Edge, true)
	hp := v3(1.55, 1.42, z0)
	m.SetMat(MatMetal)
	for _, a := range []float64{-1, 1} {
		for _, b := range []float64{-1, 1} {
			m.Tube(hp.Add(v3(a*0.14, b*0.14, 0)), hp.Add(v3(a*0.14, b*0.14, 0.42)), 0.014, 4, st.Edge)
		}
	}
	m.SetMat(MatPaint)
	hc := ternRGB(st.K == 0, xsaYellow, st.Wall2)
	m.LoftF(Frame{hp.Add(v3(0, 0, 0.32)), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}, []float64{0, 0.3}, [][][2]float64{secOctC(0.12, 0.12, 0.02), secOctC(0.42, 0.42, 0.06)}, hc, true)
	cf := FrameAlong(hp.Add(v3(-0.1, -0.15, 0.25)), v3(cx+hx-0.05, cy+0.2, z0+0.48), v3(0, 0, 1))
	cl := v3(cx+hx-0.05, cy+0.2, z0+0.48).Sub(hp.Add(v3(-0.1, -0.15, 0.25))).Len()
	m.BevelBox(cf.At(cl/2, 0, 0), cl/2, 0.07, 0.025, 0.008, st.Edge, hexc(0x2a2a2c))
	for i := 0; i < 4; i++ {
		x := cl * (0.15 + 0.2*float64(i))
		m.SetMat(MatRock)
		m.rock(cf.P(x, 0, 0.03).X, cf.P(x, 0, 0.03).Y, cf.P(x, 0, 0.03).Z, 0.035, 0.03, float64(i), 5, hexc(0x8a8680), i+21)
	}
	for i := 0; i < 6; i++ {
		a := float64(i) * 2.1
		r := 0.12 - 0.012*float64(i)
		m.rock(1.5+0.2*math.Cos(a)*float64(i%3)/2, 0.5+0.2*math.Sin(a)*float64(i%3)/2, z0, r, r*1.1, a, 6, hexc(0x8a8680).Scale(0.9+0.06*float64(i%3)), i+31)
	}
	m.SetMat(MatPaint)
	xsaCrane(m, st, v3(cx-0.3, cy+0.4, zt), 0.3, 0.5, 0.6)
	xsaLamp(m, v3(cx+hx-in, cy-hy+in, zt+0.02))
}

func xsaMechFactory(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	W := xsaW()
	z0 := xsaPlinth(m, st, s/2, s/2, s*0.95, s*0.95)
	cx, cy := s*0.44, s*0.42
	hx, hy, in := 1.08, 1.0, 0.14
	z1 := z0 + 1.25 + 0.08*st.Age
	zt := xsaBlock(m, st, cx, cy, hx, hy, z0, z1, in)
	fx := xsaFace(cx, cy, hx, hy, z0, z1, in, 0)
	fy := xsaFace(cx, cy, hx, hy, z0, z1, in, 1)
	dw, dh := 1.1, 0.88
	fr := ternRGB(st.K == 2, st.Trim, st.Edge)
	m.BevelBox(fx.At(0, 0.025, dh/2+0.02), dw/2+0.07, 0.035, dh/2+0.05, 0.02, fr, fr)
	m.SetMat(MatFlat)
	m.BevelBox(fx.At(0, 0.04, dh/2), dw/2, 0.03, dh/2, 0.01, xsaBlk, xsaBlk)
	m.SetMat(MatPaint)
	m.BevelBox(fx.At(0, 0.07, dh*0.72), dw/2-0.01, 0.012, dh*0.28, 0.006, st.Wall2, st.Wall2)
	for i := 0; i < 5; i++ {
		z := dh*0.46 + float64(i)*dh*0.1
		m.Groove(fx.P(-dw/2+0.02, 0.083, z), fx.P(dw/2-0.02, 0.083, z), fx.Y, 0.012, st.Dark)
	}
	m.SetMat(MatMetal)
	for _, y := range []float64{-0.22, 0.22} {
		p := fx.P(y, -0.15, 0.02)
		m.Tube(p, p.Add(v3(0, 0, 0.42)), 0.04, 8, hexc(0x6a6e74))
		m.LatheAxis(p, v3(0, 0, 1), 0.04, [][2]float64{{0, 0.09}, {1, 0.07}}, 10, hexc(0x5a5e64), true)
	}
	m.SetMat(MatPaint)
	if st.K != 2 {
		m.SetMat(MatFlat)
		for i := 0; i < 6; i++ {
			a := -dw/2 + float64(i)*dw/6
			col := ternRGB(i%2 == 0, xsaYellow, xsaBlk)
			m.Face(col, fx.P(a, 0.09, 0.005), fx.P(a+dw/6, 0.09, 0.005), fx.P(a+dw/6+0.03, 0.2, 0.002), fx.P(a+0.03, 0.2, 0.002))
		}
		m.SetMat(MatPaint)
	} else {
		m.Glow(xsaRed, fx.P(-dw/2, 0.065, dh+0.06), fx.P(dw/2, 0.065, dh+0.06), fx.P(dw/2, 0.065, dh+0.085), fx.P(-dw/2, 0.065, dh+0.085))
	}
	for _, d := range []float64{-1, 1} {
		xsaBanner(m, st, fx, d*0.78, 1.0+0.06*st.Age, 0.18, 0.46)
	}
	xsaSlit(m, st, fx, 0, dh+0.2, 1.3, 0.06)
	xsaEmblem(m, st, fy, -0.3, 0.75, 0.2)
	xsaSlit(m, st, fy, 0.35, 0.95, 0.9, 0.06)
	xsaSlit(m, st, fy, 0.35, 0.72, 0.9, 0.06)
	xsaDoor(m, st, fy, 0.55, 0.26, 0.38)
	xsaRoofCap(m, st, cx-0.25, cy-0.1, 0.5, 0.55, zt, 0.32)
	for _, p := range []V3{v3(cx+0.55, cy+0.45, zt), v3(cx+0.55, cy-0.45, zt)} {
		m.LatheAxis(p, v3(0, 0, 1), 0.07, [][2]float64{{0, 0.2}, {1, 0.19}}, 16, st.Edge, false)
		m.SetMat(MatGrate)
		m.LatheAxis(p.Add(v3(0, 0, 0.06)), v3(0, 0, 1), 0.006, [][2]float64{{0, 0.19}, {1, 0.19}}, 16, hexc(0x2a2c30), true)
		m.SetMat(MatPaint)
		for k := 0; k < 3; k++ {
			a := float64(k)*2*math.Pi/3 + 0.3
			m.BevelBox(Frame{p.Add(v3(0, 0, 0.068)), v3(math.Cos(a), math.Sin(a), 0), v3(-math.Sin(a), math.Cos(a), 0), v3(0, 0, 1)}.At(0.09, 0, 0), 0.08, 0.025, 0.004, 0.002, st.Edge, st.Wall2)
		}
	}
	xsaMast(m, st, v3(cx-0.7, cy+0.6, zt), 0.5+0.06*st.Age)
	for _, a := range []float64{-1, 1} {
		xsaLamp(m, v3(cx+hx-in, cy+a*(hy-in), zt+0.02))
	}
	gy := s * 0.9
	gz := z0 + 1.15 + 0.06*st.Age
	sn := ternRGB(st.K == 0, xsaYellow.Scale(0.9), ternRGB(st.K == 1, hexc(0x6e6e52), st.Wall2))
	m.SetMat(MatMetal)
	for _, x := range []float64{0.35, 2.45} {
		m.BevelBox(W.At(x, gy, (z0+gz)/2), 0.04, 0.04, (gz-z0)/2, 0.01, sn, sn)
		m.BevelBox(W.At(x, gy, z0+0.04), 0.1, 0.1, 0.04, 0.01, st.Edge, st.Edge)
	}
	m.BevelBox(W.At(1.4, gy, gz+0.04), 1.15, 0.05, 0.045, 0.012, sn, sn)
	m.BevelBox(W.At(1.7, gy, gz-0.02), 0.08, 0.08, 0.04, 0.01, st.Edge, st.Edge)
	m.Tube(v3(1.7, gy, gz-0.06), v3(1.7, gy, z0+0.62), 0.006, 4, hs1Gun)
	m.SetMat(MatPaint)
	lg := hexc(0x8e9298)
	m.BevelBox(W.At(1.7, gy, z0+0.5), 0.07, 0.06, 0.12, 0.02, lg, lg)
	m.SetMat(MatMetal)
	m.Tube(v3(1.7, gy, z0+0.38), v3(1.7, gy, z0+0.18), 0.03, 8, hexc(0x5a5e64))
	m.SetMat(MatPaint)
	if st.A >= 2 {
		xsaDish(m, st, v3(cx-0.65, cy-0.55, zt), 0.18, 0.2, v3(0.6, 0.5, 0.6))
	}
}

func xsaHeavyFactory(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	W := xsaW()
	z0 := xsaPlinth(m, st, s/2, s/2, s*0.96, s*0.96)
	cx, cy := s*0.42, s*0.42
	hx, hy, in := 1.4, 1.4, 0.16
	z1 := z0 + 1.15 + 0.08*st.Age
	zt := xsaBlock(m, st, cx, cy, hx, hy, z0, z1, in)
	fx := xsaFace(cx, cy, hx, hy, z0, z1, in, 0)
	fy := xsaFace(cx, cy, hx, hy, z0, z1, in, 1)
	dw, dh := 1.5, 0.82
	fr := ternRGB(st.K == 2, st.Trim, st.Edge)
	m.BevelBox(fx.At(0.1, 0.025, dh/2+0.02), dw/2+0.08, 0.035, dh/2+0.06, 0.02, fr, fr)
	m.SetMat(MatFlat)
	m.BevelBox(fx.At(0.1, 0.04, dh/2), dw/2, 0.03, dh/2, 0.01, xsaBlk, xsaBlk)
	m.SetMat(MatPaint)
	m.BevelBox(fx.At(0.1, 0.07, dh*0.88), dw/2-0.01, 0.014, dh*0.12, 0.006, st.Wall2, st.Wall2)
	m.SetMat(MatMetal)
	bp := fx.P(0.1, -0.3, 0.32)
	m.Tube(bp, bp.Add(fx.Y.Mul(0.55)).Add(v3(0, 0, 0.12)), 0.05, 10, hexc(0x4a4e54))
	m.SetMat(MatPaint)
	m.BevelBox(Frame{fx.P(0.1, -0.35, 0.15), fx.X, fx.Y, fx.Z}, 0.25, 0.2, 0.15, 0.03, st.Wall2, st.Wall2)
	for _, d := range []float64{-1, 1} {
		xsaBanner(m, st, fx, 0.1+d*1.0, 0.95+0.06*st.Age, 0.2, 0.5)
	}
	xsaSlit(m, st, fx, 0.1, dh+0.18, 1.8, 0.06)
	xsaEmblem(m, st, fy, -0.6, 0.62, 0.24)
	for _, z := range []float64{0.55, 0.8} {
		xsaSlit(m, st, fy, 0.45, z, 1.2, 0.06)
	}
	xsaDoor(m, st, fy, 0.95, 0.3, 0.4)
	z2 := xsaRoofCap(m, st, cx-0.55, cy-0.1, 0.6, 0.9, zt, 0.42+0.04*st.Age)
	_ = z2
	for i, y := range []float64{cy - 0.95, cy - 0.45} {
		xsaStack(m, st, v3(cx-0.8, y, zt), 0.11, 0.85+0.1*float64(i)+0.08*st.Age)
	}
	xsaVent(m, st, v3(cx+0.6, cy+0.7, zt), 0.2, 0.15)
	xsaVent(m, st, v3(cx+0.6, cy-0.6, zt), 0.2, 0.15)
	xsaCrane(m, st, v3(cx+0.35, cy-0.95, zt), 0.85+0.08*st.Age, 0.95, 1.25)
	for _, a := range []float64{-1, 1} {
		xsaLamp(m, v3(cx+hx-in, cy+a*(hy-in), zt+0.02))
	}
	for i, p := range []V3{v3(3.45, 3.0, z0), v3(3.0, 3.5, z0)} {
		xsaTank(m, st, p, 0.22, 0.75-0.12*float64(i))
	}
	tp := v3(3.55, 0.75, z0)
	m.BevelBox(W.At(tp.X, tp.Y, tp.Z+0.08), 0.18, 0.22, 0.08, 0.02, st.Edge, st.Wall2)
	m.SetMat(MatMetal)
	m.Tube(tp.Add(v3(-0.1, 0, 0.22)), tp.Add(v3(0.3, 0.0, 0.45)), 0.045, 10, hs1Gun)
	m.LatheAxis(tp.Add(v3(0.22, 0, 0.405)), v3(0.4, 0, 0.23).Norm(), 0.1, [][2]float64{{0, 0.06}, {1, 0.06}}, 10, hs1Gun.Scale(1.2), true)
	m.SetMat(MatPaint)
	_ = math.Pi
}

func xsaAirbase(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	W := xsaW()
	z0 := xsaPlinth(m, st, s/2, s/2, s*0.97, s*0.97)
	cx, cy := 1.0, 1.35
	hx, hy, in := 0.78, 1.05, 0.2
	z1 := z0 + 1.0 + 0.06*st.Age
	zt := xsaBlock(m, st, cx, cy, hx, hy, z0, z1, in)
	fx := xsaFace(cx, cy, hx, hy, z0, z1, in, 0)
	fy := xsaFace(cx, cy, hx, hy, z0, z1, in, 1)
	dw, dh := 1.5, 0.72
	fr := ternRGB(st.K == 2, st.Trim, st.Edge)
	m.BevelBox(fx.At(0, 0.025, dh/2+0.02), dw/2+0.06, 0.035, dh/2+0.05, 0.02, fr, fr)
	m.SetMat(MatFlat)
	m.BevelBox(fx.At(0, 0.04, dh/2), dw/2, 0.03, dh/2, 0.01, xsaBlk, xsaBlk)
	m.SetMat(MatPaint)
	wp := fx.P(0.15, -0.1, 0.4)
	hs3HexWing(m, wp, 1, 0.3, 0.012, hexc(0x5a5e64), hexc(0x1c1e22), st.PC)
	if st.K == 2 {
		m.Glow(xsaRed, fx.P(-dw/2, 0.065, dh+0.06), fx.P(dw/2, 0.065, dh+0.06), fx.P(dw/2, 0.065, dh+0.085), fx.P(-dw/2, 0.065, dh+0.085))
	}
	xsaEmblem(m, st, fy, 0.0, 0.5, 0.18)
	xsaBanner(m, st, fy, -0.55, 0.75, 0.16, 0.4)
	xsaBanner(m, st, fy, 0.55, 0.75, 0.16, 0.4)
	xsaRoofCap(m, st, cx-0.1, cy, 0.35, 0.6, zt, 0.22)
	xsaMast(m, st, v3(cx-0.4, cy-0.7, zt), 0.45)
	for _, a := range []float64{-1, 1} {
		xsaLamp(m, v3(cx+hx-in, cy+a*(hy-in), zt+0.02))
	}
	xsaPad(m, st, 2.95, 1.2, 0.82, z0, st.K == 0)
	xsaPad(m, st, 2.75, 3.0, 0.72, z0, st.K == 0)
	if st.A >= 1 {
		tp := v3(2.95, 1.2, z0+0.32)
		m.SetMat(MatPaint)
		hc := ternRGB(st.K == 2, hexc(0x3c3f45), hexc(0x8e9298))
		m.Sphere(tp.X, tp.Y, tp.Z, 0.13, 14, hc)
		m.SetMat(MatFlat)
		m.LatheAxis(tp.Add(v3(0.1, 0, 0)), v3(1, 0, 0), 0.04, [][2]float64{{0, 0.08}, {1, 0.07}}, 8, hexc(0x161c24), true)
		m.SetMat(MatMetal)
		m.Tube(tp.Add(v3(0, -0.3, 0)), tp.Add(v3(0, 0.3, 0)), 0.03, 8, hc)
		m.SetMat(MatPaint)
		for _, d := range []float64{-1, 1} {
			hs3HexWing(m, tp.Add(v3(0, d*0.3, 0.02)), d, 0.3, 0.01, hc.Scale(0.85), hexc(0x1c1e22), st.PC)
		}
	}
	tp := v3(0.75, 3.15, z0)
	th := 1.7 + 0.15*st.Age
	tc := ternRGB(st.K == 2, st.Wall, st.Wall)
	m.SetMat(MatPaint)
	m.LatheAxis(tp, v3(0, 0, 1), th, [][2]float64{{0, 0.32}, {0.08, 0.24}, {0.2, 0.16}, {1, 0.14}}, 16, tc, true)
	if st.K == 2 {
		m.Glow(xsaRed, tp.Add(v3(0.14, 0.04, th*0.3)), tp.Add(v3(0.14, 0.04, th*0.9)), tp.Add(v3(0.145, 0.0, th*0.9)), tp.Add(v3(0.145, 0.0, th*0.3)))
	} else {
		m.LatheAxis(tp.Add(v3(0, 0, th*0.55)), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.153}, {1, 0.15}}, 16, st.Band, false)
	}
	cz := tp.Z + th
	m.LatheAxis(v3(tp.X, tp.Y, cz), v3(0, 0, 1), 0.3, [][2]float64{{0, 0.14}, {0.2, 0.36}, {0.75, 0.4}, {1, 0.3}}, 18, tc.Scale(1.02), true)
	fva := ternRGB(st.K == 2, xsaRed, st.Win)
	for k := 0; k < 12; k++ {
		a := float64(k) / 12 * 2 * math.Pi
		a2 := a + 0.4
		p := func(an, r, z float64) V3 {
			return v3(tp.X+math.Cos(an)*r, tp.Y+math.Sin(an)*r, z)
		}
		m.Glow(fva, p(a, 0.37, cz+0.08), p(a2, 0.37, cz+0.08), p(a2, 0.405, cz+0.2), p(a, 0.405, cz+0.2))
	}
	m.LatheAxis(v3(tp.X, tp.Y, cz+0.3), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.3}, {1, 0.12}}, 18, st.Edge, true)
	xsaMast(m, st, v3(tp.X, tp.Y, cz+0.38), 0.35)
	if st.A >= 2 {
		xsaDish(m, st, v3(tp.X+0.2, tp.Y-0.1, cz+0.38), 0.08, 0.14, v3(1, -0.5, 0.6))
	}
	_ = W
}

func xsaShipyard(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	W := xsaW()
	dz := 0.14
	m.SetMat(MatMetal)
	for _, x := range []float64{0.3, 1.0, 1.8, 2.6} {
		for _, y := range []float64{0.2, 2.8} {
			m.Tube(v3(x, y, -0.2), v3(x, y, dz), 0.05, 6, st.Edge)
		}
	}
	m.SetMat(MatFerro)
	dc := ternRGB(st.K == 2, hexc(0x2a2c32), hexc(0x6a6e72))
	m.ExtrudeZ(W.At(s/2, s/2, 0), secOctC(s*0.96, s*0.96, 0.2), dz-0.06, dz, 0.02, st.Edge, dc)
	m.SetMat(MatPaint)
	cx := 1.25
	hl := 1.0
	wz := dz + 0.85 + 0.06*st.Age
	xsaBlock(m, st, cx, 0.48, hl, 0.22, dz, wz, 0.08)
	xsaBlock(m, st, cx, 2.12, hl, 0.16, dz, dz+0.28, 0.04)
	rc := ternRGB(st.K == 2, st.Wall, st.Wall2)
	for _, x := range []float64{cx - hl + 0.08, cx, cx + hl - 0.08} {
		m.BevelBox(W.At(x, 2.12, (dz+0.28+wz)/2), 0.06, 0.06, (wz-dz-0.28)/2, 0.015, rc, rc)
	}
	m.BevelBox(W.At(cx, 2.12, wz+0.04), hl+0.04, 0.07, 0.05, 0.015, rc, rc)
	m.Extrude(Frame{v3(cx, 1.3, wz), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-hl - 0.05, 0}, {-0.1, 0}, {-0.1, 0.13}, {-hl, 0.16}}, -0.82, 0.82, 0.02, rc, rc.Scale(1.05))
	for _, x := range []float64{0.25, 0.6, 0.95} {
		m.BevelBox(W.At(cx+x, 1.3, wz+0.05), 0.04, 0.82, 0.04, 0.012, rc, rc.Scale(1.05))
	}
	if st.K == 2 {
		m.Glow(xsaRed, v3(cx-0.1, 2.0, wz+0.135), v3(cx-0.1, 0.6, wz+0.135), v3(cx-0.115, 0.6, wz+0.135), v3(cx-0.115, 2.0, wz+0.135))
	}
	fw := xsaFace(cx, 0.48, hl, 0.22, dz, wz, 0.08, 0)
	xsaEmblem(m, st, fw, 0, 0.5, 0.13)
	xsaSlit(m, st, Frame{v3(cx, 2.2, wz), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0, 0.04, 1.6, 0.035)
	hullc := ternRGB(st.K == 2, hexc(0x2a2c30), hexc(0x9a9ea4))
	hf := Frame{v3(cx-0.1, 1.3, dz+0.05), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.LoftF(hf, []float64{-0.75, 0.2, 0.8}, [][][2]float64{hs3Sec(0.55, 0.3, 0.15, 0.05), hs3Sec(0.5, 0.28, 0.15, 0.05), hs3Sec(0.08, 0.12, 0.1, 0.02)}, hullc, true)
	m.BevelBox(hf.At(-0.4, 0, 0.36), 0.18, 0.12, 0.08, 0.02, hullc.Scale(0.9), hullc)
	m.SetMat(MatMetal)
	for _, x := range []float64{-0.5, 0.0, 0.45} {
		for _, d := range []float64{-1, 1} {
			m.Tube(hf.P(x, d*0.3, 0.1), hf.P(x, d*0.62, 0.35), 0.012, 4, st.Edge)
		}
	}
	m.SetMat(MatPaint)
	xsaCrane(m, st, v3(2.55, 2.55, dz), 0.9+0.08*st.Age, 0.85, -2.2)
	if st.A >= 1 {
		xsaCrane(m, st, v3(2.6, 0.45, dz), 0.75, 0.7, 2.4)
	}
	for _, y := range []float64{0.9, 1.7} {
		m.SetMat(MatMetal)
		m.LatheAxis(v3(2.8, y, dz), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.05}, {0.7, 0.04}, {1, 0.06}}, 8, st.Edge, true)
		m.SetMat(MatPaint)
	}
	lc := ternRGB(st.K == 2, xsaRed, hexc(0xf0f4ff))
	for i := 0; i < 5; i++ {
		m.GlowDot(lc, v3(2.92, 0.3+float64(i)*0.6, dz+0.02), 0.022)
	}
	if st.K != 2 {
		hs1Crates(m, v3(0.4, 2.65, dz), st.Edge.Scale(1.3))
	}
	xsaBanner(m, st, Frame{v3(cx, 2.34, dz), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, -0.5, 0.7, 0.16, 0.36)
	xsaLamp(m, v3(cx+hl, 0.48, wz+0.05))
	xsaLamp(m, v3(cx+hl, 2.12, wz+0.05))
}

func xsaFarm(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	W := xsaW()
	m.SetMat(MatGround)
	m.BevelBox(W.At(s/2, s/2, 0.015), s*0.47, s*0.47, 0.015, 0.008, hexc(0x5a4632), hexc(0x6a5038))
	fc := ternRGB(st.K == 2, st.Base, st.Edge)
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(W.At(s/2, s/2+d*s*0.47, 0.04), s*0.48, 0.035, 0.04, 0.012, fc, fc.Scale(1.15))
		m.BevelBox(W.At(s/2+d*s*0.47, s/2, 0.04), 0.035, s*0.48, 0.04, 0.012, fc, fc.Scale(1.15))
	}
	if st.K == 2 {
		for _, d := range []float64{-1, 1} {
			m.Glow(xsaRed, v3(0.2, s/2+d*s*0.47, 0.082), v3(s-0.2, s/2+d*s*0.47, 0.082), v3(s-0.2, s/2+d*s*0.47+0.012, 0.082), v3(0.2, s/2+d*s*0.47+0.012, 0.082))
		}
	}
	n := 5
	for i := 0; i < n; i++ {
		x := 0.45 + float64(i)*(s-0.9)/float64(n-1)
		g := hexc(0x4a8a30).Mix(hexc(0x9aaa40), float64(i)/float64(n-1))
		var prof [][2]float64
		prof = append(prof, [2]float64{-0.12, 0.02})
		for k := 0; k <= 6; k++ {
			a := -0.12 + float64(k)*0.04
			h := 0.13 + 0.03*math.Sin(float64(i*7+k)*1.3)
			if k%2 == 1 {
				h = 0.07
			}
			prof = append(prof, [2]float64{a, h})
		}
		prof = append(prof, [2]float64{0.12, 0.02})
		m.SetMat(MatLeaf)
		m.Extrude(Frame{v3(x, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, prof, 0.28, s-0.5, 0.02, g, g.Scale(1.1))
		m.SetMat(MatMetal)
		if i < n-1 {
			xx := x + (s-0.9)/float64(n-1)/2
			m.Tube(v3(xx, 0.28, 0.04), v3(xx, s-0.5, 0.04), 0.018, 6, hexc(0x8a8e94))
		}
	}
	m.SetMat(MatPaint)
	vp := v3(s-0.28, s-0.28, 0.03)
	vc := ternRGB(st.K == 2, st.Wall2, hexc(0xc8c4b8))
	m.LatheAxis(vp, v3(0, 0, 1), 0.85, [][2]float64{{0, 0.11}, {0.1, 0.08}, {0.15, 0.05}, {0.75, 0.045}, {0.8, 0.07}, {0.86, 0.04}, {1, 0.03}}, 12, vc, true)
	for _, t := range []float64{0.3, 0.45, 0.6} {
		m.LatheAxis(vp.Add(v3(0, 0, 0.85*t)), v3(0, 0, 1), 0.025, [][2]float64{{0, 0.075}, {1, 0.06}}, 12, st.Edge, true)
	}
	for k := 0; k < 3; k++ {
		a := float64(k)*2*math.Pi/3 + 0.4
		d := v3(math.Cos(a), math.Sin(a), 0)
		m.BevelBox(Frame{vp.Add(d.Mul(0.09)).Add(v3(0, 0, 0.62)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}, 0.05, 0.006, 0.1, 0.003, vc, vc)
	}
	m.SetMat(MatMetal)
	m.Tube(vp.Add(v3(0, 0, 0.85)), vp.Add(v3(0, 0, 1.05)), 0.008, 4, st.Edge)
	m.SetMat(MatPaint)
	m.GlowDot(ternRGB(st.K == 2, xsaRed, hexc(0x60c0ff)), vp.Add(v3(0.05, 0, 0.5)), 0.02)
	m.BevelBox(W.At(0.3, 0.3, 0.12), 0.14, 0.12, 0.1, 0.02, ternRGB(st.K == 2, st.Wall, st.Wall), st.Wall2)
	m.SetMat(MatMetal)
	m.Tube(v3(0.3, 0.42, 0.06), v3(0.3, s-0.5, 0.04), 0.022, 6, st.Edge)
	m.SetMat(MatPaint)
	xsaLamp(m, v3(0.3, 0.3, 0.24))
}

func xsaWarCenter(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	W := xsaW()
	z0 := xsaPlinth(m, st, s/2, s/2, s*0.95, s*0.95)
	cx, cy := 1.05, 1.15
	hx, hy, in := 0.82, 0.92, 0.12
	z1 := z0 + 0.95 + 0.06*st.Age
	zt := xsaBlock(m, st, cx, cy, hx, hy, z0, z1, in)
	fx := xsaFace(cx, cy, hx, hy, z0, z1, in, 0)
	fy := xsaFace(cx, cy, hx, hy, z0, z1, in, 1)
	xsaDoor(m, st, fx, 0.15, 0.5, 0.5)
	xsaSlit(m, st, fx, 0.15, 0.7, 1.1, 0.05)
	xsaBanner(m, st, fx, -0.6, 0.8, 0.16, 0.4)
	xsaEmblem(m, st, fy, -0.35, 0.55, 0.2)
	xsaSlit(m, st, fy, 0.35, 0.6, 0.7, 0.06)
	xsaSlit(m, st, fy, 0.35, 0.4, 0.7, 0.06)
	xsaRoofCap(m, st, cx-0.2, cy+0.05, 0.4, 0.5, zt, 0.25)
	xsaStack(m, st, v3(cx-0.5, cy-0.55, zt), 0.09, 0.7+0.06*st.Age)
	if st.A >= 1 {
		xsaStack(m, st, v3(cx-0.2, cy-0.6, zt), 0.08, 0.55+0.06*st.Age)
	}
	xsaVent(m, st, v3(cx+0.4, cy-0.45, zt), 0.14, 0.12)
	for _, a := range []float64{-1, 1} {
		xsaLamp(m, v3(cx+hx-in, cy+a*(hy-in), zt+0.02))
	}
	tp := v3(2.35, 2.25, z0)
	m.BevelBox(W.At(tp.X, tp.Y, tp.Z+0.06), 0.3, 0.2, 0.06, 0.02, st.Edge, st.Wall2)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(W.At(tp.X-0.1, tp.Y+d*0.12, tp.Z+0.2), 0.04, 0.02, 0.1, 0.008, st.Edge, st.Edge)
	}
	m.Tube(tp.Add(v3(-0.25, 0, 0.28)), tp.Add(v3(0.45, 0, 0.36)), 0.055, 12, hs1Gun)
	m.LatheAxis(tp.Add(v3(0.35, 0, 0.35)), v3(1, 0, 0.11).Norm(), 0.14, [][2]float64{{0, 0.075}, {0.5, 0.08}, {1, 0.07}}, 12, hs1Gun.Scale(1.2), true)
	m.BevelBox(W.At(tp.X-0.28, tp.Y, tp.Z+0.28), 0.08, 0.1, 0.09, 0.02, hexc(0x4a4e54), hexc(0x5a5e64))
	m.SetMat(MatPaint)
	bp := v3(2.55, 0.55, z0)
	m.BevelBox(W.At(bp.X, bp.Y, bp.Z+0.3).Yaw(0.5), 0.03, 0.22, 0.28, 0.01, hexc(0x6a6a66), hexc(0x7a7a76))
	m.SetMat(MatFlat)
	for i := 0; i < 3; i++ {
		f := W.At(bp.X, bp.Y, bp.Z+0.3).Yaw(0.5)
		m.LatheAxis(f.P(0.031, -0.1+float64(i)*0.1, 0.05*float64(i%2)), f.X, 0.004, [][2]float64{{0, 0.035}, {1, 0.03}}, 8, hexc(0x1a1614), true)
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(bp.X, bp.Y, bp.Z+0.02), 0.12, 0.2, 0.02, 0.006, st.Edge, st.Edge)
}

func xsaSpaceport(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	W := xsaW()
	z0 := xsaPlinth(m, st, s/2, s/2, s*0.97, s*0.97)
	pc := v3(2.45, 1.75, z0)
	pr := 1.3
	m.SetMat(MatFerro)
	padc := ternRGB(st.K == 2, hexc(0x2a2c30), hexc(0x6e7276))
	m.LatheAxis(pc, v3(0, 0, 1), 0.06, [][2]float64{{0, pr}, {1, pr - 0.04}}, 28, padc, true)
	m.SetMat(MatFlat)
	mk := ternRGB(st.K == 2, st.Trim, hexc(0xe0e0d8))
	m.LatheAxis(pc.Add(v3(0, 0, 0.061)), v3(0, 0, 1), 0.002, [][2]float64{{0, pr * 0.82}, {1, pr * 0.82}}, 28, mk, false)
	for k := 0; k < 28; k++ {
		a, b := float64(k)/28*2*math.Pi, float64(k+1)/28*2*math.Pi
		r0, r1 := pr*0.78, pr*0.82
		m.Face(mk, pc.Add(v3(math.Cos(a)*r0, math.Sin(a)*r0, 0.062)), pc.Add(v3(math.Cos(b)*r0, math.Sin(b)*r0, 0.062)), pc.Add(v3(math.Cos(b)*r1, math.Sin(b)*r1, 0.062)), pc.Add(v3(math.Cos(a)*r1, math.Sin(a)*r1, 0.062)))
	}
	m.SetMat(MatPaint)
	lc := ternRGB(st.K == 2, xsaRed, hexc(0xf0f4ff))
	for k := 0; k < 12; k++ {
		a := float64(k) / 12 * 2 * math.Pi
		m.GlowDot(lc, pc.Add(v3(math.Cos(a)*(pr-0.08), math.Sin(a)*(pr-0.08), 0.07)), 0.025)
	}
	hc := ternRGB(st.K == 2, hexc(0x2c2e34), hexc(0x9ea2a8))
	fz := pc.Z + 0.25
	sf := Frame{v3(pc.X, pc.Y, fz), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}.Yaw(0.5)
	m.LoftF(sf, []float64{-0.75, -0.5, 0.3, 0.8}, [][][2]float64{hs3Sec(0.62, 0.3, 0.1, 0.05), hs3Sec(0.7, 0.34, 0.1, 0.06), hs3Sec(0.6, 0.28, 0.08, 0.05), hs3Sec(0.12, 0.08, 0.04, 0.02)}, hc, true)
	m.BevelBox(sf.At(-0.3, 0, 0.32), 0.22, 0.16, 0.08, 0.03, hc.Scale(0.92), hc)
	m.SetMat(MatFlat)
	m.BevelBox(sf.At(-0.1, 0, 0.33), 0.04, 0.12, 0.04, 0.01, hexc(0x162030), hexc(0x162030))
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		ep := sf.P(-0.72, d*0.2, 0.1)
		m.LatheAxis(ep.Add(sf.X.Mul(0.25)), sf.X.Mul(-1), 0.3, [][2]float64{{0, 0.1}, {0.8, 0.11}, {1, 0.09}}, 12, hc.Scale(0.85), true)
		m.GlowDot(ternRGB(st.K == 2, hexc(0xff7a50), hexc(0x9ad0ff)), ep.Sub(sf.X.Mul(0.06)), 0.06)
		m.SetMat(MatMetal)
		m.Tube(sf.P(0.2, d*0.25, -0.05), sf.P(0.25, d*0.32, -0.25), 0.02, 6, st.Edge)
		m.Tube(sf.P(-0.45, d*0.28, -0.05), sf.P(-0.5, d*0.36, -0.25), 0.02, 6, st.Edge)
		m.SetMat(MatPaint)
	}
	m.Face(st.PC, sf.P(-0.5, 0.351, 0.05), sf.P(0.2, 0.301, 0.05), sf.P(0.2, 0.301, 0.12), sf.P(-0.5, 0.351, 0.12))
	tp := v3(0.7, 3.25, z0)
	th := 1.9 + 0.15*st.Age
	tc := ternRGB(st.K == 2, st.Wall, st.Wall)
	m.LatheAxis(tp, v3(0, 0, 1), th, [][2]float64{{0, 0.38}, {0.06, 0.3}, {0.2, 0.2}, {1, 0.17}}, 16, tc, true)
	if st.K != 2 {
		m.LatheAxis(tp.Add(v3(0, 0, th*0.45)), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.185}, {1, 0.18}}, 16, st.Band, false)
	}
	cz := tp.Z + th
	m.LatheAxis(v3(tp.X, tp.Y, cz), v3(0, 0, 1), 0.34, [][2]float64{{0, 0.17}, {0.25, 0.46}, {0.75, 0.5}, {1, 0.4}}, 20, tc.Scale(1.02), true)
	fva := ternRGB(st.K == 2, xsaRed, st.Win)
	for k := 0; k < 14; k++ {
		a := float64(k) / 14 * 2 * math.Pi
		a2 := a + 0.36
		p := func(an, r, z float64) V3 {
			return v3(tp.X+math.Cos(an)*r, tp.Y+math.Sin(an)*r, z)
		}
		m.Glow(fva, p(a, 0.465, cz+0.1), p(a2, 0.465, cz+0.1), p(a2, 0.505, cz+0.24), p(a, 0.505, cz+0.24))
	}
	m.LatheAxis(v3(tp.X, tp.Y, cz+0.34), v3(0, 0, 1), 0.1, [][2]float64{{0, 0.4}, {1, 0.16}}, 20, st.Edge, true)
	xsaMast(m, st, v3(tp.X, tp.Y, cz+0.44), 0.4)
	xsaDish(m, st, v3(tp.X+0.25, tp.Y-0.1, cz+0.44), 0.08, 0.16, v3(1, -0.3, 0.7))
	bz := xsaBlock(m, st, 0.75, 0.85, 0.55, 0.6, z0, z0+0.7+0.05*st.Age, 0.08)
	bfx := xsaFace(0.75, 0.85, 0.55, 0.6, z0, z0+0.7, 0.08, 0)
	xsaDoor(m, st, bfx, 0.2, 0.3, 0.4)
	xsaSlit(m, st, bfx, -0.25, 0.45, 0.35, 0.05)
	bfy := xsaFace(0.75, 0.85, 0.55, 0.6, z0, z0+0.7, 0.08, 1)
	xsaEmblem(m, st, bfy, 0, 0.36, 0.16)
	xsaVent(m, st, v3(0.7, 0.8, bz), 0.15, 0.12)
	cc := []RGB{hexc(0x6a6e74), hexc(0x8a7a5a), ternRGB(st.K == 2, hexc(0x2a2c30), hexc(0x5a6a7a))}
	for i, q := range [][3]float64{{1.55, 3.35, 0}, {1.95, 3.35, 0}, {1.75, 3.35, 1}, {2.4, 3.55, 0}} {
		col := cc[i%3]
		f := W.At(q[0], q[1], z0+0.12+q[2]*0.24)
		m.BevelBox(f, 0.19, 0.14, 0.12, 0.012, col.Scale(0.92), col)
		m.Groove(f.P(0.191, -0.1, -0.1), f.P(0.191, -0.1, 0.1), v3(1, 0, 0), 0.008, col.Scale(0.7))
		m.Groove(f.P(0.191, 0.1, -0.1), f.P(0.191, 0.1, 0.1), v3(1, 0, 0), 0.008, col.Scale(0.7))
	}
	xsaTank(m, st, v3(0.45, 2.2, z0), 0.2, 0.6)
	if st.K == 2 {
		xsaBanner(m, st, bfx, -0.25, 0.68, 0.12, 0.2)
	} else {
		xsaBanner(m, st, bfy, -0.38, 0.65, 0.12, 0.26)
	}
}

func xsaTemple(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	W := xsaW()
	blk := hexc(0x1e1e22)
	red := hexc(0xff2018)
	switch st.K {
	case 0:
		z := 0.0
		w := s * 0.48
		for i := 0; i < 3; i++ {
			h := 0.42 + 0.03*st.Age
			m.SetMat(MatCeramic)
			hs3Batter(m, s/2, s/2, w, w, z, z+h, 0.08, 0.06, blk, true)
			m.SetMat(MatPaint)
			k := w - 0.08
			m.Glow(red, v3(s/2+k+0.004, s/2-k+0.1, z+h-0.06), v3(s/2+k+0.004, s/2+k-0.1, z+h-0.06), v3(s/2+k+0.004, s/2+k-0.1, z+h-0.035), v3(s/2+k+0.004, s/2-k+0.1, z+h-0.035))
			m.Glow(red, v3(s/2-k+0.1, s/2+k+0.004, z+h-0.06), v3(s/2+k-0.1, s/2+k+0.004, z+h-0.06), v3(s/2+k-0.1, s/2+k+0.004, z+h-0.035), v3(s/2-k+0.1, s/2+k+0.004, z+h-0.035))
			z += h
			w -= 0.3
		}
		sp := v3(s/2, s/2, z)
		sh := 2.1 + 0.25*st.Age
		m.SetMat(MatCeramic)
		m.LoftF(Frame{sp, v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}, []float64{0, 0.25, sh}, [][][2]float64{secOctC(0.5, 0.5, 0.12), secOctC(0.32, 0.32, 0.08), secOctC(0.04, 0.04, 0.01)}, blk, true)
		m.SetMat(MatPaint)
		for _, t := range []float64{0.2, 0.42, 0.62} {
			zz := sp.Z + 0.25 + (sh-0.25)*t
			r := 0.16*(1-t) + 0.02
			m.Glow(red, v3(sp.X+r+0.004, sp.Y-r*0.6, zz), v3(sp.X+r+0.004, sp.Y+r*0.6, zz), v3(sp.X+r+0.004, sp.Y+r*0.6, zz+0.12), v3(sp.X+r+0.004, sp.Y-r*0.6, zz+0.12))
		}
		m.GlowDot(red, sp.Add(v3(0, 0, sh+0.04)), 0.06)
		fx := xsaFace(s/2, s/2, s*0.48, s*0.48, 0, 0.45, 0.08, 0)
		m.SetMat(MatFlat)
		m.BevelBox(fx.At(0, 0.02, 0.36), 0.12, 0.03, 0.36, 0.01, hexc(0x0a0a0c), hexc(0x0a0a0c))
		m.SetMat(MatPaint)
		m.Glow(red, fx.P(-0.13, 0.055, 0.02), fx.P(0.13, 0.055, 0.02), fx.P(0.13, 0.055, 0.04), fx.P(-0.13, 0.055, 0.04))
		for _, d := range []float64{-1, 1} {
			p := v3(s/2+s*0.48+0.12, s/2+d*0.42, 0)
			m.SetMat(MatCeramic)
			m.BevelBox(W.At(p.X, p.Y, 0.55), 0.08, 0.08, 0.55, 0.02, blk, blk)
			m.SetMat(MatPaint)
			m.Glow(red, p.Add(v3(0.082, -0.02, 0.1)), p.Add(v3(0.082, 0.02, 0.1)), p.Add(v3(0.082, 0.02, 1.0)), p.Add(v3(0.082, -0.02, 1.0)))
			m.GlowDot(red, p.Add(v3(0, 0, 1.13)), 0.04)
		}
		hs1EmpBanner(m, xsaFace(s/2, s/2, s*0.48, s*0.48, 0, 0.45, 0.08, 1), 0, 0.4, 0.2, 0.32, st.PC)
	case 1:
		z0 := xsaPlinth(m, st, s/2, s/2, s*0.95, s*0.95)
		m.SetMat(MatFerro)
		hs3Batter(m, s/2-0.1, s/2, 1.25, 1.25, z0, z0+0.18, 0.05, 0.08, st.Wall2, true)
		hs3Batter(m, s/2-0.15, s/2, 1.05, 1.05, z0+0.18, z0+0.34, 0.05, 0.08, st.Wall2.Scale(0.9), true)
		zb := z0 + 0.34
		zt := xsaBlock(m, st, s/2-0.25, s/2, 0.78, 0.82, zb, zb+0.8+0.05*st.Age, 0.1)
		fx := xsaFace(s/2-0.25, s/2, 0.78, 0.82, zb, zb+0.8, 0.1, 0)
		fy := xsaFace(s/2-0.25, s/2, 0.78, 0.82, zb, zb+0.8, 0.1, 1)
		m.SetMat(MatFlat)
		m.BevelBox(fx.At(0, 0.02, 0.3), 0.14, 0.03, 0.3, 0.01, hexc(0x0a0a0c), hexc(0x0a0a0c))
		m.SetMat(MatPaint)
		m.Glow(red, fx.P(-0.15, 0.052, 0.62), fx.P(0.15, 0.052, 0.62), fx.P(0.15, 0.052, 0.64), fx.P(-0.15, 0.052, 0.64))
		for _, y := range []float64{-0.6, -0.25, 0.25, 0.6} {
			p := v3(s/2-0.25+0.78+0.22, s/2+y, zb)
			m.SetMat(MatFerro)
			m.LatheAxis(p, v3(0, 0, 1), 0.85, [][2]float64{{0, 0.09}, {0.06, 0.07}, {0.94, 0.07}, {1, 0.09}}, 10, st.Wall2.Scale(0.85), true)
		}
		m.SetMat(MatPaint)
		m.BevelBox(W.At(s/2-0.25+0.78+0.22, s/2, zb+0.88), 0.12, 0.72, 0.04, 0.012, st.Edge, st.Band)
		xsaEmblem(m, st, fy, 0, 0.45, 0.2)
		xsaBanner(m, st, fy, -0.5, 0.7, 0.16, 0.4)
		xsaBanner(m, st, fy, 0.5, 0.7, 0.16, 0.4)
		dp := v3(s/2-0.3, s/2, zt)
		m.LatheAxis(dp, v3(0, 0, 1), 0.12, [][2]float64{{0, 0.5}, {1, 0.46}}, 18, st.Edge, true)
		m.SetMat(MatCeramic)
		m.Dome(dp.X, dp.Y, dp.Z+0.12, 0.44, 0.38, 18, blk)
		m.LoftF(Frame{dp.Add(v3(0, 0, 0.45)), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}, []float64{0, 0.9 + 0.15*st.Age}, [][][2]float64{secOctC(0.16, 0.16, 0.04), secOctC(0.02, 0.02, 0.005)}, blk, true)
		m.SetMat(MatPaint)
		m.GlowDot(red, dp.Add(v3(0, 0, 1.4+0.15*st.Age)), 0.05)
		for k := 0; k < 6; k++ {
			a := float64(k) * math.Pi / 3
			p := dp.Add(v3(math.Cos(a)*0.4, math.Sin(a)*0.4, 0.22))
			m.GlowDot(red, p, 0.025)
		}
	default:
		m.SetMat(MatRock)
		for k := 0; k < 9; k++ {
			a := float64(k)/9*2*math.Pi + 0.2
			r := s * 0.4
			m.rock(s/2+math.Cos(a)*r, s/2+math.Sin(a)*r, 0, 0.22, 0.28+0.08*float64(k%3), a, 6, hexc(0x1c1c20), k+40)
		}
		m.SetMat(MatCeramic)
		m.ExtrudeZ(W.At(s/2, s/2, 0), secOctC(s*0.62, s*0.62, 0.4), 0, 0.12, 0.03, hexc(0x1a1a1e), hexc(0x222226))
		h := 3.2 + 0.2*st.Age
		f := Frame{v3(s/2, s/2, 0.12), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}
		var xs []float64
		var secs [][][2]float64
		for i := 0; i <= 6; i++ {
			t := float64(i) / 6
			xs = append(xs, h*t)
			w := 0.9*(1-t) + 0.03
			lean := 0.45 * t * t
			sec := [][2]float64{{-w * 0.9, -w*0.5 - lean}, {w * 0.3, -w*0.9 - lean}, {w, -w*0.2 - lean}, {w * 0.6, w*0.7 - lean}, {-w * 0.4, w*0.8 - lean}, {-w, w*0.1*(1-t) - lean}}
			secs = append(secs, sec)
		}
		m.LoftF(f, xs, secs, hexc(0x18181c), true)
		m.SetMat(MatPaint)
		for i, q := range [][4]float64{{0.15, 0.62, 0.0, 0.5}, {0.35, 0.42, 0.3, 0.5}, {0.55, 0.3, -0.2, 0.62}, {0.25, 0.75, 0.5, 0.0}} {
			t := q[0]
			z := 0.12 + h*t
			w := 0.9*(1-t) + 0.03
			lean := 0.45 * t * t
			p := v3(s/2+lean+w*0.55, s/2+q[2]*w, z)
			d := v3(0, 0, 0.35*(1-t)+0.1)
			side := v3(0.02, 0.03, 0)
			if i == 3 {
				p = v3(s/2+lean+q[3]*w, s/2+w*0.75, z)
			}
			m.Glow(red, p.Sub(side), p.Add(side), p.Add(side).Add(d), p.Sub(side).Add(d.Mul(1.1)))
		}
		m.GlowDot(red, v3(s/2+0.45, s/2, 0.12+h+0.02), 0.05)
		m.SetMat(MatCeramic)
		m.Extrude(Frame{v3(s/2+0.85, s/2, 0.12), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.22, 0}, {0.22, 0}, {0.05, 0.6}, {-0.05, 0.6}}, -0.05, 0.08, 0.01, hexc(0x0c0c0e), hexc(0x0c0c0e))
		m.SetMat(MatPaint)
		m.Glow(red, v3(s/2+0.94, s/2-0.2, 0.125), v3(s/2+0.94, s/2+0.2, 0.125), v3(s/2+0.94, s/2+0.2, 0.15), v3(s/2+0.94, s/2-0.2, 0.15))
		xsaBanner(m, st, Frame{v3(s/2+0.95, s/2, 0.12), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.45, 0.6, 0.14, 0.34)
		xsaBanner(m, st, Frame{v3(s/2+0.95, s/2, 0.12), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, -0.45, 0.6, 0.14, 0.34)
	}
}

func xsaResearch(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	z0 := xsaPlinth(m, st, s/2, s/2, s*0.95, s*0.95)
	cx, cy := 1.05, 1.1
	hx, hy, in := 0.82, 0.88, 0.1
	z1 := z0 + 0.95 + 0.06*st.Age
	zt := xsaBlock(m, st, cx, cy, hx, hy, z0, z1, in)
	fx := xsaFace(cx, cy, hx, hy, z0, z1, in, 0)
	fy := xsaFace(cx, cy, hx, hy, z0, z1, in, 1)
	xsaDoor(m, st, fx, -0.45, 0.3, 0.42)
	for _, z := range []float64{0.5, 0.68} {
		xsaSlit(m, st, fx, 0.25, z, 0.9, 0.06)
	}
	for _, z := range []float64{0.35, 0.53, 0.71} {
		xsaSlit(m, st, fy, 0.2, z, 1.1, 0.06)
	}
	xsaEmblem(m, st, fy, -0.62, 0.55, 0.14)
	xsaBanner(m, st, fx, -0.45, 0.85, 0.14, 0.26)
	dp := v3(cx-0.1, cy, zt)
	dc := ternRGB(st.K == 2, st.Wall2, st.Wall.Scale(1.04))
	m.LatheAxis(dp, v3(0, 0, 1), 0.1, [][2]float64{{0, 0.6}, {1, 0.56}}, 20, st.Edge, true)
	m.SetMat(ternMat(st.K == 2, MatCeramic, MatPaint))
	m.Dome(dp.X, dp.Y, dp.Z+0.1, 0.55, 0.48, 20, dc)
	m.SetMat(MatFlat)
	sf := Frame{dp.Add(v3(0, 0, 0.1)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}.Yaw(0.6)
	for i := 0; i < 5; i++ {
		a := float64(i) * 0.25
		r := 0.555
		p0 := sf.P(math.Cos(a)*r, -0.06, math.Sin(a)*r*0.87)
		p1 := sf.P(math.Cos(a+0.25)*r, -0.06, math.Sin(a+0.25)*r*0.87)
		q0 := sf.P(math.Cos(a)*r, 0.06, math.Sin(a)*r*0.87)
		q1 := sf.P(math.Cos(a+0.25)*r, 0.06, math.Sin(a+0.25)*r*0.87)
		m.Face(xsaBlk, p0.Add(sf.X.Mul(0.005)), p1.Add(sf.X.Mul(0.005)), q1.Add(sf.X.Mul(0.005)), q0.Add(sf.X.Mul(0.005)))
	}
	m.SetMat(MatPaint)
	m.GlowDot(ternRGB(st.K == 2, xsaRed, hexc(0x9ad0ff)), dp.Add(v3(0, 0, 0.6)), 0.04)
	for _, a := range []float64{-1, 1} {
		xsaLamp(m, v3(cx+hx-in, cy+a*(hy-in), zt+0.02))
	}
	xsaMast(m, st, v3(cx-0.6, cy-0.65, zt), 0.6)
	xsaDish(m, st, v3(2.25, 2.3, z0), 0.45, 0.62, v3(0.5, 0.3, 0.85))
	if st.A >= 2 {
		xsaDish(m, st, v3(2.4, 0.55, z0), 0.25, 0.3, v3(0.6, -0.5, 0.6))
	}
	if st.A >= 1 {
		xsaTank(m, st, v3(0.45, 2.55, z0), 0.18, 0.5)
	}
}

func xsaFortress(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	W := xsaW()
	z0 := xsaPlinth(m, st, s/2, s/2, s*0.99, s*0.99)
	cx, cy := s/2, s/2
	if st.K == 1 {
		xsaBlock(m, st, cx, cy, 1.85, 1.85, z0, z0+0.35, 0.12)
		z0 += 0.35
	}
	hx := ternF(st.K == 1, 1.6, 1.75)
	z1 := z0 + 0.95 + 0.06*st.Age
	in := 0.22
	zt := xsaBlock(m, st, cx, cy, hx, hx, z0, z1, in)
	fx := xsaFace(cx, cy, hx, hx, z0, z1, in, 0)
	fy := xsaFace(cx, cy, hx, hx, z0, z1, in, 1)
	xsaDoor(m, st, fx, 0, 0.7, 0.6)
	xsaSlit(m, st, fx, -0.8, 0.6, 0.5, 0.05)
	xsaSlit(m, st, fx, 0.8, 0.6, 0.5, 0.05)
	xsaEmblem(m, st, fy, 0, 0.55, 0.26)
	for _, d := range []float64{-1, 1} {
		xsaBanner(m, st, fy, d*0.75, 0.85, 0.2, 0.55)
		xsaBanner(m, st, fx, d*0.5, 0.92, 0.14, 0.24)
	}
	m.SetMat(MatPaint)
	k := hx - in
	for _, d := range []float64{-1, 1} {
		m.BevelBox(W.At(cx, cy+d*k, zt+0.06), k, 0.04, 0.06, 0.015, st.Edge, st.Wall2)
		m.BevelBox(W.At(cx+d*k, cy, zt+0.06), 0.04, k, 0.06, 0.015, st.Edge, st.Wall2)
	}
	for _, a := range []float64{-1, 1} {
		for _, b := range []float64{-1, 1} {
			p := v3(cx+a*(k-0.12), cy+b*(k-0.12), zt)
			tz := xsaBlock(m, st, p.X, p.Y, 0.3, 0.3, zt, zt+0.32+0.04*st.Age, 0.05)
			yaw := math.Atan2(b, a)
			xsaGun(m, st, v3(p.X, p.Y, tz), 0.9, 2, 0.35, yaw)
			if st.K == 2 {
				m.GlowDot(xsaRed, v3(p.X, p.Y, tz).Add(v3(math.Cos(yaw)*0.5, math.Sin(yaw)*0.5, 0.1)), 0.03)
			}
		}
	}
	th := 0.85 + 0.12*st.Age
	ct := xsaBlock(m, st, cx-0.15, cy, 0.62, 0.55, zt, zt+th, 0.12)
	tf := xsaFace(cx-0.15, cy, 0.62, 0.55, zt, zt+th, 0.12, 0)
	xsaSlit(m, st, tf, 0, th*0.55, 0.8, 0.07)
	switch st.K {
	case 0:
		m.BevelBox(W.At(cx-0.15, cy, ct+0.12), 0.22, 0.2, 0.12, 0.03, st.Wall, st.Wall)
		m.LoftF(Frame{v3(cx-0.15, cy, ct+0.28), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, []float64{-0.18, 0.2}, [][][2]float64{hs3Sec(1.1, 0.16, 0, 0.03), hs3Sec(1.0, 0.14, 0, 0.03)}, st.Wall, true)
		xsaSlit(m, st, Frame{v3(cx+0.05, cy, ct+0.22), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0, 0.06, 0.9, 0.035)
		for _, d := range []float64{-1, 1} {
			p := v3(cx-0.2, cy+d*0.35, ct+0.36)
			m.Tube(p, p.Add(v3(0, 0, 0.08)), 0.03, 8, st.Edge)
			m.Sphere(p.X, p.Y, p.Z+0.16, 0.1, 14, st.Wall.Scale(1.05))
		}
		xsaMast(m, st, v3(cx-0.3, cy, ct+0.36), 0.6)
	case 1:
		m.BevelBox(W.At(cx-0.15, cy, ct+0.1), 0.3, 0.26, 0.1, 0.03, st.Wall2, st.Wall2)
		xsaDish(m, st, v3(cx-0.15, cy+0.1, ct+0.2), 0.12, 0.2, v3(0.6, 0.4, 0.7))
		xsaMast(m, st, v3(cx-0.3, cy-0.15, ct+0.2), 0.55)
		for _, d := range []float64{-1, 1} {
			p := v3(cx+0.8, cy+d*0.6, zt)
			m.LatheAxis(p, v3(0, 0, 1), 0.08, [][2]float64{{0, 0.14}, {1, 0.12}}, 12, st.Edge, true)
			m.SetMat(MatMetal)
			for _, y := range []float64{-0.04, 0.04} {
				m.Tube(p.Add(v3(0, y, 0.12)), p.Add(v3(0.25, y, 0.4)), 0.018, 6, hs1Gun)
			}
			m.SetMat(MatPaint)
		}
	default:
		m.SetMat(MatCeramic)
		m.LoftF(Frame{v3(cx-0.15, cy, ct), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}, []float64{0, 0.9 + 0.1*st.Age}, [][][2]float64{secOctC(0.5, 0.6, 0.12), secOctC(0.12, 0.16, 0.03)}, st.Wall2, true)
		m.SetMat(MatPaint)
		rz := ct + 0.55
		m.LatheAxis(v3(cx-0.15, cy, rz), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.24}, {1, 0.24}}, 18, xsaRed, false)
		for i := len(m.cur.F) - 18; i < len(m.cur.F); i++ {
			m.cur.F[i].Glow = true
		}
		m.GlowDot(xsaRed, v3(cx-0.15, cy, ct+1.0+0.1*st.Age), 0.04)
	}
}

func xsaSentry(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	p := v3(s/2, s/2, 0)
	tc := ternRGB(st.K == 2, st.Wall, st.Wall)
	m.SetMat(MatFerro)
	m.ExtrudeZ(xsaW().At(p.X, p.Y, 0), secOctC(0.86, 0.86, 0.22), 0, 0.08, 0.02, st.Base, st.BaseT)
	m.SetMat(ternMat(st.K == 2, MatCeramic, MatPaint))
	h := 1.7 + 0.12*st.Age
	m.LatheAxis(p.Add(v3(0, 0, 0.08)), v3(0, 0, 1), h, [][2]float64{{0, 0.3}, {0.08, 0.22}, {0.18, 0.12}, {1, 0.1}}, 12, tc, true)
	m.SetMat(MatPaint)
	if st.K == 2 {
		m.Glow(xsaRed, p.Add(v3(0.1, -0.02, 0.5)), p.Add(v3(0.1, 0.02, 0.5)), p.Add(v3(0.1, 0.02, h)), p.Add(v3(0.1, -0.02, h)))
	} else {
		for _, t := range []float64{0.4, 0.75} {
			m.LatheAxis(p.Add(v3(0, 0, 0.08+h*t)), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.115}, {1, 0.112}}, 12, st.Band, false)
		}
	}
	cz := 0.08 + h
	m.LatheAxis(p.Add(v3(0, 0, cz)), v3(0, 0, 1), 0.3, [][2]float64{{0, 0.1}, {0.25, 0.3}, {0.7, 0.32}, {1, 0.22}}, 16, tc.Scale(1.03), true)
	fva := ternRGB(st.K == 2, xsaRed, st.Win)
	for k := 0; k < 10; k++ {
		a := float64(k) / 10 * 2 * math.Pi
		a2 := a + 0.45
		q := func(an, r, z float64) V3 {
			return p.Add(v3(math.Cos(an)*r, math.Sin(an)*r, z))
		}
		m.Glow(fva, q(a, 0.305, cz+0.12), q(a2, 0.305, cz+0.12), q(a2, 0.32, cz+0.2), q(a, 0.32, cz+0.2))
	}
	m.LatheAxis(p.Add(v3(0, 0, cz+0.3)), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.22}, {1, 0.08}}, 16, st.Edge, true)
	rf := xsaW().At(p.X, p.Y, cz+0.42).Yaw(0.7)
	m.SetMat(MatMetal)
	m.Tube(p.Add(v3(0, 0, cz+0.34)), p.Add(v3(0, 0, cz+0.42)), 0.02, 6, st.Edge)
	m.SetMat(MatPaint)
	m.BevelBox(rf, 0.03, 0.22, 0.04, 0.01, st.Edge, st.Wall2)
	m.SetMat(MatGrate)
	m.BevelBox(rf.At(0.031, 0, 0), 0.002, 0.2, 0.03, 0.001, hexc(0x3a3c40), hexc(0x3a3c40))
	m.SetMat(MatPaint)
	xsaLamp(m, p.Add(v3(0, 0, cz+0.5)))
	if st.K == 1 {
		m.Face(st.PC, p.Add(v3(0.112, -0.05, 0.08+h*0.55)), p.Add(v3(0.08, 0.08, 0.08+h*0.55)), p.Add(v3(0.08, 0.08, 0.08+h*0.65)), p.Add(v3(0.112, -0.05, 0.08+h*0.65)))
	} else {
		m.Face(st.PC, p.Add(v3(0.106, -0.04, 0.08+h*0.5)), p.Add(v3(0.075, 0.075, 0.08+h*0.5)), p.Add(v3(0.075, 0.075, 0.08+h*0.6)), p.Add(v3(0.106, -0.04, 0.08+h*0.6)))
	}
}

func xsaNursery(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	W := xsaW()
	m.SetMat(MatGround)
	m.BevelBox(W.At(s/2, s/2, 0.02), s*0.47, s*0.47, 0.02, 0.01, hexc(0x7a6a50), hexc(0x8a7858))
	m.SetMat(MatPaint)
	cx, cy := 0.85, 0.95
	zt := xsaBlock(m, st, cx, cy, 0.6, 0.7, 0.04, 0.7+0.04*st.Age, 0.1)
	fx := xsaFace(cx, cy, 0.6, 0.7, 0.04, 0.7, 0.1, 0)
	fy := xsaFace(cx, cy, 0.6, 0.7, 0.04, 0.7, 0.1, 1)
	m.SetMat(MatFlat)
	m.BevelBox(fx.At(0, 0.02, 0.24), 0.45, 0.03, 0.24, 0.01, hexc(0x1a1610), hexc(0x1a1610))
	m.SetMat(MatMetal)
	for i := 0; i < 6; i++ {
		y := -0.4 + float64(i)*0.16
		m.Tube(fx.P(y, 0.05, 0.0), fx.P(y, 0.05, 0.48), 0.01, 4, st.Edge)
	}
	m.SetMat(MatPaint)
	xsaEmblem(m, st, fy, 0, 0.36, 0.14)
	xsaRoofCap(m, st, cx, cy, 0.3, 0.4, zt, 0.15)
	xsaMast(m, st, v3(cx-0.3, cy-0.45, zt), 0.35)
	xsaFence(m, st, v3(0.12, s-0.12, 0.04), v3(s-0.12, s-0.12, 0.04), 0.28)
	xsaFence(m, st, v3(s-0.12, 0.12, 0.04), v3(s-0.12, s-0.12, 0.04), 0.28)
	xsaFence(m, st, v3(0.12, 0.12, 0.04), v3(s-0.12, 0.12, 0.04), 0.28)
	xsaFence(m, st, v3(0.12, 0.12, 0.04), v3(0.12, s-0.12, 0.04), 0.28)
	m.BevelBox(W.At(2.1, 2.3, 0.1), 0.35, 0.1, 0.06, 0.015, st.Edge, hexc(0x8a7a40))
	m.SetMat(MatFlat)
	m.Face(hexc(0x9a8a4a), v3(1.77, 2.21, 0.161), v3(2.43, 2.21, 0.161), v3(2.43, 2.39, 0.161), v3(1.77, 2.39, 0.161))
	m.SetMat(MatPaint)
	m.LatheAxis(v3(2.4, 1.35, 0.04), v3(0, 0, 1), 0.16, [][2]float64{{0, 0.16}, {1, 0.18}}, 14, st.Edge, true)
	m.SetMat(MatGlass)
	m.LatheAxis(v3(2.4, 1.35, 0.19), v3(0, 0, 1), 0.005, [][2]float64{{0, 0.16}, {1, 0.16}}, 14, hexc(0x4a7a9a), true)
	m.SetMat(MatPaint)
	lc := ternRGB(st.K == 2, xsaRed, hexc(0xffc040))
	for _, q := range [][2]float64{{s - 0.12, s - 0.12}, {s - 0.12, 0.12}, {0.12, s - 0.12}} {
		m.GlowDot(lc, v3(q[0], q[1], 0.36), 0.022)
	}
	if st.K != 2 {
		hs1Crates(m, v3(1.9, 0.5, 0.04), hexc(0x8a7a5a))
	}
}

func xsaLightTurret(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	z0 := xsaPlinth(m, st, s/2, s/2, s*0.9, s*0.9)
	zt := xsaBlock(m, st, s/2, s/2, 0.3, 0.3, z0, z0+0.6+0.04*st.Age, 0.06)
	f := xsaFace(s/2, s/2, 0.3, 0.3, z0, z0+0.6, 0.06, 0)
	xsaSlit(m, st, f, 0, 0.42, 0.3, 0.04)
	fy := xsaFace(s/2, s/2, 0.3, 0.3, z0, z0+0.6, 0.06, 1)
	m.Face(st.PC, fy.P(-0.2, 0.01, 0.15), fy.P(0.2, 0.01, 0.15), fy.P(0.2, 0.01, 0.22), fy.P(-0.2, 0.01, 0.22))
	xsaGun(m, st, v3(s/2, s/2, zt), 1.2, 2, 0.4, 0.35)
}

func xsaMediumTurret(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	z0 := xsaPlinth(m, st, s/2, s/2, s*0.92, s*0.92)
	zt := xsaBlock(m, st, s/2, s/2, 0.62, 0.62, z0, z0+0.62+0.05*st.Age, 0.12)
	f := xsaFace(s/2, s/2, 0.62, 0.62, z0, z0+0.62, 0.12, 0)
	fy := xsaFace(s/2, s/2, 0.62, 0.62, z0, z0+0.62, 0.12, 1)
	xsaDoor(m, st, f, -0.25, 0.2, 0.3)
	xsaSlit(m, st, f, 0.25, 0.4, 0.4, 0.05)
	xsaEmblem(m, st, fy, 0, 0.32, 0.14)
	xsaGun(m, st, v3(s/2, s/2, zt), 2.0, 2, 0.6+0.06*st.Age, 0.3)
}

func xsaAATurret(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	z0 := xsaPlinth(m, st, s/2, s/2, s*0.92, s*0.92)
	zt := xsaBlock(m, st, s/2, s/2, 0.55, 0.55, z0, z0+0.55+0.04*st.Age, 0.1)
	f := xsaFace(s/2, s/2, 0.55, 0.55, z0, z0+0.55, 0.1, 0)
	xsaSlit(m, st, f, 0, 0.35, 0.5, 0.05)
	fy := xsaFace(s/2, s/2, 0.55, 0.55, z0, z0+0.55, 0.1, 1)
	xsaEmblem(m, st, fy, 0, 0.3, 0.13)
	p := v3(s/2, s/2, zt)
	m.LatheAxis(p, v3(0, 0, 1), 0.12, [][2]float64{{0, 0.34}, {1, 0.3}}, 16, st.Edge, true)
	col := ternRGB(st.K == 2, st.Wall2, st.Wall)
	yaw := 0.4
	g := xsaW().At(p.X, p.Y, p.Z+0.35).Yaw(yaw).Pitch(0.75)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(xsaW().At(p.X, p.Y, p.Z+0.22).Yaw(yaw).At(0, d*0.26, 0), 0.08, 0.03, 0.12, 0.01, st.Edge, st.Edge)
	}
	for _, d := range []float64{-1, 1} {
		bf := g.At(0, d*0.17, 0)
		m.BevelBox(bf, 0.28, 0.12, 0.09, 0.02, col, col)
		m.SetMat(MatFlat)
		for i := 0; i < 3; i++ {
			y := -0.07 + float64(i)*0.07
			m.LatheAxis(bf.P(0.281, y, 0), bf.X, 0.004, [][2]float64{{0, 0.028}, {1, 0.028}}, 8, xsaBlk, true)
			m.GlowDot(ternRGB(st.K == 2, xsaRed, hexc(0xffa040)), bf.P(0.287, y, 0), 0.012)
		}
		m.SetMat(MatPaint)
		if st.K == 1 {
			m.Face(st.Band, bf.P(-0.2, d*0.121, -0.06), bf.P(0.1, d*0.121, -0.06), bf.P(0.1, d*0.121, 0.0), bf.P(-0.2, d*0.121, 0.0))
		}
		if st.K == 2 {
			m.Glow(xsaRed, bf.P(-0.2, d*0.121, 0.03), bf.P(0.2, d*0.121, 0.03), bf.P(0.2, d*0.121, 0.045), bf.P(-0.2, d*0.121, 0.045))
		}
	}
	xsaDish(m, st, v3(p.X-0.3, p.Y-0.3, zt), 0.25, 0.14, v3(0.7, -0.4, 0.6))
	xsaLamp(m, v3(p.X+0.4, p.Y+0.4, zt+0.03))
}

func xsaPowerCore(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	s := st.S
	z0 := xsaPlinth(m, st, s/2, s/2, s*0.97, s*0.97)
	p := v3(2.25, 2.25, z0)
	h := 2.2 + 0.15*st.Age
	col := ternRGB(st.K == 2, st.Wall2, st.Wall)
	gl := ternRGB(st.K == 2, xsaRed, hexc(0x9ad8ff))
	m.SetMat(MatPaint)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, 0.62}, {0.1, 0.5}, {0.15, 0.36}, {0.85, 0.32}, {0.92, 0.4}, {1, 0.3}}, 20, col, true)
	for _, t := range []float64{0.3, 0.5, 0.7} {
		k0 := len(m.cur.F)
		m.LatheAxis(p.Add(v3(0, 0, h*t)), v3(0, 0, 1), 0.07, [][2]float64{{0, 0.345}, {0.5, 0.37}, {1, 0.345}}, 20, gl, false)
		for i := k0; i < len(m.cur.F); i++ {
			m.cur.F[i].Glow = true
		}
		m.LatheAxis(p.Add(v3(0, 0, h*t-0.04)), v3(0, 0, 1), 0.03, [][2]float64{{0, 0.36}, {1, 0.36}}, 20, st.Edge, false)
	}
	for k := 0; k < 4; k++ {
		a := float64(k)*math.Pi/2 + math.Pi/4
		d := v3(math.Cos(a), math.Sin(a), 0)
		f := Frame{p, d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}
		m.Extrude(Frame{f.O, f.X, f.Y, f.Z}, [][2]float64{{0.3, 0}, {0.95, 0}, {0.95, 0.12}, {0.36, 0.75}}, -0.04, 0.04, 0.01, st.Edge, st.Wall2)
	}
	m.LatheAxis(p.Add(v3(0, 0, h)), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.3}, {1, 0.2}}, 16, st.Edge, true)
	k0 := len(m.cur.F)
	m.Sphere(p.X, p.Y, p.Z+h+0.3, 0.22, 14, gl)
	for i := k0; i < len(m.cur.F); i++ {
		m.cur.F[i].Glow = true
	}
	for k := 0; k < 3; k++ {
		a := float64(k)*2*math.Pi/3 + 0.5
		m.SetMat(MatMetal)
		m.Tube(p.Add(v3(math.Cos(a)*0.28, math.Sin(a)*0.28, h+0.05)), p.Add(v3(math.Cos(a)*0.12, math.Sin(a)*0.12, h+0.55)), 0.015, 4, st.Edge)
		m.SetMat(MatPaint)
	}
	zt := xsaBlock(m, st, 1.0, 1.05, 0.7, 0.75, z0, z0+0.75+0.05*st.Age, 0.1)
	fx := xsaFace(1.0, 1.05, 0.7, 0.75, z0, z0+0.75, 0.1, 0)
	fy := xsaFace(1.0, 1.05, 0.7, 0.75, z0, z0+0.75, 0.1, 1)
	xsaDoor(m, st, fx, -0.25, 0.3, 0.42)
	xsaSlit(m, st, fx, 0.3, 0.5, 0.5, 0.05)
	xsaEmblem(m, st, fy, 0, 0.42, 0.18)
	xsaVent(m, st, v3(0.95, 1.0, zt), 0.2, 0.16)
	xsaMast(m, st, v3(0.6, 0.6, zt), 0.45)
	m.SetMat(MatMetal)
	for _, o := range []float64{-0.15, 0.15} {
		m.Tube(v3(1.55, 1.3+o, z0+0.3), v3(p.X-0.45, p.Y-0.2+o, z0+0.3), 0.05, 8, st.Edge)
	}
	m.SetMat(MatPaint)
	if st.K != 2 {
		m.SetMat(MatFlat)
		for i := 0; i < 8; i++ {
			a := float64(i)/8*2*math.Pi + 0.2
			col := ternRGB(i%2 == 0, xsaYellow, xsaBlk)
			r0, r1 := 0.72, 0.8
			b := a + 2*math.Pi/8
			m.Face(col, p.Add(v3(math.Cos(a)*r0, math.Sin(a)*r0, 0.003)), p.Add(v3(math.Cos(b)*r0, math.Sin(b)*r0, 0.003)), p.Add(v3(math.Cos(b)*r1, math.Sin(b)*r1, 0.003)), p.Add(v3(math.Cos(a)*r1, math.Sin(a)*r1, 0.003)))
		}
		m.SetMat(MatPaint)
	}
	xsaBanner(m, st, fy, -0.45, 0.65, 0.14, 0.3)
}

func xsaMonument(m *Mesh, st *xsaSt) {
	m.ZBuf = true
	switch st.K {
	case 0:
		xsaMonEmpire(m, st)
	case 1:
		xsaMonBast(m, st)
	default:
		xsaMonStarkiller(m, st)
	}
}

func xsaMonEmpire(m *Mesh, st *xsaSt) {
	s := st.S
	c := s / 2
	W := xsaW()
	z := 0.0
	for i := 0; i < 4; i++ {
		w := s*0.46 - float64(i)*0.55
		h := 0.28
		m.SetMat(ternMat(i == 0, MatFerro, MatPaint))
		col := hexc(0x8a8e94).Scale(1 + 0.04*float64(i))
		m.ExtrudeZ(W.At(c, c, 0), secOctC(w*2, w*2, w*0.3), z, z+h, 0.04, col.Scale(0.9), col)
		m.SetMat(MatFlat)
		m.ExtrudeZ(W.At(c, c, 0), secOctC(w*2+0.02, w*2+0.02, w*0.3), z+h-0.06, z+h-0.03, 0.005, hexc(0x1a1b1e), hexc(0x1a1b1e))
		z += h
	}
	m.SetMat(MatPaint)
	for i := 0; i < 4; i++ {
		x := c + s*0.46 - 0.15 - float64(i)*0.55
		m.BevelBox(W.At(x, c, float64(i)*0.28+0.14), 0.3, 0.55, 0.14, 0.02, hexc(0x9a9ea4), hexc(0xa8acb2))
	}
	oh := 5.3 + 0.2*st.Age
	blk := hexc(0x1a1b1e)
	m.SetMat(MatCeramic)
	m.LoftF(Frame{v3(c, c, z), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}, []float64{0, 0.3, oh - 0.4, oh}, [][][2]float64{secOctC(1.3, 1.3, 0.12), secOctC(1.0, 1.0, 0.08), secOctC(0.5, 0.5, 0.05), secOctC(0.3, 0.3, 0.04)}, blk, true)
	m.SetMat(MatPaint)
	red := hexc(0xff2018)
	for _, side := range []V3{v3(1, 0, 0), v3(0, 1, 0)} {
		u := v3(-side.Y, side.X, 0)
		for _, t0 := range []float64{0.1, 0.55} {
			z0 := z + 0.3 + (oh-0.7)*t0
			z1 := z0 + (oh-0.7)*0.35
			w0 := 0.5 - 0.25*t0
			w1 := 0.5 - 0.25*(t0+0.35)
			m.Glow(red, v3(c, c, z0).Add(side.Mul(w0+0.004)).Add(u.Mul(0.03)), v3(c, c, z0).Add(side.Mul(w0+0.004)).Sub(u.Mul(0.03)), v3(c, c, z1).Add(side.Mul(w1+0.004)).Sub(u.Mul(0.03)), v3(c, c, z1).Add(side.Mul(w1+0.004)).Add(u.Mul(0.03)))
		}
		hs1ImpCog(m, Frame{v3(c, c, z+0.6).Add(side.Mul(0.48)), u, side, v3(0, 0, 1)}, 0.3)
	}
	R := 0.85
	sp := v3(c, c, z+oh+R*0.85)
	m.LatheAxis(v3(c, c, z+oh-0.02), v3(0, 0, 1), 0.2, [][2]float64{{0, 0.22}, {1, 0.12}}, 12, blk, true)
	m.SetMat(MatPaint)
	m.Sphere(sp.X, sp.Y, sp.Z, R, 22, hexc(0x8e9298))
	m.SetMat(MatFlat)
	m.LatheAxis(sp.Add(v3(0, 0, -0.03)), v3(0, 0, 1), 0.06, [][2]float64{{0, R * 1.003}, {1, R * 1.003}}, 22, hexc(0x3a3c40), false)
	m.SetMat(MatPaint)
	dish := v3(0.55, 0.45, 0.7).Norm()
	dc := sp.Add(dish.Mul(R * 0.9))
	m.LatheAxis(dc, dish.Mul(-1), R*0.12, [][2]float64{{0, R * 0.38}, {1, R * 0.08}}, 16, hexc(0x6a6e74), true)
	m.LatheAxis(dc.Add(dish.Mul(0.01)), dish, 0.02, [][2]float64{{0, R * 0.39}, {1, R * 0.39}}, 16, hexc(0x5a5e64), false)
	m.GlowDot(hexc(0x80ff60), dc.Sub(dish.Mul(R*0.1)), 0.05)
	for _, a := range []float64{-0.5, 0.45} {
		zz := sp.Z + R*math.Sin(a)
		r := R * math.Cos(a)
		m.SetMat(MatFlat)
		m.LatheAxis(v3(sp.X, sp.Y, zz), v3(0, 0, 1), 0.015, [][2]float64{{0, r * 1.004}, {1, r * 1.004}}, 22, hexc(0x6a6e74), false)
	}
	m.SetMat(MatPaint)
	for _, a := range []float64{-1, 1} {
		for _, b := range []float64{-1, 1} {
			p := v3(c+a*(s*0.46-0.35), c+b*(s*0.46-0.35), 0.28)
			m.SetMat(MatMetal)
			m.Tube(p, p.Add(v3(0, 0, 1.6)), 0.03, 6, hexc(0x8a8e94))
			m.SetMat(MatCloth)
			m.Face(hexc(0x141416), p.Add(v3(0.02, 0, 1.55)), p.Add(v3(0.02+0.3, -0.3, 1.5)), p.Add(v3(0.02+0.3, -0.3, 1.0)), p.Add(v3(0.02, 0, 1.05)))
			m.Face(st.PC, p.Add(v3(0.025, 0.0, 1.45)), p.Add(v3(0.025+0.22, -0.22, 1.42)), p.Add(v3(0.025+0.22, -0.22, 1.32)), p.Add(v3(0.025, 0.0, 1.35)))
			m.SetMat(MatPaint)
			m.GlowDot(red, p.Add(v3(0, 0, 1.63)), 0.04)
		}
	}
}

func xsaMonBast(m *Mesh, st *xsaSt) {
	s := st.S
	c := s / 2
	W := xsaW()
	rock := hexc(0x242226)
	blk := hexc(0x121214)
	red := hexc(0xff2a18)
	m.SetMat(MatRock)
	for i := 0; i < 14; i++ {
		a := float64(i) * 2.39
		r := 0.6 + 2.6*math.Sqrt(float64(i)/14)
		x := c + math.Cos(a)*r
		y := c + math.Sin(a)*r
		h := 1.6 - 0.4*r
		m.rock(x, y, 0, 1.2-0.05*float64(i), math.Max(0.4, h), a, 7, rock.Scale(0.9+0.08*float64(i%3)), i+50)
	}
	m.SetMat(MatFerro)
	m.ExtrudeZ(W.At(c, c, 0), secOctC(4.6, 4.2, 1.2), 0, 1.3, 0.06, rock, rock.Scale(1.15))
	m.SetMat(MatFerro)
	fva := hexc(0x4a4c50)
	for _, seg := range [][4]float64{{0.6, 7.4, 7.4, 7.4}, {7.4, 0.6, 7.4, 7.4}, {0.6, 0.6, 0.6, 7.4}, {0.6, 0.6, 7.4, 0.6}} {
		a, b := v3(seg[0], seg[1], 0), v3(seg[2], seg[3], 0)
		f := FrameAlong(a, b, v3(0, 0, 1))
		l := b.Sub(a).Len()
		m.BevelBox(f.At(l/2, 0, 0.45), l/2, 0.16, 0.45, 0.04, fva, fva.Scale(1.1))
		for k := 0.4; k < l; k += 0.7 {
			m.BevelBox(f.At(k, 0, 0.95), 0.12, 0.18, 0.07, 0.02, fva, fva.Scale(1.1))
		}
	}
	for _, q := range [][2]float64{{0.6, 0.6}, {7.4, 0.6}, {0.6, 7.4}, {7.4, 7.4}} {
		m.LatheAxis(v3(q[0], q[1], 0), v3(0, 0, 1), 1.3, [][2]float64{{0, 0.38}, {0.8, 0.32}, {0.85, 0.38}, {1, 0.36}}, 10, fva, true)
		m.GlowDot(red, v3(q[0], q[1], 1.35), 0.05)
	}
	m.SetMat(MatPaint)
	type sp struct{ x, y, h, w float64 }
	sps := []sp{{c - 0.4, c, 6.6 + 0.2*st.Age, 1.15}, {c + 0.9, c - 1.15, 4.6, 0.85}, {c + 0.6, c + 1.3, 5.2, 0.9}}
	for i, q := range sps {
		f := Frame{v3(q.x, q.y, 1.2), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}
		m.SetMat(MatCeramic)
		w := q.w
		m.LoftF(f, []float64{0, q.h * 0.15, q.h * 0.6, q.h * 0.85, q.h}, [][][2]float64{secOctC(w*1.3, w*1.3, w*0.25), secOctC(w, w, w*0.2), secOctC(w*0.6, w*0.7, w*0.12), secOctC(w*0.3, w*0.35, w*0.06), secOctC(0.02, 0.02, 0.005)}, blk, true)
		m.SetMat(MatPaint)
		for k := 0; k < 4; k++ {
			t := 0.2 + 0.15*float64(k)
			zz := 1.2 + q.h*t
			r := w * (1 - 0.7*t) * 0.5
			m.Glow(red, v3(q.x+r+0.005, q.y-0.04, zz), v3(q.x+r+0.005, q.y+0.04, zz), v3(q.x+r+0.005, q.y+0.04, zz+0.22), v3(q.x+r+0.005, q.y-0.04, zz+0.22))
			if (k+i)%2 == 0 {
				m.Glow(red, v3(q.x-0.04, q.y+r+0.005, zz+0.1), v3(q.x+0.04, q.y+r+0.005, zz+0.1), v3(q.x+0.04, q.y+r+0.005, zz+0.3), v3(q.x-0.04, q.y+r+0.005, zz+0.3))
			}
		}
		d := v3(q.x-c+0.4, q.y-c, 0)
		if d.Len() < 0.1 {
			d = v3(-1, 0, 0)
		}
		d = d.Norm()
		m.Extrude(Frame{v3(q.x, q.y, 1.2), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}, [][2]float64{{w * 0.4, 0}, {w * 1.1, 0}, {w * 0.5, q.h * 0.55}}, -0.06, 0.06, 0.02, blk, blk)
	}
	for _, q := range sps[1:] {
		a := v3(sps[0].x, sps[0].y, 3.2)
		b := v3(q.x, q.y, 2.9)
		f := FrameAlong(a, b, v3(0, 0, 1))
		l := b.Sub(a).Len()
		m.SetMat(MatCeramic)
		m.BevelBox(f.At(l/2, 0, 0), l/2, 0.14, 0.08, 0.02, blk.Scale(1.4), blk.Scale(1.6))
		m.SetMat(MatPaint)
		for t := 0.2; t < 0.9; t += 0.3 {
			m.GlowDot(red, f.P(l*t, 0.15, 0.04), 0.03)
		}
	}
	m.Glow(red, v3(c+0.2, c-0.25, 1.3), v3(c+0.2, c+0.25, 1.3), v3(c+0.2, c+0.25, 1.9), v3(c+0.2, c-0.25, 1.9))
	hs1Flag(m, v3(c+1.8, c+0.3, 1.3), 1.4, st.PC)
	hs1Flag(m, v3(c+1.4, c+1.9, 1.0), 1.2, st.PC)
}

func xsaMonStarkiller(m *Mesh, st *xsaSt) {
	s := st.S
	c := s / 2
	W := xsaW()
	blk := hexc(0x1c1d21)
	blk2 := hexc(0x2a2c32)
	red := xsaRed
	m.SetMat(MatCeramic)
	m.LatheAxis(v3(c, c, 0), v3(0, 0, 1), 0.3, [][2]float64{{0, 3.75}, {1, 3.6}}, 32, blk2, true)
	m.LatheAxis(v3(c, c, 0.3), v3(0, 0, 1), 0.05, [][2]float64{{0, 3.55}, {1, 3.5}}, 32, hs3FOWhite.Scale(0.92), true)
	m.LatheAxis(v3(c, c, 0.35), v3(0, 0, 1), 0.35, [][2]float64{{0, 3.0}, {1, 2.8}}, 32, blk, true)
	h := 3.6 + 0.3*st.Age
	z0 := 0.7
	m.LatheAxis(v3(c, c, z0), v3(0, 0, 1), h, [][2]float64{{0, 1.8}, {0.5, 1.7}, {0.85, 2.0}, {1, 2.3}}, 32, blk2, false)
	k0 := len(m.cur.F)
	m.LatheAxis(v3(c, c, z0+h*0.45), v3(0, 0, 1), h*0.55, [][2]float64{{0, 1.2}, {1, 2.05}}, 32, hexc(0x0a0a0c), true)
	for i := k0; i < len(m.cur.F); i++ {
		f := &m.cur.F[i]
		for a, b := 0, len(f.P)-1; a < b; a, b = a+1, b-1 {
			f.P[a], f.P[b] = f.P[b], f.P[a]
		}
	}
	m.Torus(v3(c, c, z0+h), v3(0, 0, 1), 2.18, 0.12, 32, 6, hs3FOWhite.Scale(0.9))
	for i, t := range []float64{0.55, 0.72, 0.9} {
		r := 1.2 + (2.05-1.2)*(t-0.45)/0.55
		k := len(m.cur.F)
		m.Torus(v3(c, c, z0+h*t), v3(0, 0, 1), r-0.05, 0.05+0.01*float64(i), 32, 4, red)
		for j := k; j < len(m.cur.F); j++ {
			m.cur.F[j].Glow = true
		}
	}
	k := len(m.cur.F)
	m.LatheAxis(v3(c, c, z0+h*0.46), v3(0, 0, 1), 0.02, [][2]float64{{0, 1.15}, {1, 1.15}}, 24, hexc(0xff6040), true)
	for j := k; j < len(m.cur.F); j++ {
		m.cur.F[j].Glow = true
	}
	for i := 0; i < 6; i++ {
		a := float64(i)*math.Pi/3 + math.Pi/6
		d := v3(math.Cos(a), math.Sin(a), 0)
		f := Frame{v3(c, c, 0.35), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}
		m.SetMat(MatCeramic)
		m.Extrude(f, [][2]float64{{1.7, 0}, {3.3, 0}, {3.3, 0.25}, {2.2, h * 0.75}, {1.85, h * 0.8}}, -0.22, 0.22, 0.04, blk, blk)
		m.SetMat(MatPaint)
		m.Glow(red, f.P(2.6, 0.225, 0.4), f.P(3.1, 0.225, 0.25), f.P(3.1, 0.225, 0.32), f.P(2.6, 0.225, 0.5))
		m.BevelBox(f.At(2.0, 0, h*0.78), 0.12, 0.23, 0.05, 0.015, hs3FOWhite.Scale(0.9), hs3FOWhite.Scale(0.9))
	}
	for _, a := range []float64{0.2, 0.55, 0.9, 1.25} {
		d := v3(math.Cos(a), math.Sin(a), 0)
		p0 := v3(c, c, z0+0.3).Add(d.Mul(1.79))
		p1 := v3(c, c, z0+h*0.5).Add(d.Mul(1.71))
		u := v3(-d.Y, d.X, 0).Mul(0.04)
		m.Glow(red, p0.Sub(u), p0.Add(u), p1.Add(u), p1.Sub(u))
	}
	hs3FOEmblem(m, v3(c+3.0, c, 0.36), v3(1, 0, 0.3), 0.4)
	hs1Flag(m, v3(c+3.2, c+1.4, 0.35), 1.2, st.PC)
	hs1Flag(m, v3(c+1.4, c+3.2, 0.35), 1.2, st.PC)
	_ = W
}

type xsaSt struct {
	K                                    int
	Wall, Wall2, Edge, Band, Base, BaseT RGB
	Win, Lamp, Trim, Dark                RGB
	Camo1, Camo2                         RGB
	PC                                   RGB
	Age                                  float64
	A                                    int
	S                                    float64
}

var (
	xsaBlk    = hexc(0x161719)
	xsaYellow = hexc(0xd8b840)
	xsaRed    = hexc(0xff2a22)
)

func xsaStyle(c *SFBCtx, k int) *xsaSt {
	s := &xsaSt{K: k, PC: c.PC, Age: float64(c.Age), A: c.Age, S: c.S}
	switch k {
	case 0:
		s.Wall, s.Wall2, s.Edge, s.Band = hexc(0xb4b8bc), hexc(0x9ca0a6), hexc(0x4a4e52), hexc(0x1a1b1e)
		s.Base, s.BaseT = hexc(0x6a6e72), hexc(0x80848a)
		s.Win, s.Lamp, s.Trim, s.Dark = hexc(0xc8dcf0), hs1Warn, hexc(0x5c6064), hexc(0x2c2e32)
	case 1:
		s.Wall, s.Wall2, s.Edge, s.Band = hexc(0x80848a), hexc(0x6a6e74), hexc(0x3a3c40), hexc(0x26385e)
		s.Base, s.BaseT = hexc(0x8e8c84), hexc(0x96948c)
		s.Win, s.Lamp, s.Trim, s.Dark = hexc(0xd8ffd0), hs1Warn, hexc(0x4e5054), hexc(0x24262a)
		s.Camo1, s.Camo2 = hexc(0x5a6236), hexc(0xa08e60)
	default:
		s.Wall, s.Wall2, s.Edge, s.Band = hexc(0x23252a), hexc(0x30333a), hexc(0x15161a), xsaRed
		s.Base, s.BaseT = hexc(0x2a2c32), hexc(0x34373e)
		s.Win, s.Lamp, s.Trim, s.Dark = xsaRed, xsaRed, hexc(0xe2e3e4), hexc(0x101114)
	}
	return s
}

func xsaW() Frame {
	return WorldFrame()
}

func xsaPlinth(m *Mesh, st *xsaSt, cx, cy, w, d float64) float64 {
	W := xsaW()
	ch := math.Min(w, d) * 0.2
	switch st.K {
	case 2:
		m.SetMat(MatCeramic)
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(w, d, ch), 0, 0.1, 0.03, st.Base, st.BaseT)
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(w-0.12, d-0.12, ch*0.9), 0.1, 0.13, 0.012, st.Trim, st.Trim)
		m.SetMat(MatPaint)
		return 0.13
	case 1:
		m.SetMat(MatCut)
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(w, d, ch), 0, 0.09, 0.03, st.Base, st.BaseT)
		m.SetMat(MatPaint)
		return 0.09
	}
	m.SetMat(MatFerro)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(w, d, ch), 0, 0.1, 0.03, st.Base, st.BaseT)
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(w-0.12, d-0.12, ch*0.92), 0.1, 0.125, 0.01, st.Edge, hexc(0x5c6064))
	return 0.125
}

func xsaBlock(m *Mesh, st *xsaSt, cx, cy, hx, hy, z0, z1, in float64) float64 {
	h := z1 - z0
	if st.K == 2 {
		hs3FOLean(m, cx-hx, cy-hy, cx+hx, cy+hy, z0, h, in, st.Wall, st.Trim, h > 0.45)
		return z1 + 0.045
	}
	ch := math.Min(hx, hy) * 0.1
	m.SetMat(ternMat(st.K == 1, MatFerro, MatPaint))
	hs3Batter(m, cx, cy, hx, hy, z0, z1, in, ch, st.Wall, true)
	m.SetMat(MatPaint)
	ring := func(t0, t1 float64, col RGB) {
		a, b := in*t0, in*t1
		f := Frame{v3(cx, cy, z0+h*t0), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}
		sec := func(x, y float64) [][2]float64 {
			return [][2]float64{{-y + ch, -x}, {y - ch, -x}, {y, -x + ch}, {y, x - ch}, {y - ch, x}, {-y + ch, x}, {-y, x - ch}, {-y, -x + ch}}
		}
		o := 0.008
		m.LoftF(f, []float64{0, h * (t1 - t0)}, [][][2]float64{sec(hx-a+o, hy-a+o), sec(hx-b+o, hy-b+o)}, col, false)
	}
	if st.K == 0 {
		ring(0.3, 0.3+0.07/h, st.Band)
		ring(1-0.11/h, 1-0.04/h, st.Band)
	} else {
		ring(1-0.12/h, 1-0.04/h, st.Band)
		xsaCamo(m, st, cx, cy, hx, hy, z0, z1, in)
		for _, side := range []int{0, 1} {
			f := xsaFace(cx, cy, hx, hy, z0, z1, in, side)
			L := ternF(side == 0, hy, hx) - 0.08
			hs1Rivets(m, f.P(-L, 0.004, 0.06), f.P(L, 0.004, 0.06), f.Y, 0.14, 0.012, st.Edge)
		}
	}
	top := in
	m.BevelBox(xsaW().At(cx, cy, z1+0.015), hx-top+0.02, hy-top+0.02, 0.018, 0.01, st.Edge, st.Wall2)
	return z1 + 0.033
}

func xsaFace(cx, cy, hx, hy, z0, z1, in float64, side int) Frame {
	lean := in / math.Max(0.01, z1-z0)
	switch side {
	case 0:
		return hs1Wall(v3(cx+hx, cy, z0), v3(1, 0, 0), lean)
	case 1:
		return hs1Wall(v3(cx, cy+hy, z0), v3(0, 1, 0), lean)
	case 2:
		return hs1Wall(v3(cx, cy-hy, z0), v3(0, -1, 0), lean)
	}
	return hs1Wall(v3(cx-hx, cy, z0), v3(-1, 0, 0), lean)
}

func xsaCamo(m *Mesh, st *xsaSt, cx, cy, hx, hy, z0, z1, in float64) {
	m.SetMat(MatFlat)
	h := z1 - z0
	for side := 0; side < 2; side++ {
		f := xsaFace(cx, cy, hx, hy, z0, z1, in, side)
		L := ternF(side == 0, hy, hx)
		n := int(L/0.32) + 1
		for i := 0; i < n; i++ {
			k := float64(i)
			a := -L + 0.18 + (2*L-0.36)*(k+0.5)/float64(n)
			z := h * (0.3 + 0.35*math.Abs(math.Sin(k*1.9+float64(side)*0.7)))
			col := []RGB{st.Camo1, st.Camo2, st.Camo1.Scale(0.8)}[(i+side)%3]
			stpCBBlob(m, col, f.P(a, 0.006, z), f.X, f.Z, math.Min(0.17, L*0.25), math.Min(0.09, h*0.2), i+side*5)
		}
	}
	m.SetMat(MatPaint)
}

func xsaDoor(m *Mesh, st *xsaSt, f Frame, a, w, h float64) {
	fr := st.Edge
	if st.K == 2 {
		fr = st.Trim
	}
	m.SetMat(MatPaint)
	m.BevelBox(f.At(a, 0.02, h/2+0.015), w/2+0.05, 0.03, h/2+0.03, 0.015, fr, fr)
	m.SetMat(MatFlat)
	m.BevelBox(f.At(a, 0.04, h/2), w/2, 0.02, h/2, 0.008, xsaBlk, xsaBlk)
	m.SetMat(MatPaint)
	n := int(h / 0.07)
	for i := 1; i < n; i++ {
		z := float64(i) * h / float64(n)
		m.Groove(f.P(a-w/2+0.02, 0.061, z), f.P(a+w/2-0.02, 0.061, z), f.Y, 0.01, ternRGB(st.K == 2, hexc(0x2a2c30), st.Dark))
	}
	if st.K == 2 {
		for _, d := range []float64{-1, 1} {
			m.Glow(xsaRed, f.P(a+d*(w/2+0.02), 0.052, 0.02), f.P(a+d*(w/2+0.035), 0.052, 0.02), f.P(a+d*(w/2+0.035), 0.052, h), f.P(a+d*(w/2+0.02), 0.052, h))
		}
		m.Glow(xsaRed, f.P(a-w/2, 0.052, h+0.01), f.P(a+w/2, 0.052, h+0.01), f.P(a+w/2, 0.052, h+0.025), f.P(a-w/2, 0.052, h+0.025))
		return
	}
	for _, d := range []float64{-1, 1} {
		m.GlowDot(hexc(0xffc040), f.P(a+d*(w/2+0.08), 0.03, h*0.92), 0.025)
	}
	m.SetMat(MatFlat)
	m.BevelBox(f.At(a, 0.07, 0.012), w/2, 0.03, 0.01, 0.004, xsaYellow, xsaYellow)
	m.SetMat(MatPaint)
}

func xsaSlit(m *Mesh, st *xsaSt, f Frame, a, z, w, h float64) {
	m.SetMat(MatFlat)
	m.BevelBox(f.At(a, 0.006, z), w/2, 0.01, h/2, math.Min(0.006, h*0.3), xsaBlk, xsaBlk)
	m.SetMat(MatPaint)
	g := st.Win
	k := 0.35
	if st.K == 1 {
		g = g.Scale(0.75)
	}
	if st.K == 2 {
		k = 0.18
	}
	m.Glow(g, f.P(a-w/2+0.015, 0.0175, z-h*k), f.P(a+w/2-0.015, 0.0175, z-h*k), f.P(a+w/2-0.015, 0.0175, z+h*k), f.P(a-w/2+0.015, 0.0175, z+h*k))
}

func xsaEmblem(m *Mesh, st *xsaSt, f Frame, a, z, r float64) {
	switch st.K {
	case 2:
		hs3FOEmblem(m, f.P(a, 0.008, z), f.Y, r)
	case 1:
		hs3ImpCrest(m, f.P(a, 0.004, z), f.Y, r, hexc(0x8a8070), hexc(0x2a2c30))
	default:
		hs1ImpCog(m, f.At(a, 0, z), r)
	}
	m.SetMat(MatPaint)
}

func xsaBanner(m *Mesh, st *xsaSt, f Frame, a, z1, w, h float64) {
	switch st.K {
	case 0:
		hs1EmpBanner(m, f, a, z1, w, h, st.PC)
		return
	case 1:
		m.SetMat(MatCloth)
		o := 0.012
		m.Face(st.Band, f.P(a-w/2, o, z1), f.P(a+w/2, o, z1), f.P(a+w/2, o, z1-h), f.P(a-w/2, o, z1-h))
		m.Face(st.PC, f.P(a-w*0.22, o+0.002, z1), f.P(a+w*0.22, o+0.002, z1), f.P(a+w*0.22, o+0.002, z1-h), f.P(a-w*0.22, o+0.002, z1-h))
		m.SetMat(MatPaint)
		hs1Disc(m, Frame{f.P(a, o+0.002, z1-h*0.4), f.X, f.Y, f.Z}, 0.002, w*0.26, 0.004, 12, hexc(0x8a8070))
		return
	}
	m.SetMat(MatCloth)
	o := 0.012
	m.Face(hexc(0x0e0e10), f.P(a-w/2, o, z1), f.P(a+w/2, o, z1), f.P(a+w/2, o, z1-h), f.P(a, o, z1-h-w*0.5), f.P(a-w/2, o, z1-h))
	m.Face(st.PC, f.P(a-w*0.32, o+0.002, z1-0.03), f.P(a+w*0.32, o+0.002, z1-0.03), f.P(a+w*0.32, o+0.002, z1-h+0.02), f.P(a, o+0.002, z1-h-w*0.3), f.P(a-w*0.32, o+0.002, z1-h+0.02))
	m.SetMat(MatPaint)
	hs3FOEmblem(m, f.P(a, o+0.006, z1-h*0.4), f.Y, w*0.24)
	m.SetMat(MatPaint)
}

func xsaMast(m *Mesh, st *xsaSt, p V3, h float64) {
	if st.K != 2 {
		hs1Mast(m, p, h, st.Edge)
		return
	}
	m.SetMat(MatCeramic)
	m.Extrude(Frame{p, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.07, 0}, {0.07, 0}, {0.012, h}, {-0.01, h * 0.96}}, -0.008, 0.008, 0.003, st.Wall2, st.Wall2)
	m.SetMat(MatPaint)
	m.GlowDot(xsaRed, p.Add(v3(0.002, 0, h+0.012)), 0.02)
}

func xsaLamp(m *Mesh, p V3) {
	m.GlowDot(hs1Warn, p, 0.026)
}

func xsaRoofCap(m *Mesh, st *xsaSt, cx, cy, hx, hy, z, h float64) float64 {
	W := xsaW()
	if st.K == 2 {
		m.SetMat(MatCeramic)
		f := Frame{v3(cx, cy, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		sec := func(w, t float64) [][2]float64 {
			return [][2]float64{{-w, 0}, {w, 0}, {w * 0.3, t}, {-w * 0.3, t}}
		}
		m.LoftF(f, []float64{-hx, -hx * 0.4, hx * 0.5, hx}, [][][2]float64{sec(hy*0.8, h*0.6), sec(hy, h), sec(hy, h), sec(hy*0.6, h*0.25)}, st.Wall2, true)
		m.SetMat(MatPaint)
		m.BevelBox(W.At(cx-hx*0.0, cy, z+h+0.006), hx*0.48, hy*0.3, 0.008, 0.004, st.Trim, st.Trim)
		m.Glow(xsaRed, v3(cx+hx*0.5, cy+hy*0.66, z+h*0.62), v3(cx+hx*0.5, cy-hy*0.66, z+h*0.62), v3(cx+hx*0.52, cy-hy*0.62, z+h*0.68), v3(cx+hx*0.52, cy+hy*0.62, z+h*0.68))
		return z + h
	}
	col := ternRGB(st.K == 0, hexc(0x5a5e64), st.Wall2)
	in := math.Min(hx, hy) * 0.35
	m.SetMat(ternMat(st.K == 1, MatFerro, MatPaint))
	hs3Batter(m, cx, cy, hx, hy, z, z+h, in, math.Min(hx, hy)*0.15, col, true)
	m.SetMat(MatPaint)
	f := xsaFace(cx, cy, hx, hy, z, z+h, in, 0)
	xsaSlit(m, st, f, 0, h*0.55, hy*1.2, math.Min(0.06, h*0.25))
	if st.K == 1 {
		f2 := xsaFace(cx, cy, hx, hy, z, z+h, in, 1)
		m.Face(st.Band, f2.P(-hx*0.7, 0.006, h*0.2), f2.P(hx*0.7, 0.006, h*0.2), f2.P(hx*0.7, 0.006, h*0.3), f2.P(-hx*0.7, 0.006, h*0.3))
	}
	return z + h
}

func xsaVent(m *Mesh, st *xsaSt, p V3, hx, hy float64) {
	m.SetMat(MatGrate)
	m.BevelBox(xsaW().At(p.X, p.Y, p.Z+0.03), hx, hy, 0.03, 0.01, st.Edge, ternRGB(st.K == 2, hexc(0x26282e), hexc(0x3a3e42)))
	m.SetMat(MatPaint)
}

func xsaTank(m *Mesh, st *xsaSt, p V3, r, h float64) {
	col := ternRGB(st.K == 2, st.Wall2, st.Wall.Scale(0.97))
	up := v3(0, 0, 1)
	m.SetMat(MatPaint)
	m.LatheAxis(p, up, h, [][2]float64{{0, r * 1.04}, {0.04, r}, {0.86, r}, {0.94, r * 0.86}, {1, r * 0.45}}, 16, col, true)
	bc := ternRGB(st.K == 2, st.Trim, st.Band)
	if st.K == 1 {
		bc = st.Edge
	}
	for _, t := range []float64{0.28, 0.66} {
		m.LatheAxis(p.Add(v3(0, 0, h*t)), up, 0.035, [][2]float64{{0, r * 1.025}, {1, r * 1.025}}, 16, bc, false)
	}
	if st.K == 2 {
		m.LatheAxis(p.Add(v3(0, 0, h*0.47)), up, 0.012, [][2]float64{{0, r * 1.02}, {1, r * 1.02}}, 16, xsaRed, false)
		for i := len(m.cur.F) - 16; i < len(m.cur.F); i++ {
			m.cur.F[i].Glow = true
		}
	}
	d := v3(0.7, 0.7, 0).Norm()
	m.SetMat(MatMetal)
	for _, s := range []float64{-1, 1} {
		q := p.Add(d.Mul(r + 0.02)).Add(v3(-d.Y, d.X, 0).Mul(s * 0.03))
		m.Tube(q, q.Add(v3(0, 0, h*0.92)), 0.006, 4, st.Edge)
	}
	m.SetMat(MatPaint)
}

func xsaDish(m *Mesh, st *xsaSt, p V3, h, r float64, aim V3) {
	aim = aim.Norm()
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), r*0.12, 8, st.Edge)
	top := p.Add(v3(0, 0, h))
	m.BevelBox(Frame{top, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, r*0.18, r*0.18, r*0.12, r*0.04, st.Edge, st.Edge)
	m.SetMat(MatPaint)
	dc := ternRGB(st.K == 2, hexc(0x3a3d44), hexc(0xc8ccd0))
	m.LatheAxis(top.Sub(aim.Mul(r*0.05)), aim, r*0.42, [][2]float64{{0, r * 0.12}, {0.35, r * 0.55}, {0.8, r * 0.92}, {1, r}}, 18, dc, true)
	m.SetMat(MatMetal)
	for i := 0; i < 3; i++ {
		a := float64(i) * 2 * math.Pi / 3
		u := aim.Cross(v3(0, 0, 1))
		if u.Len() < 1e-6 {
			u = v3(1, 0, 0)
		}
		u = u.Norm()
		w := aim.Cross(u).Norm()
		rim := top.Add(aim.Mul(r * 0.4)).Add(u.Mul(math.Cos(a) * r * 0.9)).Add(w.Mul(math.Sin(a) * r * 0.9))
		m.Tube(rim, top.Add(aim.Mul(r*0.95)), r*0.025, 4, st.Edge)
	}
	m.LatheAxis(top.Add(aim.Mul(r*0.9)), aim, r*0.15, [][2]float64{{0, r * 0.07}, {1, r * 0.05}}, 8, st.Edge, true)
	m.SetMat(MatPaint)
}

func xsaPad(m *Mesh, st *xsaSt, cx, cy, r, z float64, hex bool) float64 {
	n := 8
	if hex {
		n = 6
	}
	poly := make([][2]float64, n)
	for i := 0; i < n; i++ {
		a := float64(i)*2*math.Pi/float64(n) + math.Pi/float64(n)
		poly[i] = [2]float64{math.Cos(a) * r, math.Sin(a) * r}
	}
	W := xsaW()
	m.SetMat(MatFerro)
	pc := ternRGB(st.K == 2, hexc(0x2a2c30), hexc(0x5c6066))
	m.ExtrudeZ(W.At(cx, cy, 0), poly, z, z+0.05, 0.015, st.Edge, pc)
	m.SetMat(MatFlat)
	mk := ternRGB(st.K == 2, st.Trim, hexc(0xe0e0d8))
	in := polyInset(poly, r*0.12)
	in2 := polyInset(poly, r*0.16)
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		m.Face(mk, v3(cx+in[i][0], cy+in[i][1], z+0.052), v3(cx+in[j][0], cy+in[j][1], z+0.052), v3(cx+in2[j][0], cy+in2[j][1], z+0.052), v3(cx+in2[i][0], cy+in2[i][1], z+0.052))
	}
	if st.K == 2 {
		m.Glow(xsaRed.Scale(0.8), v3(cx+r*0.3, cy, z+0.053), v3(cx-r*0.2, cy+r*0.25, z+0.053), v3(cx-r*0.2, cy-r*0.25, z+0.053))
	} else {
		k := r * 0.3
		m.Face(xsaYellow, v3(cx-k, cy-0.03, z+0.053), v3(cx+k, cy-0.03, z+0.053), v3(cx+k, cy+0.03, z+0.053), v3(cx-k, cy+0.03, z+0.053))
		m.Face(xsaYellow, v3(cx-0.03, cy-k, z+0.053), v3(cx+0.03, cy-k, z+0.053), v3(cx+0.03, cy+k, z+0.053), v3(cx-0.03, cy+k, z+0.053))
	}
	m.SetMat(MatPaint)
	lc := ternRGB(st.K == 2, xsaRed, hexc(0xf0f4ff))
	for i := 0; i < n; i++ {
		p := poly[i]
		m.GlowDot(lc, v3(cx+p[0]*0.93, cy+p[1]*0.93, z+0.065), 0.022)
	}
	return z + 0.05
}

func xsaCrane(m *Mesh, st *xsaSt, p V3, h, arm, yaw float64) {
	col := ternRGB(st.K == 2, st.Wall2, hexc(0x8a8e94))
	if st.K == 1 {
		col = hexc(0x7a7a5a)
	}
	f := xsaW().At(p.X, p.Y, p.Z).Yaw(yaw)
	m.SetMat(MatMetal)
	w := 0.05
	for _, a := range []float64{-1, 1} {
		for _, b := range []float64{-1, 1} {
			m.Tube(f.P(a*w, b*w, 0), f.P(a*w, b*w, h), 0.01, 4, col)
		}
	}
	for z := 0.12; z < h; z += 0.16 {
		m.Tube(f.P(-w, -w, z), f.P(w, w, z+0.12), 0.006, 4, col)
		m.Tube(f.P(-w, w, z), f.P(w, -w, z+0.12), 0.006, 4, col)
	}
	m.SetMat(MatPaint)
	m.BevelBox(f.At(0, 0, h+0.04), 0.08, 0.08, 0.05, 0.012, col, col)
	m.BevelBox(f.At(arm*0.4, 0, h+0.1), arm*0.6, 0.03, 0.025, 0.008, ternRGB(st.K == 0, xsaYellow, col), col)
	m.BevelBox(f.At(-0.14, 0, h+0.09), 0.07, 0.06, 0.05, 0.01, st.Edge, st.Edge)
	m.SetMat(MatMetal)
	hk := f.P(arm*0.9, 0, h+0.08)
	m.Tube(hk, hk.Add(v3(0, 0, -h*0.5)), 0.004, 4, hs1Gun)
	m.BevelBox(Frame{hk.Add(v3(0, 0, -h*0.5)), f.X, f.Y, f.Z}, 0.02, 0.02, 0.025, 0.006, hs1Gun, hs1Gun)
	m.SetMat(MatPaint)
	xsaLamp(m, f.P(arm, 0, h+0.13))
}

func xsaStack(m *Mesh, st *xsaSt, p V3, r, h float64) {
	col := ternRGB(st.K == 2, st.Wall2, st.Edge)
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r * 1.2}, {0.08, r}, {0.92, r}, {1, r * 1.1}}, 12, col, true)
	m.SetMat(MatFlat)
	m.LatheAxis(p.Add(v3(0, 0, h-0.002)), v3(0, 0, 1), 0.004, [][2]float64{{0, r * 0.85}, {1, r * 0.85}}, 12, xsaBlk, true)
	m.SetMat(MatPaint)
	bc := ternRGB(st.K == 2, xsaRed, ternRGB(st.K == 1, st.Band, xsaYellow))
	m.LatheAxis(p.Add(v3(0, 0, h*0.8)), v3(0, 0, 1), 0.03, [][2]float64{{0, r * 1.03}, {1, r * 1.03}}, 12, bc, false)
}

func xsaFence(m *Mesh, st *xsaSt, a, b V3, h float64) {
	col := ternRGB(st.K == 2, st.Wall2, st.Edge)
	l := b.Sub(a).Len()
	n := int(l/0.35) + 1
	m.SetMat(MatMetal)
	for i := 0; i <= n; i++ {
		p := lerp3(a, b, float64(i)/float64(n))
		m.Tube(p, p.Add(v3(0, 0, h)), 0.014, 4, col)
	}
	for _, z := range []float64{h * 0.45, h * 0.9} {
		m.Tube(a.Add(v3(0, 0, z)), b.Add(v3(0, 0, z)), 0.007, 4, col)
	}
	m.SetMat(MatPaint)
}

func xsaGun(m *Mesh, st *xsaSt, p V3, s float64, n int, bl, yaw float64) {
	f := xsaW().At(p.X, p.Y, p.Z).Yaw(yaw)
	col := ternRGB(st.K == 2, st.Wall2, st.Wall)
	m.SetMat(MatPaint)
	m.LatheAxis(p.Add(v3(0, 0, -0.02*s)), v3(0, 0, 1), 0.06*s, [][2]float64{{0, 0.24 * s}, {1, 0.22 * s}}, 14, st.Edge, true)
	if st.K == 2 {
		m.Extrude(Frame{f.O.Add(f.Z.Mul(0.04 * s)), f.X, f.Y, f.Z}, [][2]float64{{-0.22 * s, 0}, {0.18 * s, 0}, {0.3 * s, 0.06 * s}, {0.1 * s, 0.17 * s}, {-0.2 * s, 0.17 * s}}, -0.16*s, 0.16*s, 0.02*s, col, col)
		m.Glow(xsaRed, f.P(0.12*s, 0.161*s, 0.12*s), f.P(-0.15*s, 0.161*s, 0.12*s), f.P(-0.15*s, 0.161*s, 0.14*s), f.P(0.12*s, 0.161*s, 0.14*s))
	} else {
		m.Extrude(Frame{f.O.Add(f.Z.Mul(0.04 * s)), f.X, f.Y, f.Z}, [][2]float64{{-0.2 * s, 0}, {0.16 * s, 0}, {0.22 * s, 0.07 * s}, {0.16 * s, 0.17 * s}, {-0.18 * s, 0.17 * s}, {-0.22 * s, 0.1 * s}}, -0.15*s, 0.15*s, 0.025*s, col, col.Scale(1.05))
		m.SetMat(MatFlat)
		m.BevelBox(f.At(0.19*s, 0, 0.17*s), 0.012*s, 0.08*s, 0.015*s, 0.004*s, xsaBlk, xsaBlk)
		m.SetMat(MatPaint)
		if st.K == 1 {
			m.Face(st.Band, f.P(-0.15*s, 0.1515*s, 0.1*s), f.P(0.1*s, 0.1515*s, 0.1*s), f.P(0.1*s, 0.1515*s, 0.13*s), f.P(-0.15*s, 0.1515*s, 0.13*s))
		}
	}
	m.SetMat(MatMetal)
	for i := 0; i < n; i++ {
		y := (float64(i) - float64(n-1)/2) * 0.08 * s
		b0 := f.P(0.15*s, y, 0.11*s)
		m.Tube(b0, f.P(0.15*s+bl, y, 0.11*s), 0.022*s, 8, hs1Gun)
		m.Tube(f.P(0.15*s+bl*0.7, y, 0.11*s), f.P(0.15*s+bl, y, 0.11*s), 0.03*s, 8, hs1Gun.Scale(1.25))
	}
	m.SetMat(MatPaint)
	xsaLamp(m, f.P(-0.1*s, 0, 0.23*s))
}

var xsaFactions = map[string]int{"remnant": 1}

func xsaBld(m *Mesh, b BKind, c *SFBCtx, k int) bool {
	if araBld(m, b, c) {
		return true
	}
	st := xsaStyle(c, k)
	fn := map[BKind]func(m *Mesh, st *xsaSt){BHouse: xsaHouse, BMill: xsaMill, BLumber: xsaLumber, BMining: xsaMining, BStable: xsaMechFactory, BSiege: xsaHeavyFactory, BAirbase: xsaAirbase, BDock: xsaShipyard, BFarm: xsaFarm, BBlacksmith: xsaWarCenter, BMarket: xsaSpaceport, BMonastery: xsaTemple, BUniversity: xsaResearch, BCastle: xsaFortress, BTower: xsaSentry, BWonder: xsaMonument, BNursery: xsaNursery, BDefInf: xsaLightTurret, BDefVeh: xsaMediumTurret, BDefAir: xsaAATurret, BSpecA: xsaPowerCore}[b]
	if fn == nil {
		return false
	}
	m.ZBuf = true
	fn(m, st)
	return true
}

func xsaWallSt(f *SFFaction, pc RGB, k int) *xsaSt {
	return xsaStyle(&SFBCtx{F: f, PC: pc, Age: 2, S: 1}, k)
}

func xsaWallMesh(f *SFFaction, pc RGB, mask int, fort bool, k int) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	st := xsaWallSt(f, pc, k)
	if mask == 0 {
		mask = 1 | 4
	}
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
		sd := v3(-dir.Y, dir.X, 0)
		fr := Frame{v3(cx, cy, 0).Add(dir.Mul(l / 2)), dir, sd, v3(0, 0, 1)}
		sec := [][2]float64{{-0.15, 0}, {0.15, 0}, {0.15, 0.06}, {0.11, h}, {-0.11, h}, {-0.15, 0.06}}
		m.SetMat(ternMat(k == 1, MatFerro, ternMat(k == 2, MatCeramic, MatPaint)))
		m.LoftF(fr, []float64{-l / 2, l/2 + 0.02}, [][][2]float64{sec, sec}, st.Wall, true)
		m.SetMat(MatPaint)
		base := ternRGB(k == 2, st.Trim, st.Base)
		m.BevelBox(fr.At(0, 0, 0.04), l/2+0.01, 0.17, 0.04, 0.01, base, base)
		m.BevelBox(fr.At(0, 0, h+0.015), l/2+0.01, 0.13, 0.018, 0.006, st.Edge, st.Wall2)
		for _, s := range []float64{-1, 1} {
			lean := 0.04 / h
			out := sd.Mul(s)
			wf := hs1Wall(fr.P(0, s*0.15, 0), out, lean)
			switch k {
			case 2:
				m.Glow(xsaRed, wf.P(-l/2+0.04, 0.004, h*0.55), wf.P(l/2-0.04, 0.004, h*0.55), wf.P(l/2-0.04, 0.004, h*0.58), wf.P(-l/2+0.04, 0.004, h*0.58))
				m.Face(st.Trim, wf.P(-l/2, 0.004, h-0.07), wf.P(l/2, 0.004, h-0.07), wf.P(l/2, 0.004, h-0.05), wf.P(-l/2, 0.004, h-0.05))
			case 1:
				m.Face(st.Band, wf.P(-l/2, 0.004, h-0.12), wf.P(l/2, 0.004, h-0.12), wf.P(l/2, 0.004, h-0.06), wf.P(-l/2, 0.004, h-0.06))
				hs1Rivets(m, wf.P(-l/2+0.05, 0.004, 0.14), wf.P(l/2-0.05, 0.004, 0.14), out, 0.12, 0.011, st.Edge)
				m.SetMat(MatFlat)
				stpCBBlob(m, []RGB{st.Camo1, st.Camo2}[(d+int(s+1))%2], wf.P(0, 0.006, h*0.45), wf.Z, wf.X, 0.12, math.Min(0.18, l*0.3), d*3+int(s+1))
				m.SetMat(MatPaint)
			default:
				m.Face(st.Band, wf.P(-l/2, 0.004, h*0.32), wf.P(l/2, 0.004, h*0.32), wf.P(l/2, 0.004, h*0.38), wf.P(-l/2, 0.004, h*0.38))
				m.Face(st.Band, wf.P(-l/2, 0.004, h-0.1), wf.P(l/2, 0.004, h-0.1), wf.P(l/2, 0.004, h-0.05), wf.P(-l/2, 0.004, h-0.05))
			}
			n := int(math.Max(1, math.Round(l/0.3)))
			for i := 1; i < n+1; i++ {
				x := -l/2 + l*float64(i)/float64(n+1)
				m.Groove(wf.P(x, 0.004, 0.1), wf.P(x, 0.004, h-0.14), out, 0.01, st.Edge)
			}
		}
	}
	W := WorldFrame()
	m.SetMat(ternMat(k == 1, MatFerro, MatPaint))
	hs3Batter(m, cx, cy, 0.19, 0.19, 0, h+0.14, 0.04, 0.03, st.Wall2, true)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cx, cy, 0.05), 0.21, 0.21, 0.05, 0.012, ternRGB(k == 2, st.Trim, st.Base), st.BaseT)
	m.BevelBox(W.At(cx, cy, h-0.06), 0.175, 0.175, 0.025, 0.006, pc, pc)
	m.BevelBox(W.At(cx, cy, h+0.16), 0.16, 0.16, 0.02, 0.008, st.Edge, st.Edge)
	if k == 2 {
		m.Glow(xsaRed, v3(cx+0.177, cy-0.08, h*0.5), v3(cx+0.177, cy+0.08, h*0.5), v3(cx+0.177, cy+0.08, h*0.53), v3(cx+0.177, cy-0.08, h*0.53))
	}
	xsaLamp(m, v3(cx, cy, h+0.21))
	return m
}

func xsaGateMesh(f *SFFaction, pc RGB, axis int, open, fort bool, k int) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	st := xsaWallSt(f, pc, k)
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
	for i, x := range []float64{0.42, L - 0.42} {
		c := fr.P(x, 0, 0)
		top := xsaBlock(m, st, c.X, c.Y, 0.36, 0.36, 0, h+0.2, 0.06)
		xsaLamp(m, v3(c.X, c.Y, top+0.03))
		for side := 0; side < 2; side++ {
			wf := xsaFace(c.X, c.Y, 0.36, 0.36, 0, h+0.2, 0.06, side)
			xsaSlit(m, st, wf, 0, (h+0.2)*0.72, 0.4, 0.05)
			if side == 0 && i == 0 || side == 1 && i == 1 {
				xsaEmblem(m, st, wf, 0, (h+0.2)*0.42, 0.12)
			}
		}
	}
	g := ternRGB(k == 2, st.Wall2, st.Wall)
	m.SetMat(ternMat(k == 1, MatFerro, MatPaint))
	for _, x := range []float64{0.82, L - 0.82} {
		m.BevelBox(fr.At(x, 0, h/2), 0.05, 0.24, h/2, 0.012, g, g)
	}
	m.BevelBox(fr.At(L/2, 0, h-0.09), L/2-0.75, 0.26, 0.11, 0.02, g, st.Wall2)
	m.SetMat(MatPaint)
	m.BevelBox(fr.At(L/2, 0, h+0.035), L/2-0.74, 0.22, 0.02, 0.006, st.Edge, st.Wall2)
	for _, s := range []float64{-1, 1} {
		a, b := fr.P(0.8, s*0.262, h-0.12), fr.P(L-0.8, s*0.262, h-0.12)
		n := fr.Y.Mul(s)
		up := v3(0, 0, 0.025)
		switch k {
		case 2:
			m.Glow(xsaRed, a.Sub(up), b.Sub(up), b.Add(up.Mul(0.3)), a.Add(up.Mul(0.3)))
		default:
			m.Face(st.Band, a.Sub(up), b.Sub(up), b.Add(up), a.Add(up))
		}
		_ = n
		ef := Frame{fr.P(L/2, s*0.262, 0), fr.X.Mul(s), fr.Y.Mul(s), fr.Z}
		xsaEmblem(m, st, ef, 0, h-0.09, 0.09)
	}
	dz := 0.0
	if open {
		dz = h - 0.32
	}
	dh := h - 0.2 - dz*0.98
	if dh > 0.04 {
		dc := ternRGB(k == 2, hexc(0x2a2c32), st.Edge.Mix(st.Wall, 0.3))
		m.BevelBox(fr.At(L/2, 0, dz+dh/2), L/2-0.87, 0.07, dh/2, 0.012, dc, dc)
		for _, s := range []float64{-1, 1} {
			for i := 1; i < 5; i++ {
				z := dz + dh*float64(i)/5
				m.Groove(fr.P(0.9, s*0.071, z), fr.P(L-0.9, s*0.071, z), fr.Y.Mul(s), 0.012, hs3Black)
			}
			p0, p1 := fr.P(1.0, s*0.072, dz+dh*0.5-0.03), fr.P(L-1.0, s*0.072, dz+dh*0.5-0.03)
			m.Face(pc, p0, p1, p1.Add(v3(0, 0, 0.06)), p0.Add(v3(0, 0, 0.06)))
			if k != 2 && dh > 0.2 {
				for i := 0; i < 8; i++ {
					x0 := 0.95 + float64(i)*(L-1.9)/8
					x1 := x0 + (L-1.9)/8
					c := ternRGB(i%2 == 0, xsaYellow, xsaBlk)
					m.Face(c, fr.P(x0, s*0.073, dz+0.02), fr.P(x1, s*0.073, dz+0.02), fr.P(x1, s*0.073, dz+0.07), fr.P(x0, s*0.073, dz+0.07))
				}
			}
		}
	}
	return m
}

func xsbArch(w, h, t, z0 float64, n int) [][2]float64 {
	var out [][2]float64
	for i := 0; i <= n; i++ {
		a := float64(i) / float64(n) * math.Pi
		out = append(out, [2]float64{math.Cos(a) * w / 2, z0 + math.Sin(a)*h})
	}
	for i := n; i >= 0; i-- {
		a := float64(i) / float64(n) * math.Pi
		out = append(out, [2]float64{math.Cos(a) * (w/2 - t), z0 + math.Sin(a)*(h-t)})
	}
	return out
}

func xsbBld(m *Mesh, k BKind, c *SFBCtx) bool {
	if araBld(m, k, c) {
		return true
	}
	st := xsbStyle(c.F.Key)
	switch k {
	case BHouse:
		xsbHouse(m, c, st)
	case BMill:
		xsbMill(m, c, st)
	case BLumber:
		xsbLumber(m, c, st)
	case BMining:
		xsbMining(m, c, st)
	case BFarm:
		xsbFarm(m, c, st)
	case BNursery:
		xsbNursery(m, c, st)
	case BStable:
		xsbMechFactory(m, c, st)
	case BBlacksmith:
		xsbWarCenter(m, c, st)
	case BSiege:
		xsbHeavyFactory(m, c, st)
	case BUniversity:
		xsbResearch(m, c, st)
	case BTower:
		xsbSentry(m, c, st)
	case BSpecA:
		xsbPowerCore(m, c, st)
	case BDefInf, BDefVeh, BDefAir:
		xsbTurret(m, c, st, k)
	default:
		return xsbBld2(m, k, c, st)
	}
	return true
}

func xsbFaces(bx, by, z0, hx, hy float64) (Frame, Frame) {
	return xsbWallF(v3(bx+hx, by, z0), v3(1, 0, 0)), xsbWallF(v3(bx, by+hy, z0), v3(0, 1, 0))
}

func xsbShed(m *Mesh, st *xsbSt, cx, cy, z0, hx, hy, h float64) {
	W := xsbW()
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.BevelBox(W.At(cx+q[0]*(hx-0.04), cy+q[1]*(hy-0.04), z0+h/2), 0.025, 0.025, h/2, 0.008, st.Rib, st.Rib)
	}
	m.SetMat(MatPaint)
	switch st.F {
	case 0:
		f := Frame{v3(cx, cy, z0+h), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		var prof [][2]float64
		for i := 0; i <= 8; i++ {
			a := 0.6 + float64(i)/8*(math.Pi-1.2)
			prof = append(prof, [2]float64{math.Cos(a) * hy * 1.25, math.Sin(a)*hy*1.25 - math.Sin(0.6)*hy*1.25})
		}
		m.Extrude(f, prof, -hx-0.04, hx+0.04, 0.01, st.Roof.Scale(0.94), st.Roof)
		m.BevelBox(W.At(cx, cy+hy*0.98, z0+h-0.01), hx+0.04, 0.012, 0.02, 0.006, st.Band, st.Band)
	case 1:
		m.BevelBox(W.At(cx, cy, z0+h+0.03), hx+0.05, hy+0.05, 0.03, 0.012, st.Wall, st.Wall)
		m.BevelBox(W.At(cx, cy, z0+h+0.005), hx+0.052, hy+0.052, 0.008, 0.003, st.Band, st.Band)
	default:
		m.SetMat(MatScrap)
		m.BevelBox(W.At(cx, cy, z0+h+0.02).Roll(0.08), hx+0.06, hy+0.06, 0.018, 0.008, hexc(0x6a6a48), hexc(0x767650))
		xsbNet(m, cx, cy, z0+h+0.06, hx*0.8, hy*0.8, 5)
	}
	m.SetMat(MatPaint)
}

func xsbHouse(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	z0 := xsbGround(m, c, st, 0.92)
	bx, by := cx-0.05*s, cy+0.03*s
	hx, hy, h := 0.3*s, 0.25*s, 0.4+0.03*age
	xsbBerm(m, st, bx, by, z0, hx, hy, h, 11)
	top := xsbBlock(m, st, bx, by, z0, hx, hy, h)
	ff, fy := xsbFaces(bx, by, z0, hx, hy)
	xsbDoor(m, st, ff, -hy*0.25, 0.1, 0.28)
	xsbWin(m, st, ff, hy*0.38, 0.22, 0.06, 0.05)
	xsbWin(m, st, fy, -hx*0.4, 0.24, 0.07, 0.05)
	xsbEmblem(m, st, fy.At(hx*0.3, 0.004, h*0.5), 0.09, c.PC)
	xsbPipes(m, st, fy.P(-hx*0.8, 0.03, 0.08), fy.P(hx*0.8, 0.03, 0.08), 1+min(c.Age, 1), 0.014, 0.04)
	xsbDish(m, st, v3(bx-hx*0.45, by-hy*0.1, top-0.04), 0.1, 0.11+0.02*age, v3(0.5, 0.6, 0.7))
	if c.Age >= 1 {
		ax, ay := bx+hx*0.35, by-hy-0.18*s
		xsbBlock(m, st, ax, ay, z0, 0.14*s, 0.12*s, 0.28)
		xsbWin(m, st, xsbWallF(v3(ax+0.14*s, ay, z0), v3(1, 0, 0)), 0, 0.15, 0.05, 0.04)
	}
	if c.Age >= 2 {
		xsbTankV(m, st, v3(cx+0.36*s, cy+0.33*s, z0), 0.09, 0.42)
	}
	if c.Age >= 3 {
		hs1Mast(m, v3(bx+hx*0.2, by+hy*0.3, top-0.05), 0.5, st.Metal)
	}
	hs1Crates(m, v3(cx+0.37*s, cy-0.05*s, z0), ternRGB(st.F == 2, hexc(0x5a5a3a), hexc(0x8a7458)))
}

func xsbMill(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	z0 := xsbGround(m, c, st, 0.94)
	bx, by := cx-0.06*s, cy+0.1*s
	hx, hy, h := 0.3*s, 0.22*s, 0.42+0.03*age
	for i, x := range []float64{-0.24, 0.12} {
		xsbTankV(m, st, v3(cx+x*s, cy-0.27*s, z0), 0.13*s, 0.72+0.08*age+0.06*float64(i))
	}
	xsbBerm(m, st, bx, by, z0, hx, hy, h, 21)
	top := xsbBlock(m, st, bx, by, z0, hx, hy, h)
	ff, fy := xsbFaces(bx, by, z0, hx, hy)
	xsbDoor(m, st, ff, 0, 0.17, 0.3)
	xsbWin(m, st, fy, -hx*0.5, 0.24, 0.07, 0.05)
	xsbEmblem(m, st, fy.At(hx*0.35, 0.004, h*0.5), 0.09, c.PC)
	xsbFan(m, st, v3(bx-hx*0.3, by, top-0.02), 0.09)
	xsbPipes(m, st, v3(cx-0.24*s, cy-0.16*s, z0+0.5), v3(cx-0.24*s, by-hy+0.02, z0+0.5), 1, 0.02, 0)
	xsbPipes(m, st, v3(cx+0.12*s, cy-0.16*s, z0+0.55), v3(cx+0.12*s, by-hy+0.02, z0+0.55), 1, 0.02, 0)
	for i := 0; i < 2+min(c.Age, 2); i++ {
		p := v3(cx+0.38*s, cy-0.08*s+float64(i)*0.13*s, z0)
		m.BevelBox(xsbW().At(p.X, p.Y, p.Z+0.05), 0.07, 0.055, 0.05, 0.01, st.Rib, st.Rib.Scale(1.1))
		m.SetMat(MatLeaf)
		m.BevelBox(xsbW().At(p.X, p.Y, p.Z+0.105), 0.06, 0.045, 0.015, 0.012, ternRGB(i%2 == 0, hexc(0x6a9a3a), hexc(0xc8a040)), ternRGB(i%2 == 0, hexc(0x7aaa4a), hexc(0xd8b050)))
		m.SetMat(MatPaint)
	}
}

func xsbLumber(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	z0 := xsbGround(m, c, st, 0.94)
	W := xsbW()
	carbon := hexc(0x3a3632)
	sx, sy := cx-0.08*s, cy+0.12*s
	xsbShed(m, st, sx, sy, z0, 0.27*s, 0.2*s, 0.46+0.03*age)
	xsbRocks(m, v3(sx-0.05*s, sy, z0), 0.16*s, 7, carbon, 3)
	gp := v3(cx+0.2*s, cy-0.24*s, z0)
	drum := ternRGB(st.F == 1, st.Wall, hexc(0xd88a2a))
	m.SetMat(MatPaint)
	m.BevelBox(W.At(gp.X, gp.Y, z0+0.1), 0.2*s, 0.11*s, 0.1, 0.02, st.Wall2, st.Wall2.Scale(1.05))
	m.LatheAxis(v3(gp.X-0.2*s, gp.Y, z0+0.32), v3(1, 0, 0), 0.4*s, [][2]float64{{0, 0.11 * s}, {0.05, 0.13 * s}, {0.95, 0.13 * s}, {1, 0.11 * s}}, 16, drum, true)
	for _, t := range []float64{-0.12, 0.0, 0.12} {
		m.LatheAxis(v3(gp.X+t*s, gp.Y, z0+0.32), v3(1, 0, 0), 0.02, [][2]float64{{0, 0.135 * s}, {1, 0.135 * s}}, 16, st.Metal.Scale(0.7), false)
	}
	m.LatheAxis(v3(gp.X-0.06*s, gp.Y, z0+0.32+0.1*s), v3(0, 0, 1), 0.2, [][2]float64{{0, 0.05}, {1, 0.14}}, 4, st.Metal, false)
	xsbStack(m, st, v3(cx-0.3*s, cy-0.3*s, z0), 0.06, 0.75+0.08*age)
	xsbRocks(m, v3(cx+0.33*s, cy+0.3*s, z0), 0.12*s, 6, carbon, 9)
	if c.Age >= 1 {
		xsbRocks(m, v3(cx+0.34*s, cy+0.02*s, z0), 0.09*s, 5, carbon.Scale(1.2), 17)
	}
	if c.Age >= 2 {
		m.SetMat(MatMetal)
		a, b := v3(sx+0.27*s, sy-0.1*s, z0+0.08), v3(gp.X-0.1*s, gp.Y+0.06*s, z0+0.42)
		f := FrameAlong(a, b, v3(0, 0, 1))
		L := b.Sub(a).Len()
		m.BevelBox(f.At(L/2, 0, 0), L/2, 0.05, 0.015, 0.006, st.Metal.Scale(0.6), hexc(0x2a2a28))
		m.SetMat(MatPaint)
	}
	if st.F == 2 {
		xsbTree(m, st, cx-0.4*s, cy+0.4*s, z0, 0.6, 4)
	}
}

func xsbMining(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	z0 := xsbGround(m, c, st, 0.94)
	W := xsbW()
	bx, by := cx-0.12*s, cy+0.1*s
	hx, hy, h := 0.24*s, 0.22*s, 0.4+0.03*age
	xsbBerm(m, st, bx, by, z0, hx, hy, h, 31)
	top := xsbBlock(m, st, bx, by, z0, hx, hy, h)
	ff, fy := xsbFaces(bx, by, z0, hx, hy)
	xsbDoor(m, st, ff, 0, 0.12, 0.26)
	xsbEmblem(m, st, fy.At(0, 0.004, h*0.5), 0.085, c.PC)
	np := v3(bx+hx*0.1, by-hy*0.1, top-0.03)
	m.SetMat(MatMetal)
	m.LatheAxis(np, v3(0, 0, 1), 0.05, [][2]float64{{0, 0.13}, {1, 0.12}}, 16, st.Metal, true)
	m.LatheAxis(np.Add(v3(0, 0, 0.32)), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.12}, {0.6, 0.11}, {1, 0.05}}, 16, st.Metal, true)
	nova := ternRGB(st.F == 1, hexc(0x80d0ff), ternRGB(st.F == 0, hexc(0xffd070), hexc(0xffb050)))
	m.SetMat(MatCrystal)
	for i := 0; i < 5; i++ {
		a := float64(i) * 1.26
		q := np.Add(v3(math.Cos(a)*0.045, math.Sin(a)*0.045, 0.05))
		m.LatheAxis(q, v3(math.Cos(a)*0.2, math.Sin(a)*0.2, 1).Norm(), 0.18+0.04*float64(i%2), [][2]float64{{0, 0.025}, {0.75, 0.025}, {1, 0}}, 6, nova, true)
	}
	k0 := len(m.cur.F)
	m.SetMat(MatGlass)
	m.LatheAxis(np.Add(v3(0, 0, 0.05)), v3(0, 0, 1), 0.27, [][2]float64{{0, 0.11}, {1, 0.11}}, 16, nova.Mix(hexc(0xffffff), 0.5), false)
	for i := k0; i < len(m.cur.F); i++ {
		m.cur.F[i].Alpha = 0.35
	}
	m.GlowDot(nova, np.Add(v3(0, 0, 0.2)), 0.07)
	hp := v3(cx+0.26*s, cy-0.24*s, z0)
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Tube(hp.Add(v3(q[0]*0.08, q[1]*0.08, 0)), hp.Add(v3(q[0]*0.08, q[1]*0.08, 0.4)), 0.012, 4, st.Rib)
	}
	m.SetMat(MatPaint)
	m.LatheAxis(hp.Add(v3(0, 0, 0.3)), v3(0, 0, 1), 0.28, [][2]float64{{0, 0.05}, {0.6, 0.17}, {1, 0.18}}, 4, ternRGB(st.F == 1, st.Wall, hexc(0xc89a40)), true)
	ore := hexc(0x7a7670)
	xsbRocks(m, v3(cx+0.32*s, cy+0.28*s, z0), 0.14*s, 8, ore, 5)
	m.SetMat(MatMetal)
	a, b := v3(cx+0.3*s, cy+0.16*s, z0+0.06), v3(hp.X, hp.Y+0.12, z0+0.6)
	f := FrameAlong(a, b, v3(0, 0, 1))
	L := b.Sub(a).Len()
	m.BevelBox(f.At(L/2, 0, 0), L/2, 0.045, 0.014, 0.006, st.Metal.Scale(0.6), hexc(0x2a2a28))
	m.Tube(f.P(L*0.5, 0, -0.01), v3(f.P(L*0.5, 0, 0).X, f.P(L*0.5, 0, 0).Y, z0), 0.012, 4, st.Rib)
	m.SetMat(MatPaint)
	if c.Age >= 1 {
		xsbRocks(m, v3(hp.X, hp.Y, z0), 0.1, 5, ore.Scale(0.9), 13)
	}
	if c.Age >= 2 {
		xsbCrane(m, st, v3(bx-hx*0.6, by+hy*0.5, top-0.04), 0.3, 0.45, -0.6)
	}
	_ = W
}

func xsbFarm(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	W := xsbW()
	soil := ternRGB(st.F == 0, hexc(0x8a6a44), hexc(0x6a5038))
	m.SetMat(MatGround)
	m.ExtrudeZ(W.At(s/2, s/2, 0), secOctC(s*0.96, s*0.96, 0.12), 0, 0.03, 0.01, soil.Scale(0.85), soil)
	edge := ternRGB(st.F == 1, st.Wall, ternRGB(st.F == 0, st.Base, hexc(0x5a4a34)))
	m.SetMat(ternMat(st.F == 0, MatCut, MatPaint))
	for _, q := range [][4]float64{{0.04, 0.04, s - 0.04, 0.1}, {0.04, s - 0.1, s - 0.04, s - 0.04}, {0.04, 0.1, 0.1, s - 0.1}, {s - 0.1, 0.1, s - 0.04, s - 0.1}} {
		m.BevelBox(W.At((q[0]+q[2])/2, (q[1]+q[3])/2, 0.05), (q[2]-q[0])/2, (q[3]-q[1])/2, 0.04, 0.012, edge, edge.Scale(1.05))
	}
	if st.F == 1 {
		m.SetMat(MatFlat)
		m.Groove(v3(0.06, 0.04, 0.091), v3(s-0.06, 0.04, 0.091), v3(0, 0, 1), 0.02, st.Band)
	}
	rows := 6
	crop := []RGB{hexc(0x5a8a32), hexc(0x7a9a3a), hexc(0x9aa040)}
	for i := 0; i < rows; i++ {
		y := 0.32 + (s-0.64)*float64(i)/float64(rows-1)
		m.SetMat(MatGround)
		m.BevelBox(W.At(s*0.47, y, 0.05), s*0.33, 0.07, 0.025, 0.02, soil.Scale(0.8), soil.Scale(0.95))
		m.SetMat(MatLeaf)
		n := 7
		for j := 0; j < n; j++ {
			x := s*0.18 + s*0.58*float64(j)/float64(n-1)
			hh := 0.12 + 0.025*float64(c.Age) + 0.03*math.Sin(float64(i*5+j*3))
			col := crop[(i+j)%3]
			m.LatheAxis(v3(x, y, 0.07), v3(0, 0, 1), hh, [][2]float64{{0, 0.05}, {0.45, 0.1}, {1, 0.03}}, 7, col, true)
		}
	}
	m.SetMat(MatPaint)
	vp := v3(s-0.28, s-0.28, 0.03)
	vc := ternRGB(st.F == 1, st.Wall, hexc(0xb8b0a0))
	m.SetMat(MatMetal)
	m.LatheAxis(vp, v3(0, 0, 1), 0.85, [][2]float64{{0, 0.07}, {0.1, 0.05}, {0.85, 0.045}, {0.9, 0.06}, {1, 0.03}}, 12, vc, true)
	for _, z := range []float64{0.3, 0.45, 0.6} {
		m.LatheAxis(vp.Add(v3(0, 0, z)), v3(0, 0, 1), 0.02, [][2]float64{{0, 0.11}, {1, 0.11}}, 12, vc.Scale(0.9), true)
	}
	for i := 0; i < 3; i++ {
		a := float64(i) * 2 * math.Pi / 3
		m.Tube(vp.Add(v3(math.Cos(a)*0.05, math.Sin(a)*0.05, 0.12)), vp.Add(v3(math.Cos(a)*0.16, math.Sin(a)*0.16, 0)), 0.01, 4, st.Metal)
	}
	m.LatheAxis(vp.Add(v3(0, 0, 0.12)), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.052}, {1, 0.052}}, 12, st.Band, false)
	m.Tube(v3(0.2, s-0.18, 0.06), v3(s-0.35, s-0.18, 0.06), 0.018, 8, st.Metal.Scale(0.9))
	m.SetMat(MatPaint)
	if c.Age >= 2 {
		xsbBlock(m, st, 0.32, s-0.32, 0.03, 0.16, 0.13, 0.26)
	}
}

func xsbNursery(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	z0 := xsbGround(m, c, st, 0.95)
	W := xsbW()
	m.SetMat(MatGround)
	m.ExtrudeZ(W.At(cx+0.08*s, cy+0.08*s, 0), secOctC(s*0.62, s*0.62, 0.1), z0, z0+0.01, 0.004, hexc(0x7a6040), hexc(0x8a7048))
	m.SetMat(MatPaint)
	px, py := cx-0.28*s, cy-0.25*s
	xsbBlock(m, st, px, py, z0, 0.17*s, 0.2*s, 0.36)
	xsbShed(m, st, px+0.27*s, py, z0, 0.1*s, 0.18*s, 0.34)
	ff := xsbWallF(v3(px+0.17*s, py, z0), v3(1, 0, 0))
	xsbDoor(m, st, ff, 0, 0.12, 0.26)
	x0, y0, x1, y1 := cx-0.22*s, cy-0.22*s, cx+0.42*s, cy+0.42*s
	xsbFence(m, st, v3(x0, y1, z0), v3(x1, y1, z0), 0.2)
	xsbFence(m, st, v3(x1, y0, z0), v3(x1, y1, z0), 0.2)
	xsbFence(m, st, v3(x0+0.12*s, y0+0.1*s, z0), v3(x1, y0+0.1*s, z0), 0.2)
	m.SetMat(MatPaint)
	tp := v3(cx+0.12*s, cy+0.3*s, z0)
	m.BevelBox(W.At(tp.X, tp.Y, tp.Z+0.06), 0.24, 0.06, 0.05, 0.012, st.Rib, st.Rib.Scale(1.1))
	m.SetMat(MatLeaf)
	m.BevelBox(W.At(tp.X, tp.Y, tp.Z+0.1), 0.22, 0.045, 0.02, 0.015, hexc(0xb8a050), hexc(0xc8b060))
	m.SetMat(MatThatch)
	for i := 0; i < 2+min(c.Age, 2); i++ {
		m.BevelBox(W.At(cx-0.05*s+float64(i)*0.13, cy+0.05*s, z0+0.06).Yaw(0.3*float64(i)), 0.06, 0.05, 0.06, 0.02, hexc(0xc8a858), hexc(0xd8b868))
	}
	m.SetMat(MatPaint)
	xsbTankV(m, st, v3(cx-0.4*s, cy+0.3*s, z0), 0.1, 0.4+0.05*float64(c.Age))
	hs1Flag(m, v3(x1, y1, z0), 0.5+0.06*float64(c.Age), c.PC)
	if st.F == 2 {
		xsbTree(m, st, cx-0.42*s, cy+0.05*s, z0, 0.55, 2)
	}
}

func xsbMechFactory(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	z0 := xsbGround(m, c, st, 0.95)
	W := xsbW()
	R := 0.3*s + 0.02*age
	x0, x1 := cx-0.4*s, cx+0.3*s
	hy := cy - 0.06*s
	xsbQuonset(m, st, x0, x1, hy, z0, R)
	ff := xsbWallF(v3(x1, hy, z0), v3(1, 0, 0))
	xsbDoor(m, st, ff, 0, R*0.62, R*0.95)
	xsbEmblem(m, st, ff.At(0, 0.01, R*1.15+0.08), 0.1, c.PC)
	topZ := z0 + 0.08 + R
	xsbFan(m, st, v3(cx-0.22*s, hy, topZ-0.03), 0.1)
	xsbFan(m, st, v3(cx+0.04*s, hy, topZ-0.03), 0.1)
	gy := hy + R + 0.2*s
	col := ternRGB(st.F == 1, st.Band, hexc(0xc89a40))
	m.SetMat(MatMetal)
	for _, x := range []float64{x0 + 0.15, x1 - 0.1} {
		for _, d := range []float64{-1, 1} {
			m.Tube(v3(x+d*0.08, gy-0.1, z0), v3(x, gy-0.1, z0+0.85+0.05*age), 0.016, 5, col)
			m.Tube(v3(x+d*0.08, gy+0.1, z0), v3(x, gy+0.1, z0+0.85+0.05*age), 0.016, 5, col)
		}
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At((x0+x1)/2+0.02, gy, z0+0.87+0.05*age), (x1-x0)/2-0.05, 0.12, 0.03, 0.01, col, col)
	hk := v3(cx-0.02*s, gy, z0+0.84+0.05*age)
	m.SetMat(MatMetal)
	m.Tube(hk, hk.Add(v3(0, 0, -0.35)), 0.005, 4, hexc(0x333333))
	m.SetMat(MatPaint)
	m.BevelBox(W.At(hk.X, hk.Y, hk.Z-0.45), 0.16, 0.05, 0.1, 0.02, st.Wall2, st.Wall2)
	m.BevelBox(W.At(cx+0.38*s, cy+0.3*s, z0+0.08), 0.12, 0.08, 0.08, 0.015, st.Metal.Scale(0.7), st.Metal.Scale(0.8))
	hs1Crates(m, v3(cx+0.38*s, cy-0.36*s, z0), ternRGB(st.F == 2, hexc(0x5a5a3a), hexc(0x8a7458)))
	if c.Age >= 2 {
		xsbTankH(m, st, v3(x0+0.3, hy-R-0.14, z0+0.14), 0.6, 0.12, v3(1, 0, 0))
	}
	if c.Age >= 1 {
		hs1Mast(m, v3(x0+0.2, hy, topZ-0.1), 0.45+0.1*age, st.Metal)
	}
}

func xsbWarCenter(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	z0 := xsbGround(m, c, st, 0.95)
	W := xsbW()
	bx, by := cx-0.14*s, cy+0.02*s
	hx, hy, h := 0.24*s, 0.3*s, 0.55+0.05*age
	for i, x := range []float64{-0.2, -0.05} {
		xsbStack(m, st, v3(bx+hx*x*3, by-hy*0.6, z0), 0.07, h+0.45+0.1*float64(i)+0.06*age)
	}
	xsbBerm(m, st, bx, by, z0, hx, hy, h, 41)
	top := xsbBlock(m, st, bx, by, z0, hx, hy, h)
	ff, fy := xsbFaces(bx, by, z0, hx, hy)
	xsbDoor(m, st, ff, -hy*0.2, 0.2, 0.36)
	xsbWin(m, st, ff, hy*0.55, 0.32, 0.07, 0.06)
	xsbEmblem(m, st, fy.At(0, 0.004, h*0.55), 0.11, c.PC)
	xsbWin(m, st, fy, -hx*0.55, 0.3, 0.08, 0.05)
	xsbWin(m, st, fy, hx*0.55, 0.3, 0.08, 0.05)
	xsbFan(m, st, v3(bx, by+hy*0.3, top-0.03), 0.08)
	tp := v3(cx+0.3*s, cy-0.18*s, z0)
	m.SetMat(MatMetal)
	m.BevelBox(W.At(tp.X, tp.Y, tp.Z+0.08), 0.12, 0.1, 0.08, 0.02, st.Metal.Scale(0.7), st.Metal.Scale(0.8))
	m.LatheAxis(tp.Add(v3(-0.12, 0, 0.2)), v3(1, 0, 0.25).Norm(), 0.55, [][2]float64{{0, 0.06}, {0.2, 0.05}, {0.85, 0.035}, {0.9, 0.05}, {1, 0.045}}, 10, hexc(0x3a3c40), true)
	m.SetMat(MatPaint)
	tg := v3(cx+0.4*s, cy+0.36*s, z0)
	m.LatheAxis(tg.Add(v3(0, 0, 0.3)), v3(-1, -0.2, 0).Norm(), 0.03, [][2]float64{{0, 0.15}, {1, 0.15}}, 16, hexc(0xe0d8c8), true)
	m.LatheAxis(tg.Add(v3(-0.032, -0.006, 0.3)), v3(-1, -0.2, 0).Norm(), 0.004, [][2]float64{{0, 0.1}, {1, 0.1}}, 16, st.Band, true)
	m.LatheAxis(tg.Add(v3(-0.037, -0.007, 0.3)), v3(-1, -0.2, 0).Norm(), 0.004, [][2]float64{{0, 0.04}, {1, 0.04}}, 12, hexc(0x2a2620), true)
	m.SetMat(MatMetal)
	m.Tube(tg, tg.Add(v3(0, 0, 0.16)), 0.015, 5, st.Rib)
	m.SetMat(MatPaint)
	for i := 0; i < 1+min(c.Age, 2); i++ {
		m.BevelBox(W.At(cx+0.1*s+float64(i)*0.12, cy+0.4*s, z0+0.14).Pitch(-0.25), 0.04, 0.012, 0.14, 0.006, st.Wall2, st.Wall2)
	}
}

func xsbHeavyFactory(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	z0 := xsbGround(m, c, st, 0.95)
	bx, by := cx-0.08*s, cy+0.02*s
	hx, hy, h := 0.3*s, 0.3*s, 0.75+0.06*age
	xsbBerm(m, st, bx, by, z0, hx, hy, h, 51)
	top := xsbBlock(m, st, bx, by, z0, hx, hy, h)
	ff, fy := xsbFaces(bx, by, z0, hx, hy)
	xsbDoor(m, st, ff, 0, hy*0.5, h*0.62)
	xsbEmblem(m, st, fy.At(-hx*0.1, 0.004, h*0.6), 0.14, c.PC)
	for _, a := range []float64{-0.55, 0.45} {
		xsbWin(m, st, fy, hx*a, h*0.3, 0.1, 0.06)
	}
	xsbStack(m, st, v3(bx-hx*0.45, by-hy*0.4, top-0.05), 0.09, 0.7+0.1*age)
	xsbStack(m, st, v3(bx-hx*0.45, by+hy*0.1, top-0.05), 0.09, 0.6+0.1*age)
	xsbCrane(m, st, v3(bx+hx*0.4, by-hy*0.55, top-0.05), 0.55+0.05*age, 0.9, 0.5)
	for i := 0; i < 1+min(c.Age, 1); i++ {
		xsbTankH(m, st, v3(cx+0.38*s, cy-0.32*s+float64(i)*0.3, z0+0.16), 0.55, 0.13, v3(1, 0, 0))
	}
	xsbPipes(m, st, fy.P(hx*0.85, 0.035, 0.12), fy.P(-hx*0.85, 0.035, 0.12), 2, 0.022, 0.05)
	if c.Age >= 2 {
		xsbFan(m, st, v3(bx+hx*0.2, by+hy*0.4, top-0.03), 0.12)
	}
}

func xsbResearch(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	z0 := xsbGround(m, c, st, 0.95)
	bx, by := cx+0.02*s, cy+0.08*s
	hx, hy, h := 0.26*s, 0.24*s, 0.5+0.05*age
	xsbBerm(m, st, bx, by, z0, hx, hy, h, 61)
	top := xsbBlock(m, st, bx, by, z0, hx, hy, h)
	ff, fy := xsbFaces(bx, by, z0, hx, hy)
	xsbDoor(m, st, ff, 0, 0.13, 0.3)
	for _, a := range []float64{-0.6, 0.6} {
		xsbWin(m, st, ff, hy*a, 0.25, 0.06, 0.05)
	}
	for _, a := range []float64{-0.65, -0.22, 0.22, 0.65} {
		xsbWin(m, st, fy, hx*a, h*0.45, 0.06, 0.05)
	}
	xsbEmblem(m, st, fy.At(0, 0.004, h*0.8), 0.08, c.PC)
	dp := v3(bx-hx*0.2, by, top-0.02)
	m.SetMat(ternMat(st.F == 1, MatPaint, MatMetal))
	m.Dome(dp.X, dp.Y, dp.Z, 0.24+0.02*age, 0.22+0.02*age, 16, ternRGB(st.F == 1, st.Wall, st.Roof.Scale(1.05)))
	m.SetMat(MatGlass)
	m.BevelBox(xsbW().At(dp.X+0.12, dp.Y, dp.Z+0.17).Yaw(0.0).Pitch(-0.5), 0.02, 0.05, 0.08, 0.01, st.Glas, st.Glas)
	m.SetMat(MatPaint)
	xsbDish(m, st, v3(cx-0.3*s, cy-0.3*s, z0), 0.45+0.05*age, 0.32+0.04*age, v3(0.4, 0.5, 0.8))
	m.BevelBox(xsbW().At(cx-0.3*s, cy-0.3*s, z0+0.06), 0.14, 0.14, 0.06, 0.02, st.Wall2, st.Wall2)
	if c.Age >= 2 {
		hs1Mast(m, v3(bx+hx*0.5, by-hy*0.5, top-0.04), 0.6, st.Metal)
	}
	if st.F == 2 {
		xsbTree(m, st, cx+0.4*s, cy-0.4*s, z0, 0.6, 6)
	}
}

func xsbSentry(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	W := xsbW()
	H := 1.6 + 0.12*age
	switch st.F {
	case 0:
		m.SetMat(MatCut)
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.9, s*0.9, s*0.25), 0, 0.12, 0.02, st.Base, st.Base.Scale(1.05))
		xsbLattice(m, st, v3(cx, cy, 0.12), s*0.3, 0.07, H-0.12, st.Rib)
	case 1:
		m.SetMat(MatCut)
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.9, s*0.9, s*0.3), 0, 0.06, 0.02, st.Base2, st.Base)
		m.SetMat(MatPaint)
		m.LatheAxis(v3(cx, cy, 0.06), v3(0, 0, 1), H-0.06, [][2]float64{{0, 0.2}, {0.08, 0.13}, {0.9, 0.08}, {1, 0.11}}, 14, st.Wall, true)
		for _, t := range []float64{0.25, 0.5, 0.75} {
			m.LatheAxis(v3(cx, cy, 0.06+(H-0.06)*t), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.13 - 0.05*t + 0.005}, {1, 0.13 - 0.05*t + 0.005}}, 14, st.Band, false)
		}
	default:
		m.SetMat(MatGround)
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.9, s*0.9, s*0.3), 0, 0.04, 0.02, st.Base.Scale(0.9), st.Base)
		xsbLattice(m, st, v3(cx, cy, 0.04), s*0.34, 0.12, H-0.04, hexc(0x4a4a40))
		m.SetMat(MatMetal)
		m.Tube(v3(cx+s*0.36, cy-0.05, 0.04), v3(cx+0.14, cy-0.05, H), 0.008, 4, hexc(0x6a5a40))
		m.Tube(v3(cx+s*0.36, cy+0.05, 0.04), v3(cx+0.14, cy+0.05, H), 0.008, 4, hexc(0x6a5a40))
	}
	m.SetMat(MatPaint)
	cp := v3(cx, cy, H)
	if st.F == 2 {
		m.BevelBox(W.At(cx, cy, H), 0.24, 0.24, 0.02, 0.006, hexc(0x6a5a40), hexc(0x7a6a48))
		m.BevelBox(W.At(cx, cy, H+0.14), 0.17, 0.17, 0.12, 0.02, st.Wall2, st.Wall2)
		m.Glow(st.Win, v3(cx+0.172, cy-0.12, H+0.15), v3(cx+0.172, cy+0.12, H+0.15), v3(cx+0.172, cy+0.12, H+0.21), v3(cx+0.172, cy-0.12, H+0.21))
		m.Glow(st.Win, v3(cx+0.12, cy+0.172, H+0.15), v3(cx-0.12, cy+0.172, H+0.15), v3(cx-0.12, cy+0.172, H+0.21), v3(cx+0.12, cy+0.172, H+0.21))
		m.SetMat(MatMetal)
		m.BevelBox(W.At(cx, cy, H+0.28).Roll(0.1), 0.22, 0.22, 0.015, 0.006, st.Roof, st.Roof)
		m.BevelBox(W.At(cx+0.12, cy+0.172, H+0.08), 0.06, 0.004, 0.025, 0.002, st.Band, st.Band)
	} else {
		col := st.Wall
		m.LatheAxis(cp, v3(0, 0, 1), 0.32, [][2]float64{{0, 0.08}, {0.2, 0.19}, {0.75, 0.19}, {1, 0.12}}, 16, col, true)
		m.SetMat(ternMat(st.F == 1, MatGlass, MatFlat))
		m.LatheAxis(cp.Add(v3(0, 0, 0.13)), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.192}, {1, 0.192}}, 16, ternRGB(st.F == 1, st.Glas, st.Win.Scale(0.7)), false)
		m.SetMat(MatPaint)
		m.LatheAxis(cp.Add(v3(0, 0, 0.07)), v3(0, 0, 1), 0.03, [][2]float64{{0, 0.193}, {1, 0.193}}, 16, ternRGB(st.F == 1, st.Band, c.PC), false)
	}
	rp := cp.Add(v3(0, 0, 0.32))
	m.SetMat(MatMetal)
	m.Tube(rp, rp.Add(v3(0, 0, 0.14)), 0.015, 6, st.Metal)
	m.BevelBox(W.At(rp.X, rp.Y, rp.Z+0.15).Yaw(0.6), 0.03, 0.2, 0.025, 0.008, st.Metal.Scale(1.1), st.Metal.Scale(1.2))
	m.SetMat(MatPaint)
	m.GlowDot(hs1Warn, rp.Add(v3(0, 0, 0.19)), 0.025)
	hs1Flag(m, cp.Add(v3(-0.12, -0.12, 0.25)), 0.3, c.PC)
}

func xsbPowerCore(m *Mesh, c *SFBCtx, st *xsbSt) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	z0 := xsbGround(m, c, st, 0.92)
	W := xsbW()
	glow := ternRGB(st.F == 1, hexc(0x80d0ff), ternRGB(st.F == 0, hexc(0xffb050), hexc(0xffa040)))
	bx, by := cx-0.22*s, cy-0.2*s
	xsbBerm(m, st, bx, by, z0, 0.2*s, 0.16*s, 0.4, 71)
	xsbBlock(m, st, bx, by, z0, 0.2*s, 0.16*s, 0.4)
	_, fy := xsbFaces(bx, by, z0, 0.2*s, 0.16*s)
	xsbEmblem(m, st, fy.At(0, 0.004, 0.22), 0.09, c.PC)
	rp := v3(cx+0.12*s, cy+0.1*s, z0)
	H := 1.75 + 0.15*age
	col := ternRGB(st.F == 2, st.Wall2, st.Wall)
	m.SetMat(MatPaint)
	m.LatheAxis(rp, v3(0, 0, 1), 0.2, [][2]float64{{0, 0.42}, {0.6, 0.4}, {1, 0.3}}, 16, ternRGB(st.F == 0, st.Base, st.Wall2), true)
	m.LatheAxis(rp.Add(v3(0, 0, 0.2)), v3(0, 0, 1), H-0.2, [][2]float64{{0, 0.26}, {0.1, 0.22}, {0.85, 0.2}, {0.92, 0.25}, {1, 0.18}}, 16, col, true)
	for i := 0; i < 3; i++ {
		z := 0.2 + (H-0.4)*(0.25+0.25*float64(i))
		m.SetMat(MatFlat)
		k0 := len(m.cur.F)
		m.LatheAxis(rp.Add(v3(0, 0, z)), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.232}, {1, 0.232}}, 16, glow, false)
		for j := k0; j < len(m.cur.F); j++ {
			m.cur.F[j].Glow = true
		}
	}
	m.SetMat(MatPaint)
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		f := W.At(rp.X+math.Cos(a)*0.34, rp.Y+math.Sin(a)*0.34, z0+0.32).Yaw(a)
		m.Extrude(Frame{f.O, f.X, f.Y, f.Z}, [][2]float64{{-0.14, -0.3}, {0.12, -0.3}, {0.12, -0.2}, {-0.05, 0.35}, {-0.14, 0.35}}, -0.02, 0.02, 0.006, ternRGB(st.F == 1, st.Band, st.Rib), ternRGB(st.F == 1, st.Band, st.Rib))
	}
	m.GlowDot(glow, rp.Add(v3(0, 0, H+0.12)), 0.16)
	m.SetMat(MatMetal)
	for i := 0; i < 3; i++ {
		a := float64(i) * 2 * math.Pi / 3
		m.Tube(rp.Add(v3(math.Cos(a)*0.17, math.Sin(a)*0.17, H-0.02)), rp.Add(v3(math.Cos(a)*0.09, math.Sin(a)*0.09, H+0.2)), 0.012, 4, st.Metal)
	}
	m.SetMat(MatPaint)
	xsbPipes(m, st, v3(bx+0.2*s, by+0.05, z0+0.12), rp.Add(v3(-0.28, -0.1, 0.12)), 2, 0.025, 0.07)
	if c.Age >= 2 {
		xsbTankV(m, st, v3(cx+0.38*s, cy-0.3*s, z0), 0.12, 0.55)
	}
}

func xsbTurret(m *Mesh, c *SFBCtx, st *xsbSt, k BKind) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	age := float64(c.Age)
	W := xsbW()
	kind := map[BKind]int{BDefInf: 0, BDefVeh: 1, BDefAir: 2}[k]
	r := s * 0.36
	h := []float64{0.5, 0.42, 0.5}[kind] + 0.04*age
	gk := []float64{0.95, 1.35, 1.25}[kind] * math.Min(1, s/1.0+0.1)
	if kind > 0 {
		gk = []float64{0.95, 1.35, 1.25}[kind] * s / 1.95
	}
	switch st.F {
	case 0:
		m.SetMat(MatCut)
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.92, s*0.92, s*0.25), 0, 0.05, 0.02, st.Base.Scale(0.95), st.Base)
		m.LatheAxis(v3(cx, cy, 0.05), v3(0, 0, 1), h, [][2]float64{{0, r * 1.05}, {0.15, r}, {0.85, r * 0.92}, {1, r * 0.95}}, 18, st.Base, true)
		m.SetMat(MatPaint)
		m.LatheAxis(v3(cx, cy, 0.05+h*0.55), v3(0, 0, 1), 0.06, [][2]float64{{0, r*0.95 + 0.006}, {1, r*0.95 + 0.006}}, 18, st.Band, false)
		m.SetMat(MatFlat)
		for _, a := range []float64{0.2, 1.2} {
			p := v3(cx+math.Cos(a)*(r*0.95), cy+math.Sin(a)*(r*0.95), 0.05+h*0.3)
			m.BevelBox(W.At(p.X, p.Y, p.Z).Yaw(a), 0.01, 0.05, 0.03, 0.005, hexc(0x1a1814), hexc(0x1a1814))
		}
	case 1:
		m.SetMat(MatCut)
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.92, s*0.92, s*0.3), 0, 0.05, 0.02, st.Base2, st.Base)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(2*r, 2*r, r*0.6), 0.05, 0.05+h, 0.03, st.Wall, st.Wall)
		m.ExtrudeZ(W.At(cx, cy, 0), polyInset(secOctC(2*r, 2*r, r*0.6), -0.008), 0.05+h*0.6, 0.05+h*0.6+0.05, 0.005, st.Band, st.Band)
		m.SetMat(MatGlass)
		m.ExtrudeZ(W.At(cx, cy, 0), polyInset(secOctC(2*r, 2*r, r*0.6), -0.004), 0.05+h*0.25, 0.05+h*0.25+0.04, 0.003, st.Glas, st.Glas)
	default:
		m.SetMat(MatGround)
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.92, s*0.92, s*0.3), 0, 0.04, 0.02, st.Base.Scale(0.9), st.Base)
		m.SetMat(MatFerro)
		m.LatheAxis(v3(cx, cy, 0.04), v3(0, 0, 1), h, [][2]float64{{0, r * 1.08}, {0.2, r}, {1, r * 0.9}}, 16, st.Wall, true)
		m.SetMat(MatPaint)
		m.LatheAxis(v3(cx, cy, 0.04+h*0.7), v3(0, 0, 1), 0.05, [][2]float64{{0, r*0.92 + 0.005}, {1, r*0.92 + 0.005}}, 16, st.Band, false)
		m.SetMat(MatCloth)
		n := 10
		for i := 0; i < n; i++ {
			a := float64(i) / float64(n) * 2 * math.Pi
			p := v3(cx+math.Cos(a)*(r*1.25), cy+math.Sin(a)*(r*1.25), 0.08)
			m.Ellipsoid(p.Add(v3(-math.Sin(a)*0.07, math.Cos(a)*0.07, 0)), p.Add(v3(math.Sin(a)*0.07, -math.Cos(a)*0.07, 0)), 0.05, 6, hexc(0xa89870))
		}
	}
	m.SetMat(MatPaint)
	hp := v3(cx, cy, 0.05+h)
	xsbGunHead(m, st, hp, gk, kind, c.PC)
	if kind == 2 {
		xsbDish(m, st, v3(cx-r*0.6, cy-r*0.6, 0.05+h), 0.15, 0.1, v3(0.5, 0.5, 0.7))
	}
	if c.Age >= 2 && kind != 0 {
		hs1Mast(m, v3(cx-r*0.5, cy+r*0.5, 0.05+h), 0.35, st.Metal)
	}
}
