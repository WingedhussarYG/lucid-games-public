package main

import "math"

func xteDoodad(kind, v int) *Mesh {
	if xteOld {
		return nil
	}
	p := curPlanet
	m := NewMesh()
	m.ZBuf = true
	seed := v*613 + kind*97 + 11
	switch kind {
	case dTuft:
		xteDdTuft(m, xteGrassCol(p), 14, 0.15, seed, v%2 == 1)
	case dFlowers:
		xteDdFlowers(m, p, seed, v)
	case dPebbles:
		xteDdPebbles(m, p, seed)
	case dRock:
		xteDdBoulder(m, p, seed, v)
	case dFern:
		xteDdFern(m, xteGrassCol(p), seed)
	case dReeds:
		xteDdReeds(m, xteGrassCol(p), seed)
	case sdWreck:
		xteDdWreck(m, seed, v)
	case sdCrate:
		xteDdCrates(m, seed, v)
	case sdPipe:
		xteDdPipe(m, seed, v)
	case sdBones:
		xteDdBones(m, seed, v)
	case sdRuin:
		xteDdRuin(m, p, seed, v)
	case sdShard:
		xteDdShards(m, p, seed)
	case sdVent:
		xteDdVent(m, seed, v)
	case sdDebris:
		xteDdDebris(m, p, seed)
	case sdPod:
		xteDdPods(m, p, seed)
	default:
		return nil
	}
	xteRotZ(m, float64(v)*1.57+0.35*xteS(seed, 1))
	return m
}

func xteRotZ(m *Mesh, a float64) {
	c, s := math.Cos(a), math.Sin(a)
	m.Transform(func(q V3) V3 { return v3(q.X*c-q.Y*s, q.X*s+q.Y*c, q.Z) })
}

func xteCrisp(m *Mesh, from int) {
	for i := from; i < len(m.cur.F); i++ {
		f := &m.cur.F[i]
		ctr := centroid(f.P)
		q := make([]V3, len(f.P))
		for j, pt := range f.P {
			d := ctr.Sub(pt)
			l := d.Len()
			if l < 1e-9 {
				q[j] = pt
				continue
			}
			q[j] = pt.Add(d.Mul(math.Min(math.Max(0.00012, 0.003*l), l*0.2) / l))
		}
		f.P = q
	}
}

func xteTopTint(m *Mesh, from int, thr, k float64, col RGB) {
	for i := from; i < len(m.cur.F); i++ {
		f := &m.cur.F[i]
		n := faceNormal(f.P)
		if n.Z < 0 {
			n = n.Mul(-1)
		}
		if n.Z > thr {
			f.C = f.C.Mix(col, k*xgSmooth(thr, math.Min(1, thr+0.25), n.Z))
		}
	}
}

func xteGrassCol(p *Planet) RGB {
	if p == nil {
		return hexc(0x5a7a2a)
	}
	switch curPlanetFX().Detail {
	case dtSand:
		return hexc(0x9a8a5a)
	case dtVolcano:
		return p.PlantA.Mix(hexc(0x4a3a2a), 0.5)
	}
	return p.PlantA
}

func xteRockCol(p *Planet) RGB {
	if p == nil {
		return hexc(0x8a867e)
	}
	return p.Pal[2][0].Mix(hexc(0x8a867e), 0.45).Mix(p.Ore, 0.2)
}

func xteSnowy(p *Planet) bool {
	fd := curPlanetFX().Detail
	return fd == dtSnow || fd == dtIce || p != nil && p.Biome == bSnow
}

func xteMossy(p *Planet) bool {
	if p == nil || xteSnowy(p) {
		return false
	}
	switch curPlanetFX().Detail {
	case dtSand, dtVolcano, dtDeck, dtRubble:
		return false
	}
	return p.PlantA.G > p.PlantA.R && p.PlantA.G > p.PlantA.B*0.9
}

func xteBlade(m *Mesh, b V3, a, h, w, lean float64, col RGB) {
	d := v3(math.Cos(a), math.Sin(a), 0)
	s := v3(-d.Y, d.X, 0).Mul(w)
	mid := b.Add(d.Mul(lean * 0.35)).Add(v3(0, 0, h*0.55))
	tip := b.Add(d.Mul(lean)).Add(v3(0, 0, h))
	m.Face(col.Scale(0.78), b.Add(s), b.Sub(s), mid.Sub(s.Mul(0.6)), mid.Add(s.Mul(0.6)))
	m.Face(col.Scale(1.08), mid.Add(s.Mul(0.6)), mid.Sub(s.Mul(0.6)), tip)
}

