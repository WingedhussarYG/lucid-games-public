package main

import (
	"math"
)

func (s *DtSurf) Frame(t float64) Frame {
	f, _ := s.at(t)
	return f
}

func dtBand(m *Mesh, s *DtSurf, t, w, off, th float64, na int, col RGB) {
	dtShell(m, s, t-w/2, t+w/2, 0, 2*math.Pi, 1, na, off, th, 0, col, col)
}

func dtStuds(m *Mesh, s *DtSurf, t, a0, a1 float64, n int, off, r float64, col RGB) {
	if s == nil {
		return
	}
	for i := 0; i < n; i++ {
		a := a0 + (a1-a0)*(float64(i)+0.5)/float64(n)
		m.Stud(s.P(t, a, off), s.N(t, a), r, r*0.7, col)
	}
}

func dtBPalStone(c *SFBCtx, roof RGB) DtBP {
	return DtBP{Wall: hexc(0xa8a394), WallD: hexc(0x77736a), WallL: hexc(0xc9c4b4), Frame: hexc(0x4a3424), Roof: roof, RoofD: roof.Scale(0.72), Trim: hexc(0xd8b25a), Metal: hexc(0x5a5d66), Dark: hexc(0x1c2230), Glass: hexc(0x1c2230), Glow: hexc(0xffcf7a), Team: c.PC, Warn: hexc(0xe8b820), WallMat: MatCut, RoofMat: MatSlate, Age: c.Age}
}

func dtBFace(cx, cy, w, d, z0 float64, dir int) (Frame, float64) {
	nx, ny := []float64{1, 0, -1, 0}[dir&3], []float64{0, 1, 0, -1}[dir&3]
	l := d
	if dir&1 == 1 {
		l = w
	}
	return Frame{V3{cx + nx*w/2, cy + ny*d/2, z0}, V3{-ny, nx, 0}, V3{nx, ny, 0}, V3{0, 0, 1}}, l
}

func dtBBox(m *Mesh, f Frame, x0, x1, y0, y1, z0, z1, bv float64, col RGB) {
	if bv <= 0 {
		P := f.P
		m.Face(col, P(x0, y1, z0), P(x1, y1, z0), P(x1, y1, z1), P(x0, y1, z1))
		m.Face(col, P(x1, y0, z0), P(x0, y0, z0), P(x0, y0, z1), P(x1, y0, z1))
		m.Face(col, P(x0, y0, z0), P(x0, y1, z0), P(x0, y1, z1), P(x0, y0, z1))
		m.Face(col, P(x1, y1, z0), P(x1, y0, z0), P(x1, y0, z1), P(x1, y1, z1))
		m.Face(col.Scale(1.12), P(x0, y0, z1), P(x0, y1, z1), P(x1, y1, z1), P(x1, y0, z1))
		return
	}
	m.BevelBox(f.At((x0+x1)/2, (y0+y1)/2, (z0+z1)/2), math.Abs(x1-x0)/2, math.Abs(y1-y0)/2, math.Abs(z1-z0)/2, bv, col, col.Scale(1.12))
}

func dtBCourses(m *Mesh, P DtBP, cx, cy, w, d, z0, z1, ch float64) {
	old := m.SetMat(MatFlat)
	col := P.WallD.Scale(0.82)
	if ch == 0 {
		ch = 0.09
	}
	stp, y := ch*2, 0.004
	for dir := 0; dir < 2; dir++ {
		f, l := dtBFace(cx, cy, w, d, 0, dir)
		row := 0
		for z := z0 + ch; z < z1-0.015; z += ch {
			m.Face(col, f.P(-l/2, y, z-0.004), f.P(l/2, y, z-0.004), f.P(l/2, y, z+0.004), f.P(-l/2, y, z+0.004))
			off := ternF(row%2 == 0, stp*0.5, 0)
			for u := -l/2 + off + stp*0.5; u < l/2-0.04; u += stp {
				m.Face(col, f.P(u-0.0035, y, z-ch+0.004), f.P(u+0.0035, y, z-ch+0.004), f.P(u+0.0035, y, z-0.004), f.P(u-0.0035, y, z-0.004))
			}
			row++
		}
	}
	m.SetMat(old)
}

func dtBPipe(m *Mesh, P DtBP, pts []V3, r float64, col RGB) {
	old := m.SetMat(MatMetal)
	for i := 0; i+1 < len(pts); i++ {
		m.Tube(pts[i], pts[i+1], r, 8, col)
		d := pts[i+1].Sub(pts[i]).Norm()
		m.Tube(pts[i].Add(d.Mul(-r*0.3)), pts[i].Add(d.Mul(r*0.7)), r*1.35, 8, P.Metal)
		if i+2 == len(pts) {
			m.Tube(pts[i+1].Add(d.Mul(-r*0.7)), pts[i+1].Add(d.Mul(r*0.3)), r*1.35, 8, P.Metal)
		}
	}
	m.SetMat(old)
}

func dtBTank(m *Mesh, P DtBP, x, y, z, r, h float64, col RGB) {
	old := m.SetMat(MatPaint)
	m.Lathe(x, y, z, h, [][2]float64{{0, r * 1.06}, {0.05, r * 1.06}, {0.06, r}, {0.86, r}, {0.94, r * 0.82}, {1, r * 0.4}}, 14, col, true)
	m.SetMat(MatMetal)
	for _, zz := range []float64{0.28, 0.62} {
		m.Lathe(x, y, z+h*zz, 0.03, [][2]float64{{0, r * 1.03}, {1, r * 1.03}}, 14, P.Metal, false)
	}
	m.Tube(V3{x, y, z + h}, V3{x, y, z + h + r*0.3}, r*0.14, 6, P.Metal)
	m.Torus(V3{x, y, z + h + r*0.3}, V3{0, 0, 1}, r*0.22, r*0.04, 8, 4, P.Warn)
	m.SetMat(old)
}

func dtBBarrel(m *Mesh, P DtBP, x, y, z, r, h float64, col RGB) {
	old := m.SetMat(MatPlank)
	m.Lathe(x, y, z, h, [][2]float64{{0, r * 0.86}, {0.25, r}, {0.75, r}, {1, r * 0.86}}, 10, col, true)
	m.SetMat(MatMetal)
	for _, zz := range []float64{0.2, 0.8} {
		m.Lathe(x, y, z+h*zz-0.008, 0.016, [][2]float64{{0, r * 1.0}, {1, r * 1.0}}, 10, P.Metal, false)
	}
	m.SetMat(old)
}

func dtBCrate(m *Mesh, P DtBP, x, y, z, s, yaw float64, col RGB) {
	old := m.SetMat(MatPlank)
	f := WorldFrame().At(x, y, z+s/2).Yaw(yaw)
	m.BevelBox(f, s/2, s/2, s/2, s*0.04, col, col.Scale(1.15))
	m.SetMat(MatMetal)
	for _, k := range []float64{-1, 1} {
		m.BevelBox(f.At(0, 0, k*s*0.36), s/2+0.004, s/2+0.004, s*0.05, 0, P.Metal, P.Metal)
	}
	m.SetMat(old)
}

func dtBFence(m *Mesh, P DtBP, a, b V3, h float64) {
	old := m.SetMat(MatPlank)
	n := max(1, int(b.Sub(a).Len()/0.2))
	for i := 0; i <= n; i++ {
		p := lerp3(a, b, float64(i)/float64(n))
		m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z+h/2), 0.014, 0.014, h/2, 0.004, P.Frame.Scale(1.4), P.Frame.Scale(1.7))
	}
	for _, k := range []float64{0.4, 0.8} {
		fr := FrameAlong(a.Add(V3{0, 0, h * k}), b.Add(V3{0, 0, h * k}), V3{0, 0, 1})
		l := b.Sub(a).Len()
		m.BevelBox(fr.At(l/2, 0, 0), l/2, 0.008, 0.016, 0, P.Frame.Scale(1.3), P.Frame.Scale(1.5))
	}
	m.SetMat(old)
}

func dtBCart(m *Mesh, P DtBP, x, y, z, s, yaw float64) {
	old := m.SetMat(MatPlank)
	f := WorldFrame().At(x, y, z).Yaw(yaw)
	wood := P.Frame.Scale(1.6)
	m.BevelBox(f.At(0, 0, s*0.42), s*0.5, s*0.3, s*0.04, 0.006, wood, wood.Scale(1.15))
	for _, k := range []float64{-1, 1} {
		m.BevelBox(f.At(0, k*s*0.3, s*0.56), s*0.5, s*0.02, s*0.12, 0, wood.Scale(0.9), wood)
		m.Wheel(f, f.P(0, k*s*0.36, s*0.28), s*0.28, s*0.05, 10, wood.Scale(0.7), P.Metal)
		m.Tube(f.P(s*0.5, k*s*0.2, s*0.42), f.P(s*1.05, k*s*0.2, s*0.2), s*0.025, 4, wood)
	}
	m.SetMat(MatCloth)
	m.BevelBox(f.At(-s*0.1, 0, s*0.58), s*0.3, s*0.24, s*0.12, s*0.06, hexc(0xb8a070), hexc(0xc8b080))
	m.SetMat(old)
}

func dtOr(v, d float64) float64 {
	if v == 0 {
		return d
	}
	return v
}

func dtHas(c RGB) bool {
	return c != (RGB{})
}

func dtUp(a, b V3) V3 {
	d := b.Sub(a).Norm()
	if math.Abs(d.X) > 0.85 {
		return V3{0, 0, 1}
	}
	return V3{1, 0, 0}
}

func dtHuman(m *Mesh, r HDRig, o DtFig) *DtBody {
	m.ZBuf = true
	b := &DtBody{Rig: r, S: r.H, fig: o, n: 14}
	if o.N > 0 {
		b.n = o.N
	}
	b.fig.Bulk = dtOr(o.Bulk, 1)
	b.fig.ArmScale, b.fig.LegScale = dtOr(o.ArmScale, 1), dtOr(o.LegScale, 1)
	b.fig.NeckScale, b.fig.HeadScale = dtOr(o.NeckScale, 1), dtOr(o.HeadScale, 1)
	old := m.M
	if !o.NoLegs {
		m.dtBegin(1, DtOrganic)
		for i := 0; i < 2; i++ {
			dtLeg(m, b, i)
		}
	}
	m.dtBegin(2, DtOrganic)
	dtTorso(m, b)
	dtNeck(m, b)
	if !o.NoArms {
		m.dtBegin(3, DtOrganic)
		for i := 0; i < 2; i++ {
			dtArm(m, b, i)
		}
	}
	b.HeadR = 0.076 * b.S * b.fig.HeadScale
	b.HeadF = WorldFrame().At(r.Head.X, r.Head.Y, r.Head.Z+(b.HeadR-0.066*b.S)*0.9)
	if !o.NoHead {
		hd := o.Head
		if !dtHas(hd.Skin) {
			hd.Skin = o.Skin
		}
		b.Head = dtHeadAt(m, b.HeadF, b.HeadR, hd)
	}
	m.SetMat(old)
	m.dtBegin(2, DtArmor)
	m.SetMat(MatMetal)
	return b
}

func dtTorso(m *Mesh, b *DtBody) {
	r, t, o := b.Rig, b.S, b.fig
	bk := o.Bulk
	stp := math.Abs(r.ShL.Y-r.ShR.Y) / 2
	hw := math.Abs(r.HipL.Y-r.HipR.Y)/2 + 0.05*t
	lean := r.Neck.X - r.Pelvis.X
	p0 := r.Pelvis.Add(V3{0, 0, -0.07 * t})
	p1 := lerp3(r.Pelvis, r.Chest, 0.55).Add(V3{lean * 0.2, 0, 0})
	p2 := r.Chest.Add(V3{0, 0, 0.06 * t})
	p3 := r.Neck.Add(V3{0, 0, 0.005 * t})
	mb := 0.55 + 0.45*bk
	col, mat := o.Skin, MatSkin
	if dtHas(o.Shirt) {
		col, mat = o.Shirt, MatCloth
		mb *= 1.04
	}
	ks := []DtK{{T: 0, W: hw * 0.5, F: 0.045 * t * mb, B: 0.05 * t * mb}, {T: 0.14, W: hw, F: 0.074 * t * mb, B: 0.088 * t * mb, Sq: 0.15}, {T: 0.36, W: (hw*0.45 + stp*0.36) * (1 + 0.25*o.Belly), F: (0.068 + 0.07*o.Belly) * t * mb, B: 0.064 * t * mb, Sq: 0.1}, {T: 0.62, W: stp * 0.84, F: 0.096 * t * mb, B: 0.086 * t * mb, Sq: 0.28}, {T: 0.8, W: stp * 0.9, F: 0.084 * t * mb, B: 0.082 * t * mb, Sq: 0.3}, {T: 0.91, W: stp * 0.52, F: 0.052 * t * mb, B: 0.06 * t * mb, Sq: 0.1}, {T: 1, W: 0.042 * t * b.fig.NeckScale, F: 0.04 * t, B: 0.042 * t}}
	m.SetMat(mat)
	b.Torso = dtLoft(m, []V3{p0, p1, p2, p3}, V3{1, 0, 0}, ks, b.n+2, 13, col)
	if !dtHas(o.Shirt) && bk >= 1.15 {
		for _, d := range []float64{-1, 1} {
			a := DtFront + d*0.5
			c := b.Torso.P(0.66, a, -0.012*t)
			f := FrameAlong(c, c.Add(b.Torso.N(0.66, a)), V3{0, 0, 1})
			dtBlob(m, f, 0.022*t*bk, 0.05*t, 0.04*t, 8, col)
		}
	}
	if dtHas(o.Belt) {
		m.SetMat(MatCloth)
		dtBand(m, b.Torso, 0.27, 0.07, 0.003*t, 0.006*t, b.n+2, o.Belt)
		c := b.Torso.P(0.27, DtFront, 0.009*t)
		m.SetMat(MatMetal)
		m.BevelBox(FrameAlong(c, c.Add(b.Torso.N(0.27, DtFront)), V3{0, 0, 1}), 0.004*t, 0.016*t, 0.015*t, 0.003*t, hexc(0xb89a50), hexc(0xd8ba68))
	}
}

func dtNeck(m *Mesh, b *DtBody) {
	r, t := b.Rig, b.S
	ns := b.fig.NeckScale * (0.75 + 0.25*b.fig.Bulk)
	m.SetMat(MatSkin)
	a := r.Neck.Add(V3{0, 0, -0.015 * t})
	c := r.Head.Add(V3{-0.008 * t, 0, -0.035 * t})
	b.Neck = dtLoft(m, []V3{a, c}, V3{1, 0, 0}, []DtK{{T: 0, W: 0.046 * t * ns, F: 0.042 * t * ns, B: 0.046 * t * ns}, {T: 0.5, W: 0.036 * t * ns, F: 0.036 * t * ns, B: 0.038 * t * ns}, {T: 1, W: 0.036 * t * ns, F: 0.034 * t * ns, B: 0.04 * t * ns}}, 10, 4, b.fig.Skin)
}

func dtArm(m *Mesh, b *DtBody, i int) {
	r, t, o := b.Rig, b.S, b.fig
	sh, el, hd := r.ShR, r.ElR, r.HandR
	side := -1.0
	if i == 1 {
		sh, el, hd, side = r.ShL, r.ElL, r.HandL, 1
	}
	k := t * (0.6 + 0.4*o.Bulk) * o.ArmScale
	uc, um := o.Skin, MatSkin
	lc, lm := o.Skin, MatSkin
	ku, kl := k, k
	if dtHas(o.Shirt) && o.Sleeve >= 0.5 {
		uc, um, ku = o.Shirt, MatCloth, k*1.08
	}
	if dtHas(o.Shirt) && o.Sleeve >= 1 {
		lc, lm, kl = o.Shirt, MatCloth, k*1.08
	}
	n := b.n - 2
	in := V3{0, -side, 0}
	sh0 := sh.Add(V3{0, 0, 0.034 * t}).Add(in.Mul(0.026 * t))
	lu0, lu, ll := sh0.Sub(sh).Len(), el.Sub(sh).Len(), hd.Sub(el).Len()
	tot := math.Max(lu0+lu+ll, 1e-6)
	tS, tE := lu0/tot, (lu0+lu)/tot
	U := func(u float64) float64 {
		return tS + u*(tE-tS)
	}
	L := func(v float64) float64 {
		return tE + v*(1-tE)
	}
	ks := []DtK{{T: 0, W: 0.03 * ku, F: 0.03 * ku, B: 0.032 * ku}, {T: U(0), W: 0.05 * ku, F: 0.049 * ku, B: 0.048 * ku}, {T: U(0.2), W: 0.055 * ku, F: 0.053 * ku, B: 0.05 * ku}, {T: U(0.48), W: 0.043 * ku, F: 0.05 * ku, B: 0.045 * ku}, {T: U(0.82), W: 0.037 * ku, F: 0.038 * ku, B: 0.039 * ku}, {T: tE, W: 0.036 * (ku + kl) / 2, F: 0.035 * (ku + kl) / 2, B: 0.04 * (ku + kl) / 2}, {T: L(0.25), W: 0.043 * kl, F: 0.04 * kl, B: 0.041 * kl}, {T: L(0.7), W: 0.031 * kl, F: 0.029 * kl, B: 0.029 * kl}, {T: 1, W: 0.027 * kl, F: 0.022 * kl, B: 0.022 * kl}}
	path := []V3{sh0, sh, lerp3(sh, el, 0.8), el, lerp3(el, hd, 0.2), hd}
	dtLoftCut(m, path, dtUp(sh, el), ks, n, 21, tE, uc, um, lc, lm)
	b.ArmU[i] = dtLoft(nil, []V3{sh, el}, dtUp(sh, el), []DtK{{T: 0, W: 0.04 * ku, F: 0.042 * ku, B: 0.042 * ku}, {T: 0.18, W: 0.053 * ku, F: 0.052 * ku, B: 0.05 * ku}, {T: 0.5, W: 0.042 * ku, F: 0.05 * ku, B: 0.044 * ku}, {T: 0.82, W: 0.036 * ku, F: 0.038 * ku, B: 0.038 * ku}, {T: 1, W: 0.034 * ku, F: 0.034 * ku, B: 0.036 * ku}}, n, 8, uc)
	if um == MatCloth && o.Sleeve < 1 {
		m.SetMat(um)
		dtBand(m, b.ArmU[i], 0.93, 0.08, 0.002*t, 0.004*t, n, uc.Scale(0.8))
	}
	b.ArmL[i] = dtLoft(nil, []V3{el, hd}, dtUp(el, hd), []DtK{{T: 0, W: 0.034 * kl, F: 0.035 * kl, B: 0.036 * kl}, {T: 0.25, W: 0.042 * kl, F: 0.04 * kl, B: 0.04 * kl}, {T: 0.7, W: 0.031 * kl, F: 0.029 * kl, B: 0.029 * kl}, {T: 1, W: 0.027 * kl, F: 0.022 * kl, B: 0.022 * kl}}, n, 7, lc)
	m.SetMat(lm)
	if lm == MatCloth {
		dtBand(m, b.ArmL[i], 0.93, 0.08, 0.002*t, 0.004*t, n, lc.Scale(0.8))
	}
	x := hd.Sub(el).Norm()
	z := V3{0, side, 0}
	z = z.Sub(x.Mul(z.Dot(x)))
	if z.Len() < 1e-6 {
		z = V3{0, 0, 1}
	}
	z = z.Norm()
	hf := Frame{hd, x, z.Cross(x).Norm(), z}
	b.HandF[i] = hf
	b.Grip[i] = hf.P(0.035*t, 0, -0.018*t)
	if !o.NoHands {
		hc := o.Skin
		m.SetMat(MatSkin)
		if dtHas(o.Gloves) {
			hc = o.Gloves
			m.SetMat(MatCloth)
		}
		dtHand(m, hf, 1.2*t*(0.8+0.2*o.Bulk)*o.ArmScale, -side, o.Hands[i], hc, o.Claws)
	}
}

func dtLoftCut(m *Mesh, path []V3, up V3, ks []DtK, n, rings int, cut float64, c0 RGB, m0 Mat, c1 RGB, m1 Mat) {
	if len(path) > 2 {
		path = Spline(path, 6)
	}
	ts := make([]float64, rings)
	for i := range ts {
		ts[i] = float64(i) / float64(rings-1)
	}
	pts := dtResample(path, ts)
	fr, _ := dtFrames(pts, up)
	ring := func(i int) []V3 {
		k := dtKeyAt(ks, ts[i])
		out := make([]V3, n)
		for j := 0; j < n; j++ {
			y, z, _, _ := dtSecPt(k, float64(j)/float64(n)*2*math.Pi)
			out[j] = fr[i].P(0, y, z)
		}
		return out
	}
	old := m.M
	prev := ring(0)
	m.SetMat(m0)
	m.Face(c0, prev...)
	for i := 1; i < rings; i++ {
		cur := ring(i)
		col := c0
		m.SetMat(m0)
		if (ts[i-1]+ts[i])/2 > cut {
			col = c1
			m.SetMat(m1)
		}
		for j := 0; j < n; j++ {
			q := (j + 1) % n
			m.Face(col, prev[j], prev[q], cur[q], cur[j])
		}
		prev = cur
	}
	m.Face(c1, prev...)
	m.SetMat(old)
}

func dtHand(m *Mesh, f Frame, s, thumb float64, pose int, col RGB, claws float64) {
	c1, c2 := 1.25, 1.4
	switch pose {
	case 1:
		c1, c2 = 0.25, 0.3
	case 2:
		c1, c2 = 1.5, 1.6
	}
	dtLoft(m, []V3{f.P(-0.004*s, 0, 0), f.P(0.046*s, 0, 0)}, f.Z, []DtK{{T: 0, W: 0.02 * s, F: 0.011 * s, B: 0.011 * s, Sq: 0.3}, {T: 0.6, W: 0.03 * s, F: 0.012 * s, B: 0.012 * s, Sq: 0.4}, {T: 1, W: 0.03 * s, F: 0.01 * s, B: 0.01 * s, Sq: 0.5}}, 8, 4, col)
	seg := func(a V3, dir V3, l, r0, r1 float64) V3 {
		e := a.Add(dir.Mul(l))
		dtLoft(m, []V3{a, e}, f.Z, []DtK{{T: 0, W: r0, F: r0, B: r0, Sq: 0.3}, {T: 1, W: r1, F: r1, B: r1, Sq: 0.3}}, 5, 2, col)
		return e
	}
	dirAt := func(a float64) V3 {
		return f.X.Mul(math.Cos(a)).Add(f.Z.Mul(-math.Sin(a)))
	}
	for j := 0; j < 4; j++ {
		y := (float64(j) - 1.5) * 0.0145 * s * -thumb
		l := []float64{0.03, 0.034, 0.031, 0.024}[j] * s
		a := f.P(0.045*s, y, 0)
		e := seg(a, dirAt(c1), l, 0.0068*s, 0.006*s)
		e2 := seg(e, dirAt(c1+c2), l*0.85, 0.006*s, 0.0045*s)
		if claws > 0 {
			dtTaper(m, e2, e2.Add(dirAt(c1+c2+0.3).Mul(0.02*s*claws)), V3{}, 0.004*s, 0.0006*s, 4, hexc(0x2a2620))
		}
	}
	ta := f.P(0.012*s, thumb*0.02*s, -0.004*s)
	td := f.X.Mul(0.6).Add(f.Y.Mul(thumb * 0.6)).Add(f.Z.Mul(-0.35 - 0.25*float64(1-pose%2))).Norm()
	te := seg(ta, td, 0.026*s, 0.0085*s, 0.007*s)
	td2 := f.X.Mul(0.8).Add(f.Y.Mul(-thumb * 0.2)).Add(f.Z.Mul(-0.7)).Norm()
	seg(te, td2, 0.022*s, 0.007*s, 0.005*s)
}

func dtLeg(m *Mesh, b *DtBody, i int) {
	r, t, o := b.Rig, b.S, b.fig
	hp, kn, an := r.HipR, r.KneeR, r.AnkR
	if i == 1 {
		hp, kn, an = r.HipL, r.KneeL, r.AnkL
	}
	k := t * (0.62 + 0.38*o.Bulk) * o.LegScale
	col, mat := o.Skin, MatSkin
	if dtHas(o.Pants) {
		col, mat, k = o.Pants, MatCloth, k*1.06
	}
	n := b.n
	m.SetMat(mat)
	top := hp.Add(V3{0, 0, 0.03 * t})
	b.Thigh[i] = dtLoft(m, []V3{top, kn}, dtUp(top, kn), []DtK{{T: 0, W: 0.062 * k, F: 0.066 * k, B: 0.072 * k}, {T: 0.3, W: 0.066 * k, F: 0.07 * k, B: 0.064 * k}, {T: 0.8, W: 0.047 * k, F: 0.049 * k, B: 0.045 * k}, {T: 1, W: 0.043 * k, F: 0.047 * k, B: 0.04 * k}}, n, 9, col)
	ith, ks := col, k
	boot := dtHas(o.Boots)
	b.Shin[i] = dtLoft(m, []V3{kn, an}, dtUp(kn, an), []DtK{{T: 0, W: 0.043 * ks, F: 0.046 * ks, B: 0.04 * ks}, {T: 0.1, W: 0.044 * ks, F: 0.047 * ks, B: 0.044 * ks}, {T: 0.32, W: 0.047 * ks, F: 0.039 * ks, B: 0.06 * ks}, {T: 0.75, W: 0.032 * ks, F: 0.031 * ks, B: 0.036 * ks}, {T: 1, W: 0.03 * ks, F: 0.032 * ks, B: 0.032 * ks}}, n, 8, ith)
	fc := o.Skin
	if boot {
		m.SetMat(MatCloth)
		dtShell(m, b.Shin[i], 0.38, 1.02, 0, 2*math.Pi, 4, n, 0.004*t, 0.004*t, 0, o.Boots, o.Boots)
		dtBand(m, b.Shin[i], 0.4, 0.09, 0.006*t, 0.006*t, n, o.Boots.Scale(0.78))
		fc = o.Boots
	} else {
		m.SetMat(MatSkin)
	}
	b.Foot[i] = dtFoot(m, an, 1.15*t*(0.8+0.2*o.Bulk)*o.LegScale, fc, boot, ternF(boot, 0, o.Claws))
}

func dtFoot(m *Mesh, an V3, s float64, col RGB, sole bool, claws float64) *DtSurf {
	z := math.Max(0.024*s, an.Z-0.03*s)
	heel := V3{an.X - 0.035*s, an.Y, z}
	toe := V3{an.X + 0.105*s, an.Y, 0.018 * s}
	sf := dtLoft(m, []V3{heel, toe}, V3{0, 0, 1}, []DtK{{T: 0, W: 0.02 * s, F: 0.018 * s, B: z - 0.002*s}, {T: 0.18, W: 0.03 * s, F: 0.04 * s, B: z - 0.002*s, Sq: 0.2}, {T: 0.45, W: 0.033 * s, F: 0.03 * s, B: 0.02 * s, Sq: 0.25}, {T: 0.8, W: 0.036 * s, F: 0.017 * s, B: 0.016 * s, Sq: 0.3}, {T: 1, W: 0.026 * s, F: 0.01 * s, B: 0.014 * s, Sq: 0.3}}, 10, 7, col)
	if sole {
		f := WorldFrame().At(an.X+0.033*s, an.Y, 0.005*s)
		m.BevelBox(f, 0.072*s, 0.034*s, 0.005*s, 0.003*s, col.Scale(0.45), col.Scale(0.5))
	}
	if claws > 0 {
		for j := -1; j <= 1; j++ {
			a := V3{toe.X - 0.008*s, an.Y + float64(j)*0.018*s, 0.014 * s}
			dtTaper(m, a, a.Add(V3{0.035 * s * claws, 0, -0.008 * s}), V3{0, 0, 0.006 * s}, 0.008*s, 0.001*s, 4, hexc(0x2a2620))
		}
	}
	return sf
}

func dtAng(s *DtSurf, t float64, dir V3) float64 {
	f := s.Frame(t)
	return math.Atan2(dir.Dot(f.Z), dir.Dot(f.Y))
}

func dtPlateOn(m *Mesh, s *DtSurf, t0, t1 float64, dir V3, half float64, nt, na int, off, th, rim float64, col, rimCol RGB) {
	if s == nil {
		return
	}
	a := dtAng(s, (t0+t1)/2, dir)
	dtShell(m, s, t0, t1, a-half, a+half, nt, na, off, th, rim, col, rimCol)
}

func dtGuard(c *SFCtx, r *HDRig) V3 {
	if c.Fight {
		return V3{0.3 + c.Atk*0.6, -0.1, 0.95 - c.Atk*0.9}.Norm()
	}
	t := r.H
	bw := math.Abs(r.ShR.Y)
	r.ElR = V3{0.03 * t, -bw - 0.03*t, 0.6 * t}
	r.HandR = V3{0.17 * t, -bw + 0.01*t, 0.55*t + c.Walk*0.02*t}
	return V3{0.42, -0.12, 0.9}.Norm()
}

func dtDemoSoldier(m *Mesh, c *SFCtx) {
	r := hdHumanRig(c, RigOpt{Pose: 2, Bulk: 1.02})
	dir := dtGuard(c, &r)
	steel, gold := hexc(0xb4bac4), hexc(0xc8a040)
	mail := hexc(0x7c828c)
	b := dtHuman(m, r, DtFig{Skin: hexc(0xd0a080), Shirt: mail, Pants: hexc(0x4a4e58), Boots: hexc(0x5a3e28), Gloves: hexc(0x5a3e28), Belt: hexc(0x3a2a1c), Sleeve: 1, Bulk: 0.95, Hands: [2]int{0, 2}, Head: DtHead{Beard: 1, HairCol: hexc(0x5a4028), NoHair: false, NoEars: true}})
	pc := DtPlateCol{steel, gold}
	dtSkirt(m, b, 0.3, 0.2, 1.38, 7, 0.07, DtFront+0.22, DtFront+2*math.Pi-0.22, c.PC)
	dtCuirass(m, b, pc, 1)
	for i := 0; i < 2; i++ {
		dtPauldron(m, b, i, 0.9, 2, pc)
		dtVambrace(m, b, i, pc)
		dtCuisse(m, b, i, pc)
		dtGreave(m, b, i, pc)
	}
	dtHelm(m, b.Head, b.HeadF, b.HeadR, 1, pc, RGB{})
	m.dtBegin(4, DtOrganic)
	m.SetMat(MatFur)
	top := b.HeadF.P(-0.1*b.HeadR, 0, 1.5*b.HeadR)
	dtClump(m, []V3{top, top.Add(V3{-0.05, 0, 0.07}), top.Add(V3{-0.14, 0, 0.02})}, V3{0, 0, 1}, 0.02, 0.022, c.PC)
	dtSword(m, b.Grip[0], dir, 0.5, 1.15, hexc(0xd4d8e0), gold)
	el, hd := r.ElL, r.HandL
	mid := lerp3(el, hd, 0.6)
	sf := Frame{mid.Add(V3{0.03, 0.045, 0}), V3{0.55, 0.83, 0}.Norm(), V3{0.83, -0.55, 0}.Norm(), V3{0, 0, 1}}
	dtShield(m, sf, 0.26, 0.4, 0, c.PC, steel, gold)
	m.dtBegin(5, DtArmor)
	m.SetMat(MatMetal)
	m.BevelBox(sf.At(0.03, 0, 0.06), 0.005, 0.014, 0.085, 0.003, gold, gold)
	m.BevelBox(sf.At(0.03, 0, 0.09), 0.005, 0.06, 0.014, 0.003, gold, gold)
}

func dtSword(m *Mesh, grip, dir V3, L, s float64, blade, hilt RGB) V3 {
	dir = dir.Norm()
	up := V3{0, 1, 0}
	if math.Abs(dir.Y) > 0.9 {
		up = V3{1, 0, 0}
	}
	m.dtBegin(4, DtFacet)
	old := m.SetMat(MatMetal)
	a := grip.Add(dir.Mul(0.045 * s))
	tip := grip.Add(dir.Mul(L))
	f := FrameAlong(a, tip, up)
	l := tip.Sub(a).Len()
	sec := func(w, th float64) [][2]float64 {
		return [][2]float64{{-w, 0}, {0, -th}, {w, 0}, {0, th}}
	}
	m.LoftF(f, []float64{0, l * 0.75, l * 0.93, l}, [][][2]float64{sec(0.021*s, 0.006*s), sec(0.017*s, 0.005*s), sec(0.011*s, 0.004*s), sec(0.001*s, 0.001*s)}, blade, false)
	m.dtBegin(4, DtArmor)
	m.BevelBox(f.At(-0.004*s, 0, 0), 0.007*s, 0.052*s, 0.011*s, 0.003*s, hilt, hilt.Scale(1.1))
	m.SetMat(MatCloth)
	dtRodK(m, []V3{grip.Add(dir.Mul(-0.04 * s)), grip.Add(dir.Mul(0.042 * s))}, [][2]float64{{0, 0.01 * s}, {0.5, 0.012 * s}, {1, 0.01 * s}}, 6, 4, hexc(0x4a3424))
	m.SetMat(MatMetal)
	dtBlobAt(m, grip.Add(dir.Mul(-0.05*s)), 0.016*s, 0.016*s, 0.016*s, 6, hilt)
	m.SetMat(old)
	return tip
}

