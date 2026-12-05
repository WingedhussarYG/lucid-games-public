package main

import (
	"math"
)

func lgHorns(b *fwbB, x, y, z, ang, s float64, col RGB) {
	ca, sa := math.Cos(ang), math.Sin(ang)
	b.m.SetMat(MatRock)
	for _, d := range []float64{-1, 1} {
		P := func(k, zz float64) V3 {
			return v3(x+ca*d*s*k, y+sa*d*s*k, z+s*zz)
		}
		fwbClaw(b.m, []V3{P(0.3, 0), P(0.9, 0.35), P(1, 0.9), P(0.62, 1.35)}, s*0.2, col)
	}
}

func lgPwrnode(b *fwbB, x, y, z, w, h, yaw float64, crystal bool) {
	m := b.m
	m.SetMat(MatRock)
	b.tier(x, y, yaw, [][4]float64{{z, w * 1.25, w * 1.25, w * 0.2}, {z + h*0.1, w, w, w * 0.18}, {z + h*0.86, w * 0.6, w * 0.6, w * 0.12}, {z + h, w * 0.74, w * 0.74, w * 0.14}}, b.stone)
	m.SetMat(MatMetal)
	for _, t := range []float64{0.3, 0.62} {
		k := 1 - 0.42*t
		b.tier(x, y, yaw, [][4]float64{{z + h*t, w * k * 1.06, w * k * 1.06, w * 0.18}, {z + h*(t+0.05), w * k * 1.04, w * k * 1.04, w * 0.18}}, b.metal)
	}
	for i := 0; i < 2; i++ {
		an := yaw + float64(i)*math.Pi/2
		k := w * 0.39
		b.slit(fwbWF(x+math.Cos(an)*k, y+math.Sin(an)*k, 0, an), 0, z+h*0.47, w*0.14, h*0.2, b.glow)
	}
	lgHorns(b, x, y, z+h*0.97, yaw+math.Pi/4, w*0.6, b.stoneD)
	if crystal {
		fwbCrystal(m, v3(x, y, z+h*1.02), w*0.22, w*0.9, b.glow)
	}
}

func lgSpikes(m *Mesh, p, step, dir V3, n int, l, w float64, col RGB) {
	old := m.SetMat(MatRock)
	for i := 0; i < n; i++ {
		q := p.Add(step.Mul(float64(i)))
		fwbClaw(m, []V3{q, q.Add(dir.Mul(l * 0.5)).Add(v3(0, 0, l*0.1)), q.Add(dir.Mul(l))}, w, col)
	}
	m.SetMat(old)
}

func neCanopy(b *fwbB, p V3, r, h float64, col RGB) {
	m := b.m
	old := m.SetMat(MatLeaf)
	const n = 9
	lv := [][2]float64{{-0.5, 0.5}, {-0.3, 0.86}, {-0.1, 1}, {0.12, 0.94}, {0.32, 0.72}, {0.47, 0.42}, {0.55, 0.14}}
	rot := b.rnd() * 6
	ring := func(i int) []V3 {
		pts := make([]V3, n)
		for j := range pts {
			a := rot + 2*math.Pi*float64(j)/n + 0.25*float64(i%2)
			rr := r * lv[i][1] * (0.84 + 0.3*b.rnd())
			pts[j] = p.Add(v3(math.Cos(a)*rr, math.Sin(a)*rr, h*lv[i][0]+h*0.07*(b.rnd()-0.5)))
		}
		return pts
	}
	prev := ring(0)
	m.Face(col.Scale(0.55), prev...)
	for i := 1; i < len(lv); i++ {
		cur := ring(i)
		for j := 0; j < n; j++ {
			q := (j + 1) % n
			sh := 0.66 + 0.1*float64(i) + 0.1*b.rnd()
			m.Face(col.Scale(sh), prev[j], prev[q], cur[q])
			m.Face(col.Scale(sh*0.94), prev[j], cur[q], cur[j])
			for k, c0 := range []V3{cur[j], prev[j].Add(cur[q]).Mul(0.5)} {
				if (i+j+k)%2 == 1 || r < 0.05 || b.k == BWonder && (r < 0.2 || (i+j)%4 != 0) {
					continue
				}
				o := c0.Sub(p)
				o.Z *= 0.5
				dtTuft(m, c0.Sub(o.Norm().Mul(r*0.05)), o.Norm().Add(v3(0, 0, 0.35-0.5*float64(k))).Norm(), v3(0, 0, 1), r*(0.2+0.14*b.rnd()), col.Scale(sh*(0.95+0.3*b.rnd())))
			}
		}
		prev = cur
	}
	m.Face(col.Scale(1.3), prev...)
	m.SetMat(old)
}

func neCrescent(m *Mesh, p, ax, up V3, r, th float64, col RGB) {
	var prof [][2]float64
	const n = 9
	for i := 0; i <= n; i++ {
		a := math.Pi*0.5 + 0.55 + (2*math.Pi-1.1)*float64(i)/n
		prof = append(prof, [2]float64{math.Cos(a) * r, math.Sin(a) * r})
	}
	for i := n; i >= 0; i-- {
		a := math.Pi*0.5 + 0.8 + (2*math.Pi-1.6)*float64(i)/n
		prof = append(prof, [2]float64{math.Cos(a) * r * 0.74, math.Sin(a)*r*0.74 + r*0.2})
	}
	nrm := ax.Cross(up).Norm()
	m.Extrude(Frame{p, ax.Norm(), nrm, up.Norm()}, prof, -th/2, th/2, th*0.2, col, col.Scale(1.12))
}

func neMoonWin(b *fwbB, f Frame, u, v, r float64) {
	m := b.m
	old := m.SetMat(MatFlat)
	var o, g []V3
	for i := 0; i < 8; i++ {
		a := float64(i)*math.Pi/4 + math.Pi/8
		o = append(o, f.P(u+math.Cos(a)*r*1.25, 0.004, v+math.Sin(a)*r*1.25))
		g = append(g, f.P(u+math.Cos(a)*r, 0.008, v+math.Sin(a)*r))
	}
	m.Face(b.woodD, o...)
	m.Glow(b.glow, g...)
	m.SetMat(MatPlank)
	neCrescent(m, f.P(u, 0.012, v), f.X, f.Z, r*0.8, 0.006, b.woodD)
	m.SetMat(old)
}

func neLantern(b *fwbB, p V3, s float64) {
	m := b.m
	old := m.SetMat(MatMetal)
	fwbRod(m, p, p.Add(v3(0, 0, -s)), s*0.06, s*0.06, 4, b.metal)
	b.poly(p.X, p.Y, 6, 0, [][2]float64{{p.Z - s*2, s * 0.25}, {p.Z - s*1.7, s * 0.5}, {p.Z - s*1.2, s * 0.5}, {p.Z - s, s * 0.15}}, b.glow)
	m.SetMat(MatFlat)
	m.GlowDot(b.glow.Mix(hexc(0xffffff), 0.5), p.Add(v3(0, 0, -s*1.45)), s*0.45)
	m.SetMat(old)
}

func neTree(b *fwbB, x, y, h float64, leaf RGB) {
	m := b.m
	m.SetMat(MatBark)
	fwbPath(m, []V3{v3(x, y, 0.02), v3(x+0.02*h, y-0.03*h, h*0.3), v3(x-0.02*h, y+0.02*h, h*0.62)}, h*0.09, h*0.05, 1, 6, b.wood)
	for i := 0; i < 3; i++ {
		a := float64(i)*2.1 + b.rnd()
		fwbClaw(m, []V3{v3(x, y, 0.06), v3(x+math.Cos(a)*h*0.12, y+math.Sin(a)*h*0.12, 0.035), v3(x+math.Cos(a)*h*0.22, y+math.Sin(a)*h*0.22, 0.024)}, h*0.04, b.woodD)
	}
	neCanopy(b, v3(x, y, h*0.75), h*0.34, h*0.42, leaf)
	neCanopy(b, v3(x+h*0.12, y+h*0.1, h*0.62), h*0.22, h*0.28, leaf.Scale(0.9))
}

func neAncientKind(k BKind) bool {
	for _, a := range v21AncientBuildings {
		if a == k {
			return true
		}
	}
	return false
}

var fwbBldFns = map[string]func(b *fwbB){}

func fwbBuilding(m *Mesh, k BKind, c *SFBCtx) bool {
	if c.F == nil || c.S <= 0 || isWallK(k) || isGateK(k) {
		return false
	}
	fn := fwbBldFns[c.F.Key]
	if fn == nil {
		return false
	}
	b := fwbNewB(k, c)
	fn(b)
	pwcFwbAfter(b)
	if k != BTower && k != BDefInf && k != BDefVeh && k != BDefAir && k != BPowerGen && k != BFarm {
		fwbAgeDeco(b)
	}
	if pwcSmallKind(k) && !(b.fac == 0 && (k == BUniversity || k == BCastle)) {
		pwcSmallDeco(b)
	}
	return b.finish(m)
}

func udClaws(b *fwbB, x, y, r, z, h, w float64, n int, rot float64, col RGB) {
	b.m.SetMat(MatRock)
	for i := 0; i < n; i++ {
		a := rot + 2*math.Pi*float64(i)/float64(n)
		ca, sa := math.Cos(a), math.Sin(a)
		P := func(k, zz float64) V3 {
			return v3(x+ca*r*k, y+sa*r*k, z+h*zz)
		}
		fwbClaw(b.m, []V3{P(1, 0), P(1.1, 0.42), P(0.86, 0.8), P(0.55, 1)}, w, col)
	}
}

func udSpire(b *fwbB, x, y, z, r, h float64, crown bool) {
	m := b.m
	m.SetMat(MatStone)
	b.poly(x, y, 8, math.Pi/8, [][2]float64{{z, r * 1.15}, {z + h*0.08, r}, {z + h*0.55, r * 0.9}}, b.stone)
	m.SetMat(MatCut)
	b.poly(x, y, 8, math.Pi/8, [][2]float64{{z + h*0.55, r * 1.12}, {z + h*0.6, r * 1.12}}, b.stoneD)
	m.SetMat(MatSlate)
	b.poly(x, y, 8, math.Pi/8, [][2]float64{{z + h*0.6, r * 1.2}, {z + h*0.72, r * 0.72}, {z + h, 0.002}}, b.roof)
	for i := 0; i < 2; i++ {
		f := fwbWF(x+math.Cos(float64(i)*math.Pi/2)*r*0.9, y+math.Sin(float64(i)*math.Pi/2)*r*0.9, 0, float64(i)*math.Pi/2)
		b.slit(f, 0, z+h*0.36, r*0.28, h*0.16, b.glow)
	}
	if crown {
		udClaws(b, x, y, r*1.1, z+h*0.56, h*0.3, r*0.16, 4, math.Pi/4, b.bone)
	}
}

func udGrave(b *fwbB, x, y, h, yaw float64, kind int) {
	m := b.m
	m.SetMat(MatCut)
	col := b.stone.Scale(1.15)
	switch kind {
	case 1:
		b.boxA(x, y, 0.02, h*0.16, h*0.16, h, h*0.03, yaw, col, col)
		b.boxA(x, y, 0.02+h*0.6, h*0.16, h*0.56, h*0.16, h*0.03, yaw, col, col)
	case 2:
		b.tier(x, y, yaw, [][4]float64{{0.02, h * 0.3, h * 0.3, 0.004}, {0.02 + h*0.85, h * 0.2, h * 0.2, 0.004}, {0.02 + h, 0.004, 0.004, 0.001}}, col)
	default:
		f := WorldFrame().At(x, y, 0.02).Yaw(yaw)
		m.Extrude(f, [][2]float64{{-h * 0.07, 0}, {h * 0.07, 0}, {h * 0.07, h}, {-h * 0.07, h}}, -h*0.28, h*0.28, h*0.02, col, col.Scale(0.9))
		m.Extrude(Frame{f.P(0, 0, h), f.Y, f.X, f.Z}, [][2]float64{{-h * 0.28, 0}, {h * 0.28, 0}, {h * 0.2, h * 0.16}, {0, h * 0.22}, {-h * 0.2, h * 0.16}}, -h*0.07, h*0.07, h*0.02, col, col.Scale(0.9))
	}
}

func udRibs(b *fwbB, x, y, l, r, h float64, n int, w float64) {
	m := b.m
	m.SetMat(MatRock)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n-1)
		px := x - l/2 + l*t
		k := 0.72 + 0.28*math.Sin(t*math.Pi)
		for _, s := range []float64{-1, 1} {
			fwbClaw(m, []V3{v3(px, y, h*k), v3(px, y+s*r*k*0.7, h*k*0.92), v3(px, y+s*r*k, h*k*0.5), v3(px, y+s*r*k*0.8, 0.03)}, w, b.bone)
		}
	}
	fwbPath(m, []V3{v3(x-l/2-0.03, y, h*0.62), v3(x, y, h*1.02), v3(x+l/2+0.03, y, h*0.66)}, w*1.1, w*1.1, 1.2, 6, b.bone.Scale(0.92))
}

func fwbRock(m *Mesh, a, b V3, r0, rm, r1 float64, n int, col RGB) {
	dwcbRock(m, a, b, r0, rm, r1, col)
}

func fwbWallFac(f *SFFaction) int {
	switch f.Key {
	}
	return -1
}

func fwbWallB(f *SFFaction, pc RGB, m *Mesh) *fwbB {
	c := sfBCtx(f, BWall, pc, max(0, min(3, sfWallAge)), 0)
	b := fwbNewB(BWall, c)
	b.m = m
	return b
}

func fwbWall(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
	fac := fwbWallFac(f)
	if fac < 0 {
		return nil
	}
	if mask == 0 {
		mask = 1 | 4
	}
	m := NewMesh()
	m.ZBuf = true
	b := fwbWallB(f, pc, m)
	h := ternF(fort, 1.05, 0.8)
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		ax, ay := float64(dirs8[d][0])*0.5, float64(dirs8[d][1])*0.5
		l := math.Hypot(ax, ay)
		fr := Frame{v3(0.5, 0.5, 0), v3(ax/l, ay/l, 0), v3(-ay/l, ax/l, 0), v3(0, 0, 1)}
		fwbWallSeg(b, fac, fr, 0.1, l, h)
	}
	fwbWallPost(b, fac, 0.5, 0.5, h, 1)
	m.Transform(func(v V3) V3 {
		v.Z = math.Max(v.Z, 0)
		return v
	})
	return m
}

func fwbWallSeg(b *fwbB, fac int, fr Frame, u0, u1, h float64) {
	m := b.m
	l := u1 - u0
	mid := fr.P((u0+u1)/2, 0, 0)
	F := Frame{mid, fr.X, fr.Y, fr.Z}
	switch fac {
	case 0:
		m.SetMat(MatCut)
		m.LoftF(F.Pitch(0), []float64{-l / 2, l / 2}, [][][2]float64{{{-0.15, 0}, {0.15, 0}, {0.12, h * 0.7}, {0.1, h}, {-0.1, h}, {-0.12, h * 0.7}}, {{-0.15, 0}, {0.15, 0}, {0.12, h * 0.7}, {0.1, h}, {-0.1, h}, {-0.12, h * 0.7}}}, b.stone, true)
		m.SetMat(MatFlat)
		for _, z := range []float64{0.25, 0.5} {
			for _, s := range []float64{-1, 1} {
				m.Groove(F.P(-l/2, s*(0.15-0.03*z/0.7)*1.0, h*z), F.P(l/2, s*(0.15-0.03*z/0.7), h*z), F.Y.Mul(s), 0.01, b.stoneD.Scale(0.6))
			}
		}
		for _, s := range []float64{-1, 1} {
			m.Glow(b.glow, F.P(-0.04, s*0.135, h*0.6), F.P(0.04, s*0.135, h*0.6), F.P(0.04, s*0.128, h*0.75), F.P(-0.04, s*0.128, h*0.75))
		}
		m.SetMat(MatCut)
		m.BevelBox(Frame{F.P(0, 0, h+0.02), F.X, F.Y, F.Z}, l/2, 0.13, 0.03, 0.01, b.stoneD, b.trim)
		m.SetMat(MatRock)
		for i := 0; i < 2; i++ {
			x := -l/2 + l*(float64(i)+0.5)/2
			for _, s := range []float64{-1, 1} {
				p := F.P(x, s*0.08, h+0.04)
				fwbClaw(m, []V3{p, p.Add(F.Y.Mul(s * 0.06)).Add(v3(0, 0, 0.12)), p.Add(F.Y.Mul(s * 0.02)).Add(v3(0, 0, 0.24))}, 0.03, b.bone)
			}
		}
		m.SetMat(MatCut)
		for _, s := range []float64{-1, 1} {
			m.Extrude(Frame{F.P(0, s*0.15, 0), F.Y.Mul(s), F.X, F.Z}, [][2]float64{{0, 0}, {0.1, 0}, {0, h * 0.75}}, -0.04, 0.04, 0.01, b.stoneD, b.stone)
		}
	case 1:
		m.SetMat(MatBark)
		for k := 0; k < 4; k++ {
			z := 0.12 + float64(k)*h*0.22
			var pts []V3
			for i := 0; i <= 4; i++ {
				u := float64(i) / 4
				pts = append(pts, F.P(-l/2+l*u, 0.06*math.Sin(u*math.Pi*2+float64(k)*1.6), z))
			}
			fwbPath(m, pts, 0.055, 0.055, 1, 6, b.wood.Scale(0.9+0.05*float64(k%2)))
		}
		for i := 0; i < 3; i++ {
			x := -l/2 + l*(float64(i)+0.5)/3
			fwbRod(m, F.P(x, 0, 0), F.P(x, 0, h*0.95), 0.04, 0.03, 6, b.woodD)
			fwbClaw(m, []V3{F.P(x, 0, h*0.95), F.P(x+0.02, 0, h*1.1), F.P(x, 0, h*1.2)}, 0.03, b.wood)
		}
		m.SetMat(MatRock)
		for i := 0; i < 5; i++ {
			x := -l/2 + l*(float64(i)+0.3)/5
			for _, s := range []float64{-1, 1} {
				z := 0.2 + 0.45*h*float64((i+int(s+1))%3)/2
				p := F.P(x, s*0.06, z)
				fwbClaw(m, []V3{p, p.Add(F.Y.Mul(s * 0.08)).Add(v3(0, 0, 0.03))}, 0.015, hexc(0xd8d0b0))
			}
		}
		m.SetMat(MatLeaf)
		for i := 0; i < 6; i++ {
			x := -l/2 + l*(float64(i)+0.5)/6
			s := float64(i%2*2 - 1)
			p := F.P(x, s*0.07, h*(0.3+0.12*float64(i%4)))
			m.Face(b.leaf.Scale(0.85+0.06*float64(i%3)), p, p.Add(F.Y.Mul(s*0.05)).Add(v3(0, 0, 0.06)), p.Add(F.X.Mul(0.08)).Add(v3(0, 0, 0.02)))
		}
		pwcNeWallSeg(b, F, l, h)
	default:
		m.SetMat(MatMetal)
		prof := [][2]float64{{-0.14, 0}, {0.14, 0}, {0.13, h * 0.8}, {0.06, h}, {-0.06, h}, {-0.13, h * 0.8}}
		m.LoftF(F, []float64{-l / 2, l / 2}, [][][2]float64{prof, prof}, b.stone, true)
		m.SetMat(MatFlat)
		for _, s := range []float64{-1, 1} {
			for i := 0; i <= 2; i++ {
				x := -l/2 + l*float64(i)/2
				m.Groove(F.P(x, s*0.141, 0.02), F.P(x, s*0.132, h*0.8), F.Y.Mul(s), 0.012, b.dark)
			}
			m.Glow(b.glow, F.P(-l*0.2, s*0.142, h*0.2), F.P(-l*0.14, s*0.142, h*0.22), F.P(l*0.05, s*0.138, h*0.55), F.P(0.0, s*0.138, h*0.56))
		}
		for i := 0; i < 3; i++ {
			x := -l/2 + l*(float64(i)+0.5)/3
			ht := 0.14 + 0.08*float64(i%2)
			fwbClaw(m, []V3{F.P(x, 0, h-0.02), F.P(x+0.02, 0, h+ht*0.6), F.P(x-0.01, 0, h+ht)}, 0.045, b.dark.Scale(1.6))
		}
		for _, s := range []float64{-1, 1} {
			lgSpikes(m, F.P(-l*0.3, s*0.13, h*0.45), F.X.Mul(l*0.3), F.Y.Mul(s).Add(v3(0, 0, 0.3)).Norm(), 3, 0.08, 0.018, b.trim.Scale(0.6))
		}
	}
}

func fwbWallPost(b *fwbB, fac int, x, y, h, k float64) {
	m := b.m
	switch fac {
	case 0:
		m.SetMat(MatCut)
		b.tier(x, y, math.Pi/8, [][4]float64{{0, 0.3 * k, 0.3 * k, 0.05 * k}, {0.08 * k, 0.3 * k, 0.3 * k, 0.05 * k}, {0.1 * k, 0.24 * k, 0.24 * k, 0.04 * k}, {h * 0.95, 0.2 * k, 0.2 * k, 0.03 * k}, {h + 0.02, 0.26 * k, 0.26 * k, 0.04 * k}}, b.stoneD)
		udSpire(b, x, y, h+0.02, 0.1*k, 0.32*k, false)
		for a := 0; a < 4; a++ {
			an := float64(a)*math.Pi/2 + math.Pi/4
			p := v3(x+math.Cos(an)*0.12*k, y+math.Sin(an)*0.12*k, h)
			m.SetMat(MatRock)
			fwbClaw(m, []V3{p, p.Add(v3(math.Cos(an)*0.08*k, math.Sin(an)*0.08*k, 0.12*k)), p.Add(v3(math.Cos(an)*0.03*k, math.Sin(an)*0.03*k, 0.26*k))}, 0.03*k, b.bone)
		}
		fwbSkull(m, v3(x+0.11*k, y+0.0, h*0.7), v3(1, 0.3, 0), 0.1*k, b.bone, b.glow)
		m.SetMat(MatCloth)
		if b.age >= 1 {
			b.banner(fwbWF(x, y+0.11*k, h*0.6, math.Pi/2), 0, 0, 0.1*k, 0.22*k)
		}
	case 1:
		m.SetMat(MatMarble)
		b.poly(x, y, 6, 0, [][2]float64{{0, 0.17 * k}, {0.06 * k, 0.15 * k}, {h * 0.9, 0.1 * k}, {h * 1.05, 0.14 * k}, {h * 1.12, 0.05 * k}}, b.stone)
		neCrescent(m, v3(x+0.02*k, y, h*1.2), v3(1, 0.3, 0), v3(0, 0, 1), 0.12*k, 0.02*k, b.trim)
		neLantern(b, v3(x+0.13*k, y+0.0, h*0.7), 0.08*k)
		m.SetMat(MatBark)
		for a := 0; a < 3; a++ {
			an := float64(a)*2.1 + 0.4
			fwbClaw(m, []V3{v3(x+math.Cos(an)*0.18*k, y+math.Sin(an)*0.18*k, 0), v3(x+math.Cos(an)*0.12*k, y+math.Sin(an)*0.12*k, h*0.3), v3(x+math.Cos(an)*0.1*k, y+math.Sin(an)*0.1*k, h*0.6)}, 0.04*k, b.wood)
		}
		if b.age >= 1 {
			b.banner(fwbWF(x, y+0.11*k, h*0.75, math.Pi/2), 0, 0, 0.09*k, 0.2*k)
		}
	default:
		lgPwrnode(b, x, y, 0, 0.26*k, h+0.22*k, math.Pi/4, true)
		for a := 0; a < 4; a++ {
			an := float64(a)*math.Pi/2 + math.Pi/4
			p := v3(x+math.Cos(an)*0.12*k, y+math.Sin(an)*0.12*k, h*0.5)
			lgSpikes(m, p, v3(0, 0, 0), v3(math.Cos(an), math.Sin(an), 0.5).Norm(), 1, 0.14*k, 0.03*k, b.dark.Scale(1.6))
		}
		if b.age >= 1 {
			b.banner(fwbWF(x, y+0.14*k, h*0.7, math.Pi/2), 0, 0, 0.1*k, 0.22*k)
		}
	}
	pwcFwbPostAge(b, fac, x, y, h, k)
}