func xteDdTuft(m *Mesh, col RGB, n int, h float64, seed int, seeds bool) {
	m.SetMat(MatLeaf)
	m.Begin(1)
	for i := 0; i < n; i++ {
		a := 2*math.Pi*float64(i)/float64(n) + 0.5*xteS(seed, i)
		r := 0.01 + 0.035*xteH(seed, i+20)
		b := v3(math.Cos(a)*r, math.Sin(a)*r, 0)
		hh := h * (0.55 + 0.5*xteH(seed, i+40))
		cc := col.Scale(0.85 + 0.35*xteH(seed, i+60))
		xteBlade(m, b, a+0.3*xteS(seed, i+80), hh, 0.011, hh*(0.25+0.35*xteH(seed, i+90)), cc)
	}
	if seeds {
		for i := 0; i < 3; i++ {
			a := float64(i)*2.1 + xteS(seed, i+100)
			d := v3(math.Cos(a), math.Sin(a), 0)
			top := d.Mul(0.03).Add(v3(0, 0, h*1.25))
			xteBlade(m, d.Mul(0.008), a, h*1.15, 0.004, 0.03, col.Scale(1.1))
			xtePrism(m, top.Sub(v3(0, 0, 0.035)), d.Mul(0.25).Add(v3(0, 0, 1)), 0.05, 0.008, 0.3, 4, col.Mix(hexc(0xd8c890), 0.55), false)
		}
	}
}

func xteDdFlowers(m *Mesh, p *Planet, seed, v int) {
	col := xteGrassCol(p)
	xteDdTuft(m, col, 9, 0.1, seed, false)
	cols := []RGB{hexc(0xf0f0e0), hexc(0xf0d040), hexc(0xa070d0), hexc(0xe06060)}
	if p != nil && p.Fruit != (RGB{}) {
		cols[3] = p.Fruit
	}
	pc := cols[v%len(cols)]
	m.SetMat(MatFlat)
	m.Begin(2)
	for i := 0; i < 5; i++ {
		a := float64(i)*1.9 + xteS(seed, i+120)*0.4
		r := 0.05 + 0.03*xteH(seed, i+130)
		c := v3(math.Cos(a)*r, math.Sin(a)*r, 0.09+0.05*xteH(seed, i+140))
		xteBlade(m, v3(math.Cos(a)*r*0.4, math.Sin(a)*r*0.4, 0), a, c.Z, 0.004, r*0.6, col.Scale(0.9))

		R := 0.018 + 0.006*xteH(seed, i+150)
		for k := 0; k < 5; k++ {
			b := a + float64(k)*2*math.Pi/5
			tip := c.Add(v3(math.Cos(b)*R, math.Sin(b)*R, R*0.35))
			l := c.Add(v3(math.Cos(b-0.55)*R*0.45, math.Sin(b-0.55)*R*0.45, R*0.1))
			rr := c.Add(v3(math.Cos(b+0.55)*R*0.45, math.Sin(b+0.55)*R*0.45, R*0.1))
			m.Face(pc.Scale(0.9+0.2*float64(k%2)), c, l, tip, rr)
		}
		m.GlowDot(hexc(0xf0c040).Mix(pc, 0.3), c.Add(v3(0, 0, 0.006)), 0.005)
	}
}

func xteDdPebbles(m *Mesh, p *Planet, seed int) {
	rc := xteRockCol(p)
	m.SetMat(MatRock)
	m.Begin(1)
	k0 := len(m.cur.F)
	n := 5 + seed%3
	for i := 0; i < n; i++ {
		a := float64(i)*2.4 + xteS(seed, i)
		d := 0.03 + 0.1*xteH(seed, i+10)
		r := 0.018 + 0.02*xteH(seed, i+20)
		xteRock(m, v3(math.Cos(a)*d, math.Sin(a)*d, 0), r, r*(0.7+0.4*xteH(seed, i+30)), seed+i*7, rc.Scale(0.85+0.3*xteH(seed, i+40)))
	}
	xteRock(m, v3(-0.06, 0.05, 0), 0.05, 0.016, seed+99, rc.Scale(0.95))
	xteCrisp(m, k0)
	if xteSnowy(p) {
		xteTopTint(m, k0, 0.55, 0.85, hexc(0xf0f4f8))
	}
}

