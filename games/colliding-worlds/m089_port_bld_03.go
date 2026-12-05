package main

import (
	"math"
)

func fwdPartC(m *Mesh, cr float64) func() {
	old, mat := m.cur, m.M
	m.dtBegin(2, cr)
	return func() {
		m.cur, m.M = old, mat
	}
}

func fwdSoft(m *Mesh) func() {
	return fwdPartC(m, DtOrganic)
}

func fwdUpFor(a, b V3) V3 {
	d := b.Sub(a).Norm()
	if math.Abs(d.Z) > 0.75 {
		return V3{1, 0, 0}
	}
	return V3{0, 0, 1}
}

func fwdRod(m *Mesh, path []V3, rs [][2]float64, n, rings int, col RGB) *DtSurf {
	ks := make([]DtK, len(rs))
	for i, r := range rs {
		ks[i] = DtK{T: r[0], W: r[1], F: r[1], B: r[1]}
	}
	return dtLoft(m, path, fwdUpFor(path[0], path[len(path)-1]), ks, n, rings, col)
}

func fwdBoneSeg(m *Mesh, a, b V3, w float64, col RGB) {
	done := fwdSoft(m)
	m.SetMat(MatPaint)
	fwdRod(m, []V3{a, b}, [][2]float64{{0, w * 0.7}, {0.07, w * 0.95}, {0.22, w * 0.52}, {0.78, w * 0.48}, {0.93, w * 0.9}, {1, w * 0.65}}, 7, 9, col)
	done()
}

func fwdHorn(m *Mesh, pts []V3, r0 float64, col RGB) {
	done := fwdPartC(m, DtArmor)
	m.SetMat(MatPaint)
	n := 4 * len(pts)
	rs := make([][2]float64, 0, n+1)
	for i := 0; i <= n; i++ {
		u := float64(i) / float64(n)
		rs = append(rs, [2]float64{u, r0 * 0.5 * (1 - u*0.93) * (1 + 0.1*float64(i%2))})
	}
	fwdRod(m, pts, rs, 7, n+1, col)
	done()
}

func fwdGoatHead(m *Mesh, hc V3, s float64, fur, snout, eye RGB, muzzle float64) (V3, V3, Frame) {
	f := FrameAlong(hc.Add(v3(-0.07*s, 0, 0.02*s)), hc.Add(v3(0.1*s, 0, -0.045*s)), v3(0, 0, 1))
	L := muzzle
	tot := (0.125 + 0.15*L) * s
	done := fwdSoft(m)
	m.SetMat(MatFur)
	K := func(x, w, fr, bk float64) DtK {
		return DtK{T: x * s / tot, W: w * s, F: fr * s, B: bk * s}
	}
	lo := s < 0.75
	nn, nr := 12, 12
	if lo {
		nn, nr = 7, 7
	}
	hs := dtLoft(m, []V3{f.O, f.P(tot, 0, 0)}, f.Z, []DtK{K(0, 0.03, 0.035, 0.035), K(0.035, 0.058, 0.062, 0.058), K(0.085, 0.061, 0.07, 0.058), K(0.125, 0.05, 0.05, 0.052), K(0.125+0.07*L, 0.034, 0.036, 0.04), K(0.125+0.125*L, 0.031, 0.03, 0.034), K(0.125+0.15*L, 0.02, 0.018, 0.022)}, nn, nr, fur)
	for _, d := range []float64{-1, 1} {
		if lo {
			break
		}
		dtBlob(m, f.At(0.108*s, d*0.036*s, 0.05*s), 0.022*s, 0.02*s, 0.012*s, 6, fur.Scale(0.9))
	}
	dtLoft(m, []V3{f.P(0.09*s, 0, -0.045*s), f.P(0.1*s+0.13*L*s, 0, -0.038*s)}, f.Z, []DtK{{T: 0, W: 0.034 * s, F: 0.016 * s, B: 0.018 * s}, {T: 0.5, W: 0.026 * s, F: 0.014 * s, B: 0.016 * s}, {T: 1, W: 0.014 * s, F: 0.008 * s, B: 0.01 * s}}, 8, 5, fur.Scale(0.88))
	bp := f.P((0.115+0.08*L)*s, 0, -0.055*s)
	dtClump(m, []V3{bp, bp.Add(v3(-0.012*s, 0, -0.07*s)), bp.Add(v3(0.004*s, 0, -0.15*s))}, f.X, 0.03*s, 0.016*s, fur.Scale(0.66))
	if !lo {
		dtFur(m, hs, 0.02, 0.4, DtFront-1.9, DtFront+1.9, 3, 7, 0.04*s, f.X.Mul(-1).Add(v3(0, 0, -0.3)), fur.Scale(0.85))
	}
	m.SetMat(MatSkin)
	nx := tot
	dtBlob(m, f.At(nx-0.008*s, 0, 0.002*s), 0.014*s, 0.022*s, 0.017*s, 7, snout)
	for _, d := range []float64{-1, 1} {
		m.GlowDot(fwdVoid, f.P(nx+0.004*s, d*0.01*s, 0.004*s), 0.005*s)
		e := f.P(0.045*s, d*0.056*s, 0.02*s)
		m.SetMat(MatFur)
		dtClump(m, []V3{e, e.Add(v3(-0.012*s, d*0.05*s, 0.0)), e.Add(v3(-0.03*s, d*0.1*s, -0.035*s))}, v3(0, 0, 1), 0.026*s, 0.008*s, fur.Scale(0.86))
		m.SetMat(MatFlat)
		ep := f.P(0.112*s, d*0.043*s, 0.034*s)
		dtBlobAt(m, ep, 0.011*s, 0.009*s, 0.009*s, 6, fwdVoid)
		m.GlowDot(eye, ep.Add(v3(0.006*s, d*0.006*s, 0)), 0.0075*s)
		m.SetMat(MatSkin)
	}
	done()
	return f.P(0.06*s, 0.04*s, 0.055*s), f.P(0.06*s, -0.04*s, 0.055*s), f
}

func fwdSecK(sec [][2]float64, t float64) DtK {
	if len(sec) == 0 {
		return DtK{T: t}
	}
	y0, y1, z0, z1 := sec[0][0], sec[0][0], sec[0][1], sec[0][1]
	area := 0.0
	for i, p := range sec {
		q := sec[(i+1)%len(sec)]
		y0, y1 = math.Min(y0, p[0]), math.Max(y1, p[0])
		z0, z1 = math.Min(z0, p[1]), math.Max(z1, p[1])
		area += p[0]*q[1] - q[0]*p[1]
	}
	w, hd := (y1-y0)/2, (z1-z0)/2
	sq := 0.0
	if w > 1e-9 && hd > 1e-9 {
		r := math.Abs(area) / 2 / (math.Pi * w * hd)
		sq = clampF((r-1)/0.27, 0, 1) * 0.55
	}
	return DtK{T: t, W: w, F: z1, B: -z0, Sq: sq, Dy: (y0 + y1) / 2}
}

func fwdLoftS(m *Mesh, f Frame, xs []float64, secs [][][2]float64, col RGB, _ bool) *DtSurf {
	n := len(xs)
	if n < 2 || len(secs) < n {
		return nil
	}
	x0, x1 := xs[0], xs[n-1]
	if math.Abs(x1-x0) < 1e-9 {
		return nil
	}
	ks := make([]DtK, n)
	for i := range xs {
		ks[i] = fwdSecK(secs[i], (xs[i]-x0)/(x1-x0))
	}
	rings := min(16, max(6, 3*(n-1)+1))
	return dtLoft(m, []V3{f.P(x0, 0, 0), f.P(x1, 0, 0)}, f.Z, ks, 14, rings, col)
}

func fwdLimbS(m *Mesh, a, b, up V3, w0, h0, w1, h1, w2, h2, _ float64, col RGB) Frame {
	f := FrameAlong(a, b, up)
	n := 12
	if w0 < 0.02 {
		n = 8
	}
	dtLoft(m, []V3{a, b}, f.Z, []DtK{{T: 0, W: w0 * 0.46, F: h0 * 0.46, B: h0 * 0.46}, {T: 0.22, W: (w0*0.6 + w1*0.4) * 0.53, F: (h0*0.6 + h1*0.4) * 0.55, B: (h0*0.6 + h1*0.4) * 0.5}, {T: 0.6, W: w1 * 0.47, F: h1 * 0.47, B: h1 * 0.5}, {T: 1, W: w2 * 0.46, F: h2 * 0.46, B: h2 * 0.46}}, n, 7, col)
	return f
}

func fwdSail(m *Mesh, col RGB, p0, p1, p2, p3, sag V3, n int) {
	pt := func(i, j int) V3 {
		u, v := float64(i)/float64(n), float64(j)/float64(n)
		a := lerp3(p0, p1, u)
		b := lerp3(p3, p2, u)
		return lerp3(a, b, v).Add(sag.Mul(math.Sin(u*math.Pi) * math.Sin(v*math.Pi)))
	}
	for j := 0; j < n; j++ {
		for i := 0; i < n; i++ {
			c := col.Scale(0.94 + 0.06*float64((i+j)%2))
			a, b, cc, d := pt(i, j), pt(i+1, j), pt(i+1, j+1), pt(i, j+1)
			m.Face(c, a, b, cc, d)
			m.Face(c.Scale(0.9), d, cc, b, a)
		}
	}
}

func fwdRope(m *Mesh, a, b V3, col RGB) {
	mid := lerp3(a, b, 0.5).Add(v3(0, 0, -0.02))
	m.Rod(a, mid, 0.004, 0.004, 3, col)
	m.Rod(mid, b, 0.004, 0.004, 3, col)
}

func (b *fwoB) dwhoCourses(P func(d, z, out float64) V3, L, z0, z1, ch float64, off func(z float64) float64, col RGB) {
	if z1-z0 < ch*0.8 || L < 0.05 {
		return
	}
	m := b.m
	old := m.SetMat(MatFlat)
	o := func(z float64) float64 {
		if off == nil {
			return 0.004
		}
		return off(z) + 0.004
	}
	stp := ch * 2.1
	row := 0
	for z := z0 + ch; z < z1-0.012; z += ch {
		m.Face(col, P(0, z-0.0035, o(z)), P(L, z-0.0035, o(z)), P(L, z+0.0035, o(z)), P(0, z+0.0035, o(z)))
		st := ternF(row%2 == 0, stp*0.5, 0)
		for d := st + stp*0.5; d < L-0.03; d += stp {
			zm := z - ch/2
			m.Face(col, P(d-0.003, z-ch+0.004, o(zm)), P(d+0.003, z-ch+0.004, o(zm)), P(d+0.003, z-0.004, o(zm)), P(d-0.003, z-0.004, o(zm)))
		}
		row++
	}
	m.SetMat(old)
}

func (b *fwoB) dwhoBlockWeave(x0, y0, x1, y1, z0, h float64) {
	for f := 0; f < 2; f++ {
		switch b.st {
		case fwoSEmp:
			hs := math.Min(h*0.36, 0.3)
			P, L := b.plane(f, x0-0.012, y0-0.012, x1+0.012, y1+0.012)
			b.dwhoCourses(P, L, z0, z0+hs, math.Max(0.05, hs/3.2), nil, b.stone.Scale(0.66))
		case fwoSCat:
			P, L := b.plane(f, x0-0.05, y0-0.05, x1+0.05, y1+0.05)
			b.m.SetMat(MatFlat)
			b.quad(P, 0, z0+0.032, L, z0+0.038, 0.004, b.stone.Scale(0.66))
			for d := 0.08; d < L-0.04; d += 0.16 {
				b.quad(P, d-0.003, z0+0.004, d+0.003, z0+0.066, 0.004, b.stone.Scale(0.66))
			}
		case fwoSElf:
			P, L := b.plane(f, x0, y0, x1, y1)
			b.dwhoCourses(P, L, z0+0.06, z0+h-0.03, 0.11, nil, b.wall.Scale(0.84))
		case fwoSDwf:
			t := math.Min(0.07, h*0.14)
			P, L := b.plane(f, x0, y0, x1, y1)
			b.dwhoCourses(P, L, z0, z0+h*0.7, math.Max(0.07, h/7), func(z float64) float64 {
				return t * (1 - (z-z0)/h)
			}, b.wall.Scale(0.62))
		}
	}
}

func (b *fwoB) dwhoTiles(x0, y0, x1, y1, z0, h, o float64, ax int, col RGB) {
	m := b.m
	cx, cy := (x0+x1)/2, (y0+y1)/2
	lu, lv := (x1-x0)/2+o, (y1-y0)/2
	if ax == 1 {
		lu, lv = (y1-y0)/2+o, (x1-x0)/2
	}
	W := func(u, v, z float64) V3 {
		if ax == 0 {
			return v3(cx+u, cy+v, z)
		}
		return v3(cx+v, cy+u, z)
	}
	zAt := func(v float64) float64 {
		return z0 + h - (h+0.4*o)*math.Abs(v)/(lv+o)
	}
	rows := max(4, min(9, int(math.Round(h/0.07))))
	lift := math.Min(0.02, h*0.06)
	for _, s := range []float64{-1, 1} {
		for i := 0; i < rows; i++ {
			t0, t1 := float64(i)/float64(rows), float64(i+1)/float64(rows)
			v0, v1 := s*((lv+o)-(lv+o)*t0), s*((lv+o)-(lv+o)*t1)
			c := col.Scale(0.9 + 0.12*float64(i%2))
			e := 0.006
			m.Face(c, W(-lu, v0, zAt(v0)+e+lift), W(lu, v0, zAt(v0)+e+lift), W(lu, v1, zAt(v1)+e), W(-lu, v1, zAt(v1)+e))
			m.Face(col.Scale(0.62), W(-lu, v0, zAt(v0)+e), W(lu, v0, zAt(v0)+e), W(lu, v0, zAt(v0)+e+lift), W(-lu, v0, zAt(v0)+e+lift))
		}
	}
	if b.age >= 1 {
		old := m.SetMat(MatFlat)
		n := max(3, int(2*lu/0.08))
		for k := 1; k < n; k++ {
			u := -lu + 2*lu*float64(k)/float64(n)
			a, c := W(u, lv+o, zAt(lv+o)+0.012+lift*0.5), W(u, 0.02, zAt(0.02)+0.01)
			m.Face(col.Scale(0.6), a.Add(v3(0, 0, 0)), c, c.Add(W(0.004, 0, 0).Sub(W(0, 0, 0))), a.Add(W(0.004, 0, 0).Sub(W(0, 0, 0))))
		}
		m.SetMat(old)
	}
}

func (b *fwoB) dwhoSpireBands(cx, cy, z0, h float64, rect func(k float64) [][2]float64, zs, ks []float64) {
	m := b.m
	old := m.SetMat(MatFlat)
	rc := b.roofC().Scale(0.62)
	for i := 1; i < len(zs)-2; i++ {
		for q := 0; q < 2; q++ {
			u := (float64(q) + 0.5) / 2
			k := ks[i] + (ks[i+1]-ks[i])*u
			z := z0 + (zs[i]+(zs[i+1]-zs[i])*u)*h
			r := rect(k)
			for _, e := range [][2]int{{1, 2}, {2, 3}} {
				a, c := r[e[0]], r[e[1]]
				pa, pc := v3(cx+a[0]*1.01, cy+a[1]*1.01, z), v3(cx+c[0]*1.01, cy+c[1]*1.01, z)
				m.Face(rc, pa, pc, pc.Add(v3(0, 0, 0.008)), pa.Add(v3(0, 0, 0.008)))
			}
		}
	}
	m.SetMat(old)
}

func (b *fwoB) dwhoTowerSq(x, y, z0, r, h float64) {
	m := b.m
	for f := 0; f < 2; f++ {
		P, L := b.plane(f, x-r, y-r, x+r, y+r)
		b.dwhoCourses(P, L, z0, z0+h, 0.075, nil, b.stone.Scale(0.68))
	}
	m.SetMat(MatStone)
	for i := 0; float64(i)*0.075 < h-0.05; i++ {
		z := z0 + float64(i)*0.075
		w := ternF(i%2 == 0, 0.07, 0.045)
		m.Box(x+r-0.004, y+r-w, z+0.004, x+r+0.012, y+r+0.012, z+0.07, b.stone.Scale(1.08), b.stone.Scale(1.12))
		m.Box(x+r-ternF(i%2 == 0, 0.045, 0.07), y+r-0.004, z+0.004, x+r+0.012, y+r+0.012, z+0.07, b.stone.Scale(1.08), b.stone.Scale(1.12))
	}
}

func (b *fwoB) dwhoTowerRound(x, y, z0, h float64, rAt func(t float64) float64, ch float64, col RGB) {
	m := b.m
	old := m.SetMat(MatFlat)
	a0, a1 := -0.35, math.Pi/2+0.35
	const na = 8
	row := 0
	for z := z0 + ch; z < z0+h-0.02; z += ch {
		r := rAt((z-z0)/h) + 0.003
		for k := 0; k < na; k++ {
			aa, ab := a0+(a1-a0)*float64(k)/na, a0+(a1-a0)*float64(k+1)/na
			pa, pb := v3(x+math.Cos(aa)*r, y+math.Sin(aa)*r, z), v3(x+math.Cos(ab)*r, y+math.Sin(ab)*r, z)
			m.Face(col, pa.Add(v3(0, 0, -0.0035)), pb.Add(v3(0, 0, -0.0035)), pb.Add(v3(0, 0, 0.0035)), pa.Add(v3(0, 0, 0.0035)))
			if (k+row)%2 == 0 {
				am := (aa + ab) / 2
				rm := rAt((z-ch/2-z0)/h) + 0.003
				p := v3(x+math.Cos(am)*rm, y+math.Sin(am)*rm, 0)
				t := v3(-math.Sin(am), math.Cos(am), 0).Mul(0.003)
				m.Face(col, p.Sub(t).Add(v3(0, 0, z-ch+0.004)), p.Add(t).Add(v3(0, 0, z-ch+0.004)), p.Add(t).Add(v3(0, 0, z-0.004)), p.Sub(t).Add(v3(0, 0, z-0.004)))
			}
		}
		row++
	}
	m.SetMat(old)
}

func (b *fwoB) dwhoYard(k float64) {
	m, s := b.m, b.s
	e := s * k
	m.SetMat(MatCut)
	for i := 0; i < 5; i++ {
		x := e*0.25 + e*0.15*float64(i)
		y := -s*0.12 + 0.03*math.Sin(float64(i)*1.7)
		m.BevelBox(WorldFrame().At(x, y, 0.045).Yaw(0.4*dtHash(i, 3)), 0.045+0.012*dtHash(i, 5), 0.035+0.01*dtHash(i, 7), 0.008, 0.004, b.stone.Scale(0.85), b.stone)
	}
	m.dtBegin(m.cur.Layer, DtOrganic)
	m.SetMat(MatLeaf)
	for i := 0; i < 9; i++ {
		a := float64(i) / 9 * 2 * math.Pi
		p := v3(math.Cos(a)*e*0.88, math.Sin(a)*e*0.88, 0.04)
		if math.Abs(p.X) > e*0.95 || math.Abs(p.Y) > e*0.95 {
			continue
		}
		for q := 0; q < 3; q++ {
			dir := v3(math.Cos(a+float64(q)*2.1)*0.4, math.Sin(a+float64(q)*2.1)*0.4, 1).Norm()
			dtTuft(m, p, dir, v3(0, 0, 1).Cross(dir).Add(v3(0.01, 0, 0)).Norm(), 0.05+0.02*dtHash(i, q), hexc(0x5a7a3a).Scale(0.85+0.3*dtHash(q, i)))
		}
	}
	m.dtBegin(m.cur.Layer, DtArmor)
	m.SetMat(MatCut)
	for i := 0; i < 3; i++ {
		p := v3(e*(0.7-0.6*float64(i%2)), e*(0.75-0.7*float64(i)), 0.04)
		dtBlobAt(m, p, 0.03, 0.025, 0.018, 6, b.stone.Scale(0.8+0.1*float64(i)))
	}
	b.dwhoLogs(-e*0.92, e*0.6, 0.2, 0.028, 3)
	m.SetMat(MatLog)
	m.Lathe(-e*0.62, e*0.86, 0.04, 0.05, [][2]float64{{0, 0.035}, {1, 0.032}}, 8, hexc(0x6a4a2e), true)
	m.SetMat(MatMetal)
	m.Tube(v3(-e*0.62, e*0.86, 0.09), v3(-e*0.6, e*0.9, 0.16), 0.005, 4, hexc(0x5a3c26))
	xpcSpike(m, v3(-e*0.62, e*0.86, 0.095), v3(-e*0.64, e*0.82, 0.1), 0.014, hexc(0x8a9096))
	b.barrel(e*0.86, -e*0.86, 0.04)
	b.crate(e*0.86, -e*0.68, 0.04, 0.045)
	b.crate(e*0.86, -e*0.68, 0.13, 0.03)
	if b.st != fwoSElf {
		b.fence(-e*0.95, -e*0.95, -e*0.45, -e*0.95, 0.08)
	}
}

func dwhoBldFun(b *fwoB, k BKind) bool {
	switch k {
	case BTownCenter:
		b.dwhoHQ()
	case BCastle:
		b.dwhoCastle()
	case BUniversity:
		b.dwhoAcademy()
	case BTech:
		b.dwhoCollege()
	case BAirbase:
		b.dwhoAirfield()
	case BLumber:
		b.dwhoLumber()
	case BMining:
		b.dwhoMine()
	case BMill:
		b.dwhoMill()
	case BDock:
		b.dwhoDock()
	case BSpecA:
		b.dwhoSpecA()
	default:
		return false
	}
	return true
}

func (b *fwoB) dwhoPal() DtBP {
	P := dtBPalStone(b.c, b.roofC())
	P.Wall, P.WallD, P.WallL, P.Trim, P.Glow, P.Frame = b.stone, b.stone.Scale(0.74), b.stone.Scale(1.12), b.trim, b.glowC, b.wood
	return P
}

func (b *fwoB) dwhoStone(x0, y0, x1, y1, z0, z1 float64, col RGB) {
	m := b.m
	m.SetMat(ternMat(b.st == fwoSEmp, MatStone, ternMat(b.st == fwoSElf, MatMarble, MatCut)))
	m.Box(x0, y0, z0, x1, y1, z1, col, col.Scale(1.06))
	P := b.dwhoPal()
	P.WallD = col.Scale(0.74)
	dtBCourses(m, P, (x0+x1)/2, (y0+y1)/2, x1-x0, y1-y0, z0, z1, ternF(b.st == fwoSElf || b.st == fwoSDwf, 0.13, 0.085))
}

func (b *fwoB) dwhoCurtain(x0, y0, x1, y1, z0, h float64) {
	m := b.m
	col := b.stone
	if b.st == fwoSCat || b.st == fwoSElf {
		col = b.wall
	}
	b.dwhoStone(x0, y0, x1, y1, z0, z0+h, col)
	z := z0 + h
	switch b.st {
	case fwoSEmp, fwoSDwf:
		m.SetMat(ternMat(b.st == fwoSEmp, MatStone, MatCut))
		m.Box(x0-0.015, y0-0.015, z-0.03, x1+0.015, y1+0.015, z, col.Scale(0.9), col.Scale(1.05))
		m.Crenel(x0-0.015, y0-0.015, x1+0.015, y1+0.015, z, ternF(b.st == fwoSDwf, 0.075, 0.055), col)
		if b.st == fwoSDwf {
			m.SetMat(MatMetal)
			m.Box(x0-0.02, y0-0.02, z0+h*0.55, x1+0.02, y1+0.02, z0+h*0.55+0.03, b.trim.Scale(0.8), b.trim)
		}
	case fwoSCat:
		m.SetMat(MatTile)
		if x1-x0 > y1-y0 {
			m.GableX(x0, y0-0.03, x1, y1+0.03, z, 0.07, 0.02, b.roofC(), b.wall)
		} else {
			m.GableY(x0-0.03, y0, x1+0.03, y1, z, 0.07, 0.02, b.roofC(), b.wall)
		}
		m.SetMat(MatPaint)
		m.Box(x0-0.012, y0-0.012, z-0.05, x1+0.012, y1+0.012, z-0.02, b.wood, b.wood)
	case fwoSElf:
		m.SetMat(MatMetal)
		m.Box(x0-0.012, y0-0.012, z-0.025, x1+0.012, y1+0.012, z+0.01, b.trim, b.trim)
		m.SetMat(MatMarble)
		n := int(math.Max(2, math.Max(x1-x0, y1-y0)/0.14))
		for i := 0; i <= n; i++ {
			u := float64(i) / float64(n)
			x, y := x0+(x1-x0)*u, y0+(y1-y0)*u
			if x1-x0 > y1-y0 {
				y = y1 - 0.02
			} else {
				x = x1 - 0.02
			}
			m.Lathe(x, y, z+0.01, 0.09, [][2]float64{{0, 0.018}, {0.6, 0.012}, {1, 0.02}}, 5, b.wall, true)
		}
	}
}

func (b *fwoB) dwhoSteps(x, y, w float64, n int) {
	m := b.m
	m.SetMat(ternMat(b.st == fwoSElf, MatMarble, MatCut))
	for i := 0; i < n; i++ {
		k := float64(n - i)
		m.Box(x, y-w/2-0.01*k, 0.05, x+0.05*k, y+w/2+0.01*k, 0.05+0.028*k, b.stone.Scale(0.95), b.stone.Scale(1.08+0.02*float64(i)))
	}
}

func (b *fwoB) dwhoLogs(x, y, l, r float64, n int) {
	m := b.m
	for j := 0; j < n; j++ {
		for i := 0; i < n-j; i++ {
			yy := y + (float64(i)+0.5*float64(j))*r*2.05
			zz := 0.05 + r + float64(j)*r*1.78
			m.SetMat(MatLog)
			sh := 0.9 + 0.2*dtHash(i, j)
			m.LatheAxis(v3(x, yy, zz), v3(1, 0, 0), l, [][2]float64{{0, r}, {1, r * 0.94}}, 10, hexc(0x7a5a3a).Scale(sh), false)
			m.SetMat(MatFlat)
			m.LatheAxis(v3(x+l, yy, zz), v3(1, 0, 0), 0.004, [][2]float64{{0, r * 0.94}, {1, r * 0.9}}, 10, hexc(0xc8a878), true)
			m.LatheAxis(v3(x+l+0.004, yy, zz), v3(1, 0, 0), 0.002, [][2]float64{{0, r * 0.5}, {1, r * 0.5}}, 8, hexc(0xa88858), true)
		}
	}
}

func (b *fwoB) dwhoPlanks(x, y, l, w float64, n int) {
	m := b.m
	m.SetMat(MatPlank)
	for i := 0; i < n; i++ {
		o := 0.012 * (dtHash(i, 3) - 0.5)
		m.Box(x+o, y, 0.05+0.022*float64(i), x+l+o, y+w, 0.05+0.022*float64(i)+0.018, hexc(0xb89868).Scale(0.92+0.14*dtHash(i, 9)), hexc(0xd0b080))
	}
}

func (b *fwoB) dwhoSacks(x, y float64, n int) {
	m := b.m
	m.SetMat(MatCloth)
	for i := 0; i < n; i++ {
		xx, yy := x+0.11*float64(i%3), y+0.1*float64(i/3)
		m.Lathe(xx, yy, 0.05, 0.13, [][2]float64{{0, 0.045}, {0.35, 0.058}, {0.8, 0.045}, {0.88, 0.018}, {1, 0.03}}, 8, hexc(0xc8b88a).Scale(0.92+0.12*dtHash(i, 2)), true)
	}
}

func (b *fwoB) dwhoPile(x, y, r float64, col RGB) {
	m := b.m
	m.SetMat(MatRock)
	m.Lathe(x, y, 0.05, r*0.7, [][2]float64{{0, r}, {0.5, r * 0.7}, {1, r * 0.15}}, 7, col, true)
	for i := 0; i < 5; i++ {
		a := float64(i) * 1.3
		m.Sphere(x+math.Cos(a)*r*0.6, y+math.Sin(a)*r*0.6, 0.05+r*0.2, r*0.22, 5, col.Scale(0.85+0.3*dtHash(i, 4)))
	}
}

func (b *fwoB) dwhoOre() RGB {
	return []RGB{hexc(0x4a4a50), hexc(0x4f9a80), hexc(0x9ad8f0), hexc(0xd8b04a)}[b.st]
}

func (b *fwoB) dwhoCrane(x, y, h, dx, dy float64) {
	m := b.m
	m.SetMat(MatPlank)
	base := v3(x, y, 0.05)
	top := v3(x, y, 0.05+h)
	m.Tube(base, top, 0.024, 6, b.wood)
	for _, d := range [][2]float64{{0.1, 0}, {-0.1, 0}, {0, 0.1}, {0, -0.1}} {
		m.Tube(base.Add(v3(d[0], d[1], 0)), base.Add(v3(0, 0, h*0.4)), 0.012, 4, b.wood.Scale(0.9))
	}
	tip := top.Add(v3(dx, dy, -h*0.08))
	back := top.Add(v3(-dx*0.35, -dy*0.35, -h*0.1))
	m.Tube(back, tip, 0.018, 5, b.wood)
	m.Tube(top.Add(v3(0, 0, 0.1)), tip, 0.005, 3, hexc(0x2a2620))
	m.Tube(top.Add(v3(0, 0, -0.02)), top.Add(v3(0, 0, 0.1)), 0.016, 5, b.wood)
	m.SetMat(MatPlank)
	ax := v3(-dy, dx, 0).Norm()
	m.LatheAxis(base.Add(v3(0, 0, h*0.3)).Sub(ax.Mul(0.03)), ax, 0.06, [][2]float64{{0, 0.07}, {1, 0.07}}, 10, b.wood.Scale(1.15), true)
	m.SetMat(MatFlat)
	hook := tip.Add(v3(0, 0, -h*0.45))
	m.Tube(tip, hook, 0.004, 3, hexc(0x2a2620))
	b.crate(hook.X, hook.Y, hook.Z-0.09, 0.045)
}

func (b *fwoB) dwhoBrazier(x, y, z float64) {
	m := b.m
	m.SetMat(MatCut)
	m.Lathe(x, y, z, 0.12, [][2]float64{{0, 0.04}, {0.2, 0.025}, {0.8, 0.02}, {1, 0.035}}, 6, b.stone, true)
	m.SetMat(MatMetal)
	m.Lathe(x, y, z+0.12, 0.05, [][2]float64{{0, 0.02}, {1, 0.055}}, 8, hexc(0x3a3a40), false)
	m.SetMat(MatFlat)
	m.GlowDot(b.glowC, v3(x, y, z+0.19), 0.035)
}

func (b *fwoB) dwhoDome(x, y, z, r float64, col RGB) float64 {
	m := b.m
	m.SetMat(MatMetal)
	m.Lathe(x, y, z, r*0.95, [][2]float64{{0, r}, {0.2, r * 0.97}, {0.45, r * 0.84}, {0.7, r * 0.6}, {0.9, r * 0.3}, {1, r * 0.06}}, 12, col, true)
	m.Lathe(x, y, z-0.01, 0.03, [][2]float64{{0, r * 1.05}, {1, r * 1.03}}, 12, b.trim, false)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		var pts []V3
		for _, q := range [][2]float64{{0, 1}, {0.2, 0.97}, {0.45, 0.84}, {0.7, 0.6}, {0.9, 0.3}, {1, 0.06}} {
			pts = append(pts, v3(x+math.Cos(a)*r*q[1]*1.01, y+math.Sin(a)*r*q[1]*1.01, z+r*0.95*q[0]))
		}
		m.TubePath(pts, 0.008, 0.006, 3, b.trim.Scale(0.9))
	}
	xpcSpike(m, v3(x, y, z+r*0.93), v3(x, y, z+r*0.95+0.14), 0.014, b.trim)
	return z + r*0.95 + 0.14
}

func (b *fwoB) dwhoHQ() {
	m, s, age, st := b.m, b.s, b.age, b.st
	race := []int{fwoHuman, fwoHuman, fwoElf, fwoDwarf}[st]
	stat := []RGB{hexc(0xb0aa9c), hexc(0x8ab0a0), hexc(0xe8e8e2), hexc(0x8a9094)}[st]
	b.base(0.48)
	if st == fwoSDwf {
		m.SetMat(MatRock)
		m.Lathe(-s*0.3, -s*0.28, 0.05, s*0.5, [][2]float64{{0, s * 0.3}, {0.35, s * 0.26}, {0.7, s * 0.15}, {1, s * 0.03}}, 7, hexc(0x62645f), true)
	}
	cx, cy, w, d := -s*0.14, -s*0.04, s*0.4, s*0.56
	if age >= 1 {
		b.hall2(cx, cy, w, d, s*0.2, s*0.16, 1, 1)
	} else {
		b.hall(cx, cy, w, d, s*0.22, 1, 1)
	}
	fx := cx + w/2
	b.dwhoSteps(fx+0.02, cy, s*0.16, 3)
	for _, dy := range []float64{-1, 1} {
		b.gatePosts(fx+s*0.07, cy+dy*s*0.1, cy+dy*s*0.1, s*0.16)
	}
	m.SetMat(ternMat(st == fwoSElf, MatMarble, MatPlank))
	m.Box(fx, cy-s*0.12, 0.05+s*0.16, fx+s*0.09, cy+s*0.12, 0.05+s*0.18, ternRGB(st == fwoSElf, b.wall, b.wood), b.roofC())
	if age == 0 {
		b.well(s*0.36, -s*0.2)
		b.barrel(s*0.1, -s*0.4, 0.05)
		b.crate(s*0.2, -s*0.4, 0.05, 0.05)
	}
	b.hall(s*0.2, s*0.3, s*0.34, s*0.26, s*(0.14+0.02*math.Min(1, float64(age))), 0, 1)
	b.bellTower(-s*0.34, s*0.34, s*0.075, s*(0.34+0.06*float64(age)))
	if age >= 1 {
		b.banner(fx+s*0.1, cy-s*0.2, 0.05, s*0.3)
	}
	if age >= 2 {
		b.hall(s*0.2, -s*0.36, s*0.3, s*0.2, s*0.14, 0, 0)
		b.banner(fx+s*0.1, cy+s*0.13, 0.05, s*0.3)
		switch st {
		case fwoSCat:
			for _, dy := range []float64{-0.17, 0.11} {
				fwoLionStatue(m, v3(s*0.3, cy+s*dy, 0.05), s*0.13, hexc(0x4f9a80))
			}
		case fwoSElf:
			m.SetMat(MatMarble)
			m.Lathe(s*0.36, cy, 0.05, 0.08, [][2]float64{{0, s * 0.07}, {1, s * 0.055}}, 8, b.stone, true)
			b.crystal(s*0.36, cy, 0.13, s*0.2, s*0.045, b.c.Glow)
		default:
			b.statue(s*0.37, cy-s*0.02, 0.05, s*0.22, race, ternStr(st == fwoSDwf, "hammer", "sword"), stat)
		}
	}
	if age >= 3 {
		e := s * 0.47
		b.tower(-s*0.4, -s*0.4, 0.05, s*0.06, s*0.34, true)
		b.lowWall(e, -s*0.24, e, cy-s*0.12, 0.12)
		b.lowWall(e, cy+s*0.12, e, s*0.16, 0.12)
		b.gatePosts(e, cy-s*0.12, cy+s*0.12, 0.26)
		b.dwhoBrazier(s*0.42, cy-s*0.17, 0.05)
		b.dwhoBrazier(s*0.42, cy+s*0.17, 0.05)
	}
}

func (b *fwoB) dwhoCastle() {
	m, s, age, st := b.m, b.s, b.age, b.st
	b.base(0.49)
	e := s * 0.38
	t := s * 0.035
	exu := s * (0.17 + 0.012*float64(age))
	b.dwhoCurtain(-e, -e-t, e, -e+t, 0.05, exu)
	b.dwhoCurtain(-e-t, -e, -e+t, e, 0.05, exu)
	b.dwhoCurtain(-e, e-t, e, e+t, 0.05, exu)
	b.dwhoCurtain(e-t, -e, e+t, -s*0.1, 0.05, exu)
	b.dwhoCurtain(e-t, s*0.1, e+t, e, 0.05, exu)
	b.dwhoStone(e-t, -s*0.1, e+t, s*0.1, 0.05+exu*0.72, 0.05+exu, b.stone)
	P, _ := b.plane(0, e-t, -s*0.1, e+t, s*0.1)
	b.door(P, s*0.1, 0.05, exu*0.7, s*0.16)
	kh := s * (0.26 + 0.04*float64(age))
	k := s * 0.2
	b.block(-k, -k, k, k, 0.05, kh, 1)
	b.corners(-k, -k, k, k, 0.05, kh)
	z := 0.05 + kh
	if age >= 2 {
		m.SetMat(MatMetal)
		m.Box(-k-0.03, -k-0.03, z-0.015, k+0.03, k+0.03, z+0.02, b.trim, b.stone.Scale(1.05))
		b.blockUp(-k*0.8, -k*0.8, k*0.8, k*0.8, z+0.02, s*0.13)
		z += 0.02 + s*0.13
		k *= 0.8
	}
	top := z + b.roofOn(-k, -k, k, k, z, 1, 0.95)
	for _, x := range []float64{-1, 1} {
		for _, y := range []float64{-1, 1} {
			if age == 0 && x < 0 {
				continue
			}
			b.tower(x*e, y*e, 0.05, s*0.075, exu+s*(0.12+0.02*float64(age)), x+y >= 0 || age >= 2)
		}
	}
	if age >= 2 {
		for _, y := range []float64{-1, 1} {
			b.tower(e+t*0.5, y*s*0.14, 0.05, s*0.05, exu+s*0.1, st != fwoSEmp || age >= 3)
		}
		b.banner(e+t+0.03, -s*0.24, 0.05+exu*0.4, s*0.26)
		b.banner(e+t+0.03, s*0.24, 0.05+exu*0.4, s*0.26)
	}
	if age >= 3 {
		m.Flag(0, 0, top-0.1, 0.34, b.c.PC)
		b.dwhoBrazier(s*0.3, -s*0.28, 0.05)
		b.dwhoBrazier(s*0.3, s*0.28, 0.05)
		b.rack(s*0.28, s*0.22, s*0.12)
	}
	b.barrel(s*0.3, -s*0.2, 0.05)
	b.crate(s*0.27, -s*0.12, 0.05, 0.05)
}