func dtShield(m *Mesh, f Frame, w, h float64, kind int, face, rim, boss RGB) {
	m.dtBegin(4, DtArmor)
	old := m.SetMat(MatPaint)
	nu, nv := 8, 9
	hw := func(v float64) float64 {
		switch kind {
		case 1:
			return math.Sqrt(math.Max(0, 1-(2*v-1)*(2*v-1)))
		case 2:
			return 1
		}
		if v < 0.3 {
			return 0.9 + 0.1*math.Sin(v/0.3*math.Pi/2)
		}
		return math.Max(0.02, math.Pow(1-(v-0.3)/0.7, 0.75))
	}
	pt := func(i, j int, lift float64) V3 {
		u := float64(i)/float64(nu)*2 - 1
		v := float64(j) / float64(nv)
		return f.P(0.14*w*(1-u*u)*hw(v)+lift, u*w/2*hw(v), (0.5-v)*h)
	}
	for j := 0; j < nv; j++ {
		for i := 0; i < nu; i++ {
			c, lift := face, 0.0
			if i == 0 || i == nu-1 || j == 0 || j == nv-1 {
				c, lift = rim, 0.012*w
			}
			m.Face(c, pt(i, j, lift), pt(i+1, j, lift), pt(i+1, j+1, lift), pt(i, j+1, lift))
			m.Face(hexc(0x5a4028), pt(i, j, -0.03*w), pt(i+1, j, -0.03*w), pt(i+1, j+1, -0.03*w), pt(i, j+1, -0.03*w))
		}
	}
	if dtHas(boss) {
		m.SetMat(MatMetal)
		bz := 0.0
		if kind == 0 {
			bz = 0.14 * h
		}
		dtBlob(m, f.At(0.14*w, 0, bz), 0.07*w, 0.14*w, 0.14*w, 10, boss)
	}
	m.SetMat(old)
}

const (
	_ = iota
	_
	_
	_
	_
	DtDepR
	_
	DtGntR
	_
	DtFiendR
)

func dtRace(o DtHead) dtRaceDef {
	d := dtRaces[max(0, min(len(dtRaces)-1, o.Race))]
	mul := func(v *float64, k float64) {
		if k != 0 {
			*v *= k
		}
	}
	mul(&d.jaw, o.Jaw)
	mul(&d.brow, o.Brow)
	mul(&d.nose, o.Nose)
	mul(&d.ear, o.Ear)
	mul(&d.cran, o.Cranium)
	if o.Snout != 0 {
		d.snout = o.Snout
	}
	if o.Tusk != 0 {
		d.tusk = o.Tusk
	}
	if o.Horn != 0 {
		d.horn = o.Horn
	}
	return d
}

func dtHeadKeys(f Frame, hr float64, d dtRaceDef) ([]V3, []DtK) {
	const dp = 1.16
	w := hr * d.wide
	ks := []DtK{{T: 0, W: 0.24 * w * d.jaw, F: 0.78 * hr * dp * d.chin, B: -0.46 * hr}, {T: 0.08, W: 0.5 * w * d.jaw, F: 0.93 * hr * dp * d.chin, B: -0.12 * hr, Sq: 0.15}, {T: 0.22, W: 0.76 * w * d.jaw, F: 0.99 * hr * dp, B: 0.4 * hr, Sq: 0.15}, {T: 0.36, W: 0.9 * w * math.Sqrt(d.jaw), F: 1.0 * hr * dp, B: 0.82 * hr * dp}, {T: 0.5, W: 1.0 * w, F: 0.97 * hr * dp, B: 1.0 * hr * dp}, {T: 0.62, W: 1.0 * w * d.cran, F: 1.0 * hr * dp, B: 1.07 * hr * dp}, {T: 0.78, W: 0.96 * w * d.cran, F: 0.94 * hr * dp, B: 1.05 * hr * dp}, {T: 0.92, W: 0.7 * w * d.cran, F: 0.64 * hr * dp, B: 0.8 * hr * dp}, {T: 1, W: 0.07 * w, F: 0.07 * hr, B: 0.09 * hr}}
	return []V3{f.P(0, 0, -1.25*hr), f.P(0, 0, (0.1+1.2*d.cran)*hr)}, ks
}

func dtHeadSurf(f Frame, hr float64, o DtHead) *DtSurf {
	path, ks := dtHeadKeys(f, hr, dtRace(o))
	return dtLoft(nil, path, f.X, ks, 14, 13, RGB{})
}

func dtHeadAt(m *Mesh, f Frame, hr float64, o DtHead) *DtSurf {
	d := dtRace(o)
	skin := o.Skin
	hair := o.HairCol
	if !dtHas(hair) {
		hair = hexc(0x3a2c20)
	}
	path, ks := dtHeadKeys(f, hr, d)
	m.dtBegin(3, DtOrganic)
	m.SetMat(MatSkin)
	s := dtLoft(m, path, f.X, ks, 14, 13, skin)
	skull := o.Race == DtUndeadR
	dark := skin.Scale(0.42)
	if !o.NoFace {
		bz := 0.3 * hr
		for _, sd := range []float64{-1, 1} {
			bf := f.At(0.9*hr, sd*0.4*hr*d.wide, bz).Yaw(sd * 0.32)
			dtBlob(m, bf, 0.16*hr*d.brow, 0.44*hr*d.wide, 0.12*hr*math.Sqrt(d.brow), 8, skin)
		}
		for _, sd := range []float64{-1, 1} {
			dtBlob(m, f.At(0.7*hr, sd*0.6*hr*d.wide, -0.22*hr).Yaw(sd*0.7), 0.22*hr, 0.28*hr, 0.2*hr, 8, skin)
		}
		eye := o.Eye
		glow := o.EyeGlow || o.Race == DtFiendR
		if !dtHas(eye) {
			eye = hexc(0xe6e2d6)
			if glow {
				eye = hexc(0xffb030)
			}
			if skull {
				eye = hexc(0x60e0a0)
			}
		}
		m.dtBegin(4, DtOrganic)
		m.SetMat(MatFlat)
		for _, sd := range []float64{-1, 1} {
			ef := f.At(1.02*hr, sd*0.4*hr*d.wide, 0.07*hr).Yaw(sd * 0.3)
			sk := 1.0
			if skull {
				sk = 1.6
			}
			dtBlob(m, ef, 0.12*hr, 0.23*hr*sk, 0.13*hr*sk, 8, ternRGB(skull, hexc(0x0c0c0c), dark))
			if skull {
				m.GlowDot(eye, ef.P(0.09*hr, 0, 0), 0.07*hr)
				continue
			}
			ef2 := ef.At(0.07*hr, 0, -0.01*hr)
			if glow {
				m.GlowDot(eye, ef2.P(0.06*hr, 0, 0), 0.1*hr)
			} else {
				dtBlob(m, ef2, 0.07*hr, 0.14*hr, 0.075*hr, 6, eye)
				dtBlob(m, ef2.At(0.045*hr, -sd*0.02*hr, 0), 0.04*hr, 0.06*hr, 0.06*hr, 5, hexc(0x1a1410))
			}
		}
		m.dtBegin(3, DtOrganic)
		m.SetMat(MatSkin)
		switch {
		case skull:
			m.SetMat(MatFlat)
			c := f.P(1.14*hr, 0, -0.22*hr)
			m.Face(hexc(0x0c0c0c), c.Add(f.Z.Mul(0.14*hr)), c.Add(f.Y.Mul(0.1*hr)).Sub(f.Z.Mul(0.1*hr)), c.Sub(f.Y.Mul(0.1*hr)).Sub(f.Z.Mul(0.1*hr)))
			m.SetMat(MatSkin)
		case d.snout > 0:
		default:
			top := f.P(1.1*hr, 0, 0.2*hr)
			tip := f.P((1.2+0.28*d.nose)*hr, 0, (-0.3-0.1*(d.nose-1))*hr)
			dtLoft(m, []V3{top, tip}, f.Z, []DtK{{T: 0, W: 0.07 * hr, F: 0.05 * hr, B: 0.1 * hr}, {T: 0.7, W: 0.13 * hr * d.noseW, F: 0.09 * hr, B: 0.2 * hr}, {T: 1, W: 0.11 * hr * d.noseW, F: 0.05 * hr, B: 0.12 * hr}}, 6, 4, skin.Scale(1.03))
		}
		if d.snout > 0 {
			L := d.snout * hr
			wide := ternF(o.Race == DtLizardR, 1.25, 0.85)
			a := f.P(0.7*hr, 0, -0.28*hr)
			tip := f.P(1.05*hr+L, 0, -0.42*hr)
			dtLoft(m, []V3{a, tip}, f.Z, []DtK{{T: 0, W: 0.62 * hr * wide, F: 0.42 * hr, B: 0.3 * hr, Sq: 0.2}, {T: 0.6, W: 0.42 * hr * wide, F: 0.26 * hr, B: 0.2 * hr, Sq: 0.2}, {T: 1, W: 0.24 * hr * wide, F: 0.14 * hr, B: 0.12 * hr}}, 10, 6, skin)
			ja := f.P(0.55*hr, 0, -0.72*hr)
			jt := f.P(0.95*hr+L*0.92, 0, -0.66*hr)
			dtLoft(m, []V3{ja, jt}, f.Z, []DtK{{T: 0, W: 0.5 * hr * wide, F: 0.14 * hr, B: 0.16 * hr, Sq: 0.2}, {T: 1, W: 0.2 * hr * wide, F: 0.07 * hr, B: 0.08 * hr}}, 8, 4, skin.Scale(0.92))
			m.SetMat(MatFlat)
			for _, sd := range []float64{-1, 1} {
				m.Stud(tip.Add(f.Y.Mul(sd*0.1*hr*wide)).Add(f.Z.Mul(0.06*hr)), f.X, 0.035*hr, 0.01*hr, hexc(0x141010))
				nt := 4
				if o.Race == DtDepR {
					nt = 1
				}
				for i := 0; i < nt; i++ {
					u := 0.95 - float64(i)*0.2
					p := lerp3(a, tip, u).Add(f.Y.Mul(sd * (0.2 + 0.2*(1-u)) * hr * wide)).Sub(f.Z.Mul(0.17 * hr))
					if o.Race == DtDepR {
						p = tip.Add(f.Y.Mul(sd * 0.05 * hr)).Sub(f.Z.Mul(0.1 * hr)).Sub(f.X.Mul(0.04 * hr))
					}
					dtTaper(m, p, p.Sub(f.Z.Mul(0.13*hr)), V3{}, 0.035*hr, 0.006*hr, 4, hexc(0xe8e0c8))
				}
			}
			m.SetMat(MatSkin)
		} else {
			m.SetMat(MatFlat)
			mt := 0.2
			a0, a1 := s.P(mt, DtFront-0.42, 0.002*hr), s.P(mt, DtFront+0.42, 0.002*hr)
			mid := s.P(mt, DtFront, 0.004*hr)
			if skull {
				for i := -3; i <= 3; i++ {
					p := s.P(mt+0.02, DtFront+float64(i)*0.14, 0.004*hr)
					m.Groove(p.Add(f.Z.Mul(0.1*hr)), p.Sub(f.Z.Mul(0.1*hr)), s.N(mt, DtFront+float64(i)*0.14), 0.07*hr, hexc(0xe8e2d0))
				}
			} else {
				m.Groove(a0, mid, s.N(mt, DtFront-0.2), 0.05*hr, skin.Scale(0.4))
				m.Groove(mid, a1, s.N(mt, DtFront+0.2), 0.05*hr, skin.Scale(0.4))
				m.SetMat(MatSkin)
				dtBlob(m, f.At(1.08*hr, 0, -0.78*hr), 0.09*hr, 0.2*hr*d.jaw, 0.07*hr, 6, skin.Scale(0.97))
			}
			m.SetMat(MatSkin)
		}
		if d.tusk > 0 {
			m.dtBegin(4, DtArmor)
			m.SetMat(MatFlat)
			for _, sd := range []float64{-1, 1} {
				a := f.P(0.98*hr, sd*0.3*hr*d.jaw, -0.74*hr)
				dtTaper(m, a, a.Add(V3{}).Add(f.Z.Mul(0.34*hr*d.tusk)).Add(f.X.Mul(0.1*hr)).Add(f.Y.Mul(sd*0.05*hr)), f.X.Mul(0.05*hr), 0.06*hr, 0.008*hr, 5, hexc(0xe8dfc4))
			}
			m.dtBegin(3, DtOrganic)
			m.SetMat(MatSkin)
		}
	}
	if !o.NoEars && d.ear > 0 {
		for _, sd := range []float64{-1, 1} {
			base := f.P(-0.05*hr, sd*0.97*hr*d.wide, -0.02*hr)
			switch {
			case o.Race == DtDepR:
				dtBlob(m, f.At(-0.1*hr, sd*0.9*hr, 0.75*hr).Yaw(sd*0.4), 0.3*hr*d.ear, 0.07*hr, 0.34*hr*d.ear, 8, skin.Scale(1.05))
			case d.ear > 1.4:
				L := 0.36 * hr * d.ear
				dir := f.X.Mul(-0.62).Add(f.Y.Mul(sd * 0.45)).Add(f.Z.Mul(0.64)).Norm()
				if o.Race == DtGoblinR {
					dir = f.X.Mul(-0.3).Add(f.Y.Mul(sd * 0.9)).Add(f.Z.Mul(0.3)).Norm()
				}
				dtLoft(m, []V3{base, base.Add(dir.Mul(L))}, f.Z, []DtK{{T: 0, W: 0.06 * hr, F: 0.2 * hr, B: 0.2 * hr}, {T: 0.35, W: 0.045 * hr, F: 0.17 * hr, B: 0.19 * hr}, {T: 1, W: 0.01 * hr, F: 0.012 * hr, B: 0.012 * hr}}, 6, 5, skin)
			default:
				dtBlob(m, f.At(-0.05*hr, sd*1.0*hr*d.wide, 0).Yaw(-sd*0.25), 0.15*hr, 0.07*hr, 0.25*hr*d.ear, 8, skin)
			}
		}
	}
	if d.horn > 0 {
		hc := o.HornCol
		if !dtHas(hc) {
			hc = hexc(0x2c2622)
		}
		m.dtBegin(4, DtArmor)
		m.SetMat(MatChitin)
		for _, sd := range []float64{-1, 1} {
			a := f.P(0.25*hr, sd*0.7*hr, 0.85*hr)
			e := a.Add(f.Y.Mul(sd * 0.55 * hr * d.horn)).Add(f.Z.Mul(0.75 * hr * d.horn)).Add(f.X.Mul(0.25 * hr * d.horn))
			dtTaper(m, a, e, f.Y.Mul(sd*0.3*hr*d.horn).Sub(f.X.Mul(0.2*hr*d.horn)), 0.17*hr, 0.01*hr, 7, hc)
		}
	}
	if o.Race == DtLizardR && !o.NoHair {
		m.dtBegin(4, DtArmor)
		m.SetMat(MatChitin)
		for i := 0; i < 5; i++ {
			u := float64(i) / 4
			a := f.P((0.5-1.2*u)*hr, 0, (1.15-0.35*u*u)*hr)
			dtTaper(m, a, a.Add(f.Z.Mul((0.45-0.2*u)*hr)).Sub(f.X.Mul(0.25*hr)), V3{}, 0.09*hr, 0.008*hr, 4, skin.Scale(0.6))
		}
	}
	if !o.NoHair {
		dtHair(m, f, hr, d, o.Hair, hair)
		dtBeard(m, f, hr, d, o.Beard, hair)
	}
	m.dtBegin(3, DtOrganic)
	m.SetMat(MatSkin)
	return s
}

func dtClump(m *Mesh, path []V3, up V3, w, th float64, col RGB) {
	dtLoft(m, path, up, []DtK{{T: 0, W: w * 0.7, F: th, B: th}, {T: 0.3, W: w, F: th, B: th}, {T: 1, W: w * 0.12, F: th * 0.2, B: th * 0.2}}, 6, 2+2*len(path), col)
}

func dtHair(m *Mesh, f Frame, hr float64, d dtRaceDef, style int, col RGB) {
	if style <= 0 {
		return
	}
	m.dtBegin(4, DtOrganic)
	m.SetMat(MatFur)
	w := hr * d.wide * d.cran
	top := (0.1 + 1.2*d.cran) * hr
	if style == 4 {
		dtLoft(m, []V3{f.P(0.75*hr, 0, top-0.25*hr), f.P(0, 0, top+0.12*hr), f.P(-0.95*hr, 0, top-0.5*hr)}, f.Z, []DtK{{T: 0, W: 0.08 * hr, F: 0.2 * hr, B: 0.1 * hr}, {T: 0.4, W: 0.1 * hr, F: 0.5 * hr, B: 0.15 * hr}, {T: 1, W: 0.07 * hr, F: 0.2 * hr, B: 0.1 * hr}}, 6, 9, col)
		return
	}
	if style == 6 {
		dtBlob(m, f.At(-0.5*hr, 0, top+0.02*hr), 0.24*hr, 0.22*hr, 0.2*hr, 8, col.Scale(0.9))
		dtClump(m, []V3{f.P(-0.55*hr, 0, top+0.1*hr), f.P(-1.1*hr, 0, top+0.35*hr), f.P(-1.6*hr, 0, top-0.6*hr)}, f.Z, 0.2*hr, 0.14*hr, col)
		return
	}
	dtLoft(m, []V3{f.P(-0.12*hr, 0, 0.18*hr), f.P(-0.1*hr, 0, top+0.07*hr)}, f.X, []DtK{{T: 0, W: 1.06 * w, F: 0.3 * hr, B: 1.2 * hr}, {T: 0.3, W: 1.1 * w, F: 0.95 * hr, B: 1.26 * hr}, {T: 0.62, W: 1.02 * w, F: 1.12 * hr, B: 1.2 * hr}, {T: 0.9, W: 0.7 * w, F: 0.82 * hr, B: 0.86 * hr}, {T: 1, W: 0.1 * w, F: 0.12 * hr, B: 0.12 * hr}}, 12, 8, col)
	switch style {
	case 2:
		for i := -1; i <= 1; i++ {
			y := float64(i) * 0.5 * hr
			dtClump(m, []V3{f.P(-0.95*hr, y, 0.2*hr), f.P(-1.2*hr, y*1.1, -0.9*hr), f.P(-1.05*hr, y*1.2, -2.1*hr-0.15*hr*math.Abs(float64(i)))}, f.X.Mul(-1), 0.36*hr, 0.16*hr, col.Scale(1-0.06*math.Abs(float64(i))))
		}
		for _, sd := range []float64{-1, 1} {
			dtClump(m, []V3{f.P(0.2*hr, sd*1.0*hr, 0.3*hr), f.P(0.25*hr, sd*1.08*hr, -0.7*hr), f.P(0.35*hr, sd*0.95*hr, -1.7*hr)}, f.Y.Mul(sd), 0.22*hr, 0.1*hr, col.Scale(0.94))
		}
	case 3:
		dtBlob(m, f.At(-1.05*hr, 0, 0.75*hr), 0.26*hr, 0.24*hr, 0.24*hr, 8, col.Scale(0.9))
		dtClump(m, []V3{f.P(-1.15*hr, 0, 0.7*hr), f.P(-1.6*hr, 0, 0.2*hr), f.P(-1.5*hr, 0, -1.0*hr)}, f.X.Mul(-1), 0.2*hr, 0.14*hr, col)
	case 5:
		for _, sd := range []float64{-1, 1} {
			pa := []V3{f.P(-0.2*hr, sd*1.0*hr, -0.1*hr), f.P(0.3*hr, sd*1.05*hr, -1.2*hr), f.P(0.75*hr, sd*0.9*hr, -2.6*hr)}
			dtRodK(m, pa, [][2]float64{{0, 0.14 * hr}, {0.2, 0.17 * hr}, {0.4, 0.13 * hr}, {0.6, 0.16 * hr}, {0.8, 0.11 * hr}, {1, 0.05 * hr}}, 6, 11, col)
		}
	}
}

func dtBeard(m *Mesh, f Frame, hr float64, d dtRaceDef, style int, col RGB) {
	if style <= 0 {
		return
	}
	m.dtBegin(4, DtOrganic)
	m.SetMat(MatFur)
	jw := hr * d.wide * d.jaw
	dtLoft(m, []V3{f.P(0.5*hr, 0, -0.42*hr), f.P(0.6*hr, 0, -1.42*hr)}, f.X, []DtK{{T: 0, W: 0.86 * jw, F: 0.62 * hr, B: 0.5 * hr}, {T: 0.45, W: 0.8 * jw, F: 0.72 * hr, B: 0.4 * hr}, {T: 1, W: 0.3 * jw, F: 0.4 * hr, B: 0.1 * hr}}, 10, 5, col)
	for _, sd := range []float64{-1, 1} {
		dtClump(m, []V3{f.P(1.2*hr, sd*0.05*hr, -0.52*hr), f.P(1.16*hr, sd*0.35*hr, -0.62*hr), f.P(1.0*hr, sd*0.62*hr, -0.9*hr)}, f.X, 0.12*hr, 0.07*hr, col.Scale(1.06))
	}
	if style < 2 {
		return
	}
	L := 1.5 * hr
	if style == 3 {
		L = 2.7 * hr
	}
	for i := -1; i <= 1; i++ {
		y := float64(i) * 0.42 * jw
		l := L * (1 - 0.22*math.Abs(float64(i)))
		pa := []V3{f.P(0.85*hr, y, -1.0*hr), f.P(1.1*hr, y*1.15, -1.0*hr-l*0.5), f.P(0.95*hr, y*1.05, -1.0*hr-l)}
		if style == 3 && i != 0 {
			dtRodK(m, pa, [][2]float64{{0, 0.2 * hr}, {0.25, 0.22 * hr}, {0.45, 0.16 * hr}, {0.65, 0.2 * hr}, {0.85, 0.14 * hr}, {1, 0.05 * hr}}, 6, 11, col.Scale(0.94))
			m.SetMat(MatMetal)
			dtBlob(m, FrameAlong(pa[2].Add(V3{0, 0, 0.3 * hr}), pa[2].Add(V3{0, 0, 0.5 * hr}), f.X), 0.07*hr, 0.19*hr, 0.19*hr, 6, hexc(0xc8a850))
			m.SetMat(MatFur)
			continue
		}
		dtClump(m, pa, f.X, 0.4*jw, 0.24*hr, col.Scale(1-0.05*math.Abs(float64(i))))
	}
}

func dtCape(m *Mesh, a, b, back V3, length, flare float64, folds int, amp, sway float64, col RGB) {
	m.dtBegin(2, DtOrganic)
	old := m.SetMat(MatCloth)
	nu, nv := max(4, folds*4), 8
	ax := b.Sub(a)
	g := make([][]V3, nv+1)
	for j := 0; j <= nv; j++ {
		v := float64(j) / float64(nv)
		g[j] = make([]V3, nu+1)
		for i := 0; i <= nu; i++ {
			u := float64(i) / float64(nu)
			p := lerp3(a, b, u).Add(ax.Mul((u - 0.5) * flare * v))
			p.Z -= length * v
			wave := math.Sin(u*float64(folds)*2*math.Pi+1.1) * amp * (0.25 + 0.75*v)
			p = p.Add(back.Mul(0.22*length*math.Sin(v*math.Pi/2) + wave + sway*v*v))
			if p.Z < 0.015 {
				p.Z = 0.015
			}
			g[j][i] = p
		}
	}
	for j := 0; j < nv; j++ {
		for i := 0; i < nu; i++ {
			m.Face(col, g[j][i], g[j][i+1], g[j+1][i+1], g[j+1][i])
		}
	}
	m.SetMat(old)
}

func dtFoldTube(m *Mesh, path []V3, up V3, ks []DtK, folds int, amp, a0, a1 float64, n, rings int, col RGB) *DtSurf {
	s := dtLoft(nil, path, up, ks, n, rings, col)
	if s == nil {
		return nil
	}
	var prev []V3
	for i := 0; i < rings; i++ {
		t := float64(i) / float64(rings-1)
		f, k := s.at(t)
		cur := make([]V3, n+1)
		for j := 0; j <= n; j++ {
			a := a0 + (a1-a0)*float64(j)/float64(n)
			y, z, _, _ := dtSecPt(k, a)
			ith := 1 + amp*t*math.Cos(a*float64(folds))
			cy, cz := k.Dy, k.Dz+(k.F-k.B)/2
			cur[j] = f.P(0, cy+(y-cy)*ith, cz+(z-cz)*ith)
		}
		if i > 0 {
			for j := 0; j < n; j++ {
				m.Face(col, prev[j], prev[j+1], cur[j+1], cur[j])
			}
		}
		prev = cur
	}
	return s
}

func dtSkirt(m *Mesh, b *DtBody, t0, drop, flare float64, folds int, amp, a0, a1 float64, col RGB) *DtSurf {
	m.dtBegin(2, DtOrganic)
	old := m.SetMat(MatCloth)
	f, k := b.Torso.at(t0)
	top := f.O
	bot := top.Add(V3{0, 0, -drop})
	stride := math.Abs(b.Rig.AnkL.X-b.Rig.AnkR.X) * 0.35
	ks := []DtK{{T: 0, W: k.W * 1.04, F: k.F*1.04 + 0.002, B: k.B*1.04 + 0.002}, {T: 1, W: k.W * flare, F: k.F*flare + stride, B: k.B*flare + stride}}
	s := dtFoldTube(m, []V3{top, bot}, V3{1, 0, 0}, ks, folds, amp, a0, a1, max(16, folds*4), 6, col)
	m.SetMat(old)
	return s
}

func dtFur(m *Mesh, s *DtSurf, t0, t1, a0, a1 float64, nt, na int, L float64, lean V3, col RGB) {
	if s == nil {
		return
	}
	for i := 0; i < nt; i++ {
		for j := 0; j < na; j++ {
			h1, h2 := dtHash(i*7+3, j*13+1), dtHash(i*11+5, j*5+9)
			t := t0 + (t1-t0)*(float64(i)+0.2+0.6*h1)/float64(nt)
			a := a0 + (a1-a0)*(float64(j)+0.5*float64(i%2)+0.3*h2)/float64(na)
			p := s.P(t, a, -L*0.1)
			nr := s.N(t, a)
			dtTuft(m, p, nr.Mul(0.55).Add(lean).Norm(), nr, L*(0.75+0.5*h2), col.Scale(0.88+0.24*h1))
		}
	}
}

func dtTuft(m *Mesh, p, dir, nrm V3, L float64, col RGB) {
	x := dir.Cross(nrm)
	if x.Len() < 1e-6 {
		x = dir.Cross(V3{0.3, 0.5, 0.8})
	}
	x = x.Norm()
	y := dir.Cross(x).Norm()
	r := L * 0.3
	tip := p.Add(dir.Mul(L))
	b0, b1, b2 := p.Add(x.Mul(r)), p.Add(x.Mul(-r*0.5)).Add(y.Mul(r*0.87)), p.Add(x.Mul(-r*0.5)).Add(y.Mul(-r*0.87))
	m.Face(col, b0, b1, tip)
	m.Face(col, b1, b2, tip)
	m.Face(col, b2, b0, tip)
}

func dtFurRing(m *Mesh, c, ax V3, R float64, n int, L float64, col RGB) {
	f := FrameAlong(c, c.Add(ax), V3{0.2, 0.3, 1})
	for i := 0; i < n; i++ {
		a := (float64(i) + 0.5*dtHash(i, 3)) / float64(n) * 2 * math.Pi
		out := f.Y.Mul(math.Cos(a)).Add(f.Z.Mul(math.Sin(a)))
		dtTuft(m, c.Add(out.Mul(R*0.8)), out.Add(f.X.Mul(-0.5)).Norm(), f.X, L*(0.8+0.4*dtHash(i, 7)), col.Scale(0.88+0.24*dtHash(i, 11)))
	}
}

func dtScales(m *Mesh, s *DtSurf, t0, t1, a0, a1 float64, nt, na int, lift float64, col RGB) {
	if s == nil {
		return
	}
	dt, da := (t1-t0)/float64(nt), (a1-a0)/float64(na)
	for i := 0; i < nt; i++ {
		t := t0 + dt*float64(i)
		for j := 0; j < na; j++ {
			a := a0 + da*(float64(j)+0.5*float64(i%2))
			c := col.Scale(0.86 + 0.28*dtHash(i, j))
			m.Face(c, s.P(t, a, lift*0.15), s.P(t, a+da, lift*0.15), s.P(t+dt*0.95, a+da*0.96, lift*0.8), s.P(t+dt*1.45, a+da*0.5, lift), s.P(t+dt*0.95, a+da*0.04, lift*0.8))
		}
	}
}

type DtPlateCol struct{ Plate, Rim RGB }

func dtCuirass(m *Mesh, b *DtBody, pc DtPlateCol, lames int) {
	t := b.S
	m.dtBegin(2, DtArmor)
	old := m.SetMat(MatMetal)
	dtShell(m, b.Torso, 0.4, 0.88, DtFront-1.32, DtFront+1.32, 7, 10, 0.004*t, 0.006*t, 0.55, pc.Plate, pc.Rim)
	dtShell(m, b.Torso, 0.4, 0.88, DtBack-1.32, DtBack+1.32, 7, 10, 0.004*t, 0.006*t, 0.55, pc.Plate.Scale(0.94), pc.Rim)
	a, c := b.Torso.P(0.44, DtFront, 0.012*t), b.Torso.P(0.84, DtFront, 0.012*t)
	m.Groove(a, c, b.Torso.N(0.64, DtFront), 0.006*t, pc.Plate.Scale(0.6))
	dtBand(m, b.Torso, 0.955, 0.07, 0.004*t, 0.008*t, 12, pc.Plate.Scale(0.9))
	for i := 0; i < lames; i++ {
		t1 := 0.38 - float64(i)*0.085
		dtShell(m, b.Torso, t1-0.1, t1, 0, 2*math.Pi, 1, 16, (0.008-0.002*float64(i))*t, 0.005*t, 0, pc.Plate.Scale(0.92-0.05*float64(i)), pc.Rim)
		dtBand(m, b.Torso, t1-0.1, 0.012, (0.009-0.002*float64(i))*t, 0.006*t, 16, pc.Rim)
	}
	m.SetMat(old)
}

func dtPauldron(m *Mesh, b *DtBody, i int, size float64, lames int, pc DtPlateCol) {
	t := b.S
	side := ternF(i == 0, -1, 1)
	sh := b.Rig.ShR
	if i == 1 {
		sh = b.Rig.ShL
	}
	m.dtBegin(3, DtArmor)
	old := m.SetMat(MatMetal)
	k := t * size * math.Max(1, (0.6+0.4*b.fig.Bulk)*b.fig.ArmScale*ternF(dtHas(b.fig.Shirt) && b.fig.Sleeve >= 0.5, 1.08, 1))
	P := func(y, z float64) V3 {
		return sh.Add(V3{0, side * y * k, z * k})
	}
	surf := dtLoft(nil, []V3{P(-0.04, 0.012), P(0.0, 0.025), P(0.026, 0.0), P(0.03, -0.06)}, V3{0, -side * 0.3, 1}, []DtK{{T: 0, W: 0.04 * k, F: 0.036 * k, B: 0.03 * k}, {T: 0.4, W: 0.064 * k, F: 0.056 * k, B: 0.04 * k}, {T: 0.8, W: 0.068 * k, F: 0.058 * k, B: 0.04 * k}, {T: 1, W: 0.06 * k, F: 0.05 * k, B: 0.04 * k}}, 12, 9, RGB{})
	dtShell(m, surf, 0, 1, DtFront-1.5, DtFront+1.5, 6, 9, 0.004*k, 0.008*t, 0.6, pc.Plate, pc.Rim)
	dtShell(m, surf, 0.08, 0.92, DtFront-0.08, DtFront+0.08, 5, 1, 0.004*k+0.008*t, 0.004*t, 0, pc.Plate.Scale(1.08), pc.Rim)
	if s := b.ArmU[i]; s != nil {
		for q := 0; q < lames; q++ {
			u := float64(q)
			dtPlateOn(m, s, 0.3+u*0.13, 0.46+u*0.13, V3{0, side, 0.1}, 1.6-0.1*u, 2, 8, (0.012-u*0.003)*k, 0.006*t, 0.5, pc.Plate.Scale(0.95-0.05*u), pc.Rim)
		}
	}
	m.SetMat(old)
}

func dtVambrace(m *Mesh, b *DtBody, i int, pc DtPlateCol) {
	s := b.ArmL[i]
	if s == nil {
		return
	}
	t := b.S
	m.dtBegin(3, DtArmor)
	old := m.SetMat(MatMetal)
	dtShell(m, s, 0.12, 0.9, 0, 2*math.Pi, 4, 10, 0.004*t, 0.006*t, 0.5, pc.Plate, pc.Rim)
	el := s.P(0, 0, 0).Add(s.P(0, math.Pi, 0)).Mul(0.5)
	dtBlobAt(m, el, 0.045*t, 0.045*t, 0.045*t, 8, pc.Plate.Scale(0.95))
	m.SetMat(old)
}

func dtGreave(m *Mesh, b *DtBody, i int, pc DtPlateCol) {
	s := b.Shin[i]
	if s == nil {
		return
	}
	t := b.S
	m.dtBegin(1, DtArmor)
	old := m.SetMat(MatMetal)
	dtShell(m, s, 0.08, 0.96, DtFront-1.9, DtFront+1.9, 5, 9, 0.005*t, 0.006*t, 0.5, pc.Plate, pc.Rim)
	kn := s.P(0.02, DtFront, 0.012*t)
	f := FrameAlong(kn, kn.Add(s.N(0.02, DtFront)), V3{0, 0, 1})
	dtBlob(m, f, 0.02*t, 0.04*t, 0.045*t, 8, pc.Plate)
	m.SetMat(old)
}

func dtCuisse(m *Mesh, b *DtBody, i int, pc DtPlateCol) {
	s := b.Thigh[i]
	if s == nil {
		return
	}
	t := b.S
	m.dtBegin(1, DtArmor)
	old := m.SetMat(MatMetal)
	side := ternF(i == 0, -1, 1)
	dtPlateOn(m, s, 0.22, 0.92, V3{0.8, side * 0.6, 0}, 1.7, 5, 8, 0.006*t, 0.006*t, 0.5, pc.Plate, pc.Rim)
	m.SetMat(old)
}