func xteDdBoulder(m *Mesh, p *Planet, seed, v int) {
	rc := xteRockCol(p)
	m.SetMat(MatRock)
	m.Begin(1)
	k0 := len(m.cur.F)
	r := 0.1 + 0.03*xteH(seed, 1)
	h := 0.08 + 0.05*xteH(seed, 2)
	if v == 3 {
		xteRock(m, v3(-0.035, -0.02, 0), r*0.75, h*1.1, seed+3, rc)
		xteRock(m, v3(0.06, 0.04, 0), r*0.65, h*0.9, seed+5, rc.Scale(0.95))
	} else {
		xteRock(m, v3(0, 0, 0), r, h, seed+3, rc)
	}
	xteRock(m, v3(0.1, -0.06, 0), r*0.45, h*0.5, seed+7, rc.Scale(1.05))
	for i := 0; i < 3; i++ {
		a := float64(i)*2.2 + xteS(seed, i+50)
		q := v3(math.Cos(a)*0.15, math.Sin(a)*0.13, 0)
		xteRock(m, q, 0.022, 0.018, seed+20+i, rc.Scale(0.9))
	}
	xteCrisp(m, k0)
	switch {
	case xteSnowy(p):
		xteTopTint(m, k0, 0.45, 0.9, hexc(0xf0f4fa))
	case xteMossy(p) && v%2 == 0:
		xteTopTint(m, k0, 0.5, 0.55, p.PlantA.Scale(0.8))
	case curPlanetFX().Detail == dtSand:
		xteTopTint(m, k0, 0.55, 0.35, p.Pal[3][0])
	}
}

func xteDdFern(m *Mesh, col RGB, seed int) {
	m.SetMat(MatLeaf)
	m.Begin(1)
	n := 6
	for i := 0; i < n; i++ {
		a := 2*math.Pi*float64(i)/float64(n) + 0.4*xteS(seed, i)
		d := v3(math.Cos(a), math.Sin(a), 0)
		sd := v3(-d.Y, d.X, 0)
		L := 0.2 + 0.07*xteH(seed, i+10)
		pk := 0.1 + 0.05*xteH(seed, i+20)
		rib := func(t float64) V3 {
			return d.Mul(L * t).Add(v3(0, 0, 0.01+pk*math.Sin(math.Pi*t*0.85)*(1-0.3*t)))
		}
		cc := col.Scale(0.8 + 0.3*xteH(seed, i+30))
		const k = 7
		for j := 0; j < k; j++ {
			t0, t1 := float64(j)/k, float64(j+1)/k
			p0, p1 := rib(t0), rib(t1)
			w := 0.045 * (1 - 0.8*t0)
			tone := cc.Scale(0.75 + 0.35*t0)
			for _, s := range []float64{-1, 1} {
				tip := lerp3(p0, p1, 0.8).Add(sd.Mul(s * w)).Add(d.Mul(w * 0.4)).Add(v3(0, 0, -w*0.35))
				m.Face(tone, p0, p1, tip)
			}
		}

		for j := 0; j < k; j++ {
			p0, p1 := rib(float64(j)/k), rib(float64(j+1)/k)
			s := sd.Mul(0.004)
			m.Face(cc.Scale(0.55), p0.Add(s), p0.Sub(s), p1.Sub(s), p1.Add(s))
		}
	}
}

func xteDdReeds(m *Mesh, col RGB, seed int) {
	m.SetMat(MatLeaf)
	m.Begin(1)
	for i := 0; i < 12; i++ {
		a := 2*math.Pi*float64(i)/12 + 0.5*xteS(seed, i)
		r := 0.01 + 0.05*xteH(seed, i+10)
		h := 0.22 + 0.13*xteH(seed, i+20)
		xteBlade(m, v3(math.Cos(a)*r, math.Sin(a)*r, 0), a, h, 0.007, 0.03+0.05*xteH(seed, i+30), col.Scale(0.85+0.3*xteH(seed, i+40)))
	}
	for i := 0; i < 2; i++ {
		a := float64(i)*3 + 0.6
		xteBlade(m, v3(0, 0, 0), a, 0.18, 0.02, 0.12, col.Scale(0.9))
	}
	brown := hexc(0x6a4a2a)
	for i := 0; i < 3; i++ {
		a := float64(i)*2.1 + xteS(seed, i+50)
		b := v3(math.Cos(a)*0.03, math.Sin(a)*0.03, 0)
		h := 0.28 + 0.06*xteH(seed, i+60)
		top := b.Add(v3(math.Cos(a)*0.02, math.Sin(a)*0.02, h))
		xteBlade(m, b, a, h+0.06, 0.003, 0.02, col.Scale(1.05))
		xtePrism(m, top.Sub(v3(0, 0, 0.02)), v3(math.Cos(a)*0.1, math.Sin(a)*0.1, 1), 0.075, 0.013, 0.2, 6, brown, false)
	}
}