func (b *fwoB) dwhoAcademy() {
	m, s, age, st := b.m, b.s, b.age, b.st
	b.base(0.48)
	cx, cy, w, d := -s*0.12, -s*0.12, s*0.4, s*0.44
	if age >= 2 {
		b.hall2(cx, cy, w, d, s*0.19, s*0.14, 1, 1)
	} else {
		b.hall(cx, cy, w, d, s*0.22, 1, 1)
	}
	fx := cx + w/2
	ph := s * 0.17
	colc := ternRGB(st == fwoSCat, b.wood, ternRGB(st == fwoSDwf, b.stone, b.wall))
	m.SetMat(ternMat(st == fwoSCat, MatPaint, MatMarble))
	for i := 0; i < 4; i++ {
		y := cy - s*0.15 + s*0.1*float64(i)
		m.Lathe(fx+s*0.1, y, 0.05, ph, [][2]float64{{0, 0.034}, {0.06, 0.026}, {0.92, 0.022}, {1, 0.032}}, 8, colc, true)
	}
	b.dwhoSteps(fx+s*0.12, cy, s*0.3, 2)
	m.SetMat(MatCut)
	m.Box(fx, cy-s*0.18, 0.05+ph, fx+s*0.125, cy+s*0.18, 0.05+ph+0.035, b.stone.Scale(1.05), b.stone)
	rc, rm := b.roofLook()
	m.SetMat(rm)
	m.GableX(fx, cy-s*0.19, fx+s*0.135, cy+s*0.19, 0.05+ph+0.035, s*0.07, 0.01, rc, b.wall)
	m.SetMat(MatMetal)
	m.Stud(v3(fx+s*0.137, cy, 0.05+ph+0.035+s*0.03), v3(1, 0, 0), s*0.022, 0.006, b.trim)
	if age >= 1 {
		rx, ry, rr := s*0.14, s*0.28, s*0.15
		rh := s * (0.2 + 0.03*float64(age))
		m.SetMat(ternMat(st == fwoSEmp, MatStone, ternMat(st == fwoSDwf, MatCut, MatMarble)))
		m.Lathe(rx, ry, 0.05, rh, [][2]float64{{0, rr * 1.06}, {0.08, rr}, {0.9, rr}, {0.94, rr * 1.06}, {1, rr * 1.06}}, 12, ternRGB(st == fwoSEmp || st == fwoSDwf, b.stone, b.wall), true)
		m.SetMat(MatFlat)
		for i := 0; i < 5; i++ {
			a := -0.5 + float64(i)*0.52
			p := v3(rx+math.Cos(a)*rr*1.004, ry+math.Sin(a)*rr*1.004, 0.05+rh*0.3)
			tx, ty := -math.Sin(a)*0.03, math.Cos(a)*0.03
			win := []V3{p.Add(v3(-tx, -ty, 0)), p.Add(v3(tx, ty, 0)), p.Add(v3(tx, ty, rh*0.36)), p.Add(v3(0, 0, rh*0.46)), p.Add(v3(-tx, -ty, rh*0.36))}
			if age >= 2 {
				m.Glow(b.glowC.Scale(0.85), win...)
			} else {
				m.Face(b.win, win...)
			}
		}
		dc := hexc(0x5a9a8a)
		if st == fwoSElf || st == fwoSCat {
			dc = b.roofC()
		} else if st == fwoSDwf {
			dc = hexc(0xa8844a)
		}
		top := b.dwhoDome(rx, ry, 0.05+rh, rr*0.98, dc)
		if age >= 2 {
			m.SetMat(MatMetal)
			m.LatheAxis(v3(rx, ry, 0.05+rh+rr*0.5), v3(0.6, 0.3, 0.75).Norm(), rr*1.1, [][2]float64{{0, 0.03}, {0.85, 0.036}, {0.88, 0.046}, {1, 0.046}}, 8, b.trim, true)
			m.Torus(v3(rx, ry, top+0.1), v3(1, 0.4, 0), s*0.06, 0.006, 12, 4, b.trim)
			m.Torus(v3(rx, ry, top+0.1), v3(0, 1, 0.6), s*0.05, 0.006, 12, 4, b.trim)
			m.GlowDot(b.c.Glow, v3(rx, ry, top+0.1), s*0.02)
		}
	}
	if age >= 3 {
		b.hall(-s*0.3, s*0.3, s*0.26, s*0.24, s*0.15, 0, 2)
		b.statue(s*0.36, -s*0.36, 0.05, s*0.2, []int{fwoHuman, fwoHuman, fwoElf, fwoDwarf}[st], "staff0", []RGB{hexc(0xb0aa9c), hexc(0x8ab0a0), hexc(0xe8e8e2), hexc(0x8a9094)}[st])
	}
	m.SetMat(MatCut)
	m.Lathe(s*0.36, -s*0.1, 0.05, 0.1, [][2]float64{{0, 0.05}, {0.8, 0.04}, {1, 0.06}}, 8, b.stone, true)
	m.SetMat(MatMetal)
	m.Face(b.trim, v3(s*0.36-0.03, -s*0.1, 0.152), v3(s*0.36+0.03, -s*0.1, 0.152), v3(s*0.36-0.03, -s*0.1, 0.2))
	b.crate(s*0.12, -s*0.42, 0.05, 0.045)
	b.banner(s*0.42, s*0.06, 0.05, s*0.3)
}

func (b *fwoB) dwhoCollege() {
	m, s, age, st := b.m, b.s, b.age, b.st
	b.base(0.48)
	b.hall(-s*0.2, -s*0.16, s*0.34, s*0.4, s*0.18, 1, 1)
	tx, ty, tr := s*0.14, s*0.18, s*0.12
	th := s * (0.36 + 0.1*float64(age))
	top := b.tower(tx, ty, 0.05, tr, th, age >= 1)
	if st == fwoSDwf {
		b.chimney(-s*0.3, s*0.02, 0.05+s*0.18, s*(0.3+0.04*float64(age)), s*0.04)
		m.SetMat(MatMetal)
		gear := func(c V3, ax V3, r float64) {
			m.LatheAxis(c.Sub(ax.Mul(0.015)), ax, 0.03, [][2]float64{{0, r * 0.8}, {1, r * 0.8}}, 12, hexc(0x8a6a3c), true)
			f := FrameAlong(c, c.Add(ax), v3(0, 0, 1))
			for i := 0; i < 10; i++ {
				a := float64(i) / 10 * 2 * math.Pi
				m.BevelBox(f.At(0, math.Cos(a)*r*0.9, math.Sin(a)*r*0.9).Roll(a), 0.014, r*0.12, r*0.12, 0.003, hexc(0x8a6a3c), hexc(0xa8844a))
			}
			m.LatheAxis(c.Sub(ax.Mul(0.025)), ax, 0.05, [][2]float64{{0, r * 0.2}, {1, r * 0.2}}, 6, hexc(0x3a3a40), true)
		}
		gear(v3(-s*0.03+0.012, -s*0.2, 0.05+s*0.2), v3(1, 0, 0), s*0.075)
		if age >= 1 {
			gear(v3(-s*0.03+0.012, -s*0.08, 0.05+s*0.26), v3(1, 0, 0), s*0.05)
			P := b.dwhoPal()
			dtBPipe(m, P, []V3{v3(-s*0.3, s*0.07, 0.05+s*0.3), v3(-s*0.1, s*0.07, 0.05+s*0.3), v3(-s*0.1, s*0.07, 0.05+s*0.4), v3(tx-tr, ty, 0.05+s*0.4)}, 0.02, hexc(0xa8844a))
		}
		if age >= 2 {
			b.anvil(s*0.3, -s*0.3)
			dtBTank(m, b.dwhoPal(), s*0.34, -s*0.1, 0.05, s*0.06, s*0.16, hexc(0x8a6a3c))
		}
	}
	if age >= 1 {
		b.crystal(tx, ty, top-0.02, s*0.16, s*0.05, b.c.Glow)
	}
	if age >= 2 {
		m.SetMat(MatMetal)
		m.Torus(v3(tx, ty, top+s*0.07), v3(0.3, 0.1, 1), s*0.1, 0.008, 12, 4, b.trim)
		m.Torus(v3(tx, ty, 0.05+th*0.6), v3(0, 0, 1), tr*1.12, 0.012, 12, 4, b.trim)
		t2x, t2y := s*0.36, -s*0.2
		h2 := th * 0.62
		b.tower(t2x, t2y, 0.05, s*0.06, h2, true)
		a, e := v3(tx+tr*0.4, ty-tr*0.8, 0.05+h2*0.8), v3(t2x-s*0.03, t2y+s*0.05, 0.05+h2*0.8)
		m.SetMat(ternMat(st == fwoSElf, MatMarble, MatCut))
		mid := lerp3(a, e, 0.5).Add(v3(0, 0, 0.04))
		m.TubePath([]V3{a, mid, e}, 0.024, 0.024, 5, ternRGB(st == fwoSElf, b.wall, b.stone))
		m.TubePath([]V3{a.Add(v3(0, 0, 0.05)), mid.Add(v3(0, 0, 0.05)), e.Add(v3(0, 0, 0.05))}, 0.006, 0.006, 3, b.trim)
	}
	if age >= 3 {
		b.tower(-s*0.36, s*0.36, 0.05, s*0.055, th*0.5, true)
		m.SetMat(MatFlat)
		c := v3(s*0.3, s*0.42, 0.058)
		_ = c
		m.SetMat(MatMetal)
		m.Torus(v3(s*0.33, -s*0.38, 0.06), v3(0, 0, 1), s*0.07, 0.006, 14, 3, b.trim)
		m.SetMat(MatFlat)
		m.GlowDot(b.c.Glow, v3(s*0.33, -s*0.38, 0.14), s*0.03)
		for i := 0; i < 3; i++ {
			a := float64(i)*2.1 + 0.4
			p := v3(tx+math.Cos(a)*tr*1.6, ty+math.Sin(a)*tr*1.6, top+s*0.02*float64(i))
			m.SetMat(MatCrystal)
			m.Lathe(p.X, p.Y, p.Z, s*0.07, [][2]float64{{0, 0.004}, {0.4, s * 0.02}, {1, 0.004}}, 5, b.c.Glow, true)
		}
	}
	b.banner(s*0.42, s*0.4, 0.05, s*0.3)
	b.dwhoBrazier(s*0.02, -s*0.42, 0.05)
}

func (b *fwoB) dwhoAirfield() {
	m, s, age, st := b.m, b.s, b.age, b.st
	b.base(0.48)
	b.hall(-s*0.26, -s*0.14, s*0.3, s*0.5, s*0.2, 1, 0)
	P, L := b.plane(0, -s*0.41, -s*0.39, -s*0.11, s*0.11)
	m.SetMat(MatFlat)
	m.Face(hexc(0x16161a), P(L*0.25, 0.05, 0.012), P(L*0.75, 0.05, 0.012), P(L*0.75, s*0.13, 0.012), P(L*0.5, s*0.17, 0.012), P(L*0.25, s*0.13, 0.012))
	m.SetMat(MatPlank)
	b.quad(P, L*0.22, 0.05, L*0.25, s*0.14, 0.016, b.wood)
	b.quad(P, L*0.75, 0.05, L*0.78, s*0.14, 0.016, b.wood)
	dx0, dy0, dx1, dy1 := s*0.0, -s*0.42, s*0.42, -s*0.02
	if st == fwoSDwf {
		m.SetMat(MatCut)
		m.Lathe(s*0.22, -s*0.22, 0.05, 0.05, [][2]float64{{0, s * 0.21}, {1, s * 0.2}}, 12, b.stone.Scale(0.85), true)
		m.SetMat(MatMetal)
		m.Torus(v3(s*0.22, -s*0.22, 0.102), v3(0, 0, 1), s*0.17, 0.008, 16, 3, b.trim)
		m.SetMat(MatFlat)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			p := v3(s*0.22+math.Cos(a)*s*0.1, -s*0.22+math.Sin(a)*s*0.1, 0.103)
			m.Glow(b.glowC, p.Add(v3(0.02, 0, 0)), p.Add(v3(0, 0.03, 0)), p.Add(v3(-0.02, 0, 0)), p.Add(v3(0, -0.03, 0)))
		}
	} else {
		m.SetMat(MatPlank)
		for i := 0; i < 6; i++ {
			x := dx0 + (dx1-dx0)*float64(i)/6
			m.Box(x+0.004, dy0, 0.05, x+(dx1-dx0)/6-0.004, dy1, 0.1, hexc(0x7a5c3c).Scale(0.92+0.14*dtHash(i, 1)), hexc(0x9a7a52).Scale(0.92+0.14*dtHash(i, 1)))
		}
		m.SetMat(MatFlat)
		m.Face(b.c.PC, v3(dx0+s*0.12, dy0+s*0.12, 0.102), v3(dx1-s*0.12, dy0+s*0.12, 0.102), v3(dx1-s*0.12, dy1-s*0.12, 0.102), v3(dx0+s*0.12, dy1-s*0.12, 0.102))
		m.Face(hexc(0x9a7a52), v3(dx0+s*0.14, dy0+s*0.14, 0.103), v3(dx1-s*0.14, dy0+s*0.14, 0.103), v3(dx1-s*0.14, dy1-s*0.14, 0.103), v3(dx0+s*0.14, dy1-s*0.14, 0.103))
	}
	tx, ty := s*0.14, s*0.24
	h := s * (0.46 + 0.07*float64(age))
	switch st {
	case fwoSEmp, fwoSElf:
		b.tower(tx, ty, 0.05, s*0.11, h, false)
		z := 0.05 + h
		m.SetMat(MatPlank)
		for i := 0; i < 4+age; i++ {
			a := float64(i)*2*math.Pi/float64(4+age) + 0.5
			p := v3(tx+math.Cos(a)*s*0.28, ty+math.Sin(a)*s*0.28, z-s*0.03)
			m.Tube(v3(tx, ty, z-s*0.1), p, 0.014, 5, b.wood)
			m.Tube(p.Add(v3(-math.Sin(a)*0.06, math.Cos(a)*0.06, 0)), p.Add(v3(math.Sin(a)*0.06, -math.Cos(a)*0.06, 0)), 0.01, 4, b.wood)
		}
		m.SetMat(MatThatch)
		m.Lathe(tx, ty, z+0.05, s*0.07, [][2]float64{{0, s * 0.1}, {0.5, s * 0.16}, {1, s * 0.15}}, 12, hexc(0x8a7a4a), false)
		m.Lathe(tx, ty, z+0.05, 0.02, [][2]float64{{0, s * 0.11}, {1, s * 0.11}}, 12, hexc(0x6a5a3a), true)
		for i := 0; i < 14; i++ {
			a := float64(i) * 0.47
			p := v3(tx+math.Cos(a)*s*0.15, ty+math.Sin(a)*s*0.15, z+0.05+s*0.06)
			m.Tube(p, p.Add(v3(math.Cos(a+1)*0.1, math.Sin(a+1)*0.1, 0.03)), 0.006, 3, hexc(0x6a5a3a))
		}
		m.SetMat(MatCeramic)
		for i := 0; i < 2+age/2; i++ {
			m.Lathe(tx+s*0.04*float64(i-1), ty+s*0.02*float64(i%2), z+0.07, s*0.06, [][2]float64{{0, 0.004}, {0.35, s * 0.026}, {0.75, s * 0.02}, {1, 0.004}}, 8, hexc(0xe8e0d0), true)
		}
		if age >= 2 {
			m.SetMat(MatPlank)
			p := v3(s*0.4, s*0.4, 0.05)
			m.Tube(p, p.Add(v3(0, 0, s*0.34)), 0.02, 5, b.wood)
			m.Tube(p.Add(v3(-0.12, 0.12, s*0.32)), p.Add(v3(0.1, -0.1, s*0.32)), 0.014, 5, b.wood)
		}
	case fwoSCat:
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.SetMat(MatPaint)
			m.Cylinder(tx+d[0]*s*0.1, ty+d[1]*s*0.1, 0.05, h, 0.026, 8, b.wood)
		}
		m.Box(tx-s*0.12, ty-s*0.12, 0.05+h-0.04, tx+s*0.12, ty+s*0.12, 0.05+h, b.wood, b.trim)
		m.SetMat(MatTile)
		m.CurvedHip(tx-s*0.14, ty-s*0.14, tx+s*0.14, ty+s*0.14, 0.05+h, s*0.1, 0.1, b.roofC())
		xpcSpike(m, v3(tx, ty, 0.05+h+s*0.09), v3(tx, ty, 0.05+h+s*0.17), 0.016, b.trim)
		m.SetMat(MatCloth)
		lz := 0.05 + h*0.36
		m.Lathe(tx, ty, lz, h*0.42, [][2]float64{{0, s * 0.03}, {0.2, s * 0.075}, {0.5, s * 0.09}, {0.8, s * 0.075}, {1, s * 0.03}}, 12, hexc(0xe0a050), true)
		m.SetMat(MatPaint)
		for _, zz := range []float64{0, 1} {
			m.Lathe(tx, ty, lz+zz*h*0.42-0.01, 0.02, [][2]float64{{0, s * 0.034}, {1, s * 0.034}}, 10, b.wood, true)
		}
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xffd070), v3(tx, ty, lz+h*0.21), s*0.045)
		m.Tube(v3(tx, ty, lz+h*0.42), v3(tx, ty, 0.05+h-0.04), 0.005, 3, hexc(0x2a2a2a))
		m.Tube(v3(tx, ty, lz), v3(tx, ty, 0.1), 0.004, 3, hexc(0x2a2a2a))
	case fwoSDwf:
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.SetMat(MatMetal)
			m.Tube(v3(tx+d[0]*s*0.14, ty+d[1]*s*0.14, 0.05), v3(tx+d[0]*s*0.05, ty+d[1]*s*0.05, 0.05+h), 0.022, 6, hexc(0x5a5c62))
			m.Tube(v3(tx+d[0]*s*0.11, ty+d[1]*s*0.11, 0.05+h*0.33), v3(tx-d[1]*s*0.11, ty+d[0]*s*0.11, 0.05+h*0.33), 0.012, 4, hexc(0x4a4c52))
			m.Tube(v3(tx+d[0]*s*0.08, ty+d[1]*s*0.08, 0.05+h*0.66), v3(tx-d[1]*s*0.08, ty+d[0]*s*0.08, 0.05+h*0.66), 0.012, 4, hexc(0x4a4c52))
		}
		m.BevelBox(WorldFrame().At(tx, ty, 0.05+h+0.02), s*0.08, s*0.08, 0.025, 0.008, hexc(0x5a5c62), b.trim)
		ez := 0.05 + h + 0.05 + s*0.08
		m.Sphere(tx, ty, ez, s*0.085, 12, b.roofC())
		m.Torus(v3(tx, ty, ez), v3(0, 0, 1), s*0.087, 0.012, 14, 4, b.trim)
		m.Torus(v3(tx, ty, ez), v3(1, 0, 0), s*0.087, 0.01, 14, 4, b.trim)
		m.SetMat(MatFlat)
		m.GlowDot(b.c.Glow, v3(tx+s*0.085, ty, ez), s*0.025)
		m.GlowDot(b.c.Glow, v3(tx, ty+s*0.085, ez), s*0.025)
		P := b.dwhoPal()
		dtBTank(m, P, s*0.4, s*0.36, 0.05, s*0.045, s*0.14, hexc(0x8a6a3c))
		if age >= 2 {
			dtBTank(m, P, s*0.4, s*0.22, 0.05, s*0.045, s*0.14, hexc(0x8a6a3c))
		}
	}
	m.SetMat(MatPaint)
	wp := v3(s*0.43, -s*0.44, 0.05)
	m.Tube(wp, wp.Add(v3(0, 0, s*0.3)), 0.01, 5, b.wood)
	m.SetMat(MatCloth)
	wt := wp.Add(v3(0, 0, s*0.3))
	m.Face(b.c.PC, wt, wt.Add(v3(-0.04, 0.16, -0.02)), wt.Add(v3(-0.03, 0.15, -0.06)), wt.Add(v3(0, 0, -0.07)))
	if age >= 1 {
		b.barrel(s*0.04, s*0.42, 0.05)
		b.crate(-s*0.06, s*0.42, 0.05, 0.05)
		b.hay(s*0.38, s*0.04, 2)
	}
	if age >= 3 {
		b.hall(-s*0.28, s*0.32, s*0.26, s*0.22, s*0.14, 0, 1)
		b.banner(s*0.02, -s*0.46, 0.05, s*0.3)
	}
}

func (b *fwoB) dwhoLumber() {
	m, s, age := b.m, b.s, b.age
	b.base(0.47)
	b.yard(-s*0.44, -s*0.44, s*0.44, s*0.44, hexc(0x6e5a3e))
	b.lean(-s*0.42, -s*0.06, -s*0.06, s*0.4, s*0.2, s*0.3)
	m.SetMat(MatPlank)
	m.Box(-s*0.43, -s*0.06, 0.05, -s*0.4, s*0.4, s*0.3, b.wood.Scale(1.1), b.wood)
	for _, y := range []float64{0.06, 0.28} {
		m.Box(-s*0.3, s*y-0.02, 0.05, -s*0.16, s*y+0.02, 0.05+s*0.07, b.wood, b.wood.Scale(1.2))
	}
	m.SetMat(MatLog)
	m.LatheAxis(v3(-s*0.23, s*0.0, 0.05+s*0.1), v3(0, 1, 0), s*0.36, [][2]float64{{0, s * 0.035}, {1, s * 0.032}}, 10, hexc(0x9a7a4a), true)
	m.SetMat(MatPlank)
	fz := 0.05 + s*0.26
	m.Tube(v3(-s*0.3, s*0.17, 0.05), v3(-s*0.3, s*0.17, fz), 0.012, 4, b.wood)
	m.Tube(v3(-s*0.16, s*0.17, 0.05), v3(-s*0.16, s*0.17, fz), 0.012, 4, b.wood)
	m.Tube(v3(-s*0.3, s*0.17, fz), v3(-s*0.16, s*0.17, fz), 0.012, 4, b.wood)
	m.SetMat(MatMetal)
	m.Face(hexc(0xb8bcc0), v3(-s*0.235, s*0.17, 0.05+s*0.04), v3(-s*0.225, s*0.17, 0.05+s*0.04), v3(-s*0.225, s*0.17, fz), v3(-s*0.235, s*0.17, fz))
	for i := 0; i < 6; i++ {
		z := 0.05 + s*0.05 + (fz-0.05-s*0.06)*float64(i)/6
		m.Face(hexc(0xd0d4d8), v3(-s*0.225, s*0.17, z), v3(-s*0.21, s*0.17, z+0.012), v3(-s*0.225, s*0.17, z+0.024))
	}
	b.dwhoLogs(s*0.04, -s*0.4, s*0.36, s*0.04, 3+age/2)
	m.SetMat(MatLog)
	m.Lathe(s*0.3, s*0.34, 0.05, 0.09, [][2]float64{{0, 0.07}, {0.2, 0.058}, {1, 0.055}}, 10, hexc(0x7a5a3a), false)
	m.SetMat(MatFlat)
	m.Lathe(s*0.3, s*0.34, 0.14, 0.003, [][2]float64{{0, 0.055}, {1, 0.05}}, 10, hexc(0xc8a878), true)
	m.SetMat(MatPlank)
	m.Tube(v3(s*0.3, s*0.34, 0.15), v3(s*0.3+0.1, s*0.34+0.03, 0.29), 0.008, 4, b.wood.Scale(1.2))
	m.SetMat(MatMetal)
	m.Face(hexc(0xb0b4b8), v3(s*0.3-0.03, s*0.34-0.01, 0.145), v3(s*0.3+0.03, s*0.34+0.01, 0.145), v3(s*0.3+0.035, s*0.34+0.01, 0.2), v3(s*0.3-0.01, s*0.34, 0.2))
	m.SetMat(MatLog)
	for i := 0; i < 4; i++ {
		for j := 0; j < 3-i/2; j++ {
			m.LatheAxis(v3(s*0.12, s*0.2+0.045*float64(j), 0.07+0.04*float64(i)), v3(1, 0, 0), 0.13, [][2]float64{{0, 0.02}, {1, 0.02}}, 6, hexc(0x8a6a44).Scale(0.9+0.2*dtHash(i, j)), true)
		}
	}
	if age >= 1 {
		b.hall(-s*0.26, -s*0.28, s*0.3, s*0.24, s*0.15, 0, 1)
		b.dwhoPlanks(s*0.1, s*0.0, s*0.26, s*0.08, 4+age)
	}
	if age >= 2 {
		b.waterWheel(-s*0.26, s*0.445-0.06, s*0.11)
	}
	if age >= 3 {
		b.dwhoCrane(s*0.4, s*0.12, s*0.36, -s*0.14, s*0.02)
		b.scaled(s*0.36, -s*0.06, 1.25, func() {
			b.cart(s*0.36, -s*0.06)
		})
		b.dwhoPlanks(s*0.1, s*0.1, s*0.26, s*0.08, 5)
	}
}

func (b *fwoB) dwhoMine() {
	m, s, age, st := b.m, b.s, b.age, b.st
	b.base(0.47)
	ore := b.dwhoOre()
	rock := hexc(0x6e706c)
	m.SetMat(MatRock)
	k := 1 + 0.06*float64(age)
	m.Lathe(-s*0.18, -s*0.12, 0.05, s*0.46*k, [][2]float64{{0, s * 0.3}, {0.25, s * 0.28}, {0.5, s * 0.2}, {0.8, s * 0.12}, {1, s * 0.03}}, 7, rock, true)
	m.Lathe(-s*0.3, s*0.2, 0.05, s*0.3*k, [][2]float64{{0, s * 0.16}, {0.4, s * 0.14}, {0.8, s * 0.07}, {1, s * 0.02}}, 6, rock.Scale(0.92), true)
	m.Lathe(s*0.0, -s*0.36, 0.05, s*0.22, [][2]float64{{0, s * 0.11}, {0.5, s * 0.09}, {1, s * 0.02}}, 6, rock.Scale(1.06), true)
	for i := 0; i < 5; i++ {
		a := 0.2 + float64(i)*0.5
		p := v3(-s*0.18+math.Cos(a)*s*0.22, -s*0.12+math.Sin(a)*s*0.22, 0.05+s*(0.14+0.05*float64(i%3)))
		m.SetMat(MatCrystal)
		m.Lathe(p.X, p.Y, p.Z, s*0.05, [][2]float64{{0, 0.004}, {0.4, s * 0.02}, {1, 0.003}}, 5, ore, true)
	}
	px := s * 0.1
	adit := func(y, w, h float64) {
		m.SetMat(MatFlat)
		m.Face(hexc(0x101012), v3(px, y-w/2, 0.05), v3(px, y+w/2, 0.05), v3(px, y+w/2, 0.05+h), v3(px, y-w/2, 0.05+h))
		m.SetMat(MatPlank)
		m.Box(px-0.02, y-w/2-0.04, 0.05, px+0.04, y-w/2, 0.05+h, b.wood, b.wood.Scale(1.2))
		m.Box(px-0.02, y+w/2, 0.05, px+0.04, y+w/2+0.04, 0.05+h, b.wood, b.wood.Scale(1.2))
		m.Box(px-0.02, y-w/2-0.07, 0.05+h, px+0.05, y+w/2+0.07, 0.05+h+0.05, b.wood.Scale(1.1), b.wood.Scale(1.3))
		m.SetMat(MatRock)
		m.Box(px-0.06, y-w/2-0.1, 0.05, px-0.02, y+w/2+0.1, 0.05+h+0.1, rock.Scale(0.9), rock)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xffc060), v3(px+0.05, y+w/2+0.02, 0.05+h*0.8), 0.022)
	}
	adit(-s*0.14, s*0.17, s*0.2)
	m.SetMat(MatMetal)
	for _, dy := range []float64{-0.035, 0.035} {
		m.Tube(v3(px, -s*0.14+dy, 0.062), v3(s*0.44, -s*0.14+dy, 0.062), 0.007, 4, hexc(0x4a4a50))
	}
	m.SetMat(MatPlank)
	for i := 0; i < 7; i++ {
		x := px + 0.03 + (s*0.44-px-0.03)*float64(i)/7
		m.Box(x, -s*0.14-0.055, 0.05, x+0.025, -s*0.14+0.055, 0.058, b.wood.Scale(0.8), b.wood)
	}
	cartAt := func(x float64) {
		m.SetMat(MatPlank)
		m.Extrude(Frame{v3(x, -s*0.14, 0.085), v3(1, 0, 0), v3(0, 0, 1), v3(0, -1, 0)}, [][2]float64{{-0.06, 0}, {0.06, 0}, {0.08, 0.085}, {-0.08, 0.085}}, -0.05, 0.05, 0.006, hexc(0x6a4a30), hexc(0x7a5a3a))
		m.SetMat(MatMetal)
		for _, dx := range []float64{-0.04, 0.04} {
			for _, dy := range []float64{-0.052, 0.052} {
				m.LatheAxis(v3(x+dx, -s*0.14+dy-0.006, 0.085), v3(0, 1, 0), 0.012, [][2]float64{{0, 0.024}, {1, 0.024}}, 8, hexc(0x3a3a40), true)
			}
		}
		m.SetMat(MatRock)
		m.Lathe(x, -s*0.14, 0.165, 0.045, [][2]float64{{0, 0.06}, {1, 0.015}}, 6, ore, true)
	}
	cartAt(s * 0.3)
	b.dwhoPile(s*0.34, s*0.08, s*0.085, ore)
	b.dwhoPile(s*0.4, -s*0.36, s*0.06, rock.Scale(0.8))
	m.SetMat(MatPlank)
	m.Tube(v3(s*0.16, s*0.0, 0.05), v3(s*0.13, s*0.02, 0.3), 0.008, 4, b.wood.Scale(1.2))
	m.SetMat(MatMetal)
	m.TubePath([]V3{v3(s*0.13-0.07, s*0.02, 0.27), v3(s*0.13, s*0.02, 0.31), v3(s*0.13+0.07, s*0.02, 0.27)}, 0.008, 0.004, 4, hexc(0x8a8e94))
	if age >= 1 {
		hx, hy, hh := s*0.26, s*0.3, s*(0.36+0.05*float64(age))
		m.SetMat(MatPlank)
		for _, d := range []float64{-1, 1} {
			m.Tube(v3(hx+d*s*0.1, hy-s*0.06, 0.05), v3(hx, hy-s*0.06, 0.05+hh), 0.018, 5, b.wood)
			m.Tube(v3(hx+d*s*0.1, hy+s*0.06, 0.05), v3(hx, hy+s*0.06, 0.05+hh), 0.018, 5, b.wood)
			m.Tube(v3(hx+d*s*0.055, hy-s*0.06, 0.05+hh*0.45), v3(hx+d*s*0.055, hy+s*0.06, 0.05+hh*0.45), 0.012, 4, b.wood.Scale(0.9))
		}
		m.Tube(v3(hx, hy-s*0.08, 0.05+hh), v3(hx, hy+s*0.08, 0.05+hh), 0.016, 5, b.wood)
		m.SetMat(MatMetal)
		m.Torus(v3(hx, hy, 0.05+hh), v3(0, 1, 0), s*0.06, 0.01, 12, 4, hexc(0x4a4a50))
		for i := 0; i < 4; i++ {
			a := float64(i) * math.Pi / 4
			m.Tube(v3(hx-math.Cos(a)*s*0.06, hy, 0.05+hh-math.Sin(a)*s*0.06), v3(hx+math.Cos(a)*s*0.06, hy, 0.05+hh+math.Sin(a)*s*0.06), 0.005, 3, hexc(0x4a4a50))
		}
		m.SetMat(MatFlat)
		m.Tube(v3(hx+s*0.06, hy, 0.05+hh), v3(hx+s*0.06, hy, 0.07), 0.004, 3, hexc(0x2a2620))
		m.SetMat(MatCut)
		m.Lathe(hx+s*0.03, hy, 0.05, 0.05, [][2]float64{{0, s * 0.07}, {1, s * 0.065}}, 8, b.stone.Scale(0.8), false)
		m.SetMat(MatFlat)
		m.Lathe(hx+s*0.03, hy, 0.09, 0.004, [][2]float64{{0, s * 0.055}, {1, s * 0.055}}, 8, hexc(0x0c0c0e), true)
		b.hall(-s*0.02, s*0.36, s*0.26, s*0.16, s*0.13, 0, 1)
	}
	if age >= 2 {
		cartAt(s * 0.16)
		m.SetMat(MatPlank)
		a, e := v3(s*0.08, s*0.14, 0.05+s*0.2), v3(s*0.3, s*0.1, 0.05+s*0.07)
		m.TubePath([]V3{a, e}, 0.03, 0.03, 4, b.wood.Scale(1.2))
		m.Tube(v3(s*0.14, s*0.13, 0.05), v3(s*0.14, s*0.13, 0.05+s*0.16), 0.01, 4, b.wood)
		m.Tube(v3(s*0.24, s*0.11, 0.05), v3(s*0.24, s*0.11, 0.05+s*0.1), 0.01, 4, b.wood)
	}
	if age >= 3 {
		px = s * 0.0
		adit(s*0.14, s*0.12, s*0.15)
		b.scaled(s*0.38, -s*0.3, 1.2, func() {
			b.cart(s*0.38, -s*0.3)
		})
		if st == fwoSDwf {
			b.statue(s*0.42, s*0.42, 0.05, s*0.18, fwoDwarf, "pick", hexc(0x8a9094))
		}
	}
}

func (b *fwoB) dwhoMill() {
	m, s, age, st := b.m, b.s, b.age, b.st
	b.base(0.47)
	switch st {
	case fwoSEmp, fwoSElf:
		tx, ty, r := s*0.08, s*0.1, s*0.16
		h := s * (0.42 + 0.05*float64(age))
		fva := ternRGB(st == fwoSEmp, b.stone, b.wall)
		m.SetMat(ternMat(st == fwoSEmp, MatStone, MatMarble))
		m.Lathe(tx, ty, 0.05, h, [][2]float64{{0, r * 1.08}, {0.05, r}, {0.4, r * 0.86}, {0.94, r * 0.66}, {0.96, r * 0.74}, {1, r * 0.74}}, 12, fva, true)
		m.SetMat(MatFlat)
		for i := 1; i < 6; i++ {
			u := float64(i) / 6.4
			rr := r * (1 - 0.36*u) * 1.006
			m.Lathe(tx, ty, 0.05+h*u, 0.006, [][2]float64{{0, rr}, {1, rr}}, 12, fva.Scale(0.7), false)
		}
		m.SetMat(MatPlank)
		m.Lathe(tx, ty, 0.05+h*0.4, 0.02, [][2]float64{{0, r * 1.25}, {1, r * 1.25}}, 12, b.wood, true)
		for i := 0; i < 12; i++ {
			a := float64(i) / 12 * 2 * math.Pi
			p := v3(tx+math.Cos(a)*r*1.22, ty+math.Sin(a)*r*1.22, 0.05+h*0.4)
			m.Tube(p, p.Add(v3(0, 0, 0.07)), 0.006, 3, b.wood)
		}
		m.Torus(v3(tx, ty, 0.05+h*0.4+0.07), v3(0, 0, 1), r*1.22, 0.006, 12, 3, b.wood)
		P, L := b.plane(0, tx-r, ty-r*0.5, tx+r*1.03, ty+r*0.5)
		b.door(P, L/2, 0.05, s*0.13, s*0.08)
		m.SetMat(MatFlat)
		for _, zz := range []float64{0.55, 0.78} {
			rr := r * (1 - 0.36*zz) * 1.01
			for _, a := range []float64{0.1, 1.45} {
				p := v3(tx+math.Cos(a)*rr, ty+math.Sin(a)*rr, 0.05+h*zz)
				ux, uy := -math.Sin(a)*0.022, math.Cos(a)*0.022
				if age >= 2 {
					m.Glow(b.glowC.Scale(0.8), p.Add(v3(-ux, -uy, 0)), p.Add(v3(ux, uy, 0)), p.Add(v3(ux, uy, 0.07)), p.Add(v3(-ux, -uy, 0.07)))
				} else {
					m.Face(b.win, p.Add(v3(-ux, -uy, 0)), p.Add(v3(ux, uy, 0)), p.Add(v3(ux, uy, 0.07)), p.Add(v3(-ux, -uy, 0.07)))
				}
			}
		}
		rc, rm := b.roofLook()
		m.SetMat(rm)
		z := 0.05 + h
		m.Lathe(tx, ty, z, r*1.1, [][2]float64{{0, r * 0.84}, {0.3, r * 0.7}, {0.7, r * 0.36}, {1, 0.01}}, 12, rc, true)
		xpcSpike(m, v3(tx, ty, z+r*1.05), v3(tx, ty, z+r*1.1+0.1), 0.012, b.trim)
		hub := v3(tx+r*0.9, ty, z+r*0.2)
		m.SetMat(MatPlank)
		m.Tube(v3(tx, ty, z+r*0.2), hub.Add(v3(0.03, 0, 0)), 0.022, 6, b.wood)
		m.LatheAxis(hub, v3(1, 0, 0), 0.05, [][2]float64{{0, 0.04}, {1, 0.03}}, 8, b.wood.Scale(0.8), true)
		Lw := s * 0.4
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + 0.42
			d := v3(0, math.Cos(a), math.Sin(a))
			sd := v3(0, -math.Sin(a), math.Cos(a))
			q := hub.Add(v3(0.03, 0, 0))
			m.SetMat(MatPlank)
			m.Tube(q, q.Add(d.Mul(Lw)), 0.011, 4, b.wood)
			w := s * 0.085
			m.Tube(q.Add(d.Mul(Lw*0.2)).Add(sd.Mul(w)), q.Add(d.Mul(Lw)).Add(sd.Mul(w)), 0.006, 3, b.wood)
			for j := 0; j <= 5; j++ {
				u := Lw * (0.2 + 0.8*float64(j)/5)
				m.Tube(q.Add(d.Mul(u)), q.Add(d.Mul(u)).Add(sd.Mul(w)), 0.005, 3, b.wood)
			}
			m.SetMat(MatCloth)
			m.Face(hexc(0xe6dec6), q.Add(d.Mul(Lw*0.22)).Add(v3(-0.004, 0, 0)), q.Add(d.Mul(Lw*0.98)).Add(v3(-0.004, 0, 0)), q.Add(d.Mul(Lw*0.98)).Add(sd.Mul(w*0.96)).Add(v3(-0.004, 0, 0)), q.Add(d.Mul(Lw*0.22)).Add(sd.Mul(w*0.96)).Add(v3(-0.004, 0, 0)))
		}
		m.SetMat(MatPlank)
		m.Tube(v3(tx-r*0.6, ty, z+r*0.1), v3(tx-r*2.0, ty, 0.3), 0.012, 4, b.wood)
		if age >= 1 {
			b.hall(-s*0.26, -s*0.26, s*0.3, s*0.3, s*0.15, 0, 1)
		}
	case fwoSCat:
		b.hall(-s*0.2, -s*0.02, s*0.34, s*0.5, s*(0.2+0.015*float64(age)), 1, 1)
		m.SetMat(MatCut)
		m.Box(-s*0.44, s*0.3, 0.05, s*0.44, s*0.44, 0.075, b.stone.Scale(0.85), b.stone)
		m.SetMat(MatFlat)
		m.Face(hexc(0x3a7a9a), v3(-s*0.43, s*0.32, 0.077), v3(s*0.43, s*0.32, 0.077), v3(s*0.43, s*0.42, 0.077), v3(-s*0.43, s*0.42, 0.077))
		b.waterWheel(-s*0.12, s*0.37, s*(0.15+0.01*float64(age)))
		b.lean(-s*0.02, -s*0.36, s*0.3, -s*0.06, s*0.15, s*0.2)
		m.SetMat(MatCut)
		m.Lathe(s*0.14, -s*0.2, 0.05, 0.08, [][2]float64{{0, 0.07}, {1, 0.08}}, 8, b.stone, false)
		m.SetMat(MatPlank)
		m.Tube(v3(s*0.14, -s*0.2, 0.2), v3(s*0.14, -s*0.2, 0.09), 0.02, 5, b.wood.Scale(0.7))
		m.Tube(v3(s*0.0, -s*0.2, 0.16), v3(s*0.16, -s*0.2, 0.21), 0.014, 4, b.wood.Scale(0.7))
		m.SetMat(MatThatch)
		for i := 0; i < 3+age; i++ {
			m.Lathe(s*(0.3+0.05*float64(i%2)), s*(-0.36+0.1*float64(i)), 0.05, 0.16, [][2]float64{{0, 0.05}, {0.6, 0.03}, {0.7, 0.02}, {1, 0.05}}, 7, hexc(0xc8b060), true)
		}
	case fwoSDwf:
		b.hall(-s*0.22, -s*0.1, s*0.32, s*0.46, s*0.2, 1, 1)
		for i := 0; i < 1+min(age, 2); i++ {
			x, y := s*(0.2+0.0*float64(i)), s*(0.3-0.26*float64(i))
			top := b.tower(x, y, 0.05, s*0.1, s*(0.3+0.04*float64(age)), true)
			_ = top
		}
		b.waterWheel(-s*0.22, s*0.39, s*0.13)
		m.SetMat(MatCut)
		m.Lathe(s*0.3, -s*0.3, 0.05, 0.06, [][2]float64{{0, s * 0.09}, {1, s * 0.09}}, 12, b.stone.Scale(0.9), true)
		m.Lathe(s*0.3, -s*0.3, 0.115, 0.05, [][2]float64{{0, s * 0.08}, {1, s * 0.08}}, 12, b.stone.Scale(1.05), true)
		m.SetMat(MatPlank)
		m.Tube(v3(s*0.3, -s*0.3, 0.14), v3(s*0.3+s*0.14, -s*0.3, 0.16), 0.01, 4, b.wood)
	}
	b.dwhoSacks(s*0.26, -s*0.42, 3+age)
	if age >= 1 {
		b.barrel(-s*0.04, -s*0.42, 0.05)
		b.fence(-s*0.46, s*0.46, s*0.46, s*0.46, 0.11)
	}
	if age >= 2 {
		b.scaled(s*0.36, s*0.36, 1.2, func() {
			b.cart(s*0.36, s*0.36)
		})
	}
	if age >= 3 {
		b.hall(-s*0.3, s*0.26, s*0.22, s*0.2, s*0.13, 0, 0)
		b.dwhoSacks(-s*0.1, s*0.38, 4)
	}
}

