package main

import (
	"math"
)

func hs1RoundRect(hx, hy, rr float64, k int) [][2]float64 {
	var plan [][2]float64
	for q := 0; q < 4; q++ {
		sx := []float64{1, -1, -1, 1}[q]
		sy := []float64{1, 1, -1, -1}[q]
		a0 := float64(q) * math.Pi / 2
		for i := 0; i <= k; i++ {
			a := a0 + float64(i)/float64(k)*math.Pi/2
			plan = append(plan, [2]float64{sx*(hx-rr) + math.Cos(a)*rr, sy*(hy-rr) + math.Sin(a)*rr})
		}
	}
	return plan
}

func hs1RepWheel(m *Mesh, f Frame, r float64, col, bg RGB) {
	m.SetMat(MatPaint)
	hs1Disc(m, f, 0, r, 0.01, 18, bg)
	hs1Disc(m, f, 0.01, r*0.86, 0.004, 18, col)
	hs1Disc(m, f, 0.014, r*0.7, 0.004, 18, bg)
	hs1Disc(m, f, 0.018, r*0.2, 0.004, 12, col)
	for k := 0; k < 8; k++ {
		a := float64(k) * math.Pi / 4
		dir := f.X.Mul(math.Cos(a)).Add(f.Z.Mul(math.Sin(a)))
		ctr := f.O.Add(f.Y.Mul(0.02)).Add(dir.Mul(r * 0.45))
		m.BevelBox(Frame{ctr, dir, f.Y, dir.Cross(f.Y)}, r*0.27, 0.003, r*0.055, 0.002, col, col)
	}
}

func hs2Units(keys []string, fn func(m *Mesh, c *SFCtx)) {
	for _, k := range keys {
		sfHDUnit[k] = fn
	}
}

func hs2Scale(m *Mesh, k float64) {
	if math.Abs(k-1) > 1e-9 {
		m.Transform(func(p V3) V3 {
			return p.Mul(k)
		})
	}
}

var (
	hs2Black = hexc(0x16161a)
	hs2Gun   = hexc(0x2c2c30)
	hs2Steel = hexc(0x8a9096)
)

func hs2Sec(w, d, p float64, n int, dz float64) [][2]float64 {
	out := make([][2]float64, n)
	e := 2 / p
	for i := 0; i < n; i++ {
		a := (float64(i) + 0.5) / float64(n) * 2 * math.Pi
		c, s := math.Cos(a), math.Sin(a)
		x := math.Copysign(math.Pow(math.Abs(c), e), c) * w / 2
		y := math.Copysign(math.Pow(math.Abs(s), e), s) * d / 2
		out[i] = [2]float64{x, y + dz}
	}
	return out
}

func hs2UpFrame(p V3) Frame {
	return Frame{p, v3(0, 0, 1), v3(0, 1, 0), v3(1, 0, 0)}
}

func hs2Torso(m *Mesh, f Frame, zs []float64, wd [][3]float64, p float64, n int, col RGB) {
	secs := make([][][2]float64, len(zs))
	for i := range zs {
		secs[i] = hs2Sec(wd[i][0], wd[i][1], p, n, wd[i][2])
	}
	m.LoftF(f, zs, secs, col, true)
}

type hs2HumOpt struct {
	Bulk           float64
	Pose           int
	Skin           RGB
	Shirt, Sleeve  RGB
	Pants, Boot    RGB
	Glove          RGB
	HighBoot       bool
	Head           bool
	Hair           RGB
	ShoulderW      float64
	ForeArm        RGB
	ThighW, ShinW  float64
	TorsoP         float64
	NoTorso, NoArm bool
}

func hs2Human(m *Mesh, c *SFCtx, o hs2HumOpt) HDRig {
	b := o.Bulk
	if b == 0 {
		b = 1
	}
	r := hdHumanRig(c, RigOpt{H: 1, Bulk: b, Pose: o.Pose})
	fwd := v3(1, 0, 0)
	tw := ternF(o.ThighW > 0, o.ThighW, 1)
	stp := ternF(o.ShinW > 0, o.ShinW, 1)
	W := WorldFrame()
	for _, leg := range [][3]V3{{r.HipL, r.KneeL, r.AnkL}, {r.HipR, r.KneeR, r.AnkR}} {
		hp, kn, an := leg[0], leg[1], leg[2]
		m.SetMat(MatCloth)
		m.HDLimb(hp.Add(v3(0, 0, 0.03)), kn, fwd, 0.115*tw, 0.125*tw, 0.1*tw, 0.11*tw, 0.078*tw, 0.088*tw, 0.03, o.Pants)
		m.Sphere(kn.X+0.005, kn.Y, kn.Z, 0.042*stp, 8, o.Pants.Scale(0.95))
		if o.HighBoot {
			m.SetMat(MatPaint)
			m.HDLimb(an.Add(v3(0, 0, -0.02)), lerp3(an, kn, 0.85), fwd, 0.08*stp, 0.09*stp, 0.075*stp, 0.085*stp, 0.082*stp, 0.09*stp, 0.022, o.Boot)
		} else {
			m.HDLimb(kn, an, fwd, 0.078*stp, 0.088*stp, 0.07*stp, 0.08*stp, 0.058*stp, 0.066*stp, 0.022, o.Pants)
		}
		m.SetMat(MatPaint)
		bf := W.At(an.X+0.028, an.Y, 0.038)
		m.BevelBox(bf, 0.07, 0.04, 0.036, 0.016, o.Boot, o.Boot.Scale(1.08))
		m.BevelBox(bf.At(-0.03, 0, 0.03), 0.036, 0.038, 0.03, 0.014, o.Boot, o.Boot)
		m.SetMat(MatFlat)
		m.BevelBox(bf.At(0, 0, -0.03), 0.072, 0.042, 0.007, 0.003, hs2Black, hs2Black)
	}
	if !o.NoTorso {
		m.SetMat(MatCloth)
		hs2Torso(m, hs2UpFrame(v3(0, 0, 0)), []float64{0.45, 0.52, 0.6, 0.68, 0.76, 0.81, 0.845}, [][3]float64{{0.22 * b, 0.15, 0}, {0.25 * b, 0.165, 0}, {0.235 * b, 0.155, 0.005}, {0.27 * b, 0.17, 0.012}, {0.31 * b, 0.18, 0.01}, {0.3 * b, 0.165, 0}, {0.16 * b, 0.11, -0.005}}, ternF(o.TorsoP > 0, o.TorsoP, 2.6), 14, o.Shirt)
	}
	if !o.NoArm {
		fa := o.ForeArm
		if fa == (RGB{}) {
			fa = o.Sleeve
		}
		gl := o.Glove
		if gl == (RGB{}) {
			gl = o.Skin
		}
		for _, arm := range [][3]V3{{r.ShL, r.ElL, r.HandL}, {r.ShR, r.ElR, r.HandR}} {
			sh, el, hd := arm[0], arm[1], arm[2]
			m.SetMat(MatCloth)
			m.Sphere(sh.X, sh.Y, sh.Z-0.01, 0.052*b, 8, o.Sleeve)
			m.HDLimb(sh, el, v3(0, 0, 1), 0.072, 0.075, 0.068, 0.07, 0.058, 0.06, 0.02, o.Sleeve)
			m.Sphere(el.X, el.Y, el.Z, 0.033, 8, fa)
			af := m.HDLimb(el, hd, v3(0, 0, 1), 0.058, 0.06, 0.056, 0.058, 0.045, 0.048, 0.016, fa)
			m.SetMat(ternMat(o.Glove != (RGB{}), MatPaint, MatSkin))
			m.BevelBox(Frame{hd.Add(af.X.Mul(0.022)), af.X, af.Y, af.Z}, 0.03, 0.026, 0.03, 0.012, gl, gl)
		}
	}
	if o.Head {
		hs2HeadHuman(m, r.Head, hs2HdK, o.Skin, o.Hair)
	} else {
		m.SetMat(MatSkin)
		m.LatheAxis(v3(0.008, 0, 0.83), v3(0, 0, 1), 0.07, [][2]float64{{0, 0.042}, {1, 0.038}}, 10, o.Skin, false)
	}
	return r
}

func hs2Sub(m *Mesh, xf func(V3) V3, fn func(s *Mesh)) {
	s := NewMesh()
	s.ZBuf, s.M, s.Unit = true, m.M, m.Unit
	fn(s)
	s.Transform(xf)
	m.Append(s)
	m.Begin(1)
}

func hs2At(p V3, k float64) func(V3) V3 {
	return func(q V3) V3 {
		return p.Add(q.Mul(k))
	}
}

const hs2HdK = 1.12

func hs2HeadHuman(m *Mesh, h V3, k float64, skin, hair RGB) {
	hs2Sub(m, hs2At(h, k), func(m *Mesh) {
		W := WorldFrame()
		m.SetMat(MatSkin)
		m.LatheAxis(v3(-0.008, 0, -0.1), v3(0, 0, 1), 0.07, [][2]float64{{0, 0.042}, {1, 0.038}}, 10, skin, false)
		m.LatheAxis(v3(0, 0, -0.062), v3(0, 0, 1), 0.135, [][2]float64{{0, 0.0}, {0.08, 0.034}, {0.3, 0.05}, {0.55, 0.057}, {0.8, 0.05}, {0.95, 0.03}, {1, 0}}, 12, skin, false)
		m.BevelBox(W.At(0.022, 0, -0.035), 0.03, 0.036, 0.026, 0.014, skin, skin)
		m.BevelBox(W.At(0.056, 0, -0.004).Pitch(0.25), 0.01, 0.009, 0.017, 0.005, skin.Scale(0.95), skin)
		m.BevelBox(W.At(0.046, 0, 0.022), 0.008, 0.042, 0.006, 0.003, skin.Scale(0.9), skin)
		for _, d := range []float64{-1, 1} {
			m.SetMat(MatFlat)
			m.Face(hexc(0x241a14), v3(0.053, d*0.014, 0.014), v3(0.051, d*0.032, 0.014), v3(0.049, d*0.032, 0.005), v3(0.051, d*0.014, 0.005))
			m.SetMat(MatSkin)
			m.BevelBox(W.At(-0.004, d*0.056, -0.002), 0.012, 0.006, 0.018, 0.004, skin.Scale(0.92), skin)
		}
		if hair != (RGB{}) {
			m.SetMat(MatCloth)
			m.LatheAxis(v3(-0.006, 0, 0.005), v3(0, 0, 1), 0.07, [][2]float64{{0, 0.06}, {0.4, 0.059}, {0.75, 0.045}, {1, 0}}, 12, hair, false)
		}
	})
}

func hs2Blob(m *Mesh, c V3, R, H float64, n int, col RGB) {
	m.LatheAxis(c, v3(0, 0, 1), H, [][2]float64{{0, R * 0.35}, {0.15, R * 0.85}, {0.4, R}, {0.7, R * 0.82}, {0.9, R * 0.45}, {1, 0}}, n, col, true)
}

func hs2Ring(m *Mesh, c, ax V3, r, w float64, n int, col RGB) {
	ax = ax.Norm()
	m.LatheAxis(c.Sub(ax.Mul(w/2)), ax, w, [][2]float64{{0, r}, {1, r}}, n, col, false)
}

func hs2Muzzle(m *Mesh, c *SFCtx, p V3, r float64, col RGB) {
	if c.Fight && c.Atk > 0.45 {
		m.GlowDot(col, p, r)
	}
}

func hs2Fly(c *SFCtx) bool {
	return c.Anim == 1 || c.Fight
}

func hs2Dome(m *Mesh, base, ax V3, r, h float64, n int, tip float64, col RGB) {
	prof := [][2]float64{}
	for i := 0; i <= 6; i++ {
		a := float64(i) / 6 * math.Pi / 2
		prof = append(prof, [2]float64{math.Sin(a), r * math.Cos(a) * (1 - tip*math.Sin(a)*0.3)})
	}
	prof[6][1] = 0
	m.LatheAxis(base, ax, h, prof, n, col, false)
}

var (
	hs2GunSkin    = hexc(0xd8a066)
	hs2GunBelly   = hexc(0xecc89a)
	hs2GunLeather = hexc(0x6a4528)
	hs2GunCloth   = hexc(0x7a6040)
	hs2GunBlue    = hexc(0x48b0ff)
	hs2GunShell   = hexc(0xd8d0e0)
	hs2GunCoral   = hexc(0xe07a48)
	hs2GunBubble  = hexc(0xa8e0f4)
	hs2GunPurple  = hexc(0x8a4a9a)
)

func hs2AlphaFrom(m *Mesh, n int, a float64) {
	for i := n; i < len(m.cur.F); i++ {
		m.cur.F[i].Alpha = a
	}
}

func hs2GlowFrom(m *Mesh, n int) {
	for i := n; i < len(m.cur.F); i++ {
		m.cur.F[i].Glow = true
	}
}

func hs2GunBubbleDome(m *Mesh, c V3, r, cut float64, n int, a float64) {
	m.SetMat(MatGlass)
	k := len(m.cur.F)
	var prof [][2]float64
	a0 := math.Asin(math.Max(-1, math.Min(1, cut/r)))
	for i := 0; i <= 8; i++ {
		t := a0 + (math.Pi/2-a0)*float64(i)/8
		prof = append(prof, [2]float64{(math.Sin(t) - math.Sin(a0)) / (1 - math.Sin(a0)), r * math.Cos(t)})
	}
	prof[8][1] = 0
	h := r - cut
	m.LatheAxis(c.Add(v3(0, 0, cut)), v3(0, 0, 1), h, prof, n, hs2GunBubble, false)
	hs2AlphaFrom(m, k, a)
	m.SetMat(MatFlat)
	k = len(m.cur.F)
	hs2Ring(m, c.Add(v3(0, 0, cut+0.01)), v3(0, 0, 1), r*math.Cos(a0)*1.005, 0.02, n, hexc(0xc8f4ff))
	hs2GlowFrom(m, k)
	hs2AlphaFrom(m, k, 0.7)
}

func hs2GunShellHall(m *Mesh, c V3, r, h float64, ribs int, win int, pc RGB) {
	m.SetMat(MatCeramic)
	m.LatheAxis(c, v3(0, 0, 1), h, [][2]float64{{0, r}, {0.25, r * 1.02}, {0.55, r * 0.9}, {0.8, r * 0.62}, {0.95, r * 0.28}, {1, 0}}, 20, hs2GunShell, false)
	m.SetMat(MatPaint)
	for i := 0; i < ribs; i++ {
		th := float64(i) / float64(ribs) * 2 * math.Pi
		var path []V3
		for _, q := range [][2]float64{{0.02, 1.0}, {0.25, 1.02}, {0.55, 0.9}, {0.8, 0.62}, {0.93, 0.32}} {
			rr := r * q[1] * 1.01
			path = append(path, c.Add(v3(math.Cos(th)*rr, math.Sin(th)*rr, h*q[0])))
		}
		m.TubePath(Spline(path, 2), r*0.035, r*0.02, 5, hs2GunShell.Scale(0.88))
	}
	for i := 0; i < win; i++ {
		th := (float64(i) + 0.5) / float64(win) * 2 * math.Pi
		dir := v3(math.Cos(th), math.Sin(th), 0)
		if dir.X+dir.Y < -0.5 {
			continue
		}
		p := c.Add(dir.Mul(r * 0.99)).Add(v3(0, 0, h*0.3))
		n := dir.Add(v3(0, 0, 0.1)).Norm()
		m.SetMat(MatPaint)
		m.Torus(p, n, r*0.1, r*0.022, 12, 5, hs2GunCoral)
		m.SetMat(MatFlat)
		m.LatheAxis(p.Sub(n.Mul(0.01)), n, 0.012, [][2]float64{{0, r * 0.09}, {1, r * 0.09}}, 12, hexc(0x60f0d0).Scale(0.8), true)
		hs2GlowFrom(m, len(m.cur.F)-13)
	}
	m.SetMat(MatPaint)
	hs2Ring(m, c.Add(v3(0, 0, h*0.12)), v3(0, 0, 1), r*1.015, h*0.06, 20, pc)
	m.LatheAxis(c.Add(v3(0, 0, h*0.95)), v3(0, 0, 1), h*0.2, [][2]float64{{0, r * 0.12}, {0.5, r * 0.14}, {1, 0}}, 10, hs2GunCoral, false)
}

func hs2GunStalk(m *Mesh, a, b, ctrl V3, r0, r1 float64) {
	var pts []V3
	for i := 0; i <= 6; i++ {
		t := float64(i) / 6
		p := a.Mul((1 - t) * (1 - t)).Add(ctrl.Mul(2 * (1 - t) * t)).Add(b.Mul(t * t))
		pts = append(pts, p)
	}
	m.SetMat(MatCeramic)
	m.TubePath(pts, r0, r1, 10, hs2GunCoral.Scale(0.95))
}

var (
	hs2NabCream   = hexc(0xece4cf)
	hs2NabMarble  = hexc(0xf4f0e6)
	hs2NabVerd    = hexc(0x5e9c8c)
	hs2NabGold    = hexc(0xd8aa3a)
	hs2NabGlass   = hexc(0x2a4470)
	hs2NabYellow  = hexc(0xf0c020)
	hs2NabChrome  = hexc(0xd8dee4)
	hs2NabLeather = hexc(0x6a4024)
	hs2NabTunic   = hexc(0x3866b0)
)

func hs2NabArch(m *Mesh, f Frame, x, z, w, h float64, glow bool) {
	arch := func(ww, hh, mg float64) [][2]float64 {
		pts := [][2]float64{{x - ww/2 - mg, z - mg}, {x + ww/2 + mg, z - mg}}
		for i := 0; i <= 6; i++ {
			a := float64(i) / 6 * math.Pi
			pts = append(pts, [2]float64{x + math.Cos(a)*(ww/2+mg), z + hh + math.Sin(a)*(ww/2+mg)})
		}
		return pts
	}
	m.SetMat(MatMarble)
	m.Extrude(f, arch(w, h, w*0.16), 0, 0.03, 0, hs2NabMarble, hs2NabMarble)
	m.SetMat(MatGlass)
	pts := arch(w, h, 0)
	vs := make([]V3, len(pts))
	for i, q := range pts {
		vs[i] = f.P(q[0], 0.032, q[1])
	}
	if glow {
		m.Glow(hexc(0x9ad0ff).Scale(0.75), vs...)
	} else {
		m.Face(hs2NabGlass, vs...)
	}
	m.SetMat(MatMarble)
	cz := z + (h+w/2)/2
	hw, hh := w*0.06, (h+w/2)/2
	m.Face(hs2NabMarble, f.P(x-hw, 0.036, cz-hh), f.P(x+hw, 0.036, cz-hh), f.P(x+hw, 0.036, cz+hh), f.P(x-hw, 0.036, cz+hh))
	m.SetMat(MatMetal)
	m.BevelBox(Frame{f.P(x, 0.034, z+h+w*0.6), f.X, f.Y, f.Z}, w*0.1, 0.01, w*0.1, 0, hs2NabGold, hs2NabGold)
}

func hs2NabDome(m *Mesh, c V3, r, h float64, ribs int, lantern bool, spire float64) {
	m.SetMat(MatPaint)
	hs2Dome(m, c, v3(0, 0, 1), r, h, 24, 0.12, hs2NabVerd)
	m.SetMat(MatMetal)
	hs2Ring(m, c.Add(v3(0, 0, 0.012)), v3(0, 0, 1), r*1.03, 0.04, 24, hs2NabGold)
	for i := 0; i < ribs; i++ {
		th := float64(i) / float64(ribs) * 2 * math.Pi
		var path []V3
		for k := 0; k <= 6; k++ {
			a := float64(k) / 6 * math.Pi / 2 * 0.86
			rr := r * math.Cos(a) * (1 - 0.12*math.Sin(a)*0.3) * 1.012
			path = append(path, c.Add(v3(math.Cos(th)*rr, math.Sin(th)*rr, h*math.Sin(a)*1.01)))
		}
		m.TubePath(path, r*0.028, r*0.02, 5, hs2NabGold)
	}
	top := c.Add(v3(0, 0, h*0.96))
	if lantern {
		lr := r * 0.2
		m.SetMat(MatMarble)
		m.LatheAxis(top.Add(v3(0, 0, -0.02)), v3(0, 0, 1), 0.04, [][2]float64{{0, lr * 1.3}, {1, lr * 1.2}}, 12, hs2NabMarble, false)
		for i := 0; i < 6; i++ {
			a := float64(i) / 6 * 2 * math.Pi
			p := top.Add(v3(math.Cos(a)*lr, math.Sin(a)*lr, 0.02))
			m.Tube(p, p.Add(v3(0, 0, lr*1.4)), lr*0.12, 6, hs2NabMarble)
		}
		m.SetMat(MatGlass)
		m.Glow(hexc(0xffe8a0).Scale(0.8), top.Add(v3(lr*0.7, -lr*0.4, 0.03)), top.Add(v3(lr*0.7, lr*0.4, 0.03)), top.Add(v3(lr*0.7, lr*0.4, 0.03+lr*1.2)), top.Add(v3(lr*0.7, -lr*0.4, 0.03+lr*1.2)))
		m.SetMat(MatMetal)
		top = top.Add(v3(0, 0, 0.02+lr*1.4))
		hs2Dome(m, top, v3(0, 0, 1), lr*1.35, lr*1.1, 12, 0.2, hs2NabGold)
		top = top.Add(v3(0, 0, lr*1.0))
	}
	if spire > 0 {
		m.SetMat(MatMetal)
		m.LatheAxis(top, v3(0, 0, 1), spire, [][2]float64{{0, r * 0.06}, {0.12, r * 0.09}, {0.2, r * 0.04}, {0.45, r * 0.05}, {0.5, r * 0.025}, {1, 0}}, 8, hs2NabGold, false)
	}
}

var (
	hs2YamFur    = hexc(0x7a5636)
	hs2YamFurL   = hexc(0x9a7450)
	hs2YamFurD   = hexc(0x4e3420)
	hs2YamWood   = hexc(0x7a5432)
	hs2YamWoodD  = hexc(0x553820)
	hs2YamBark   = hexc(0x5e4630)
	hs2YamLeaf   = hexc(0x4e6e3a)
	hs2YamMetal  = hexc(0x8a8a80)
	hs2YamSilver = hexc(0xbcc0c4)
	hs2YamLamp   = hexc(0xffa040)
	hs2YamLeath  = hexc(0x5a3a20)
)

func hs2RegBrz() {
	sfHDAdd("bronzex", []string{"brz_trooper", "brz_destroyer", "brz_air_cruiser"}, BTownCenter, BBarracks)
	hs2Units([]string{"brz_trooper_recruit", "brz_trooper", "brz_heavy_trooper", "brz_repeater_trooper"}, hs2ZnMerc)
	hs2Units([]string{"brz_destroyer", "brz_destroyer_heavy"}, hs2ZnMZ8)
	hs2Units([]string{"brz_air_cruiser"}, hs2ZnAggressor)
	pvHDBld["bronzex"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		switch k {
		case BTownCenter:
			hs2ZnHQ(m, c)
			return true
		case BBarracks:
			hs2ZnBarracks(m, c)
			return true
		}
		return false
	}
}

var (
	hs2ZnGreen = hexc(0x4e5c42)
	hs2ZnBlack = hexc(0x2a2c28)
	hs2ZnBrass = hexc(0xb08d3c)
	hs2ZnGlow  = hexc(0xff8a2a)
	hs2ZnSkin  = hexc(0xd2a888)
	hs2ZnRust  = hexc(0x7a4a2a)
	hs2ZnSteel = hexc(0x6a6e66)
)

func hs2ZnHook(m *Mesh, p, n V3, r float64, col RGB) {
	n = n.Norm()
	u := v3(0, 0, 1).Cross(n).Norm()
	v := n.Cross(u)
	m.SetMat(MatMetal)
	m.LatheAxis(p, n, 0.01, [][2]float64{{0, r * 1.15}, {1, r * 1.1}}, 14, hs2ZnBlack, true)
	m.SetMat(MatFlat)
	stpDHook(m, p.Add(n.Mul(0.012)), u, v, r, col)
	stpDHook(m, p.Add(n.Mul(0.012)), u.Mul(-1), v, r*0.8, col.Scale(0.9))
}

func hs2ZnRivets(m *Mesh, a, b, n V3, sp, r float64, col RGB) {
	k := int(b.Sub(a).Len() / sp)
	for i := 0; i <= k; i++ {
		m.Stud(lerp3(a, b, float64(i)/math.Max(1, float64(k))), n, r, r*0.7, col)
	}
}

func hs2ZnMerc(m *Mesh, c *SFCtx) {
	m.ZBuf = true
	t := c.Tier
	pose := 0
	if t == 0 {
		pose = 1
	} else if t >= 3 {
		pose = 4
	}
	cloth := hexc(0x4a3e30)
	o := hs2HumOpt{Bulk: 1 + 0.03*float64(min(t, 2)), Pose: pose, Skin: hs2ZnSkin, Shirt: cloth, Sleeve: cloth.Scale(0.95), Pants: hexc(0x2e2a24), Boot: hexc(0x1e1c18), Glove: hexc(0x24221e), HighBoot: true, Head: true, ForeArm: hs2ZnGreen.Scale(0.9)}
	r := hs2Human(m, c, o)
	b := o.Bulk
	W := WorldFrame()
	arm := hs2ZnGreen.Scale(1.15)
	m.SetMat(MatCloth)
	hs2Torso(m, hs2UpFrame(v3(0, 0, 0)), []float64{0.44, 0.5, 0.53}, [][3]float64{{0.27 * b, 0.19, 0}, {0.262 * b, 0.178, 0.002}, {0.255 * b, 0.172, 0.003}}, 3, 14, c.PC)
	m.SetMat(MatPaint)
	for _, y := range []float64{-0.09, -0.03, 0.05} {
		m.BevelBox(W.At(0.09, y*b, 0.48), 0.015, 0.024, 0.026, 0.006, hs2ZnBlack.Scale(1.4), hs2ZnBlack.Scale(1.6))
	}
	hs2Ring(m, lerp3(r.ShR, r.ElR, 0.5), r.ElR.Sub(r.ShR), 0.04, 0.03, 10, c.PC)
	if t >= 1 {
		m.SetMat(MatPaint)
		hs2Torso(m, hs2UpFrame(v3(0, 0, 0)), []float64{0.6, 0.68, 0.76, 0.8}, [][3]float64{{0.26 * b, 0.19, 0.012}, {0.29 * b, 0.195, 0.016}, {0.325 * b, 0.195, 0.012}, {0.3 * b, 0.18, 0.005}}, 4, 14, arm)
		m.BevelBox(W.At(0.105, 0.04, 0.7).Yaw(0.2), 0.012, 0.06, 0.05, 0.006, hs2ZnRust, hs2ZnRust.Scale(1.1))
		hs2ZnRivets(m, v3(0.108, -0.1, 0.77), v3(0.108, 0.1, 0.77), v3(1, 0, 0), 0.04, 0.007, hs2ZnBrass)
	}
	for _, d := range []float64{-1, 1} {
		if t < 1 || (t == 1 && d > 0) {
			continue
		}
		sh := r.ShR
		if d > 0 {
			sh = r.ShL
		}
		ax := v3(0, d*0.6, 1).Norm()
		m.SetMat(MatPaint)
		hs2Dome(m, sh.Add(v3(0, -d*0.005, -0.005)), ax, 0.075, 0.05, 12, 0, arm.Scale(0.95))
		m.SetMat(MatMetal)
		hs2Ring(m, sh.Add(ax.Mul(0.004)), ax, 0.076, 0.012, 12, hs2ZnBrass)
	}
	h := r.Head
	if t == 0 {
		hs2Sub(m, hs2At(h, hs2HdK), func(s *Mesh) {
			s.SetMat(MatCloth)
			s.LatheAxis(v3(-0.008, 0, 0.0), v3(0, 0, 1), 0.07, [][2]float64{{0, 0.062}, {0.5, 0.058}, {1, 0}}, 12, hexc(0x6a3020), false)
			s.BevelBox(WorldFrame().At(-0.06, 0, -0.03).Pitch(0.3), 0.01, 0.04, 0.04, 0.005, hexc(0x6a3020), hexc(0x6a3020))
		})
	} else {
		hs2Sub(m, hs2At(h, hs2HdK), func(s *Mesh) {
			Wf := WorldFrame()
			s.SetMat(MatPaint)
			s.LatheAxis(v3(-0.004, 0, -0.07), v3(0, 0, 1), 0.15, [][2]float64{{0, 0.056}, {0.3, 0.064}, {0.6, 0.066}, {0.85, 0.054}, {1, 0}}, 14, arm, false)
			s.BevelBox(Wf.At(0.045, 0, -0.03), 0.026, 0.045, 0.035, 0.012, arm.Scale(0.9), arm)
			s.SetMat(MatFlat)
			s.Glow(hs2ZnGlow.Scale(0.85), v3(0.066, -0.045, 0.012), v3(0.066, 0.045, 0.012), v3(0.062, 0.045, 0.032), v3(0.062, -0.045, 0.032))
			s.BevelBox(Wf.At(0.065, 0, 0.022), 0.004, 0.05, 0.016, 0.002, hs2ZnBlack, hs2ZnBlack)
			for _, y := range []float64{-0.016, 0, 0.016} {
				s.Groove(v3(0.072, y, -0.02), v3(0.072, y, -0.045), v3(1, 0, 0), 0.004, hs2ZnBlack)
			}
			s.SetMat(MatMetal)
			s.Tube(v3(-0.02, -0.06, 0.03), v3(-0.04, -0.07, 0.13), 0.004, 4, hs2Steel)
		})
	}
	switch {
	case t == 0:
		f := WorldFrame().At(r.HandR.X+0.02, r.HandR.Y, r.HandR.Z+0.01)
		m.SetMat(MatMetal)
		m.BevelBox(f.At(0.0, 0, -0.035).Pitch(-0.25), 0.014, 0.011, 0.034, 0.005, hs2Gun, hs2Gun)
		m.BevelBox(f.At(0.04, 0, 0.012), 0.06, 0.014, 0.02, 0.006, hs2ZnSteel, hs2ZnSteel.Scale(1.2))
		m.Tube(f.P(0.09, 0, 0.012), f.P(0.15, 0, 0.012), 0.009, 8, hs2Gun)
		hs2Muzzle(m, c, f.P(0.18, 0, 0.012), 0.035, hexc(0xff7a30))
	case t <= 2:
		f := FrameAlong(r.HandR.Add(v3(-0.05, 0, 0.01)), r.HandL.Add(v3(0.05, 0, 0.01)), v3(0, 0, 1))
		L := 0.32 + 0.06*float64(t-1)
		m.SetMat(MatMetal)
		m.BevelBox(f.At(0.07, 0, 0.012), 0.11, 0.018, 0.024, 0.006, hs2Gun, hs2Gun.Scale(1.3))
		m.BevelBox(f.At(0.04, 0, -0.03).Pitch(-0.2), 0.012, 0.012, 0.03, 0.004, hs2Gun, hs2Gun)
		m.BevelBox(f.At(0.1, 0, -0.03), 0.012, 0.01, 0.03, 0.004, hs2ZnBrass.Scale(0.8), hs2ZnBrass)
		m.LatheAxis(f.P(0.17, 0, 0.016), f.X, L-0.1, [][2]float64{{0, 0.018}, {0.7, 0.016}, {1, 0.012}}, 10, hs2ZnSteel.Scale(0.8), true)
		m.BevelBox(f.At(-0.08, 0, 0.0), 0.05, 0.01, 0.02, 0.004, hs2Gun, hs2Gun)
		m.Tube(f.P(0.0, 0, 0.05), f.P(0.12, 0, 0.05), 0.01, 8, hexc(0x3a3a3a))
		hs2Muzzle(m, c, f.P(0.1+L, 0, 0.016), 0.04, hexc(0xff7a30))
	default:
		f := FrameAlong(r.HandR.Add(v3(-0.04, 0, 0)), r.HandL.Add(v3(0.1, 0, 0.02)), v3(0, 0, 1))
		m.SetMat(MatMetal)
		m.BevelBox(f.At(0.08, 0, 0.0), 0.13, 0.03, 0.035, 0.01, hs2Gun, hexc(0x46464c))
		m.LatheAxis(f.P(0.2, 0, 0.004), f.X, 0.16, [][2]float64{{0, 0.022}, {1, 0.018}}, 10, hs2ZnSteel, true)
		m.SetMat(MatFlat)
		for i := 0; i < 4; i++ {
			k := len(m.cur.F)
			hs2Ring(m, f.P(0.22+float64(i)*0.035, 0, 0.004), f.X, 0.03, 0.014, 10, hs2ZnGlow)
			hs2GlowFrom(m, k)
		}
		m.SetMat(MatPaint)
		m.BevelBox(W.At(-0.14, 0, 0.66), 0.045, 0.1, 0.11, 0.02, hs2ZnGreen.Scale(0.9), hs2ZnGreen)
		m.SetMat(MatFlat)
		m.Glow(hs2ZnGlow, v3(-0.187, -0.06, 0.6), v3(-0.187, 0.06, 0.6), v3(-0.187, 0.06, 0.62), v3(-0.187, -0.06, 0.62))
		m.TubePath(Spline([]V3{v3(-0.16, -0.08, 0.57), v3(-0.08, -0.17, 0.5), f.P(0.0, -0.02, -0.02)}, 4), 0.008, 0.008, 6, hs2Black)
		hs2Muzzle(m, c, f.P(0.4, 0, 0.004), 0.05, hs2ZnGlow)
	}
	hs2Scale(m, stpBH(c))
}

func hs2ZnMZ8(m *Mesh, c *SFCtx) {
	m.ZBuf = true
	W := WorldFrame()
	gr, gd := hs2ZnGreen.Scale(1.05), hs2ZnGreen.Scale(0.72)
	z0 := 0.2
	t := c.Tier
	m.SetMat(MatFlat)
	m.Glow(hs2ZnGlow.Scale(0.45), v3(-0.75, -0.42, 0.07), v3(0.75, -0.42, 0.07), v3(0.75, 0.42, 0.07), v3(-0.75, 0.42, 0.07))
	m.SetMat(MatPaint)
	hull := [][2]float64{{-0.95, 0.02}, {0.7, 0.02}, {0.95, 0.14}, {0.95, 0.2}, {0.55, 0.32}, {-0.75, 0.34}, {-0.95, 0.26}}
	m.Extrude(Frame{v3(0, 0, z0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, hull, -0.42, 0.42, 0.03, gr, gr.Scale(1.04))
	for _, d := range []float64{-1, 1} {
		pa, pb := d*0.4, d*0.52
		if d < 0 {
			pa, pb = pb, pa
		}
		sp := [][2]float64{{-0.9, -0.02}, {0.75, -0.02}, {0.88, 0.08}, {0.75, 0.14}, {-0.85, 0.14}, {-0.92, 0.08}}
		m.Extrude(Frame{v3(0, 0, z0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, sp, pa, pb, 0.02, gd, gr)
		m.Face(c.PC, v3(-0.75, d*0.5205, z0+0.05), v3(0.65, d*0.5205, z0+0.05), v3(0.65, d*0.5205, z0+0.1), v3(-0.75, d*0.5205, z0+0.1))
		hs2ZnRivets(m, v3(-0.8, d*0.522, z0+0.025), v3(0.7, d*0.522, z0+0.025), v3(0, d, 0), 0.1, 0.012, hs2ZnBrass)
		m.SetMat(MatScrap)
		m.BevelBox(W.At(-0.3, d*0.425, z0+0.24), 0.18, 0.012, 0.07, 0.006, hs2ZnRust, hs2ZnRust)
		m.SetMat(MatPaint)
	}
	for _, x := range []float64{-0.45, 0.0, 0.4} {
		m.Groove(v3(x, -0.4, z0+0.341), v3(x, 0.4, z0+0.341), v3(0, 0, 1), 0.01, gd)
	}
	m.SetMat(MatGrate)
	m.Face(hexc(0x22241e), v3(-0.88, -0.25, z0+0.343), v3(-0.6, -0.25, z0+0.343), v3(-0.6, 0.25, z0+0.343), v3(-0.88, 0.25, z0+0.343))
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		b := v3(-0.8, d*0.33, z0+0.32)
		m.Tube(b, b.Add(v3(-0.05, 0, 0.18)), 0.035, 8, hs2ZnSteel.Scale(0.7))
		m.GlowDot(hs2ZnGlow, b.Add(v3(-0.05, 0, 0.19)), 0.025)
	}
	tp := v3(-0.1, 0, z0+0.34)
	plan := [][2]float64{{-0.32, -0.26}, {0.2, -0.3}, {0.36, -0.16}, {0.36, 0.16}, {0.2, 0.3}, {-0.32, 0.26}, {-0.4, 0.12}, {-0.4, -0.12}}
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(tp.X, tp.Y, tp.Z), plan, 0, 0.17, 0.025, gr, gr.Scale(1.05))
	m.SetMat(MatMetal)
	m.ExtrudeZ(W.At(tp.X, tp.Y, tp.Z), polyInset(plan, -0.012), 0.12, 0.14, 0.004, hs2ZnBrass, hs2ZnBrass)
	m.LatheAxis(tp.Add(v3(-0.15, 0.13, 0.17)), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.07}, {1, 0.06}}, 12, gd, true)
	ys := []float64{0}
	if t >= 1 {
		ys = []float64{-0.12, 0.12}
	}
	rec := 0.0
	if c.Fight {
		rec = c.Atk * 0.05
	}
	for _, y := range ys {
		b := tp.Add(v3(0.3-rec, y, 0.09))
		bw := 0.08
		if t >= 1 {
			bw = 0.065
		}
		m.SetMat(MatPaint)
		m.BevelBox(W.At(b.X+0.04, y, b.Z), 0.1, bw+0.02, bw+0.02, 0.02, gd, gr)
		m.SetMat(MatMetal)
		m.LatheAxis(b.Add(v3(0.1, 0, 0)), v3(1, 0, 0), 0.75, [][2]float64{{0, bw}, {0.45, bw * 0.9}, {0.9, bw * 0.8}, {1, bw * 1.05}}, 12, hs2ZnSteel.Scale(0.75), true)
		m.SetMat(MatFlat)
		for i := 0; i < 4; i++ {
			k := len(m.cur.F)
			hs2Ring(m, b.Add(v3(0.2+float64(i)*0.08, 0, 0)), v3(1, 0, 0), bw*1.08, 0.035, 12, hs2ZnGlow)
			hs2GlowFrom(m, k)
		}
		m.SetMat(MatMetal)
		for _, a := range []float64{0, math.Pi / 2, math.Pi, 3 * math.Pi / 2} {
			p := b.Add(v3(0.62, math.Cos(a)*bw, math.Sin(a)*bw))
			m.BevelBox(Frame{p, v3(1, 0, 0), v3(0, math.Cos(a), math.Sin(a)), v3(0, -math.Sin(a), math.Cos(a))}, 0.08, 0.02, 0.004, 0.002, hs2ZnSteel, hs2ZnSteel)
		}
		m.SetMat(MatFlat)
		m.LatheAxis(b.Add(v3(0.851, 0, 0)), v3(1, 0, 0), 0.004, [][2]float64{{0, bw * 0.7}, {1, bw * 0.7}}, 12, hexc(0x2a1a0a), true)
		hs2Muzzle(m, c, b.Add(v3(0.92, 0, 0)), 0.1, hs2ZnGlow)
	}
	m.SetMat(MatMetal)
	m.BevelBox(W.At(0.96, 0, z0+0.12), 0.025, 0.3, 0.03, 0.01, hs2ZnBrass, hs2ZnBrass)
	for _, d := range []float64{-1, 1} {
		m.GlowDot(hexc(0xffd890), v3(0.97, d*0.22, z0+0.18), 0.025)
	}
	m.Tube(tp.Add(v3(-0.3, -0.18, 0.17)), tp.Add(v3(-0.4, -0.2, 0.7)), 0.008, 5, hs2ZnSteel)
	hs2ZnHook(m, tp.Add(v3(0.0, 0.0, 0.172)), v3(0, 0, 1), 0.07, hs2ZnBrass)
	hs2Scale(m, stpBH(c)/2.2)
}

