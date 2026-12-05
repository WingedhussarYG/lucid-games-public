package main

import (
	"math"
)

var (
	xwoPlank  = hexc(0x6a4a2a)
	xwoMud    = hexc(0x5a4a34)
	xwoSmk    = hexc(0x2a2624)
	xwoGunM   = hexc(0x34302a)
	xwoBone   = hexc(0xd8d0b8)
	xwoOkCols = []RGB{hexc(0x8a5a32), hexc(0x686460), hexc(0x6a6a40), hexc(0x8c2a20), hexc(0x9a7040)}
	xwoGrubR  = hexc(0xc83a20)
	xwoFungus = hexc(0xb89a5a)
)

func xwoRnd(i, k int) float64 {
	x := math.Sin(float64(i)*12.9898+float64(k)*78.233) * 43758.5453
	return x - math.Floor(x)
}

func xwoOkPad(m *Mesh, cx, cy, w, h float64) {
	m.SetMat(MatGround)
	m.ExtrudeZ(WorldFrame().At(cx, cy, 0), secOctC(w, h, math.Min(w, h)*0.18), 0, 0.05, 0.015, xwoMud, xwoMud.Scale(1.15))
}

func xwoEva(m *Mesh, a, b, cc, d V3, n int, col RGB) {
	m.SetMat(MatMetal)
	for i := 0; i < n; i++ {
		t0, t1 := float64(i)/float64(n), float64(i+1)/float64(n)
		cl := col
		if i%3 == 1 {
			cl = hwcOkRust.Scale(1.1)
		}
		m.Face(cl, lerp3(a, b, t0), lerp3(a, b, t1), lerp3(d, cc, t1), lerp3(d, cc, t0))
		m.Face(cl.Scale(0.72), lerp3(a, b, t1), lerp3(a, b, t1).Add(v3(0, 0, -0.02)), lerp3(d, cc, t1).Add(v3(0, 0, -0.02)), lerp3(d, cc, t1))
	}
}

func xwoOkShack(m *Mesh, x, y, z0, hx, hy, h, lift float64, slope, seed int, door bool) float64 {
	W := WorldFrame()
	m.SetMat(MatScrap)
	m.BevelBox(W.At(x, y, z0+h/2), hx, hy, h/2, 0.02, hwcOkRust, hwcOkRust.Scale(1.08))
	for k := 0; k < 3; k++ {
		t := -0.6 + float64(k)*0.6
		zz := z0 + h*(0.32+0.28*float64((k+seed)%2))
		hwcScrap(m, Frame{v3(x+hx+0.005, y+t*hy, zz), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}.Pitch(0.05*float64(k-1)), hy*0.28, h*0.2, 0.01, xwoOkCols[(k+seed)%5], true)
		if door && k == 1 {
			continue
		}
		hwcScrap(m, Frame{v3(x+t*hx, y+hy+0.005, zz), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}.Pitch(0.06*float64(1-k)), hx*0.28, h*0.2, 0.01, xwoOkCols[(k+2+seed)%5], true)
	}
	rz := z0 + h
	o := 0.08
	var a, b, cc, d V3
	if slope == 0 {
		a, b = v3(x+hx+o, y-hy-o, rz), v3(x+hx+o, y+hy+o, rz)
		cc, d = v3(x-hx-o, y+hy+o, rz+lift), v3(x-hx-o, y-hy-o, rz+lift)
	} else {
		a, b = v3(x-hx-o, y+hy+o, rz), v3(x+hx+o, y+hy+o, rz)
		cc, d = v3(x+hx+o, y-hy-o, rz+lift), v3(x-hx-o, y-hy-o, rz+lift)
	}
	xwoEva(m, a, b, cc, d, 6+int(math.Max(hx, hy)*4), hwcOkIron.Scale(1.05))
	m.SetMat(MatScrap)
	if slope == 0 {
		for _, yy := range []float64{y - hy, y + hy} {
			m.Face(hwcOkRust.Scale(0.9), v3(x+hx, yy, rz), v3(x-hx, yy, rz), v3(x-hx, yy, rz+lift*0.92))
		}
	} else {
		for _, xx := range []float64{x - hx, x + hx} {
			m.Face(hwcOkRust.Scale(0.9), v3(xx, y+hy, rz), v3(xx, y-hy, rz), v3(xx, y-hy, rz+lift*0.92))
		}
	}
	m.SetMat(MatMetal)
	for _, t := range []float64{0.15, 0.5, 0.85} {
		m.Stud(lerp3(a, b, t).Add(v3(0, 0, 0.006)), v3(0, 0, 1), 0.014, 0.01, hwcOkIron.Scale(1.3))
	}
	m.SetMat(MatPaint)
	hwcChecks(m, v3(x+hx+0.012, y-hy*0.9, rz-0.1), v3(x+hx+0.012, y+hy*0.9, rz-0.1), v3(1, 0, 0), v3(0, 0, 1), 0.045, hwcOkYellow, hwcOkBlack)
	if door {
		fr := Frame{v3(x, y+hy, z0), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		dh := math.Min(0.5, h*0.7)
		m.SetMat(MatPlank)
		m.BevelBox(Frame{fr.P(0, 0.02, dh/2), fr.X, fr.Y, fr.Z}, math.Min(0.2, hx*0.4), 0.02, dh/2, 0.01, xwoPlank, xwoPlank)
		m.SetMat(MatFlat)
		dw := math.Min(0.15, hx*0.3)
		m.Face(hexc(0x140c06), fr.P(-dw, 0.042, 0.02), fr.P(dw, 0.042, 0.02), fr.P(dw, 0.042, dh*0.85), fr.P(-dw, 0.042, dh*0.85))
	}
	return rz
}

func xwoOkScaffold(m *Mesh, b V3, h, w float64, lean V3) V3 {
	top := b.Add(v3(0, 0, h)).Add(lean.Mul(h))
	m.SetMat(MatMetal)
	cs := [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}
	for _, o := range cs {
		m.Tube(b.Add(v3(o[0]*w, o[1]*w, 0)), top.Add(v3(o[0]*w*0.75, o[1]*w*0.75, 0)), w*0.11, 5, xwoPlank)
	}
	n := int(math.Max(1, math.Round(h/0.55)))
	for k := 0; k < n; k++ {
		z0, z1 := float64(k)/float64(n), float64(k+1)/float64(n)
		for s := 0; s < 4; s++ {
			p := cs[s]
			q := cs[(s+1)%4]
			lo := func(o [2]float64, t float64) V3 {
				return lerp3(b.Add(v3(o[0]*w, o[1]*w, 0)), top.Add(v3(o[0]*w*0.75, o[1]*w*0.75, 0)), t)
			}
			m.Tube(lo(p, z0+0.05), lo(q, z1-0.05), w*0.07, 4, xwoPlank.Scale(0.85))
			if k == n-1 || k == 0 {
				m.Tube(lo(p, z1-0.04), lo(q, z1-0.04), w*0.07, 4, xwoPlank.Scale(0.9))
			}
		}
	}
	return top
}

func xwoOkDeck(m *Mesh, top V3, w float64, seed int, roof bool) {
	W := WorldFrame()
	m.SetMat(MatPlank)
	m.BevelBox(W.At(top.X, top.Y, top.Z), w, w, 0.025, 0.008, xwoPlank, xwoPlank.Scale(1.1))
	m.SetMat(MatScrap)
	hwcScrap(m, Frame{top.Add(v3(w, 0, 0.09)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}.Pitch(0.05), w*0.92, 0.07, 0.01, xwoOkCols[seed%5], false)
	hwcScrap(m, Frame{top.Add(v3(0, w, 0.09)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}.Pitch(-0.04), w*0.92, 0.07, 0.01, xwoOkCols[(seed+2)%5], false)
	if roof {
		m.SetMat(MatMetal)
		for _, o := range [][2]float64{{-1, -1}, {1, 1}, {1, -1}} {
			m.Tube(top.Add(v3(o[0]*w*0.85, o[1]*w*0.85, 0)), top.Add(v3(o[0]*w*0.8, o[1]*w*0.8, 0.32)), 0.012, 4, xwoPlank)
		}
		m.SetMat(MatScrap)
		m.ExtrudeZ(W.At(top.X, top.Y, top.Z+0.32).Yaw(0.2), [][2]float64{{-w - 0.04, -w}, {w + 0.04, -w - 0.03}, {w, w + 0.04}, {-w, w}}, 0, 0.03, 0.01, hwcOkRust, hwcOkRust.Scale(1.1))
	}
}

func xwoOkBigShoota(m *Mesh, p, dir V3, l float64, fire bool) {
	f := FrameAlong(p, p.Add(dir), v3(0, 0, 1))
	m.SetMat(MatMetal)
	m.BevelBox(f, l*0.32, l*0.16, l*0.17, l*0.04, xwoGunM, xwoGunM.Scale(1.2))
	for _, z := range []float64{-l * 0.06, l * 0.06} {
		m.Tube(f.P(l*0.3, 0, z), f.P(l, 0, z), l*0.045, 6, xwoGunM.Scale(0.85))
	}
	m.LatheAxis(f.P(l*0.85, 0, 0), f.X, l*0.12, [][2]float64{{0, l * 0.12}, {1, l * 0.12}}, 8, xwoGunM.Scale(1.1), true)
	m.LatheAxis(f.P(-l*0.05, -l*0.17, -l*0.1), f.Y, l*0.1, [][2]float64{{0, l * 0.16}, {1, l * 0.16}}, 10, hwcOkIron.Scale(1.1), true)
	m.SetMat(MatPaint)
	m.BevelBox(f.At(0, 0, l*0.175), l*0.25, l*0.161, l*0.012, l*0.006, hwcOkRed, hwcOkRed)
	m.SetMat(MatMetal)
	m.Tube(f.P(0, 0, -l*0.15), f.P(0, 0, -l*0.5), l*0.05, 6, hwcOkIron)
	if fire {
		m.GlowDot(hexc(0xffc040), f.P(l*1.05, 0, 0), l*0.16)
	}
}

func xwoOkFlag(m *Mesh, b V3, h float64, pc RGB, dir V3, w float64) {
	dir = dir.Norm()
	m.SetMat(MatMetal)
	m.Tube(b, b.Add(v3(0, 0, h)), 0.014+w*0.03, 5, xwoPlank)
	hwcSpike(m, b.Add(v3(0, 0, h)), v3(0, 0, 1), w*0.3, 0.016+w*0.03, hwcOkIron.Scale(1.3))
	m.SetMat(MatCloth)
	t := b.Add(v3(0, 0, h-0.03))
	m.Face(pc, t, t.Add(dir.Mul(w)), t.Add(dir.Mul(w*0.92)).Add(v3(0, 0, -w*0.8)), t.Add(v3(0, 0, -w*0.86)))
	m.SetMat(MatFlat)
	side := v3(-dir.Y, dir.X, 0)
	hwcGlyph(m, t.Add(dir.Mul(w*0.47)).Add(v3(0, 0, -w*0.42)).Add(side.Mul(0.003)), dir, v3(0, 0, 1), w*0.25, 0.001, hwcOkBlack)
	hwcGlyph(m, t.Add(dir.Mul(w*0.47)).Add(v3(0, 0, -w*0.42)).Add(side.Mul(-0.003)), dir.Mul(-1), v3(0, 0, 1), w*0.25, 0.001, hwcOkBlack)
}

func xwoOkDrum(m *Mesh, p V3, r, h float64, col RGB) {
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r * 0.92}, {0.08, r}, {0.5, r * 1.03}, {0.92, r}, {1, r * 0.92}}, 10, col, true)
}

func xwoOkCrate(m *Mesh, p V3, s, yaw float64) {
	m.SetMat(MatPlank)
	m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z+s).Yaw(yaw), s, s, s, s*0.12, xwoPlank, xwoPlank.Scale(1.12))
}

func xwoOkSmoke(m *Mesh, p V3, n int, r float64) {
	m.SetMat(MatFlat)
	for k := 0; k < n; k++ {
		q := p.Add(v3(-r*0.6*float64(k), r*0.5*float64(k), r*1.6*float64(k)))
		m.Sphere(q.X, q.Y, q.Z, r*(1+0.45*float64(k)), 6, xwoSmk.Scale(1+0.15*float64(k)))
	}
}

func xwoOkChimney(m *Mesh, p V3, h, r float64) {
	m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), r, 8, hwcOkIron.Scale(0.8))
	m.LatheAxis(p.Add(v3(0, 0, h)), v3(0, 0, 1), r, [][2]float64{{0, r * 1.25}, {1, r * 1.3}}, 8, hwcOkRust, true)
	xwoOkSmoke(m, p.Add(v3(0, 0, h+r*2)), 3, r*1.3)
}

func xwoOkStakes(m *Mesh, cx, cy, r float64, n int, gap float64) {
	m.SetMat(MatMetal)
	var prev V3
	have := false
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*2*math.Pi + 0.2
		if math.Cos(a-gap) > 0.8 {
			have = false
			continue
		}
		p := v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, 0.04)
		o := v3(math.Cos(a), math.Sin(a), 0)
		hwcSpike(m, p, o.Mul(0.5).Add(v3(0, 0, 1)), 0.26+0.06*math.Sin(float64(i)*2.1), 0.028, xwoPlank)
		if have {
			for _, z := range []float64{0.1, 0.18} {
				a0, a1 := prev.Add(v3(0, 0, z)), p.Add(v3(0, 0, z))
				mid := lerp3(a0, a1, 0.5).Add(v3(0, 0, -0.035))
				m.Tube(a0, mid, 0.005, 4, hwcOkIron.Scale(1.2))
				m.Tube(mid, a1, 0.005, 4, hwcOkIron.Scale(1.2))
			}
		}
		prev, have = p, true
	}
}

func xwoOkGunProp(m *Mesh, f Frame, l float64, kind int) {
	m.SetMat(MatMetal)
	switch kind {
	case 1:
		m.Tube(f.P(-l*0.5, 0, 0), f.P(l*0.5, 0, 0), l*0.07, 6, hexc(0x5a5a3a))
		m.LatheAxis(f.P(l*0.5, 0, 0), f.X, l*0.18, [][2]float64{{0, l * 0.06}, {0.7, l * 0.08}, {1, 0}}, 6, hwcOkRed, false)
		m.BevelBox(f.At(-l*0.05, 0, -l*0.1), l*0.05, l*0.03, l*0.08, l*0.01, xwoPlank, xwoPlank)
	case 2:
		m.BevelBox(f, l*0.3, l*0.1, l*0.11, l*0.03, xwoGunM, xwoGunM.Scale(1.2))
		m.Tube(f.P(l*0.28, 0, l*0.04), f.P(l*0.7, 0, l*0.04), l*0.035, 6, xwoGunM)
		m.Tube(f.P(l*0.28, 0, -l*0.04), f.P(l*0.7, 0, -l*0.04), l*0.035, 6, xwoGunM)
	default:
		m.BevelBox(f, l*0.25, l*0.06, l*0.09, l*0.02, xwoGunM, xwoGunM.Scale(1.2))
		m.Tube(f.P(l*0.24, 0, 0.0), f.P(l*0.55, 0, 0), l*0.03, 6, xwoGunM.Scale(0.85))
		m.BevelBox(f.At(-l*0.32, 0, -l*0.02), l*0.08, l*0.05, l*0.07, l*0.015, xwoPlank, xwoPlank)
		m.LatheAxis(f.P(0, -l*0.06, -l*0.08), f.Y, l*0.03, [][2]float64{{0, l * 0.08}, {1, l * 0.08}}, 8, hwcOkIron, true)
	}
}

func xwoGrub(m *Mesh, p, dir V3, r float64, col RGB, open float64) {
	f := FrameAlong(p, p.Add(v3(dir.X, dir.Y, 0)), v3(0, 0, 1))
	m.SetMat(MatSkin)
	for _, d := range []float64{-1, 1} {
		hp := f.P(-r*0.25, d*r*0.45, r*0.5)
		ft := f.P(-r*0.1, d*r*0.55, r*0.08)
		m.Tube(hp, ft, r*0.14, 6, col.Scale(0.8))
		m.BevelBox(Frame{ft, f.X, f.Y, f.Z}.At(r*0.12, 0, -r*0.02), r*0.24, r*0.13, r*0.07, r*0.04, col.Scale(0.7), col.Scale(0.8))
	}
	zc := r * 0.95
	hinge := f.At(-r*0.75, 0, zc)
	half := func(up bool, w float64) [][2]float64 {
		var out [][2]float64
		for i := 0; i <= 6; i++ {
			a := float64(i) / 6 * math.Pi
			z := math.Sin(a) * w
			if !up {
				z = -z * 0.85
			}
			out = append(out, [2]float64{math.Cos(a) * w, z})
		}
		return out
	}
	xs := []float64{0, r * 0.15, r * 0.55, r * 1.05, r * 1.45, r * 1.62}
	ws := []float64{r * 0.5, r * 0.85, r * 1.0, r * 0.92, r * 0.62, r * 0.2}
	ou := 0.35 * open
	ol := 0.28 * open
	upF := hinge.Pitch(ou)
	loF := hinge.Pitch(-ol)
	var su, sl [][][2]float64
	for _, w := range ws {
		su = append(su, half(true, w))
		sl = append(sl, half(false, w))
	}
	m.LoftF(upF, xs, su, col, true)
	m.LoftF(loF, xs, sl, col.Scale(0.88), true)
	m.SetMat(MatFlat)
	in := hexc(0x5a1414)
	for i := 1; i < len(xs); i++ {
		for _, fr := range []Frame{upF, loF} {
			o := -0.004
			if fr == loF {
				o = 0.004
			}
			m.Face(in, fr.P(xs[i-1], -ws[i-1]*0.98, o), fr.P(xs[i], -ws[i]*0.98, o), fr.P(xs[i], ws[i]*0.98, o), fr.P(xs[i-1], ws[i-1]*0.98, o))
		}
	}
	m.SetMat(MatSkin)
	m.Ellipsoid(loF.P(r*0.3, 0, 0.0), loF.P(r*1.1, 0, 0.0), r*0.32, 8, hexc(0xb04a5a))
	for i := 0; i < 9; i++ {
		t := float64(i) / 8
		x := r * (0.6 + 0.95*math.Sin(t*math.Pi))
		if x > r*1.5 {
			x = r * 1.5
		}
		y := (t - 0.5) * 2 * r * 0.95
		if math.Abs(y) > r*0.8 {
			x = r * 0.75
		}
		tl := r * (0.18 + 0.06*xwoRnd(i, 3))
		pu := upF.P(x, y, -0.006)
		m.Face(hwcOkTooth, pu.Add(upF.X.Mul(-r*0.07)), pu.Add(upF.X.Mul(r*0.07)), pu.Add(upF.Z.Mul(-tl)))
		pl := loF.P(x*0.97, y*0.97, 0.006)
		m.Face(hwcOkTooth, pl.Add(loF.X.Mul(-r*0.06)), pl.Add(loF.X.Mul(r*0.06)), pl.Add(loF.Z.Mul(tl*0.85)))
	}
	for _, d := range []float64{-1, 1} {
		e := upF.P(r*1.0, d*r*0.38, r*0.78)
		m.Sphere(e.X, e.Y, e.Z, r*0.13, 6, hexc(0xf0e060))
		m.GlowDot(hexc(0x101010), e.Add(f.X.Mul(r*0.1)), r*0.05)
	}
	m.SetMat(MatSkin)
	for i := 0; i < 3; i++ {
		q := upF.P(r*(0.3+0.3*float64(i)), r*0.25*float64(i%2*2-1), r*0.85)
		m.Sphere(q.X, q.Y, q.Z, r*0.09, 6, col.Scale(1.1))
	}
}

func xwoEll(rx, rz, dz float64) [][2]float64 {
	out := make([][2]float64, 10)
	for i := 0; i < 10; i++ {
		a := float64(i) / 10 * 2 * math.Pi
		out[i] = [2]float64{math.Cos(a) * rx, math.Sin(a)*rz + dz*rz}
	}
	return out
}

func xwoWallSegs(mask int, fn func(fr Frame, l float64, d int)) {
	if mask == 0 {
		mask = 1 | 4
	}
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		ax, ay := float64(dirs8[d][0])*0.5, float64(dirs8[d][1])*0.5
		l := math.Hypot(ax, ay)
		dir := v3(ax/l, ay/l, 0)
		fn(Frame{v3(0.5, 0.5, 0).Add(dir.Mul(l / 2)), dir, v3(-dir.Y, dir.X, 0), v3(0, 0, 1)}, l, d)
	}
}

func xwoGateFrame(axis int) Frame {
	if axis == 1 {
		return Frame{v3(0.5, 0, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	}
	return Frame{v3(0, 0.5, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
}

func xwoOkWall(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	h := 0.75
	if fort {
		h = 1.0
	}
	xwoWallSegs(mask, func(fr Frame, l float64, d int) {
		m.SetMat(MatScrap)
		n := int(math.Max(1, math.Round(l/0.22)))
		for i := 0; i < n; i++ {
			x := -l/2 + l*(float64(i)+0.5)/float64(n)
			r := xwoRnd(i+d*7, 3)
			pf := Frame{fr.P(x, 0, h*0.45), fr.X, fr.Y, fr.Z}.Roll(0.08 * (r - 0.5)).Pitch(0.1 * (xwoRnd(i, d) - 0.5))
			hwcScrap(m, pf, l/float64(n)*0.62, h*(0.42+0.1*r), 0.025, xwoOkCols[(i+d)%len(xwoOkCols)], true)
		}
		m.BevelBox(Frame{fr.P(0, -0.08, h*0.25), fr.X, fr.Y, fr.Z}.Roll(-0.35), l/2, 0.02, h*0.28, 0.01, hwcOkIron, hwcOkRust)
		m.SetMat(MatGround)
		m.BevelBox(Frame{fr.P(0, 0, 0.03), fr.X, fr.Y, fr.Z}, l/2+0.02, 0.16, 0.04, 0.02, xwoMud, xwoMud.Scale(1.1))
		m.SetMat(MatMetal)
		hwcSpikeRow(m, fr.P(-l/2, 0, h*0.92), fr.P(l/2, 0, h*0.92), v3(0, 0, 1), n+1, 0.18, 0.025, hwcOkIron.Scale(1.3))
		if fort {
			m.SetMat(MatCloth)
			for i := 0; i < n; i++ {
				x := -l/2 + l*(float64(i)+0.5)/float64(n)
				m.BevelBox(Frame{fr.P(x, 0.14, 0.1), fr.X, fr.Y, fr.Z}, l/float64(n)*0.45, 0.07, 0.06, 0.04, hexc(0x8a7a5a), hexc(0x9a8a68))
			}
		}
	})
	m.SetMat(MatScrap)
	W := WorldFrame().At(0.5, 0.5, 0)
	m.ExtrudeZ(W.Yaw(0.3), secOctC(0.26, 0.26, 0.07), 0, h+0.25, 0.015, hwcOkRust, hwcOkIron)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(0, 0, h*0.6).Yaw(0.3), 0.14, 0.14, 0.08, 0.01, pc, pc)
	hwcChecks(m, v3(0.36, 0.6, h+0.12), v3(0.64, 0.6, h+0.12), v3(0, 1, 0), v3(0, 0, 1), 0.04, hwcOkYellow, hwcOkBlack)
	m.SetMat(MatMetal)
	hwcSkull(m, v3(0.5, 0.5, h+0.33), v3(1, 1, 0).Norm(), 0.06, hwcOkTooth)
	return m
}

func xwoOkGate(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	fr := xwoGateFrame(axis)
	L := float64(gateLen(BGate))
	h := 1.15
	if fort {
		h = 1.4
	}
	for i, x := range []float64{0.4, L - 0.4} {
		c := fr.P(x, 0, 0)
		m.SetMat(MatScrap)
		for k := 0; k < 4; k++ {
			a := float64(k)*math.Pi/2 + 0.2*float64(i)
			o := v3(math.Cos(a), math.Sin(a), 0)
			pf := Frame{c.Add(o.Mul(0.27)).Add(v3(0, 0, h*0.55)), v3(-o.Y, o.X, 0), o, v3(0, 0, 1)}.Roll(0.06)
			hwcScrap(m, pf, 0.28, h*0.55, 0.03, xwoOkCols[(k+i)%len(xwoOkCols)], true)
		}
		m.SetMat(MatPlank)
		m.LoftF(Frame{c.Add(v3(0, 0, h*1.1)), v3(0, 0, 1), v3(0, 1, 0), v3(1, 0, 0)}, []float64{0, 0.3}, [][][2]float64{secOctC(0.72, 0.72, 0.1), secOctC(0.1, 0.1, 0.02)}, xwoPlank, true)
		m.SetMat(MatMetal)
		hwcSpikeRow(m, c.Add(v3(-0.3, 0, h*1.1)), c.Add(v3(0.3, 0, h*1.1)), v3(0, 0, 1), 3, 0.2, 0.025, hwcOkIron.Scale(1.3))
	}
	m.SetMat(MatScrap)
	m.BevelBox(Frame{fr.P(L/2, 0, h+0.05), fr.X, fr.Y, fr.Z}, L/2-0.55, 0.12, 0.08, 0.02, hwcOkRust, hwcOkIron)
	m.SetMat(MatPaint)
	hwcChecks(m, fr.P(0.8, 0.125, h+0.05), fr.P(L-0.8, 0.125, h+0.05), fr.Y, v3(0, 0, 1), 0.05, hwcOkYellow, hwcOkBlack)
	m.BevelBox(Frame{fr.P(L/2, 0.13, h-0.25), fr.X, fr.Y, fr.Z}, 0.25, 0.01, 0.2, 0.005, pc, pc)
	m.SetMat(MatMetal)
	hwcSkull(m, fr.P(L/2, 0.16, h+0.2), fr.Y, 0.08, hwcOkTooth)
	dz := 0.0
	if open {
		dz = h * 0.7
	}
	df := Frame{fr.P(L/2, 0, dz), fr.X, fr.Y, fr.Z}
	m.SetMat(MatScrap)
	m.Extrude(Frame{df.O, df.X, df.Y, df.Z}, [][2]float64{{-1.05, 0.02}, {1.05, 0.02}, {1.05, h * 0.75}, {0, h * 0.9}, {-1.05, h * 0.75}}, -0.05, 0.05, 0.02, hwcOkIron, hwcOkRust)
	m.SetMat(MatFlat)
	for k := 0; k < 7; k++ {
		x := -0.9 + 0.3*float64(k)
		m.Face(hwcOkTooth, df.P(x-0.1, 0.052, h*0.42), df.P(x+0.1, 0.052, h*0.42), df.P(x, 0.052, h*0.25))
		m.Face(hwcOkTooth, df.P(x-0.1, 0.052, h*0.1), df.P(x+0.1, 0.052, h*0.1), df.P(x, 0.052, h*0.27))
	}
	m.Face(hwcOkBlack, df.P(-0.95, 0.051, h*0.42), df.P(0.95, 0.051, h*0.42), df.P(0.95, 0.051, h*0.1), df.P(-0.95, 0.051, h*0.1))
	for _, x := range []float64{-0.4, 0.4} {
		m.GlowDot(hwcOkEye, df.P(x, 0.06, h*0.62), 0.06)
	}
	m.SetMat(MatPaint)
	hwcGlyph(m, df.P(0, 0.055, h*0.66), fr.X, v3(0, 0, 1), 0.16, 0.003, hwcOkYellow)
	return m
}

func xzgSpk(m *Mesh, p, dir V3, l, r float64, col RGB) {
	d := dir.Norm()
	up := v3(0, 0, 1)
	if math.Abs(d.Z) > 0.9 {
		up = v3(1, 0, 0)
	}
	path := []V3{p, p.Add(d.Mul(l * 0.45)), p.Add(d.Mul(l))}
	m.SweepF(path, up, func(i int, t float64) [][2]float64 {
		w := r * (1 - t*0.985)
		return [][2]float64{{w, 0}, {0, w * 0.72}, {-w, 0}, {0, -w * 0.72}}
	}, col, true)
}

func dupenModel(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	s := b.S
	switch st.K {
	case xduHk:
		dupenHk(b, s)
	case xduCor:
		dupenCor(b, s)
	default:
		dupenCap(b, s)
	}
}

func dupenBeast(m *Mesh, p V3, dir, ith float64, body, dark RGB, horn bool) {
	f := Frame{p, v3(math.Cos(dir), math.Sin(dir), 0), v3(-math.Sin(dir), math.Cos(dir), 0), v3(0, 0, 1)}
	m.SetMat(MatPaint)
	m.BevelBox(f.At(0, 0, 0.13*ith), 0.13*ith, 0.06*ith, 0.05*ith, 0.02*ith, body.Scale(0.9), body)
	m.BevelBox(f.At(0.16*ith, 0, 0.17*ith), 0.045*ith, 0.035*ith, 0.04*ith, 0.012*ith, body.Scale(0.85), body)
	m.BevelBox(f.At(0.21*ith, 0, 0.155*ith), 0.02*ith, 0.028*ith, 0.022*ith, 0.008*ith, dark, dark)
	for _, x := range []float64{-0.09, 0.09} {
		for _, y := range []float64{-0.04, 0.04} {
			m.BevelBox(f.At(x*ith, y*ith, 0.045*ith), 0.016*ith, 0.016*ith, 0.045*ith, 0.005*ith, dark, body.Scale(0.8))
		}
	}
	if horn {
		for _, y := range []float64{-1, 1} {
			a := f.P(0.16*ith, y*0.03*ith, 0.21*ith)
			m.Tube(a, a.Add(f.Y.Mul(y*0.05*ith)).Add(v3(0, 0, 0.03*ith)), 0.008*ith, 4, hexc(0xd8ccb0))
		}
	}
}

func dupenFence(m *Mesh, x0, y0, x1, y1, z, h float64, post, rail RGB) {
	W := WorldFrame()
	corners := []V3{v3(x0, y0, z), v3(x1, y0, z), v3(x1, y1, z), v3(x0, y1, z), v3(x0, y0, z)}
	for i := 0; i+1 < len(corners); i++ {
		a, e := corners[i], corners[i+1]
		n := int(math.Max(2, math.Round(a.Sub(e).Len()/0.32)))
		for k := 0; k <= n; k++ {
			p := lerp3(a, e, float64(k)/float64(n))
			m.BevelBox(W.At(p.X, p.Y, z+h/2), 0.018, 0.018, h/2, 0.004, post.Scale(0.85), post)
		}
		for _, hh := range []float64{h * 0.45, h * 0.85} {
			if i == 0 {
				mid := lerp3(a, e, 0.5)
				m.Tube(a.Add(v3(0, 0, hh)), mid.Add(v3(-0.16, 0, hh)), 0.01, 4, rail)
				m.Tube(mid.Add(v3(0.16, 0, hh)), e.Add(v3(0, 0, hh)), 0.01, 4, rail)
				continue
			}
			m.Tube(a.Add(v3(0, 0, hh)), e.Add(v3(0, 0, hh)), 0.01, 4, rail)
		}
	}
}

func dupenCap(b *xduB, s float64) {
	m, st, W := b.m, b.st, b.W
	m.SetMat(MatGround)
	m.ExtrudeZ(W, xduRect(0.05, 0.05, s-0.05, s-0.05), 0, 0.04, 0.012, hexc(0x8a6a44), hexc(0x9a7a50))
	m.SetMat(MatPlank)
	dupenFence(m, 0.12, 0.12, s-0.12, s-0.12, 0.04, 0.2, hexc(0x7a5a3a), hexc(0x8a6a48))
	hx0, hx1, hy0, hy1 := 0.3, 1.25, s-0.95, s-0.25
	m.SetMat(MatPlank)
	m.ExtrudeZ(W, xduRect(hx0, hy0, hx1, hy1), 0.04, 0.42*b.G, 0.01, hexc(0xb89868), hexc(0xc8a878))
	zt := 0.42 * b.G
	ridge := 0.22 + 0.03*b.A
	m.SetMat(MatPaint)
	cy := (hy0 + hy1) / 2
	for _, sd := range []float64{-1, 1} {
		y0, y1 := hy0-0.05, cy
		if sd > 0 {
			y0, y1 = hy1+0.05, cy
		}
		m.Face(st.Roof, v3(hx0-0.05, y0, zt), v3(hx1+0.05, y0, zt), v3(hx1+0.05, y1, zt+ridge), v3(hx0-0.05, y1, zt+ridge))
		m.Face(st.Roof.Scale(0.8), v3(hx0-0.05, y1, zt+ridge), v3(hx1+0.05, y1, zt+ridge), v3(hx1+0.05, y0, zt), v3(hx0-0.05, y0, zt))
	}
	m.Groove(v3(hx0-0.05, cy, zt+ridge+0.002), v3(hx1+0.05, cy, zt+ridge+0.002), v3(0, 0, 1), 0.02, st.Trim)
	for _, x := range []float64{hx0 - 0.05, hx1 + 0.05} {
		m.Face(hexc(0xc8a878), v3(x, hy0, zt), v3(x, hy1, zt), v3(x, cy, zt+ridge))
		m.Face(hexc(0xb89868), v3(x, cy, zt+ridge), v3(x, hy1, zt), v3(x, hy0, zt))
	}
	m.SetMat(MatFlat)
	m.Face(hexc(0x3a3e40), v3(0.62, hy0-0.002, 0.05), v3(0.92, hy0-0.002, 0.05), v3(0.92, hy0-0.002, 0.3), v3(0.62, hy0-0.002, 0.3))
	m.SetMat(MatThatch)
	for i := 0; i < 3+int(b.A); i++ {
		x := 1.45 + float64(i%2)*0.16
		y := s - 0.55 - float64(i/2)*0.14
		m.BevelBox(W.At(x, y, 0.09+float64(i%3/2)*0.09), 0.07, 0.055, 0.05, 0.015, hexc(0xc8a858), hexc(0xd8b868))
	}
	m.SetMat(MatMetal)
	m.BevelBox(W.At(s-0.55, 0.55, 0.09), 0.2, 0.07, 0.05, 0.01, st.Metal.Scale(0.8), st.Metal)
	m.SetMat(MatFlat)
	m.Face(hexc(0x5a8ab0), v3(s-0.74, 0.49, 0.141), v3(s-0.36, 0.49, 0.141), v3(s-0.36, 0.61, 0.141), v3(s-0.74, 0.61, 0.141))
	m.SetMat(MatPaint)
	tp := v3(s-0.3, 0.32, 0.04)
	th := 0.7 + 0.08*b.A
	m.ExtrudeZ(W.At(tp.X, tp.Y, 0), secOctC(0.12, 0.12, 0.03), tp.Z, tp.Z+th, 0.01, st.Wall, st.Wall2)
	m.ExtrudeZ(W.At(tp.X, tp.Y, 0), secOctC(0.2, 0.2, 0.05), tp.Z+th, tp.Z+th+0.05, 0.01, st.Pan, st.Pan.Scale(1.1))
	for k := 0; k < 4; k++ {
		a := float64(k)/4*2*math.Pi + math.Pi/4
		d := v3(math.Cos(a), math.Sin(a), 0)
		p := tp.Add(d.Mul(0.065))
		m.BevelBox(Frame{p.Add(v3(0, 0, th*0.6)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}, 0.012, 0.03, th*0.3, 0.004, st.Pan, st.Pan.Scale(1.15))
	}
	b.Flag(v3(0.2, 0.2, 0.04), 0.7+0.06*b.A)
	cows := [][3]float64{{1.0, 0.7, 0.3}, {1.6, 1.0, 2.4}, {0.7, 1.25, -0.6}, {1.9, 0.55, 1.2}}
	for i, cw := range cows[:2+int(math.Min(2, b.A))] {
		col := hexc(0x7a4a2a)
		if i%2 == 1 {
			col = hexc(0xe0d8c8)
		}
		dupenBeast(m, v3(cw[0], cw[1], 0.04), cw[2], 1.3, col, hexc(0x2a2018), true)
	}
}

func dupenHk(b *xduB, s float64) {
	m, st, W := b.m, b.st, b.W
	z := b.Pad(0.06, 0.06, s-0.06, s-0.06)
	r := b.Block(0.2, s-1.25, s-0.2, s-0.2, z, z+0.5*b.G)
	for i := 0; i < 2+int(math.Min(1, b.A/2)); i++ {
		b.Chimney(r.X0+0.35+float64(i)*0.6, r.CY(), r.Z, 0.35+0.05*b.A, 0.07)
	}
	m.SetMat(MatFlat)
	for i := 0; i < 5; i++ {
		x := r.X0 + 0.25 + float64(i)*(r.X1-r.X0-0.5)/4
		m.Face(st.Glow, v3(x-0.06, s-1.27, z+0.18), v3(x+0.06, s-1.27, z+0.18), v3(x+0.06, s-1.27, z+0.28), v3(x-0.06, s-1.27, z+0.28))
	}
	m.SetMat(MatMetal)
	cx0, cx1, cy0, cy1 := 0.3, s-0.3, 0.25, s-1.4
	m.ExtrudeZ(W, xduRect(cx0, cy0, cx1, cy1), z, z+0.02, 0.005, hexc(0x2a2a2e), hexc(0x323236))
	for _, e := range [][2]V3{{v3(cx0, cy0, 0), v3(cx1, cy0, 0)}, {v3(cx1, cy0, 0), v3(cx1, cy1, 0)}, {v3(cx0, cy0, 0), v3(cx0, cy1, 0)}} {
		n := int(math.Round(e[0].Sub(e[1]).Len() / 0.12))
		for k := 0; k <= n; k++ {
			p := lerp3(e[0], e[1], float64(k)/float64(n))
			m.Tube(v3(p.X, p.Y, z+0.02), v3(p.X, p.Y, z+0.36), 0.008, 4, st.Trim)
		}
		m.Tube(v3(e[0].X, e[0].Y, z+0.36), v3(e[1].X, e[1].Y, z+0.36), 0.016, 4, st.Trim.Scale(1.2))
	}
	m.TubePath([]V3{v3(0.6, s-1.25, z+0.35), v3(0.6, s-1.5, z+0.45), v3(0.6, 0.5, z+0.45)}, 0.025, 0.025, 6, st.Metal)
	m.SetMat(MatFlat)
	for _, x := range []float64{cx0, cx1} {
		m.BevelBox(W.At(x, cy0, z+0.42), 0.03, 0.03, 0.03, 0.008, st.Glow, st.Glow)
	}
	b.Flag(v3(s-0.15, 0.15, z), 0.75+0.06*b.A)
	for i, p := range [][3]float64{{0.9, 0.6, 0.4}, {1.6, 0.85, 2.8}, {2.1, 0.5, -0.5}} {
		if i > 1+int(b.A) {
			break
		}
		dupenBeast(m, v3(p[0], p[1], z+0.02), p[2], 1.2, hexc(0x5a5650), hexc(0x1a1a1c), false)
	}
}

func dupenCor(b *xduB, s float64) {
	m, st, W := b.m, b.st, b.W
	z := b.Pad(0.05, 0.05, s-0.05, s-0.05)
	m.SetMat(MatLeaf)
	m.ExtrudeZ(W, xduRect(0.2, 0.2, s-0.2, s-0.2), z, z+0.015, 0.005, hexc(0x5a8a3a), hexc(0x6a9a46))
	m.SetMat(MatMetal)
	dupenFence(m, 0.18, 0.18, s-0.18, s-0.18, z, 0.18, st.Wall, st.Trim)
	px, py := s-0.75, s-0.75
	m.SetMat(MatMarble)
	m.ExtrudeZ(W.At(px, py, 0), secOctC(0.5, 0.5, 0.12), z, z+0.06, 0.01, st.Base, st.Wall)
	for k := 0; k < 6; k++ {
		a := float64(k) / 6 * 2 * math.Pi
		p := v3(px+math.Cos(a)*0.2, py+math.Sin(a)*0.2, z+0.06)
		m.ExtrudeZ(W.At(p.X, p.Y, 0), secOctC(0.05, 0.05, 0.015), p.Z, p.Z+0.34*b.G, 0.004, st.Wall, st.Wall2)
	}
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(px, py, 0), secOctC(0.52, 0.52, 0.12), z+0.06+0.34*b.G, z+0.1+0.34*b.G, 0.008, st.Trim, st.Trim.Scale(1.1))
	b.Dome(px, py, z+0.1+0.34*b.G, 0.22)
	m.SetMat(MatMarble)
	m.ExtrudeZ(W.At(0.7, s-0.6, 0), secOctC(0.34, 0.34, 0.08), z, z+0.08, 0.01, st.Base, st.Wall)
	m.SetMat(MatFlat)
	m.ExtrudeZ(W.At(0.7, s-0.6, 0), secOctC(0.26, 0.26, 0.06), z+0.08, z+0.082, 0.002, hexc(0x5a8ab0), hexc(0x6a9ac0))
	b.Flag(v3(0.25, 0.25, z), 0.75+0.06*b.A)
	for i, p := range [][3]float64{{1.0, 0.8, 0.2}, {1.7, 0.6, 2.6}, {1.3, 1.4, -1.0}, {0.6, 1.1, 1.4}} {
		if i > 1+int(b.A) {
			break
		}
		dupenBeast(m, v3(p[0], p[1], z+0.015), p[2], 1.25, hexc(0xf0ece0), hexc(0x8a7a5a), true)
	}
}

func g10HexSec(w, h float64) [][2]float64 {
	return [][2]float64{{0, h}, {w * 0.87, h * 0.5}, {w * 0.87, -h * 0.5}, {0, -h}, {-w * 0.87, -h * 0.5}, {-w * 0.87, h * 0.5}}
}

func g10Bld(key string, fns map[BKind]func(m *Mesh, c *SFBCtx)) {
	prev := pvHDBld[key]
	pvHDBld[key] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		if fn, ok := fns[k]; ok {
			fn(m, c)
			return true
		}
		return prev != nil && prev(m, k, c)
	}
}

func g10Poly(rx, ry float64, n int) [][2]float64 {
	out := make([][2]float64, n)
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*2*math.Pi + math.Pi/2
		out[i] = [2]float64{math.Cos(a) * rx, math.Sin(a) * ry}
	}
	return out
}

func g10GlowFrom(m *Mesh, n int) {
	for i := n; i < len(m.cur.F); i++ {
		m.cur.F[i].Glow = true
	}
}

func g10Strip(m *Mesh, a, b, nrm V3, w float64, col RGB, glow bool) {
	d := b.Sub(a).Norm()
	s := d.Cross(nrm.Norm()).Norm().Mul(w / 2)
	o := nrm.Norm().Mul(0.004)
	if glow {
		m.Glow(col, a.Add(s).Add(o), b.Add(s).Add(o), b.Sub(s).Add(o), a.Sub(s).Add(o))
	} else {
		m.Face(col, a.Add(s).Add(o), b.Add(s).Add(o), b.Sub(s).Add(o), a.Sub(s).Add(o))
	}
}

func g10SMListenPost(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	p := xwmBPal(c)
	s := c.S
	cx, cy := s/2-0.06, s/2-0.06
	xwmBPlinth(m, p, s/2, s/2, s*0.96, s*0.96, 0.08)
	m.SetMat(MatFlat)
	k := len(m.cur.F)
	pts := secOctC(1.55, 1.55, 0.45)
	for i := range pts {
		j := (i + 1) % len(pts)
		a, b := v3(cx+pts[i][0], cy+pts[i][1], 0.084), v3(cx+pts[j][0], cy+pts[j][1], 0.084)
		g10Strip(m, a, b, v3(0, 0, 1), 0.03, p.Glow.Mix(hexc(0xffffff), 0.3), true)
	}
	g10GlowFrom(m, k)
	xwmBBunker(m, p, cx, cy, 0.08, 1.36, 1.12, 0.36, p.Wall)
	xwmBBunker(m, p, cx, cy, 0.44, 1.12, 1.0, 0.12, p.Stone)
	hwiCrenels(m, WorldFrame().At(cx, cy, 0.56), secOctC(1.04, 1.04, 0.3), 0, 1, 0.06, p.Wall, p.Wall.Scale(1.06))
	gx, gy := cx-0.12, cy-0.12
	gh := 0.34 + 0.04*p.A
	xwmBBox(m, p, gx, gy, 0.56, 0.5, 0.42, gh, true)
	rf := Frame{v3(gx, gy, 0.56+gh+0.02), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	xwmBRoof(m, p, rf, 0.5, 0.42, 0.22, 0.04, true)
	fr, _ := xwmBWall(gx, gy, 0.5, 0.42, 1)
	fr.O.Z = 0.56
	xwmBEmblem(m, p, fr, 0, gh*0.5, 0.14)
	fr0, _ := xwmBWall(gx, gy, 0.5, 0.42, 0)
	fr0.O.Z = 0.56
	hwiWindow(m, fr0, 0, gh*0.35, 0.06, gh*0.45, p.Stone, p.Win, false)
	xwmBMast(m, p, v3(gx-0.2, gy-0.1, 0.56), 0.6+0.06*p.A, true)
	if c.Age >= 1 {
		for _, q := range [][2]float64{{0.42, 0.05}, {0.05, 0.42}} {
			gp := v3(cx+q[0], cy+q[1], 0.56)
			m.SetMat(MatMetal)
			m.LatheAxis(gp, v3(0, 0, 1), 0.05, [][2]float64{{0, 0.1}, {1, 0.09}}, 8, hwiGun, true)
			yaw := math.Atan2(q[1]+0.2, q[0]+0.2)
			gf := WorldFrame().At(gp.X, gp.Y, gp.Z+0.1).Yaw(yaw)
			m.SetMat(MatPaint)
			m.BevelBox(gf.At(-0.02, 0, 0), 0.07, 0.08, 0.045, 0.012, p.Wall, p.Wall.Scale(1.05))
			if c.Age >= 2 {
				hwiHeavyAutogun(m, xwmBDummy(p), gf.At(0.07, 0, 0), 0.9, c.Age >= 3)
			} else {
				m.SetMat(MatMetal)
				m.LatheAxis(gf.P(0.06, 0, 0), gf.X, 0.16, [][2]float64{{0, 0.022}, {1, 0.018}}, 6, hwiGun, true)
			}
		}
	}
	q := v3(s*0.86, s*0.2, 0.08)
	m.SetMat(MatMetal)
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Tube(q.Add(v3(d[0]*0.1, d[1]*0.1, 0)), q.Add(v3(d[0]*0.09, d[1]*0.09, 0.28)), 0.016, 4, hwiGun)
	}
	m.LatheAxis(q.Add(v3(0, 0, 0.2)), v3(0, 0, 1), 0.26, [][2]float64{{0, 0.05}, {0.6, 0.16}, {1, 0.18}}, 8, hexc(0x5a5048), true)
	m.SetMat(MatRock)
	ore := hexc(0x8a7a58)
	q2 := v3(s*0.22, s*0.88, 0.08)
	for i := 0; i < 5; i++ {
		a := float64(i) * 1.3
		o := q2.Add(v3(math.Cos(a)*0.1, math.Sin(a)*0.1, 0))
		m.LatheAxis(o, v3(0.1*math.Cos(a), 0.1*math.Sin(a), 1).Norm(), 0.1+0.02*float64(i%2), [][2]float64{{0, 0.07}, {0.6, 0.05}, {1, 0}}, 5, ore.Scale(0.85+0.05*float64(i)), true)
	}
}

func g10BrzDock(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	m.SetMat(MatFlat)
	m.Face(xseZWater, v3(0.05, 0.05, 0.005), v3(s-0.05, 0.05, 0.005), v3(s-0.05, s-0.05, 0.005), v3(0.05, s-0.05, 0.005))
	dz := 0.22
	m.SetMat(MatScrap)
	m.BevelBox(W.At(s*0.14, s*0.5, dz), s*0.12, s*0.46, 0.04, 0.01, hs2ZnRust.Scale(0.85), hs2ZnSteel.Scale(0.65))
	for _, y := range []float64{s * 0.1, s * 0.9} {
		m.BevelBox(W.At(s*0.6, y, dz), s*0.36, 0.14, 0.04, 0.01, hs2ZnRust.Scale(0.85), hs2ZnSteel.Scale(0.65))
	}
	m.SetMat(MatMetal)
	for _, x := range []float64{0.06, 0.3, 0.55, 0.8, 0.95} {
		for _, y := range []float64{0.05, 0.15, 0.85, 0.95} {
			if x < 0.25 || y < 0.2 || y > 0.8 {
				m.LatheAxis(v3(s*x, s*y, -0.1), v3(0, 0, 1), dz+0.08, [][2]float64{{0, 0.035}, {1, 0.035}}, 6, hs2ZnBlack.Scale(1.3), true)
			}
		}
	}
	dcx, dcy := s*0.58, s*0.5
	gh := 1.45 + 0.1*a
	for _, d := range []float64{-1, 1} {
		p := v3(dcx+0.15, dcy+d*(s*0.4), dz)
		m.SetMat(MatMetal)
		for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.BevelBox(W.At(p.X+q[0]*0.09, p.Y+q[1]*0.09, p.Z+gh/2), 0.018, 0.018, gh/2, 0.004, hs2ZnBrass.Scale(0.7), hs2ZnBrass.Scale(0.8))
		}
		for z := 0.12; z < gh; z += 0.2 {
			for _, q := range [][4]float64{{-1, -1, 1, -1}, {1, -1, 1, 1}, {1, 1, -1, 1}, {-1, 1, -1, -1}} {
				m.Tube(v3(p.X+q[0]*0.09, p.Y+q[1]*0.09, p.Z+z), v3(p.X+q[2]*0.09, p.Y+q[3]*0.09, p.Z+z+0.1), 0.006, 4, hs2ZnBrass.Scale(0.65))
			}
		}
		m.BevelBox(W.At(p.X, p.Y, p.Z+gh+0.04), 0.14, 0.14, 0.04, 0.01, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.4))
		xseZLamp(m, p.Add(v3(0.1, 0, gh+0.08)), 0.15)
	}
	by := v3(dcx+0.15, dcy, dz+gh+0.12)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(by.X, by.Y, by.Z), 0.08, s*0.44, 0.06, 0.012, hs2ZnGreen.Scale(0.85), hs2ZnGreen)
	m.SetMat(MatFlat)
	for i := -5; i <= 5; i++ {
		y := by.Y + float64(i)*s*0.075
		m.Face(hexc(0xd8a818), v3(by.X+0.081, y-0.03, by.Z-0.05), v3(by.X+0.081, y+0.03, by.Z-0.05), v3(by.X+0.081, y+0.06, by.Z+0.05), v3(by.X+0.081, y, by.Z+0.05))
	}
	m.SetMat(MatPaint)
	cab := by.Add(v3(0, -0.25, -0.16))
	m.BevelBox(W.At(cab.X, cab.Y, cab.Z), 0.1, 0.12, 0.08, 0.015, xseZCont[2], xseZCont[2].Scale(1.1))
	xseZWinX(m, cab.X+0.1, cab.Y, cab.Z-0.02, 0.07, 0.05, true)
	for _, y := range []float64{-0.05, 0.45} {
		hk := by.Add(v3(0, y, -0.06))
		m.SetMat(MatMetal)
		m.Tube(hk, hk.Add(v3(0, 0, -0.55-0.05*a)), 0.006, 4, hs2Black)
		hs2ZnHook(m, hk.Add(v3(0, 0, -0.6-0.05*a)), v3(1, 0, 0), 0.08, hs2ZnBrass)
	}
	hf := Frame{v3(dcx, dcy, 0.12), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.SetMat(MatScrap)
	m.LoftF(hf, []float64{0.0, 0.35, 0.65, 0.85}, [][][2]float64{{{-0.3, 0.3}, {-0.22, 0.02}, {0, -0.04}, {0.22, 0.02}, {0.3, 0.3}}, {{-0.27, 0.3}, {-0.2, 0.04}, {0, -0.02}, {0.2, 0.04}, {0.27, 0.3}}, {{-0.17, 0.3}, {-0.12, 0.08}, {0, 0.02}, {0.12, 0.08}, {0.17, 0.3}}, {{-0.02, 0.3}, {-0.015, 0.2}, {0, 0.16}, {0.015, 0.2}, {0.02, 0.3}}}, hs2ZnGreen.Scale(0.9), false)
	m.SetMat(MatPaint)
	m.BevelBox(hf.At(0.3, 0, 0.31), 0.32, 0.26, 0.012, 0.004, hs2ZnGreen.Scale(0.7), hs2ZnGreen.Scale(0.8))
	m.SetMat(MatFlat)
	for _, x := range []float64{0.2, 0.45, 0.68} {
		m.Groove(hf.P(x, 0.29, 0.27), hf.P(x, 0.29, 0.05), v3(0, 1, 0), 0.01, hs2ZnBlack)
	}
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		x := dcx - 0.08 - float64(i)*0.17
		w := 0.3 - 0.02*float64(i)
		m.SweepF([]V3{v3(x, dcy-w, 0.42), v3(x, dcy-w*0.75, 0.14), v3(x, dcy, 0.08), v3(x, dcy+w*0.75, 0.14), v3(x, dcy+w, 0.42)}, v3(1, 0, 0), func(int, float64) [][2]float64 {
			return [][2]float64{{-0.014, -0.014}, {0.014, -0.014}, {0.014, 0.014}, {-0.014, 0.014}}
		}, hs2ZnBrass.Scale(0.7), true)
	}
	m.Tube(v3(dcx-0.62, dcy, 0.1), v3(dcx+0.1, dcy, 0.1), 0.03, 6, hs2ZnSteel)
	for _, x := range []float64{-0.3, 0.1, 0.5} {
		p := v3(dcx+x, dcy+0.38, dz-0.05)
		m.SetMat(MatMetal)
		m.Tube(p, p.Add(v3(0, 0, 0.5)), 0.01, 4, hs2ZnSteel)
		m.BevelBox(W.At(p.X, p.Y-0.04, p.Z+0.28), 0.12, 0.05, 0.01, 0.003, hs2ZnBrass.Scale(0.6), hs2ZnBrass.Scale(0.7))
	}
	hs2ZnContainers(m, v3(s*0.13, s*0.3, dz+0.04), v3(0, 1, 0), xseZCont)
	if c.Age >= 1 {
		xseZCrane(m, v3(s*0.12, s*0.82, dz), v3(1, -0.3, 0), 1.0+0.1*a, 0.7)
	}
	xseZLamp(m, v3(s*0.95, s*0.18, dz), 0.45)
	m.SetMat(MatCloth)
	p := v3(dcx+0.15, dcy-s*0.4+0.15, dz+gh-0.05)
	m.Face(c.PC, p, p.Add(v3(0, 0.22, 0)), p.Add(v3(0, 0.22, -0.4)), p.Add(v3(0, 0.11, -0.48)), p.Add(v3(0, 0, -0.4)))
}