func (b *fwoB) dwhoDock() {
	m, s, age := b.m, b.s, b.age
	m.SetMat(MatPlank)
	for i := 0; i < 9; i++ {
		x := s * (-0.45 + 0.1*float64(i))
		sh := 0.9 + 0.2*dtHash(i, 6)
		m.Box(x+0.004, -s*0.45, 0.03, x+s*0.1-0.004, s*0.45, 0.075, hexc(0x6a5034).Scale(sh), hexc(0x8a6a48).Scale(sh))
	}
	for _, x := range []float64{-0.44, -0.15, 0.15, 0.44} {
		for _, y := range []float64{-0.44, 0, 0.44} {
			m.Cylinder(s*x, s*y, 0, 0.17, 0.03, 8, b.wood)
			m.SetMat(MatFlat)
			m.Lathe(s*x, s*y, 0.12, 0.02, [][2]float64{{0, 0.034}, {1, 0.034}}, 8, hexc(0xc8b88a), false)
			m.SetMat(MatPlank)
		}
	}
	z := 0.075
	hh := s * (0.18 + 0.015*float64(age))
	b.hall(-s*0.26, -s*0.14, s*0.3, s*0.48, hh, 1, 1)
	kx0, kx1, ky := s*0.0, s*0.42, s*0.22
	m.SetMat(MatPlank)
	for i := 0; i < 4; i++ {
		x := kx0 + (kx1-kx0)*(0.12+0.25*float64(i))
		m.Box(x-0.02, ky-s*0.1, z, x+0.02, ky+s*0.1, z+0.04, b.wood, b.wood.Scale(1.2))
	}
	hw, hz := s*0.085, z+0.05
	keel := []V3{v3(kx0, ky, hz+s*0.09), v3(kx0+s*0.05, ky, hz), v3(kx1-s*0.06, ky, hz), v3(kx1, ky, hz+s*0.11)}
	m.TubePath(keel, 0.016, 0.016, 5, b.wood.Scale(1.15))
	nr := 8
	for i := 0; i <= nr; i++ {
		u := float64(i) / float64(nr)
		x := kx0 + s*0.04 + (kx1-kx0-s*0.08)*u
		w := hw * math.Sin(math.Pi*(0.12+0.8*u))
		top := hz + s*0.1
		for _, d := range []float64{-1, 1} {
			m.TubePath([]V3{v3(x, ky, hz+0.004), v3(x, ky+d*w*0.8, hz+s*0.03), v3(x, ky+d*w, top)}, 0.008, 0.007, 4, hexc(0xb89868))
		}
		if age >= 2 && i < nr {
			x2 := kx0 + s*0.04 + (kx1-kx0-s*0.08)*float64(i+1)/float64(nr)
			w2 := hw * math.Sin(math.Pi*(0.12+0.8*float64(i+1)/float64(nr)))
			for _, d := range []float64{-1, 1} {
				m.Face(hexc(0x9a7a52).Scale(0.92+0.14*dtHash(i, 8)), v3(x, ky+d*w*0.8, hz+s*0.03), v3(x2, ky+d*w2*0.8, hz+s*0.03), v3(x2, ky+d*w2*0.96, hz+s*0.075), v3(x, ky+d*w*0.96, hz+s*0.075))
			}
		}
	}
	if age >= 2 {
		m.Tube(v3((kx0+kx1)/2, ky, hz), v3((kx0+kx1)/2, ky, hz+s*0.4), 0.014, 5, b.wood)
		m.Tube(v3((kx0+kx1)/2, ky-s*0.1, hz+s*0.32), v3((kx0+kx1)/2, ky+s*0.1, hz+s*0.32), 0.008, 4, b.wood)
	}
	m.SetMat(MatPlank)
	m.Loft([]float64{s * 0.08, s * 0.14, s * 0.3, s * 0.38}, [][][2]float64{{{-s * 0.22, 0.1}, {-s*0.22 + 0.012, 0.16}, {-s*0.22 - 0.012, 0.16}}, {{-s * 0.22, 0.08}, {-s*0.22 + s*0.045, 0.16}, {-s*0.22 - s*0.045, 0.16}}, {{-s * 0.22, 0.08}, {-s*0.22 + s*0.045, 0.16}, {-s*0.22 - s*0.045, 0.16}}, {{-s * 0.22, 0.11}, {-s*0.22 + 0.012, 0.17}, {-s*0.22 - 0.012, 0.17}}}, b.wood.Scale(1.2), true)
	b.barrel(s*0.06, -s*0.38, z)
	b.barrel(s*0.14, -s*0.4, z)
	b.crate(s*0.24, -s*0.38, z, 0.05)
	m.SetMat(MatFlat)
	m.Torus(v3(s*0.36, -s*0.34, z+0.02), v3(0, 0, 1), 0.05, 0.016, 10, 4, hexc(0xc8b88a))
	m.Torus(v3(s*0.36, -s*0.34, z+0.05), v3(0, 0, 1), 0.045, 0.016, 10, 4, hexc(0xb8a87a))
	m.SetMat(MatMetal)
	ax := v3(s*0.02, s*0.0, z)
	m.Tube(ax, ax.Add(v3(0.03, 0.0, 0.2)), 0.01, 4, hexc(0x3a3a40))
	m.TubePath([]V3{ax.Add(v3(-0.07, 0, 0.07)), ax.Add(v3(0, 0, 0.0)), ax.Add(v3(0.07, 0, 0.05))}, 0.012, 0.006, 4, hexc(0x3a3a40))
	m.Torus(ax.Add(v3(0.03, 0, 0.22)), v3(0, 1, 0), 0.022, 0.006, 8, 3, hexc(0x3a3a40))
	if age >= 1 {
		b.dwhoCrane(s*0.1, s*0.42, s*0.42, s*0.12, -s*0.14)
	}
	if age >= 3 {
		top := b.tower(s*0.38, -s*0.12, z, s*0.055, s*0.44, true)
		m.SetMat(MatFlat)
		m.GlowDot(b.glowC, v3(s*0.38, -s*0.12, top-s*0.16), s*0.035)
		b.hall(-s*0.28, s*0.32, s*0.24, s*0.2, s*0.14, 0, 1)
		b.crate(s*0.24, -s*0.28, z, 0.045)
		b.crate(s*0.24, -s*0.38, z+0.1, 0.04)
	}
	b.banner(-s*0.06, -s*0.44, z, s*0.3)
}

func (b *fwoB) dwhoSpecA() {
	m, s, age, st := b.m, b.s, b.age, b.st
	stat := []RGB{hexc(0xb0aa9c), hexc(0x8ab0a0), hexc(0xe8e8e2), hexc(0x8a9094)}[st]
	b.base(0.48)
	b.yard(-s*0.06, -s*0.42, s*0.42, s*0.42, []RGB{hexc(0xa89470), hexc(0xb8b0a0), hexc(0xd8dcd8), hexc(0x5a5e62)}[st])
	if age >= 2 {
		b.hall2(-s*0.28, 0, s*0.3, s*0.78, s*0.2, s*0.15, 1, 1)
	} else {
		b.hall(-s*0.28, 0, s*0.3, s*0.78, s*0.24, 1, 1)
	}
	b.dwhoSteps(-s*0.13+0.02, 0, s*0.2, 2)
	cx, cy := s*0.18, 0.0
	m.SetMat(ternMat(st == fwoSElf, MatMarble, MatCut))
	m.Lathe(cx, cy, 0.05, 0.05, [][2]float64{{0, s * 0.15}, {1, s * 0.14}}, 10, b.stone.Scale(0.9), true)
	m.Lathe(cx, cy, 0.1, 0.05, [][2]float64{{0, s * 0.11}, {1, s * 0.1}}, 10, b.stone, true)
	big := s * (0.26 + 0.03*float64(age))
	switch st {
	case fwoSEmp:
		b.statue(cx, cy, 0.15, big, fwoStorm, "hammer", hexc(0xd2b05a))
	case fwoSCat:
		fwoLionStatue(m, v3(cx, cy-s*0.07, 0.15), big*0.62, hexc(0x4f9a80))
		fwoLionStatue(m, v3(cx, cy+s*0.07, 0.15), big*0.62, hexc(0x4f9a80))
	case fwoSElf:
		for i := 0; i < 7; i++ {
			a := float64(i) / 7 * 2 * math.Pi
			x, y := cx+math.Cos(a)*s*0.12, cy+math.Sin(a)*s*0.12
			m.SetMat(MatMarble)
			m.Lathe(x, y, 0.1, big*0.9, [][2]float64{{0, 0.03}, {0.05, 0.022}, {0.93, 0.018}, {1, 0.028}}, 6, b.wall, true)
			m.SetMat(MatFlat)
			m.GlowDot(b.c.Glow, v3(x, y, 0.1+big*0.9+0.03), 0.022)
		}
		b.crystal(cx, cy, 0.15, big*0.7, s*0.045, b.c.Glow)
	case fwoSDwf:
		b.statue(cx, cy, 0.15, big, fwoDwarf, "greathammer", stat)
	}
	b.rack(s*0.36, -s*0.3, s*0.14)
	b.dummy(s*0.02, -s*0.32)
	if age >= 1 {
		e := s * 0.46
		b.lowWall(-s*0.1, -e, e, -e, 0.14)
		b.lowWall(-s*0.1, e, e, e, 0.14)
		b.lowWall(e, -e, e, -s*0.12, 0.14)
		b.lowWall(e, s*0.12, e, e, 0.14)
		b.gatePosts(e, -s*0.12, s*0.12, 0.28)
		b.dummy(s*0.02, s*0.32)
	}
	if age >= 2 {
		for _, d := range []float64{-1, 1} {
			b.tower(s*0.44, d*s*0.19, 0.05, s*0.05, s*0.3, true)
			b.banner(s*0.3, d*s*0.4, 0.05, s*0.3)
		}
	}
	if age >= 3 {
		b.tower(-s*0.4, s*0.42, 0.05, s*0.06, s*0.44, true)
		b.dwhoBrazier(cx+s*0.12, cy-s*0.2, 0.05)
		b.dwhoBrazier(cx+s*0.12, cy+s*0.2, 0.05)
		b.rack(s*0.36, s*0.3, s*0.14)
	}
}

func dwhoAfter(b *fwoB, k BKind) {
	s, age := b.s, b.age
	m := b.m
	switch k {
	case BFarm:
		m.dtBegin(m.cur.Layer, DtOrganic)
		m.SetMat(MatLeaf)
		leaf := ternRGB(b.st == fwoSCat, hexc(0x6aa84a), hexc(0x8aa848))
		for i := 0; i < 8; i++ {
			x := s * (-0.38 + 0.108*float64(i))
			for j := 0; j < 7; j++ {
				y := s * (-0.36 + 0.12*float64(j))
				p := v3(x+0.02, y, 0.04)
				for q := 0; q < 3; q++ {
					a := float64(q)*2.1 + dtHash(i, j)
					dir := v3(math.Cos(a)*0.5, math.Sin(a)*0.5, 1).Norm()
					dtTuft(m, p, dir, v3(math.Cos(a+1.6), math.Sin(a+1.6), 0), 0.06+0.03*dtHash(j, i+q), leaf.Scale(0.85+0.3*dtHash(i+q, j)))
				}
			}
		}
		m.dtBegin(m.cur.Layer, DtArmor)
		m.SetMat(MatFlat)
		for i := 0; i < 8; i++ {
			x := s*(-0.38+0.108*float64(i)) + 0.065
			m.Face(hexc(0x4a3824), v3(x-0.012, -s*0.43, 0.037), v3(x+0.012, -s*0.43, 0.037), v3(x+0.012, s*0.43, 0.037), v3(x-0.012, s*0.43, 0.037))
		}
		if age >= 1 {
			m.dtBegin(m.cur.Layer, DtOrganic)
			m.SetMat(MatFur)
			for q := 0; q < 2; q++ {
				dtBlobAt(m, v3(s*0.38, s*(0.3-0.12*float64(q)), 0.09), 0.07, 0.07, 0.07, 10, hexc(0xd8b860).Scale(0.95+0.08*float64(q)))
				dtTaper(m, v3(s*0.38, s*(0.3-0.12*float64(q)), 0.14), v3(s*0.38, s*(0.3-0.12*float64(q)), 0.2), V3{}, 0.04, 0.002, 8, hexc(0xc8a850))
			}
			m.dtBegin(m.cur.Layer, DtArmor)
		}
		if age >= 2 {
			wx, wy := s*0.39, -s*0.39
			m.SetMat(MatCut)
			m.Lathe(wx, wy, 0.035, 0.08, [][2]float64{{0, 0.06}, {1, 0.058}}, 14, b.stone, true)
			m.SetMat(MatFlat)
			m.Lathe(wx, wy, 0.116, 0.001, [][2]float64{{0, 0.045}, {1, 0.045}}, 14, hexc(0x1a2430), true)
			m.SetMat(MatPlank)
			for _, d := range []float64{-1, 1} {
				m.Tube(v3(wx, wy+d*0.055, 0.1), v3(wx, wy+d*0.055, 0.24), 0.008, 5, b.wood)
			}
			m.Tube(v3(wx, wy-0.06, 0.21), v3(wx, wy+0.06, 0.21), 0.006, 6, b.wood)
			m.SetMat(MatSlate)
			m.GableX(wx-0.05, wy-0.07, wx+0.05, wy+0.07, 0.24, 0.05, 0.02, b.roofC(), b.wood)
		}
		if age >= 3 {
			P := b.dwhoPal()
			dtBCart(m, P, -s*0.38, s*0.38, 0.035, 0.2, 0.6)
			for q := 0; q < 3; q++ {
				dtBBarrel(m, P, -s*0.38+0.08*float64(q), -s*0.4, 0.035, 0.025, 0.04, hexc(0xb08a50))
			}
		}
	case BSpecB:
		if age >= 1 {
			b.dwhoBrazier(s*0.42, -s*0.42, 0.05)
			b.dwhoBrazier(s*0.42, s*0.3, 0.05)
		}
		if age >= 2 {
			e := s * 0.47
			b.lowWall(-e, e, e, e, 0.12)
			b.lowWall(e, -e, e, -s*0.14, 0.12)
			b.lowWall(e, s*0.14, e, e, 0.12)
			b.gatePosts(e, -s*0.14, s*0.14, 0.26)
		}
		if age >= 3 {
			b.banner(s*0.44, -s*0.3, 0.05, s*0.34)
			b.dwhoBrazier(-s*0.42, s*0.42, 0.05)
		}
	}
}

func dwhoStatue(m *Mesh, p V3, H float64, race int, w string, col RGB) {
	q := NewMesh()
	q.ZBuf = true
	kw := 1.0
	switch race {
	case fwoDwarf:
		kw = 1.35
	case fwoElf:
		kw = 0.85
	}
	q.dtBegin(1, DtArmor)
	q.SetMat(MatCut)
	body := dtLoft(q, []V3{v3(0, 0, 0), v3(0, 0, H*0.4), v3(0, 0, H*0.78)}, v3(1, 0, 0), []DtK{{T: 0, W: H * 0.15 * kw, F: H * 0.12 * kw, B: H * 0.15 * kw}, {T: 0.45, W: H * 0.105 * kw, F: H * 0.08 * kw, B: H * 0.1 * kw}, {T: 0.8, W: H * 0.14 * kw, F: H * 0.09 * kw, B: H * 0.1 * kw}, {T: 1, W: H * 0.12 * kw, F: H * 0.06 * kw, B: H * 0.07 * kw}}, 12, 9, col)
	for k := 0; k < 4; k++ {
		a := DtBack - 0.9 + 0.6*float64(k)
		q.Groove(body.P(0.02, a, 0.001), body.P(0.6, a, 0.001), body.N(0.3, a), H*0.008, col.Scale(0.7))
	}
	dtBand(q, body, 0.45, 0.04, 0.002, H*0.008, 12, col.Scale(1.08))
	for _, d := range []float64{-1, 1} {
		dtBlob(q, WorldFrame().At(0, d*H*0.15*kw, H*0.76), H*0.06, H*0.07, H*0.05, 8, col.Scale(1.05))
		dtRodK(q, []V3{v3(0, d*H*0.15*kw, H*0.74), v3(H*0.05, d*H*0.12*kw, H*0.58), v3(H*0.12, d*H*0.03, H*0.56)}, [][2]float64{{0, H * 0.04}, {1, H * 0.03}}, 8, 5, col)
		dtBlobAt(q, v3(H*0.13, d*H*0.025, H*0.56), H*0.03, H*0.025, H*0.03, 6, col)
	}
	hc := v3(H*0.01, 0, H*0.87)
	dtBlob(q, WorldFrame().At(hc.X, hc.Y, hc.Z), H*0.075, H*0.065*kw, H*0.08, 10, col)
	dtBlob(q, WorldFrame().At(hc.X-H*0.005, 0, hc.Z+H*0.03), H*0.08, H*0.07*kw, H*0.06, 10, col.Scale(1.06))
	switch race {
	case fwoElf:
		dtTaper(q, hc.Add(v3(-H*0.01, 0, H*0.08)), hc.Add(v3(-H*0.06, 0, H*0.22)), V3{}, H*0.03, 0.002, 6, col.Scale(1.06))
	case fwoDwarf:
		dtLoft(q, []V3{hc.Add(v3(H*0.06, 0, -H*0.02)), hc.Add(v3(H*0.08, 0, -H*0.14)), hc.Add(v3(H*0.07, 0, -H*0.24))}, v3(1, 0, 0), []DtK{{T: 0, W: H * 0.07, F: H * 0.03, B: H * 0.03}, {T: 0.5, W: H * 0.08, F: H * 0.035, B: H * 0.03}, {T: 1, W: H * 0.02, F: H * 0.01, B: H * 0.01}}, 8, 6, col.Scale(0.95))
	default:
		q.Groove(hc.Add(v3(H*0.07, 0, H*0.06)), hc.Add(v3(-H*0.07, 0, H*0.08)), v3(0, 0, 1), H*0.012, col.Scale(1.15))
	}
	g := v3(H*0.14, 0, H*0.56)
	q.dtBegin(1, DtFacet)
	switch w {
	case "hammer":
		dtRodK(q, []V3{g.Add(v3(0, 0, -H*0.45)), g.Add(v3(0, 0, H*0.1))}, [][2]float64{{0, H * 0.012}, {1, H * 0.012}}, 6, 2, col)
		dtBBox(q, WorldFrame(), g.X-H*0.04, g.X+H*0.04, -H*0.08, H*0.08, g.Z-H*0.52, g.Z-H*0.42, 0, col.Scale(1.05))
	case "staff":
		dtRodK(q, []V3{g.Add(v3(0, 0, -H*0.55)), g.Add(v3(0, 0, H*0.3))}, [][2]float64{{0, H * 0.012}, {1, H * 0.012}}, 6, 2, col)
		dtBlobAt(q, g.Add(v3(0, 0, H*0.33)), H*0.04, H*0.04, H*0.04, 8, col.Scale(1.1))
	default:
		bl := []V3{g.Add(v3(0.002, -H*0.022, -H*0.05)), g.Add(v3(0.002, H*0.022, -H*0.05)), g.Add(v3(0.002, H*0.012, -H*0.5)), g.Add(v3(0.002, 0, -H*0.56)), g.Add(v3(0.002, -H*0.012, -H*0.5))}
		q.Face(col.Scale(1.12), bl...)
		dtBBox(q, WorldFrame(), g.X-H*0.01, g.X+H*0.01, -H*0.07, H*0.07, g.Z-H*0.06, g.Z-H*0.04, 0, col)
		dtRodK(q, []V3{g.Add(v3(0, 0, -H*0.04)), g.Add(v3(0, 0, H*0.06))}, [][2]float64{{0, H * 0.012}, {1, H * 0.012}}, 6, 2, col)
	}
	for _, pt := range q.Parts {
		for i := range pt.F {
			pt.F[i].M = MatCut
		}
	}
	q.Transform(func(v V3) V3 {
		return rotZ(v, math.Pi/4).Add(p)
	})
	m.Append(q)
}

func dwhwBldFit(m *Mesh, k BKind, S float64) {
	switch k {
	case BTower, BDefInf, BDefVeh, BDefAir, BFarm, BWall, BGate, BDock:
		return
	}
	ext := 0.0
	for _, p := range m.Parts {
		for i := range p.F {
			if p.F[i].M == MatGround {
				continue
			}
			for _, q := range p.F[i].P {
				ext = math.Max(ext, math.Max(math.Abs(q.X), math.Abs(q.Y)))
			}
		}
	}
	if ext < 1e-6 {
		return
	}
	kf := math.Min(1.3, 0.47*S/ext)
	if kf <= 1.03 {
		return
	}
	for _, p := range m.Parts {
		for i := range p.F {
			if p.F[i].M == MatGround {
				continue
			}
			for j, q := range p.F[i].P {
				p.F[i].P[j] = v3(q.X*kf, q.Y*kf, q.Z*kf)
			}
		}
	}
}

func (b *fwwB) flat(p V3, rx, ry float64, n int, rot float64, col RGB) {
	pts := make([]V3, n)
	for i := range pts {
		a := rot + float64(i)/float64(n)*2*math.Pi
		k := 0.85 + 0.3*dtHash(i, int(p.X*97+p.Y*31))
		pts[i] = v3(p.X+math.Cos(a)*rx*k, p.Y+math.Sin(a)*ry*k, p.Z)
	}
	b.m.Face(col, pts...)
}

func (b *fwwB) groundDetail(r float64) {
	m := b.m
	z := 0.052
	m.SetMat(MatGround)
	n := 18
	for i := 0; i < n; i++ {
		t := (float64(i) + 0.3*dtHash(i, 7)) / float64(n) * 4
		side := int(t)
		u := (t-float64(side))*2 - 1
		e := r * 0.93
		p := [...]V3{v3(e, u*e*0.8, z), v3(-u*e*0.8, e, z), v3(-e, -u*e*0.8, z), v3(u*e*0.8, -e, z)}[side%4]
		sz := 0.03 + 0.03*dtHash(i, 3)
		m.BevelBox(WorldFrame().At(p.X, p.Y, z+sz*0.4).Yaw(dtHash(i, 5)*3), sz*1.3, sz, sz*0.5, sz*0.25, b.stone.Scale(0.8+0.25*dtHash(i, 9)), b.stone)
	}
	switch b.fac {
	case fwwFGs:
		for i := 0; i < 3; i++ {
			p := v3(r*(0.55-0.5*dtHash(i, 1)), r*(dtHash(i, 2)-0.5)*1.4, z+0.001)
			b.flat(p, 0.14+0.06*dtHash(i, 3), 0.09, 8, dtHash(i, 4)*3, hexc(0x4e4230))
		}
		m.SetMat(MatPlank)
		for i := 0; i < 5; i++ {
			x := r * (0.42 + 0.11*float64(i))
			m.BevelBox(WorldFrame().At(x, 0.02*math.Sin(float64(i)*2.1), z+0.006).Yaw(0.08*math.Sin(float64(i)*1.7)), 0.035, 0.13, 0.008, 0.003, b.wood.Scale(0.85+0.1*float64(i%2)), b.wood)
		}
		m.SetMat(MatSkin)
		for i := 0; i < 3; i++ {
			p := v3(r*(0.75-0.3*dtHash(i, 6)), r*(0.75-1.5*dtHash(i, 8)), z+0.012)
			a := dtHash(i, 9) * 3
			q := p.Add(v3(math.Cos(a)*0.08, math.Sin(a)*0.08, 0))
			m.Tube(p, q, 0.01, 5, b.bone)
			dtBlobAt(m, p, 0.018, 0.018, 0.014, 6, b.bone)
			dtBlobAt(m, q, 0.018, 0.018, 0.014, 6, b.bone)
		}
	case fwwFSk:
		for i := 0; i < 12; i++ {
			p := v3(r*(dtHash(i, 1)-0.5)*1.6, r*(dtHash(i, 2)-0.5)*1.6, z+0.001)
			b.flat(p, 0.07+0.04*dtHash(i, 3), 0.055, 6, dtHash(i, 4)*3, b.stone.Scale(0.7+0.3*dtHash(i, 5)))
		}
		m.SetMat(MatFlat)
		for i := 0; i < 2; i++ {
			p := v3(r*(0.7-0.25*float64(i)), r*(0.62-1.2*float64(i)), z+0.002)
			b.flat(p, 0.09, 0.06, 8, float64(i), fwwRift.Scale(0.55))
		}
	case fwwFLz:
		z = 0.072
		m.SetMat(MatFlat)
		e := r * 0.84
		jc := b.stone.Scale(0.6)
		for i := -2; i <= 2; i++ {
			u := float64(i) * e / 2.5
			m.Groove(v3(u, -e, z), v3(u, e, z), v3(0, 0, 1), 0.012, jc)
			m.Groove(v3(-e, u, z), v3(e, u, z), v3(0, 0, 1), 0.012, jc)
		}
		for i := 0; i < 6; i++ {
			p := v3(e*(dtHash(i, 1)-0.5)*1.9, e*(dtHash(i, 2)-0.5)*1.9, z+0.002)
			b.flat(p, 0.08+0.05*dtHash(i, 3), 0.06, 7, dtHash(i, 4)*3, hexc(0x4a7a3a).Scale(0.8+0.3*dtHash(i, 6)))
		}
		m.SetMat(MatLeaf)
		for _, c := range [][2]float64{{1, 1}, {-1, 1}, {1, -1}} {
			p := v3(c[0]*r*0.9, c[1]*r*0.9, 0.05)
			for j := 0; j < 5; j++ {
				a := float64(j) * 1.26
				xpcSpike(m, p, p.Add(v3(math.Cos(a)*0.07, math.Sin(a)*0.07, 0.12+0.05*dtHash(j, 2))), 0.03, hexc(0x3a8a3a).Scale(0.8+0.3*dtHash(j, 1)))
			}
		}
	case fwwFOg:
		for i := 0; i < 5; i++ {
			p := v3(r*(dtHash(i, 1)-0.5)*1.7, r*(dtHash(i, 2)-0.5)*1.7, z+0.001)
			b.flat(p, 0.15+0.08*dtHash(i, 3), 0.1, 8, dtHash(i, 4)*3, hexc(0xd8dce0))
		}
		m.SetMat(MatRock)
		for i := 0; i < 3; i++ {
			p := v3(r*(0.8-1.6*dtHash(i, 5)), r*0.82*ternF(i%2 == 0, 1, -1), z)
			sz := 0.06 + 0.04*dtHash(i, 6)
			m.BevelBox(WorldFrame().At(p.X, p.Y, z+sz*0.6).Yaw(dtHash(i, 7)*3), sz*1.2, sz, sz*0.7, sz*0.35, b.stone.Scale(0.9), b.stone.Scale(1.1))
		}
	}
	m.SetMat(MatPaint)
}

func (b *fwwB) torch(p V3, h float64) {
	b.m.SetMat(MatBark)
	b.pole(p, p.Add(v3(0, 0, h)), 0.014, b.woodD)
	b.m.SetMat(MatMetal)
	b.stack(p.X, p.Y, p.Z+h, 6, 0, b.iron.Scale(0.8), [2]float64{0, 0.018}, [2]float64{0.04, 0.034})
	fire := hexc(0xffa030)
	if b.fac == fwwFSk {
		fire = fwwRift
	} else if b.fac == fwwFLz {
		fire = b.glow
	}
	b.m.SetMat(MatFlat)
	b.m.GlowDot(fire, p.Add(v3(0, 0, h+0.07)), 0.045)
	b.m.GlowDot(fire.Scale(1.15), p.Add(v3(0, 0, h+0.11)), 0.025)
}

func (b *fwwB) drape(f Frame, w, h float64) {
	m := b.m
	m.SetMat(MatBark)
	b.pole(f.P(0.02, -w*1.15, 0), f.P(0.02, w*1.15, 0), 0.012, b.woodD)
	m.SetMat(MatCloth)
	x := 0.022
	pc := b.pc
	m.Face(pc, f.P(x, -w, 0), f.P(x, w, 0), f.P(x, w, -h), f.P(x, 0, -h*0.82), f.P(x, -w, -h))
	trim := b.bone
	if b.fac == fwwFLz {
		trim = b.gold
	}
	m.SetMat(MatFlat)
	for _, s := range []float64{-1, 1} {
		m.Face(pc.Scale(0.7), f.P(x+0.002, s*w, 0), f.P(x+0.002, s*w*0.86, 0), f.P(x+0.002, s*w*0.86, -h*0.95), f.P(x+0.002, s*w, -h))
	}
	dwhwGlyph(m, f.At(x+0.004, 0, -h*0.42), math.Min(w*0.72, h*0.3), b.fac, trim)
	m.SetMat(MatPaint)
}

func (b *fwwB) wallLines(f Frame, hl, z0, z1 float64) {
	m := b.m
	m.SetMat(MatFlat)
	switch b.fac {
	case fwwFSk:
		n := int(hl*2/0.09) + 1
		for i := 1; i < n; i++ {
			y := -hl + 2*hl*float64(i)/float64(n) + 0.01*math.Sin(float64(i)*2.3)
			m.Groove(f.P(0.004, y, z0), f.P(0.004, y+0.012*math.Sin(float64(i)), z1), f.X, 0.008, b.woodD.Scale(0.7))
		}
		m.SetMat(MatScrap)
		for i := 0; i < 2; i++ {
			y := hl * (0.55 - 1.1*float64(i))
			zz := z0 + (z1-z0)*(0.3+0.4*float64(i))
			b.bxF(f.At(0.008, y, zz).Roll(0.2*float64(i)-0.1), 0.006, 0.055, 0.045, b.iron.Mix(fwwRust, 0.5))
			for _, c := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
				m.Stud(f.P(0.014, y+c[0]*0.04, zz+c[1]*0.032), f.X, 0.006, 0.004, b.iron.Scale(1.3))
			}
		}
	case fwwFOg:
		ch := 0.07
		jc := b.stone.Scale(0.55)
		for i := 1; float64(i)*ch < z1-z0-0.02; i++ {
			zz := z0 + float64(i)*ch
			n := int(hl*2/0.12) + 1
			var prev V3
			for j := 0; j <= n; j++ {
				y := -hl + 2*hl*float64(j)/float64(n)
				p := f.P(0.003, y, zz+0.012*(dtHash(i*7+j, 3)-0.5))
				if j > 0 {
					m.Groove(prev, p, f.X, 0.008, jc)
					yy := y - hl/float64(n)*(0.6+0.5*dtHash(i, j))
					m.Groove(f.P(0.003, yy, zz-ch+0.01), f.P(0.003, yy, zz), f.X, 0.007, jc)
				}
				prev = p
			}
		}
	case fwwFLz:
		ch := 0.085
		rows := int((z1 - z0) / ch)
		jc := b.stone.Scale(0.62)
		for i := 1; i <= rows; i++ {
			zz := z0 + float64(i)*ch
			if zz > z1-0.02 {
				break
			}
			m.Groove(f.P(0.003, -hl, zz), f.P(0.003, hl, zz), f.X, 0.008, jc)
			nb := int(hl*2/0.16) + 1
			for j := 0; j < nb; j++ {
				y := -hl + 2*hl*(float64(j)+0.5*float64(i%2))/float64(nb)
				if y > -hl+0.02 && y < hl-0.02 {
					m.Groove(f.P(0.003, y, zz-ch), f.P(0.003, y, zz), f.X, 0.007, jc)
				}
			}
		}
	}
	m.SetMat(MatPaint)
}

func (b *fwwB) dress2(f Frame, hx, hy, exu, top float64, boxy bool) {
	m := b.m
	A := b.age
	dw := math.Min(hy*0.35, 0.16)
	th := math.Min(0.34, exu*0.7)
	b.torch(f.P(hx+0.07, dw+0.09, 0.04), th)
	if A >= 1 {
		b.torch(f.P(hx+0.07, -dw-0.09, 0.04), th)
	}
	if boxy {
		z0 := 0.06
		if b.fac == fwwFLz {
			z0 = 0.13
		}
		fx := Frame{f.P(hx+0.002, 0, 0), f.X, f.Y, f.Z}
		fy := Frame{f.P(0, hy+0.002, 0), f.Y, f.X.Mul(-1), f.Z}
		if b.fac == fwwFGs {
			fx = Frame{f.P(hx+0.052, 0, 0), f.X, f.Y, f.Z}
			fy = Frame{f.P(0, hy+0.052, 0), f.Y, f.X.Mul(-1), f.Z}
		}
		if b.fac == fwwFSk {
			fx = Frame{f.P(hx*1.08+0.032, 0.02, 0), f.X, f.Y, f.Z}
			fy = Frame{f.P(0.03, hy*1.08+0.022, 0), f.Y, f.X.Mul(-1), f.Z}
			b.wallLines(fx, hy*1.05, 0.04+exu*0.46, 0.04+exu*0.98)
			b.wallLines(fy, hx*1.05, 0.04+exu*0.46, 0.04+exu*0.98)
		} else if b.fac == fwwFOg {
			if b.v == 2 {
				b.wallLines(fx, hy*0.98, 0.05, 0.04+exu*0.78)
				b.wallLines(fy, hx*0.98, 0.05, 0.04+exu*0.78)
			}
		} else {
			b.wallLines(fx, hy*0.98, z0, z0+exu*0.9)
			b.wallLines(fy, hx*0.98, z0, z0+exu*0.9)
		}
		dh := math.Min(0.26, exu*0.5)
		ww := math.Min(0.075, hy*0.22)
		if hy-dw > ww*2.6 {
			b.drape(fx.At(0.012, (hy+dw)*0.5+0.03, z0+exu*0.86), ww, dh)
		}
		if A >= 1 {
			b.drape(fy.At(0.012, -hx*0.5, z0+exu*0.86), math.Min(0.085, hx*0.2), dh)
		}
		if b.fac == fwwFGs {
			m.SetMat(MatPlank)
			fwwShield(m, fy.At(0.05, hx*0.45, 0.05+exu*0.55), 0, 0.5, b.pc.Mix(b.wood, 0.35), b.iron, b.bone)
			if A >= 2 {
				fwwShield(m, fy.At(0.05, hx*0.1, 0.05+exu*0.5), 1, 0.42, b.iron, fwwRust, b.red)
			}
		}
	} else {
		p := f.P(hx*1.12, hy*0.95, 0.04)
		hh := math.Min(0.5, exu*0.95)
		m.SetMat(MatBark)
		for _, s := range []float64{-1, 1} {
			b.pole(p.Add(f.Y.Mul(s*0.085)), p.Add(f.Y.Mul(s*0.085)).Add(v3(0, 0, hh)), 0.014, b.woodD)
		}
		b.drape(Frame{p.Add(v3(0, 0, hh*0.96)), f.X, f.Y, f.Z}, 0.075, hh*0.6)
	}
	switch b.fac {
	case fwwFGs:
		if A >= 1 {
			q := f.P(-hx*0.7, 0, top-0.03)
			m.SetMat(MatBark)
			b.pole(q, q.Add(v3(0, 0, 0.26)), 0.014, b.woodD)
			b.skull(q.Add(v3(0, 0, 0.3)), 0.04)
		}
	case fwwFSk:
		if A >= 1 {
			q := f.P(hx*1.12, -hy*0.7, 0.04+exu*0.95)
			m.SetMat(MatMetal)
			m.Tube(q, q.Add(v3(0, 0, -0.1)), 0.005, 4, b.iron)
			b.bell(q.Add(v3(0, 0, -0.1)), 0.04)
		}
	case fwwFLz:
		if A >= 1 {
			q := f.P(hx+0.015, 0, 0.12+exu*0.86)
			m.SetMat(MatMetal)
			m.LatheAxis(q, f.X, 0.014, [][2]float64{{0, 0.06}, {1, 0.052}}, 12, b.gold, true)
			dwhwGlyph(m, Frame{q.Add(f.X.Mul(0.016)), f.X, f.Y, f.Z}, 0.05, 2, b.gold.Scale(1.25))
		}
	case fwwFOg:
		if A >= 1 {
			for _, s := range []float64{-1, 1} {
				b.tusk(f.P(hx*1.02, s*(dw+0.05), 0.04), v3(0.15, -s*0.25, 1), math.Min(0.5, exu*0.9), 0.05)
			}
		}
	}
	m.SetMat(MatPaint)
}