func fwbGate(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
	fac := fwbWallFac(f)
	if fac < 0 {
		return nil
	}
	m := NewMesh()
	m.ZBuf = true
	b := fwbWallB(f, pc, m)
	L := float64(gateLen(BGate))
	h := ternF(fort, 1.35, 1.1)
	fr := Frame{v3(0, 0.5, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	fwbWallSeg(b, fac, fr, 0.0, 0.3, h*0.75)
	fwbWallSeg(b, fac, fr, L-0.3, L, h*0.75)
	for _, x := range []float64{0.55, L - 0.55} {
		fwbWallPost(b, fac, x, 0.5, h, 1.7)
	}
	switch fac {
	case 0:
		m.SetMat(MatCut)
		fwbBeam(m, v3(0.75, 0.5, h-0.1), v3(L-0.75, 0.5, h-0.1), 0.3, 0.18, b.stoneD)
		fwbSkull(m, v3(L/2, 0.66, h-0.1), v3(0, 1, 0), 0.2, b.bone, b.glow)
		fwbSkull(m, v3(L/2, 0.34, h-0.1), v3(0, -1, 0), 0.2, b.bone, b.glow)
		udRibs(b, L/2, 0.5, L-1.5, 0.35, h+0.25, 5, 0.03)
	case 1:
		m.SetMat(MatBark)
		fwbPath(m, []V3{v3(0.7, 0.5, h*0.85), v3(L*0.3, 0.5, h+0.15), v3(L*0.7, 0.5, h+0.15), v3(L-0.7, 0.5, h*0.85)}, 0.08, 0.08, 1, 6, b.wood)
		neCrescent(m, v3(L/2, 0.5, h+0.3), v3(0, 1, 0), v3(0, 0, 1), 0.2, 0.03, b.trim)
		m.SetMat(MatLeaf)
		for i := 0; i < 8; i++ {
			x := 0.8 + (L-1.6)*float64(i)/7
			p := v3(x, 0.5+0.08*float64(i%2*2-1), h+0.1-0.12*math.Abs(float64(i)-3.5)/3.5)
			m.Face(b.leaf.Scale(0.85+0.05*float64(i%3)), p, p.Add(v3(0.1, 0.05, 0.08)), p.Add(v3(-0.05, 0.08, 0.1)))
		}
	default:
		m.SetMat(MatMetal)
		fwbBeam(m, v3(0.75, 0.5, h-0.08), v3(L-0.75, 0.5, h-0.08), 0.28, 0.16, b.stone)
		lgHorns(b, L/2, 0.5, h, 0, 0.5, b.dark.Scale(1.6))
		fwbCrystal(m, v3(L/2, 0.5, h+0.02), 0.07, 0.3, b.glow)
	}
	if fac == 1 {
		pwc4NeGate(b, L, h, open)
	}
	if !open {
		m.SetMat(MatPlank)
		for _, s := range []float64{-1, 1} {
			x0, x1 := L/2, L/2+s*(L/2-0.75)
			col := b.woodD
			if fac == 2 {
				col = b.stone.Scale(0.8)
				m.SetMat(MatMetal)
			}
			m.BevelBox(WorldFrame().At((x0+x1)/2, 0.5, (h-0.2)/2), math.Abs(x1-x0)/2-0.01, 0.05, (h-0.2)/2, 0.01, col, col.Scale(1.1))
			m.SetMat(MatMetal)
			for _, z := range []float64{0.25, 0.6} {
				fwbBeam(m, v3(x0, 0.56, (h-0.2)*z), v3(x1, 0.56, (h-0.2)*z), 0.04, 0.02, b.metal)
				fwbBeam(m, v3(x0, 0.44, (h-0.2)*z), v3(x1, 0.44, (h-0.2)*z), 0.04, 0.02, b.metal)
			}
			m.SetMat(MatPlank)
		}
	}
	m.Transform(func(v V3) V3 {
		return v3(math.Max(0, math.Min(L, v.X)), v.Y, math.Max(v.Z, 0))
	})
	if axis == 1 {
		m.Transform(func(v V3) V3 {
			return v3(v.Y, v.X, v.Z)
		})
	}
	return m
}

func fwdWF(p, d V3) Frame {
	up := v3(0, 0, 1)
	if math.Abs(d.Norm().Z) > 0.85 {
		up = v3(1, 0, 0)
	}
	return FrameAlong(p, p.Add(d), up)
}

func fwdSword(m *Mesh, p, d V3, s, l, w float64, kind int, blade, hilt RGB) {
	f := fwdWF(p, d)
	m.SetMat(MatPaint)
	m.Rod(f.P(-0.07*s, 0, 0), f.P(0.035*s, 0, 0), 0.012*s, 0.012*s, 5, hilt.Scale(0.7))
	m.BevelBox(f.At(-0.075*s, 0, 0), 0.012*s, 0.016*s, 0.016*s, 0.005*s, hilt, hilt)
	m.BevelBox(f.At(0.04*s, 0, 0), 0.01*s, 0.014*s, w*2.2*s, 0.004*s, hilt, hilt)
	m.SetMat(MatMetal)
	x0 := 0.05 * s
	var prof [][2]float64
	switch kind {
	case 1:
		prof = [][2]float64{{x0, -w * 0.7 * s}, {x0 + l*0.5*s, -w * s}, {x0 + l*0.85*s, -w * 0.4 * s}, {x0 + l*s, w * 1.6 * s}, {x0 + l*0.8*s, w * 1.5 * s}, {x0 + l*0.45*s, w * 0.9 * s}, {x0, w * 0.7 * s}}
	case 2:
		prof = [][2]float64{{x0, -w * s}, {x0 + l*0.3*s, -w * 0.9 * s}, {x0 + l*0.38*s, -w * 0.4 * s}, {x0 + l*0.5*s, -w * s}, {x0 + l*0.86*s, -w * 0.8 * s}, {x0 + l*s, 0.2 * w * s}, {x0 + l*0.8*s, w * s}, {x0 + l*0.6*s, w * 0.5 * s}, {x0 + l*0.5*s, w * s}, {x0, w * s}}
	default:
		prof = [][2]float64{{x0, -w * s}, {x0 + l*0.86*s, -w * 0.85 * s}, {x0 + l*s, 0}, {x0 + l*0.86*s, w * 0.85 * s}, {x0, w * s}}
	}
	m.Extrude(f, prof, -0.007*s, 0.007*s, 0.005*s, blade.Scale(1.15), blade)
}

func fwdAxe(m *Mesh, p, d V3, s, l, w float64, double bool, blade, haft RGB) {
	f := fwdWF(p, d)
	m.SetMat(MatPaint)
	m.Rod(f.P(-0.1*s, 0, 0), f.P(l*s, 0, 0), 0.014*s, 0.014*s, 5, haft)
	m.SetMat(MatMetal)
	x := l * s
	head := func(sg float64) {
		prof := [][2]float64{{x - 0.02*s, 0.01 * s * sg}, {x - 0.09*s - w*0.3*s, w * 0.9 * s * sg}, {x - 0.04*s, w * 1.25 * s * sg}, {x + 0.04*s, w * 1.1 * s * sg}, {x + 0.05*s, w * 0.6 * s * sg}, {x + 0.0*s, 0.01 * s * sg}}
		m.Extrude(f, prof, -0.009*s, 0.009*s, 0.006*s, blade.Scale(1.15), blade)
	}
	head(1)
	if double {
		head(-1)
	} else {
		fwdSpike(m, f.P(x-0.03*s, 0, -0.01*s), f.P(x-0.03*s, 0, -0.07*s), 0.016*s, blade)
	}
	m.BevelBox(f.At(x-0.025*s, 0, 0), 0.03*s, 0.02*s, 0.022*s, 0.006*s, blade.Scale(0.7), blade.Scale(0.8))
}

func fwdPolearm(m *Mesh, f Frame, s, back, l float64, kind int, blade, haft RGB) {
	m.SetMat(MatPaint)
	m.Rod(f.P(-back*s, 0, 0), f.P(l*s, 0, 0), 0.013*s, 0.013*s, 5, haft)
	m.SetMat(MatMetal)
	x := l * s
	leaf := func(x0, ln, w float64) {
		m.Extrude(f, [][2]float64{{x0, -0.012 * s}, {x0 + ln*0.3, -w}, {x0 + ln, 0}, {x0 + ln*0.3, w}, {x0, 0.012 * s}}, -0.008*s, 0.008*s, 0.005*s, blade.Scale(1.15), blade)
	}
	switch kind {
	case 1:
		leaf(x, 0.17*s, 0.022*s)
		m.Extrude(f, [][2]float64{{x - 0.02*s, 0.01 * s}, {x - 0.1*s, 0.1 * s}, {x - 0.03*s, 0.13 * s}, {x + 0.06*s, 0.1 * s}, {x + 0.05*s, 0.01 * s}}, -0.008*s, 0.008*s, 0.005*s, blade.Scale(1.15), blade)
		fwdSpike(m, f.P(x, 0, -0.01*s), f.P(x-0.01*s, 0, -0.08*s), 0.016*s, blade)
	case 2:
		m.Extrude(f, [][2]float64{{x - 0.03*s, 0}, {x + 0.02*s, 0.03 * s}, {x - 0.02*s, 0.2 * s}, {x - 0.14*s, 0.34 * s}, {x - 0.26*s, 0.36 * s}, {x - 0.12*s, 0.28 * s}, {x - 0.05*s, 0.16 * s}}, -0.007*s, 0.007*s, 0.005*s, blade.Scale(1.15), blade)
	case 3:
		m.Extrude(f, [][2]float64{{x, -0.014 * s}, {x + 0.1*s, -0.035 * s}, {x + 0.3*s, -0.01 * s}, {x + 0.34*s, 0.05 * s}, {x + 0.2*s, 0.045 * s}, {x + 0.05*s, 0.03 * s}, {x, 0.014 * s}}, -0.008*s, 0.008*s, 0.005*s, blade.Scale(1.15), blade)
	case 4:
		for _, dz := range []float64{-0.05, 0, 0.05} {
			fwdSpike(m, f.P(x, 0, dz*s), f.P(x+0.17*s-math.Abs(dz)*s, 0, dz*1.2*s), 0.014*s, blade)
		}
		m.BevelBox(f.At(x, 0, 0), 0.012*s, 0.012*s, 0.065*s, 0.004*s, blade, blade)
	case 5:
		leaf(x, 0.24*s, 0.04*s)
		m.BevelBox(f.At(x-0.01*s, 0, 0), 0.02*s, 0.016*s, 0.03*s, 0.006*s, fwdBone, fwdBone)
	default:
		leaf(x, 0.16*s, 0.026*s)
	}
}

func fwdShield(m *Mesh, f Frame, s float64, kind int, face, rim, boss RGB) {
	g := Frame{f.O, f.Y, f.X.Mul(-1), f.Z}
	var prof [][2]float64
	r := 0.17 * s
	switch kind {
	case 1:
		prof = [][2]float64{{-0.12 * s, 0.17 * s}, {0.12 * s, 0.17 * s}, {0.13 * s, 0.02 * s}, {0.07 * s, -0.16 * s}, {0, -0.25 * s}, {-0.07 * s, -0.16 * s}, {-0.13 * s, 0.02 * s}}
	case 2:
		prof = [][2]float64{{-0.11 * s, -0.22 * s}, {0.11 * s, -0.22 * s}, {0.12 * s, 0.12 * s}, {0.08 * s, 0.2 * s}, {0, 0.23 * s}, {-0.08 * s, 0.2 * s}, {-0.12 * s, 0.12 * s}}
	case 3:
		prof = [][2]float64{{-0.13 * s, 0.14 * s}, {-0.06 * s, 0.17 * s}, {0, 0.13 * s}, {0.06 * s, 0.17 * s}, {0.13 * s, 0.14 * s}, {0.14 * s, -0.02 * s}, {0.08 * s, -0.17 * s}, {0, -0.27 * s}, {-0.08 * s, -0.17 * s}, {-0.14 * s, -0.02 * s}}
	case 4:
		prof = [][2]float64{{-0.07 * s, 0.26 * s}, {0.07 * s, 0.26 * s}, {0.13 * s, 0.1 * s}, {0.11 * s, -0.16 * s}, {0, -0.3 * s}, {-0.11 * s, -0.16 * s}, {-0.13 * s, 0.1 * s}}
	default:
		for i := 0; i < 10; i++ {
			a := float64(i) / 10 * 2 * math.Pi
			prof = append(prof, [2]float64{math.Cos(a) * r, math.Sin(a) * r})
		}
	}
	m.SetMat(MatPaint)
	m.Extrude(g, prof, -0.012*s, 0.012*s, 0.008*s, rim, face)
	m.SetMat(MatMetal)
	m.LoftF(f, []float64{0.01 * s, 0.03 * s, 0.045 * s}, [][][2]float64{fwdSecN(0.045*s, 0.045*s, 6), fwdSecN(0.032*s, 0.032*s, 6), fwdSecN(0.008*s, 0.008*s, 6)}, boss, true)
}

func fwdStar(m *Mesh, p, n V3, r float64, col RGB) {
	n = n.Norm()
	u := n.Cross(v3(0, 0, 1))
	if u.Len() < 1e-3 {
		u = v3(1, 0, 0)
	}
	u = u.Norm()
	w := n.Cross(u).Norm()
	m.SetMat(MatFlat)
	o := p.Add(n.Mul(0.004))
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		d := u.Mul(math.Cos(a)).Add(w.Mul(math.Sin(a)))
		sd := u.Mul(-math.Sin(a)).Add(w.Mul(math.Cos(a)))
		l := r
		if i%2 == 1 {
			l = r * 0.75
		}
		m.Face(col, o.Add(sd.Mul(r*0.07)), o.Add(d.Mul(l*0.72)).Add(sd.Mul(r*0.05)), o.Add(d.Mul(l*0.72)).Add(sd.Mul(r*0.16)), o.Add(d.Mul(l)), o.Add(d.Mul(l*0.72)).Sub(sd.Mul(r*0.16)), o.Add(d.Mul(l*0.72)).Sub(sd.Mul(r*0.05)), o.Sub(sd.Mul(r*0.07)))
	}
}

func fwdWing(m *Mesh, root V3, side, span float64, kind int, bone, skin RGB, flap float64) {
	lift := flap * 0.55
	out := v3(-0.15, side, 0).Norm()
	up := v3(0, 0, 1)
	el := root.Add(out.Mul(span * 0.38)).Add(up.Mul(span * (0.18 + lift*0.4))).Add(v3(span*0.05, 0, 0))
	wr := el.Add(v3(-span*0.05, side*span*0.3, span*(0.05+lift*0.35)))
	m.SetMat(MatSkin)
	fwdLimbS(m, root, el, v3(1, 0, 0), span*0.05, span*0.06, span*0.035, span*0.04, span*0.025, span*0.03, span*0.01, bone)
	fwdLimbS(m, el, wr, v3(1, 0, 0), span*0.03, span*0.035, span*0.022, span*0.025, span*0.018, span*0.02, span*0.006, bone)
	if kind == 1 {
		m.SetMat(MatFur)
		for i := 0; i < 6; i++ {
			u := float64(i) / 5
			base := lerp3(el, wr, u)
			if i == 5 {
				base = wr
			}
			l := span * (0.3 + 0.25*u)
			dir := v3(-0.55+0.45*u, side*(0.25+0.6*u), -0.35+0.2*u+lift*0.2).Norm()
			tip := base.Add(dir.Mul(l))
			w := span * 0.06
			n := v3(-dir.Y, dir.X, 0).Norm().Mul(w)
			m.Face(skin.Scale(0.85+0.04*float64(i%2)), base.Add(n.Mul(0.5)), base.Sub(n.Mul(0.5)), tip.Sub(n.Mul(0.3)), tip, tip.Add(n.Mul(0.4)))
		}
		for i := 0; i < 5; i++ {
			u := float64(i) / 4
			base := lerp3(root, el, u)
			tip := base.Add(v3(-span*0.22, side*span*0.04, -span*0.08))
			w := span * 0.07
			m.Face(skin.Scale(0.95), base.Add(v3(w, 0, 0)), base.Add(v3(-w, 0, 0)), tip)
		}
		return
	}
	fings := []V3{}
	for i := 0; i < 3; i++ {
		a := float64(i) / 2
		dir := v3(-0.2-0.65*a, side*(0.9-0.45*a), -0.15-0.45*a+lift*0.3).Norm()
		tip := wr.Add(dir.Mul(span * (0.55 - 0.12*a)))
		m.SetMat(MatSkin)
		fwdLimbS(m, wr, tip, v3(0, 0, 1), span*0.016, span*0.018, span*0.012, span*0.013, span*0.006, span*0.007, span*0.003, bone)
		fings = append(fings, tip)
	}
	m.SetMat(MatSkin)
	body := root.Add(v3(-span*0.35, side*span*0.02, -span*0.12))
	prev := el
	pts := []V3{root, el, wr}
	for i, t := range fings {
		mid := lerp3(prev, t, 0.5)
		sag := v3(-span*0.03, 0, -span*0.06)
		if kind == 2 && i%2 == 0 {
			sag = sag.Add(v3(span*0.06, -side*span*0.05, span*0.04))
		}
		fwdSail(m, skin.Scale(0.9+0.06*float64(i%2)), wr, prev, mid.Add(sag), t, v3(-span*0.01, 0, -span*0.025), 3)
		prev = t
		pts = append(pts, t)
	}
	last := fings[len(fings)-1]
	mid := lerp3(last, body, 0.5).Add(v3(span*0.04, 0, -span*0.04))
	fwdSail(m, skin.Scale(0.85), root, wr, last, mid, v3(0, 0, -span*0.02), 3)
	fwdSail(m, skin.Scale(0.83), root, mid, body, body, v3(0, 0, -span*0.01), 2)
	_ = pts
}

func fwdBatHead(m *Mesh, f Frame, s float64, col, inner, eye RGB, open float64) {
	defer fwdSoft(m)()
	m.SetMat(MatSkin)
	fwdLoftS(m, f, []float64{0, 0.07 * s, 0.15 * s, 0.22 * s}, [][][2]float64{secOctC(0.13*s, 0.13*s, 0.035*s), secOctC(0.17*s, 0.15*s, 0.045*s), secOctC(0.12*s, 0.1*s, 0.03*s), secOctC(0.07*s, 0.06*s, 0.02*s)}, col, true)
	jf := f.At(0.08*s, 0, -0.05*s).Pitch(0.2 + open*0.5)
	fwdLoftS(m, jf, []float64{0, 0.1 * s, 0.14 * s}, [][][2]float64{secOctC(0.1*s, 0.04*s, 0.012*s), secOctC(0.07*s, 0.03*s, 0.01*s), secOctC(0.04*s, 0.02*s, 0.006*s)}, col.Scale(0.85), true)
	m.SetMat(MatFlat)
	m.Face(inner, f.P(0.222*s, -0.025*s, 0.01*s), f.P(0.222*s, 0.025*s, 0.01*s), f.P(0.225*s, 0.012*s, 0.04*s), f.P(0.225*s, -0.012*s, 0.04*s))
	for _, d := range []float64{-1, 1} {
		m.GlowDot(eye, f.P(0.16*s, d*0.055*s, 0.04*s), 0.014*s)
		fwdSpike(m, f.P(0.2*s, d*0.03*s, -0.03*s), f.P(0.21*s, d*0.03*s, -0.09*s), 0.01*s, fwdBone)
		b := f.P(0.04*s, d*0.06*s, 0.05*s)
		tip := f.P(-0.06*s, d*0.13*s, 0.2*s)
		m.SetMat(MatSkin)
		m.Face(col, b.Add(f.X.Mul(0.04*s)), tip, b.Sub(f.X.Mul(0.05*s)))
		m.Face(inner, b.Add(f.X.Mul(0.03*s)).Add(f.Y.Mul(d*0.004*s)), b.Sub(f.X.Mul(0.04*s)).Add(f.Y.Mul(d*0.004*s)), tip.Add(f.Y.Mul(d*0.004*s)))
	}
}

func fwdBullHead(m *Mesh, hc V3, s float64, fur, snout, horn, eye RGB, ring bool) {
	defer fwdSoft(m)()
	f := FrameAlong(hc.Add(v3(-0.08*s, 0, 0.03*s)), hc.Add(v3(0.12*s, 0, -0.04*s)), v3(0, 0, 1))
	m.SetMat(MatFur)
	fwdLoftS(m, f, []float64{0, 0.05 * s, 0.11 * s, 0.17 * s, 0.24 * s, 0.27 * s}, [][][2]float64{secOctC(0.12*s, 0.12*s, 0.035*s), secOctC(0.19*s, 0.16*s, 0.05*s), secOctC(0.18*s, 0.15*s, 0.045*s), secOctC(0.13*s, 0.12*s, 0.035*s), secOctC(0.12*s, 0.1*s, 0.03*s), secOctC(0.1*s, 0.08*s, 0.025*s)}, fur, true)
	m.SetMat(MatSkin)
	m.BevelBox(f.At(0.255*s, 0, -0.005*s), 0.02*s, 0.06*s, 0.04*s, 0.01*s, snout, snout)
	m.SetMat(MatFlat)
	for _, d := range []float64{-1, 1} {
		m.Face(fwdVoid, f.P(0.276*s, d*0.02*s, 0.005*s), f.P(0.276*s, d*0.04*s, 0.0), f.P(0.276*s, d*0.03*s, -0.015*s))
		m.GlowDot(eye, f.P(0.12*s, d*0.08*s, 0.05*s), 0.012*s)
	}
	if ring {
		m.SetMat(MatMetal)
		m.Torus(f.P(0.28*s, 0, -0.04*s), f.Y, 0.03*s, 0.006*s, 8, 4, fwdGold)
	}
	m.SetMat(MatFur)
	for _, d := range []float64{-1, 1} {
		e := f.P(0.06*s, d*0.1*s, 0.04*s)
		m.Face(fur.Scale(0.85), e.Add(v3(0.02*s, 0, 0.015*s)), e.Add(v3(-0.02*s, 0, -0.01*s)), e.Add(v3(-0.01*s, d*0.08*s, -0.02*s)))
	}
	l, r := f.P(0.05*s, 0.08*s, 0.07*s), f.P(0.05*s, -0.08*s, 0.07*s)
	fwdGoatHorns(m, l, r, s, 3, horn, 1.15)
}

type fwdBK struct {
	m                             *Mesh
	c                             *SFBCtx
	s                             float64
	stone, roof, wood, trim, glow RGB
	stoneMat, roofMat             Mat
	age                           float64
	rec, noRec                    bool
	shells                        []pw3Shell
}

func fwdBNew(m *Mesh, c *SFBCtx) *fwdBK {
	return &fwdBK{m: m, c: c, s: c.S, stone: hexc(0x5c5a66), roof: hexc(0x3e3350), wood: fwdWood, trim: c.Acc, glow: c.Glow, stoneMat: MatStone, roofMat: MatSlate, age: float64(c.Age), rec: pw3Bld(c.K)}
}

func (k *fwdBK) box(x0, y0, z0, x1, y1, z1 float64, col RGB, mat Mat) {
	k.m.SetMat(mat)
	k.m.BevelBox(WorldFrame().At((x0+x1)/2, (y0+y1)/2, (z0+z1)/2), (x1-x0)/2, (y1-y0)/2, (z1-z0)/2, 0.012, col, col.Scale(1.12))
}

func fwdBPt(ax int, p, u, z float64) V3 {
	if ax == 0 {
		return v3(p, u, z)
	}
	return v3(u, p, z)
}

func (k *fwdBK) win(ax int, p, u, z0, z1, w float64, glass RGB) {
	m := k.m
	arch := func(o, w, z0, z1 float64) []V3 {
		return []V3{fwdBPt(ax, p+o, u-w/2, z0), fwdBPt(ax, p+o, u+w/2, z0), fwdBPt(ax, p+o, u+w/2, z1-w*0.9), fwdBPt(ax, p+o, u+w*0.3, z1-w*0.35), fwdBPt(ax, p+o, u, z1), fwdBPt(ax, p+o, u-w*0.3, z1-w*0.35), fwdBPt(ax, p+o, u-w/2, z1-w*0.9)}
	}
	m.SetMat(MatFlat)
	m.Face(k.stone.Scale(0.55), arch(0.006, w*1.5, z0-w*0.2, z1+w*0.3)...)
	m.Glow(glass, arch(0.012, w, z0, z1)...)
	m.Face(k.stone.Scale(0.5), fwdBPt(ax, p+0.016, u-w*0.06, z0), fwdBPt(ax, p+0.016, u+w*0.06, z0), fwdBPt(ax, p+0.016, u+w*0.06, z1-w*0.1), fwdBPt(ax, p+0.016, u-w*0.06, z1-w*0.1))
	zt := (z0 + z1*2) / 3
	m.Face(k.stone.Scale(0.5), fwdBPt(ax, p+0.016, u-w/2, zt), fwdBPt(ax, p+0.016, u+w/2, zt), fwdBPt(ax, p+0.016, u+w/2, zt+w*0.1), fwdBPt(ax, p+0.016, u-w/2, zt+w*0.1))
	k.sill(ax, p, u, z0, z1, w)
}

func (k *fwdBK) slit(ax int, p, u, z0, z1 float64) {
	k.m.SetMat(MatFlat)
	w := 0.025
	k.m.Face(fwdVoid, fwdBPt(ax, p+0.008, u-w, z0), fwdBPt(ax, p+0.008, u+w, z0), fwdBPt(ax, p+0.008, u+w, z1), fwdBPt(ax, p+0.008, u-w, z1))
}

func (k *fwdBK) door(ax int, p, u, w, h float64, kind int, col RGB) {
	m := k.m
	q := func(o, a, z float64) V3 {
		return fwdBPt(ax, p+o, u+a, z)
	}
	k.steps(ax, p, u, w)
	m.SetMat(MatCut)
	for _, d := range []float64{-1, 1} {
		c := q(0.02, d*w*0.66, h*0.5)
		hx, hy := 0.022, 0.03
		if ax == 1 {
			hx, hy = hy, hx
		}
		m.BevelBox(WorldFrame().At(c.X, c.Y, c.Z), hx, hy, h*0.5-0.02, 0.006, k.stone.Scale(1.1), k.stone.Scale(1.15))
	}
	m.SetMat(MatFlat)
	switch kind {
	case 1:
		m.Face(k.trim, q(0.006, -w*0.62, 0.06), q(0.006, w*0.62, 0.06), q(0.006, w*0.55, h*1.12), q(0.006, -w*0.55, h*1.12))
		m.Face(fwdVoid, q(0.012, -w/2, 0.06), q(0.012, w/2, 0.06), q(0.012, w*0.44, h), q(0.012, -w*0.44, h))
	default:
		m.Face(k.stone.Scale(0.5), q(0.006, -w*0.62, 0.06), q(0.006, w*0.62, 0.06), q(0.006, w*0.62, h*0.75), q(0.006, w*0.3, h*1.02), q(0.006, 0, h*1.14), q(0.006, -w*0.3, h*1.02), q(0.006, -w*0.62, h*0.75))
		m.SetMat(MatPlank)
		m.Face(col, q(0.012, -w/2, 0.06), q(0.012, w/2, 0.06), q(0.012, w/2, h*0.72), q(0.012, w*0.25, h*0.93), q(0.012, 0, h), q(0.012, -w*0.25, h*0.93), q(0.012, -w/2, h*0.72))
		m.SetMat(MatFlat)
		for _, z := range []float64{0.25, 0.6} {
			m.Face(fwdIron.Scale(0.7), q(0.016, -w/2, h*z), q(0.016, w/2, h*z), q(0.016, w/2, h*z+0.03), q(0.016, -w/2, h*z+0.03))
		}
		m.Face(fwdVoid, q(0.016, -0.008, 0.06), q(0.016, 0.008, 0.06), q(0.016, 0.008, h*0.95), q(0.016, -0.008, h*0.95))
	}
}

func (k *fwdBK) gable(x0, y0, x1, y1, z0, h, rh, o float64, ax int) {
	k.walls(x0, y0, x1, y1, z0, z0+h)
	k.box(x0-0.02, y0-0.02, z0, x1+0.02, y1+0.02, z0+0.07, k.stone.Scale(0.8), k.stoneMat)
	if ax == 0 {
		k.roofX(x0, y0, x1, y1, z0+h, rh, o, k.roof, k.roofMat)
	} else {
		k.roofY(x0, y0, x1, y1, z0+h, rh, o, k.roof, k.roofMat)
	}
	if k.age >= 1 && (x1-x0)*(y1-y0) > 0.25 {
		cx, cy := x0+(x1-x0)*0.25, y0+(y1-y0)*0.3
		top := z0 + h + rh*0.8
		k.box(cx-0.05, cy-0.05, z0+h, cx+0.05, cy+0.05, top, k.stone.Scale(0.85), k.stoneMat)
		k.box(cx-0.065, cy-0.065, top, cx+0.065, cy+0.065, top+0.03, k.stone.Scale(0.7), MatCut)
	}
}

func (k *fwdBK) beam(a, b V3, w float64, col RGB) {
	up := v3(0, 0, 1)
	if math.Abs(b.Sub(a).Norm().Z) > 0.9 {
		up = v3(1, 0, 0)
	}
	f := FrameAlong(a, b, up)
	l := b.Sub(a).Len()
	k.m.BevelBox(f.At(l/2, 0, 0), l/2, w, w, w*0.3, col, col.Scale(1.15))
}

func (k *fwdBK) log(a, b V3, r float64, col RGB) {
	k.m.SetMat(MatBark)
	k.m.Rod(a, b, r, r*0.9, 6, col)
}

func (k *fwdBK) tower(x, y, z0, r, h float64, n int) {
	m := k.m
	if k.rec {
		k.shells = append(k.shells, pw3Shell{F: WorldFrame().At(x, y, z0), HX: r, HY: r, H: h, R: r * 1.0, NoWin: true})
	}
	m.SetMat(k.stoneMat)
	m.Lathe(x, y, z0, h, [][2]float64{{0, r * 1.12}, {0.06, r * 1.12}, {0.08, r}, {1, r * 0.94}}, n, k.stone, true)
	m.SetMat(MatCut)
	for _, u := range []float64{0.45, 0.97} {
		m.Lathe(x, y, z0+h*u, 0.05, [][2]float64{{0, r * 1.04}, {1, r * 1.04}}, n, k.stone.Scale(0.78), true)
	}
	if h > 0.5 {
		k.slitsRound(x, y, r, z0+h*0.55, z0+h*0.55+math.Min(0.14, h*0.12))
		k.corbels(x, y, z0+h, r*0.95, n)
	}
	k.towerGrow(x, y, z0, r, h, n)
}

func (k *fwdBK) spire(x, y, z0, r, h float64, n int) {
	k.spire2(x, y, z0, r, h, n)
}

func (k *fwdBK) crown(x, y, z0, r float64, n int) {
	m := k.m
	m.SetMat(k.stoneMat)
	m.Lathe(x, y, z0, 0.1, [][2]float64{{0, r * 0.95}, {0.5, r * 1.18}, {1, r * 1.18}}, n, k.stone.Scale(0.9), true)
	for i := 0; i < n; i++ {
		a := (float64(i) + 0.5) / float64(n) * 2 * math.Pi
		px, py := x+math.Cos(a)*r*1.08, y+math.Sin(a)*r*1.08
		f := WorldFrame().At(px, py, z0+0.16).Yaw(a)
		m.BevelBox(f, 0.035, r*0.26, 0.06, 0.01, k.stone, k.stone.Scale(1.12))
	}
}

func (k *fwdBK) crenelBox(x0, y0, x1, y1, z, sz float64) {
	k.m.SetMat(k.stoneMat)
	k.m.Crenel(x0, y0, x1, y1, z, sz, k.stone)
}

func (k *fwdBK) buttress(x, y, dx, dy, z0, h, w float64) {
	m := k.m
	m.SetMat(k.stoneMat)
	f := Frame{v3(x, y, z0), v3(dx, dy, 0), v3(-dy, dx, 0), v3(0, 0, 1)}
	m.Extrude(f, [][2]float64{{0, 0}, {0.2, 0}, {0.2, h * 0.3}, {0.1, h * 0.45}, {0.1, h * 0.75}, {0, h}}, -w, w, 0.008, k.stone.Scale(0.9), k.stone.Scale(0.82))
	m.SetMat(MatPaint)
	k.pinnacle(f.P(0.02, 0, h), 0.8)
}

func (k *fwdBK) flag(x, y, z0, h float64) {
	m := k.m
	m.SetMat(MatPaint)
	m.Rod(v3(x, y, z0), v3(x, y, z0+h), 0.016, 0.01, 5, fwdWoodD)
	m.SetMat(MatCloth)
	pc := k.c.PC
	t := z0 + h*0.97
	m.Face(pc, v3(x, y, t), v3(x+0.02, y-0.34, t-0.03), v3(x+0.02, y-0.24, t-0.1), v3(x+0.02, y-0.34, t-0.18), v3(x, y, t-0.2))
	m.SetMat(MatFlat)
	m.Face(k.trim, v3(x+0.004, y-0.04, t-0.06), v3(x+0.018, y-0.16, t-0.07), v3(x+0.018, y-0.16, t-0.13), v3(x+0.004, y-0.04, t-0.14))
}

func (k *fwdBK) banner(ax int, p, u, z0, z1, w float64) {
	m := k.m
	q := func(o, a, z float64) V3 {
		return fwdBPt(ax, p+o, u+a, z)
	}
	m.SetMat(MatCloth)
	m.Face(k.c.PC, q(0.02, -w/2, z1), q(0.02, w/2, z1), q(0.02, w/2, z0+w*0.4), q(0.02, 0, z0), q(0.02, -w/2, z0+w*0.4))
	m.SetMat(MatFlat)
	zc := (z0 + z1) / 2
	m.Face(k.trim, q(0.026, 0, zc+w*0.4), q(0.026, w*0.28, zc), q(0.026, 0, zc-w*0.4), q(0.026, -w*0.28, zc))
	m.Face(fwdWoodD, q(0.022, -w*0.6, z1), q(0.022, w*0.6, z1), q(0.022, w*0.6, z1+0.025), q(0.022, -w*0.6, z1+0.025))
}

func (k *fwdBK) brazier(x, y, z0, s float64, fire RGB) {
	m := k.m
	m.SetMat(MatMetal)
	for i := 0; i < 3; i++ {
		a := float64(i) / 3 * 2 * math.Pi
		m.Rod(v3(x+math.Cos(a)*0.07*s, y+math.Sin(a)*0.07*s, z0), v3(x, y, z0+0.16*s), 0.012*s, 0.012*s, 4, fwdIron)
	}
	m.Lathe(x, y, z0+0.14*s, 0.08*s, [][2]float64{{0, 0.03 * s}, {0.6, 0.08 * s}, {1, 0.09 * s}}, 6, fwdIron.Scale(0.8), false)
	m.SetMat(MatFlat)
	for i := 0; i < 3; i++ {
		a := float64(i)/3*2*math.Pi + 0.5
		p := v3(x+math.Cos(a)*0.03*s, y+math.Sin(a)*0.03*s, z0+0.2*s)
		m.Glow(fire, p.Add(v3(-0.03*s, 0.03*s, 0)), p.Add(v3(0.03*s, -0.03*s, 0)), v3(x, y, z0+(0.36+0.05*float64(i))*s))
	}
	m.GlowDot(fire.Mix(hexc(0xffffff), 0.3), v3(x, y, z0+0.23*s), 0.04*s)
}

func (k *fwdBK) grave(x, y, z0, s float64, kind int) {
	m := k.m
	m.SetMat(MatCut)
	col := k.stone.Scale(1.15)
	switch kind {
	case 2:
		m.BevelBox(WorldFrame().At(x, y, z0+0.05*s), 0.17*s, 0.08*s, 0.05*s, 0.015*s, col.Scale(0.85), col)
		m.BevelBox(WorldFrame().At(x, y, z0+0.11*s), 0.18*s, 0.09*s, 0.015*s, 0.008*s, col, col.Scale(1.1))
	default:
		f := Frame{v3(x, y, z0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
		if kind == 1 {
			f = f.Roll(0.22)
		}
		m.Extrude(f, [][2]float64{{-0.06 * s, 0}, {0.06 * s, 0}, {0.06 * s, 0.14 * s}, {0.035 * s, 0.19 * s}, {0, 0.2 * s}, {-0.035 * s, 0.19 * s}, {-0.06 * s, 0.14 * s}}, -0.018*s, 0.018*s, 0.006*s, col.Scale(0.85), col)
	}
}

func (k *fwdBK) skulls(x, y, z0 float64, n int, s float64) {
	for i := 0; i < n; i++ {
		a := float64(i) * 2.4
		r := 0.05 * s * math.Sqrt(float64(i))
		p := v3(x+math.Cos(a)*r, y+math.Sin(a)*r, z0+0.05*s+0.03*s*float64((n-i)/4))
		k.m.SetMat(MatPaint)
		k.m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z).Yaw(a), 0.04*s, 0.035*s, 0.04*s, 0.014*s, fwdBone.Scale(0.85+0.1*float64(i%3)/2), fwdBone)
		k.m.SetMat(MatFlat)
		q := p.Add(v3(0.03*s, 0.03*s, 0.005*s))
		k.m.Face(fwdVoid, q.Add(v3(0.012*s, -0.012*s, 0.01*s)), q.Add(v3(-0.012*s, 0.012*s, 0.01*s)), q.Add(v3(-0.012*s, 0.012*s, -0.012*s)), q.Add(v3(0.012*s, -0.012*s, -0.012*s)))
	}
}

func (k *fwdBK) stakes(a, b V3, n int, h, r float64, col RGB, lean float64) {
	d := b.Sub(a)
	nrm := v3(-d.Y, d.X, 0).Norm()
	for i := 0; i < n; i++ {
		u := (float64(i) + 0.5) / float64(n)
		p := a.Add(d.Mul(u))
		hh := h * (0.85 + 0.15*math.Sin(float64(i)*2.3+a.X*7))
		top := p.Add(v3(0, 0, hh)).Add(nrm.Mul(lean * hh * (0.6 + 0.4*math.Sin(float64(i)*1.7))))
		k.m.SetMat(MatBark)
		k.m.Rod(p, top, r, r*0.75, 5, col.Scale(0.9+0.12*math.Sin(float64(i)*1.3)))
		k.m.Rod(top, top.Add(top.Sub(p).Norm().Mul(r*2.2)), r*0.75, 0.002, 5, col.Scale(1.25))
	}
	k.beam(a.Add(v3(0, 0, h*0.4)), b.Add(v3(0, 0, h*0.4)), r*0.45, col.Scale(0.7))
}

func (k *fwdBK) monolith(x, y, z0, h, w float64, col RGB, lean V3, rune RGB) {
	m := k.m
	m.SetMat(MatRock)
	base := v3(x, y, z0)
	top := base.Add(v3(lean.X*h, lean.Y*h, h))
	f := FrameAlong(base, top, v3(1, 0.2, 0))
	l := top.Sub(base).Len()
	sec := func(r, tw float64) [][2]float64 {
		out := make([][2]float64, 5)
		for i := range out {
			a := float64(i)/5*2*math.Pi + tw
			rr := r * (0.82 + 0.3*math.Abs(math.Sin(float64(i)*1.9+x*3)))
			out[i] = [2]float64{math.Cos(a) * rr, math.Sin(a) * rr * 0.8}
		}
		return out
	}
	m.LoftF(f, []float64{0, l * 0.3, l * 0.7, l * 0.93, l}, [][][2]float64{sec(w*1.05, 0), sec(w, 0.12), sec(w*0.82, 0.3), sec(w*0.5, 0.42), sec(w*0.12, 0.5)}, col, true)
	if rune != (RGB{}) {
		m.SetMat(MatFlat)
		for i := 0; i < 3; i++ {
			p := f.P(l*(0.3+0.17*float64(i)), w*0.5, w*0.62)
			q := f.P(l*(0.38+0.17*float64(i)), w*0.2*float64(i%2), w*0.7)
			m.Glow(rune, p, p.Add(v3(0.012, 0.012, 0)), q.Add(v3(0.012, 0.012, 0)), q)
			m.Glow(rune, q, q.Add(v3(0.012, 0.012, 0)), f.P(l*(0.42+0.17*float64(i)), w*0.55, w*0.55).Add(v3(0.012, 0.012, 0)), f.P(l*(0.42+0.17*float64(i)), w*0.55, w*0.55))
		}
	}
}

func (k *fwdBK) tent(x, y, z0, r, h float64, n int, hide, mark RGB) {
	m := k.m
	m.SetMat(MatFur)
	for i := 0; i < n; i++ {
		a0 := (float64(i)+0.5)/float64(n)*2*math.Pi + math.Pi/4
		a1 := (float64(i)+1.5)/float64(n)*2*math.Pi + math.Pi/4
		p0, p1 := v3(x+math.Cos(a0)*r, y+math.Sin(a0)*r, z0), v3(x+math.Cos(a1)*r, y+math.Sin(a1)*r, z0)
		t0, t1 := v3(x+math.Cos(a0)*r*0.1, y+math.Sin(a0)*r*0.1, z0+h), v3(x+math.Cos(a1)*r*0.1, y+math.Sin(a1)*r*0.1, z0+h)
		col := hide.Scale(0.85 + 0.2*float64(i%2))
		if i == n-1 {
			m.SetMat(MatFlat)
			m.Face(fwdVoid, p0, p1, lerp3(p1, t1, 0.55), lerp3(p0, t0, 0.55))
			m.SetMat(MatFur)
			m.Face(col, lerp3(p0, t0, 0.55), lerp3(p1, t1, 0.55), t1, t0)
			m.Face(mark, p0, lerp3(p0, p1, 0.25), lerp3(p0, t0, 0.5))
			continue
		}
		m.Face(col, p0, p1, t1, t0)
		ctr := v3(x, y, z0+h*0.4)
		out := lerp3(p0, p1, 0.5).Sub(ctr)
		out = v3(out.X, out.Y, 0).Norm().Mul(0.008)
		u0, u1 := 0.18+0.1*float64(i%3), 0.42+0.1*float64(i%2)
		qa, qb := lerp3(p0, t0, u0), lerp3(p1, t1, u0)
		qc, qd := lerp3(p0, t0, u1), lerp3(p1, t1, u1)
		pc := col.Scale(ternF(i%2 == 0, 0.78, 1.15))
		m.Face(pc, lerp3(qa, qb, 0.2).Add(out), lerp3(qa, qb, 0.75).Add(out), lerp3(qc, qd, 0.7).Add(out), lerp3(qc, qd, 0.25).Add(out))
		m.SetMat(MatPaint)
		m.Groove(lerp3(p0, t0, 0.05).Add(out), lerp3(p0, t0, 0.9).Add(out), out.Norm(), 0.006, fwdLeath)
		m.SetMat(MatFur)
	}
	m.SetMat(MatBark)
	for i := 0; i < n; i += 2 {
		a := (float64(i)+0.5)/float64(n)*2*math.Pi + math.Pi/4
		m.Rod(v3(x+math.Cos(a)*r*0.12, y+math.Sin(a)*r*0.12, z0+h*0.96), v3(x-math.Cos(a)*r*0.22, y-math.Sin(a)*r*0.22, z0+h*1.22), 0.014, 0.008, 4, fwdWoodD)
	}
	k.tentGrow(x, y, z0, r, h)
}

func (k *fwdBK) crate(x, y, z0, s float64) {
	k.m.SetMat(MatPlank)
	k.m.BevelBox(WorldFrame().At(x, y, z0+s/2).Yaw(x*3+y), s/2, s/2, s/2, s*0.06, fwdWood, fwdWood.Scale(1.25))
}

func (k *fwdBK) barrel(x, y, z0, s float64) {
	k.m.SetMat(MatPlank)
	k.m.Lathe(x, y, z0, s*1.3, [][2]float64{{0, s * 0.42}, {0.5, s * 0.52}, {1, s * 0.42}}, 8, fwdWood.Scale(1.1), true)
	k.m.SetMat(MatMetal)
	for _, u := range []float64{0.2, 0.8} {
		k.m.Lathe(x, y, z0+s*1.3*u, s*0.08, [][2]float64{{0, s * 0.49}, {1, s * 0.49}}, 8, fwdIron, false)
	}
}

func (k *fwdBK) deadTree(x, y, z0, h float64, col RGB) {
	m := k.m
	m.SetMat(MatBark)
	top := v3(x+h*0.1, y-h*0.06, z0+h*0.6)
	m.Rod(v3(x, y, z0), top, h*0.07, h*0.04, 6, col)
	for i := 0; i < 4; i++ {
		a := float64(i)*1.7 + x*5
		e := top.Add(v3(math.Cos(a)*h*0.28, math.Sin(a)*h*0.28, h*(0.2+0.1*float64(i%2))))
		m.Rod(lerp3(v3(x, y, z0), top, 0.7+0.1*float64(i%2)), e, h*0.03, h*0.012, 5, col.Scale(0.9))
		m.Rod(e, e.Add(v3(math.Cos(a+0.9)*h*0.14, math.Sin(a+0.9)*h*0.14, h*0.1)), h*0.012, 0.002, 4, col.Scale(0.85))
	}
}

func (k *fwdBK) obelisk(x, y, z0, h, w float64, col, cap RGB) {
	m := k.m
	m.SetMat(MatCut)
	m.Lathe(x, y, z0, h, [][2]float64{{0, w * 1.5}, {0.05, w * 1.5}, {0.06, w}, {0.88, w * 0.72}}, 4, col, true)
	m.SetMat(MatPaint)
	m.Lathe(x, y, z0+h*0.88, h*0.12, [][2]float64{{0, w * 0.72}, {1, 0}}, 4, cap, false)
}

func (k *fwdBK) pyramid(x, y, z0, w, h float64, n int, col RGB, mat Mat) {
	for i := 0; i < n; i++ {
		u := float64(i) / float64(n)
		ww := w * (1 - u*0.92)
		k.pw3Box(x-ww, y-ww, x+ww, y+ww, z0+h*u, z0+h*(u+1/float64(n)), true)
		k.m.SetMat(mat)
		k.m.BevelBox(WorldFrame().At(x, y, z0+h*(u+0.5/float64(n))), ww, ww, h/float64(n)/2, 0.01, col.Scale(1-0.03*float64(i%2)), col.Scale(1.12))
	}
}

func (k *fwdBK) fence(a, b V3, n int, h float64, col RGB) {
	m := k.m
	m.SetMat(MatMetal)
	for i := 0; i <= n; i++ {
		p := lerp3(a, b, float64(i)/float64(n))
		m.Rod(p, p.Add(v3(0, 0, h)), 0.008, 0.008, 4, col)
		fwdSpike(m, p.Add(v3(0, 0, h)), p.Add(v3(0, 0, h+0.05)), 0.012, col)
	}
	for _, u := range []float64{0.25, 0.85} {
		m.Rod(a.Add(v3(0, 0, h*u)), b.Add(v3(0, 0, h*u)), 0.007, 0.007, 4, col)
	}
}

func (k *fwdBK) star(ax int, p, u, z, r float64, col RGB) {
	n := v3(1, 0, 0)
	if ax == 1 {
		n = v3(0, 1, 0)
	}
	fwdStar(k.m, fwdBPt(ax, p+0.01, u, z), n, r, col)
}

func (k *fwdBK) done() {
	s := k.s
	k.m.Transform(func(p V3) V3 {
		return p.Add(v3(s/2, s/2, 0))
	})
}

func (k *fwdBK) frustum4(x, y, z0, w0, w1, h float64, col RGB) {
	c0 := []V3{v3(x-w0, y-w0, z0), v3(x+w0, y-w0, z0), v3(x+w0, y+w0, z0), v3(x-w0, y+w0, z0)}
	c1 := []V3{v3(x-w1, y-w1, z0+h), v3(x+w1, y-w1, z0+h), v3(x+w1, y+w1, z0+h), v3(x-w1, y+w1, z0+h)}
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		if w1 < 1e-6 {
			k.m.Face(col.Scale(0.9+0.1*float64(i%2)), c0[i], c0[j], c1[0])
		} else {
			k.m.Face(col.Scale(0.9+0.1*float64(i%2)), c0[i], c0[j], c1[j], c1[i])
		}
	}
	if w1 >= 1e-6 {
		k.m.Face(col.Scale(1.1), c1...)
	}
}

