package main

import (
	"math"
)

func (b *fleBS) mass(m *Mesh, cx, cy, w, d, h float64, o fleHO) float64 {
	switch b.Fac {
	case fleAshland:
		return b.spikeKeep(m, cx, cy, w, d, h, o)
	case fleIronvale:
		return b.ironKeep(m, cx, cy, w, d, h, o)
	}
	top := b.hall(m, cx, cy, w, d, h, o)
	if b.Fac == fleAng && b.Age >= 1 {
		b.ice(m, cx+w/2+0.06, cy-d/2-0.04, 0.16+0.03*float64(b.Age), 3)
	}
	return top
}

func (b *fleBS) spikeKeep(m *Mesh, cx, cy, w, d, h float64, o fleHO) float64 {
	z0 := 0.06
	a := float64(b.Age)
	m.SetMat(MatCut)
	fleBlk(m, cx, cy, z0-0.02, z0+0.08, w+0.14, d+0.14, w+0.08, d+0.08, b.Stone2.Scale(0.8), b.Stone2.Scale(0.9))
	tp := 0.2
	w1, d1 := w*(1-tp), d*(1-tp)
	zt := z0 + h
	m.SetMat(MatStone)
	fleBlk(m, cx, cy, z0+0.08, zt, w, d, w1, d1, b.Stone, b.Stone.Scale(1.1))
	if !dlteOff {
		b.wallSkin(m, cx, cy, w, d, w1, d1, z0+0.08, zt, false)
	}
	m.SetMat(MatMetal)
	zb := z0 + h*0.42
	wb, db := w*(1-tp*0.42)+0.02, d*(1-tp*0.42)+0.02
	fleBlk(m, cx, cy, zb, zb+0.07, wb+0.01, db+0.01, wb-0.01, db-0.01, b.Iron, b.Iron.Scale(1.1))
	for i := 0; i < int(d/0.22)+1; i++ {
		y := cy - d/2 + 0.11 + 0.22*float64(i)
		if math.Abs(y-cy) < 0.2 {
			continue
		}
		m.Rod(v3(cx+w/2+0.005, y, z0+0.1), v3(cx+w1/2+0.005, y, zt-0.02), 0.008, 0.008, 3, b.Iron.Scale(1.3))
	}
	for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
		out := v3(q[0], q[1], 0).Norm()
		base := v3(cx+q[0]*w/2, cy+q[1]*d/2, z0)
		f := Frame{base, out, v3(-out.Y, out.X, 0), v3(0, 0, 1)}
		fh := h*1.25 + 0.1*a
		m.SetMat(MatStone)
		m.Extrude(f, [][2]float64{{-0.12, 0}, {0.16, 0}, {0.04, fh * 0.55}, {0.02, fh}, {-0.08, fh * 0.7}}, -0.03, 0.03, 0.006, b.Stone.Scale(0.9), b.Stone.Scale(1.05))
		m.SetMat(MatMetal)
		tip := f.P(0.02, 0, fh)
		hk := tip.Add(out.Mul(0.1)).Add(v3(0, 0, 0.04))
		m.Rod(tip, hk, 0.018, 0.012, 4, b.Iron)
		xpcSpike(m, hk, hk.Add(out.Mul(0.05)).Add(v3(0, 0, -0.09)), 0.016, b.Iron.Scale(1.2))
		xpcSpike(m, f.P(0.1, 0, fh*0.3), f.P(0.24, 0, fh*0.36), 0.02, b.Iron)
	}
	dw := o.DoorW
	if dw == 0 {
		dw = math.Min(0.36, d*0.32)
	}
	if o.Door {
		b.door(m, v3(cx+w/2*(1-tp*0.1), cy, z0+0.08), 0, dw, math.Min(h*0.6, dw*1.7))
		if b.Age >= 1 {
			m.SetMat(MatFlat)
			m.Glow(b.Glow.Scale(0.8), v3(cx+w/2+0.08, cy-dw*0.9, 0.07), v3(cx+w/2+0.08, cy+dw*0.9, 0.07), v3(cx+w/2+0.14, cy+dw*0.9, 0.07), v3(cx+w/2+0.14, cy-dw*0.9, 0.07))
		}
	}
	zw := z0 + h*0.62
	for i := 0; i < int(d/0.4); i++ {
		y := cy - d/2 + 0.2 + 0.4*float64(i)
		if math.Abs(y-cy) < dw*0.7 {
			continue
		}
		b.win(m, v3(cx+w/2*(1-tp*0.62), y, zw), 0, 0.05, 0.16, true)
	}
	for i := 0; i < int(w/0.4); i++ {
		x := cx - w/2 + 0.2 + 0.4*float64(i)
		b.win(m, v3(x, cy+d/2*(1-tp*0.62), zw), 1, 0.05, 0.16, true)
	}
	b.parapet(m, cx, cy, w1, d1, zt)
	top := zt + 0.16
	if b.Age >= 1 {
		w2, d2, h2 := w1*0.62, d1*0.62, h*(0.45+0.05*a)
		m.SetMat(MatStone)
		fleBlk(m, cx-w1*0.08, cy, zt, zt+h2, w2, d2, w2*0.8, d2*0.8, b.Stone.Scale(0.95), b.Stone)
		b.parapet(m, cx-w1*0.08, cy, w2*0.8, d2*0.8, zt+h2)
		b.win(m, v3(cx-w1*0.08+w2*0.45, cy, zt+h2*0.5), 0, 0.045, 0.13, true)
		top = zt + h2 + 0.16
		if b.Age >= 2 {
			sh := h * (0.8 + 0.2*a)
			sx := cx - w1*0.08
			r := math.Min(w2, d2) * 0.3
			m.SetMat(MatStone)
			fleRingZ(m, sx, cy, []float64{zt + h2, zt + h2 + sh*0.5, zt + h2 + sh}, []float64{r, r * 0.6, 0.01}, 6, 0, b.Stone.Scale(0.85), false)
			for i := 0; i < 3; i++ {
				ang := float64(i)*2*math.Pi/3 + 0.3
				p0 := v3(sx+math.Cos(ang)*r*0.8, cy+math.Sin(ang)*r*0.8, zt+h2+sh*0.2)
				m.LoftF(FrameAlong(p0, p0.Add(v3(math.Cos(ang)*0.12, math.Sin(ang)*0.12, sh*0.45)), v3(math.Cos(ang), math.Sin(ang), 0)), []float64{0, sh * 0.46}, [][][2]float64{secOctC(0.08, 0.06, 0.015), secOctC(0.004, 0.004, 0)}, b.Stone.Scale(0.8), true)
			}
			m.SetMat(MatFlat)
			m.GlowDot(b.Glow, v3(sx, cy, zt+h2+sh*0.55), r*0.35)
			top = zt + h2 + sh
		}
	}
	return top
}

func (b *fleBS) ironKeep(m *Mesh, cx, cy, w, d, h float64, o fleHO) float64 {
	z0 := 0.06
	a := float64(b.Age)
	black := b.Stone.Scale(0.85)
	m.SetMat(MatCut)
	fleBlk(m, cx, cy, z0-0.02, z0+0.08, w+0.1, d+0.1, w+0.06, d+0.06, b.Stone2.Scale(0.8), b.Stone2.Scale(0.9))
	hl := h
	if b.Age >= 1 {
		hl = h * 0.62
	}
	z1 := z0 + hl
	w1, d1 := w*0.96, d*0.96
	fleBlk(m, cx, cy, z0+0.08, z1, w, d, w1, d1, black, black.Scale(1.1))
	if !dlteOff {
		b.joints(m, cx, cy, w, d, w1, d1, z0+0.08, z1, 0.09, 0.2, black.Scale(0.55))
	}
	for i := 0; i < int(d/0.2); i++ {
		y := cy - d/2 + 0.1 + 0.2*float64(i)
		fleBlk(m, cx+w/2+0.012, y, z0+0.1, z1-0.02, 0.03, 0.04, 0.02, 0.03, black.Scale(1.15), black.Scale(1.2))
	}
	for i := 0; i < int(w/0.2); i++ {
		x := cx - w/2 + 0.1 + 0.2*float64(i)
		fleBlk(m, x, cy+d/2+0.012, z0+0.1, z1-0.02, 0.04, 0.03, 0.03, 0.02, black.Scale(1.15), black.Scale(1.2))
	}
	m.SetMat(MatCut)
	saw := func(p0, p1, nrm V3) {
		l := p1.Sub(p0).Len()
		n := int(l / 0.09)
		dir := p1.Sub(p0).Norm()
		for i := 0; i < n; i++ {
			q := p0.Add(dir.Mul((float64(i) + 0.5) * l / float64(n))).Add(nrm.Mul(0.012))
			hw := l / float64(n) * 0.45
			m.Face(black.Scale(1.25), q.Add(dir.Mul(-hw)), q.Add(dir.Mul(hw)), q.Add(v3(0, 0, 0.09)))
		}
	}
	saw(v3(cx+w1/2, cy-d1/2, z1), v3(cx+w1/2, cy+d1/2, z1), v3(1, 0, 0))
	saw(v3(cx-w1/2, cy+d1/2, z1), v3(cx+w1/2, cy+d1/2, z1), v3(0, 1, 0))
	saw(v3(cx-w1/2, cy-d1/2, z1), v3(cx+w1/2, cy-d1/2, z1), v3(0, -1, 0))
	saw(v3(cx-w1/2, cy-d1/2, z1), v3(cx-w1/2, cy+d1/2, z1), v3(-1, 0, 0))
	dw := o.DoorW
	if dw == 0 {
		dw = math.Min(0.36, d*0.32)
	}
	if o.Door {
		b.door(m, v3(cx+w/2+0.012, cy, z0+0.08), 0, dw, math.Min(hl*0.8, dw*1.6))
	}
	for i := 0; i < int(d/0.45); i++ {
		y := cy - d/2 + 0.22 + 0.45*float64(i)
		if math.Abs(y-cy) < dw*0.7 {
			continue
		}
		b.win(m, v3(cx+w/2+0.012, y, z0+hl*0.5), 0, 0.05, math.Min(0.18, hl*0.3), b.Age >= 2)
	}
	if b.Age == 0 {
		return b.roof(m, cx, cy, w1+0.02, d1+0.02, z1, 0)
	}
	hu := h * 0.38
	wu, du := w1*0.9+0.04, d1*0.9+0.04
	m.SetMat(MatPlank)
	fleBlk(m, cx-0.02, cy, z1+0.09, z1+0.09+hu, wu, du, wu, du, b.Wood, b.Wood.Scale(1.1))
	m.SetMat(MatMetal)
	for _, z := range []float64{z1 + 0.12, z1 + 0.09 + hu*0.55, z1 + 0.06 + hu} {
		fleBlk(m, cx-0.02, cy, z, z+0.03, wu+0.02, du+0.02, wu+0.02, du+0.02, b.Iron, b.Iron.Scale(1.15))
	}
	for i := 0; i < int(du/0.25)+1; i++ {
		y := cy - du/2 + 0.04 + float64(i)*(du-0.08)/math.Max(1, float64(int(du/0.25)))
		m.Face(b.Iron, v3(cx-0.02+wu/2+0.004, y-0.012, z1+0.1), v3(cx-0.02+wu/2+0.004, y+0.012, z1+0.1), v3(cx-0.02+wu/2+0.004, y+0.012, z1+0.09+hu), v3(cx-0.02+wu/2+0.004, y-0.012, z1+0.09+hu))
	}
	b.win(m, v3(cx-0.02+wu/2+0.005, cy, z1+0.09+hu*0.3), 0, 0.06, hu*0.45, true)
	zr := z1 + 0.09 + hu + 0.03
	fleBlk(m, cx-0.02, cy, zr-0.03, zr, wu+0.06, du+0.06, wu+0.06, du+0.06, b.Iron.Scale(0.9), b.Iron)
	top := zr
	gr := math.Min(0.22, du*0.22)
	sn := v3(cx-wu*0.15, cy+du*0.2, zr+gr+0.02)
	b.wheel(m, sn, v3(1, 0, 0), gr)
	m.SetMat(MatMetal)
	for i := 0; i < 10; i++ {
		ang := float64(i) * math.Pi / 5
		d0 := v3(0, math.Cos(ang), math.Sin(ang))
		m.BevelBox(FrameAlong(sn.Add(d0.Mul(gr)), sn.Add(d0.Mul(gr+0.04)), v3(1, 0, 0)).At(0.02, 0, 0), 0.02, 0.012, 0.02, 0.004, b.Iron.Scale(1.2), b.Iron.Scale(1.3))
	}
	m.Rod(sn.Add(v3(0, 0, -gr)), v3(sn.X, sn.Y, zr), 0.02, 0.02, 4, b.Iron)
	m.Rod(v3(cx+wu*0.2, cy-du*0.3, zr), v3(cx+wu*0.2, cy-du*0.3, zr+0.1), 0.03, 0.03, 6, b.Iron.Scale(1.1))
	m.Rod(v3(cx+wu*0.2, cy-du*0.3, zr+0.1), v3(cx-wu*0.2, cy-du*0.3, zr+0.1), 0.03, 0.03, 6, b.Iron.Scale(1.1))
	if b.Age >= 2 {
		b.chimney(m, cx-wu*0.3, cy-du*0.3, zr, 0.07, 0.45+0.1*a)
		top = zr + 0.45 + 0.1*a
	}
	if b.Age >= 3 {
		m.SetMat(MatCut)
		for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			p0 := v3(cx+q[0]*w1/2, cy+q[1]*d1/2, z1)
			p1 := p0.Add(v3(q[0]*0.06, q[1]*0.06, hu+0.35))
			m.LoftF(FrameAlong(p0, p1, v3(q[0], q[1], 0)), []float64{0, p1.Sub(p0).Len()}, [][][2]float64{secOctC(0.1, 0.09, 0.02), secOctC(0.005, 0.005, 0)}, black.Scale(1.1), true)
		}
		top = math.Max(top, z1+hu+0.35)
	}
	return top
}

func (b *fleBS) ice(m *Mesh, x, y, s float64, n int) {
	m.SetMat(MatCrystal)
	for i := 0; i < n; i++ {
		ang := float64(i)*2.3 + 0.4
		p := v3(x+math.Cos(ang)*s*0.25, y+math.Sin(ang)*s*0.25, 0.05)
		hgt := s * (1.4 - 0.3*float64(i%3))
		q := p.Add(v3(math.Cos(ang)*s*0.3, math.Sin(ang)*s*0.3, hgt))
		m.LoftF(FrameAlong(p, q, v3(1, 0, 0)), []float64{0, hgt * 0.75, hgt}, [][][2]float64{secOctC(s*0.28, s*0.24, s*0.07), secOctC(s*0.2, s*0.17, s*0.05), secOctC(0.004, 0.004, 0)}, hexc(0xb8dce8).Scale(0.9+0.08*float64(i%2)), true)
	}
}

func (b *fleBS) shed(m *Mesh, cx, cy, w, d, h float64, lean bool) float64 {
	m.SetMat(MatBark)
	for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}, {0, 1}, {0, -1}} {
		hh := h
		if lean && q[0] > 0 {
			hh = h * 0.75
		}
		m.Rod(v3(cx+q[0]*w/2, cy+q[1]*d/2, 0.05), v3(cx+q[0]*w/2, cy+q[1]*d/2, 0.05+hh), 0.025, 0.022, 5, b.Wood.Scale(0.85))
	}
	for _, s := range []float64{-1, 1} {
		hh0, hh1 := h, h
		if lean {
			hh1 = h * 0.75
		}
		m.Rod(v3(cx-w/2, cy+s*d/2, 0.05+hh0), v3(cx+w/2, cy+s*d/2, 0.05+hh1), 0.02, 0.02, 4, b.Wood.Scale(0.8))
	}
	if !lean {
		return b.roof(m, cx, cy, w+0.04, d+0.04, 0.05+h, 0)
	}
	m.SetMat(b.RM)
	rc := b.Roof
	if b.Fac == fleGob {
		m.SetMat(MatFur)
	}
	f := Frame{v3(cx, cy, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.Extrude(f, [][2]float64{{-w/2 - 0.08, 0.05 + h + 0.02}, {w/2 + 0.1, 0.05 + h*0.75 - 0.03}, {w/2 + 0.1, 0.05 + h*0.75}, {-w/2 - 0.08, 0.05 + h + 0.05}}, -d/2-0.06, d/2+0.06, 0.004, rc, rc.Scale(0.85))
	if b.Fac == fleAshland {
		b.spikes(m, v3(cx+w/2+0.1, cy-d/2, 0.05+h*0.75), v3(cx+w/2+0.1, cy+d/2, 0.05+h*0.75), v3(1, 0, 0.3).Norm(), 4, 0.18, false)
	}
	return 0.05 + h + 0.05
}

func (b *fleBS) drillYard(m *Mesh, x0, y0, x1, y1 float64) {
	m.SetMat(MatGround)
	fleBlk(m, (x0+x1)/2, (y0+y1)/2, 0.05, 0.07, x1-x0, y1-y0, x1-x0, y1-y0, hexc(0x4a3e32), hexc(0x5a4c3c))
	for i := 0; i < 3; i++ {
		x, y := x0+(x1-x0)*0.35, y0+(y1-y0)*(0.2+0.3*float64(i))
		m.SetMat(MatBark)
		m.Rod(v3(x, y, 0.07), v3(x, y, 0.55), 0.02, 0.018, 5, b.Wood)
		m.Rod(v3(x, y-0.12, 0.42), v3(x, y+0.12, 0.42), 0.014, 0.014, 4, b.Wood)
		m.SetMat(MatCloth)
		m.Ellipsoid(v3(x, y, 0.3), v3(x, y, 0.5), 0.07, 6, hexc(0x8a7a58))
	}
	m.SetMat(MatBark)
	rx := x0 + (x1-x0)*0.8
	m.Rod(v3(rx, y0+0.1, 0.07), v3(rx, y0+0.1, 0.45), 0.014, 0.014, 4, b.Wood)
	m.Rod(v3(rx, y1-0.1, 0.07), v3(rx, y1-0.1, 0.45), 0.014, 0.014, 4, b.Wood)
	m.Rod(v3(rx, y0+0.1, 0.4), v3(rx, y1-0.1, 0.4), 0.012, 0.012, 4, b.Wood)
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		y := y0 + 0.2 + float64(i)*(y1-y0-0.4)/3
		m.Rod(v3(rx-0.02, y, 0.08), v3(rx+0.02, y, 0.62), 0.007, 0.007, 3, b.Wood.Scale(0.7))
		xpcSpike(m, v3(rx+0.02, y, 0.6), v3(rx+0.025, y, 0.72), 0.018, b.Iron.Scale(1.4))
	}
	b.spikes(m, v3(x1, y0, 0.05), v3(x1, y1, 0.05), v3(1, 0, 0), int((y1-y0)/0.16), 0.3, b.Fac != fleAshland)
}

func fleRock(m *Mesh, p V3, r float64, col RGB, seed int) {
	if !dlteOff {
		dlteRock(m, p, r, col, seed)
		return
	}
	m.SetMat(MatRock)
	f := FrameAlong(p.Add(v3(0, 0, -r)), p.Add(v3(0.2*r*float64(seed%3-1), 0.15*r, r)), v3(1, 0, 0))
	j := func(i int) float64 {
		return 0.8 + 0.4*float64((seed*7+i*13)%5)/4
	}
	sec := func(k float64, o int) [][2]float64 {
		return [][2]float64{{-0.6 * r * k * j(o), -0.9 * r * k}, {0.5 * r * k, -r * k * j(o+1)}, {r * k * j(o+2), -0.1 * r * k}, {0.7 * r * k, 0.8 * r * k * j(o+3)}, {-0.3 * r * k, r * k}, {-r * k * j(o+4), 0.2 * r * k}}
	}
	m.LoftF(f, []float64{0, 0.5 * r, 1.3 * r, 2 * r}, [][][2]float64{sec(0.45, 0), sec(0.95, 1), sec(1.0, 2), sec(0.5, 3)}, col, true)
}

func fleWallSeg(m *Mesh, b *fleBS, f Frame, x0, l, h float64) {
	t := 0.16
	P := func(x, y, z float64) V3 {
		return f.P(x, y, z)
	}
	quad := func(c RGB, a, bb, cc, d V3) {
		m.Face(c, a, bb, cc, d)
	}
	if b.Fac == fleGob {
		m.SetMat(MatRock)
		for x := x0 + 0.06; x < l; x += 0.18 {
			fleRock(m, P(x, 0, 0.06), 0.09, b.Stone2, int(x*31))
		}
		m.SetMat(MatBark)
		n := int((l-x0)/0.085) + 1
		for i := 0; i < n; i++ {
			x := x0 + (l-x0)*(float64(i)+0.5)/float64(n)
			y := 0.02 * float64(i%2*2-1)
			top := h + 0.08*float64(i%3)
			m.Rod(P(x, y, 0.02), P(x, y, top-0.1), 0.045, 0.042, 6, b.Wood.Scale(0.85+0.1*float64(i%2)))
			m.Rod(P(x, y, top-0.1), P(x, y, top+0.04), 0.042, 0.004, 6, b.Wood.Mix(hexc(0xa08a68), 0.3))
		}
		for _, z := range []float64{h * 0.35, h * 0.7} {
			m.Rod(P(x0, -0.06, z), P(l, -0.06, z), 0.016, 0.016, 4, b.Wood.Scale(0.7))
			m.Rod(P(x0, 0.06, z), P(l, 0.06, z), 0.016, 0.016, 4, b.Wood.Scale(0.7))
		}
		if !dlteOff {
			dlteGobFence(m, b, f, x0, l, h)
			pltrGobWall(m, b, f, x0, l, h)
		}
		return
	}
	tp := 0.02
	if b.Fac == fleAshland {
		tp = 0.05
	}
	m.SetMat(b.SM)
	quad(b.Stone, P(x0, -t, 0), P(l, -t, 0), P(l, -t+tp, h), P(x0, -t+tp, h))
	quad(b.Stone, P(x0, t, 0), P(l, t, 0), P(l, t-tp, h), P(x0, t-tp, h))
	quad(b.Stone2, P(x0, -t+tp, h), P(l, -t+tp, h), P(l, t-tp, h), P(x0, t-tp, h))
	m.SetMat(MatCut)
	for _, s := range []float64{-1, 1} {
		quad(b.Stone2.Scale(0.9), P(x0, s*(t+0.02), 0), P(l, s*(t+0.02), 0), P(l, s*(t+0.02), 0.12), P(x0, s*(t+0.02), 0.12))
		quad(b.Stone2.Scale(1.1), P(x0, s*(t+0.02), 0.12), P(l, s*(t+0.02), 0.12), P(l, s*t, 0.14), P(x0, s*t, 0.14))
		quad(b.Stone2, P(x0, s*(t-tp+0.02), h-0.05), P(l, s*(t-tp+0.02), h-0.05), P(l, s*(t-tp+0.02), h), P(x0, s*(t-tp+0.02), h))
	}
	step := 0.13
	for x := x0 + step/2; x < l; x += step {
		i := int((x - x0) / step)
		switch b.Fac {
		case fleAshland:
			m.SetMat(MatMetal)
			xpcSpike(m, P(x, t-tp-0.02, h), P(x, t-tp+0.06, h+0.16), 0.022, b.Iron)
			if i%2 == 0 {
				xpcSpike(m, P(x, -t+tp, h), P(x, -t+tp-0.03, h+0.08), 0.016, b.Iron)
			}
		case fleAng:
			if i%2 == 0 {
				m.SetMat(b.SM)
				fleBlk(m, P(x, t-tp-0.03, 0).X, P(x, t-tp-0.03, 0).Y, h, h+0.13, 0.065, 0.065, 0.05, 0.05, b.Stone, b.Stone2.Scale(1.1))
				m.SetMat(MatSlate)
				q := P(x, t-tp-0.03, h+0.13)
				m.Face(b.Roof, q.Add(v3(-0.03, -0.03, 0)), q.Add(v3(0.03, -0.03, 0)), q.Add(v3(0, 0, 0.06)))
				m.Face(b.Roof, q.Add(v3(-0.03, 0.03, 0)), q.Add(v3(0.03, 0.03, 0)), q.Add(v3(0, 0, 0.06)))
			}
		default:
			if i%2 == 0 {
				m.SetMat(b.SM)
				q := P(x, t-tp-0.03, 0)
				fleBlk(m, q.X, q.Y, h, h+0.1, 0.07, 0.07, 0.07, 0.07, b.Stone, b.Stone2.Scale(1.1))
			}
		}
	}
	m.SetMat(MatFlat)
	xm := (x0 + l) / 2
	for _, s := range []float64{-1, 1} {
		quad(b.Shadow, P(xm-0.012, s*(t-tp*0.5+0.004), h*0.5), P(xm+0.012, s*(t-tp*0.5+0.004), h*0.5), P(xm+0.012, s*(t-tp*0.5+0.004), h*0.72), P(xm-0.012, s*(t-tp*0.5+0.004), h*0.72))
	}
	if b.Fac == fleIronvale {
		m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			quad(b.Iron, P(x0, s*(t-tp*0.35+0.003), h*0.3), P(l, s*(t-tp*0.35+0.003), h*0.3), P(l, s*(t-tp*0.35+0.003), h*0.34), P(x0, s*(t-tp*0.35+0.003), h*0.34))
		}
	}
	if !dlteOff {
		dlteWallSeg(m, b, f, x0, l, h, t, tp)
		pltrEvilWallMore(m, b, f, x0, l, h, t, tp)
	}
}

func flePillar(m *Mesh, b *fleBS, cx, cy, h float64) {
	r := 0.2
	if b.Fac == fleGob {
		m.SetMat(MatRock)
		fleRingZ(m, cx, cy, []float64{0, h * 0.4}, []float64{r * 1.1, r * 0.8}, 7, 0.3, b.Stone, true)
		m.SetMat(MatBark)
		m.Rod(v3(cx, cy, h*0.3), v3(cx, cy, h+0.25), 0.06, 0.04, 6, b.Wood.Scale(0.8))
		b.skull(m, v3(cx, cy, h+0.3), 0.05)
		return
	}
	m.SetMat(b.SM)
	fleRingZ(m, cx, cy, []float64{0, 0.14, h + 0.05}, []float64{r * 1.15, r, r * 0.92}, 8, 0, b.Stone.Scale(0.95), false)
	if !dlteOff {
		dlteWallPillar(m, b, cx, cy, h, r)
	}
	m.SetMat(MatCut)
	fleRingZ(m, cx, cy, []float64{h + 0.02, h + 0.1, h + 0.14}, []float64{r * 0.92, r * 1.08, r * 1.08}, 8, 0, b.Stone2, true)
	z := h + 0.14
	switch b.Fac {
	case fleIronvale:
		for i := 0; i < 4; i++ {
			a := math.Pi/4 + float64(i)*math.Pi/2
			p := v3(cx+math.Cos(a)*r*0.75, cy+math.Sin(a)*r*0.75, z)
			m.LoftF(FrameAlong(p, p.Add(v3(math.Cos(a)*0.05, math.Sin(a)*0.05, 0.26)), v3(math.Cos(a), math.Sin(a), 0)), []float64{0, 0.27}, [][][2]float64{secOctC(0.07, 0.06, 0.015), secOctC(0.004, 0.004, 0)}, b.Stone.Scale(0.85), true)
		}
	case fleAshland:
		m.SetMat(MatMetal)
		xpcSpike(m, v3(cx, cy, z), v3(cx, cy, z+0.4), 0.07, b.Iron)
		for i := 0; i < 4; i++ {
			a := float64(i) * math.Pi / 2
			xpcSpike(m, v3(cx+math.Cos(a)*r*0.7, cy+math.Sin(a)*r*0.7, z), v3(cx+math.Cos(a)*r*1.3, cy+math.Sin(a)*r*1.3, z+0.18), 0.03, b.Iron)
		}
	default:
		m.SetMat(MatSlate)
		fleRingZ(m, cx, cy, []float64{z, z + 0.45}, []float64{r * 0.95, 0.004}, 8, 0, b.Roof, false)
		m.SetMat(MatMetal)
		m.Rod(v3(cx, cy, z+0.43), v3(cx, cy, z+0.55), 0.01, 0.002, 4, b.Trim)
	}
}

func fleWall(m *Mesh, b *fleBS, mask int, fort bool) {
	m.ZBuf = true
	h := 0.8
	if fort {
		h = 1.05
	}
	h *= pltrWallH()
	cx, cy := 0.5, 0.5
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		ax, ay := float64(dirs8[d][0])*0.5, float64(dirs8[d][1])*0.5
		l := math.Hypot(ax, ay)
		f := Frame{v3(cx, cy, 0), v3(ax/l, ay/l, 0), v3(-ay/l, ax/l, 0), v3(0, 0, 1)}
		fleWallSeg(m, b, f, 0.12, l+0.005, h)
	}
	flePillar(m, b, cx, cy, h+0.06)
	if !dlteOff {
		pltrEvilPillarAge(m, b, cx, cy, h)
	}
}