func xteDdWreck(m *Mesh, seed, v int) {
	burnt, rust := hexc(0x3a3430), hexc(0x553e2e)
	paint := hexc(0x5a5a42)
	if p := curPlanet; p != nil && curPlanetFX().Detail == dtSnow {
		paint = hexc(0x8a8e90)
	}
	W := WorldFrame()
	xteScorch(m, 0.24, 0.17, seed)
	m.SetMat(MatPaint)
	m.Begin(1)
	hull := W.At(0, 0, 0.05).Roll(0.08 * xteS(seed, 1))
	m.BevelBox(hull, 0.16, 0.085, 0.04, 0.014, burnt.Mix(paint, 0.35), paint.Mix(burnt, 0.45))
	m.BevelBox(hull.At(0.11, 0, 0.03).Pitch(0.35), 0.05, 0.07, 0.018, 0.008, burnt, burnt.Scale(1.15))
	m.SetMat(MatMetal)
	for _, s := range []float64{-1, 1} {
		prof := [][2]float64{{-0.18, 0.0}, {0.17, 0.0}, {0.2, 0.05}, {0.15, 0.075}, {-0.17, 0.075}, {-0.2, 0.04}}
		m.Extrude(W.At(0, s*0.1, 0), prof, -0.016, 0.016, 0.004, rust.Scale(0.8), burnt.Scale(0.9))
		for k := 0; k < 4; k++ {
			x := -0.13 + float64(k)*0.085
			m.Stud(v3(x, s*0.117, 0.03), v3(0, s, 0), 0.02, 0.008, burnt.Scale(0.7))
		}
	}
	m.SetMat(MatPaint)
	m.Begin(2)
	tur := W.At(-0.03, 0.03, 0.125).Yaw(0.7 + 0.3*xteS(seed, 2)).Roll(0.3).Pitch(0.1)
	m.BevelBox(tur, 0.065, 0.055, 0.026, 0.012, burnt.Mix(paint, 0.25), paint.Mix(burnt, 0.5))
	m.SetMat(MatMetal)
	m.Tube(tur.P(0.06, 0, 0), tur.P(0.22, 0, -0.05), 0.012, 6, burnt.Scale(0.8))
	m.Stud(tur.P(-0.02, 0.02, 0.026), tur.Z, 0.016, 0.008, burnt)
	if v%2 == 0 {
		m.Wheel(W.At(0, 0, 0).Roll(math.Pi/2), v3(0.04, -0.19, 0.012), 0.034, 0.018, 8, burnt.Scale(0.8), rust)
	}

	for k := 0; k < 3; k++ {
		x := -0.1 + 0.08*float64(k)
		m.Groove(hull.P(x, 0.086, 0.03), hull.P(x+0.01, 0.086, -0.03), hull.Y, 0.008, rust)
	}
}

func xteScorch(m *Mesh, rx, ry float64, seed int) {
	m.SetMat(MatFlat)
	m.Begin(0).NoShad = true
	var pts []V3
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		k := 0.7 + 0.3*xteH(seed, i+11)
		pts = append(pts, v3(math.Cos(a)*rx*k, math.Sin(a)*ry*k, 0.003))
	}
	m.Face(hexc(0x1e1a16), pts...)
	m.cur.F[len(m.cur.F)-1].Alpha = 0.4
}