func g10BSDock(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	a := float64(c.Age)
	W := WorldFrame()
	m.SetMat(MatFlat)
	m.Face(xseZWater, v3(0.05, 0.05, 0.005), v3(s-0.05, 0.05, 0.005), v3(s-0.05, s-0.05, 0.005), v3(0.05, s-0.05, 0.005))
	dz := 0.22
	m.SetMat(MatMarble)
	m.BevelBox(W.At(s*0.14, s*0.5, dz-0.05), s*0.12, s*0.46, 0.05, 0.01, xseBWall2, xseBWall2.Scale(1.1))
	for _, y := range []float64{s * 0.1, s * 0.9} {
		m.BevelBox(W.At(s*0.6, y, dz-0.05), s*0.36, 0.15, 0.05, 0.01, xseBWall2, xseBWall2.Scale(1.1))
		m.SetMat(MatPaint)
		m.BevelBox(W.At(s*0.6, y, dz-0.02), s*0.36+0.004, 0.154, 0.012, 0.004, hs3BSGold.Scale(0.85), hs3BSGold.Scale(0.85))
		m.SetMat(MatMarble)
	}
	for _, x := range []float64{0.3, 0.55, 0.8, 0.95} {
		for _, y := range []float64{0.05, 0.15, 0.85, 0.95} {
			m.LatheAxis(v3(s*x, s*y, -0.1), v3(0, 0, 1), dz, [][2]float64{{0, 0.04}, {1, 0.04}}, 8, xseBWall, true)
		}
	}
	dcx, dcy := s*0.56, s*0.5
	m.SetMat(MatPaint)
	m.LoftF(WorldFrame().At(dcx, dcy, 0.22), []float64{-0.75, -0.55, 0.15, 0.85}, [][][2]float64{secOctC(0.3, 0.2, 0.07), secOctC(0.46, 0.28, 0.1), secOctC(0.42, 0.26, 0.1), secOctC(0.03, 0.05, 0.01)}, xseBWall2, true)
	m.BevelBox(WorldFrame().At(dcx-0.2, dcy, 0.37), 0.3, 0.1, 0.05, 0.02, xseBWall, xseBWall2)
	m.SetMat(MatFlat)
	m.Glow(hexc(0xff3020), v3(dcx-0.5, dcy+0.141, 0.24), v3(dcx+0.6, dcy+0.05, 0.24), v3(dcx+0.6, dcy+0.05, 0.255), v3(dcx-0.5, dcy+0.141, 0.255))
	for i, x := range []float64{-0.5, 0.0, 0.5} {
		r := []float64{0.6, 0.6, 0.5}[i]
		cxr := dcx + x
		m.SetMat(MatPaint)
		var outer, inner []V3
		for k := 0; k <= 6; k++ {
			th := float64(k) / 6 * math.Pi
			outer = append(outer, v3(cxr, dcy+math.Cos(th)*r, dz+math.Sin(th)*r*1.3))
			inner = append(inner, v3(cxr, dcy+math.Cos(th)*(r-0.07), dz+math.Sin(th)*(r-0.07)*1.3))
		}
		for k := 0; k < 6; k++ {
			for _, dx := range []float64{-0.04, 0.04} {
				m.Face(hs3BSGold.Scale(0.9), outer[k].Add(v3(dx, 0, 0)), outer[k+1].Add(v3(dx, 0, 0)), inner[k+1].Add(v3(dx, 0, 0)), inner[k].Add(v3(dx, 0, 0)))
			}
			m.Face(hs3BSGold, outer[k].Add(v3(-0.04, 0, 0)), outer[k].Add(v3(0.04, 0, 0)), outer[k+1].Add(v3(0.04, 0, 0)), outer[k+1].Add(v3(-0.04, 0, 0)))
			m.Face(xseBWall, inner[k].Add(v3(0.04, 0, 0)), inner[k].Add(v3(-0.04, 0, 0)), inner[k+1].Add(v3(-0.04, 0, 0)), inner[k+1].Add(v3(0.04, 0, 0)))
		}
		m.GlowDot(hexc(0xff3020), outer[3].Add(v3(0, 0, 0.03)), 0.025)
		m.SetMat(MatMetal)
		m.Tube(inner[1], v3(cxr, dcy+0.18, 0.32), 0.014, 4, hs3Steel)
		m.Tube(inner[5], v3(cxr, dcy-0.18, 0.32), 0.014, 4, hs3Steel)
	}
	tp := v3(s*0.14, s*0.18, dz)
	th := 1.35 + 0.1*a
	m.SetMat(MatMarble)
	m.LoftF(WorldFrame().At(tp.X, tp.Y, tp.Z).Pitch(math.Pi/2), []float64{0, th * 0.92, th}, [][][2]float64{secOctC(0.26, 0.26, 0.06), secOctC(0.16, 0.16, 0.04), secOctC(0.02, 0.02, 0.005)}, xseBWall, true)
	m.SetMat(MatFlat)
	for _, zz := range []float64{0.45, 0.75, 1.0} {
		w := 0.13 - 0.05*zz/th
		m.Glow(hexc(0xff3020), v3(tp.X+w+0.002, tp.Y-w*0.6, dz+zz), v3(tp.X+w+0.002, tp.Y+w*0.6, dz+zz), v3(tp.X+w+0.002, tp.Y+w*0.6, dz+zz+0.04), v3(tp.X+w+0.002, tp.Y-w*0.6, dz+zz+0.04))
	}
	xseBSpire(m, v3(tp.X, tp.Y, dz+th*0.92), 0.05, 0.25)
	if c.Age >= 1 {
		p := v3(s*0.9, s*0.86, dz)
		h := 1.1 + 0.1*a
		d := v3(-0.5, -1, 0).Norm()
		m.SetMat(MatPaint)
		m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, 0.08}, {1, 0.055}}, 8, xseBWall2, true)
		m.Tube(p.Add(v3(0, 0, h)).Sub(d.Mul(0.25)), p.Add(v3(0, 0, h)).Add(d.Mul(0.75)), 0.03, 6, hs3BSGold.Scale(0.8))
		hk := p.Add(v3(0, 0, h)).Add(d.Mul(0.65))
		m.Tube(hk, hk.Add(v3(0, 0, -h*0.45)), 0.005, 4, hs2Black)
	}
	xseBLamp(m, v3(s*0.96, s*0.3, dz), 0.45)
	xseBLamp(m, v3(s*0.96, s*0.7, dz), 0.45)
	xseBBanner(m, v3(s*0.9, s*0.25, dz+0.55), v3(1, 0, 0), 0.14, 0.38, c.PC)
}

func g10CorPen(m *Mesh, c *SFBCtx) {
	b := xduNewB(m, c)
	st := b.st
	s := b.S
	W := b.W
	z := b.Pad(0.05, 0.05, s-0.05, s-0.05)
	m.SetMat(MatLeaf)
	m.ExtrudeZ(W, xduRect(0.2, 0.2, s-0.2, s-0.2), z, z+0.015, 0.005, hexc(0x5a8a3a), hexc(0x6a9a46))
	m.SetMat(MatMetal)
	dupenFence(m, 0.18, 0.18, s-0.18, s-0.18, z, 0.18, st.Wall, st.Trim)
	x0, y0, x1, y1 := 0.3, 0.28, s-0.35, 0.95
	h := 0.42 * b.G
	m.SetMat(MatMarble)
	m.ExtrudeZ(W, xduRect(x0-0.05, y0-0.05, x1+0.05, y1+0.08), z, z+0.06, 0.01, st.Base, st.Wall)
	m.ExtrudeZ(W, xduRect(x0, y0, x1, y0+0.12), z+0.06, z+0.06+h, 0.01, st.Wall2, st.Wall)
	for i := 0; i <= 4; i++ {
		x := x0 + (x1-x0)*float64(i)/4
		m.ExtrudeZ(W, xduRect(x-0.015, y0+0.12, x+0.015, y1-0.1), z+0.06, z+0.06+h*0.5, 0.004, st.Wall2, st.Wall)
	}
	for i := 0; i <= 6; i++ {
		x := x0 + 0.03 + (x1-x0-0.06)*float64(i)/6
		m.SetMat(MatMarble)
		m.ExtrudeZ(W.At(x, y1, 0), secOctC(0.06, 0.06, 0.018), z+0.06, z+0.06+h, 0.004, st.Wall, st.Wall2)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(x, y1, 0), secOctC(0.085, 0.085, 0.02), z+0.04+h, z+0.07+h, 0.004, st.Trim, st.Trim)
	}
	top := z + 0.07 + h
	m.SetMat(MatMarble)
	m.ExtrudeZ(W, xduRect(x0-0.03, y0-0.02, x1+0.03, y1+0.04), top, top+0.07, 0.008, st.Wall, st.Wall2)
	m.SetMat(MatPaint)
	m.ExtrudeZ(W, xduRect(x0-0.035, y0-0.025, x1+0.035, y1+0.045), top+0.015, top+0.04, 0.004, st.Pan, st.Pan)
	m.ExtrudeZ(W, xduRect(x0-0.05, y0-0.04, x1+0.05, y1+0.06), top+0.07, top+0.1, 0.006, st.Trim, st.Trim)
	rz := top + 0.1
	rh := 0.26
	yc := (y0 + y1) / 2
	hw := (y1-y0)/2 + 0.08
	m.SetMat(MatMarble)
	m.Extrude(Frame{v3((x0+x1)/2, yc, rz), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-hw, 0}, {hw, 0}, {0, rh}}, -(x1-x0)/2-0.06, (x1-x0)/2+0.06, 0.01, st.Wall2, st.Wall)
	m.SetMat(MatPaint)
	f := Frame{v3(x1+0.07, yc, rz), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	m.Face(st.Pan, f.P(-hw*0.7, 0.002, 0.03), f.P(hw*0.7, 0.002, 0.03), f.P(0, 0.002, rh*0.75))
	hdnMark(m, st.Mark, f.P(0, 0.006, rh*0.32), f.Y, f.X, 0.1)
	for _, x := range []float64{x0, (x0 + x1) / 2, x1} {
		b.Spike(v3(x, yc, rz+rh), v3(0, 0, 1), 0.14)
	}
	m.SetMat(MatMarble)
	m.ExtrudeZ(W.At(0.65, s-0.55, 0), secOctC(0.34, 0.34, 0.08), z, z+0.08, 0.01, st.Base, st.Wall)
	m.SetMat(MatFlat)
	m.ExtrudeZ(W.At(0.65, s-0.55, 0), secOctC(0.26, 0.26, 0.06), z+0.08, z+0.082, 0.002, hexc(0x5a8ab0), hexc(0x6a9ac0))
	b.Flag(v3(s-0.25, s-0.25, z), 0.75+0.06*b.A)
	for i, p := range [][3]float64{{1.2, 1.5, 0.2}, {1.9, 1.3, 2.6}, {1.5, 2.1, -1.0}, {2.2, 2.0, 1.4}} {
		if i > 1+int(b.A) {
			break
		}
		dupenBeast(m, v3(p[0], p[1], z+0.015), p[2], 1.25, hexc(0xf0ece0), hexc(0x8a7a5a), true)
	}
}

type g10TurSty struct {
	Body, Body2, Trim, Gun, Light RGB
	BodyM                         Mat
}

func g10TurStyle(key string, c *SFBCtx) g10TurSty {
	switch key {
	case "bronzex":
		return g10TurSty{znGreen, znGreen.Scale(0.8), znBrass, hexc(0x5a5a52), hexc(0xff8a2a), MatScrap}
	}
	return g10TurSty{bsBlack, bsBlack.Scale(0.8), bsGold, hexc(0x5a5260), hexc(0xff4a30), MatMarble}
}

func g10TurTwin(m *Mesh, p V3, yaw, k float64, st g10TurSty, pc RGB) {
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(yaw)
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), 0.04*k, [][2]float64{{0, 0.13 * k}, {1, 0.12 * k}}, 8, st.Gun.Scale(0.8), true)
	m.SetMat(MatPaint)
	m.BevelBox(f.At(0, 0, 0.1*k), 0.12*k, 0.1*k, 0.065*k, 0.02*k, st.Gun, st.Gun.Scale(1.08))
	m.BevelBox(f.At(-0.02*k, 0, 0.17*k), 0.07*k, 0.06*k, 0.012*k, 0.005*k, pc, pc)
	m.SetMat(MatMetal)
	for _, sg := range []float64{-1, 1} {
		a := f.P(0.08*k, sg*0.05*k, 0.1*k)
		m.LatheAxis(a, f.X, 0.3*k, [][2]float64{{0, 0.026 * k}, {0.75, 0.02 * k}, {0.8, 0.028 * k}, {1, 0.024 * k}}, 6, hexc(0x3a3a3e), true)
		m.GlowDot(st.Light, f.P(0.39*k, sg*0.05*k, 0.1*k), 0.018*k)
	}
	m.Glow(st.Light, f.P(0.121*k, -0.03*k, 0.13*k), f.P(0.121*k, 0.03*k, 0.13*k), f.P(0.121*k, 0.03*k, 0.145*k), f.P(0.121*k, -0.03*k, 0.145*k))
}

func g10TurLauncher(m *Mesh, p V3, k float64, st g10TurSty, pc RGB) {
	fd := v3(1, 1, 0).Norm()
	yaw := math.Atan2(fd.Y, fd.X)
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(yaw)
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), 0.06*k, [][2]float64{{0, 0.2 * k}, {1, 0.18 * k}}, 8, st.Gun.Scale(0.8), true)
	m.SetMat(MatPaint)
	m.BevelBox(f.At(0, 0, 0.14*k), 0.1*k, 0.09*k, 0.08*k, 0.02*k, st.Gun, st.Gun.Scale(1.08))
	m.Glow(st.Light, f.P(0.101*k, -0.04*k, 0.16*k), f.P(0.101*k, 0.04*k, 0.16*k), f.P(0.101*k, 0.04*k, 0.18*k), f.P(0.101*k, -0.04*k, 0.18*k))
	up := f.X.Mul(math.Cos(0.85)).Add(v3(0, 0, math.Sin(0.85)))
	for _, sg := range []float64{-1, 1} {
		pod := Frame{f.P(0, sg*0.17*k, 0.2*k), up, f.Y, up.Cross(f.Y).Mul(-1)}
		if pod.Z.Z < 0 {
			pod.Z = pod.Z.Mul(-1)
		}
		m.SetMat(MatPaint)
		m.BevelBox(pod, 0.16*k, 0.07*k, 0.07*k, 0.015*k, st.Gun.Scale(0.95), pc)
		m.SetMat(MatFlat)
		for _, a := range []float64{-1, 1} {
			for _, b := range []float64{-1, 1} {
				m.LatheAxis(pod.P(0.15*k, a*0.032*k, b*0.032*k), up, 0.015*k, [][2]float64{{0, 0.022 * k}, {1, 0.022 * k}}, 6, hexc(0x141414), true)
				m.GlowDot(st.Light, pod.P(0.168*k, a*0.032*k, b*0.032*k), 0.01*k)
			}
		}
		m.SetMat(MatMetal)
		m.Tube(f.P(0, 0, 0.18*k), f.P(0, sg*0.12*k, 0.2*k), 0.02*k, 5, st.Gun.Scale(0.7))
	}
}

func g10TurPost(m *Mesh, c *SFBCtx, key string) {
	m.ZBuf = true
	st := g10TurStyle(key, c)
	S := c.S
	C := v3(S/2, S/2, 0)
	yaw := math.Pi / 4
	top := 0.0
	switch key {
	case "bronzex":
		m.SetMat(MatScrap)
		m.BevelBox(WorldFrame().At(C.X, C.Y, 0.03), 0.42, 0.42, 0.03, 0.01, hs2ZnRust.Scale(0.85), hs2ZnRust)
		m.SetMat(MatPaint)
		m.BevelBox(WorldFrame().At(C.X, C.Y, 0.24).Yaw(0.1), 0.25, 0.2, 0.18, 0.02, xseZCont[0], xseZCont[0].Scale(1.1))
		m.BevelBox(WorldFrame().At(C.X-0.02, C.Y+0.02, 0.6).Yaw(-0.25), 0.2, 0.22, 0.18, 0.02, xseZCont[1], xseZCont[1].Scale(1.1))
		m.SetMat(MatFlat)
		for _, z := range []float64{0.14, 0.24, 0.34} {
			m.Groove(v3(C.X+0.25, C.Y-0.15, z), v3(C.X+0.25, C.Y+0.15, z), v3(1, 0, 0), 0.01, hexc(0x1a1a1a))
		}
		m.SetMat(MatMetal)
		for _, q := range [][2]float64{{0.3, -0.25}, {-0.28, 0.3}} {
			m.LatheAxis(C.Add(v3(q[0], q[1], 0.06)), v3(0, 0, 1), 0.3, [][2]float64{{0, 0.08}, {0.5, 0.085}, {1, 0.08}}, 7, hs2ZnRust, true)
		}
		m.SetMat(MatCloth)
		for i := 0; i < 7; i++ {
			a := float64(i) / 7 * 2 * math.Pi
			m.BevelBox(WorldFrame().At(C.X+math.Cos(a)*0.17, C.Y+math.Sin(a)*0.17, 0.82).Yaw(a), 0.04, 0.07, 0.035, 0.015, hexc(0x8a7a58), hexc(0x9a8a68))
		}
		xseZAntennas(m, C.Add(v3(-0.15, -0.12, 0.85)), 1, 0.4)
		top = 0.8
	default:
		m.SetMat(MatMarble)
		m.ExtrudeZ(WorldFrame().At(C.X, C.Y, 0), secOctC(0.86, 0.86, 0.25), 0, 0.06, 0.012, st.Body2, st.Body)
		m.LoftF(WorldFrame().At(C.X, C.Y, 0.06).Pitch(math.Pi/2), []float64{0, 0.8, 0.88}, [][][2]float64{secOctC(0.36, 0.36, 0.1), secOctC(0.24, 0.24, 0.07), secOctC(0.3, 0.3, 0.08)}, st.Body, true)
		m.SetMat(MatPaint)
		for _, z := range []float64{0.2, 0.5, 0.78} {
			w := 0.36 - 0.12*z/0.8
			m.ExtrudeZ(WorldFrame().At(C.X, C.Y, 0), secOctC(w+0.02, w+0.02, w*0.28), 0.06+z, 0.08+z, 0.004, st.Trim, st.Trim)
		}
		m.SetMat(MatFlat)
		m.Glow(st.Light, v3(C.X+0.161, C.Y-0.04, 0.45), v3(C.X+0.161, C.Y+0.04, 0.45), v3(C.X+0.15, C.Y+0.03, 0.7), v3(C.X+0.15, C.Y-0.03, 0.7))
		top = 0.94
	}
	g10TurTwin(m, C.Add(v3(0, 0, top)), yaw, 1.0, st, c.PC)
	if key == "amberhivers" {
		f := WorldFrame().At(C.X, C.Y, top+0.1).Yaw(yaw)
		m.SetMat(MatMetal)
		m.LatheAxis(f.P(0.1, 0, 0.12), f.X, 0.32, [][2]float64{{0, 0.03}, {0.6, 0.04}, {0.85, 0.08}, {1, 0.13}}, 7, geoBronze.Scale(1.15), false)
	}
}

func g10TurAA(m *Mesh, c *SFBCtx, key string) {
	m.ZBuf = true
	st := g10TurStyle(key, c)
	S := c.S
	C := v3(S/2, S/2, 0)
	H := 1.05
	switch key {
	case "bronzex":
		m.SetMat(MatScrap)
		m.BevelBox(WorldFrame().At(C.X, C.Y, 0.03), 0.85, 0.85, 0.03, 0.01, hs2ZnRust.Scale(0.85), hs2ZnRust)
		w := 0.38
		m.SetMat(MatMetal)
		for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			a := C.Add(v3(q[0]*w, q[1]*w, 0.06))
			b := C.Add(v3(q[0]*w*0.55, q[1]*w*0.55, H))
			m.BevelBox(FrameAlong(a, b, v3(1, 0, 0)).At(a.Sub(b).Len()/2, 0, 0), a.Sub(b).Len()/2, 0.022, 0.022, 0.005, hs2ZnBrass.Scale(0.7), hs2ZnBrass.Scale(0.8))
		}
		for z := 0.12; z < H-0.05; z += 0.2 {
			k := z / H
			ww := w * (1 - 0.45*k)
			for _, q := range [][4]float64{{-1, -1, 1, -1}, {1, -1, 1, 1}, {1, 1, -1, 1}, {-1, 1, -1, -1}} {
				m.Tube(C.Add(v3(q[0]*ww, q[1]*ww, z)), C.Add(v3(q[2]*ww*0.93, q[3]*ww*0.93, z+0.15)), 0.008, 4, hs2ZnBrass.Scale(0.65))
			}
		}
		m.SetMat(MatScrap)
		m.BevelBox(WorldFrame().At(C.X, C.Y, H), 0.3, 0.3, 0.04, 0.01, hs2ZnRust.Scale(0.9), hs2ZnSteel.Scale(0.7))
		xseZLamp(m, C.Add(v3(0.26, -0.26, H+0.04)), 0.2)
		H += 0.04
	default:
		m.SetMat(MatMarble)
		m.ExtrudeZ(WorldFrame().At(C.X, C.Y, 0), secOctC(1.7, 1.7, 0.5), 0, 0.06, 0.012, st.Body2, st.Body)
		for i := 0; i < 4; i++ {
			a := float64(i)/4*2*math.Pi + math.Pi/4
			d := v3(math.Cos(a), math.Sin(a), 0)
			foot := C.Add(d.Mul(0.72)).Add(v3(0, 0, 0.06))
			knee := C.Add(d.Mul(0.6)).Add(v3(0, 0, H*0.9))
			hip := C.Add(d.Mul(0.16)).Add(v3(0, 0, H-0.08))
			m.SetMat(MatPaint)
			for _, seg := range [][2]V3{{foot, knee}, {knee, hip}} {
				m.SweepF([]V3{seg[0], seg[1]}, v3(0, 0, 1), func(_ int, t float64) [][2]float64 {
					return [][2]float64{{-0.05, 0}, {0, 0.06}, {0.05, 0}, {0, -0.06}}
				}, st.Body, true)
			}
			m.LatheAxis(knee.Sub(v3(0, 0, 0.05)), v3(0, 0, 1), 0.1, [][2]float64{{0, 0.06}, {0.5, 0.08}, {1, 0.05}}, 6, st.Trim, true)
			m.LatheAxis(foot.Sub(v3(0, 0, 0.01)), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.09}, {1, 0.05}}, 6, st.Trim, true)
			m.GlowDot(st.Light, knee.Add(v3(0, 0, 0.07)), 0.02)
		}
		m.SetMat(MatPaint)
		m.LatheAxis(C.Add(v3(0, 0, H-0.15)), v3(0, 0, 1), 0.16, [][2]float64{{0, 0.1}, {0.6, 0.28}, {1, 0.3}}, 8, st.Body2, true)
		m.LatheAxis(C.Add(v3(0, 0, H-0.03)), v3(0, 0, 1), 0.03, [][2]float64{{0, 0.31}, {1, 0.31}}, 8, st.Trim, false)
		H += 0.01
	}
	g10TurLauncher(m, C.Add(v3(0, 0, H)), 1.25, st, c.PC)
	if key == "amberhivers" {
		for _, sg := range []float64{-1, 1} {
			b := C.Add(v3(-0.06*sg, 0.06*sg, H+0.25))
			m.SetMat(MatMetal)
			m.LatheAxis(b, v3(0.35, 0.35, 1).Norm(), 0.4, [][2]float64{{0, 0.035}, {0.6, 0.045}, {0.85, 0.09}, {1, 0.15}}, 7, geoBronze.Scale(1.15), false)
		}
	}
}