func dtHelm(m *Mesh, hs *DtSurf, f Frame, hr float64, kind int, pc DtPlateCol, slit RGB) {
	if hs == nil {
		return
	}
	m.dtBegin(4, DtArmor)
	old := m.SetMat(MatMetal)
	off, th := 0.07*hr, 0.07*hr
	low := 0.56
	if kind == 2 {
		low = 0.06
	}
	dtShell(m, hs, low, 0.985, 0, 2*math.Pi, 9, 16, off, th, 0, pc.Plate, pc.Rim)
	dtBand(m, hs, low+0.02, 0.05, off+th*0.5, th, 16, pc.Rim)
	top := hs.P(1, DtFront, 0)
	dtBlobAt(m, top.Sub(f.Z.Mul(0.12*hr)).Sub(f.X.Mul(0.08*hr)), 0.42*hr, 0.42*hr, 0.2*hr, 10, pc.Plate)
	dtShell(m, hs, 0.6, 0.99, DtFront-0.09, DtFront+0.09, 5, 1, off+th, th*0.6, 0, pc.Rim, pc.Rim)
	dtShell(m, hs, 0.6, 0.99, DtBack-0.09, DtBack+0.09, 5, 1, off+th, th*0.6, 0, pc.Rim, pc.Rim)
	switch kind {
	case 1:
		dtShell(m, hs, 0.34, 0.58, DtFront-0.11, DtFront+0.11, 3, 2, off+0.1*hr, th*0.7, 0, pc.Plate.Scale(0.9), pc.Rim)
		for _, sd := range []float64{-1, 1} {
			dtShell(m, hs, 0.2, 0.58, DtFront+sd*1.5-0.5, DtFront+sd*1.5+0.5, 4, 4, off, th*0.8, 0.4, pc.Plate.Scale(0.93), pc.Rim)
		}
		dtShell(m, hs, 0.28, 0.58, DtBack-1.1, DtBack+1.1, 3, 8, off*1.4, th*0.8, 0.4, pc.Plate.Scale(0.9), pc.Rim)
	case 2:
		m.dtBegin(6, DtArmor)
		m.SetMat(MatFlat)
		for _, sd := range []float64{-1, 1} {
			a0, a1 := hs.P(0.53, DtFront+sd*0.1, off+th+0.025*hr), hs.P(0.53, DtFront+sd*0.66, off+th+0.025*hr)
			if dtHas(slit) {
				m.Glow(slit, a0.Add(f.Z.Mul(0.07*hr)), a1.Add(f.Z.Mul(0.1*hr)), a1.Sub(f.Z.Mul(0.04*hr)), a0.Sub(f.Z.Mul(0.07*hr)))
			} else {
				m.Groove(a0, a1, hs.N(0.53, DtFront+sd*0.37), 0.13*hr, hexc(0x0a0a0c))
			}
			for k := 0; k < 3; k++ {
				p := hs.P(0.3-0.05*float64(k), DtFront+sd*0.3, off+th)
				m.Stud(p, hs.N(0.3, DtFront+sd*0.3), 0.03*hr, 0.004*hr, hexc(0x0a0a0c))
			}
		}
	}
	m.SetMat(old)
}

type RigOpt struct {
	H, Bulk, Legs float64
	Pose          int
}

func hdHumanRig(c *SFCtx, o RigOpt) HDRig {
	sfKit("rig")
	t := o.H
	if t == 0 {
		t = 1
	}
	b := o.Bulk
	if b == 0 {
		b = 1
	}
	lg := o.Legs
	if lg == 0 {
		lg = 1
	}
	P := func(x, y, z float64) V3 {
		return V3{x * t, y * t, z * t}
	}
	r := HDRig{H: t}
	hipZ := 0.5 * lg
	r.Pelvis = P(0, 0, hipZ)
	r.Chest = P(0.01, 0, hipZ+0.2)
	r.Neck = P(0.01, 0, 0.86)
	r.Head = P(0.02, 0, 0.93)
	for _, d := range []float64{-1, 1} {
		a := c.Walk * 0.42 * d
		hp := P(0, d*0.075*b, hipZ)
		th, sh := 0.24*lg, 0.22*lg
		kn := hp.Add(P(math.Sin(a)*th, 0, -math.Cos(a)*th))
		bend := math.Max(0, -a) * 0.7
		an := kn.Add(P(math.Sin(a-bend)*sh, 0, -math.Cos(a-bend)*sh))
		if an.Z < 0.05*t {
			an.Z = 0.05 * t
		}
		if d < 0 {
			r.HipR, r.KneeR, r.AnkR = hp, kn, an
		} else {
			r.HipL, r.KneeL, r.AnkL = hp, kn, an
		}
	}
	r.ShR, r.ShL = P(0, -0.17*b, 0.8), P(0, 0.17*b, 0.8)
	atk := c.Atk
	switch o.Pose {
	case 0:
		r.ElR, r.HandR = P(0.02, -0.17*b, 0.62), P(0.15, -0.06, 0.64)
		r.ElL, r.HandL = P(0.1, 0.16*b, 0.66), P(0.27, 0.03, 0.67)
	case 1:
		r.ElR, r.HandR = P(0.14, -0.16*b, 0.74), P(0.3, -0.1, 0.76)
		r.ElL, r.HandL = P(0.02, 0.2*b, 0.6), P(0.06, 0.2*b, 0.44)
	case 2:
		up := 1 - atk
		r.ElR = P(0.02+0.1*atk, -0.22*b, 0.72+0.2*up)
		r.HandR = P(0.08+0.22*atk, -0.16*b, 0.98*up+0.58*atk)
		r.ElL, r.HandL = P(0.06, 0.2*b, 0.62), P(0.16, 0.14*b, 0.58)
	case 3:
		r.ElR, r.HandR = P(0.0, -0.21*b, 0.6), P(0.02, -0.22*b, 0.42)
		r.ElL, r.HandL = P(0.0, 0.21*b, 0.6), P(0.02, 0.22*b, 0.42)
	default:
		r.ElR, r.HandR = P(-0.02, -0.19*b, 0.6), P(0.1, -0.1, 0.5)
		r.ElL, r.HandL = P(0.08, 0.18*b, 0.58), P(0.2, 0.05, 0.52)
	}
	return r
}

func S(title, year, mapKey string, brief ...string) *Scn {
	return &Scn{Title: title, Year: year, Map: mapKey, Brief: brief, Start: "town", AtS: "W"}
}

func Win(text string) ScnAct {
	return ScnAct{"win", []string{text}}
}

func sfGenericBld(m *Mesh, k BKind, c *SFBCtx) {
	s := c.S
	h := 0.5 + 0.12*float64(c.Age)
	main, sec, acc, dark := c.Main, c.Sec, c.Acc, c.Dark
	pc := c.PC
	cx, cy := s/2, s/2
	switch k {
	case BFarm:
		m.SetMat(MatGround)
		m.Box(0.05, 0.05, 0, s-0.05, s-0.05, 0.03, hexc(0x6a5a3a), hexc(0x7a6a42))
		m.SetMat(MatFlat)
		for i := 0; i < 5; i++ {
			y := 0.3 + float64(i)*0.6
			m.Box(0.2, y, 0.03, s-0.2, y+0.22, 0.12, hexc(0x5a8a3a), hexc(0x78b048))
		}
		m.SetMat(MatMetal)
		m.Rod(v3(0.15, 0.15, 0), v3(0.15, 0.15, 0.5), 0.03, 0.03, 6, c.Metal)
		m.Glow(c.Glow, v3(0.12, 0.12, 0.5), v3(0.18, 0.12, 0.5), v3(0.15, 0.18, 0.55))
		return
	case BHouse:
		sfPod(m, cx, cy, 0, 0.7, 0.55, main, sec, c)
		return
	case BTower:
		m.Begin(1)
		m.Frustum(0.5, 0.5, 0, 1.4, 0.3, 0.18, 8, main)
		m.Begin(2)
		m.Cylinder(0.5, 0.5, 1.4, 0.18, 0.32, 8, sec)
		m.Glow(c.Glow, v3(0.2, 0.5, 1.45), v3(0.5, 0.2, 1.45), v3(0.5, 0.2, 1.52), v3(0.2, 0.5, 1.52))
		m.Rod(v3(0.5, 0.5, 1.58), v3(0.5, 0.5, 2.0), 0.015, 0.01, 4, c.Metal)
		sfFlag(m, 0.5, 0.5, 2.0, pc)
		return
	case BDefInf, BDefVeh, BDefAir:
		sfTurret(m, k, c)
		return
	case BWonder:
		m.Begin(1)
		m.Box(0.3, 0.3, 0, s-0.3, s-0.3, 0.5, dark, main)
		m.Begin(2)
		m.Frustum(cx, cy, 0.5, 2.4, s*0.32, s*0.12, 8, main)
		m.Begin(3)
		m.Sphere(cx, cy, 3.2, 0.5, 12, acc)
		m.Glow(c.Glow, v3(cx-0.15, cy, 3.2), v3(cx, cy-0.15, 3.3), v3(cx+0.15, cy, 3.2), v3(cx, cy+0.15, 3.1))
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			x, y := cx+math.Cos(a)*s*0.38, cy+math.Sin(a)*s*0.38
			m.Begin(2)
			m.Frustum(x, y, 0.5, 1.6, 0.25, 0.1, 6, sec)
			m.Glow(pc, v3(x-0.05, y, 2.1), v3(x+0.05, y, 2.1), v3(x, y, 2.25))
		}
		return
	}
	m.Begin(0)
	m.SetMat(MatFlat)
	m.Box(0.08, 0.08, 0, s-0.08, s-0.08, 0.06, dark, dark.Scale(1.2))
	m.SetMat(MatMetal)
	in := 0.25
	switch k {
	case BTownCenter, BCastle, BSpecB:
		m.Begin(1)
		m.Box(in, in, 0.06, s-in, s-in, h*0.9, main, main.Scale(1.08))
		m.Begin(2)
		m.Box(in+0.45, in+0.45, h*0.9, s-in-0.45, s-in-0.45, h*1.7, sec, sec.Scale(1.1))
		m.Begin(3)
		m.Cylinder(cx, cy, h*1.7, h*0.9+0.2*float64(c.Age), s*0.12, 10, main)
		top := h*2.6 + 0.2*float64(c.Age)
		m.Dome(cx, cy, top, s*0.14, s*0.1, 10, acc)
		sfWindows(m, in, in, s-in, s-in, h*0.45, c)
		m.Rod(v3(cx, cy, top+s*0.1), v3(cx, cy, top+s*0.1+0.6), 0.02, 0.012, 4, c.Metal)
		sfFlag(m, cx, cy, top+s*0.1+0.6, pc)
		if k == BCastle {
			for _, q := range [][2]float64{{in, in}, {s - in, in}, {in, s - in}, {s - in, s - in}} {
				m.Begin(2)
				m.Cylinder(q[0], q[1], 0.06, h*1.4, 0.28, 8, sec)
				m.Cylinder(q[0], q[1], h*1.4, 0.12, 0.34, 8, main)
				m.Rod(v3(q[0], q[1], h*1.52), v3(q[0]+0.35, q[1]+0.35, h*1.62), 0.04, 0.03, 6, dark)
			}
		}
		if k == BSpecB {
			m.Begin(4)
			m.Glow(c.Glow, v3(cx-0.3, cy-0.3, top+0.2), v3(cx+0.3, cy-0.3, top+0.2), v3(cx, cy, top+1.0))
			m.Glow(c.Glow, v3(cx+0.3, cy+0.3, top+0.2), v3(cx-0.3, cy+0.3, top+0.2), v3(cx, cy, top+1.0))
		}
	case BAirbase:
		m.Begin(1)
		m.SetMat(MatFlat)
		m.Box(0.15, 0.15, 0.06, s-0.15, s-0.15, 0.12, main.Scale(0.6), main.Scale(0.7))
		m.Glow(acc, v3(0.4, cx-0.05, 0.121), v3(s-0.4, cx-0.05, 0.121), v3(s-0.4, cx+0.05, 0.121), v3(0.4, cx+0.05, 0.121))
		m.SetMat(MatMetal)
		m.Begin(2)
		m.LatheAxis(v3(0.3, s-1.1, 0.12), v3(1, 0, 0), s*0.55, [][2]float64{{0, 0.6}, {1, 0.6}}, 12, sec, true)
		m.Begin(3)
		m.Cylinder(s-0.6, 0.6, 0.12, 1.3, 0.18, 8, main)
		m.Cylinder(s-0.6, 0.6, 1.42, 0.25, 0.35, 8, sec)
		m.Glow(c.Glow, v3(s-0.95, 0.6, 1.5), v3(s-0.6, 0.25, 1.5), v3(s-0.6, 0.25, 1.6), v3(s-0.95, 0.6, 1.6))
		sfFlag(m, s-0.6, 0.6, 1.9, pc)
	case BNursery:
		m.Begin(1)
		m.SetMat(MatGround)
		m.Box(0.15, 0.15, 0.06, s-0.15, s-0.15, 0.08, hexc(0x7a6a4a), hexc(0x8a7a52))
		m.SetMat(MatMetal)
		for i := 0; i <= 6; i++ {
			t := 0.15 + float64(i)/6*(s-0.3)
			for _, p := range [][2]float64{{t, 0.15}, {t, s - 0.15}, {0.15, t}, {s - 0.15, t}} {
				m.Rod(v3(p[0], p[1], 0.06), v3(p[0], p[1], 0.35), 0.02, 0.02, 4, c.Metal)
			}
		}
		m.Box(0.15, 0.13, 0.28, s-0.15, 0.17, 0.32, acc, acc)
		m.Box(0.13, 0.15, 0.28, 0.17, s-0.15, 0.32, acc, acc)
		m.Begin(2)
		m.Dome(s*0.62, s*0.62, 0.06, s*0.3, 0.75, 12, main)
		m.Box(s*0.5, s*0.32-0.05, 0.06, s*0.74, s*0.36, 0.45, dark, dark)
	case BDock:
		m.Begin(1)
		m.Box(0.1, 0.1, 0.06, s-0.1, s-0.1, 0.22, dark, main.Scale(0.8))
		m.Begin(2)
		m.Box(0.4, 0.4, 0.22, s*0.55, s*0.55, h*1.2, main, sec)
		m.Rod(v3(s-0.4, 0.4, 0.22), v3(s-0.4, 0.4, 1.6), 0.05, 0.04, 6, c.Metal)
		m.Rod(v3(s-0.4, 0.4, 1.6), v3(0.6, 0.4, 1.6), 0.04, 0.04, 6, c.Metal)
		m.Rod(v3(0.9, 0.4, 1.6), v3(0.9, 0.4, 1.0), 0.01, 0.01, 4, dark)
		sfWindows(m, 0.4, 0.4, s*0.55, s*0.55, h*0.7, c)
	case BMarket:
		m.Begin(1)
		m.Box(in, in, 0.06, s-in, s-in, 0.4, main, main)
		m.Begin(2)
		m.Cylinder(cx, cy, 0.4, 0.12, s*0.42, 14, sec)
		m.Begin(3)
		m.Dome(cx, cy, 0.52, s*0.25, 0.5, 12, main)
		for i := 0; i < 3; i++ {
			a := float64(i) * 2 * math.Pi / 3
			x, y := cx+math.Cos(a)*s*0.33, cy+math.Sin(a)*s*0.33
			m.Rod(v3(x, y, 0.52), v3(x, y, 1.3), 0.03, 0.02, 5, c.Metal)
			m.Glow(c.Glow, v3(x-0.05, y, 1.3), v3(x+0.05, y, 1.3), v3(x, y, 1.42))
		}
	default:
		m.Begin(1)
		m.Box(in, in, 0.06, s-in, s-in, h, main, main.Scale(1.08))
		sfWindows(m, in, in, s-in, s-in, h*0.55, c)
		m.Begin(2)
		switch k {
		case BLumber, BMining, BMill:
			col := map[BKind]RGB{BLumber: hexc(0x4a3424), BMining: hexc(0x5aa0d0), BMill: hexc(0xc0a040)}[k]
			m.Cylinder(s-in-0.25, in+0.25, 0.06, h*1.8, 0.22, 10, sec)
			m.Dome(s-in-0.25, in+0.25, 0.06+h*1.8, 0.22, 0.12, 10, sec)
			m.Box(in+0.15, s-in-0.55, h, in+0.75, s-in-0.15, h+0.25, col, col.Scale(1.2))
		case BBarracks, BArchery:
			m.Box(in+0.3, in+0.3, h, s-in-0.3, s-in-0.3, h+0.3, sec, sec)
			for i := 0; i < 3; i++ {
				x := in + 0.4 + float64(i)*0.6
				m.Rod(v3(x, in, 0.06), v3(x, in, h+0.4), 0.04, 0.04, 6, acc)
			}
		case BStable, BSiege, BSpecA:
			m.Box(s*0.3, in-0.02, 0.06, s*0.7, in+0.02, h*0.85, dark, dark)
			m.Cylinder(s-in-0.3, s-in-0.3, h, h*1.2+0.2*float64(k-BStable), 0.12, 8, sec)
			m.Box(in+0.2, in+0.4, h, s*0.6, s-in-0.3, h+0.35, sec, sec.Scale(1.1))
		case BBlacksmith, BUniversity:
			m.Dome(cx, cy, h, s*0.3, s*0.25, 12, sec)
			m.Rod(v3(cx, cy, h+s*0.25), v3(cx, cy, h+s*0.25+0.5), 0.02, 0.01, 4, c.Metal)
			if k == BUniversity {
				m.Glow(c.Glow, v3(cx-0.1, cy, h+s*0.25+0.5), v3(cx+0.1, cy, h+s*0.25+0.5), v3(cx, cy, h+s*0.25+0.62))
			}
		case BTech:
			for i := 0; i < 4; i++ {
				a := float64(i)*math.Pi/2 + math.Pi/4
				x, y := cx+math.Cos(a)*s*0.28, cy+math.Sin(a)*s*0.28
				m.Rod(v3(x, y, h), v3(cx+math.Cos(a)*s*0.12, cy+math.Sin(a)*s*0.12, h+0.75), 0.06, 0.04, 6, sec)
			}
			m.Glow(c.Glow, v3(cx-0.2, cy, h+0.5), v3(cx+0.2, cy, h+0.5), v3(cx, cy, h+0.9))
			m.Glow(c.Glow, v3(cx, cy-0.2, h+0.5), v3(cx, cy+0.2, h+0.5), v3(cx, cy, h+0.9))
		case BMonastery:
			m.Frustum(cx, cy, h, 1.2, s*0.25, s*0.06, 8, sec)
			m.Glow(c.Glow, v3(cx-0.06, cy, h+1.2), v3(cx+0.06, cy, h+1.2), v3(cx, cy, h+1.45))
		}
	}
}

func sfPod(m *Mesh, cx, cy, z, r, h float64, main, sec RGB, c *SFBCtx) {
	m.Begin(1)
	m.SetMat(MatMetal)
	m.Cylinder(cx, cy, z, h*0.5, r, 12, main)
	m.Dome(cx, cy, z+h*0.5, r, h*0.6, 12, sec)
	m.Glow(c.Glow, v3(cx+r*0.7, cy-r*0.7, z+h*0.25), v3(cx+r*0.71, cy-r*0.4, z+h*0.25), v3(cx+r*0.71, cy-r*0.4, z+h*0.4), v3(cx+r*0.7, cy-r*0.7, z+h*0.4))
	m.Box(cx-r-0.05, cy-0.12, z, cx-r+0.12, cy+0.12, z+h*0.4, c.Dark, c.Dark)
}

func sfWindows(m *Mesh, x0, y0, x1, y1, z float64, c *SFBCtx) {
	g := c.Glow.Scale(0.85)
	w := 0.05
	m.Glow(g, v3(x1+0.005, y0+0.15, z), v3(x1+0.005, y1-0.15, z), v3(x1+0.005, y1-0.15, z+w), v3(x1+0.005, y0+0.15, z+w))
	m.Glow(g, v3(x0+0.15, y1+0.005, z), v3(x1-0.15, y1+0.005, z), v3(x1-0.15, y1+0.005, z+w), v3(x0+0.15, y1+0.005, z+w))
}

func sfFlag(m *Mesh, x, y, z float64, pc RGB) {
	m.Begin(4)
	m.SetMat(MatCloth)
	m.Face(pc, v3(x, y, z), v3(x+0.28, y-0.1, z-0.05), v3(x+0.28, y-0.1, z-0.22), v3(x, y, z-0.17))
	m.SetMat(MatMetal)
}

func sfTurret(m *Mesh, k BKind, c *SFBCtx) {
	s := c.S
	cx, cy := s/2, s/2
	m.Begin(1)
	m.SetMat(MatMetal)
	base := s * 0.42
	m.Frustum(cx, cy, 0, 0.45, base, base*0.75, 8, c.Main)
	m.Begin(2)
	m.Cylinder(cx, cy, 0.45, 0.12, base*0.6, 10, c.Sec)
	m.Begin(3)
	tz := 0.57
	switch k {
	case BDefInf:
		m.Sphere(cx, cy, tz+0.15, 0.2, 10, c.Main)
		for _, d := range []float64{-0.06, 0.06} {
			m.Rod(v3(cx+0.1, cy+d, tz+0.16), v3(cx+0.55, cy+d, tz+0.16), 0.025, 0.02, 6, c.Metal)
		}
	case BDefVeh:
		m.Box(cx-0.35, cy-0.3, tz, cx+0.3, cy+0.3, tz+0.35, c.Main, c.Main.Scale(1.1))
		m.Rod(v3(cx+0.2, cy, tz+0.18), v3(cx+1.1, cy, tz+0.18), 0.075, 0.06, 8, c.Metal)
		m.Rod(v3(cx+1.0, cy, tz+0.18), v3(cx+1.15, cy, tz+0.18), 0.09, 0.09, 8, c.Dark)
	case BDefAir:
		m.Box(cx-0.3, cy-0.35, tz, cx+0.25, cy+0.35, tz+0.25, c.Main, c.Main.Scale(1.1))
		for _, d := range []float64{-0.22, -0.08, 0.08, 0.22} {
			m.Rod(v3(cx, cy+d, tz+0.2), v3(cx+0.45, cy+d, tz+0.85), 0.04, 0.035, 6, c.Metal)
		}
		m.Rod(v3(cx-0.2, cy, tz+0.25), v3(cx-0.2, cy, tz+0.9), 0.015, 0.01, 4, c.Metal)
		m.Glow(c.Glow, v3(cx-0.32, cy, tz+0.9), v3(cx-0.08, cy, tz+0.9), v3(cx-0.2, cy, tz+1.0))
	}
	m.Glow(c.PC, v3(cx-base*0.75, cy-0.08, 0.3), v3(cx-base*0.75, cy+0.08, 0.3), v3(cx-base*0.75, cy+0.08, 0.38), v3(cx-base*0.75, cy-0.08, 0.38))
}

func bdaCurve(m *Mesh, p0, p1, p2 V3, r0, r1 float64, n int, col RGB) {
	prev := p0
	for i := 1; i <= n; i++ {
		t := float64(i) / float64(n)
		q := p0.Mul((1 - t) * (1 - t)).Add(p1.Mul(2 * (1 - t) * t)).Add(p2.Mul(t * t))
		ta := float64(i-1) / float64(n)
		m.Rod(prev, q, r0+(r1-r0)*ta, r0+(r1-r0)*t, 6, col)
		prev = q
	}
}

func bdaDish(m *Mesh, p, ax V3, r float64, col RGB) {
	a := ax.Norm()
	m.LatheAxis(p, a, r*0.45, [][2]float64{{0, r * 0.12}, {0.5, r * 0.6}, {1, r}}, 12, col, false)
	m.Rod(p.Add(a.Mul(r*0.1)), p.Add(a.Mul(r*0.7)), r*0.04, r*0.03, 4, col.Scale(0.7))
}

func bdaRing(m *Mesh, p, ax V3, r, w float64, col RGB, glow bool) {
	n0 := len(m.cur.F)
	m.LatheAxis(p.Sub(ax.Norm().Mul(w/2)), ax, w, [][2]float64{{0, r}, {1, r}}, 14, col, false)
	if glow {
		for i := n0; i < len(m.cur.F); i++ {
			m.cur.F[i].Glow = true
		}
	}
}

func bdaGlowFrom(m *Mesh, from int) {
	for i := from; i < len(m.cur.F); i++ {
		m.cur.F[i].Glow = true
	}
}

func bdaLattice(m *Mesh, p0, p1 V3, w float64, col RGB) {
	d := p1.Sub(p0)
	L := d.Len()
	dn := d.Norm()
	u := dn.Cross(v3(0, 0, 1))
	if u.Len() < 1e-3 {
		u = v3(0, 1, 0)
	}
	u = u.Norm()
	up := u.Cross(dn).Norm()
	off := []V3{u.Mul(w / 2), u.Mul(-w / 2), up.Mul(w * 0.8)}
	r := w * 0.09
	for _, o := range off {
		m.Rod(p0.Add(o), p1.Add(o), r, r, 4, col)
	}
	n := int(math.Max(2, math.Round(L/(w*1.3))))
	for i := 0; i < n; i++ {
		a := p0.Add(dn.Mul(L * float64(i) / float64(n)))
		b := p0.Add(dn.Mul(L * float64(i+1) / float64(n)))
		for k := 0; k < 3; k++ {
			m.Rod(a.Add(off[k]), b.Add(off[(k+1)%3]), r*0.6, r*0.6, 4, col.Scale(0.9))
		}
	}
}

func bdaFin(m *Mesh, a, b, cc V3, t float64, col RGB) {
	n := b.Sub(a).Cross(cc.Sub(a)).Norm().Mul(t / 2)
	A, B, C := a.Add(n), b.Add(n), cc.Add(n)
	A2, B2, C2 := a.Sub(n), b.Sub(n), cc.Sub(n)
	m.Face(col, A, B, C)
	m.Face(col, C2, B2, A2)
	m.Face(col.Scale(0.85), A, A2, B2, B)
	m.Face(col.Scale(0.85), B, B2, C2, C)
	m.Face(col.Scale(0.85), C, C2, A2, A)
}

func bdaTrunc(m *Mesh, x0, y0, x1, y1, z0, z1, in float64, side, top RGB) {
	A := [4]V3{v3(x0, y0, z0), v3(x1, y0, z0), v3(x1, y1, z0), v3(x0, y1, z0)}
	B := [4]V3{v3(x0+in, y0+in, z1), v3(x1-in, y0+in, z1), v3(x1-in, y1-in, z1), v3(x0+in, y1-in, z1)}
	m.Face(top, B[0], B[1], B[2], B[3])
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		m.Face(side, A[i], A[j], B[j], B[i])
	}
}

func bdaGlassX(m *Mesh, x, y0, y1, z0, z1 float64, col RGB) {
	o := m.SetMat(MatGlass)
	m.Face(col, v3(x+0.006, y0, z0), v3(x+0.006, y1, z0), v3(x+0.006, y1, z1), v3(x+0.006, y0, z1))
	m.SetMat(o)
}

func bdaGlassY(m *Mesh, y, x0, x1, z0, z1 float64, col RGB) {
	o := m.SetMat(MatGlass)
	m.Face(col, v3(x0, y+0.006, z0), v3(x1, y+0.006, z0), v3(x1, y+0.006, z1), v3(x0, y+0.006, z1))
	m.SetMat(o)
}

func bdaCrates(m *Mesh, x, y float64, n int, body, lid RGB) {
	for i := 0; i < n; i++ {
		dx := float64(i%2) * 0.22
		dy := float64(i/2%2) * 0.22
		z := float64(i/4) * 0.16
		m.Box(x+dx, y+dy, 0.06+z, x+dx+0.2, y+dy+0.2, 0.21+z, body, lid)
	}
}

func bdaFenceSq(m *Mesh, s, h float64, col RGB) {
	for i := 0; i <= 6; i++ {
		t := 0.15 + float64(i)/6*(s-0.3)
		for _, p := range [][2]float64{{t, 0.15}, {t, s - 0.15}, {0.15, t}, {s - 0.15, t}} {
			m.Rod(v3(p[0], p[1], 0.04), v3(p[0], p[1], h), 0.02, 0.02, 4, col)
		}
	}
	m.Box(0.15, 0.13, h-0.06, s-0.15, 0.17, h-0.02, col, col)
	m.Box(0.13, 0.15, h-0.06, 0.17, s-0.15, h-0.02, col, col)
	m.Box(0.15, s-0.17, h-0.06, s-0.15, s-0.13, h-0.02, col, col)
	m.Box(s-0.17, 0.15, h-0.06, s-0.13, s-0.15, h-0.02, col, col)
}

var (
	iloConc  = hexc(0x8c8c86)
	iloBlack = hexc(0x1a1a1a)
)

func iloPad(m *Mesh, s, in float64) {
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(in, in, 0, s-in, s-in, 0.08, iloConc.Scale(0.8), iloConc)
	m.SetMat(MatMetal)
}

func iloHazX(m *Mesh, c *SFBCtx, x, y0, y1, z, h float64) {
	bdaStripes(m, v3(x+0.006, y0, z), v3(0, 1, 0), v3(0, 0, 1), y1-y0, h, int(math.Max(4, (y1-y0)/0.12)), c.Acc, iloBlack)
}

func iloHazY(m *Mesh, c *SFBCtx, y, x0, x1, z, h float64) {
	bdaStripes(m, v3(x0, y+0.006, z), v3(1, 0, 0), v3(0, 0, 1), x1-x0, h, int(math.Max(4, (x1-x0)/0.12)), c.Acc, iloBlack)
}

func iloShed(m *Mesh, c *SFBCtx, x0, y0, x1, y1, z0, z1 float64) {
	m.Box(x0, y0, z0, x1, y1, z1, c.Main, c.Main.Scale(1.1))
	m.Box(x0-0.02, y0-0.02, z1, x1+0.02, y1+0.02, z1+0.05, c.Sec, c.Sec.Scale(1.15))
}

func iloEagle(m *Mesh, c *SFBCtx, x, y, z, s float64) {
	g := hexc(0xd8b040)
	m.Face(g, v3(x+0.1*s, y, z), v3(x-0.15*s, y-0.35*s, z), v3(x-0.05*s, y-0.35*s, z), v3(x+0.05*s, y-0.05*s, z))
	m.Face(g, v3(x+0.1*s, y, z), v3(x+0.05*s, y+0.05*s, z), v3(x-0.05*s, y+0.35*s, z), v3(x-0.15*s, y+0.35*s, z))
	m.Face(g, v3(x+0.2*s, y-0.05*s, z), v3(x+0.2*s, y+0.05*s, z), v3(x-0.1*s, y+0.05*s, z), v3(x-0.1*s, y-0.05*s, z))
}

func iloEagleX(m *Mesh, x, y, z, s float64) {
	g := hexc(0xd8b040)
	for _, d := range []float64{-1, 1} {
		m.Face(g, v3(x, y, z+0.02*s), v3(x, y+d*0.32*s, z+0.2*s), v3(x, y+d*0.36*s, z+0.1*s), v3(x, y+d*0.06*s, z-0.06*s))
	}
	m.Face(g, v3(x, y-0.05*s, z-0.16*s), v3(x, y+0.05*s, z-0.16*s), v3(x, y+0.05*s, z+0.12*s), v3(x, y-0.05*s, z+0.12*s))
	m.Face(g.Scale(1.15), v3(x+0.002, y-0.04*s, z+0.12*s), v3(x+0.002, y+0.04*s, z+0.12*s), v3(x+0.002, y, z+0.2*s))
}

func iloTankSilo(m *Mesh, c *SFBCtx, x, y, z, r, h float64) {
	m.Cylinder(x, y, z, h, r, 10, iloConc)
	m.Dome(x, y, z+h, r, r*0.45, 10, c.Main)
	m.Glow(hexc(0x50e040), v3(x+r*0.71, y-r*0.71+0.04, z+h*0.15), v3(x+r*0.71+0.005, y-r*0.71+0.14, z+h*0.15), v3(x+r*0.71+0.005, y-r*0.71+0.14, z+h*0.75), v3(x+r*0.71, y-r*0.71+0.04, z+h*0.75))
	m.LatheAxis(v3(x, y, z+h*0.8), v3(0, 0, 1), 0.06, [][2]float64{{0, r + 0.01}, {1, r + 0.01}}, 10, c.Acc, false)
}

