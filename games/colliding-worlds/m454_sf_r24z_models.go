package main

import "math"

func r24zVeins(m *Mesh, s *DtSurf, a0, a1, t0, t1 float64, n, seed int, col RGB) {
	for k := 0; k < n; k++ {
		a := a0 + (a1-a0)*(float64(k)+0.5)/float64(n)
		w := 0.5 + dtHash(seed, k)
		var path []V3
		for i := 0; i <= 7; i++ {
			u := float64(i) / 7
			t := t0 + (t1-t0)*u
			path = append(path, s.P(t, a+0.11*math.Sin(u*7*w+float64(k)*2.1+float64(seed)), 0.006))
		}
		dtRodK(m, path, [][2]float64{{0, 0.016}, {0.6, 0.011}, {1, 0.004}}, 5, 9, col)

		b := s.P(t0+(t1-t0)*0.45, a+0.11*math.Sin(0.45*7*w+float64(k)*2.1+float64(seed)), 0.006)
		e := s.P(t0+(t1-t0)*0.72, a+0.3*(dtHash(k, seed)-0.5)*2, 0.006)
		dtRodK(m, []V3{b, lerp3(b, e, 0.5), e}, [][2]float64{{0, 0.009}, {1, 0.003}}, 4, 5, col)
	}
}

func r24zCocoonGround(m *Mesh, c *SFCtx, ph float64) {
	m.ZBuf = true
	p := xzgPalK(c, 0)
	pu := math.Sin(ph * 2 * math.Pi)
	qs := 1 + 0.045*pu

	m.dtBegin(0, DtOrganic)
	m.SetMat(p.FM)
	dtBlobAt(m, v3(0, 0, 0.012), 0.5, 0.47, 0.03, 16, p.Chitin.Mix(p.Flesh, 0.4))
	for k := 0; k < 7; k++ {
		a := float64(k)/7*2*math.Pi + 0.25
		l := 0.5 + 0.1*dtHash(k, 3)
		ca, sa := math.Cos(a), math.Sin(a)
		dtRodK(m, []V3{v3(ca*0.3, sa*0.3, 0.26), v3(ca*0.43, sa*0.43, 0.09), v3(ca*l, sa*l, 0.012)},
			[][2]float64{{0, 0.055}, {0.5, 0.04}, {1, 0.012}}, 7, 7, p.Flesh.Scale(0.78))
	}

	m.dtBegin(1, DtOrganic)
	m.SetMat(p.FM)
	body := dtLoft(m, []V3{v3(0, 0, 0.02), v3(0.02, 0, 0.5), v3(-0.015, 0, 0.97)}, v3(1, 0, 0), []DtK{
		{T: 0, W: 0.27, F: 0.27, B: 0.27}, {T: 0.14, W: 0.4, F: 0.4, B: 0.39}, {T: 0.36, W: 0.45 * qs, F: 0.46 * qs, B: 0.43 * qs, Sq: 0.08},
		{T: 0.56, W: 0.42 * qs, F: 0.43 * qs, B: 0.41 * qs}, {T: 0.76, W: 0.31, F: 0.32, B: 0.3}, {T: 0.9, W: 0.18, F: 0.18, B: 0.18}, {T: 1, W: 0.05, F: 0.05, B: 0.05},
	}, 20, 18, p.Flesh)

	sac := p.Mem.Mix(hexc(0xffc0a0), 0.3).Scale(1.08 + 0.14*pu)
	glow := p.Eye.Mix(hexc(0xffe0a0), 0.3)
	for k := 0; k < 4; k++ {
		a := float64(k)*math.Pi/2 + math.Pi/4
		m.dtBegin(2, DtOrganic)
		m.SetMat(MatSkin)
		dtShell(m, body, 0.2, 0.7, a-0.5, a+0.5, 7, 5, 0.004, 0.014*qs, 0, sac, sac)
		m.GlowDot(glow, body.P(0.42, a-0.12, 0.03), 0.045+0.014*pu)
		m.GlowDot(glow.Scale(0.9), body.P(0.56, a+0.18, 0.03), 0.03+0.01*pu)
		m.dtBegin(4, DtOrganic)
		m.SetMat(p.FM)
		r24zVeins(m, body, a-0.42, a+0.42, 0.16, 0.74, 3, k, p.Flesh.Scale(0.5))
	}

	m.dtBegin(3, DtArmor)
	m.SetMat(p.CM)
	for k := 0; k < 4; k++ {
		a := float64(k) * math.Pi / 2
		dtShell(m, body, 0.05, 0.86, a-0.22, a+0.22, 9, 3, 0.012, 0.034, 0.45, p.Shell, p.Bone.Scale(0.78))
		for i := 0; i < 4; i++ {
			t := 0.2 + 0.17*float64(i)
			q := body.P(t, a, 0.045)
			n := body.N(t, a)
			dtBlobAt(m, q, 0.035, 0.035, 0.03, 8, p.Chitin.Mix(p.Shell, 0.6))
			if i%2 == 1 {
				dtTaper(m, q, q.Add(n.Mul(0.1)).Add(v3(0, 0, 0.05)), v3(0, 0, 0.012), 0.022, 0.003, 5, p.Bone)
			}
		}
	}
	dtShell(m, body, 0.8, 0.985, 0, 2*math.Pi, 3, 14, 0.012, 0.03, 0.4, p.Chitin.Mix(p.Shell, 0.5), p.Bone.Scale(0.85))
	for k := 0; k < 6; k++ {
		a := float64(k)/6*2*math.Pi + 0.3
		q := body.P(0.86, a, 0.03)
		dtTaper(m, q, q.Add(body.N(0.86, a).Mul(0.1)).Add(v3(0, 0, 0.13)), v3(0, 0, -0.02), 0.026, 0.003, 6, p.Bone)
	}
	dtTaper(m, v3(-0.015, 0, 0.95), v3(0.01, 0, 1.0), V3{}, 0.03, 0.004, 6, p.Bone)
}