func xteDdCrates(m *Mesh, seed, v int) {
	cols := []RGB{hexc(0x6a6a5a), hexc(0x7a5a3a), hexc(0x4a5a6a), hexc(0x8a7a3a)}
	W := WorldFrame()
	n := 2 + v%2
	for i := 0; i < n; i++ {
		c := cols[(v+i)%4]
		s := 0.055 + 0.02*xteH(seed, i)
		x, y, z := -0.07+0.12*float64(i), 0.05*float64(i%2)-0.02, 0.0
		if i == 2 {
			x, y, z = -0.01, 0.02, 0.11+0.012
			s *= 0.85
		}
		f := W.At(x, y, z+s).Yaw(0.25 * xteS(seed, i+5))
		m.SetMat(MatPaint)
		m.Begin(1 + i)
		m.BevelBox(f, s, s*0.9, s, s*0.12, c, c.Scale(1.12))
		m.SetMat(MatMetal)
		dk := c.Scale(0.55)
		for _, sx := range []float64{-1, 1} {
			m.BevelBox(f.At(sx*s*0.82, 0, 0), s*0.07, s*0.93, s*1.02, s*0.03, dk, dk.Scale(1.2))
		}

		for _, ax := range []struct {
			n    V3
			u, w V3
			d    float64
		}{{f.X, f.Y, f.Z, s * 1.003}, {f.Y, f.X, f.Z, s * 0.903}} {
			o := f.O.Add(ax.n.Mul(ax.d))
			k := s * 0.7
			m.Groove(o.Add(ax.u.Mul(-k)).Add(ax.w.Mul(-k)), o.Add(ax.u.Mul(k)).Add(ax.w.Mul(k)), ax.n, s*0.08, dk)
			m.Groove(o.Add(ax.u.Mul(-k)).Add(ax.w.Mul(k)), o.Add(ax.u.Mul(k)).Add(ax.w.Mul(-k)), ax.n, s*0.08, dk)
		}
		if i == 0 {
			o := f.O.Add(f.X.Mul(s * 1.004))
			for k := 0; k < 4; k++ {
				cc := hexc(0xd8b020)
				if k%2 == 1 {
					cc = hexc(0x222018)
				}
				a := -s*0.6 + float64(k)*s*0.3
				m.Face(cc, o.Add(f.Y.Mul(a)).Add(f.Z.Mul(-s*0.95)), o.Add(f.Y.Mul(a+s*0.3)).Add(f.Z.Mul(-s*0.95)),
					o.Add(f.Y.Mul(a+s*0.3+s*0.15)).Add(f.Z.Mul(-s*0.7)), o.Add(f.Y.Mul(a+s*0.15)).Add(f.Z.Mul(-s*0.7)))
			}
		}
	}
	if v >= 2 {
		m.SetMat(MatPaint)
		m.Begin(5)
		b := v3(0.1, -0.11, 0)
		bc := hexc(0x8a3a2a)
		m.LatheAxis(b, v3(0, 0, 1), 0.11, [][2]float64{{0, 0.034}, {0.06, 0.037}, {0.94, 0.037}, {1, 0.032}}, 8, bc, true)
		m.SetMat(MatMetal)
		for _, z := range []float64{0.035, 0.075} {
			m.LatheAxis(b.Add(v3(0, 0, z)), v3(0, 0, 1), 0.006, [][2]float64{{0, 0.039}, {1, 0.039}}, 8, bc.Scale(0.6), false)
		}
	}
}

func xteDdPipe(m *Mesh, seed, v int) {
	c := hexc(0x6a6660)
	if fd := curPlanetFX().Detail; fd == dtRubble || fd == dtSand {
		c = hexc(0x6a5440)
	}
	m.SetMat(MatMetal)
	m.Begin(1)
	a, b := v3(-0.24, 0, 0.03), v3(0.24, 0, 0.03)
	m.LatheAxis(a, v3(1, 0, 0), 0.48, [][2]float64{{0, 0.05}, {1, 0.05}}, 8, c, true)
	for _, t := range []float64{0.22, 0.78} {
		q := lerp3(a, b, t)
		m.LatheAxis(q.Sub(v3(0.012, 0, 0)), v3(1, 0, 0), 0.024, [][2]float64{{0, 0.064}, {1, 0.064}}, 8, c.Scale(0.75), true)
		for k := 0; k < 8; k++ {
			ang := float64(k)*math.Pi/4 + math.Pi/8
			d := v3(0, math.Cos(ang), math.Sin(ang))
			if d.Z < -0.3 {
				continue
			}
			m.Stud(q.Add(v3(0.013, 0, 0)).Add(d.Mul(0.055)), v3(1, 0, 0), 0.006, 0.006, c.Scale(1.15))
		}
	}
	if v%2 == 0 {
		top := v3(0.02, 0, 0.08)
		m.Tube(top.Sub(v3(0, 0, 0.01)), top.Add(v3(0, 0, 0.05)), 0.01, 6, c.Scale(0.8))
		m.Torus(top.Add(v3(0, 0, 0.05)), v3(0, 0, 1), 0.035, 0.006, 8, 4, hexc(0x9a3a2a))
		for k := 0; k < 3; k++ {
			ang := float64(k) * 2 * math.Pi / 3
			m.Tube(top.Add(v3(0, 0, 0.05)), top.Add(v3(math.Cos(ang)*0.035, math.Sin(ang)*0.035, 0.05)), 0.004, 4, hexc(0x9a3a2a))
		}
	}
	m.SetMat(MatScrap)
	m.Begin(2)
	for k := 0; k < 3; k++ {
		x := -0.15 + 0.13*float64(k) + 0.03*xteS(seed, k)
		m.Groove(v3(x, 0.035, 0.068), v3(x+0.03, 0.05, 0.035), v3(0, 0.6, 0.8), 0.02, hexc(0x7a4a28))
	}
}

