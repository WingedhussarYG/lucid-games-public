package main

import (
	"math"
)

func hwnGlowTube(m *Mesh, pts []V3, r float64, col RGB, alpha float64) {
	k := exuXMark(m)
	m.TubePath(pts, r, r, 6, col)
	exuXGlowS(m, k)
	if alpha < 0.99 {
		exuXAlpha(m, k, alpha)
	}
}

func hwnArc(m *Mesh, a, b V3, w float64, seed int, col RGB) {
	d := b.Sub(a)
	side := d.Cross(v3(0, 0, 1))
	if side.Len() < 1e-6 {
		side = v3(0, 1, 0)
	}
	side = side.Norm()
	up := side.Cross(d).Norm()
	n := 6
	prev := a
	for i := 1; i <= n; i++ {
		t := float64(i) / float64(n)
		q := a.Add(d.Mul(t))
		if i < n {
			s := math.Sin(float64(seed*13+i*7)) * d.Len() * 0.08
			q = q.Add(up.Mul(s)).Add(side.Mul(math.Cos(float64(seed*5+i*11)) * d.Len() * 0.05))
		}
		m.Glow(col, prev.Add(up.Mul(w)), q.Add(up.Mul(w)), q.Sub(up.Mul(w)), prev.Sub(up.Mul(w)))
		prev = q
	}
}

var xduBlds = map[BKind]func(m *Mesh, c *SFBCtx){}

func xduWindTrap(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	z := b.Pad(0.08, 0.08, 1.92, 1.92)
	r := b.Block(0.25, 0.3, 1.65, 1.75, z, z+0.42*b.G)
	cx, cy := 0.9, 1.0
	H := 1.65 * b.G
	z1 := r.Z
	switch st.K {
	case xduHk:
		hdnTaper(m, cx, cy, z1, z1+H, 0.5, 0.5, 0.32, 0.32, 0.08, 0.05, st.Wall, st.Wall2)
		for i := 0; i < 9; i++ {
			u := 0.12 + float64(i)*0.095
			w := 0.5 - 0.18*u + 0.22
			m.SetMat(MatMetal)
			m.ExtrudeZ(b.W.At(cx, cy, 0), secOctC(w, w, 0.06), z1+H*u, z1+H*u+0.035, 0.008, st.Trim, st.Trim.Scale(1.1))
		}
		m.SetMat(MatPaint)
		m.ExtrudeZ(b.W.At(cx, cy, 0), secOctC(0.62, 0.62, 0.12), z1+H, z1+H+0.12, 0.02, st.Pan, st.Pan)
		m.SetMat(MatGrate)
		m.ExtrudeZ(b.W.At(cx, cy, 0), secOctC(0.48, 0.48, 0.1), z1+H+0.12, z1+H+0.3, 0.01, hexc(0x2a2a2e), st.Wall)
		m.SetMat(MatPaint)
		for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			b.Spike(v3(cx+q[0]*0.28, cy+q[1]*0.28, z1+H+0.1), v3(q[0], q[1], 0.6), 0.35)
		}
		m.GlowDot(st.Glow, v3(cx, cy, z1+H+0.34), 0.05)
	default:
		col, fin := st.Wall, st.Pan
		if st.K == xduCor {
			fin = st.Trim
			m.SetMat(MatMarble)
		}
		m.LatheAxis(v3(cx, cy, z1), v3(0, 0, 1), H, [][2]float64{{0, 0.32}, {0.1, 0.27}, {0.85, 0.2}, {1, 0.22}}, 16, col, true)
		m.SetMat(MatPaint)
		for i := 0; i < 4; i++ {
			an := float64(i)*math.Pi/2 + math.Pi/4
			f := Frame{v3(cx, cy, z1), v3(math.Cos(an), math.Sin(an), 0), v3(-math.Sin(an), math.Cos(an), 0), v3(0, 0, 1)}
			m.Extrude(f, [][2]float64{{0.2, 0.0}, {0.58, 0.15}, {0.52, H * 0.75}, {0.34, H * 0.98}, {0.18, H * 0.98}}, -0.03, 0.03, 0.01, fin, fin.Scale(1.1))
			m.Groove(f.P(0.3, 0.031, 0.25), f.P(0.3, 0.031, H*0.85), f.Y, 0.02, fin.Scale(0.6))
		}
		t := v3(cx, cy, z1+H)
		m.LatheAxis(t.Add(v3(0, 0, -0.05)), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.3}, {1, 0.52}}, 18, st.Trim, true)
		m.SetMat(MatGrate)
		m.LatheAxis(t.Add(v3(0, 0, 0.03)), v3(0, 0, 1), 0.16, [][2]float64{{0, 0.5}, {1, 0.46}}, 18, hexc(0x3a4246), false)
		m.SetMat(MatPaint)
		hdnArcBand(m, t, 0.505, 0.5, 0.05, 0.12, 0, 2*math.Pi, 18, ternRGB(st.K == xduCor, st.Win, st.Glow), true)
		if st.K == xduCor {
			m.LatheAxis(t.Add(v3(0, 0, 0.19)), v3(0, 0, 1), 0.45, [][2]float64{{0, 0.48}, {0.3, 0.4}, {1, 0}}, 18, st.Trim, true)
		} else {
			m.LatheAxis(t.Add(v3(0, 0, 0.19)), v3(0, 0, 1), 0.22, [][2]float64{{0, 0.5}, {0.5, 0.38}, {1, 0.08}}, 18, st.Roof, true)
		}
	}
	b.Tank(1.55, 0.55, z, 0.2, 0.45*b.G, hexc(0x4aa8e0))
	b.Pipe(v3(cx+0.2, cy-0.2, z+0.25), v3(1.45, 0.62, z+0.25), 0.035)
	f, L := b.Face(0.25, 0.3, 1.65, 1.75, z, z+0.42*b.G, 1)
	b.Door(f, -L*0.2, 0.3, 0.22)
	b.Vent(f, L*0.22, 0.24*b.G, 0.3, 0.14)
	if c.Age >= 2 {
		f0, _ := b.Face(0.25, 0.3, 1.65, 1.75, z, z+0.42*b.G, 0)
		b.Emblem(f0, 0.2, 0.25*b.G, 0.2)
	}
}

func xduSilo(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	z := b.Pad(0.06, 0.06, 1.94, 1.94)
	h := 0.85 * b.G
	pos := [][2]float64{{0.55, 0.55}, {0.55, 1.42}, {1.42, 0.98}}
	for i, q := range pos {
		hh := h * (1 - 0.08*float64(i%2))
		b.Tank(q[0], q[1], z, 0.38, hh, hdnSpice)
	}
	b.Pipe(v3(0.55, 0.55, z+h*0.85), v3(0.55, 1.42, z+h*0.78), 0.04)
	b.Pipe(v3(0.55, 1.0, z+h*0.82), v3(1.42, 0.98, z+h*0.85), 0.04)
	r := b.Block(1.15, 1.45, 1.75, 1.85, z, z+0.35)
	f, L := b.Face(1.15, 1.45, 1.75, 1.85, z, z+0.35, 0)
	b.Door(f, 0, L*0.45, 0.2)
	b.Pipe(v3(1.3, 1.45, z+0.25), v3(1.4, 1.3, z+0.25), 0.03)
	if c.Age >= 1 {
		b.Lamp(1.85, 0.2, z, 0.4)
	}
	if c.Age >= 2 {
		b.Antenna(v3(r.CX(), r.CY(), r.Z), 0.4)
	}
}

func xduRefinery(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	z := b.Pad(0.05, 0.05, 1.95, 1.95)
	H := 0.62 * b.G
	r := b.Block(0.12, 0.12, 1.05, 1.88, z, z+H)
	b.PadCircle(1.47, 0.98, z, 0.44, hdnSpice)
	m.SetMat(MatMetal)
	m.BevelBox(b.W.At(1.1, 0.98, z+0.12), 0.08, 0.16, 0.1, 0.02, st.Metal, st.Metal)
	b.paint()
	b.Pipe(v3(1.15, 0.86, z+0.24), v3(0.95, 0.86, z+0.4), 0.05)
	b.Tank(0.45, 0.45, r.Z, 0.24, 0.42*b.G, hdnSpice)
	switch st.K {
	case xduHk:
		b.Chimney(0.45, 1.35, r.Z, 0.55*b.G, 0.1)
		b.Chimney(0.75, 1.55, r.Z, 0.45*b.G, 0.08)
		b.Spike(v3(1.0, 0.15, z+0.2), v3(1, -1, 0.4), 0.4)
	case xduCor:
		b.Dome(0.6, 1.35, r.Z, 0.28)
	default:
		b.Dome(0.6, 1.35, r.Z, 0.3)
		b.Chimney(0.3, 1.65, r.Z, 0.35*b.G, 0.07)
	}
	f, L := b.Face(0.12, 0.12, 1.05, 1.88, z, z+H, 1)
	b.Windows(f, -L*0.4, L*0.1, H*0.6, 0.11, 3)
	b.Banner(f, L*0.3, H-0.05, 0.16, 0.3)
	f0, L0 := b.Face(0.12, 0.12, 1.05, 1.88, z, z+H, 0)
	b.Vent(f0, -L0*0.3, H*0.55, 0.28, 0.16)
	if c.Age >= 1 {
		b.Crane(v3(0.9, 1.7, r.Z), v3(1.25, 1.75, r.Z+0.7), v3(1.6, 1.35, r.Z+0.55))
	}
	if c.Age >= 3 {
		b.Lamp(1.9, 0.15, z, 0.45)
		b.Lamp(1.9, 1.85, z, 0.45)
	}
}

func xduWater(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	z := b.Pad(0.06, 0.06, 1.94, 1.94)
	if st.K == xduCor {
		r := b.Block(0.15, 0.2, 1.3, 1.8, z, z+0.5*b.G)
		for i, q := range [][2]float64{{0.5, 0.6}, {0.85, 1.35}} {
			top := b.Tank(q[0], q[1], r.Z, 0.2, (0.75+0.15*float64(i))*b.G, RGB{})
			m.SetMat(MatMetal)
			m.Tube(v3(q[0], q[1], top), v3(q[0], q[1], top+0.25), 0.02, 6, st.Trim)
			b.paint()
		}
		b.Pipe(v3(0.5, 0.6, r.Z+0.5), v3(0.85, 1.35, r.Z+0.6), 0.035)
		b.Tank(1.6, 0.5, z, 0.22, 0.5*b.G, hexc(0x4aa8e0))
		b.Pipe(v3(1.3, 0.6, z+0.3), v3(1.45, 0.55, z+0.3), 0.035)
		f, L := b.Face(0.15, 0.2, 1.3, 1.8, z, z+0.5*b.G, 0)
		b.Door(f, L*0.15, 0.3, 0.24)
		f1, L1 := b.Face(0.15, 0.2, 1.3, 1.8, z, z+0.5*b.G, 1)
		b.Windows(f1, -L1*0.4, L1*0.4, 0.3*b.G, 0.12, 3)
		return
	}
	o := v3(0.85, 0.95, z)
	R, H := 0.68, 0.5*b.G
	up := v3(0, 0, 1)
	if st.K == xduHk {
		m.SetMat(MatMetal)
		m.LatheAxis(o, up, H, [][2]float64{{0, R * 1.03}, {0.1, R}, {1, R}}, 8, st.Wall2, false)
		b.paint()
		m.LatheAxis(o.Add(v3(0, 0, H*0.5)), up, 0.08, [][2]float64{{0, R * 1.04}, {1, R * 1.04}}, 8, st.Pan, true)
		m.LatheAxis(o.Add(v3(0, 0, H-0.04)), up, 0.06, [][2]float64{{0, R * 1.05}, {1, R * 1.05}}, 8, st.Trim, false)
	} else {
		m.LatheAxis(o, up, H, [][2]float64{{0, R * 1.03}, {0.08, R}, {1, R}}, 22, st.Wall, false)
		m.LatheAxis(o, up, 0.1, [][2]float64{{0, R * 1.05}, {1, R * 1.04}}, 22, st.Pan, true)
		m.LatheAxis(o.Add(v3(0, 0, H-0.04)), up, 0.06, [][2]float64{{0, R * 1.05}, {1, R * 1.05}}, 22, st.Trim, false)
	}
	m.SetMat(MatFlat)
	m.LatheAxis(o.Add(v3(0, 0, 0.05)), up, H-0.1, [][2]float64{{0, R * 0.96}, {1, R * 0.96}}, 22, hexc(0x5a6a70), false)
	m.Face(hexc(0x2a7aa8), circ3(o.Add(v3(0, 0, H-0.08)), v3(1, 0, 0), v3(0, 1, 0), R*0.96, 22)...)
	m.GlowDot(hexc(0x9ad8ff), o.Add(v3(0.2, -0.15, H-0.075)), 0.03)
	b.paint()
	r := b.Block(1.4, 1.2, 1.85, 1.85, z, z+0.4*b.G)
	b.Pipe(v3(1.4, 1.35, z+0.28), v3(o.X+R*0.7, 1.35, z+0.28), 0.04)
	b.Pipe(v3(o.X, o.Y, z+H+0.05), v3(o.X+0.3, o.Y+0.3, z+H+0.05), 0.03)
	f, L := b.Face(1.4, 1.2, 1.85, 1.85, z, z+0.4*b.G, 0)
	b.Door(f, 0, L*0.5, 0.2)
	if c.Age >= 1 {
		b.Tank(1.6, 0.4, z, 0.18, 0.55*b.G, hexc(0x4aa8e0))
	}
	if c.Age >= 2 {
		b.Antenna(v3(r.CX(), r.CY(), r.Z), 0.35)
	}
}

func xduFarm(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	W := b.W
	s := b.S
	soil := hexc(0x8a6a44)
	crop := hexc(0x5a8a3a)
	if st.K == xduHk {
		soil, crop = hexc(0x3a3028), hexc(0x6a6a30)
	}
	if st.K != xduCor {
		m.SetMat(MatGround)
		m.ExtrudeZ(W, xduRect(0.05, 0.05, s-0.05, s-0.05), 0, 0.05, 0.015, soil.Scale(0.9), soil)
	}
	switch st.K {
	case xduCor:
		m.SetMat(MatMarble)
		m.ExtrudeZ(W, xduRect(0.05, 0.05, s-0.05, s-0.05), 0, 0.06, 0.012, st.Base, st.Wall)
		for i := 0; i < 4; i++ {
			y := 0.35 + float64(i)*0.62
			m.SetMat(MatLeaf)
			m.ExtrudeZ(W, xduRect(0.3, y-0.18, s-0.55, y+0.18), 0.06, 0.12, 0.02, crop, crop.Scale(1.2))
			m.SetMat(MatGlass)
			var prof [][2]float64
			for k := 0; k <= 8; k++ {
				a := float64(k) / 8 * math.Pi
				prof = append(prof, [2]float64{y + math.Cos(a)*0.24, 0.06 + math.Sin(a)*0.3})
			}
			g := Frame{v3(0, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
			s0 := len(m.cur.F)
			m.Extrude(g, prof, 0.25, s-0.5, 0.0, hexc(0xa8d0d8), hexc(0xa8d0d8))
			rypFade(m, s0, 0.45, false)
			m.SetMat(MatMetal)
			for k := 0; k < 5; k++ {
				x := 0.25 + float64(k)*(s-0.75)/4
				var pts []V3
				for j := 0; j <= 8; j++ {
					a := float64(j) / 8 * math.Pi
					pts = append(pts, v3(x, y+math.Cos(a)*0.245, 0.06+math.Sin(a)*0.305))
				}
				m.TubePath(pts, 0.012, 0.012, 4, st.Trim)
			}
			b.paint()
		}
		r := b.Block(s-0.42, 0.3, s-0.1, 1.2, 0.06, 0.4)
		b.Dome(r.CX(), r.CY(), r.Z, 0.12)
		return
	case xduHk:
		for i := 0; i < 6; i++ {
			y := 0.3 + float64(i)*0.36
			m.SetMat(MatGround)
			m.Extrude(Frame{v3(0, y, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{0.25, 0.05}, {s - 0.6, 0.05}, {s - 0.62, 0.12}, {0.27, 0.12}}, -0.08, 0.08, 0.02, soil.Scale(0.8), soil.Scale(1.1))
			m.SetMat(MatLeaf)
			for k := 0; k < 7; k++ {
				x := 0.4 + float64(k)*0.27
				m.LatheAxis(v3(x, y, 0.12), v3(0, 0, 1), 0.12, [][2]float64{{0, 0.05}, {0.5, 0.06}, {1, 0.01}}, 5, crop, true)
			}
		}
		b.paint()
		b.Fence(v3(0.12, 0.12, 0.05), v3(s-0.12, 0.12, 0.05), 0.22)
		b.Fence(v3(0.12, 0.12, 0.05), v3(0.12, s-0.12, 0.05), 0.22)
		b.Fence(v3(s-0.12, 0.12, 0.05), v3(s-0.12, s-0.12, 0.05), 0.22)
		b.Fence(v3(0.12, s-0.12, 0.05), v3(s-0.12, s-0.12, 0.05), 0.22)
		t := b.Tower(s-0.35, s-0.35, 0.05, 0.75, 0.13)
		m.GlowDot(st.Glow, t.Add(v3(0.1, 0, 0.02)), 0.05)
		b.Block(s-0.5, 0.25, s-0.15, 1.1, 0.05, 0.32)
		return
	}
	for i := 0; i < 5; i++ {
		y := 0.35 + float64(i)*0.48
		m.SetMat(MatLeaf)
		m.Extrude(Frame{v3(0, y, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{0.25, 0.05}, {s - 0.6, 0.05}, {s - 0.62, 0.13}, {0.27, 0.13}}, -0.13, 0.13, 0.03, crop, crop.Scale(1.15))
		if i < 4 {
			for k := 0; k < 5; k++ {
				x := 0.4 + float64(k)*0.42
				p := v3(x, y+0.24, 0.05)
				m.SetMat(MatMetal)
				m.Tube(p, p.Add(v3(0, 0, 0.28)), 0.012, 4, st.Metal)
				b.paint()
				m.LatheAxis(p.Add(v3(0, 0, 0.26)), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.02}, {1, 0.09}}, 8, st.Wall, false)
				m.GlowDot(st.Glow, p.Add(v3(0, 0, 0.3)), 0.025)
			}
		}
	}
	b.Pipe(v3(0.2, 0.2, 0.08), v3(0.2, s-0.2, 0.08), 0.025)
	r := b.Block(s-0.5, 0.25, s-0.12, 1.0, 0.05, 0.36)
	b.Dome(r.CX(), r.CY(), r.Z, 0.13)
}

func xduDock(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	s := b.S
	W := b.W
	deck := st.Base
	if st.K == xduHk {
		deck = hexc(0x3a3a40)
	}
	m.SetMat(xduMatOf(st.K))
	m.ExtrudeZ(W, xduRect(0.05, 0.05, s-0.05, s-0.05), 0.06, 0.16, 0.02, deck.Scale(0.85), deck)
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{0.2, 0.2}, {s - 0.2, 0.2}, {s - 0.2, s - 0.2}, {0.2, s - 0.2}, {s / 2, s - 0.2}, {s - 0.2, s / 2}} {
		m.LatheAxis(v3(q[0], q[1], -0.2), v3(0, 0, 1), 0.28, [][2]float64{{0, 0.07}, {1, 0.07}}, 8, st.Metal.Scale(0.7), false)
	}
	b.paint()
	z := 0.16
	for i := 0; i < 5; i++ {
		x := 0.3 + float64(i)*0.6
		m.SetMat(MatMetal)
		m.LatheAxis(v3(x, s-0.12, z), v3(0, 0, 1), 0.1, [][2]float64{{0, 0.04}, {0.6, 0.035}, {0.8, 0.05}, {1, 0.045}}, 8, st.Metal, true)
		m.LatheAxis(v3(s-0.12, x, z), v3(0, 0, 1), 0.1, [][2]float64{{0, 0.04}, {0.6, 0.035}, {0.8, 0.05}, {1, 0.045}}, 8, st.Metal, true)
	}
	b.paint()
	if st.K == xduHk {
		hdnHazard(m, Frame{v3(s-0.05, 0.1, 0.07), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0, s-0.2, 0, 0.08, 0.002, 18)
	} else {
		m.BevelBox(W.At(s-0.06, s/2, 0.13), 0.02, s/2-0.05, 0.03, 0.008, st.Pan, st.Pan)
	}
	H := 0.6 * b.G
	r := b.Block(0.15, 0.15, 1.25, 1.45, z, z+H)
	f, L := b.Face(0.15, 0.15, 1.25, 1.45, z, z+H, 0)
	b.Door(f, L*0.2, 0.32, 0.26)
	b.Windows(f, -L*0.45, -L*0.05, H*0.65, 0.1, 2)
	f1, L1 := b.Face(0.15, 0.15, 1.25, 1.45, z, z+H, 1)
	b.Windows(f1, -L1*0.4, L1*0.4, H*0.65, 0.1, 3)
	switch st.K {
	case xduHk:
		b.Chimney(0.45, 0.45, r.Z, 0.5, 0.08)
	case xduCor:
		b.Dome(r.CX(), r.CY(), r.Z, 0.25)
	default:
		b.Dome(r.CX(), r.CY(), r.Z, 0.28)
	}
	b.Crane(v3(1.6, 0.4, z), v3(1.9, 0.6, z+1.0*b.G), v3(2.55, 1.0, z+0.75*b.G))
	b.Crates(1.6, 1.7, z, 4+c.Age)
	t := b.Tower(s-0.3, s-0.3, z, 0.55*b.G, 0.1)
	m.GlowDot(ternRGB(st.K == xduHk, st.Glow, hexc(0xffe8a0)), t.Add(v3(0, 0, 0.03)), 0.06)
	if c.Age >= 2 {
		b.Flag(v3(0.3, s-0.4, z), 0.7)
	}
}

func xduMatOf(k int) Mat {
	switch k {
	case xduHk:
		return MatMetal
	case xduCor:
		return MatMarble
	}
	return MatFerro
}

func xduHall(b *xduB, x0, y0, x1, y1, z, H float64) xduBox {
	m, st := b.m, b.st
	r := b.Block(x0, y0, x1, y1, z, z+H)
	f, L := b.Face(x0, y0, x1, y1, z, z+H, 0)
	b.Door(f, 0, math.Min(1.0, L*0.45), math.Min(0.55, H*0.62))
	f1, L1 := b.Face(x0, y0, x1, y1, z, z+H, 1)
	b.Windows(f1, -L1*0.42, L1*0.42, H*0.68, 0.12, int(L1/0.45))
	switch st.K {
	case xduAtr:
		var prof [][2]float64
		w := (r.X1 - r.X0) * 0.42
		cx := r.CX()
		for k := 0; k <= 10; k++ {
			a := float64(k) / 10 * math.Pi
			prof = append(prof, [2]float64{cx + math.Cos(a)*w, r.Z + math.Sin(a)*w*0.55})
		}
		m.Extrude(b.W, prof, r.Y0+0.15, r.Y1-0.15, 0.02, st.Roof, st.Wall)
		for k := 0; k < 4; k++ {
			y := r.Y0 + 0.25 + float64(k)*(r.Y1-r.Y0-0.5)/3
			var pts []V3
			for j := 0; j <= 10; j++ {
				a := float64(j) / 10 * math.Pi
				pts = append(pts, v3(cx+math.Cos(a)*(w+0.012), y, r.Z+math.Sin(a)*(w*0.55+0.012)))
			}
			m.TubePath(pts, 0.022, 0.022, 5, st.Trim)
		}
	case xduHk:
		n := 3
		dx := (r.X1 - r.X0 - 0.2) / float64(n)
		for k := 0; k < n; k++ {
			x := r.X0 + 0.1 + float64(k)*dx
			m.Extrude(b.W, [][2]float64{{x, r.Z}, {x + dx, r.Z}, {x + dx, r.Z + 0.28}}, r.Y0+0.15, r.Y1-0.15, 0.01, st.Wall2, st.Wall)
			m.Glow(st.Glow.Scale(0.7), v3(x+dx-0.005, r.Y0+0.2, r.Z+0.05), v3(x+dx-0.005, r.Y1-0.2, r.Z+0.05), v3(x+dx-0.005, r.Y1-0.2, r.Z+0.22), v3(x+dx-0.005, r.Y0+0.2, r.Z+0.22))
		}
	case xduCor:
		cx := r.CX()
		w := (r.X1 - r.X0) / 2
		m.SetMat(MatMarble)
		m.Extrude(b.W, [][2]float64{{cx - w, r.Z}, {cx + w, r.Z}, {cx, r.Z + w*0.4}}, r.Y0, r.Y1, 0.01, st.Wall2, st.Wall)
		b.paint()
		m.Tube(v3(cx, r.Y0, r.Z+w*0.4), v3(cx, r.Y1, r.Z+w*0.4), 0.03, 6, st.Trim)
		m.Extrude(hdnWall(v3(cx, r.Y1, r.Z), v3(1, 0, 0), v3(0, 1, 0)), [][2]float64{{-w * 0.6, 0.03}, {w * 0.6, 0.03}, {0, w * 0.33}}, 0, 0.012, 0.004, st.Pan, st.Pan)
	}
	return r
}

func xduFactory(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	s := b.S
	z := b.Pad(0.05, 0.05, s-0.05, s-0.05)
	H := 0.75 * b.G
	r := xduHall(b, 0.2, 0.25, 2.25, 2.75, z, H)
	m.SetMat(MatFlat)
	for _, y := range []float64{1.0, 2.0} {
		m.Face(ternRGB(st.K == xduHk, hexc(0xd8a818), st.Pan), v3(2.3, y, z+0.002), v3(s-0.1, y, z+0.002), v3(s-0.1, y+0.05, z+0.002), v3(2.3, y+0.05, z+0.002))
	}
	b.paint()
	switch st.K {
	case xduHk:
		b.Chimney(0.45, 0.5, r.Z, 0.6*b.G, 0.11)
		b.Chimney(0.75, 0.45, r.Z, 0.5*b.G, 0.09)
		b.Spike(v3(2.3, 0.25, z+0.25), v3(1, -1, 0.4), 0.5)
		b.Spike(v3(2.3, 2.75, z+0.25), v3(1, 1, 0.4), 0.5)
	case xduCor:
		b.Banner(hdnWall(v3(2.25, 1.5, z), v3(0, 1, 0), v3(1, 0, 0)), -0.8, H-0.05, 0.18, 0.4)
		b.Banner(hdnWall(v3(2.25, 1.5, z), v3(0, 1, 0), v3(1, 0, 0)), 0.8, H-0.05, 0.18, 0.4)
	default:
		b.Tower(0.5, 0.5, r.Z-0.05, 0.4*b.G, 0.15)
	}
	b.Crane(v3(0.6, 2.4, r.Z), v3(1.0, 2.55, r.Z+0.75*b.G), v3(1.9, 2.2, r.Z+0.55*b.G))
	if c.Age >= 1 {
		b.Crates(2.45, 0.2, z, 3)
	}
	if c.Age >= 2 {
		b.Dish(v3(0.5, 1.5, r.Z), v3(1, 0.6, 0.8), 0.22)
	}
	if c.Age >= 3 {
		b.Flag(v3(s-0.2, s-0.2, z), 0.8)
	}
}

func xduHangar(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	s := b.S
	z := b.Pad(0.05, 0.05, s-0.05, s-0.05)
	b.PadCircle(3.0, 3.0, z, 0.75, ternRGB(st.K == xduHk, hexc(0xd8a818), st.Pan))
	switch st.K {
	case xduCor:
		o := v3(1.55, 1.55, z)
		up := v3(0, 0, 1)
		silver := hexc(0xc8ccd0)
		m.SetMat(MatMarble)
		m.LatheAxis(o, up, 0.35*b.G, [][2]float64{{0, 1.35}, {1, 1.3}}, 24, st.Wall, true)
		m.SetMat(MatPaint)
		m.LatheAxis(o.Add(v3(0, 0, 0.35*b.G)), up, 0.06, [][2]float64{{0, 1.34}, {1, 1.34}}, 24, st.Trim, true)
		for i := 0; i < 12; i++ {
			an := float64(i) * math.Pi / 6
			p := o.Add(v3(math.Cos(an)*1.36, math.Sin(an)*1.36, 0))
			m.SetMat(MatMarble)
			m.LatheAxis(p, up, 0.35*b.G, [][2]float64{{0, 0.06}, {0.1, 0.045}, {0.9, 0.045}, {1, 0.06}}, 8, st.Wall2, true)
			m.SetMat(MatPaint)
			m.Glow(hexc(0xff9a40), circ3(o.Add(v3(math.Cos(an+0.26)*1.305, math.Sin(an+0.26)*1.305, 0.2*b.G)), v3(-math.Sin(an+0.26), math.Cos(an+0.26), 0), up, 0.07, 6)...)
		}
		m.SetMat(MatMetal)
		m.LatheAxis(o.Add(v3(0, 0, 0.41*b.G)), up, 1.05*b.G, [][2]float64{{0, 1.28}, {0.3, 1.2}, {0.6, 0.95}, {0.85, 0.55}, {1, 0.08}}, 24, silver, true)
		m.SetMat(MatPaint)
		for _, u := range []float64{0.3, 0.6} {
			rr := ternF(u < 0.5, 1.2, 0.95)
			m.Torus(o.Add(v3(0, 0, 0.41*b.G+1.05*b.G*u)), up, rr+0.01, 0.025, 24, 5, st.Trim)
		}
		m.LatheAxis(o.Add(v3(0, 0, 1.44*b.G)), up, 0.3, [][2]float64{{0, 0.1}, {0.5, 0.06}, {1, 0}}, 8, st.Trim, true)
		m.GlowDot(hexc(0xff9a40), o.Add(v3(0, 0, 1.76*b.G)), 0.05)
		f := hdnWall(v3(o.X+1.3, o.Y, z), v3(0, 1, 0), v3(1, 0, 0))
		hdnArchDoor(m, f, 0.6, 0.18, 0.06, hexc(0x3a3a3e), st.Trim)
		b.paint()
		if c.Age >= 2 {
			b.Tower(0.4, 3.5, z, 1.0*b.G, 0.14)
		}
		return
	case xduHk:
		prof := [][2]float64{{0.25, z}, {2.75, z}, {2.75, z + 0.5*b.G}, {2.35, z + 1.1*b.G}, {0.65, z + 1.1*b.G}, {0.25, z + 0.5*b.G}}
		m.Extrude(b.W, prof, 0.25, 2.55, 0.03, st.Wall, st.Wall2)
		m.Extrude(b.W, [][2]float64{{0.6, z + 1.1*b.G}, {2.4, z + 1.1*b.G}, {2.3, z + 1.18*b.G}, {0.7, z + 1.18*b.G}}, 0.22, 2.58, 0.01, st.Pan, st.Pan)
		hdnRivets(m, v3(2.4, 2.552, z+1.0*b.G), v3(0.6, 2.552, z+1.0*b.G), v3(0, 1, 0), 0.16, 0.018, st.Trim.Scale(1.2))
		hdnRivets(m, v3(2.6, 2.552, z+0.1), v3(0.4, 2.552, z+0.1), v3(0, 1, 0), 0.16, 0.018, st.Trim.Scale(1.2))
		f := hdnWall(v3(1.5, 2.55, z), v3(-1, 0, 0), v3(0, 1, 0))
		b.Door(f, 0, 1.4, 0.75*b.G)
		f0 := hdnWall(v3(2.75, 1.4, z), v3(0, 1, 0), v3(1, 0, 0))
		b.Windows(f0, -0.8, 0.8, 0.35*b.G, 0.12, 3)
		b.Emblem(f0, 0, 0.75*b.G, 0.35)
		b.Chimney(0.6, 0.5, z+1.18*b.G-0.4, 0.75, 0.1)
		b.Spike(v3(2.75, 0.25, z+0.3), v3(1, -1, 0.3), 0.5)
		b.Spike(v3(2.75, 2.55, z+0.3), v3(1, 1, 0.3), 0.5)
	default:
		R := 1.05 * b.G
		cy := 1.35
		var prof [][2]float64
		for k := 0; k <= 12; k++ {
			a := float64(k) / 12 * math.Pi
			prof = append(prof, [2]float64{cy + math.Cos(a)*1.1, z + math.Sin(a)*R})
		}
		g := Frame{v3(0, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		m.Extrude(g, prof, 0.25, 2.75, 0.03, st.Wall, st.Wall2)
		for k := 0; k < 5; k++ {
			x := 0.35 + float64(k)*0.58
			var pts []V3
			for j := 0; j <= 12; j++ {
				a := float64(j) / 12 * math.Pi
				pts = append(pts, v3(x, cy+math.Cos(a)*1.115, z+math.Sin(a)*(R+0.015)))
			}
			m.TubePath(pts, 0.03, 0.03, 5, ternRGB(k%2 == 0, st.Pan, st.Trim))
		}
		f := hdnWall(v3(2.75, cy, z), v3(0, 1, 0), v3(1, 0, 0))
		hdnArchDoor(m, f, 1.3, 0.35*b.G, 0.06, hexc(0x3a3e40), st.Pan)
		b.paint()
		hdnBand(m, v3(2.755, cy-0.95, z+0.05), v3(2.755, cy+0.95, z+0.05), v3(0, 0, 1), v3(1, 0, 0), 0.08, 0.002, b.c.PC)
		r := b.Block(0.3, 2.6, 1.3, 3.6, z, z+0.55*b.G)
		b.Dome(r.CX(), r.CY(), r.Z, 0.25)
		f1, L1 := b.Face(0.3, 2.6, 1.3, 3.6, z, z+0.55*b.G, 1)
		b.Windows(f1, -L1*0.35, L1*0.35, 0.35*b.G, 0.11, 3)
		b.Emblem(hdnWall(v3(2.75, cy, z), v3(0, 1, 0), v3(1, 0, 0)), 0, 0.85*b.G, 0.3)
	}
	if c.Age >= 1 {
		b.Lamp(s-0.15, 2.0, z, 0.45)
		b.Lamp(2.0, s-0.15, z, 0.45)
	}
	if c.Age >= 2 {
		b.Dish(v3(0.5, 0.5, z), v3(1, 1, 1.2), 0.25)
	}
	if c.Age >= 3 {
		b.Flag(v3(0.25, s-0.25, z), 0.9)
	}
}

func xduMilBase(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	s := b.S
	z := b.Pad(0.05, 0.05, s-0.05, s-0.05)
	H := 0.62 * b.G
	r := b.Block(0.2, 0.25, 1.85, 2.75, z, z+H)
	px := 2.1
	m.SetMat(MatMarble)
	for i := 0; i < 6; i++ {
		y := 0.7 + float64(i)*0.32
		m.LatheAxis(v3(px, y, z), v3(0, 0, 1), H, [][2]float64{{0, 0.06}, {0.06, 0.048}, {0.9, 0.042}, {1, 0.06}}, 10, st.Wall2, true)
	}
	b.paint()
	m.BevelBox(b.W.At(px-0.1, 1.5, z+H+0.03), 0.2, 0.92, 0.04, 0.01, st.Trim, st.Trim)
	m.SetMat(MatMarble)
	m.Extrude(Frame{v3(px-0.1, 1.5, z+H+0.07), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.95, 0}, {0.95, 0}, {0, 0.32}}, -0.18, 0.18, 0.01, st.Wall, st.Wall2)
	b.paint()
	hdnMark(m, rypLion2, v3(px+0.09, 1.5, z+H+0.17), v3(1, 0, 0), v3(0, 1, 0), 0.2)
	b.paint()
	f, _ := b.Face(0.2, 0.25, 1.85, 2.75, z, z+H, 0)
	b.Door(f, 0, 0.42, 0.32)
	f1, L1 := b.Face(0.2, 0.25, 1.85, 2.75, z, z+H, 1)
	b.Windows(f1, -L1*0.4, L1*0.4, H*0.55, 0.13, 4)
	b.Dome(0.7, 0.8, r.Z, 0.24)
	b.Dome(0.7, 2.2, r.Z, 0.24)
	for i := 0; i < 2+c.Age/2; i++ {
		b.Flag(v3(2.75, 0.3+float64(i)*0.8, z), 0.7)
	}
	if st.K != xduCor {
		return
	}
	if c.Age >= 2 {
		b.Tower(0.45, 1.5, r.Z, 0.5*b.G, 0.12)
	}
}

func xduRepair(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	s := b.S
	z := b.Pad(0.05, 0.05, s-0.05, s-0.05)
	if st.K == xduCor {
		r := b.Block(0.2, 0.2, 1.5, 1.9, z, z+0.55*b.G)
		f, L := b.Face(0.2, 0.2, 1.5, 1.9, z, z+0.55*b.G, 0)
		b.Door(f, 0, L*0.35, 0.3)
		b.Dome(r.CX(), r.CY(), r.Z, 0.25)
		for i, q := range [][2]float64{{2.2, 0.55}, {2.2, 1.3}} {
			top := b.Tank(q[0], q[1], z+0.35, 0.28, (0.6+0.1*float64(i))*b.G, RGB{})
			m.SetMat(MatMetal)
			m.LatheAxis(v3(q[0], q[1], z), v3(0, 0, 1), 0.35, [][2]float64{{0, 0.06}, {0.6, 0.1}, {1, 0.27}}, 10, st.Metal, false)
			for _, d := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
				m.Tube(v3(q[0]+d[0]*0.2, q[1]+d[1]*0.2, z), v3(q[0]+d[0]*0.2, q[1]+d[1]*0.2, z+0.36), 0.02, 4, st.Metal)
			}
			m.Tube(v3(q[0], q[1], top), v3(q[0], q[1], top+0.12), 0.03, 6, st.Trim)
			b.paint()
		}
		m.SetMat(MatMetal)
		m.LatheAxis(v3(1.8, 2.3, z+0.3), v3(1, 0.2, 0.3).Norm(), 0.75, [][2]float64{{0, 0.12}, {0.2, 0.25}, {0.8, 0.25}, {1, 0.1}}, 14, hexc(0xa8a49a), true)
		b.paint()
		cv := FrameAlong(v3(1.5, 1.0, z+0.2), v3(2.6, 2.5, z+0.75), v3(0, 0, 1))
		m.BevelBox(cv.At(0.93, 0, 0), 0.93, 0.1, 0.03, 0.01, st.Metal, st.Trim)
		for i := 0; i < 3; i++ {
			for k := 0; k < 2+c.Age/2; k++ {
				m.BevelBox(b.W.At(0.5+float64(i)*0.45, 2.6, z+0.05+float64(k)*0.1), 0.2, 0.3, 0.045, 0.008, hexc(0xbcb8ac), hexc(0xcac6ba))
			}
		}
		b.Lamp(s-0.15, s-0.15, z, 0.45)
		return
	}
	px0, py0, px1, py1 := 1.0, 0.75, 2.75, 2.6
	m.SetMat(MatMetal)
	m.ExtrudeZ(b.W, xduRect(px0, py0, px1, py1), z, z+0.06, 0.015, st.Metal.Scale(0.7), st.Metal.Scale(0.85))
	b.paint()
	bd := ternRGB(st.K == xduHk, hexc(0xd8a818), st.Pan)
	for _, e := range [][4]float64{{px0, py0, px1, py0 + 0.08}, {px0, py1 - 0.08, px1, py1}, {px0, py0, px0 + 0.08, py1}, {px1 - 0.08, py0, px1, py1}} {
		m.Face(bd, v3(e[0], e[1], z+0.061), v3(e[2], e[1], z+0.061), v3(e[2], e[3], z+0.061), v3(e[0], e[3], z+0.061))
	}
	m.SetMat(MatGrate)
	m.Face(hexc(0x30343a), v3(px0+0.4, py0+0.4, z+0.062), v3(px1-0.4, py0+0.4, z+0.062), v3(px1-0.4, py1-0.4, z+0.062), v3(px0+0.4, py1-0.4, z+0.062))
	b.paint()
	for i, q := range [][2]float64{{1.85, py0 - 0.2}, {1.85, py1 + 0.2}} {
		d := ternF(i == 0, 1, -1)
		base := v3(q[0], q[1], z)
		m.SetMat(MatMetal)
		m.LatheAxis(base, v3(0, 0, 1), 0.5, [][2]float64{{0, 0.15}, {0.2, 0.1}, {1, 0.09}}, 10, st.Metal, true)
		b.paint()
		j1 := base.Add(v3(-0.2, d*0.25, 0.95*b.G))
		j2 := v3(1.95+0.15*float64(i), 1.65+d*-0.15, z+0.45)
		for _, seg := range [][2]V3{{base.Add(v3(0, 0, 0.5)), j1}, {j1, j2}} {
			f := FrameAlong(seg[0], seg[1], v3(0, 0, 1))
			l := seg[1].Sub(seg[0]).Len()
			m.BevelBox(f.At(l/2, 0, 0), l/2, 0.055, 0.06, 0.012, ternRGB(st.K == xduHk, st.Wall2, st.Wall), st.Pan)
			if st.K == xduHk {
				hdnHazard(m, Frame{f.P(0.05, 0.056, -0.03), f.X, f.Y, f.Z}, 0, l-0.1, 0, 0.06, 0, 6)
			}
		}
		m.SetMat(MatMetal)
		for _, p := range []V3{base.Add(v3(0, 0, 0.5)), j1} {
			m.LatheAxis(p.Add(v3(0, -0.07, 0)), v3(0, 1, 0), 0.14, [][2]float64{{0, 0.065}, {1, 0.065}}, 8, st.Metal, true)
		}
		m.Tube(j2, j2.Add(v3(0, 0, -0.15)), 0.02, 6, hdnGun)
		b.paint()
		m.GlowDot(hexc(0xbfe8ff), j2.Add(v3(0, 0, -0.17)), 0.05)
		if c.Age >= 1 {
			m.GlowDot(hexc(0xffd070), j2.Add(v3(0.04, 0.02, -0.2)), 0.025)
		}
	}
	r := b.Block(0.15, 0.15, 0.85, 1.5, z, z+0.55*b.G)
	f, L := b.Face(0.15, 0.15, 0.85, 1.5, z, z+0.55*b.G, 0)
	b.Windows(f, -L*0.35, L*0.35, 0.36*b.G, 0.1, 2)
	f1, L1 := b.Face(0.15, 0.15, 0.85, 1.5, z, z+0.55*b.G, 1)
	b.Door(f1, 0, L1*0.4, 0.24)
	if st.K == xduHk {
		b.Chimney(0.45, 0.5, r.Z, 0.4, 0.08)
		b.Spike(v3(2.85, 0.1, z+0.15), v3(1, -1, 0.3), 0.4)
	} else {
		b.Dome(r.CX(), r.CY(), r.Z, 0.22)
	}
	b.Crates(0.25, 2.3, z, 2+c.Age)
	if c.Age >= 2 {
		b.Antenna(v3(r.CX()+0.15, r.CY()+0.3, r.Z), 0.45)
	}
	for _, q := range [][2]float64{{s - 0.12, 0.3}, {s - 0.12, s - 0.3}} {
		b.Lamp(q[0], q[1], z, 0.4)
	}
}

func xduStarport(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	s := b.S
	z := b.Pad(0.05, 0.05, s-0.05, s-0.05)
	pc := v3(2.45, 2.35, z)
	m.SetMat(xduMatOf(st.K))
	m.ExtrudeZ(b.W.At(pc.X, pc.Y, 0), secOctC(2.7, 2.7, 0.6), z, z+0.14, 0.03, st.Base.Scale(0.9), st.Base.Scale(1.05))
	b.paint()
	m.ExtrudeZ(b.W.At(pc.X, pc.Y, 0), secOctC(2.76, 2.76, 0.62), z+0.1, z+0.14, 0.008, ternRGB(st.K == xduHk, st.Pan, st.Trim), st.Trim)
	b.PadCircle(pc.X, pc.Y, z+0.14, 1.1, ternRGB(st.K == xduHk, hexc(0xd8a818), hexc(0xd8b040)))
	t := b.Tower(0.55, 0.55, z, 1.55*b.G, 0.24)
	b.Antenna(t, 0.35)
	r := b.Block(0.2, 1.2, 1.0, 3.8, z, z+0.55*b.G)
	f, L := b.Face(0.2, 1.2, 1.0, 3.8, z, z+0.55*b.G, 0)
	b.Door(f, L*0.25, 0.32, 0.26)
	b.Windows(f, -L*0.45, 0, 0.36*b.G, 0.1, 3)
	b.Banner(f, L*0.42, 0.5*b.G, 0.14, 0.26)
	switch st.K {
	case xduHk:
		b.Chimney(0.5, 3.3, r.Z, 0.45, 0.08)
		for _, q := range [][2]float64{{1, -1}, {1, 1}} {
			b.Spike(v3(pc.X+q[0]*1.35, pc.Y+q[1]*1.0, z+0.1), v3(q[0], q[1], 0.3), 0.45)
		}
	default:
		b.Dome(r.CX(), 2.5, r.Z, 0.3)
	}
	b.Crates(1.3, 0.25, z, 4+c.Age)
	if c.Age >= 2 {
		gold, white := hexc(0xd8b040), hexc(0xe8e4d8)
		sf := b.W.At(pc.X, pc.Y, z+0.55).Yaw(0.6)
		m.LoftF(sf, []float64{-0.95, -0.7, 0, 0.6, 0.95, 1.1}, [][][2]float64{secOctC(0.5, 0.36, 0.12), secOctC(0.8, 0.55, 0.2), secOctC(0.9, 0.62, 0.22), secOctC(0.82, 0.56, 0.2), secOctC(0.5, 0.36, 0.12), secOctC(0.2, 0.14, 0.05)}, white, true)
		m.LoftF(sf.At(0, 0, 0.3), []float64{-0.7, 0.5}, [][][2]float64{secOctC(0.4, 0.12, 0.04), secOctC(0.3, 0.1, 0.03)}, gold, true)
		hdnBand(m, sf.P(-0.6, 0.451, -0.05), sf.P(0.6, 0.411, -0.05), sf.Z, sf.Y, 0.08, 0.002, gold)
		hdnBand(m, sf.P(0.6, -0.411, -0.05), sf.P(-0.6, -0.451, -0.05), sf.Z, sf.Y.Mul(-1), 0.08, 0.002, gold)
		m.SetMat(MatFlat)
		m.Face(hdnGlass, sf.P(0.98, -0.15, 0.08), sf.P(0.98, 0.15, 0.08), sf.P(0.9, 0.18, 0.2), sf.P(0.9, -0.18, 0.2))
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			m.LatheAxis(sf.P(-1.15, d*0.22, 0.0), sf.X, 0.25, [][2]float64{{0, 0.1}, {1, 0.13}}, 10, hexc(0x5a5a5e), true)
			m.GlowDot(hexc(0xffc070), sf.P(-1.17, d*0.22, 0), 0.07)
			for _, x := range []float64{-0.5, 0.5} {
				m.Tube(sf.P(x, d*0.35, -0.2), sf.P(x*1.1, d*0.5, -0.41), 0.025, 4, hdnGun)
				m.LatheAxis(sf.P(x*1.1, d*0.5, -0.42), v3(0, 0, 1), 0.02, [][2]float64{{0, 0.07}, {1, 0.07}}, 6, hdnGun, true)
			}
		}
		b.paint()
	}
	if c.Age >= 1 {
		for _, q := range [][2]float64{{s - 0.12, 0.6}, {s - 0.12, s - 0.12}, {0.6 + 0.6, s - 0.1}} {
			b.Lamp(q[0], q[1], z, 0.45)
		}
	}
	if c.Age >= 3 {
		b.Dish(v3(1.45, 0.6, z), v3(1, 0.8, 1.2), 0.28)
	}
}

func xduResearch(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	s := b.S
	z := b.Pad(0.05, 0.05, s-0.05, s-0.05)
	switch st.K {
	case xduCor:
		o := v3(1.35, 1.45, z)
		up := v3(0, 0, 1)
		H := 0.65 * b.G
		m.SetMat(MatMarble)
		m.LatheAxis(o, up, H, [][2]float64{{0, 0.95}, {1, 0.95}}, 20, st.Wall, true)
		for i := 0; i < 14; i++ {
			an := float64(i) / 14 * 2 * math.Pi
			p := o.Add(v3(math.Cos(an)*1.12, math.Sin(an)*1.12, 0))
			m.LatheAxis(p, up, H, [][2]float64{{0, 0.065}, {0.06, 0.048}, {0.92, 0.042}, {1, 0.065}}, 8, st.Wall2, true)
		}
		b.paint()
		m.LatheAxis(o.Add(v3(0, 0, H)), up, 0.07, [][2]float64{{0, 1.2}, {1, 1.2}}, 20, st.Trim, true)
		m.SetMat(MatMarble)
		m.LatheAxis(o.Add(v3(0, 0, H+0.07)), up, 0.06, [][2]float64{{0, 1.12}, {1, 1.08}}, 20, st.Wall2, true)
		b.paint()
		top := b.Dome(o.X, o.Y, o.Z+H+0.13, 0.75)
		_ = top
		t := b.Tower(2.45, 0.6, z, 0.9*b.G, 0.2)
		_ = t
		m.SetMat(MatMetal)
		tp := v3(2.45, 0.6, z+0.9*b.G+0.2)
		m.LatheAxis(tp, v3(0.5, 0.6, 0.7).Norm(), 0.55, [][2]float64{{0, 0.07}, {0.8, 0.09}, {1, 0.1}}, 10, st.Trim, true)
		b.paint()
		f := hdnWall(v3(o.X+0.95, o.Y, z), v3(0, 1, 0), v3(1, 0, 0))
		b.Door(f, 0, 0.36, 0.3)
		if c.Age >= 2 {
			b.Flag(v3(2.6, 2.6, z), 0.8)
		}
		return
	case xduHk:
		H := 0.75 * b.G
		r := b.Block(0.2, 0.2, 2.0, 2.4, z, z+H)
		f, L := b.Face(0.2, 0.2, 2.0, 2.4, z, z+H, 0)
		b.Door(f, L*0.15, 0.4, 0.34)
		b.Windows(f, -L*0.45, -L*0.1, H*0.6, 0.12, 2)
		f1, L1 := b.Face(0.2, 0.2, 2.0, 2.4, z, z+H, 1)
		b.Windows(f1, -L1*0.4, L1*0.4, H*0.6, 0.12, 3)
		cp := v3(1.0, 1.2, r.Z)
		m.SetMat(MatMetal)
		m.LatheAxis(cp, v3(0, 0, 1), 1.1*b.G, [][2]float64{{0, 0.14}, {0.1, 0.08}, {1, 0.06}}, 8, st.Trim, true)
		for i := 0; i < 5; i++ {
			zz := 0.25 + float64(i)*0.18*b.G
			m.LatheAxis(cp.Add(v3(0, 0, zz)), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.24 - 0.025*float64(i)}, {1, 0.22 - 0.025*float64(i)}}, 10, ternRGB(i%2 == 0, hexc(0xb87a3a), st.Trim), true)
		}
		b.paint()
		tz := cp.Add(v3(0, 0, 1.1*b.G))
		m.Sphere(tz.X, tz.Y, tz.Z+0.08, 0.13, 10, hexc(0x5a5e64))
		m.GlowDot(hdnHkPlasm, tz.Add(v3(0, 0, 0.08)), 0.09)
		if c.Age >= 1 {
			m.Begin(4)
			for k := 0; k < 3; k++ {
				an := float64(k)*2.1 + float64(c.Age)
				m.TubePath([]V3{tz.Add(v3(0, 0, 0.08)), tz.Add(v3(math.Cos(an)*0.2, math.Sin(an)*0.2, 0.0)), tz.Add(v3(math.Cos(an)*0.35, math.Sin(an)*0.3, -0.15))}, 0.008, 0.004, 3, hdnHkPlasm)
				rypFade(m, len(m.cur.F)-6, 1, true)
			}
			m.Begin(1)
		}
		b.Tank(2.5, 0.6, z, 0.25, 0.6*b.G, hdnHkPlasm.Scale(0.8))
		b.Tank(2.5, 1.3, z, 0.22, 0.5*b.G, hdnHkPlasm.Scale(0.8))
		b.Pipe(v3(2.25, 0.7, z+0.4), v3(2.0, 0.8, z+0.45), 0.035)
		b.Spike(v3(2.0, 2.45, z+0.2), v3(1, 1, 0.4), 0.45)
		if c.Age >= 2 {
			b.Dish(v3(1.6, 0.6, r.Z), v3(1, 0.3, 1), 0.22)
		}
		return
	}
	H := 0.6 * b.G
	r := b.Block(0.25, 0.3, 2.35, 2.45, z, z+H)
	f, L := b.Face(0.25, 0.3, 2.35, 2.45, z, z+H, 0)
	b.Door(f, 0, 0.42, 0.3)
	b.Windows(f, -L*0.45, -L*0.15, H*0.6, 0.11, 2)
	b.Windows(f, L*0.15, L*0.45, H*0.6, 0.11, 2)
	f1, L1 := b.Face(0.25, 0.3, 2.35, 2.45, z, z+H, 1)
	b.Windows(f1, -L1*0.4, L1*0.4, H*0.6, 0.11, 4)
	top := b.Dome(r.CX(), r.CY(), r.Z, 0.72)
	ring := top.Add(v3(0, 0, 0.35))
	m.SetMat(MatMetal)
	for k := 0; k < 3; k++ {
		an := float64(k) * 2 * math.Pi / 3
		m.Tube(v3(r.CX()+math.Cos(an)*0.55, r.CY()+math.Sin(an)*0.55, r.Z+0.35), ring.Add(v3(math.Cos(an)*0.42, math.Sin(an)*0.42, 0)), 0.02, 4, st.Metal)
	}
	b.paint()
	m.Torus(ring, v3(0, 0, 1), 0.42, 0.035, 20, 6, st.Trim)
	s0 := len(m.cur.F)
	m.Torus(ring.Add(v3(0, 0, 0.0)), v3(0, 0, 1), 0.42, 0.06, 20, 6, hexc(0x8ab8ff))
	rypFade(m, s0, 0.5, true)
	m.GlowDot(hexc(0xc0d8ff), ring, 0.09)
	t := b.Tower(2.6, 0.5, z, 1.2*b.G, 0.16)
	b.Antenna(t, 0.4)
	if c.Age >= 2 {
		b.Dish(v3(2.6, 2.6, z), v3(1, 1, 1.4), 0.3)
	}
	if c.Age >= 3 {
		b.Flag(v3(0.25, 2.75, z), 0.8)
	}
	_ = s
}