func fleGate(m *Mesh, b *fleBS, axis int, open, fort bool) {
	m.ZBuf = true
	L := float64(gateLen(BGate))
	h := 1.1
	if fort {
		h = 1.35
	}
	h *= pltrWallH()
	f := Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	if axis == 1 {
		f = Frame{v3(0, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	}
	n0 := len(m.cur.F)
	for _, u := range []float64{0.4, L - 0.4} {
		if b.Fac == fleGob {
			b.tower(m, u, 0.5, 0.3, h*0.9)
		} else {
			b.tower(m, u, 0.5, 0.32, h)
		}
	}
	if b.Fac == fleGob {
		m.SetMat(MatBark)
		for _, v := range []float64{0.35, 0.65} {
			m.Rod(v3(0.7, v, h*0.85), v3(L-0.7, v, h*0.85), 0.05, 0.05, 6, b.Wood)
		}
		m.SetMat(MatPlank)
		fleBlk(m, L/2, 0.5, h*0.85+0.04, h*0.85+0.08, L-1.4, 0.4, L-1.4, 0.4, b.Wood, b.Wood.Scale(1.1))
		b.skull(m, v3(L/2, 0.75, h*0.85), 0.08)
	} else {
		m.SetMat(b.SM)
		fleBlk(m, L/2, 0.5, h*0.72, h*0.95, L-1.2, 0.44, L-1.2, 0.42, b.Stone, b.Stone2)
		b.parapet(m, L/2, 0.5, L-1.2, 0.42, h*0.95)
		m.SetMat(MatCut)
		for _, v := range []float64{0.28, 0.72} {
			m.Face(b.Stone2.Scale(1.1), v3(0.72, v, h*0.72), v3(L-0.72, v, h*0.72), v3(L-0.72, v, h*0.66), v3(L/2, v, h*0.62), v3(0.72, v, h*0.66))
		}
		m.SetMat(MatFlat)
		ef := Frame{v3(L/2, 0.725, h*0.83), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		m.Face(b.Cloth, ef.P(-0.14, 0, -0.1), ef.P(0.14, 0, -0.1), ef.P(0.14, 0, 0.1), ef.P(-0.14, 0, 0.1))
		b.emblem(m, Frame{ef.P(0, 0.003, 0), ef.X, ef.Y, ef.Z}, 0.22)
		m.Face(b.PC, ef.P(-0.15, 0.001, 0.1), ef.P(0.15, 0.001, 0.1), ef.P(0.15, 0.001, 0.13), ef.P(-0.15, 0.001, 0.13))
	}
	dz := 0.0
	if open {
		dz = h * 0.55
	}
	dh := h*0.62 - dz*0.95
	if dh > 0.04 {
		m.SetMat(MatPlank)
		if b.Fac == fleAshland {
			m.SetMat(MatMetal)
		}
		col := b.Wood.Scale(0.9)
		if b.Fac == fleAshland {
			col = b.Iron.Scale(1.1)
		}
		fleBlk(m, L/2, 0.5, dz+0.02, dz+0.02+dh, L-1.45, 0.08, L-1.45, 0.08, col, col)
		m.SetMat(MatMetal)
		for _, z := range []float64{0.25, 0.6} {
			for _, v := range []float64{0.455, 0.545} {
				m.Face(b.Iron, v3(0.74, v, dz+dh*z), v3(L-0.74, v, dz+dh*z), v3(L-0.74, v, dz+dh*z+0.04), v3(0.74, v, dz+dh*z+0.04))
			}
		}
		for _, v := range []float64{0.455, 0.545} {
			m.Face(b.Iron, v3(L/2-0.01, v, dz+0.02), v3(L/2+0.01, v, dz+0.02), v3(L/2+0.01, v, dz+dh), v3(L/2-0.01, v, dz+dh))
		}
		if b.Fac == fleAshland {
			for i := 0; i < 5; i++ {
				u := 0.85 + (L-1.7)*float64(i)/4
				xpcSpike(m, v3(u, 0.54, dz+dh*0.45), v3(u, 0.68, dz+dh*0.5), 0.025, b.Iron)
			}
		}
	}
	if !dlteOff {
		b.dlteGate(m, L, h, dz, dh)
	}
	if axis == 1 {
		for i := n0; i < len(m.cur.F); i++ {
			for j, p := range m.cur.F[i].P {
				m.cur.F[i].P[j] = f.P(p.X, p.Y, p.Z)
			}
		}
	}
	if !dlteOff {
		gm := pltrEvilGate(b, L, h, dz, dh)
		if axis == 1 {
			gm.Transform(func(p V3) V3 {
				return f.P(p.X, p.Y, p.Z)
			})
		}
		m.Append(gm)
	}
}

func flgIrr(rx, rz float64, n int, seed, rough float64) [][2]float64 {
	out := make([][2]float64, n)
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		k := 1 + rough*math.Sin(seed*7.3+float64(i)*2.4)
		out[i] = [2]float64{math.Cos(a) * rx * k, math.Sin(a) * rz * k}
	}
	return out
}

func flgEnt(m *Mesh, c *SFCtx, elder bool) {
	bark, barkD, moss, leaf := hexc(0x6a5438), hexc(0x4a3a26), hexc(0x7a8a56), hexc(0x5a7a3a)
	if elder {
		bark, barkD, leaf = hexc(0x62503a), hexc(0x443626), hexc(0x4e7034)
	}
	m.dtBegin(1, 0.5)
	m.SetMat(MatBark)
	hip := 0.74
	for _, s := range []float64{-1, 1} {
		a := c.Walk * 0.38 * s
		hp := v3(0, s*0.17, hip)
		kn := hp.Add(v3(math.Sin(a)*0.34, s*0.02, -math.Cos(a)*0.34))
		ft := v3(kn.X+math.Sin(a*0.6)*0.3, s*0.2, 0.07)
		flgBranch(m, hp, kn, 0.13, 0.1, s+1, bark)
		flgBranch(m, kn, ft, 0.105, 0.12, s+2, bark.Scale(0.94))
		dtBlob(m, FrameAlong(kn.Add(v3(0.05, 0, 0.03)), kn.Add(v3(0.15, 0, 0.02)), v3(0, 0, 1)), 0.06, 0.085, 0.08, 8, barkD)
		for j := -2; j <= 2; j++ {
			ang := float64(j)*0.5 + s*0.15
			tip := ft.Add(v3(math.Cos(ang)*0.3, math.Sin(ang)*0.3, -0.055))
			flgBranch(m, ft.Add(v3(0, 0, -0.02)), tip, 0.05, 0.012, float64(j), barkD)
		}
	}
	lean := 0.0
	if elder {
		lean = 0.07
	}
	tf := FrameAlong(v3(0, 0, hip-0.12), v3(lean, 0, 1.6), v3(1, 0, 0))
	trunk := dltgEntTrunk(m, tf, bark, barkD)
	hz := 0.94
	fx := func(z, y, off float64) V3 {
		return tf.P(z, y, 0.2-math.Abs(z-0.9)*0.25+off)
	}
	dltgEntFace(m, fx, hz, bark, barkD, moss, elder)
	_ = trunk
	m.dtBegin(1, 0.5)
	m.SetMat(MatBark)
	for _, s := range []float64{-1, 1} {
		sh := tf.P(0.8, -s*0.31, 0)
		stp := -c.Walk * 0.18 * s
		el := sh.Add(v3(0.04+stp*0.5, s*0.14, -0.42))
		hd := el.Add(v3(0.16+stp, s*0.03, -0.42))
		if s < 0 && c.Fight {
			el = sh.Add(v3(0.1, s*0.16, -0.1+0.3*c.Atk))
			hd = el.Add(v3(0.3-0.1*c.Atk, 0, 0.1+0.35*c.Atk))
			m.SetMat(MatRock)
			m.LoftF(FrameAlong(hd.Add(v3(0.02, 0, 0.02)), hd.Add(v3(0.02, 0, 0.3)), v3(1, 0, 0)), []float64{0, 0.08, 0.2, 0.26}, [][][2]float64{flgIrr(0.06, 0.06, 6, 1, 0.3), flgIrr(0.14, 0.13, 6, 2, 0.25), flgIrr(0.12, 0.13, 6, 3, 0.25), flgIrr(0.04, 0.04, 6, 4, 0.3)}, hexc(0x8a8a80), true)
			m.SetMat(MatBark)
		}
		flgBranch(m, sh, el, 0.105, 0.075, s+5, bark)
		flgBranch(m, el, hd, 0.07, 0.085, s+6, bark.Scale(0.95))
		fd := hd.Sub(el).Norm()
		for j := -2; j <= 1; j++ {
			o := v3(0, 0.035*float64(j)+0.018, 0)
			flgBranch(m, hd.Add(o), hd.Add(o.Mul(1.8)).Add(fd.Mul(0.2)).Add(v3(0.03, 0, 0)), 0.024, 0.006, float64(j), barkD)
		}
		tw := sh.Add(v3(-0.05, s*0.1, 0.16))
		flgBranch(m, sh.Add(v3(0, s*0.03, 0.03)), tw, 0.035, 0.012, s, bark)
		flgTuft(m, tw, 0.1, s+2, leaf.Scale(0.95))
	}
	top := tf.P(1.06, 0, 0)
	nbr := 6
	if elder {
		nbr = 9
	}
	for i := 0; i < nbr; i++ {
		a := float64(i)/float64(nbr)*2*math.Pi + 0.4
		r := 0.2 + 0.1*float64(i%3)
		tip := top.Add(v3(math.Cos(a)*r-0.04, math.Sin(a)*r, 0.14+0.1*float64((i+1)%3)))
		m.SetMat(MatBark)
		flgBranch(m, top.Add(v3(0, 0, -0.06)), tip, 0.05, 0.016, float64(i), bark)
		flgTuft(m, tip, 0.12+0.03*float64(i%2), float64(i)+0.5, leaf.Scale(0.88+0.07*float64(i%3)))
		if i%2 == 0 {
			t2 := tip.Add(v3(math.Cos(a+0.9)*0.14, math.Sin(a+0.9)*0.14, 0.07))
			m.SetMat(MatBark)
			flgBranch(m, lerp3(top, tip, 0.6), t2, 0.022, 0.008, float64(i)+3, bark)
			flgTuft(m, t2, 0.085, float64(i)+7, leaf.Scale(1.05))
		}
	}
	if elder {
		m.SetMat(MatLeaf)
		for i := 0; i < 5; i++ {
			a := float64(i)*0.5 + 2.2
			p := tf.P(0.5+0.08*float64(i%2), math.Cos(a)*0.24, math.Sin(a)*0.19)
			flgTuft(m, p, 0.06, float64(i), moss)
		}
	}
}

func flgFeather(m *Mesh, a, b, up V3, w float64, col RGB) {
	d := b.Sub(a)
	s := d.Cross(up).Norm().Mul(w / 2)
	mid := lerp3(a, b, 0.55)
	rz := up.Norm().Mul(w * 0.12)
	m.Face(col, a.Sub(s.Mul(0.5)), a.Add(rz), lerp3(a, b, 0.97).Add(rz.Mul(0.3)), mid.Sub(s))
	m.Face(col.Scale(0.9), a.Add(rz), a.Add(s.Mul(0.5)), mid.Add(s), lerp3(a, b, 0.97).Add(rz.Mul(0.3)))
	m.Face(col.Scale(0.82), mid.Sub(s), lerp3(a, b, 0.97).Add(rz.Mul(0.3)), b)
	m.Face(col.Scale(0.78), lerp3(a, b, 0.97).Add(rz.Mul(0.3)), mid.Add(s), b)
}

func flgEagle(m *Mesh, c *SFCtx) {
	brown, dark, pale, gold := hexc(0x6a5238), hexc(0x4a3a28), hexc(0xb89868), hexc(0xd8a840)
	dltgEagleBody(m, brown, dark, pale, gold)
	flap := c.Walk
	if c.Anim != 1 && !c.Fight {
		flap = 0.25
	}
	m.SetMat(MatFur)
	for _, s := range []float64{-1, 1} {
		sh := v3(0.14, s*0.14, 0.47)
		el := sh.Add(v3(-0.06, s*0.5, 0.1+flap*0.16))
		wr := el.Add(v3(0.1, s*0.5, 0.02+flap*0.2))
		tip := wr.Add(v3(-0.16, s*0.62, -0.02+flap*0.24))
		up := v3(0, 0, 1)
		m.HDLimb(sh, el, up, 0.1, 0.07, 0.08, 0.055, 0.06, 0.045, 0.014, brown)
		m.HDLimb(el, wr, up, 0.06, 0.045, 0.05, 0.04, 0.04, 0.03, 0.01, brown)
		m.HDLimb(wr, tip, up, 0.04, 0.03, 0.03, 0.024, 0.012, 0.01, 0.005, brown.Scale(0.95))
		for row := 0; row < 2; row++ {
			for i := 0; i < 9; i++ {
				u := (float64(i) + 0.5) / 9
				var p V3
				if u < 0.45 {
					p = lerp3(sh, el, u/0.45)
				} else {
					p = lerp3(el, wr, (u-0.45)/0.55)
				}
				l := 0.2 + 0.14*float64(row)
				b := p.Add(v3(-l, s*0.03, -0.015-0.012*float64(row)))
				flgFeather(m, p.Add(v3(-0.02-0.1*float64(row), 0, 0.012-0.008*float64(row))), b.Add(v3(-0.1*float64(row), 0, 0)), up, 0.13, ternRGB(row == 0, brown.Scale(1.06), brown.Scale(0.92)))
			}
		}
		for i := 0; i < 8; i++ {
			u := (float64(i) + 0.5) / 8
			p := lerp3(sh.Add(v3(-0.1, s*0.06, 0)), wr, u).Add(v3(-0.2, 0, -0.03))
			flgFeather(m, p, p.Add(v3(-0.36-0.06*u, s*0.04, -0.03)), up, 0.15, dark.Scale(1.05+0.1*float64(i%2)))
		}
		for i := 0; i < 7; i++ {
			u := float64(i) / 6
			p := lerp3(wr, tip, u*0.85)
			ang := 0.25 + u*1.15
			d := v3(-math.Cos(ang), s*math.Sin(ang), -0.04+flap*0.06*u)
			flgFeather(m, p.Add(v3(-0.03, 0, -0.01)), p.Add(d.Mul(0.5-0.08*u)), up, 0.11-0.03*u, dark.Scale(0.95+0.1*float64(i%2)))
		}
	}
	for i := -3; i <= 3; i++ {
		a := float64(i) * 0.17
		flgFeather(m, v3(-0.56, float64(i)*0.02, 0.36), v3(-0.56-math.Cos(a)*0.46, math.Sin(a)*0.46, 0.33), v3(0, 0, 1), 0.12, ternRGB(i%2 == 0, pale, pale.Scale(0.86)))
	}
	dltgEagleLegs(m, c, brown, gold)
}

const (
	flgSTln = iota
	_
	_
	flgSTrn
	flgSHrs
)

type flgSt struct {
	K                                    int
	Wall, Wall2, Trim, Roof, Roof2, Wood RGB
	Dark, Win, Gold, Glow, Cloth, Ground RGB
	WallM, RoofM                         Mat
	Emb                                  int
}

func flgStyle(k int, pc RGB) flgSt {
	switch k {
	case flgSElf:
		return flgSt{K: k, Wall: hexc(0xd6ccb0), Wall2: hexc(0xe8e0c8), Trim: hexc(0xc4a860), Roof: hexc(0x6e8466).Mix(pc, 0.12), Roof2: hexc(0x58705a), Wood: hexc(0x8a6a48), Dark: hexc(0x3a3a30), Win: hexc(0x2c3430), Gold: hexc(0xd8bc6a), Glow: hexc(0xc8f0e0), Cloth: pc.Mix(hexc(0xe8e0c0), 0.25), Ground: hexc(0xb8b094), WallM: MatMarble, RoofM: MatSlate, Emb: flgELeaf}
	case flgSDwarf:
		return flgSt{K: k, Wall: hexc(0x74767a), Wall2: hexc(0x8e9090), Trim: hexc(0x5a5c5e), Roof: hexc(0x4c5258).Mix(pc, 0.1), Roof2: hexc(0x3e4246), Wood: hexc(0x6a4c32), Dark: hexc(0x1e1e20), Win: hexc(0x2a2522), Gold: hexc(0xc8a04a), Glow: hexc(0xffa048), Cloth: pc.Mix(hexc(0x303848), 0.3), Ground: hexc(0x6a6660), WallM: MatCut, RoofM: MatSlate, Emb: flgERune}
	case flgSTrn:
		return flgSt{K: k, Wall: hexc(0xa8ae9e), Wall2: hexc(0xbcc0b2), Trim: hexc(0x8c948a), Roof: hexc(0x46625c).Mix(pc, 0.12), Roof2: hexc(0x384e4a), Wood: hexc(0x6a5440), Dark: hexc(0x262a2a), Win: hexc(0x22282a), Gold: hexc(0xb8c4cc), Glow: hexc(0xd8e8f0), Cloth: pc.Mix(hexc(0x30403c), 0.3), Ground: hexc(0x8a8c7e), WallM: MatStone, RoofM: MatSlate, Emb: flgEStar}
	case flgSHrs:
		return flgSt{K: k, Wall: hexc(0x7c5c3c), Wall2: hexc(0x94724c), Trim: hexc(0xc8a048), Roof: hexc(0xb89c5a), Roof2: hexc(0x9a8048), Wood: hexc(0x6a4c30), Dark: hexc(0x2a2018), Win: hexc(0x2a2018), Gold: hexc(0xd8b050), Glow: hexc(0xffd890), Cloth: pc.Mix(hexc(0x3c5a30), 0.3), Ground: hexc(0x8a7a5a), WallM: MatLog, RoofM: MatThatch, Emb: flgEHorse}
	}
	return flgSt{K: flgSTln, Wall: hexc(0xdcd8cc), Wall2: hexc(0xeae6da), Trim: hexc(0xbab4a4), Roof: hexc(0x4c5664).Mix(pc, 0.12), Roof2: hexc(0x3c4450), Wood: hexc(0x6a5038), Dark: hexc(0x2a2c30), Win: hexc(0x23252a), Gold: hexc(0xccae66), Glow: hexc(0xffe0a0), Cloth: pc.Mix(hexc(0x202428), 0.3), Ground: hexc(0xb0aa98), WallM: MatCut, RoofM: MatSlate, Emb: flgETree}
}

func flgFacStyle(f *SFFaction) int {
	if f != nil {
		switch f.Key {
		case "fwc_aurelian":
			return flgSElf
		case "fwc_veinguard":
			return flgSDwarf
		case "fwc_transylvania":
			return flgSTrn
		}
	}
	return flgSTln
}

type flgBB struct {
	m    *Mesh
	c    *SFBCtx
	st   flgSt
	S, A float64
	PC   RGB
	W    Frame
}

func flgNewBB(m *Mesh, c *SFBCtx, k int) *flgBB {
	m.ZBuf = true
	return &flgBB{m: m, c: c, st: flgStyle(k, c.PC), S: c.S, A: float64(c.Age), PC: c.PC, W: WorldFrame()}
}

func flgRect(x0, y0, x1, y1 float64) [][2]float64 {
	return [][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
}

func flgOctRect(x0, y0, x1, y1, ch float64) [][2]float64 {
	return [][2]float64{{x0 + ch, y0}, {x1 - ch, y0}, {x1, y0 + ch}, {x1, y1 - ch}, {x1 - ch, y1}, {x0 + ch, y1}, {x0, y1 - ch}, {x0, y0 + ch}}
}

func flgPoly(r float64, n int, a0 float64) [][2]float64 {
	p := make([][2]float64, n)
	for i := range p {
		a := a0 + float64(i)/float64(n)*2*math.Pi
		p[i] = [2]float64{math.Cos(a) * r, math.Sin(a) * r}
	}
	return p
}

func (b *flgBB) Ground(inset float64) float64 {
	m, st, S := b.m, b.st, b.S
	z := 0.03
	if b.A >= 2 && S >= 2 {
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W, flgRect(inset, inset, S-inset, S-inset), 0, z, 0.01, st.Ground.Scale(0.8), st.Ground.Mix(st.Wall, 0.45))
		m.SetMat(MatFlat)
		n := int(S * 2)
		for i := 1; i < n; i++ {
			t := inset + (S-2*inset)*float64(i)/float64(n)
			m.Groove(v3(t, inset+0.02, z+0.001), v3(t, S-inset-0.02, z+0.001), v3(0, 0, 1), 0.008, st.Ground.Scale(0.6))
			m.Groove(v3(inset+0.02, t, z+0.001), v3(S-inset-0.02, t, z+0.001), v3(0, 0, 1), 0.008, st.Ground.Scale(0.6))
		}
	} else {
		m.SetMat(MatGround)
		m.ExtrudeZ(b.W, flgRect(inset, inset, S-inset, S-inset), 0, z, 0.01, st.Ground.Scale(0.85), st.Ground)
	}
	if b.A >= 1 && S >= 2 {
		m.SetMat(MatCut)
		e := 0.05
		for _, r := range [][4]float64{{inset, inset, S - inset, inset + e}, {inset, S - inset - e, S - inset, S - inset}, {inset, inset + e, inset + e, S - inset - e}, {S - inset - e, inset + e, S - inset, S - inset - e}} {
			m.ExtrudeZ(b.W, flgRect(r[0], r[1], r[2], r[3]), z, z+0.035, 0.008, st.Wall.Scale(0.78), st.Wall.Scale(0.9))
		}
	}
	if b.A >= 3 && S >= 2 {
		for _, x := range []float64{inset + 0.12, S - inset - 0.12} {
			p := v3(x, S-inset-0.12, z)
			m.SetMat(MatCut)
			m.ExtrudeZ(b.W.At(p.X, p.Y, 0), flgRect(-0.035, -0.035, 0.035, 0.035), z, z+0.05, 0.008, st.Trim, st.Trim)
			m.SetMat(MatMetal)
			m.Rod(p.Add(v3(0, 0, 0.05)), p.Add(v3(0, 0, 0.3)), 0.01, 0.008, 5, hexc(0x3a3836))
			m.Lathe(p.X, p.Y, z+0.28, 0.06, [][2]float64{{0, 0.025}, {0.5, 0.035}, {1, 0.01}}, 6, st.Gold, true)
			m.GlowDot(st.Glow, p.Add(v3(0, 0, 0.31)), 0.025)
		}
	}
	return z
}

func (b *flgBB) Plinth(x0, y0, x1, y1, z0, h float64) float64 {
	m, st := b.m, b.st
	m.SetMat(MatCut)
	base := st.Wall.Scale(0.82)
	if st.K == flgSHrs {
		base = hexc(0x8c887c)
	}
	if st.K == flgSDwarf {
		m.ExtrudeZ(b.W, flgOctRect(x0, y0, x1, y1, 0.06), z0, z0+h*0.55, 0.02, base, base.Scale(1.08))
		m.ExtrudeZ(b.W, flgOctRect(x0+0.05, y0+0.05, x1-0.05, y1-0.05, 0.05), z0+h*0.55, z0+h, 0.015, base.Scale(1.05), base.Scale(1.12))
		return z0 + h
	}
	m.ExtrudeZ(b.W, flgRect(x0, y0, x1, y1), z0, z0+h*0.6, 0.015, base, base.Scale(1.1))
	m.ExtrudeZ(b.W, flgRect(x0+0.03, y0+0.03, x1-0.03, y1-0.03), z0+h*0.6, z0+h, 0.012, base.Scale(1.06), base.Scale(1.14))
	return z0 + h
}

func (b *flgBB) Steps(cx, y, w, z0, z1 float64, n int, dirY float64) {
	m, st := b.m, b.st
	m.SetMat(MatCut)
	dz := (z1 - z0) / float64(n)
	for i := 0; i < n; i++ {
		d := float64(n-i) * 0.05
		yy := y + dirY*d
		ya, yb := math.Min(y, yy), math.Max(y, yy)
		m.ExtrudeZ(b.W, flgRect(cx-w/2, ya, cx+w/2, yb), z0+dz*float64(i), z0+dz*float64(i+1), 0.006, st.Wall.Scale(0.86), st.Wall.Scale(0.98))
	}
}

func (b *flgBB) Block(x0, y0, x1, y1, z0, z1 float64) {
	m, st := b.m, b.st
	h := z1 - z0
	switch st.K {
	case flgSDwarf:
		m.SetMat(st.WallM)
		in := math.Min(h*0.08, 0.06)
		bot := flgOctRect(x0, y0, x1, y1, 0.05)
		top := flgOctRect(x0+in, y0+in, x1-in, y1-in, 0.04)
		b.loftPlan(bot, top, z0, z1, st.Wall, st.Wall2)
		m.SetMat(MatCut)
		for _, q := range [][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
			sx, sy := math.Copysign(1, q[0]-(x0+x1)/2), math.Copysign(1, q[1]-(y0+y1)/2)
			p := [][2]float64{{0, 0}, {sx * 0.09, 0}, {sx * 0.02, sy * 0.02}, {0, sy * 0.09}}
			_ = p
			f := b.W.At(q[0]-sx*0.02, q[1]-sy*0.02, z0)
			m.ExtrudeZ(f, [][2]float64{{-0.06, -0.06}, {0.06, -0.06}, {0.06, 0.06}, {-0.06, 0.06}}, 0, h*0.75, 0.015, st.Trim, st.Wall2)
			m.LoftF(f.At(0, 0, h*0.75).Pitch(math.Pi/2), []float64{0, h * 0.18}, [][][2]float64{secOctC(0.12, 0.12, 0.03), secOctC(0.05, 0.05, 0.015)}, st.Trim, true)
		}
		b.courses(x0, y0, x1, y1, z0, z0+h*0.82, in*0.82)
		b.Band(x0+in*0.6, y0+in*0.6, x1-in*0.6, y1-in*0.6, z0+h*0.82, 0.04, 0.012, st.Gold.Scale(0.85))
		b.Band(x0+in, y0+in, x1-in, y1-in, z1-0.02, 0.05, 0.02, st.Trim)
	case flgSElf:
		m.SetMat(st.WallM)
		m.ExtrudeZ(b.W, flgRect(x0, y0, x1, y1), z0, z1, 0.012, st.Wall, st.Wall2)
		b.courses(x0, y0, x1, y1, z0+0.04, z1-0.03, 0)
		b.Band(x0, y0, x1, y1, z0, 0.04, 0.012, st.Wall.Scale(0.9))
		b.Band(x0, y0, x1, y1, z1-0.03, 0.03, 0.016, st.Gold)
		for _, q := range [][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
			b.Column(q[0], q[1], z0, z1, 0.028)
		}
	case flgSHrs:
		m.SetMat(MatStone)
		m.ExtrudeZ(b.W, flgRect(x0-0.02, y0-0.02, x1+0.02, y1+0.02), z0, z0+h*0.18, 0.012, hexc(0x8a867a), hexc(0x9a968a))
		m.SetMat(MatLog)
		m.ExtrudeZ(b.W, flgRect(x0, y0, x1, y1), z0+h*0.18, z1, 0.008, st.Wall, st.Wall2)
		b.courses(x0, y0, x1, y1, z0, z1-0.035, 0)
		m.SetMat(MatPlank)
		for _, q := range [][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
			m.ExtrudeZ(b.W.At(q[0], q[1], 0), secOctC(0.07, 0.07, 0.015), z0+h*0.1, z1+0.02, 0.008, st.Wood, st.Wood.Scale(1.1))
		}
		b.Band(x0, y0, x1, y1, z1-0.035, 0.035, 0.012, st.Gold.Scale(0.9))
	case flgSTrn:
		m.SetMat(st.WallM)
		m.ExtrudeZ(b.W, flgRect(x0, y0, x1, y1), z0, z1, 0.012, st.Wall, st.Wall2)
		b.courses(x0, y0, x1, y1, z0+h*0.12, z1-0.04, 0)
		b.Band(x0, y0, x1, y1, z0, h*0.12, 0.018, st.Wall.Scale(0.86))
		b.Band(x0, y0, x1, y1, z1-0.04, 0.04, 0.018, st.Trim)
		m.SetMat(MatCut)
		for _, q := range [][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
			m.ExtrudeZ(b.W.At(q[0], q[1], 0), flgRect(-0.045, -0.045, 0.045, 0.045), z0, z1-0.02, 0.012, st.Trim, st.Wall2)
		}
	default:
		m.SetMat(st.WallM)
		m.ExtrudeZ(b.W, flgRect(x0, y0, x1, y1), z0, z1, 0.012, st.Wall, st.Wall2)
		b.courses(x0, y0, x1, y1, z0+h*0.1, z1-0.045, 0)
		b.Band(x0, y0, x1, y1, z0, h*0.1, 0.014, st.Wall.Scale(0.9))
		b.Band(x0, y0, x1, y1, z1-0.045, 0.045, 0.02, st.Trim)
		b.Band(x0, y0, x1, y1, z0+h*0.55, 0.018, 0.008, st.Trim.Scale(1.04))
		m.SetMat(MatCut)
		for _, q := range [][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
			m.ExtrudeZ(b.W.At(q[0], q[1], 0), flgRect(-0.035, -0.035, 0.035, 0.035), z0, z1-0.01, 0.01, st.Wall2, st.Wall2)
		}
	}
	m.SetMat(MatCut)
}

func (b *flgBB) loftPlan(bot, top [][2]float64, z0, z1 float64, side, cap RGB) {
	m := b.m
	n := len(bot)
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		m.Face(side, v3(bot[i][0], bot[i][1], z0), v3(bot[j][0], bot[j][1], z0), v3(top[j][0], top[j][1], z1), v3(top[i][0], top[i][1], z1))
	}
	pts := make([]V3, n)
	for i, q := range top {
		pts[i] = v3(q[0], q[1], z1)
	}
	m.Face(cap, pts...)
}

func (b *flgBB) Band(x0, y0, x1, y1, z, h, out float64, col RGB) {
	b.m.SetMat(MatCut)
	b.m.ExtrudeZ(b.W, flgRect(x0-out, y0-out, x1+out, y1+out), z, z+h, math.Min(out*0.6, h*0.3), col, col.Scale(1.06))
}

func (b *flgBB) Column(x, y, z0, z1, r float64) {
	m, st := b.m, b.st
	m.SetMat(st.WallM)
	f := b.W.At(x, y, 0)
	h := z1 - z0
	switch st.K {
	case flgSElf:
		m.LoftF(f.At(0, 0, z0).Pitch(math.Pi/2), []float64{0, h * 0.05, h * 0.08, h * 0.85, h * 0.92, h}, [][][2]float64{secOctC(r*2.6, r*2.6, r*0.6), secOctC(r*2.4, r*2.4, r*0.6), secOctC(r*1.8, r*1.8, r*0.5), secOctC(r*1.7, r*1.7, r*0.5), secOctC(r*2.8, r*2.8, r*0.7), secOctC(r*3.4, r*3.4, r*0.8)}, st.Wall2, true)
		m.SetMat(MatMetal)
		m.LoftF(f.At(0, 0, z0+h*0.84).Pitch(math.Pi/2), []float64{0, h * 0.03}, [][][2]float64{secOctC(r*2.0, r*2.0, r*0.5), secOctC(r*2.0, r*2.0, r*0.5)}, st.Gold, true)
	case flgSDwarf:
		m.ExtrudeZ(f, flgRect(-r*1.6, -r*1.6, r*1.6, r*1.6), z0, z0+h*0.1, r*0.3, st.Trim, st.Trim)
		m.ExtrudeZ(f, flgOctRect(-r*1.1, -r*1.1, r*1.1, r*1.1, r*0.35), z0+h*0.1, z1-h*0.12, r*0.2, st.Wall2, st.Wall2)
		m.ExtrudeZ(f, flgRect(-r*1.7, -r*1.7, r*1.7, r*1.7), z1-h*0.12, z1, r*0.3, st.Trim, st.Gold)
	default:
		m.ExtrudeZ(f, flgRect(-r*1.5, -r*1.5, r*1.5, r*1.5), z0, z0+h*0.07, r*0.3, st.Wall2.Scale(0.95), st.Wall2)
		m.LoftF(f.At(0, 0, z0+h*0.07).Pitch(math.Pi/2), []float64{0, h * 0.86}, [][][2]float64{secOctC(r*2.1, r*2.1, r*0.6), secOctC(r*1.8, r*1.8, r*0.5)}, st.Wall2, false)
		m.ExtrudeZ(f, flgRect(-r*1.5, -r*1.5, r*1.5, r*1.5), z1-h*0.07, z1, r*0.3, st.Trim, st.Wall2)
	}
}

func flgOpenProf(kind int, w, h float64) [][2]float64 {
	a := w / 2
	switch kind {
	case 1:
		p := [][2]float64{{-a, 0}, {a, 0}, {a, h * 0.58}}
		for i := 1; i < 5; i++ {
			t := float64(i) / 5
			p = append(p, [2]float64{a * (1 - t) * (1 + 0.25*math.Sin(t*math.Pi)), h*0.58 + (h*0.42)*math.Sin(t*math.Pi/2)})
		}
		p = append(p, [2]float64{0, h})
		for i := 4; i >= 1; i-- {
			t := float64(i) / 5
			p = append(p, [2]float64{-a * (1 - t) * (1 + 0.25*math.Sin(t*math.Pi)), h*0.58 + (h*0.42)*math.Sin(t*math.Pi/2)})
		}
		return append(p, [2]float64{-a, h * 0.58})
	case 2:
		return [][2]float64{{-a, 0}, {a, 0}, {a, h * 0.78}, {a * 0.55, h}, {-a * 0.55, h}, {-a, h * 0.78}}
	case 3:
		return flgRect(-a, 0, a, h)
	case 4:
		return [][2]float64{{-a, 0}, {a, 0}, {a, h * 0.85}, {0, h}, {-a, h * 0.85}}
	}
	sh := math.Max(0, h-a)
	p := [][2]float64{{-a, 0}, {a, 0}, {a, sh}}
	for i := 1; i < 6; i++ {
		t := float64(i) / 6 * math.Pi
		p = append(p, [2]float64{math.Cos(t) * a, sh + math.Sin(t)*a})
	}
	return append(p, [2]float64{-a, sh})
}

func (b *flgBB) winKind() int {
	switch b.st.K {
	case flgSElf:
		return 1
	case flgSDwarf:
		return 2
	case flgSHrs:
		return 3
	}
	return 0
}

func (b *flgBB) Opening(f Frame, w, h float64, kind int, door, lit bool) {
	m, st := b.m, b.st
	t := math.Max(0.012, w*0.14)
	m.SetMat(MatCut)
	trim := st.Trim
	if st.K == flgSHrs {
		trim = st.Wood.Scale(0.9)
		m.SetMat(MatPlank)
	}
	if door {
		m.Extrude(f, flgOpenProf(kind, w+2*t, h+t), -0.004, 0.014, 0.004, trim, trim.Scale(1.08))
	} else {
		m.Extrude(f, flgOpenProf(kind, w+2*t, h+t), -0.004, 0.012, 0, trim, trim.Scale(1.08))
	}
	in := flgOpenProf(kind, w, h)
	if door {
		m.SetMat(MatPlank)
		wood := st.Wood
		if st.K == flgSDwarf {
			wood = hexc(0x4a4e52)
			m.SetMat(MatMetal)
		}
		m.Extrude(f, in, 0.006, 0.018, 0.003, wood.Scale(0.8), wood)
		m.SetMat(MatFlat)
		m.Groove(f.P(0, 0.0185, 0.01), f.P(0, 0.0185, h*0.92), f.Y, math.Max(0.006, w*0.03), st.Dark)
		m.SetMat(MatMetal)
		for _, z := range []float64{h * 0.25, h * 0.6} {
			m.Groove(f.P(-w*0.46, 0.019, z), f.P(w*0.46, 0.019, z), f.Y, math.Max(0.008, h*0.04), ternRGB(st.K == flgSDwarf, st.Gold, hexc(0x3a3836)))
		}
		return
	}
	m.SetMat(MatFlat)
	pts := make([]V3, len(in))
	for i, q := range in {
		pts[i] = f.P(q[0], 0.0135, q[1])
	}
	m.Face(st.Win, pts...)
	if lit {
		m.Glow(st.Glow.Scale(0.85), f.P(-w*0.32, 0.014, h*0.08), f.P(w*0.32, 0.014, h*0.08), f.P(w*0.32, 0.014, h*0.55), f.P(-w*0.32, 0.014, h*0.55))
	}
	if w > 0.07 {
		m.SetMat(MatCut)
		m.Groove(f.P(0, 0.017, 0), f.P(0, 0.017, h*0.95), f.Y, w*0.08, trim)
	}
	m.SetMat(MatCut)
	flgBox(m, f.At(0, 0.012, -0.008), w/2+t*1.2, 0.016, 0.008, trim, trim.Scale(1.08))
}

func (b *flgBB) WinRow(x0, y0, x1, y1 float64, side int, z, w, h float64, n int, lit bool) {
	for i := 0; i < n; i++ {
		t := (float64(i) + 0.5) / float64(n)
		b.Opening(b.faceFrame(x0, y0, x1, y1, side, t, z), w, h, b.winKind(), false, lit)
	}
}

func (b *flgBB) faceFrame(x0, y0, x1, y1 float64, side int, t, z float64) Frame {
	switch side {
	case 1:
		return Frame{v3(x1, y1+(y0-y1)*t, z), v3(0, -1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	case 2:
		return Frame{v3(x1+(x0-x1)*t, y0, z), v3(-1, 0, 0), v3(0, -1, 0), v3(0, 0, 1)}
	case 3:
		return Frame{v3(x0, y0+(y1-y0)*t, z), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	}
	return Frame{v3(x0+(x1-x0)*t, y1, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
}

func (b *flgBB) Door(f Frame, w, h float64) {
	b.Opening(f, w, h, ternInt(b.st.K == flgSHrs, 3, b.winKind()), true, false)
	if b.st.K == flgSDwarf {
		b.m.SetMat(MatCut)
		b.m.Extrude(f, [][2]float64{{-w * 0.75, h + 0.02}, {w * 0.75, h + 0.02}, {w * 0.6, h + 0.1}, {-w * 0.6, h + 0.1}}, -0.006, 0.03, 0.006, b.st.Trim, b.st.Wall2)
		b.m.SetMat(MatMetal)
		b.m.Groove(f.P(-w*0.5, 0.031, h+0.06), f.P(w*0.5, 0.031, h+0.06), f.Y, 0.014, b.st.Gold)
	}
}

func (b *flgBB) roofCurve() [][2]float64 {
	switch b.st.K {
	case flgSElf:
		return [][2]float64{{1.0, 0.1}, {0.88, 0.02}, {0.7, 0.1}, {0.5, 0.28}, {0.28, 0.55}, {0.1, 0.84}, {0, 1}}
	case flgSHrs:
		return [][2]float64{{1, 0}, {0, 1}}
	}
	return [][2]float64{{1, 0}, {0, 1}}
}

func (b *flgBB) Gable(x0, y0, x1, y1, z, h, ov float64, alongX bool) {
	m, st := b.m, b.st
	var f Frame
	var L, hw float64
	if alongX {
		f = Frame{v3(x0, (y0+y1)/2, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		L, hw = x1-x0, (y1-y0)/2
	} else {
		f = Frame{v3((x0+x1)/2, y0, z), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
		L, hw = y1-y0, (x1-x0)/2
	}
	th := 0.03
	if st.K == flgSHrs {
		th = 0.07
	}
	cur := b.roofCurve()
	var top, bot [][2]float64
	for _, q := range cur {
		top = append(top, [2]float64{-(q[0] * (hw + ov)), q[1]*h + th})
	}
	for i := len(cur) - 2; i >= 0; i-- {
		q := cur[i]
		top = append(top, [2]float64{q[0] * (hw + ov), q[1]*h + th})
	}
	for i := len(top) - 1; i >= 0; i-- {
		bot = append(bot, [2]float64{top[i][0], top[i][1] - th})
	}
	prof := append(append([][2]float64{}, top...), bot...)
	g := Frame{f.O, f.Y, f.X.Mul(-1), f.Z}
	m.SetMat(st.RoofM)
	m.Extrude(g, prof, -L-ov, ov, 0.006, st.Roof2, st.Roof)
	b.roofDetail(f, cur, L, hw, h, ov, th)
	m.SetMat(st.WallM)
	if st.K == flgSHrs {
		m.SetMat(MatPlank)
	}
	gcol := st.Wall2
	if st.K == flgSHrs {
		gcol = st.Wood
	}
	for _, s := range []float64{0, L} {
		var pts []V3
		for _, q := range cur {
			pts = append(pts, f.P(s, -q[0]*hw*0.98, q[1]*h*0.98*(1-0.0)))
		}
		for i := len(cur) - 2; i >= 0; i-- {
			q := cur[i]
			pts = append(pts, f.P(s, q[0]*hw*0.98, q[1]*h*0.98))
		}
		m.Face(gcol, pts...)
	}
	switch st.K {
	case flgSHrs:
		m.SetMat(MatPlank)
		for _, s := range []float64{-ov * 0.6, L + ov*0.6} {
			for _, sd := range []float64{-1, 1} {
				a := f.P(s, sd*(hw+ov)*0.55, h*0.45+th)
				tp := f.P(s, -sd*h*0.28, h*1.32+th)
				m.LoftF(FrameAlong(a, tp, f.X), []float64{0, a.Sub(tp).Len()}, [][][2]float64{secOctC(0.035, 0.02, 0.006), secOctC(0.03, 0.018, 0.005)}, st.Wood.Scale(0.85), true)
				hd := tp.Add(f.Y.Mul(-sd * 0.05)).Add(v3(0, 0, -0.03))
				m.Face(st.Gold, tp, hd, hd.Add(v3(0, 0, -0.04)), tp.Add(v3(0, 0, -0.05)))
			}
		}
		m.SetMat(MatPlank)
		m.LoftF(Frame{f.P(-ov, 0, h+th), f.X, f.Y, f.Z}, []float64{0, L + 2*ov}, [][][2]float64{secOctC(0.05, 0.05, 0.015), secOctC(0.05, 0.05, 0.015)}, st.Wood, true)
	case flgSElf:
		m.SetMat(MatMetal)
		m.LoftF(Frame{f.P(-ov, 0, h+th), f.X, f.Y, f.Z}, []float64{0, L + 2*ov}, [][][2]float64{secOctC(0.02, 0.03, 0.006), secOctC(0.02, 0.03, 0.006)}, st.Gold, true)
		for _, s := range []float64{-ov, L + ov} {
			p := f.P(s, 0, h+th)
			m.LoftF(FrameAlong(p, p.Add(v3(0, 0, h*0.35)), f.X), []float64{0, h * 0.35}, [][][2]float64{secOctC(0.025, 0.025, 0.008), secOctC(0.004, 0.004, 0.001)}, st.Gold, true)
		}
	default:
		m.SetMat(MatCut)
		m.LoftF(Frame{f.P(-ov, 0, h+th-0.005), f.X, f.Y, f.Z}, []float64{0, L + 2*ov}, [][][2]float64{secOctC(0.035, 0.03, 0.01), secOctC(0.035, 0.03, 0.01)}, st.Roof2.Scale(0.85), true)
	}
	m.SetMat(MatCut)
}

func (b *flgBB) HipRoof(x0, y0, x1, y1, z, h, ov float64) {
	m, st := b.m, b.st
	m.SetMat(st.RoofM)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	hx, hy := (x1-x0)/2+ov, (y1-y0)/2+ov
	cur := b.roofCurve()
	rid := math.Max(0, hx-hy)
	ridY := math.Max(0, hy-hx)
	ring := func(q [2]float64) [][2]float64 {
		u := q[0]
		ax, ay := rid+(hx-rid)*u, ridY+(hy-ridY)*u
		return [][2]float64{{cx - ax, cy - ay}, {cx + ax, cy - ay}, {cx + ax, cy + ay}, {cx - ax, cy + ay}}
	}
	for i := 0; i+1 < len(cur); i++ {
		r0, r1 := ring(cur[i]), ring(cur[i+1])
		z0, z1 := z+cur[i][1]*h, z+cur[i+1][1]*h
		for j := 0; j < 4; j++ {
			k := (j + 1) % 4
			col := st.Roof
			if j == 1 || j == 2 {
				col = st.Roof.Scale(0.94)
			}
			m.Face(col, v3(r0[j][0], r0[j][1], z0), v3(r0[k][0], r0[k][1], z0), v3(r1[k][0], r1[k][1], z1), v3(r1[j][0], r1[j][1], z1))
		}
	}
	b.hipRows(ring, cur, z, h)
	r0 := ring(cur[0])
	m.ExtrudeZ(b.W, r0, z+cur[0][1]*h-0.03, z+cur[0][1]*h, 0.004, st.Roof2, st.Roof2)
	if rid > 0 || ridY > 0 {
		r := ring([2]float64{0, 1})
		m.SetMat(MatCut)
		m.Rod(v3(r[0][0], r[0][1], z+h), v3(r[2][0], r[2][1], z+h), 0.02, 0.02, 5, st.Roof2.Scale(0.8))
	}
	if st.K == flgSElf {
		m.SetMat(MatMetal)
		p := v3(cx, cy, z+h)
		m.LoftF(FrameAlong(p, p.Add(v3(0, 0, h*0.5)), v3(1, 0, 0)), []float64{0, h * 0.5}, [][][2]float64{secOctC(0.03, 0.03, 0.009), secOctC(0.004, 0.004, 0.001)}, st.Gold, true)
	}
	m.SetMat(MatCut)
}

func (b *flgBB) Spire(cx, cy, z, r, h float64, n int) {
	m, st := b.m, b.st
	m.SetMat(st.RoofM)
	var prof [][2]float64
	switch st.K {
	case flgSElf:
		prof = [][2]float64{{0, r * 1.18}, {0.06, r * 1.05}, {0.2, r * 0.7}, {0.45, r * 0.36}, {0.75, r * 0.14}, {1, 0.004}}
	case flgSDwarf:
		prof = [][2]float64{{0, r * 1.1}, {0.25, r * 0.85}, {0.25, r * 0.7}, {0.6, r * 0.42}, {0.6, r * 0.3}, {1, 0.004}}
		n = 4
	default:
		prof = [][2]float64{{0, r * 1.15}, {0.08, r * 1.02}, {1, 0.004}}
	}
	b.spireRows(cx, cy, z, h, prof, n, ternInt(st.K == flgSDwarf, 4, 7))
	m.SetMat(MatMetal)
	top := v3(cx, cy, z+h)
	m.Rod(top.Add(v3(0, 0, -0.02)), top.Add(v3(0, 0, h*0.18)), 0.012, 0.003, 5, st.Gold)
}

func (b *flgBB) Merlons(a, c V3, th, mh float64) {
	m, st := b.m, b.st
	d := c.Sub(a)
	L := d.Len()
	if L < 1e-6 {
		return
	}
	dir := d.Mul(1 / L)
	side := v3(-dir.Y, dir.X, 0)
	m.SetMat(MatCut)
	mid := lerp3(a, c, 0.5)
	flgBox(m, Frame{mid.Add(v3(0, 0, mh*0.25)), dir, side, v3(0, 0, 1)}, L/2, th/2, mh*0.25, st.Wall, st.Wall2)
	n := max(2, int(L/0.11))
	for i := 0; i < n; i++ {
		if i%2 == 1 && st.K != flgSDwarf {
			continue
		}
		t := (float64(i) + 0.5) / float64(n)
		p := lerp3(a, c, t)
		w := L / float64(n) * 0.5
		if st.K == flgSDwarf {
			fr := Frame{p.Add(v3(0, 0, mh*0.5)), dir, side, v3(0, 0, 1)}
			m.Extrude(Frame{fr.O, fr.X, fr.Y, fr.Z}, [][2]float64{{-w * 0.9, 0}, {w * 0.9, 0}, {w * 0.9, mh * 0.35}, {0, mh * 0.75}, {-w * 0.9, mh * 0.35}}, -th/2, th/2, 0, st.Wall, st.Wall2)
			continue
		}
		if st.K == flgSElf {
			fr := Frame{p.Add(v3(0, 0, mh*0.5)), dir, side, v3(0, 0, 1)}
			m.Extrude(fr, flgOpenProf(4, w*1.6, mh*0.6), -th/2, th/2, 0, st.Wall, st.Wall2)
			continue
		}
		flgBox(m, Frame{p.Add(v3(0, 0, mh*0.75)), dir, side, v3(0, 0, 1)}, w, th/2+0.004, mh*0.25, st.Wall, st.Wall2)
	}
}

func (b *flgBB) MerlonRect(x0, y0, x1, y1, z, th, mh float64) {
	b.Merlons(v3(x0, y0, z), v3(x1, y0, z), th, mh)
	b.Merlons(v3(x1, y0, z), v3(x1, y1, z), th, mh)
	b.Merlons(v3(x1, y1, z), v3(x0, y1, z), th, mh)
	b.Merlons(v3(x0, y1, z), v3(x0, y0, z), th, mh)
}

func (b *flgBB) Tower(cx, cy, z0, r, h float64, roof int) float64 {
	m, st := b.m, b.st
	n := 8
	f := b.W.At(cx, cy, 0)
	switch st.K {
	case flgSDwarf:
		m.SetMat(st.WallM)
		b.loftPlan(b.shift(flgPoly(r*1.15, 8, math.Pi/8), cx, cy), b.shift(flgPoly(r*0.9, 8, math.Pi/8), cx, cy), z0, z0+h, st.Wall, st.Wall2)
		m.SetMat(MatCut)
		m.ExtrudeZ(f, flgPoly(r*1.02, 8, math.Pi/8), z0+h-0.06, z0+h, 0.012, st.Trim, st.Wall2)
		m.SetMat(MatMetal)
		m.ExtrudeZ(f, flgPoly(r*1.08, 8, math.Pi/8), z0+h*0.45, z0+h*0.45+0.03, 0.006, st.Gold.Scale(0.8), st.Gold)
		b.towerCourses(cx, cy, z0, z0+h-0.06, r*1.15, r*0.915, 8)
	case flgSElf:
		m.SetMat(st.WallM)
		m.LoftF(f.At(0, 0, z0).Pitch(math.Pi/2), []float64{0, h * 0.08, h * 0.12, h * 0.86, h}, [][][2]float64{b.polySec(r*1.25, n), b.polySec(r*1.12, n), b.polySec(r*0.92, n), b.polySec(r*0.86, n), b.polySec(r*1.05, n)}, st.Wall, true)
		m.SetMat(MatMetal)
		m.ExtrudeZ(f, flgPoly(r*1.08, n, math.Pi/8), z0+h-0.035, z0+h, 0.008, st.Gold, st.Gold)
		b.towerCourses(cx, cy, z0+h*0.12, z0+h*0.86, r*0.92, r*0.86, n)
	case flgSHrs:
		m.SetMat(MatStone)
		m.ExtrudeZ(f, flgPoly(r*1.1, 8, math.Pi/8), z0, z0+h*0.3, 0.015, hexc(0x8a867a), hexc(0x9a968a))
		m.SetMat(MatLog)
		m.ExtrudeZ(f, flgPoly(r, 8, math.Pi/8), z0+h*0.3, z0+h, 0.01, st.Wall, st.Wall2)
		b.Band(cx-r*0.9, cy-r*0.9, cx+r*0.9, cy+r*0.9, z0+h-0.03, 0.03, 0.02, st.Gold.Scale(0.9))
		b.towerCourses(cx, cy, z0+h*0.3, z0+h-0.03, r, r, 8)
	default:
		m.SetMat(st.WallM)
		m.LoftF(f.At(0, 0, z0).Pitch(math.Pi/2), []float64{0, h * 0.12, h * 0.16, h}, [][][2]float64{b.polySec(r*1.18, n), b.polySec(r*1.06, n), b.polySec(r, n), b.polySec(r*0.97, n)}, st.Wall, true)
		m.SetMat(MatCut)
		m.ExtrudeZ(f, flgPoly(r*1.06, n, math.Pi/8), z0+h*0.12, z0+h*0.12+0.025, 0.006, st.Trim, st.Trim)
		m.ExtrudeZ(f, flgPoly(r*1.12, n, math.Pi/8), z0+h-0.05, z0+h, 0.01, st.Trim, st.Wall2)
		b.towerCourses(cx, cy, z0+h*0.16, z0+h-0.05, r, r*0.97, n)
	}
	for i := 0; i < 2; i++ {
		for _, a := range []float64{math.Pi / 2, 0, math.Pi * 0.25} {
			p := v3(cx+math.Cos(a)*r*0.98, cy+math.Sin(a)*r*0.98, z0+h*(0.35+0.3*float64(i)))
			out := v3(math.Cos(a), math.Sin(a), 0)
			fr := Frame{p, v3(-out.Y, out.X, 0), out, v3(0, 0, 1)}
			kind := 4
			if st.K == flgSElf {
				kind = 1
			}
			b.Slit(fr, r*0.22, h*0.14, kind)
		}
	}
	top := z0 + h
	switch roof {
	case -1:
	case 1:
		b.Spire(cx, cy, top, r*1.05, r*ternF(st.K == flgSElf, 3.4, 2.2), 8)
	case 2:
		b.towerCrown(cx, cy, top, r)
		b.Spire(cx, cy, top, r*0.62, r*1.6, 8)
	default:
		b.towerCrown(cx, cy, top, r)
	}
	return top
}

func (b *flgBB) towerCrown(cx, cy, z, r float64) {
	p := b.shift(flgPoly(r*1.1, 8, math.Pi/8), cx, cy)
	for i := range p {
		j := (i + 1) % len(p)
		b.Merlons(v3(p[i][0], p[i][1], z), v3(p[j][0], p[j][1], z), 0.035, 0.09)
	}
	b.m.SetMat(MatCut)
	b.m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(r*1.05, 8, math.Pi/8), z, z+0.012, 0.004, b.st.Wall.Scale(0.8), b.st.Wall.Scale(0.75))
}

func (b *flgBB) polySec(r float64, n int) [][2]float64 {
	return flgPoly(r, n, math.Pi/float64(n))
}

func (b *flgBB) shift(p [][2]float64, dx, dy float64) [][2]float64 {
	out := make([][2]float64, len(p))
	for i, q := range p {
		out[i] = [2]float64{q[0] + dx, q[1] + dy}
	}
	return out
}

func (b *flgBB) Banner(x, y, z, h float64) {
	f := flgBanner(b.m, v3(x, y, z), h, h*0.28, h*0.42, 0.15, b.st.Wood, b.st.Cloth, b.st.Gold)
	flgEmblem(b.m, f.At(0, 0.003, 0), b.st.Emb, h*0.2, b.st.Gold.Mix(hexc(0xffffff), 0.4))
}

func (b *flgBB) WallBanner(f Frame, w, h float64) {
	m, st := b.m, b.st
	m.SetMat(MatCloth)
	m.Face(st.Cloth, f.P(-w/2, 0.02, 0), f.P(w/2, 0.02, 0), f.P(w/2, 0.02, -h*0.85), f.P(0, 0.02, -h), f.P(-w/2, 0.02, -h*0.85))
	m.SetMat(MatMetal)
	m.Rod(f.P(-w*0.6, 0.025, 0), f.P(w*0.6, 0.025, 0), 0.006, 0.006, 5, st.Gold)
	flgEmblem(m, f.At(0, 0.022, -h*0.42), st.Emb, w*0.75, st.Gold.Mix(hexc(0xffffff), 0.45))
}

func (b *flgBB) Emblem(f Frame, s float64) {
	m, st := b.m, b.st
	m.SetMat(MatCut)
	disc := flgPoly(s/2, 10, 0)
	m.Extrude(Frame{f.O, f.X, f.Y, f.Z}, disc, 0, 0.012, 0.004, st.Trim, st.Cloth)
	flgEmblem(m, f.At(0, 0.0135, 0), st.Emb, s*0.8, st.Gold.Mix(hexc(0xffffff), 0.3))
}

func (b *flgBB) Brazier(x, y, z, s float64) {
	m, st := b.m, b.st
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W.At(x, y, 0), flgPoly(s*0.5, 6, 0), z, z+s*1.2, s*0.08, st.Trim, st.Trim)
	m.SetMat(MatMetal)
	m.Lathe(x, y, z+s*1.2, s*0.4, [][2]float64{{0, s * 0.35}, {1, s * 0.7}}, 6, hexc(0x3a3836), false)
	m.GlowDot(st.Glow, v3(x, y, z+s*1.65), s*0.45)
}

func (b *flgBB) Statue(L flgLook, p V3, k, yaw float64, stone RGB) {
	tmp := NewMesh()
	c := &SFCtx{PC: b.PC, Main: stone, Metal: stone}
	L.B.Lo = true
	flgFigure(tmp, c, L)
	cy, sy := math.Cos(yaw), math.Sin(yaw)
	tmp.Transform(func(q V3) V3 {
		q = q.Mul(k)
		return v3(p.X+q.X*cy-q.Y*sy, p.Y+q.X*sy+q.Y*cy, p.Z+q.Z)
	})
	for _, pt := range tmp.Parts {
		for i := range pt.F {
			f := &pt.F[i]
			l := (f.C.R*0.3 + f.C.G*0.59 + f.C.B*0.11)
			f.C = stone.Scale(0.75 + 0.45*l)
			f.M = MatCut
			f.Glow = false
		}
	}
	b.m.Append(tmp)
	b.m.Begin(1)
}

func (b *flgBB) Crates(x, y, z, s float64) {
	m, st := b.m, b.st
	m.SetMat(MatPlank)
	m.BevelBox(b.W.At(x, y, z+s*0.5), s*0.5, s*0.5, s*0.5, s*0.06, st.Wood, st.Wood.Scale(1.1))
	m.BevelBox(b.W.At(x+s*0.9, y+s*0.2, z+s*0.35), s*0.35, s*0.35, s*0.35, s*0.05, st.Wood.Scale(0.9), st.Wood)
	m.Lathe(x+s*0.2, y+s*1.0, z, s*0.9, [][2]float64{{0, s * 0.3}, {0.5, s * 0.36}, {1, s * 0.3}}, 8, st.Wood.Scale(0.95), true)
	m.SetMat(MatMetal)
	for _, t := range []float64{0.2, 0.8} {
		m.Lathe(x+s*0.2, y+s*1.0, z+s*0.9*t-0.006, 0.012, [][2]float64{{0, s*0.33 + 0.004}, {1, s*0.33 + 0.004}}, 8, hexc(0x3a3836), false)
	}
}

func (b *flgBB) Tree(x, y, z, h float64, mallorn bool) {
	m := b.m
	bark, leaf := hexc(0x5a4a38), hexc(0x4e6e3a)
	if mallorn {
		bark, leaf = hexc(0xc8c8c0), hexc(0xd0b858)
	}
	m.SetMat(MatBark)
	flgBranch(m, v3(x, y, z), v3(x, y, z+h*0.62), h*0.06, h*0.035, x*7+y, bark)
	m.SetMat(MatLeaf)
	for i, q := range [][3]float64{{0, 0, 0.72}, {0.14, 0.06, 0.6}, {-0.1, -0.1, 0.62}} {
		px, py := x+q[0]*h, y+q[1]*h
		r := math.Min(h*0.22, math.Max(0.03, math.Min(math.Min(px, py), math.Min(b.S-px, b.S-py))-0.03)/1.3)
		flgTuft(m, v3(px, py, z+q[2]*h), r, float64(i)+x, leaf.Scale(0.9+0.08*float64(i)))
	}
}

func flgBox(m *Mesh, f Frame, hx, hy, hz float64, side, top RGB) {
	P := func(x, y, z float64) V3 {
		return f.P(x*hx, y*hy, z*hz)
	}
	m.Face(top, P(-1, -1, 1), P(1, -1, 1), P(1, 1, 1), P(-1, 1, 1))
	m.Face(side, P(-1, -1, -1), P(1, -1, -1), P(1, -1, 1), P(-1, -1, 1))
	m.Face(side, P(1, -1, -1), P(1, 1, -1), P(1, 1, 1), P(1, -1, 1))
	m.Face(side, P(1, 1, -1), P(-1, 1, -1), P(-1, 1, 1), P(1, 1, 1))
	m.Face(side, P(-1, 1, -1), P(-1, -1, -1), P(-1, -1, 1), P(-1, 1, 1))
}

func (b *flgBB) Slit(f Frame, w, h float64, kind int) {
	m, st := b.m, b.st
	m.SetMat(MatCut)
	pr := flgOpenProf(kind, w*1.6, h*1.12)
	pts := make([]V3, len(pr))
	for i, q := range pr {
		pts[i] = f.P(q[0], 0.006, q[1]-h*0.06)
	}
	m.Face(st.Trim, pts...)
	pr = flgOpenProf(kind, w, h)
	for i, q := range pr {
		pts[i] = f.P(q[0], 0.01, q[1])
	}
	m.SetMat(MatFlat)
	m.Face(st.Win, pts[:len(pr)]...)
}

func flgBldStyle(f *SFFaction, k BKind) int {
	s := flgFacStyle(f)
	if s == flgSTln {
		switch k {
		case BHouse, BFarm, BMill, BLumber, BStable, BNursery, BSpecA:
			return flgSHrs
		}
	}
	return s
}

func flgBuilding(m *Mesh, k BKind, c *SFBCtx) bool {
	if c == nil || c.F == nil {
		return false
	}
	b := flgNewBB(m, c, flgBldStyle(c.F, k))
	if pltrGoodBuilding(b, k) {
		pltrGoodFinish(b, m, k, c)
		return true
	}
	switch k {
	case BTownCenter:
		flgFortress(b)
	case BHouse:
		flgHouse(b)
	case BLumber:
		flgLumber(b)
	case BMining:
		flgMine(b)
	case BMill:
		flgMill(b)
	case BFarm:
		flgFarm(b)
	case BDock:
		flgDock(b)
	case BBarracks:
		flgBarracks(b)
	case BArchery:
		flgArchery(b)
	case BStable:
		flgStable(b)
	case BBlacksmith:
		flgSmithy(b, false)
	case BTech:
		flgSmithy(b, true)
	case BMarket:
		flgMarket(b)
	case BMonastery:
		flgHealing(b)
	case BUniversity:
		flgLibrary(b)
	case BSiege:
		flgWorkshop(b)
	case BCastle:
		flgCastle(b)
	case BTower:
		flgWatch(b, 0)
	case BDefInf:
		flgWatch(b, 1)
	case BDefVeh:
		flgDefTower(b, false)
	case BDefAir:
		flgDefTower(b, true)
	case BWonder:
		flgWonder(b)
	case BAirbase:
		flgAerie(b)
	case BNursery:
		flgPen(b)
	case BSpecA:
		flgInn(b)
	case BSpecB:
		flgCouncil(b)
	case BShieldGen:
		flgWard(b)
	case BPowerGen:
		flgMageTower(b)
	case BWall, BPalisade:
		m.Append(flgWallMesh(c.F, c.PC, 5, false))
		m.ZBuf = true
	case BGate, BPalGate:
		m.Append(flgGateMesh(c.F, c.PC, 0, false, false))
		m.ZBuf = true
	default:
		return false
	}
	switch k {
	case BFarm, BDock, BWonder, BWall, BPalisade, BGate, BPalGate:
	case BTownCenter, BCastle, BMarket, BAirbase, BNursery, BShieldGen:
		b.yard(false)
	default:
		b.yard(true)
	}
	switch k {
	case BWall, BPalisade, BGate, BPalGate:
	default:
		dltgFitFootprint(m, c.S)
	}
	return true
}

func flgHouse(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	b.Ground(0.03)
	switch st.K {
	case flgSElf:
		flgMallorn(b, S/2, S/2, 0.03, S*0.62, b.A >= 2)
		return
	case flgSDwarf:
		m.SetMat(MatRock)
		m.LoftF(b.W.At(S*0.5, S*0.25, 0.03).Pitch(math.Pi/2), []float64{0, S * 0.3, S * 0.5}, [][][2]float64{flgIrr(S*0.2, S*0.46, 7, 1, 0.18), flgIrr(S*0.16, S*0.38, 7, 2, 0.22), flgIrr(S*0.07, S*0.16, 7, 3, 0.2)}, hexc(0x6a6864), true)
		z := b.Plinth(S*0.18, S*0.32, S*0.82, S*0.86, 0.03, 0.06)
		b.Block(S*0.22, S*0.36, S*0.78, S*0.82, z, z+S*0.26)
		b.HipRoof(S*0.22, S*0.36, S*0.78, S*0.82, z+S*0.26, S*0.14, 0.04)
		b.Door(b.faceFrame(S*0.22, S*0.36, S*0.78, S*0.82, 0, 0.5, z), S*0.13, S*0.2)
		b.WinRow(S*0.22, S*0.36, S*0.78, S*0.82, 1, z+S*0.08, S*0.06, S*0.1, 2, b.A >= 2)
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(S*0.66, S*0.5, 0), flgRect(-0.06, -0.06, 0.06, 0.06), z, z+S*0.5, 0.012, st.Trim, st.Wall2)
		m.GlowDot(st.Glow.Scale(0.6), v3(S*0.66, S*0.5, z+S*0.51), 0.03)
		return
	}
	x0, y0, x1, y1 := S*0.2, S*0.24, S*0.8, S*0.78
	z := 0.03
	if st.K != flgSHrs {
		z = b.Plinth(x0-0.04, y0-0.04, x1+0.04, y1+0.04, z, 0.05)
	}
	h := S * 0.24
	b.Block(x0, y0, x1, y1, z, z+h)
	if st.K == flgSHrs {
		b.Gable(x0, y0, x1, y1, z+h, S*0.36, 0.08, false)
	} else {
		b.Gable(x0, y0, x1, y1, z+h, S*0.2, 0.06, true)
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(x1-0.12, y0+0.15, 0), flgRect(-0.05, -0.05, 0.05, 0.05), z+h, z+h+S*0.24, 0.01, st.Trim, st.Wall2)
	}
	b.Door(b.faceFrame(x0, y0, x1, y1, 0, 0.32, z), S*0.11, S*0.16)
	b.WinRow(x0, y0, x1, y1, 0, z+S*0.08, S*0.06, S*0.08, 1, b.A >= 2)
	b.WinRow(x0, y0, x1, y1, 1, z+S*0.08, S*0.06, S*0.08, 2, b.A >= 2)
	if st.K == flgSHrs {
		m.SetMat(MatPlank)
		for _, x := range []float64{x0 + 0.12, x0 + 0.42} {
			m.ExtrudeZ(b.W.At(x, y1+0.22, 0), secOctC(0.04, 0.04, 0.01), z, z+h*0.85, 0.005, st.Wood, st.Wood)
		}
		m.SetMat(MatThatch)
		m.Extrude(Frame{v3(x0+0.27, y1, z+h*0.85), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.02, 0.06}, {0.28, -0.04}, {0.28, -0.0}, {-0.02, 0.1}}, -0.2, 0.2, 0.005, st.Roof2, st.Roof)
		m.SetMat(MatLog)
		for i := 0; i < 5; i++ {
			yy := y0 + 0.15 + float64(i%3)*0.08
			zz := z + 0.04 + float64(i/3)*0.07
			m.LoftF(Frame{v3(x1+0.05, yy, zz), v3(0, 0, 0).Add(v3(1, 0, 0)), v3(0, 1, 0), v3(0, 0, 1)}, []float64{0, 0.22}, [][][2]float64{secOctC(0.07, 0.07, 0.02), secOctC(0.07, 0.07, 0.02)}, st.Wood.Scale(0.9+0.05*float64(i%2)), true)
		}
	}
	if b.A >= 1 {
		b.Banner(x1+0.1, y1+0.12, z, S*0.42)
	}
}

func flgMallorn(b *flgBB, cx, cy, z, h float64, talan2 bool) {
	m, st := b.m, b.st
	bark, leaf := hexc(0xc4c6be), hexc(0xd2b85a)
	m.SetMat(MatBark)
	for i := 0; i < 6; i++ {
		a := float64(i)/6*2*math.Pi + 0.3
		flgBranch(m, v3(cx, cy, z+h*0.12), v3(cx+math.Cos(a)*h*0.2, cy+math.Sin(a)*h*0.2, z), h*0.045, h*0.015, float64(i), bark.Scale(0.92))
	}
	m.LoftF(b.W.At(cx, cy, z).Pitch(math.Pi/2), []float64{0, h * 0.15, h * 0.5, h * 0.8, h * 0.95}, [][][2]float64{flgIrr(h*0.1, h*0.1, 9, 1, 0.12), flgIrr(h*0.075, h*0.075, 9, 2, 0.1), flgIrr(h*0.06, h*0.06, 9, 3, 0.08), flgIrr(h*0.045, h*0.045, 9, 4, 0.08), flgIrr(h*0.02, h*0.02, 9, 5, 0.05)}, bark, true)
	for i := 0; i < 5; i++ {
		a := float64(i)/5*2*math.Pi + 0.6
		zz := z + h*(0.55+0.08*float64(i%3))
		tip := v3(cx+math.Cos(a)*h*0.34, cy+math.Sin(a)*h*0.34, zz+h*0.12)
		flgBranch(m, v3(cx, cy, zz), tip, h*0.03, h*0.012, float64(i)+10, bark)
		flgTuft(m, tip.Add(v3(0, 0, h*0.04)), h*0.13, float64(i)+cx, leaf.Scale(0.92+0.04*float64(i%3)))
	}
	flgTuft(m, v3(cx, cy, z+h*0.9), h*0.17, 7, leaf)
	flgTuft(m, v3(cx+h*0.08, cy-h*0.05, z+h*0.78), h*0.14, 9, leaf.Scale(0.95))
	tz := z + h*0.42
	m.SetMat(MatPlank)
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(h*0.26, 12, 0), tz, tz+h*0.025, 0.006, st.Wall.Scale(0.85), st.Wall2)
	m.SetMat(MatMarble)
	for i := 0; i < 12; i++ {
		a := float64(i) / 12 * 2 * math.Pi
		p := v3(cx+math.Cos(a)*h*0.25, cy+math.Sin(a)*h*0.25, tz+h*0.025)
		m.Rod(p, p.Add(v3(0, 0, h*0.07)), 0.008, 0.007, 4, st.Wall2)
	}
	m.Torus(v3(cx, cy, tz+h*0.1), v3(0, 0, 1), h*0.25, 0.008, 16, 4, st.Gold)
	m.SetMat(MatBark)
	for i := 0; i < 4; i++ {
		a := float64(i)/4*2*math.Pi + 0.4
		flgBranch(m, v3(cx, cy, tz-h*0.12), v3(cx+math.Cos(a)*h*0.22, cy+math.Sin(a)*h*0.22, tz), h*0.02, h*0.012, float64(i)+20, bark)
	}
	m.SetMat(MatMarble)
	for i := 0; i < 10; i++ {
		a := float64(i) * 0.7
		zz := z + h*0.04 + float64(i)*h*0.038
		p := v3(cx+math.Cos(a)*h*0.11, cy+math.Sin(a)*h*0.11, zz)
		m.BevelBox(Frame{p, v3(-math.Sin(a), math.Cos(a), 0), v3(math.Cos(a), math.Sin(a), 0), v3(0, 0, 1)}, h*0.03, h*0.03, 0.008, 0.003, st.Wall2, st.Wall2)
	}
	if talan2 {
		t2 := z + h*0.66
		m.SetMat(MatPlank)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(h*0.15, 10, 0), t2, t2+h*0.02, 0.005, st.Wall.Scale(0.85), st.Wall2)
		m.SetMat(MatMarble)
		for i := 0; i < 5; i++ {
			a := float64(i) / 5 * 2 * math.Pi
			p := v3(cx+math.Cos(a)*h*0.13, cy+math.Sin(a)*h*0.13, t2)
			m.Rod(p, p.Add(v3(0, 0, h*0.1)), 0.008, 0.007, 4, st.Wall2)
		}
		b.Spire(cx, cy, t2+h*0.1, h*0.15, h*0.14, 10)
	}
	if b.A >= 1 {
		m.GlowDot(st.Glow, v3(cx+h*0.2, cy+h*0.12, tz+h*0.12), 0.03)
		m.GlowDot(st.Glow, v3(cx-h*0.18, cy+h*0.16, tz+h*0.12), 0.03)
	}
}

func flgLumber(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	x0, y0, x1, y1 := S*0.12, S*0.14, S*0.62, S*0.66
	b.Block(x0, y0, x1, y0+0.12, z, z+S*0.3)
	b.Block(x0, y0, x0+0.12, y1, z, z+S*0.3)
	m.SetMat(ternMat(st.K == flgSDwarf, MatCut, MatPlank))
	for _, q := range [][2]float64{{x1, y1}, {x1, (y0 + y1) / 2}, {(x0 + x1) / 2, y1}} {
		if st.K == flgSDwarf || st.K == flgSTrn || st.K == flgSTln {
			b.Column(q[0], q[1], z, z+S*0.3, 0.028)
		} else {
			m.ExtrudeZ(b.W.At(q[0], q[1], 0), secOctC(0.06, 0.06, 0.014), z, z+S*0.3, 0.006, st.Wood, st.Wood)
		}
	}
	if st.K == flgSElf || st.K == flgSDwarf {
		b.HipRoof(x0, y0, x1, y1, z+S*0.3, S*0.16, 0.06)
	} else {
		b.Gable(x0, y0, x1, y1, z+S*0.3, S*ternF(st.K == flgSHrs, 0.28, 0.16), 0.06, true)
	}
	m.SetMat(MatPlank)
	for _, x := range []float64{x0 + 0.25, x1 - 0.2} {
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(x+s*0.08, (y0+y1)/2-0.12, z), v3(x, (y0+y1)/2, z+0.18), 0.012, 0.012, 4, st.Wood)
			m.Rod(v3(x+s*0.08, (y0+y1)/2+0.12, z), v3(x, (y0+y1)/2, z+0.18), 0.012, 0.012, 4, st.Wood)
		}
	}
	m.SetMat(MatBark)
	m.LoftF(Frame{v3(x0+0.12, (y0+y1)/2, z+0.22), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, []float64{0, x1 - x0 - 0.15}, [][][2]float64{flgIrr(0.06, 0.06, 7, 1, 0.08), flgIrr(0.055, 0.055, 7, 2, 0.08)}, hexc(0x6a5038), true)
	for i := 0; i < 6; i++ {
		row := []int{0, 0, 0, 1, 1, 2}[i]
		col := []float64{0, 1, 2, 0.5, 1.5, 1}[i]
		yy := S*0.74 + col*0.11
		zz := z + 0.055 + float64(row)*0.09
		m.SetMat(MatBark)
		m.LoftF(Frame{v3(S*0.3, yy, zz), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, []float64{0, S * 0.5}, [][][2]float64{flgIrr(0.055, 0.055, 7, float64(i), 0.08), flgIrr(0.05, 0.05, 7, float64(i)+1, 0.08)}, hexc(0x5a4632).Scale(0.95+0.03*float64(i%3)), false)
		m.SetMat(MatPlank)
		m.Face(hexc(0xc8a878), v3(S*0.8, yy-0.045, zz-0.03), v3(S*0.8, yy+0.045, zz-0.03), v3(S*0.8, yy+0.045, zz+0.03), v3(S*0.8, yy-0.045, zz+0.03))
	}
	m.SetMat(MatBark)
	m.Lathe(S*0.78, S*0.3, z, 0.12, [][2]float64{{0, 0.1}, {1, 0.085}}, 8, hexc(0x5a4632), true)
	flgAxe(m, v3(S*0.78, S*0.3, z+0.2), v3(0.3, 0.1, 1).Norm(), 0.22, 0.05, 0.5, 0, flgSteel, st.Wood, st.Gold)
	if b.A >= 1 {
		b.Crates(S*0.78, S*0.42, z, 0.12)
	}
}

func flgMine(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	m.SetMat(MatRock)
	rock := hexc(0x7a7670)
	m.LoftF(b.W.At(S*0.48, S*0.32, z).Pitch(math.Pi/2), []float64{0, S * 0.2, S * 0.38, S * 0.5}, [][][2]float64{flgIrr(S*0.32, S*0.44, 9, 1, 0.16), flgIrr(S*0.28, S*0.38, 9, 2, 0.22), flgIrr(S*0.18, S*0.24, 9, 3, 0.25), flgIrr(S*0.07, S*0.08, 9, 4, 0.25)}, rock, true)
	b.crags(S*0.48, S*0.32, z, S*0.34, S*0.3, S*0.5, 5+2*int(b.A), rock)
	if b.A >= 1 {
		m.SetMat(MatPlank)
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(S*0.48+s*S*0.2, S*0.8, z), v3(S*0.48+s*S*0.2, S*0.8, z+S*0.3), 0.018, 0.016, 6, st.Wood)
			m.Rod(v3(S*0.48+s*S*0.2, S*0.8, z+S*0.3), v3(S*0.48+s*S*0.17, S*0.66, z+S*0.37), 0.014, 0.014, 5, st.Wood.Scale(0.9))
		}
		m.Face(st.Wood.Scale(0.8), v3(S*0.26, S*0.81, z+S*0.3), v3(S*0.7, S*0.81, z+S*0.3), v3(S*0.67, S*0.66, z+S*0.375), v3(S*0.29, S*0.66, z+S*0.375))
		flgAxe(m, v3(S*0.3, S*0.9, z+0.1), v3(0.2, 0.3, 1).Norm(), 0.2, 0.1, 0.6, 3, flgIron, st.Wood, flgIron)
	}
	if b.A >= 3 {
		p := v3(S*0.82, S*0.4, z)
		m.SetMat(MatPlank)
		flgBeam(m, p, p.Add(v3(0, 0, S*0.5)), 0.05, st.Wood)
		flgBeam(m, p.Add(v3(0, -0.02, S*0.46)), p.Add(v3(0, S*0.3, S*0.56)), 0.04, st.Wood.Scale(0.9))
		flgBeam(m, p.Add(v3(0, 0, S*0.25)), p.Add(v3(0, S*0.16, S*0.5)), 0.03, st.Wood.Scale(0.85))
		m.SetMat(MatFlat)
		m.Rod(p.Add(v3(0, S*0.28, S*0.55)), p.Add(v3(0, S*0.28, 0.16)), 0.004, 0.004, 3, hexc(0xb6a47c))
		dtBCrate(m, dtBPalStone(b.c, st.Roof), p.X, p.Y+S*0.28, z+0.06, 0.1, 0.2, st.Wood)
	}
	fr := Frame{v3(S*0.48, S*0.66, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.SetMat(MatFlat)
	m.Extrude(fr, flgOpenProf(ternInt(st.K == flgSDwarf, 2, 0), S*0.28, S*0.34), -0.1, 0.03, 0.004, hexc(0x141210), hexc(0x141210))
	if st.K == flgSDwarf {
		m.SetMat(MatCut)
		m.Extrude(fr, [][2]float64{{-S * 0.22, 0}, {-S * 0.15, 0}, {-S * 0.15, S * 0.3}, {-S * 0.09, S * 0.38}, {S * 0.09, S * 0.38}, {S * 0.15, S * 0.3}, {S * 0.15, 0}, {S * 0.22, 0}, {S * 0.22, S * 0.34}, {S * 0.12, S * 0.46}, {-S * 0.12, S * 0.46}, {-S * 0.22, S * 0.34}}, 0, 0.08, 0.01, st.Wall, st.Wall2)
		m.SetMat(MatMetal)
		m.Groove(fr.P(-S*0.12, 0.081, S*0.42), fr.P(S*0.12, 0.081, S*0.42), fr.Y, 0.02, st.Gold)
		for _, s := range []float64{-1, 1} {
			b.Brazier(S*0.48+s*S*0.28, S*0.74, z, 0.07)
		}
	} else {
		m.SetMat(MatPlank)
		for _, s := range []float64{-1, 1} {
			m.ExtrudeZ(b.W.At(S*0.48+s*S*0.15, S*0.68, 0), secOctC(0.06, 0.06, 0.014), z, z+S*0.33, 0.006, st.Wood, st.Wood)
		}
		m.BevelBox(b.W.At(S*0.48, S*0.68, z+S*0.35), S*0.2, 0.04, 0.035, 0.008, st.Wood, st.Wood.Scale(1.1))
		m.SetMat(MatMetal)
		m.Rod(v3(S*0.48, S*0.71, z+S*0.33), v3(S*0.48, S*0.71, z+S*0.26), 0.004, 0.004, 4, hexc(0x333333))
		m.GlowDot(hexc(0xffc070), v3(S*0.48, S*0.72, z+S*0.25), 0.025)
	}
	m.SetMat(MatMetal)
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(S*0.48+s*0.06, S*0.62, z+0.01), v3(S*0.48+s*0.06, S*0.96, z+0.01), 0.008, 0.008, 4, hexc(0x55585a))
	}
	m.SetMat(MatPlank)
	for i := 0; i < 6; i++ {
		y := S*0.64 + float64(i)*0.06
		m.BevelBox(b.W.At(S*0.48, y, z+0.004), 0.1, 0.015, 0.006, 0.002, st.Wood, st.Wood)
	}
	cf := b.W.At(S*0.48, S*0.86, z+0.07)
	m.Extrude(Frame{cf.O, v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.1, 0}, {0.1, 0}, {0.13, 0.1}, {-0.13, 0.1}}, -0.08, 0.08, 0.006, st.Wood, st.Wood.Scale(1.1))
	m.SetMat(MatRock)
	m.LoftF(cf.At(0, 0, 0.1).Pitch(math.Pi/2), []float64{0, 0.04}, [][][2]float64{flgIrr(0.1, 0.07, 6, 1, 0.2), flgIrr(0.04, 0.03, 6, 2, 0.2)}, hexc(0x8a7a5a), true)
	m.SetMat(MatMetal)
	for _, s := range []float64{-1, 1} {
		for _, d := range []float64{-0.06, 0.06} {
			m.Wheel(Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, cf.O.Add(v3(s*0.085, d, -0.035)), 0.035, 0.015, 8, hexc(0x4a4a4a), hexc(0x2a2a2a))
		}
	}
	m.SetMat(MatRock)
	for i, q := range [][2]float64{{0.8, 0.78}, {0.86, 0.6}, {0.18, 0.8}} {
		m.LoftF(b.W.At(S*q[0], S*q[1], z).Pitch(math.Pi/2), []float64{0, 0.08, 0.13}, [][][2]float64{flgIrr(0.14, 0.12, 7, float64(i), 0.25), flgIrr(0.09, 0.08, 7, float64(i)+1, 0.25), flgIrr(0.02, 0.02, 7, 2, 0.1)}, ternRGB(i == 1, hexc(0xb0a070), hexc(0x8a8680)), true)
	}
	if b.A >= 2 && st.K != flgSDwarf {
		m.SetMat(MatPlank)
		m.ExtrudeZ(b.W.At(S*0.2, S*0.24, 0), flgRect(-0.12, -0.1, 0.12, 0.1), z, z+0.16, 0.008, st.Wood, st.Wood)
		b.Gable(S*0.08, S*0.14, S*0.32, S*0.34, z+0.16, 0.12, 0.03, true)
	}
}

