package main

import (
	"math"
)

func pltrTent(b *fleBS, m *Mesh, x, y, r, h float64) {
	col := hexc(0x6a5440)
	if b.Fac == fleAshland {
		col = hexc(0x4e3c30)
	}
	n := 12
	zs := []float64{0.05, h * 0.32, h * 0.72, h}
	rs := []float64{r, r * 0.78, r * 0.3, 0.02}
	pt := func(i, j int) V3 {
		a := 0.2 + 2*math.Pi*float64(j)/float64(n)
		wob := 1 + 0.05*math.Sin(float64(j)*2.3+float64(i))
		return v3(x+math.Cos(a)*rs[i]*wob, y+math.Sin(a)*rs[i]*wob, zs[i])
	}
	m.SetMat(MatFur)
	for i := 1; i < len(zs); i++ {
		for j := 0; j < n; j++ {
			c := col.Scale(0.82 + 0.3*dtHash(j, i))
			if j == 0 && i == 1 {
				c = b.Shadow
			}
			m.Face(c, pt(i-1, j), pt(i-1, (j+1)%n), pt(i, (j+1)%n), pt(i, j))
		}
	}
	m.SetMat(MatFlat)
	for j := 0; j < n; j += 2 {
		a := 0.2 + 2*math.Pi*float64(j)/float64(n)
		o := v3(math.Cos(a), math.Sin(a), 0)
		if o.X+o.Y < -0.5 {
			continue
		}
		m.Groove(pt(0, j).Add(o.Mul(0.004)), pt(2, j).Add(o.Mul(0.004)), o.Add(v3(0, 0, 0.4)).Norm(), 0.006, col.Scale(0.45))
	}
	m.SetMat(MatFur)
	p0, p1 := pt(0, 0), pt(1, 0)
	m.Face(col.Scale(0.7), p0, p1, p1.Add(v3(0.05, 0.12, 0)), p0.Add(v3(0.08, 0.16, 0.02)))
	m.SetMat(MatBark)
	for i := 0; i < 3; i++ {
		a := float64(i)*2.1 + 0.3
		m.Rod(v3(x+math.Cos(a)*r*0.35, y+math.Sin(a)*r*0.35, h*0.6), v3(x-math.Cos(a)*r*0.18, y-math.Sin(a)*r*0.18, h+0.2), 0.013, 0.008, 4, b.Wood)
	}
	b.skull(m, v3(x, y, h+0.05), 0.035)
	for i := 0; i < 5; i++ {
		a := float64(i)*2*math.Pi/5 + 0.7
		q0 := v3(x+math.Cos(a)*r*0.82, y+math.Sin(a)*r*0.82, h*0.38)
		q1 := v3(x+math.Cos(a)*r*1.45, y+math.Sin(a)*r*1.45, 0.05)
		m.SetMat(MatFlat)
		m.Rod(q0, q1, 0.003, 0.003, 3, hexc(0x3a3024))
		m.SetMat(MatBark)
		m.Rod(q1.Add(v3(0, 0, -0.02)), q1.Add(v3(0, 0, 0.06)), 0.01, 0.006, 4, b.Wood.Scale(0.8))
	}
	fx, fy := x+r*1.35, y+r*0.5
	m.SetMat(MatRock)
	for i := 0; i < 6; i++ {
		a := float64(i) * math.Pi / 3
		fleRock(m, v3(fx+math.Cos(a)*0.07, fy+math.Sin(a)*0.07, 0.07), 0.025, b.Stone2, i)
	}
	m.SetMat(MatFlat)
	m.Glow(b.Glow, v3(fx-0.04, fy, 0.07), v3(fx+0.04, fy, 0.07), v3(fx, fy, 0.17))
	m.Glow(b.Glow.Scale(0.85), v3(fx, fy-0.04, 0.07), v3(fx, fy+0.04, 0.07), v3(fx+0.01, fy, 0.15))
}

func pltrSpirekeepMass(m *Mesh, b *fleBS, hw float64) {
	z0, H := 0.45, 8.3
	black := hexc(0x26292b)
	m.SetMat(MatCut)
	for i := 0; i < 4; i++ {
		ang := float64(i)*math.Pi/2 + math.Pi/4
		ca, sa := math.Cos(ang), math.Sin(ang)
		out := v3(ca, sa, 0)
		t := v3(-sa, ca, 0)
		for _, off := range []float64{-0.3, 0, 0.3} {
			var path []V3
			for k := 0; k <= 8; k++ {
				tt := float64(k) / 8
				d := 0.78 - 0.16*tt
				r := 0.55 - 0.18*tt
				path = append(path, out.Mul(d+r*0.9).Add(t.Mul(off*r)).Add(v3(0, 0, z0+H*tt*0.98)))
			}
			for k := 1; k < len(path); k++ {
				a, c := path[k-1], path[k]
				w := 0.05 * (1 - 0.3*float64(k)/8)
				m.Face(black.Scale(1.25), a.Add(t.Mul(-w)), a.Add(out.Mul(0.06)), c.Add(out.Mul(0.06)), c.Add(t.Mul(-w*0.95)))
				m.Face(black.Scale(1.05), a.Add(out.Mul(0.06)), a.Add(t.Mul(w)), c.Add(t.Mul(w*0.95)), c.Add(out.Mul(0.06)))
			}
		}
	}
	R := hw * 0.97
	n := 40
	for i := 0; i < n; i++ {
		a0 := float64(i) / float64(n) * 2 * math.Pi
		a1 := float64(i+1) / float64(n) * 2 * math.Pi
		if math.Abs(math.Remainder(a0+math.Pi/float64(n), 2*math.Pi)) < 0.12 {
			continue
		}
		p0 := v3(math.Cos(a0)*R, math.Sin(a0)*R, 0.35)
		p1 := v3(math.Cos(a1)*R, math.Sin(a1)*R, 0.35)
		f := FrameAlong(p0, p1, v3(0, 0, 1))
		l := p1.Sub(p0).Len()
		m.SetMat(MatCut)
		dtBBox(m, f, 0, l, -0.07, 0.07, 0, 0.32, 0, b.Stone2.Scale(0.85))
		if i%2 == 0 {
			dtBBox(m, f, l*0.2, l*0.8, -0.07, -0.02, 0.32, 0.4, 0, b.Stone2.Scale(0.95))
		}
	}
	m.SetMat(MatFlat)
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		for k := 0; k < 6; k++ {
			r0 := 1.9 + float64(k)*(R-2.0)/6
			p := v3(math.Cos(a)*r0, math.Sin(a)*r0, 0.123)
			t := v3(-math.Sin(a), math.Cos(a), 0).Mul(0.12)
			d := v3(math.Cos(a), math.Sin(a), 0).Mul((R - 2.0) / 6 * 0.45)
			m.Face(b.Stone2.Scale(0.7), p.Sub(t).Sub(d), p.Add(t).Sub(d), p.Add(t).Add(d), p.Sub(t).Add(d))
		}
	}
	for i := 0; i < 3; i++ {
		r := 1.75 - float64(i)*0.18
		z := 0.24 + float64(i)*0.12
		for j := 0; j < 16; j++ {
			a := float64(j)/16*2*math.Pi + math.Pi/16
			if math.Cos(a)+math.Sin(a) < -0.6 {
				continue
			}
			fleBox(m, math.Cos(a)*r*0.97, math.Sin(a)*r*0.97, z+0.05, 0.03, 0.03, 0.05, black.Scale(1.3), black.Scale(1.4))
		}
	}
	for i := 0; i < 6; i++ {
		a := float64(i)*math.Pi/3 + 0.5
		b.pit(m, math.Cos(a)*R*0.72, math.Sin(a)*R*0.72, 0.18)
	}
}

func pltrBlackspireMass(m *Mesh, b *fleBS, hw float64) {
	black := hexc(0x262122)
	for j := 0; j < 6; j++ {
		ang := float64(j)*math.Pi/3 + math.Pi/6
		ca, sa := math.Cos(ang), math.Sin(ang)
		r := hw * 0.9
		x, y := ca*r, sa*r
		if ca+sa < -1.0 {
			continue
		}
		h := 1.5 + 0.3*float64(j%2)
		m.SetMat(MatStone)
		fleRingZ(m, x, y, []float64{0.05, 0.25, h}, []float64{0.24, 0.2, 0.15}, 6, 0, black.Scale(1.05), false)
		b.ringJoints(m, x, y, 0.25, h, 0.2, 0.15, 6, 0.12)
		pltrIronBand(m, b, x, y, 0.05+h*0.5, 0.18, 6)
		m.SetMat(MatFlat)
		for _, zz := range []float64{0.35, 0.7} {
			p := v3(x+ca*0.2*(1-0.25*zz), y+sa*0.2*(1-0.25*zz), h*zz)
			m.Glow(hexc(0xd04018), p.Add(v3(-sa*0.025, ca*0.025, 0)), p.Add(v3(sa*0.025, -ca*0.025, 0)), p.Add(v3(sa*0.02, -ca*0.02, 0.1)), p.Add(v3(0, 0, 0.13)), p.Add(v3(-sa*0.02, ca*0.02, 0.1)))
		}
		m.SetMat(MatMetal)
		for k := 0; k < 5; k++ {
			a := float64(k) * 2 * math.Pi / 5
			p0 := v3(x+math.Cos(a)*0.14, y+math.Sin(a)*0.14, h)
			xpcSpike(m, p0, p0.Add(v3(math.Cos(a)*0.06, math.Sin(a)*0.06, 0.2+0.06*float64(k%2))), 0.025, b.Iron)
		}
		m.SetMat(MatStone)
		a := v3(x, y, h*0.75)
		c := v3(ca*0.95, sa*0.95, 2.75+0.4)
		f := FrameAlong(a, c, v3(0, 0, 1))
		l := c.Sub(a).Len()
		dtBBox(m, f, 0, l, -0.06, 0.06, -0.04, 0, 0, black.Scale(1.15))
		for q := 0; q < 5; q++ {
			u := l * (float64(q) + 0.5) / 5
			dtBBox(m, f, u-0.015, u+0.015, -0.06, 0.06, 0, 0.06, 0, black.Scale(1.25))
		}
	}
	z0, H := 2.75, 6.0
	for j := 0; j < 6; j++ {
		ang := float64(j)*math.Pi/3 + math.Pi/6
		ca, sa := math.Cos(ang), math.Sin(ang)
		if ca+sa < -0.8 {
			continue
		}
		for _, off := range []float64{-0.12, 0.12} {
			o := v3(ca, sa, 0)
			t := v3(-sa, ca, 0)
			base := o.Mul(0.82).Add(t.Mul(off)).Add(v3(0, 0, z0+H*0.42))
			m.SetMat(MatStone)
			m.Extrude(Frame{base, o, t, v3(0, 0, 1)}, [][2]float64{{0, 0}, {0.35, -0.2}, {0.4, 0.3}, {0.2, 1.0}, {0, 1.2}}, -0.03, 0.03, 0.004, black.Scale(1.1), black.Scale(1.2))
			m.SetMat(MatFlat)
			for k := 0; k < 3; k++ {
				p := base.Add(o.Mul(0.18)).Add(v3(0, 0, 0.1+0.25*float64(k)))
				m.Glow(hexc(0xd04018), p.Add(t.Mul(0.032)), p.Add(t.Mul(0.032)).Add(v3(0, 0, 0.08)), p.Add(t.Mul(0.032)).Add(o.Mul(0.05)).Add(v3(0, 0, 0.08)), p.Add(t.Mul(0.032)).Add(o.Mul(0.05)))
			}
		}
	}
	m.SetMat(MatStone)
	fleBlk(m, hw*0.98, 0, 0.05, 0.12, 0.5, 0.42, 0.5, 0.42, black.Scale(1.2), black.Scale(1.3))
	for _, s := range []float64{-1, 1} {
		for k := 0; k < 4; k++ {
			fleBox(m, hw*0.8+0.12*float64(k), s*0.2, 0.17, 0.02, 0.02, 0.05, black.Scale(1.3), black.Scale(1.4))
		}
	}
	m.SetMat(MatFlat)
	for _, s := range []float64{-1, 1} {
		m.Glow(hexc(0xff5a18), v3(hw*0.75, s*0.23, 0.052), v3(hw*1.2, s*0.23, 0.052), v3(hw*1.2, s*0.6, 0.052), v3(hw*0.75, s*0.6, 0.052))
	}
}

func pltrMallornAge(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	if b.A >= 1 {
		m.SetMat(st.WallM)
		m.ExtrudeZ(b.W.At(S/2, S/2, 0), flgPoly(S*0.3, 12, 0), 0.02, 0.06, 0.008, st.Wall, st.Wall2)
	}
	if b.A >= 3 {
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			x, y := S/2+math.Cos(a)*S*0.36, S/2+math.Sin(a)*S*0.36
			m.SetMat(MatMetal)
			m.Rod(v3(x, y, 0.03), v3(x, y, 0.3), 0.01, 0.007, 6, hexc(0xc8ccd0))
			m.GlowDot(st.Glow, v3(x, y, 0.32), 0.03)
		}
		b.Banner(S*0.86, S*0.86, 0.03, S*0.4)
	}
}

func pltrEntAge(b *flgBB, z float64) {
	S, st, m := b.S, b.st, b.m
	if b.A >= 1 {
		m.SetMat(MatRock)
		for i, q := range [][2]float64{{0.82, 0.3}, {0.2, 0.8}, {0.8, 0.82}} {
			m.LoftF(b.W.At(S*q[0], S*q[1], z).Pitch(math.Pi/2), []float64{0, S * 0.12, S * 0.2}, [][][2]float64{flgIrr(0.06, 0.05, 6, float64(i), 0.2), flgIrr(0.05, 0.04, 6, float64(i)+1, 0.2), flgIrr(0.02, 0.02, 6, 2, 0.1)}, hexc(0x7e8070), true)
			m.SetMat(MatLeaf)
			m.Face(hexc(0x4e6a3a), v3(S*q[0]-0.04, S*q[1]+0.051, z+S*0.1), v3(S*q[0]+0.04, S*q[1]+0.051, z+S*0.11), v3(S*q[0], S*q[1]+0.052, z+S*0.16))
			m.SetMat(MatRock)
		}
	}
	if b.A >= 2 {
		b.Tree(S*0.78, S*0.22, z, S*0.42, false)
	}
	if b.A >= 3 {
		for _, q := range [][2]float64{{0.3, 0.9}, {0.9, 0.55}} {
			m.SetMat(MatMetal)
			m.Rod(v3(S*q[0], S*q[1], z), v3(S*q[0], S*q[1], z+0.28), 0.01, 0.007, 6, hexc(0xc8ccd0))
			m.GlowDot(st.Glow, v3(S*q[0], S*q[1], z+0.3), 0.03)
		}
		b.Banner(S*0.1, S*0.12, z, S*0.36)
	}
}

func pltrSpirekeepMass2(m *Mesh, b *fleBS, hw float64) {
	z0, H := 0.45, 8.3
	black := hexc(0x26292b)
	for _, tt := range []float64{0.3, 0.55, 0.78} {
		z := z0 + H*tt
		r := 0.85 - 0.25*tt + 0.35
		m.SetMat(MatCut)
		fleRingZ(m, 0, 0, []float64{z - 0.12, z, z + 0.04}, []float64{r * 0.75, r, r}, 16, 0, black.Scale(1.2), false)
		for j := 0; j < 16; j += 2 {
			a := float64(j) / 16 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) < -0.7 {
				continue
			}
			fleBox(m, math.Cos(a)*r*0.95, math.Sin(a)*r*0.95, z+0.1, 0.07, 0.07, 0.06, black.Scale(1.3), black.Scale(1.4))
		}
	}
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + 0.3
		b.furnace(m, math.Cos(a)*hw*0.62, math.Sin(a)*hw*0.62, 0.22, 0.6)
	}
	b.scaffold(m, hw*0.2, -hw*0.85, hw*0.6, -hw*0.5, 1.0, 2)
	b.scaffold(m, -hw*0.85, hw*0.2, -hw*0.5, hw*0.6, 0.9, 2)
	for j := 0; j < 12; j++ {
		a := float64(j)/12*2*math.Pi + 0.13
		x, y := math.Cos(a)*hw*0.85, math.Sin(a)*hw*0.85
		m.SetMat(MatMetal)
		m.Rod(v3(x, y, 0.12), v3(x, y, 0.55), 0.02, 0.015, 6, hexc(0x3a3e42))
		m.SetMat(MatFlat)
		m.GlowDot(b.Glow, v3(x, y, 0.58), 0.04)
	}
}

func pltrBlackspireMass2(m *Mesh, b *fleBS, hw float64) {
	black := hexc(0x262122)
	z0, H := 2.75, 6.0
	for _, tt := range []float64{0.4, 0.62, 0.85} {
		z := z0 + H*tt
		r := 1.1 - 0.55*tt + 0.08
		m.SetMat(MatStone)
		fleRingZ(m, 0, 0, []float64{z - 0.1, z, z + 0.05}, []float64{r * 0.85, r * 1.12, r * 1.12}, 12, 0, black.Scale(1.15), false)
		m.SetMat(MatMetal)
		for j := 0; j < 12; j++ {
			a := float64(j) / 12 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) < -0.8 {
				continue
			}
			p := v3(math.Cos(a)*r*1.1, math.Sin(a)*r*1.1, z+0.05)
			xpcSpike(m, p, p.Add(v3(math.Cos(a)*0.1, math.Sin(a)*0.1, 0.25+0.08*float64(j%2))), 0.035, b.Iron)
		}
	}
	for i := 0; i < 3; i++ {
		r := hw * (0.85 - 0.18*float64(i))
		z := 0.05 + float64(i)*0.9
		m.SetMat(MatFlat)
		for j := 0; j < 16; j++ {
			a := (float64(j) + 0.5) / 16 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) < -0.5 {
				continue
			}
			rr := r * (1 - 0.12*0.5)
			p := v3(math.Cos(a)*rr*1.005, math.Sin(a)*rr*1.005, z+0.4)
			t := v3(-math.Sin(a), math.Cos(a), 0)
			m.Glow(hexc(0xc83a14), p.Add(t.Mul(-0.04)), p.Add(t.Mul(0.04)), p.Add(t.Mul(0.04)).Add(v3(0, 0, 0.16)), p.Add(v3(0, 0, 0.22)), p.Add(t.Mul(-0.04)).Add(v3(0, 0, 0.16)))
		}
		m.SetMat(MatMetal)
		for j := 0; j < 8; j++ {
			a := float64(j)/8*2*math.Pi + math.Pi/8
			if math.Cos(a)+math.Sin(a) < -0.5 {
				continue
			}
			p := v3(math.Cos(a)*r*0.97, math.Sin(a)*r*0.97, z+0.75)
			m.Torus(p, v3(math.Cos(a), math.Sin(a), 0), 0.06, 0.014, 8, 3, b.Iron.Scale(1.3))
		}
	}
	zt := z0 + H
	m.SetMat(MatMetal)
	for k := 0; k < 3; k++ {
		z := zt + 0.4 + 0.35*float64(k)
		m.Rod(v3(0.05, -0.32-0.06*float64(k), z), v3(0.05, 0.32+0.06*float64(k), z), 0.03, 0.03, 6, b.Iron)
	}
}

func pltrBlackspireMass3(m *Mesh, b *fleBS, hw float64) {
	black := hexc(0x262122)
	z0, H := 2.75, 6.0
	b.ringJoints(m, 0, 0, z0, z0+H*0.4, 1.1, 0.85, 6, 0.085)
	b.ringJoints(m, 0, 0, z0+H*0.4, z0+H*0.75, 0.85, 0.7, 6, 0.085)
	b.ringJoints(m, 0, 0, z0+H*0.75, z0+H, 0.7, 0.55, 6, 0.085)
	for tier := 0; tier < 2; tier++ {
		r := hw * ternF(tier == 0, 0.6, 0.45)
		z := ternF(tier == 0, 0.95, 1.85)
		pltrBlackspireTowers(m, b, r, z, float64(tier)*math.Pi/6, 1.0-0.2*float64(tier))
	}
	for i := 0; i < 3; i++ {
		rr := hw * (0.85 - 0.18*float64(i))
		zz := 0.05 + float64(i)*0.9
		b.ringJoints(m, 0, 0, zz, zz+0.9, rr*1.003, rr*0.883, 8, 0.075)
	}
	m.SetMat(MatMetal)
	for j := 0; j < 28; j++ {
		a := (float64(j) + 0.5) / 28 * 2 * math.Pi
		if math.Cos(a)+math.Sin(a) < -0.6 {
			continue
		}
		p := v3(math.Cos(a)*hw*0.89, math.Sin(a)*hw*0.89, 0.05)
		xpcSpike(m, p, p.Add(v3(math.Cos(a)*0.08, math.Sin(a)*0.08, 0.24+0.06*float64(j%2))), 0.03, b.Iron)
	}
	_ = black
}

func pltrBlackspireTowers(m *Mesh, b *fleBS, r, z, rot, th float64) {
	black := hexc(0x262122)
	for j := 0; j < 6; j++ {
		ang := float64(j)*math.Pi/3 + rot
		x, y := math.Cos(ang)*r, math.Sin(ang)*r
		if math.Cos(ang)+math.Sin(ang) < -0.9 {
			continue
		}
		m.SetMat(MatStone)
		fleRingZ(m, x, y, []float64{z, z + 0.15, z + th}, []float64{0.17, 0.14, 0.11}, 6, 0, black.Scale(1.08), false)
		b.ringJoints(m, x, y, z+0.15, z+th, 0.14, 0.11, 6, 0.1)
		m.SetMat(MatMetal)
		for k := 0; k < 4; k++ {
			a := float64(k)*math.Pi/2 + 0.4
			p0 := v3(x+math.Cos(a)*0.1, y+math.Sin(a)*0.1, z+th)
			xpcSpike(m, p0, p0.Add(v3(math.Cos(a)*0.05, math.Sin(a)*0.05, 0.18)), 0.022, b.Iron)
		}
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff5a18), v3(x, y, z+th+0.05), 0.05)
		for _, zz := range []float64{0.35, 0.65} {
			p := v3(x+math.Cos(ang)*0.135, y+math.Sin(ang)*0.135, z+th*zz)
			t := v3(-math.Sin(ang), math.Cos(ang), 0)
			m.Glow(hexc(0xd04018), p.Add(t.Mul(-0.02)), p.Add(t.Mul(0.02)), p.Add(t.Mul(0.02)).Add(v3(0, 0, 0.09)), p.Add(t.Mul(-0.02)).Add(v3(0, 0, 0.09)))
		}
	}
}

func pltrSpirekeepMass3(m *Mesh, b *fleBS) {
	z0, H := 0.45, 8.3
	b.ringJoints(m, 0, 0, z0+H*0.5, z0+H, 0.7, 0.6, 8, 0.16)
	for i := 0; i < 4; i++ {
		ang := float64(i)*math.Pi/2 + math.Pi/4
		ca, sa := math.Cos(ang), math.Sin(ang)
		if ca+sa < -0.5 {
			continue
		}
		for k := 0; k < 4; k++ {
			t0, t1 := float64(k)/4, float64(k+1)/4
			d0, d1 := 0.78-0.16*t0, 0.78-0.16*t1
			b.ringJoints(m, ca*(d0+d1)/2, sa*(d0+d1)/2, z0+H*t0, z0+H*t1, 0.55-0.18*t0, 0.55-0.18*t1, 6, 0.16)
		}
	}
}

func pltrWallHalfW(k int, z, h float64) float64 {
	switch k {
	case flgSDwarf:
		return 0.2 - 0.07*z/h
	case flgSElf:
		if z < 0.1 {
			return 0.13 - 0.03*z/0.1
		}
		return 0.1
	}
	if z < 0.15 {
		return 0.17 - 0.03*z/0.15
	}
	return 0.14 - 0.01*(z-0.15)/(h-0.15)
}

func pltrWallSegDetail(b *flgBB, a, c V3, h float64, fort bool) {
	m, st := b.m, b.st
	d := c.Sub(a)
	L := d.Len()
	if L < 1e-6 {
		return
	}
	dir := d.Mul(1 / L)
	side := v3(-dir.Y, dir.X, 0)
	ch := 0.085
	col := st.Wall.Scale(0.68)
	if st.K == flgSDwarf {
		ch, col = 0.12, st.Wall.Scale(0.6)
	}
	if st.K == flgSElf {
		ch, col = 0.13, st.Wall.Scale(0.84)
	}
	t0 := 0.2
	for _, sd := range []float64{-1, 1} {
		n := side.Mul(sd)
		m.SetMat(MatFlat)
		row := 0
		for zz := ch; zz < h-0.06; zz += ch {
			w := pltrWallHalfW(st.K, zz, h) + 0.003
			p0 := a.Add(dir.Mul(t0 * L)).Add(n.Mul(w)).Add(v3(0, 0, zz))
			p1 := c.Add(n.Mul(w)).Add(v3(0, 0, zz))
			m.Groove(p0, p1, n, 0.007, col)
			off := ternF(row%2 == 0, 0.07, 0.0)
			for u := t0*L + 0.04 + off; u < L-0.02; u += 0.14 {
				q := a.Add(dir.Mul(u)).Add(n.Mul(w))
				m.Groove(q.Add(v3(0, 0, zz-ch+0.005)), q.Add(v3(0, 0, zz-0.005)), n, 0.005, col)
			}
			row++
		}
		w := pltrWallHalfW(st.K, h*0.7, h)
		p := a.Add(dir.Mul(L * 0.68)).Add(n.Mul(w))
		f := Frame{p.Add(v3(0, 0, h*0.55)), dir.Mul(sd), n, v3(0, 0, 1)}
		kind := 4
		if st.K == flgSElf {
			kind = 1
		}
		b.Slit(f, 0.035, h*0.2, kind)
		if sd > 0 && st.K != flgSElf && b.A >= 1 {
			q := a.Add(dir.Mul(L * 0.42))
			w0 := pltrWallHalfW(st.K, 0, h)
			fb := Frame{q.Add(n.Mul(w0 - 0.01)), n, dir.Mul(-1), v3(0, 0, 1)}
			m.SetMat(MatCut)
			m.Extrude(Frame{fb.O, fb.X, fb.Y, fb.Z}, [][2]float64{{0, 0}, {0.09, 0}, {0.09, h * 0.18}, {0.04, h * 0.5}, {0.03, h * 0.62}, {0, h * 0.66}}, -0.035, 0.035, 0.005, st.Trim, st.Wall2)
		}
	}
	m.SetMat(MatFlat)
	for u := t0*L + 0.08; u < L-0.02; u += 0.12 {
		q := a.Add(dir.Mul(u))
		m.Groove(q.Add(side.Mul(-0.12)).Add(v3(0, 0, h+0.031)), q.Add(side.Mul(0.12)).Add(v3(0, 0, h+0.031)), v3(0, 0, 1), 0.006, st.Wall.Scale(0.62))
	}
	if fort {
		m.SetMat(MatCut)
		for u := t0*L + 0.06; u < L-0.03; u += 0.1 {
			q := a.Add(dir.Mul(u)).Add(side.Mul(pltrWallHalfW(st.K, h, h)))
			f := Frame{q.Add(v3(0, 0, h-0.01)), dir, side, v3(0, 0, 1)}
			m.Extrude(f, [][2]float64{{-0.014, -0.06}, {0.014, -0.06}, {0.014, 0}, {-0.014, 0}}, -0.005, 0.03, 0.003, st.Trim, st.Wall2)
		}
	}
}

func pltrWallPillarDetail(b *flgBB, h float64) {
	m, st := b.m, b.st
	r0, r1 := 0.25, 0.2
	if st.K == flgSDwarf {
		r0, r1 = 0.26, 0.2
	}
	if st.K == flgSElf {
		r0, r1 = 0.18, 0.16
	}
	b.towerCourses(0.5, 0.5, 0.12, h, r0*0.98, r1*1.01, 8)
	m.SetMat(MatCut)
	band := st.Trim
	if st.K == flgSDwarf {
		band = st.Gold.Scale(0.85)
		m.SetMat(MatMetal)
	}
	m.ExtrudeZ(b.W.At(0.5, 0.5, 0), flgPoly((r0+r1)/2*1.06, 8, math.Pi/8), h*0.35, h*0.35+0.03, 0.005, band, band.Scale(1.08))
	for _, a := range []float64{math.Pi / 4, 0, math.Pi / 2} {
		o := v3(math.Cos(a), math.Sin(a), 0)
		rr := r1 + (r0-r1)*0.35
		f := Frame{v3(0.5, 0.5, h*0.62).Add(o.Mul(rr * 0.96)), v3(-o.Y, o.X, 0), o, v3(0, 0, 1)}
		b.Slit(f, 0.04, h*0.16, ternInt(st.K == flgSElf, 1, 4))
	}
	o := v3(0.707, 0.707, 0)
	if b.A < 1 {
		return
	}
	dltgTorch(b, Frame{v3(0.5, 0.5, h*0.45).Add(o.Mul(r0 * 0.95)), v3(-o.Y, o.X, 0), o, v3(0, 0, 1)})
}

