package main

import "math"

var sfSpireX = map[int]func(m *Mesh, w, H float64, v, fp int, body, lit, dk RGB){}

func sfSpireMesh(p *Planet, fp, hb, v int) *Mesh {
	m := NewMesh()
	if p == nil {
		return m
	}
	H := spireHs[hb]
	w := float64(fp)*0.5 - 0.07
	body, lit := p.Tower, p.Lights
	if body == (RGB{}) {
		body = hexc(0x5a5e66)
	}
	if lit == (RGB{}) {
		lit = hexc(0xffc070)
	}
	dk := body.Mix(p.Water[1], 0.6)
	if f := sfSpireX[p.Spire]; f != nil {
		f(m, w, H, v, fp, body, lit, dk)
		xteSpireHD(m, p, fp, false)
		return m
	}
	switch p.Spire {
	case spGothic:
		spGothicMesh(m, w, H, v, fp, body, lit, dk)
	case spSleek:
		spSleekMesh(m, w, H, v, fp, body, lit, dk)
	case spDark:
		spDarkMesh(m, w, H, v, fp, body, lit, dk)
	case spRuin:
		spRuinMesh(m, w, H, v, fp, body, lit, dk)
	default:
		spBlockMesh(m, w, H, v, fp, body, lit, dk)
	}
	xteSpireHD(m, p, fp, p.Spire != spRuin)
	return m
}

func spFootBox(m *Mesh, x0, y0, x1, y1 float64, dk RGB) {
	m.SetMat(MatFlat)
	m.Begin(3).NoShad = true
	e := 0.01
	for i, z := range [][2]float64{{0, 0.16}, {0.16, 0.4}} {
		c := dk.Scale(0.3 + 0.35*float64(i))
		m.Glow(c, v3(x1+e, y0, z[0]), v3(x1+e, y1+e, z[0]), v3(x1+e, y1+e, z[1]), v3(x1+e, y0, z[1]))
		m.Glow(c, v3(x0, y1+e, z[0]), v3(x1+e, y1+e, z[0]), v3(x1+e, y1+e, z[1]), v3(x0, y1+e, z[1]))
	}
}

func spFootRound(m *Mesh, cx, cy, r0, r1 float64, n int, dk RGB) {
	m.SetMat(MatFlat)
	m.Begin(3).NoShad = true
	rm := r0 + (r1-r0)*0.4
	m.Lathe(cx, cy, 0, 0.16, [][2]float64{{0, r0 + 0.01}, {1, rm + 0.01}}, n, dk.Scale(0.3), false)
	m.Lathe(cx, cy, 0.16, 0.24, [][2]float64{{0, rm + 0.01}, {1, r1 + 0.01}}, n, dk.Scale(0.65), false)
	for i := range m.cur.F {
		m.cur.F[i].Glow = true
	}
}

func spBands(m *Mesh, layer int, x0, y0, x1, y1, z0, z1, step, th float64, c RGB, seed int) {
	m.SetMat(MatFlat)
	m.Begin(layer)
	e := 0.006
	k := 0
	for z := z0 + step*0.6; z+th < z1-0.02; z += step {
		cc := c.Scale(0.7 + 0.4*fxHash(k, seed, 3))
		k++
		f := m.Glow
		if fxHash(k, seed, 5) < 0.18 {
			f, cc = m.Face, cc.Scale(0.35)
		}
		f(cc, v3(x1+e, y0+0.03, z), v3(x1+e, y1-0.03, z), v3(x1+e, y1-0.03, z+th), v3(x1+e, y0+0.03, z+th))
		f(cc, v3(x0+0.03, y1+e, z), v3(x1-0.03, y1+e, z), v3(x1-0.03, y1+e, z+th), v3(x0+0.03, y1+e, z+th))
	}
}

func spDots(m *Mesh, layer int, x0, y0, x1, y1, z0, z1, gap float64, lit RGB, prob float64, seed int) {
	m.SetMat(MatFlat)
	m.Begin(layer)
	e := 0.006
	s := gap * 0.34
	for zi, z := 0, z0+gap*0.7; z+s*1.6 < z1-0.03; zi, z = zi+1, z+gap {
		for i, t := 0, x0+gap*0.7; t+s < x1-0.05; i, t = i+1, t+gap {
			if fxHash(i, zi, seed) < prob {
				m.Glow(lit.Scale(0.7+0.4*fxHash(i, zi, seed+1)), v3(t, y1+e, z), v3(t+s, y1+e, z), v3(t+s, y1+e, z+s*1.6), v3(t, y1+e, z+s*1.6))
			}
		}
		for i, t := 0, y0+gap*0.7; t+s < y1-0.05; i, t = i+1, t+gap {
			if fxHash(i, zi, seed+7) < prob {
				m.Glow(lit.Scale(0.6+0.35*fxHash(i, zi, seed+8)), v3(x1+e, t, z), v3(x1+e, t+s, z), v3(x1+e, t+s, z+s*1.6), v3(x1+e, t, z+s*1.6))
			}
		}
	}
}