func flgMill(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	switch st.K {
	case flgSDwarf:
		zz := b.Plinth(S*0.18, S*0.2, S*0.78, S*0.74, z, 0.06)
		b.Block(S*0.22, S*0.24, S*0.74, S*0.7, zz, zz+S*0.3)
		b.HipRoof(S*0.22, S*0.24, S*0.74, S*0.7, zz+S*0.3, S*0.14, 0.04)
		b.Door(b.faceFrame(S*0.22, S*0.24, S*0.74, S*0.7, 0, 0.4, zz), S*0.12, S*0.2)
		m.SetMat(MatCut)
		m.LatheAxis(v3(S*0.76, S*0.48, zz+S*0.2), v3(1, 0, 0), 0.07, [][2]float64{{0, S * 0.17}, {1, S * 0.17}}, 12, st.Wall2, true)
		m.SetMat(MatMetal)
		m.Rod(v3(S*0.74, S*0.48, zz+S*0.2), v3(S*0.86, S*0.48, zz+S*0.2), 0.02, 0.02, 6, st.Gold)
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(S*0.3, S*0.32, 0), flgRect(-0.06, -0.06, 0.06, 0.06), zz+S*0.3, zz+S*0.62, 0.01, st.Trim, st.Wall2)
		m.GlowDot(st.Glow.Scale(0.5), v3(S*0.3, S*0.32, zz+S*0.63), 0.03)
	case flgSElf:
		m.SetMat(MatFlat)
		m.ExtrudeZ(b.W, flgRect(S*0.1, S*0.7, S*0.9, S*0.86), z-0.01, z+0.005, 0.002, hexc(0x5a8a9a), hexc(0x6a9aaa))
		zz := b.Plinth(S*0.2, S*0.2, S*0.72, S*0.66, z, 0.05)
		b.Block(S*0.24, S*0.24, S*0.68, S*0.62, zz, zz+S*0.26)
		b.HipRoof(S*0.24, S*0.24, S*0.68, S*0.62, zz+S*0.26, S*0.24, 0.08)
		b.Door(b.faceFrame(S*0.24, S*0.24, S*0.68, S*0.62, 0, 0.35, zz), S*0.1, S*0.17)
		m.SetMat(MatPlank)
		fva := v3(S*0.6, S*0.76, zz+S*0.12)
		m.Wheel(Frame{v3(0, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, fva, S*0.16, 0.05, 12, st.Wood, st.Gold)
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			m.BevelBox(Frame{fva.Add(v3(0, math.Cos(a)*S*0.15, math.Sin(a)*S*0.15)), v3(1, 0, 0), v3(0, math.Cos(a), math.Sin(a)), v3(0, -math.Sin(a), math.Cos(a))}, 0.03, 0.025, 0.004, 0.002, st.Wood, st.Wood)
		}
	default:
		dltgWindmill(b, z)
	}
	m.SetMat(MatCloth)
	for i := 0; i < 4; i++ {
		p := v3(S*0.78+float64(i%2)*0.1, S*0.76+float64(i/2)*0.09, z)
		m.LoftF(b.W.At(p.X, p.Y, p.Z).Pitch(math.Pi/2), []float64{0, 0.05, 0.11, 0.13}, [][][2]float64{flgIrr(0.05, 0.045, 6, float64(i), 0.1), flgIrr(0.055, 0.05, 6, float64(i)+1, 0.1), flgIrr(0.035, 0.03, 6, 2, 0.1), flgIrr(0.015, 0.015, 6, 3, 0.1)}, hexc(0xc8b488), true)
	}
}