func pltrGateDetail(b *flgBB, L, h, gh, x0, x1 float64) {
	m, st := b.m, b.st
	col := st.Wall.Scale(0.66)
	for _, sd := range []float64{-1, 1} {
		y := 0.5 + sd*0.302
		n := v3(0, sd, 0)
		m.SetMat(MatFlat)
		row := 0
		for zz := gh + 0.07; zz < h-0.02; zz += 0.075 {
			m.Groove(v3(x0, y, zz), v3(x1, y, zz), n, 0.007, col)
			off := ternF(row%2 == 0, 0.06, 0)
			for u := x0 + 0.05 + off; u < x1-0.03; u += 0.12 {
				m.Groove(v3(u, y, zz-0.07), v3(u, y, zz-0.005), n, 0.005, col)
			}
			row++
		}
	}
	m.SetMat(MatCut)
	for u := x0 + 0.06; u < x1-0.03; u += 0.12 {
		f := Frame{v3(u, 0.8, h-0.02), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		m.Extrude(f, [][2]float64{{-0.018, -0.08}, {0.018, -0.08}, {0.018, 0}, {-0.018, 0}}, -0.005, 0.05, 0.003, st.Trim, st.Wall2)
	}
	m.ExtrudeZ(b.W, flgRect(x0, 0.8, x1, 0.85), h-0.02, h+0.01, 0.004, st.Trim, st.Wall2)
	m.SetMat(MatMetal)
	iron := hexc(0x3a3c3e)
	cx := L / 2
	w := (x1 - x0) * 0.46
	zb := gh * 0.72
	for u := -w; u <= w+1e-6; u += w / 4 {
		m.Rod(v3(cx+u, 0.72, zb), v3(cx+u, 0.72, gh*0.98), 0.01, 0.01, 4, iron)
	}
	for _, zz := range []float64{zb + 0.02, (zb + gh) / 2} {
		m.Rod(v3(cx-w, 0.72, zz), v3(cx+w, 0.72, zz), 0.008, 0.008, 4, iron)
	}
	for _, s := range []float64{-1, 1} {
		if b.A >= 1 {
			dltgTorch(b, Frame{v3(cx+s*(x1-x0)*0.62, 0.82, gh*0.55), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)})
		}
		if b.A < 2 {
			continue
		}
		b.WallBanner(Frame{v3(cx+s*(x1-x0)*0.34, 0.81, h-0.04), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.1, (h-gh)*0.8)
	}
}

func pltrWallH() float64 {
	return 0.88 + 0.04*float64(max(0, min(3, sfWallAge)))
}

func pltrGoodWallAge(b *flgBB, h float64) {
	if b.A >= 2 {
		for _, a := range []float64{0, math.Pi / 2} {
			o := v3(math.Cos(a), math.Sin(a), 0)
			f := Frame{v3(0.5, 0.5, h*0.92).Add(o.Mul(0.235)), v3(-o.Y, o.X, 0), o, v3(0, 0, 1)}
			b.WallBanner(f, 0.09, h*0.32)
		}
	}
	if b.A >= 3 {
		b.m.SetMat(MatMetal)
		b.m.ExtrudeZ(b.W.At(0.5, 0.5, 0), flgPoly(0.23, 8, math.Pi/8), h*0.18, h*0.18+0.03, 0.005, b.st.Gold.Scale(0.8), b.st.Gold)
	}
}

func pltrGoodGateAge(b *flgBB, L, h float64) {
	if b.A < 2 {
		return
	}
	m, st := b.m, b.st
	cx := L / 2
	m.SetMat(st.WallM)
	m.ExtrudeZ(b.W, flgRect(cx-0.35, 0.24, cx+0.35, 0.76), h, h+0.16, 0.008, st.Wall, st.Wall2)
	b.Emblem(Frame{v3(cx, 0.76, h+0.08), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.14)
	if b.A >= 3 {
		b.MerlonRect(cx-0.33, 0.26, cx+0.33, 0.74, h+0.16, 0.05, 0.09)
		for _, s := range []float64{-1, 1} {
			top := b.Tower(cx+s*0.27, 0.5, h+0.16, 0.07, 0.18, -1)
			b.Spire(cx+s*0.27, 0.5, top, 0.08, 0.2, 8)
		}
	}
}

func pltrGobWall(m *Mesh, b *fleBS, f Frame, x0, l, h float64) {
	if l-x0 < 0.15 {
		return
	}
	P := func(x, y, z float64) V3 {
		return f.P(x, y, z)
	}
	a := b.Age
	old := m.SetMat(MatFur)
	xm := (x0 + l) / 2
	hide := b.Cloth.Mix(b.PC, 0.25)
	m.Face(hide, P(xm-0.12, 0.055, h*0.25), P(xm+0.12, 0.055, h*0.22), P(xm+0.1, 0.06, h*0.62), P(xm-0.11, 0.06, h*0.6))
	m.SetMat(MatFlat)
	for _, q := range [][2]float64{{-0.11, 0.26}, {0.1, 0.24}, {-0.1, 0.58}, {0.09, 0.6}} {
		m.Stud(P(xm+q[0], 0.062, h*q[1]), f.Y, 0.008, 0.004, hexc(0x2a2018))
	}
	bone := hexc(0xd8d0b4)
	for x := x0 + 0.07; x < l-0.03; x += 0.13 {
		p := P(x, 0.05, h*0.82)
		dtTaper(m, p, p.Add(f.Y.Mul(0.09)).Add(v3(0, 0, 0.03)), V3{}, 0.01, 0.001, 4, bone)
	}
	if a >= 1 {
		m.SetMat(MatBark)
		p := P(xm+0.16, -0.1, 0)
		m.Rod(p, p.Add(v3(0, 0, h+0.18)), 0.016, 0.012, 5, b.Wood.Scale(0.8))
		b.skull(m, p.Add(v3(0, 0, h+0.2)), 0.035)
		b.skull(m, p.Add(v3(0, 0, h+0.08)), 0.03)
	}
	if a >= 2 {
		m.SetMat(MatPlank)
		dtBBox(m, f, x0, l, -0.22, -0.06, h*0.62, h*0.62+0.025, 0, b.Wood.Scale(1.05))
		m.SetMat(MatFlat)
		for x := x0 + 0.06; x < l-0.02; x += 0.07 {
			m.Face(b.Wood.Scale(0.55), P(x-0.003, -0.22, h*0.62+0.026), P(x+0.003, -0.22, h*0.62+0.026), P(x+0.003, -0.06, h*0.62+0.026), P(x-0.003, -0.06, h*0.62+0.026))
		}
		m.SetMat(MatBark)
		for x := x0 + 0.08; x < l-0.03; x += 0.2 {
			m.Rod(P(x, -0.2, 0.02), P(x, -0.2, h*0.62), 0.014, 0.012, 4, b.Wood.Scale(0.8))
			m.Rod(P(x, -0.2, h*0.3), P(x, -0.07, h*0.6), 0.01, 0.01, 4, b.Wood.Scale(0.75))
		}
	}
	if a >= 3 {
		m.SetMat(MatBark)
		p := P(xm-0.16, -0.12, 0)
		m.Rod(p, p.Add(v3(0, 0, h+0.35)), 0.012, 0.01, 4, b.Wood)
		m.SetMat(MatCloth)
		top := p.Add(v3(0, 0, h+0.33))
		m.Face(b.PC.Scale(0.8), top, top.Add(f.Y.Mul(0.004)).Add(f.X.Mul(0.14)), top.Add(f.X.Mul(0.12)).Add(v3(0, 0, -0.18)), top.Add(f.X.Mul(0.03)).Add(v3(0, 0, -0.22)))
		m.SetMat(MatMetal)
		q := P(xm, 0.07, h*0.7)
		m.Rod(q, q.Add(f.Y.Mul(0.05)).Add(v3(0, 0, 0.04)), 0.006, 0.005, 4, b.Iron)
		m.SetMat(MatFlat)
		m.GlowDot(b.Glow, q.Add(f.Y.Mul(0.05)).Add(v3(0, 0, 0.08)), 0.025)
	}
	m.SetMat(old)
}

func pltrEvilGate(b *fleBS, L, h, dz, dh float64) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	m.Begin(1)
	a := b.Age
	gob := b.Fac == fleGob
	if !gob {
		for _, u := range []float64{0.4, L - 0.4} {
			for _, zz := range []float64{0.3, 0.62} {
				pltrIronBand(m, b, u, 0.5, 0.05+h*zz, 0.32*(1-0.06*zz), ternInt(b.Fac == fleAshland, 6, 8))
			}
		}
		m.SetMat(MatCut)
		for u := 0.82; u < L-0.8; u += 0.14 {
			m.Extrude(Frame{v3(u, 0.72, h*0.95), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.02, -0.1}, {0.02, -0.1}, {0.02, 0}, {-0.02, 0}}, 0, 0.07, 0.003, b.Stone2, b.Stone2.Scale(1.1))
		}
		m.SetMat(MatFlat)
		for u := 0.9; u < L-0.85; u += 0.28 {
			m.Face(b.Shadow, v3(u-0.03, 0.73, h*0.9), v3(u+0.03, 0.73, h*0.9), v3(u+0.03, 0.79, h*0.9), v3(u-0.03, 0.79, h*0.9))
		}
	} else {
		m.SetMat(MatCloth)
		for _, u := range []float64{0.4, L - 0.4} {
			for _, zz := range []float64{0.3, 0.55} {
				m.Torus(v3(u, 0.5, h*zz), v3(0, 0, 1), 0.33, 0.012, 10, 3, hexc(0x7a6a4a))
			}
		}
		m.SetMat(MatFur)
		hide := b.Cloth.Mix(b.PC, 0.3)
		for i := 0; i < 4; i++ {
			u := 0.85 + (L-1.7)*float64(i)/3
			m.Face(hide.Scale(0.9+0.08*float64(i%2)), v3(u-0.1, 0.63, h*0.84), v3(u+0.1, 0.63, h*0.84), v3(u+0.08, 0.64, h*0.84-0.22-0.04*float64(i%2)), v3(u-0.09, 0.64, h*0.84-0.25))
		}
	}
	m.SetMat(MatMetal)
	for _, u := range []float64{L/2 - 0.3, L/2 + 0.3} {
		top := v3(u, 0.6, h*0.86)
		m.Torus(top, v3(1, 0, 0), 0.04, 0.01, 8, 3, b.Iron.Scale(1.3))
		bot := v3(u, 0.56, dz+dh*0.9)
		for i := 0; i < 6; i++ {
			p := lerp3(top, bot, (float64(i)+0.5)/6)
			m.Torus(p, ternV(i%2 == 0, v3(1, 0, 0), v3(0, 1, 0)), 0.014, 0.004, 6, 3, b.Iron.Scale(1.2))
		}
	}
	if a >= 1 {
		for _, u := range []float64{0.78, L - 0.78} {
			p := v3(u, 0.74, h*0.5)
			m.SetMat(MatMetal)
			m.Rod(p, p.Add(v3(0, 0.05, 0.04)), 0.007, 0.006, 4, b.Iron)
			m.SetMat(MatFlat)
			m.GlowDot(b.Glow, p.Add(v3(0, 0.05, 0.09)), 0.03)
		}
	}
	if a >= 2 && !gob {
		for _, u := range []float64{0.4, L - 0.4} {
			pltrHangCloth(m, b, Frame{v3(u, 0.83, h*0.82), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.14, h*0.32)
		}
	}
	if a >= 3 && !gob {
		for _, u := range []float64{0.4, L - 0.4} {
			b.banner(m, v3(u+0.15, 0.68, h+0.1), 0.75, 1)
		}
	}
	if a >= 3 {
		switch b.Fac {
		case fleAshland:
			m.SetMat(MatMetal)
			for i := 0; i < 7; i++ {
				u := 0.8 + (L-1.6)*float64(i)/6
				hh := 0.14 + 0.08*float64(1-abs(i-3)%2) + 0.06*float64(3-abs(i-3))/3
				xpcSpike(m, v3(u, 0.5, h*0.95+0.06), v3(u, 0.58, h*0.95+0.06+hh), 0.03, b.Iron)
			}
		case fleIronvale:
			m.SetMat(MatPlank)
			fleBlk(m, L/2, 0.82, h*0.95, h*0.95+0.03, L-1.3, 0.16, L-1.3, 0.16, b.Wood, b.Wood.Scale(1.1))
			m.SetMat(MatBark)
			for u := 0.75; u < L-0.7; u += 0.25 {
				m.Rod(v3(u, 0.9, h*0.95), v3(u, 0.9, h*0.95+0.14), 0.01, 0.01, 4, b.Wood.Scale(0.85))
				m.Rod(v3(u, 0.9, h*0.95), v3(u, 0.74, h*0.8), 0.009, 0.009, 4, b.Wood.Scale(0.8))
			}
			m.Rod(v3(0.75, 0.9, h*0.95+0.13), v3(L-0.75, 0.9, h*0.95+0.13), 0.008, 0.008, 4, b.Wood)
		case fleAng:
			for _, s := range []float64{-1, 1} {
				x := L/2 + s*0.4
				m.SetMat(b.SM)
				fleRingZ(m, x, 0.5, []float64{h * 0.95, h*0.95 + 0.22}, []float64{0.07, 0.065}, 6, 0, b.Stone, false)
				m.SetMat(MatSlate)
				fleRingZ(m, x, 0.5, []float64{h*0.95 + 0.22, h*0.95 + 0.5}, []float64{0.09, 0.004}, 6, 0, b.Roof, false)
			}
		default:
			for i := 0; i < 5; i++ {
				b.skull(m, v3(0.9+(L-1.8)*float64(i)/4, 0.72, h*0.85+0.1), 0.04)
			}
		}
	}
	return m
}

func pltrEvilPillarAge(m *Mesh, b *fleBS, cx, cy, h float64) {
	a := b.Age
	gob := b.Fac == fleGob
	if a >= 1 {
		p := v3(cx+0.15, cy+0.15, h*0.55)
		m.SetMat(MatMetal)
		m.Rod(p, p.Add(v3(0.04, 0.04, 0.04)), 0.007, 0.006, 4, b.Iron)
		m.SetMat(MatFlat)
		m.GlowDot(b.Glow, p.Add(v3(0.04, 0.04, 0.09)), 0.028)
	}
	if a >= 2 {
		if gob {
			m.SetMat(MatCloth)
			m.Torus(v3(cx, cy, h*0.5), v3(0, 0, 1), 0.07, 0.01, 8, 3, hexc(0x7a6a4a))
		} else {
			pltrIronBand(m, b, cx, cy, h*0.7, 0.19, 8)
		}
	}
	if a >= 3 {
		b.banner(m, v3(cx-0.05, cy+0.22, 0.02), h+0.12, 1)
	}
}

var pwc3NoFill bool

func pwc3LgWall(b *fwbB, a, c V3, h float64) {
	m := b.m
	d := c.Sub(a)
	d.Z = 0
	l := d.Len()
	if l < 0.02 {
		return
	}
	F := Frame{a.Add(c).Mul(0.5), d.Mul(1 / l), v3(-d.Y/l, d.X/l, 0), v3(0, 0, 1)}
	F.O.Z = a.Z
	m.SetMat(MatMetal)
	prof := [][2]float64{{-0.035, 0}, {0.035, 0}, {0.03, h * 0.8}, {0.014, h}, {-0.014, h}, {-0.03, h * 0.8}}
	m.LoftF(F, []float64{-l / 2, l / 2}, [][][2]float64{prof, prof}, b.stone, true)
	n := max(1, int(math.Round(l/0.12)))
	for _, s := range []float64{-1, 1} {
		m.SetMat(MatFlat)
		for i := 0; i <= n; i++ {
			x := -l/2 + l*float64(i)/float64(n)
			b.line(F.P(x, s*0.036, 0.01), F.P(x, s*0.031, h*0.8), F.Y.Mul(s), 0.006, b.dark)
		}
		m.Glow(b.glow.Scale(0.8), F.P(-l*0.3, s*0.037, h*0.42), F.P(l*0.3, s*0.037, h*0.42), F.P(l*0.3, s*0.036, h*0.47), F.P(-l*0.3, s*0.036, h*0.47))
		m.SetMat(MatMetal)
		for i := 0; i < n; i++ {
			x := -l/2 + l*(float64(i)+0.5)/float64(n)
			m.Stud(F.P(x, s*0.034, h*0.2), F.Y.Mul(s), 0.007, 0.005, b.metal.Scale(1.3))
			m.Stud(F.P(x, s*0.032, h*0.65), F.Y.Mul(s), 0.007, 0.005, b.metal.Scale(1.3))
		}
	}
	m.SetMat(MatRock)
	for i := 0; i < n+1; i++ {
		x := -l/2 + l*(float64(i)+0.5)/float64(n+1)
		ht := 0.05 + 0.03*float64(i%2)
		fwbClaw(m, []V3{F.P(x, 0, h-0.01), F.P(x+0.01, 0, h+ht*0.6), F.P(x-0.005, 0, h+ht)}, 0.018, b.dark.Scale(1.6))
	}
}

func pwc3LgArch(b *fwbB, a, c V3, rise, w float64) {
	m := b.m
	mid := a.Add(c).Mul(0.5).Add(v3(0, 0, rise))
	m.SetMat(MatRock)
	fwbPath(m, []V3{a, a.Add(mid).Mul(0.5).Add(v3(0, 0, rise*0.4)), mid, c.Add(mid).Mul(0.5).Add(v3(0, 0, rise*0.4)), c}, w, w, 1.1, 8, b.stoneD)
	m.SetMat(MatMetal)
	for i := 1; i < 6; i++ {
		t := float64(i) / 6
		p := lerp3(lerp3(a, mid, t), lerp3(mid, c, t), t)
		fwbClaw(m, []V3{p.Add(v3(0, 0, w*0.6)), p.Add(v3(0, 0, w*2.4)), p.Add(v3(0.01, 0, w*3.6))}, w*0.4, b.stoneD.Scale(1.4))
	}
	fwbRod(m, mid.Add(v3(0, 0, -w)), mid.Add(v3(0, 0, -0.08)), 0.004, 0.004, 4, b.metal)
	fwbCrystal(m, mid.Add(v3(0, 0, -0.18)), 0.03, 0.1, b.glow)
}

func pwc3LgAge(b *fwbB) {
	a := b.age
	switch b.k {
	case BTownCenter:
		if a >= 1 {
			pwc3LgWall(b, v3(-0.4, 0.28, 0.08), v3(-0.4, -0.4, 0.08), 0.16)
			pwc3LgWall(b, v3(-0.4, -0.4, 0.08), v3(0.28, -0.4, 0.08), 0.16)
		}
		if a >= 2 {
			lgTower(b, -0.38, 0.32, 0.08, 0.36, 0.06)
			lgTower(b, 0.32, -0.38, 0.08, 0.36, 0.06)
		}
		if a >= 3 {
			ph := 0.62 + 0.06*float64(a)
			f := fwbWF(0, 0, 0.14, math.Pi/4)
			pwc3LgArch(b, f.P(-0.3, 0, ph+0.02), f.P(0.3, 0, ph+0.02), 0.16, 0.035)
			lgPwrnode(b, -0.24, -0.24, 0.14, 0.09, 0.86, math.Pi/4, true)
		}
	case BMonastery:
		if a >= 1 {
			for i := 0; i < 4; i++ {
				a0 := 0.8*math.Pi + float64(i)/4*0.9*math.Pi
				a1 := 0.8*math.Pi + float64(i+1)/4*0.9*math.Pi
				pwc3LgWall(b, v3(math.Cos(a0)*0.37, math.Sin(a0)*0.37, 0.115), v3(math.Cos(a1)*0.37, math.Sin(a1)*0.37, 0.115), 0.14)
			}
		}
		if a >= 2 {
			for _, an := range []float64{0.8 * math.Pi, 1.7 * math.Pi} {
				lgTower(b, math.Cos(an)*0.37, math.Sin(an)*0.37, 0.1, 0.34, 0.055)
			}
		}
		if a >= 3 {
			lgPwrnode(b, 0, 0, 0.52, 0.07, 0.34, math.Pi/4, true)
		}
	case BUniversity:
		if a >= 1 {
			p1 := v3(math.Cos(2.3)*0.36, math.Sin(2.3)*0.36, 0.1)
			p2 := v3(math.Cos(4.4)*0.36, math.Sin(4.4)*0.36, 0.1)
			p3 := v3(math.Cos(6.5)*0.36, math.Sin(6.5)*0.36, 0.1)
			pwc3LgWall(b, p1, p2, 0.12)
			pwc3LgWall(b, p2, p3, 0.12)
		}
		if a >= 2 {
			m := b.m
			z := 0.42
			m.SetMat(MatMetal)
			b.tier(0, 0, math.Pi/4, [][4]float64{{z, 0.3, 0.3, 0.06}, {z + 0.04, 0.36, 0.36, 0.08}, {z + 0.06, 0.3, 0.3, 0.06}}, b.stoneD)
			lgSpikes(m, v3(-0.17, 0.17, z+0.06), v3(0.085, 0, 0), v3(0, 0.5, 1).Norm(), 5, 0.06, 0.012, b.stoneD.Scale(1.4))
			lgSpikes(m, v3(0.17, -0.17, z+0.06), v3(0, 0.085, 0), v3(0.5, 0, 1).Norm(), 5, 0.06, 0.012, b.stoneD.Scale(1.4))
			for i := 0; i < 3; i++ {
				an := float64(i)*2.1 + 0.2
				fwbBeam(m, v3(math.Cos(an)*0.36, math.Sin(an)*0.36, 0.28), v3(math.Cos(an)*0.16, math.Sin(an)*0.16, z), 0.024, 0.024, b.metal.Scale(0.8))
			}
		}
		if a >= 3 {
			top := 0.72 + 0.03*float64(a)
			lgPwrnode(b, 0, 0, top+0.28, 0.06, 0.26, math.Pi/4, true)
		}
	case BCastle:
		if a >= 1 {
			pwc3LgWall(b, v3(-0.42, 0.28, 0.09), v3(-0.42, -0.3, 0.09), 0.12)
			pwc3LgWall(b, v3(-0.3, -0.42, 0.09), v3(0.28, -0.42, 0.09), 0.12)
		}
		if a >= 2 {
			m := b.m
			m.SetMat(MatRock)
			b.tier(-0.2, 0, 0, [][4]float64{{0.17, 0.14, 0.4, 0.03}, {0.25, 0.12, 0.38, 0.03}}, b.stoneD)
			lgTower(b, -0.22, 0.26, 0.17, 0.32, 0.05)
			lgTower(b, -0.22, -0.26, 0.17, 0.32, 0.05)
		}
		if a >= 3 {
			pwc3LgArch(b, v3(-0.22, 0.26, 0.62), v3(-0.22, -0.26, 0.62), 0.14, 0.03)
		}
	case BWonder:
		if a >= 1 {
			pwc3LgWall(b, v3(-0.42, 0.3, 0.1), v3(-0.42, -0.42, 0.1), 0.12)
			pwc3LgWall(b, v3(-0.42, -0.42, 0.1), v3(0.3, -0.42, 0.1), 0.12)
		}
		f := fwbWF(-0.08, -0.08, 0.34, math.Pi/4)
		if a >= 2 {
			for _, s := range []float64{-1, 1} {
				p := f.P(s*0.42, -0.06, 0)
				lgTower(b, p.X, p.Y, 0.26, 0.5, 0.06)
			}
		}
		if a >= 3 {
			pwc3LgArch(b, f.P(-0.42, -0.06, 0.92), f.P(0.42, -0.06, 0.92), 0.22, 0.04)
		}
	case BAirbase:
		if a >= 1 {
			lgTower(b, -0.32, 0.26, 0.02, 0.42, 0.07)
		}
		if a >= 2 {
			pwc3LgArch(b, v3(-0.3, 0.24, 0.5), v3(-0.02, 0.02, 0.62), 0.06, 0.025)
		}
		if a >= 3 {
			lgTower(b, 0.26, -0.32, 0.02, 0.36, 0.06)
			lgPwrnode(b, 0, 0, 0.98, 0.05, 0.24, math.Pi/4, true)
		}
	}
}

func pwc3UdAge(b *fwbB) {
	if b.k != BTownCenter {
		return
	}
	m := b.m
	a := b.age
	z1 := 0.02 + 0.07
	q := 0.385
	if a >= 1 {
		for _, s := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			x, y := s[0]*q, s[1]*q
			m.SetMat(MatStone)
			b.poly(x, y, 8, math.Pi/8, [][2]float64{{z1, 0.06}, {z1 + 0.03, 0.055}, {z1 + 0.22, 0.05}}, b.stone.Scale(0.95))
			m.SetMat(MatCut)
			b.poly(x, y, 8, math.Pi/8, [][2]float64{{z1 + 0.22, 0.062}, {z1 + 0.25, 0.062}}, b.stoneD)
			m.SetMat(MatSlate)
			b.poly(x, y, 8, math.Pi/8, [][2]float64{{z1 + 0.25, 0.066}, {z1 + 0.3, 0.04}, {z1 + 0.4, 0.002}}, b.roof)
			b.slit(fwbWF(x+0.05, y, 0, 0), 0, z1+0.14, 0.014, 0.05, b.glow)
			b.slit(fwbWF(x, y+0.05, 0, math.Pi/2), 0, z1+0.14, 0.014, 0.05, b.glow)
			fwbSkull(m, v3(x+s[0]*0.04, y+s[1]*0.04, z1+0.2), v3(s[0], s[1], 0).Norm(), 0.03, b.bone, b.glow)
		}
	}
	if a >= 2 {
		wall := func(p0, p1 V3) {
			d := p1.Sub(p0)
			l := d.Len()
			F := Frame{p0.Add(p1).Mul(0.5), d.Mul(1 / l), v3(-d.Y/l, d.X/l, 0), v3(0, 0, 1)}
			m.SetMat(MatCut)
			m.BevelBox(Frame{F.O.Add(v3(0, 0, 0.06)), F.X, F.Y, F.Z}, l/2, 0.022, 0.06, 0.006, b.stoneD, b.stone)
			n := int(l / 0.06)
			for i := 0; i < n; i++ {
				x := -l/2 + l*(float64(i)+0.5)/float64(n)
				m.BevelBox(Frame{F.P(x, 0, 0.135), F.X, F.Y, F.Z}, 0.012, 0.024, 0.015, 0.003, b.stoneD, b.stone.Scale(1.1))
			}
			m.SetMat(MatFlat)
			for _, s := range []float64{-1, 1} {
				b.line(F.P(-l/2, s*0.0225, 0.05), F.P(l/2, s*0.0225, 0.05), F.Y.Mul(s), 0.004, b.stoneD.Scale(0.6))
			}
		}
		g := q - 0.065
		wall(v3(q, -g, z1), v3(q, -0.1, z1))
		wall(v3(q, 0.1, z1), v3(q, g, z1))
		wall(v3(-g, q, z1), v3(g, q, z1))
		wall(v3(-q, -g, z1), v3(-q, g, z1))
		wall(v3(-g, -q, z1), v3(g, -q, z1))
		for _, s := range []float64{-1, 1} {
			udSpire(b, q, s*0.1, z1, 0.04, 0.34, false)
		}
	}
	if a >= 3 {
		m.SetMat(MatCut)
		for _, s := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			p0 := v3(s[0]*q, s[1]*q, z1+0.2)
			p1 := v3(s[0]*0.26, s[1]*0.26, 0.5)
			fwbBeam(m, p0, p1, 0.03, 0.035, b.stoneD)
			m.SetMat(MatRock)
			fwbClaw(m, []V3{p0.Add(v3(0, 0, 0.18)), p0.Add(v3(s[0]*0.02, s[1]*0.02, 0.26)), p0.Add(v3(-s[0]*0.01, -s[1]*0.01, 0.34))}, 0.018, b.bone)
			m.SetMat(MatCut)
		}
		udSpire(b, -0.2, -0.2, 0.7, 0.05, 0.3, true)
	}
}

func pwc3LgRivets(b *fwbB, f Frame, l, z float64) {
	n := max(2, int(l/0.05))
	for i := 0; i <= n; i++ {
		u := -l/2 + l*float64(i)/float64(n)
		b.m.Stud(f.P(u, 0.004, z), f.Y, 0.006, 0.005, b.metal.Scale(1.3))
	}
}

func pwc3LgRunes(b *fwbB, f Frame, u, z, l float64) {
	m := b.m
	old := m.SetMat(MatFlat)
	n := max(3, int(l/0.035))
	for i := 0; i < n; i++ {
		x := u - l/2 + l*(float64(i)+0.5)/float64(n)
		h := 0.012 + 0.008*float64(i%3)
		k := 0.004 * float64(i%2*2-1)
		m.Glow(b.glow.Scale(0.85), f.P(x-0.004, 0.005, z), f.P(x+0.004, 0.005, z), f.P(x+0.004+k, 0.005, z+h), f.P(x-0.004+k, 0.005, z+h))
	}
	m.SetMat(old)
}