func bdaIloBld(m *Mesh, k BKind, c *SFBCtx) bool {
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.08*a
	pc := c.PC
	switch k {
	case BTownCenter:
		iloPad(m, s, 0.06)
		m.Begin(1)
		iloShed(m, c, 0.4, 0.5, 2.9, 3.5, 0.08, 1.0*g)
		m.Box(0.5, 0.6, 1.05*g, 2.4, 2.4, 1.5*g, c.Sec, c.Sec.Scale(1.12))
		m.Face(c.Dark, v3(2.906, 1.2, 0.1), v3(2.906, 2.8, 0.1), v3(2.906, 2.8, 0.8*g), v3(2.906, 1.2, 0.8*g))
		iloHazX(m, c, 2.9, 1.2, 2.8, 0.8*g, 0.12)
		sfWindows(m, 0.4, 0.5, 2.9, 3.5, 0.55*g, c)
		iloEagle(m, c, 1.5, 1.5, 1.5*g+0.01, 1.4)
		m.Begin(2)
		m.Cylinder(1.0, 3.0, 1.05*g, 0.9*g, 0.22, 8, c.Main)
		m.Cylinder(1.0, 3.0, 1.95*g, 0.25, 0.32, 8, c.Sec)
		m.Glow(c.Glow, v3(0.7, 3.1, 2.0*g), v3(1.1, 3.31, 2.0*g), v3(1.1, 3.31, 2.0*g+0.12), v3(0.7, 3.1, 2.0*g+0.12))
		bdaDish(m, v3(2.0, 2.9, 1.5*g), v3(0.4, 0.3, 1), 0.45, c.Metal)
		for _, x := range []float64{0.7, 2.2} {
			m.Rod(v3(x, 0.8, 1.5*g), v3(x, 0.8, 2.3*g+0.2*a), 0.015, 0.01, 4, c.Metal)
		}
		m.Begin(3)
		bx, by := 3.3, 0.8
		m.Cylinder(bx, by, 0.08, 0.32, 0.42, 10, c.Sec)
		bdaRing(m, v3(bx, by, 0.3), v3(0, 0, 1), 0.425, 0.08, c.Acc, false)
		m.OBox(v3(bx-0.02, by+0.02, 0.58), v3(-0.35, 1, 0), 0.34, 0.24, 0.18, c.Acc.Scale(0.88), c.Acc)
		m.Glow(c.Glow.Scale(0.7), v3(bx+0.24, by-0.12, 0.55), v3(bx+0.24, by+0.1, 0.55), v3(bx+0.24, by+0.1, 0.7), v3(bx+0.24, by-0.12, 0.7))
		m.Box(bx-0.35, by-0.5, 0.42, bx+0.05, by-0.28, 0.72, iloConc.Scale(0.8), iloConc)
		p0, p1, p2 := v3(bx, by+0.1, 0.78), v3(3.0, 1.35, 2.85*g), v3(3.8, 2.85, 2.3*g)
		bdaLattice(m, p0, p1, 0.26, c.Acc)
		bdaLattice(m, p1, p2, 0.2, c.Acc)
		m.Sphere(p1.X, p1.Y, p1.Z+0.08, 0.14, 8, c.Sec)
		m.Rod(v3(bx+0.18, by-0.05, 0.72), p0.Add(p1.Sub(p0).Mul(0.55)), 0.06, 0.045, 6, c.Metal)
		hk := v3(p2.X, p2.Y, 1.15)
		m.Rod(p2, hk, 0.014, 0.014, 4, iloBlack)
		m.Box(hk.X-0.08, hk.Y-0.06, hk.Z-0.1, hk.X+0.08, hk.Y+0.06, hk.Z, c.Acc.Scale(0.8), c.Acc)
		m.Box(hk.X-0.3, hk.Y-0.15, hk.Z-0.36, hk.X+0.3, hk.Y+0.15, hk.Z-0.22, iloConc.Scale(0.9), iloConc)
		sfFlag(m, 1.0, 3.0, 2.2*g+0.4, pc)
		m.Rod(v3(1.0, 3.0, 2.2*g), v3(1.0, 3.0, 2.2*g+0.4), 0.015, 0.01, 4, c.Metal)
	case BHouse:
		iloPad(m, s, 0.1)
		m.Begin(1)
		m.Box(0.2, 0.2, 0.08, 1.8, 1.8, 0.35, iloConc, iloConc.Scale(1.1))
		iloHazX(m, c, 1.8, 0.3, 1.7, 0.1, 0.1)
		m.Begin(2)
		for _, q := range [][2]float64{{0.62, 0.62}, {1.38, 1.38}} {
			m.Lathe(q[0], q[1], 0.35, 1.5*g, [][2]float64{{0, 0.5}, {0.6, 0.35}, {1, 0.4}}, 12, hexc(0xa4a49c), false)
			m.LatheAxis(v3(q[0], q[1], 0.35+1.32*g), v3(0, 0, 1), 0.1, [][2]float64{{0, 0.385}, {1, 0.39}}, 12, c.Acc, false)
			m.LatheAxis(v3(q[0], q[1], 0.35+0.25), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.46}, {1, 0.455}}, 12, iloBlack, false)
			m.GlowDot(hexc(0xff3020), v3(q[0]+0.4, q[1], 0.35+1.5*g), 0.04)
		}
		m.Cylinder(0.5, 1.5, 0.35, 0.45, 0.22, 10, c.Sec)
		m.LatheAxis(v3(0.5, 1.5, 0.62), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.225}, {1, 0.225}}, 10, hexc(0x50b0ff), false)
		bdaGlowFrom(m, len(m.cur.F)-10)
		m.Begin(3)
		m.Rod(v3(0.65, 0.65, 0.6), v3(1.35, 1.35, 0.6), 0.05, 0.05, 6, c.Metal)
		m.Box(1.3, 0.3, 0.35, 1.7, 0.75, 0.7, c.Main, c.Main.Scale(1.1))
		m.Glow(hexc(0x50ff60), v3(1.705, 0.4, 0.5), v3(1.705, 0.65, 0.5), v3(1.705, 0.65, 0.58), v3(1.705, 0.4, 0.58))
		m.Face(pc, v3(0.3, 1.806, 0.15), v3(0.9, 1.806, 0.15), v3(0.9, 1.806, 0.3), v3(0.3, 1.806, 0.3))
	case BMining:
		iloPad(m, s, 0.02)
		tib := hexc(0x50e040)
		h := 0.85 * g
		m.Begin(1)
		iloShed(m, c, 0.08, 0.12, 1.05, 1.88, 0.08, h)
		m.SetMat(MatGrate)
		m.Face(c.Dark, v3(1.056, 0.5, 0.08), v3(1.056, 1.5, 0.08), v3(1.056, 1.5, 0.5*g), v3(1.056, 0.5, 0.5*g))
		m.SetMat(MatMetal)
		iloHazX(m, c, 1.05, 0.5, 1.5, 0.5*g, 0.08)
		bdaGlassX(m, 1.05, 0.2, 0.45, 0.45*g, 0.7*g, hexc(0x406878))
		bdaGlassY(m, 1.88, 0.2, 0.95, 0.5*g, 0.68*g, hexc(0x406878))
		m.Face(pc, v3(0.2, 1.886, 0.2), v3(0.95, 1.886, 0.2), v3(0.95, 1.886, 0.4), v3(0.2, 1.886, 0.4))
		m.SetMat(MatCut)
		m.Box(1.05, 0.22, 0.08, 1.96, 1.78, 0.13, iloConc.Scale(0.85), iloConc.Scale(0.95))
		for _, y := range []float64{0.22, 1.64} {
			m.Box(1.05, y, 0.13, 1.92, y+0.14, 0.36, iloConc.Scale(0.9), iloConc)
		}
		m.SetMat(MatMetal)
		iloHazY(m, c, 1.78, 1.1, 1.9, 0.14, 0.1)
		iloHazX(m, c, 1.96, 0.25, 1.75, 0.08, 0.05)
		m.SetMat(MatGrate)
		m.Face(hexc(0x2a302a), v3(1.25, 0.55, 0.135), v3(1.8, 0.55, 0.135), v3(1.8, 1.45, 0.135), v3(1.25, 1.45, 0.135))
		m.SetMat(MatMetal)
		for _, y := range []float64{0.6, 1.4} {
			m.Glow(tib.Scale(0.8), v3(1.27, y-0.02, 0.14), v3(1.78, y-0.02, 0.14), v3(1.78, y+0.02, 0.14), v3(1.27, y+0.02, 0.14))
		}
		m.Begin(2)
		for _, y := range []float64{0.29, 1.71} {
			m.Box(1.78, y-0.05, 0.36, 1.88, y+0.05, 1.0*g, c.Acc.Scale(0.85), c.Acc)
		}
		m.Box(1.76, 0.22, 1.0*g, 1.9, 1.78, 1.0*g+0.1, c.Acc.Scale(0.85), c.Acc)
		iloHazX(m, c, 1.9, 0.25, 1.75, 1.0*g, 0.1)
		m.Box(1.72, 0.85, 0.75*g, 1.92, 1.15, 1.0*g, c.Sec, c.Sec.Scale(1.1))
		m.Rod(v3(1.82, 1.0, 0.75*g), v3(1.82, 1.0, 0.5), 0.035, 0.03, 6, c.Metal)
		m.Loft([]float64{0.95, 1.5}, [][][2]float64{secShift(secRect(0.42, 0.24, 0.66*g), 1.0), secShift(secRect(0.36, 0.18, 0.36), 1.0)}, c.Sec, true)
		m.Glow(tib, v3(1.505, 0.86, 0.38), v3(1.505, 1.14, 0.38), v3(1.505, 1.14, 0.5), v3(1.505, 0.86, 0.5))
		tx, ty, tr, th := 0.5, 0.62, 0.3, 0.85*g
		m.Cylinder(tx, ty, h, th, tr, 10, iloConc.Scale(1.05))
		for _, an := range []float64{0, math.Pi / 4, math.Pi / 2} {
			d := v3(math.Cos(an), math.Sin(an), 0)
			t := v3(-d.Y, d.X, 0).Mul(0.05)
			p := v3(tx, ty, 0).Add(d.Mul(tr + 0.006))
			m.Glow(tib, p.Add(t.Mul(-1)).Add(v3(0, 0, h+0.12)), p.Add(t).Add(v3(0, 0, h+0.12)), p.Add(t).Add(v3(0, 0, h+th-0.12)), p.Add(t.Mul(-1)).Add(v3(0, 0, h+th-0.12)))
		}
		m.LatheAxis(v3(tx, ty, h+th-0.08), v3(0, 0, 1), 0.08, [][2]float64{{0, tr + 0.02}, {1, tr + 0.02}}, 10, c.Acc, false)
		m.Lathe(tx, ty, h+th, 0.3, [][2]float64{{0, tr}, {1, 0.1}}, 10, c.Main, true)
		iloTankSilo(m, c, 0.45, 1.45, h, 0.25, 0.45)
		m.Begin(3)
		m.Rod(v3(tx+0.25, ty+0.15, h+0.3), v3(0.98, 1.0, h+0.1), 0.05, 0.05, 6, c.Metal)
		for _, y := range []float64{1.05, 1.2} {
			m.Cylinder(0.2, y, h, 0.55+0.1*a, 0.06, 8, c.Sec)
		}
		sfFlag(m, tx, ty, h+th+0.75, pc)
		m.Rod(v3(tx, ty, h+th+0.25), v3(tx, ty, h+th+0.75), 0.012, 0.01, 4, c.Metal)
	case BLumber:
		iloPad(m, s, 0.1)
		m.Begin(1)
		m.Box(0.25, 0.25, 0.08, 0.85, 0.85, 0.4, c.Main, c.Main.Scale(1.1))
		m.Glow(c.Glow, v3(0.855, 0.35, 0.25), v3(0.855, 0.75, 0.25), v3(0.855, 0.75, 0.33), v3(0.855, 0.35, 0.33))
		for i, q := range [][2]float64{{1.3, 0.5}, {1.5, 1.2}, {0.8, 1.5}} {
			m.Box(q[0]-0.2, q[1]-0.2, 0.08, q[0]+0.2, q[1]+0.2, 0.25+0.08*float64(i), hexc(0x6a5a40), hexc(0x7a6a4a))
		}
		m.Begin(2)
		h := 1.8 * g
		for _, q := range [][2]float64{{0.45, 0.45}, {0.65, 0.45}, {0.45, 0.65}, {0.65, 0.65}} {
			m.Rod(v3(q[0], q[1], 0.4), v3(q[0], q[1], h), 0.02, 0.02, 4, c.Acc)
		}
		for z := 0.6; z < h; z += 0.3 {
			m.Rod(v3(0.45, 0.45, z), v3(0.65, 0.65, z+0.2), 0.012, 0.012, 4, c.Acc)
		}
		m.Box(0.35, 0.35, h, 1.75, 0.75, h+0.12, c.Acc.Scale(0.85), c.Acc)
		m.Box(-0.1, 0.38, h, 0.35, 0.72, h+0.25, iloConc.Scale(0.7), iloConc.Scale(0.8))
		m.Box(0.4, 0.4, h-0.25, 0.7, 0.7, h, c.Main, c.Main)
		m.Rod(v3(1.6, 0.55, h), v3(1.6, 0.55, 0.6), 0.008, 0.008, 4, iloBlack)
		sfFlag(m, 0.55, 0.55, h+0.5, pc)
	case BMill:
		iloPad(m, s, 0.15)
		m.Begin(1)
		iloTankSilo(m, c, 0.65, 0.7, 0.08, 0.42, 0.75*g)
		iloTankSilo(m, c, 1.35, 1.3, 0.08, 0.42, 0.75*g)
		m.Begin(2)
		m.Rod(v3(0.65, 0.7, 0.5), v3(1.35, 1.3, 0.5), 0.05, 0.05, 6, c.Metal)
		m.Face(pc, v3(1.77, 1.2, 0.2), v3(1.77, 1.4, 0.2), v3(1.77, 1.4, 0.35), v3(1.77, 1.2, 0.35))
	case BFarm:
		m.SetMat(MatGround)
		m.Box(0.05, 0.05, 0, s-0.05, s-0.05, 0.04, hexc(0x5a5a50), hexc(0x6a6a5e))
		m.SetMat(MatMetal)
		for i := 0; i < 4; i++ {
			y := 0.35 + float64(i)*0.62
			m.Box(0.25, y, 0.04, s-0.25, y+0.3, 0.12, iloConc, iloConc)
			m.SetMat(MatLeaf)
			m.Box(0.3, y+0.04, 0.12, s-0.3, y+0.26, 0.22, hexc(0x4a8a3a), hexc(0x6ab048))
			m.SetMat(MatMetal)
			n0 := len(m.cur.F)
			m.LatheAxis(v3(0.25, y+0.15, 0.12), v3(1, 0, 0), s-0.5, [][2]float64{{0, 0.17}, {1, 0.17}}, 8, hexc(0xa0d0e0), false)
			bdaAlpha(m, n0, 0.35)
		}
		m.Rod(v3(0.15, 0.15, 0), v3(0.15, 0.15, 0.6), 0.03, 0.03, 6, c.Metal)
		sfFlag(m, 0.15, 0.15, 0.6, pc)
	case BNursery:
		m.SetMat(MatGround)
		m.Box(0.1, 0.1, 0, s-0.1, s-0.1, 0.05, hexc(0x7a6a4a), hexc(0x8a7a52))
		m.SetMat(MatMetal)
		bdaFenceSq(m, s, 0.35, c.Metal)
		m.Begin(2)
		m.LatheAxis(v3(1.2, 1.9, 0.05), v3(1, 0, 0), 1.4, [][2]float64{{0, 0.6}, {1, 0.6}}, 12, c.Main, true)
		m.Box(1.15, 1.2, 0.05, 2.65, 2.6, 0.08, c.Dark, c.Dark)
		iloHazY(m, c, 2.5, 1.3, 2.5, 0.1, 0.06)
	case BDock:
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.1, 0.1, 0, s-0.1, s-0.1, 0.25, iloConc.Scale(0.8), iloConc)
		m.SetMat(MatMetal)
		iloHazX(m, c, s-0.1, 0.2, s-0.2, 0.12, 0.1)
		m.Begin(2)
		iloShed(m, c, 0.3, 0.3, 1.5, 1.6, 0.25, 0.95*g)
		m.Face(c.Dark, v3(1.506, 0.5, 0.25), v3(1.506, 1.4, 0.25), v3(1.506, 1.4, 0.8), v3(1.506, 0.5, 0.8))
		m.Rod(v3(2.4, 0.5, 0.25), v3(2.4, 0.5, 1.6), 0.05, 0.04, 6, c.Acc)
		m.Rod(v3(2.4, 0.5, 1.6), v3(2.4, 2.2, 1.6), 0.04, 0.04, 6, c.Acc)
		m.Rod(v3(2.4, 2.0, 1.6), v3(2.4, 2.0, 0.9), 0.01, 0.01, 4, iloBlack)
		sfFlag(m, 0.4, 0.4, 1.5, pc)
	case BBarracks:
		iloPad(m, s, 0.06)
		m.Begin(1)
		iloShed(m, c, 0.3, 0.3, 2.0, 2.2, 0.08, 1.0*g)
		sfWindows(m, 0.3, 0.3, 2.0, 2.2, 0.55*g, c)
		m.Face(c.Dark, v3(2.006, 1.0, 0.08), v3(2.006, 1.5, 0.08), v3(2.006, 1.5, 0.55), v3(2.006, 1.0, 0.55))
		iloHazX(m, c, 2.0, 0.95, 1.55, 0.55, 0.08)
		iloEagleX(m, 2.008, 1.25, 0.82*g, 1.0)
		m.Cylinder(2.05, 0.45, 0.08, 1.15*g, 0.2, 8, iloConc)
		m.Cylinder(2.05, 0.45, 0.08+1.15*g, 0.08, 0.26, 8, c.Sec)
		m.Glow(c.Glow.Scale(0.7), v3(2.25, 0.35, 0.95*g), v3(2.25, 0.55, 0.95*g), v3(2.25, 0.55, 1.08*g), v3(2.25, 0.35, 1.08*g))
		m.Face(pc, v3(2.006, 1.7, 0.6*g), v3(2.006, 2.1, 0.6*g), v3(2.006, 2.1, 0.9*g), v3(2.006, 1.7, 0.9*g))
		m.Begin(2)
		m.LatheAxis(v3(0.4, 2.55, 0.08), v3(1, 0, 0), 2.1, [][2]float64{{0, 0.38}, {1, 0.38}}, 10, c.Main.Scale(0.9), true)
		m.SetMat(MatCloth)
		for i := 0; i < 5; i++ {
			y := 0.6 + float64(i)*0.3
			m.Ellipsoid(v3(2.3, y-0.13, 0.15), v3(2.3, y+0.13, 0.15), 0.1, 6, hexc(0x9a8a60))
		}
		m.SetMat(MatMetal)
		m.Rod(v3(0.5, 0.5, 1.05*g), v3(0.5, 0.5, 2.0*g), 0.02, 0.015, 4, c.Metal)
		sfFlag(m, 0.5, 0.5, 2.0*g, pc)
		m.Rod(v3(1.7, 1.9, 1.05*g), v3(1.7, 1.9, 1.5*g), 0.012, 0.008, 4, c.Metal)
	case BStable, BSiege, BSpecB:
		iloPad(m, s, 0.04)
		big := k != BStable
		h := ternF(big, 1.5, 1.15) * g
		x1 := s - 0.5
		m.Begin(1)
		iloShed(m, c, 0.2, 0.25, x1, s-0.25, 0.08, h)
		m.Face(c.Dark, v3(x1+0.006, 0.6, 0.08), v3(x1+0.006, s-0.6, 0.08), v3(x1+0.006, s-0.6, h*0.75), v3(x1+0.006, 0.6, h*0.75))
		iloHazX(m, c, x1, 0.6, s-0.6, h*0.75, 0.15)
		iloHazX(m, c, x1, 0.6, s-0.6, 0.08, 0.1)
		if big {
			m.Face(c.Dark.Scale(1.3), v3(x1+0.007, 0.6, h*0.38), v3(x1+0.007, s-0.6, h*0.38), v3(x1+0.007, s-0.6, h*0.42), v3(x1+0.007, 0.6, h*0.42))
		}
		m.Box(x1, 0.4, 0.0, s-0.05, s-0.4, 0.09, iloConc.Scale(0.9), iloConc.Scale(1.05))
		for _, x := range []float64{0.6, 1.4, 2.2} {
			if x < x1-0.2 {
				m.Face(c.Main.Scale(0.85), v3(x, s-0.25, h*0.8), v3(x+0.25, s-0.25, h*0.8), v3(x+0.25, s+0.05-0.25+0.25, 0.08), v3(x, s-0.25+0.25, 0.08))
			}
		}
		m.Begin(2)
		m.SetMat(MatGlass)
		m.Face(hexc(0x6a9ab8), v3(0.4, s-0.23, h*0.62), v3(x1-0.3, s-0.23, h*0.62), v3(x1-0.3, s-0.23, h*0.78), v3(0.4, s-0.23, h*0.78))
		m.SetMat(MatGrate)
		for x := 0.5; x < x1-0.5; x += 0.6 {
			m.Face(hexc(0x3a3e3c), v3(x, s-0.23, 0.18), v3(x+0.35, s-0.23, 0.18), v3(x+0.35, s-0.23, 0.42), v3(x, s-0.23, 0.42))
			m.Box(x, 1.0, h+0.05, x+0.3, 1.4, h+0.2, iloConc.Scale(0.8), iloConc)
		}
		m.SetMat(MatMetal)
		m.Begin(3)
		iloEagleX(m, x1+0.012, s*0.5, h*0.88, 0.9)
		m.Begin(2)
		for _, y := range []float64{0.6, s - 0.6} {
			m.Box(0.3, y-0.04, h+0.05, x1-0.1, y+0.04, h+0.15, c.Acc.Scale(0.85), c.Acc)
		}
		m.Box(x1-0.8, 0.5, h+0.15, x1-0.6, s-0.5, h+0.28, c.Acc.Scale(0.85), c.Acc)
		for _, y := range []float64{0.9, 1.6} {
			m.Cylinder(0.5, y, h, 0.6+0.2*a, 0.1, 8, c.Sec)
		}
		m.Begin(3)
		gx, gh := x1+0.28, h*0.92
		for _, y := range []float64{0.3, s - 0.3} {
			m.Box(gx-0.06, y-0.06, 0.08, gx+0.06, y+0.06, gh, c.Acc.Scale(0.85), c.Acc)
			m.Rod(v3(gx, y, gh*0.55), v3(x1+0.01, y, gh*0.85), 0.03, 0.03, 4, c.Acc.Scale(0.8))
		}
		m.Box(gx-0.08, 0.24, gh, gx+0.08, s-0.24, gh+0.14, c.Acc.Scale(0.85), c.Acc)
		iloHazX(m, c, gx+0.08, 0.3, s-0.3, gh, 0.14)
		ty := s * 0.42
		m.Box(gx-0.13, ty-0.16, gh-0.12, gx+0.13, ty+0.16, gh, c.Sec, c.Sec.Scale(1.1))
		m.Rod(v3(gx, ty, gh-0.12), v3(gx, ty, gh*0.42), 0.01, 0.01, 4, iloBlack)
		m.Box(gx-0.07, ty-0.07, gh*0.42-0.08, gx+0.07, ty+0.07, gh*0.42, c.Acc.Scale(0.8), c.Acc)
		if k == BSpecB {
			iloTankSilo(m, c, 1.0, s-0.9, h+0.05, 0.3, 0.6)
			iloTankSilo(m, c, 1.8, s-0.9, h+0.05, 0.3, 0.6)
			for _, x := range []float64{0.9, 2.4} {
				m.Rod(v3(x, 0.3, h), v3(x, 0.3, h+1.0), 0.05, 0.05, 4, c.Acc)
				m.Rod(v3(x, s-0.3, h), v3(x, s-0.3, h+1.0), 0.05, 0.05, 4, c.Acc)
				m.Rod(v3(x, 0.3, h+1.0), v3(x, s-0.3, h+1.0), 0.06, 0.06, 4, c.Acc)
			}
			iloEagle(m, c, 2.6, 1.2, h+0.16, 1.2)
		}
		sfFlag(m, 0.5, 0.9, h+0.8+0.2*a, pc)
	case BAirbase:
		m.Begin(0)
		m.SetMat(MatCut)
		m.Box(0.06, 0.06, 0, s-0.06, s-0.06, 0.1, iloConc.Scale(0.75), iloConc.Scale(0.9))
		m.SetMat(MatMetal)
		m.Begin(1)
		for i, q := range [][2]float64{{1.0, 1.0}, {1.0, 2.75}, {2.75, 2.75}} {
			m.SetMat(MatCut)
			m.Lathe(q[0], q[1], 0.1, 0.12, [][2]float64{{0, 0.76}, {1, 0.68}}, 8, iloConc.Scale(0.95), true)
			m.SetMat(MatMetal)
			m.Cylinder(q[0], q[1], 0.22, 0.02, 0.62, 14, hexc(0x5a5c58))
			bdaRing(m, v3(q[0], q[1], 0.235), v3(0, 0, 1), 0.54, 0.02, c.Acc, false)
			hz := 0.244
			m.Face(c.Acc, v3(q[0]-0.2, q[1]-0.2, hz), v3(q[0]-0.14, q[1]-0.2, hz), v3(q[0]-0.14, q[1]+0.2, hz), v3(q[0]-0.2, q[1]+0.2, hz))
			m.Face(c.Acc, v3(q[0]+0.14, q[1]-0.2, hz), v3(q[0]+0.2, q[1]-0.2, hz), v3(q[0]+0.2, q[1]+0.2, hz), v3(q[0]+0.14, q[1]+0.2, hz))
			m.Face(c.Acc, v3(q[0]-0.14, q[1]-0.03, hz+0.001), v3(q[0]+0.14, q[1]-0.03, hz+0.001), v3(q[0]+0.14, q[1]+0.03, hz+0.001), v3(q[0]-0.14, q[1]+0.03, hz+0.001))
			for j := 0; j < 8; j++ {
				an := float64(j)*math.Pi/4 + math.Pi/8
				m.GlowDot(hexc(0x60ff60), v3(q[0]+math.Cos(an)*0.7, q[1]+math.Sin(an)*0.7, 0.23), 0.025)
			}
			bx, by := q[0]-0.62, q[1]+ternF(i == 1, -0.45, 0.45)
			m.Begin(2)
			m.Box(bx-0.08, by-0.08, 0.1, bx+0.08, by+0.08, 0.6, c.Sec, c.Sec.Scale(1.1))
			j0 := v3(bx, by, 0.6)
			j1 := v3(q[0]-0.15, q[1]+(by-q[1])*0.4, 0.75)
			m.Rod(j0, j1, 0.04, 0.035, 5, c.Acc)
			m.Rod(j1, j1.Add(v3(0.05, 0, -0.35)), 0.012, 0.012, 4, iloBlack)
			m.Begin(1)
		}
		for i := 0; i < 6; i++ {
			m.GlowDot(hexc(0xffd040), v3(2.2+float64(i)*0.27, 1.75, 0.12), 0.02)
		}
		m.Begin(2)
		iloShed(m, c, 2.1, 0.35, 3.6, 1.35, 0.1, 0.55*g)
		bdaGlassX(m, 3.6, 0.5, 1.2, 0.3*g, 0.45*g, hexc(0x406878))
		bdaGlassY(m, 1.35, 2.25, 3.45, 0.3*g, 0.45*g, hexc(0x406878))
		m.Face(pc, v3(3.606, 0.5, 0.12), v3(3.606, 1.2, 0.12), v3(3.606, 1.2, 0.25), v3(3.606, 0.5, 0.25))
		tz := 0.6*g + 1.0*g
		m.Cylinder(2.55, 0.85, 0.6*g, 1.0*g, 0.18, 8, iloConc)
		m.Frustum(2.55, 0.85, tz, 0.08, 0.24, 0.3, 8, c.Sec)
		m.SetMat(MatGlass)
		m.Frustum(2.55, 0.85, tz+0.08, 0.26, 0.28, 0.36, 8, hexc(0x406878))
		m.SetMat(MatMetal)
		m.Cylinder(2.55, 0.85, tz+0.34, 0.06, 0.38, 8, c.Sec)
		rot := float64(c.Variant) * 0.4
		m.Rod(v3(2.55, 0.85, tz+0.4), v3(2.55, 0.85, tz+0.6), 0.02, 0.02, 4, c.Metal)
		m.OBox(v3(2.55, 0.85, tz+0.64), v3(math.Cos(rot), math.Sin(rot), 0), 0.03, 0.28, 0.05, c.Metal, c.Metal.Scale(1.1))
		for _, x := range []float64{3.0, 3.4} {
			m.LatheAxis(v3(x, 1.6, 0.3), v3(0, 1, 0), 0.75, [][2]float64{{0, 0.15}, {0.1, 0.18}, {0.9, 0.18}, {1, 0.15}}, 10, hexc(0xb0b0a8), true)
		}
		iloEagle(m, c, 2.85, 0.85, 0.56*g+0.06, 0.9)
		sfFlag(m, 2.55, 0.85, tz+1.1, pc)
		m.Rod(v3(2.55, 0.85, tz+0.6), v3(2.55, 0.85, tz+1.1), 0.012, 0.01, 4, c.Metal)
	case BBlacksmith:
		iloPad(m, s, 0.05)
		h := 0.85 * g
		m.Begin(1)
		m.SetMat(MatCut)
		m.Loft([]float64{0.3, 1.85, 2.45}, [][][2]float64{secShift(secRect(2.3, h, 0.08), 1.45), secShift(secRect(2.3, h, 0.08), 1.45), secShift(secRect(2.3, h*0.32, 0.08), 1.45)}, iloConc, true)
		m.SetMat(MatMetal)
		m.Face(c.Main, v3(1.86, 0.32, h+0.004), v3(1.86, 2.58, h+0.004), v3(2.0, 2.58, h*0.85+0.004), v3(2.0, 0.32, h*0.85+0.004))
		m.Face(pc, v3(0.4, 2.606, 0.45*g), v3(1.6, 2.606, 0.45*g), v3(1.6, 2.606, 0.6*g), v3(0.4, 2.606, 0.6*g))
		bdaGlassY(m, 2.6, 0.4, 1.6, 0.25*g, 0.38*g, hexc(0x406878))
		iloShed(m, c, 2.3, 1.05, 2.68, 1.85, 0.08, 0.55*g)
		m.SetMat(MatGrate)
		m.Face(c.Dark, v3(2.686, 1.15, 0.08), v3(2.686, 1.75, 0.08), v3(2.686, 1.75, 0.4*g), v3(2.686, 1.15, 0.4*g))
		m.SetMat(MatMetal)
		iloHazX(m, c, 2.68, 1.15, 1.75, 0.4*g, 0.06)
		iloEagleX(m, 2.69, 1.45, 0.5*g, 0.45)
		m.Begin(2)
		iloShed(m, c, 0.5, 0.75, 1.65, 2.15, h, h+0.2)
		m.SetMat(MatGlass)
		m.GableX(0.55, 0.8, 1.6, 2.1, h+0.25, 0.32, 0.02, hexc(0x5a8090), c.Main)
		m.SetMat(MatMetal)
		px, py := 1.35, 0.55
		m.Cylinder(px, py, h, 0.1, 0.18, 8, c.Sec)
		m.OBox(v3(px, py, h+0.2), v3(1, 0.2, 0), 0.2, 0.13, 0.1, c.Main, c.Main.Scale(1.1))
		b0 := v3(px+0.15, py+0.03, h+0.2)
		bd := v3(1, 0.2, 0).Norm()
		m.Rod(b0, b0.Add(bd.Mul(0.6)), 0.035, 0.03, 6, iloBlack)
		for i := 0; i < 3; i++ {
			p := b0.Add(bd.Mul(0.18 + float64(i)*0.13))
			m.LatheAxis(p, bd, 0.04, [][2]float64{{0, 0.05}, {1, 0.05}}, 8, c.Glow, false)
			bdaGlowFrom(m, len(m.cur.F)-8)
		}
		m.SetMat(MatGrate)
		m.Box(0.45, 2.25, h, 0.85, 2.5, h+0.12, c.Sec, c.Sec.Scale(1.2))
		m.SetMat(MatMetal)
		m.Begin(3)
		bdaCrates(m, 2.5, 0.25, 6, c.Main.Scale(0.85), c.Acc)
		bdaCrates(m, 0.35, 2.65, 3, c.Main.Scale(0.8), c.Main.Scale(1.1))
		for i := 0; i < 4; i++ {
			y := 2.1 + float64(i)*0.15
			m.Rod(v3(2.55, y, 0.08), v3(2.6, y, 0.45), 0.018, 0.015, 4, iloBlack)
		}
		m.Box(2.5, 2.05, 0.38, 2.65, 2.6, 0.42, c.Sec, c.Sec)
		sfFlag(m, 0.5, 0.5, h+0.85, pc)
		m.Rod(v3(0.5, 0.5, h), v3(0.5, 0.5, h+0.85), 0.012, 0.01, 4, c.Metal)
	case BUniversity:
		iloPad(m, s, 0.05)
		lt := hexc(0xc8ccc8)
		cx, cy := 1.3, 1.45
		m.Begin(1)
		m.SetMat(MatPanel)
		m.Lathe(cx, cy, 0.08, 0.55*g, [][2]float64{{0, 1.15}, {1, 1.1}}, 8, lt, true)
		m.Lathe(cx, cy, 0.08+0.55*g, 0.38*g, [][2]float64{{0, 0.88}, {1, 0.84}}, 8, lt.Scale(1.04), true)
		m.SetMat(MatMetal)
		for i, z := range []float64{0.3 * g, 0.08 + 0.55*g + 0.18*g} {
			r := []float64{1.112, 0.862}[i]
			m.LatheAxis(v3(cx, cy, z), v3(0, 0, 1), 0.07, [][2]float64{{0, r - float64(i)*0.0}, {1, r - 0.006}}, 8, c.Glow, false)
			bdaGlowFrom(m, len(m.cur.F)-8)
		}
		m.Box(cx+0.95, cy-0.3, 0.08, cx+1.3, cy+0.3, 0.42*g, lt.Scale(0.95), lt)
		bdaGlassX(m, cx+1.3, cy-0.22, cy+0.22, 0.1, 0.36*g, hexc(0x406878))
		iloHazX(m, c, cx+1.3, cy-0.3, cy+0.3, 0.42*g-0.06, 0.06)
		m.Begin(2)
		dz := 0.08 + 0.93*g
		n0 := len(m.cur.F)
		m.SetMat(MatGlass)
		m.Dome(cx, cy, dz, 0.74, 0.62, 12, hexc(0x80b8d8))
		m.SetMat(MatMetal)
		bdaAlpha(m, n0, 0.8)
		for i := 0; i < 6; i++ {
			an := float64(i) * math.Pi / 3
			d := v3(math.Cos(an), math.Sin(an), 0)
			bdaCurve(m, v3(cx, cy, dz).Add(d.Mul(0.75)), v3(cx, cy, dz+0.62).Add(d.Mul(0.75)), v3(cx, cy, dz+0.64), 0.022, 0.018, 3, c.Metal)
		}
		m.Cylinder(cx, cy, dz+0.6, 0.12, 0.12, 8, c.Sec)
		m.GlowDot(hexc(0xff3020), v3(cx, cy, dz+0.76), 0.035)
		iloShed(m, c, 2.15, 0.2, 2.9, 0.95, 0.08, 0.45*g)
		m.Face(pc, v3(2.906, 0.3, 0.15), v3(2.906, 0.85, 0.15), v3(2.906, 0.85, 0.3), v3(2.906, 0.3, 0.3))
		m.SetMat(MatGlass)
		for i := 0; i < 3; i++ {
			x := 2.22 + float64(i)*0.23
			m.Face(hexc(0x283c64), v3(x, 0.28, 0.45*g+0.06), v3(x+0.2, 0.28, 0.45*g+0.06), v3(x+0.2, 0.88, 0.45*g+0.2), v3(x, 0.88, 0.45*g+0.2))
		}
		m.SetMat(MatMetal)
		m.Begin(3)
		ax, ay := 0.5, 0.55
		at := 2.1*g + 0.25*a
		m.Box(ax-0.2, ay-0.2, 0.08, ax+0.2, ay+0.2, 0.3, c.Sec, c.Sec.Scale(1.1))
		m.Rod(v3(ax, ay, 0.3), v3(ax, ay, at), 0.06, 0.025, 6, c.Metal)
		bdaRing(m, v3(ax, ay, at*0.78), v3(0.3, 0.2, 1), 0.28, 0.04, c.Glow, true)
		bdaRing(m, v3(ax, ay, at*0.62), v3(-0.2, 0.3, 1), 0.2, 0.03, c.Metal, false)
		m.GlowDot(hexc(0xff3020), v3(ax, ay, at), 0.04)
		bdaDish(m, v3(2.5, 2.45, 0.08), v3(0.4, 0.3, 1), 0.3, c.Metal)
		sfFlag(m, 0.5, 2.5, 1.7*g, pc)
		m.Rod(v3(0.5, 2.5, 0.08), v3(0.5, 2.5, 1.7*g), 0.012, 0.01, 4, c.Metal)
	case BMarket:
		iloPad(m, s, 0.06)
		m.Begin(1)
		m.Box(0.4, 0.4, 0.08, 3.6, 3.6, 0.45, c.Main, c.Main.Scale(1.1))
		iloHazX(m, c, 3.6, 0.6, 3.4, 0.1, 0.1)
		m.Box(2.8, 2.6, 0.45, 3.5, 3.5, 0.9*g, c.Sec, c.Sec.Scale(1.1))
		m.Begin(2)
		m.Cylinder(1.8, 1.8, 0.45, 0.5*g, 0.35, 10, iloConc)
		m.Cylinder(1.8, 1.8, 0.45+0.5*g, 0.15, 0.5, 10, c.Sec)
		bdaDish(m, v3(1.8, 1.8, 0.7+0.5*g), v3(0.35, 0.25, 1), 1.55, hexc(0xc8ccc8))
		m.GlowDot(c.Glow, v3(1.8+0.35*0.75, 1.8+0.25*0.75, 1.75+0.5*g), 0.07)
		m.Begin(3)
		bdaDish(m, v3(3.15, 0.8, 0.45), v3(0.5, -0.2, 1), 0.4, c.Metal)
		bdaDish(m, v3(0.8, 3.15, 0.45), v3(-0.2, 0.5, 1), 0.4, c.Metal)
		sfFlag(m, 3.15, 3.05, 1.5*g, pc)
		m.Rod(v3(3.15, 3.05, 0.9*g), v3(3.15, 3.05, 1.5*g), 0.012, 0.01, 4, c.Metal)
	case BCastle:
		iloPad(m, s, 0.04)
		bz := 0.7 * g
		m.Begin(1)
		m.SetMat(MatCut)
		bdaTrunc(m, 0.3, 0.3, s-0.3, s-0.3, 0.08, bz, 0.22, iloConc, iloConc.Scale(1.05))
		m.SetMat(MatMetal)
		m.Box(0.5, 0.5, bz, s-0.5, s-0.5, bz+0.05, c.Sec, c.Sec.Scale(1.1))
		iloHazX(m, c, s-0.3, 0.6, s-0.6, 0.08, 0.08)
		iloShed(m, c, s-0.42, 1.45, s-0.12, 2.35, 0.08, 0.5*g)
		m.SetMat(MatGrate)
		m.Face(c.Dark, v3(s-0.114, 1.55, 0.08), v3(s-0.114, 2.25, 0.08), v3(s-0.114, 2.25, 0.38*g), v3(s-0.114, 1.55, 0.38*g))
		m.SetMat(MatMetal)
		iloHazX(m, c, s-0.12, 1.55, 2.25, 0.38*g, 0.06)
		m.Begin(2)
		wz := bz + 0.05
		iloShed(m, c, 0.7, 0.75, 2.3, 2.35, wz, wz+0.6*g)
		bdaGlassX(m, 2.3, 0.85, 2.25, wz+0.3*g, wz+0.48*g, hexc(0x406878))
		bdaGlassY(m, 2.35, 0.8, 2.2, wz+0.3*g, wz+0.48*g, hexc(0x406878))
		m.Face(pc, v3(2.306, 0.9, wz+0.06), v3(2.306, 2.2, wz+0.06), v3(2.306, 2.2, wz+0.2), v3(2.306, 0.9, wz+0.2))
		m.Face(pc, v3(0.85, 2.356, wz+0.06), v3(2.15, 2.356, wz+0.06), v3(2.15, 2.356, wz+0.2), v3(0.85, 2.356, wz+0.2))
		iloEagle(m, c, 1.15, 1.2, wz+0.6*g+0.06, 1.1)
		rot := float64(c.Variant) * 0.3
		rz := wz + 0.6*g + 0.05
		m.Cylinder(1.8, 1.9, rz, 0.3, 0.1, 8, c.Metal)
		rd := v3(math.Cos(rot), math.Sin(rot), 0)
		m.OBox(v3(1.8, 1.9, rz+0.42), rd, 0.05, 0.55, 0.13, hexc(0xc8ccc8), hexc(0xd8dcd8))
		m.OBox(v3(1.8, 1.9, rz+0.42).Add(rd.Mul(-0.08)), rd, 0.04, 0.12, 0.1, c.Sec, c.Sec)
		dx, dy := s-0.95, s-0.95
		m.Cylinder(dx, dy, bz, 0.35, 0.42, 10, iloConc.Scale(1.05))
		m.LatheAxis(v3(dx, dy, bz+0.3), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.43}, {1, 0.43}}, 10, c.Acc, false)
		m.SetMat(MatCeramic)
		m.Sphere(dx, dy, bz+0.35+0.5, 0.6, 10, hexc(0xe6e8e4))
		m.SetMat(MatMetal)
		for _, z := range []float64{0.62, 0.95} {
			r := math.Sqrt(math.Max(0, 0.36-(z-0.5)*(z-0.5)))
			m.LatheAxis(v3(dx, dy, bz+0.35+z-0.01), v3(0, 0, 1), 0.02, [][2]float64{{0, r + 0.005}, {1, r + 0.005}}, 10, hexc(0xb8bcb8), false)
		}
		m.GlowDot(hexc(0xff3020), v3(dx, dy, bz+0.35+1.12), 0.035)
		m.Begin(3)
		at := 2.5*g + 0.3*a
		for _, q := range [][2]float64{{0.55, 0.55}, {0.85, 0.55}, {0.55, 0.85}, {0.85, 0.85}} {
			m.Rod(v3(q[0], q[1], bz), v3(0.7+(q[0]-0.7)*0.25, 0.7+(q[1]-0.7)*0.25, at), 0.022, 0.012, 4, c.Metal)
		}
		for z := bz + 0.3; z < at-0.3; z += 0.35 {
			t := (z - bz) / (at - bz)
			w := 0.15 * (1 - t*0.75)
			m.Rod(v3(0.7-w, 0.7-w, z), v3(0.7+w, 0.7-w, z+0.25), 0.01, 0.01, 4, c.Metal)
			m.Rod(v3(0.7+w, 0.7-w, z), v3(0.7+w, 0.7+w, z+0.25), 0.01, 0.01, 4, c.Metal)
		}
		m.GlowDot(hexc(0xff3020), v3(0.7, 0.7, at), 0.04)
		for _, q := range [][2]float64{{s - 0.65, 0.65}, {0.65, s - 0.65}} {
			m.Cylinder(q[0], q[1], bz, 0.14, 0.2, 8, c.Main)
			m.OBox(v3(q[0], q[1], bz+0.22), v3(1, 0.4, 0), 0.14, 0.1, 0.08, c.Main.Scale(1.05), c.Main.Scale(1.15))
			for _, e := range []float64{-0.04, 0.04} {
				m.Rod(v3(q[0]+0.1, q[1]+e, bz+0.22), v3(q[0]+0.5, q[1]+0.16+e, bz+0.24), 0.022, 0.02, 5, iloBlack)
			}
		}
		sfFlag(m, 0.7, 0.7, at+0.05, pc)
	case BTower:
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.1, 0.1, 0, 0.9, 0.9, 0.2, iloConc.Scale(0.85), iloConc)
		m.SetMat(MatMetal)
		m.Cylinder(0.5, 0.5, 0.2, 0.9, 0.16, 8, c.Main)
		m.Begin(2)
		b := v3(0.45, 0.5, 1.2)
		m.LatheAxis(b, v3(1, 0.3, 0.1), 0.55, [][2]float64{{0, 0.1}, {0.4, 0.2}, {1, 0.42}}, 12, c.Main.Scale(1.1), false)
		for i, r := range []float64{0.34, 0.22, 0.12} {
			m.LatheAxis(b.Add(v3(1, 0.3, 0.1).Norm().Mul(0.45-float64(i)*0.12)), v3(1, 0.3, 0.1), 0.02, [][2]float64{{0, r}, {1, r}}, 12, hexc(0x3a78b8).Scale(1+0.2*float64(i)), false)
		}
		m.GlowDot(hexc(0x90e0ff), b.Add(v3(0.2, 0.06, 0.02)), 0.07)
		iloHazX(m, c, 0.9, 0.1, 0.9, 0.02, 0.1)
		m.Face(pc, v3(0.5, 0.661, 0.5), v3(0.6, 0.65, 0.5), v3(0.6, 0.65, 0.7), v3(0.5, 0.661, 0.7))
	case BDefInf:
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.15, 0.15, 0, 0.85, 0.85, 0.15, iloConc.Scale(0.85), iloConc)
		m.SetMat(MatMetal)
		h := 1.7 + 0.1*a
		for _, q := range [][2]float64{{0.25, 0.25}, {0.75, 0.25}, {0.25, 0.75}, {0.75, 0.75}} {
			m.Rod(v3(q[0], q[1], 0.15), v3(0.5+(q[0]-0.5)*0.6, 0.5+(q[1]-0.5)*0.6, h), 0.025, 0.02, 4, c.Sec)
		}
		for z := 0.4; z < h-0.2; z += 0.35 {
			w := 0.25 - (z-0.15)/(h-0.15)*0.1
			m.Rod(v3(0.5-w, 0.5-w, z), v3(0.5+w, 0.5-w, z+0.25), 0.012, 0.012, 4, c.Sec)
			m.Rod(v3(0.5+w, 0.5-w, z), v3(0.5+w, 0.5+w, z+0.25), 0.012, 0.012, 4, c.Sec)
		}
		m.Begin(2)
		m.Box(0.25, 0.25, h, 0.75, 0.75, h+0.06, c.Main, c.Main)
		m.OBox(v3(0.5, 0.5, h+0.2), v3(1, 0.3, 0), 0.18, 0.15, 0.13, c.Main, c.Main.Scale(1.1))
		for _, e := range []float64{-0.06, 0.06} {
			m.Rod(v3(0.62, 0.5+e, h+0.2), v3(1.05, 0.62+e, h+0.2), 0.02, 0.018, 5, iloBlack)
		}
		m.Cylinder(0.4, 0.62, h+0.33, 0.08, 0.06, 6, c.Metal)
		m.GlowDot(hexc(0xfff0b0), v3(0.46, 0.66, h+0.37), 0.04)
		m.Face(c.Acc, v3(0.751, 0.3, h), v3(0.751, 0.7, h), v3(0.751, 0.7, h+0.06), v3(0.751, 0.3, h+0.06))
		m.Face(pc, v3(0.68, 0.36, h+0.15), v3(0.68, 0.64, h+0.15), v3(0.68, 0.64, h+0.22), v3(0.68, 0.36, h+0.22))
	case BDefVeh:
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.08, 0.08, 0, 1.92, 1.92, 0.14, iloConc.Scale(0.8), iloConc.Scale(0.95))
		m.Lathe(1, 1, 0.14, 0.38, [][2]float64{{0, 0.92}, {0.7, 0.86}, {1, 0.74}}, 8, iloConc, true)
		m.SetMat(MatMetal)
		iloHazX(m, c, 1.92, 0.2, 1.8, 0.02, 0.1)
		iloHazY(m, c, 1.92, 0.2, 1.8, 0.02, 0.1)
		m.Begin(2)
		m.Cylinder(1, 1, 0.52, 0.1, 0.6, 10, c.Sec)
		tz := 0.62
		m.Loft([]float64{0.38, 0.52, 1.22, 1.5}, [][][2]float64{secShift(secOct(0.8, 0.4, tz, 0.08), 1), secShift(secOct(0.94, 0.5, tz, 0.1), 1), secShift(secOct(0.94, 0.48, tz, 0.1), 1), secShift(secOct(0.62, 0.22, tz+0.06, 0.05), 1)}, c.Main, true)
		m.Box(1.4, 0.84, tz+0.12, 1.52, 1.16, tz+0.4, c.Main.Scale(0.85), c.Main)
		m.Begin(3)
		b0 := v3(1.48, 1, tz+0.27)
		m.Rod(b0, b0.Add(v3(0.85, 0, 0.02)), 0.08, 0.068, 8, c.Sec)
		m.Rod(b0.Add(v3(0.78, 0, 0.02)), b0.Add(v3(1.0, 0, 0.02)), 0.115, 0.115, 8, iloBlack)
		m.Cylinder(0.75, 0.82, tz+0.48, 0.07, 0.13, 8, c.Main.Scale(0.9))
		m.Cylinder(0.72, 1.2, tz+0.48, 0.16, 0.05, 6, c.Metal)
		for _, d := range []float64{-1, 1} {
			y := 1 + d*0.472
			m.Face(pc, v3(0.6, y, tz+0.14), v3(1.15, y, tz+0.14), v3(1.15, y, tz+0.34), v3(0.6, y, tz+0.34))
		}
		bdaStripes(m, v3(0.5, 0.529, tz+0.02), v3(1, 0, 0), v3(0, 0, 1), 0.7, 0.08, 5, c.Acc, iloBlack)
	case BDefAir:
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.12, 0.12, 0, 1.88, 1.88, 0.28, iloConc.Scale(0.85), iloConc)
		m.SetMat(MatMetal)
		iloHazX(m, c, 1.88, 0.25, 1.75, 0.05, 0.1)
		m.Box(0.3, 0.3, 0.28, 1.7, 1.7, 0.36, c.Sec, c.Sec.Scale(1.1))
		m.Face(pc, v3(1.701, 0.35, 0.29), v3(1.701, 1.65, 0.29), v3(1.701, 1.65, 0.35), v3(1.701, 0.35, 0.35))
		m.Face(pc, v3(0.35, 1.701, 0.29), v3(1.65, 1.701, 0.29), v3(1.65, 1.701, 0.35), v3(0.35, 1.701, 0.35))
		m.Begin(2)
		for i := 0; i < 3; i++ {
			an := float64(i)*2*math.Pi/3 + 0.35
			x, y := 1+math.Cos(an)*0.52, 1+math.Sin(an)*0.52
			m.Cylinder(x, y, 0.36, 0.14, 0.26, 8, c.Main.Scale(0.9))
			m.OBox(v3(x, y, 0.66), v3(1, 0.3, 0), 0.24, 0.2, 0.16, c.Main, c.Main.Scale(1.1))
			m.Face(pc, v3(x-0.14, y-0.12, 0.825), v3(x+0.14, y-0.04, 0.825), v3(x+0.11, y+0.08, 0.825), v3(x-0.17, y, 0.825))
			for _, e := range []float64{-0.1, 0.1} {
				p := v3(x+0.14, y+e, 0.72)
				m.Rod(p, p.Add(v3(0.5, 0.15, 0.66)), 0.038, 0.03, 5, iloBlack)
			}
		}
		m.Begin(3)
		m.Rod(v3(1, 1, 0.36), v3(1, 1, 1.0), 0.03, 0.025, 5, c.Metal)
		rot := float64(c.Variant) * 0.5
		m.OBox(v3(1, 1, 1.08), v3(math.Cos(rot), math.Sin(rot), 0), 0.03, 0.26, 0.1, c.Metal, c.Metal.Scale(1.1))
		m.GlowDot(hexc(0xff3020), v3(1, 1, 1.22), 0.03)
	case BWonder:
		cx := s / 2
		m.Begin(0)
		m.SetMat(MatCut)
		m.Lathe(cx, cx, 0, 0.5, [][2]float64{{0, 3.8}, {1, 3.5}}, 6, iloConc, true)
		m.Lathe(cx, cx, 0.5, 0.4, [][2]float64{{0, 2.6}, {1, 2.3}}, 6, iloConc.Scale(1.05), true)
		m.SetMat(MatMetal)
		for i := 0; i < 6; i++ {
			an := float64(i)*math.Pi/3 + math.Pi/6
			p := v3(cx+math.Cos(an)*3.5, cx+math.Sin(an)*3.5, 0.3)
			bdaStripes(m, p.Add(v3(0, 0, 0)), v3(-math.Sin(an), math.Cos(an), 0), v3(0, 0, 1), 0.8, 0.12, 6, c.Acc, iloBlack)
		}
		m.Begin(1)
		m.Lathe(cx, cx, 0.9, 4.2, [][2]float64{{0, 1.3}, {0.3, 0.9}, {0.8, 0.75}, {1, 0.95}}, 8, c.Main, true)
		for i := 0; i < 5; i++ {
			z := 1.4 + float64(i)*0.65
			m.Glow(hexc(0x50b0ff), v3(cx+0.95, cx-0.3, z), v3(cx+0.9, cx+0.35, z), v3(cx+0.9, cx+0.35, z+0.25), v3(cx+0.95, cx-0.3, z+0.25))
		}
		m.Begin(2)
		m.Cylinder(cx, cx, 5.1, 0.25, 1.1, 10, c.Sec)
		bdaDish(m, v3(cx, cx, 5.35), v3(0, 0, 1), 2.0, hexc(0xc8ccc8))
		m.GlowDot(hexc(0x80d0ff), v3(cx, cx, 6.7), 0.18)
		for i := 0; i < 4; i++ {
			an := float64(i)*math.Pi/2 + math.Pi/4
			p := v3(cx+math.Cos(an)*2.0, cx+math.Sin(an)*2.0, 0.9)
			m.Cylinder(p.X, p.Y, 0.9, 2.6, 0.22, 8, iloConc.Scale(1.1))
			m.Rod(p.Add(v3(0, 0, 2.6)), v3(cx+math.Cos(an)*1.2, cx+math.Sin(an)*1.2, 5.0), 0.08, 0.06, 6, c.Metal)
			m.GlowDot(hexc(0x50b0ff), p.Add(v3(0, 0, 2.75)), 0.2)
		}
		iloEagle(m, c, cx+1.6, cx+0.4, 0.91, 1.8)
		sfFlag(m, 1.0, 1.0, 2.0, pc)
		m.Rod(v3(1.0, 1.0, 0.5), v3(1.0, 1.0, 2.0), 0.02, 0.02, 4, c.Metal)
	case BSpecA:
		iloPad(m, s, 0.04)
		m.Begin(1)
		iloShed(m, c, 0.3, 0.3, 2.3, 2.6, 0.08, 1.1*g)
		m.LatheAxis(v3(0.3, 1.45, 1.15*g), v3(1, 0, 0), 2.0, [][2]float64{{0, 0.8}, {1, 0.8}}, 12, c.Sec, true)
		m.Face(c.Dark, v3(2.306, 0.8, 0.08), v3(2.306, 2.1, 0.08), v3(2.306, 2.1, 0.85*g), v3(2.306, 0.8, 0.85*g))
		iloHazX(m, c, 2.3, 0.8, 2.1, 0.85*g, 0.12)
		m.Begin(2)
		m.Cylinder(3.0, 3.0, 0.08, 0.06, 0.65, 14, hexc(0x5a5c58))
		bdaRing(m, v3(3.0, 3.0, 0.15), v3(0, 0, 1), 0.55, 0.02, c.Acc, false)
		for i, col := range []RGB{hexc(0x5a7a80), hexc(0xe8ecf0)} {
			x := 2.8 + float64(i)*0.6
			m.Rod(v3(x, 0.5, 0.08), v3(x, 0.5, 1.8*g), 0.02, 0.015, 4, c.Metal)
			m.SetMat(MatCloth)
			m.Face(col, v3(x, 0.5, 1.8*g), v3(x+0.35, 0.4, 1.75*g), v3(x+0.35, 0.4, 1.35*g), v3(x, 0.5, 1.4*g))
			m.Face(bdaTernC(i == 0, hexc(0x40c0c0), hexc(0x3070d0)), v3(x+0.01, 0.49, 1.7*g), v3(x+0.3, 0.4, 1.66*g), v3(x+0.3, 0.4, 1.58*g), v3(x+0.01, 0.49, 1.62*g))
			m.SetMat(MatMetal)
		}
		sfFlag(m, 0.5, 2.4, 2.2*g, pc)
		m.Rod(v3(0.5, 2.4, 1.1*g), v3(0.5, 2.4, 2.2*g), 0.015, 0.01, 4, c.Metal)
	default:
		return false
	}
	return true
}