func hs2ZnAggressor(m *Mesh, c *SFCtx) {
	m.ZBuf = true
	W := WorldFrame()
	hull := hexc(0x3e4838)
	hd := hull.Scale(0.75)
	br := hs2ZnBrass
	m.SetMat(MatPaint)
	xs := []float64{-2.45, -2.2, -1.4, -0.4, 0.6, 1.4, 1.75}
	wd := [][3]float64{{0.95, 0.66, 0}, {1.28, 0.82, 0}, {1.3, 0.78, 0.02}, {0.98, 0.6, 0.02}, {0.7, 0.46, 0.01}, {0.55, 0.36, 0}, {0.5, 0.32, 0}}
	secs := make([][][2]float64, len(xs))
	for i := range xs {
		secs[i] = secOctC(wd[i][0], wd[i][1], wd[i][0]*0.22)
		for k := range secs[i] {
			secs[i][k][1] += wd[i][2]
		}
	}
	m.LoftF(WorldFrame(), xs, secs, hull, true)
	m.Extrude(W, [][2]float64{{-2.2, -0.3}, {1.3, -0.12}, {1.1, -0.26}, {-1.9, -0.52}}, -0.12, 0.12, 0.03, hd, hd)
	for i := 0; i < 12; i++ {
		x := -2.1 + float64(i)*0.32
		w := 0.62 - 0.3*math.Max(0, (x+0.4)/2.2)
		if x < -1.4 {
			w = 0.62
		}
		zt := 0.39 - 0.18*math.Max(0, (x+0.4)/2.2)
		m.Groove(v3(x, -w*0.55, zt), v3(x, w*0.55, zt), v3(0, 0, 1), 0.012, hd)
	}
	for _, d := range []float64{-1, 1} {
		plan := [][2]float64{{-1.75, d * 0.5}, {-0.3, d * 0.4}, {-0.45, d * 0.78}, {-1.6, d * 0.86}}
		m.ExtrudeZ(W, plan, -0.08, 0.08, 0.025, hd, hull.Scale(1.04))
		m.SetMat(MatMetal)
		m.BevelBox(W.At(-1.05, d*0.82, 0.0), 0.55, 0.02, 0.05, 0.01, br, br)
		for i, x := range []float64{-1.45, -1.05, -0.65} {
			tp := v3(x, d*(0.68-0.04*float64(i)), 0.1)
			m.SetMat(MatPaint)
			m.LatheAxis(tp, v3(0, 0, 1), 0.05, [][2]float64{{0, 0.08}, {1, 0.065}}, 10, hull, true)
			m.SetMat(MatMetal)
			for _, y := range []float64{-0.022, 0.022} {
				m.Tube(tp.Add(v3(0.03, y, 0.035)), tp.Add(v3(0.24, y+d*0.03, 0.04)), 0.01, 6, hs2ZnSteel.Scale(0.7))
			}
		}
		m.SetMat(MatPaint)
	}
	hm := [][2]float64{{-0.3, -0.2}, {0.3, -0.24}, {0.42, -0.18}, {0.42, 0.18}, {0.3, 0.24}, {-0.3, 0.2}}
	m.ExtrudeZ(W.At(1.95, 0, 0), hm, -0.13, 0.13, 0.03, hull, hull.Scale(1.06))
	wing := [][2]float64{{-0.25, 0.2}, {0.35, 0.22}, {0.4, 1.0}, {0.18, 1.1}, {-0.3, 0.95}}
	for _, d := range []float64{-1, 1} {
		w := make([][2]float64, len(wing))
		for i, q := range wing {
			w[i] = [2]float64{q[0], d * q[1]}
		}
		m.ExtrudeZ(W.At(1.95, 0, 0), w, -0.11, 0.11, 0.03, hull, hull.Scale(1.06))
		gp := v3(2.2, d*0.92, 0.0)
		m.BevelBox(W.At(gp.X, gp.Y, gp.Z), 0.22, 0.14, 0.14, 0.04, hd, hull)
		m.SetMat(MatMetal)
		m.LatheAxis(gp.Add(v3(0.18, 0, 0)), v3(1, 0, 0), 0.62, [][2]float64{{0, 0.09}, {0.6, 0.075}, {1, 0.085}}, 12, hs2ZnSteel.Scale(0.75), true)
		m.SetMat(MatFlat)
		for i := 0; i < 3; i++ {
			k := len(m.cur.F)
			hs2Ring(m, gp.Add(v3(0.3+float64(i)*0.1, 0, 0)), v3(1, 0, 0), 0.095, 0.035, 12, hs2ZnGlow)
			hs2GlowFrom(m, k)
		}
		hs2Muzzle(m, c, gp.Add(v3(0.86, 0, 0)), 0.14, hs2ZnGlow)
		m.SetMat(MatPaint)
		m.Face(c.PC, v3(1.8, d*0.3, 0.111), v3(2.15, d*0.3, 0.111), v3(2.2, d*0.85, 0.111), v3(1.82, d*0.8, 0.111))
	}
	m.SetMat(MatMetal)
	m.Tube(v3(2.35, -0.85, 0.0), v3(2.35, 0.85, 0.0), 0.06, 10, hs2ZnSteel.Scale(0.8))
	hs2ZnHook(m, v3(2.38, 0, 0.13), v3(0.3, 0, 1), 0.12, br)
	for _, d := range []float64{-1, 1} {
		m.SetMat(MatMetal)
		m.BevelBox(W.At(-0.6, d*0.47, 0.12), 1.4, 0.015, 0.025, 0.008, br, br)
		m.SetMat(MatPaint)
		m.Face(c.PC, v3(-2.1, d*0.555, -0.05), v3(-1.0, d*0.5, -0.05), v3(-1.0, d*0.5, 0.05), v3(-2.1, d*0.555, 0.05))
		m.SetMat(MatFlat)
		for i := 0; i < 12; i++ {
			x := -1.7 + float64(i)*0.22
			y := d * (0.5 - 0.08*float64(i)/12 + 0.003)
			m.Glow(hexc(0xffc070).Scale(0.8), v3(x, y, -0.02), v3(x+0.08, y, -0.02), v3(x+0.08, y, 0.0), v3(x, y, 0.0))
		}
	}
	m.SetMat(MatPaint)
	for i, x := range []float64{0.9, 0.3, -0.3} {
		tz := 0.3 - 0.04*float64(i)
		if x < 0 {
			tz = 0.36
		}
		tf := W.At(x, 0, tz)
		m.LatheAxis(tf.P(0, 0, -0.06), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.13}, {1, 0.11}}, 12, hd, true)
		m.BevelBox(tf.At(0.03, 0, 0.05), 0.09, 0.08, 0.04, 0.015, hull, hull.Scale(1.06))
		m.SetMat(MatMetal)
		for _, y := range []float64{-0.035, 0.035} {
			m.Tube(tf.P(0.1, y, 0.05), tf.P(0.38, y, 0.06), 0.016, 6, hs2ZnSteel.Scale(0.7))
		}
		m.SetMat(MatPaint)
	}
	m.BevelBox(W.At(-1.4, 0, 0.44), 0.85, 0.44, 0.08, 0.03, hull, hull.Scale(1.05))
	m.BevelBox(W.At(-1.6, 0, 0.58), 0.55, 0.32, 0.07, 0.025, hull, hull.Scale(1.05))
	for _, d := range []float64{-1, 1} {
		m.SetMat(MatFlat)
		for i := 0; i < 6; i++ {
			x := -2.0 + float64(i)*0.16
			m.Glow(hexc(0xffc070).Scale(0.75), v3(x, d*0.443, 0.43), v3(x+0.07, d*0.443, 0.43), v3(x+0.07, d*0.443, 0.46), v3(x, d*0.443, 0.46))
		}
		m.SetMat(MatPaint)
	}
	bt := W.At(-1.75, 0, 0.62)
	m.ExtrudeZ(bt, [][2]float64{{-0.2, -0.16}, {0.12, -0.18}, {0.22, -0.08}, {0.22, 0.08}, {0.12, 0.18}, {-0.2, 0.16}}, 0, 0.42, 0.025, hull, hull.Scale(1.05))
	m.ExtrudeZ(bt.At(0.02, 0, 0.42), [][2]float64{{-0.12, -0.3}, {0.16, -0.32}, {0.24, -0.2}, {0.24, 0.2}, {0.16, 0.32}, {-0.12, 0.3}}, 0, 0.1, 0.02, hd, hull)
	m.SetMat(MatFlat)
	m.Glow(hexc(0xffc070), bt.P(0.245, -0.18, 0.46), bt.P(0.245, 0.18, 0.46), bt.P(0.245, 0.18, 0.49), bt.P(0.245, -0.18, 0.49))
	m.SetMat(MatMetal)
	m.Tube(bt.P(-0.08, 0.1, 0.52), bt.P(-0.12, 0.1, 0.95), 0.012, 5, hs2ZnSteel)
	m.Tube(bt.P(-0.06, -0.12, 0.52), bt.P(-0.08, -0.12, 0.78), 0.01, 5, hs2ZnSteel)
	m.LatheAxis(bt.P(0.05, -0.15, 0.52), v3(0.4, -0.3, 1).Norm(), 0.06, [][2]float64{{0, 0.02}, {1, 0.12}}, 12, hexc(0xb0b0a8), true)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(-2.5, 0, 0.0), 0.1, 0.6, 0.42, 0.05, hd, hull)
	fly := hs2Fly(c)
	for _, q := range [][2]float64{{-0.33, 0.18}, {0.33, 0.18}, {-0.33, -0.18}, {0.33, -0.18}, {0, 0}} {
		e := v3(-2.6, q[0], q[1])
		r := 0.15
		if q[0] == 0 {
			r = 0.2
		}
		m.SetMat(MatMetal)
		m.LatheAxis(e, v3(-1, 0, 0), 0.14, [][2]float64{{0, r * 0.9}, {0.5, r}, {1, r * 1.05}}, 14, hs2ZnSteel.Scale(0.6), false)
		m.SetMat(MatFlat)
		k := len(m.cur.F)
		m.LatheAxis(e.Add(v3(-0.13, 0, 0)), v3(-1, 0, 0), 0.004, [][2]float64{{0, r * 0.85}, {1, r * 0.85}}, 14, hs2ZnGlow.Scale(ternF(fly, 1, 0.55)), true)
		hs2GlowFrom(m, k)
		if fly {
			m.GlowDot(hs2ZnGlow, e.Add(v3(-0.25, 0, 0)), r*0.9)
		}
	}
	hs2Scale(m, stpBH(c)/5)
}

func hs2ZnBox(m *Mesh, c V3, hx, hy, h float64, col RGB, seed int) {
	W := WorldFrame()
	m.SetMat(MatPaint)
	m.BevelBox(W.At(c.X, c.Y, c.Z+h/2), hx, hy, h/2, 0.03, col, col.Scale(1.05))
	for _, f := range []Frame{{v3(c.X+hx, c.Y, c.Z), v3(0, -1, 0), v3(1, 0, 0), v3(0, 0, 1)}, {v3(c.X, c.Y+hy, c.Z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}} {
		half := hx
		if f.X.X == 0 {
			half = hy
		}
		for _, z := range []float64{h * 0.35, h * 0.7} {
			m.Groove(f.P(-half+0.04, 0.002, z), f.P(half-0.04, 0.002, z), f.Y, 0.012, col.Scale(0.6))
		}
		n := int(half / 0.35)
		for i := 1; i <= n; i++ {
			x := -half + float64(i)*2*half/float64(n+1)
			m.Groove(f.P(x, 0.002, 0.04), f.P(x, 0.002, h-0.04), f.Y, 0.01, col.Scale(0.62))
		}
		k := float64(seed%5) * 0.13
		m.SetMat(MatScrap)
		m.BevelBox(Frame{f.P(-half*0.4+k, 0.012, h*0.52), f.X, f.Y, f.Z}, 0.16, 0.01, 0.12, 0.005, hs2ZnRust, hs2ZnRust.Scale(1.1))
		m.SetMat(MatPaint)
		hs2ZnRivets(m, f.P(-half+0.06, 0.004, h-0.06), f.P(half-0.06, 0.004, h-0.06), f.Y, 0.12, 0.012, hs2ZnBrass.Scale(0.8))
	}
}

func hs2ZnWindow(m *Mesh, f Frame, x, z, w, h float64, lit bool) {
	m.SetMat(MatMetal)
	m.BevelBox(Frame{f.P(x, 0.01, z), f.X, f.Y, f.Z}, w/2+0.025, 0.012, h/2+0.025, 0.006, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.5))
	m.SetMat(MatGrate)
	col := hexc(0x1e2018)
	if lit {
		m.Glow(hexc(0x9aff70).Scale(0.55), f.P(x-w/2, 0.023, z-h/2), f.P(x+w/2, 0.023, z-h/2), f.P(x+w/2, 0.023, z+h/2), f.P(x-w/2, 0.023, z+h/2))
	} else {
		m.Face(col, f.P(x-w/2, 0.023, z-h/2), f.P(x+w/2, 0.023, z-h/2), f.P(x+w/2, 0.023, z+h/2), f.P(x-w/2, 0.023, z+h/2))
	}
	m.SetMat(MatMetal)
	for i := 1; i < 3; i++ {
		xx := x - w/2 + w*float64(i)/3
		m.Groove(f.P(xx, 0.025, z-h/2), f.P(xx, 0.025, z+h/2), f.Y, 0.006, hs2ZnSteel)
	}
}

func hs2ZnPipes(m *Mesh, a, b, side V3, n int, r float64) {
	m.SetMat(MatMetal)
	for i := 0; i < n; i++ {
		o := side.Mul((float64(i) - float64(n-1)/2) * r * 2.4)
		col := hs2ZnSteel.Scale(0.8 + 0.1*float64(i%3))
		if i%3 == 1 {
			col = hs2ZnBrass.Scale(0.85)
		}
		m.Tube(a.Add(o), b.Add(o), r, 8, col)
		hs2Ring(m, lerp3(a, b, 0.5).Add(o), b.Sub(a), r*1.25, r*0.8, 8, hs2ZnBlack.Scale(1.3))
	}
}

func hs2ZnContainers(m *Mesh, p, dir V3, cols []RGB) {
	f := Frame{p, dir, v3(-dir.Y, dir.X, 0), v3(0, 0, 1)}
	for i, q := range [][3]float64{{0, 0, 0}, {0, 0.28, 0}, {0.02, 0.12, 0.26}} {
		col := cols[i%len(cols)]
		ff := f.At(q[0], q[1], q[2]+0.13)
		m.SetMat(MatPaint)
		m.BevelBox(ff, 0.3, 0.13, 0.13, 0.015, col, col.Scale(1.06))
		for k := -2; k <= 2; k++ {
			m.Groove(ff.P(float64(k)*0.1, -0.131, -0.11), ff.P(float64(k)*0.1, -0.131, 0.11), f.Y.Mul(-1), 0.008, col.Scale(0.65))
			m.Groove(ff.P(float64(k)*0.1, 0.131, -0.11), ff.P(float64(k)*0.1, 0.131, 0.11), f.Y, 0.008, col.Scale(0.65))
		}
	}
}