func pwc3LgBody(b *fwbB) {
	m := b.m
	jc := b.dark.Scale(1.4)
	a := float64(b.age)
	switch b.k {
	case BBarracks:
		b.courses(-0.06, -0.06, 0.58, 0.58, 0.07, 0.4, 0.46/0.58, jc)
		b.courses(-0.02, -0.02, 0.84, 0.84, 0.02, 0.07, 0.95, jc)
		b.courses(0.24, -0.06, 0.12, 0.26, 0.07, 0.37, 1, jc)
		for dir := 0; dir < 2; dir++ {
			ang := float64(dir) * math.Pi / 2
			c, s := math.Cos(ang), math.Sin(ang)
			pwc3LgRivets(b, fwbWF(-0.02+c*0.42, -0.02+s*0.42, 0, ang), 0.76, 0.055)
			pwc3LgRivets(b, fwbWF(-0.06+c*0.25, -0.06+s*0.25, 0, ang), 0.46, 0.42)
			pwc3LgRunes(b, fwbWF(-0.06+c*0.272, -0.06+s*0.272, 0, ang), 0, 0.12, 0.3)
			lgSpikes(m, v3(-0.06, -0.06, 0.45).Add(v3(c, s, 0).Mul(0.26)).Add(v3(-s, c, 0).Mul(-0.22)), v3(-s, c, 0).Mul(0.07), v3(c*0.5, s*0.5, 1).Norm(), 7, 0.045, 0.01, b.stoneD.Scale(1.3))
		}
	case BBlacksmith:
		b.courses(-0.04, -0.04, 0.74, 0.66, 0.02, 0.14, 0.96, jc)
		b.courses(-0.26, -0.26, 0.22, 0.18, 0.08, 0.3, 0.92, jc)
		for _, q := range [][2]float64{{-0.36, -0.32}, {0.28, -0.32}, {-0.36, 0.24}, {0.28, 0.24}} {
			m.SetMat(MatMetal)
			for _, z := range []float64{0.16, 0.24, 0.32} {
				b.poly(q[0], q[1], 6, 0, [][2]float64{{z, 0.033}, {z + 0.012, 0.033}}, b.metal.Scale(0.9))
			}
			for k := 0; k < 3; k++ {
				an := float64(k)*2.1 + 0.5
				m.Stud(v3(q[0]+math.Cos(an)*0.031, q[1]+math.Sin(an)*0.031, 0.2), v3(math.Cos(an), math.Sin(an), 0), 0.006, 0.005, b.metal.Scale(1.3))
			}
		}
		m.SetMat(MatRock)
		for _, z := range []float64{0.4, 0.55, 0.7} {
			b.poly(-0.3, -0.32, 6, 0, [][2]float64{{z, 0.06}, {z + 0.018, 0.06}}, b.stone)
		}
		pwc3LgRunes(b, fwbWF(0.05, -0.06, 0, 0), 0, 0.11, 0.06)
		pwc3LgRivets(b, fwbWF(0.33, -0.04, 0, 0), 0.6, 0.11)
		pwc3LgRivets(b, fwbWF(-0.04, 0.29, 0, math.Pi/2), 0.68, 0.11)
	case BMarket:
		m.SetMat(MatFlat)
		pwc3Joints(b, 0, 0, 0.301, 0.022, 0.04, 24, 0.1, jc)
		for i := 0; i < 12; i++ {
			an := float64(i)*math.Pi/6 + 0.26
			o := v3(math.Cos(an), math.Sin(an), 0)
			b.line(o.Mul(0.1).Add(v3(0, 0, 0.0415)), o.Mul(0.29).Add(v3(0, 0, 0.0415)), v3(0, 0, 1), 0.004, jc)
		}
		m.SetMat(MatMetal)
		for _, z := range []float64{0.2, 0.32, 0.46, 0.58} {
			b.tier(0, 0, math.Pi/4, [][4]float64{{z, 0.066 - 0.008*(z-0.2)/0.38*2, 0.066 - 0.008*(z-0.2)/0.38*2, 0.01}, {z + 0.015, 0.066 - 0.008*(z-0.2)/0.38*2, 0.066 - 0.008*(z-0.2)/0.38*2, 0.01}}, b.metal)
		}
		for i := 0; i < 2; i++ {
			an := math.Pi/4 + float64(i)*math.Pi/2
			pwc3LgRunes(b, fwbWF(math.Cos(an)*0.032, math.Sin(an)*0.032, 0, an), 0, 0.14, 0.04)
		}
		m.SetMat(MatMetal)
		for i := 0; i < 8; i++ {
			an := float64(i) * math.Pi / 4
			m.Stud(v3(math.Cos(an)*0.29, math.Sin(an)*0.29, 0.04), v3(0, 0, 1), 0.01, 0.006, b.metal.Scale(1.2))
		}
	case BTownCenter:
		b.courses(0, 0, 0.86, 0.86, 0.02, 0.08, 0.98, jc)
		b.courses(0, 0, 0.7, 0.7, 0.085, 0.14, 0.98, jc)
		for dir := 0; dir < 2; dir++ {
			ang := float64(dir) * math.Pi / 2
			pwc3LgRivets(b, fwbWF(math.Cos(ang)*0.43, math.Sin(ang)*0.43, 0, ang), 0.8, 0.06)
			pwc3LgRunes(b, fwbWF(math.Cos(ang)*0.352, math.Sin(ang)*0.352, 0, ang), 0, 0.1, 0.5)
		}
	case BMonastery:
		m.SetMat(MatFlat)
		pwc3Joints(b, 0, 0, 0.401, 0.025, 0.08, 24, 0.1, jc)
		pwc3Joints(b, 0, 0, 0.241, 0.088, 0.12, 16, 0.15, jc)
		pwc3Ring(b, 0, 0, 0.395, 0.05, 8, math.Pi/8, jc)
		for i := 0; i < 3; i++ {
			an := math.Pi*0.75 + float64(i)*math.Pi*0.5 - math.Pi*0.5
			x, y := math.Cos(an)*0.32, math.Sin(an)*0.32
			o := v3(-math.Cos(an), -math.Sin(an), 0)
			for k := -1; k <= 1; k++ {
				p := v3(x, y, 0).Add(o.Mul(0.05)).Add(v3(-o.Y, o.X, 0).Mul(0.025 * float64(k)))
				b.line(p.Add(v3(0, 0, 0.1)), p.Add(v3(0, 0, 0.29)), o, 0.004, b.stoneD.Scale(0.6))
			}
		}
	case BUniversity:
		b.courses(0, 0, 0.7, 0.7, 0.02, 0.1, 0.86, jc)
		b.courses(0, 0, 0.6, 0.6, 0.1, 0.2, 1, jc)
		for dir := 0; dir < 2; dir++ {
			ang := float64(dir) * math.Pi / 2
			pwc3LgRivets(b, fwbWF(math.Cos(ang)*0.3, math.Sin(ang)*0.3, 0, ang), 0.56, 0.18)
		}
		pwc3LgRunes(b, fwbWF(0.302, 0, 0, 0), 0, 0.28, 0.1)
	case BCastle:
		b.courses(0, 0, 0.82, 0.82, 0.02, 0.09, 0.96, jc)
		b.courses(0, 0, 0.6, 0.6, 0.095, 0.17, 0.96, jc)
		for dir := 0; dir < 2; dir++ {
			ang := float64(dir) * math.Pi / 2
			pwc3LgRivets(b, fwbWF(math.Cos(ang)*0.41, math.Sin(ang)*0.41, 0, ang), 0.74, 0.085)
		}
	case BWonder:
		z, w := 0.02, 0.92
		for i := 0; i < 4; i++ {
			b.courses(0, 0, w*0.94, w*0.94, z, z+0.08, 0.99, jc)
			z += 0.08
			w *= 0.82
		}
	case BAirbase:
		f := fwbWF(0, 0, 0, math.Pi/4)
		for _, s := range []float64{-1, 1} {
			m.SetMat(MatRock)
			for j := 1; j < 4; j++ {
				t := float64(j) / 4
				fwbClaw(m, []V3{f.P(s*(0.06+0.4*t), 0.004, 0.6+0.14*math.Sin(t*math.Pi)), f.P(s*(0.06+0.36*t), 0.004, 0.42+0.06*float64(j))}, 0.008, b.bone)
			}
		}
	}
	_ = a
}

func pwc3NeWallGrow(b *fwbB, F Frame, l, h float64) {
	m := b.m
	a := b.age
	if a >= 1 {
		m.SetMat(MatBark)
		var pts []V3
		for i := 0; i <= 4; i++ {
			u := float64(i) / 4
			pts = append(pts, F.P(-l/2+l*u, 0.045*math.Sin(u*math.Pi*2+1.9), h*1.02))
		}
		m.SweepF(Spline(pts, 2), v3(0, 0, 1), func(i int, t float64) [][2]float64 {
			return fwbNgon(0.04, 0.034, 5, 0)
		}, b.wood, true)
		for i := 0; i < 3; i++ {
			x := -l/2 + l*(float64(i)+0.5)/3
			fwbRod(m, F.P(x, 0, h*0.9), F.P(x, 0, h*1.24), 0.028, 0.022, 4, b.woodD)
		}
	}
	if a >= 2 {
		m.SetMat(MatBark)
		for i := 0; i < 3; i++ {
			x := -l/2 + l*(float64(i)+0.5)/3
			s := float64(i%2*2 - 1)
			fwbClaw(m, []V3{F.P(x, 0, h*1.22), F.P(x, s*0.06, h*1.42), F.P(x+0.03, s*0.09, h*1.6)}, 0.019, b.woodD.Scale(1.1))
		}
	}
	if a >= 3 {
		x0 := -l/2 + l*0.5/3
		x1 := -l/2 + l*1.5/3
		m.SetMat(MatBark)
		fwbClaw(m, []V3{F.P(x0, 0, h*1.24), F.P((x0+x1)/2, 0, h*1.55), F.P(x1, 0, h*1.3)}, 0.018, b.wood)
		m.SetMat(MatLeaf)
		for k := 0; k < 3; k++ {
			an := float64(k) * 2.1
			dwcbLeaf(m, F.P((x0+x1)/2, 0, h*1.5), v3(math.Cos(an), math.Sin(an), 0.4).Norm(), v3(0, 0, 1), 0.07, 0.022, b.leaf.Scale(0.9+0.08*float64(k)))
		}
	}
}

func pwc3Drape(m *Mesh, p00, p10, p11, p01 V3, nu, nv int, sag float64, col RGB) {
	P := func(i, j int) V3 {
		u, v := float64(i)/float64(nu), float64(j)/float64(nv)
		p := lerp3(lerp3(p00, p10, u), lerp3(p01, p11, u), v)
		s := math.Sin(u*math.Pi) * math.Sin(v*math.Pi)
		f := 0.25 * math.Sin(u*math.Pi*float64(nu)/2)
		return p.Add(v3(0, 0, -sag*(s+f*s)))
	}
	for i := 0; i < nu; i++ {
		for j := 0; j < nv; j++ {
			sh := 0.9 + 0.1*float64((i+j)%2)
			m.Face(col.Scale(sh), P(i, j), P(i+1, j), P(i+1, j+1), P(i, j+1))
			m.Face(col.Scale(sh*0.7), P(i, j+1), P(i+1, j+1), P(i+1, j), P(i, j))
		}
	}
}

func pwc3RimRing(b *fwbB, x, y, r, z float64, n int, w, h float64, col RGB, spike bool) {
	m := b.m
	for i := 0; i < n; i++ {
		an := float64(i) * 2 * math.Pi / float64(n)
		f := WorldFrame().At(x+math.Cos(an)*r, y+math.Sin(an)*r, z+h/2).Yaw(an)
		m.SetMat(MatCut)
		m.BevelBox(f, w*0.4, w, h/2, math.Min(w, h)*0.2, col.Scale(0.9), col)
		if spike && i%2 == 0 {
			m.SetMat(MatRock)
			fwbClaw(m, []V3{f.P(0, 0, h/2), f.P(0.01, 0, h/2+0.04), f.P(0.02, 0, h/2+0.07)}, 0.012, b.dark.Scale(1.6))
		}
	}
}

func pwc3RimSquare(b *fwbB, x, y, half, z float64, n int, w, h float64, col RGB, spike bool) {
	m := b.m
	for side := 0; side < 4; side++ {
		an := float64(side) * math.Pi / 2
		c, s := math.Cos(an), math.Sin(an)
		for i := 0; i < n; i++ {
			u := -half + 2*half*(float64(i)+0.5)/float64(n)
			p := v3(x+c*half-s*u, y+s*half+c*u, z+h/2)
			f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(an)
			m.SetMat(MatCut)
			m.BevelBox(f, w*0.4, w, h/2, math.Min(w, h)*0.2, col.Scale(0.9), col)
			if spike && i%2 == 1 {
				m.SetMat(MatRock)
				fwbClaw(m, []V3{f.P(0, 0, h/2), f.P(0.01, 0, h/2+0.04), f.P(0.02, 0, h/2+0.07)}, 0.012, b.dark.Scale(1.6))
			}
		}
	}
}

func pwc3LgBody2(b *fwbB) {
	m := b.m
	switch b.k {
	case BTownCenter:
		pwc3RimSquare(b, 0, 0, 0.36, 0.14, 7, 0.022, 0.03, b.stoneD, true)
	case BBlacksmith:
		pwc3RimSquare(b, -0.04, -0.04, 0.34, 0.14, 6, 0.018, 0.022, b.stoneD, false)
	case BMarket:
		pwc3RimRing(b, 0, 0, 0.29, 0.04, 20, 0.022, 0.03, b.stoneD, true)
		for i := 0; i < 4; i++ {
			an := math.Pi/4 + float64(i)*math.Pi/2
			o := v3(math.Cos(an), math.Sin(an), 0)
			f := WorldFrame().At(o.X*0.045, o.Y*0.045, 0.3).Yaw(an)
			m.SetMat(MatMetal)
			m.BevelBox(f, 0.006, 0.03, 0.12, 0.004, b.metal.Scale(0.8), b.metal)
			if math.Cos(an)+math.Sin(an) > -0.4 {
				fwbSkull(m, f.P(0.01, 0, 0.06), o, 0.022, b.bone, b.glow)
			}
		}
		lgHorns(b, 0, 0, 0.62, math.Pi/4, 0.05, b.stoneD)
		for _, q := range [][3]float64{{0.32, -0.1, 0}, {-0.1, 0.32, math.Pi / 2}, {-0.32, -0.32, -3 * math.Pi / 4}} {
			f := WorldFrame().At(q[0], q[1], 0).Yaw(q[2])
			m.SetMat(MatCloth)
			for k := 0; k < 3; k++ {
				p := f.P(-0.06, -0.08+0.07*float64(k), 0.04)
				dtBlobAt(m, p, 0.025, 0.025, 0.022, 8, hexc(0x5a3a2a).Mix(b.team, 0.2*float64(k%2)))
			}
		}
	case BMonastery:
		pwc3RimRing(b, 0, 0, 0.385, 0.08, 24, 0.022, 0.035, b.stoneD, true)
		for i := 0; i < 3; i++ {
			an := math.Pi*0.75 + float64(i)*math.Pi*0.5 - math.Pi*0.5
			x, y := math.Cos(an)*0.32, math.Sin(an)*0.32
			o := v3(-math.Cos(an), -math.Sin(an), 0)
			m.SetMat(MatCloth)
			dtBlobAt(m, v3(x, y, 0.47).Add(o.Mul(0.01)), 0.05, 0.055, 0.05, 10, b.stoneD.Scale(0.9))
			m.SetMat(MatRock)
			for _, s := range []float64{-1, 1} {
				fwbClaw(m, []V3{v3(x, y, 0.5).Add(v3(-o.Y, o.X, 0).Mul(s * 0.03)), v3(x, y, 0.56).Add(v3(-o.Y, o.X, 0).Mul(s * 0.06)), v3(x, y, 0.6).Add(v3(-o.Y, o.X, 0).Mul(s * 0.05))}, 0.012, b.bone)
			}
		}
	case BUniversity:
		pwc3RimSquare(b, 0, 0, 0.3, 0.2, 7, 0.022, 0.03, b.stoneD, true)
		m.SetMat(MatMetal)
		for _, z := range []float64{0.2, 0.36, 0.52} {
			b.tier(0, 0, math.Pi/4, [][4]float64{{z, 0.3 - 0.18*(z-0.1)/0.62, 0.3 - 0.18*(z-0.1)/0.62, 0.05}, {z + 0.018, 0.3 - 0.18*(z-0.1)/0.62, 0.3 - 0.18*(z-0.1)/0.62, 0.05}}, b.metal)
		}
	case BWonder:
		z, w := 0.02, 0.92
		for i := 0; i < 4; i++ {
			z += 0.08
			pwc3RimSquare(b, 0, 0, w*0.94*0.5-0.01, z, 6-i, 0.02, 0.025, b.stoneD, i%2 == 0)
			w *= 0.82
		}
	case BHouse:
		pwc3RimRing(b, 0, 0, 0.415, 0.06, 24, 0.02, 0.028, b.stoneD, true)
		m.SetMat(MatFlat)
		pwc3Joints(b, 0, 0, 0.441, 0.025, 0.058, 24, 0.13, b.dark.Scale(1.4))
	case BAirbase:
		m.SetMat(MatRock)
		b.tier(0, 0, 0, [][4]float64{{0.02, 0.6, 0.6, 0.08}, {0.05, 0.56, 0.56, 0.08}}, b.stoneD)
		b.courses(0, 0, 0.6, 0.6, 0.02, 0.05, 0.95, b.dark.Scale(1.4))
		pwc3RimSquare(b, 0, 0, 0.28, 0.05, 6, 0.02, 0.028, b.stoneD, true)
	}
}

func pwc3UdBody(b *fwbB) {
	m := b.m
	jc := b.stoneD.Scale(0.65)
	a := b.age
	switch b.k {
	case BTownCenter:
		n := 2 + a/2
		z, w := 0.02, 0.9
		for i := 0; i < n; i++ {
			b.courses(0, 0, w*0.95, w*0.95, z, z+0.07*0.78, 0.98, jc)
			w *= 0.86
			z += 0.07
		}
		w /= 0.86
		kh := 0.3 + 0.05*float64(a)
		b.courses(0, 0, w*0.82, w*0.82, z, z+kh, 0.7/0.82, jc)
		pwc3RimSquare(b, 0, 0, w*0.39, z+kh+0.035, 5, 0.02, 0.03, b.stoneD, false)
	case BHouse:
		w := 0.82
		for i := 0; i < 3; i++ {
			z0 := 0.02 + 0.12*float64(i)
			b.courses(0, 0, w*0.95, w*0.95, z0, z0+0.12*0.78, 0.98, jc)
			if i < 2 {
				pwc3RimSquare(b, 0, 0, w*0.76*0.5+0.015, z0+0.12, 4, 0.016, 0.022, b.stoneD, false)
			}
			w *= 0.76
		}
	case BBarracks:
		b.courses(-0.04, 0, 0.74, 0.74, 0.06, 0.24, 0.64/0.74, jc)
		pwc3RimSquare(b, -0.04, 0, 0.33, 0.28, 6, 0.02, 0.03, b.stoneD, false)
	case BUniversity:
		m.SetMat(MatFlat)
		for _, z := range []float64{0.12, 0.18, 0.24, 0.3} {
			pwc3Ring(b, 0, 0, 0.345+0.0004, z, 8, math.Pi/8, jc)
		}
		pwc3Joints(b, 0, 0, 0.348, 0.08, 0.33, 16, 0.2, jc)
		pwc3RimRing(b, 0, 0, 0.375, 0.075, 16, 0.016, 0.02, b.stoneD, false)
	case BCastle:
		z, w := 0.02, 0.84
		for i := 0; i < 3; i++ {
			b.courses(0, 0, w*0.95, w*0.95, z, z+0.07*0.78, 0.98, jc)
			z += 0.07
			w *= 0.8
		}
		pwc3RimSquare(b, 0, 0, 0.84*0.8*0.5-0.02, 0.09, 5, 0.018, 0.025, b.stoneD, false)
	case BAirbase:
		b.courses(0, 0, 0.84, 0.7, 0.02, 0.08, 0.92, jc)
		pwc3RimSquare(b, 0, 0, 0.3, 0.08, 6, 0.018, 0.024, b.stoneD, false)
	case BWonder:
		ice := hexc(0xbfe4f7)
		m.SetMat(MatCrystal)
		for i := 0; i < 4; i++ {
			an := float64(i)*math.Pi/2 + 0.6
			ca, sa := math.Cos(an), math.Sin(an)
			fwbClaw(m, []V3{v3(ca*0.42, sa*0.42, 0.02), v3(ca*0.36, sa*0.36, 0.22), v3(ca*0.26, sa*0.26, 0.48), v3(ca*0.19, sa*0.19, 0.66+0.03*float64(a))}, 0.05, ice.Scale(0.95+0.05*float64(i%2)))
		}
		m.SetMat(MatFlat)
		for i := 0; i < 7; i++ {
			an := 0.2 + float64(i)*2*math.Pi/7 + math.Pi/7
			if math.Cos(an)+math.Sin(an) < -0.4 {
				continue
			}
			o := v3(math.Cos(an), math.Sin(an), 0)
			for k := 0; k < 3; k++ {
				z0 := 0.08 + 0.2*float64(k)
				r0 := 0.44 - 0.27*(z0-0.02)/0.76
				r1 := 0.44 - 0.27*(z0+0.14-0.02)/0.76
				b.line(o.Mul(r0+0.004).Add(v3(0, 0, z0)), o.Mul(r1+0.004).Add(v3(-o.Y*0.03, o.X*0.03, z0+0.14)), o, 0.005, hexc(0xe8f6ff))
			}
		}
		for i := 0; i < 12; i++ {
			an := float64(i)*2*math.Pi/12 + 0.15
			fwbCrystal(m, v3(math.Cos(an)*0.4, math.Sin(an)*0.4, 0.02), 0.03, 0.1+0.03*float64(i%3), ice.Scale(0.9))
		}
		for i := 0; i < 9; i++ {
			an := float64(i)*2*math.Pi/9 + 0.1
			fwbCrystal(m, v3(math.Cos(an)*0.24, math.Sin(an)*0.24, 0.5), 0.022, 0.08+0.02*float64(i%3), ice)
		}
	}
}

func pwc3LeafRoof(b *fwbB, cx, cy, z, rx, ry, h float64, rows int, col RGB, a0, a1 float64, cone bool) {
	m := b.m
	full := a1-a0 >= 2*math.Pi-1e-6
	n := max(4, int(math.Round(16*(a1-a0)/(2*math.Pi))))
	prof := func(t float64) (float64, float64) {
		if cone {
			f := math.Pow(1-t, 1.15)
			if t < 0.1 {
				f *= 1 + 0.6*(0.1-t)
			}
			return f, t + 0.15*math.Sin(t*math.Pi)
		}
		f := math.Pow(math.Cos(t*math.Pi/2), 0.75)
		if t < 0.08 {
			f *= 1 + 0.4*(0.08-t)
		}
		return f, math.Sin(t * math.Pi / 2)
	}
	pt := func(t, an, off float64) V3 {
		r, hz := prof(t)
		return v3(cx+math.Cos(an)*(rx*r+off), cy+math.Sin(an)*(ry*r+off), z+hz*h+off*0.4)
	}
	old := m.SetMat(MatTile)
	if full {
		f := Frame{v3(cx, cy, z), v3(0, 0, 1), v3(1, 0, 0), v3(0, 1, 0)}
		var xs []float64
		var secs [][][2]float64
		for i := 0; i <= 6; i++ {
			t := float64(i) / 6
			r, hz := prof(t)
			xs = append(xs, hz*h)
			secs = append(secs, fwbNgon(math.Max(rx*r, 0.004), math.Max(ry*r, 0.004), n, 0))
		}
		m.LoftF(f, xs, secs, col.Scale(0.6), true)
	} else {
		for i := 0; i < 6; i++ {
			t0, t1 := float64(i)/6, float64(i+1)/6
			for j := 0; j < n; j++ {
				q0 := a0 + (a1-a0)*float64(j)/float64(n)
				q1 := a0 + (a1-a0)*float64(j+1)/float64(n)
				m.Face(col.Scale(0.6), pt(t0, q0, 0), pt(t0, q1, 0), pt(t1, q1, 0), pt(t1, q0, 0))
				m.Face(b.dark.Scale(1.6), pt(t1, q0, -0.004), pt(t1, q1, -0.004), pt(t0, q1, -0.004), pt(t0, q0, -0.004))
			}
		}
	}
	m.SetMat(MatLeaf)
	for r := 0; r < rows; r++ {
		t0, t1 := float64(r)/float64(rows), float64(r+1)/float64(rows)
		rr, _ := prof(t0)
		cnt := max(5, int(math.Round((a1-a0)*math.Max(rx, ry)*rr/0.05)))
		for j := 0; j < cnt; j++ {
			an := a0 + (float64(j)+0.5+0.5*float64(r%2))/float64(cnt)*(a1-a0)
			if !full && an > a1 {
				continue
			}
			if math.Cos(an) < -0.5 && math.Sin(an) < -0.5 && r < rows-1 && j%2 == 1 {
				continue
			}
			base := pt(math.Min(1, t1+0.04), an, 0.008)
			tip := pt(math.Max(0, t0-0.06), an, 0.012+0.01*float64(rows-r)/float64(rows))
			if r == 0 {
				tip = tip.Add(v3(0, 0, -0.02))
			}
			d := tip.Sub(base)
			L := d.Len()
			if L < 1e-4 {
				continue
			}
			out := v3(math.Cos(an), math.Sin(an), 0.3).Norm()
			w := math.Min(0.034, (a1-a0)/2*math.Max(rx, ry)*rr/float64(cnt)*1.25)
			sh := 0.85 + 0.25*dtHash(j, r*7+int(cx*50))
			pwc3BigLeaf(m, base, d.Mul(1/L), out, L, w, col.Scale(sh))
		}
	}
	if full {
		m.SetMat(MatMetal)
		top := v3(cx, cy, z+h*ternF(cone, 1.15, 1))
		fwbRod(m, top.Add(v3(0, 0, -0.01)), top.Add(v3(0, 0, 0.06)), 0.008, 0.005, 6, b.woodD)
		neCrescent(m, top.Add(v3(0, 0, 0.09)), v3(1, -1, 0).Norm(), v3(0, 0, 1), 0.035, 0.008, b.trim)
	}
	m.SetMat(old)
}

func pwc3HornPost(b *fwbB, x, y, h, ox, oy, w float64) {
	m := b.m
	m.SetMat(MatPlank)
	fwbClaw(m, []V3{v3(x, y, 0.02), v3(x+ox*h*0.06, y+oy*h*0.06, h*0.45), v3(x+ox*h*0.16, y+oy*h*0.16, h*0.82), v3(x+ox*h*0.06, y+oy*h*0.06, h*1.05)}, w, b.woodD.Scale(1.05))
	m.SetMat(MatMetal)
	for _, t := range []float64{0.15, 0.32} {
		m.Torus(v3(x+ox*h*0.02*t*4, y+oy*h*0.02*t*4, h*t), v3(0, 0, 1), w*0.95, w*0.22, 8, 3, b.trim.Scale(0.85))
	}
	m.SetMat(MatCut)
	b.poly(x, y, 6, 0, [][2]float64{{0.02, w * 1.5}, {0.05, w * 1.3}, {0.06, w * 0.9}}, b.stone)
	dwcbLeafClump(m, v3(x+ox*h*0.12, y+oy*h*0.12, h*0.72), w*1.6, 6, b.leaf)
}

func pwc3Sweep(m *Mesh, pts []V3, w float64, col RGB) {
	if len(pts) < 2 {
		return
	}
	path := pts
	if len(pts) > 2 {
		path = Spline(pts, 3)
	}
	m.SweepF(path, v3(0, 0, 1), func(i int, t float64) [][2]float64 {
		r := w * (1 - 0.5*t)
		return [][2]float64{{0, -r * 0.6}, {r, 0}, {0, r * 0.6}, {-r, 0}}
	}, col, true)
}

func pwc3Perp(d V3) (V3, V3) {
	u := d.Cross(v3(0, 0, 1))
	if u.Len() < 0.2 {
		u = d.Cross(v3(1, 0, 0))
	}
	u = u.Norm()
	return u, d.Cross(u).Norm()
}