func g10Tur2Style(key string, c *SFBCtx) g10TurSty {
	switch key {
	case "ironcohort":
		return g10TurSty{hexc(0x8a8a86), hexc(0x6c6c6a), c.Main, hexc(0x5a5a5a), c.Glow, MatCut}
	case "krasia":
		return g10TurSty{hexc(0x6a6e76), hexc(0x50545c), hexc(0xa01820), hexc(0x9ba3ab), hexc(0x70b8ff), MatCut}
	case "guard":
		return g10TurSty{hexc(0x8a8468), hexc(0x6a6450), c.Main, hexc(0x5e5e5a), c.Glow, MatCut}
	case "eltha":
		return g10TurSty{hexc(0xd8cfb8), hexc(0xb8ae98), hexc(0x8e1b1b), hexc(0x2a2a2e), c.Glow, MatCut}
	}
	return g10TurSty{c.Main, c.Main.Scale(0.8), c.Glow, c.Sec, c.Glow, MatPaint}
}

func g10Tur2Post(m *Mesh, c *SFBCtx, key string) {
	m.ZBuf = true
	st := g10Tur2Style(key, c)
	S := c.S
	C := v3(S/2, S/2, 0)
	W := WorldFrame()
	top := 0.9
	switch key {
	case "ironcohort", "krasia", "guard", "eltha":
		m.SetMat(MatCut)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(0.88, 0.88, 0.12), 0, 0.06, 0.012, st.Body2, st.Body)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(0.62, 0.62, 0.1), 0.06, 0.14, 0.01, st.Body2, st.Body)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(0.34, 0.34, 0.1), 0.14, 0.8, 0.01, st.Body, st.Body)
		for i := 0; i < 4; i++ {
			a := float64(i)/4*2*math.Pi + math.Pi/4
			d := v3(math.Cos(a), math.Sin(a), 0)
			f := Frame{C.Add(d.Mul(0.17)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}
			m.Extrude(f, [][2]float64{{0, 0.14}, {0.13, 0.14}, {0, 0.6}}, -0.03, 0.03, 0.008, st.Body2, st.Body2)
		}
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(0.38, 0.38, 0.11), 0.62, 0.66, 0.005, st.Trim, st.Trim)
		m.SetMat(MatCut)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(0.46, 0.46, 0.13), 0.8, 0.86, 0.01, st.Body2, st.Body)
		hwiCrenels(m, W.At(C.X, C.Y, 0.86), secOctC(0.46, 0.46, 0.13), 0, 1, 0.05, st.Body, st.Body.Scale(1.06))
		m.SetMat(MatFlat)
		m.Glow(st.Light, v3(C.X+0.171, C.Y-0.03, 0.4), v3(C.X+0.171, C.Y+0.03, 0.4), v3(C.X+0.171, C.Y+0.025, 0.52), v3(C.X+0.171, C.Y-0.025, 0.52))
		top = 0.86
	default:
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), g10Poly(0.44, 0.44, 8), 0, 0.06, 0.02, st.Body2, st.Body)
		stalk := Spline([]V3{C.Add(v3(-0.12, -0.12, 0.05)), C.Add(v3(-0.14, -0.14, 0.45)), C.Add(v3(-0.02, -0.02, 0.8)), C.Add(v3(0.02, 0.02, 0.9))}, 3)
		m.SweepF(stalk, v3(1, -1, 0).Norm(), func(_ int, t float64) [][2]float64 {
			w := 0.1 * (1 - 0.4*t)
			return [][2]float64{{-w, -w * 0.7}, {0, -w}, {w, -w * 0.7}, {w, w * 0.7}, {0, w}, {-w, w * 0.7}}
		}, st.Body, true)
		m.SetMat(MatFlat)
		k := len(m.cur.F)
		for i := 0; i+1 < len(stalk)-2; i++ {
			g10Strip(m, stalk[i].Add(v3(0.07, 0.07, 0)), stalk[i+1].Add(v3(0.07, 0.07, 0)), v3(1, 1, 0), 0.015, st.Light, true)
		}
		g10GlowFrom(m, k)
		top = 0.9
	}
	g10TurTwin(m, C.Add(v3(0, 0, top)), math.Pi/4, 1.0, st, c.PC)
}

func g10Tur2AA(m *Mesh, c *SFBCtx, key string) {
	m.ZBuf = true
	st := g10Tur2Style(key, c)
	S := c.S
	C := v3(S/2, S/2, 0)
	W := WorldFrame()
	H := 1.05
	switch key {
	case "ironcohort", "krasia", "guard", "eltha":
		m.SetMat(MatCut)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(1.75, 1.75, 0.3), 0, 0.07, 0.015, st.Body2, st.Body)
		for i := 0; i < 4; i++ {
			a := float64(i)/4*2*math.Pi + math.Pi/4
			d := v3(math.Cos(a), math.Sin(a), 0)
			f := Frame{C, d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}
			var prof [][2]float64
			for k := 0; k <= 5; k++ {
				t := float64(k) / 5
				prof = append(prof, [2]float64{0.75 - 0.55*t, 0.07 + (H-0.12)*math.Sin(t*math.Pi/2)})
			}
			for k := 5; k >= 0; k-- {
				t := float64(k) / 5
				prof = append(prof, [2]float64{0.75 - 0.55*t - 0.12*(1-t), 0.07 + (H-0.12)*math.Sin(t*math.Pi/2)*0.82})
			}
			m.SetMat(MatCut)
			m.Extrude(f, prof, -0.05, 0.05, 0.01, st.Body2, st.Body)
			m.BevelBox(W.At(C.X+d.X*0.75, C.Y+d.Y*0.75, 0.16), 0.08, 0.08, 0.1, 0.012, st.Body2, st.Body)
		}
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(0.6, 0.6, 0.17), H-0.1, H, 0.01, st.Body2, st.Body)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(0.62, 0.62, 0.18), H-0.08, H-0.05, 0.005, st.Trim, st.Trim)
		hwiCrenels(m, W.At(C.X, C.Y, H), secOctC(0.6, 0.6, 0.17), 0, 1, 0.05, st.Body, st.Body.Scale(1.06))
		H += 0.02
	default:
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), g10Poly(0.86, 0.86, 8), 0, 0.07, 0.02, st.Body2, st.Body)
		m.LatheAxis(C.Add(v3(0, 0, 0.07)), v3(0, 0, 1), 0.45, [][2]float64{{0, 0.22}, {0.6, 0.12}, {1, 0.16}}, 8, st.Body, true)
		zr := H - 0.12
		for i := 0; i < 8; i++ {
			a1, a2 := float64(i)/8*2*math.Pi, float64(i+1)/8*2*math.Pi
			p1 := C.Add(v3(math.Cos(a1)*0.62, math.Sin(a1)*0.62, zr))
			p2 := C.Add(v3(math.Cos(a2)*0.62, math.Sin(a2)*0.62, zr))
			f := FrameAlong(p1, p2, v3(0, 0, 1))
			l := p2.Sub(p1).Len()
			m.BevelBox(f.At(l/2, 0, 0), l/2+0.02, 0.06, 0.05, 0.015, st.Body, st.Body.Scale(1.1))
		}
		m.SetMat(MatFlat)
		k := len(m.cur.F)
		for i := 0; i < 8; i++ {
			a1, a2 := float64(i)/8*2*math.Pi, float64(i+1)/8*2*math.Pi
			p1 := C.Add(v3(math.Cos(a1)*0.55, math.Sin(a1)*0.55, zr))
			p2 := C.Add(v3(math.Cos(a2)*0.55, math.Sin(a2)*0.55, zr))
			g10Strip(m, p1, p2, v3(0, 0, 1), 0.03, st.Light, true)
		}
		g10GlowFrom(m, k)
		for i := 0; i < 4; i++ {
			a := float64(i)/4*2*math.Pi + math.Pi/4
			g10Strip(m, C.Add(v3(math.Cos(a)*0.15, math.Sin(a)*0.15, 0.45)), C.Add(v3(math.Cos(a)*0.55, math.Sin(a)*0.55, zr)), v3(0, 0, 1), 0.02, st.Light, true)
		}
		m.SetMat(MatPaint)
		m.LatheAxis(C.Add(v3(0, 0, 0.5)), v3(0, 0, 1), H-0.5, [][2]float64{{0, 0.12}, {1, 0.2}}, 8, st.Body2, true)
	}
	g10TurLauncher(m, C.Add(v3(0, 0, H)), 1.25, st, c.PC)
}

func g10Tur3Style(key string, c *SFBCtx) g10TurSty {
	switch key {
	case "capasia", "velokia", "eva":
		st := xduStyle(xduKey(c.F))
		m := MatPaint
		if key == "eva" {
			m = MatMarble
		}
		return g10TurSty{st.Wall, st.Wall2.Scale(0.9), st.Pan, st.Metal, st.Glow, m}
	case "columbia":
		return g10TurSty{hexc(0x6a7048), hexc(0x52583a), hexc(0xd8a818), hexc(0x4a4e48), hexc(0x9ad0ff), MatPaint}
	}
	return g10TurSty{hexc(0x5a6068), hexc(0x3c4048), hexc(0x2a58c8), hexc(0x4a4e54), hexc(0xffa040), MatPaint}
}

func g10TurHeavy(m *Mesh, p V3, yaw, k float64, st g10TurSty, pc RGB) {
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(yaw)
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), 0.05*k, [][2]float64{{0, 0.26 * k}, {1, 0.24 * k}}, 8, st.Gun.Scale(0.8), true)
	m.SetMat(MatPaint)
	m.Extrude(Frame{f.P(0, 0, 0.05*k), f.X, f.Y, f.Z}, [][2]float64{{-0.22 * k, 0}, {0.2 * k, 0}, {0.26 * k, 0.07 * k}, {0.12 * k, 0.17 * k}, {-0.18 * k, 0.17 * k}, {-0.24 * k, 0.08 * k}}, -0.16*k, 0.16*k, 0.02*k, st.Gun, st.Gun.Scale(1.1))
	m.BevelBox(f.At(-0.04*k, 0, 0.23*k), 0.08*k, 0.1*k, 0.012*k, 0.005*k, pc, pc)
	m.SetMat(MatMetal)
	m.SweepF([]V3{f.P(0.2*k, 0, 0.12*k), f.P(0.75*k, 0, 0.12*k)}, f.Z, func(_ int, t float64) [][2]float64 {
		r := 0.04*k - 0.01*k*t
		return g10HexSec(r, r)
	}, hexc(0x3a3a3e), true)
	m.BevelBox(f.At(0.75*k, 0, 0.12*k), 0.05*k, 0.045*k, 0.04*k, 0.01*k, hexc(0x2a2a2e), hexc(0x3a3a3e))
	m.Glow(st.Light, f.P(0.261*k, -0.08*k, 0.1*k), f.P(0.261*k, 0.08*k, 0.1*k), f.P(0.255*k, 0.08*k, 0.12*k), f.P(0.255*k, -0.08*k, 0.12*k))
}

func g10Tur3Heavy(m *Mesh, c *SFBCtx, key string) {
	m.ZBuf = true
	st := g10Tur3Style(key, c)
	S := c.S
	C := v3(S/2, S/2, 0)
	W := WorldFrame()
	top := 0.5
	switch key {
	case "eva":
		m.SetMat(MatMarble)
		for i := 0; i < 3; i++ {
			w := 1.7 - 0.32*float64(i)
			m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(w, w, 0.06), 0.14*float64(i), 0.14*float64(i+1), 0.012, st.Body2, st.Body)
			m.SetMat(MatPaint)
			m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(w+0.02, w+0.02, 0.06), 0.14*float64(i+1)-0.03, 0.14*float64(i+1), 0.005, st.Trim, st.Trim)
			m.SetMat(MatMarble)
		}
		for _, q := range [][2]float64{{1, -1}, {1, 1}, {-1, 1}} {
			m.SetMat(MatPaint)
			b := C.Add(v3(q[0]*0.72, q[1]*0.72, 0.14))
			xzgSpk(m, b, v3(0, 0, 1), 0.3, 0.04, st.Trim)
		}
		top = 0.42
	case "velokia":
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(1.8, 1.8, 0.2), 0, 0.06, 0.012, st.Body2, st.Body)
		m.LoftF(W.At(C.X, C.Y, 0.06).Pitch(math.Pi/2), []float64{0, 0.36, 0.42}, [][][2]float64{secOctC(1.5, 1.3, 0.12), secOctC(0.95, 0.85, 0.08), secOctC(0.95, 0.85, 0.08)}, st.Body, true)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(1.36, 1.18, 0.1), 0.18, 0.22, 0.006, st.Trim, st.Trim)
		for i := 0; i < 4; i++ {
			a := float64(i)/4*2*math.Pi + math.Pi/4
			d := v3(math.Cos(a), math.Sin(a), 0)
			xzgSpk(m, C.Add(d.Mul(0.62)).Add(v3(0, 0, 0.12)), d.Add(v3(0, 0, 0.25)), 0.3, 0.04, st.Body2)
		}
		top = 0.48
	case "columbia":
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(1.8, 1.8, 0.1), 0, 0.05, 0.012, hexc(0x5a5a52), hexc(0x6a6a62))
		m.Extrude(Frame{C, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.75, 0.05}, {0.75, 0.05}, {0.55, 0.42}, {-0.6, 0.42}}, -0.62, 0.62, 0.02, st.Body, st.Body.Scale(1.1))
		m.SetMat(MatFlat)
		for i := -5; i <= 5; i++ {
			y := C.Y + float64(i)*0.1
			m.Face(st.Trim, v3(C.X+0.66, y-0.04, 0.1), v3(C.X+0.66, y+0.01, 0.1), v3(C.X+0.64, y+0.04, 0.16), v3(C.X+0.64, y-0.01, 0.16))
		}
		m.Glow(st.Light, v3(C.X+0.6, C.Y-0.3, 0.3), v3(C.X+0.6, C.Y+0.3, 0.3), v3(C.X+0.59, C.Y+0.3, 0.33), v3(C.X+0.59, C.Y-0.3, 0.33))
		top = 0.42
	default:
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(1.8, 1.8, 0.5), 0, 0.06, 0.012, st.Body2, st.Body)
		m.LoftF(W.At(C.X, C.Y, 0.06).Pitch(math.Pi/2), []float64{0, 0.32, 0.38}, [][][2]float64{secOctC(1.45, 1.45, 0.42), secOctC(0.98, 0.98, 0.3), secOctC(0.92, 0.92, 0.28)}, st.Body, true)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(1.3, 1.3, 0.38), 0.16, 0.21, 0.006, st.Trim, st.Trim)
		top = 0.44
	}
	g10TurHeavy(m, C.Add(v3(0, 0, top)), math.Pi/4, 1.0, st, c.PC)
}

func g10Tur3AA(m *Mesh, c *SFBCtx, key string) {
	m.ZBuf = true
	st := g10Tur3Style(key, c)
	S := c.S
	C := v3(S/2, S/2, 0)
	W := WorldFrame()
	H := 1.05
	switch key {
	case "velokia":
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(1.7, 1.7, 0.2), 0, 0.06, 0.012, st.Body2, st.Body)
		w := 0.42
		for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			a := C.Add(v3(q[0]*w, q[1]*w, 0.06))
			b := C.Add(v3(q[0]*w*0.5, q[1]*w*0.5, H))
			f := FrameAlong(a, b, v3(1, 0, 0))
			l := b.Sub(a).Len()
			m.BevelBox(f.At(l/2, 0, 0), l/2, 0.03, 0.03, 0.008, st.Body, st.Body2)
		}
		m.SetMat(MatMetal)
		for z := 0.15; z < H-0.1; z += 0.22 {
			ww := w * (1 - 0.5*z/H)
			for _, q := range [][4]float64{{-1, -1, 1, -1}, {1, -1, 1, 1}, {1, 1, -1, 1}, {-1, 1, -1, -1}} {
				m.Tube(C.Add(v3(q[0]*ww, q[1]*ww, z)), C.Add(v3(q[2]*ww*0.9, q[3]*ww*0.9, z+0.18)), 0.01, 4, st.Metal())
			}
		}
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(0.6, 0.6, 0.08), H-0.06, H, 0.01, st.Body2, st.Body)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(0.62, 0.62, 0.08), H-0.05, H-0.02, 0.005, st.Trim, st.Trim)
	case "eva":
		m.SetMat(MatMarble)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(1.75, 1.75, 0.1), 0, 0.08, 0.012, st.Body2, st.Body)
		for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			p := C.Add(v3(q[0]*0.48, q[1]*0.48, 0.08))
			m.ExtrudeZ(W.At(p.X, p.Y, 0), secOctC(0.12, 0.12, 0.035), 0.08, H-0.12, 0.006, st.Body, st.Body)
			m.SetMat(MatPaint)
			m.ExtrudeZ(W.At(p.X, p.Y, 0), secOctC(0.17, 0.17, 0.04), H-0.14, H-0.1, 0.005, st.Trim, st.Trim)
			m.SetMat(MatMarble)
		}
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(1.2, 1.2, 0.08), H-0.1, H, 0.01, st.Body2, st.Body)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(1.24, 1.24, 0.08), H-0.04, H-0.01, 0.005, st.Trim, st.Trim)
	case "columbia":
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(1.75, 1.75, 0.2), 0, 0.05, 0.012, hexc(0x5a5a52), hexc(0x6a6a62))
		for i := 0; i < 3; i++ {
			a := float64(i)/3*2*math.Pi + 0.3
			d := v3(math.Cos(a), math.Sin(a), 0)
			foot := C.Add(d.Mul(0.75)).Add(v3(0, 0, 0.05))
			knee := C.Add(d.Mul(0.58)).Add(v3(0, 0, H*0.6))
			hip := C.Add(d.Mul(0.16)).Add(v3(0, 0, H-0.06))
			for _, seg := range [][2]V3{{foot, knee}, {knee, hip}} {
				f := FrameAlong(seg[0], seg[1], v3(0, 0, 1))
				l := seg[1].Sub(seg[0]).Len()
				m.BevelBox(f.At(l/2, 0, 0), l/2+0.03, 0.06, 0.05, 0.012, st.Body, st.Body2)
			}
			m.BevelBox(W.At(foot.X, foot.Y, 0.08), 0.12, 0.12, 0.04, 0.01, st.Body2, st.Body)
		}
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(0.62, 0.62, 0.15), H-0.08, H, 0.012, st.Body2, st.Body)
	default:
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(1.75, 1.75, 0.5), 0, 0.06, 0.012, st.Body2, st.Body)
		for i := 0; i < 3; i++ {
			a := float64(i)/3*2*math.Pi + 0.3
			d := v3(math.Cos(a), math.Sin(a), 0)
			leg := Spline([]V3{C.Add(d.Mul(0.75)).Add(v3(0, 0, 0.05)), C.Add(d.Mul(0.7)).Add(v3(0, 0, 0.6)), C.Add(d.Mul(0.22)).Add(v3(0, 0, H))}, 3)
			m.SweepF(leg, v3(0, 0, 1), func(_ int, t float64) [][2]float64 {
				w := 0.07 * (1 - 0.3*t)
				return secOctC(w*2, w*1.6, w*0.5)
			}, st.Body, true)
			m.ExtrudeZ(W.At(C.X+d.X*0.75, C.Y+d.Y*0.75, 0), secOctC(0.2, 0.2, 0.06), 0.05, 0.12, 0.008, st.Trim, st.Trim)
		}
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(0.62, 0.62, 0.18), H-0.08, H, 0.012, st.Body2, st.Body)
		m.ExtrudeZ(W.At(C.X, C.Y, 0), secOctC(0.64, 0.64, 0.18), H-0.06, H-0.03, 0.005, st.Trim, st.Trim)
	}
	g10TurLauncher(m, C.Add(v3(0, 0, H)), 1.25, st, c.PC)
}

func (s g10TurSty) Metal() RGB {
	return s.Gun.Scale(0.9)
}

func mavaTower(m *Mesh, x, y, z, r, h float64, stone, trim RGB, nrt bool) {
	m.Frustum(x, y, z, h, r, r*.65, 8, stone)
	m.Cylinder(x, y, z+h*.8, h*.12, r*.85, 8, trim)
	for i := 0; i < 4; i++ {
		a := float64(i) * math.Pi / 2
		px, py := x+math.Cos(a)*r*.7, y+math.Sin(a)*r*.7
		m.Cone(px, py, z+h, h*.3, r*.19, 5, stone)
	}
	for i := 0; i < 3; i++ {
		a := float64(i) * math.Pi * .5
		px, py := x+math.Cos(a)*r*.83, y+math.Sin(a)*r*.83
		m.Box(px-.035, py-.035, z+h*.4, px+.035, py+.035, z+h*.63, trim.Scale(.3), trim.Scale(.3))
	}
	if nrt {
		m.Cone(x, y, z+h, h*.42, r*.6, 6, trim.Mix(hexc(0xe0e5e5), .35))
	}
}

func mavaRoof(m *Mesh, x, y, z, w, d, h float64, col RGB) {
	m.Face(col, v3(x-w/2, y-d/2, z), v3(x-w/2, y+d/2, z), v3(x, y+d/2, z+h), v3(x, y-d/2, z+h))
	m.Face(col.Scale(.8), v3(x, y-d/2, z+h), v3(x, y+d/2, z+h), v3(x+w/2, y+d/2, z), v3(x+w/2, y-d/2, z))
	m.Face(col.Scale(.7), v3(x-w/2, y-d/2, z), v3(x, y-d/2, z+h), v3(x+w/2, y-d/2, z))
}

func mavaBuilding(m *Mesh, k BKind, c *SFBCtx) bool {
	if fleBuilding(m, k, c) {
		return true
	}
	m.ZBuf = true
	m.SetMat(MatPaint)
	s := c.S
	stone := c.Main
	trim := c.Metal
	wood := hexc(0x67513d)
	dark := c.Dark
	ang := c.F.Key == "fwc_north"
	gob := c.F.Key == "fwc_cavern"
	mor := c.F.Key == "fwc_atlantica"
	defer m.Transform(func(p V3) V3 {
		return p.Add(v3(s/2, s/2, 0))
	})
	m.Box(-s*.47, -s*.47, 0, s*.47, s*.47, .09, stone.Scale(.55), stone.Scale(.8))
	hall := func(x, y, w, d, h float64) {
		m.BevelBox(WorldFrame().At(x, y, .1+h/2), w/2, d/2, h/2, .03, stone, trim.Scale(.7))
		mavaRoof(m, x, y, .1+h, w*1.08, d*1.08, h*.45, dark.Mix(c.PC, .15))
		m.Box(x+w/2-.01, y-d*.16, .11, x+w/2+.015, y+d*.16, h*.65, dark, dark)
	}
	brazier := func(x, y, z float64) {
		m.Cylinder(x, y, z, .18, .09, 7, trim)
		m.GlowDot(c.Glow, v3(x, y, z+.2), .08)
	}
	fence := func() {
		for _, side := range []float64{-1, 1} {
			for i := 0; i < 6; i++ {
				x := s * (-.38 + float64(i)*.15)
				m.Rod(v3(x, side*s*.38, .1), v3(x, side*s*.38, .65), .035, .025, 5, wood)
			}
			m.Rod(v3(-s*.38, side*s*.38, .4), v3(s*.38, side*s*.38, .4), .025, .025, 5, wood)
		}
	}
	switch k {
	case BWonder:
		if c.F.Key == "fwc_iron" {
			m.Cylinder(0, 0, .1, s*.08, s*.36, 16, stone.Scale(.65))
			m.Frustum(0, 0, s*.08, s*.92, s*.18, s*.1, 8, dark)
			for _, x := range []float64{-.12, .12} {
				for _, y := range []float64{-.12, .12} {
					m.Rod(v3(x*s, y*s, .2), v3(x*s, y*s, s*1.12), s*.055, s*.045, 6, stone)
					m.Rod(v3(x*s, y*s, s*1.12), v3(x*s*1.9, y*s*1.9, s*1.4), s*.045, 0, 6, stone)
				}
			}
			m.Cylinder(0, 0, s*.92, .1, s*.19, 8, trim.Scale(.5))
			brazier(s*.12, s*.12, s*.98)
		} else if mor {
			for i := 0; i < 3; i++ {
				r := s * (.37 - float64(i)*.085)
				z := .1 + float64(i)*s*.16
				m.Cylinder(0, 0, z, s*.17, r, 12, stone.Scale(.75))
			}
			mavaTower(m, 0, 0, s*.5, s*.13, s*.65, stone, trim, false)
			for _, side := range []float64{-1, 1} {
				m.Rod(v3(0, side*s*.08, s*1.1), v3(0, side*s*.16, s*1.37), s*.035, 0, 6, stone)
			}
			m.Sphere(0, 0, s*1.32, s*.095, 10, abcFire)
			m.Rod(v3(.075*s, 0, s*1.26), v3(.075*s, 0, s*1.38), s*.013, s*.013, 6, dark)
		} else if gob {
			for _, side := range []float64{-1, 1} {
				m.Dome(0, side*s*.27, .1, s*.25, s*.55, 8, stone)
				mavaTower(m, s*.2, side*s*.24, .1, s*.07, s*.55, stone, trim, false)
			}
			m.Box(-s*.05, -s*.19, .1, s*.05, s*.19, s*.45, dark, dark)
			m.Box(-s*.14, -s*.35, s*.46, s*.14, s*.35, s*.59, stone, trim)
			for i := 0; i < 5; i++ {
				y := (-.16 + float64(i)*.08) * s
				m.Rod(v3(s*.06, y, .1), v3(s*.06, y, s*.45), .035, .035, 5, wood)
			}
		} else {
			hall(0, 0, s*.6, s*.6, s*.42)
			for _, x := range []float64{-.3, .3} {
				for _, y := range []float64{-.3, .3} {
					mavaTower(m, x*s, y*s, .1, s*.1, s*.75, stone, trim, true)
				}
			}
			mavaTower(m, -s*.1, 0, s*.4, s*.13, s*.65, stone, trim, true)
		}
		return true
	case BTownCenter, BCastle:
		if gob {
			m.Dome(-s*.1, 0, .1, s*.37, s*.5, 8, stone)
			m.Box(s*.12, -s*.16, .1, s*.35, s*.16, s*.3, dark, dark)
		} else {
			hall(-s*.08, 0, s*.56, s*.55, s*(.35+float64(c.Age)*.035))
		}
		for _, side := range []float64{-1, 1} {
			mavaTower(m, s*.17, side*s*.3, .1, s*.095, s*.57, stone, trim, ang)
			brazier(s*.37, side*s*.18, .13)
		}
		if k == BCastle {
			mavaTower(m, -s*.23, 0, .1, s*.12, s*.85, stone, trim, ang)
		}
	case BWall, BPalisade:
		m.Box(-s*.5, -.16, .1, s*.5, .16, .9, stone, trim)
		for i := -2; i <= 2; i++ {
			m.Cone(float64(i)*s*.2, 0, .88, .35, .06, 5, dark)
		}
		return true
	case BGate, BPalGate:
		for _, side := range []float64{-1, 1} {
			mavaTower(m, side*s*.35, 0, .1, s*.16, 1, stone, trim, ang)
		}
		m.Box(-s*.27, -.11, .9, s*.27, .11, 1.1, stone, trim)
		for i := -2; i <= 2; i++ {
			m.Rod(v3(float64(i)*s*.09, 0, .1), v3(float64(i)*s*.09, 0, .92), .025, .025, 5, wood)
		}
		return true
	case BTower, BDefInf, BDefVeh, BDefAir, BPowerGen, BShieldGen:
		mavaTower(m, 0, 0, .1, s*.26, s*.9, stone, trim, ang)
		switch k {
		case BDefInf, BDefAir:
			mavaBow(m, v3(s*.15, 0, s*.97), wood, trim, true)
			if k == BDefAir {
				m.Rod(v3(0, 0, s*.94), v3(s*.38, 0, s*1.2), .035, .025, 6, trim)
			}
		case BDefVeh:
			m.Rod(v3(0, 0, s*.98), v3(-s*.3, 0, s*1.28), .045, .04, 6, wood)
			m.Sphere(-s*.3, 0, s*1.3, s*.09, 7, stone)
		case BPowerGen:
			brazier(0, 0, s*1.05)
		case BShieldGen:
			for i := 0; i < 4; i++ {
				a := float64(i) * math.Pi / 2
				x, y := math.Cos(a)*s*.35, math.Sin(a)*s*.35
				m.Rod(v3(x, y, .1), v3(x, y, s*.7), .04, .02, 6, stone)
				m.GlowDot(c.Glow, v3(x, y, s*.74), .06)
			}
			m.GlowDot(c.Glow, v3(0, 0, s*1.1), s*.1)
		}
		return true
	case BFarm:
		for i := -4; i <= 4; i++ {
			y := float64(i) * s * .09
			m.Box(-s*.4, y, .1, s*.4, y+s*.035, .15, wood, hexc(0x7a6c47))
			for j := -2; j <= 2; j++ {
				m.Cone(float64(j)*s*.14, y, .15, .12, .025, 5, hexc(0x8c8c5b))
			}
		}
		return true
	case BDock:
		for i := -2; i <= 2; i++ {
			y := float64(i) * s * .15
			m.Box(-s*.43, y, .08, s*.4, y+s*.06, .18, wood, wood.Scale(1.1))
		}
		hall(-s*.22, 0, s*.26, s*.5, s*.23)
		for _, side := range []float64{-1, 1} {
			m.Rod(v3(s*.32, side*s*.32, 0), v3(s*.32, side*s*.32, .5), .04, .035, 6, wood)
		}
		return true
	case BStable, BNursery, BAirbase:
		fence()
		hall(-s*.23, 0, s*.32, s*.6, s*.24)
		if k == BAirbase {
			m.Frustum(s*.17, 0, .12, s*.35, s*.21, s*.18, 7, stone)
			for i := 0; i < 7; i++ {
				a := float64(i) * 2 * math.Pi / 7
				m.Rod(v3(s*.17+math.Cos(a)*s*.14, math.Sin(a)*s*.14, s*.47), v3(s*.17+math.Cos(a+.9)*s*.2, math.Sin(a+.9)*s*.2, s*.48), .025, .025, 5, wood)
			}
		}
		if k == BStable {
			for _, side := range []float64{-1, 1} {
				m.Rod(v3(s*.1, side*s*.24, .1), v3(s*.05, side*s*.2, s*.6), .05, .025, 7, c.Acc)
			}
		}
		if k == BNursery {
			m.Box(0, -s*.2, .1, s*.3, s*.2, .25, wood, c.Acc)
		}
	case BBarracks:
		if c.F.Key == "fwc_iron" || mor || gob {
			m.Cylinder(0, 0, .1, .16, s*.32, 12, stone)
			m.Cylinder(0, 0, .26, .015, s*.24, 12, dark)
			for i := 0; i < 6; i++ {
				a := float64(i) * math.Pi / 3
				x, y := math.Cos(a)*s*.34, math.Sin(a)*s*.34
				m.Rod(v3(x, y, .1), v3(x*.85, y*.85, s*.48), .05, .03, 5, wood)
			}
			brazier(s*.28, s*.1, .2)
		} else {
			hall(0, 0, s*.63, s*.56, s*.4)
			mavaTower(m, -s*.2, 0, .1, s*.1, s*.66, stone, trim, ang)
		}
	case BArchery:
		hall(-s*.2, 0, s*.36, s*.62, s*.3)
		for _, side := range []float64{-1, 1} {
			m.Rod(v3(s*.17, side*s*.22, .1), v3(s*.17, side*s*.22, .7), .025, .025, 5, wood)
			mavaShield(m, v3(s*.18, side*s*.22, .54), c.Acc, dark, true)
		}
	case BSiege:
		hall(-s*.18, -s*.12, s*.46, s*.42, s*.31)
		for _, side := range []float64{-1, 1} {
			m.Rod(v3(s*.2, side*s*.25, .1), v3(s*.2, side*s*.25, s*.53), .04, .04, 6, wood)
		}
		m.Rod(v3(s*.2, -s*.25, s*.53), v3(s*.2, s*.25, s*.53), .04, .04, 6, wood)
		m.Rod(v3(s*.05, 0, .25), v3(s*.4, 0, s*.55), .04, .03, 6, wood)
		mavaWheel(m, s*.05, s*.25, .2, .17, wood)
	case BBlacksmith, BMining:
		hall(-s*.18, 0, s*.43, s*.5, s*.27)
		m.Frustum(s*.17, 0, .1, s*.38, s*.22, s*.12, 8, stone)
		m.Cylinder(s*.17, 0, s*.48, s*.2, s*.09, 8, dark)
		brazier(s*.3, -s*.09, .16)
		if k == BBlacksmith {
			m.Box(s*.15, s*.2, .17, s*.35, s*.31, .32, trim, dark)
		}
	case BLumber:
		hall(-s*.2, 0, s*.36, s*.5, s*.23)
		for i := 0; i < 4; i++ {
			y := (-.25 + float64(i)*.16) * s
			m.Rod(v3(0, y, .16), v3(s*.39, y, .16), .06, .06, 8, wood)
		}
	case BMill:
		hall(-s*.1, 0, s*.5, s*.58, s*.3)
		for _, side := range []float64{-1, 1} {
			m.Rod(v3(s*.27, side*s*.26, .1), v3(s*.27, side*s*.26, s*.5), .025, .025, 5, wood)
		}
		m.Rod(v3(s*.27, -s*.26, s*.5), v3(s*.27, s*.26, s*.5), .025, .025, 5, wood)
		for _, side := range []float64{-1, 1} {
			m.Rod(v3(s*.27, side*s*.12, s*.5), v3(s*.27, side*s*.12, s*.34), .007, .007, 4, trim)
			m.Sphere(s*.27, side*s*.12, s*.3, .09, 8, hexc(0x81594b))
		}
	case BMonastery, BUniversity, BSpecA, BSpecB, BTech:
		hall(0, 0, s*.57, s*.51, s*.33)
		mavaTower(m, -s*.18, s*.19, .1, s*.09, s*.6, stone, trim, ang)
		switch k {
		case BMonastery:
			m.Cylinder(s*.3, 0, .1, .16, s*.14, 9, trim)
			brazier(s*.3, 0, .26)
		case BUniversity:
			for i := 0; i < 3; i++ {
				m.Box(s*.25, -s*.22+float64(i)*.14, .1, s*.39, -s*.13+float64(i)*.14, .3, c.Sec, c.Acc)
			}
		case BSpecA:
			if mor {
				fence()
				m.Rod(v3(s*.25, -s*.2, .1), v3(s*.25, -s*.2, s*.66), .06, 0, 7, c.Acc)
				m.Rod(v3(s*.25, s*.2, .1), v3(s*.25, s*.2, s*.66), .06, 0, 7, c.Acc)
			} else {
				m.Dome(s*.25, 0, .1, s*.2, s*.27, 7, stone)
			}
		case BSpecB:
			for _, side := range []float64{-1, 1} {
				mavaTower(m, s*.3, side*s*.2, .1, s*.06, s*.55, stone, trim, ang)
			}
			m.GlowDot(c.Glow, v3(s*.3, 0, s*.32), s*.08)
		case BTech:
			m.Cylinder(s*.25, 0, .1, s*.35, s*.12, 8, trim)
			m.Cone(s*.25, 0, s*.45, s*.2, s*.13, 8, dark)
		}
	case BMarket:
		hall(-s*.2, 0, s*.36, s*.6, s*.24)
		for _, side := range []float64{-1, 1} {
			m.Box(s*.05, side*s*.2-.1, .1, s*.36, side*s*.2+.1, .3, wood, c.PC)
			mavaRoof(m, s*.2, side*s*.2, .55, s*.35, .27, .12, c.PC)
		}
	default:
		hall(0, 0, s*.65, s*.55, s*.28)
		if gob {
			m.Dome(-s*.2, 0, .1, s*.22, s*.37, 7, stone)
		}
	}
	m.Rod(v3(-s*.35, -s*.34, .12), v3(-s*.35, -s*.34, s*.56), .02, .02, 5, wood)
	m.Face(c.PC, v3(-s*.35, -s*.34, s*.55), v3(-s*.35, -s*.12, s*.51), v3(-s*.35, -s*.34, s*.4))
	return true
}

func mavaBow(m *Mesh, p V3, wood, metal RGB, cross bool) {
	if cross {
		m.Box(p.X-.2, p.Y-.035, p.Z-.035, p.X+.32, p.Y+.035, p.Z+.035, wood, wood.Scale(1.2))
	}
	a, b := p.Add(v3(-.04, -.28, 0)), p.Add(v3(-.04, .28, 0))
	mid := p.Add(v3(.11, 0, 0))
	m.Rod(a, mid, .018, .024, 5, wood)
	m.Rod(mid, b, .024, .018, 5, wood)
	m.Rod(a, b, .004, .004, 4, metal)
	m.Rod(p.Add(v3(-.12, 0, 0)), p.Add(v3(.35, 0, 0)), .009, .009, 5, wood)
	m.Rod(p.Add(v3(.35, 0, 0)), p.Add(v3(.42, 0, 0)), .03, 0, 4, metal)
}

func mavaShield(m *Mesh, p V3, col, trim RGB, round bool) {
	if round {
		m.Rod(p, p.Add(v3(0, .04, 0)), .17, .17, 8, col)
		m.Sphere(p.X, p.Y+.05, p.Z, .035, 6, trim)
		return
	}
	m.Face(col, p.Add(v3(-.11, 0, .18)), p.Add(v3(.11, 0, .18)), p.Add(v3(.13, 0, -.05)), p.Add(v3(0, 0, -.23)), p.Add(v3(-.13, 0, -.05)))
	m.Rod(p.Add(v3(0, .008, -.13)), p.Add(v3(0, .008, .12)), .014, .014, 5, trim)
}

func mavaWheel(m *Mesh, x, y, z, r float64, col RGB) {
	m.Rod(v3(x, y-.025, z), v3(x, y+.025, z), r, r, 10, col)
	m.Rod(v3(x, y-.04, z), v3(x, y+.04, z), r*.22, r*.22, 8, col.Scale(1.5))
}