func spRings(m *Mesh, layer int, r func(z float64) float64, z0, z1, step, th float64, n int, c RGB) {
	m.SetMat(MatFlat)
	m.Begin(layer)
	for z := z0 + step*0.6; z+th < z1-0.02; z += step {
		k := len(m.cur.F)
		m.Lathe(0, 0, z, th, [][2]float64{{0, r(z) + 0.008}, {1, r(z+th) + 0.008}}, n, c, false)
		for i := k; i < len(m.cur.F); i++ {
			m.cur.F[i].Glow = true
		}
	}
}

func spGothicMesh(m *Mesh, w, H float64, v, fp int, body, lit, dk RGB) {
	trim := body.Scale(1.35)
	gap := 0.13
	if v == 1 && H < 2.2*w {
		v = 0
	}
	switch v {
	case 1:
		prof := [][2]float64{{0, 1}, {0.3, 0.86}, {0.31, 0.72}, {0.58, 0.62}, {0.59, 0.48}, {0.84, 0.36}, {0.85, 0.22}, {1, 0.01}}
		rad := func(z float64) float64 {
			f := z / H
			for i := 1; i < len(prof); i++ {
				if f <= prof[i][0] {
					a, b := prof[i-1], prof[i]
					return w * (a[1] + (b[1]-a[1])*(f-a[0])/math.Max(1e-6, b[0]-a[0]))
				}
			}
			return 0
		}
		sc := make([][2]float64, len(prof))
		for i, q := range prof {
			sc[i] = [2]float64{q[0], q[1] * w}
		}
		m.SetMat(MatPanel)
		m.Begin(1)
		m.Lathe(0, 0, 0, H, sc, 12, body, true)
		spFootRound(m, 0, 0, w, rad(0.4), 12, dk)
		for _, f := range []float64{0.12, 0.2, 0.4, 0.48, 0.66, 0.74} {
			spRings(m, 5, rad, H*f, H*f+0.07, 1, 0.03, 12, lit.Scale(0.85))
		}
		m.SetMat(MatMetal)
		m.Begin(7)
		for i := 0; i < 2; i++ {
			a := 0.6 + float64(i)*1.9
			b := v3(math.Cos(a)*w*0.42, math.Sin(a)*w*0.42, H*0.55)
			m.Rod(b, b.Add(v3(0, 0, H*0.32)), 0.035*float64(fp), 0.03*float64(fp), 7, body.Scale(0.7))
		}
	case 2:
		y0, y1 := -w*0.72, w*0.72
		hb := H * 0.5
		m.SetMat(MatPanel)
		m.Begin(1)
		m.Box(-w, y0, 0, w, y1, hb, body, trim)
		m.GableX(-w, y0, w, y1, hb, w*0.55, 0.02, body.Scale(0.8), body)
		spFootBox(m, -w, y0, w, y1, dk)
		spDots(m, 5, -w, y0, w, y1, 0.32, hb, gap, lit, 0.35, fp*3+1)
		m.Glow(lit, v3(-w*0.2, y1+0.008, hb*0.6), v3(w*0.2, y1+0.008, hb*0.6), v3(w*0.2, y1+0.008, hb*0.85), v3(-w*0.2, y1+0.008, hb*0.85))
		tw := w * 0.42
		m.SetMat(MatPanel)
		m.Begin(11)
		m.Box(w-2*tw, y1-2*tw, 0, w, y1, H*0.8, body, trim)
		m.Pyramid(w-2*tw, y1-2*tw, w, y1, H*0.8, H*0.22, body.Scale(0.75))
		spFootBox(m, w-2*tw, y1-2*tw, w, y1, dk)
		m.cur.Layer = 13
		spDots(m, 15, w-2*tw, y1-2*tw, w, y1, hb, H*0.8, gap, lit, 0.4, fp*3+2)
	default:
		tiers := 3
		if H > 3 {
			tiers = 4
		}
		z := 0.0
		th := H * 0.78 / float64(tiers)
		bw := 0.06 * math.Sqrt(float64(fp))
		var wt float64
		for t := 0; t < tiers; t++ {
			wt = w * (1 - 0.17*float64(t))
			L := 10 * t
			m.SetMat(MatPanel)
			m.Begin(L + 1)
			m.Box(-wt, -wt, z, wt, wt, z+th, body.Scale(1-0.05*float64(t)), trim)
			for _, c := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}} {
				x, y := c[0]*(wt-bw*0.5), c[1]*(wt-bw*0.5)
				m.Box(x-bw, y-bw, z, x+bw, y+bw, z+th+0.06, trim.Scale(0.85), trim)
			}
			if t == 0 {
				spFootBox(m, -wt, -wt, wt, wt, dk)
			}
			spDots(m, L+5, -wt, -wt, wt, wt, z+0.08, z+th, gap, lit, 0.32, fp*5+t)
			m.SetMat(MatPanel)
			m.Begin(L + 7)
			x := wt - bw*0.5
			m.Box(x-bw, x-bw, z, x+bw, x+bw, z+th+0.06, trim.Scale(0.85), trim)
			for _, c := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
				x, y := c[0]*(wt-bw*0.5), c[1]*(wt-bw*0.5)
				m.Pyramid(x-bw, y-bw, x+bw, y+bw, z+th+0.06, bw*3, trim.Scale(0.9))
			}
			z += th
		}
		m.SetMat(MatPanel)
		m.Begin(10*tiers + 1)
		m.Pyramid(-wt*0.8, -wt*0.8, wt*0.8, wt*0.8, z, H-z+0.25, body.Scale(0.7))
		m.Begin(10*tiers + 5)
		m.GlowDot(lit, v3(0, 0, H*0.96), 0.03)
	}
}