func xteDdBones(m *Mesh, seed, v int) {
	bone := hexc(0xd8ccb0)
	if curPlanetFX().Detail == dtVolcano {
		bone = hexc(0x8a8070)
	}
	m.SetMat(MatSkin)
	m.Begin(1)
	W := WorldFrame()
	for i := 0; i < 7; i++ {
		x := -0.22 + 0.065*float64(i)
		m.BevelBox(W.At(x, 0, 0.025+0.006*math.Sin(float64(i))).Yaw(0.1*xteS(seed, i)), 0.022, 0.026, 0.02, 0.008, bone.Scale(0.92), bone)
		m.Face(bone.Scale(0.95), v3(x-0.012, 0, 0.044), v3(x+0.012, 0, 0.044), v3(x, 0, 0.07))
	}
	for i := 0; i < 4; i++ {
		x := -0.14 + 0.075*float64(i)
		for _, d := range []float64{-1, 1} {
			hgt := 0.15 - 0.02*float64(i) + 0.02*xteS(seed, i*2+int(d+1))
			pts := []V3{v3(x, d*0.02, 0.035), v3(x+0.01, d*0.1, hgt*0.95), v3(x+0.025, d*0.16, hgt*0.55), v3(x+0.035, d*0.18, -0.01)}
			if i == 3 && d > 0 && v%2 == 1 {
				pts = pts[:3]
			}
			xteTube(m, pts, 3, 0.012, 0.006, 5, 0, bone.Scale(0.95+0.05*float64(i%2)))
		}
	}
	if v%2 == 0 {
		f := W.At(0.25, 0, 0.04).Yaw(0.3).Pitch(0.15)
		m.LoftF(f, []float64{-0.03, 0.0, 0.05, 0.09}, [][][2]float64{secOctC(0.06, 0.05, 0.016), secOctC(0.075, 0.07, 0.02), secOctC(0.05, 0.045, 0.015), secOctC(0.025, 0.02, 0.008)}, bone, true)
		m.SetMat(MatFlat)
		for _, s := range []float64{-1, 1} {
			e := f.P(0.02, s*0.032, 0.012)
			m.Face(hexc(0x2a2018), e.Add(f.Z.Mul(0.01)), e.Add(f.X.Mul(0.012)), e.Add(f.Z.Mul(-0.008)), e.Add(f.X.Mul(-0.01)))
		}
		m.SetMat(MatSkin)
		for _, s := range []float64{-1, 1} {
			b := f.P(-0.01, s*0.03, 0.025)
			xteHorn(m, []V3{b, b.Add(v3(-0.03, s*0.05, 0.05)), b.Add(v3(-0.08, s*0.06, 0.07))}, 0.011, bone.Scale(0.85))
		}
	}
}

func xteDdRuin(m *Mesh, p *Planet, seed, v int) {
	st := hexc(0x9a948a)
	if p != nil {
		st = p.Pal[2][0].Mix(hexc(0xa8a498), 0.6)
	}
	m.SetMat(MatCut)
	m.Begin(1)
	W := WorldFrame()
	m.BevelBox(W.At(0, 0, 0.025), 0.085, 0.085, 0.025, 0.008, st.Scale(0.9), st)
	H := 0.22 + 0.14*xteH(seed, 1)
	xteFluted(m, v3(0, 0, 0.05), H, 0.058, seed, st)

	m.Begin(2)
	k0 := len(m.cur.F)
	xteFluted(m, v3(0, 0, 0), 0.13, 0.052, seed+3, st.Scale(0.95))
	for i := k0; i < len(m.cur.F); i++ {
		f := &m.cur.F[i]
		for j, q := range f.P {
			f.P[j] = v3(0.1+q.Z, -0.1+q.Y, 0.05+q.X*0.9)
		}
	}
	m.SetMat(MatRock)
	m.Begin(3)
	k1 := len(m.cur.F)
	for i := 0; i < 3; i++ {
		a := float64(i)*2.3 + 1 + xteS(seed, i+20)
		xteRock(m, v3(math.Cos(a)*0.15, math.Sin(a)*0.13, 0), 0.03, 0.025, seed+i+30, st.Scale(0.85))
	}
	xteCrisp(m, k1)
	if v == 1 && xteMossy(p) {
		xteTopTint(m, 0, 0.6, 0.4, p.PlantA.Scale(0.8))
	}
}

func xteFluted(m *Mesh, b V3, H, r float64, seed int, col RGB) {
	n := 16
	var bot, top []V3
	for j := 0; j < n; j++ {
		a := 2 * math.Pi * float64(j) / float64(n)
		rr := r
		if j%2 == 1 {
			rr *= 0.86
		}
		bot = append(bot, b.Add(v3(math.Cos(a)*rr, math.Sin(a)*rr, 0)))
		z := H * (0.82 + 0.18*xteH(seed, j+3))
		top = append(top, b.Add(v3(math.Cos(a)*rr*0.98, math.Sin(a)*rr*0.98, z)))
	}
	for j := 0; j < n; j++ {
		k := (j + 1) % n
		m.Face(col.Scale(0.9+0.12*float64(j%2)), bot[j], bot[k], top[k], top[j])
	}
	ctr := b.Add(v3(0.01*xteS(seed, 40), 0.01*xteS(seed, 41), H*0.88))
	for j := 0; j < n; j++ {
		k := (j + 1) % n
		m.Face(col.Scale(1.05), top[j], top[k], ctr)
	}
}