func flgFarm(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.02)
	m.SetMat(MatGround)
	soil := hexc(0x6a5034)
	m.ExtrudeZ(b.W, flgRect(S*0.06, S*0.06, S*0.94, S*0.94), z, z+0.02, 0.006, soil.Scale(0.9), soil)
	z += 0.02
	crop := hexc(0x9aa848).Mix(hexc(0xd8c070), b.A/3)
	if st.K == flgSDwarf {
		crop = hexc(0x8a9a5a).Mix(hexc(0xb0a060), b.A/3)
	}
	n := 9
	for i := 0; i < n; i++ {
		y := S*0.1 + (S*0.6)*(float64(i)+0.5)/float64(n)
		m.SetMat(MatGround)
		m.Extrude(Frame{v3(S*0.1, y, z), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.06, 0}, {0.06, 0}, {0, 0.035}}, -S*0.8, 0, 0.003, soil.Scale(1.1), soil.Scale(1.15))
		m.SetMat(MatLeaf)
		m.Extrude(Frame{v3(S*0.1, y, z+0.03), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.035, 0}, {0.035, 0}, {0.02, 0.09 + 0.02*b.A}, {-0.02, 0.09 + 0.02*b.A}}, -S*0.79, -0.01, 0.003, crop.Scale(0.85), crop)
	}
	if st.K == flgSElf {
		m.SetMat(MatMarble)
		for _, e := range [][4]float64{{0.06, 0.06, 0.94, 0.06}, {0.94, 0.06, 0.94, 0.94}, {0.06, 0.94, 0.06, 0.06}} {
			a, c := v3(S*e[0], S*e[1], z), v3(S*e[2], S*e[3], z)
			d := c.Sub(a)
			m.BevelBox(Frame{lerp3(a, c, 0.5).Add(v3(0, 0, 0.04)), d.Norm(), v3(-d.Norm().Y, d.Norm().X, 0), v3(0, 0, 1)}, d.Len()/2, 0.03, 0.04, 0.01, st.Wall, st.Wall2)
		}
	} else {
		m.SetMat(MatPlank)
		fence := st.Wood
		for _, e := range [][4]float64{{0.06, 0.06, 0.94, 0.06}, {0.94, 0.06, 0.94, 0.94}, {0.06, 0.94, 0.06, 0.06}} {
			a, c := v3(S*e[0], S*e[1], z), v3(S*e[2], S*e[3], z)
			np := 6
			for i := 0; i <= np; i++ {
				p := lerp3(a, c, float64(i)/float64(np))
				m.ExtrudeZ(b.W.At(p.X, p.Y, 0), secOctC(0.03, 0.03, 0.008), z, z+0.16, 0.004, fence, fence.Scale(1.1))
			}
			for _, h := range []float64{0.07, 0.13} {
				m.Rod(a.Add(v3(0, 0, h)), c.Add(v3(0, 0, h)), 0.01, 0.01, 4, fence.Scale(0.95))
			}
		}
	}
	x0, y0, x1, y1 := S*0.58, S*0.74, S*0.9, S*0.92
	b.Block(x0, y0, x1, y1, z, z+S*0.1)
	if st.K == flgSElf || st.K == flgSDwarf {
		b.HipRoof(x0, y0, x1, y1, z+S*0.1, S*0.08, 0.03)
	} else {
		b.Gable(x0, y0, x1, y1, z+S*0.1, S*ternF(st.K == flgSHrs, 0.13, 0.08), 0.03, true)
	}
	b.Door(b.faceFrame(x0, y0, x1, y1, 0, 0.5, z), S*0.06, S*0.08)
	m.SetMat(MatPlank)
	ith := v3(S*0.3, S*0.4, z)
	m.Rod(ith, ith.Add(v3(0, 0, 0.36)), 0.01, 0.01, 4, st.Wood)
	m.Rod(ith.Add(v3(0, -0.12, 0.27)), ith.Add(v3(0, 0.12, 0.27)), 0.008, 0.008, 4, st.Wood)
	m.SetMat(MatCloth)
	m.Face(hexc(0x8a6a48), ith.Add(v3(0.01, -0.1, 0.28)), ith.Add(v3(0.01, 0.1, 0.28)), ith.Add(v3(0.01, 0.07, 0.12)), ith.Add(v3(0.01, -0.07, 0.12)))
	m.LoftF(b.W.At(ith.X, ith.Y, ith.Z+0.32).Pitch(math.Pi/2), []float64{0, 0.04, 0.08}, [][][2]float64{secOctC(0.06, 0.06, 0.02), secOctC(0.07, 0.07, 0.02), secOctC(0.01, 0.01, 0.003)}, hexc(0xb89a58), true)
	m.SetMat(MatThatch)
	for i := 0; i < int(b.A)+1; i++ {
		p := v3(S*0.2+float64(i)*0.14, S*0.82, z)
		m.LatheAxis(p.Add(v3(-0.06, 0, 0.06)), v3(1, 0, 0), 0.12, [][2]float64{{0, 0.06}, {1, 0.06}}, 8, hexc(0xc8aa60), true)
	}
}

func flgDock(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	m.SetMat(MatFlat)
	water := hexc(0x3a6a80)
	m.ExtrudeZ(b.W, flgRect(S*0.04, S*0.52, S*0.96, S*0.96), z-0.02, z+0.002, 0.002, water.Scale(0.8), water)
	deckM := MatPlank
	deck := st.Wood.Scale(1.1)
	if st.K == flgSElf || st.K == flgSDwarf {
		deckM, deck = MatCut, st.Wall
	}
	m.SetMat(deckM)
	m.ExtrudeZ(b.W, flgRect(S*0.1, S*0.46, S*0.9, S*0.6), z, z+0.08, 0.008, deck.Scale(0.88), deck)
	m.ExtrudeZ(b.W, flgRect(S*0.62, S*0.6, S*0.8, S*0.95), z, z+0.08, 0.008, deck.Scale(0.88), deck)
	m.SetMat(MatPlank)
	for i := 0; i < 5; i++ {
		y := S*0.62 + float64(i)*S*0.075
		for _, x := range []float64{S * 0.615, S * 0.805} {
			m.ExtrudeZ(b.W.At(x, y, 0), secOctC(0.04, 0.04, 0.01), z-0.06, z+0.14, 0.004, st.Wood.Scale(0.8), st.Wood)
		}
	}
	if deckM == MatPlank {
		m.SetMat(MatFlat)
		for i := 1; i < 8; i++ {
			x := S*0.1 + float64(i)*S*0.1
			m.Groove(v3(x, S*0.46, z+0.081), v3(x, S*0.6, z+0.081), v3(0, 0, 1), 0.006, st.Wood.Scale(0.6))
		}
	}
	x0, y0, x1, y1 := S*0.12, S*0.1, S*0.56, S*0.42
	zz := b.Plinth(x0-0.03, y0-0.03, x1+0.03, y1+0.03, z, 0.05)
	b.Block(x0, y0, x1, y1, zz, zz+S*0.2)
	if st.K == flgSElf || st.K == flgSDwarf {
		b.HipRoof(x0, y0, x1, y1, zz+S*0.2, S*ternF(st.K == flgSElf, 0.2, 0.1), 0.05)
	} else {
		b.Gable(x0, y0, x1, y1, zz+S*0.2, S*0.13, 0.05, true)
	}
	b.Door(b.faceFrame(x0, y0, x1, y1, 0, 0.3, zz), S*0.1, S*0.14)
	b.WinRow(x0, y0, x1, y1, 0, zz+S*0.07, S*0.04, S*0.07, 2, b.A >= 2)
	b.WinRow(x0, y0, x1, y1, 1, zz+S*0.07, S*0.04, S*0.07, 2, b.A >= 2)
	m.SetMat(MatPlank)
	cb := v3(S*0.84, S*0.5, z+0.08)
	m.ExtrudeZ(b.W.At(cb.X, cb.Y, 0), secOctC(0.06, 0.06, 0.015), cb.Z, cb.Z+S*0.42, 0.006, st.Wood, st.Wood)
	m.Rod(cb.Add(v3(0, 0, S*0.4)), cb.Add(v3(-S*0.08, S*0.3, S*0.46)), 0.016, 0.012, 5, st.Wood)
	m.Rod(cb.Add(v3(0, 0, S*0.1)), cb.Add(v3(-S*0.04, S*0.15, S*0.43)), 0.01, 0.01, 4, st.Wood)
	m.SetMat(MatFlat)
	m.Rod(cb.Add(v3(-S*0.08, S*0.3, S*0.46)), cb.Add(v3(-S*0.08, S*0.3, S*0.2)), 0.003, 0.003, 3, hexc(0x5a4a3a))
	b.Crates(cb.X-S*0.12, cb.Y+S*0.27, z+0.08, 0.07)
	flgBoat(b, v3(S*0.36, S*0.78, z), S*0.42, st.K == flgSElf)
	b.Crates(S*0.22, S*0.5, z+0.08, 0.06)
	if b.A >= 1 {
		b.Banner(S*0.12, S*0.58, z+0.08, S*0.36)
	}
	if b.A >= 2 {
		b.Tower(S*0.6, S*0.18, zz, S*0.07, S*0.32, ternInt(st.K == flgSTln, 2, 1))
	}
}

func flgBoat(b *flgBB, p V3, L float64, swan bool) {
	m, st := b.m, b.st
	hull := st.Wood
	if swan {
		hull = hexc(0xe8e4d8)
	}
	m.SetMat(ternMat(swan, MatMarble, MatPlank))
	xs := []float64{-L / 2, -L * 0.3, 0, L * 0.3, L / 2}
	sec := func(w, h float64) [][2]float64 {
		return [][2]float64{{-w, h}, {-w * 0.9, h * 0.4}, {-w * 0.4, 0}, {w * 0.4, 0}, {w * 0.9, h * 0.4}, {w, h}}
	}
	m.LoftF(Frame{p.Add(v3(0, 0, -0.02)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, xs, [][][2]float64{sec(0.01, 0.12), sec(L*0.12, 0.1), sec(L*0.15, 0.09), sec(L*0.12, 0.1), sec(0.01, 0.14)}, hull, false)
	m.SetMat(MatPlank)
	m.ExtrudeZ(b.W.At(p.X, p.Y, 0), [][2]float64{{-L * 0.3, -L * 0.1}, {L * 0.3, -L * 0.1}, {L * 0.3, L * 0.1}, {-L * 0.3, L * 0.1}}, p.Z+0.05, p.Z+0.055, 0.001, st.Wood.Scale(0.8), st.Wood.Scale(0.8))
	if swan {
		m.SetMat(MatMarble)
		path := []V3{p.Add(v3(L*0.48, 0, 0.12)), p.Add(v3(L*0.55, 0, 0.22)), p.Add(v3(L*0.52, 0, 0.32)), p.Add(v3(L*0.58, 0, 0.36))}
		m.SweepF(Spline(path, 3), v3(0, 0, 1), func(i int, t float64) [][2]float64 {
			return secOctC(0.035*(1-t*0.5), 0.03*(1-t*0.5), 0.008)
		}, hull, true)
		m.SetMat(MatMetal)
		m.Rod(p.Add(v3(L*0.58, 0, 0.36)), p.Add(v3(L*0.64, 0, 0.35)), 0.01, 0.003, 4, st.Gold)
	} else {
		m.Rod(p.Add(v3(0, 0, 0.05)), p.Add(v3(0, 0, L*0.7)), 0.012, 0.008, 5, st.Wood)
		m.SetMat(MatCloth)
		m.Face(hexc(0xe0d8c0), p.Add(v3(0.01, 0, L*0.68)), p.Add(v3(0.01, 0, L*0.2)), p.Add(v3(-L*0.3, 0, L*0.22)), p.Add(v3(-L*0.15, 0, L*0.66)))
	}
}

func flgFortress(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.04)
	if st.K == flgSDwarf {
		flgMountain(b, S*0.5, S*0.12, z, S*0.12, S*0.46, S*0.8)
	}
	zp := b.Plinth(S*0.14, S*0.14, S*0.86, S*0.86, z, 0.1)
	exu := S * 0.16
	if b.A >= 1 {
		exu = S * 0.2
	}
	corners := [][2]float64{{S * 0.18, S * 0.18}, {S * 0.82, S * 0.18}, {S * 0.82, S * 0.82}, {S * 0.18, S * 0.82}}
	for i := range corners {
		a, c := corners[i], corners[(i+1)%4]
		if i == 2 {
			b.wallSeg(v3(a[0], a[1], zp), v3(S*0.6, a[1], zp), exu)
			b.wallSeg(v3(S*0.4, a[1], zp), v3(c[0], c[1], zp), exu)
			continue
		}
		b.wallSeg(v3(a[0], a[1], zp), v3(c[0], c[1], zp), exu)
	}
	troof := 0
	if st.K == flgSTrn || st.K == flgSElf {
		troof = 1
	}
	for _, q := range corners {
		b.Tower(q[0], q[1], zp, S*0.07, exu+S*0.12+S*0.03*b.A, troof)
	}
	for _, x := range []float64{S * 0.4, S * 0.6} {
		b.Tower(x, S*0.82, zp, S*0.055, exu+S*0.08, troof)
	}
	b.Door(Frame{v3(S*0.5, S*0.82+S*0.045, zp), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, S*0.1, exu*0.8)
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W, flgRect(S*0.44, S*0.8, S*0.56, S*0.86), zp+exu*0.85, zp+exu+0.02, 0.01, st.Wall, st.Wall2)
	b.Steps(S*0.5, S*0.86, S*0.16, z, zp, 3, 1)
	x0, y0, x1, y1 := S*0.3, S*0.26, S*0.7, S*0.64
	h1 := S * 0.26
	b.Block(x0, y0, x1, y1, zp, zp+h1)
	b.WinRow(x0, y0, x1, y1, 0, zp+h1*0.25, S*0.035, h1*0.4, 4, b.A >= 2)
	b.WinRow(x0, y0, x1, y1, 1, zp+h1*0.25, S*0.035, h1*0.4, 3, b.A >= 2)
	b.Door(b.faceFrame(x0, y0, x1, y1, 0, 0.5, zp), S*0.07, h1*0.55)
	z2 := zp + h1
	switch st.K {
	case flgSElf:
		b.Block(x0+S*0.05, y0+S*0.04, x1-S*0.05, y1-S*0.06, z2, z2+S*0.14)
		b.WinRow(x0+S*0.05, y0+S*0.04, x1-S*0.05, y1-S*0.06, 0, z2+S*0.02, S*0.03, S*0.09, 4, b.A >= 2)
		b.Gable(x0+S*0.05, y0+S*0.04, x1-S*0.05, y1-S*0.06, z2+S*0.14, S*0.18, S*0.04, true)
		for i := 0; i < 5; i++ {
			b.Column(x0+(x1-x0)*float64(i)/4, y1+S*0.05, zp, zp+h1*0.7, 0.016)
		}
		m.SetMat(MatMarble)
		m.ExtrudeZ(b.W, flgRect(x0-0.02, y1, x1+0.02, y1+S*0.07), zp+h1*0.7, zp+h1*0.75, 0.01, st.Wall, st.Wall2)
		b.Tower(S*0.62, S*0.34, z2, S*0.05, S*0.32+S*0.04*b.A, 1)
		b.Tree(S*0.24, S*0.24, zp, S*0.32, true)
	case flgSDwarf:
		b.Block(x0+S*0.04, y0, x1-S*0.04, y1-S*0.08, z2, z2+S*0.14)
		b.MerlonRect(x0+S*0.04, y0, x1-S*0.04, y1-S*0.08, z2+S*0.14, 0.05, 0.1)
		b.Emblem(b.faceFrame(x0, y0, x1, y1, 0, 0.5, zp+h1*0.78), S*0.1)
		for _, sd := range []float64{-1, 1} {
			p := b.faceFrame(x0, y0, x1, y1, 0, 0.5+sd*0.2, zp+h1*0.3).P(0, 0.02, 0)
			flgAxe(m, p, v3(0, 0, 1), h1*0.5, 0.0, h1*0.5, 1, st.Gold.Scale(0.85), st.Trim, st.Gold)
		}
		if b.A >= 3 {
			b.Banner(S*0.22, S*0.72, zp, S*0.3)
		}
		for _, x := range []float64{S * 0.42, S * 0.58} {
			b.Brazier(x, S*0.7, zp, 0.08)
		}
		m.SetMat(MatCut)
		b.Spire(S*0.5, S*0.4, z2+S*0.14, S*0.1, S*0.18, 4)
	default:
		b.Block(x0+S*0.06, y0+S*0.04, x1-S*0.06, y1-S*0.06, z2, z2+S*0.12)
		b.WinRow(x0+S*0.06, y0+S*0.04, x1-S*0.06, y1-S*0.06, 0, z2+S*0.02, S*0.03, S*0.07, 3, b.A >= 2)
		b.MerlonRect(x0, y0, x1, y1, z2, 0.04, 0.08)
		if st.K == flgSTrn {
			b.Gable(x0+S*0.06, y0+S*0.04, x1-S*0.06, y1-S*0.06, z2+S*0.12, S*0.12, 0.04, true)
			b.Tower(S*0.62, S*0.32, z2, S*0.06, S*0.3+S*0.04*b.A, 1)
		} else {
			b.Gable(x0+S*0.06, y0+S*0.04, x1-S*0.06, y1-S*0.06, z2+S*0.12, S*0.07, 0.03, true)
			tz := b.Tower(S*0.5, S*0.4, z2, S*0.065, S*0.42+S*0.06*b.A, 0)
			m.SetMat(MatCut)
			m.ExtrudeZ(b.W.At(S*0.5, S*0.4, 0), flgPoly(S*0.05, 8, math.Pi/8), tz, tz+S*0.08, 0.01, st.Wall, st.Wall2)
			b.Spire(S*0.5, S*0.4, tz+S*0.08, S*0.05, S*0.14, 8)
		}
		b.Emblem(b.faceFrame(x0, y0, x1, y1, 0, 0.5, zp+h1*0.72), S*0.08)
	}
	if b.A >= 1 {
		b.Banner(S*0.3, S*0.7, zp, S*0.3)
		b.Banner(S*0.7, S*0.7, zp, S*0.3)
	}
	if b.A >= 3 {
		b.WallBanner(b.faceFrame(x0, y0, x1, y1, 1, 0.5, zp+h1*0.95), S*0.06, h1*0.6)
	}
}

func (b *flgBB) wallSeg(a, c V3, h float64) {
	m, st := b.m, b.st
	d := c.Sub(a)
	L := d.Len()
	dir := d.Mul(1 / L)
	side := v3(-dir.Y, dir.X, 0)
	mid := lerp3(a, c, 0.5)
	th := 0.12
	m.SetMat(st.WallM)
	switch st.K {
	case flgSDwarf:
		m.Extrude(Frame{mid, side, dir.Mul(-1), v3(0, 0, 1)}, [][2]float64{{-th * 0.75, 0}, {th * 0.75, 0}, {th * 0.5, h}, {-th * 0.5, h}}, -L/2, L/2, 0.01, st.Wall, st.Wall2)
	case flgSHrs:
		m.SetMat(MatLog)
		m.Extrude(Frame{mid, side, dir.Mul(-1), v3(0, 0, 1)}, [][2]float64{{-0.04, 0}, {0.04, 0}, {0.04, h}, {-0.04, h}}, -L/2, L/2, 0.005, st.Wall, st.Wall2)
		return
	default:
		m.Extrude(Frame{mid, side, dir.Mul(-1), v3(0, 0, 1)}, [][2]float64{{-th * 0.6, 0}, {th * 0.6, 0}, {th * 0.5, h * 0.2}, {th * 0.5, h}, {-th * 0.5, h}, {-th * 0.5, h * 0.2}}, -L/2, L/2, 0.01, st.Wall, st.Wall2)
	}
	b.Merlons(a.Add(v3(0, 0, h)), c.Add(v3(0, 0, h)), th, 0.08)
}

func (b *flgBB) hall(x0, y0, x1, y1, z, h, roofH float64, alongX bool) (float64, float64, float64, float64, float64) {
	zp := b.Plinth(x0-0.04, y0-0.04, x1+0.04, y1+0.04, z, 0.06)
	h *= 0.9 + 0.045*b.A
	roofH *= 0.9 + 0.05*b.A
	b.Block(x0, y0, x1, y1, zp, zp+h)
	if b.A >= 1 && b.st.K != flgSHrs && b.st.K != flgSElf {
		for side := 0; side < 2; side++ {
			ts := []float64{0.04, 0.96}
			for _, t := range ts {
				f := b.faceFrame(x0, y0, x1, y1, side, t, zp)
				b.m.SetMat(MatCut)
				b.m.Extrude(Frame{f.O, f.Y, f.X.Mul(-1), f.Z}, [][2]float64{{0, 0}, {0.07, 0}, {0.07, h * 0.3}, {0.03, h * 0.62}, {0.03, h * 0.8}, {0, h * 0.86}}, -0.03, 0.03, 0.006, b.st.Trim, b.st.Wall2)
			}
		}
	}
	switch b.st.K {
	case flgSDwarf:
		b.MerlonRect(x0+0.02, y0+0.02, x1-0.02, y1-0.02, zp+h, 0.05, 0.09)
		b.HipRoof(x0+0.1, y0+0.1, x1-0.1, y1-0.1, zp+h, roofH*0.6, 0.0)
	case flgSElf:
		b.Gable(x0, y0, x1, y1, zp+h, roofH*1.3, 0.07, alongX)
	case flgSHrs:
		b.Gable(x0, y0, x1, y1, zp+h, roofH*1.5, 0.09, alongX)
	default:
		b.Gable(x0, y0, x1, y1, zp+h, roofH, 0.05, alongX)
	}
	return x0, y0, x1, y1, zp
}

func flgBarracks(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	x0, y0, x1, y1, zp := b.hall(S*0.1, S*0.12, S*0.74, S*0.5, z, S*0.24, S*0.16, true)
	b.Door(b.faceFrame(x0, y0, x1, y1, 0, 0.5, zp), S*0.1, S*0.17)
	b.WinRow(x0, y0, x1, y1, 0, zp+S*0.08, S*0.04, S*0.09, 4, b.A >= 2)
	b.WinRow(x0, y0, x1, y1, 1, zp+S*0.08, S*0.04, S*0.09, 2, b.A >= 2)
	b.WallBanner(b.faceFrame(x0, y0, x1, y1, 0, 0.2, zp+S*0.22), S*0.06, S*0.14)
	b.WallBanner(b.faceFrame(x0, y0, x1, y1, 0, 0.8, zp+S*0.22), S*0.06, S*0.14)
	if st.K != flgSDwarf {
		b.Tower(S*0.82, S*0.2, z, S*0.07, S*0.4+S*0.05*b.A, ternInt(st.K == flgSTln, 2, 1))
	} else {
		for _, x := range []float64{x0 + 0.1, x1 - 0.1} {
			b.Brazier(x, y1+0.1, zp, 0.06)
		}
	}
	m.SetMat(MatGround)
	m.ExtrudeZ(b.W, flgRect(S*0.12, S*0.58, S*0.9, S*0.92), z, z+0.008, 0.002, hexc(0x9a8a6a), hexc(0xa89878))
	rack := v3(S*0.2, S*0.66, z)
	m.SetMat(MatPlank)
	for _, dx := range []float64{0, 0.36} {
		m.ExtrudeZ(b.W.At(rack.X+dx, rack.Y, 0), secOctC(0.03, 0.03, 0.008), z, z+0.2, 0.004, st.Wood, st.Wood)
	}
	m.Rod(rack.Add(v3(0, 0, 0.17)), rack.Add(v3(0.36, 0, 0.17)), 0.012, 0.012, 4, st.Wood)
	for i := 0; i < 5; i++ {
		x := rack.X + 0.04 + float64(i)*0.07
		head := 0
		if st.K == flgSDwarf {
			head = 4
		}
		if st.K == flgSDwarf {
			flgAxe(m, v3(x, rack.Y+0.02, z+0.12), v3(0, 0.15, 1).Norm(), 0.28, 0.1, 0.45, 0, flgSteel, st.Wood, st.Gold)
		} else {
			flgSpear(m, v3(x, rack.Y+0.02, z), v3(x, rack.Y-0.04, z+0.42), head, 0.06, st.Wood, flgSteel, st.Gold)
		}
	}
	for i, x := range []float64{S * 0.62, S * 0.72} {
		f := Frame{v3(x, S*0.66, z+0.13), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}.Pitch(-0.25)
		kind := []int{0, 2, 3, 4}[min(st.K, 3)]
		if st.K == flgSHrs {
			kind = 1
		}
		ff := flgShield(m, f, flgOutline(kind, 0.12, 0.2), 0.012, ternRGB(i == 0, st.Cloth, st.Wall2), st.Gold, MatPaint)
		flgEmblem(m, ff, st.Emb, 0.08, st.Gold.Mix(hexc(0xffffff), 0.4))
	}
	for _, q := range [][2]float64{{0.42, 0.82}, {0.6, 0.84}} {
		p := v3(S*q[0], S*q[1], z)
		m.SetMat(MatPlank)
		m.Rod(p, p.Add(v3(0, 0, 0.3)), 0.012, 0.012, 4, st.Wood)
		m.Rod(p.Add(v3(0, -0.1, 0.22)), p.Add(v3(0, 0.1, 0.22)), 0.01, 0.01, 4, st.Wood)
		m.SetMat(MatThatch)
		m.LoftF(b.W.At(p.X, p.Y, p.Z+0.1).Pitch(math.Pi/2), []float64{0, 0.08, 0.16, 0.2}, [][][2]float64{secOctC(0.08, 0.07, 0.02), secOctC(0.1, 0.08, 0.025), secOctC(0.08, 0.07, 0.02), secOctC(0.05, 0.05, 0.015)}, hexc(0xc8aa60), true)
	}
	if b.A >= 1 {
		b.Banner(S*0.88, S*0.62, z, S*0.36)
	}
	if b.A >= 3 {
		b.Crates(S*0.8, S*0.8, z, 0.07)
	}
}

func flgArchery(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	x0, y0, x1, y1, zp := b.hall(S*0.1, S*0.1, S*0.46, S*0.46, z, S*0.22, S*0.14, false)
	b.Door(b.faceFrame(x0, y0, x1, y1, 0, 0.5, zp), S*0.08, S*0.15)
	b.WinRow(x0, y0, x1, y1, 1, zp+S*0.07, S*0.04, S*0.09, 2, b.A >= 2)
	b.Emblem(b.faceFrame(x0, y0, x1, y1, 0, 0.5, zp+S*0.19), S*0.06)
	px0, py0, px1, py1 := S*0.54, S*0.12, S*0.9, S*0.34
	for _, q := range [][2]float64{{px0, py0}, {px1, py0}, {px0, py1}, {px1, py1}} {
		if st.K == flgSHrs {
			m.SetMat(MatPlank)
			m.ExtrudeZ(b.W.At(q[0], q[1], 0), secOctC(0.04, 0.04, 0.01), z, z+S*0.2, 0.004, st.Wood, st.Wood)
		} else {
			b.Column(q[0], q[1], z, z+S*0.2, 0.016)
		}
	}
	if st.K == flgSElf || st.K == flgSDwarf {
		b.HipRoof(px0, py0, px1, py1, z+S*0.2, S*0.1, 0.04)
	} else {
		b.Gable(px0, py0, px1, py1, z+S*0.2, S*0.08, 0.04, true)
	}
	for i := 0; i < 3; i++ {
		x := S * (0.56 + 0.15*float64(i))
		p := v3(x, S*0.84, z)
		m.SetMat(MatPlank)
		for _, s := range []float64{-1, 1} {
			m.Rod(p.Add(v3(s*0.06, 0.04, 0)), p.Add(v3(s*0.05, 0, 0.24)), 0.01, 0.01, 4, st.Wood)
		}
		m.Rod(p.Add(v3(0, 0.08, 0)), p.Add(v3(0, 0.01, 0.22)), 0.01, 0.01, 4, st.Wood)
		f := Frame{p.Add(v3(0, -0.005, 0.2)), v3(1, 0, 0), v3(0, -1, 0), v3(0, 0, 1)}.Roll(0.2)
		m.SetMat(MatThatch)
		m.Extrude(f, flgPoly(0.085, 12, 0), -0.02, 0.025, 0.006, hexc(0xc8aa60), hexc(0xd8c070))
		m.SetMat(MatCloth)
		m.Extrude(f, flgPoly(0.055, 12, 0), 0.025, 0.028, 0.001, hexc(0xe8e0d0), hexc(0xe8e0d0))
		m.Extrude(f, flgPoly(0.035, 12, 0), 0.028, 0.031, 0.001, st.Cloth, st.Cloth)
		m.Extrude(f, flgPoly(0.015, 8, 0), 0.031, 0.034, 0.001, st.Gold, st.Gold)
		c := f.P(0.02, 0.034, 0.01)
		flgArrow(m, c.Add(v3(0, 0.14, 0.02)), c, hexc(0xe0e0e0))
	}
	m.SetMat(MatPlank)
	for _, x := range []float64{S * 0.6, S * 0.8} {
		m.Lathe(x, S*0.42, z, 0.12, [][2]float64{{0, 0.04}, {1, 0.045}}, 8, st.Wood, true)
		for j := 0; j < 4; j++ {
			a := float64(j) * 1.6
			flgArrow(m, v3(x+math.Cos(a)*0.02, S*0.42+math.Sin(a)*0.02, z+0.06), v3(x+math.Cos(a)*0.03, S*0.42+math.Sin(a)*0.03, z+0.24), hexc(0xe0e0e0))
		}
	}
	if b.A >= 1 {
		b.Banner(S*0.1, S*0.6, z, S*0.34)
	}
	if b.A >= 2 && st.K == flgSElf {
		b.Tree(S*0.2, S*0.78, z, S*0.36, true)
	}
}

func flgStable(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	x0, y0, x1, y1 := S*0.1, S*0.1, S*0.9, S*0.42
	if st.K == flgSDwarf {
		x0, y0, x1, y1, zp := b.hall(S*0.1, S*0.1, S*0.66, S*0.5, z, S*0.24, S*0.16, true)
		b.Door(b.faceFrame(x0, y0, x1, y1, 0, 0.5, zp), S*0.2, S*0.2)
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(S*0.76, S*0.2, 0), flgRect(-0.07, -0.07, 0.07, 0.07), z, z+S*0.5, 0.012, st.Trim, st.Wall2)
		m.GlowDot(st.Glow, v3(S*0.76, S*0.2, z+S*0.51), 0.035)
		wf := b.W.At(S*0.55, S*0.74, z)
		m.SetMat(MatPlank)
		m.BevelBox(wf.At(0, 0, 0.14), 0.32, 0.14, 0.03, 0.008, st.Wood, st.Wood.Scale(1.1))
		for _, s := range []float64{-1, 1} {
			m.BevelBox(wf.At(0, s*0.14, 0.22), 0.32, 0.012, 0.08, 0.004, st.Wood.Scale(0.9), st.Wood)
		}
		m.SetMat(MatMetal)
		m.Wheel(Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, wf.P(-0.2, 0.17, 0.11), 0.11, 0.035, 10, st.Wood, st.Gold)
		m.Wheel(Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, v3(S*0.22, S*0.82, z+0.11), 0.11, 0.035, 10, st.Wood, st.Gold)
		b.Crates(S*0.82, S*0.62, z, 0.08)
		return
	}
	zp := z
	if st.K != flgSHrs {
		zp = b.Plinth(x0-0.03, y0-0.03, x1+0.03, y1+0.03, z, 0.05)
	}
	if st.K == flgSElf {
		b.Block(x0, y0, x1, y0+0.1, zp, zp+S*0.22)
		for i := 0; i <= 4; i++ {
			b.Column(x0+(x1-x0)*float64(i)/4, y1, zp, zp+S*0.22, 0.016)
		}
		b.Gable(x0, y0, x1, y1, zp+S*0.22, S*0.22, 0.07, true)
	} else {
		b.Block(x0, y0, x1, y1, zp, zp+S*0.2)
		b.Gable(x0, y0, x1, y1, zp+S*0.2, S*ternF(st.K == flgSHrs, 0.26, 0.15), 0.07, true)
		for i := 0; i < 5; i++ {
			f := b.faceFrame(x0, y0, x1, y1, 0, (float64(i)+0.5)/5, zp)
			b.Opening(f, S*0.08, S*0.14, 3, true, false)
			m.SetMat(MatFlat)
			m.Groove(f.P(-S*0.04, 0.02, S*0.08), f.P(S*0.04, 0.02, S*0.08), f.Y, 0.008, st.Dark)
		}
	}
	m.SetMat(MatPlank)
	fence := st.Wood
	pts := [][2]float64{{0.12, 0.52}, {0.9, 0.52}, {0.9, 0.92}, {0.12, 0.92}}
	for i := 0; i < 4; i++ {
		if i == 3 {
			continue
		}
		a, c := v3(S*pts[i][0], S*pts[i][1], z), v3(S*pts[(i+1)%4][0], S*pts[(i+1)%4][1], z)
		n := 5
		for j := 0; j <= n; j++ {
			p := lerp3(a, c, float64(j)/float64(n))
			m.ExtrudeZ(b.W.At(p.X, p.Y, 0), secOctC(0.035, 0.035, 0.009), z, z+0.2, 0.004, fence, fence.Scale(1.1))
		}
		for _, h := range []float64{0.09, 0.17} {
			m.Rod(a.Add(v3(0, 0, h)), c.Add(v3(0, 0, h)), 0.011, 0.011, 4, fence.Scale(0.95))
		}
	}
	m.SetMat(MatThatch)
	m.LoftF(b.W.At(S*0.24, S*0.72, z).Pitch(math.Pi/2), []float64{0, 0.1, 0.18}, [][][2]float64{flgIrr(0.14, 0.12, 7, 1, 0.1), flgIrr(0.12, 0.1, 7, 2, 0.1), flgIrr(0.05, 0.04, 7, 3, 0.1)}, hexc(0xc8aa60), true)
	m.SetMat(MatPlank)
	m.ExtrudeZ(b.W, flgRect(S*0.5, S*0.68, S*0.74, S*0.76), z, z+0.08, 0.006, st.Wood, hexc(0x4a6a7a))
	if b.A >= 1 {
		b.Banner(S*0.92, S*0.46, z, S*0.36)
	}
	if b.A >= 2 && st.K == flgSHrs {
		b.Banner(S*0.08, S*0.46, z, S*0.3)
	}
}

func flgSmithy(b *flgBB, tech bool) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	if tech && st.K != flgSDwarf {
		flgWarCouncil(b)
		return
	}
	x0, y0, x1, y1, zp := b.hall(S*0.12, S*0.12, S*0.6, S*0.56, z, S*0.24, S*0.16, false)
	b.Door(b.faceFrame(x0, y0, x1, y1, 0, 0.35, zp), S*0.1, S*0.17)
	b.WinRow(x0, y0, x1, y1, 1, zp+S*0.07, S*0.04, S*0.09, 2, true)
	n := 1
	if tech {
		n = 2
	}
	for i := 0; i < n; i++ {
		cx, cy := x0+0.12+float64(i)*0.3, y0+0.12
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgRect(-0.08, -0.08, 0.08, 0.08), zp, zp+S*0.62+float64(i)*0.1, 0.012, st.Trim, st.Wall2)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgRect(-0.1, -0.1, 0.1, 0.1), zp+S*0.62+float64(i)*0.1-0.04, zp+S*0.62+float64(i)*0.1, 0.01, st.Wall2, st.Dark)
		m.GlowDot(st.Glow.Mix(hexc(0xff8030), 0.5), v3(cx, cy, zp+S*0.62+float64(i)*0.1+0.01), 0.05)
	}
	px0, py0, px1, py1 := S*0.62, S*0.2, S*0.92, S*0.56
	for _, q := range [][2]float64{{px1, py0}, {px1, py1}} {
		m.SetMat(MatPlank)
		m.ExtrudeZ(b.W.At(q[0], q[1], 0), secOctC(0.04, 0.04, 0.01), z, z+S*0.2, 0.004, st.Wood, st.Wood)
	}
	m.SetMat(st.RoofM)
	m.Extrude(Frame{v3(px0, py0, z+S*0.24), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}.Yaw(0), [][2]float64{{-0.02, 0.0}, {px1 - px0 + 0.04, -S * 0.05}, {px1 - px0 + 0.04, -S*0.05 + 0.025}, {-0.02, 0.025}}, 0, py1-py0+0.04, 0.005, st.Roof2, st.Roof)
	m.SetMat(MatCut)
	fx, fy := S*0.7, S*0.3
	m.ExtrudeZ(b.W.At(fx, fy, 0), flgRect(-0.08, -0.07, 0.08, 0.07), z, z+0.14, 0.01, st.Trim, st.Dark)
	m.Glow(hexc(0xff7a20), v3(fx-0.06, fy-0.05, z+0.142), v3(fx+0.06, fy-0.05, z+0.142), v3(fx+0.06, fy+0.05, z+0.142), v3(fx-0.06, fy+0.05, z+0.142))
	ax, ay := S*0.8, S*0.46
	m.SetMat(MatPlank)
	m.Lathe(ax, ay, z, 0.08, [][2]float64{{0, 0.05}, {1, 0.045}}, 7, st.Wood, true)
	m.SetMat(MatMetal)
	m.Extrude(Frame{v3(ax, ay, z+0.08), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.05, 0}, {0.04, 0}, {0.05, 0.04}, {0.1, 0.06}, {0.04, 0.07}, {-0.07, 0.07}, {-0.05, 0.04}}, -0.025, 0.025, 0.004, hexc(0x3a3c3e), hexc(0x55585a))
	if st.K == flgSDwarf {
		flgAxe(m, v3(S*0.88, S*0.62, z+0.02), v3(0, 0.1, 1).Norm(), 0.3, 0.02, 0.5, 1, flgSteel, st.Wood, st.Gold)
	} else {
		flgSword(m, v3(S*0.88, S*0.62, z+0.02), v3(0, 0.1, 1).Norm(), 0.3, 0.03, 0, flgSteel, st.Gold, flgLeath)
	}
	if tech {
		m.SetMat(MatCut)
		m.Lathe(S*0.3, S*0.78, z, S*0.3, [][2]float64{{0, S * 0.12}, {0.7, S * 0.09}, {1, S * 0.06}}, 8, st.Wall, false)
		m.Glow(hexc(0xff8a30), v3(S*0.3-0.04, S*0.78+S*0.1, z+0.04), v3(S*0.3+0.04, S*0.78+S*0.1, z+0.04), v3(S*0.3+0.04, S*0.78+S*0.1, z+0.12), v3(S*0.3-0.04, S*0.78+S*0.1, z+0.12))
		m.SetMat(MatMetal)
		m.ExtrudeZ(b.W, flgRect(S*0.38, S*0.76, S*0.7, S*0.8), z, z+0.04, 0.005, hexc(0x3a3836), hexc(0x3a3836))
		m.Glow(hexc(0xffa040), v3(S*0.39, S*0.765, z+0.041), v3(S*0.69, S*0.765, z+0.041), v3(S*0.69, S*0.795, z+0.041), v3(S*0.39, S*0.795, z+0.041))
		for _, x := range []float64{S * 0.16, S * 0.84} {
			b.Brazier(x, S*0.9, z, 0.07)
		}
	}
	if b.A >= 1 {
		b.Crates(S*0.18, S*0.66, z, 0.07)
	}
}