func xduPalace(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	s := b.S
	z := b.Pad(0.05, 0.05, s-0.05, s-0.05)
	if st.K == xduHk {
		r1 := b.Block(0.3, 0.3, 3.5, 3.6, z, z+0.75*b.G)
		r2 := b.Block(r1.X0+0.35, r1.Y0+0.35, r1.X1-0.35, r1.Y1-0.35, r1.Z, r1.Z+0.6*b.G)
		r3 := b.Block(r2.X0+0.3, r2.Y0+0.3, r2.X1-0.3, r2.Y1-0.3, r2.Z, r2.Z+0.5*b.G)
		f, L := b.Face(0.3, 0.3, 3.5, 3.6, z, z+0.75*b.G, 0)
		b.Door(f, 0, 0.8, 0.5*b.G)
		b.Windows(f, -L*0.45, -L*0.25, 0.45*b.G, 0.14, 2)
		b.Windows(f, L*0.25, L*0.45, 0.45*b.G, 0.14, 2)
		f1, L1 := b.Face(0.3, 0.3, 3.5, 3.6, z, z+0.75*b.G, 1)
		b.Banner(f1, 0, 0.72*b.G, 0.55, 0.6*b.G)
		b.Windows(f1, -L1*0.45, -L1*0.2, 0.4*b.G, 0.14, 2)
		b.Windows(f1, L1*0.2, L1*0.45, 0.4*b.G, 0.14, 2)
		f2, L2 := b.Face(r1.X0+0.35, r1.Y0+0.35, r1.X1-0.35, r1.Y1-0.35, r1.Z, r1.Z+0.6*b.G, 0)
		b.Windows(f2, -L2*0.4, L2*0.4, 0.3*b.G, 0.14, 4)
		cx, cy := r3.CX(), r3.CY()
		hdnTaper(m, cx, cy, r3.Z, r3.Z+1.0*b.G, 0.7, 0.7, 0.18, 0.18, 0.1, 0.03, st.Wall, st.Wall2)
		for i := 0; i < 8; i++ {
			an := float64(i) * math.Pi / 4
			b.Spike(v3(cx+math.Cos(an)*0.3, cy+math.Sin(an)*0.3, r3.Z+0.25), v3(math.Cos(an), math.Sin(an), 1.2), 0.45)
		}
		m.GlowDot(st.Glow, v3(cx, cy, r3.Z+1.05*b.G), 0.07)
		for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			b.Spike(v3(1.9+q[0]*1.45, 1.95+q[1]*1.5, z+0.3), v3(q[0], q[1], 0.5), 0.9+0.1*b.A)
		}
		b.Chimney(r2.X0+0.2, r2.Y0+0.2, r2.Z, 0.6*b.G, 0.12)
		b.Chimney(r2.X0+0.2, r2.Y1-0.25, r2.Z, 0.5*b.G, 0.1)
		if c.Age >= 2 {
			b.Chimney(r2.X1-0.25, r2.Y0+0.2, r2.Z, 0.55*b.G, 0.1)
		}
		if c.Age >= 1 {
			b.Flag(v3(r2.X1-0.1, r2.Y1-0.1, r2.Z), 0.8)
		}
		return
	}
	H := 0.75 * b.G
	r1 := b.Block(0.4, 0.4, 3.4, 3.5, z, z+H)
	r2 := b.Block(1.0, 1.0, 2.8, 2.9, r1.Z, r1.Z+0.4*b.G)
	f, L := b.Face(0.4, 0.4, 3.4, 3.5, z, z+H, 0)
	b.Door(f, 0, 0.8, 0.45*b.G)
	b.Windows(f, -L*0.45, -L*0.22, H*0.6, 0.13, 2)
	b.Windows(f, L*0.22, L*0.45, H*0.6, 0.13, 2)
	b.Banner(f, -L*0.17, H-0.04, 0.2, 0.42)
	b.Banner(f, L*0.17, H-0.04, 0.2, 0.42)
	f1, L1 := b.Face(0.4, 0.4, 3.4, 3.5, z, z+H, 1)
	b.Windows(f1, -L1*0.4, L1*0.4, H*0.6, 0.13, 6)
	b.Emblem(f1, 0, H*0.82, 0.3)
	f2, L2 := b.Face(1.0, 1.0, 2.8, 2.9, r1.Z, r1.Z+0.4*b.G, 0)
	b.Windows(f2, -L2*0.4, L2*0.4, 0.22*b.G, 0.1, 5)
	top := b.Dome(r2.CX(), r2.CY(), r2.Z, 0.78)
	b.Flag(top, 0.55)
	for _, q := range [][2]float64{{0.45, 0.45}, {3.35, 0.45}, {3.35, 3.45}, {0.45, 3.45}} {
		t := b.Tower(q[0], q[1], z, (1.35+0.1*b.A)*b.G, 0.24)
		if c.Age >= 2 {
			b.Antenna(t, 0.25)
		}
	}
	if c.Age >= 1 {
		for _, y := range []float64{1.2, 2.7} {
			b.Lamp(3.7, y, z, 0.45)
		}
	}
	_ = s
}

func xduOutpost(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	z := b.Pad(0.04, 0.04, 0.96, 0.96)
	r := b.Block(0.14, 0.14, 0.86, 0.86, z, z+0.35*b.G)
	f, _ := b.Face(0.14, 0.14, 0.86, 0.86, z, z+0.35*b.G, 0)
	b.Door(f, 0, 0.22, 0.2)
	H := 0.75 * b.G
	if st.K == xduHk {
		hdnTaper(m, 0.5, 0.5, r.Z, r.Z+H, 0.36, 0.36, 0.26, 0.26, 0.05, 0.04, st.Wall, st.Wall2)
		m.Glow(st.Glow, v3(0.68, 0.42, r.Z+H*0.6), v3(0.68, 0.58, r.Z+H*0.6), v3(0.67, 0.58, r.Z+H*0.68), v3(0.67, 0.42, r.Z+H*0.68))
		for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}} {
			b.Spike(v3(0.5+q[0]*0.33, 0.5+q[1]*0.33, r.Z), v3(q[0], q[1], 0.7), 0.3)
		}
	} else {
		col := st.Wall
		if st.K == xduCor {
			m.SetMat(MatMarble)
		}
		m.LatheAxis(v3(0.5, 0.5, r.Z), v3(0, 0, 1), H, [][2]float64{{0, 0.18}, {1, 0.13}}, 12, col, true)
		b.paint()
		m.LatheAxis(v3(0.5, 0.5, r.Z+H*0.5), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.17}, {1, 0.17}}, 12, st.Trim, true)
	}
	tp := v3(0.5, 0.5, r.Z+H)
	m.LatheAxis(tp, v3(0, 0, 1), 0.08, [][2]float64{{0, 0.2}, {1, 0.2}}, 12, st.Pan, true)
	an := 0.7 + 0.5*b.A
	b.Dish(tp.Add(v3(0, 0, 0.08)), v3(math.Cos(an), math.Sin(an), 0.7), 0.3)
	b.Antenna(tp.Add(v3(-0.12, 0.1, 0.08)), 0.35+0.05*b.A)
}

func xduTurretBase(b *xduB, cx, cy, z, r, h float64) float64 {
	m, st := b.m, b.st
	up := v3(0, 0, 1)
	switch st.K {
	case xduHk:
		hdnTaper(m, cx, cy, z, z+h, r*2, r*2, r*1.55, r*1.55, r*0.45, r*0.35, st.Wall, st.Wall2)
		m.ExtrudeZ(b.W.At(cx, cy, 0), secOctC(r*1.62, r*1.62, r*0.36), z+h-0.05, z+h+0.02, 0.01, st.Pan, st.Pan)
		for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			b.Spike(v3(cx+q[0]*r*0.75, cy+q[1]*r*0.75, z+0.08), v3(q[0], q[1], 0.35), r*0.75)
		}
		hdnRivets(m, v3(cx+r*0.92, cy-r*0.5, z+h*0.3), v3(cx+r*0.92, cy+r*0.5, z+h*0.3), v3(1, 0, 0.3), 0.1, 0.014, st.Trim.Scale(1.2))
		return z + h + 0.02
	case xduCor:
		m.SetMat(MatMarble)
		m.ExtrudeZ(b.W.At(cx, cy, 0), secOctC(r*2, r*2, r*0.6), z, z+h, 0.015, st.Wall, st.Wall2)
		b.paint()
		m.ExtrudeZ(b.W.At(cx, cy, 0), secOctC(r*2.06, r*2.06, r*0.62), z+h-0.06, z+h, 0.008, st.Trim, st.Trim)
		m.ExtrudeZ(b.W.At(cx, cy, 0), secOctC(r*2.04, r*2.04, r*0.61), z+h*0.3, z+h*0.3+0.04, 0.006, st.Pan, st.Pan)
		return z + h
	}
	m.LatheAxis(v3(cx, cy, z), up, h, [][2]float64{{0, r * 1.05}, {0.2, r}, {0.85, r * 0.9}, {1, r * 0.82}}, 18, st.Wall, true)
	m.LatheAxis(v3(cx, cy, z), up, h*0.25, [][2]float64{{0, r * 1.08}, {1, r * 1.03}}, 18, st.Pan, true)
	m.LatheAxis(v3(cx, cy, z+h-0.03), up, 0.04, [][2]float64{{0, r * 0.86}, {1, r * 0.86}}, 18, st.Trim, true)
	return z + h + 0.01
}

func xduDefInf(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	z := b.Pad(0.04, 0.04, 0.96, 0.96)
	yaw := 0.35
	switch st.K {
	case xduHk:
		tz := xduTurretBase(b, 0.5, 0.5, z, 0.32, 0.3)
		tf := b.W.At(0.5, 0.5, tz).Yaw(yaw)
		m.ExtrudeZ(tf, [][2]float64{{-0.2, -0.17}, {0.12, -0.2}, {0.24, -0.1}, {0.24, 0.1}, {0.12, 0.2}, {-0.2, 0.17}}, 0, 0.2, 0.02, st.Wall, st.Wall2)
		m.BevelBox(tf.At(0.02, 0, 0.21), 0.14, 0.12, 0.012, 0.004, st.Pan, st.Pan)
		m.SetMat(MatMetal)
		m.LatheAxis(tf.P(0.22, 0, 0.1), tf.X, 0.22, [][2]float64{{0, 0.05}, {0.6, 0.045}, {0.8, 0.07}, {1, 0.08}}, 10, st.Trim, true)
		m.SetMat(MatFlat)
		m.LatheAxis(tf.P(0.44, 0, 0.1), tf.X, 0.004, [][2]float64{{0, 0.06}, {1, 0.06}}, 10, hexc(0x101010), true)
		m.GlowDot(hexc(0xff9030), tf.P(0.45, 0, 0.1), 0.03)
		for _, d := range []float64{-1, 1} {
			m.SetMat(MatMetal)
			m.LatheAxis(tf.P(-0.28, d*0.1, 0.03), v3(0, 0, 1), 0.28, [][2]float64{{0, 0.07}, {0.9, 0.07}, {1, 0.04}}, 8, st.Trim.Scale(0.8), true)
			b.paint()
			hdnHazard(m, Frame{tf.P(-0.21, d*0.1-0.05, 0.1), tf.Y, tf.X, tf.Z}, 0, 0.1, 0, 0.05, 0.005, 3)
		}
		if c.Age >= 2 {
			b.Spike(tf.P(0, 0, 0.21), v3(0, 0, 1), 0.2)
		}
		return
	case xduCor:
		m.SetMat(MatMarble)
		m.ExtrudeZ(b.W, xduRect(0.2, 0.2, 0.8, 0.8), z, z+0.55*b.G, 0.012, st.Wall, st.Wall2)
		b.paint()
		h := z + 0.55*b.G
		m.ExtrudeZ(b.W, xduRect(0.17, 0.17, 0.83, 0.83), h-0.05, h, 0.006, st.Trim, st.Trim)
		m.SetMat(MatMarble)
		for i := 0; i < 4; i++ {
			for _, q := range [][2]float64{{0.21 + float64(i)*0.19, 0.21}, {0.79, 0.21 + float64(i)*0.19}, {0.21 + float64(i)*0.19, 0.79}, {0.21, 0.21 + float64(i)*0.19}} {
				m.BevelBox(b.W.At(q[0], q[1], h+0.05), 0.04, 0.04, 0.05, 0.006, st.Wall2, st.Wall2)
			}
		}
		b.paint()
		for _, fc := range []int{0, 1} {
			f, _ := b.Face(0.2, 0.2, 0.8, 0.8, z, h, fc)
			m.Glow(hdnCorEye, f.P(-0.015, 0.004, 0.22), f.P(0.015, 0.004, 0.22), f.P(0.015, 0.004, 0.42), f.P(-0.015, 0.004, 0.42))
		}
		tf := b.W.At(0.5, 0.5, h).Yaw(yaw)
		m.LatheAxis(tf.O, v3(0, 0, 1), 0.14, [][2]float64{{0, 0.17}, {0.7, 0.15}, {1, 0.08}}, 12, hexc(0x4a4a50), true)
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			m.Tube(tf.P(0.1, d*0.05, 0.08), tf.P(0.42, d*0.05, 0.08), 0.02, 6, hdnGun)
		}
		b.paint()
		return
	}
	tz := xduTurretBase(b, 0.5, 0.5, z, 0.36, 0.26)
	tf := b.W.At(0.5, 0.5, tz).Yaw(yaw)
	m.LatheAxis(tf.O, v3(0, 0, 1), 0.2, [][2]float64{{0, 0.26}, {0.4, 0.24}, {0.8, 0.16}, {1, 0.04}}, 16, st.Wall2, true)
	m.SetMat(MatFlat)
	m.Face(hexc(0x20282c), tf.P(0.22, -0.1, 0.06), tf.P(0.22, 0.1, 0.06), tf.P(0.18, 0.1, 0.12), tf.P(0.18, -0.1, 0.12))
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.Tube(tf.P(0.15, d*0.06, 0.06), tf.P(0.5, d*0.06, 0.07), 0.018, 6, hdnGun)
		m.LatheAxis(tf.P(0.42, d*0.06, 0.07), tf.X, 0.08, [][2]float64{{0, 0.026}, {1, 0.026}}, 6, st.Metal, true)
	}
	b.paint()
	m.BevelBox(tf.At(0.0, 0, 0.13), 0.1, 0.16, 0.012, 0.004, st.Pan, st.Pan)
	if c.Age >= 2 {
		hdnBand(m, v3(0.86, 0.3, z+0.08), v3(0.86, 0.7, z+0.08), v3(0, 0, 1), v3(1, 0, 0), 0.05, 0.002, b.c.PC)
	}
}

func xduDefVeh(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	z := b.Pad(0.06, 0.06, 1.94, 1.94)
	tz := xduTurretBase(b, 1.0, 1.0, z, 0.7, 0.45*b.G)
	yaw := 0.4
	tf := b.W.At(1.0, 1.0, tz).Yaw(yaw)
	m.SetMat(MatMetal)
	m.LatheAxis(tf.O, v3(0, 0, 1), 0.06, [][2]float64{{0, 0.5}, {1, 0.48}}, 16, st.Metal, true)
	b.paint()
	recoil := 0.0
	switch st.K {
	case xduHk:
		plan := [][2]float64{{-0.5, -0.38}, {0.25, -0.44}, {0.55, -0.24}, {0.55, 0.24}, {0.25, 0.44}, {-0.5, 0.38}, {-0.6, 0.2}, {-0.6, -0.2}}
		m.ExtrudeZ(tf, plan, 0.06, 0.32, 0.03, st.Wall, st.Wall2)
		m.ExtrudeZ(tf, polyInset(plan, 0.08), 0.32, 0.42, 0.02, st.Wall2, st.Wall)
		hdnRivets(m, tf.P(0.3, -0.42, 0.25), tf.P(-0.45, -0.38, 0.25), v3(0, -1, 0), 0.12, 0.014, st.Trim.Scale(1.2))
		hdnBand(m, tf.P(-0.45, 0.385, 0.12), tf.P(0.22, 0.445, 0.12), v3(0, 0, 1), tf.Y, 0.08, 0.004, st.Pan)
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			bp := tf.P(0.5-recoil, d*0.13, 0.22)
			m.LatheAxis(bp, tf.X, 0.2, [][2]float64{{0, 0.09}, {1, 0.08}}, 10, st.Trim, true)
			m.Tube(bp, bp.Add(tf.X.Mul(1.0)), 0.055, 10, hexc(0x3a3c40))
			m.LatheAxis(bp.Add(tf.X.Mul(0.92)), tf.X, 0.16, [][2]float64{{0, 0.075}, {1, 0.08}}, 8, hexc(0x2a2a2e), true)
		}
		b.paint()
		b.Spike(tf.P(-0.55, 0, 0.42), v3(-0.5, 0, 1), 0.35)
	case xduCor:
		m.LatheAxis(tf.O.Add(v3(0, 0, 0.06)), v3(0, 0, 1), 0.36, [][2]float64{{0, 0.46}, {0.5, 0.44}, {1, 0.3}}, 8, st.Wall, true)
		m.LatheAxis(tf.O.Add(v3(0, 0, 0.3)), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.39}, {1, 0.39}}, 8, st.Trim, true)
		m.LatheAxis(tf.O.Add(v3(0, 0, 0.14)), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.455}, {1, 0.455}}, 8, st.Pan, true)
		m.SetMat(MatMetal)
		bp := tf.P(0.35, 0, 0.24)
		m.LatheAxis(bp, tf.X, 0.2, [][2]float64{{0, 0.11}, {1, 0.09}}, 10, st.Trim, true)
		m.Tube(bp, bp.Add(tf.X.Mul(1.2)), 0.06, 10, hexc(0x4a4a50))
		m.LatheAxis(bp.Add(tf.X.Mul(1.1)), tf.X, 0.14, [][2]float64{{0, 0.075}, {0.5, 0.085}, {1, 0.07}}, 10, st.Trim, true)
		b.paint()
		hdnMark(m, rypLion2, tf.P(-0.1, 0.0, 0.42), v3(0, 0, 1), tf.Y, 0.25)
		b.paint()
	default:
		m.LatheAxis(tf.O.Add(v3(0, 0, 0.06)), v3(0, 0, 1), 0.36, [][2]float64{{0, 0.46}, {0.4, 0.45}, {0.75, 0.36}, {1, 0.12}}, 16, st.Wall, true)
		m.LatheAxis(tf.O.Add(v3(0, 0, 0.12)), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.465}, {1, 0.46}}, 16, st.Pan, true)
		m.SetMat(MatFlat)
		hdnArcBand(m, tf.O.Add(v3(0, 0, 0.06)), 0.43, 0.41, 0.2, 0.25, yaw-0.5, yaw+0.5, 4, hdnGlass, false)
		m.SetMat(MatMetal)
		bp := tf.P(0.38, 0, 0.24)
		m.LatheAxis(bp, tf.X, 0.16, [][2]float64{{0, 0.1}, {1, 0.085}}, 12, st.Metal, true)
		m.Tube(bp, bp.Add(tf.X.Mul(1.15)), 0.055, 10, hexc(0x50565c))
		m.LatheAxis(bp.Add(tf.X.Mul(0.5)), tf.X, 0.1, [][2]float64{{0, 0.07}, {1, 0.07}}, 10, st.Pan, true)
		m.LatheAxis(bp.Add(tf.X.Mul(1.05)), tf.X, 0.12, [][2]float64{{0, 0.07}, {1, 0.075}}, 10, hexc(0x3a3e44), true)
		b.paint()
		hdnMark(m, rypHawk2, tf.P(-0.15, 0, 0.42), v3(0, 0, 1), tf.Y, 0.22)
		b.paint()
	}
	if c.Age >= 2 {
		b.Antenna(tf.P(-0.3, 0.25, 0.35), 0.35)
	}
}