func hs2ZnHQ(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	age := float64(c.Age)
	W := WorldFrame()
	gr := hs2ZnGreen
	m.SetMat(MatScrap)
	m.BevelBox(W.At(s/2, s/2, 0.05), s*0.48, s*0.48, 0.05, 0.02, hs2ZnRust.Scale(0.8), hs2ZnRust.Scale(0.95))
	m.SetMat(MatGrate)
	m.Face(hexc(0x2a2a24), v3(s*0.55, s*0.9, 0.101), v3(s*0.95, s*0.9, 0.101), v3(s*0.95, s*0.97, 0.101), v3(s*0.55, s*0.97, 0.101))
	zb := 0.1
	H := 1.45 + 0.12*age
	mc := v3(s*0.45, s*0.45, zb)
	hs2ZnBox(m, mc, 0.85, 0.85, H, gr, 1)
	wings := [][4]float64{{s * 0.82, s * 0.38, 0.32, 0.6}, {s * 0.38, s * 0.82, 0.6, 0.32}}
	for i, w := range wings {
		hs2ZnBox(m, v3(w[0], w[1], zb), w[2], w[3], 0.85+0.06*age, gr.Scale(0.92), 3+i)
	}
	m.SetMat(MatPaint)
	rf := Frame{v3(mc.X, mc.Y, zb+H), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.Extrude(rf, [][2]float64{{-0.9, 0}, {0.9, 0}, {0.9, 0.12}, {-0.3, 0.55}, {-0.9, 0.55}}, -0.9, 0.9, 0.02, gr.Scale(0.8), gr.Scale(0.9))
	hs2ZnPipes(m, rf.P(0.75, -0.6, 0.2), rf.P(-0.4, -0.6, 0.62), v3(0, 1, 0), 4, 0.035)
	hs2ZnPipes(m, rf.P(0.8, 0.55, 0.16), rf.P(0.05, 0.55, 0.45), v3(0, 1, 0), 3, 0.03)
	nst := 2 + c.Age/2
	for i := 0; i < nst; i++ {
		p := rf.P(-0.65+float64(i)*0.3, -0.2+0.25*float64(i%2), 0.55)
		h := 0.6 + 0.15*float64(i%2) + 0.08*age
		m.SetMat(MatMetal)
		m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, 0.1}, {0.8, 0.085}, {1, 0.095}}, 12, hs2ZnSteel.Scale(0.7), false)
		hs2Ring(m, p.Add(v3(0, 0, h*0.5)), v3(0, 0, 1), 0.092, 0.05, 12, hs2ZnBrass.Scale(0.8))
		m.SetMat(MatFlat)
		m.GlowDot(hs2ZnGlow, p.Add(v3(0, 0, h+0.01)), 0.06)
	}
	m.SetMat(MatMetal)
	for i := 0; i < 3+c.Age; i++ {
		p := rf.P(-0.75+0.1*float64(i), 0.65-0.08*float64(i), 0.55)
		h := 0.5 + 0.18*float64(i%3) + 0.1*age
		m.Tube(p, p.Add(v3(0.02*float64(i%2), 0, h)), 0.012, 5, hs2ZnSteel)
		if i%2 == 0 {
			m.Tube(p.Add(v3(-0.08, 0, h*0.7)), p.Add(v3(0.08, 0, h*0.7)), 0.008, 4, hs2ZnSteel)
		}
		m.GlowDot(hexc(0xff3020), p.Add(v3(0.02*float64(i%2), 0, h+0.01)), 0.02)
	}
	m.LatheAxis(rf.P(-0.4, 0.3, 0.6), v3(0.5, 0.5, 0.7).Norm(), 0.07, [][2]float64{{0, 0.02}, {1, 0.16}}, 14, hexc(0xa8a8a0), true)
	fy := Frame{v3(0, mc.Y+0.85, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	dx := mc.X - 0.05
	m.SetMat(MatMetal)
	m.BevelBox(Frame{fy.P(dx, 0.03, zb+0.42), fy.X, fy.Y, fy.Z}, 0.42, 0.03, 0.42, 0.015, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.4))
	for i := 0; i < 5; i++ {
		z := zb + 0.1 + float64(i)*0.15
		m.Groove(fy.P(dx-0.36, 0.062, z), fy.P(dx+0.36, 0.062, z), fy.Y, 0.012, hs2ZnBlack)
	}
	m.SetMat(MatFlat)
	for i := 0; i < 8; i++ {
		x := dx - 0.42 + float64(i)*0.105
		col := hexc(0xe0a020)
		if i%2 == 1 {
			col = hexc(0x1a1a1a)
		}
		m.Face(col, fy.P(x, 0.065, zb+0.86), fy.P(x+0.105, 0.065, zb+0.86), fy.P(x+0.07, 0.065, zb+0.92), fy.P(x-0.035, 0.065, zb+0.92))
	}
	m.GlowDot(hs2ZnGlow, fy.P(dx-0.5, 0.07, zb+0.9), 0.04)
	m.GlowDot(hs2ZnGlow, fy.P(dx+0.5, 0.07, zb+0.9), 0.04)
	hs2ZnHook(m, fy.P(dx, 0.02, zb+1.18), v3(0, 1, 0), 0.17, hs2ZnBrass)
	m.SetMat(MatCloth)
	for _, x := range []float64{dx - 0.62, dx + 0.62} {
		p := fy.P(x, 0.03, zb+H-0.05)
		m.Face(c.PC, p.Add(v3(-0.1, 0, 0)), p.Add(v3(0.1, 0, 0)), p.Add(v3(0.1, 0, -0.45)), p.Add(v3(0, 0, -0.52)), p.Add(v3(-0.1, 0, -0.45)))
	}
	fx := Frame{v3(mc.X+0.85, 0, 0), v3(0, -1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	lit := c.Age >= 2
	for _, y := range []float64{-(mc.Y - 0.45), -(mc.Y + 0.45)} {
		hs2ZnWindow(m, fx, y, zb+H*0.72, 0.28, 0.2, lit)
	}
	for i, w := range wings {
		var f Frame
		var xs []float64
		if i == 0 {
			f = Frame{v3(w[0]+w[2], 0, 0), v3(0, -1, 0), v3(1, 0, 0), v3(0, 0, 1)}
			xs = []float64{-(w[1] - 0.3), -(w[1] + 0.3)}
		} else {
			f = Frame{v3(0, w[1]+w[3], 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
			xs = []float64{w[0] - 0.3, w[0] + 0.3}
		}
		for _, x := range xs {
			hs2ZnWindow(m, f, x, zb+0.5, 0.24, 0.18, lit)
		}
	}
	m.SetMat(MatFlat)
	m.Glow(hs2ZnGlow.Scale(0.8), fy.P(mc.X-0.8, 0.012, zb+H-0.2), fy.P(mc.X+0.8, 0.012, zb+H-0.2), fy.P(mc.X+0.8, 0.012, zb+H-0.17), fy.P(mc.X-0.8, 0.012, zb+H-0.17))
	m.Glow(hs2ZnGlow.Scale(0.8), fx.P(-(mc.Y-0.8), 0.012, zb+H-0.2), fx.P(-(mc.Y+0.8), 0.012, zb+H-0.2), fx.P(-(mc.Y+0.8), 0.012, zb+H-0.17), fx.P(-(mc.Y-0.8), 0.012, zb+H-0.17))
	hs2ZnContainers(m, v3(s*0.86, s*0.86, zb), v3(1, -1, 0).Norm(), []RGB{hexc(0x7a3a24), hexc(0x3a4a5a), hexc(0x8a7a3a)})
	m.SetMat(MatMetal)
	m.LatheAxis(v3(s*0.12, s*0.88, zb), v3(0, 0, 1), 0.5, [][2]float64{{0, 0.16}, {0.1, 0.18}, {0.9, 0.18}, {1, 0.12}}, 14, hs2ZnSteel.Scale(0.85), true)
	hs2Ring(m, v3(s*0.12, s*0.88, zb+0.3), v3(0, 0, 1), 0.185, 0.04, 14, hs2ZnBrass.Scale(0.8))
}

func hs2ZnBarracks(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	age := float64(c.Age)
	W := WorldFrame()
	gr := hs2ZnGreen
	m.SetMat(MatScrap)
	m.BevelBox(W.At(s/2, s/2, 0.04), s*0.48, s*0.48, 0.04, 0.02, hs2ZnRust.Scale(0.8), hs2ZnRust.Scale(0.95))
	zb := 0.08
	H := 1.05 + 0.08*age
	bc := v3(s*0.47, s*0.42, zb)
	hx, hy := 1.05, 0.72
	hs2ZnBox(m, bc, hx, hy, H, gr, 7)
	rf := Frame{v3(bc.X, bc.Y, zb+H), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.SetMat(MatPaint)
	m.Extrude(Frame{rf.O, rf.Y, rf.X.Mul(-1), rf.Z}, [][2]float64{{-hy - 0.04, 0}, {hy + 0.04, 0}, {hy + 0.04, 0.1}, {-0.1, 0.38}, {-hy - 0.04, 0.38}}, -hx-0.04, hx+0.04, 0.02, gr.Scale(0.8), gr.Scale(0.9))
	hs2ZnPipes(m, rf.P(-0.9, 0.6, 0.12), rf.P(0.9, 0.6, 0.12), v3(0, 0, 1), 2, 0.035)
	hs2ZnPipes(m, rf.P(-0.85, -0.35, 0.38), rf.P(0.6, -0.35, 0.38), v3(0, 1, 0), 3, 0.03)
	m.SetMat(MatMetal)
	for i := 0; i < 2+c.Age; i++ {
		p := rf.P(-0.8+0.35*float64(i), -0.5, 0.38)
		h := 0.45 + 0.15*float64(i%2)
		m.Tube(p, p.Add(v3(0, 0, h)), 0.01, 5, hs2ZnSteel)
		m.GlowDot(hexc(0xff3020), p.Add(v3(0, 0, h+0.01)), 0.018)
	}
	m.LatheAxis(rf.P(0.75, -0.45, 0.28), v3(0, 0, 1), 0.5+0.1*age, [][2]float64{{0, 0.08}, {1, 0.07}}, 12, hs2ZnSteel.Scale(0.7), false)
	m.GlowDot(hs2ZnGlow, rf.P(0.75, -0.45, 0.8+0.1*age), 0.05)
	fy := Frame{v3(0, bc.Y+hy, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.SetMat(MatMetal)
	m.BevelBox(Frame{fy.P(bc.X+0.1, 0.025, zb+0.32), fy.X, fy.Y, fy.Z}, 0.34, 0.025, 0.32, 0.012, hs2ZnBlack.Scale(1.3), hs2ZnBlack.Scale(1.4))
	for i := 0; i < 6; i++ {
		z := zb + 0.06 + float64(i)*0.1
		m.Groove(fy.P(bc.X-0.2, 0.052, z), fy.P(bc.X+0.4, 0.052, z), fy.Y, 0.012, hs2ZnBlack)
	}
	m.GlowDot(hs2ZnGlow, fy.P(bc.X+0.1, 0.06, zb+0.7), 0.04)
	hs2ZnHook(m, fy.P(bc.X+0.1, 0.02, zb+0.88), v3(0, 1, 0), 0.13, hs2ZnBrass)
	m.SetMat(MatCloth)
	p := fy.P(bc.X-0.55, 0.025, zb+H-0.05)
	m.Face(c.PC, p.Add(v3(-0.1, 0, 0)), p.Add(v3(0.1, 0, 0)), p.Add(v3(0.1, 0, -0.42)), p.Add(v3(0, 0, -0.5)), p.Add(v3(-0.1, 0, -0.42)))
	lit := c.Age >= 2
	hs2ZnWindow(m, fy, bc.X+0.72, zb+0.72, 0.24, 0.18, lit)
	hs2ZnWindow(m, fy, bc.X-0.82, zb+0.35, 0.2, 0.16, lit)
	fx := Frame{v3(bc.X+hx, 0, 0), v3(0, -1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	for _, y := range []float64{-(bc.Y - 0.35), -(bc.Y + 0.35)} {
		hs2ZnWindow(m, fx, y, zb+0.72, 0.24, 0.18, lit)
		hs2ZnWindow(m, fx, y, zb+0.32, 0.24, 0.16, false)
	}
	m.SetMat(MatFlat)
	m.Glow(hs2ZnGlow.Scale(0.8), fy.P(bc.X-hx+0.05, 0.012, zb+H-0.14), fy.P(bc.X+hx-0.05, 0.012, zb+H-0.14), fy.P(bc.X+hx-0.05, 0.012, zb+H-0.11), fy.P(bc.X-hx+0.05, 0.012, zb+H-0.11))
	fp := v3(s*0.9, s*0.9, zb)
	m.SetMat(MatMetal)
	m.Tube(fp, fp.Add(v3(0, 0, 1.3)), 0.02, 6, hs2ZnSteel)
	m.SetMat(MatCloth)
	m.Face(c.PC, fp.Add(v3(0, 0, 1.26)), fp.Add(v3(-0.3, 0.1, 1.22)), fp.Add(v3(-0.3, 0.1, 1.02)), fp.Add(v3(0, 0, 1.05)))
	hs2ZnContainers(m, v3(s*0.2, s*0.88, zb), v3(1, 0, 0), []RGB{hexc(0x3a4a5a), hexc(0x7a3a24)})
}

var (
	hs3Gun   = hexc(0x26272a)
	hs3Steel = hexc(0x6c7076)
	hs3Black = hexc(0x121214)
	hs3Lamp  = hexc(0xfff0c8)
)

func W3() Frame {
	return WorldFrame()
}

func hs3HexWing(m *Mesh, ctr V3, side float64, R, th float64, frame, panel, pc RGB) {
	f := Frame{ctr, v3(1, 0, 0), v3(0, side, 0), v3(0, 0, 1)}
	hex := make([][2]float64, 6)
	for i := 0; i < 6; i++ {
		a := float64(i)*math.Pi/3 + math.Pi/6
		hex[i] = [2]float64{math.Cos(a) * R * 0.88, math.Sin(a) * R * 1.04}
	}
	m.SetMat(MatFlat)
	m.Extrude(f, polyInset(hex, R*0.05), -th*0.4, th*0.4, 0, panel, panel)
	m.SetMat(MatPaint)
	for i := 0; i < 6; i++ {
		j := (i + 1) % 6
		a := v3(ctr.X+hex[i][0], ctr.Y, ctr.Z+hex[i][1])
		b := v3(ctr.X+hex[j][0], ctr.Y, ctr.Z+hex[j][1])
		ff := FrameAlong(a, b, v3(0, side, 0))
		l := b.Sub(a).Len()
		m.BevelBox(ff.At(l/2, 0, 0), l/2+R*0.02, R*0.035, th, th*0.5, frame, frame)
		m.BevelBox(FrameAlong(ctr, a, v3(0, side, 0)).At(R*0.5, 0, 0), R*0.48, R*0.022, th*0.8, th*0.4, frame, frame)
		ai := v3(ctr.X+hex[i][0]*0.86, ctr.Y+side*th*0.5, ctr.Z+hex[i][1]*0.86)
		bi := v3(ctr.X+hex[j][0]*0.86, ctr.Y+side*th*0.5, ctr.Z+hex[j][1]*0.86)
		if i == 0 || i == 3 {
			m.Groove(ai, bi, v3(0, side, 0), R*0.06, pc)
		}
	}
	m.LatheAxis(ctr.Sub(v3(0, side*th*1.4, 0)), v3(0, side, 0), th*2.8, [][2]float64{{0, R * 0.16}, {1, R * 0.14}}, 12, frame, true)
}

func hs3XWing(m *Mesh, c *SFCtx, L float64, t70 bool, hull, stripe, acc RGB) {
	m.ZBuf = true
	W := W3()
	dk := hull.Scale(0.7)
	m.SetMat(MatPaint)
	if t70 {
		body := [][2]float64{{-0.45, -0.045}, {0.1, -0.05}, {0.42, -0.02}, {0.5, -0.004}, {0.5, 0.01}, {0.35, 0.03}, {0.12, 0.055}, {-0.1, 0.07}, {-0.45, 0.06}}
		m.Extrude(W, body, -0.05, 0.05, 0.012, hull, hull)
		m.Extrude(W, [][2]float64{{0.12, 0.05}, {0.35, 0.028}, {0.35, 0.036}, {0.12, 0.062}}, -0.03, 0.03, 0.006, hull.Scale(0.95), hull)
	} else {
		m.LoftF(W, []float64{-0.45, -0.1, 0.05, 0.3, 0.46, 0.5}, [][][2]float64{hs3Sec(0.11, 0.1, 0.0, 0.025), hs3Sec(0.11, 0.1, 0.0, 0.025), hs3Sec(0.09, 0.082, 0.0, 0.022), hs3Sec(0.058, 0.05, -0.008, 0.016), hs3Sec(0.034, 0.03, -0.012, 0.01), hs3Sec(0.02, 0.018, -0.012, 0.006)}, hull, true)
	}
	for _, d := range []float64{-1, 1} {
		y := d * ternF(t70, 0.051, 0.05)
		m.Groove(v3(0.05, y, ternF(t70, 0.012, 0.0)), v3(0.36, y*ternF(t70, 0.75, 0.62), ternF(t70, 0.0, -0.01)), v3(0, d, 0), 0.016, acc)
		m.Groove(v3(-0.1, y, -0.03), v3(-0.1, y, 0.04), v3(0, d, 0), 0.004, dk)
	}
	m.SetMat(MatFlat)
	can := [][2]float64{{0.17, 0.05}, {0.08, 0.09}, {-0.02, 0.095}, {-0.04, 0.07}, {0.12, 0.05}}
	if !t70 {
		can = [][2]float64{{0.15, 0.04}, {0.06, 0.08}, {-0.04, 0.085}, {-0.06, 0.05}, {0.1, 0.04}}
	}
	m.Extrude(W, can, -0.032, 0.032, 0.008, hexc(0x1a2430), hexc(0x1a2430))
	m.SetMat(MatPaint)
	cf := FrameAlong(v3(can[0][0], 0, can[0][1]), v3(can[1][0], 0, can[1][1]), v3(0, 0, 1))
	m.BevelBox(cf.At(0.05, 0, 0.003), 0.005, 0.034, 0.004, 0.002, dk, dk)
	m.BevelBox(cf.At(0.08, 0, 0.003), 0.08, 0.004, 0.004, 0.002, dk, dk)
	ad := v3(-0.12, 0, ternF(t70, 0.07, 0.05))
	m.LatheAxis(ad.Add(v3(0, 0, -0.02)), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.032}, {0.35, 0.033}, {0.6, 0.03}, {0.85, 0.02}, {1, 0.004}}, 14, hexc(0xd8dade), true)
	m.LatheAxis(ad.Add(v3(0, 0, 0.01)), v3(0, 0, 1), 0.012, [][2]float64{{0, 0.0335}, {1, 0.032}}, 14, acc, false)
	m.GlowDot(hexc(0x4080ff), ad.Add(v3(0.03, 0, 0.022)), 0.007)
	fly := c.Anim == 1 || c.Fight
	open := 0.2
	for _, d := range []float64{-1, 1} {
		for _, u := range []float64{-1, 1} {
			root := v3(-0.2, d*0.045, u*0.018+0.012)
			span := v3(0, d*math.Cos(open), u*math.Sin(open))
			wf := Frame{root, v3(1, 0, 0), span, v3(0, -d*math.Sin(open)*u, math.Cos(open))}
			if wf.Z.Z < 0 {
				wf.Z = wf.Z.Mul(-1)
			}
			plan := [][2]float64{{0.02, 0}, {-0.22, 0}, {-0.2, 0.47}, {-0.08, 0.47}}
			m.ExtrudeZ(wf, plan, -0.008, 0.008, 0.003, hull, hull)
			m.Face(stripe, wf.P(-0.075, 0.2, 0.0085), wf.P(-0.195, 0.2, 0.0085), wf.P(-0.193, 0.26, 0.0085), wf.P(-0.07, 0.26, 0.0085))
			m.Face(stripe, wf.P(-0.075, 0.2, -0.0085), wf.P(-0.195, 0.2, -0.0085), wf.P(-0.193, 0.26, -0.0085), wf.P(-0.07, 0.26, -0.0085))
			m.Groove(wf.P(-0.02, 0.05, 0.0086), wf.P(-0.16, 0.05, 0.0086), wf.Z, 0.003, dk)
			m.SetMat(MatMetal)
			tip := wf.P(-0.12, 0.475, 0)
			m.Tube(tip.Add(v3(-0.08, 0, 0)), tip.Add(v3(0.12, 0, 0)), 0.012, 10, dk)
			m.Tube(tip.Add(v3(0.12, 0, 0)), tip.Add(v3(0.42, 0, 0)), 0.006, 8, hs3Gun)
			sup := ternF(t70, 0.013, 0.01)
			m.LatheAxis(tip.Add(v3(0.38, 0, 0)), v3(1, 0, 0), 0.05, [][2]float64{{0, sup * 0.7}, {0.2, sup}, {1, sup}}, 10, hs3Gun.Scale(1.2), true)
			if c.Fight && c.Atk > 0.5 {
				m.GlowDot(hexc(0xff4030), tip.Add(v3(0.46, 0, 0)), 0.03)
			}
			m.SetMat(MatPaint)
			ep := v3(-0.2, d*0.085, u*0.05+0.012)
			if t70 {
				for _, h := range []float64{-1, 1} {
					q := ep.Add(v3(0, 0, h*0.008))
					m.LatheAxis(q.Add(v3(0.06, 0, 0)), v3(-1, 0, 0), 0.3, [][2]float64{{0, 0.034}, {0.08, 0.04}, {0.85, 0.038}, {1, 0.032}}, 14, hull.Scale(0.92), true)
				}
				m.SetMat(MatFlat)
				m.LatheAxis(ep.Add(v3(0.062, 0, 0)), v3(1, 0, 0), 0.004, [][2]float64{{0, 0.03}, {1, 0.03}}, 12, hs3Black, true)
				m.SetMat(MatPaint)
				m.Groove(ep.Add(v3(0.06, d*0.042, 0)), ep.Add(v3(-0.24, d*0.04, 0)), v3(0, d, 0), 0.01, stripe)
			} else {
				m.LatheAxis(ep.Add(v3(0.07, 0, 0)), v3(-1, 0, 0), 0.32, [][2]float64{{0, 0.036}, {0.06, 0.042}, {0.9, 0.04}, {1, 0.034}}, 14, hull.Scale(0.95), true)
				m.SetMat(MatFlat)
				m.LatheAxis(ep.Add(v3(0.072, 0, 0)), v3(1, 0, 0), 0.004, [][2]float64{{0, 0.032}, {1, 0.032}}, 12, hs3Black, true)
				m.SetMat(MatPaint)
				m.LatheAxis(ep.Add(v3(0.0, 0, 0)), v3(-1, 0, 0), 0.03, [][2]float64{{0, 0.0425}, {1, 0.0425}}, 14, dk, false)
			}
			m.SetMat(MatMetal)
			m.LatheAxis(ep.Add(v3(-0.25, 0, 0)), v3(-1, 0, 0), 0.04, [][2]float64{{0, 0.034}, {1, 0.03}}, 12, hs3Gun, true)
			if fly {
				m.GlowDot(hexc(0xff7a50), ep.Add(v3(-0.3, 0, 0)), 0.03)
			}
			m.SetMat(MatPaint)
		}
	}
	m.BevelBox(W.At(-0.44, 0, 0.012), 0.012, 0.045, 0.05, 0.006, dk, hull)
	m.Transform(func(p V3) V3 {
		return p.Mul(L)
	})
}

func hs3Sec(w, h, zc, ch float64) [][2]float64 {
	a, b := w/2, h/2
	t := a * 0.7
	return [][2]float64{{-a + ch, zc - b}, {a - ch, zc - b}, {a, zc - b + ch}, {t, zc + b - ch}, {t - ch, zc + b}, {-t + ch, zc + b}, {-t, zc + b - ch}, {-a, zc - b + ch}}
}

var (
	hs3BSArmor = hexc(0x34303a)
	hs3BSRed   = hexc(0xb8262c)
	hs3BSGold  = hexc(0xe0b040)
	hs3BSVisor = hexc(0xff3a28)
)

func hs3BSEmblem(m *Mesh, p, n V3, r float64) {
	n = n.Norm()
	u := v3(0, 0, 1).Cross(n).Norm()
	if u.Len() < 0.5 {
		u = v3(1, 0, 0)
	}
	v := n.Cross(u).Norm()
	m.SetMat(MatPaint)
	m.LatheAxis(p, n, 0.012, [][2]float64{{0, r}, {1, r * 0.96}}, 20, hs3BSGold, true)
	m.LatheAxis(p.Add(n.Mul(0.006)), n, 0.008, [][2]float64{{0, r * 0.88}, {1, r * 0.86}}, 20, hs3BSRed, true)
	c0 := p.Add(n.Mul(0.015))
	m.SetMat(MatFlat)
	for i := 0; i < 10; i++ {
		a := float64(i) * math.Pi / 5
		d := u.Mul(math.Cos(a)).Add(v.Mul(math.Sin(a)))
		e := u.Mul(-math.Sin(a)).Add(v.Mul(math.Cos(a)))
		l := ternF(i%2 == 0, 0.82, 0.62)
		m.Face(hexc(0x0e0c10), c0.Add(d.Mul(r*0.3)).Add(e.Mul(r*0.13)), c0.Add(d.Mul(r*l)).Add(e.Mul(r*0.03)), c0.Add(d.Mul(r*0.3)).Sub(e.Mul(r*0.13)))
	}
	m.LatheAxis(c0.Sub(n.Mul(0.003)), n, 0.006, [][2]float64{{0, r * 0.36}, {1, r * 0.34}}, 16, hexc(0x0e0c10), true)
	m.SetMat(MatPaint)
}

func hs3BSTier(m *Mesh, cx, cy, hx, hy, z0, h float64, wall RGB) {
	m.SetMat(MatMarble)
	hs3Batter(m, cx, cy, hx, hy, z0, z0+h, 0.05, 0.08, wall, false)
	m.SetMat(MatPaint)
	hs3Batter(m, cx, cy, hx-0.035, hy-0.035, z0+h*0.62, z0+h*0.7, 0.005, 0.075, hs3BSRed, false)
	m.SetMat(MatMarble)
	m.ExtrudeZ(W3().At(cx, cy, z0+h), secOctC(2*(hx-0.05)+0.08, 2*(hy-0.05)+0.08, 0.1), 0, 0.03, 0.01, wall, wall.Scale(1.15))
	m.SetMat(MatPaint)
	hs3Batter(m, cx, cy, hx-0.05+0.06, hy-0.05+0.06, z0+h-0.005, z0+h+0.045, 0, 0.1, hs3BSGold, false)
}

func hs3BSHQ(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	W := W3()
	a := float64(c.Age)
	g := 1 + 0.08*a
	wall := hexc(0x2e2a32)
	wall2 := hexc(0x3e3844)
	win := hexc(0xff4a30)
	pc := c.PC
	m.SetMat(MatMarble)
	m.ExtrudeZ(W.At(2, 2, 0), secOctC(3.9, 3.9, 0.4), 0, 0.12, 0.04, wall2, wall2.Scale(1.1))
	m.SetMat(MatPaint)
	hs3Batter(m, 2, 2, 1.95, 1.95, 0.07, 0.11, 0, 0.2, hs3BSGold, false)
	z := 0.13
	hs := []float64{0.55 * g, 0.48 * g, 0.42 * g}
	ws := []float64{1.45, 1.12, 0.82}
	for i := 0; i < 3; i++ {
		hs3BSTier(m, 1.9, 2, ws[i], ws[i], z, hs[i], wall)
		n := 5 - i
		for k := 0; k < n; k++ {
			s := -ws[i]*0.7 + float64(k)*ws[i]*1.4/float64(max(1, n-1))
			if i == 0 && math.Abs(s) < 0.3 {
				continue
			}
			zz := z + hs[i]*0.3
			x := 1.9 + ws[i] - 0.05*0.3 + 0.006
			y := 2 + ws[i] - 0.05*0.3 + 0.006
			m.Glow(win.Scale(0.8), v3(x, 2+s-0.05, zz), v3(x, 2+s+0.05, zz), v3(x-0.003, 2+s+0.05, zz+0.16), v3(x-0.003, 2+s, zz+0.2), v3(x-0.003, 2+s-0.05, zz+0.16))
			m.Glow(win.Scale(0.8), v3(1.9+s-0.05, y, zz), v3(1.9+s+0.05, y, zz), v3(1.9+s+0.05, y-0.003, zz+0.16), v3(1.9+s, y-0.003, zz+0.2), v3(1.9+s-0.05, y-0.003, zz+0.16))
		}
		z += hs[i] + 0.045
	}
	th := 1.1 + 0.25*a
	m.SetMat(MatMarble)
	hs3Batter(m, 1.9, 2, 0.32, 0.32, z, z+th, 0.14, 0.05, wall2, true)
	m.SetMat(MatPaint)
	tz := z + th
	m.ExtrudeZ(W.At(1.9, 2, tz), secOctC(0.42, 0.42, 0.08), 0, 0.05, 0.015, hs3BSGold.Scale(0.9), hs3BSGold)
	m.LatheAxis(v3(1.9, 2, tz+0.05), v3(0, 0, 1), 0.45, [][2]float64{{0, 0.12}, {0.3, 0.09}, {1, 0.0}}, 8, hs3BSGold, true)
	m.GlowDot(win, v3(1.9, 2, tz+0.52), 0.04)
	for _, d := range []float64{-1, 1} {
		m.Glow(win.Scale(0.7), v3(1.9+0.31, 2+d*0.12, z+0.1), v3(1.9+0.31, 2+d*0.1, z+0.1), v3(1.9+0.18+0.01, 2+d*0.06, tz-0.1), v3(1.9+0.18+0.01, 2+d*0.08, tz-0.1))
	}
	hs3BSEmblem(m, v3(1.9+1.12-0.05*0.5+0.02, 2, 0.13+hs[0]+0.045+hs[1]*0.5), v3(1, 0, 0.1), 0.24)
	m.SetMat(MatMarble)
	for i := 0; i < 3; i++ {
		x := 3.35 + 0.12*float64(2-i)
		m.BevelBox(W.At(x+0.06, 2, 0.12+0.03*float64(i)), 0.06+0.06*float64(2-i), 0.42, 0.03*float64(i+1), 0.008, wall2, wall2.Scale(1.1))
	}
	m.SetMat(MatCloth)
	m.Face(hs3BSRed, v3(3.0, 1.85, 0.215), v3(3.7, 1.85, 0.135), v3(3.7, 2.15, 0.135), v3(3.0, 2.15, 0.215))
	m.SetMat(MatPaint)
	m.BevelBox(W.At(3.33, 2, 0.13+0.3), 0.04, 0.3, 0.3, 0.015, hs3BSGold.Scale(0.85), hs3BSGold)
	m.SetMat(MatFlat)
	m.BevelBox(W.At(3.36, 2, 0.13+0.27), 0.02, 0.22, 0.25, 0.008, hexc(0x0e0a0c), hexc(0x0e0a0c))
	m.Glow(win.Scale(0.5), v3(3.382, 1.85, 0.15), v3(3.382, 2.15, 0.15), v3(3.382, 2.15, 0.45), v3(3.382, 1.85, 0.45))
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		y := 2 + d*0.65
		x := 1.9 + 1.45 - 0.05*0.9 + 0.01
		m.SetMat(MatCloth)
		m.Face(pc, v3(x, y-0.13, 0.13+hs[0]-0.04), v3(x, y+0.13, 0.13+hs[0]-0.04), v3(x, y+0.13, 0.26), v3(x, y, 0.2), v3(x, y-0.13, 0.26))
		m.Face(hs3BSGold, v3(x+0.002, y-0.13, 0.13+hs[0]-0.04), v3(x+0.002, y+0.13, 0.13+hs[0]-0.04), v3(x+0.002, y+0.13, 0.13+hs[0]-0.08), v3(x+0.002, y-0.13, 0.13+hs[0]-0.08))
		m.SetMat(MatPaint)
		bp := v3(3.55, 2+d*0.55, 0.12)
		m.LatheAxis(bp, v3(0, 0, 1), 0.3, [][2]float64{{0, 0.06}, {0.2, 0.035}, {0.8, 0.035}, {1, 0.08}}, 10, hs3BSGold.Scale(0.8), true)
		m.GlowDot(hexc(0xff8030), bp.Add(v3(0, 0, 0.34)), 0.06)
	}
	oh := 1.5 + 0.35*a
	for _, q := range [][2]float64{{0.45, 0.45}, {0.45, 3.55}} {
		m.SetMat(MatMarble)
		m.ExtrudeZ(W.At(q[0], q[1], 0.12), secOctC(0.36, 0.36, 0.06), 0, 0.12, 0.02, wall2, hs3BSGold)
		hs3Batter(m, q[0], q[1], 0.13, 0.13, 0.24, 0.24+oh, 0.07, 0.02, wall, false)
		m.SetMat(MatPaint)
		m.LatheAxis(v3(q[0], q[1], 0.24+oh), v3(0, 0, 1), 0.16, [][2]float64{{0, 0.085}, {1, 0}}, 4, hs3BSGold, true)
		m.GlowDot(win, v3(q[0], q[1], 0.24+oh+0.18), 0.035)
	}
}

func hs3BSBarracks(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	W := W3()
	a := float64(c.Age)
	g := 1 + 0.07*a
	wall := hexc(0x2e2a32)
	wall2 := hexc(0x3e3844)
	win := hexc(0xff4a30)
	pc := c.PC
	m.SetMat(MatMarble)
	m.ExtrudeZ(W.At(1.5, 1.5, 0), secOctC(2.9, 2.9, 0.3), 0, 0.1, 0.03, wall2, wall2.Scale(1.1))
	m.SetMat(MatPaint)
	hs3Batter(m, 1.5, 1.5, 1.45, 1.45, 0.06, 0.095, 0, 0.15, hs3BSGold, false)
	h1, h2 := 0.65*g, 0.45*g
	hs3BSTier(m, 1.35, 1.5, 1.05, 1.15, 0.11, h1, wall)
	hs3BSTier(m, 1.25, 1.5, 0.7, 0.8, 0.11+h1+0.045, h2, wall)
	tz := 0.11 + h1 + 0.045 + h2 + 0.045
	for i := 0; i < 4; i++ {
		for _, d := range []float64{-1, 1} {
			x := 0.75 + float64(i)*0.38
			m.LatheAxis(v3(x, 1.5+d*0.72, tz), v3(0, 0, 1), 0.12, [][2]float64{{0, 0.025}, {1, 0.02}}, 6, hs3BSGold, true)
		}
	}
	m.BevelBox(W.At(2.37, 1.5, 0.11+0.28), 0.04, 0.3, 0.28, 0.015, hs3BSGold.Scale(0.85), hs3BSGold)
	m.SetMat(MatFlat)
	m.BevelBox(W.At(2.4, 1.5, 0.11+0.25), 0.02, 0.22, 0.23, 0.008, hexc(0x0e0a0c), hexc(0x0e0a0c))
	m.Glow(win.Scale(0.5), v3(2.422, 1.35, 0.13), v3(2.422, 1.65, 0.13), v3(2.422, 1.65, 0.42), v3(2.422, 1.35, 0.42))
	m.SetMat(MatPaint)
	hs3BSEmblem(m, v3(2.385, 1.5, 0.11+h1*0.82), v3(1, 0, 0.1), 0.17)
	for k := 0; k < 4; k++ {
		x := 0.65 + float64(k)*0.45
		y := 1.5 + 1.15 - 0.05*0.35 + 0.006
		zz := 0.11 + h1*0.3
		m.Glow(win.Scale(0.8), v3(x-0.05, y, zz), v3(x+0.05, y, zz), v3(x+0.05, y-0.003, zz+0.15), v3(x, y-0.003, zz+0.19), v3(x-0.05, y-0.003, zz+0.15))
	}
	for _, d := range []float64{-1, 1} {
		p := v3(2.35, 1.5+d*1.0, 0.1)
		th := 1.1*g + 0.15*a
		m.SetMat(MatMarble)
		hs3Batter(m, p.X, p.Y, 0.2, 0.2, 0.1, 0.1+th, 0.06, 0.03, wall2, true)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(p.X, p.Y, 0.1+th), secOctC(0.34, 0.34, 0.06), 0, 0.04, 0.012, hs3BSGold.Scale(0.9), hs3BSGold)
		m.LatheAxis(v3(p.X, p.Y, 0.14+th), v3(0, 0, 1), 0.22, [][2]float64{{0, 0.1}, {1, 0}}, 4, hs3BSGold, true)
		m.GlowDot(win, v3(p.X, p.Y, 0.14+th+0.25), 0.03)
		m.Glow(win.Scale(0.7), v3(p.X+0.186, p.Y-0.04, 0.1+th*0.55), v3(p.X+0.186, p.Y+0.04, 0.1+th*0.55), v3(p.X+0.18, p.Y+0.04, 0.1+th*0.8), v3(p.X+0.18, p.Y-0.04, 0.1+th*0.8))
		m.SetMat(MatCloth)
		m.Face(pc, v3(p.X+0.19, p.Y-0.09, 0.1+th*0.45), v3(p.X+0.19, p.Y+0.09, 0.1+th*0.45), v3(p.X+0.2, p.Y+0.09, 0.2), v3(p.X+0.2, p.Y, 0.15), v3(p.X+0.2, p.Y-0.09, 0.2))
		m.SetMat(MatPaint)
		bp := v3(2.7, 1.5+d*0.45, 0.1)
		m.LatheAxis(bp, v3(0, 0, 1), 0.26, [][2]float64{{0, 0.05}, {0.2, 0.03}, {0.8, 0.03}, {1, 0.07}}, 10, hs3BSGold.Scale(0.8), true)
		m.GlowDot(hexc(0xff8030), bp.Add(v3(0, 0, 0.3)), 0.05)
	}
}

var (
	hs3FOWhite = hexc(0xf0f1f2)
	hs3FORed   = hexc(0xff2a22)
)

func hs3FOEmblem(m *Mesh, p, n V3, r float64) {
	n = n.Norm()
	u := v3(0, 0, 1).Cross(n).Norm()
	v := n.Cross(u).Norm()
	m.SetMat(MatPaint)
	m.LatheAxis(p, n, 0.01, [][2]float64{{0, r}, {1, r * 0.97}}, 18, hs3FOWhite, true)
	m.SetMat(MatFlat)
	c0 := p.Add(n.Mul(0.011))
	var hex []V3
	for i := 0; i < 6; i++ {
		a := float64(i) * math.Pi / 3
		hex = append(hex, c0.Add(u.Mul(math.Cos(a)*r*0.55)).Add(v.Mul(math.Sin(a)*r*0.55)))
	}
	for i := 0; i < 6; i++ {
		a := float64(i)*math.Pi/3 + math.Pi/6
		tip := c0.Add(u.Mul(math.Cos(a) * r * 0.9)).Add(v.Mul(math.Sin(a) * r * 0.9))
		m.Face(hs3Black, hex[i], hex[(i+1)%6], tip)
	}
	m.Face(hs3Black, hex...)
	m.Face(hs3FOWhite, c0.Add(n.Mul(0.001)).Add(u.Mul(r*0.2)), c0.Add(n.Mul(0.001)).Add(v.Mul(r*0.2)), c0.Add(n.Mul(0.001)).Add(u.Mul(-r*0.2)), c0.Add(n.Mul(0.001)).Add(v.Mul(-r*0.2)))
	m.SetMat(MatPaint)
}

func hs3FOLean(m *Mesh, x0, y0, x1, y1, z0, h, in float64, wall, trim RGB, glow bool) {
	m.SetMat(MatCeramic)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	hw, hd := (x1-x0)/2, (y1-y0)/2
	f := Frame{v3(cx, cy, z0), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}
	rect := func(a, b, ch float64) [][2]float64 {
		return [][2]float64{{-b + ch, -a}, {b - ch, -a}, {b, -a + ch}, {b, a - ch}, {b - ch, a}, {-b + ch, a}, {-b, a - ch}, {-b, -a + ch}}
	}
	sk := 0.18 * h
	m.LoftF(f, []float64{0, sk}, [][][2]float64{rect(hw+0.06, hd+0.06, 0.08), rect(hw, hd, 0.06)}, trim, false)
	m.LoftF(f, []float64{sk, h}, [][][2]float64{rect(hw, hd, 0.06), rect(hw-in, hd-in, 0.05)}, wall, false)
	m.LoftF(f, []float64{h, h + 0.04}, [][][2]float64{rect(hw-in+0.02, hd-in+0.02, 0.05), rect(hw-in, hd-in, 0.05)}, trim, false)
	m.LoftF(f, []float64{h + 0.02, h + 0.045}, [][][2]float64{rect(hw-in-0.04, hd-in-0.04, 0.04), rect(hw-in-0.05, hd-in-0.05, 0.04)}, wall.Scale(1.2), true)
	if glow {
		for _, t := range []float64{0.45, 0.75} {
			z := z0 + sk + (h-sk)*t
			k := in * (z - z0 - sk) / (h - sk)
			m.Glow(hs3FORed, v3(x1-k+0.004, y0+0.15+k, z), v3(x1-k+0.004, y1-0.15-k, z), v3(x1-k-0.006+0.004, y1-0.15-k, z+0.035), v3(x1-k-0.006+0.004, y0+0.15+k, z+0.035))
			m.Glow(hs3FORed, v3(x0+0.15+k, y1-k+0.004, z), v3(x1-0.15-k, y1-k+0.004, z), v3(x1-0.15-k, y1-k-0.006+0.004, z+0.035), v3(x0+0.15+k, y1-k-0.006+0.004, z+0.035))
		}
	}
	m.SetMat(MatPaint)
}

var (
	hs3IRWhite = hexc(0xe6e6e0)
	hs3IRNavy  = hexc(0x26385e)
	hs3IRLamp  = hexc(0xd8ffd0)
)

func hs3ImpCrest(m *Mesh, p, n V3, r float64, col, bg RGB) {
	n = n.Norm()
	u := v3(0, 0, 1).Cross(n).Norm()
	v := n.Cross(u).Norm()
	m.SetMat(MatPaint)
	m.LatheAxis(p, n, 0.012, [][2]float64{{0, r}, {1, r * 0.96}}, 20, bg, true)
	c0 := p.Add(n.Mul(0.013))
	m.Torus(c0, n, r*0.8, r*0.07, 20, 4, col)
	m.LatheAxis(c0.Sub(n.Mul(0.004)), n, 0.01, [][2]float64{{0, r * 0.3}, {1, r * 0.28}}, 14, col, true)
	for i := 0; i < 6; i++ {
		a := float64(i) * math.Pi / 3
		d := u.Mul(math.Cos(a)).Add(v.Mul(math.Sin(a)))
		e := u.Mul(-math.Sin(a)).Add(v.Mul(math.Cos(a)))
		a0, a1 := c0.Add(d.Mul(r*0.3)), c0.Add(d.Mul(r*0.78))
		m.Face(col, a0.Add(e.Mul(r*0.05)), a1.Add(e.Mul(r*0.11)), a1.Sub(e.Mul(r*0.11)), a0.Sub(e.Mul(r*0.05)))
	}
}

func hs3Batter(m *Mesh, cx, cy, hx, hy, z0, z1, in, ch float64, col RGB, cap bool) {
	f := Frame{v3(cx, cy, z0), v3(0, 0, 1), v3(0, 1, 0), v3(-1, 0, 0)}
	sec := func(a, b float64) [][2]float64 {
		return [][2]float64{{-b + ch, -a}, {b - ch, -a}, {b, -a + ch}, {b, a - ch}, {b - ch, a}, {-b + ch, a}, {-b, a - ch}, {-b, -a + ch}}
	}
	m.LoftF(f, []float64{0, z1 - z0}, [][][2]float64{sec(hx, hy), sec(hx-in, hy-in)}, col, cap)
}

func hs3IRHQ(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	W := W3()
	a := float64(c.Age)
	g := 1 + 0.08*a
	grey := hexc(0x80848a)
	grey2 := hexc(0x6a6e74)
	conc := hexc(0x8e8c84)
	dk := hexc(0x2a2c30)
	olive, tan := hexc(0x5a6236), hexc(0xa08e60)
	pc := c.PC
	m.SetMat(MatCut)
	m.ExtrudeZ(W.At(2, 2, 0), secOctC(3.9, 3.9, 0.3), 0, 0.08, 0.03, conc, conc.Scale(1.05))
	m.SetMat(MatFerro)
	z1 := 0.08 + 0.62*g
	hs3Batter(m, 2, 2, 1.6, 1.6, 0.08, z1, 0.12, 0.12, grey, true)
	m.SetMat(MatPaint)
	for _, side := range []int{0, 1} {
		for i := 0; i < 5; i++ {
			s := -1.1 + float64(i)*0.55
			if side == 0 && math.Abs(s) < 0.4 {
				continue
			}
			zz := 0.08 + (z1-0.08)*0.62
			k := 0.12 * 0.62
			var p0, p1 V3
			if side == 0 {
				p0, p1 = v3(3.6-k+0.006, 2+s-0.16, zz), v3(3.6-k+0.006, 2+s+0.16, zz)
			} else {
				p0, p1 = v3(2+s-0.16, 3.6-k+0.006, zz), v3(2+s+0.16, 3.6-k+0.006, zz)
			}
			m.Face(dk, p0.Add(v3(0, 0, -0.025)), p1.Add(v3(0, 0, -0.025)), p1.Add(v3(0, 0, 0.035)), p0.Add(v3(0, 0, 0.035)))
			m.Glow(hs3IRLamp.Scale(0.75), p0.Add(v3(0.002, 0.002, -0.01)), p1.Add(v3(0.002, 0.002, -0.01)), p1.Add(v3(0.002, 0.002, 0.02)), p0.Add(v3(0.002, 0.002, 0.02)))
		}
	}
	m.SetMat(MatPaint)
	hs3Batter(m, 2, 2, 1.49, 1.49, z1-0.06, z1+0.02, 0.01, 0.1, hs3IRNavy, false)
	m.SetMat(MatFlat)
	for i := 0; i < 6; i++ {
		k := float64(i)
		s := -1.2 + k*0.48
		zz := 0.2 + 0.25*math.Abs(math.Sin(k*1.7))
		col := []RGB{olive, tan, olive.Scale(0.8)}[i%3]
		if i != 2 && i != 3 {
			stpCBBlob(m, col, v3(3.6-0.12*(zz-0.08)/(z1-0.08)+0.008, 2+s, zz), v3(0, 1, 0), v3(-0.18, 0, 1).Norm(), 0.17, 0.09, i)
		}
		stpCBBlob(m, col, v3(2+s, 3.6-0.12*(zz-0.08)/(z1-0.08)+0.008, zz+0.05), v3(1, 0, 0), v3(0, -0.18, 1).Norm(), 0.17, 0.09, i+7)
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(3.52, 2, 0.32), 0.06, 0.36, 0.24, 0.02, grey2, grey2)
	m.SetMat(MatGrate)
	m.BevelBox(W.At(3.56, 2, 0.3), 0.03, 0.29, 0.2, 0.01, hexc(0x3a3c40), hexc(0x3a3c40))
	m.SetMat(MatPaint)
	for _, y := range []float64{-0.1, 0, 0.1} {
		m.Groove(v3(3.592, 2+y, 0.11), v3(3.592, 2+y, 0.49), v3(1, 0, 0), 0.006, dk)
	}
	m.Face(pc, v3(3.59, 1.6, 0.52), v3(3.59, 2.4, 0.52), v3(3.59, 2.4, 0.56), v3(3.59, 1.6, 0.56))
	m.SetMat(MatFerro)
	z2 := z1 + 0.42*g
	hs3Batter(m, 1.85, 2, 1.0, 1.05, z1, z2, 0.06, 0.08, grey2, true)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(1.85, 2, z2+0.015), 0.97, 1.02, 0.02, 0.01, grey, grey.Scale(1.06))
	for _, q := range [][2]float64{{1.15, 1.25}, {1.15, 2.75}, {2.35, 1.3}} {
		m.SetMat(MatGrate)
		m.BevelBox(W.At(q[0], q[1], z2+0.07), 0.13, 0.1, 0.04, 0.012, grey2, hexc(0x4a4c50))
	}
	m.SetMat(MatPaint)
	m.LatheAxis(v3(2.35, 2.65, z2+0.035), v3(0, 0, 1), 0.03, [][2]float64{{0, 0.11}, {1, 0.1}}, 12, grey2, true)
	m.SetMat(MatMetal)
	m.Tube(v3(1.0, 1.0, z1+0.05), v3(3.2, 1.0, z1+0.05), 0.025, 8, hexc(0x5a5c60))
	m.Tube(v3(3.2, 1.0, z1+0.05), v3(3.2, 3.0, z1+0.05), 0.025, 8, hexc(0x5a5c60))
	m.SetMat(MatPaint)
	for i := 0; i < 6; i++ {
		y := 1.3 + float64(i)*0.28
		m.Glow(hs3IRLamp.Scale(0.75), v3(2.8, y, z1+0.18), v3(2.8, y+0.16, z1+0.18), v3(2.8, y+0.16, z1+0.24), v3(2.8, y, z1+0.24))
	}
	hs3ImpCrest(m, v3(2.82, 2, z1+0.34*g), v3(1, 0, 0.12), 0.2, hexc(0x2a2c30), hexc(0xb0b4b8))
	m.SetMat(MatPaint)
	nz := z2 + 0.03
	m.BevelBox(W.At(1.6, 2, nz+0.22+0.05*a), 0.2, 0.16, 0.22+0.05*a, 0.03, grey, grey.Scale(1.05))
	bz := nz + 0.44 + 0.1*a
	m.BevelBox(W.At(1.62, 2, bz+0.1), 0.24, 0.62, 0.1, 0.03, grey, grey.Scale(1.08))
	m.SetMat(MatFlat)
	m.BevelBox(W.At(1.865, 2, bz+0.11), 0.006, 0.56, 0.03, 0.004, dk, dk)
	m.Glow(hs3IRLamp, v3(1.873, 1.5, bz+0.1), v3(1.873, 2.5, bz+0.1), v3(1.873, 2.5, bz+0.12), v3(1.873, 1.5, bz+0.12))
	m.SetMat(MatPaint)
	m.Face(hs3IRNavy, v3(1.864, 1.4, bz+0.03), v3(1.864, 2.6, bz+0.03), v3(1.864, 2.6, bz+0.055), v3(1.864, 1.4, bz+0.055))
	for _, d := range []float64{-1, 1} {
		gp := v3(1.55, 2+d*0.36, bz+0.2)
		m.Tube(gp, gp.Add(v3(0, 0, 0.08)), 0.025, 8, grey2)
		m.Sphere(gp.X, gp.Y, gp.Z+0.2, 0.14, 14, hexc(0xa8acb2))
	}
	m.Dome(0.75, 0.8, z1, 0.32, 0.3, 14, hexc(0xb0b2b0))
	m.SetMat(MatMetal)
	dp := v3(3.0, 0.7, z1)
	m.Tube(dp, dp.Add(v3(0, 0, 0.25)), 0.03, 8, grey2)
	m.LatheAxis(dp.Add(v3(0, 0, 0.25)), v3(0.4, -0.3, 0.8).Norm(), 0.1, [][2]float64{{0, 0.02}, {0.4, 0.15}, {1, 0.24}}, 16, hexc(0xb8b8b2), true)
	m.Tube(v3(1.3, 2.5, bz+0.2), v3(1.3, 2.5, bz+0.75+0.1*a), 0.008, 5, hs3Gun)
	m.SetMat(MatPaint)
	if a >= 2 {
		for _, q := range [][2]float64{{3.3, 0.7}, {3.3, 3.3}} {
			p := v3(q[0], q[1], z1)
			m.LatheAxis(p, v3(0, 0, 1), 0.08, [][2]float64{{0, 0.15}, {1, 0.12}}, 12, grey2, true)
			m.BevelBox(W.At(p.X+0.04, p.Y, p.Z+0.13), 0.1, 0.08, 0.05, 0.015, grey, grey.Scale(1.1))
			m.SetMat(MatMetal)
			for _, e := range []float64{-0.03, 0.03} {
				m.Tube(v3(p.X+0.12, p.Y+e, p.Z+0.14), v3(p.X+0.4, p.Y+e, p.Z+0.14), 0.013, 8, hs3Gun)
			}
			m.SetMat(MatPaint)
		}
	}
	stpCBNet(m, stpCBStys[stpIR], 0.35, 2.9, 1.3, 3.7, z1+0.45)
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{0.35, 2.9}, {1.3, 2.9}, {1.3, 3.7}, {0.35, 3.7}} {
		m.Tube(v3(q[0], q[1], z1-0.1), v3(q[0], q[1], z1+0.45), 0.012, 5, hexc(0x4a4030))
	}
	m.SetMat(MatCloth)
	exuHDSandbags(m, v3(3.75, 0.55, 0.08), v3(3.75, 1.45, 0.08), 3, hexc(0xa08e66))
	exuHDSandbags(m, v3(3.75, 2.55, 0.08), v3(3.75, 3.45, 0.08), 3, hexc(0xa08e66))
	m.SetMat(MatMetal)
	fp := v3(0.4, 0.4, z1)
	m.Tube(fp, fp.Add(v3(0, 0, 0.7)), 0.012, 6, hs3Gun)
	m.SetMat(MatCloth)
	m.Face(pc, fp.Add(v3(0, 0, 0.68)), fp.Add(v3(0.3, 0.05, 0.66)), fp.Add(v3(0.3, 0.05, 0.48)), fp.Add(v3(0, 0, 0.48)))
	m.SetMat(MatPaint)
}

func hs3IRBarracks(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	W := W3()
	a := float64(c.Age)
	g := 1 + 0.08*a
	grey := hexc(0x80848a)
	grey2 := hexc(0x6a6e74)
	conc := hexc(0x8e8c84)
	dk := hexc(0x2a2c30)
	olive, tan := hexc(0x5a6236), hexc(0xa08e60)
	pc := c.PC
	m.SetMat(MatCut)
	m.ExtrudeZ(W.At(1.5, 1.5, 0), secOctC(2.9, 2.9, 0.2), 0, 0.07, 0.025, conc, conc.Scale(1.05))
	m.SetMat(MatFerro)
	z1 := 0.07 + 0.8*g
	hs3Batter(m, 1.4, 1.5, 1.05, 1.2, 0.07, z1, 0.1, 0.1, grey, true)
	m.SetMat(MatPaint)
	hs3Batter(m, 1.4, 1.5, 0.96, 1.11, z1-0.07, z1+0.01, 0.01, 0.09, hs3IRNavy, false)
	m.BevelBox(W.At(1.3, 1.5, z1+0.09), 0.6, 0.75, 0.08, 0.03, grey2, grey2.Scale(1.06))
	m.BevelBox(W.At(2.4, 1.5, 0.38), 0.06, 0.42, 0.3, 0.02, grey2, grey2)
	m.SetMat(MatGrate)
	m.BevelBox(W.At(2.44, 1.5, 0.35), 0.03, 0.34, 0.26, 0.01, hexc(0x3a3c40), hexc(0x3a3c40))
	m.SetMat(MatFlat)
	for i := 0; i < 8; i++ {
		y := 1.18 + float64(i)*0.08
		col := ternRGB(i%2 == 0, hexc(0xd8b020), hexc(0x1a1a1a))
		m.Face(col, v3(2.473, y, 0.62), v3(2.473, y+0.08, 0.62), v3(2.473, y+0.05, 0.67), v3(2.473, y-0.03, 0.67))
	}
	m.SetMat(MatPaint)
	m.Face(pc, v3(2.47, 1.1, 0.7), v3(2.47, 1.9, 0.7), v3(2.47, 1.9, 0.74), v3(2.47, 1.1, 0.74))
	hs3ImpCrest(m, v3(2.37, 1.5, 0.07+0.62*g), v3(1, 0, 0.12), 0.15, hexc(0x2a2c30), hexc(0xb0b4b8))
	for i := 0; i < 4; i++ {
		x := 0.6 + float64(i)*0.42
		y := 1.5 + 1.2 - 0.1*0.55 + 0.006
		zz := 0.07 + 0.8*g*0.55
		m.Face(dk, v3(x-0.12, y, zz-0.03), v3(x+0.12, y, zz-0.03), v3(x+0.12, y, zz+0.03), v3(x-0.12, y, zz+0.03))
		m.Glow(hs3IRLamp.Scale(0.7), v3(x-0.1, y+0.002, zz-0.015), v3(x+0.1, y+0.002, zz-0.015), v3(x+0.1, y+0.002, zz+0.015), v3(x-0.1, y+0.002, zz+0.015))
	}
	m.SetMat(MatFlat)
	for i := 0; i < 4; i++ {
		k := float64(i)
		zz := 0.25 + 0.3*math.Abs(math.Sin(k*2.1))
		col := []RGB{olive, tan, olive.Scale(0.8)}[i%3]
		stpCBBlob(m, col, v3(0.5+k*0.55, 2.7-0.1*(zz-0.07)/(z1-0.07)+0.008, zz), v3(1, 0, 0), v3(0, -0.12, 1).Norm(), 0.17, 0.1, i+3)
	}
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		p := v3(2.35, 1.5+d*0.75, 0.07)
		m.SetMat(MatFerro)
		hs3Batter(m, p.X, p.Y, 0.16, 0.16, 0.07, z1+0.25+0.05*a, 0.03, 0.04, grey2, true)
		m.SetMat(MatPaint)
		m.GlowDot(hs3IRLamp, v3(p.X+0.135, p.Y, z1+0.1), 0.03)
	}
	m.SetMat(MatMetal)
	m.Tube(v3(0.8, 1.0, z1+0.17), v3(0.8, 1.0, z1+0.75+0.1*a), 0.01, 5, hs3Gun)
	m.Tube(v3(0.8, 1.0, z1+0.55), v3(0.8, 1.2, z1+0.55), 0.005, 5, hs3Gun)
	m.LatheAxis(v3(1.7, 2.1, z1+0.17), v3(0.6, 0.3, 0.3).Norm(), 0.1, [][2]float64{{0, 0.05}, {1, 0.065}}, 10, hs3Gun, true)
	m.GlowDot(hexc(0xfff4d0), v3(1.7, 2.1, z1+0.17).Add(v3(0.6, 0.3, 0.3).Norm().Mul(0.1)), 0.04)
	m.SetMat(MatCloth)
	exuHDSandbags(m, v3(2.75, 0.3, 0.07), v3(2.75, 1.05, 0.07), 2, hexc(0xa08e66))
	exuHDSandbags(m, v3(2.75, 1.95, 0.07), v3(2.75, 2.7, 0.07), 2, hexc(0xa08e66))
	m.SetMat(MatMetal)
	fp := v3(0.35, 0.35, z1+0.17)
	m.Tube(fp, fp.Add(v3(0, 0, 0.55)), 0.012, 6, hs3Gun)
	m.SetMat(MatCloth)
	m.Face(pc, fp.Add(v3(0, 0, 0.53)), fp.Add(v3(0.25, 0.04, 0.51)), fp.Add(v3(0.25, 0.04, 0.36)), fp.Add(v3(0, 0, 0.36)))
	m.SetMat(MatPaint)
}

var (
	hs3NRBlue  = hexc(0x2f5fa8)
	hs3NRWhite = hexc(0xe4e6e8)
	hs3NRGlass = hexc(0x2a4a6a)
)

func hs3Starbird(m *Mesh, p, n V3, r float64, col, bg RGB) {
	n = n.Norm()
	u := v3(0, 0, 1).Cross(n).Norm()
	v := n.Cross(u).Norm()
	m.SetMat(MatPaint)
	m.LatheAxis(p, n, 0.01, [][2]float64{{0, r}, {1, r * 0.96}}, 20, bg, true)
	c0 := p.Add(n.Mul(0.011))
	P := func(x, y float64) V3 {
		return c0.Add(u.Mul(x * r)).Add(v.Mul(y * r))
	}
	m.Face(col, P(0, 0.85), P(0.09, 0.1), P(0, -0.75), P(-0.09, 0.1))
	for _, d := range []float64{-1, 1} {
		m.Face(col, P(d*0.12, -0.55), P(d*0.3, -0.35), P(d*0.55, 0.05), P(d*0.62, 0.55), P(d*0.42, 0.2), P(d*0.18, -0.1))
	}
}

func hs3NRHQ(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	W := W3()
	a := float64(c.Age)
	g := 1 + 0.08*a
	exu := hs3NRWhite
	exu2 := hexc(0xc4cad2)
	pc := c.PC
	up := v3(0, 0, 1)
	m.SetMat(MatCeramic)
	m.LatheAxis(v3(2, 2, 0), up, 0.08, [][2]float64{{0, 1.98}, {0.6, 1.96}, {1, 1.92}}, 32, exu2, true)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(2, 2, 0.08), up, 0.006, [][2]float64{{0, 1.85}, {1, 1.85}}, 32, hs3NRBlue, false)
	m.LatheAxis(v3(2, 2, 0.08), up, 0.007, [][2]float64{{0, 1.8}, {1, 1.8}}, 32, exu2, true)
	for _, d := range []float64{-1, 1} {
		cy := 2 + d*1.15
		m.SetMat(MatCeramic)
		m.ExtrudeZ(W.At(2.35, cy, 0.08), secOctC(1.5, 0.8, 0.3), 0, 0.72*g, 0.06, exu, exu.Scale(1.02))
		m.SetMat(MatGlass)
		m.ExtrudeZ(W.At(2.35, cy, 0.08+0.38*g), secOctC(1.52, 0.82, 0.305), 0, 0.14, 0.01, hs3NRGlass, hs3NRGlass)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(2.35, cy, 0.08+0.24*g), secOctC(1.515, 0.815, 0.303), 0, 0.04, 0.005, hs3NRBlue, hs3NRBlue)
		m.SetMat(MatGrate)
		m.BevelBox(W.At(2.0, cy, 0.08+0.72*g+0.04), 0.14, 0.1, 0.04, 0.012, exu2, hexc(0x8a9098))
		m.SetMat(MatPaint)
	}
	bh := 1.35 * g
	m.SetMat(MatCeramic)
	m.LatheAxis(v3(1.85, 2, 0.08), up, bh, [][2]float64{{0, 1.08}, {0.08, 1.12}, {0.85, 1.1}, {1, 1.04}}, 28, exu, false)
	m.SetMat(MatGlass)
	m.LatheAxis(v3(1.85, 2, 0.08+bh*0.48), up, 0.18, [][2]float64{{0, 1.115}, {1, 1.115}}, 28, hs3NRGlass, false)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(1.85, 2, 0.08+bh*0.3), up, 0.05, [][2]float64{{0, 1.118}, {1, 1.118}}, 28, hs3NRBlue, false)
	for i := 0; i < 14; i++ {
		ang := float64(i) / 14 * 2 * math.Pi
		p := v3(1.85+math.Cos(ang)*1.12, 2+math.Sin(ang)*1.12, 0.08+bh*0.57)
		m.BevelBox(Frame{p, v3(math.Cos(ang), math.Sin(ang), 0), v3(-math.Sin(ang), math.Cos(ang), 0), up}, 0.012, 0.025, 0.1, 0.006, exu, exu)
	}
	dz := 0.08 + bh
	m.SetMat(MatCeramic)
	prof := [][2]float64{}
	for i := 0; i <= 8; i++ {
		t := float64(i) / 8
		prof = append(prof, [2]float64{t, 1.04 * math.Cos(t*math.Pi/2*0.92)})
	}
	m.LatheAxis(v3(1.85, 2, dz), up, 0.75, prof, 28, exu, true)
	m.SetMat(MatPaint)
	for i := 0; i < 8; i++ {
		ang := float64(i) / 8 * 2 * math.Pi
		var pts []V3
		for k := 0; k <= 6; k++ {
			t := float64(k) / 6 * 0.92
			r := 1.05 * math.Cos(t*math.Pi/2)
			pts = append(pts, v3(1.85+math.Cos(ang)*r, 2+math.Sin(ang)*r, dz+0.75*t/0.92*0.92))
		}
		m.TubePath(pts, 0.018, 0.012, 5, exu2)
	}
	m.LatheAxis(v3(1.85, 2, dz+0.02), up, 0.04, [][2]float64{{0, 1.06}, {1, 1.05}}, 28, pc, false)
	m.SetMat(MatGlass)
	m.LatheAxis(v3(1.85, 2, dz+0.7), up, 0.18, [][2]float64{{0, 0.22}, {1, 0.2}}, 14, hs3NRGlass, true)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(1.85, 2, dz+0.88), up, 0.12, [][2]float64{{0, 0.24}, {0.5, 0.18}, {1, 0.02}}, 14, exu, true)
	m.Tube(v3(1.85, 2, dz+0.98), v3(1.85, 2, dz+1.25+0.1*a), 0.008, 5, exu2)
	m.GlowDot(hexc(0x70c8ff), v3(1.85, 2, dz+1.27+0.1*a), 0.03)
	hs3Starbird(m, v3(1.85+1.125, 2, 0.08+bh*0.8), v3(1, 0, 0), 0.2, hs3NRWhite, hs3NRBlue)
	m.SetMat(MatGlass)
	m.BevelBox(W.At(3.05, 2, 0.08+0.28), 0.12, 0.32, 0.28, 0.02, hs3NRGlass, hs3NRGlass)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(3.15, 2, 0.08+0.6), 0.22, 0.42, 0.025, 0.012, exu, exu)
	for _, d := range []float64{-1, 1} {
		m.Tube(v3(3.33, 2+d*0.36, 0.08), v3(3.33, 2+d*0.36, 0.68), 0.02, 8, exu2)
		m.SetMat(MatMetal)
		fp := v3(3.6, 2+d*0.55, 0.08)
		m.Tube(fp, fp.Add(v3(0, 0, 0.95)), 0.012, 6, hexc(0x9aa0a8))
		m.SetMat(MatCloth)
		m.Face(pc, fp.Add(v3(0.005, 0, 0.93)), fp.Add(v3(0.005, d*0.2, 0.93)), fp.Add(v3(0.005, d*0.2, 0.55)), fp.Add(v3(0.005, 0, 0.55)))
		m.SetMat(MatPaint)
	}
	th := 2.2 + 0.4*a
	m.SetMat(MatCeramic)
	m.LatheAxis(v3(0.55, 0.65, 0.08), up, th, [][2]float64{{0, 0.16}, {0.1, 0.12}, {0.9, 0.1}, {1, 0.12}}, 14, exu, true)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(0.55, 0.65, 0.08+th*0.5), up, 0.04, [][2]float64{{0, 0.125}, {1, 0.125}}, 14, hs3NRBlue, false)
	m.LatheAxis(v3(0.55, 0.65, 0.08+th), up, 0.05, [][2]float64{{0, 0.45}, {0.5, 0.48}, {1, 0.44}}, 20, exu2, true)
	m.LatheAxis(v3(0.55, 0.65, 0.08+th+0.05), up, 0.004, [][2]float64{{0, 0.36}, {1, 0.36}}, 20, hs3NRBlue, false)
	for i := 0; i < 6; i++ {
		ang := float64(i) / 6 * 2 * math.Pi
		m.GlowDot(hexc(0x70c8ff), v3(0.55+math.Cos(ang)*0.44, 0.65+math.Sin(ang)*0.44, 0.08+th+0.03), 0.018)
	}
	m.SetMat(MatPaint)
}