func flgWarCouncil(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := 0.03
	cx, cy := S*0.5, S*0.42
	zp := b.Plinth(S*0.14, S*0.1, S*0.86, S*0.76, z, 0.08)
	r := S * 0.26
	m.SetMat(st.WallM)
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(r, 8, math.Pi/8), zp, zp+S*0.3, 0.012, st.Wall, st.Wall2)
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(r*1.05, 8, math.Pi/8), zp+S*0.3-0.04, zp+S*0.3, 0.012, st.Trim, st.Trim)
	for i := 0; i < 8; i++ {
		a := float64(i)/8*2*math.Pi + math.Pi/8
		p := v3(cx+math.Cos(a)*r*1.02, cy+math.Sin(a)*r*1.02, zp)
		b.Column(p.X, p.Y, zp, zp+S*0.3, 0.014)
		a2 := a + math.Pi/8
		out := v3(math.Cos(a2), math.Sin(a2), 0)
		q := v3(cx+out.X*r*0.92, cy+out.Y*r*0.92, zp+S*0.08)
		b.Opening(Frame{q, v3(-out.Y, out.X, 0), out, v3(0, 0, 1)}, S*0.05, S*0.14, b.winKind(), false, b.A >= 2)
	}
	b.Spire(cx, cy, zp+S*0.3, r*1.05, S*ternF(st.K == flgSElf, 0.45, 0.28), 8)
	px0, px1, py := cx-S*0.16, cx+S*0.16, cy+r
	b.Block(px0, py-0.05, px1, py+S*0.12, zp, zp+S*0.03)
	for i := 0; i < 4; i++ {
		b.Column(px0+(px1-px0)*float64(i)/3, py+S*0.1, zp+S*0.03, zp+S*0.22, 0.016)
	}
	if st.K == flgSElf {
		b.Gable(px0, py-0.05, px1, py+S*0.13, zp+S*0.22, S*0.12, 0.03, false)
	} else {
		b.Gable(px0, py-0.05, px1, py+S*0.13, zp+S*0.22, S*0.08, 0.03, false)
	}
	b.Door(Frame{v3(cx, cy+r*0.93, zp), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, S*0.08, S*0.16)
	b.Steps(cx, S*0.76, S*0.2, z, zp, 2, 1)
	b.Banner(S*0.2, S*0.72, zp, S*0.34)
	b.Banner(S*0.8, S*0.72, zp, S*0.34)
	if b.A >= 2 {
		b.Emblem(Frame{v3(cx, py+S*0.13, zp+S*0.26), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, S*0.06)
	}
}

func flgMarket(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W, flgRect(S*0.08, S*0.08, S*0.92, S*0.92), z, z+0.015, 0.004, st.Wall.Scale(0.8), st.Wall.Scale(0.88))
	z += 0.015
	stalls := [][2]float64{{0.2, 0.22}, {0.5, 0.18}, {0.8, 0.22}, {0.18, 0.55}, {0.82, 0.55}, {0.3, 0.84}, {0.7, 0.84}}
	for i, q := range stalls {
		x, y := S*q[0], S*q[1]
		w, d := S*0.1, S*0.07
		m.SetMat(MatPlank)
		m.ExtrudeZ(b.W, flgRect(x-w, y-d, x+w, y+d*0.3), z, z+0.12, 0.006, st.Wood, st.Wood.Scale(1.15))
		for _, dx := range []float64{-w, w} {
			for _, dy := range []float64{-d, d} {
				m.ExtrudeZ(b.W.At(x+dx, y+dy, 0), secOctC(0.025, 0.025, 0.006), z, z+0.3, 0.003, st.Wood, st.Wood)
			}
		}
		col := st.Cloth
		if i%2 == 1 {
			col = hexc(0xe0d4b0)
		}
		m.SetMat(MatCloth)
		m.Face(col, v3(x-w-0.03, y-d-0.04, z+0.3), v3(x+w+0.03, y-d-0.04, z+0.3), v3(x+w+0.03, y, z+0.36), v3(x-w-0.03, y, z+0.36))
		m.Face(col.Scale(0.92), v3(x-w-0.03, y, z+0.36), v3(x+w+0.03, y, z+0.36), v3(x+w+0.03, y+d+0.04, z+0.3), v3(x-w-0.03, y+d+0.04, z+0.3))
		for k := 0; k < 4; k++ {
			px := x - w + float64(k)*w*2/3
			m.Face(col.Scale(0.8), v3(px, y+d+0.041, z+0.3), v3(px+0.04, y+d+0.041, z+0.3), v3(px+0.02, y+d+0.041, z+0.26))
		}
		switch i % 3 {
		case 0:
			m.SetMat(MatFlat)
			for k := 0; k < 3; k++ {
				m.Sphere(x-w*0.5+float64(k)*w*0.5, y-d*0.4, z+0.14, 0.025, 6, []RGB{hexc(0xb83a2a), hexc(0xd8a030), hexc(0x6a9a3a)}[k])
			}
		case 1:
			m.SetMat(MatCloth)
			m.LoftF(b.W.At(x, y-d*0.3, z+0.12).Pitch(math.Pi/2), []float64{0, 0.05, 0.08}, [][][2]float64{flgIrr(0.05, 0.04, 6, 1, 0.1), flgIrr(0.045, 0.035, 6, 2, 0.1), flgIrr(0.02, 0.02, 6, 3, 0.1)}, hexc(0xc8b488), true)
		default:
			m.SetMat(MatPlank)
			m.Lathe(x, y-d*0.3, z+0.12, 0.08, [][2]float64{{0, 0.035}, {0.5, 0.042}, {1, 0.035}}, 8, st.Wood.Scale(0.9), true)
		}
	}
	cx, cy := S*0.5, S*0.52
	switch st.K {
	case flgSElf:
		m.SetMat(MatMarble)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(S*0.12, 12, 0), z, z+0.08, 0.01, st.Wall, st.Wall2)
		m.SetMat(MatFlat)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(S*0.1, 12, 0), z+0.075, z+0.081, 0.001, hexc(0x6a9aaa), hexc(0x7aaaba))
		m.SetMat(MatMarble)
		m.Lathe(cx, cy, z+0.08, 0.3, [][2]float64{{0, 0.035}, {0.6, 0.025}, {0.75, 0.07}, {0.85, 0.06}, {1, 0.01}}, 8, st.Wall2, true)
	case flgSDwarf:
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgOctRect(-0.12, -0.12, 0.12, 0.12, 0.04), z, z+0.05, 0.01, st.Trim, st.Trim)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgRect(-0.05, -0.05, 0.05, 0.05), z+0.05, z+0.42, 0.01, st.Wall2, st.Gold)
		flgRuneAt(m, Frame{v3(cx, cy+0.0505, z+0.28), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.04, st.Gold)
	default:
		m.SetMat(MatStone)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(0.12, 10, 0), z, z+0.1, 0.01, hexc(0x9a968a), hexc(0x8a867a))
		m.SetMat(MatFlat)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(0.09, 10, 0), z+0.095, z+0.101, 0.001, hexc(0x1a2a30), hexc(0x1a2a30))
		m.SetMat(MatPlank)
		for _, s := range []float64{-1, 1} {
			m.ExtrudeZ(b.W.At(cx+s*0.11, cy, 0), secOctC(0.025, 0.025, 0.006), z, z+0.3, 0.003, st.Wood, st.Wood)
		}
		m.Rod(v3(cx-0.12, cy, z+0.26), v3(cx+0.12, cy, z+0.26), 0.01, 0.01, 5, st.Wood)
		m.SetMat(st.RoofM)
		m.Extrude(Frame{v3(cx, cy, z+0.3), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.12, 0}, {0, 0.1}, {0.12, 0}, {0.12, 0.02}, {0, 0.12}, {-0.12, 0.02}}, -0.15, 0.15, 0.004, st.Roof2, st.Roof)
	}
	if b.A >= 1 {
		b.Banner(S*0.08, S*0.92, z, S*0.28)
	}
	if b.A >= 2 {
		b.Crates(S*0.6, S*0.62, z, 0.07)
	}
}

func flgHealing(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	switch st.K {
	case flgSElf:
		cx, cy := S*0.5, S*0.55
		m.SetMat(MatMarble)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(S*0.3, 12, 0), z, z+0.05, 0.01, st.Wall, st.Wall2)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(S*0.22, 12, 0), z+0.05, z+0.09, 0.008, st.Wall2, st.Wall2)
		m.Lathe(cx, cy, z+0.09, 0.22, [][2]float64{{0, 0.05}, {0.7, 0.03}, {0.82, 0.14}, {1, 0.15}}, 10, st.Gold.Scale(0.9).Mix(hexc(0xd8d8d0), 0.5), true)
		m.Glow(st.Glow.Scale(0.9), v3(cx-0.1, cy-0.1, z+0.312), v3(cx+0.1, cy-0.1, z+0.312), v3(cx+0.14, cy, z+0.312), v3(cx+0.1, cy+0.1, z+0.312), v3(cx-0.1, cy+0.1, z+0.312), v3(cx-0.14, cy, z+0.312))
		for i := 0; i < 3; i++ {
			a := float64(i)/3*2*math.Pi - math.Pi/2
			p := v3(cx+math.Cos(a)*S*0.28, cy+math.Sin(a)*S*0.28, z+0.05)
			out := v3(math.Cos(a), math.Sin(a), 0)
			side := v3(-out.Y, out.X, 0)
			for _, s := range []float64{-1, 1} {
				q := p.Add(side.Mul(s * S * 0.08))
				b.Column(q.X, q.Y, z+0.05, z+0.05+S*0.3, 0.014)
			}
			m.SetMat(MatMarble)
			m.Extrude(Frame{p.Add(v3(0, 0, S*0.3)), side, out, v3(0, 0, 1)}, [][2]float64{{-S * 0.1, 0}, {S * 0.1, 0}, {S * 0.1, 0.03}, {0, S * 0.1}, {-S * 0.1, 0.03}}, -0.02, 0.02, 0.005, st.Wall2, st.Wall2)
		}
		b.Tree(S*0.16, S*0.2, z, S*0.55, true)
		b.Tree(S*0.84, S*0.24, z, S*0.5, true)
		b.Steps(cx, S*0.85, S*0.18, z, z+0.05, 2, 1)
		if b.A >= 1 {
			flgMallorn(b, S*0.5, S*0.22, z, S*0.42, false)
		}
		return
	case flgSDwarf:
		x0, y0, x1, y1, zp := b.hall(S*0.14, S*0.12, S*0.86, S*0.56, z, S*0.28, S*0.14, true)
		for i := 0; i < 5; i++ {
			b.Column(x0+(x1-x0)*float64(i)/4, y1+S*0.06, zp, zp+S*0.28, 0.024)
		}
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W, flgRect(x0-0.03, y1, x1+0.03, y1+S*0.1), zp+S*0.28, zp+S*0.32, 0.01, st.Trim, st.Wall2)
		b.Door(b.faceFrame(x0, y0, x1, y1, 0, 0.5, zp), S*0.12, S*0.2)
		for _, x := range []float64{S * 0.22, S * 0.78} {
			L := flgLookOf("ironfoot", &SFCtx{PC: b.PC})
			L.B.Pose = flgPStaff
			L.Shield, L.Cape, L.Extra = 0, 0, nil
			b.Statue(L, v3(x, S*0.78, z), S*0.34, math.Pi/2, st.Wall2)
		}
		b.Brazier(S*0.5, S*0.8, z, 0.08)
		return
	}
	x0, y0, x1, y1, zp := b.hall(S*0.12, S*0.1, S*0.62, S*0.5, z, S*0.26, S*0.14, true)
	b.Door(b.faceFrame(x0, y0, x1, y1, 0, 0.5, zp), S*0.09, S*0.17)
	b.WinRow(x0, y0, x1, y1, 0, zp+S*0.08, S*0.04, S*0.1, 4, b.A >= 2)
	b.WinRow(x0, y0, x1, y1, 1, zp+S*0.08, S*0.04, S*0.1, 2, b.A >= 2)
	b.Tower(S*0.78, S*0.26, z, S*0.08, S*0.36, 1)
	for i := 0; i < 4; i++ {
		b.Column(S*0.7+float64(i)*S*0.07, S*0.48, z, z+S*0.16, 0.012)
	}
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W, flgRect(S*0.66, S*0.42, S*0.92, S*0.52), z+S*0.16, z+S*0.18, 0.006, st.Trim, st.Wall2)
	for i, q := range [][2]float64{{0.22, 0.72}, {0.5, 0.72}, {0.22, 0.86}, {0.5, 0.86}} {
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W, flgRect(S*q[0]-0.12, S*q[1]-0.05, S*q[0]+0.12, S*q[1]+0.05), z, z+0.04, 0.006, st.Wall.Scale(0.9), hexc(0x5a4a34))
		m.SetMat(MatLeaf)
		for k := 0; k < 3; k++ {
			flgTuft(m, v3(S*q[0]-0.08+float64(k)*0.08, S*q[1], z+0.05), 0.035, float64(i*3+k), hexc(0x5a8a4a).Mix(hexc(0xd8d0a0), float64(k%2)*0.3))
		}
	}
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W.At(S*0.76, S*0.78, 0), flgPoly(0.12, 10, 0), z, z+0.06, 0.008, st.Wall, st.Wall2)
	m.SetMat(MatFlat)
	m.ExtrudeZ(b.W.At(S*0.76, S*0.78, 0), flgPoly(0.1, 10, 0), z+0.055, z+0.061, 0.001, hexc(0x6a9aaa), hexc(0x7aaaba))
	m.SetMat(MatCut)
	m.Lathe(S*0.76, S*0.78, z+0.06, 0.2, [][2]float64{{0, 0.025}, {0.7, 0.02}, {0.8, 0.05}, {1, 0.01}}, 8, st.Wall2, true)
	if b.A >= 1 {
		b.Banner(S*0.16, S*0.6, z, S*0.32)
	}
	if b.A >= 2 {
		b.Tree(S*0.88, S*0.88, z, S*0.32, false)
	}
}

func flgLibrary(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	for _, x := range []float64{S * 0.12, S * 0.6} {
		x0, y0, x1, y1, zp := b.hall(x, S*0.12, x+S*0.28, S*0.66, z, S*0.24, S*0.13, false)
		b.Door(b.faceFrame(x0, y0, x1, y1, 0, 0.5, zp), S*0.08, S*0.15)
		b.WinRow(x0, y0, x1, y1, 1, zp+S*0.07, S*0.035, S*0.1, 3, b.A >= 2)
		b.WinRow(x0, y0, x1, y1, 3, zp+S*0.07, S*0.035, S*0.1, 3, b.A >= 2)
	}
	tz := b.Tower(S*0.5, S*0.3, z, S*0.1, S*0.48+S*0.05*b.A, ternInt(st.K == flgSDwarf, 0, 1))
	_ = tz
	m.SetMat(MatCut)
	b.Block(S*0.4, S*0.22, S*0.6, S*0.5, z, z+S*0.18)
	b.Door(b.faceFrame(S*0.4, S*0.22, S*0.6, S*0.5, 0, 0.5, z), S*0.07, S*0.13)
	m.SetMat(MatCut)
	p := v3(S*0.5, S*0.8, z)
	m.ExtrudeZ(b.W.At(p.X, p.Y, 0), flgRect(-0.05, -0.04, 0.05, 0.04), z, z+0.16, 0.008, st.Wall, st.Wall2)
	m.SetMat(MatCloth)
	m.Face(hexc(0xe8dcb8), p.Add(v3(-0.07, -0.05, 0.16)), p.Add(v3(0.07, -0.05, 0.16)), p.Add(v3(0.07, 0.05, 0.19)), p.Add(v3(-0.07, 0.05, 0.19)))
	if st.K == flgSDwarf {
		for _, x := range []float64{S * 0.36, S * 0.64} {
			b.Brazier(x, S*0.8, z, 0.06)
		}
	} else if st.K == flgSElf {
		b.Tree(S*0.24, S*0.84, z, S*0.34, true)
		b.Tree(S*0.8, S*0.84, z, S*0.3, true)
	}
	if b.A >= 1 {
		b.Banner(S*0.66, S*0.82, z, S*0.3)
	}
}

func flgWorkshop(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	if st.K == flgSElf {
		m.SetMat(MatGround)
		m.ExtrudeZ(b.W.At(S*0.5, S*0.5, 0), flgPoly(S*0.4, 14, 0), z, z+0.02, 0.006, hexc(0x4a6a3a), hexc(0x5a7a44))
		for i := 0; i < 9; i++ {
			a := float64(i) / 9 * 2 * math.Pi
			p := v3(S*0.5+math.Cos(a)*S*0.34, S*0.5+math.Sin(a)*S*0.34, z)
			m.SetMat(MatRock)
			m.LoftF(b.W.At(p.X, p.Y, z).Pitch(math.Pi/2), []float64{0, S * 0.12, S * 0.18}, [][][2]float64{flgIrr(0.08, 0.06, 6, float64(i), 0.2), flgIrr(0.07, 0.05, 6, float64(i)+1, 0.2), flgIrr(0.03, 0.025, 6, 2, 0.2)}, hexc(0x8a8a80), true)
		}
		b.Tree(S*0.35, S*0.36, z, S*0.6, false)
		b.Tree(S*0.66, S*0.42, z, S*0.68, false)
		b.Tree(S*0.48, S*0.66, z, S*0.5, false)
		if b.A >= 2 {
			flgEntStatue(b, v3(S*0.72, S*0.74, z), S*0.3)
		}
		return
	}
	x0, y0, x1, y1 := S*0.1, S*0.1, S*0.66, S*0.5
	zp := b.Plinth(x0-0.03, y0-0.03, x1+0.03, y1+0.03, z, 0.05)
	b.Block(x0, y0, x1, y0+0.12, zp, zp+S*0.3)
	b.Block(x0, y0, x0+0.12, y1, zp, zp+S*0.3)
	for _, q := range [][2]float64{{x1, y1}, {x1, y0 + 0.2}, {(x0 + x1) / 2, y1}} {
		b.Column(q[0], q[1], zp, zp+S*0.3, 0.03)
	}
	if st.K == flgSDwarf {
		b.HipRoof(x0, y0, x1, y1, zp+S*0.3, S*0.12, 0.05)
	} else {
		b.Gable(x0, y0, x1, y1, zp+S*0.3, S*0.16, 0.05, true)
	}
	flgSiegeFrame(b, v3(S*0.62, S*0.74, z), S*0.5)
	m.SetMat(MatPlank)
	for i := 0; i < 4; i++ {
		m.BevelBox(b.W.At(S*0.32, S*0.32+float64(i)*0.05, zp+0.03+float64(i%2)*0.04), S*0.14, 0.02, 0.02, 0.004, st.Wood, st.Wood.Scale(1.1))
	}
	m.SetMat(MatRock)
	for i := 0; i < 5; i++ {
		m.ExtrudeZ(b.W.At(S*0.18+float64(i%3)*0.11, S*0.82+float64(i/3)*0.1, 0), flgIrr(0.05, 0.05, 6, float64(i), 0.2), z, z+0.08, 0.02, hexc(0x8a867e), hexc(0x9a968e))
	}
	if b.A >= 1 {
		b.Banner(S*0.9, S*0.12, z, S*0.32)
	}
	if b.A >= 2 {
		b.Crates(S*0.84, S*0.3, z, 0.08)
	}
}

func flgSiegeFrame(b *flgBB, p V3, L float64) {
	m, st := b.m, b.st
	m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		m.BevelBox(b.W.At(p.X, p.Y+s*L*0.18, p.Z+0.03), L*0.5, 0.025, 0.025, 0.005, st.Wood, st.Wood.Scale(1.1))
		m.Rod(p.Add(v3(-L*0.3, s*L*0.18, 0.05)), p.Add(v3(0, s*L*0.16, L*0.55)), 0.022, 0.018, 5, st.Wood)
		m.Rod(p.Add(v3(L*0.3, s*L*0.18, 0.05)), p.Add(v3(0, s*L*0.16, L*0.55)), 0.022, 0.018, 5, st.Wood)
	}
	m.Rod(p.Add(v3(0, -L*0.2, L*0.52)), p.Add(v3(0, L*0.2, L*0.52)), 0.02, 0.02, 6, st.Wood)
	m.Rod(p.Add(v3(-L*0.05, 0, L*0.52)), p.Add(v3(-L*0.55, 0, L*0.9)), 0.028, 0.016, 5, st.Wood.Scale(0.9))
	m.SetMat(MatMetal)
	m.Wheel(Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, p.Add(v3(L*0.32, L*0.22, 0.09)), 0.09, 0.03, 10, st.Wood, flgIron)
}

func flgEntStatue(b *flgBB, p V3, k float64) {
	tmp := NewMesh()
	flgEnt(tmp, &SFCtx{PC: b.PC}, false)
	tmp.Transform(func(q V3) V3 {
		return v3(p.X-q.Y*k, p.Y+q.X*k, p.Z+q.Z*k)
	})
	b.m.Append(tmp)
	b.m.Begin(1)
}

func flgCastle(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.04)
	zp := b.Plinth(S*0.1, S*0.1, S*0.9, S*0.9, z, 0.12)
	switch st.K {
	case flgSDwarf:
		flgMountain(b, S*0.5, S*0.26, zp, S*0.2, S*0.4, S*1.0)
		fr := Frame{v3(S*0.5, S*0.52, zp), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		m.SetMat(MatCut)
		m.Extrude(fr, [][2]float64{{-S * 0.3, 0}, {S * 0.3, 0}, {S * 0.3, S * 0.4}, {S * 0.18, S * 0.52}, {-S * 0.18, S * 0.52}, {-S * 0.3, S * 0.4}}, -0.1, 0.06, 0.012, st.Wall, st.Wall2)
		b.Door(fr.At(0, 0.06, 0), S*0.2, S*0.3)
		for i := 0; i < 3; i++ {
			m.SetMat(MatMetal)
			m.Groove(fr.P(-S*0.2, 0.062, S*(0.38+0.04*float64(i))), fr.P(S*0.2, 0.062, S*(0.38+0.04*float64(i))), fr.Y, 0.012, ternRGB(i == 1, st.Gold, st.Trim))
		}
		for _, x := range []float64{S * 0.2, S * 0.8} {
			L := flgLookOf("ironfoot", &SFCtx{PC: b.PC})
			L.B.Pose = flgPTwo
			b.Statue(L, v3(x, S*0.66, zp), S*0.55, math.Pi/2, st.Wall2)
		}
		for _, x := range []float64{S * 0.36, S * 0.64} {
			b.Brazier(x, S*0.74, zp, 0.1)
		}
		b.Steps(S*0.5, S*0.9, S*0.24, z, zp, 3, 1)
		if b.A >= 1 {
			b.Banner(S*0.12, S*0.86, zp, S*0.4)
			b.Banner(S*0.88, S*0.86, zp, S*0.4)
		}
		return
	case flgSElf:
		x0, y0, x1, y1 := S*0.2, S*0.2, S*0.8, S*0.66
		b.Block(x0, y0, x1, y1, zp, zp+S*0.26)
		b.WinRow(x0, y0, x1, y1, 0, zp+S*0.06, S*0.04, S*0.15, 5, b.A >= 2)
		b.WinRow(x0, y0, x1, y1, 1, zp+S*0.06, S*0.04, S*0.15, 4, b.A >= 2)
		b.Door(b.faceFrame(x0, y0, x1, y1, 0, 0.5, zp), S*0.08, S*0.2)
		b.Gable(x0, y0, x1, y1, zp+S*0.26, S*0.2, S*0.04, true)
		b.Block(S*0.34, S*0.28, S*0.66, S*0.56, zp+S*0.26, zp+S*0.42)
		b.WinRow(S*0.34, S*0.28, S*0.66, S*0.56, 0, zp+S*0.29, S*0.035, S*0.1, 3, b.A >= 2)
		b.Gable(S*0.34, S*0.28, S*0.66, S*0.56, zp+S*0.42, S*0.2, S*0.03, false)
		for _, x := range []float64{S * 0.2, S * 0.8} {
			b.Tower(x, S*0.2, zp, S*0.06, S*0.6+S*0.05*b.A, 1)
		}
		for i := 0; i < 6; i++ {
			b.Column(x0+(x1-x0)*float64(i)/5, y1+S*0.08, zp, zp+S*0.2, 0.016)
		}
		m.SetMat(MatMarble)
		m.ExtrudeZ(b.W, flgRect(x0, y1, x1, y1+S*0.1), zp+S*0.2, zp+S*0.22, 0.008, st.Wall, st.Gold)
		b.Tree(S*0.14, S*0.78, zp, S*0.4, true)
		b.Tree(S*0.86, S*0.78, zp, S*0.36, true)
		b.Steps(S*0.5, S*0.9, S*0.24, z, zp, 3, 1)
		if b.A >= 1 {
			b.WallBanner(b.faceFrame(x0, y0, x1, y1, 0, 0.25, zp+S*0.24), S*0.06, S*0.16)
			b.WallBanner(b.faceFrame(x0, y0, x1, y1, 0, 0.75, zp+S*0.24), S*0.06, S*0.16)
		}
		return
	}
	x0, y0, x1, y1 := S*0.22, S*0.2, S*0.78, S*0.66
	b.Block(x0, y0, x1, y1, zp, zp+S*0.28)
	b.WinRow(x0, y0, x1, y1, 0, zp+S*0.08, S*0.04, S*0.12, 4, b.A >= 2)
	b.WinRow(x0, y0, x1, y1, 1, zp+S*0.08, S*0.04, S*0.12, 4, b.A >= 2)
	b.Door(b.faceFrame(x0, y0, x1, y1, 0, 0.5, zp), S*0.09, S*0.18)
	b.MerlonRect(x0, y0, x1, y1, zp+S*0.28, 0.05, 0.1)
	troof := ternInt(st.K == flgSTrn, 1, 0)
	for _, q := range [][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
		b.Tower(q[0], q[1], zp, S*0.07, S*0.42, troof)
	}
	tz := b.Tower(S*0.5, S*0.42, zp+S*0.28, S*0.11, S*0.5+S*0.08*b.A, 0)
	if st.K == flgSTln {
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(S*0.5, S*0.42, 0), flgPoly(S*0.08, 8, math.Pi/8), tz, tz+S*0.1, 0.01, st.Wall, st.Wall2)
		b.Spire(S*0.5, S*0.42, tz+S*0.1, S*0.07, S*0.24, 8)
		m.SetMat(MatBark)
		tp := v3(S*0.5, S*0.82, zp)
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(tp.X, tp.Y, 0), flgPoly(0.12, 8, 0), zp, zp+0.05, 0.01, st.Wall, hexc(0x5a8a4a))
		m.SetMat(MatBark)
		flgBranch(m, tp.Add(v3(0, 0, 0.05)), tp.Add(v3(0, 0, S*0.18)), 0.03, 0.02, 1, hexc(0xe8e4dc))
		for i := 0; i < 5; i++ {
			a := float64(i)/5*2*math.Pi + 0.3
			flgBranch(m, tp.Add(v3(0, 0, S*0.16)), tp.Add(v3(math.Cos(a)*S*0.08, math.Sin(a)*S*0.08, S*0.26)), 0.015, 0.004, float64(i), hexc(0xe8e4dc))
		}
	} else {
		b.Spire(S*0.5, S*0.42, tz, S*0.1, S*0.26, 8)
		b.Emblem(b.faceFrame(x0, y0, x1, y1, 0, 0.5, zp+S*0.23), S*0.08)
	}
	b.Steps(S*0.5, S*0.9, S*0.22, z, zp, 3, 1)
	if b.A >= 1 {
		b.Banner(S*0.14, S*0.86, zp, S*0.4)
		b.Banner(S*0.86, S*0.86, zp, S*0.4)
	}
	if b.A >= 2 {
		b.WallBanner(b.faceFrame(x0, y0, x1, y1, 0, 0.2, zp+S*0.27), S*0.06, S*0.16)
		b.WallBanner(b.faceFrame(x0, y0, x1, y1, 0, 0.8, zp+S*0.27), S*0.06, S*0.16)
	}
}

func flgWatch(b *flgBB, kind int) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.02)
	if st.K == flgSElf && kind == 0 {
		flgMallorn(b, S/2, S/2, z, S*(0.82+0.077*b.A), b.A >= 2)
		pltrMallornAge(b)
		return
	}
	zp := b.Plinth(S*0.18, S*0.18, S*0.82, S*0.82, z, 0.04)
	if kind == 0 {
		b.Tower(S/2, S/2, zp, S*0.18, S*0.72, ternInt(st.K == flgSTln || st.K == flgSDwarf, 2, 1))
		b.Door(Frame{v3(S/2, S/2+S*0.18, zp), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, S*0.1, S*0.17)
		m.SetMat(MatPlank)
		bz := zp + S*0.46
		m.ExtrudeZ(b.W, flgRect(S*0.5+S*0.12, S*0.5-S*0.14, S*0.5+S*0.27, S*0.5+S*0.14), bz, bz+0.015, 0.004, st.Wood, st.Wood.Scale(1.1))
		for _, dy := range []float64{-S * 0.12, 0, S * 0.12} {
			m.Rod(v3(S*0.5+S*0.18, S*0.5+dy, bz-S*0.08), v3(S*0.5+S*0.26, S*0.5+dy, bz), 0.006, 0.006, 4, st.Wood)
			m.Rod(v3(S*0.5+S*0.26, S*0.5+dy, bz), v3(S*0.5+S*0.26, S*0.5+dy, bz+S*0.07), 0.005, 0.005, 4, st.Wood)
		}
		m.Rod(v3(S*0.5+S*0.26, S*0.5-S*0.14, bz+S*0.07), v3(S*0.5+S*0.26, S*0.5+S*0.14, bz+S*0.07), 0.005, 0.005, 4, st.Wood)
		b.Brazier(S*0.26, S*0.78, zp, 0.035)
		dltgWatchExtras(b, zp, S*0.18, S*0.72)
		if b.A >= 1 {
			b.m.SetMat(MatMetal)
			b.Banner(S*0.5+S*0.18, S*0.5+S*0.1, zp+S*0.72, S*0.24)
		}
		return
	}
	b.Block(S*0.26, S*0.26, S*0.74, S*0.74, zp, zp+S*0.48)
	b.Opening(b.faceFrame(S*0.26, S*0.26, S*0.74, S*0.74, 0, 0.5, zp+S*0.18), S*0.05, S*0.14, 4, false, false)
	b.Opening(b.faceFrame(S*0.26, S*0.26, S*0.74, S*0.74, 1, 0.5, zp+S*0.18), S*0.05, S*0.14, 4, false, false)
	m.SetMat(ternMat(st.K == flgSDwarf || st.K == flgSElf, st.WallM, MatPlank))
	top := zp + S*0.48
	m.ExtrudeZ(b.W, flgRect(S*0.18, S*0.18, S*0.82, S*0.82), top, top+0.04, 0.008, ternRGB(st.K == flgSDwarf || st.K == flgSElf, st.Wall, st.Wood), st.Wall2)
	b.MerlonRect(S*0.2, S*0.2, S*0.8, S*0.8, top+0.04, 0.03, 0.08)
	for _, q := range [][2]float64{{0.2, 0.2}, {0.8, 0.2}, {0.2, 0.8}, {0.8, 0.8}} {
		b.Column(S*q[0], S*q[1], top+0.04, top+S*0.24, 0.01)
	}
	if st.K == flgSElf || st.K == flgSTrn {
		b.Spire(S/2, S/2, top+S*0.24, S*0.36, S*0.3, 8)
	} else {
		b.HipRoof(S*0.2, S*0.2, S*0.8, S*0.8, top+S*0.24, S*0.16, 0.03)
	}
}

func flgDefTower(b *flgBB, air bool) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	if st.K == flgSElf && !air {
		b.Tree(S*0.3, S*0.3, z, S*(0.5+0.04*b.A), false)
		flgEntStatue(b, v3(S*0.55, S*0.55, z), S*(0.27+0.03*b.A))
		pltrEntAge(b, z)
		m.SetMat(MatRock)
		m.ExtrudeZ(b.W.At(S*0.78, S*0.74, 0), flgIrr(0.1, 0.1, 6, 3, 0.2), z, z+0.14, 0.03, hexc(0x8a867e), hexc(0x9a968e))
		return
	}
	zp := b.Plinth(S*0.14, S*0.14, S*0.86, S*0.86, z, 0.06)
	top := b.Tower(S/2, S/2, zp, S*0.26, S*0.62, 0)
	if air {
		p := v3(S/2, S/2, top+0.04)
		m.SetMat(MatPlank)
		m.Lathe(p.X, p.Y, top, 0.05, [][2]float64{{0, 0.1}, {1, 0.08}}, 8, st.Wood, true)
		m.BevelBox(Frame{p.Add(v3(0.02, 0.06, 0.06)), v3(0.4, 1, 0.25).Norm(), v3(-1, 0.4, 0).Norm(), v3(0, 0, 1)}, 0.24, 0.035, 0.03, 0.008, st.Wood, st.Wood.Scale(1.1))
		fw := v3(0.4, 1, 0.25).Norm()
		side := v3(-1, 0.4, 0).Norm()
		arm0 := p.Add(fw.Mul(0.2)).Add(v3(0, 0, 0.07))
		m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			m.Rod(arm0, arm0.Add(side.Mul(s*0.22)).Add(fw.Mul(-0.06)), 0.018, 0.01, 5, flgIron)
			m.SetMat(MatFlat)
			m.Rod(arm0.Add(side.Mul(s*0.22)).Add(fw.Mul(-0.06)), p.Add(fw.Mul(-0.15)).Add(v3(0, 0, 0.08)), 0.003, 0.003, 3, hexc(0xd8d0c0))
			m.SetMat(MatMetal)
		}
		flgArrow(m, p.Add(fw.Mul(-0.15)).Add(v3(0, 0, 0.1)), p.Add(fw.Mul(0.3)).Add(v3(0, 0, 0.1)), hexc(0xe0e0e0))
	} else {
		p := v3(S/2, S/2, top+0.02)
		m.SetMat(MatPlank)
		for _, s := range []float64{-1, 1} {
			m.Rod(p.Add(v3(-0.16, s*0.1, 0)), p.Add(v3(0, s*0.1, 0.24)), 0.018, 0.014, 5, st.Wood)
			m.Rod(p.Add(v3(0.16, s*0.1, 0)), p.Add(v3(0, s*0.1, 0.24)), 0.018, 0.014, 5, st.Wood)
		}
		m.Rod(p.Add(v3(0, -0.12, 0.24)), p.Add(v3(0, 0.12, 0.24)), 0.016, 0.016, 5, st.Wood)
		m.Rod(p.Add(v3(0.12, 0.05, 0.12)), p.Add(v3(-0.12, -0.24, 0.48)), 0.022, 0.012, 5, st.Wood.Scale(0.9))
		m.SetMat(MatMetal)
		m.BevelBox(Frame{p.Add(v3(0.12, 0.08, 0.08)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.06, 0.06, 0.06, 0.01, flgIron, flgIron)
		m.SetMat(MatRock)
		m.ExtrudeZ(b.W.At(p.X-0.12, p.Y-0.26, 0), flgIrr(0.04, 0.04, 6, 1, 0.2), p.Z+0.46, p.Z+0.53, 0.015, hexc(0x8a867e), hexc(0x9a968e))
	}
	if b.A >= 1 {
		b.Banner(S*0.5+S*0.3, S*0.5+S*0.2, zp, S*0.4)
	}
}

func flgAerie(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.04)
	m.SetMat(MatRock)
	rock := hexc(0x8a8680)
	if st.K == flgSDwarf {
		rock = hexc(0x6e6c68)
	}
	m.LoftF(b.W.At(S*0.48, S*0.42, z).Pitch(math.Pi/2), []float64{0, S * 0.2, S * 0.45, S * 0.7, S * 0.86}, [][][2]float64{flgIrr(S*0.36, S*0.32, 8, 1, 0.18), flgIrr(S*0.26, S*0.24, 8, 2, 0.2), flgIrr(S*0.2, S*0.18, 8, 3, 0.22), flgIrr(S*0.16, S*0.15, 8, 4, 0.2), flgIrr(S*0.14, S*0.13, 8, 5, 0.15)}, rock, true)
	for i, q := range [][3]float64{{0.68, 0.5, 0.35}, {0.3, 0.6, 0.5}, {0.62, 0.3, 0.62}} {
		m.LoftF(b.W.At(S*q[0], S*q[1], z+S*q[2]-0.12).Pitch(math.Pi/2), []float64{0, 0.1, 0.13}, [][][2]float64{flgIrr(0.12, 0.1, 6, float64(i), 0.2), flgIrr(0.2, 0.16, 6, float64(i)+1, 0.15), flgIrr(0.18, 0.15, 6, 2, 0.1)}, rock.Scale(1.05), true)
	}
	top := z + S*0.86
	m.SetMat(MatBark)
	for i := 0; i < 14; i++ {
		a := float64(i) / 14 * 2 * math.Pi
		a2 := a + 1.2
		p0 := v3(S*0.48+math.Cos(a)*S*0.17, S*0.42+math.Sin(a)*S*0.17, top+0.02+float64(i%3)*0.02)
		p1 := v3(S*0.48+math.Cos(a2)*S*0.17, S*0.42+math.Sin(a2)*S*0.17, top+0.03+float64((i+1)%3)*0.02)
		m.Rod(p0, p1, 0.022, 0.016, 4, hexc(0x6a5038).Scale(0.9+0.05*float64(i%3)))
	}
	for _, a := range []float64{0.5, 2.6, 4.4} {
		p := v3(S*0.48, S*0.42, top)
		flgBranch(m, p.Add(v3(math.Cos(a)*S*0.1, math.Sin(a)*S*0.1, 0)), p.Add(v3(math.Cos(a)*S*0.3, math.Sin(a)*S*0.3, S*0.1)), 0.03, 0.01, a, hexc(0x8a7a64))
	}
	flgPerchedEagle(b, v3(S*0.48, S*0.42, top+0.05), S*1.0, 0.6)
	if b.A >= 3 {
		flgPerchedEagle(b, v3(S*0.3, S*0.6, z+S*0.5), S*0.6, 2.2)
	}
	m.SetMat(MatCut)
	for i := 0; i < 5; i++ {
		zz := z + float64(i)*0.06
		m.ExtrudeZ(b.W, flgRect(S*0.62+float64(i)*0.05, S*0.66, S*0.82+float64(i)*0.05, S*0.78), zz, zz+0.06, 0.008, st.Wall.Scale(0.88), st.Wall)
	}
	if b.A >= 1 {
		b.Banner(S*0.2, S*0.84, z, S*0.36)
	}
	if b.A >= 2 {
		b.Banner(S*0.84, S*0.86, z, S*0.36)
	}
}