func xduDefAir(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	z := b.Pad(0.06, 0.06, 1.94, 1.94)
	tz := xduTurretBase(b, 1.0, 1.0, z, 0.62, 0.4*b.G)
	yaw := 0.5
	tf := b.W.At(1.0, 1.0, tz).Yaw(yaw)
	m.SetMat(MatMetal)
	m.LatheAxis(tf.O, v3(0, 0, 1), 0.3, [][2]float64{{0, 0.3}, {0.3, 0.2}, {1, 0.18}}, 12, st.Metal, true)
	m.BevelBox(tf.At(0, 0, 0.38), 0.14, 0.42, 0.08, 0.02, st.Metal, st.Metal)
	b.paint()
	el := 0.55
	pods := []float64{-1, 1}
	if st.K == xduHk {
		pods = []float64{-1, -0.5, 0.5, 1}
	}
	for _, d := range pods {
		pf := tf.At(0, d*0.42, 0.42).Pitch(el)
		hw := ternF(st.K == xduHk, 0.11, 0.15)
		col := st.Wall
		if st.K == xduHk {
			col = st.Wall2
		}
		m.BevelBox(pf, 0.36, hw, 0.15, ternF(st.K == xduAtr, 0.05, 0.02), col, col.Scale(1.05))
		m.BevelBox(pf.At(0.0, 0, 0.152), 0.3, hw*0.8, 0.008, 0.004, ternRGB(st.K == xduHk, st.Pan, st.Pan), st.Pan)
		m.SetMat(MatFlat)
		for i := 0; i < 2; i++ {
			for k := 0; k < 3; k++ {
				y := (float64(i) - 0.5) * hw * 1.0
				zz := (float64(k) - 1) * 0.09
				m.LatheAxis(pf.P(0.355, y, zz), pf.X, 0.006, [][2]float64{{0, 0.035}, {1, 0.035}}, 8, hexc(0x141414), true)
				if st.K == xduCor || c.Age >= 1 {
					b.paint()
					m.LatheAxis(pf.P(0.33, y, zz), pf.X, 0.06, [][2]float64{{0, 0.028}, {0.5, 0.025}, {1, 0}}, 6, ternRGB(st.K == xduCor, st.Trim, hexc(0xd8d8d0)), true)
					m.SetMat(MatFlat)
				}
			}
		}
		b.paint()
	}
	if st.K == xduHk {
		b.Spike(tf.P(-0.2, 0, 0.5), v3(-0.6, 0, 1), 0.3)
	}
	if c.Age >= 2 {
		b.Dish(tf.P(-0.35, 0, 0.45), v3(1, 0.3, 1.5), 0.16)
	}
}

func xduSpecA(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	s := b.S
	z := b.Pad(0.05, 0.05, s-0.05, s-0.05)
	if st.K == xduHk {
		H := 0.85 * b.G
		r := b.Block(0.25, 0.25, 2.4, 3.7, z, z+H)
		f, L := b.Face(0.25, 0.25, 2.4, 3.7, z, z+H, 0)
		b.Door(f, 0, 0.6, 0.42)
		b.Windows(f, -L*0.45, -L*0.2, H*0.65, 0.13, 2)
		b.Windows(f, L*0.2, L*0.45, H*0.65, 0.13, 2)
		f1, L1 := b.Face(0.25, 0.25, 2.4, 3.7, z, z+H, 1)
		b.Banner(f1, 0, H-0.02, 0.45, 0.6)
		b.Windows(f1, -L1*0.42, -L1*0.2, H*0.6, 0.12, 2)
		b.Windows(f1, L1*0.2, L1*0.42, H*0.6, 0.12, 2)
		for i := 0; i < 3; i++ {
			x0, y0 := 2.75, 0.4+float64(i)*1.1
			m.SetMat(MatMetal)
			m.ExtrudeZ(b.W, xduRect(x0, y0, x0+0.75, y0+0.75), z, z+0.04, 0.01, st.Trim.Scale(0.8), st.Trim.Scale(0.8))
			b.paint()
			for _, e := range [][4]float64{{x0, y0, x0 + 0.75, y0}, {x0 + 0.75, y0, x0 + 0.75, y0 + 0.75}, {x0, y0 + 0.75, x0 + 0.75, y0 + 0.75}, {x0, y0, x0, y0 + 0.75}} {
				b.Fence(v3(e[0], e[1], z+0.04), v3(e[2], e[3], z+0.04), 0.5)
			}
			m.SetMat(MatMetal)
			m.ExtrudeZ(b.W, xduRect(x0-0.02, y0-0.02, x0+0.77, y0+0.77), z+0.54, z+0.57, 0.006, st.Trim, st.Trim)
			b.paint()
		}
		t := b.Tower(0.55, 0.55, r.Z, 0.7*b.G, 0.18)
		m.SetMat(MatMetal)
		m.LatheAxis(t, v3(1, 1, -0.6).Norm(), 0.12, [][2]float64{{0, 0.06}, {1, 0.09}}, 8, st.Trim, true)
		b.paint()
		m.GlowDot(st.Glow, t.Add(v3(0.08, 0.08, -0.05)), 0.07)
		b.Chimney(1.6, 0.6, r.Z, 0.6*b.G, 0.12)
		b.Chimney(1.7, 1.2, r.Z, 0.5*b.G, 0.1)
		for _, q := range [][3]float64{{2.45, 0.2, -1}, {2.45, 3.75, 1}} {
			b.Spike(v3(q[0], q[1], z+0.3), v3(1, q[2], 0.4), 0.6)
		}
		if c.Age >= 2 {
			b.Flag(v3(r.X1-0.2, r.Y1-0.2, r.Z), 0.75)
		}
		return
	}
	H := 0.8 * b.G
	r := b.Block(0.3, 0.45, 2.7, 3.55, z, z+H)
	px := 3.0
	m.SetMat(MatMarble)
	for i := 0; i < 7; i++ {
		y := 0.85 + float64(i)*0.38
		m.LatheAxis(v3(px, y, z), v3(0, 0, 1), H, [][2]float64{{0, 0.07}, {0.06, 0.055}, {0.92, 0.05}, {1, 0.07}}, 10, st.Wall2, true)
	}
	b.paint()
	m.BevelBox(b.W.At(px-0.1, 2.0, z+H+0.035), 0.22, 1.25, 0.04, 0.01, st.Trim, st.Trim)
	m.Extrude(Frame{v3(px-0.1, 2.0, z+H+0.075), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-1.28, 0}, {1.28, 0}, {0, 0.42}}, -0.2, 0.2, 0.01, st.Pan, st.Wall)
	hdnMark(m, st.Mark, v3(px+0.11, 2.0, z+H+0.22), v3(1, 0, 0), v3(0, 1, 0), 0.24)
	b.paint()
	m.SetMat(MatFerro)
	for i := 0; i < 3; i++ {
		x0 := 3.12 + float64(i)*0.15
		m.ExtrudeZ(b.W, xduRect(x0, 1.0, x0+0.15, 3.0), 0, z+0.08-float64(i)*0.03, 0.006, st.Base, st.Base.Scale(1.05))
	}
	b.paint()
	f, _ := b.Face(0.3, 0.45, 2.7, 3.55, z, z+H, 0)
	b.Door(f, 0, 0.5, 0.4)
	f1, L1 := b.Face(0.3, 0.45, 2.7, 3.55, z, z+H, 1)
	b.Windows(f1, -L1*0.4, L1*0.4, H*0.62, 0.13, 5)
	b.Banner(f1, -L1*0.47, H-0.03, 0.18, 0.4)
	top := b.Dome(1.3, 2.0, r.Z, 0.65)
	b.Flag(top, 0.5)
	b.Tower(0.5, 0.6, z, 1.35*b.G, 0.22)
	b.Tower(0.5, 3.4, z, 1.35*b.G, 0.22)
	if c.Age >= 2 {
		for _, y := range []float64{0.35, 3.65} {
			b.Lamp(3.6, y, z, 0.5)
		}
	}
}

type xduSt struct {
	K                                     int
	Wall, Wall2, Pan, Trim, Dark, Win     RGB
	Glow, Base, Metal, Roof, Flag, Shadow RGB
	Mark                                  int
	WallM                                 Mat
}

func xduStyle(k int) xduSt {
	switch k {
	case xduHk:
		return xduSt{K: k, Wall: hdnHkBlack, Wall2: hexc(0x323236), Pan: hexc(0x7a1414), Trim: hdnHkIron, Dark: hexc(0x121214), Win: hdnHkGlow, Glow: hdnHkGlow, Base: hexc(0x3a3a40), Metal: hdnHkIron, Roof: hexc(0x2e2e32), Flag: hexc(0x8e1414), Shadow: hexc(0x0c0c0e), Mark: rypGriffin2, WallM: MatPaint}
	case xduCor:
		return xduSt{K: k, Wall: hdnCorWhite, Wall2: hexc(0xf6f0e2), Pan: hdnCorRed, Trim: hdnCorGold, Dark: hexc(0x4a3a24), Win: hexc(0xffd890), Glow: hexc(0xffd070), Base: hexc(0xd8ceb6), Metal: hexc(0x8a8478), Roof: hdnCorGold, Flag: hdnCorRed, Shadow: hexc(0x2a2218), Mark: rypLion2, WallM: MatMarble}
	}
	return xduSt{K: xduAtr, Wall: hexc(0xe6e0cc), Wall2: hexc(0xf0ebdc), Pan: hexc(0x2f6a78), Trim: hexc(0xc9a23a), Dark: hexc(0x3a3e40), Win: hexc(0xffe0a0), Glow: hdnCapBlue, Base: hexc(0xb4ae9e), Metal: hdnCapSteel, Roof: hexc(0x2f6a78), Flag: hexc(0x2f6a3a), Shadow: hexc(0x1c2a2c), Mark: rypHawk2, WallM: MatPaint}
}

func xduKey(f *SFFaction) int {
	if f != nil {
		switch f.Key {
		case "velokia":
			return xduHk
		case "eva":
			return xduCor
		}
	}
	return xduAtr
}

type xduB struct {
	m       *Mesh
	c       *SFBCtx
	st      xduSt
	W       Frame
	S, A, G float64
}

func xduNewB(m *Mesh, c *SFBCtx) *xduB {
	m.ZBuf = true
	m.SetMat(MatPaint)
	a := float64(c.Age)
	return &xduB{m: m, c: c, st: xduStyle(xduKey(c.F)), W: WorldFrame(), S: c.S, A: a, G: 1 + 0.1*a}
}

type xduBox struct{ X0, Y0, X1, Y1, Z float64 }

func (r xduBox) CX() float64 {
	return (r.X0 + r.X1) / 2
}

func (r xduBox) CY() float64 {
	return (r.Y0 + r.Y1) / 2
}

func xduRect(x0, y0, x1, y1 float64) [][2]float64 {
	return [][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
}

func (b *xduB) wall() {
	b.m.SetMat(b.st.WallM)
}

func (b *xduB) paint() {
	b.m.SetMat(MatPaint)
}

func (b *xduB) Pad(x0, y0, x1, y1 float64) float64 {
	m, st := b.m, b.st
	switch st.K {
	case xduHk:
		m.SetMat(MatMetal)
		m.ExtrudeZ(b.W, xduRect(x0, y0, x1, y1), 0, 0.08, 0.025, hexc(0x34343a), hexc(0x3c3c42))
		m.SetMat(MatPaint)
		hdnRivets(m, v3(x1+0.004, y0+0.1, 0.045), v3(x1+0.004, y1-0.1, 0.045), v3(1, 0, 0), 0.22, 0.016, st.Trim.Scale(1.2))
		hdnRivets(m, v3(x1-0.1, y1+0.004, 0.045), v3(x0+0.1, y1+0.004, 0.045), v3(0, 1, 0), 0.22, 0.016, st.Trim.Scale(1.2))
		for _, u := range []float64{0.33, 0.66} {
			m.Groove(v3(x0+(x1-x0)*u, y0+0.05, 0.081), v3(x0+(x1-x0)*u, y1-0.05, 0.081), v3(0, 0, 1), 0.015, hexc(0x1a1a1c))
		}
		return 0.08
	case xduCor:
		m.SetMat(MatMarble)
		m.ExtrudeZ(b.W, xduRect(x0, y0, x1, y1), 0, 0.06, 0.015, st.Base, st.Wall)
		m.ExtrudeZ(b.W, xduRect(x0+0.1, y0+0.1, x1-0.1, y1-0.1), 0.06, 0.1, 0.012, st.Wall.Scale(0.95), st.Wall2)
		m.SetMat(MatPaint)
		m.ExtrudeZ(b.W, xduRect(x0+0.08, y0+0.08, x1-0.08, y1-0.08), 0.055, 0.065, 0.004, st.Trim, st.Trim)
		return 0.1
	}
	m.SetMat(MatFerro)
	r := math.Min(0.3, math.Min(x1-x0, y1-y0)*0.2)
	m.ExtrudeZ(b.W, hdnRoundRect(x0, y0, x1, y1, r, 3), 0, 0.07, 0.02, st.Base, st.Base.Scale(1.05))
	m.SetMat(MatPaint)
	return 0.07
}

func (b *xduB) Block(x0, y0, x1, y1, z0, z1 float64) xduBox {
	m, st := b.m, b.st
	h := z1 - z0
	switch st.K {
	case xduHk:
		lean := math.Min(0.14*h, math.Min(x1-x0, y1-y0)*0.15)
		cx, cy := (x0+x1)/2, (y0+y1)/2
		w, d := x1-x0, y1-y0
		ch := math.Min(w, d) * 0.1
		hdnTaper(m, cx, cy, z0, z1, w, d, w-2*lean, d-2*lean, ch, ch*0.8, st.Wall, st.Wall2)
		m.ExtrudeZ(b.W.At(cx, cy, 0), secOctC(w-2*lean+0.06, d-2*lean+0.06, ch*0.8), z1-0.07, z1+0.02, 0.01, st.Pan, st.Pan.Scale(0.9))
		m.ExtrudeZ(b.W.At(cx, cy, 0), secOctC(w-2*lean-0.06, d-2*lean-0.06, ch*0.7), z1+0.02, z1+0.04, 0.008, st.Wall, st.Wall2)
		for _, fc := range []int{0, 1} {
			f, sl, L := b.slopeFace(x0, y0, x1, y1, z0, z1, lean, fc)
			for _, u := range []float64{0.4, 0.75} {
				m.Groove(f.P(-L/2+0.06+lean*u, 0.002, u*sl), f.P(L/2-0.06-lean*u, 0.002, u*sl), f.Y, 0.018, st.Shadow)
			}
			n := int(L / 0.7)
			for i := 1; i <= n; i++ {
				x := -L/2 + L*float64(i)/float64(n+1)
				m.Groove(f.P(x, 0.002, 0.04), f.P(x*(1-lean/L), 0.002, sl-0.04), f.Y, 0.016, st.Shadow)
			}
			hdnRivets(m, f.P(-L/2+0.12, 0.004, 0.07), f.P(L/2-0.12, 0.004, 0.07), f.Y, 0.15, 0.018, st.Trim.Scale(1.2))
			hdnRivets(m, f.P(-L/2+0.1+lean, 0.004, sl-0.1), f.P(L/2-0.1-lean, 0.004, sl-0.1), f.Y, 0.15, 0.016, st.Trim.Scale(1.2))
		}
		return xduBox{x0 + lean, y0 + lean, x1 - lean, y1 - lean, z1 + 0.04}
	case xduCor:
		m.SetMat(MatMarble)
		m.ExtrudeZ(b.W, xduRect(x0, y0, x1, y1), z0, z1, 0.015, st.Wall, st.Wall2)
		m.SetMat(MatPaint)
		m.ExtrudeZ(b.W, xduRect(x0-0.02, y0-0.02, x1+0.02, y1+0.02), z1-0.15*math.Min(1, h), z1-0.1*math.Min(1, h), 0.006, st.Pan, st.Pan)
		m.ExtrudeZ(b.W, xduRect(x0-0.04, y0-0.04, x1+0.04, y1+0.04), z1, z1+0.06, 0.012, st.Trim, st.Trim)
		m.SetMat(MatMarble)
		m.ExtrudeZ(b.W, xduRect(x0+0.03, y0+0.03, x1-0.03, y1-0.03), z1+0.06, z1+0.08, 0.006, st.Wall2, st.Wall.Scale(0.97))
		m.ExtrudeZ(b.W, xduRect(x0-0.025, y0-0.025, x1+0.025, y1+0.025), z0, z0+0.06, 0.008, st.Base, st.Base)
		m.SetMat(MatPaint)
		pil := func(p V3, out V3) {
			m.SetMat(MatMarble)
			m.BevelBox(b.W.At(p.X, p.Y, (z0+z1)/2-0.03).Yaw(math.Atan2(out.Y, out.X)), 0.03, 0.05, (z1-z0)/2-0.05, 0.008, st.Wall2, st.Wall2)
			m.SetMat(MatPaint)
			m.BevelBox(b.W.At(p.X, p.Y, z1-0.11*math.Min(1, h)).Yaw(math.Atan2(out.Y, out.X)), 0.04, 0.065, 0.02, 0.006, st.Trim, st.Trim)
		}
		nx := int(math.Max(1, (y1-y0)/0.55))
		for i := 0; i <= nx; i++ {
			pil(v3(x1+0.02, y0+0.08+(y1-y0-0.16)*float64(i)/float64(nx), 0), v3(1, 0, 0))
		}
		ny := int(math.Max(1, (x1-x0)/0.55))
		for i := 0; i <= ny; i++ {
			pil(v3(x0+0.08+(x1-x0-0.16)*float64(i)/float64(ny), y1+0.02, 0), v3(0, 1, 0))
		}
		return xduBox{x0, y0, x1, y1, z1 + 0.08}
	}
	r := math.Min(0.35, math.Min(x1-x0, y1-y0)*0.22)
	plan := hdnRoundRect(x0, y0, x1, y1, r, 3)
	bh := math.Min(0.12, h*0.18)
	m.ExtrudeZ(b.W, polyInset(plan, -0.025), z0, z0+bh, 0.015, st.Pan, st.Pan)
	m.ExtrudeZ(b.W, plan, z0+bh, z1, 0.025, st.Wall, st.Wall)
	m.ExtrudeZ(b.W, polyInset(plan, -0.03), z1, z1+0.05, 0.012, st.Trim, st.Trim)
	m.ExtrudeZ(b.W, polyInset(plan, 0.035), z1+0.05, z1+0.085, 0.015, st.Wall.Scale(0.95), st.Wall2)
	return xduBox{x0, y0, x1, y1, z1 + 0.085}
}

func (b *xduB) slopeFace(x0, y0, x1, y1, z0, z1, lean float64, fc int) (Frame, float64, float64) {
	hh := z1 - z0
	sl := math.Hypot(hh, lean)
	if fc == 0 {
		return Frame{v3(x1, (y0+y1)/2, z0), v3(0, 1, 0), v3(hh, 0, lean).Norm(), v3(-lean, 0, hh).Norm()}, sl, y1 - y0
	}
	return Frame{v3((x0+x1)/2, y1, z0), v3(-1, 0, 0), v3(0, hh, lean).Norm(), v3(0, -lean, hh).Norm()}, sl, x1 - x0
}

func (b *xduB) Face(x0, y0, x1, y1, z0, z1 float64, fc int) (Frame, float64) {
	if b.st.K == xduHk {
		lean := math.Min(0.14*(z1-z0), math.Min(x1-x0, y1-y0)*0.15)
		f, _, L := b.slopeFace(x0, y0, x1, y1, z0, z1, lean, fc)
		return f, L
	}
	if fc == 0 {
		return hdnWall(v3(x1, (y0+y1)/2, z0), v3(0, 1, 0), v3(1, 0, 0)), y1 - y0
	}
	return hdnWall(v3((x0+x1)/2, y1, z0), v3(-1, 0, 0), v3(0, 1, 0)), x1 - x0
}

func (b *xduB) Door(f Frame, x, w, h float64) {
	m, st := b.m, b.st
	g := f.At(x, 0, 0)
	switch st.K {
	case xduHk:
		m.BevelBox(g.At(0, 0.02, h/2+0.02), w/2+0.06, 0.03, h/2+0.04, 0.02, st.Pan.Scale(0.85), st.Pan)
		m.BevelBox(g.At(0, 0.045, h/2), w/2, 0.012, h/2, 0.008, hexc(0x2c2c30), hexc(0x2c2c30))
		k := int(h / 0.07)
		for i := 1; i < k; i++ {
			z := h * float64(i) / float64(k)
			m.Groove(g.P(-w/2+0.01, 0.058, z), g.P(w/2-0.01, 0.058, z), g.Y, 0.01, hexc(0x121214))
		}
		hdnHazard(m, Frame{g.P(-w/2-0.06, 0.052, -0.005), g.X, g.Y, g.Z}, 0, w+0.12, 0, 0.05, 0, int(w/0.1)+3)
		for _, d := range []float64{-1, 1} {
			m.GlowDot(st.Glow, g.P(d*(w/2+0.1), 0.05, h+0.02), 0.03)
		}
	case xduCor:
		hdnArchDoor(m, g, w, h, 0.06, hexc(0x4a3420), st.Trim)
		m.BevelBox(g.At(0, 0.03, -0.0), w/2+0.08, 0.04, 0.012, 0.005, st.Pan, st.Pan)
	default:
		hdnArchDoor(m, g, w, h, 0.06, hexc(0x3a3e40), st.Pan)
	}
	b.paint()
}

func (b *xduB) Windows(f Frame, x0, x1, z, sz float64, n int) {
	m, st := b.m, b.st
	for i := 0; i < n; i++ {
		x := x0 + (x1-x0)*(float64(i)+0.5)/float64(n)
		switch st.K {
		case xduHk:
			m.BevelBox(f.At(x, 0.008, z), sz*0.75, 0.012, sz*0.22, 0.004, st.Trim, st.Trim)
			m.Glow(st.Win, f.P(x-sz*0.6, 0.021, z-sz*0.1), f.P(x+sz*0.6, 0.021, z-sz*0.1), f.P(x+sz*0.6, 0.021, z+sz*0.1), f.P(x-sz*0.6, 0.021, z+sz*0.1))
		case xduCor:
			w, h := sz*0.3, sz*0.9
			m.Glow(st.Win, f.P(x-w, 0.004, z-h), f.P(x+w, 0.004, z-h), f.P(x+w, 0.004, z+h*0.6), f.P(x, 0.004, z+h), f.P(x-w, 0.004, z+h*0.6))
			m.BevelBox(f.At(x, 0.012, z-h-0.01), w+0.02, 0.012, 0.008, 0.003, st.Trim, st.Trim)
		default:
			p := f.P(x, 0, z)
			m.LatheAxis(p, f.Y, 0.022, [][2]float64{{0, sz * 0.5}, {1, sz * 0.45}}, 12, st.Pan, true)
			m.Glow(st.Win, circ3(f.P(x, 0.0235, z), f.X, f.Z, sz*0.36, 10)...)
		}
	}
}

func (b *xduB) Banner(f Frame, x, z, w, h float64) {
	m, st := b.m, b.st
	cloth, trim := st.Flag, b.c.PC
	if st.K == xduAtr {
		cloth, trim = b.c.PC, st.Trim
	}
	hdnBanner(m, f, x, z, w, h, 0.012, cloth, trim)
	hdnMark(m, st.Mark, f.P(x, 0.016, z-h*0.45), f.Y, f.X, w*0.75)
	b.paint()
}

func (b *xduB) Emblem(f Frame, x, z, s float64) {
	hdnMark(b.m, b.st.Mark, f.P(x, 0.012, z), f.Y, f.X, s)
	b.paint()
}

func (b *xduB) Dome(cx, cy, z, r float64) V3 {
	m, st := b.m, b.st
	o := v3(cx, cy, z)
	up := v3(0, 0, 1)
	switch st.K {
	case xduHk:
		m.SetMat(MatMetal)
		m.LatheAxis(o, up, r*0.35, [][2]float64{{0, r}, {1, r * 0.95}}, 8, st.Wall2, true)
		m.SetMat(MatPaint)
		m.LatheAxis(o.Add(v3(0, 0, r*0.35)), up, r*0.45, [][2]float64{{0, r * 0.95}, {0.6, r * 0.7}, {1, r * 0.35}}, 8, st.Wall, true)
		hdnArcBand(m, o, r*0.955, r*0.95, r*0.14, r*0.24, 0, 2*math.Pi, 8, st.Glow, true)
		m.BevelBox(b.W.At(cx, cy, z+r*0.82), r*0.2, r*0.2, r*0.04, r*0.02, st.Trim, st.Trim)
		return o.Add(v3(0, 0, r*0.86))
	case xduCor:
		m.SetMat(MatMarble)
		m.LatheAxis(o, up, r*0.35, [][2]float64{{0, r}, {1, r * 0.97}}, 18, st.Wall2, true)
		m.SetMat(MatPaint)
		for i := 0; i < 8; i++ {
			an := float64(i) * math.Pi / 4
			m.Glow(st.Win, circ3(o.Add(v3(math.Cos(an)*r*0.975, math.Sin(an)*r*0.975, r*0.17)), v3(-math.Sin(an), math.Cos(an), 0), up, r*0.08, 6)...)
		}
		m.LatheAxis(o.Add(v3(0, 0, r*0.35)), up, r*1.1, [][2]float64{{0, r * 1.04}, {0.3, r}, {0.6, r * 0.8}, {0.85, r * 0.45}, {1, r * 0.06}}, 20, st.Trim, true)
		m.SetMat(MatMetal)
		m.LatheAxis(o.Add(v3(0, 0, r*1.42)), up, r*0.5, [][2]float64{{0, r * 0.1}, {0.4, r * 0.12}, {0.6, r * 0.05}, {1, 0}}, 8, st.Trim, true)
		m.SetMat(MatPaint)
		return o.Add(v3(0, 0, r*1.9))
	}
	m.LatheAxis(o, up, r*0.08, [][2]float64{{0, r * 1.05}, {1, r * 1.03}}, 20, st.Trim, true)
	m.LatheAxis(o.Add(v3(0, 0, r*0.08)), up, r*0.82, [][2]float64{{0, r}, {0.3, r * 0.96}, {0.55, r * 0.84}, {0.75, r * 0.66}, {0.9, r * 0.42}, {1, r * 0.08}}, 20, st.Roof, true)
	m.SetMat(MatMetal)
	m.LatheAxis(o.Add(v3(0, 0, r*0.86)), up, r*0.16, [][2]float64{{0, r * 0.13}, {1, r * 0.1}}, 10, st.Trim, true)
	m.SetMat(MatFlat)
	hdnArcBand(m, o.Add(v3(0, 0, r*0.86)), r*0.131, r*0.129, r*0.03, r*0.11, 0, 2*math.Pi, 10, st.Glow, true)
	m.SetMat(MatPaint)
	return o.Add(v3(0, 0, r*1.02))
}

func (b *xduB) Tower(cx, cy, z0, h, r float64) V3 {
	m, st := b.m, b.st
	o := v3(cx, cy, z0)
	up := v3(0, 0, 1)
	switch st.K {
	case xduHk:
		hdnTaper(m, cx, cy, z0, z0+h, r*2, r*2, r*1.5, r*1.5, r*0.3, r*0.2, st.Wall, st.Wall2)
		for _, z := range []float64{0.35, 0.7} {
			if h*z < 0.25 {
				continue
			}
			w := r * (1 - 0.25*z)
			m.Glow(st.Glow, v3(cx+w+0.006, cy-w*0.5, z0+h*z), v3(cx+w+0.006, cy+w*0.5, z0+h*z), v3(cx+w*0.99+0.006, cy+w*0.5, z0+h*z+0.05), v3(cx+w*0.99+0.006, cy-w*0.5, z0+h*z+0.05))
			m.Glow(st.Glow, v3(cx+w*0.5, cy+w+0.006, z0+h*z), v3(cx-w*0.5, cy+w+0.006, z0+h*z), v3(cx-w*0.5, cy+w*0.99+0.006, z0+h*z+0.05), v3(cx+w*0.5, cy+w*0.99+0.006, z0+h*z+0.05))
		}
		m.ExtrudeZ(b.W.At(cx, cy, 0), secOctC(r*1.75, r*1.75, r*0.25), z0+h-0.06, z0+h+0.02, 0.01, st.Pan, st.Pan)
		hdnRivets(m, v3(cx+r*0.76, cy-r*0.6, z0+h-0.12), v3(cx+r*0.76, cy+r*0.6, z0+h-0.12), v3(1, 0, 0.2), 0.1, 0.014, st.Trim.Scale(1.2))
		return o.Add(v3(0, 0, h+0.02))
	case xduCor:
		m.SetMat(MatMarble)
		m.LatheAxis(o, up, h, [][2]float64{{0, r * 1.08}, {0.06, r}, {1, r * 0.92}}, 14, st.Wall, true)
		m.SetMat(MatPaint)
		for _, z := range []float64{0.06, 0.55, 0.98} {
			m.LatheAxis(o.Add(v3(0, 0, h*z-0.02)), up, 0.04, [][2]float64{{0, r*(1-0.08*z) + 0.025}, {1, r*(1-0.08*z) + 0.025}}, 14, st.Trim, true)
		}
		for i := 0; i < 4; i++ {
			an := float64(i)*math.Pi/2 + math.Pi/4
			p := o.Add(v3(math.Cos(an)*r*0.955, math.Sin(an)*r*0.955, h*0.75))
			u := v3(-math.Sin(an), math.Cos(an), 0)
			m.Glow(st.Win, p.Add(u.Mul(-r*0.18)).Add(v3(0, 0, -h*0.1)), p.Add(u.Mul(r*0.18)).Add(v3(0, 0, -h*0.1)), p.Add(u.Mul(r*0.18)).Add(v3(0, 0, h*0.08)), p.Add(v3(0, 0, h*0.12)), p.Add(u.Mul(-r*0.18)).Add(v3(0, 0, h*0.08)))
		}
		m.LatheAxis(o.Add(v3(0, 0, h)), up, r*2.4, [][2]float64{{0, r * 1.02}, {0.15, r * 0.9}, {1, 0}}, 14, st.Trim, true)
		return o.Add(v3(0, 0, h+r*2.4))
	}
	m.LatheAxis(o, up, h, [][2]float64{{0, r * 1.08}, {0.08, r}, {0.75, r * 0.86}, {1, r * 0.88}}, 18, st.Wall, true)
	m.LatheAxis(o, up, math.Min(0.12, h*0.1), [][2]float64{{0, r * 1.12}, {1, r * 1.1}}, 18, st.Pan, true)
	for _, z := range []float64{0.4, 0.75} {
		if h*z < 0.3 {
			continue
		}
		m.SetMat(MatFlat)
		rr := r * (1 - 0.14*z)
		hdnArcBand(m, o, rr*0.995, rr*0.99, h*z, h*z+0.06, -0.7, 2.3, 8, st.Win, true)
		m.SetMat(MatPaint)
	}
	t := o.Add(v3(0, 0, h))
	m.LatheAxis(t, up, 0.05, [][2]float64{{0, r * 1.02}, {1, r * 1.02}}, 18, st.Trim, true)
	m.LatheAxis(t.Add(v3(0, 0, 0.05)), up, r*0.55, [][2]float64{{0, r}, {0.5, r * 0.8}, {1, r * 0.15}}, 18, st.Roof, true)
	return t.Add(v3(0, 0, r*0.6))
}

func (b *xduB) Antenna(p V3, h float64) {
	b.m.SetMat(MatMetal)
	b.m.Tube(p, p.Add(v3(0, 0, h)), 0.012, 4, hdnGun)
	b.m.GlowDot(ternRGB(b.st.K == xduAtr, hexc(0xff4030), b.st.Glow), p.Add(v3(0, 0, h+0.02)), 0.03)
	b.paint()
}

func (b *xduB) Dish(p, dir V3, r float64) {
	m := b.m
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, r*1.1)), r*0.12, 6, hdnGun)
	c := p.Add(v3(0, 0, r*1.1))
	d := dir.Norm()
	col := ternRGB(b.st.K == xduHk, hexc(0x5a5a60), hexc(0xd8dcd8))
	if b.st.K == xduCor {
		col = b.st.Trim
	}
	m.LatheAxis(c, d, r*0.45, [][2]float64{{0, r * 0.1}, {0.5, r * 0.6}, {1, r}}, 14, col, true)
	m.Tube(c, c.Add(d.Mul(r*0.8)), r*0.04, 4, hdnGun)
	m.GlowDot(b.st.Glow, c.Add(d.Mul(r*0.82)), r*0.07)
	b.paint()
}

func (b *xduB) Flag(p V3, h float64) {
	cl := b.st.Flag
	if b.st.K == xduHk {
		cl = hexc(0x8e1414)
	}
	fp := hdnFlagPole(b.m, p, h, 0.32, v3(1, 1, 0), ternRGB(b.st.K == xduCor, b.st.Trim, hdnGun), cl)
	hdnMark(b.m, b.st.Mark, fp.Add(v3(0.11, 0.11, -0.1)), v3(1, -1, 0).Norm(), v3(1, 1, 0).Norm(), 0.15)
	b.paint()
}

func (b *xduB) Spike(p, dir V3, l float64) {
	hdnSpikeF(b.m, p, dir, l, l*0.14, b.st.Trim.Scale(1.15))
}