func (k *fwdBK) roofX(x0, y0, x1, y1, z, h, o float64, col RGB, mat Mat) {
	m := k.m
	k.pw3RoofX(x0, y0, x1, y1, z, h, o, 0)
	ym := (y0 + y1) / 2
	hw := (y1 - y0) / 2
	rows := 5 + int(math.Min(4, h*5))
	m.SetMat(mat)
	for _, s := range []float64{-1, 1} {
		eave := func(x float64) V3 {
			return v3(x, ym+s*(hw+o), z-o*0.4)
		}
		ridge := func(x float64) V3 {
			return v3(x, ym, z+h)
		}
		P := func(x, t float64) V3 {
			return lerp3(eave(x), ridge(x), t)
		}
		nrm := v3(0, s*h, hw+o).Norm()
		for i := 0; i < rows; i++ {
			t0, t1 := float64(i)/float64(rows), float64(i+1)/float64(rows)+0.02
			lip := nrm.Mul(0.014)
			cc := col.Scale(0.9 + 0.08*float64(i%2))
			a, b := P(x0-o, t0).Add(lip), P(x1+o, t0).Add(lip)
			m.Face(cc, a, b, P(x1+o, math.Min(1, t1)), P(x0-o, math.Min(1, t1)))
			m.Face(cc.Scale(0.7), P(x0-o, t0), P(x1+o, t0), b, a)
		}
		m.SetMat(MatPlank)
		e0, e1 := eave(x0-o), eave(x1+o)
		m.Face(fwdWoodD, e0, e1, e1.Add(v3(0, 0, -0.035)), e0.Add(v3(0, 0, -0.035)))
		m.SetMat(mat)
	}
	for _, x := range []float64{x0, x1} {
		m.SetMat(k.stoneMat)
		m.Face(k.stone.Scale(0.95), v3(x, y0, z), v3(x, y1, z), v3(x, ym, z+h*0.97))
		m.SetMat(MatFlat)
		d := ternF(x > x0, 0.004, -0.004)
		vz := z + h*0.42
		m.Face(fwdVoid, v3(x+d, ym-0.035, vz), v3(x+d, ym+0.035, vz), v3(x+d, ym+0.035, vz+0.06), v3(x+d, ym, vz+0.085), v3(x+d, ym-0.035, vz+0.06))
	}
	m.SetMat(MatPaint)
	for _, x := range []float64{x0 - o - 0.01, x1 + o + 0.01} {
		for _, s := range []float64{-1, 1} {
			k.beam(v3(x, ym+s*(hw+o), z-o*0.4), v3(x, ym, z+h+0.01), 0.018, k.roof.Scale(0.6))
		}
	}
	m.BevelBox(WorldFrame().At((x0+x1)/2, ym, z+h+0.012), (x1-x0)/2+o+0.01, 0.028, 0.02, 0.008, k.roof.Scale(0.65), k.roof.Scale(0.75))
	k.roofGrow(x0, y0, x1, y1, z, h, o, mat)
	if k.age >= 1 {
		for _, x := range []float64{x0 - o, x1 + o} {
			fwdSpike(m, v3(x, ym, z+h+0.02), v3(x, ym, z+h+0.12), 0.016, k.trim)
		}
	}
}

func (k *fwdBK) roofY(x0, y0, x1, y1, z, h, o float64, col RGB, mat Mat) {
	t := NewMesh()
	kk := *k
	kk.m = t
	kk.noRec = true
	k.pw3RoofX(x0, y0, x1, y1, z, h, o, 1)
	kk.roofX(y0, x0, y1, x1, z, h, o, col, mat)
	t.Transform(func(p V3) V3 {
		return v3(p.Y, p.X, p.Z)
	})
	k.m.Append(t)
	k.m.Begin(1)
}

func (k *fwdBK) walls(x0, y0, x1, y1, z0, z1 float64) {
	m := k.m
	k.pw3Rec(x0, y0, x1, y1, z0, z1)
	k.box(x0, y0, z0, x1, y1, z1, k.stone, k.stoneMat)
	k.courses(x0, y0, x1, y1, z0, z1)
	h := z1 - z0
	ith := k.stone.Scale(1.12)
	m.SetMat(MatCut)
	for _, c := range [][2]float64{{x1, y1}, {x1, y0}, {x0, y1}} {
		n := int(h / 0.09)
		for i := 0; i < n; i++ {
			z := z0 + (float64(i)+0.5)*h/float64(n)
			lx, ly := 0.035, 0.022
			if i%2 == 1 {
				lx, ly = ly, lx
			}
			m.BevelBox(WorldFrame().At(c[0]-math.Copysign(lx-0.012, c[0]-x0-0.0001), c[1]-math.Copysign(ly-0.012, c[1]-y0-0.0001), z), lx, ly, h/float64(n)*0.42, 0.006, ith, ith.Scale(1.05))
		}
	}
	for _, u := range []float64{0.55, 1} {
		z := z0 + h*u
		th := ternF(u == 1, 0.03, 0.018)
		m.BevelBox(WorldFrame().At((x0+x1)/2, (y0+y1)/2, z-th), (x1-x0)/2+0.015, (y1-y0)/2+0.015, th, 0.006, k.stone.Scale(0.85), k.stone.Scale(0.95))
	}
}

func (k *fwdBK) sill(ax int, p, u, z0, z1, w float64) {
	m := k.m
	m.SetMat(MatCut)
	for i, z := range []float64{z0 - w*0.25, z1 + w*0.35} {
		q := fwdBPt(ax, p+0.02, u, z)
		hx, hy := 0.022, w*0.8
		if ax == 1 {
			hx, hy = hy, hx
		}
		m.BevelBox(WorldFrame().At(q.X, q.Y, q.Z), hx, hy, 0.014+0.006*float64(i), 0.005, k.stone.Scale(1.15), k.stone.Scale(1.2))
	}
}

func (k *fwdBK) steps(ax int, p, u, w float64) {
	m := k.m
	m.SetMat(MatCut)
	for i := 0; i < 2; i++ {
		q := fwdBPt(ax, p+0.05+0.05*float64(1-i), u, 0.06+0.02+0.03*float64(i))
		hx, hy := 0.03+0.05*float64(1-i), w*0.75
		if ax == 1 {
			hx, hy = hy, hx
		}
		m.BevelBox(WorldFrame().At(q.X, q.Y, q.Z), hx, hy, 0.02, 0.006, k.stone.Scale(0.9), k.stone.Scale(1.05))
	}
}

func (k *fwdBK) spire2(x, y, z0, r, h float64, n int) {
	m := k.m
	m.SetMat(k.roofMat)
	rings := 5
	for i := 0; i < rings; i++ {
		u0, u1 := float64(i)/float64(rings), float64(i+1)/float64(rings)
		cw := r * 1.18 * (1 - u0*0.97)
		rb := r * 1.18 * (1 - u1*0.97)
		m.Lathe(x, y, z0+h*u0, h*(u1-u0)+0.004, [][2]float64{{0, cw * 1.05}, {0.08, cw}, {1, rb}}, n, k.roof.Scale(0.9+0.08*float64(i%2)), false)
	}
	if r > 0.12 {
		for _, a := range []float64{0, math.Pi / 2} {
			zz := z0 + h*0.22
			rr := r * 1.18 * (1 - 0.22*0.97)
			p := v3(x+math.Cos(a)*rr*0.95, y+math.Sin(a)*rr*0.95, zz)
			f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(a)
			m.SetMat(k.roofMat)
			m.BevelBox(f.At(0, 0, 0.04), 0.03, r*0.22, 0.04, 0.006, k.stone, k.stone.Scale(1.1))
			m.Face(k.roof, f.P(0.035, -r*0.26, 0.08), f.P(0.035, r*0.26, 0.08), f.P(0.0, 0, 0.14))
			m.SetMat(MatFlat)
			m.Glow(k.glow, f.P(0.032, -r*0.1, 0.02), f.P(0.032, r*0.1, 0.02), f.P(0.032, r*0.1, 0.07), f.P(0.032, -r*0.1, 0.07))
		}
	}
	m.SetMat(MatMetal)
	m.Lathe(x, y, z0+h*0.97, 0.05, [][2]float64{{0, 0.012}, {0.5, 0.028}, {1, 0.012}}, 6, k.trim, true)
	m.Rod(v3(x, y, z0+h*0.97), v3(x, y, z0+h+0.16), 0.01, 0.004, 4, k.trim)
	m.Rod(v3(x-0.04, y, z0+h+0.09), v3(x+0.04, y, z0+h+0.09), 0.006, 0.006, 4, k.trim)
}

func (k *fwdBK) slitsRound(x, y, r, z0, z1 float64) {
	m := k.m
	m.SetMat(MatFlat)
	for _, a := range []float64{0.15, 0.78, 1.42} {
		c, s := math.Cos(a), math.Sin(a)
		p := v3(x+c*(r*0.95+0.006), y+s*(r*0.95+0.006), 0)
		t := v3(-s, c, 0).Mul(0.016)
		m.Face(fwdVoid, p.Add(t).Add(v3(0, 0, z0)), p.Sub(t).Add(v3(0, 0, z0)), p.Sub(t).Add(v3(0, 0, z1)), p.Add(t).Add(v3(0, 0, z1)))
	}
}

func (k *fwdBK) corbels(x, y, z, r float64, n int) {
	m := k.m
	m.SetMat(MatCut)
	for i := 0; i < n; i++ {
		a := (float64(i) + 0.5) / float64(n) * 2 * math.Pi
		f := WorldFrame().At(x+math.Cos(a)*r*1.02, y+math.Sin(a)*r*1.02, z).Yaw(a)
		m.Extrude(Frame{f.O, f.Y, f.X.Mul(-1), f.Z}, [][2]float64{{0, -0.08}, {0.012, -0.08}, {0.04, 0}, {0, 0}}, -0.018, 0.018, 0.004, k.stone.Scale(0.85), k.stone.Scale(0.95))
	}
}

func (k *fwdBK) pinnacle(p V3, s float64) {
	m := k.m
	m.SetMat(MatCut)
	m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z+0.06*s), 0.035*s, 0.035*s, 0.06*s, 0.008*s, k.stone.Scale(1.05), k.stone.Scale(1.1))
	m.Lathe(p.X, p.Y, p.Z+0.12*s, 0.16*s, [][2]float64{{0, 0.045 * s}, {1, 0}}, 4, k.stone.Scale(0.95), false)
	fwdSpike(m, p.Add(v3(0, 0, 0.26*s)), p.Add(v3(0, 0, 0.32*s)), 0.012*s, k.stone.Scale(1.2))
}

func (k *fwdBK) lamp(x, y, h float64, col RGB) {
	m := k.m
	m.SetMat(MatMetal)
	m.Rod(v3(x, y, 0.06), v3(x, y, 0.06+h), 0.012, 0.009, 5, fwdIron)
	m.Rod(v3(x, y, 0.06+h), v3(x+0.07, y, 0.06+h), 0.007, 0.007, 4, fwdIron)
	m.LoftF(FrameAlong(v3(x+0.07, y, 0.06+h-0.01), v3(x+0.07, y, 0), v3(1, 0, 0)), []float64{0, 0.02, 0.07, 0.09}, [][][2]float64{fwdSecN(0.014, 0.014, 4), fwdSecN(0.03, 0.03, 4), fwdSecN(0.03, 0.03, 4), fwdSecN(0.018, 0.018, 4)}, fwdIron.Scale(0.8), true)
	m.SetMat(MatFlat)
	m.GlowDot(col, v3(x+0.07, y, 0.06+h-0.055), 0.03)
}

func (k *fwdBK) stonewing(x, y, z, s float64, face float64) {
	m := k.m
	f := WorldFrame().At(x, y, z).Yaw(face)
	m.SetMat(MatCut)
	m.BevelBox(f.At(0, 0, 0.05*s), 0.06*s, 0.06*s, 0.05*s, 0.01*s, k.stone.Scale(0.9), k.stone)
	col := k.stone.Scale(0.75)
	m.LoftF(Frame{f.P(0, 0, 0.1*s), f.Z, f.Y, f.X.Mul(-1)}, []float64{0, 0.06 * s, 0.12 * s}, [][][2]float64{secOctC(0.06*s, 0.05*s, 0.015*s), secOctC(0.07*s, 0.06*s, 0.018*s), secOctC(0.04*s, 0.04*s, 0.01*s)}, col, true)
	fwdBatHead(m, FrameAlong(f.P(0.01*s, 0, 0.21*s), f.P(0.08*s, 0, 0.2*s), v3(0, 0, 1)), 0.35*s, col, col.Scale(0.8), k.glow, 0.3)
	for _, d := range []float64{-1, 1} {
		w0 := f.P(-0.01*s, d*0.03*s, 0.18*s)
		m.Face(col.Scale(0.9), w0, f.P(-0.05*s, d*0.14*s, 0.28*s), f.P(-0.06*s, d*0.12*s, 0.12*s))
	}
}

func (k *fwdBK) ageDecor(kind BKind) {
	if kind == BWall || kind == BGate || kind == BFarm {
		return
	}
	g := k.s / 2
	ag := int(k.age)
	spots := [][2]float64{{g * 0.9, g * 0.9}, {g * 0.9, -g * 0.9}, {-g * 0.9, g * 0.9}}
	for i := 0; i <= ag && i < len(spots); i++ {
		x, y := spots[i][0], spots[i][1]
		if k.kindProp(kind, i, x, y) {
			continue
		}
		switch k.c.F.Key {
		case "fhb_cults":
			switch i {
			case 0:
				k.brazier(x, y, 0.06, 0.9, fwdCHFire)
			case 1:
				m := k.m
				m.SetMat(MatMetal)
				m.Rod(v3(x, y, 0.06), v3(x, y, 0.6), 0.014, 0.01, 5, fwdCHIron)
				fwdSkull(m, v3(x, y, 0.64), 0.7, fwdBone, RGB{})
				fwdStar(m, v3(x+0.015, y, 0.45), v3(1, 0, 0), 0.07, fwdBrass)
			default:
				k.flag(x, y, 0.06, 0.6)
			}
		case "fhb_horned":
			switch i {
			case 0:
				k.bmTotem(x, y, 0.06, 0.45)
			case 1:
				k.skulls(x, y, 0.06, 5, 1)
			default:
				k.monolith(x, y, 0.04, 0.4, 0.07, fwdBMRock, v3(0, 0, 0), k.glow)
			}
		default:
			switch i {
			case 0:
				k.lamp(x, y, 0.42, k.glow)
			case 1:
				k.grave(x, y, 0.06, 1.1, 1)
				k.grave(x-0.12, y+0.06, 0.06, 0.9, 0)
			default:
				k.stonewing(x, y, 0.06, 1.1, math.Pi/4)
			}
		}
	}
}

func (k *fwdBK) roseWin(ax int, p, u, z, r float64) {
	m := k.m
	n := v3(1, 0, 0)
	if ax == 1 {
		n = v3(0, 1, 0)
	}
	c := fwdBPt(ax, p+0.012, u, z)
	m.SetMat(MatCut)
	m.Torus(c, n, r, r*0.14, 12, 4, k.stone.Scale(1.15))
	m.SetMat(MatFlat)
	var pts []V3
	t := v3(-n.Y, n.X, 0)
	for i := 0; i < 12; i++ {
		a := float64(i) / 12 * 2 * math.Pi
		pts = append(pts, c.Add(t.Mul(math.Cos(a)*r)).Add(v3(0, 0, math.Sin(a)*r)))
	}
	m.Glow(k.glow, pts...)
	o := n.Mul(0.004)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * math.Pi
		d := t.Mul(math.Cos(a)).Add(v3(0, 0, math.Sin(a)))
		e := v3(0, 0, 0.006)
		if math.Abs(d.Z) > 0.7 {
			e = t.Mul(0.006)
		}
		m.Face(k.stone.Scale(0.55), c.Add(o).Add(d.Mul(r)).Add(e), c.Add(o).Sub(d.Mul(r)).Add(e), c.Add(o).Sub(d.Mul(r)).Sub(e), c.Add(o).Add(d.Mul(r)).Sub(e))
	}
	o = n.Mul(0.006)
	m.Face(k.stone.Scale(0.6), c.Add(o).Add(t.Mul(r*0.25)), c.Add(o).Add(v3(0, 0, r*0.25)), c.Add(o).Sub(t.Mul(r*0.25)), c.Add(o).Sub(v3(0, 0, r*0.25)))
}

func (k *fwdBK) flyingButtress(a, b V3, w float64) {
	m := k.m
	top := v3(a.X, a.Y, b.Z-0.05)
	k.box(a.X-w, a.Y-w, a.Z, a.X+w, a.Y+w, top.Z, k.stone.Scale(0.92), k.stoneMat)
	k.pinnacle(top, 1)
	mid := lerp3(top, b, 0.5).Add(v3(0, 0, 0.06))
	path := Spline([]V3{top.Add(v3(0, 0, -0.04)), mid, b}, 4)
	m.SetMat(MatCut)
	m.SweepF(path, v3(0, 0, 1), func(_ int, u float64) [][2]float64 {
		return secOctC(w*1.2, 0.05, 0.012)
	}, k.stone.Scale(0.95), true)
}

func (k *fwdBK) greatTree(x, y, h float64) {
	m := k.m
	col := fwdBMBranch
	m.SetMat(MatBark)
	for i := 0; i < 5; i++ {
		a := float64(i)/5*2*math.Pi + 0.4
		m.Rod(v3(x+math.Cos(a)*h*0.03, y+math.Sin(a)*h*0.03, 0.06+h*0.12), v3(x+math.Cos(a)*h*0.2, y+math.Sin(a)*h*0.2, 0.04), h*0.045, h*0.012, 5, col.Scale(0.9))
	}
	pts := Spline([]V3{v3(x, y, 0.04), v3(x+h*0.04, y-h*0.02, h*0.3), v3(x-h*0.02, y+h*0.03, h*0.55), v3(x+h*0.05, y, h*0.72)}, 3)
	m.SweepF(pts, v3(1, 0, 0), func(_ int, u float64) [][2]float64 {
		r := h * (0.09 - 0.05*u)
		return fwdSecN(r, r*0.85, 7)
	}, col, true)
	m.SetMat(MatFlat)
	m.Face(fwdVoid, v3(x+h*0.075, y-h*0.03, h*0.18), v3(x+h*0.075, y+h*0.03, h*0.18), v3(x+h*0.07, y+h*0.02, h*0.32), v3(x+h*0.07, y-h*0.02, h*0.32))
	m.SetMat(MatBark)
	top := pts[len(pts)-1]
	for i := 0; i < 4; i++ {
		a := float64(i)*1.6 + 0.3
		b0 := lerp3(pts[len(pts)/2], top, 0.3+0.2*float64(i%2))
		e := b0.Add(v3(math.Cos(a)*h*0.35, math.Sin(a)*h*0.35, h*(0.12+0.08*float64(i%2))))
		m.Rod(b0, e, h*0.03, h*0.008, 5, col.Scale(0.95))
		for j := 0; j < 2; j++ {
			aa := a + float64(j*2-1)*0.7
			m.Rod(e, e.Add(v3(math.Cos(aa)*h*0.14, math.Sin(aa)*h*0.14, h*0.1)), h*0.008, h*0.002, 4, col.Scale(0.85))
		}
	}
}

func (k *fwdBK) lodge(x, y, l, w, h float64) {
	m := k.m
	n := int(l/0.22) + 2
	hide := fwdBMHide
	for i := 0; i < n; i++ {
		xx := x - l/2 + l*float64(i)/float64(n-1)
		for _, s := range []float64{-1, 1} {
			a := v3(xx, y+s*w, 0.05)
			b := v3(xx, y-s*0.06*w, 0.06+h+0.12)
			m.SetMat(MatBark)
			m.Rod(a, b, 0.018, 0.012, 5, fwdBMBranch.Scale(0.9+0.1*float64(i%2)))
		}
	}
	m.SetMat(MatBark)
	m.Rod(v3(x-l/2-0.05, y, 0.06+h), v3(x+l/2+0.05, y, 0.06+h), 0.02, 0.02, 5, fwdBMBranch)
	m.SetMat(MatFur)
	for i := 0; i < n-1; i++ {
		x0 := x - l/2 + l*float64(i)/float64(n-1)
		x1 := x - l/2 + l*float64(i+1)/float64(n-1)
		for _, s := range []float64{-1, 1} {
			col := hide.Scale(0.85 + 0.12*float64((i+int(s+1))%2))
			lo0, lo1 := v3(x0, y+s*w*0.96, 0.07), v3(x1, y+s*w*0.96, 0.07)
			hi0, hi1 := v3(x0, y, 0.06+h), v3(x1, y, 0.06+h)
			sag := v3(0, -s*0.025, 0)
			mid0, mid1 := lerp3(lo0, hi0, 0.5).Add(sag), lerp3(lo1, hi1, 0.5).Add(sag)
			m.Face(col, lo0, lo1, mid1, mid0)
			m.Face(col.Scale(0.95), mid0, mid1, hi1, hi0)
			if i%2 == 0 {
				p := lerp3(lerp3(lo0, hi0, 0.3), lerp3(lo1, hi1, 0.3), 0.5).Add(v3(0, s*0.012, 0.004))
				m.Face(col.Scale(0.7), p.Add(v3(-0.05, 0, -0.04)), p.Add(v3(0.05, 0, -0.04)), p.Add(v3(0.04, -s*0.02, 0.04)), p.Add(v3(-0.05, -s*0.02, 0.04)))
			}
		}
	}
	fx := x + l/2
	m.Face(hide.Scale(0.8), v3(fx, y-w, 0.06), v3(fx, y+w, 0.06), v3(fx, y, 0.06+h))
	m.SetMat(MatFlat)
	m.Face(fwdVoid, v3(fx+0.004, y-w*0.35, 0.06), v3(fx+0.004, y+w*0.35, 0.06), v3(fx+0.004, y, 0.06+h*0.6))
	fwdSkull(m, v3(fx+0.02, y, 0.06+h*0.72), 0.7*math.Max(1, w/0.35), fwdBone, RGB{})
	fwdGoatHorns(m, v3(fx+0.02, y+0.03, 0.06+h*0.76), v3(fx+0.02, y-0.03, 0.06+h*0.76), 0.65*math.Max(1, w/0.35), 2, fwdHornCol, 1.1)
	for _, s := range []float64{-1, 1} {
		fwdHorn(m, []V3{v3(fx+0.08, y+s*w*0.55, 0.05), v3(fx+0.1, y+s*w*0.5, 0.06+h*0.5), v3(fx+0.09, y+s*w*0.12, 0.06+h*0.85)}, 0.025, fwdBone.Scale(0.9))
	}
	m.SetMat(MatBark)
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(x-l/2-0.03, y+s*w*1.0, 0.08), v3(x+l/2+0.03, y+s*w*1.0, 0.085), 0.035, 0.032, 7, fwdBMBranch.Scale(1.05))
		for i := 0; i < int(l/0.25)+1; i++ {
			xx := x - l/2 + 0.12 + 0.25*float64(i)
			m.SetMat(MatRock)
			m.BevelBox(WorldFrame().At(xx, y+s*w*1.12, 0.08).Yaw(float64(i)), 0.04, 0.035, 0.025, 0.012, fwdBMRock, fwdBMRock.Scale(1.1))
			m.SetMat(MatBark)
		}
	}
	m.SetMat(MatPaint)
	for i := 1; i < n; i += 2 {
		xx := x - l/2 + l*float64(i)/float64(n-1)
		for _, s := range []float64{-1, 1} {
			for _, u := range []float64{0.5} {
				p := v3(xx, y+s*w*(1-u)*0.98, 0.06+h*u+0.01)
				m.Torus(p, v3(0, -s*0.7, 0.7).Norm(), 0.02, 0.005, 6, 3, fwdLeath)
			}
		}
	}
	m.SetMat(MatFlat)
	m.Face(fwdVoid, v3(x+l*0.25, y+0.01, 0.06+h*0.93), v3(x+l*0.4, y+0.01, 0.06+h*0.93), v3(x+l*0.4, y+0.07, 0.06+h*0.83), v3(x+l*0.25, y+0.07, 0.06+h*0.83))
	m.GlowDot(hexc(0xff9040), v3(fx+0.006, y, 0.12), 0.05)
	m.SetMat(MatBark)
	bx := x - l/2
	m.SetMat(MatFur)
	m.Face(hide.Scale(0.75), v3(bx, y-w, 0.06), v3(bx, y+w, 0.06), v3(bx, y, 0.06+h))
	k.lodgeGrow(x, y, l, w, h)
}

func (k *fwdBK) stall(x, y, l, w, h float64, hide RGB) {
	m := k.m
	for _, dx := range []float64{-l / 2, l / 2} {
		for _, s := range []float64{-1, 1} {
			m.SetMat(MatBark)
			m.Rod(v3(x+dx, y+s*w, 0.06), v3(x+dx, y, 0.06+h), 0.013, 0.011, 5, fwdWoodD)
		}
	}
	m.SetMat(MatBark)
	m.Rod(v3(x-l/2-0.04, y, 0.06+h), v3(x+l/2+0.04, y, 0.06+h), 0.012, 0.012, 4, fwdWoodD)
	m.SetMat(MatFur)
	for _, s := range []float64{-1, 1} {
		lo := 0.06 + h*0.35
		m.Face(hide.Scale(0.9+0.1*s), v3(x-l/2, y+s*w*0.68, lo), v3(x+l/2, y+s*w*0.68, lo), v3(x+l/2, y, 0.06+h), v3(x-l/2, y, 0.06+h))
		m.Face(hide.Scale(0.7), v3(x-l/2, y+s*w*0.68, lo), v3(x+l/2, y+s*w*0.68, lo), v3(x+l/2, y+s*w*0.72, lo-0.05), v3(x-l/2, y+s*w*0.72, lo-0.05))
	}
	m.SetMat(MatPlank)
	m.BevelBox(WorldFrame().At(x, y, 0.06+h*0.28), l*0.42, w*0.45, 0.015, 0.005, fwdWood, fwdWood.Scale(1.15))
	for _, dx := range []float64{-l * 0.36, l * 0.36} {
		m.Rod(v3(x+dx, y, 0.06), v3(x+dx, y, 0.06+h*0.27), 0.01, 0.01, 4, fwdWoodD)
	}
}

func (k *fwdBK) hideFrame(x, y, s float64, yaw float64, hide RGB) {
	m := k.m
	f := WorldFrame().At(x, y, 0.06).Yaw(yaw)
	m.SetMat(MatBark)
	for _, d := range []float64{-1, 1} {
		m.Rod(f.P(0, d*0.14*s, 0), f.P(0, d*0.14*s, 0.42*s), 0.01, 0.009, 4, fwdBMBranch)
	}
	m.Rod(f.P(0, -0.16*s, 0.4*s), f.P(0, 0.16*s, 0.4*s), 0.009, 0.009, 4, fwdBMBranch)
	m.Rod(f.P(0, -0.16*s, 0.1*s), f.P(0, 0.16*s, 0.1*s), 0.009, 0.009, 4, fwdBMBranch)
	m.SetMat(MatFur)
	m.Face(hide, f.P(0.005, -0.12*s, 0.38*s), f.P(0.005, 0.12*s, 0.38*s), f.P(0.005, 0.1*s, 0.24*s), f.P(0.005, 0.13*s, 0.12*s), f.P(0.005, -0.13*s, 0.12*s), f.P(0.005, -0.1*s, 0.25*s))
}

func (k *fwdBK) cage(x, y, s float64) {
	m := k.m
	m.SetMat(MatMetal)
	n := 8
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		p := v3(x+math.Cos(a)*0.12*s, y+math.Sin(a)*0.12*s, 0.06)
		m.Rod(p, p.Add(v3(0, 0, 0.32*s)), 0.006, 0.006, 4, fwdCHIron)
	}
	m.Torus(v3(x, y, 0.06+0.32*s), v3(0, 0, 1), 0.12*s, 0.012, 8, 3, fwdCHIron.Scale(1.2))
	m.Torus(v3(x, y, 0.08), v3(0, 0, 1), 0.12*s, 0.012, 8, 3, fwdCHIron.Scale(1.2))
	fwdSpike(m, v3(x, y, 0.06+0.32*s), v3(x, y, 0.06+0.42*s), 0.02*s, fwdBrass)
	fwdSkull(m, v3(x, y, 0.1), 0.6*s, fwdBone, RGB{})
}

func (k *fwdBK) armorStand(x, y, s float64, plate, trim RGB) {
	m := k.m
	m.SetMat(MatPlank)
	m.Rod(v3(x, y, 0.06), v3(x, y, 0.06+0.5*s), 0.012, 0.01, 4, fwdWoodD)
	m.Rod(v3(x, y-0.12*s, 0.06+0.38*s), v3(x, y+0.12*s, 0.06+0.38*s), 0.01, 0.01, 4, fwdWoodD)
	m.SetMat(MatPaint)
	m.LoftF(FrameAlong(v3(x, y, 0.06+0.18*s), v3(x, y, 1), v3(1, 0, 0)), []float64{0, 0.1 * s, 0.2 * s}, [][][2]float64{fwdSecKeel(0.16*s, 0.1*s, 0.01*s), fwdSecKeel(0.2*s, 0.12*s, 0.015*s), fwdSecKeel(0.22*s, 0.1*s, 0.01*s)}, plate, true)
	fwdHelm(m, v3(x, y, 0.06+0.52*s), 0.8*s, plate, trim, RGB{})
	fwdShield(m, Frame{v3(x+0.04*s, y+0.12*s, 0.06+0.28*s), v3(0.4, 1, 0).Norm(), v3(-1, 0.4, 0).Norm(), v3(0, 0, 1)}, 0.55*s, 3, plate, trim, trim)
}

func (k *fwdBK) trilithon(x, y, h, w, yaw float64) {
	m := k.m
	f := WorldFrame().At(x, y, 0).Yaw(yaw)
	for _, d := range []float64{-1, 1} {
		p := f.P(0, d*w/2, 0)
		k.monolith(p.X, p.Y, 0.04, h, 0.09, fwdBMRock, v3(0, 0, 0), k.glow)
	}
	m.SetMat(MatRock)
	m.BevelBox(f.At(0, 0, h+0.05), 0.08, w/2+0.12, 0.06, 0.02, fwdBMRock.Scale(0.95), fwdBMRock.Scale(1.08))
	fwdSkull(m, f.P(0.09, 0, h+0.02), 0.8, fwdBone, k.glow)
}

func fwdBMQuarry(b *fwdBK, g, hk float64) {
	m := b.m
	for i, p := range [][3]float64{{-0.45, -0.4, 0.95}, {-0.05, -0.65, 0.6}, {-0.7, 0.15, 0.6}} {
		b.monolith(g*p[0], g*p[1], 0.04, p[2]*hk, g*(0.36-0.06*float64(i)), fwdBMRock.Scale(0.9), v3(0, 0, 0), RGB{})
	}
	for i := 0; i < 3; i++ {
		e := g * (0.32 - 0.08*float64(i))
		b.box(g*0.05-e, -g*0.05-e*0.8, 0.06+0.04*float64(i), g*0.05+e, -g*0.05+e*0.8, 0.06+0.04*float64(i+1), fwdBMRock.Scale(1.15-0.08*float64(i)), MatCut)
	}
	m.SetMat(MatFlat)
	m.Face(fwdVoid, v3(-g*0.2, -g*0.25, 0.061), v3(g*0.0, -g*0.25, 0.061), v3(g*0.0, -g*0.1, 0.061), v3(-g*0.2, -g*0.1, 0.061))
	cx, cy := g*0.45, g*0.05
	for _, d := range []float64{-1, 1} {
		b.log(v3(cx-0.12, cy+d*0.14, 0.06), v3(cx, cy+d*0.04, 0.85*hk), 0.025, fwdBMBranch)
	}
	b.log(v3(cx+0.12, cy, 0.06), v3(cx, cy, 0.85*hk), 0.025, fwdBMBranch)
	top := v3(cx, cy, 0.85*hk)
	b.log(top.Add(v3(0.05, 0, -0.03)), v3(g*0.0, -g*0.15, 0.95*hk), 0.02, fwdBMBranch)
	m.SetMat(MatPaint)
	m.Rod(v3(g*0.0, -g*0.15, 0.95*hk), v3(g*0.0, -g*0.15, 0.45), 0.005, 0.005, 3, fwdLeath)
	m.SetMat(MatRock)
	m.BevelBox(WorldFrame().At(g*0.0, -g*0.15, 0.38).Yaw(0.4), 0.09, 0.07, 0.06, 0.02, fwdBMRock.Scale(1.1), fwdBMRock.Scale(1.2))
	for _, d := range []float64{-1, 1} {
		m.SetMat(MatBark)
		m.Rod(v3(g*0.35, g*0.55+d*0.1, 0.07), v3(g*0.85, g*0.55+d*0.1, 0.07), 0.014, 0.014, 5, fwdBMBranch)
	}
	for i := 0; i < 3; i++ {
		m.SetMat(MatCut)
		m.BevelBox(WorldFrame().At(g*0.45+0.13*float64(i), g*0.55, 0.13+0.04*float64(i%2)), 0.055, 0.08, 0.045, 0.01, fwdBMRock.Scale(1.1), fwdBMRock.Scale(1.2))
	}
	b.lodge(-g*0.45, g*0.5, g*0.65, g*0.25, 0.5*hk)
	b.bmTotem(g*0.75, -g*0.6, 0.06, 0.55)
	b.rockPile(g*0.75, -g*0.15, 0.9, 6)
}

func fwdBMLarder(b *fwdBK, g, hk float64) {
	m := b.m
	px, py := -g*0.4, -g*0.4
	for _, p := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		b.log(v3(px+p[0]*g*0.3, py+p[1]*g*0.25, 0.04), v3(px+p[0]*g*0.3, py+p[1]*g*0.25, 0.42*hk), 0.035, fwdBMBranch)
	}
	b.box(px-g*0.36, py-g*0.31, 0.4*hk, px+g*0.36, py+g*0.31, 0.45*hk, fwdBMBranch, MatBark)
	sub := NewMesh()
	kk := *b
	kk.m = sub
	kk.lodge(px, py, g*0.6, g*0.27, 0.55*hk)
	sub.Transform(func(p V3) V3 {
		return p.Add(v3(0, 0, 0.45*hk-0.05))
	})
	m.Append(sub)
	m.Begin(1)
	for i := 0; i < 5; i++ {
		z := 0.08 + float64(i)*0.08*hk
		b.log(v3(px+g*0.38, py-0.06, z), v3(px+g*0.38, py+0.06, z), 0.008, fwdBMBranch)
	}
	b.log(v3(px+g*0.38, py-0.07, 0.04), v3(px+g*0.38, py-0.07, 0.45*hk), 0.01, fwdBMBranch)
	b.log(v3(px+g*0.38, py+0.07, 0.04), v3(px+g*0.38, py+0.07, 0.45*hk), 0.01, fwdBMBranch)
	for i := 0; i < 2; i++ {
		y := g*0.3 + 0.24*float64(i)
		for _, x := range []float64{-g * 0.45, g * 0.6} {
			b.beam(v3(x, y, 0.06), v3(x, y, 0.55), 0.015, fwdBMBranch)
		}
		b.beam(v3(-g*0.45, y, 0.53), v3(g*0.6, y, 0.53), 0.012, fwdBMBranch)
		for j := 0; j < 5; j++ {
			x := -g*0.35 + float64(j)*g*0.2
			m.SetMat(MatSkin)
			m.Rod(v3(x, y, 0.53), v3(x, y, 0.47), 0.003, 0.003, 3, fwdLeath)
			m.BevelBox(WorldFrame().At(x, y, 0.38).Yaw(float64(j)), 0.03, 0.022, 0.09, 0.012, hexc(0x8a3a2a), hexc(0x9a4a3a))
		}
	}
	b.hideFrame(g*0.6, -g*0.35, 1.1, 0.3, fwdBMHide.Scale(1.15))
	b.hideFrame(g*0.75, -g*0.7, 0.9, 0.1, fwdBMHide)
	b.skulls(g*0.2, -g*0.75, 0.06, 6, 1.1)
	b.barrel(g*0.1, -g*0.35, 0.06, 0.11)
}

func fwdBMShroom(b *fwdBK, g, hk float64) {
	m := b.m
	m.SetMat(MatGround)
	m.BevelBox(WorldFrame().At(0, 0, 0.07), g*0.85, g*0.85, 0.015, 0.01, hexc(0x3a3426), hexc(0x4a4430))
	m.SetMat(MatBark)
	m.Rod(v3(-g*0.75, -g*0.2, 0.14), v3(g*0.7, -g*0.35, 0.14), 0.09, 0.08, 7, fwdBMBranch.Scale(0.85))
	for i := 0; i < 6; i++ {
		x := -g*0.6 + float64(i)*g*0.24
		y := -g*0.2 - 0.015*float64(i) + 0.085
		m.SetMat(MatSkin)
		m.Lathe(x, y, 0.13+0.03*float64(i%2), 0.02, [][2]float64{{0, 0.05}, {1, 0.035}}, 6, hexc(0xb89a60), true)
	}
	for i := 0; i < 22; i++ {
		a := float64(i) * 2.4
		r := g * 0.82 * math.Sqrt(float64(i)/22)
		x, y := math.Cos(a)*r, math.Sin(a)*r
		if math.Abs(y+g*0.27) < 0.12 {
			continue
		}
		big := i%5 == 0
		h := (0.08 + 0.05*float64(i%3)) * ternF(big, 2.2, 1)
		cw := ternF(big, 0.11, 0.05)
		m.SetMat(MatSkin)
		m.Rod(v3(x, y, 0.07), v3(x, y, 0.07+h), cw*0.25, cw*0.2, 5, hexc(0xc8bc9a))
		col := ternRGB(i%3 == 0, hexc(0xb03a2a), ternRGB(i%3 == 1, hexc(0x8a7a50), hexc(0x6a5a8a)))
		m.Lathe(x, y, 0.07+h-0.01, cw, [][2]float64{{0, cw}, {0.5, cw * 0.9}, {1, 0}}, 7, col, true)
		if i%3 == 0 {
			m.SetMat(MatFlat)
			m.Face(hexc(0xf0e8d8), v3(x+cw*0.5, y, 0.07+h+cw*0.2), v3(x+cw*0.3, y+cw*0.25, 0.07+h+cw*0.3), v3(x+cw*0.25, y-cw*0.2, 0.07+h+cw*0.3))
		}
	}
	if b.age >= 1 {
		for _, e := range [][4]float64{{-0.9, 0.9, 0.9, 0.9}, {0.9, -0.9, 0.9, 0.9}, {-0.9, -0.9, 0.9, -0.9}, {-0.9, -0.9, -0.9, 0.9}} {
			b.stakes(v3(g*e[0], g*e[1], 0.06), v3(g*e[2], g*e[3], 0.06), 10, 0.22, 0.012, fwdBMBranch, 0.15)
		}
	}
	if b.age >= 2 {
		b.stall(-g*0.55, g*0.55, g*0.4, g*0.22, 0.4, fwdBMHide)
	}
	if b.age >= 3 {
		b.bmTotem(g*0.6, g*0.65, 0.06, 0.5)
		m.SetMat(MatThatch)
		for i := 0; i < 2; i++ {
			m.Lathe(-g*0.1+g*0.22*float64(i), -g*0.72, 0.07, 0.14, [][2]float64{{0, 0.09}, {0.5, 0.08}, {1, 0.01}}, 8, hexc(0xb8a060), true)
		}
	}
}