func pwc3BigLeaf(m *Mesh, p, dir, nrm V3, L, w float64, col RGB) {
	sd := dir.Cross(nrm).Norm()
	prof := []float64{0, 0.55, 0.9, 1, 0.75, 0}
	var mid, lf, rt []V3
	for i := range prof {
		t := float64(i) / float64(len(prof)-1)
		c := p.Add(dir.Mul(L * t)).Sub(nrm.Mul(L * 0.1 * t * t))
		mid = append(mid, c.Add(nrm.Mul(w*0.12)))
		lf = append(lf, c.Add(sd.Mul(w*prof[i])).Sub(nrm.Mul(w*0.25*prof[i])))
		rt = append(rt, c.Sub(sd.Mul(w*prof[i])).Sub(nrm.Mul(w*0.25*prof[i])))
	}
	for i := 0; i+1 < len(prof); i++ {
		sh := 0.9 + 0.08*float64(i%2)
		m.Face(col.Scale(sh), mid[i], lf[i], lf[i+1], mid[i+1])
		m.Face(col.Scale(sh*0.88), mid[i], mid[i+1], rt[i+1], rt[i])
	}
}

func pwc3Joints(b *fwbB, x, y, r, z0, z1 float64, n int, rot float64, col RGB) {
	for i := 0; i < n; i++ {
		an := rot + float64(i)*2*math.Pi/float64(n)
		if math.Cos(an)+math.Sin(an) < -0.4 {
			continue
		}
		o := v3(math.Cos(an), math.Sin(an), 0)
		b.line(v3(x, y, z0).Add(o.Mul(r)), v3(x, y, z1).Add(o.Mul(r)), o, 0.004, col)
	}
}

func pwc3Ring(b *fwbB, x, y, r, z float64, n int, rot float64, col RGB) {
	for i := 0; i < n; i++ {
		a0 := rot + float64(i)*2*math.Pi/float64(n)
		a1 := rot + float64(i+1)*2*math.Pi/float64(n)
		mid := (a0 + a1) / 2
		if math.Cos(mid)+math.Sin(mid) < -0.4 {
			continue
		}
		o := v3(math.Cos(mid), math.Sin(mid), 0)
		b.line(v3(x+math.Cos(a0)*r, y+math.Sin(a0)*r, z), v3(x+math.Cos(a1)*r, y+math.Sin(a1)*r, z), o, 0.004, col)
	}
}

func pwc3Vine(b *fwbB, a, c V3, r float64, n int) {
	m := b.m
	old := m.SetMat(MatLeaf)
	d := c.Sub(a).Norm()
	u, w := pwc3Perp(d)
	for i := 0; i < n; i++ {
		t := (float64(i) + 0.5) / float64(n)
		an := float64(i) * 2.1
		o := u.Mul(math.Cos(an)).Add(w.Mul(math.Sin(an)))
		p := a.Add(c.Sub(a).Mul(t)).Add(o.Mul(r))
		dwcbLeaf(m, p, o.Add(d.Mul(0.4)).Norm(), d, 0.04, 0.014, b.leaf.Scale(0.85+0.1*float64(i%3)))
	}
	m.SetMat(old)
}

func pwc3NeBody(b *fwbB) {
	m := b.m
	jc := b.stoneD.Scale(0.65)
	switch b.k {
	case BHouse:
		m.SetMat(MatFlat)
		pwc3Joints(b, 0, 0, 0.401, 0.025, 0.05, 20, 0.1, jc)
		pwc3Ring(b, 0, 0, 0.361, 0.065, 10, 0, jc)
		for i := 0; i < 10; i++ {
			an := float64(i)*math.Pi/5 + math.Pi/10
			if math.Cos(an)+math.Sin(an) < -0.4 {
				continue
			}
			o := v3(math.Cos(an), math.Sin(an), 0)
			b.line(v3(0, 0, 0.085).Add(o.Mul(0.39)), v3(0, 0, 0.18).Add(o.Mul(0.39)), o, 0.006, jc)
			fa := an - math.Pi/10
			f := WorldFrame().At(math.Cos(fa)*0.3, math.Sin(fa)*0.3, 0.08).Yaw(fa)
			m.SetMat(MatMetal)
			neCrescent(m, f.P(0.045, 0, 0.08), f.Y, v3(0, 0, 1), 0.022, 0.005, b.trim)
			m.SetMat(MatFlat)
		}
		for i := 0; i < 5; i++ {
			an := float64(i)*2*math.Pi/5 + 0.3
			ca, sa := math.Cos(an), math.Sin(an)
			m.SetMat(MatMetal)
			for _, q := range [][2]float64{{0.43, 0.14}, {0.42, 0.32}} {
				m.Torus(v3(ca*q[0], sa*q[0], q[1]), v3(-sa*0.3, ca*0.3, 1).Norm(), 0.04, 0.007, 8, 3, b.metal)
			}
			pwc3Vine(b, v3(ca*0.39, sa*0.39, 0.05), v3(ca*0.42, sa*0.42, 0.36), 0.04, 6)
		}
	case BFarm:
		for i := 0; i < 5; i++ {
			yy := -0.36 + 0.18*float64(i)
			for j := 0; j < 7; j++ {
				x := -0.36 + 0.12*float64(j)
				m.SetMat(MatPlank)
				fwbRod(m, v3(x+0.025, yy-0.02, 0.04), v3(x+0.02, yy-0.02, 0.13), 0.004, 0.003, 4, b.woodD)
				m.SetMat(MatLeaf)
				dwcbLeaf(m, v3(x+0.022, yy-0.02, 0.1), v3(0.3, 0.3, 0.6).Norm(), v3(0, 0, 1), 0.035, 0.012, b.leaf.Scale(1.1))
			}
			for _, x := range []float64{-0.43, 0.43} {
				m.SetMat(MatMarble)
				b.poly(x, yy, 6, 0, [][2]float64{{0.02, 0.022}, {0.1, 0.016}, {0.11, 0.024}, {0.125, 0.01}}, b.trim)
				m.SetMat(MatFlat)
				m.GlowDot(b.glow, v3(x, yy, 0.13), 0.008)
			}
			if i < 4 {
				for k := 0; k < 6; k++ {
					m.SetMat(MatCut)
					m.BevelBox(WorldFrame().At(-0.34+0.135*float64(k), yy+0.09, 0.026).Yaw(0.3*float64(k%3)), 0.026, 0.02, 0.005, 0.003, b.stone, b.stone.Scale(1.1))
				}
			}
			m.SetMat(MatThatch)
			for k := 0; k < 6; k++ {
				x0 := -0.42 + 0.14*float64(k)
				b.line(v3(x0, yy-0.047, 0.03+0.008*float64(k%2)), v3(x0+0.14, yy-0.047, 0.03+0.008*float64((k+1)%2)), v3(0, -1, 0), 0.01, hexc(0x8a7048))
			}
		}
	case BUniversity:
		pwc3RimRing(b, 0, 0, 0.35, 0.065, 16, 0.016, 0.02, b.trim.Scale(0.9), false)
		m.SetMat(MatFlat)
		for _, z := range []float64{0.1, 0.18, 0.24} {
			pwc3Ring(b, 0, 0, 0.292, z, 8, math.Pi/8, jc)
		}
		pwc3Joints(b, 0, 0, 0.293, 0.065, 0.3, 16, 0.2, jc)
		for i := 0; i < 8; i++ {
			an := float64(i)*math.Pi/4 + math.Pi/8
			if math.Cos(an)+math.Sin(an) < -0.4 {
				continue
			}
			o := v3(math.Cos(an), math.Sin(an), 0)
			p := v3(0, 0, 0).Add(o.Mul(0.335))
			b.line(p.Add(v3(0, 0, 0.08)), p.Add(v3(0, 0, 0.29)), o, 0.006, b.trim.Scale(0.75))
			m.SetMat(MatLeaf)
			for k := 0; k < 3; k++ {
				dwcbLeaf(m, p.Add(v3(0, 0, 0.3)), o.Add(v3(0, 0, 0.4)).Add(v3(-o.Y, o.X, 0).Mul(float64(k-1)*0.6)).Norm(), v3(0, 0, 1), 0.04, 0.012, b.leaf)
			}
			pwc3Vine(b, p.Add(v3(0, 0, 0.07)), p.Add(v3(0, 0, 0.3)), 0.03, 4)
			m.SetMat(MatFlat)
		}
		fy := fwbWF(0, 0.285, 0, math.Pi/2)
		m.SetMat(MatCut)
		m.BevelBox(Frame{fy.P(0, 0.012, 0.115), fy.X, fy.Y, fy.Z}, 0.07, 0.014, 0.008, 0.003, b.stoneD, b.stone)
		fx := fwbWF(0.285, 0, 0, 0)
		m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			neCrescent(m, fx.P(s*0.1, 0.02, 0.2), fx.X, fx.Z, 0.025, 0.006, b.trim)
		}
	case BCastle:
		m.SetMat(MatFlat)
		pwc3Joints(b, 0, 0, 0.452, 0.025, 0.07, 24, 0.1, jc)
		pwc3Joints(b, 0, 0, 0.372, 0.08, 0.13, 16, 0.15, jc)
		pwc3Joints(b, 0, 0, 0.292, 0.14, 0.19, 12, 0.2, jc)
		pwc3Ring(b, 0, 0, 0.455, 0.045, 8, math.Pi/8, jc)
		for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			px, py := q[0]*0.33, q[1]*0.33
			m.SetMat(MatMetal)
			for _, z := range []float64{0.14, 0.26} {
				b.poly(px, py, 6, 0, [][2]float64{{z, 0.03}, {z + 0.015, 0.03}}, b.metal)
			}
			pwc3Vine(b, v3(px, py, 0.08), v3(px, py, 0.34), 0.028, 5)
		}
	case BNursery:
		x, y := -0.3, 0.2
		pwc3LeafRoof(b, x, y, 0.04, 0.15, 0.13, 0.2, 3, b.leaf.Mix(b.roof, 0.3), math.Pi/2+0.2, 3*math.Pi/2-0.2+math.Pi/2, false)
		for _, an := range []float64{0.1, math.Pi / 2, 3 * math.Pi / 2} {
			pwc3HornPost(b, x+math.Cos(an)*0.16, y+math.Sin(an)*0.14, 0.24, math.Cos(an), math.Sin(an), 0.016)
		}
		m.SetMat(MatThatch)
		b.poly(x, y, 9, 0, [][2]float64{{0.02, 0.1}, {0.04, 0.11}, {0.045, 0.08}}, hexc(0xa08a5a))
		m.SetMat(MatPlank)
		fwbBeam(m, v3(0.42, -0.44, 0.05), v3(0.42, 0.44, 0.05), 0.01, 0.014, b.wood)
		fwbBeam(m, v3(-0.44, 0.42, 0.05), v3(0.44, 0.42, 0.05), 0.01, 0.014, b.wood)
		m.SetMat(MatCloth)
		for i := 0; i < 7; i++ {
			t := -0.42 + 0.14*float64(i)
			m.Torus(v3(0.42, t, 0.1), v3(0, 0, 1), 0.016, 0.004, 6, 3, hexc(0xb8a070))
			m.Torus(v3(t, 0.42, 0.1), v3(0, 0, 1), 0.016, 0.004, 6, 3, hexc(0xb8a070))
		}
	case BSpecB:
		for i := 0; i < 4; i++ {
			an := math.Pi/4 + float64(i)*math.Pi/2
			ca, sa := math.Cos(an), math.Sin(an)
			px, py := ca*0.3, sa*0.3
			m.SetMat(MatCut)
			for _, z := range []float64{0.14, 0.3, 0.44} {
				b.poly(px, py, 6, 0, [][2]float64{{z, 0.056}, {z + 0.02, 0.056}}, b.stoneD)
			}
			m.SetMat(MatFlat)
			pwc3Joints(b, px, py, 0.051, 0.06, 0.5, 6, 0, jc)
			if ca+sa > -0.4 {
				o := v3(ca, sa, 0)
				f := fwbWF(px+ca*0.048, py+sa*0.048, 0, an)
				b.slit(f, 0, 0.22, 0.012, 0.08, b.glow)
				m.SetMat(MatMetal)
				neCrescent(m, v3(px, py, 0.38).Add(o.Mul(0.055)), f.X, v3(0, 0, 1), 0.022, 0.005, b.trim)
			}
			pwc3Vine(b, v3(px, py, 0.04), v3(px, py, 0.46), 0.05, 6)
		}
		m.SetMat(MatBark)
		for i := 0; i < 18; i++ {
			an := float64(i) * 2 * math.Pi / 18
			p := v3(math.Cos(an)*0.28, math.Sin(an)*0.28, 0.6)
			fwbClaw(m, []V3{p, p.Add(v3(math.Cos(an+1.2)*0.08, math.Sin(an+1.2)*0.08, 0.02)), p.Add(v3(math.Cos(an+1.4)*0.13, math.Sin(an+1.4)*0.13, 0.05))}, 0.008, hexc(0x6a5a3a))
		}
		m.SetMat(MatFlat)
		pwc3Joints(b, 0, 0, 0.152, 0.03, 0.13, 8, math.Pi/8, jc)
		pwc3Ring(b, 0, 0, 0.18, 0.06, 8, 0, jc)
	case BTech:
		for _, s := range []float64{-1, 1} {
			pts := []V3{v3(0, s*0.32, 0.03), v3(0, s*0.36, 0.3), v3(0, s*0.22, 0.56), v3(0, s*0.02, 0.66)}
			path := Spline(pts, 3)
			m.SetMat(MatBark)
			for k := 0; k < 5; k++ {
				a := float64(k) * 2 * math.Pi / 5
				var rp []V3
				for i := 0; i < len(path); i += 2 {
					t := float64(i) / float64(len(path)-1)
					j := min(i+1, len(path)-1)
					d := path[j].Sub(path[max(0, j-1)]).Norm()
					u, w := pwc3Perp(d)
					r := 0.07 + (0.04-0.07)*t
					rp = append(rp, path[i].Add(u.Mul(math.Cos(a+0.6*t)).Add(w.Mul(math.Sin(a+0.6*t))).Mul(r)))
				}
				pwc3Sweep(m, rp, 0.008, b.woodD.Scale(0.8))
			}
			pwc3Vine(b, pts[0], pts[1], 0.07, 6)
		}
		for i := 0; i < 6; i++ {
			an := float64(i) * 1.05
			if math.Cos(an)+math.Sin(an) < -0.4 {
				continue
			}
			b.slit(fwbWF(math.Cos(an)*0.4+math.Cos(an)*0.026, math.Sin(an)*0.4+math.Sin(an)*0.026, 0, an), 0, 0.08, 0.012, 0.04, hexc(0x4ae890))
		}
	}
}

func pwc4HallMore(m *Mesh, P fwaBP, cx, cy, w, d, z0, exu, rh float64, ax, st, win int) {
	if P.gen {
		return
	}
	old := m.M
	sh := exu
	if st == 1 {
		sh = exu * .42
	}
	for dir := 0; dir < 2; dir++ {
		f, l := fwaFaceF(cx, cy, w, d, z0, dir)
		if P.orc {
			pwc4OrcWall(m, P, f, l, exu, st)
		} else {
			m.SetMat(MatCut)
			m.Extrude(Frame{f.P(0, 0, .035), f.Y, f.X.Mul(-1), f.Z}, [][2]float64{{-.002, 0}, {.012, 0}, {-.002, .014}}, -l/2-.012, l/2+.012, 0, P.stoneL.Scale(.95), P.stoneL)
			if st == 1 {
				m.SetMat(MatPlank)
				n := int(l/.1) + 1
				for i := 0; i <= n; i++ {
					u := -l/2 + l*float64(i)/float64(n)
					g := Frame{f.P(u, 0, sh), f.Y, f.X.Mul(-1), f.Z}
					m.Extrude(g, [][2]float64{{0, -.03}, {.004, -.03}, {.014, 0}, {0, 0}}, -.006, .006, 0, P.timber, P.timber.Scale(1.1))
				}
				if win&(1<<dir) == 0 {
					pwc4Braces(m, P, f.At(0, .012, 0), l+.024, sh, exu)
				}
			} else if st == 0 && l > .2 {
				m.SetMat(MatCut)
				fwaBx(m, f, -l/2, l/2, -.001, .008, exu*.68, exu*.68+.012, 0, P.stoneL)
				pwc4ArchFrieze(m, P, f, l, exu, win&(1<<dir) != 0)
			}
		}
	}
	if !P.orc && st <= 1 {
		for dir := 0; dir < 2; dir++ {
			if win&(1<<dir) == 0 {
				continue
			}
			f, l := fwaFaceF(cx, cy, w, d, z0, dir)
			if st == 1 {
				f = f.At(0, .012, 0)
			}
			n := int(l / .13)
			m.SetMat(MatPlank)
			for i := 0; i < n; i++ {
				u := -l/2 + l*(float64(i)+.5)/float64(n)
				ww, z, h := .036, exu*.45, exu*.3
				if st == 1 {
					ww, z, h = .04, sh+(exu-sh)*.28, (exu-sh)*.45
				}
				for _, s := range []float64{-1, 1} {
					x0 := u + s*(ww/2+.004)
					x1 := u + s*(ww/2+.004+ww*.42)
					fwaBx(m, f, math.Min(x0, x1), math.Max(x0, x1), .001, .006, z, z+h, 0, P.team.Mix(P.wood, .45))
					fwaBx(m, f, math.Min(x0, x1), math.Max(x0, x1), .006, .008, z+h*.48, z+h*.52, 0, P.timber)
				}
			}
		}
	}
	if rh > 0 {
		dir := 1
		if ax == 1 {
			dir = 0
		}
		f, l := fwaFaceF(cx, cy, w, d, z0, dir)
		n := int(l/.075) + 1
		m.SetMat(MatPlank)
		for i := 0; i <= n; i++ {
			u := -l/2 + l*float64(i)/float64(n)
			if P.orc {
				fwaBx(m, f, u-.006, u+.006, -.004, .032, exu-.004, exu+.008, 0, P.timber)
				continue
			}
			g := Frame{f.P(u, 0, exu), f.Y, f.X.Mul(-1), f.Z}
			m.Extrude(g, [][2]float64{{0, -.026}, {.006, -.026}, {.026, -.004}, {.026, .002}, {0, .002}}, -.005, .005, 0, P.timber, P.timber.Scale(1.1))
		}
	}
	m.SetMat(old)
}

func pwc4OrcWall(m *Mesh, P fwaBP, f Frame, l, exu float64, st int) {
	m.SetMat(MatFlat)
	dk := P.timber.Scale(.6)
	switch st {
	case 0:
		col := P.stoneD.Scale(.75)
		row := 0
		for z := .035 + .05; z < exu-.01; z += .05 {
			m.Face(col, f.P(-l/2, .0025, z-.002), f.P(l/2, .0025, z-.002), f.P(l/2, .0025, z+.002), f.P(-l/2, .0025, z+.002))
			off := ternF(row%2 == 0, .055, 0)
			for u := -l/2 + off + .055; u < l/2-.02; u += .11 {
				m.Face(col, f.P(u-.002, .0025, z-.048), f.P(u+.002, .0025, z-.048), f.P(u+.002, .0025, z-.002), f.P(u-.002, .0025, z-.002))
			}
			row++
		}
		m.SetMat(MatLog)
		fwaBx(m, f, -l/2-.01, l/2+.01, -.002, .014, exu-.03, exu-.004, 0, P.timber)
		m.SetMat(MatMetal)
		for u := -l/2 + .05; u < l/2-.02; u += .1 {
			fwaBx(m, f, u-.004, u+.004, .012, .017, exu-.05, exu, 0, P.iron)
		}
	case 3:
		for z := .06; z < exu-.02; z += .034 {
			m.Face(dk, f.P(-l/2, .0025, z-.0016), f.P(l/2, .0025, z-.0016), f.P(l/2, .0025, z+.0016), f.P(-l/2, .0025, z+.0016))
		}
		m.SetMat(MatPlank)
		for _, u := range []float64{-l * .3, l * .3} {
			fwaBx(m, f, u-.009, u+.009, .001, .008, .04, exu-.02, 0, P.timber.Scale(.9))
			for z := .07; z < exu-.03; z += .05 {
				m.Stud(f.P(u, .008, z), f.Y, .005, .004, P.bone.Scale(.85))
			}
		}
	case 2:
		for u := -l/2 + .04; u < l/2-.02; u += .04 {
			m.Face(dk, f.P(u-.0016, .0025, .04), f.P(u+.0016, .0025, .04), f.P(u+.0016, .0025, exu-.01), f.P(u-.0016, .0025, exu-.01))
		}
		m.SetMat(MatMetal)
		for u := -l/2 + .06; u < l/2-.03; u += .08 {
			m.Stud(f.P(u, .003, exu*.3), f.Y, .005, .004, P.iron.Scale(1.4))
		}
	}
}

func pwc4RoofTiles(m *Mesh, P fwaBP, W func(u, v, z float64) V3, lu, lv, z0, rh, ov float64, n int) {
	if P.gen {
		return
	}
	if n <= 0 {
		return
	}
	old := m.SetMat(MatSlate)
	col := P.roofD.Scale(.8)
	stp := .046
	for i := 0; i < n; i++ {
		t0, t1 := float64(i)/float64(n), float64(i+1)/float64(n)
		v0, v1 := (lv+ov)*t0, (lv+ov)*t1
		h0, h1 := z0+rh*(1-t0*(lv/(lv+ov)))+.0055, z0+rh*(1-t1*(lv/(lv+ov)))+.0135
		off := ternF(i%2 == 0, 0, stp*.5)
		for u := -lu - ov + off + stp*.5; u < lu+ov-.01; u += stp {
			m.Face(col, W(u-.0015, v0, h0), W(u+.0015, v0, h0), W(u+.0015, v1, h1), W(u-.0015, v1, h1))
			k := int(math.Abs(u*97+float64(i)*13)) % 3
			if k == 0 {
				continue
			}
			tc := P.roof.Scale(.86 + .08*float64(k))
			va, ha := v0+(v1-v0)*.62, h0+(h1-h0)*.62+.0004
			m.Face(tc, W(u+.002, va, ha), W(u+stp-.002, va, ha), W(u+stp-.002, v1, h1+.0004), W(u+.002, v1, h1+.0004))
		}
	}
	m.SetMat(old)
}

func pwc4TowerMore(m *Mesh, P fwaBP, x, y, z, r, h float64, n, top int) {
	if P.gen {
		return
	}
	old := m.SetMat(MatCut)
	k := 2 * n
	for i := 0; i < k; i++ {
		a := (float64(i) + .5) / float64(k) * 2 * math.Pi
		ca, sa := math.Cos(a), math.Sin(a)
		if ca+sa < -.6 {
			continue
		}
		g := Frame{v3(x+ca*r*.95, y+sa*r*.95, z+h-.03), v3(ca, sa, 0), v3(-sa, ca, 0), v3(0, 0, 1)}
		m.Extrude(g, [][2]float64{{0, -.04}, {.01, -.04}, {r * .19, 0}, {0, 0}}, -.006, .006, 0, P.stoneL.Scale(.95), P.stoneL)
	}
	m.SetMat(old)
}

func pwc4HutMore(m *Mesh, P fwaBP, x, y, z, r, exu, rh float64, n int) {
	if P.gen {
		return
	}
	old := m.SetMat(MatCloth)
	rope := hexc(0xb8a070)
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		ca, sa := math.Cos(a), math.Sin(a)
		if ca+sa < -.3 {
			continue
		}
		px, py := x+ca*r*1.02, y+sa*r*1.02
		m.SetMat(MatCloth)
		for _, t := range []float64{.28, .78} {
			m.Lathe(px, py, z+exu*t, .016, [][2]float64{{0, .021}, {.5, .023}, {1, .021}}, 5, rope, false)
		}
		am := a + math.Pi/float64(n)
		m.SetMat(MatFlat)
		for _, e := range []float64{-.35, .35} {
			aa := am + e*math.Pi/float64(n)
			rr := r * math.Cos(math.Pi/float64(n)) * 1.004
			q := v3(x+math.Cos(aa)*rr, y+math.Sin(aa)*rr, 0)
			nr := v3(math.Cos(aa), math.Sin(aa), 0)
			m.Groove(q.Add(v3(0, 0, z+exu*.12)), q.Add(v3(0, 0, z+exu*.95)), nr, .004, P.timber.Scale(.6))
		}
		m.SetMat(MatMetal)
		for _, e := range []float64{-.5, 0, .5} {
			aa := am + e*math.Pi/float64(n)
			rr := r * math.Cos(math.Pi/float64(n)) * 1.0
			m.Stud(v3(x+math.Cos(aa)*rr, y+math.Sin(aa)*rr, z+exu*.62+.007), v3(math.Cos(aa), math.Sin(aa), 0), .006, .005, P.iron.Scale(1.4))
		}
		if i%2 == 1 && r > .15 {
			rr := r * math.Cos(math.Pi/float64(n)) * .99
			o := v3(math.Cos(am), math.Sin(am), 0)
			pwc4Shield(m, P, v3(x, y, z+exu*.36).Add(o.Mul(rr)), o, .035, ternRGB(i%4 == 1, P.red, P.hide.Scale(.85)))
		}
		if r > .12 {
			rr := r * math.Cos(math.Pi/float64(n)) * 1.03
			o := v3(math.Cos(am), math.Sin(am), 0)
			m.SetMat(MatRock)
			for _, e := range []float64{-.45, .45} {
				aa := am + e*math.Pi/float64(n)
				q := v3(x+math.Cos(aa)*rr, y+math.Sin(aa)*rr, z+.012)
				m.BevelBox(WorldFrame().At(q.X, q.Y, q.Z).Yaw(aa), .014, .022, .014, .005, P.stoneD.Scale(.95), P.stone)
			}
			{
				m.SetMat(MatCloth)
				q := v3(x, y, z+exu).Add(o.Mul(r * 1.12))
				fwaBeam(m, q, q.Add(v3(0, 0, -.05)), .0015, hexc(0xb8a070))
				m.SetMat(MatFlat)
				m.BevelBox(Frame{q.Add(v3(0, 0, -.058)), v3(-o.Y, o.X, 0), o, v3(0, 0, 1)}, .009, .007, .008, .003, P.bone, P.bone)
				xpcSpike(m, q.Add(v3(0, 0, -.066)), q.Add(v3(0, 0, -.085)), .005, P.bone.Scale(.9))
			}
		}
		m.SetMat(MatFlat)
		pr := r * 1.06
		m.Stud(v3(x+math.Cos(am)*pr*math.Cos(math.Pi/float64(n)), y+math.Sin(am)*pr*math.Cos(math.Pi/float64(n)), z+exu+rh*.06), v3(math.Cos(am), math.Sin(am), .8), .006, .008, P.bone)
	}
	m.SetMat(old)
}

func pwc4WatchMore(m *Mesh, P fwaBP, x, y, z, h float64, roof bool) {
	if P.gen {
		return
	}
	b, t := .2, .11
	if !roof {
		b, t = .1, .06
	}
	old := m.SetMat(MatFlat)
	for dir := 0; dir < 2; dir++ {
		f, l := fwaFaceF(x, y, t*3, t*3, z+h+.02, dir)
		for u := -l/2 + .02; u < l/2-.01; u += .022 {
			m.Face(P.timber.Scale(.6), f.P(u-.0012, .0005, .004), f.P(u+.0012, .0005, .004), f.P(u+.0012, .0005, t*.5-.004), f.P(u-.0012, .0005, t*.5-.004))
		}
		m.SetMat(MatMetal)
		for _, u := range []float64{-l * .35, 0, l * .35} {
			m.Stud(f.P(u, .001, t*.25), f.Y, .005, .004, P.iron.Scale(1.4))
		}
		m.SetMat(MatFlat)
	}
	m.SetMat(MatPlank)
	for i := 0; i < 4; i++ {
		sx, sy := []float64{1, -1, -1, 1}[i], []float64{1, 1, -1, -1}[i]
		c := v3(x+sx*t, y+sy*t, z+h)
		for _, e := range []V3{v3(sx, 0, 0), v3(0, sy, 0)} {
			fwaBx(m, Frame{c, e, v3(-e.Y, e.X, 0), v3(0, 0, 1)}, 0, t*.45, -.005, .005, -.004, .004, 0, P.timber)
			fwaBeam(m, c.Add(v3(0, 0, -t*.6)), c.Add(e.Mul(t*.42)), .004, P.timber)
		}
	}
	for dir := 0; dir < 2; dir++ {
		f, l := fwaFaceF(x, y, t*3, t*3, z+h+.02, dir)
		for _, u := range []float64{-l * .25, l * .25} {
			pwc4Shield(m, P, f.P(u, .004, t*.25), f.Y, t*.2, ternRGB(dir == 0, P.red, P.hide.Scale(.85)))
		}
	}
	m.SetMat(MatRock)
	for i := 0; i < 4; i++ {
		sx, sy := []float64{1, -1, -1, 1}[i], []float64{1, 1, -1, -1}[i]
		m.BevelBox(WorldFrame().At(x+sx*b, y+sy*b, z+.014).Yaw(.3*float64(i)), b*.2, b*.2, .016, .006, P.stoneD, P.stone)
		m.SetMat(MatMetal)
		m.Lathe(x+sx*b*.98, y+sy*b*.98, z+.03, .03, [][2]float64{{0, b * .14}, {1, b * .13}}, 6, P.iron, false)
		m.SetMat(MatRock)
	}
	m.SetMat(MatPlank)
	for dir := 0; dir < 2; dir++ {
		f, l := fwaFaceF(x, y, t*3, t*3, z+h+.02, dir)
		fwaBeam(m, f.P(-l/2, .002, t*.5+.006), f.P(l/2, .002, t*.5+.006), .005, P.timber)
	}
	rope := hexc(0xb8a070)
	m.SetMat(MatCloth)
	for i := 0; i < 4; i++ {
		sx, sy := []float64{1, -1, -1, 1}[i], []float64{1, 1, -1, -1}[i]
		for _, u := range []float64{.12, .2, .35, .5, .62, .72} {
			p := v3(x+sx*(b+(t-b)*u), y+sy*(b+(t-b)*u), z+h*u)
			m.Lathe(p.X, p.Y, p.Z-.008, .016, [][2]float64{{0, b * .13}, {.5, b * .14}, {1, b * .13}}, 5, rope, false)
		}
	}
	m.SetMat(old)
}