func (b *xduB) Chimney(x, y, z, h, r float64) {
	m, st := b.m, b.st
	m.SetMat(MatMetal)
	if st.K == xduHk {
		m.BevelBox(b.W.At(x, y, z+h/2), r, r, h/2, r*0.2, st.Trim.Scale(0.75), st.Trim)
		m.BevelBox(b.W.At(x, y, z+h-0.04), r*1.15, r*1.15, 0.04, 0.015, st.Wall, st.Wall)
		m.SetMat(MatFlat)
		m.Face(hexc(0x0a0a0a), v3(x-r*0.8, y-r*0.8, z+h+0.001), v3(x+r*0.8, y-r*0.8, z+h+0.001), v3(x+r*0.8, y+r*0.8, z+h+0.001), v3(x-r*0.8, y+r*0.8, z+h+0.001))
		m.GlowDot(hexc(0xff6020), v3(x, y, z+h+0.02), r*0.5)
	} else {
		m.LatheAxis(v3(x, y, z), v3(0, 0, 1), h, [][2]float64{{0, r * 1.1}, {0.1, r}, {0.9, r}, {1, r * 1.15}}, 12, ternRGB(st.K == xduCor, st.Wall2, st.Metal), true)
		m.LatheAxis(v3(x, y, z+h*0.7), v3(0, 0, 1), 0.04, [][2]float64{{0, r * 1.06}, {1, r * 1.06}}, 12, st.Trim, true)
		m.SetMat(MatFlat)
		m.LatheAxis(v3(x, y, z+h-0.001), v3(0, 0, 1), 0.004, [][2]float64{{0, r * 0.8}, {1, r * 0.8}}, 12, hexc(0x141414), true)
	}
	b.paint()
}

func (b *xduB) Tank(x, y, z, r, h float64, fill RGB) float64 {
	m, st := b.m, b.st
	o := v3(x, y, z)
	up := v3(0, 0, 1)
	switch st.K {
	case xduHk:
		m.SetMat(MatMetal)
		m.LatheAxis(o, up, h, [][2]float64{{0, r}, {0.92, r}, {1, r * 0.85}}, 8, st.Wall2, true)
		m.LatheAxis(o.Add(v3(0, 0, h)), up, r*0.35, [][2]float64{{0, r * 0.85}, {1, r * 0.3}}, 8, st.Wall, true)
		m.SetMat(MatPaint)
		for _, u := range []float64{0.15, 0.6} {
			m.LatheAxis(o.Add(v3(0, 0, h*u)), up, 0.06, [][2]float64{{0, r * 1.03}, {1, r * 1.03}}, 8, st.Pan, true)
		}
		hdnHazard(m, Frame{o.Add(v3(r*0.93, -r*0.38, h*0.33)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0, r*0.76, 0, 0.06, 0.01, 6)
	case xduCor:
		m.SetMat(MatMarble)
		m.LatheAxis(o, up, h, [][2]float64{{0, r * 1.04}, {0.05, r}, {1, r}}, 16, st.Wall, true)
		m.SetMat(MatPaint)
		m.LatheAxis(o.Add(v3(0, 0, h)), up, r*0.55, [][2]float64{{0, r * 1.03}, {0.4, r * 0.85}, {0.8, r * 0.45}, {1, r * 0.08}}, 16, st.Trim, true)
		m.LatheAxis(o.Add(v3(0, 0, h*0.72)), up, 0.05, [][2]float64{{0, r * 1.03}, {1, r * 1.03}}, 16, st.Pan, true)
	default:
		m.LatheAxis(o, up, h, [][2]float64{{0, r * 1.02}, {0.06, r}, {1, r}}, 18, st.Wall, true)
		m.LatheAxis(o.Add(v3(0, 0, h)), up, r*0.5, [][2]float64{{0, r}, {0.4, r * 0.86}, {0.8, r * 0.5}, {1, r * 0.1}}, 18, st.Wall2, true)
		for _, u := range []float64{0.12, 0.7} {
			m.LatheAxis(o.Add(v3(0, 0, h*u)), up, 0.06, [][2]float64{{0, r * 1.03}, {1, r * 1.03}}, 18, st.Pan, true)
		}
	}
	if fill != (RGB{}) {
		m.SetMat(MatFlat)
		hdnArcBand(m, o, r*1.005, r*1.005, h*0.25, h*0.6, 0.35, 0.75, 3, fill, true)
		m.SetMat(MatPaint)
	}
	m.SetMat(MatMetal)
	an := -0.35
	d := v3(math.Cos(an), math.Sin(an), 0)
	for _, s := range []float64{-1, 1} {
		q := d.Mul(r + 0.03).Add(v3(-d.Y, d.X, 0).Mul(s * 0.035))
		m.Tube(o.Add(q), o.Add(q).Add(v3(0, 0, h)), 0.007, 4, hdnGun)
	}
	b.paint()
	return z + h + r*0.5
}

func (b *xduB) Pipe(a, c V3, r float64) {
	m, st := b.m, b.st
	m.SetMat(MatMetal)
	col := st.Metal
	if st.K == xduCor {
		col = st.Trim.Scale(0.9)
	}
	m.Tube(a, c, r, 8, col)
	d := c.Sub(a)
	for _, u := range []float64{0.1, 0.9} {
		m.LatheAxis(lerp3(a, c, u).Sub(d.Norm().Mul(0.02)), d.Norm(), 0.04, [][2]float64{{0, r * 1.35}, {1, r * 1.35}}, 8, st.Trim, true)
	}
	b.paint()
}

func (b *xduB) PadCircle(cx, cy, z, r float64, mk RGB) {
	m, st := b.m, b.st
	o := v3(cx, cy, z)
	up := v3(0, 0, 1)
	m.SetMat(xduTernMat(st.K == xduCor, MatMarble, MatFerro))
	m.LatheAxis(o, up, 0.05, [][2]float64{{0, r}, {1, r * 0.97}}, 24, ternRGB(st.K == xduHk, hexc(0x3a3a3e), st.Base.Scale(1.08)), true)
	m.SetMat(MatFlat)
	hdnArcBand(m, o, r*0.84, r*0.84, 0.051, 0.051, 0, 2*math.Pi, 24, mk, false)
	ring := func(r0, r1 float64, col RGB) {
		for i := 0; i < 24; i++ {
			a0 := float64(i) / 24 * 2 * math.Pi
			a1 := float64(i+1) / 24 * 2 * math.Pi
			m.Face(col, o.Add(v3(math.Cos(a0)*r0, math.Sin(a0)*r0, 0.052)), o.Add(v3(math.Cos(a1)*r0, math.Sin(a1)*r0, 0.052)), o.Add(v3(math.Cos(a1)*r1, math.Sin(a1)*r1, 0.052)), o.Add(v3(math.Cos(a0)*r1, math.Sin(a0)*r1, 0.052)))
		}
	}
	ring(r*0.78, r*0.86, mk)
	ring(r*0.3, r*0.36, mk)
	m.Face(mk, o.Add(v3(-r*0.5, -0.04, 0.053)), o.Add(v3(r*0.5, -0.04, 0.053)), o.Add(v3(r*0.5, 0.04, 0.053)), o.Add(v3(-r*0.5, 0.04, 0.053)))
	m.Face(mk, o.Add(v3(-0.04, -r*0.5, 0.053)), o.Add(v3(0.04, -r*0.5, 0.053)), o.Add(v3(0.04, r*0.5, 0.053)), o.Add(v3(-0.04, r*0.5, 0.053)))
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		m.GlowDot(ternRGB(st.K == xduHk, st.Glow, hexc(0xffe0a0)), o.Add(v3(math.Cos(a)*r*0.93, math.Sin(a)*r*0.93, 0.06)), 0.03)
	}
	b.paint()
}

func (b *xduB) Crane(p0, j1, j2 V3) {
	m, st := b.m, b.st
	arm := st.Pan
	if st.K == xduHk {
		arm = st.Wall
	} else if st.K == xduCor {
		arm = st.Trim
	}
	m.SetMat(MatMetal)
	m.LatheAxis(p0.Add(v3(0, 0, -0.1)), v3(0, 0, 1), 0.2, [][2]float64{{0, 0.18}, {1, 0.15}}, 10, st.Metal, true)
	m.SetMat(MatPaint)
	for _, seg := range [][2]V3{{p0.Add(v3(0, 0, 0.1)), j1}, {j1, j2}} {
		f := FrameAlong(seg[0], seg[1], v3(0, 0, 1))
		l := seg[1].Sub(seg[0]).Len()
		m.BevelBox(f.At(l/2, 0, 0), l/2, 0.065, 0.075, 0.015, arm, arm.Scale(1.08))
		if st.K == xduHk {
			hdnHazard(m, Frame{f.P(0.08, 0.066, -0.04), f.X, f.Y, f.Z}, 0, l-0.16, 0, 0.08, 0, int(l/0.12)+1)
		} else {
			m.Groove(f.P(0.06, 0.066, 0), f.P(l-0.06, 0.066, 0), f.Y, 0.02, arm.Scale(0.6))
		}
	}
	m.SetMat(MatMetal)
	for _, p := range []V3{p0.Add(v3(0, 0, 0.1)), j1, j2} {
		m.LatheAxis(p.Add(v3(0, -0.08, 0)), v3(0, 1, 0), 0.16, [][2]float64{{0, 0.06}, {1, 0.06}}, 8, st.Metal, true)
	}
	m.Tube(j2, j2.Add(v3(0, 0, -0.35)), 0.008, 4, hdnGun)
	hk := j2.Add(v3(0, 0, -0.37))
	m.BevelBox(b.W.At(hk.X, hk.Y, hk.Z-0.03), 0.05, 0.035, 0.03, 0.01, st.Metal, st.Metal)
	m.TubePath(Spline([]V3{hk.Add(v3(0, 0, -0.05)), hk.Add(v3(0, 0, -0.15)), hk.Add(v3(0.06, 0, -0.2)), hk.Add(v3(0.11, 0, -0.15))}, 3), 0.02, 0.01, 6, st.Metal)
	b.paint()
}

func (b *xduB) Lamp(x, y, z, h float64) {
	b.m.SetMat(MatMetal)
	b.m.Tube(v3(x, y, z), v3(x, y, z+h), 0.018, 6, ternRGB(b.st.K == xduCor, b.st.Trim, hdnGun))
	b.m.GlowDot(ternRGB(b.st.K == xduHk, b.st.Glow, hdnLamp), v3(x, y, z+h+0.02), 0.035)
	b.paint()
}

func (b *xduB) Vent(f Frame, x, z, w, h float64) {
	b.m.SetMat(MatGrate)
	b.m.Face(hexc(0x2a2e30), f.P(x-w/2, 0.006, z-h/2), f.P(x+w/2, 0.006, z-h/2), f.P(x+w/2, 0.006, z+h/2), f.P(x-w/2, 0.006, z+h/2))
	b.paint()
	b.m.BevelBox(f.At(x, 0.004, z+h/2+0.012), w/2+0.02, 0.012, 0.012, 0.004, b.st.Trim, b.st.Trim)
}

func (b *xduB) Crates(x, y, z float64, n int) {
	m := b.m
	cols := []RGB{hexc(0x8a6a3a), hexc(0x6a7068), b.st.Pan}
	for i := 0; i < n; i++ {
		dx, dy := float64(i%2)*0.2, float64(i/2%2)*0.2
		dz := float64(i/4) * 0.16
		m.BevelBox(b.W.At(x+dx, y+dy, z+0.08+dz), 0.09, 0.09, 0.08, 0.012, cols[i%3], cols[i%3].Scale(1.1))
	}
}

func (b *xduB) Fence(a, c V3, h float64) {
	m, st := b.m, b.st
	m.SetMat(MatMetal)
	col := ternRGB(st.K == xduCor, st.Trim, st.Metal)
	m.Tube(a.Add(v3(0, 0, h)), c.Add(v3(0, 0, h)), 0.012, 4, col)
	m.Tube(a.Add(v3(0, 0, h*0.5)), c.Add(v3(0, 0, h*0.5)), 0.008, 4, col)
	n := int(c.Sub(a).Len()/0.3) + 1
	for i := 0; i <= n; i++ {
		p := lerp3(a, c, float64(i)/float64(n))
		m.Tube(p, p.Add(v3(0, 0, h)), 0.01, 4, col)
	}
	b.paint()
}

func xduTernMat(c bool, a, b Mat) Mat {
	if c {
		return a
	}
	return b
}

type xduVS struct {
	K                                          int
	Hull, Hull2, Pan, Trim, Metal, Dark, Glass RGB
	Glow, Lamp, Track, Hub, Boot               RGB
	Mark                                       int
}

func xduVStyle(k int) xduVS {
	switch k {
	case xduHk:
		return xduVS{K: k, Hull: hdnHkBlack, Hull2: hexc(0x34343a), Pan: hdnHkRed, Trim: hdnHkIron, Metal: hdnHkIron, Dark: hexc(0x121214), Glass: hexc(0x3a1612), Glow: hdnHkGlow, Lamp: hexc(0xff5030), Track: hexc(0x2a2826), Hub: hexc(0x3a3a3c), Boot: hexc(0x4a1010), Mark: rypGriffin2}
	case xduCor:
		return xduVS{K: k, Hull: hdnCorWhite, Hull2: hexc(0xd8ceb6), Pan: hdnCorRed, Trim: hdnCorGold, Metal: hexc(0x8a8478), Dark: hexc(0x3a3228), Glass: hexc(0x2a2438), Glow: hexc(0xffd070), Lamp: hexc(0xfff0b0), Track: hexc(0x4a4238), Hub: hexc(0x6a6050), Boot: hdnCorRed.Scale(0.8), Mark: rypLion2}
	}
	return xduVS{K: xduAtr, Hull: hdnCapCream, Hull2: hexc(0xc8c2ae), Pan: hdnCapTeal, Trim: hexc(0xc9a23a), Metal: hdnCapSteel, Dark: hexc(0x2e3436), Glass: hdnGlass, Glow: hdnCapBlue, Lamp: hdnLamp, Track: hexc(0x3a3834), Hub: hexc(0x4a4844), Boot: hexc(0x1f4a52), Mark: rypHawk2}
}

func xduWallProf(k int, h float64) [][2]float64 {
	switch k {
	case xduHk:
		return [][2]float64{{-0.17, 0}, {0.17, 0}, {0.1, h}, {-0.1, h}}
	case xduCor:
		return [][2]float64{{-0.14, 0}, {0.14, 0}, {0.14, 0.12}, {0.115, 0.16}, {0.115, h - 0.08}, {0.15, h - 0.05}, {0.15, h}, {-0.15, h}, {-0.15, h - 0.05}, {-0.115, h - 0.08}, {-0.115, 0.16}, {-0.14, 0.12}}
	}
	var p [][2]float64
	p = append(p, [2]float64{-0.15, 0}, [2]float64{0.15, 0}, [2]float64{0.12, h - 0.1})
	for i := 1; i < 6; i++ {
		a := float64(i) / 6 * math.Pi
		p = append(p, [2]float64{math.Cos(a) * 0.12, h - 0.1 + math.Sin(a)*0.1})
	}
	return append(p, [2]float64{-0.12, h - 0.1})
}

func xduWall(m *Mesh, pc RGB, mask int, fort bool, k int) {
	m.ZBuf = true
	s := xduVStyle(k)
	h := 0.8
	if fort {
		h = 1.05
	}
	W := WorldFrame()
	wallM := xduTernMat(k == xduCor, MatMarble, MatPaint)
	o := v3(0.5, 0.5, 0)
	m.SetMat(wallM)
	switch k {
	case xduHk:
		m.ExtrudeZ(W.At(0.5, 0.5, 0), secOctC(0.36, 0.36, 0.06), 0, h+0.1, 0.02, s.Hull, s.Hull2)
		m.SetMat(MatMetal)
		hdnSpikeF(m, o.Add(v3(0, 0, h+0.1)), v3(0, 0, 1), 0.2, 0.05, s.Metal)
		m.GlowDot(s.Glow, o.Add(v3(0.182, 0, h-0.05)), 0.035)
		m.GlowDot(s.Glow, o.Add(v3(-0.182, 0, h-0.05)), 0.035)
	case xduCor:
		m.ExtrudeZ(W.At(0.5, 0.5, 0), hdnRoundRect(-0.18, -0.18, 0.18, 0.18, 0.03, 2), 0, h+0.08, 0.015, s.Hull, s.Hull)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(0.5, 0.5, 0), hdnRoundRect(-0.2, -0.2, 0.2, 0.2, 0.03, 2), h+0.04, h+0.1, 0.01, s.Trim, s.Trim)
		m.LatheAxis(o.Add(v3(0, 0, h+0.1)), v3(0, 0, 1), 0.28, [][2]float64{{0, 0.08}, {0.4, 0.07}, {0.5, 0.09}, {1, 0}}, 8, s.Trim, true)
	default:
		m.LatheAxis(o, v3(0, 0, 1), h+0.06, [][2]float64{{0, 0.21}, {0.1, 0.19}, {1, 0.18}}, 14, s.Hull, true)
		m.LatheAxis(o.Add(v3(0, 0, h+0.02)), v3(0, 0, 1), 0.2, [][2]float64{{0, 0.2}, {0.4, 0.18}, {0.8, 0.1}, {1, 0.02}}, 14, s.Pan, true)
		m.GlowDot(s.Glow, o.Add(v3(0, 0, h+0.24)), 0.03)
	}
	m.SetMat(MatPaint)
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		ax, ay := float64(dirs8[d][0])*0.5, float64(dirs8[d][1])*0.5
		l := math.Hypot(ax, ay)
		dir := v3(ax/l, ay/l, 0)
		side := v3(-dir.Y, dir.X, 0)
		mid := v3(0.5+ax/2, 0.5+ay/2, 0)
		f := Frame{mid, side, dir.Mul(-1), v3(0, 0, 1)}
		m.SetMat(wallM)
		m.Extrude(f, xduWallProf(k, h), -l/2, l/2, 0.01, s.Hull, s.Hull2)
		m.SetMat(MatPaint)
		m.BevelBox(Frame{mid.Add(v3(0, 0, 0.04)), dir, side, v3(0, 0, 1)}, l/2, 0.175, 0.04, 0.01, s.Hull2.Scale(0.9), s.Hull2)
		for _, sd := range []float64{-1, 1} {
			wx := func(x, z float64) V3 {
				hw := 0.15
				switch k {
				case xduHk:
					hw = 0.17 - 0.07*z/h
				case xduCor:
					hw = 0.115
				default:
					hw = 0.15 - 0.03*math.Min(1, z/(h-0.1))
				}
				return mid.Add(dir.Mul(x)).Add(side.Mul(sd * (hw + 0.003))).Add(v3(0, 0, z))
			}
			n := side.Mul(sd)
			a0, a1 := -l/2+0.01, l/2-0.01
			switch k {
			case xduHk:
				m.Face(s.Pan, wx(a0, h*0.42), wx(a1, h*0.42), wx(a1, h*0.55), wx(a0, h*0.55))
				m.Face(pc, wx(a0, h*0.66), wx(a1, h*0.66), wx(a1, h*0.71), wx(a0, h*0.71))
				nr := max(2, int(l/0.12))
				m.SetMat(MatMetal)
				for i := 0; i <= nr; i++ {
					x := a0 + (a1-a0)*float64(i)/float64(nr)
					m.Stud(wx(x, h*0.85), n.Add(v3(0, 0, 0.4)), 0.012, 0.008, s.Metal)
				}
				m.SetMat(MatPaint)
			case xduCor:
				m.Face(s.Pan, wx(a0, h*0.5), wx(a1, h*0.5), wx(a1, h*0.6), wx(a0, h*0.6))
				m.Face(pc, wx(a0, h*0.3), wx(a1, h*0.3), wx(a1, h*0.34), wx(a0, h*0.34))
			default:
				m.Face(s.Pan, wx(a0, h*0.32), wx(a1, h*0.32), wx(a1, h*0.44), wx(a0, h*0.44))
				m.Face(pc, wx(a0, h*0.62), wx(a1, h*0.62), wx(a1, h*0.67), wx(a0, h*0.67))
			}
		}
		switch k {
		case xduHk:
			m.SetMat(MatMetal)
			for _, x := range []float64{-l / 4, l / 4} {
				hdnSpikeF(m, mid.Add(dir.Mul(x)).Add(v3(0, 0, h)), v3(0, 0, 1), 0.14, 0.035, s.Metal.Scale(1.15))
			}
			m.SetMat(MatPaint)
		case xduCor:
			m.BevelBox(Frame{mid.Add(v3(0, 0, h-0.03)), dir, side, v3(0, 0, 1)}, l/2, 0.152, 0.03, 0.008, s.Trim, s.Trim)
		}
		if fort {
			m.SetMat(MatMetal)
			b := mid.Add(v3(0, 0, h))
			m.LatheAxis(b, v3(0, 0, 1), 0.06, [][2]float64{{0, 0.05}, {1, 0.04}}, 8, s.Metal, true)
			m.GlowDot(s.Glow, b.Add(v3(0, 0, 0.08)), 0.025)
			m.SetMat(MatPaint)
		}
	}
}

func xduGate(m *Mesh, pc RGB, axis int, open, fort bool, k int) {
	m.ZBuf = true
	s := xduVStyle(k)
	L := float64(gateLen(BGate))
	h := 1.1
	if fort {
		h = 1.35
	}
	F := WorldFrame()
	if axis == 1 {
		F = Frame{v3(1, 0, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	}
	wallM := xduTernMat(k == xduCor, MatMarble, MatPaint)
	for _, x := range []float64{0.4, L - 0.4} {
		tc := F.P(x, 0.5, 0)
		m.SetMat(wallM)
		switch k {
		case xduHk:
			hdnTaper(m, tc.X, tc.Y, 0, h+0.15, 0.72, 0.72, 0.52, 0.52, 0.04, 0.03, s.Hull, s.Hull2)
			m.SetMat(MatPaint)
			hdnBand(m, F.P(x-0.27, 0.183, h*0.5), F.P(x+0.27, 0.183, h*0.5), v3(0, 0, 1), F.Y.Mul(-1), 0.12, 0.004, s.Pan)
			hdnBand(m, F.P(x-0.27, 0.817, h*0.5), F.P(x+0.27, 0.817, h*0.5), v3(0, 0, 1), F.Y, 0.12, 0.004, s.Pan)
			m.SetMat(MatMetal)
			for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
				hdnSpikeF(m, F.P(x+q[0]*0.22, 0.5+q[1]*0.22, h+0.15), v3(0, 0, 1).Add(F.X.Mul(q[0]*0.3)).Add(F.Y.Mul(q[1]*0.3)), 0.22, 0.04, s.Metal.Scale(1.15))
			}
			m.GlowDot(s.Glow, F.P(x, 0.5, h+0.2), 0.04)
		case xduCor:
			m.ExtrudeZ(Frame{tc, F.X, F.Y, F.Z}, hdnRoundRect(-0.34, -0.36, 0.34, 0.36, 0.04, 2), 0, h+0.1, 0.02, s.Hull, s.Hull)
			m.SetMat(MatPaint)
			m.ExtrudeZ(Frame{tc, F.X, F.Y, F.Z}, hdnRoundRect(-0.37, -0.39, 0.37, 0.39, 0.04, 2), h+0.04, h+0.14, 0.01, s.Trim, s.Trim)
			m.LatheAxis(tc.Add(v3(0, 0, h+0.14)), v3(0, 0, 1), 0.36, [][2]float64{{0, 0.24}, {0.4, 0.22}, {0.75, 0.13}, {1, 0.02}}, 12, s.Trim, true)
			m.LatheAxis(tc.Add(v3(0, 0, h+0.48)), v3(0, 0, 1), 0.16, [][2]float64{{0, 0.025}, {1, 0}}, 6, s.Trim, true)
			for _, sd := range []float64{-1, 1} {
				yy := 0.5 + sd*0.362
				m.SetMat(MatCloth)
				m.Face(s.Pan, F.P(x-0.14, yy, h-0.05), F.P(x+0.14, yy, h-0.05), F.P(x+0.14, yy, h*0.35), F.P(x, yy, h*0.28), F.P(x-0.14, yy, h*0.35))
				hdnMark(m, rypLion2, F.P(x, yy+sd*0.003, h*0.6), F.Y.Mul(sd), F.X, 0.18)
			}
		default:
			m.LatheAxis(tc, v3(0, 0, 1), h+0.05, [][2]float64{{0, 0.38}, {0.08, 0.35}, {1, 0.33}}, 16, s.Hull, true)
			m.LatheAxis(tc.Add(v3(0, 0, h*0.45)), v3(0, 0, 1), 0.1, [][2]float64{{0, 0.355}, {1, 0.345}}, 16, s.Pan, true)
			m.LatheAxis(tc.Add(v3(0, 0, h+0.02)), v3(0, 0, 1), 0.34, [][2]float64{{0, 0.36}, {0.35, 0.33}, {0.75, 0.2}, {1, 0.03}}, 16, s.Pan, true)
			hdnArcBand(m, tc, 0.348, 0.348, h*0.7, h*0.7+0.04, 0, 2*math.Pi, 16, pc, false)
			m.GlowDot(s.Glow, tc.Add(v3(0, 0, h+0.38)), 0.035)
		}
		m.SetMat(MatPaint)
	}
	m.SetMat(wallM)
	bf := Frame{F.P(L/2, 0.5, 0), F.X, F.Y, F.Z}
	if k == xduAtr {
		a := L/2 - 0.7
		var prof [][2]float64
		for i := 0; i <= 8; i++ {
			prof = append(prof, [2]float64{-a + 2*a*float64(i)/8, h - 0.3 + 0.12*math.Sin(float64(i)/8*math.Pi)})
		}
		prof = append(prof, [2]float64{a, h}, [2]float64{-a, h})
		m.Extrude(bf, prof, -0.26, 0.26, 0.015, s.Hull, s.Hull2)
	} else {
		m.BevelBox(bf.At(0, 0, h-0.14), L/2-0.65, 0.27, 0.14, 0.02, s.Hull, s.Hull2)
	}
	m.SetMat(MatPaint)
	for _, sd := range []float64{-1, 1} {
		n := F.Y.Mul(sd)
		yy := 0.5 + sd*0.272
		m.Face(pc, F.P(0.75, yy, h-0.06), F.P(L-0.75, yy, h-0.06), F.P(L-0.75, yy, h-0.02), F.P(0.75, yy, h-0.02))
		switch k {
		case xduHk:
			hdnHazard(m, Frame{F.P(0.75, yy, 0), F.X, n, F.Z}, 0, L-1.5, h-0.27, h-0.12, 0.002, 12)
		case xduCor:
			m.Face(s.Trim, F.P(0.75, yy, h-0.28), F.P(L-0.75, yy, h-0.28), F.P(L-0.75, yy, h-0.24), F.P(0.75, yy, h-0.24))
		}
		hdnMark(m, s.Mark, F.P(L/2, yy+sd*0.002, h-0.16), n, F.X, 0.16)
		m.SetMat(MatPaint)
	}
	if k == xduCor {
		m.BevelBox(bf.At(0, 0, h+0.01), L/2-0.6, 0.29, 0.025, 0.008, s.Trim, s.Trim)
	}
	dz := 0.0
	if open {
		dz = h - 0.35
	}
	dh := (h - 0.3) - dz*0.98
	if dh > 0.02 {
		df := Frame{F.P(L/2, 0.5, dz+dh/2), F.X, F.Y, F.Z}
		dc := ternRGB(k == xduAtr, s.Pan, s.Hull2)
		m.BevelBox(df, L/2-0.75, 0.07, dh/2, 0.015, dc, dc)
		for _, sd := range []float64{-1, 1} {
			yy := 0.5 + sd*0.072
			n := F.Y.Mul(sd)
			if k == xduHk && dh > 0.2 {
				hdnHazard(m, Frame{F.P(0.8, yy, 0), F.X, n, F.Z}, 0, L-1.6, dz+0.04, dz+0.16, 0.002, 12)
			}
			m.Groove(F.P(L/2, yy, dz+0.02), F.P(L/2, yy, dz+dh-0.02), n, 0.012, s.Dark)
			for _, x := range []float64{1.2, L - 1.2} {
				m.Groove(F.P(x, yy, dz+0.02), F.P(x, yy, dz+dh-0.02), n, 0.008, s.Dark)
			}
			if k == xduCor {
				m.Face(s.Trim, F.P(0.8, yy+sd*0.002, dz+dh*0.48), F.P(L-0.8, yy+sd*0.002, dz+dh*0.48), F.P(L-0.8, yy+sd*0.002, dz+dh*0.54), F.P(0.8, yy+sd*0.002, dz+dh*0.54))
			}
		}
	}
	m.BevelBox(Frame{F.P(L/2, 0.5, 0.015), F.X, F.Y, F.Z}, L/2-0.7, 0.3, 0.015, 0.006, s.Hull2.Scale(0.85), s.Hull2.Scale(0.9))
}

func xduWonder(m *Mesh, c *SFBCtx) {
	switch xduKey(c.F) {
	case xduHk:
		xduDeathHand(m, c)
	case xduCor:
		xduEmperorMonument(m, c)
	default:
		xduArrakeen(m, c)
	}
}

func xduArrakeen(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	s := b.S
	z := b.Pad(0.1, 0.1, s-0.1, s-0.1)
	r0 := b.Block(0.6, 0.6, 7.4, 7.4, z, z+0.45)
	for _, g := range [][4]float64{{5.3, 0.9, 7.1, 3.0}, {5.3, 5.0, 7.1, 7.1}} {
		m.SetMat(MatLeaf)
		m.ExtrudeZ(b.W, xduRect(g[0], g[1], g[2], g[3]), r0.Z, r0.Z+0.04, 0.01, hexc(0x4a7a3a), hexc(0x5a8a42))
		m.SetMat(MatFlat)
		my := (g[1] + g[3]) / 2
		m.Face(hexc(0x2a7aa8), v3(g[0]+0.1, my-0.08, r0.Z+0.045), v3(g[2]-0.1, my-0.08, r0.Z+0.045), v3(g[2]-0.1, my+0.08, r0.Z+0.045), v3(g[0]+0.1, my+0.08, r0.Z+0.045))
		b.paint()
		for k := 0; k < 4; k++ {
			p := v3(g[0]+0.35+float64(k%2)*1.0, g[1]+0.4+float64(k/2)*1.2, r0.Z)
			m.SetMat(MatBark)
			m.TubePath([]V3{p, p.Add(v3(0.04, 0.02, 0.35)), p.Add(v3(0.06, 0.03, 0.7))}, 0.035, 0.025, 5, hexc(0x7a5a3a))
			m.SetMat(MatLeaf)
			top := p.Add(v3(0.06, 0.03, 0.7))
			for j := 0; j < 6; j++ {
				an := float64(j) * math.Pi / 3
				d := v3(math.Cos(an), math.Sin(an), 0)
				m.Face(hexc(0x3a7a2a), top, top.Add(d.Mul(0.32)).Add(v3(-d.Y*0.06, d.X*0.06, -0.12)), top.Add(d.Mul(0.36)).Add(v3(0, 0, -0.2)), top.Add(d.Mul(0.32)).Add(v3(d.Y*0.06, -d.X*0.06, -0.12)))
			}
		}
		b.paint()
	}
	H1 := 1.0 * b.G
	r1 := b.Block(1.4, 1.6, 5.0, 6.4, r0.Z, r0.Z+H1)
	r2 := b.Block(2.0, 2.3, 4.4, 5.7, r1.Z, r1.Z+0.6*b.G)
	f, L := b.Face(1.4, 1.6, 5.0, 6.4, r0.Z, r0.Z+H1, 0)
	b.Door(f, 0, 1.0, 0.65*b.G)
	b.Windows(f, -L*0.46, -L*0.18, H1*0.62, 0.15, 3)
	b.Windows(f, L*0.18, L*0.46, H1*0.62, 0.15, 3)
	b.Banner(f, -L*0.13, H1-0.04, 0.26, 0.6)
	b.Banner(f, L*0.13, H1-0.04, 0.26, 0.6)
	f1, L1 := b.Face(1.4, 1.6, 5.0, 6.4, r0.Z, r0.Z+H1, 1)
	b.Windows(f1, -L1*0.42, L1*0.42, H1*0.62, 0.15, 6)
	b.Emblem(f1, 0, H1*0.85, 0.45)
	f2, L2 := b.Face(2.0, 2.3, 4.4, 5.7, r1.Z, r1.Z+0.6*b.G, 0)
	b.Windows(f2, -L2*0.42, L2*0.42, 0.33*b.G, 0.13, 5)
	top := b.Dome(r2.CX(), r2.CY(), r2.Z, 1.25)
	b.Flag(top, 0.8)
	m.SetMat(MatFerro)
	for i := 0; i < 5; i++ {
		x0 := 7.4 + float64(i)*0.1
		m.ExtrudeZ(b.W, xduRect(x0, 3.2, x0+0.1, 4.8), 0, r0.Z-float64(i)*0.08, 0.005, st.Base, st.Base.Scale(1.06))
	}
	b.paint()
	for _, y := range [][2]float64{{0.9, 1.5}, {6.5, 7.1}} {
		w := b.Block(1.8, y[0], 4.6, y[1], r0.Z, r0.Z+0.6*b.G)
		b.Dome(w.CX(), w.CY(), w.Z, 0.25)
	}
	for _, q := range [][2]float64{{0.85, 0.85}, {7.15, 0.85}, {7.15, 7.15}, {0.85, 7.15}} {
		t := b.Tower(q[0], q[1], r0.Z, (2.3+0.2*b.A)*b.G, 0.36)
		b.Antenna(t, 0.3)
	}
	for _, y := range []float64{2.9, 5.1} {
		b.Lamp(7.6, y, z, 0.6)
	}
}

func xduDeathHand(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	s := b.S
	z := b.Pad(0.1, 0.1, s-0.1, s-0.1)
	cx, cy := 4.2, 4.0
	hdnTaper(m, cx, cy, z, z+0.55, 4.2, 4.2, 3.6, 3.6, 1.2, 1.05, st.Wall, st.Wall2)
	zt := z + 0.55
	m.SetMat(MatFlat)
	m.LatheAxis(v3(cx, cy, zt-0.6), v3(0, 0, 1), 0.605, [][2]float64{{0, 1.05}, {1, 1.05}}, 20, hexc(0x0a0a0a), false)
	m.Face(hexc(0x060606), circ3(v3(cx, cy, zt-0.55), v3(1, 0, 0), v3(0, 1, 0), 1.05, 20)...)
	b.paint()
	for i := 0; i < 20; i++ {
		a0 := float64(i) / 20 * 2 * math.Pi
		a1 := float64(i+1) / 20 * 2 * math.Pi
		col := ternRGB(i%2 == 0, hexc(0xd8a818), hexc(0x161616))
		m.Face(col, v3(cx+math.Cos(a0)*1.08, cy+math.Sin(a0)*1.08, zt+0.002), v3(cx+math.Cos(a1)*1.08, cy+math.Sin(a1)*1.08, zt+0.002), v3(cx+math.Cos(a1)*1.3, cy+math.Sin(a1)*1.3, zt+0.002), v3(cx+math.Cos(a0)*1.3, cy+math.Sin(a0)*1.3, zt+0.002))
	}
	for _, d := range []float64{-1, 1} {
		df := b.W.At(cx, cy+d*1.25, zt+0.05).Roll(d * 1.25)
		m.BevelBox(df.At(0, d*0.5, 0), 1.1, 0.55, 0.08, 0.03, st.Wall2, st.Wall)
		hdnHazard(m, Frame{df.P(-1.0, d*1.05, -0.06), v3(1, 0, 0), df.Y.Mul(d), df.Z}, 0, 2.0, 0, 0.1, 0.002, 14)
		hdnRivets(m, df.P(-0.95, d*0.5, 0.082), df.P(0.95, d*0.5, 0.082), df.Z, 0.2, 0.025, st.Trim.Scale(1.2))
	}
	rise := 1.6 + 0.35*b.A
	mz := zt - 0.5
	ax := v3(0, 0, 1)
	o := v3(cx, cy, mz)
	m.LatheAxis(o, ax, rise+1.6, [][2]float64{{0, 0.55}, {0.55, 0.55}, {0.72, 0.52}, {0.86, 0.38}, {0.95, 0.16}, {1, 0}}, 18, hexc(0x2a2a2e), true)
	for _, u := range []float64{0.25, 0.48} {
		m.LatheAxis(o.Add(v3(0, 0, (rise+1.6)*u)), ax, 0.18, [][2]float64{{0, 0.56}, {1, 0.56}}, 18, st.Pan, true)
	}
	m.LatheAxis(o.Add(v3(0, 0, (rise+1.6)*0.66)), ax, 0.08, [][2]float64{{0, 0.545}, {1, 0.53}}, 18, b.c.PC, true)
	hdnMark(m, rypGriffin2, o.Add(v3(0.4, 0.4, (rise+1.6)*0.37)), v3(1, 1, 0).Norm(), v3(-1, 1, 0).Norm(), 0.5)
	b.paint()
	for i := 0; i < 4; i++ {
		an := float64(i)*math.Pi/2 + math.Pi/4
		f := Frame{o.Add(v3(0, 0, 0.1)), v3(math.Cos(an), math.Sin(an), 0), v3(-math.Sin(an), math.Cos(an), 0), v3(0, 0, 1)}
		m.Extrude(f, [][2]float64{{0.5, 0}, {0.95, -0.1}, {0.95, 0.35}, {0.5, 0.9}}, -0.03, 0.03, 0.01, st.Pan, st.Pan)
	}
	tx, ty := cx-1.9, cy-0.9
	hdnTaper(m, tx, ty, zt, zt+rise+1.2, 0.7, 0.7, 0.45, 0.45, 0.1, 0.06, st.Wall, st.Wall2)
	for i := 0; i < 4; i++ {
		zz := zt + 0.3 + float64(i)*(rise+0.8)/3
		m.Glow(st.Glow, v3(tx+0.34-0.04*float64(i), ty-0.1, zz), v3(tx+0.34-0.04*float64(i), ty+0.1, zz), v3(tx+0.33-0.04*float64(i), ty+0.1, zz+0.06), v3(tx+0.33-0.04*float64(i), ty-0.1, zz+0.06))
	}
	for _, zz := range []float64{zt + 0.6, zt + rise} {
		a := v3(tx+0.2, ty+0.1, zz)
		e := v3(cx-0.5, cy-0.2, zz+0.1)
		f := FrameAlong(a, e, v3(0, 0, 1))
		l := e.Sub(a).Len()
		m.BevelBox(f.At(l/2, 0, 0), l/2, 0.08, 0.07, 0.015, st.Wall2, st.Wall)
		hdnHazard(m, Frame{f.P(0.05, 0.081, -0.04), f.X, f.Y, f.Z}, 0, l-0.1, 0, 0.08, 0, 10)
	}
	m.GlowDot(st.Glow, v3(tx, ty, zt+rise+1.25), 0.08)
	for _, q := range [][4]float64{{0.6, 0.6, 2.6, 2.4}, {0.6, 5.6, 2.8, 7.4}, {6.4, 0.6, 7.4, 2.8}} {
		r := b.Block(q[0], q[1], q[2], q[3], z, z+0.8*b.G)
		f, L := b.Face(q[0], q[1], q[2], q[3], z, z+0.8*b.G, 0)
		b.Door(f, 0, L*0.4, 0.4)
		b.Chimney(r.CX(), r.CY(), r.Z, 0.55*b.G, 0.12)
	}
	f, _ := b.Face(0.6, 5.6, 2.8, 7.4, z, z+0.8*b.G, 1)
	b.Banner(f, 0, 0.8*b.G, 0.6, 0.7)
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		b.Spike(v3(cx+q[0]*2.2, cy+q[1]*2.2, z+0.3), v3(q[0], q[1], 0.6), 1.2)
	}
	for _, y := range []float64{6.6, 7.3} {
		b.Lamp(7.6, y, z, 0.6)
	}
	_ = s
}