func fwdBMTrade(b *fwdBK, g, hk float64) {
	m := b.m
	b.stall(g*0.45, -g*0.45, g*0.5, g*0.25, 0.45*hk, fwdBMHide)
	b.stall(g*0.45, g*0.42, g*0.5, g*0.25, 0.45*hk, fwdBMHide.Scale(0.85))
	b.stall(-g*0.4, g*0.5, g*0.5, g*0.25, 0.45*hk, fwdBMHide.Mix(hexc(0x6a4a3a), 0.4))
	for i, p := range [][2]float64{{0.45, -0.45}, {0.45, 0.42}, {-0.4, 0.5}} {
		fwdSkull(m, v3(g*p[0], g*p[1], 0.06+0.45*hk*0.28+0.03), 0.6, fwdBone, RGB{})
		b.crate(g*p[0]+0.15, g*p[1]-0.12, 0.06, 0.08+0.02*float64(i))
	}
	b.box(-0.18, -0.12, 0.06, 0.18, 0.12, 0.2, fwdBMRock.Scale(1.1), MatRock)
	fwdSword(m, v3(-0.1, 0, 0.21), v3(1, 0.2, 0.05), 1, 0.3, 0.022, 2, fwdRust.Mix(fwdSteel, 0.5), fwdLeath)
	fwdSkull(m, v3(0.08, 0.03, 0.24), 0.7, fwdBone, RGB{})
	b.lodge(-g*0.45, -g*0.45, g*0.6, g*0.25, 0.55*hk)
	b.beam(v3(-g*0.05, -g*0.85, 0.06), v3(-g*0.05, -g*0.85, 0.6), 0.015, fwdBMBranch)
	b.beam(v3(g*0.7, -g*0.85, 0.06), v3(g*0.7, -g*0.85, 0.6), 0.015, fwdBMBranch)
	b.beam(v3(-g*0.05, -g*0.85, 0.58), v3(g*0.7, -g*0.85, 0.58), 0.012, fwdBMBranch)
	for j := 0; j < 4; j++ {
		x := g*0.05 + g*0.18*float64(j)
		fwdSkull(m, v3(x, -g*0.85, 0.47), 0.6, fwdBone, RGB{})
		fwdGoatHorns(m, v3(x, -g*0.85+0.02, 0.5), v3(x, -g*0.85-0.02, 0.5), 0.5, j%3, fwdHornCol, 0.9)
	}
	b.bmTotem(g*0.8, 0, 0.06, 0.6)
}

func fwdBMLore(b *fwdBK, g, hk float64) {
	m := b.m
	for i := 0; i < 9; i++ {
		a := float64(i) / 9 * 2 * math.Pi
		b.monolith(math.Cos(a)*g*0.78, math.Sin(a)*g*0.78, 0.04, (0.35+0.1*float64(i%2))*hk, g*0.07, fwdBMRock, v3(-math.Cos(a)*0.05, -math.Sin(a)*0.05, 0), RGB{})
	}
	b.trilithon(-g*0.2, -g*0.15, 0.95*hk, g*0.5, 0)
	b.trilithon(-g*0.15, g*0.25, 0.75*hk, g*0.4, math.Pi/2)
	b.box(g*0.15, -0.12, 0.06, g*0.15+0.3, 0.12, 0.22, fwdBMRock.Scale(1.1), MatRock)
	m.SetMat(MatFlat)
	for i := 0; i < 4; i++ {
		m.Glow(b.glow, v3(g*0.15+0.05+0.06*float64(i), -0.08, 0.222), v3(g*0.15+0.08+0.06*float64(i), -0.08, 0.222), v3(g*0.15+0.08+0.06*float64(i), 0.08, 0.222), v3(g*0.15+0.05+0.06*float64(i), 0.08, 0.222))
	}
	m.GlowDot(b.glow, v3(g*0.15+0.15, 0, 0.32), 0.07)
	b.brazier(g*0.5, -g*0.4, 0.06, 1, b.glow)
	b.brazier(g*0.5, g*0.4, 0.06, 1, b.glow)
	b.bmTotem(g*0.65, g*0.7, 0.06, 0.55)
}

func fwdCHHuntCamp(b *fwdBK, g, hk float64) {
	m := b.m
	c := b.c
	b.longhouse(-g*0.8, -g*0.75, -g*0.05, -g*0.3, 0.3*hk, 0.32)
	b.tent(-g*0.5, g*0.35, 0.06, g*0.28, 0.6*hk, 7, hexc(0x8a7458), c.PC)
	b.tent(-g*0.1, g*0.7, 0.06, g*0.2, 0.45*hk, 6, hexc(0x7a6448), c.PC)
	for i := 0; i < 3; i++ {
		x, y := g*0.72, -g*0.4+float64(i)*g*0.45
		b.beam(v3(x, y, 0.06), v3(x, y, 0.32), 0.014, fwdWoodD)
		m.SetMat(MatThatch)
		f := Frame{v3(x-0.02, y, 0.36), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		m.LoftF(f, []float64{-0.03, 0.03}, [][][2]float64{fwdSecN(0.11, 0.11, 8), fwdSecN(0.11, 0.11, 8)}, hexc(0xb0a070), true)
		m.SetMat(MatFlat)
		m.Face(c.PC, f.P(-0.032, 0.04, 0), f.P(-0.032, 0, 0.04), f.P(-0.032, -0.04, 0), f.P(-0.032, 0, -0.04))
		for j := 0; j < 2; j++ {
			p := f.P(-0.03, 0.03*float64(j*2-1), 0.02)
			m.SetMat(MatPlank)
			m.Rod(p, p.Add(v3(-0.25, 0.02, 0.05)), 0.005, 0.005, 3, fwdWood)
		}
	}
	for i := 0; i < 5; i++ {
		x := g*0.1 + 0.07*float64(i)
		fwdPolearm(m, fwdWF(v3(x, -g*0.15, 0.08), v3(0.05, 0.25, 1)), 0.85, 0, 0.45, 0, fwdSteel, fwdWood)
	}
	b.beam(v3(g*0.05, -g*0.1, 0.36), v3(g*0.45, -g*0.1, 0.36), 0.012, fwdWoodD)
	b.hideFrame(g*0.25, g*0.35, 1.1, 0.4, hexc(0x9a7a5a))
	b.hideFrame(g*0.35, g*0.7, 0.9, 0.2, hexc(0x8a6a4a))
	b.brazier(-g*0.05, g*0.2, 0.06, 0.9, fwdCHFire)
	b.totem(-g*0.85, g*0.85, 0.06, 0.6)
}

func fwdCHLootMarket(b *fwdBK, g, hk float64) {
	m := b.m
	c := b.c
	b.longhouse(-g*0.8, -g*0.75, -g*0.05, -g*0.25, 0.32*hk, 0.32)
	b.stall(g*0.45, -g*0.5, g*0.55, g*0.25, 0.48*hk, c.PC.Mix(hexc(0x7a6448), 0.45))
	b.stall(g*0.45, g*0.35, g*0.55, g*0.25, 0.48*hk, hexc(0x7a6448))
	b.stall(-g*0.45, g*0.45, g*0.5, g*0.25, 0.48*hk, c.PC.Mix(hexc(0x6a5038), 0.3))
	fwdShield(m, Frame{v3(g*0.45, -g*0.5, 0.06+0.48*hk*0.28+0.03), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}, 0.5, 3, fwdCHIron, fwdBrass, fwdBrass)
	fwdAxe(m, v3(g*0.4, g*0.35, 0.06+0.48*hk*0.28+0.02), v3(1, 0.1, 0.02), 1, 0.3, 0.1, true, fwdSteel, fwdWood)
	fwdSkull(m, v3(-g*0.45, g*0.45, 0.06+0.48*hk*0.28+0.03), 0.65, fwdBone, RGB{})
	b.armorStand(g*0.05, -g*0.05, 1.1, hexc(0x8a8a90), fwdGold)
	b.armorStand(g*0.2, g*0.1, 1.0, hexc(0x6a4a3a), fwdBrass)
	b.cage(g*0.75, g*0.8, 1.2)
	for i := 0; i < 5; i++ {
		a := float64(i) * 1.2
		fwdSword(m, v3(-g*0.1+math.Cos(a)*0.08, g*0.85+math.Sin(a)*0.06, 0.08), v3(math.Cos(a), math.Sin(a)*0.4, 0.5), 1, 0.3, 0.02, i%3, fwdSteel.Scale(0.85), fwdBrass)
	}
	b.barrel(g*0.8, -g*0.05, 0.06, 0.12)
	b.barrel(g*0.8, g*0.15, 0.06, 0.11)
	b.totem(-g*0.88, g*0.85, 0.06, 0.6)
}

func (k *fwdBK) ageGrow(kind BKind) {
	if kind == BWall || kind == BGate || kind == BFarm || k.s < 2.5 {
		return
	}
	g := k.s / 2
	e := g * 0.94
	m := k.m
	if k.age >= 2 {
		a, b, c := v3(-e, e*0.7, 0.04), v3(-e, -e, 0.04), v3(e*0.7, -e, 0.04)
		switch k.c.F.Key {
		case "fhb_cults":
			k.ironWall(a, b, 0.22)
			k.ironWall(b, c, 0.22)
		case "fhb_horned":
			k.thorns(a, b, 0.3)
			k.thorns(b, c, 0.3)
		default:
			k.box(a.X-0.03, b.Y, 0.04, a.X+0.03, a.Y, 0.18, k.stone.Scale(0.85), MatStone)
			k.box(b.X, b.Y-0.03, 0.04, c.X, b.Y+0.03, 0.18, k.stone.Scale(0.85), MatStone)
			k.fence(a.Add(v3(0, 0, 0.14)), b.Add(v3(0, 0, 0.14)), int(e*6), 0.16, fwdIron.Scale(0.6))
			k.fence(b.Add(v3(0, 0, 0.14)), c.Add(v3(0, 0, 0.14)), int(e*6), 0.16, fwdIron.Scale(0.6))
		}
	}
	if k.age >= 3 {
		x, y := -e, -e
		switch k.c.F.Key {
		case "fhb_cults":
			k.chTower(x, y, 0.04, 0.14, 0.75, 6)
		case "fhb_horned":
			k.monolith(x, y, 0.04, 0.85, 0.12, fwdBMRock, v3(0, 0, 0), k.glow)
			k.bmTotem(x+0.25, y, 0.06, 0.5)
		default:
			k.tower(x, y, 0.04, 0.14, 0.75, 6)
			k.spire(x, y, 0.79, 0.14, 0.45, 6)
		}
		k.flag(e*0.75, -e, 0.04, 0.9)
		_ = m
	}
}

func (k *fwdBK) herdstone(x, y, z0, h, w float64) {
	k.monolith(x, y, z0, h, w, fwdBMRock.Scale(0.85), v3(0.03, -0.02, 0), k.glow)
	m := k.m
	m.SetMat(MatFlat)
	m.Face(fwdBlood, v3(x+w*0.8, y-w*0.3, z0+0.01), v3(x+w*0.8, y+w*0.3, z0+0.01), v3(x+w*0.82, y+w*0.2, z0+h*0.3), v3(x+w*0.82, y-w*0.1, z0+h*0.35))
	for i := 0; i < 3; i++ {
		a := float64(i) * 2.1
		p := v3(x+math.Cos(a)*w*0.3+0.03*h, y+math.Sin(a)*w*0.3-0.02*h, z0+h*0.82)
		fwdHorn(m, []V3{p, p.Add(v3(math.Cos(a)*0.08, math.Sin(a)*0.08, 0.06)), p.Add(v3(math.Cos(a)*0.12, math.Sin(a)*0.12, 0.16))}, 0.025, fwdHornCol)
	}
	k.stoneGrow(x, y, z0, h, w)
}

func (k *fwdBK) hut(x, y, r, h float64) {
	h *= 1.3
	k.tent(x, y, 0.06, r, h, 7, fwdBMHide.Mix(fwdBMBranch, 0.2), k.c.PC)
	m := k.m
	m.SetMat(MatBark)
	for i := 0; i < 5; i++ {
		a := float64(i)*1.25 + 0.3
		p := v3(x+math.Cos(a)*r*0.9, y+math.Sin(a)*r*0.9, 0.08)
		m.Rod(p, v3(x+math.Cos(a)*r*0.15, y+math.Sin(a)*r*0.15, 0.06+h*0.95), 0.012, 0.008, 4, fwdBMBranch)
	}
	m.SetMat(MatPaint)
	for _, u := range []float64{0.3, 0.62} {
		rr := r * (1 - u*0.9) * 1.02
		m.Torus(v3(x, y, 0.06+h*u), v3(0, 0, 1), rr, 0.008, 7, 3, fwdLeath)
	}
	a := math.Pi/4 + (6.5/7)*2*math.Pi
	ex, ey := x+math.Cos(a)*r*0.55, y+math.Sin(a)*r*0.55
	fwdSkull(m, v3(ex+0.03, ey+0.03, 0.06+h*0.62), 0.55*math.Max(1, r/0.4), fwdBone, RGB{})
	fwdGoatHorns(m, v3(ex+0.03, ey+0.06, 0.06+h*0.66), v3(ex+0.06, ey+0.03, 0.06+h*0.66), 0.5*math.Max(1, r/0.4), 2, fwdHornCol, 1)
	for _, d := range []float64{-1, 1} {
		b := v3(x+math.Cos(a+d*0.35)*r*1.05, y+math.Sin(a+d*0.35)*r*1.05, 0.06)
		fwdBoneSeg(m, b, b.Add(v3(0, 0, h*0.35)), 0.012, fwdBone.Scale(0.9))
		fwdSkull(m, b.Add(v3(0, 0, h*0.37)), 0.45, fwdBone, RGB{})
	}
}

func (k *fwdBK) camp(x, y, s float64) {
	s *= k.bmFac()
	k.hut(x, y, 0.32*s, 0.55*s)
	fx, fy := x+0.38*s, y+0.38*s
	m := k.m
	m.SetMat(MatRock)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		m.BevelBox(WorldFrame().At(fx+math.Cos(a)*0.09*s, fy+math.Sin(a)*0.09*s, 0.08).Yaw(a), 0.03*s, 0.025*s, 0.02*s, 0.008*s, fwdBMRock, fwdBMRock.Scale(1.1))
	}
	m.SetMat(MatFlat)
	m.Glow(hexc(0xff8a30), v3(fx-0.05*s, fy+0.05*s, 0.08), v3(fx+0.05*s, fy-0.05*s, 0.08), v3(fx, fy, 0.08+0.16*s))
	m.GlowDot(hexc(0xffb050), v3(fx, fy, 0.12), 0.04*s)
	m.SetMat(MatBark)
	m.Rod(v3(fx-0.12*s, fy, 0.06), v3(fx, fy, 0.25*s), 0.008, 0.008, 4, fwdBMBranch)
	m.Rod(v3(fx+0.12*s, fy, 0.06), v3(fx, fy, 0.25*s), 0.008, 0.008, 4, fwdBMBranch)
}

func (k *fwdBK) bmTotem(x, y, z0, h float64) {
	m := k.m
	f := k.bmFac()
	h *= f
	m.SetMat(MatBark)
	m.Rod(v3(x, y, z0), v3(x+0.02, y, z0+h), 0.035*f, 0.025*f, 6, fwdBMBranch)
	m.Rod(v3(x-0.12*f, y, z0+h*0.75), v3(x+0.12*f, y, z0+h*0.78), 0.015*f, 0.012*f, 4, fwdBMBranch)
	hc := v3(x+0.03*f, y, z0+h+0.03*f)
	l, r, _ := fwdGoatHead(m, hc, 0.6*f, fwdBone, fwdBone.Scale(0.6), k.glow, 1)
	fwdGoatHorns(m, l, r, 0.6*f, 2, fwdHornCol, 1)
	m.SetMat(MatCloth)
	for _, s := range []float64{-1, 1} {
		p := v3(x+s*0.11, y, z0+h*0.77)
		m.Face(k.c.PC, p, p.Add(v3(0.02, 0, 0)), p.Add(v3(0.01, 0, -0.15)))
	}
}

func (k *fwdBK) thorns(a, b V3, h float64) {
	k.stakes(a, b, int(b.Sub(a).Len()/0.1)+2, h, 0.016, fwdBMBranch, 0.35)
}

func (k *fwdBK) rockPile(x, y, s float64, n int) {
	s *= k.bmFac()
	m := k.m
	m.SetMat(MatRock)
	for i := 0; i < n; i++ {
		a := float64(i) * 2.3
		r := 0.06 * s * math.Sqrt(float64(i))
		m.BevelBox(WorldFrame().At(x+math.Cos(a)*r, y+math.Sin(a)*r, 0.06+0.04*s+0.03*s*float64((n-i)/4)).Yaw(a), 0.06*s, 0.05*s, 0.045*s, 0.02*s, fwdBMRock.Scale(0.9+0.1*float64(i%3)/2), fwdBMRock)
	}
}