func flgPen(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	m.SetMat(MatGround)
	m.ExtrudeZ(b.W, flgRect(S*0.08, S*0.08, S*0.92, S*0.92), z, z+0.008, 0.002, hexc(0x6a8a4a), hexc(0x7a9a54))
	z += 0.008
	fence := st.Wood
	matF := MatPlank
	if st.K == flgSDwarf || st.K == flgSElf {
		matF = MatCut
		fence = st.Wall
	}
	m.SetMat(matF)
	pts := [][2]float64{{0.1, 0.1}, {0.9, 0.1}, {0.9, 0.9}, {0.1, 0.9}}
	for i := 0; i < 4; i++ {
		a, c := v3(S*pts[i][0], S*pts[i][1], z), v3(S*pts[(i+1)%4][0], S*pts[(i+1)%4][1], z)
		n := 6
		for j := 0; j <= n; j++ {
			if i == 2 && j == 3 {
				continue
			}
			p := lerp3(a, c, float64(j)/float64(n))
			m.ExtrudeZ(b.W.At(p.X, p.Y, 0), secOctC(0.035, 0.035, 0.009), z, z+0.2, 0.004, fence, fence.Scale(1.1))
		}
		for _, h := range []float64{0.09, 0.17} {
			m.Rod(a.Add(v3(0, 0, h)), c.Add(v3(0, 0, h)), 0.011, 0.011, 4, fence.Scale(0.95))
		}
	}
	x0, y0, x1, y1 := S*0.14, S*0.14, S*0.5, S*0.4
	b.Block(x0, y0, x1, y0+0.08, z, z+S*0.18)
	b.Block(x0, y0, x0+0.08, y1, z, z+S*0.18)
	m.SetMat(MatPlank)
	for _, q := range [][2]float64{{x1, y1}, {x1, y0}} {
		m.ExtrudeZ(b.W.At(q[0], q[1], 0), secOctC(0.04, 0.04, 0.01), z, z+S*0.18, 0.004, st.Wood, st.Wood)
	}
	if st.K == flgSElf || st.K == flgSDwarf {
		b.HipRoof(x0, y0, x1, y1, z+S*0.18, S*0.1, 0.04)
	} else {
		b.Gable(x0, y0, x1, y1, z+S*0.18, S*ternF(st.K == flgSHrs, 0.16, 0.1), 0.04, true)
	}
	m.SetMat(MatPlank)
	m.Extrude(Frame{v3(S*0.62, S*0.3, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.14, 0.02}, {0.14, 0.02}, {0.16, 0.1}, {-0.16, 0.1}}, -0.05, 0.05, 0.006, st.Wood, st.Wood.Scale(1.1))
	m.SetMat(MatThatch)
	m.ExtrudeZ(b.W, flgRect(S*0.62-0.13, S*0.3-0.04, S*0.62+0.13, S*0.3+0.04), z+0.08, z+0.11, 0.01, hexc(0xc8aa60), hexc(0xd8ba70))
	m.LoftF(b.W.At(S*0.24, S*0.7, z).Pitch(math.Pi/2), []float64{0, 0.1, 0.17}, [][][2]float64{flgIrr(0.13, 0.11, 7, 1, 0.1), flgIrr(0.11, 0.09, 7, 2, 0.1), flgIrr(0.05, 0.04, 7, 3, 0.1)}, hexc(0xc8aa60), true)
	if b.A >= 1 {
		b.Banner(S*0.92, S*0.92, z, S*0.32)
	}
}

func flgInn(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.04)
	x0, y0, x1, y1 := S*0.14, S*0.14, S*0.64, S*0.56
	zp := b.Plinth(x0-0.03, y0-0.03, x1+0.03, y1+0.03, z, 0.05)
	h1 := S * 0.18
	if st.K == flgSHrs {
		m.SetMat(MatStone)
		m.ExtrudeZ(b.W, flgRect(x0, y0, x1, y1), zp, zp+h1, 0.01, hexc(0x9a968a), hexc(0xaaa69a))
		m.SetMat(MatPlaster)
		m.ExtrudeZ(b.W, flgRect(x0-0.04, y0-0.04, x1+0.04, y1+0.04), zp+h1, zp+h1*2, 0.01, hexc(0xd8ccb0), hexc(0xe0d4b8))
		m.SetMat(MatPlank)
		for i := 0; i <= 6; i++ {
			x := x0 - 0.04 + (x1-x0+0.08)*float64(i)/6
			m.BevelBox(b.W.At(x, y1+0.045, zp+h1*1.5), 0.016, 0.006, h1/2, 0.003, st.Wood, st.Wood)
		}
		for i := 0; i <= 4; i++ {
			y := y0 - 0.04 + (y1-y0+0.08)*float64(i)/4
			m.BevelBox(b.W.At(x1+0.045, y, zp+h1*1.5), 0.006, 0.016, h1/2, 0.003, st.Wood, st.Wood)
		}
		for _, zz := range []float64{zp + h1 + 0.01, zp + h1*2 - 0.01} {
			m.BevelBox(b.W.At((x0+x1)/2, y1+0.046, zz), (x1-x0)/2+0.05, 0.007, 0.012, 0.003, st.Wood, st.Wood)
			m.BevelBox(b.W.At(x1+0.046, (y0+y1)/2, zz), 0.007, (y1-y0)/2+0.05, 0.012, 0.003, st.Wood, st.Wood)
		}
		for i := 0; i < 6; i += 2 {
			xa := x0 - 0.04 + (x1-x0+0.08)*float64(i)/6
			xb := x0 - 0.04 + (x1-x0+0.08)*float64(i+1)/6
			m.Rod(v3(xa, y1+0.047, zp+h1+0.02), v3(xb, y1+0.047, zp+h1*2-0.02), 0.008, 0.008, 4, st.Wood)
		}
		b.Gable(x0-0.04, y0-0.04, x1+0.04, y1+0.04, zp+h1*2, S*0.26, 0.06, true)
	} else {
		b.Block(x0, y0, x1, y1, zp, zp+h1*2)
		b.Band(x0, y0, x1, y1, zp+h1, 0.025, 0.012, st.Trim)
		if st.K == flgSElf || st.K == flgSDwarf {
			b.HipRoof(x0, y0, x1, y1, zp+h1*2, S*ternF(st.K == flgSElf, 0.24, 0.12), 0.05)
		} else {
			b.Gable(x0, y0, x1, y1, zp+h1*2, S*0.16, 0.05, true)
		}
	}
	b.Door(b.faceFrame(x0, y0, x1, y1, 0, 0.3, zp), S*0.08, S*0.14)
	b.WinRow(x0, y0, x1, y1, 0, zp+S*0.05, S*0.05, S*0.08, 3, true)
	b.WinRow(x0-0.045, y0-0.045, x1+0.045, y1+0.045, 0, zp+h1+S*0.04, S*0.05, S*0.08, 3, true)
	b.WinRow(x0-0.045, y0-0.045, x1+0.045, y1+0.045, 1, zp+h1+S*0.04, S*0.05, S*0.08, 2, true)
	m.SetMat(MatStone)
	m.ExtrudeZ(b.W.At(x0+0.12, y0+0.12, 0), flgRect(-0.07, -0.07, 0.07, 0.07), zp, zp+h1*2+S*0.3, 0.01, hexc(0x8a867a), hexc(0x5a5650))
	sp := v3(x0+(x1-x0)*0.62, y1+0.05, zp+h1*0.95)
	m.SetMat(MatMetal)
	m.Rod(sp, sp.Add(v3(0, 0.18, 0)), 0.008, 0.008, 4, hexc(0x3a3836))
	m.SetMat(MatPlank)
	m.BevelBox(Frame{sp.Add(v3(0, 0.13, -0.08)), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, 0.06, 0.008, 0.06, 0.004, st.Cloth, st.Gold)
	px0, py0, px1, py1 := S*0.7, S*0.16, S*0.9, S*0.52
	m.SetMat(MatPlank)
	for _, q := range [][2]float64{{px1, py0}, {px1, py1}, {px0, py1}} {
		m.ExtrudeZ(b.W.At(q[0], q[1], 0), secOctC(0.04, 0.04, 0.01), z, z+S*0.16, 0.004, st.Wood, st.Wood)
	}
	m.SetMat(st.RoofM)
	m.Extrude(Frame{v3(px0-0.03, py0-0.03, z+S*0.2), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{0, 0}, {px1 - px0 + 0.06, -S * 0.05}, {px1 - px0 + 0.06, -S*0.05 + 0.03}, {0, 0.03}}, 0, py1-py0+0.06, 0.005, st.Roof2, st.Roof)
	for i := 0; i < 3; i++ {
		m.SetMat(MatPlank)
		x := S*0.2 + float64(i)*0.16
		m.Lathe(x, S*0.74, z, 0.14, [][2]float64{{0, 0.05}, {0.5, 0.06}, {1, 0.05}}, 8, st.Wood.Scale(0.9), true)
	}
	m.ExtrudeZ(b.W, flgRect(S*0.6, S*0.7, S*0.8, S*0.8), z+0.1, z+0.12, 0.004, st.Wood, st.Wood.Scale(1.1))
	m.ExtrudeZ(b.W.At(S*0.7, S*0.75, 0), secOctC(0.03, 0.03, 0.008), z, z+0.1, 0.003, st.Wood, st.Wood)
	if b.A >= 1 {
		b.Banner(S*0.94, S*0.62, z, S*0.32)
	}
	if b.A >= 2 {
		b.Tree(S*0.86, S*0.86, z, S*0.36, st.K == flgSElf)
	}
}

func flgCouncil(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.04)
	cx, cy := S*0.5, S*0.5
	zp := z + 0.08
	m.SetMat(st.WallM)
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(S*0.42, 16, 0), z, z+0.04, 0.01, st.Wall.Scale(0.88), st.Wall)
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(S*0.36, 16, 0), z+0.04, zp, 0.01, st.Wall, st.Wall2)
	flgStarAt(m, Frame{v3(cx, cy, zp+0.002), v3(1, 0, 0), v3(0, 0, 1), v3(0, -1, 0)}, S*0.12, st.Gold.Scale(0.8))
	n := 10
	r := S * 0.33
	ch := S * 0.34
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		b.Column(cx+math.Cos(a)*r, cy+math.Sin(a)*r, zp, zp+ch, 0.03)
	}
	m.SetMat(st.WallM)
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(r*1.08, n*2, 0), zp+ch, zp+ch+0.05, 0.01, st.Trim, st.Wall2)
	switch st.K {
	case flgSDwarf:
		b.Spire(cx, cy, zp+ch+0.05, r*0.95, S*0.3, 4)
	case flgSElf:
		m.SetMat(st.RoofM)
		m.Lathe(cx, cy, zp+ch+0.05, S*0.42, [][2]float64{{0, r * 1.12}, {0.06, r * 1.0}, {0.25, r * 0.66}, {0.55, r * 0.32}, {0.85, r * 0.08}, {1, 0.005}}, n, st.Roof, true)
	default:
		m.SetMat(st.RoofM)
		m.Lathe(cx, cy, zp+ch+0.05, S*0.3, [][2]float64{{0, r * 1.08}, {0.12, r * 0.98}, {0.12, r * 0.86}, {0.5, r * 0.62}, {0.85, r * 0.25}, {1, 0.005}}, n, st.Roof, true)
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(r*0.3, n, 0), zp+ch+0.05+S*0.27, zp+ch+0.05+S*0.36, 0.008, st.Wall, st.Wall2)
		b.Spire(cx, cy, zp+ch+0.05+S*0.36, r*0.32, S*0.1, n)
	}
	m.SetMat(MatCut)
	for i := 0; i < 9; i++ {
		a := float64(i)/9*2*math.Pi + 0.3
		p := v3(cx+math.Cos(a)*S*0.22, cy+math.Sin(a)*S*0.22, zp)
		out := v3(math.Cos(a), math.Sin(a), 0)
		f := Frame{p, v3(-out.Y, out.X, 0), out, v3(0, 0, 1)}
		m.Extrude(f, [][2]float64{{-0.06, 0}, {0.06, 0}, {0.06, 0.07}, {-0.06, 0.07}}, -0.04, 0.04, 0.006, st.Wall2, st.Wall2)
		m.Extrude(f, [][2]float64{{-0.06, 0.07}, {0.06, 0.07}, {0.05, 0.16}, {-0.05, 0.16}}, 0.03, 0.05, 0.004, st.Wall2, st.Wall2)
	}
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(0.06, 8, 0), zp, zp+0.12, 0.008, st.Trim, st.Gold)
	m.GlowDot(hexc(0xffe080), v3(cx, cy, zp+0.15), 0.035)
	b.Steps(cx, cy+S*0.42, S*0.2, z, z+0.04, 1, 1)
	if b.A >= 1 {
		b.Tree(S*0.1, S*0.12, z, S*0.36, st.K == flgSElf)
		b.Tree(S*0.9, S*0.14, z, S*0.32, st.K == flgSElf)
	}
	if b.A >= 2 {
		b.Banner(S*0.1, S*0.9, z, S*0.32)
		b.Banner(S*0.9, S*0.9, z, S*0.32)
	}
}

func flgWard(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	cx, cy := S*0.5, S*0.5
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(S*0.44, 12, 0), z, z+0.03, 0.008, st.Wall.Scale(0.82), st.Wall.Scale(0.9))
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(S*0.4, 12, 0), z+0.03, z+0.05, 0.008, st.Wall.Scale(0.88), st.Wall)
	for i := 0; i < 12; i++ {
		a0 := float64(i) / 12 * 2 * math.Pi
		a1 := a0 + 2*math.Pi/12*0.7
		r0, r1 := S*0.2, S*0.23
		m.Glow(st.Glow.Scale(0.6), v3(cx+math.Cos(a0)*r0, cy+math.Sin(a0)*r0, z+0.052), v3(cx+math.Cos(a1)*r0, cy+math.Sin(a1)*r0, z+0.052), v3(cx+math.Cos(a1)*r1, cy+math.Sin(a1)*r1, z+0.052), v3(cx+math.Cos(a0)*r1, cy+math.Sin(a0)*r1, z+0.052))
		if i%3 != 0 {
			am := (a0 + a1) / 2
			p := v3(cx+math.Cos(am)*S*0.42, cy+math.Sin(am)*S*0.42, z)
			m.SetMat(MatRock)
			m.ExtrudeZ(b.W.At(p.X, p.Y, 0), flgIrr(0.05, 0.04, 6, float64(i), 0.2), z, z+0.07+0.02*float64(i%2), 0.015, hexc(0x8a8a80), hexc(0x9a9a90))
			m.SetMat(MatCut)
		}
	}
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		p := v3(cx+math.Cos(a)*S*0.3, cy+math.Sin(a)*S*0.3, z+0.05)
		out := v3(math.Cos(a), math.Sin(a), 0)
		f := Frame{p, v3(-out.Y, out.X, 0), out.Mul(-1), v3(0, 0, 1)}
		m.SetMat(st.WallM)
		var prof [][2]float64
		switch st.K {
		case flgSElf:
			prof = flgOpenProf(1, S*0.16, S*0.42)
		case flgSDwarf:
			prof = [][2]float64{{-S * 0.11, 0}, {S * 0.11, 0}, {S * 0.09, S * 0.3}, {S * 0.05, S * 0.38}, {-S * 0.05, S * 0.38}, {-S * 0.09, S * 0.3}}
		default:
			prof = [][2]float64{{-S * 0.1, 0}, {S * 0.1, 0}, {S * 0.085, S * 0.28}, {S * 0.04, S * 0.36}, {-S * 0.03, S * 0.37}, {-S * 0.08, S * 0.3}}
		}
		m.Extrude(f, prof, -0.06, 0.06, 0.015, st.Wall, st.Wall2)
		m.SetMat(MatCut)
		m.ExtrudeZ(Frame{p, f.X, f.Y, f.Z}, flgRect(-S*0.13, -0.09, S*0.13, 0.09), -0.01, 0.04, 0.01, st.Trim, st.Wall2)
		g := f.At(0, 0.061, S*0.2)
		flgEmblem(m, g, st.Emb, S*0.12, st.Glow)
		m.Glow(st.Glow.Scale(0.7), g.P(-0.012, 0.001, -S*0.14), g.P(0.012, 0.001, -S*0.14), g.P(0.012, 0.001, -S*0.07), g.P(-0.012, 0.001, -S*0.07))
	}
	m.SetMat(MatCut)
	m.Lathe(cx, cy, z+0.05, S*0.2, [][2]float64{{0, 0.09}, {0.7, 0.06}, {1, 0.1}}, 8, st.Trim, true)
	m.SetMat(MatCrystal)
	m.LoftF(b.W.At(cx, cy, z+0.05+S*0.2).Pitch(math.Pi/2), []float64{0, S * 0.1, S * 0.22}, [][][2]float64{flgPoly(0.04, 6, 0), flgPoly(0.06, 6, 0.3), flgPoly(0.005, 6, 0)}, st.Glow, true)
	m.GlowDot(st.Glow, v3(cx, cy, z+0.05+S*0.32), S*0.08)
}

func flgMageTower(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	zp := b.Plinth(S*0.22, S*0.22, S*0.78, S*0.78, z, 0.06)
	top := b.Tower(S/2, S/2, zp, S*0.13, S*0.62, -1)
	_ = top
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		b.Column(S/2+math.Cos(a)*S*0.12, S/2+math.Sin(a)*S*0.12, top, top+S*0.18, 0.01)
	}
	b.Spire(S/2, S/2, top+S*0.18, S*0.15, S*ternF(st.K == flgSElf, 0.3, 0.2), 8)
	orb := hexc(0x9ac8ff)
	if st.K == flgSDwarf {
		orb = hexc(0xffb050)
	}
	if st.K == flgSTrn {
		orb = hexc(0x30384a)
		m.SetMat(MatCrystal)
		m.Sphere(S/2, S/2, top+S*0.08, S*0.05, 8, orb)
		m.GlowDot(hexc(0xc04020), v3(S/2, S/2+S*0.03, top+S*0.09), S*0.025)
	} else {
		m.GlowDot(orb, v3(S/2, S/2, top+S*0.08), S*0.07)
	}
	if b.A >= 1 {
		b.Banner(S*0.2, S*0.8, zp, S*0.3)
	}
}

func flgPerchedEagle(b *flgBB, p V3, span, yaw float64) {
	tmp := NewMesh()
	flgEagle(tmp, &SFCtx{PC: b.PC})
	lo, hi := meshBounds(tmp)
	k := span / math.Max(1e-6, hi.Y-lo.Y)
	cy, sy := math.Cos(yaw), math.Sin(yaw)
	tmp.Transform(func(q V3) V3 {
		q = v3(q.X*k, q.Y*k, (q.Z-lo.Z)*k)
		return v3(p.X+q.X*cy-q.Y*sy, p.Y+q.X*sy+q.Y*cy, p.Z+q.Z)
	})
	b.m.Append(tmp)
	b.m.Begin(1)
}

func flgWonder(b *flgBB) {
	switch b.st.K {
	case flgSElf:
		flgHiddenvale(b)
	case flgSDwarf:
		flgDeeppeak(b)
	case flgSTrn:
		flgAmonSul(b)
	default:
		flgWhitecity(b)
	}
}

func (b *flgBB) arcWall(cx, cy, z, r, h, a0, a1 float64, n int, merl bool) {
	m, st := b.m, b.st
	for i := 0; i < n; i++ {
		t0 := a0 + (a1-a0)*float64(i)/float64(n)
		t1 := a0 + (a1-a0)*float64(i+1)/float64(n)
		p0 := v3(cx+math.Cos(t0)*r, cy+math.Sin(t0)*r, z)
		p1 := v3(cx+math.Cos(t1)*r, cy+math.Sin(t1)*r, z)
		d := p1.Sub(p0)
		L := d.Len()
		dir := d.Mul(1 / L)
		side := v3(-dir.Y, dir.X, 0)
		mid := lerp3(p0, p1, 0.5)
		m.SetMat(st.WallM)
		m.Extrude(Frame{mid, side, dir.Mul(-1), v3(0, 0, 1)}, [][2]float64{{-0.1, 0}, {0.1, 0}, {0.08, h}, {-0.08, h}}, -L/2-0.01, L/2+0.01, 0.008, st.Wall, st.Wall2)
		if merl {
			b.Merlons(p0.Add(v3(0, 0, h)), p1.Add(v3(0, 0, h)), 0.12, 0.1)
		}
	}
}

func flgWhitecity(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.06)
	cx, cy := S*0.5, S*0.42
	flgMountain(b, cx, S*0.12, z, S*0.09, S*0.43, S*1.15)
	tiers := 5
	hz := z
	for i := 0; i < tiers; i++ {
		r := S * (0.46 - 0.075*float64(i))
		th := S * 0.11
		m.SetMat(MatCut)
		plan := [][2]float64{}
		for k := 0; k <= 12; k++ {
			a := -math.Pi*0.05 + (math.Pi*1.1)*float64(k)/12
			plan = append(plan, [2]float64{cx + math.Cos(a)*r, cy + math.Sin(a)*r})
		}
		plan = append(plan, [2]float64{cx - r, cy - S*0.2}, [2]float64{cx + r, cy - S*0.2})
		m.ExtrudeZ(b.W, plan, hz, hz+th, 0.01, st.Wall.Scale(0.92), st.Wall.Scale(0.85))
		b.arcWall(cx, cy, hz+th, r, S*0.04, -math.Pi*0.05, math.Pi*1.05, 10, i < 3)
		nh := 7 - i
		for k := 0; k < nh; k++ {
			a := math.Pi*0.12 + (math.Pi*0.76)*(float64(k)+0.5)/float64(nh)
			rr := r - S*0.05
			hx, hy := cx+math.Cos(a)*rr, cy+math.Sin(a)*rr
			w := S * 0.022
			hh := S * (0.03 + 0.012*float64(k%3))
			m.SetMat(MatCut)
			fr := Frame{v3(hx, hy, hz+th), v3(-math.Sin(a), math.Cos(a), 0), v3(math.Cos(a), math.Sin(a), 0), v3(0, 0, 1)}
			m.BevelBox(fr.At(0, 0, hh/2), w, w*0.9, hh/2, 0.005, st.Wall2, st.Wall2)
			m.SetMat(st.RoofM)
			m.Extrude(Frame{fr.P(0, 0, hh), fr.Y, fr.X.Mul(-1), fr.Z}, [][2]float64{{-w, 0}, {w, 0}, {0, w * 0.6}}, -w, w, 0.003, st.Roof2, st.Roof)
			m.SetMat(MatFlat)
			m.Face(st.Win, fr.P(-w*0.3, w*0.91, hh*0.3), fr.P(w*0.3, w*0.91, hh*0.3), fr.P(w*0.3, w*0.91, hh*0.7), fr.P(-w*0.3, w*0.91, hh*0.7))
		}
		gf := Frame{v3(cx+math.Cos(math.Pi/2+0.35*float64(i%2*2-1))*r, cy+math.Sin(math.Pi/2+0.35*float64(i%2*2-1))*r+0.1, hz+th), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		if i == 0 {
			gf = Frame{v3(cx+r*0.35, cy+r*0.94+0.1, hz), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
			b.Door(gf, S*0.05, th*0.8)
		}
		hz += th
	}
	m.SetMat(MatCut)
	m.Extrude(Frame{v3(cx, cy, z), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{0, 0}, {S * 0.44, 0}, {S * 0.44, S * 0.04}, {S * 0.1, hz - z}, {0, hz - z}}, -S*0.03, S*0.03, 0.012, st.Wall.Scale(0.95), st.Wall2)
	b.Merlons(v3(cx, cy+S*0.44, z+S*0.04), v3(cx, cy+S*0.1, hz), 0.08, 0.08)
	m.SetMat(MatCut)
	b.Block(cx-S*0.06, cy-S*0.04, cx+S*0.06, cy+S*0.06, hz, hz+S*0.05)
	b.Gable(cx-S*0.06, cy-S*0.04, cx+S*0.06, cy+S*0.06, hz+S*0.05, S*0.02, 0.02, false)
	tz := b.Tower(cx, cy-S*0.07, hz, S*0.028, S*0.32, 0)
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W.At(cx, cy-S*0.07, 0), flgPoly(S*0.02, 8, math.Pi/8), tz, tz+S*0.04, 0.006, st.Wall, st.Wall2)
	b.Spire(cx, cy-S*0.07, tz+S*0.04, S*0.018, S*0.08, 8)
	b.Banner(cx+S*0.03, cy-S*0.04, tz, S*0.08)
	m.SetMat(MatBark)
	tp := v3(cx, cy+S*0.08, hz)
	flgBranch(m, tp, tp.Add(v3(0, 0, S*0.05)), 0.03, 0.02, 1, hexc(0xe8e4dc))
	for i := 0; i < 5; i++ {
		a := float64(i)/5*2*math.Pi + 0.3
		flgBranch(m, tp.Add(v3(0, 0, S*0.045)), tp.Add(v3(math.Cos(a)*S*0.03, math.Sin(a)*S*0.03, S*0.08)), 0.015, 0.004, float64(i), hexc(0xe8e4dc))
	}
	if b.A >= 1 {
		for _, x := range []float64{S * 0.2, S * 0.8} {
			b.Banner(x, S*0.9, z, S*0.14)
		}
	}
}

func flgHiddenvale(b *flgBB) {
	S, m := b.S, b.m
	z := b.Ground(0.06)
	flgMountain(b, S*0.5, S*0.12, z, S*0.09, S*0.44, S*0.85)
	for _, x := range []float64{S * 0.25, S * 0.72} {
		m.SetMat(MatFlat)
		top := z + S*0.7
		m.Glow(hexc(0xc8e4f0).Scale(0.8), v3(x-S*0.03, S*0.2, top), v3(x+S*0.03, S*0.2, top), v3(x+S*0.05, S*0.24, z+0.02), v3(x-S*0.05, S*0.24, z+0.02))
		m.ExtrudeZ(b.W.At(x, S*0.28, 0), flgIrr(S*0.08, S*0.05, 8, x, 0.1), z, z+0.02, 0.004, hexc(0x5a8a9a), hexc(0x8ab8c8))
	}
	z1 := b.Plinth(S*0.12, S*0.26, S*0.88, S*0.86, z, S*0.04)
	z2 := b.Plinth(S*0.24, S*0.3, S*0.76, S*0.6, z1, S*0.04)
	type hall struct{ x0, y0, x1, y1, zb, h float64 }
	for i, hh := range []hall{{0.16, 0.6, 0.42, 0.8, z1, 0.1}, {0.56, 0.62, 0.84, 0.82, z1, 0.09}, {0.3, 0.34, 0.7, 0.52, z2, 0.13}, {0.14, 0.3, 0.26, 0.5, z1, 0.08}} {
		x0, y0, x1, y1 := S*hh.x0, S*hh.y0, S*hh.x1, S*hh.y1
		b.Block(x0, y0, x1, y1, hh.zb, hh.zb+S*hh.h)
		b.WinRow(x0, y0, x1, y1, 0, hh.zb+S*0.015, S*0.018, S*hh.h*0.55, 4, b.A >= 2)
		b.WinRow(x0, y0, x1, y1, 1, hh.zb+S*0.015, S*0.018, S*hh.h*0.55, 2, b.A >= 2)
		b.Gable(x0, y0, x1, y1, hh.zb+S*hh.h, S*0.09, S*0.025, i != 3)
	}
	b.Tower(S*0.64, S*0.36, z2+S*0.13, S*0.03, S*0.16, 1)
	b.Tower(S*0.82, S*0.36, z1, S*0.035, S*0.3, 1)
	pc := v3(S*0.5, S*0.74, z1)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		b.Column(pc.X+math.Cos(a)*S*0.05, pc.Y+math.Sin(a)*S*0.05, z1, z1+S*0.08, 0.012)
	}
	b.Spire(pc.X, pc.Y, z1+S*0.08, S*0.06, S*0.1, 12)
	for i, q := range [][3]float64{{0.08, 0.86, 0.22}, {0.92, 0.84, 0.2}, {0.9, 0.5, 0.24}, {0.1, 0.5, 0.2}} {
		b.Tree(S*q[0], S*q[1], z, S*q[2], i%2 == 0)
	}
	b.Steps(S*0.5, S*0.86, S*0.12, z, z1, 3, 1)
	if b.A >= 1 {
		b.Banner(S*0.38, S*0.88, z, S*0.14)
		b.Banner(S*0.62, S*0.88, z, S*0.14)
	}
}

func flgDeeppeak(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.06)
	m.SetMat(MatRock)
	flgMountain(b, S*0.5, S*0.34, z, S*0.28, S*0.42, S*0.78)
	flgMountain(b, S*0.22, S*0.22, z, S*0.15, S*0.17, S*0.5)
	flgMountain(b, S*0.78, S*0.24, z, S*0.15, S*0.13, S*0.42)
	fr := Frame{v3(S*0.5, S*0.62, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.SetMat(MatCut)
	m.Extrude(fr, [][2]float64{{-S * 0.36, 0}, {S * 0.36, 0}, {S * 0.36, S * 0.36}, {S * 0.22, S * 0.5}, {-S * 0.22, S * 0.5}, {-S * 0.36, S * 0.36}}, -0.3, 0.02, 0.02, st.Wall, st.Wall2)
	for i := 0; i < 3; i++ {
		k := 1 - 0.15*float64(i)
		m.SetMat(MatCut)
		m.Extrude(fr.At(0, 0.02+float64(i)*0.03, 0), [][2]float64{{-S * 0.12 * k, 0}, {S * 0.12 * k, 0}, {S * 0.12 * k, S * 0.24 * k}, {S * 0.06 * k, S * 0.3 * k}, {-S * 0.06 * k, S * 0.3 * k}, {-S * 0.12 * k, S * 0.24 * k}}, 0, 0.03, 0.006, ternRGB(i == 1, st.Gold.Scale(0.8), st.Trim), st.Wall2)
	}
	b.Door(fr.At(0, 0.11, 0), S*0.13, S*0.2)
	for j := 0; j < 3; j++ {
		m.SetMat(MatMetal)
		m.Groove(fr.P(-S*0.3, 0.021, S*(0.34+0.03*float64(j))), fr.P(S*0.3, 0.021, S*(0.34+0.03*float64(j))), fr.Y, 0.018, ternRGB(j == 1, st.Gold, st.Trim))
	}
	flgRuneAt(m, fr.At(0, 0.022, S*0.42), S*0.06, st.Gold)
	for _, x := range []float64{S * 0.27, S * 0.73} {
		L := flgLookOf("dwarf_royal", &SFCtx{PC: b.PC})
		L.B.Pose = flgPCarry
		L.Shield = 0
		b.Statue(L, v3(x, S*0.66, z), S*0.62, math.Pi/2, st.Wall2)
		m.SetMat(MatCut)
		flgAxe(m, v3(x+S*0.03*ternF(x < S/2, 1, -1), S*0.72, z+S*0.05), v3(0, 0, 1), S*0.5, 0.0, S*0.6, 1, st.Wall2, st.Wall2.Scale(0.9), st.Gold)
	}
	z1 := b.Plinth(S*0.34, S*0.66, S*0.66, S*0.96, z, S*0.03)
	_ = z1
	for _, x := range []float64{S * 0.38, S * 0.62} {
		b.Brazier(x, S*0.92, z1, 0.14)
	}
	if b.A >= 1 {
		b.Banner(S*0.1, S*0.9, z, S*0.16)
		b.Banner(S*0.9, S*0.9, z, S*0.16)
	}
}

func flgAmonSul(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.06)
	cx, cy := S*0.5, S*0.46
	m.SetMat(MatGround)
	grass := hexc(0x6a7a4a)
	m.LoftF(b.W.At(cx, cy, z).Pitch(math.Pi/2), []float64{0, S * 0.12, S * 0.24, S * 0.3}, [][][2]float64{flgIrr(S*0.42, S*0.41, 12, 1, 0.08), flgIrr(S*0.36, S*0.34, 12, 2, 0.1), flgIrr(S*0.28, S*0.26, 12, 3, 0.08), flgIrr(S*0.24, S*0.23, 12, 4, 0.05)}, grass, true)
	hz := z + S*0.3
	m.SetMat(MatRock)
	for i := 0; i < 5; i++ {
		a := float64(i)/5*2*math.Pi + 0.4
		p := v3(cx+math.Cos(a)*S*0.36, cy+math.Sin(a)*S*0.34, z+S*0.06)
		m.LoftF(b.W.At(p.X, p.Y, p.Z).Pitch(math.Pi/2), []float64{0, S * 0.06, S * 0.09}, [][][2]float64{flgIrr(S*0.06, S*0.05, 6, float64(i), 0.2), flgIrr(S*0.05, S*0.04, 6, float64(i)+1, 0.2), flgIrr(S*0.015, S*0.015, 6, 2, 0.1)}, hexc(0x8a8a80), true)
	}
	b.arcWall(cx, cy, hz, S*0.22, S*0.06, 0, 2*math.Pi, 14, true)
	tz := b.Tower(cx, cy, hz, S*0.1, S*0.36+S*0.04*b.A, -1)
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(S*0.12, 12, 0), tz, tz+S*0.02, 0.01, st.Trim, st.Wall2)
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		b.Column(cx+math.Cos(a)*S*0.1, cy+math.Sin(a)*S*0.1, tz+S*0.02, tz+S*0.1, 0.02)
	}
	m.SetMat(st.RoofM)
	m.Lathe(cx, cy, tz+S*0.1, S*0.1, [][2]float64{{0, S * 0.125}, {0.4, S * 0.1}, {0.8, S * 0.05}, {1, 0.005}}, 12, st.Roof, true)
	m.SetMat(MatCrystal)
	m.Sphere(cx, cy, tz+S*0.06, S*0.03, 8, hexc(0x30384a))
	m.GlowDot(hexc(0xa8c8e8), v3(cx, cy, tz+S*0.06), S*0.02)
	m.SetMat(MatCut)
	for i := 0; i < 8; i++ {
		zz := z + float64(i)*S*0.0375
		y := cy + S*0.46 - float64(i)*S*0.03
		m.ExtrudeZ(b.W, flgRect(cx-S*0.05, y-S*0.03, cx+S*0.05, y), zz, zz+S*0.0375, 0.006, st.Wall.Scale(0.9), st.Wall)
	}
	b.Banner(cx+S*0.12, cy+S*0.1, hz, S*0.16)
	if b.A >= 1 {
		b.Banner(cx-S*0.12, cy+S*0.1, hz, S*0.16)
	}
}