func pwc4ATowerMore(m *Mesh, P fwaBP, k BKind, r, h float64) {
	if P.gen {
		return
	}
	old := m.SetMat(MatCut)
	R := func(z float64) float64 {
		t := z / h
		switch {
		case t < .1:
			return r * (1.45 - .3*t)
		case t < .16:
			return r * (1.42 - .17*(t-.1)/.06)
		}
		return r * (1.25 - .13*(t-.16)/.84)
	}
	for i := 0; i < 4; i++ {
		a := float64(i) * math.Pi / 2
		ca, sa := math.Cos(a), math.Sin(a)
		j := 0
		for z := h * .17; z < h-.035; z += .042 {
			rr := R(z+.017) * 1.004
			c := v3(ca*rr, sa*rr, z)
			e := .022 + .01*float64(j%2)
			g := Frame{c, v3(-sa, ca, 0), v3(ca, sa, 0), v3(0, 0, 1)}
			fwaBx(m, g.Yaw(math.Pi/4), -e*.7, e*.7, -e*.7, e*.7, .002, .034, 0, P.stoneL.Scale(.95+.04*float64(j%2)))
			j++
		}
	}
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		ca, sa := math.Cos(a), math.Sin(a)
		if ca+sa < -.5 {
			continue
		}
		dist := func(z float64) float64 {
			return R(z) * .7071
		}
		g := func(z float64) Frame {
			return Frame{v3(ca*dist(z), sa*dist(z), 0), v3(-sa, ca, 0), v3(ca, sa, 0), v3(0, 0, 1)}
		}
		hw := R(h*.3) * .7071 * .95
		m.SetMat(MatCut)
		fwaBx(m, g(h*.3), -hw, hw, -.002, .01, h*.3, h*.3+.012, 0, P.stoneL)
		fwaBx(m, g(h*.62), -.03, .03, -.002, .016, h*.62, h*.62+.014, 0, P.stoneL.Scale(1.05))
		for _, s := range []float64{-1, 1} {
			fwaBx(m, g(h*.62), s*.022-.006, s*.022+.006, -.002, .014, h*.62-.03, h*.62, 0, P.stoneL)
		}
		if i != 0 || P.age == 0 {
			f := g(h * .45)
			c := f.P(0, .006, h*.45)
			m.SetMat(MatMetal)
			sh := [][2]float64{{-.8, .7}, {.8, .7}, {.8, 0}, {.4, -.6}, {0, -.9}, {-.4, -.6}, {-.8, 0}}
			fwaEmblem(m, P.trim, c, f.X, f.Z, .036, sh)
			fwaEmblem(m, P.team, c.Add(f.Y.Mul(.0012)), f.X, f.Z, .03, sh)
			m.SetMat(MatFlat)
			fwaLion(m, P, c.Add(f.Y.Mul(.0025)).Add(f.X.Mul(-.004)), f.X, f.Z, f.Y, .022)
		}
		if i == 0 {
			f := g(.08)
			m.SetMat(MatMetal)
			for _, s := range []float64{-1, 1} {
				p := f.P(s*.065, 0, .14)
				fwaBeam(m, p, p.Add(f.Y.Mul(.03)), .003, P.dark)
				m.Lathe(p.Add(f.Y.Mul(.03)).X, p.Add(f.Y.Mul(.03)).Y, p.Z-.03, .03, [][2]float64{{0, .006}, {.3, .011}, {.8, .011}, {1, .003}}, 4, P.dark, true)
				m.SetMat(MatFlat)
				m.GlowDot(P.glow, p.Add(f.Y.Mul(.03)).Add(v3(0, 0, -.015)), .008)
				m.SetMat(MatMetal)
			}
		}
	}
	z := h
	if k == BTower || k == BDefInf {
		rr := r * 1.55 * .7071
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			ca, sa := math.Cos(a), math.Sin(a)
			g := Frame{v3(ca*rr, sa*rr, z+.03), v3(-sa, ca, 0), v3(ca, sa, 0), v3(0, 0, 1)}
			if ca+sa > -.5 {
				m.SetMat(MatFlat)
				for u := -rr + .018; u < rr-.01; u += .02 {
					if math.Abs(u) < .012 || (u > -r*.7 && u < r*.7) {
						continue
					}
					m.Face(P.timber.Scale(.7), g.P(u-.001, .0005, .004), g.P(u+.001, .0005, .004), g.P(u+.001, .0005, .106), g.P(u-.001, .0005, .106))
				}
				m.SetMat(MatFlat)
				for u := -r * .7; u < r*.7; u += .028 {
					fwaBx(m, g, u-.003, u+.003, .001, .006, .05, .09, 0, P.timber)
				}
			}
			m.SetMat(MatPlank)
			wd := R(z-.1) * .7071
			for _, u := range []float64{-rr * .6, 0, rr * .6} {
				w0 := v3(ca*wd, sa*wd, z-.1).Add(v3(-sa, ca, 0).Mul(u * wd / rr))
				w1 := v3(ca*(rr-.01), sa*(rr-.01), z+.002).Add(v3(-sa, ca, 0).Mul(u))
				fwaBeam(m, w0, w1, .006, P.timber)
			}
		}
		rz, rh := z+.14, r*2.2
		cr := r * 1.6 * 1.16
		m.SetMat(MatSlate)
		for i := 0; i < 4; i++ {
			a0, a1 := float64(i)*math.Pi/2, float64(i+1)*math.Pi/2
			c0, c1 := v3(math.Cos(a0), math.Sin(a0), 0), v3(math.Cos(a1), math.Sin(a1), 0)
			if c0.Add(c1).X+c0.Add(c1).Y < -.5 {
				continue
			}
			for j := 1; j < 7; j++ {
				t := float64(j) / 7 * .75
				rad := cr * (1 - t*1.15)
				if rad < .01 {
					break
				}
				zz := rz + rh*t + .004
				nn := c0.Add(c1).Norm().Mul(.003)
				p0, p1 := c0.Mul(rad).Add(v3(0, 0, zz)).Add(nn), c1.Mul(rad).Add(v3(0, 0, zz)).Add(nn)
				m.Face(P.roofD.Scale(.85), p0, p1, p1.Add(v3(0, 0, -.006)), p0.Add(v3(0, 0, -.006)))
			}
		}
		m.SetMat(MatMetal)
		for i := 0; i < 4; i++ {
			a := float64(i) * math.Pi / 2
			c := v3(math.Cos(a), math.Sin(a), 0)
			fwaBeam(m, c.Mul(cr*.98).Add(v3(0, 0, rz+.004)), v3(0, 0, rz+rh*.9), .0045, P.roofD.Scale(.7))
		}
	}
	pwc4ATowerExtra(m, P, k, r, h, R)
	m.SetMat(old)
}

func pwc4Braces(m *Mesh, P fwaBP, f Frame, l, sh, exu float64) {
	old := m.SetMat(MatPlank)
	n := int(l/.11) + 1
	pw := l / float64(n)
	for i := 0; i < n; i++ {
		u0, u1 := -l/2+pw*float64(i)+.012, -l/2+pw*float64(i+1)-.012
		z0, z1 := sh+.024, exu-.024
		if u1-u0 < .03 {
			continue
		}
		bar := func(a, b V3) {
			d := b.Sub(a)
			ln := d.Len()
			g := Frame{a.Add(b).Mul(.5), d.Mul(1 / ln), f.Y, f.Y.Cross(d.Mul(1 / ln))}
			fwaBx(m, g, -ln/2, ln/2, -.002, .006, -.0055, .0055, 0, P.timber)
		}
		if i%2 == 0 {
			bar(f.P(u0, 0, z0), f.P(u1, 0, z1))
			bar(f.P(u0, 0, z1), f.P(u1, 0, z0))
		} else {
			fwaBx(m, f, u0, u1, -.002, .006, (z0+z1)/2-.005, (z0+z1)/2+.005, 0, P.timber)
		}
	}
	m.SetMat(old)
}

func pwc4ArchFrieze(m *Mesh, P fwaBP, f Frame, l, exu float64, hasWin bool) {
	old := m.SetMat(MatCut)
	aw := .05
	n := int((l - .03) / aw)
	z := exu - .03
	nw := int(l / .13)
	for i := 0; i < n; i++ {
		u := -l/2 + .015 + aw*(float64(i)+.5)
		skip := false
		for j := 0; hasWin && j < nw; j++ {
			if math.Abs(u-(-l/2+l*(float64(j)+.5)/float64(nw))) < .04 {
				skip = true
			}
		}
		if skip {
			continue
		}
		var pts [][2]float64
		for j := 0; j <= 4; j++ {
			a := float64(j) / 4 * math.Pi
			pts = append(pts, [2]float64{math.Cos(a) * aw * .5, math.Sin(a) * aw * .42})
		}
		for j := 4; j >= 0; j-- {
			a := float64(j) / 4 * math.Pi
			pts = append(pts, [2]float64{math.Cos(a) * aw * .36, math.Sin(a) * aw * .3})
		}
		m.Extrude(Frame{f.P(u, 0, z), f.X, f.Y, f.Z}, pts, -.001, .008, 0, P.stoneL.Scale(.95), P.stoneL)
		fwaBx(m, f, u-aw*.5-.004, u-aw*.5+.004, -.001, .01, z-.016, z, 0, P.stoneL)
	}
	m.SetMat(old)
}

func pwc4Shield(m *Mesh, P fwaBP, c, nrm V3, r float64, col RGB) {
	old := m.SetMat(MatPlank)
	m.LatheAxis(c, nrm, .008, [][2]float64{{0, r}, {1, r * .92}}, 8, col, true)
	m.SetMat(MatMetal)
	m.Stud(c.Add(nrm.Mul(.008)), nrm, r*.32, r*.3, P.iron.Scale(1.3))
	m.SetMat(old)
}

func pwc4ATowerExtra(m *Mesh, P fwaBP, k BKind, r, h float64, R func(float64) float64) {
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		ca, sa := math.Cos(a), math.Sin(a)
		if ca+sa < -.5 {
			continue
		}
		g := func(z float64) Frame {
			d := R(z) * .7071
			return Frame{v3(ca*d, sa*d, 0), v3(-sa, ca, 0), v3(ca, sa, 0), v3(0, 0, 1)}
		}
		m.SetMat(MatFlat)
		for _, q := range [][2]float64{{-.045, h * .4}, {.045, h * .4}, {-.04, h * .78}, {.04, h * .78}} {
			if i == 0 && q[1] < h*.5 {
				continue
			}
			f := g(q[1])
			fwaBx(m, f, q[0]-.004, q[0]+.004, -.002, .003, q[1], q[1]+.05, 0, P.dark)
			fwaBx(m, f, q[0]-.012, q[0]+.012, -.002, .003, q[1]+.03, q[1]+.038, 0, P.dark)
			m.SetMat(MatCut)
			fwaBx(m, f, q[0]-.014, q[0]+.014, -.002, .008, q[1]-.008, q[1], 0, P.stoneL)
			m.SetMat(MatFlat)
		}
		fw := g(h * .66)
		m.SetMat(MatCut)
		fwaBx(m, fw, -.03, .03, 0, .03, h*.66-.022, h*.66-.012, 0, P.stoneL)
		for _, s := range []float64{-1, 1} {
			m.Extrude(Frame{fw.P(s*.022, 0, h*.66-.022), fw.Y, fw.X.Mul(-1), fw.Z}, [][2]float64{{0, -.03}, {.006, -.03}, {.026, 0}, {0, 0}}, -.004, .004, 0, P.stoneL.Scale(.95), P.stoneL)
		}
		m.SetMat(MatMetal)
		for _, q := range [][2]float64{{-.06, h * .25}, {.06, h * .25}, {-.055, h * .58}, {.055, h * .58}} {
			fq := g(q[1])
			m.Stud(fq.P(q[0], .001, q[1]), fq.Y, .007, .006, P.dark.Scale(1.6))
		}
		m.SetMat(MatCut)
		f := g(h * .165)
		hw := R(h*.165) * .7071
		m.Extrude(Frame{f.P(0, 0, h*.16), f.Y, f.X.Mul(-1), f.Z}, [][2]float64{{-.002, 0}, {.016, 0}, {-.002, .018}}, -hw, hw, 0, P.stoneL.Scale(.95), P.stoneL)
		if i == 0 {
			fd := g(.16)
			m.SetMat(MatSlate)
			m.Face(P.roof, fd.P(-.06, .0, .2), fd.P(.06, .0, .2), fd.P(.06, .05, .18), fd.P(-.06, .05, .18))
			m.Face(P.roofD, fd.P(-.06, .05, .18), fd.P(.06, .05, .18), fd.P(.06, .05, .172), fd.P(-.06, .05, .172))
			m.SetMat(MatPlank)
			for _, s := range []float64{-1, 1} {
				fwaBeam(m, fd.P(s*.055, 0, .15), fd.P(s*.055, .045, .18), .004, P.timber)
			}
		}
	}
	z := h
	switch k {
	case BDefVeh:
		rr := r * 1.3 * .7071
		m.SetMat(MatCut)
		for dir := 0; dir < 4; dir++ {
			f, l := fwaFaceF(0, 0, 2*rr, 2*rr, 0, dir)
			if dir >= 2 {
				continue
			}
			for u := -l/2 + .03; u < l/2-.01; u += .05 {
				g := Frame{f.P(u, -.004, z+.03), f.Y, f.X.Mul(-1), f.Z}
				m.Extrude(g, [][2]float64{{0, -.035}, {.006, -.035}, {.02, -.004}, {.02, .002}, {0, .002}}, -.007, .007, 0, P.stoneL.Scale(.95), P.stoneL)
			}
		}
		m.SetMat(MatPlank)
		for _, s := range []float64{-1, 1} {
			m.Wheel(Frame{v3(-.02, s*.065, z+.05), v3(1, 0, 0), v3(0, s, 0), v3(0, 0, 1)}, v3(-.02, s*.065, z+.05), .03, .01, 8, P.wood, P.iron)
		}
		fwaBarrel(m, P, -.11, .09, z+.03, .025, .05)
		m.SetMat(MatMetal)
		for _, t := range []float64{.75, .95} {
			m.LatheAxis(v3(-.06+.36*t, 0, z+.1+.043*t), v3(1, 0, .12), .01, [][2]float64{{0, .046}, {1, .046}}, 8, P.iron.Scale(1.3), false)
		}
	case BDefAir:
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			ca, sa := math.Cos(a), math.Sin(a)
			if ca+sa < -.5 {
				continue
			}
			d := R(h*.5) * .7071
			f := Frame{v3(ca*d, sa*d, 0), v3(-sa, ca, 0), v3(ca, sa, 0), v3(0, 0, 1)}
			m.SetMat(MatMetal)
			fwaBx(m, f, -.03, .03, -.002, .006, h*.46, h*.56, .002, P.trim)
			for _, u := range []float64{-.026, .026} {
				for _, zz := range []float64{h * .47, h * .55} {
					m.Stud(f.P(u, .006, zz), f.Y, .004, .004, P.trim.Scale(1.2))
				}
			}
			m.SetMat(MatFlat)
			for j := 0; j < 3; j++ {
				u := -.016 + .016*float64(j)
				m.Glow(hexc(0x9a80ff), f.P(u-.004, .0065, h*.475), f.P(u+.004, .0065, h*.475), f.P(u+.004, .0065, h*.545), f.P(u-.004, .0065, h*.545))
			}
		}
		rr := r * 1.32 * .7071
		m.SetMat(MatMetal)
		for dir := 0; dir < 4; dir++ {
			f, l := fwaFaceF(0, 0, 2*rr, 2*rr, z+.03, dir)
			for u := -l/2 + .02; u < l/2; u += .04 {
				fwaBx(m, f, u-.009, u+.009, -.012, 0, 0, .025, 0, P.stoneL)
			}
			fwaBx(m, f, -l/2, l/2, -.001, .003, .022, .028, 0, P.trim)
		}
		m.SetMat(MatCrystal)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + .3
			p := v3(math.Cos(a)*r*1.0, math.Sin(a)*r*1.0, z+.14+.03*float64(i%2))
			m.Lathe(p.X, p.Y, p.Z, .05, [][2]float64{{0, 0}, {.4, .014}, {1, 0}}, 5, hexc(0xb0a0ff), false)
			m.SetMat(MatFlat)
			m.GlowDot(hexc(0xd8c8ff), p.Add(v3(0, 0, .02)), .006)
			m.SetMat(MatCrystal)
		}
	}
}

func pwc4AHAfter(m *Mesh, k BKind, P fwaBP) {
	if P.gen {
		return
	}
	old := m.M
	if P.orc {
		pwc4Horde(m, k, P)
	} else {
		pwc4Alliance(m, k, P)
	}
	m.SetMat(old)
}

func pwc4GableHoist(m *Mesh, P fwaBP, cx, cy, w, d, z0, exu, rh float64, ax int) {
	var o, out, side V3
	if ax == 0 {
		o, out, side = v3(cx+w/2+.016, cy, 0), v3(1, 0, 0), v3(0, 1, 0)
	} else {
		o, out, side = v3(cx, cy+d/2+.016, 0), v3(0, 1, 0), v3(-1, 0, 0)
	}
	f := Frame{o, side, out, v3(0, 0, 1)}
	zt := z0 + exu + rh*.28
	m.SetMat(MatFlat)
	fwaBx(m, f, -.024, .024, -.002, .003, zt, zt+.06, 0, P.dark)
	m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		fwaBx(m, f, s*.024-.005, s*.024+.005, .002, .009, zt-.004, zt+.064, 0, P.timber)
	}
	fwaBx(m, f, -.03, .03, .002, .01, zt+.06, zt+.07, 0, P.timber)
	fwaBx(m, f, -.03, .03, .002, .012, zt-.01, zt, 0, P.timber)
	zb := z0 + exu + rh*.72
	fwaBeam(m, f.P(0, -.01, zb), f.P(0, .085, zb), .007, P.timber)
	fwaBeam(m, f.P(0, .0, zb-.06), f.P(0, .05, zb-.004), .004, P.timber)
	m.SetMat(MatMetal)
	p := f.P(0, .075, zb-.012)
	m.LatheAxis(p.Sub(side.Mul(.006)), side, .012, [][2]float64{{0, .012}, {.5, .014}, {1, .012}}, 8, P.iron, true)
	fwaBeam(m, f.P(0, .087, zb-.012), f.P(0, .087, zt-.02), .0018, hexc(0xb8a070))
	fwaSpike(m, f.P(0, .087, zt-.02), f.P(.008, .087, zt-.04), v3(0, 0, .004), .004, P.iron)
}

func pwc4RidgeVent(m *Mesh, P fwaBP, x, y, zr float64, ax int) {
	w, d := .1, .07
	if ax == 1 {
		w, d = d, w
	}
	m.SetMat(MatPlank)
	fwaBx(m, WorldFrame(), x-w/2, x+w/2, y-d/2, y+d/2, zr-.03, zr+.05, .003, P.wood)
	m.SetMat(MatFlat)
	for dir := 0; dir < 2; dir++ {
		f, l := fwaFaceF(x, y, w, d, 0, dir)
		for z := zr - .005; z < zr+.04; z += .012 {
			fwaBx(m, f, -l/2+.008, l/2-.008, -.001, .006, z, z+.004, 0, P.timber)
		}
	}
	fwaRoofGable(m, P, x, y, w+.02, d+.02, zr+.05, .035, ax, P.wood)
}

func pwc4Alliance(m *Mesh, k BKind, P fwaBP) {
	fa := float64(P.age)
	switch k {
	case BLumber:
		exu := .2 + .025*fa
		pwc4GableHoist(m, P, -.12, -.06, .5+.03, .46+.03, .036, exu, .22, 0)
		pwc4RidgeVent(m, P, -.18, -.06, .036+exu+.22+.012, 0)
		m.SetMat(MatPlank)
		for _, y := range []float64{.2, .4} {
			fwaBeam(m, v3(.26, y, .036), v3(.26, y, .26), .007, P.timber)
			fwaBeam(m, v3(.2, y, .1), v3(.32, y, .1), .005, P.timber)
		}
		m.SetMat(MatMetal)
		m.LatheAxis(v3(.26, .2, .15), v3(0, 1, 0), .2, [][2]float64{{0, .008}, {1, .008}}, 6, P.iron, true)
		for i := 0; i < 5; i++ {
			y := -.36 + float64(i%3)*.055 + float64(i/3)*.028
			z := .062 + float64(i/3)*.048
			m.SetMat(MatFlat)
			m.LatheAxis(v3(.44, y, z), v3(1, 0, 0), .001, [][2]float64{{0, .016}, {1, .016}}, 7, hexc(0xc89a60), true)
		}
	case BMining:
		exu := .22 + .02*fa
		pwc4GableHoist(m, P, -.1, 0, .5+.03, .56+.03, .036, exu, .2, 1)
		fwaChimney(m, P, -.26, -.14, .036+exu, .036+exu+.2)
	case BDock:
		pwc4GableHoist(m, P, -.2, -.14, .44+.03, .5+.03, .036, .2, .2, 1)
		pwc4RidgeVent(m, P, -.2, -.24, .036+.2+.2+.012, 1)
		m.SetMat(MatMetal)
		for i := 0; i < 6; i++ {
			x := .08 + float64(i%3)*.18
			y := -.4 + float64(i/3)*.58
			m.Torus(v3(x, y, .1), v3(0, 0, 1), .022, .004, 8, 3, P.iron)
		}
	case BMarket:
		pwc4GableHoist(m, P, -.18, 0, .36+.03, .7+.03, .036, .22, .22, 1)
	case BMill:
		mh := .5 + .03*fa
		R := func(z float64) float64 {
			t := (z - .036) / mh
			if t < .1 {
				return .23 - .2*t
			}
			return .21 - .07*(t-.1)/.9
		}
		m.SetMat(MatFlat)
		row := 0
		for z := .07; z < .036+mh-.04; z += .05 {
			for i := 0; i < 8; i++ {
				a := (float64(i)+.5)/8*2*math.Pi + ternF(row%2 == 0, 0, math.Pi/8)
				if math.Cos(a)+math.Sin(a) < -.5 {
					continue
				}
				o := v3(math.Cos(a), math.Sin(a), 0)
				rr := R(z+.025) * math.Cos(math.Pi/8) * 1.01
				m.Groove(v3(-.05, 0, z+.004).Add(o.Mul(rr)), v3(-.05, 0, z+.046).Add(o.Mul(rr)), o, .004, P.stoneD.Scale(.82))
			}
			row++
		}
		for _, q := range [][2]float64{{math.Pi / 2, .14}, {math.Pi / 4, .36}, {math.Pi * .75, .22}} {
			a := q[0]
			rr := R(q[1]) * math.Cos(math.Pi/8)
			g := Frame{v3(-.05+math.Cos(a)*rr, math.Sin(a)*rr, 0), v3(-math.Sin(a), math.Cos(a), 0), v3(math.Cos(a), math.Sin(a), 0), v3(0, 0, 1)}
			fwaWin(m, P, g, 0, q[1], .034, .05, true)
		}
		m.SetMat(MatMetal)
		for _, z := range []float64{.2, .44} {
			m.Lathe(-.05, 0, z, .01, [][2]float64{{0, R(z) * 1.01}, {1, R(z+.01) * 1.01}}, 8, P.iron, false)
			for i := 0; i < 8; i++ {
				a := float64(i) / 8 * 2 * math.Pi
				if math.Cos(a)+math.Sin(a) < -.5 {
					continue
				}
				o := v3(math.Cos(a), math.Sin(a), 0)
				m.Stud(v3(-.05, 0, z+.005).Add(o.Mul(R(z)*1.01*.98)), o, .006, .005, P.iron.Scale(1.4))
			}
		}
		m.SetMat(MatSlate)
		for j := 1; j < 5; j++ {
			t := float64(j) / 5
			m.Lathe(-.05, 0, .036+mh+.2*t*.9, .006, [][2]float64{{0, .16 * 1.12 * (1 - t*.85)}, {1, .16 * 1.1 * (1 - t*.85)}}, 8, P.roofD, false)
		}
		hub := v3(.11, 0, .5+.03*fa)
		m.SetMat(MatPlank)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + .5
			d := v3(0, math.Cos(a), math.Sin(a))
			s := v3(0, -math.Sin(a), math.Cos(a))
			o := hub.Add(v3(.05, 0, 0))
			for j := 0; j < 4; j++ {
				q := o.Add(d.Mul(.125 + .09*float64(j))).Add(v3(.002, 0, 0))
				fwaBeam(m, q, q.Add(s.Mul(.075)), .0025, P.timber)
			}
			fwaBeam(m, o.Add(d.Mul(.08)).Add(s.Mul(.075)), o.Add(d.Mul(.35)).Add(s.Mul(.075)), .003, P.timber)
		}
		m.SetMat(MatMetal)
		m.LatheAxis(hub.Add(v3(.04, 0, 0)), v3(1, 0, 0), .03, [][2]float64{{0, .026}, {.6, .022}, {1, .008}}, 8, P.iron, true)
		m.SetMat(MatPlank)
		fwaBeam(m, v3(-.18, 0, .036+mh-.02), v3(-.4, 0, .06), .008, P.timber)
		fwaBeam(m, v3(-.2, 0, .036+mh-.1), v3(-.34, 0, .16), .005, P.timber)
		m.Wheel(Frame{v3(-.41, 0, .06), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, v3(-.41, 0, .06), .04, .012, 8, P.wood, P.iron)
		m.SetMat(MatRock)
		for i := 0; i < 8; i++ {
			a := (float64(i) + .5) / 8 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) < -.5 || math.Cos(a) > .9 {
				continue
			}
			p := v3(-.05+math.Cos(a)*.235, math.Sin(a)*.235, .05)
			m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z).Yaw(a), .016, .05, .014, .005, P.stoneD, P.stoneL)
		}
		m.SetMat(MatPlank)
		f := Frame{v3(.155, 0, .036), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		fwaBx(m, f, -.07, .07, 0, .05, -.036, 0, .003, P.wood)
		m.SetMat(MatSlate)
		m.Face(P.roof, f.P(-.07, 0, .19), f.P(.07, 0, .19), f.P(.07, .05, .17), f.P(-.07, .05, .17))
		m.SetMat(MatPlank)
		for _, s := range []float64{-1, 1} {
			fwaBeam(m, f.P(s*.065, 0, .14), f.P(s*.065, .048, .17), .004, P.timber)
		}
	case BMonastery:
		for i := 0; i < 10; i++ {
			a := float64(i) / 10 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) < -.4 || math.Cos(a) > .9 {
				continue
			}
			rr := .3 * math.Cos(math.Pi/10)
			g := Frame{v3(math.Cos(a)*rr, math.Sin(a)*rr, 0), v3(-math.Sin(a), math.Cos(a), 0), v3(math.Cos(a), math.Sin(a), 0), v3(0, 0, 1)}
			fwaWin(m, P, g, 0, .12, .036, .08, true)
		}
		m.SetMat(MatMetal)
		m.Lathe(0, 0, .29, .008, [][2]float64{{0, .3}, {1, .3}}, 10, P.trim, false)
		m.Lathe(0, 0, .48, .008, [][2]float64{{0, .205}, {1, .205}}, 10, P.trim, false)
		m.SetMat(MatFlat)
		for i := 0; i < 10; i++ {
			a := (float64(i) + .5) / 10 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) < -.4 {
				continue
			}
			o := v3(math.Cos(a), math.Sin(a), 0)
			t := v3(-o.Y, o.X, 0)
			c := o.Mul(.205).Add(v3(0, 0, .45))
			m.Glow(hexc(0x9ac8ff), c.Add(t.Mul(-.02)), c.Add(t.Mul(.02)), c.Add(t.Mul(.016)).Add(v3(0, 0, .012)), c.Add(t.Mul(-.016)).Add(v3(0, 0, .012)))
		}
		m.SetMat(MatCut)
		for i := 0; i < 20; i++ {
			a := (float64(i) + .5) / 20 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) < -.6 {
				continue
			}
			o := v3(math.Cos(a), math.Sin(a), 0)
			g := Frame{o.Mul(.3).Add(v3(0, 0, .326)), v3(-o.Y, o.X, 0), o, v3(0, 0, 1)}
			if i%2 == 0 {
				fwaBx(m, g, -.022, .022, -.012, .006, 0, .03, 0, P.stoneL)
			}
		}
		m.SetMat(MatMetal)
		for i := 0; i < 10; i++ {
			a := float64(i) / 10 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) < -.6 {
				continue
			}
			o := v3(math.Cos(a), math.Sin(a), 0)
			fwaBeam(m, o.Mul(.232).Add(v3(0, 0, .488)), o.Mul(.2).Add(v3(0, 0, .535)), .004, P.trim)
			fwaBeam(m, o.Mul(.2).Add(v3(0, 0, .535)), o.Mul(.122).Add(v3(0, 0, .598)), .004, P.trim)
			fwaBeam(m, o.Mul(.122).Add(v3(0, 0, .598)), o.Mul(.03).Add(v3(0, 0, .645)), .0035, P.trim)
		}
		m.SetMat(MatCut)
		for i := 0; i < 10; i++ {
			a := (float64(i) + .5) / 10 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) < -.6 {
				continue
			}
			fwaFinial(m, P, v3(math.Cos(a)*.3, math.Sin(a)*.3, .3), .04)
		}
	case BAirbase:
		pwc4Quoins(m, P, -.05, 0, .2*.95, .05, .44, 8, 0)
		for _, a := range []float64{math.Pi / 2, math.Pi / 8 * 3} {
			rr := .2 * .95 * math.Cos(math.Pi/8)
			g := Frame{v3(-.05+math.Cos(a)*rr, math.Sin(a)*rr, 0), v3(-math.Sin(a), math.Cos(a), 0), v3(math.Cos(a), math.Sin(a), 0), v3(0, 0, 1)}
			fwaWin(m, P, g, 0, .2, .032, .06, true)
		}
		m.SetMat(MatThatch)
		for i := 0; i < 10; i++ {
			a := float64(i)/10*2*math.Pi + .17
			if math.Cos(a)+math.Sin(a) < -.6 {
				continue
			}
			fwaBeam(m, v3(-.05+math.Cos(a)*.2, math.Sin(a)*.2, .53), v3(-.05+math.Cos(a-.6)*.25, math.Sin(a-.6)*.25, .6), .004, hexc(0x7a5a32))
		}
		m.SetMat(MatPlank)
		for i := 0; i < 16; i++ {
			a := float64(i) / 16 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) < -.6 {
				continue
			}
			o := v3(math.Cos(a), math.Sin(a), 0)
			m.SetMat(MatFlat)
			m.Groove(v3(-.05, 0, .5).Add(o.Mul(.205)), v3(-.05, 0, .5).Add(o.Mul(.325)).Add(v3(0, 0, .015)), o.Cross(v3(0, 0, 1)).Mul(-1).Add(v3(0, 0, -.6)).Mul(-1), .003, P.timber.Scale(.6))
			m.SetMat(MatPlank)
			if i%2 == 0 {
				fwaBx(m, Frame{v3(-.05, 0, .53).Add(o.Mul(.32)), v3(-o.Y, o.X, 0), o, v3(0, 0, 1)}, -.005, .005, -.005, .005, 0, .06, 0, P.timber)
			}
		}
		m.Lathe(-.05, 0, .585, .008, [][2]float64{{0, .325}, {1, .325}}, 16, P.timber, false)
		m.SetMat(MatMetal)
		for _, a := range []float64{math.Pi / 2, math.Pi / 4} {
			o := v3(math.Cos(a), math.Sin(a), 0)
			c := v3(-.05, 0, .26).Add(o.Mul(.2))
			X := v3(-o.Y, o.X, 0)
			sh := [][2]float64{{-.8, .7}, {.8, .7}, {.8, 0}, {.4, -.6}, {0, -.9}, {-.4, -.6}, {-.8, 0}}
			fwaEmblem(m, P.trim, c, X, v3(0, 0, 1), .04, sh)
			fwaEmblem(m, P.team, c.Add(o.Mul(.0012)), X, v3(0, 0, 1), .034, sh)
			m.SetMat(MatFlat)
			fwaLion(m, P, c.Add(o.Mul(.0025)), X, v3(0, 0, 1), o, .024)
			m.SetMat(MatMetal)
		}
		m.SetMat(MatPlank)
		fwaBeam(m, v3(-.3, 0, .62), v3(-.2, 0, .5), .005, P.timber)
		fwaBeam(m, v3(-.3, -.1, .8), v3(-.3, 0, .72), .004, P.timber)
		fwaBeam(m, v3(-.3, .1, .8), v3(-.3, 0, .72), .004, P.timber)
		m.SetMat(MatCloth)
		for i := 0; i < 6; i++ {
			a := float64(i)/6*2*math.Pi + .3
			if math.Cos(a)+math.Sin(a) < -.6 {
				continue
			}
			o := v3(math.Cos(a), math.Sin(a), 0)
			p := v3(-.05, 0, .58).Add(o.Mul(.23))
			m.Face(ternRGB(i%2 == 0, hexc(0xe8e0c8), hexc(0x8a6a3a)), p, p.Add(o.Mul(.06)).Add(v3(0, 0, .07)), p.Add(o.Mul(.02)).Add(v3(0, 0, .09)))
		}
	}
}