func fwgBuilding(m *Mesh, k BKind, c *SFBCtx) bool {
	m.ZBuf = true
	if flgBuilding(m, k, c) {
		return true
	}
	s := c.S
	defer m.Transform(func(p V3) V3 {
		return v3(s/2-p.X, s/2-p.Y, p.Z)
	})
	style := 0
	switch c.F.Key {
	case "fwc_aurelian":
		style = 1
	case "fwc_veinguard":
		style = 2
	case "fwc_transylvania":
		style = 3
	}
	stone, roof, wood := hexc(0xd7d5c6), hexc(0x657586), hexc(0x796047)
	if style == 1 {
		stone, roof = hexc(0xc6c2a1), hexc(0x7e936b)
	}
	if style == 2 {
		stone, roof = hexc(0x777f80), hexc(0x516d81)
	}
	if style == 3 {
		stone, roof = hexc(0xa6b0a7), hexc(0x52796f)
	}
	roof = roof.Mix(c.PC, .15)
	m.SetMat(MatCut)
	m.Box(-s*.48, -s*.48, 0, s*.48, s*.48, .1, stone.Scale(.65), stone.Scale(.82))
	if k == BWonder {
		fwgMonument(m, c, style, stone, roof)
		return true
	}
	if k == BFarm {
		m.SetMat(MatFlat)
		m.Box(-s*.44, -s*.44, .1, s*.44, s*.44, .15, hexc(0x6f563a), hexc(0x8b6942))
		for i := -3; i <= 3; i++ {
			for j := -3; j <= 3; j++ {
				x, y := float64(i)*s*.11, float64(j)*s*.11
				m.Rod(v3(x, y, .15), v3(x, y, .39), .014, .007, 4, hexc(0xb7ad58))
				m.Cone(x, y, .34, .1, .035, 5, hexc(0xd7c478))
			}
		}
		return true
	}
	if k == BWall || k == BPalisade || k == BGate || k == BPalGate {
		gate := k == BGate || k == BPalGate
		if gate {
			for _, x := range []float64{-s * .38, s * .38} {
				fwgTower(m, x, 0, .1, .18, s*.6, style, stone, roof, c.PC)
			}
			m.Box(-s*.42, -.15, s*.55, s*.42, .15, s*.73, stone, stone.Scale(1.1))
			for i := -3; i <= 3; i++ {
				m.Rod(v3(float64(i)*s*.09, 0, .1), v3(float64(i)*s*.09, 0, s*.58), .016, .016, 5, wood)
			}
		} else {
			m.Box(-s*.5, -.17, .1, s*.5, .17, s*.6, stone, stone.Scale(1.1))
			for i := -2; i <= 2; i++ {
				x := float64(i) * s * .2
				m.Box(x-.06, -.18, s*.6, x+.06, .18, s*.76, stone, stone.Scale(1.15))
			}
		}
		return true
	}
	if k == BPowerGen || k == BShieldGen {
		m.Cylinder(0, 0, .1, .15, s*.34, 10, stone)
		if k == BPowerGen {
			fwgTower(m, 0, 0, .25, s*.17, s*.8, style, stone, roof, c.PC)
			m.GlowDot(c.Glow, v3(0, 0, s*.87), s*.09)
		} else {
			m.Cylinder(0, 0, .25, .12, s*.2, 10, c.Acc)
			for i := 0; i < 4; i++ {
				a := float64(i) * math.Pi / 2
				x, y := math.Cos(a)*s*.3, math.Sin(a)*s*.3
				m.Rod(v3(x, y, .2), v3(x*.65, y*.65, s*.7), s*.045, s*.025, 7, stone)
				m.GlowDot(c.Glow, v3(x*.65, y*.65, s*.7), s*.045)
			}
			m.GlowDot(c.Glow, v3(0, 0, s*.53), s*.11)
		}
		return true
	}
	if style == 1 && (k == BHouse || k == BSiege) {
		fwgBldTree(m, 0, 0, .1, s*.92, wood, hexc(0xd1b963), k == BSiege)
		if k == BSiege {
			for i := 0; i < 5; i++ {
				a := float64(i) * math.Pi * 2 / 5
				m.Cylinder(math.Cos(a)*s*.30, math.Sin(a)*s*.30, .1, .18, s*.07, 7, stone)
			}
		}
		return true
	}
	if k == BDock {
		m.SetMat(MatPlank)
		for i := -3; i <= 3; i++ {
			x := float64(i) * s * .12
			m.Box(x-.05, -s*.46, .1, x+.05, s*.46, .25, wood, wood.Scale(1.15))
		}
		fwgHall(m, -s*.2, 0, .25, s*.4, s*.7, s*.38, style, stone, roof, c.PC)
		for _, y := range []float64{-s * .4, s * .4} {
			m.Cylinder(s*.33, y, .05, .53, .045, 7, wood)
		}
		return true
	}
	if k == BNursery {
		m.SetMat(MatPlank)
		for i := -2; i <= 2; i++ {
			p := float64(i) * s * .19
			for _, side := range []float64{-1, 1} {
				m.Rod(v3(p, side*s*.42, .1), v3(p, side*s*.42, s*.25), s*.018, s*.014, 6, wood)
				m.Rod(v3(side*s*.42, p, .1), v3(side*s*.42, p, s*.25), s*.018, s*.014, 6, wood)
			}
		}
		for _, side := range []float64{-1, 1} {
			for _, z := range []float64{s * .13, s * .21} {
				m.Rod(v3(-s*.42, side*s*.42, z), v3(s*.42, side*s*.42, z), s*.012, s*.012, 5, wood)
				m.Rod(v3(side*s*.42, -s*.42, z), v3(side*s*.42, s*.42, z), s*.012, s*.012, 5, wood)
			}
		}
		for _, x := range []float64{-s * .34, -s * .02} {
			for _, y := range []float64{s * .07, s * .34} {
				m.Rod(v3(x, y, .1), v3(x, y, s*.35), s*.022, s*.018, 6, wood)
			}
		}
		m.GableX(-s*.38, s*.02, s*.02, s*.39, s*.35, s*.09, .015, roof, wood)
		m.Box(-s*.31, s*.14, .1, -s*.06, s*.28, s*.17, wood, hexc(0xb7a66c))
		m.SetMat(MatCloth)
		m.Ellipsoid(v3(s*.14, s*.12, s*.15), v3(s*.29, s*.12, s*.15), s*.085, 8, hexc(0xb4a16b))
		return true
	}
	if k == BStable {
		fwgHall(m, -s*.22, 0, .1, s*.42, s*.8, s*.38, style, stone, roof, c.PC)
		for i := -2; i <= 2; i++ {
			y := float64(i) * s * .18
			m.Rod(v3(s*.43, y, .1), v3(s*.43, y, .48), .025, .02, 5, wood)
		}
		m.Rod(v3(s*.43, -s*.4, .3), v3(s*.43, s*.4, .3), .02, .02, 5, wood)
		for _, y := range []float64{-s * .4, s * .4} {
			m.Rod(v3(0, y, .3), v3(s*.43, y, .3), .02, .02, 5, wood)
		}
		m.Box(s*.1, -.1, .1, s*.33, .12, .24, wood, hexc(0xb19d61))
		return true
	}
	if k == BMining {
		m.SetMat(MatStone)
		m.Face(stone, v3(-s*.4, -s*.4, .1), v3(s*.3, -s*.4, .1), v3(s*.1, -s*.12, s*.7), v3(-s*.25, s*.1, s*.6))
		m.Face(stone.Scale(.8), v3(-s*.25, s*.1, s*.6), v3(s*.1, -s*.12, s*.7), v3(s*.4, s*.3, .1), v3(-s*.4, s*.4, .1))
		fwgPortal(m, s*.16, -s*.22, .1, s*.45, s*.48, stone, c.Acc)
		for _, y := range []float64{-s * .28, -s * .12} {
			m.Rod(v3(s*.12, y, .12), v3(s*.48, y, .12), .022, .022, 5, wood)
		}
		return true
	}
	if k == BTower || k == BDefInf || k == BDefVeh || k == BDefAir || k == BAirbase {
		if k == BDefInf {
			m.SetMat(MatCut)
			m.Box(-s*.39, -s*.28, .1, s*.39, s*.28, s*.39, stone, stone.Scale(1.10))
			for _, x := range []float64{-s * .25, s * .25} {
				fwgTower(m, x, s*.04, s*.39, s*.145, s*.35, style, stone, roof, c.PC)
			}
			for i := -2; i <= 2; i++ {
				x := float64(i) * s * .16
				m.Box(x-s*.045, -s*.30, s*.39, x+s*.045, -s*.23, s*.52, stone, stone.Scale(1.12))
			}
			fwgPortal(m, 0, -s*.29, .1, s*.21, s*.27, stone, c.Acc)
			return true
		}
		if k == BDefVeh && style == 1 {
			fwgBldTree(m, 0, 0, .1, s*.9, wood, hexc(0x7f9565), true)
			m.Sphere(s*.16, -s*.21, s*.66, s*.13, 7, stone)
			return true
		}
		fwgTower(m, 0, 0, .1, s*.25, s*.9, style, stone, roof, c.PC)
		z := s * .96
		switch k {
		case BAirbase:
			for i := 0; i < 10; i++ {
				a := float64(i) * math.Pi / 5
				m.Rod(v3(math.Cos(a)*s*.3, math.Sin(a)*s*.3, z), v3(math.Cos(a+.5)*s*.3, math.Sin(a+.5)*s*.3, z+.04), .035, .025, 5, wood)
			}
		case BDefVeh:
			m.Rod(v3(-s*.15, 0, z), v3(s*.3, 0, z+s*.2), .045, .025, 6, wood)
			m.Sphere(s*.28, 0, z+s*.2, .07, 6, stone)
		case BDefAir:
			m.Rod(v3(0, -s*.29, z+.08), v3(0, s*.29, z+.08), .025, .025, 5, wood)
			m.Rod(v3(-s*.12, 0, z), v3(s*.35, 0, z+.2), .025, .02, 5, c.Metal)
		}
		return true
	}
	if k == BCastle {
		m.SetMat(MatCut)
		m.Box(-s*.35, -s*.12, .1, s*.35, s*.38, s*.30, stone, stone.Scale(1.12))
		fwgTower(m, 0, s*.12, s*.30, s*.20, s*.97, style, stone, roof, c.PC)
		for _, x := range []float64{-s * .34, s * .34} {
			fwgTower(m, x, -s*.29, .1, s*.115, s*.48, style, stone, roof, c.PC)
			m.Box(x-s*.045, -s*.26, .1, x+s*.045, s*.32, s*.26, stone, stone.Scale(1.1))
		}
		m.Box(-s*.34, -s*.34, .1, s*.34, -s*.25, s*.30, stone, stone.Scale(1.1))
		for i := -3; i <= 3; i++ {
			x := float64(i) * s * .10
			m.Box(x-s*.026, -s*.35, s*.30, x+s*.026, -s*.24, s*.38, stone, stone.Scale(1.12))
		}
		fwgPortal(m, 0, -s*.36, .1, s*.22, s*.27, stone, c.Acc)
		for i := 0; i < 4; i++ {
			y := -s*.23 + float64(i)*s*.045
			m.Box(-s*.12, y, .1, s*.12, y+s*.045, .1+float64(i+1)*s*.05, stone, stone.Scale(1.1))
		}
		return true
	}
	if k == BTownCenter {
		if style == 2 {
			fwgHall(m, 0, 0, .1, s*.7, s*.75, s*.58, style, stone, roof, c.PC)
			for _, x := range []float64{-s * .35, s * .35} {
				fwgTower(m, x, -s*.30, .1, s*.14, s*.6, style, stone, roof, c.PC)
			}
			fwgPortal(m, 0, -s*.42, .1, s*.35, s*.52, stone, c.Acc)
		} else {
			fwgHall(m, 0, 0, .1, s*.6, s*.55, s*.5, style, stone, roof, c.PC)
			for _, x := range []float64{-s * .33, s * .33} {
				for _, y := range []float64{-s * .31, s * .31} {
					fwgTower(m, x, y, .1, s*.115, s*.55, style, stone, roof, c.PC)
				}
			}
			fwgTower(m, 0, s*.05, s*.5, s*.12, s*.53, style, stone, roof, c.PC)
		}
		return true
	}
	if k == BMarket {
		m.SetMat(MatPlank)
		for _, side := range []float64{-1, 1} {
			for i := -1; i <= 1; i++ {
				x, y := float64(i)*s*.28, side*s*.29
				m.Box(x-s*.10, y-s*.09, .1, x+s*.10, y+s*.09, s*.18, wood, wood.Scale(1.2))
				for _, dx := range []float64{-s * .11, s * .11} {
					m.Rod(v3(x+dx, y, .1), v3(x+dx, y, s*.38), s*.014, s*.012, 5, wood)
				}
				m.SetMat(MatCloth)
				m.GableX(x-s*.13, y-s*.12, x+s*.13, y+s*.12, s*.38, s*.06, .01, ternRGB(i%2 == 0, c.PC, hexc(0xd6bd8c)), wood)
				m.SetMat(MatPlank)
			}
		}
		m.SetMat(MatCut)
		m.Cylinder(0, 0, .1, s*.09, s*.13, 10, stone)
		m.Cylinder(0, 0, s*.09+.1, s*.08, s*.07, 10, stone.Scale(1.12))
		return true
	}
	if k == BSpecA {
		fwgHall(m, -s*.13, s*.10, .1, s*.48, s*.62, s*.57, style, stone, roof, c.PC)
		fwgHall(m, s*.25, s*.22, .1, s*.29, s*.38, s*.32, style, stone.Scale(.93), roof, c.PC)
		m.SetMat(MatCut)
		m.Box(s*.26, s*.22, .1, s*.34, s*.32, s*.66, stone.Scale(.8), stone)
		m.SetMat(MatPlank)
		for _, x := range []float64{s * .11, s * .31} {
			m.Cylinder(x, -s*.27, .1, s*.17, s*.055, 8, wood)
		}
		m.Box(-s*.28, -s*.39, .1, s*.01, -s*.33, s*.18, wood, wood.Scale(1.2))
		m.Rod(v3(s*.07, -s*.21, s*.46), v3(s*.25, -s*.21, s*.46), s*.012, s*.012, 5, wood)
		m.Box(s*.15, -s*.225, s*.29, s*.25, -s*.195, s*.43, c.PC, c.Acc)
		return true
	}
	if k == BUniversity {
		fwgHall(m, -s*.29, 0, .1, s*.28, s*.68, s*.38, style, stone, roof, c.PC)
		fwgHall(m, s*.29, 0, .1, s*.28, s*.68, s*.38, style, stone, roof, c.PC)
		fwgHall(m, 0, s*.27, .1, s*.36, s*.23, s*.47, style, stone, roof, c.PC)
		fwgTower(m, 0, s*.27, s*.47, s*.105, s*.39, style, stone, roof, c.PC)
		m.SetMat(MatCut)
		m.Box(-s*.10, -s*.10, .1, s*.10, s*.04, s*.21, stone, stone.Scale(1.1))
		m.SetMat(MatCloth)
		m.Face(hexc(0xe8dec1), v3(-s*.11, -s*.13, s*.23), v3(0, -s*.10, s*.26), v3(0, s*.05, s*.26), v3(-s*.11, s*.02, s*.23))
		m.Face(hexc(0xd0c4a4), v3(s*.11, -s*.13, s*.23), v3(0, -s*.10, s*.26), v3(0, s*.05, s*.26), v3(s*.11, s*.02, s*.23))
		return true
	}
	if k == BTech {
		m.SetMat(MatCut)
		m.Cylinder(0, s*.04, .1, s*.43, s*.35, 8, stone)
		m.Cylinder(0, s*.04, s*.43+.1, s*.055, s*.38, 8, stone.Scale(1.15))
		m.Cone(0, s*.04, s*.485+.1, s*.27, s*.40, 8, roof)
		fwgHall(m, 0, -s*.31, .1, s*.35, s*.26, s*.27, style, stone, roof, c.PC)
		for _, side := range []float64{-1, 1} {
			if style == 2 {
				m.Box(side*s*.27-s*.045, s*.21, .1, side*s*.27+s*.045, s*.31, s*.85, stone.Scale(.8), stone)
				m.GlowDot(hexc(0xe9a95e), v3(side*s*.27, s*.26, s*.86), s*.035)
			} else {
				m.Rod(v3(side*s*.31, -s*.27, .1), v3(side*s*.31, -s*.27, s*.58), s*.012, s*.01, 5, wood)
				m.SetMat(MatCloth)
				m.Face(c.PC, v3(side*s*.31, -s*.27, s*.56), v3(side*s*.31+s*.11, -s*.27, s*.52), v3(side*s*.31+s*.11, -s*.27, s*.33), v3(side*s*.31, -s*.27, s*.36))
				m.SetMat(MatCut)
			}
		}
		return true
	}
	if k == BMonastery && style == 1 {
		m.Cylinder(0, 0, .1, .25, s*.30, 12, stone)
		m.Cylinder(0, 0, .35, .035, s*.23, 12, hexc(0x84afab))
		for _, x := range []float64{-s * .35, s * .35} {
			fwgBldTree(m, x, s*.15, .1, s*.55, wood, hexc(0xc6b879), false)
		}
		return true
	}
	w, d, h := s*.72, s*.56, s*.40
	if k == BHouse {
		w, d, h = s*.6, s*.62, s*.32
	}
	if k == BSpecB {
		h = s * .52
		d = s * .68
	}
	fwgHall(m, -s*.08, s*.07, .1, w, d, h, style, stone, roof, c.PC)
	switch k {
	case BMill:
		fwgTower(m, s*.2, -s*.24, .1, s*.13, s*.48, style, stone, roof, c.PC)
		for i := 0; i < 4; i++ {
			a := float64(i) * math.Pi / 2
			ctr := v3(s*.20, -s*.39, s*.48)
			tip := ctr.Add(v3(math.Cos(a)*s*.30, 0, math.Sin(a)*s*.3))
			m.Rod(ctr, tip, .025, .018, 5, wood)
			m.Face(hexc(0xc8ba92), tip, tip.Add(v3(-math.Sin(a)*s*.07, 0, math.Cos(a)*s*.07)), ctr.Add(v3(-math.Sin(a)*s*.05, 0, math.Cos(a)*s*.05)))
		}
	case BLumber:
		for i := 0; i < 5; i++ {
			y := -s*.39 + float64(i)*s*.07
			m.LatheAxis(v3(-s*.3, y, .2), v3(1, 0, 0), s*.55, [][2]float64{{0, .055}, {1, .055}}, 6, wood, true)
		}
	case BBlacksmith, BSiege:
		m.Box(s*.20, s*.15, .1, s*.36, s*.32, s*.75, stone.Scale(.75), stone)
		m.Box(s*.12, -s*.37, .1, s*.37, -s*.16, .4, hexc(0x4e4c47), c.Metal)
		m.GlowDot(hexc(0xe7a15e), v3(s*.26, -s*.27, .42), .075)
		if k == BSiege {
			fwgWheel(m, -s*.3, -s*.35, .22, .18, wood)
			m.Rod(v3(-s*.3, -s*.36, .2), v3(s*.05, -s*.36, .65), .035, .022, 6, wood)
		}
	case BBarracks:
		for i := -1; i <= 1; i++ {
			x := float64(i) * s * .16
			m.Rod(v3(x, -s*.35, .12), v3(x, -s*.35, .7), .02, .012, 5, wood)
			m.Cone(x, -s*.35, .68, .14, .045, 5, c.Metal)
		}
	case BArchery:
		for i := -1; i <= 1; i++ {
			x := float64(i) * s * .20
			m.Box(x-.10, -s*.38, .26, x+.10, -s*.33, .51, wood, hexc(0xd7c598))
			m.GlowDot(c.PC, v3(x, -s*.40, .39), .035)
		}
	case BMonastery, BSpecB:
		m.Cylinder(0, -s*.32, .1, .17, s*.17, 8, stone)
		m.GlowDot(c.Glow, v3(0, -s*.32, .36), s*.07)
	}
	return true
}

func fwgHall(m *Mesh, x, y, z, w, d, h float64, style int, stone, roof, pc RGB) {
	m.SetMat(MatCut)
	m.Box(x-w/2, y-d/2, z, x+w/2, y+d/2, z+h, stone, stone.Scale(1.1))
	if style == 1 {
		m.GableY(x-w*.56, y-d*.56, x+w*.56, y+d*.56, z+h, h*.65, .04, roof, stone)
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(x+s*w*.47, y-d*.4, z), v3(x+s*w*.47, y-d*.4, z+h*1.12), .045, .022, 7, stone.Scale(1.1))
			m.Cone(x+s*w*.5, y, z+h*.9, h*.75, w*.09, 7, roof)
		}
	} else if style == 2 {
		m.GableX(x-w*.54, y-d*.54, x+w*.54, y+d*.54, z+h, h*.5, .01, roof, stone)
		m.Box(x-w*.55, y-d*.55, z+h*.9, x+w*.55, y-d*.47, z+h*1.1, hexc(0xb19353), hexc(0xc4aa69))
	} else {
		m.GableY(x-w*.54, y-d*.54, x+w*.54, y+d*.54, z+h, h*.42, .025, roof, stone)
	}
	fwgPortal(m, x, y-d*.51, z, w*.28, h*.7, stone, pc)
	for _, s := range []float64{-1, 1} {
		m.Box(x+s*w*.30-w*.055, y-d*.51-.006, z+h*.47, x+s*w*.30+w*.055, y-d*.51, z+h*.76, hexc(0x39464b), cWarmFwg())
	}
}

func cWarmFwg() RGB {
	return hexc(0xc5b98d)
}

func fwgPortal(m *Mesh, x, y, z, w, h float64, stone, trim RGB) {
	m.Box(x-w*.5, y-.025, z, x+w*.5, y+.025, z+h, stone.Scale(.72), stone)
	m.Face(hexc(0x334044), v3(x-w*.34, y-.031, z), v3(x+w*.34, y-.031, z), v3(x+w*.34, y-.031, z+h*.65), v3(x, y-.031, z+h*.88), v3(x-w*.34, y-.031, z+h*.65))
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(x+s*w*.40, y-.04, z), v3(x+s*w*.40, y-.04, z+h*.7), .025, .025, 5, trim)
		m.Rod(v3(x+s*w*.40, y-.04, z+h*.7), v3(x, y-.04, z+h*.98), .025, .02, 5, trim)
	}
}

func fwgTower(m *Mesh, x, y, z, r, h float64, style int, stone, roof, pc RGB) {
	m.SetMat(MatCut)
	if style == 2 {
		m.BevelBox(WorldFrame().At(x, y, z+h/2), r, r, h/2, .025, stone, stone.Scale(1.12))
		m.Box(x-r*1.12, y-r*1.12, z+h, x+r*1.12, y+r*1.12, z+h+.1, roof, roof.Scale(1.2))
	} else {
		m.Cylinder(x, y, z, h, r, 10, stone)
		m.Cylinder(x, y, z+h*.84, h*.1, r*1.1, 10, stone.Scale(1.1))
		if style == 1 || style == 3 {
			m.Cone(x, y, z+h, h*.42, r*1.25, 8, roof)
		} else {
			for i := 0; i < 8; i++ {
				a := float64(i) * math.Pi / 4
				xx, yy := x+math.Cos(a)*r, y+math.Sin(a)*r
				m.Box(xx-.05, yy-.05, z+h, xx+.05, yy+.05, z+h+.12, stone, stone.Scale(1.15))
			}
		}
	}
	m.Box(x-r*.25, y-r-.004, z+h*.47, x+r*.25, y-r, z+h*.69, hexc(0x35414a), hexc(0x35414a))
	m.Face(pc, v3(x-r*.22, y-r-.01, z+h*.34), v3(x+r*.22, y-r-.01, z+h*.34), v3(x+r*.22, y-r-.01, z+h*.13), v3(x, y-r-.01, z+h*.07), v3(x-r*.22, y-r-.01, z+h*.13))
}

func fwgBldTree(m *Mesh, x, y, z, h float64, bark, leaf RGB, ent bool) {
	defer m.SetMat(m.SetMat(MatBark))
	m.Lathe(x, y, z, h*.8, [][2]float64{{0, h * .14}, {.15, h * .085}, {.6, h * .065}, {1, h * .10}}, 8, bark, true)
	for i := 0; i < 6; i++ {
		a := float64(i) * math.Pi / 3
		start := v3(x, y, z+h*.5)
		tip := v3(x+math.Cos(a)*h*.3, y+math.Sin(a)*h*.3, z+h*(.68+float64(i%2)*.12))
		m.SetMat(MatBark)
		m.Rod(start, tip, h*.04, h*.017, 7, bark)
		m.SetMat(MatLeaf)
		m.Dome(tip.X, tip.Y, tip.Z, h*.27, h*.20, 8, leaf.Scale(.85+float64(i%3)*.09))
	}
	if ent {
		m.GlowDot(hexc(0xd0c29b), v3(x-h*.04, y-h*.10, z+h*.5), h*.018)
		m.GlowDot(hexc(0xd0c29b), v3(x+h*.04, y-h*.10, z+h*.5), h*.018)
	} else {
		m.Face(hexc(0xdbd3af), v3(x-h*.05, y-h*.1, z+h*.35), v3(x+h*.05, y-h*.1, z+h*.35), v3(x+h*.05, y-h*.1, z+h*.20), v3(x-h*.05, y-h*.1, z+h*.20))
	}
}

func fwgMonument(m *Mesh, c *SFBCtx, style int, stone, roof RGB) {
	s := c.S
	switch style {
	case 0:
		m.SetMat(MatStone)
		m.Face(hexc(0x92978d), v3(-s*.45, s*.45, .1), v3(s*.40, s*.45, .1), v3(s*.1, s*.12, s*1.15), v3(-s*.2, s*.1, s*.92))
		for i := 0; i < 5; i++ {
			r := s * (.43 - float64(i)*.065)
			z := .12 + float64(i)*s*.12
			m.Cylinder(0, -s*.04, z, s*.13, r, 16, stone)
			for j := 0; j < 10; j++ {
				a := float64(j) * math.Pi * 2 / 10
				x, y := math.Cos(a)*r, math.Sin(a)*r-s*.04
				m.Box(x-.04, y-.04, z+s*.12, x+.04, y+.04, z+s*.18, stone, stone.Scale(1.13))
			}
		}
		fwgTower(m, 0, 0, s*.7, s*.065, s*.65, 0, stone, roof, c.PC)
		fwgPortal(m, 0, -s*.46, .1, s*.22, s*.25, stone, c.Acc)
	case 1:
		for i := 0; i < 3; i++ {
			y := float64(i-1) * s * .23
			z := .12 + float64(i)*s*.10
			w := s * (.65 - float64(i)*.12)
			fwgHall(m, 0, y, z, w, s*.22, s*.22, 1, stone, roof, c.PC)
		}
		for _, x := range []float64{-s * .33, s * .33} {
			fwgTower(m, x, s*.2, .1, s*.075, s*.72, 1, stone, roof, c.PC)
			fwgBldTree(m, x, -s*.2, .1, s*.64, hexc(0x8b7952), hexc(0xd1bc71), false)
		}
		m.Rod(v3(-s*.30, -s*.05, .2), v3(s*.30, -s*.05, .2), s*.035, s*.035, 6, stone)
	case 2:
		m.SetMat(MatStone)
		for i := -2; i <= 2; i++ {
			x := float64(i) * s * .17
			h := s * (1.05 - math.Abs(float64(i))*.13)
			m.Face(stone.Scale(.7+float64(i+2)*.06), v3(x-s*.18, s*.38, .1), v3(x+s*.18, s*.38, .1), v3(x+s*.1, -s*.02, h), v3(x-s*.04, -s*.16, h*.84))
			m.Face(stone.Scale(.65), v3(x-s*.18, s*.38, .1), v3(x-s*.04, -s*.16, h*.84), v3(x-s*.17, -s*.35, .1))
		}
		fwgPortal(m, 0, -s*.40, .1, s*.48, s*.56, stone, c.Acc)
		for _, x := range []float64{-s * .33, s * .33} {
			m.Box(x-s*.075, -s*.42, .1, x+s*.075, -s*.24, s*.45, stone, stone.Scale(1.1))
			m.Box(x-s*.09, -s*.43, s*.43, x+s*.09, -s*.22, s*.63, stone, stone.Scale(1.1))
			m.Cone(x, -s*.33, s*.63, s*.12, s*.09, 6, c.Acc)
			m.Rod(v3(x+s*.05, -s*.45, .2), v3(x+s*.05, -s*.45, s*.60), .03, .025, 6, c.Acc)
		}
	case 3:
		for i := 0; i < 3; i++ {
			m.Cylinder(0, 0, .1+float64(i)*s*.09, s*.1, s*(.44-float64(i)*.055), 14, stone.Scale(.75+float64(i)*.08))
		}
		fwgTower(m, 0, 0, s*.35, s*.20, s*.85, 3, stone, roof, c.PC)
		for i := 0; i < 7; i++ {
			a := float64(i) * math.Pi * 2 / 7
			x, y := math.Cos(a)*s*.34, math.Sin(a)*s*.34
			m.Cylinder(x, y, .1, s*.32, s*.04, 6, stone)
			m.GlowDot(c.Glow, v3(x, y, s*.43), s*.015)
		}
	}
}

func fwgWheel(m *Mesh, x, y, z, r float64, c RGB) {
	m.LatheAxis(v3(x, y-.035, z), v3(0, 1, 0), .07, [][2]float64{{0, r}, {1, r}}, 8, c, true)
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		m.Rod(v3(x, y-.04, z), v3(x+math.Cos(a)*r, y-.04, z+math.Sin(a)*r), .015, .015, 4, c.Scale(1.35))
	}
}

func (c *SFCtx) Team(t float64) RGB {
	return c.Main.Mix(c.PC, t)
}

func secShift(sec [][2]float64, dy float64) [][2]float64 {
	out := make([][2]float64, len(sec))
	for i, q := range sec {
		out[i] = [2]float64{q[0] + dy, q[1]}
	}
	return out
}

type HumOpt struct {
	Body, Armor, Helm, Skin RGB
	H                       HelmK
	Gun                     GunK
	GunCol                  RGB
	Blade                   RGB
	Bulk                    float64
	Pads                    float64
	Pack                    bool
	Cape                    RGB
	Skirt                   RGB
	Visor                   RGB
	Thin                    bool
	Dual                    bool
	Tall                    float64
	Hunch                   float64
	Horns                   bool
	Tail                    bool
	Legs                    RGB
	Detail                  bool
	Plain                   bool
}

func sfShotCol(c *SFCtx) RGB {
	if c.U != nil && c.U.U != nil {
		return c.U.U.ProjCol.Mix(hexc(0xffffff), 0.3)
	}
	return hexc(0xffd080)
}

func pltrRunes(b *flgBB, f Frame, l, z float64, n int) {
	m, st := b.m, b.st
	m.SetMat(MatMetal)
	m.Groove(f.P(-l/2, 0.006, z), f.P(l/2, 0.006, z), f.Y, 0.012, st.Gold.Scale(0.9))
	for i := 0; i < n; i++ {
		u := -l/2 + l*(float64(i)+0.5)/float64(n)
		m.Face(st.Gold, f.P(u-0.018, 0.008, z), f.P(u, 0.008, z-0.022), f.P(u+0.018, 0.008, z), f.P(u, 0.008, z+0.022))
	}
}

func pltrDwarfPortal(b *flgBB, cx, y, z, w, h float64) float64 {
	m, st := b.m, b.st
	f := Frame{v3(cx, y, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	a := w / 2
	prof := [][2]float64{{-a, 0}, {a, 0}, {a * 0.86, h * 0.78}, {a * 0.62, h * 0.78}, {a * 0.62, h * 0.88}, {a * 0.34, h * 0.88}, {a * 0.34, h}, {-a * 0.34, h}, {-a * 0.34, h * 0.88}, {-a * 0.62, h * 0.88}, {-a * 0.62, h * 0.78}, {-a * 0.86, h * 0.78}}
	m.SetMat(st.WallM)
	m.Extrude(f, prof, -0.16, 0.035, 0.008, st.Wall, st.Wall2)
	m.SetMat(MatCut)
	for _, q := range [][3]float64{{0.86, 0.78, 0.62}, {0.62, 0.88, 0.34}} {
		m.Extrude(f, [][2]float64{{-a * q[0], h*q[1] - 0.025}, {a * q[0], h*q[1] - 0.025}, {a * q[0], h * q[1]}, {-a * q[0], h * q[1]}}, 0.03, 0.05, 0.004, st.Trim, st.Wall2)
	}
	m.Extrude(f, [][2]float64{{-a * 0.38, h - 0.02}, {a * 0.38, h - 0.02}, {a * 0.38, h + 0.015}, {-a * 0.38, h + 0.015}}, -0.17, 0.05, 0.005, st.Trim, st.Wall2)
	m.SetMat(MatFlat)
	ch := h * 0.11
	for i, zz := 0, ch; zz < h*0.76; i, zz = i+1, zz+ch {
		k := a * (1 - 0.14*zz/(h*0.78))
		m.Face(st.Wall.Scale(0.62), f.P(-k, 0.037, zz-0.004), f.P(k, 0.037, zz-0.004), f.P(k, 0.037, zz+0.004), f.P(-k, 0.037, zz+0.004))
		for u := -k + ternF(i%2 == 0, 0.09, 0.17); u < k-0.05; u += 0.16 {
			m.Face(st.Wall.Scale(0.62), f.P(u-0.004, 0.037, zz-ch+0.004), f.P(u+0.004, 0.037, zz-ch+0.004), f.P(u+0.004, 0.037, zz-0.004), f.P(u-0.004, 0.037, zz-0.004))
		}
	}
	dw, dh := w*0.36, h*0.58
	for i, k := range []float64{1.5, 1.28, 1.1} {
		m.SetMat(MatCut)
		m.Extrude(f, flgOpenProf(2, dw*k, dh*(1+(k-1)*0.5)), 0.035+0.012*float64(i), 0.05+0.012*float64(i), 0.003, ternRGB(i == 1, st.Gold.Scale(0.8), st.Trim), st.Wall2)
	}
	m.SetMat(MatFlat)
	m.Extrude(f, flgOpenProf(2, dw, dh), -0.06, 0.04, 0, st.Dark, st.Dark)
	m.SetMat(MatMetal)
	m.Extrude(f, flgOpenProf(2, dw*0.94, dh*0.97), 0.0, 0.03, 0.004, hexc(0x6a5a3a), st.Gold.Scale(0.7))
	m.Groove(f.P(0, 0.031, 0.01), f.P(0, 0.031, dh*0.92), f.Y, 0.01, st.Dark)
	for _, zz := range []float64{dh * 0.22, dh * 0.5, dh * 0.74} {
		m.Groove(f.P(-dw*0.44, 0.032, zz), f.P(dw*0.44, 0.032, zz), f.Y, 0.012, st.Gold)
	}
	for _, s := range []float64{-1, 1} {
		m.Stud(f.P(s*dw*0.12, 0.032, dh*0.45), f.Y, 0.012, 0.01, st.Gold)
	}
	for _, s := range []float64{-1, 1} {
		x := s * a * 0.62
		p := f.P(x, 0.06, 0)
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(p.X, p.Y, 0), flgRect(-0.05, -0.04, 0.05, 0.04), z, z+h*0.08, 0.008, st.Trim, st.Trim)
		b.loftPlan(b.shift(flgOctRect(-0.042, -0.034, 0.042, 0.034, 0.01), p.X, p.Y), b.shift(flgOctRect(-0.032, -0.026, 0.032, 0.026, 0.008), p.X, p.Y), z+h*0.08, z+h*0.7, st.Wall2, st.Wall2)
		m.ExtrudeZ(b.W.At(p.X, p.Y, 0), flgRect(-0.055, -0.045, 0.055, 0.045), z+h*0.7, z+h*0.75, 0.008, st.Trim, st.Gold)
		m.SetMat(MatMetal)
		for _, zz := range []float64{0.25, 0.45} {
			m.ExtrudeZ(b.W.At(p.X, p.Y, 0), flgRect(-0.04, -0.032, 0.04, 0.032), z+h*zz, z+h*zz+0.018, 0.003, st.Gold.Scale(0.85), st.Gold)
		}
	}
	m.SetMat(MatCut)
	m.Extrude(f, [][2]float64{{-a * 0.45, dh + 0.04}, {a * 0.45, dh + 0.04}, {a * 0.38, dh + 0.12}, {-a * 0.38, dh + 0.12}}, 0.035, 0.055, 0.004, st.Trim, st.Wall2)
	pltrRunes(b, f.At(0, 0.055, 0), a*0.7, dh+0.08, 5)
	pltrRunes(b, f.At(0, 0.037, 0), a*1.6, h*0.72, 9)
	return dh
}

func pltrDwarfRoofTerrace(b *flgBB, x0, y0, x1, y1, z float64) {
	m, st := b.m, b.st
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W, flgOctRect(x0, y0, x1, y1, 0.05), z, z+0.025, 0.006, st.Trim, st.Roof2)
	b.MerlonRect(x0+0.03, y0+0.03, x1-0.03, y1-0.03, z+0.025, 0.045, 0.08)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	hx, hy := (x1-x0)/2-0.1, (y1-y0)/2-0.1
	m.SetMat(st.RoofM)
	for i := 0; i < 3; i++ {
		k := 1 - 0.28*float64(i)
		zz := z + 0.025 + 0.05*float64(i)
		m.ExtrudeZ(b.W, flgOctRect(cx-hx*k, cy-hy*k, cx+hx*k, cy+hy*k, 0.04*k), zz, zz+0.05, 0.008, st.Roof.Scale(0.95+0.04*float64(i)), st.Roof)
	}
	m.SetMat(MatMetal)
	m.Rod(v3(cx, cy, z+0.175), v3(cx, cy, z+0.26), 0.014, 0.003, 4, st.Gold)
}