func xduEmperorMonument(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	s := b.S
	z := b.Pad(0.1, 0.1, s-0.1, s-0.1)
	r1 := b.Block(0.7, 0.7, 6.6, 7.3, z, z+0.7*b.G)
	r2 := b.Block(1.5, 1.5, 5.8, 6.5, r1.Z, r1.Z+0.65*b.G)
	r3 := b.Block(2.3, 2.3, 5.0, 5.7, r2.Z, r2.Z+0.6*b.G)
	for k, rr := range []xduBox{{6.6, 3.4, 7.6, 4.6, z}, {5.8, 3.5, 6.6, 4.5, r1.Z}, {5.0, 3.6, 5.8, 4.4, r2.Z}} {
		top := []float64{r1.Z, r2.Z, r3.Z}[k]
		n := 6
		for i := 0; i < n; i++ {
			x0 := rr.X0 + float64(i)*(rr.X1-rr.X0)/float64(n)
			zz := top - float64(i)*(top-rr.Z)/float64(n)
			m.SetMat(MatMarble)
			m.ExtrudeZ(b.W, xduRect(x0, rr.Y0, x0+(rr.X1-rr.X0)/float64(n), rr.Y1), rr.Z, zz, 0.005, st.Wall, st.Wall2)
			m.SetMat(MatCloth)
			cy := (rr.Y0 + rr.Y1) / 2
			m.Face(st.Pan, v3(x0, cy-0.22, zz+0.002), v3(x0+(rr.X1-rr.X0)/float64(n), cy-0.22, zz+0.002), v3(x0+(rr.X1-rr.X0)/float64(n), cy+0.22, zz+0.002), v3(x0, cy+0.22, zz+0.002))
		}
	}
	b.paint()
	f1, L1 := b.Face(0.7, 0.7, 6.6, 7.3, z, z+0.7*b.G, 1)
	b.Banner(f1, -L1*0.3, 0.68*b.G, 0.32, 0.5)
	b.Banner(f1, L1*0.3, 0.68*b.G, 0.32, 0.5)
	f2, L2 := b.Face(1.5, 1.5, 5.8, 6.5, r1.Z, r1.Z+0.65*b.G, 1)
	b.Windows(f2, -L2*0.42, L2*0.42, 0.35*b.G, 0.16, 6)
	for _, q := range [][2]float64{{0.45, 0.45}, {7.55, 0.45}, {7.55, 7.55}, {0.45, 7.55}} {
		m.SetMat(MatMarble)
		m.ExtrudeZ(b.W.At(q[0], q[1], 0), secOctC(0.4, 0.4, 0.06), z, z+0.25, 0.01, st.Wall, st.Wall2)
		b.paint()
		m.LatheAxis(v3(q[0], q[1], z+0.25), v3(0, 0, 1), 1.9*b.G, [][2]float64{{0, 0.13}, {0.92, 0.08}, {1, 0}}, 4, st.Trim, true)
	}
	cx, cy := r3.CX(), r3.CY()
	m.SetMat(MatMarble)
	m.ExtrudeZ(b.W.At(cx, cy, 0), secOctC(1.2, 1.2, 0.25), r3.Z, r3.Z+0.4, 0.02, st.Wall, st.Wall2)
	b.paint()
	m.ExtrudeZ(b.W.At(cx, cy, 0), secOctC(1.26, 1.26, 0.26), r3.Z+0.34, r3.Z+0.4, 0.008, st.Trim, st.Trim)
	hdnMark(m, rypLion2, v3(cx+0.61, cy, r3.Z+0.18), v3(1, 0, 0), v3(0, 1, 0), 0.3)
	b.paint()
	gold := hexc(0xd8b040)
	sz := r3.Z + 0.4
	H := 2.0
	sf := b.W.At(cx, cy, sz).Yaw(0.15)
	m.SetMat(MatMetal)
	m.LoftF(sf.Pitch(math.Pi/2).Yaw(0), []float64{0, H * 0.12, H * 0.45, H * 0.62}, [][][2]float64{secCirc(H*0.12, H*0.15, 10), secCirc(H*0.1, H*0.13, 10), secCirc(H*0.08, H*0.1, 10), secCirc(H*0.1, H*0.12, 10)}, gold, true)
	m.LoftF(sf.At(0, 0, H*0.6).Pitch(math.Pi/2), []float64{0, H * 0.1, H * 0.16}, [][][2]float64{secCirc(H*0.1, H*0.15, 10), secCirc(H*0.09, H*0.16, 10), secCirc(H*0.05, H*0.06, 10)}, gold, true)
	hp := sf.P(0.01, 0, H*0.84)
	m.Sphere(hp.X, hp.Y, hp.Z, H*0.065, 10, gold)
	m.Face(gold.Scale(0.85), sf.P(-0.05, -H*0.16, H*0.74), sf.P(-0.05, H*0.16, H*0.74), sf.P(-H*0.22, H*0.2, 0.02), sf.P(-H*0.22, -H*0.2, 0.02))
	sh := sf.P(0, -H*0.15, H*0.72)
	hd := sf.P(H*0.15, -H*0.22, H*0.55)
	m.Tube(sh, hd, H*0.035, 6, gold)
	m.Tube(hd.Add(v3(0, 0, -H*0.25)), hd.Add(v3(0, 0, H*0.45)), H*0.015, 6, gold)
	m.Sphere(hd.X, hd.Y, hd.Z+H*0.47, H*0.035, 8, gold.Scale(1.1))
	m.Tube(sf.P(0, H*0.15, H*0.72), sf.P(H*0.06, H*0.2, H*0.5), H*0.035, 6, gold)
	b.paint()
	for _, q := range [][2]float64{{2.4, 2.4}, {4.9, 2.4}, {4.9, 5.6}, {2.4, 5.6}} {
		b.Flag(v3(q[0], q[1], r3.Z), 0.9)
	}
	_ = s
}

var xgnIloBlds = map[BKind]func(m *Mesh, c *SFBCtx){}

func xgnIloPower(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.07*a
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.04, 0.04, 1.96, 1.96, 0.06, true, yel)
	for i, q := range [][3]float64{{0.52, 0.56, 0.42}, {0.5, 1.43, 0.34}} {
		r := q[2]
		h := (1.3 - 0.22*float64(i)) * g
		p := v3(q[0], q[1], 0.06)
		m.SetMat(MatCut)
		prof := [][2]float64{{0, r}, {0.15, r * 0.9}, {0.6, r * 0.7}, {0.85, r * 0.72}, {1, r * 0.78}}
		m.LatheAxis(p, v3(0, 0, 1), h, prof, 16, hexc(0xa8a8a0), false)
		m.SetMat(MatFlat)
		m.LatheAxis(p.Add(v3(0, 0, h*0.95)), v3(0, 0, 1), 0.01, [][2]float64{{0, r * 0.76}, {1, r * 0.76}}, 16, hexc(0x2a2c2a), true)
		m.SetMat(MatPaint)
		m.LatheAxis(p.Add(v3(0, 0, h*0.86)), v3(0, 0, 1), h*0.07, [][2]float64{{0, r * 0.745}, {1, r * 0.765}}, 16, yel, false)
		m.LatheAxis(p.Add(v3(0, 0, h*0.04)), v3(0, 0, 1), h*0.06, [][2]float64{{0, r * 0.985}, {1, r * 0.955}}, 16, hccBlack, false)
		m.LatheAxis(p.Add(v3(0, 0, h*0.5)), v3(0, 0, 1), h*0.02, [][2]float64{{0, r * 0.725}, {1, r * 0.72}}, 16, hexc(0x8a8a82), false)
		m.Face(pc, p.Add(v3(r*0.73, -0.08, h*0.32)), p.Add(v3(r*0.73, 0.08, h*0.32)), p.Add(v3(r*0.71, 0.08, h*0.42)), p.Add(v3(r*0.71, -0.08, h*0.42)))
		m.GlowDot(xgnRed, p.Add(v3(r*0.78, 0, h+0.02)), 0.03)
	}
	rz := 0.06 + 0.5*g
	xgnHall(m, 1.0, 0.16, 1.86, 1.28, 0.06, rz, xgnWall, c.Sec, pc)
	m.SetMat(MatFlat)
	m.Glow(c.Glow, v3(1.865, 0.3, 0.2), v3(1.865, 1.12, 0.2), v3(1.865, 1.12, 0.26), v3(1.865, 0.3, 0.26))
	xgnWins(m, v3(1.0, 1.283, rz-0.2), v3(1, 0, 0), v3(0, 1, 0), 4, 0.2, 0.12, 0.08, xgnWin)
	for _, y := range []float64{0.45, 0.98} {
		m.SetMat(MatPaint)
		m.LatheAxis(v3(1.08, y, rz+0.13), v3(1, 0, 0), 0.7, [][2]float64{{0, 0.08}, {0.08, 0.13}, {0.92, 0.13}, {1, 0.08}}, 12, c.Sec.Scale(1.15), true)
		m.LatheAxis(v3(1.4, y, rz+0.13), v3(1, 0, 0), 0.06, [][2]float64{{0, 0.135}, {1, 0.135}}, 12, yel, false)
		m.BevelBox(W.At(1.43, y, rz+0.03), 0.3, 0.08, 0.03, 0.01, xgnWdk, xgnWdk)
	}
	for i := 0; i < c.Age-1; i++ {
		p := v3(1.72-float64(i)*0.0, 0.72+float64(i)*0.0, rz)
		if i == 1 {
			p = v3(1.25, 0.72, rz+0.26)
		}
		m.SetMat(MatPaint)
		m.LatheAxis(p, v3(0, 0, 1), 0.2, [][2]float64{{0, 0.12}, {1, 0.11}}, 12, xgnWall.Scale(0.9), true)
		n0 := len(m.cur.F)
		m.SetMat(MatFlat)
		m.LatheAxis(p.Add(v3(0, 0, 0.2)), v3(0, 0, 1), 0.01, [][2]float64{{0, 0.09}, {1, 0.09}}, 12, c.Glow, true)
		hccGlowFrom(m, n0)
	}
	xgnPipe(m, []V3{v3(0.9, 0.56, 0.22), v3(1.0, 0.56, 0.22)}, 0.05, c.Sec)
	xgnPipe(m, []V3{v3(0.8, 1.43, 0.18), v3(1.0, 1.2, 0.18)}, 0.045, c.Sec)
	m.SetMat(MatPaint)
	for i, x := range []float64{1.3, 1.65} {
		p := v3(x, 1.62, 0.06)
		m.BevelBox(W.At(p.X, p.Y, 0.2), 0.12, 0.14, 0.14, 0.02, c.Main, c.Main.Scale(1.08))
		for k := 0; k < 4; k++ {
			m.Groove(v3(p.X+0.121, p.Y-0.1+float64(k)*0.066, 0.1), v3(p.X+0.121, p.Y-0.1+float64(k)*0.066, 0.3), v3(1, 0, 0), 0.012, c.Main.Scale(0.7))
		}
		m.SetMat(MatCeramic)
		for _, dy := range []float64{-0.07, 0, 0.07} {
			q := v3(p.X, p.Y+dy, 0.34)
			m.LatheAxis(q, v3(0, 0, 1), 0.12, [][2]float64{{0, 0.022}, {0.25, 0.03}, {0.35, 0.02}, {0.6, 0.03}, {0.7, 0.02}, {1, 0.012}}, 6, hexc(0xc87850), true)
			if i == 0 {
				m.Tube(q.Add(v3(0, 0, 0.12)), v3(1.86, p.Y+dy-0.4, rz-0.05), 0.004, 3, hccBlack)
			} else {
				m.Tube(q.Add(v3(0, 0, 0.12)), v3(1.3, p.Y+dy, 0.46), 0.004, 3, hccBlack)
			}
		}
		m.SetMat(MatPaint)
	}
	xgnRail(m, []V3{v3(1.12, 1.42, 0.06), v3(1.9, 1.42, 0.06), v3(1.9, 1.9, 0.06)}, 0.12, 0.16, hccGun)
	xgnFlag(m, v3(1.8, 0.3, rz), 0.5, pc)
}

func xgnIloRefinery(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.07*a
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.04, 0.04, 1.96, 1.96, 0.06, false, yel)
	hz := 0.06 + 0.62*g
	xgnHall(m, 0.14, 0.14, 1.05, 1.86, 0.06, hz, xgnWall, c.Sec, pc)
	xgnRoofRim(m, 0.14, 0.14, 1.05, 1.86, hz, c.Sec)
	xgnWins(m, v3(0.3, 1.863, hz-0.24), v3(1, 0, 0), v3(0, 1, 0), 3, 0.24, 0.14, 0.09, xgnWin)
	hccEagle(m, Frame{v3(1.051, 1.45, hz*0.55), v3(0, 1, 0), v3(0, 0, 1), v3(1, 0, 0)}, 0.34, hccIloEagle)
	tp := v3(0.5, 0.62, hz)
	th := 0.75 + 0.15*a
	m.SetMat(MatPaint)
	m.LatheAxis(tp, v3(0, 0, 1), th, [][2]float64{{0, 0.34}, {0.1, 0.3}, {0.85, 0.3}, {1, 0.26}}, 16, xgnWall.Scale(1.05), false)
	m.LatheAxis(tp.Add(v3(0, 0, th)), v3(0, 0, 1), 0.2, [][2]float64{{0, 0.28}, {0.5, 0.24}, {1, 0.1}}, 16, c.Sec, true)
	m.LatheAxis(tp.Add(v3(0, 0, th*0.1)), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.31}, {1, 0.31}}, 16, yel, false)
	m.SetMat(MatFlat)
	for _, ang := range []float64{-0.2, 0.55, 1.3} {
		d := v3(math.Cos(ang), math.Sin(ang), 0)
		t := v3(-d.Y, d.X, 0)
		b := tp.Add(d.Mul(0.302))
		m.Glow(xgnTib, b.Add(t.Mul(-0.04)).Add(v3(0, 0, th*0.22)), b.Add(t.Mul(0.04)).Add(v3(0, 0, th*0.22)), b.Add(t.Mul(0.04)).Add(v3(0, 0, th*0.82)), b.Add(t.Mul(-0.04)).Add(v3(0, 0, th*0.82)))
	}
	xgnStack(m, tp.Add(v3(-0.05, 0.12, th+0.12)), 0.035, 0.3, hccGun, yel)
	m.GlowDot(xgnRed, tp.Add(v3(0.2, -0.1, th+0.12)), 0.03)
	m.SetMat(MatCut)
	m.Extrude(Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{1.05, 0.06}, {1.92, 0.06}, {1.92, 0.08}, {1.45, 0.28}, {1.05, 0.28}}, 0.45, 1.45, 0.01, hccConc.Scale(0.95), hccConc)
	m.SetMat(MatPaint)
	hccHazard(m, v3(1.9, 0.48, 0.081), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1), 0.94, 0.05, 6, yel, hccBlack)
	for _, y := range []float64{0.452, 1.448} {
		hccHazard(m, v3(1.47, y, 0.08), v3(1, 0, 0), v3(0, 0, 1), v3(0, math.Copysign(1, y-0.95), 0), 0.42, 0.05, 4, yel, hccBlack)
	}
	m.SetMat(MatGrate)
	m.Face(hexc(0x2a3a28), v3(1.1, 0.6, 0.283), v3(1.4, 0.6, 0.283), v3(1.4, 1.3, 0.283), v3(1.1, 1.3, 0.283))
	m.SetMat(MatFlat)
	m.Glow(xgnTib.Scale(0.7), v3(1.14, 0.66, 0.2815), v3(1.36, 0.66, 0.2815), v3(1.36, 1.24, 0.2815), v3(1.14, 1.24, 0.2815))
	m.SetMat(MatPaint)
	for _, y := range []float64{0.5, 1.4} {
		m.BevelBox(W.At(1.25, y, 0.28+0.35*g), 0.04, 0.04, 0.35*g, 0.01, yel.Scale(0.9), yel)
	}
	m.BevelBox(W.At(1.25, 0.95, 0.28+0.72*g), 0.06, 0.5, 0.04, 0.012, yel.Scale(0.9), yel)
	m.BevelBox(W.At(1.25, 0.95, 0.28+0.62*g), 0.07, 0.1, 0.06, 0.012, xgnWdk, c.Sec)
	m.SetMat(MatMetal)
	m.Tube(v3(1.25, 0.95, 0.28+0.56*g), v3(1.25, 0.95, 0.45), 0.008, 4, hccBlack)
	xgnPipe(m, []V3{v3(1.05, 0.62, 0.42), v3(0.85, 0.62, hz+0.15), v3(0.62, 0.62, hz+0.3)}, 0.06, c.Sec.Scale(1.1))
	for i, q := range [][2]float64{{1.38, 1.68}, {1.72, 1.68}} {
		p := v3(q[0], q[1], 0.06)
		xgnTank(m, p, 0.14, 0.42+0.08*a, xgnWall.Scale(0.95), yel)
		m.SetMat(MatFlat)
		m.Glow(xgnTib, p.Add(v3(0.1, 0.1, 0.08)), p.Add(v3(0.06, 0.14, 0.08)), p.Add(v3(0.06, 0.14, 0.3)), p.Add(v3(0.1, 0.1, 0.3)))
		m.SetMat(MatPaint)
		if i == 0 {
			xgnPipe(m, []V3{p.Add(v3(-0.13, -0.05, 0.3)), v3(1.05, 1.5, 0.36)}, 0.025, hccGun)
		}
	}
	xgnMast(m, v3(0.3, 1.6, hz), 0.5+0.1*a)
}

func xgnIloSilo(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.07*a
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.04, 0.04, 1.96, 1.96, 0.06, true, yel)
	type tk struct{ x, y, r, h float64 }
	tks := []tk{{0.58, 0.58, 0.42, 1.0 * g}, {0.55, 1.45, 0.34, 0.82 * g}, {1.45, 0.55, 0.34, 0.82 * g}}
	for i, t := range tks {
		p := v3(t.x, t.y, 0.06)
		xgnTank(m, p, t.r, t.h, ternRGB(i == 0, xgnWall, xgnWall.Scale(0.94)), yel)
		ang := math.Pi / 4
		if i == 1 {
			ang = 0.2
		} else if i == 2 {
			ang = 1.35
		}
		d := v3(math.Cos(ang), math.Sin(ang), 0)
		tt := v3(-d.Y, d.X, 0)
		b := p.Add(d.Mul(t.r * 1.005))
		m.SetMat(MatFlat)
		m.Face(hexc(0x1c2a1c), b.Add(tt.Mul(-0.05)).Add(v3(0, 0, t.h*0.12)), b.Add(tt.Mul(0.05)).Add(v3(0, 0, t.h*0.12)), b.Add(tt.Mul(0.05)).Add(v3(0, 0, t.h*0.8)), b.Add(tt.Mul(-0.05)).Add(v3(0, 0, t.h*0.8)))
		lv := 0.35 + 0.12*a
		b = b.Add(d.Mul(0.002))
		m.Glow(xgnTib, b.Add(tt.Mul(-0.04)).Add(v3(0, 0, t.h*0.14)), b.Add(tt.Mul(0.04)).Add(v3(0, 0, t.h*0.14)), b.Add(tt.Mul(0.04)).Add(v3(0, 0, t.h*lv)), b.Add(tt.Mul(-0.04)).Add(v3(0, 0, t.h*lv)))
		m.SetMat(MatPaint)
		m.SetMat(MatMetal)
		ld := v3(math.Cos(ang+0.5), math.Sin(ang+0.5), 0)
		lb := p.Add(ld.Mul(t.r + 0.03))
		lt := v3(-ld.Y, ld.X, 0).Mul(0.03)
		m.Tube(lb.Add(lt), lb.Add(lt).Add(v3(0, 0, t.h*0.95)), 0.006, 4, hccGun)
		m.Tube(lb.Sub(lt), lb.Sub(lt).Add(v3(0, 0, t.h*0.95)), 0.006, 4, hccGun)
		m.SetMat(MatPaint)
		m.LatheAxis(p.Add(v3(0, 0, t.h)), v3(0, 0, 1), 0.06, [][2]float64{{0, t.r * 0.3}, {1, t.r * 0.25}}, 8, c.Sec, true)
	}
	for _, t := range tks[1:] {
		pa := v3(tks[0].x, tks[0].y, tks[0].h*0.92)
		pb := v3(t.x, t.y, t.h+0.06)
		f := FrameAlong(pa, pb, v3(0, 0, 1))
		l := pb.Sub(pa).Len()
		m.SetMat(MatGrate)
		m.BevelBox(Frame{lerp3(pa, pb, 0.5), f.X, f.Y, f.Z}, l/2, 0.05, 0.01, 0.003, hccGun, hexc(0x4a4e4c))
		xgnRail(m, []V3{pa.Add(f.Y.Mul(0.05)), pb.Add(f.Y.Mul(0.05))}, 0.07, 0.12, yel)
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(1.45, 1.45, 0.22), 0.22, 0.22, 0.16, 0.02, c.Main, c.Main.Scale(1.08))
	m.Face(pc, v3(1.671, 1.3, 0.25), v3(1.671, 1.6, 0.25), v3(1.671, 1.6, 0.33), v3(1.671, 1.3, 0.33))
	hccHazard(m, v3(1.672, 1.25, 0.1), v3(0, 1, 0), v3(0, 0, 1), v3(1, 0, 0), 0.4, 0.05, 4, yel, hccBlack)
	xgnPipe(m, []V3{v3(1.3, 1.3, 0.3), v3(0.85, 0.85, 0.3)}, 0.04, c.Sec)
	xgnPipe(m, []V3{v3(1.25, 1.5, 0.2), v3(0.86, 1.5, 0.2)}, 0.035, c.Sec)
	xgnPipe(m, []V3{v3(1.5, 1.25, 0.2), v3(1.5, 0.86, 0.2)}, 0.035, c.Sec)
	xgnVent(m, v3(1.45, 1.45, 0.38), 0.1, 0.1)
	xgnFlag(m, v3(1.85, 1.85, 0.06), 0.8, pc)
}

func xgnIloCrane(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.07*a
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.04, 0.04, 1.96, 1.96, 0.06, true, yel)
	bp := v3(0.45, 1.45, 0.06)
	m.SetMat(MatCut)
	m.BevelBox(W.At(bp.X, bp.Y, 0.16), 0.3, 0.3, 0.1, 0.02, hccConc.Scale(0.9), hccConc)
	top := 2.0 * g
	hccLattice(m, bp.Add(v3(0, 0, 0.2)), v3(bp.X, bp.Y, top), 0.22, yel)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(bp.X, bp.Y, top), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.16}, {1, 0.16}}, 12, c.Sec, true)
	jd := v3(math.Cos(-0.78), math.Sin(-0.78), 0)
	jf := Frame{v3(bp.X, bp.Y, top+0.06), jd, v3(-jd.Y, jd.X, 0), v3(0, 0, 1)}
	m.BevelBox(jf.At(0.08, -0.17, 0.1), 0.1, 0.07, 0.1, 0.02, yel.Scale(0.9), yel)
	m.SetMat(MatGlass)
	m.BevelBox(jf.At(0.17, -0.17, 0.11), 0.02, 0.06, 0.07, 0.01, xgnGlass, xgnGlass)
	reach := 1.45 + 0.1*a
	hccLattice(m, jf.P(0, 0, 0.1), jf.P(reach, 0, 0.1), 0.13, yel)
	hccLattice(m, jf.P(0, 0, 0.1), jf.P(-0.55, 0, 0.1), 0.13, yel)
	m.SetMat(MatCut)
	m.BevelBox(jf.At(-0.45, 0, 0.0), 0.1, 0.1, 0.09, 0.015, hccConc.Scale(0.85), hccConc)
	m.SetMat(MatMetal)
	ap := jf.P(0, 0, 0.5)
	m.Tube(jf.P(0, -0.06, 0.16), ap, 0.012, 4, yel)
	m.Tube(jf.P(0, 0.06, 0.16), ap, 0.012, 4, yel)
	m.Tube(ap, jf.P(reach*0.75, 0, 0.17), 0.005, 3, hccBlack)
	m.Tube(ap, jf.P(-0.5, 0, 0.17), 0.005, 3, hccBlack)
	m.GlowDot(xgnRed, ap.Add(v3(0, 0, 0.03)), 0.025)
	tr := jf.P(reach*0.72, 0, 0.02)
	m.SetMat(MatPaint)
	m.BevelBox(Frame{tr, jf.X, jf.Y, jf.Z}, 0.05, 0.07, 0.025, 0.008, c.Sec, c.Sec)
	hk := v3(tr.X, tr.Y, 0.75)
	m.SetMat(MatMetal)
	m.Tube(tr, hk, 0.006, 3, hccBlack)
	m.BevelBox(W.At(hk.X, hk.Y, hk.Z-0.03), 0.03, 0.03, 0.03, 0.006, yel, yel)
	for i := 0; i < 3; i++ {
		m.BevelBox(W.At(hk.X, hk.Y, hk.Z-0.12-float64(i)*0.035).Yaw(0.4), 0.3, 0.03, 0.016, 0.004, hexc(0x7a6a5a), hexc(0x8a7a6a))
	}
	m.SetMat(MatPaint)
	of := W.At(1.4, 1.55, 0.06)
	m.BevelBox(of.At(0, 0, 0.17), 0.36, 0.2, 0.17, 0.015, c.Main, c.Sec)
	for x := -0.3; x <= 0.3; x += 0.1 {
		m.Groove(of.P(x, 0.201, 0.03), of.P(x, 0.201, 0.31), v3(0, 1, 0), 0.008, c.Main.Scale(0.7))
	}
	xgnWins(m, of.P(-0.25, 0.202, 0.15), v3(1, 0, 0), v3(0, 1, 0), 2, 0.3, 0.14, 0.09, xgnWin)
	m.Face(pc, of.P(0.361, -0.15, 0.24), of.P(0.361, 0.15, 0.24), of.P(0.361, 0.15, 0.3), of.P(0.361, -0.15, 0.3))
	for i := 0; i < 3+c.Age; i++ {
		m.BevelBox(W.At(1.5, 0.45+float64(i%3)*0.0, 0.08+float64(i)*0.035).Yaw(0.05*float64(i)), 0.32, 0.12, 0.016, 0.004, hexc(0x7a6a5a), hexc(0x8a7a6a))
	}
	xgnCrate(m, v3(0.75, 0.5, 0.06), 0.08, 0.3, hexc(0x6a7050))
	xgnCrate(m, v3(0.95, 0.78, 0.06), 0.07, -0.2, hexc(0x6a7050))
	xgnFlag(m, v3(1.8, 1.25, 0.06), 0.7, pc)
}

func xgnIloFactory(m *Mesh, c *SFBCtx, heavy bool) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.06*a
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.04, 0.04, s-0.04, s-0.04, 0.06, false, yel)
	x0, x1, y0, y1 := 0.18, s*0.66, 0.22, s-0.42
	H := 1.0 * g
	if heavy {
		H = 1.28 * g
	}
	wall, roof := xgnWall, c.Sec
	m.SetMat(MatPaint)
	prof := [][2]float64{{x0, 0.06}, {x1, 0.06}, {x1, H * 0.8}, {x1 - 0.28, H}, {x0 + 0.15, H}, {x0, H * 0.9}}
	m.Extrude(W, prof, y0, y1, 0.03, wall, wall.Scale(1.04))
	m.Extrude(W, [][2]float64{{x1 - 0.3, H - 0.01}, {x0 + 0.12, H - 0.01}, {x0 + 0.12, H + 0.05}, {x1 - 0.36, H + 0.05}}, y0+0.06, y1-0.06, 0.012, roof, roof)
	m.Extrude(W, [][2]float64{{x1 + 0.005, H * 0.8}, {x1 - 0.285, H + 0.005}, {x1 - 0.31, H - 0.03}, {x1 - 0.02, H*0.8 - 0.03}}, y0+0.04, y1-0.04, 0.008, roof.Scale(1.1), roof.Scale(1.1))
	dk := wall.Scale(0.68)
	for _, z := range []float64{H * 0.35, H * 0.62} {
		m.Groove(v3(x0+0.05, y1+0.001, z), v3(x1-0.05, y1+0.001, z), v3(0, 1, 0), 0.018, dk)
	}
	for x := x0 + 0.3; x < x1-0.1; x += 0.4 {
		m.Groove(v3(x, y1+0.001, 0.08), v3(x, y1+0.001, H*0.88), v3(0, 1, 0), 0.012, dk)
	}
	m.BevelBox(W.At((x0+x1)/2, y1+0.006, H*0.74), (x1-x0)/2-0.05, 0.012, 0.03, 0.006, pc, pc)
	m.BevelBox(W.At(x1+0.006, y0+0.12, H*0.7), 0.012, 0.08, 0.03, 0.006, pc, pc)
	m.BevelBox(W.At(x1+0.006, y1-0.12, H*0.7), 0.012, 0.08, 0.03, 0.006, pc, pc)
	dw := (y1 - y0) * 0.36
	dh := H * 0.62
	df := Frame{v3(x1, (y0+y1)/2, 0.06), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	xgnShutter(m, df, dw, dh, yel)
	hccEagle(m, Frame{df.P(0, 0.004, dh+0.2*g), df.X, df.Z, df.Y}, 0.32, hccIloEagle)
	xgnWins(m, v3(x0+0.25, y1+0.004, H*0.45), v3(1, 0, 0), v3(0, 1, 0), int((x1-x0-0.4)/0.3), 0.3, 0.18, 0.1, xgnWin)
	m.SetMat(MatCut)
	m.Extrude(W, [][2]float64{{x1, 0.06}, {s - 0.08, 0.06}, {s - 0.08, 0.075}, {x1 + 0.25, 0.13}, {x1, 0.13}}, y0+0.1, y1-0.1, 0.01, hccConc.Scale(0.92), hccConc.Scale(0.98))
	m.SetMat(MatPaint)
	for i := 0; i < 3; i++ {
		x := x1 + 0.3 + float64(i)*0.22
		if x > s-0.2 {
			break
		}
		for _, d := range []float64{-1, 1} {
			yc := (y0 + y1) / 2
			m.Face(yel, v3(x, yc, 0.112), v3(x-0.12, yc+d*0.3, 0.112), v3(x-0.06, yc+d*0.3, 0.112), v3(x+0.06, yc, 0.112))
		}
	}
	ng := 1
	if heavy {
		ng = 2
	}
	gz := H * 0.95
	for k := 0; k < ng; k++ {
		gx := s - 0.22 - float64(k)*0.55
		if !heavy {
			gx = x1 + 0.55
		}
		for _, y := range []float64{y0 + 0.02, y1 - 0.02} {
			m.BevelBox(W.At(gx, y, 0.06+gz/2), 0.04, 0.04, gz/2, 0.01, yel.Scale(0.9), yel)
			m.BevelBox(W.At(gx, y, 0.08), 0.08, 0.08, 0.02, 0.006, xgnWdk, xgnWdk)
			hccHazard(m, v3(gx+0.042, y-0.04, 0.12), v3(0, 1, 0), v3(0, 0, 1), v3(1, 0, 0), 0.08, 0.25, 3, yel, hccBlack)
		}
		m.BevelBox(W.At(gx, (y0+y1)/2, 0.06+gz+0.05), 0.06, (y1-y0)/2+0.03, 0.05, 0.012, yel.Scale(0.9), yel)
		for _, y := range []float64{y0 + 0.02, y1 - 0.02} {
			m.BevelBox(W.At((gx+x1-0.2)/2, y, 0.06+gz+0.05), (gx-x1+0.2)/2, 0.03, 0.03, 0.008, yel.Scale(0.85), yel)
		}
		ty := (y0+y1)/2 + 0.25*math.Sin(a+float64(k))
		m.BevelBox(W.At(gx, ty, 0.06+gz-0.02), 0.09, 0.1, 0.05, 0.012, xgnWdk, roof)
		m.SetMat(MatMetal)
		ap := v3(gx, ty, 0.06+gz-0.06)
		el := ap.Add(v3(0.12, 0.05, -0.28))
		hd := el.Add(v3(-0.06, -0.05, -0.18))
		m.Tube(ap, el, 0.022, 6, hccGun)
		m.Tube(el, hd, 0.018, 6, hccGun)
		m.Sphere(el.X, el.Y, el.Z, 0.03, 6, yel)
		m.GlowDot(hexc(0x80d0ff), hd, 0.025)
		m.SetMat(MatPaint)
	}
	if heavy {
		cf := W.At(x1+0.55, (y0+y1)/2, 0.14)
		m.BevelBox(cf.At(0, 0, 0.12), 0.36, 0.26, 0.1, 0.03, hccIloPaint, hccIloPaint)
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			m.BevelBox(cf.At(0, d*0.33, 0.07), 0.4, 0.07, 0.07, 0.03, hccTrack, hccTrack)
		}
		m.SetMat(MatPaint)
	}
	rz := H + 0.05
	for i := 0; i < 2+c.Age/2; i++ {
		xgnVent(m, v3(x0+0.45+float64(i)*0.38, y0+0.35, rz), 0.13, 0.12)
	}
	xgnStack(m, v3(x0+0.3, y1-0.3, rz), 0.06, 0.45+0.1*a, hccGun, yel)
	if heavy || c.Age >= 2 {
		xgnStack(m, v3(x0+0.5, y1-0.3, rz), 0.05, 0.38+0.1*a, hccGun, yel)
	}
	m.SetMat(MatFlat)
	m.Glow(c.Glow.Scale(0.8), v3(x0+0.2, (y0+y1)/2-0.3, rz+0.003), v3(x1-0.4, (y0+y1)/2-0.3, rz+0.003), v3(x1-0.4, (y0+y1)/2-0.22, rz+0.003), v3(x0+0.2, (y0+y1)/2-0.22, rz+0.003))
	m.SetMat(MatPaint)
	xgnMast(m, v3(x0+0.25, y0+0.2, rz), 0.6+0.15*a)
	xgnFlag(m, v3(x1-0.45, y1-0.15, rz), 0.6, pc)
	for i := 0; i < 1+ternI(heavy, 1, 0); i++ {
		p := v3(x0+0.45+float64(i)*0.7, s-0.22, 0.06)
		m.SetMat(MatCut)
		m.LatheAxis(p, v3(0, 0, 1), 0.04, [][2]float64{{0, 0.16}, {1, 0.15}}, 12, hexc(0x6e6e68), true)
		m.SetMat(MatPaint)
		m.LatheAxis(p.Add(v3(0, 0, 0.1)), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.06}, {0.5, 0.11}, {1, 0.05}}, 10, xgnWall, true)
		m.GlowDot(hexc(0x80d0ff), p.Add(v3(0, 0, 0.09)), 0.025)
	}
}

