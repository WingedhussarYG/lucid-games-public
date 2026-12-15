package main

import (
	"math"
)

func xteResMesh(p *Planet, k NatKind, v int) *Mesh {
	if xteOld || p == nil {
		return nil
	}
	m := NewMesh()
	m.ZBuf = true
	seed := v*977 + int(k)*53 + 5
	switch k {
	case NGold:
		switch {
		case p.Key == "p_naruvit":
			xteShardVein(m, p.Crystal, seed)
		case p.Key == "p_bitates":
			xteSpice(m, p.Crystal, p.Pal[3][0], seed)
		default:
			xteCrystalNode(m, p.Crystal, p.Ore, seed)
		}
	case NStone:
		xteOreNode(m, p.Ore, seed)
	case NBerry:
		fx := curPlanetFX()
		switch {
		case fx.Detail == dtDeck:
			xteHydro(m, p, seed)
		case p.Lava:
			xteGlowPods(m, p, seed)
		default:
			xteFruitBush(m, p, seed, p.Biome == bSnow)
		}
	case NRelic:
		xteRelicBox(m, p.Crystal)
	case NMonument:
		xteMonument(m, p)
	case NCarcass:
		xteCarcass(m, p, seed)
	default:
		return nil
	}
	return m
}

func xteRelicBox(m *Mesh, glow RGB) {
	if glow == (RGB{}) {
		glow = hexc(0x60c0ff)
	}
	W := WorldFrame()
	m.SetMat(MatCut)
	stone := hexc(0x8a7a5a)
	m.LoftF(W.Pitch(math.Pi/2), []float64{0, 0.04, 0.05, 0.12, 0.14}, [][][2]float64{secOctC(0.3, 0.3, 0.06), secOctC(0.3, 0.3, 0.06), secOctC(0.22, 0.22, 0.05), secOctC(0.16, 0.16, 0.04), secOctC(0.22, 0.22, 0.05)}, stone, true)
	m.SetMat(MatPaint)
	f := W.At(0, 0, 0.28).Yaw(0.6).Roll(0.5).Pitch(0.4)
	gold := hexc(0xd8b860)
	m.BevelBox(f, 0.085, 0.085, 0.085, 0.02, gold, gold.Scale(1.1))
	m.SetMat(MatFlat)
	for _, ax := range []V3{v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)} {
		for _, s := range []float64{-1, 1} {
			c := f.P(ax.X*s*0.087, ax.Y*s*0.087, ax.Z*s*0.087)
			var u, w V3
			switch {
			case ax.X != 0:
				u, w = f.Y, f.Z
			case ax.Y != 0:
				u, w = f.X, f.Z
			default:
				u, w = f.X, f.Y
			}
			k := 0.045
			m.Glow(glow, c.Add(u.Mul(k)), c.Add(w.Mul(k)), c.Sub(u.Mul(k)), c.Sub(w.Mul(k)))
		}
	}
	m.GlowDot(glow.Mix(hexc(0xffffff), 0.5), v3(0, 0, 0.42), 0.02)
}