func pltrForgeStack(b *flgBB, cx, cy, z, r, h float64) {
	m, st := b.m, b.st
	m.SetMat(st.WallM)
	secs := []float64{1, 0.78, 0.58, 0.4}
	for i := 0; i < 3; i++ {
		z0, z1 := z+h*float64(i)/3, z+h*float64(i+1)/3
		r0, r1 := r*secs[i], r*secs[i+1]
		b.loftPlan(b.shift(flgOctRect(-r0, -r0, r0, r0, r0*0.3), cx, cy), b.shift(flgOctRect(-r1*1.04, -r1*1.04, r1*1.04, r1*1.04, r1*0.3), cx, cy), z0, z1-0.02, st.Wall.Scale(0.95+0.04*float64(i)), st.Wall2)
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgOctRect(-r1*1.12, -r1*1.12, r1*1.12, r1*1.12, r1*0.32), z1-0.03, z1, 0.006, st.Trim, st.Wall2)
		m.SetMat(MatMetal)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgOctRect(-r1*1.16, -r1*1.16, r1*1.16, r1*1.16, r1*0.32), z1-0.045, z1-0.03, 0.002, st.Gold.Scale(0.8), st.Gold)
		m.SetMat(st.WallM)
		b.towerCourses(cx, cy, z0, z1-0.04, r0*1.1, r1*1.1, 8)
	}
	top := z + h
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgOctRect(-r*0.48, -r*0.48, r*0.48, r*0.48, r*0.14), top, top+0.04, 0.006, st.Trim, st.Dark)
	m.Glow(hexc(0xff7a28), v3(cx-r*0.3, cy-r*0.3, top+0.042), v3(cx+r*0.3, cy-r*0.3, top+0.042), v3(cx+r*0.3, cy+r*0.3, top+0.042), v3(cx-r*0.3, cy+r*0.3, top+0.042))
	m.GlowDot(hexc(0xffa040), v3(cx, cy, top+0.07), r*0.25)
	f := Frame{v3(cx, cy+r*0.98, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.SetMat(MatCut)
	m.Extrude(f, flgOpenProf(2, r*0.9, h*0.26), -0.02, 0.03, 0.004, st.Trim, st.Wall2)
	m.SetMat(MatFlat)
	m.Extrude(f, flgOpenProf(2, r*0.66, h*0.2), -0.04, 0.032, 0, hexc(0x2a1a10), hexc(0x2a1a10))
	m.Glow(hexc(0xff8a30), f.P(-r*0.28, 0.034, 0.01), f.P(r*0.28, 0.034, 0.01), f.P(r*0.28, 0.034, h*0.12), f.P(-r*0.28, 0.034, h*0.12))
}

func pltrAnvil(b *flgBB, x, y, z float64, yaw float64) {
	m := b.m
	m.SetMat(MatPlank)
	m.Lathe(x, y, z, 0.08, [][2]float64{{0, 0.05}, {0.5, 0.044}, {1, 0.046}}, 8, b.st.Wood, true)
	m.SetMat(MatMetal)
	m.Extrude(WorldFrame().At(x, y, z+0.08).Yaw(yaw), [][2]float64{{-0.05, 0}, {0.04, 0}, {0.05, 0.035}, {0.1, 0.055}, {0.04, 0.065}, {-0.07, 0.065}, {-0.06, 0.04}}, -0.025, 0.025, 0.004, hexc(0x3a3c3e), hexc(0x55585a))
}

func pltrBellows(b *flgBB, p, dir V3) {
	m := b.m
	side := v3(-dir.Y, dir.X, 0)
	f := Frame{p, dir, side, v3(0, 0, 1)}
	m.SetMat(MatPlank)
	m.Extrude(Frame{f.O.Add(v3(0, 0, 0.08)), f.X, f.Z, f.Y}, [][2]float64{{-0.1, -0.06}, {0.06, -0.03}, {0.06, 0.03}, {-0.1, 0.06}}, -0.008, 0.008, 0.002, b.st.Wood, b.st.Wood.Scale(1.1))
	m.SetMat(MatSkin)
	m.LoftF(f.At(-0.1, 0, 0.06), []float64{0, 0.04, 0.08, 0.12, 0.16}, [][][2]float64{secOctC(0.12, 0.04, 0.01), secOctC(0.1, 0.03, 0.01), secOctC(0.11, 0.035, 0.01), secOctC(0.07, 0.025, 0.008), secOctC(0.03, 0.02, 0.005)}, hexc(0x5a3a26), true)
	m.SetMat(MatPlank)
	m.Rod(f.P(-0.1, 0, 0.09), f.P(-0.2, 0, 0.13), 0.008, 0.008, 4, b.st.Wood)
}

func pltrGantry(b *flgBB, x0, y0, x1, y1, z, h float64) {
	m, st := b.m, b.st
	m.SetMat(MatPlank)
	for _, x := range []float64{x0, x1} {
		flgBeam(m, v3(x, y0, z), v3(x, (y0+y1)/2, z+h), 0.035, st.Wood)
		flgBeam(m, v3(x, y1, z), v3(x, (y0+y1)/2, z+h), 0.035, st.Wood)
		flgBeam(m, v3(x, y0+(y1-y0)*0.2, z+h*0.4), v3(x, y1-(y1-y0)*0.2, z+h*0.4), 0.025, st.Wood.Scale(0.9))
	}
	flgBeam(m, v3(x0-0.03, (y0+y1)/2, z+h), v3(x1+0.03, (y0+y1)/2, z+h), 0.04, st.Wood.Scale(1.05))
	px := x0 + (x1-x0)*0.62
	m.SetMat(MatMetal)
	m.LatheAxis(v3(px, (y0+y1)/2-0.02, z+h-0.05), v3(0, 1, 0), 0.04, [][2]float64{{0, 0.035}, {1, 0.035}}, 10, hexc(0x4a4c4e), true)
	m.SetMat(MatFlat)
	m.Rod(v3(px, (y0+y1)/2, z+h-0.08), v3(px, (y0+y1)/2, z+h*0.38), 0.004, 0.004, 3, hexc(0xb6a47c))
	m.SetMat(MatMetal)
	m.BevelBox(WorldFrame().At(px, (y0+y1)/2, z+h*0.32).Yaw(0.3), 0.08, 0.02, 0.06, 0.006, hexc(0x5c6064), hexc(0x70757a))
}

func pltrDwarfBarracks(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	x0, y0, x1, y1 := S*0.12, S*0.12, S*0.78, S*0.5
	zp := b.Plinth(x0-0.04, y0-0.04, x1+0.04, y1+0.04, z, 0.06)
	h := S * (0.22 + 0.015*b.A)
	b.Block(x0, y0, x1, y1, zp, zp+h)
	pltrDwarfRoofTerrace(b, x0+0.04, y0+0.04, x1-0.04, y1-0.04, zp+h)
	b.WinRow(x0, y0, x1, y1, 1, zp+S*0.07, S*0.05, S*0.1, 2, b.A >= 1)
	cx := (x0 + x1) / 2
	ph := S * (0.42 + 0.03*b.A)
	pltrDwarfPortal(b, cx, y1+0.02, zp, S*0.4, ph)
	for _, s := range []float64{-1, 1} {
		b.Brazier(cx+s*S*0.25, y1+0.16, zp, 0.06)
	}
	b.Steps(cx, y1+0.05, S*0.18, z, zp, 3, 1)
	for _, s := range []float64{-1, 1} {
		x := cx + s*S*0.33
		if b.A >= 1 {
			pltrGuardStatue(b, v3(x, y1+0.12, zp), S*(0.3+0.02*b.A))
		} else {
			m.SetMat(MatCut)
			m.ExtrudeZ(b.W.At(x, y1+0.1, 0), flgOctRect(-0.05, -0.05, 0.05, 0.05, 0.015), zp, zp+S*0.22, 0.008, st.Trim, st.Gold)
			flgAxe(m, v3(x, y1+0.17, zp+0.06), v3(0, 0, 1), 0.3, 0.1, 0.5, 1, flgSteel, st.Wood, st.Gold)
		}
	}
	b.WallBanner(b.faceFrame(x0, y0, x1, y1, 0, 0.1, zp+h*0.95), S*0.06, h*0.6)
	b.WallBanner(b.faceFrame(x0, y0, x1, y1, 0, 0.9, zp+h*0.95), S*0.06, h*0.6)
	m.SetMat(MatGround)
	m.ExtrudeZ(b.W, flgRect(S*0.08, S*0.66, S*0.92, S*0.93), z, z+0.008, 0.002, hexc(0x8a8070), hexc(0x9a907e))
	rack := v3(S*0.12, S*0.74, z)
	m.SetMat(MatCut)
	for _, dx := range []float64{0, 0.3} {
		m.ExtrudeZ(b.W.At(rack.X+dx, rack.Y, 0), flgRect(-0.025, -0.025, 0.025, 0.025), z, z+0.2, 0.004, st.Trim, st.Wall2)
	}
	m.SetMat(MatPlank)
	m.Rod(rack.Add(v3(0, 0, 0.17)), rack.Add(v3(0.3, 0, 0.17)), 0.012, 0.012, 4, st.Wood)
	for i := 0; i < 4; i++ {
		flgAxe(m, v3(rack.X+0.05+float64(i)*0.067, rack.Y+0.02, z+0.12), v3(0, 0.15, 1).Norm(), 0.28, 0.1, 0.45, i%2, flgSteel, st.Wood, st.Gold)
	}
	for i, x := range []float64{S * 0.56, S * 0.68} {
		f := Frame{v3(x, S*0.72, z+0.13), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}.Pitch(-0.2)
		ff := flgShield(m, f, flgOutline(4, 0.12, 0.2), 0.012, ternRGB(i == 0, st.Cloth, st.Wall2), st.Gold, MatPaint)
		flgEmblem(m, ff, st.Emb, 0.08, st.Gold.Mix(hexc(0xffffff), 0.4))
	}
	for _, q := range [][2]float64{{0.4, 0.86}, {0.82, 0.84}} {
		p := v3(S*q[0], S*q[1], z)
		m.SetMat(MatPlank)
		m.Rod(p, p.Add(v3(0, 0, 0.26)), 0.012, 0.012, 4, st.Wood)
		m.Rod(p.Add(v3(0, -0.09, 0.2)), p.Add(v3(0, 0.09, 0.2)), 0.01, 0.01, 4, st.Wood)
		m.SetMat(MatMetal)
		m.LoftF(b.W.At(p.X, p.Y, p.Z+0.11).Pitch(math.Pi/2), []float64{0, 0.06, 0.12}, [][][2]float64{secOctC(0.09, 0.08, 0.02), secOctC(0.1, 0.09, 0.025), secOctC(0.07, 0.06, 0.02)}, hexc(0x6a6e72), true)
		m.Lathe(p.X, p.Y, p.Z+0.23, 0.05, [][2]float64{{0, 0.035}, {0.6, 0.032}, {1, 0.01}}, 6, hexc(0x7a7e82), true)
	}
	if b.A >= 1 {
		b.Banner(S*0.9, S*0.6, z, S*0.38)
	}
	if b.A >= 2 {
		top := b.Tower(S*0.88, S*0.22, z, S*0.07, S*0.44, 0)
		m.SetMat(MatMetal)
		m.Rod(v3(S*0.88, S*0.22, top), v3(S*0.88, S*0.22, top+0.12), 0.01, 0.003, 4, st.Gold)
	}
	if b.A >= 3 {
		b.Crates(S*0.86, S*0.74, z, 0.07)
	}
}

func pltrDwarfArchery(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	x0, y0, x1, y1 := S*0.1, S*0.12, S*0.72, S*0.36
	zp := b.Plinth(x0-0.03, y0-0.03, x1+0.03, y1+0.03, z, 0.05)
	h := S * (0.2 + 0.015*b.A)
	b.Block(x0, y0, x1, y0+0.08, zp, zp+h)
	n := 4
	for i := 0; i <= n; i++ {
		x := x0 + (x1-x0)*float64(i)/float64(n)
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(x, y1, 0), flgRect(-0.045, -0.04, 0.045, 0.04), zp, zp+0.04, 0.006, st.Trim, st.Trim)
		b.loftPlan(b.shift(flgOctRect(-0.04, -0.035, 0.04, 0.035, 0.01), x, y1), b.shift(flgOctRect(-0.032, -0.028, 0.032, 0.028, 0.008), x, y1), zp+0.04, zp+h*0.8, st.Wall2, st.Wall2)
	}
	m.SetMat(st.WallM)
	f := Frame{v3((x0+x1)/2, y1, zp), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	L := (x1 - x0) / 2
	var prof [][2]float64
	prof = append(prof, [2]float64{-L - 0.05, h * 0.62}, [2]float64{L + 0.05, h * 0.62}, [2]float64{L + 0.05, h}, [2]float64{-L - 0.05, h})
	m.Extrude(f, prof, -0.05, 0.05, 0.006, st.Wall, st.Wall2)
	m.SetMat(MatCut)
	for i := 0; i < n; i++ {
		u := -L + (2*L)*(float64(i)+0.5)/float64(n)
		bw := (2 * L) / float64(n) * 0.5
		m.Extrude(f, [][2]float64{{u - bw, h * 0.62}, {u - bw*0.6, h * 0.62}, {u - bw*0.3, h * 0.55}, {u + bw*0.3, h * 0.55}, {u + bw*0.6, h * 0.62}, {u + bw, h * 0.62}, {u + bw, h * 0.64}, {u - bw, h * 0.64}}, 0.0, 0.055, 0.003, st.Trim, st.Wall2)
	}
	pltrRunes(b, f.At(0, 0.05, 0), 2*L, h*0.8, 7)
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W, flgRect(x0-0.05, y0-0.02, x1+0.05, y1+0.06), zp+h, zp+h+0.03, 0.006, st.Trim, st.Roof2)
	b.MerlonRect(x0-0.03, y0, x1+0.03, y1+0.04, zp+h+0.03, 0.04, 0.08)
	m.SetMat(MatPlank)
	for i := 0; i < 3; i++ {
		x := x0 + 0.15 + float64(i)*0.22
		m.Lathe(x, y0+0.14, zp, 0.12, [][2]float64{{0, 0.035}, {1, 0.04}}, 8, st.Wood, true)
		for j := 0; j < 3; j++ {
			a := float64(j) * 2.1
			flgArrow(m, v3(x+math.Cos(a)*0.015, y0+0.14+math.Sin(a)*0.015, zp+0.06), v3(x+math.Cos(a)*0.025, y0+0.14+math.Sin(a)*0.025, zp+0.22), hexc(0xe0e0e0))
		}
	}
	tx, ty := S*0.84, S*0.24
	top := b.Tower(tx, ty, z, S*0.08, S*(0.42+0.04*b.A), -1)
	b.towerCrown(tx, ty, top, S*0.08)
	b.Spire(tx, ty, top, S*0.07, S*0.18, 4)
	b.Door(Frame{v3(tx, ty+S*0.08, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, S*0.06, S*0.12)
	m.SetMat(MatGround)
	m.ExtrudeZ(b.W, flgRect(S*0.12, S*0.44, S*0.72, S*0.92), z, z+0.006, 0.002, hexc(0x8a8070), hexc(0x9a907e))
	for i := 0; i < 3; i++ {
		x := S * (0.2 + 0.2*float64(i))
		p := v3(x, S*0.86, z)
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(p.X, p.Y+0.04, 0), flgRect(-0.1, -0.03, 0.1, 0.03), z, z+0.06, 0.006, st.Trim, st.Wall2)
		fr := Frame{p.Add(v3(0, 0.0, 0.18)), v3(1, 0, 0), v3(0, -1, 0), v3(0, 0, 1)}
		m.SetMat(MatPlank)
		m.Extrude(fr, flgPoly(0.09, 8, math.Pi/8), -0.03, 0.02, 0.006, st.Wood, st.Wood.Scale(1.15))
		m.SetMat(MatCloth)
		m.Extrude(fr, flgPoly(0.06, 8, math.Pi/8), 0.02, 0.023, 0.001, hexc(0xe8e0d0), hexc(0xe8e0d0))
		m.Extrude(fr, flgPoly(0.04, 8, math.Pi/8), 0.023, 0.026, 0.001, st.Cloth, st.Cloth)
		m.Extrude(fr, flgPoly(0.017, 6, 0), 0.026, 0.029, 0.001, st.Gold, st.Gold)
		m.SetMat(MatPlank)
		m.Rod(p.Add(v3(0, 0.03, 0.06)), p.Add(v3(0, 0.03, 0.12)), 0.015, 0.015, 4, st.Wood)
		flgAxe(m, fr.P(0.03, 0.03, 0.02), v3(0, 1, 0.3).Norm(), 0.14, 0.03, 0.3, 0, flgSteel, st.Wood, st.Gold)
	}
	if b.A >= 1 {
		b.Banner(S*0.9, S*0.56, z, S*0.36)
	}
	if b.A >= 2 {
		for _, x := range []float64{x0 + 0.05, x1 - 0.05} {
			b.Brazier(x, y1+0.14, zp, 0.05)
		}
	}
	if b.A >= 3 {
		b.Crates(S*0.82, S*0.7, z, 0.07)
	}
}

func pltrDwarfWorkshop(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	x0, y0, x1, y1 := S*0.1, S*0.1, S*0.7, S*0.52
	zp := b.Plinth(x0-0.04, y0-0.04, x1+0.04, y1+0.04, z, 0.05)
	h := S * (0.2 + 0.015*b.A)
	b.Block(x0, y0, x1, y1, zp, zp+h)
	ym := (y0 + y1) / 2
	b.Gable(x0, y0, x1, ym, zp+h, S*0.11, 0.03, true)
	b.Gable(x0, ym, x1, y1, zp+h, S*0.11, 0.03, true)
	m.SetMat(MatMetal)
	m.Rod(v3(x0, ym, zp+h+0.02), v3(x1, ym, zp+h+0.02), 0.018, 0.018, 5, hexc(0x4a4c4e))
	for i, x := range []float64{x0 + 0.12, x0 + 0.36} {
		if i == 1 && b.A < 1 {
			continue
		}
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(x, y0+0.1, 0), flgOctRect(-0.06, -0.06, 0.06, 0.06, 0.02), zp+h, zp+h+S*0.24, 0.01, st.Trim, st.Wall2)
		m.ExtrudeZ(b.W.At(x, y0+0.1, 0), flgOctRect(-0.075, -0.075, 0.075, 0.075, 0.02), zp+h+S*0.24-0.03, zp+h+S*0.24, 0.008, st.Wall2, st.Dark)
		m.GlowDot(hexc(0xff8a30), v3(x, y0+0.1, zp+h+S*0.24+0.01), 0.035)
	}
	for _, t := range []float64{0.28, 0.72} {
		fr := b.faceFrame(x0, y0, x1, y1, 0, t, zp)
		m.SetMat(MatCut)
		m.Extrude(fr, flgOpenProf(2, S*0.2, h*0.8), -0.004, 0.02, 0.004, st.Trim, st.Wall2)
		m.SetMat(MatFlat)
		m.Extrude(fr, flgOpenProf(2, S*0.16, h*0.72), -0.05, 0.022, 0, hexc(0x241a14), hexc(0x241a14))
		m.Glow(st.Glow.Scale(0.6), fr.P(-S*0.06, 0.023, 0.01), fr.P(S*0.06, 0.023, 0.01), fr.P(S*0.06, 0.023, h*0.3), fr.P(-S*0.06, 0.023, h*0.3))
		pltrRunes(b, fr.At(0, 0.02, 0), S*0.22, h*0.86, 3)
	}
	b.WinRow(x0, y0, x1, y1, 1, zp+S*0.08, S*0.04, S*0.08, 3, true)
	gx0, gx1 := S*0.74, S*0.94
	pltrGantry(b, gx0, S*0.52, gx1, S*0.86, z, S*0.42)
	m.SetMat(MatMetal)
	for _, s := range []float64{-0.07, 0.07} {
		m.Rod(v3(S*0.35+s, y1+0.04, z+0.008), v3(S*0.35+s, S*0.95, z+0.008), 0.008, 0.008, 4, hexc(0x55585a))
	}
	m.SetMat(MatPlank)
	for i := 0; i < 7; i++ {
		m.BevelBox(b.W.At(S*0.35, y1+0.07+float64(i)*0.06, z+0.004), 0.11, 0.015, 0.006, 0.002, st.Wood, st.Wood)
	}
	wf := b.W.At(S*0.35, S*0.76, z)
	m.SetMat(MatPlank)
	m.BevelBox(wf.At(0, 0, 0.14), 0.16, 0.28, 0.03, 0.008, st.Wood, st.Wood.Scale(1.1))
	m.SetMat(MatMetal)
	for _, s := range []float64{-1} {
		m.Extrude(Frame{wf.P(s*0.16, 0, 0.17), v3(0, 1, 0), v3(-1, 0, 0).Mul(s), v3(0, 0, 1)}, [][2]float64{{-0.28, 0}, {0.28, 0}, {0.22, 0.12}, {-0.22, 0.12}}, -0.01, 0.01, 0.003, hexc(0x5c6064), hexc(0x6c7074))
		for i := 0; i < 4; i++ {
			m.Stud(wf.P(s*0.172, -0.2+float64(i)*0.13, 0.23), v3(s, 0, 0), 0.01, 0.008, st.Gold)
		}
	}
	m.Wheel(Frame{v3(0, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, wf.P(0.18, -0.16, 0.11), 0.11, 0.035, 10, st.Wood, st.Gold)
	for i := 0; i < 3; i++ {
		m.Wheel(Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 0, 1), v3(0, -1, 0)}, v3(S*0.14, S*0.78, z+0.02+float64(i)*0.04), 0.1, 0.035, 10, st.Wood.Scale(0.9+0.05*float64(i)), st.Gold)
	}
	b.Crates(S*0.14, S*0.6, z, 0.07)
	if b.A >= 1 {
		b.Banner(S*0.92, S*0.42, z, S*0.36)
	}
	if b.A >= 3 {
		for _, x := range []float64{x0 + 0.08, x1 - 0.08} {
			b.Brazier(x, y1+0.12, zp, 0.05)
		}
	}
}

func pltrDwarfSmithy(b *flgBB, tech bool) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	x0, y0, x1, y1 := S*0.1, S*0.1, S*0.5, S*0.46
	zp := b.Plinth(x0-0.03, y0-0.03, x1+0.03, y1+0.03, z, 0.05)
	h := S * (0.2 + 0.015*b.A)
	b.Block(x0, y0, x1, y1, zp, zp+h)
	pltrDwarfRoofTerrace(b, x0+0.03, y0+0.03, x1-0.03, y1-0.03, zp+h)
	b.Door(b.faceFrame(x0, y0, x1, y1, 0, 0.5, zp), S*0.1, S*0.15)
	b.WinRow(x0, y0, x1, y1, 1, zp+S*0.07, S*0.04, S*0.08, 2, true)
	fh := S * (0.42 + 0.04*b.A)
	fr := S * 0.2
	fx, fy := S*0.72, S*0.26
	if tech {
		fh *= 1.15
	}
	pltrForgeStack(b, fx, fy, z, fr, fh)
	if tech {
		pltrForgeStack(b, S*0.24, S*0.2, zp+h, S*0.07, S*0.3)
	}
	px0, py0, px1, py1 := S*0.18, S*0.56, S*0.62, S*0.86
	for _, q := range [][2]float64{{px0, py0}, {px1, py0}, {px0, py1}, {px1, py1}} {
		b.Column(q[0], q[1], z, z+S*0.2, 0.018)
	}
	m.SetMat(st.RoofM)
	m.ExtrudeZ(b.W, flgOctRect(px0-0.05, py0-0.05, px1+0.05, py1+0.05, 0.04), z+S*0.2, z+S*0.2+0.03, 0.006, st.Roof2, st.Roof)
	m.ExtrudeZ(b.W, flgOctRect(px0, py0, px1, py1, 0.03), z+S*0.2+0.03, z+S*0.2+0.07, 0.008, st.Roof, st.Roof.Scale(1.05))
	pltrRunes(b, Frame{v3((px0+px1)/2, py1+0.05, z+S*0.2), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, px1-px0, 0.015, 6)
	pltrAnvil(b, S*0.32, S*0.72, z, 0.3)
	pltrAnvil(b, S*0.5, S*0.7, z, -0.4)
	pltrBellows(b, v3(fx-fr-0.02, fy+fr*0.6, z), v3(1, 0, 0))
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W, flgRect(fx-0.08, fy+fr+0.02, fx+0.08, fy+fr+0.14), z, z+0.06, 0.008, st.Trim, st.Dark)
	m.Glow(hexc(0xff7a20), v3(fx-0.06, fy+fr+0.04, z+0.062), v3(fx+0.06, fy+fr+0.04, z+0.062), v3(fx+0.06, fy+fr+0.12, z+0.062), v3(fx-0.06, fy+fr+0.12, z+0.062))
	m.SetMat(MatMetal)
	m.ExtrudeZ(b.W, flgRect(fx-0.02, fy+fr+0.14, fx+0.02, S*0.84), z, z+0.03, 0.004, hexc(0x3a3836), hexc(0x3a3836))
	m.Glow(hexc(0xffa040), v3(fx-0.012, fy+fr+0.15, z+0.031), v3(fx+0.012, fy+fr+0.15, z+0.031), v3(fx+0.012, S*0.83, z+0.031), v3(fx-0.012, S*0.83, z+0.031))
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W, flgRect(fx-0.1, S*0.84, fx+0.1, S*0.94), z, z+0.08, 0.008, st.Trim, st.Wall2)
	m.SetMat(MatFlat)
	m.Face(hexc(0x3a5a6a), v3(fx-0.08, S*0.855, z+0.082), v3(fx+0.08, S*0.855, z+0.082), v3(fx+0.08, S*0.925, z+0.082), v3(fx-0.08, S*0.925, z+0.082))
	flgAxe(m, v3(S*0.88, S*0.6, z+0.02), v3(0, 0.1, 1).Norm(), 0.3, 0.02, 0.5, 1, flgSteel, st.Wood, st.Gold)
	flgAxe(m, v3(S*0.92, S*0.68, z+0.02), v3(0, 0.1, 1).Norm(), 0.28, 0.02, 0.45, 2, flgSteel, st.Wood, st.Gold)
	if b.A >= 1 {
		b.Crates(S*0.12, S*0.62, z, 0.07)
	}
	if b.A >= 2 {
		b.Banner(S*0.92, S*0.86, z, S*0.34)
	}
	if b.A >= 3 || tech {
		for _, x := range []float64{S * 0.1, S * 0.66} {
			b.Brazier(x, S*0.92, z, 0.06)
		}
	}
}

func pltrDwarfHouse(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	rock := hexc(0x6a6864)
	m.SetMat(MatRock)
	m.LoftF(b.W.At(S*0.5, S*0.22, z).Pitch(math.Pi/2), []float64{0, S * 0.25, S * 0.44, S * 0.56}, [][][2]float64{flgIrr(S*0.24, S*0.46, 9, 1, 0.16), flgIrr(S*0.2, S*0.4, 9, 2, 0.2), flgIrr(S*0.12, S*0.22, 9, 3, 0.22), flgIrr(S*0.04, S*0.07, 9, 4, 0.2)}, rock, true)
	b.crags(S*0.5, S*0.22, z, S*0.42, S*0.2, S*0.5, 6+int(b.A), rock)
	x0, y0, x1, y1 := S*0.2, S*0.36, S*0.8, S*0.8
	zp := b.Plinth(x0-0.03, y0-0.03, x1+0.03, y1+0.03, z, 0.05)
	h := S * (0.22 + 0.02*b.A)
	b.Block(x0, y0, x1, y1, zp, zp+h)
	b.HipRoof(x0-0.02, y0-0.02, x1+0.02, y1+0.02, zp+h, S*0.07, 0.04)
	m.SetMat(MatMetal)
	m.ExtrudeZ(b.W, flgOctRect(x0+0.1, y0+0.1, x1-0.1, y1-0.1, 0.03), zp+h+S*0.06, zp+h+S*0.06+0.015, 0.003, st.Gold.Scale(0.8), st.Gold)
	b.HipRoof(x0+0.12, y0+0.12, x1-0.12, y1-0.12, zp+h+S*0.06+0.015, S*0.1, 0.02)
	cx, cy := x1-0.14, y0+0.14
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgOctRect(-0.055, -0.055, 0.055, 0.055, 0.015), zp+h, zp+h+S*0.3, 0.01, st.Trim, st.Wall2)
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgOctRect(-0.07, -0.07, 0.07, 0.07, 0.02), zp+h+S*0.3-0.03, zp+h+S*0.3, 0.008, st.Wall2, st.Dark)
	m.GlowDot(st.Glow.Scale(0.6), v3(cx, cy, zp+h+S*0.3+0.01), 0.03)
	b.Door(b.faceFrame(x0, y0, x1, y1, 0, 0.38, zp), S*0.12, S*0.17)
	b.WinRow(x0, y0, x1, y1, 0, zp+S*0.08, S*0.05, S*0.08, 1, b.A >= 1)
	b.WinRow(x0, y0, x1, y1, 1, zp+S*0.08, S*0.05, S*0.08, 2, b.A >= 1)
	pltrRunes(b, b.faceFrame(x0, y0, x1, y1, 1, 0.5, 0), y1-y0-0.1, zp+h*0.85, 4)
	dx := x0 + (x1-x0)*0.38
	for _, s := range []float64{-1, 1} {
		b.Column(dx+s*S*0.11, y1+S*0.12, zp, zp+h*0.72, 0.012)
	}
	m.SetMat(st.RoofM)
	m.Extrude(Frame{v3(dx, y1, zp+h*0.72), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-S * 0.14, 0.03}, {S * 0.14, 0.03}, {S * 0.14, 0}, {-S * 0.14, 0}}, -0.01, S*0.15, 0.004, st.Roof2, st.Roof)
	b.Brazier(x1-0.06, y1+0.12, zp, 0.045)
	P := dtBPalStone(b.c, st.Roof)
	dtBBarrel(m, P, x1+0.08, y0+0.2, z, 0.04, 0.1, st.Wood)
	if b.A >= 2 {
		dtBBarrel(m, P, x1+0.09, y0+0.3, z, 0.035, 0.09, st.Wood.Scale(0.85))
		b.Banner(x1+0.1, y1+0.12, z, S*0.4)
	}
}

func pltrGuardStatue(b *flgBB, p V3, h float64) {
	m, st := b.m, b.st
	stone := st.Wall2.Scale(1.05)
	dk := stone.Scale(0.8)
	f := WorldFrame().At(p.X, p.Y, p.Z)
	m.SetMat(MatCut)
	m.ExtrudeZ(f, flgOctRect(-h*0.3, -h*0.24, h*0.3, h*0.24, h*0.06), 0, h*0.08, 0.006, st.Trim, st.Trim.Scale(1.06))
	m.ExtrudeZ(f, flgOctRect(-h*0.24, -h*0.19, h*0.24, h*0.19, h*0.05), h*0.08, h*0.14, 0.005, stone.Scale(0.9), stone)
	m.SetMat(MatMetal)
	m.ExtrudeZ(f, flgOctRect(-h*0.245, -h*0.195, h*0.245, h*0.195, h*0.05), h*0.1, h*0.115, 0.002, st.Gold.Scale(0.8), st.Gold)
	m.SetMat(MatCut)
	z := h * 0.14
	for _, s := range []float64{-1, 1} {
		m.ExtrudeZ(f.At(s*h*0.08, 0.0, 0), flgOctRect(-h*0.06, -h*0.07, h*0.06, h*0.08, h*0.02), z, z+h*0.2, 0.004, dk, stone)
	}
	m.LoftF(f.At(0, 0, z+h*0.14).Pitch(math.Pi/2), []float64{0, h * 0.2}, [][][2]float64{secOctC(h*0.38, h*0.3, h*0.08), secOctC(h*0.3, h*0.24, h*0.06)}, stone, false)
	m.LoftF(f.At(0, 0, z+h*0.32).Pitch(math.Pi/2), []float64{0, h * 0.16, h * 0.3}, [][][2]float64{secOctC(h*0.3, h*0.22, h*0.06), secOctC(h*0.38, h*0.26, h*0.07), secOctC(h*0.4, h*0.24, h*0.08)}, stone, true)
	m.SetMat(MatFlat)
	m.Groove(f.P(-h*0.15, h*0.122, z+h*0.36), f.P(h*0.15, h*0.122, z+h*0.36), v3(0, 1, 0), h*0.02, dk)
	m.SetMat(MatCut)
	for _, s := range []float64{-1, 1} {
		m.LoftF(f.At(s*h*0.2, 0, z+h*0.52).Pitch(math.Pi/2), []float64{0, h * 0.06, h * 0.1}, [][][2]float64{secOctC(h*0.16, h*0.2, h*0.05), secOctC(h*0.15, h*0.18, h*0.05), secOctC(h*0.08, h*0.1, h*0.03)}, stone.Scale(1.06), true)
		m.Rod(f.P(s*h*0.2, 0, z+h*0.5), f.P(s*h*0.08, h*0.15, z+h*0.38), h*0.05, h*0.045, 6, stone)
		m.Sphere(f.P(s*h*0.04, h*0.17, z+h*0.37).X, f.P(s*h*0.04, h*0.17, z+h*0.37).Y, z+h*0.37+p.Z, h*0.045, 5, dk)
	}
	m.Rod(f.P(0, h*0.19, z-h*0.12), f.P(0, h*0.19, z+h*0.72), h*0.022, h*0.02, 6, dk)
	m.Extrude(Frame{f.P(0, h*0.19, z+h*0.64), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-h * 0.2, -h * 0.1}, {-h * 0.03, -h * 0.03}, {h * 0.03, -h * 0.03}, {h * 0.2, -h * 0.1}, {h * 0.22, h * 0.03}, {h * 0.2, h * 0.12}, {h * 0.03, h * 0.05}, {-h * 0.03, h * 0.05}, {-h * 0.2, h * 0.12}, {-h * 0.22, h * 0.03}}, -h*0.015, h*0.015, 0.003, stone.Scale(1.1), stone.Scale(1.15))
	hz := z + h*0.64
	m.Extrude(Frame{f.P(0, h*0.08, hz), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-h * 0.1, h * 0.06}, {h * 0.1, h * 0.06}, {h * 0.06, -h * 0.12}, {0, -h * 0.2}, {-h * 0.06, -h * 0.12}}, -h*0.05, h*0.04, 0.004, stone.Scale(0.95), stone)
	m.LoftF(f.At(0, 0, hz+h*0.03).Pitch(math.Pi/2), []float64{0, h * 0.08, h * 0.14, h * 0.17}, [][][2]float64{secOctC(h*0.2, h*0.2, h*0.06), secOctC(h*0.2, h*0.2, h*0.06), secOctC(h*0.15, h*0.15, h*0.05), secOctC(h*0.06, h*0.06, h*0.02)}, stone.Scale(1.04), true)
	m.Extrude(Frame{f.P(0, 0, hz+h*0.12), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-h * 0.1, 0}, {h * 0.1, 0}, {h * 0.04, h * 0.1}, {-h * 0.06, h * 0.08}}, -h*0.012, h*0.012, 0.002, stone.Scale(1.1), stone.Scale(1.1))
	m.SetMat(MatFlat)
	m.Face(st.Dark, f.P(-h*0.07, h*0.101, hz+h*0.08), f.P(h*0.07, h*0.101, hz+h*0.08), f.P(h*0.07, h*0.101, hz+h*0.1), f.P(-h*0.07, h*0.101, hz+h*0.1))
}

func pltrEvilBuilding(m *Mesh, b *fleBS, k BKind, hw float64) bool {
	if dlteOff {
		return false
	}
	gob := b.Fac == fleGob
	switch k {
	case BTower, BDefInf, BDefVeh, BDefAir:
		if gob {
			return false
		}
		pltrEvilTower(m, b, hw, k)
	case BShieldGen:
		if gob {
			return false
		}
		pltrEvilWard(m, b, hw)
	case BSpecB:
		if gob {
			return false
		}
		pltrEvilAltar(m, b, hw)
	case BPowerGen:
		if gob {
			return false
		}
		pltrEvilMageTower(m, b, hw)
	case BMining:
		if b.Fac != fleIronvale {
			return false
		}
		pltrIronvaleFurnace(m, b, hw)
	case BAirbase:
		if b.Fac != fleIronvale {
			return false
		}
		pltrCrebainRoost(m, b, hw)
	case BWonder:
		switch b.Fac {
		case fleIronvale:
			b.wonder(m, hw)
			pltrSpirekeepMore(m, b, hw)
			pltrSpirekeepMass(m, b, hw)
			pltrSpirekeepMass2(m, b, hw)
			pltrSpirekeepMass3(m, b)
		case fleAshland:
			b.wonder(m, hw)
			pltrBlackspireMore(m, b, hw)
			pltrBlackspireMass(m, b, hw)
			pltrBlackspireMass2(m, b, hw)
			pltrBlackspireMass3(m, b, hw)
		default:
			return false
		}
	default:
		return false
	}
	return true
}

func pltrFin(m *Mesh, b *fleBS, p, out V3, l, h, t float64, spikes int) {
	side := v3(-out.Y, out.X, 0)
	f := Frame{p, out, side, v3(0, 0, 1)}
	m.SetMat(b.SM)
	m.Extrude(Frame{f.O, f.X, f.Y, f.Z}, [][2]float64{{-0.01, 0}, {l, 0}, {l * 0.85, h * 0.12}, {0, h}, {-0.01, h}}, -t/2, t/2, 0.004, b.Stone.Scale(1.05), b.Stone2)
	m.SetMat(MatMetal)
	for i := 0; i < spikes; i++ {
		u := (float64(i) + 0.5) / float64(spikes)
		q := f.P(l*0.85*(1-u), 0, h*0.12+(h*0.88)*u)
		xpcSpike(m, q, q.Add(out.Mul(0.06)).Add(v3(0, 0, 0.05)), t*0.35, b.Iron)
	}
}

func pltrIronBand(m *Mesh, b *fleBS, x, y, z, r float64, n int) {
	m.SetMat(MatMetal)
	fleRingZ(m, x, y, []float64{z, z + 0.035}, []float64{r + 0.012, r + 0.012}, n, 0, b.Iron, false)
	k := 1 / math.Cos(math.Pi/float64(n))
	for i := 0; i < n*2; i++ {
		a := 2 * math.Pi * (float64(i) + 0.5) / float64(n*2)
		if math.Cos(a)+math.Sin(a) < -0.3 {
			continue
		}
		rr := (r + 0.014) * ternF(i%2 == 0, 1, k*0.97)
		m.Stud(v3(x+math.Cos(a)*rr, y+math.Sin(a)*rr, z+0.0175), v3(math.Cos(a), math.Sin(a), 0), 0.008, 0.006, b.Iron.Scale(1.6))
	}
}

func pltrHangCloth(m *Mesh, b *fleBS, f Frame, w, h float64) {
	m.SetMat(MatCloth)
	m.Face(b.Cloth, f.P(-w/2, 0.01, 0), f.P(w/2, 0.01, 0), f.P(w/2, 0.01, -h*0.85), f.P(0, 0.01, -h), f.P(-w/2, 0.01, -h*0.85))
	m.Face(b.PC, f.P(-w/2, 0.012, 0), f.P(w/2, 0.012, 0), f.P(w/2, 0.012, -h*0.08), f.P(-w/2, 0.012, -h*0.08))
	m.SetMat(MatMetal)
	m.Rod(f.P(-w*0.6, 0.015, 0.005), f.P(w*0.6, 0.015, 0.005), 0.006, 0.006, 4, b.Iron)
	b.emblem(m, Frame{f.P(0, 0.013, -h*0.45), f.X, f.Y, f.Z}, w*0.7)
}

func pltrIcicles(m *Mesh, a, c V3, n int, l float64) {
	m.SetMat(MatCrystal)
	for i := 0; i < n; i++ {
		p := lerp3(a, c, (float64(i)+0.5)/float64(n))
		dtTaper(m, p, p.Add(v3(0, 0, -l*(0.6+0.6*dtHash(i, 7)))), V3{}, 0.01, 0.001, 4, hexc(0xc8e4ee))
	}
}