func xgnIloAirfield(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.06*a
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.04, 0.04, s-0.04, s-0.04, 0.06, true, yel)
	m.SetMat(MatCut)
	m.BevelBox(W.At(2.4, 1.85, 0.09), 1.5, 1.45, 0.03, 0.02, hexc(0x7e7e78), hexc(0x84847e))
	for _, q := range [][2]float64{{1.72, 1.05}, {3.12, 1.05}, {1.72, 2.6}, {3.12, 2.6}} {
		xgnPadH(m, v3(q[0], q[1], 0.12), 0.58, yel, pc)
	}
	m.SetMat(MatMetal)
	var arch [][2]float64
	for i := 0; i <= 10; i++ {
		t := math.Pi * float64(i) / 10
		arch = append(arch, [2]float64{0.6 + math.Cos(t)*0.46, 0.06 + math.Sin(t)*0.6*g})
	}
	m.Extrude(W, arch, 1.25, 3.85, 0.02, hexc(0x8c9088), xgnWall.Scale(0.9))
	for y := 1.45; y < 3.8; y += 0.3 {
		for k := 0; k < 10; k++ {
			p0, p1 := arch[k], arch[k+1]
			n := v3((p0[0]+p1[0])/2-0.6, 0, (p0[1]+p1[1])/2-0.06).Norm()
			m.Groove(v3(p0[0], y, p0[1]).Add(n.Mul(0.004)), v3(p1[0], y, p1[1]).Add(n.Mul(0.004)), n, 0.014, xgnWdk)
		}
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(0.6, 3.86, 0.06+0.25*g), 0.34, 0.012, 0.25*g, 0.006, xgnWdk, xgnWdk)
	hccHazard(m, v3(0.26, 3.875, 0.06+0.5*g), v3(1, 0, 0), v3(0, 0, 1), v3(0, 1, 0), 0.68, 0.05, 6, yel, hccBlack)
	m.Face(pc, v3(1.065, 1.5, 0.3), v3(1.065, 3.6, 0.3), v3(1.065, 3.6, 0.36), v3(1.065, 1.5, 0.36))
	tp := v3(0.55, 0.6, 0.06)
	m.BevelBox(W.At(tp.X, tp.Y, 0.25), 0.36, 0.36, 0.19, 0.03, xgnWall, c.Sec)
	xgnWins(m, v3(tp.X+0.362, tp.Y-0.25, 0.25), v3(0, 1, 0), v3(1, 0, 0), 3, 0.18, 0.1, 0.07, xgnWin)
	th := 1.1 + 0.2*a
	m.LatheAxis(v3(tp.X, tp.Y, 0.44), v3(0, 0, 1), th, [][2]float64{{0, 0.2}, {1, 0.16}}, 10, xgnWall.Scale(1.04), false)
	m.LatheAxis(v3(tp.X, tp.Y, 0.44+th*0.5), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.19}, {1, 0.19}}, 10, yel, false)
	m.SetMat(MatGlass)
	m.LatheAxis(v3(tp.X, tp.Y, 0.44+th), v3(0, 0, 1), 0.2, [][2]float64{{0, 0.24}, {1, 0.3}}, 10, xgnGlass, false)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(tp.X, tp.Y, 0.64+th), v3(0, 0, 1), 0.07, [][2]float64{{0, 0.32}, {0.6, 0.32}, {1, 0.16}}, 10, c.Sec, true)
	rp := v3(tp.X, tp.Y, 0.74+th)
	m.SetMat(MatMetal)
	m.Tube(rp, rp.Add(v3(0, 0, 0.12)), 0.02, 6, hccGun)
	m.BevelBox(W.At(rp.X, rp.Y, rp.Z+0.14).Yaw(0.7+a*0.5), 0.04, 0.26, 0.06, 0.01, hexc(0xb0b2ac), hexc(0xc0c2bc))
	m.GlowDot(xgnRed, rp.Add(v3(0, 0, 0.22)), 0.03)
	for i := 0; i < 2+c.Age; i++ {
		p := v3(3.75-float64(i)*0.3, 3.72, 0.06)
		m.SetMat(MatPaint)
		m.LatheAxis(p, v3(0, 0, 1), 0.3, [][2]float64{{0, 0.12}, {0.9, 0.12}, {1, 0.08}}, 10, xgnWall, true)
		m.LatheAxis(p.Add(v3(0, 0, 0.18)), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.123}, {1, 0.123}}, 10, yel, false)
	}
	m.SetMat(MatMetal)
	ws := v3(3.85, 0.2, 0.06)
	m.Tube(ws, ws.Add(v3(0, 0, 0.6)), 0.012, 4, hccGun)
	m.SetMat(MatCloth)
	m.LatheAxis(ws.Add(v3(0, 0, 0.58)), v3(-0.6, 0.6, -0.2).Norm(), 0.3, [][2]float64{{0, 0.04}, {1, 0.02}}, 6, hexc(0xe86020), false)
	xgnFlag(m, v3(1.05, 0.25, 0.06), 0.8, pc)
}

func xgnIloArmory(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.06*a
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.04, 0.04, s-0.04, s-0.04, 0.06, true, yel)
	x0, x1, y0, y1 := 0.25, 2.1, 0.25, 2.2
	H := 0.75 * g
	base := [][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
	top := polyInset(base, 0.22)
	sec := func(p [][2]float64) [][2]float64 {
		out := make([][2]float64, len(p))
		for i, q := range p {
			out[i] = [2]float64{q[0], q[1]}
		}
		return out
	}
	m.SetMat(MatCut)
	m.LoftF(hccUpFrame(v3(0, 0, 0.06)), []float64{0, H}, [][][2]float64{sec(base), sec(top)}, hccConc.Scale(0.95), true)
	m.SetMat(MatPaint)
	sl := func(t float64, x float64) V3 {
		return v3(x, y1-0.22*t, 0.06+H*t)
	}
	m.Face(pc, sl(0.7, x0+0.25), sl(0.7, x1-0.25), sl(0.8, x1-0.25), sl(0.8, x0+0.25))
	for x := x0 + 0.4; x < x1-0.2; x += 0.4 {
		n := v3(0, 1, 0.22/H).Norm()
		m.Groove(sl(0.02, x).Add(n.Mul(0.003)), sl(0.95, x).Add(n.Mul(0.003)), n, 0.014, hccConc.Scale(0.6))
	}
	gx0, gx1 := x0+0.3, x1-0.3
	gy0, gy1 := y0+0.3, y1-0.3
	gz := 0.06 + H
	m.SetMat(MatGlass)
	ridge := gz + 0.32*g
	ym := (gy0 + gy1) / 2
	m.Face(hexc(0x4a7ea0), v3(gx0, gy0, gz), v3(gx1, gy0, gz), v3(gx1, ym, ridge), v3(gx0, ym, ridge))
	m.Face(hexc(0x5a8eb0), v3(gx0, gy1, gz), v3(gx1, gy1, gz), v3(gx1, ym, ridge), v3(gx0, ym, ridge))
	m.Face(hexc(0x3a6e90), v3(gx1, gy0, gz), v3(gx1, gy1, gz), v3(gx1, ym, ridge))
	m.SetMat(MatMetal)
	for x := gx0; x <= gx1+0.01; x += (gx1 - gx0) / 5 {
		m.Tube(v3(x, gy0, gz), v3(x, ym, ridge), 0.01, 4, c.Sec)
		m.Tube(v3(x, gy1, gz), v3(x, ym, ridge), 0.01, 4, c.Sec)
	}
	m.Tube(v3(gx0, ym, ridge), v3(gx1, ym, ridge), 0.014, 4, c.Sec)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(x1+0.02, 1.0, 0.06+0.3*g), 0.14, 0.42, 0.3*g, 0.02, xgnWall, c.Sec)
	xgnShutter(m, Frame{v3(x1+0.16, 1.0, 0.06), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.3, 0.45*g, yel)
	hccEagle(m, Frame{v3(x1+0.165, 1.0, 0.06+0.56*g), v3(0, 1, 0), v3(0, 0, 1), v3(1, 0, 0)}, 0.26, hccIloEagle)
	m.BevelBox(W.At(2.45, 2.45, 0.06+0.42), 0.4, 0.4, 0.025, 0.01, c.Sec, c.Sec.Scale(1.1))
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{2.1, 2.1}, {2.8, 2.1}, {2.1, 2.8}, {2.8, 2.8}} {
		m.Tube(v3(q[0], q[1], 0.06), v3(q[0], q[1], 0.46), 0.02, 4, hccGun)
	}
	for i := 0; i < 3+c.Age; i++ {
		xgnCrate(m, v3(2.3+float64(i%2)*0.3, 2.3+float64(i/2%2)*0.3, 0.06+float64(i/4)*0.14), 0.07, 0.1*float64(i), hexc(0x5e6648))
	}
	m.SetMat(MatMetal)
	for i := 0; i < 3; i++ {
		p := v3(0.6+float64(i)*0.35, 2.6, 0.12)
		m.BevelBox(W.At(p.X, p.Y, 0.08), 0.12, 0.1, 0.02, 0.006, hccGun, hccGun)
		m.LatheAxis(p.Add(v3(-0.14, 0, 0.03)), v3(1, 0, 0), 0.3, [][2]float64{{0, 0.025}, {0.8, 0.03}, {1, 0.0}}, 8, ternRGB(i%2 == 0, xgnWall, hccIloPaint), true)
	}
	xgnStack(m, v3(x0+0.18, y0+0.18, 0.06+H*0.15), 0.05, 0.6+0.1*a, hccGun, yel)
	xgnMast(m, v3(x0+0.35, y1-0.3, gz), 0.6+0.15*a)
	xgnFlag(m, v3(0.2, 2.7, 0.06), 0.8, pc)
}

func xgnBigDish(m *Mesh, p, d V3, r float64, col RGB) {
	d = d.Norm()
	f := FrameAlong(p, p.Add(d), v3(0, 0, 1))
	m.SetMat(MatMetal)
	m.LatheAxis(p.Sub(d.Mul(r*0.05)), d, r*0.36, [][2]float64{{0, r * 0.06}, {0.3, r * 0.5}, {0.7, r * 0.85}, {1, r}}, 20, col, true)
	m.LatheAxis(p.Add(d.Mul(r*0.31)), d, r*0.02, [][2]float64{{0, r * 1.0}, {1, r * 1.01}}, 20, col.Scale(0.8), false)
	fp := p.Add(d.Mul(r * 0.95))
	for i := 0; i < 3; i++ {
		a := float64(i) * 2 * math.Pi / 3
		q := p.Add(d.Mul(r * 0.3)).Add(f.Y.Mul(math.Cos(a) * r * 0.9)).Add(f.Z.Mul(math.Sin(a) * r * 0.9))
		m.Tube(q, fp, r*0.015, 4, hccGun)
	}
	m.LatheAxis(fp.Sub(d.Mul(r*0.06)), d, r*0.12, [][2]float64{{0, r * 0.06}, {1, r * 0.03}}, 8, hccGun, true)
	m.LatheAxis(p, d.Mul(-1), r*0.25, [][2]float64{{0, r * 0.12}, {1, r * 0.08}}, 8, hccGun, true)
	m.SetMat(MatPaint)
}

func xgnIloUplink(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.06*a
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.04, 0.04, s-0.04, s-0.04, 0.06, true, yel)
	hz := 0.06 + 0.6*g
	xgnHall(m, 0.25, 0.25, 2.55, 2.55, 0.06, hz, xgnWall, c.Sec, pc)
	xgnRoofRim(m, 0.25, 0.25, 2.55, 2.55, hz, c.Sec)
	xgnWins(m, v3(2.553, 0.45, hz-0.25), v3(0, 1, 0), v3(1, 0, 0), 6, 0.33, 0.2, 0.1, xgnWin)
	xgnWins(m, v3(0.45, 2.553, hz-0.25), v3(1, 0, 0), v3(0, 1, 0), 6, 0.33, 0.2, 0.1, xgnWin)
	xgnShutter(m, Frame{v3(2.55, 1.4, 0.06), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.25, 0.3, yel)
	bp := v3(1.35, 1.35, hz)
	m.LatheAxis(bp, v3(0, 0, 1), 0.3, [][2]float64{{0, 0.6}, {0.4, 0.55}, {1, 0.42}}, 16, c.Sec, true)
	m.LatheAxis(bp.Add(v3(0, 0, 0.08)), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.585}, {1, 0.575}}, 16, yel, false)
	yaw := 0.8 + 0.3*a
	dd := v3(math.Cos(yaw)*0.75, math.Sin(yaw)*0.75, 1)
	yf := W.At(bp.X, bp.Y, bp.Z+0.3).Yaw(yaw)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(yf.At(0, d*0.32, 0.22), 0.1, 0.05, 0.24, 0.02, xgnWall, xgnWall)
	}
	dp := v3(bp.X, bp.Y, bp.Z+0.62)
	xgnBigDish(m, dp, dd, 1.15+0.05*a, hexc(0xd0d2cc))
	for i, q := range [][2]float64{{3.35, 0.65}, {3.35, 3.35}, {0.65, 3.35}} {
		p := v3(q[0], q[1], 0.06)
		m.SetMat(MatCut)
		m.BevelBox(W.At(p.X, p.Y, 0.12), 0.2, 0.2, 0.06, 0.015, hccConc.Scale(0.9), hccConc)
		m.SetMat(MatMetal)
		m.Tube(p.Add(v3(0, 0, 0.18)), p.Add(v3(0, 0, 0.5)), 0.03, 6, hccGun)
		xgnDish(m, p.Add(v3(0, 0, 0.52)), v3(math.Cos(float64(i)), math.Sin(float64(i)), 1.4), 0.32, hexc(0xc4c6c0))
	}
	for i := 0; i < 2+c.Age/2; i++ {
		xgnMast(m, v3(0.4+float64(i)*0.25, 0.4, hz), 0.7+0.15*float64(i)+0.1*a)
	}
	m.GlowDot(c.Glow, v3(2.56, 2.56, hz+0.05), 0.05)
	m.SetMat(MatGrate)
	m.Face(hexc(0x3a3e3c), v3(2.6, 0.65, 0.0615), v3(3.3, 0.65, 0.0615), v3(3.3, 0.75, 0.0615), v3(2.6, 0.75, 0.0615))
	m.Face(hexc(0x3a3e3c), v3(0.65, 2.6, 0.0615), v3(0.75, 2.6, 0.0615), v3(0.75, 3.3, 0.0615), v3(0.65, 3.3, 0.0615))
	m.SetMat(MatPaint)
	xgnFlag(m, v3(2.4, 0.35, hz), 0.6, pc)
}

func xgnIloTech(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.06*a
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.04, 0.04, 2.96, 2.96, 0.06, true, yel)
	hz := 0.06 + 0.6*g
	xgnHall(m, 0.2, 0.2, 2.35, 2.05, 0.06, hz, xgnWall, c.Sec, pc)
	xgnRoofRim(m, 0.2, 0.2, 2.35, 2.05, hz, c.Sec)
	m.SetMat(MatFlat)
	m.Glow(c.Glow, v3(2.353, 0.35, hz-0.3), v3(2.353, 1.9, hz-0.3), v3(2.353, 1.9, hz-0.22), v3(2.353, 0.35, hz-0.22))
	xgnWins(m, v3(2.354, 0.4, 0.2), v3(0, 1, 0), v3(1, 0, 0), 5, 0.3, 0.18, 0.12, xgnWin)
	hccEagle(m, Frame{v3(2.355, 1.12, hz-0.1), v3(0, 1, 0), v3(0, 0, 1), v3(1, 0, 0)}, 0.3, hccIloEagle)
	dc := v3(1.05, 1.05, hz)
	r := 0.72 + 0.04*a
	m.LatheAxis(dc, v3(0, 0, 1), 0.12, [][2]float64{{0, r + 0.08}, {1, r + 0.05}}, 20, c.Sec, true)
	n0 := len(m.cur.F)
	m.SetMat(MatFlat)
	m.LatheAxis(dc.Add(v3(0, 0, 0.12)), v3(0, 0, 1), 0.04, [][2]float64{{0, r + 0.02}, {1, r + 0.02}}, 20, c.Glow, false)
	hccGlowFrom(m, n0)
	m.SetMat(MatCeramic)
	var dp [][2]float64
	for i := 0; i <= 8; i++ {
		t := float64(i) / 8 * math.Pi / 2
		dp = append(dp, [2]float64{math.Sin(t), r * math.Cos(t)})
	}
	dp[8][1] = 0.001
	m.LatheAxis(dc.Add(v3(0, 0, 0.16)), v3(0, 0, 1), r, dp, 20, hexc(0xe4e6e2), true)
	m.SetMat(MatFlat)
	yaw := 0.6 + 0.4*a
	dd := v3(math.Cos(yaw), math.Sin(yaw), 0)
	tt := v3(-dd.Y, dd.X, 0)
	for k := 1; k < 8; k++ {
		t0, t1 := float64(k-1)/8*math.Pi/2, float64(k)/8*math.Pi/2
		p0 := dc.Add(v3(0, 0, 0.16+r*math.Sin(t0))).Add(dd.Mul(r * math.Cos(t0) * 1.005))
		p1 := dc.Add(v3(0, 0, 0.16+r*math.Sin(t1))).Add(dd.Mul(r * math.Cos(t1) * 1.005))
		w := 0.08
		m.Face(hexc(0x1a2430), p0.Add(tt.Mul(-w)), p0.Add(tt.Mul(w)), p1.Add(tt.Mul(w)), p1.Add(tt.Mul(-w)))
	}
	m.SetMat(MatPaint)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(1.3, 2.4, 0.06+0.02), 0.9, 0.33, 0.02, 0.01, xgnWdk, xgnWdk)
	m.SetMat(MatGlass)
	ah := 0.45 * g
	m.Extrude(Frame{v3(1.3, 2.05, 0.08), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{0, 0}, {0.65, 0}, {0.65, ah * 0.6}, {0, ah}}, -0.85, 0.85, 0.01, hexc(0x4a7ea0), hexc(0x5a8eb0))
	m.SetMat(MatMetal)
	for x := 0.45; x <= 2.16; x += 0.285 {
		m.Tube(v3(x, 2.7, 0.08), v3(x, 2.7, 0.08+ah*0.6), 0.012, 4, c.Sec)
		m.Tube(v3(x, 2.7, 0.08+ah*0.6), v3(x, 2.05, 0.08+ah), 0.012, 4, c.Sec)
	}
	m.SetMat(MatPaint)
	for i := 0; i < 2; i++ {
		p := v3(2.0, 0.45+float64(i)*0.35, hz)
		m.BevelBox(W.At(p.X, p.Y, p.Z+0.08), 0.14, 0.14, 0.08, 0.02, xgnWall.Scale(0.9), xgnWdk)
		m.SetMat(MatGrate)
		m.LatheAxis(p.Add(v3(0, 0, 0.16)), v3(0, 0, 1), 0.01, [][2]float64{{0, 0.1}, {1, 0.1}}, 10, hexc(0x3a3e3c), true)
		m.SetMat(MatPaint)
	}
	sp := v3(2.0, 1.75, hz)
	m.SetMat(MatMetal)
	m.LatheAxis(sp, v3(0, 0, 1), 0.9+0.2*a, [][2]float64{{0, 0.06}, {0.3, 0.04}, {1, 0.008}}, 6, hccGun, true)
	for i := 0; i < 3; i++ {
		z := sp.Z + 0.3 + float64(i)*0.18
		m.Torus(v3(sp.X, sp.Y, z), v3(0, 0, 1), 0.08-0.015*float64(i), 0.008, 10, 4, c.Glow)
	}
	m.GlowDot(xgnRed, sp.Add(v3(0, 0, 0.92+0.2*a)), 0.03)
	xgnFlag(m, v3(0.35, 1.85, hz), 0.6, pc)
}

func xgnIloCmdPost(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.06*a
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.04, 0.04, 3.96, 3.96, 0.06, true, yel)
	base := [][2]float64{{0.3, 0.3}, {3.3, 0.3}, {3.3, 3.3}, {0.3, 3.3}}
	H0 := 0.45
	m.SetMat(MatCut)
	m.LoftF(hccUpFrame(v3(0, 0, 0.06)), []float64{0, H0}, [][][2]float64{base, polyInset(base, 0.2)}, hccConc.Scale(0.95), true)
	m.SetMat(MatPaint)
	for _, t := range []float64{0.3, 0.65} {
		z := 0.06 + H0*t
		m.Groove(v3(3.3-0.2*t, 0.45, z), v3(3.3-0.2*t, 3.15, z), v3(1, 0, 0.44).Norm(), 0.016, hccConc.Scale(0.6))
		m.Groove(v3(0.45, 3.3-0.2*t, z), v3(3.15, 3.3-0.2*t, z), v3(0, 1, 0.44).Norm(), 0.016, hccConc.Scale(0.6))
	}
	z1 := 0.06 + H0
	hz := z1 + 0.75*g
	xgnHall(m, 0.75, 0.75, 2.75, 2.75, z1, hz, xgnWall, c.Sec, pc)
	xgnRoofRim(m, 0.75, 0.75, 2.75, 2.75, hz, c.Sec)
	m.SetMat(MatFlat)
	m.Glow(c.Glow, v3(2.753, 0.9, hz-0.3), v3(2.753, 2.6, hz-0.3), v3(2.753, 2.6, hz-0.18), v3(2.753, 0.9, hz-0.18))
	m.Glow(c.Glow, v3(0.9, 2.753, hz-0.3), v3(2.6, 2.753, hz-0.3), v3(2.6, 2.753, hz-0.18), v3(0.9, 2.753, hz-0.18))
	m.SetMat(MatPaint)
	hccEagle(m, Frame{v3(2.755, 1.75, z1+0.25), v3(0, 1, 0), v3(0, 0, 1), v3(1, 0, 0)}, 0.42, hccIloEagle)
	m.BevelBox(W.At(3.35, 1.75, 0.06+0.22), 0.12, 0.34, 0.22, 0.02, xgnWall, c.Sec)
	xgnShutter(m, Frame{v3(3.47, 1.75, 0.06), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.22, 0.32, yel)
	m.SetMat(MatCloth)
	exuHDSandbags(m, v3(3.6, 0.6, 0.06), v3(3.6, 1.3, 0.06), 3, xgnSand)
	exuHDSandbags(m, v3(3.6, 2.2, 0.06), v3(3.6, 2.9, 0.06), 3, xgnSand)
	m.SetMat(MatPaint)
	rp := v3(1.55, 1.55, hz)
	m.LatheAxis(rp, v3(0, 0, 1), 0.5+0.1*a, [][2]float64{{0, 0.24}, {0.3, 0.16}, {1, 0.14}}, 12, c.Sec, true)
	m.LatheAxis(rp.Add(v3(0, 0, 0.15)), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.2}, {1, 0.2}}, 12, yel, false)
	rz := rp.Z + 0.5 + 0.1*a
	rf := W.At(rp.X, rp.Y, rz+0.3).Yaw(2.3 + 0.5*a)
	m.SetMat(MatMetal)
	m.BevelBox(rf.At(0, 0, -0.22), 0.1, 0.1, 0.08, 0.02, hccGun, hccGun)
	for i := -3; i <= 3; i++ {
		t := float64(i) / 3
		y := t * 0.85
		x := -0.12 * (1 - t*t)
		m.BevelBox(rf.At(x, y, 0).Yaw(-t*0.35), 0.02, 0.13, 0.3, 0.008, hexc(0xb8bab4), hexc(0xc8cac4))
	}
	m.Tube(rf.P(-0.05, -0.85, -0.3), rf.P(-0.05, 0.85, -0.3), 0.015, 4, hccGun)
	m.Tube(rf.P(-0.05, -0.85, 0.3), rf.P(-0.05, 0.85, 0.3), 0.015, 4, hccGun)
	m.Tube(rf.P(0, 0, -0.22), rf.P(0.35, 0, 0.0), 0.02, 4, hccGun)
	m.GlowDot(xgnRed, rf.P(0.36, 0, 0.0), 0.03)
	m.SetMat(MatPaint)
	xgnDish(m, v3(2.4, 2.4, hz+0.1), v3(0.6, 0.5, 1), 0.3, hexc(0xc4c6c0))
	m.SetMat(MatMetal)
	m.Tube(v3(2.4, 2.4, hz), v3(2.4, 2.4, hz+0.1), 0.03, 6, hccGun)
	for i := 0; i < 1+c.Age; i++ {
		xgnMast(m, v3(0.9, 2.2-float64(i)*0.3, hz), 0.6+0.12*float64(i))
	}
	xgnVent(m, v3(2.35, 1.0, hz), 0.18, 0.14)
	xgnFlag(m, v3(0.95, 0.95, hz), 0.8, pc)
}

func xgnIloSonic(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.06*a
	yel := c.Acc
	W := WorldFrame()
	o := v3(0.5, 0.5, 0)
	oct := secOctC(0.92, 0.92, 0.26)
	m.SetMat(MatCut)
	m.LoftF(hccUpFrame(o), []float64{0, 0.14, 0.2}, [][][2]float64{oct, oct, polyInset(oct, 0.08)}, hccConc, true)
	m.SetMat(MatPaint)
	hccHazard(m, v3(0.962, 0.35, 0.03), v3(0, 1, 0), v3(0, 0, 1), v3(1, 0, 0), 0.3, 0.07, 3, yel, hccBlack)
	h := 0.55 * g
	m.LatheAxis(o.Add(v3(0, 0, 0.2)), v3(0, 0, 1), h, [][2]float64{{0, 0.16}, {0.2, 0.12}, {1, 0.1}}, 10, xgnWall, true)
	m.LatheAxis(o.Add(v3(0, 0, 0.2+h*0.5)), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.125}, {1, 0.12}}, 10, yel, false)
	pz := 0.2 + h
	yf := W.At(o.X, o.Y, pz).Yaw(0.5)
	m.BevelBox(yf.At(0, 0, 0.04), 0.12, 0.16, 0.04, 0.015, c.Sec, c.Sec)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(yf.At(0, d*0.2, 0.14), 0.06, 0.025, 0.12, 0.01, c.Sec, c.Sec)
	}
	dir := yf.X.Mul(1).Add(v3(0, 0, 0.35)).Norm()
	dc := yf.P(0.02, 0, 0.2)
	m.SetMat(MatMetal)
	m.LatheAxis(dc.Sub(dir.Mul(0.12)), dir, 0.2, [][2]float64{{0, 0.08}, {0.5, 0.22}, {1, 0.33}}, 16, xgnWall.Scale(1.05), false)
	m.LatheAxis(dc.Sub(dir.Mul(0.125)), dir, 0.02, [][2]float64{{0, 0.09}, {1, 0.09}}, 12, c.Sec, true)
	n0 := len(m.cur.F)
	m.SetMat(MatFlat)
	for i, rr := range []float64{0.14, 0.22, 0.3} {
		m.Torus(dc.Sub(dir.Mul(0.1-float64(i)*0.06)), dir, rr*0.9, 0.012, 14, 4, c.Glow)
	}
	hccGlowFrom(m, n0)
	m.SetMat(MatMetal)
	m.LatheAxis(dc.Sub(dir.Mul(0.1)), dir, 0.2, [][2]float64{{0, 0.05}, {0.7, 0.03}, {1, 0.045}}, 8, hccGun, true)
	m.GlowDot(c.Glow, dc.Add(dir.Mul(0.11)), 0.04)
	m.SetMat(MatPaint)
	m.Face(c.PC, yf.P(-0.121, -0.1, 0.02), yf.P(-0.121, 0.1, 0.02), yf.P(-0.121, 0.1, 0.06), yf.P(-0.121, -0.1, 0.06))
}

func xgnIloWatch(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.06*a
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.06, 0.06, 0.94, 0.94, 0.05, false, yel)
	ph := 1.0 * g
	m.SetMat(MatMetal)
	var tops, bots []V3
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		b := v3(0.5+q[0]*0.36, 0.5+q[1]*0.36, 0.05)
		t := v3(0.5+q[0]*0.2, 0.5+q[1]*0.2, ph)
		m.Tube(b, t, 0.025, 6, c.Sec)
		m.BevelBox(W.At(b.X, b.Y, 0.08), 0.05, 0.05, 0.03, 0.01, hccConc, hccConc)
		tops, bots = append(tops, t), append(bots, b)
	}
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		for _, f := range []float64{0.15, 0.55} {
			p0 := lerp3(bots[i], tops[i], f)
			p1 := lerp3(bots[j], tops[j], f+0.4)
			q0 := lerp3(bots[j], tops[j], f)
			q1 := lerp3(bots[i], tops[i], f+0.4)
			m.Tube(p0, p1, 0.01, 4, c.Sec)
			m.Tube(q0, q1, 0.01, 4, c.Sec)
		}
	}
	m.Tube(v3(0.86, 0.45, 0.05), v3(0.7, 0.45, ph), 0.007, 4, hccGun)
	m.Tube(v3(0.86, 0.55, 0.05), v3(0.7, 0.55, ph), 0.007, 4, hccGun)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(0.5, 0.5, ph+0.02), 0.3, 0.3, 0.025, 0.008, c.Sec, c.Sec)
	m.BevelBox(W.At(0.5, 0.5, ph+0.18), 0.24, 0.24, 0.14, 0.025, hccIloPaint, hccIloPaint)
	m.BevelBox(W.At(0.5, 0.5, ph+0.34), 0.28, 0.28, 0.02, 0.008, c.Sec, c.Sec.Scale(1.1))
	m.SetMat(MatFlat)
	for _, d := range [][2]float64{{1, 0}, {0, 1}} {
		n := v3(d[0], d[1], 0)
		t := v3(-d[1], d[0], 0)
		p := v3(0.5, 0.5, ph+0.21).Add(n.Mul(0.243))
		m.Face(hccBlack, p.Add(t.Mul(-0.18)), p.Add(t.Mul(0.18)), p.Add(t.Mul(0.18)).Add(v3(0, 0, 0.04)), p.Add(t.Mul(-0.18)).Add(v3(0, 0, 0.04)))
		m.Face(pc, p.Add(t.Mul(-0.2)).Add(v3(0, 0, -0.1)), p.Add(t.Mul(0.2)).Add(v3(0, 0, -0.1)), p.Add(t.Mul(0.2)).Add(v3(0, 0, -0.07)), p.Add(t.Mul(-0.2)).Add(v3(0, 0, -0.07)))
	}
	gz := ph + 0.36
	gf := W.At(0.5, 0.5, gz).Yaw(0.45)
	m.SetMat(MatPaint)
	m.LatheAxis(gf.O, v3(0, 0, 1), 0.06, [][2]float64{{0, 0.1}, {1, 0.08}}, 10, xgnWdk, true)
	m.BevelBox(gf.At(0.02, 0, 0.11), 0.09, 0.08, 0.05, 0.015, hccIloPaint, hccIloPaint)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.Tube(gf.P(0.1, d*0.035, 0.12), gf.P(0.36, d*0.035, 0.12), 0.012, 6, hccGun)
		m.Tube(gf.P(0.3, d*0.035, 0.12), gf.P(0.37, d*0.035, 0.12), 0.018, 6, hccGun)
	}
	lp := v3(0.28, 0.72, ph+0.38)
	m.LatheAxis(lp, v3(1, 0.6, -0.3).Norm(), 0.06, [][2]float64{{0, 0.035}, {1, 0.045}}, 8, hccGun, true)
	m.GlowDot(hexc(0xfff4d0), lp.Add(v3(1, 0.6, -0.3).Norm().Mul(0.065)), 0.04)
	m.SetMat(MatCloth)
	exuHDSandbags(m, v3(0.12, 0.88, 0.05), v3(0.88, 0.88, 0.05), 2, xgnSand)
}