func pwc4Horde(m *Mesh, k BKind, P fwaBP) {
	fa := float64(P.age)
	switch k {
	case BHouse:
		m.SetMat(MatCloth)
		rope := hexc(0xb8a070)
		for i := 0; i < 8; i++ {
			a := (float64(i) + .5) / 8 * 2 * math.Pi
			ca, sa := math.Cos(a), math.Sin(a)
			for _, t := range []float64{.3, .62} {
				p := v3(-.03+ca*(.41-.36*t), sa*(.41-.36*t), .03+.33*t)
				m.LatheAxis(p.Sub(v3(-ca*.36, -sa*.36, .33).Norm().Mul(.008)), v3(-ca*.36, -sa*.36, .33).Norm(), .016, [][2]float64{{0, .013}, {.5, .015}, {1, .013}}, 5, rope, false)
			}
		}
		m.SetMat(MatFlat)
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) < -.6 {
				continue
			}
			o := v3(math.Cos(a), math.Sin(a), 0)
			fwaStitch(m, v3(-.03, 0, .2).Add(o.Mul(.3)).Add(v3(0, 0, .004)), v3(-.03, 0, .31).Add(o.Mul(.07)), o.Add(v3(0, 0, 1)).Norm(), 5, P.roof.Scale(.5))
		}
		m.SetMat(MatRock)
		for i := 0; i < 14; i++ {
			a := float64(i) / 14 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) < -.6 || (math.Cos(a) > .9) {
				continue
			}
			o := v3(math.Cos(a), math.Sin(a), 0)
			p := v3(-.03, 0, .03).Add(o.Mul(.41))
			m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z+.016).Yaw(a), .02, .03, .018, .006, P.stoneD, P.stone)
		}
		m.SetMat(MatFlat)
		for _, t := range []float64{.25, .5} {
			r := .42 - (.42-.39)*t/.3
			for i := 0; i < 8; i++ {
				a0, a1 := float64(i)/8*2*math.Pi, float64(i+1)/8*2*math.Pi
				if math.Cos((a0+a1)/2)+math.Sin((a0+a1)/2) < -.5 {
					continue
				}
				z := .03 + .26*t*.3/.3*.3
				m.Groove(v3(-.03+math.Cos(a0)*r, math.Sin(a0)*r, z), v3(-.03+math.Cos(a1)*r, math.Sin(a1)*r, z), v3(math.Cos((a0+a1)/2), math.Sin((a0+a1)/2), .3), .005, hexc(0x5a4434))
			}
		}
	case BMining:
		x, y, r, h := -.14, -.04, .34, .34
		m.SetMat(MatFlat)
		for _, t := range []float64{.14, .32, .5, .7} {
			rr := r * (1 - t*.62/.6*.6)
			if t > .25 {
				rr = r * (.92 - (t-.25)*.3/.35)
			}
			for i := 0; i < 11; i++ {
				a0, a1 := float64(i)/11*2*math.Pi, float64(i+1)/11*2*math.Pi
				am := (a0 + a1) / 2
				if math.Cos(am)+math.Sin(am) < -.5 || math.Cos(am) > .8 {
					continue
				}
				m.Groove(v3(x+math.Cos(a0)*rr, y+math.Sin(a0)*rr, h*t), v3(x+math.Cos(a1)*rr, y+math.Sin(a1)*rr, h*t), v3(math.Cos(am), math.Sin(am), .4), .006, hexc(0x4e483e))
			}
		}
		m.SetMat(MatRock)
		for i := 0; i < 10; i++ {
			a := float64(i)/10*2*math.Pi + .65
			if math.Cos(a) > .7 || math.Cos(a)+math.Sin(a) < -.7 {
				continue
			}
			t := .1 + .2*float64(i%3)
			rr := r * (1 - t*.85) * 1.02
			q := r * .09
			m.Lathe(x+math.Cos(a)*rr, y+math.Sin(a)*rr, h*t-q*.3, q, [][2]float64{{0, q}, {.5, q * .85}, {1, q * .2}}, 5, hexc(0x857c6c).Scale(.9+.06*float64(i%3)), true)
		}
		m.SetMat(MatFlat)
		for i := 0; i < 5; i++ {
			a := float64(i)*.9 + 1.1
			o := v3(math.Cos(a), math.Sin(a), 0)
			p := v3(x, y, h*.3).Add(o.Mul(r * .8))
			q := v3(x, y, h*.48).Add(o.Mul(r * .66)).Add(v3(-o.Y, o.X, 0).Mul(.04))
			m.Glow(hexc(0xd8b048), p.Add(o.Mul(.006)), q.Add(o.Mul(.006)), q.Add(o.Mul(.006)).Add(v3(0, 0, .008)), p.Add(o.Mul(.006)).Add(v3(0, 0, .008)))
		}
		px := x + r*.78
		fr := Frame{v3(px, y, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		m.SetMat(MatLog)
		for _, s := range []float64{-1, 1} {
			fwaBeam(m, fr.P(s*.11, .1, 0), fr.P(s*.11, .1, .22), .01, P.timber)
			fwaBeam(m, fr.P(s*.11, .1, .22), fr.P(s*.09, .0, .24), .007, P.timber)
		}
		fwaOCanopy(m, P, px+.06, y, .22, .12, .05)
		m.SetMat(MatLog)
		tx, ty, tz := x-.04, y, h*.78
		for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			fwaBeam(m, v3(tx+q[0]*.07, ty+q[1]*.07, tz-.06), v3(tx+q[0]*.05, ty+q[1]*.05, tz+.12), .007, P.timber)
		}
		fwaBx(m, WorldFrame(), tx-.075, tx+.075, ty-.075, ty+.075, tz+.12, tz+.135, .003, P.wood)
		for dir := 0; dir < 2; dir++ {
			f, l := fwaFaceF(tx, ty, .15, .15, tz+.135, dir)
			fwaBeam(m, f.P(-l/2, 0, .05), f.P(l/2, 0, .05), .004, P.timber)
			for _, u := range []float64{-l / 2, 0, l / 2} {
				fwaBeam(m, f.P(u, 0, 0), f.P(u, 0, .05), .004, P.timber)
			}
		}
		m.SetMat(MatFlat)
		xpcSpike(m, v3(tx, ty, tz+.135), v3(tx, ty, tz+.3), .006, P.timber)
		m.SetMat(MatCloth)
		m.Face(P.red, v3(tx, ty, tz+.29), v3(tx, ty+.07, tz+.26), v3(tx, ty, tz+.23))
		m.SetMat(MatRock)
		for i := 0; i < 7; i++ {
			a := float64(i)/7*2*math.Pi + .2
			if math.Cos(a) > .75 || math.Cos(a)+math.Sin(a) < -.7 {
				continue
			}
			rr := r * .5
			q := r * .08
			m.Lathe(x+math.Cos(a)*rr, y+math.Sin(a)*rr, h*.56, q, [][2]float64{{0, q}, {.5, q * .85}, {1, q * .25}}, 5, hexc(0x7a7264), true)
		}
		m.SetMat(MatLog)
		l0, l1 := v3(x+r*.62, y+.03, h*.3), v3(tx+.075, ty+.03, tz+.13)
		for _, s := range []float64{-1, 1} {
			fwaBeam(m, l0.Add(v3(0, s*.025, 0)), l1.Add(v3(0, s*.025, 0)), .004, P.timber)
		}
		for i := 1; i < 7; i++ {
			q := lerp3(l0, l1, float64(i)/7)
			fwaBeam(m, q.Add(v3(0, -.025, 0)), q.Add(v3(0, .025, 0)), .003, P.wood)
		}
		m.SetMat(MatCloth)
		for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			m.Lathe(tx+q[0]*.06, ty+q[1]*.06, tz+.02, .014, [][2]float64{{0, .011}, {.5, .013}, {1, .011}}, 5, hexc(0xb8a070), false)
		}
		m.SetMat(MatMetal)
		for _, u := range []float64{-.04, -.013, .013, .04} {
			fwaBx(m, fr, u-.003, u+.003, .022, .027, 0, .14, 0, P.iron)
		}
		m.SetMat(MatLog)
		for i := 0; i < 5; i++ {
			yy := y - .16 + float64(i)*.08
			if math.Abs(yy-y) < .1 {
				continue
			}
			fwaBx(m, WorldFrame(), px-.02, px+.005, yy-.03, yy+.03, 0, .1, .003, P.wood.Scale(.9+.05*float64(i%2)))
		}
	case BMill:
		m.SetMat(MatCloth)
		m.Lathe(-.1, 0, .036+.2+.26*.92, .06, [][2]float64{{0, .05}, {.5, .045}, {1, .01}}, 8, P.hide.Scale(.9), true)
		m.SetMat(MatLog)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			fwaBeam(m, v3(-.1+math.Cos(a)*.03, math.Sin(a)*.03, .036+.2+.26*.9), v3(-.1+math.Cos(a)*.07, math.Sin(a)*.07, .036+.2+.26+.06), .004, P.timber)
		}
		m.SetMat(MatRock)
		for i := 0; i < 10; i++ {
			a := float64(i) / 10 * 2 * math.Pi
			m.Groove(v3(.32+math.Cos(a)*.03, .2+math.Sin(a)*.03, .0605), v3(.32+math.Cos(a)*.095, .2+math.Sin(a)*.095, .0605), v3(0, 0, 1), .004, hexc(0x6a645a))
		}
		m.SetMat(MatLog)
		fwaBeam(m, v3(.32, .2, .06), v3(.32, .2, .2), .006, P.timber)
		fwaBeam(m, v3(.32, .2, .2), v3(.32, .34, .2), .005, P.timber)
		pwc4OPorch(m, P, .16, 0, .036, 0)
	case BFarm:
		for i := 0; i < 8; i++ {
			y := -.39 + float64(i)*.11
			m.SetMat(MatFlat)
			m.Groove(v3(-.42, y+.055, .051), v3(.42, y+.055, .051), v3(0, 0, 1), .01, hexc(0x4a3626))
			m.SetMat(MatLeaf)
			for j := 0; j < 7; j++ {
				x := -.36 + float64(j)*.12
				g := ternRGB((i+j)%3 == 0, hexc(0xa87a3a), hexc(0x6a8a3a))
				for q := 0; q < 5; q++ {
					a := float64(q)*1.26 + float64(j)
					m.Face(g.Scale(.9), v3(x, y, .066), v3(x+math.Cos(a)*.03, y+math.Sin(a)*.03, .09+.01*fa), v3(x+math.Cos(a+.4)*.012, y+math.Sin(a+.4)*.012, .072))
				}
				if true {
					m.Lathe(x, y, .1+.008*fa, .03, [][2]float64{{0, .006}, {.5, .009}, {1, 0}}, 4, hexc(0xc8a048), false)
				}
			}
		}
		m.SetMat(MatCloth)
		for _, y := range []float64{-.47, .47} {
			for x := -.44; x < .46; x += .09 {
				m.Lathe(x, y, .035, .012, [][2]float64{{0, .024}, {1, .024}}, 5, hexc(0xb8a070), false)
			}
		}
	case BCastle:
		jc := P.stoneD.Scale(.7)
		m.SetMat(MatFlat)
		for _, q := range [][3]float64{{.065, .44, .4}, {.13, .3, .27}} {
			z := q[0]
			rr := (q[1] + q[2]) / 2 * 1.01
			for i := 0; i < 8; i++ {
				a0, a1 := float64(i)/8*2*math.Pi, float64(i+1)/8*2*math.Pi
				am := (a0 + a1) / 2
				if math.Cos(am)+math.Sin(am) < -.5 {
					continue
				}
				o := v3(math.Cos(am), math.Sin(am), .2)
				m.Groove(v3(math.Cos(a0)*rr, math.Sin(a0)*rr, z), v3(math.Cos(a1)*rr, math.Sin(a1)*rr, z), o, .004, jc)
				pm := lerp3(v3(math.Cos(a0)*rr, math.Sin(a0)*rr, 0), v3(math.Cos(a1)*rr, math.Sin(a1)*rr, 0), .5)
				m.Groove(pm.Add(v3(0, 0, z-.025)), pm.Add(v3(0, 0, z+.025)), o, .004, jc)
			}
		}
		m.SetMat(MatRock)
		for i := 0; i < 12; i++ {
			a := (float64(i) + .5) / 12 * 2 * math.Pi
			if math.Cos(a) > .85 {
				continue
			}
			o := v3(math.Cos(a), math.Sin(a), 0)
			p := o.Mul(.25)
			m.BevelBox(WorldFrame().At(p.X, p.Y, .175).Yaw(a), .016, .022, .015, .005, P.stoneD.Scale(1.05), P.stone)
		}
		m.SetMat(MatRock)
		for _, s := range []float64{-1, 1} {
			m.BevelBox(WorldFrame().At(0, s*.07, .245), .1, .06, .015, .005, P.stoneD, P.stoneL)
		}
		m.SetMat(MatFlat)
		for _, s := range []float64{-1, 1} {
			for i := 0; i < 3; i++ {
				y := -.08 + .08*float64(i)
				c := v3(.092, y, .2+.012*s)
				m.Glow(hexc(0x80d0ff), c.Add(v3(.0015, -.012, -.004)), c.Add(v3(.0015, .012, -.004)), c.Add(v3(.0015, .008, .004)), c.Add(v3(.0015, -.008, .004)))
			}
		}
		rope := hexc(0xb8a070)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			ca, sa := math.Cos(a), math.Sin(a)
			p0, p1 := v3(ca*.36, sa*.36, .1), v3(ca*.1, sa*.1, .62)
			d := p1.Sub(p0).Norm()
			m.SetMat(MatCloth)
			for _, t := range []float64{.2, .32, .44} {
				p := lerp3(p0, p1, t)
				m.LatheAxis(p.Sub(d.Mul(.008)), d, .016, [][2]float64{{0, .036 - .02*t}, {.5, .04 - .02*t}, {1, .036 - .02*t}}, 6, rope, false)
			}
			m.SetMat(MatMetal)
			for j := 0; j < 8; j++ {
				b := float64(j)*math.Pi/4 + a
				m.Stud(v3(ca*.36+math.Cos(b)*.048, sa*.36+math.Sin(b)*.048, .12), v3(math.Cos(b), math.Sin(b), 0), .007, .006, P.iron.Scale(1.4))
			}
			m.SetMat(MatCloth)
			q := lerp3(p0, p1, .6)
			m.Face(hexc(0x3a6a9a), q, q.Add(v3(-sa*.05, ca*.05, -.05)), q.Add(v3(-sa*.02, ca*.02, -.1)))
			m.Face(P.red, q, q.Add(v3(sa*.05, -ca*.05, -.05)), q.Add(v3(sa*.02, -ca*.02, -.1)))
		}
		m.SetMat(MatRock)
		for i := 0; i < 16; i++ {
			a := (float64(i) + .5) / 16 * 2 * math.Pi
			if math.Cos(a) > .85 || math.Cos(a)+math.Sin(a) < -.7 {
				continue
			}
			p := v3(math.Cos(a)*.39, math.Sin(a)*.39, .1)
			m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z+.012).Yaw(a), .02, .03, .012, .005, P.stoneD.Scale(1.05), P.stone)
		}
		m.SetMat(MatMetal)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			tip := v3(math.Cos(a)*.1, math.Sin(a)*.1, .62)
			m.Lathe(tip.X, tip.Y, tip.Z-.04, .05, [][2]float64{{0, .02}, {.6, .014}, {1, .002}}, 6, P.iron.Scale(1.2), false)
			fwbPath(m, []V3{v3(math.Cos(a)*.2, math.Sin(a)*.2, .42), v3(math.Cos(a)*.12, math.Sin(a)*.12, .3), v3(math.Cos(a)*.06, math.Sin(a)*.06, .26)}, .004, .004, 1, 4, P.iron)
		}
		m.SetMat(MatCut)
		for _, s := range []float64{-1, 1} {
			fwaBx(m, WorldFrame(), .28, .4, s*.1-.012, s*.1+.012, 0, .12, .004, P.stoneD)
			fwaBx(m, WorldFrame(), .38, .41, s*.1-.016, s*.1+.016, .12, .15, .004, P.stoneL)
		}
	case BDock:
		pwc4GableHoist(m, P, -.2, -.14, .42+.03, .48+.03, .036, .2, .2, 1)
	case BBlacksmith:
		pwc4GableHoist(m, P, -.16, -.1, .44+.03, .48+.03, .036, .2, .2, 0)
	case BAirbase:
		m.SetMat(MatFlat)
		for i := 0; i < 16; i++ {
			a := float64(i) / 16 * 2 * math.Pi
			if math.Cos(a)+math.Sin(a) < -.6 {
				continue
			}
			o := v3(math.Cos(a), math.Sin(a), 0)
			m.Groove(o.Mul(.2).Add(v3(0, 0, .52)), o.Mul(.32).Add(v3(0, 0, .531)), v3(0, 0, 1), .003, P.timber.Scale(.6))
		}
		m.SetMat(MatCloth)
		for i := 0; i < 6; i++ {
			a := float64(i) / 6 * 2 * math.Pi
			for _, t := range []float64{.33, .5, .66} {
				p := lerp3(v3(math.Cos(a)*.3, math.Sin(a)*.3, 0), v3(math.Cos(a)*.14, math.Sin(a)*.14, .5), t)
				m.Lathe(p.X, p.Y, p.Z-.008, .016, [][2]float64{{0, .026}, {.5, .028}, {1, .026}}, 5, hexc(0xb8a070), false)
			}
		}
	case BNursery:
		pwc4OPorch(m, P, -.07, -.2, .036, 0)
		m.SetMat(MatFlat)
		for x := .13; x < .33; x += .04 {
			m.Groove(v3(x, .33, .01), v3(x, .33, .065), v3(0, 1, 0), .003, P.timber.Scale(.6))
		}
		m.SetMat(MatMetal)
		for _, x := range []float64{.13, .31} {
			fwaBx(m, WorldFrame(), x-.005, x+.005, .235, .335, -.002, .072, 0, P.iron)
		}
	case BTownCenter:
		z := ternF(P.age >= 2, .12, .036)
		top := z + .2 + .02*fa + .34
		m.SetMat(MatCloth)
		m.Lathe(-.02, 0, top-.04, .07, [][2]float64{{0, .06}, {.5, .055}, {1, .012}}, 8, P.hide.Scale(.9), true)
		m.SetMat(MatLog)
		for i := 0; i < 6; i++ {
			a := float64(i)/6*2*math.Pi + .2
			fwaBeam(m, v3(-.02+math.Cos(a)*.03, math.Sin(a)*.03, top-.05), v3(-.02+math.Cos(a)*.08, math.Sin(a)*.08, top+.06), .004, P.timber)
		}
		m.SetMat(MatCloth)
		m.Lathe(-.02, 0, top-.03, .014, [][2]float64{{0, .045}, {1, .045}}, 6, hexc(0xb8a070), false)
	case BMarket:
		for _, s := range []float64{-1, 1} {
			y := s * .28
			m.SetMat(MatFlat)
			for xx := .18; xx < .4; xx += .04 {
				m.Groove(v3(xx, y+.09, .005), v3(xx, y+.09, .075), v3(0, 1, 0), .003, P.timber.Scale(.6))
			}
			m.SetMat(MatFlat)
			fwaStitch(m, v3(.1, y, .2705), v3(.43, y, .2005), v3(.2, 0, 1).Norm(), 7, P.roof.Scale(.5))
			m.SetMat(MatCloth)
			for _, dx := range []float64{.12, .4} {
				for _, dy := range []float64{-.1, .1} {
					m.Lathe(dx, y+dy, .14, .016, [][2]float64{{0, .012}, {.5, .014}, {1, .012}}, 5, hexc(0xb8a070), false)
				}
			}
		}
	case BMonastery:
		pwc4OPorch(m, P, .22, 0, .036, 0)
		m.SetMat(MatFlat)
		for _, s := range []float64{-1, 1} {
			for i := 1; i < 4; i++ {
				m.Lathe(.34, s*.28, .3*float64(i)/4-.006, .012, [][2]float64{{0, .039}, {1, .039}}, 6, P.trim.Scale(.8), false)
			}
			m.SetMat(MatCloth)
			for j := 0; j < 3; j++ {
				a := float64(j)*.6 - .6
				p := v3(.34, s*.28, .28)
				m.Face(ternRGB(j%2 == 0, hexc(0xe8e0c8), hexc(0x3a6a8a)), p, p.Add(v3(.01, s*.05*math.Cos(a), .06)), p.Add(v3(.0, s*.02, .08)))
			}
			m.SetMat(MatFlat)
		}
	}
}

func pwc4OPorch(m *Mesh, P fwaBP, x, y, z, a float64) {
	ca, sa := math.Cos(a), math.Sin(a)
	o, t := v3(ca, sa, 0), v3(-sa, ca, 0)
	b := v3(x, y, z)
	m.SetMat(MatLog)
	for _, s := range []float64{-1, 1} {
		fwaBeam(m, b.Add(o.Mul(.09)).Add(t.Mul(s*.07)), b.Add(o.Mul(.09)).Add(t.Mul(s*.07)).Add(v3(0, 0, .17)), .007, P.timber)
		fwaBeam(m, b.Add(o.Mul(.09)).Add(t.Mul(s*.07)).Add(v3(0, 0, .17)), b.Add(t.Mul(s*.07)).Add(v3(0, 0, .2)), .005, P.timber)
	}
	m.SetMat(MatCloth)
	p00, p10 := b.Add(t.Mul(-.08)).Add(v3(0, 0, .205)), b.Add(t.Mul(.08)).Add(v3(0, 0, .205))
	p11, p01 := b.Add(o.Mul(.1)).Add(t.Mul(.08)).Add(v3(0, 0, .17)), b.Add(o.Mul(.1)).Add(t.Mul(-.08)).Add(v3(0, 0, .17))
	pwc3Drape(m, p00, p10, p11, p01, 3, 2, .012, P.hide.Scale(.9))
	m.SetMat(MatCloth)
	for _, s := range []float64{-1, 1} {
		q := b.Add(o.Mul(.09)).Add(t.Mul(s * .07))
		m.Lathe(q.X, q.Y, z+.14, .016, [][2]float64{{0, .011}, {.5, .013}, {1, .011}}, 5, hexc(0xb8a070), false)
	}
}

func pwc4Quoins(m *Mesh, P fwaBP, x, y, r, z0, z1 float64, n int, rot float64) {
	old := m.SetMat(MatCut)
	for i := 0; i < n; i++ {
		a := rot + float64(i)/float64(n)*2*math.Pi
		ca, sa := math.Cos(a), math.Sin(a)
		if ca+sa < -.5 {
			continue
		}
		j := 0
		for z := z0; z < z1-.03; z += .042 {
			e := .016 + .008*float64(j%2)
			g := Frame{v3(x+ca*r*1.005, y+sa*r*1.005, z), v3(-sa, ca, 0), v3(ca, sa, 0), v3(0, 0, 1)}
			fwaBx(m, g, -e, e, -.01, .004, .002, .034, 0, P.stoneL.Scale(.95+.04*float64(j%2)))
			j++
		}
	}
	m.SetMat(old)
}