func bdaStripes(m *Mesh, o, u, v V3, L, H float64, n int, a, b RGB) {
	w := L / float64(n)
	sh := w * 0.5
	for i := 0; i < n; i++ {
		col := a
		if i%2 == 1 {
			col = b
		}
		s0 := float64(i) * w
		s1 := s0 + w
		t0, t1 := math.Min(L, s0+sh), math.Min(L, s1+sh)
		m.Face(col, o.Add(u.Mul(s0)), o.Add(u.Mul(s1)), o.Add(u.Mul(t1)).Add(v.Mul(H)), o.Add(u.Mul(t0)).Add(v.Mul(H)))
	}
}

func bdaAlpha(m *Mesh, from int, a float64) {
	for i := from; i < len(m.cur.F); i++ {
		m.cur.F[i].Alpha = a
	}
}

func bdaTernC(b bool, x, y RGB) RGB {
	if b {
		return x
	}
	return y
}

func dlteFaceP(cx, cy, w0, d0, w1, d1, z0, z1 float64, ax int, u, z, e float64) V3 {
	t := 0.0
	if z1 > z0 {
		t = (z - z0) / (z1 - z0)
	}
	w, d := w0+(w1-w0)*t, d0+(d1-d0)*t
	if ax == 0 {
		return v3(cx+w/2+e, cy+u*d/2, z)
	}
	return v3(cx+u*w/2, cy+d/2+e, z)
}

func (b *fleBS) joints(m *Mesh, cx, cy, w0, d0, w1, d1, z0, z1, ch, bl float64, col RGB) {
	old := m.SetMat(MatFlat)
	for ax := 0; ax < 2; ax++ {
		P := func(u, z float64) V3 {
			return dlteFaceP(cx, cy, w0, d0, w1, d1, z0, z1, ax, u, z, 0.004)
		}
		l := d0
		if ax == 1 {
			l = w0
		}
		row := 0
		for z := z0 + ch; z < z1-0.02; z += ch {
			m.Face(col, P(-1, z-0.004), P(1, z-0.004), P(1, z+0.004), P(-1, z+0.004))
			n := int(l/bl) + 1
			for i := 0; i < n; i++ {
				u := -1 + 2*(float64(i)+0.5*float64(row%2)+0.3*dtHash(row, i+ax*7))/float64(n)
				if u < -0.96 || u > 0.96 {
					continue
				}
				du := 0.004 / l * 2
				m.Face(col, P(u-du, z-ch+0.004), P(u+du, z-ch+0.004), P(u+du, z-0.004), P(u-du, z-0.004))
			}
			row++
		}
	}
	m.SetMat(old)
}

func (b *fleBS) quoins(m *Mesh, cx, cy, w0, d0, w1, d1, z0, z1, ch float64, col RGB) {
	old := m.SetMat(MatCut)
	for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}} {
		i := 0
		for z := z0; z < z1-ch*0.6; z += ch {
			t := (z - z0) / (z1 - z0)
			w, d := w0+(w1-w0)*t, d0+(d1-d0)*t
			lx, ly := 0.05, 0.03
			if i%2 == 1 {
				lx, ly = 0.03, 0.05
			}
			x, y := cx+q[0]*(w/2-lx+0.008), cy+q[1]*(d/2-ly+0.008)
			dtBBox(m, WorldFrame(), x-lx, x+lx, y-ly, y+ly, z+0.004, z+ch-0.004, 0, col.Scale(0.96+0.1*dtHash(i, int(q[0]*3+q[1]))))
			i++
		}
	}
	m.SetMat(old)
}

func (b *fleBS) wallSkin(m *Mesh, cx, cy, w0, d0, w1, d1, z0, z1 float64, timber bool) {
	if timber {
		old := m.SetMat(MatFlat)
		for ax := 0; ax < 2; ax++ {
			P := func(u, z, e float64) V3 {
				return dlteFaceP(cx, cy, w0, d0, w1, d1, z0, z1, ax, u, z, e)
			}
			for z := z0 + 0.065; z < z1-0.02; z += 0.065 {
				m.Face(b.Wood.Scale(0.5), P(-1, z-0.006, 0.004), P(1, z-0.006, 0.004), P(1, z+0.006, 0.004), P(-1, z+0.006, 0.004))
			}
			m.SetMat(MatPlank)
			for i := 0; i < 2+b.Age; i++ {
				u, z := -0.7+1.4*dtHash(i, 3+ax), z0+(z1-z0)*(0.25+0.5*dtHash(i, 9+ax))
				du := 0.1 / math.Max(0.2, ternF(ax == 0, d0, w0)) * 2
				m.Face(b.Wood.Scale(1.15), P(u-du, z-0.03, 0.01), P(u+du, z-0.02, 0.01), P(u+du, z+0.035, 0.01), P(u-du, z+0.03, 0.01))
			}
			m.SetMat(MatFlat)
		}
		m.SetMat(MatCloth)
		for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}} {
			for _, zz := range []float64{0.3, 0.75} {
				z := z0 + (z1-z0)*zz
				m.Torus(v3(cx+q[0]*w0/2, cy+q[1]*d0/2, z), v3(0, 0, 1), 0.04, 0.008, 6, 3, hexc(0x8a7a5a))
			}
		}
		m.SetMat(old)
		return
	}
	line := b.Stone.Scale(0.58)
	switch b.Fac {
	case fleAshland:
		b.joints(m, cx, cy, w0, d0, w1, d1, z0, z1, 0.11, 0.2, line)
		old := m.SetMat(MatMetal)
		for ax := 0; ax < 2; ax++ {
			for i := 0; i < 3+b.Age; i++ {
				u, z := -0.8+1.6*dtHash(i, 21+ax), z0+(z1-z0)*(0.15+0.7*dtHash(i, 27+ax))
				p := dlteFaceP(cx, cy, w0, d0, w1, d1, z0, z1, ax, u, z, 0.006)
				t := ternF(ax == 0, 0, 1)
				dtBBox(m, WorldFrame(), p.X-0.006-0.03*t, p.X+0.006+0.03*t, p.Y-0.006-0.03*(1-t), p.Y+0.006+0.03*(1-t), z-0.008, z+0.008, 0, b.Iron.Scale(1.25))
			}
		}
		m.SetMat(old)
	case fleIronvale:
		b.joints(m, cx, cy, w0, d0, w1, d1, z0, z1, 0.09, 0.19, line)
		b.quoins(m, cx, cy, w0, d0, w1, d1, z0, z1, 0.09, b.Stone2)
		old := m.SetMat(MatMetal)
		for _, zz := range []float64{0.34, 0.8} {
			z := z0 + (z1-z0)*zz
			for ax := 0; ax < 2; ax++ {
				P := func(u, dz, e float64) V3 {
					return dlteFaceP(cx, cy, w0, d0, w1, d1, z0, z1, ax, u, z+dz, e)
				}
				m.Face(b.Iron.Scale(1.15), P(-1, -0.018, 0.008), P(1, -0.018, 0.008), P(1, 0.018, 0.008), P(-1, 0.018, 0.008))
				l := ternF(ax == 0, d0, w0)
				n := int(l/0.13) + 1
				nr := v3(1, 0, 0)
				if ax == 1 {
					nr = v3(0, 1, 0)
				}
				for i := 0; i < n; i++ {
					m.Stud(P(-1+2*(float64(i)+0.5)/float64(n), 0, 0.008), nr, 0.008, 0.005, b.Trim)
				}
			}
		}
		m.SetMat(old)
	case fleAng:
		b.joints(m, cx, cy, w0, d0, w1, d1, z0, z1, 0.085, 0.17, line)
		b.quoins(m, cx, cy, w0, d0, w1, d1, z0, z1, 0.085, b.Stone2.Scale(1.15))
		if b.Age >= 1 {
			old := m.SetMat(MatPlaster)
			snow := hexc(0xdfe8ee)
			for ax := 0; ax < 2; ax++ {
				l := ternF(ax == 0, d0, w0)
				n := int(l/0.16) + 1
				for i := 0; i < n; i++ {
					u := -1 + 2*(float64(i)+0.5)/float64(n)
					p := dlteFaceP(cx, cy, w0, d0, w1, d1, z0, z1, ax, u, z0, 0.02)
					hgt := 0.02 + 0.03*dtHash(i, 5+ax)
					u1 := -1 + 2*(float64(i)+1.5)/float64(n)
					q := dlteFaceP(cx, cy, w0, d0, w1, d1, z0, z1, ax, math.Min(1, u1), z0, 0.02)
					out := v3(float64(1-ax), float64(ax), 0).Mul(0.05 + 0.03*dtHash(i, 8+ax))
					m.Face(snow.Scale(0.92+0.08*dtHash(i, 2)), p.Add(out).Add(v3(0, 0, -0.02)), q.Add(out).Add(v3(0, 0, -0.02)), q.Add(v3(-0.018*float64(1-ax), -0.018*float64(ax), hgt)), p.Add(v3(-0.018*float64(1-ax), -0.018*float64(ax), hgt+0.01)))
				}
			}
			m.SetMat(old)
		}
	default:
		b.joints(m, cx, cy, w0, d0, w1, d1, z0, z1, 0.09, 0.18, line)
	}
}

func (b *fleBS) dlteArch(w, h, k float64) [][2]float64 {
	a, t := w/2*k, h*(1+(k-1)*0.45)
	switch b.Fac {
	case fleAshland:
		return [][2]float64{{-a, -0.001}, {a, -0.001}, {a, t * 0.58}, {a * 0.45, t * 0.86}, {0, t}, {-a * 0.45, t * 0.86}, {-a, t * 0.58}}
	case fleAng:
		return [][2]float64{{-a, -0.001}, {a, -0.001}, {a, t * 0.68}, {a * 0.55, t * 0.9}, {0, t}, {-a * 0.55, t * 0.9}, {-a, t * 0.68}}
	case fleGob:
		return [][2]float64{{-a, -0.001}, {a * 0.95, -0.001}, {a * 1.02, t * 0.9}, {a * 0.3, t}, {-a * 0.9, t * 0.94}}
	}
	return [][2]float64{{-a, -0.001}, {a, -0.001}, {a, t * 0.7}, {a * 0.7, t * 0.9}, {a * 0.26, t}, {-a * 0.26, t}, {-a * 0.7, t * 0.9}, {-a, t * 0.7}}
}