func pltrEvilTower(m *Mesh, b *fleBS, hw float64, k BKind) {
	s := b.S
	a := float64(b.Age)
	r, h := hw*0.5, s*0.66+0.04*a
	if k == BDefVeh || k == BDefAir {
		r, h = hw*0.42, s*0.75+0.03*a
	}
	if s < 1.5 {
		r *= 0.92
	}
	m.SetMat(MatCut)
	n := ternInt(b.Fac == fleAshland, 6, 8)
	fleRingZ(m, 0, 0, []float64{0.05, 0.1}, []float64{r * 1.62, r * 1.58}, n, 0, b.Stone2.Scale(0.9), true)
	fleRingZ(m, 0, 0, []float64{0.1, 0.13}, []float64{r * 1.45, r * 1.42}, n, 0, b.Stone2, true)
	b.noJoints = false
	top := b.tower(m, 0, 0, r, h)
	z0 := 0.05
	b.doorD(m, v3(r*1.05, 0, z0+0.08), 0, r*0.62, h*0.24)
	m.SetMat(MatCut)
	for i := 0; i < 2; i++ {
		fleBox(m, r*1.5+float64(i)*0.05, 0, 0.1-float64(i)*0.03, 0.03, r*0.42, 0.02, b.Stone2.Scale(1.05), b.Stone2.Scale(1.2))
	}
	switch b.Fac {
	case fleAshland:
		for i := 0; i < 6; i++ {
			ang := float64(i)*math.Pi/3 + math.Pi/6
			o := v3(math.Cos(ang), math.Sin(ang), 0)
			if o.X+o.Y < -0.9 {
				continue
			}
			pltrFin(m, b, o.Mul(r*1.2).Add(v3(0, 0, 0.12)), o, r*0.5, h*0.42, 0.06, 2)
		}
		for _, zz := range []float64{0.32, 0.7} {
			pltrIronBand(m, b, 0, 0, z0+h*zz, r*(1-0.06*zz), 6)
		}
		m.SetMat(MatMetal)
		for i := 0; i < 6; i++ {
			ang := float64(i) * math.Pi / 3
			o := v3(math.Cos(ang), math.Sin(ang), 0)
			if o.X+o.Y < -0.6 {
				continue
			}
			p := o.Mul(r * 0.96).Add(v3(0, 0, z0+h*0.55))
			xpcSpike(m, p, p.Add(o.Mul(r*0.45)).Add(v3(0, 0, -0.02)), 0.02, b.Iron)
		}
		for _, q := range [][2]float64{{1.55, 0.9}, {1.4, -1.1}} {
			p := v3(r*q[0], r*q[1], 0.05)
			m.SetMat(MatMetal)
			m.Rod(p, p.Add(v3(0, 0, 0.32)), 0.01, 0.006, 4, b.Iron)
			b.skull(m, p.Add(v3(0, 0, 0.34)), 0.03)
		}
		pltrHangCloth(m, b, Frame{v3(r*0.6, r*0.79, z0+h*0.68), v3(-0.8, 0.6, 0), v3(0.6, 0.8, 0), v3(0, 0, 1)}, r*0.5, h*0.3)
	case fleIronvale:
		zg := z0 + h*0.72
		m.SetMat(MatPlank)
		fleRingZ(m, 0, 0, []float64{zg, zg + 0.03}, []float64{r * 1.4, r * 1.4}, 8, 0, b.Wood, true)
		m.SetMat(MatBark)
		for i := 0; i < 8; i++ {
			ang := float64(i) * math.Pi / 4
			o := v3(math.Cos(ang), math.Sin(ang), 0)
			if o.X+o.Y < -0.8 {
				continue
			}
			p := o.Mul(r * 1.36)
			m.Rod(p.Add(v3(0, 0, zg)), p.Add(v3(0, 0, zg+0.12)), 0.012, 0.012, 4, b.Wood.Scale(0.85))
			m.Rod(p.Add(v3(0, 0, zg)), o.Mul(r*0.97).Add(v3(0, 0, zg-0.14)), 0.01, 0.01, 4, b.Wood.Scale(0.8))
			q := v3(math.Cos(ang+math.Pi/4), math.Sin(ang+math.Pi/4), 0).Mul(r * 1.36)
			m.Rod(p.Add(v3(0, 0, zg+0.11)), q.Add(v3(0, 0, zg+0.11)), 0.008, 0.008, 4, b.Wood)
		}
		b.scaffold(m, -r*0.2, r*1.0, r*0.9, r*1.6, h*0.6, 2)
		for _, zz := range []float64{0.22, 0.5} {
			pltrIronBand(m, b, 0, 0, z0+h*zz, r*(1-0.06*zz), 8)
		}
		pltrHangCloth(m, b, Frame{v3(r*0.95, 0, zg-0.02), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, r*0.55, h*0.3)
		b.barrels(m, -r*1.2, -r*1.0, 2)
	default:
		for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}} {
			p := v3(q[0]*r*1.2, q[1]*r*1.2, 0.13)
			m.SetMat(b.SM)
			fleRingZ(m, p.X, p.Y, []float64{p.Z, p.Z + h*0.32}, []float64{r * 0.22, r * 0.2}, 6, 0, b.Stone, false)
			m.SetMat(MatSlate)
			fleRingZ(m, p.X, p.Y, []float64{p.Z + h*0.32, p.Z + h*0.32 + r*0.75}, []float64{r * 0.26, 0.004}, 6, 0, b.Roof, false)
			m.SetMat(MatFlat)
			m.Glow(b.Glow.Scale(0.7), p.Add(v3(r*0.2, -0.01, h*0.15)), p.Add(v3(r*0.2, 0.01, h*0.15)), p.Add(v3(r*0.2, 0.01, h*0.24)), p.Add(v3(r*0.2, -0.01, h*0.24)))
		}
		for i := 0; i < 8; i++ {
			a0 := float64(i) * math.Pi / 4
			a1 := a0 + math.Pi/4
			if math.Cos(a0)+math.Sin(a0) < -0.5 {
				continue
			}
			pltrIcicles(m, v3(math.Cos(a0)*r*1.1, math.Sin(a0)*r*1.1, z0+h-0.04), v3(math.Cos(a1)*r*1.1, math.Sin(a1)*r*1.1, z0+h-0.04), 3, 0.06)
		}
		m.SetMat(MatCrystal)
		for i := 0; i < 4; i++ {
			p := v3(r*1.45, -r*0.9+float64(i)*0.05, 0.1)
			dtTaper(m, p, p.Add(v3(0.02*float64(i%2), 0.01, 0.1+0.04*float64(i%3))), V3{}, 0.025, 0.002, 5, hexc(0xa8d8e8))
		}
		pltrHangCloth(m, b, Frame{v3(r*0.71, r*0.71, z0+h*0.7), v3(-0.707, 0.707, 0), v3(0.707, 0.707, 0), v3(0, 0, 1)}, r*0.5, h*0.3)
	}
	switch k {
	case BDefInf:
		b.crossbow(m, v3(r*0.6, 0, top-0.05), 0.5)
	case BDefVeh:
		b.catapult(m, v3(0, 0, top-0.1), 0.55)
		m.SetMat(MatRock)
		for i := 0; i < 3; i++ {
			fleRock(m, v3(-r*0.5+0.05*float64(i), r*0.5, top-0.06), 0.035, b.Stone2, i)
		}
	case BDefAir:
		b.crossbow(m, v3(0, 0, top-0.06), 0.9)
	}
	b.dlteTowerYard(m, hw, r)
	if b.Age >= 1 {
		b.banner(m, v3(hw*0.75, -hw*0.75, 0.05), 0.85, 0)
	}
	if b.Age >= 2 {
		b.brazier(m, v3(r*1.5, r*0.6, 0.1), 0.05)
		b.brazier(m, v3(r*1.5, -r*0.6, 0.1), 0.05)
	}
}

func pltrEvilWard(m *Mesh, b *fleBS, hw float64) {
	a := b.Age
	n := ternInt(b.Fac == fleAshland, 6, 8)
	m.SetMat(MatCut)
	for i, k := range []float64{0.92, 0.82, 0.68} {
		z := 0.05 + 0.05*float64(i)
		fleRingZ(m, 0, 0, []float64{z, z + 0.05}, []float64{hw * k, hw * k * 0.98}, n*2, 0, b.Stone2.Scale(0.85+0.08*float64(i)), true)
	}
	b.ringJoints(m, 0, 0, 0.05, 0.1, hw*0.92, hw*0.9, n*2, 0.05)
	zt := 0.2
	for i := 0; i < 3; i++ {
		fleBox(m, hw*0.86+float64(i)*0.05-0.1, 0, 0.065+float64(i)*0.04-0.04, 0.03, hw*0.22, 0.025, b.Stone2.Scale(1.05), b.Stone2.Scale(1.2))
	}
	m.SetMat(MatFlat)
	for ri, rr := range [][2]float64{{0.3, 0.36}, {0.5, 0.54}} {
		k := 18
		for i := 0; i < k; i++ {
			a0 := float64(i) / float64(k) * 2 * math.Pi
			a1 := a0 + 2*math.Pi/float64(k)*0.7
			r0, r1 := hw*rr[0], hw*rr[1]
			m.Glow(b.Glow.Scale(0.5+0.2*float64(ri)), v3(math.Cos(a0)*r0, math.Sin(a0)*r0, zt+0.002), v3(math.Cos(a1)*r0, math.Sin(a1)*r0, zt+0.002), v3(math.Cos(a1)*r1, math.Sin(a1)*r1, zt+0.002), v3(math.Cos(a0)*r1, math.Sin(a0)*r1, zt+0.002))
		}
	}
	ns := 4 + min(2, a)
	var tops []V3
	for i := 0; i < ns; i++ {
		ang := float64(i)/float64(ns)*2*math.Pi + math.Pi/float64(ns)
		o := v3(math.Cos(ang), math.Sin(ang), 0)
		p := o.Mul(hw * 0.68)
		sh := b.S * (0.42 + 0.03*float64(a))
		tip := p.Add(o.Mul(-0.08)).Add(v3(0, 0, zt+sh))
		m.SetMat(b.SM)
		switch b.Fac {
		case fleAshland:
			m.LoftF(FrameAlong(p.Add(v3(0, 0, zt)), tip, o), []float64{0, sh * 0.5, sh * 0.85, sh}, [][][2]float64{secOctC(0.16, 0.12, 0.04), secOctC(0.12, 0.1, 0.03), secOctC(0.07, 0.06, 0.02), secOctC(0.008, 0.008, 0)}, b.Stone.Scale(1.05), true)
			pltrIronBand(m, b, p.X-o.X*0.02, p.Y-o.Y*0.02, zt+sh*0.2, 0.065, 6)
			m.SetMat(MatMetal)
			xpcSpike(m, p.Add(v3(0, 0, zt+sh*0.45)), p.Add(o.Mul(0.12)).Add(v3(0, 0, zt+sh*0.5)), 0.016, b.Iron)
		case fleIronvale:
			m.SetMat(MatCut)
			fleRingZ(m, p.X, p.Y, []float64{zt, zt + sh*0.9, zt + sh}, []float64{0.07, 0.06, 0.03}, 8, 0, b.Stone.Scale(1.1), true)
			for _, zz := range []float64{0.15, 0.5, 0.82} {
				pltrIronBand(m, b, p.X, p.Y, zt+sh*zz, 0.065-0.01*zz, 8)
			}
			b.emblem(m, Frame{p.Add(o.Mul(0.075)).Add(v3(0, 0, zt+sh*0.66)), v3(-o.Y, o.X, 0), o, v3(0, 0, 1)}, 0.08)
		default:
			m.LoftF(FrameAlong(p.Add(v3(0, 0, zt)), tip, o), []float64{0, sh * 0.8, sh}, [][][2]float64{secOctC(0.1, 0.18, 0.03), secOctC(0.08, 0.15, 0.025), secOctC(0.02, 0.04, 0.01)}, b.Stone.Scale(1.05), true)
			m.SetMat(MatCrystal)
			for j := 0; j < 3; j++ {
				q := p.Add(v3(0, 0, zt)).Add(o.Mul(0.08)).Add(v3(-o.Y*0.04*float64(j-1), o.X*0.04*float64(j-1), 0))
				dtTaper(m, q, q.Add(o.Mul(0.04)).Add(v3(0, 0, 0.08+0.04*float64(j%2))), V3{}, 0.02, 0.002, 5, hexc(0xa8d8e8))
			}
		}
		m.SetMat(MatFlat)
		g := p.Add(o.Mul(0.072)).Add(v3(0, 0, zt+sh*0.3))
		t := v3(-o.Y, o.X, 0)
		m.Glow(b.Glow.Scale(0.85), g.Add(t.Mul(-0.012)), g.Add(t.Mul(0.012)), g.Add(t.Mul(0.008)).Add(v3(0, 0, sh*0.25)), g.Add(t.Mul(-0.008)).Add(v3(0, 0, sh*0.25)))
		m.GlowDot(b.Glow, tip.Add(v3(0, 0, 0.04)), 0.025)
		tops = append(tops, p.Add(v3(0, 0, zt+sh*0.6)))
	}
	m.SetMat(MatMetal)
	for i := range tops {
		j := (i + 1) % len(tops)
		mid := lerp3(tops[i], tops[j], 0.5)
		if mid.X+mid.Y < -hw*0.3 {
			continue
		}
		dlteRope(m, tops[i], tops[j], 0.08, 0.008, b.Iron.Scale(1.3))
	}
	m.SetMat(MatCut)
	fleRingZ(m, 0, 0, []float64{zt, zt + 0.06, zt + 0.08, zt + 0.32, zt + 0.36}, []float64{0.2, 0.18, 0.13, 0.11, 0.17}, 8, 0, b.Stone2, true)
	zc := zt + 0.36
	switch b.Fac {
	case fleAshland:
		m.SetMat(MatMetal)
		m.LatheAxis(v3(0, 0, zc), v3(0, 0, 1), 0.1, [][2]float64{{0, 0.08}, {0.6, 0.16}, {1, 0.18}}, 10, b.Iron, true)
		for i := 0; i < 6; i++ {
			ang := float64(i) * math.Pi / 3
			p := v3(math.Cos(ang)*0.17, math.Sin(ang)*0.17, zc+0.1)
			xpcSpike(m, p, p.Add(v3(math.Cos(ang)*0.04, math.Sin(ang)*0.04, 0.12)), 0.014, b.Iron)
		}
		b.emblem(m, Frame{v3(0.02, 0, zc+0.3), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.32)
		m.SetMat(MatFlat)
		m.GlowDot(b.Glow, v3(0, 0, zc+0.16), 0.09)
	case fleIronvale:
		m.SetMat(MatMetal)
		m.Torus(v3(0, 0, zc+0.03), v3(0, 0, 1), 0.14, 0.025, 12, 4, b.Iron)
		for i := 0; i < 10; i++ {
			ang := float64(i) / 10 * 2 * math.Pi
			fleBox(m, math.Cos(ang)*0.17, math.Sin(ang)*0.17, zc+0.03, 0.02, 0.02, 0.022, b.Iron.Scale(1.2), b.Iron.Scale(1.3))
		}
		b.brazier(m, v3(0, 0, zc+0.04), 0.08)
	default:
		m.SetMat(MatCrystal)
		p := v3(0, 0, zc+0.12)
		m.LoftF(FrameAlong(p, p.Add(v3(0, 0, 0.34)), v3(1, 0, 0)), []float64{0, 0.12, 0.34}, [][][2]float64{flgPoly(0.004, 5, 0), flgPoly(0.07, 5, 0.3), flgPoly(0.004, 5, 0)}, hexc(0xa8d8e8), true)
		m.SetMat(MatFlat)
		m.GlowDot(b.Glow, v3(0, 0, zc+0.24), 0.1)
	}
	if a >= 1 {
		b.banner(m, v3(hw*0.85, -hw*0.7, 0.05), 0.85, 0)
	}
	if a >= 3 {
		b.banner(m, v3(-hw*0.7, hw*0.85, 0.05), 0.85, 1)
	}
}

func pltrEvilAltar(m *Mesh, b *fleBS, hw float64) {
	a := b.Age
	k := math.Max(1, b.S/2)
	var z float64 = 0.05
	tiers := 3
	for i := 0; i < tiers; i++ {
		r := hw * (0.86 - 0.19*float64(i))
		h := (0.13 + 0.01*float64(a)) * k
		m.SetMat(b.SM)
		fleBlk(m, 0, 0, z, z+h, r*2, r*2, r*2-0.05, r*2-0.05, b.Stone.Scale(1.05-0.04*float64(i)), b.Stone2)
		b.joints(m, 0, 0, r*2, r*2, r*2-0.05, r*2-0.05, z, z+h, 0.055, 0.18, b.Stone.Scale(0.55))
		m.SetMat(MatCut)
		fleBlk(m, 0, 0, z+h-0.02, z+h+0.012, r*2-0.02, r*2-0.02, r*2-0.03, r*2-0.03, b.Stone2.Scale(1.2), b.Stone2.Scale(1.25))
		z += h + 0.012
	}
	r0 := hw * 0.86
	m.SetMat(MatCut)
	ns := 7
	for i := 0; i < ns; i++ {
		zz := 0.05 + (z-0.05)*float64(i+1)/float64(ns)
		x := r0 + 0.02 - (r0-hw*0.48)*float64(i)/float64(ns)
		fleBox(m, x, 0, zz-0.02, 0.04, hw*0.2, 0.02, b.Stone2.Scale(1.05), b.Stone2.Scale(1.2))
	}
	for _, s := range []float64{-1, 1} {
		m.SetMat(b.SM)
		fleBlk(m, r0-0.02, s*hw*0.25, 0.05, 0.3, 0.1, 0.06, 0.07, 0.05, b.Stone, b.Stone2)
	}
	m.SetMat(MatCut)
	fleBlk(m, 0, 0, z, z+0.14*k, 0.34*k, 0.22*k, 0.3*k, 0.2*k, b.Stone2.Scale(0.9), b.Stone2.Scale(1.1))
	fleBlk(m, 0, 0, z+0.14*k, z+0.17*k, 0.38*k, 0.26*k, 0.38*k, 0.26*k, b.Stone2.Scale(1.15), b.Stone2.Scale(1.2))
	zt := z + 0.17*k
	switch b.Fac {
	case fleAshland:
		b.brazier(m, v3(0.05*k, 0, zt), 0.06*k)
		m.SetMat(b.SM)
		for _, s := range []float64{-1, 1} {
			p0 := v3(-0.12*k, s*0.08*k, zt)
			p1 := v3(-0.16*k, s*0.18*k, zt+0.55*k)
			m.LoftF(FrameAlong(p0, p1, v3(1, 0, 0)), []float64{0, p1.Sub(p0).Len()}, [][][2]float64{secOctC(0.1*k, 0.08*k, 0.02), secOctC(0.008, 0.008, 0)}, b.Stone.Scale(1.1), true)
		}
		b.emblem(m, Frame{v3(-0.1*k, 0, zt+0.4*k), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.28*k)
		m.SetMat(MatFlat)
		m.GlowDot(b.Glow, v3(-0.08*k, 0, zt+0.4*k), 0.06*k)
		for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}} {
			p := v3(q[0]*r0*0.92, q[1]*r0*0.92, 0.05)
			m.SetMat(b.SM)
			fleRingZ(m, p.X, p.Y, []float64{p.Z, p.Z + 0.28*k}, []float64{0.06 * k, 0.045 * k}, 6, 0, b.Stone, true)
			b.brazier(m, p.Add(v3(0, 0, 0.28*k)), 0.045*k)
			m.SetMat(MatMetal)
			xpcSpike(m, p.Add(v3(0, 0, 0.2)), p.Add(v3(q[0]*0.08, q[1]*0.08, 0.28)), 0.014, b.Iron)
		}
		for _, q := range [][2]float64{{0.7, 0.55}, {0.75, -0.5}} {
			for j := 0; j < 3; j++ {
				b.skull(m, v3(hw*q[0]+0.03*float64(j%2), hw*q[1]+0.04*float64(j), 0.07+0.03*float64(j/2)), 0.03)
			}
		}
	case fleIronvale:
		m.SetMat(MatCut)
		fleRingZ(m, 0, 0, []float64{zt, zt + 0.3*k, zt + 0.34*k}, []float64{0.05 * k, 0.035 * k, 0.06 * k}, 8, 0, hexc(0x26292b), true)
		m.SetMat(MatMetal)
		for i := 0; i < 4; i++ {
			ang := float64(i)*math.Pi/2 + math.Pi/4
			p := v3(math.Cos(ang)*0.05*k, math.Sin(ang)*0.05*k, zt+0.34*k)
			m.Rod(p, p.Add(v3(math.Cos(ang)*0.03*k, math.Sin(ang)*0.03*k, 0.07*k)), 0.008*k, 0.004*k, 4, b.Iron)
		}
		m.SetMat(MatCrystal)
		m.Sphere(0, 0, zt+0.42*k, 0.065*k, 8, hexc(0x30384a))
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff7a30), v3(0.04*k, 0, zt+0.43*k), 0.03*k)
		for _, s := range []float64{-1, 1} {
			b.banner(m, v3(r0*0.7, s*r0*0.7, 0.05), 0.9, 0)
		}
		m.SetMat(MatMetal)
		m.Torus(v3(0, 0, z-0.06), v3(0, 0, 1), hw*0.5, 0.012, 16, 3, b.Iron)
	default:
		m.SetMat(MatCrystal)
		fleBlk(m, 0, 0, zt, zt+0.08*k, 0.3*k, 0.14*k, 0.26*k, 0.12*k, hexc(0xa8d0e0), hexc(0xc8e8f0))
		m.SetMat(MatFlat)
		m.GlowDot(b.Glow, v3(0, 0, zt+0.1*k), 0.08*k)
		m.SetMat(MatCrystal)
		for i := 0; i < 8; i++ {
			ang := float64(i)/8*2*math.Pi + 0.2
			if math.Cos(ang)+math.Sin(ang) < -0.6 {
				continue
			}
			p := v3(math.Cos(ang)*r0*0.9, math.Sin(ang)*r0*0.9, 0.05)
			dtTaper(m, p, p.Add(v3(math.Cos(ang)*0.05, math.Sin(ang)*0.05, (0.25+0.1*float64(i%2))*k)), V3{}, 0.035*k, 0.002, 5, hexc(0xa8d8e8))
		}
		b.emblem(m, Frame{v3(r0*0.5+0.05, 0, z-0.02), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.2*k)
	}
	m.SetMat(MatFlat)
	for i := 0; i < 4+2*a; i++ {
		ang := float64(i)*2*math.Pi/float64(4+2*a) + 0.3
		if math.Cos(ang)+math.Sin(ang) < -0.6 {
			continue
		}
		p := v3(math.Cos(ang)*hw*0.5, math.Sin(ang)*hw*0.5, 0.05+0.29)
		m.SetMat(MatCloth)
		m.Rod(p, p.Add(v3(0, 0, 0.05)), 0.011, 0.01, 5, hexc(0xd8d0b8))
		m.SetMat(MatFlat)
		m.GlowDot(b.Glow.Mix(hexc(0xffd080), 0.5), p.Add(v3(0, 0, 0.07)), 0.016)
	}
	if a >= 1 && b.Fac != fleIronvale {
		b.banner(m, v3(hw*0.85, -hw*0.85, 0.05), 0.9, 0)
	}
}

func pltrEvilMageTower(m *Mesh, b *fleBS, hw float64) {
	s := b.S
	a := float64(b.Age)
	r := hw * 0.38
	m.SetMat(MatCut)
	fleRingZ(m, 0, 0, []float64{0.05, 0.1}, []float64{r * 1.7, r * 1.66}, 8, 0, b.Stone2.Scale(0.9), true)
	top := b.tower(m, 0, 0, r, s*(0.82+0.05*a))
	b.doorD(m, v3(r*1.05, 0, 0.13), 0, r*0.6, s*0.18)
	for _, zz := range []float64{0.3, 0.62} {
		pltrIronBand(m, b, 0, 0, 0.05+s*0.8*zz, r*(1-0.06*zz), ternInt(b.Fac == fleAshland, 6, 8))
	}
	zc := top + 0.08
	m.SetMat(MatMetal)
	for i := 0; i < 6; i++ {
		ang := float64(i) * math.Pi / 3
		p0 := v3(math.Cos(ang)*r*0.5, math.Sin(ang)*r*0.5, top-0.02)
		p1 := v3(math.Cos(ang)*r*0.75, math.Sin(ang)*r*0.75, zc+0.12)
		p2 := v3(math.Cos(ang)*r*0.25, math.Sin(ang)*r*0.25, zc+0.3)
		m.Rod(p0, p1, 0.014, 0.01, 4, b.Iron)
		xpcSpike(m, p1, p2, 0.012, b.Iron)
	}
	m.SetMat(MatFlat)
	m.GlowDot(b.Glow, v3(0, 0, zc+0.12), 0.11)
	for i := 0; i < 2+b.Age; i++ {
		ang := float64(i)*2.1 + 0.4
		m.GlowDot(b.Glow.Scale(0.85), v3(math.Cos(ang)*r*1.6, math.Sin(ang)*r*1.6, top-0.2+0.08*float64(i)), 0.03)
	}
	for i := 0; i < 3; i++ {
		ang := float64(i)*2.1 + 0.5
		b.obelisk(m, math.Cos(ang)*hw*0.78, math.Sin(ang)*hw*0.78, 0.06, 0.5+0.05*a, b.Age >= 1)
	}
	if b.Age >= 1 {
		x0, y0 := -hw*0.1, r*1.4
		m.SetMat(b.SM)
		fleBlk(m, x0, y0+0.18, 0.05, 0.36, 0.42, 0.34, 0.4, 0.32, b.Stone, b.Stone2)
		b.joints(m, x0, y0+0.18, 0.42, 0.34, 0.4, 0.32, 0.05, 0.36, 0.07, 0.16, b.Stone.Scale(0.55))
		b.roof(m, x0, y0+0.18, 0.44, 0.36, 0.36, 0.2)
		b.winD(m, v3(x0, y0+0.18+0.17, 0.16), 1, 0.07, 0.12, true)
	}
	b.dlteTowerYard(m, hw, r)
	if b.Age >= 2 {
		b.banner(m, v3(hw*0.8, -hw*0.75, 0.05), 0.9, 0)
	}
}

func pltrIronvaleFurnace(m *Mesh, b *fleBS, hw float64) {
	a := b.Age
	b.pit(m, -hw*0.42, hw*0.38, hw*0.36)
	m.SetMat(MatCut)
	fleRingZ(m, 0.05, -0.05, []float64{0.05, 0.12, 0.62, 0.95, 1.05}, []float64{hw * 0.42, hw * 0.4, hw * 0.3, hw * 0.13, hw * 0.12}, 12, 0, b.Stone.Scale(1.05), false)
	b.ringJoints(m, 0.05, -0.05, 0.12, 0.62, hw*0.4, hw*0.3, 12, 0.07)
	for _, zz := range []float64{0.3, 0.6} {
		pltrIronBand(m, b, 0.05, -0.05, zz, hw*(0.4-0.1*(zz-0.12)/0.5), 12)
	}
	m.SetMat(MatFlat)
	m.GlowDot(b.Glow, v3(0.05, -0.05, 1.07), 0.07)
	for _, y := range []float64{-0.16, 0.1} {
		p := v3(0.05+hw*0.38, y, 0.08)
		f := dlteFrame(p, 0)
		m.SetMat(MatCut)
		m.Extrude(Frame{f.O, f.X, f.Y, f.Z}, b.dlteArch(0.12, 0.14, 1.3), -0.01, 0.04, 0.004, b.Stone2.Scale(1.1), b.Stone2)
		m.SetMat(MatFlat)
		m.Glow(hexc(0xff8a30), dltePoly(f, b.dlteArch(0.12, 0.14, 1.0), 0.041)...)
	}
	b.chimney(m, -hw*0.55, -hw*0.5, 0.05, 0.09, 1.3+0.1*float64(a))
	b.chimney(m, hw*0.1, -hw*0.75, 0.05, 0.07, 1.1)
	if a >= 2 {
		b.chimney(m, -hw*0.2, -hw*0.8, 0.05, 0.06, 0.95)
	}
	b.scaffold(m, -hw*0.9, hw*0.05, -hw*0.4, hw*0.4, 0.75+0.1*float64(a), 2)
	b.crane(m, v3(-hw*0.62, hw*0.75, 0.05), v3(0.6, -0.8, 0), 0.9)
	m.SetMat(MatMetal)
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(-hw*0.1, hw*0.55+s*0.05, 0.06), v3(hw*0.9, hw*0.55+s*0.05, 0.06), 0.007, 0.007, 4, b.Iron.Scale(1.3))
	}
	m.SetMat(MatPlank)
	for i := 0; i < 7; i++ {
		fleBox(m, -hw*0.05+float64(i)*0.13, hw*0.55, 0.055, 0.015, 0.08, 0.006, b.Wood, b.Wood)
	}
	for i := 0; i < 1+a/2; i++ {
		x := hw*0.35 + float64(i)*0.3
		m.SetMat(MatPlank)
		fleBlk(m, x, hw*0.55, 0.09, 0.19, 0.18, 0.14, 0.22, 0.17, b.Wood, b.Wood.Scale(1.1))
		m.SetMat(MatRock)
		fleRock(m, v3(x, hw*0.55, 0.2), 0.06, hexc(0x6a6460), i+3)
		m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			for _, d := range []float64{-0.06, 0.06} {
				m.Wheel(Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, v3(x+d, hw*0.55+s*0.07, 0.08), 0.03, 0.012, 8, b.Iron, b.Iron.Scale(0.7))
			}
		}
	}
	m.SetMat(MatCut)
	fleBlk(m, hw*0.62, -hw*0.4, 0.05, 0.1, 0.36, 0.3, 0.36, 0.3, b.Stone2, b.Stone2.Scale(1.1))
	m.SetMat(MatFlat)
	for i := 0; i < 3; i++ {
		y := -hw*0.4 - 0.08 + float64(i)*0.08
		m.Glow(hexc(0xffa040), v3(hw*0.62-0.14, y-0.015, 0.101), v3(hw*0.62+0.14, y-0.015, 0.101), v3(hw*0.62+0.14, y+0.015, 0.101), v3(hw*0.62-0.14, y+0.015, 0.101))
	}
	b.barrels(m, hw*0.75, hw*0.1, 2+a/2)
	if a >= 1 {
		b.banner(m, v3(hw*0.88, -hw*0.85, 0.05), 0.9, 0)
	}
}

func pltrCrebain(m *Mesh, p V3, yaw, s float64) {
	m.SetMat(MatFur)
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(yaw)
	blk := hexc(0x1c1c22)
	m.LoftF(f.At(-s*0.5, 0, s*0.35), []float64{0, s * 0.35, s * 0.75, s}, [][][2]float64{secOctC(s*0.1, s*0.08, s*0.02), secOctC(s*0.34, s*0.36, s*0.08), secOctC(s*0.3, s*0.32, s*0.07), secOctC(s*0.12, s*0.14, s*0.03)}, blk, true)
	m.LoftF(f.At(s*0.42, 0, s*0.6), []float64{0, s * 0.18, s * 0.34}, [][][2]float64{secOctC(s*0.18, s*0.2, s*0.05), secOctC(s*0.2, s*0.22, s*0.05), secOctC(s*0.03, s*0.04, s*0.01)}, blk.Scale(1.1), true)
	m.SetMat(MatFlat)
	m.Face(hexc(0x3a3a40), f.P(s*0.7, -s*0.02, s*0.64), f.P(s*0.7, s*0.02, s*0.64), f.P(s*0.92, 0, s*0.6))
	for _, sd := range []float64{-1, 1} {
		m.Face(blk.Scale(0.9), f.P(s*0.3, sd*s*0.16, s*0.5), f.P(-s*0.3, sd*s*0.18, s*0.48), f.P(-s*0.7, sd*s*0.12, s*0.3), f.P(s*0.1, sd*s*0.17, s*0.3))
	}
}

func pltrCrebainRoost(m *Mesh, b *fleBS, hw float64) {
	a := b.Age
	r := hw * 0.3
	m.SetMat(MatCut)
	fleRingZ(m, -hw*0.15, -hw*0.1, []float64{0.05, 0.1}, []float64{r * 1.6, r * 1.55}, 8, 0, b.Stone2.Scale(0.9), true)
	b.noJoints = false
	top := b.tower(m, -hw*0.15, -hw*0.1, r, b.S*0.7)
	pltrIronBand(m, b, -hw*0.15, -hw*0.1, 0.05+b.S*0.25, r*0.98, 8)
	b.doorD(m, v3(-hw*0.15+r*1.05, -hw*0.1, 0.12), 0, r*0.6, b.S*0.16)
	tc := v3(-hw*0.15, -hw*0.1, top-0.05)
	m.SetMat(MatBark)
	dead := hexc(0x4a4038)
	flgBranch(m, tc, tc.Add(v3(0, 0, 0.5)), 0.04, 0.02, 3, dead)
	var perch []V3
	for i := 0; i < 5; i++ {
		ang := float64(i)*1.3 + 0.3
		p0 := tc.Add(v3(0, 0, 0.18+0.07*float64(i)))
		p1 := p0.Add(v3(math.Cos(ang)*0.3, math.Sin(ang)*0.3, 0.12))
		flgBranch(m, p0, p1, 0.018, 0.006, float64(i), dead.Scale(1.1))
		perch = append(perch, p1)
	}
	m.SetMat(MatBark)
	m.LatheAxis(tc.Add(v3(0, 0, 0.02)), v3(0, 0, 1), 0.1, [][2]float64{{0, r * 0.7}, {0.5, r * 1.05}, {1, r * 0.95}}, 10, hexc(0x5a4a34), false)
	m.SetMat(MatFlat)
	m.Lathe(tc.X, tc.Y, tc.Z+0.09, 0.005, [][2]float64{{0, r * 0.9}, {1, r * 0.9}}, 10, hexc(0x2a2018), true)
	n := 4 + 2*a
	for i := 0; i < n; i++ {
		var p V3
		if i < len(perch) {
			p = perch[i]
		} else {
			ang := float64(i) * 1.9
			p = tc.Add(v3(math.Cos(ang)*r*0.9, math.Sin(ang)*r*0.9, 0.1))
		}
		pltrCrebain(m, p, float64(i)*1.7, 0.08)
	}
	b.scaffold(m, -hw*0.15+r*0.9, -hw*0.1-r*0.6, -hw*0.15+r*1.6, -hw*0.1+r*0.6, b.S*0.5, 2)
	b.cage(m, hw*0.5, hw*0.45, 0.22, 0.18, 0.3)
	b.barrels(m, hw*0.75, -hw*0.2, 2)
	for i := 0; i < 2+a/2; i++ {
		pltrCrebain(m, v3(hw*0.4+0.08*float64(i), hw*0.45, 0.06), float64(i)*2.3, 0.07)
	}
	if a >= 1 {
		b.banner(m, v3(hw*0.85, -hw*0.8, 0.05), 0.9, 0)
	}
	if a >= 2 {
		b.brazier(m, v3(hw*0.7, hw*0.85, 0.05), 0.05)
	}
}

func pltrSpirekeepMore(m *Mesh, b *fleBS, hw float64) {
	z0, H := 0.45, 8.3
	black := hexc(0x26292b)
	for i := 0; i < 4; i++ {
		ang := float64(i)*math.Pi/2 + math.Pi/4
		ca, sa := math.Cos(ang), math.Sin(ang)
		if ca+sa < -0.5 {
			continue
		}
		t := v3(-sa, ca, 0)
		out := v3(ca, sa, 0)
		at := func(zz float64) V3 {
			tt := (zz - z0) / H
			d := 0.78 - 0.16*tt
			r := 0.55 - 0.18*tt
			return out.Mul(d + r*0.98).Add(v3(0, 0, zz))
		}
		m.SetMat(MatFlat)
		for _, off := range []float64{-0.16, 0.16} {
			for k := 0; k < 6; k++ {
				za, zb := z0+H*float64(k)/6, z0+H*float64(k+1)/6
				pa, pb := at(za), at(zb)
				kk := 1 - 0.3*float64(k)/6
				m.Face(hexc(0x0e0f10), pa.Add(t.Mul(off*kk-0.012)), pa.Add(t.Mul(off*kk+0.012)), pb.Add(t.Mul(off*kk*0.95+0.012)), pb.Add(t.Mul(off*kk*0.95-0.012)))
			}
		}
		for k := 1; k < 8; k++ {
			zz := z0 + H*float64(k)/8
			p := at(zz)
			m.SetMat(MatCut)
			m.BevelBox(Frame{p.Add(out.Mul(0.02)), t, out, v3(0, 0, 1)}, 0.22*(1-0.3*float64(k)/8), 0.03, 0.025, 0.004, black.Scale(1.3), black.Scale(1.4))
			for _, s := range []float64{-1, 1} {
				q := p.Add(t.Mul(s * 0.12 * (1 - 0.3*float64(k)/8)))
				m.Extrude(Frame{q, t, out, v3(0, 0, 1)}, [][2]float64{{-0.012, -0.08}, {0.012, -0.08}, {0.012, -0.025}, {-0.012, -0.025}}, -0.005, 0.04, 0.003, black.Scale(1.2), black.Scale(1.3))
			}
			m.SetMat(MatFlat)
			w := at(zz + H/16)
			lit := (k+i)%3 == 0 || (b.Age >= 2 && k%2 == 0)
			pts := []V3{w.Add(t.Mul(-0.035)).Add(out.Mul(0.005)), w.Add(t.Mul(0.035)).Add(out.Mul(0.005)), w.Add(t.Mul(0.035)).Add(out.Mul(0.005)).Add(v3(0, 0, 0.22)), w.Add(out.Mul(0.005)).Add(v3(0, 0, 0.28)), w.Add(t.Mul(-0.035)).Add(out.Mul(0.005)).Add(v3(0, 0, 0.22))}
			if lit {
				m.Glow(hexc(0xf09040), pts...)
			} else {
				m.Face(hexc(0x0a0a0c), pts...)
			}
		}
	}
	zt := z0 + H + 0.12
	m.SetMat(MatCut)
	for i := 0; i < 12; i += 2 {
		ang := float64(i) / 12 * 2 * math.Pi
		fleBox(m, math.Cos(ang)*0.62, math.Sin(ang)*0.62, zt+0.07, 0.06, 0.06, 0.07, black.Scale(1.25), black.Scale(1.35))
	}
	fleRingZ(m, 0, 0, []float64{zt, zt + 0.6, zt + 1.1}, []float64{0.12, 0.08, 0.005}, 6, 0, black.Scale(1.15), false)
	for _, s := range []float64{-1, 1} {
		m.SetMat(MatCut)
		fleBlk(m, 1.95, s*0.42, 0.05, 0.42, 0.5, 0.08, 0.46, 0.07, black.Scale(1.2), black.Scale(1.3))
		b.brazier(m, v3(2.2, s*0.42, 0.42), 0.05)
	}
	b.pit(m, hw*0.5, hw*0.62, 0.3)
	b.chimney(m, -hw*0.75, -hw*0.2, 0.12, 0.1, 1.4)
	if b.Age >= 1 {
		b.chimney(m, hw*0.75, -hw*0.25, 0.12, 0.08, 1.2)
		b.crane(m, v3(-hw*0.35, hw*0.78, 0.12), v3(0.5, -0.8, 0), 1.3)
	}
	if b.Age >= 2 {
		b.scaffold(m, -hw*0.85, -hw*0.85, -hw*0.45, -hw*0.4, 1.3, 3)
	}
	if b.Age >= 3 {
		b.barrels(m, hw*0.6, hw*0.2, 3)
		b.barrels(m, -hw*0.2, hw*0.75, 2)
	}
}