func fwdBMBld(m *Mesh, k BKind, c *SFBCtx) bool {
	m.ZBuf = true
	b := fwdBNew(m, c)
	defer b.done()
	defer b.pw3Finish(k)
	g := b.s / 2
	ag := b.age
	hk := 1 + 0.1*ag
	fire := hexc(0xff8a30)
	b.stone, b.roof, b.trim, b.stoneMat, b.roofMat = fwdBMRock, fwdBMHide, fwdBone, MatRock, MatFur
	b.ground(hexc(0x4c4634), MatGround)
	switch k {
	case BTownCenter:
		b.herdstone(0, 0, 0.06, 1.7*hk, g*0.3)
		for i := 0; i < 7; i++ {
			a := float64(i)/7*2*math.Pi + 0.3
			b.monolith(math.Cos(a)*g*0.72, math.Sin(a)*g*0.72, 0.04, (0.45+0.15*float64(i%2))*hk, g*0.1, fwdBMRock, v3(-math.Cos(a)*0.08, -math.Sin(a)*0.08, 0), RGB{})
		}
		b.hut(-g*0.55, -g*0.5, g*0.32, 0.75*hk)
		b.bmTotem(g*0.55, g*0.35, 0.06, 0.75)
		b.bmTotem(g*0.35, -g*0.6, 0.06, 0.6)
		b.brazier(g*0.4, 0, 0.06, 1.2, fire)
		b.skulls(-g*0.3, g*0.55, 0.06, 7, 1.1)
		if ag >= 2 {
			b.greatTree(-g*0.78, g*0.78, 1.3)
			b.thorns(v3(g*0.9, -g*0.9, 0.06), v3(g*0.9, g*0.2, 0.06), 0.25)
		}
	case BHouse:
		b.pwBMDen(-g*0.25, -g*0.25, g, hk)
		b.rockPile(g*0.6, g*0.6, 0.9, 5)
		b.bmTotem(g*0.65, -g*0.55, 0.06, 0.45)
		b.camp(-g*0.6, g*0.5, 0.8)
	case BMill:
		fwdBMLarder(b, g, hk)
	case BLumber:
		b.greatTree(-g*0.5, -g*0.4, 1.5*hk)
		b.deadTree(g*0.5, -g*0.6, 0.06, 0.8, fwdBMBranch)
		for i := 0; i < 5; i++ {
			z := 0.11 + 0.1*float64(i/3)
			y := g*0.35 + 0.11*float64(i%3) + 0.05*float64(i/3)
			b.log(v3(-g*0.6, y, z), v3(g*0.5, y, z), 0.055, fwdBMBranch)
		}
		m.SetMat(MatBark)
		m.Rod(v3(g*0.6, g*0.0, 0.06), v3(g*0.6, g*0.0, 0.2), 0.09, 0.09, 7, fwdBMBranch)
		fwdAxe(m, v3(g*0.6, 0, 0.2), v3(0.3, 0.2, 1), 1, 0.3, 0.1, false, fwdRust, fwdWood)
		b.bmTotem(-g*0.75, g*0.75, 0.06, 0.45)
	case BMining:
		fwdBMQuarry(b, g, hk)
	case BFarm:
		fwdBMShroom(b, g, hk)
	case BNursery:
		for _, e := range [][4]float64{{0.85, -0.85, 0.85, 0.85}, {0.85, 0.85, -0.85, 0.85}, {-0.85, 0.85, -0.85, -0.85}, {-0.85, -0.85, 0.3, -0.85}} {
			b.thorns(v3(g*e[0], g*e[1], 0.06), v3(g*e[2], g*e[3], 0.06), 0.28)
		}
		m.SetMat(MatMud)
		m.Lathe(g*0.1, g*0.1, 0.06, 0.02, [][2]float64{{0, g * 0.45}, {1, g * 0.42}}, 8, hexc(0x4a3e2c), true)
		b.hut(-g*0.5, -g*0.5, g*0.28, 0.45)
		b.skulls(g*0.55, g*0.55, 0.06, 4, 1)
	case BDock:
		b.box(-g*0.9, -g*0.25, 0.02, g*0.9, g*0.25, 0.1, fwdBMBranch, MatBark)
		for _, p := range [][2]float64{{-0.85, -0.25}, {-0.85, 0.25}, {0.85, -0.25}, {0.85, 0.25}} {
			b.log(v3(g*p[0], g*p[1], -0.1), v3(g*p[0], g*p[1], 0.32), 0.045, fwdBMBranch)
			fwdSkull(m, v3(g*p[0], g*p[1], 0.36), 0.6, fwdBone, RGB{})
		}
		for i := 0; i < 5; i++ {
			y := g*0.4 + float64(i)*0.07
			b.log(v3(-g*0.5, y, 0.06), v3(g*0.4, y, 0.06), 0.035, fwdBMBranch.Scale(1.1))
		}
		b.hut(-g*0.55, -g*0.65, g*0.25, 0.45)
		b.bmTotem(g*0.6, -g*0.6, 0.06, 0.5)
	case BBarracks:
		b.lodge(-g*0.3, -g*0.38, g*1.15, g*0.44, 1.1*hk)
		m.SetMat(MatGround)
		m.Lathe(g*0.35, g*0.35, 0.06, 0.015, [][2]float64{{0, g * 0.45}, {1, g * 0.45}}, 8, hexc(0x4a3e2c), true)
		for i := 0; i < 6; i++ {
			a := float64(i) / 6 * 2 * math.Pi
			b.log(v3(g*0.35+math.Cos(a)*g*0.45, g*0.35+math.Sin(a)*g*0.45, 0.06), v3(g*0.35+math.Cos(a)*g*0.48, g*0.35+math.Sin(a)*g*0.48, 0.3), 0.025, fwdBMBranch)
		}
		for i := 0; i < 3; i++ {
			fwdAxe(m, v3(-g*0.7+0.1*float64(i), g*0.7, 0.08), v3(0, 0.12, 1), 1, 0.3, 0.09, i == 1, fwdRust.Mix(fwdSteel, 0.4), fwdWood)
		}
		b.bmTotem(g*0.75, -g*0.75, 0.06, 0.7)
		b.brazier(g*0.35, g*0.35, 0.06, 1.1, fire)
		b.camp(g*0.25, -g*0.6, 0.75)
	case BArchery:
		b.hut(-g*0.45, -g*0.45, g*0.35, 0.55*hk)
		for i := 0; i < 3; i++ {
			x, y := g*0.6, -g*0.55+float64(i)*g*0.55
			b.beam(v3(x, y, 0.06), v3(x, y, 0.32), 0.014, fwdBMBranch)
			m.SetMat(MatFur)
			f := Frame{v3(x-0.02, y, 0.34), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
			m.LoftF(f, []float64{0, 0.02}, [][][2]float64{fwdSecN(0.1, 0.1, 6), fwdSecN(0.1, 0.1, 6)}, fwdBMHide.Scale(1.2), true)
			m.SetMat(MatFlat)
			m.Face(fwdBlood, f.P(-0.002, 0.04, 0), f.P(-0.002, 0, 0.04), f.P(-0.002, -0.04, 0), f.P(-0.002, 0, -0.04))
		}
		b.deadTree(-g*0.7, g*0.6, 0.06, 0.7, fwdBMBranch)
		b.camp(-g*0.05, g*0.5, 0.8)
	case BStable:
		for _, e := range [][4]float64{{0.85, -0.85, 0.85, 0.85}, {0.85, 0.85, -0.85, 0.85}, {-0.85, 0.85, -0.85, -0.85}} {
			b.thorns(v3(g*e[0], g*e[1], 0.06), v3(g*e[2], g*e[3], 0.06), 0.3)
		}
		b.pwBMShed(-g*0.3, -g*0.4, g*1.1, g*0.5, 0.75*hk)
		m.SetMat(MatThatch)
		m.Lathe(g*0.4, g*0.35, 0.06, 0.2, [][2]float64{{0, 0.2}, {1, 0.05}}, 7, hexc(0x9a8a50), false)
		b.bmTotem(g*0.55, -g*0.6, 0.06, 0.55)
		b.camp(-g*0.55, g*0.4, 0.7)
	case BSiege:
		m.SetMat(MatFlat)
		m.Face(fwdVoid, v3(-g*0.4, -g*0.4, 0.065), v3(g*0.2, -g*0.4, 0.065), v3(g*0.2, g*0.2, 0.065), v3(-g*0.4, g*0.2, 0.065))
		b.rockPile(g*0.55, g*0.5, 1.6, 9)
		b.rockPile(-g*0.6, g*0.6, 1.2, 6)
		b.monolith(g*0.6, -g*0.55, 0.04, 0.9*hk, g*0.2, fwdBMRock, v3(-0.1, 0.05, 0), b.glow)
		b.skulls(-g*0.1, -g*0.1, 0.06, 6, 1.3)
		b.camp(-g*0.72, -g*0.05, 0.65)
	case BAirbase:
		b.monolith(-g*0.25, -g*0.25, 0.04, 1.8*hk, g*0.45, fwdBMRock.Scale(0.9), v3(0.05, 0.04, 0), RGB{})
		b.monolith(g*0.35, -g*0.45, 0.04, 1.0*hk, g*0.3, fwdBMRock, v3(-0.1, 0.05, 0), RGB{})
		for i := 0; i < 2; i++ {
			p := v3(-g*0.15+0.05*float64(i)+0.1*1.8*hk*0.05, -g*0.2+0.3*float64(i), 1.0+0.7*float64(1-i))
			m.SetMat(MatBark)
			for j := 0; j < 8; j++ {
				a := float64(j) / 8 * math.Pi
				m.Rod(p.Add(v3(math.Cos(a)*0.18, math.Sin(a)*0.18-0.09, 0)), p.Add(v3(-math.Cos(a)*0.18, -math.Sin(a)*0.18+0.09, 0.04)), 0.012, 0.012, 4, fwdBMBranch)
			}
		}
		b.skulls(g*0.55, g*0.55, 0.06, 7, 1.2)
		b.deadTree(-g*0.65, g*0.6, 0.06, 0.8, fwdBMBranch)
		b.camp(g*0.5, g*0.05, 0.7)
	case BBlacksmith:
		b.pwBMForge(-g*0.3, -g*0.3, g*0.48, 0.6*hk, fire)
		m.SetMat(MatRock)
		m.Lathe(g*0.4, -g*0.4, 0.06, 0.18, [][2]float64{{0, 0.18}, {1, 0.14}}, 6, fwdBMRock, true)
		m.SetMat(MatFlat)
		m.GlowDot(fire, v3(g*0.4, -g*0.4, 0.27), 0.08)
		for i := 0; i < 5; i++ {
			a := float64(i) * 1.2
			fwdSword(m, v3(g*0.4+math.Cos(a)*0.12, g*0.45+math.Sin(a)*0.12, 0.08), v3(math.Cos(a)*0.3, math.Sin(a)*0.3, 1), 1, 0.3, 0.022, i%3, fwdRust.Mix(fwdSteel, 0.4), fwdLeath)
		}
		fwdShield(m, Frame{v3(-g*0.1, g*0.6, 0.14), v3(0.3, 1, 0.4).Norm(), v3(-1, 0.3, 0).Norm(), v3(0, 0, 1)}, 0.7, 1, hexc(0x8a2a20), fwdIron, fwdIron)
		b.bmTotem(-g*0.65, g*0.6, 0.06, 0.6)
		m.SetMat(MatRock)
		m.BevelBox(WorldFrame().At(g*0.1, -g*0.1, 0.12), 0.1, 0.07, 0.06, 0.02, fwdBMRock.Scale(1.1), fwdBMRock.Scale(1.2))
	case BUniversity:
		fwdBMLore(b, g, hk)
	case BMarket:
		fwdBMTrade(b, g, hk)
	case BMonastery:
		b.hut(-g*0.3, -g*0.3, g*0.45, 0.8*hk)
		fwdGoatHorns(m, v3(-g*0.3, -g*0.3+0.04, 0.06+0.8*hk), v3(-g*0.3, -g*0.3-0.04, 0.06+0.8*hk), 1.4, 2, fwdHornCol, 1)
		b.monolith(g*0.6, -g*0.5, 0.04, 0.8*hk, g*0.14, fwdBMRock, v3(0, 0, 0), b.glow)
		b.brazier(g*0.45, g*0.4, 0.06, 1.2, b.glow)
		b.bmTotem(-g*0.7, g*0.65, 0.06, 0.6)
		b.bmTotem(g*0.75, g*0.75, 0.06, 0.5)
	case BCastle:
		for _, e := range [][4]float64{{0.85, -0.85, 0.85, 0.85}, {0.85, 0.85, -0.85, 0.85}, {-0.85, 0.85, -0.85, -0.85}, {-0.85, -0.85, 0.85, -0.85}} {
			b.thorns(v3(g*e[0], g*e[1], 0.06), v3(g*e[2], g*e[3], 0.06), 0.35)
		}
		b.pwBMGreatTent(-g*0.2, -g*0.22, g*0.5, 1.25*hk)
		b.herdstone(g*0.45, g*0.45, 0.06, 0.9*hk, g*0.14)
		for _, p := range [][2]float64{{-0.65, 0.6}, {0.6, -0.65}} {
			b.bmTotem(g*p[0], g*p[1], 0.06, 0.8)
		}
		b.flag(g*0.8, 0, 0.06, 0.9)
		b.brazier(g*0.55, -g*0.1, 0.06, 1.1, fire)
	case BSpecA:
		for _, e := range [][4]float64{{-0.8, -0.8, 0.8, -0.8}, {0.8, -0.8, 0.8, 0.3}, {-0.8, -0.8, -0.8, 0.8}, {-0.4, -0.4, 0.4, -0.4}, {-0.4, -0.4, -0.4, 0.5}} {
			a, bb := v3(g*e[0], g*e[1], 0.06), v3(g*e[2], g*e[3], 0.06)
			f := FrameAlong(a, bb, v3(0, 0, 1))
			l := bb.Sub(a).Len()
			m.SetMat(MatRock)
			m.BevelBox(f.At(l/2, 0, 0.2*hk), l/2, 0.05, 0.2*hk, 0.02, fwdBMRock, fwdBMRock.Scale(1.1))
		}
		for _, s := range []float64{-1, 1} {
			b.monolith(g*0.6, s*g*0.35+g*0.6*0, 0.04, 1.1*hk, g*0.12, fwdBMRock.Scale(0.9), v3(0, 0, 0), RGB{})
		}
		b.box(g*0.52, -g*0.45, 1.0*hk, g*0.68, g*0.45, 1.12*hk, fwdBMRock.Scale(1.05), MatRock)
		fwdBullHead(m, v3(g*0.68, 0, 1.25*hk), 1.6, fwdBone, fwdBone.Scale(0.8), fwdHornCol, b.glow, false)
		b.skulls(g*0.1, g*0.1, 0.06, 6, 1.2)
	case BSpecB:
		m.SetMat(MatFlat)
		m.Lathe(0, 0, 0.065, 0.01, [][2]float64{{0, g * 0.5}, {1, g * 0.5}}, 8, hexc(0x3a5a2a), true)
		m.GlowDot(b.glow, v3(0, 0, 0.08), 0.35)
		if b.rec {
			pw3PitRim(m, 0, 0, 0.06, g*0.5, fwdBMRock, fwdBone, b.glow)
		}
		for i := 0; i < 5; i++ {
			a := float64(i) * 1.3
			m.SetMat(MatSkin)
			m.LoftF(FrameAlong(v3(math.Cos(a)*g*0.3, math.Sin(a)*g*0.3, 0.06), v3(math.Cos(a)*g*0.3, math.Sin(a)*g*0.3, 1), v3(1, 0, 0)), []float64{0, 0.12, 0.3, 0.38}, [][][2]float64{fwdSecN(0.1, 0.1, 6), fwdSecN(0.16, 0.16, 6), fwdSecN(0.12, 0.12, 6), fwdSecN(0.04, 0.04, 6)}, hexc(0x8a8a5a), true)
		}
		b.greatTree(-g*0.65, -g*0.6, 1.4*hk)
		b.deadTree(g*0.7, g*0.65, 0.06, 0.9, fwdBMBranch)
		b.herdstone(g*0.65, -g*0.6, 0.06, 0.8*hk, g*0.12)
		b.skulls(-g*0.6, g*0.6, 0.06, 6, 1.2)
	case BTech:
		b.box(-g*0.6, -g*0.6, 0.04, g*0.6, g*0.6, 0.12, fwdBMRock.Scale(0.85), MatRock)
		b.box(-0.25, -0.15, 0.12, 0.25, 0.15, 0.3, fwdBMRock, MatRock)
		m.SetMat(MatFlat)
		m.Face(fwdBlood, v3(-0.2, -0.1, 0.302), v3(0.2, -0.1, 0.302), v3(0.15, 0.12, 0.302), v3(-0.15, 0.1, 0.302))
		m.Face(fwdBlood, v3(0.252, -0.08, 0.3), v3(0.252, 0.06, 0.3), v3(0.252, 0.0, 0.14))
		for i := 0; i < 4; i++ {
			a := math.Pi/4 + float64(i)*math.Pi/2
			b.bmTotem(math.Cos(a)*g*0.6, math.Sin(a)*g*0.6, 0.12, 0.7*hk)
		}
		b.brazier(0, g*0.4, 0.12, 1, fire)
		b.skulls(g*0.4, -g*0.1, 0.12, 6, 1)
	case BWonder:
		b.box(-g*0.9, -g*0.9, 0.03, g*0.9, g*0.9, 0.08, hexc(0x3a3426), MatGround)
		b.herdstone(0, 0, 0.08, 3.8+0.2*ag, g*0.38)
		for ring := 0; ring < 2; ring++ {
			n := 6 + ring*4
			r := g * (0.55 + 0.32*float64(ring))
			for i := 0; i < n; i++ {
				a := float64(i)/float64(n)*2*math.Pi + 0.2*float64(ring)
				b.monolith(math.Cos(a)*r, math.Sin(a)*r, 0.06, (0.8-0.25*float64(ring))*hk+0.1*float64(i%2), g*(0.1-0.02*float64(ring)), fwdBMRock, v3(-math.Cos(a)*0.06, -math.Sin(a)*0.06, 0), ternRGB(ring == 0, b.glow, RGB{}))
			}
		}
		b.skulls(g*0.3, g*0.35, 0.08, 12, 1.6)
		for _, d := range []float64{-1, 1} {
			b.brazier(g*0.4, d*g*0.4, 0.08, 1.8, fire)
		}
	case BTower:
		for _, p := range [][2]float64{{-0.5, -0.5}, {0.5, -0.5}, {-0.5, 0.5}, {0.5, 0.5}} {
			b.log(v3(g*p[0], g*p[1], 0.04), v3(g*p[0]*0.7, g*p[1]*0.7, 1.1*hk), 0.04, fwdBMBranch)
		}
		b.box(-g*0.5, -g*0.5, 1.05*hk, g*0.5, g*0.5, 1.1*hk, fwdBMBranch, MatBark)
		m.SetMat(MatFur)
		m.Lathe(0, 0, 1.1*hk, 0.35, [][2]float64{{0, g * 0.62}, {1, 0}}, 7, fwdBMHide, false)
		for _, s := range []float64{-1, 1} {
			fwdGoatHorns(m, v3(g*0.5, s*0.04, 1.1*hk), v3(g*0.5, -s*0.04, 1.1*hk), 1, 2, fwdHornCol, 0.8)
		}
		fwdSkull(m, v3(g*0.52, 0, 1.0*hk), 1.0, fwdBone, b.glow)
	case BDefInf:
		b.thorns(v3(-g*0.6, g*0.6, 0.06), v3(g*0.6, g*0.6, 0.06), 0.4)
		b.thorns(v3(g*0.6, -g*0.6, 0.06), v3(g*0.6, g*0.6, 0.06), 0.4)
		for _, p := range [][2]float64{{-0.4, -0.4}, {0.4, -0.4}, {-0.4, 0.4}, {0.4, 0.4}} {
			b.log(v3(g*p[0], g*p[1], 0.04), v3(g*p[0], g*p[1], 0.75*hk), 0.035, fwdBMBranch)
		}
		b.box(-g*0.45, -g*0.45, 0.72*hk, g*0.45, g*0.45, 0.77*hk, fwdBMBranch, MatBark)
		b.bmTotem(-g*0.3, -g*0.3, 0.77*hk, 0.35)
	case BDefVeh:
		b.box(-g*0.5, -g*0.5, 0.04, g*0.5, g*0.5, 0.14, fwdBMBranch, MatBark)
		for _, s := range []float64{-1, 1} {
			b.log(v3(-g*0.3, s*g*0.3, 0.14), v3(0, s*g*0.25, 0.75), 0.03, fwdBMBranch)
			b.log(v3(g*0.3, s*g*0.3, 0.14), v3(0, s*g*0.25, 0.75), 0.03, fwdBMBranch)
		}
		b.log(v3(0, -g*0.3, 0.75), v3(0, g*0.3, 0.75), 0.03, fwdBMBranch)
		b.log(v3(-g*0.4, 0, 0.5), v3(g*0.3, 0, 1.0), 0.03, fwdBMBranch)
		m.SetMat(MatRock)
		m.BevelBox(WorldFrame().At(g*0.32, 0, 1.06), 0.09, 0.08, 0.07, 0.03, fwdBMRock, fwdBMRock.Scale(1.1))
		b.rockPile(g*0.6, g*0.55, 0.9, 5)
		if ag >= 2 {
			for _, p := range [][2]float64{{-0.75, -0.75}, {-0.4, -0.75}, {-0.75, -0.4}, {-0.4, -0.4}} {
				b.log(v3(g*p[0], g*p[1], 0.04), v3(g*p[0], g*p[1], 0.85*hk), 0.03, fwdBMBranch)
			}
			b.box(-g*0.8, -g*0.8, 0.82*hk, -g*0.35, -g*0.35, 0.87*hk, fwdBMBranch, MatBark)
			b.thorns(v3(-g*0.8, -g*0.8, 0.87*hk), v3(-g*0.35, -g*0.8, 0.87*hk), 0.2)
		}
		if ag >= 3 {
			b.bmTotem(-g*0.58, -g*0.58, 0.87*hk, 0.45)
			b.rockPile(-g*0.6, g*0.6, 0.8, 4)
		}
	case BDefAir:
		b.box(-g*0.4, -g*0.4, 0.04, g*0.4, g*0.4, 0.12, fwdBMRock, MatRock)
		m.SetMat(MatBark)
		m.Rod(v3(0, 0, 0.12), v3(0, 0, 1.5*hk), 0.04, 0.03, 6, fwdBMBranch)
		for _, s := range []float64{-1, 1} {
			fwdWing(m, v3(0, s*0.03, 1.2*hk), s, 0.45, 1, fwdBMBranch, hexc(0x2a2424), 0.3)
		}
		fwdSkull(m, v3(0.02, 0, 1.55*hk), 1.0, fwdBone, b.glow)
		m.SetMat(MatFlat)
		m.GlowDot(b.glow, v3(0, 0, 1.62*hk), 0.08)
	case BPowerGen:
		b.box(-g*0.6, -g*0.6, 0.04, g*0.6, g*0.6, 0.12, fwdBMRock.Scale(0.85), MatRock)
		b.monolith(0, 0, 0.12, 1.4*hk, g*0.22, fwdBMRock, v3(0, 0, 0), b.glow)
		m.SetMat(MatFlat)
		m.Torus(v3(0, 0, 0.9*hk), v3(0, 0, 1), g*0.45, 0.022, 10, 4, b.glow)
	case BShieldGen:
		b.box(-g*0.7, -g*0.7, 0.04, g*0.7, g*0.7, 0.12, fwdBMRock.Scale(0.85), MatRock)
		for i := 0; i < 4; i++ {
			a := math.Pi/4 + float64(i)*math.Pi/2
			x, y := math.Cos(a)*g*0.55, math.Sin(a)*g*0.55
			if i == 0 {
				b.bmTotem(x, y, 0.12, 0.7*hk)
			} else {
				b.monolith(x, y, 0.12, 0.65*hk, g*0.1, fwdBMRock, v3(0, 0, 0), b.glow)
			}
		}
		m.SetMat(MatFlat)
		m.Lathe(0, 0, 0.5*hk, 0.4, [][2]float64{{0, 0}, {0.3, 0.17}, {0.5, 0.2}, {0.7, 0.17}, {1, 0}}, 8, b.glow.Scale(0.75), false)
		m.GlowDot(b.glow, v3(0, 0, 0.7*hk), 0.14)
	default:
		return false
	}
	b.ageDecor(k)
	b.ageGrow(k)
	return true
}

func (k *fwdBK) bmFac() float64 {
	return math.Max(1, k.s/2.4)
}

func (k *fwdBK) chTower(x, y, z0, r, h float64, n int) {
	m := k.m
	k.tower(x, y, z0, r, h, n)
	m.SetMat(MatMetal)
	for _, u := range []float64{0.3, 0.7} {
		m.Lathe(x, y, z0+h*u, 0.04, [][2]float64{{0, r * 1.02}, {1, r * 1.02}}, n, fwdBrass, true)
	}
	for i := 0; i < n; i++ {
		a := (float64(i) + 0.5) / float64(n) * 2 * math.Pi
		p := v3(x+math.Cos(a)*r, y+math.Sin(a)*r, z0+h)
		fwdSpike(m, p, p.Add(v3(math.Cos(a)*r*0.5, math.Sin(a)*r*0.5, r*0.9)), r*0.14, fwdCHIron.Scale(1.3))
	}
	m.SetMat(MatMetal)
	m.Lathe(x, y, z0+h, r*2.6, [][2]float64{{0, r * 0.95}, {0.3, r * 0.6}, {1, 0}}, n, fwdCHIronD, false)
	fwdSpike(m, v3(x, y, z0+h+r*2.5), v3(x, y, z0+h+r*3.2), r*0.08, fwdBrass)
}

func (k *fwdBK) longhouse(x0, y0, x1, y1, h, rh float64) {
	m := k.m
	m.SetMat(MatLog)
	m.BevelBox(WorldFrame().At((x0+x1)/2, (y0+y1)/2, 0.06+h/2), (x1-x0)/2, (y1-y0)/2, h/2, 0.015, fwdNorWood, fwdNorWood.Scale(1.1))
	if k.rec {
		k.pw3Rec(x0, y0, x1, y1, 0.06, 0.06+h)
		k.shells[len(k.shells)-1].Sty, k.shells[len(k.shells)-1].Col = pw3Bm+1, fwdNorWood
	}
	so, sr, ss := k.stone, k.roof, k.stoneMat
	k.stone, k.roof, k.stoneMat = fwdNorWood.Scale(0.9), fwdNorRoof, MatPlank
	k.roofX(x0-0.05, y0-0.06, x1+0.05, y1+0.06, 0.06+h, rh, 0.08, fwdNorRoof, MatThatch)
	k.stone, k.roof, k.stoneMat = so, sr, ss
	m.SetMat(MatBark)
	for _, c := range [][2]float64{{x1, y1}, {x1, y0}, {x0, y1}} {
		for i := 0; i < 4; i++ {
			z := 0.06 + (float64(i)+0.5)*h/4
			if i%2 == 0 {
				m.Rod(v3(c[0]-0.04, c[1], z), v3(c[0]+0.05, c[1], z), 0.022, 0.022, 6, fwdNorWood.Scale(1.1))
			} else {
				m.Rod(v3(c[0], c[1]-0.04, z), v3(c[0], c[1]+0.05, z), 0.022, 0.022, 6, fwdNorWood.Scale(1.1))
			}
		}
	}
	n := int((x1 - x0) / 0.22)
	for i := 0; i < n; i++ {
		x := x0 + (float64(i)+0.5)*(x1-x0)/float64(n)
		f := Frame{v3(x, y1+0.012, 0.06+h*0.6), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
		fwdShield(m, f, 0.42, 0, ternRGB(i%2 == 0, k.c.PC, hexc(0xc8b890)), fwdIron, fwdIron)
	}
	ym := (y0 + y1) / 2
	z := 0.06 + h
	for _, x := range []float64{x0 - 0.1, x1 + 0.1} {
		s := ternF(x > x0, 1.0, -1.0)
		for _, d := range []float64{-1, 1} {
			k.beam(v3(x, ym+d*((y1-y0)/2+0.08), z-0.05), v3(x, ym-d*0.04, z+rh+0.1), 0.02, fwdWoodD)
		}
		fwdHorn(m, []V3{v3(x, ym, z+rh+0.06), v3(x+s*0.06, ym, z+rh+0.16), v3(x+s*0.12, ym, z+rh+0.14), v3(x+s*0.14, ym, z+rh+0.06)}, 0.025, fwdWoodD)
	}
	m.SetMat(MatPlank)
	m.BevelBox(WorldFrame().At((x0+x1)/2, ym, z+rh+0.02), 0.06, 0.05, 0.04, 0.01, fwdWoodD, fwdWoodD)
	k.longGrow(x0, y0, x1, y1, h, rh)
}

func (k *fwdBK) totem(x, y, z0, h float64) {
	m := k.m
	m.SetMat(MatBark)
	m.Rod(v3(x, y, z0), v3(x, y, z0+h), 0.045, 0.035, 6, fwdNorWood)
	for i := 0; i < 3; i++ {
		z := z0 + h*(0.3+0.22*float64(i))
		m.SetMat(MatPlank)
		m.BevelBox(WorldFrame().At(x, y, z), 0.055, 0.055, 0.05, 0.012, fwdNorWood.Scale(0.9+0.1*float64(i%2)), fwdNorWood)
		m.SetMat(MatFlat)
		m.Face(k.c.PC, v3(x+0.056, y-0.03, z+0.01), v3(x+0.056, y+0.03, z+0.01), v3(x+0.056, y, z-0.03))
		m.Face(fwdVoid, v3(x+0.057, y-0.035, z+0.03), v3(x+0.057, y-0.012, z+0.03), v3(x+0.057, y-0.02, z+0.015))
		m.Face(fwdVoid, v3(x+0.057, y+0.035, z+0.03), v3(x+0.057, y+0.012, z+0.03), v3(x+0.057, y+0.02, z+0.015))
	}
	fwdSkull(m, v3(x, y, z0+h+0.04), 0.9, fwdBone, RGB{})
	for _, s := range []float64{-1, 1} {
		fwdHorn(m, []V3{v3(x, y+s*0.04, z0+h+0.05), v3(x-0.02, y+s*0.12, z0+h+0.1), v3(x, y+s*0.14, z0+h+0.2)}, 0.02, fwdBone)
	}
}

func (k *fwdBK) ironWall(a, b V3, h float64) {
	m := k.m
	d := b.Sub(a)
	l := d.Len()
	f := FrameAlong(a, b, v3(0, 0, 1))
	m.SetMat(MatMetal)
	m.BevelBox(f.At(l/2, 0, h/2), l/2, 0.04, h/2, 0.01, fwdCHIron, fwdCHIron.Scale(1.2))
	n := int(l / 0.12)
	for i := 0; i <= n; i++ {
		p := f.P(float64(i)*l/float64(max(n, 1)), 0, h)
		fwdSpike(m, p, p.Add(v3(0, 0, 0.1)), 0.02, fwdCHIron.Scale(1.4))
	}
	m.BevelBox(f.At(l/2, 0, h*0.7), l/2, 0.045, 0.02, 0.005, fwdBrass, fwdBrass)
}

func fwdCHBld(m *Mesh, k BKind, c *SFBCtx) bool {
	m.ZBuf = true
	b := fwdBNew(m, c)
	defer b.done()
	defer b.pwDarkSmall(k)
	defer b.pw3Finish(k)
	g := b.s / 2
	ag := b.age
	hk := 1 + 0.1*ag
	fire := fwdCHFire
	b.stone, b.roof, b.trim = hexc(0x5a5862), fwdCHIronD, fwdBrass
	b.roofMat = MatMetal
	b.ground(hexc(0x3a3632), MatGround)
	nor := func() {
		b.stone, b.roof, b.stoneMat, b.roofMat = fwdNorWood, fwdNorRoof, MatLog, MatThatch
	}
	switch k {
	case BTownCenter:
		b.chBlock(-g*0.65, -g*0.6, g*0.45, g*0.45, 0.06, 0.85*hk)
		b.crenelBox(-g*0.65, -g*0.6, g*0.45, g*0.45, 0.85*hk, 0.08)
		m.SetMat(MatMetal)
		m.Pyramid(-g*0.5, -g*0.45, g*0.3, g*0.3, 0.85*hk, 0.55, fwdCHIronD)
		b.chTower(-g*0.55, -g*0.5, 0.06, g*0.24, 2.0*hk, 8)
		for _, p := range [][2]float64{{g * 0.55, -g * 0.6}, {g * 0.55, g * 0.5}, {-g * 0.6, g * 0.55}} {
			b.chTower(p[0], p[1], 0.06, g*0.13, 1.2*hk, 6)
		}
		b.door(0, g*0.45, -g*0.08, 0.34, 0.55, 1, fwdVoid)
		b.star(0, g*0.45, -g*0.08, 0.72*hk, 0.14, fwdBrass)
		m.SetMat(MatFlat)
		m.Glow(fire, fwdBPt(0, g*0.462, -g*0.08-0.12, 0.08), fwdBPt(0, g*0.462, -g*0.08+0.12, 0.08), fwdBPt(0, g*0.462, -g*0.08+0.1, 0.5), fwdBPt(0, g*0.462, -g*0.08-0.1, 0.5))
		for _, u := range []float64{-g * 0.4, g * 0.25} {
			b.slit(1, g*0.45, u, 0.35*hk, 0.65*hk)
		}
		b.banner(1, g*0.45, -g*0.1, 0.3, 0.75*hk, 0.14)
		b.brazier(g*0.75, -g*0.3, 0.06, 1.3, fire)
		b.brazier(g*0.75, g*0.15, 0.06, 1.3, fire)
		b.skulls(g*0.7, g*0.75, 0.06, 6, 1.1)
		if ag >= 2 {
			b.ironWall(v3(g*0.9, -g*0.9, 0.06), v3(g*0.9, -g*0.45, 0.06), 0.25)
			b.totem(-g*0.8, g*0.85, 0.06, 0.7)
		}
	case BHouse:
		nor()
		b.longhouse(-g*0.6, -g*0.4, g*0.5, g*0.35, 0.32*hk, 0.38)
		b.door(1, g*0.35+0.002, g*0.0, 0.18, 0.28, 2, fwdWoodD)
		b.door(0, g*0.5+0.002, -g*0.02, 0.18, 0.28, 2, fwdWoodD)
		m.SetMat(MatFur)
		m.Face(hexc(0x8a7a6a), v3(g*0.51, -g*0.35, 0.3), v3(g*0.51, -g*0.18, 0.3), v3(g*0.53, -g*0.18, 0.12), v3(g*0.53, -g*0.35, 0.12))
		b.totem(g*0.75, g*0.7, 0.06, 0.5)
	case BMill:
		nor()
		for _, p := range [][2]float64{{-0.5, -0.5}, {0.2, -0.5}, {-0.5, 0.2}, {0.2, 0.2}} {
			b.log(v3(g*p[0], g*p[1], 0.06), v3(g*p[0], g*p[1], 0.3), 0.04, fwdWoodD)
		}
		b.longhouse(-g*0.6, -g*0.6, g*0.3, g*0.3, 0.32*hk, 0.32)
		m.SetMat(MatFlat)
		b.door(0, g*0.3+0.002, -g*0.15, 0.16, 0.26, 2, fwdWoodD)
		for i := 0; i < 2; i++ {
			y := g*0.55 + 0.18*float64(i)
			b.beam(v3(-g*0.3, y, 0.42), v3(g*0.6, y, 0.42), 0.012, fwdWoodD)
			for j := 0; j < 5; j++ {
				x := -g*0.2 + float64(j)*g*0.17
				m.SetMat(MatSkin)
				m.Face(hexc(0x9aa0a0), v3(x, y, 0.4), v3(x+0.03, y, 0.4), v3(x+0.015, y, 0.25))
			}
		}
		b.barrel(g*0.7, -g*0.6, 0.06, 0.12)
	case BLumber:
		nor()
		b.longhouse(-g*0.7, -g*0.65, g*0.1, g*0.0, 0.3*hk, 0.3)
		for i := 0; i < 6; i++ {
			z := 0.11 + 0.1*float64(i/3)
			y := g*0.35 + 0.11*float64(i%3) + 0.05*float64(i/3)
			b.log(v3(-g*0.6, y, z), v3(g*0.6, y, z), 0.055, fwdNorWood)
		}
		m.SetMat(MatBark)
		m.Rod(v3(g*0.6, -g*0.45, 0.06), v3(g*0.6, -g*0.45, 0.2), 0.08, 0.08, 7, fwdNorWood)
		fwdAxe(m, v3(g*0.6, -g*0.45, 0.2), v3(0.3, 0.2, 1), 1, 0.3, 0.1, false, fwdSteel, fwdWood)
		b.totem(g*0.75, g*0.2, 0.06, 0.55)
	case BMining:
		for i, p := range [][3]float64{{-0.3, -0.3, 0.8}, {0.15, -0.5, 0.55}, {-0.5, 0.2, 0.55}} {
			b.monolith(g*p[0], g*p[1], 0.04, p[2]*hk, g*(0.5-0.08*float64(i)), hexc(0x403c3e), v3(0, 0, 0), RGB{})
		}
		b.box(g*0.2, g*0.05-0.22, 0.06, g*0.3, g*0.05+0.22, 0.5, fwdCHIron, MatMetal)
		hx, hy := -g*0.05, g*0.55
		for _, d := range []float64{-1, 1} {
			b.beam(v3(hx-0.2, hy+d*0.18, 0.06), v3(hx, hy+d*0.08, 0.95*hk), 0.02, fwdCHIron)
			b.beam(v3(hx+0.2, hy+d*0.18, 0.06), v3(hx, hy+d*0.08, 0.95*hk), 0.02, fwdCHIron)
		}
		m.SetMat(MatMetal)
		m.Torus(v3(hx, hy, 0.95*hk), v3(0, 1, 0), 0.14, 0.02, 10, 4, fwdCHIron.Scale(1.3))
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			p := v3(hx+math.Cos(a)*0.15, hy, 0.95*hk+math.Sin(a)*0.15)
			fwdSpike(m, p, p.Add(v3(math.Cos(a)*0.07, 0, math.Sin(a)*0.07)), 0.014, fwdBrass)
		}
		m.Rod(v3(hx, hy, 0.95*hk), v3(g*0.25, g*0.05, 0.45), 0.004, 0.004, 3, fwdIron)
		for _, d := range []float64{-0.07, 0.07} {
			m.Rod(v3(g*0.3, g*0.05+d, 0.07), v3(g*0.9, g*0.05+d, 0.07), 0.008, 0.008, 4, fwdIron)
		}
		m.SetMat(MatMetal)
		m.BevelBox(WorldFrame().At(g*0.62, g*0.05, 0.14), 0.09, 0.07, 0.05, 0.012, fwdCHIron, fwdCHIron.Scale(1.2))
		m.SetMat(MatRock)
		m.BevelBox(WorldFrame().At(g*0.62, g*0.05, 0.2).Yaw(0.5), 0.06, 0.05, 0.03, 0.015, hexc(0x6a5a4a), hexc(0x8a6a4a))
		b.door(0, g*0.3, g*0.05, 0.3, 0.38, 1, fwdVoid)
		m.SetMat(MatFlat)
		m.GlowDot(fire, v3(g*0.32, g*0.05, 0.15), 0.05)
		b.beam(v3(g*0.55, g*0.6, 0.06), v3(g*0.55, g*0.6, 0.8), 0.025, fwdCHIron)
		b.beam(v3(g*0.55, g*0.6, 0.78), v3(g*0.1, g*0.6, 0.6), 0.018, fwdCHIron)
		fwdSpike(m, v3(g*0.55, g*0.6, 0.8), v3(g*0.55, g*0.6, 0.95), 0.02, fwdBrass)
		b.crate(g*0.7, g*0.15, 0.06, 0.16)
		b.skulls(g*0.75, -g*0.6, 0.06, 4, 1)
	case BFarm:
		m.SetMat(MatGround)
		for i := -3; i <= 3; i++ {
			m.BevelBox(WorldFrame().At(float64(i)*g*0.26, 0, 0.075), g*0.09, g*0.85, 0.02, 0.012, hexc(0x4a4436), hexc(0x5a5a40))
			for j := -3; j <= 3; j++ {
				x, y := float64(i)*g*0.26, float64(j)*g*0.24
				m.SetMat(MatLeaf)
				m.Lathe(x, y, 0.09, 0.06, [][2]float64{{0, 0.035}, {1, 0}}, 5, hexc(0x6a7a4a), false)
				m.SetMat(MatGround)
			}
		}
		if ag >= 3 {
			b.totem(g*0.55, g*0.6, 0.06, 0.55)
		}
		pw3Farm(m, pw3StyFor(c.F.Key, c.PC, c.Glow), b.s, int(ag), true, false, 0.06)
	case BNursery:
		nor()
		b.longhouse(-g*0.75, -g*0.75, -g*0.05, -g*0.1, 0.3*hk, 0.28)
		for _, e := range [][4]float64{{0.85, -0.85, 0.85, 0.85}, {0.85, 0.85, -0.85, 0.85}, {-0.85, 0.85, -0.85, 0}} {
			b.stakes(v3(g*e[0], g*e[1], 0.06), v3(g*e[2], g*e[3], 0.06), 9, 0.3, 0.025, fwdNorWood, 0)
		}
		m.SetMat(MatThatch)
		m.Lathe(g*0.35, g*0.35, 0.06, 0.18, [][2]float64{{0, 0.18}, {1, 0.04}}, 7, hexc(0xa08a50), false)
	case BDock:
		nor()
		b.box(-g*0.9, -g*0.25, 0.02, g*0.9, g*0.25, 0.1, fwdNorWood, MatPlank)
		for _, p := range [][2]float64{{-0.85, -0.25}, {-0.85, 0.25}, {0.85, -0.25}, {0.85, 0.25}, {0.0, -0.25}, {0.0, 0.25}} {
			b.log(v3(g*p[0], g*p[1], -0.1), v3(g*p[0], g*p[1], 0.25), 0.045, fwdWoodD)
		}
		b.longhouse(-g*0.8, -g*0.85, -g*0.1, -g*0.35, 0.3*hk, 0.32)
		hf := Frame{v3(g*0.25, g*0.55, 0.12), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		m.SetMat(MatPlank)
		m.LoftF(hf, []float64{-0.5, -0.4, 0, 0.4, 0.5}, [][][2]float64{fwdHullSec(0.03, 0.04, 0.18), fwdHullSec(0.12, 0.08, 0.1), fwdHullSec(0.16, 0.1, 0.08), fwdHullSec(0.12, 0.08, 0.1), fwdHullSec(0.03, 0.04, 0.18)}, fwdNorWood, true)
		fwdHorn(m, []V3{hf.P(0.5, 0, 0.18), hf.P(0.55, 0, 0.3), hf.P(0.5, 0, 0.38), hf.P(0.58, 0, 0.4)}, 0.025, fwdWoodD)
		b.flag(g*0.8, -g*0.2, 0.1, 0.7)
	case BBarracks:
		b.chBlock(-g*0.75, -g*0.7, g*0.1, g*0.15, 0.06, 0.55*hk)
		b.crenelBox(-g*0.75, -g*0.7, g*0.1, g*0.15, 0.55*hk, 0.08)
		b.chTower(-g*0.7, -g*0.65, 0.06, g*0.15, 1.15*hk, 6)
		b.door(0, g*0.1, -g*0.25, 0.28, 0.42, 1, fwdVoid)
		b.star(1, g*0.15, -g*0.3, 0.38*hk, 0.11, fwdBrass)
		b.ironWall(v3(g*0.85, -g*0.85, 0.06), v3(g*0.85, g*0.85, 0.06), 0.24)
		b.ironWall(v3(-g*0.85, g*0.85, 0.06), v3(g*0.85, g*0.85, 0.06), 0.24)
		for i := 0; i < 4; i++ {
			x := g*0.3 + 0.08*float64(i)
			fwdAxe(m, v3(x, g*0.55, 0.08), v3(0, 0.12, 1), 1, 0.3, 0.09, i%2 == 0, fwdSteel.Scale(0.8), fwdWoodD)
		}
		b.beam(v3(g*0.25, g*0.57, 0.33), v3(g*0.62, g*0.57, 0.33), 0.012, fwdWoodD)
		b.brazier(g*0.5, -g*0.4, 0.06, 1.1, fire)
		b.banner(0, g*0.1, g*0.05, 0.25, 0.5*hk, 0.12)
	case BArchery:
		fwdCHHuntCamp(b, g, hk)
	case BStable:
		b.chBlock(-g*0.7, -g*0.75, g*0.1, g*0.75, 0.06, 0.5*hk)
		m.SetMat(MatMetal)
		b.roofY(-g*0.7, -g*0.75, g*0.1, g*0.75, 0.5*hk, 0.35, 0.06, fwdCHIronD, MatMetal)
		for i := -1; i <= 1; i++ {
			b.door(0, g*0.1, float64(i)*g*0.48, 0.3, 0.38, 1, fwdVoid)
			m.SetMat(MatFlat)
			m.GlowDot(fire, v3(g*0.12, float64(i)*g*0.48, 0.3), 0.02)
			fwdSpike(m, v3(g*0.12, float64(i)*g*0.48, 0.5*hk), v3(g*0.25, float64(i)*g*0.48, 0.6*hk), 0.025, fwdCHIron.Scale(1.3))
		}
		b.ironWall(v3(g*0.85, -g*0.8, 0.06), v3(g*0.85, g*0.8, 0.06), 0.22)
		b.chTower(-g*0.7, g*0.75, 0.06, g*0.14, 1.0*hk, 6)
		b.skulls(g*0.5, g*0.6, 0.06, 4, 1)
	case BSiege:
		b.chBlock(-g*0.75, -g*0.7, g*0.0, g*0.45, 0.06, 0.6*hk)
		m.SetMat(MatMetal)
		b.roofY(-g*0.75, -g*0.7, g*0.0, g*0.45, 0.6*hk, 0.32, 0.06, fwdCHIronD, MatMetal)
		for _, p := range [][2]float64{{-0.55, -0.5}, {-0.25, -0.5}} {
			m.SetMat(MatMetal)
			m.Lathe(g*p[0], g*p[1], 0.6*hk, 0.9, [][2]float64{{0, 0.1}, {0.8, 0.08}, {1, 0.11}}, 6, fwdCHIron, true)
			m.SetMat(MatFlat)
			m.GlowDot(fire, v3(g*p[0], g*p[1], 0.6*hk+0.95), 0.06)
		}
		b.door(0, 0, -g*0.1, 0.45, 0.48, 1, fwdVoid)
		m.SetMat(MatFlat)
		m.Glow(fire, v3(0.008, -g*0.1-0.18, 0.08), v3(0.008, -g*0.1+0.18, 0.08), v3(0.008, -g*0.1+0.15, 0.35), v3(0.008, -g*0.1-0.15, 0.35))
		cf := Frame{v3(g*0.45, g*0.3, 0.2), v3(1, 0.3, 0).Norm(), v3(-0.3, 1, 0).Norm(), v3(0, 0, 1)}.Pitch(-0.25)
		m.SetMat(MatMetal)
		m.LoftF(cf, []float64{-0.25, -0.2, 0.15, 0.25}, [][][2]float64{fwdSecN(0.08, 0.08, 8), fwdSecN(0.13, 0.13, 8), fwdSecN(0.11, 0.11, 8), fwdSecN(0.14, 0.14, 8)}, fwdBrass, true)
		m.SetMat(MatFlat)
		m.GlowDot(fire, cf.P(0.26, 0, 0), 0.05)
		b.crate(g*0.6, -g*0.5, 0.06, 0.18)
	case BAirbase:
		b.monolith(-g*0.3, -g*0.3, 0.04, 1.8*hk, g*0.42, hexc(0x3c3a3e), v3(0.05, 0.04, 0), fire)
		b.monolith(g*0.3, -g*0.45, 0.04, 1.05*hk, g*0.3, hexc(0x44403e), v3(-0.1, 0.05, 0), RGB{})
		b.monolith(-g*0.55, g*0.35, 0.04, 1.2*hk, g*0.3, hexc(0x403c3c), v3(0.08, -0.1, 0), RGB{})
		if b.rec {
			pw3RockLedges(m, -g*0.3, -g*0.3, 0.04, 1.8*hk, g*0.42, v3(0.05, 0.04, 0), hexc(0x3c3a3e), 1)
			pw3RockLedges(m, g*0.3, -g*0.45, 0.04, 1.05*hk, g*0.3, v3(-0.1, 0.05, 0), hexc(0x44403e), 2)
			pw3RockLedges(m, -g*0.55, g*0.35, 0.04, 1.2*hk, g*0.3, v3(0.08, -0.1, 0), hexc(0x403c3c), 3)
		}
		for i := 0; i < 3; i++ {
			z := 0.9 + 0.3*float64(i)
			a := v3(-g*0.3+0.1, -g*0.3+0.1, z)
			e := a.Add(v3(0.45-0.08*float64(i), 0.3*float64(i%2)+0.1, 0.05))
			b.beam(a, e, 0.022, fwdCHIron)
			m.SetMat(MatMetal)
			for j := 0; j < 3; j++ {
				m.Torus(e.Add(v3(0, 0, -0.05-0.05*float64(j))), v3(float64(j%2), 1, 0).Norm(), 0.025, 0.007, 6, 3, fwdCHIron.Scale(1.3))
			}
		}
		b.skulls(g*0.5, g*0.6, 0.06, 8, 1.3)
		b.brazier(g*0.6, g*0.0, 0.06, 1.2, fire)
	case BBlacksmith:
		b.chBlock(-g*0.7, -g*0.6, g*0.15, g*0.45, 0.06, 0.5*hk)
		m.SetMat(MatMetal)
		b.roofX(-g*0.7, -g*0.6, g*0.15, g*0.45, 0.5*hk, 0.32, 0.06, fwdCHIronD, MatMetal)
		b.door(0, g*0.15, -g*0.05, 0.26, 0.38, 1, fwdVoid)
		m.SetMat(MatFlat)
		m.Glow(fire, v3(g*0.152, -g*0.05-0.1, 0.08), v3(g*0.152, -g*0.05+0.1, 0.08), v3(g*0.152, -g*0.05+0.08, 0.3), v3(g*0.152, -g*0.05-0.08, 0.3))
		b.box(-g*0.5, -g*0.35, 0.5*hk, -g*0.25, -g*0.1, 1.3*hk, fwdCHIron, MatMetal)
		for i := 0; i < 4; i++ {
			a := float64(i) * math.Pi / 2
			p := v3(-g*0.375+math.Cos(a)*g*0.13, -g*0.225+math.Sin(a)*g*0.13, 1.25*hk)
			fwdSpike(m, p, p.Add(v3(math.Cos(a)*0.06, math.Sin(a)*0.06, 0.15)), 0.02, fwdBrass)
		}
		m.SetMat(MatFlat)
		m.GlowDot(fire, v3(-g*0.375, -g*0.225, 1.35*hk), 0.07)
		m.SetMat(MatMetal)
		m.BevelBox(WorldFrame().At(g*0.5, g*0.5, 0.2), 0.11, 0.05, 0.035, 0.012, fwdIron, fwdSteel)
		m.BevelBox(WorldFrame().At(g*0.5, g*0.5, 0.11), 0.05, 0.04, 0.06, 0.012, fwdIron.Scale(0.8), fwdIron)
		for i := 0; i < 3; i++ {
			fwdSword(m, v3(g*0.3+0.1*float64(i), -g*0.75, 0.08), v3(0, 0.12, 1), 1, 0.36, 0.024, 0, fwdSteel.Scale(0.8), fwdBrass)
		}
		b.brazier(g*0.7, g*0.0, 0.06, 1, fire)
	case BUniversity:
		b.chBlock(-g*0.7, -g*0.55, g*0.2, g*0.3, 0.06, 0.6*hk)
		m.SetMat(MatMetal)
		b.roofX(-g*0.7, -g*0.55, g*0.2, g*0.3, 0.6*hk, 0.36, 0.06, fwdCHIronD, MatMetal)
		b.chTower(g*0.4, g*0.4, 0.06, g*0.26, 1.4*hk, 8)
		fwdStar(m, v3(g*0.4+g*0.27, g*0.4, 0.9*hk), v3(1, 0, 0), 0.14, c.Glow)
		for i := -1; i <= 1; i++ {
			b.win(0, g*0.2, -g*0.12+float64(i)*g*0.25, 0.22, 0.5*hk, 0.08, c.Glow)
		}
		b.door(1, g*0.3, -g*0.35, 0.2, 0.34, 1, fwdVoid)
		m.SetMat(MatFlat)
		m.GlowDot(c.Glow, v3(g*0.4, g*0.4, 1.4*hk+0.95), 0.08)
	case BMarket:
		fwdCHLootMarket(b, g, hk)
	case BMonastery:
		b.box(-g*0.75, -g*0.75, 0.04, g*0.75, g*0.75, 0.16, b.stone.Scale(0.8), MatCut)
		b.box(-g*0.45, -g*0.45, 0.16, g*0.45, g*0.45, 0.28, b.stone, MatCut)
		b.pw3Box(-g*0.75, -g*0.75, g*0.75, g*0.75, 0.04, 0.16, true)
		b.pw3Box(-g*0.45, -g*0.45, g*0.45, g*0.45, 0.16, 0.28, true)
		cols := []RGB{hexc(0xb02020), hexc(0x6a8a30), hexc(0x3a68c0), hexc(0xb050b0)}
		for i := 0; i < 4; i++ {
			a := math.Pi/4 + float64(i)*math.Pi/2
			x, y := math.Cos(a)*g*0.62, math.Sin(a)*g*0.62
			m.SetMat(MatMetal)
			m.Lathe(x, y, 0.16, 0.9*hk, [][2]float64{{0, 0.07}, {0.9, 0.05}, {1, 0.08}}, 6, fwdCHIron, true)
			fwdStar(m, v3(x+0.08, y, 0.16+0.75*hk), v3(1, 0, 0), 0.09, cols[i])
			fwdStar(m, v3(x, y+0.08, 0.16+0.75*hk), v3(0, 1, 0), 0.09, cols[i])
			m.SetMat(MatFlat)
			m.GlowDot(cols[i], v3(x, y, 0.16+0.95*hk), 0.04)
		}
		b.grave(0, 0, 0.28, 2.0, 2)
		b.brazier(0, 0, 0.42, 1.5, fire)
		b.skulls(g*0.55, -g*0.1, 0.16, 6, 1)
		b.banner(0, g*0.45, 0, 0.3, 0.7, 0.14)
	case BCastle:
		b.chBlock(-g*0.72, -g*0.72, g*0.72, g*0.72, 0.06, 0.8*hk)
		b.crenelBox(-g*0.72, -g*0.72, g*0.72, g*0.72, 0.8*hk, 0.08)
		for i, p := range [][2]float64{{-0.72, -0.72}, {0.72, -0.72}, {0.72, 0.72}, {-0.72, 0.72}} {
			h := (1.3 + 0.3*float64((i+1)%2)) * hk
			b.chTower(g*p[0], g*p[1], 0.06, g*0.2, h, 8)
		}
		b.chTower(-g*0.3, -g*0.3, 0.8*hk, g*0.26, 1.4*hk, 8)
		b.door(0, g*0.72, 0, 0.42, 0.58, 1, fwdVoid)
		m.SetMat(MatMetal)
		for i := 0; i < 5; i++ {
			y := -0.16 + 0.08*float64(i)
			m.Rod(v3(g*0.735, y, 0.06), v3(g*0.735, y, 0.6), 0.008, 0.008, 4, fwdCHIron.Scale(1.3))
		}
		b.star(0, g*0.72, 0, 0.72*hk, 0.15, fwdBrass)
		b.banner(0, g*0.72, -g*0.38, 0.25, 0.7, 0.14)
		b.banner(0, g*0.72, g*0.38, 0.25, 0.7, 0.14)
		b.banner(1, g*0.72, 0, 0.25, 0.7, 0.14)
		b.brazier(g*0.88, g*0.5, 0.06, 1.1, fire)
	case BSpecA:
		b.chBlock(-g*0.6, -g*0.6, g*0.6, g*0.6, 0.06, 0.7*hk)
		cols := []RGB{hexc(0xb02020), hexc(0x6a8a30), hexc(0x3a68c0), hexc(0xb050b0)}
		for i, p := range [][2]float64{{-0.6, -0.6}, {0.6, -0.6}, {0.6, 0.6}, {-0.6, 0.6}} {
			b.chTower(g*p[0], g*p[1], 0.06, g*0.16, 1.15*hk, 6)
			m.SetMat(MatFlat)
			m.GlowDot(cols[i], v3(g*p[0]+g*0.17, g*p[1], 0.7*hk), 0.05)
			fwdStar(m, v3(g*p[0]+g*0.165, g*p[1], 0.85*hk), v3(1, 0, 0), 0.07, cols[i])
		}
		b.chTower(0, 0, 0.7*hk, g*0.28, 1.0*hk, 8)
		fwdStar(m, v3(g*0.29, 0, 1.15*hk), v3(1, 0, 0), 0.16, fwdBrass)
		b.door(0, g*0.6, 0, 0.3, 0.45, 1, fwdVoid)
		b.door(1, g*0.6, 0, 0.3, 0.45, 1, fwdVoid)
	case BSpecB:
		m.SetMat(MatFlat)
		m.Face(fwdVoid, v3(-g*0.55, -g*0.55, 0.065), v3(g*0.55, -g*0.55, 0.065), v3(g*0.55, g*0.55, 0.065), v3(-g*0.55, g*0.55, 0.065))
		m.GlowDot(fire, v3(0, 0, 0.07), 0.3)
		for _, e := range [][4]float64{{-0.6, -0.6, 0.6, -0.6}, {0.6, -0.6, 0.6, 0.6}, {0.6, 0.6, -0.6, 0.6}, {-0.6, 0.6, -0.6, -0.6}} {
			b.ironWall(v3(g*e[0], g*e[1], 0.06), v3(g*e[2], g*e[3], 0.06), 0.18)
		}
		for i := -2; i <= 2; i++ {
			y := float64(i) * g * 0.25
			m.SetMat(MatMetal)
			pts := Spline([]V3{v3(-g*0.6, y, 0.24), v3(0, y, 0.75*hk), v3(g*0.6, y, 0.24)}, 4)
			m.TubePath(pts, 0.02, 0.02, 5, fwdCHIron)
		}
		b.chTower(-g*0.82, -g*0.82, 0.06, g*0.12, 1.0*hk, 6)
		b.chTower(g*0.82, g*0.82, 0.06, g*0.12, 1.0*hk, 6)
		b.skulls(g*0.8, -g*0.6, 0.06, 7, 1.1)
	case BTech:
		b.box(-g*0.7, -g*0.7, 0.04, g*0.7, g*0.7, 0.14, b.stone.Scale(0.8), MatCut)
		b.box(-g*0.45, -g*0.45, 0.14, g*0.45, g*0.45, 0.26, b.stone, MatCut)
		b.pw3Box(-g*0.7, -g*0.7, g*0.7, g*0.7, 0.04, 0.14, true)
		b.pw3Box(-g*0.45, -g*0.45, g*0.45, g*0.45, 0.14, 0.26, true)
		m.SetMat(MatMetal)
		m.Rod(v3(0, 0, 0.26), v3(0, 0, 1.3*hk), 0.04, 0.03, 6, fwdCHIron)
		for _, n := range []V3{v3(1, 0, 0), v3(-1, 0, 0)} {
			fwdStar(m, v3(n.X*0.04, 0, 1.0*hk), n, 0.36, fwdBrass)
		}
		b.grave(0, g*0.25, 0.26, 1.5, 2)
		m.SetMat(MatFlat)
		m.Face(fwdBlood, v3(-0.12, g*0.25-0.06, 0.375), v3(0.12, g*0.25-0.06, 0.375), v3(0.12, g*0.25+0.06, 0.375), v3(-0.12, g*0.25+0.06, 0.375))
		m.GlowDot(c.Glow, v3(0, 0, 1.0*hk), 0.08)
		for i := 0; i < 4; i++ {
			a := math.Pi/4 + float64(i)*math.Pi/2
			b.brazier(math.Cos(a)*g*0.6, math.Sin(a)*g*0.6, 0.14, 1, fire)
		}
		b.skulls(g*0.55, 0, 0.14, 5, 1)
	case BWonder:
		b.box(-g*0.9, -g*0.9, 0.03, g*0.9, g*0.9, 0.16, hexc(0x34303a), MatCut)
		h := 5.2 + 0.25*ag
		m.SetMat(MatMetal)
		m.Lathe(0, 0, 0.16, h, [][2]float64{{0, g * 0.48}, {0.1, g * 0.38}, {0.4, g * 0.24}, {0.75, g * 0.13}, {0.95, g * 0.05}, {1, 0}}, 8, fwdCHIronD, true)
		for i := 1; i <= 5; i++ {
			u := float64(i) * 0.15
			r := g * (0.46 - 0.42*u)
			z := 0.16 + h*u
			m.SetMat(MatMetal)
			m.Lathe(0, 0, z, 0.06, [][2]float64{{0, r * 1.1}, {1, r * 1.05}}, 8, fwdBrass, true)
			for j := 0; j < 8; j++ {
				a := (float64(j) + 0.5*float64(i%2)) / 8 * 2 * math.Pi
				p := v3(math.Cos(a)*r*1.05, math.Sin(a)*r*1.05, z)
				fwdSpike(m, p, p.Add(v3(math.Cos(a)*r*0.35, math.Sin(a)*r*0.35, r*0.5)), r*0.08, fwdCHIron.Scale(1.4))
			}
		}
		for i := 0; i < 4; i++ {
			a := math.Pi/4 + float64(i)*math.Pi/2
			b.chTower(math.Cos(a)*g*0.82, math.Sin(a)*g*0.82, 0.16, g*0.14, 1.4, 6)
		}
		m.SetMat(MatFlat)
		m.GlowDot(c.Glow, v3(0, 0, 0.16+h+0.1), 0.25)
		fwdStar(m, v3(g*0.4, 0, h*0.35), v3(1, 0, 0), 0.4, fwdBrass)
		b.door(0, g*0.55, 0, 0.5, 0.7, 1, fwdVoid)
		m.Glow(fire, v3(g*0.562, -0.14, 0.2), v3(g*0.562, 0.14, 0.2), v3(g*0.562, 0.1, 0.65), v3(g*0.562, -0.1, 0.65))
		b.skulls(g*0.8, g*0.6, 0.16, 12, 1.6)
	case BTower:
		b.chTower(0, 0, 0.04, g*0.45, 1.2*hk, 6)
		b.slit(0, g*0.43, 0, 0.5*hk, 0.85*hk)
		b.slit(1, g*0.43, 0, 0.5*hk, 0.85*hk)
		b.banner(0, g*0.44, -g*0.25, 0.3, 0.7, 0.1)
	case BDefInf:
		for _, p := range [][2]float64{{-0.5, -0.5}, {0.5, -0.5}, {-0.5, 0.5}, {0.5, 0.5}} {
			b.log(v3(g*p[0], g*p[1], 0.04), v3(g*p[0]*0.8, g*p[1]*0.8, 1.0*hk), 0.04, fwdNorWood)
		}
		b.box(-g*0.6, -g*0.6, 0.95*hk, g*0.6, g*0.6, 1.0*hk, fwdNorWood, MatPlank)
		b.stakes(v3(-g*0.6, g*0.6, 1.0*hk), v3(g*0.6, g*0.6, 1.0*hk), 6, 0.22, 0.02, fwdNorWood, 0)
		b.stakes(v3(g*0.6, -g*0.6, 1.0*hk), v3(g*0.6, g*0.6, 1.0*hk), 6, 0.22, 0.02, fwdNorWood, 0)
		m.SetMat(MatFur)
		m.Lathe(0, 0, 1.3*hk, 0.35, [][2]float64{{0, g * 0.75}, {1, 0}}, 6, hexc(0x7a6448), false)
		b.totem(g*0.55, -g*0.55, 1.0*hk, 0.3)
		for i := 0; i < 3; i++ {
			fwdPolearm(m, fwdWF(v3(-g*0.3+0.1*float64(i), g*0.55, 1.0*hk), v3(0.1, 0.3, 1)), 0.8, 0, 0.4, 0, fwdSteel, fwdWood)
		}
	case BDefVeh:
		b.chTower(0, 0, 0.04, g*0.6, 0.6*hk, 8)
		cf := WorldFrame().At(0, 0, 0.95*hk).Yaw(math.Pi / 4).Pitch(0.12)
		m.SetMat(MatMetal)
		m.LoftF(cf, []float64{-0.25, -0.18, 0.1, 0.42, 0.5}, [][][2]float64{fwdSecN(0.07, 0.07, 8), fwdSecN(0.13, 0.13, 8), fwdSecN(0.12, 0.12, 8), fwdSecN(0.1, 0.1, 8), fwdSecN(0.13, 0.13, 8)}, fwdBrass, true)
		m.SetMat(MatFlat)
		m.GlowDot(fire, cf.P(0.5, 0, 0), 0.06)
		for _, s := range []float64{-1, 1} {
			fwdHorn(m, []V3{cf.P(0.35, s*0.08, 0.08), cf.P(0.28, s*0.16, 0.16), cf.P(0.34, s*0.18, 0.28)}, 0.03, fwdBone.Scale(0.8))
		}
		b.slit(0, g*0.58, 0, 0.25, 0.45)
	case BDefAir:
		b.chTower(0, 0, 0.04, g*0.42, 1.25*hk, 6)
		m.SetMat(MatFlat)
		m.Torus(v3(0, 0, 1.25*hk+0.5), v3(0, 0, 1), g*0.5, 0.025, 10, 4, c.Glow)
		m.GlowDot(c.Glow, v3(0, 0, 1.25*hk+0.5), 0.12)
		b.win(0, g*0.4, 0, 0.5, 0.85, 0.08, c.Glow)
	case BPowerGen:
		b.box(-g*0.6, -g*0.6, 0.04, g*0.6, g*0.6, 0.16, b.stone.Scale(0.85), MatCut)
		b.obelisk(0, 0, 0.16, 1.5*hk, 0.14, fwdCHIron, c.Glow)
		fwdStar(m, v3(0.15, 0, 1.0*hk), v3(1, 0, 0), 0.13, fwdBrass)
		fwdStar(m, v3(0, 0.15, 1.0*hk), v3(0, 1, 0), 0.13, fwdBrass)
		for i := 0; i < 4; i++ {
			a := math.Pi/4 + float64(i)*math.Pi/2
			fwdSpike(m, v3(math.Cos(a)*g*0.5, math.Sin(a)*g*0.5, 0.16), v3(math.Cos(a)*g*0.55, math.Sin(a)*g*0.55, 0.6), 0.04, fwdCHIron.Scale(1.3))
		}
	case BShieldGen:
		b.box(-g*0.7, -g*0.7, 0.04, g*0.7, g*0.7, 0.14, b.stone.Scale(0.85), MatCut)
		for i := 0; i < 4; i++ {
			a := math.Pi/4 + float64(i)*math.Pi/2
			x, y := math.Cos(a)*g*0.55, math.Sin(a)*g*0.55
			m.SetMat(MatMetal)
			m.Lathe(x, y, 0.14, 0.8*hk, [][2]float64{{0, 0.06}, {1, 0.03}}, 6, fwdCHIron, true)
			fwdSpike(m, v3(x, y, 0.14+0.8*hk), v3(x, y, 0.3+0.8*hk), 0.03, fwdBrass)
			m.SetMat(MatFlat)
			m.Rod(v3(x, y, 0.9*hk), v3(0, 0, 0.75*hk), 0.008, 0.008, 3, c.Glow)
		}
		m.SetMat(MatFlat)
		m.Lathe(0, 0, 0.55*hk, 0.4, [][2]float64{{0, 0}, {0.3, 0.17}, {0.5, 0.2}, {0.7, 0.17}, {1, 0}}, 8, c.Glow.Scale(0.75), false)
		m.GlowDot(c.Glow, v3(0, 0, 0.75*hk), 0.14)
		fwdStar(m, v3(g*0.71, 0, 0.09), v3(1, 0, 0), 0.06, fwdBrass)
	default:
		return false
	}
	b.ageDecor(k)
	b.ageGrow(k)
	return true
}

func (k *fwdBK) chBlock(x0, y0, x1, y1, z0, z1 float64) {
	m := k.m
	k.walls(x0, y0, x1, y1, z0, z1)
	h := z1 - z0
	m.SetMat(MatMetal)
	for _, u := range []float64{0.18, 0.78} {
		z := z0 + h*u
		m.BevelBox(WorldFrame().At((x0+x1)/2, (y0+y1)/2, z), (x1-x0)/2+0.012, (y1-y0)/2+0.012, 0.035, 0.008, fwdCHIron, fwdCHIron.Scale(1.25))
		for i := 0; i < 6; i++ {
			t := (float64(i) + 0.5) / 6
			m.Stud(v3(x1+0.014, y0+(y1-y0)*t, z), v3(1, 0, 0), 0.01, 0.008, fwdBrass)
			m.Stud(v3(x0+(x1-x0)*t, y1+0.014, z), v3(0, 1, 0), 0.01, 0.008, fwdBrass)
		}
	}
	for _, c := range [][2]float64{{x1, y1}, {x1, y0}, {x0, y1}} {
		d := v3(math.Copysign(1, c[0]-(x0+x1)/2), math.Copysign(1, c[1]-(y0+y1)/2), 0).Norm()
		base := v3(c[0], c[1], z0)
		m.SetMat(MatMetal)
		m.Extrude(Frame{base, d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}, [][2]float64{{-0.02, 0}, {0.14, 0}, {0.08, h * 0.35}, {0.02, h * 0.8}, {-0.02, h * 0.8}}, -0.035, 0.035, 0.008, fwdCHIronD, fwdCHIron)
		fwdSpike(m, base.Add(d.Mul(0.06)).Add(v3(0, 0, h*0.55)), base.Add(d.Mul(0.22)).Add(v3(0, 0, h*0.7)), 0.025, fwdCHIron.Scale(1.4))
	}
	k.star(0, x1, (y0+y1)/2, z0+h*0.6, math.Min(0.16, h*0.2), fwdBrass)
	k.chGrow(x0, y0, x1, y1, z0, z1)
}

func fwdSecKeel(w, d, keel float64) [][2]float64 {
	a, b := w/2, d/2
	return [][2]float64{{0, b + keel}, {a * 0.62, b * 0.8}, {a, b * 0.1}, {a * 0.92, -b * 0.6}, {a * 0.45, -b}, {-a * 0.45, -b}, {-a * 0.92, -b * 0.6}, {-a, b * 0.1}, {-a * 0.62, b * 0.8}}
}

func fwdSecN(rx, rz float64, n int) [][2]float64 {
	out := make([][2]float64, n)
	for i := 0; i < n; i++ {
		a := math.Pi/2 + float64(i)/float64(n)*2*math.Pi
		out[i] = [2]float64{math.Cos(a) * rx, math.Sin(a) * rz}
	}
	return out
}

func fwdSpike(m *Mesh, a, b V3, w float64, col RGB) {
	f := FrameAlong(a, b, v3(0, 0.3, 1))
	p := []V3{f.P(0, w, 0), f.P(0, 0, w), f.P(0, -w, 0), f.P(0, 0, -w)}
	for i := range p {
		m.Face(col.Scale(0.9+0.08*float64(i%2)), p[i], p[(i+1)%4], b)
	}
}

func fwdSkull(m *Mesh, hc V3, s float64, bone, glow RGB) {
	f := FrameAlong(hc.Add(v3(0, 0, -0.1*s)), hc.Add(v3(0, 0, 0.1*s)), v3(1, 0, 0))
	var xs []float64
	var secs [][][2]float64
	for _, l := range fwdSkullLv {
		xs = append(xs, (l[0]+0.1)*s)
		secs = append(secs, rayHeadSec(l[1]*s, l[2]*s, l[3]*s))
	}
	m.SetMat(MatPaint)
	m.LoftF(f, xs, secs, bone, true)
	P := func(dx, dy, dz float64) V3 {
		return hc.Add(v3(dx*s, dy*s, dz*s))
	}
	m.SetMat(MatFlat)
	for _, d := range []float64{-1, 1} {
		m.Face(fwdVoid, P(0.0635, d*0.008, 0.026), P(0.056, d*0.04, 0.03), P(0.052, d*0.042, 0.0), P(0.0625, d*0.012, -0.006))
		if glow != (RGB{}) {
			m.GlowDot(glow, P(0.064, d*0.025, 0.012), 0.011*s)
		}
	}
	m.Face(fwdVoid, P(0.0645, 0, -0.008), P(0.0635, 0.01, -0.03), P(0.0635, -0.01, -0.03))
	m.Face(bone.Scale(1.12), P(0.061, -0.03, -0.04), P(0.061, 0.03, -0.04), P(0.06, 0.028, -0.056), P(0.06, -0.028, -0.056))
	m.Groove(P(0.0615, -0.03, -0.057), P(0.0615, 0.03, -0.057), v3(1, 0, 0), 0.006*s, fwdVoid)
	m.SetMat(MatPaint)
	m.BevelBox(WorldFrame().At(hc.X+0.03*s, hc.Y, hc.Z-0.078*s), 0.03*s, 0.034*s, 0.014*s, 0.006*s, bone.Scale(0.9), bone)
}

func fwdHelm(m *Mesh, hc V3, s float64, col, trim, slit RGB) {
	f := FrameAlong(hc.Add(v3(0, 0, -0.11*s)), hc.Add(v3(0, 0, 0.11*s)), v3(1, 0, 0))
	m.SetMat(MatPaint)
	m.LoftF(f, []float64{0, 0.035 * s, 0.085 * s, 0.14 * s, 0.185 * s, 0.215 * s}, [][][2]float64{fwdSecKeel(0.105*s, 0.12*s, 0.022*s), fwdSecKeel(0.13*s, 0.15*s, 0.03*s), fwdSecKeel(0.142*s, 0.168*s, 0.024*s), fwdSecKeel(0.14*s, 0.166*s, 0.012*s), fwdSecKeel(0.108*s, 0.13*s, 0.006*s), fwdSecKeel(0.04*s, 0.05*s, 0.002*s)}, col, true)
	m.SetMat(MatFlat)
	ith := fwdVoid
	for _, d := range []float64{-1, 1} {
		a, b := hc.Add(v3(0.0975*s, d*0.008*s, 0.012*s)), hc.Add(v3(0.074*s, d*0.052*s, 0.02*s))
		m.Face(ith, a.Add(v3(0, 0, 0.011*s)), b.Add(v3(0, 0, 0.012*s)), b.Add(v3(0, 0, -0.008*s)), a.Add(v3(0, 0, -0.011*s)))
		if slit != (RGB{}) {
			m.GlowDot(slit, lerp3(a, b, 0.5).Add(v3(0.004*s, 0, 0)), 0.01*s)
		}
	}
	m.SetMat(MatPaint)
	m.LoftF(f, []float64{0.135 * s, 0.15 * s}, [][][2]float64{fwdSecKeel(0.15*s, 0.176*s, 0.014*s), fwdSecKeel(0.146*s, 0.172*s, 0.012*s)}, trim, false)
	for _, d := range []float64{-1, 1} {
		for i := 0; i < 3; i++ {
			p := hc.Add(v3(0.07*s, d*0.045*s, (-0.03-0.018*float64(i))*s))
			m.Groove(p, p.Add(v3(-0.02*s, d*0.014*s, 0)), v3(0.7, d*0.7, 0), 0.006*s, fwdVoid)
		}
	}
}

func fwdGoatHorns(m *Mesh, l, r V3, s float64, kind int, col RGB, size float64) {
	for i, p := range []V3{l, r} {
		d := 1.0
		if i == 1 {
			d = -1
		}
		q := func(x, y, z float64) V3 {
			return p.Add(v3(x*s*size, d*y*s*size, z*s*size))
		}
		switch kind {
		case 0:
			fwdHorn(m, []V3{p, q(-0.02, 0.02, 0.06), q(-0.05, 0.03, 0.1)}, 0.02*s, col)
		case 1:
			fwdHorn(m, []V3{p, q(-0.05, 0.04, 0.07), q(-0.12, 0.07, 0.13), q(-0.15, 0.09, 0.22), q(-0.1, 0.1, 0.3)}, 0.03*s, col)
		case 2:
			fwdHorn(m, []V3{p, q(-0.06, 0.05, 0.05), q(-0.13, 0.09, 0.02), q(-0.15, 0.11, -0.07), q(-0.08, 0.13, -0.12), q(0.0, 0.14, -0.08), q(0.03, 0.16, -0.01)}, 0.036*s, col)
		case 3:
			fwdHorn(m, []V3{p, q(0, 0.09, 0.03), q(0.03, 0.18, 0.06), q(0.1, 0.24, 0.13), q(0.17, 0.25, 0.22)}, 0.04*s, col)
		default:
			fwdHorn(m, []V3{p, q(-0.03, 0.05, 0.1), q(-0.07, 0.09, 0.22), q(-0.06, 0.12, 0.36), q(0.0, 0.13, 0.48)}, 0.034*s, col)
		}
	}
}

func fwdBldFn(key string) func(*Mesh, BKind, *SFBCtx) bool {
	switch key {
	case "fhb_sect":
		return fwdUDBld
	case "fhb_cults":
		return fwdCHBld
	case "fhb_horned":
		return fwdBMBld
	}
	return nil
}

func fwdBuilding(m *Mesh, k BKind, c *SFBCtx) bool {
	if fn := fwdBldFn(c.F.Key); fn != nil {
		t := NewMesh()
		if fn(t, k, c) {
			m.Append(t)
			m.ZBuf = true
			return true
		}
	}
	return fhbdBuilding(m, k, c)
}

func fwdUDBld(m *Mesh, k BKind, c *SFBCtx) bool {
	m.ZBuf = true
	b := fwdBNew(m, c)
	defer b.done()
	defer b.pwDarkSmall(k)
	defer b.pw3Finish(k)
	g := b.s / 2
	ag := b.age
	hk := 1 + 0.1*ag
	glow := c.Glow
	b.ground(hexc(0x3a3a34), MatGround)
	sand := func() {
		b.stone, b.roof, b.stoneMat, b.roofMat, b.trim = fwdUDSand, fwdUDSandD, MatCut, MatCut, fwdGold
	}
	ship := func() {
		b.stone, b.roof, b.stoneMat, b.roofMat = hexc(0x5a4a3a), hexc(0x3a3430), MatPlank, MatPlank
	}
	graves := func(pts ...[2]float64) {
		for i, p := range pts {
			b.grave(p[0], p[1], 0.06, 1.2, i%3)
		}
	}
	switch k {
	case BTownCenter:
		b.gable(-g*0.55, -g*0.62, g*0.6, g*0.3, 0.06, 0.95*hk, 0.75, 0.06, 0)
		b.gable(-g*0.2, g*0.3, g*0.35, g*0.74, 0.06, 0.7*hk, 0.5, 0.05, 1)
		b.tower(-g*0.55, -g*0.2, 0.06, g*0.27, 1.9*hk, 8)
		b.spire(-g*0.55, -g*0.2, 0.06+1.9*hk, g*0.27, 1.25+0.12*ag, 8)
		for _, p := range [][2]float64{{g * 0.62, -g * 0.62}, {g * 0.62, g * 0.3}} {
			b.tower(p[0], p[1], 0.06, g*0.15, 1.3*hk, 6)
			b.spire(p[0], p[1], 0.06+1.3*hk, g*0.15, 0.7, 6)
		}
		for i := -1; i <= 1; i++ {
			b.win(0, g*0.6, -g*0.16+float64(i)*g*0.26, 0.38, 0.86*hk, 0.12, glow)
			b.buttress(g*0.6, -g*0.03+float64(i)*g*0.26-g*0.13, 1, 0, 0.06, 0.8, 0.035)
		}
		b.door(1, g*0.74, g*0.08, 0.3, 0.5, 0, hexc(0x3a2a22))
		b.win(1, g*0.74, g*0.08, 0.68*hk, 0.98*hk, 0.14, glow)
		b.win(1, -g*0.2+0.001, -g*0.4, 0.4, 0.8, 0.1, glow)
		b.win(0, -g*0.55+g*0.26, -g*0.2, 1.3*hk, 1.7*hk, 0.1, glow)
		b.banner(0, g*0.62+g*0.14, -g*0.62, 0.55, 1.05, 0.14)
		b.flag(g*0.62, g*0.3, 0.06+2.0*hk, 0.5)
		graves([2]float64{g * 0.82, g * 0.55}, [2]float64{g * 0.82, g * 0.8}, [2]float64{g * 0.55, g * 0.86}, [2]float64{-g * 0.6, g * 0.6})
		b.roseWin(0, g*0.6+0.02, -g*0.16, 0.95*hk+0.28, 0.17)
		if ag >= 1 {
			b.stonewing(g*0.62+g*0.12, -g*0.62, 0.06+1.3*hk-0.02, 0.8, 0)
		}
		if ag >= 2 {
			b.deadTree(-g*0.7, g*0.78, 0.06, 0.7, hexc(0x2e2a28))
			b.fence(v3(g*0.9, -g*0.3, 0.06), v3(g*0.9, g*0.95, 0.06), 9, 0.2, fwdIron.Scale(0.6))
		}
		if ag >= 3 {
			for i := 0; i < 3; i++ {
				x := -g*0.3 + float64(i)*g*0.3
				b.flyingButtress(v3(x, -g*0.9, 0.06), v3(x, -g*0.62, 0.9*hk), 0.04)
			}
		}
	case BHouse:
		b.gable(-g*0.5, -g*0.55, g*0.45, g*0.4, 0.06, 0.42*hk, 0.3, 0.05, 0)
		b.door(0, g*0.45, -g*0.08, 0.2, 0.34, 1, fwdVoid)
		m.SetMat(MatFlat)
		m.GlowDot(glow, v3(g*0.47, -g*0.08, 0.26), 0.035)
		for _, d := range []float64{-1, 1} {
			b.box(g*0.45, -g*0.08+d*0.19-0.03, 0.06, g*0.45+0.06, -g*0.08+d*0.19+0.03, 0.44*hk, b.stone.Scale(1.15), MatCut)
		}
		b.win(1, g*0.4, -g*0.05, 0.2, 0.38, 0.07, glow)
		graves([2]float64{g * 0.75, g * 0.6}, [2]float64{-g * 0.3, g * 0.72}, [2]float64{g * 0.25, g * 0.75})
		m.SetMat(MatFlat)
		m.Face(c.PC, v3(g*0.47, -g*0.3, 0.6*hk), v3(g*0.47, g*0.14, 0.6*hk), v3(g*0.47, -g*0.08, 0.76*hk))
	case BMill:
		b.gable(-g*0.6, -g*0.5, g*0.3, g*0.35, 0.06, 0.5*hk, 0.45, 0.06, 0)
		b.door(0, g*0.3, -g*0.08, 0.26, 0.38, 0, hexc(0x3a2a22))
		b.tower(g*0.55, g*0.55, 0.06, g*0.24, 0.75*hk, 8)
		b.spire(g*0.55, g*0.55, 0.06+0.75*hk, g*0.25, 0.4, 8)
		b.win(1, g*0.35, -g*0.2, 0.25, 0.45, 0.07, glow)
		for i := 0; i < 3; i++ {
			b.barrel(g*0.62, -g*0.6+float64(i)*0.2, 0.06, 0.13)
		}
		b.flag(-g*0.6, -g*0.5, 0.06+0.5*hk, 0.6)
	case BLumber:
		b.box(-g*0.7, -g*0.6, 0.06, -g*0.1, g*0.1, 0.4*hk, b.stone, b.stoneMat)
		m.SetMat(b.roofMat)
		m.GableX(-g*0.75, -g*0.65, g*0.35, g*0.15, 0.4*hk+0.02, 0.32, 0.05, b.roof, b.stone)
		for _, p := range [][2]float64{{g * 0.3, -g * 0.6}, {g * 0.3, g * 0.1}} {
			b.beam(v3(p[0], p[1], 0.06), v3(p[0], p[1], 0.42*hk), 0.03, fwdWoodD)
		}
		for i := 0; i < 5; i++ {
			z := 0.11 + 0.1*float64(i/3)
			y := g*0.45 + 0.11*float64(i%3) + 0.05*float64(i/3)
			b.log(v3(-g*0.7, y, z), v3(g*0.5, y, z), 0.055, fwdWood)
		}
		b.deadTree(g*0.65, -g*0.3, 0.06, 0.75, hexc(0x2e2a28))
		b.flag(-g*0.7, g*0.1, 0.06+0.4*hk, 0.5)
		b.courses(-g*0.7, -g*0.6, -g*0.1, g*0.1, 0.06, 0.4*hk)
		b.win(1, g*0.1, -g*0.55, 0.16, 0.32, 0.06, glow)
		b.door(0, -g*0.1, -g*0.25, 0.18, 0.3, 0, hexc(0x3a2a22))
		for _, dx := range []float64{-0.12, 0.12} {
			x := g*0.05 + dx
			b.beam(v3(x, -g*0.28-0.08, 0.06), v3(x, -g*0.28+0.08, 0.26), 0.012, fwdWoodD)
			b.beam(v3(x, -g*0.28+0.08, 0.06), v3(x, -g*0.28-0.08, 0.26), 0.012, fwdWoodD)
		}
		b.log(v3(g*0.05-0.3, -g*0.28, 0.25), v3(g*0.05+0.28, -g*0.28, 0.25), 0.05, fwdWood.Scale(1.1))
		m.SetMat(MatMetal)
		m.BevelBox(WorldFrame().At(g*0.05+0.04, -g*0.28, 0.31), 0.004, 0.16, 0.025, 0.002, fwdSteel.Scale(0.8), fwdSteel)
		for i := 0; i < 4; i++ {
			b.box(g*0.25, -g*0.75+float64(i%2)*0.02, 0.06+0.025*float64(i), g*0.75, -g*0.55+float64(i%2)*0.02, 0.08+0.025*float64(i), fwdWood.Scale(1.05+0.06*float64(i%2)), MatPlank)
		}
		b.lamp(g*0.35, g*0.25, 0.42, glow)
	case BMining:
		m.SetMat(MatRock)
		for i, p := range [][3]float64{{-0.3, -0.3, 0.75}, {0.1, -0.45, 0.55}, {-0.45, 0.2, 0.5}} {
			b.monolith(g*p[0], g*p[1], 0.04, p[2]*hk, g*(0.5-0.08*float64(i)), hexc(0x55545a), v3(0, 0, 0), RGB{})
		}
		for _, d := range []float64{-1, 1} {
			b.beam(v3(g*0.25, g*0.05+d*0.17, 0.06), v3(g*0.25, g*0.05+d*0.17, 0.46), 0.03, fwdWoodD)
		}
		b.beam(v3(g*0.25, g*0.05-0.22, 0.47), v3(g*0.25, g*0.05+0.22, 0.47), 0.035, fwdWoodD)
		m.SetMat(MatFlat)
		m.Face(fwdVoid, v3(g*0.24, g*0.05-0.14, 0.06), v3(g*0.24, g*0.05+0.14, 0.06), v3(g*0.24, g*0.05+0.14, 0.43), v3(g*0.24, g*0.05-0.14, 0.43))
		m.GlowDot(glow, v3(g*0.27, g*0.05+0.2, 0.36), 0.03)
		b.crate(g*0.6, g*0.55, 0.06, 0.18)
		b.skulls(g*0.55, -g*0.5, 0.06, 5, 1)
		b.flag(g*0.25, g*0.05-0.2, 0.5, 0.45)
		m.SetMat(MatMetal)
		for _, d := range []float64{-0.07, 0.07} {
			m.Rod(v3(g*0.24, g*0.05+d, 0.07), v3(g*0.9, g*0.05+d, 0.07), 0.008, 0.008, 4, fwdIron)
		}
		for i := 0; i < 6; i++ {
			x := g*0.3 + float64(i)*g*0.11
			b.box(x-0.02, g*0.05-0.11, 0.06, x+0.02, g*0.05+0.11, 0.072, fwdWoodD, MatPlank)
		}
		cx := g * 0.62
		b.box(cx-0.1, g*0.05-0.08, 0.1, cx+0.1, g*0.05+0.08, 0.2, fwdIron.Scale(0.8), MatMetal)
		for _, dx := range []float64{-0.06, 0.06} {
			for _, dy := range []float64{-0.08, 0.08} {
				m.SetMat(MatMetal)
				m.Torus(v3(cx+dx, g*0.05+dy, 0.1), v3(0, 1, 0), 0.03, 0.008, 6, 3, fwdIron)
			}
		}
		m.SetMat(MatRock)
		for i := 0; i < 5; i++ {
			m.BevelBox(WorldFrame().At(cx+0.03*float64(i%3-1), g*0.05+0.025*float64(i%2), 0.22+0.02*float64(i/3)).Yaw(float64(i)), 0.03, 0.025, 0.02, 0.008, hexc(0x6a686e), hexc(0x7a787e))
		}
		for _, d := range []float64{-1, 1} {
			b.beam(v3(g*0.34, g*0.05+d*0.17, 0.06), v3(g*0.34, g*0.05+d*0.17, 0.42), 0.025, fwdWoodD)
		}
		b.beam(v3(g*0.34, g*0.05-0.21, 0.43), v3(g*0.34, g*0.05+0.21, 0.43), 0.03, fwdWoodD)
		b.lamp(g*0.4, g*0.4, 0.45, glow)
	case BFarm:
		m.SetMat(MatGround)
		for i := -3; i <= 3; i++ {
			m.BevelBox(WorldFrame().At(float64(i)*g*0.26, 0, 0.075), g*0.09, g*0.88, 0.02, 0.012, hexc(0x3c342a), hexc(0x4a4032))
			for j := -3; j <= 3; j++ {
				x, y := float64(i)*g*0.26, float64(j)*g*0.25+0.04*float64(i%2)
				m.SetMat(MatFlat)
				m.Rod(v3(x, y, 0.09), v3(x, y, 0.15), 0.012, 0.01, 4, hexc(0xb8b09a))
				m.Lathe(x, y, 0.14, 0.05, [][2]float64{{0, 0.05}, {0.5, 0.04}, {1, 0}}, 6, hexc(0x6a4a7a).Mix(glow, 0.3), false)
				m.SetMat(MatGround)
			}
		}
		if ag >= 3 {
			b.beam(v3(g*0.5, g*0.5, 0.06), v3(g*0.5, g*0.5, 0.6), 0.02, fwdWoodD)
			b.beam(v3(g*0.5, g*0.5-0.2, 0.46), v3(g*0.5, g*0.5+0.2, 0.46), 0.016, fwdWoodD)
			fwdSkull(m, v3(g*0.5, g*0.5, 0.66), 0.9, fwdBone, glow)
			m.SetMat(MatCloth)
			m.Face(c.PC, v3(g*0.5+0.01, g*0.5-0.16, 0.45), v3(g*0.5+0.01, g*0.5+0.16, 0.45), v3(g*0.5+0.01, g*0.5+0.08, 0.2), v3(g*0.5+0.01, g*0.5-0.1, 0.24))
		}
		pw3Farm(m, pw3StyFor(c.F.Key, c.PC, glow), b.s, int(ag), true, false, 0.06)
	case BNursery:
		b.gable(-g*0.75, -g*0.75, -g*0.1, -g*0.05, 0.06, 0.36*hk, 0.3, 0.05, 0)
		b.door(0, -g*0.1, -g*0.4, 0.22, 0.3, 0, hexc(0x3a2a22))
		for _, e := range [][4]float64{{0.85, -0.85, 0.85, 0.85}, {0.85, 0.85, -0.85, 0.85}, {-0.85, 0.85, -0.85, 0}} {
			b.stakes(v3(g*e[0], g*e[1], 0.06), v3(g*e[2], g*e[3], 0.06), 9, 0.3, 0.022, fwdBone, 0.1)
		}
		b.skulls(g*0.4, g*0.4, 0.06, 4, 1)
		b.flag(-g*0.75, -g*0.05, 0.06+0.36*hk, 0.5)
	case BDock:
		ship()
		b.box(-g*0.9, -g*0.25, 0.02, g*0.9, g*0.25, 0.1, hexc(0x5a4a3a), MatPlank)
		b.box(-g*0.2, -g*0.9, 0.02, g*0.2, g*0.9, 0.1, hexc(0x54463a), MatPlank)
		for _, sh := range []*pw3Shell{b.pw3Box(-g*0.9, -g*0.25, g*0.9, g*0.25, 0.02, 0.1, true), b.pw3Box(-g*0.2, -g*0.9, g*0.2, g*0.9, 0.02, 0.1, true)} {
			if sh != nil {
				sh.Sty, sh.Col = pw3Sk+1, hexc(0x5a4a3a)
			}
		}
		for _, p := range [][2]float64{{-0.85, -0.25}, {-0.85, 0.25}, {0.85, -0.25}, {0.85, 0.25}, {-0.2, 0.85}, {0.2, 0.85}, {-0.2, -0.85}, {0.2, -0.85}} {
			b.log(v3(g*p[0], g*p[1], -0.1), v3(g*p[0], g*p[1], 0.3), 0.045, fwdWoodD)
		}
		m.SetMat(MatPlank)
		hf := Frame{v3(-g*0.25, -g*0.1, 0.1), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		m.LoftF(hf, []float64{-g * 0.5, -g * 0.3, g * 0.2, g * 0.45}, [][][2]float64{fwdSecKeel(0.1, 0.1, 0.02), fwdSecKeel(0.5, 0.75, 0.06), fwdSecKeel(0.55, 0.85, 0.06), fwdSecKeel(0.4, 0.7, 0.05)}, hexc(0x4a3e34), true)
		if sh := b.pw3Box(-g*0.25-0.25, -g*0.1-g*0.3, -g*0.25+0.25, -g*0.1+g*0.2, 0.1, 0.4, false); sh != nil {
			sh.Sty, sh.Col, sh.NoWin = pw3Sk+1, hexc(0x4a3e34), true
		}
		b.door(0, -g*0.25+0.275, -g*0.1, 0.2, 0.34, 1, fwdVoid)
		b.beam(v3(g*0.55, g*0.1, 0.1), v3(g*0.55, g*0.1, 1.2*hk), 0.03, fwdWoodD)
		b.beam(v3(g*0.55, g*0.1-0.4, 1.0*hk), v3(g*0.55, g*0.1+0.4, 1.0*hk), 0.02, fwdWoodD)
		m.SetMat(MatCloth)
		m.Face(c.PC.Mix(hexc(0x2a3038), 0.35), v3(g*0.55, g*0.1-0.38, 0.98*hk), v3(g*0.55, g*0.1+0.38, 0.98*hk), v3(g*0.56, g*0.1+0.3, 0.5), v3(g*0.57, g*0.1, 0.42), v3(g*0.56, g*0.1-0.32, 0.55))
		m.GlowDot(glow, v3(g*0.55, g*0.1, 1.25*hk), 0.05)
		b.barrel(g*0.6, -g*0.12, 0.1, 0.12)
		b.crate(g*0.1, g*0.6, 0.1, 0.16)
	case BBarracks:
		b.gable(-g*0.75, -g*0.7, -g*0.05, g*0.1, 0.06, 0.55*hk, 0.42, 0.05, 1)
		b.door(1, g*0.1, -g*0.4, 0.24, 0.4, 0, hexc(0x3a2a22))
		b.win(0, -g*0.05, -g*0.3, 0.25, 0.5, 0.08, glow)
		b.box(-g*0.9, g*0.82, 0.06, g*0.9, g*0.9, 0.26, b.stone.Scale(0.9), MatStone)
		b.box(g*0.82, -g*0.9, 0.06, g*0.9, g*0.3, 0.26, b.stone.Scale(0.9), MatStone)
		b.fence(v3(g*0.86, g*0.3, 0.06), v3(g*0.86, g*0.82, 0.06), 6, 0.3, fwdIron.Scale(0.6))
		for i := 0; i < 3; i++ {
			for j := 0; j < 2; j++ {
				x, y := g*0.2+float64(i)*g*0.22, g*0.3+float64(j)*g*0.3
				b.grave(x, y, 0.06, 1.1, (i+j)%2)
				m.SetMat(MatGround)
				m.BevelBox(WorldFrame().At(x+0.1, y, 0.07), 0.08, 0.05, 0.015, 0.008, hexc(0x2e2a24), hexc(0x38322a))
			}
		}
		b.grave(g*0.45, -g*0.45, 0.06, 1.3, 2)
		b.flag(-g*0.4, -g*0.7, 0.06+0.95*hk, 0.5)
		if ag >= 2 {
			b.brazier(g*0.72, g*0.56, 0.06, 1.2, glow)
		}
	case BArchery:
		ship()
		b.box(-g*0.8, -g*0.6, 0.06, g*0.2, g*0.3, 0.3, hexc(0x54463a), MatPlank)
		b.box(-g*0.8, -g*0.6, 0.3, -g*0.3, g*0.3, 0.55*hk, hexc(0x4c4036), MatPlank)
		for _, sh := range []*pw3Shell{b.pw3Box(-g*0.8, -g*0.6, g*0.2, g*0.3, 0.06, 0.3, false), b.pw3Box(-g*0.8, -g*0.6, -g*0.3, g*0.3, 0.3, 0.55*hk, false)} {
			if sh != nil {
				sh.Sty, sh.Col = pw3Sk+1, hexc(0x54463a)
			}
		}
		b.door(0, -g*0.3, -g*0.15, 0.18, 0.22+0.3, 1, fwdVoid)
		for _, y := range []float64{-g * 0.6, g * 0.3} {
			b.stakes(v3(-g*0.3, y, 0.3), v3(g*0.2, y, 0.3), 5, 0.14, 0.014, fwdWoodD, 0)
		}
		b.beam(v3(-g*0.55, -g*0.15, 0.55*hk), v3(-g*0.55, -g*0.15, 1.45*hk), 0.028, fwdWoodD)
		b.beam(v3(-g*0.55, -g*0.55, 1.2*hk), v3(-g*0.55, g*0.25, 1.2*hk), 0.018, fwdWoodD)
		m.SetMat(MatCloth)
		m.Face(c.PC.Mix(hexc(0x2a3038), 0.3), v3(-g*0.54, -g*0.52, 1.18*hk), v3(-g*0.54, g*0.22, 1.18*hk), v3(-g*0.52, g*0.16, 0.72*hk), v3(-g*0.52, -g*0.44, 0.78*hk))
		for i := 0; i < 3; i++ {
			x, y := g*0.6, -g*0.55+float64(i)*g*0.5
			b.beam(v3(x, y, 0.06), v3(x, y, 0.34), 0.016, fwdWoodD)
			m.SetMat(MatFlat)
			f := Frame{v3(x-0.02, y, 0.36), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
			m.LoftF(f, []float64{0, 0.02}, [][][2]float64{fwdSecN(0.12, 0.12, 8), fwdSecN(0.12, 0.12, 8)}, hexc(0xc8b890), true)
			m.Face(c.PC, f.P(-0.002, 0.05, 0), f.P(-0.002, 0, 0.05), f.P(-0.002, -0.05, 0), f.P(-0.002, 0, -0.05))
		}
	case BStable:
		b.gable(-g*0.7, -g*0.75, g*0.1, g*0.75, 0.06, 0.5*hk, 0.42, 0.06, 1)
		for i := -1; i <= 1; i++ {
			b.door(0, g*0.1, float64(i)*g*0.48, 0.3, 0.4, 1, fwdVoid)
			m.SetMat(MatFlat)
			m.GlowDot(glow, v3(g*0.1+0.02, float64(i)*g*0.48+0.05, 0.3), 0.02)
			m.GlowDot(glow, v3(g*0.1+0.02, float64(i)*g*0.48-0.05, 0.3), 0.02)
		}
		b.fence(v3(g*0.8, -g*0.8, 0.06), v3(g*0.8, g*0.8, 0.06), 10, 0.22, fwdIron.Scale(0.6))
		b.tower(-g*0.7, g*0.75, 0.06, g*0.16, 0.95*hk, 6)
		b.spire(-g*0.7, g*0.75, 0.06+0.95*hk, g*0.16, 0.5, 6)
		b.win(1, g*0.75, -g*0.3, 0.3, 0.5*hk+0.2, 0.1, glow)
		b.flag(-g*0.3, -g*0.75, 0.06+0.9*hk, 0.5)
		b.skulls(g*0.5, g*0.6, 0.06, 4, 1)
	case BSiege:
		b.gable(-g*0.75, -g*0.7, g*0.0, g*0.5, 0.06, 0.6*hk, 0.45, 0.06, 1)
		b.door(0, 0, -g*0.1, 0.5, 0.5, 0, hexc(0x3a2a22))
		b.win(1, g*0.5, -g*0.4, 0.3, 0.6, 0.09, glow)
		for _, d := range []float64{-1, 1} {
			b.beam(v3(g*0.3, g*0.1+d*0.16, 0.06), v3(g*0.55, g*0.1+d*0.16, 0.62), 0.028, fwdWoodD)
			b.beam(v3(g*0.8, g*0.1+d*0.16, 0.06), v3(g*0.55, g*0.1+d*0.16, 0.62), 0.028, fwdWoodD)
		}
		b.beam(v3(g*0.55, g*0.1-0.2, 0.62), v3(g*0.55, g*0.1+0.2, 0.62), 0.02, fwdBone)
		b.beam(v3(g*0.3, g*0.1, 0.25), v3(g*0.72, g*0.1, 0.92), 0.025, fwdBone)
		fwdSkull(m, v3(g*0.74, g*0.1, 0.98), 1.2, fwdBone, glow)
		b.skulls(g*0.6, -g*0.6, 0.06, 7, 1.1)
		b.crate(g*0.4, g*0.7, 0.06, 0.2)
		b.flag(-g*0.38, -g*0.7, 0.06+1.0*hk, 0.5)
	case BAirbase:
		b.monolith(-g*0.3, -g*0.3, 0.04, 1.7*hk, g*0.42, hexc(0x4c4a52), v3(0.05, 0.04, 0), RGB{})
		b.monolith(g*0.25, -g*0.5, 0.04, 1.0*hk, g*0.3, hexc(0x55535a), v3(-0.1, 0.05, 0), RGB{})
		b.monolith(-g*0.55, g*0.3, 0.04, 1.15*hk, g*0.3, hexc(0x504e56), v3(0.08, -0.1, 0), RGB{})
		if b.rec {
			pw3RockLedges(m, -g*0.3, -g*0.3, 0.04, 1.7*hk, g*0.42, v3(0.05, 0.04, 0), hexc(0x4c4a52), 1)
			pw3RockLedges(m, g*0.25, -g*0.5, 0.04, 1.0*hk, g*0.3, v3(-0.1, 0.05, 0), hexc(0x55535a), 2)
			pw3RockLedges(m, -g*0.55, g*0.3, 0.04, 1.15*hk, g*0.3, v3(0.08, -0.1, 0), hexc(0x504e56), 3)
		}
		b.tower(g*0.35, g*0.35, 0.06, g*0.2, 0.9*hk, 8)
		b.crown(g*0.35, g*0.35, 0.06+0.9*hk, g*0.2, 8)
		b.win(0, g*0.35+g*0.19, g*0.35, 0.4, 0.7, 0.08, glow)
		for i := 0; i < 3; i++ {
			z := 0.9 + 0.3*float64(i)
			a := v3(-g*0.3+0.1, -g*0.3+0.1, z)
			e := a.Add(v3(0.45-0.08*float64(i), 0.3*float64(i%2)+0.1, 0.05))
			b.beam(a, e, 0.02, fwdWoodD)
			m.Rod(e, e.Add(v3(0, 0, -0.22)), 0.006, 0.006, 3, fwdIron)
			m.SetMat(MatPaint)
			fwdBoneSeg(m, e.Add(v3(0, 0, -0.22)), e.Add(v3(0.02, 0, -0.36)), 0.014, fwdBone)
		}
		b.skulls(g*0.1, g*0.75, 0.06, 8, 1.2)
		b.flag(g*0.35, g*0.35, 0.06+0.95*hk, 0.6)
	case BBlacksmith:
		b.gable(-g*0.7, -g*0.6, g*0.15, g*0.5, 0.06, 0.5*hk, 0.4, 0.06, 0)
		b.door(0, g*0.15, -g*0.05, 0.26, 0.38, 0, hexc(0x3a2a22))
		b.box(-g*0.5, g*0.5, 0.06, -g*0.05, g*0.82, 0.38, b.stone.Scale(0.9), MatStone)
		m.SetMat(MatFlat)
		m.Glow(glow, v3(-g*0.45, g*0.825, 0.12), v3(-g*0.1, g*0.825, 0.12), v3(-g*0.1, g*0.825, 0.3), v3(-g*0.275, g*0.825, 0.36), v3(-g*0.45, g*0.825, 0.3))
		b.box(-g*0.38, g*0.56, 0.38, -g*0.17, g*0.76, 1.25*hk, b.stone.Scale(0.85), MatStone)
		m.GlowDot(glow, v3(-g*0.275, g*0.66, 1.3*hk), 0.07)
		m.SetMat(MatMetal)
		m.BevelBox(WorldFrame().At(g*0.5, g*0.45, 0.2), 0.11, 0.05, 0.035, 0.012, fwdIron, fwdSteel)
		m.BevelBox(WorldFrame().At(g*0.5, g*0.45, 0.11), 0.05, 0.04, 0.06, 0.012, fwdIron.Scale(0.8), fwdIron)
		for i := 0; i < 4; i++ {
			x := g*0.25 + 0.09*float64(i)
			fwdSword(m, v3(x, -g*0.7, 0.1), v3(0, 0.15, 1), 1, 0.36, 0.022, i%2, fwdSteel, fwdBrass)
		}
		b.beam(v3(g*0.2, -g*0.72, 0.32), v3(g*0.62, -g*0.72, 0.32), 0.014, fwdWoodD)
		b.flag(-g*0.7, -g*0.6, 0.06+0.5*hk, 0.55)
	case BUniversity:
		b.gable(-g*0.7, -g*0.55, g*0.2, g*0.3, 0.06, 0.62*hk, 0.45, 0.05, 0)
		b.tower(g*0.35, g*0.4, 0.06, g*0.3, 1.25*hk, 8)
		m.SetMat(MatPaint)
		m.Lathe(g*0.35, g*0.4, 0.06+1.25*hk, 0.32, [][2]float64{{0, g * 0.32}, {0.45, g * 0.27}, {0.8, g * 0.15}, {1, 0}}, 8, hexc(0x3a6a5c), false)
		m.GlowDot(glow, v3(g*0.35, g*0.4, 0.06+1.25*hk+0.38), 0.06)
		for i := -1; i <= 1; i++ {
			b.win(0, g*0.2, -g*0.12+float64(i)*g*0.25, 0.22, 0.56*hk, 0.09, glow)
		}
		b.win(0, g*0.35+g*0.29, g*0.4, 0.6, 1.05*hk, 0.1, glow)
		b.door(1, g*0.4+g*0.29, g*0.35, 0.2, 0.36, 0, hexc(0x3a2a22))
		b.flag(-g*0.7, -g*0.55, 0.06+0.62*hk, 0.5)
		b.grave(g*0.8, -g*0.4, 0.06, 1.2, 2)
	case BMarket:
		b.gable(-g*0.75, -g*0.7, -g*0.1, g*0.0, 0.06, 0.5*hk, 0.4, 0.05, 0)
		b.door(0, -g*0.1, -g*0.35, 0.24, 0.36, 0, hexc(0x3a2a22))
		for i, p := range [][2]float64{{0.45, -0.45}, {0.45, 0.4}, {-0.4, 0.5}} {
			x, y := g*p[0], g*p[1]
			for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
				b.beam(v3(x+d[0]*0.26, y+d[1]*0.22, 0.06), v3(x+d[0]*0.26, y+d[1]*0.22, 0.5), 0.016, fwdWoodD)
			}
			m.SetMat(MatCloth)
			col := c.PC.Mix(hexc(0x3a2e42), 0.25+0.2*float64(i%2))
			m.GableY(x-0.28, y-0.24, x+0.28, y+0.24, 0.5, 0.16, 0.03, col, col.Scale(0.8))
			b.box(x-0.2, y-0.16, 0.06, x+0.2, y+0.16, 0.2, fwdWood, MatPlank)
			b.grave(x+0.05, y, 0.2, 0.8, 2)
		}
		b.crate(g*0.8, 0, 0.06, 0.18)
		b.barrel(g*0.1, g*0.8, 0.06, 0.12)
		b.flag(-g*0.75, 0, 0.06+0.5*hk, 0.55)
	case BMonastery:
		sand()
		b.box(-g*0.8, -g*0.8, 0.06, g*0.8, g*0.8, 0.16, fwdUDSandD, MatCut)
		b.box(-g*0.6, -g*0.6, 0.16, g*0.35, g*0.35, 0.75*hk, fwdUDSand, MatCut)
		if sh := b.pw3Box(-g*0.6, -g*0.6, g*0.35, g*0.35, 0.16, 0.75*hk, false); sh != nil {
			sh.NoWin = true
		}
		b.pw3Box(-g*0.8, -g*0.8, g*0.8, g*0.8, 0.06, 0.16, true)
		b.box(-g*0.66, -g*0.66, 0.75*hk, g*0.41, g*0.41, 0.84*hk, fwdUDSandD, MatCut)
		m.SetMat(MatPaint)
		m.BevelBox(WorldFrame().At(-g*0.125, -g*0.125, 0.86*hk), g*0.55, g*0.55, 0.02, 0.01, fwdUDTeal, fwdGold)
		for i := -1; i <= 1; i++ {
			for ax := 0; ax < 2; ax++ {
				p := fwdBPt(ax, g*0.5, -g*0.125+float64(i)*g*0.36, 0.16)
				m.SetMat(MatCut)
				m.Lathe(p.X, p.Y, 0.16, 0.6*hk, [][2]float64{{0, 0.06}, {0.08, 0.045}, {0.9, 0.04}, {1, 0.07}}, 8, fwdUDSand.Scale(1.08), true)
			}
		}
		b.door(0, g*0.35, -g*0.125, 0.24, 0.5, 1, fwdVoid)
		b.door(1, g*0.35, -g*0.125, 0.24, 0.5, 1, fwdVoid)
		b.obelisk(g*0.7, g*0.7, 0.16, 0.95*hk, 0.06, fwdUDSand, fwdGold)
		b.obelisk(g*0.7, -g*0.7, 0.16, 0.7*hk, 0.05, fwdUDSand, fwdGold)
		b.brazier(-g*0.125, -g*0.125, 0.88*hk, 1.6, glow)
		b.banner(0, g*0.35, g*0.2, 0.3, 0.68, 0.12)
		for i := 0; i < 3; i++ {
			e := 0.02 * float64(i+1)
			b.box(-g*0.66-e, -g*0.66-e, 0.84*hk+0.02*float64(i), g*0.41+e, g*0.41+e, 0.84*hk+0.02*float64(i+1), fwdUDSand.Scale(1.05-0.05*float64(i)), MatCut)
		}
		for i := -1; i <= 1; i++ {
			for ax := 0; ax < 2; ax++ {
				p := fwdBPt(ax, g*0.5, -g*0.125+float64(i)*g*0.36, 0.16)
				m.SetMat(MatPaint)
				m.Lathe(p.X, p.Y, 0.16+0.6*hk-0.1, 0.1, [][2]float64{{0, 0.04}, {0.6, 0.085}, {1, 0.07}}, 8, fwdUDTeal.Mix(fwdGold, 0.3), true)
				m.SetMat(MatFlat)
				m.Face(fwdUDTeal, fwdBPt(ax, g*0.5+0.045, -g*0.125+float64(i)*g*0.36-0.02, 0.3), fwdBPt(ax, g*0.5+0.045, -g*0.125+float64(i)*g*0.36+0.02, 0.3), fwdBPt(ax, g*0.5+0.045, -g*0.125+float64(i)*g*0.36+0.02, 0.55*hk), fwdBPt(ax, g*0.5+0.045, -g*0.125+float64(i)*g*0.36-0.02, 0.55*hk))
			}
		}
		for ax := 0; ax < 2; ax++ {
			for j := 0; j < 6; j++ {
				u := -g*0.55 + (float64(j)+0.5)*g*0.9/6
				col := ternRGB(j%2 == 0, fwdGold, fwdUDTeal)
				m.Face(col, fwdBPt(ax, g*0.352, u-0.03, 0.62*hk), fwdBPt(ax, g*0.352, u+0.03, 0.62*hk), fwdBPt(ax, g*0.352, u+0.03, 0.7*hk), fwdBPt(ax, g*0.352, u-0.03, 0.7*hk))
			}
		}
		if ag >= 2 {
			for _, d := range []float64{-1, 1} {
				y := -g*0.125 + d*g*0.32
				m.SetMat(MatCut)
				m.LoftF(WorldFrame().At(g*0.68, y, 0.16).Pitch(math.Pi/2), []float64{0, 0.7 * hk}, [][][2]float64{secOctC(0.16, 0.26, 0.01), secOctC(0.12, 0.2, 0.01)}, fwdUDSand.Scale(1.04), true)
				m.SetMat(MatFlat)
				m.Face(fwdUDTeal, v3(g*0.68+0.075, y-0.08, 0.5*hk), v3(g*0.68+0.075, y+0.08, 0.5*hk), v3(g*0.68+0.068, y+0.06, 0.62*hk), v3(g*0.68+0.068, y-0.06, 0.62*hk))
			}
		}
	case BCastle:
		b.walls(-g*0.72, -g*0.72, g*0.72, g*0.72, 0.06, 0.75*hk)
		b.crenelBox(-g*0.72, -g*0.72, g*0.72, g*0.72, 0.75*hk, 0.08)
		b.gable(-g*0.4, -g*0.4, g*0.25, g*0.25, 0.75*hk, 0.7*hk, 0.6, 0.05, 0)
		for i, p := range [][2]float64{{-0.72, -0.72}, {0.72, -0.72}, {0.72, 0.72}, {-0.72, 0.72}} {
			h := (1.25 + 0.35*float64((i+1)%2)) * hk
			b.tower(g*p[0], g*p[1], 0.06, g*0.2, h, 8)
			b.spire(g*p[0], g*p[1], 0.06+h, g*0.2, 0.8+0.1*ag, 8)
			b.win(0, g*p[0]+g*0.19, g*p[1], h*0.6, h*0.85, 0.08, glow)
		}
		b.tower(-g*0.4, -g*0.4, 0.75*hk, g*0.22, 1.5*hk, 8)
		b.spire(-g*0.4, -g*0.4, 2.25*hk, g*0.22, 1.2, 8)
		b.door(0, g*0.72, 0, 0.4, 0.55, 0, hexc(0x3a2a22))
		b.banner(0, g*0.72, -g*0.38, 0.25, 0.65, 0.14)
		b.banner(0, g*0.72, g*0.38, 0.25, 0.65, 0.14)
		for i := -1; i <= 1; i += 2 {
			b.win(1, g*0.72, float64(i)*g*0.3, 0.3, 0.6, 0.1, glow)
		}
		b.win(0, g*0.25, -g*0.08, 0.95*hk, 1.35*hk, 0.12, glow)
		b.flag(-g*0.4, -g*0.4, 2.25*hk+1.1, 0.5)
		b.roseWin(0, g*0.25+0.06, -g*0.08, 0.75*hk+0.7*hk*0.55+0.25, 0.13)
		for _, d := range []float64{-1, 1} {
			b.buttress(g*0.72, d*0.32, 1, 0, 0.06, 0.65*hk, 0.04)
		}
		if ag >= 2 {
			for _, p := range [][2]float64{{0.72, -0.72}, {0.72, 0.72}} {
				b.stonewing(g*p[0]+g*0.16, g*p[1], 0.75*hk, 0.9, 0)
			}
		}
	case BSpecA:
		sand()
		b.box(-g*0.9, -g*0.9, 0.04, g*0.9, g*0.9, 0.12, fwdUDSandD, MatCut)
		b.pyramid(-g*0.15, -g*0.15, 0.12, g*0.68, 1.35*hk, 6, fwdUDSand, MatCut)
		m.SetMat(MatPaint)
		m.Pyramid(-g*0.15-0.1, -g*0.15-0.1, -g*0.15+0.1, -g*0.15+0.1, 0.12+1.35*hk, 0.22, fwdGold)
		b.box(g*0.4, -g*0.15-0.25, 0.12, g*0.62, -g*0.15+0.25, 0.6, fwdUDSand.Scale(1.05), MatCut)
		b.pw3Box(g*0.4, -g*0.15-0.25, g*0.62, -g*0.15+0.25, 0.12, 0.6, false)
		b.door(0, g*0.62, -g*0.15, 0.24, 0.42, 1, fwdVoid)
		m.SetMat(MatFlat)
		m.Glow(glow, v3(g*0.632, -g*0.15-0.06, 0.2), v3(g*0.632, -g*0.15+0.06, 0.2), v3(g*0.632, -g*0.15+0.05, 0.44), v3(g*0.632, -g*0.15-0.05, 0.44))
		m.Face(fwdUDTeal, v3(g*0.626, -g*0.15-0.25, 0.52), v3(g*0.626, -g*0.15+0.25, 0.52), v3(g*0.626, -g*0.15+0.25, 0.58), v3(g*0.626, -g*0.15-0.25, 0.58))
		b.obelisk(g*0.78, g*0.3, 0.12, 0.9*hk, 0.055, fwdUDSand, fwdGold)
		b.obelisk(g*0.78, -g*0.6, 0.12, 0.9*hk, 0.055, fwdUDSand, fwdGold)
		b.banner(1, -g*0.15+g*0.68*0.55, -g*0.15, 0.4, 0.8, 0.14)
		b.flag(g*0.78, g*0.78, 0.12, 0.8)
	case BSpecB:
		ob := hexc(0xddd6c0)
		b.box(-g*0.8, -g*0.8, 0.04, g*0.8, g*0.8, 0.14, hexc(0x4a4458), MatCut)
		b.pw3Box(-g*0.8, -g*0.8, g*0.8, g*0.8, 0.04, 0.14, true)
		for i := -2; i <= 2; i++ {
			x := float64(i) * g * 0.3
			for _, d := range []float64{-1, 1} {
				pts := Spline([]V3{v3(x, d*g*0.7, 0.14), v3(x, d*g*0.72, 0.7*hk), v3(x, d*g*0.45, 1.2*hk), v3(x, d*g*0.06, 1.42*hk)}, 4)
				m.SetMat(MatPaint)
				m.SweepF(pts, v3(1, 0, 0), func(_ int, u float64) [][2]float64 {
					return secOctC(0.09*(1-u*0.5), 0.07*(1-u*0.4), 0.02)
				}, ob.Scale(0.95+0.04*float64(i%2)), true)
			}
		}
		b.beam(v3(-g*0.7, 0, 1.44*hk), v3(g*0.7, 0, 1.44*hk), 0.05, ob)
		for i := -2; i <= 2; i++ {
			fwdSpike(m, v3(float64(i)*g*0.3, 0, 1.47*hk), v3(float64(i)*g*0.3-0.04, 0, 1.75*hk), 0.04, ob)
		}
		m.SetMat(MatMetal)
		m.Lathe(0, 0, 0.14, 0.4, [][2]float64{{0, 0.18}, {0.3, 0.34}, {0.9, 0.36}, {1, 0.3}}, 8, fwdUDNad, true)
		m.SetMat(MatFlat)
		m.Lathe(0, 0, 0.5, 0.05, [][2]float64{{0, 0.29}, {1, 0.01}}, 8, glow, false)
		m.GlowDot(glow, v3(0, 0, 0.75), 0.12)
		m.GlowDot(glow, v3(0.05, 0.03, 1.0), 0.07)
		b.skulls(g*0.6, g*0.6, 0.14, 8, 1.2)
		b.banner(0, g*0.6+0.05, 0, 0.5, 1.0*hk, 0.16)
		b.beam(v3(g*0.6+0.04, -0.12, 1.02*hk), v3(g*0.6+0.04, 0.12, 1.02*hk), 0.02, ob)
		if b.rec {
			b.pw3BoneForge(g, hk)
		}
	case BTech:
		b.box(-g*0.7, -g*0.7, 0.04, g*0.7, g*0.7, 0.14, b.stone.Scale(0.8), MatCut)
		b.box(-g*0.4, -g*0.4, 0.14, g*0.4, g*0.4, 0.26, b.stone, MatCut)
		b.pw3Box(-g*0.7, -g*0.7, g*0.7, g*0.7, 0.04, 0.14, true)
		b.pw3Box(-g*0.4, -g*0.4, g*0.4, g*0.4, 0.14, 0.26, true)
		b.grave(0, 0, 0.26, 2.2, 2)
		m.SetMat(MatFlat)
		m.Lathe(0, 0, 0.5, 1.1*hk, [][2]float64{{0, 0.1}, {0.3, 0.14}, {1, 0}}, 6, glow.Scale(0.8), false)
		m.GlowDot(glow, v3(0, 0, 0.75), 0.16)
		for i := 0; i < 4; i++ {
			a := math.Pi/4 + float64(i)*math.Pi/2
			b.obelisk(math.Cos(a)*g*0.78, math.Sin(a)*g*0.78, 0.14, (0.75+0.1*float64(i%2))*hk, 0.05, b.stone.Scale(0.9), glow)
		}
		b.skulls(g*0.55, 0, 0.14, 5, 1)
		b.banner(0, g*0.4, 0, 0.0, 0.22, 0.16)
		b.flag(-g*0.6, g*0.6, 0.14, 0.7)
	case BWonder:
		blk := hexc(0x26242e)
		b.box(-g*0.95, -g*0.95, 0.03, g*0.95, g*0.95, 0.16, hexc(0x34323c), MatCut)
		h := 3.6 + 0.2*ag
		w := g * 0.72
		m.SetMat(MatCut)
		b.frustum4(0, 0, 0.16, w, w*0.2, h*0.82, blk)
		if sh := b.pw3Box(-w, -w, w, w, 0.16, 0.16+h*0.82, true); sh != nil {
			sh.Pyr = 0.2
		}
		m.SetMat(MatFlat)
		b.frustum4(0, 0, 0.16+h*0.82, w*0.2, 0, h*0.2, glow)
		m.GlowDot(glow, v3(0, 0, 0.2+h*1.03), 0.3)
		for i := 1; i <= 4; i++ {
			u := float64(i) * 0.17
			ww := w * (1 - u*0.8/0.82) * 1.004
			z := 0.16 + h*u
			m.Glow(glow.Scale(0.8), v3(ww, -ww, z), v3(ww, ww, z), v3(ww-0.02, ww-0.02, z+0.05), v3(ww-0.02, -ww+0.02, z+0.05))
			m.Glow(glow.Scale(0.8), v3(-ww, ww, z), v3(ww, ww, z), v3(ww-0.02, ww-0.02, z+0.05), v3(-ww+0.02, ww-0.02, z+0.05))
		}
		b.box(w*0.75, -0.5, 0.16, w+0.5, 0.5, 0.95, blk.Scale(1.2), MatCut)
		b.pw3Box(w*0.75, -0.5, w+0.5, 0.5, 0.16, 0.95, false)
		b.door(0, w+0.5, 0, 0.5, 0.65, 1, fwdVoid)
		m.SetMat(MatFlat)
		m.Glow(glow, v3(w+0.515, -0.1, 0.25), v3(w+0.515, 0.1, 0.25), v3(w+0.515, 0.08, 0.7), v3(w+0.515, -0.08, 0.7))
		for i := 0; i < 4; i++ {
			a := math.Pi/4 + float64(i)*math.Pi/2
			b.obelisk(math.Cos(a)*g*1.2, math.Sin(a)*g*1.2, 0.16, 1.5, 0.11, blk.Scale(1.3), glow)
		}
		for _, d := range []float64{-1, 1} {
			b.brazier(g*0.86, d*0.8, 0.16, 2.2, glow)
			b.banner(0, w+0.5, d*0.38, 0.35, 0.85, 0.16)
		}
		b.skulls(g*0.8, g*0.5, 0.16, 12, 1.6)
		for _, c := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}} {
			b.beam(v3(c[0]*w, c[1]*w, 0.16), v3(c[0]*w*0.2, c[1]*w*0.2, 0.16+h*0.82), 0.025, blk.Scale(1.6))
		}
		for i := 0; i < 6; i++ {
			b.box(w*0.75+0.5+0.08*float64(5-i), -0.36, 0.16, w*0.75+0.5+0.08*float64(6-i), 0.36, 0.16+0.03*float64(i+1), blk.Scale(1.25), MatCut)
		}
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			p := v3(math.Cos(a)*w*0.2, math.Sin(a)*w*0.2, 0.16+h*0.82)
			fwdSpike(m, p, p.Add(v3(math.Cos(a)*0.15, math.Sin(a)*0.15, 0.45)), 0.05, blk.Scale(1.5))
		}
	case BTower:
		b.tower(0, 0, 0.04, g*0.5, 1.15*hk, 6)
		b.crown(0, 0, 0.04+1.15*hk, g*0.5, 6)
		b.spire(0, 0, 0.14+1.15*hk, g*0.42, 0.6, 6)
		b.win(0, g*0.47, 0, 0.6*hk, 0.95*hk, 0.09, glow)
		b.slit(1, g*0.44, 0, 0.3, 0.5)
		b.banner(1, g*0.46, 0, 0.6*hk, 0.95*hk, 0.1)
	case BDefInf:
		b.walls(-g*0.6, -g*0.6, g*0.6, g*0.6, 0.04, 1.0*hk)
		b.box(-g*0.72, -g*0.72, 1.0*hk, g*0.72, g*0.72, 1.08*hk, b.stone.Scale(0.85), MatCut)
		b.crenelBox(-g*0.72, -g*0.72, g*0.72, g*0.72, 1.08*hk, 0.09)
		b.slit(0, g*0.6, 0, 0.45, 0.75)
		b.slit(1, g*0.6, 0, 0.45, 0.75)
		for _, p := range [][2]float64{{0.2, -0.2}, {-0.2, 0.2}} {
			fwdSkull(m, v3(g*p[0], g*p[1], 1.24*hk), 0.9, fwdBone, glow)
		}
		b.banner(0, g*0.6, -g*0.35, 0.5, 0.9, 0.09)
		m.SetMat(MatCut)
		for i := 0; i < 5; i++ {
			u := -g*0.5 + float64(i)*g*0.25
			for ax := 0; ax < 2; ax++ {
				q := fwdBPt(ax, g*0.62, u, 0.96*hk)
				hx, hy := 0.03, 0.025
				if ax == 1 {
					hx, hy = hy, hx
				}
				m.BevelBox(WorldFrame().At(q.X, q.Y, q.Z), hx, hy, 0.04, 0.006, b.stone.Scale(0.9), b.stone)
			}
		}
		b.win(0, g*0.6, -g*0.25, 0.25, 0.42, 0.07, glow)
		b.win(1, g*0.6, g*0.25, 0.25, 0.42, 0.07, glow)
	case BDefVeh:
		b.tower(0, 0, 0.04, g*0.62, 0.7*hk, 8)
		b.crown(0, 0, 0.04+0.7*hk, g*0.62, 8)
		m.SetMat(MatPlank)
		m.BevelBox(WorldFrame().At(0, 0, 0.86*hk).Yaw(math.Pi/4), 0.2, 0.12, 0.05, 0.015, fwdWood, fwdWood.Scale(1.2))
		m.SetMat(MatMetal)
		cf := WorldFrame().At(0, 0, 0.96*hk).Yaw(math.Pi / 4).Pitch(0.15)
		m.LoftF(cf, []float64{-0.22, -0.16, 0.1, 0.5, 0.56}, [][][2]float64{fwdSecN(0.05, 0.05, 8), fwdSecN(0.1, 0.1, 8), fwdSecN(0.09, 0.09, 8), fwdSecN(0.065, 0.065, 8), fwdSecN(0.08, 0.08, 8)}, fwdIron, true)
		m.SetMat(MatFlat)
		m.Face(fwdVoid, cf.P(0.562, 0.05, 0), cf.P(0.562, 0, 0.05), cf.P(0.562, -0.05, 0), cf.P(0.562, 0, -0.05))
		b.slit(0, g*0.6, 0, 0.3, 0.5)
		b.banner(1, g*0.6, 0, 0.25, 0.6, 0.12)
	case BDefAir:
		b.tower(0, 0, 0.04, g*0.45, 1.2*hk, 6)
		for i := 0; i < 3; i++ {
			a := float64(i)/3*2*math.Pi + 0.5
			pts := Spline([]V3{v3(math.Cos(a)*g*0.4, math.Sin(a)*g*0.4, 1.2*hk), v3(math.Cos(a)*g*0.62, math.Sin(a)*g*0.62, 1.5*hk), v3(math.Cos(a)*g*0.3, math.Sin(a)*g*0.3, 1.85*hk)}, 3)
			m.SetMat(MatPaint)
			m.SweepF(pts, v3(0, 0, 1), func(_ int, u float64) [][2]float64 {
				return fwdSecN(0.05*(1-u*0.8), 0.05*(1-u*0.8), 5)
			}, b.stone.Scale(0.8), true)
		}
		m.SetMat(MatFlat)
		m.GlowDot(glow, v3(0, 0, 1.6*hk), 0.16)
		b.win(0, g*0.42, 0, 0.5, 0.9, 0.09, glow)
		b.banner(1, g*0.42, 0, 0.5, 0.9, 0.12)
	case BPowerGen:
		b.box(-g*0.6, -g*0.6, 0.04, g*0.6, g*0.6, 0.16, b.stone.Scale(0.85), MatCut)
		b.obelisk(0, 0, 0.16, 1.5*hk, 0.14, b.stone, glow)
		m.SetMat(MatFlat)
		m.Torus(v3(0, 0, 1.0*hk), v3(0, 0, 1), g*0.42, 0.025, 10, 4, glow)
		for i := 0; i < 4; i++ {
			a := math.Pi/4 + float64(i)*math.Pi/2
			b.grave(math.Cos(a)*g*0.62, math.Sin(a)*g*0.62, 0.16, 1.1, 0)
		}
		b.banner(0, 0.14*0.9, 0, 0.4, 0.75, 0.1)
	case BShieldGen:
		b.box(-g*0.7, -g*0.7, 0.04, g*0.7, g*0.7, 0.14, b.stone.Scale(0.85), MatCut)
		for i := 0; i < 4; i++ {
			a := math.Pi/4 + float64(i)*math.Pi/2
			x, y := math.Cos(a)*g*0.55, math.Sin(a)*g*0.55
			b.obelisk(x, y, 0.14, 0.8*hk, 0.05, b.stone, glow)
			m.SetMat(MatFlat)
			m.Rod(v3(x, y, 0.9*hk), v3(0, 0, 0.75*hk), 0.008, 0.008, 3, glow)
		}
		m.SetMat(MatFlat)
		m.Lathe(0, 0, 0.55*hk, 0.4, [][2]float64{{0, 0}, {0.3, 0.17}, {0.5, 0.2}, {0.7, 0.17}, {1, 0}}, 8, glow.Scale(0.75), false)
		m.GlowDot(glow, v3(0, 0, 0.75*hk), 0.14)
		b.banner(0, g*0.55+0.05, -g*0.55, 0.3, 0.6, 0.1)
	default:
		return false
	}
	b.ageDecor(k)
	b.ageGrow(k)
	return true
}