func dlteFrame(p V3, ax int) Frame {
	if ax == 1 {
		return Frame{p, v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	}
	return Frame{p, v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
}

func dltePoly(f Frame, pr [][2]float64, y float64) []V3 {
	out := make([]V3, len(pr))
	for i, q := range pr {
		out[i] = f.P(q[0], y, q[1])
	}
	return out
}

func (b *fleBS) winD(m *Mesh, p V3, ax int, w, h float64, lit bool) {
	f := dlteFrame(p, ax)
	g := Frame{f.O, f.X, f.Y, f.Z}
	old := m.SetMat(MatCut)
	fc := b.Stone2.Scale(1.12)
	if b.Fac == fleGob {
		m.SetMat(MatPlank)
		fc = b.Wood.Scale(0.85)
	}
	m.Extrude(g, b.dlteArch(w, h, 1.5), -0.004, 0.02, 0, fc, fc.Scale(0.94))
	m.SetMat(MatFlat)
	m.Face(b.Shadow, dltePoly(f, b.dlteArch(w, h, 1), 0.0215)...)
	if lit {
		m.Glow(b.Win.Scale(0.9), dltePoly(Frame{f.P(0, 0, h*0.08), f.X, f.Y, f.Z}, b.dlteArch(w, h, 0.78), 0.0225)...)
	}
	m.SetMat(MatMetal)
	bar := b.Iron.Scale(1.1)
	if b.Fac == fleGob {
		bar = b.Wood.Scale(0.6)
	}
	dtBBox(m, f, -0.005, 0.005, 0.021, 0.027, 0, h*0.96, 0, bar)
	dtBBox(m, f, -w*0.5, w*0.5, 0.021, 0.027, h*0.5-0.005, h*0.5+0.005, 0, bar)
	m.SetMat(MatCut)
	dtBBox(m, f, -w*0.8, w*0.8, -0.004, 0.034, -0.026, -0.002, 0, fc.Scale(1.06))
	if b.Fac == fleAshland {
		m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			dtTaper(m, f.P(s*w*0.5, 0.01, h*1.05), f.P(s*w*0.9, 0.06, h*1.42), V3{}, 0.012, 0.001, 4, b.Iron)
		}
	}
	if b.Fac == fleAng && b.Age >= 2 {
		m.SetMat(MatCrystal)
		for i := -1; i <= 1; i++ {
			a := f.P(float64(i)*w*0.5, 0.03, -0.026)
			dtTaper(m, a, a.Add(v3(0, 0, -0.03-0.02*dtHash(i+2, 3))), V3{}, 0.007, 0.001, 4, hexc(0xc8e4ee))
		}
	}
	m.SetMat(old)
}

func (b *fleBS) doorD(m *Mesh, p V3, ax int, w, h float64) {
	f := dlteFrame(p, ax)
	g := Frame{f.O, f.X, f.Y, f.Z}
	old := m.SetMat(MatCut)
	fc := b.Stone2.Scale(1.12)
	if b.Fac == fleGob {
		m.SetMat(MatBark)
		fc = b.Wood.Scale(0.8)
	}
	m.Extrude(g, b.dlteArch(w, h, 1.32), -0.004, 0.04, 0.006, fc, fc.Scale(0.94))
	m.SetMat(MatFlat)
	m.Face(b.Shadow, dltePoly(f, b.dlteArch(w, h, 1.02), 0.041)...)
	m.SetMat(MatPlank)
	leaf := b.Wood.Scale(0.92)
	m.Face(leaf, dltePoly(f, b.dlteArch(w, h, 0.9), 0.0425)...)
	m.SetMat(MatFlat)
	for i := -2; i <= 2; i++ {
		u := float64(i) * w * 0.16
		m.Face(leaf.Scale(0.55), f.P(u-0.003, 0.0435, 0), f.P(u+0.003, 0.0435, 0), f.P(u+0.003, 0.0435, h*0.74), f.P(u-0.003, 0.0435, h*0.74))
	}
	m.SetMat(MatMetal)
	for _, zz := range []float64{0.2, 0.52} {
		dtBBox(m, f, -w*0.43, w*0.43, 0.043, 0.049, h*zz, h*zz+0.03, 0, b.Iron)
		for i := -2; i <= 2; i++ {
			m.Stud(f.P(float64(i)*w*0.18, 0.049, h*zz+0.015), f.Y, 0.007, 0.004, b.Iron.Scale(1.5))
		}
	}
	m.Torus(f.P(w*0.2, 0.052, h*0.38), f.Y, 0.02, 0.005, 6, 3, b.Trim)
	m.SetMat(MatCut)
	dtBBox(m, f, -0.035, 0.035, -0.004, 0.05, h*1.0, h*1.0+0.07, 0.006, fc.Scale(1.1))
	switch b.Fac {
	case fleAshland:
		m.SetMat(MatMetal)
		for _, s := range []float64{-1, 0, 1} {
			dtTaper(m, f.P(s*w*0.45, 0.03, h*1.08), f.P(s*w*0.6, 0.07, h*1.08+0.14-0.03*math.Abs(s)), V3{}, 0.016, 0.001, 4, b.Iron)
		}
	case fleGob:
		b.skull(m, f.P(0, 0.06, h*1.1), 0.04)
	case fleAng:
		m.SetMat(MatFlat)
		m.GlowDot(b.Glow, f.P(0, 0.055, h*1.035), 0.018)
	}
	m.SetMat(MatCut)
	dtBBox(m, f, -w*0.75, w*0.75, 0.0, 0.11, -0.03, 0.0, 0, b.Stone2.Scale(0.95))
	dtBBox(m, f, -w*0.9, w*0.9, 0.0, 0.2, -0.06, -0.03, 0, b.Stone2.Scale(0.85))
	m.SetMat(old)
}

func (b *fleBS) roofSkin(m *Mesh, f Frame, half, L, ov, rh float64, hide bool) {
	old := m.M
	zb := -ov * 0.5
	l2 := L/2 + ov
	if hide {
		m.SetMat(MatFur)
		for _, s := range []float64{-1, 1} {
			n := int(L/0.2) + 2
			for r := 0; r < 3; r++ {
				for i := 0; i < n; i++ {
					if dtHash(i+r*7, int(s)+5) < 0.35 {
						continue
					}
					u0 := -l2 + 2*l2*(float64(i)+0.15*dtHash(i, r))/float64(n)
					u1 := u0 + 2*l2/float64(n)*(0.8+0.3*dtHash(i, r+3))
					t0, t1 := float64(r)/3+0.04*dtHash(i, r+9), float64(r+1)/3+0.05
					P := func(u, t float64) V3 {
						t = math.Min(t, 0.98)
						return f.P(s*half*(1-t), math.Max(-l2, math.Min(l2, u)), zb+(rh-zb)*t+0.008)
					}
					c := b.Roof.Scale(0.8 + 0.4*dtHash(i*3+r, 11))
					m.Face(c, P(u0, t0), P(u1, t0), P(u1, t1), P(u0, t1))
				}
			}
		}
		m.SetMat(MatRock)
		for i := 0; i < 3; i++ {
			u := -l2*0.7 + l2*0.7*float64(i)
			dtBlobAt(m, f.P(half*0.55, u, zb+(rh-zb)*0.45+0.02), 0.03, 0.035, 0.022, 5, b.Stone.Scale(1.1))
		}
		m.SetMat(old)
		return
	}
	rows := int(math.Max(4, math.Min(9, math.Hypot(half, rh)/0.09)))
	tw := 0.14
	rc := b.Roof
	m.SetMat(b.RM)
	if b.Fac == fleAshland || b.Fac == fleIronvale {
		tw = 0.2
	}
	for _, s := range []float64{-1, 1} {
		for i := 0; i < rows; i++ {
			t0, t1 := float64(i)/float64(rows), float64(i+1)/float64(rows)
			v0, v1 := s*half*(1-t0), s*half*(1-t1)
			z0, z1 := zb+(rh-zb)*t0, zb+(rh-zb)*t1
			lift := 0.02
			c := rc.Scale(0.9 + 0.14*float64(i%2))
			m.Face(c, f.P(v0, -l2, z0+lift), f.P(v0, l2, z0+lift), f.P(v1, l2, z1+0.004), f.P(v1, -l2, z1+0.004))
			m.Face(rc.Scale(0.6), f.P(v0, -l2, z0), f.P(v0, l2, z0), f.P(v0, l2, z0+lift), f.P(v0, -l2, z0+lift))
			n := int(2*l2/tw) + 1
			for j := 0; j < n; j++ {
				u := -l2 + 2*l2*(float64(j)+0.5*float64(i%2)+0.5)/float64(n)
				if u > l2-0.02 {
					continue
				}
				m.Face(rc.Scale(0.55), f.P(v0, u-0.004, z0+lift+0.002), f.P(v0, u+0.004, z0+lift+0.002), f.P(v1, u+0.004, z1+0.006), f.P(v1, u-0.004, z1+0.006))
				if (b.Fac == fleIronvale || b.Fac == fleAshland) && j%2 == 0 {
					nr := f.X.Mul(s * rh).Add(f.Z.Mul(half)).Norm()
					m.Stud(f.P((v0*0.8+v1*0.2), u+tw*0.25, z0*0.8+z1*0.2+lift), nr, 0.007, 0.004, b.Iron.Scale(1.5))
				}
			}
		}
	}
	for _, e := range []float64{-1, 1} {
		switch b.Fac {
		case fleAng:
			m.SetMat(MatCut)
			n := 5
			for _, s := range []float64{-1, 1} {
				for i := 0; i < n; i++ {
					t := (float64(i) + 0.5) / float64(n)
					c := f.P(s*(half-ov*0.4)*(1-t), e*(L/2+0.005), zb+(rh-zb)*t+0.035)
					dtBBox(m, WorldFrame(), c.X-0.03-0.02*math.Abs(f.X.X), c.X+0.03+0.02*math.Abs(f.X.X), c.Y-0.03-0.02*math.Abs(f.X.Y), c.Y+0.03+0.02*math.Abs(f.X.Y), c.Z-0.06, c.Z+0.03, 0, b.Stone2.Scale(1.1))
				}
			}
		default:
			m.SetMat(MatMetal)
			bc := b.Iron
			if b.Fac == fleGob {
				m.SetMat(MatBark)
				bc = b.Wood.Scale(0.8)
			}
			for _, s := range []float64{-1, 1} {
				a, c := f.P(s*half, e*l2, zb+0.01), f.P(0, e*l2, rh+0.012)
				fr := FrameAlong(a, c, f.Y.Mul(e))
				m.BevelBox(fr.At(c.Sub(a).Len()/2, 0, 0), c.Sub(a).Len()/2, 0.022, 0.012, 0, bc, bc.Scale(1.15))
			}
		}
	}
	m.SetMat(MatFlat)
	gw := math.Min(0.05, half*0.16)
	p := f.P(0, L/2+0.006, rh*0.3)
	q := f.X.Mul(gw)
	if b.Age >= 1 {
		m.Glow(b.Win.Scale(0.85), p.Sub(q), p.Add(q), p.Add(q).Add(v3(0, 0, rh*0.22)), p.Add(v3(0, 0, rh*0.3)), p.Sub(q).Add(v3(0, 0, rh*0.22)))
	} else {
		m.Face(b.Shadow, p.Sub(q), p.Add(q), p.Add(q).Add(v3(0, 0, rh*0.22)), p.Add(v3(0, 0, rh*0.3)), p.Sub(q).Add(v3(0, 0, rh*0.22)))
	}
	if b.Age >= 1 && L > 0.5 {
		c := f.P(-half*0.45, -L*0.25, 0)
		zc := (rh - zb) * 0.55
		switch b.Fac {
		case fleIronvale:
			m.SetMat(MatMetal)
			m.Lathe(c.X, c.Y, c.Z+zc*0.6, zc*0.7+0.22, [][2]float64{{0, 0.045}, {0.75, 0.035}, {0.78, 0.048}, {0.86, 0.048}, {0.88, 0.036}, {1, 0.04}}, 8, b.Iron, false)
			m.SetMat(MatFlat)
			m.GlowDot(b.Glow, v3(c.X, c.Y, c.Z+zc*1.3+0.21), 0.03)
		case fleAng:
			m.SetMat(MatCut)
			dtBBox(m, WorldFrame(), c.X-0.05, c.X+0.05, c.Y-0.05, c.Y+0.05, c.Z+zc*0.5, c.Z+zc+0.2, 0.006, b.Stone)
			dtBBox(m, WorldFrame(), c.X-0.062, c.X+0.062, c.Y-0.062, c.Y+0.062, c.Z+zc+0.2, c.Z+zc+0.235, 0, b.Stone2.Scale(1.1))
			m.SetMat(MatPlaster)
			dtBBox(m, WorldFrame(), c.X-0.055, c.X+0.055, c.Y-0.055, c.Y+0.055, c.Z+zc+0.235, c.Z+zc+0.25, 0, hexc(0xe4ecf0))
		case fleAshland:
			m.SetMat(MatMetal)
			m.Lathe(c.X, c.Y, c.Z+zc*0.7, zc*0.5+0.1, [][2]float64{{0, 0.06}, {1, 0.045}}, 6, b.Iron, false)
			m.SetMat(MatFlat)
			m.GlowDot(b.Glow, v3(c.X, c.Y, c.Z+zc*1.2+0.1), 0.04)
		}
	}
	m.SetMat(old)
}

func (b *fleBS) ringJoints(m *Mesh, x, y float64, z0, z1, r0, r1 float64, n int, ch float64) {
	old := m.SetMat(MatFlat)
	col := b.Stone.Scale(0.58)
	k := 1 / math.Cos(math.Pi/float64(n))
	rot := -math.Pi / float64(n)
	pt := func(j int, z, e float64) V3 {
		t := (z - z0) / (z1 - z0)
		r := (r0+(r1-r0)*t)*k + e
		a := rot + 2*math.Pi*float64(j)/float64(n)
		return v3(x+r*math.Cos(a), y+r*math.Sin(a), z)
	}
	for j := 0; j < n; j++ {
		am := 2 * math.Pi * float64(j) / float64(n)
		if math.Cos(am)+math.Sin(am) < -0.3 {
			continue
		}
		row := 0
		for z := z0 + ch; z < z1-0.01; z += ch {
			m.Face(col, pt(j, z-0.004, 0.004), pt(j+1, z-0.004, 0.004), pt(j+1, z+0.004, 0.004), pt(j, z+0.004, 0.004))
			u := 0.5
			if row%2 == 1 {
				u = 0.2 + 0.6*dtHash(row, j)
			}
			a0, a1 := lerp3(pt(j, z-ch+0.004, 0.004), pt(j+1, z-ch+0.004, 0.004), u), lerp3(pt(j, z-0.004, 0.004), pt(j+1, z-0.004, 0.004), u)
			d := pt(j+1, z, 0).Sub(pt(j, z, 0)).Norm().Mul(0.004)
			m.Face(col, a0.Sub(d), a0.Add(d), a1.Add(d), a1.Sub(d))
			row++
		}
	}
	m.SetMat(old)
}

func (b *fleBS) corbels(m *Mesh, x, y, z, r float64, n int) {
	old := m.SetMat(MatCut)
	for i := 0; i < n; i++ {
		a := 2 * math.Pi * (float64(i) + 0.5) / float64(n)
		if math.Cos(a)+math.Sin(a) < -0.5 {
			continue
		}
		p := v3(x+math.Cos(a)*r, y+math.Sin(a)*r, z)
		f := FrameAlong(p, p.Add(v3(math.Cos(a), math.Sin(a), 0)), v3(0, 0, 1))
		m.Extrude(Frame{f.O, f.X, f.Y, f.Z}, [][2]float64{{-0.01, 0}, {0.02, -0.05}, {0.06, 0}}, -0.015, 0.015, 0, b.Stone2, b.Stone2.Scale(1.1))
	}
	m.SetMat(old)
}

func (b *fleBS) paving(m *Mesh, hw float64) {
	old := m.SetMat(MatFlat)
	z := 0.052
	if b.Age >= 1 {
		z = 0.082
		hw *= 0.93
	} else {
		hw *= 0.985
	}
	col := b.Stone2.Scale(0.5)
	st := 0.26
	n := int(2 * hw / st)
	for i := 1; i < n; i++ {
		u := -hw + 2*hw*float64(i)/float64(n)
		m.Face(col, v3(u-0.004, -hw, z), v3(u+0.004, -hw, z), v3(u+0.004, hw, z), v3(u-0.004, hw, z))
		m.Face(col, v3(-hw, u-0.004, z), v3(hw, u-0.004, z), v3(hw, u+0.004, z), v3(-hw, u+0.004, z))
	}
	m.SetMat(MatCut)
	for i := 0; i < n*2; i++ {
		ix, iy := int(dtHash(i, 71)*float64(n)), int(dtHash(i, 73)*float64(n))
		x0, y0 := -hw+2*hw*float64(ix)/float64(n)+0.006, -hw+2*hw*float64(iy)/float64(n)+0.006
		c := b.Stone2.Scale(0.62 + 0.3*dtHash(i, 77))
		w := 2*hw/float64(n) - 0.012
		m.Face(c, v3(x0, y0, z+0.001), v3(x0+w, y0, z+0.001), v3(x0+w, y0+w, z+0.001), v3(x0, y0+w, z+0.001))
	}
	if b.Fac == fleAng && b.Age >= 1 {
		m.SetMat(MatPlaster)
		for i := 0; i < 2+b.Age; i++ {
			a := float64(i)*1.9 + 0.7
			dtBlobAt(m, v3(math.Cos(a)*hw*0.86, math.Sin(a)*hw*0.86, z-0.01), 0.13+0.05*dtHash(i, 4), 0.1+0.05*dtHash(i, 6), 0.05, 10, hexc(0xdce6ec))
		}
	}
	if b.Fac == fleAshland && b.Age >= 2 {
		m.SetMat(MatFlat)
		for i := 0; i < 3; i++ {
			a := float64(i)*2.2 + 1.1
			p := v3(math.Cos(a)*hw*0.8, math.Sin(a)*hw*0.8, z+0.002)
			d := v3(-math.Sin(a), math.Cos(a), 0)
			m.Glow(b.Glow.Scale(0.8), p.Add(d.Mul(-0.12)), p.Add(d.Mul(0.02)).Add(v3(0.012, 0.012, 0)), p.Add(d.Mul(0.14)), p.Add(d.Mul(0.02)).Add(v3(-0.012, -0.012, 0)))
		}
	}
	m.SetMat(old)
}

func (b *fleBS) cavern(m *Mesh, hw float64) {
	old := m.SetMat(MatRock)
	for i := 0; i < 4+b.Age*2; i++ {
		a := float64(i)*1.37 + 0.9
		r := hw * (0.78 + 0.16*dtHash(i, 13))
		p := v3(math.Cos(a)*r, math.Sin(a)*r, 0.05)
		h := 0.1 + 0.14*dtHash(i, 17)
		dtTaper(m, p, p.Add(v3(0.02*dtHash(i, 3), 0, h)), V3{}, 0.035+0.02*dtHash(i, 5), 0.004, 5, b.Stone.Scale(0.9+0.2*dtHash(i, 7)))
	}
	m.SetMat(MatFlat)
	for i := 0; i < 2+b.Age; i++ {
		a := float64(i)*2.3 + 2.0
		c := v3(math.Cos(a)*hw*0.7, math.Sin(a)*hw*0.7, 0.06)
		for j := 0; j < 3; j++ {
			p := c.Add(v3(0.04*float64(j-1), 0.03*float64(j%2), 0))
			m.SetMat(MatBark)
			m.Rod(p, p.Add(v3(0, 0, 0.04+0.015*float64(j))), 0.006, 0.005, 4, hexc(0xb8b094))
			m.SetMat(MatFlat)
			dtBlobAt(m, p.Add(v3(0, 0, 0.05+0.015*float64(j))), 0.02, 0.02, 0.01, 6, hexc(0x8ad0a0))
			m.GlowDot(hexc(0x9af0b0), p.Add(v3(0, 0, 0.062+0.015*float64(j))), 0.008)
		}
	}
	m.SetMat(old)
}

func dlteCrag(m *Mesh, x, y float64, zs, rs []float64, n, seed int, col RGB) {
	last := len(zs) - 1
	H := zs[last] - zs[0]
	nl := max(3, int(H/0.085))
	N := max(n, 10)
	rad := func(z float64) float64 {
		for i := 1; i <= last; i++ {
			if z <= zs[i] {
				return rs[i-1] + (rs[i]-rs[i-1])*(z-zs[i-1])/(zs[i]-zs[i-1])
			}
		}
		return rs[last]
	}
	for l := 0; l < nl; l++ {
		z0, z1 := zs[0]+H*float64(l)/float64(nl), zs[0]+H*float64(l+1)/float64(nl)
		r := rad((z0+z1)/2) * (0.92 + 0.16*dtHash(seed+l, 3))
		if l%3 == 0 {
			r *= 1.07
		}
		ox, oy := (dtHash(seed+l, 5)-0.5)*0.1*r, (dtHash(seed+l, 7)-0.5)*0.1*r
		lo, hi := make([]V3, N), make([]V3, N)
		for k := 0; k < N; k++ {
			a := 2*math.Pi*(float64(k)+0.35*(dtHash(seed*7+l, k)-0.5))/float64(N) + float64(seed)*0.7 + float64(l)*0.31
			rr := r * (0.8 + 0.34*dtHash(seed*13+l*5, k+17))
			lo[k] = v3(x+ox+rr*math.Cos(a), y+oy+rr*math.Sin(a), z0)
			hi[k] = v3(x+ox+rr*0.93*math.Cos(a), y+oy+rr*0.93*math.Sin(a), z1)
		}
		tone := 0.94 + 0.12*float64(l%2)
		for k := 0; k < N; k++ {
			q := (k + 1) % N
			m.Face(col.Scale(tone*(0.84+0.26*dtHash(seed+l*3, k+31))), lo[k], lo[q], hi[q], hi[k])
		}
		m.Face(col.Scale(1.16), hi...)
	}
}

func (b *fleBS) portal(m *Mesh, p V3, cw, ch float64) {
	f := dlteFrame(p, 0)
	g := Frame{f.O, f.X, f.Y, f.Z}
	arch := func(k float64) [][2]float64 {
		a, t := cw/2*k, ch*(1+(k-1)*0.5)
		return [][2]float64{{-a, -0.001}, {a, -0.001}, {a * 1.02, t * 0.5}, {a * 0.8, t * 0.82}, {a * 0.3, t}, {-a * 0.35, t * 0.97}, {-a * 0.85, t * 0.8}, {-a * 1.03, t * 0.45}}
	}
	old := m.SetMat(MatRock)
	m.Extrude(g, arch(1.45), -0.1, 0.03, 0.012, b.Stone.Scale(1.12), b.Stone.Scale(0.95))
	m.SetMat(MatFlat)
	m.Face(hexc(0x090706), dltePoly(f, arch(1), 0.032)...)
	m.Face(hexc(0x1c1612), dltePoly(Frame{f.P(0, 0, 0), f.X, f.Y, f.Z}, [][2]float64{{-cw * 0.5, 0}, {cw * 0.5, 0}, {cw * 0.3, ch * 0.16}, {-cw * 0.3, ch * 0.16}}, 0.033)...)
	m.SetMat(MatBark)
	for _, s := range []float64{-1, 1} {
		dtRodK(m, []V3{f.P(s*cw*0.52, 0.07, -0.01), f.P(s*cw*0.46, 0.045, ch*0.9)}, [][2]float64{{0, 0.032}, {1, 0.026}}, 6, 2, b.Wood)
		m.Rod(f.P(s*cw*0.5, 0.075, ch*0.55), f.P(s*cw*0.2, 0.06, ch*0.88), 0.014, 0.014, 4, b.Wood.Scale(0.8))
	}
	dtRodK(m, []V3{f.P(-cw*0.66, 0.055, ch*0.84), f.P(cw*0.66, 0.055, ch*0.9)}, [][2]float64{{0, 0.03}, {1, 0.026}}, 6, 2, b.Wood.Scale(0.9))
	m.SetMat(MatCloth)
	for _, s := range []float64{-1, 1} {
		m.Torus(f.P(s*cw*0.47, 0.055, ch*0.86), f.Z, 0.034, 0.007, 6, 3, hexc(0x8a7a5a))
	}
	m.Face(b.PC, f.P(-cw*0.2, 0.09, ch*0.84), f.P(cw*0.2, 0.09, ch*0.86), f.P(cw*0.16, 0.095, ch*0.56), f.P(0, 0.1, ch*0.44), f.P(-cw*0.16, 0.095, ch*0.56))
	m.SetMat(MatFlat)
	m.Face(b.Mark, f.P(-cw*0.07, 0.097, ch*0.7), f.P(cw*0.07, 0.097, ch*0.7), f.P(0, 0.1, ch*0.56))
	b.skull(m, f.P(0, 0.1, ch*0.95), 0.04)
	if b.Age >= 1 {
		for _, s := range []float64{-1, 1} {
			q := f.P(s*cw*0.7, 0.1, ch*0.55)
			m.SetMat(MatBark)
			m.Rod(q.Add(v3(-0.05, 0, -0.1)), q, 0.01, 0.012, 4, b.Wood.Scale(0.7))
			m.SetMat(MatFlat)
			m.Glow(b.Glow, q.Add(v3(0, -0.022, 0)), q.Add(v3(0, 0.022, 0)), q.Add(v3(0.005, 0, 0.08)))
			m.Glow(b.Glow.Scale(1.15), q.Add(v3(-0.02, 0, 0)), q.Add(v3(0.02, 0, 0)), q.Add(v3(0, 0.005, 0.06)))
		}
	}
	m.SetMat(MatRock)
	dtBBox(m, f, -cw*0.6, cw*0.6, 0.03, 0.14, -0.02, 0.012, 0, b.Stone2.Scale(1.1))
	dtBBox(m, f, -cw*0.75, cw*0.75, 0.1, 0.24, -0.04, -0.008, 0, b.Stone2)
	m.SetMat(old)
}

func (b *fleBS) walkwayD(m *Mesh, x0, y0, x1, y1, z float64) {
	old := m.SetMat(MatBark)
	for _, q := range [][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
		dtRodK(m, []V3{v3(q[0], q[1], 0.04), v3(q[0]+0.01, q[1], z+0.14)}, [][2]float64{{0, 0.022}, {1, 0.016}}, 6, 2, b.Wood.Scale(0.85))
	}
	m.Rod(v3(x0, y0, 0.08), v3(x1, y0, z-0.03), 0.012, 0.012, 4, b.Wood.Scale(0.75))
	m.Rod(v3(x1, y0, 0.08), v3(x1, y1, z-0.03), 0.012, 0.012, 4, b.Wood.Scale(0.75))
	for _, yy := range []float64{y0, y1} {
		m.Rod(v3(x0-0.04, yy, z-0.03), v3(x1+0.04, yy, z-0.03), 0.014, 0.014, 4, b.Wood.Scale(0.8))
	}
	m.SetMat(MatPlank)
	n := int((y1-y0+0.06)/0.07) + 1
	for i := 0; i < n; i++ {
		ya := y0 - 0.03 + (y1-y0+0.06)*float64(i)/float64(n)
		yb := ya + (y1-y0+0.06)/float64(n) - 0.008
		e := 0.03 * dtHash(i, 91)
		dtBBox(m, WorldFrame(), x0-0.03-e, x1+0.03+0.03*dtHash(i, 93), ya, yb, z-0.016, z+0.012, 0, b.Wood.Scale(0.9+0.25*dtHash(i, 95)))
	}
	m.SetMat(MatBark)
	for _, e := range [][4]float64{{x0, y1, x1, y1}, {x1, y0, x1, y1}} {
		m.Rod(v3(e[0], e[1], z+0.11), v3(e[2], e[3], z+0.11), 0.008, 0.008, 4, b.Wood.Scale(0.8))
		m.Rod(v3(e[0], e[1], z+0.06), v3(e[2], e[3], z+0.06), 0.006, 0.006, 4, b.Wood.Scale(0.7))
	}
	la, lb := v3(x1+0.1, (y0+y1)/2-0.04, 0.05), v3(x1+0.035, (y0+y1)/2-0.04, z+0.03)
	for _, s := range []float64{0, 0.08} {
		m.Rod(la.Add(v3(0, s, 0)), lb.Add(v3(0, s, 0)), 0.008, 0.008, 4, b.Wood.Scale(0.9))
	}
	for i := 1; i < 6; i++ {
		q := lerp3(la, lb, float64(i)/6)
		m.Rod(q, q.Add(v3(0, 0.08, 0)), 0.006, 0.006, 3, b.Wood)
	}
	m.SetMat(old)
}

func (b *fleBS) totem(m *Mesh, x, y, h float64) {
	old := m.SetMat(MatBark)
	dtRodK(m, []V3{v3(x, y, 0.04), v3(x+0.02, y, h)}, [][2]float64{{0, 0.022}, {1, 0.014}}, 6, 2, b.Wood.Scale(0.8))
	m.Rod(v3(x, y-0.1, h*0.78), v3(x, y+0.1, h*0.8), 0.01, 0.01, 4, b.Wood)
	for i := 0; i < 3; i++ {
		b.skull(m, v3(x+0.03, y, h*(0.5+0.17*float64(i))), 0.032-0.004*float64(i))
	}
	m.SetMat(MatFlat)
	bone := hexc(0xd8d0b4)
	for _, s := range []float64{-1, 1} {
		dtTaper(m, v3(x+0.01, y+s*0.02, h), v3(x+0.02, y+s*0.13, h+0.1), v3(0, s*0.03, -0.03), 0.016, 0.001, 5, bone)
	}
	m.SetMat(MatCloth)
	m.Face(b.PC, v3(x+0.012, y-0.09, h*0.78), v3(x+0.012, y-0.02, h*0.785), v3(x+0.02, y-0.03, h*0.56), v3(x+0.02, y-0.075, h*0.5))
	m.Face(b.PC.Scale(0.85), v3(x+0.012, y+0.03, h*0.79), v3(x+0.012, y+0.09, h*0.8), v3(x+0.02, y+0.08, h*0.6), v3(x+0.02, y+0.045, h*0.66))
	m.SetMat(old)
}

func (b *fleBS) hideTent(m *Mesh, x, y, z, r, h float64) {
	old := m.SetMat(MatFur)
	n := 9
	for i := 0; i < n; i++ {
		a0, a1 := 2*math.Pi*float64(i)/float64(n), 2*math.Pi*float64(i+1)/float64(n)
		if i == 0 {
			m.SetMat(MatFlat)
			m.Face(hexc(0x0c0a08), v3(x+r*math.Cos(a0)*0.98, y+r*math.Sin(a0)*0.98, z), v3(x+r*math.Cos(a1)*0.98, y+r*math.Sin(a1)*0.98, z), v3(x+r*0.5*math.Cos((a0+a1)/2), y+r*0.5*math.Sin((a0+a1)/2), z+h*0.5))
			m.SetMat(MatFur)
		}
		c := b.Roof.Scale(0.8 + 0.4*dtHash(i, int(x*40)+3))
		p0, p1 := v3(x+r*math.Cos(a0), y+r*math.Sin(a0), z), v3(x+r*math.Cos(a1), y+r*math.Sin(a1), z)
		q0, q1 := v3(x+r*0.5*math.Cos(a0), y+r*0.5*math.Sin(a0), z+h*0.52), v3(x+r*0.5*math.Cos(a1), y+r*0.5*math.Sin(a1), z+h*0.52)
		top := v3(x, y, z+h)
		if i != 0 {
			m.Face(c, p0, p1, q1, q0)
		}
		m.Face(c.Scale(1.1), q0, q1, top)
	}
	m.SetMat(MatBark)
	for i := 0; i < 4; i++ {
		a := float64(i)*1.6 + 0.5
		m.Rod(v3(x+r*0.9*math.Cos(a), y+r*0.9*math.Sin(a), z), v3(x-0.08*math.Cos(a), y-0.08*math.Sin(a), z+h+0.1), 0.01, 0.008, 4, b.Wood.Scale(0.8))
	}
	m.SetMat(old)
}

func (b *fleBS) palisade(m *Mesh, a, c V3, h float64) {
	old := m.SetMat(MatBark)
	d := c.Sub(a)
	out := v3(d.Y, -d.X, 0).Norm()
	n := int(d.Len()/0.075) + 1
	for i := 0; i <= n; i++ {
		p := lerp3(a, c, float64(i)/float64(n))
		hh := h * (0.8 + 0.4*dtHash(i, 55))
		dtTaper(m, p, p.Add(out.Mul(hh*0.25)).Add(v3(0, 0, hh)), V3{}, 0.02, 0.003, 5, b.Wood.Scale(0.75+0.3*dtHash(i, 57)))
	}
	m.Rod(a.Add(v3(0, 0, h*0.45)).Add(out.Mul(h*0.1)), c.Add(v3(0, 0, h*0.45)).Add(out.Mul(h*0.1)), 0.01, 0.01, 4, b.Wood)
	m.SetMat(old)
}

func (b *fleBS) bonfire(m *Mesh, x, y, s float64) {
	old := m.SetMat(MatBark)
	for i := 0; i < 5; i++ {
		a := float64(i) * 1.26
		m.Rod(v3(x+math.Cos(a)*s*0.9, y+math.Sin(a)*s*0.9, 0.06), v3(x-math.Cos(a)*s*0.2, y-math.Sin(a)*s*0.2, 0.06+s*1.1), 0.014, 0.012, 4, b.Wood.Scale(0.6))
	}
	m.SetMat(MatRock)
	for i := 0; i < 7; i++ {
		a := float64(i) * 0.9
		dtBlobAt(m, v3(x+math.Cos(a)*s*1.15, y+math.Sin(a)*s*1.15, 0.065), 0.028, 0.028, 0.02, 5, b.Stone2)
	}
	m.SetMat(MatFlat)
	for i := 0; i < 4; i++ {
		a := float64(i) * 1.57
		p := v3(x, y, 0.08)
		q := v3(math.Cos(a), math.Sin(a), 0).Mul(s * 0.5)
		m.Glow(ternRGB(i%2 == 0, b.Glow, hexc(0xffd060)), p.Add(q), p.Sub(q), p.Add(v3(q.Y*0.3, -q.X*0.3, s*(1.5+0.4*float64(i%2)))))
	}
	m.SetMat(old)
}

func (b *fleBS) ramp(m *Mesh, x, y, r, h, a0, a1 float64) {
	old := m.SetMat(MatPlank)
	n := 12
	P := func(i int, k float64) V3 {
		u := float64(i) / float64(n)
		a := a0 + (a1-a0)*u
		rr := r * (1.0 - 0.42*u) * k
		return v3(x+rr*math.Cos(a), y+rr*math.Sin(a), 0.1+h*0.72*u)
	}
	for i := 0; i < n; i++ {
		c := b.Wood.Scale(0.9 + 0.25*dtHash(i, 61))
		m.Face(c, P(i, 0.94), P(i, 1.14), P(i+1, 1.14), P(i+1, 0.94))
		m.Face(c.Scale(0.6), P(i, 1.14), P(i+1, 1.14), P(i+1, 1.14).Add(v3(0, 0, -0.02)), P(i, 1.14).Add(v3(0, 0, -0.02)))
		m.SetMat(MatBark)
		m.Rod(P(i, 1.12), P(i, 1.0).Add(v3(0, 0, -0.12)), 0.008, 0.008, 3, b.Wood.Scale(0.7))
		if i%2 == 0 {
			m.Rod(P(i, 1.13), P(i, 1.13).Add(v3(0, 0, 0.09)), 0.007, 0.006, 3, b.Wood.Scale(0.8))
		}
		m.SetMat(MatPlank)
	}
	m.SetMat(old)
}

func (b *fleBS) gobExtras(m *Mesh, hw float64, k BKind) {
	x, y, r, h := b.cvX, b.cvY, b.cvR, b.cvH
	has := b.cvN > 0
	top := func(rr, hh float64) {
		if has {
			b.hideTent(m, x-r*0.1, y, h*0.86, rr, hh)
		}
	}
	switch k {
	case BTownCenter, BCastle:
		if has {
			b.ramp(m, x, y, r, h, -0.5, -3.6)
			top(r*0.34, r*0.5)
		}
		b.totem(m, hw*0.82, hw*0.5, 0.62)
		b.totem(m, hw*0.82, -hw*0.5, 0.62)
		if b.Age >= 2 {
			b.bonfire(m, hw*0.6, -hw*0.75, 0.07)
		}
	case BHouse:
		top(r*0.4, r*0.55)
		m.SetMat(MatBark)
		px, py := hw*0.55, -hw*0.6
		m.Rod(v3(px, py-0.14, 0.05), v3(px, py-0.14, 0.34), 0.012, 0.012, 4, b.Wood)
		m.Rod(v3(px, py+0.14, 0.05), v3(px, py+0.14, 0.34), 0.012, 0.012, 4, b.Wood)
		m.Rod(v3(px, py-0.16, 0.32), v3(px, py+0.16, 0.32), 0.01, 0.01, 4, b.Wood)
		m.SetMat(MatFur)
		m.Face(b.Roof.Scale(1.15), v3(px+0.005, py-0.1, 0.31), v3(px+0.005, py+0.1, 0.31), v3(px+0.005, py+0.12, 0.12), v3(px+0.005, py, 0.08), v3(px+0.005, py-0.12, 0.12))
	case BBarracks:
		b.palisade(m, v3(hw*0.9, -hw*0.9, 0.05), v3(hw*0.9, -hw*0.2, 0.05), 0.3)
		b.palisade(m, v3(-hw*0.2, hw*0.9, 0.05), v3(hw*0.6, hw*0.9, 0.05), 0.3)
		b.totem(m, hw*0.78, hw*0.6, 0.55)
		m.SetMat(MatPlank)
		m.Lathe(hw*0.55, -hw*0.55, 0.05, 0.16, [][2]float64{{0, 0.08}, {0.5, 0.1}, {1, 0.09}}, 10, b.Wood, false)
		m.SetMat(MatCloth)
		m.Lathe(hw*0.55, -hw*0.55, 0.21, 0.008, [][2]float64{{0, 0.092}, {1, 0.088}}, 10, hexc(0xc8b890), true)
	case BArchery:
		b.palisade(m, v3(hw*0.9, hw*0.2, 0.05), v3(hw*0.9, hw*0.9, 0.05), 0.34)
		b.totem(m, hw*0.75, -hw*0.7, 0.6)
	case BStable, BNursery:
		b.totem(m, hw*0.8, -hw*0.75, 0.5)
	case BBlacksmith:
		top(r*0.3, r*0.4)
		b.bonfire(m, hw*0.62, hw*0.62, 0.06)
	case BMarket:
		b.totem(m, -hw*0.7, hw*0.75, 0.5)
	case BMonastery:
		for i := 0; i < 3; i++ {
			a := -0.9 + 0.9*float64(i)
			b.totem(m, math.Cos(a)*hw*0.8, math.Sin(a)*hw*0.8, 0.5+0.12*float64(i%2))
		}
		b.bonfire(m, hw*0.5, 0, 0.08)
	case BUniversity, BTech:
		top(r*0.32, r*0.45)
		b.totem(m, hw*0.8, hw*0.7, 0.55)
	case BMining, BMill:
		b.palisade(m, v3(-hw*0.5, hw*0.92, 0.05), v3(hw*0.3, hw*0.92, 0.05), 0.24)
	case BSiege, BSpecA, BSpecB, BAirbase, BWonder:
		b.totem(m, hw*0.82, -hw*0.8, 0.6)
		if b.Age >= 2 {
			b.totem(m, hw*0.82, hw*0.8, 0.6)
		}
	}
}

func (b *fleBS) wheelD(m *Mesh, c V3, ax V3, r float64) {
	old := m.SetMat(MatPlank)
	m.Torus(c, ax, r*0.9, r*0.085, 14, 5, b.Wood.Scale(0.9))
	m.SetMat(MatMetal)
	m.Torus(c, ax, r*0.99, r*0.035, 14, 4, b.Iron)
	u := v3(0, 0, 1)
	v := ax.Cross(u).Norm()
	m.SetMat(MatPlank)
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		d := u.Mul(math.Cos(a)).Add(v.Mul(math.Sin(a)))
		m.Rod(c.Add(d.Mul(r*0.12)), c.Add(d.Mul(r*0.86)), r*0.06, r*0.04, 5, b.Wood)
		m.SetMat(MatMetal)
		m.Stud(c.Add(d.Mul(r*0.9)).Add(ax.Mul(r*0.08)), ax, r*0.03, r*0.02, b.Iron.Scale(1.4))
		m.SetMat(MatPlank)
	}
	m.LatheAxis(c.Add(ax.Mul(-r*0.16)), ax, r*0.32, [][2]float64{{0, 0.1 * r}, {0.3, 0.16 * r}, {0.7, 0.16 * r}, {1, 0.1 * r}}, 8, b.Wood.Scale(0.8), true)
	m.SetMat(MatMetal)
	m.LatheAxis(c.Add(ax.Mul(r*0.16)), ax, r*0.05, [][2]float64{{0, 0.07 * r}, {1, 0.04 * r}}, 6, b.Iron.Scale(1.3), true)
	m.SetMat(old)
}