func xteMonument(m *Mesh, p *Planet) {
	W := WorldFrame()
	up := W.Pitch(math.Pi / 2)
	st := hexc(0xc8bca0)
	if p != nil {
		st = p.Pal[6][0].Mix(hexc(0xc8c4b8), 0.6)
	}
	glow := hexc(0xffc060)
	if p != nil && p.Crystal != (RGB{}) {
		glow = p.Crystal.Mix(hexc(0xffd890), 0.35)
	}
	m.SetMat(MatFerro)
	m.LoftF(up, []float64{0, 0.12, 0.12, 0.24, 0.24, 0.36, 0.36, 0.46}, [][][2]float64{
		secOctC(2.8, 2.8, 0.7), secOctC(2.8, 2.8, 0.7), secOctC(2.3, 2.3, 0.58), secOctC(2.3, 2.3, 0.58),
		secOctC(1.8, 1.8, 0.45), secOctC(1.8, 1.8, 0.45), secOctC(1.3, 1.3, 0.33), secOctC(1.3, 1.3, 0.33)}, st, true)
	m.SetMat(MatPaint)
	body := st.Scale(0.85)
	m.LoftF(up.At(0.46, 0, 0), []float64{0, 0.3, 0.36, 1.7, 1.95}, [][][2]float64{secOctC(0.7, 0.7, 0.18), secOctC(0.62, 0.62, 0.16), secOctC(0.48, 0.48, 0.12), secOctC(0.3, 0.3, 0.08), secOctC(0.04, 0.04, 0.01)}, body, true)
	m.SetMat(MatFlat)
	for k := 0; k < 4; k++ {
		a := float64(k) * math.Pi / 2
		d := v3(math.Cos(a), math.Sin(a), 0)
		for i := 0; i < 5; i++ {
			z0 := 0.86 + float64(i)*0.27
			r0 := 0.24 - 0.09*(z0-0.82)/1.34
			r1 := 0.24 - 0.09*(z0+0.18-0.82)/1.34
			sd := v3(-d.Y, d.X, 0).Mul(0.02)
			m.Glow(glow, d.Mul(r0+0.005).Add(sd).Add(v3(0, 0, z0)), d.Mul(r0+0.005).Sub(sd).Add(v3(0, 0, z0)), d.Mul(r1+0.005).Sub(sd).Add(v3(0, 0, z0+0.18)), d.Mul(r1+0.005).Add(sd).Add(v3(0, 0, z0+0.18)))
		}
	}
	m.SetMat(MatMetal)
	m.Torus(v3(0, 0, 1.75), v3(0, 0, 1), 0.36, 0.035, 20, 6, hexc(0xd8c070))
	m.Torus(v3(0, 0, 1.45), v3(0.15, 0, 1), 0.44, 0.025, 20, 6, hexc(0xb8a060))
	m.SetMat(MatCrystal)
	xtePrism(m, v3(0, 0, 2.36), v3(0, 0, 1), 0.34, 0.07, 0.35, 6, glow, true)
	xtePrism(m, v3(0, 0, 2.42), v3(0, 0, -1), 0.14, 0.07, 0.5, 6, glow, true)
	m.SetMat(MatFlat)
	m.GlowDot(glow.Mix(hexc(0xffffff), 0.5), v3(0, 0, 2.58), 0.06)
	for _, c := range [][2]float64{{-1.15, -1.15}, {1.15, -1.15}, {-1.15, 1.15}, {1.15, 1.15}} {
		m.SetMat(MatPaint)
		m.LoftF(up.At(0.12, c[1], -c[0]), []float64{0, 0.5, 0.58}, [][][2]float64{secOctC(0.2, 0.2, 0.05), secOctC(0.15, 0.15, 0.04), secOctC(0.06, 0.06, 0.02)}, body, true)
		m.SetMat(MatFlat)
		m.GlowDot(glow, v3(c[0], c[1], 0.74), 0.045)
	}
}

func xteCrystalNode(m *Mesh, col, rock RGB, seed int) {
	m.SetMat(MatRock)
	for i := 0; i < 3; i++ {
		a := float64(i)*2.1 + xteS(seed, i)*0.5
		xteRock(m, v3(math.Cos(a)*0.17, math.Sin(a)*0.15, 0), 0.13+0.04*xteH(seed, i+3), 0.09+0.05*xteH(seed, i+6), seed+i, rock.Scale(0.8))
	}
	m.SetMat(MatCrystal)
	n := 6 + seed%2
	for i := 0; i < n; i++ {
		a := 2*math.Pi*float64(i)/float64(n) + xteS(seed, i+10)*0.5
		rr := 0.04 + 0.12*xteH(seed, i+11)
		tilt := 0.12 + 0.4*xteH(seed, i+12)*rr/0.16
		d := v3(math.Cos(a)*math.Sin(tilt), math.Sin(a)*math.Sin(tilt), math.Cos(tilt))
		L := 0.24 + 0.32*xteH(seed, i+13)*(1-rr*2.5)
		cc := col.Scale(0.8 + 0.3*xteH(seed, i+14))
		xtePrism(m, v3(math.Cos(a)*rr, math.Sin(a)*rr, 0.02), d, L, 0.045+0.025*xteH(seed, i+15), 0.28, 6, cc, i%2 == 0)
	}
	xtePrism(m, v3(0, 0, 0.02), v3(0.08, -0.05, 1), 0.62, 0.075, 0.25, 6, col.Mix(hexc(0xffffff), 0.15), true)
	for i := 0; i < 5; i++ {
		a := float64(i)*1.37 + 0.6
		d := v3(math.Cos(a)*0.6, math.Sin(a)*0.6, 1)
		xtePrism(m, v3(math.Cos(a)*0.3, math.Sin(a)*0.27, 0), d, 0.08+0.06*xteH(seed, i+30), 0.02, 0.4, 5, col.Scale(0.9), false)
	}
	m.SetMat(MatFlat)
	m.GlowDot(col.Mix(hexc(0xffffff), 0.5), v3(0.05, -0.03, 0.66), 0.03)
}