func fwdHullSec(w, d, top float64) [][2]float64 {
	return [][2]float64{{-w, top}, {w, top}, {w * 0.98, top * 0.4}, {w * 0.75, -d * 0.45}, {w * 0.3, -d * 0.9}, {0, -d}, {-w * 0.3, -d * 0.9}, {-w * 0.75, -d * 0.45}, {-w * 0.98, top * 0.4}}
}

var fwdFactions3 = []string{"fhb_sect", "fhb_cults", "fhb_horned"}

func fwdWall(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	mask := c.Variant & 255
	fort := c.Variant&vFort != 0
	h := 0.8
	if fort {
		h = 1.05
	}
	cx, cy := 0.5, 0.5
	key := c.F.Key
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		ax, ay := float64(dirs8[d][0])*0.5, float64(dirs8[d][1])*0.5
		l := math.Hypot(ax, ay)
		f := Frame{v3(cx, cy, 0), v3(ax/l, ay/l, 0), v3(-ay/l, ax/l, 0), v3(0, 0, 1)}
		fwdWallSeg(m, c, key, f, l, h)
		pw3WallGrow(m, pw3StyFor(key, c.PC, c.Glow), f.P(0.17, 0, 0), f.P(l, 0, 0), h, ternF(key == "fhb_horned", 0.16, 0.11), c.Age)
	}
	defer pw3PostGrow(m, pw3StyFor(key, c.PC, c.Glow), v3(cx, cy, 0), 0.19, h+0.12, c.Age)
	switch key {
	case "fhb_cults":
		m.SetMat(MatMetal)
		m.LoftF(WorldFrame().At(cx, cy, 0).Pitch(math.Pi/2), []float64{0, h * 0.9, h + 0.1}, [][][2]float64{secOctC(0.3, 0.3, 0.09), secOctC(0.25, 0.25, 0.07), secOctC(0.18, 0.18, 0.05)}, fwdCHIron, true)
		m.BevelBox(WorldFrame().At(cx, cy, h*0.6), 0.14, 0.14, 0.03, 0.01, fwdBrass, fwdBrass)
		fwdSpike(m, v3(cx, cy, h+0.1), v3(cx, cy, h+0.32), 0.05, fwdCHIron.Scale(1.4))
		for _, q := range [][2]float64{{1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
			fwdSpike(m, v3(cx+q[0]*0.1, cy+q[1]*0.1, h*0.85), v3(cx+q[0]*0.22, cy+q[1]*0.22, h*1.05), 0.025, fwdCHIron.Scale(1.4))
		}
	case "fhb_horned":
		k := &fwdBK{m: m, c: c, s: 1, glow: c.Glow}
		k.monolith(cx, cy, 0, h+0.25, 0.17, fwdBMRock, v3(0.02, 0.01, 0), c.Glow)
		fwdSkull(m, v3(cx+0.13, cy, h*0.7), 0.7, fwdBone, RGB{})
	default:
		m.SetMat(MatStone)
		m.BevelBox(WorldFrame().At(cx, cy, (h+0.12)/2), 0.17, 0.17, (h+0.12)/2, 0.02, hexc(0x5c5a66), hexc(0x6c6a76))
		m.SetMat(MatSlate)
		m.Lathe(cx, cy, h+0.12, 0.3, [][2]float64{{0, 0.2}, {0.15, 0.16}, {1, 0}}, 4, hexc(0x3e3350), false)
		m.SetMat(MatFlat)
		m.GlowDot(c.Glow, v3(cx+0.172, cy, h*0.7), 0.025)
		m.GlowDot(c.Glow, v3(cx, cy+0.172, h*0.7), 0.025)
	}
}