func (b *fwwB) stoneJoints(fr Frame, hl, hy, z0, z1 float64, seed int) {
	b.m.SetMat(MatFlat)
	jc := b.stone.Scale(0.58)
	n := int(hl*2/0.2) + 1
	zm := (z0 + z1) / 2
	for _, d := range []float64{-1, 1} {
		b.m.Groove(fr.P(-hl, d*hy, zm), fr.P(hl, d*hy, zm), fr.Y.Mul(d), 0.008, jc)
		for i := 0; i < n; i++ {
			x := -hl + 2*hl*(float64(i)+0.5)/float64(n)
			b.m.Groove(fr.P(x, d*hy, z0), fr.P(x, d*hy, zm), fr.Y.Mul(d), 0.007, jc)
			x2 := x + hl/float64(n)
			if x2 < hl-0.02 {
				b.m.Groove(fr.P(x2, d*hy, zm), fr.P(x2, d*hy, z1), fr.Y.Mul(d), 0.007, jc)
			}
		}
	}
	_ = seed
}

func (b *fwwB) wallSeg2(fr Frame, hl, h float64, seed int, fort bool) {
	m := b.m
	switch b.fac {
	case fwwFLz:
		m.SetMat(MatFlat)
		jc := b.stone.Scale(0.6)
		for _, d := range []float64{-1, 1} {
			for ri, zf := range []float64{0.2, 0.6} {
				y := 0.22 - 0.07*zf
				m.Groove(fr.P(-hl, d*y, h*zf), fr.P(hl, d*y, h*zf), fr.Y.Mul(d), 0.006, jc)
				n := int(hl*2/0.22) + 1
				for i := 0; i < n; i++ {
					x := -hl + 2*hl*(float64(i)+0.5*float64(ri))/float64(n)
					if x > -hl+0.02 {
						m.Groove(fr.P(x, d*(y+0.014), h*(zf-0.2)), fr.P(x, d*y, h*zf), fr.Y.Mul(d), 0.006, jc)
					}
				}
			}
		}
		if seed%2 == 1 {
			m.SetMat(MatLeaf)
			for j := 0; j < 4; j++ {
				p := fr.P(-hl*0.5+0.1*float64(j), 0.215-0.02*float64(j), h*0.12*float64(j+1))
				b.flatV(p, fr.Y, 0.05, hexc(0x3a7a3a).Scale(0.85+0.3*dtHash(j, seed)))
			}
		}
	case fwwFSk:
		b.stoneJoints(fr, hl, 0.172, 0, h*0.6, seed)
		m.SetMat(MatFlat)
		for i := 1; i < 5; i++ {
			x := -hl + 2*hl*float64(i)/5
			m.Groove(fr.P(x, 0.142, h*0.6), fr.P(x+0.01, 0.142, h*0.9), fr.Y, 0.007, b.woodD.Scale(0.7))
		}
		if seed%3 == 0 {
			b.rag(fr.P(hl*0.3, 0.15, h*0.88), fr.Y, 0.07, 0.2)
		}
	case fwwFOg:
		m.SetMat(MatBark)
		b.pole(fr.P(-hl, 0.045, h*0.62), fr.P(hl, 0.045, h*0.62), 0.012, b.hide.Scale(1.15))
		if seed%3 == 0 {
			b.rag(fr.P(-hl*0.3, 0.06, h*0.95), fr.Y, 0.08, 0.24)
		}
		if seed%3 == 1 {
			m.SetMat(MatSkin)
			b.skull(fr.P(hl*0.3, 0.07, h*0.8), 0.05)
		}
	default:
		b.stoneJoints(fr, hl, 0.172, 0, 0.2, seed)
		m.SetMat(MatBark)
		b.pole(fr.P(-hl, 0.05, h*0.55), fr.P(hl, 0.05, h*0.55), 0.012, b.hide.Scale(1.1))
		if seed%3 == 1 {
			m.SetMat(MatPlank)
			fwwShield(m, Frame{fr.P(-hl*0.35, 0.07, h*0.6), fr.Y, fr.X.Mul(-1), fr.Z}, 0, 0.55, b.pc.Mix(b.wood, 0.3), b.iron, b.bone)
		}
		if seed%3 == 2 {
			b.rag(fr.P(hl*0.2, 0.06, h*0.9), fr.Y, 0.07, 0.22)
		}
	}
	m.SetMat(MatPaint)
}

func (b *fwwB) flatV(p, n V3, r float64, col RGB) {
	f := FrameAlong(p, p.Add(n), v3(0, 0, 1))
	b.m.Face(col, f.P(0.004, -r, 0), f.P(0.004, 0, r*0.7), f.P(0.004, r, 0), f.P(0.004, 0, -r*0.7))
}

func (b *fwwB) rag(p, n V3, w, h float64) {
	f := FrameAlong(p, p.Add(n), v3(0, 0, 1))
	b.m.SetMat(MatCloth)
	b.m.Face(b.pc, f.P(0.006, -w, 0), f.P(0.006, w, 0), f.P(0.006, w, -h*0.8), f.P(0.006, w*0.4, -h), f.P(0.006, 0, -h*0.75), f.P(0.006, -w*0.5, -h*0.95), f.P(0.006, -w, -h*0.7))
	dwhwGlyph(b.m, f.At(0.009, 0, -h*0.38), math.Min(w*0.7, h*0.3), b.fac, ternRGB(b.fac == fwwFLz, b.gold, b.bone))
}

func (b *fwwB) gate2(fr Frame, L, h float64) {
	for _, x := range []float64{0.45, L - 0.45} {
		for _, d := range []float64{-1, 1} {
			q := fr.P(x, d*0.45, 0)
			b.torch(q, h*0.55)
		}
		off := 0.4
		if b.fac == fwwFSk || b.fac == fwwFGs {
			off = 0.33
		}
		b.rag(fr.P(x, off, h*0.8), fr.Y, 0.1, h*0.36)
	}
	b.m.SetMat(MatPaint)
}

func (b *fwwB) roofDetail(f Frame, hx, hy, h, ov float64, n int, col RGB, mat Mat) {
	m := b.m
	th := 0.018 + 0.004*b.s
	hw := hx + ov
	soft := mat == MatThatch || mat == MatFur
	for _, s := range []float64{-1, 1} {
		e := f.P(0, s*(hy+ov), -0.05)
		r := f.P(0, 0, h)
		sd := r.Sub(e).Norm()
		nz := sd.Cross(f.X)
		if nz.Z < 0 {
			nz = nz.Mul(-1)
		}
		L := r.Sub(e).Len()
		if soft {
			k := int(hw*2/0.075) + 1
			m.SetMat(MatFlat)
			for j := 0; j <= k; j++ {
				y := -hw + 2*hw*float64(j)/float64(k)
				for i := 0; i < n; i++ {
					t := (float64(i) + 0.5) / float64(n)
					c := lerp3(e, r, t).Add(f.X.Mul(y + 0.012*math.Sin(float64(i*7+j))))
					o := nz.Mul(th + 0.01*float64(i%2) + 0.002)
					m.Groove(c.Add(sd.Mul(-L/float64(n)*0.32)).Add(o), c.Add(sd.Mul(L/float64(n)*0.32)).Add(o), nz, 0.006, col.Scale(0.66))
				}
			}
			m.SetMat(mat)
			for j := 0; j < k; j++ {
				y := -hw + 2*hw*(float64(j)+0.5)/float64(k)
				p := e.Add(f.X.Mul(y)).Add(sd.Mul(L * 0.5 / float64(n) * 0.2))
				dw := 0.03
				q := p.Add(sd.Mul(-0.035)).Add(v3(0, 0, -0.045-0.025*dtHash(j, int(s+5))))
				cc := col.Scale(0.8 + 0.18*dtHash(j, 3))
				m.Face(cc, p.Add(f.X.Mul(-dw)), p.Add(f.X.Mul(dw)), q)
			}
		} else {
			m.SetMat(MatFlat)
			k := int(hw*2/0.1) + 1
			for i := 0; i < n; i++ {
				t := (float64(i) + 0.5) / float64(n)
				c := lerp3(e, r, t)
				o := nz.Mul(th + 0.01*float64(i%2) + 0.002)
				for j := 0; j < k; j++ {
					y := -hw + 2*hw*(float64(j)+0.25+0.5*float64(i%2))/float64(k)
					p := c.Add(f.X.Mul(y)).Add(o)
					m.Groove(p.Add(sd.Mul(-L/float64(n)*0.34)), p.Add(sd.Mul(L/float64(n)*0.34)), nz, 0.006, col.Scale(0.6))
				}
				m.Groove(c.Add(sd.Mul(-L/float64(n)*0.3)).Add(f.X.Mul(-hw)).Add(o), c.Add(sd.Mul(-L/float64(n)*0.3)).Add(f.X.Mul(hw)).Add(o), nz, 0.008, col.Scale(0.55))
			}
		}
	}
	m.SetMat(MatFlat)
	gx := hx + 0.004
	for j := -3; j <= 3; j++ {
		y := float64(j) * hy / 4
		m.Groove(f.P(gx, y, 0.01), f.P(gx, y, h*(1-math.Abs(y)/hy)-0.01), f.X, 0.007, b.wood.Scale(0.55))
	}
	m.Face(fwwBlk, f.P(gx+0.002, -hy*0.14, h*0.45), f.P(gx+0.002, hy*0.14, h*0.45), f.P(gx+0.002, 0, h*0.66))
	for _, sx := range []float64{-1, 1} {
		p := f.P(sx*(hw+0.02), 0, h+0.03)
		switch b.fac {
		case fwwFGs:
			if sx > 0 {
				m.SetMat(MatBark)
				b.pole(p, p.Add(v3(0, 0, 0.16)), 0.012, b.woodD)
				b.skull(p.Add(v3(0, 0, 0.19)), 0.035)
			} else {
				m.SetMat(MatSkin)
				fwwHorn(m, p, v3(-0.2, 0.5, 0.8), v3(0, 0, 1), 0.16, 0.022, b.bone)
				fwwHorn(m, p, v3(-0.2, -0.5, 0.8), v3(0, 0, 1), 0.16, 0.022, b.bone)
			}
		case fwwFSk:
			m.SetMat(MatMetal)
			xpcSpike(m, p, p.Add(v3(0.02*sx, 0, 0.2)), 0.018, b.iron)
			if sx > 0 {
				m.SetMat(MatFlat)
				m.GlowDot(fwwRift, p.Add(v3(0, 0, 0.1)), 0.025)
			}
		case fwwFLz:
			m.SetMat(MatMetal)
			m.LatheAxis(p, v3(0, 0, 1), 0.08, [][2]float64{{0, 0.015}, {0.4, 0.035}, {0.8, 0.03}, {1, 0}}, 8, b.gold, true)
		case fwwFOg:
			m.SetMat(MatSkin)
			b.tusk(p, v3(sx*0.5, 0, 1), 0.2, 0.025)
		}
	}
	b.roofAge(f, hx, hy, h, ov, col, mat)
	m.SetMat(MatPaint)
}

func (b *fwwB) yurt2(x, y, r, exu, rh float64) {
	m := b.m
	n := 10
	m.SetMat(MatRock)
	for i := 0; i < n*2; i++ {
		a := (float64(i) + 0.3*dtHash(i, 2)) / float64(n*2) * 2 * math.Pi
		if math.Abs(math.Remainder(a, 2*math.Pi)) < 0.32 {
			continue
		}
		sz := 0.028 + 0.014*dtHash(i, 4)
		p := v3(x+math.Cos(a)*r*1.1, y+math.Sin(a)*r*1.1, 0.04+sz*0.45)
		m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z).Yaw(a), sz, sz*1.4, sz*0.6, sz*0.25, b.stone.Scale(0.85+0.25*dtHash(i, 6)), b.stone)
	}
	m.SetMat(MatFur)
	ez := 0.04 + exu
	for i := 0; i < n*3; i++ {
		a := (float64(i) + 0.5) / float64(n*3) * 2 * math.Pi
		ca, sa := math.Cos(a), math.Sin(a)
		t := v3(-sa, ca, 0)
		p := v3(x+ca*r*1.14, y+sa*r*1.14, ez+0.005)
		q := v3(x+ca*r*1.17, y+sa*r*1.17, ez-0.06-0.03*dtHash(i, 7))
		m.Face(b.roof.Scale(0.75+0.2*dtHash(i, 8)), p.Add(t.Mul(-0.035)), p.Add(t.Mul(0.035)), q)
	}
	m.SetMat(MatFlat)
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		ca, sa := math.Cos(a), math.Sin(a)
		p0 := v3(x+ca*r*1.0, y+sa*r*1.0, ez+rh*0.3+0.004)
		p1 := v3(x+ca*r*0.3, y+sa*r*0.3, ez+rh*0.3+rh*0.7*0.68)
		nn := v3(ca, sa, 1.1).Norm()
		m.Groove(p0, p1, nn, 0.008, b.roof.Scale(0.55))
		for k := 1; k < 5; k++ {
			c := lerp3(p0, p1, float64(k)/5)
			tt := v3(-sa, ca, 0).Mul(0.018)
			m.Groove(c.Sub(tt), c.Add(tt), nn, 0.005, b.bone.Scale(0.8))
		}
	}
	if b.age >= 1 {
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff8a30), v3(x, y, exu+rh+0.1), r*0.07)
	}
	if b.age >= 2 {
		m.SetMat(MatBark)
		for _, s := range []float64{-1, 1} {
			b.pole(v3(x+r*1.45, y+s*r*0.32, 0.04), v3(x+r*1.45, y+s*r*0.32, exu*0.8), 0.016, b.woodD)
		}
		m.SetMat(MatCloth)
		m.Face(b.hide.Scale(0.85), v3(x+r*0.98, y-r*0.36, exu*0.92), v3(x+r*0.98, y+r*0.36, exu*0.92), v3(x+r*1.48, y+r*0.36, exu*0.8), v3(x+r*1.48, y-r*0.36, exu*0.8))
		m.SetMat(MatFlat)
		m.Groove(v3(x+r*1.0, y, exu*0.92), v3(x+r*1.47, y, exu*0.8), v3(-0.2, 0, 1), 0.012, b.pc)
	}
	m.SetMat(MatPaint)
}

func (b *fwwB) workshop2() {
	m := b.m
	s := b.s
	A := b.age
	switch b.fac {
	case fwwFGs:
		base := v3(s*0.38, -s*0.12, 0.04)
		top := base.Add(v3(-0.05, 0.05, 0.95))
		m.SetMat(MatBark)
		for k := 0; k < 3; k++ {
			a := float64(k)*2.1 + 0.4
			b.pole(base.Add(v3(math.Cos(a)*0.2, math.Sin(a)*0.2, 0)), top, 0.022, b.woodD)
		}
		arm := top.Add(v3(-0.35, 0.3, 0.1))
		b.pole(top.Add(v3(0.15, -0.12, -0.04)), arm, 0.02, b.wood)
		m.SetMat(MatCloth)
		m.Tube(arm, arm.Add(v3(0, 0, -0.45)), 0.006, 4, hexc(0x8a7a5a))
		m.SetMat(MatScrap)
		b.bxF(WorldFrame().At(arm.X, arm.Y, arm.Z-0.52).Yaw(0.5).Roll(0.2), 0.1, 0.008, 0.07, b.iron.Mix(fwwRust, 0.5))
		for i := 0; i < 6; i++ {
			p := v3(-s*0.36+0.07*dtHash(i, 1), s*0.33-0.1*dtHash(i, 2), 0.05+0.02*float64(i%3))
			b.bxF(WorldFrame().At(p.X, p.Y, p.Z).Yaw(dtHash(i, 3)*3).Roll(0.4*dtHash(i, 4)-0.2), 0.07, 0.05, 0.008, b.iron.Mix(fwwRust, 0.3+0.5*dtHash(i, 5)))
		}
		if A >= 2 {
			m.SetMat(MatBark)
			p := v3(s*0.05, s*0.38, 0.3)
			for _, d := range []float64{-1, 1} {
				b.pole(p, p.Add(v3(d*0.25, 0.02, 0.12)), 0.01, b.woodD)
				m.SetMat(MatCloth)
				m.Face(b.hide, p, p.Add(v3(d*0.25, 0.02, 0.12)), p.Add(v3(d*0.18, 0.02, -0.08)))
				m.SetMat(MatBark)
			}
			b.pole(v3(s*0.05, s*0.38, 0.04), p, 0.012, b.woodD)
		}
	case fwwFSk:
		cx, cy, z := b.lean(-s*0.35, s*0.32, 0.04, 0.09, 2+ternI(A >= 2, 1, 0), 0.28, 2.1)
		b.tinRoof(cx, cy, z, 0.09, 0.16, 0.2)
		m.SetMat(MatMetal)
		b.pipe([]V3{v3(cx+0.05, cy, z+0.05), v3(cx+0.07, cy, z+0.3)}, 0.03, b.iron)
		m.SetMat(MatFlat)
		m.GlowDot(fwwRift, v3(cx+0.07, cy, z+0.34), 0.04)
		g := v3(-s*0.08, -s*0.06-s*0.22-0.03, 0.42)
		m.SetMat(MatMetal)
		m.Torus(g, v3(0, 1, 0), 0.11, 0.016, 12, 4, fwwBrass)
		for k := 0; k < 8; k++ {
			a := float64(k) * math.Pi / 4
			d := v3(math.Cos(a), 0, math.Sin(a))
			m.BevelBox(FrameAlong(g.Add(d.Mul(0.11)), g.Add(d.Mul(0.15)), v3(0, 1, 0)), 0.02, 0.018, 0.01, 0.003, fwwBrass, fwwBrass.Scale(1.2))
			if k < 4 {
				m.Tube(g.Sub(d.Mul(0.1)), g.Add(d.Mul(0.1)), 0.008, 4, b.iron)
			}
		}
		if A >= 1 {
			b.bell(v3(s*0.38, -s*0.35, 0.5), 0.06)
			m.SetMat(MatBark)
			b.pole(v3(s*0.38, -s*0.35, 0.04), v3(s*0.38, -s*0.35, 0.56), 0.014, b.woodD)
		}
	case fwwFLz:
		m.SetMat(MatCut)
		f := WorldFrame().At(-s*0.1, -s*0.05, 0)
		b.bxF(f.At(0, 0, 0.03), s*0.34, s*0.28, 0.03, b.stone.Scale(0.95))
		for _, sx := range []float64{-1, 1} {
			for _, sy := range []float64{-1, 1} {
				p := f.P(sx*s*0.28, sy*s*0.22, 0.06)
				m.LatheAxis(p, v3(0, 0, 1), 0.66, [][2]float64{{0, 0.07}, {0.08, 0.06}, {0.9, 0.055}, {0.95, 0.075}, {1, 0.075}}, 8, b.stone, true)
				b.glyph(p.Add(v3(0.06, 0, 0.35)), v3(1, 0, 0), 0.04)
			}
		}
		if A >= 1 {
			m.SetMat(MatMetal)
			q := f.P(s*0.3, 0, 1.0)
			m.LatheAxis(q, v3(1, 0, 0), 0.015, [][2]float64{{0, 0.1}, {1, 0.09}}, 12, b.gold, true)
			dwhwGlyph(m, Frame{q.Add(v3(0.017, 0, 0)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.08, 2, b.gold.Scale(1.25))
		}
		if A >= 2 {
			b.serpent(f.P(s*0.34, s*0.26, 0.06), v3(1, 0, 0), 0.05)
		}
	case fwwFOg:
		m.SetMat(MatStone)
		p := v3(-s*0.36, s*0.32, 0.04)
		b.stack(p.X, p.Y, p.Z, 8, 0.2, b.stone, [2]float64{0, 0.16}, [2]float64{0.3, 0.14}, [2]float64{0.32, 0.11}, [2]float64{0.9, 0.08}, [2]float64{0.95, 0.1})
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff7a20), p.Add(v3(0.13, 0, 0.12)), 0.06)
		m.GlowDot(hexc(0xff9a40), p.Add(v3(0, 0, 1.02)), 0.05)
		m.SetMat(MatMetal)
		for i := 0; i < 3; i++ {
			a := v3(s*0.1+0.09*float64(i), s*0.36, 0.08+0.07*float64(i/2))
			m.LatheAxis(a, v3(0.2, -1, 0).Norm(), 0.4, [][2]float64{{0, 0.05}, {0.15, 0.045}, {0.85, 0.04}, {1, 0.048}}, 10, b.iron.Scale(0.85+0.1*float64(i)), true)
		}
		if A >= 2 {
			b.skull(v3(-s*0.36+0.17, s*0.32, 0.6), 0.07)
		}
	}
	if A >= 3 && b.fac != fwwFGs {
		b.banner(v3(s*0.42, -s*0.05, 0.04), 1.1, 0.22, b.icon())
	}
	m.SetMat(MatPaint)
}

func (b *fwwB) archDetail(f Frame, z0, hx, hy, h float64, col RGB) {
	m := b.m
	sec := [][2]float64{{-hy, 0}, {-hy * 0.85, h * 0.55}, {-hy * 0.45, h * 0.92}, {0, h}, {hy * 0.45, h * 0.92}, {hy * 0.85, h * 0.55}, {hy, 0}}
	P := func(x float64, q [2]float64, out float64) V3 {
		n := v3(0, q[0], q[1]-h*0.3).Norm()
		return f.P(x, q[0]+n.Y*out, z0+q[1]+n.Z*out)
	}
	N := func(q [2]float64) V3 {
		n := v3(0, q[0], q[1]-h*0.3).Norm()
		return f.Y.Mul(n.Y).Add(f.Z.Mul(n.Z))
	}
	m.SetMat(MatFlat)
	seam := col.Scale(0.6)
	k := int(hx*2/0.16) + 1
	for i := 1; i < k; i++ {
		x := -hx + 2*hx*float64(i)/float64(k)
		for j := 0; j+1 < len(sec); j++ {
			m.Groove(P(x, sec[j], 0.016), P(x, sec[j+1], 0.016), N(sec[j]), 0.008, seam)
		}
	}
	for _, j := range []int{1, 2, 4, 5} {
		m.Groove(P(-hx, sec[j], 0.018), P(hx, sec[j], 0.018), N(sec[j]), 0.008, seam)
		nn := int(hx * 2 / 0.06)
		for s := 0; s < nn; s++ {
			x := -hx + 2*hx*(float64(s)+0.5)/float64(nn)
			d := v3(0, sec[j+1][0]-sec[j-1][0], sec[j+1][1]-sec[j-1][1]).Norm().Mul(0.018)
			q := P(x, sec[j], 0.019)
			m.Groove(q.Sub(f.Y.Mul(d.Y)).Sub(f.Z.Mul(d.Z)), q.Add(f.Y.Mul(d.Y)).Add(f.Z.Mul(d.Z)), N(sec[j]), 0.005, b.bone.Scale(0.75))
		}
	}
	m.SetMat(MatCloth)
	for i, x := range []float64{-hx * 0.45, hx * 0.35} {
		q0, q1 := sec[1+3*i], sec[2+2*i]
		a := P(x-0.07, q0, 0.02)
		bb := P(x+0.08, q0, 0.02)
		c := P(x+0.06, q1, 0.02)
		d := P(x-0.06, q1, 0.02)
		m.Face(col.Scale(0.72+0.08*float64(i)), a, bb, c, d)
	}
	m.SetMat(MatPaint)
}

func (b *fwwB) coneDetail(cx, cy, z0, r0, z1, r1 float64, n int, col RGB, mat Mat) {
	m := b.m
	m.SetMat(MatFlat)
	for i := 0; i < n*3; i++ {
		a := (float64(i) + 0.5) / float64(n*3) * 2 * math.Pi
		ca, sa := math.Cos(a), math.Sin(a)
		p0 := v3(cx+ca*r0*1.005, cy+sa*r0*1.005, z0+0.004)
		p1 := v3(cx+ca*(r1+(r0-r1)*0.15), cy+sa*(r1+(r0-r1)*0.15), z0+(z1-z0)*0.85)
		nn := v3(ca*(z1-z0), sa*(z1-z0), r0-r1).Norm()
		m.Groove(p0, p1, nn, 0.007, col.Scale(0.62))
	}
	for k := 1; k <= 2; k++ {
		t := float64(k) / 3
		z := z0 + (z1-z0)*t
		rr := r0 + (r1-r0)*t
		var prev V3
		for i := 0; i <= n*2; i++ {
			a := float64(i) / float64(n*2) * 2 * math.Pi
			p := v3(cx+math.Cos(a)*rr*1.01, cy+math.Sin(a)*rr*1.01, z)
			if i > 0 {
				nn := v3(math.Cos(a)*(z1-z0), math.Sin(a)*(z1-z0), r0-r1).Norm()
				m.Groove(prev, p, nn, 0.01, col.Scale(0.7))
			}
			prev = p
		}
	}
	m.SetMat(mat)
	for i := 0; i < n*3; i++ {
		a := (float64(i) + 0.5) / float64(n*3) * 2 * math.Pi
		ca, sa := math.Cos(a), math.Sin(a)
		t := v3(-sa, ca, 0)
		p := v3(cx+ca*r0, cy+sa*r0, z0+0.005)
		q := v3(cx+ca*r0*1.03, cy+sa*r0*1.03, z0-0.05-0.03*dtHash(i, 11))
		m.Face(col.Scale(0.78+0.2*dtHash(i, 12)), p.Add(t.Mul(-0.03)), p.Add(t.Mul(0.03)), q)
	}
	m.SetMat(MatPaint)
}

func (b *fwwB) hipDetail(cx, cy, z0, R, z1, r1, rot float64, col RGB, mat Mat) {
	m := b.m
	cor := func(k int, rr, z float64) V3 {
		a := rot + float64(k)*math.Pi/2
		return v3(cx+math.Cos(a)*rr, cy+math.Sin(a)*rr, z)
	}
	m.SetMat(MatFlat)
	for k := 0; k < 4; k++ {
		a, c := cor(k, R, z0), cor(k, r1, z1)
		nn := v3(math.Cos(rot+float64(k)*math.Pi/2), math.Sin(rot+float64(k)*math.Pi/2), 1).Norm()
		m.Groove(a.Add(v3(0, 0, 0.006)), c.Add(v3(0, 0, 0.006)), nn, 0.016, col.Scale(0.6))
		a2, c2 := cor(k+1, R, z0), cor(k+1, r1, z1)
		mid := lerp3(a, a2, 0.5)
		fn := mid.Sub(v3(cx, cy, mid.Z))
		fn = v3(fn.X, fn.Y, 0).Norm()
		fnn := v3(fn.X*(z1-z0), fn.Y*(z1-z0), R*0.7).Norm()
		for j := 1; j < 8; j++ {
			t := float64(j) / 8
			p0 := lerp3(a, a2, t).Add(fnn.Mul(0.006))
			p1 := lerp3(c, c2, t).Add(fnn.Mul(0.006))
			m.Groove(p0, lerp3(p0, p1, 0.85), fnn, 0.006, col.Scale(0.66))
		}
		m.SetMat(mat)
		for j := 0; j < 8; j++ {
			t := (float64(j) + 0.5) / 8
			p := lerp3(a, a2, t)
			d := a2.Sub(a).Norm().Mul(0.03)
			q := p.Add(fn.Mul(0.02)).Add(v3(0, 0, -0.05-0.03*dtHash(j, k)))
			m.Face(col.Scale(0.78+0.2*dtHash(j, k+3)), p.Sub(d), p.Add(d), q)
		}
		m.SetMat(MatFlat)
	}
	m.SetMat(MatPaint)
}

func (b *fwwB) mine2(x, y, r float64) {
	m := b.m
	cx := x - r*0.3
	rad := func(z float64) float64 {
		switch {
		case z < r*0.6:
			return r*1.04 + (r*0.9-r*1.04)*z/(r*0.6)
		default:
			return r*0.9 + (r*0.3-r*0.9)*(z-r*0.6)/(r*0.35)
		}
	}
	surf := func(a, z, out float64) V3 {
		rr := rad(z) + out
		return v3(cx+math.Cos(a)*rr, y+math.Sin(a)*rr, 0.03+z)
	}
	m.SetMat(MatFlat)
	for k, zf := range []float64{0.22, 0.45, 0.7} {
		z := r * zf
		var prev V3
		for i := 0; i <= 14; i++ {
			a := -1.6 + 3.2*float64(i)/14
			p := surf(a, z+0.02*math.Sin(float64(i*3+k)), 0.004)
			if i > 0 {
				m.Groove(prev, p, v3(math.Cos(a), math.Sin(a), 0.3).Norm(), 0.012, b.stone.Scale(0.55))
			}
			prev = p
		}
	}
	m.SetMat(MatRock)
	for i := 0; i < 9; i++ {
		a := -1.5 + 3.0*dtHash(i, 21)
		if math.Abs(a) < 0.45 {
			a += 0.6 * math.Copysign(1, a+1e-9)
		}
		z := r * (0.1 + 0.7*dtHash(i, 22))
		sz := r * (0.07 + 0.06*dtHash(i, 23))
		p := surf(a, z, -sz*0.2)
		m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z).Yaw(a+dtHash(i, 24)).Pitch(0.4*dtHash(i, 25)), sz*1.3, sz, sz*0.7, sz*0.3, b.stone.Scale(0.75+0.3*dtHash(i, 26)), b.stone)
	}
	f := WorldFrame().At(x+r*0.55, y, 0.04)
	switch b.fac {
	case fwwFSk:
		for i := 0; i < 5; i++ {
			a := -1.3 + 2.6*dtHash(i, 31)
			if math.Abs(a) < 0.4 {
				a = 0.9 * math.Copysign(1, a+1e-9)
			}
			z := r * (0.15 + 0.6*dtHash(i, 32))
			p := surf(a, z, -0.01)
			d := v3(math.Cos(a), math.Sin(a), 0.8).Norm()
			m.SetMat(MatCrystal)
			for j := 0; j < 3; j++ {
				dd := d.Add(v3(0.3*float64(j-1), 0.2*float64(j%2), 0)).Norm()
				m.LatheAxis(p, dd, 0.09+0.04*float64(j%2), [][2]float64{{0, 0.022}, {0.6, 0.02}, {1, 0}}, 5, fwwRift.Scale(0.85), true)
			}
			m.SetMat(MatFlat)
			m.GlowDot(fwwRift, p.Add(d.Mul(0.06)), 0.035)
		}
		b.cart(f.P(r*0.9, -0.0, 0), 0.22, 0)
		b.ore(f.P(r*0.9, 0, 0.12), 0.05, fwwRift.Scale(0.6), fwwRift)
	case fwwFLz:
		m.SetMat(MatCut)
		for _, s := range []float64{-1, 1} {
			b.bxF(f.At(0.07, s*r*0.4, r*0.32), 0.05, 0.05, r*0.32, b.stone.Scale(1.08))
		}
		b.bxF(f.At(0.07, 0, r*0.7), 0.06, r*0.5, 0.05, b.stone.Scale(1.12))
		m.SetMat(MatMetal)
		b.bxF(f.At(0.08, 0, r*0.7-0.05), 0.062, r*0.48, 0.008, b.gold)
		b.glyph(f.P(0.14, 0, r*0.7), v3(1, 0, 0), 0.05)
		for i := 0; i < 5; i++ {
			p := f.P(r*0.75+0.05*dtHash(i, 1), r*0.55+0.08*dtHash(i, 2), 0.02)
			dtBlobAt(m, p, 0.025, 0.02, 0.018, 6, b.gold.Scale(0.9+0.2*dtHash(i, 3)))
		}
	case fwwFOg:
		m.SetMat(MatSkin)
		for _, s := range []float64{-1, 1} {
			b.pole(f.P(0.1, s*r*0.5, 0), f.P(0.12, s*r*0.3, r*0.8), 0.03, b.bone)
			b.pole(f.P(0.12, s*r*0.3, r*0.8), f.P(0.12, 0, r*0.9), 0.028, b.bone)
		}
		b.skull(f.P(0.16, 0, r*0.9), 0.08)
		b.ore(f.P(r*0.8, r*0.55, 0), 0.07, b.stone.Scale(0.8), hexc(0xb08a50))
	default:
		m.SetMat(MatPlank)
		for i := 0; i < 4; i++ {
			b.bxF(f.At(0.06, -r*0.3+0.2*r*float64(i), r*0.3).Roll(0.1*float64(i%2)-0.05), 0.01, 0.04, r*0.3, b.wood.Scale(0.9+0.08*float64(i%2)))
		}
		b.ore(f.P(r*0.8, r*0.55, 0), 0.07, b.stone.Scale(0.8), hexc(0x9a7a4a))
		b.daub(f.At(0.075, r*0.18, r*0.45), 0.05)
	}
	m.SetMat(MatPaint)
}