func hs3NRBarracks(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	W := W3()
	a := float64(c.Age)
	g := 1 + 0.08*a
	exu := hs3NRWhite
	exu2 := hexc(0xc4cad2)
	pc := c.PC
	up := v3(0, 0, 1)
	m.SetMat(MatCeramic)
	m.ExtrudeZ(W.At(1.5, 1.5, 0), secOctC(2.92, 2.92, 0.5), 0, 0.07, 0.025, exu2, exu2.Scale(1.04))
	bh := 1.1 * g
	m.ExtrudeZ(W.At(1.35, 1.5, 0.07), secOctC(2.0, 2.3, 0.55), 0, bh, 0.06, exu, exu.Scale(1.02))
	m.SetMat(MatGlass)
	m.ExtrudeZ(W.At(1.35, 1.5, 0.07+bh*0.52), secOctC(2.02, 2.32, 0.555), 0, 0.16, 0.01, hs3NRGlass, hs3NRGlass)
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(1.35, 1.5, 0.07+bh*0.36), secOctC(2.015, 2.315, 0.553), 0, 0.045, 0.005, hs3NRBlue, hs3NRBlue)
	m.ExtrudeZ(W.At(1.35, 1.5, 0.07+bh), secOctC(2.06, 2.36, 0.57), 0, 0.04, 0.012, exu2, exu)
	dz := 0.07 + bh + 0.04
	m.SetMat(MatCeramic)
	prof := [][2]float64{}
	for i := 0; i <= 7; i++ {
		t := float64(i) / 7
		prof = append(prof, [2]float64{t, 0.62 * math.Cos(t*math.Pi/2*0.95)})
	}
	m.LatheAxis(v3(1.2, 1.5, dz), up, 0.5, prof, 24, exu, true)
	m.SetMat(MatPaint)
	for i := 0; i < 6; i++ {
		ang := float64(i) / 6 * 2 * math.Pi
		var pts []V3
		for k := 0; k <= 5; k++ {
			t := float64(k) / 5 * 0.95
			r := 0.63 * math.Cos(t*math.Pi/2)
			pts = append(pts, v3(1.2+math.Cos(ang)*r, 1.5+math.Sin(ang)*r, dz+0.5*t/0.95*0.95))
		}
		m.TubePath(pts, 0.014, 0.01, 5, exu2)
	}
	m.LatheAxis(v3(1.2, 1.5, dz+0.02), up, 0.035, [][2]float64{{0, 0.63}, {1, 0.62}}, 24, pc, false)
	m.SetMat(MatGlass)
	m.BevelBox(W.At(2.38, 1.5, 0.07+0.26), 0.04, 0.3, 0.26, 0.02, hs3NRGlass, hs3NRGlass)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(2.5, 1.5, 0.07+0.56), 0.18, 0.4, 0.022, 0.01, exu, exu)
	m.Face(pc, v3(2.681, 1.12, 0.6), v3(2.681, 1.88, 0.6), v3(2.681, 1.88, 0.64), v3(2.681, 1.12, 0.64))
	hs3Starbird(m, v3(2.36, 1.5, 0.07+bh*0.82), v3(1, 0, 0), 0.15, hs3NRWhite, hs3NRBlue)
	th := 1.7 + 0.3*a
	m.SetMat(MatCeramic)
	m.LatheAxis(v3(0.45, 2.55, 0.07), up, th, [][2]float64{{0, 0.15}, {0.1, 0.11}, {0.85, 0.1}, {1, 0.13}}, 14, exu, true)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(0.45, 2.55, 0.07+th*0.55), up, 0.035, [][2]float64{{0, 0.112}, {1, 0.112}}, 14, hs3NRBlue, false)
	m.LatheAxis(v3(0.45, 2.55, 0.07+th), up, 0.1, [][2]float64{{0, 0.2}, {0.5, 0.21}, {1, 0.15}}, 14, exu2, true)
	m.SetMat(MatGlass)
	m.LatheAxis(v3(0.45, 2.55, 0.07+th+0.02), up, 0.05, [][2]float64{{0, 0.212}, {1, 0.212}}, 14, hs3NRGlass, false)
	m.SetMat(MatPaint)
	m.GlowDot(hexc(0x70c8ff), v3(0.45, 2.55, 0.07+th+0.14), 0.03)
	for i, y := range []float64{0.35, 0.75} {
		p := v3(2.75, y, 0.07)
		m.SetMat(MatMetal)
		m.Tube(p, p.Add(v3(0, 0, 0.3)), 0.01, 5, hexc(0x8a9098))
		m.SetMat(MatPaint)
		m.LatheAxis(p.Add(v3(0, 0, 0.36)), v3(-1, 0, 0), 0.01, [][2]float64{{0, 0.09}, {1, 0.09}}, 14, ternRGB(i == 0, exu, hs3NRBlue), true)
		m.LatheAxis(p.Add(v3(-0.012, 0, 0.36)), v3(-1, 0, 0), 0.004, [][2]float64{{0, 0.04}, {1, 0.04}}, 12, hexc(0xc83a30), true)
	}
	m.SetMat(MatMetal)
	for i := 0; i < 5; i++ {
		y := 2.0 + float64(i)*0.2
		m.Tube(v3(2.85, y, 0.07), v3(2.85, y, 0.32), 0.012, 5, hexc(0x9aa0a8))
	}
	m.Tube(v3(2.85, 2.0, 0.3), v3(2.85, 2.8, 0.3), 0.008, 5, hexc(0x9aa0a8))
	fp := v3(2.8, 1.0, 0.07)
	m.Tube(fp, fp.Add(v3(0, 0, 0.85)), 0.012, 6, hexc(0x9aa0a8))
	m.SetMat(MatCloth)
	m.Face(pc, fp.Add(v3(0, 0, 0.83)), fp.Add(v3(0.0, -0.22, 0.81)), fp.Add(v3(0, -0.22, 0.6)), fp.Add(v3(0, 0, 0.6)))
	m.SetMat(MatPaint)
}

var (
	hs3ResOrange = hexc(0xd9782a)
	hs3ResTan    = hexc(0xa89a78)
	hs3ResOlive  = hexc(0x6a6c46)
	hs3Grass     = hexc(0x5d7a38)
)

func hs3Hill(m *Mesh, cx, cy, rx, ry, h float64, grass, soil RGB, seed int) {
	const n, k = 20, 5
	ring := func(j int) []V3 {
		t := float64(j) / k
		pts := make([]V3, n)
		for i := 0; i < n; i++ {
			a := float64(i) / n * 2 * math.Pi
			j1 := 1 + 0.06*math.Sin(float64(seed)+a*3) + 0.04*math.Cos(float64(seed)*1.7+a*5)
			r := math.Cos(t*math.Pi/2) * j1
			pts[i] = v3(cx+math.Cos(a)*rx*r, cy+math.Sin(a)*ry*r, h*math.Sin(t*math.Pi/2)*(1+0.05*math.Sin(a*4+float64(seed))))
		}
		return pts
	}
	prev := ring(0)
	for j := 1; j <= k; j++ {
		cur := ring(j)
		col := grass.Mix(soil, ternF(j == 1, 0.55, 0))
		m.SetMat(ternMat(j == 1, MatRock, MatLeaf))
		for i := 0; i < n; i++ {
			q := (i + 1) % n
			m.Face(col.Scale(0.94+0.06*math.Sin(float64(i*3+j))), prev[i], prev[q], cur[q], cur[i])
		}
		prev = cur
	}
	m.SetMat(MatPaint)
}

func hs3Tree(m *Mesh, x, y, h float64, seed int) {
	m.SetMat(MatBark)
	m.LatheAxis(v3(x, y, 0), v3(0.05, 0.02, 1).Norm(), h*0.6, [][2]float64{{0, h * 0.06}, {1, h * 0.035}}, 8, hexc(0x5a4632), true)
	m.SetMat(MatLeaf)
	for i := 0; i < 3; i++ {
		a := float64(seed*3+i) * 2.1
		p := v3(x+math.Cos(a)*h*0.12+h*0.03, y+math.Sin(a)*h*0.12, h*(0.62+0.12*float64(i%2)))
		m.Ellipsoid(p.Add(v3(0, 0, -h*0.16)), p.Add(v3(0, 0, h*0.2)), h*0.26, 10, hexc(0x4a7a30).Scale(0.9+0.08*float64(i)))
	}
	m.SetMat(MatPaint)
}

func hs3ResHQ(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	W := W3()
	a := float64(c.Age)
	g := 1 + 0.08*a
	tan := hs3ResTan
	dk := hexc(0x3a3a2c)
	pc := c.PC
	m.SetMat(MatGround)
	m.ExtrudeZ(W.At(2, 2, 0), secOctC(3.95, 3.95, 0.5), 0, 0.05, 0.02, hexc(0x6a5a3a), hexc(0x7a6a42))
	hs3Hill(m, 1.5, 2.0, 1.45, 1.75, 1.05*g, hs3Grass, hexc(0x6a5a3a), 3)
	m.SetMat(MatFerro)
	bz := 0.85 * g
	m.ExtrudeZ(W.At(2.55, 2, 0.05), secOctC(1.6, 2.4, 0.3), 0, bz, 0.06, tan, tan.Scale(1.06))
	m.SetMat(MatPaint)
	for _, y := range []float64{1.2, 1.6, 2.4, 2.8} {
		m.Groove(v3(3.352, y, 0.1), v3(3.352, y, bz), v3(1, 0, 0), 0.02, tan.Scale(0.75))
	}
	m.Groove(v3(3.352, 0.85, bz*0.8), v3(3.352, 3.15, bz*0.8), v3(1, 0, 0), 0.02, tan.Scale(0.75))
	m.SetMat(MatFlat)
	m.BevelBox(W.At(3.33, 2, 0.05+0.28), 0.04, 0.42, 0.28, 0.02, hexc(0x14140e), hexc(0x14140e))
	for i := 0; i < 9; i++ {
		y := 1.52 + float64(i)*0.107
		col := ternRGB(i%2 == 0, hs3ResOrange, dk)
		m.Face(col, v3(3.358, y, 0.62), v3(3.358, y+0.107, 0.62), v3(3.358, y+0.07, 0.68), v3(3.358, y-0.037, 0.68))
	}
	m.SetMat(MatPaint)
	m.Face(pc, v3(3.357, 1.5, 0.7), v3(3.357, 2.5, 0.7), v3(3.357, 2.5, 0.74), v3(3.357, 1.5, 0.74))
	for _, y := range []float64{1.5, 2.5} {
		m.GlowDot(hexc(0xffb050), v3(3.37, y, 0.66), 0.03)
	}
	m.Glow(hexc(0xffc070).Scale(0.5), v3(3.372, 1.65, 0.07), v3(3.372, 2.35, 0.07), v3(3.372, 2.35, 0.16), v3(3.372, 1.65, 0.16))
	m.SetMat(MatPaint)
	m.LatheAxis(v3(2.85, 2.0, 0.05+bz), v3(0, 0, 1), 0.006, [][2]float64{{0, 0.22}, {1, 0.22}}, 20, hs3ResOrange, true)
	m.LatheAxis(v3(2.85, 2.0, 0.056+bz), v3(0, 0, 1), 0.006, [][2]float64{{0, 0.17}, {1, 0.17}}, 20, tan, true)
	for _, y := range []float64{1.1, 2.9} {
		m.SetMat(MatGrate)
		m.BevelBox(W.At(2.6, y, 0.09+bz), 0.14, 0.1, 0.04, 0.012, tan.Scale(0.9), dk)
	}
	m.SetMat(MatFerro)
	oz := 1.0 * g
	oh := 0.35 + 0.08*a
	m.ExtrudeZ(W.At(1.6, 1.9, oz-0.15), secOctC(0.8, 0.9, 0.2), 0, oh+0.15, 0.04, tan, tan.Scale(1.05))
	m.SetMat(MatGlass)
	m.ExtrudeZ(W.At(1.6, 1.9, oz+oh*0.45), secOctC(0.82, 0.92, 0.205), 0, 0.12, 0.01, hexc(0x3a4048), hexc(0x3a4048))
	for _, q := range [][3]float64{{2.0, 1.9, 0}, {1.6, 2.35, 1}} {
		if q[2] == 0 {
			m.Glow(hexc(0xffd890).Scale(0.6), v3(q[0]+0.012, 1.65, oz+oh*0.45+0.03), v3(q[0]+0.012, 2.15, oz+oh*0.45+0.03), v3(q[0]+0.012, 2.15, oz+oh*0.45+0.09), v3(q[0]+0.012, 1.65, oz+oh*0.45+0.09))
		} else {
			m.Glow(hexc(0xffd890).Scale(0.6), v3(1.35, q[1]+0.012, oz+oh*0.45+0.03), v3(1.85, q[1]+0.012, oz+oh*0.45+0.03), v3(1.85, q[1]+0.012, oz+oh*0.45+0.09), v3(1.35, q[1]+0.012, oz+oh*0.45+0.09))
		}
	}
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(1.6, 1.9, oz+oh), secOctC(0.9, 1.0, 0.22), 0, 0.05, 0.015, hs3ResOlive, hs3ResOlive.Scale(1.06))
	m.SetMat(MatMetal)
	dp := v3(0.85, 3.05, 0.6*g)
	m.Tube(v3(dp.X, dp.Y, 0.3), dp, 0.05, 10, hexc(0x5a5a50))
	m.LatheAxis(dp, v3(0.5, -0.2, 0.84).Norm(), 0.18, [][2]float64{{0, 0.04}, {0.3, 0.3}, {0.7, 0.46}, {1, 0.55}}, 20, hexc(0xb8b4a4), true)
	m.Tube(dp.Add(v3(0.0, 0, 0.1)), dp.Add(v3(0.5, -0.2, 0.84).Norm().Mul(0.45)), 0.012, 6, hexc(0x5a5a50))
	mb := v3(0.9, 0.85, 0.3)
	mh := 1.9 + 0.35*a
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Tube(mb.Add(v3(q[0]*0.12, q[1]*0.12, 0)), mb.Add(v3(q[0]*0.03, q[1]*0.03, mh)), 0.012, 4, hexc(0x5a5a50))
	}
	for i := 1; i < 6; i++ {
		z := mh * float64(i) / 6
		k := 0.12 - 0.09*float64(i)/6
		m.Tube(mb.Add(v3(-k, -k, z)), mb.Add(v3(k, k, z)), 0.007, 4, hexc(0x5a5a50))
		m.Tube(mb.Add(v3(k, -k, z)), mb.Add(v3(-k, k, z)), 0.007, 4, hexc(0x5a5a50))
	}
	m.GlowDot(hexc(0xff4030), mb.Add(v3(0, 0, mh+0.03)), 0.035)
	for i, q := range [][2]float64{{3.6, 0.45}, {3.75, 0.7}, {3.55, 3.5}} {
		p := v3(q[0], q[1], 0.05)
		m.LatheAxis(p, v3(0, 0, 1), 0.24, [][2]float64{{0, 0.09}, {0.1, 0.1}, {0.9, 0.1}, {1, 0.09}}, 12, []RGB{hs3ResOrange, hexc(0x8a8a80), hs3ResOlive}[i], true)
	}
	m.SetMat(MatPaint)
	for i, q := range [][2]float64{{3.65, 3.1}, {3.4, 3.75}} {
		m.BevelBox(W.At(q[0], q[1], 0.05+0.09), 0.13, 0.1, 0.09, 0.015, hs3ResOlive.Scale(0.9+0.1*float64(i)), hs3ResOlive)
	}
	hs3Tree(m, 0.35, 0.4, 1.3, 1)
	hs3Tree(m, 0.35, 3.6, 1.1, 2)
	if a >= 2 {
		p := v3(2.2, 2.8, 0.05+bz)
		m.LatheAxis(p, v3(0, 0, 1), 0.08, [][2]float64{{0, 0.15}, {1, 0.12}}, 12, hs3ResOlive, true)
		m.BevelBox(W.At(p.X, p.Y, p.Z+0.14), 0.09, 0.08, 0.06, 0.015, hs3ResOlive, hs3ResOlive)
		m.SetMat(MatMetal)
		for _, e := range []float64{-0.03, 0.03} {
			m.Tube(v3(p.X+0.05, p.Y+e, p.Z+0.15), v3(p.X+0.32, p.Y+e, p.Z+0.35), 0.012, 8, hs3Gun)
		}
		m.SetMat(MatPaint)
	}
	m.SetMat(MatMetal)
	fp := v3(3.2, 0.65, 0.05+bz)
	m.Tube(fp, fp.Add(v3(0, 0, 0.6)), 0.012, 6, hexc(0x5a5a50))
	m.SetMat(MatCloth)
	m.Face(pc, fp.Add(v3(0, 0, 0.58)), fp.Add(v3(0.28, 0.06, 0.56)), fp.Add(v3(0.28, 0.06, 0.4)), fp.Add(v3(0, 0, 0.4)))
	m.SetMat(MatPaint)
}

func hs3ResBarracks(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	W := W3()
	a := float64(c.Age)
	g := 1 + 0.06*a
	ol := hs3ResOlive
	tan := hs3ResTan
	dk := hexc(0x3a3a2c)
	pc := c.PC
	m.SetMat(MatGround)
	m.ExtrudeZ(W.At(1.5, 1.5, 0), secOctC(2.95, 2.95, 0.4), 0, 0.05, 0.02, hexc(0x6a5a3a), hexc(0x7a6a42))
	hs3Hill(m, 0.9, 1.5, 0.85, 1.4, 0.75*g, hs3Grass, hexc(0x6a5a3a), 5)
	R := 0.8 * g
	x0, x1 := 0.45, 2.5
	m.SetMat(MatScrap)
	const n = 12
	for i := 0; i < n; i++ {
		a0 := math.Pi * float64(i) / n
		a1 := math.Pi * float64(i+1) / n
		p := func(x, a float64) V3 {
			return v3(x, 1.5+math.Cos(a)*R, 0.05+math.Sin(a)*R)
		}
		col := ol.Scale(0.95 + 0.06*float64(i%2))
		m.Face(col, p(x0, a0), p(x1, a0), p(x1, a1), p(x0, a1))
	}
	m.SetMat(MatPaint)
	for i := 0; i <= 5; i++ {
		x := x0 + 0.05 + float64(i)*(x1-x0-0.1)/5
		for k := 0; k < n; k++ {
			a0, a1 := math.Pi*float64(k)/n, math.Pi*float64(k+1)/n
			p := func(xx, a float64) V3 {
				return v3(xx, 1.5+math.Cos(a)*(R+0.012), 0.05+math.Sin(a)*(R+0.012))
			}
			m.Face(ol.Scale(0.8), p(x-0.012, a0), p(x+0.012, a0), p(x+0.012, a1), p(x-0.012, a1))
		}
	}
	var fw []V3
	for i := 0; i <= n; i++ {
		ang := math.Pi * float64(i) / n
		fw = append(fw, v3(x1+0.01, 1.5+math.Cos(ang)*R, 0.05+math.Sin(ang)*R))
	}
	m.SetMat(MatFerro)
	m.Face(tan, fw...)
	m.SetMat(MatFlat)
	m.BevelBox(W.At(x1+0.03, 1.5, 0.05+0.27), 0.02, 0.22, 0.27, 0.01, hexc(0x14140e), hexc(0x14140e))
	m.SetMat(MatPaint)
	m.BevelBox(W.At(x1+0.04, 1.5, 0.05+0.57), 0.02, 0.28, 0.03, 0.01, hs3ResOrange, hs3ResOrange)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(W.At(x1+0.04, 1.5+d*0.25, 0.05+0.27), 0.02, 0.03, 0.27, 0.01, hs3ResOrange, hs3ResOrange)
	}
	m.Face(pc, v3(x1+0.062, 1.3, 0.66), v3(x1+0.062, 1.7, 0.66), v3(x1+0.062, 1.7, 0.7), v3(x1+0.062, 1.3, 0.7))
	m.GlowDot(hexc(0xffb050), v3(x1+0.06, 1.5, 0.75), 0.03)
	for i := 0; i < 3; i++ {
		x := 1.0 + float64(i)*0.5
		p := v3(x, 1.5+R*math.Cos(0.9)+0.01, 0.05+R*math.Sin(0.9))
		nrm := v3(0, math.Cos(0.9), math.Sin(0.9))
		m.LatheAxis(p, nrm, 0.02, [][2]float64{{0, 0.08}, {1, 0.07}}, 12, dk, true)
		m.Glow(hexc(0xffd090).Scale(0.6), p.Add(nrm.Mul(0.021)).Add(v3(-0.05, 0, 0)), p.Add(nrm.Mul(0.021)).Add(v3(0, 0.03, -0.04)), p.Add(nrm.Mul(0.021)).Add(v3(0.05, 0, 0)), p.Add(nrm.Mul(0.021)).Add(v3(0, -0.03, 0.04)))
	}
	m.SetMat(MatMetal)
	m.Tube(v3(1.2, 1.5, 0.05+R), v3(1.2, 1.5, 0.05+R+0.4+0.1*a), 0.01, 5, hexc(0x5a5a50))
	m.Tube(v3(1.9, 1.3, 0.05+R-0.02), v3(1.9, 1.3, 0.05+R+0.2), 0.04, 8, hexc(0x5a5a50))
	m.GlowDot(hexc(0xff4030), v3(1.2, 1.5, 0.05+R+0.42+0.1*a), 0.025)
	m.SetMat(MatCloth)
	tp := []V3{v3(2.55, 0.15, 0.6), v3(2.95, 0.15, 0.55), v3(2.95, 0.75, 0.55), v3(2.55, 0.75, 0.6)}
	m.Face(hexc(0x8a8060), tp...)
	m.SetMat(MatMetal)
	for _, p := range tp {
		m.Tube(v3(p.X, p.Y, 0.05), p, 0.01, 5, hexc(0x5a5a50))
	}
	m.SetMat(MatCloth)
	exuHDSandbags(m, v3(2.85, 2.1, 0.05), v3(2.85, 2.85, 0.05), 2, hexc(0x9a8a62))
	m.SetMat(MatPaint)
	m.BevelBox(W.At(2.75, 0.45, 0.13), 0.1, 0.09, 0.08, 0.014, ol, ol.Scale(1.05))
	m.BevelBox(W.At(2.75, 0.45, 0.27), 0.08, 0.07, 0.06, 0.012, tan, tan.Scale(1.05))
	if a >= 2 {
		hs3Tree(m, 0.3, 2.7, 1.0, 4)
	}
	m.SetMat(MatMetal)
	fp := v3(2.65, 2.75, 0.05)
	m.Tube(fp, fp.Add(v3(0, 0, 0.8)), 0.012, 6, hexc(0x5a5a50))
	m.SetMat(MatCloth)
	m.Face(pc, fp.Add(v3(0, 0, 0.78)), fp.Add(v3(0.25, 0.05, 0.76)), fp.Add(v3(0.25, 0.05, 0.6)), fp.Add(v3(0, 0, 0.6)))
	m.SetMat(MatPaint)
}

func hwcSpike(m *Mesh, b, d V3, l, r float64, col RGB) {
	m.LatheAxis(b, d.Norm(), l, [][2]float64{{0, r}, {0.45, r * 0.55}, {1, 0}}, 6, col, false)
}

func hwcSpikeRow(m *Mesh, a, b, d V3, n int, l, r float64, col RGB) {
	for i := 0; i < n; i++ {
		t := (float64(i) + 0.5) / float64(n)
		hwcSpike(m, lerp3(a, b, t), d, l*(0.85+0.15*math.Sin(float64(i)*2.3)), r, col)
	}
}

func hwcHorn(m *Mesh, pts []V3, r0 float64, n int, col RGB) {
	m.TubePath(Spline(pts, 3), r0, r0*0.08, n, col)
}

func hwcSkull(m *Mesh, p, fwd V3, r float64, col RGB) {
	f := FrameAlong(p, p.Add(fwd), v3(0, 0, 1))
	m.Sphere(p.X, p.Y, p.Z, r, 8, col)
	m.BevelBox(f.At(r*0.45, 0, -r*0.6), r*0.42, r*0.5, r*0.3, r*0.14, col.Scale(0.9), col)
	for _, d := range []float64{-1, 1} {
		e := f.P(r*0.9, d*r*0.36, r*0.02)
		m.Face(hwcHole, e.Add(f.Y.Mul(r*0.22)), e.Add(f.Z.Mul(r*0.2)), e.Sub(f.Y.Mul(r*0.2)), e.Sub(f.Z.Mul(r*0.22)))
	}
	nz := f.P(r*0.92, 0, -r*0.3)
	m.Face(hwcHole, nz.Add(f.Z.Mul(r*0.14)), nz.Add(f.Y.Mul(r*0.09)), nz.Sub(f.Y.Mul(r*0.09)))
	for i := -2; i <= 2; i++ {
		q := f.P(r*0.875, float64(i)*r*0.17, -r*0.62)
		m.Face(hwcHole, q.Add(f.Y.Mul(r*0.02)), q.Add(f.Y.Mul(r*0.02)).Add(f.Z.Mul(r*0.2)), q.Sub(f.Y.Mul(r*0.02)).Add(f.Z.Mul(r*0.2)), q.Sub(f.Y.Mul(r*0.02)))
	}
}

func hwcChain(m *Mesh, a, b V3, sag, link float64, col RGB) {
	l := b.Sub(a).Len()
	n := int(l / (link * 0.8))
	if n < 2 {
		n = 2
	}
	at := func(t float64) V3 {
		return lerp3(a, b, t).Add(v3(0, 0, -sag*4*t*(1-t)))
	}
	for i := 0; i < n; i++ {
		t := (float64(i) + 0.5) / float64(n)
		p := at(t)
		d := at(math.Min(1, t+0.01)).Sub(at(math.Max(0, t-0.01))).Norm()
		side := d.Cross(v3(0, 0, 1))
		if side.Len() < 1e-6 {
			side = v3(1, 0, 0)
		}
		ax := side.Norm()
		if i%2 == 1 {
			ax = d.Cross(ax).Norm()
		}
		m.Torus(p, ax, link*0.36, link*0.1, 6, 4, col)
	}
}

func hwcBanner(m *Mesh, top, u V3, w, h float64, cloth, bar RGB) {
	u = u.Norm()
	dn := v3(0, 0, -1)
	m.SetMat(MatMetal)
	m.Tube(top.Sub(u.Mul(w*0.6)), top.Add(u.Mul(w*0.6)), w*0.04, 6, bar)
	m.SetMat(MatCloth)
	p := func(x, y float64) V3 {
		return top.Add(u.Mul(x * w / 2)).Add(dn.Mul(y * h))
	}
	m.Face(cloth, p(-1, 0.02), p(1, 0.02), p(1, 0.85), p(-1, 0.85))
	m.Face(cloth, p(-1, 0.85), p(-0.1, 0.85), p(-0.55, 1))
	m.Face(cloth, p(0.1, 0.85), p(1, 0.85), p(0.55, 1))
}