func pwc4UdBody(b *fwbB) {
	m := b.m
	jc := b.stoneD.Scale(0.65)
	switch b.k {
	case BTower, BDefInf, BDefVeh, BDefAir:
		b.courses(0, 0, 0.74, 0.74, 0.02, 0.02+0.11*0.78, 0.95, jc)
		b.courses(0, 0, 0.5624, 0.5624, 0.13, 0.13+0.11*0.78, 0.95, jc)
		pwc3RimSquare(b, 0, 0, 0.335, 0.13, 5, 0.02, 0.03, b.stoneD, true)
		z, w := 0.24, 0.5624
		h := 0.5
		if b.k == BTower {
			h = 0.62
		}
		rad := func(zz float64) float64 {
			t := (zz - z) / h
			if t < 0.2 {
				return w * (0.42 - 0.12*t/0.2)
			}
			return w * (0.3 - 0.04*(t-0.2)/0.8)
		}
		m.SetMat(MatFlat)
		for zz := z + 0.04; zz < z+h-0.02; zz += 0.045 {
			pwc3Ring(b, 0, 0, rad(zz)*1.004, zz, 8, math.Pi/8, jc)
		}
		pwc3Joints(b, 0, 0, rad(z+h*0.5)*0.93, z+h*0.22, z+h*0.95, 8, 0, jc)
		m.SetMat(MatMetal)
		zb := z + h*0.46
		b.poly(0, 0, 8, math.Pi/8, [][2]float64{{zb, rad(zb) * 1.04}, {zb + 0.018, rad(zb+0.018) * 1.04}}, b.metal.Scale(0.8))
		for i := 0; i < 8; i++ {
			an := float64(i) * math.Pi / 4
			if math.Cos(an)+math.Sin(an) < -0.4 {
				continue
			}
			o := v3(math.Cos(an), math.Sin(an), 0)
			m.Stud(o.Mul(rad(zb)*1.04*0.924).Add(v3(0, 0, zb+0.009)), o, 0.008, 0.006, b.metal.Scale(1.3))
		}
		for i := 0; i < 2; i++ {
			an := float64(i) * math.Pi / 2
			zz := z + h*0.24
			r := rad(zz) * 0.924
			f := fwbWF(math.Cos(an)*r, math.Sin(an)*r, 0, an)
			b.lancet(f, 0, zz, 0.024, 0.07, b.stoneD, b.glow)
			zs := z + h*0.82
			fs := fwbWF(math.Cos(an)*rad(zs)*0.924, math.Sin(an)*rad(zs)*0.924, 0, an)
			m.SetMat(MatFlat)
			m.Face(b.dark, fs.P(-0.022, 0.003, zs-0.03), fs.P(0.022, 0.003, zs-0.03), fs.P(0.022, 0.003, zs+0.02), fs.P(0, 0.003, zs+0.04), fs.P(-0.022, 0.003, zs+0.02))
			fwbSkull(m, fs.P(0, 0.012, zs-0.005), f.Y, 0.026, b.bone, b.glow)
		}
		m.SetMat(MatRock)
		for i := 0; i < 4; i++ {
			an := float64(i)*math.Pi/2 + math.Pi/4
			ca, sa := math.Cos(an), math.Sin(an)
			if ca+sa < -0.4 {
				continue
			}
			for k := 0; k < 3; k++ {
				t := 0.15 + 0.22*float64(k)
				rr := w * (0.44 - 0.41*t/0.82)
				p := v3(ca*rr, sa*rr, z+h*t)
				fwbClaw(m, []V3{p, p.Add(v3(ca*0.04, sa*0.04, 0.02)), p.Add(v3(ca*0.06, sa*0.06, 0.05))}, 0.008, b.bone)
			}
		}
	case BNursery:
		x, y := -0.24, -0.24
		w0 := 0.374
		b.courses(x, y, w0, w0, 0.02, 0.02+0.09*0.78, 0.95, jc)
		b.courses(x, y, w0*0.74, w0*0.74, 0.11, 0.11+0.09*0.78, 0.95, jc)
		pwc3RimSquare(b, x, y, w0*0.74*0.5+0.02, 0.11, 4, 0.016, 0.022, b.stoneD, false)
		zt := 0.2
		hw := w0 * 0.74 * 0.5
		m.SetMat(MatSlate)
		b.tier(x, y, 0, [][4]float64{{zt, hw * 2.2, hw * 2.2, 0.01}, {zt + 0.02, hw * 2.1, hw * 2.1, 0.01}, {zt + 0.16, 0.01, 0.01, 0.002}}, b.roof)
		for j := 1; j < 6; j++ {
			t := float64(j) / 6
			s := hw * 1.05 * (1 - t)
			zz := zt + 0.02 + 0.14*t + 0.002
			for side := 0; side < 2; side++ {
				ang := float64(side) * math.Pi / 2
				f := fwbWF(x+math.Cos(ang)*s, y+math.Sin(ang)*s, 0, ang)
				b.line(f.P(-s, 0.004, zz), f.P(s, 0.004, zz), v3(math.Cos(ang), math.Sin(ang), 0.9).Norm(), 0.006, b.roofD)
			}
		}
		m.SetMat(MatRock)
		for i := 0; i < 4; i++ {
			an := float64(i)*math.Pi/2 + math.Pi/4
			ca, sa := math.Cos(an), math.Sin(an)
			fwbClaw(m, []V3{v3(x+ca*hw*1.5, y+sa*hw*1.5, zt+0.01), v3(x+ca*hw*0.7, y+sa*hw*0.7, zt+0.09), v3(x+ca*hw*0.2, y+sa*hw*0.2, zt+0.19)}, 0.01, b.bone)
		}
		fwbClaw(m, []V3{v3(x, y, zt+0.15), v3(x+0.01, y, zt+0.21), v3(x-0.005, y, zt+0.25)}, 0.012, b.bone)
		for i := 0; i < 2; i++ {
			an := float64(i) * math.Pi / 2
			f := fwbWF(x+math.Cos(an)*w0*0.5, y+math.Sin(an)*w0*0.5, 0, an)
			for _, u := range []float64{-0.11, 0.11} {
				if i == 0 && math.Abs(u) < 0.06 {
					continue
				}
				b.slit(f, u, 0.065, 0.014, 0.04, b.glow)
			}
			f2 := fwbWF(x+math.Cos(an)*w0*0.37, y+math.Sin(an)*w0*0.37, 0, an)
			if i == 1 {
				fwbSkull(m, f2.P(0, 0.01, 0.16), f2.Y, 0.03, b.bone, b.glow)
			}
			m.SetMat(MatMetal)
			for _, u := range []float64{-0.1, -0.05, 0.05, 0.1} {
				m.Stud(f2.P(u, 0.004, 0.13), f2.Y, 0.006, 0.005, b.metal.Scale(1.3))
			}
		}
		pwc3RimSquare(b, x, y, w0*0.5+0.01, 0.02, 5, 0.018, 0.026, b.stoneD, false)
	case BTech:
		m.SetMat(MatFlat)
		for i := 0; i < 8; i++ {
			an := float64(i) * math.Pi / 4
			ca, sa := math.Cos(an), math.Sin(an)
			if ca+sa < -0.6 {
				continue
			}
			f := fwbWF(ca*0.35, sa*0.35, 0, an)
			for _, z := range []float64{0.05, 0.08} {
				b.line(f.P(-0.12, 0.0015, z), f.P(0.12, 0.0015, z), f.Y, 0.004, jc)
			}
			for _, u := range []float64{-0.06, 0.04} {
				b.line(f.P(u, 0.0015, 0.024), f.P(u, 0.0015, 0.048), f.Y, 0.004, jc)
				b.line(f.P(u+0.03, 0.0015, 0.052), f.P(u+0.03, 0.0015, 0.078), f.Y, 0.004, jc)
			}
			m.SetMat(MatMetal)
			m.Torus(f.P(0, 0.006, 0.07), f.Y, 0.012, 0.003, 6, 3, b.metal)
			m.SetMat(MatFlat)
		}
		pwc3RimRing(b, 0, 0, 0.255, 0.03, 16, 0.018, 0.02, b.stoneD, false)
		m.SetMat(MatFlat)
		for i := 0; i < 8; i++ {
			an := float64(i)*math.Pi/4 + math.Pi/8
			o := v3(math.Cos(an), math.Sin(an), 0)
			m.Glow(b.glow.Scale(0.8), o.Mul(0.2).Add(v3(-o.Y*0.006, o.X*0.006, 0.0315)), o.Mul(0.24).Add(v3(-o.Y*0.006, o.X*0.006, 0.0315)), o.Mul(0.24).Add(v3(o.Y*0.006, -o.X*0.006, 0.0315)), o.Mul(0.2).Add(v3(o.Y*0.006, -o.X*0.006, 0.0315)))
		}
	}
}

func pwc4LgBody(b *fwbB) {
	m := b.m
	jc := b.dark.Scale(1.4)
	switch b.k {
	case BTower, BDefInf, BDefVeh, BDefAir:
		w := 0.15
		h := 0.6
		if b.k == BTower {
			h = 0.74
		}
		z0 := 0.12
		b.courses(0, 0, w*2.1, w*2.1, 0.02, 0.08, 0.9, jc)
		pwc3RimSquare(b, 0, 0, w*0.8, 0.12, 3, 0.016, 0.02, b.stoneD, true)
		rad := func(t float64) float64 {
			switch {
			case t < 0.35:
				return w * (0.75 - 0.13*t/0.35)
			case t < 0.72:
				return w * (0.58 - 0.08*(t-0.4)/0.32)
			}
			return w * (0.46 - 0.06*(t-0.77)/0.23)
		}
		m.SetMat(MatFlat)
		for _, t := range []float64{0.08, 0.16, 0.24, 0.32, 0.46, 0.54, 0.62, 0.84, 0.92} {
			pwc3Ring(b, 0, 0, rad(t)*1.006, z0+h*t, 8, math.Pi/8, jc)
		}
		for i := 0; i < 8; i++ {
			an := float64(i)*math.Pi/4 + math.Pi/8
			if math.Cos(an)+math.Sin(an) < -0.4 {
				continue
			}
			o := v3(math.Cos(an), math.Sin(an), 0)
			b.line(o.Mul(rad(0.02)*1.005).Add(v3(0, 0, z0+0.01)), o.Mul(rad(0.34)*1.005).Add(v3(0, 0, z0+h*0.34)), o, 0.004, jc)
		}
		m.SetMat(MatMetal)
		for i := 0; i < 8; i++ {
			an := float64(i)*math.Pi/4 + math.Pi/8 + math.Pi/8
			if math.Cos(an)+math.Sin(an) < -0.4 {
				continue
			}
			o := v3(math.Cos(an), math.Sin(an), 0)
			for _, t := range []float64{0.12, 0.28, 0.5} {
				m.Stud(o.Mul(rad(t)*0.93).Add(v3(0, 0, z0+h*t)), o, 0.006, 0.005, b.metal.Scale(1.3))
			}
		}
		for dir := 0; dir < 2; dir++ {
			an := float64(dir)*math.Pi/2 + math.Pi/4
			r := rad(0.1) * 0.93
			pwc3LgRunes(b, fwbWF(math.Cos(an)*r, math.Sin(an)*r, 0, an), 0, z0+h*0.1, 0.06)
		}
	case BSpecB:
		b.courses(0, 0, 0.5*1.41, 0.5*1.41, 0.02, 0.1, 0.8, jc)
		f := fwbWF(0, 0, 0.1, math.Pi/4)
		m.SetMat(MatMetal)
		for i := 0; i < 12; i++ {
			an := float64(i)*math.Pi/6 + math.Pi/12
			p := f.P(math.Cos(an)*0.36, 0.052, 0.42+math.Sin(an)*0.36)
			if p.Z < 0.12 {
				continue
			}
			tang := f.X.Mul(-math.Sin(an)).Add(f.Z.Mul(math.Cos(an)))
			radial := f.X.Mul(math.Cos(an)).Add(f.Z.Mul(math.Sin(an)))
			m.BevelBox(Frame{p, tang, f.Y, radial}, 0.05, 0.008, 0.045, 0.004, b.stoneD.Scale(1.2), b.metal)
			m.Stud(p.Add(f.Y.Mul(0.009)), f.Y, 0.008, 0.006, b.metal.Scale(1.4))
		}
		for i := 0; i < 16; i++ {
			an := float64(i) * math.Pi / 8
			b.line(f.P(math.Cos(an)*0.32, -0.05, 0.42+math.Sin(an)*0.32), f.P(math.Cos(an)*0.4, -0.05, 0.42+math.Sin(an)*0.4), f.Y.Mul(-1), 0.005, jc)
		}
		b.steps(fwbWF(0.21, 0.21, 0.02, math.Pi/4), 0, 0.26, 0.12, 0.08, 4, b.stoneD)
		pwc3RimSquare(b, 0, 0, 0.3, 0.1, 4, 0.018, 0.024, b.stoneD, true)
		for _, s := range []float64{-1, 1} {
			p := f.P(s*0.2, 0, 0)
			pwc3LgRunes(b, fwbWF(p.X+0.18, p.Y+0.18, 0, math.Pi/4), 0, 0.06, 0.12)
		}
	case BTech:
		m.SetMat(MatFlat)
		pwc3Ring(b, 0, 0, 0.404, 0.05, 8, math.Pi/8, jc)
		pwc3Ring(b, 0, 0, 0.385, 0.08, 8, math.Pi/8, jc)
		pwc3Joints(b, 0, 0, 0.39, 0.02, 0.1, 16, math.Pi/16, jc)
		pwc3RimRing(b, 0, 0, 0.31, 0.105, 12, 0.02, 0.026, b.stoneD, true)
		m.SetMat(MatMetal)
		for i := 0; i < 6; i++ {
			an := float64(i) * math.Pi / 3
			ca, sa := math.Cos(an), math.Sin(an)
			if ca+sa < -0.8 {
				continue
			}
			p := v3(ca*0.345, sa*0.345, 0.3)
			fr := Frame{p, v3(-sa, ca, 0), v3(ca, sa, 0.15).Norm(), v3(0, 0, 1)}
			m.BevelBox(fr, 0.03, 0.01, 0.06, 0.004, b.metal.Scale(0.8), b.metal)
			for _, dz := range []float64{-0.035, 0.035} {
				m.Stud(fr.P(0, 0.011, dz), fr.Y, 0.006, 0.005, b.metal.Scale(1.4))
			}
		}
		for i := 0; i < 3; i++ {
			an := float64(i)*2.1 + 0.5
			for _, t := range []float64{0.3, 0.6} {
				p := v3(math.Cos(an)*(0.2+0.2*t*1.4), math.Sin(an)*(0.2+0.2*t*1.4), 0.14+0.03*t)
				m.LatheAxis(p.Sub(v3(math.Cos(an), math.Sin(an), 0).Mul(0.008)), v3(math.Cos(an), math.Sin(an), 0), 0.016, [][2]float64{{0, 0.036}, {1, 0.036}}, 6, b.metal.Scale(1.2), false)
			}
		}
		m.SetMat(MatRock)
		for i := 0; i < 8; i++ {
			an := float64(i)*math.Pi/4 + math.Pi/8
			ca, sa := math.Cos(an), math.Sin(an)
			fwbClaw(m, []V3{v3(ca*0.24, sa*0.24, 0.105), v3(ca*0.19, sa*0.19, 0.2), v3(ca*0.13, sa*0.13, 0.26)}, 0.014, b.bone)
		}
		m.SetMat(MatFlat)
		for i := 0; i < 2; i++ {
			an := float64(i)*math.Pi/2 + math.Pi/8
			pwc3LgRunes(b, fwbWF(math.Cos(an)*0.33, math.Sin(an)*0.33, 0, an), 0, 0.12, 0.14)
		}
		m.SetMat(MatMetal)
		for i := 0; i < 16; i++ {
			an := float64(i)*math.Pi/8 + math.Pi/16
			if math.Cos(an)+math.Sin(an) < -0.4 {
				continue
			}
			o := v3(math.Cos(an), math.Sin(an), 0)
			m.Stud(o.Mul(0.37).Add(v3(0, 0, 0.065)), o, 0.006, 0.005, b.metal.Scale(1.3))
		}
	case BMill:
		x, y := -0.12, -0.08
		b.courses(x, y, 0.5, 0.5, 0.02, 0.08, 0.92, jc)
		m.SetMat(MatFlat)
		for _, z := range []float64{0.2, 0.28, 0.36} {
			r := 0.16 - 0.05*(z-0.16)/(0.43-0.16)
			pwc3Ring(b, x, y, r*1.006, z, 8, math.Pi/8, jc)
		}
	}
}

func pwc4LgTop(m *Mesh) V3 {
	best := v3(0, 0, -1)
	for _, p := range m.Parts {
		for _, f := range p.F {
			for _, q := range f.P {
				if q.X*q.X+q.Y*q.Y < 0.36*0.36 && q.Z > best.Z {
					best = q
				}
			}
		}
	}
	return best
}

func pwc4LgAge3(b *fwbB) {
	if b.age < 3 {
		return
	}
	switch b.k {
	case BTownCenter, BMonastery, BUniversity, BCastle, BWonder, BAirbase, BFarm, BShieldGen, BPowerGen:
		return
	}
	m := b.m
	top := pwc4LgTop(m)
	if top.Z > 0.1 {
		z := top.Z - 0.05
		m.SetMat(MatMetal)
		b.poly(top.X, top.Y, 8, math.Pi/8, [][2]float64{{z - 0.012, 0.03}, {z, 0.036}, {z + 0.012, 0.03}}, b.metal.Scale(0.9))
		lgHorns(b, top.X, top.Y, z, math.Pi/4, 0.07, b.stoneD.Scale(1.2))
	}
	switch b.k {
	case BBarracks:
		for dir := 0; dir < 2; dir++ {
			ang := float64(dir) * math.Pi / 2
			pwc3LgRunes(b, fwbWF(-0.06+math.Cos(ang)*0.272, -0.06+math.Sin(ang)*0.272, 0, ang), 0, 0.3, 0.32)
		}
	case BBlacksmith:
		pwc3LgRunes(b, fwbWF(0.33, -0.04, 0, 0), 0, 0.09, 0.4)
		pwc3LgRunes(b, fwbWF(-0.04, 0.29, 0, math.Pi/2), 0, 0.09, 0.4)
	case BTower, BDefInf, BDefVeh, BDefAir:
		for dir := 0; dir < 2; dir++ {
			an := float64(dir)*math.Pi/2 + math.Pi/4
			r := 0.15 * 0.55
			h := ternF(b.k == BTower, 0.74, 0.6)
			pwc3LgRunes(b, fwbWF(math.Cos(an)*r, math.Sin(an)*r, 0, an), 0, 0.12+h*0.6, 0.05)
		}
	case BSpecB:
		f := fwbWF(0, 0, 0.1, math.Pi/4)
		pwc3LgRunes(b, fwbWF(f.O.X+0.36*0.7, f.O.Y+0.36*0.7, 0, math.Pi/4), 0, 0.03, 0.3)
	}
}

func pwc4NeGate(b *fwbB, L, h float64, open bool) {
	m := b.m
	a := b.age
	arch := func(t float64) V3 {
		x := 0.7 + (L-1.4)*t
		z := h*0.85 + (h+0.15-h*0.85)*math.Sin(t*math.Pi)*1.05
		return v3(x, 0.5, z)
	}
	m.SetMat(MatBark)
	t1 := 0.55
	if a >= 1 {
		t1 = 1
	}
	var pts []V3
	for i := 0; i <= 16; i++ {
		t := t1 * float64(i) / 16
		p := arch(t)
		an := t * math.Pi * 7
		pts = append(pts, p.Add(v3(0, 0.07*math.Cos(an), 0.07*math.Sin(an))))
	}
	fwbPath(m, pts, 0.032, 0.022, 1, 6, b.woodD)
	m.SetMat(MatLeaf)
	nl := 14 + 6*min(a, 1)
	for i := 0; i < nl; i++ {
		t := (float64(i) + 0.5) / float64(nl)
		p := arch(t).Add(v3(0, 0, -0.02))
		s := float64(i%2*2 - 1)
		dir := v3(0.3*s, s*0.8, -0.6).Norm()
		dwcbLeaf(m, p.Add(v3(0, s*0.08, 0)), dir, v3(0, s, 0.3).Norm(), 0.19, 0.06, b.leaf.Scale(0.95+0.08*float64(i%3)))
	}
	m.SetMat(MatMarble)
	kc := arch(0.5).Add(v3(0, 0, 0.02))
	b.poly(kc.X, kc.Y, 6, 0, [][2]float64{{kc.Z - 0.08, 0.06}, {kc.Z, 0.09}, {kc.Z + 0.06, 0.07}, {kc.Z + 0.09, 0.02}}, b.stone)
	m.SetMat(MatFlat)
	for _, s := range []float64{-1, 1} {
		m.GlowDot(hexc(0xb8d8ff), kc.Add(v3(0, s*0.085, 0)), 0.025)
	}
	if !open {
		for _, s := range []float64{-1, 1} {
			x0, x1 := L/2, L/2+s*(L/2-0.75)
			lo, hi := math.Min(x0, x1), math.Max(x0, x1)
			m.SetMat(MatFlat)
			for x := lo + 0.1; x < hi-0.04; x += 0.1 {
				for _, y := range []float64{0.552, 0.448} {
					m.Groove(v3(x, y, 0.02), v3(x, y, h-0.22), v3(0, y-0.5, 0), 0.008, b.woodD.Scale(0.7))
				}
			}
			xc := (lo + hi) / 2
			neCrescent(m, v3(xc, 0.556, (h-0.2)*0.55), v3(0, 1, 0), v3(0, 0, 1), 0.14, 0.012, b.trim)
			m.SetMat(MatFlat)
			m.GlowDot(hexc(0xb8d8ff), v3(xc+0.02, 0.56, (h-0.2)*0.55), 0.022)
			m.SetMat(MatLeaf)
			var vp []V3
			for i := 0; i <= 6; i++ {
				t := float64(i) / 6
				vp = append(vp, v3(lo+0.05+(hi-lo-0.1)*t, 0.558, 0.06+(h-0.32)*t+0.06*math.Sin(t*9)))
			}
			fwbPath(m, vp, 0.012, 0.008, 1, 4, b.leafD)
			for i := 1; i < 6; i++ {
				p := vp[i]
				dwcbLeaf(m, p, v3(0.3, 0.4, float64(i%2*2-1)*0.5).Norm(), v3(0, 1, 0), 0.08, 0.03, b.leaf.Scale(0.9))
			}
		}
	}
	m.SetMat(MatBark)
	for _, x := range []float64{0.55, L - 0.55} {
		for i := 0; i < 3; i++ {
			an := float64(i)*2.1 + 1.0
			ca, sa := math.Cos(an), math.Sin(an)
			m.Extrude(Frame{v3(x+ca*0.2, 0.5+sa*0.2, 0), v3(ca, sa, 0), v3(-sa, ca, 0), v3(0, 0, 1)}, [][2]float64{{0, 0}, {0.18, 0}, {0.08, 0.06}, {0.02, 0.22}, {0, 0.3}}, -0.025, 0.025, 0.008, b.woodD, b.wood)
		}
	}
	if a >= 2 {
		m.SetMat(MatBark)
		for i, t := range []float64{0.2, 0.38, 0.62, 0.8} {
			p := arch(t)
			s := 1.0
			if t > 0.5 {
				s = -1
			}
			_ = i
			fwbClaw(m, []V3{p, p.Add(v3(-s*0.08, 0, 0.25)), p.Add(v3(-s*0.02, 0, 0.45)), p.Add(v3(s*0.08, 0, 0.55))}, 0.03, b.wood.Scale(1.05))
		}
		for _, t := range []float64{0.25, 0.75} {
			neLantern(b, arch(t).Add(v3(0, 0, -0.05)), 0.12)
		}
	}
	if a >= 3 {
		c := arch(0.5).Add(v3(0, 0, 0.42))
		neCanopy(b, c.Add(v3(-L*0.18, 0, -0.06)), 0.32, 0.18, b.leaf.Scale(0.95))
		neCanopy(b, c.Add(v3(L*0.18, 0, -0.06)), 0.32, 0.18, b.leaf.Scale(1.0))
		m.SetMat(MatFlat)
		var disc []V3
		for i := 0; i < 12; i++ {
			an := float64(i) / 12 * 2 * math.Pi
			disc = append(disc, c.Add(v3(math.Cos(an)*0.16, 0.06, math.Sin(an)*0.16+0.12)))
		}
		m.Glow(hexc(0xc8e0ff), disc...)
		neCrescent(m, c.Add(v3(0, 0.07, 0.12)), v3(0, 1, 0), v3(0, 0, 1), 0.19, 0.02, b.trim)
	}
}

func pwcFeather(m *Mesh, b, t, wv V3, w float64, col RGB) {
	d := t.Sub(b)
	p1, p2 := b.Add(d.Mul(.55)), b.Add(d.Mul(.88))
	m.Face(col, b, b.Sub(wv.Mul(w*.4)), p1.Sub(wv.Mul(w)), p2.Sub(wv.Mul(w*.62)), t)
	m.Face(col.Scale(.9), b, t, p2.Add(wv.Mul(w*.62)), p1.Add(wv.Mul(w)), b.Add(wv.Mul(w*.4)))
}

func pwcFwbAfter(b *fwbB) {
	switch b.fac {
	case 0:
		pwcUdAge(b)
		pwc3UdAge(b)
		pwc3UdBody(b)
		pwc4UdBody(b)
	case 1:
		pwcNeBld(b)
		if b.k == BPowerGen || b.k == BShieldGen {
			pwcFill(b, 2150)
		}
	case 2:
		pwc3LgBody(b)
		pwc3LgBody2(b)
		pwc3LgAge(b)
		pwc4LgBody(b)
		pwc4LgAge3(b)
	}
}

func pwcFill(b *fwbB, target int) {
	if pwc3NoFill {
		return
	}
	m := b.m
	target += 120 * b.age
	for i := 0; i < 48 && meshFaces(m) < target; i++ {
		an := float64(i)*2.399 + .3
		if math.Cos(an) > .2 && math.Sin(an) > -.2 {
			continue
		}
		r := .4 + .05*b.rnd()
		x, y := math.Cos(an)*r, math.Sin(an)*r
		if math.Abs(x) > .44 {
			x = math.Copysign(.44, x)
		}
		if math.Abs(y) > .44 {
			y = math.Copysign(.44, y)
		}
		switch b.fac {
		case 1:
			switch i % 4 {
			case 0:
				pwcNeBush(b, x, y, .035)
			case 1:
				pwcNeStone(b, x, y, .1+.03*b.rnd(), an)
			case 2:
				m.SetMat(MatLeaf)
				for k := 0; k < 6; k++ {
					a2 := float64(k) * 1.05
					d := v3(math.Cos(a2)*.7, math.Sin(a2)*.7, .7).Norm()
					dwcbLeaf(m, v3(x, y, .025), d, v3(-d.X*.5, -d.Y*.5, 1).Norm(), .06, .014, b.leaf.Scale(.85+.05*float64(k%3)))
				}
			default:
				pwcNeLampTree(b, x, y, .18, an+math.Pi)
			}
		case 0:
			switch i % 3 {
			case 0:
				udGrave(b, x, y, .07+.02*b.rnd(), an, i%3)
			case 1:
				m.SetMat(MatPlank)
				fwbRod(m, v3(x, y, .02), v3(x, y, .15), .008, .006, 5, b.wood)
				fwbSkull(m, v3(x, y, .17), v3(math.Cos(an), math.Sin(an), 0), .04, b.bone, b.glow)
			default:
				m.SetMat(MatRock)
				for k := 0; k < 4; k++ {
					a2 := an + float64(k)*1.6
					fwbClaw(m, []V3{v3(x+math.Cos(a2)*.03, y+math.Sin(a2)*.03, .025), v3(x, y, .05), v3(x-math.Cos(a2)*.03, y-math.Sin(a2)*.03, .03)}, .008, b.bone)
				}
				fwbSkull(m, v3(x, y, .06), v3(math.Cos(an), math.Sin(an), 0), .03, b.bone, RGB{})
			}
		default:
			switch i % 3 {
			case 0:
				fwbCrystal(m, v3(x, y, .02), .02, .08+.04*b.rnd(), b.glow)
				fwbCrystal(m, v3(x+.03, y-.02, .02), .012, .05, b.glow.Scale(.85))
			case 1:
				pwcLgSpikePost(b, x, y, .12+.04*b.rnd())
			default:
				pwcLgSpikePost(b, x, y, .14)
				m.SetMat(MatMetal)
				fwbClaw(m, []V3{v3(x, y, .1), v3(x-math.Cos(an)*.05, y-math.Sin(an)*.05, .05), v3(x-math.Cos(an)*.08, y-math.Sin(an)*.08, .025)}, .005, b.metal)
				fwbSkull(m, v3(x-math.Cos(an)*.09, y-math.Sin(an)*.09, .04), v3(math.Cos(an), math.Sin(an), 0), .03, b.bone, b.glow)
			}
		}
	}
}