func (b *fwwB) tower2(r, h float64, top V3) {
	m := b.m
	A := b.age
	b.crate(v3(r*1.6, -r*1.3, 0.04), 0.06, 0.3)
	if A >= 1 {
		b.barrel(v3(r*1.75, -r*0.7, 0.04), 0.045, 0.1)
	}
	if A >= 2 {
		b.crate(v3(r*1.3, -r*1.75, 0.04), 0.05, 0.9)
	}
	switch b.fac {
	case fwwFGs, fwwFOg:
		m.SetMat(MatCloth)
		rope := hexc(0x8a7a5a)
		for _, sx := range []float64{-1, 1} {
			for _, sy := range []float64{-1, 1} {
				for _, zf := range []float64{0.45, 0.75} {
					k := 1.1 - 0.35*zf
					if b.fac == fwwFOg {
						k = 0.8 - 0.15*(zf-0.2)/0.8
					}
					p := v3(sx*r*k, sy*r*k, h*zf)
					m.Torus(p, v3(0, 0, 1), 0.065, 0.012, 8, 3, rope)
				}
			}
		}
		m.SetMat(MatFlat)
		for j := -2; j <= 2; j++ {
			y := float64(j) * r * 0.38
			m.Groove(v3(r*1.0+0.002, y, h+0.025), v3(r*1.0+0.002, y, h+0.075), v3(1, 0, 0), 0.008, b.woodD.Scale(0.6))
			m.Groove(v3(y, r*1.0+0.002, h+0.025), v3(y, r*1.0+0.002, h+0.075), v3(0, 1, 0), 0.008, b.woodD.Scale(0.6))
		}
		m.SetMat(MatPlank)
		if b.fac == fwwFGs {
			fwwShield(m, Frame{v3(r*1.0, -r*0.45, h+0.13), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0, 0.4, b.pc.Mix(b.wood, 0.3), b.iron, b.bone)
			if A >= 2 {
				fwwShield(m, Frame{v3(-r*0.4, r*1.0, h+0.13), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, 1, 0.36, b.iron, fwwRust, b.red)
			}
		} else {
			m.SetMat(MatSkin)
			for j := 0; j < 2; j++ {
				p := v3(r*0.6*float64(1-2*j), r*1.12, h-0.02)
				m.Tube(p, p.Add(v3(0, 0, -0.08)), 0.005, 3, b.iron)
				dtBlobAt(m, p.Add(v3(0, 0, -0.15)), 0.04, 0.035, 0.07, 7, hexc(0x9a3a2a))
			}
		}
		b.drape(Frame{v3(0, r*1.02, h+0.04), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, math.Min(0.07, r*0.3), 0.22)
	case fwwFSk:
		m.SetMat(MatMetal)
		q := top.Add(v3(r*1.1, r*0.5, -0.02))
		m.Tube(q, q.Add(v3(0, 0, -0.08)), 0.005, 4, b.iron)
		b.bell(q.Add(v3(0, 0, -0.08)), 0.045)
		for j := 0; j < 6; j++ {
			p := top.Add(v3(r*1.12, -r*0.4, -0.03-0.035*float64(j)))
			m.Torus(p, v3(float64(j%2), float64(1-j%2), 0), 0.012, 0.004, 6, 3, b.iron)
		}
		b.riftLamp(v3(r*1.5, r*1.2, 0.04), 0.4)
	case fwwFLz:
		b.brazier(v3(r*1.55, r*1.55, 0.04), 0.045)
		b.brazier(v3(r*1.55, -r*1.55, 0.04), 0.045)
		if A >= 2 {
			b.serpent(v3(r*1.45, 0, 0.06), v3(1, 0, 0), 0.04)
		}
	}
	if A >= 1 && b.fac != fwwFLz {
		for _, s := range []float64{-1, 1} {
			b.torch(top.Add(v3(r*0.9, s*r*0.9, 0)), 0.16)
		}
	}
	m.SetMat(MatPaint)
}

func (b *fwwB) moundDetail(cx, cy, r, h float64) {
	m := b.m
	rad := func(z float64) float64 {
		if z < h*0.6 {
			return r*1.1 + (r*0.8-r*1.1)*z/(h*0.6)
		}
		return r*0.8 + (r*0.3-r*0.8)*(z-h*0.6)/(h*0.4)
	}
	surf := func(a, z, out float64) V3 {
		rr := rad(z) + out
		return v3(cx+math.Cos(a)*rr, cy+math.Sin(a)*rr, 0.03+z)
	}
	m.SetMat(MatFlat)
	for k, zf := range []float64{0.25, 0.5, 0.75} {
		var prev V3
		for i := 0; i <= 12; i++ {
			a := -0.4 + 2.4*float64(i)/12
			p := surf(a, h*zf+0.015*math.Sin(float64(i*5+k)), 0.004)
			if i > 0 {
				m.Groove(prev, p, v3(math.Cos(a), math.Sin(a), 0.4).Norm(), 0.012, b.stoneD.Scale(0.6))
			}
			prev = p
		}
	}
	m.SetMat(MatRock)
	for i := 0; i < 7; i++ {
		a := -0.3 + 2.2*dtHash(i, 41)
		z := h * (0.08 + 0.7*dtHash(i, 42))
		sz := r * (0.08 + 0.06*dtHash(i, 43))
		p := surf(a, z, -sz*0.2)
		m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z).Yaw(a).Pitch(0.3*dtHash(i, 44)), sz*1.3, sz, sz*0.7, sz*0.3, b.stoneD.Scale(0.95+0.3*dtHash(i, 45)), b.stoneD)
	}
	m.SetMat(MatPlank)
	for i := 0; i < 3; i++ {
		a := 0.5 + 0.35*float64(i)
		p0 := surf(a, h*0.05, 0.01)
		p1 := surf(a+0.05, h*0.55, 0.01)
		m.BevelBox(FrameAlong(p0, p1, v3(math.Cos(a), math.Sin(a), 0)), p1.Sub(p0).Len()/2, 0.035, 0.008, 0.003, b.wood.Scale(0.9+0.1*float64(i%2)), b.wood)
	}
	for i := 0; i < 3; i++ {
		a := 1.2 + 0.25*float64(i)
		p := surf(a, h*(0.3+0.15*float64(i)), 0.005)
		q := surf(a+0.15, h*(0.35+0.15*float64(i)), 0.005)
		m.SetMat(MatFlat)
		m.Groove(p, q, v3(math.Cos(a), math.Sin(a), 0.3).Norm(), 0.014, fwwRift.Scale(0.8))
		m.GlowDot(fwwRift, lerp3(p, q, 0.5), 0.022)
	}
	m.SetMat(MatSkin)
	for i := 0; i < 3; i++ {
		p := v3(cx+r*(1.2+0.15*dtHash(i, 1)), cy+r*(0.3*float64(i)-0.6), 0.05)
		q := p.Add(v3(0.03, 0.06, 0))
		m.Tube(p, q, 0.008, 4, b.bone)
	}
	m.SetMat(MatPaint)
}

func (b *fwwB) roofAge(f Frame, hx, hy, h, ov float64, col RGB, mat Mat) {
	m := b.m
	A := b.age
	if A < 1 || hy < 0.18 || hx < 0.2 {
		return
	}
	run, rise := hy+ov, h+0.05
	nd := 1
	if A >= 2 && hx > 0.3 {
		nd = 2
	}
	for i := 0; i < nd; i++ {
		xd := hx * (0.35 - 0.7*float64(i))
		if nd == 1 {
			xd = hx * 0.15
		}
		t := 0.32
		ys := run * (1 - t)
		zs := -0.05 + rise*t
		w := math.Min(0.09, hx*0.22)
		dh := math.Min(0.13, h*0.4)
		d := dh * run / rise
		m.SetMat(ternMat(b.fac == fwwFLz, MatMud, MatPlank))
		fva := ternRGB(b.fac == fwwFLz, hexc(0xb8a070), b.wood)
		m.BevelBox(f.At(xd, ys-d/2+0.01, zs+dh/2), w, d/2+0.01, dh/2, 0.004, fva, fva.Scale(1.08))
		m.SetMat(MatFlat)
		fy := ys + 0.012
		gl := ternRGB(b.fac == fwwFSk, fwwRift.Scale(0.7), hexc(0xd88a38))
		m.Face(gl, f.P(xd-w*0.55, fy, zs+dh*0.2), f.P(xd+w*0.55, fy, zs+dh*0.2), f.P(xd+w*0.55, fy, zs+dh*0.8), f.P(xd-w*0.55, fy, zs+dh*0.8))
		m.Groove(f.P(xd, fy+0.002, zs+dh*0.2), f.P(xd, fy+0.002, zs+dh*0.8), f.Y, 0.008, b.woodD)
		m.Groove(f.P(xd-w*0.55, fy+0.002, zs+dh*0.5), f.P(xd+w*0.55, fy+0.002, zs+dh*0.5), f.Y, 0.008, b.woodD)
		m.SetMat(mat)
		rz := zs + dh + w*0.8
		yb := ys - d - 0.02
		yf := ys + 0.04
		ww := w + 0.025
		m.Face(col.Scale(0.95), f.P(xd-ww, yf, zs+dh), f.P(xd, yf, rz), f.P(xd, yb, rz), f.P(xd-ww, yb, zs+dh))
		m.Face(col, f.P(xd+ww, yb, zs+dh), f.P(xd, yb, rz), f.P(xd, yf, rz), f.P(xd+ww, yf, zs+dh))
		m.SetMat(MatPlank)
		m.Face(fva.Scale(0.9), f.P(xd-w, ys+0.011, zs+dh), f.P(xd+w, ys+0.011, zs+dh), f.P(xd, ys+0.011, rz-0.01))
	}
	if A >= 3 && b.fac != fwwFLz {
		p := f.P(-hx*0.55, -hy*0.3, 0)
		z0 := h * 0.55
		if b.fac == fwwFSk {
			m.SetMat(MatMetal)
			m.LatheAxis(v3(p.X, p.Y, f.O.Z+z0), v3(0, 0, 1), h*0.45+0.28, [][2]float64{{0, 0.035}, {0.85, 0.035}, {0.9, 0.05}, {1, 0.045}}, 10, b.iron, true)
			m.SetMat(MatFlat)
			m.GlowDot(fwwRift, v3(p.X, p.Y, f.O.Z+h+0.3), 0.04)
		} else {
			m.SetMat(MatStone)
			b.stack(p.X, p.Y, f.O.Z+z0, 4, 0.3, b.stone, [2]float64{0, 0.065}, [2]float64{h*0.45 + 0.2, 0.055}, [2]float64{h*0.45 + 0.21, 0.07}, [2]float64{h*0.45 + 0.26, 0.07})
			m.SetMat(MatFlat)
			for k := 1; k < 4; k++ {
				z := f.O.Z + z0 + (h*0.45+0.2)*float64(k)/4
				m.Groove(v3(p.X+0.05, p.Y-0.03, z), v3(p.X+0.03, p.Y+0.05, z), v3(1, 1, 0), 0.006, b.stone.Scale(0.55))
			}
			m.GlowDot(hexc(0xff8a30), v3(p.X, p.Y, f.O.Z+h+0.3), 0.035)
		}
	}
	m.SetMat(MatPaint)
}

func dwhwK(t, w, f, b float64) DtK {
	return DtK{T: t, W: w, F: f, B: b}
}

func dwhwTube(m *Mesh, pts []V3, up V3, w0, h0, w1, h1 float64, col RGB) {
	old := m.cur
	m.dtBegin(old.Layer, DtOrganic)
	dtLoft(m, pts, up, []DtK{dwhwK(0, w0/2, h0/2, h0/2), dwhwK(1, w1/2, h1/2, h1/2)}, 10, max(4, len(pts)*3), col)
	m.cur = old
}

func dwhwGlyph(m *Mesh, f Frame, s float64, fac int, col RGB) {
	old := m.SetMat(MatFlat)
	P := func(y, z float64) V3 {
		return f.P(0, y*s, z*s)
	}
	switch fac {
	case 0:
		for _, d := range []float64{-1, 1} {
			m.Face(col, P(d*0.12, 0.42), P(d*0.72, 0.62), P(d*0.5, 0.18))
		}
		var up, dn []V3
		for j := 0; j <= 6; j++ {
			y := -0.72 + 0.24*float64(j)
			up = append(up, P(y, -0.1-0.2*float64(j%2)))
			dn = append(dn, P(y, -0.52-0.2*float64((j+1)%2)))
		}
		for j := 0; j < 6; j++ {
			m.Face(col, up[j], up[j+1], dn[j+1], dn[j])
		}
	case 1:
		bar := func(a, b [2]float64, w float64) {
			dx, dz := b[0]-a[0], b[1]-a[1]
			l := math.Hypot(dx, dz)
			nx, nz := -dz/l*w, dx/l*w
			m.Face(col, P(a[0]-nx, a[1]-nz), P(b[0]-nx, b[1]-nz), P(b[0]+nx, b[1]+nz), P(a[0]+nx, a[1]+nz))
		}
		A, B, C := [2]float64{-0.6, 0.4}, [2]float64{0.6, 0.4}, [2]float64{0, -0.7}
		bar(A, B, 0.08)
		bar(B, C, 0.08)
		bar(C, A, 0.08)
		bar(A, [2]float64{-0.85, 0.85}, 0.06)
		bar(B, [2]float64{0.85, 0.85}, 0.06)
		bar([2]float64{0, 0.4}, [2]float64{0, -0.1}, 0.06)
	case 2:
		var pts []V3
		for j := 0; j < 16; j++ {
			a := float64(j) / 16 * 2 * math.Pi
			rr := 0.45 + 0.4*float64(j%2)
			pts = append(pts, P(math.Cos(a)*rr, math.Sin(a)*rr))
		}
		m.Face(col, pts...)
	default:
		var pts []V3
		for j := 0; j < 10; j++ {
			a := float64(j) / 10 * 2 * math.Pi
			pts = append(pts, P(math.Cos(a)*0.62, math.Sin(a)*0.5))
		}
		m.Face(fwwBlk, pts...)
		q := f.X.Mul(0.002 * s)
		for j := 0; j < 10; j++ {
			a := (float64(j) + 0.5) / 10 * 2 * math.Pi
			da := 0.22
			m.Face(col, P(math.Cos(a-da)*0.66, math.Sin(a-da)*0.54).Add(q), P(math.Cos(a+da)*0.66, math.Sin(a+da)*0.54).Add(q), P(math.Cos(a)*0.25, math.Sin(a)*0.18).Add(q))
		}
	}
	m.SetMat(old)
}

const (
	fleIronvale = iota
	fleAshland
	_
	_
)

type fleBS struct {
	Fac, Age                                               int
	S                                                      float64
	Stone, Stone2, Roof, Wood, Iron, Trim, Glow, PC, Cloth RGB
	Mark, Win, Shadow                                      RGB
	SM, RM                                                 Mat
	C                                                      *SFBCtx
	cvX, cvY, cvR, cvH                                     float64
	cvN                                                    int
	noJoints                                               bool
}

func fleStyle(c *SFBCtx) *fleBS {
	b := &fleBS{Age: c.Age, S: c.S, PC: c.PC, C: c, Shadow: hexc(0x0e0c0b)}
	switch c.F.Key {
	case "fwc_atlantica":
		b.Fac = fleAshland
		b.Stone, b.Stone2, b.Roof = hexc(0x3c3431), hexc(0x4d4039), hexc(0x2c2829)
		b.Wood, b.Iron, b.Trim = hexc(0x4a3524), hexc(0x302d2e), hexc(0x6e3c24)
		b.Glow, b.Cloth, b.Mark, b.Win = hexc(0xff6a22), hexc(0x1e1817), hexc(0xd8321e), hexc(0xff7a30)
		b.SM, b.RM = MatStone, MatMetal
	case "fwc_cavern":
		b.Fac = fleGob
		b.Stone, b.Stone2, b.Roof = hexc(0x6c6656), hexc(0x575041), hexc(0x77604a)
		b.Wood, b.Iron, b.Trim = hexc(0x6a5034), hexc(0x4a4640), hexc(0xd6ccb0)
		b.Glow, b.Cloth, b.Mark, b.Win = hexc(0xffa040), hexc(0x6a5038), hexc(0xd6ccb0), hexc(0xffa040)
		b.SM, b.RM = MatRock, MatFur
	case "fwc_north":
		b.Fac = fleAng
		b.Stone, b.Stone2, b.Roof = hexc(0x5a6570), hexc(0x434d58), hexc(0x2e3644)
		b.Wood, b.Iron, b.Trim = hexc(0x4a4038), hexc(0x3a4048), hexc(0xb6c6d2)
		b.Glow, b.Cloth, b.Mark, b.Win = hexc(0x9ed7e8), hexc(0x252e40), hexc(0xc8d8e2), hexc(0x9ed7e8)
		b.SM, b.RM = MatCut, MatSlate
	default:
		b.Fac = fleIronvale
		b.Stone, b.Stone2, b.Roof = hexc(0x3d403f), hexc(0x56534c), hexc(0x30343a)
		b.Wood, b.Iron, b.Trim = hexc(0x5a4430), hexc(0x3c3f42), hexc(0x8c9190)
		b.Glow, b.Cloth, b.Mark, b.Win = hexc(0xf08a30), hexc(0x1b1b1c), hexc(0xece8dc), hexc(0xf0a050)
		b.SM, b.RM = MatCut, MatSlate
	}
	return b
}

func fleRingZ(m *Mesh, cx, cy float64, zs, rs []float64, n int, rot float64, col RGB, cap bool) {
	rot -= math.Pi / float64(n)
	k := 1 / math.Cos(math.Pi/float64(n))
	pt := func(i, j int) V3 {
		a := rot + 2*math.Pi*float64(j)/float64(n)
		return v3(cx+rs[i]*k*math.Cos(a), cy+rs[i]*k*math.Sin(a), zs[i])
	}
	for i := 1; i < len(zs); i++ {
		for j := 0; j < n; j++ {
			c := col
			if rs[i] < rs[i-1]-1e-6 && zs[i]-zs[i-1] < (rs[i-1]-rs[i])*1.5 {
				c = col.Scale(1.08)
			}
			m.Face(c, pt(i-1, j), pt(i-1, (j+1)%n), pt(i, (j+1)%n), pt(i, j))
		}
	}
	if cap {
		top := len(zs) - 1
		pts := make([]V3, n)
		for j := range pts {
			pts[j] = pt(top, j)
		}
		m.Face(col.Scale(1.1), pts...)
	}
}

func fleBlk(m *Mesh, cx, cy, z0, z1, w0, d0, w1, d1 float64, side, top RGB) {
	a := [4][2]float64{{1, 1}, {-1, 1}, {-1, -1}, {1, -1}}
	lo := func(i int) V3 {
		return v3(cx+a[i][0]*w0/2, cy+a[i][1]*d0/2, z0)
	}
	hi := func(i int) V3 {
		return v3(cx+a[i][0]*w1/2, cy+a[i][1]*d1/2, z1)
	}
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		m.Face(side, lo(i), lo(j), hi(j), hi(i))
	}
	m.Face(top, hi(0), hi(1), hi(2), hi(3))
}

func fleBox(m *Mesh, x, y, z, hx, hy, hz float64, side, top RGB) {
	m.BevelBox(WorldFrame().At(x, y, z), hx, hy, hz, math.Min(0.012, math.Min(hx, math.Min(hy, hz))*0.3), side, top)
}

func (b *fleBS) ground(m *Mesh, hw float64) {
	if b.Fac == fleGob {
		m.SetMat(MatGround)
		fleBlk(m, 0, 0, 0, 0.06, hw*2, hw*2, hw*1.94, hw*1.94, b.Stone2.Scale(0.7), hexc(0x5a5040))
		for i := 0; i < 5+b.Age; i++ {
			a := float64(i)*2.4 + 0.3
			r := hw * (0.72 + 0.2*float64(i%3)/2)
			fleRock(m, v3(math.Cos(a)*r, math.Sin(a)*r, 0.05), 0.05+0.02*float64(i%3), b.Stone2, i)
		}
		if !dlteOff {
			b.cavern(m, hw)
		}
		return
	}
	m.SetMat(MatCut)
	fleBlk(m, 0, 0, 0, 0.05, hw*2, hw*2, hw*1.98, hw*1.98, b.Stone2.Scale(0.6), b.Stone2.Scale(0.75))
	if b.Age >= 1 {
		m.SetMat(MatStone)
		fleBlk(m, 0, 0, 0.05, 0.08, hw*1.9, hw*1.9, hw*1.86, hw*1.86, b.Stone2.Scale(0.8), b.Stone2.Scale(0.95))
	}
	if !dlteOff {
		b.paving(m, hw)
	}
}

func (b *fleBS) door(m *Mesh, p V3, ax int, w, h float64) {
	if !dlteOff {
		b.doorD(m, p, ax, w, h)
		return
	}
	n, t := v3(1, 0, 0), v3(0, 1, 0)
	if ax == 1 {
		n, t = v3(0, 1, 0), v3(1, 0, 0)
	}
	P := func(u, z, o float64) V3 {
		return p.Add(t.Mul(u)).Add(n.Mul(o)).Add(v3(0, 0, z))
	}
	arch := func(s, o float64) []V3 {
		hw := w / 2 * s
		top := h * (0.62 + 0.38*s)
		return []V3{P(-hw, 0, o), P(hw, 0, o), P(hw, top*0.72, o), P(hw*0.62, top*0.93, o), P(0, top, o), P(-hw*0.62, top*0.93, o), P(-hw, top*0.72, o)}
	}
	if b.Fac == fleAshland {
		arch = func(s, o float64) []V3 {
			hw := w / 2 * s
			top := h * (0.62 + 0.38*s)
			return []V3{P(-hw, 0, o), P(hw, 0, o), P(hw, top*0.6, o), P(hw*0.4, top*0.88, o), P(0, top, o), P(-hw*0.4, top*0.88, o), P(-hw, top*0.6, o)}
		}
	}
	m.SetMat(MatCut)
	m.Face(b.Stone2.Scale(1.1), arch(1.28, 0.012)...)
	m.SetMat(MatFlat)
	m.Face(b.Shadow, arch(1.0, 0.018)...)
	m.SetMat(MatPlank)
	m.Face(b.Wood.Scale(0.9), arch(0.86, 0.022)...)
	m.SetMat(MatMetal)
	for _, z := range []float64{0.22, 0.55} {
		m.Face(b.Iron, P(-w*0.43, h*z, 0.026), P(w*0.43, h*z, 0.026), P(w*0.43, h*z+0.035, 0.026), P(-w*0.43, h*z+0.035, 0.026))
	}
	m.Face(b.Iron, P(-0.008, 0, 0.026), P(0.008, 0, 0.026), P(0.008, h*0.86, 0.026), P(-0.008, h*0.86, 0.026))
	m.SetMat(MatCut)
	fleBox(m, P(0, h*1.0, 0.02).X, P(0, h*1.0, 0.02).Y, P(0, h*1.0, 0.02).Z, 0.03+0.01*float64(ax), 0.03+0.01*float64(1-ax), 0.04, b.Stone2.Scale(1.15), b.Stone2.Scale(1.2))
}

func (b *fleBS) win(m *Mesh, p V3, ax int, w, h float64, lit bool) {
	if !dlteOff {
		b.winD(m, p, ax, w, h, lit)
		return
	}
	n, t := v3(1, 0, 0), v3(0, 1, 0)
	if ax == 1 {
		n, t = v3(0, 1, 0), v3(1, 0, 0)
	}
	P := func(u, z, o float64) V3 {
		return p.Add(t.Mul(u)).Add(n.Mul(o)).Add(v3(0, 0, z))
	}
	m.SetMat(MatFlat)
	pts := []V3{P(-w/2, 0, 0.014), P(w/2, 0, 0.014), P(w/2, h*0.8, 0.014), P(0, h, 0.014), P(-w/2, h*0.8, 0.014)}
	if b.Fac == fleAng || b.Fac == fleIronvale {
		pts = []V3{P(-w/2, 0, 0.014), P(w/2, 0, 0.014), P(w/2, h*0.75, 0.014), P(w*0.25, h*0.95, 0.014), P(0, h, 0.014), P(-w*0.25, h*0.95, 0.014), P(-w/2, h*0.75, 0.014)}
	}
	if lit {
		m.Glow(b.Win.Scale(0.85), pts...)
	} else {
		m.Face(b.Shadow, pts...)
	}
	m.SetMat(MatCut)
	c := P(0, -0.012, 0.016)
	if ax == 0 {
		fleBox(m, c.X, c.Y, c.Z, 0.016, w*0.75, 0.012, b.Stone2.Scale(1.1), b.Stone2.Scale(1.2))
	} else {
		fleBox(m, c.X, c.Y, c.Z, w*0.75, 0.016, 0.012, b.Stone2.Scale(1.1), b.Stone2.Scale(1.2))
	}
	if b.Fac == fleAshland {
		m.SetMat(MatMetal)
		xpcSpike(m, P(-w*0.4, h*1.02, 0.01), P(-w*0.7, h*1.35, 0.06), 0.012, b.Iron)
		xpcSpike(m, P(w*0.4, h*1.02, 0.01), P(w*0.7, h*1.35, 0.06), 0.012, b.Iron)
	}
}

type fleHO struct {
	Door, Win  bool
	Taper      float64
	RoofH      float64
	Buttress   bool
	Lit        bool
	Flat       bool
	DoorW      float64
	TimberWall bool
}

func (b *fleBS) hall(m *Mesh, cx, cy, w, d, h float64, o fleHO) float64 {
	z0 := 0.06
	tp := o.Taper
	if tp == 0 && b.Fac == fleAshland {
		tp = 0.07
	}
	m.SetMat(MatCut)
	fleBlk(m, cx, cy, z0-0.02, z0+0.1, w+0.08, d+0.08, w+0.05, d+0.05, b.Stone2.Scale(0.85), b.Stone2)
	wallCol := b.Stone
	if o.TimberWall {
		m.SetMat(MatLog)
		wallCol = b.Wood
	} else {
		m.SetMat(b.SM)
	}
	w1, d1 := w*(1-tp), d*(1-tp)
	fleBlk(m, cx, cy, z0+0.1, z0+h, w, d, w1, d1, wallCol, wallCol.Scale(1.1))
	if !dlteOff {
		b.wallSkin(m, cx, cy, w, d, w1, d1, z0+0.1, z0+h-0.06, o.TimberWall)
	}
	if o.TimberWall {
		m.SetMat(MatBark)
		for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			m.Rod(v3(cx+q[0]*w/2, cy+q[1]*d/2, z0), v3(cx+q[0]*w1/2, cy+q[1]*d1/2, z0+h+0.04), 0.035, 0.03, 6, b.Wood.Scale(0.8))
		}
	}
	if !o.TimberWall {
		m.SetMat(MatCut)
		fleBlk(m, cx, cy, z0+h-0.06, z0+h, w1+0.04, d1+0.04, w1+0.05, d1+0.05, b.Stone2.Scale(1.05), b.Stone2.Scale(1.1))
	}
	if o.Buttress || b.Age >= 1 && !o.TimberWall {
		m.SetMat(b.SM)
		bw := 0.07 + 0.01*float64(b.Age)
		for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}} {
			x, y := cx+q[0]*w/2, cy+q[1]*d/2
			fleBlk(m, x, y, z0, z0+h*0.82, bw*2.2, bw*2.2, bw*1.2, bw*1.2, b.Stone.Scale(0.92), b.Stone2)
		}
		if w > 0.9 {
			for _, s := range []float64{-1, 1} {
				fleBlk(m, cx+w/2+bw*0.4, cy+s*(o.DoorW/2+0.12+0.15*w*0.1), z0, z0+h*0.7, bw*1.4, bw*1.6, bw*0.6, bw, b.Stone.Scale(0.95), b.Stone2)
			}
		}
	}
	dw := o.DoorW
	if dw == 0 {
		dw = math.Min(0.36, d*0.32)
	}
	if o.Door {
		b.door(m, v3(cx+w/2*(1-tp*0.12), cy, z0+0.1), 0, dw, math.Min(h*0.7, dw*1.6))
	}
	if o.Win {
		ww, exu := 0.05+0.01*float64(b.Age), math.Min(0.2, h*0.28)
		zw := z0 + h*0.5
		lit := o.Lit || b.Age >= 2
		ny := int(math.Max(1, math.Floor(d/0.42)))
		for i := 0; i < ny; i++ {
			y := cy - d/2 + d*(float64(i)+0.5)/float64(ny)
			if o.Door && math.Abs(y-cy) < dw*0.8 {
				continue
			}
			b.win(m, v3(cx+w/2*(1-tp*0.5), y, zw), 0, ww, exu, lit)
		}
		nx := int(math.Max(1, math.Floor(w/0.42)))
		for i := 0; i < nx; i++ {
			x := cx - w/2 + w*(float64(i)+0.5)/float64(nx)
			b.win(m, v3(x, cy+d/2*(1-tp*0.5), zw), 1, ww, exu, lit)
		}
	}
	if o.Flat {
		b.parapet(m, cx, cy, w1, d1, z0+h)
		return z0 + h + 0.12
	}
	return b.roof(m, cx, cy, w1+0.02, d1+0.02, z0+h, o.RoofH)
}

func (b *fleBS) parapet(m *Mesh, cx, cy, w, d, z float64) {
	m.SetMat(b.SM)
	t := 0.05
	for _, e := range [][4]float64{{cx, cy + d/2 - t/2, w, t}, {cx, cy - d/2 + t/2, w, t}, {cx + w/2 - t/2, cy, t, d}, {cx - w/2 + t/2, cy, t, d}} {
		fleBlk(m, e[0], e[1], z, z+0.06, e[2], e[3], e[2], e[3], b.Stone.Scale(0.95), b.Stone2)
	}
	step := 0.16
	for _, side := range []int{0, 1, 2, 3} {
		L := w
		if side >= 2 {
			L = d
		}
		n := int(L / step)
		for i := 0; i < n; i++ {
			u := -L/2 + step*(float64(i)+0.5)
			var x, y float64
			switch side {
			case 0:
				x, y = cx+u, cy+d/2-t/2
			case 1:
				x, y = cx+u, cy-d/2+t/2
			case 2:
				x, y = cx+w/2-t/2, cy+u
			default:
				x, y = cx-w/2+t/2, cy+u
			}
			if b.Fac == fleAshland {
				m.SetMat(MatMetal)
				xpcSpike(m, v3(x, y, z+0.05), v3(x, y, z+0.16), 0.02, b.Iron)
				continue
			}
			if i%2 == 0 {
				m.SetMat(b.SM)
				fleBox(m, x, y, z+0.09, t*0.55, t*0.55, 0.035, b.Stone, b.Stone2.Scale(1.1))
			}
		}
	}
}

func (b *fleBS) roof(m *Mesh, cx, cy, w, d, z, rh float64) float64 {
	along := v3(1, 0, 0)
	across := v3(0, 1, 0)
	L, A := w, d
	if d > w {
		along, across = across, along
		L, A = d, w
	}
	if rh == 0 {
		switch b.Fac {
		case fleAng:
			rh = A * 0.85
		case fleAshland:
			rh = A * 0.62
		case fleGob:
			rh = A * 0.5
		default:
			rh = A * 0.42
		}
	}
	ov := 0.06
	th := 0.035
	f := Frame{v3(cx, cy, z), across, along, v3(0, 0, 1)}
	half := A/2 + ov
	prof := [][2]float64{{-half, -ov * 0.5}, {0, rh}, {half, -ov * 0.5}, {half - th, -ov*0.5 - th*0.2}, {0, rh - th*1.6}, {-half + th, -ov*0.5 - th*0.2}}
	m.SetMat(b.RM)
	rc := b.Roof
	if b.Fac == fleAshland && b.Age < 1 || b.Fac == fleGob {
		m.SetMat(MatFur)
		rc = b.Roof
		if b.Fac == fleAshland {
			rc = hexc(0x5a4636)
		}
	}
	m.Extrude(f, prof, -L/2-ov, L/2+ov, 0.006, rc, rc.Scale(0.85))
	if !dlteOff {
		b.roofSkin(m, f, half, L, ov, rh, b.Fac == fleAshland && b.Age < 1 || b.Fac == fleGob)
	}
	if b.Fac == fleAshland && b.Age >= 1 || b.Fac == fleIronvale && b.Age >= 2 {
		m.SetMat(MatMetal)
		n := int(L/0.22) + 1
		for i := 0; i <= n; i++ {
			u := -L/2 + L*float64(i)/float64(n)
			for _, sd := range []float64{-1, 1} {
				m.Rod(f.P(sd*(half-0.01), u, -ov*0.5+0.012), f.P(sd*0.02, u, rh+0.006), 0.008, 0.008, 3, b.Iron.Scale(1.25))
			}
		}
	}
	m.SetMat(b.SM)
	if b.Fac == fleGob {
		m.SetMat(MatPlank)
	}
	for _, s := range []float64{-1, 1} {
		g := Frame{f.O.Add(along.Mul(s * L / 2)), across, along, v3(0, 0, 1)}
		m.Face(fleTC(b.Fac == fleGob, b.Wood, b.Stone), g.P(-A/2, 0, 0), g.P(A/2, 0, 0), g.P(0, 0, rh*0.94))
	}
	m.SetMat(MatMetal)
	ridge0, ridge1 := f.P(0, -L/2-ov, rh+0.005), f.P(0, L/2+ov, rh+0.005)
	switch b.Fac {
	case fleIronvale:
		m.Rod(ridge0, ridge1, 0.022, 0.022, 4, b.Iron)
		if b.Age >= 1 {
			for _, p := range []V3{ridge0, ridge1} {
				xpcSpike(m, p, p.Add(v3(0, 0, 0.16+0.03*float64(b.Age))), 0.025, b.Iron)
			}
		}
	case fleAshland:
		m.Rod(ridge0, ridge1, 0.025, 0.025, 4, b.Iron)
		n := int(L/0.18) + 1
		for i := 0; i <= n; i++ {
			p := lerp3(ridge0, ridge1, float64(i)/float64(n))
			hh := 0.08 + 0.05*float64(i%2)
			if i == 0 || i == n {
				hh = 0.22 + 0.04*float64(b.Age)
			}
			xpcSpike(m, p, p.Add(v3(0, 0, hh)), 0.02, b.Iron)
		}
	case fleAng:
		m.Rod(ridge0, ridge1, 0.018, 0.018, 4, b.Iron)
		for _, p := range []V3{ridge0, ridge1} {
			m.Rod(p, p.Add(v3(0, 0, 0.2+0.05*float64(b.Age))), 0.02, 0.003, 5, b.Trim)
		}
		n := int(L / 0.14)
		for i := 1; i < n; i++ {
			p := lerp3(ridge0, ridge1, float64(i)/float64(n))
			m.Face(b.Iron, p.Add(across.Mul(-0.012)), p.Add(across.Mul(0.012)), p.Add(v3(0, 0, 0.05)))
		}
	case fleGob:
		m.SetMat(MatBark)
		for _, s := range []float64{-1, 1} {
			p := f.P(0, s*(L/2+ov), rh)
			m.Rod(p.Add(across.Mul(-0.1)).Add(v3(0, 0, -0.06)), p.Add(across.Mul(0.08)).Add(v3(0, 0, 0.12)), 0.018, 0.014, 5, b.Wood)
			m.Rod(p.Add(across.Mul(0.1)).Add(v3(0, 0, -0.06)), p.Add(across.Mul(-0.08)).Add(v3(0, 0, 0.12)), 0.018, 0.014, 5, b.Wood)
		}
	}
	if b.Fac != fleAshland || b.Age >= 1 {
		m.SetMat(MatPlank)
		n := int(L / 0.2)
		for i := 0; i <= n; i++ {
			u := -L/2 + L*float64(i)/float64(math.Max(1, float64(n)))
			for _, s := range []float64{-1, 1} {
				a := f.P(s*(half-0.005), u, -ov*0.5-0.02)
				c := f.P(s*(A/2-0.04), u, 0.02)
				m.Rod(c, a, 0.012, 0.012, 4, b.Wood.Scale(0.8))
			}
		}
	}
	if b.Fac == fleAng && b.Age >= 2 {
		m.SetMat(MatCrystal)
		n := int(L / 0.11)
		for i := 0; i < n; i++ {
			u := -L/2 + L*(float64(i)+0.5)/float64(n)
			for _, sd := range []float64{-1, 1} {
				p := f.P(sd*(half-0.01), u, -ov*0.5-0.01)
				m.Rod(p, p.Add(v3(0, 0, -0.05-0.03*float64((i*7)%3))), 0.008, 0.001, 4, hexc(0xc8e4ee))
			}
		}
	}
	if b.Fac == fleGob {
		m.SetMat(MatFur)
		n := int(L / 0.12)
		for i := 0; i < n; i++ {
			u := -L/2 + L*(float64(i)+0.5)/float64(n)
			for _, s := range []float64{-1, 1} {
				a := f.P(s*half, u-0.05, -ov*0.5)
				c := f.P(s*half, u+0.05, -ov*0.5)
				m.Face(b.Roof.Scale(0.85), a, c, f.P(s*(half+0.01), u, -ov*0.5-0.05-0.03*float64(i%3)))
			}
		}
	}
	return z + rh
}

func (b *fleBS) tower(m *Mesh, x, y, r, h float64) float64 {
	z0 := 0.05
	n := 8
	if b.Fac == fleAshland {
		n = 6
	}
	switch b.Fac {
	case fleGob:
		m.SetMat(MatRock)
		fleCrag(m, x, y, []float64{z0, z0 + h*0.3, z0 + h*0.62}, []float64{r * 1.3, r * 1.0, r * 0.82}, 8, int(h*19), b.Stone)
		fleRock(m, v3(x+r*0.7, y-r*0.5, z0+0.1), r*0.45, b.Stone2, 3)
		fleRock(m, v3(x-r*0.6, y+r*0.7, z0+0.08), r*0.4, b.Stone2, 5)
		zp := z0 + h*0.62
		m.SetMat(MatBark)
		for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			m.Rod(v3(x+q[0]*r*0.6, y+q[1]*r*0.6, zp-0.05), v3(x+q[0]*r*0.85, y+q[1]*r*0.85, zp+h*0.38), 0.025, 0.02, 5, b.Wood)
			m.Rod(v3(x+q[0]*r*0.7, y+q[1]*r*0.7, zp), v3(x+q[0]*r*1.0, y+q[1]*r*1.0, zp-h*0.22), 0.02, 0.018, 5, b.Wood.Scale(0.85))
		}
		m.SetMat(MatPlank)
		fleBlk(m, x, y, zp, zp+0.04, r*2.1, r*2.1, r*2.1, r*2.1, b.Wood.Scale(0.85), b.Wood)
		for _, q := range [][4]float64{{0, 1, 2.0, 0.08}, {0, -1, 2.0, 0.08}, {1, 0, 0.08, 2.0}, {-1, 0, 0.08, 2.0}} {
			fleBlk(m, x+q[0]*r*1.0, y+q[1]*r*1.0, zp+0.04, zp+0.16, r*q[2], r*q[3], r*q[2], r*q[3], b.Wood.Scale(0.9), b.Wood)
		}
		zt := zp + h*0.38
		m.SetMat(MatFur)
		rh := math.Max(h*0.18, r*1.1)
		fleRingZ(m, x, y, []float64{zt - 0.02, zt + rh}, []float64{r * 1.25, 0.01}, 6, 0, b.Roof, false)
		b.skull(m, v3(x+r*1.02, y, zp+0.12), 0.04)
		return zt + rh
	}
	m.SetMat(b.SM)
	rb := r * 1.22
	if b.Fac == fleAshland {
		rb = r * 1.35
	}
	zs := []float64{z0, z0 + h*0.18, z0 + h*0.85, z0 + h}
	rs := []float64{rb, r, r * 0.94, r * 0.94}
	fleRingZ(m, x, y, zs, rs, n, 0, b.Stone, false)
	if !dlteOff && !b.noJoints {
		ch := math.Max(0.085, h/25)
		b.ringJoints(m, x, y, zs[0], zs[1], rs[0], rs[1], n, ch*0.94)
		b.ringJoints(m, x, y, zs[1], zs[2], rs[1], rs[2], n, ch)
		b.corbels(m, x, y, z0+h-0.02, r*0.96, n*2)
	}
	m.SetMat(MatCut)
	fleRingZ(m, x, y, []float64{z0 + h*0.45, z0 + h*0.45, z0 + h*0.48, z0 + h*0.48}, []float64{r * 0.9, r * 1.04, r * 1.04, r * 0.9}, n, 0, b.Stone2, false)
	zt := z0 + h
	fleRingZ(m, x, y, []float64{zt - 0.02, zt + 0.06, zt + 0.1}, []float64{r * 0.94, r * 1.15, r * 1.15}, n, 0, b.Stone2, true)
	for _, a := range []float64{0, math.Pi / 2} {
		if n == 6 {
			a = []float64{0, math.Pi / 3 * 1}[int(a/(math.Pi/2))]
		}
		ca, sa := math.Cos(a), math.Sin(a)
		for _, zz := range []float64{0.3, 0.62} {
			p := v3(x+ca*r*0.95, y+sa*r*0.95, z0+h*zz)
			m.SetMat(MatFlat)
			tt := v3(-sa, ca, 0)
			lit := b.Age >= 2 && zz > 0.5
			pts := []V3{p.Add(tt.Mul(-0.018)).Add(v3(ca*0.012, sa*0.012, 0)), p.Add(tt.Mul(0.018)).Add(v3(ca*0.012, sa*0.012, 0)), p.Add(tt.Mul(0.018)).Add(v3(ca*0.012, sa*0.012, h*0.1)), p.Add(tt.Mul(-0.018)).Add(v3(ca*0.012, sa*0.012, h*0.1))}
			if lit {
				m.Glow(b.Win.Scale(0.8), pts...)
			} else {
				m.Face(b.Shadow, pts...)
			}
		}
	}
	zt += 0.1
	rt := r * 1.15
	switch b.Fac {
	case fleIronvale:
		m.SetMat(b.SM)
		for i := 0; i < 8; i += 2 {
			a := 2 * math.Pi * float64(i) / 8
			fleBox(m, x+math.Cos(a)*rt*0.88, y+math.Sin(a)*rt*0.88, zt+0.05, 0.035, 0.035, 0.05, b.Stone, b.Stone2)
		}
		m.SetMat(MatCut)
		for i := 0; i < 4; i++ {
			a := math.Pi/4 + float64(i)*math.Pi/2
			ca, sa := math.Cos(a), math.Sin(a)
			p0 := v3(x+ca*rt*0.8, y+sa*rt*0.8, zt-0.02)
			p1 := v3(x+ca*rt*0.95, y+sa*rt*0.95, zt+h*0.32)
			m.LoftF(FrameAlong(p0, p1, v3(ca, sa, 0)), []float64{0, p1.Sub(p0).Len() * 0.6, p1.Sub(p0).Len()}, [][][2]float64{secOctC(r*0.34, r*0.3, r*0.06), secOctC(r*0.24, r*0.22, r*0.05), secOctC(0.004, 0.004, 0)}, b.Stone.Scale(0.85), true)
		}
		if b.Age >= 1 {
			b.brazier(m, v3(x, y, zt), 0.07)
		}
		return zt + h*0.32
	case fleAshland:
		m.SetMat(MatMetal)
		k := 6
		for i := 0; i < k; i++ {
			a := 2*math.Pi*float64(i)/float64(k) + math.Pi/6
			ca, sa := math.Cos(a), math.Sin(a)
			p0 := v3(x+ca*rt*0.85, y+sa*rt*0.85, zt-0.03)
			p1 := p0.Add(v3(ca*r*0.25, sa*r*0.25, h*0.22))
			p2 := p1.Add(v3(ca*r*0.05, sa*r*0.05, h*0.14+0.04*float64(i%2)))
			m.SetMat(b.SM)
			m.LoftF(FrameAlong(p0, p1, v3(ca, sa, 0)), []float64{0, p1.Sub(p0).Len()}, [][][2]float64{secOctC(r*0.3, r*0.24, r*0.05), secOctC(r*0.16, r*0.14, r*0.03)}, b.Stone.Scale(0.9), false)
			m.SetMat(MatMetal)
			xpcSpike(m, p1, p2, r*0.08, b.Iron)
		}
		m.SetMat(MatFlat)
		m.GlowDot(b.Glow, v3(x, y, zt+0.08), r*0.32)
		return zt + h*0.36
	default:
		m.SetMat(b.SM)
		for i := 0; i < 8; i += 2 {
			a := 2 * math.Pi * float64(i) / 8
			fleBox(m, x+math.Cos(a)*rt*0.88, y+math.Sin(a)*rt*0.88, zt+0.05, 0.03, 0.03, 0.05, b.Stone, b.Stone2)
		}
		m.SetMat(MatSlate)
		rh := r * 2.6
		fleRingZ(m, x, y, []float64{zt + 0.02, zt + rh*0.25, zt + rh}, []float64{r * 1.05, r * 0.72, 0.004}, 8, 0, b.Roof, false)
		m.SetMat(MatMetal)
		m.Rod(v3(x, y, zt+rh-0.02), v3(x, y, zt+rh+0.16), 0.012, 0.002, 4, b.Trim)
		if b.Age >= 2 {
			m.SetMat(MatFlat)
			m.GlowDot(b.Glow, v3(x, y, zt+rh+0.06), 0.025)
		}
		return zt + rh + 0.16
	}
}