var (
	hwcLootedL  = 2.2
	hwcFightaL  = 2.4
	hwcOkSkin   = hexc(0x4e7a24)
	hwcOkSkinD  = hexc(0x3a5c1a)
	hwcOkLeath  = hexc(0x5a3e26)
	hwcOkCloth  = hexc(0x4a4030)
	hwcOkRust   = hexc(0x7a4a2a)
	hwcOkIron   = hexc(0x5a5650)
	hwcOkRed    = hexc(0xb02018)
	hwcOkYellow = hexc(0xd8a820)
	hwcOkBlack  = hexc(0x1a1612)
	hwcOkTooth  = hexc(0xe8e0c8)
	hwcOkEye    = hexc(0xff3010)
)

func hwcChecks(m *Mesh, a, b, nrm, up V3, sz float64, c1, c2 RGB) {
	l := b.Sub(a).Len()
	d := b.Sub(a).Norm()
	n := int(l / sz)
	o := nrm.Norm().Mul(0.002)
	up = up.Norm()
	for i := 0; i < n; i++ {
		for r := 0; r < 2; r++ {
			col := c1
			if (i+r)%2 == 1 {
				col = c2
			}
			p := a.Add(d.Mul(float64(i) * sz)).Add(up.Mul(float64(r) * sz)).Add(o)
			m.Face(col, p, p.Add(d.Mul(sz)), p.Add(d.Mul(sz)).Add(up.Mul(sz)), p.Add(up.Mul(sz)))
		}
	}
}

func hwcGlyph(m *Mesh, ctr, u, w V3, r, th float64, col RGB) {
	u, w = u.Norm(), w.Norm()
	n := u.Cross(w).Norm()
	f := Frame{ctr, u, n, w}
	sk := [][2]float64{{-0.55, -0.15}, {-0.7, 0.25}, {-0.5, 0.65}, {0, 0.8}, {0.5, 0.65}, {0.7, 0.25}, {0.55, -0.15}, {0.75, -0.35}, {0.6, -0.75}, {-0.6, -0.75}, {-0.75, -0.35}}
	for i := range sk {
		sk[i] = [2]float64{sk[i][0] * r, sk[i][1] * r}
	}
	m.Extrude(f, sk, -th/2, th/2, th*0.3, col.Scale(0.85), col)
	front := th/2 + 0.002
	for _, d := range []float64{-1, 1} {
		m.Face(hwcOkBlack, f.P(d*0.1*r, front, 0.4*r), f.P(d*0.5*r, front, 0.45*r), f.P(d*0.42*r, front, 0.1*r), f.P(d*0.12*r, front, 0.18*r))
	}
	m.Face(hwcOkBlack, f.P(-0.08*r, front, -0.02*r), f.P(0.08*r, front, -0.02*r), f.P(0, front, 0.12*r))
	m.Face(hwcOkBlack, f.P(-0.55*r, front, -0.25*r), f.P(0.55*r, front, -0.25*r), f.P(0.5*r, front, -0.6*r), f.P(-0.5*r, front, -0.6*r))
	for i := 0; i < 5; i++ {
		x := (-0.4 + float64(i)*0.2) * r
		m.Face(hwcOkTooth, f.P(x-0.07*r, front+0.001, -0.27*r), f.P(x+0.07*r, front+0.001, -0.27*r), f.P(x+0.06*r, front+0.001, -0.42*r), f.P(x-0.06*r, front+0.001, -0.42*r))
		m.Face(hwcOkTooth, f.P(x-0.06*r, front+0.001, -0.58*r), f.P(x+0.06*r, front+0.001, -0.58*r), f.P(x+0.07*r, front+0.001, -0.46*r), f.P(x-0.07*r, front+0.001, -0.46*r))
	}
}

func hwcScrap(m *Mesh, f Frame, hx, hz, th float64, col RGB, rivet bool) {
	m.BevelBox(f, hx, th, hz, th*0.6, col.Scale(0.9), col)
	if rivet {
		for _, a := range []float64{-1, 1} {
			for _, b := range []float64{-1, 1} {
				m.Stud(f.P(a*(hx-0.02), th, b*(hz-0.02)), f.Y, 0.012, 0.008, hwcOkIron.Scale(1.2))
			}
		}
	}
}

func hwcBrbFort(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	W := WorldFrame()
	rust := hwcOkRust
	iron := hwcOkIron
	plank := hexc(0x6a4a2a)
	red := hwcOkRed
	yel := hwcOkYellow
	blk := hwcOkBlack
	pc := c.PC
	cx, cy := s/2, s/2
	m.SetMat(MatGround)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.96, s*0.96, s*0.2), 0, 0.06, 0.02, hexc(0x5a4a34), hexc(0x6a5a40))
	H := 1.05 + 0.1*ag
	m.SetMat(MatScrap)
	body := [][2]float64{{-0.85, -0.7}, {0.8, -0.75}, {0.9, 0.65}, {-0.8, 0.75}}
	m.ExtrudeZ(W.At(cx-0.05, cy-0.05, 0.06), body, 0, H, 0.03, rust, rust.Scale(1.1))
	m.ExtrudeZ(W.At(cx-0.12, cy-0.12, 0.06+H).Yaw(0.1), [][2]float64{{-0.62, -0.52}, {0.6, -0.58}, {0.66, 0.52}, {-0.58, 0.58}}, 0, 0.45+0.08*ag, 0.025, iron, iron.Scale(1.1))
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{0.7, 0.3}, {0.7, -0.4}, {0.1, 0.66}, {-0.45, 0.66}} {
		b := v3(cx+q[0]*1.12, cy+q[1]*1.0, 0.06+H-0.25)
		m.Tube(b, v3(cx+q[0]*0.95, cy+q[1]*0.9, 0.06+H+0.02), 0.02, 4, plank)
	}
	m.SetMat(MatScrap)
	type wall struct{ o, u, n V3 }
	walls := []wall{{v3(cx+0.85, cy-0.05, 0), v3(0, 1, 0), v3(1, 0, 0)}, {v3(cx-0.05, cy+0.7, 0), v3(-1, 0, 0), v3(0, 1, 0)}}
	cols := []RGB{hexc(0x8a5a32), iron.Scale(1.15), hexc(0x6a6a40), red.Scale(0.8), hexc(0x9a7040)}
	for wi, w := range walls {
		fr := Frame{w.o, w.u, w.n, v3(0, 0, 1)}
		for k := 0; k < 4; k++ {
			x := -0.55 + float64(k)*0.36
			z := 0.3 + 0.35*float64((k+wi)%2)
			if wi == 1 && math.Abs(x) < 0.3 {
				continue
			}
			m.SetMat(MatScrap)
			hwcScrap(m, Frame{fr.P(x, 0.035, z), fr.X, fr.Y, fr.Z}.Pitch(0.06*float64(k%3-1)), 0.15, 0.13, 0.012, cols[(k+wi*2)%len(cols)], true)
		}
		m.SetMat(MatPaint)
		hwcChecks(m, fr.P(-0.75, 0.05, H-0.12), fr.P(0.75, 0.05, H-0.12), fr.Y, fr.Z, 0.06, yel, blk)
		if wi == 0 {
			m.SetMat(MatFlat)
			for _, x := range []float64{-0.35, 0.05, 0.42} {
				m.Glow(hexc(0xffa030), fr.P(x-0.06, 0.06, 0.78), fr.P(x+0.06, 0.06, 0.78), fr.P(x+0.05, 0.06, 0.83), fr.P(x-0.05, 0.06, 0.83))
			}
			m.SetMat(MatPaint)
			m.Face(red, fr.P(-0.8, 0.052, 0.12), fr.P(0.8, 0.052, 0.12), fr.P(0.8, 0.052, 0.2), fr.P(-0.8, 0.052, 0.24))
		} else {
			m.SetMat(MatMetal)
			m.BevelBox(Frame{fr.P(0, 0.05, 0.4), fr.X, fr.Y, fr.Z}, 0.34, 0.04, 0.34, 0.02, iron.Scale(0.8), iron)
			m.SetMat(MatFlat)
			m.Face(hexc(0x1a1008), fr.P(-0.28, 0.092, 0.08), fr.P(0.28, 0.092, 0.08), fr.P(0.28, 0.092, 0.66), fr.P(-0.28, 0.092, 0.66))
			for i := 0; i < 6; i++ {
				x := -0.25 + float64(i)*0.1
				m.Face(hwcOkTooth, fr.P(x-0.045, 0.095, 0.66), fr.P(x+0.045, 0.095, 0.66), fr.P(x, 0.095, 0.48))
				m.Face(hwcOkTooth, fr.P(x-0.045+0.05, 0.095, 0.08), fr.P(x+0.045+0.05, 0.095, 0.08), fr.P(x+0.05, 0.095, 0.24))
			}
			m.SetMat(MatMetal)
			exuHDRivets(m, fr.P(-0.32, 0.09, 0.72), fr.P(0.32, 0.09, 0.72), fr.Y, 0.08, 0.014, iron.Scale(1.3))
			m.SetMat(MatPaint)
			hwcGlyph(m, fr.P(0, 0.06, 0.92), fr.X, fr.Z, 0.15, 0.02, yel)
		}
	}
	m.SetMat(MatMetal)
	hwcSpikeRow(m, v3(cx+0.86, cy-0.75, 0.06+H), v3(cx+0.86, cy+0.6, 0.06+H), v3(0.6, 0, 1), 6, 0.16, 0.022, iron.Scale(1.3))
	hwcSpikeRow(m, v3(cx-0.8, cy+0.72, 0.06+H), v3(cx+0.8, cy+0.66, 0.06+H), v3(0, 0.6, 1), 6, 0.16, 0.022, iron.Scale(1.3))
	hwcBanner(m, v3(cx+0.9, cy-0.52, 0.06+H-0.04), v3(0, 1, 0), 0.3, 0.62, pc, plank)
	m.SetMat(MatFlat)
	hwcGlyph(m, v3(cx+0.905, cy-0.52, 0.06+H-0.3), v3(0, 1, 0), v3(0, 0, 1), 0.1, 0.001, blk)
	gp := v3(cx+0.1, cy+0.1, 0.06+H+0.45+0.08*ag)
	gu := v3(-1, 1, 0).Norm()
	gn := v3(1, 1, 0).Norm()
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.Tube(gp.Add(gu.Mul(d*0.25)).Add(v3(0, 0, -0.5)), gp.Add(gu.Mul(d*0.25)).Add(v3(0, 0, 0.1)), 0.025, 6, plank)
	}
	m.SetMat(MatPaint)
	hwcGlyph(m, gp.Add(v3(0, 0, 0.32)).Add(gn.Mul(0.03)), gu, v3(0, 0, 1), 0.42, 0.05, hexc(0xd8d0b8))
	for i, q := range [][2]float64{{-0.5, -0.4}, {0.15, -0.55}, {-0.55, 0.25}} {
		b := v3(cx+q[0], cy+q[1], 0.06+H+0.45+0.08*ag)
		fh := 0.7 + 0.15*float64(i%2) + 0.1*ag
		m.SetMat(MatMetal)
		m.Tube(b, b.Add(v3(0, 0, fh)), 0.014, 5, plank)
		hwcSpike(m, b.Add(v3(0, 0, fh)), v3(0, 0, 1), 0.08, 0.016, iron.Scale(1.3))
		m.SetMat(MatCloth)
		t := b.Add(v3(0, 0, fh-0.03))
		m.Face(pc, t, t.Add(gn.Mul(0.28)), t.Add(gn.Mul(0.26)).Add(v3(0, 0, -0.22)), t.Add(v3(0, 0, -0.24)))
		m.SetMat(MatFlat)
		hwcGlyph(m, t.Add(gn.Mul(0.13)).Add(v3(0, 0, -0.115)).Add(gu.Mul(0.003)), gn, v3(0, 0, 1), 0.07, 0.001, blk)
	}
	ch := v3(cx-0.55, cy-0.45, 0.06+H)
	m.SetMat(MatMetal)
	m.Tube(ch, ch.Add(v3(0, 0, 0.6+0.1*ag)), 0.06, 8, iron.Scale(0.8))
	m.LatheAxis(ch.Add(v3(0, 0, 0.6+0.1*ag)), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.075}, {1, 0.08}}, 8, rust, true)
	m.SetMat(MatFlat)
	for k := 0; k < 3; k++ {
		p := ch.Add(v3(-0.06*float64(k), 0.05*float64(k), 0.75+0.1*ag+0.16*float64(k)))
		m.Sphere(p.X, p.Y, p.Z, 0.09+0.04*float64(k), 6, hexc(0x2a2624).Scale(1+0.15*float64(k)))
	}
	for i, q := range [][3]float64{{0.75, -0.75, 0.12}, {-0.8, 0.72, -0.1}} {
		b := v3(cx+q[0], cy+q[1], 0.06)
		th := 1.5 + 0.2*ag + 0.1*float64(i)
		lean := v3(q[2], -q[2]*0.5, 0)
		top := b.Add(v3(0, 0, th)).Add(lean.Mul(th))
		m.SetMat(MatMetal)
		for _, o := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			p0 := b.Add(v3(o[0]*0.16, o[1]*0.16, 0))
			p1 := top.Add(v3(o[0]*0.12, o[1]*0.12, 0))
			m.Tube(p0, p1, 0.022, 5, plank)
		}
		for k := 1; k < 3; k++ {
			z := float64(k) / 3
			a0 := lerp3(b.Add(v3(-0.16, -0.16, 0)), top.Add(v3(-0.12, -0.12, 0)), z-0.15)
			a1 := lerp3(b.Add(v3(0.16, -0.16, 0)), top.Add(v3(0.12, -0.12, 0)), z+0.15)
			m.Tube(a0, a1, 0.014, 4, plank.Scale(0.85))
			a2 := lerp3(b.Add(v3(0.16, -0.16, 0)), top.Add(v3(0.12, -0.12, 0)), z-0.15)
			a3 := lerp3(b.Add(v3(0.16, 0.16, 0)), top.Add(v3(0.12, 0.12, 0)), z+0.15)
			m.Tube(a2, a3, 0.014, 4, plank.Scale(0.85))
		}
		m.SetMat(MatPlank)
		m.BevelBox(Frame{top, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.22, 0.22, 0.025, 0.008, plank, plank.Scale(1.1))
		m.SetMat(MatScrap)
		for _, o := range [][3]float64{{0.22, 0, 0}, {0, 0.22, 1}} {
			f := Frame{top.Add(v3(o[0], o[1], 0.09)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
			if o[2] == 1 {
				f = Frame{top.Add(v3(o[0], o[1], 0.09)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
			}
			hwcScrap(m, f.Pitch(0.05), 0.2, 0.07, 0.01, cols[i*2%len(cols)], false)
		}
		m.SetMat(MatMetal)
		for _, o := range [][2]float64{{-1, -1}, {1, 1}} {
			m.Tube(top.Add(v3(o[0]*0.18, o[1]*0.18, 0)), top.Add(v3(o[0]*0.16, o[1]*0.16, 0.3)), 0.012, 4, plank)
		}
		m.ExtrudeZ(W.At(top.X, top.Y, top.Z+0.3).Yaw(0.2), [][2]float64{{-0.26, -0.24}, {0.26, -0.26}, {0.24, 0.26}, {-0.24, 0.24}}, 0, 0.03, 0.01, rust, rust.Scale(1.1))
		g := top.Add(v3(0.16, 0.16, 0.14))
		m.BevelBox(Frame{g, gn, gu, v3(0, 0, 1)}, 0.05, 0.03, 0.03, 0.01, hexc(0x34302a), hexc(0x34302a))
		for _, z := range []float64{-0.01, 0.01} {
			m.Tube(g.Add(v3(0, 0, z)), g.Add(gn.Mul(0.18)).Add(v3(0, 0, z)), 0.01, 5, hexc(0x34302a))
		}
	}
	m.SetMat(MatMetal)
	var prevP V3
	have := false
	for i := 0; i < 16; i++ {
		a := float64(i)/16*2*math.Pi + 0.2
		if math.Cos(a-math.Pi/4) > 0.75 {
			have = false
			continue
		}
		p := v3(cx+math.Cos(a)*s*0.45, cy+math.Sin(a)*s*0.45, 0.04)
		o := v3(math.Cos(a), math.Sin(a), 0)
		hwcSpike(m, p, o.Mul(0.5).Add(v3(0, 0, 1)), 0.3+0.06*math.Sin(float64(i)*2.1), 0.03, plank)
		if have {
			for _, z := range []float64{0.12, 0.2} {
				a0, a1 := prevP.Add(v3(0, 0, z)), p.Add(v3(0, 0, z))
				mid := lerp3(a0, a1, 0.5).Add(v3(0, 0, -0.04))
				m.Tube(a0, mid, 0.006, 4, iron.Scale(1.2))
				m.Tube(mid, a1, 0.006, 4, iron.Scale(1.2))
			}
		}
		prevP, have = p, true
	}
	for i, q := range [][2]float64{{0.6, 0.55}, {0.72, 0.4}, {0.5, 0.68}} {
		p := v3(cx+q[0], cy+q[1], 0.06)
		m.LatheAxis(p, v3(0, 0, 1), 0.16, [][2]float64{{0, 0.06}, {0.1, 0.065}, {0.9, 0.065}, {1, 0.06}}, 10, []RGB{red, iron, yel}[i], true)
	}
	if c.Age >= 2 {
		tb := v3(cx-0.35, cy-0.3, 0.06+H+0.45+0.08*ag)
		m.SetMat(MatScrap)
		m.ExtrudeZ(W.At(tb.X, tb.Y, tb.Z).Yaw(-0.1), [][2]float64{{-0.2, -0.18}, {0.18, -0.2}, {0.2, 0.18}, {-0.18, 0.2}}, 0, 0.55, 0.02, iron, iron.Scale(1.1))
		m.SetMat(MatPaint)
		hwcChecks(m, tb.Add(v3(-0.18, 0.205, 0.4)), tb.Add(v3(0.18, 0.2, 0.4)), v3(0, 1, 0), v3(0, 0, 1), 0.05, yel, blk)
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			g := tb.Add(v3(0.1, d*0.1, 0.62))
			m.BevelBox(Frame{g, gn, gu, v3(0, 0, 1)}, 0.1, 0.06, 0.06, 0.015, rust, rust)
			m.LatheAxis(g, gn.Add(v3(0, 0, 0.15)).Norm(), 0.45, [][2]float64{{0, 0.05}, {0.8, 0.045}, {1, 0.06}}, 10, hexc(0x34302a), true)
		}
		m.SetMat(MatCloth)
		ft := tb.Add(v3(-0.15, -0.15, 0.55))
		m.SetMat(MatMetal)
		m.Tube(ft, ft.Add(v3(0, 0, 0.5)), 0.012, 5, plank)
		m.SetMat(MatCloth)
		m.Face(red, ft.Add(v3(0, 0, 0.48)), ft.Add(v3(0, 0, 0.48)).Add(gn.Mul(0.3)), ft.Add(v3(0, 0, 0.3)).Add(gn.Mul(0.26)), ft.Add(v3(0, 0, 0.28)))
	}
}

func hwcBoyzHut(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	ag := float64(c.Age)
	W := WorldFrame()
	rust := hwcOkRust
	iron := hwcOkIron
	plank := hexc(0x6a4a2a)
	red := hwcOkRed
	yel := hwcOkYellow
	blk := hwcOkBlack
	pc := c.PC
	cx, cy := s/2, s/2
	m.SetMat(MatGround)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.94, s*0.94, s*0.15), 0, 0.05, 0.015, hexc(0x5a4a34), hexc(0x6a5a40))
	type hut struct{ x, y, hx, hy, h, roofA float64 }
	huts := []hut{{cx - 0.1, cy - 0.05, 0.55, 0.5, 0.75 + 0.06*ag, 0.35}, {cx + 0.45, cy - 0.55, 0.32, 0.3, 0.55 + 0.05*ag, -0.4}}
	cols := []RGB{hexc(0x8a5a32), iron.Scale(1.15), hexc(0x6a6a40), red.Scale(0.85), hexc(0x9a7040)}
	for hi, h := range huts {
		m.SetMat(MatScrap)
		m.BevelBox(W.At(h.x, h.y, 0.05+h.h/2), h.hx, h.hy, h.h/2, 0.02, rust, rust)
		for k := 0; k < 3; k++ {
			t := -0.6 + float64(k)*0.6
			m.SetMat(MatScrap)
			hwcScrap(m, Frame{v3(h.x+h.hx+0.005, h.y+t*h.hy, 0.05+h.h*(0.35+0.25*float64((k+hi)%2))), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}.Pitch(0.05*float64(k-1)), h.hy*0.3, h.h*0.22, 0.01, cols[(k+hi)%len(cols)], true)
			if hi == 0 && k == 1 {
				continue
			}
			hwcScrap(m, Frame{v3(h.x+t*h.hx, h.y+h.hy+0.005, 0.05+h.h*(0.3+0.3*float64((k+1)%2))), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}.Pitch(0.06*float64(1-k)), h.hx*0.3, h.h*0.2, 0.01, cols[(k+2+hi)%len(cols)], true)
		}
		rz := 0.05 + h.h
		lift := 0.3 + 0.03*ag
		sgn := 1.0
		if h.roofA < 0 {
			sgn = -1
		}
		a := v3(h.x-h.hx-0.08, h.y-sgn*(h.hy+0.08), rz)
		b := v3(h.x+h.hx+0.08, h.y-sgn*(h.hy+0.08), rz)
		cc := v3(h.x+h.hx+0.08, h.y+sgn*(h.hy+0.08), rz+lift)
		d := v3(h.x-h.hx-0.08, h.y+sgn*(h.hy+0.08), rz+lift)
		m.SetMat(MatMetal)
		n := 7
		for i := 0; i < n; i++ {
			t0, t1 := float64(i)/float64(n), float64(i+1)/float64(n)
			col := iron.Scale(1.05)
			if i%3 == 1 {
				col = rust.Scale(1.1)
			}
			m.Face(col, lerp3(a, b, t0), lerp3(a, b, t1), lerp3(d, cc, t1), lerp3(d, cc, t0))
			m.Face(col.Scale(0.75), lerp3(a, b, t1), lerp3(a, b, t1).Add(v3(0, 0, -0.025)), lerp3(d, cc, t1).Add(v3(0, 0, -0.025)), lerp3(d, cc, t1))
		}
		m.SetMat(MatScrap)
		for _, x := range []float64{h.x - h.hx, h.x + h.hx} {
			m.Face(rust.Scale(0.9), v3(x, h.y-sgn*h.hy, rz), v3(x, h.y+sgn*h.hy, rz), v3(x, h.y+sgn*h.hy, rz+lift*0.9))
		}
		m.SetMat(MatMetal)
		for _, t := range []float64{0.1, 0.5, 0.9} {
			m.Stud(lerp3(a, b, t).Add(v3(0, 0, 0.006)), v3(0, 0, 1), 0.015, 0.01, iron.Scale(1.3))
			m.Stud(lerp3(d, cc, t).Add(v3(0, 0, 0.006)), v3(0, 0, 1), 0.015, 0.01, iron.Scale(1.3))
		}
	}
	h := huts[0]
	fr := Frame{v3(h.x, h.y+h.hy, 0.05), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.SetMat(MatPlank)
	m.BevelBox(Frame{fr.P(0, 0.02, 0.27), fr.X, fr.Y, fr.Z}, 0.2, 0.02, 0.27, 0.01, plank, plank)
	m.SetMat(MatFlat)
	m.Face(hexc(0x140c06), fr.P(-0.15, 0.042, 0.02), fr.P(0.15, 0.042, 0.02), fr.P(0.15, 0.042, 0.46), fr.P(-0.15, 0.042, 0.46))
	m.SetMat(MatPaint)
	hwcGlyph(m, fr.P(0, 0.04, 0.62), fr.X, fr.Z, 0.11, 0.02, hexc(0xd8d0b8))
	hwcChecks(m, fr.P(-0.5, 0.012, h.h-0.1), fr.P(0.5, 0.012, h.h-0.1), fr.Y, fr.Z, 0.045, yel, blk)
	m.SetMat(MatPaint)
	fx := h.x + h.hx + 0.016
	m.Face(red, v3(fx, h.y-0.4, 0.12), v3(fx, h.y+0.45, 0.12), v3(fx, h.y+0.45, 0.2), v3(fx, h.y-0.4, 0.24))
	m.SetMat(MatFlat)
	for _, y := range []float64{-0.2, 0.2} {
		m.Glow(hexc(0xffa030), v3(fx+0.001, h.y+y-0.06, 0.55), v3(fx+0.001, h.y+y+0.06, 0.55), v3(fx+0.001, h.y+y+0.05, 0.6), v3(fx+0.001, h.y+y-0.05, 0.6))
	}
	ch := v3(h.x-0.3, h.y-0.2, 0.05+h.h+0.1)
	m.SetMat(MatMetal)
	m.Tube(ch, ch.Add(v3(0.02, 0, 0.45)), 0.045, 8, iron.Scale(0.8))
	m.SetMat(MatFlat)
	for k := 0; k < 2; k++ {
		p := ch.Add(v3(-0.04*float64(k), 0.04*float64(k), 0.56+0.13*float64(k)))
		m.Sphere(p.X, p.Y, p.Z, 0.07+0.03*float64(k), 6, hexc(0x2a2624).Scale(1+0.2*float64(k)))
	}
	m.SetMat(MatMetal)
	for i, q := range [][3]float64{{0.65, 0.55, 0}, {0.8, 0.42, 0}, {0.72, 0.5, 0.17}} {
		p := v3(cx+q[0], cy+q[1], 0.05+q[2])
		m.LatheAxis(p, v3(0, 0, 1), 0.16, [][2]float64{{0, 0.06}, {0.1, 0.065}, {0.9, 0.065}, {1, 0.06}}, 10, []RGB{red, iron, yel}[i], true)
	}
	m.SetMat(MatPlank)
	m.BevelBox(W.At(cx+0.45, cy+0.75, 0.13), 0.09, 0.09, 0.08, 0.01, plank, plank.Scale(1.1))
	m.BevelBox(W.At(cx+0.25, cy+0.8, 0.11).Yaw(0.3), 0.07, 0.07, 0.06, 0.01, plank.Scale(0.9), plank)
	fp := v3(h.x+0.25, h.y+0.2, 0.05+h.h+0.2)
	m.SetMat(MatMetal)
	m.Tube(fp.Add(v3(0, 0, -0.25)), fp.Add(v3(0, 0, 0.7+0.1*ag)), 0.014, 5, plank)
	m.SetMat(MatCloth)
	t := fp.Add(v3(0, 0, 0.67+0.1*ag))
	gn := v3(1, 1, 0).Norm()
	m.Face(pc, t, t.Add(gn.Mul(0.3)), t.Add(gn.Mul(0.27)).Add(v3(0, 0, -0.24)), t.Add(v3(0, 0, -0.26)))
	m.SetMat(MatFlat)
	hwcGlyph(m, t.Add(gn.Mul(0.14)).Add(v3(0, 0, -0.125)).Add(v3(-1, 1, 0).Norm().Mul(0.003)), gn, v3(0, 0, 1), 0.075, 0.001, blk)
	if c.Age >= 2 {
		b := v3(cx-0.7, cy+0.65, 0.05)
		m.SetMat(MatMetal)
		for _, o := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.Tube(b.Add(v3(o[0]*0.1, o[1]*0.1, 0)), b.Add(v3(o[0]*0.08+0.05, o[1]*0.08, 1.0)), 0.018, 5, plank)
		}
		m.SetMat(MatPlank)
		m.BevelBox(W.At(b.X+0.05, b.Y, 1.06), 0.16, 0.16, 0.02, 0.006, plank, plank)
		m.SetMat(MatScrap)
		m.BevelBox(W.At(b.X+0.05, b.Y+0.15, 1.13), 0.15, 0.01, 0.06, 0.004, rust, rust)
	}
}

func hwiGuardBld(m *Mesh, k BKind, c *SFBCtx) bool {
	if k == BTownCenter {
		exuHDGuardHQ(m, c)
		return true
	}
	return hwiGuardOwn(m, k, c)
}

func hwiGuardOwn(m *Mesh, k BKind, c *SFBCtx) bool {
	if k == BBarracks {
		hwiInfantryCommand(m, c)
		return true
	}
	return false
}

func hwiArch(w, h float64, k int) [][2]float64 {
	r := w
	zs := math.Max(0, h-0.866*w)
	pts := [][2]float64{{-w / 2, 0}, {w / 2, 0}}
	for i := 0; i < k; i++ {
		a := float64(i) / float64(k) * math.Pi / 3
		pts = append(pts, [2]float64{-w/2 + r*math.Cos(a), zs + r*math.Sin(a)})
	}
	for i := 0; i < k; i++ {
		a := 2*math.Pi/3 + float64(i)/float64(k)*math.Pi/3
		pts = append(pts, [2]float64{w/2 + r*math.Cos(a), zs + r*math.Sin(a)})
	}
	return pts
}

func hwiArchH(w, h float64, k int) [][2]float64 {
	p := hwiArch(w, 0, k)
	ith := h / (0.866 * w)
	for i := range p {
		p[i][1] *= ith
	}
	return p
}

func hwiWallFrame(o, along, out V3) Frame {
	return Frame{o, along.Norm(), out.Norm(), out.Norm().Cross(along.Norm()).Norm()}
}

func hwiWindow(m *Mesh, fr Frame, x, z, w, h float64, stone, glow RGB, split bool) {
	g := Frame{fr.P(x, 0, z), fr.X, fr.Y, fr.Z}
	old := m.SetMat(MatCut)
	m.Extrude(g, hwiArch(w*1.3, h+w*0.25, 4), 0, 0.03, 0.008, stone, stone)
	m.SetMat(MatFlat)
	in := hwiArch(w, h, 4)
	pts := make([]V3, len(in))
	for i, q := range in {
		pts[i] = g.P(q[0], 0.032, q[1]+w*0.12)
	}
	m.Glow(glow, pts...)
	dk := stone.Scale(0.55)
	if split {
		m.Groove(g.P(0, 0.034, w*0.12), g.P(0, 0.034, h+w*0.1), fr.Y, w*0.12, dk)
	}
	m.Groove(g.P(-w/2, 0.034, w*0.12+h*0.55), g.P(w/2, 0.034, w*0.12+h*0.55), fr.Y, w*0.08, dk)
	m.SetMat(old)
}

func hwiRose(m *Mesh, fr Frame, x, z, r float64, stone, glow RGB) {
	p := fr.P(x, 0, z)
	old := m.SetMat(MatCut)
	m.LatheAxis(p, fr.Y, 0.035, [][2]float64{{0, r * 1.25}, {1, r * 1.18}}, 16, stone, true)
	m.SetMat(MatFlat)
	pts := make([]V3, 16)
	for i := range pts {
		a := float64(i) / 16 * 2 * math.Pi
		pts[i] = p.Add(fr.Y.Mul(0.037)).Add(fr.X.Mul(math.Cos(a) * r)).Add(fr.Z.Mul(math.Sin(a) * r))
	}
	m.Glow(glow, pts...)
	dk := stone.Scale(0.5)
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * math.Pi
		d := fr.X.Mul(math.Cos(a) * r).Add(fr.Z.Mul(math.Sin(a) * r))
		m.Groove(p.Sub(d), p.Add(d), fr.Y, r*0.07, dk)
	}
	m.LatheAxis(p.Add(fr.Y.Mul(0.036)), fr.Y, 0.006, [][2]float64{{0, r * 0.22}, {1, r * 0.2}}, 10, stone, true)
	m.SetMat(old)
}

func hwiButtress(m *Mesh, fr Frame, x, z0, h, out, w float64, side, top RGB) {
	bf := Frame{fr.P(x, 0, 0), fr.Y, fr.X.Mul(-1), fr.Z}
	prof := [][2]float64{{-0.02, z0}, {out, z0}, {out, z0 + h*0.42}, {out * 0.62, z0 + h*0.62}, {out * 0.62, z0 + h*0.86}, {out * 0.3, z0 + h}, {-0.02, z0 + h}}
	m.Extrude(bf, prof, -w/2, w/2, math.Min(0.02, w*0.2), side, top)
}

func hwiFlyingButtress(m *Mesh, base, wallTop V3, pierH, w float64, side, top RGB) {
	up := v3(0, 0, 1)
	pt := base.Add(up.Mul(pierH))
	m.BevelBox(Frame{base.Add(up.Mul(pierH / 2)), v3(1, 0, 0), v3(0, 1, 0), up}, w*0.7, w*0.7, pierH/2, w*0.15, side, top)
	hwiSpire(m, pt, w*0.55, w*2.4, 6, side)
	f := FrameAlong(pt.Add(v3(0, 0, -w*0.6)), wallTop, up)
	l := wallTop.Sub(pt).Len()
	m.BevelBox(f.At(l/2, 0, 0), l/2+w*0.2, w*0.32, w*0.22, w*0.08, side, top)
}

func hwiSpire(m *Mesh, p V3, r, h float64, n int, col RGB) {
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r}, {0.06, r * 1.12}, {0.1, r * 0.92}, {0.55, r * 0.42}, {1, 0}}, n, col, true)
	m.Sphere(p.X, p.Y, p.Z+h*0.98, r*0.18, 6, col.Scale(1.1))
}

func hwiGable(m *Mesh, f Frame, L, W, H, o float64, roof RGB) {
	g := Frame{f.O, f.Y, f.X.Mul(-1), f.Z}
	m.Extrude(g, [][2]float64{{-W/2 - o, -o * 0.5}, {W/2 + o, -o * 0.5}, {0, H}}, -L/2-o, L/2+o, 0.01, roof, roof.Scale(0.85))
}

func hwiCrest(m *Mesh, fr Frame, s, th float64, col RGB) {
	wing := [][2]float64{{0.08, 0.2}, {0.32, 0.42}, {0.66, 0.56}, {1.0, 0.52}, {0.86, 0.4}, {0.97, 0.31}, {0.76, 0.22}, {0.84, 0.11}, {0.6, 0.03}, {0.62, -0.07}, {0.36, -0.04}, {0.12, -0.16}, {0.07, -0.46}}
	var prof [][2]float64
	for _, q := range wing {
		prof = append(prof, [2]float64{q[0] * s, q[1] * s})
	}
	for i := len(wing) - 1; i >= 0; i-- {
		prof = append(prof, [2]float64{-wing[i][0] * s, wing[i][1] * s})
	}
	rev := make([][2]float64, len(prof))
	for i := range prof {
		rev[i] = prof[len(prof)-1-i]
	}
	m.Extrude(fr, rev, 0, th, th*0.4, col.Scale(0.85), col)
	for _, d := range []float64{-1, 1} {
		head := [][2]float64{{d * 0.03 * s, 0.2 * s}, {d * 0.2 * s, 0.26 * s}, {d * 0.26 * s, 0.38 * s}, {d * 0.14 * s, 0.4 * s}, {d * 0.07 * s, 0.32 * s}}
		if d < 0 {
			for i, j := 0, len(head)-1; i < j; i, j = i+1, j-1 {
				head[i], head[j] = head[j], head[i]
			}
		}
		m.Extrude(fr, head, 0, th*1.3, th*0.4, col.Scale(0.85), col)
	}
}

func hwiBanner(m *Mesh, fr Frame, w, h float64, cloth, trim RGB) {
	old := m.SetMat(MatCloth)
	P := func(x, z float64) V3 {
		return fr.P(x, 0, z)
	}
	m.Face(cloth, P(-w/2, 0), P(w/2, 0), P(w/2, -h), P(0, -h*0.82), P(-w/2, -h))
	m.Face(trim, fr.P(-w/2, 0.003, -h*0.06), fr.P(w/2, 0.003, -h*0.06), fr.P(w/2, 0.003, -h*0.12), fr.P(-w/2, 0.003, -h*0.12))
	m.SetMat(MatMetal)
	m.Tube(fr.P(-w*0.62, 0.01, 0.01), fr.P(w*0.62, 0.01, 0.01), w*0.04, 6, hwiBrass)
	m.SetMat(old)
}

func hwiCrenels(m *Mesh, f Frame, pts [][2]float64, z float64, n int, s float64, side, top RGB) {
	for i := range pts {
		j := (i + 1) % len(pts)
		ang := math.Atan2(pts[j][1]-pts[i][1], pts[j][0]-pts[i][0])
		l := math.Hypot(pts[j][0]-pts[i][0], pts[j][1]-pts[i][1])
		k := max(1, min(n, int(l/(s*2.4))))
		for q := 0; q < k; q++ {
			t := (float64(q) + 0.5) / float64(k)
			x := pts[i][0] + (pts[j][0]-pts[i][0])*t
			y := pts[i][1] + (pts[j][1]-pts[i][1])*t
			m.BevelBox(f.At(x, y, z+s*0.6).Yaw(ang), s*0.75, s*0.4, s*0.6, s*0.12, side, top)
		}
	}
}