func pwcUdPave(b *fwbB, r0, r1 float64, n int) {
	m := b.m
	old := m.SetMat(MatCut)
	for i := 0; i < n; i++ {
		an := (float64(i) + .4*b.rnd()) / float64(n) * 2 * math.Pi
		r := r0 + (r1-r0)*b.rnd()
		x, y := math.Cos(an)*r, math.Sin(an)*r
		s := .03 + .015*b.rnd()
		b.poly(x, y, 5, an, [][2]float64{{.02, s}, {.028, s * .88}}, b.stone.Scale(.8+.2*b.rnd()))
	}
	for i := 0; i < 3; i++ {
		an := float64(i)*2.2 + .7
		fwbSkull(m, v3(math.Cos(an)*r1*.95, math.Sin(an)*r1*.95, .045), v3(math.Cos(an), math.Sin(an), 0), .035, b.bone, RGB{})
	}
	m.SetMat(old)
}

func pwcUdCoffin(b *fwbB, x, y, yaw float64) {
	m := b.m
	old := m.SetMat(MatPlank)
	f := WorldFrame().At(x, y, .02).Yaw(yaw).Pitch(-.25)
	m.Extrude(Frame{f.O, f.Y, f.X, f.Z}, [][2]float64{{-.025, 0}, {.025, 0}, {.04, .16}, {.02, .2}, {-.02, .2}, {-.04, .16}}, -.015, .015, .004, b.woodD, b.wood)
	m.SetMat(MatMetal)
	m.Face(b.metal, f.P(.016, -.004, .1), f.P(.016, .004, .1), f.P(.016, .004, .16), f.P(.016, -.004, .16))
	m.Face(b.metal, f.P(.016, -.02, .135), f.P(.016, .02, .135), f.P(.016, .02, .143), f.P(.016, -.02, .143))
	m.SetMat(old)
}

func pwcUdVat(b *fwbB, x, y, s float64) {
	m := b.m
	old := m.SetMat(MatMetal)
	for i := 0; i < 3; i++ {
		an := float64(i)*2.1 + .3
		fwbRod(m, v3(x+math.Cos(an)*s*.9, y+math.Sin(an)*s*.9, .02), v3(x+math.Cos(an)*s*.7, y+math.Sin(an)*s*.7, s*.6), s*.08, s*.06, 4, b.metal.Scale(.6))
	}
	b.poly(x, y, 10, 0, [][2]float64{{s * .5, s * .5}, {s * .8, s * .95}, {s * 1.15, s}, {s * 1.2, s * .9}}, b.metal.Scale(.75))
	m.SetMat(MatFlat)
	var w []V3
	for i := 0; i < 10; i++ {
		an := float64(i) / 10 * 2 * math.Pi
		w = append(w, v3(x+math.Cos(an)*s*.85, y+math.Sin(an)*s*.85, s*1.13))
	}
	m.Glow(b.glow.Scale(.8), w...)
	m.GlowDot(b.glow.Mix(hexc(0xffffff), .4), v3(x, y, s*1.2), s*.25)
	m.SetMat(old)
}

func pwcUdAge(b *fwbB) {
	m := b.m
	a := b.age
	switch b.k {
	case BBarracks:
		pwcUdPave(b, .38, .47, 18)
		pwcUdCoffin(b, .42, -.3, 0)
		pwcUdCoffin(b, -.3, .42, math.Pi/2)
		if a >= 1 {
			b.brazier(.4, .3, .02, .04, b.glow)
			b.brazier(.3, .4, .02, .04, b.glow)
		}
		if a >= 2 {
			pwcUdMausoleum(b, -.34, -.34, .2, .16)
		}
		if a >= 3 {
			pwcUdStonewing(b, .4, -.12, .2, .07, 0)
			pwcUdStonewing(b, -.12, .4, .2, .07, math.Pi/2)
			b.flag(-.42, .2, .02, .34)
		}
	case BStable:
		pwcUdPave(b, .4, .47, 12)
		if a >= 1 {
			pwcUdVat(b, .38, .02, .07)
		}
		if a >= 2 {
			m.SetMat(MatPlank)
			b.boxA(-.36, .36, .07, .16, .1, .05, .006, .3, b.wood, b.wood.Scale(1.15))
			for _, s := range []float64{-1, 1} {
				m.Torus(v3(-.36+s*.05*math.Cos(.3), .36+s*.05*math.Sin(.3)-.05, .07), v3(-math.Sin(.3), math.Cos(.3), 0), .045, .01, 10, 4, b.woodD)
			}
			m.SetMat(MatSkin)
			for i := 0; i < 3; i++ {
				dtBlobAt(m, v3(-.4+.04*float64(i), .36, .15+.01*float64(i%2)), .035, .03, .03, 8, hexc(0x8a6a62).Scale(.9+.06*float64(i)))
			}
			m.SetMat(MatFlat)
			b.line(v3(-.4, .33, .17), v3(-.34, .39, .17), v3(0, 0, 1), .004, hexc(0x2a1a14))
		}
		if a >= 3 {
			m.SetMat(MatPlank)
			fwbBeam(m, v3(-.42, -.42, .02), v3(-.42, -.42, .44), .025, .025, b.woodD)
			fwbBeam(m, v3(-.42, -.1, .02), v3(-.42, -.1, .44), .025, .025, b.woodD)
			fwbBeam(m, v3(-.42, -.44, .42), v3(-.42, -.08, .42), .028, .028, b.wood)
			for i := 0; i < 3; i++ {
				y := -.36 + .1*float64(i)
				m.SetMat(MatMetal)
				fwbClaw(m, []V3{v3(-.42, y, .41), v3(-.42, y, .34), v3(-.41, y, .31), v3(-.4, y, .33)}, .006, b.metal)
				m.SetMat(MatSkin)
				fwbPath(m, []V3{v3(-.41, y, .32), v3(-.41, y, .24), v3(-.41, y, .17)}, .025, .018, 1.3, 6, hexc(0x9a6a62).Scale(.9+.05*float64(i)))
			}
		}
	case BUniversity:
		pwcUdPave(b, .42, .47, 10)
		udGrave(b, -.4, .3, .09, .2, 0)
		udGrave(b, .3, -.4, .09, -.3, 2)
		if a >= 1 {
			udGrave(b, -.4, -.12, .09, .1, 1)
			udGrave(b, -.12, -.4, .09, -.1, 0)
		}
		if a >= 2 {
			for _, q := range [][2]float64{{.42, .42}, {-.42, .42}, {.42, -.42}, {-.42, -.42}} {
				b.tier(q[0]*.95, q[1]*.95, math.Pi/4, [][4]float64{{.02, .05, .05, .006}, {.26, .03, .03, .004}, {.3, .004, .004, .001}}, b.stoneD)
				fwbSkull(m, v3(q[0]*.95, q[1]*.95, .2), v3(q[0], q[1], 0).Norm(), .03, b.bone, b.glow)
			}
		}
		if a >= 3 {
			udClaws(b, -.36, .0, .07, .02, .3, .014, 4, 0, b.bone)
			b.crystalOrb(-.36, 0, .26, .03, .07)
		}
	case BCastle:
		pwcUdPave(b, .4, .47, 14)
		for i := 0; i < 5; i++ {
			fwbSkull(m, v3(.38+.02*float64(i%2), -.38+.04*float64(i), .04+.03*float64(i%2)), v3(1, .2, 0).Norm(), .03, b.bone, RGB{})
		}
		if a >= 1 {
			b.brazier(-.4, .2, .02, .04, b.glow)
			b.brazier(.2, -.4, .02, .04, b.glow)
		}
		if a >= 2 {
			udSpire(b, -.38, -.38, .02, .05, .44, true)
			udSpire(b, .38, .38, .02, .04, .34, false)
		}
		if a >= 3 {
			udClaws(b, 0, 0, .44, .02, .36, .018, 6, .3, b.bone)
		}
	case BAirbase:
		pwcUdPave(b, .4, .47, 12)
		m.SetMat(MatRock)
		for i := 0; i < 5; i++ {
			fwbClaw(m, []V3{v3(.36+.02*float64(i), .3, .025), v3(.4+.02*float64(i), .34, .05), v3(.44, .36-.02*float64(i), .025)}, .01, b.bone)
		}
		if a >= 1 {
			fwbCrystal(m, v3(.4, -.36, .02), .03, .12, hexc(0x8fc8f0))
			fwbCrystal(m, v3(.34, -.42, .02), .02, .08, hexc(0x8fc8f0))
		}
		if a >= 2 {
			udRibs(b, -.3, .3, .26, .12, .24, 4, .016)
		}
		if a >= 3 {
			udSpire(b, .4, .4, .02, .045, .4, true)
			for i := 0; i < 4; i++ {
				an := float64(i)*.5 - .3
				fwbCrystal(m, v3(-.4+math.Cos(an)*.04, -.3+math.Sin(an)*.06, .02), .02, .1+.03*float64(i%2), hexc(0xa8d8f8))
			}
		}
	}
}

func pwcLgSpikePost(b *fwbB, x, y, h float64) {
	m := b.m
	m.SetMat(MatMetal)
	b.poly(x, y, 5, 0, [][2]float64{{.02, .028}, {.05, .022}, {h, .016}}, b.stone.Scale(.85))
	m.SetMat(MatRock)
	fwbClaw(m, []V3{v3(x, y, h), v3(x+.01, y, h+.05), v3(x-.01, y, h+.09)}, .012, b.stoneD.Scale(1.4))
}

var sfWallAge = 3

func pwcStatue(m *Mesh, fn func(m *Mesh, c *SFCtx), at V3, h, yaw float64, stone RGB, mat Mat) {
	sub := NewMesh()
	c := &SFCtx{PC: stone, Main: stone, Sec: stone, Acc: stone, Metal: stone, Glow: stone, Dark: stone.Scale(.6)}
	fn(sub, c)
	lo, hi := meshBounds(sub)
	k := h / math.Max(hi.Z-lo.Z, 1e-6)
	cx, cy := (lo.X+hi.X)/2, (lo.Y+hi.Y)/2
	for _, p := range sub.Parts {
		for i := range p.F {
			f := &p.F[i]
			l := (f.C.R + f.C.G + f.C.B) / 3
			f.C = stone.Scale(.78 + .45*math.Min(1, l*1.4))
			f.M = mat
			f.Glow = false
			for j := range f.P {
				q := v3((f.P[j].X-cx)*k, (f.P[j].Y-cy)*k, (f.P[j].Z-lo.Z)*k)
				f.P[j] = rotZ(q, yaw).Add(at)
			}
		}
	}
	old := m.M
	m.Append(sub)
	m.Begin(1)
	m.SetMat(old)
}

func pwcFlutes(m *Mesh, x, y, z0, z1, r float64, n int, col RGB) {
	old := m.SetMat(MatFlat)
	for i := 0; i < n; i++ {
		a := (float64(i) + .5) / float64(n) * 2 * math.Pi
		d := v3(math.Cos(a), math.Sin(a), 0)
		m.Groove(v3(x, y, z0).Add(d.Mul(r)), v3(x, y, z1).Add(d.Mul(r)), d, r*.22, col)
	}
	m.SetMat(old)
}

func pwcArch(m *Mesh, a, b V3, rise, w float64, col RGB) {
	old := m.SetMat(MatCut)
	var pts []V3
	for i := 0; i <= 8; i++ {
		u := float64(i) / 8
		pts = append(pts, lerp3(a, b, u).Add(v3(0, 0, rise*math.Sin(u*math.Pi))))
	}
	m.TubePath(pts, w, w, 6, col)
	m.SetMat(MatFlat)
	for i := 1; i < 8; i += 2 {
		p := pts[i]
		m.Stud(p.Add(v3(0, 0, w)), v3(0, 0, 1), w*.6, w*.3, col.Scale(1.08))
	}
	m.SetMat(old)
}

func pwcAllyAltar(m *Mesh, P fwaBP) {
	z := .141
	m.SetMat(MatMarble)
	fwaBx(m, WorldFrame(), -.1, .1, -.1, .1, z, z+.02, .006, P.stoneL)
	fwaBx(m, WorldFrame(), -.088, .088, -.088, .088, z+.02, z+.09, .008, P.stoneL.Scale(.95))
	fwaBx(m, WorldFrame(), -.098, .098, -.098, .098, z+.09, z+.105, .005, P.stoneL)
	m.SetMat(MatMetal)
	fwaBx(m, WorldFrame(), .088, .091, -.05, .05, z+.035, z+.075, 0, P.trim)
	m.SetMat(MatFlat)
	for k := 0; k < 3; k++ {
		zz := z + .045 + .01*float64(k)
		m.Face(P.trim.Scale(.6), v3(.0915, -.04, zz), v3(.0915, .04, zz), v3(.0915, .04, zz+.004), v3(.0915, -.04, zz+.004))
	}
	pwcStatue(m, dtDemoSoldier, v3(0, 0, z+.105), .47, 0, hexc(0xc4c2b8), MatMarble)
}

func pwcAllyAltarAge(m *Mesh, P fwaBP) {
	age := P.age
	m.SetMat(MatFlat)
	for i := 0; i < 3; i++ {
		r := .44 - float64(i)*.07
		m.Lathe(0, 0, .036+float64(i)*.035+.024, .004, [][2]float64{{0, r * 1.002}, {1, r * 1.002}}, 24, P.stoneD, false)
	}
	for _, s := range []float64{-1, 1} {
		x, y := .36, s*.2
		m.SetMat(MatCut)
		m.Lathe(x, y, .036, .06, [][2]float64{{0, .02}, {.3, .03}, {1, .036}}, 10, P.stoneL, true)
		m.SetMat(MatFlat)
		for k := 0; k < 5; k++ {
			a := float64(k) / 5 * 2 * math.Pi
			m.GlowDot(ternRGB(k%2 == 0, hexc(0xd84060), hexc(0xf0d050)), v3(x+math.Cos(a)*.018, y+math.Sin(a)*.018, .102), .009)
		}
	}
	if age >= 1 {
		for _, y := range []float64{-.45, .27} {
			fwaFlag(m, P, .4, y, 0, .34)
		}
	}
	if age >= 2 {
		m.SetMat(MatMetal)
		for i := 0; i < 4; i++ {
			a0, a1 := math.Pi*.6+float64(i)/4*math.Pi*.8, math.Pi*.6+float64(i+1)/4*math.Pi*.8
			p, q := v3(math.Cos(a0)*.4, math.Sin(a0)*.4, .26), v3(math.Cos(a1)*.4, math.Sin(a1)*.4, .26)
			var pts []V3
			for k := 0; k <= 6; k++ {
				u := float64(k) / 6
				pts = append(pts, lerp3(p, q, u).Add(v3(0, 0, -.05*math.Sin(u*math.Pi))))
			}
			m.TubePath(pts, .004, .004, 4, P.trim)
		}
	}
	if age >= 3 {
		for _, s := range []float64{-1, 1} {
			f := Frame{v3(.3, s*.27, .1), v3(0, 1, 0).Mul(-s), v3(1, 0, 0), v3(0, 0, 1)}
			m.SetMat(MatMetal)
			sh := [][2]float64{{-1, 1}, {1, 1}, {1, .1}, {0, -1}, {-1, .1}}
			fwaEmblem(m, P.trim, f.P(0, .002, .06), f.X, f.Z, .05, sh)
			m.SetMat(MatFlat)
			fwaEmblem(m, P.team, f.P(0, .004, .062), f.X, f.Z, .04, sh)
			dwcaOBrazier(m, P, -.3, s*.3, .036, .07, hexc(0xffd070))
		}
	}
}

func pwcAllyWallTower(m *Mesh, P fwaBP, h float64, age int) {
	if age >= 1 {
		m.SetMat(MatFlat)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/8
			d := v3(math.Cos(a), math.Sin(a), 0)
			t := v3(-d.Y, d.X, 0)
			p := v3(.5, .5, h*.6).Add(d.Mul(.164))
			m.Face(P.dark, p.Add(t.Mul(-.008)), p.Add(t.Mul(.008)), p.Add(t.Mul(.008)).Add(v3(0, 0, .09)), p.Add(t.Mul(-.008)).Add(v3(0, 0, .09)))
		}
	}
	if age >= 2 {
		m.SetMat(MatSlate)
		m.Lathe(.5, .5, h+.1, .3, [][2]float64{{0, .21}, {.12, .17}, {1, 0}}, 8, P.roof, false)
		m.SetMat(MatFlat)
		for k := 1; k <= 3; k++ {
			t := float64(k) / 4
			m.Lathe(.5, .5, h+.1+.3*t*.9, .006, [][2]float64{{0, .17 * (1 - t) * 1.05}, {1, .17 * (1 - t) * 1.03}}, 8, P.roofD, false)
		}
	}
	if age >= 3 {
		fwaFlag(m, P, .5, .5, h+.38, .18)
		m.SetMat(MatMetal)
		m.Lathe(.5, .5, h*.35, .025, [][2]float64{{0, .164}, {1, .164}}, 8, P.trim, false)
	}
}

func pwcAllyWallSeg(m *Mesh, P fwaBP, g Frame, l, h float64, age int) {
	if age >= 2 {
		f := Frame{g.P(l*.62, -.113, 0), g.X.Mul(-1), g.Y.Mul(-1), g.Z}
		fwaBanner(m, P, f, 0, h-.06, .07, .2)
		f2 := Frame{g.P(l*.62, .113, 0), g.X, g.Y, g.Z}
		fwaBanner(m, P, f2, 0, h-.06, .07, .2)
	}
	if age >= 3 {
		for _, s := range []float64{-1, 1} {
			p := g.P(l*.3, s*.12, h*.62)
			m.SetMat(MatMetal)
			m.Tube(p, p.Add(g.Y.Mul(s*.04)), .005, 4, P.iron)
			m.BevelBox(Frame{p.Add(g.Y.Mul(s * .05)), g.X, g.Y, g.Z}, .012, .012, .018, .003, P.iron, P.iron)
			m.SetMat(MatFlat)
			m.GlowDot(P.glow, p.Add(g.Y.Mul(s*.05)), .012)
		}
	}
}

func pwcOrcWallPost(m *Mesh, P fwaBP, h float64, age int) {
	if age >= 1 {
		m.SetMat(MatCloth)
		m.Lathe(.5, .5, h*.38, .08, [][2]float64{{0, .153}, {1, .151}}, 6, P.hide, false)
		m.SetMat(MatFlat)
		fwaStitch(m, v3(.653, .5, h*.39), v3(.653, .5, h*.38+.075), v3(1, 0, 0), 4, hexc(0x3a1a12))
	}
	if age >= 2 {
		for _, s := range []float64{-1, 1} {
			fwaSpike(m, v3(.6, .5+s*.06, h*.62), v3(.78, .5+s*.13, h*.86), v3(0, 0, -.04), .02, P.bone)
		}
	}
	if age >= 3 {
		fwaTorch(m, P, .5, .5, h+.18, .12)
	}
}

func pwcOrcWallSeg(m *Mesh, P fwaBP, g Frame, l, h float64, age int) {
	if age >= 2 {
		for _, s := range []float64{-1, 1} {
			p := g.P(l*.4, s*.085, h*.62)
			nrm := g.Y.Mul(s)
			m.SetMat(MatCloth)
			m.LatheAxis(p, nrm, .012, [][2]float64{{0, .05}, {1, .04}}, 10, P.hide, true)
			m.SetMat(MatMetal)
			m.Torus(p.Add(nrm.Mul(.008)), nrm, .046, .005, 10, 3, P.iron)
			m.SetMat(MatFlat)
			fwaEmblem(m, P.red, p.Add(nrm.Mul(.013)), g.X, g.Z, .03, fwaHordeSym)
		}
	}
	if age >= 3 {
		p := g.P(l*.85, 0, h+.1)
		fwaOSkull(m, P, p, Frame{v3(0, 0, 0), g.Y, g.X, g.Z}, .03)
	}
}

func pwcOrcGateTower(m *Mesh, P fwaBP, x, h float64, age int) {
	if age >= 1 {
		m.SetMat(MatCloth)
		for i := 0; i < 5; i++ {
			a := v3(x-.3, .5-.3+.15*float64(i), h+.05)
			m.Face(ternRGB(i%2 == 0, P.red, P.hide), a, a.Add(v3(0, .1, 0)), a.Add(v3(0, .05, -.08)))
		}
	}
	if age >= 3 {
		for _, s := range []float64{-1, 1} {
			fwaSpike(m, v3(x+s*.2, .3, h), v3(x+s*.36, .2, h+.3), v3(0, -.05, 0), .035, P.bone)
		}
	}
}

func pwcAllyGateTower(m *Mesh, P fwaBP, x, h float64, age int) {
	if age >= 2 {
		f := Frame{v3(x, .5-.37, 0), v3(1, 0, 0), v3(0, -1, 0), v3(0, 0, 1)}
		sh := [][2]float64{{-1, 1}, {1, 1}, {1, .1}, {0, -1}, {-1, .1}}
		m.SetMat(MatMetal)
		fwaEmblem(m, P.trim, f.P(0, .004, h*.72), f.X, f.Z, .08, sh)
		m.SetMat(MatFlat)
		fwaEmblem(m, P.team, f.P(0, .007, h*.72), f.X, f.Z, .065, sh)
	}
	if age >= 3 {
		m.SetMat(MatMetal)
		m.Lathe(x, .5, h*.45, .03, [][2]float64{{0, .362}, {1, .362}}, 4, P.trim, false)
	}
}

func pwcAllyGateBridge(m *Mesh, P fwaBP, a0, a1, h float64, age int) {
	mid := (a0 + a1) / 2
	if age >= 2 {
		for _, s := range []float64{-1, 1} {
			for _, u := range []float64{-.3, .3} {
				f := Frame{v3(mid+u, .5+s*.16, 0), v3(s, 0, 0), v3(0, s, 0), v3(0, 0, 1)}
				m.SetMat(MatPlank)
				fwaEmblem(m, P.wood, f.P(0, .006, h-.17), f.X, f.Z, .045, [][2]float64{{-1, 1}, {1, 1}, {1, .1}, {0, -1}, {-1, .1}})
				m.SetMat(MatFlat)
				fwaEmblem(m, P.team, f.P(0, .009, h-.17), f.X, f.Z, .033, [][2]float64{{-1, 1}, {1, 1}, {1, .1}, {0, -1}, {-1, .1}})
			}
		}
	}
	if age >= 3 {
		for _, s := range []float64{-1, 1} {
			m.SetMat(MatMetal)
			m.BevelBox(WorldFrame().At(mid, .5+s*.16, h-.33), .04, .012, .04, .006, P.trim, P.trim)
			for _, u := range []float64{-.5, .5} {
				p := v3(mid+u, .5+s*.2, h*.45)
				m.Tube(p.Add(v3(0, -s*.04, 0)), p, .005, 4, P.iron)
				m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z-.02), .014, .014, .022, .004, P.iron, P.iron)
				m.SetMat(MatFlat)
				m.GlowDot(P.glow, p.Add(v3(0, 0, -.02)), .014)
				m.SetMat(MatMetal)
			}
		}
	}
}

func pwcSmallKind(k BKind) bool {
	switch k {
	case BTower, BDefInf, BDefVeh, BDefAir, BShieldGen, BPowerGen, BCastle, BMonastery, BUniversity, BSpecB, BTech, BHouse:
		return true
	}
	return false
}

func pwcSmallDeco(b *fwbB) {
	m := b.m
	old := m.SetMat(MatCut)
	r := .44
	b.poly(0, 0, 16, 0, [][2]float64{{.02, r}, {.03, r - .005}}, b.stoneD.Scale(1.05))
	m.SetMat(MatFlat)
	for i := 0; i < 16; i++ {
		an := float64(i) / 16 * 2 * math.Pi
		b.line(v3(math.Cos(an)*.2, math.Sin(an)*.2, .031), v3(math.Cos(an)*(r-.01), math.Sin(an)*(r-.01), .031), v3(0, 0, 1), .004, b.stoneD.Scale(.6))
	}
	m.Lathe(0, 0, .031, .001, [][2]float64{{0, .3}, {1, .3}}, 16, b.stoneD.Scale(.6), false)
	n := 2 + 2*b.age
	lgNew := b.fac == 2 && b.k != BShieldGen && b.k != BPowerGen
	if lgNew {
		n = 2 + b.age
	}
	for i := 0; i < n; i++ {
		an := (float64(i)+.5)/float64(n)*2*math.Pi + math.Pi/4
		x, y := math.Cos(an)*.4, math.Sin(an)*.4
		switch b.fac {
		case 0:
			if i%2 == 0 {
				m.SetMat(MatPlank)
				fwbRod(m, v3(x, y, .03), v3(x, y, .2), .008, .006, 5, b.wood)
				fwbSkull(m, v3(x, y, .22), v3(math.Cos(an), math.Sin(an), 0), .045, b.bone, b.glow)
			} else {
				b.brazier(x, y, .03, .04, b.glow)
			}
		case 1:
			if i%2 == 0 {
				m.SetMat(MatBark)
				fwbPath(m, []V3{v3(x, y, .03), v3(x, y, .14), v3(x-math.Cos(an)*.04, y-math.Sin(an)*.04, .22)}, .009, .006, 1, 5, b.wood)
				m.SetMat(MatFlat)
				m.GlowDot(hexc(0xb8d8ff), v3(x-math.Cos(an)*.05, y-math.Sin(an)*.05, .21), .018)
			} else {
				m.SetMat(MatLeaf)
				for k := 0; k < 5; k++ {
					a2 := float64(k) * 1.25
					p := v3(x+math.Cos(a2)*.02, y+math.Sin(a2)*.02, .035)
					m.Face(b.leaf.Scale(.85+.05*float64(k%3)), p, p.Add(v3(math.Cos(a2)*.05, math.Sin(a2)*.05, .03)), p.Add(v3(math.Cos(a2+.6)*.03, math.Sin(a2+.6)*.03, .07)))
				}
			}
		default:
			if i%2 == 0 && (b.age < 3 || !lgNew) {
				fwbCrystal(m, v3(x, y, .03), .025, .12, b.glow)
			} else {
				m.SetMat(MatMetal)
				fwbClaw(m, []V3{v3(x, y, .03), v3(x+math.Cos(an)*.02, y+math.Sin(an)*.02, .12), v3(x-math.Cos(an)*.01, y-math.Sin(an)*.01, .2)}, .014, b.metal)
			}
		}
	}
	if b.age >= 2 {
		b.banner(fwbWF(.42, -.2, 0, 0), 0, .2, .05, .12)
	}
	if b.age >= 3 && !lgNew {
		m.SetMat(MatFlat)
		for i := 0; i < 12; i++ {
			an := float64(i) / 12 * 2 * math.Pi
			m.GlowDot(b.glow, v3(math.Cos(an)*.34, math.Sin(an)*.34, .033), .009)
		}
	}
	m.SetMat(old)
}

func pwcFwbPostAge(b *fwbB, fac int, x, y, h, k float64) {
	m := b.m
	old := m.M
	if b.age >= 2 {
		switch fac {
		case 0:
			b.brazier(x+.17*k, y-.08*k, 0, .07*k, b.glow)
		case 1:
			neLantern(b, v3(x-.02*k, y-.13*k, h*.45), .07*k)
		default:
			fwbCrystal(m, v3(x+.16*k, y-.1*k, 0), .03*k, .16*k, b.glow)
		}
	}
	if b.age >= 3 {
		m.SetMat(MatFlat)
		for i := 0; i < 10; i++ {
			an := float64(i) / 10 * 2 * math.Pi
			m.GlowDot(b.glow, v3(x+math.Cos(an)*.155*k, y+math.Sin(an)*.155*k, h*.35), .01*k)
		}
		switch fac {
		case 0:
			for _, s := range []float64{-1, 1} {
				fwbSkull(m, v3(x+.08*k, y+s*.1*k, h*.92), v3(1, s*.5, 0), .06*k, b.bone, b.glow)
			}
		case 1:
			m.SetMat(MatLeaf)
			for i := 0; i < 8; i++ {
				an := float64(i) * .9
				p := v3(x+math.Cos(an)*.12*k, y+math.Sin(an)*.12*k, h*(.2+.08*float64(i)))
				m.Face(b.leaf.Scale(.85+.05*float64(i%3)), p, p.Add(v3(math.Cos(an)*.05*k, math.Sin(an)*.05*k, .03*k)), p.Add(v3(math.Cos(an+.8)*.04*k, math.Sin(an+.8)*.04*k, .06*k)))
			}
		default:
			for i := 0; i < 6; i++ {
				an := float64(i) / 6 * 2 * math.Pi
				lgSpikes(m, v3(x+math.Cos(an)*.13*k, y+math.Sin(an)*.13*k, h*.85), v3(0, 0, 0), v3(math.Cos(an), math.Sin(an), .3).Norm(), 1, .08*k, .018*k, b.dark.Scale(1.6))
			}
		}
	}
	m.SetMat(old)
}