func dlteRope(m *Mesh, a, c V3, sag, r float64, col RGB) {
	n := 5
	prev := a
	for i := 1; i <= n; i++ {
		t := float64(i) / float64(n)
		p := lerp3(a, c, t).Add(v3(0, 0, -math.Sin(t*math.Pi)*sag))
		m.Rod(prev, p, r, r, 3, col)
		prev = p
	}
}

var dlteOff = false

func dlteWallSeg(m *Mesh, b *fleBS, f Frame, x0, l, h, t, tp float64) {
	old := m.SetMat(MatFlat)
	line := b.Stone.Scale(0.55)
	yAt := func(s, z, e float64) float64 {
		return s * (t - tp*z/h + e)
	}
	P := func(x, s, z, e float64) V3 {
		return f.P(x, yAt(s, z, e), z)
	}
	ch, bl := 0.1, 0.19
	if b.Fac == fleAng {
		ch, bl = 0.085, 0.16
	}
	seed := int(math.Abs(f.X.X*7+f.X.Y*13)) + 1
	for _, s := range []float64{-1, 1} {
		row := 0
		for z := 0.14 + ch; z < h-0.06; z += ch {
			m.Face(line, P(x0, s, z-0.004, 0.003), P(l, s, z-0.004, 0.003), P(l, s, z+0.004, 0.003), P(x0, s, z+0.004, 0.003))
			for x := x0 + bl*(0.3+0.5*float64(row%2)); x < l-0.02; x += bl {
				m.Face(line, P(x-0.004, s, z-ch+0.004, 0.003), P(x+0.004, s, z-ch+0.004, 0.003), P(x+0.004, s, z-0.004, 0.003), P(x-0.004, s, z-0.004, 0.003))
			}
			if dtHash(row+seed, int(s+2)) > 0.45 {
				xa := x0 + (l-x0-bl)*dtHash(row, seed+int(s*3+5))
				c := b.Stone.Scale(0.88 + 0.22*dtHash(row, seed+9))
				m.Face(c, P(xa+0.008, s, z-ch+0.01, 0.005), P(xa+bl-0.008, s, z-ch+0.01, 0.005), P(xa+bl-0.008, s, z-0.01, 0.005), P(xa+0.008, s, z-0.01, 0.005))
			}
			row++
		}
	}
	if l-x0 > 0.3 {
		xm := (x0 + l) / 2
		m.SetMat(MatCut)
		for _, s := range []float64{-1, 1} {
			for k, zz := range [][2]float64{{0, 0.5}, {0.5, 0.86}} {
				z0, z1 := h*zz[0], h*zz[1]
				w := 0.055 - 0.012*float64(k)
				yi := yAt(s, z1, -0.01)
				yo := yAt(s, z0, 0.055-0.025*float64(k))
				y0, y1 := math.Min(yi, yo), math.Max(yi, yo)
				dtBBox(m, f, xm-w, xm+w, y0, y1, z0, z1, 0, b.Stone2.Scale(1.05-0.05*float64(k)))
			}
			p0, p1 := f.P(xm-0.045, yAt(s, h*0.86, 0.03), h*0.86), f.P(xm+0.045, yAt(s, h*0.86, 0.03), h*0.86)
			q0, q1 := f.P(xm-0.045, yAt(s, h*0.95, -0.005), h*0.95), f.P(xm+0.045, yAt(s, h*0.95, -0.005), h*0.95)
			m.Face(b.Stone2.Scale(1.15), p0, p1, q1, q0)
		}
	}
	switch b.Fac {
	case fleAshland:
		m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			for i, xx := range []float64{0.25, 0.75} {
				x := x0 + (l-x0)*xx
				z := h * (0.32 + 0.3*float64(i))
				m.Face(b.Iron.Scale(1.2), P(x-0.05, s, z-0.025, 0.007), P(x+0.05, s, z-0.025, 0.007), P(x+0.05, s, z+0.025, 0.007), P(x-0.05, s, z+0.025, 0.007))
				for _, dx := range []float64{-0.035, 0.035} {
					m.Stud(P(x+dx, s, z, 0.008), f.Y.Mul(s), 0.008, 0.006, b.Iron.Scale(1.5))
				}
			}
		}
		m.SetMat(MatFlat)
		for _, s := range []float64{-1, 1} {
			m.Face(hexc(0x1a1414), P(x0, s, 0.14, 0.004), P(l, s, 0.14, 0.004), P(l, s, 0.26, 0.004), P(x0, s, 0.22, 0.004))
		}
	case fleIronvale:
		m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			for x := x0 + 0.06; x < l; x += 0.12 {
				m.Stud(P(x, s, h*0.32, 0.006), f.Y.Mul(s), 0.008, 0.005, b.Trim)
			}
		}
	case fleAng:
		if b.Age >= 1 {
			m.SetMat(MatPlaster)
			snow := hexc(0xdfe8ee)
			for _, s := range []float64{-1, 1} {
				for x := x0; x < l-0.05; x += 0.16 {
					x1 := math.Min(l, x+0.16)
					hh := 0.05 + 0.03*dtHash(int(x*40), int(s+2))
					m.Face(snow.Scale(0.93+0.07*dtHash(int(x*40), 4)), f.P(x, yAt(s, 0, 0.07), 0.002), f.P(x1, yAt(s, 0, 0.07), 0.002), P(x1, s, 0.12+hh, 0.004), P(x, s, 0.12+hh*0.8, 0.004))
				}
			}
		}
	}
	m.SetMat(old)
}

func dlteWallPillar(m *Mesh, b *fleBS, cx, cy, h, r float64) {
	b.ringJoints(m, cx, cy, 0.14, h+0.05, r, r*0.92, 8, 0.1)
	if b.Fac == fleIronvale || b.Fac == fleAshland {
		old := m.SetMat(MatMetal)
		fleRingZ(m, cx, cy, []float64{h * 0.55, h * 0.6}, []float64{r*0.96 + 0.006, r*0.96 + 0.006}, 8, 0, b.Iron.Scale(1.2), false)
		m.SetMat(old)
	}
}

func dlteGobFence(m *Mesh, b *fleBS, f Frame, x0, l, h float64) {
	P := func(x, y, z float64) V3 {
		return f.P(x, y, z)
	}
	rope := hexc(0x7a6a4a)
	old := m.SetMat(MatCloth)
	n := int((l-x0)/0.085) + 1
	for i := 0; i < n; i += 2 {
		x := x0 + (l-x0)*(float64(i)+0.5)/float64(n)
		y := 0.02 * float64(i%2*2-1)
		for _, z := range []float64{h * 0.35, h * 0.7} {
			m.Torus(P(x, y, z), v3(0, 0, 1), 0.05, 0.007, 5, 3, rope.Scale(0.9+0.15*dtHash(i, int(z*10))))
		}
	}
	m.SetMat(MatBark)
	for x := x0 + 0.1; x < l-0.05; x += 0.2 {
		a := P(x, 0.08, 0.04)
		c := P(x, 0.3, 0.32)
		m.Rod(a, lerp3(a, c, 0.8), 0.02, 0.018, 5, b.Wood.Scale(0.8))
		m.Rod(lerp3(a, c, 0.8), c, 0.018, 0.002, 5, b.Wood.Mix(hexc(0xa08a68), 0.35))
	}
	if l-x0 > 0.3 {
		xm := (x0 + l) / 2
		m.SetMat(MatFur)
		sp := P(xm, 0.075, h*0.55)
		m.LatheAxis(sp, f.Y, 0.012, [][2]float64{{0, 0.09}, {1, 0.085}}, 8, b.Cloth.Mix(b.PC, 0.35), true)
		m.SetMat(MatMetal)
		m.Stud(sp.Add(f.Y.Mul(0.012)), f.Y, 0.025, 0.015, b.Iron.Scale(1.3))
		b.skull(m, P(xm+0.17, 0.07, h*0.82), 0.035)
	}
	m.SetMat(old)
}

func (b *fleBS) dlteFarm(m *Mesh, hw float64) {
	old := m.M
	stalk, head := hexc(0x7a7a44), hexc(0xb8a050)
	switch b.Fac {
	case fleAshland:
		stalk, head = hexc(0x55553a), hexc(0x7a5a3a)
	case fleAng:
		stalk, head = hexc(0x5c6a50), hexc(0x8c9a78)
	case fleGob:
		stalk, head = hexc(0x6a6a3c), hexc(0x9a7a4a)
	}
	n := 9
	m.SetMat(MatLeaf)
	for i := 0; i < n; i++ {
		y := -hw*0.85 + hw*1.7*(float64(i)+0.5)/float64(n)
		for j := 0; j < 9; j++ {
			x := -hw*0.74 + hw*1.4*(float64(j)+0.5)/9 + 0.03*dtHash(i, j)
			p := v3(x, y, 0.1)
			hh := 0.12 + 0.05*dtHash(j, i+3) + 0.02*float64(b.Age)
			for k := 0; k < 3; k++ {
				a := float64(k)*2.1 + dtHash(i, j)*3
				d := v3(math.Cos(a)*0.03, math.Sin(a)*0.03, hh)
				m.Face(stalk.Scale(0.85+0.2*dtHash(i+k, j)), p.Add(v3(-math.Sin(a)*0.012, math.Cos(a)*0.012, 0)), p.Add(v3(math.Sin(a)*0.012, -math.Cos(a)*0.012, 0)), p.Add(d))
			}
			if b.Age >= 1 {
				q := p.Add(v3(0, 0, hh))
				m.Face(head, q.Add(v3(-0.01, 0, -0.02)), q.Add(v3(0.01, 0, -0.02)), q.Add(v3(0, 0, 0.03)))
			}
		}
	}
	m.SetMat(MatFur)
	for i := 0; i <= b.Age; i++ {
		x, y := hw*0.8, -hw*0.75+float64(i)*0.22
		m.LatheAxis(v3(x, y, 0.05), v3(0, 0, 1), 0.2, [][2]float64{{0, 0.1}, {0.5, 0.095}, {0.85, 0.06}, {1, 0.01}}, 9, head.Scale(0.85+0.08*float64(i%2)), true)
		m.SetMat(MatCloth)
		m.Torus(v3(x, y, 0.13), v3(0, 0, 1), 0.098, 0.006, 9, 3, stalk.Scale(0.7))
		m.SetMat(MatFur)
	}
	if b.Fac == fleIronvale || b.Fac == fleAng {
		m.SetMat(MatCloth)
		dtBlobAt(m, v3(0.2, 0.1, 0.64), 0.04, 0.035, 0.045, 6, hexc(0xb09a70))
		m.SetMat(MatFur)
		m.LatheAxis(v3(0.2, 0.1, 0.67), v3(0, 0, 1), 0.07, [][2]float64{{0, 0.07}, {0.15, 0.07}, {0.2, 0.035}, {1, 0.01}}, 8, hexc(0x6a5a3a), true)
	}
	if b.Age >= 1 {
		wx, wy := -hw*0.25, hw*0.78
		m.SetMat(MatCut)
		fleRingZ(m, wx, wy, []float64{0.05, 0.2}, []float64{0.1, 0.1}, 8, 0, b.Stone2, false)
		b.ringJoints(m, wx, wy, 0.05, 0.2, 0.1, 0.1, 8, 0.05)
		m.SetMat(MatFlat)
		m.Face(hexc(0x101418), v3(wx-0.07, wy-0.07, 0.19), v3(wx+0.07, wy-0.07, 0.19), v3(wx+0.07, wy+0.07, 0.19), v3(wx-0.07, wy+0.07, 0.19))
		m.SetMat(MatBark)
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(wx+s*0.11, wy, 0.05), v3(wx+s*0.11, wy, 0.42), 0.012, 0.012, 5, b.Wood)
		}
		m.Rod(v3(wx-0.13, wy, 0.38), v3(wx+0.13, wy, 0.38), 0.01, 0.01, 5, b.Wood.Scale(0.85))
		m.SetMat(MatPlank)
		m.Extrude(Frame{v3(wx, wy, 0.42), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.15, 0}, {0, 0.1}, {0.15, 0}, {0.13, -0.01}, {0, 0.08}, {-0.13, -0.01}}, -0.1, 0.1, 0, b.Wood.Scale(0.9), b.Wood)
		m.SetMat(MatMetal)
		m.LatheAxis(v3(wx, wy, 0.22), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.025}, {1, 0.03}}, 6, b.Iron.Scale(1.2), true)
	}
	if b.Age >= 2 {
		m.SetMat(MatBark)
		bx, by := hw*0.55, hw*0.8
		m.Rod(v3(bx-0.15, by, 0.3), v3(bx+0.15, by, 0.3), 0.01, 0.01, 4, b.Wood)
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(bx+s*0.15, by, 0.05), v3(bx+s*0.15, by, 0.32), 0.012, 0.012, 4, b.Wood)
		}
		for i := 0; i < 3; i++ {
			x := bx - 0.08 + float64(i)*0.08
			m.Rod(v3(x, by+0.02, 0.06), v3(x, by+0.02, 0.36), 0.006, 0.006, 4, b.Wood.Scale(1.2))
			m.SetMat(MatMetal)
			fleBox(m, x, by+0.02, 0.08, 0.025, 0.004, 0.03, b.Iron.Scale(1.3), b.Iron.Scale(1.3))
			m.SetMat(MatBark)
		}
		m.SetMat(MatPlank)
		fleBox(m, hw*0.2, hw*0.82, 0.09, 0.12, 0.05, 0.04, b.Wood.Scale(0.9), hexc(0x30404a))
	}
	if b.Age >= 3 {
		cx, cy := hw*0.75, hw*0.3
		m.SetMat(MatPlank)
		fleBox(m, cx, cy, 0.14, 0.1, 0.08, 0.04, b.Wood, b.Wood.Scale(1.1))
		m.SetMat(MatFur)
		dtBlobAt(m, v3(cx, cy, 0.2), 0.08, 0.06, 0.04, 6, head.Scale(0.9))
		m.SetMat(MatBark)
		b.wheel(m, v3(cx+0.06, cy-0.09, 0.1), v3(0, 1, 0), 0.05)
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(cx-0.1, cy+s*0.06, 0.14), v3(cx-0.25, cy+s*0.07, 0.2), 0.008, 0.008, 4, b.Wood.Scale(0.85))
		}
	}
	m.SetMat(old)
}

func (b *fleBS) dlteLumber(m *Mesh, hw float64) {
	old := m.M
	pale := b.Wood.Mix(hexc(0xc8a878), 0.55)
	for i := 0; i < 3+b.Age; i++ {
		row, lv := i%3, i/3
		y := -0.4 + float64(row)*0.14 + float64(lv)*0.07
		z := 0.12 + float64(lv)*0.12
		m.SetMat(MatPlank)
		m.LatheAxis(v3(0.8, y, z), v3(1, 0, 0), 0.004, [][2]float64{{0, 0.056}, {1, 0.056}}, 8, pale, true)
		m.SetMat(MatFlat)
		m.Torus(v3(0.805, y, z), v3(1, 0, 0), 0.03, 0.003, 8, 3, b.Wood.Scale(0.8))
		m.SetMat(MatBark)
		for _, a := range []float64{0.6, 2.2} {
			p := v3(0.15, y+math.Cos(a)*0.061, z+math.Sin(a)*0.061)
			m.Face(b.Wood.Scale(0.6), p, p.Add(v3(0.65, 0, 0)), p.Add(v3(0.65, 0, 0.01)), p.Add(v3(0, 0, 0.01)))
		}
	}
	m.SetMat(MatPlank)
	for r := 0; r < 3+b.Age/2; r++ {
		for j := 0; j < 7; j++ {
			y := -0.55 + float64(j)*0.075 + 0.035*float64(r%2)
			z := 0.07 + float64(r)*0.055
			x := -0.62
			m.Extrude(Frame{v3(x, y, z), v3(0, 1, 0), v3(0, 0, 1), v3(1, 0, 0)}, [][2]float64{{-0.035, -0.025}, {0.035, -0.025}, {0, 0.03}}, 0, 0.22, 0, b.Wood.Scale(0.85+0.15*dtHash(r, j)), pale.Scale(0.95+0.1*dtHash(j, r)))
		}
	}
	m.SetMat(MatBark)
	for i, p := range [][2]float64{{0.72, 0.15}, {-0.1, 0.85}, {0.82, 0.88}} {
		if i > b.Age {
			break
		}
		m.LatheAxis(v3(p[0], p[1], 0.04), v3(0, 0, 1), 0.09, [][2]float64{{0, 0.09}, {0.3, 0.07}, {1, 0.065}}, 8, b.Wood.Scale(0.8), false)
		m.SetMat(MatPlank)
		m.LatheAxis(v3(p[0], p[1], 0.13), v3(0, 0, 1), 0.004, [][2]float64{{0, 0.064}, {1, 0.064}}, 8, pale, true)
		m.SetMat(MatBark)
		for k := 0; k < 3; k++ {
			a := float64(k)*2.1 + float64(i)
			m.Rod(v3(p[0], p[1], 0.08), v3(p[0]+math.Cos(a)*0.13, p[1]+math.Sin(a)*0.13, 0.04), 0.03, 0.008, 4, b.Wood.Scale(0.75))
		}
	}
	m.SetMat(MatFlat)
	for i := 0; i < 10; i++ {
		a := float64(i) * 2.39
		r := 0.08 + 0.1*dtHash(i, 7)
		p := v3(0.5+math.Cos(a)*r, 0.5+math.Sin(a)*r, 0.053)
		m.Face(pale.Scale(0.9+0.15*dtHash(i, 3)), p, p.Add(v3(0.025, 0.006, 0)), p.Add(v3(0.008, 0.02, 0)))
	}
	for _, s := range []float64{-1, 1} {
		base := v3(-0.05, 0.62+s*0.08, 0.05)
		top := base.Add(v3(-0.04, 0, 0.3))
		m.SetMat(MatBark)
		m.Rod(base, top, 0.008, 0.008, 4, b.Wood.Scale(1.15))
		m.SetMat(MatMetal)
		m.Extrude(Frame{top.Add(v3(0, 0, -0.04)), v3(0, s, 0), v3(1, 0, 0), v3(0, 0, 1)}, [][2]float64{{0, -0.02}, {0.06, -0.035}, {0.065, 0.035}, {0, 0.02}}, -0.004, 0.004, 0, b.Iron.Scale(1.4), b.Iron.Scale(1.6))
	}
	if b.Age >= 1 {
		cx, cy := 0.25, -0.78
		m.SetMat(MatPlank)
		fleBox(m, cx, cy, 0.15, 0.22, 0.09, 0.02, b.Wood.Scale(0.95), b.Wood)
		for _, s := range []float64{-1, 1} {
			fleBox(m, cx, cy+s*0.09, 0.19, 0.22, 0.01, 0.03, b.Wood.Scale(0.85), b.Wood)
			b.wheel(m, v3(cx, cy+s*0.11, 0.1), v3(0, 1, 0), 0.07)
		}
		m.SetMat(MatBark)
		for k := 0; k < 3; k++ {
			m.Rod(v3(cx-0.26, cy-0.05+float64(k)*0.05, 0.21+0.02*float64(k%2)), v3(cx+0.24, cy-0.05+float64(k)*0.05, 0.21+0.02*float64(k%2)), 0.025, 0.025, 6, b.Wood.Mix(hexc(0x8a6a48), 0.3))
		}
		m.Rod(v3(cx-0.22, cy, 0.13), v3(cx-0.45, cy, 0.08), 0.01, 0.01, 4, b.Wood.Scale(0.8))
	}
	m.SetMat(old)
}

func (b *fleBS) dlteObelisk(m *Mesh, x, y, r, h float64, glow bool) {
	old := m.M
	m.SetMat(MatCut)
	fleBlk(m, x, y, 0.1, 0.13, r*2.3, r*2.3, r*2.1, r*2.1, b.Stone2.Scale(0.95), b.Stone2.Scale(1.15))
	face := func(a, u, z, e float64) V3 {
		t := (z - 0.1) / (h*0.88 - 0.1)
		rr := r + (r*0.6-r)*t
		n, tv := v3(math.Cos(a), math.Sin(a), 0), v3(-math.Sin(a), math.Cos(a), 0)
		return v3(x, y, z).Add(n.Mul(rr + e)).Add(tv.Mul(u * rr))
	}
	mark := b.Glow
	if !glow {
		mark = b.Stone.Scale(0.5)
	}
	for _, fa := range []float64{math.Pi / 4, -math.Pi / 4, 3 * math.Pi / 4} {
		m.SetMat(MatFlat)
		for _, u := range []float64{-0.72, 0.72} {
			m.Face(b.Stone.Scale(0.55), face(fa, u-0.05, 0.16, 0.003), face(fa, u+0.05, 0.16, 0.003), face(fa, u+0.05, h*0.8, 0.003), face(fa, u-0.05, h*0.8, 0.003))
		}
		for i := 0; i < 3; i++ {
			z := 0.22 + (h*0.6-0.22)*float64(i)/2
			c := mark.Scale(0.75 + 0.2*float64(i%2))
			p0, p1 := face(fa, -0.3, z, 0.004), face(fa, 0.3, z+0.07, 0.004)
			p2, p3 := face(fa, 0, z-0.02, 0.004), face(fa, 0, z+0.1, 0.004)
			d := v3(0, 0, 0.007)
			if glow {
				m.Glow(c, p0.Sub(d), p1.Sub(d), p1.Add(d), p0.Add(d))
				m.Glow(c, p2.Add(v3(-0.004, -0.004, 0)), p2.Add(v3(0.004, 0.004, 0)), p3.Add(v3(0.004, 0.004, 0)), p3.Add(v3(-0.004, -0.004, 0)))
			} else {
				m.Face(c, p0.Sub(d), p1.Sub(d), p1.Add(d), p0.Add(d))
				m.Face(c, p2.Add(v3(-0.004, -0.004, 0)), p2.Add(v3(0.004, 0.004, 0)), p3.Add(v3(0.004, 0.004, 0)), p3.Add(v3(-0.004, -0.004, 0)))
			}
		}
	}
	m.SetMat(MatMetal)
	for _, zz := range []float64{0.18, 0.62} {
		z := 0.1 + (h*0.88-0.1)*zz
		rr := r + (r*0.6-r)*zz
		fleRingZ(m, x, y, []float64{z, z + 0.03}, []float64{rr + 0.006, rr + 0.006 - 0.0012}, 4, math.Pi/4, b.Iron.Scale(1.25), false)
	}
	zc := h * 0.88
	fleRingZ(m, x, y, []float64{zc - 0.02, zc + 0.02}, []float64{r*0.62 + 0.008, r*0.6 + 0.008}, 4, math.Pi/4, b.Iron.Scale(1.4), false)
	m.SetMat(old)
}

func (b *fleBS) dlteAltar(m *Mesh, hw float64) {
	old := m.M
	for i := 0; i < 3; i++ {
		r := hw * (0.75 - 0.16*float64(i))
		z0, z1 := 0.06+float64(i)*0.12, 0.18+float64(i)*0.12
		b.joints(m, 0, 0, r*2, r*2, r*2-0.04, r*2-0.04, z0, z1, 0.06, 0.2, b.Stone2.Scale(0.6))
		m.SetMat(MatCut)
		for ax := 0; ax < 2; ax++ {
			p0 := dlteFaceP(0, 0, r*2, r*2, r*2-0.04, r*2-0.04, z0, z1, ax, -1, z1-0.012, 0.006)
			p1 := dlteFaceP(0, 0, r*2, r*2, r*2-0.04, r*2-0.04, z0, z1, ax, 1, z1-0.012, 0.006)
			m.Face(b.Stone2.Scale(1.2), p0, p1, p1.Add(v3(0, 0, 0.012)), p0.Add(v3(0, 0, 0.012)))
		}
	}
	m.SetMat(MatCut)
	r0 := hw * 0.75
	for i := 0; i < 3; i++ {
		fleBox(m, r0+0.08-float64(i)*0.07, 0, 0.08+float64(i)*0.06, 0.05, 0.22, 0.03, b.Stone2.Scale(1.05), b.Stone2.Scale(1.2))
	}
	m.SetMat(MatFlat)
	for i := 0; i < 4+2*b.Age; i++ {
		a := float64(i)*2*math.Pi/float64(4+2*b.Age) + 0.3
		p := v3(math.Cos(a)*hw*0.62, math.Sin(a)*hw*0.62, 0.18)
		if math.Cos(a)+math.Sin(a) < -0.6 {
			continue
		}
		m.SetMat(MatCloth)
		m.Rod(p, p.Add(v3(0, 0, 0.06)), 0.012, 0.011, 5, hexc(0xd8d0b8))
		m.SetMat(MatFlat)
		m.GlowDot(b.Glow.Mix(hexc(0xffd080), 0.5), p.Add(v3(0, 0, 0.08)), 0.018)
	}
	if b.Fac != fleAng {
		for _, p := range [][2]float64{{0.55, 0.62}, {0.62, -0.5}} {
			b.skull(m, v3(hw*p[0], hw*p[1], 0.31), 0.035)
		}
	}
	if b.Age >= 2 {
		m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			base := v3(hw*0.9, s*hw*0.35, 0.05)
			m.Rod(base, base.Add(v3(0, 0, 0.45)), 0.02, 0.016, 6, b.Iron.Scale(1.2))
			for k := 0; k < 5; k++ {
				t := float64(k) / 4
				p := lerp3(base.Add(v3(0, 0, 0.42)), v3(hw*0.62, s*hw*0.15, 0.32), t).Add(v3(0, 0, -0.06*math.Sin(t*math.Pi)))
				m.Torus(p, v3(0, 1, 0).Mul(float64(k%2)).Add(v3(1, 0, 0).Mul(float64(1-k%2))), 0.016, 0.004, 5, 3, b.Iron.Scale(1.35))
			}
		}
	}
	m.SetMat(old)
}

func (b *fleBS) dlteStones(m *Mesh, hw float64) {
	old := m.M
	m.SetMat(MatCut)
	fleRingZ(m, 0, 0, []float64{0.05, 0.075}, []float64{hw * 0.86, hw * 0.84}, 16, 0, b.Stone2.Scale(0.95), true)
	m.SetMat(MatFlat)
	line := b.Stone2.Scale(0.55)
	for i := 0; i < 16; i++ {
		a := float64(i) * math.Pi / 8
		p0, p1 := v3(math.Cos(a)*hw*0.25, math.Sin(a)*hw*0.25, 0.077), v3(math.Cos(a)*hw*0.85, math.Sin(a)*hw*0.85, 0.077)
		d := v3(-math.Sin(a), math.Cos(a), 0).Mul(0.005)
		m.Face(line, p0.Sub(d), p1.Sub(d), p1.Add(d), p0.Add(d))
	}
	for _, rr := range []float64{0.25, 0.5} {
		m.Torus(v3(0, 0, 0.077), v3(0, 0, 1), hw*rr, 0.005, 16, 2, line)
	}
	for i := 0; i < 8; i++ {
		a := float64(i)*math.Pi/4 + math.Pi/8
		p := v3(math.Cos(a)*hw*0.38, math.Sin(a)*hw*0.38, 0.079)
		t := v3(-math.Sin(a), math.Cos(a), 0)
		o := v3(math.Cos(a), math.Sin(a), 0)
		m.Glow(b.Glow.Scale(0.8), p.Add(t.Mul(-0.04)).Add(o.Mul(-0.01)), p.Add(t.Mul(0.04)).Add(o.Mul(-0.01)), p.Add(o.Mul(0.035)))
	}
	if b.Fac == fleGob {
		m.SetMat(old)
		return
	}
	m.SetMat(MatCut)
	for i := 0; i < 2+2*b.Age; i++ {
		a := float64(i)*2*math.Pi/float64(2+2*b.Age) + math.Pi/6
		x, y := math.Cos(a)*hw*0.92, math.Sin(a)*hw*0.92
		fleBlk(m, x, y, 0.05, 0.22, 0.09, 0.07, 0.07, 0.05, b.Stone.Scale(1.05), b.Stone2.Scale(1.1))
		m.SetMat(MatFlat)
		m.Glow(b.Glow.Scale(0.7), v3(x+math.Cos(a)*0.046, y+math.Sin(a)*0.036, 0.1), v3(x+math.Cos(a)*0.046, y+math.Sin(a)*0.036, 0.17), v3(x+math.Cos(a)*0.042+math.Sin(a)*0.02, y+math.Sin(a)*0.034-math.Cos(a)*0.02, 0.14))
		m.SetMat(MatCut)
	}
	m.SetMat(old)
}