func xteDdShards(m *Mesh, p *Planet, seed int) {
	c := hexc(0x80d0ff)
	if p != nil {
		c = p.Crystal
	}
	glow := true
	fd := curPlanetFX().Detail
	switch {
	case fd == dtVolcano:
		c, glow = hexc(0x2a2630), false
	case fd == dtSnow || fd == dtIce:
		c, glow = hexc(0xc8e0f0), false
	}
	m.SetMat(MatRock)
	m.Begin(1)
	k0 := len(m.cur.F)
	xteRock(m, v3(0, 0, 0), 0.06, 0.03, seed, xteRockCol(p).Scale(0.8))
	xteCrisp(m, k0)
	m.SetMat(MatCrystal)
	m.Begin(2)
	n := 4 + seed%2
	for i := 0; i < n; i++ {
		a := 2*math.Pi*float64(i)/float64(n) + xteS(seed, i)*0.5
		d := v3(math.Cos(a)*0.45, math.Sin(a)*0.45, 1)
		L := 0.1 + 0.12*xteH(seed, i+10)
		if i == 0 {
			d, L = v3(0.1, 0.05, 1), 0.2+0.06*xteH(seed, 3)
		}
		xtePrism(m, v3(math.Cos(a)*0.025, math.Sin(a)*0.025, 0.015), d, L, 0.022+0.012*xteH(seed, i+20), 0.3, 5, c.Scale(0.85+0.3*xteH(seed, i+30)), glow)
	}
	if fd == dtVolcano {
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff7020), v3(0.02, 0.01, 0.03), 0.012)
	}
}

func xteDdVent(m *Mesh, seed, v int) {
	glow := hexc(0xffa040)
	if curPlanetFX().Detail == dtDeck {
		glow = hexc(0x80c0ff)
	}
	rim := hexc(0x4a4844)
	W := WorldFrame()
	up := W.Pitch(math.Pi / 2)
	m.SetMat(MatMetal)
	m.Begin(1)

	outer := []float64{0.13, 0.115, 0.1}
	zs := []float64{0, 0.03, 0.04}
	n := 8
	ring := func(r, z float64) []V3 {
		out := make([]V3, n)
		for j := 0; j < n; j++ {
			a := 2*math.Pi*float64(j)/float64(n) + math.Pi/8
			out[j] = v3(math.Cos(a)*r, math.Sin(a)*r, z)
		}
		return out
	}
	rs := [][]V3{ring(outer[0], zs[0]), ring(outer[1], zs[1]), ring(outer[2], zs[2]), ring(0.075, zs[2]), ring(0.075, 0.012)}
	for i := 0; i+1 < len(rs); i++ {
		for j := 0; j < n; j++ {
			k := (j + 1) % n
			cc := rim.Scale(0.9 + 0.15*float64(i%2))
			m.Face(cc, rs[i][j], rs[i][k], rs[i+1][k], rs[i+1][j])
		}
	}
	m.SetMat(MatFlat)
	m.Glow(glow, ring(0.076, 0.012)...)
	m.SetMat(MatGrate)
	m.Begin(2)
	for k := -2; k <= 2; k++ {
		y := float64(k) * 0.028
		half := math.Sqrt(math.Max(0, 0.075*0.075-y*y)) * 0.98
		m.BevelBox(up.At(0.03, y, 0).Yaw(0), 0.006, 0.006, half, 0.002, rim.Scale(0.7), rim.Scale(0.85))
	}
	m.SetMat(MatMetal)
	for j := 0; j < n; j++ {
		a := 2*math.Pi*float64(j)/float64(n) + math.Pi/8
		q := v3(math.Cos(a)*0.088, math.Sin(a)*0.088, 0.04)
		if q.X+q.Y < -0.08 {
			continue
		}
		m.Stud(q, v3(0, 0, 1), 0.007, 0.006, rim.Scale(1.2))
	}
	if v%2 == 1 {
		m.LatheAxis(v3(0.1, 0, 0.02), v3(1, 0.3, 0).Norm(), 0.12, [][2]float64{{0, 0.022}, {1, 0.022}}, 6, rim.Scale(1.1), true)
	}
}