func hwiSkull(m *Mesh, p, n V3, r float64, bone RGB) {
	n = n.Norm()
	side := v3(0, 0, 1).Cross(n)
	if side.Len() < 1e-6 {
		side = v3(0, 1, 0)
	}
	side = side.Norm()
	up := n.Cross(side).Norm()
	m.Ellipsoid(p.Sub(up.Mul(r*0.9)), p.Add(up.Mul(r*0.9)), r*0.85, 8, bone)
	m.BevelBox(Frame{p.Sub(up.Mul(r * 0.75)).Add(n.Mul(r * 0.2)), n, side, up}, r*0.5, r*0.45, r*0.3, r*0.12, bone.Scale(0.92), bone)
	for _, d := range []float64{-1, 1} {
		e := p.Add(n.Mul(r * 0.78)).Add(side.Mul(d * r * 0.36)).Add(up.Mul(r * 0.05))
		m.Face(hexc(0x101010), e.Add(side.Mul(-r*0.2)), e.Add(side.Mul(r*0.2)), e.Add(up.Mul(-r*0.3)))
	}
}

func hwiStormAutogun(m *Mesh, c *SFCtx, f Frame, s float64) {
	gun := hwiGun
	old := m.SetMat(MatMetal)
	m.BevelBox(f.At(0.02*s, 0, 0), 0.075*s, 0.03*s, 0.04*s, 0.008*s, gun, gun.Scale(1.2))
	for _, y := range []float64{-0.014, 0.014} {
		m.BevelBox(f.At(0.12*s, y*s, 0.016*s), 0.03*s, 0.012*s, 0.012*s, 0.004*s, gun.Scale(1.1), gun.Scale(1.25))
		m.Tube(f.P(0.15*s, y*s, 0.016*s), f.P(0.19*s, y*s, 0.016*s), 0.009*s, 8, gun.Scale(0.9))
	}
	m.BevelBox(f.At(0.0, 0, -0.05*s), 0.022*s, 0.026*s, 0.022*s, 0.006*s, gun, gun)
	m.BevelBox(f.At(0.03*s, 0, 0.045*s), 0.05*s, 0.01*s, 0.007*s, 0.003*s, hwiBrass, hwiBrass)
	if c.Fight && c.Atk > 0.4 {
		m.GlowDot(hexc(0xffd070), f.P(0.21*s, 0, 0.016*s), 0.03*s)
	}
	m.SetMat(old)
}

func hwiHeavyAutogun(m *Mesh, c *SFCtx, f Frame, s float64, twin bool) {
	old := m.SetMat(MatMetal)
	m.BevelBox(f.At(0, 0, 0), 0.08*s, 0.045*s, 0.045*s, 0.012*s, hwiGun, hwiGun.Scale(1.2))
	ys := []float64{0}
	if twin {
		ys = []float64{-0.022, 0.022}
	}
	for _, y := range ys {
		m.Tube(f.P(0.06*s, y*s, 0.01*s), f.P(0.25*s, y*s, 0.01*s), 0.012*s, 8, hwiGun)
		m.LatheAxis(f.P(0.22*s, y*s, 0.01*s), f.X, 0.05*s, [][2]float64{{0, 0.018 * s}, {1, 0.018 * s}}, 8, hwiGun.Scale(1.25), true)
		if c.Fight && c.Atk > 0.5 {
			m.GlowDot(hexc(0xffd070), f.P(0.29*s, y*s, 0.01*s), 0.035*s)
		}
	}
	m.BevelBox(f.At(-0.02*s, 0, -0.06*s), 0.03*s, 0.03*s, 0.025*s, 0.006*s, hwiBrass, hwiBrass)
	m.SetMat(old)
}

func hwiFlamer(m *Mesh, c *SFCtx, f Frame, s float64) {
	old := m.SetMat(MatMetal)
	m.BevelBox(f.At(0, 0, 0), 0.07*s, 0.04*s, 0.04*s, 0.012*s, hwiGun, hwiGun.Scale(1.2))
	m.LatheAxis(f.P(-0.02*s, 0, -0.06*s), f.X, 0.12*s, [][2]float64{{0, 0.025 * s}, {0.1, 0.03 * s}, {0.9, 0.03 * s}, {1, 0.025 * s}}, 10, hwiBrass, true)
	m.LatheAxis(f.P(0.06*s, 0, 0.01*s), f.X, 0.12*s, [][2]float64{{0, 0.02 * s}, {0.7, 0.018 * s}, {1, 0.026 * s}}, 10, hwiGun, true)
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0x60a0ff), f.P(0.19*s, 0, 0.0), 0.01*s)
	if c.Fight && c.Atk > 0.3 {
		for i := 1; i <= 3; i++ {
			t := float64(i)
			m.GlowDot(hexc(0xffa030), f.P((0.2+0.09*t)*s, 0, (0.01-0.01*t)*s), (0.03+0.02*t)*s)
		}
	}
	m.SetMat(old)
}

func hwiPurity(m *Mesh, p, n V3, s float64) {
	n = n.Norm()
	side := v3(0, 0, 1).Cross(n)
	if side.Len() < 1e-6 {
		side = v3(0, 1, 0)
	}
	side = side.Norm()
	old := m.SetMat(MatCloth)
	for _, d := range []float64{-0.3, 0.3} {
		a := p.Add(side.Mul(d * s)).Add(n.Mul(0.002))
		m.Face(hexc(0xe8dcb4), a.Add(side.Mul(-s*0.22)), a.Add(side.Mul(s*0.22)), a.Add(side.Mul(s*0.18)).Add(v3(0, 0, -s*1.9)), a.Add(side.Mul(-s*0.2)).Add(v3(0, 0, -s*1.7)))
	}
	m.SetMat(MatPaint)
	m.LatheAxis(p, n, s*0.35, [][2]float64{{0, s * 0.55}, {0.6, s * 0.5}, {1, s * 0.3}}, 8, hexc(0xa01818), true)
	m.SetMat(old)
}

func hwiPauldron(m *Mesh, base, ax V3, R, dp float64, armor, rim RGB) {
	m.LatheAxis(base, ax, dp, [][2]float64{{0, R}, {0.3, R * 0.985}, {0.6, R * 0.87}, {0.85, R * 0.62}, {1, R * 0.22}}, 18, armor, true)
	m.LatheAxis(base.Sub(ax.Mul(0.006)), ax, dp*0.27, [][2]float64{{0, R * 1.075}, {0.5, R * 1.085}, {1, R * 1.06}}, 18, rim, true)
}

func hwiLegPA(m *Mesh, hp V3, a, th, sh, w float64, ak, joint RGB) V3 {
	kn := hp.Add(v3(math.Sin(a)*th, 0, -math.Cos(a)*th))
	bend := math.Max(0, -a) * 0.7
	an := kn.Add(v3(math.Sin(a-bend)*sh, 0, -math.Cos(a-bend)*sh))
	if an.Z < 0.075 {
		an.Z = 0.075
	}
	fwd := v3(1, 0, 0)
	old := m.SetMat(MatFlat)
	m.Sphere(hp.X, hp.Y, hp.Z, 0.045*w, 8, joint)
	m.Sphere(kn.X-0.01, kn.Y, kn.Z, 0.038*w, 8, joint)
	m.SetMat(MatPaint)
	m.HDLimb(hp, kn, fwd, 0.12*w, 0.13*w, 0.125*w, 0.14*w, 0.1*w, 0.11*w, 0.03*w, ak)
	sf := m.HDLimb(kn, an, fwd, 0.1*w, 0.11*w, 0.112*w, 0.122*w, 0.092*w, 0.1*w, 0.028*w, ak)
	m.BevelBox(Frame{kn.Add(sf.Z.Mul(0.055 * w)).Add(sf.X.Mul(0.02)), sf.X, sf.Y, sf.Z}, 0.042*w, 0.05*w, 0.016*w, 0.011*w, ak.Scale(1.06), ak.Scale(1.06))
	bf := WorldFrame().At(an.X+0.028*w, an.Y, 0.045*w)
	m.BevelBox(bf, 0.088*w, 0.056*w, 0.046*w, 0.018*w, ak.Scale(0.9), ak)
	m.BevelBox(bf.At(0.07*w, 0, -0.012*w), 0.028*w, 0.047*w, 0.032*w, 0.013*w, ak.Scale(0.95), ak)
	m.SetMat(MatFlat)
	m.BevelBox(bf.At(0, 0, -0.038*w), 0.086*w, 0.05*w, 0.007*w, 0.003, hwiBlk, hwiBlk)
	m.SetMat(old)
	return an
}

type hwiHull struct{ Top, Front, Rear, HalfW float64 }

func hwiBoxtrackHull(m *Mesh, c *SFCtx, col, trim RGB, door bool) hwiHull {
	W := WorldFrame()
	paint, dk := col, col.Scale(0.7)
	m.SetMat(MatPaint)
	path := [][2]float64{{-0.42, 0.035}, {0.3, 0.035}, {0.49, 0.2}, {0.49, 0.245}, {0.45, 0.27}, {-0.46, 0.27}, {-0.5, 0.235}, {-0.5, 0.15}}
	plate := polyInset(path, 0.032)
	phase := 0.0
	if c.Anim == 1 {
		phase = c.Walk * 0.5
	}
	for _, d := range []float64{-1, 1} {
		ya, yb := d*0.215, d*0.355
		if d < 0 {
			ya, yb = yb, ya
		}
		m.SetMat(MatMetal)
		m.TrackLoop(W, path, ya, yb, 0.028, 0.042, phase, hwiGun)
		m.Wheel(W, v3(0.44, d*0.285, 0.225), 0.05, 0.13, 12, hwiGun.Scale(1.2), hwiGun.Scale(0.8))
		m.Wheel(W, v3(-0.455, d*0.285, 0.2), 0.045, 0.13, 12, hwiGun.Scale(1.2), hwiGun.Scale(0.8))
		m.SetMat(MatPaint)
		pa, pb := d*0.22, d*0.342
		if d < 0 {
			pa, pb = pb, pa
		}
		m.Extrude(W, plate, pa, pb, 0.008, paint, paint)
		outer := polyInset(plate, 0.03)
		oa, ob := d*0.342, d*0.35
		if d < 0 {
			oa, ob = ob, oa
		}
		m.Extrude(W, outer, oa, ob, 0.003, paint.Scale(1.04), paint.Scale(1.04))
		nrm := v3(0, d, 0)
		for i := range outer {
			j := (i + 1) % len(outer)
			a := v3(outer[i][0], d*0.351, outer[i][1])
			b := v3(outer[j][0], d*0.351, outer[j][1])
			if a.Sub(b).Len() > 0.15 {
				exuHDRivets(m, lerp3(a, b, 0.06), lerp3(a, b, 0.94), nrm, 0.085, 0.006, trim)
			}
		}
	}
	m.Extrude(W, [][2]float64{{-0.47, 0.07}, {0.36, 0.07}, {0.47, 0.17}, {0.48, 0.28}, {-0.49, 0.28}}, -0.216, 0.216, 0.01, dk, dk)
	top := 0.47
	hull := [][2]float64{{-0.5, 0.27}, {0.49, 0.27}, {0.49, 0.3}, {0.43, 0.34}, {0.3, 0.44}, {0.26, top}, {-0.47, top}, {-0.5, top - 0.03}}
	m.Extrude(W, hull, -0.355, 0.355, 0.014, paint, paint)
	gl := FrameAlong(v3(0.43, 0, 0.34), v3(0.3, 0, 0.44), v3(0, 0, 1))
	gn := gl.Z
	m.BevelBox(gl.At(0.08, 0, 0.004), 0.075, 0.3, 0.006, 0.003, paint.Scale(1.05), paint.Scale(1.05))
	for _, d := range []float64{-1, 1} {
		exuHDRivets(m, gl.P(0.02, d*0.29, 0.011), gl.P(0.15, d*0.29, 0.011), gn, 0.065, 0.0055, trim)
	}
	m.SetMat(MatFlat)
	m.BevelBox(W.At(0.46, 0.0, 0.322), 0.012, 0.11, 0.012, 0.004, hexc(0x101012), hexc(0x101012))
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		lp := v3(0.47, d*0.28, 0.33)
		m.SetMat(MatMetal)
		m.LatheAxis(lp.Add(v3(-0.035, 0, 0)), v3(1, 0, 0), 0.04, [][2]float64{{0, 0.022}, {1, 0.026}}, 10, hwiGun, true)
		m.GlowDot(hwiLamp, lp.Add(v3(0.006, 0, 0)), 0.016)
		m.SetMat(MatPaint)
	}
	m.BevelBox(W.At(-0.505, 0, 0.29), 0.012, 0.17, 0.12, 0.008, paint.Scale(0.95), paint)
	m.Groove(v3(-0.5185, -0.17, 0.41), v3(-0.5185, 0.17, 0.41), v3(-1, 0, 0), 0.005, dk)
	m.SetMat(MatMetal)
	m.Tube(v3(-0.52, -0.06, 0.3), v3(-0.52, 0.06, 0.3), 0.006, 6, hwiGun)
	for _, d := range []float64{-1, 1} {
		b := v3(-0.46, d*0.32, top)
		m.Tube(b, b.Add(v3(0, 0, 0.12)), 0.02, 10, hwiGun)
		m.LatheAxis(b.Add(v3(0, 0, 0.03)), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.027}, {1, 0.027}}, 10, hwiGun.Scale(0.8), true)
		m.SetMat(MatFlat)
		m.LatheAxis(b.Add(v3(0, 0, 0.12)), v3(0, 0, 1), 0.002, [][2]float64{{0, 0.014}, {1, 0.014}}, 8, hexc(0x0c0c0c), true)
		m.SetMat(MatMetal)
	}
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		y := d * 0.3555
		n := v3(0, d, 0)
		m.Face(c.PC, v3(-0.47, y, 0.43), v3(0.25, y, 0.43), v3(0.29, y, 0.405), v3(-0.47, y, 0.405))
		m.Groove(v3(-0.48, y, 0.3), v3(0.45, y, 0.3), n, 0.005, dk)
		if door {
			m.BevelBox(W.At(-0.06, d*0.36, 0.345), 0.1, 0.008, 0.055, 0.006, paint.Scale(1.04), paint.Scale(1.04))
			m.SetMat(MatMetal)
			m.Tube(v3(0.0, d*0.369, 0.33), v3(0.0, d*0.369, 0.36), 0.006, 6, hwiGun)
			m.SetMat(MatPaint)
			exuHDRivets(m, v3(-0.15, d*0.369, 0.39), v3(0.03, d*0.369, 0.39), n, 0.06, 0.005, trim)
		}
	}
	for _, x := range []float64{-0.2, 0.08} {
		m.Groove(v3(x, -0.34, top+0.0015), v3(x, 0.34, top+0.0015), v3(0, 0, 1), 0.005, dk)
	}
	exuHDRivets(m, v3(-0.45, -0.335, top+0.002), v3(0.24, -0.335, top+0.002), v3(0, 0, 1), 0.1, 0.006, trim)
	exuHDRivets(m, v3(-0.45, 0.335, top+0.002), v3(0.24, 0.335, top+0.002), v3(0, 0, 1), 0.1, 0.006, trim)
	return hwiHull{Top: top, Front: 0.49, Rear: -0.5, HalfW: 0.355}
}

func hwiSmoke(m *Mesh, p V3, d float64) {
	old := m.SetMat(MatMetal)
	for i := 0; i < 3; i++ {
		b := p.Add(v3(float64(i)*0.025, 0, 0))
		m.Tube(b, b.Add(v3(0.015, d*0.025, 0.025)), 0.009, 6, hwiGun)
	}
	m.SetMat(old)
}

func hwiHatch(m *Mesh, p V3, r float64, col RGB) {
	m.LatheAxis(p, v3(0, 0, 1), 0.02, [][2]float64{{0, r}, {1, r * 0.92}}, 14, col.Scale(0.85), true)
	m.LatheAxis(p.Add(v3(0, 0, 0.02)), v3(0, 0, 1), 0.012, [][2]float64{{0, r * 0.8}, {1, r * 0.7}}, 14, col, true)
	old := m.SetMat(MatMetal)
	m.Tube(p.Add(v3(-r*0.4, 0, 0.034)), p.Add(v3(r*0.4, 0, 0.034)), 0.005, 6, hwiGun)
	m.SetMat(old)
}

func hwiTrooptrack(m *Mesh, c *SFCtx, L float64) {
	m.ZBuf = true
	top := hwiTrooptrackHull(m, c, hwiIGVeh, hwiIGCream, true)
	hwiTrooptrackTurret(m, c, hwiIGVeh, top)
	m.Transform(func(p V3) V3 {
		return p.Mul(L)
	})
}

func hwiTrooptrackHull(m *Mesh, c *SFCtx, col, trim RGB, deck bool) float64 {
	W := WorldFrame()
	paint, dk := col, col.Scale(0.7)
	m.SetMat(MatPaint)
	path := [][2]float64{{-0.45, 0.035}, {0.3, 0.035}, {0.48, 0.15}, {0.48, 0.19}, {0.445, 0.215}, {-0.45, 0.215}, {-0.49, 0.185}, {-0.49, 0.1}}
	plate := polyInset(path, 0.03)
	phase := 0.0
	if c.Anim == 1 {
		phase = c.Walk * 0.5
	}
	for _, d := range []float64{-1, 1} {
		ya, yb := d*0.2, d*0.34
		if d < 0 {
			ya, yb = yb, ya
		}
		m.SetMat(MatMetal)
		m.TrackLoop(W, path, ya, yb, 0.026, 0.04, phase, hwiGun)
		m.Wheel(W, v3(0.43, d*0.27, 0.17), 0.045, 0.13, 12, hwiGun.Scale(1.2), hwiGun.Scale(0.8))
		m.Wheel(W, v3(-0.445, d*0.27, 0.15), 0.042, 0.13, 12, hwiGun.Scale(1.2), hwiGun.Scale(0.8))
		m.SetMat(MatPaint)
		pa, pb := d*0.205, d*0.328
		if d < 0 {
			pa, pb = pb, pa
		}
		m.Extrude(W, plate, pa, pb, 0.008, paint, paint)
		for i := 0; i < 5; i++ {
			x := -0.34 + float64(i)*0.16
			m.LatheAxis(v3(x, d*0.328, 0.1), v3(0, d, 0), 0.012, [][2]float64{{0, 0.045}, {1, 0.04}}, 12, paint.Scale(0.92), true)
			m.Stud(v3(x, d*0.34, 0.1), v3(0, d, 0), 0.012, 0.008, trim)
		}
		m.BevelBox(W.At(0.0, d*0.27, 0.228), 0.46, 0.075, 0.008, 0.004, dk, paint)
	}
	m.Extrude(W, [][2]float64{{-0.47, 0.07}, {0.34, 0.07}, {0.47, 0.15}, {0.47, 0.22}, {-0.49, 0.22}}, -0.2, 0.2, 0.01, dk, dk)
	top := 0.4
	hull := [][2]float64{{-0.5, 0.2}, {0.49, 0.2}, {0.5, 0.22}, {0.2, top}, {-0.47, top}, {-0.5, top - 0.03}}
	m.Extrude(W, hull, -0.3, 0.3, 0.014, paint, paint)
	gl := FrameAlong(v3(0.5, 0, 0.22), v3(0.2, 0, top), v3(0, 0, 1))
	m.BevelBox(gl.At(0.17, 0, 0.004), 0.12, 0.26, 0.006, 0.003, paint.Scale(1.05), paint.Scale(1.05))
	for _, d := range []float64{-1, 1} {
		exuHDRivets(m, gl.P(0.05, d*0.27, 0.011), gl.P(0.32, d*0.27, 0.011), gl.Z, 0.045, 0.0055, trim)
	}
	m.SetMat(MatFlat)
	m.Face(hexc(0x101012), gl.P(0.27, 0.05, 0.0075), gl.P(0.27, 0.17, 0.0075), gl.P(0.3, 0.17, 0.0075), gl.P(0.3, 0.05, 0.0075))
	m.SetMat(MatPaint)
	bm := gl.P(0.24, -0.13, 0.01)
	m.LatheAxis(bm, gl.Z, 0.03, [][2]float64{{0, 0.04}, {1, 0.028}}, 12, dk, true)
	hwiHeavyAutogun(m, c, Frame{bm.Add(gl.Z.Mul(0.02)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.55, false)
	for _, d := range []float64{-1, 1} {
		lp := v3(0.49, d*0.25, 0.235)
		m.SetMat(MatMetal)
		m.LatheAxis(lp.Add(v3(-0.03, 0, 0.0)), v3(1, 0, 0), 0.035, [][2]float64{{0, 0.02}, {1, 0.023}}, 10, hwiGun, true)
		m.GlowDot(hwiLamp, lp.Add(v3(0.007, 0, 0)), 0.014)
		hwiSmoke(m, v3(0.2, d*0.27, top+0.005), d)
		m.SetMat(MatPaint)
	}
	exuICrestX(m, v3(0.497, 0, 0.21), 0.07, hwiBrass)
	for _, d := range []float64{-1, 1} {
		y := d * 0.3005
		n := v3(0, d, 0)
		m.Face(c.PC, v3(-0.47, y, 0.37), v3(0.21, y, 0.37), v3(0.24, y, 0.35), v3(-0.47, y, 0.35))
		m.Groove(v3(-0.48, y, 0.235), v3(0.47, y, 0.235), n, 0.005, dk)
		for i := 0; i < 3; i++ {
			x := -0.33 + float64(i)*0.14
			m.LatheAxis(v3(x, y, 0.29), n, 0.012, [][2]float64{{0, 0.028}, {1, 0.024}}, 10, dk, true)
			m.SetMat(MatMetal)
			m.Tube(v3(x, y+d*0.01, 0.29), v3(x+0.03, y+d*0.05, 0.29), 0.006, 6, hwiGun)
			m.SetMat(MatPaint)
		}
		exuHDRivets(m, v3(-0.45, y+d*0.002, 0.385), v3(0.18, y+d*0.002, 0.385), n, 0.05, 0.005, trim)
		m.SetMat(MatMetal)
		eb := v3(-0.4, d*0.3, 0.3)
		m.Tube(eb, eb.Add(v3(0, d*0.03, 0)), 0.018, 8, hwiGun)
		m.Tube(eb.Add(v3(0, d*0.03, 0)), eb.Add(v3(0, d*0.03, 0.15)), 0.018, 8, hwiGun)
		m.LatheAxis(eb.Add(v3(0, d*0.03, 0.03)), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.025}, {1, 0.025}}, 8, hwiGun.Scale(0.8), true)
		m.SetMat(MatPaint)
	}
	m.BevelBox(W.At(-0.505, 0, 0.29), 0.012, 0.2, 0.1, 0.008, paint.Scale(0.95), paint)
	m.Groove(v3(-0.5185, -0.2, 0.37), v3(-0.5185, 0.2, 0.37), v3(-1, 0, 0), 0.005, dk)
	for _, x := range []float64{-0.1, 0.06} {
		m.Groove(v3(x, -0.29, top+0.0015), v3(x, 0.29, top+0.0015), v3(0, 0, 1), 0.005, dk)
	}
	if !deck {
		return top
	}
	hwiHatch(m, v3(-0.22, -0.12, top), 0.06, paint)
	hwiHatch(m, v3(-0.22, 0.12, top), 0.06, paint)
	m.SetMat(MatCloth)
	m.LatheAxis(v3(-0.42, -0.2, top+0.03), v3(0, 1, 0), 0.4, [][2]float64{{0, 0.03}, {0.1, 0.035}, {0.9, 0.035}, {1, 0.03}}, 10, hexc(0x6a6040), true)
	m.SetMat(MatPaint)
	for _, y := range []float64{-0.24, -0.17} {
		m.BevelBox(W.At(-0.33, y, top+0.04), 0.03, 0.028, 0.04, 0.008, hexc(0x4a5236), hexc(0x56603e))
	}
	return top
}

func hwiTrooptrackTurret(m *Mesh, c *SFCtx, col RGB, top float64) {
	W := WorldFrame()
	paint, dk := col, col.Scale(0.7)
	tf := W.At(0.08, 0, top)
	m.LatheAxis(tf.P(0, 0, 0), v3(0, 0, 1), 0.015, [][2]float64{{0, 0.13}, {1, 0.125}}, 16, dk, true)
	plan := [][2]float64{{-0.12, -0.1}, {0.06, -0.115}, {0.13, -0.07}, {0.13, 0.07}, {0.06, 0.115}, {-0.12, 0.1}, {-0.14, 0.06}, {-0.14, -0.06}}
	m.ExtrudeZ(tf.At(0, 0, 0.012), plan, 0, 0.085, 0.015, paint, paint.Scale(1.04))
	for _, d := range []float64{-1, 1} {
		m.Face(c.PC, tf.P(-0.11, d*0.1055, 0.04), tf.P(0.05, d*0.1205, 0.04), tf.P(0.05, d*0.1205, 0.06), tf.P(-0.11, d*0.1055, 0.06))
	}
	hwiHatch(m, tf.P(-0.05, -0.04, 0.097), 0.04, paint)
	mf := tf.At(0.14, 0, 0.05)
	m.BevelBox(mf, 0.02, 0.05, 0.03, 0.008, dk, paint)
	m.SetMat(MatMetal)
	ml := mf.P(0.02, 0, 0)
	m.LatheAxis(ml, v3(1, 0, 0), 0.08, [][2]float64{{0, 0.024}, {1, 0.022}}, 10, hwiGun, true)
	for i := 0; i < 4; i++ {
		a := float64(i) * math.Pi / 2
		o := v3(0, math.Cos(a)*0.011, math.Sin(a)*0.011)
		m.Tube(ml.Add(o).Add(v3(0.07, 0, 0)), ml.Add(o).Add(v3(0.2, 0, 0)), 0.0055, 6, hwiGun.Scale(1.1))
	}
	m.LatheAxis(ml.Add(v3(0.15, 0, 0)), v3(1, 0, 0), 0.02, [][2]float64{{0, 0.022}, {1, 0.022}}, 10, hwiGun.Scale(1.25), true)
	if c.Fight && c.Atk > 0.5 {
		m.GlowDot(hexc(0xff5030), ml.Add(v3(0.22, 0, 0)), 0.03)
	}
	sl := tf.P(0.06, 0.1, 0.1)
	m.LatheAxis(sl, v3(1, 0, 0), 0.035, [][2]float64{{0, 0.014}, {1, 0.019}}, 10, hwiGun, true)
	m.GlowDot(hwiLamp, sl.Add(v3(0.038, 0, 0)), 0.013)
	sp := tf.P(-0.04, 0.06, 0.097)
	m.Tube(sp, sp.Add(v3(0, 0, 0.05)), 0.005, 6, hwiGun)
	m.BevelBox(W.At(sp.X+0.04, sp.Y, sp.Z+0.055), 0.045, 0.01, 0.012, 0.004, hwiGun, hwiGun.Scale(1.2))
	m.Tube(sp.Add(v3(0.08, 0, 0.055)), sp.Add(v3(0.13, 0, 0.055)), 0.004, 6, hwiGun)
	m.Tube(tf.P(-0.12, -0.08, 0.097), tf.P(-0.14, -0.08, 0.3), 0.004, 4, hwiGun)
}