func xgnIloGuardian(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.05*a
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	o := v3(1, 1, 0)
	oct := secOctC(1.8, 1.8, 0.5)
	m.SetMat(MatCut)
	m.LoftF(hccUpFrame(o), []float64{0, 0.25, 0.32}, [][][2]float64{oct, polyInset(oct, 0.12), polyInset(oct, 0.18)}, hccConc, true)
	m.SetMat(MatPaint)
	hccHazard(m, v3(1.88, 0.75, 0.32), v3(0, 1, 0), v3(-0.12, 0, 0.25).Norm(), v3(1, 0, 0.45).Norm(), 0.5, 0.18, 5, yel, hccBlack)
	hccHazard(m, v3(0.75, 1.88, 0.32), v3(1, 0, 0), v3(0, -0.12, 0.25).Norm(), v3(0, 1, 0.45).Norm(), 0.5, 0.18, 5, yel, hccBlack)
	tz := 0.32
	m.LatheAxis(o.Add(v3(0, 0, tz)), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.5}, {1, 0.46}}, 16, c.Sec, true)
	yaw := 0.55
	tf := W.At(o.X, o.Y, tz+0.08).Yaw(yaw)
	plan := [][2]float64{{-0.42, -0.34}, {0.2, -0.36}, {0.42, -0.18}, {0.42, 0.18}, {0.2, 0.36}, {-0.42, 0.34}, {-0.5, 0.2}, {-0.5, -0.2}}
	up := Frame{tf.O, v3(0, 0, 1), tf.X, tf.Y}
	th := 0.32 * g
	m.LoftF(up, []float64{0, th * 0.6, th}, [][][2]float64{polyInset(plan, 0.02), plan, polyInset(plan, 0.08)}, hccIloPaint, true)
	for _, d := range []float64{-1, 1} {
		m.Face(pc, tf.P(-0.4, d*0.351, th*0.35), tf.P(0.18, d*0.361, th*0.35), tf.P(0.18, d*0.361, th*0.55), tf.P(-0.4, d*0.351, th*0.55))
		m.SetMat(MatMetal)
		for i := 0; i < 3; i++ {
			p := tf.P(0.25+float64(i)*0.04, d*(0.3-float64(i)*0.04), th*0.9)
			m.Tube(p, p.Add(tf.X.Mul(0.03)).Add(tf.Y.Mul(d*0.05)).Add(v3(0, 0, 0.04)), 0.014, 6, hccGun)
		}
		m.SetMat(MatPaint)
	}
	hccEagle(m, Frame{tf.P(-0.12, 0, th+0.001), tf.Y.Mul(-1), tf.X, v3(0, 0, 1)}, 0.18, hccIloEagle)
	m.BevelBox(tf.At(-0.58, 0, th*0.5), 0.1, 0.25, th*0.32, 0.02, xgnWdk, hccIloPaint.Scale(0.9))
	m.BevelBox(tf.At(0.45, 0, th*0.5), 0.06, 0.13, 0.1, 0.02, hccIloPaint.Scale(0.8), hccIloPaint)
	m.SetMat(MatMetal)
	g0 := tf.P(0.5, 0, th*0.5)
	L := 0.95 + 0.1*a
	m.LatheAxis(g0, tf.X, 0.15, [][2]float64{{0, 0.06}, {1, 0.05}}, 12, hccGun, true)
	m.Tube(g0, g0.Add(tf.X.Mul(L)), 0.032, 12, hccGun)
	m.LatheAxis(g0.Add(tf.X.Mul(L*0.45)), tf.X, 0.12, [][2]float64{{0, 0.035}, {0.2, 0.048}, {0.8, 0.048}, {1, 0.035}}, 12, hccGun.Scale(1.15), true)
	mb := Frame{g0.Add(tf.X.Mul(L + 0.04)), tf.X, tf.Y, tf.Z}
	m.BevelBox(mb, 0.05, 0.05, 0.04, 0.01, hccGun.Scale(1.1), hccGun.Scale(1.2))
	m.SetMat(MatPaint)
	m.GlowDot(xgnRed, tf.P(-0.3, -0.25, th+0.05), 0.025)
}

func xgnGDIAA(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	a := float64(c.Age)
	g := 1 + 0.05*a
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.06, 0.06, 1.94, 1.94, 0.06, true, yel)
	m.SetMat(MatCut)
	m.BevelBox(W.At(1, 1, 0.16), 0.6, 0.6, 0.1, 0.04, hccConc.Scale(0.95), hccConc)
	m.SetMat(MatPaint)
	m.Face(pc, v3(1.601, 0.6, 0.12), v3(1.601, 1.4, 0.12), v3(1.601, 1.4, 0.18), v3(1.601, 0.6, 0.18))
	m.Face(pc, v3(0.6, 1.601, 0.12), v3(1.4, 1.601, 0.12), v3(1.4, 1.601, 0.18), v3(0.6, 1.601, 0.18))
	m.LatheAxis(v3(1, 1, 0.26), v3(0, 0, 1), 0.25*g, [][2]float64{{0, 0.34}, {0.3, 0.26}, {1, 0.22}}, 12, c.Sec, true)
	m.LatheAxis(v3(1, 1, 0.3), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.315}, {1, 0.31}}, 12, yel, false)
	pz := 0.26 + 0.25*g
	yf := W.At(1, 1, pz+0.12).Yaw(0.4)
	m.BevelBox(yf.At(-0.02, 0, -0.04), 0.2, 0.26, 0.08, 0.02, hccIloPaint, hccIloPaint)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(yf.At(0, d*0.2, 0.06), 0.13, 0.07, 0.12, 0.025, hccIloPaint.Scale(1.05), hccIloPaint.Scale(1.05))
		gf := yf.At(0.05, d*0.2, 0.08).Pitch(0.75)
		m.SetMat(MatMetal)
		for _, dy := range []float64{-0.035, 0.035} {
			for _, dz := range []float64{-0.035, 0.035} {
				p := gf.P(0.1, dy, dz)
				m.Tube(p, gf.P(0.55+0.05*a, dy, dz), 0.013, 6, hccGun)
				m.LatheAxis(gf.P(0.5+0.05*a, dy, dz), gf.X, 0.08, [][2]float64{{0, 0.02}, {1, 0.02}}, 6, hccGun.Scale(0.8), true)
			}
		}
		m.SetMat(MatPaint)
		hccHazard(m, yf.P(-0.13, d*0.271, 0.0), yf.X, yf.Z, yf.Y.Mul(d), 0.26, 0.05, 3, yel, hccBlack)
	}
	m.SetMat(MatMetal)
	rp := yf.P(-0.22, 0, 0.05)
	m.Tube(rp, rp.Add(v3(0, 0, 0.22)), 0.02, 6, hccGun)
	xgnDish(m, rp.Add(v3(0, 0, 0.24)), yf.X.Mul(-0.3).Add(v3(0, 0, 1)), 0.16, hexc(0xc4c6c0))
	xgnCrate(m, v3(0.35, 1.6, 0.06), 0.08, 0.2, hexc(0x5e6648))
	xgnCrate(m, v3(0.55, 1.72, 0.06), 0.07, -0.3, hexc(0x5e6648))
	m.SetMat(MatCloth)
	exuHDSandbags(m, v3(1.75, 0.3, 0.06), v3(1.75, 0.9, 0.06), 2, xgnSand)
	exuHDSandbags(m, v3(0.3, 1.85, 0.06), v3(1.0, 1.85, 0.06), 2, xgnSand)
}

func xgnQuonset(m *Mesh, p V3, l, r float64, body, end RGB, glass bool) {
	m.SetMat(MatMetal)
	if glass {
		m.SetMat(MatGlass)
	}
	prof := [][2]float64{}
	for i := 0; i <= 8; i++ {
		a := math.Pi * float64(i) / 8
		prof = append(prof, [2]float64{-math.Cos(a) * r, math.Sin(a) * r})
	}
	f := Frame{p, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	n0 := len(m.cur.F)
	m.Extrude(Frame{p.Add(v3(-l/2, 0, 0)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, prof, 0, l, 0.0, body, end)
	if glass {
		hccAlpha(m, n0, 0.55)
	}
	m.SetMat(MatPaint)
	for k := 0; k <= int(l/0.3); k++ {
		x := -l/2 + float64(k)*l/float64(int(l/0.3))
		var prev V3
		for i := 0; i <= 8; i++ {
			a := math.Pi * float64(i) / 8
			q := f.P(x, -math.Cos(a)*(r+0.008), math.Sin(a)*(r+0.008))
			if i > 0 {
				m.Tube(prev, q, 0.012, 4, end.Scale(0.8))
			}
			prev = q
		}
	}
}

func xgnIloFarm(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.05, 0.05, s-0.05, s-0.05, 0.05, true, yel)
	n := 2
	if c.Age >= 2 {
		n = 3
	}
	for i := 0; i < n; i++ {
		y := 0.62 + float64(i)*0.82
		if n == 2 {
			y = 0.9 + float64(i)*0.95
		}
		p := v3(1.55, y, 0.05)
		m.SetMat(MatCloth)
		for _, dy := range []float64{-0.16, 0, 0.16} {
			m.BevelBox(W.At(p.X, y+dy, 0.09), 0.85, 0.045, 0.04, 0.01, hexc(0x4a3a2a), hexc(0x4a3a2a))
			for k := 0; k < 5; k++ {
				x := p.X - 0.72 + float64(k)*0.36
				m.Sphere(x, y+dy, 0.16, 0.07, 6, hexc(0x4c9a36).Scale(0.9+0.1*float64((k+i)%3)))
			}
		}
		m.SetMat(MatFlat)
		m.Glow(hexc(0xd8b0ff), v3(p.X-0.85, y-0.02, 0.36), v3(p.X+0.85, y-0.02, 0.36), v3(p.X+0.85, y+0.02, 0.36), v3(p.X-0.85, y+0.02, 0.36))
		xgnQuonset(m, p, 1.9, 0.36, hexc(0x9ec8d0), xgnWdk, true)
		m.SetMat(MatPaint)
		m.BevelBox(W.At(p.X+0.96, y, 0.2), 0.02, 0.12, 0.15, 0.006, xgnWdk, xgnWdk)
		m.Face(pc, v3(p.X+0.985, y-0.2, 0.3), v3(p.X+0.985, y+0.2, 0.3), v3(p.X+0.985, y+0.2, 0.34), v3(p.X+0.985, y-0.2, 0.34))
	}
	xgnHall(m, 0.12, 0.2, 0.52, 1.3, 0.05, 0.5, xgnWall, c.Sec, pc)
	xgnRoofRim(m, 0.12, 0.2, 0.52, 1.3, 0.5, c.Sec)
	xgnWins(m, v3(0.522, 0.35, 0.3), v3(0, 1, 0), v3(1, 0, 0), 3, 0.3, 0.14, 0.08, xgnWin)
	xgnTank(m, v3(0.32, 1.85, 0.05), 0.24, 0.75, hexc(0x8ab4c8), yel)
	xgnTank(m, v3(0.32, 2.45, 0.05), 0.2, 0.6, hexc(0x8ab4c8), yel)
	for i := 0; i < n; i++ {
		y := 0.62 + float64(i)*0.82
		if n == 2 {
			y = 0.9 + float64(i)*0.95
		}
		xgnPipe(m, []V3{v3(0.52, math.Min(1.2, y), 0.3), v3(0.62, y, 0.3), v3(0.62, y, 0.12)}, 0.025, hexc(0x5c88a0))
	}
	m.SetMat(MatGlass)
	for _, y := range []float64{0.45, 0.95} {
		f := W.At(0.32, y, 0.62).Pitch(-0.35)
		m.BevelBox(f, 0.16, 0.2, 0.01, 0.004, hexc(0x1e3460), hexc(0x2a4a80))
		m.SetMat(MatMetal)
		m.Tube(v3(0.32, y, 0.53), v3(0.32, y, 0.6), 0.012, 4, hccGun)
		m.SetMat(MatGlass)
	}
	m.SetMat(MatPaint)
	xgnFlag(m, v3(0.2, 0.25, 0.5), 0.45, pc)
	xgnLamp(m, v3(2.9, 0.15, 0.25), v3(1, 0, 0))
}

func xgnIloDock(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	h := 0.22
	xgnPad(m, 0.05, 0.05, 1.2, s-0.05, h, false, yel)
	xgnPad(m, 1.2, 0.05, s-0.05, 0.75, h, true, yel)
	xgnPad(m, 1.2, s-0.75, s-0.05, s-0.05, h, true, yel)
	m.SetMat(MatPaint)
	for _, y := range []float64{0.75, s - 0.75} {
		d := 1.0
		if y > 1.5 {
			d = -1
		}
		hccHazard(m, v3(1.2, y+d*0.001, h-0.07), v3(1, 0, 0), v3(0, 0, 1), v3(0, d, 0), s-1.25, 0.07, 12, yel, hccBlack)
		for _, x := range []float64{1.5, 2.1, 2.7} {
			m.SetMat(MatMetal)
			m.LatheAxis(v3(x, y-d*0.08, h), v3(0, 0, 1), 0.07, [][2]float64{{0, 0.035}, {0.6, 0.03}, {1, 0.045}}, 8, hccGun, true)
		}
		m.SetMat(MatPaint)
	}
	m.SetMat(MatMetal)
	for _, y := range []float64{1.2, 1.8} {
		m.BevelBox(W.At(1.9, y, 0.015), 0.7, 0.025, 0.012, 0.004, hccConc.Scale(0.6), hccConc.Scale(0.7))
	}
	hz := 0.85 + 0.1*a
	xgnHall(m, 0.15, 0.4, 1.15, 2.6, h, hz, xgnWall, c.Sec, pc)
	xgnRoofRim(m, 0.15, 0.4, 1.15, 2.6, hz, c.Sec)
	xgnShutter(m, Frame{v3(1.15, 1.5, h), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.45, 0.5, yel)
	hccEagle(m, Frame{v3(1.155, 1.5, hz-0.13), v3(0, 1, 0), v3(0, 0, 1), v3(1, 0, 0)}, 0.2, hccIloEagle)
	for _, y := range []float64{0.8, 1.5, 2.2} {
		xgnVent(m, v3(0.6, y, hz), 0.14, 0.1)
	}
	xgnHall(m, 2.2, 0.15, 2.85, 0.6, h, h+0.42, xgnWall, c.Sec, pc)
	m.SetMat(MatGlass)
	m.BevelBox(W.At(2.525, 0.375, h+0.5), 0.3, 0.2, 0.08, 0.02, xgnGlass, xgnGlass.Scale(1.3))
	m.SetMat(MatPaint)
	m.BevelBox(W.At(2.525, 0.375, h+0.6), 0.34, 0.24, 0.02, 0.008, c.Sec, c.Sec)
	xgnMast(m, v3(2.7, 0.3, h+0.62), 0.45)
	xgnTank(m, v3(2.6, 2.6, h), 0.17, 0.45, xgnWall.Scale(1.05), yel)
	xgnTank(m, v3(2.15, 2.62, h), 0.15, 0.4, xgnWall.Scale(1.05), yel)
	arcIloDockCrane(m, c, h)
	if c.Age >= 1 {
		m.SetMat(MatPaint)
		hull := [][2]float64{{-0.42, 0.1}, {0.36, 0.1}, {0.48, 0.2}, {0.4, 0.3}, {-0.42, 0.3}}
		m.Extrude(W.At(1.95, 1.5, 0), hull, -0.3, 0.3, 0.02, hccIloPaint, hccIloPaint.Scale(1.05))
		m.SetMat(MatCloth)
		m.BevelBox(W.At(1.95, 1.5, 0.08), 0.46, 0.33, 0.05, 0.03, hexc(0x2a2a28), hexc(0x2a2a28))
		if c.Age >= 2 {
			m.SetMat(MatPaint)
			m.BevelBox(W.At(1.7, 1.5, 0.38), 0.14, 0.18, 0.08, 0.02, hccIloPaint, hccIloPaint)
			m.SetMat(MatGlass)
			m.BevelBox(W.At(1.83, 1.5, 0.4), 0.02, 0.15, 0.04, 0.008, xgnGlass, xgnGlass)
		}
	}
	m.SetMat(MatPaint)
	for _, p := range []V3{v3(2.9, 0.7, h), v3(2.9, s-0.7, h)} {
		m.SetMat(MatMetal)
		m.Tube(p, p.Add(v3(0, 0, 0.3)), 0.012, 4, hccGun)
		m.GlowDot(ternRGB(p.Y < 1.5, xgnRed, hexc(0x40ff60)), p.Add(v3(0, 0, 0.32)), 0.03)
	}
	m.SetMat(MatPaint)
	xgnFlag(m, v3(0.3, 0.55, hz), 0.5, pc)
}

func xgnIloIon(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	yel, pc := c.Acc, c.PC
	glow := c.Glow
	W := WorldFrame()
	cx, cy := s/2, s/2
	oct := func(r float64) [][2]float64 {
		out := make([][2]float64, 8)
		for i := 0; i < 8; i++ {
			an := (float64(i) + 0.5) * math.Pi / 4
			out[i] = [2]float64{cx + math.Cos(an)*r, cy + math.Sin(an)*r}
		}
		return out
	}
	m.SetMat(MatCut)
	m.ExtrudeZ(W, oct(3.95), 0, 0.12, 0.03, hccConc.Scale(0.92), hccConc)
	m.ExtrudeZ(W, oct(3.2), 0.12, 0.26, 0.03, hccConc.Scale(0.95), hccConc.Scale(1.03))
	m.SetMat(MatPaint)
	for _, q := range [][2]float64{{0.5, -0.5}, {0.5, 0.5}} {
		an := math.Atan2(q[1], q[0])
		d := v3(math.Cos(an), math.Sin(an), 0)
		t := v3(-d.Y, d.X, 0)
		p := v3(cx, cy, 0).Add(d.Mul(3.2 * math.Cos(math.Pi/8))).Add(t.Mul(-1.1)).Add(v3(0, 0, 0.26))
		hccHazard(m, p.Add(d.Mul(-0.12)), t, d, v3(0, 0, 1), 2.2, 0.1, 16, yel, hccBlack)
	}
	n0 := len(m.cur.F)
	m.SetMat(MatFlat)
	for i := 0; i < 4; i++ {
		an := float64(i)*math.Pi/2 + math.Pi/4
		d := v3(math.Cos(an), math.Sin(an), 0)
		t := v3(-d.Y, d.X, 0).Mul(0.05)
		p0 := v3(cx, cy, 0.262).Add(d.Mul(1.3))
		p1 := v3(cx, cy, 0.262).Add(d.Mul(2.65))
		m.Face(glow, p0.Sub(t), p1.Sub(t), p1.Add(t), p0.Add(t))
	}
	hccGlowFrom(m, n0)
	for i := 0; i < 4; i++ {
		an := float64(i)*math.Pi/2 + math.Pi/4
		p := v3(cx+math.Cos(an)*2.85, cy+math.Sin(an)*2.85, 0.26)
		m.SetMat(MatPaint)
		m.BevelBox(W.At(p.X, p.Y, p.Z+0.15), 0.3, 0.3, 0.15, 0.04, xgnWall, xgnWall.Scale(1.05))
		m.SetMat(MatMetal)
		ph := 1.5 + 0.12*a
		m.LatheAxis(p.Add(v3(0, 0, 0.3)), v3(0, 0, 1), ph, [][2]float64{{0, 0.16}, {0.1, 0.12}, {0.9, 0.09}, {1, 0.04}}, 10, hccGun.Scale(1.4), false)
		for k := 0; k < 4; k++ {
			n1 := len(m.cur.F)
			m.SetMat(MatFlat)
			z := p.Z + 0.55 + float64(k)*ph*0.2
			m.LatheAxis(v3(p.X, p.Y, z), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.17}, {1, 0.17}}, 10, glow.Scale(0.75+0.08*a), true)
			hccGlowFrom(m, n1)
		}
		m.GlowDot(glow, p.Add(v3(0, 0, 0.3+ph+0.05)), 0.07)
	}
	b0, b1 := cx-1.25, cx+1.25
	xgnHall(m, b0, b0, b1, b1, 0.26, 1.15, xgnWall, c.Sec, pc)
	xgnHall(m, b0+0.3, b0+0.3, b1-0.3, b1-0.3, 1.15, 1.85, xgnWall.Scale(1.04), c.Sec, RGB{})
	xgnRoofRim(m, b0, b0, b1, b1, 1.15, c.Sec)
	m.SetMat(MatGlass)
	m.BevelBox(W.At(b1+0.005, cy, 0.85), 0.012, 1.0, 0.1, 0.006, xgnGlass, xgnGlass)
	m.BevelBox(W.At(cx, b1+0.005, 0.85), 1.0, 0.012, 0.1, 0.006, xgnGlass, xgnGlass)
	m.SetMat(MatFlat)
	m.Glow(glow, v3(b1-0.295, cy-0.8, 1.55), v3(b1-0.295, cy+0.8, 1.55), v3(b1-0.295, cy+0.8, 1.62), v3(b1-0.295, cy-0.8, 1.62))
	m.Glow(glow, v3(cx-0.8, b1-0.295, 1.55), v3(cx+0.8, b1-0.295, 1.55), v3(cx+0.8, b1-0.295, 1.62), v3(cx-0.8, b1-0.295, 1.62))
	m.SetMat(MatPaint)
	hccEagle(m, Frame{v3(b1+0.012, cy, 0.5), v3(0, 1, 0), v3(0, 0, 1), v3(1, 0, 0)}, 0.42, hccIloEagle)
	xgnShutter(m, Frame{v3(cx+0.55, b1, 0.26), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.3, 0.38, yel)
	for _, p := range []V3{v3(b0+0.2, b1-0.2, 1.15), v3(b1-0.2, b0+0.2, 1.15)} {
		xgnVent(m, p, 0.12, 0.12)
	}
	tz := 1.85
	th := 2.6 + 0.15*a
	m.SetMat(MatPaint)
	m.LoftF(hccUpFrame(v3(cx, cy, tz)), []float64{0, 0.15, th * 0.5, th}, [][][2]float64{secOctC(1.3, 1.3, 0.4), secOctC(1.2, 1.2, 0.36), secOctC(0.85, 0.85, 0.26), secOctC(0.62, 0.62, 0.2)}, xgnWall.Scale(1.06), true)
	for _, d := range []float64{-1, 1} {
		m.Groove(v3(cx+0.6-0.02, cy+d*0.25, tz+0.2), v3(cx+0.31, cy+d*0.18, tz+th-0.1), v3(1, 0, 0), 0.02, xgnWdk)
	}
	m.Face(pc, v3(cx+0.57, cy-0.3, tz+0.5), v3(cx+0.57, cy+0.3, tz+0.5), v3(cx+0.55, cy+0.28, tz+0.62), v3(cx+0.55, cy-0.28, tz+0.62))
	for k := 0; k < 3; k++ {
		z := tz + 0.5 + float64(k)*th*0.27
		r := 0.64 - float64(k)*0.08
		m.SetMat(MatMetal)
		m.Torus(v3(cx, cy, z), v3(0, 0, 1), r, 0.05, 16, 6, hccGun.Scale(1.3))
		n1 := len(m.cur.F)
		m.SetMat(MatFlat)
		m.LatheAxis(v3(cx, cy, z-0.025), v3(0, 0, 1), 0.05, [][2]float64{{0, r + 0.04}, {1, r + 0.04}}, 16, glow, false)
		hccGlowFrom(m, n1)
	}
	top := v3(cx, cy, tz+th)
	m.SetMat(MatMetal)
	m.LatheAxis(top, v3(0, 0, 1), 0.25, [][2]float64{{0, 0.3}, {1, 0.4}}, 12, hccGun.Scale(1.2), true)
	dr := 1.45
	m.LatheAxis(top.Add(v3(0, 0, 0.2)), v3(0, 0, 1), 0.48, [][2]float64{{0, 0.25}, {0.3, dr * 0.55}, {0.7, dr * 0.88}, {1, dr}}, 24, hexc(0xd4d6d0), true)
	m.LatheAxis(top.Add(v3(0, 0, 0.66)), v3(0, 0, 1), 0.04, [][2]float64{{0, dr + 0.02}, {1, dr + 0.03}}, 24, hccGun.Scale(1.3), false)
	n2 := len(m.cur.F)
	m.SetMat(MatFlat)
	for _, rr := range []float64{0.55, 0.95} {
		m.LatheAxis(top.Add(v3(0, 0, 0.2+0.48*(rr/dr)*0.9+0.01)), v3(0, 0, 1), 0.012, [][2]float64{{0, rr}, {1, rr}}, 20, glow.Scale(0.8), false)
	}
	hccGlowFrom(m, n2)
	fp := top.Add(v3(0, 0, 1.55))
	m.SetMat(MatMetal)
	for i := 0; i < 3; i++ {
		an := float64(i)*2*math.Pi/3 + 0.3
		q := top.Add(v3(math.Cos(an)*dr*0.85, math.Sin(an)*dr*0.85, 0.62))
		m.Tube(q, fp, 0.035, 5, hccGun.Scale(1.2))
	}
	m.LatheAxis(fp.Add(v3(0, 0, -0.12)), v3(0, 0, 1), 0.3, [][2]float64{{0, 0.1}, {0.6, 0.12}, {1, 0.03}}, 10, hccGun, true)
	m.GlowDot(glow, fp.Add(v3(0, 0, 0.2)), 0.08+0.02*a)
	if c.Age >= 2 {
		n3 := len(m.cur.F)
		m.LatheAxis(fp.Add(v3(0, 0, 0.3)), v3(0, 0, 1), 0.4+0.1*a, [][2]float64{{0, 0.06}, {1, 0.02}}, 8, hexc(0xa0e0ff), false)
		hccGlowFrom(m, n3)
		hccAlpha(m, n3, 0.5)
	}
	xgnDish(m, v3(b0+0.3, b0+0.3, 1.85), v3(0.4, 0.6, 1), 0.35, hexc(0xc8cac4))
	xgnMast(m, v3(b0+0.5, b1-0.5, 1.85), 0.9)
	xgnMast(m, v3(b1-0.5, b0+0.5, 1.85), 0.7)
	for _, p := range []V3{v3(b1+0.35, b0-0.2, 0.26), v3(b0-0.2, b1+0.35, 0.26)} {
		xgnFlag(m, p, 1.1, pc)
	}
	for _, p := range []V3{v3(b1+0.25, cy-0.6, 0.26), v3(b1+0.25, cy+0.6, 0.26)} {
		xgnLamp(m, p.Add(v3(0, 0, 0.2)), v3(1, 0, 0))
	}
}

func xgnIloPen(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.05, 0.05, s-0.05, 1.45, 0.05, false, yel)
	m.SetMat(MatCloth)
	m.BevelBox(W.At(s/2, 2.2, 0.015), s/2-0.08, 0.72, 0.015, 0.01, hexc(0x6e5a3e), hexc(0x7a6444))
	xgnQuonset(m, v3(1.35, 0.78, 0.05), 2.2, 0.62, xgnWall.Scale(1.05), xgnWdk, false)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(2.46, 0.78, 0.3), 0.02, 0.26, 0.25, 0.008, pc, pc)
	hccHazard(m, v3(2.475, 0.48, 0.57), v3(0, 1, 0), v3(0, 0, 1), v3(1, 0, 0), 0.6, 0.06, 6, yel, hccBlack)
	xgnVent(m, v3(1.0, 0.78, 0.66), 0.1, 0.08)
	xgnVent(m, v3(1.7, 0.78, 0.66), 0.1, 0.08)
	xgnTank(m, v3(0.4, 2.45, 0.03), 0.22, 1.0, xgnWall, yel)
	m.SetMat(MatMetal)
	m.Tube(v3(0.4, 2.45, 1.0), v3(0.85, 2.05, 0.45), 0.03, 6, hccGun)
	xgnRail(m, []V3{v3(0.12, 1.5, 0.03), v3(0.12, 2.88, 0.03), v3(2.88, 2.88, 0.03), v3(2.88, 1.5, 0.03)}, 0.22, 0.32, hccGun.Scale(1.4))
	xgnRail(m, []V3{v3(2.88, 1.5, 0.03), v3(2.88, 1.75, 0.03)}, 0.22, 0.2, yel)
	m.SetMat(MatMetal)
	m.BevelBox(W.At(1.5, 2.7, 0.08), 0.35, 0.07, 0.05, 0.01, hccGun.Scale(1.3), hexc(0x4a7aa0))
	m.SetMat(MatCloth)
	for i, p := range []V3{v3(2.2, 2.2, 0.03), v3(2.45, 2.22, 0.03), v3(2.32, 2.18, 0.19)} {
		_ = i
		m.BevelBox(W.At(p.X, p.Y, p.Z+0.08), 0.12, 0.16, 0.08, 0.03, hexc(0xc8b060), hexc(0xd8c070))
	}
	xgnCrate(m, v3(0.9, 1.75, 0.03), 0.09, 0.3, hccIloPaint)
	xgnFlag(m, v3(0.2, 0.2, 0.05), 0.7, pc)
	xgnLamp(m, v3(2.9, 1.45, 0.4), v3(1, 0, 0))
	arcIloPenStock(m, c)
}

func xgnIloSubHQ(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.04, 0.04, s-0.04, s-0.04, 0.06, true, yel)
	hz := 0.95 + 0.08*a
	xgnHall(m, 0.2, 0.2, 1.7, 2.3, 0.06, hz, xgnWall, c.Sec, pc)
	xgnRoofRim(m, 0.2, 0.2, 1.7, 2.3, hz, c.Sec)
	xgnHall(m, 0.4, 0.4, 1.3, 1.4, hz, hz+0.45, xgnWall.Scale(1.04), c.Sec, RGB{})
	m.SetMat(MatGlass)
	m.BevelBox(W.At(1.3, 0.9, hz+0.25), 0.012, 0.42, 0.1, 0.006, xgnGlass, xgnGlass)
	m.SetMat(MatPaint)
	xgnWins(m, v3(1.703, 0.4, hz-0.35), v3(0, 1, 0), v3(1, 0, 0), 5, 0.36, 0.22, 0.11, xgnWin)
	hccEagle(m, Frame{v3(0.95, 2.306, hz-0.25), v3(1, 0, 0), v3(0, 0, 1), v3(0, 1, 0)}, 0.3, hccIloEagle)
	xgnShutter(m, Frame{v3(1.7, 1.75, 0.06), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.22, 0.32, yel)
	xgnDish(m, v3(0.85, 0.9, hz+0.45), v3(0.6, 0.5, 1), 0.38, hexc(0xc8cac4))
	xgnMast(m, v3(0.5, 1.3, hz+0.45), 0.8+0.1*a)
	xgnMast(m, v3(1.5, 2.1, hz), 0.6)
	gy0, gy1 := 2.45, 3.85
	m.SetMat(MatPaint)
	for _, x := range []float64{0.3, 1.6} {
		for _, y := range []float64{gy0, gy1} {
			m.BevelBox(W.At(x, y, 0.06+0.65), 0.06, 0.06, 0.65, 0.015, xgnWdk, xgnWdk)
		}
	}
	m.BevelBox(W.At(0.95, (gy0+gy1)/2, 1.4), 0.75, (gy1-gy0)/2+0.08, 0.05, 0.015, c.Sec, c.Sec.Scale(1.08))
	hccHazard(m, v3(1.71, gy0-0.05, 1.35), v3(0, 1, 0), v3(0, 0, 1), v3(1, 0, 0), gy1-gy0+0.1, 0.1, 10, yel, hccBlack)
	for _, y := range []float64{gy0 + 0.25, gy1 - 0.25} {
		hccLattice(m, v3(0.95, y, 0.06), v3(0.95, y, 1.3), 0.1, yel)
	}
	hccLattice(m, v3(0.95, gy0+0.2, 1.1), v3(0.95, gy1-0.2, 1.1), 0.08, yel)
	if c.Age >= 1 {
		m.SetMat(MatPaint)
		bf := W.At(0.95, (gy0+gy1)/2, 0.95)
		m.BevelBox(bf, 0.28, 0.3, 0.18, 0.05, hccIloPaint, hccIloPaint.Scale(1.05))
		m.SetMat(MatGlass)
		m.BevelBox(bf.At(0.27, 0, 0.04), 0.02, 0.18, 0.05, 0.01, xgnGlass, xgnGlass)
		m.SetMat(MatPaint)
		for _, d := range []float64{-1, 1} {
			hip := bf.P(0, d*0.2, -0.15)
			kn := hip.Add(v3(0.12, d*0.04, -0.35))
			an := v3(hip.X, hip.Y+d*0.06, 0.12)
			m.HDLimb(hip, kn, v3(1, 0, 0), 0.1, 0.12, 0.09, 0.1, 0.07, 0.08, 0.02, hccIloPaint)
			m.HDLimb(kn, an, v3(1, 0, 0), 0.08, 0.09, 0.07, 0.08, 0.06, 0.07, 0.02, hccIloPaint.Scale(0.95))
			m.BevelBox(W.At(an.X+0.04, an.Y, 0.1), 0.14, 0.09, 0.04, 0.015, hccGun, hccGun)
		}
	}
	xgnPadH(m, v3(3.0, 1.0, 0.06), 0.62, yel, pc)
	xgnCrate(m, v3(2.35, 3.4, 0.06), 0.1, 0.2, hccIloPaint)
	xgnCrate(m, v3(2.6, 3.55, 0.06), 0.09, -0.3, hccIloPaint)
	xgnFlag(m, v3(1.6, 0.3, hz), 0.6, pc)
	xgnLamp(m, v3(3.9, 2.0, 0.3), v3(1, 0, 0))
}

func xgnIloReclaim(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	yel, pc := c.Acc, c.PC
	W := WorldFrame()
	xgnPad(m, 0.04, 0.04, s-0.04, s-0.04, 0.06, true, yel)
	hz := 1.4 + 0.08*a
	xgnHall(m, 0.2, 0.2, 2.9, 2.7, 0.06, hz, xgnWall, c.Sec, pc)
	for i := 0; i < 3; i++ {
		x0 := 0.25 + float64(i)*0.88
		prof := [][2]float64{{x0, hz}, {x0 + 0.85, hz}, {x0 + 0.85, hz + 0.32}, {x0 + 0.65, hz + 0.32}}
		m.SetMat(MatPaint)
		m.Extrude(W, prof, 0.25, 2.65, 0.01, c.Sec, c.Sec)
		m.SetMat(MatGlass)
		m.Face(xgnGlass.Scale(1.2), v3(x0+0.855, 0.3, hz+0.02), v3(x0+0.855, 2.6, hz+0.02), v3(x0+0.855, 2.6, hz+0.3), v3(x0+0.855, 0.3, hz+0.3))
	}
	m.SetMat(MatPaint)
	xgnShutter(m, Frame{v3(2.9, 1.45, 0.06), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.85, 1.0, yel)
	hccEagle(m, Frame{v3(1.5, 2.706, hz-0.3), v3(1, 0, 0), v3(0, 0, 1), v3(0, 1, 0)}, 0.36, hccIloEagle)
	xgnWins(m, v3(0.45, 2.703, hz-0.75), v3(1, 0, 0), v3(0, 1, 0), 7, 0.33, 0.2, 0.1, xgnWin)
	for _, y := range []float64{0.45, 2.45} {
		hccLattice(m, v3(3.75, y, 0.06), v3(3.75, y, hz+0.1), 0.12, yel)
		hccLattice(m, v3(2.9, y, hz+0.16), v3(3.8, y, hz+0.16), 0.12, yel)
	}
	cx := 3.3
	hccLattice(m, v3(cx, 0.4, hz+0.24), v3(cx, 2.5, hz+0.24), 0.12, yel)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cx, 1.45, hz+0.12), 0.12, 0.14, 0.08, 0.02, xgnWdk, yel)
	m.SetMat(MatMetal)
	m.Tube(v3(cx, 1.45, hz+0.04), v3(cx, 1.45, 0.6), 0.008, 3, hccBlack)
	for i, p := range []V3{v3(0.65, 3.35, 0.06), v3(1.6, 3.4, 0.06)} {
		r := 0.42 - 0.05*float64(i)
		h := 1.25 + 0.15*a - 0.2*float64(i)
		xgnTank(m, p, r, h, xgnWall.Scale(1.05), yel)
		n0 := len(m.cur.F)
		m.SetMat(MatFlat)
		for _, an := range []float64{0.2, 1.0} {
			d := v3(math.Cos(an), math.Sin(an), 0)
			t := v3(-d.Y, d.X, 0).Mul(0.05)
			q := p.Add(d.Mul(r + 0.006))
			m.Face(xgnTib, q.Sub(t).Add(v3(0, 0, h*0.25)), q.Add(t).Add(v3(0, 0, h*0.25)), q.Add(t).Add(v3(0, 0, h*0.8)), q.Sub(t).Add(v3(0, 0, h*0.8)))
		}
		hccGlowFrom(m, n0)
		xgnPipe(m, []V3{p.Add(v3(0, -r, h*0.5)), v3(p.X, 2.72, 0.06+h*0.5)}, 0.05, c.Sec)
	}
	for i, y := range []float64{0.6, 1.2, 1.8} {
		xgnStack(m, v3(0.45, y, hz), 0.1, 0.7+0.1*float64(i%2)+0.1*a, xgnWall.Scale(0.9), yel)
	}
	if c.Age >= 2 {
		m.SetMat(MatMetal)
		for _, y := range []float64{0.9, 2.0} {
			m.TrackLoop(W, [][2]float64{{3.0, 0.08}, {3.6, 0.08}, {3.72, 0.2}, {3.6, 0.32}, {3.0, 0.32}, {2.88, 0.2}}, y-0.18, y+0.18, 0.03, 0.05, 0, hccTrack)
		}
	}
	xgnFlag(m, v3(2.7, 0.3, hz), 0.6, pc)
	xgnLamp(m, v3(2.92, 0.45, 1.0), v3(1, 0, 0))
	xgnLamp(m, v3(2.92, 2.45, 1.0), v3(1, 0, 0))
}