func xteDdDebris(m *Mesh, p *Planet, seed int) {
	ore := hexc(0x707070)
	if p != nil {
		ore = p.Ore
	}
	c := ore.Mix(hexc(0x6a6460), 0.6)
	m.SetMat(MatScrap)
	m.Begin(1)
	for i := 0; i < 3; i++ {
		a := float64(i)*2.1 + xteS(seed, i)*0.6
		cx, cy := math.Cos(a)*0.1, math.Sin(a)*0.09
		u := v3(math.Cos(a+1.2), math.Sin(a+1.2), 0)
		w := v3(-u.Y, u.X, 0)
		s := 0.05 + 0.025*xteH(seed, i+5)
		fold := 0.03 + 0.03*xteH(seed, i+9)
		o := v3(cx, cy, 0.004)
		p0, p1 := o.Add(u.Mul(-s)).Add(w.Mul(-s*0.7)), o.Add(u.Mul(s)).Add(w.Mul(-s*0.6))
		p2, p3 := o.Add(u.Mul(s*0.9)).Add(v3(0, 0, fold)), o.Add(u.Mul(-s*0.8)).Add(v3(0, 0, fold))
		p4, p5 := o.Add(u.Mul(s*0.7)).Add(w.Mul(s*0.8)).Add(v3(0, 0, fold*0.3)), o.Add(u.Mul(-s*0.75)).Add(w.Mul(s*0.7))
		cc := c.Scale(0.8 + 0.35*xteH(seed, i+12))
		m.Face(cc, p0, p1, p2, p3)
		m.Face(cc.Scale(1.12), p3, p2, p4, p5)
	}

	m.SetMat(MatMetal)
	m.Begin(2)
	f := FrameAlong(v3(-0.16, 0.04, 0.0), v3(0.12, -0.02, 0.07), v3(0, 0, 1))
	prof := [][2]float64{{-0.016, -0.012}, {0.016, -0.012}, {0.016, -0.007}, {0.004, -0.007}, {0.004, 0.007}, {0.016, 0.007}, {0.016, 0.012}, {-0.016, 0.012}, {-0.016, 0.007}, {-0.004, 0.007}, {-0.004, -0.007}, {-0.016, -0.007}}
	g := Frame{f.O, f.Y, f.X, f.Z}
	m.Extrude(g, prof, 0, 0.29, 0.002, c.Scale(0.75), c.Scale(0.9))
	m.SetMat(MatFlat)
	xteTube(m, []V3{v3(0.05, 0.08, 0.005), v3(0.1, 0.12, 0.04), v3(0.15, 0.1, 0.01)}, 4, 0.004, 0.004, 4, 0, hexc(0x2a2a2a))
	m.GlowDot(hexc(0x80c0ff), v3(0.15, 0.1, 0.012), 0.006)
}

func xteDdPods(m *Mesh, p *Planet, seed int) {
	c := hexc(0xa06080)
	cry := hexc(0x80d0ff)
	if p != nil {
		c = p.PlantB.Mix(p.PlantA, 0.4)
		cry = p.Crystal
	}
	m.SetMat(MatSkin)
	m.Begin(1)
	xteBlob(m, v3(0, 0, 0.0), 0.11, 0.1, 0.035, 2, 7, 0.3, seed, c.Scale(0.7), 0.4, 0.08)
	for i := 0; i < 3; i++ {
		a := float64(i)*2.1 + xteS(seed, i)*0.4
		b := v3(math.Cos(a)*0.055, math.Sin(a)*0.055, 0.01)
		L := 0.12 + 0.07*xteH(seed, i+10)
		d := v3(math.Cos(a)*0.25, math.Sin(a)*0.25, 1).Norm()
		f := FrameAlong(b, b.Add(d), v3(0.3, 0.2, 0.9))
		R := 0.03 + 0.01*xteH(seed, i+20)
		sec := func(k float64) [][2]float64 {
			out := make([][2]float64, 6)
			for j := 0; j < 6; j++ {
				an := float64(j) * math.Pi / 3
				rr := k
				if j%2 == 1 {
					rr *= 0.78
				}
				out[j] = [2]float64{math.Cos(an) * rr, math.Sin(an) * rr}
			}
			return out
		}
		m.LoftF(f, []float64{0, L * 0.3, L * 0.65, L}, [][][2]float64{sec(R * 0.5), sec(R), sec(R * 0.85), sec(R * 0.2)}, c.Scale(0.9+0.25*xteH(seed, i+30)), true)
		m.SetMat(MatFlat)
		m.GlowDot(cry, f.P(L+0.006, 0, 0), 0.012)
		m.SetMat(MatSkin)
	}
}