func hwiInfantryCommand(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	age := float64(c.Age)
	W := WorldFrame()
	conc := hexc(0x8c8a7c)
	wall := hexc(0x6e7058)
	olive := c.Main
	dk := hexc(0x3e4034)
	pc := c.PC
	m.SetMat(MatCut)
	m.ExtrudeZ(W.At(s/2, s/2, 0), secOctC(s*0.96, s*0.96, s*0.08), 0, 0.08, 0.03, conc.Scale(0.9), conc)
	hx0, hx1 := s*0.1, s*0.74
	hy0, hy1 := s*0.2, s*0.64
	hw := hy1 - hy0
	hcx, hcy := (hx0+hx1)/2, (hy0+hy1)/2
	wallH := 0.42
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(hcx, hcy, 0), secOctC(hx1-hx0, hw, 0.02), 0.08, 0.08+wallH, 0.015, wall, wall)
	rr := hw / 2 * 1.04
	sec := func(k float64) [][2]float64 {
		var p [][2]float64
		for i := 0; i <= 12; i++ {
			a := float64(i) / 12 * math.Pi
			p = append(p, [2]float64{math.Cos(a) * rr * k, math.Sin(a)*rr*0.8*k + 0.0})
		}
		return p
	}
	rf := W.At(hx0, hcy, 0.08+wallH-0.01)
	L := hx1 - hx0
	m.LoftF(rf, []float64{-0.03, L + 0.03}, [][][2]float64{sec(1), sec(1)}, olive, true)
	for i := 0; i <= 12; i++ {
		x := L * float64(i) / 12
		for j := 0; j < 12; j++ {
			a0, a1 := float64(j)/12*math.Pi, float64(j+1)/12*math.Pi
			p0 := rf.P(x, math.Cos(a0)*rr*1.003, math.Sin(a0)*rr*0.8*1.003)
			p1 := rf.P(x, math.Cos(a1)*rr*1.003, math.Sin(a1)*rr*0.8*1.003)
			if i%4 == 0 {
				m.Groove(p0, p1, v3(0, (math.Cos(a0)+math.Cos(a1))/2, (math.Sin(a0)+math.Sin(a1))/2), 0.03, olive.Scale(0.8))
			} else {
				m.Groove(p0, p1, v3(0, (math.Cos(a0)+math.Cos(a1))/2, (math.Sin(a0)+math.Sin(a1))/2), 0.008, olive.Scale(0.7))
			}
		}
	}
	fr := hwiWallFrame(v3(hcx, hy1, 0), v3(-1, 0, 0), v3(0, 1, 0))
	for i := 0; i < 4; i++ {
		x := -L/2 + L*(float64(i)+0.5)/4
		m.SetMat(MatPaint)
		m.BevelBox(Frame{fr.P(x+L/8, 0.02, 0.08+wallH/2), fr.X, fr.Y, fr.Z}, 0.035, 0.025, wallH/2, 0.008, wall.Scale(0.9), wall)
		m.SetMat(MatFlat)
		m.BevelBox(Frame{fr.P(x, 0.01, 0.34), fr.X, fr.Y, fr.Z}, 0.07, 0.01, 0.05, 0.006, dk, dk)
		m.Glow(hwiWin, fr.P(x-0.055, 0.021, 0.3), fr.P(x+0.055, 0.021, 0.3), fr.P(x+0.055, 0.021, 0.38), fr.P(x-0.055, 0.021, 0.38))
		m.SetMat(MatGrate)
		m.Face(hexc(0x2a2a26), fr.P(x-0.05, 0.012, 0.13), fr.P(x+0.05, 0.012, 0.13), fr.P(x+0.05, 0.012, 0.19), fr.P(x-0.05, 0.012, 0.19))
	}
	m.SetMat(MatPaint)
	exuHDRivets(m, fr.P(-L/2, 0.004, 0.47), fr.P(L/2, 0.004, 0.47), fr.Y, 0.08, 0.009, wall.Scale(0.85))
	ff := hwiWallFrame(v3(hx1, hcy, 0), v3(0, 1, 0), v3(1, 0, 0))
	var endw [][2]float64
	endw = append(endw, [2]float64{-hw/2 - 0.04, 0.08}, [2]float64{hw/2 + 0.04, 0.08})
	for i := 0; i <= 12; i++ {
		a := float64(i) / 12 * math.Pi
		endw = append(endw, [2]float64{math.Cos(a) * (rr + 0.04), 0.08 + wallH - 0.01 + math.Sin(a)*(rr+0.04)*0.8})
	}
	m.Extrude(Frame{ff.O, ff.X, ff.Y, ff.Z}, endw, 0.0, 0.07, 0.015, wall.Scale(0.95), wall)
	dfr := Frame{ff.P(0, 0.07, 0.08), ff.X, ff.Y, ff.Z}
	m.BevelBox(dfr.At(0, 0.02, 0.3), 0.3, 0.03, 0.3, 0.02, dk, dk)
	m.BevelBox(dfr.At(0, 0.04, 0.28), 0.25, 0.02, 0.27, 0.01, olive, olive)
	m.Groove(dfr.P(0, 0.061, 0.02), dfr.P(0, 0.061, 0.55), ff.Y, 0.01, dk)
	m.SetMat(MatFlat)
	for i := 0; i < 6; i++ {
		x := -0.24 + float64(i)*0.08
		col := hexc(0xe0b020)
		if i%2 == 1 {
			col = hexc(0x1a1a1a)
		}
		m.Face(col, dfr.P(x, 0.062, 0.02), dfr.P(x+0.08, 0.062, 0.02), dfr.P(x+0.05, 0.062, 0.09), dfr.P(x-0.03, 0.062, 0.09))
	}
	m.SetMat(MatPaint)
	hwiCrest(m, Frame{ff.P(0, 0.07, 0.92), ff.X, ff.Y, ff.Z}, 0.28, 0.025, hwiBrass)
	for _, y := range []float64{-hw * 0.36, hw * 0.36} {
		m.SetMat(MatFlat)
		m.Glow(hwiWin, ff.P(y-0.04, 0.072, 0.5), ff.P(y+0.04, 0.072, 0.5), ff.P(y+0.04, 0.072, 0.6), ff.P(y-0.04, 0.072, 0.6))
		m.SetMat(MatPaint)
		m.BevelBox(Frame{ff.P(y, 0.075, 0.62), ff.X, ff.Y, ff.Z}, 0.06, 0.012, 0.012, 0.004, dk, dk)
	}
	tx, ty := hx1+0.12, hy0-0.04
	tw := 0.42
	th := 1.0 + 0.2*age
	m.SetMat(MatCut)
	m.ExtrudeZ(W.At(tx, ty, 0), secOctC(tw, tw, 0.06), 0.08, th, 0.02, conc.Scale(0.92), conc)
	for face := 0; face < 2; face++ {
		var tf Frame
		if face == 0 {
			tf = hwiWallFrame(v3(tx+tw/2, ty, 0), v3(0, 1, 0), v3(1, 0, 0))
		} else {
			tf = hwiWallFrame(v3(tx, ty+tw/2, 0), v3(-1, 0, 0), v3(0, 1, 0))
		}
		for _, z := range []float64{0.35, th - 0.3} {
			m.SetMat(MatFlat)
			m.BevelBox(Frame{tf.P(0, 0.008, z+0.04), tf.X, tf.Y, tf.Z}, 0.1, 0.01, 0.03, 0.005, dk, dk)
			m.Glow(hwiWin, tf.P(-0.08, 0.019, z+0.02), tf.P(0.08, 0.019, z+0.02), tf.P(0.08, 0.019, z+0.06), tf.P(-0.08, 0.019, z+0.06))
		}
		m.SetMat(MatCut)
		m.Groove(tf.P(-tw/2, 0.001, th*0.5), tf.P(tw/2, 0.001, th*0.5), tf.Y, 0.012, dk)
		if face == 1 {
			m.SetMat(MatFlat)
			for i := 0; i < 5; i++ {
				x := -tw/2 + float64(i)*tw/5
				col := hexc(0xe0b020)
				if i%2 == 1 {
					col = hexc(0x1a1a1a)
				}
				m.Face(col, tf.P(x, 0.002, 0.12), tf.P(x+tw/5, 0.002, 0.12), tf.P(x+tw/5-0.04, 0.002, 0.2), tf.P(x-0.04, 0.002, 0.2))
			}
		}
	}
	m.SetMat(MatPaint)
	cab := W.At(tx, ty, th)
	m.ExtrudeZ(cab, secOctC(tw*1.25, tw*1.25, 0.08), 0, 0.2, 0.015, olive, olive)
	m.SetMat(MatFlat)
	for _, q := range [][3]float64{{1, 0, 0}, {0, 1, 0}} {
		n := v3(q[0], q[1], 0)
		side := v3(-q[1], q[0], 0)
		p := cab.P(q[0]*tw*0.626, q[1]*tw*0.626, 0.1)
		m.Glow(hwiWin, p.Add(side.Mul(-0.15)).Add(v3(0, 0, -0.04)), p.Add(side.Mul(0.15)).Add(v3(0, 0, -0.04)), p.Add(side.Mul(0.15)).Add(v3(0, 0, 0.04)), p.Add(side.Mul(-0.15)).Add(v3(0, 0, 0.04)))
		_ = n
	}
	m.SetMat(MatPaint)
	m.ExtrudeZ(cab, secOctC(tw*1.4, tw*1.4, 0.09), 0.2, 0.24, 0.012, dk, olive.Scale(0.9))
	m.SetMat(MatMetal)
	ah := 0.5 + 0.12*age
	m.Tube(cab.P(-0.1, -0.1, 0.24), cab.P(-0.1, -0.1, 0.24+ah), 0.008, 5, hwiGun)
	m.Tube(cab.P(-0.1, -0.1, 0.24+ah*0.6), cab.P(0.0, -0.1, 0.24+ah*0.6), 0.005, 4, hwiGun)
	m.GlowDot(hexc(0xff3020), cab.P(-0.1, -0.1, 0.25+ah), 0.02)
	m.Tube(cab.P(0.1, -0.12, 0.24), cab.P(0.1, -0.12, 0.24+ah*0.6), 0.005, 4, hwiGun)
	dp := cab.P(0.08, 0.1, 0.32)
	m.Tube(cab.P(0.08, 0.1, 0.24), dp, 0.01, 6, hwiGun)
	m.LatheAxis(dp, v3(0.5, 0.5, 0.7).Norm(), 0.05, [][2]float64{{0, 0.01}, {0.4, 0.06}, {1, 0.1}}, 12, hexc(0xb8b8b0), true)
	sl := cab.P(tw*0.6, tw*0.3, 0.27)
	m.LatheAxis(sl, v3(1, 0.3, -0.3).Norm(), 0.06, [][2]float64{{0, 0.03}, {1, 0.04}}, 10, hwiGun, true)
	m.GlowDot(hexc(0xfff4d0), sl.Add(v3(1, 0.3, -0.3).Norm().Mul(0.062)), 0.028)
	exuHDSandbags(m, v3(hx1+0.3, hy0-0.05, 0.08), v3(hx1+0.3, hcy-0.32, 0.08), 3, hexc(0x9a8a62))
	exuHDSandbags(m, v3(hx1+0.3, hcy+0.32, 0.08), v3(hx1+0.3, hy1-0.05, 0.08), 3, hexc(0x9a8a62))
	m.SetMat(MatMetal)
	fp := v3(s*0.93, s*0.93, 0.08)
	m.Tube(fp, fp.Add(v3(0, 0, 0.9)), 0.012, 6, hwiGun)
	m.Sphere(fp.X, fp.Y, fp.Z+0.91, 0.02, 6, hwiBrass)
	hwiBanner(m, Frame{fp.Add(v3(0, -0.13, 0.86)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.24, 0.42, pc, hwiIGCream)
	m.SetMat(MatMetal)
	for i, q := range [][2]float64{{0.15, 0.85}, {0.24, 0.9}, {0.18, 0.94}} {
		m.LatheAxis(v3(s*q[0], s*q[1], 0.08), v3(0, 0, 1), 0.13, [][2]float64{{0, 0.045}, {0.1, 0.048}, {0.9, 0.048}, {1, 0.045}}, 10, []RGB{hexc(0x6a3a2a), olive, hexc(0x6a3a2a)}[i], true)
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(s*0.55, s*0.1, 0.13), 0.1, 0.07, 0.05, 0.012, olive.Scale(0.9), olive)
	m.BevelBox(W.At(s*0.55, s*0.1, 0.22), 0.08, 0.06, 0.04, 0.01, olive.Scale(0.85), olive.Scale(0.95))
	if c.Age >= 1 {
		ep := v3(s*0.9, s*0.74, 0.08)
		m.LatheAxis(ep, v3(0, 0, 1), 0.1, [][2]float64{{0, 0.18}, {1, 0.16}}, 12, hexc(0x9a8a62), true)
		hwiHeavyAutogunPost(m, ep.Add(v3(0, 0, 0.1)))
	}
	if c.Age >= 2 {
		m.SetMat(MatMetal)
		mp := v3(hcx-L*0.25, hcy, 0.08+wallH+rr*0.8-0.02)
		m.Tube(mp, mp.Add(v3(0, 0, 0.5)), 0.01, 5, hwiGun)
		for i := 1; i <= 3; i++ {
			z := 0.12 * float64(i)
			m.Tube(mp.Add(v3(0, -0.06, z)), mp.Add(v3(0, 0.06, z)), 0.005, 4, hwiGun)
		}
		m.LatheAxis(mp.Add(v3(0.02, 0, 0.42)), v3(0.6, 0.3, 0.6).Norm(), 0.04, [][2]float64{{0, 0.01}, {0.4, 0.05}, {1, 0.09}}, 12, hexc(0xb8b8b0), true)
		m.GlowDot(hexc(0xff3020), mp.Add(v3(0, 0, 0.51)), 0.018)
	}
}

func hwiHeavyAutogunPost(m *Mesh, p V3) {
	old := m.SetMat(MatMetal)
	for _, a := range []float64{0, 2.1, 4.2} {
		m.Tube(p, p.Add(v3(math.Cos(a)*0.08, math.Sin(a)*0.08, -0.1)), 0.008, 4, hwiGun)
	}
	m.Tube(p, p.Add(v3(0, 0, 0.05)), 0.01, 6, hwiGun)
	m.SetMat(old)
	hwiHeavyAutogun(m, &SFCtx{}, Frame{p.Add(v3(0, 0, 0.08)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.9, false)
}

var (
	hwiAshSilver = hexc(0xa8b0b8)
	hwiAshGold   = hexc(0xd8c070)
	hwiAshRed    = hexc(0xa01820)
	hwiAshStone  = hexc(0x5c6068)
)

func hwiKrsI(m *Mesh, fr Frame, s, th float64, col RGB) {
	m.Extrude(fr, [][2]float64{{-0.16 * s, -s}, {0.16 * s, -s}, {0.16 * s, s}, {-0.16 * s, s}}, 0, th, th*0.4, col.Scale(0.85), col)
	for _, z := range []float64{-0.85, 0.85} {
		m.Extrude(fr, [][2]float64{{-0.5 * s, (z - 0.13) * s}, {0.5 * s, (z - 0.13) * s}, {0.5 * s, (z + 0.13) * s}, {-0.5 * s, (z + 0.13) * s}}, 0, th*1.2, th*0.4, col.Scale(0.85), col)
	}
	m.Extrude(fr, [][2]float64{{-0.38 * s, 0.32 * s}, {0.38 * s, 0.32 * s}, {0.38 * s, 0.5 * s}, {-0.38 * s, 0.5 * s}}, 0, th*1.2, th*0.4, col.Scale(0.85), col)
	hwiSkull(m, fr.P(0, th*1.4, -0.05*s), fr.Y, 0.24*s, hwiBone)
}

func hwiSecZ(s [][2]float64, z float64) [][2]float64 {
	out := make([][2]float64, len(s))
	for i, q := range s {
		out[i] = [2]float64{q[0], q[1] + z}
	}
	return out
}

func hwiKrsBld(m *Mesh, k BKind, c *SFBCtx) bool {
	switch k {
	case BTownCenter:
		hwiMalleusTower(m, c)
		return true
	case BArchery:
		hwiTeleportarium(m, c)
		return true
	}
	return false
}

func hwiMalleusTower(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	age := float64(c.Age)
	W := WorldFrame()
	sil := hwiAshSilver
	stone := hwiAshStone
	gold, red := hwiAshGold, hwiAshRed
	glow := hexc(0x80c8ff)
	dk := hexc(0x2c3036)
	cx, cy := s/2, s/2
	base := W.At(cx, cy, 0)
	m.SetMat(MatCut)
	m.ExtrudeZ(base, secOctC(s*0.97, s*0.97, s*0.12), 0, 0.12, 0.04, stone.Scale(0.85), stone)
	bw := s * 0.7
	bh := 0.78
	m.LoftF(base.Pitch(math.Pi/2).At(0.12, 0, 0), []float64{0, 0.34}, [][][2]float64{secOctC(bw*1.1, bw*1.1, bw*0.28), secOctC(bw, bw, bw*0.26)}, stone, false)
	m.SetMat(MatPaint)
	m.ExtrudeZ(base, secOctC(bw, bw, bw*0.26), 0.12, bh, 0.02, sil, sil.Scale(1.05))
	m.SetMat(MatCut)
	m.ExtrudeZ(base, secOctC(bw*1.04, bw*1.04, bw*0.27), bh, bh+0.05, 0.012, dk, stone)
	hwiCrenels(m, base.At(0, 0, bh+0.05), secOctC(bw*1.02, bw*1.02, bw*0.27), 0, 3, 0.08, sil.Scale(0.9), sil)
	half := bw / 2
	for face := 0; face < 2; face++ {
		var fr Frame
		if face == 0 {
			fr = hwiWallFrame(v3(cx+half, cy, 0), v3(0, 1, 0), v3(1, 0, 0))
		} else {
			fr = hwiWallFrame(v3(cx, cy+half, 0), v3(-1, 0, 0), v3(0, 1, 0))
		}
		wl := half - bw*0.26
		m.SetMat(MatPaint)
		for _, x := range []float64{-wl, wl} {
			hwiButtress(m, fr, x, 0.12, bh-0.05, 0.14, 0.1, sil.Scale(0.9), sil)
		}
		exuHDRivets(m, fr.P(-wl, 0.004, bh-0.08), fr.P(wl, 0.004, bh-0.08), fr.Y, 0.07, 0.01, gold.Scale(0.8))
		m.Groove(fr.P(-wl, 0.002, 0.42), fr.P(wl, 0.002, 0.42), fr.Y, 0.012, dk)
		if face == 0 {
			gf := Frame{fr.P(0, 0, 0.12), fr.X, fr.Y, fr.Z}
			m.SetMat(MatCut)
			m.Extrude(gf, hwiArch(0.5, 0.6, 5), 0, 0.07, 0.02, stone.Scale(1.1), stone.Scale(1.2))
			m.SetMat(MatPaint)
			m.Extrude(gf, hwiArch(0.36, 0.48, 5), 0.07, 0.09, 0.008, sil.Scale(0.8), sil.Scale(0.9))
			m.Groove(gf.P(0, 0.092, 0), gf.P(0, 0.092, 0.46), fr.Y, 0.012, dk)
			hwiKrsI(m, Frame{gf.P(0, 0.09, 0.26), fr.X, fr.Y, fr.Z}, 0.1, 0.01, gold)
			for i := 0; i < 3; i++ {
				m.SetMat(MatCut)
				m.BevelBox(Frame{fr.P(0, 0.14+0.07*float64(3-i), 0.12-0.04*float64(i+1)+0.02), fr.X, fr.Y, fr.Z}, 0.32, 0.06, 0.02, 0.005, stone.Scale(1.1), stone.Scale(1.2))
			}
		} else {
			for _, x := range []float64{-wl * 0.45, wl * 0.45} {
				hwiWindow(m, fr, x, 0.3, 0.08, 0.28, stone.Scale(1.2), glow, true)
			}
		}
	}
	for _, q := range [][2]float64{{1, -1}, {-1, 1}, {1, 1}} {
		p := v3(cx+q[0]*half*0.88, cy+q[1]*half*0.88, 0)
		m.SetMat(MatPaint)
		m.ExtrudeZ(W.At(p.X, p.Y, 0), secOctC(0.28, 0.28, 0.08), 0.12, bh+0.25, 0.015, sil.Scale(0.95), sil)
		m.SetMat(MatCut)
		hwiSpire(m, v3(p.X, p.Y, bh+0.25), 0.15, 0.4+0.1*age, 8, dk)
		m.SetMat(MatFlat)
		m.GlowDot(glow, v3(p.X+q[0]*0.142, p.Y, bh), 0.03)
	}
	tx, ty := cx-bw*0.08, cy-bw*0.08
	tw := bw * 0.52
	th := 1.7 + 0.3*age
	tz := bh + 0.05
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(tx, ty, 0), secOctC(tw, tw, tw*0.2), tz, tz+th, 0.02, sil, sil.Scale(1.05))
	for face := 0; face < 2; face++ {
		var fr Frame
		if face == 0 {
			fr = hwiWallFrame(v3(tx+tw/2, ty, 0), v3(0, 1, 0), v3(1, 0, 0))
		} else {
			fr = hwiWallFrame(v3(tx, ty+tw/2, 0), v3(-1, 0, 0), v3(0, 1, 0))
		}
		wl := tw/2 - tw*0.2
		m.SetMat(MatPaint)
		for _, x := range []float64{-wl, wl} {
			m.BevelBox(Frame{fr.P(x, 0.02, tz+th/2), fr.X, fr.Y, fr.Z}, 0.035, 0.03, th/2, 0.01, sil.Scale(0.88), sil)
		}
		for _, z := range []float64{tz + th*0.33, tz + th*0.66} {
			m.Groove(fr.P(-wl, 0.002, z), fr.P(wl, 0.002, z), fr.Y, 0.012, dk)
		}
		if face == 1 {
			hwiKrsI(m, Frame{fr.P(0, 0.02, tz+th*0.55), fr.X, fr.Y, fr.Z}, 0.28, 0.02, gold)
			hwiBanner(m, Frame{fr.P(-wl*0.6, 0.04, tz+th*0.3), fr.X, fr.Y, fr.Z}, 0.12, 0.42, red, gold)
			hwiBanner(m, Frame{fr.P(wl*0.6, 0.04, tz+th*0.3), fr.X, fr.Y, fr.Z}, 0.12, 0.42, c.PC, gold)
			hwiWindow(m, fr, 0, tz+th*0.12, 0.09, 0.26, stone.Scale(1.2), glow, true)
		} else {
			for _, x := range []float64{-wl * 0.45, wl * 0.45} {
				hwiWindow(m, fr, x, tz+th*0.1, 0.08, th*0.2, stone.Scale(1.2), glow, true)
			}
			hwiWindow(m, fr, 0, tz+th*0.4, 0.12, th*0.22, stone.Scale(1.2), glow, true)
			hwiRose(m, fr, 0, tz+th*0.82, 0.13, stone.Scale(1.2), glow)
			hwiBanner(m, Frame{fr.P(-wl*0.6, 0.04, tz+th*0.68), fr.X, fr.Y, fr.Z}, 0.1, 0.3, red, gold)
			hwiBanner(m, Frame{fr.P(wl*0.6, 0.04, tz+th*0.68), fr.X, fr.Y, fr.Z}, 0.1, 0.3, c.PC, gold)
		}
	}
	top := W.At(tx, ty, tz+th)
	m.SetMat(MatCut)
	m.ExtrudeZ(top, secOctC(tw*1.12, tw*1.12, tw*0.22), 0, 0.06, 0.012, dk, stone)
	hwiCrenels(m, top.At(0, 0, 0.06), secOctC(tw*1.08, tw*1.08, tw*0.21), 0, 2, 0.07, sil.Scale(0.9), sil)
	for _, a := range []float64{-1, 1} {
		for _, b := range []float64{-1, 1} {
			hwiSpire(m, top.P(a*tw*0.44, b*tw*0.44, 0.06), 0.06, 0.4+0.1*age, 6, sil.Scale(0.9))
		}
	}
	m.SetMat(MatPaint)
	m.LatheAxis(top.P(0, 0, 0.06), v3(0, 0, 1), 0.25, [][2]float64{{0, tw * 0.3}, {0.5, tw * 0.22}, {1, tw * 0.12}}, 8, sil.Scale(0.85), true)
	m.SetMat(MatCrystal)
	cz := 0.31
	m.LatheAxis(top.P(0, 0, cz), v3(0, 0, 1), 0.36+0.06*age, [][2]float64{{0, 0.0}, {0.3, 0.09}, {1, 0}}, 6, glow, true)
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xc0e8ff), top.P(0, 0, cz+0.12), 0.09)
	m.SetMat(MatPaint)
	if c.Age >= 2 {
		for _, q := range [][2]float64{{1, 0}, {0, 1}} {
			bp := v3(tx+q[0]*(tw/2+0.42), ty+q[1]*(tw/2+0.42), bh+0.05)
			wt := v3(tx+q[0]*(tw/2+0.01), ty+q[1]*(tw/2+0.01), tz+th*0.6)
			hwiFlyingButtress(m, bp, wt, 0.5, 0.07, sil.Scale(0.9), sil)
		}
	}
}