func spSleekMesh(m *Mesh, w, H float64, v, fp int, body, lit, dk RGB) {
	glass := body
	top := body.Scale(1.25)
	band := lit.Mix(hexc(0xffffff), 0.25)
	step := 0.17
	ant := 0.28 * math.Sqrt(float64(fp))
	switch v {
	case 1:
		r := w * 0.98
		m.SetMat(MatGlass)
		m.Begin(1)
		m.Prism(0, 0, 0, H*0.8, r, 8, glass)
		spFootRound(m, 0, 0, r, r, 8, dk)
		spRings(m, 5, func(float64) float64 { return r }, 0.3, H*0.8, step, 0.03, 8, band)
		m.SetMat(MatPanel)
		m.Begin(11)
		m.Frustum(0, 0, H*0.8, H*0.15, r, r*0.45, 8, top)
		m.SetMat(MatMetal)
		m.Begin(17)
		m.Rod(v3(0, 0, H*0.95), v3(0, 0, H+ant), 0.025, 0.01, 5, hexc(0xb0b8c0))
		m.GlowDot(hexc(0xff4030), v3(0, 0, H+ant), 0.035)
	case 2:
		m.SetMat(MatGlass)
		m.Begin(1)
		m.Box(-w, -w, 0, w*0.05, w, H, glass, top)
		spFootBox(m, -w, -w, w*0.05, w, dk)
		spBands(m, 5, -w, -w, w*0.05, w, 0.3, H, step, 0.035, band, fp*11+1)
		m.SetMat(MatGlass)
		m.Begin(11)
		m.Box(w*0.2, -w, 0, w, w*0.55, H*0.72, glass.Scale(0.9), top)
		spFootBox(m, w*0.2, -w, w, w*0.55, dk)
		m.cur.Layer = 13
		spBands(m, 15, w*0.2, -w, w, w*0.55, 0.3, H*0.72, step, 0.035, band, fp*11+2)
		m.SetMat(MatPanel)
		m.Begin(9)
		m.Box(w*0.04, -w*0.5, H*0.45, w*0.22, w*0.2, H*0.5, top, top)
		m.Begin(17)
		m.GlowDot(hexc(0xff4030), v3(-w*0.5, 0, H+0.03), 0.03)
	default:
		segs := [][3]float64{{0, 0.6, 1}, {0.6, 0.86, 0.78}, {0.86, 1, 0.55}}
		for i, sg := range segs {
			wi := w * sg[2]
			m.SetMat(MatGlass)
			m.Begin(10*i + 1)
			m.Box(-wi, -wi, H*sg[0], wi, wi, H*sg[1], glass.Scale(1-0.06*float64(i)), top)
			if i == 0 {
				spFootBox(m, -wi, -wi, wi, wi, dk)
			}
			spBands(m, 10*i+5, -wi, -wi, wi, wi, H*sg[0]+0.05+ternF(i == 0, 0.25, 0), H*sg[1], step, 0.035, band, fp*13+i)
		}
		m.SetMat(MatMetal)
		m.Begin(37)
		m.Rod(v3(0, 0, H), v3(0, 0, H+ant), 0.02, 0.008, 5, hexc(0xb0b8c0))
		m.GlowDot(hexc(0xff4030), v3(0, 0, H+ant), 0.03)
	}
}