func (b *fleBS) dlteBlackspire(m *Mesh, hw float64) {
	for i := 0; i < 3; i++ {
		r := hw * (0.85 - 0.18*float64(i))
		z := 0.05 + float64(i)*0.9
		b.ringJoints(m, 0, 0, z, z+0.9, r, r*0.88, 8, 0.15)
		b.corbels(m, 0, 0, z+0.88, r*0.9, 16)
	}
	z0, H := 2.75, 6.0
	b.ringJoints(m, 0, 0, z0, z0+H*0.4, 1.1, 0.85, 6, 0.2)
	b.ringJoints(m, 0, 0, z0+H*0.4, z0+H*0.75, 0.85, 0.7, 6, 0.2)
	old := m.SetMat(MatFlat)
	for i := 0; i < 3; i++ {
		r := hw*(0.85-0.18*float64(i))*0.94 + 0.02
		z := 0.05 + float64(i)*0.9 + 0.45
		for j := 0; j < 8; j++ {
			a := float64(j) * math.Pi / 4
			if math.Cos(a)+math.Sin(a) < -0.3 {
				continue
			}
			p := v3(math.Cos(a)*r, math.Sin(a)*r, z)
			t := v3(-math.Sin(a), math.Cos(a), 0).Mul(0.025)
			m.Glow(hexc(0xc03a14), p.Sub(t), p.Add(t), p.Add(t).Add(v3(0, 0, 0.14)), p.Sub(t).Add(v3(0, 0, 0.14)))
		}
	}
	m.SetMat(old)
}

func (b *fleBS) dlteSpirekeep(m *Mesh, hw float64) {
	z0, H := 0.45, 8.3
	b.ringJoints(m, 0, 0, z0, z0+H*0.5, 0.85, 0.7, 8, 0.28)
	b.ringJoints(m, 0, 0, 0.12, 0.35, hw*0.95, hw*0.92, 24, 0.08)
	old := m.SetMat(MatMetal)
	for _, zz := range []float64{0.2, 0.5, 0.8} {
		z := z0 + H*zz
		r := 0.85 - 0.25*zz + 0.01
		fleRingZ(m, 0, 0, []float64{z, z + 0.06}, []float64{r, r}, 8, 0, hexc(0x3a3e42), false)
	}
	m.SetMat(old)
}

func (b *fleBS) dlteBarrow(m *Mesh, hw float64) {
	old := m.M
	hh := 0.9 + 0.05*float64(b.Age)
	cx := -hw * 0.15
	zs := []float64{0.04, hh * 0.45, hh * 0.85, hh}
	rs := []float64{hw * 0.78, hw * 0.68, hw * 0.4, hw * 0.12}
	zAt := func(r float64) float64 {
		for i := 1; i < len(rs); i++ {
			if r >= rs[i] {
				t := (rs[i-1] - r) / (rs[i-1] - rs[i])
				return zs[i-1] + (zs[i]-zs[i-1])*t
			}
		}
		return hh
	}
	grass := hexc(0x5a6a48)
	m.SetMat(MatLeaf)
	for i := 0; i < 70; i++ {
		a := float64(i) * 2.39996
		if math.Cos(a)+math.Sin(a) < -0.5 {
			continue
		}
		r := hw * (0.15 + 0.6*dtHash(i, 11))
		p := v3(cx+math.Cos(a)*r, math.Sin(a)*r, zAt(r)*0.97)
		hgt := 0.05 + 0.04*dtHash(i, 5)
		c := grass.Scale(0.8 + 0.35*dtHash(i, 2))
		if b.Fac == fleAng && dtHash(i, 9) > 0.7 {
			c = hexc(0xc8d4da)
		}
		for k := 0; k < 2; k++ {
			ak := a + float64(k)*1.6
			d := v3(math.Cos(ak)*0.02, math.Sin(ak)*0.02, 0)
			m.Face(c, p.Sub(d), p.Add(d), p.Add(v3(0.01*float64(k), 0.008, hgt)))
		}
	}
	m.SetMat(MatCut)
	fleBlk(m, cx, 0, hh-0.05, hh+0.35, 0.12, 0.09, 0.07, 0.05, b.Stone, b.Stone2.Scale(1.1))
	m.SetMat(MatFlat)
	m.Glow(b.Glow.Scale(0.7), v3(cx+0.051, -0.015, hh+0.1), v3(cx+0.051, 0.015, hh+0.1), v3(cx+0.042, 0, hh+0.24))
	for _, s := range []float64{-1, 1} {
		for k := 0; k < 4; k++ {
			z := 0.15 + float64(k)*0.11
			y := s * 0.25
			m.Face(b.Stone2.Scale(0.6), v3(hw*0.5+0.075, y-0.05, z), v3(hw*0.5+0.075, y+0.05, z+0.03), v3(hw*0.5+0.075, y+0.05, z+0.045), v3(hw*0.5+0.075, y-0.05, z+0.015))
		}
	}
	for _, y := range []float64{-0.12, 0.12} {
		m.Face(b.Stone2.Scale(0.6), v3(hw*0.5+0.101, y-0.004, 0.6), v3(hw*0.5+0.101, y+0.004, 0.6), v3(hw*0.5+0.101, y+0.004, 0.72), v3(hw*0.5+0.101, y-0.004, 0.72))
	}
	m.SetMat(MatCut)
	for i := 0; i < 4; i++ {
		x := hw*0.62 + float64(i)*0.1
		if x > hw*0.95 {
			break
		}
		fleBox(m, x, 0.02*dtHash(i, 4)-0.01, 0.055, 0.04, 0.12+0.02*dtHash(i, 6), 0.008, b.Stone2.Scale(0.9+0.1*dtHash(i, 1)), b.Stone2.Scale(1.05))
	}
	if b.Age >= 2 {
		m.SetMat(MatMetal)
		p := v3(hw*0.72, 0.38, 0.06)
		m.LatheAxis(p, v3(0, 0, 1), 0.07, [][2]float64{{0, 0.045}, {0.5, 0.04}, {1, 0.005}}, 8, hexc(0x6a6050), true)
		m.Rod(v3(hw*0.68, -0.4, 0.06), v3(hw*0.78, -0.32, 0.3), 0.008, 0.004, 4, hexc(0x7a6a58))
		m.Rod(v3(hw*0.7, -0.42, 0.14), v3(hw*0.7, -0.34, 0.15), 0.008, 0.008, 4, hexc(0x5a4a38))
	}
	m.SetMat(old)
}

func (b *fleBS) dlteGate(m *Mesh, L, h, dz, dh float64) {
	old := m.M
	if b.Fac != fleGob {
		b.joints(m, L/2, 0.5, L-1.2, 0.44, L-1.2, 0.42, h*0.72, h*0.95, 0.07, 0.18, b.Stone.Scale(0.55))
	}
	if dh > 0.04 {
		m.SetMat(MatFlat)
		n := int((L-1.45)/0.09) + 1
		for _, v := range []float64{0.459, 0.541} {
			for i := 1; i < n; i++ {
				u := 0.725 + (L-1.45)*float64(i)/float64(n)
				m.Face(b.Wood.Scale(0.45), v3(u-0.004, v, dz+0.03), v3(u+0.004, v, dz+0.03), v3(u+0.004, v, dz+dh), v3(u-0.004, v, dz+dh))
			}
		}
		m.SetMat(MatMetal)
		for _, z := range []float64{0.25, 0.6} {
			for i := 0; i < n; i++ {
				u := 0.725 + (L-1.45)*(float64(i)+0.5)/float64(n)
				m.Stud(v3(u, 0.545, dz+dh*z+0.02), v3(0, 1, 0), 0.01, 0.007, b.Iron.Scale(1.5))
			}
		}
		for _, u := range []float64{L/2 - 0.12, L/2 + 0.12} {
			m.Torus(v3(u, 0.555, dz+dh*0.45), v3(0, 1, 0), 0.035, 0.007, 8, 3, b.Iron.Scale(1.4))
		}
	}
	m.SetMat(old)
}

func (b *fleBS) dlteMumakPen(m *Mesh, hw float64) {
	old := m.M
	m.SetMat(MatBark)
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(hw*0.95, s*0.55, 0.05), v3(hw*0.95, s*0.55, 1.05), 0.06, 0.05, 7, b.Wood.Scale(0.85))
	}
	m.Rod(v3(hw*0.95, -0.62, 1.0), v3(hw*0.95, 0.62, 1.0), 0.055, 0.055, 7, b.Wood.Scale(0.9))
	m.SetMat(MatCloth)
	for _, s := range []float64{-1, 1} {
		m.Torus(v3(hw*0.95, s*0.55, 1.0), v3(0, 1, 0), 0.07, 0.01, 6, 3, hexc(0x8a7a5a))
	}
	b.skull(m, v3(hw*0.97, 0, 1.08), 0.07)
	m.SetMat(MatPlank)
	tx, ty := hw*0.35, hw*0.6
	fleBox(m, tx, ty, 0.12, 0.3, 0.08, 0.06, b.Wood.Scale(0.9), b.Wood)
	m.SetMat(MatLeaf)
	fleBox(m, tx, ty, 0.18, 0.27, 0.06, 0.01, hexc(0x6a6a3a), hexc(0x7a7a44))
	m.SetMat(MatBark)
	px, py := hw*0.15, -hw*0.55
	m.Rod(v3(px, py, 0.05), v3(px, py, 0.6), 0.05, 0.045, 7, b.Wood.Scale(0.8))
	m.SetMat(MatMetal)
	m.Torus(v3(px, py, 0.45), v3(0, 0, 1), 0.06, 0.012, 8, 3, b.Iron.Scale(1.3))
	for k := 0; k < 6; k++ {
		t := float64(k) / 5
		p := lerp3(v3(px+0.05, py, 0.45), v3(px+0.5, py+0.25, 0.06), t)
		m.Torus(p, v3(0, 1, 0).Mul(float64(k%2)).Add(v3(1, 0, 0).Mul(float64(1-k%2))), 0.025, 0.006, 5, 3, b.Iron.Scale(1.35))
	}
	if b.Age >= 1 {
		hx, hy := -hw*0.05, -hw*0.05
		m.SetMat(MatPlank)
		fleBox(m, hx, hy, 0.3, 0.22, 0.18, 0.02, b.Wood.Scale(0.9), b.Wood)
		m.SetMat(MatBark)
		for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			m.Rod(v3(hx+q[0]*0.2, hy+q[1]*0.16, 0.05), v3(hx+q[0]*0.2, hy+q[1]*0.16, 0.3), 0.018, 0.018, 5, b.Wood.Scale(0.8))
			m.Rod(v3(hx+q[0]*0.18, hy+q[1]*0.14, 0.32), v3(hx+q[0]*0.18, hy+q[1]*0.14, 0.62), 0.012, 0.012, 4, b.Wood)
		}
		m.SetMat(MatCloth)
		m.Face(b.Mark.Scale(0.8), v3(hx+0.19, hy-0.14, 0.45), v3(hx+0.19, hy+0.14, 0.45), v3(hx+0.19, hy+0.14, 0.62), v3(hx+0.19, hy-0.14, 0.62))
	}
	m.SetMat(MatFur)
	for i := 0; i < 2+b.Age; i++ {
		x, y := hw*0.7-float64(i%2)*0.2, -hw*0.75+float64(i/2)*0.18
		m.LatheAxis(v3(x, y-0.08, 0.12), v3(0, 1, 0), 0.16, [][2]float64{{0, 0.07}, {1, 0.07}}, 8, hexc(0x9a8a50).Scale(0.9+0.08*float64(i%2)), true)
	}
	m.SetMat(old)
}

func (b *fleBS) dlteTowerYard(m *Mesh, hw, r float64) {
	old := m.M
	rb := r * 1.22
	if b.Fac == fleAshland {
		rb = r * 1.35
	}
	if b.Fac != fleGob {
		dh := 0.28
		b.door(m, v3(rb-0.02, 0, 0.05), 0, 0.17, dh)
		m.SetMat(MatBark)
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(rb+0.12, s*0.12, 0.05), v3(rb+0.12, s*0.12, dh+0.07), 0.012, 0.012, 5, b.Wood.Scale(0.85))
		}
		m.SetMat(b.RM)
		rc := b.Roof
		if b.Fac == fleIronvale {
			rc = b.Iron.Scale(1.2)
		}
		m.Face(rc, v3(rb-0.03, -0.16, dh+0.16), v3(rb-0.03, 0.16, dh+0.16), v3(rb+0.17, 0.16, dh+0.07), v3(rb+0.17, -0.16, dh+0.07))
		m.Face(rc.Scale(0.8), v3(rb+0.17, -0.16, dh+0.07), v3(rb+0.17, 0.16, dh+0.07), v3(rb+0.17, 0.16, dh+0.05), v3(rb+0.17, -0.16, dh+0.05))
		m.SetMat(MatCut)
		fleBox(m, rb+0.1, 0, 0.065, 0.07, 0.13, 0.015, b.Stone2.Scale(1.05), b.Stone2.Scale(1.15))
	}
	if b.Age >= 1 {
		b.barrels(m, -hw*0.8, hw*0.6, 3)
	}
	if b.Age >= 2 {
		x, y := hw*0.55, -hw*0.75
		m.SetMat(MatBark)
		m.Rod(v3(x-0.14, y, 0.25), v3(x+0.14, y, 0.25), 0.009, 0.009, 4, b.Wood)
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(x+s*0.14, y, 0.05), v3(x+s*0.14, y, 0.27), 0.012, 0.012, 4, b.Wood)
		}
		for i := 0; i < 4; i++ {
			px := x - 0.1 + float64(i)*0.065
			m.SetMat(MatBark)
			m.Rod(v3(px, y+0.03, 0.05), v3(px, y-0.01, 0.48), 0.006, 0.006, 4, b.Wood.Scale(1.15))
			m.SetMat(MatMetal)
			xpcSpike(m, v3(px, y-0.01, 0.48), v3(px, y-0.012, 0.55), 0.012, b.Iron.Scale(1.4))
		}
		b.brazier(m, v3(hw*0.8, hw*0.45, 0.05), 0.06)
	}
	if b.Age >= 3 {
		m.SetMat(MatBark)
		for i := 0; i < 10; i++ {
			a := float64(i)*2*math.Pi/10 + 0.3
			if math.Cos(a)+math.Sin(a) < -0.4 || (math.Abs(math.Sin(a)) < 0.4 && math.Cos(a) > 0) {
				continue
			}
			p := v3(math.Cos(a)*hw*0.86, math.Sin(a)*hw*0.86, 0.05)
			q := p.Add(v3(math.Cos(a)*0.12, math.Sin(a)*0.12, 0.28))
			m.Rod(p, q, 0.018, 0.002, 5, b.Wood.Scale(0.8))
		}
	}
	m.SetMat(old)
}

func (b *fleBS) dlteRift(m *Mesh, hw, x, h float64, giant bool) {
	old := m.M
	m.SetMat(MatFlat)
	for i := 0; i < 3; i++ {
		t := float64(i) / 2
		px := x - 0.15 - t*0.5
		m.Glow(hexc(0xff7a30).Mix(hexc(0xa02010), t), v3(px-0.08, -0.05, 0.068), v3(px+0.08, -0.05, 0.068), v3(px+0.08, 0.05, 0.068), v3(px-0.08, 0.05, 0.068))
	}
	m.GlowDot(hexc(0xff8a40), v3(x-0.35, 0, 0.12), 0.07)
	m.SetMat(MatBark)
	fh := h * 0.42
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(x-0.02, s*0.16, 0.05), v3(x-0.04, s*0.14, fh), 0.03, 0.026, 6, b.Wood.Scale(0.85))
	}
	m.Rod(v3(x-0.04, -0.22, fh-0.02), v3(x-0.04, 0.22, fh+0.02), 0.032, 0.032, 6, b.Wood.Scale(0.9))
	m.Rod(v3(x-0.03, -0.14, 0.12), v3(x-0.03, 0.14, fh-0.06), 0.014, 0.014, 4, b.Wood.Scale(0.8))
	m.SetMat(MatCloth)
	for _, s := range []float64{-1, 1} {
		m.Torus(v3(x-0.04, s*0.14, fh), v3(0, 0, 1), 0.04, 0.008, 6, 3, hexc(0x7a6a4a))
	}
	b.skull(m, v3(x+0.0, 0, fh+0.07), 0.04)
	m.SetMat(MatBark)
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(x-0.12, s*0.05, 0.3), v3(x-0.42, s*0.05, 0.06), 0.008, 0.008, 4, b.Wood.Scale(1.1))
	}
	for k := 1; k < 5; k++ {
		t := float64(k) / 5
		p := lerp3(v3(x-0.12, 0, 0.3), v3(x-0.42, 0, 0.06), t)
		m.Rod(p.Add(v3(0, -0.05, 0)), p.Add(v3(0, 0.05, 0)), 0.006, 0.006, 4, b.Wood.Scale(1.1))
	}
	if b.Age >= 1 {
		for _, s := range []float64{-1, 1} {
			p := v3(x+0.25, s*0.3, 0.05)
			m.SetMat(MatBark)
			m.Rod(p, p.Add(v3(0, 0, 0.42)), 0.012, 0.01, 4, b.Wood.Scale(0.8))
			m.SetMat(MatFlat)
			m.Glow(b.Glow, p.Add(v3(-0.025, 0, 0.42)), p.Add(v3(0.025, 0, 0.42)), p.Add(v3(0, 0, 0.52)))
		}
		b.bones(m, x+0.35, -hw*0.7)
	}
	if b.Age >= 2 {
		m.SetMat(MatBark)
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(x+0.38, s*0.24, 0.05), v3(x+0.38, s*0.24, fh+0.1), 0.012, 0.012, 4, b.Wood)
		}
		m.SetMat(MatFur)
		m.Face(b.Cloth.Mix(b.PC, 0.25), v3(x-0.04, -0.26, fh+0.06), v3(x-0.04, 0.26, fh+0.06), v3(x+0.4, 0.26, fh+0.1), v3(x+0.4, -0.26, fh+0.1))
	}
	if b.Age >= 3 {
		p := v3(hw*0.85, hw*0.2, 0.05)
		m.SetMat(MatBark)
		m.Rod(p, p.Add(v3(0, 0, 0.7)), 0.014, 0.01, 5, b.Wood.Scale(0.75))
		for k := 0; k < 3; k++ {
			b.skull(m, p.Add(v3(0.01, 0, 0.45+float64(k)*0.12)), 0.035)
		}
	}
	if giant {
		m.SetMat(MatBark)
		cb := v3(hw*0.55, -hw*0.75, 0.06)
		m.Rod(cb, cb.Add(v3(-0.55, 0.12, 0.08)), 0.035, 0.08, 7, b.Wood.Scale(0.8))
		for k := 0; k < 3; k++ {
			a := float64(k) * 2.1
			q := cb.Add(v3(-0.45, 0.1, 0.08)).Add(v3(0, math.Cos(a)*0.08, math.Sin(a)*0.08))
			m.SetMat(MatMetal)
			xpcSpike(m, q, q.Add(v3(0, math.Cos(a)*0.06, math.Sin(a)*0.06)), 0.015, b.Iron.Scale(1.3))
		}
		m.SetMat(MatRock)
		for k := 0; k < 3+b.Age; k++ {
			a := float64(k) * 2.4
			fleRock(m, v3(hw*0.75+math.Cos(a)*0.12, hw*0.55+math.Sin(a)*0.12, 0.1+0.06*float64(k/3)), 0.09, b.Stone2, k+20)
		}
	}
	m.SetMat(old)
}

func dlteRock(m *Mesh, p V3, r float64, col RGB, seed int) {
	m.SetMat(MatRock)
	n, st := 8, 5
	var prev []V3
	for i := 0; i <= st; i++ {
		la := -math.Pi/2 + math.Pi*float64(i)/float64(st)
		cur := make([]V3, n)
		for j := 0; j < n; j++ {
			a := float64(j)/float64(n)*2*math.Pi + 0.4*float64(i)
			k := r * (0.78 + 0.4*dtHash(seed*31+i, j))
			rr := math.Max(0.12, math.Cos(la))
			cur[j] = p.Add(v3(math.Cos(a)*rr*k, math.Sin(a)*rr*k*0.9, math.Sin(la)*r*0.85))
		}
		if i > 0 {
			for j := 0; j < n; j++ {
				q := (j + 1) % n
				cc := col.Scale(0.85 + 0.3*dtHash(seed+i*7, j))
				m.Face(cc, prev[j], prev[q], cur[q])
				m.Face(cc.Scale(0.95), prev[j], cur[q], cur[j])
			}
		} else {
			m.Face(col.Scale(0.8), cur...)
		}
		prev = cur
	}
	m.Face(col.Scale(1.1), prev...)
}

func flgBranch(m *Mesh, a, b V3, r0, r1, seed float64, col RGB) {
	ks := make([]DtK, 5)
	for i := range ks {
		t := float64(i) / 4
		r := (r0 + (r1-r0)*t) * (1 + 0.13*math.Sin(seed*7.3+float64(i)*2.4))
		ks[i] = DtK{T: t, W: r, F: r * (1 + 0.1*math.Sin(seed*3.1+float64(i)*1.7)), B: r * 0.96}
	}
	n := 10
	switch {
	case r0 < 0.03:
		n = 5
	case r0 < 0.06:
		n = 7
	}
	up := v3(0.3, 0.2, 1)
	if d := b.Sub(a).Norm(); math.Abs(d.Dot(up.Norm())) > 0.95 {
		up = v3(1, 0.2, 0)
	}
	dtLoft(m, []V3{a, b}, up, ks, n, 5, col)
}

func flgTuft(m *Mesh, p V3, r, seed float64, col RGB) {
	defer m.SetMat(m.SetMat(MatLeaf))
	si := int(seed*13) + 5
	ax := v3(math.Sin(seed*3.1)*0.5, math.Cos(seed*2.3)*0.5, 1).Norm()
	f := FrameAlong(p.Sub(ax.Mul(r*0.2)), p.Add(ax), v3(1, 0.2, 0))
	dtBlob(m, f, r*0.62, r*0.8, r*0.74, 8, col.Scale(0.9))
	dir := func(i int) V3 {
		a := (float64(i) + dtHash(i, si)) * 2.39996
		z := 0.9 - 1.5*dtHash(i+7, si)
		q := math.Sqrt(math.Max(0, 1-z*z))
		return v3(math.Cos(a)*q, math.Sin(a)*q, z)
	}
	for i := 0; i < 5; i++ {
		d := dir(i)
		dtBlobAt(m, p.Add(d.Mul(r*0.58)), r*0.44, r*0.44, r*0.36, 6, col.Scale(0.94+0.2*dtHash(i, si+3)))
	}
	for i := 5; i < 16; i++ {
		d := dir(i)
		sd := d.Cross(v3(0, 0, 1))
		if sd.Len() < 1e-6 {
			sd = v3(1, 0, 0)
		}
		sd = sd.Norm().Mul(r * 0.17)
		base := p.Add(d.Mul(r * 0.8))
		tip := base.Add(d.Mul(r * 0.5)).Add(v3(0, 0, -r*0.14))
		m.Face(col.Scale(1.0+0.22*dtHash(i, si+9)), base.Sub(sd), tip, base.Add(sd))
	}
}

func dltgEntTrunk(m *Mesh, tf Frame, bark, barkD RGB) *DtSurf {
	m.dtBegin(1, 0.5)
	m.SetMat(MatBark)
	L := 1.08
	a, b := tf.P(0, 0, 0), tf.P(L, 0, 0)
	old := [][3]float64{{0, 0.2, 0.17}, {0.14, 0.26, 0.2}, {0.36, 0.22, 0.19}, {0.6, 0.25, 0.2}, {0.8, 0.34, 0.21}, {0.96, 0.24, 0.2}, {1.08, 0.13, 0.13}}
	ks := make([]DtK, len(old))
	for i, q := range old {
		ks[i] = DtK{T: q[0] / L, W: q[1], F: q[2], B: q[2] * 0.95, Sq: 0.12}
	}
	s := dtLoft(m, []V3{a, b}, tf.Z, ks, 18, 15, bark)
	m.dtBegin(1, DtArmor)
	m.SetMat(MatBark)
	for i := 0; i < 12; i++ {
		an := float64(i)/12*2*math.Pi + 0.3
		for k := 0; k < 4; k++ {
			t0 := 0.05 + 0.17*float64(k) + 0.04*dtHash(i, k)
			m.Groove(s.P(t0, an, 0.002), s.P(t0+0.15, an+0.05, 0.002), s.N(t0+0.07, an), 0.016, barkD)
			if (i+k)%2 == 0 {
				dtShell(m, s, t0+0.01, t0+0.13, an+0.08, an+0.42, 2, 2, 0.003, 0.011, 0, bark.Scale(0.92+0.2*dtHash(i+3, k)), barkD)
			}
		}
	}
	for i, q := range [][2]float64{{0.3, DtFront + 0.9}, {0.5, DtFront - 1.1}, {0.22, DtBack + 0.4}} {
		p := s.P(q[0], q[1], 0.0)
		f := FrameAlong(p, p.Add(s.N(q[0], q[1])), v3(0, 0, 1))
		m.LatheAxis(p, f.X, 0.03, [][2]float64{{0, 0.05}, {0.6, 0.04}, {1, 0.022}}, 8, barkD.Scale(1.15), false)
		m.SetMat(MatFlat)
		m.LatheAxis(p.Add(f.X.Mul(0.029)), f.X, 0.002, [][2]float64{{0, 0.022}, {1, 0.02}}, 8, barkD.Scale(0.6+0.1*float64(i)), true)
		m.SetMat(MatBark)
	}
	return s
}

func dltgEntFace(m *Mesh, fx func(z, y, off float64) V3, hz float64, bark, barkD, moss RGB, elder bool) {
	fw := fx(hz, 0, 0.1).Sub(fx(hz, 0, 0)).Norm()
	up := fx(hz+0.1, 0, 0).Sub(fx(hz, 0, 0)).Norm()
	lt := up.Cross(fw).Norm()
	F := func(p V3) Frame {
		return Frame{p, fw, lt, up}
	}
	m.dtBegin(2, 0.5)
	m.SetMat(MatBark)
	for _, s := range []float64{-1, 1} {
		dtBlob(m, F(fx(hz+0.085, s*0.08, 0.0)).Roll(s*0.3), 0.045, 0.085, 0.034, 8, barkD.Scale(1.1))
		dtBlob(m, F(fx(hz-0.045, s*0.105, -0.01)), 0.035, 0.06, 0.045, 8, bark.Scale(1.04))
	}
	dtLoft(m, []V3{fx(hz+0.07, 0, -0.01), fx(hz-0.02, 0, 0.05), fx(hz-0.11, 0, 0.085)}, lt, []DtK{{T: 0, W: 0.022, F: 0.02, B: 0.02}, {T: 0.6, W: 0.034, F: 0.03, B: 0.03}, {T: 0.9, W: 0.04, F: 0.036, B: 0.03}, {T: 1, W: 0.02, F: 0.015, B: 0.015}}, 8, 7, bark.Scale(1.1))
	m.SetMat(MatFlat)
	for _, s := range []float64{-1, 1} {
		e := fx(hz+0.025, s*0.078, 0.004)
		m.Face(hexc(0x1a140c), e.Add(lt.Mul(-0.042)).Add(up.Mul(0.028)), e.Add(lt.Mul(0.042)).Add(up.Mul(0.03)), e.Add(lt.Mul(0.036)).Add(up.Mul(-0.026)), e.Add(lt.Mul(-0.036)).Add(up.Mul(-0.026)))
		m.SetMat(MatCeramic)
		dtBlob(m, F(e.Add(fw.Mul(0.004))), 0.012, 0.024, 0.02, 8, hexc(0xc89840))
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xf0c060), e.Add(fw.Mul(0.017)), 0.012)
		m.GlowDot(hexc(0x140e08), e.Add(fw.Mul(0.019)), 0.006)
	}
	mo := fx(hz-0.16, 0, 0.006)
	m.Face(hexc(0x1e160e), mo.Add(lt.Mul(-0.075)).Add(up.Mul(0.014)), mo.Add(lt.Mul(0.075)).Add(up.Mul(0.014)), mo.Add(lt.Mul(0.055)).Add(up.Mul(-0.02)), mo.Add(lt.Mul(-0.055)).Add(up.Mul(-0.02)))
	m.dtBegin(2, DtOrganic)
	m.SetMat(MatLeaf)
	nb, bl := 7, 0.3
	if elder {
		nb, bl = 11, 0.52
	}
	for i := 0; i < nb; i++ {
		y := (float64(i)/float64(nb-1) - 0.5) * 0.3
		a := fx(hz-0.175, y, 0.0)
		l := bl * (1 - math.Abs(y)*2.0) * (0.85 + 0.3*dtHash(i, 4))
		dtClump(m, []V3{a, a.Add(fw.Mul(0.06)).Add(up.Mul(-l * 0.5)), a.Add(fw.Mul(0.04)).Add(lt.Mul(y * 0.25)).Add(up.Mul(-l))}, fw, 0.034, 0.022, moss.Scale(0.86+0.24*dtHash(i, 9)))
	}
	for _, s := range []float64{-1, 1} {
		for k := 0; k < 3; k++ {
			p := fx(hz+0.1, s*(0.04+0.04*float64(k)), 0.03)
			dtTuft(m, p, fw.Add(up.Mul(0.5)).Add(lt.Mul(s*0.5)).Norm(), up, 0.05, moss.Scale(0.95+0.1*float64(k)))
		}
	}
}

func dltgEagleBody(m *Mesh, brown, dark, pale, gold RGB) {
	m.dtBegin(1, DtOrganic)
	m.SetMat(MatFur)
	path := []V3{v3(-0.62, 0, 0.36), v3(-0.1, 0, 0.37), v3(0.2, 0, 0.4), v3(0.5, 0, 0.5), v3(0.7, 0, 0.555), v3(0.78, 0, 0.55)}
	body := dtLoft(m, path, v3(0, 0, 1), []DtK{{T: 0, W: 0.035, F: 0.028, B: 0.03}, {T: 0.14, W: 0.1, F: 0.07, B: 0.09}, {T: 0.37, W: 0.16, F: 0.13, B: 0.17}, {T: 0.58, W: 0.152, F: 0.135, B: 0.17}, {T: 0.74, W: 0.1, F: 0.09, B: 0.115}, {T: 0.84, W: 0.062, F: 0.06, B: 0.066}, {T: 0.93, W: 0.064, F: 0.066, B: 0.056}, {T: 1, W: 0.03, F: 0.03, B: 0.03}}, 16, 20, brown)
	m.dtBegin(1, DtArmor)
	m.SetMat(MatFur)
	dtScales(m, body, 0.8, 0.14, DtFront-1.9, DtFront+1.9, 13, 11, 0.012, brown.Scale(1.04))
	dtScales(m, body, 0.8, 0.16, DtBack-1.25, DtBack+1.25, 12, 8, 0.012, pale.Scale(0.9))
	dtScales(m, body, 0.95, 0.78, 0, 2*math.Pi, 5, 12, 0.008, pale)
	m.SetMat(MatCeramic)
	m.Extrude(Frame{v3(0.75, 0, 0.545), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.02, 0.034}, {0.03, 0.036}, {0.07, 0.026}, {0.105, 0.004}, {0.122, -0.03}, {0.118, -0.052}, {0.1, -0.034}, {0.07, -0.014}, {-0.02, -0.01}}, -0.02, 0.02, 0.008, gold, gold.Scale(1.1))
	m.Extrude(Frame{v3(0.75, 0, 0.53), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.02, 0.0}, {0.075, -0.004}, {0.085, -0.016}, {-0.02, -0.03}}, -0.015, 0.015, 0.005, gold.Scale(0.85), gold.Scale(0.9))
	m.SetMat(MatFlat)
	m.Face(hexc(0x2a2018), v3(0.775, 0.021, 0.552), v3(0.795, 0.021, 0.552), v3(0.79, 0.021, 0.543))
	m.dtBegin(2, DtOrganic)
	for _, s := range []float64{-1, 1} {
		m.SetMat(MatFur)
		dtBlob(m, WorldFrame().At(0.7, s*0.045, 0.592).Yaw(s*0.25), 0.05, 0.02, 0.014, 6, dark)
		m.SetMat(MatCeramic)
		dtBlobAt(m, v3(0.705, s*0.052, 0.572), 0.013, 0.008, 0.012, 6, hexc(0xf0c040))
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0x100c08), v3(0.71, s*0.06, 0.572), 0.006)
	}
}

func dltgEagleLegs(m *Mesh, c *SFCtx, brown, gold RGB) {
	for _, s := range []float64{-1, 1} {
		hp := v3(-0.12, s*0.09, 0.27)
		ft := v3(-0.02+0.3*c.Atk, s*0.1, 0.1-0.02*c.Atk)
		kn := lerp3(hp, ft, 0.55).Add(v3(-0.04, 0, -0.01))
		m.dtBegin(1, DtOrganic)
		m.SetMat(MatFur)
		th := dtLoft(m, []V3{hp, kn}, v3(1, 0, 0), []DtK{{T: 0, W: 0.05, F: 0.055, B: 0.05}, {T: 0.5, W: 0.045, F: 0.05, B: 0.045}, {T: 1, W: 0.02, F: 0.022, B: 0.02}}, 10, 6, brown.Scale(0.9))
		dtFur(m, th, 0.2, 0.95, 0, 2*math.Pi, 3, 8, 0.035, kn.Sub(hp).Norm(), brown.Scale(0.84))
		m.dtBegin(1, DtArmor)
		m.SetMat(MatCeramic)
		dtRodK(m, []V3{kn, ft}, [][2]float64{{0, 0.016}, {0.5, 0.013}, {1, 0.017}}, 7, 4, gold.Scale(0.9))
		for j := -1; j <= 1; j++ {
			q := ft.Add(v3(0.075, float64(j)*0.04, -0.02))
			dtRodK(m, []V3{ft, lerp3(ft, q, 0.5).Add(v3(0, 0, 0.012)), q}, [][2]float64{{0, 0.012}, {0.5, 0.011}, {1, 0.008}}, 6, 5, gold)
			dtTaper(m, q, q.Add(v3(0.03, 0, -0.05)), v3(0.016, 0, 0), 0.009, 0.001, 5, hexc(0x2a2420))
		}
		dtTaper(m, ft, ft.Add(v3(-0.05, 0, -0.05)), v3(-0.012, 0, 0), 0.01, 0.001, 5, hexc(0x2a2420))
	}
}