func hwiTeleportarium(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	age := float64(c.Age)
	W := WorldFrame()
	sil, gold := hwiAshSilver, hwiAshGold
	stone := hwiAshStone
	glow := hexc(0x80c8ff)
	dk := hexc(0x2c3036)
	cx, cy := s*0.5, s*0.5
	m.SetMat(MatCut)
	m.ExtrudeZ(W.At(s/2, s/2, 0), secOctC(s*0.96, s*0.96, s*0.08), 0, 0.06, 0.02, stone.Scale(0.85), stone)
	m.LatheAxis(v3(cx, cy, 0.06), v3(0, 0, 1), 0.07, [][2]float64{{0, 1.25}, {1, 1.22}}, 24, stone.Scale(1.05), true)
	m.LatheAxis(v3(cx, cy, 0.13), v3(0, 0, 1), 0.07, [][2]float64{{0, 1.08}, {1, 1.05}}, 24, stone.Scale(1.12), true)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(cx, cy, 0.2), v3(0, 0, 1), 0.02, [][2]float64{{0, 0.9}, {1, 0.9}}, 24, sil, true)
	m.SetMat(MatFlat)
	for _, rr := range [][2]float64{{0.78, 0.84}, {0.52, 0.56}, {0.26, 0.29}} {
		n := 24
		for i := 0; i < n; i++ {
			a0, a1 := float64(i)/float64(n)*2*math.Pi, float64(i+1)/float64(n)*2*math.Pi
			P := func(r, a float64) V3 {
				return v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, 0.222)
			}
			m.Glow(glow, P(rr[0], a0), P(rr[1], a0), P(rr[1], a1), P(rr[0], a1))
		}
	}
	pf := Frame{v3(cx, cy, 0.222), v3(1, 0, 0), v3(0, 0, 1), v3(0, -1, 0)}
	m.SetMat(MatPaint)
	m.Extrude(pf, [][2]float64{{-0.03, -0.18}, {0.03, -0.18}, {0.03, 0.12}, {0, 0.2}, {-0.03, 0.12}}, 0, 0.008, 0.003, gold.Scale(0.85), gold)
	m.Extrude(pf, [][2]float64{{-0.09, -0.1}, {0.09, -0.1}, {0.09, -0.07}, {-0.09, -0.07}}, 0, 0.01, 0.003, gold.Scale(0.85), gold)
	R := 0.72
	ph := 0.6
	aw := R * math.Sqrt2
	for i := 0; i < 4; i++ {
		a := math.Pi/4 + float64(i)*math.Pi/2
		p := v3(cx+math.Cos(a)*R, cy+math.Sin(a)*R, 0.22)
		m.SetMat(MatPaint)
		m.BevelBox(Frame{p.Add(v3(0, 0, 0.04)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.11, 0.11, 0.04, 0.015, dk, sil)
		m.LatheAxis(p.Add(v3(0, 0, 0.08)), v3(0, 0, 1), ph, [][2]float64{{0, 0.07}, {0.05, 0.06}, {0.95, 0.055}, {1, 0.075}}, 10, sil, true)
		m.LatheAxis(p.Add(v3(0, 0, 0.08+ph*0.5)), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.064}, {1, 0.064}}, 10, c.PC, true)
		m.SetMat(MatFlat)
		for _, z := range []float64{0.25, 0.4} {
			m.Torus(p.Add(v3(0, 0, 0.08+ph*z)), v3(0, 0, 1), 0.07, 0.012, 10, 4, glow)
		}
		m.SetMat(MatPaint)
		m.BevelBox(Frame{p.Add(v3(0, 0, 0.08+ph+0.03)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.085, 0.085, 0.03, 0.01, gold.Scale(0.8), gold)
		b := math.Pi/4 + float64(i+1)*math.Pi/2
		q := v3(cx+math.Cos(b)*R, cy+math.Sin(b)*R, 0.22)
		mid := lerp3(p, q, 0.5)
		along := q.Sub(p).Norm()
		out := v3(mid.X-cx, mid.Y-cy, 0).Norm()
		af := Frame{v3(mid.X, mid.Y, 0.22+ph+0.06), along, out, v3(0, 0, 1)}
		outer := hwiArchH(aw+0.12, 0.62, 6)
		inner := hwiArchH(aw-0.1, 0.48, 6)
		var band [][2]float64
		band = append(band, outer[0])
		for k := len(outer) - 1; k >= 2; k-- {
			band = append(band, outer[k])
		}
		band = append(band, outer[1], inner[1])
		for k := 2; k < len(inner); k++ {
			band = append(band, inner[k])
		}
		band = append(band, inner[0])
		m.Extrude(af, band, -0.04, 0.04, 0.01, sil.Scale(0.95), sil)
		m.Stud(af.P(0, 0.042, 0.56), out, 0.04, 0.02, gold)
	}
	rz := 0.22 + ph + 0.06 + 0.62
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(R*1.5, R*1.5, 0.3), rz-0.05, rz+0.04, 0.012, dk, sil.Scale(0.9))
	m.LatheAxis(v3(cx, cy, rz+0.04), v3(0, 0, 1), 0.45+0.15*age, [][2]float64{{0, 0.38}, {0.1, 0.4}, {0.18, 0.32}, {1, 0}}, 8, sil.Scale(0.85), true)
	for i := 0; i < 4; i++ {
		a := math.Pi/4 + float64(i)*math.Pi/2
		m.SetMat(MatPaint)
		hwiSpire(m, v3(cx+math.Cos(a)*R*1.06, cy+math.Sin(a)*R*1.06, 0.22+0.08+ph+0.06), 0.06, 0.4+0.1*age, 6, sil.Scale(0.9))
	}
	m.SetMat(MatCrystal)
	cz := rz + 0.5 + 0.15*age
	m.LatheAxis(v3(cx, cy, cz), v3(0, 0, 1), 0.28, [][2]float64{{0, 0}, {0.35, 0.07}, {1, 0}}, 6, glow, true)
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xc0e8ff), v3(cx, cy, cz+0.1), 0.07)
	m.Glow(hexc(0x4a90c8), v3(cx-0.2, cy-0.2, 0.25), v3(cx+0.2, cy+0.2, 0.25), v3(cx+0.12, cy+0.12, rz-0.08), v3(cx-0.12, cy-0.12, rz-0.08))
	for i, q := range [][2]float64{{0.13, 0.85}, {0.85, 0.13}} {
		p := v3(s*q[0], s*q[1], 0.06)
		ch := 0.9 + 0.15*age
		m.SetMat(MatPaint)
		m.BevelBox(Frame{p.Add(v3(0, 0, 0.06)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.12, 0.12, 0.06, 0.02, dk, sil)
		m.LatheAxis(p.Add(v3(0, 0, 0.12)), v3(0, 0, 1), ch, [][2]float64{{0, 0.06}, {0.9, 0.045}, {1, 0.02}}, 8, sil.Scale(0.9), true)
		m.SetMat(MatFlat)
		for k := 0; k < 4; k++ {
			m.Torus(p.Add(v3(0, 0, 0.25+float64(k)*ch*0.18)), v3(0, 0, 1), 0.075, 0.014, 10, 4, []RGB{glow, gold}[k%2])
		}
		m.GlowDot(hexc(0xc0e8ff), p.Add(v3(0, 0, 0.14+ch)), 0.05)
		m.SetMat(MatMetal)
		a := math.Pi/4 + float64(1+2*i)*math.Pi/2
		pp := v3(cx+math.Cos(a)*R, cy+math.Sin(a)*R, 0.24)
		m.TubePath(Spline([]V3{p.Add(v3(0, 0, 0.1)), lerp3(p, pp, 0.5).Add(v3(0, 0, -0.04)), pp}, 4), 0.025, 0.025, 6, hwiGun)
	}
	m.SetMat(MatMetal)
	fp := v3(s*0.9, s*0.9, 0.06)
	m.Tube(fp, fp.Add(v3(0, 0, 0.9)), 0.012, 6, hwiGun)
	hwiBanner(m, Frame{fp.Add(v3(0, -0.12, 0.86)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.22, 0.4, c.PC, gold)
}

var (
	hwiBRRed   = hexc(0x8a1c1c)
	hwiBRCream = hexc(0xc9b98a)
)

func hwiHalberd(m *Mesh, a, b V3, gold RGB) {
	old := m.SetMat(MatMetal)
	dir := b.Sub(a).Norm()
	m.Tube(a, b, 0.011, 8, hwiSteel.Scale(0.8))
	for _, t := range []float64{0.05, 0.55, 0.78} {
		p := lerp3(a, b, t)
		m.Tube(p.Sub(dir.Mul(0.01)), p.Add(dir.Mul(0.012)), 0.017, 8, gold)
	}
	side := dir.Cross(v3(0, 1, 0))
	if side.Len() < 1e-3 {
		side = dir.Cross(v3(1, 0, 0))
	}
	side = side.Norm()
	nrm := dir.Cross(side).Norm()
	bf := Frame{b, side, nrm, dir}
	blade := [][2]float64{{-0.014, -0.01}, {0.014, -0.01}, {0.05, 0.02}, {0.07, 0.09}, {0.03, 0.08}, {0.012, 0.12}, {0, 0.26}, {-0.012, 0.12}, {-0.03, 0.05}}
	m.Extrude(bf, blade, -0.005, 0.005, 0.002, hwiSteel.Scale(1.35), hwiSteel.Scale(1.5))
	m.SetMat(MatFlat)
	m.Glow(hexc(0x9ad8ff), bf.P(0, 0.0055, 0.03), bf.P(0.005, 0.0055, 0.12), bf.P(0, 0.0055, 0.22), bf.P(-0.005, 0.0055, 0.12))
	m.SetMat(old)
}

func hwiMarBld(m *Mesh, k BKind, c *SFBCtx) bool {
	switch k {
	case BTownCenter:
		hwiStronghold(m, c)
		return true
	case BBarracks:
		hwiChapelBarracks(m, c)
		return true
	}
	return false
}

func hwiStronghold(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	age := float64(c.Age)
	W := WorldFrame()
	stone := hexc(0x8a8a86)
	wall := hexc(0x7c7e80)
	red := c.Main
	gold := hwiGold
	dk := hexc(0x3c3c40)
	cx, cy := s/2, s/2
	base := W.At(cx, cy, 0)
	m.SetMat(MatCut)
	m.ExtrudeZ(base, secOctC(s*0.97, s*0.97, s*0.1), 0, 0.1, 0.04, stone.Scale(0.9), stone)
	m.ExtrudeZ(base, secOctC(s*0.84, s*0.84, s*0.08), 0.1, 0.16, 0.03, stone, stone.Scale(1.05))
	bw := s * 0.6
	H := 1.25 + 0.08*age
	m.LoftF(base.Pitch(math.Pi/2).At(0.16, 0, 0), []float64{0, 0.45}, [][][2]float64{secOctC(bw*1.16, bw*1.16, bw*0.12), secOctC(bw, bw, bw*0.1)}, wall.Scale(0.92), false)
	m.ExtrudeZ(base, secOctC(bw, bw, bw*0.1), 0.16, H, 0.03, wall, wall.Scale(1.04))
	half := bw / 2
	for face := 0; face < 2; face++ {
		var fr Frame
		if face == 0 {
			fr = hwiWallFrame(v3(cx+half, cy, 0), v3(0, 1, 0), v3(1, 0, 0))
		} else {
			fr = hwiWallFrame(v3(cx, cy+half, 0), v3(-1, 0, 0), v3(0, 1, 0))
		}
		wl := half - bw*0.1
		m.SetMat(MatCut)
		for _, z := range []float64{0.62, H - 0.18} {
			m.Groove(fr.P(-wl, 0.001, z), fr.P(wl, 0.001, z), fr.Y, 0.012, dk)
		}
		m.SetMat(MatPaint)
		m.BevelBox(Frame{fr.P(0, 0.012, H-0.1), fr.X, fr.Y, fr.Z}, wl, 0.012, 0.05, 0.006, red, red)
		m.SetMat(MatCut)
		for _, x := range []float64{-wl * 0.72, wl * 0.72} {
			hwiButtress(m, fr, x, 0.16, H-0.1, 0.22, 0.13, wall.Scale(0.95), wall)
		}
		if face == 0 {
			for _, x := range []float64{-wl * 0.36, 0, wl * 0.36} {
				hwiWindow(m, fr, x, 0.72, 0.1, 0.32, stone, hwiWin, true)
				hwiWindow(m, fr, x, 0.28, 0.07, 0.18, stone, hwiWin, false)
			}
			exuHDRivets(m, fr.P(-wl, 0.005, 0.62), fr.P(wl, 0.005, 0.62), fr.Y, 0.08, 0.012, wall.Scale(0.85))
		} else {
			gf := Frame{fr.P(0, 0, 0.16), fr.X, fr.Y, fr.Z}
			m.Extrude(gf, hwiArch(0.62, 0.78, 5), 0, 0.09, 0.02, stone.Scale(0.95), stone)
			m.SetMat(MatPaint)
			m.Extrude(gf, hwiArch(0.46, 0.64, 5), 0.09, 0.11, 0.008, red.Scale(0.85), red)
			m.SetMat(MatMetal)
			m.Groove(gf.P(0, 0.112, 0.0), gf.P(0, 0.112, 0.62), fr.Y, 0.012, dk)
			for _, z := range []float64{0.14, 0.34} {
				m.BevelBox(Frame{gf.P(0, 0.115, z), fr.X, fr.Y, fr.Z}, 0.22, 0.008, 0.018, 0.005, gold, gold)
			}
			m.SetMat(MatPaint)
			hwiCrest(m, Frame{fr.P(0, 0.09, 1.08), fr.X, fr.Y, fr.Z}, 0.34, 0.03, gold)
			m.LatheAxis(fr.P(0, 0.09, 1.08), fr.Y, 0.02, [][2]float64{{0, 0.09}, {1, 0.085}}, 16, hwiBRCream, true)
			m.LatheAxis(fr.P(0, 0.11, 1.07), fr.Y, 0.012, [][2]float64{{0, 0.045}, {1, 0.04}}, 12, hexc(0x5a0e0e), true)
			for _, x := range []float64{-wl * 0.45, wl * 0.45} {
				hwiBanner(m, Frame{fr.P(x, 0.03, H-0.14), fr.X, fr.Y, fr.Z}, 0.2, 0.62, c.PC, gold)
			}
			m.SetMat(MatCut)
			for i := 0; i < 3; i++ {
				m.BevelBox(Frame{fr.P(0, 0.16+0.07*float64(3-i), 0.16-0.035*float64(i+1)+0.0175), fr.X, fr.Y, fr.Z}, 0.38, 0.06, 0.0175, 0.005, stone, stone.Scale(1.05))
			}
		}
	}
	roof := W.At(cx, cy, H)
	m.SetMat(MatCut)
	m.ExtrudeZ(roof, secOctC(bw*1.04, bw*1.04, bw*0.11), 0, 0.05, 0.015, dk, wall.Scale(0.9))
	hwiCrenels(m, roof.At(0, 0, 0.05), secOctC(bw*1.02, bw*1.02, bw*0.11), 0, 3, 0.09, wall, wall.Scale(1.06))
	for _, a := range []float64{-1, 1} {
		for _, b := range []float64{-1, 1} {
			p := v3(cx+a*half*1.02, cy+b*half*1.02, 0.16)
			th := H + 0.22
			m.ExtrudeZ(W.At(p.X, p.Y, 0), secOctC(0.42, 0.42, 0.12), 0.16, th, 0.02, wall.Scale(0.97), wall)
			m.ExtrudeZ(W.At(p.X, p.Y, 0), secOctC(0.48, 0.48, 0.14), th, th+0.05, 0.012, dk, wall.Scale(0.9))
			hwiCrenels(m, W.At(p.X, p.Y, th+0.05), secOctC(0.46, 0.46, 0.13), 0, 1, 0.07, wall, wall.Scale(1.06))
			if a > 0 || b > 0 {
				fr := hwiWallFrame(v3(p.X+a*0.21, p.Y, 0), v3(0, 1, 0), v3(a, 0, 0))
				if b > 0 && a < 0 {
					fr = hwiWallFrame(v3(p.X, p.Y+0.21, 0), v3(-1, 0, 0), v3(0, 1, 0))
				}
				hwiWindow(m, fr, 0, H*0.55, 0.06, 0.2, stone, hwiWin, false)
			}
			m.SetMat(MatPaint)
			if c.Age >= 1 {
				m.LatheAxis(v3(p.X, p.Y, th+0.05), v3(0, 0, 1), 0.38+0.08*age, [][2]float64{{0, 0.19}, {0.12, 0.2}, {0.2, 0.17}, {1, 0}}, 8, red, true)
				m.Sphere(p.X, p.Y, th+0.45+0.08*age, 0.025, 6, gold)
			}
			m.SetMat(MatCut)
		}
	}
	tx, ty := cx-bw*0.12, cy-bw*0.12
	tw := bw * 0.42
	th := 0.75 + 0.22*age
	tb := W.At(tx, ty, H+0.05)
	m.ExtrudeZ(tb, secOctC(tw, tw, tw*0.16), 0, th, 0.02, wall, wall.Scale(1.04))
	for face := 0; face < 2; face++ {
		var fr Frame
		if face == 0 {
			fr = hwiWallFrame(v3(tx+tw/2, ty, H+0.05), v3(0, 1, 0), v3(1, 0, 0))
		} else {
			fr = hwiWallFrame(v3(tx, ty+tw/2, H+0.05), v3(-1, 0, 0), v3(0, 1, 0))
		}
		hwiWindow(m, fr, -tw*0.18, th*0.38, 0.09, th*0.38, stone, hwiWin, true)
		hwiWindow(m, fr, tw*0.18, th*0.38, 0.09, th*0.38, stone, hwiWin, true)
		m.SetMat(MatPaint)
		m.BevelBox(Frame{fr.P(0, 0.01, th-0.06), fr.X, fr.Y, fr.Z}, tw*0.46, 0.012, 0.035, 0.006, red, red)
		m.SetMat(MatCut)
		if face == 1 {
			hwiRose(m, fr, 0, th*0.2+0.12, 0.09, stone, hexc(0xff9a50))
		}
	}
	tt := tb.At(0, 0, th)
	m.ExtrudeZ(tt, secOctC(tw*1.1, tw*1.1, tw*0.18), 0, 0.05, 0.012, dk, wall.Scale(0.9))
	hwiCrenels(m, tt.At(0, 0, 0.05), secOctC(tw*1.06, tw*1.06, tw*0.17), 0, 2, 0.07, wall, wall.Scale(1.06))
	m.SetMat(MatPaint)
	spH := 0.55 + 0.25*age
	m.LatheAxis(tt.P(0, 0, 0.05), v3(0, 0, 1), spH, [][2]float64{{0, tw * 0.34}, {0.08, tw * 0.36}, {0.14, tw * 0.3}, {1, 0}}, 8, red, true)
	m.SetMat(MatMetal)
	m.Tube(tt.P(0, 0, 0.05+spH*0.95), tt.P(0, 0, 0.05+spH+0.22), 0.012, 5, hwiGun)
	m.GlowDot(hexc(0xff3020), tt.P(0, 0, 0.05+spH+0.23), 0.025)
	m.SetMat(MatCloth)
	fp := tt.P(tw*0.4, -tw*0.4, 0.05)
	m.SetMat(MatMetal)
	m.Tube(fp, fp.Add(v3(0, 0, 0.45)), 0.01, 5, hwiGun)
	m.SetMat(MatCloth)
	m.Face(c.PC, fp.Add(v3(0, 0, 0.44)), fp.Add(v3(0.2, -0.05, 0.42)), fp.Add(v3(0.2, -0.05, 0.3)), fp.Add(v3(0, 0, 0.3)))
	m.SetMat(MatCut)
	if c.Age >= 2 {
		for _, q := range [][2]float64{{1, 0}, {0, 1}} {
			bp := v3(cx+q[0]*(half+0.42), cy+q[1]*(half+0.42), 0.16)
			wt := v3(cx+q[0]*(half+0.01), cy+q[1]*(half+0.01), H-0.25)
			if q[0] > 0 {
				bp.Y -= half * 0.35
				wt.Y -= half * 0.35
			} else {
				bp.X += half * 0.35
				wt.X += half * 0.35
			}
			hwiFlyingButtress(m, bp, wt, H*0.65, 0.08, wall.Scale(0.95), wall)
		}
	}
	if c.Age >= 3 {
		for _, q := range [][2]float64{{-1, 1}, {1, -1}} {
			p := v3(tx+q[0]*tw*0.55, ty+q[1]*tw*0.55, H+0.05)
			m.ExtrudeZ(W.At(p.X, p.Y, 0), secOctC(0.16, 0.16, 0.05), p.Z, p.Z+th*0.7, 0.01, wall, wall)
			m.SetMat(MatPaint)
			hwiSpire(m, v3(p.X, p.Y, p.Z+th*0.7), 0.09, 0.4, 8, red)
			m.SetMat(MatCut)
		}
	}
	m.SetMat(MatPaint)
	for i, q := range [][2]float64{{0.2, 0.25}, {0.32, 0.22}, {0.26, 0.36}} {
		p := v3(s*0.08+q[0]*0.6, s*0.08+q[1]*0.6, 0.16)
		m.BevelBox(W.At(p.X, p.Y, p.Z+0.045), 0.07, 0.05, 0.045, 0.01, []RGB{red.Scale(0.8), hexc(0x4a4a44), red.Scale(0.8)}[i], red)
	}
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{0.9, 0.08}, {0.08, 0.9}} {
		p := v3(s*q[0], s*q[1], 0.1)
		m.Tube(p, p.Add(v3(0, 0, 0.32)), 0.02, 6, hwiGun)
		m.GlowDot(hexc(0xff4030), p.Add(v3(0, 0, 0.34)), 0.03)
	}
}

func hwiChapelBarracks(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	age := float64(c.Age)
	W := WorldFrame()
	stone := hexc(0x8a8a86)
	wall := hexc(0x7a7c7e)
	red := c.Main
	gold := hwiGold
	dk := hexc(0x3c3c40)
	m.SetMat(MatCut)
	m.ExtrudeZ(W.At(s/2, s/2, 0), secOctC(s*0.96, s*0.96, s*0.06), 0, 0.08, 0.03, stone.Scale(0.9), stone)
	nx0, nx1 := s*0.12, s*0.78
	ny0, ny1 := s*0.24, s*0.7
	nw := ny1 - ny0
	H := 0.95 + 0.05*age
	ncx, ncy := (nx0+nx1)/2, (ny0+ny1)/2
	m.ExtrudeZ(W.At(ncx, ncy, 0), secOctC(nx1-nx0, nw, 0.04), 0.08, H, 0.02, wall, wall)
	m.SetMat(MatTile)
	hwiGable(m, W.At(ncx, ncy, H), nx1-nx0, nw, 0.62, 0.05, red.Scale(0.85))
	m.SetMat(MatMetal)
	m.Tube(v3(nx0, ncy, H+0.625), v3(nx1, ncy, H+0.625), 0.02, 6, gold.Scale(0.8))
	for i := 0; i < 3; i++ {
		x := nx0 + (nx1-nx0)*(0.2+0.3*float64(i))
		m.LatheAxis(v3(x, ncy, H+0.62), v3(0, 0, 1), 0.16, [][2]float64{{0, 0.025}, {0.3, 0.02}, {1, 0}}, 6, gold, true)
	}
	m.SetMat(MatCut)
	fr := hwiWallFrame(v3(ncx, ny1, 0), v3(-1, 0, 0), v3(0, 1, 0))
	L := nx1 - nx0
	for i := 0; i < 4; i++ {
		x := -L/2 + L*(float64(i)+0.5)/4
		hwiButtress(m, fr, x+L/8, 0.08, H-0.05, 0.2, 0.1, wall.Scale(0.95), wall)
		if i < 4 {
			hwiWindow(m, fr, x, 0.32, 0.12, 0.42, stone, hwiWin, true)
		}
	}
	m.Groove(fr.P(-L/2, 0.001, 0.25), fr.P(L/2, 0.001, 0.25), fr.Y, 0.012, dk)
	m.Groove(fr.P(-L/2, 0.001, H-0.08), fr.P(L/2, 0.001, H-0.08), fr.Y, 0.012, dk)
	ff := hwiWallFrame(v3(nx1, ncy, 0), v3(0, 1, 0), v3(1, 0, 0))
	m.Extrude(Frame{v3(nx1, ncy, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-nw/2 - 0.03, H}, {nw/2 + 0.03, H}, {0, H + 0.7}}, 0.0, 0.06, 0.01, wall, wall)
	gf := Frame{ff.P(0, 0, 0.08), ff.X, ff.Y, ff.Z}
	m.Extrude(gf, hwiArch(0.42, 0.62, 5), 0, 0.08, 0.02, stone.Scale(0.95), stone)
	m.SetMat(MatPaint)
	m.Extrude(gf, hwiArch(0.3, 0.5, 5), 0.08, 0.1, 0.008, red.Scale(0.8), red.Scale(0.9))
	m.SetMat(MatMetal)
	m.Groove(gf.P(0, 0.102, 0), gf.P(0, 0.102, 0.48), ff.Y, 0.01, dk)
	m.SetMat(MatCut)
	hwiRose(m, ff, 0, H+0.12, 0.14, stone, hexc(0xff9a50))
	hwiCrest(m, Frame{ff.P(0, 0.08, 0.82), ff.X, ff.Y, ff.Z}, 0.2, 0.02, gold)
	for _, y := range []float64{-nw/2 + 0.02, nw/2 - 0.02} {
		hwiButtress(m, ff, y, 0.08, H+0.05, 0.18, 0.1, wall.Scale(0.95), wall)
	}
	for i := 0; i < 2; i++ {
		m.BevelBox(Frame{ff.P(0, 0.12+0.07*float64(2-i), 0.08-0.03*float64(i+1)+0.015), ff.X, ff.Y, ff.Z}, 0.28, 0.06, 0.015, 0.005, stone, stone.Scale(1.05))
	}
	for _, y := range []float64{-nw * 0.3, nw * 0.3} {
		hwiBanner(m, Frame{ff.P(y, 0.03, H-0.05), ff.X, ff.Y, ff.Z}, 0.14, 0.5, c.PC, gold)
	}
	tx, ty := nx1-0.12, ny1+0.06
	tw := 0.46
	th := 1.55 + 0.25*age
	m.SetMat(MatCut)
	m.ExtrudeZ(W.At(tx, ty, 0), secOctC(tw, tw, 0.06), 0.08, th, 0.02, wall, wall.Scale(1.04))
	for face := 0; face < 2; face++ {
		var tf Frame
		if face == 0 {
			tf = hwiWallFrame(v3(tx+tw/2, ty, 0), v3(0, 1, 0), v3(1, 0, 0))
		} else {
			tf = hwiWallFrame(v3(tx, ty+tw/2, 0), v3(-1, 0, 0), v3(0, 1, 0))
		}
		hwiWindow(m, tf, 0, th-0.62, 0.11, 0.4, stone, hwiWin, true)
		hwiWindow(m, tf, 0, 0.45, 0.07, 0.22, stone, hwiWin, false)
		m.Groove(tf.P(-tw/2, 0.001, th-0.72), tf.P(tw/2, 0.001, th-0.72), tf.Y, 0.012, dk)
		if face == 1 {
			exuISkullX2(m, tf.P(0, 0.02, th-0.82), tf.Y, 0.045)
		}
		for _, x := range []float64{-tw / 2, tw / 2} {
			hwiButtress(m, tf, x*0.92, 0.08, th*0.6, 0.08, 0.07, wall.Scale(0.95), wall)
		}
	}
	m.ExtrudeZ(W.At(tx, ty, 0), secOctC(tw*1.12, tw*1.12, 0.07), th, th+0.05, 0.012, dk, wall.Scale(0.9))
	for _, a := range []float64{-1, 1} {
		for _, b := range []float64{-1, 1} {
			m.SetMat(MatCut)
			hwiSpire(m, v3(tx+a*tw*0.45, ty+b*tw*0.45, th+0.05), 0.045, 0.22, 6, wall)
		}
	}
	m.SetMat(MatPaint)
	spH := 0.65 + 0.2*age
	m.LatheAxis(v3(tx, ty, th+0.05), v3(0, 0, 1), spH, [][2]float64{{0, tw * 0.42}, {0.08, tw * 0.44}, {0.13, tw * 0.36}, {1, 0}}, 8, red, true)
	m.SetMat(MatMetal)
	m.Tube(v3(tx, ty, th+0.05+spH*0.95), v3(tx, ty, th+spH+0.25), 0.01, 5, gold)
	m.Tube(v3(tx-0.06, ty, th+spH+0.17), v3(tx+0.06, ty, th+spH+0.17), 0.008, 5, gold)
	m.SetMat(MatCut)
	if c.Age >= 2 {
		for i := 0; i < 2; i++ {
			x := nx0 + L*(0.3+0.4*float64(i))
			hwiFlyingButtress(m, v3(x, ny0-0.32, 0.08), v3(x, ny0-0.01, H-0.2), H*0.7, 0.07, wall.Scale(0.95), wall)
		}
	}
	if c.Age >= 1 {
		m.LatheAxis(v3(nx0, ncy, 0.08), v3(0, 0, 1), H*0.8, [][2]float64{{0, nw * 0.4}, {1, nw * 0.4}}, 10, wall, true)
		m.SetMat(MatPaint)
		m.LatheAxis(v3(nx0, ncy, 0.08+H*0.8), v3(0, 0, 1), 0.3, [][2]float64{{0, nw * 0.43}, {1, 0}}, 10, red, true)
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(s*0.88, s*0.18, 0.13), 0.07, 0.06, 0.05, 0.01, red.Scale(0.8), red)
	m.BevelBox(W.At(s*0.78, s*0.12, 0.13), 0.06, 0.06, 0.05, 0.01, hexc(0x4a4a44), hexc(0x5a5a52))
}

var (
	hwiSoBArmor = hexc(0x26262c)
	hwiSoBRobe  = hexc(0xe4ddcc)
	hwiSoBRed   = hexc(0x8e1b1b)
	hwiSoBHair  = hexc(0xe8e4dc)
	hwiSoBGold  = hexc(0xc9a040)
	hwiMarble   = hexc(0xd6d0c2)
	hwiRoofDk   = hexc(0x4a1418)
)

func hwiFleur(m *Mesh, fr Frame, s, th float64, col RGB) {
	mid := [][2]float64{{-0.12, -0.25}, {0.12, -0.25}, {0.16, 0.2}, {0, 0.95}, {-0.16, 0.2}}
	for _, q := range []struct {
		p    [][2]float64
		mirr float64
	}{{mid, 1}} {
		var p [][2]float64
		for _, v := range q.p {
			p = append(p, [2]float64{v[0] * s, v[1] * s})
		}
		m.Extrude(fr, p, 0, th, th*0.4, col.Scale(0.85), col)
	}
	for _, d := range []float64{-1, 1} {
		pet := [][2]float64{{d * 0.12, -0.05}, {d * 0.2, 0.45}, {d * 0.5, 0.62}, {d * 0.75, 0.42}, {d * 0.62, 0.05}, {d * 0.42, -0.12}}
		var p [][2]float64
		for _, v := range pet {
			p = append(p, [2]float64{v[0] * s, v[1] * s})
		}
		m.Extrude(fr, p, 0, th*0.8, th*0.35, col.Scale(0.85), col)
	}
	m.Extrude(fr, [][2]float64{{-0.55 * s, -0.12 * s}, {0.55 * s, -0.12 * s}, {0.5 * s, -0.3 * s}, {-0.5 * s, -0.3 * s}}, 0, th*1.2, th*0.4, col.Scale(0.85), col)
	m.Extrude(fr, [][2]float64{{-0.1 * s, -0.3 * s}, {0.1 * s, -0.3 * s}, {0.18 * s, -0.7 * s}, {0, -0.6 * s}, {-0.18 * s, -0.7 * s}}, 0, th*0.8, th*0.35, col.Scale(0.85), col)
}

func hwiExorcist(m *Mesh, c *SFCtx, L float64) {
	hwiExorcistK(m, c, L, 0)
}

func hwiExorcistK(m *Mesh, c *SFCtx, L float64, big int) {
	m.ZBuf = true
	col := hexc(0x2a2a30)
	trim := hwiSoBGold
	red := hwiSoBRed
	h := hwiBoxtrackHull(m, c, col, trim, true)
	W := WorldFrame()
	gl := FrameAlong(v3(0.43, 0, 0.34), v3(0.3, 0, 0.44), v3(0, 0, 1))
	hwiFleur(m, Frame{gl.P(0.07, 0, 0.012), v3(0, -1, 0), gl.Z, gl.X.Mul(-1)}, 0.06, 0.008, trim)
	bm := gl.P(0.05, -0.2, 0.012)
	m.SetMat(MatPaint)
	m.LatheAxis(bm, gl.Z, 0.025, [][2]float64{{0, 0.035}, {1, 0.025}}, 10, col.Scale(0.8), true)
	hwiHeavyAutogun(m, c, Frame{bm.Add(gl.Z.Mul(0.015)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.5, false)
	ob := W.At(-0.12, 0, h.Top)
	m.SetMat(MatPaint)
	m.LatheAxis(ob.P(0, 0, 0), v3(0, 0, 1), 0.015, [][2]float64{{0, 0.2}, {1, 0.195}}, 16, col.Scale(0.75), true)
	m.ExtrudeZ(ob.At(0, 0, 0.012), secOctC(0.34, 0.4, 0.06), 0, 0.09, 0.012, col, col.Scale(1.1))
	m.ExtrudeZ(ob.At(0, 0, 0.1), secOctC(0.36, 0.42, 0.065), 0, 0.015, 0.005, trim.Scale(0.8), trim)
	for _, d := range []float64{-1, 1} {
		fr := hwiWallFrame(v3(-0.12, d*0.2, h.Top), v3(-d, 0, 0), v3(0, d, 0))
		for _, x := range []float64{-0.08, 0.0, 0.08} {
			m.SetMat(MatFlat)
			in := hwiArch(0.045, 0.06, 3)
			pts := make([]V3, len(in))
			for i, q := range in {
				pts[i] = fr.P(x+q[0], 0.002, 0.025+q[1])
			}
			glow := []RGB{hexc(0xff5030), hexc(0xffc040), hexc(0x5090ff)}[int(x*12.5+1.01)%3]
			m.Glow(glow, pts...)
		}
		m.SetMat(MatPaint)
		m.Face(c.PC, fr.P(-0.15, 0.0015, 0.098), fr.P(0.15, 0.0015, 0.098), fr.P(0.15, 0.0015, 0.112), fr.P(-0.15, 0.0015, 0.112))
	}
	ot := ob.At(0, 0, 0.115)
	back := Frame{ot.P(-0.1, 0, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	m.Extrude(back, hwiArchH(0.4, 0.33, 5), 0, 0.03, 0.008, col.Scale(1.1), col.Scale(1.2))
	m.Extrude(Frame{back.O.Add(v3(0.002, 0, 0)), back.X, back.Y, back.Z}, hwiArchH(0.43, 0.355, 5), -0.002, 0.0, 0.0, trim, trim)
	for _, d := range []float64{-1, 1} {
		p := ot.P(-0.09, d*0.2, 0)
		m.BevelBox(W.At(p.X, p.Y, p.Z+0.125), 0.035, 0.025, 0.125, 0.008, col.Scale(1.05), col.Scale(1.2))
		m.SetMat(MatMetal)
		hwiSpire(m, p.Add(v3(0, 0, 0.25)), 0.025, 0.08+0.12*float64(big), 6, trim)
		m.SetMat(MatPaint)
	}
	m.SetMat(MatMetal)
	fire := c.Fight && c.Atk > 0.5
	for row := 0; row < 2+big; row++ {
		x := -0.05 + float64(row)*0.055
		n := 7 + 2*big
		mid := float64(n-1) / 2
		for i := 0; i < n; i++ {
			y := (float64(i) - mid) * (0.048 - 0.006*float64(big))
			hh := 0.27 + 0.06*float64(big) - 0.03*math.Abs(float64(i)-mid) - 0.045*float64(row)
			r := 0.019 - 0.002*float64(row)
			p := ot.P(x, y, 0)
			m.LatheAxis(p, v3(0, 0, 1), hh, [][2]float64{{0, r}, {0.93, r}, {1, r * 1.2}}, 8-2*big, hwiBrass.Scale(1.05+0.05*float64(row)), false)
			m.SetMat(MatFlat)
			hole := make([]V3, 8)
			for k := range hole {
				a := float64(k) / 8 * 2 * math.Pi
				hole[k] = p.Add(v3(math.Cos(a)*r*1.2, math.Sin(a)*r*1.2, hh))
			}
			m.Face(hexc(0x0c0c0c), hole...)
			m.Face(hexc(0x101010), p.Add(v3(r*1.01, -r*0.5, 0.05)), p.Add(v3(r*1.01, r*0.5, 0.05)), p.Add(v3(r*1.01, r*0.4, 0.075)), p.Add(v3(r*1.01, -r*0.4, 0.075)))
			if fire && (i+row+c.Frame)%3 == 0 {
				m.GlowDot(hexc(0xffc070), p.Add(v3(0, 0, hh+0.03)), 0.03)
			}
			m.SetMat(MatMetal)
		}
	}
	m.SetMat(MatPaint)
	hwiFleur(m, Frame{ot.P(-0.085, 0, 0.35), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.055, 0.01, trim)
	hwiBanner(m, Frame{ot.P(-0.135, 0.0, 0.25), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, 0.16, 0.2, red, trim)
	for _, d := range []float64{-1, 1} {
		p := v3(0.22, d*0.3, h.Top)
		m.SetMat(MatMetal)
		m.LatheAxis(p, v3(0, 0, 1), 0.03, [][2]float64{{0, 0.02}, {0.3, 0.008}, {1, 0.016}}, 8, trim, true)
		m.SetMat(MatFlat)
		for _, q := range [][2]float64{{0, 0}, {0.012, 0.01}, {-0.01, 0.012}} {
			cp := p.Add(v3(q[0], q[1], 0.03))
			m.LatheAxis(cp, v3(0, 0, 1), 0.03+q[0], [][2]float64{{0, 0.005}, {1, 0.005}}, 6, hexc(0xf0e8d0), true)
			m.GlowDot(hexc(0xffc060), cp.Add(v3(0, 0, 0.04+q[0])), 0.007)
		}
	}
	m.SetMat(MatPaint)
	m.Transform(func(p V3) V3 {
		return p.Mul(L)
	})
}

func hwiSisBld(m *Mesh, k BKind, c *SFBCtx) bool {
	switch k {
	case BTownCenter:
		hwiSisCathedral(m, c)
		return true
	case BBarracks:
		hwiConvent(m, c)
		return true
	}
	return false
}

func hwiSisCathedral(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	age := float64(c.Age)
	W := WorldFrame()
	marble := hwiMarble
	wall := marble.Scale(0.95)
	roof := hwiRoofDk
	gold := hwiSoBGold
	dk := marble.Scale(0.55)
	glass := []RGB{hexc(0xff6040), hexc(0xffc050), hexc(0x6090ff)}
	m.SetMat(MatCut)
	m.ExtrudeZ(W.At(s/2, s/2, 0), secOctC(s*0.97, s*0.97, s*0.06), 0, 0.08, 0.03, hexc(0x8a8680), hexc(0x9a968e))
	m.SetMat(MatMarble)
	m.ExtrudeZ(W.At(s*0.47, s*0.47, 0), secOctC(s*0.8, s*0.6, 0.05), 0.08, 0.15, 0.02, marble.Scale(0.9), marble)
	nx0, nx1 := s*0.1, s*0.74
	ny0, ny1 := s*0.3, s*0.62
	nw := ny1 - ny0
	ncx, ncy := (nx0+nx1)/2, (ny0+ny1)/2
	L := nx1 - nx0
	H := 1.15 + 0.05*age
	m.ExtrudeZ(W.At(ncx, ncy, 0), secOctC(L, nw, 0.04), 0.15, H, 0.02, wall, wall)
	m.SetMat(MatTile)
	hwiGable(m, W.At(ncx, ncy, H), L, nw, 0.75, 0.05, roof)
	m.SetMat(MatMetal)
	m.Tube(v3(nx0, ncy, H+0.755), v3(nx1, ncy, H+0.755), 0.02, 6, gold)
	m.SetMat(MatMarble)
	ay1 := ny1 + 0.32
	m.ExtrudeZ(W.At(ncx, (ny1+ay1)/2, 0), secOctC(L, ay1-ny1, 0.03), 0.15, 0.62, 0.015, wall, wall)
	m.SetMat(MatTile)
	g := Frame{v3(ncx, (ny1+ay1)/2, 0.62), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.Extrude(Frame{g.O, g.Y, g.X.Mul(-1), g.Z}, [][2]float64{{-(ay1 - ny1) / 2, 0.25}, {(ay1-ny1)/2 + 0.04, -0.02}, {-(ay1-ny1)/2 - 0.02, -0.02}}, -L/2-0.03, L/2+0.03, 0.008, roof, roof.Scale(0.85))
	fr := hwiWallFrame(v3(ncx, ay1, 0), v3(-1, 0, 0), v3(0, 1, 0))
	cl := hwiWallFrame(v3(ncx, ny1, 0), v3(-1, 0, 0), v3(0, 1, 0))
	for i := 0; i < 5; i++ {
		x := -L/2 + L*(float64(i)+0.5)/5
		m.SetMat(MatMarble)
		hwiWindow(m, fr, x, 0.24, 0.1, 0.28, marble, glass[i%3], false)
		hwiWindow(m, cl, x, 0.9, 0.09, 0.3, marble, glass[(i+1)%3], true)
		if bx := x + L/10; i < 4 && math.Abs(ncx-bx-(ncx-L*0.1)) > 0.35 {
			hwiButtress(m, fr, bx, 0.15, 0.48, 0.14, 0.08, wall.Scale(0.95), wall)
			hwiFlyingButtress(m, v3(ncx-bx, ay1+0.12, 0.15), v3(ncx-bx, ny1+0.01, H-0.12), 0.75, 0.06, wall.Scale(0.95), wall)
		}
	}
	tcx := ncx - L*0.1
	tw2 := 0.52
	ty0, ty1 := ny0-0.3, ay1+0.08
	m.SetMat(MatMarble)
	m.ExtrudeZ(W.At(tcx, (ty0+ty1)/2, 0), secOctC(tw2, ty1-ty0, 0.03), 0.15, H, 0.02, wall, wall)
	m.SetMat(MatTile)
	hwiGable(m, Frame{v3(tcx, (ty0+ty1)/2, H), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, ty1-ty0, tw2, 0.7, 0.05, roof)
	m.SetMat(MatMarble)
	m.Extrude(Frame{v3(tcx, ty1, 0), v3(-1, 0, 0), v3(0, -1, 0), v3(0, 0, 1)}, [][2]float64{{-tw2/2 - 0.03, H}, {tw2/2 + 0.03, H}, {0, H + 0.76}}, 0, 0.06, 0.01, wall, wall)
	tfr := hwiWallFrame(v3(tcx, ty1, 0), v3(-1, 0, 0), v3(0, 1, 0))
	hwiRose(m, tfr, 0, H+0.02, 0.15, marble, hexc(0x7090ff))
	gt := Frame{tfr.P(0, 0, 0.15), tfr.X, tfr.Y, tfr.Z}
	m.Extrude(gt, hwiArch(0.3, 0.55, 5), 0, 0.06, 0.015, marble.Scale(0.92), marble)
	m.SetMat(MatPaint)
	m.Extrude(gt, hwiArch(0.2, 0.42, 5), 0.06, 0.075, 0.006, hwiSoBRed.Scale(0.8), hwiSoBRed)
	m.SetMat(MatMarble)
	for _, x := range []float64{-tw2 / 2, tw2 / 2} {
		hwiButtress(m, tfr, x, 0.15, H+0.05, 0.14, 0.08, wall.Scale(0.95), wall)
		hwiSpire(m, tfr.P(x, 0.07, H+0.05), 0.045, 0.3, 6, wall)
	}
	ff := hwiWallFrame(v3(nx1, ncy, 0), v3(0, 1, 0), v3(1, 0, 0))
	m.SetMat(MatMarble)
	m.Extrude(Frame{v3(nx1, ncy, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-nw/2 - 0.03, H}, {nw/2 + 0.03, H}, {0, H + 0.82}}, 0, 0.06, 0.01, wall, wall)
	hwiRose(m, ff, 0, H-0.05, 0.17, marble, hexc(0xff8050))
	hwiFleur(m, Frame{ff.P(0, 0.06, H+0.32), ff.X, ff.Y, ff.Z}, 0.1, 0.015, gold)
	for _, q := range [][3]float64{{0, 0.3, 0.55}, {-0.32, 0.2, 0.38}, {0.32, 0.2, 0.38}} {
		gf := Frame{ff.P(q[0], 0, 0.15), ff.X, ff.Y, ff.Z}
		m.Extrude(gf, hwiArch(q[1]*1.45, q[2]*1.2, 5), 0, 0.07, 0.015, marble.Scale(0.92), marble)
		m.SetMat(MatPaint)
		m.Extrude(gf, hwiArch(q[1], q[2], 5), 0.07, 0.085, 0.006, hwiSoBRed.Scale(0.8), hwiSoBRed)
		m.SetMat(MatMetal)
		m.Groove(gf.P(0, 0.087, 0), gf.P(0, 0.087, q[2]*0.95), ff.Y, 0.01, gold)
		m.SetMat(MatMarble)
	}
	for i := 0; i < 3; i++ {
		m.BevelBox(Frame{ff.P(0, 0.12+0.07*float64(3-i), 0.15-0.035*float64(i+1)+0.0175), ff.X, ff.Y, ff.Z}, 0.55, 0.06, 0.0175, 0.005, marble, marble.Scale(1.03))
	}
	th := 2.1 + 0.25*age
	spH := 0.85 + 0.25*age
	for _, d := range []float64{-1, 1} {
		tx, ty := nx1-0.12, ncy+d*(nw/2+0.12)
		tw := 0.4
		m.SetMat(MatMarble)
		m.ExtrudeZ(W.At(tx, ty, 0), secOctC(tw, tw, 0.05), 0.15, th, 0.02, wall, wall.Scale(1.04))
		for face := 0; face < 2; face++ {
			var tf Frame
			if face == 0 {
				tf = hwiWallFrame(v3(tx+tw/2, ty, 0), v3(0, 1, 0), v3(1, 0, 0))
			} else {
				if d < 0 {
					continue
				}
				tf = hwiWallFrame(v3(tx, ty+tw/2, 0), v3(-1, 0, 0), v3(0, 1, 0))
			}
			hwiWindow(m, tf, 0, th-0.65, 0.1, 0.42, marble, glass[(face+int(d+1))%3], true)
			hwiWindow(m, tf, 0, 0.5, 0.07, 0.24, marble, glass[2], false)
			m.Groove(tf.P(-tw/2, 0.001, th-0.75), tf.P(tw/2, 0.001, th-0.75), tf.Y, 0.012, dk)
			hwiButtress(m, tf, -tw*0.46, 0.15, th*0.55, 0.07, 0.06, wall.Scale(0.95), wall)
			hwiButtress(m, tf, tw*0.46, 0.15, th*0.55, 0.07, 0.06, wall.Scale(0.95), wall)
		}
		m.ExtrudeZ(W.At(tx, ty, 0), secOctC(tw*1.1, tw*1.1, 0.06), th, th+0.05, 0.012, gold.Scale(0.75), gold)
		for _, a := range []float64{-1, 1} {
			for _, b := range []float64{-1, 1} {
				m.SetMat(MatMarble)
				hwiSpire(m, v3(tx+a*tw*0.45, ty+b*tw*0.45, th+0.05), 0.04, 0.24, 6, wall)
			}
		}
		m.SetMat(MatTile)
		m.LatheAxis(v3(tx, ty, th+0.05), v3(0, 0, 1), spH, [][2]float64{{0, tw * 0.38}, {0.06, tw * 0.4}, {0.1, tw * 0.33}, {1, 0}}, 8, roof, true)
		m.SetMat(MatMetal)
		hwiFleurTop(m, v3(tx, ty, th+0.05+spH), 0.06, gold)
	}
	m.SetMat(MatMarble)
	cxp := v3(ncx-L*0.1, ncy, H+0.35)
	m.ExtrudeZ(W.At(cxp.X, cxp.Y, 0), secOctC(0.26, 0.26, 0.07), cxp.Z, cxp.Z+0.35+0.1*age, 0.012, wall, wall)
	m.SetMat(MatTile)
	m.LatheAxis(v3(cxp.X, cxp.Y, cxp.Z+0.35+0.1*age), v3(0, 0, 1), 0.5+0.25*age, [][2]float64{{0, 0.15}, {0.08, 0.16}, {1, 0}}, 8, roof, true)
	m.SetMat(MatMetal)
	hwiFleurTop(m, v3(cxp.X, cxp.Y, cxp.Z+0.85+0.35*age), 0.05, gold)
	for _, d := range []float64{-1, 1} {
		p := ff.P(d*0.62, 0.35, 0.08)
		m.SetMat(MatMetal)
		m.LatheAxis(p, v3(0, 0, 1), 0.3, [][2]float64{{0, 0.06}, {0.15, 0.03}, {0.8, 0.03}, {0.9, 0.08}, {1, 0.09}}, 10, gold.Scale(0.8), true)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xffa040), p.Add(v3(0, 0, 0.36)), 0.07)
		m.GlowDot(hexc(0xffe090), p.Add(v3(0, 0, 0.33)), 0.04)
		hwiBanner(m, Frame{ff.P(d*nw*0.3, 0.065, H-0.18), ff.X, ff.Y, ff.Z}, 0.14, 0.5, c.PC, gold)
	}
	if c.Age >= 1 {
		hwiSaintStatue(m, v3(s*0.92, ncy, 0.08), 0.75, marble, gold)
	}
}

func hwiFleurTop(m *Mesh, p V3, s float64, col RGB) {
	m.Tube(p.Sub(v3(0, 0, s*0.5)), p.Add(v3(0, 0, s*0.6)), s*0.12, 5, col)
	hwiFleur(m, Frame{p.Add(v3(0, 0, s*0.8)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, s, s*0.15, col)
}

func hwiSaintStatue(m *Mesh, p V3, h float64, stone, gold RGB) {
	old := m.SetMat(MatMarble)
	m.BevelBox(Frame{p.Add(v3(0, 0, h*0.12)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, h*0.14, h*0.14, h*0.12, h*0.02, stone.Scale(0.85), stone)
	b := p.Add(v3(0, 0, h*0.24))
	m.LatheAxis(b, v3(0, 0, 1), h*0.42, [][2]float64{{0, h * 0.1}, {0.5, h * 0.07}, {0.8, h * 0.06}, {1, h * 0.045}}, 10, stone, true)
	m.Sphere(b.X+h*0.01, b.Y, b.Z+h*0.5, h*0.045, 8, stone)
	for _, d := range []float64{-1, 1} {
		w := [][2]float64{{0, h * 0.0}, {h * 0.12, h * 0.25}, {h * 0.32, h * 0.38}, {h * 0.28, h * 0.16}, {h * 0.2, -h * 0.05}, {h * 0.06, -h * 0.12}}
		var pts [][2]float64
		for _, q := range w {
			pts = append(pts, [2]float64{d * q[0], q[1]})
		}
		m.Extrude(Frame{b.Add(v3(-h*0.06, 0, h*0.32)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, pts, -h*0.012, h*0.012, h*0.005, stone, stone)
	}
	m.Tube(b.Add(v3(h*0.04, -h*0.06, h*0.36)), b.Add(v3(h*0.06, -h*0.08, h*0.62)), h*0.015, 5, stone)
	m.SetMat(MatMetal)
	m.Tube(b.Add(v3(h*0.06, -h*0.08, h*0.6)), b.Add(v3(h*0.07, -h*0.09, h*0.85)), h*0.012, 5, gold)
	m.LatheAxis(b.Add(v3(0.0, 0, h*0.56)), v3(0, 0, 1), h*0.008, [][2]float64{{0, h * 0.07}, {1, h * 0.07}}, 12, gold, false)
	m.SetMat(old)
}

func hwiConvent(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	age := float64(c.Age)
	W := WorldFrame()
	marble := hwiMarble
	wall := marble.Scale(0.95)
	roof := hwiRoofDk
	gold := hwiSoBGold
	dk := marble.Scale(0.5)
	m.SetMat(MatCut)
	m.ExtrudeZ(W.At(s/2, s/2, 0), secOctC(s*0.96, s*0.96, s*0.06), 0, 0.08, 0.03, hexc(0x8a8680), hexc(0x9a968e))
	hx0, hx1 := s*0.12, s*0.76
	hy0, hy1 := s*0.24, s*0.62
	hw := hy1 - hy0
	hcx, hcy := (hx0+hx1)/2, (hy0+hy1)/2
	L := hx1 - hx0
	H := 0.95 + 0.05*age
	m.SetMat(MatMarble)
	m.ExtrudeZ(W.At(hcx, hcy, 0), secOctC(L, hw, 0.03), 0.08, H, 0.02, wall, wall)
	m.SetMat(MatTile)
	hwiGable(m, W.At(hcx, hcy, H), L, hw, 0.45, 0.05, roof)
	ay := hy1 + 0.22
	m.SetMat(MatFlat)
	m.Face(dk.Scale(0.6), v3(hx0, hy1+0.001, 0.08), v3(hx1, hy1+0.001, 0.08), v3(hx1, hy1+0.001, 0.48), v3(hx0, hy1+0.001, 0.48))
	m.SetMat(MatMarble)
	n := 6
	for i := 0; i <= n; i++ {
		x := hx0 + L*float64(i)/float64(n)
		m.BevelBox(W.At(x, ay, 0.28), 0.03, 0.03, 0.2, 0.008, wall, wall)
	}
	af := hwiWallFrame(v3(hcx, ay+0.03, 0), v3(-1, 0, 0), v3(0, 1, 0))
	var band [][2]float64
	band = append(band, [2]float64{-L/2 - 0.03, 0.48}, [2]float64{L/2 + 0.03, 0.48}, [2]float64{L/2 + 0.03, 0.6}, [2]float64{-L/2 - 0.03, 0.6})
	m.Extrude(Frame{af.O, af.X, af.Y.Mul(-1), af.Z}, band, 0, 0.06, 0.01, wall, wall)
	for i := 0; i < n; i++ {
		x := -L/2 + L*(float64(i)+0.5)/float64(n)
		in := hwiArch(L/float64(n)-0.06, 0.38, 4)
		pts := make([]V3, len(in))
		for k, q := range in {
			pts[k] = af.P(x+q[0], 0.0015, 0.08+q[1])
		}
		_ = pts
		m.SetMat(MatCut)
		m.Extrude(Frame{af.P(x, -0.03, 0.08), af.X, af.Y, af.Z}, [][2]float64{{-(L/float64(n))/2 + 0.03, 0.3}, {(L/float64(n))/2 - 0.03, 0.3}, {(L/float64(n))/2 - 0.03, 0.4}, {0, 0.4}, {0, 0.37}}, 0, 0.004, 0, wall.Scale(0.92), wall)
		m.SetMat(MatMarble)
	}
	m.SetMat(MatTile)
	m.Extrude(Frame{v3(hcx, (hy1+ay)/2, 0.6), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-(ay - hy1) / 2, 0.2}, {(ay-hy1)/2 + 0.05, -0.02}, {-(ay-hy1)/2 - 0.02, -0.02}}, -L/2-0.03, L/2+0.03, 0.008, roof, roof.Scale(0.85))
	fr := hwiWallFrame(v3(hcx, hy1, 0), v3(-1, 0, 0), v3(0, 1, 0))
	glass := []RGB{hexc(0xff6040), hexc(0xffc050), hexc(0x6090ff)}
	m.SetMat(MatMarble)
	for i := 0; i < 5; i++ {
		x := -L/2 + L*(float64(i)+0.5)/5
		hwiWindow(m, fr, x, 0.66, 0.08, 0.2, marble, glass[i%3], false)
	}
	ff := hwiWallFrame(v3(hx1, hcy, 0), v3(0, 1, 0), v3(1, 0, 0))
	m.Extrude(Frame{v3(hx1, hcy, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-hw/2 - 0.03, H}, {hw/2 + 0.03, H}, {0, H + 0.48}}, 0, 0.05, 0.01, wall, wall)
	gf := Frame{ff.P(0, 0, 0.08), ff.X, ff.Y, ff.Z}
	m.Extrude(gf, hwiArch(0.36, 0.56, 5), 0, 0.06, 0.015, marble.Scale(0.92), marble)
	m.SetMat(MatPaint)
	m.Extrude(gf, hwiArch(0.25, 0.45, 5), 0.06, 0.075, 0.006, hwiSoBRed.Scale(0.8), hwiSoBRed)
	hwiFleur(m, Frame{ff.P(0, 0.05, H+0.12), ff.X, ff.Y, ff.Z}, 0.12, 0.015, gold)
	m.SetMat(MatMarble)
	hwiWindow(m, ff, -hw*0.3, 0.6, 0.08, 0.24, marble, glass[0], false)
	hwiWindow(m, ff, hw*0.3, 0.6, 0.08, 0.24, marble, glass[1], false)
	for _, y := range []float64{-hw * 0.3, hw * 0.3} {
		hwiBanner(m, Frame{ff.P(y, 0.03, 0.5), ff.X, ff.Y, ff.Z}, 0.12, 0.34, c.PC, gold)
	}
	tx, ty := hx1-0.05, hy0-0.12
	tw := 0.36
	th := 1.45 + 0.22*age
	m.SetMat(MatMarble)
	m.ExtrudeZ(W.At(tx, ty, 0), secOctC(tw, tw, 0.04), 0.08, th, 0.015, wall, wall.Scale(1.04))
	tf := hwiWallFrame(v3(tx+tw/2, ty, 0), v3(0, 1, 0), v3(1, 0, 0))
	hwiWindow(m, tf, 0, 0.45, 0.07, 0.22, marble, glass[2], false)
	m.SetMat(MatFlat)
	m.Face(dk.Scale(0.5), tf.P(-0.1, 0.002, th-0.4), tf.P(0.1, 0.002, th-0.4), tf.P(0.1, 0.002, th-0.12), tf.P(0, 0.002, th-0.05), tf.P(-0.1, 0.002, th-0.12))
	m.SetMat(MatMetal)
	m.LatheAxis(v3(tx+tw/2-0.03, ty, th-0.33), v3(0, 0, 1), 0.16, [][2]float64{{0, 0.08}, {0.2, 0.07}, {0.7, 0.045}, {1, 0.02}}, 12, gold.Scale(0.85), true)
	m.SetMat(MatMarble)
	m.ExtrudeZ(W.At(tx, ty, 0), secOctC(tw*1.12, tw*1.12, 0.05), th, th+0.05, 0.01, gold.Scale(0.75), gold)
	m.SetMat(MatTile)
	m.LatheAxis(v3(tx, ty, th+0.05), v3(0, 0, 1), 0.5+0.15*age, [][2]float64{{0, tw * 0.6}, {0.08, tw * 0.62}, {0.12, tw * 0.52}, {1, 0}}, 4, roof, true)
	m.SetMat(MatMetal)
	hwiFleurTop(m, v3(tx, ty, th+0.6+0.15*age), 0.05, gold)
	for _, d := range []float64{-1, 1} {
		p := ff.P(d*0.36, 0.3, 0.08)
		m.LatheAxis(p, v3(0, 0, 1), 0.24, [][2]float64{{0, 0.05}, {0.15, 0.025}, {0.8, 0.025}, {0.9, 0.065}, {1, 0.07}}, 10, gold.Scale(0.8), true)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xffa040), p.Add(v3(0, 0, 0.29)), 0.055)
		m.SetMat(MatMetal)
	}
	if c.Age >= 2 {
		hwiSaintStatue(m, v3(s*0.9, s*0.86, 0.08), 0.55, marble, gold)
	}
}