func (b *fleBS) banner(m *Mesh, p V3, h float64, face int) {
	m.SetMat(MatBark)
	pole := b.Wood.Scale(0.75)
	if b.Fac == fleAshland || b.Fac == fleIronvale {
		m.SetMat(MatMetal)
		pole = b.Iron
	}
	top := p.Add(v3(0, 0, h))
	m.Rod(p, top, 0.018, 0.014, 5, pole)
	t := v3(0, 1, 0)
	nrm := v3(1, 0, 0)
	if face == 1 {
		t, nrm = v3(1, 0, 0), v3(0, 1, 0)
	}
	bw := h * 0.17
	bl := h * 0.42
	cb := top.Add(v3(0, 0, -0.03)).Add(nrm.Mul(0.025))
	m.Rod(cb.Add(t.Mul(-bw*0.6)), cb.Add(t.Mul(bw*0.6)), 0.01, 0.01, 4, pole)
	if b.Fac == fleAshland {
		xpcSpike(m, cb.Add(t.Mul(bw*0.6)), cb.Add(t.Mul(bw*0.8)).Add(v3(0, 0, 0.04)), 0.01, b.Iron)
		xpcSpike(m, cb.Add(t.Mul(-bw*0.6)), cb.Add(t.Mul(-bw*0.8)).Add(v3(0, 0, 0.04)), 0.01, b.Iron)
	}
	if b.Fac == fleGob {
		b.skull(m, top.Add(v3(0, 0, 0.02)), 0.035)
	} else if b.Fac == fleIronvale || b.Fac == fleAng {
		m.SetMat(MatMetal)
		xpcSpike(m, top, top.Add(v3(0, 0, 0.06)), 0.012, b.Trim)
	}
	m.SetMat(MatCloth)
	o := nrm.Mul(0.028)
	c0 := cb.Add(o)
	pts := func(e float64) []V3 {
		q := c0.Add(nrm.Mul(e))
		if b.Fac == fleGob {
			return []V3{q.Add(t.Mul(-bw / 2)), q.Add(t.Mul(bw / 2)), q.Add(t.Mul(bw * 0.45)).Add(v3(0, 0, -bl*0.85)), q.Add(t.Mul(bw * 0.15)).Add(v3(0, 0, -bl*0.7)), q.Add(t.Mul(-bw * 0.1)).Add(v3(0, 0, -bl)), q.Add(t.Mul(-bw * 0.48)).Add(v3(0, 0, -bl*0.78))}
		}
		return []V3{q.Add(t.Mul(-bw / 2)), q.Add(t.Mul(bw / 2)), q.Add(t.Mul(bw / 2)).Add(v3(0, 0, -bl)), q.Add(v3(0, 0, -bl*0.8)), q.Add(t.Mul(-bw / 2)).Add(v3(0, 0, -bl))}
	}
	m.Face(b.Cloth, pts(0)...)
	q := c0.Add(nrm.Mul(0.003))
	m.Face(b.PC, q.Add(t.Mul(-bw/2)), q.Add(t.Mul(bw/2)), q.Add(t.Mul(bw/2)).Add(v3(0, 0, -bl*0.1)), q.Add(t.Mul(-bw/2)).Add(v3(0, 0, -bl*0.1)))
	if b.Fac != fleGob {
		for _, s := range []float64{-1, 1} {
			m.Face(b.PC, q.Add(t.Mul(s*bw/2)), q.Add(t.Mul(s*bw*0.42)), q.Add(t.Mul(s*bw*0.42)).Add(v3(0, 0, -bl*0.92)), q.Add(t.Mul(s*bw/2)).Add(v3(0, 0, -bl)))
		}
	}
	ef := Frame{q.Add(nrm.Mul(0.002)).Add(v3(0, 0, -bl*0.45)), t, nrm, v3(0, 0, 1)}
	b.emblem(m, ef, bw*0.62)
}

func (b *fleBS) emblem(m *Mesh, f Frame, s float64) {
	m.SetMat(MatFlat)
	P := func(x, z float64) V3 {
		return f.P(x*s, 0, z*s)
	}
	switch b.Fac {
	case fleIronvale:
		m.Face(b.Mark, P(-0.28, -0.42), P(0.28, -0.42), P(0.3, 0.05), P(-0.3, 0.05))
		for i := 0; i < 4; i++ {
			x := -0.25 + float64(i)*0.165
			l := []float64{0.36, 0.46, 0.44, 0.32}[i]
			m.Face(b.Mark, P(x-0.06, 0.05), P(x+0.06, 0.05), P(x+0.05, 0.05+l), P(x-0.05, 0.05+l))
		}
		m.Face(b.Mark, P(-0.28, -0.25), P(-0.3, -0.05), P(-0.55, 0.18), P(-0.6, 0.1))
	case fleAshland:
		m.Face(b.Mark, P(-0.5, 0), P(0, 0.28), P(0.5, 0), P(0, -0.28))
		m.Face(hexc(0xffb040), P(-0.3, 0), P(0, 0.16), P(0.3, 0), P(0, -0.16))
		m.Face(hexc(0x100808), P(-0.04, 0), P(0, 0.22), P(0.04, 0), P(0, -0.22))
	case fleGob:
		m.Face(b.Mark, P(-0.3, -0.05), P(-0.22, 0.3), P(0.22, 0.3), P(0.3, -0.05), P(0.15, -0.3), P(-0.15, -0.3))
		m.Face(hexc(0x100c08), P(-0.2, 0.0), P(-0.04, 0.0), P(-0.06, 0.14), P(-0.18, 0.14))
		m.Face(hexc(0x100c08), P(0.04, 0.0), P(0.2, 0.0), P(0.18, 0.14), P(0.06, 0.14))
	default:
		m.Face(b.Mark, P(-0.4, 0.0), P(0.4, 0.0), P(0.4, 0.12), P(-0.4, 0.12))
		for _, x := range []float64{-0.32, 0, 0.32} {
			hh := 0.42
			if x != 0 {
				hh = 0.3
			}
			m.Face(b.Mark, P(x-0.08, 0.12), P(x+0.08, 0.12), P(x, 0.12+hh))
		}
		m.Face(b.Glow, P(-0.07, -0.02), P(0.07, -0.02), P(0, -0.5))
	}
}

func (b *fleBS) skull(m *Mesh, p V3, r float64) {
	m.SetMat(MatFlat)
	bone := hexc(0xd8d0b4)
	m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z), r*0.85, r*0.75, r*0.8, r*0.3, bone, bone.Scale(1.05))
	m.BevelBox(WorldFrame().At(p.X+r*0.2, p.Y, p.Z-r*0.75), r*0.55, r*0.5, r*0.3, r*0.12, bone.Scale(0.9), bone)
	for _, s := range []float64{-1, 1} {
		m.Face(hexc(0x120e0a), v3(p.X+r*0.86, p.Y+s*r*0.12, p.Z), v3(p.X+r*0.86, p.Y+s*r*0.5, p.Z), v3(p.X+r*0.86, p.Y+s*r*0.45, p.Z+r*0.35), v3(p.X+r*0.86, p.Y+s*r*0.15, p.Z+r*0.35))
	}
}

func (b *fleBS) brazier(m *Mesh, p V3, r float64) {
	m.SetMat(MatMetal)
	for i := 0; i < 3; i++ {
		a := float64(i) * 2 * math.Pi / 3
		m.Rod(p.Add(v3(math.Cos(a)*r*0.9, math.Sin(a)*r*0.9, 0)), p.Add(v3(math.Cos(a)*r*0.5, math.Sin(a)*r*0.5, r*1.6)), r*0.12, r*0.1, 4, b.Iron)
	}
	m.LatheAxis(p.Add(v3(0, 0, r*1.4)), v3(0, 0, 1), r*0.8, [][2]float64{{0, r * 0.4}, {0.6, r * 0.9}, {1, r}}, 8, b.Iron, true)
	m.SetMat(MatFlat)
	fire := b.Glow
	m.Glow(fire, p.Add(v3(-r*0.7, 0, r*2.2)), p.Add(v3(r*0.7, 0, r*2.2)), p.Add(v3(0, 0, r*3.6)))
	m.Glow(fire.Scale(0.9), p.Add(v3(0, -r*0.7, r*2.2)), p.Add(v3(0, r*0.7, r*2.2)), p.Add(v3(r*0.1, 0, r*3.2)))
	m.GlowDot(fire.Mix(hexc(0xffe0a0), 0.4), p.Add(v3(0, 0, r*2.4)), r*0.5)
}

func (b *fleBS) spikes(m *Mesh, a, bb, out V3, n int, l float64, wood bool) {
	for i := 0; i < n; i++ {
		p := lerp3(a, bb, (float64(i)+0.5)/float64(n))
		tip := p.Add(out.Mul(l * 0.6)).Add(v3(0, 0, l*(0.75+0.15*float64(i%2))))
		if wood {
			m.SetMat(MatBark)
			m.Rod(p, tip, l*0.07, 0.003, 5, b.Wood.Scale(0.85))
		} else {
			m.SetMat(MatMetal)
			xpcSpike(m, p, tip, l*0.08, b.Iron)
		}
	}
}

func (b *fleBS) scaffold(m *Mesh, x0, y0, x1, y1, z1 float64, lv int) {
	m.SetMat(MatBark)
	w := b.Wood.Scale(0.9)
	xs := []float64{x0, (x0 + x1) / 2, x1}
	ys := []float64{y0, y1}
	for _, x := range xs {
		for _, y := range ys {
			m.Rod(v3(x, y, 0.04), v3(x, y, z1), 0.018, 0.016, 5, w)
		}
	}
	for l := 1; l <= lv; l++ {
		z := 0.04 + (z1-0.04)*float64(l)/float64(lv)
		for _, y := range ys {
			m.Rod(v3(x0, y, z), v3(x1, y, z), 0.013, 0.013, 4, w)
		}
		for _, x := range xs {
			m.Rod(v3(x, y0, z), v3(x, y1, z), 0.013, 0.013, 4, w)
		}
		zp := z - (z1-0.04)/float64(lv)
		m.Rod(v3(x0, y1, zp), v3((x0+x1)/2, y1, z), 0.01, 0.01, 4, w.Scale(0.9))
		m.Rod(v3(x1, y1, zp), v3((x0+x1)/2, y1, z), 0.01, 0.01, 4, w.Scale(0.9))
		m.SetMat(MatPlank)
		pw := (x1 - x0) * 0.45
		px := x0 + pw/2 + (x1-x0-pw)*float64(l%2)
		fleBlk(m, px, (y0+y1)/2, z, z+0.015, pw, y1-y0, pw, y1-y0, b.Wood, b.Wood.Scale(1.1))
		m.SetMat(MatBark)
	}
	m.Rod(v3(x1+0.04, y1-0.06, 0.04), v3(x1+0.01, y1-0.06, z1), 0.008, 0.008, 4, w)
	m.Rod(v3(x1+0.04, y1-0.14, 0.04), v3(x1+0.01, y1-0.14, z1), 0.008, 0.008, 4, w)
	for z := 0.12; z < z1; z += 0.1 {
		m.Rod(v3(x1+0.035, y1-0.06, z), v3(x1+0.035, y1-0.14, z), 0.006, 0.006, 4, w)
	}
}

func (b *fleBS) chimney(m *Mesh, x, y, z0, r, h float64) {
	m.SetMat(MatBrick)
	if b.Fac != fleIronvale {
		m.SetMat(b.SM)
	}
	fleRingZ(m, x, y, []float64{z0, z0 + h*0.85, z0 + h}, []float64{r, r * 0.82, r * 0.95}, 8, 0, b.Stone.Mix(hexc(0x5a3a2a), 0.25), false)
	m.SetMat(MatMetal)
	for _, t := range []float64{0.3, 0.6} {
		fleRingZ(m, x, y, []float64{z0 + h*t, z0 + h*t + 0.03}, []float64{r*(1-0.18*t) + 0.008, r*(1-0.18*t) + 0.008}, 8, 0, b.Iron, false)
	}
	m.SetMat(MatFlat)
	m.Glow(b.Glow, fleRingTop(x, y, z0+h+0.002, r*0.75, 8)...)
}

func fleRingTop(x, y, z, r float64, n int) []V3 {
	p := make([]V3, n)
	for i := range p {
		a := 2 * math.Pi * float64(i) / float64(n)
		p[i] = v3(x+r*math.Cos(a), y+r*math.Sin(a), z)
	}
	return p
}

func (b *fleBS) furnace(m *Mesh, x, y, r, h float64) {
	m.SetMat(MatBrick)
	if b.Fac != fleIronvale {
		m.SetMat(b.SM)
	}
	col := b.Stone.Mix(hexc(0x5a3a2a), 0.3)
	fleRingZ(m, x, y, []float64{0.05, h * 0.35, h}, []float64{r, r * 0.85, r * 0.38}, 10, 0, col, true)
	m.SetMat(MatMetal)
	fleRingZ(m, x, y, []float64{h * 0.33, h * 0.37}, []float64{r*0.86 + 0.01, r*0.86 + 0.01}, 10, 0, b.Iron, false)
	m.SetMat(MatFlat)
	p := v3(x+r*0.92, y, 0.06)
	m.Glow(b.Glow, p.Add(v3(0.02, -r*0.3, 0)), p.Add(v3(0.02, r*0.3, 0)), p.Add(v3(-0.02, r*0.3, h*0.18)), p.Add(v3(-0.03, 0, h*0.25)), p.Add(v3(-0.02, -r*0.3, h*0.18)))
	b.chimney(m, x, y, h*0.95, r*0.32, h*0.5)
}

func (b *fleBS) pit(m *Mesh, x, y, r float64) {
	m.SetMat(b.SM)
	n := 14
	fleRingZ(m, x, y, []float64{0.03, 0.14 + 0.02*float64(b.Age), 0.16 + 0.02*float64(b.Age)}, []float64{r + 0.12, r + 0.06, r + 0.02}, n, 0, b.Stone, false)
	m.SetMat(MatFlat)
	m.Face(hexc(0x0c0a08), fleRingTop(x, y, 0.15+0.02*float64(b.Age), r+0.01, n)...)
	m.Glow(b.Glow.Scale(0.32), fleRingTop(x, y, 0.152+0.02*float64(b.Age), r*0.28, 8)...)
	m.GlowDot(b.Glow.Scale(0.5), v3(x+r*0.1, y, 0.17+0.02*float64(b.Age)), r*0.08)
	m.SetMat(b.SM)
	fleRingZ(m, x, y, []float64{0.16 + 0.02*float64(b.Age), 0.155}, []float64{r + 0.02, r * 0.85}, n, 0, b.Stone.Scale(0.5), false)
}

func (b *fleBS) crane(m *Mesh, base V3, dir V3, h float64) {
	m.SetMat(MatBark)
	w := b.Wood.Scale(0.85)
	top := base.Add(v3(0, 0, h))
	m.Rod(base, top, 0.03, 0.025, 6, w)
	for _, a := range []float64{0, 2.1, 4.2} {
		m.Rod(base.Add(v3(math.Cos(a)*0.15, math.Sin(a)*0.15, 0)), base.Add(v3(0, 0, h*0.4)), 0.015, 0.012, 4, w)
	}
	tip := top.Add(dir.Mul(h * 0.6)).Add(v3(0, 0, h*0.15))
	m.Rod(top.Add(v3(0, 0, -h*0.12)), tip, 0.022, 0.016, 5, w)
	m.Rod(top.Add(dir.Mul(-h*0.15)), tip, 0.006, 0.006, 3, hexc(0x2a2620))
	m.Rod(tip, tip.Add(v3(0, 0, -h*0.55)), 0.004, 0.004, 3, hexc(0x2a2620))
	m.SetMat(MatMetal)
	m.Torus(tip.Add(v3(0, 0, -h*0.57)), v3(0, 1, 0), 0.02, 0.006, 6, 4, b.Iron)
	m.SetMat(MatPlank)
	q := tip.Add(v3(0, 0, -h*0.68))
	fleBox(m, q.X, q.Y, q.Z, 0.05, 0.05, 0.05, b.Wood, b.Wood.Scale(1.1))
}

func (b *fleBS) wheel(m *Mesh, c V3, ax V3, r float64) {
	if !dlteOff {
		b.wheelD(m, c, ax, r)
		return
	}
	m.SetMat(MatMetal)
	m.Torus(c, ax, r, r*0.07, 12, 4, b.Iron)
	m.SetMat(MatPlank)
	u := v3(0, 0, 1)
	v := ax.Cross(u).Norm()
	for i := 0; i < 6; i++ {
		a := float64(i) * math.Pi / 6
		d := u.Mul(math.Cos(a)).Add(v.Mul(math.Sin(a)))
		m.Rod(c.Add(d.Mul(-r)), c.Add(d.Mul(r)), r*0.05, r*0.05, 4, b.Wood)
	}
	m.Rod(c.Add(ax.Mul(-r*0.15)), c.Add(ax.Mul(r*0.15)), r*0.14, r*0.14, 6, b.Wood.Scale(0.8))
}

func (b *fleBS) fence(m *Mesh, hw, hd, h, gap float64) {
	m.SetMat(MatBark)
	w := b.Wood.Scale(0.85)
	side := func(a, c V3) {
		l := c.Sub(a).Len()
		n := int(l/0.13) + 1
		for i := 0; i <= n; i++ {
			p := lerp3(a, c, float64(i)/float64(n))
			m.Rod(p, p.Add(v3(0, 0, h+0.03*float64(i%2))), 0.022, 0.006, 5, w)
		}
		m.Rod(a.Add(v3(0, 0, h*0.45)), c.Add(v3(0, 0, h*0.45)), 0.012, 0.012, 4, w.Scale(0.9))
		m.Rod(a.Add(v3(0, 0, h*0.8)), c.Add(v3(0, 0, h*0.8)), 0.012, 0.012, 4, w.Scale(0.9))
	}
	z := 0.05
	side(v3(-hw, -hd, z), v3(hw, -hd, z))
	side(v3(-hw, hd, z), v3(hw, hd, z))
	side(v3(-hw, -hd, z), v3(-hw, hd, z))
	side(v3(hw, -hd, z), v3(hw, -gap/2, z))
	side(v3(hw, gap/2, z), v3(hw, hd, z))
}

func (b *fleBS) rocks(m *Mesh, x, y, r float64, n, seed int) {
	for i := 0; i < n; i++ {
		a := float64(i*7+seed) * 1.7
		d := r * 0.45 * float64(i%3) / 2
		rr := r * (0.55 - 0.08*float64(i%4))
		fleRock(m, v3(x+math.Cos(a)*d, y+math.Sin(a)*d, rr*0.7), rr, fleTC(i%2 == 0, b.Stone, b.Stone2), i+seed)
	}
}

func (b *fleBS) cave(m *Mesh, x, y, r, h float64) {
	b.cvX, b.cvY, b.cvR, b.cvH, b.cvN = x, y, r, h, b.cvN+1
	m.SetMat(MatRock)
	fleCrag(m, x, y, []float64{0.04, h * 0.3, h * 0.62, h * 0.88}, []float64{r, r * 0.92, r * 0.66, r * 0.3}, 11, int(r*37), b.Stone)
	fleRock(m, v3(x-r*0.3, y+r*0.5, h*0.55), r*0.4, b.Stone2, 2)
	fleRock(m, v3(x+r*0.1, y-r*0.55, h*0.45), r*0.36, b.Stone2, 4)
	fleRock(m, v3(x-r*0.2, y, h*0.85), r*0.3, b.Stone.Scale(1.05), 7)
	cw, ch := r*0.6, h*0.5
	p := v3(x+r*0.9, y, 0.05)
	if !dlteOff {
		b.portal(m, p, cw, ch)
		return
	}
	m.SetMat(MatFlat)
	m.Face(hexc(0x090706), p.Add(v3(0.03, -cw/2, 0)), p.Add(v3(0.03, cw/2, 0)), p.Add(v3(-0.02, cw*0.42, ch*0.75)), p.Add(v3(-0.06, 0, ch)), p.Add(v3(-0.02, -cw*0.42, ch*0.75)))
	m.SetMat(MatBark)
	for _, s := range []float64{-1, 1} {
		m.Rod(p.Add(v3(0.06, s*cw*0.5, 0)), p.Add(v3(0.03, s*cw*0.45, ch*0.85)), 0.03, 0.026, 5, b.Wood)
	}
	m.Rod(p.Add(v3(0.04, -cw*0.6, ch*0.8)), p.Add(v3(0.04, cw*0.6, ch*0.86)), 0.028, 0.028, 5, b.Wood)
	if b.Age >= 1 {
		b.skull(m, p.Add(v3(0.08, 0, ch*0.92)), 0.04)
	}
	if b.Age >= 1 {
		for _, s := range []float64{-1, 1} {
			q := p.Add(v3(0.1, s*cw*0.62, ch*0.55))
			m.SetMat(MatBark)
			m.Rod(q.Add(v3(-0.04, 0, -0.1)), q, 0.01, 0.012, 4, b.Wood.Scale(0.7))
			m.SetMat(MatFlat)
			m.Glow(b.Glow, q.Add(v3(0, -0.02, 0)), q.Add(v3(0, 0.02, 0)), q.Add(v3(0.005, 0, 0.07)))
		}
	}
}

func (b *fleBS) walkway(m *Mesh, x0, y0, x1, y1, z float64) {
	if !dlteOff {
		b.walkwayD(m, x0, y0, x1, y1, z)
		return
	}
	m.SetMat(MatBark)
	for _, q := range [][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
		m.Rod(v3(q[0], q[1], 0.04), v3(q[0], q[1], z+0.12), 0.02, 0.017, 5, b.Wood.Scale(0.85))
	}
	m.Rod(v3(x0, y0, 0.05), v3(x1, y1, z-0.02), 0.012, 0.012, 4, b.Wood.Scale(0.8))
	m.SetMat(MatPlank)
	fleBlk(m, (x0+x1)/2, (y0+y1)/2, z-0.02, z+0.012, x1-x0+0.06, y1-y0+0.06, x1-x0+0.06, y1-y0+0.06, b.Wood, b.Wood.Scale(1.1))
	m.SetMat(MatBark)
	m.Rod(v3(x0, y1, z+0.1), v3(x1, y1, z+0.1), 0.008, 0.008, 4, b.Wood.Scale(0.8))
	m.Rod(v3(x1, y0, z+0.1), v3(x1, y1, z+0.1), 0.008, 0.008, 4, b.Wood.Scale(0.8))
}

func (b *fleBS) bridge(m *Mesh, a, c V3) {
	n := 7
	d := c.Sub(a)
	side := v3(-d.Y, d.X, 0).Norm()
	for i := 0; i < n; i++ {
		t := (float64(i) + 0.5) / float64(n)
		p := lerp3(a, c, t).Add(v3(0, 0, -math.Sin(t*math.Pi)*0.08))
		m.SetMat(MatPlank)
		m.Rod(p.Add(side.Mul(-0.06)), p.Add(side.Mul(0.06)), 0.012, 0.012, 4, b.Wood.Scale(0.9+0.1*float64(i%2)))
	}
	m.SetMat(MatFlat)
	for _, s := range []float64{-1, 1} {
		var pts []V3
		for i := 0; i <= 6; i++ {
			t := float64(i) / 6
			pts = append(pts, lerp3(a, c, t).Add(side.Mul(s*0.065)).Add(v3(0, 0, 0.1-math.Sin(t*math.Pi)*0.08)))
		}
		for i := 1; i < len(pts); i++ {
			m.Rod(pts[i-1], pts[i], 0.004, 0.004, 3, hexc(0x5a4a34))
		}
	}
}

func (b *fleBS) cage(m *Mesh, x, y, hw, hd, h float64) {
	m.SetMat(MatMetal)
	fleBlk(m, x, y, 0.05, 0.1, hw*2, hd*2, hw*2, hd*2, b.Iron, b.Iron.Scale(1.1))
	fleBlk(m, x, y, h, h+0.04, hw*2, hd*2, hw*2, hd*2, b.Iron, b.Iron.Scale(1.1))
	sideBars := func(a, c V3) {
		n := int(c.Sub(a).Len()/0.09) + 1
		for i := 0; i <= n; i++ {
			p := lerp3(a, c, float64(i)/float64(n))
			m.Rod(p, p.Add(v3(0, 0, h-0.1)), 0.009, 0.009, 4, b.Iron.Scale(1.15))
		}
	}
	z := 0.1
	sideBars(v3(x+hw, y-hd, z), v3(x+hw, y+hd, z))
	sideBars(v3(x-hw, y+hd, z), v3(x+hw, y+hd, z))
	sideBars(v3(x-hw, y-hd, z), v3(x+hw, y-hd, z))
	sideBars(v3(x-hw, y-hd, z), v3(x-hw, y+hd, z))
}

func (b *fleBS) barrels(m *Mesh, x, y float64, n int) {
	for i := 0; i < n; i++ {
		px, py := x+0.11*float64(i%2), y+0.11*float64(i/2)
		if i%3 == 2 {
			m.SetMat(MatPlank)
			fleBox(m, px, py, 0.11, 0.05, 0.05, 0.05, b.Wood.Scale(1.1), b.Wood.Scale(1.2))
			continue
		}
		m.SetMat(MatPlank)
		m.LatheAxis(v3(px, py, 0.05), v3(0, 0, 1), 0.13, [][2]float64{{0, 0.04}, {0.5, 0.05}, {1, 0.04}}, 8, b.Wood, true)
		m.SetMat(MatMetal)
		m.Torus(v3(px, py, 0.08), v3(0, 0, 1), 0.046, 0.005, 8, 3, b.Iron)
		m.Torus(v3(px, py, 0.15), v3(0, 0, 1), 0.046, 0.005, 8, 3, b.Iron)
	}
}

func (b *fleBS) obelisk(m *Mesh, x, y, r, h float64, glow bool) {
	m.SetMat(MatCut)
	fleBlk(m, x, y, 0.04, 0.1, r*3, r*3, r*2.6, r*2.6, b.Stone2, b.Stone2.Scale(1.1))
	m.SetMat(b.SM)
	fleRingZ(m, x, y, []float64{0.1, h * 0.88, h}, []float64{r, r * 0.6, 0.004}, 4, math.Pi/4, b.Stone, false)
	if glow {
		m.SetMat(MatFlat)
		m.GlowDot(b.Glow, v3(x, y, h*0.75), r*0.5)
		m.Glow(b.Glow.Scale(0.8), v3(x+r*0.82, y-r*0.15, h*0.3), v3(x+r*0.82, y+r*0.15, h*0.3), v3(x+r*0.7, y, h*0.6))
	}
	if !dlteOff {
		b.dlteObelisk(m, x, y, r, h, glow)
	}
}

func (b *fleBS) statue(m *Mesh, x, y, h float64) {
	m.SetMat(MatCut)
	fleBlk(m, x, y, 0.04, h*0.22, h*0.34, h*0.34, h*0.3, h*0.3, b.Stone2, b.Stone2.Scale(1.1))
	m.SetMat(b.SM)
	col := b.Stone.Scale(1.15)
	z := h * 0.22
	fleRingZ(m, x, y, []float64{z, z + h*0.5, z + h*0.58}, []float64{h * 0.13, h * 0.09, h * 0.06}, 6, 0, col, true)
	fleBox(m, x, y, z+h*0.5, h*0.05, h*0.12, h*0.03, col, col)
	switch b.Fac {
	case fleAng:
		fleRingZ(m, x, y, []float64{z + h*0.58, z + h*0.68}, []float64{h * 0.05, h * 0.055}, 6, 0, col, true)
		for i := 0; i < 5; i++ {
			a := float64(i) * 2 * math.Pi / 5
			p := v3(x+math.Cos(a)*h*0.05, y+math.Sin(a)*h*0.05, z+h*0.68)
			m.Rod(p, p.Add(v3(0, 0, h*0.1)), h*0.012, 0.002, 4, col)
		}
	case fleAshland:
		m.Sphere(x, y, z+h*0.64, h*0.06, 6, col)
		for _, s := range []float64{-1, 1} {
			xpcSpike(m, v3(x, y+s*h*0.05, z+h*0.66), v3(x+h*0.03, y+s*h*0.12, z+h*0.8), h*0.02, col)
		}
	default:
		m.Sphere(x, y, z+h*0.64, h*0.06, 6, col)
		fleBox(m, x+h*0.01, y, z+h*0.7, h*0.045, h*0.012, h*0.04, col, col)
	}
	m.SetMat(MatMetal)
	m.Rod(v3(x+h*0.1, y, z+h*0.05), v3(x+h*0.1, y, z+h*0.5), h*0.012, h*0.004, 4, b.Iron.Scale(1.3))
	m.Rod(v3(x+h*0.1, y-h*0.05, z+h*0.4), v3(x+h*0.1, y+h*0.05, z+h*0.4), h*0.01, h*0.01, 4, b.Iron.Scale(1.3))
}

func fleTC(c bool, a, b RGB) RGB {
	if c {
		return a
	}
	return b
}

func fleCrag(m *Mesh, x, y float64, zs, rs []float64, n, seed int, col RGB) {
	if !dlteOff {
		dlteCrag(m, x, y, zs, rs, n, seed, col)
		return
	}
	h := func(i, j int) float64 {
		v := math.Sin(float64(i*127+j*311+seed*53)*12.9898) * 43758.5453
		return v - math.Floor(v)
	}
	pt := func(i, j int) V3 {
		jj := j % n
		a := 2*math.Pi*(float64(jj)+0.35*(h(i, jj)-0.5))/float64(n) + float64(seed)*0.7
		r := rs[i] * (0.78 + 0.4*h(i+7, jj))
		z := zs[i]
		if i > 0 && i < len(zs)-1 {
			z += (h(i+3, jj) - 0.5) * (zs[i] - zs[i-1]) * 0.5
		}
		return v3(x+r*math.Cos(a), y+r*math.Sin(a), z)
	}
	for i := 1; i < len(zs); i++ {
		for j := 0; j < n; j++ {
			c := col.Scale(0.9 + 0.2*h(i, j+50))
			a, b, cc, d := pt(i-1, j), pt(i-1, j+1), pt(i, j+1), pt(i, j)
			m.Face(c, a, b, cc)
			m.Face(c.Scale(0.96), a, cc, d)
		}
	}
	top := len(zs) - 1
	c := v3(x, y, zs[top]+(zs[top]-zs[top-1])*0.25)
	for j := 0; j < n; j++ {
		m.Face(col.Scale(1.05+0.1*h(top, j)), pt(top, j), pt(top, j+1), c)
	}
}

func fleBuilding(m *Mesh, k BKind, c *SFBCtx) bool {
	m.ZBuf = true
	b := fleStyle(c)
	s := c.S
	hw := s * 0.47
	defer m.Transform(func(p V3) V3 {
		return p.Add(v3(s/2, s/2, 0))
	})
	b.ground(m, hw)
	if pltrEvilBuilding(m, b, k, hw) {
		return true
	}
	a := float64(b.Age)
	switch k {
	case BTownCenter:
		b.keep(m, hw, false)
	case BCastle:
		b.keep(m, hw, true)
	case BHouse:
		b.house(m, hw)
	case BLumber:
		b.lumber(m, hw)
	case BMining:
		b.mine(m, hw)
	case BMill:
		b.larder(m, hw)
	case BFarm:
		b.farm(m, hw)
	case BDock:
		b.dock(m, hw)
	case BBarracks:
		b.barracks(m, hw)
	case BArchery:
		b.archery(m, hw)
	case BStable, BNursery:
		b.pen(m, hw, k == BNursery)
	case BBlacksmith:
		b.forge(m, hw)
	case BMarket:
		b.market(m, hw)
	case BMonastery, BUniversity, BTech:
		b.sanctum(m, hw, k)
	case BSiege:
		b.workshop(m, hw)
	case BTower, BDefInf:
		top := b.tower(m, 0, 0, hw*0.55, s*0.68+0.04*a)
		if !dlteOff {
			b.dlteTowerYard(m, hw, hw*0.55)
		}
		if k == BDefInf {
			b.crossbow(m, v3(hw*0.3, 0, top-0.05), 0.5)
		}
	case BDefVeh, BDefAir:
		top := b.tower(m, 0, 0, hw*0.42, s*0.75)
		if !dlteOff {
			b.dlteTowerYard(m, hw, hw*0.42)
		}
		if k == BDefVeh {
			b.catapult(m, v3(0, 0, top-0.1), 0.55)
		} else {
			b.crossbow(m, v3(0, 0, top-0.06), 0.9)
		}
		if b.Age >= 1 {
			b.banner(m, v3(hw*0.7, -hw*0.7, 0.05), 0.9, 0)
		}
	case BWonder:
		b.wonder(m, hw)
	case BAirbase:
		b.nest(m, hw)
	case BSpecA:
		b.specA(m, hw)
	case BSpecB:
		b.altar(m, hw)
	case BShieldGen:
		b.stones(m, hw)
	case BPowerGen:
		top := b.tower(m, 0, 0, hw*0.42, s*0.8)
		if !dlteOff {
			b.dlteTowerYard(m, hw, hw*0.42)
		}
		m.SetMat(MatFlat)
		m.GlowDot(b.Glow, v3(0, 0, top+0.12), 0.14)
		for i := 0; i < 3; i++ {
			ang := float64(i)*2.1 + 0.5
			b.obelisk(m, math.Cos(ang)*hw*0.75, math.Sin(ang)*hw*0.75, 0.06, 0.55, b.Age >= 1)
		}
	default:
		b.mass(m, 0, 0, s*0.6, s*0.55, s*0.25, fleHO{Door: true, Win: true})
	}
	if b.Fac == fleGob && !dlteOff {
		b.gobExtras(m, hw, k)
	}
	return true
}

func (b *fleBS) keep(m *Mesh, hw float64, castle bool) {
	a := float64(b.Age)
	if b.Fac == fleGob {
		r := hw * 0.62
		if castle {
			r = hw * 0.55
		}
		b.cave(m, -hw*0.25, 0, r, hw*0.7+0.1*a)
		b.rocks(m, -hw*0.7, hw*0.55, 0.45, 4, 1)
		b.rocks(m, -hw*0.6, -hw*0.6, 0.4, 3, 5)
		if b.Age >= 1 || castle {
			b.walkway(m, hw*0.25, hw*0.4, hw*0.75, hw*0.8, 0.55)
			b.walkway(m, hw*0.2, -hw*0.85, hw*0.7, -hw*0.45, 0.7)
			b.bridge(m, v3(hw*0.5, hw*0.4, 0.6), v3(hw*0.45, -hw*0.45, 0.75))
		}
		if b.Age >= 2 || castle {
			b.tower(m, -hw*0.75, hw*0.78, 0.2, 1.4)
		}
		if b.Age >= 3 || castle {
			b.tower(m, -hw*0.8, -hw*0.75, 0.18, 1.2)
		}
		if castle {
			b.spikes(m, v3(hw*0.95, -hw*0.95, 0.05), v3(hw*0.95, -hw*0.25, 0.05), v3(1, 0, 0), 6, 0.35, true)
			b.spikes(m, v3(hw*0.95, hw*0.25, 0.05), v3(hw*0.95, hw*0.95, 0.05), v3(1, 0, 0), 6, 0.35, true)
			b.spikes(m, v3(-hw*0.95, hw*0.95, 0.05), v3(hw*0.9, hw*0.95, 0.05), v3(0, 1, 0), 12, 0.35, true)
		}
		for _, y := range []float64{-0.45, 0.45} {
			m.SetMat(MatBark)
			m.Rod(v3(hw*0.92, y, 0.05), v3(hw*0.92, y, 0.75), 0.02, 0.015, 5, b.Wood.Scale(0.8))
			b.skull(m, v3(hw*0.92, y, 0.8), 0.045)
		}
		if b.Age >= 1 {
			b.banner(m, v3(-hw*0.1, hw*0.9, 0.05), 1.3, 1)
		}
		return
	}
	kw, kd, kh := hw*0.85, hw*1.05, 0.95+0.08*a
	kx := -hw * 0.18
	if castle {
		kw, kd, kh, kx = hw*0.75, hw*0.9, 1.15+0.08*a, -hw*0.2
	}
	ho := fleHO{Door: true, Win: true, Buttress: true, DoorW: 0.42}
	if b.Fac == fleAshland {
		ho.Taper = 0.1
		ho.Flat = b.Age >= 2
	}
	top := b.mass(m, kx, 0, kw, kd, kh, ho)
	tr := 0.3
	ty := kd/2 + 0.12
	if castle {
		ty = hw * 0.72
	}
	for _, s := range []float64{-1, 1} {
		b.tower(m, hw*0.5, s*ty, tr, kh+0.55+0.1*a)
	}
	if castle {
		b.curtain(m, -hw*0.92, -hw*0.92, hw*0.92, hw*0.92, 0.6+0.05*a)
		for _, s := range []float64{-1, 1} {
			b.tower(m, -hw*0.85, s*hw*0.85, 0.26, 1.3+0.1*a)
		}
	}
	if b.Age >= 3 || castle {
		h := top + 0.4
		if castle {
			h = top + 1.3
		}
		b.tower(m, kx-kw*0.15, 0, 0.26, h)
	}
	if b.Age >= 1 {
		for _, s := range []float64{-1, 1} {
			b.brazier(m, v3(hw*0.88, s*0.35, 0.06), 0.06)
		}
	}
	if b.Age >= 2 || castle {
		b.banner(m, v3(hw*0.82, -hw*0.15, 0.06), 1.2, 0)
		b.banner(m, v3(hw*0.3, hw*0.86, 0.06), 1.2, 1)
	}
	switch b.Fac {
	case fleIronvale:
		if b.Age == 0 && !castle {
			b.scaffold(m, kx-kw*0.2, kd/2+0.02, kx+kw*0.3, kd/2+0.3, kh*0.9, 2)
		}
		if !castle {
			b.furnace(m, -hw*0.78, -hw*0.72, 0.28, 0.75+0.1*a)
		}
	case fleAshland:
		b.spikes(m, v3(hw*0.95, -hw*0.95, 0.05), v3(hw*0.95, -0.55, 0.05), v3(1, 0, 0), 4, 0.3, false)
		b.spikes(m, v3(hw*0.95, 0.55, 0.05), v3(hw*0.95, hw*0.95, 0.05), v3(1, 0, 0), 4, 0.3, false)
	case fleAng:
		if !castle {
			b.statue(m, hw*0.85, hw*0.75, 0.55)
		}
	}
}