func xteShardVein(m *Mesh, col RGB, seed int) {
	m.SetMat(MatFlat)
	ground := col.Mix(hexc(0x2a3420), 0.82)
	xteBlob(m, v3(0, 0, -0.02), 0.32, 0.29, 0.03, 3, 12, 0.45, seed, ground, 0.3, 0.12)
	m.SetMat(MatCrystal)
	for c := 0; c < 4; c++ {
		ca := float64(c)*1.7 + xteS(seed, c)*0.4
		cr := 0.06 + 0.2*xteH(seed, c+40)
		if c == 0 {
			cr = 0
		}
		cx, cy := math.Cos(ca)*cr, math.Sin(ca)*cr
		k := 6 - c
		H := 0.42 - 0.07*float64(c)
		for i := 0; i < k; i++ {
			a := 2*math.Pi*float64(i)/float64(k) + xteS(seed, c*11+i)*0.6
			tilt := 0.15 + 0.55*xteH(seed, c*13+i)
			d := v3(math.Cos(a)*math.Sin(tilt), math.Sin(a)*math.Sin(tilt), math.Cos(tilt))
			cc := col.Scale(0.65 + 0.45*xteH(seed, c*17+i))
			xtePrism(m, v3(cx+math.Cos(a)*0.03, cy+math.Sin(a)*0.03, 0), d, H*(0.4+0.6*xteH(seed, c*19+i)), 0.025+0.02*xteH(seed, c*23+i), 0.45, 4+i%2, cc, i%3 == 0)
		}
	}
	m.SetMat(MatFlat)
	for i := 0; i < 6; i++ {
		a := float64(i) * 1.05
		m.GlowDot(col.Mix(hexc(0xffffff), 0.35), v3(math.Cos(a)*0.2, math.Sin(a)*0.18, 0.03), 0.015)
	}
}

func xteSpice(m *Mesh, col, sand RGB, seed int) {
	m.SetMat(MatGround)
	xteBlob(m, v3(0, 0, 0), 0.32, 0.29, 0.13, 4, 12, 0.3, seed, col.Mix(sand, 0.55), 0.5, 0.06)
	xteBlob(m, v3(0.06, -0.04, 0.07), 0.19, 0.17, 0.12, 4, 10, 0.35, seed+1, col.Mix(hexc(0xa03010), 0.2), 0.5, 0.06)
	for i := 0; i < 3; i++ {
		a := float64(i)*2.2 + 0.4
		xteBlob(m, v3(math.Cos(a)*0.28, math.Sin(a)*0.24, 0), 0.12, 0.11, 0.05, 3, 8, 0.4, seed+i+5, col.Mix(sand, 0.3).Scale(0.95), 0.4, 0.08)
	}
	m.SetMat(MatFlat)
	m.Sphere(0.06, -0.04, 0.185, 0.03, 8, hexc(0x3a1a0a))
	for i := 0; i < 12; i++ {
		a := float64(i)*2.4 + xteS(seed, i)
		rr := 0.05 + 0.3*xteH(seed, i+20)
		z := 0.13*(1-rr/0.36) + 0.02
		m.GlowDot(col.Mix(hexc(0xffe0a0), 0.4), v3(math.Cos(a)*rr, math.Sin(a)*rr*0.9, z), 0.01+0.006*xteH(seed, i))
	}
}