func flgWallMesh(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	if mask == 0 {
		mask = 5
	}
	b := &flgBB{m: m, st: flgStyle(flgFacStyle(f), pc), S: 1, A: float64(sfWallAge), PC: pc, W: WorldFrame()}
	st := b.st
	h := 0.78
	if fort {
		h = 1.02
	}
	h *= pltrWallH()
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		ax, ay := float64(dirs8[d][0])*0.5, float64(dirs8[d][1])*0.5
		a := v3(0.5, 0.5, 0)
		c := v3(0.5+ax, 0.5+ay, 0)
		dd := c.Sub(a)
		L := dd.Len()
		dir := dd.Mul(1 / L)
		side := v3(-dir.Y, dir.X, 0)
		mid := lerp3(a, c, 0.5)
		fr := Frame{mid, side, dir.Mul(-1), v3(0, 0, 1)}
		m.SetMat(st.WallM)
		var prof [][2]float64
		switch st.K {
		case flgSDwarf:
			prof = [][2]float64{{-0.2, 0}, {0.2, 0}, {0.13, h}, {-0.13, h}}
		case flgSElf:
			prof = [][2]float64{{-0.13, 0}, {0.13, 0}, {0.1, 0.1}, {0.1, h}, {-0.1, h}, {-0.1, 0.1}}
		default:
			prof = [][2]float64{{-0.17, 0}, {0.17, 0}, {0.14, 0.15}, {0.13, h}, {-0.13, h}, {-0.14, 0.15}}
		}
		m.Extrude(fr, prof, -L/2, L/2, 0.008, st.Wall, st.Wall2)
		pltrWallSegDetail(b, a, c, h, fort)
		m.SetMat(MatCut)
		hw := 0.135
		for _, sd := range []float64{-1, 1} {
			n := side.Mul(sd)
			p0, p1 := a.Add(n.Mul(hw+0.002)), c.Add(n.Mul(hw+0.002))
			if st.K == flgSDwarf {
				p0, p1 = a.Add(n.Mul(0.155)), c.Add(n.Mul(0.155))
				m.SetMat(MatMetal)
				m.Groove(p0.Add(v3(0, 0, h*0.62)), p1.Add(v3(0, 0, h*0.62)), n, 0.03, st.Gold.Scale(0.8))
				m.SetMat(MatCut)
			}
			m.Groove(p0.Add(v3(0, 0, h*0.82)), p1.Add(v3(0, 0, h*0.82)), n, 0.025, st.Trim)
		}
		m.ExtrudeZ(Frame{mid, dir, side, v3(0, 0, 1)}, flgRect(-L/2, -0.15, L/2, 0.15), h, h+0.03, 0.006, st.Trim, st.Wall.Scale(0.85))
		b.Merlons(a.Add(side.Mul(0.12)).Add(v3(0, 0, h+0.03)), c.Add(side.Mul(0.12)).Add(v3(0, 0, h+0.03)), 0.06, 0.12)
		b.Merlons(a.Add(side.Mul(-0.12)).Add(v3(0, 0, h+0.03)), c.Add(side.Mul(-0.12)).Add(v3(0, 0, h+0.03)), 0.04, 0.07)
	}
	pltrWallPillarDetail(b, h)
	pltrGoodWallAge(b, h)
	m.SetMat(st.WallM)
	o := b.W.At(0.5, 0.5, 0)
	switch st.K {
	case flgSDwarf:
		b.loftPlan(b.shift(flgPoly(0.26, 8, math.Pi/8), 0.5, 0.5), b.shift(flgPoly(0.2, 8, math.Pi/8), 0.5, 0.5), 0, h+0.12, st.Wall, st.Wall2)
		m.SetMat(MatMetal)
		m.ExtrudeZ(o, flgPoly(0.22, 8, math.Pi/8), h*0.6, h*0.6+0.04, 0.006, st.Gold.Scale(0.8), st.Gold)
		b.Spire(0.5, 0.5, h+0.12, 0.19, 0.22, 4)
	case flgSElf:
		m.LoftF(o.Pitch(math.Pi/2), []float64{0, 0.1, h + 0.1}, [][][2]float64{flgPoly(0.22, 8, math.Pi/8), flgPoly(0.18, 8, math.Pi/8), flgPoly(0.16, 8, math.Pi/8)}, st.Wall, true)
		b.Spire(0.5, 0.5, h+0.1, 0.17, 0.4, 8)
	case flgSTrn:
		m.LoftF(o.Pitch(math.Pi/2), []float64{0, 0.12, h + 0.14}, [][][2]float64{flgPoly(0.25, 8, math.Pi/8), flgPoly(0.21, 8, math.Pi/8), flgPoly(0.2, 8, math.Pi/8)}, st.Wall, true)
		b.Spire(0.5, 0.5, h+0.14, 0.21, 0.3, 8)
	default:
		m.LoftF(o.Pitch(math.Pi/2), []float64{0, 0.12, h + 0.12}, [][][2]float64{flgPoly(0.25, 8, math.Pi/8), flgPoly(0.21, 8, math.Pi/8), flgPoly(0.2, 8, math.Pi/8)}, st.Wall, true)
		b.towerCrown(0.5, 0.5, h+0.12, 0.2)
	}
	return m
}