func r24zCocoonAir(m *Mesh, c *SFCtx, ph float64) {
	m.ZBuf = true
	p := xzgPalK(c, 0)
	pu := math.Sin(ph * 2 * math.Pi)
	qs := 1 + 0.045*pu

	m.dtBegin(1, DtOrganic)
	m.SetMat(p.FM)
	body := dtLoft(m, []V3{v3(-0.07, 0, -0.54), v3(0.05, 0, -0.08), v3(-0.01, 0, 0.5)}, v3(1, 0, 0), []DtK{
		{T: 0, W: 0.03, F: 0.03, B: 0.03}, {T: 0.14, W: 0.13, F: 0.14, B: 0.12}, {T: 0.38, W: 0.27 * qs, F: 0.3 * qs, B: 0.25 * qs},
		{T: 0.64, W: 0.33 * qs, F: 0.35 * qs, B: 0.3 * qs, Sq: 0.1}, {T: 0.84, W: 0.27, F: 0.27, B: 0.26}, {T: 0.95, W: 0.16, F: 0.16, B: 0.16}, {T: 1, W: 0.06, F: 0.06, B: 0.06},
	}, 20, 18, p.Flesh)

	sac := p.Mem.Mix(hexc(0xffc0a0), 0.3).Scale(1.08 + 0.14*pu)
	glow := p.Eye.Mix(hexc(0xffe0a0), 0.3)
	m.dtBegin(2, DtOrganic)
	m.SetMat(MatSkin)
	dtShell(m, body, 0.3, 0.8, DtFront-0.55, DtFront+0.55, 8, 6, 0.004, 0.014*qs, 0, sac, sac)
	m.GlowDot(glow, body.P(0.6, DtFront-0.15, 0.03), 0.05+0.015*pu)
	m.GlowDot(glow.Scale(0.9), body.P(0.44, DtFront+0.2, 0.03), 0.035+0.01*pu)
	m.dtBegin(4, DtOrganic)
	m.SetMat(p.FM)
	r24zVeins(m, body, DtFront-0.5, DtFront+0.5, 0.26, 0.84, 4, 5, p.Flesh.Scale(0.5))

	for _, a := range []float64{DtLeft, DtRight} {
		m.dtBegin(2, DtOrganic)
		m.SetMat(p.FM)
		dtShell(m, body, 0.2, 0.9, a-0.5, a+0.5, 8, 5, 0.022, 0.02, 0.5, p.Mem.Scale(0.9), p.Bone.Scale(0.8))
		m.dtBegin(3, DtArmor)
		m.SetMat(MatPaint)
		for i := -1; i <= 1; i++ {
			var path []V3
			for j := 0; j <= 6; j++ {
				u := float64(j) / 6
				path = append(path, body.P(0.88-0.66*u, a+float64(i)*0.36*(0.35+0.65*u), 0.05))
			}
			dtRodK(m, path, [][2]float64{{0, 0.022}, {1, 0.007}}, 5, 8, p.Bone.Scale(0.86))
		}
	}

	m.dtBegin(3, DtArmor)
	m.SetMat(p.CM)
	for i := 0; i < 5; i++ {
		t0 := 0.2 + 0.145*float64(i)
		dtShell(m, body, t0, t0+0.17, DtBack-0.5, DtBack+0.5, 2, 5, 0.03+0.006*float64(i), 0.032, 0.45, p.Shell, p.Bone.Scale(0.78))
		q := body.P(t0+0.13, DtBack, 0.06)
		dtTaper(m, q, q.Add(body.N(t0+0.13, DtBack).Mul(0.14)).Add(v3(0, 0, 0.07)), v3(0, 0, 0.02), 0.03, 0.004, 6, p.Bone)
	}

	dtShell(m, body, 0.86, 0.99, 0, 2*math.Pi, 2, 14, 0.012, 0.03, 0.4, p.Chitin.Mix(p.Shell, 0.5), p.Bone.Scale(0.85))
	for k := 0; k < 4; k++ {
		a := float64(k)*math.Pi/2 + math.Pi/4
		q := body.P(0.9, a, 0.03)
		n := body.N(0.9, a)
		dtTaper(m, q, q.Add(n.Mul(0.13)).Add(v3(0, 0, 0.1)), n.Mul(0.04), 0.03, 0.004, 6, p.Bone)
	}

	m.dtBegin(0, DtOrganic)
	m.SetMat(p.FM)
	for k := 0; k < 5; k++ {
		a := float64(k)/5*2*math.Pi + 0.4
		b := body.P(0.16, a, -0.01)
		s := math.Sin(ph*2*math.Pi+float64(k)*1.3) * 0.045
		l := 0.2 + 0.07*float64(k%3)
		dtRodK(m, []V3{b, b.Add(v3(math.Cos(a)*0.05+s*0.5, math.Sin(a)*0.05, -l*0.5)), b.Add(v3(math.Cos(a)*0.03+s, math.Sin(a)*0.03-s*0.4, -l))},
			[][2]float64{{0, 0.032}, {0.5, 0.02}, {1, 0.006}}, 6, 8, p.Flesh.Scale(0.82))
	}
}