func (b *fleBS) curtain(m *Mesh, x0, y0, x1, y1, h float64) {
	t := 0.14
	seg := func(cx, cy, w, d float64) {
		m.SetMat(b.SM)
		fleBlk(m, cx, cy, 0.05, h, w+0.04, d+0.04, w, d, b.Stone, b.Stone2)
		m.SetMat(MatCut)
		fleBlk(m, cx, cy, h-0.05, h, w+0.03, d+0.03, w+0.03, d+0.03, b.Stone2, b.Stone2.Scale(1.1))
		L := math.Max(w, d)
		n := int(L / 0.16)
		for i := 0; i < n; i++ {
			u := -L/2 + 0.16*(float64(i)+0.5)
			x, y := cx+u, cy
			if d > w {
				x, y = cx, cy+u
			}
			if b.Fac == fleAshland {
				m.SetMat(MatMetal)
				xpcSpike(m, v3(x, y, h), v3(x, y, h+0.12), 0.02, b.Iron)
			} else if i%2 == 0 {
				m.SetMat(b.SM)
				fleBox(m, x, y, h+0.04, 0.035, 0.035, 0.04, b.Stone, b.Stone2.Scale(1.1))
			}
		}
	}
	gate := 0.5
	seg((x0+x1)/2, y1, x1-x0, t)
	seg((x0+x1)/2, y0, x1-x0, t)
	seg(x0, (y0+y1)/2, t, y1-y0)
	seg(x1, (y0-gate/2)/2, t, -gate/2-y0)
	seg(x1, (y1+gate/2)/2, t, y1-gate/2)
	m.SetMat(b.SM)
	fleBlk(m, x1, 0, h*0.72, h+0.05, t+0.04, gate+0.1, t+0.04, gate+0.1, b.Stone, b.Stone2)
	b.door(m, v3(x1+t/2, 0, 0.05), 0, gate*0.8, h*0.65)
}

func (b *fleBS) house(m *Mesh, hw float64) {
	a := b.Age
	switch b.Fac {
	case fleGob:
		b.cave(m, -0.1, 0, 0.62, 0.65+0.05*float64(a))
		if a >= 2 {
			b.walkway(m, 0.35, 0.35, 0.8, 0.8, 0.4)
		}
		m.SetMat(MatBark)
		m.Rod(v3(hw*0.9, -0.55, 0.05), v3(hw*0.9, -0.55, 0.6), 0.02, 0.015, 5, b.Wood.Scale(0.8))
		b.skull(m, v3(hw*0.9, -0.55, 0.64), 0.04)
	case fleAshland:
		if a < 2 {
			b.tent(m, -0.2, 0.25, 0.42, 0.75)
			b.tent(m, 0.35, -0.35, 0.34, 0.6)
			b.brazier(m, v3(0.5, 0.45, 0.06), 0.05)
		} else {
			age := b.Age
			b.Age = 0
			b.mass(m, -0.3, 0.3, 0.6, 0.6, 0.42, fleHO{Door: true, Win: true, DoorW: 0.2})
			b.mass(m, 0.25, -0.45, 0.5, 0.5, 0.36, fleHO{Door: true, DoorW: 0.18})
			b.Age = age
			b.tent(m, 0.55, 0.5, 0.25, 0.45)
		}
		b.spikes(m, v3(hw*0.95, -hw*0.95, 0.05), v3(hw*0.95, hw*0.95, 0.05), v3(1, 0, 0), 5, 0.25, true)
	case fleIronvale:
		if a == 0 {
			b.tent(m, -0.15, 0.1, 0.45, 0.8)
			b.barrels(m, 0.45, -0.6, 3)
		} else {
			age := b.Age
			b.Age = 0
			b.mass(m, -0.12, 0, 0.95, 1.2, 0.5, fleHO{Door: true, Win: true, DoorW: 0.24})
			b.Age = age
			b.barrels(m, 0.48, -0.75, 3)
			if a >= 2 {
				b.chimney(m, -0.45, -0.35, 0.5, 0.08, 0.75)
			}
		}
	default:
		b.hall(m, -0.1, 0, 1.0, 1.3, 0.48, fleHO{Door: true, Win: true, DoorW: 0.24})
		b.chimney(m, -0.4, 0.4, 0.5, 0.07, 0.85)
		m.SetMat(MatLog)
		for i := 0; i < 3; i++ {
			m.Rod(v3(0.55, -0.55+float64(i)*0.08, 0.09), v3(0.85, -0.55+float64(i)*0.08, 0.09), 0.035, 0.035, 6, b.Wood)
		}
	}
	if a >= 1 && b.Fac != fleGob {
		b.banner(m, v3(hw*0.85, hw*0.8, 0.05), 0.8, 1)
	}
}

func (b *fleBS) tent(m *Mesh, x, y, r, h float64) {
	if !dlteOff {
		pltrTent(b, m, x, y, r, h)
		return
	}
	m.SetMat(MatFur)
	col := hexc(0x6a5440)
	if b.Fac == fleAshland {
		col = hexc(0x4e3c30)
	}
	fleRingZ(m, x, y, []float64{0.05, h * 0.3, h}, []float64{r, r * 0.75, 0.02}, 6, 0.2, col, false)
	m.SetMat(MatFlat)
	m.Face(b.Shadow, v3(x+r*0.99, y-r*0.25, 0.05), v3(x+r*0.99, y+r*0.25, 0.05), v3(x+r*0.55, y, h*0.55))
	m.SetMat(MatBark)
	for i := 0; i < 3; i++ {
		ang := float64(i)*2.1 + 0.3
		m.Rod(v3(x+math.Cos(ang)*r*0.3, y+math.Sin(ang)*r*0.3, h*0.6), v3(x-math.Cos(ang)*r*0.15, y-math.Sin(ang)*r*0.15, h+0.15), 0.012, 0.008, 4, b.Wood)
	}
	m.SetMat(MatFlat)
	for i := 0; i < 4; i++ {
		ang := float64(i)*math.Pi/2 + 0.6
		m.Rod(v3(x+math.Cos(ang)*r*0.85, y+math.Sin(ang)*r*0.85, h*0.35), v3(x+math.Cos(ang)*r*1.4, y+math.Sin(ang)*r*1.4, 0.05), 0.003, 0.003, 3, hexc(0x3a3024))
	}
}

func (b *fleBS) lumber(m *Mesh, hw float64) {
	b.shed(m, -0.4, 0, 0.6, 1.3, 0.55+0.05*float64(b.Age), true)
	m.SetMat(MatBark)
	for i := 0; i < 4; i++ {
		fleBox(m, -0.4, -0.3+float64(i)*0.2, 0.08+0.025*float64(i%2), 0.24, 0.07, 0.012, b.Wood.Mix(hexc(0xa08060), 0.3), b.Wood.Mix(hexc(0xa08060), 0.4))
	}
	for _, y := range []float64{0.62, 0.86} {
		m.Rod(v3(0.1, y-0.06, 0.05), v3(0.1, y+0.06, 0.3), 0.015, 0.015, 4, b.Wood)
		m.Rod(v3(0.1, y+0.06, 0.05), v3(0.1, y-0.06, 0.3), 0.015, 0.015, 4, b.Wood)
	}
	m.Rod(v3(-0.1, 0.74, 0.3), v3(0.5, 0.74, 0.3), 0.05, 0.05, 7, b.Wood.Mix(hexc(0x8a6a48), 0.3))
	m.SetMat(MatBark)
	for i := 0; i < 3+b.Age; i++ {
		row := i % 3
		lv := i / 3
		y := -0.4 + float64(row)*0.14 + float64(lv)*0.07
		m.Rod(v3(0.15, y, 0.12+float64(lv)*0.12), v3(0.8, y, 0.12+float64(lv)*0.12), 0.06, 0.06, 7, b.Wood.Mix(hexc(0x8a6a48), 0.3))
	}
	m.SetMat(MatPlank)
	m.LatheAxis(v3(0.5, 0.5, 0.05), v3(0, 0, 1), 0.14, [][2]float64{{0, 0.11}, {1, 0.1}}, 8, b.Wood.Mix(hexc(0xb89a70), 0.4), true)
	m.SetMat(MatMetal)
	m.Rod(v3(0.5, 0.5, 0.19), v3(0.42, 0.56, 0.4), 0.01, 0.01, 4, b.Wood.Scale(0.7))
	xpcSpike(m, v3(0.5, 0.5, 0.2), v3(0.58, 0.48, 0.24), 0.03, b.Iron.Scale(1.3))
	if b.Fac == fleIronvale && b.Age >= 1 {
		for i := 0; i < 3; i++ {
			m.SetMat(MatBark)
			m.LatheAxis(v3(-0.75+float64(i)*0.2, -0.75, 0.05), v3(0, 0, 1), 0.12, [][2]float64{{0, 0.07}, {1, 0.06}}, 7, b.Wood, true)
		}
	}
	if b.Age >= 2 {
		b.crane(m, v3(0.75, -0.7, 0.05), v3(-0.5, 0.6, 0).Norm(), 0.8)
	}
	if !dlteOff {
		b.dlteLumber(m, hw)
	}
}

func (b *fleBS) mine(m *Mesh, hw float64) {
	a := float64(b.Age)
	switch b.Fac {
	case fleIronvale:
		b.furnace(m, -0.2, 0.05, 0.5, 0.9+0.08*a)
		b.rocks(m, 0.55, -0.55, 0.3, 3, 2)
		if b.Age >= 1 {
			b.scaffold(m, 0.2, 0.35, 0.75, 0.85, 0.6, 2)
		}
	case fleGob:
		b.cave(m, -0.2, 0, 0.65, 0.85+0.05*a)
		b.headframe(m, 0.5, -0.45, 0.6)
	default:
		m.SetMat(MatRock)
		b.rocks(m, -0.45, 0, 0.55, 4, 3)
		b.headframe(m, 0.2, 0, 0.85+0.08*a)
		if b.Age >= 1 || !dlteOff {
			b.mass(m, -0.4, 0.55, 0.55, 0.55, 0.38+0.03*a, fleHO{Win: true})
		}
	}
	b.cart(m, v3(0.6, 0.55, 0.05))
}

func (b *fleBS) headframe(m *Mesh, x, y, h float64) {
	m.SetMat(MatFlat)
	m.Face(hexc(0x080706), v3(x-0.18, y-0.18, 0.07), v3(x+0.18, y-0.18, 0.07), v3(x+0.18, y+0.18, 0.07), v3(x-0.18, y+0.18, 0.07))
	m.SetMat(MatPlank)
	fleBlk(m, x, y, 0.05, 0.1, 0.46, 0.46, 0.44, 0.44, b.Wood, b.Wood.Scale(1.1))
	m.SetMat(MatBark)
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(x-0.2, y+s*0.2, 0.08), v3(x, y+s*0.08, h), 0.025, 0.02, 5, b.Wood)
		m.Rod(v3(x+0.2, y+s*0.2, 0.08), v3(x, y+s*0.08, h), 0.025, 0.02, 5, b.Wood)
	}
	m.Rod(v3(x, y-0.1, h), v3(x, y+0.1, h), 0.02, 0.02, 4, b.Wood)
	b.wheel(m, v3(x, y, h+0.02), v3(0, 1, 0), 0.14)
	m.SetMat(MatFlat)
	m.Rod(v3(x+0.14, y, h), v3(x+0.14, y, 0.1), 0.004, 0.004, 3, hexc(0x2a2620))
}

func (b *fleBS) cart(m *Mesh, p V3) {
	m.SetMat(MatPlank)
	fleBlk(m, p.X, p.Y, p.Z+0.07, p.Z+0.18, 0.26, 0.17, 0.3, 0.2, b.Wood, b.Wood.Scale(1.1))
	m.SetMat(MatRock)
	fleBlk(m, p.X, p.Y, p.Z+0.18, p.Z+0.22, 0.24, 0.16, 0.12, 0.08, b.Stone2, b.Stone2.Scale(0.8))
	for _, s := range []float64{-1, 1} {
		b.wheel(m, v3(p.X, p.Y+s*0.1, p.Z+0.07), v3(0, 1, 0), 0.07)
	}
	m.SetMat(MatBark)
	m.Rod(v3(p.X+0.13, p.Y-0.05, p.Z+0.15), v3(p.X+0.3, p.Y-0.05, p.Z+0.2), 0.008, 0.008, 3, b.Wood)
	m.Rod(v3(p.X+0.13, p.Y+0.05, p.Z+0.15), v3(p.X+0.3, p.Y+0.05, p.Z+0.2), 0.008, 0.008, 3, b.Wood)
}

func (b *fleBS) larder(m *Mesh, hw float64) {
	if b.Fac == fleGob {
		b.cave(m, -0.25, 0, 0.6, 0.7)
	} else {
		b.mass(m, -0.3, 0, 0.8, 1.2, 0.48, fleHO{Door: true, Win: true, DoorW: 0.26, TimberWall: b.Age == 0})
	}
	x := 0.5
	m.SetMat(MatBark)
	for _, y := range []float64{-0.5, 0.2} {
		m.Rod(v3(x, y, 0.05), v3(x, y, 0.62), 0.02, 0.018, 5, b.Wood)
	}
	m.Rod(v3(x, -0.5, 0.6), v3(x, 0.2, 0.6), 0.016, 0.016, 4, b.Wood)
	for i := 0; i < 2+b.Age/2; i++ {
		y := -0.4 + float64(i)*0.2
		m.SetMat(MatFlat)
		m.Rod(v3(x, y, 0.6), v3(x, y, 0.52), 0.003, 0.003, 3, hexc(0x302820))
		m.SetMat(MatSkin)
		m.Ellipsoid(v3(x, y, 0.5), v3(x, y, 0.3), 0.055, 6, hexc(0x7a3a30))
	}
	b.barrels(m, 0.35, 0.45, 3+b.Age/2)
}

func (b *fleBS) farm(m *Mesh, hw float64) {
	soil := hexc(0x4a3e2e)
	crop := hexc(0x6c7040)
	if b.Fac == fleAshland {
		soil, crop = hexc(0x3a3028), hexc(0x5a5a38)
	}
	if b.Fac == fleAng {
		crop = hexc(0x5c6a50)
	}
	n := 9
	for i := 0; i < n; i++ {
		y := -hw*0.85 + hw*1.7*(float64(i)+0.5)/float64(n)
		m.SetMat(MatGround)
		fleBlk(m, -0.05, y, 0.05, 0.1, hw*1.6, 0.13, hw*1.55, 0.07, soil, soil.Scale(1.1))
		m.SetMat(MatLeaf)
		for j := 0; j < 6; j++ {
			x := -hw*0.7 + hw*1.3*float64(j)/5
			p := v3(x, y, 0.1)
			m.Face(crop, p.Add(v3(-0.04, 0, 0)), p.Add(v3(0.04, 0, 0)), p.Add(v3(0.01, 0.01, 0.11+0.02*float64((i+j)%3))))
			m.Face(crop.Scale(0.9), p.Add(v3(0, -0.04, 0)), p.Add(v3(0, 0.04, 0)), p.Add(v3(-0.01, 0, 0.09)))
		}
	}
	if b.Age >= 1 || !dlteOff {
		b.fence(m, hw*0.95, hw*0.95, 0.22, 0.4)
	}
	if b.Age >= 2 || !dlteOff {
		b.shed(m, -hw*0.72, hw*0.68, 0.35, 0.45, 0.32, true)
		b.barrels(m, -hw*0.8, hw*0.6, 2)
	}
	m.SetMat(MatBark)
	m.Rod(v3(0.2, 0.1, 0.05), v3(0.2, 0.1, 0.6), 0.015, 0.012, 4, b.Wood)
	m.Rod(v3(0.2, -0.05, 0.48), v3(0.2, 0.25, 0.48), 0.01, 0.01, 4, b.Wood)
	if b.Fac == fleGob || b.Fac == fleAshland {
		b.skull(m, v3(0.2, 0.1, 0.63), 0.04)
	} else {
		m.SetMat(MatCloth)
		m.Face(b.Cloth, v3(0.21, -0.05, 0.48), v3(0.21, 0.25, 0.48), v3(0.21, 0.18, 0.28), v3(0.21, 0.02, 0.28))
	}
	if !dlteOff {
		b.dlteFarm(m, hw)
	}
}

func (b *fleBS) dock(m *Mesh, hw float64) {
	m.SetMat(MatPlank)
	for _, y := range []float64{-0.6, 0.0, 0.6} {
		fleBlk(m, hw*0.35, y, 0.12, 0.16, hw*1.2, 0.3, hw*1.2, 0.3, b.Wood, b.Wood.Scale(1.1))
		m.SetMat(MatBark)
		for _, x := range []float64{-0.1, 0.4, 0.9, 1.35} {
			for _, s := range []float64{-1, 1} {
				m.Rod(v3(x, y+s*0.14, -0.05), v3(x, y+s*0.14, 0.24), 0.025, 0.022, 5, b.Wood.Scale(0.75))
			}
		}
		m.SetMat(MatPlank)
	}
	b.shed(m, -hw*0.55, 0, 0.75, 1.5, 0.65+0.05*float64(b.Age), false)
	m.SetMat(MatPlank)
	for i := 0; i < 5; i++ {
		x := -hw*0.75 + float64(i)*0.1
		m.Rod(v3(x, -0.3, 0.12), v3(x, -0.18, 0.4), 0.012, 0.012, 4, b.Wood.Scale(1.1))
		m.Rod(v3(x, 0.3, 0.12), v3(x, 0.18, 0.4), 0.012, 0.012, 4, b.Wood.Scale(1.1))
	}
	m.Rod(v3(-hw*0.8, 0, 0.1), v3(-hw*0.3, 0, 0.1), 0.02, 0.02, 4, b.Wood)
	b.crane(m, v3(hw*0.75, 0.3, 0.16), v3(0.3, -1, 0).Norm(), 0.9)
	b.barrels(m, hw*0.3, -0.75, 4)
	if b.Age >= 1 {
		b.banner(m, v3(hw*0.95, 0.6, 0.15), 0.9, 0)
	}
}

func (b *fleBS) barracks(m *Mesh, hw float64) {
	a := float64(b.Age)
	switch b.Fac {
	case fleAshland:
		b.mass(m, -hw*0.5, 0, 1.1, 1.7, 0.75+0.08*a, fleHO{Door: true, Win: true, DoorW: 0.3})
		b.drillYard(m, hw*0.02, -hw*0.85, hw*0.92, hw*0.85)
		b.tower(m, -hw*0.8, hw*0.8, 0.18, 1.0+0.12*a)
	case fleIronvale:
		b.pit(m, hw*0.2, 0, 0.62)
		b.mass(m, -hw*0.66, 0, 0.62, 1.5, 0.6+0.05*a, fleHO{Door: true, Win: true, DoorW: 0.26})
		if b.Fac == fleIronvale {
			b.crane(m, v3(hw*0.25, hw*0.75, 0.05), v3(0, -1, 0), 1.1)
			b.wheel(m, v3(hw*0.75, -hw*0.7, 0.35), v3(1, 0, 0), 0.3)
			m.SetMat(MatBark)
			m.Rod(v3(hw*0.75, -hw*0.7-0.05, 0.05), v3(hw*0.75, -hw*0.7, 0.35), 0.025, 0.025, 4, b.Wood)
			if b.Age >= 1 {
				b.scaffold(m, -hw*0.4, -hw*0.9, 0.0, -hw*0.6, 0.85, 2)
			}
		} else {
			for i := 0; i < 8; i++ {
				ang := float64(i)*math.Pi/4 + 0.3
				p := v3(hw*0.2+math.Cos(ang)*0.78, math.Sin(ang)*0.78, 0.12)
				m.SetMat(MatMetal)
				xpcSpike(m, p, p.Add(v3(math.Cos(ang)*0.12, math.Sin(ang)*0.12, 0.3+0.05*a)), 0.03, b.Iron)
			}
			b.tower(m, -hw*0.75, hw*0.8, 0.2, 1.1+0.1*a)
		}
	case fleGob:
		b.cave(m, -hw*0.1, 0, 0.85, 1.0+0.08*a)
		b.walkway(m, hw*0.35, hw*0.45, hw*0.85, hw*0.85, 0.5)
		if b.Age >= 2 {
			b.tower(m, -hw*0.7, -hw*0.75, 0.18, 1.1)
		}
	default:
		b.hall(m, -hw*0.4, 0, 1.0, 1.9, 0.75+0.05*a, fleHO{Door: true, Win: true, Buttress: true, DoorW: 0.34})
		b.tower(m, -hw*0.8, -hw*0.75, 0.22, 1.4+0.1*a)
		b.drillYard(m, hw*0.05, -hw*0.8, hw*0.9, hw*0.8)
		if b.Age >= 1 {
			b.ice(m, -hw*0.85, hw*0.85, 0.2, 4)
		}
	}
	if b.Age >= 1 {
		b.banner(m, v3(hw*0.9, hw*0.85, 0.05), 1.0, 1)
	}
	if b.Age >= 2 && b.Fac != fleGob {
		b.brazier(m, v3(hw*0.9, -hw*0.85, 0.05), 0.06)
	}
}

func (b *fleBS) archery(m *Mesh, hw float64) {
	a := float64(b.Age)
	switch b.Fac {
	case fleIronvale:
		old := b.RM
		b.RM = MatThatch
		roofC := b.Roof
		b.Roof = hexc(0x7a6a48)
		top := b.hall(m, -0.1, 0, 1.2, 1.9, 0.6, fleHO{Door: true, TimberWall: true, DoorW: 0.34, RoofH: 0.75})
		b.RM, b.Roof = old, roofC
		m.SetMat(MatFlat)
		for _, s := range []float64{-1, 1} {
			p := v3(-0.1, s*1.0, top-0.02)
			for _, d := range []float64{-1, 1} {
				m.Rod(p, p.Add(v3(d*0.12, s*0.04, 0.18)), 0.012, 0.004, 4, hexc(0xd8ccb0))
			}
		}
		for _, y := range []float64{-0.55, 0.55} {
			m.SetMat(MatPlank)
			m.LatheAxis(v3(0.51, y, 0.4), v3(1, 0, 0), 0.03, [][2]float64{{0, 0.13}, {1, 0.12}}, 10, hexc(0x7a5030), true)
			m.SetMat(MatMetal)
			m.Sphere(0.545, y, 0.4, 0.03, 5, b.Iron)
		}
		m.SetMat(MatFlat)
		m.Glow(b.Glow, v3(0.9, -0.7, 0.06), v3(1.0, -0.7, 0.06), v3(0.95, -0.7, 0.25))
		if b.Age >= 2 {
			b.tent(m, -1.0, 0.95, 0.3, 0.55)
		}
	case fleAshland:
		sand := hexc(0xb8976a)
		old := b.Stone
		b.Stone = sand
		b.SM = MatPlaster
		b.hall(m, -0.2, 0, 1.3, 1.8, 0.7+0.05*a, fleHO{Door: true, Win: true, Flat: true, DoorW: 0.34, Taper: 0.01})
		b.Stone, b.SM = old, MatStone
		m.SetMat(MatPlaster)
		fleRingZ(m, -0.25, 0, []float64{0.75, 0.95}, []float64{0.4, 0.4}, 12, 0, sand.Scale(0.95), false)
		m.Dome(-0.25, 0, 0.95, 0.4, 0.45, 12, hexc(0xc8a060))
		m.SetMat(MatMetal)
		m.Rod(v3(-0.25, 0, 1.38), v3(-0.25, 0, 1.6), 0.015, 0.003, 4, hexc(0xd8b050))
		m.SetMat(MatCloth)
		for _, s := range []float64{-1, 1} {
			m.SetMat(MatBark)
			m.Rod(v3(0.95, s*0.6, 0.05), v3(0.95, s*0.6, 0.6), 0.015, 0.015, 4, b.Wood)
		}
		m.SetMat(MatCloth)
		m.Face(hexc(0x9a2a20), v3(0.47, -0.65, 0.68), v3(0.47, 0.65, 0.68), v3(0.97, 0.65, 0.58), v3(0.97, -0.65, 0.58))
		for i := 0; i < 6; i++ {
			y := -0.6 + float64(i)*0.24
			m.Face(hexc(0xd8a840), v3(0.97, y, 0.58), v3(0.97, y+0.08, 0.58), v3(0.97, y+0.04, 0.5))
		}
		if b.Age >= 2 {
			for _, s := range []float64{-1, 1} {
				b.obelisk(m, -1.0, s*1.0, 0.06, 0.9, false)
			}
		}
	case fleGob:
		b.rocks(m, -0.2, 0.55, 0.75, 5, 2)
		b.rocks(m, -0.2, -0.55, 0.75, 5, 9)
		b.crack(m, 0.55, 0.9)
		m.SetMat(MatBark)
		for i := 0; i < 3; i++ {
			x := 0.4 - float64(i)*0.3
			m.Rod(v3(x, -0.4, 0.3+float64(i)*0.18), v3(x, 0.4, 0.34+float64(i)*0.18), 0.03, 0.03, 5, b.Wood)
		}
		b.walkway(m, 0.5, 0.6, 1.0, 1.0, 0.45)
		if b.Age >= 1 {
			b.cave(m, -0.95, 0, 0.42, 0.6)
		}
		if !dlteOff {
			b.dlteRift(m, hw, 0.55, 0.9, false)
		}
	default:
		b.hall(m, -0.3, 0, 1.1, 1.8, 0.8+0.05*a, fleHO{Door: true, Win: true, Buttress: true, DoorW: 0.3})
		m.SetMat(MatCut)
		for i := 0; i < 5; i++ {
			y := -0.72 + float64(i)*0.36
			fleRingZ(m, 0.4, y, []float64{0.06, 0.12, 0.7, 0.76}, []float64{0.08, 0.055, 0.05, 0.075}, 6, 0, b.Stone2.Scale(1.1), true)
		}
		fleBlk(m, 0.4, 0, 0.76, 0.86, 0.2, 1.7, 0.2, 1.7, b.Stone2, b.Stone2.Scale(1.15))
		if b.Age >= 2 {
			b.statue(m, 0.95, -0.75, 0.5)
			b.statue(m, 0.95, 0.75, 0.5)
		}
	}
	if b.Age >= 1 {
		b.banner(m, v3(hw*0.9, -hw*0.88, 0.05), 1.0, 0)
	}
}

func (b *fleBS) pen(m *Mesh, hw float64, herd bool) {
	a := float64(b.Age)
	if herd {
		b.fence(m, hw*0.9, hw*0.9, 0.3, 0.4)
		b.hall(m, -hw*0.55, 0, 0.6, 1.1, 0.4, fleHO{Door: true, TimberWall: true, DoorW: 0.3})
		m.SetMat(MatPlank)
		fleBlk(m, 0.35, -0.45, 0.06, 0.16, 0.5, 0.14, 0.55, 0.18, b.Wood, b.Wood.Scale(1.1))
		m.SetMat(MatThatch)
		m.Dome(0.4, 0.5, 0.06, 0.2, 0.22, 8, hexc(0x9a8650))
		return
	}
	switch b.Fac {
	case fleIronvale:
		b.pit(m, hw*0.25, 0, 0.55)
		b.fence(m, hw*0.92, hw*0.92, 0.35+0.03*a, 0.0)
		b.mass(m, -hw*0.6, 0, 0.6, 1.3, 0.5, fleHO{Door: true, DoorW: 0.32, Win: b.Age >= 2})
		b.bones(m, hw*0.6, hw*0.6)
	case fleAshland:
		b.cage(m, hw*0.25, 0, 0.55, 0.6, 0.8+0.05*a)
		b.mass(m, -hw*0.62, 0, 0.6, 1.4, 0.65, fleHO{Door: true, Win: true, DoorW: 0.3})
		m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(hw*0.25+0.55, s*0.6, 0.85), v3(hw*0.95, s*0.85, 0.06), 0.012, 0.012, 3, b.Iron.Scale(1.3))
		}
		b.bones(m, -hw*0.1, hw*0.8)
	case fleGob:
		b.rocks(m, -hw*0.5, 0, 0.7, 5, 4)
		b.pit(m, hw*0.25, 0, 0.5)
		b.webs(m, v3(hw*0.25, 0, 0.2), 0.55)
		if b.Age >= 1 {
			b.cave(m, -hw*0.55, hw*0.6, 0.4, 0.55)
		}
	default:
		b.cave(m, -hw*0.3, 0, 0.75, 0.95+0.05*a)
		b.fence(m, hw*0.92, hw*0.92, 0.38, 0.5)
		b.bones(m, hw*0.5, -hw*0.6)
	}
	if b.Age >= 1 {
		b.banner(m, v3(hw*0.9, hw*0.9, 0.05), 1.0, 1)
	}
}

func (b *fleBS) bones(m *Mesh, x, y float64) {
	m.SetMat(MatFlat)
	bone := hexc(0xd0c8aa)
	for i := 0; i < 4; i++ {
		ang := float64(i) * 1.7
		p := v3(x+math.Cos(ang)*0.12, y+math.Sin(ang)*0.12, 0.08)
		m.Rod(p, p.Add(v3(math.Cos(ang+1)*0.14, math.Sin(ang+1)*0.14, 0.01)), 0.01, 0.01, 4, bone)
	}
	b.skull(m, v3(x, y, 0.1), 0.035)
}

func (b *fleBS) webs(m *Mesh, c V3, r float64) {
	m.SetMat(MatFlat)
	web := hexc(0xd8dcd8)
	n0 := len(m.cur.F)
	for i := 0; i < 6; i++ {
		ang := float64(i) * math.Pi / 3
		p := c.Add(v3(math.Cos(ang)*r, math.Sin(ang)*r, 0.25+0.1*float64(i%2)))
		q := c.Add(v3(math.Cos(ang+math.Pi/3)*r, math.Sin(ang+math.Pi/3)*r, 0.25))
		m.Face(web, c, p, q)
	}
	for i := n0; i < len(m.cur.F); i++ {
		m.cur.F[i].Alpha = 0.22
	}
	for i := 0; i < 6; i++ {
		ang := float64(i) * math.Pi / 3
		m.Rod(c, c.Add(v3(math.Cos(ang)*r, math.Sin(ang)*r, 0.28)), 0.004, 0.004, 3, web)
	}
}

func (b *fleBS) forge(m *Mesh, hw float64) {
	a := float64(b.Age)
	if b.Fac == fleGob {
		b.cave(m, -hw*0.45, hw*0.3, 0.6, 0.8)
	} else {
		b.mass(m, -hw*0.62, hw*0.35, 0.55, 0.9, 0.55+0.05*a, fleHO{Door: true, Win: true, DoorW: 0.24, Lit: true})
	}
	b.furnace(m, -hw*0.05, -hw*0.35, 0.5+0.03*a, 1.2+0.12*a)
	b.chimney(m, -hw*0.7, -hw*0.75, 0.05, 0.11, 1.6+0.15*a)
	if b.Age >= 2 {
		b.chimney(m, -hw*0.85, -hw*0.4, 0.05, 0.09, 1.3+0.15*a)
	}
	m.SetMat(MatCut)
	fleBlk(m, hw*0.55, hw*0.6, 0.05, 0.14, 0.42, 0.26, 0.42, 0.26, b.Stone2, b.Stone2)
	m.SetMat(MatFlat)
	m.Glow(b.Glow.Scale(0.45), v3(hw*0.55-0.17, hw*0.6-0.09, 0.142), v3(hw*0.55+0.17, hw*0.6-0.09, 0.142), v3(hw*0.55+0.17, hw*0.6+0.09, 0.142), v3(hw*0.55-0.17, hw*0.6+0.09, 0.142))
	m.SetMat(MatMetal)
	ax, ay := hw*0.55, -hw*0.3
	fleBlk(m, ax, ay, 0.06, 0.22, 0.1, 0.1, 0.06, 0.06, b.Wood, b.Wood)
	m.Extrude(Frame{v3(ax, ay, 0.22), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.1, 0}, {0.06, 0}, {0.14, 0.05}, {0.06, 0.07}, {-0.1, 0.07}}, -0.04, 0.04, 0.005, b.Iron.Scale(1.2), b.Iron.Scale(1.3))
	m.SetMat(MatBark)
	rx := hw * 0.9
	m.Rod(v3(rx, -0.1, 0.05), v3(rx, -0.1, 0.55), 0.015, 0.015, 4, b.Wood)
	m.Rod(v3(rx, 0.5, 0.05), v3(rx, 0.5, 0.55), 0.015, 0.015, 4, b.Wood)
	m.Rod(v3(rx, -0.1, 0.45), v3(rx, 0.5, 0.45), 0.012, 0.012, 4, b.Wood)
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		y := -0.02 + float64(i)*0.14
		m.Rod(v3(rx-0.03, y, 0.06), v3(rx+0.02, y, 0.75), 0.008, 0.008, 3, b.Wood.Scale(0.8))
		xpcSpike(m, v3(rx+0.02, y, 0.73), v3(rx+0.025, y, 0.85), 0.02, b.Iron.Scale(1.4))
	}
	b.barrels(m, hw*0.5, hw*0.75, 2)
	if b.Age >= 1 {
		b.banner(m, v3(hw*0.92, -hw*0.88, 0.05), 1.0, 0)
	}
}

func (b *fleBS) market(m *Mesh, hw float64) {
	if b.Fac == fleGob {
		b.cave(m, -hw*0.4, 0, 0.8, 0.9)
	} else {
		b.mass(m, -hw*0.5, 0, 0.9, 1.6, 0.6, fleHO{Door: true, Win: true, DoorW: 0.3})
	}
	for _, y := range []float64{-0.75, 0.0, 0.75} {
		x := hw * 0.35
		m.SetMat(MatBark)
		for _, q := range [][2]float64{{-0.25, -0.25}, {0.25, -0.25}, {-0.25, 0.25}, {0.25, 0.25}} {
			m.Rod(v3(x+q[0], y+q[1], 0.05), v3(x+q[0], y+q[1], 0.55+0.06*q[0]*-4), 0.014, 0.014, 4, b.Wood)
		}
		m.SetMat(MatPlank)
		fleBlk(m, x, y, 0.22, 0.28, 0.5, 0.45, 0.5, 0.45, b.Wood, b.Wood.Scale(1.1))
		m.SetMat(MatCloth)
		m.Face(b.PC.Scale(0.85), v3(x-0.28, y-0.28, 0.62), v3(x-0.28, y+0.28, 0.62), v3(x+0.3, y+0.28, 0.5), v3(x+0.3, y-0.28, 0.5))
		m.Face(b.Cloth, v3(x+0.3, y-0.28, 0.5), v3(x+0.3, y+0.28, 0.5), v3(x+0.3, y+0.28, 0.44), v3(x+0.3, y-0.28, 0.44))
	}
	b.barrels(m, hw*0.75, -hw*0.85, 3)
	b.cart(m, v3(hw*0.8, hw*0.75, 0.05))
	if b.Age >= 1 {
		b.banner(m, v3(hw*0.05, hw*0.92, 0.05), 1.1, 1)
	}
}