func pltrBlackspireMore(m *Mesh, b *fleBS, hw float64) {
	black := hexc(0x262122)
	for i := 0; i < 3; i++ {
		r := hw * (0.85 - 0.18*float64(i))
		z := 0.05 + float64(i)*0.9
		b.ringJoints(m, 0, 0, z, z+0.9, r, r*0.88, 8, 0.15)
		m.SetMat(MatMetal)
		for j := 0; j < 16; j++ {
			ang := (float64(j) + 0.5) / 16 * 2 * math.Pi
			if math.Cos(ang)+math.Sin(ang) < -0.5 {
				continue
			}
			p := v3(math.Cos(ang)*r*0.86, math.Sin(ang)*r*0.86, z+0.9)
			xpcSpike(m, p, p.Add(v3(math.Cos(ang)*0.06, math.Sin(ang)*0.06, 0.16)), 0.025, b.Iron)
		}
	}
	m.SetMat(MatFlat)
	r0 := hw * 0.92
	for j := 0; j < 24; j++ {
		a0 := float64(j) / 24 * 2 * math.Pi
		a1 := a0 + 2*math.Pi/24
		if math.Cos(a0)+math.Sin(a0) < -0.7 {
			continue
		}
		m.Glow(hexc(0xff5a18), v3(math.Cos(a0)*r0, math.Sin(a0)*r0, 0.055), v3(math.Cos(a1)*r0, math.Sin(a1)*r0, 0.055), v3(math.Cos(a1)*(r0+0.06), math.Sin(a1)*(r0+0.06), 0.055), v3(math.Cos(a0)*(r0+0.06), math.Sin(a0)*(r0+0.06), 0.055))
	}
	z0, H := 2.75, 6.0
	rad := func(t float64) float64 {
		switch {
		case t < 0.4:
			return 1.1 - 0.25*t/0.4
		case t < 0.75:
			return 0.85 - 0.15*(t-0.4)/0.35
		}
		return 0.7 - 0.15*(t-0.75)/0.25
	}
	for j := 0; j < 6; j++ {
		ang := float64(j)*math.Pi/3 + math.Pi/6
		ca, sa := math.Cos(ang), math.Sin(ang)
		if ca+sa < -0.6 {
			continue
		}
		t := v3(-sa, ca, 0)
		m.SetMat(MatFlat)
		for k := 0; k < 8; k++ {
			ta, tb := float64(k)/8, float64(k+1)/8
			pa := v3(ca*rad(ta)*1.0, sa*rad(ta)*1.0, z0+H*ta)
			pb := v3(ca*rad(tb)*1.0, sa*rad(tb)*1.0, z0+H*tb)
			for _, off := range []float64{-0.18, 0.18} {
				m.Face(hexc(0x0c0909), pa.Add(t.Mul(off*rad(ta)-0.012)), pa.Add(t.Mul(off*rad(ta)+0.012)), pb.Add(t.Mul(off*rad(tb)+0.012)), pb.Add(t.Mul(off*rad(tb)-0.012)))
			}
			if k%2 == 1 {
				pw := v3(ca*rad(ta+0.03)*1.005, sa*rad(ta+0.03)*1.005, z0+H*(ta+0.03))
				m.Glow(hexc(0xd04018), pw.Add(t.Mul(-0.05)), pw.Add(t.Mul(0.05)), pw.Add(t.Mul(0.05)).Add(v3(0, 0, 0.2)), pw.Add(v3(0, 0, 0.27)), pw.Add(t.Mul(-0.05)).Add(v3(0, 0, 0.2)))
			}
		}
	}
	for _, tt := range []float64{0.2, 0.5, 0.82} {
		m.SetMat(MatMetal)
		rr := rad(tt) * 1.0
		fleRingZ(m, 0, 0, []float64{z0 + H*tt, z0 + H*tt + 0.08}, []float64{rr + 0.02, rr + 0.02}, 6, 0, hexc(0x302a2a), false)
	}
	for _, q := range [][2]float64{{0.45, math.Pi / 6}, {0.68, math.Pi/6 + math.Pi/3}} {
		tt, ang := q[0], q[1]
		o := v3(math.Cos(ang), math.Sin(ang), 0)
		p := o.Mul(rad(tt)).Add(v3(0, 0, z0+H*tt))
		m.SetMat(MatStone)
		m.BevelBox(Frame{p.Add(o.Mul(0.12)), v3(-o.Y, o.X, 0), o, v3(0, 0, 1)}, 0.22, 0.14, 0.03, 0.006, black.Scale(1.2), black.Scale(1.3))
		for _, s := range []float64{-1, 0, 1} {
			c := p.Add(v3(-o.Y, o.X, 0).Mul(s * 0.16))
			m.Extrude(Frame{c, v3(-o.Y, o.X, 0), o, v3(0, 0, 1)}, [][2]float64{{-0.02, -0.18}, {0.02, -0.18}, {0.02, -0.03}, {-0.02, -0.03}}, 0, 0.24, 0.003, black.Scale(1.1), black.Scale(1.2))
			m.SetMat(MatMetal)
			xpcSpike(m, c.Add(o.Mul(0.24)).Add(v3(0, 0, 0.03)), c.Add(o.Mul(0.27)).Add(v3(0, 0, 0.16)), 0.014, b.Iron)
			m.SetMat(MatStone)
		}
	}
	zt := z0 + H
	m.SetMat(MatMetal)
	for _, s := range []float64{-1, 1} {
		for k := 0; k < 4; k++ {
			tt := 0.2 + 0.2*float64(k)
			p := v3(0.02+0.04*tt, s*(0.25+0.3*tt), zt-0.1+1.7*tt)
			xpcSpike(m, p, p.Add(v3(0.1, s*0.16, 0.08)), 0.03, b.Iron)
		}
	}
	m.SetMat(MatStone)
	for i := 0; i < 6; i++ {
		ang := float64(i) / 6 * 2 * math.Pi
		p := v3(math.Cos(ang)*0.5, math.Sin(ang)*0.5, zt)
		fleBlk(m, p.X, p.Y, zt-0.02, zt+0.22, 0.12, 0.12, 0.02, 0.02, black.Scale(1.15), black.Scale(1.2))
	}
	for _, s := range []float64{-1, 1} {
		p := v3(hw*0.85, s*0.62, 0.05)
		m.SetMat(MatStone)
		m.LoftF(FrameAlong(p, p.Add(v3(0.08, s*0.04, 1.3)), v3(1, 0, 0)), []float64{0, 0.8, 1.3}, [][][2]float64{secOctC(0.24, 0.24, 0.06), secOctC(0.14, 0.14, 0.04), secOctC(0.01, 0.01, 0)}, black.Scale(1.15), true)
		b.brazier(m, p.Add(v3(0.2, 0, 0)), 0.06)
	}
}

func pltrEvilWallMore(m *Mesh, b *fleBS, f Frame, x0, l, h, t, tp float64) {
	if b.Fac == fleGob || l-x0 < 0.15 {
		return
	}
	yAt := func(s, z float64) float64 {
		return s * (t - tp*z/h)
	}
	m.SetMat(MatFlat)
	for x := x0 + 0.08; x < l-0.02; x += 0.12 {
		m.Face(b.Stone2.Scale(0.6), f.P(x-0.004, -t+tp+0.01, h+0.002), f.P(x+0.004, -t+tp+0.01, h+0.002), f.P(x+0.004, t-tp-0.01, h+0.002), f.P(x-0.004, t-tp-0.01, h+0.002))
	}
	m.SetMat(MatCut)
	dtBBox(m, f, x0, l, -t+tp, -t+tp+0.03, h, h+0.06, 0, b.Stone2.Scale(1.05))
	if b.Age >= 3 && l-x0 > 0.3 {
		xm := (x0 + l) / 2
		pltrHangCloth(m, b, Frame{f.P(xm, yAt(1, h*0.9), h*0.9), f.X, f.Y, f.Z}, 0.12, h*0.38)
	}
	if b.Age < 1 {
		return
	}
	switch b.Fac {
	case fleAshland:
		m.SetMat(MatMetal)
		for x := x0 + 0.07; x < l-0.03; x += 0.12 {
			p := f.P(x, yAt(1, h*0.25)+0.005, h*0.25)
			xpcSpike(m, p, p.Add(f.Y.Mul(0.12)).Add(v3(0, 0, 0.05)), 0.018, b.Iron)
		}
		xm := (x0 + l) / 2
		p := f.P(xm, yAt(1, h*0.8)+0.005, h*0.8)
		m.Rod(p, p.Add(f.Y.Mul(0.06)), 0.008, 0.008, 4, b.Iron)
		m.Rod(p.Add(f.Y.Mul(0.06)), p.Add(f.Y.Mul(0.06)).Add(v3(0, 0, -0.12)), 0.005, 0.005, 3, b.Iron.Scale(1.3))
	case fleIronvale:
		if b.Age < 2 {
			break
		}
		m.SetMat(MatPlank)
		dtBBox(m, f, x0+0.02, l-0.02, t-tp, t-tp+0.12, h-0.02, h+0.01, 0, b.Wood)
		for x := x0 + 0.08; x < l-0.04; x += 0.16 {
			m.SetMat(MatBark)
			m.Rod(f.P(x, t-tp+0.11, h), f.P(x, t-tp+0.11, h+0.12), 0.009, 0.009, 4, b.Wood.Scale(0.85))
			m.Rod(f.P(x, t-tp+0.11, h-0.01), f.P(x, yAt(1, h*0.7), h*0.7), 0.009, 0.009, 4, b.Wood.Scale(0.8))
		}
		m.Rod(f.P(x0+0.02, t-tp+0.11, h+0.1), f.P(l-0.02, t-tp+0.11, h+0.1), 0.007, 0.007, 4, b.Wood)
	default:
		a := f.P(x0+0.03, yAt(1, h-0.05)+0.02, h-0.05)
		c := f.P(l-0.03, yAt(1, h-0.05)+0.02, h-0.05)
		pltrIcicles(m, a, c, int((l-x0)/0.07), 0.07)
	}
}

func pltrGoodBuilding(b *flgBB, k BKind) bool {
	dw := b.st.K == flgSDwarf
	switch k {
	case BBarracks:
		if !dw {
			return false
		}
		pltrDwarfBarracks(b)
	case BArchery:
		if !dw {
			return false
		}
		pltrDwarfArchery(b)
	case BStable:
		if !dw {
			return false
		}
		pltrDwarfWorkshop(b)
	case BBlacksmith:
		if !dw {
			return false
		}
		pltrDwarfSmithy(b, false)
	case BTech:
		if !dw {
			return false
		}
		pltrDwarfSmithy(b, true)
	case BHouse:
		if !dw {
			return false
		}
		pltrDwarfHouse(b)
	case BFarm:
		pltrFarm(b)
	case BMarket:
		pltrMarket(b)
	case BMining:
		pltrMine(b)
	case BLumber:
		pltrLumber(b)
	case BDefInf:
		pltrDefTower(b, 0)
	case BDefVeh:
		if b.st.K == flgSElf {
			return false
		}
		pltrDefTower(b, 1)
	case BDefAir:
		pltrDefTower(b, 2)
	case BShieldGen:
		pltrWard(b)
	case BPowerGen:
		pltrMageTower(b)
	case BWonder:
		if b.st.K != flgSTrn {
			return false
		}
		pltrAmonSul(b)
	default:
		return false
	}
	return true
}

func pltrGoodFinish(b *flgBB, m *Mesh, k BKind, c *SFBCtx) {
	switch k {
	case BFarm, BWonder:
	case BMarket, BShieldGen:
		b.yard(false)
	default:
		b.yard(true)
	}
	dltgFitFootprint(m, c.S)
}

func pltrHaystack(b *flgBB, x, y, z, r, h float64) {
	m := b.m
	m.SetMat(MatThatch)
	m.Lathe(x, y, z, h, [][2]float64{{0, r * 0.9}, {0.15, r}, {0.45, r * 0.92}, {0.75, r * 0.55}, {0.92, r * 0.2}, {1, 0.01}}, 10, hexc(0xc4a65a), true)
	m.SetMat(MatFlat)
	m.Lathe(x, y, z+h*0.42, 0.012, [][2]float64{{0, r*0.94 + 0.003}, {1, r*0.93 + 0.003}}, 10, hexc(0x8a6a3a), false)
	m.SetMat(MatPlank)
	m.Rod(v3(x, y, z+h*0.85), v3(x, y, z+h*1.12), 0.008, 0.005, 4, b.st.Wood)
}

func pltrWell(b *flgBB, x, y, z float64) {
	m, st := b.m, b.st
	m.SetMat(MatStone)
	m.ExtrudeZ(b.W.At(x, y, 0), flgPoly(0.1, 10, 0), z, z+0.09, 0.01, hexc(0x9a968a), hexc(0x8a867a))
	m.SetMat(MatFlat)
	m.ExtrudeZ(b.W.At(x, y, 0), flgPoly(0.075, 10, 0), z+0.085, z+0.091, 0.001, hexc(0x1a2a30), hexc(0x1a2a30))
	m.SetMat(MatFlat)
	for i := 0; i < 10; i += 2 {
		a := float64(i)/10*2*math.Pi + 0.3
		if math.Cos(a)+math.Sin(a) < -0.3 {
			continue
		}
		m.Groove(v3(x+math.Cos(a)*0.101, y+math.Sin(a)*0.101, z+0.005), v3(x+math.Cos(a)*0.101, y+math.Sin(a)*0.101, z+0.085), v3(math.Cos(a), math.Sin(a), 0), 0.005, hexc(0x6a665c))
	}
	m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		m.ExtrudeZ(b.W.At(x+s*0.095, y, 0), secOctC(0.022, 0.022, 0.006), z, z+0.26, 0.003, st.Wood, st.Wood)
	}
	m.Rod(v3(x-0.11, y, z+0.22), v3(x+0.11, y, z+0.22), 0.009, 0.009, 5, st.Wood)
	m.SetMat(st.RoofM)
	m.Extrude(Frame{v3(x, y, z+0.26), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.11, 0}, {0, 0.08}, {0.11, 0}, {0.11, 0.018}, {0, 0.098}, {-0.11, 0.018}}, -0.13, 0.13, 0.004, st.Roof2, st.Roof)
	m.SetMat(MatFlat)
	m.Rod(v3(x+0.02, y, z+0.22), v3(x+0.02, y, z+0.14), 0.003, 0.003, 3, hexc(0xb6a47c))
	m.SetMat(MatPlank)
	m.Lathe(x+0.02, y, z+0.1, 0.04, [][2]float64{{0, 0.022}, {1, 0.026}}, 6, st.Wood.Scale(0.9), true)
}

func pltrPlanks(b *flgBB, x, y, z, l float64, rows int, alongX bool) {
	m := b.m
	m.SetMat(MatPlank)
	f := WorldFrame().At(x, y, z)
	if !alongX {
		f = f.Yaw(math.Pi / 2)
	}
	for _, u := range []float64{-l * 0.4, l * 0.4} {
		m.BevelBox(f.At(u, 0, 0.012), 0.02, 0.1, 0.012, 0, hexc(0x5a4632), hexc(0x6a5640))
	}
	for r := 0; r < rows; r++ {
		for j := 0; j < 3; j++ {
			c := hexc(0xc8a878).Scale(0.9 + 0.06*float64((r+j)%3))
			m.BevelBox(f.At(0, -0.06+0.06*float64(j), 0.03+0.018*float64(r)), l/2, 0.027, 0.008, 0, c, c.Scale(1.08))
		}
	}
}

func pltrStump(b *flgBB, x, y, z, r float64) {
	m := b.m
	m.SetMat(MatBark)
	m.Lathe(x, y, z, r*1.2, [][2]float64{{0, r * 1.25}, {0.25, r}, {1, r * 0.95}}, 8, hexc(0x5a4632), false)
	m.SetMat(MatPlank)
	m.ExtrudeZ(b.W.At(x, y, 0), flgPoly(r*0.93, 8, 0), z+r*1.2-0.004, z+r*1.2+0.002, 0, hexc(0xc8a878), hexc(0xc8a878))
	m.SetMat(MatFlat)
	m.ExtrudeZ(b.W.At(x, y, 0), flgPoly(r*0.5, 8, 0.2), z+r*1.2+0.002, z+r*1.2+0.004, 0, hexc(0xa08058), hexc(0xa08058))
}

func pltrCart(b *flgBB, x, y, z, s, yaw float64) {
	P := dtBPalStone(b.c, b.st.Roof)
	P.Frame, P.Metal = b.st.Wood.Scale(0.65), hexc(0x4a4846)
	dtBCart(b.m, P, x, y, z, s, yaw)
}

func pltrFence(b *flgBB, a, c V3) {
	m, st := b.m, b.st
	switch st.K {
	case flgSElf:
		m.SetMat(st.WallM)
		d := c.Sub(a)
		n := max(1, int(d.Len()/0.22))
		for i := 0; i <= n; i++ {
			p := lerp3(a, c, float64(i)/float64(n))
			m.Lathe(p.X, p.Y, p.Z, 0.12, [][2]float64{{0, 0.016}, {0.15, 0.011}, {0.85, 0.011}, {1, 0.018}}, 6, st.Wall2, true)
		}
		m.SetMat(MatMetal)
		m.Rod(a.Add(v3(0, 0, 0.1)), c.Add(v3(0, 0, 0.1)), 0.006, 0.006, 4, st.Gold)
	case flgSDwarf, flgSTrn:
		m.SetMat(MatCut)
		d := c.Sub(a)
		L := d.Len()
		dir := d.Mul(1 / L)
		fr := Frame{lerp3(a, c, 0.5).Add(v3(0, 0, 0.04)), dir, v3(-dir.Y, dir.X, 0), v3(0, 0, 1)}
		m.BevelBox(fr, L/2, 0.025, 0.04, 0.006, st.Wall.Scale(0.88), st.Wall2)
		m.BevelBox(fr.At(0, 0, 0.045), L/2+0.004, 0.032, 0.008, 0.003, st.Trim, st.Trim.Scale(1.08))
	default:
		P := dtBPalStone(b.c, st.Roof)
		P.Frame = st.Wood.Scale(0.65)
		dtBFence(m, P, a, c, 0.13)
	}
}

func pltrRoof(b *flgBB, x0, y0, x1, y1, z, h float64, alongX bool) {
	switch b.st.K {
	case flgSDwarf:
		b.HipRoof(x0, y0, x1, y1, z, h*0.55, 0.04)
	case flgSHrs:
		b.Gable(x0, y0, x1, y1, z, h*1.4, 0.07, alongX)
	case flgSElf:
		b.Gable(x0, y0, x1, y1, z, h*1.2, 0.06, alongX)
	default:
		b.Gable(x0, y0, x1, y1, z, h, 0.05, alongX)
	}
}

func pltrHouseMass(b *flgBB, x0, y0, x1, y1, z, h, rh float64, alongX bool, doorT float64, lit bool) float64 {
	zp := z
	if b.st.K != flgSHrs {
		zp = b.Plinth(x0-0.03, y0-0.03, x1+0.03, y1+0.03, z, 0.04)
	}
	b.Block(x0, y0, x1, y1, zp, zp+h)
	pltrRoof(b, x0, y0, x1, y1, zp+h, rh, alongX)
	if doorT > 0 {
		b.Door(b.faceFrame(x0, y0, x1, y1, 0, doorT, zp), math.Min(0.14, (x1-x0)*0.3), h*0.72)
	}
	b.WinRow(x0, y0, x1, y1, 1, zp+h*0.32, 0.05, h*0.38, max(1, int((y1-y0)/0.25)), lit)
	return zp + h
}

func pltrFarm(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.02)
	soil := hexc(0x6a5034)
	crop := hexc(0x9aa848).Mix(hexc(0xd8c070), b.A/3)
	if st.K == flgSDwarf {
		crop = hexc(0x8a9a5a).Mix(hexc(0xb0a060), b.A/3)
	}
	field := func(x0, y0, x1, y1 float64, n int, veg bool) {
		m.SetMat(MatGround)
		m.ExtrudeZ(b.W, flgRect(x0, y0, x1, y1), z, z+0.018, 0.005, soil.Scale(0.9), soil)
		zz := z + 0.018
		for i := 0; i < n; i++ {
			y := y0 + (y1-y0)*(float64(i)+0.5)/float64(n)
			hw := (y1 - y0) / float64(n) * 0.42
			m.SetMat(MatGround)
			m.Extrude(Frame{v3(x0+0.03, y, zz), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-hw, 0}, {hw, 0}, {0, 0.03}}, -(x1 - x0 - 0.06), 0, 0.003, soil.Scale(1.1), soil.Scale(1.15))
			if veg {
				m.SetMat(MatLeaf)
				for x := x0 + 0.07; x < x1-0.05; x += 0.09 {
					c := hexc(0x5a8a3a).Scale(0.9 + 0.15*dtHash(int(x*100), i))
					m.LoftF(b.W.At(x, y, zz+0.02).Pitch(math.Pi/2), []float64{0, 0.025, 0.045}, [][][2]float64{secOctC(0.04, 0.04, 0.012), secOctC(0.05, 0.05, 0.015), secOctC(0.02, 0.02, 0.006)}, c, true)
				}
			} else {
				m.SetMat(MatLeaf)
				ch := 0.09 + 0.03*b.A
				m.Extrude(Frame{v3(x0+0.03, y, zz+0.025), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-hw * 0.7, 0}, {hw * 0.7, 0}, {hw * 0.45, ch}, {-hw * 0.45, ch}}, -(x1 - x0 - 0.07), -0.01, 0.003, crop.Scale(0.85), crop)
				m.Extrude(Frame{v3(x0+0.03, y, zz+0.025+ch), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-hw * 0.45, 0}, {hw * 0.45, 0}, {0, 0.025}}, -(x1 - x0 - 0.07), -0.01, 0, crop.Scale(1.12), crop.Scale(1.2))
			}
		}
	}
	field(S*0.06, S*0.06, S*0.6, S*0.6, 8, false)
	field(S*0.64, S*0.06, S*0.94, S*0.36, 4, true)
	e := S * 0.03
	pltrFence(b, v3(e, e, z), v3(S-e, e, z))
	pltrFence(b, v3(S-e, e, z), v3(S-e, S*0.44, z))
	pltrFence(b, v3(e, e, z), v3(e, S*0.62, z))
	pltrFence(b, v3(e, S*0.62, z), v3(S*0.46, S*0.62, z))
	x0, y0, x1, y1 := S*0.5, S*0.52, S*0.92, S*0.86
	h := S * (0.15 + 0.012*b.A)
	zp := pltrHouseMass(b, x0, y0, x1, y1, z, h, S*0.13, false, 0, b.A >= 2)
	_ = zp
	zb := z
	if st.K != flgSHrs {
		zb = z + 0.04
	}
	fr := b.faceFrame(x0, y0, x1, y1, 0, 0.5, zb)
	dw, dh := (x1-x0)*0.42, h*0.8
	m.SetMat(MatPlank)
	m.Extrude(fr, flgRect(-dw/2-0.015, 0, dw/2+0.015, dh+0.015), -0.004, 0.012, 0.003, st.Wood.Scale(0.8), st.Wood.Scale(0.9))
	m.Extrude(fr, flgRect(-dw/2, 0, dw/2, dh), 0.008, 0.018, 0.002, st.Wood, st.Wood.Scale(1.1))
	m.SetMat(MatFlat)
	m.Groove(fr.P(0, 0.019, 0.005), fr.P(0, 0.019, dh), fr.Y, 0.006, st.Dark)
	for _, s := range []float64{-1, 1} {
		m.SetMat(MatPlank)
		m.Groove(fr.P(s*dw*0.46, 0.02, 0.01), fr.P(s*dw*0.04, 0.02, dh*0.95), fr.Y, 0.012, st.Wood.Scale(0.75))
		m.Groove(fr.P(s*dw*0.04, 0.02, 0.01), fr.P(s*dw*0.46, 0.02, dh*0.95), fr.Y, 0.012, st.Wood.Scale(0.75))
	}
	if st.K != flgSDwarf {
		gf := b.faceFrame(x0, y0, x1, y1, 0, 0.5, zb+h)
		m.SetMat(MatPlank)
		m.Extrude(gf, flgRect(-0.04, 0.01, 0.04, 0.09), 0.0, 0.02, 0.002, st.Wood.Scale(0.85), st.Dark)
		pltrHaystack(b, gf.P(0, 0.05, 0).X, gf.P(0, 0.05, 0).Y, gf.P(0, 0.05, 0).Z+0.008, 0.03, 0.04)
	}
	for i := 0; i < 2+int(b.A/2); i++ {
		pltrHaystack(b, S*0.16+float64(i)*0.16, S*0.8+float64(i%2)*0.06, z, 0.07, 0.17)
	}
	pltrWell(b, S*0.62, S*0.44, z)
	ith := v3(S*0.3, S*0.32, z+0.03)
	m.SetMat(MatPlank)
	m.Rod(ith, ith.Add(v3(0, 0, 0.34)), 0.01, 0.01, 4, st.Wood)
	m.Rod(ith.Add(v3(0, -0.12, 0.26)), ith.Add(v3(0, 0.12, 0.26)), 0.008, 0.008, 4, st.Wood)
	m.SetMat(MatCloth)
	m.LoftF(b.W.At(ith.X, ith.Y, ith.Z+0.12).Pitch(math.Pi/2), []float64{0, 0.08, 0.15}, [][][2]float64{secOctC(0.1, 0.06, 0.02), secOctC(0.08, 0.05, 0.015), secOctC(0.06, 0.045, 0.012)}, hexc(0x8a6a48), true)
	m.LoftF(b.W.At(ith.X, ith.Y, ith.Z+0.3).Pitch(math.Pi/2), []float64{0, 0.03, 0.06}, [][][2]float64{secOctC(0.05, 0.05, 0.015), secOctC(0.055, 0.055, 0.016), secOctC(0.03, 0.03, 0.008)}, hexc(0xc8b080), true)
	m.SetMat(MatThatch)
	m.Lathe(ith.X, ith.Y, ith.Z+0.35, 0.05, [][2]float64{{0, 0.07}, {0.3, 0.04}, {1, 0.005}}, 8, hexc(0xb89a58), true)
	if b.A >= 1 {
		pltrCart(b, S*0.4, S*0.92, z, 0.2, 0.1)
	}
	if b.A >= 2 {
		gx, gy := S*0.42, S*0.72
		r := S * 0.06
		m.SetMat(ternMat(st.K == flgSHrs, MatPlank, st.WallM))
		col := ternRGB(st.K == flgSHrs, st.Wood, st.Wall)
		m.Lathe(gx, gy, z, S*0.2, [][2]float64{{0, r * 1.08}, {0.1, r}, {1, r}}, 10, col, false)
		m.SetMat(MatFlat)
		for _, t := range []float64{0.35, 0.7} {
			m.Lathe(gx, gy, z+S*0.2*t, 0.012, [][2]float64{{0, r + 0.003}, {1, r + 0.003}}, 10, st.Dark.Mix(col, 0.5), false)
		}
		m.SetMat(st.RoofM)
		m.Lathe(gx, gy, z+S*0.2, S*0.12, [][2]float64{{0, r * 1.25}, {0.1, r * 1.15}, {1, 0.004}}, 10, st.Roof, true)
	}
	if b.A >= 3 {
		b.Tree(S*0.78, S*0.46, z, S*0.3, st.K == flgSElf)
		b.Banner(S*0.94, S*0.94, z, S*0.32)
	}
}

func pltrMarket(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W, flgRect(S*0.06, S*0.06, S*0.94, S*0.94), z, z+0.015, 0.004, st.Wall.Scale(0.8), st.Wall.Scale(0.88))
	m.SetMat(MatFlat)
	for i := 1; i < int(S*4); i++ {
		u := S*0.06 + float64(i)*0.25
		if u > S*0.92 {
			break
		}
		m.Face(st.Wall.Scale(0.68), v3(u-0.004, S*0.07, z+0.0155), v3(u+0.004, S*0.07, z+0.0155), v3(u+0.004, S*0.93, z+0.0155), v3(u-0.004, S*0.93, z+0.0155))
	}
	z += 0.015
	hx0, hy0, hx1, hy1 := S*0.28, S*0.12, S*0.72, S*0.42
	ch := S * 0.16
	for i := 0; i <= 3; i++ {
		for _, y := range []float64{hy0, hy1} {
			x := hx0 + (hx1-hx0)*float64(i)/3
			if st.K == flgSHrs {
				m.SetMat(MatPlank)
				m.ExtrudeZ(b.W.At(x, y, 0), secOctC(0.045, 0.045, 0.012), z, z+ch, 0.004, st.Wood, st.Wood)
			} else {
				b.Column(x, y, z, z+ch, 0.016)
			}
		}
	}
	m.SetMat(ternMat(st.K == flgSHrs, MatPlank, MatCut))
	m.ExtrudeZ(b.W, flgRect(hx0-0.03, hy0-0.03, hx1+0.03, hy1+0.03), z+ch, z+ch+0.035, 0.006, ternRGB(st.K == flgSHrs, st.Wood, st.Trim), st.Wall2)
	top := z + ch + 0.035
	if b.A >= 2 {
		uh := S * 0.12
		b.Block(hx0, hy0, hx1, hy1, top, top+uh)
		b.WinRow(hx0, hy0, hx1, hy1, 0, top+uh*0.3, 0.05, uh*0.45, 3, true)
		b.WinRow(hx0, hy0, hx1, hy1, 1, top+uh*0.3, 0.05, uh*0.45, 1, true)
		top += uh
	}
	pltrRoof(b, hx0-0.02, hy0-0.02, hx1+0.02, hy1+0.02, top, S*0.12, true)
	m.SetMat(MatPlank)
	m.ExtrudeZ(b.W, flgRect(hx0+0.06, hy0+0.1, hx1-0.06, hy0+0.18), z, z+0.1, 0.005, st.Wood, st.Wood.Scale(1.15))
	for i := 0; i < 5; i++ {
		x := hx0 + 0.1 + float64(i)*(hx1-hx0-0.2)/4
		m.SetMat(MatPlank)
		m.Lathe(x, hy0+0.14, z+0.1, 0.035, [][2]float64{{0, 0.022}, {1, 0.032}}, 6, st.Wood.Scale(0.8), false)
		m.SetMat(MatFlat)
		m.Sphere(x, hy0+0.14, z+0.135, 0.022, 5, []RGB{hexc(0xb83a2a), hexc(0xd8a030), hexc(0x6a9a3a), hexc(0x8a5a9a), hexc(0xe0c070)}[i])
	}
	stalls := [][2]float64{{0.16, 0.58}, {0.84, 0.58}, {0.84, 0.28}, {0.3, 0.86}, {0.7, 0.86}}
	if b.A < 1 {
		stalls = stalls[:3]
	}
	for i, q := range stalls {
		x, y := S*q[0], S*q[1]
		w, d := S*0.09, S*0.065
		m.SetMat(MatPlank)
		m.ExtrudeZ(b.W, flgRect(x-w, y-d, x+w, y+d*0.3), z, z+0.11, 0.006, st.Wood, st.Wood.Scale(1.15))
		for _, dx := range []float64{-w, w} {
			for _, dy := range []float64{-d, d} {
				m.ExtrudeZ(b.W.At(x+dx, y+dy, 0), secOctC(0.022, 0.022, 0.006), z, z+0.28, 0.003, st.Wood, st.Wood)
			}
		}
		m.SetMat(MatCloth)
		for k := 0; k < 4; k++ {
			x0 := x - w - 0.03 + (2*w+0.06)*float64(k)/4
			x1 := x - w - 0.03 + (2*w+0.06)*float64(k+1)/4
			col := ternRGB((k+i)%2 == 0, st.Cloth, hexc(0xe8e0c8))
			m.Face(col, v3(x0, y-d-0.04, z+0.28), v3(x1, y-d-0.04, z+0.28), v3(x1, y, z+0.34), v3(x0, y, z+0.34))
			m.Face(col.Scale(0.92), v3(x0, y, z+0.34), v3(x1, y, z+0.34), v3(x1, y+d+0.04, z+0.28), v3(x0, y+d+0.04, z+0.28))
			m.Face(col.Scale(0.8), v3(x0, y+d+0.041, z+0.28), v3(x1, y+d+0.041, z+0.28), v3((x0+x1)/2, y+d+0.041, z+0.245))
		}
		switch i % 3 {
		case 0:
			m.SetMat(MatFlat)
			for k := 0; k < 3; k++ {
				m.Sphere(x-w*0.5+float64(k)*w*0.5, y-d*0.4, z+0.13, 0.024, 6, []RGB{hexc(0xb83a2a), hexc(0xd8a030), hexc(0x6a9a3a)}[k])
			}
		case 1:
			m.SetMat(MatCloth)
			for k := 0; k < 3; k++ {
				m.LatheAxis(v3(x-w*0.7, y-d*0.4+float64(k)*0.03, z+0.125), v3(1, 0, 0), w*1.4, [][2]float64{{0, 0.014}, {1, 0.014}}, 6, []RGB{hexc(0x8a2a2a), hexc(0x2a4a8a), hexc(0xc8b070)}[k], true)
			}
		default:
			m.SetMat(MatPlank)
			m.Lathe(x, y-d*0.3, z+0.11, 0.08, [][2]float64{{0, 0.035}, {0.5, 0.042}, {1, 0.035}}, 8, st.Wood.Scale(0.9), true)
		}
	}
	cx, cy := S*0.5, S*0.62
	switch st.K {
	case flgSElf:
		m.SetMat(MatMarble)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(S*0.1, 12, 0), z, z+0.07, 0.01, st.Wall, st.Wall2)
		m.SetMat(MatFlat)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(S*0.085, 12, 0), z+0.065, z+0.071, 0.001, hexc(0x6a9aaa), hexc(0x7aaaba))
		m.SetMat(MatMarble)
		m.Lathe(cx, cy, z+0.07, 0.26, [][2]float64{{0, 0.03}, {0.6, 0.022}, {0.75, 0.06}, {0.85, 0.05}, {1, 0.01}}, 8, st.Wall2, true)
	case flgSDwarf:
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgOctRect(-0.1, -0.1, 0.1, 0.1, 0.03), z, z+0.05, 0.01, st.Trim, st.Trim)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgRect(-0.045, -0.045, 0.045, 0.045), z+0.05, z+0.38, 0.01, st.Wall2, st.Gold)
		flgRuneAt(m, Frame{v3(cx, cy+0.0455, z+0.26), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.04, st.Gold)
		b.Brazier(cx, cy, z+0.38, 0.05)
	default:
		pltrWell(b, cx, cy, z)
	}
	P := dtBPalStone(b.c, st.Roof)
	dtBBarrel(m, P, S*0.12, S*0.36, z, 0.04, 0.1, st.Wood)
	dtBBarrel(m, P, S*0.12, S*0.44, z, 0.04, 0.1, st.Wood.Scale(0.85))
	dtBCrate(m, P, S*0.2, S*0.2, z, 0.09, 0.2, st.Wood)
	if b.A >= 1 {
		pltrCart(b, S*0.5, S*0.86, z, 0.2, 0.2)
	}
	if b.A >= 1 {
		b.Banner(S*0.07, S*0.93, z, S*0.3)
	}
	if b.A >= 3 {
		b.Banner(S*0.93, S*0.07, z, S*0.3)
		b.Crates(S*0.86, S*0.74, z, 0.07)
	}
}

func pltrMine(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	rock := hexc(0x7a7670)
	m.SetMat(MatRock)
	m.LoftF(b.W.At(S*0.44, S*0.3, z).Pitch(math.Pi/2), []float64{0, S * 0.2, S * 0.38, S * 0.52}, [][][2]float64{flgIrr(S*0.3, S*0.4, 10, 1, 0.16), flgIrr(S*0.26, S*0.34, 10, 2, 0.22), flgIrr(S*0.17, S*0.22, 10, 3, 0.25), flgIrr(S*0.06, S*0.08, 10, 4, 0.25)}, rock, true)
	b.crags(S*0.44, S*0.3, z, S*0.32, S*0.28, S*0.52, 7+2*int(b.A), rock)
	m.SetMat(MatFlat)
	for i, zz := range []float64{0.12, 0.24, 0.36} {
		r := S * (0.33 - 0.07*float64(i))
		for k := 0; k < 6; k++ {
			a0 := 0.1 + float64(k)*0.26
			a1 := a0 + 0.2
			p0 := v3(S*0.44+math.Cos(a0)*r, S*0.3+math.Sin(a0)*r*1.25, z+S*zz)
			p1 := v3(S*0.44+math.Cos(a1)*r, S*0.3+math.Sin(a1)*r*1.25, z+S*zz+0.01)
			m.Groove(p0, p1, v3(math.Cos((a0+a1)/2), math.Sin((a0+a1)/2), 0.2), 0.012, rock.Scale(0.7))
		}
	}
	ex, ey := S*0.44, S*0.68
	fr := Frame{v3(ex, ey, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	ew, eh := S*0.24, S*0.3
	m.SetMat(MatFlat)
	m.Extrude(fr, flgOpenProf(ternInt(st.K == flgSDwarf, 2, 0), ew, eh), -0.14, 0.03, 0.004, hexc(0x141210), hexc(0x141210))
	m.GlowDot(hexc(0xffb050).Scale(0.6), fr.P(0, -0.08, eh*0.35), 0.03)
	switch st.K {
	case flgSDwarf:
		m.SetMat(MatCut)
		a := ew/2 + 0.06
		m.Extrude(fr, [][2]float64{{-a - 0.06, 0}, {-a + 0.04, 0}, {-a + 0.04, eh * 0.8}, {-ew * 0.28, eh + 0.03}, {ew * 0.28, eh + 0.03}, {a - 0.04, eh * 0.8}, {a - 0.04, 0}, {a + 0.06, 0}, {a + 0.06, eh * 0.86}, {ew * 0.34, eh + 0.12}, {-ew * 0.34, eh + 0.12}, {-a - 0.06, eh * 0.86}}, 0, 0.08, 0.01, st.Wall, st.Wall2)
		pltrRunes(b, fr.At(0, 0.08, 0), ew*0.6, eh+0.07, 3)
		for _, s := range []float64{-1, 1} {
			b.Brazier(ex+s*(ew/2+0.16), ey+0.1, z, 0.06)
		}
	default:
		m.SetMat(MatPlank)
		for _, s := range []float64{-1, 1} {
			m.ExtrudeZ(b.W.At(ex+s*(ew/2+0.02), ey+0.02, 0), secOctC(0.055, 0.055, 0.014), z, z+eh+0.02, 0.006, st.Wood, st.Wood)
			m.Rod(v3(ex+s*(ew/2+0.02), ey+0.03, z+eh*0.75), v3(ex+s*(ew/2-0.06), ey+0.03, z+eh+0.03), 0.012, 0.012, 4, st.Wood.Scale(0.9))
		}
		m.BevelBox(b.W.At(ex, ey+0.02, z+eh+0.05), ew/2+0.08, 0.04, 0.035, 0.008, st.Wood, st.Wood.Scale(1.1))
		m.SetMat(MatMetal)
		m.Rod(v3(ex+0.06, ey+0.05, z+eh+0.02), v3(ex+0.06, ey+0.05, z+eh-0.05), 0.004, 0.004, 4, hexc(0x333333))
		m.GlowDot(hexc(0xffc070), v3(ex+0.06, ey+0.06, z+eh-0.06), 0.022)
		m.SetMat(MatBark)
		for _, s := range []float64{-1, 1} {
			x0 := ex + s*(ew/2+0.06)
			x1 := ex + s*(ew/2+0.34)
			for r := 0; r < 3; r++ {
				m.LatheAxis(v3(math.Min(x0, x1), ey-0.02-0.03*float64(r), z+0.035+0.06*float64(r)), v3(1, 0, 0), math.Abs(x1-x0), [][2]float64{{0, 0.03}, {1, 0.028}}, 6, hexc(0x5a4632).Scale(0.9+0.05*float64(r)), true)
			}
			m.SetMat(MatPlank)
			m.ExtrudeZ(b.W.At((x0+x1)/2, ey+0.015, 0), secOctC(0.03, 0.03, 0.008), z, z+0.2, 0.004, st.Wood, st.Wood)
			m.SetMat(MatBark)
		}
	}
	m.SetMat(MatMetal)
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(ex+s*0.055, ey-0.05, z+0.01), v3(ex+s*0.055, S*0.96, z+0.01), 0.007, 0.007, 4, hexc(0x55585a))
	}
	m.SetMat(MatPlank)
	for i := 0; i < 6; i++ {
		m.BevelBox(b.W.At(ex, ey+0.02+float64(i)*0.05, z+0.004), 0.09, 0.013, 0.005, 0, st.Wood, st.Wood)
	}
	oreCart := func(p V3, ore RGB) {
		cf := b.W.At(p.X, p.Y, p.Z+0.065)
		m.SetMat(MatPlank)
		m.Extrude(Frame{cf.O, v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.09, 0}, {0.09, 0}, {0.115, 0.09}, {-0.115, 0.09}}, -0.07, 0.07, 0.006, st.Wood, st.Wood.Scale(1.1))
		m.SetMat(MatMetal)
		m.Groove(cf.P(-0.075, 0.1, 0.06), cf.P(0.075, 0.1, 0.06), v3(0, 1, 0), 0.01, hexc(0x4a4a4a))
		m.SetMat(MatRock)
		m.LoftF(cf.At(0, 0, 0.09).Pitch(math.Pi/2), []float64{0, 0.035}, [][][2]float64{flgIrr(0.09, 0.06, 6, p.X, 0.2), flgIrr(0.035, 0.025, 6, p.Y, 0.2)}, ore, true)
		m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			for _, d := range []float64{-0.055, 0.055} {
				m.Wheel(Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, cf.O.Add(v3(s*0.075, d, -0.03)), 0.032, 0.014, 8, hexc(0x4a4a4a), hexc(0x2a2a2a))
			}
		}
	}
	oreCart(v3(ex, S*0.86, z), hexc(0x8a7a5a))
	if b.A >= 2 {
		oreCart(v3(ex, ey+0.05, z), ternRGB(st.K == flgSDwarf, st.Gold.Scale(0.8), hexc(0x9a8a6a)))
	}
	hx, hy := S*0.8, S*0.62
	th := S * (0.42 + 0.04*b.A)
	m.SetMat(MatPlank)
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		flgBeam(m, v3(hx+q[0]*0.1, hy+q[1]*0.1, z), v3(hx+q[0]*0.05, hy+q[1]*0.05, z+th), 0.03, st.Wood)
	}
	for _, zz := range []float64{0.3, 0.62} {
		k := 0.1 - 0.05*zz
		for _, e := range [][4]float64{{-1, -1, 1, -1}, {1, -1, 1, 1}, {1, 1, -1, 1}, {-1, 1, -1, -1}} {
			flgBeam(m, v3(hx+e[0]*k, hy+e[1]*k, z+th*zz), v3(hx+e[2]*k, hy+e[3]*k, z+th*zz), 0.02, st.Wood.Scale(0.9))
		}
	}
	flgBeam(m, v3(hx-0.1, hy+0.1, z), v3(hx+0.075, hy+0.075, z+th*0.62), 0.016, st.Wood.Scale(0.85))
	m.ExtrudeZ(b.W, flgRect(hx-0.07, hy-0.07, hx+0.07, hy+0.07), z+th, z+th+0.02, 0.004, st.Wood, st.Wood.Scale(1.1))
	m.SetMat(MatPlank)
	fva := v3(hx, hy, z+th+0.1)
	m.Wheel(Frame{v3(0, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, fva, 0.08, 0.02, 10, st.Wood.Scale(0.85), hexc(0x4a4a4a))
	for _, s := range []float64{-1, 1} {
		flgBeam(m, v3(hx+s*0.05, hy, z+th+0.02), v3(hx, hy, z+th+0.1), 0.014, st.Wood)
	}
	m.SetMat(MatFlat)
	m.Rod(fva.Add(v3(0, 0.08, 0)), v3(hx, hy+0.08, z+0.12), 0.003, 0.003, 3, hexc(0xb6a47c))
	m.SetMat(MatPlank)
	m.Extrude(FrameAlong(v3(hx-0.04, hy-0.04, z+th*0.62), v3(hx-0.24, hy+0.2, z+0.14), v3(0, 0, 1)), [][2]float64{{-0.035, 0}, {0.035, 0}, {0.045, 0.04}, {-0.045, 0.04}}, 0, 0.36, 0.003, st.Wood.Scale(0.9), st.Wood)
	m.SetMat(MatPlank)
	m.ExtrudeZ(b.W, flgRect(hx-0.32, hy+0.18, hx-0.16, hy+0.3), z, z+0.12, 0.006, st.Wood, st.Wood.Scale(1.1))
	m.SetMat(MatRock)
	m.LoftF(b.W.At(hx-0.24, hy+0.24, z+0.12).Pitch(math.Pi/2), []float64{0, 0.04}, [][][2]float64{flgIrr(0.07, 0.05, 6, 3, 0.2), flgIrr(0.03, 0.02, 6, 4, 0.2)}, hexc(0x9a8a6a), true)
	if b.A >= 2 {
		m.SetMat(st.RoofM)
		m.Extrude(Frame{v3(hx, hy, z+th+0.2), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.11, 0}, {0, 0.07}, {0.11, 0}, {0.11, 0.016}, {0, 0.086}, {-0.11, 0.016}}, -0.1, 0.1, 0.004, st.Roof2, st.Roof)
		for _, s := range []float64{-1, 1} {
			m.SetMat(MatPlank)
			m.Rod(v3(hx+s*0.08, hy, z+th+0.02), v3(hx+s*0.08, hy, z+th+0.2), 0.008, 0.008, 4, st.Wood)
		}
	}
	m.SetMat(MatPlank)
	for i := 0; i < 3; i++ {
		x := S*0.12 + float64(i)*0.06
		flgAxe(m, v3(x, S*0.68, z+0.02), v3(0.05, 0.25, 1).Norm(), 0.22, 0.1, 0.55, 3, flgIron, st.Wood, flgIron)
	}
	if b.A >= 1 {
		pltrHouseMass(b, S*0.06, S*0.76, S*0.3, S*0.94, z, S*0.11, S*0.07, true, 0.5, b.A >= 2)
	}
	if b.A >= 3 {
		m.SetMat(MatRock)
		for i, q := range [][2]float64{{0.62, 0.9}, {0.7, 0.82}} {
			m.LoftF(b.W.At(S*q[0], S*q[1], z).Pitch(math.Pi/2), []float64{0, 0.07, 0.11}, [][][2]float64{flgIrr(0.1, 0.09, 7, float64(i), 0.25), flgIrr(0.06, 0.05, 7, float64(i)+1, 0.25), flgIrr(0.015, 0.015, 7, 2, 0.1)}, ternRGB(i == 0, hexc(0xb0a070), hexc(0x8a8680)), true)
		}
		b.Banner(S*0.94, S*0.4, z, S*0.32)
	}
}