func fwdWallSeg(m *Mesh, c *SFBCtx, key string, f Frame, l, h float64) {
	switch key {
	case "fhb_cults":
		m.SetMat(MatMetal)
		m.BevelBox(f.At(l/2, 0, h/2), l/2, 0.1, h/2, 0.015, fwdCHIron, fwdCHIron.Scale(1.2))
		for _, z := range []float64{h * 0.25, h * 0.7} {
			m.BevelBox(f.At(l/2, 0, z), l/2, 0.105, 0.025, 0.006, fwdBrass, fwdBrass)
		}
		for i := 0; i < 3; i++ {
			p := f.P(0.12+float64(i)*(l-0.12)/2.5, 0, h)
			fwdSpike(m, p, p.Add(v3(0, 0, 0.14)), 0.03, fwdCHIron.Scale(1.4))
		}
		m.SetMat(MatFlat)
		m.Face(c.PC, f.P(0.18, 0.106, h*0.4), f.P(l-0.05, 0.106, h*0.4), f.P(l-0.05, 0.106, h*0.5), f.P(0.18, 0.106, h*0.5))
		m.SetMat(MatMetal)
		m.BevelBox(f.At(l/2, 0, h*0.06), l/2, 0.12, h*0.06, 0.01, fwdCHIron.Scale(0.8), fwdCHIron)
		for _, sd := range []float64{-1, 1} {
			for i := 1; i < 3; i++ {
				x := l * float64(i) / 3
				m.Groove(f.P(x, sd*0.102, h*0.12), f.P(x, sd*0.102, h*0.95), f.Y.Mul(sd), 0.008, fwdCHIron.Scale(0.55))
				for _, z := range []float64{h * 0.18, h * 0.55, h * 0.85} {
					p := f.P(x-0.025, sd*0.104, z)
					m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z), 0.009, 0.009, 0.009, 0.003, fwdBrass.Scale(0.9), fwdBrass)
				}
			}
			p := f.P(l*0.5, sd*0.1, 0)
			m.Extrude(Frame{p, f.Y.Mul(sd), f.X.Mul(-sd), v3(0, 0, 1)}, [][2]float64{{0, 0}, {0.07, 0}, {0.0, h * 0.75}}, -0.025, 0.025, 0.006, fwdCHIron.Scale(0.9), fwdCHIron)
		}
	case "fhb_horned":
		m.SetMat(MatRock)
		for i := 0; i < 3; i++ {
			x := 0.12 + (l-0.1)*(float64(i)+0.5)/3
			m.BevelBox(f.At(x, 0.01*float64(i%2), h*0.22), (l-0.1)/6+0.02, 0.13, h*0.22, 0.03, fwdBMRock.Scale(0.9+0.06*float64(i%2)), fwdBMRock)
			m.BevelBox(f.At(x+0.03, -0.01, h*0.5), (l-0.1)/6, 0.1, h*0.1, 0.03, fwdBMRock.Scale(0.95), fwdBMRock)
		}
		k := &fwdBK{m: m, c: c, s: 1}
		k.stakes(f.P(0.1, 0, h*0.55), f.P(l, 0, h*0.55), 4, h*0.5, 0.016, fwdBMBranch, 0.3)
	default:
		m.SetMat(MatStone)
		m.BevelBox(f.At(l/2, 0, h/2), l/2, 0.11, h/2, 0.015, hexc(0x5c5a66), hexc(0x6a6874))
		m.BevelBox(f.At(l/2, 0, h*0.08), l/2, 0.125, h*0.08, 0.01, hexc(0x4c4a56), hexc(0x5c5a66))
		for i := 0; i < 2; i++ {
			x := 0.2 + float64(i)*(l-0.2)/2
			m.BevelBox(f.At(x+0.06, 0, h+0.06), 0.06, 0.1, 0.06, 0.01, hexc(0x5c5a66), hexc(0x6c6a76))
		}
		fwdSkull(m, f.P(l*0.6, 0.11, h*0.55), 0.55, fwdBone, RGB{})
		fwdSkull(m, f.P(l*0.6, -0.11, h*0.55), 0.55, fwdBone, RGB{})
		m.SetMat(MatFlat)
		rows := 6
		for _, sd := range []float64{-1, 1} {
			for r := 1; r < rows; r++ {
				z := h * 0.16 * 1.0
				z += (h - h*0.16) * float64(r) / float64(rows)
				m.Groove(f.P(0.02, sd*0.112, z), f.P(l, sd*0.112, z), f.Y.Mul(sd), 0.006, hexc(0x3c3a44))
				for j := 0; j < 3; j++ {
					x := (float64(j) + 0.5*float64(r%2) + 0.25) * l / 3
					if x > l-0.02 {
						continue
					}
					z0 := h*0.16 + (h-h*0.16)*float64(r-1)/float64(rows)
					m.Groove(f.P(x, sd*0.112, z0), f.P(x, sd*0.112, z), f.Y.Mul(sd), 0.005, hexc(0x3c3a44))
				}
			}
		}
		m.SetMat(MatStone)
		m.BevelBox(f.At(l/2, 0, h+0.005), l/2, 0.12, 0.012, 0.004, hexc(0x6a6874), hexc(0x7a7884))
	}
}