var (
	xgnTib = hexc(0x60f040)
)

func xgnPad(m *Mesh, x0, y0, x1, y1, h float64, hz bool, yel RGB) {
	m.SetMat(MatCut)
	m.BevelBox(WorldFrame().At((x0+x1)/2, (y0+y1)/2, h/2), (x1-x0)/2, (y1-y0)/2, h/2, math.Min(0.03, h*0.6), hccConc, hccConc.Scale(1.04))
	m.SetMat(MatPaint)
	if hz {
		hccHazard(m, v3(x1-0.07, y0+0.12, h+0.0015), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1), y1-y0-0.24, 0.06, int((y1-y0)/0.18)+2, yel, hccBlack)
	}
}

func xgnHall(m *Mesh, x0, y0, x1, y1, z0, z1 float64, wall, top, pc RGB) {
	W := WorldFrame()
	m.SetMat(MatPaint)
	m.BevelBox(W.At((x0+x1)/2, (y0+y1)/2, (z0+z1)/2), (x1-x0)/2, (y1-y0)/2, (z1-z0)/2, 0.03, wall, top)
	dk := wall.Scale(0.68)
	h := z1 - z0
	for _, f := range []float64{0.38, 0.7} {
		z := z0 + h*f
		m.Groove(v3(x1+0.001, y0+0.06, z), v3(x1+0.001, y1-0.06, z), v3(1, 0, 0), 0.016, dk)
		m.Groove(v3(x0+0.06, y1+0.001, z), v3(x1-0.06, y1+0.001, z), v3(0, 1, 0), 0.016, dk)
	}
	for x := x0 + 0.35; x < x1-0.2; x += 0.45 {
		m.Groove(v3(x, y1+0.001, z0+0.04), v3(x, y1+0.001, z1-0.04), v3(0, 1, 0), 0.012, dk)
	}
	for y := y0 + 0.35; y < y1-0.2; y += 0.45 {
		m.Groove(v3(x1+0.001, y, z0+0.04), v3(x1+0.001, y, z1-0.04), v3(1, 0, 0), 0.012, dk)
	}
	if pc != (RGB{}) {
		zb := z1 - math.Min(0.09, h*0.15)
		m.BevelBox(W.At(x1+0.004, (y0+y1)/2, zb), 0.014, (y1-y0)/2-0.025, 0.026, 0.006, pc, pc)
		m.BevelBox(W.At((x0+x1)/2, y1+0.004, zb), (x1-x0)/2-0.025, 0.014, 0.026, 0.006, pc, pc)
	}
}

func xgnRoofRim(m *Mesh, x0, y0, x1, y1, z float64, col RGB) {
	W := WorldFrame()
	m.SetMat(MatPaint)
	m.BevelBox(W.At(x1-0.02, (y0+y1)/2, z+0.03), 0.02, (y1-y0)/2, 0.03, 0.006, col, col.Scale(1.1))
	m.BevelBox(W.At(x0+0.02, (y0+y1)/2, z+0.03), 0.02, (y1-y0)/2, 0.03, 0.006, col, col.Scale(1.1))
	m.BevelBox(W.At((x0+x1)/2, y1-0.02, z+0.03), (x1-x0)/2, 0.02, 0.03, 0.006, col, col.Scale(1.1))
	m.BevelBox(W.At((x0+x1)/2, y0+0.02, z+0.03), (x1-x0)/2, 0.02, 0.03, 0.006, col, col.Scale(1.1))
}

func xgnWins(m *Mesh, p, u, n V3, k int, sp, w, h float64, col RGB) {
	u, n = u.Norm(), n.Norm()
	o := n.Mul(0.004)
	m.SetMat(MatFlat)
	for i := 0; i < k; i++ {
		a := p.Add(u.Mul(float64(i) * sp)).Add(o)
		m.Glow(col, a, a.Add(u.Mul(w)), a.Add(u.Mul(w)).Add(v3(0, 0, h)), a.Add(v3(0, 0, h)))
	}
	m.SetMat(MatPaint)
}

func xgnShutter(m *Mesh, f Frame, hw, h float64, yel RGB) {
	m.SetMat(MatPaint)
	m.BevelBox(f.At(0, 0.02, h/2+0.02), hw+0.05, 0.03, h/2+0.04, 0.012, xgnWdk, xgnWdk)
	m.SetMat(MatGrate)
	m.BevelBox(f.At(0, 0.038, h/2), hw, 0.012, h/2, 0.004, hexc(0x6a6e6a), hexc(0x6a6e6a))
	m.SetMat(MatPaint)
	hccHazard(m, f.P(-hw-0.05, 0.052, h+0.005), f.X, f.Z, f.Y, 2*hw+0.1, 0.06, int(hw*12)+4, yel, hccBlack)
	for _, d := range []float64{-1, 1} {
		hccHazard(m, f.P(d*(hw+0.02)-0.03, 0.052, 0), f.Z, f.X, f.Y, h, 0.06, int(h*10)+2, yel, hccBlack)
	}
	m.GlowDot(hexc(0xffb030), f.P(hw+0.1, 0.06, h+0.04), 0.035)
}

func xgnStack(m *Mesh, p V3, r, h float64, body, band RGB) {
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r * 1.15}, {0.08, r}, {1, r * 0.92}}, 10, body, false)
	m.LatheAxis(p.Add(v3(0, 0, h*0.72)), v3(0, 0, 1), h*0.07, [][2]float64{{0, r * 0.97}, {1, r * 0.97}}, 10, band, false)
	m.LatheAxis(p.Add(v3(0, 0, h*0.97)), v3(0, 0, 1), h*0.05, [][2]float64{{0, r * 0.96}, {1, r * 0.96}}, 10, hccBlack, true)
}

func xgnTank(m *Mesh, p V3, r, h float64, body, band RGB) {
	m.SetMat(MatPaint)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r * 1.02}, {0.05, r}, {0.85, r}, {0.94, r * 0.86}, {1, r * 0.5}}, 14, body, true)
	m.LatheAxis(p.Add(v3(0, 0, h*0.62)), v3(0, 0, 1), h*0.06, [][2]float64{{0, r * 1.015}, {1, r * 1.015}}, 14, band, false)
	m.LatheAxis(p.Add(v3(0, 0, h*0.2)), v3(0, 0, 1), h*0.03, [][2]float64{{0, r * 1.012}, {1, r * 1.012}}, 14, body.Scale(0.75), false)
}

func xgnVent(m *Mesh, p V3, hx, hy float64) {
	m.SetMat(MatPaint)
	m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z+0.04), hx, hy, 0.04, 0.012, xgnWdk, xgnWdk)
	m.SetMat(MatGrate)
	m.Face(hexc(0x3a3e3c), v3(p.X-hx+0.02, p.Y-hy+0.02, p.Z+0.0815), v3(p.X+hx-0.02, p.Y-hy+0.02, p.Z+0.0815), v3(p.X+hx-0.02, p.Y+hy-0.02, p.Z+0.0815), v3(p.X-hx+0.02, p.Y+hy-0.02, p.Z+0.0815))
	m.SetMat(MatPaint)
}

func xgnMast(m *Mesh, p V3, h float64) {
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), 0.012, 4, hccGun)
	m.Tube(p.Add(v3(-0.06, 0, h*0.6)), p.Add(v3(0.06, 0, h*0.6)), 0.006, 4, hccGun)
	m.GlowDot(xgnRed, p.Add(v3(0, 0, h+0.02)), 0.028)
	m.SetMat(MatPaint)
}

func xgnFlag(m *Mesh, p V3, h float64, pc RGB) {
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), 0.013, 5, hccGun)
	m.SetMat(MatCloth)
	m.Face(pc, p.Add(v3(0, 0, h-0.01)), p.Add(v3(0.04, 0.3, h-0.04)), p.Add(v3(0.04, 0.3, h-0.22)), p.Add(v3(0, 0, h-0.19)))
	m.SetMat(MatPaint)
}

func xgnDish(m *Mesh, p, d V3, r float64, col RGB) {
	d = d.Norm()
	m.SetMat(MatMetal)
	m.LatheAxis(p.Sub(d.Mul(r*0.15)), d, r*0.42, [][2]float64{{0, r * 0.05}, {0.35, r * 0.6}, {1, r}}, 16, col, true)
	m.Tube(p, p.Add(d.Mul(r*0.75)), r*0.03, 4, hccGun)
	m.Sphere(p.Add(d.Mul(r*0.76)).X, p.Add(d.Mul(r*0.76)).Y, p.Add(d.Mul(r*0.76)).Z, r*0.06, 6, hccGun)
	m.SetMat(MatPaint)
}

func xgnRail(m *Mesh, pts []V3, h, sp float64, col RGB) {
	m.SetMat(MatMetal)
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		m.Tube(a.Add(v3(0, 0, h)), b.Add(v3(0, 0, h)), 0.008, 4, col)
		n := int(b.Sub(a).Len()/sp) + 1
		for k := 0; k <= n; k++ {
			p := lerp3(a, b, float64(k)/float64(n))
			m.Tube(p, p.Add(v3(0, 0, h)), 0.006, 4, col)
		}
	}
	m.SetMat(MatPaint)
}

func xgnPipe(m *Mesh, pts []V3, r float64, col RGB) {
	m.SetMat(MatMetal)
	for i := 0; i+1 < len(pts); i++ {
		m.Tube(pts[i], pts[i+1], r, 8, col)
	}
	for _, p := range pts[1 : len(pts)-1] {
		m.Sphere(p.X, p.Y, p.Z, r*1.25, 6, col.Scale(0.85))
	}
	m.SetMat(MatPaint)
}

func xgnCrate(m *Mesh, p V3, s, yaw float64, col RGB) {
	m.SetMat(MatPaint)
	f := WorldFrame().At(p.X, p.Y, p.Z+s*0.8).Yaw(yaw)
	m.BevelBox(f, s*1.3, s, s*0.8, s*0.12, col, col.Scale(1.1))
	m.Groove(f.P(s*1.3+0.001, -s, 0), f.P(s*1.3+0.001, s, 0), f.X, s*0.1, col.Scale(0.7))
}

func xgnLamp(m *Mesh, p, n V3) {
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(n.Mul(0.05)), 0.022, 6, hccGun)
	m.GlowDot(hccLamp, p.Add(n.Mul(0.055)), 0.025)
	m.SetMat(MatPaint)
}

func xgnPadH(m *Mesh, p V3, r float64, yel, pc RGB) {
	m.SetMat(MatCut)
	m.LatheAxis(p, v3(0, 0, 1), 0.05, [][2]float64{{0, r * 1.04}, {1, r}}, 16, hexc(0x6e6e68), true)
	m.SetMat(MatPaint)
	z := p.Z + 0.05
	for i := 0; i < 24; i++ {
		a0, a1 := float64(i)*math.Pi/12, float64(i+1)*math.Pi/12
		q := func(a, rr float64) V3 {
			return v3(p.X+math.Cos(a)*rr, p.Y+math.Sin(a)*rr, z+0.002)
		}
		m.Face(yel, q(a0, r*0.84), q(a1, r*0.84), q(a1, r*0.93), q(a0, r*0.93))
	}
	w, l := r*0.1, r*0.42
	for _, d := range []float64{-1, 1} {
		m.Face(yel, v3(p.X-l, p.Y+d*l*0.6-w, z+0.003), v3(p.X+l, p.Y+d*l*0.6-w, z+0.003), v3(p.X+l, p.Y+d*l*0.6+w, z+0.003), v3(p.X-l, p.Y+d*l*0.6+w, z+0.003))
	}
	m.Face(yel, v3(p.X-w, p.Y-l*0.6, z+0.003), v3(p.X+w, p.Y-l*0.6, z+0.003), v3(p.X+w, p.Y+l*0.6, z+0.003), v3(p.X-w, p.Y+l*0.6, z+0.003))
	for i := 0; i < 6; i++ {
		a := float64(i) * math.Pi / 3
		m.GlowDot(ternRGB(i%2 == 0, hccLamp, pc), p.Add(v3(math.Cos(a)*r*0.98, math.Sin(a)*r*0.98, 0.06)), 0.025)
	}
}

var xgnHDWall = map[string]func(m *Mesh, pc RGB, mask int, fort bool){"iloin": xgnIloWall}

var xgnHDGate = map[string]func(m *Mesh, pc RGB, axis int, open, fort bool){"iloin": xgnIloGate}

func xgnWallDirs(mask int) [][2]V3 {
	var out [][2]V3
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		ax, ay := float64(dirs8[d][0])*0.5, float64(dirs8[d][1])*0.5
		l := math.Hypot(ax, ay)
		out = append(out, [2]V3{v3(ax/l, ay/l, 0), v3(l, 0, 0)})
	}
	return out
}

func xgnIloWall(m *Mesh, pc RGB, mask int, fort bool) {
	m.ZBuf = true
	h := 0.8
	if fort {
		h = 1.05
	}
	ctr := v3(0.5, 0.5, 0)
	for _, q := range xgnWallDirs(mask) {
		d, l := q[0], q[1].X
		f := Frame{ctr.Add(d.Mul(l / 2)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}
		m.SetMat(MatCut)
		m.Extrude(Frame{f.O, f.Y, f.X, f.Z}, [][2]float64{{-0.17, 0}, {0.17, 0}, {0.1, h}, {-0.1, h}}, -l/2, l/2, 0.015, hccConc, hccConc.Scale(1.05))
		m.SetMat(MatPaint)
		for _, s := range []float64{-1, 1} {
			p0 := f.P(-l/2+0.05, s*0.145, h*0.22)
			m.Face(pc, p0, f.P(l/2-0.05, s*0.145, h*0.22), f.P(l/2-0.05, s*0.135, h*0.3), f.P(-l/2+0.05, s*0.135, h*0.3))
		}
		m.Groove(f.P(0, -0.12, h*0.6), f.P(0, -0.12, 0.05), v3(-d.Y, d.X, 0).Mul(-1), 0.012, hccConc.Scale(0.7))
	}
	m.SetMat(MatCut)
	m.BevelBox(WorldFrame().At(0.5, 0.5, (h+0.12)/2), 0.17, 0.17, (h+0.12)/2, 0.03, hccConc.Scale(0.95), hccConc)
	m.SetMat(MatPaint)
	hccHazard(m, v3(0.33, 0.671, h-0.05), v3(1, 0, 0), v3(0, 0, 1), v3(0, 1, 0), 0.34, 0.08, 4, hexc(0xe3b23c), hccBlack)
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xffb030), v3(0.5, 0.5, h+0.15), 0.04)
}

func xgnIloGate(m *Mesh, pc RGB, axis int, open, fort bool) {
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
		m.BevelBox(Frame{f.P(u, 0, h/2+0.05), f.X, f.Y, f.Z}, 0.36, 0.32, h/2+0.05, 0.04, hccConc.Scale(0.95), hccConc)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xffb030), f.P(u, 0, h+0.14), 0.05)
		m.SetMat(MatCut)
	}
	m.BevelBox(Frame{f.P(L/2, 0, h-0.1), f.X, f.Y, f.Z}, L/2-0.1, 0.26, 0.12, 0.03, hccConc.Scale(0.9), hccConc)
	m.SetMat(MatPaint)
	for _, s := range []float64{-1, 1} {
		hccHazard(m, f.P(0.8, s*0.262, h-0.2), f.X, f.Z, f.Y.Mul(s), L-1.6, 0.1, 14, hexc(0xe3b23c), hccBlack)
		m.Face(pc, f.P(0.1, s*0.322, h*0.6), f.P(0.7, s*0.322, h*0.6), f.P(0.7, s*0.322, h*0.7), f.P(0.1, s*0.322, h*0.7))
	}
	dz := 0.0
	if open {
		dz = h - 0.3
	}
	m.SetMat(MatGrate)
	m.BevelBox(Frame{f.P(L/2, 0, dz/2+(h-0.22)/2), f.X, f.Y, f.Z}, L/2-0.78, 0.05, math.Max(0.03, (h-0.22-dz)/2), 0.01, hexc(0x6a6e6a), hexc(0x6a6e6a))
}

var (
	xhuUYel   = hexc(0xd9a521)
	xhuUWhite = hexc(0xdcd8c8)
	xhuUTan   = hexc(0xa89a72)
	xhuUBlue  = hexc(0x8ad8ff)
	xhuURed   = hexc(0xff3020)
	xhuUDark  = hexc(0x1c1e1c)
)

func xhuW() Frame {
	return WorldFrame()
}

func xhuWall(p, along, out V3) Frame {
	return Frame{p, along.Norm(), out.Norm(), v3(0, 0, 1)}
}

func xhuUSlab(m *Mesh, cx, cy, hx, hy, h float64, hazard bool) {
	W := xhuW()
	m.SetMat(MatFerro)
	m.BevelBox(W.At(cx, cy, h/2), hx, hy, h/2, math.Min(0.03, h*0.4), hhlUConc.Scale(0.93), hhlUConc)
	sn := hhlUConc.Scale(0.72)
	nx, ny := max(2, int(hx*2/0.6)), max(2, int(hy*2/0.6))
	for i := 1; i < nx; i++ {
		x := cx - hx + 2*hx*float64(i)/float64(nx)
		m.Groove(v3(x, cy-hy+0.03, h+0.001), v3(x, cy+hy-0.03, h+0.001), v3(0, 0, 1), 0.012, sn)
	}
	for i := 1; i < ny; i++ {
		y := cy - hy + 2*hy*float64(i)/float64(ny)
		m.Groove(v3(cx-hx+0.03, y, h+0.001), v3(cx+hx-0.03, y, h+0.001), v3(0, 0, 1), 0.012, sn)
	}
	if hazard && h > 0.03 {
		hhlHazard(m, Frame{v3(cx+hx, cy, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, -hy*0.92, hy*0.92, h*0.15, h*0.85, 0.0015, max(6, int(hy*10)))
		hhlHazard(m, Frame{v3(cx, cy+hy, 0), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, -hx*0.92, hx*0.92, h*0.15, h*0.85, 0.0015, max(6, int(hx*10)))
	}
}

func xhuUOct(m *Mesh, c V3, w, h float64) {
	m.SetMat(MatFerro)
	m.ExtrudeZ(xhuW().At(c.X, c.Y, c.Z), secOctC(w, w, w*0.21), 0, h, math.Min(0.03, h*0.4), hhlUConc.Scale(0.93), hhlUConc)
}

func xhuUHall(m *Mesh, c *SFBCtx, cx, cy, ln, wd, h, z0 float64, roof int) float64 {
	paint, dk, lt := c.Main, c.Main.Scale(0.72), c.Main.Scale(1.12)
	lean := 0.06 * h
	var sec [][2]float64
	top := z0 + h
	switch roof {
	case 1:
		sec = [][2]float64{{-wd / 2, z0}, {wd / 2, z0}, {wd/2 - lean, z0 + h}, {-wd/2 + lean, z0 + h}}
	case 2:
		sec = [][2]float64{{-wd / 2, z0}, {wd / 2, z0}}
		const n = 10
		r := wd / 2
		for k := 0; k <= n; k++ {
			a := float64(k) / n * math.Pi
			sec = append(sec, [2]float64{math.Cos(a) * r, z0 + h*0.25 + math.Sin(a)*(h*0.75)})
		}
		top = z0 + h
	default:
		sec = [][2]float64{{-wd / 2, z0}, {wd / 2, z0}, {wd/2 - lean, z0 + h}, {0.05 * wd, z0 + h + 0.2*wd*0.6}, {-0.05 * wd, z0 + h + 0.2*wd*0.6}, {-wd/2 + lean, z0 + h}}
		top = z0 + h + 0.12*wd
	}
	body := Frame{v3(cx, cy, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	m.SetMat(MatPaint)
	m.Extrude(body, sec, -ln/2, ln/2, 0.022, paint, lt)
	m.BevelBox(xhuW().At(cx, cy, z0+0.035), ln/2+0.01, wd/2+0.01, 0.035, 0.01, dk, dk)
	if roof != 2 {
		sy := cy + wd/2
		k := lean / h
		sp := func(x, z float64) V3 {
			return v3(x, sy-(z-z0)*k+0.003, z)
		}
		nrm := v3(0, 1, k)
		np := max(2, int(ln/0.45))
		for i := 0; i <= np; i++ {
			x := cx - ln/2 + 0.04 + float64(i)*(ln-0.08)/float64(np)
			m.Groove(sp(x, z0+0.08), sp(x, z0+h-0.04), nrm, 0.011, dk)
		}
		m.Groove(sp(cx-ln/2+0.03, z0+h*0.55), sp(cx+ln/2-0.03, z0+h*0.55), nrm, 0.011, dk)
		hhlRivets(m, sp(cx-ln/2+0.06, z0+h-0.06), sp(cx+ln/2-0.06, z0+h-0.06), nrm, 0.09, 0.011, dk)
		m.BevelBox(xhuW().At(cx, cy, z0+h), ln/2+0.015, wd/2-lean+0.015, 0.018, 0.008, dk, paint)
	} else {
		for i := 0; i <= 4; i++ {
			x := cx - ln/2 + 0.03 + float64(i)*(ln-0.06)/4
			var pts []V3
			for k := 0; k <= 10; k++ {
				a := float64(k) / 10 * math.Pi
				pts = append(pts, v3(x, cy+math.Cos(a)*(wd/2+0.012), z0+h*0.25+math.Sin(a)*(h*0.75+0.012)))
			}
			m.SweepF(pts, v3(1, 0, 0), func(int, float64) [][2]float64 {
				return secOctC(0.03, 0.02, 0.006)
			}, dk, false)
		}
	}
	return top
}

func xhuUDoor(m *Mesh, fr Frame, w, h float64, c *SFBCtx) {
	dk := c.Main.Scale(0.62)
	m.SetMat(MatPaint)
	m.BevelBox(fr.At(0, 0.025, h/2+0.02), w/2+0.05, 0.035, h/2+0.04, 0.012, dk, dk)
	m.SetMat(MatMetal)
	m.BevelBox(fr.At(0, 0.04, h/2-0.01), w/2, 0.022, h/2-0.01, 0.005, hhlUSteel.Scale(0.72), hhlUSteel)
	nz := max(4, int(h/0.07))
	for i := 1; i < nz; i++ {
		z := float64(i) * h / float64(nz)
		m.Groove(fr.P(-w/2+0.01, 0.0625, z), fr.P(w/2-0.01, 0.0625, z), fr.Y, 0.008, hexc(0x3a3c3a))
	}
	hhlHazard(m, fr, -w/2-0.04, w/2+0.04, h+0.005, h+0.055, 0.061, max(6, int(w*12)))
	m.SetMat(MatFlat)
	m.GlowDot(hhlUAmber, fr.P(-w/2-0.025, 0.065, h+0.08), 0.022)
	m.GlowDot(hhlUAmber, fr.P(w/2+0.025, 0.065, h+0.08), 0.022)
	m.SetMat(MatPaint)
}

func xhuUWins(m *Mesh, fr Frame, x0, x1, z, ww, exu float64, n int, col RGB) {
	old := m.SetMat(MatFlat)
	for i := 0; i < n; i++ {
		x := x0 + (x1-x0)*(float64(i)+0.5)/float64(n)
		m.Face(hexc(0x30322c), fr.P(x-ww/2-0.012, 0.003, z-exu/2-0.012), fr.P(x+ww/2+0.012, 0.003, z-exu/2-0.012), fr.P(x+ww/2+0.012, 0.003, z+exu/2+0.012), fr.P(x-ww/2-0.012, 0.003, z+exu/2+0.012))
		m.Glow(col, fr.P(x-ww/2, 0.005, z-exu/2), fr.P(x+ww/2, 0.005, z-exu/2), fr.P(x+ww/2, 0.005, z+exu/2), fr.P(x-ww/2, 0.005, z+exu/2))
	}
	m.SetMat(old)
}

func xhuUAntenna(m *Mesh, p V3, h float64) {
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), 0.008, 5, hhlUGun)
	m.Tube(p.Add(v3(-0.04, 0, h*0.62)), p.Add(v3(0.04, 0, h*0.62)), 0.005, 4, hhlUGun)
	m.Tube(p.Add(v3(0, -0.03, h*0.8)), p.Add(v3(0, 0.03, h*0.8)), 0.005, 4, hhlUGun)
	m.SetMat(MatFlat)
	m.GlowDot(xhuURed, p.Add(v3(0, 0, h+0.012)), 0.016)
	m.SetMat(MatPaint)
}

func xhuUDish(m *Mesh, p V3, ph, r float64, dir V3) {
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), ph, [][2]float64{{0, r * 0.28}, {0.3, r * 0.16}, {1, r * 0.12}}, 10, hhlUGun, true)
	d := dir.Norm()
	c := p.Add(v3(0, 0, ph))
	m.LatheAxis(c.Sub(d.Mul(r*0.15)), d, r*0.45, [][2]float64{{0, r * 0.1}, {0.25, r * 0.55}, {0.6, r * 0.85}, {1, r}}, 18, hexc(0xc4c6bc), false)
	m.LatheAxis(c.Sub(d.Mul(r*0.16)), d, r*0.06, [][2]float64{{0, r * 0.2}, {1, r * 0.2}}, 10, hhlUGun, true)
	m.Tube(c, c.Add(d.Mul(r*0.75)), r*0.03, 4, hhlUGun)
	m.SetMat(MatFlat)
	m.GlowDot(xhuURed, c.Add(d.Mul(r*0.78)), r*0.06)
	m.SetMat(MatPaint)
}

func xhuUCrate(m *Mesh, p V3, yaw, hx, hy, hz float64, col, pc RGB) {
	f := xhuW().At(p.X, p.Y, p.Z+hz).Yaw(yaw)
	m.SetMat(MatPaint)
	m.BevelBox(f, hx, hy, hz, math.Min(hx, math.Min(hy, hz))*0.18, col, col.Scale(1.08))
	m.Groove(f.P(-hx+0.01, hy+0.001, 0), f.P(hx-0.01, hy+0.001, 0), f.Y, 0.008, col.Scale(0.6))
	m.Groove(f.P(-hx+0.01, -hy-0.001, 0), f.P(hx-0.01, -hy-0.001, 0), f.Y.Mul(-1), 0.008, col.Scale(0.6))
	m.Face(pc, f.P(hx+0.0015, -hy*0.6, hz*0.3), f.P(hx+0.0015, hy*0.6, hz*0.3), f.P(hx+0.0015, hy*0.6, hz*0.6), f.P(hx+0.0015, -hy*0.6, hz*0.6))
	for _, e := range []float64{-1, 1} {
		m.Groove(f.P(e*(hx-0.02), -hy-0.001, -hz+0.01), f.P(e*(hx-0.02), -hy-0.001, hz-0.01), f.Y.Mul(-1), 0.01, col.Scale(0.7))
		m.Groove(f.P(e*(hx-0.02), hy+0.001, -hz+0.01), f.P(e*(hx-0.02), hy+0.001, hz-0.01), f.Y, 0.01, col.Scale(0.7))
	}
}

func xhuUTank(m *Mesh, p V3, r, h float64, col RGB) {
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r * 0.9}, {0.04, r}, {0.92, r}, {1, r * 0.6}}, 12, col, true)
	for _, t := range []float64{0.25, 0.7} {
		m.LatheAxis(p.Add(v3(0, 0, h*t)), v3(0, 0, 1), 0.02, [][2]float64{{0, r * 1.03}, {1, r * 1.03}}, 12, col.Scale(0.7), false)
	}
	m.SetMat(MatPaint)
}

func xhuULamp(m *Mesh, p V3, h, yaw float64) {
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), 0.01, 5, hhlUGun)
	f := xhuW().At(p.X, p.Y, p.Z+h).Yaw(yaw)
	m.BevelBox(f.At(0.02, 0, 0), 0.025, 0.035, 0.02, 0.006, hhlUGun, hhlUGunL)
	m.SetMat(MatFlat)
	m.Glow(hexc(0xfff0c0), f.P(0.046, -0.026, -0.013), f.P(0.046, 0.026, -0.013), f.P(0.046, 0.026, 0.013), f.P(0.046, -0.026, 0.013))
	m.SetMat(MatPaint)
}

func xhuUFlag(m *Mesh, p V3, h float64, pc RGB) {
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), 0.009, 5, hhlUGun)
	m.SetMat(MatCloth)
	m.Face(pc, p.Add(v3(0, 0, h-0.01)), p.Add(v3(0.13, 0.13, h-0.03)), p.Add(v3(0.13, 0.13, h-0.16)), p.Add(v3(0, 0, h-0.15)))
	m.Face(pc, p.Add(v3(0, 0, h-0.15)), p.Add(v3(0.13, 0.13, h-0.16)), p.Add(v3(0.13, 0.13, h-0.03)), p.Add(v3(0, 0, h-0.01)))
	m.SetMat(MatPaint)
}

func xhuUSandbags(m *Mesh, a, b V3) {
	m.SetMat(MatCloth)
	d := b.Sub(a)
	l := d.Len()
	n := max(2, int(l/0.08))
	yaw := math.Atan2(d.Y, d.X)
	for r := 0; r < 2; r++ {
		for i := 0; i < n-r; i++ {
			p := lerp3(a, b, (float64(i)+0.5+0.5*float64(r))/float64(n))
			m.BevelBox(xhuW().At(p.X, p.Y, p.Z+0.02+float64(r)*0.036).Yaw(yaw), 0.042, 0.03, 0.02, 0.014, hexc(0x8a7c58), hexc(0x9a8c66))
		}
	}
	m.SetMat(MatPaint)
}

func xhuUVent(m *Mesh, p V3, r float64, c *SFBCtx) {
	m.SetMat(MatPaint)
	m.BevelBox(xhuW().At(p.X, p.Y, p.Z+r*0.5), r, r, r*0.5, r*0.2, c.Main.Scale(0.75), c.Main.Scale(1.1))
	m.SetMat(MatGrate)
	m.Face(hexc(0x2a2c28), p.Add(v3(-r*0.8, -r*0.8, r+0.002)), p.Add(v3(r*0.8, -r*0.8, r+0.002)), p.Add(v3(r*0.8, r*0.8, r+0.002)), p.Add(v3(-r*0.8, r*0.8, r+0.002)))
	m.SetMat(MatPaint)
}

func xhuURail(m *Mesh, pts []V3, h float64, col RGB) {
	m.SetMat(MatMetal)
	for i, p := range pts {
		m.Tube(p, p.Add(v3(0, 0, h)), 0.007, 4, col)
		if i > 0 {
			q := pts[i-1]
			m.Tube(q.Add(v3(0, 0, h)), p.Add(v3(0, 0, h)), 0.006, 4, col)
			m.Tube(q.Add(v3(0, 0, h*0.5)), p.Add(v3(0, 0, h*0.5)), 0.005, 4, col)
		}
	}
	m.SetMat(MatPaint)
}

func xhuUPadMark(m *Mesh, p V3, r float64, n int) {
	old := m.SetMat(MatFlat)
	w := xhuUWhite
	for i := 0; i < 20; i++ {
		a0, a1 := float64(i)/20*2*math.Pi, float64(i+1)/20*2*math.Pi
		m.Face(w, p.Add(v3(math.Cos(a0)*r*0.78, math.Sin(a0)*r*0.78, 0.001)), p.Add(v3(math.Cos(a1)*r*0.78, math.Sin(a1)*r*0.78, 0.001)), p.Add(v3(math.Cos(a1)*r*0.86, math.Sin(a1)*r*0.86, 0.001)), p.Add(v3(math.Cos(a0)*r*0.86, math.Sin(a0)*r*0.86, 0.001)))
	}
	q := r * 0.3
	for _, d := range []float64{-1, 1} {
		m.Face(w, p.Add(v3(-q, d*q*0.55, 0.0015)), p.Add(v3(q, d*q*0.55, 0.0015)), p.Add(v3(q, d*q*0.85, 0.0015)), p.Add(v3(-q, d*q*0.85, 0.0015)))
	}
	m.Face(w, p.Add(v3(-q*0.15, -q*0.55, 0.0015)), p.Add(v3(q*0.15, -q*0.55, 0.0015)), p.Add(v3(q*0.15, q*0.55, 0.0015)), p.Add(v3(-q*0.15, q*0.55, 0.0015)))
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*2*math.Pi + 0.2
		m.GlowDot(hhlUAmber, p.Add(v3(math.Cos(a)*r*0.95, math.Sin(a)*r*0.95, 0.012)), 0.018)
	}
	m.SetMat(old)
}

func xhuUBunker(m *Mesh, c *SFBCtx, p V3, w, h float64) float64 {
	paint, dk := c.Main, c.Main.Scale(0.72)
	xhuUOct(m, p, w*1.25, 0.06)
	m.SetMat(MatPaint)
	up := xhuW().At(p.X, p.Y, p.Z+0.06).Pitch(math.Pi / 2)
	m.LoftF(up, []float64{0, h * 0.2, h}, [][][2]float64{secOctC(w, w, w*0.25), secOctC(w*0.96, w*0.96, w*0.24), secOctC(w*0.78, w*0.78, w*0.2)}, paint, false)
	m.ExtrudeZ(xhuW().At(p.X, p.Y, p.Z+0.06+h), secOctC(w*0.8, w*0.8, w*0.2), 0, 0.03, 0.01, dk, paint.Scale(0.95))
	for _, q := range [][2]float64{{1, 0}, {0, 1}} {
		n := v3(q[0], q[1], 0)
		t := v3(-q[1], q[0], 0)
		zc := p.Z + 0.06 + h*0.55
		rr := w * 0.5 * (1 - 0.22*0.55)
		ctr := p.Add(n.Mul(rr + 0.004)).Add(v3(0, 0, zc-p.Z))
		m.Face(c.PC, ctr.Add(t.Mul(-w*0.18)).Add(v3(0, 0, -h*0.1)), ctr.Add(t.Mul(w*0.18)).Add(v3(0, 0, -h*0.1)), ctr.Add(t.Mul(w*0.18)).Add(v3(0, 0, -h*0.03)), ctr.Add(t.Mul(-w*0.18)).Add(v3(0, 0, -h*0.03)))
		m.SetMat(MatFlat)
		m.Face(hhlUVisor, ctr.Add(t.Mul(-w*0.12)).Add(v3(0, 0, h*0.08)), ctr.Add(t.Mul(w*0.12)).Add(v3(0, 0, h*0.08)), ctr.Add(t.Mul(w*0.12)).Add(v3(0, 0, h*0.16)), ctr.Add(t.Mul(-w*0.12)).Add(v3(0, 0, h*0.16)))
		m.SetMat(MatPaint)
	}
	hhlRivets(m, p.Add(v3(w*0.49, -w*0.18, 0.06+h*0.22)), p.Add(v3(w*0.49, w*0.18, 0.06+h*0.22)), v3(1, 0, 0), 0.06, 0.01, dk)
	hhlRivets(m, p.Add(v3(-w*0.18, w*0.49, 0.06+h*0.22)), p.Add(v3(w*0.18, w*0.49, 0.06+h*0.22)), v3(0, 1, 0), 0.06, 0.01, dk)
	return p.Z + 0.09 + h
}