func xteOreNode(m *Mesh, col RGB, seed int) {
	m.SetMat(MatRock)
	for i := 0; i < 6; i++ {
		a := float64(i)*1.1 + xteS(seed, i)*0.4
		d := 0.06 + 0.2*float64(i%3)/2
		rr := 0.17 - 0.025*float64(i%3)
		xteRock(m, v3(math.Cos(a)*d, math.Sin(a)*d*0.9, 0), rr, 0.18+0.12*xteH(seed, i+10), seed+i*3, col.Scale(0.82+0.12*xteH(seed, i+20)))
	}
	m.SetMat(MatMetal)
	ore := col.Mix(hexc(0xe8dcc0), 0.7)
	for i := 0; i < 8; i++ {
		a := float64(i)*1.9 + xteS(seed, i+30)
		d := 0.06 + 0.16*xteH(seed, i+31)
		xteRock(m, v3(math.Cos(a)*d, math.Sin(a)*d, 0.14+0.14*xteH(seed, i+32)), 0.055+0.025*xteH(seed, i+33), 0.06, seed+i*7, ore.Scale(1+0.3*xteH(seed, i+34)))
	}
	m.SetMat(MatFlat)
	for i := 0; i < 5; i++ {
		a := float64(i)*2.3 + 0.2
		m.GlowDot(hexc(0xfff4d8), v3(math.Cos(a)*0.12, math.Sin(a)*0.1, 0.3+0.05*xteH(seed, i+50)), 0.008)
	}
	m.SetMat(MatFlat)
	for i := 0; i < 4; i++ {
		a := float64(i)*1.6 + 0.3
		p := v3(math.Cos(a)*0.14, math.Sin(a)*0.12, 0.2)
		q := p.Add(v3(math.Cos(a+1.3)*0.08, math.Sin(a+1.3)*0.08, -0.06))
		m.Face(ore.Scale(1.25), p, q, q.Add(v3(0, 0, 0.012)), p.Add(v3(0, 0, 0.012)))
	}
}

func xteFruitBush(m *Mesh, p *Planet, seed int, frost bool) {
	a := p.PlantA
	if variant := planetPlantVariants[p.Key]; variant == plantJunk || variant == plantVein {
		a = hexc(0x4a7a3a)
	}
	if frost {
		a = a.Mix(hexc(0x5a7a6a), 0.5)
	}
	m.SetMat(MatBark)
	for i := 0; i < 5; i++ {
		ang := float64(i) * 1.26
		xteTube(m, []V3{v3(0, 0, 0), v3(math.Cos(ang)*0.12, math.Sin(ang)*0.12, 0.18)}, 1, 0.02, 0.01, 4, 0, p.PlantB)
	}
	m.SetMat(MatLeaf)
	xteBlob(m, v3(0, 0, 0.17), 0.26, 0.24, 0.17, 4, 9, 0.3, seed, a.Scale(0.65), 0.5, 0.06)
	for i := 0; i < 6; i++ {
		ang := float64(i)*1.05 + xteS(seed, i)*0.3
		q := v3(math.Cos(ang)*0.16, math.Sin(ang)*0.15, 0.17+0.07*xteS(seed, i+5))
		xteBlob(m, q, 0.13, 0.13, 0.11, 4, 7, 0.3, seed+i*5, a.Scale(0.85+0.25*xteH(seed, i+6)), 0.5, 0.07)
	}
	xteLeaves(m, v3(0, 0, 0.18), 0.3, 0.28, 0.2, 40, 0.05, 0.3, 0.3, seed+3, a)
	m.SetMat(MatFlat)
	fr := p.Fruit
	for i := 0; i < 14; i++ {
		q := xteSpot(v3(0, 0, 0.18), 0.3, 0.28, 0.2, math.Asin(xteH(seed, i+40)*1.4-0.5), 2*math.Pi*xteH(seed, i+41))
		m.Sphere(q.X, q.Y, q.Z, 0.026+0.01*xteH(seed, i+42), 6, fr.Scale(0.85+0.3*xteH(seed, i+43)))
		m.GlowDot(fr.Mix(hexc(0xffffff), 0.6), q.Add(v3(-0.008, 0, 0.018)), 0.006)
	}
	if frost {
		xteLeaves(m, v3(0, 0, 0.2), 0.28, 0.26, 0.2, 20, 0.04, 0.1, 0, seed+9, hexc(0xe8f0f8))
	}
}

func xteHydro(m *Mesh, p *Planet, seed int) {
	W := WorldFrame()
	m.SetMat(MatPaint)
	body := p.PlantB.Mix(hexc(0x6a7078), 0.5)
	m.BevelBox(W.At(0, 0, 0.07), 0.3, 0.2, 0.07, 0.015, body, body.Scale(1.1))
	m.SetMat(MatFlat)
	m.Face(hexc(0x2a2018), v3(-0.27, -0.17, 0.142), v3(0.27, -0.17, 0.142), v3(0.27, 0.17, 0.142), v3(-0.27, 0.17, 0.142))
	m.SetMat(MatLeaf)
	for i := 0; i < 6; i++ {
		x := -0.2 + 0.08*float64(i)
		for _, y := range []float64{-0.08, 0.08} {
			xteBlob(m, v3(x, y, 0.19), 0.06, 0.06, 0.06, 3, 6, 0.35, seed+i*3+int(y*100), hexc(0x4a8a3a).Scale(0.85+0.3*xteH(seed, i)), 0.5, 0.08)
		}
	}
	m.SetMat(MatFlat)
	for i := 0; i < 8; i++ {
		m.Sphere(-0.22+0.063*float64(i), 0.1*xteS(seed, i+20), 0.23, 0.02, 6, p.Fruit)
	}
	m.SetMat(MatMetal)
	for _, x := range []float64{-0.28, 0.28} {
		m.BevelBox(W.At(x, 0, 0.25), 0.012, 0.012, 0.11, 0.004, body.Scale(1.2), body.Scale(1.3))
	}
	m.BevelBox(W.At(0, 0, 0.36), 0.3, 0.025, 0.012, 0.005, body.Scale(1.2), body.Scale(1.3))
	m.SetMat(MatFlat)
	m.Glow(hexc(0xff80e0), v3(-0.26, -0.015, 0.345), v3(0.26, -0.015, 0.345), v3(0.26, 0.015, 0.345), v3(-0.26, 0.015, 0.345))
}