func spDarkMesh(m *Mesh, w, H float64, v, fp int, body, lit, dk RGB) {
	sq := math.Sqrt(float64(fp))
	layer := 0
	spike := func(cx, cy, r0, h float64, n, seed int) {
		L := layer
		layer += 10
		m.SetMat(MatPanel)
		m.Begin(L + 1)
		m.Frustum(cx, cy, 0, h, r0, 0.015, 6, body)
		spFootRound(m, cx, cy, r0, r0*(1-0.4/h), 6, dk)
		m.cur.Layer = L + 3
		m.SetMat(MatPanel)
		m.Begin(L + 5)
		for i := 0; i < n; i++ {
			a := float64(i)*2.4 + float64(seed)
			f := 0.25 + 0.6*float64(i)/float64(n)
			z := h * f
			rr := r0 * (1 - f)
			b := v3(cx+math.Cos(a)*rr, cy+math.Sin(a)*rr, z)
			tip := b.Add(v3(math.Cos(a)*(w*0.5+0.1), math.Sin(a)*(w*0.5+0.1), h*0.16))
			m.Rod(b, tip, 0.045*sq, 0.004, 4, body.Scale(1.3))
		}
		for i := 0; i < 4; i++ {
			z := h * (0.2 + 0.17*float64(i))
			rr := r0 * (1 - z/h)
			m.GlowDot(lit, v3(cx+rr*0.72, cy+rr*0.72, z), 0.022*sq)
		}
	}
	switch v {
	case 1:
		spike(-w*0.35, -w*0.3, w*0.55, H, 4, fp)
		spike(w*0.45, -w*0.25, w*0.35, H*0.6, 3, fp+3)
		spike(-w*0.2, w*0.5, w*0.32, H*0.45, 2, fp+5)
	case 2:
		spike(0, 0, w*0.5, H, 3, fp+1)
		m.SetMat(MatPanel)
		m.Begin(7)
		for i := 0; i < 3; i++ {
			a := float64(i)*2.1 + 0.4
			z := H * (0.35 + 0.18*float64(i))
			p0 := v3(math.Cos(a)*w*0.25, math.Sin(a)*w*0.25, z)
			p1 := v3(math.Cos(a)*w*0.85, math.Sin(a)*w*0.85, z+H*0.08)
			p2 := v3(math.Cos(a+0.5)*w, math.Sin(a+0.5)*w, z-H*0.04)
			m.Rod(p0, p1, 0.05*sq, 0.03*sq, 5, body.Scale(1.15))
			m.Rod(p1, p2, 0.03*sq, 0.004, 4, body.Scale(1.3))
		}
	default:
		spike(0, 0, w*0.55, H, 6, fp)
	}
}