func (b *fleBS) sanctum(m *Mesh, hw float64, k BKind) {
	a := float64(b.Age)
	if b.Fac == fleGob && k == BUniversity {
		b.cave(m, -hw*0.3, hw*0.15, 0.75, 0.95)
		m.SetMat(MatCut)
		for i := 0; i < 4; i++ {
			x, y := hw*0.55, -hw*0.75+float64(i)*0.22
			fleBlk(m, x, y, 0.05, 0.4+0.08*float64(i%2), 0.06, 0.16, 0.05, 0.13, b.Stone2.Scale(1.15), b.Stone2.Scale(1.25))
			m.SetMat(MatFlat)
			m.Face(hexc(0x2a2018), v3(x+0.031, y-0.04, 0.15), v3(x+0.031, y+0.04, 0.15), v3(x+0.031, y+0.04, 0.32), v3(x+0.031, y-0.04, 0.32))
			m.SetMat(MatCut)
		}
		m.SetMat(MatCloth)
		for i := 0; i < 3; i++ {
			m.Rod(v3(hw*0.2, hw*0.55+float64(i)*0.06, 0.08+0.05*float64(i%2)), v3(hw*0.45, hw*0.55+float64(i)*0.06, 0.08+0.05*float64(i%2)), 0.03, 0.03, 6, hexc(0xc8b890))
		}
		b.bones(m, hw*0.75, hw*0.75)
		b.walkway(m, -hw*0.85, -hw*0.85, -hw*0.4, -hw*0.4, 0.6)
		if b.Age >= 1 {
			b.banner(m, v3(hw*0.9, hw*0.15, 0.05), 1.0, 0)
		}
		return
	}
	if b.Fac == fleGob && k == BTech {
		b.cave(m, -hw*0.2, 0, 0.85, 1.05)
		m.SetMat(MatMetal)
		gold := hexc(0xc8a040)
		for i := 0; i < 5; i++ {
			ang := float64(i) * 1.25
			m.Dome(hw*0.5+math.Cos(ang)*0.12, -hw*0.5+math.Sin(ang)*0.12, 0.05, 0.12-0.015*float64(i), 0.1, 7, gold.Scale(0.9+0.05*float64(i%3)))
		}
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xffd070), v3(hw*0.5, -hw*0.5, 0.18), 0.05)
		m.SetMat(MatPlank)
		for i := 0; i < 2; i++ {
			x, y := hw*0.62, hw*0.35+float64(i)*0.3
			fleBox(m, x, y, 0.13, 0.1, 0.07, 0.07, b.Wood.Scale(1.1), b.Wood.Scale(1.2))
			m.SetMat(MatMetal)
			m.Face(gold, v3(x+0.101, y-0.07, 0.15), v3(x+0.101, y+0.07, 0.15), v3(x+0.101, y+0.07, 0.17), v3(x+0.101, y-0.07, 0.17))
			m.SetMat(MatPlank)
		}
		b.cage(m, hw*0.1, -hw*0.8, 0.2, 0.15, 0.5)
		b.tower(m, -hw*0.75, hw*0.75, 0.2, 1.2+0.1*a)
		if b.Age >= 1 {
			b.banner(m, v3(hw*0.9, 0.0, 0.05), 1.1, 0)
		}
		return
	}
	if b.Fac == fleGob {
		b.cave(m, -hw*0.25, 0, 0.8, 1.0)
		for i := 0; i < 3; i++ {
			y := -0.6 + float64(i)*0.6
			m.SetMat(MatBark)
			m.Rod(v3(hw*0.75, y, 0.05), v3(hw*0.75, y, 0.8+0.1*float64(i%2)), 0.03, 0.02, 5, b.Wood.Scale(0.75))
			b.skull(m, v3(hw*0.75, y, 0.85+0.1*float64(i%2)), 0.045)
		}
		b.tower(m, -hw*0.7, hw*0.7, 0.2, 1.2+0.1*a)
		m.SetMat(MatFlat)
		m.GlowDot(b.Glow, v3(hw*0.45, 0, 0.15), 0.1)
		return
	}
	glow := b.Glow
	if b.Fac == fleAshland && k == BMonastery {
		b.Glow, b.Win = hexc(0x9aff70), hexc(0xa8ff80)
	}
	b.mass(m, -hw*0.2, -hw*0.15, 1.1, 1.3, 0.75+0.05*a, fleHO{Door: true, Win: true, Buttress: true, DoorW: 0.3, Lit: true})
	th := 1.6 + 0.15*a
	if k == BUniversity {
		th += 0.3
	}
	b.tower(m, -hw*0.62, hw*0.62, 0.24, th)
	switch k {
	case BMonastery:
		b.obelisk(m, hw*0.6, hw*0.55, 0.07, 0.8, true)
		b.obelisk(m, hw*0.6, -hw*0.75, 0.07, 0.8, true)
		b.brazier(m, v3(hw*0.75, -hw*0.1, 0.06), 0.08)
	case BUniversity:
		m.SetMat(MatPlank)
		for i := 0; i < 3; i++ {
			fleBox(m, hw*0.7, -hw*0.7+float64(i)*0.16, 0.12, 0.06, 0.06, 0.06, b.Wood.Scale(1.1), b.Cloth)
		}
		b.statue(m, hw*0.75, hw*0.45, 0.55)
	default:
		b.chimney(m, hw*0.5, hw*0.55, 0.06, 0.12, 1.1+0.1*a)
		m.SetMat(MatMetal)
		for i := 0; i < 2; i++ {
			x, y := hw*0.65, -hw*0.4-float64(i)*0.3
			m.LatheAxis(v3(x, y, 0.06), v3(0, 0, 1), 0.25, [][2]float64{{0, 0.1}, {0.8, 0.12}, {1, 0.11}}, 8, b.Iron, false)
			m.SetMat(MatFlat)
			m.Glow(b.Glow, fleRingTop(x, y, 0.3, 0.1, 8)...)
			m.SetMat(MatMetal)
		}
	}
	if b.Age >= 1 {
		b.banner(m, v3(hw*0.9, hw*0.9, 0.05), 1.0, 1)
	}
	b.Glow, b.Win = glow, fleStyle(b.C).Win
}

func (b *fleBS) workshop(m *Mesh, hw float64) {
	a := float64(b.Age)
	if b.Fac == fleGob {
		b.rocks(m, -hw*0.4, hw*0.4, 0.9, 6, 3)
		b.rocks(m, -hw*0.4, -hw*0.5, 0.8, 5, 11)
		b.crack(m, 0.25, 1.2)
		b.rocks(m, hw*0.6, 0, 0.4, 3, 6)
		if b.Age >= 1 {
			b.walkway(m, hw*0.3, hw*0.55, hw*0.85, hw*0.9, 0.55)
		}
		if !dlteOff {
			b.dlteRift(m, hw, 0.25, 1.2, true)
		}
		return
	}
	b.mass(m, -hw*0.6, -hw*0.45, 0.9, 0.9, 0.6+0.05*a, fleHO{Door: true, Win: true, DoorW: 0.3})
	b.scaffold(m, -hw*0.1, -hw*0.1, hw*0.7, hw*0.85, 1.1+0.1*a, 2)
	b.catapult(m, v3(hw*0.35, -hw*0.55, 0.05), 0.9)
	b.wheel(m, v3(-hw*0.75, hw*0.6, 0.25), v3(1, 0.3, 0).Norm(), 0.22)
	m.SetMat(MatBark)
	for i := 0; i < 3; i++ {
		m.Rod(v3(-hw*0.9, hw*0.15+float64(i)*0.12, 0.1), v3(-hw*0.2, hw*0.15+float64(i)*0.12, 0.1), 0.05, 0.05, 6, b.Wood)
	}
	if b.Age >= 1 {
		b.banner(m, v3(hw*0.92, -hw*0.9, 0.05), 1.1, 0)
	}
}

func (b *fleBS) catapult(m *Mesh, p V3, s float64) {
	m.SetMat(MatPlank)
	fleBlk(m, p.X, p.Y, p.Z+0.06*s, p.Z+0.12*s, 0.7*s, 0.4*s, 0.7*s, 0.4*s, b.Wood, b.Wood.Scale(1.1))
	for _, x := range []float64{-0.25, 0.25} {
		for _, y := range []float64{-0.22, 0.22} {
			b.wheel(m, p.Add(v3(x*s, y*s, 0.08*s)), v3(0, 1, 0), 0.08*s)
		}
	}
	m.SetMat(MatBark)
	for _, y := range []float64{-0.14, 0.14} {
		m.Rod(p.Add(v3(-0.2*s, y*s, 0.12*s)), p.Add(v3(0, y*s, 0.5*s)), 0.025*s, 0.022*s, 5, b.Wood)
		m.Rod(p.Add(v3(0.2*s, y*s, 0.12*s)), p.Add(v3(0, y*s, 0.5*s)), 0.025*s, 0.022*s, 5, b.Wood)
	}
	m.Rod(p.Add(v3(0.3*s, 0, 0.18*s)), p.Add(v3(-0.35*s, 0, 0.8*s)), 0.03*s, 0.022*s, 5, b.Wood.Scale(0.9))
	m.SetMat(MatMetal)
	m.Rod(p.Add(v3(0, -0.15*s, 0.48*s)), p.Add(v3(0, 0.15*s, 0.48*s)), 0.02*s, 0.02*s, 5, b.Iron)
	fleRock(m, p.Add(v3(-0.36*s, 0, 0.84*s)), 0.06*s, b.Stone2, 1)
	if b.Fac == fleAshland {
		m.SetMat(MatMetal)
		fleBox(m, p.X+0.3*s, p.Y, p.Z+0.24*s, 0.07*s, 0.1*s, 0.07*s, b.Iron, b.Iron)
	}
}

func (b *fleBS) crossbow(m *Mesh, p V3, s float64) {
	m.SetMat(MatBark)
	m.Rod(p, p.Add(v3(0, 0, 0.12*s)), 0.03*s, 0.03*s, 5, b.Wood)
	q := p.Add(v3(0, 0, 0.14*s))
	m.SetMat(MatPlank)
	m.Extrude(Frame{q, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.25 * s, -0.02 * s}, {0.25 * s, -0.02 * s}, {0.27 * s, 0.02 * s}, {-0.25 * s, 0.03 * s}}, -0.03*s, 0.03*s, 0.004, b.Wood, b.Wood.Scale(1.1))
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.Rod(q.Add(v3(0.2*s, 0, 0.01*s)), q.Add(v3(0.12*s, d*0.3*s, 0.01*s)), 0.012*s, 0.008*s, 4, b.Iron.Scale(1.2))
		m.Rod(q.Add(v3(0.12*s, d*0.3*s, 0.01*s)), q.Add(v3(-0.12*s, 0, 0.02*s)), 0.002*s, 0.002*s, 3, hexc(0x2a2620))
	}
	m.Rod(q.Add(v3(-0.1*s, 0, 0.04*s)), q.Add(v3(0.32*s, 0, 0.04*s)), 0.008*s, 0.008*s, 4, b.Wood.Scale(0.8))
	xpcSpike(m, q.Add(v3(0.32*s, 0, 0.04*s)), q.Add(v3(0.38*s, 0, 0.04*s)), 0.02*s, b.Iron.Scale(1.3))
}

func (b *fleBS) nest(m *Mesh, hw float64) {
	a := float64(b.Age)
	h := 1.5 + 0.15*a
	var top float64
	switch b.Fac {
	case fleAshland, fleAng:
		b.tower(m, hw*0.55, -hw*0.55, 0.22, h*0.8)
		fallthrough
	default:
		m.SetMat(MatRock)
		fleCrag(m, -hw*0.2, 0, []float64{0.05, h * 0.35, h * 0.7, h}, []float64{0.85, 0.6, 0.48, 0.42}, 9, 3, b.Stone)
		fleCrag(m, hw*0.25, hw*0.3, []float64{0.05, h * 0.3, h * 0.55}, []float64{0.45, 0.32, 0.2}, 7, 8, b.Stone2)
		b.rocks(m, -hw*0.2, 0, 0.8, 4, 2)
		top = h
	}
	m.SetMat(MatBark)
	c := v3(-hw*0.2, 0, top-0.05)
	for i := 0; i < 14; i++ {
		ang := float64(i) * math.Pi / 7
		r := 0.42
		p := c.Add(v3(math.Cos(ang)*r, math.Sin(ang)*r, 0.05*float64(i%2)))
		q := c.Add(v3(math.Cos(ang+0.9)*r, math.Sin(ang+0.9)*r, 0.08))
		m.Rod(p, q, 0.045, 0.035, 5, b.Wood.Scale(0.8+0.1*float64(i%3)))
	}
	if b.Fac == fleGob {
		m.SetMat(MatFlat)
		m.GlowDot(b.Glow, c.Add(v3(0, 0, 0.1)), 0.15)
	}
	m.SetMat(MatBark)
	m.Rod(c.Add(v3(0.2, 0, 0.0)), c.Add(v3(0.95, 0, 0.12)), 0.035, 0.025, 5, b.Wood)
	b.bones(m, hw*0.55, hw*0.55)
	if b.Fac == fleIronvale {
		m.SetMat(MatBark)
		t := v3(hw*0.6, -hw*0.6, 0.05)
		m.Rod(t, t.Add(v3(0, 0, 1.0)), 0.04, 0.02, 5, b.Wood.Scale(0.7))
		for i := 0; i < 4; i++ {
			ang := float64(i) * 1.6
			p := t.Add(v3(0, 0, 0.5+0.12*float64(i)))
			m.Rod(p, p.Add(v3(math.Cos(ang)*0.3, math.Sin(ang)*0.3, 0.2)), 0.015, 0.005, 4, b.Wood.Scale(0.7))
		}
	}
	if b.Age >= 1 {
		b.banner(m, v3(hw*0.9, hw*0.9, 0.05), 1.0, 1)
	}
}

func (b *fleBS) specA(m *Mesh, hw float64) {
	a := float64(b.Age)
	switch b.Fac {
	case fleIronvale:
		old, oc := b.RM, b.Roof
		b.RM, b.Roof = MatThatch, hexc(0x7a6a48)
		b.hall(m, -hw*0.3, 0, 1.4, 2.3, 0.7, fleHO{Door: true, TimberWall: true, DoorW: 0.4, RoofH: 0.95})
		b.RM, b.Roof = old, oc
		b.tent(m, hw*0.5, hw*0.6, 0.35, 0.65)
		b.tent(m, hw*0.55, -hw*0.6, 0.3, 0.55)
		m.SetMat(MatFlat)
		m.Glow(b.Glow, v3(hw*0.55, 0, 0.06), v3(hw*0.7, 0, 0.06), v3(hw*0.62, 0, 0.32))
		b.spikes(m, v3(-hw*0.95, -hw*0.95, 0.05), v3(-hw*0.95, hw*0.95, 0.05), v3(-1, 0, 0), 9, 0.4, true)
	case fleAshland:
		b.fence(m, hw*0.92, hw*0.92, 0.75+0.05*a, 0.7)
		m.SetMat(MatFlat)
		for _, s := range []float64{-1, 1} {
			p := v3(hw*0.95, s*0.4, 0.05)
			m.Rod(p, p.Add(v3(0.1, -s*0.05, 0.6)), 0.06, 0.035, 6, hexc(0xd8ccb0))
			m.Rod(p.Add(v3(0.1, -s*0.05, 0.6)), p.Add(v3(0.0, -s*0.18, 1.05)), 0.035, 0.008, 6, hexc(0xe0d6bc))
		}
		b.tent(m, -hw*0.5, hw*0.45, 0.4, 0.75)
		b.tent(m, -hw*0.55, -hw*0.4, 0.45, 0.85)
		m.SetMat(MatThatch)
		m.Dome(hw*0.2, 0, 0.06, 0.3, 0.3, 8, hexc(0x8a7a48))
		if !dlteOff {
			b.dlteMumakPen(m, hw)
		}
	case fleGob:
		b.rocks(m, -hw*0.3, 0, 1.0, 6, 5)
		b.pit(m, hw*0.25, 0, 0.6)
		m.SetMat(MatFlat)
		m.Glow(hexc(0xff5020), fleRingTop(hw*0.25, 0, 0.21, 0.5, 10)...)
		b.nestRing(m, v3(hw*0.25, 0, 0.2), 0.6)
		b.tower(m, -hw*0.75, hw*0.75, 0.2, 1.2+0.1*a)
	default:
		m.SetMat(MatGround)
		hh := 0.9 + 0.05*a
		fleCrag(m, -hw*0.15, 0, []float64{0.04, hh * 0.45, hh * 0.85, hh}, []float64{hw * 0.78, hw * 0.68, hw * 0.4, hw * 0.12}, 12, 5, hexc(0x4a5040))
		for i := 0; i < 7; i++ {
			ang := float64(i)*0.85 + 1.4
			fleRock(m, v3(-hw*0.15+math.Cos(ang)*hw*0.78, math.Sin(ang)*hw*0.78, 0.08), 0.1, b.Stone2, i)
		}
		m.SetMat(MatCut)
		for _, s := range []float64{-1, 1} {
			fleBlk(m, hw*0.5, s*0.25, 0.05, 0.6, 0.16, 0.14, 0.13, 0.12, b.Stone2, b.Stone2)
		}
		fleBlk(m, hw*0.5, 0, 0.6, 0.72, 0.2, 0.7, 0.2, 0.7, b.Stone2, b.Stone2.Scale(1.1))
		m.SetMat(MatFlat)
		m.Face(b.Shadow, v3(hw*0.55, -0.17, 0.05), v3(hw*0.55, 0.17, 0.05), v3(hw*0.55, 0.17, 0.58), v3(hw*0.55, -0.17, 0.58))
		m.GlowDot(b.Glow, v3(hw*0.56, 0, 0.3), 0.07)
		for i := 0; i < 5; i++ {
			ang := float64(i)*1.25 - 2.5
			b.obelisk(m, math.Cos(ang)*hw*0.85, math.Sin(ang)*hw*0.85, 0.06, 0.55+0.1*float64(i%2), b.Age >= 2)
		}
	}
	if b.Age >= 1 {
		b.banner(m, v3(hw*0.92, -hw*0.92, 0.05), 1.2, 0)
	}
	if !dlteOff && b.Fac == fleAng {
		b.dlteBarrow(m, hw)
	}
}

func (b *fleBS) nestRing(m *Mesh, c V3, r float64) {
	m.SetMat(MatBark)
	for i := 0; i < 12; i++ {
		ang := float64(i) * math.Pi / 6
		p := c.Add(v3(math.Cos(ang)*r, math.Sin(ang)*r, 0.03*float64(i%2)))
		q := c.Add(v3(math.Cos(ang+0.8)*r, math.Sin(ang+0.8)*r, 0.07))
		m.Rod(p, q, 0.025, 0.02, 4, b.Wood.Scale(0.75))
	}
}

func (b *fleBS) altar(m *Mesh, hw float64) {
	a := float64(b.Age)
	m.SetMat(MatCut)
	for i := 0; i < 3; i++ {
		r := hw * (0.75 - 0.16*float64(i))
		fleBlk(m, 0, 0, 0.06+float64(i)*0.12, 0.18+float64(i)*0.12, r*2, r*2, r*2-0.04, r*2-0.04, b.Stone2.Scale(1-0.05*float64(i)), b.Stone2.Scale(1.1))
	}
	zt := 0.42
	switch b.Fac {
	case fleIronvale:
		for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			b.obelisk(m, q[0]*hw*0.42, q[1]*hw*0.42, 0.13, 1.9+0.15*a, true)
		}
		m.SetMat(MatCut)
		fleRingZ(m, 0, 0, []float64{zt, zt + 0.1, zt + 0.55, zt + 0.65}, []float64{0.3, 0.2, 0.15, 0.28}, 8, 0, hexc(0x26292b), true)
		for i := 0; i < 4; i++ {
			ang := float64(i)*math.Pi/2 + math.Pi/4
			p := v3(math.Cos(ang)*0.2, math.Sin(ang)*0.2, zt+0.62)
			m.Rod(p, p.Add(v3(math.Cos(ang)*0.04, math.Sin(ang)*0.04, 0.3)), 0.035, 0.004, 4, hexc(0x26292b))
		}
		m.SetMat(MatFlat)
		m.Sphere(0, 0, zt+0.85, 0.22, 10, hexc(0x2a2236))
		m.GlowDot(hexc(0xff8040), v3(0.12, 0, zt+0.88), 0.1)
	case fleAshland:
		for _, s := range []float64{-1, 1} {
			m.SetMat(b.SM)
			p0 := v3(-0.1, s*0.35, zt)
			p1 := v3(-0.1, s*0.22, zt+1.6+0.15*a)
			m.LoftF(FrameAlong(p0, p1, v3(1, 0, 0)), []float64{0, p1.Sub(p0).Len() * 0.7, p1.Sub(p0).Len()}, [][][2]float64{secOctC(0.3, 0.3, 0.06), secOctC(0.16, 0.16, 0.04), secOctC(0.01, 0.01, 0)}, b.Stone.Scale(0.85), true)
			b.spikes(m, p0.Add(v3(0.1, 0, 0.2)), p0.Add(v3(0.05, -s*0.05, 1.0)), v3(0, s, 0), 4, 0.25, false)
		}
		m.SetMat(MatFlat)
		eye := v3(-0.05, 0, zt+1.0+0.1*a)
		m.Glow(hexc(0xff5a1e), eye.Add(v3(0, -0.24, 0)), eye.Add(v3(0, 0, 0.13)), eye.Add(v3(0, 0.24, 0)), eye.Add(v3(0, 0, -0.13)))
		m.Glow(hexc(0xffc040), eye.Add(v3(0.01, -0.13, 0)), eye.Add(v3(0.01, 0, 0.07)), eye.Add(v3(0.01, 0.13, 0)), eye.Add(v3(0.01, 0, -0.07)))
		m.Face(hexc(0x080404), eye.Add(v3(0.02, -0.015, 0)), eye.Add(v3(0.02, 0, 0.11)), eye.Add(v3(0.02, 0.015, 0)), eye.Add(v3(0.02, 0, -0.11)))
	case fleGob:
		b.rocks(m, 0, 0, 0.8, 6, 7)
		m.SetMat(MatFlat)
		for i := 0; i < 5; i++ {
			ang := float64(i) * 1.26
			p := v3(math.Cos(ang)*0.12, math.Sin(ang)*0.12, zt+0.3)
			m.Glow(hexc(0xff6020), p.Add(v3(-0.08, 0, 0)), p.Add(v3(0.08, 0, 0)), p.Add(v3(0, 0, 0.5+0.1*float64(i%3))))
		}
		m.GlowDot(hexc(0xffb040), v3(0, 0, zt+0.4), 0.18)
		for _, s := range []float64{-1, 1} {
			b.tower(m, -hw*0.7, s*hw*0.7, 0.2, 1.2)
		}
	default:
		m.SetMat(MatCrystal)
		for i := 0; i < 6; i++ {
			ang := float64(i) * math.Pi / 3
			p := v3(math.Cos(ang)*0.42, math.Sin(ang)*0.42, zt)
			h := 0.7 + 0.25*float64(i%3) + 0.1*a
			m.LoftF(FrameAlong(p, p.Add(v3(math.Cos(ang)*0.12, math.Sin(ang)*0.12, h)), v3(1, 0, 0)), []float64{0, h * 0.8, h}, [][][2]float64{secOctC(0.14, 0.12, 0.04), secOctC(0.1, 0.09, 0.03), secOctC(0.01, 0.01, 0)}, hexc(0xb8e0ec), true)
		}
		m.SetMat(MatFlat)
		m.GlowDot(b.Glow, v3(0, 0, zt+0.4), 0.16)
		b.statue(m, hw*0.75, 0, 0.6)
	}
	if b.Age >= 1 {
		b.brazier(m, v3(hw*0.85, hw*0.85, 0.05), 0.07)
		b.brazier(m, v3(hw*0.85, -hw*0.85, 0.05), 0.07)
	}
	if b.Age >= 2 {
		b.banner(m, v3(-hw*0.85, hw*0.85, 0.05), 1.3, 1)
	}
	if !dlteOff {
		b.dlteAltar(m, hw)
	}
}

func (b *fleBS) stones(m *Mesh, hw float64) {
	n := 6
	for i := 0; i < n; i++ {
		ang := float64(i) * 2 * math.Pi / float64(n)
		x, y := math.Cos(ang)*hw*0.7, math.Sin(ang)*hw*0.7
		if b.Fac == fleGob {
			m.SetMat(MatBark)
			m.Rod(v3(x, y, 0.05), v3(x, y, 0.85), 0.03, 0.022, 5, b.Wood.Scale(0.75))
			b.skull(m, v3(x, y, 0.9), 0.05)
			continue
		}
		b.obelisk(m, x, y, 0.08, 1.0+0.1*float64(b.Age), true)
	}
	m.SetMat(MatFlat)
	m.Torus(v3(0, 0, 0.5), v3(0, 0, 1), hw*0.7, 0.012, 18, 3, b.Glow)
	m.cur.F[len(m.cur.F)-1].Glow = true
	b.brazier(m, v3(0, 0, 0.06), 0.1)
	if !dlteOff {
		b.dlteStones(m, hw)
	}
}

func (b *fleBS) wonder(m *Mesh, hw float64) {
	switch b.Fac {
	case fleIronvale:
		b.spirekeep(m, hw)
	case fleAshland:
		b.blackspire(m, hw)
	case fleGob:
		b.greyhold(m, hw)
	default:
		b.frostkeep(m, hw)
	}
}

func (b *fleBS) spirekeep(m *Mesh, hw float64) {
	black := hexc(0x26292b)
	m.SetMat(MatCut)
	fleRingZ(m, 0, 0, []float64{0.04, 0.12}, []float64{hw * 0.95, hw * 0.93}, 24, 0, b.Stone2.Scale(0.9), true)
	m.SetMat(MatRock)
	fleRingZ(m, 0, 0, []float64{0.12, 0.35, 0.42}, []float64{hw * 0.95, hw * 0.92, hw * 0.88}, 24, 0, b.Stone2.Scale(0.75), false)
	m.SetMat(MatCut)
	for i := 0; i < 3; i++ {
		r := 1.75 - float64(i)*0.18
		fleRingZ(m, 0, 0, []float64{0.12 + float64(i)*0.12, 0.24 + float64(i)*0.12}, []float64{r, r}, 8, 0, black.Scale(1.2), true)
	}
	z0, H := 0.45, 8.3
	m.SetMat(MatCut)
	fleRingZ(m, 0, 0, []float64{z0, z0 + H*0.5, z0 + H}, []float64{0.85, 0.7, 0.6}, 8, 0, black, false)
	for i := 0; i < 4; i++ {
		ang := float64(i)*math.Pi/2 + math.Pi/4
		ca, sa := math.Cos(ang), math.Sin(ang)
		var zs, rs []float64
		for j := 0; j <= 4; j++ {
			t := float64(j) / 4
			zs = append(zs, z0+H*t)
			rs = append(rs, 0.55-0.18*t)
		}
		for j := 1; j < len(zs); j++ {
			d0 := 0.78 - 0.16*float64(j-1)/4
			d1 := 0.78 - 0.16*float64(j)/4
			fleRingZ(m, ca*d0, sa*d0, []float64{zs[j-1], zs[j]}, []float64{rs[j-1], rs[j]}, 6, ang, black.Scale(1.05+0.03*float64(j%2)), false)
			_ = d1
		}
		m.SetMat(MatFlat)
		for _, zz := range []float64{0.25, 0.45, 0.68} {
			p := v3(ca*(1.3-0.35*zz), sa*(1.3-0.35*zz), z0+H*zz)
			m.Face(hexc(0x0a0a0c), p.Add(v3(-sa*0.05, ca*0.05, 0)), p.Add(v3(sa*0.05, -ca*0.05, 0)), p.Add(v3(sa*0.05, -ca*0.05, 0.3)), p.Add(v3(-sa*0.05, ca*0.05, 0.3)))
		}
		m.SetMat(MatCut)
		p0 := v3(ca*0.6, sa*0.6, z0+H-0.1)
		p1 := v3(ca*0.82, sa*0.82, z0+H+1.0)
		p2 := v3(ca*1.05, sa*1.05, z0+H+2.2)
		m.LoftF(FrameAlong(p0, p1, v3(ca, sa, 0)), []float64{0, p1.Sub(p0).Len()}, [][][2]float64{secOctC(0.6, 0.5, 0.1), secOctC(0.4, 0.34, 0.08)}, black.Scale(1.1), false)
		m.LoftF(FrameAlong(p1, p2, v3(ca, sa, 0)), []float64{0, p2.Sub(p1).Len()}, [][][2]float64{secOctC(0.4, 0.34, 0.08), secOctC(0.01, 0.01, 0)}, black.Scale(1.15), true)
	}
	m.SetMat(MatCut)
	fleRingZ(m, 0, 0, []float64{z0 + H - 0.05, z0 + H + 0.12}, []float64{0.7, 0.75}, 8, 0, black.Scale(1.2), true)
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xff7a30), v3(0, 0, z0+H+0.3), 0.12)
	m.SetMat(MatCut)
	for i := 0; i < 5; i++ {
		fleBox(m, 1.74+float64(i)*0.12, 0, 0.45-float64(i)*0.08, 0.06, 0.36, 0.04, black.Scale(1.25), black.Scale(1.35))
	}
	b.door(m, v3(1.22, 0, z0), 0, 0.5, 0.9)
	b.pit(m, -hw*0.55, hw*0.5, 0.45)
	b.furnace(m, hw*0.55, -hw*0.55, 0.35, 0.9)
	b.furnace(m, -hw*0.55, -hw*0.6, 0.3, 0.8)
	b.scaffold(m, hw*0.35, hw*0.35, hw*0.75, hw*0.7, 1.1, 2)
	if b.Age >= 1 {
		b.banner(m, v3(hw*0.75, -hw*0.15, 0.12), 1.6, 0)
		b.banner(m, v3(hw*0.15, hw*0.8, 0.12), 1.6, 1)
	}
	if !dlteOff {
		b.dlteSpirekeep(m, hw)
	}
}

func (b *fleBS) blackspire(m *Mesh, hw float64) {
	black := hexc(0x262122)
	m.SetMat(MatStone)
	for i := 0; i < 3; i++ {
		r := hw * (0.85 - 0.18*float64(i))
		z := 0.05 + float64(i)*0.9
		fleRingZ(m, 0, 0, []float64{z, z + 0.9}, []float64{r, r * 0.88}, 8, 0, black.Scale(1.1-0.04*float64(i)), true)
		for j := 0; j < 8; j++ {
			ang := float64(j)*math.Pi/4 + math.Pi/8
			ca, sa := math.Cos(ang), math.Sin(ang)
			p0 := v3(ca*r*0.95, sa*r*0.95, z)
			p1 := v3(ca*r*1.12, sa*r*1.12, z+1.2)
			m.LoftF(FrameAlong(p0, p1, v3(ca, sa, 0)), []float64{0, p1.Sub(p0).Len()}, [][][2]float64{secOctC(0.32, 0.26, 0.05), secOctC(0.01, 0.01, 0)}, black.Scale(1.15), true)
		}
	}
	z0, H := 2.75, 6.0
	fleRingZ(m, 0, 0, []float64{z0, z0 + H*0.4, z0 + H*0.75, z0 + H}, []float64{1.1, 0.85, 0.7, 0.55}, 6, 0, black, false)
	for j := 0; j < 6; j++ {
		ang := float64(j) * math.Pi / 3
		ca, sa := math.Cos(ang), math.Sin(ang)
		for k := 0; k < 3; k++ {
			z := z0 + float64(k)*H*0.3
			r := 1.1 - 0.17*float64(k)
			p0 := v3(ca*r, sa*r, z)
			p1 := v3(ca*(r+0.25), sa*(r+0.25), z+H*0.32)
			m.LoftF(FrameAlong(p0, p1, v3(ca, sa, 0)), []float64{0, p1.Sub(p0).Len()}, [][][2]float64{secOctC(0.2, 0.18, 0.04), secOctC(0.01, 0.01, 0)}, black.Scale(1.2), true)
		}
		m.SetMat(MatFlat)
		for _, t := range []float64{0.2, 0.55} {
			p := v3(ca*(1.12-0.45*t), sa*(1.12-0.45*t), z0+H*t)
			m.Glow(hexc(0xd04018), p, p.Add(v3(-sa*0.06, ca*0.06, 0.2)), p.Add(v3(0, 0, 0.32)), p.Add(v3(sa*0.06, -ca*0.06, 0.2)))
		}
		m.SetMat(MatStone)
	}
	zt := z0 + H
	for _, s := range []float64{-1, 1} {
		p0 := v3(0, s*0.25, zt-0.1)
		p1 := v3(0.05, s*0.55, zt+1.6)
		p2 := v3(0.15, s*0.45, zt+2.6)
		m.LoftF(FrameAlong(p0, p1, v3(1, 0, 0)), []float64{0, p1.Sub(p0).Len()}, [][][2]float64{secOctC(0.5, 0.4, 0.08), secOctC(0.28, 0.24, 0.05)}, black.Scale(1.05), false)
		m.LoftF(FrameAlong(p1, p2, v3(1, 0, 0)), []float64{0, p2.Sub(p1).Len()}, [][][2]float64{secOctC(0.28, 0.24, 0.05), secOctC(0.01, 0.01, 0)}, black.Scale(1.1), true)
	}
	m.SetMat(MatFlat)
	eye := v3(0.1, 0, zt+1.35)
	m.Glow(hexc(0xff4a10), eye.Add(v3(0, -0.42, 0)), eye.Add(v3(0, 0, 0.26)), eye.Add(v3(0, 0.42, 0)), eye.Add(v3(0, 0, -0.26)))
	m.Glow(hexc(0xffb030), eye.Add(v3(0.03, -0.24, 0)), eye.Add(v3(0.03, 0, 0.14)), eye.Add(v3(0.03, 0.24, 0)), eye.Add(v3(0.03, 0, -0.14)))
	m.Face(hexc(0x050202), eye.Add(v3(0.06, -0.025, 0)), eye.Add(v3(0.06, 0, 0.22)), eye.Add(v3(0.06, 0.025, 0)), eye.Add(v3(0.06, 0, -0.22)))
	m.GlowDot(hexc(0xff6020), eye, 0.3)
	b.door(m, v3(hw*0.85*0.94, 0, 0.05), 0, 0.7, 0.85)
	if b.Age >= 1 {
		b.banner(m, v3(hw*0.92, hw*0.5, 0.05), 1.5, 0)
		b.banner(m, v3(hw*0.92, -hw*0.5, 0.05), 1.5, 0)
	}
	if b.Age >= 2 {
		b.brazier(m, v3(hw*0.95, 0.6, 0.05), 0.09)
		b.brazier(m, v3(hw*0.95, -0.6, 0.05), 0.09)
	}
	if !dlteOff {
		b.dlteBlackspire(m, hw)
	}
}

func (b *fleBS) greyhold(m *Mesh, hw float64) {
	m.SetMat(MatRock)
	fleCrag(m, -hw*0.25, 0, []float64{0.05, 1.2, 2.6, 4.0, 5.2}, []float64{hw * 0.8, hw * 0.7, hw * 0.52, hw * 0.3, hw * 0.1}, 13, 11, b.Stone)
	for i := 0; i < 7; i++ {
		ang := float64(i)*0.9 + 0.4
		fleRock(m, v3(-hw*0.25+math.Cos(ang)*hw*0.6, math.Sin(ang)*hw*0.62, 0.6+0.3*float64(i%3)), 0.6+0.15*float64(i%3), b.Stone2, i)
	}
	m.SetMat(MatCut)
	fleBlk(m, hw*0.38, 0, 0.05, 2.6, 0.5, 2.6, 0.4, 2.2, b.Stone.Scale(1.05), b.Stone2)
	m.SetMat(MatFlat)
	gx := hw*0.38 + 0.255
	m.Face(hexc(0x070505), v3(gx, -0.65, 0.06), v3(gx, 0.65, 0.06), v3(gx-0.02, 0.65, 1.3), v3(gx-0.03, 0.35, 1.8), v3(gx-0.03, -0.35, 1.8), v3(gx-0.02, -0.65, 1.3))
	m.SetMat(MatMetal)
	for i := 0; i < 7; i++ {
		y := -0.54 + float64(i)*0.18
		m.Rod(v3(gx+0.02, y, 0.06), v3(gx+0.02, y, 1.45+0.3*(1-math.Abs(y)/0.6)), 0.018, 0.018, 4, b.Iron)
	}
	for _, z := range []float64{0.5, 1.1} {
		m.Rod(v3(gx+0.03, -0.62, z), v3(gx+0.03, 0.62, z), 0.02, 0.02, 4, b.Iron)
	}
	b.skull(m, v3(gx+0.05, 0, 2.05), 0.16)
	for _, s := range []float64{-1, 1} {
		b.tower(m, hw*0.55, s*hw*0.72, 0.32, 2.3)
	}
	b.bridge(m, v3(hw*0.55, -hw*0.72+0.35, 1.9), v3(hw*0.55, hw*0.72-0.35, 1.9))
	b.walkway(m, hw*0.1, hw*0.55, hw*0.4, hw*0.9, 1.0)
	b.walkway(m, hw*0.1, -hw*0.9, hw*0.4, -hw*0.55, 1.3)
	for _, y := range []float64{-1.0, 1.0} {
		m.SetMat(MatBark)
		m.Rod(v3(hw*0.9, y, 0.05), v3(hw*0.9, y, 1.2), 0.035, 0.025, 5, b.Wood.Scale(0.8))
		b.skull(m, v3(hw*0.9, y, 1.27), 0.07)
	}
	if b.Age >= 1 {
		b.banner(m, v3(hw*0.8, hw*0.35, 0.05), 1.8, 0)
		b.banner(m, v3(hw*0.8, -hw*0.35, 0.05), 1.8, 0)
	}
}

func (b *fleBS) frostkeep(m *Mesh, hw float64) {
	m.SetMat(MatRock)
	fleCrag(m, -hw*0.1, 0, []float64{0.05, 0.9, 1.38}, []float64{hw * 0.92, hw * 0.78, hw * 0.66}, 14, 4, b.Stone2.Scale(0.85))
	for i := 0; i < 6; i++ {
		ang := float64(i)*1.05 + 0.3
		if !dlteOff && math.Cos(ang)+math.Sin(ang) < -0.6 {
			continue
		}
		fleRock(m, v3(-hw*0.1+math.Cos(ang)*hw*0.8, math.Sin(ang)*hw*0.8, 0.4), 0.5+0.1*float64(i%3), b.Stone2, i+2)
	}
	z := 1.4
	w := hw * 0.6
	m.SetMat(b.SM)
	for _, e := range [][4]float64{{0, w, 2 * w, 0.16}, {0, -w, 2 * w, 0.16}, {-w, 0, 0.16, 2 * w}, {w, 0, 0.16, 2 * w}} {
		fleBlk(m, e[0]-hw*0.1, e[1], z, z+0.7, e[2], e[3], e[2], e[3], b.Stone, b.Stone2)
	}
	for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
		b.noJoints = q[0] < 0 && q[1] < 0
		b.towerAt(m, q[0]*w-hw*0.1, q[1]*w, z, 0.32, 1.5)
		b.noJoints = false
	}
	b.hallAt(m, -hw*0.15, 0, z, 1.4, 1.6, 1.2)
	b.towerAt(m, -hw*0.3, 0, z, 0.42, 4.2)
	b.towerAt(m, hw*0.05, w*0.55, z, 0.26, 2.6)
	m.SetMat(MatCut)
	for i := 0; i < 6; i++ {
		fleBox(m, hw*0.55+float64(i)*0.18, 0, 1.25-float64(i)*0.22, 0.09, 0.4, 0.05, b.Stone2.Scale(1.1), b.Stone2.Scale(1.2))
	}
	b.door(m, v3(w-hw*0.1+0.08, 0, z), 0, 0.5, 0.6)
	if b.Age >= 1 {
		b.banner(m, v3(hw*0.85, hw*0.5, 0.05), 1.6, 0)
		b.banner(m, v3(hw*0.85, -hw*0.5, 0.05), 1.6, 0)
	}
	if b.Age >= 2 {
		b.statue(m, hw*0.9, hw*0.15, 0.9)
		b.statue(m, hw*0.9, -hw*0.15, 0.9)
	}
}

func (b *fleBS) towerAt(m *Mesh, x, y, z, r, h float64) {
	n0 := len(m.cur.F)
	b.tower(m, x, y, r, h)
	for i := n0; i < len(m.cur.F); i++ {
		for j := range m.cur.F[i].P {
			m.cur.F[i].P[j].Z += z - 0.05
		}
	}
}

func (b *fleBS) hallAt(m *Mesh, x, y, z, w, d, h float64) {
	n0 := len(m.cur.F)
	b.hall(m, x, y, w, d, h, fleHO{Door: true, Win: true, Buttress: true, Lit: true})
	for i := n0; i < len(m.cur.F); i++ {
		for j := range m.cur.F[i].P {
			m.cur.F[i].P[j].Z += z - 0.04
		}
	}
}

func (b *fleBS) crack(m *Mesh, x, h float64) {
	m.SetMat(MatFlat)
	m.Face(hexc(0x0a0806), v3(x, -0.13, 0.065), v3(x, 0.13, 0.065), v3(-0.6, 0.06, 0.065), v3(-0.6, -0.06, 0.065))
	m.SetMat(MatRock)
	for _, s := range []float64{-1, 1} {
		m.Face(b.Stone.Scale(0.6), v3(x, s*0.13, 0.06), v3(-0.6, s*0.06, 0.06), v3(-0.6, s*0.2, h*0.5), v3(x-0.2, s*0.3, h*0.4))
	}
}