func xteGlowPods(m *Mesh, p *Planet, seed int) {
	m.SetMat(MatRock)
	xteRock(m, v3(0, 0, 0), 0.22, 0.1, seed, hexc(0x3a3230))
	m.SetMat(MatSkin)
	for i := 0; i < 7; i++ {
		a := float64(i)*0.9 + xteS(seed, i)*0.4
		rr := 0.08 + 0.14*xteH(seed, i+5)
		h := 0.12 + 0.14*xteH(seed, i+6)
		base := v3(math.Cos(a)*rr, math.Sin(a)*rr, 0.04)
		xteTube(m, []V3{base, base.Add(v3(0, 0, h))}, 1, 0.025, 0.018, 6, 0, hexc(0x5a3a3a))
		c := p.Fruit.Mix(hexc(0xffd080), 0.3)
		m.SetMat(MatFlat)
		n0 := len(m.cur.F)
		m.Sphere(base.X, base.Y, base.Z+h+0.03, 0.045, 7, c)
		xteGlowFrom(m, n0)
		m.SetMat(MatSkin)
	}
}

func xteCarcass(m *Mesh, p *Planet, seed int) {
	hide := hexc(0x8a6a4a)
	if p != nil && p.Fauna != (RGB{}) {
		hide = hide.Mix(p.Fauna, 0.5)
	}
	meat, bone := hexc(0xb05048), hexc(0xe0d4bc)
	m.SetMat(MatFlat)
	m.Begin(0).NoShad = true
	var pts []V3
	for i := 0; i < 9; i++ {
		a := 2 * math.Pi * float64(i) / 9
		k := 0.75 + 0.3*xteH(seed, i+60)
		pts = append(pts, v3(math.Cos(a)*0.24*k, math.Sin(a)*0.14*k, 0.003))
	}
	m.Face(hexc(0x4a1a14), pts...)
	m.cur.F[len(m.cur.F)-1].Alpha = 0.45
	m.SetMat(MatSkin)
	m.Begin(1)
	xteBlob(m, v3(-0.03, 0, 0.035), 0.16, 0.08, 0.05, 3, 7, 0.3, seed, meat, 0.4, 0.1)
	m.SetMat(MatFur)
	xteBlob(m, v3(-0.12, 0.03, 0.03), 0.08, 0.07, 0.035, 2, 6, 0.3, seed+3, hide, 0.35, 0.08)
	m.SetMat(MatSkin)
	for i := 0; i < 5; i++ {
		x := -0.06 + 0.04*float64(i)
		for _, d := range []float64{-1, 1} {
			h := 0.09 - 0.008*float64(i)
			xteTube(m, []V3{v3(x, 0, 0.07), v3(x+0.005, d*0.05, h), v3(x+0.012, d*0.085, 0.02)}, 3, 0.007, 0.004, 5, 0, bone.Scale(0.95+0.05*float64(i%2)))
		}
	}
	xteTube(m, []V3{v3(-0.08, 0, 0.068), v3(0.14, 0, 0.065)}, 1, 0.009, 0.008, 5, 0, bone.Scale(0.9))

	a, b := v3(0.08, -0.12, 0.012), v3(0.22, -0.05, 0.015)
	xteTube(m, []V3{a, b}, 1, 0.008, 0.008, 5, 0, bone)
	for _, q := range []V3{a, b} {
		xteBlob(m, q, 0.016, 0.016, 0.013, 2, 5, 0.2, seed+int(q.X*100), bone, 0.3, 0.05)
	}
}