func spRuinMesh(m *Mesh, w, H float64, v, fp int, body, lit, dk RGB) {
	burnt := body.Scale(0.7)
	fire := hexc(0xff7a30).Mix(lit, 0.3)
	base := H * 0.62
	m.SetMat(MatFerro)
	m.Begin(1)
	m.Box(-w, -w, 0, w, w, base, body, burnt)
	spFootBox(m, -w, -w, w, w, dk)
	spDots(m, 5, -w, -w, w, w, 0.3, base, 0.14, fire, 0.08, fp*17+v)
	if v == 1 {
		m.SetMat(MatMetal)
		m.Begin(11)
		for _, c := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
			hh := base + (H-base)*(0.6+0.4*fxHash(int(c[0]+2), int(c[1]+2), fp))
			m.Rod(v3(c[0]*w*0.9, c[1]*w*0.9, base), v3(c[0]*w*0.9, c[1]*w*0.9, hh), 0.022*float64(fp), 0.022*float64(fp), 4, burnt.Scale(0.8))
		}
		for _, z := range []float64{base + (H-base)*0.4, base + (H-base)*0.75} {
			m.Box(-w*0.9, -w*0.9, z, w*0.3, w*0.9, z+0.04, burnt, burnt.Scale(1.1))
		}
		m.Begin(15)
		m.GlowDot(fire, v3(w*0.3, w*0.4, base+0.05), 0.05*float64(fp))
		return
	}
	h2 := H
	if v == 2 {
		h2 = H * 0.85
	}
	m.SetMat(MatFerro)
	for i, o := range [][2]float64{{-1, -1}, {0, -1}, {-1, 0}, {0, 0}} {
		m.Begin(11 + i)
		x0, y0 := o[0]*w, o[1]*w
		hh := base + (h2-base)*(0.15+0.85*fxHash(i, fp, v+3))
		m.Box(x0, y0, base, x0+w*0.98, y0+w*0.98, hh, body.Scale(0.95), burnt.Scale(0.9))
	}
	m.Begin(19)
	m.GlowDot(fire, v3(w*0.55, w*0.55, base+0.03), 0.06*float64(fp))
	m.GlowDot(fire.Scale(0.8), v3(-w*0.4, w+0.01, base*0.7), 0.035*float64(fp))
}

func spBlockMesh(m *Mesh, w, H float64, v, fp int, body, lit, dk RGB) {
	top := body.Scale(1.2)
	switch v {
	case 1:
		m.SetMat(MatFerro)
		m.Begin(1)
		m.Box(-w, -w, 0, w, w*0.3, H*0.7, body, top)
		spFootBox(m, -w, -w, w, w*0.3, dk)
		spBands(m, 5, -w, -w, w, w*0.3, 0.3, H*0.7, 0.2, 0.05, lit, fp*19+1)
		m.SetMat(MatFerro)
		m.Begin(11)
		m.Box(-w*0.6, -w*0.2, 0, w*0.7, w, H, body.Scale(0.9), top)
		spFootBox(m, -w*0.6, -w*0.2, w*0.7, w, dk)
		m.cur.Layer = 13
		spBands(m, 15, -w*0.6, -w*0.2, w*0.7, w, 0.3, H, 0.2, 0.05, lit, fp*19+2)
		m.SetMat(MatMetal)
		m.Begin(17)
		m.Cylinder(-w*0.3, w*0.4, H, 0.3, 0.03*float64(fp), 6, body.Scale(0.7))
	case 2:
		r := w * 0.95
		m.SetMat(MatFerro)
		m.Begin(1)
		m.Cylinder(0, 0, 0, H, r, 12, body)
		spFootRound(m, 0, 0, r, r, 12, dk)
		spRings(m, 5, func(float64) float64 { return r }, 0.3, H, 0.22, 0.04, 12, lit)
		m.SetMat(MatPanel)
		m.Begin(11)
		m.Cylinder(0, 0, H, 0.04, w*1.02, 12, top)
		m.Begin(15)
		m.Glow(lit, v3(-w*0.3, -0.02, H+0.045), v3(w*0.3, -0.02, H+0.045), v3(w*0.3, 0.02, H+0.045), v3(-w*0.3, 0.02, H+0.045))
		m.Glow(lit, v3(-0.02, -w*0.3, H+0.046), v3(0.02, -w*0.3, H+0.046), v3(0.02, w*0.3, H+0.046), v3(-0.02, w*0.3, H+0.046))
	default:
		m.SetMat(MatFerro)
		m.Begin(1)
		m.Box(-w, -w, 0, w, w, H, body, top)
		spFootBox(m, -w, -w, w, w, dk)
		spBands(m, 5, -w, -w, w, w, 0.3, H, 0.2, 0.05, lit, fp*19)
		m.SetMat(MatGrate)
		m.Begin(11)
		m.Box(-w*0.7, -w*0.6, H, -w*0.2, -w*0.1, H+0.12, body.Scale(0.8), body.Scale(0.95))
		m.SetMat(MatMetal)
		m.Begin(12)
		m.Cylinder(w*0.4, w*0.35, H, 0.22, w*0.25, 8, body.Scale(0.75))
		m.Cone(w*0.4, w*0.35, H+0.22, 0.08, w*0.27, 8, body.Scale(0.7))
	}
}