func pltrLumber(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	x0, y0, x1, y1 := S*0.08, S*0.1, S*0.5, S*0.46
	h := S * (0.2 + 0.015*b.A)
	b.Block(x0, y0, x1, y0+0.1, z, z+h)
	b.Block(x0, y0, x0+0.1, y1, z, z+h)
	for _, q := range [][2]float64{{x1, y1}, {x1, (y0 + y1) / 2}, {(x0 + x1) / 2, y1}} {
		if st.K == flgSHrs || st.K == flgSElf {
			m.SetMat(MatPlank)
			m.ExtrudeZ(b.W.At(q[0], q[1], 0), secOctC(0.055, 0.055, 0.014), z, z+h, 0.006, st.Wood, st.Wood)
			m.Rod(v3(q[0], q[1], z+h*0.75), v3(q[0]-0.07, q[1], z+h), 0.01, 0.01, 4, st.Wood.Scale(0.9))
		} else {
			b.Column(q[0], q[1], z, z+h, 0.024)
		}
	}
	pltrRoof(b, x0-0.02, y0-0.02, x1+0.02, y1+0.02, z+h, S*0.13, true)
	m.SetMat(MatPlank)
	m.ExtrudeZ(b.W, flgRect(x0+0.14, y0+0.14, x1-0.08, y0+0.24), z, z+0.09, 0.005, st.Wood, st.Wood.Scale(1.15))
	pltrPlanks(b, (x0+x1)/2+0.02, y0+0.32, z, 0.28, 2, true)
	sx, sy := S*0.66, S*0.3
	m.SetMat(MatFlat)
	m.ExtrudeZ(b.W, flgRect(sx-0.06, sy-0.2, sx+0.06, sy+0.2), z-0.002, z+0.003, 0, hexc(0x2a2018), hexc(0x2a2018))
	m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		m.ExtrudeZ(b.W.At(sx, sy+s*0.16, 0), secOctC(0.04, 0.04, 0.01), z, z+0.36, 0.004, st.Wood, st.Wood)
	}
	m.BevelBox(b.W.At(sx, sy, z+0.37), 0.03, 0.2, 0.025, 0.006, st.Wood, st.Wood.Scale(1.1))
	m.SetMat(MatMetal)
	m.Extrude(Frame{v3(sx, sy, z+0.05), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.012, 0}, {0.012, 0}, {0.012, 0.3}, {-0.012, 0.3}}, -0.003, 0.003, 0, flgSteel, flgSteel)
	m.SetMat(MatBark)
	m.LatheAxis(v3(sx-0.2, sy, z+0.12), v3(1, 0, 0), 0.4, [][2]float64{{0, 0.055}, {1, 0.05}}, 8, hexc(0x6a5038), true)
	m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(sx+s*0.14, sy-0.1, z), v3(sx+s*0.14, sy, z+0.07), 0.012, 0.012, 4, st.Wood)
		m.Rod(v3(sx+s*0.14, sy+0.1, z), v3(sx+s*0.14, sy, z+0.07), 0.012, 0.012, 4, st.Wood)
	}
	for i := 0; i < 6; i++ {
		row := []int{0, 0, 0, 1, 1, 2}[i]
		col := []float64{0, 1, 2, 0.5, 1.5, 1}[i]
		yy := S*0.62 + col*0.1
		zz := z + 0.05 + float64(row)*0.085
		m.SetMat(MatBark)
		m.LoftF(Frame{v3(S*0.1, yy, zz), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, []float64{0, S * 0.42}, [][][2]float64{flgIrr(0.05, 0.05, 7, float64(i), 0.08), flgIrr(0.048, 0.048, 7, float64(i)+1, 0.08)}, hexc(0x5a4632).Scale(0.95+0.03*float64(i%3)), false)
		m.SetMat(MatPlank)
		m.ExtrudeZ(Frame{v3(S*0.1+S*0.42, yy, zz), v3(0, 1, 0), v3(0, 0, 1), v3(1, 0, 0)}, flgPoly(0.046, 7, 0.3), -0.002, 0.002, 0, hexc(0xc8a878), hexc(0xc8a878))
		m.SetMat(MatFlat)
		m.ExtrudeZ(Frame{v3(S*0.1+S*0.42, yy, zz), v3(0, 1, 0), v3(0, 0, 1), v3(1, 0, 0)}, flgPoly(0.022, 7, 0.1), 0.002, 0.004, 0, hexc(0xa08058), hexc(0xa08058))
	}
	m.SetMat(MatPlank)
	for _, x := range []float64{S * 0.14, S * 0.48} {
		for _, s := range []float64{-1, 1} {
			p := v3(x, S*0.72+s*0.16, z)
			m.Rod(p, p.Add(v3(0, 0, 0.18)), 0.012, 0.01, 4, st.Wood)
		}
	}
	pltrPlanks(b, S*0.78, S*0.62, z, 0.3, 3+int(b.A/2), false)
	pltrStump(b, S*0.86, S*0.88, z, 0.06)
	flgAxe(m, v3(S*0.86, S*0.88, z+0.08), v3(0.3, 0.1, 1).Norm(), 0.2, 0.05, 0.5, 0, flgSteel, st.Wood, st.Gold)
	pltrStump(b, S*0.64, S*0.9, z, 0.045)
	if b.A >= 1 {
		m.SetMat(MatPlank)
		for _, s := range []float64{-1, 1} {
			m.BevelBox(b.W.At(S*0.62+s*0.06, S*0.52, z+0.015), 0.012, 0.12, 0.015, 0.004, st.Wood, st.Wood)
		}
		m.SetMat(MatBark)
		m.LatheAxis(v3(S*0.62, S*0.4, z+0.06), v3(0, 1, 0), 0.24, [][2]float64{{0, 0.04}, {1, 0.038}}, 7, hexc(0x6a5038), true)
	}
	if b.A >= 2 {
		dx0, dy0, dx1, dy1 := S*0.56, S*0.06, S*0.94, S*0.16
		for _, q := range [][2]float64{{dx0, dy0}, {dx1, dy0}, {dx0, dy1}, {dx1, dy1}} {
			m.SetMat(MatPlank)
			m.ExtrudeZ(b.W.At(q[0], q[1], 0), secOctC(0.035, 0.035, 0.009), z, z+S*0.16, 0.004, st.Wood, st.Wood)
		}
		pltrRoof(b, dx0-0.02, dy0-0.02, dx1+0.02, dy1+0.02, z+S*0.16, S*0.06, true)
		pltrPlanks(b, (dx0+dx1)/2, (dy0+dy1)/2, z, dx1-dx0-0.06, 4, true)
	}
	if b.A >= 3 {
		p := v3(S*0.92, S*0.42, z)
		m.SetMat(MatPlank)
		flgBeam(m, p, p.Add(v3(0, 0, S*0.44)), 0.045, st.Wood)
		flgBeam(m, p.Add(v3(0, 0, S*0.4)), p.Add(v3(-S*0.28, 0.0, S*0.5)), 0.035, st.Wood.Scale(0.9))
		flgBeam(m, p.Add(v3(0, 0, S*0.2)), p.Add(v3(-S*0.14, 0, S*0.44)), 0.025, st.Wood.Scale(0.85))
		m.SetMat(MatFlat)
		m.Rod(p.Add(v3(-S*0.27, 0, S*0.49)), p.Add(v3(-S*0.27, 0, 0.2)), 0.004, 0.004, 3, hexc(0xb6a47c))
		m.SetMat(MatBark)
		m.LatheAxis(p.Add(v3(-S*0.27-0.12, 0, 0.17)), v3(1, 0, 0), 0.24, [][2]float64{{0, 0.035}, {1, 0.033}}, 7, hexc(0x6a5038), true)
		b.Banner(S*0.06, S*0.94, z, S*0.32)
	}
}

func pltrDefTower(b *flgBB, kind int) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	cx, cy := S/2, S/2
	r := S * ternF(kind == 0, 0.17, 0.22)
	if S >= 1.9 && kind == 0 {
		r = S * 0.14
	}
	zp := b.Plinth(cx-r-0.12, cy-r-0.12, cx+r+0.12, cy+r+0.12, z, 0.06)
	h := S * (ternF(kind == 0, 0.62, 0.5) + 0.04*b.A)
	if st.K == flgSElf {
		h *= 1.12
	}
	sq := kind == 0 && (st.K == flgSTln || st.K == flgSDwarf)
	var top float64
	if sq {
		b.Block(cx-r, cy-r, cx+r, cy+r, zp, zp+h)
		top = zp + h
		for side := 0; side < 2; side++ {
			for _, zz := range []float64{0.3, 0.62} {
				b.Opening(b.faceFrame(cx-r, cy-r, cx+r, cy+r, side, 0.5, zp+h*zz), r*0.2, h*0.16, 4, false, b.A >= 2 && zz > 0.5)
			}
		}
	} else {
		top = b.Tower(cx, cy, zp, r, h, -1)
	}
	b.Door(Frame{v3(cx, cy+r*ternF(sq, 1, 0.98), zp), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, r*0.5, h*0.22)
	m.SetMat(MatCut)
	pr := r * 1.32
	if sq {
		for side := 0; side < 2; side++ {
			for i := 0; i < 5; i++ {
				f := b.faceFrame(cx-r, cy-r, cx+r, cy+r, side, (float64(i)+0.5)/5, top-0.02)
				m.Extrude(f, [][2]float64{{-0.016, -0.07}, {0.016, -0.07}, {0.016, 0}, {-0.016, 0}}, -0.01, 0.06, 0.004, st.Trim, st.Wall2)
			}
		}
		m.ExtrudeZ(b.W, flgRect(cx-pr, cy-pr, cx+pr, cy+pr), top, top+0.035, 0.006, st.Trim, st.Wall.Scale(0.85))
		b.MerlonRect(cx-pr+0.02, cy-pr+0.02, cx+pr-0.02, cy+pr-0.02, top+0.035, 0.04, 0.09)
	} else {
		dltgCorbels(b, cx, cy, top-0.02, r*0.98, 12)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(pr, 12, 0), top, top+0.035, 0.006, st.Trim, st.Wall.Scale(0.85))
		pp := b.shift(flgPoly(pr*0.96, 12, 0), cx, cy)
		for i := range pp {
			j := (i + 1) % len(pp)
			mid := v3((pp[i][0]+pp[j][0])/2-cx, (pp[i][1]+pp[j][1])/2-cy, 0)
			if mid.X+mid.Y < -0.3*pr && i%2 == 1 {
				continue
			}
			b.Merlons(v3(pp[i][0], pp[i][1], top+0.035), v3(pp[j][0], pp[j][1], top+0.035), 0.035, 0.085)
		}
	}
	tz := top + 0.035
	switch kind {
	case 0:
		for _, q := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
			b.Column(cx+q[0]*pr*0.7, cy+q[1]*pr*0.7, tz, tz+S*0.2, 0.01)
		}
		switch st.K {
		case flgSElf, flgSTrn:
			b.Spire(cx, cy, tz+S*0.2, pr*1.02, S*0.32, 8)
		default:
			b.HipRoof(cx-pr*0.85, cy-pr*0.85, cx+pr*0.85, cy+pr*0.85, tz+S*0.2, S*0.14, 0.04)
		}
		m.SetMat(MatPlank)
		for _, q := range [][2]float64{{0.4, 0.2}, {-0.3, 0.45}} {
			p := v3(cx+q[0]*pr, cy+q[1]*pr, tz)
			m.ExtrudeZ(b.W.At(p.X, p.Y, 0), secOctC(0.05, 0.05, 0.015), tz, tz+0.07, 0.004, st.Cloth, st.Cloth)
			m.Lathe(p.X, p.Y, tz+0.07, 0.04, [][2]float64{{0, 0.022}, {0.6, 0.024}, {1, 0.01}}, 6, ternRGB(st.K == flgSDwarf, hexc(0x8a8e92), hexc(0xd0b090)), true)
			m.Rod(p.Add(v3(0.04, 0.02, 0.0)), p.Add(v3(0.04, 0.02, 0.14)), 0.004, 0.004, 3, st.Wood)
		}
	case 1:
		p := v3(cx, cy, tz)
		m.SetMat(MatPlank)
		m.BevelBox(b.W.At(cx, cy, tz+0.02), 0.14, 0.1, 0.02, 0.005, st.Wood, st.Wood.Scale(1.1))
		for _, s := range []float64{-1, 1} {
			m.Rod(p.Add(v3(-0.13, s*0.08, 0.04)), p.Add(v3(0, s*0.08, 0.24)), 0.016, 0.013, 5, st.Wood)
			m.Rod(p.Add(v3(0.13, s*0.08, 0.04)), p.Add(v3(0, s*0.08, 0.24)), 0.016, 0.013, 5, st.Wood)
		}
		m.Rod(p.Add(v3(0, -0.1, 0.24)), p.Add(v3(0, 0.1, 0.24)), 0.015, 0.015, 5, st.Wood)
		m.Rod(p.Add(v3(0.12, 0.05, 0.14)), p.Add(v3(-0.12, -0.2, 0.46)), 0.02, 0.011, 5, st.Wood.Scale(0.9))
		m.SetMat(MatMetal)
		m.BevelBox(Frame{p.Add(v3(0.12, 0.06, 0.1)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.055, 0.055, 0.055, 0.01, flgIron, flgIron)
		m.SetMat(MatRock)
		m.ExtrudeZ(b.W.At(p.X-0.12, p.Y-0.22, 0), flgIrr(0.035, 0.035, 6, 1, 0.2), p.Z+0.44, p.Z+0.5, 0.012, hexc(0x8a867e), hexc(0x9a968e))
		for i := 0; i < 4; i++ {
			q := v3(cx+pr*0.6+0.03*float64(i%2), cy-pr*0.5+0.04*float64(i/2), tz)
			m.ExtrudeZ(b.W.At(q.X, q.Y, 0), flgIrr(0.03, 0.03, 6, float64(i), 0.2), tz, tz+0.05, 0.01, hexc(0x8a867e), hexc(0x9a968e))
		}
	default:
		p := v3(cx, cy, tz+0.04)
		fw := v3(0.4, 1, 0.2).Norm()
		side := v3(-1, 0.4, 0).Norm()
		m.SetMat(MatPlank)
		m.Lathe(p.X, p.Y, tz, 0.05, [][2]float64{{0, 0.09}, {1, 0.07}}, 8, st.Wood, true)
		m.BevelBox(Frame{p.Add(v3(0.02, 0.05, 0.06)), fw, side, v3(0, 0, 1)}, 0.24, 0.035, 0.03, 0.008, st.Wood, st.Wood.Scale(1.1))
		arm0 := p.Add(fw.Mul(0.2)).Add(v3(0, 0, 0.07))
		for _, s := range []float64{-1, 1} {
			m.SetMat(MatMetal)
			m.Rod(arm0, arm0.Add(side.Mul(s*0.22)).Add(fw.Mul(-0.06)), 0.018, 0.009, 5, flgIron)
			m.SetMat(MatFlat)
			m.Rod(arm0.Add(side.Mul(s*0.22)).Add(fw.Mul(-0.06)), p.Add(fw.Mul(-0.15)).Add(v3(0, 0, 0.08)), 0.003, 0.003, 3, hexc(0xd8d0c0))
		}
		m.SetMat(MatPlank)
		m.LatheAxis(p.Add(fw.Mul(-0.2)).Add(side.Mul(-0.06)).Add(v3(0, 0, 0.06)), side, 0.12, [][2]float64{{0, 0.025}, {1, 0.025}}, 8, st.Wood.Scale(0.85), true)
		flgArrow(m, p.Add(fw.Mul(-0.15)).Add(v3(0, 0, 0.1)), p.Add(fw.Mul(0.3)).Add(v3(0, 0, 0.1)), hexc(0xe0e0e0))
		dtBCrate(m, dtBPalStone(b.c, st.Roof), cx-pr*0.55, cy+pr*0.45, tz, 0.08, 0.4, st.Wood)
	}
	if b.A >= 1 {
		f := Frame{v3(cx+r*0.99, cy, top-0.1), v3(0, -1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		if !sq {
			f = Frame{v3(cx+r*0.7, cy+r*0.7, top-0.1), v3(0.707, -0.707, 0), v3(0.707, 0.707, 0), v3(0, 0, 1)}
		}
		b.WallBanner(f, r*0.5, h*0.3)
	}
	if b.A >= 2 {
		for _, s := range []float64{-1, 1} {
			b.Brazier(cx+s*r*0.85, cy+r+0.08, zp, 0.04)
		}
	}
	if b.A >= 3 {
		b.Banner(cx-pr*0.7, cy-pr*0.7, tz, S*0.32)
	}
}

func pltrWard(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	cx, cy := S*0.5, S*0.5
	m.SetMat(MatCut)
	for i, k := range []float64{0.46, 0.41, 0.34} {
		zz := z + 0.03*float64(i)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(S*k, 16, 0), zz, zz+0.03, 0.006, st.Wall.Scale(0.8+0.06*float64(i)), st.Wall.Scale(0.88+0.05*float64(i)))
	}
	zt := z + 0.09
	m.SetMat(MatFlat)
	for i := 0; i < 16; i++ {
		a := float64(i) / 16 * 2 * math.Pi
		m.Groove(v3(cx+math.Cos(a)*S*0.12, cy+math.Sin(a)*S*0.12, zt+0.001), v3(cx+math.Cos(a)*S*0.33, cy+math.Sin(a)*S*0.33, zt+0.001), v3(0, 0, 1), 0.006, st.Wall.Scale(0.65))
	}
	b.Steps(cx, cy+S*0.34, S*0.2, z, zt, 3, 1)
	for ri, rr := range [][2]float64{{0.17, 0.2}, {0.27, 0.29}} {
		n := 16
		for i := 0; i < n; i++ {
			a0 := float64(i) / float64(n) * 2 * math.Pi
			a1 := a0 + 2*math.Pi/float64(n)*ternF(ri == 0, 0.8, 0.55)
			r0, r1 := S*rr[0], S*rr[1]
			m.Glow(st.Glow.Scale(0.55+0.15*float64(ri)), v3(cx+math.Cos(a0)*r0, cy+math.Sin(a0)*r0, zt+0.002), v3(cx+math.Cos(a1)*r0, cy+math.Sin(a1)*r0, zt+0.002), v3(cx+math.Cos(a1)*r1, cy+math.Sin(a1)*r1, zt+0.002), v3(cx+math.Cos(a0)*r1, cy+math.Sin(a0)*r1, zt+0.002))
		}
	}
	ns := 4 + min(2, int(b.A))
	for i := 0; i < ns; i++ {
		a := float64(i)/float64(ns)*2*math.Pi + math.Pi/4
		p := v3(cx+math.Cos(a)*S*0.36, cy+math.Sin(a)*S*0.36, zt-0.03)
		out := v3(math.Cos(a), math.Sin(a), 0)
		f := Frame{p, v3(-out.Y, out.X, 0), out.Mul(-1), v3(0, 0, 1)}
		var prof [][2]float64
		sh := S * (0.34 + 0.03*b.A)
		switch st.K {
		case flgSElf:
			prof = flgOpenProf(1, S*0.13, sh)
		case flgSDwarf:
			prof = [][2]float64{{-S * 0.09, 0}, {S * 0.09, 0}, {S * 0.075, sh * 0.8}, {S * 0.04, sh}, {-S * 0.04, sh}, {-S * 0.075, sh * 0.8}}
		default:
			prof = [][2]float64{{-S * 0.08, 0}, {S * 0.08, 0}, {S * 0.07, sh * 0.78}, {S * 0.035, sh}, {-S * 0.025, sh * 1.02}, {-S * 0.065, sh * 0.82}}
		}
		m.SetMat(MatCut)
		m.ExtrudeZ(Frame{p, f.X, f.Y, f.Z}, flgRect(-S*0.11, -0.08, S*0.11, 0.08), 0, 0.05, 0.01, st.Trim, st.Wall2)
		m.SetMat(st.WallM)
		m.Extrude(f.At(0, 0, 0.05), prof, -0.05, 0.05, 0.012, st.Wall, st.Wall2)
		g := f.At(0, -0.051, 0.05+sh*0.55)
		gg := Frame{g.O, g.X.Mul(-1), g.Y.Mul(-1), g.Z}
		flgEmblem(m, gg, st.Emb, S*0.09, st.Glow)
		m.SetMat(MatFlat)
		for _, s := range []float64{-1, 1} {
			m.Groove(gg.P(s*S*0.055, 0.001, -sh*0.5), gg.P(s*S*0.05, 0.001, sh*0.2), gg.Y, 0.006, st.Wall.Scale(0.6))
		}
		m.Glow(st.Glow.Scale(0.7), gg.P(-0.01, 0.001, -sh*0.45), gg.P(0.01, 0.001, -sh*0.45), gg.P(0.01, 0.001, -sh*0.2), gg.P(-0.01, 0.001, -sh*0.2))
		m.GlowDot(st.Glow, f.P(0, 0, 0.05+sh+0.04), S*0.025)
	}
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(S*0.1, 8, math.Pi/8), zt, zt+0.05, 0.008, st.Trim, st.Wall2)
	m.Lathe(cx, cy, zt+0.05, S*0.16, [][2]float64{{0, 0.07}, {0.2, 0.05}, {0.75, 0.045}, {1, 0.08}}, 8, st.Wall2, true)
	tz := zt + 0.05 + S*0.16
	switch st.K {
	case flgSTln:
		m.SetMat(MatBark)
		for i := 0; i < 5; i++ {
			a := float64(i)/5*2*math.Pi + 0.3
			flgBranch(m, v3(cx, cy, tz+S*0.06), v3(cx+math.Cos(a)*S*0.08, cy+math.Sin(a)*S*0.08, tz+S*0.16), 0.012, 0.004, float64(i), hexc(0xd8d4c8))
		}
		flgBranch(m, v3(cx, cy, tz), v3(cx, cy, tz+S*0.14), 0.02, 0.01, 1, hexc(0xd8d4c8))
		m.SetMat(MatLeaf)
		for i := 0; i < 5; i++ {
			a := float64(i)/5*2*math.Pi + 0.3
			flgTuft(m, v3(cx+math.Cos(a)*S*0.08, cy+math.Sin(a)*S*0.08, tz+S*0.17), S*0.035, float64(i), hexc(0xe8ecf0))
		}
		m.GlowDot(st.Glow, v3(cx, cy, tz+S*0.2), S*0.05)
	case flgSDwarf:
		b.Brazier(cx, cy, tz, 0.08)
		flgRuneAt(m, Frame{v3(cx, cy+0.072, tz-S*0.08), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.04, st.Glow)
	default:
		m.SetMat(MatCrystal)
		m.LoftF(b.W.At(cx, cy, tz).Pitch(math.Pi/2), []float64{0, S * 0.08, S * 0.18}, [][][2]float64{flgPoly(0.035, 6, 0), flgPoly(0.055, 6, 0.3), flgPoly(0.005, 6, 0)}, st.Glow, true)
		m.GlowDot(st.Glow, v3(cx, cy, tz+S*0.1), S*0.06)
		if b.A >= 2 {
			for i := 0; i < 3; i++ {
				a := float64(i)/3*2*math.Pi + 0.5
				q := v3(cx+math.Cos(a)*S*0.1, cy+math.Sin(a)*S*0.1, tz+S*0.14)
				m.LoftF(b.W.At(q.X, q.Y, q.Z).Pitch(math.Pi/2), []float64{0, 0.025, 0.05}, [][][2]float64{flgPoly(0.002, 4, 0), flgPoly(0.015, 4, 0), flgPoly(0.002, 4, 0)}, st.Glow, true)
			}
		}
	}
	for _, a := range []float64{0.35, 1.2, 1.95} {
		p := v3(cx+math.Cos(a)*S*0.44, cy+math.Sin(a)*S*0.44, z)
		m.SetMat(MatMetal)
		m.Rod(p, p.Add(v3(0, 0, 0.18)), 0.01, 0.007, 5, st.Gold.Scale(0.8))
		m.GlowDot(st.Glow, p.Add(v3(0, 0, 0.2)), 0.025)
	}
}

func pltrMageTower(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.03)
	cx, cy := S*0.5, S*0.46
	r := S * 0.13
	zp := b.Plinth(cx-r-0.12, cy-r-0.12, cx+r+0.12, cy+r+0.12, z, 0.07)
	b.Steps(cx, cy+r+0.12, r*1.2, z, zp, 3, 1)
	h := S * (0.66 + 0.05*b.A)
	top := b.Tower(cx, cy, zp, r, h, -1)
	b.Door(Frame{v3(cx, cy+r*0.98, zp), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, r*0.55, h*0.16)
	for _, a := range []float64{math.Pi / 2, 0} {
		o := v3(math.Cos(a), math.Sin(a), 0)
		f := Frame{v3(cx, cy, zp+h*0.52).Add(o.Mul(r * 0.97)), v3(-o.Y, o.X, 0), o, v3(0, 0, 1)}
		b.Opening(f, r*0.38, h*0.14, b.winKind(), false, true)
	}
	bz := zp + h*0.72
	dltgCorbels(b, cx, cy, bz, r*0.98, 10)
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(r*1.4, 12, 0), bz, bz+0.025, 0.005, st.Trim, st.Wall.Scale(0.88))
	m.SetMat(MatMetal)
	pts := flgPoly(r*1.36, 12, 0)
	for i := range pts {
		j := (i + 1) % len(pts)
		a, c := v3(cx+pts[i][0], cy+pts[i][1], bz+0.025), v3(cx+pts[j][0], cy+pts[j][1], bz+0.025)
		if (a.X-cx)+(a.Y-cy) < -r*0.6 {
			continue
		}
		m.Rod(a, a.Add(v3(0, 0, 0.06)), 0.005, 0.005, 3, st.Gold.Scale(0.8))
		m.Rod(a.Add(v3(0, 0, 0.06)), c.Add(v3(0, 0, 0.06)), 0.005, 0.005, 3, st.Gold.Scale(0.8))
	}
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(r*1.18, 8, math.Pi/8), top, top+0.03, 0.006, st.Trim, st.Wall2)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		b.Column(cx+math.Cos(a)*r*0.95, cy+math.Sin(a)*r*0.95, top+0.03, top+S*0.2, 0.011)
	}
	m.SetMat(MatCut)
	m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(r*1.2, 8, math.Pi/8), top+S*0.2, top+S*0.2+0.03, 0.006, st.Trim, st.Gold)
	b.Spire(cx, cy, top+S*0.2+0.03, r*1.12, S*ternF(st.K == flgSElf, 0.34, 0.24), 8)
	orb := hexc(0x9ac8ff)
	if st.K == flgSDwarf {
		orb = hexc(0xffb050)
	}
	oz := top + 0.03 + S*0.09
	m.SetMat(MatCut)
	m.Lathe(cx, cy, top+0.03, S*0.04, [][2]float64{{0, 0.04}, {1, 0.025}}, 8, st.Gold, true)
	if st.K == flgSTrn {
		m.SetMat(MatCrystal)
		m.Sphere(cx, cy, oz, S*0.045, 8, hexc(0x30384a))
		m.GlowDot(hexc(0xc04020), v3(cx, cy+S*0.03, oz+0.01), S*0.022)
	} else {
		m.GlowDot(orb, v3(cx, cy, oz), S*0.065)
	}
	if b.A >= 1 {
		pltrHouseMass(b, S*0.66, S*0.6, S*0.92, S*0.88, z, S*0.15, S*0.09, false, 0.5, true)
	}
	if b.A >= 2 {
		for i := 0; i < 3; i++ {
			a := float64(i)/3*2*math.Pi + 0.8
			q := v3(cx+math.Cos(a)*r*1.8, cy+math.Sin(a)*r*1.8, top-0.05+0.04*float64(i))
			m.GlowDot(orb.Scale(0.9), q, S*0.022)
		}
		b.Banner(S*0.14, S*0.86, z, S*0.32)
	}
	if b.A >= 3 {
		t2 := b.Tower(S*0.2, S*0.2, z, S*0.06, S*0.36, 1)
		_ = t2
	}
}

func pltrAmonSul(b *flgBB) {
	S, st, m := b.S, b.st, b.m
	z := b.Ground(0.06)
	cx, cy := S*0.5, S*0.46
	grass := hexc(0x6a7a4a)
	m.SetMat(MatGround)
	m.LoftF(b.W.At(cx, cy, z).Pitch(math.Pi/2), []float64{0, S * 0.08, S * 0.16, S * 0.24, S * 0.28}, [][][2]float64{flgIrr(S*0.44, S*0.43, 16, 1, 0.07), flgIrr(S*0.4, S*0.38, 16, 2, 0.09), flgIrr(S*0.34, S*0.32, 16, 3, 0.09), flgIrr(S*0.28, S*0.27, 16, 4, 0.06), flgIrr(S*0.26, S*0.25, 16, 5, 0.04)}, grass, true)
	b.crags(cx, cy, z, S*0.4, S*0.38, S*0.22, 10+2*int(b.A), hexc(0x8a8a80))
	m.SetMat(MatFlat)
	for i, zz := range []float64{0.06, 0.13, 0.2} {
		rr := S * (0.41 - 0.065*float64(i))
		for k := 0; k < 10; k++ {
			a0 := float64(k)/10*2*math.Pi + 0.2*float64(i)
			a1 := a0 + 0.42
			if math.Cos((a0+a1)/2)+math.Sin((a0+a1)/2) < -0.5 {
				continue
			}
			m.Groove(v3(cx+math.Cos(a0)*rr, cy+math.Sin(a0)*rr, z+S*zz), v3(cx+math.Cos(a1)*rr, cy+math.Sin(a1)*rr, z+S*zz+0.01), v3(math.Cos(a0), math.Sin(a0), 0.4), 0.014, grass.Scale(0.78))
		}
	}
	hz := z + S*0.28
	b.arcWall(cx, cy, hz, S*0.24, S*0.07, 0, 2*math.Pi, 18, true)
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		b.Tower(cx+math.Cos(a)*S*0.24, cy+math.Sin(a)*S*0.24, hz, S*0.035, S*0.12+S*0.01*b.A, ternInt(i == 0 || b.A >= 2, 1, 0))
	}
	gx, gy := cx, cy+S*0.24
	b.Block(gx-S*0.06, gy-S*0.04, gx+S*0.06, gy+S*0.04, hz, hz+S*0.1)
	b.Gable(gx-S*0.06, gy-S*0.04, gx+S*0.06, gy+S*0.04, hz+S*0.1, S*0.05, 0.02, true)
	b.Door(b.faceFrame(gx-S*0.06, gy-S*0.04, gx+S*0.06, gy+S*0.04, 0, 0.5, hz), S*0.05, S*0.07)
	r := S * 0.11
	tz := hz
	for lv := 0; lv < 3; lv++ {
		lh := S * (0.13 + 0.01*b.A)
		rr := r * (1 - 0.1*float64(lv))
		top := b.Tower(cx, cy, tz, rr, lh, -1)
		for _, a := range []float64{math.Pi / 2, math.Pi / 4, 0} {
			o := v3(math.Cos(a), math.Sin(a), 0)
			f := Frame{v3(cx, cy, tz+lh*0.4).Add(o.Mul(rr * 0.97)), v3(-o.Y, o.X, 0), o, v3(0, 0, 1)}
			b.Opening(f, rr*0.3, lh*0.32, 0, false, b.A >= 1)
		}
		dltgCorbels(b, cx, cy, top-0.01, rr*0.98, 14)
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(cx, cy, 0), flgPoly(rr*1.18, 16, 0), top, top+0.025, 0.005, st.Trim, st.Wall2)
		if lv < 2 {
			b.towerCrown(cx, cy, top+0.025, rr*1.05)
		}
		tz = top + 0.025
	}
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		b.Column(cx+math.Cos(a)*r*0.72, cy+math.Sin(a)*r*0.72, tz, tz+S*0.08, 0.016)
	}
	m.SetMat(st.RoofM)
	b.spireRows(cx, cy, tz+S*0.08, S*0.14, [][2]float64{{0, r * 1.0}, {0.4, r * 0.75}, {0.8, r * 0.35}, {1, 0.005}}, 12, 6)
	m.SetMat(MatMetal)
	m.Rod(v3(cx, cy, tz+S*0.22), v3(cx, cy, tz+S*0.27), 0.012, 0.003, 5, st.Gold)
	m.SetMat(MatCrystal)
	m.Sphere(cx, cy, tz+S*0.04, S*0.028, 8, hexc(0x30384a))
	m.GlowDot(hexc(0xa8c8e8), v3(cx, cy, tz+S*0.04), S*0.02)
	if b.A >= 1 {
		x0, y0 := cx+S*0.1, cy+S*0.02
		b.Block(x0, y0, x0+S*0.09, y0+S*0.14, hz, hz+S*0.07)
		b.Gable(x0, y0, x0+S*0.09, y0+S*0.14, hz+S*0.07, S*0.04, 0.02, false)
		b.WinRow(x0, y0, x0+S*0.09, y0+S*0.14, 1, hz+S*0.025, 0.04, S*0.03, 2, true)
	}
	if b.A >= 3 {
		x0, y0 := cx-S*0.2, cy+S*0.02
		b.Block(x0, y0, x0+S*0.09, y0+S*0.12, hz, hz+S*0.07)
		b.Gable(x0, y0, x0+S*0.09, y0+S*0.12, hz+S*0.07, S*0.04, 0.02, false)
	}
	m.SetMat(MatCut)
	n := 12
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		a := 0.35 + 1.15*t
		rr := S * (0.43 - 0.17*t)
		px, py := cx+math.Cos(a)*rr, cy+math.Sin(a)*rr
		zz := z + S*0.28*t
		m.ExtrudeZ(b.W.At(px, py, 0).Yaw(a), flgRect(-S*0.035, -S*0.025, S*0.035, S*0.025), zz-0.02, zz+S*0.028, 0.004, st.Wall.Scale(0.88), st.Wall)
	}
	b.Banner(cx+S*0.13, cy+S*0.16, hz, S*0.18)
	b.Banner(cx-S*0.13, cy+S*0.16, hz, S*0.18)
	if b.A >= 2 {
		for _, s := range []float64{-1, 1} {
			b.Brazier(gx+s*S*0.09, gy+S*0.06, hz, 0.05)
		}
	}
}