func fwdGate(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	axis := 0
	if c.Variant&vGateY != 0 {
		axis = 1
	}
	open := c.Variant&vGateOpen != 0
	fort := c.Variant&vGateFort != 0
	L := float64(gateLen(BGate))
	h := 1.1
	if fort {
		h = 1.35
	}
	f := Frame{v3(0, 0.5, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	if axis == 1 {
		f = Frame{v3(0.5, 0, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	}
	k := &fwdBK{m: m, c: c, s: 1, stone: hexc(0x5c5a66), roof: hexc(0x3e3350), trim: c.Acc, glow: c.Glow, stoneMat: MatStone, roofMat: MatSlate}
	key := c.F.Key
	gw := L - 1.6
	for _, x := range []float64{0.45, L - 0.45} {
		p := f.P(x, 0, 0)
		switch key {
		case "fhb_cults":
			k.stone = hexc(0x4a484c)
			k.chTower(p.X, p.Y, 0, 0.34, h+0.15, 8)
		case "fhb_horned":
			k.monolith(p.X, p.Y, 0, h+0.55, 0.3, fwdBMRock, v3(0, 0, 0), c.Glow)
		default:
			k.tower(p.X, p.Y, 0, 0.34, h+0.2, 8)
			k.spire(p.X, p.Y, h+0.2, 0.34, 0.7, 8)
			m.SetMat(MatFlat)
			m.GlowDot(c.Glow, p.Add(f.Y.Mul(0.35)).Add(v3(0, 0, h*0.7)), 0.03)
		}
	}
	switch key {
	case "fhb_cults":
		m.SetMat(MatMetal)
		m.BevelBox(Frame{f.P(L/2, 0, h-0.1), f.X, f.Y, f.Z}, gw/2+0.1, 0.22, 0.1, 0.02, fwdCHIron, fwdCHIron.Scale(1.2))
		for i := 0; i < 5; i++ {
			fwdSpike(m, f.P(0.9+float64(i)*(L-1.8)/4, 0, h), f.P(0.9+float64(i)*(L-1.8)/4, 0, h+0.18), 0.035, fwdCHIron.Scale(1.4))
		}
		fwdStar(m, f.P(L/2, 0.225, h-0.1), f.Y, 0.14, fwdBrass)
		fwdStar(m, f.P(L/2, -0.225, h-0.1), f.Y.Mul(-1), 0.14, fwdBrass)
	case "fhb_horned":
		m.SetMat(MatRock)
		m.BevelBox(Frame{f.P(L/2, 0, h+0.1), f.X, f.Y, f.Z}, gw/2+0.3, 0.16, 0.1, 0.03, fwdBMRock.Scale(0.9), fwdBMRock)
		hc := f.P(L/2, 0, h+0.25)
		fwdGoatHorns(m, hc.Add(f.Y.Mul(0.0)).Add(f.X.Mul(0.15)), hc.Sub(f.X.Mul(0.15)), 2.4, 2, fwdHornCol, 1)
		fwdSkull(m, hc.Add(v3(0, 0, -0.02)), 1.6, fwdBone, c.Glow)
	default:
		m.SetMat(MatStone)
		m.BevelBox(Frame{f.P(L/2, 0, h-0.12), f.X, f.Y, f.Z}, gw/2+0.1, 0.2, 0.12, 0.02, hexc(0x5c5a66), hexc(0x6a6874))
		for i := 0; i < 4; i++ {
			x := 0.95 + float64(i)*(L-1.9)/3
			m.BevelBox(Frame{f.P(x, 0, h+0.06), f.X, f.Y, f.Z}, 0.07, 0.18, 0.06, 0.01, hexc(0x5c5a66), hexc(0x6c6a76))
		}
		fwdSkull(m, f.P(L/2, 0.21, h-0.1), 1.2, fwdBone, c.Glow)
		fwdSkull(m, f.P(L/2, -0.21, h-0.1), 1.2, fwdBone, c.Glow)
	}
	dz := 0.0
	if open {
		dz = h - 0.4
	}
	dh := (h - 0.24) - dz*0.95
	if dh > 0.04 {
		pf := Frame{f.P(L/2, 0, dz+dh/2), f.X, f.Y, f.Z}
		switch key {
		case "fhb_horned":
			m.SetMat(MatBark)
			for i := 0; i < 7; i++ {
				x := -gw/2 + gw*(float64(i)+0.5)/7
				m.Rod(pf.P(x, 0, -dh/2), pf.P(x+0.02, 0, dh/2+0.04), 0.045, 0.035, 5, fwdBMBranch.Scale(0.9+0.06*float64(i%3)))
			}
			m.Rod(pf.P(-gw/2, 0.04, dh*0.25), pf.P(gw/2, 0.04, dh*0.25), 0.025, 0.025, 5, fwdBMBranch)
		default:
			col := ternRGB(key == "fhb_cults", fwdCHIron, hexc(0x3a2a22))
			m.SetMat(ternM(key == "fhb_cults", MatMetal, MatPlank))
			m.BevelBox(pf, gw/2-0.02, 0.06, dh/2, 0.015, col, col.Scale(1.15))
			m.SetMat(MatMetal)
			for i := 0; i < 6; i++ {
				x := -gw/2 + gw*(float64(i)+0.5)/6
				m.BevelBox(pf.At(x, 0, 0), 0.015, 0.075, dh/2, 0.004, fwdIron, fwdIron.Scale(1.2))
			}
			for _, z := range []float64{-0.3, 0.3} {
				m.BevelBox(pf.At(0, 0, z*dh), gw/2-0.02, 0.075, 0.02, 0.004, fwdIron, fwdIron.Scale(1.2))
			}
			if key == "fhb_cults" {
				for i := 0; i < 6; i++ {
					x := -gw/2 + gw*(float64(i)+0.5)/6
					fwdSpike(m, pf.P(x, 0, -dh/2), pf.P(x, 0, -dh/2-0.08), 0.02, fwdCHIron.Scale(1.4))
				}
			}
		}
	}
	m.SetMat(MatFlat)
	m.Face(fwdVoid.Scale(1.5), f.P(0.8, -0.2, 0.005), f.P(L-0.8, -0.2, 0.005), f.P(L-0.8, 0.2, 0.005), f.P(0.8, 0.2, 0.005))
	pw3GateGrow(m, pw3StyFor(key, c.PC, c.Glow), f, L, h, 0.34, c.Age)
}

func ternM(c bool, a, b Mat) Mat {
	if c {
		return a
	}
	return b
}

type fwoAx struct {
	ax                     int
	umin, umax, vmin, vmax float64
}

func newFwoAx(x0, y0, x1, y1 float64, ax int) fwoAx {
	if ax == 0 {
		return fwoAx{0, x0, x1, y0, y1}
	}
	return fwoAx{1, y0, y1, x0, x1}
}

func (a fwoAx) P(u, v, z float64) V3 {
	if a.ax == 0 {
		return v3(u, v, z)
	}
	return v3(v, u, z)
}

func (b *fwoB) gableDetail(x0, y0, x1, y1, z0, h, o float64, ax int) {
	m := b.m
	a := newFwoAx(x0, y0, x1, y1, ax)
	vm := (a.vmin + a.vmax) / 2
	span, L := a.vmax-a.vmin, a.umax-a.umin
	k := h / (span / 2)
	zAt := func(v float64) float64 {
		return z0 + h*(1-math.Abs(v-vm)/(span/2))
	}
	bc := b.wood.Scale(0.8)
	if b.st == fwoSDwf {
		bc = b.trim.Scale(0.85)
	}
	m.SetMat(ternMat(b.st == fwoSDwf, MatMetal, MatPlank))
	ue := a.umax + o + 0.006
	m.TubePath([]V3{a.P(ue, a.vmin-o, z0-o*0.4), a.P(ue, vm, z0+h+0.012), a.P(ue, a.vmax+o, z0-o*0.4)}, 0.013, 0.013, 4, bc)
	m.Tube(a.P(a.umin-o, a.vmax+o+0.004, z0-o*0.4-0.004), a.P(a.umax+o, a.vmax+o+0.004, z0-o*0.4-0.004), 0.012, 4, bc)
	_ = k
	if span > 0.36 {
		cv := vm - span*0.2
		b.chimney(a.P(a.umin+L*0.22, cv, 0).X, a.P(a.umin+L*0.22, cv, 0).Y, zAt(cv)-0.04, (z0+h+0.1)-(zAt(cv)-0.04), 0.04+0.01*float64(b.st/3))
		if b.st == fwoSDwf {
			p := a.P(a.umin+L*0.22, cv, z0+h+0.14)
			m.SetMat(MatFlat)
			m.GlowDot(b.glowC, p, 0.03)
		}
	}
	if b.st == fwoSDwf && b.age >= 1 {
		m.SetMat(MatMetal)
		nr := int(math.Max(2, math.Round(L/0.16)))
		for i := 0; i <= nr; i++ {
			u := a.umin + L*float64(i)/float64(nr)
			m.Stud(a.P(u, vm, z0+h+0.02), v3(0, 0, 1), 0.022, 0.03, b.trim.Scale(0.9))
		}
		top := a.P(a.umax+o, vm, z0+h+0.03)
		m.Lathe(top.X, top.Y, top.Z, 0.07, [][2]float64{{0, 0.04}, {0.5, 0.036}, {1, 0.01}}, 6, b.trim, true)
		if b.age >= 2 {
			m.SetMat(MatFlat)
			m.GlowDot(b.glowC, top.Add(v3(0, 0, 0.03)), 0.018)
		}
	}
	if b.st != fwoSEmp || b.age < 1 || span < 0.4 || L < 0.36 {
		return
	}
	n := int(math.Max(1, math.Floor(L/0.42)))
	for i := 0; i < n; i++ {
		u := a.umin + L*(float64(i)+0.5)/float64(n)
		vb, vf := vm+span*0.06, vm+span*0.36
		zb := zAt(vf) - 0.01
		zt := zb + 0.13
		dw := 0.07
		var bx0, by0, bx1, by1 float64
		if ax == 0 {
			bx0, by0, bx1, by1 = u-dw, vb, u+dw, vf
		} else {
			bx0, by0, bx1, by1 = vb, u-dw, vf, u+dw
		}
		m.SetMat(MatPlaster)
		m.Box(bx0, by0, zb, bx1, by1, zt, b.wall, b.wall)
		m.SetMat(MatTile)
		rc, _ := b.roofLook()
		if ax == 0 {
			m.GableY(bx0, by0, bx1, by1, zt, 0.075, 0.02, rc, b.wall)
		} else {
			m.GableX(bx0, by0, bx1, by1, zt, 0.075, 0.02, rc, b.wall)
		}
		f := ternI(ax == 0, 1, 0)
		P, W := b.plane(f, bx0, by0, bx1, by1)
		m.SetMat(MatPlank)
		b.quad(P, 0, zb, 0.016, zt, 0.008, b.wood)
		b.quad(P, W-0.016, zb, W, zt, 0.008, b.wood)
		b.window(P, W/2, zb+0.022, 0.075, 0.062)
	}
}

func (b *fwoB) catEaves(x0, y0, x1, y1, z0, h float64, ax int) {
	m := b.m
	blue, green, red := hexc(0x2a5a8a), hexc(0x2f8a6a), b.wood
	for f := 0; f < 2; f++ {
		P, L := b.plane(f, x0, y0, x1, y1)
		m.SetMat(MatPaint)
		b.quad(P, -0.02, z0-0.075, L+0.02, z0-0.035, 0.034, blue)
		b.quad(P, -0.02, z0-0.058, L+0.02, z0-0.052, 0.036, b.trim)
		n := int(math.Max(3, math.Round(L/0.1)))
		for i := 0; i <= n; i++ {
			dd := L * float64(i) / float64(n)
			cl := ternRGB(i%2 == 0, green, red)
			b.quad(P, dd-0.016, z0-0.032, dd+0.016, z0-0.004, 0.066, cl)
			m.Face(cl.Scale(0.75), P(dd-0.016, z0-0.032, 0.066), P(dd+0.016, z0-0.032, 0.066), P(dd+0.016, z0-0.032, 0.034), P(dd-0.016, z0-0.032, 0.034))
		}
	}
	xm, ym := (x0+x1)/2, (y0+y1)/2
	var re V3
	if ax == 0 {
		re = v3(xm+(x1-x0)*0.225, ym, z0+h)
	} else {
		re = v3(xm, ym+(y1-y0)*0.225, z0+h)
	}
	c0 := v3(x1+0.12, y1+0.12, z0+h*0.24)
	m.SetMat(MatCeramic)
	for i, t := range []float64{0.18, 0.3, 0.42} {
		p := lerp3(c0, re, t)
		m.Stud(p.Add(v3(0, 0, 0.012)), v3(0, 0, 1), 0.016-0.002*float64(i), 0.028, ternRGB(b.age >= 3, b.trim, hexc(0x3a3e40)))
	}
	if b.age >= 2 {
		for _, p := range []V3{v3(x1+0.13, y1+0.13, z0+h*0.18), v3(x1+0.13, y0-0.05, z0+h*0.18), v3(x0-0.05, y1+0.13, z0+h*0.18)} {
			m.SetMat(MatMetal)
			m.Tube(p, p.Add(v3(0, 0, -0.07)), 0.004, 3, hexc(0x2a2a2a))
			m.SetMat(MatCloth)
			m.Lathe(p.X, p.Y, p.Z-0.15, 0.08, [][2]float64{{0, 0.015}, {0.2, 0.034}, {0.8, 0.034}, {1, 0.015}}, 6, hexc(0xc8302a), true)
			m.SetMat(MatFlat)
			m.GlowDot(hexc(0xffb060), p.Add(v3(0, 0, -0.11)), 0.02)
		}
	}
}

func (b *fwoB) winExtra(P func(d, z, out float64) V3, d, z0, h, w float64) {
	m := b.m
	switch b.st {
	case fwoSEmp:
		m.SetMat(MatStone)
		b.quad(P, d-w/2-0.02, z0-0.026, d+w/2+0.02, z0-0.01, 0.022, b.stone.Scale(1.1))
		if b.age >= 0 {
			ith := b.c.PC.Mix(hexc(0x2e4a2e), 0.5)
			m.SetMat(MatPlank)
			b.quad(P, d-w/2-w*0.42, z0, d-w/2-0.008, z0+h, 0.013, ith)
			b.quad(P, d+w/2+0.008, z0, d+w/2+w*0.42, z0+h, 0.013, ith)
		}
		if b.age >= 2 {
			m.SetMat(MatLeaf)
			b.quad(P, d-w/2, z0-0.006, d+w/2, z0+0.026, 0.034, hexc(0x4a7a3a))
			m.SetMat(MatFlat)
			for i := 0; i < 3; i++ {
				p := P(d-w*0.3+w*0.3*float64(i), z0+0.022, 0.038)
				m.Face(hexc(0xd04a4a), p.Add(v3(0, 0, 0.012)), p.Add(v3(0.006, 0.006, 0)), p.Add(v3(-0.006, -0.006, 0)))
			}
		}
	case fwoSCat:
		m.SetMat(MatCut)
		b.quad(P, d-w/2-0.02, z0-0.024, d+w/2+0.02, z0-0.012, 0.022, b.stone)
	case fwoSElf:
		m.SetMat(MatMetal)
		b.quad(P, d-w/2-0.016, z0-0.02, d+w/2+0.016, z0-0.008, 0.02, b.trim)
		m.Face(b.trim, P(d-0.016, z0+h+0.03, 0.02), P(d+0.016, z0+h+0.03, 0.02), P(d, z0+h+0.07, 0.02))
	case fwoSDwf:
		if b.age >= 2 {
			m.SetMat(MatFlat)
			c := P(d, z0+h+0.065, 0.03)
			m.Glow(b.glowC.Scale(0.9), c.Add(v3(0, 0, 0.014)), P(d+0.012, z0+h+0.065, 0.03), c.Add(v3(0, 0, -0.014)), P(d-0.012, z0+h+0.065, 0.03))
		}
	}
}

func (b *fwoB) doorExtra(P func(d, z, out float64) V3, d, z0, h, w float64) {
	m := b.m
	step := func(col RGB, mat Mat) {
		m.SetMat(mat)
		for i, sz := range []float64{0.035, 0.018} {
			o := 0.08 - 0.04*float64(i)
			b.quad(P, d-w/2-0.05, z0, d+w/2+0.05, z0+sz, o, col.Scale(0.92))
			m.Face(col, P(d-w/2-0.05, z0+sz, o), P(d+w/2+0.05, z0+sz, o), P(d+w/2+0.05, z0+sz, 0), P(d-w/2-0.05, z0+sz, 0))
		}
	}
	switch b.st {
	case fwoSEmp:
		if b.age >= 0 {
			rc, rm := b.roofLook()
			m.SetMat(rm)
			for _, s := range []float64{-1, 1} {
				m.Face(rc, P(d, z0+h+0.15, 0.0), P(d, z0+h+0.15, 0.1), P(d+s*(w/2+0.06), z0+h+0.05, 0.1), P(d+s*(w/2+0.06), z0+h+0.05, 0.0))
			}
			m.SetMat(MatPlank)
			m.Tube(P(d-w/2-0.05, z0+h+0.05, 0.1), P(d-w/2-0.05, z0+h-0.02, 0.012), 0.008, 3, b.wood)
			m.Tube(P(d+w/2+0.05, z0+h+0.05, 0.1), P(d+w/2+0.05, z0+h-0.02, 0.012), 0.008, 3, b.wood)
		}
		if b.age >= 1 {
			m.SetMat(MatFlat)
			m.GlowDot(b.glowC, P(d+w/2+0.06, z0+h*0.8, 0.04), 0.022)
		}
	case fwoSCat:
		step(b.stone, MatCut)
		if b.age >= 2 {
			for _, s := range []float64{-1, 1} {
				p := P(d+s*(w/2+0.06), z0+h*0.82, 0.05)
				m.SetMat(MatCloth)
				m.Lathe(p.X, p.Y, p.Z, 0.07, [][2]float64{{0, 0.014}, {0.2, 0.03}, {0.8, 0.03}, {1, 0.014}}, 6, hexc(0xc8302a), true)
				m.SetMat(MatFlat)
				m.GlowDot(hexc(0xffb060), p.Add(v3(0, 0, 0.035)), 0.018)
			}
		}
	case fwoSElf:
		step(b.stone.Scale(1.05), MatMarble)
	case fwoSDwf:
		for _, sd := range []float64{-1, 1} {
			c := d + sd*(w/2+0.07)
			m.SetMat(MatCut)
			b.quad(P, c-0.03, z0, c+0.03, z0+h+0.06, 0.06, b.stone.Scale(0.9))
			m.Face(b.stone.Scale(0.7), P(c+sd*0.03, z0, 0.06), P(c+sd*0.03, z0+h+0.06, 0.06), P(c+sd*0.03, z0+h+0.06, 0.0), P(c+sd*0.03, z0, 0.0))
			m.SetMat(MatMetal)
			b.quad(P, c-0.04, z0+h+0.06, c+0.04, z0+h+0.09, 0.066, b.trim)
		}
		step(b.stone.Scale(0.85), MatCut)
		if b.age >= 0 {
			c := z0 + h + 0.15
			m.SetMat(MatCut)
			m.Face(b.stone.Scale(0.95), P(d-0.07, c+0.07, 0.03), P(d+0.07, c+0.07, 0.03), P(d+0.06, c-0.02, 0.03), P(d-0.06, c-0.02, 0.03))
			m.Face(b.stone.Scale(0.85), P(d-0.06, c-0.02, 0.034), P(d+0.06, c-0.02, 0.034), P(d, c-0.12, 0.05))
			m.SetMat(MatMetal)
			b.quad(P, d-0.08, c+0.05, d+0.08, c+0.085, 0.036, b.trim)
			m.SetMat(MatFlat)
			for _, s := range []float64{-1, 1} {
				e := P(d+s*0.028, c+0.025, 0.036)
				m.Glow(b.glowC, e.Add(v3(0, 0, 0.008)), P(d+s*0.028+0.012, c+0.025, 0.036), e.Add(v3(0, 0, -0.008)), P(d+s*0.028-0.012, c+0.025, 0.036))
			}
		}
	}
}

func (b *fwoB) blockExtra(x0, y0, x1, y1, z0, h float64, door int) {
	m := b.m
	for f := 0; f < 2; f++ {
		P, L := b.plane(f, x0, y0, x1, y1)
		n := int(math.Max(1, math.Round(L/0.42)))
		bay := L / float64(n)
		g0, g1 := -1.0, -1.0
		if door == f+1 {
			g0, g1 = bay*float64(n/2), bay*float64(n/2+1)
		}
		switch b.st {
		case fwoSEmp:
			hs := math.Min(h*0.36, 0.3)
			m.SetMat(MatStone)
			b.quad(P, -0.012, z0+hs-0.016, L+0.012, z0+hs, 0.024, b.stone.Scale(1.08))
			for i := 0; i < 3; i++ {
				z := z0 + hs*float64(i)/3
				w := ternF(i%2 == 0, 0.07, 0.045)
				b.quad(P, L-w, z+0.006, L+0.012, z+hs/3-0.006, 0.02, b.stone.Scale(1.12))
			}
		case fwoSCat:
			if b.age < 2 {
				continue
			}
			m.SetMat(MatMarble)
			white := hexc(0xe8e4dc)
			np := int(math.Max(2, math.Round(L/0.14)))
			var seg []V3
			flush := func() {
				if len(seg) >= 2 {
					m.TubePath(seg, 0.008, 0.008, 3, white)
				}
				seg = nil
			}
			for i := 0; i <= np; i++ {
				dd := -0.04 + (L+0.08)*float64(i)/float64(np)
				if g0 >= 0 && dd > g0-0.02 && dd < g1+0.02 {
					flush()
					continue
				}
				m.Tube(P(dd, z0+0.07, 0.07), P(dd, z0+0.13, 0.07), 0.01, 4, white)
				seg = append(seg, P(dd, z0+0.13, 0.07))
			}
			flush()
		case fwoSElf:
			m.SetMat(MatMarble)
			nd := int(math.Round(L / 0.07))
			for i := 0; i <= nd; i++ {
				dd := L * float64(i) / float64(nd)
				b.quad(P, dd-0.01, z0+h-0.058, dd+0.01, z0+h-0.034, 0.03, ternRGB(b.age >= 3, b.trim, b.stone.Scale(1.08)))
			}
		case fwoSDwf:
			t := math.Min(0.07, h*0.14)
			sl := func(z float64) float64 {
				return t * (1 - (z-z0)/h)
			}
			m.SetMat(MatCut)
			for _, fz := range []float64{0.18, 0.5} {
				z := z0 + h*fz
				b.quad(P, 0, z, L, z+0.012, sl(z)+0.004, b.wall.Scale(0.7))
			}
			if b.age >= 2 {
				z := z0 + h*0.86
				m.SetMat(MatMetal)
				nz := int(math.Round(L / 0.08))
				for i := 0; i < nz; i++ {
					d0, d1 := L*float64(i)/float64(nz), L*float64(i+1)/float64(nz)
					o := sl(z) + 0.008
					m.Face(b.trim.Scale(0.85), P(d0, z, o), P(d1, z, o), P((d0+d1)/2, z+0.04, o))
				}
			}
		}
	}
}

func (b *fwoB) towerExtra(x, y, z0, r, h float64) {
	m := b.m
	switch b.st {
	case fwoSEmp:
		m.SetMat(MatStone)
		for f := 0; f < 2; f++ {
			P, L := b.plane(f, x-r, y-r, x+r, y+r)
			n := int(math.Max(2, math.Round(L/0.06)))
			for i := 0; i < n; i++ {
				dd := L * (float64(i) + 0.5) / float64(n)
				b.quad(P, dd-0.013, z0+h-0.05, dd+0.013, z0+h, 0.026, b.stone.Scale(0.95))
				m.Face(b.stone.Scale(0.6), P(dd-0.013, z0+h-0.05, 0.026), P(dd+0.013, z0+h-0.05, 0.026), P(dd+0.013, z0+h-0.05, 0), P(dd-0.013, z0+h-0.05, 0))
			}
			if b.age >= 2 {
				b.quad(P, -0.01, z0+h*0.4, L+0.01, z0+h*0.4+0.02, 0.012, b.stone.Scale(1.1))
			}
		}
	case fwoSElf:
		m.SetMat(MatMarble)
		m.Lathe(x, y, z0, 0.05, [][2]float64{{0, r * 1.35}, {0.5, r * 1.3}, {0.5, r * 1.2}, {1, r * 1.18}}, 8, b.stone, true)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			ca, sa := math.Cos(a), math.Sin(a)
			f := Frame{v3(x+ca*r*0.95, y+sa*r*0.95, z0), v3(ca, sa, 0), v3(-sa, ca, 0), v3(0, 0, 1)}
			m.Extrude(f, [][2]float64{{0, 0}, {r * 0.35, 0}, {r * 0.1, h * 0.5}, {-r * 0.12, h * 0.72}, {-r * 0.12, 0}}, -0.012, 0.012, 0.004, b.wall, b.wall.Scale(1.05))
		}
		if b.age >= 1 {
			m.SetMat(MatMetal)
			m.Lathe(x, y, z0+h*0.55, 0.025, [][2]float64{{0, r * 1.02}, {1, r * 1.12}}, 8, b.trim, true)
		}
	case fwoSDwf:
		m.SetMat(MatCut)
		m.Lathe(x, y, z0, 0.08, [][2]float64{{0, r * 1.5}, {0.5, r * 1.48}, {0.5, r * 1.36}, {1, r * 1.34}}, 8, b.stone.Scale(0.9), true)
		m.SetMat(MatMetal)
		m.Lathe(x, y, z0+h*0.82, 0.03, [][2]float64{{0, r * 1.03}, {1, r * 1.03}}, 8, b.trim.Scale(0.85), false)
		p := v3(x+r*0.72, y+r*0.72, z0+h*0.68)
		n := v3(0.707, 0.707, 0)
		m.SetMat(MatCut)
		m.Face(b.stone.Scale(1.05), p.Add(v3(-0.05, 0.05, 0.05)), p.Add(v3(0.05, -0.05, 0.05)), p.Add(v3(0.04, -0.04, -0.02)), p.Add(v3(-0.04, 0.04, -0.02)))
		m.Face(b.stone.Scale(0.9), p.Add(v3(-0.04, 0.04, -0.02)).Add(n.Mul(0.004)), p.Add(v3(0.04, -0.04, -0.02)).Add(n.Mul(0.004)), p.Add(n.Mul(0.03)).Add(v3(0, 0, -0.1)))
		m.SetMat(MatFlat)
		for _, sd := range []float64{-1, 1} {
			m.GlowDot(b.glowC, p.Add(v3(-sd*0.02, sd*0.02, 0.02)).Add(n.Mul(0.006)), 0.008)
		}
	}
}