func flgGateMesh(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	b := &flgBB{m: m, st: flgStyle(flgFacStyle(f), pc), S: 1, A: float64(sfWallAge), PC: pc, W: WorldFrame()}
	st := b.st
	L := float64(gateLen(BGate))
	h := 1.1
	if fort {
		h = 1.35
	}
	h *= pltrWallH()
	for _, u := range []float64{0.5, L - 0.5} {
		switch st.K {
		case flgSDwarf:
			b.Block(u-0.42, 0.12, u+0.42, 0.88, 0, h)
			b.MerlonRect(u-0.4, 0.14, u+0.4, 0.86, h, 0.06, 0.12)
			b.Brazier(u, 0.5, h, 0.08)
		case flgSElf:
			b.Tower(u, 0.5, 0, 0.3, h+0.1, 1)
		default:
			b.Tower(u, 0.5, 0, 0.36, h+0.12, ternInt(st.K == flgSTrn, 1, 2))
		}
	}
	m.SetMat(st.WallM)
	x0, x1 := 0.85, L-0.85
	gh := h * 0.72
	m.Extrude(Frame{v3(0, 0.5, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{x0, gh}, {x1, gh}, {x1, h}, {x0, h}}, -0.3, 0.3, 0.01, st.Wall, st.Wall2)
	cx := L / 2
	w := x1 - x0
	for _, sd := range []float64{-1, 1} {
		fr := Frame{v3(cx, 0.5+sd*0.3, 0), v3(sd, 0, 0), v3(0, sd, 0), v3(0, 0, 1)}
		m.SetMat(MatCut)
		kind := b.winKind()
		if st.K == flgSHrs {
			kind = 3
		}
		m.Extrude(fr, flgOpenProf(kind, w+0.06, gh+0.04), -0.01, 0.02, 0.005, st.Trim, st.Trim)
		if sd > 0 {
			b.Emblem(fr.At(0, 0.02, gh+(h-gh)*0.5), 0.2)
		}
	}
	dc := st.Wood
	if st.K == flgSDwarf {
		dc = hexc(0x4a4e52)
	}
	for _, sd := range []float64{-1, 1} {
		hinge := v3(cx+sd*w/2, 0.5, 0)
		dir := v3(-sd, 0, 0)
		if open {
			dir = v3(-sd*math.Cos(1.3), -math.Sin(1.3), 0)
		}
		fr := Frame{hinge.Add(dir.Mul(w / 4)), dir, v3(-dir.Y, dir.X, 0), v3(0, 0, 1)}
		m.SetMat(ternMat(st.K == flgSDwarf, MatMetal, MatPlank))
		m.BevelBox(fr.At(0, 0, gh*0.48), w/4, 0.04, gh*0.48, 0.008, dc, dc.Scale(1.1))
		m.SetMat(MatMetal)
		for _, zz := range []float64{gh * 0.2, gh * 0.55, gh * 0.85} {
			m.BevelBox(fr.At(0, 0, zz), w/4, 0.046, 0.02, 0.004, ternRGB(st.K == flgSDwarf, st.Gold, hexc(0x3a3836)), hexc(0x4a4846))
		}
	}
	b.Merlons(v3(x0, 0.22, h), v3(x1, 0.22, h), 0.06, 0.12)
	b.Merlons(v3(x0, 0.78, h), v3(x1, 0.78, h), 0.06, 0.12)
	if b.A >= 3 {
		b.Banner(0.5, 0.88, h+0.12, 0.5)
		b.Banner(L-0.5, 0.88, h+0.12, 0.5)
	}
	pltrGateDetail(b, L, h, gh, x0, x1)
	pltrGoodGateAge(b, L, h)
	if axis == 1 {
		m.Transform(func(p V3) V3 {
			return v3(p.Y, p.X, p.Z)
		})
	}
	return m
}

func flgMountain(b *flgBB, cx, cy, z, ry, rx, h float64) {
	m := b.m
	m.SetMat(MatRock)
	rock := hexc(0x6e6c68)
	seed := cx*3 + cy
	m.LoftF(b.W.At(cx, cy, z).Pitch(math.Pi/2), []float64{0, h * 0.18, h * 0.42, h * 0.66, h * 0.86, h}, [][][2]float64{flgIrr(ry, rx, 11, seed, 0.14), flgIrr(ry*0.9, rx*0.92, 11, seed+1, 0.2), flgIrr(ry*0.66, rx*0.7, 11, seed+2, 0.26), flgIrr(ry*0.44, rx*0.46, 11, seed+3, 0.3), flgIrr(ry*0.22, rx*0.26, 11, seed+4, 0.34), flgIrr(ry*0.06, rx*0.1, 11, seed+5, 0.3)}, rock, true)
	b.crags(cx, cy, z, ry*0.96, rx*0.96, h*0.7, 7, rock)
	m.SetMat(MatRock)
	m.LoftF(b.W.At(cx, cy, z+h*0.86).Pitch(math.Pi/2), []float64{0, h * 0.14 * 1.01}, [][][2]float64{flgIrr(ry*0.23, rx*0.27, 11, seed+4, 0.34), flgIrr(ry*0.065, rx*0.105, 11, seed+5, 0.3)}, hexc(0xd8d8d4), true)
}

const flgFigK = 0.86

type flgLook struct {
	B                        flgB
	Race                     int
	Mail                     RGB
	Skirt, SkirtFlare        float64
	SkirtCol, Hem            RGB
	SkirtMat                 Mat
	SkirtSplit               bool
	Cuir                     RGB
	Lames, ChestEmb          int
	EmbCol                   RGB
	Paul, PaulStyle          int
	PaulCol                  RGB
	PaulSz                   float64
	Vamb, Greave, Tasset     RGB
	Tabard                   RGB
	TabEmb                   int
	Belt                     RGB
	Cape, CapeW              float64
	CapeCol, Fur             RGB
	Hood                     int
	HoodCol                  RGB
	Helm                     int
	HelmCol, HelmTrim, Plume RGB
	Crest                    int
	Hair                     int
	HairCol                  RGB
	Beard                    int
	BeardL                   float64
	BeardCol, Ring           RGB
	Crown                    int
	CrownCol                 RGB
	Wpn                      int
	WpnL, WpnSz              float64
	Blade, Guard, Haft       RGB
	Shield                   int
	ShW, ShH                 float64
	ShFace, ShRim            RGB
	ShEmb                    int
	ShEmbCol                 RGB
	Quiver                   bool
	Ghost                    bool
	Extra                    func(m *Mesh, c *SFCtx, r *flgRig)
}

func flgEmblem(m *Mesh, f Frame, kind int, s float64, col RGB) {
	switch kind {
	case flgETree:
		flgTreeAt(m, f, s, col)
	case flgEStar:
		flgStarAt(m, f, s*0.5, col)
	case flgESun:
		flgSunAt(m, f, s*0.5, col)
	case flgEHorse:
		flgHorseAt(m, f, s*0.62, col)
	case flgELeaf:
		flgLeafAt(m, f, s*0.5, col, col.Scale(0.6))
	case flgERune:
		flgRuneAt(m, f, s*0.5, col)
	case flgESwan:
		flgSwanAt(m, f, s*0.6, col)
	}
}

func flgFigure(m *Mesh, c *SFCtx, L flgLook) *flgRig {
	b := L.B
	if b.H == 0 {
		b.H = flgFigK
	}
	switch L.Race {
	case 1:
		if b.Bulk == 0 {
			b.Bulk = 0.9
		}
		if b.Skin == (RGB{}) {
			b.Skin = flgSkinE
		}
	case 2:
		if b.Bulk == 0 {
			b.Bulk = 1.42
		}
		b.Legs, b.HeadK = 0.74, 1.22
		if b.Skin == (RGB{}) {
			b.Skin = flgSkinD
		}
	case 3:
		if b.Bulk == 0 {
			b.Bulk = 1.08
		}
		b.Legs, b.HeadK, b.Bare = 0.9, 1.22, true
	}
	if b.Skin == (RGB{}) {
		b.Skin = flgSkin
	}
	if L.Shield != 0 {
		b.Shield = true
	}
	if L.Mail != (RGB{}) && b.Sleeve == (RGB{}) {
		b.Sleeve = L.Mail
	}
	b.NoFace = L.Helm == 7
	covered := L.Helm != 0 || L.Hood == 1
	hd := DtHead{Race: []int{DtHumanR, DtElfR, DtDwarfR, DtHumanR}[L.Race], HairCol: L.HairCol, NoFace: b.NoFace, NoHair: covered, NoEars: covered}
	if !covered {
		hd.Hair = []int{0, 1, 2, 2, 3}[L.Hair]
	}
	if L.Race == 3 && L.Hair <= 1 {
		hd.Hair = 1
	}
	hd.Beard = []int{0, 1, 2, 3, 3}[L.Beard]
	if L.Beard != 0 && (L.Hair == 0 || covered) {
		hd.HairCol = L.BeardCol
	}
	if L.Race == 2 {
		hd.Nose = 0.85
	}
	b.Head = hd
	r := flgBody(m, c, b)
	t := r.H
	if L.Mail != (RGB{}) {
		flgMailShirt(m, r, 1.05, L.Mail)
	}
	if L.Skirt > 0 {
		mat := L.SkirtMat
		if mat == MatFlat {
			mat = MatCloth
		}
		flgSkirt(m, r, L.Skirt, ternF(L.Mail != (RGB{}), 1.06, 1.0), L.SkirtFlare, L.SkirtSplit, mat, L.SkirtCol, L.Hem)
	}
	if L.Tabard != (RGB{}) {
		tf := flgTabard(m, r, 0.02, 0.93, 0.085, 1.09, L.Tabard)
		if L.TabEmb != 0 {
			flgEmblem(m, tf, L.TabEmb, 0.15*t, L.EmbCol)
		}
	}
	if L.Cuir != (RGB{}) {
		cf := flgCuirass(m, r, 1.1, L.Lames, L.Cuir, L.Cuir.Scale(0.3))
		if L.ChestEmb != 0 {
			flgEmblem(m, cf, L.ChestEmb, 0.15*t, L.EmbCol)
		}
	}
	if L.Belt != (RGB{}) {
		flgBelt(m, r, ternF(L.Cuir != (RGB{}) || L.Mail != (RGB{}), 1.1, 1.03), L.Belt, flgGold)
	}
	if L.Tasset != (RGB{}) {
		flgTassets(m, r, 0.17, L.Tasset, L.Tasset.Scale(0.3))
	}
	if L.Paul > 0 {
		sz := L.PaulSz
		if sz == 0 {
			sz = 1
		}
		flgPauldrons(m, r, L.Paul, L.PaulStyle, sz, L.PaulCol, L.HelmTrim)
	}
	if L.Vamb != (RGB{}) {
		flgVambraces(m, r, L.Vamb, true)
	}
	if L.Greave != (RGB{}) {
		flgGreaves(m, r, L.Greave)
	}
	if L.Cape > 0 {
		w := L.CapeW
		if w == 0 {
			w = 0.44
		}
		flgCape(m, r, L.Cape, w, L.CapeCol, MatCloth)
		if L.Fur != (RGB{}) {
			dltgFurCollar(m, r, L.Fur)
		}
	}
	if covered {
		dltgHelmHair(m, r, L.Hair, L.HairCol)
	}
	switch L.Hood {
	case 1:
		flgHood(m, r, L.HoodCol, true)
	case 2:
		flgHood(m, r, L.HoodCol, false)
	}
	switch L.Helm {
	case 1:
		flgHelmTln(m, r, L.HelmCol, L.HelmTrim, false)
	case 2:
		flgHelmTln(m, r, L.HelmCol, L.HelmTrim, true)
	case 3:
		flgHelmHrs(m, r, L.HelmCol, L.HelmTrim, L.Plume)
	case 4:
		flgHelmElf(m, r, L.HelmCol, L.HelmTrim, false)
	case 5:
		flgHelmElf(m, r, L.HelmCol, L.HelmTrim, true)
	case 6:
		flgHelmDwarf(m, r, L.HelmCol, L.HelmTrim, false, L.Crest)
	case 7:
		flgHelmDwarf(m, r, L.HelmCol, L.HelmTrim, true, L.Crest)
	case 8:
		flgHelmTrn(m, r, L.HelmCol, L.HelmTrim, false)
	case 9:
		flgHelmTrn(m, r, L.HelmCol, L.HelmTrim, true)
	case 10:
		flgHelmDome(m, r, 0.02, [][2]float64{{0, 1.05}, {0.04, 0.98}, {0.09, 0.6}, {0.14, 0.12}}, 1, L.HelmCol)
		m.SetMat(MatFur)
		dtFurRing(m, r.HC.Add(v3(-0.006*t, 0, 0.03*t*r.HeadK)), v3(0, 0, 1), 0.074*t*r.HeadK, 16, 0.035*t, L.Plume)
		m.LatheAxis(r.HC.Add(v3(-0.006*t, 0, 0.012*t*r.HeadK)), v3(0, 0, 1), 0.03*t, [][2]float64{{0, 0.07 * t * r.HeadK}, {0.5, 0.078 * t * r.HeadK}, {1, 0.07 * t * r.HeadK}}, 12, L.Plume.Scale(0.85), false)
	case 11:
		m.SetMat(MatCloth)
		k := r.HeadK
		m.LatheAxis(r.HC.Add(v3(-0.01*t, 0, 0.02*t*k)), v3(-0.25, 0, 1).Norm(), 0.2*t*k, [][2]float64{{0, 0.082 * t * k}, {0.3, 0.07 * t * k}, {0.7, 0.03 * t * k}, {1, 0.008 * t}}, 7, L.HelmCol, true)
	}
	if L.Crown > 0 {
		flgCrown(m, r, 0.035, 0.05, L.Crown, L.CrownCol)
	}
	blade, guard, haft := L.Blade, L.Guard, L.Haft
	if blade == (RGB{}) {
		blade = flgSteel
	}
	if guard == (RGB{}) {
		guard = flgIron
	}
	if haft == (RGB{}) {
		haft = flgWood
	}
	wl, ws := L.WpnL, L.WpnSz
	if ws == 0 {
		ws = 1
	}
	D := r.WeaponD
	two := r.HandL.Sub(r.HandR).Norm()
	switch L.Wpn {
	case flgWSword:
		flgSword(m, r.HandR, D, ternF(wl > 0, wl, 0.58), 0.048*ws, 0, blade, guard, flgLeathD)
	case flgWElfSword:
		flgSword(m, r.HandR, D, ternF(wl > 0, wl, 0.62), 0.04*ws, 1, blade, guard, flgLeath)
	case flgWGreatSword:
		flgSword(m, r.HandR, D, ternF(wl > 0, wl, 0.82), 0.056*ws, 3, blade, guard, flgLeathD)
	case flgWAxe:
		flgAxe(m, r.HandR, D, ternF(wl > 0, wl, 0.4), 0.1, ws, 0, blade, haft, guard)
	case flgWAxe2:
		flgAxe(m, r.HandR, two.Add(D.Mul(0.6)).Norm(), ternF(wl > 0, wl, 0.62), 0.16, ws, 1, blade, haft, guard)
	case flgWHammer:
		flgAxe(m, r.HandR, two.Add(D.Mul(0.6)).Norm(), ternF(wl > 0, wl, 0.6), 0.16, ws, 2, blade, haft, guard)
	case flgWMattock:
		flgAxe(m, r.HandR, two.Add(D.Mul(0.6)).Norm(), ternF(wl > 0, wl, 0.6), 0.16, ws, 3, blade, haft, guard)
	case flgWPick:
		flgAxe(m, r.HandR, D, 0.42, 0.12, ws, 3, blade, haft, guard)
	case flgWTool:
		flgAxe(m, r.HandR, D, 0.3, 0.08, ws*0.55, 2, blade, haft, guard)
	case flgWHandAxe:
		flgAxe(m, r.HandR, D, 0.2, 0.05, ws*0.72, 4, blade, haft, guard)
		flgAxe(m, r.HandL, v3(0.3, 0, 0.95), 0.2, 0.05, ws*0.72, 4, blade, haft, guard)
	case flgWSpear, flgWSpearW:
		ll := ternF(wl > 0, wl, 1.55)
		a := r.HandR.Sub(D.Mul(0.6 * t))
		flgSpear(m, a, a.Add(D.Mul(ll)), ternI(L.Wpn == flgWSpearW, 1, 0), 0.22, haft, blade, guard)
	case flgWPike, flgWElfPike:
		ll := ternF(wl > 0, wl, 1.7)
		a := r.HandR.Sub(D.Mul(0.42 * t))
		flgSpear(m, a, a.Add(D.Mul(ll)), ternI(L.Wpn == flgWElfPike, 2, 0), ternF(L.Wpn == flgWElfPike, 0.36, 0.24), haft, blade, guard)
	case flgWBow, flgWElfBow:
		ll := ternF(wl > 0, wl, 0.92)
		g := r.HandL.Add(v3(0.02*t, 0, 0))
		flgBow(m, g, v3(0, 0.22, 1), v3(1, 0, 0), ll, L.Wpn == flgWElfBow, haft, guard, r.HandR.Add(v3(0.02*t, 0.01*t, 0)), true)
	case flgWStaff:
		flgStaff(m, r.HandR, D, 0.66*t, ternF(wl > 0, wl, 0.5), 0.03, haft)
	case flgWBanner:
		a := v3(r.HandR.X, r.HandR.Y, 0.01)
		bf := flgBanner(m, a, 1.72*t, 0.3, 0.62, 0.12+0.1*c.Walk, haft, L.CapeCol, guard)
		flgEmblem(m, bf, L.ShEmb, 0.34, L.ShEmbCol)
		bf2 := Frame{bf.O.Add(v3(0, -0.004, 0)), bf.X.Mul(-1), bf.Y.Mul(-1), bf.Z}
		flgEmblem(m, bf2, L.ShEmb, 0.34, L.ShEmbCol)
	case flgWStone:
		m.SetMat(MatRock)
		m.LatheAxis(r.HandR.Add(v3(0.02, 0, -0.01)), v3(0.3, 0.2, 1).Norm(), 0.07, [][2]float64{{0, 0.012}, {0.4, 0.04}, {0.75, 0.034}, {1, 0.01}}, 6, hexc(0x8e8c80), true)
	case flgWDualAxe:
		flgAxe(m, r.HandR, D, 0.36, 0.1, ws, 0, blade, haft, guard)
		flgAxe(m, r.HandL, v3(0.5, 0.1, 0.85), 0.36, 0.1, ws, 0, blade, haft, guard)
	case flgWDualKnif:
		flgSword(m, r.HandR, D, 0.34, 0.036, 1, blade, guard, flgLeath)
		flgSword(m, r.HandL, v3(0.6, 0.1, 0.8), 0.34, 0.036, 1, blade, guard, flgLeath)
	}
	if L.Shield != 0 {
		sf := flgShieldFrame(r)
		kind := []int{0, 0, 1, 2, 3, 4, 5}[L.Shield]
		w, h := L.ShW, L.ShH
		if w == 0 {
			w, h = 0.34, 0.6
		}
		mat := MatPaint
		ff := flgShield(m, sf.At(0, 0, ternF(kind == 1 || kind == 5, 0, -0.04)), flgOutline(kind, w, h), 0.014, L.ShFace, L.ShRim, mat)
		if kind == 1 || kind == 5 || kind == 3 {
			flgBoss(m, ff, w*0.13, L.ShRim)
		}
		if L.ShEmb != 0 {
			flgEmblem(m, ff.At(0, 0.001, ternF(kind == 0 || kind == 4, 0.05, 0)), L.ShEmb, w*ternF(kind == 1 || kind == 5, 0.78, 0.9), L.ShEmbCol)
		}
	}
	if L.Quiver {
		flgQuiver(m, r, flgLeath, flgBronze, hexc(0xd8d0b8))
	}
	if L.Extra != nil {
		L.Extra(m, c, r)
	}
	if L.Ghost {
		for _, p := range m.Parts {
			for i := range p.F {
				g := p.F[i].C.R*0.3 + p.F[i].C.G*0.5 + p.F[i].C.B*0.2
				p.F[i].C = RGB{g * 0.55, g*1.05 + 0.08, g*0.8 + 0.05}
			}
		}
		for _, d := range []float64{-1, 1} {
			m.GlowDot(hexc(0xc8ffd8), r.D.HeadF.P(1.2*r.D.HeadR, d*0.4*r.D.HeadR, 0.12*r.D.HeadR), 0.014*t)
		}
	}
	return r
}

func flgTeam(c *SFCtx, base RGB, k float64) RGB {
	return base.Mix(c.PC, k)
}

func flgLookOf(shape string, c *SFCtx) flgLook {
	fac := 0
	if c.F != nil {
		switch c.F.Key {
		case "fwc_aurelian":
			fac = 1
		case "fwc_veinguard":
			fac = 2
		case "fwc_transylvania":
			fac = 3
		}
	}
	pc := c.PC
	black := hexc(0x2a2c32)
	tcD := flgTeam(c, black, 0.72)
	gSteel := hexc(0xb8c0c6)
	gold := hexc(0xd6b860)
	dSteel := hexc(0x7c858c)
	aSteel := hexc(0x98a2a8)
	green := hexc(0x4a5a40)
	brown := hexc(0x6a5038)
	switch shape {
	case "tln_sword":
		return flgLook{B: flgB{Pose: flgPSword, Top: black, Pants: black, Boot: flgLeathD, Glove: flgLeathD}, Mail: flgMail, Skirt: 0.2, SkirtCol: tcD, SkirtFlare: 0.2, Hem: flgWhite, Cuir: gSteel, Lames: 2, ChestEmb: flgETree, EmbCol: flgWhite, Paul: 3, PaulCol: gSteel, Vamb: gSteel, Greave: gSteel, Tasset: gSteel.Scale(0.94), Belt: flgLeathD, Helm: 1, HelmCol: gSteel, HelmTrim: hexc(0xd8dce0), Wpn: flgWSword, Shield: 1, ShW: 0.36, ShH: 0.66, ShFace: tcD, ShRim: gSteel, ShEmb: flgETree, ShEmbCol: flgWhite}
	case "tower_pike":
		return flgLook{B: flgB{Pose: flgPStaff, Top: black, Pants: black, Glove: flgLeathD}, Mail: flgMail, Skirt: 0.26, SkirtCol: black, SkirtFlare: 0.2, Hem: hexc(0xc8ccd0), Cuir: hexc(0xc6ccd2), Lames: 3, ChestEmb: flgETree, EmbCol: flgWhite, Paul: 3, PaulCol: hexc(0xc6ccd2), PaulSz: 1.1, Vamb: hexc(0xc6ccd2), Greave: hexc(0xc6ccd2), Tasset: hexc(0xb8bec4), Belt: flgLeathD, Cape: 0.16, CapeCol: tcD, CapeW: 0.46, Helm: 2, HelmCol: hexc(0xc6ccd2), HelmTrim: flgWhite, Wpn: flgWSpearW, WpnL: 1.7, Shield: 1, ShW: 0.4, ShH: 0.76, ShFace: black, ShRim: hexc(0xc6ccd2), ShEmb: flgETree, ShEmbCol: flgWhite}
	case "hrs_pike":
		return flgLook{B: flgB{Pose: flgPStaff, Top: hexc(0x7a4a3a), Pants: hexc(0x5a4a3a), Boot: flgLeath}, Mail: hexc(0x8e9088), Skirt: 0.22, SkirtCol: hexc(0x8e9088), SkirtMat: MatGrate, SkirtFlare: 0.2, Cuir: hexc(0x74523a), Lames: 1, ChestEmb: flgESun, EmbCol: flgBronze, Paul: 2, PaulCol: hexc(0x6a4a34), Vamb: flgLeath, Greave: flgLeath, Belt: flgLeathD, Cape: 0.3, CapeCol: flgTeam(c, green, 0.55), Helm: 3, HelmCol: hexc(0xa8a48e), HelmTrim: flgBronze, Plume: hexc(0xd8ccae), Hair: 2, HairCol: hexc(0xc8a868), Wpn: flgWSpear, WpnL: 1.6, Shield: 2, ShW: 0.46, ShFace: flgTeam(c, green, 0.6), ShRim: flgBronze, ShEmb: flgESun, ShEmbCol: hexc(0xe0c070)}
	case "tln_bow":
		return flgLook{B: flgB{Pose: flgPBow, Top: black, Pants: black, Glove: flgLeathD}, Mail: flgMail, Skirt: 0.24, SkirtCol: tcD, SkirtFlare: 0.22, Hem: flgWhite, Tabard: black, TabEmb: flgETree, EmbCol: flgWhite, Belt: flgLeathD, Vamb: flgLeathD, Paul: 1, PaulCol: gSteel, Helm: 1, HelmCol: gSteel, HelmTrim: hexc(0xd8dce0), Wpn: flgWBow, Quiver: true}
	case "ranger":
		cl := flgTeam(c, hexc(0x46553c), 0.3)
		return flgLook{B: flgB{Pose: flgPBow, Top: hexc(0x5a4a36), Pants: hexc(0x4a4638), Boot: flgLeath, Glove: flgLeath}, Skirt: 0.2, SkirtCol: hexc(0x4e4a36), SkirtFlare: 0.2, Cuir: hexc(0x5c452f), Lames: 1, ChestEmb: flgETree, EmbCol: hexc(0x9a8a6a), Belt: flgLeathD, Vamb: flgLeathD, Cape: 0.3, CapeCol: cl, Hood: 1, HoodCol: cl, Wpn: flgWBow, Quiver: true}
	case "wayfarer":
		cl := flgTeam(c, hexc(0x4a5250), 0.28)
		return flgLook{B: flgB{Pose: flgPBow, Top: hexc(0x3e3c38), Pants: hexc(0x3a3832), Boot: flgLeathD, Glove: flgLeathD}, Skirt: 0.3, SkirtCol: hexc(0x44423c), SkirtFlare: 0.25, SkirtSplit: true, Belt: flgLeathD, Vamb: flgLeathD, Cape: 0.2, CapeCol: cl, Hood: 1, HoodCol: cl, Beard: 1, BeardCol: hexc(0x3a3028), Wpn: flgWBow, WpnL: 1.0, Quiver: true, Extra: func(m *Mesh, c *SFCtx, r *flgRig) {
			flgStarAt(m, Frame{r.Front(0.93, 0.05, 0.03, 1.1, 0.01), r.TF.Y.Mul(-1), r.TF.Z, r.TF.X}, 0.022*r.H, hexc(0xe0e4e8))
		}}
	case "hroa":
		return flgLook{B: flgB{Pose: flgPTwo, Close: true, Top: hexc(0x4a2e2a), Pants: hexc(0x34302c), Boot: flgLeathD, Sleeve: hexc(0x3a3632)}, Skirt: 0.34, SkirtCol: hexc(0x3c3430), SkirtFlare: 0.3, SkirtSplit: true, Cuir: hexc(0x4e3a2c), Lames: 1, ChestEmb: flgETree, EmbCol: hexc(0xb8b4a8), Belt: flgLeathD, Vamb: hexc(0x4a3a2c), Cape: 0.2, CapeCol: flgTeam(c, hexc(0x404840), 0.4), Hood: 2, HoodCol: flgTeam(c, hexc(0x404840), 0.4), Hair: 2, HairCol: hexc(0x2e2a26), Beard: 1, BeardCol: hexc(0x2e2a26), Wpn: flgWGreatSword, WpnL: 0.86, Blade: hexc(0xd0d8de), Guard: hexc(0xb0a070)}
	case "hrob":
		exu := hexc(0xe6e4d8)
		return flgLook{B: flgB{Pose: flgPStaff, Top: exu, Pants: exu.Scale(0.9), Boot: hexc(0x8a8474), Sleeve: exu}, Skirt: 0.5, SkirtCol: exu, SkirtFlare: 0.34, Hem: flgTeam(c, hexc(0xc8c4b4), 0.6), Belt: hexc(0xb0aa98), Cape: 0.08, CapeCol: exu.Scale(0.96), CapeW: 0.5, Hair: 3, HairCol: hexc(0xe8e6e0), Beard: 2, BeardL: 0.24, BeardCol: hexc(0xe8e6e0), Wpn: flgWStaff, WpnL: 0.62, Haft: hexc(0xe0dccc), Extra: func(m *Mesh, c *SFCtx, r *flgRig) {
			t := r.H
			top := r.HandR.Add(r.WeaponD.Mul(0.62))
			for i := 0; i < 4; i++ {
				a := float64(i) * math.Pi / 2
				o := v3(math.Cos(a)*0.035, math.Sin(a)*0.035, 0)
				xpcSpike(m, top.Add(o.Mul(0.3)), top.Add(o).Add(v3(0, 0, 0.09)), 0.012, hexc(0xe0dccc))
			}
			m.GlowDot(hexc(0xfff8d8), top.Add(v3(0, 0, 0.05)), 0.03+0.03*c.Atk)
			flgSword(m, r.HandL, v3(0.5, 0.15, -0.85).Norm(), 0.6*t, 0.046, 0, hexc(0xd0d8e0), hexc(0x9aa4b0), flgLeathD)
		}}
	case "stewardson":
		return flgLook{B: flgB{Pose: flgPSword, Top: hexc(0x6e2e2e), Pants: hexc(0x3a3430), Boot: flgLeathD, Bulk: 1.06}, Mail: flgMail, Skirt: 0.3, SkirtCol: hexc(0x702e30), SkirtFlare: 0.26, Hem: flgGold, Tabard: hexc(0x702e30), TabEmb: flgETree, EmbCol: flgGold, Belt: flgLeathD, Vamb: hexc(0x4e3a2a), Cape: 0.2, CapeCol: flgTeam(c, hexc(0x34363a), 0.45), Fur: hexc(0x6a5a48), Hair: 2, HairCol: hexc(0x9a7a50), Beard: 1, BeardCol: hexc(0x8a6a44), Wpn: flgWSword, WpnL: 0.66, Guard: flgGold, Shield: 2, ShW: 0.48, ShFace: hexc(0x3a3632), ShRim: flgIron, Extra: func(m *Mesh, c *SFCtx, r *flgRig) {
			t := r.H
			p := r.Pelvis.Add(v3(-0.04*t, -0.13*r.B*t, 0.02*t))
			path := Spline([]V3{p, p.Add(v3(-0.05*t, -0.02*t, -0.05*t)), p.Add(v3(-0.07*t, -0.01*t, -0.13*t)), p.Add(v3(-0.03*t, 0, -0.2*t))}, 3)
			m.SetMat(MatCeramic)
			m.SweepF(path, v3(0, -1, 0), func(i int, u float64) [][2]float64 {
				return secOctC(0.022*t+0.03*t*u, 0.022*t+0.03*t*u, 0.008*t)
			}, hexc(0xe0d8c0), true)
		}}
	case "rangerlord":
		cl := flgTeam(c, hexc(0x46553c), 0.35)
		return flgLook{B: flgB{Pose: flgPBow, Top: hexc(0x5a4a36), Pants: hexc(0x44403a), Boot: flgLeath, Glove: flgLeath}, Skirt: 0.24, SkirtCol: hexc(0x4e4a36), SkirtFlare: 0.2, Cuir: hexc(0x60482f), Lames: 2, ChestEmb: flgETree, EmbCol: hexc(0xd8d4c4), Paul: 2, PaulCol: hexc(0x5a442e), Belt: flgLeathD, Vamb: flgLeathD, Greave: flgLeathD, Cape: 0.22, CapeCol: cl, Hood: 2, HoodCol: cl, Hair: 2, HairCol: hexc(0xa87848), Beard: 1, BeardCol: hexc(0x94683c), Wpn: flgWBow, WpnL: 1.0, Quiver: true}
	case "shieldmaid":
		return flgLook{B: flgB{Pose: flgPSword, Female: true, Top: hexc(0xd8d4c4), Pants: hexc(0x8a8474), Boot: flgLeath}, Mail: hexc(0x8e9088), Skirt: 0.42, SkirtCol: hexc(0xdcd8c8), SkirtFlare: 0.34, Hem: flgTeam(c, green, 0.6), Cuir: hexc(0x74523a), Lames: 1, ChestEmb: flgEHorse, EmbCol: flgGold, Belt: flgLeathD, Vamb: flgLeath, Paul: 2, PaulCol: hexc(0x6a4a34), Hair: 3, HairCol: hexc(0xdcc88c), Wpn: flgWSword, Guard: flgBronze, Shield: 2, ShW: 0.44, ShFace: flgTeam(c, green, 0.6), ShRim: flgBronze, ShEmb: flgEHorse, ShEmbCol: flgWhite}
	case "ghost":
		return flgLook{B: flgB{Pose: flgPSword, Top: hexc(0x5a5a56), Pants: hexc(0x4a4a48), Skin: hexc(0x9aa49a)}, Mail: hexc(0x7a807c), Skirt: 0.3, SkirtCol: hexc(0x5c5e58), SkirtFlare: 0.3, SkirtSplit: true, Paul: 2, PaulCol: hexc(0x7a807c), Cape: 0.14, CapeCol: hexc(0x4e524c), Helm: 3, HelmCol: hexc(0x7a807c), HelmTrim: hexc(0x8a9088), Crown: 6, CrownCol: hexc(0x9aa49a), Wpn: flgWSword, WpnL: 0.66, Ghost: true}
	case "halfling", "halfling_bow":
		l := flgLook{Race: 3, B: flgB{Pose: flgPThrow, Top: hexc(0xc8a850), Pants: hexc(0x6a5038), Sleeve: hexc(0xe0dccc)}, Skirt: 0.1, SkirtCol: flgTeam(c, hexc(0x4a6a3c), 0.5), SkirtFlare: 0.15, SkirtSplit: true, Belt: flgLeath, Hair: 1, HairCol: hexc(0x7a5430), Wpn: flgWStone}
		if shape == "halfling_bow" {
			l.B.Pose, l.Wpn, l.WpnL, l.Quiver = flgPBow, flgWBow, 0.7, true
			l.Cape, l.CapeCol = 0.3, flgTeam(c, green, 0.4)
		}
		return l
	case "worker", "dwarf_worker":
		if fac == 2 || shape == "dwarf_worker" {
			return flgLook{Race: 2, B: flgB{Pose: flgPSword, Top: hexc(0x6a5a48), Pants: hexc(0x4a4038), Boot: flgLeathD, Glove: flgLeath}, Skirt: 0.24, SkirtCol: hexc(0x5c432e), SkirtFlare: 0.2, SkirtSplit: true, Belt: flgLeathD, Helm: 11, HelmCol: flgTeam(c, hexc(0x4c5a68), 0.65), Beard: 3, BeardL: 0.2, BeardCol: hexc(0x8a5a38), Ring: flgBronze, Wpn: flgWPick, Blade: flgIron}
		}
		l := flgLook{B: flgB{Pose: flgPSword, Top: hexc(0x9a8464), Pants: hexc(0x5c4a38), Boot: flgLeath}, Skirt: 0.22, SkirtCol: hexc(0x7a6248), SkirtFlare: 0.2, Tabard: hexc(0x5c432e), Belt: flgLeathD, Hair: 1, HairCol: hexc(0x5a4430), Wpn: flgWTool, Blade: flgIron, Extra: func(m *Mesh, c *SFCtx, r *flgRig) {
			t := r.H
			p := r.Back(0.62, 0, 0.05, 1.05, 0.01)
			m.SetMat(MatCloth)
			m.LoftF(FrameAlong(p.Add(v3(0, 0, -0.14*t)), p.Add(v3(0, 0, 0.14*t)), v3(-1, 0, 0)), []float64{0, 0.08 * t, 0.22 * t, 0.28 * t}, [][][2]float64{secOctC(0.14*t, 0.08*t, 0.03*t), secOctC(0.18*t, 0.11*t, 0.04*t), secOctC(0.16*t, 0.1*t, 0.04*t), secOctC(0.06*t, 0.04*t, 0.015*t)}, hexc(0xa89468), true)
			m.SetMat(MatPlank)
			m.Tube(p.Add(v3(-0.03*t, 0.04*t, 0.1*t)), p.Add(v3(-0.05*t, 0.07*t, 0.36*t)), 0.012*t, 5, flgWood)
		}}
		l.Skirt, l.Hem = 0.22, flgTeam(c, hexc(0x7a6248), 0.7)
		if fac == 1 {
			l.Race, l.Hair, l.HairCol = 1, 3, hexc(0xd8c890)
			l.B.Top, l.SkirtCol, l.Tabard = hexc(0x8a9a80), hexc(0x7a8a70), hexc(0x66785c)
		}
		if fac == 3 {
			l.B.Top, l.SkirtCol = hexc(0x7a8478), hexc(0x66705f)
		}
		return l
	case "healer":
		exu := hexc(0xdcd8c8)
		l := flgLook{B: flgB{Pose: flgPStaff, Top: exu, Pants: exu.Scale(0.85), Sleeve: exu, Boot: flgLeath}, Skirt: 0.5, SkirtCol: exu, SkirtFlare: 0.3, Hem: flgTeam(c, hexc(0x8a94a0), 0.8), Belt: flgLeath, Cape: 0.5, CapeCol: flgTeam(c, hexc(0x8a94a0), 0.75), Hood: 1, HoodCol: flgTeam(c, hexc(0x8a94a0), 0.75), Wpn: flgWStaff, WpnL: 0.42, Haft: hexc(0xb0a080), Extra: func(m *Mesh, c *SFCtx, r *flgRig) {
			t := r.H
			top := r.HandR.Add(r.WeaponD.Mul(0.42))
			flgLeafAt(m, Frame{top.Add(v3(0, 0, 0.05)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.06, hexc(0x6a9a4a), hexc(0x3a6a2a))
			m.GlowDot(c.Glow, top.Add(v3(0.012, 0, 0.05)), 0.014+0.02*c.Atk)
			p := r.Pelvis.Add(v3(0.03*t, 0.13*r.B*t, 0.0))
			m.SetMat(MatCloth)
			m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z), 0.04*t, 0.03*t, 0.05*t, 0.012*t, flgLeath, flgLeath.Scale(1.2))
		}}
		if fac == 1 {
			l.Race, l.Hood, l.Hair, l.HairCol = 1, 2, 3, hexc(0x3a322a)
		}
		return l
	case "banner":
		l := flgLook{B: flgB{Pose: flgPStaff, Top: black, Pants: black}, Mail: flgMail, Skirt: 0.26, SkirtCol: tcD, SkirtFlare: 0.22, Hem: flgWhite, Cuir: gSteel, Lames: 2, ChestEmb: flgETree, EmbCol: flgWhite, Paul: 3, PaulCol: gSteel, Vamb: gSteel, Greave: gSteel, Belt: flgLeathD, Cape: 0.18, CapeCol: pc.Mix(black, 0.2), Hair: 2, HairCol: hexc(0x4a3a2c), Beard: 1, BeardCol: hexc(0x4a3a2c), Wpn: flgWBanner, ShEmb: flgETree, ShEmbCol: flgWhite, Guard: flgGold}
		switch fac {
		case 1:
			l.Race, l.Hair, l.HairCol, l.Beard = 1, 3, hexc(0xd8c890), 0
			l.Cuir, l.PaulCol, l.PaulStyle, l.Vamb, l.Greave, l.Mail = gold, gold, 1, gold, gold, hexc(0xa8a078)
			l.B.Top, l.B.Pants, l.SkirtCol, l.Hem = hexc(0x4a5a6a), hexc(0x3e4a56), flgTeam(c, hexc(0x4a5a6a), 0.6), gold
			l.ChestEmb, l.ShEmb, l.ShEmbCol, l.EmbCol = flgELeaf, flgELeaf, gold, hexc(0xf0e0a0)
			l.Crown, l.CrownCol = 5, hexc(0xd8dce0)
		case 2:
			l.Race, l.Hair, l.Beard, l.BeardL, l.BeardCol, l.Ring = 2, 0, 3, 0.22, hexc(0x8a5a38), flgGold
			l.Helm, l.HelmCol, l.HelmTrim, l.Crest = 6, dSteel, flgGold, 1
			l.Cuir, l.PaulCol, l.PaulStyle, l.Vamb, l.Greave = dSteel, dSteel, 2, dSteel, dSteel
			l.ChestEmb, l.ShEmb, l.ShEmbCol, l.EmbCol = flgERune, flgERune, flgGold, flgGold
			l.B.Top, l.B.Pants, l.SkirtCol, l.Hem = hexc(0x3e4650), hexc(0x34383e), flgTeam(c, hexc(0x3e4650), 0.65), flgGold
		case 3:
			l.Helm, l.HelmCol, l.HelmTrim = 8, aSteel, hexc(0xd0d8e0)
			l.Cuir, l.PaulCol, l.Vamb, l.Greave = aSteel, aSteel, aSteel, aSteel
			l.ChestEmb, l.ShEmb, l.ShEmbCol, l.EmbCol = flgEStar, flgEStar, flgWhite, flgWhite
			l.B.Top, l.B.Pants = hexc(0x3a4640), hexc(0x30382f)
		}
		return l
	case "woodqueen":
		exu := hexc(0xf0eee6)
		return flgLook{Race: 1, B: flgB{Pose: flgPStaff, Female: true, Top: exu, Pants: exu.Scale(0.9), Sleeve: exu, Boot: exu.Scale(0.8)}, Skirt: 0.52, SkirtCol: exu, SkirtFlare: 0.42, Hem: flgTeam(c, hexc(0xd8dce4), 0.7), Belt: hexc(0xc8ccd4), Cape: 0.04, CapeCol: exu.Scale(0.97), CapeW: 0.56, Hair: 3, HairCol: hexc(0xecd898), Crown: 5, CrownCol: hexc(0xe0e4ea), Extra: func(m *Mesh, c *SFCtx, r *flgRig) {
			t := r.H
			for _, a := range [][2]V3{{r.ElR, r.HandR}, {r.ElL, r.HandL}} {
				f := FrameAlong(a[0], a[1], v3(0, 0, 1))
				l := a[1].Sub(a[0]).Len()
				m.SetMat(MatCloth)
				m.LoftF(f, []float64{0, l * 0.5, l * 0.92}, [][][2]float64{secOctC(0.07*t, 0.07*t, 0.02*t), secOctC(0.1*t, 0.09*t, 0.025*t), secOctC(0.15*t, 0.1*t, 0.03*t)}, exu.Scale(0.98), false)
			}
			p := r.HandR.Add(v3(0.02*t, 0, 0.06*t))
			m.SetMat(MatCrystal)
			m.LatheAxis(p.Add(v3(0, 0, -0.035*t)), v3(0, 0, 1), 0.07*t, [][2]float64{{0, 0.006 * t}, {0.4, 0.022 * t}, {0.8, 0.012 * t}, {1, 0.004 * t}}, 6, hexc(0xe8f4ff), true)
			m.GlowDot(hexc(0xfffff0), p, 0.03*t+0.03*t*c.Atk)
		}}
	case "elf_sword":
		return flgLook{Race: 1, B: flgB{Pose: flgPSword, Top: hexc(0x46586a), Pants: hexc(0x3a4654), Boot: hexc(0x6a5a40)}, Mail: hexc(0xa8a078), Skirt: 0.34, SkirtCol: flgTeam(c, hexc(0x46586a), 0.55), SkirtFlare: 0.26, Hem: gold, Cuir: gold, Lames: 3, ChestEmb: flgELeaf, EmbCol: hexc(0xf0e2a8), Paul: 2, PaulStyle: 1, PaulCol: gold, Vamb: gold, Greave: gold, Belt: flgLeath, Cape: 0.2, CapeCol: flgTeam(c, hexc(0x5a6a78), 0.5), Helm: 4, HelmCol: gold, HelmTrim: hexc(0xf0e2a8), Hair: 3, HairCol: hexc(0xdcc890), Wpn: flgWElfSword, Blade: hexc(0xd8dee2), Guard: gold, Shield: 3, ShW: 0.3, ShH: 0.7, ShFace: gold.Scale(0.92), ShRim: hexc(0xf0e2a8), ShEmb: flgELeaf, ShEmbCol: hexc(0x4a6a52)}
	case "elf_bow":
		cl := flgTeam(c, hexc(0x6a7868), 0.4)
		return flgLook{Race: 1, B: flgB{Pose: flgPBow, Top: hexc(0x56645a), Pants: hexc(0x46503f), Boot: hexc(0x6a5a40), Glove: flgLeath}, Skirt: 0.32, SkirtCol: hexc(0x5a6a5c), SkirtFlare: 0.24, Hem: gold, Cuir: gold.Scale(0.95), Lames: 1, ChestEmb: flgELeaf, EmbCol: hexc(0xf0e2a8), Belt: flgLeath, Vamb: flgLeath, Cape: 0.22, CapeCol: cl, Hood: 2, HoodCol: cl, Hair: 3, HairCol: hexc(0xe0cc90), Wpn: flgWElfBow, WpnL: 1.0, Haft: hexc(0xc8ac70), Guard: gold, Quiver: true}
	case "elf_pike":
		return flgLook{Race: 1, B: flgB{Pose: flgPPike, Top: hexc(0x3a4a6a), Pants: hexc(0x30405a), Boot: hexc(0x6a5a40)}, Mail: hexc(0xa8a078), Skirt: 0.36, SkirtCol: flgTeam(c, hexc(0x3a4a6a), 0.6), SkirtFlare: 0.24, Hem: gold, Cuir: gold, Lames: 4, Paul: 3, PaulStyle: 1, PaulCol: gold, PaulSz: 1.05, Vamb: gold, Greave: gold, Tasset: gold.Scale(0.94), Belt: flgLeath, Cape: 0.16, CapeCol: flgTeam(c, hexc(0x3a4a7a), 0.6), Helm: 5, HelmCol: gold, HelmTrim: hexc(0xf0e2a8), Hair: 3, HairCol: hexc(0x3a322a), Wpn: flgWElfPike, WpnL: 1.75, Haft: hexc(0xc8b88a), Blade: hexc(0xdce2e6), Guard: gold}
	case "darkwood":
		cl := flgTeam(c, hexc(0x4a5a3c), 0.4)
		return flgLook{Race: 1, B: flgB{Pose: flgPBow, Top: hexc(0x5a6a44), Pants: hexc(0x4a4638), Boot: hexc(0x4e3e2c), Glove: flgLeath}, Skirt: 0.26, SkirtCol: hexc(0x566440), SkirtFlare: 0.22, SkirtSplit: true, Cuir: hexc(0x5c4a30), Lames: 2, ChestEmb: flgELeaf, EmbCol: hexc(0xb89a5a), Paul: 1, PaulStyle: 1, PaulCol: hexc(0x5c4a30), Belt: flgLeathD, Vamb: hexc(0x6a5234), Cape: 0.34, CapeCol: cl, Hood: 2, HoodCol: cl, Hair: 3, HairCol: hexc(0x8a5a34), Wpn: flgWElfBow, WpnL: 1.08, Haft: hexc(0x6a4a2c), Guard: flgBronze, Quiver: true}
	case "loreelves":
		return flgLook{Race: 1, B: flgB{Pose: flgPBow, Top: hexc(0x34447a), Pants: hexc(0x2c3a62), Boot: hexc(0x6a5a40), Bulk: 0.96}, Mail: hexc(0xb0a878), Skirt: 0.36, SkirtCol: flgTeam(c, hexc(0x34447a), 0.6), SkirtFlare: 0.24, Hem: hexc(0xf0e2a8), Cuir: hexc(0xe0c468), Lames: 4, ChestEmb: flgEStar, EmbCol: flgWhite, Paul: 3, PaulStyle: 1, PaulCol: hexc(0xe0c468), PaulSz: 1.1, Vamb: hexc(0xe0c468), Greave: hexc(0xe0c468), Tasset: hexc(0xd0b45c), Belt: flgLeath, Cape: 0.14, CapeCol: flgTeam(c, hexc(0x2e3e86), 0.6), CapeW: 0.48, Helm: 5, HelmCol: hexc(0xe0c468), HelmTrim: flgWhite, Hair: 3, HairCol: hexc(0x2e2824), Wpn: flgWElfBow, WpnL: 1.05, Haft: hexc(0xd8c890), Guard: gold, Quiver: true, Extra: func(m *Mesh, c *SFCtx, r *flgRig) {
			p := r.Pelvis.Add(v3(-0.02*r.H, 0.13*r.B*r.H, 0.04*r.H))
			flgSword(m, p, v3(-0.45, 0.05, -0.9), 0.5, 0.04, 1, hexc(0xd8dee2), gold, flgLeath)
		}}
	case "duskmaid":
		return flgLook{Race: 1, B: flgB{Pose: flgPSword, Female: true, Top: hexc(0x7a8a98), Pants: hexc(0x566270), Boot: hexc(0x4a4038), Sleeve: hexc(0x8494a2)}, Skirt: 0.46, SkirtCol: hexc(0x74848f), SkirtFlare: 0.36, Hem: hexc(0xd0d4dc), Belt: hexc(0xc0c4cc), Cape: 0.12, CapeCol: flgTeam(c, hexc(0x4a586c), 0.5), CapeW: 0.5, Hair: 3, HairCol: hexc(0x2a2420), Crown: 5, CrownCol: hexc(0xd8dce4), Wpn: flgWElfSword, WpnL: 0.66, Blade: hexc(0xdce2e8), Guard: gold}
	case "hroc":
		return flgLook{Race: 1, B: flgB{Pose: flgPSword, Top: hexc(0x74343a), Pants: hexc(0x4a2a30), Boot: hexc(0x4a4038), Bulk: 0.96}, Mail: hexc(0xb0a878), Skirt: 0.44, SkirtCol: hexc(0x7a3438), SkirtFlare: 0.3, Hem: gold, Cuir: gold, Lames: 3, ChestEmb: flgEStar, EmbCol: flgWhite, Paul: 3, PaulStyle: 1, PaulCol: gold, Vamb: gold, Greave: gold, Belt: hexc(0x6a5a40), Cape: 0.1, CapeCol: flgTeam(c, hexc(0x34406a), 0.5), CapeW: 0.5, Hair: 3, HairCol: hexc(0x2a2420), Crown: 5, CrownCol: hexc(0xe0e4ea), Wpn: flgWElfSword, WpnL: 0.7, Blade: hexc(0xdce2e8), Guard: gold}
	case "goldlord":
		wg := hexc(0xe8dcae)
		return flgLook{Race: 1, B: flgB{Pose: flgPSword, Top: hexc(0xe4e0d0), Pants: hexc(0xb8b4a4), Boot: hexc(0x8a7a58), Bulk: 0.96}, Mail: hexc(0xc8c4a8), Skirt: 0.38, SkirtCol: hexc(0xe6e2d2), SkirtFlare: 0.28, Hem: gold, Cuir: wg, Lames: 3, ChestEmb: flgESun, EmbCol: gold, Paul: 3, PaulStyle: 1, PaulCol: wg, Vamb: wg, Greave: wg, Tasset: wg.Scale(0.95), Belt: hexc(0x8a7a58), Cape: 0.1, CapeCol: flgTeam(c, hexc(0xe8e4d8), 0.4), CapeW: 0.5, Hair: 3, HairCol: hexc(0xecd480), Crown: 5, CrownCol: gold, Wpn: flgWSword, WpnL: 0.7, Blade: hexc(0xe0e6ea), Guard: gold}
	case "marchwarden":
		return flgLook{Race: 1, B: flgB{Pose: flgPBow, Top: hexc(0x46586a), Pants: hexc(0x3a4654), Boot: hexc(0x6a5a40)}, Mail: hexc(0xa8a078), Skirt: 0.36, SkirtCol: hexc(0x4a5a6a), SkirtFlare: 0.26, Hem: gold, Cuir: gold, Lames: 3, ChestEmb: flgELeaf, EmbCol: hexc(0xf0e2a8), Paul: 3, PaulStyle: 1, PaulCol: gold, Vamb: gold, Greave: gold, Belt: flgLeath, Cape: 0.12, CapeCol: flgTeam(c, hexc(0x8a2e2a), 0.4), CapeW: 0.48, Hair: 3, HairCol: hexc(0xe4d090), Wpn: flgWElfBow, WpnL: 1.05, Haft: hexc(0xc8ac70), Guard: gold, Quiver: true}
	case "hrod":
		return flgLook{Race: 1, B: flgB{Pose: flgPBow, Top: hexc(0x5a6a48), Pants: hexc(0x5a5a52), Boot: hexc(0x5a4630), Sleeve: hexc(0xa8aca0), Glove: flgLeath}, Skirt: 0.24, SkirtCol: hexc(0x566644), SkirtFlare: 0.22, SkirtSplit: true, Belt: flgLeathD, Vamb: hexc(0x6a5234), Cape: 0.42, CapeCol: flgTeam(c, hexc(0x6a746a), 0.4), Hair: 3, HairCol: hexc(0xecd898), Wpn: flgWElfBow, WpnL: 1.05, Haft: hexc(0xc8ac70), Guard: gold, Quiver: true, Extra: func(m *Mesh, c *SFCtx, r *flgRig) {
			for _, d := range []float64{-1, 1} {
				p := r.Back(0.9, d*0.05, 0.05, 1.1, 0.01)
				flgSword(m, p, v3(-0.1, d*0.5, 0.86), 0.2, 0.03, 1, hexc(0xd8dee2), flgLeath, hexc(0xe8e0c8))
			}
		}}
	case "forestking":
		return flgLook{Race: 1, B: flgB{Pose: flgPBow, Top: hexc(0xb8beb8), Pants: hexc(0x7a8078), Boot: hexc(0x4a4038), Sleeve: hexc(0xc4cac4)}, Skirt: 0.5, SkirtCol: hexc(0xbcc2bc), SkirtFlare: 0.32, Hem: hexc(0x8a2e2a), Belt: hexc(0x8a9088), Cape: 0.04, CapeCol: flgTeam(c, hexc(0x7a2c2a), 0.45), CapeW: 0.56, Hair: 3, HairCol: hexc(0xe8e0b8), Wpn: flgWElfBow, WpnL: 1.1, Haft: hexc(0x8a6a44), Guard: hexc(0xd8dce0), Quiver: true, Extra: func(m *Mesh, c *SFCtx, r *flgRig) {
			t := r.H
			ctr := r.HC.Add(v3(-0.006*t, 0, 0.04*t))
			m.SetMat(MatBark)
			for i := 0; i < 9; i++ {
				a := float64(i)/9*2*math.Pi + 0.2
				ca, sa := math.Cos(a), math.Sin(a)
				p := ctr.Add(v3(ca*0.074*t, sa*0.074*t, 0))
				h := 0.07 + 0.05*float64(i%3)
				xpcSpike(m, p, p.Add(v3(ca*0.03*t, sa*0.03*t, h*t)), 0.012*t, hexc(0x7a5a3a))
				if i%2 == 0 {
					flgLeafAt(m, Frame{p.Add(v3(ca*0.02*t, sa*0.02*t, h*0.7*t)), v3(-sa, ca, 0), v3(ca, sa, 0), v3(0, 0, 1)}, 0.022*t, hexc(0xb8482a), hexc(0x7a2a1a))
				}
			}
		}}
	case "dwarf_axe":
		return flgLook{Race: 2, B: flgB{Pose: flgPSword, Top: hexc(0x3e4650), Pants: hexc(0x34383e), Boot: hexc(0x3a3430), Glove: flgLeathD}, Mail: hexc(0x767e84), Skirt: 0.22, SkirtCol: hexc(0x767e84), SkirtMat: MatGrate, SkirtFlare: 0.16, Hem: flgTeam(c, hexc(0x3e4650), 0.8), Cuir: dSteel, Lames: 1, ChestEmb: flgERune, EmbCol: flgGold, Paul: 2, PaulStyle: 2, PaulCol: dSteel, Vamb: dSteel, Greave: dSteel, Belt: flgLeathD, Helm: 6, HelmCol: dSteel, HelmTrim: flgBronze, Beard: 3, BeardL: 0.2, BeardCol: hexc(0x9a6238), Ring: flgBronze, Wpn: flgWAxe, WpnSz: 1.15, Blade: hexc(0xa0a8ae), Guard: flgBronze, Shield: 4, ShW: 0.44, ShH: 0.5, ShFace: flgTeam(c, hexc(0x3e4650), 0.75), ShRim: dSteel, ShEmb: flgERune, ShEmbCol: flgGold}
	case "dwarf_pike":
		return flgLook{Race: 2, B: flgB{Pose: flgPPike, Top: hexc(0x3e4650), Pants: hexc(0x34383e), Boot: hexc(0x3a3430), Glove: flgLeathD}, Mail: hexc(0x767e84), Skirt: 0.22, SkirtCol: hexc(0x767e84), SkirtMat: MatGrate, SkirtFlare: 0.16, Hem: flgTeam(c, hexc(0x3e4650), 0.8), Cuir: dSteel, Lames: 2, ChestEmb: flgERune, EmbCol: flgGold, Paul: 3, PaulStyle: 2, PaulCol: dSteel, PaulSz: 1.1, Vamb: dSteel, Greave: dSteel, Tasset: dSteel.Scale(0.92), Belt: flgLeathD, Cape: 0.2, CapeCol: flgTeam(c, hexc(0x3e4650), 0.7), Helm: 7, HelmCol: dSteel, HelmTrim: flgBronze, Crest: 1, Beard: 3, BeardL: 0.18, BeardCol: hexc(0x5a4030), Ring: flgBronze, Wpn: flgWPike, WpnL: 1.65, Blade: hexc(0xa0a8ae), Guard: flgBronze}
	case "dwarf_throw":
		return flgLook{Race: 2, B: flgB{Pose: flgPThrow, Top: hexc(0x6a5038), Pants: hexc(0x3a3632), Boot: hexc(0x3a3430), Sleeve: hexc(0x767e84)}, Skirt: 0.2, SkirtCol: flgTeam(c, hexc(0x3e4650), 0.7), SkirtFlare: 0.18, Cuir: hexc(0x5c432e), Lames: 1, Belt: flgLeathD, Vamb: flgLeathD, Greave: flgLeathD, Helm: 6, HelmCol: dSteel.Scale(0.95), HelmTrim: flgIron, Beard: 4, BeardL: 0.2, BeardCol: hexc(0xb07a3c), Ring: flgBronze, Wpn: flgWHandAxe, Blade: hexc(0xa0a8ae), Guard: flgIron, Extra: func(m *Mesh, c *SFCtx, r *flgRig) {
			m.SetMat(MatPaint)
			m.Face(flgLeathD, r.Front(0.92, 0.1, 0.02, 1.1, 0.012), r.Front(0.92, 0.06, 0.02, 1.1, 0.012), r.Front(0.4, -0.11, 0.02, 1.1, 0.012), r.Front(0.4, -0.07, 0.02, 1.1, 0.012))
			for i := 0; i < 3; i++ {
				u := 0.52 + 0.14*float64(i)
				p := r.Front(u, 0.085-0.17*(0.92-u)/0.52-0.0, 0.03, 1.1, 0.012)
				flgAxe(m, p, v3(0.1, -0.2, 0.97), 0.1, 0.03, 0.5, 4, hexc(0xa0a8ae), flgWood, flgIron)
			}
		}}
	case "dwarf_royal":
		return flgLook{Race: 2, B: flgB{Pose: flgPTwo, Top: hexc(0x2e3a52), Pants: hexc(0x2a2e38), Boot: hexc(0x3a3430), Glove: flgLeathD, Bulk: 1.5}, Mail: hexc(0x767e84), Skirt: 0.22, SkirtCol: hexc(0x767e84), SkirtMat: MatGrate, SkirtFlare: 0.16, Hem: flgGold, Cuir: hexc(0x8a9298), Lames: 2, ChestEmb: flgERune, EmbCol: flgGold, Paul: 3, PaulStyle: 2, PaulCol: hexc(0x8a9298), PaulSz: 1.15, Vamb: hexc(0x8a9298), Greave: hexc(0x8a9298), Tasset: flgGold.Scale(0.9), Belt: flgLeathD, Cape: 0.16, CapeCol: pc.Mix(black, 0.25), Helm: 7, HelmCol: hexc(0x8a9298), HelmTrim: flgGold, Crest: 2, Beard: 3, BeardL: 0.2, BeardCol: hexc(0x4a3a2e), Ring: flgGold, Wpn: flgWHammer, WpnSz: 1.25, Blade: hexc(0x8a9298), Guard: flgGold}
	case "vowblade":
		return flgLook{Race: 2, B: flgB{Pose: flgPDual, Top: hexc(0x6a4a34), Pants: hexc(0x4a3e34), Boot: hexc(0x3a3430), Sleeve: flgSkinD, Bulk: 1.46}, Skirt: 0.2, SkirtCol: flgTeam(c, hexc(0x5a4638), 0.6), SkirtFlare: 0.2, SkirtSplit: true, Belt: flgLeathD, Vamb: flgLeathD, Greave: flgLeathD, Hair: 4, HairCol: hexc(0xb05a2a), Beard: 4, BeardL: 0.24, BeardCol: hexc(0xb05a2a), Ring: flgIron, Wpn: flgWDualAxe, WpnSz: 1.1, Blade: hexc(0xa0a8ae), Guard: flgIron, Extra: func(m *Mesh, c *SFCtx, r *flgRig) {
			m.SetMat(MatPaint)
			for _, d := range []float64{-1, 1} {
				m.Face(flgLeathD, r.Front(0.92, d*0.11, 0.004, 1, 0.006), r.Front(0.92, d*0.07, 0.004, 1, 0.006), r.Front(0.36, -d*0.1, 0.004, 1, 0.006), r.Front(0.36, -d*0.06, 0.004, 1, 0.006))
			}
			m.Stud(r.Front(0.64, 0, 0.006, 1, 0.006), v3(1, 0, 0), 0.02*r.H, 0.012*r.H, flgIron)
		}}
	case "axeelder":
		return flgLook{Race: 2, B: flgB{Pose: flgPTwo, Top: hexc(0x6e3028), Pants: hexc(0x3a302c), Boot: hexc(0x3a3430), Glove: flgLeathD}, Mail: hexc(0x767e84), Skirt: 0.24, SkirtCol: hexc(0x74322a), SkirtFlare: 0.18, Hem: flgGold, Cuir: hexc(0x848c92), Lames: 1, ChestEmb: flgERune, EmbCol: flgGold, Paul: 2, PaulStyle: 2, PaulCol: hexc(0x848c92), Vamb: hexc(0x848c92), Greave: hexc(0x848c92), Belt: flgLeathD, Cape: 0.2, CapeCol: flgTeam(c, hexc(0x5a2a26), 0.45), Helm: 6, HelmCol: hexc(0x848c92), HelmTrim: flgGold, Crest: 1, Beard: 4, BeardL: 0.3, BeardCol: hexc(0xdcd8cc), Ring: flgGold, Wpn: flgWHammer, WpnSz: 1.15, Blade: hexc(0x8a9298), Guard: flgGold}
	case "hroe":
		return flgLook{Race: 2, B: flgB{Pose: flgPTwo, Top: hexc(0x5a2e2a), Pants: hexc(0x3a302c), Boot: hexc(0x3e3228), Glove: flgLeath}, Mail: hexc(0x6e767c), Skirt: 0.26, SkirtCol: hexc(0x5e302c), SkirtFlare: 0.18, Hem: flgBronze, Cuir: hexc(0x5a4634), Lames: 1, Paul: 2, PaulStyle: 2, PaulCol: hexc(0x6a5a48), Vamb: flgLeath, Greave: flgLeath, Belt: flgLeathD, Helm: 6, HelmCol: hexc(0x6a5a48), HelmTrim: flgBronze, Crest: 1, Beard: 3, BeardL: 0.26, BeardCol: hexc(0xa0522a), Ring: flgBronze, Wpn: flgWAxe2, WpnSz: 1.2, Blade: hexc(0xa8b0b6), Guard: flgBronze, Extra: func(m *Mesh, c *SFCtx, r *flgRig) {
			p := r.Pelvis.Add(v3(-0.02*r.H, 0.15*r.B*r.H, 0.0))
			flgAxe(m, p, v3(-0.2, 0.1, -0.97), 0.16, 0.04, 0.6, 4, hexc(0xa8b0b6), flgWood, flgIron)
		}}
	case "ironfoot":
		return flgLook{Race: 2, B: flgB{Pose: flgPTwo, Top: hexc(0x2e4a72), Pants: hexc(0x2a3040), Boot: hexc(0x3a3430), Glove: flgLeathD, Bulk: 1.5}, Mail: hexc(0x7e868c), Skirt: 0.26, SkirtCol: hexc(0x30507a), SkirtFlare: 0.2, Hem: flgGold, Cuir: hexc(0x9aa2a8), Lames: 2, ChestEmb: flgERune, EmbCol: flgGold, Paul: 3, PaulStyle: 2, PaulCol: hexc(0x9aa2a8), PaulSz: 1.15, Vamb: hexc(0x9aa2a8), Greave: hexc(0x9aa2a8), Tasset: flgGold.Scale(0.92), Belt: flgLeathD, Cape: 0.1, CapeCol: pc.Mix(hexc(0x2a3a5a), 0.35), CapeW: 0.5, Fur: hexc(0x5a4a3c), Helm: 6, HelmCol: hexc(0x9aa2a8), HelmTrim: flgGold, Crest: 2, Crown: 7, CrownCol: flgGold, Beard: 3, BeardL: 0.3, BeardCol: hexc(0x9a8468), Ring: flgGold, Wpn: flgWHammer, WpnSz: 1.4, WpnL: 0.66, Blade: hexc(0x8a3a30), Guard: flgGold}
	case "vale_bow":
		return flgLook{B: flgB{Pose: flgPBow, Top: hexc(0x4a5a6a), Pants: hexc(0x3e4038), Boot: flgLeath, Glove: flgLeath}, Skirt: 0.34, SkirtCol: flgTeam(c, hexc(0x4a5a6a), 0.6), SkirtFlare: 0.24, Hem: hexc(0xc8b078), Cuir: hexc(0x5c452f), Lames: 1, Belt: flgLeathD, Vamb: flgLeathD, Cape: 0.36, CapeCol: hexc(0x5a5248), Fur: hexc(0x6a5a48), Helm: 10, HelmCol: hexc(0x8a9298), Plume: hexc(0x5a4a3a), Beard: 1, BeardCol: hexc(0x6a4a30), Wpn: flgWBow, WpnL: 1.0, Quiver: true}
	case "brand":
		return flgLook{B: flgB{Pose: flgPBow, Top: hexc(0x34507a), Pants: hexc(0x3a3c40), Boot: flgLeath, Glove: flgLeath, Bulk: 1.05}, Mail: hexc(0x9a9480), Skirt: 0.36, SkirtCol: hexc(0x34507a), SkirtFlare: 0.26, Hem: flgGold, Cuir: hexc(0xa89868), Lames: 3, ChestEmb: flgESun, EmbCol: flgGold, Paul: 2, PaulCol: hexc(0xa89868), Belt: flgLeathD, Vamb: flgLeathD, Greave: flgLeathD, Cape: 0.12, CapeCol: pc.Mix(hexc(0x5a2a2a), 0.35), CapeW: 0.5, Fur: hexc(0x7a6a54), Hair: 2, HairCol: hexc(0x6a4a30), Beard: 1, BeardCol: hexc(0x6a4a30), Crown: 7, CrownCol: flgGold, Wpn: flgWBow, WpnL: 1.08, Haft: hexc(0x3a2e24), Guard: flgGold, Quiver: true}
	case "trn_sword", "trn_pike", "trn_bow":
		tab := flgTeam(c, hexc(0x3a4a44), 0.75)
		l := flgLook{B: flgB{Pose: flgPSword, Top: hexc(0x3a4640), Pants: hexc(0x30382f), Boot: flgLeathD, Glove: flgLeathD}, Mail: hexc(0x889096), Skirt: 0.3, SkirtCol: hexc(0x889096), SkirtMat: MatGrate, SkirtFlare: 0.2, Tabard: tab, TabEmb: flgEStar, EmbCol: flgWhite, Belt: flgLeathD, Paul: 2, PaulCol: aSteel, Vamb: aSteel, Greave: aSteel, Helm: 8, HelmCol: aSteel, HelmTrim: hexc(0xd0d8e0), Wpn: flgWSword, Shield: 5, ShW: 0.38, ShH: 0.62, ShFace: tab, ShRim: aSteel, ShEmb: flgEStar, ShEmbCol: flgWhite}
		switch shape {
		case "trn_pike":
			l.B.Pose, l.Shield, l.Wpn, l.WpnL = flgPPike, 0, flgWPike, 1.7
			l.Cuir, l.Lames, l.Tabard, l.ChestEmb = aSteel, 2, RGB{}, flgEStar
			l.Paul, l.Cape, l.CapeCol = 3, 0.2, tab
		case "trn_bow":
			l.B.Pose, l.Shield, l.Wpn, l.Quiver = flgPBow, 0, flgWBow, true
			l.Paul, l.Greave, l.Vamb = 0, RGB{}, flgLeathD
			l.Mail, l.Skirt, l.SkirtCol, l.SkirtMat, l.Hem = RGB{}, 0.32, tab.Scale(0.9), MatCloth, flgWhite
			l.B.Top = hexc(0x4a564e)
		}
		return l
	case "trn_king", "northking", "lastking":
		cape := pc.Mix(hexc(0x2a3448), 0.3)
		l := flgLook{B: flgB{Pose: flgPSword, Top: hexc(0x30384a), Pants: hexc(0x2c3038), Boot: flgLeathD, Glove: flgLeathD, Bulk: 1.04}, Mail: hexc(0x90989e), Skirt: 0.32, SkirtCol: hexc(0x34405a), SkirtFlare: 0.24, Hem: hexc(0xd0d8e0), Cuir: hexc(0xa8b2b8), Lames: 3, ChestEmb: flgEStar, EmbCol: flgWhite, Paul: 3, PaulCol: hexc(0xa8b2b8), PaulSz: 1.08, Vamb: hexc(0xa8b2b8), Greave: hexc(0xa8b2b8), Tasset: hexc(0x98a2a8), Belt: flgLeathD, Cape: 0.08, CapeCol: cape, CapeW: 0.5, Helm: 9, HelmCol: hexc(0xa8b2b8), HelmTrim: hexc(0xe0e4e8), Beard: 1, BeardCol: hexc(0x3a3028), Wpn: flgWSword, WpnL: 0.66, Guard: hexc(0xd0d8e0), Shield: 5, ShW: 0.4, ShH: 0.66, ShFace: cape, ShRim: hexc(0xa8b2b8), ShEmb: flgETree, ShEmbCol: flgWhite}
		switch shape {
		case "northking":
			l.B.Pose, l.B.Close, l.Shield, l.Wpn, l.WpnL = flgPTwo, true, 0, flgWGreatSword, 0.9
			l.HelmTrim, l.Guard = flgGold, flgGold
		case "lastking":
			l.Fur, l.BeardCol = hexc(0x8a8478), hexc(0x6a6258)
			l.Beard, l.BeardL = 2, 0.12
		}
		return l
	case "carthaen":
		cl := flgTeam(c, hexc(0x4a5250), 0.35)
		return flgLook{B: flgB{Pose: flgPBow, Top: hexc(0x3e3c38), Pants: hexc(0x3a3832), Boot: flgLeathD, Glove: flgLeathD}, Skirt: 0.3, SkirtCol: hexc(0x44423c), SkirtFlare: 0.25, SkirtSplit: true, Cuir: hexc(0x54402e), Lames: 2, ChestEmb: flgEStar, EmbCol: hexc(0xd0d8e0), Paul: 2, PaulCol: hexc(0x54402e), Belt: flgLeathD, Vamb: flgLeathD, Greave: flgLeathD, Cape: 0.16, CapeCol: cl, Hood: 2, HoodCol: cl, Hair: 2, HairCol: hexc(0x3a3028), Beard: 1, BeardCol: hexc(0x3a3028), Wpn: flgWBow, WpnL: 1.05, Quiver: true}
	}
	_, _ = brown, aSteel
	return flgLook{B: flgB{Pose: flgPCarry, Top: brown, Pants: brown.Scale(0.8)}, Hair: 1, HairCol: hexc(0x5a4430)}
}
