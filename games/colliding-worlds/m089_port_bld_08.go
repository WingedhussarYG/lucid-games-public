package main

import (
	"math"
)

func fwwBldIcon(b *fwwB, k BKind) bool {
	switch k {
	case BTownCenter:
		b.ground(b.s * 0.48)
		[...]func(){b.gsHQ, b.skHQ, b.lzHQ, b.ogHQ}[b.fac]()
	case BCastle:
		b.ground(b.s * 0.49)
		[...]func(){b.gsFort, b.skFort, b.lzFort, b.ogFort}[b.fac]()
	case BWonder:
		b.ground(b.s * 0.49)
		[...]func(){b.gsWonder, b.skWonder, b.lzWonder, b.ogWonder}[b.fac]()
	case BTower, BDefInf, BDefVeh, BDefAir:
		b.ground(b.s * 0.46)
		b.defTower(k)
	default:
		return false
	}
	return true
}

func (b *fwwB) bolt(p V3, a, el, r float64) {
	b.m.SetMat(MatBark)
	b.ngon(p.X, p.Y, p.Z, r*0.4, r*0.25, r*0.2, 6, 0, b.woodD)
	f := WorldFrame().At(p.X, p.Y, p.Z+r*0.45).Yaw(a).Pitch(el)
	b.m.SetMat(MatPlank)
	b.bxF(f.At(r*0.2, 0, 0), r*0.75, r*0.08, r*0.06, b.wood)
	b.m.SetMat(MatBark)
	for _, s := range []float64{-1, 1} {
		fwwTube(b.m, []V3{f.P(r*0.6, 0, 0), f.P(r*0.55, s*r*0.4, 0.02), f.P(r*0.3, s*r*0.75, 0)}, f.Z, r*0.08, r*0.08, r*0.05, r*0.05, b.woodD)
		b.m.SetMat(MatFlat)
		b.m.Tube(f.P(r*0.3, s*r*0.75, 0), f.P(-r*0.3, 0, r*0.05), 0.004, 3, b.bone)
		b.m.SetMat(MatBark)
	}
	b.m.SetMat(MatMetal)
	fwwSpear(b.m, f.At(-r*0.2, 0, r*0.09), r*1.1, b.wood, b.iron)
}

func (b *fwwB) cannon(p V3, a, el, l, r float64, col RGB) {
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(a)
	b.m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		b.m.Extrude(Frame{f.O.Add(f.Y.Mul(s * r * 1.3)), f.X, f.Y, f.Z}, [][2]float64{{-l * 0.35, 0}, {l * 0.25, 0}, {l * 0.1, r * 2.2}, {-l * 0.2, r * 1.8}}, -r*0.25, r*0.25, 0.006, b.woodD, b.wood)
		b.m.Wheel(f, f.P(0, s*r*1.75, r*0.95), r*0.95, r*0.4, 8, b.woodD, b.iron)
	}
	g := f.At(0, 0, r*2).Pitch(el)
	b.m.SetMat(MatMetal)
	b.m.LatheAxis(g.P(-l*0.35, 0, 0), g.X, l, [][2]float64{{0, r * 0.9}, {0.08, r * 1.05}, {0.3, r * 0.95}, {0.85, r * 0.75}, {0.9, r * 0.95}, {1, r * 0.9}}, 8, col, true)
	b.m.SetMat(MatFlat)
	b.m.GlowDot(fwwBlk, g.P(l*0.655, 0, 0), r*0.6)
}

func (b *fwwB) ratling(p V3, a, r float64) {
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(a)
	b.m.SetMat(MatMetal)
	b.ngon(p.X, p.Y, p.Z, r*0.5, r*0.25, r*0.2, 6, 0, b.iron)
	g := f.At(0, 0, r*0.6)
	b.m.SetMat(MatPlank)
	b.bxF(g.At(-r*0.3, 0, 0), r*0.35, r*0.25, r*0.2, b.wood)
	b.m.SetMat(MatMetal)
	for i := 0; i < 6; i++ {
		an := float64(i) / 6 * 2 * math.Pi
		q := g.P(0, math.Cos(an)*r*0.12, math.Sin(an)*r*0.12)
		b.m.Tube(q, q.Add(g.X.Mul(r*1.1)), r*0.04, 5, fwwBrass.Scale(0.9))
	}
	b.m.LatheAxis(g.P(r*0.1, 0, 0), g.X, r*0.08, [][2]float64{{0, r * 0.2}, {1, r * 0.2}}, 8, b.iron, true)
	b.m.LatheAxis(g.P(r*0.8, 0, 0), g.X, r*0.06, [][2]float64{{0, r * 0.19}, {1, r * 0.19}}, 8, b.iron, true)
	b.m.SetMat(MatFlat)
	b.m.GlowDot(fwwWarp, g.P(-r*0.35, 0, r*0.26), r*0.12)
}

func (b *fwwB) coilSpire(p V3, h float64, g RGB, col RGB) {
	b.m.SetMat(MatMetal)
	b.stack(p.X, p.Y, p.Z, 6, 0, col, [2]float64{0, 0.08}, [2]float64{h * 0.85, 0.035}, [2]float64{h, 0.01})
	for i := 0; i < 3; i++ {
		z := p.Z + h*(0.3+0.2*float64(i))
		b.m.Torus(v3(p.X, p.Y, z), v3(0, 0, 1), 0.12-0.025*float64(i), 0.015, 10, 4, fwwBrass)
	}
	b.m.SetMat(MatCrystal)
	b.m.LatheAxis(v3(p.X, p.Y, p.Z+h*0.85), v3(0, 0, 1), 0.2, [][2]float64{{0, 0.02}, {0.4, 0.06}, {1, 0}}, 5, g, true)
	b.m.SetMat(MatFlat)
	b.m.GlowDot(g, v3(p.X, p.Y, p.Z+h*0.92), 0.08)
}

func (b *fwwB) defTower(k BKind) {
	s := b.s
	A := float64(b.age)
	r := 0.22
	h := 1.5 + 0.12*A
	if s >= 2 {
		r, h = 0.34, 1.25+0.1*A
	}
	if k == BDefAir {
		h += 0.3
	}
	top := b.towerBody(0, 0, r, h)
	b.tower2(r, h, top)
	switch k {
	case BTower:
		switch b.fac {
		case fwwFSk:
			b.tinRoof(top.X, top.Y, top.Z+0.25, r*0.9, 0.45, 0.2)
			b.m.SetMat(MatBark)
			for _, sx := range []float64{-1, 1} {
				for _, sy := range []float64{-1, 1} {
					b.pole(top.Add(v3(sx*r*0.8, sy*r*0.8, 0)), top.Add(v3(sx*r*0.85, sy*r*0.85, 0.28)), 0.015, b.woodD)
				}
			}
			b.warpLamp(top.Add(v3(r*0.8, 0, 0)), 0.2)
		case fwwFLz:
			b.shrine(top.X, top.Y, top.Z, r*0.75, 0.35)
		case fwwFOg:
			b.m.SetMat(MatFur)
			b.stack(top.X, top.Y, top.Z+0.28, 8, 0, b.roof, [2]float64{0, r * 1.25}, [2]float64{0.22, r * 0.3})
			b.m.SetMat(MatBark)
			for _, sx := range []float64{-1, 1} {
				b.pole(top.Add(v3(sx*r*0.8, 0, 0)), top.Add(v3(sx*r*0.85, 0, 0.3)), 0.02, b.woodD)
				b.pole(top.Add(v3(0, sx*r*0.8, 0)), top.Add(v3(0, sx*r*0.85, 0.3)), 0.02, b.woodD)
			}
		default:
			b.m.SetMat(MatBark)
			for _, sx := range []float64{-1, 1} {
				for _, sy := range []float64{-1, 1} {
					b.pole(top.Add(v3(sx*r*0.85, sy*r*0.85, 0)), top.Add(v3(sx*r*0.85, sy*r*0.85, 0.32)), 0.02, b.woodD)
				}
			}
			b.m.SetMat(MatThatch)
			b.stack(top.X, top.Y, top.Z+0.3, 4, math.Pi/4, b.roof, [2]float64{0, r * 1.5}, [2]float64{0.38, r * 0.1})
			b.spikeRing(top.X, top.Y, top.Z+0.33, r*1.0, 4, 0.14, b.bone)
		}
		b.flagTop(top.Add(v3(0, 0, 0.55)), 0.3)
	case BDefInf:
		switch b.fac {
		case fwwFSk:
			b.ratling(top, 0, 0.3)
		case fwwFLz:
			b.m.SetMat(MatCut)
			b.bx(top.X, top.Y, top.Z, r*0.6, r*0.6, 0.12, b.stone)
			b.m.SetMat(MatBark)
			for i := 0; i < 5; i++ {
				y := (float64(i) - 2) * 0.05
				b.m.Tube(top.Add(v3(-0.1, y, 0.16)), top.Add(v3(0.25, y, 0.22)), 0.018, 5, hexc(0x8a9a52))
			}
			b.m.SetMat(MatFlat)
			b.m.GlowDot(b.glow, top.Add(v3(0, 0, 0.3)), 0.05)
		case fwwFOg:
			b.cannon(top, 0, 0.15, 0.4, 0.06, b.iron)
		default:
			b.bolt(top, 0, 0.1, 0.32)
		}
		b.banner(top.Add(v3(-r*0.8, r*0.8, 0)), 0.5, 0.15, b.icon())
	case BDefVeh:
		switch b.fac {
		case fwwFSk:
			b.cannon(top, 0, 0.1, 0.55, 0.08, fwwBrass)
			b.m.SetMat(MatMetal)
			for i := 0; i < 3; i++ {
				b.m.Torus(top.Add(v3(0.05+float64(i)*0.09, 0, 0.18)), v3(1, 0, 0.1), 0.1, 0.014, 8, 4, b.iron)
			}
			b.m.SetMat(MatFlat)
			b.m.GlowDot(fwwWarp, top.Add(v3(-0.15, 0, 0.25)), 0.08)
		case fwwFLz:
			b.m.SetMat(MatMetal)
			b.stack(top.X, top.Y, top.Z, 8, 0, b.gold, [2]float64{0, 0.2}, [2]float64{0.1, 0.12}, [2]float64{0.3, 0.06})
			b.m.SetMat(MatCrystal)
			b.m.LatheAxis(top.Add(v3(0, 0, 0.3)), v3(0.7, 0, 0.7).Norm(), 0.1, [][2]float64{{0, 0.2}, {0.5, 0.22}, {1, 0.2}}, 10, b.glow, true)
			b.m.SetMat(MatFlat)
			b.m.GlowDot(b.glow, top.Add(v3(0.06, 0, 0.36)), 0.12)
		case fwwFOg:
			b.cannon(top, 0, 0.12, 0.7, 0.11, b.iron.Scale(0.85))
		default:
			b.catapult(top, 0.9, 0)
		}
	case BDefAir:
		switch b.fac {
		case fwwFSk:
			b.coilSpire(top, 0.9, fwwWarp, b.iron)
		case fwwFLz:
			b.coilSpire(top, 0.7, b.glow, b.gold)
		case fwwFOg:
			b.bolt(top, 0, 0.7, 0.36)
		default:
			b.bolt(top, 0, 0.75, 0.34)
		}
	}
}

func (b *fwwB) gsHQ() {
	s := b.s
	A := float64(b.age)
	b.m.SetMat(MatLog)
	b.bx(-s*0.05, 0, 0.04, s*0.3, s*0.22, 0.12, b.woodD)
	top := b.hall(-s*0.05, 0, s*0.27, s*0.19, 0.75+0.08*A, 0)
	for _, sy := range []float64{-1, 1} {
		fwwHorn(b.m, v3(s*0.22, sy*0.08, 0.9+0.08*A), v3(0.3, sy, 0.8), v3(0, 0, 1), 0.55, 0.06, b.bone)
	}
	b.skull(v3(s*0.25, 0, 0.95+0.08*A), 0.08)
	for _, sy := range []float64{-1, 1} {
		b.tent(-s*0.25, sy*s*0.33, 0.28, 0.75+0.05*A)
	}
	b.totem(v3(s*0.36, s*0.3, 0.04), 1.2+0.1*A)
	b.banner(v3(s*0.36, -s*0.32, 0.04), 1.3+0.1*A, 0.28, 1)
	b.brazier(v3(s*0.35, -s*0.05, 0.04), 0.08)
	b.fence(v3(s*0.44, -s*0.44, 0.04), v3(-s*0.1, -s*0.44, 0.04), 0.4)
	if b.age >= 1 {
		b.flagTop(v3(-s*0.05, 0, top), 0.4)
		b.weaponRack(v3(s*0.1, s*0.38, 0.04), 0.2, 0)
	}
	if b.age >= 2 {
		b.towerBody(-s*0.38, -s*0.38, 0.12, 1.2)
	}
	if b.age >= 3 {
		b.m.SetMat(MatScrap)
		b.bxR(-s*0.05, s*0.16, 0.9+0.08*A+0.25, s*0.12, 0.012, 0.12, 0.6, b.iron)
	}
}

func (b *fwwB) tent(x, y, r, h float64) {
	b.m.SetMat(MatCloth)
	b.stack(x, y, 0.04, 7, 0.2, b.hide, [2]float64{0, r}, [2]float64{h * 0.4, r * 0.72}, [2]float64{h, r * 0.06})
	b.m.SetMat(MatBark)
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + 0.5
		b.pole(v3(x+math.Cos(a)*r*0.2, y+math.Sin(a)*r*0.2, h*0.75), v3(x-math.Cos(a)*r*0.25, y-math.Sin(a)*r*0.25, h*1.15), 0.015, b.woodD)
	}
	b.m.SetMat(MatFlat)
	b.m.Face(fwwBlk, v3(x+r*0.98, y-r*0.2, 0.05), v3(x+r*0.98, y+r*0.2, 0.05), v3(x+r*0.7, y, h*0.42))
	b.m.SetMat(MatPaint)
	b.m.Face(b.red, v3(x+r*0.5, y-r*0.6, h*0.38), v3(x+r*0.62, y-r*0.35, h*0.5), v3(x+r*0.58, y-r*0.5, h*0.22))
}

func (b *fwwB) gsFort() {
	s := b.s
	A := float64(b.age)
	R := s * 0.42
	b.m.SetMat(MatStone)
	b.bx(0, 0, 0.04, R, R, 0.1, b.stone.Scale(0.9))
	corners := []V3{v3(-R, -R, 0.14), v3(R, -R, 0.14), v3(R, R, 0.14), v3(-R, R, 0.14)}
	for i := 0; i < 4; i++ {
		a, c := corners[i], corners[(i+1)%4]
		if i == 1 {
			b.palisade(a, v3(R, -R*0.3, 0.14), 0.8, 0.065)
			b.palisade(v3(R, R*0.3, 0.14), c, 0.8, 0.065)
			continue
		}
		b.palisade(a, c, 0.8+0.05*A, 0.065)
	}
	for _, p := range corners {
		b.towerBody(p.X*0.95, p.Y*0.95, 0.12, 1.3+0.1*A)
		b.flagTop(v3(p.X*0.95, p.Y*0.95, 1.4+0.1*A), 0.3)
	}
	b.m.SetMat(MatStone)
	b.bx(-s*0.08, 0, 0.14, s*0.22, s*0.2, 0.35, b.stone)
	b.hall(-s*0.08, 0, s*0.2, s*0.17, 0.55+0.06*A, 0)
	for _, sy := range []float64{-1, 1} {
		fwwHorn(b.m, v3(R+0.02, sy*R*0.3, 0.14), v3(0, -sy*0.5, 1), v3(0, -sy, 0), 1.0, 0.07, b.bone)
	}
	b.m.SetMat(MatPlank)
	b.bxR(R*1.02, -R*0.18, 0.14, 0.04, R*0.14, 0.33, 0.6, b.wood)
	b.bxR(R*1.02, R*0.18, 0.14, 0.04, R*0.14, 0.33, -0.6, b.wood)
	b.banner(v3(R*0.6, R*0.45, 0.14), 1.4, 0.3, 1)
	b.totem(v3(R*0.6, -R*0.5, 0.14), 1.0)
	if b.age >= 2 {
		b.spikeRing(0, 0, 0.5, R*1.03, 16, 0.25, b.woodD.Scale(1.2))
	}
}

func (b *fwwB) gsWonder() {
	s := b.s
	b.m.SetMat(MatRock)
	b.stack(0, 0, 0.04, 8, math.Pi/8, b.stone.Scale(0.85), [2]float64{0, s * 0.46}, [2]float64{0.25, s * 0.44}, [2]float64{0.3, s * 0.38}, [2]float64{0.55, s * 0.36})
	for i, sy := range []float64{-1, 1} {
		b.orcIdol(v3(-s*0.05, sy*s*0.17, 0.55), 3.6, i == 1)
	}
	for i := 0; i < 6; i++ {
		a := float64(i)/6*2*math.Pi + 0.5
		p := v3(math.Cos(a)*s*0.42, math.Sin(a)*s*0.42, 0.04)
		if i%2 == 0 {
			b.totem(p, 1.4)
		} else {
			b.brazier(p, 0.12)
		}
	}
	b.m.SetMat(MatRock)
	for i := 0; i < 3; i++ {
		b.bx(s*0.4+float64(2-i)*0.12, 0, 0.04, 0.12, 0.6, 0.18*float64(i+1), b.stone.Scale(0.95))
	}
	b.banner(v3(s*0.3, s*0.36, 0.55), 2.0, 0.4, 1)
	b.banner(v3(s*0.3, -s*0.36, 0.55), 2.0, 0.4, 1)
}

func (b *fwwB) orcIdol(p V3, h float64, mork bool) {
	st := b.stone.Scale(1.05)
	k := h / 3.6
	b.m.SetMat(MatRock)
	for _, sy := range []float64{-1, 1} {
		b.m.BevelBox(WorldFrame().At(p.X, p.Y+sy*0.28*k, p.Z+0.4*k), 0.2*k, 0.16*k, 0.4*k, 0.05*k, st.Scale(0.92), st)
	}
	b.m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z+0.95*k), 0.32*k, 0.42*k, 0.2*k, 0.08*k, st.Scale(0.95), st)
	b.m.BevelBox(WorldFrame().At(p.X+0.06*k, p.Y, p.Z+1.5*k).Pitch(-0.15), 0.42*k, 0.62*k, 0.38*k, 0.12*k, st, st.Scale(1.05))
	for _, sy := range []float64{-1, 1} {
		sh := v3(p.X+0.05*k, p.Y+sy*0.72*k, p.Z+1.75*k)
		b.m.BevelBox(WorldFrame().At(sh.X, sh.Y, sh.Z), 0.24*k, 0.22*k, 0.2*k, 0.07*k, st.Scale(0.9), st)
		el := sh.Add(v3(0.1*k, sy*0.12*k, -0.55*k))
		hand := el.Add(v3(0.35*k, 0, -0.25*k))
		b.m.HDLimb(sh, el, v3(0, 0, 1), 0.17*k, 0.17*k, 0.15*k, 0.15*k, 0.13*k, 0.13*k, 0.04*k, st)
		b.m.HDLimb(el, hand, v3(0, 0, 1), 0.14*k, 0.14*k, 0.15*k, 0.15*k, 0.15*k, 0.15*k, 0.04*k, st.Scale(0.95))
		if sy > 0 == mork {
			W := FrameAlong(hand, hand.Add(v3(0.5, 0, 1)), v3(1, 0, 0))
			fwwClub(b.m, W, 1.1*k, 0.1*k, b.stoneD, false, true)
		}
	}
	H := WorldFrame().At(p.X+0.3*k, p.Y, p.Z+2.1*k)
	b.m.SetMat(MatRock)
	b.m.BevelBox(H, 0.3*k, 0.32*k, 0.26*k, 0.08*k, st, st.Scale(1.05))
	b.m.BevelBox(H.At(0.16*k, 0, -0.22*k), 0.24*k, 0.36*k, 0.12*k, 0.05*k, st.Scale(0.9), st)
	b.m.BevelBox(H.At(0.22*k, 0, 0.1*k), 0.1*k, 0.34*k, 0.06*k, 0.03*k, st.Scale(0.8), st)
	for _, sy := range []float64{-1, 1} {
		xpcSpike(b.m, H.P(0.36*k, sy*0.22*k, -0.28*k), H.P(0.42*k, sy*0.26*k, 0.02*k), 0.06*k, b.bone)
		b.m.Face(st.Scale(0.85), H.P(-0.05*k, sy*0.3*k, 0.1*k), H.P(0.1*k, sy*0.31*k, -0.05*k), H.P(-0.2*k, sy*0.62*k, 0.3*k))
		b.m.SetMat(MatFlat)
		b.m.GlowDot(b.glow, H.P(0.31*k, sy*0.14*k, 0.02*k), 0.05*k)
		b.m.SetMat(MatRock)
	}
	if mork {
		b.m.SetMat(MatMetal)
		b.m.Extrude(Frame{H.O.Add(v3(0, 0, 0.3*k)), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.25 * k, 0}, {0, 0.2 * k}, {0.25 * k, 0}, {0, 0.08 * k}}, -0.03*k, 0.03*k, 0.01*k, b.gold, b.gold)
	} else {
		fwwHorn(b.m, H.P(-0.05*k, -0.25*k, 0.2*k), v3(0, -1, 0.8), v3(0, 0, 1), 0.6*k, 0.08*k, b.bone)
		fwwHorn(b.m, H.P(-0.05*k, 0.25*k, 0.2*k), v3(0, 1, 0.8), v3(0, 0, 1), 0.6*k, 0.08*k, b.bone)
	}
	b.m.SetMat(MatFlat)
	b.m.Face(b.red, v3(p.X+0.49*k, p.Y-0.2*k, p.Z+1.7*k), v3(p.X+0.49*k, p.Y+0.2*k, p.Z+1.7*k), v3(p.X+0.52*k, p.Y, p.Z+1.3*k))
}

func (b *fwwB) skHQ() {
	s := b.s
	A := float64(b.age)
	b.m.SetMat(MatRock)
	b.stack(0, 0, 0.03, 9, 0.3, b.stoneD, [2]float64{0, s * 0.44}, [2]float64{0.18, s * 0.4}, [2]float64{0.26, s * 0.32})
	b.hall(s*0.12, -s*0.3, s*0.12, s*0.1, 0.45, 0.3)
	b.m.SetMat(MatStone)
	f := WorldFrame().At(s*0.36, 0, 0.03)
	for _, sy := range []float64{-1, 1} {
		b.bxF(f.At(0, sy*0.2, 0.25), 0.08, 0.06, 0.25, b.stone)
	}
	b.bxF(f.At(0, 0, 0.53), 0.09, 0.3, 0.06, b.stone.Scale(1.05))
	b.m.SetMat(MatFlat)
	b.m.Face(fwwBlk, f.P(0.05, -0.15, 0), f.P(0.05, 0.15, 0), f.P(0.05, 0.15, 0.47), f.P(0.05, -0.15, 0.47))
	b.m.SetMat(MatMetal)
	for i := -2; i <= 2; i++ {
		b.pole(f.P(0.07, float64(i)*0.06, 0.12), f.P(0.07, float64(i)*0.06, 0.47), 0.008, b.iron)
	}
	b.ratSign(f.At(0.1, 0, 0.7), 0.1)
	type tw struct {
		x, y, w float64
		n       int
	}
	for i, t := range []tw{{-s * 0.08, 0, 0.36, 5 + b.age}, {-s * 0.22, s * 0.26, 0.22, 4}, {-s * 0.18, -s * 0.26, 0.24, 4 + b.age/2}} {
		cx, cy, z := b.lean(t.x, t.y, 0.26, t.w, t.n, 0.36, float64(i)*1.9)
		b.tinRoof(cx, cy, z, t.w*0.9, 0.42, float64(i)*0.3)
		if i == 0 {
			b.bell(v3(cx+t.w*1.05, cy, z-0.05), 0.08)
			b.m.SetMat(MatBark)
			b.pole(v3(cx+t.w*0.7, cy, z-0.02), v3(cx+t.w*1.3, cy, z), 0.02, b.woodD)
			b.flagTop(v3(cx, cy, z+0.4), 0.35)
		}
	}
	b.pipe([]V3{v3(-s*0.2, s*0.24, 0.9), v3(-s*0.15, s*0.1, 1.1), v3(-s*0.1, 0, 1.0)}, 0.03, b.iron)
	b.m.SetMat(MatPlank)
	b.m.BevelBox(FrameAlong(v3(-s*0.15, -s*0.24, 1.0), v3(-s*0.1, 0, 1.25), v3(0, 0, 1)).At(0.4, 0, 0), 0.42, 0.06, 0.015, 0.008, b.wood, b.wood)
	b.warpLamp(v3(s*0.3, s*0.3, 0.2), 0.6+0.05*A)
	b.warpLamp(v3(s*0.3, -s*0.3, 0.2), 0.6+0.05*A)
	if b.age >= 2 {
		b.hall(s*0.15, s*0.32, s*0.1, s*0.08, 0.35, 0.2)
		b.cage(v3(s*0.2, -s*0.33, 0.2), 0.1, 0.25)
	}
	b.banner(v3(s*0.05, s*0.38, 0.03), 1.2+0.1*A, 0.25, 3)
}

func (b *fwwB) skFort() {
	s := b.s
	A := float64(b.age)
	R := s * 0.42
	b.m.SetMat(MatStone)
	for i := 0; i < 4; i++ {
		a := float64(i) * math.Pi / 2
		ca, sa := math.Cos(a), math.Sin(a)
		if i == 0 {
			for _, sy := range []float64{-1, 1} {
				b.m.SetMat(MatStone)
				b.bxR(R*ca, sy*R*0.65, 0.04, 0.12, R*0.35, 0.55+0.04*A, 0.03*sy, b.stone)
			}
			continue
		}
		b.m.SetMat(MatStone)
		b.bxR(R*ca, R*sa, 0.04, 0.12+0.88*R*math.Abs(sa), 0.12+0.88*R*math.Abs(ca), 0.55+0.04*A, 0.02*float64(i), b.stone.Scale(0.95+0.04*float64(i%2)))
		b.m.SetMat(MatPlank)
		b.bxR(R*ca*0.98, R*sa*0.98, 0.59+0.04*A, 0.1+0.8*R*math.Abs(sa), 0.1+0.8*R*math.Abs(ca), 0.12, -0.03*float64(i), b.wood)
	}
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		cx, cy, z := b.lean(math.Cos(a)*R*1.35, math.Sin(a)*R*1.35, 0.04, 0.16, 3+b.age/2, 0.36, float64(i))
		b.tinRoof(cx, cy, z, 0.15, 0.35, float64(i))
	}
	cx, cy, z := b.lean(-s*0.08, 0, 0.04, 0.3, 5+b.age, 0.38, 4.2)
	b.tinRoof(cx, cy, z, 0.28, 0.6, 0.3)
	b.flagTop(v3(cx, cy, z+0.6), 0.4)
	b.bell(v3(cx+0.33, cy, z-0.05), 0.09)
	b.m.SetMat(MatMetal)
	for i := -3; i <= 3; i++ {
		b.pole(v3(R, float64(i)*0.07, 0.04), v3(R, float64(i)*0.07, 0.5), 0.012, b.iron)
	}
	b.pole(v3(R, -0.25, 0.48), v3(R, 0.25, 0.48), 0.015, b.iron)
	b.ratSign(WorldFrame().At(R+0.04, 0, 0.62), 0.1)
	b.warpLamp(v3(R*0.6, R*0.5, 0.04), 0.7)
	b.warpLamp(v3(R*0.6, -R*0.5, 0.04), 0.7)
	b.banner(v3(-R*0.5, R*0.6, 0.04), 1.5, 0.3, 3)
}

func (b *fwwB) skWonder() {
	s := b.s
	b.m.SetMat(MatStone)
	b.stack(0, 0, 0.04, 8, math.Pi/8, b.stoneD, [2]float64{0, s * 0.36}, [2]float64{0.4, s * 0.33}, [2]float64{0.45, s * 0.26}, [2]float64{0.9, s * 0.24})
	z := 0.9
	w := s * 0.17
	for i := 0; i < 5; i++ {
		a := 0.15 * float64(i)
		b.m.SetMat(ternMat(i%2 == 0, MatStone, MatPlank))
		col := ternRGB(i%2 == 0, b.stone, b.wood)
		b.m.BevelBox(WorldFrame().At(0.04*math.Sin(float64(i)), 0, z+0.35).Yaw(a), w, w, 0.35, 0.03, col, col.Scale(1.1))
		b.m.SetMat(MatFlat)
		for _, sy := range []float64{-1, 1} {
			p := WorldFrame().Yaw(a).P(w+0.01, sy*w*0.4, 0)
			b.m.Face(fwwWarp.Scale(0.6), v3(p.X, p.Y-0.06, z+0.3), v3(p.X, p.Y+0.06, z+0.3), v3(p.X, p.Y+0.06, z+0.5), v3(p.X, p.Y-0.06, z+0.5))
		}
		b.m.SetMat(MatBark)
		b.pole(v3(-w*1.3, -w*0.3, z+0.7), v3(w*1.3, w*0.4, z+0.7), 0.03, b.woodD)
		z += 0.7
		w *= 0.93
	}
	b.m.SetMat(MatBark)
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			b.pole(v3(sx*w, sy*w, z), v3(sx*w*0.9, sy*w*0.9, z+0.9), 0.05, b.woodD)
		}
	}
	b.tinRoof(0, 0, z+0.9, w*1.05, 1.1, 0.4)
	b.bell(v3(0, 0, z+0.85), 0.32)
	b.m.SetMat(MatFlat)
	b.m.GlowDot(fwwWarp, v3(0, 0, z+0.3), 0.15)
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		cx, cy, zz := b.lean(math.Cos(a)*s*0.36, math.Sin(a)*s*0.36, 0.04, 0.22, 5, 0.4, float64(i)*2)
		b.tinRoof(cx, cy, zz, 0.2, 0.55, float64(i))
		b.warpLamp(v3(cx+0.22, cy, zz-0.3), 0.3)
	}
	b.pipe([]V3{v3(s*0.25, s*0.25, 1.6), v3(s*0.1, s*0.12, 2.3), v3(0, 0, 2.0)}, 0.05, b.iron)
	b.banner(v3(s*0.38, 0, 0.04), 2.0, 0.4, 3)
}

func (b *fwwB) lzHQ() {
	s := b.s
	A := float64(b.age)
	zt, wt := b.ziggurat(-s*0.05, 0, s*0.4, 1.2+0.12*A, 5, 0.38, true)
	b.shrine(-s*0.05, 0, zt, wt*0.78, 0.55+0.04*A)
	for _, sy := range []float64{-1, 1} {
		b.m.SetMat(MatCut)
		b.bx(s*0.42, sy*s*0.36, 0.04, 0.07, 0.07, 0.7, b.stone)
		b.glyph(v3(s*0.49+0.01, sy*s*0.36, 0.5), v3(1, 0, 0), 0.05)
		b.brazier(v3(s*0.42, sy*s*0.36, 0.74), 0.06)
	}
	if b.age >= 1 {
		b.flagTop(v3(-s*0.05, 0, zt+0.85), 0.4)
	}
	if b.age >= 2 {
		b.hall(-s*0.32, s*0.35, s*0.08, s*0.08, 0.3, 0)
		b.hall(-s*0.32, -s*0.35, s*0.08, s*0.08, 0.3, 0)
	}
}

func (b *fwwB) lzFort() {
	s := b.s
	A := float64(b.age)
	R := s * 0.44
	b.m.SetMat(MatCut)
	b.m.Extrude(Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-R, 0}, {R, 0}, {R * 0.94, 0.45}, {-R * 0.94, 0.45}}, -R, R, 0.02, b.stone.Scale(0.95), b.stone.Scale(1.05))
	b.m.SetMat(ternMat(b.age >= 1, MatMetal, MatCut))
	b.bx(0, 0, 0.36, R*0.96, R*0.96, 0.04, ternRGB(b.age >= 1, b.gold, b.stoneD))
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			x, y := sx*R*0.85, sy*R*0.85
			zt, wt := b.ziggurat(x, y, 0.28, 0.6+0.05*A, 3, 0.5, false)
			_ = zt
			b.m.SetMat(MatCut)
			b.bx(x, y, 0.45+0.6+0.05*A-0.15, wt*0.7, wt*0.7, 0.2, b.stone)
		}
	}
	zt, wt := b.ziggurat(-s*0.05, 0, R*0.6, 0.9+0.1*A, 4, 0.45, true)
	b.shrine(-s*0.05, 0, zt, wt*0.75, 0.45)
	b.m.SetMat(MatFlat)
	b.m.Face(fwwBlk, v3(R+0.005, -0.18, 0.02), v3(R+0.005, 0.18, 0.02), v3(R*0.97+0.005, 0.08, 0.38), v3(R*0.97+0.005, -0.08, 0.38))
	for _, sy := range []float64{-1, 1} {
		b.serpent(v3(R, sy*0.26, 0.45), v3(1, 0, 0), 0.1)
	}
	b.banner(v3(R*0.5, R*0.5, 0.45), 1.3, 0.28, 4)
}

func (b *fwwB) lzWonder() {
	s := b.s
	zt, wt := b.ziggurat(0, 0, s*0.36, 3.4, 7, 0.3, true)
	b.shrine(0, 0, zt, wt*0.8, 0.9)
	b.m.SetMat(MatMetal)
	b.m.Torus(v3(0, 0, zt+1.35), v3(0, 0, 1), 0.35, 0.03, 14, 4, b.gold)
	b.m.SetMat(MatFlat)
	b.m.GlowDot(b.glow, v3(0, 0, zt+1.4), 0.25)
	for i := 0; i < 8; i++ {
		a := float64(i)/8*2*math.Pi + math.Pi/8
		p := v3(math.Cos(a)*s*0.47, math.Sin(a)*s*0.47, 0.04)
		if math.Cos(a) > 0.8 {
			continue
		}
		b.m.SetMat(MatCut)
		b.bx(p.X, p.Y, 0.04, 0.1, 0.1, 1.0, b.stone)
		b.glyph(v3(p.X, p.Y, 0.7), v3(math.Cos(a), math.Sin(a), 0), 0.07)
		b.brazier(v3(p.X, p.Y, 1.04), 0.07)
	}
	for _, sy := range []float64{-1, 1} {
		b.glyph(v3(0, sy*(s*0.36*0.86+0.01), 0.75), v3(0, sy, 0), 0.25)
	}
}

func (b *fwwB) ogHQ() {
	s := b.s
	A := float64(b.age)
	b.yurt(-s*0.08, 0, s*0.27, 0.6+0.06*A, s*0.27)
	b.maw(WorldFrame().At(-s*0.08+s*0.28, 0, 0.75+0.06*A), 0.18)
	for _, sy := range []float64{-1, 1} {
		b.yurt(-s*0.28, sy*s*0.32, s*0.13, 0.4, s*0.12)
		b.tusk(v3(s*0.2, sy*s*0.28, 0.04), v3(-0.5, -sy*0.3, 1), 1.2+0.1*A, 0.09)
	}
	b.cauldron(v3(s*0.32, s*0.05, 0.04), 0.2)
	b.meatRack(v3(s*0.25, -s*0.35, 0.04), 0.18, 0.3)
	b.banner(v3(s*0.4, s*0.36, 0.04), 1.4+0.1*A, 0.3, 2)
	if b.age >= 1 {
		b.flagTop(v3(-s*0.08, 0, 0.6+0.06*A+s*0.27), 0.4)
	}
	if b.age >= 2 {
		for i := 0; i < 5; i++ {
			a := math.Pi*0.7 + float64(i)*0.35
			b.m.SetMat(MatRock)
			b.m.BevelBox(WorldFrame().At(math.Cos(a)*s*0.45, math.Sin(a)*s*0.45, 0.04+0.3).Yaw(a), 0.06, 0.08, 0.3, 0.03, b.bone.Scale(0.9), b.bone)
		}
	}
}

func (b *fwwB) ogFort() {
	s := b.s
	A := float64(b.age)
	b.yurt(-s*0.05, 0, s*0.25, 0.75+0.06*A, s*0.28)
	b.maw(WorldFrame().At(-s*0.05+s*0.26, 0, 0.92+0.06*A), 0.2)
	n := 14
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*2*math.Pi + math.Pi/float64(n)
		if math.Abs(math.Remainder(a, 2*math.Pi)) < 0.3 {
			continue
		}
		p := v3(math.Cos(a)*s*0.43, math.Sin(a)*s*0.43, 0.04)
		b.m.SetMat(MatRock)
		b.m.BevelBox(WorldFrame().At(p.X, p.Y, 0.04+0.35+0.05*A).Yaw(a).Roll(0.08*math.Sin(a*5)), 0.07, 0.1, 0.35+0.05*A, 0.04, b.bone.Scale(0.85), b.bone)
		xpcSpike(b.m, p.Add(v3(0, 0, 0.75+0.1*A)), p.Add(v3(-math.Cos(a)*0.05, -math.Sin(a)*0.05, 0.95+0.1*A)), 0.07, b.bone.Scale(0.95))
	}
	for _, sy := range []float64{-1, 1} {
		b.tusk(v3(s*0.45, sy*s*0.12, 0.04), v3(0, -sy*0.6, 1), 1.4+0.1*A, 0.11)
		b.yurt(-s*0.3, sy*s*0.25, s*0.1, 0.35, s*0.1)
	}
	b.cauldron(v3(s*0.2, s*0.25, 0.04), 0.16)
	b.banner(v3(s*0.25, -s*0.28, 0.04), 1.6, 0.32, 2)
}

func (b *fwwB) ogWonder() {
	s := b.s
	b.m.SetMat(MatRock)
	b.stack(0, 0, 0.04, 12, 0, b.stoneD, [2]float64{0, s * 0.42}, [2]float64{0.35, s * 0.4}, [2]float64{0.4, s * 0.34})
	b.pw3RecRound(0, 0, 0.04, s*0.41, 0.36, 0.84)
	b.m.SetMat(MatFlat)
	b.ngon(0, 0, 0.44, 0.005, s*0.3, s*0.3, 12, 0, hexc(0x3a1410))
	for ring, R := range []float64{s * 0.34, s * 0.25} {
		n := 12 - ring*3
		for i := 0; i < n; i++ {
			a := float64(i)/float64(n)*2*math.Pi + float64(ring)*0.2
			p := v3(math.Cos(a)*R, math.Sin(a)*R, 0.42)
			l := 1.6 - 0.5*float64(ring)
			xpcSpike(b.m, p, p.Add(v3(-math.Cos(a)*l*0.35, -math.Sin(a)*l*0.35, l)), 0.22-0.06*float64(ring), b.bone.Scale(0.95-0.05*float64(ring)))
		}
	}
	b.m.SetMat(MatRock)
	b.ngon(0, 0, 0.44, 0.3, 0.35, 0.3, 8, 0, b.stone)
	b.m.SetMat(MatFlat)
	b.m.GlowDot(hexc(0xff6a20), v3(0, 0, 0.9), 0.35)
	sk := v3(s*0.42-0.18, 0, 0.04)
	b.m.SetMat(MatSkin)
	b.bxF(WorldFrame().At(sk.X, sk.Y, sk.Z+0.32), 0.28, 0.32, 0.28, b.bone)
	b.bxF(WorldFrame().At(sk.X+0.24, sk.Y, sk.Z+0.2), 0.2, 0.24, 0.144, b.bone.Scale(0.92))
	b.m.SetMat(MatFlat)
	for _, sy := range []float64{-1, 1} {
		b.m.Face(fwwBlk, v3(sk.X+0.288, sk.Y+sy*0.064, sk.Z+0.36), v3(sk.X+0.288, sk.Y+sy*0.24, sk.Z+0.36), v3(sk.X+0.288, sk.Y+sy*0.208, sk.Z+0.496), v3(sk.X+0.288, sk.Y+sy*0.08, sk.Z+0.496))
		b.tusk(v3(sk.X+0.24, sk.Y+sy*0.28, sk.Z+0.44), v3(0.5, sy*0.6, 0.8), 0.88, 0.08)
	}
	for i := 0; i < 6; i++ {
		a := float64(i)/6*2*math.Pi + 0.5
		if math.Cos(a) > 0.85 {
			continue
		}
		p := v3(math.Cos(a)*s*0.47, math.Sin(a)*s*0.47, 0.04)
		b.tusk(p, v3(-math.Cos(a)*0.4, -math.Sin(a)*0.4, 1), 1.6, 0.12)
	}
	b.banner(v3(s*0.3, s*0.38, 0.04), 2.0, 0.4, 2)
	b.banner(v3(s*0.3, -s*0.38, 0.04), 2.0, 0.4, 2)
}

func (b *fwwB) hallV(x, y, hx, hy, exu, a float64) float64 {
	f := WorldFrame().At(x, y, 0).Yaw(a)
	switch b.fac {
	case fwwFSk:
		return b.skHallV(f, hx, hy, exu)
	case fwwFLz:
		return b.lzHallV(f, hx, hy, exu)
	case fwwFOg:
		return b.ogHallV(f, hx, hy, exu)
	}
	return b.gsHallV(f, hx, hy, exu)
}

func (b *fwwB) archRoof(f Frame, z0, hx, hy, h float64, col RGB, mat Mat) {
	sec := [][2]float64{{-hy, 0}, {-hy * 0.85, h * 0.55}, {-hy * 0.45, h * 0.92}, {0, h}, {hy * 0.45, h * 0.92}, {hy * 0.85, h * 0.55}, {hy, 0}, {hy * 0.8, 0}, {hy * 0.66, h * 0.5}, {0, h * 0.82}, {-hy * 0.66, h * 0.5}, {-hy * 0.8, 0}}
	b.m.SetMat(mat)
	b.m.LoftF(f.At(0, 0, z0), []float64{-hx, -hx * 0.3, hx * 0.3, hx}, [][][2]float64{fwwOff(sec, 0, -0.01), sec, fwwOff(sec, 0, 0.015), fwwOff(sec, 0, -0.005)}, col, true)
	b.archDetail(f, z0, hx, hy, h, col)
}

func (b *fwwB) gsHallV(f Frame, hx, hy, exu float64) float64 {
	switch b.v {
	case 1:
		b.m.SetMat(MatPlank)
		b.bxF(f.At(0, 0, 0.05+exu*0.3), hx, hy, exu*0.3, b.wood.Scale(1.05))
		rh := hy * 1.25
		b.archRoof(f, 0.05+exu*0.6, hx*1.08, hy*1.12, rh, b.hide, MatCloth)
		for i := 0; i < 4; i++ {
			x := -hx + (float64(i)+0.5)*hx*0.5
			b.m.SetMat(MatSkin)
			p := f.P(x, 0, 0)
			b.ribArch(p.X, p.Y, hy*1.15, 0.05+exu*0.6+rh*1.03, math.Atan2(f.X.Y, f.X.X))
		}
		b.m.SetMat(MatCloth)
		b.m.Face(b.hide.Scale(0.75), f.P(-hx*0.3, -hy*0.95, 0.05+exu*0.6+rh*0.5), f.P(hx*0.1, -hy*0.97, 0.05+exu*0.6+rh*0.52), f.P(hx*0.05, -hy*0.6, 0.05+exu*0.6+rh*0.9), f.P(-hx*0.32, -hy*0.6, 0.05+exu*0.6+rh*0.88))
		b.m.SetMat(MatFlat)
		b.m.Face(b.red, f.P(hx*1.09, -hy*0.35, 0.05+exu*0.75), f.P(hx*1.09, hy*0.35, 0.05+exu*0.75), f.P(hx*1.09, 0, 0.05+exu*0.6+rh*0.75))
		b.door(f.At(hx, 0, 0.05), math.Min(hy*0.32, 0.15), exu*0.55)
		b.skull(f.P(hx*1.12, 0, 0.05+exu*0.6+rh*0.95), 0.05)
		return 0.05 + exu*0.6 + rh*1.05
	case 2:
		lift := exu * 0.45
		b.m.SetMat(MatBark)
		for _, sx := range []float64{-1, 1} {
			for _, sy := range []float64{-1, 1} {
				b.pole(f.P(sx*hx*0.9, sy*hy*0.9, 0.02), f.P(sx*hx*0.9, sy*hy*0.9, lift+0.05), 0.04, b.woodD)
			}
		}
		b.pole(f.P(hx*1.4, -hy*0.3, 0.02), f.P(hx*0.95, -hy*0.3, lift), 0.02, b.wood)
		b.pole(f.P(hx*1.4, -hy*0.05, 0.02), f.P(hx*0.95, -hy*0.05, lift), 0.02, b.wood)
		for i := 1; i < 4; i++ {
			t := float64(i) / 4
			b.pole(f.P(hx*(1.4-0.45*t), -hy*0.3, lift*t), f.P(hx*(1.4-0.45*t), -hy*0.05, lift*t), 0.012, b.wood)
		}
		b.m.SetMat(MatPlank)
		b.bxF(f.At(0, 0, lift+0.03), hx*1.1, hy*1.1, 0.03, b.woodD)
		exu2 := exu * 0.75
		b.m.SetMat(MatPlank)
		b.bxF(f.At(0, 0, lift+0.06+exu2/2), hx*0.9, hy*0.85, exu2/2, b.wood)
		rh := hy * 1.3
		b.gableR(f.O.X, f.O.Y, lift+0.06+exu2, hx*0.92, hy*0.9, rh, math.Atan2(f.X.Y, f.X.X), b.roof, MatThatch)
		b.door(f.At(hx*0.9, -hy*0.15, lift+0.06), hy*0.25, exu2*0.75)
		b.m.SetMat(MatScrap)
		b.bxF(f.At(-hx*0.2, hy*0.86, lift+0.06+exu2*0.5).Roll(0.1), hx*0.35, 0.01, exu2*0.25, fwwRust)
		return lift + 0.06 + exu2 + rh
	case 3:
		r := math.Min(hx, hy) * 1.1
		b.m.SetMat(MatMud)
		b.stack(f.O.X, f.O.Y, 0.04, 9, 0, hexc(0x8a7050), [2]float64{0, r}, [2]float64{exu * 0.9, r * 0.95})
		b.m.SetMat(MatThatch)
		b.stack(f.O.X, f.O.Y, 0.04+exu*0.85, 9, 0.2, b.roof, [2]float64{0, r * 1.2}, [2]float64{r * 0.5, r * 0.65}, [2]float64{r * 1.05, r * 0.05})
		b.coneDetail(f.O.X, f.O.Y, 0.04+exu*0.85, r*1.2, 0.04+exu*0.85+r*0.5, r*0.65, 9, b.roof, MatThatch)
		b.coneDetail(f.O.X, f.O.Y, 0.04+exu*0.85+r*0.5, r*0.65, 0.04+exu*0.85+r*1.05, r*0.05, 9, b.roof, MatThatch)
		b.spikeRing(f.O.X, f.O.Y, 0.04+exu*0.85+r*0.3, r*0.85, 5, 0.15, b.bone)
		b.door(f.At(r, 0, 0.04), r*0.3, exu*0.7)
		b.m.SetMat(MatBark)
		for i := 0; i < 3; i++ {
			an := float64(i)*0.8 + 1.8
			b.pole(v3(f.O.X+math.Cos(an)*r*0.5, f.O.Y+math.Sin(an)*r*0.5, 0.04+exu+r*0.7), v3(f.O.X+math.Cos(an)*r*0.1, f.O.Y+math.Sin(an)*r*0.1, 0.04+exu+r*1.3), 0.015, b.woodD)
		}
		return 0.04 + exu*0.85 + r*1.05
	}
	return 0
}

func (b *fwwB) skHallV(f Frame, hx, hy, exu float64) float64 {
	switch b.v {
	case 1:
		cx, cy, z := b.lean(f.O.X, f.O.Y, 0.04, math.Min(hx, hy)*0.85, 3, exu*0.6, f.O.X*2+f.O.Y)
		b.tinRoof(cx, cy, z, math.Min(hx, hy)*0.8, exu*0.8, 0.3)
		sh := f.At(-hx*0.6, hy*0.2, 0)
		b.m.SetMat(MatPlank)
		b.bxF(sh.At(0, 0, 0.04+exu*0.3), hx*0.45, hy*0.6, exu*0.3, b.wood.Scale(0.9))
		b.m.SetMat(MatScrap)
		b.m.BevelBox(sh.At(0, 0, 0.04+exu*0.66).Roll(0.3), hx*0.5, hy*0.68, 0.015, 0.006, b.iron.Mix(fwwRust, 0.5), b.iron)
		b.door(f.At(math.Min(hx, hy)*0.85, 0, 0.04), 0.1, exu*0.4)
		b.warpLamp(f.P(hx*0.7, hy*0.7, 0.04), exu*0.7)
		return z + exu*0.8
	case 2:
		b.m.SetMat(MatRock)
		b.stack(f.O.X-hx*0.1, f.O.Y, 0.03, 8, 0.4, b.stoneD.Scale(1.1), [2]float64{0, hx * 1.1}, [2]float64{exu * 0.6, hx * 0.8}, [2]float64{exu, hx * 0.3})
		b.moundDetail(f.O.X-hx*0.1, f.O.Y, hx, exu)
		b.m.SetMat(MatPlank)
		b.bxF(f.At(hx*0.75, 0, 0.04+exu*0.33), 0.04, hy*0.6, exu*0.33, b.wood)
		b.m.SetMat(MatScrap)
		b.m.BevelBox(f.At(hx*0.85, 0, 0.04+exu*0.72).Pitch(-0.35), 0.12, hy*0.7, 0.012, 0.005, b.iron, b.iron)
		b.door(f.At(hx*0.79, 0, 0.04), hy*0.22, exu*0.45)
		b.pipe([]V3{f.P(-hx*0.2, hy*0.3, exu*0.7), f.P(-hx*0.25, hy*0.35, exu*1.2), f.P(-hx*0.1, hy*0.3, exu*1.45)}, 0.03, b.iron)
		b.m.SetMat(MatFlat)
		b.m.GlowDot(fwwWarp, f.P(-hx*0.1, hy*0.3, exu*1.5), 0.05)
		b.warpLamp(f.P(hx*0.95, hy*0.65, 0.04), exu*0.6)
		return exu * 1.45
	case 3:
		b.m.SetMat(MatStone)
		b.bxF(f.At(0, 0, 0.04+exu*0.15), hx, hy, exu*0.15, b.stone)
		b.m.SetMat(MatPlank)
		b.bxF(f.At(0, 0, 0.04+exu*0.3+exu*0.35).Roll(-0.03), hx*0.98, hy*0.96, exu*0.35, b.wood)
		b.m.SetMat(MatScrap)
		for i := 0; i < 3; i++ {
			x := -hx + (float64(i)+0.5)*hx*2/3
			b.m.BevelBox(f.At(x, 0, 0.04+exu*1.05).Roll(0.32).Yaw(0.04*float64(i-1)), hx/3*1.05, hy*1.18, 0.014, 0.005, b.iron.Mix(fwwRust, 0.3*float64(i)), b.iron)
		}
		b.m.SetMat(MatStone)
		b.stack(f.O.X-hx*0.6+f.Y.X*hy*0.5, f.O.Y-hx*0.6*f.X.Y+f.Y.Y*hy*0.5, 0.04, 6, 0, b.stoneD, [2]float64{0, 0.1}, [2]float64{exu * 1.5, 0.07}, [2]float64{exu*1.5 + 0.06, 0.09})
		b.m.SetMat(MatFlat)
		b.m.GlowDot(fwwWarp.Scale(0.9), v3(f.O.X-hx*0.6*f.X.X+f.Y.X*hy*0.5, f.O.Y-hx*0.6*f.X.Y+f.Y.Y*hy*0.5, 0.04+exu*1.62), 0.07)
		b.door(f.At(hx, 0, 0.04), hy*0.3, exu*0.55)
		b.ratSign(f.At(hx*1.01, hy*0.6, 0.04+exu*0.6), 0.07)
		return 0.04 + exu*1.25
	}
	return 0
}

func (b *fwwB) lzHallV(f Frame, hx, hy, exu float64) float64 {
	switch b.v {
	case 1:
		b.m.SetMat(MatCut)
		b.bxF(f.At(0, 0, 0.04+0.06), hx*1.1, hy*1.1, 0.06, b.stone)
		b.m.SetMat(MatMud)
		b.bxF(f.At(0, 0, 0.16+exu*0.3), hx*0.92, hy*0.9, exu*0.3, hexc(0xb8a070))
		b.m.SetMat(MatPaint)
		b.bxF(f.At(0, 0, 0.16+exu*0.45), hx*0.93, hy*0.91, exu*0.04, b.main)
		rh := hy * 1.5
		b.gableR(f.O.X, f.O.Y, 0.16+exu*0.6, hx*1.0, hy*1.05, rh, math.Atan2(f.X.Y, f.X.X), hexc(0x8a8a4a), MatThatch)
		b.door(f.At(hx*0.92, 0, 0.16), hy*0.25, exu*0.48)
		return 0.16 + exu*0.6 + rh
	case 2:
		zt, wt := b.ziggurat(f.O.X, f.O.Y, math.Max(hx, hy)*1.05, exu*1.1, 3, 0.55, false)
		b.m.SetMat(MatCut)
		b.bx(f.O.X, f.O.Y, zt, wt*0.6, wt*0.6, exu*0.4, b.stone.Scale(1.05))
		b.bx(f.O.X, f.O.Y, zt+exu*0.4, wt*0.75, wt*0.75, 0.04, b.stoneD.Scale(1.1))
		b.m.SetMat(MatFlat)
		b.m.Face(fwwBlk, f.P(math.Max(hx, hy)*1.06, -0.1, 0.04), f.P(math.Max(hx, hy)*1.06, 0.1, 0.04), f.P(math.Max(hx, hy)*1.06, 0.05, exu*0.35), f.P(math.Max(hx, hy)*1.06, -0.05, exu*0.35))
		b.glyph(v3(f.O.X+wt*0.6+0.01, f.O.Y, zt+exu*0.2), v3(1, 0, 0), wt*0.25)
		return zt + exu*0.45
	case 3:
		b.m.SetMat(MatCut)
		b.bxF(f.At(0, 0, 0.04+0.08), hx*1.15, hy*1.15, 0.08, b.stone.Scale(0.95))
		for _, sx := range []float64{-1, 0, 1} {
			for _, sy := range []float64{-1, 1} {
				p := f.P(sx*hx, sy*hy, 0.2)
				b.m.SetMat(MatCut)
				b.bx(p.X, p.Y, 0.2, 0.05, 0.05, exu, b.stone.Scale(1.05))
				b.m.SetMat(MatMetal)
				b.bx(p.X, p.Y, 0.2+exu*0.85, 0.06, 0.06, 0.03, b.gold)
			}
		}
		b.m.SetMat(MatCut)
		b.bxF(f.At(0, 0, 0.2+exu+0.06), hx*1.12, hy*1.12, 0.06, b.stoneD.Scale(1.15))
		b.bxF(f.At(0, 0, 0.2+exu+0.17), hx*0.85, hy*0.85, 0.05, b.stone)
		b.m.SetMat(MatFlat)
		b.m.GlowDot(b.glow, f.P(0, 0, 0.35), 0.08)
		b.m.SetMat(MatCut)
		b.ngon(f.O.X, f.O.Y, 0.2, 0.1, hx*0.35, hx*0.3, 8, 0, b.stoneD)
		return 0.2 + exu + 0.22
	}
	return 0
}

func (b *fwwB) ogHallV(f Frame, hx, hy, exu float64) float64 {
	switch b.v {
	case 1:
		rh := hy * 1.5
		b.archRoof(f, 0.04, hx, hy*1.05, rh, b.hide, MatCloth)
		for i := 0; i < 3; i++ {
			x := -hx*0.85 + float64(i)*hx*0.85
			p := f.P(x, 0, 0)
			b.ribArch(p.X, p.Y, hy*1.1, rh*1.05, math.Atan2(f.X.Y, f.X.X))
		}
		b.m.SetMat(MatFur)
		b.m.Face(b.roof, f.P(hx*1.0, -hy*0.6, 0.04), f.P(hx*1.0, hy*0.6, 0.04), f.P(hx*1.0, 0, rh*0.9))
		b.door(f.At(hx*1.01, 0, 0.04), hy*0.3, rh*0.55)
		b.maw(f.At(hx*1.02, 0, rh*0.72), math.Min(0.1, hy*0.25))
		return rh * 1.05
	case 2:
		b.m.SetMat(MatRock)
		b.bxF(f.At(0, 0, 0.04+exu*0.4), hx, hy, exu*0.4, b.stone)
		b.m.SetMat(MatFur)
		b.stack(f.O.X, f.O.Y, 0.04+exu*0.8, 4, math.Atan2(f.X.Y, f.X.X)+math.Pi/4, b.roof, [2]float64{0, math.Hypot(hx, hy) * 1.12}, [2]float64{hy * 0.9, math.Hypot(hx, hy) * 0.2})
		b.hipDetail(f.O.X, f.O.Y, 0.04+exu*0.8, math.Hypot(hx, hy)*1.12, 0.04+exu*0.8+hy*0.9, math.Hypot(hx, hy)*0.2, math.Atan2(f.X.Y, f.X.X)+math.Pi/4, b.roof, MatFur)
		b.door(f.At(hx, 0, 0.04), hy*0.3, exu*0.6)
		b.m.SetMat(MatSkin)
		b.skull(f.P(hx*1.05, 0, 0.04+exu*0.75), 0.06)
		for _, sy := range []float64{-1, 1} {
			b.tusk(f.P(hx*1.05, sy*hy*0.6, 0.04), f.X.Mul(0.3).Add(v3(0, 0, 1)), exu*1.1, 0.045)
		}
		return 0.04 + exu*0.8 + hy*0.9
	case 3:
		r := math.Min(hx, hy)
		b.yurt(f.O.X-f.X.X*hx*0.3, f.O.Y-f.X.Y*hx*0.3, r, exu, r*0.85)
		c := f.At(hx*0.5, 0, 0)
		b.m.SetMat(MatBark)
		for _, sy := range []float64{-1, 1} {
			b.pole(c.P(hx*0.45, sy*hy*0.8, 0.02), c.P(hx*0.45, sy*hy*0.8, exu*0.85), 0.025, b.woodD)
		}
		b.m.SetMat(MatCloth)
		b.m.Face(b.hide.Scale(0.9), c.P(-hx*0.1, -hy*0.9, exu*1.05), c.P(-hx*0.1, hy*0.9, exu*1.05), c.P(hx*0.5, hy*0.85, exu*0.85), c.P(hx*0.5, -hy*0.85, exu*0.85))
		b.meatRack(c.P(hx*0.2, 0, 0.04), hy*0.5, math.Atan2(f.X.Y, f.X.X))
		return exu + r*0.85
	}
	return 0
}

func fwwSn(w, h float64) [][2]float64 {
	return [][2]float64{{0, h}, {w, h * 0.35}, {w * 0.8, -h * 0.6}, {0, -h}, {-w * 0.8, -h * 0.6}, {-w, h * 0.35}}
}

func fwwHex(w, h float64) [][2]float64 {
	return [][2]float64{{0, -h / 2}, {w / 2, -h / 4}, {w / 2, h / 4}, {0, h / 2}, {-w / 2, h / 4}, {-w / 2, -h / 4}}
}

func fwwOff(s [][2]float64, dy, dz float64) [][2]float64 {
	o := make([][2]float64, len(s))
	for i, q := range s {
		o[i] = [2]float64{q[0] + dy, q[1] + dz}
	}
	return o
}

func fwwTube(m *Mesh, pts []V3, up V3, w0, h0, w1, h1 float64, col RGB) {
	dwhwTube(m, pts, up, w0, h0, w1, h1, col)
}

func fwwHorn(m *Mesh, p, dir, bend V3, l, w float64, col RGB) {
	dir = dir.Norm()
	fwwTube(m, []V3{p, p.Add(dir.Mul(l * 0.45)).Add(bend.Mul(l * 0.08)), p.Add(dir.Mul(l * 0.8)).Add(bend.Mul(l * 0.3)), p.Add(dir.Mul(l * 0.95)).Add(bend.Mul(l * 0.6))}, bend, w, w, w*0.1, w*0.1, col)
}

func fwwBanner(m *Mesh, p V3, h, w float64, pole, cloth, mark RGB, icon int) {
	m.SetMat(MatBark)
	m.Tube(p, p.Add(v3(0, 0, h)), w*0.035, 6, pole)
	m.Tube(p.Add(v3(0, -w*0.55, h*0.95)), p.Add(v3(0, w*0.55, h*0.95)), w*0.03, 6, pole)
	m.SetMat(MatCloth)
	z1, z0 := h*0.94, h*0.94-w*1.3
	x := p.X + w*0.02
	m.Face(cloth, v3(x, p.Y-w*0.5, z1), v3(x, p.Y+w*0.5, z1), v3(x, p.Y+w*0.5, z0+w*0.2), v3(x, p.Y+w*0.25, z0), v3(x, p.Y, z0+w*0.25), v3(x, p.Y-w*0.25, z0), v3(x, p.Y-w*0.5, z0+w*0.2))
	m.SetMat(MatFlat)
	cz := (z1+z0)/2 + w*0.12
	for _, e := range []float64{-0.012, 0.012} {
		xx := x + e*w
		switch icon {
		case 1:
			m.Face(mark, v3(xx, p.Y-w*0.2, cz+w*0.2), v3(xx, p.Y+w*0.2, cz+w*0.2), v3(xx, p.Y+w*0.24, cz), v3(xx, p.Y+w*0.1, cz-w*0.22), v3(xx, p.Y-w*0.1, cz-w*0.22), v3(xx, p.Y-w*0.24, cz))
		case 2:
			m.Face(mark, v3(xx, p.Y-w*0.05, cz+w*0.28), v3(xx, p.Y+w*0.22, cz+w*0.1), v3(xx, p.Y+w*0.22, cz-w*0.1), v3(xx, p.Y-w*0.05, cz-w*0.28), v3(xx, p.Y+w*0.08, cz))
		case 3:
			m.Face(mark, v3(xx, p.Y, cz+w*0.28), v3(xx, p.Y+w*0.28, cz-w*0.2), v3(xx, p.Y-w*0.28, cz-w*0.2))
		case 4:
			var pts []V3
			for j := 0; j < 12; j++ {
				a := float64(j) / 12 * 2 * math.Pi
				rr := w * (0.16 + 0.12*float64(j%2))
				pts = append(pts, v3(xx, p.Y+math.Cos(a)*rr, cz+math.Sin(a)*rr))
			}
			m.Face(mark, pts...)
		}
	}
}

func fwwAxe(m *Mesh, W Frame, L, bl float64, two bool, col, shaft RGB) {
	m.SetMat(MatBark)
	m.Tube(W.P(-0.25*L, 0, 0), W.P(L, 0, 0), 0.016+0.01*bl, 6, shaft)
	m.SetMat(MatMetal)
	for _, s := range []float64{1, -1} {
		m.Extrude(W, [][2]float64{{0.74 * L, 0.02 * s}, {0.7 * L, bl * s}, {0.86 * L, bl * 1.25 * s}, {1.04 * L, bl * s}, {0.98 * L, 0.02 * s}}, -0.012, 0.012, 0.005, col, col.Scale(1.2))
		if !two {
			break
		}
	}
}

func fwwSpear(m *Mesh, W Frame, L float64, shaft, tip RGB) {
	m.SetMat(MatBark)
	m.Tube(W.P(-0.4*L, 0, 0), W.P(0.84*L, 0, 0), 0.013, 6, shaft)
	m.SetMat(MatMetal)
	xpcSpike(m, W.P(0.82*L, 0, 0), W.P(1.02*L, 0, 0), 0.035, tip)
}

func fwwClub(m *Mesh, W Frame, L, rr float64, col RGB, spikes, stone bool) {
	m.SetMat(MatBark)
	m.LoftF(W, []float64{-0.12 * L, 0.3 * L, 0.72 * L, L}, [][][2]float64{fwwHex(rr*0.5, rr*0.5), fwwHex(rr*0.7, rr*0.7), fwwHex(rr*1.8, rr*1.8), fwwHex(rr*1.5, rr*1.5)}, col, true)
	if stone {
		m.SetMat(MatRock)
		m.BevelBox(W.At(0.84*L, 0, 0), 0.17*L, rr*1.3, rr*1.3, rr*0.45, hexc(0x7c7a70), hexc(0x94928a))
	}
	if spikes {
		m.SetMat(MatMetal)
		for j := 0; j < 6; j++ {
			a := float64(j) * math.Pi / 3
			x := (0.72 + 0.1*float64(j%3)) * L
			xpcSpike(m, W.P(x, math.Cos(a)*rr*0.7, math.Sin(a)*rr*0.7), W.P(x, math.Cos(a)*rr*1.9, math.Sin(a)*rr*1.9), rr*0.3, fwwIronL)
		}
	}
}

func fwwShield(m *Mesh, f Frame, kind int, s float64, col, rim, mark RGB) {
	n, ry, rz := 8, 0.17*s, 0.17*s
	switch kind {
	case 1:
		n, ry, rz = 4, 0.2*s, 0.24*s
	case 2:
		n, ry, rz = 6, 0.12*s, 0.3*s
	case 3:
		ry, rz = 0.14*s, 0.2*s
	case 4:
		n, ry, rz = 3, 0.22*s, 0.24*s
	}
	a0 := math.Pi / float64(n)
	if kind == 4 {
		a0 = -math.Pi / 2
	}
	var o, in [][2]float64
	for j := 0; j < n; j++ {
		a := a0 + float64(j)/float64(n)*2*math.Pi
		o = append(o, [2]float64{math.Cos(a) * ry, math.Sin(a) * rz})
		in = append(in, [2]float64{math.Cos(a) * ry * 0.84, math.Sin(a) * rz * 0.84})
	}
	g := Frame{f.O, f.Y, f.X, f.Z}
	m.SetMat(ternMat(kind == 0 || kind == 4, MatPlank, MatMetal))
	m.Extrude(g, o, -0.012*s, 0.012*s, 0.005*s, rim, rim.Scale(0.9))
	m.Extrude(g, in, 0.01*s, 0.022*s, 0.004*s, col, col)
	m.SetMat(MatMetal)
	m.LatheAxis(f.P(0.02*s, 0, 0), f.X, 0.035*s, [][2]float64{{0, 0.05 * s}, {0.6, 0.04 * s}, {1, 0.012 * s}}, 10, mark, true)
	if kind == 5 || kind == 3 {
		for j := 0; j < 8; j++ {
			a := float64(j) / 8 * 2 * math.Pi
			m.Face(mark, f.P(0.024*s, math.Cos(a-0.12)*ry*0.38, math.Sin(a-0.12)*rz*0.38), f.P(0.024*s, math.Cos(a+0.12)*ry*0.38, math.Sin(a+0.12)*rz*0.38), f.P(0.024*s, math.Cos(a)*ry*0.72, math.Sin(a)*rz*0.72))
		}
	}
}

func (b *fwwB) wallSeg(fr Frame, hl, h float64, seed int, fort bool) {
	switch b.fac {
	case fwwFLz:
		b.m.SetMat(MatCut)
		sec := [][2]float64{{-0.22, 0}, {0.22, 0}, {0.15, h}, {-0.15, h}}
		b.m.LoftF(fr, []float64{-hl, hl}, [][][2]float64{sec, sec}, b.stone, true)
		b.m.SetMat(MatMetal)
		b.bxF(fr.At(0, 0, h*0.78), hl, 0.185, 0.03, b.gold)
		b.m.SetMat(MatCut)
		n := int(math.Max(1, math.Round(hl*2/0.3)))
		for i := 0; i < n; i++ {
			x := -hl + 2*hl*(float64(i)+0.5)/float64(n)
			b.bxF(fr.At(x, 0, h+0.04), 0.07, 0.14, 0.04, b.stone.Scale(1.06))
			b.bxF(fr.At(x, 0, h+0.11), 0.045, 0.1, 0.035, b.stone.Scale(1.12))
		}
		for _, d := range []float64{-1, 1} {
			b.m.Groove(fr.P(-hl, d*0.19, h*0.4), fr.P(hl, d*0.19, h*0.4), fr.Y.Mul(d), 0.006, b.stoneD)
		}
		if seed%2 == 0 {
			b.glyph(fr.P(0, 0.2, h*0.55), fr.Y, 0.06)
		}
	case fwwFSk:
		b.m.SetMat(MatStone)
		b.bxF(fr.At(0, 0, h*0.3).Roll(0.03*float64(seed%3-1)), hl, 0.17, h*0.3, b.stone)
		b.m.SetMat(MatPlank)
		b.bxF(fr.At(0, 0.01, h*0.75).Roll(-0.04), hl*0.98, 0.13, h*0.16, b.wood)
		b.m.SetMat(MatBark)
		for _, x := range []float64{-hl * 0.6, hl * 0.4} {
			b.pole(fr.P(x, 0.15, 0), fr.P(x+0.03, 0.14, h*0.95), 0.025, b.woodD)
		}
		b.m.SetMat(MatScrap)
		b.bxF(fr.At(hl*0.2, 0.172, h*0.38).Roll(0.1), hl*0.3, 0.01, h*0.14, b.iron)
		for i := 0; i < 3; i++ {
			x := -hl + (float64(i)+0.5)*hl*2/3
			xpcSpike(b.m, fr.P(x, 0, h*0.9), fr.P(x+0.02, 0.03, h+0.16), 0.025, b.iron)
		}
		if seed%2 == 0 {
			b.m.SetMat(MatFlat)
			b.m.GlowDot(fwwWarp, fr.P(-hl*0.3, 0.18, h*0.55), 0.03)
		}
	case fwwFOg:
		b.m.SetMat(MatRock)
		b.m.BevelBox(fr.At(0, 0, h*0.25).Yaw(0.08*float64(seed%3-1)), hl, 0.22, h*0.25, 0.05, b.stone.Scale(0.95), b.stone)
		b.palisade(fr.P(-hl, 0, h*0.45), fr.P(hl, 0, h*0.45), h*0.55, 0.04)
		if seed%2 == 0 {
			b.tusk(fr.P(0, 0.22, 0.05), fr.Y.Mul(0.6).Add(v3(0, 0, 1)), h*0.8, 0.04)
		}
	default:
		b.m.SetMat(MatStone)
		b.bxF(fr.At(0, 0, 0.1), hl, 0.17, 0.1, b.stone)
		b.palisade(fr.P(-hl, 0, 0.15), fr.P(hl, 0, 0.15), h-0.1, 0.045)
		b.m.SetMat(MatPlank)
		b.bxF(fr.At(0, -0.09, h*0.65), hl, 0.05, 0.025, b.woodD)
		if seed%2 == 0 {
			b.m.SetMat(MatScrap)
			b.bxF(fr.At(hl*0.1, 0.06, h*0.45).Roll(0.15), hl*0.35, 0.01, 0.12, fwwRust)
		}
		if fort {
			b.skull(fr.P(0, 0.07, h*0.8), 0.045)
		}
	}
}

func (b *fwwB) wallPost(x, y, h float64) {
	switch b.fac {
	case fwwFLz:
		b.m.SetMat(MatCut)
		b.bx(x, y, 0, 0.2, 0.2, h+0.08, b.stone.Scale(1.04))
		b.bx(x, y, h+0.08, 0.23, 0.23, 0.05, b.stoneD.Scale(1.1))
		b.stack(x, y, h+0.13, 4, math.Pi/4, b.stone, [2]float64{0, 0.2}, [2]float64{0.14, 0.06})
		b.glyph(v3(x+0.205, y, h*0.6), v3(1, 0, 0), 0.07)
		b.glyph(v3(x, y+0.205, h*0.6), v3(0, 1, 0), 0.07)
	case fwwFSk:
		cx, cy, z := b.lean(x, y, 0, 0.17, 2, (h+0.25)/2, x*7+y*3)
		b.tinRoof(cx, cy, z, 0.15, 0.25, 0.2)
	case fwwFOg:
		b.m.SetMat(MatRock)
		b.m.BevelBox(WorldFrame().At(x, y, (h+0.3)/2).Roll(0.06), 0.16, 0.2, (h+0.3)/2, 0.05, b.bone.Scale(0.85), b.bone)
		xpcSpike(b.m, v3(x, y, h+0.28), v3(x+0.02, y, h+0.5), 0.12, b.bone.Scale(0.92))
	default:
		b.m.SetMat(MatStone)
		b.bx(x, y, 0, 0.2, 0.2, 0.2, b.stone)
		b.m.SetMat(MatBark)
		b.ngon(x, y, 0.2, h, 0.12, 0.1, 7, 0, b.wood)
		xpcSpike(b.m, v3(x, y, h+0.19), v3(x, y, h+0.38), 0.1, b.woodD.Scale(1.2))
		b.skull(v3(x+0.12, y, h*0.75), 0.05)
	}
}

func (b *fwwB) gateAt(fr Frame, L, h float64, open bool) {
	w := L/2 - 0.75
	for _, x := range []float64{0.45, L - 0.45} {
		p := fr.P(x, 0, 0)
		tf := Frame{p, fr.X, fr.Y, fr.Z}
		switch b.fac {
		case fwwFLz:
			b.m.SetMat(MatCut)
			b.m.BevelBox(tf.At(0, 0, h/2), 0.36, 0.38, h/2, 0.02, b.stone, b.stone.Scale(1.06))
			b.m.BevelBox(tf.At(0, 0, h+0.04), 0.4, 0.42, 0.04, 0.01, b.stoneD.Scale(1.1), b.stoneD.Scale(1.15))
			b.stack(p.X, p.Y, h+0.08, 4, math.Pi/4, b.stone, [2]float64{0, 0.42}, [2]float64{0.18, 0.2}, [2]float64{0.3, 0.05})
			b.m.SetMat(MatMetal)
			b.m.BevelBox(tf.At(0, 0, h*0.8), 0.37, 0.39, 0.03, 0.008, b.gold, b.gold)
			for _, d := range []float64{-1, 1} {
				b.glyph(tf.P(0, d*0.39, h*0.55), fr.Y.Mul(d), 0.1)
			}
		case fwwFSk:
			cx, cy, z := b.lean(p.X, p.Y, 0, 0.3, 3, h/3+0.08, x)
			b.tinRoof(cx, cy, z, 0.28, 0.45, x*0.3)
			b.warpLamp(tf.P(0, 0.35, 0), h*0.7)
		case fwwFOg:
			b.m.SetMat(MatRock)
			b.m.BevelBox(tf.At(0, 0, h*0.3), 0.38, 0.38, h*0.3, 0.06, b.stone, b.stone)
			sx := 1.0
			if x > L/2 {
				sx = -1
			}
			b.tusk(tf.P(0, 0, h*0.55), fr.X.Mul(sx*0.8).Add(v3(0, 0, 1)), h*1.3, 0.11)
		default:
			b.towerBody(p.X, p.Y, 0.24, h+0.1)
			b.m.SetMat(MatThatch)
			b.stack(p.X, p.Y, h+0.4, 4, math.Pi/4, b.roof, [2]float64{0, 0.38}, [2]float64{0.32, 0.03})
			b.flagTop(v3(p.X, p.Y, h+0.65), 0.3)
		}
	}
	dh := h * 0.72
	switch b.fac {
	case fwwFLz:
		b.m.SetMat(MatCut)
		b.m.BevelBox(fr.At(L/2, 0, h*0.85), w+0.1, 0.3, h*0.15, 0.02, b.stone.Scale(1.05), b.stone)
		b.serpent(fr.P(L/2-w*0.6, 0.3, h*0.85), fr.Y, 0.09)
		b.serpent(fr.P(L/2+w*0.6, 0.3, h*0.85), fr.Y, 0.09)
	case fwwFOg:
		c := fr.P(L/2, 0, 0)
		b.ribArch(c.X, c.Y, w+0.15, h*1.05, math.Atan2(fr.X.Y, fr.X.X)+math.Pi/2)
		b.maw(Frame{fr.P(L/2, 0.1, h*0.85), fr.Y, fr.X.Mul(-1), fr.Z}, 0.18)
	case fwwFSk:
		b.m.SetMat(MatPlank)
		b.m.BevelBox(fr.At(L/2, 0, h*0.82).Roll(0.03), w+0.15, 0.18, 0.08, 0.02, b.wood, b.wood)
		b.ratSign(Frame{fr.P(L/2, 0.2, h*0.95), fr.Y, fr.X.Mul(-1), fr.Z}, 0.12)
	default:
		b.m.SetMat(MatBark)
		b.pole(fr.P(L/2-w-0.1, 0, h*0.85), fr.P(L/2+w+0.1, 0, h*0.88), 0.06, b.woodD)
		for _, d := range []float64{-1, 1} {
			fwwHorn(b.m, fr.P(L/2+d*w*0.5, 0, h*0.9), fr.X.Mul(d*0.3).Add(v3(0, 0, 1)), fr.X.Mul(-d), 0.6, 0.06, b.bone)
		}
		b.skull(fr.P(L/2, 0.07, h*0.92), 0.07)
	}
	if b.fac == fwwFSk {
		lift := 0.0
		if open {
			lift = dh * 0.8
		}
		b.m.SetMat(MatMetal)
		n := 7
		for i := 0; i < n; i++ {
			x := L/2 - w + 2*w*(float64(i)+0.5)/float64(n)
			b.pole(fr.P(x, 0, lift+0.02), fr.P(x, 0, lift+dh), 0.015, b.iron)
		}
		for _, z := range []float64{0.3, 0.65} {
			b.pole(fr.P(L/2-w, 0, lift+dh*z), fr.P(L/2+w, 0, lift+dh*z), 0.013, b.iron)
		}
		return
	}
	off := 0.0
	if open {
		off = w * 0.9
	}
	mat := ternMat(b.fac == fwwFLz, MatCut, MatPlank)
	col := ternRGB(b.fac == fwwFLz, b.stoneD.Scale(1.2), b.wood)
	for _, s := range []float64{-1, 1} {
		cx := L/2 + s*(w/2+off)
		b.m.SetMat(mat)
		b.m.BevelBox(fr.At(cx, 0, dh/2), w/2-0.01, 0.07, dh/2, 0.012, col, col.Scale(1.06))
		b.m.SetMat(MatMetal)
		for _, z := range []float64{0.25, 0.75} {
			b.m.BevelBox(fr.At(cx, 0, dh*z), w/2, 0.08, 0.02, 0.005, ternRGB(b.fac == fwwFLz, b.gold, b.iron), b.iron)
		}
		if b.fac == fwwFGs {
			xpcSpike(b.m, fr.P(cx, 0, dh), fr.P(cx, 0, dh+0.18), 0.06, b.woodD.Scale(1.2))
		}
	}
}

func g6BldMesh(m *Mesh, k BKind, c *SFBCtx) bool {
	if (k == BShieldGen || k == BPowerGen) && c.F.Franchise == "badamaz" && pvBldMeshOf(c.F) != nil {
		return pvBldMeshOf(c.F)(m, k, c)
	}
	switch k {
	case BShieldGen:
		m.ZBuf = true
		switch c.F.Franchise {
		case "exu":
			g6ExuShieldGen(m, c)
		case "ryp":
			g6RypShieldGen(m, c)
		default:
			g6StpShieldGen(m, c)
		}
		return true
	case BPowerGen:
		m.ZBuf = true
		switch c.F.Key {
		default:
			if !g9PowerMesh(m, c) {
				if c.F.Key == "barbarians" {
					g6BrbGen(m, c)
				} else {
					v17PowerMesh(m, c)
				}
			}
		}
		return true
	}
	return false
}

func g6GlowFrom(m *Mesh, n int, alpha float64) {
	stpRGlowFrom(m, n, alpha)
}

func g6StpShieldGen(m *Mesh, c *SFBCtx) {
	s := c.S
	cx, cy := s/2, s/2
	g := 1 + 0.06*float64(c.Age)
	W := WorldFrame()
	body, sec, dark, met := c.Main, c.Sec, c.Dark, c.Metal
	glow := hexc(0x8fd8ff).Mix(c.Glow, 0.2)
	m.Begin(1)
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.92, s*0.92, s*0.22), 0, 0.1, 0.03, dark.Scale(1.1), dark.Scale(1.25))
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.7, s*0.7, s*0.18), 0.1, 0.24, 0.03, body.Scale(0.92), body)
	for i := 0; i < 3; i++ {
		a := float64(i)*2*math.Pi/3 + 0.5
		x, y := cx+math.Cos(a)*s*0.3, cy+math.Sin(a)*s*0.3
		m.BevelBox(W.At(x, y, 0.33).Yaw(a), 0.13, 0.1, 0.09, 0.02, sec, sec.Scale(1.1))
		m.GlowDot(glow, v3(x+math.Cos(a)*0.135, y+math.Sin(a)*0.135, 0.36), 0.025)
	}
	m.Begin(2)
	zt := 1.15 * g
	m.Lathe(cx, cy, 0.24, zt-0.24, [][2]float64{{0, 0.24}, {0.2, 0.17}, {0.85, 0.12}, {1, 0.14}}, 12, met, true)
	m.Lathe(cx, cy, 0.62, 0.08, [][2]float64{{0, 0.165}, {1, 0.155}}, 12, c.PC, false)
	for i := 0; i < 3; i++ {
		a := float64(i)*2*math.Pi/3 + math.Pi/3
		m.Rod(v3(cx+math.Cos(a)*s*0.33, cy+math.Sin(a)*s*0.33, 0.24), v3(cx+math.Cos(a)*0.13, cy+math.Sin(a)*0.13, zt*0.7), 0.035, 0.03, 6, dark)
	}
	m.Begin(3)
	m.Lathe(cx, cy, zt, 0.26, [][2]float64{{0, 0.14}, {0.3, 0.45}, {0.75, 0.72}, {1, 0.8}}, 18, body, false)
	m.Torus(v3(cx, cy, zt+0.26), v3(0, 0, 1), 0.8, 0.035, 18, 6, sec)
	k := len(m.cur.F)
	m.Lathe(cx, cy, zt+0.05, 0.16, [][2]float64{{0, 0.12}, {1, 0.62}}, 18, glow.Scale(0.8), false)
	g6GlowFrom(m, k, 0)
	m.Rod(v3(cx, cy, zt+0.05), v3(cx, cy, zt+0.62), 0.04, 0.025, 6, met)
	k = len(m.cur.F)
	m.Sphere(cx, cy, zt+0.68, 0.1, 10, glow)
	g6GlowFrom(m, k, 0.9)
	m.Begin(4)
	k = len(m.cur.F)
	m.Dome(cx, cy, zt+0.2, 0.68, 0.5, 14, glow)
	g6GlowFrom(m, k, 0.18)
}

func g6ExuShieldGen(m *Mesh, c *SFBCtx) {
	s := c.S
	cx, cy := s/2, s/2
	g := 1 + 0.06*float64(c.Age)
	W := WorldFrame()
	body, dark, brass := c.Main, c.Dark, c.Acc.Mix(hexc(0xc8a050), 0.6)
	glow := hexc(0xa8c8ff).Mix(c.Glow, 0.3)
	m.Begin(1)
	m.SetMat(MatCut)
	m.BevelBox(W.At(cx, cy, 0.07), s*0.47, s*0.47, 0.07, 0.02, dark.Scale(1.2), dark.Scale(1.35))
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cx, cy, 0.2), s*0.36, s*0.36, 0.06, 0.02, body.Scale(0.9), body)
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		x, y := cx+q[0]*s*0.36, cy+q[1]*s*0.36
		m.BevelBox(W.At(x, y, 0.42), 0.08, 0.08, 0.22, 0.015, body.Scale(0.85), body)
		m.Cone(x, y, 0.64, 0.28, 0.07, 4, dark)
		m.GlowDot(glow, v3(x+0.082, y, 0.5), 0.02)
	}
	m.Begin(2)
	H := 1.25 * g
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(0.42, 0.42, 0.1), 0.26, H, 0.02, body, body.Scale(1.05))
	for _, z := range []float64{0.45, 0.8, H - 0.06} {
		m.Torus(v3(cx, cy, z), v3(0, 0, 1), 0.23, 0.03, 12, 5, brass)
	}
	m.Glow(glow.Scale(0.8), v3(cx+0.212, cy-0.06, 0.55), v3(cx+0.212, cy+0.06, 0.55), v3(cx+0.212, cy+0.06, 0.74), v3(cx+0.212, cy-0.06, 0.74))
	m.SetMat(MatCloth)
	m.Face(c.PC, v3(cx-0.06, cy+0.213, 0.95), v3(cx+0.06, cy+0.213, 0.95), v3(cx+0.06, cy+0.213, 0.6), v3(cx, cy+0.213, 0.52), v3(cx-0.06, cy+0.213, 0.6))
	m.SetMat(MatPaint)
	m.Begin(3)
	m.Lathe(cx, cy, H, 0.12, [][2]float64{{0, 0.24}, {1, 0.16}}, 8, dark, true)
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		dx, dy := math.Cos(a), math.Sin(a)
		p0 := v3(cx+dx*0.16, cy+dy*0.16, H+0.12)
		p1 := v3(cx+dx*0.34, cy+dy*0.34, H+0.42)
		p2 := v3(cx+dx*0.14, cy+dy*0.14, H+0.72)
		m.Rod(p0, p1, 0.035, 0.03, 6, brass)
		m.Rod(p1, p2, 0.03, 0.015, 6, brass)
	}
	k := len(m.cur.F)
	m.Sphere(cx, cy, H+0.42, 0.17, 12, glow)
	g6GlowFrom(m, k, 0.85)
	m.Begin(4)
	k = len(m.cur.F)
	m.Sphere(cx, cy, H+0.42, 0.3, 12, glow.Mix(hexc(0xffffff), 0.3))
	g6GlowFrom(m, k, 0.16)
}

func g6RypShieldGen(m *Mesh, c *SFBCtx) {
	s := c.S
	cx, cy := s/2, s/2
	g := 1 + 0.06*float64(c.Age)
	W := WorldFrame()
	body, sec, dark := c.Main, c.Sec, c.Dark
	glow := hexc(0x8ab4ff)
	m.Begin(1)
	m.SetMat(MatFerro)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.94, s*0.94, s*0.3), 0, 0.08, 0.03, dark.Scale(1.15), dark.Scale(1.3))
	m.SetMat(MatPaint)
	m.Lathe(cx, cy, 0.08, 0.42*g, [][2]float64{{0, 0.86}, {0.7, 0.82}, {1, 0.7}}, 20, body, true)
	m.Lathe(cx, cy, 0.24, 0.07, [][2]float64{{0, 0.875}, {1, 0.865}}, 20, c.PC, false)
	m.SetMat(MatGrate)
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		m.BevelBox(W.At(cx+math.Cos(a)*0.82, cy+math.Sin(a)*0.82, 0.38*g).Yaw(a), 0.03, 0.09, 0.05, 0.01, sec.Scale(0.7), sec)
	}
	m.SetMat(MatPaint)
	zt := 0.08 + 0.42*g
	m.Begin(2)
	m.Torus(v3(cx, cy, zt), v3(0, 0, 1), 0.62, 0.05, 20, 6, sec)
	m.Lathe(cx, cy, zt, 0.5, [][2]float64{{0, 0.16}, {0.8, 0.1}, {1, 0.12}}, 12, c.Metal, true)
	k := len(m.cur.F)
	m.Sphere(cx, cy, zt+0.56, 0.09, 10, glow)
	g6GlowFrom(m, k, 0.9)
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		m.Rod(v3(cx+math.Cos(a)*0.6, cy+math.Sin(a)*0.6, zt), v3(cx+math.Cos(a)*0.14, cy+math.Sin(a)*0.14, zt+0.4), 0.025, 0.02, 6, dark)
	}
	m.Begin(4)
	k = len(m.cur.F)
	m.Dome(cx, cy, zt, 0.78, 0.72, 18, glow)
	g6GlowFrom(m, k, 0.24)
}

func g6BrbGen(m *Mesh, c *SFBCtx) {
	s := c.S
	cx, cy := s/2, s/2
	W := WorldFrame()
	body, dark, met := c.Main, c.Dark, c.Metal
	glow := hexc(0x9cff50)
	m.Begin(1)
	m.SetMat(MatScrap)
	m.BevelBox(W.At(cx-0.1, cy, 0.3).Yaw(0.06), 0.62, 0.55, 0.3, 0.03, body, body.Scale(1.1))
	m.BevelBox(W.At(cx-0.18, cy+0.05, 0.68).Yaw(-0.08), 0.4, 0.38, 0.1, 0.02, met, met.Scale(1.1))
	m.Begin(2)
	for i, q := range [][2]float64{{-0.35, -0.3}, {-0.4, 0.28}} {
		h := 0.95 + 0.25*float64(i)
		m.Lathe(cx+q[0], cy+q[1], 0.6, h, [][2]float64{{0, 0.12}, {0.85, 0.1}, {1, 0.14}}, 8, dark, false)
	}
	m.Torus(v3(cx+0.56, cy, 0.5), v3(1, 0, 0), 0.36, 0.06, 14, 6, met)
	for i := 0; i < 3; i++ {
		a := float64(i) * math.Pi / 3
		m.Rod(v3(cx+0.56, cy-math.Cos(a)*0.34, 0.5-math.Sin(a)*0.34), v3(cx+0.56, cy+math.Cos(a)*0.34, 0.5+math.Sin(a)*0.34), 0.025, 0.025, 5, dark)
	}
	m.Rod(v3(cx+0.5, cy, 0.5), v3(cx+0.66, cy, 0.5), 0.07, 0.07, 6, c.PC)
	m.Glow(glow, v3(cx+0.525, cy-0.4, 0.2), v3(cx+0.525, cy-0.15, 0.2), v3(cx+0.525, cy-0.15, 0.4), v3(cx+0.525, cy-0.4, 0.4))
	m.Rod(v3(cx-0.05, cy-0.3, 0.78), v3(cx-0.05, cy-0.3, 1.25), 0.02, 0.012, 4, met)
	k := len(m.cur.F)
	m.Sphere(cx-0.05, cy-0.3, 1.28, 0.06, 8, glow)
	g6GlowFrom(m, k, 0.9)
}

func g9PowerMesh(m *Mesh, c *SFBCtx) bool {
	switch c.F.Key {
	case "ironcohort", "guard", "eltha", "krasia":
		g9ThermoPlasma(m, c, false)
	case "capasia":
		g9SolarTower(m, c)
	case "velokia":
		g9CombustionPlant(m, c)
	case "eva":
		g9ImperialReactor(m, c)
	default:
		return false
	}
	return true
}

func g9ThermoPlasma(m *Mesh, c *SFBCtx, chaos bool) {
	s := c.S
	cx, cy := s/2, s/2
	g := 1 + 0.05*float64(c.Age)
	W := WorldFrame()
	body, sec, dark, met := c.Main, c.Sec, c.Dark, c.Metal
	glow := hexc(0x9fe0ff).Mix(c.Glow, 0.25)
	trim := met
	if chaos {
		glow = hexc(0xff5a30)
		trim = c.Acc.Mix(hexc(0xc8a050), 0.6)
	}
	m.Begin(1)
	m.SetMat(MatCut)
	m.BevelBox(W.At(cx, cy, 0.06), s*0.48, s*0.46, 0.06, 0.02, dark.Scale(1.2), dark.Scale(1.35))
	m.BevelBox(W.At(cx, cy, 0.15), s*0.42, s*0.4, 0.04, 0.015, dark.Scale(1.05), dark.Scale(1.2))
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cx+0.12, cy, 0.42), 0.52, 0.5, 0.24, 0.03, body.Scale(0.92), body)
	m.BevelBox(W.At(cx+0.12, cy, 0.7), 0.42, 0.4, 0.05, 0.02, met.Scale(0.8), met.Scale(0.95))
	for _, sd := range []float64{-1, 1} {
		yw := cy + sd*0.505
		for i := 0; i < 3; i++ {
			x := cx - 0.18 + 0.3*float64(i)
			m.Glow(glow.Scale(0.75), v3(x-0.05, yw, 0.28), v3(x+0.05, yw, 0.28), v3(x+0.05, yw, 0.5), v3(x, yw, 0.56), v3(x-0.05, yw, 0.5))
		}
		m.BevelBox(W.At(cx+0.12, cy+sd*0.5, 0.62), 0.5, 0.012, 0.025, 0.006, sec, sec)
	}
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		x, y := cx+0.12+q[0]*0.52, cy+q[1]*0.5
		m.BevelBox(W.At(x, y, 0.36), 0.07, 0.07, 0.2, 0.012, body.Scale(0.85), body)
		if chaos {
			m.Cone(x, y, 0.56, 0.32, 0.05, 4, trim)
		} else {
			m.Cone(x, y, 0.56, 0.2, 0.065, 4, dark)
		}
	}
	m.Torus(v3(cx+0.645, cy, 0.42), v3(1, 0, 0), 0.17, 0.03, 14, 5, trim)
	k := len(m.cur.F)
	m.LatheAxis(v3(cx+0.62, cy, 0.42), v3(1, 0, 0), 0.03, [][2]float64{{0, 0.16}, {1, 0.15}}, 14, glow, true)
	g6GlowFrom(m, k, 0)
	m.SetMat(MatCloth)
	m.Face(c.PC, v3(cx+0.646, cy-0.1, 0.7), v3(cx+0.646, cy+0.1, 0.7), v3(cx+0.646, cy+0.1, 0.62), v3(cx+0.646, cy, 0.6), v3(cx+0.646, cy-0.1, 0.62))
	m.SetMat(MatPaint)
	m.Begin(2)
	for i, y := range []float64{cy - 0.38, cy + 0.38} {
		x := cx - 0.48
		h := (1.15 + 0.15*float64(i)) * g
		m.Lathe(x, y, 0.18, h, [][2]float64{{0, 0.24}, {0.45, 0.16}, {0.85, 0.17}, {1, 0.2}}, 12, body.Scale(0.95), false)
		m.Torus(v3(x, y, 0.18+h*0.35), v3(0, 0, 1), 0.185, 0.025, 12, 5, trim)
		k := len(m.cur.F)
		m.Lathe(x, y, 0.18+h*0.88, h*0.08, [][2]float64{{0, 0.175}, {1, 0.19}}, 12, glow, false)
		g6GlowFrom(m, k, 0)
		m.Torus(v3(x, y, 0.18+h), v3(0, 0, 1), 0.2, 0.03, 12, 5, dark)
		if chaos {
			for j := 0; j < 5; j++ {
				a := float64(j) * 2 * math.Pi / 5
				m.Cone(x+math.Cos(a)*0.2, y+math.Sin(a)*0.2, 0.18+h, 0.22, 0.03, 4, trim)
			}
		}
		m.Rod(v3(x+0.18, y, 0.5), v3(cx-0.25, y*0.6+cy*0.4, 0.55), 0.045, 0.045, 6, met)
	}
	m.Rod(v3(cx+0.12, cy, 0.75), v3(cx+0.12, cy, 1.05*g), 0.05, 0.035, 6, met)
	m.GlowDot(glow, v3(cx+0.12, cy, 1.08*g), 0.045)
}

func g9SolarTower(m *Mesh, c *SFBCtx) {
	s := c.S
	cx, cy := s/2, s/2
	g := 1 + 0.05*float64(c.Age)
	W := WorldFrame()
	body, sec, dark, met := c.Main, c.Sec, c.Dark, c.Metal
	mirror := hexc(0x6a9ac8).Mix(c.Glow, 0.15)
	hot := hexc(0xffe090)
	m.Begin(1)
	m.SetMat(MatFerro)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.94, s*0.94, s*0.28), 0, 0.09, 0.03, dark.Scale(1.15), dark.Scale(1.3))
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(0.62, 0.62, 0.16), 0.09, 0.36, 0.02, body, body.Scale(1.08))
	m.Lathe(cx, cy, 0.3, 0.05, [][2]float64{{0, 0.33}, {1, 0.33}}, 8, c.PC, false)
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		dx, dy := math.Cos(a), math.Sin(a)
		px, py := cx+dx*0.66, cy+dy*0.66
		m.Rod(v3(px, py, 0.09), v3(px, py, 0.34), 0.025, 0.02, 5, met)
		ctr := v3(px, py, 0.4)
		ux := v3(-dy, dx, 0).Mul(0.25)
		uy := v3(-dx*0.7, -dy*0.7, 0.7).Mul(0.18)
		p0, p1, p2, p3 := ctr.Sub(ux).Sub(uy), ctr.Add(ux).Sub(uy), ctr.Add(ux).Add(uy), ctr.Sub(ux).Add(uy)
		m.SetMat(MatGlass)
		m.Face(mirror, p0, p1, p2, p3)
		m.Face(dark, p0, p3, p2, p1)
		m.SetMat(MatPaint)
		for _, e := range [][2]V3{{p0, p1}, {p1, p2}, {p2, p3}, {p3, p0}} {
			m.Rod(e[0], e[1], 0.014, 0.014, 4, sec)
		}
	}
	m.Begin(2)
	zt := 1.55 * g
	m.Lathe(cx, cy, 0.36, zt-0.36, [][2]float64{{0, 0.17}, {0.3, 0.12}, {1, 0.1}}, 10, sec.Scale(1.05), false)
	for _, z := range []float64{0.75, 1.1} {
		m.Torus(v3(cx, cy, z*g), v3(0, 0, 1), 0.125, 0.018, 10, 4, met)
	}
	k := len(m.cur.F)
	m.Lathe(cx, cy, zt, 0.22, [][2]float64{{0, 0.16}, {0.5, 0.18}, {1, 0.16}}, 12, hot, false)
	g6GlowFrom(m, k, 0)
	m.Lathe(cx, cy, zt+0.22, 0.08, [][2]float64{{0, 0.2}, {1, 0.06}}, 12, body, true)
	m.Rod(v3(cx, cy, zt+0.3), v3(cx, cy, zt+0.5), 0.015, 0.008, 4, met)
}

func g9CombustionPlant(m *Mesh, c *SFBCtx) {
	s := c.S
	cx, cy := s/2, s/2
	g := 1 + 0.05*float64(c.Age)
	W := WorldFrame()
	body, sec, dark, met := c.Main, c.Sec, c.Dark, c.Metal
	fire := hexc(0xff7a30)
	m.Begin(1)
	m.SetMat(MatFerro)
	m.BevelBox(W.At(cx, cy, 0.05), s*0.47, s*0.45, 0.05, 0.02, dark.Scale(1.1), dark.Scale(1.25))
	m.SetMat(MatPanel)
	m.BevelBox(W.At(cx+0.1, cy, 0.34), 0.6, 0.6, 0.24, 0.04, body, body.Scale(1.1))
	m.BevelBox(W.At(cx+0.1, cy, 0.62), 0.5, 0.5, 0.04, 0.02, sec, sec.Scale(1.1))
	for _, y := range []float64{cy - 0.25, cy + 0.25} {
		m.Glow(fire, v3(cx+0.705, y-0.13, 0.18), v3(cx+0.705, y+0.13, 0.18), v3(cx+0.705, y+0.13, 0.4), v3(cx+0.705, y-0.13, 0.4))
	}
	m.BevelBox(W.At(cx+0.72, cy, 0.5), 0.02, 0.4, 0.04, 0.01, c.PC, c.PC)
	m.Begin(2)
	m.SetMat(MatPaint)
	for i, q := range [][2]float64{{-0.42, -0.44}, {-0.5, 0.05}, {-0.42, 0.52}} {
		h := (1.05 + 0.18*float64(i%2)) * g
		x, y := cx+q[0], cy+q[1]
		m.Lathe(x, y, 0.1, h, [][2]float64{{0, 0.19}, {0.9, 0.15}, {1, 0.17}}, 10, dark.Scale(1.2), false)
		m.Torus(v3(x, y, 0.1+h*0.5), v3(0, 0, 1), 0.165, 0.02, 10, 4, met)
		k := len(m.cur.F)
		m.Lathe(x, y, 0.1+h-0.06, 0.06, [][2]float64{{0, 0.165}, {1, 0.17}}, 10, fire, false)
		g6GlowFrom(m, k, 0)
	}
	m.Rod(v3(cx-0.3, cy-0.4, 0.5), v3(cx-0.3, cy+0.5, 0.5), 0.05, 0.05, 6, met)
}

func g9ImperialReactor(m *Mesh, c *SFBCtx) {
	s := c.S
	cx, cy := s/2, s/2
	g := 1 + 0.05*float64(c.Age)
	W := WorldFrame()
	body, sec, dark := c.Main, c.Sec, c.Dark
	gold := hexc(0xd8b050).Mix(c.Acc, 0.2)
	glow := hexc(0xffd890)
	m.Begin(1)
	m.SetMat(MatMarble)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.94, s*0.94, s*0.3), 0, 0.08, 0.02, dark.Scale(1.3), dark.Scale(1.45))
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(s*0.78, s*0.78, s*0.24), 0.08, 0.17, 0.02, body.Scale(0.95), body)
	m.Begin(2)
	m.SetMat(MatPaint)
	for i := 0; i < 8; i++ {
		a := float64(i)*math.Pi/4 + math.Pi/8
		x, y := cx+math.Cos(a)*0.62, cy+math.Sin(a)*0.62
		m.Lathe(x, y, 0.17, 0.5*g, [][2]float64{{0, 0.06}, {0.1, 0.045}, {0.9, 0.045}, {1, 0.065}}, 8, body.Scale(1.05), false)
	}
	m.Lathe(cx, cy, 0.17+0.5*g, 0.07, [][2]float64{{0, 0.72}, {1, 0.7}}, 16, sec, true)
	k := len(m.cur.F)
	m.Lathe(cx, cy, 0.17, 0.5*g, [][2]float64{{0, 0.36}, {1, 0.34}}, 12, glow, false)
	g6GlowFrom(m, k, 0)
	m.Begin(3)
	zt := 0.24 + 0.5*g
	m.SetMat(MatMetal)
	m.Dome(cx, cy, zt, 0.62, 0.5, 18, gold)
	m.SetMat(MatPaint)
	m.Lathe(cx, cy, zt, 0.05, [][2]float64{{0, 0.66}, {1, 0.655}}, 18, c.PC, false)
	m.Rod(v3(cx, cy, zt+0.48), v3(cx, cy, zt+0.85), 0.03, 0.01, 6, gold)
	m.GlowDot(glow, v3(cx, cy, zt+0.88), 0.04)
}

func snBuilding(m *Mesh, k BKind, c *SFBCtx) bool {
	m.ZBuf = true
	m.Begin(0)
	m.SetMat(MatPaint)
	s := c.S
	main, sec := c.Main, c.Sec
	if gdmBuilding(gdmNewB(m, c), k) {
		lo, hi := meshBounds(m)
		fit := 1.0
		if e := math.Max(math.Max(-lo.X, hi.X), math.Max(-lo.Y, hi.Y)); e > 0.5 {
			fit = 0.5 / e
		}
		s *= fit
		off := 0.5 / fit
		m.Transform(func(p V3) V3 {
			return v3((p.X+off)*s, (p.Y+off)*s, p.Z*s)
		})
		return true
	}
	snBox(m, 0, 0, 0.025, 0.48, 0.48, 0.025, c.Dark)
	if k == BWonder {
		snMonument(m, c)
	} else {
		switch k {
		case BWall, BPalisade, BGate, BPalGate:
			snBox(m, 0, 0, 0.26, 0.48, 0.12, 0.23, main)
			for _, q := range []float64{-0.4, 0.4} {
				snBox(m, q, 0, 0.33, 0.07, 0.17, 0.3, sec)
			}
			if k == BGate || k == BPalGate {
				snBox(m, 0, 0.12, 0.24, 0.24, 0.01, 0.18, c.PC)
			}
		case BFarm, BPasture, BFishTrap:
			for i := 0; i < 5; i++ {
				y := -0.32 + float64(i)*0.16
				snBox(m, 0, y, 0.07, 0.4, 0.065, 0.025, sec)
				for j := 0; j < 6; j++ {
					m.Dome(-0.32+float64(j)*0.13, y, 0.09, 0.035, 0.055, 6, hexc(0x718f57))
				}
			}
		case BHouse:
			for _, q := range []float64{-0.23, 0.23} {
				snBox(m, q, 0, 0.2, 0.18, 0.32, 0.16, main)
				snBuildingWindows(m, q, 0.325, 0.23, 0.29, c)
				snBox(m, q, -0.1, 0.39, 0.13, 0.14, 0.03, sec)
			}
		case BMill, BNursery:
			snBox(m, -0.25, 0, 0.16, 0.14, 0.33, 0.11, main)
			for _, q := range []float64{-0.22, 0.22} {
				m.Cylinder(0.15, q, 0.06, 0.31, 0.14, 12, sec)
				m.Dome(0.15, q, 0.37, 0.14, 0.08, 12, main)
				snBox(m, 0.15, q, 0.49, 0.045, 0.045, 0.04, c.Metal)
			}
			snBox(m, -0.02, 0, 0.12, 0.29, 0.065, 0.025, c.Metal)
			if k == BNursery {
				m.Dome(-0.25, 0, 0.27, 0.13, 0.21, 12, c.Glow)
			}
		case BPowerGen, BRANuclear:
			m.Cylinder(0, 0, 0.08, 0.28, 0.23, 12, sec)
			m.Dome(0, 0, 0.36, 0.23, 0.17, 12, main)
			m.Torus(v3(0, 0, 0.31), v3(0, 0, 1), 0.24, 0.025, 16, 6, c.Glow)
			for _, q := range []float64{-0.31, 0.31} {
				snBox(m, q, 0, 0.21, 0.07, 0.2, 0.16, sec)
				m.Cylinder(q, 0.16, 0.36, 0.2, 0.035, 8, c.Metal)
			}
		case BShieldGen:
			snBox(m, 0, 0, 0.15, 0.23, 0.23, 0.1, sec)
			m.Cylinder(0, 0, 0.25, 0.3, 0.055, 10, c.Metal)
			m.Torus(v3(0, 0, 0.54), v3(1, 0, 0), 0.19, 0.035, 18, 6, main)
			m.GlowDot(c.Glow, v3(0, 0, 0.54), 0.08)
			for _, q := range []float64{-0.33, 0.33} {
				snBox(m, q, 0, 0.13, 0.07, 0.16, 0.08, main)
			}
		case BTower:
			snBox(m, 0, 0, 0.1, 0.25, 0.25, 0.06, main)
			snBox(m, 0, 0, 0.35, 0.1, 0.1, 0.23, sec)
			snBox(m, 0, 0, 0.61, 0.22, 0.2, 0.1, main)
			snBuildingWindows(m, 0, 0.207, 0.63, 0.38, c)
			snRadar(m, -0.05, 0, 0.78, 0.11, c)
			m.Rod(v3(0.18, 0, 0.57), v3(0.4, 0, 0.59), 0.018, 0.012, 6, c.Metal)
		case BDefInf, BDefVeh, BDefAir, BBombard:
			snBox(m, 0, 0, 0.14, 0.29, 0.29, 0.1, main)
			m.Cylinder(0, 0, 0.24, 0.09, 0.19, 12, c.Metal)
			snBox(m, 0, 0, 0.4, 0.17, 0.17, 0.1, sec)
			switch k {
			case BDefAir:
				for _, q := range []float64{-0.19, 0.19} {
					m.BevelBox(WorldFrame().At(0, q, 0.54).Pitch(0.4), 0.2, 0.09, 0.07, 0.015, main, main.Scale(1.1))
					for i := 0; i < 3; i++ {
						snPanel(m, v3(0.2, q, 0.53+float64(i)*0.035), c.Dark)
					}
				}
			case BDefInf:
				for i := 0; i < 4; i++ {
					a := float64(i) * math.Pi / 2
					y, z := 0.035*math.Cos(a), 0.41+0.035*math.Sin(a)
					m.Rod(v3(0.13, y, z), v3(0.43, y, z), 0.013, 0.013, 6, c.Metal)
				}
				m.Rod(v3(-0.04, -0.24, 0.4), v3(-0.04, -0.15, 0.4), 0.09, 0.09, 10, main)
			case BDefVeh:
				snBox(m, 0.18, 0, 0.47, 0.29, 0.055, 0.045, c.Metal)
				for _, q := range []float64{-0.12, 0.12} {
					snBox(m, -0.09, q, 0.45, 0.12, 0.055, 0.09, main)
					snBox(m, 0.05, q, 0.45, 0.015, 0.045, 0.06, c.Glow)
				}
			case BBombard:
				for _, q := range []float64{-0.1, 0.1} {
					m.Rod(v3(-0.1, q, 0.44), v3(0.43, q, 0.72), 0.05, 0.035, 10, c.Metal)
					snBox(m, -0.21, q, 0.43, 0.08, 0.075, 0.13, main)
				}
			}
		case BLumber, BMining, BMarket, BCaravanserai, BFeitoria:
			snBox(m, -0.23, 0, 0.23, 0.18, 0.35, 0.18, main)
			snBuildingWindows(m, -0.23, 0.356, 0.26, 0.3, c)
			for i := 0; i < 3; i++ {
				for j := 0; j < 2; j++ {
					snBox(m, 0.1+float64(j)*0.2, -0.3+float64(i)*0.25, 0.11, 0.08, 0.1, 0.06, sec)
				}
			}
			snBox(m, 0.18, 0, 0.42, 0.25, 0.025, 0.025, c.Metal)
			for _, q := range []float64{-0.38, 0.38} {
				snBox(m, 0.18, q, 0.25, 0.025, 0.025, 0.2, c.Metal)
			}
			switch k {
			case BLumber:
				for _, q := range []float64{-0.18, 0.18} {
					m.Rod(v3(-0.36, q, 0.48), v3(-0.08, q, 0.48), 0.07, 0.07, 10, sec)
				}
			case BMining:
				m.Cylinder(-0.22, -0.14, 0.41, 0.18, 0.12, 10, sec)
				m.Cylinder(-0.22, -0.14, 0.59, 0.18, 0.055, 8, c.Metal)
				m.Cylinder(-0.22, 0.19, 0.41, 0.25, 0.07, 8, sec)
			case BMarket:
				snBox(m, 0.16, 0, 0.61, 0.28, 0.035, 0.035, main)
				m.Rod(v3(0.18, 0, 0.42), v3(0.18, 0, 0.61), 0.024, 0.024, 6, c.Metal)
				m.Rod(v3(0.38, 0, 0.61), v3(0.38, 0, 0.29), 0.008, 0.008, 6, c.Metal)
			case BCaravanserai:
				snRadar(m, -0.22, 0, 0.55, 0.14, c)
			case BFeitoria:
				m.Cylinder(-0.23, 0, 0.41, 0.28, 0.13, 12, main)
				m.Torus(v3(-0.23, 0, 0.6), v3(0, 0, 1), 0.17, 0.025, 14, 6, c.Metal)
			}
		case BDock:
			for _, q := range []float64{-0.35, 0.35} {
				snBox(m, 0, q, 0.09, 0.45, 0.09, 0.055, main)
			}
			snBox(m, -0.25, 0, 0.24, 0.2, 0.25, 0.2, main)
			snBox(m, 0.1, -0.34, 0.51, 0.31, 0.025, 0.025, c.Metal)
			snBox(m, -0.2, -0.34, 0.3, 0.025, 0.025, 0.2, c.Metal)
		case BAirbase:
			snBox(m, -0.25, 0, 0.22, 0.2, 0.39, 0.18, main)
			snBox(m, 0.21, 0, 0.07, 0.23, 0.38, 0.02, sec)
			for i := 0; i < 6; i++ {
				snBox(m, 0.02+float64(i)*0.07, 0, 0.095, 0.018, 0.02, 0.005, c.Glow)
			}
			snBox(m, -0.26, 0.2, 0.52, 0.08, 0.09, 0.15, sec)
			snBuildingWindows(m, -0.26, 0.295, 0.57, 0.14, c)
		case BTownCenter:
			snBox(m, 0, 0, 0.22, 0.26, 0.3, 0.17, main)
			snBox(m, 0, 0, 0.47, 0.16, 0.18, 0.13, sec)
			snBuildingWindows(m, 0, 0.185, 0.5, 0.27, c)
			for _, q := range []float64{-0.34, 0.34} {
				snBox(m, q, 0, 0.2, 0.1, 0.33, 0.15, main)
				snBox(m, q, -0.2, 0.42, 0.07, 0.08, 0.1, sec)
				snBox(m, q, 0.2, 0.42, 0.07, 0.08, 0.1, sec)
			}
			snRadar(m, 0, 0, 0.64, 0.12, c)
		case BCastle, BKrepost:
			snBox(m, 0, 0, 0.2, 0.41, 0.35, 0.15, main)
			snBox(m, 0.42, 0, 0.16, 0.015, 0.18, 0.11, c.Dark)
			snBox(m, -0.2, 0, 0.45, 0.18, 0.22, 0.1, sec)
			snBuildingWindows(m, -0.2, 0.225, 0.47, 0.28, c)
			for _, q := range []float64{-0.28, 0.28} {
				snBox(m, 0.18, q, 0.39, 0.16, 0.13, 0.11, sec)
				m.Rod(v3(0.15, q, 0.5), v3(0.44, q, 0.55), 0.035, 0.026, 8, c.Metal)
			}
			if k == BKrepost {
				snRadar(m, -0.2, 0, 0.66, 0.12, c)
			}
		case BUniversity:
			snBox(m, 0, -0.1, 0.2, 0.35, 0.26, 0.15, main)
			snBuildingWindows(m, 0, 0.166, 0.25, 0.6, c)
			m.Cylinder(-0.2, 0.25, 0.05, 0.36, 0.11, 10, sec)
			m.Dome(-0.2, 0.25, 0.41, 0.11, 0.12, 10, main)
			snRadar(m, 0.21, 0.1, 0.43, 0.18, c)
		case BTech:
			snBox(m, 0, 0, 0.13, 0.34, 0.29, 0.08, main)
			m.Cylinder(0, 0, 0.2, 0.33, 0.14, 12, sec)
			m.Torus(v3(0, 0, 0.47), v3(0, 0, 1), 0.19, 0.035, 16, 6, c.Metal)
			m.Dome(0, 0, 0.54, 0.14, 0.13, 12, c.Glow)
			for _, q := range []float64{-0.29, 0.29} {
				m.Cylinder(q, -0.1, 0.2, 0.3, 0.075, 10, main)
				m.Rod(v3(q, -0.1, 0.34), v3(0, 0, 0.34), 0.04, 0.04, 8, c.Metal)
			}
		case BMonastery:
			snBox(m, -0.13, 0, 0.25, 0.25, 0.33, 0.2, main)
			snBox(m, 0.125, 0, 0.23, 0.008, 0.24, 0.16, c.Dark)
			snBox(m, 0.29, 0, 0.07, 0.15, 0.3, 0.025, sec)
			for _, q := range []float64{-0.24, 0.24} {
				m.Rod(v3(-0.13, q, 0.44), v3(-0.13, q, 0.61), 0.018, 0.01, 7, c.Metal)
				m.Torus(v3(-0.13, q, 0.66), v3(1, 0, 0), 0.1, 0.02, 12, 5, sec)
			}
		case BRAVacuum:
			snBox(m, 0, 0, 0.2, 0.35, 0.34, 0.15, main)
			m.Rod(v3(-0.25, 0, 0.35), v3(0.32, 0, 0.63), 0.11, 0.08, 12, c.Metal)
			for _, q := range []float64{-0.25, 0.25} {
				m.Cylinder(-0.2, q, 0.3, 0.24, 0.08, 10, sec)
			}
		default:
			snBox(m, 0, 0, 0.23, 0.37, 0.32, 0.18, main)
			snBox(m, 0.38, 0, 0.19, 0.01, 0.22, 0.13, c.Dark)
			for i := 0; i < 4; i++ {
				snBox(m, 0.396, -0.17+float64(i)*0.115, 0.2, 0.007, 0.035, 0.11, sec)
			}
			for _, q := range []float64{-0.34, 0.34} {
				snBox(m, -0.15, q, 0.3, 0.23, 0.035, 0.25, sec)
			}
			snBox(m, -0.15, 0, 0.55, 0.26, 0.4, 0.025, sec)
			snBox(m, -0.15, 0, 0.5, 0.07, 0.045, 0.04, c.Metal)
			if k == BSiege {
				for _, q := range []float64{-0.16, 0.16} {
					m.Rod(v3(-0.2, q, 0.43), v3(0.3, q, 0.47), 0.025, 0.018, 8, c.Metal)
				}
			}
			switch k {
			case BBarracks:
				snBox(m, -0.15, 0, 0.73, 0.19, 0.22, 0.16, main)
				snBuildingWindows(m, -0.15, 0.228, 0.77, 0.31, c)
			case BStable:
				for _, q := range []float64{-0.39, 0.39} {
					snBox(m, 0.25, q, 0.39, 0.035, 0.035, 0.34, c.Metal)
				}
				snBox(m, 0.25, 0, 0.75, 0.06, 0.43, 0.05, main)
				m.Rod(v3(0.25, 0.05, 0.71), v3(0.25, 0.05, 0.42), 0.01, 0.01, 6, c.Metal)
			case BBlacksmith:
				for _, q := range []float64{-0.21, 0.21} {
					m.Cylinder(-0.15, q, 0.57, 0.27, 0.06, 10, c.Metal)
					m.Cylinder(-0.15, q, 0.82, 0.04, 0.085, 10, sec)
				}
				snBox(m, 0.2, 0, 0.52, 0.11, 0.18, 0.08, c.Metal)
			case BArchery:
				for _, q := range []float64{-0.17, 0.17} {
					m.BevelBox(WorldFrame().At(-0.13, q, 0.66).Pitch(0.35), 0.24, 0.09, 0.065, 0.015, main, main.Scale(1.1))
				}
			case BSpecA:
				m.Dome(-0.15, 0, 0.57, 0.2, 0.23, 12, main)
				snRadar(m, 0.24, -0.18, 0.68, 0.12, c)
			case BSpecB:
				for i := 0; i < 4; i++ {
					snBox(m, -0.3+float64(i)*0.17, 0, 0.65, 0.035, 0.35, 0.1, main)
				}
			}
		}
	}
	if k != BWonder && k != BFarm && k != BWall && k != BGate {
		snBox(m, 0.35, -0.35, 0.09, 0.055, 0.055, 0.035, c.PC)
		if c.F.Key == "sn_rebels" {
			for _, q := range []float64{-0.36, 0.36} {
				snBox(m, q, -0.3, 0.07, 0.04, 0.04, 0.025, main)
				m.Rod(v3(q, -0.3, 0.08), v3(q, -0.3, 0.52), 0.025, 0.002, 5, sec)
			}
		}
		if c.F.Key == "sn_council" {
			snBox(m, 0.36, 0.32, 0.1, 0.03, 0.03, 0.055, sec)
			m.GlowDot(c.Glow, v3(0.36, 0.32, 0.16), 0.045)
		}
	}
	m.Transform(func(p V3) V3 {
		return v3((p.X+0.5)*s, (p.Y+0.5)*s, p.Z*s)
	})
	return true
}

func snBuildingWindows(m *Mesh, x, y, z, width float64, c *SFBCtx) {
	n := int(width / 0.065)
	for i := 0; i < n; i++ {
		snBox(m, x-width/2+(float64(i)+0.5)*width/float64(n), y, z, width/float64(n)*0.34, 0.006, 0.018, c.Glow.Scale(0.7))
	}
}

func snRadar(m *Mesh, x, y, z, r float64, c *SFBCtx) {
	m.Rod(v3(x, y, z-0.12), v3(x, y, z), 0.018, 0.012, 7, c.Metal)
	m.Torus(v3(x, y, z+r*0.45), v3(1, 0, 0.5), r, 0.012, 14, 4, c.Metal)
	for i := 0; i < 4; i++ {
		a := float64(i) * math.Pi / 2
		m.Rod(v3(x, y, z+r*0.45), v3(x, y+r*math.Cos(a), z+r*0.45+r*math.Sin(a)), 0.006, 0.006, 5, c.Metal)
	}
}

func snMonument(m *Mesh, c *SFBCtx) {
	switch c.F.Key {
	case "sn_league":
		rock := hexc(0x7b8273)
		snBox(m, 0, -0.08, 0.23, 0.43, 0.35, 0.2, rock)
		for i := 0; i < 5; i++ {
			x := -0.34 + float64(i)*0.17
			snBox(m, x, 0.27, 0.14, 0.069, 0.07, 0.1, c.Dark)
			snBox(m, x, 0.34, 0.25, 0.08, 0.018, 0.025, c.Main)
		}
		snBox(m, 0, -0.07, 0.52, 0.23, 0.23, 0.1, c.Main)
		snBox(m, 0, -0.07, 0.66, 0.14, 0.15, 0.05, c.Sec)
		snRadar(m, 0, -0.07, 0.8, 0.13, c)
		for _, q := range []float64{-0.33, 0.33} {
			m.Cylinder(q, -0.28, 0.4, 0.15, 0.08, 10, c.Main)
			m.Dome(q, -0.28, 0.55, 0.08, 0.07, 10, c.Sec)
		}
	case "sn_rebels":
		col := hexc(0xbac0b0)
		snBox(m, 0, 0, 0.17, 0.41, 0.27, 0.12, col)
		snBox(m, 0, -0.04, 0.39, 0.2, 0.2, 0.16, col)
		snBox(m, 0, -0.04, 0.61, 0.12, 0.14, 0.09, c.Sec)
		m.Rod(v3(0, -0.04, 0.7), v3(0, -0.04, 0.92), 0.075, 0.012, 4, col)
		for _, s := range []float64{-1, 1} {
			m.BevelBox(WorldFrame().At(s*0.3, -0.05, 0.44).Pitch(-s*0.25), 0.09, 0.17, 0.25, 0.015, col, col.Scale(1.1))
			m.Rod(v3(s*0.32, -0.05, 0.68), v3(s*0.42, -0.05, 0.88), 0.055, 0.001, 4, col)
			snBuildingWindows(m, s*0.29, 0.13, 0.39, 0.14, c)
		}
		for i := 0; i < 6; i++ {
			snBox(m, 0, 0.29+float64(i)*0.025, 0.12-float64(i)*0.015, 0.19, 0.018, 0.015, col)
		}
	}
}

func snWall(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
	return sgdmWall(f, pc, mask, fort)
}

func snGate(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
	return sgdmGate(f, pc, axis, open, fort)
}

func gdmWallPost(m *Mesh, f *SFFaction, x, y, h, r float64) {
	p := f.Pal
	switch f.Key {
	case "sn_rebels":
		m.LatheAxis(v3(x, y, 0), v3(0, 0, 1), h+0.1, [][2]float64{{0, r * 1.15}, {0.15, r}, {0.85, r}, {0.92, r * 1.2}, {1, r * 0.8}}, 8, p.Sec, true)
		m.LatheAxis(v3(x, y, h+0.1), v3(0, 0, 1), 0.3, [][2]float64{{0, r * 0.4}, {1, 0.002}}, 4, p.Main.Scale(1.15), true)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			m.LatheAxis(v3(x+r*0.8*math.Cos(a), y+r*0.8*math.Sin(a), h), v3(math.Cos(a), math.Sin(a), 1.2).Norm(), 0.16, [][2]float64{{0, r * 0.2}, {1, 0.002}}, 4, p.Main.Scale(1.15), true)
		}
		m.GlowDot(p.Glow, v3(x+r, y+r, h*0.7), 0.03)
	default:
		snBox(m, x, y, h/2+0.04, r, r, h/2+0.04, p.Sec)
		snBox(m, x, y, h+0.11, r*0.7, r*0.7, 0.03, p.Main)
		for i := 0; i < 4; i++ {
			col := hexc(0xe8c23a)
			if i%2 == 1 {
				col = hexc(0x23262b)
			}
			snBox(m, x-r*0.75+float64(i)*r*0.5, y+r+0.003, h*0.8, r*0.25, 0.004, 0.03, col)
			snBox(m, x+r+0.003, y-r*0.75+float64(i)*r*0.5, h*0.8, 0.004, r*0.25, 0.03, col)
		}
		m.GlowDot(hexc(0xfff0a0), v3(x, y, h+0.17), 0.03)
	}
}

func snBox(m *Mesh, x, y, z, hx, hy, hz float64, col RGB) {
	m.BevelBox(WorldFrame().At(x, y, z), hx, hy, hz, math.Min(0.025, hz/3), col, col.Scale(1.1))
}

func snPanel(m *Mesh, p V3, col RGB) {
	snBox(m, p.X, p.Y, p.Z, 0.012, 0.045, 0.018, col)
}

func gdmBortBld(b *gdmB, k BKind) bool {
	L, I := b.main, b.sec
	dk := b.main.Scale(0.6)
	sol := hexc(0x2c3a66)
	solT := hexc(0x4a66b0)
	up := v3(0, 0, 1)
	gl := b.glow.Scale(0.85)
	base := func() {
		b.ngon(0, 0, 0, 0.03, 0.5, 0.5, 6, 0, b.dark.Scale(1.5))
	}
	hex := func(x, y, z0, r, h float64, col RGB) {
		b.ngon(x, y, z0, h, r, r, 6, 0, col)
		b.ngon(x, y, z0+h*0.82, h*0.08, r*1.04, r*1.04, 6, 0, I)
		b.ngon(x, y, z0+h, h*0.12+0.01, r*0.8, r*0.55, 6, 0, col.Scale(1.08))
	}
	wing := func(p V3, a, l, w, tilt float64) {
		fr := WorldFrame().At(p.X, p.Y, p.Z).Yaw(a).Pitch(tilt)
		b.bevel(fr.At(l/2, 0, 0), l/2, w/2, 0.005, 0, sol, solT)
		for i := 1; i < 4; i++ {
			b.bevel(fr.At(l*float64(i)/4, 0, 0.001), 0.003, w/2, 0.006, 0, b.metal, b.metal)
		}
		b.bevel(fr.At(l/2, 0, 0.001), l/2, 0.003, 0.006, 0, b.metal, b.metal)
	}
	ring := func(c, ax V3, R, r float64) {
		b.m.Torus(c, ax, R, r, 12, 4, gl)
	}
	truss := func(a, c V3) {
		b.m.Rod(a, c, 0.008, 0.008, 3, b.metal)
		d := c.Sub(a)
		n := int(math.Max(2, d.Len()/0.07))
		for i := 0; i < n; i++ {
			p := a.Add(d.Mul((float64(i) + 0.5) / float64(n)))
			b.bevel(WorldFrame().At(p.X, p.Y, p.Z), 0.014, 0.014, 0.004, 0, b.metal, b.metal)
		}
	}
	hexWin := func(x, y, z, r float64) {
		for i := 0; i < 6; i++ {
			a := float64(i)*math.Pi/3 + math.Pi/6
			b.bevel(WorldFrame().At(x+r*0.87*math.Cos(a), y+r*0.87*math.Sin(a), z).Yaw(a), 0.004, r*0.3, 0.012, 0, b.win, b.win)
		}
	}
	switch k {
	case BTownCenter:
		base()
		hex(0, 0, 0.03, 0.3, 0.2, L)
		hexWin(0, 0, 0.13, 0.3)
		for i := 0; i < 3; i++ {
			a := float64(i)*2*math.Pi/3 + math.Pi/6
			cs, sn := math.Cos(a), math.Sin(a)
			hex(0.36*cs, 0.36*sn, 0.03, 0.12, 0.14, L.Scale(0.94))
			b.boxR(0.26*cs, 0.26*sn, 0.03, 0.08, 0.05, 0.1, a, dk)
			wing(v3(0.36*cs, 0.36*sn, 0.2), a+math.Pi, 0.18, 0.16, 0.5)
			b.lamp(0.36*cs, 0.36*sn, 0.2, 0.02, b.glow)
		}
		hex(0, 0, 0.25, 0.17, 0.14, I)
		hexWin(0, 0, 0.33, 0.17)
		b.stack(0, 0, 0.4, 6, 0, L, [2]float64{0, 0.07}, [2]float64{0.26, 0.04}, [2]float64{0.3, 0.07}, [2]float64{0.36, 0.07}, [2]float64{0.42, 0.01})
		ring(v3(0, 0, 0.62), up, 0.16, 0.012)
		for i := 0; i < 3; i++ {
			a := float64(i) * 2 * math.Pi / 3
			b.m.Rod(v3(0.05*math.Cos(a), 0.05*math.Sin(a), 0.62), v3(0.16*math.Cos(a), 0.16*math.Sin(a), 0.62), 0.005, 0.005, 4, b.metal)
		}
		b.lamp(0, 0, 0.84, 0.03, b.glow)
		b.doorX(0.262, 0, 0.03, 0.08, 0.12, I)
		b.teamBand(0, 0, 0.24, 0.2, 0.2)
		if b.age >= 2 {
			ring(v3(0, 0, 0.74), up, 0.1, 0.008)
		}
		b.teamFlag(0.3, -0.4, 0.03, 0.4)
	case BHouse:
		base()
		for i := 0; i < 7; i++ {
			x, y := 0.0, 0.0
			if i > 0 {
				a := float64(i-1) * math.Pi / 3
				x, y = 0.26*math.Cos(a), 0.26*math.Sin(a)
			}
			h := 0.14 + float64((i*5)%4)*0.06
			hex(x, y, 0.03, 0.145, h, []RGB{L, L.Scale(0.92), L.Scale(1.04)}[i%3])
			hexWin(x, y, 0.03+h*0.5, 0.145)
			if i%2 == 0 {
				b.ngon(x, y, 0.045+h*1.12, 0.03, 0.08, 0.03, 6, 0, hexc(0x9fd6c8))
			} else {
				b.lamp(x, y, 0.05+h*1.12, 0.016, b.glow)
			}
		}
		b.teamBand(0, 0, 0.06, 0.1, 0.1)
		b.teamFlag(0.42, 0.3, 0.03, 0.36)
	case BLumber:
		base()
		hex(-0.2, -0.12, 0.03, 0.22, 0.22, L)
		b.stack(-0.2, -0.12, 0.28, 6, 0, dk, [2]float64{0, 0.1}, [2]float64{0.14, 0.07}, [2]float64{0.16, 0.09})
		b.m.HDLimb(v3(0.12, 0.2, 0.03), v3(0.16, 0.22, 0.4), v3(1, 0, 0), 0.07, 0.07, 0.05, 0.05, 0.04, 0.04, 0.01, I)
		b.m.HDLimb(v3(0.16, 0.22, 0.4), v3(0.34, -0.04, 0.34), up, 0.045, 0.045, 0.035, 0.035, 0.03, 0.03, 0.008, L)
		for _, s := range []float64{-1, 1} {
			b.m.HDLimb(v3(0.34, -0.04, 0.34), v3(0.34+s*0.05, -0.1, 0.2), up, 0.02, 0.02, 0.016, 0.016, 0.006, 0.006, 0.004, b.metal)
		}
		b.lamp(0.16, 0.22, 0.42, 0.02, b.glow)
		for i := 0; i < 7; i++ {
			b.m.LatheAxis(v3(0.2+float64(i%4)*0.06-float64(i/4)*0.03+float64(i/4)*0.06, -0.42, 0.06+float64(i/4)*0.05), v3(0, 1, 0), 0.26, [][2]float64{{0, 0.03}, {1, 0.03}}, 6, hexc(0x2b2e33), true)
		}
		b.prof(-0.12, 0.04, dk, L, [2]float64{0.0, 0.1}, [2]float64{0.3, 0.04}, [2]float64{0.3, 0.07}, [2]float64{0.0, 0.14})
		b.doorY(0.071, -0.2, 0.03, 0.05, 0.09, I)
		hexWin(-0.2, -0.12, 0.16, 0.22)
		wing(v3(-0.2, -0.12, 0.44), 2.2, 0.2, 0.14, 0.4)
		ring(v3(-0.2, -0.12, 0.4), up, 0.13, 0.008)
		b.teamFlag(-0.4, 0.3, 0.03, 0.36)
	case BMining:
		base()
		b.ngon(0.16, 0.14, 0.03, 0.012, 0.22, 0.22, 6, 0, hexc(0x4a4038))
		for i := 0; i < 3; i++ {
			a := float64(i)*2*math.Pi/3 + 0.5
			truss(v3(0.16+0.24*math.Cos(a), 0.14+0.24*math.Sin(a), 0.03), v3(0.16+0.1*math.Cos(a), 0.14+0.1*math.Sin(a), 0.5))
		}
		ring(v3(0.16, 0.14, 0.5), up, 0.1, 0.014)
		b.ngon(0.16, 0.14, 0.44, 0.1, 0.05, 0.05, 6, 0, I)
		b.m.LatheAxis(v3(0.16, 0.14, 0.44), v3(0, 0, -1), 0.36, [][2]float64{{0, 0.03}, {0.8, 0.024}, {1, 0.002}}, 6, b.metal, true)
		hex(-0.26, -0.2, 0.03, 0.18, 0.2, L)
		b.stack(-0.26, -0.2, 0.26, 6, 0, dk, [2]float64{0, 0.08}, [2]float64{0.3, 0.05}, [2]float64{0.32, 0.07})
		b.lamp(-0.26, -0.2, 0.6, 0.03, hexc(0xff9a4a))
		for i := 0; i < 4; i++ {
			b.ngon(-0.36+float64(i%2)*0.11, 0.26+float64(i/2)*0.1, 0.03, 0.07, 0.05, 0.05, 6, 0, []RGB{I, L, dk, I}[i])
			b.ngon(-0.36+float64(i%2)*0.11, 0.26+float64(i/2)*0.1, 0.1, 0.01, 0.04, 0.03, 6, 0, hexc(0x7a6a58))
		}
		b.pipe(v3(-0.1, -0.1, 0.12), v3(0.06, 0.04, 0.06), 0.016, b.metal)
		b.teamFlag(0.42, -0.36, 0.03, 0.36)
	case BMill:
		base()
		for i := 0; i < 7; i++ {
			x, y := -0.08, -0.06
			if i > 0 {
				a := float64(i-1) * math.Pi / 3
				x, y = -0.08+0.17*math.Cos(a), -0.06+0.17*math.Sin(a)
			}
			h := 0.3 + float64((i*3)%5)*0.04
			b.stack(x, y, 0.03, 6, 0, []RGB{L, L.Scale(0.93)}[i%2], [2]float64{0, 0.098}, [2]float64{h, 0.098}, [2]float64{h + 0.04, 0.05})
			b.ngon(x, y, 0.03+h*0.6, 0.02, 0.102, 0.102, 6, 0, I)
		}
		ring(v3(-0.08, -0.06, 0.2), up, 0.3, 0.008)
		b.box(0.34, 0.2, 0.03, 0.1, 0.14, 0.1, L)
		wing(v3(0.34, 0.2, 0.16), math.Pi/2, 0.14, 0.18, -0.3)
		b.doorX(0.441, 0.2, 0.03, 0.07, 0.08, I)
		b.pipe(v3(0.1, 0.0, 0.3), v3(0.3, 0.16, 0.13), 0.014, b.metal)
		b.teamFlag(0.42, -0.36, 0.03, 0.36)
	case BFarm, BPasture, BFishTrap:
		b.ngon(0, 0, 0, 0.02, 0.5, 0.5, 6, 0, b.dark.Scale(1.5))
		for i := 0; i < 7; i++ {
			x, y := 0.0, 0.0
			if i > 0 {
				a := float64(i-1) * math.Pi / 3
				x, y = 0.3*math.Cos(a), 0.3*math.Sin(a)
			}
			b.ngon(x, y, 0.02, 0.03, 0.165, 0.165, 6, 0, dk)
			b.ngon(x, y, 0.05, 0.012, 0.145, 0.145, 6, 0, hexc(0x4f7f8a))
			for j := 0; j < 6; j++ {
				a := float64(j) * math.Pi / 3
				b.ngon(x+0.08*math.Cos(a), y+0.08*math.Sin(a), 0.06, 0.03, 0.03, 0.012, 5, a, hexc(0x62a850))
			}
			b.ngon(x, y, 0.06, 0.04, 0.03, 0.01, 5, 0, hexc(0x7abf5a))
		}
		b.pipe(v3(0, 0, 0.05), v3(0, 0, 0.2), 0.01, b.metal)
		b.lamp(0, 0, 0.21, 0.02, b.glow)
	case BDock:
		for _, y := range []float64{-0.36, 0.36} {
			b.box(0, y, 0, 0.47, 0.09, 0.06, dk)
			for i := 0; i < 3; i++ {
				b.ngon(-0.3+float64(i)*0.3, y, 0.06, 0.05, 0.035, 0.03, 6, 0, I)
				b.lamp(-0.3+float64(i)*0.3, y, 0.12, 0.012, b.glow)
			}
		}
		b.box(-0.26, 0, 0, 0.2, 0.28, 0.06, dk)
		b.prof(0, 0.24, L, L, [2]float64{-0.44, 0.06}, [2]float64{-0.08, 0.06}, [2]float64{-0.08, 0.2}, [2]float64{-0.14, 0.27}, [2]float64{-0.4, 0.27}, [2]float64{-0.44, 0.2})
		b.bevel(WorldFrame().At(-0.078, 0, 0.14), 0.004, 0.18, 0.06, 0, b.dark, b.dark)
		for i := 0; i < 3; i++ {
			b.bevel(WorldFrame().At(-0.074, -0.12+float64(i)*0.12, 0.14), 0.004, 0.006, 0.06, 0, I, I)
		}
		wing(v3(-0.26, 0.24, 0.28), math.Pi/2, 0.16, 0.2, 0.3)
		wing(v3(-0.26, -0.24, 0.28), -math.Pi/2, 0.16, 0.2, 0.3)
		truss(v3(0.2, -0.36, 0.06), v3(0.2, -0.36, 0.44))
		truss(v3(0.2, -0.36, 0.44), v3(0.2, 0.1, 0.4))
		b.pipe(v3(0.2, 0.06, 0.4), v3(0.2, 0.06, 0.2), 0.004, b.metal)
		b.ngon(0.2, 0.06, 0.16, 0.04, 0.03, 0.03, 6, 0, I)
		b.teamFlag(-0.44, 0.44, 0.06, 0.36)
	case BBarracks:
		base()
		hex(-0.28, 0, 0.03, 0.2, 0.3, L)
		hexWin(-0.28, 0, 0.2, 0.2)
		b.ngon(0.14, 0, 0.03, 0.03, 0.24, 0.24, 6, 0, dk)
		b.m.Torus(v3(0.14, 0, 0.42), v3(1, 0, 0), 0.34, 0.03, 12, 4, I)
		ring(v3(0.17, 0, 0.42), v3(1, 0, 0), 0.34, 0.008)
		for _, s := range []float64{-1, 1} {
			truss(v3(0.14, s*0.3, 0.06), v3(0.14, s*0.12, 0.5))
			b.box(0.14, s*0.2, 0.06, 0.05, 0.03, 0.2, dk)
		}
		kh := hexc(0x8a9272)
		b.box(0.14, 0, 0.06, 0.05, 0.09, 0.2, dk)
		b.box(0.14, 0, 0.26, 0.06, 0.11, 0.15, kh)
		b.box(0.14, 0, 0.41, 0.05, 0.14, 0.05, kh.Scale(0.9))
		b.ngon(0.15, 0, 0.46, 0.07, 0.04, 0.03, 6, 0, kh)
		b.lamp(0.19, 0, 0.5, 0.012, hexc(0xe6bb69))
		b.winY(0.201, -0.4, -0.16, 0.2, 0.014, 3)
		b.teamBand(0.14, 0, 0.05, 0.16, 0.16)
		b.teamFlag(0.42, 0.36, 0.03, 0.36)
	case BStable:
		base()
		b.plan(0.03, 0.22, L, L.Scale(1.1), [2]float64{-0.44, 0}, [2]float64{-0.3, -0.3}, [2]float64{0.14, -0.3}, [2]float64{0.26, 0}, [2]float64{0.14, 0.3}, [2]float64{-0.3, 0.3})
		b.plan(0.18, 0.2, I, I, [2]float64{-0.46, 0}, [2]float64{-0.31, -0.32}, [2]float64{0.15, -0.32}, [2]float64{0.28, 0}, [2]float64{0.15, 0.32}, [2]float64{-0.31, 0.32})
		for i := 0; i < 4; i++ {
			wing(v3(-0.32+float64(i)*0.13, 0, 0.24), math.Pi/2*ternF(i%2 == 0, 1, -1), 0.26, 0.11, 0.35)
		}
		b.box(-0.08, 0, 0.22, 0.3, 0.02, 0.04, dk)
		for _, s := range []float64{-1, 1} {
			fr := WorldFrame().At(0.2, s*0.15, 0.11).Yaw(s * 1.19)
			b.bevel(fr, 0.004, 0.09, 0.07, 0, b.dark, b.dark)
			for i := 0; i < 3; i++ {
				b.bevel(fr.At(0.004, 0, -0.045+float64(i)*0.045), 0.003, 0.085, 0.014, 0, I, I)
			}
		}
		ring(v3(0.38, 0, 0.05), up, 0.08, 0.008)
		b.ngon(0.38, 0, 0.03, 0.014, 0.1, 0.1, 6, 0, dk)
		b.teamFlag(0.3, 0.42, 0.03, 0.36)
	case BBlacksmith:
		base()
		hex(-0.2, -0.14, 0.03, 0.2, 0.18, L)
		b.stack(-0.2, -0.14, 0.24, 6, 0, I, [2]float64{0, 0.12}, [2]float64{0.1, 0.09}, [2]float64{0.3, 0.06}, [2]float64{0.32, 0.08})
		b.lamp(-0.2, -0.14, 0.58, 0.03, b.glow)
		b.doorX(-0.026, -0.14, 0.03, 0.06, 0.1, I)
		b.box(0.26, 0.26, 0.03, 0.12, 0.05, 0.03, dk)
		for i := 0; i < 2; i++ {
			x := 0.2 + float64(i)*0.12
			b.ext(Frame{O: v3(x, 0.26, 0.06), X: v3(0, 1, 0), Y: v3(1, 0, 0), Z: up}, [][2]float64{{-0.03, 0}, {0.03, 0}, {0.03, 0.26}, {0, 0.36}, {-0.03, 0.26}}, -0.005, 0.005, 0, []RGB{gl, L}[i], gl)
			b.box(x, 0.26, 0.06, 0.012, 0.045, 0.02, I)
		}
		for i := 0; i < 3; i++ {
			b.bevel(WorldFrame().At(0.28, -0.36+float64(i)*0.07, 0.11).Roll(0.2), 0.035, 0.006, 0.08, 0, []RGB{L, I, L}[i], L)
		}
		b.m.HDLimb(v3(0.06, 0.1, 0.03), v3(0.08, 0.12, 0.3), v3(1, 0, 0), 0.05, 0.05, 0.04, 0.04, 0.03, 0.03, 0.008, I)
		b.m.HDLimb(v3(0.08, 0.12, 0.3), v3(0.2, 0.2, 0.22), up, 0.03, 0.03, 0.02, 0.02, 0.012, 0.012, 0.005, L)
		wing(v3(-0.2, 0.1, 0.2), math.Pi/2, 0.2, 0.2, 0.4)
		b.teamFlag(-0.44, 0.3, 0.03, 0.36)
	case BMarket:
		base()
		hex(-0.3, -0.2, 0.03, 0.14, 0.16, L)
		hexWin(-0.3, -0.2, 0.12, 0.14)
		b.ngon(0.2, 0.2, 0.03, 0.016, 0.2, 0.2, 6, 0, dk)
		ring(v3(0.2, 0.2, 0.06), up, 0.16, 0.01)
		cols := []RGB{I, hexc(0xc87848), L, hexc(0x58a888), dk, hexc(0xc8b048)}
		for i := 0; i < 9; i++ {
			x := 0.08 + float64(i%3)*0.11 + float64(i/3%2)*0.055
			y := -0.38 + float64(i/3)*0.095
			for j := 0; j <= (i*7)%3; j++ {
				b.ngon(x, y, 0.03+float64(j)*0.062, 0.058, 0.052, 0.052, 6, 0, cols[(i+j)%6])
			}
		}
		for _, s := range []float64{-1, 1} {
			truss(v3(-0.1, 0.2+s*0.24, 0.03), v3(-0.1, 0.2+s*0.24, 0.4))
		}
		truss(v3(-0.1, -0.06, 0.4), v3(-0.1, 0.46, 0.4))
		b.ngon(-0.1, 0.2, 0.3, 0.06, 0.03, 0.03, 6, 0, I)
		b.box(-0.34, 0.2, 0.03, 0.08, 0.1, 0.06, hexc(0xc87848))
		b.teamFlag(-0.44, -0.4, 0.03, 0.36)
	case BMonastery:
		base()
		b.ngon(0, 0, 0.03, 0.05, 0.3, 0.26, 6, 0, dk)
		b.m.Torus(v3(0, 0, 0.42), v3(0, 1, 0), 0.3, 0.028, 12, 4, L)
		ring(v3(0, 0.03, 0.42), v3(0, 1, 0), 0.3, 0.01)
		b.m.LatheAxis(v3(0, -0.1, 0.42), v3(0, 1, 0), 0.26, [][2]float64{{0, 0.03}, {0.2, 0.12}, {0.6, 0.1}, {1, 0.02}}, 6, I, true)
		b.lamp(0, 0.17, 0.42, 0.04, b.glow)
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			b.m.Rod(v3(0.1*math.Cos(a), 0, 0.42+0.1*math.Sin(a)), v3(0.29*math.Cos(a), 0, 0.42+0.29*math.Sin(a)), 0.006, 0.006, 4, b.metal)
		}
		for _, s := range []float64{-1, 1} {
			hex(s*0.36, -0.2, 0.03, 0.12, 0.14, L)
			b.doorY(-0.094, s*0.36, 0.03, 0.05, 0.09, I)
			wing(v3(s*0.36, -0.2, 0.2), -math.Pi/2, 0.16, 0.14, 0.5)
		}
		b.teamFlag(0.4, 0.36, 0.03, 0.36)
	case BUniversity:
		base()
		b.stack(-0.1, -0.1, 0.03, 6, 0, L, [2]float64{0, 0.2}, [2]float64{0.3, 0.17}, [2]float64{0.34, 0.2}, [2]float64{0.42, 0.2}, [2]float64{0.5, 0.1})
		hexWin(-0.1, -0.1, 0.41, 0.2)
		b.ngon(-0.1, -0.1, 0.2, 0.02, 0.19, 0.19, 6, 0, I)
		b.m.LatheAxis(v3(-0.1, -0.1, 0.52), v3(0.6, 0.3, 0.75).Norm(), 0.3, [][2]float64{{0, 0.06}, {0.8, 0.05}, {1, 0.06}}, 6, I, true)
		b.lamp(0.085, -0.008, 0.752, 0.03, b.glow)
		for i, p := range [][2]float64{{0.3, -0.2}, {0.26, 0.2}, {-0.14, 0.32}} {
			hex(p[0], p[1], 0.03, 0.12, 0.1+float64(i)*0.03, L.Scale(0.95))
			hexWin(p[0], p[1], 0.09, 0.12)
		}
		for i := 0; i < 5; i++ {
			a := float64(i)*2*math.Pi/5 + 0.3
			wing(v3(0.26+0.03*math.Cos(a), 0.2+0.03*math.Sin(a), 0.2), a, 0.12, 0.07, 0.6)
		}
		b.teamFlag(0.42, -0.4, 0.03, 0.36)
	case BSiege:
		base()
		hex(-0.28, -0.2, 0.03, 0.18, 0.2, L)
		b.doorX(-0.124, -0.2, 0.03, 0.07, 0.11, I)
		b.m.LatheAxis(v3(-0.36, 0.2, 0.22), v3(1, 0, 0.12).Norm(), 0.8, [][2]float64{{0, 0.05}, {0.2, 0.05}, {0.22, 0.035}, {0.9, 0.03}, {0.92, 0.045}, {1, 0.045}}, 6, I, true)
		b.lamp(0.44, 0.2, 0.316, 0.03, b.glow)
		for i, x := range []float64{-0.3, -0.04, 0.22} {
			truss(v3(x, 0.12, 0.03), v3(x, 0.2, 0.2+float64(i)*0.03))
			truss(v3(x, 0.28, 0.03), v3(x, 0.2, 0.2+float64(i)*0.03))
		}
		for _, s := range []float64{-1, 1} {
			wing(v3(-0.3, 0.2+s*0.05, 0.26), s*math.Pi/2, 0.2, 0.12, 0.7)
		}
		for i := 0; i < 4; i++ {
			b.ngon(0.2+float64(i%2)*0.1, -0.3+float64(i/2)*0.1, 0.03, 0.08, 0.04, 0.04, 6, 0, []RGB{dk, I}[i%2])
		}
		b.teamFlag(0.42, -0.44, 0.03, 0.36)
	case BCastle, BKrepost:
		base()
		b.stack(0, 0, 0.03, 6, 0, L, [2]float64{0, 0.46}, [2]float64{0.2, 0.38}, [2]float64{0.24, 0.3})
		b.ngon(0, 0, 0.19, 0.02, 0.4, 0.39, 6, 0, I)
		b.ngon(0, 0, 0.27, 0.1, 0.18, 0.18, 6, 0, dk)
		b.ngon(0, 0, 0.34, 0.04, 0.15, 0.15, 6, 0, b.dark)
		for i := 0; i < 6; i++ {
			a := float64(i)*math.Pi/3 + math.Pi/6
			fr := WorldFrame().At(0.2*math.Cos(a), 0.2*math.Sin(a), 0.42).Yaw(a).Pitch(-0.9)
			b.ext(Frame{O: fr.O, X: fr.Y, Y: fr.Z, Z: fr.X}, [][2]float64{{-0.09, 0}, {0.09, 0}, {0, 0.16}}, -0.004, 0.004, 0, L, L.Scale(1.1))
		}
		b.lamp(0, 0, 0.4, 0.05, b.glow)
		for i := 0; i < 3; i++ {
			a := float64(i)*2*math.Pi/3 + math.Pi
			cs, sn := math.Cos(a), math.Sin(a)
			b.stack(0.4*cs, 0.4*sn, 0.03, 6, 0, L.Scale(0.93), [2]float64{0, 0.11}, [2]float64{0.4, 0.09}, [2]float64{0.44, 0.12}, [2]float64{0.5, 0.12}, [2]float64{0.56, 0.04})
			hexWin(0.4*cs, 0.4*sn, 0.5, 0.12)
			b.m.Rod(v3(0.4*cs, 0.4*sn, 0.56), v3(0.4*cs+0.2, 0.4*sn, 0.62), 0.016, 0.012, 6, b.metal)
		}
		b.m.Torus(v3(0.4, 0, 0.16), v3(1, 0, 0.3), 0.12, 0.02, 12, 4, I)
		ring(v3(0.415, 0, 0.165), v3(1, 0, 0.3), 0.12, 0.007)
		b.bevel(WorldFrame().At(0.39, 0, 0.12), 0.004, 0.08, 0.08, 0, b.dark, b.dark)
		b.teamBand(0, 0, 0.3, 0.13, 0.13)
		if k == BKrepost {
			ring(v3(0, 0, 0.56), up, 0.14, 0.01)
		}
	case BTower:
		b.ngon(0, 0, 0, 0.03, 0.44, 0.44, 6, 0, b.dark.Scale(1.5))
		b.ngon(0, 0, 0.03, 0.06, 0.22, 0.18, 6, 0, L)
		for i := 0; i < 3; i++ {
			a := float64(i)*2*math.Pi/3 + 0.5
			truss(v3(0.16*math.Cos(a), 0.16*math.Sin(a), 0.09), v3(0.06*math.Cos(a), 0.06*math.Sin(a), 0.56))
		}
		b.pipe(v3(0, 0, 0.09), v3(0, 0, 0.56), 0.02, I)
		b.stack(0, 0, 0.56, 6, 0, L, [2]float64{0, 0.08}, [2]float64{0.03, 0.15}, [2]float64{0.13, 0.15}, [2]float64{0.17, 0.06})
		hexWin(0, 0, 0.64, 0.15)
		ring(v3(0, 0, 0.78), up, 0.12, 0.008)
		b.pipe(v3(0, 0, 0.73), v3(0, 0, 0.86), 0.006, b.metal)
		b.lamp(0, 0, 0.87, 0.02, b.glow)
		b.m.Rod(v3(0.1, 0, 0.6), v3(0.36, 0, 0.61), 0.014, 0.01, 6, b.metal)
		b.teamBand(0, 0, 0.05, 0.14, 0.14)
	case BWonder:
		white, gold, blue := hexc(0xe6e2d2), hexc(0xd7bc66), hexc(0x9eb0b8)
		b.slab(0.49, 0.49, 0.03, hexc(0x8a9a78))
		b.box(0, 0, 0.03, 0.44, 0.4, 0.04, white.Scale(0.9))
		b.box(0, -0.02, 0.07, 0.38, 0.32, 0.14, white)
		for i := 0; i < 4; i++ {
			b.box(0.4+float64(i)*0.02, 0, 0.03, 0.012, 0.14, 0.035-float64(i)*0.008, white.Scale(0.85))
		}
		for i := 0; i < 10; i++ {
			y := -0.315 + float64(i)*0.07
			b.ngon(0.4, y, 0.07, 0.13, 0.012, 0.012, 6, 0, white)
			if i < 9 {
				b.bevel(WorldFrame().At(0.381, y+0.035, 0.13), 0.003, 0.02, 0.045, 0, b.dark, b.dark)
			}
		}
		b.box(0.39, -0.02, 0.2, 0.03, 0.33, 0.016, white)
		for i := 0; i < 9; i++ {
			x := -0.32 + float64(i)*0.08
			b.ngon(x, 0.32, 0.07, 0.13, 0.012, 0.012, 6, 0, white)
			b.bevel(WorldFrame().At(x+0.04, 0.301, 0.13), 0.02, 0.003, 0.045, 0, b.dark, b.dark)
		}
		b.box(0, 0.31, 0.2, 0.38, 0.03, 0.016, white)
		b.ngon(0, -0.02, 0.21, 0.14, 0.2, 0.2, 8, math.Pi/8, white)
		for i := 0; i < 8; i++ {
			a := float64(i)*math.Pi/4 + math.Pi/8
			b.bevel(WorldFrame().At(0.19*math.Cos(a), -0.02+0.19*math.Sin(a), 0.28).Yaw(a), 0.004, 0.03, 0.04, 0, b.win, b.win)
		}
		b.stack(0, -0.02, 0.35, 8, math.Pi/8, blue, [2]float64{0, 0.21}, [2]float64{0.08, 0.2}, [2]float64{0.17, 0.15}, [2]float64{0.23, 0.08}, [2]float64{0.26, 0.02})
		b.pipe(v3(0, -0.02, 0.61), v3(0, -0.02, 0.7), 0.006, gold)
		b.m.Torus(v3(0, -0.02, 0.73), v3(1, 0, 0), 0.03, 0.007, 8, 4, gold)
		for _, s := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			x, y := s[0]*0.36, -0.02+s[1]*0.3
			b.stack(x, y, 0.07, 6, 0, white, [2]float64{0, 0.04}, [2]float64{0.4, 0.03}, [2]float64{0.42, 0.045}, [2]float64{0.46, 0.045})
			b.stack(x, y, 0.53, 6, 0, blue, [2]float64{0, 0.04}, [2]float64{0.05, 0.03}, [2]float64{0.1, 0.003})
		}
		for _, s := range []float64{-1, 1} {
			b.ngon(-0.1, -0.02+s*0.26, 0.21, 0.06, 0.08, 0.08, 8, 0, white)
			b.stack(-0.1, -0.02+s*0.26, 0.27, 8, 0, blue, [2]float64{0, 0.085}, [2]float64{0.06, 0.06}, [2]float64{0.1, 0.01})
		}
		b.teamFlag(0.44, 0.44, 0.03, 0.4)
	case BAirbase:
		base()
		for i, p := range [][3]float64{{0.2, 0.18, 0.12}, {0.14, -0.26, 0.07}, {-0.24, 0.1, 0.18}} {
			b.ngon(p[0], p[1], 0.03, p[2], 0.1, 0.06, 6, 0, dk)
			b.ngon(p[0], p[1], 0.03+p[2], 0.02, 0.2, 0.2, 6, 0, L.Scale(0.9+float64(i)*0.05))
			ring(v3(p[0], p[1], 0.055+p[2]), up, 0.12, 0.006)
			for j := 0; j < 6; j++ {
				a := float64(j) * math.Pi / 3
				b.lamp(p[0]+0.18*math.Cos(a), p[1]+0.18*math.Sin(a), 0.058+p[2], 0.01, b.glow)
			}
		}
		for i := 0; i < 3; i++ {
			a := float64(i)*2*math.Pi/3 + 0.2
			truss(v3(-0.3+0.08*math.Cos(a), -0.3+0.08*math.Sin(a), 0.03), v3(-0.3+0.03*math.Cos(a), -0.3+0.03*math.Sin(a), 0.5))
		}
		b.stack(-0.3, -0.3, 0.5, 6, 0, L, [2]float64{0, 0.05}, [2]float64{0.03, 0.11}, [2]float64{0.1, 0.11}, [2]float64{0.13, 0.04})
		hexWin(-0.3, -0.3, 0.57, 0.11)
		b.lamp(-0.3, -0.3, 0.66, 0.02, b.glow)
		wing(v3(-0.3, -0.3, 0.3), 2.4, 0.16, 0.1, 0.4)
		b.teamFlag(0.42, -0.4, 0.03, 0.36)
	case BDefInf:
		b.ngon(0, 0, 0, 0.03, 0.44, 0.44, 6, 0, b.dark.Scale(1.5))
		b.ngon(0, 0, 0.03, 0.12, 0.3, 0.22, 6, 0, L)
		b.ngon(0, 0, 0.15, 0.12, 0.15, 0.13, 6, 0, I)
		for i := -1; i <= 1; i++ {
			b.m.Rod(v3(0.1, float64(i)*0.06, 0.21), v3(0.44, float64(i)*0.06, 0.23), 0.012, 0.01, 6, b.metal)
		}
		b.box(0.2, 0, 0.2, 0.012, 0.09, 0.03, dk)
		ring(v3(0, 0, 0.3), up, 0.08, 0.007)
		b.teamBand(0, 0, 0.1, 0.17, 0.17)
	case BDefVeh:
		b.ngon(0, 0, 0, 0.03, 0.44, 0.44, 6, 0, b.dark.Scale(1.5))
		b.ngon(0, 0, 0.03, 0.1, 0.3, 0.24, 6, 0, L)
		b.ngon(0, 0, 0.13, 0.06, 0.12, 0.12, 6, 0, dk)
		b.box(-0.04, 0, 0.19, 0.12, 0.09, 0.1, I)
		for _, s := range []float64{-1, 1} {
			b.bevel(WorldFrame().At(0.22, s*0.04, 0.25).Pitch(0.06), 0.24, 0.012, 0.03, 0.004, L, L)
			wing(v3(-0.08, s*0.09, 0.26), s*math.Pi/2, 0.14, 0.12, 0.5)
		}
		b.m.Rod(v3(0.0, 0, 0.25), v3(0.44, 0, 0.276), 0.014, 0.014, 6, gl)
		b.lamp(0.46, 0, 0.278, 0.03, b.glow)
		b.teamBand(0, 0, 0.09, 0.2, 0.2)
	case BDefAir:
		b.ngon(0, 0, 0, 0.03, 0.44, 0.44, 6, 0, b.dark.Scale(1.5))
		b.ngon(0, 0, 0.03, 0.08, 0.28, 0.2, 6, 0, L)
		b.ngon(0, 0, 0.11, 0.2, 0.07, 0.07, 6, 0, dk)
		for _, s := range []float64{-1, 1} {
			d := v3(1, 0, 0.7).Norm()
			o := v3(-0.06, s*0.17, 0.3)
			b.m.LatheAxis(o, d, 0.22, [][2]float64{{0, 0.085}, {1, 0.085}}, 6, I, true)
			for i := 0; i < 7; i++ {
				q := o.Add(d.Mul(0.222))
				if i > 0 {
					a := float64(i-1) * math.Pi / 3
					q = q.Add(v3(-0.045*math.Sin(a)*d.Z, 0.045*math.Cos(a), 0.045*math.Sin(a)*d.X))
				}
				b.m.GlowDot(hexc(0xe86a4a), q, 0.016)
			}
		}
		ring(v3(0, 0, 0.36), v3(0.3, 0, 1), 0.07, 0.007)
		b.teamBand(0, 0, 0.08, 0.17, 0.17)
	case BTech:
		base()
		b.ngon(0, 0, 0.03, 0.08, 0.3, 0.24, 6, 0, L)
		b.stack(0, 0, 0.11, 6, 0, I, [2]float64{0, 0.1}, [2]float64{0.16, 0.07}, [2]float64{0.2, 0.1})
		b.stack(0, 0, 0.31, 6, math.Pi/6, b.glow, [2]float64{0, 0.02}, [2]float64{0.09, 0.09}, [2]float64{0.2, 0.01})
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			wing(v3(0.2*math.Cos(a), 0.2*math.Sin(a), 0.12), a, 0.24, 0.16, 0.8)
		}
		ring(v3(0, 0, 0.42), up, 0.16, 0.01)
		ring(v3(0, 0, 0.56), up, 0.09, 0.008)
		hex(0.38, -0.3, 0.03, 0.1, 0.12, L)
		hexWin(0.38, -0.3, 0.1, 0.1)
		b.teamFlag(-0.4, 0.36, 0.03, 0.36)
	case BShieldGen:
		b.ngon(0, 0, 0, 0.03, 0.46, 0.46, 6, 0, b.dark.Scale(1.5))
		b.ngon(0, 0, 0.03, 0.1, 0.3, 0.22, 6, 0, L)
		b.ngon(0, 0, 0.13, 0.04, 0.16, 0.16, 6, 0, I)
		b.stack(0, 0, 0.17, 6, 0, b.glow, [2]float64{0, 0.04}, [2]float64{0.3, 0.025}, [2]float64{0.46, 0.003})
		for i := 0; i < 3; i++ {
			z := 0.26 + float64(i)*0.13
			r := 0.22 - float64(i)*0.05
			b.m.Torus(v3(0, 0, z), up, r, 0.016, 12, 4, L)
			ring(v3(0, 0, z+0.012), up, r, 0.006)
		}
		for i := 0; i < 3; i++ {
			a := float64(i)*2*math.Pi/3 + 0.5
			truss(v3(0.2*math.Cos(a), 0.2*math.Sin(a), 0.13), v3(0.22*math.Cos(a), 0.22*math.Sin(a), 0.26))
		}
		b.teamBand(0, 0, 0.09, 0.18, 0.18)
	case BPowerGen:
		base()
		b.stack(0, 0, 0.03, 6, 0, L, [2]float64{0, 0.16}, [2]float64{0.3, 0.13}, [2]float64{0.34, 0.16}, [2]float64{0.4, 0.16}, [2]float64{0.46, 0.06})
		b.ngon(0, 0, 0.18, 0.03, 0.15, 0.148, 6, 0, I)
		b.lamp(0, 0, 0.5, 0.05, b.glow)
		ring(v3(0, 0, 0.4), up, 0.19, 0.008)
		for i := 0; i < 6; i++ {
			a := float64(i)*math.Pi/3 + math.Pi/6
			wing(v3(0.16*math.Cos(a), 0.16*math.Sin(a), 0.1), a, 0.28, 0.14, 0.25)
		}
		for i := 0; i < 3; i++ {
			a := float64(i) * 2 * math.Pi / 3
			b.ngon(0.4*math.Cos(a), 0.4*math.Sin(a), 0.03, 0.12, 0.06, 0.06, 6, 0, I)
			b.lamp(0.4*math.Cos(a), 0.4*math.Sin(a), 0.16, 0.014, b.glow)
		}
	default:
		return false
	}
	return true
}

func gdmFedBld(b *gdmB, k BKind) bool {
	W, B, R := b.main, b.sec, b.acc
	gray := b.main.Scale(0.72)
	yel := hexc(0xe8c23a)
	base := func() {
		b.slab(0.49, 0.49, 0.03, b.dark.Scale(1.6))
	}
	switch k {
	case BTownCenter:
		base()
		b.box(0, 0, 0.03, 0.4, 0.34, 0.16, W)
		b.box(-0.06, 0, 0.19, 0.28, 0.26, 0.12, W)
		b.teamBand(-0.06, 0, 0.3, 0.28, 0.26)
		b.rectStack(-0.1, 0, 0.31, 0.02, B, [3]float64{0, 0.12, 0.14}, [3]float64{0.16, 0.1, 0.12}, [3]float64{0.2, 0.15, 0.17}, [3]float64{0.3, 0.13, 0.15}, [3]float64{0.33, 0.07, 0.09})
		b.winX(0.047, -0.14, 0.14, 0.565, 0.022, 6)
		b.winY(0.165, -0.24, 0.04, 0.565, 0.022, 5)
		b.doorX(0.4, 0, 0.03, 0.11, 0.12, W)
		b.hazard(0.3, 0.48, 0, 0.11, 0.032)
		b.winX(0.401, -0.3, -0.14, 0.14, 0.014, 4)
		b.winX(0.401, 0.14, 0.3, 0.14, 0.014, 4)
		b.winY(0.341, -0.36, 0.36, 0.13, 0.014, 12)
		b.emblemEFF(0.222, 0, 0.25, 0.045, 1)
		for _, s := range []float64{-1, 1} {
			b.box(0.2, s*0.4, 0.03, 0.16, 0.07, 0.22, gray)
			b.box(0.2, s*0.4, 0.25, 0.12, 0.05, 0.03, B)
			b.box(-0.32, s*0.3, 0.19, 0.06, 0.06, 0.2, W)
			b.box(-0.32, s*0.3, 0.39, 0.07, 0.07, 0.025, B)
		}
		b.dish(-0.32, 0.3, 0.415, 0.1, 0.1, 0.8)
		b.mast(-0.1, 0, 0.64, 0.2, 0.03, R)
		b.ngon(0.2, 0, 0.19, 0.012, 0.1, 0.1, 8, math.Pi/8, gray)
		b.box(0.2, -0.03, 0.202, 0.04, 0.008, 0.003, yel)
		b.box(0.2, 0.03, 0.202, 0.04, 0.008, 0.003, yel)
		b.box(0.2, 0, 0.202, 0.008, 0.03, 0.003, yel)
		if b.age >= 2 {
			b.dish(-0.32, -0.3, 0.415, 0.08, 0.07, -0.6)
			b.box(0.3, 0.22, 0.19, 0.05, 0.05, 0.05, B)
			b.m.Rod(v3(0.3, 0.22, 0.24), v3(0.42, 0.22, 0.27), 0.012, 0.01, 6, b.metal)
		}
		b.teamFlag(0.44, 0.44, 0.03, 0.4)
	case BHouse:
		base()
		for i, y := range []float64{-0.22, 0.22} {
			z := 0.03
			b.box(0, y, z, 0.38, 0.18, 0.15, W)
			b.box(0.03-0.06*float64(i), y, z+0.15, 0.33, 0.16, 0.13, W)
			b.prof(y, 0.19, B, B, [2]float64{-0.34 - 0.06*float64(i), 0.31}, [2]float64{0.4 - 0.06*float64(i), 0.31}, [2]float64{0.4 - 0.06*float64(i), 0.325}, [2]float64{-0.34 - 0.06*float64(i), 0.37})
			b.winX(0.381, y-0.15, y+0.15, 0.11, 0.016, 4)
			b.winX(0.361-0.06*float64(i), y-0.13, y+0.13, 0.25, 0.016, 4)
			b.box(-0.2, y, 0.37, 0.04, 0.05, 0.03, gray)
		}
		b.winY(0.401, -0.34, 0.34, 0.11, 0.016, 8)
		b.winY(0.381, -0.34, 0.24, 0.25, 0.016, 7)
		b.doorY(0.4, 0.3, 0.03, 0.035, 0.09, B)
		for i := 0; i < 5; i++ {
			b.box(0.44, -0.02+float64(i)*0.02, 0.03, 0.03, 0.01, 0.025+float64(i)*0.025, gray)
		}
		b.teamBand(0, 0, 0.165, 0.38, 0.4)
	case BLumber:
		base()
		b.box(-0.24, -0.1, 0.03, 0.2, 0.3, 0.2, W)
		b.prof(-0.1, 0.31, B, B, [2]float64{-0.45, 0.23}, [2]float64{-0.03, 0.23}, [2]float64{-0.03, 0.25}, [2]float64{-0.24, 0.33}, [2]float64{-0.45, 0.25})
		b.m.LatheAxis(v3(-0.02, -0.3, 0.2), v3(0, 1, 0), 0.34, [][2]float64{{0, 0.09}, {0.1, 0.11}, {0.9, 0.11}, {1, 0.09}}, 8, gray, true)
		for i := 0; i < 5; i++ {
			b.m.Torus(v3(-0.02, -0.27+float64(i)*0.07, 0.2), v3(0, 1, 0), 0.115, 0.008, 8, 4, b.dark)
		}
		b.prof(0.26, 0.05, b.dark.Scale(1.8), gray, [2]float64{-0.05, 0.2}, [2]float64{0.4, 0.04}, [2]float64{0.4, 0.07}, [2]float64{-0.05, 0.24})
		for _, x := range []float64{0.05, 0.25} {
			b.box(x, 0.2, 0.03, 0.008, 0.008, 0.2-x*0.45, b.metal)
			b.box(x, 0.32, 0.03, 0.008, 0.008, 0.2-x*0.45, b.metal)
		}
		for i := 0; i < 3; i++ {
			for j := 0; j < 3-i; j++ {
				b.box(0.22+float64(j)*0.085+float64(i)*0.04, -0.3, 0.03+float64(i)*0.055, 0.038, 0.06, 0.05, hexc(0x30343a))
			}
		}
		b.gantry(0.3, 0.42, 0.03, 0.42, yel)
		b.winX(-0.039, -0.02, 0.18, 0.13, 0.014, 3)
		b.doorY(0.201, -0.3, 0.03, 0.06, 0.1, B)
		b.teamFlag(-0.42, 0.4, 0.03, 0.36)
	case BMining:
		base()
		b.box(-0.2, 0.1, 0.03, 0.22, 0.26, 0.18, W)
		b.box(-0.2, 0.1, 0.21, 0.24, 0.28, 0.02, B)
		b.stack(-0.22, -0.28, 0.03, 8, math.Pi/8, gray, [2]float64{0, 0.14}, [2]float64{0.22, 0.14}, [2]float64{0.3, 0.09}, [2]float64{0.56, 0.07}, [2]float64{0.58, 0.085}, [2]float64{0.62, 0.085})
		b.ngon(-0.22, -0.28, 0.12, 0.03, 0.146, 0.146, 8, math.Pi/8, R)
		b.stack(-0.36, 0.2, 0.23, 6, 0, gray, [2]float64{0, 0.045}, [2]float64{0.3, 0.035}, [2]float64{0.32, 0.045})
		b.lamp(-0.075, -0.28, 0.1, 0.03, hexc(0xff9a3a))
		b.rectStack(0.22, -0.2, 0.2, 0.01, yel.Scale(0.9), [3]float64{0, 0.04, 0.04}, [3]float64{0.12, 0.12, 0.12}, [3]float64{0.14, 0.12, 0.12})
		for _, s := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			b.box(0.22+s[0]*0.1, -0.2+s[1]*0.1, 0.03, 0.01, 0.01, 0.3, b.metal)
		}
		b.prof(-0.2, 0.035, b.dark.Scale(1.8), gray, [2]float64{0.0, 0.3}, [2]float64{0.2, 0.36}, [2]float64{0.2, 0.39}, [2]float64{0.0, 0.33})
		for i, p := range [][3]float64{{0.26, 0.22, 0.09}, {0.36, 0.3, 0.07}, {0.2, 0.36, 0.06}} {
			b.stack(p[0], p[1], 0.03, 5, float64(i), hexc(0x6b5a48), [2]float64{0, p[2]}, [2]float64{p[2] * 0.6, p[2] * 0.5}, [2]float64{p[2] * 0.8, 0.01})
		}
		b.winX(0.021, -0.1, 0.3, 0.13, 0.014, 5)
		b.doorY(0.361, -0.2, 0.03, 0.07, 0.1, B)
		b.teamFlag(0.44, -0.44, 0.03, 0.36)
	case BMill:
		base()
		for i, x := range []float64{-0.3, -0.08, 0.14} {
			b.tank(x, -0.24, 0.03, 0.5-float64(i)*0.05, 0.1, W, B)
		}
		b.box(-0.08, -0.24, 0.5, 0.26, 0.012, 0.012, b.metal)
		b.box(0.0, 0.2, 0.03, 0.34, 0.16, 0.14, W)
		b.prof(0.2, 0.2, B, B, [2]float64{-0.38, 0.17}, [2]float64{0.46, 0.17}, [2]float64{0.46, 0.185}, [2]float64{-0.38, 0.23})
		b.doorX(0.341, 0.2, 0.03, 0.1, 0.1, W)
		b.winY(0.361, -0.3, 0.3, 0.11, 0.014, 7)
		for i := 0; i < 4; i++ {
			b.box(0.42, -0.1+float64(i%2)*0.07, 0.03+float64(i/2)*0.05, 0.03, 0.03, 0.045, []RGB{R, yel, B, gray}[i])
		}
		b.pipe(v3(0.14, -0.24, 0.4), v3(0.14, 0.1, 0.2), 0.012, b.metal)
		b.teamFlag(0.44, 0.44, 0.03, 0.36)
	case BFarm, BPasture, BFishTrap:
		b.slab(0.49, 0.49, 0.02, b.dark.Scale(1.6))
		glass := hexc(0x9fd6c8)
		for i := 0; i < 4; i++ {
			y := -0.36 + float64(i)*0.24
			b.box(0, y, 0.02, 0.44, 0.09, 0.02, W)
			for j := 0; j < 8; j++ {
				b.box(-0.385+float64(j)*0.11, y, 0.04, 0.035, 0.06, 0.03, hexc(0x5f9a48))
			}
			f := Frame{O: v3(0, y, 0.04), X: v3(0, 1, 0), Y: v3(1, 0, 0), Z: v3(0, 0, 1)}
			for j := 0; j <= 4; j++ {
				x := -0.44 + float64(j)*0.22
				b.ext(f, [][2]float64{{-0.1, 0}, {-0.1, 0.04}, {-0.05, 0.08}, {0.05, 0.08}, {0.1, 0.04}, {0.1, 0}, {0.09, 0}, {0.09, 0.035}, {0.045, 0.07}, {-0.045, 0.07}, {-0.09, 0.035}, {-0.09, 0}}, x-0.006, x+0.006, 0, glass, glass)
			}
			b.pipe(v3(-0.44, y, 0.12), v3(0.44, y, 0.12), 0.006, B)
		}
		b.pipe(v3(-0.46, -0.4, 0.05), v3(-0.46, 0.4, 0.05), 0.012, b.metal)
	case BDock:
		for _, y := range []float64{-0.36, 0.36} {
			b.box(0, y, 0, 0.47, 0.1, 0.07, gray)
			b.hazard(-0.45, 0.45, y, 0.012, 0.072)
			for i := 0; i < 4; i++ {
				b.ngon(-0.36+float64(i)*0.24, y*0.74, 0, 0.1, 0.016, 0.016, 6, 0, b.metal)
			}
		}
		b.box(-0.3, 0, 0, 0.18, 0.28, 0.07, gray)
		b.archHall(-0.3, 0, 0.07, 0.16, 0.22, 0.14, 0.1, W, B)
		b.doorX(-0.139, 0, 0.07, 0.15, 0.13, W)
		b.box(-0.3, 0, 0.315, 0.1, 0.06, 0.04, R)
		b.gantry(0.12, 0.44, 0.07, 0.4, yel)
		b.stack(0.4, -0.36, 0.07, 6, 0, W, [2]float64{0, 0.035}, [2]float64{0.2, 0.025}, [2]float64{0.21, 0.04}, [2]float64{0.25, 0.04})
		b.lamp(0.4, -0.36, 0.34, 0.03, hexc(0xfff0a0))
		b.ngon(0.4, -0.36, 0.12, 0.03, 0.033, 0.03, 6, 0, R)
		b.teamFlag(-0.44, 0.44, 0.07, 0.36)
	case BBarracks:
		base()
		b.box(-0.26, 0, 0.03, 0.2, 0.36, 0.3, W)
		b.box(-0.26, 0, 0.33, 0.22, 0.38, 0.02, B)
		for _, s := range []float64{-1, 1} {
			b.box(0.14, s*0.26, 0.03, 0.2, 0.035, 0.72, W)
			b.box(0.14, s*0.26, 0.75, 0.22, 0.05, 0.03, B)
			for i := 0; i < 3; i++ {
				b.box(0.14, s*0.19, 0.2+float64(i)*0.18, 0.16, 0.035, 0.012, b.metal)
				b.hazard(0.0, 0.3, s*0.16, 0.006, 0.214+float64(i)*0.18)
			}
			b.winX(0.341, s*0.26-0.025, s*0.26+0.025, 0.6, 0.03, 1)
		}
		b.box(-0.04, 0, 0.03, 0.03, 0.24, 0.74, gray)
		b.box(0.14, 0, 0.75, 0.2, 0.23, 0.035, W)
		b.emblemEFF(0.342, 0, 0.77, 0.03, 1)
		b.box(0.12, 0, 0.03, 0.06, 0.1, 0.2, gray)
		b.box(0.12, 0, 0.23, 0.07, 0.12, 0.16, R)
		b.box(0.12, 0, 0.39, 0.06, 0.15, 0.06, W)
		b.box(0.13, 0, 0.47, 0.045, 0.045, 0.07, W)
		b.box(0.176, 0, 0.5, 0.004, 0.035, 0.012, b.win)
		for _, s := range []float64{-1, 1} {
			b.box(0.12, s*0.15, 0.27, 0.035, 0.03, 0.14, W)
		}
		b.hazard(0.34, 0.48, 0, 0.2, 0.032)
		b.winY(0.361, -0.44, -0.08, 0.2, 0.016, 5)
		b.mast(-0.36, -0.28, 0.35, 0.22, 0.025, R)
		b.teamFlag(0.44, 0.44, 0.03, 0.36)
	case BStable:
		base()
		b.box(-0.1, 0, 0.03, 0.34, 0.4, 0.2, W)
		for i := 0; i < 4; i++ {
			x := -0.36 + float64(i)*0.17
			b.prof(0, 0.4, B, W, [2]float64{x - 0.08, 0.23}, [2]float64{x + 0.085, 0.23}, [2]float64{x + 0.085, 0.24}, [2]float64{x - 0.08, 0.33})
			b.bevel(WorldFrame().At(x-0.082, 0, 0.28), 0.003, 0.38, 0.035, 0, b.win, b.win)
		}
		for _, y := range []float64{-0.26, 0, 0.26} {
			b.doorX(0.241, y, 0.03, 0.1, 0.14, W)
		}
		b.hazard(0.25, 0.48, 0, 0.38, 0.032)
		b.gantry(0.36, 0.44, 0.03, 0.34, yel)
		b.winY(0.401, -0.4, 0.2, 0.15, 0.016, 8)
		b.stack(-0.38, -0.34, 0.23, 6, 0, gray, [2]float64{0, 0.04}, [2]float64{0.28, 0.03}, [2]float64{0.3, 0.04})
		b.emblemEFF(0.242, 0.13, 0.2, 0.025, 1)
		b.teamBand(-0.1, 0, 0.215, 0.34, 0.4)
	case BBlacksmith:
		base()
		b.box(-0.18, -0.08, 0.03, 0.26, 0.3, 0.2, W)
		b.box(-0.18, -0.08, 0.23, 0.2, 0.24, 0.05, B)
		for _, y := range []float64{-0.24, 0.02} {
			b.stack(-0.3, y, 0.28, 8, math.Pi/8, gray, [2]float64{0, 0.055}, [2]float64{0.26, 0.04}, [2]float64{0.28, 0.055}, [2]float64{0.31, 0.055})
			b.ngon(-0.3, y, 0.4, 0.02, 0.05, 0.048, 8, math.Pi/8, R)
		}
		b.doorX(0.081, -0.08, 0.03, 0.12, 0.13, W)
		b.lamp(0.085, -0.08, 0.2, 0.02, hexc(0xff9a3a))
		for i := 0; i < 4; i++ {
			b.bevel(WorldFrame().At(0.3, -0.3+float64(i)*0.05, 0.1).Roll(0.25), 0.07, 0.006, 0.07, 0, []RGB{W, B, W, R}[i], W)
		}
		b.box(0.3, -0.2, 0.03, 0.09, 0.14, 0.012, b.metal)
		b.box(0.2, 0.34, 0.03, 0.2, 0.05, 0.05, gray)
		b.box(0.16, 0.34, 0.1, 0.07, 0.016, 0.03, b.dark)
		b.m.Rod(v3(0.2, 0.34, 0.12), v3(0.42, 0.34, 0.12), 0.012, 0.009, 6, b.metal)
		b.box(0.12, 0.34, 0.08, 0.012, 0.012, 0.03, b.dark)
		b.winY(0.221, -0.42, 0.06, 0.14, 0.016, 6)
		b.teamFlag(-0.44, 0.44, 0.03, 0.36)
	case BMarket:
		base()
		b.box(-0.3, -0.26, 0.03, 0.16, 0.2, 0.16, W)
		b.box(-0.3, -0.26, 0.19, 0.17, 0.21, 0.02, B)
		b.winX(-0.139, -0.42, -0.1, 0.12, 0.016, 4)
		b.winY(-0.059, -0.44, -0.16, 0.12, 0.016, 4)
		cols := []RGB{R, B, yel, W, gray, B, R, yel}
		for i := 0; i < 8; i++ {
			lv := i / 5
			b.box(0.1+float64(i%5%3)*0.0, -0.4+float64(i%5)*0.085+float64(lv)*0.04, 0.03+float64(lv)*0.062, 0.13, 0.036, 0.056, cols[i])
		}
		for i := 0; i < 4; i++ {
			b.box(0.36, -0.36+float64(i)*0.09, 0.03, 0.07, 0.036, 0.056, cols[(i+3)%8])
		}
		for _, x := range []float64{-0.4, 0.0, 0.4} {
			for _, y := range []float64{0.14, 0.42} {
				b.box(x, y, 0.03, 0.012, 0.012, 0.2, b.metal)
			}
		}
		b.prof(0.28, 0.17, B, B, [2]float64{-0.44, 0.23}, [2]float64{0.44, 0.23}, [2]float64{0.44, 0.245}, [2]float64{0, 0.3}, [2]float64{-0.44, 0.245})
		b.box(-0.2, 0.28, 0.03, 0.1, 0.06, 0.05, yel)
		b.box(0.16, 0.28, 0.03, 0.1, 0.06, 0.05, R)
		b.gantry(0.12, 0.47, 0.03, 0.36, yel)
		b.teamFlag(-0.44, 0.02, 0.03, 0.36)
	case BUniversity:
		base()
		b.box(0.06, -0.12, 0.03, 0.36, 0.26, 0.16, W)
		b.box(0.06, -0.12, 0.19, 0.3, 0.2, 0.08, W)
		b.teamBand(0.06, -0.12, 0.18, 0.36, 0.26)
		b.winX(0.421, -0.34, 0.1, 0.11, 0.018, 6)
		b.winY(0.141, -0.26, 0.38, 0.11, 0.018, 8)
		b.winY(0.081, -0.2, 0.32, 0.235, 0.014, 7)
		b.stack(-0.22, 0.26, 0.03, 6, 0, W, [2]float64{0, 0.17}, [2]float64{0.12, 0.17}, [2]float64{0.14, 0.15})
		b.stack(-0.22, 0.26, 0.17, 6, 0, hexc(0x9fd6c8), [2]float64{0, 0.15}, [2]float64{0.08, 0.13}, [2]float64{0.14, 0.08}, [2]float64{0.17, 0.02})
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			b.m.Rod(v3(-0.22+0.15*math.Cos(a), 0.26+0.15*math.Sin(a), 0.17), v3(-0.22, 0.26, 0.345), 0.006, 0.006, 4, B)
		}
		b.dish(0.2, -0.12, 0.27, 0.08, 0.1, 0.5)
		b.dish(-0.1, -0.12, 0.27, 0.06, 0.06, 2.2)
		b.rectStack(0.34, 0.3, 0.03, 0.01, gray, [3]float64{0, 0.05, 0.05}, [3]float64{0.4, 0.035, 0.035}, [3]float64{0.42, 0.05, 0.05}, [3]float64{0.46, 0.05, 0.05})
		b.lamp(0.34, 0.3, 0.5, 0.02, b.glow)
		b.doorX(0.421, 0.06, 0.03, 0.04, 0.09, B)
	case BSiege:
		base()
		b.archHall(-0.14, -0.1, 0.03, 0.3, 0.26, 0.12, 0.1, W, B)
		b.doorX(0.161, -0.1, 0.03, 0.16, 0.14, W)
		b.hazard(0.17, 0.48, -0.1, 0.16, 0.032)
		b.ngon(0.3, 0.3, 0.03, 0.05, 0.11, 0.1, 8, math.Pi/8, gray)
		b.box(0.3, 0.3, 0.08, 0.06, 0.07, 0.07, B)
		for _, s := range []float64{-1, 1} {
			b.m.Rod(v3(0.28, 0.3+s*0.045, 0.14), v3(0.46, 0.3+s*0.045, 0.3), 0.016, 0.012, 6, b.metal)
			b.box(0.27, 0.3+s*0.045, 0.12, 0.03, 0.02, 0.03, gray)
		}
		for i := 0; i < 5; i++ {
			b.m.Rod(v3(-0.42, 0.26+float64(i%3)*0.035, 0.05+float64(i/3)*0.03), v3(-0.08, 0.26+float64(i%3)*0.035, 0.05+float64(i/3)*0.03), 0.014, 0.012, 6, b.metal)
		}
		b.box(-0.25, 0.3, 0.03, 0.02, 0.07, 0.02, yel)
		b.winY(0.161, -0.4, 0.1, 0.1, 0.014, 6)
		b.mast(-0.38, -0.3, 0.2, 0.2, 0.025, R)
		b.teamFlag(0.44, -0.44, 0.03, 0.36)
	case BCastle, BKrepost:
		base()
		for _, s := range []float64{-1, 1} {
			b.prof(s*0.28, 0.1, W, W, [2]float64{-0.2, 0.03}, [2]float64{0.46, 0.03}, [2]float64{0.48, 0.1}, [2]float64{0.44, 0.2}, [2]float64{-0.2, 0.22})
			b.bevel(WorldFrame().At(0.476, s*0.28, 0.11), 0.006, 0.07, 0.05, 0, R, R)
			b.bevel(WorldFrame().At(0.482, s*0.28, 0.1), 0.004, 0.05, 0.03, 0, b.dark, b.dark)
			b.box(0.1, s*0.28, 0.215, 0.26, 0.06, 0.012, yel.Scale(0.9))
			b.box(-0.32, s*0.26, 0.03, 0.14, 0.13, 0.3, B)
			b.m.LatheAxis(v3(-0.44, s*0.26, 0.19), v3(-1, 0, 0), 0.04, [][2]float64{{0, 0.07}, {1, 0.09}}, 8, b.dark, true)
			b.lamp(-0.485, s*0.26, 0.19, 0.04, b.glow)
			b.bevel(WorldFrame().At(-0.1, s*0.44, 0.3).Roll(-s*0.35), 0.16, 0.07, 0.006, 0, B, B.Scale(1.2))
			b.box(0.02, s*0.13, 0.26, 0.05, 0.04, 0.04, gray)
			b.m.Rod(v3(0.04, s*0.13, 0.29), v3(0.22, s*0.13, 0.32), 0.012, 0.01, 6, b.metal)
		}
		b.box(-0.06, 0, 0.03, 0.26, 0.2, 0.23, W)
		b.rectStack(-0.14, 0, 0.26, 0.015, W, [3]float64{0, 0.1, 0.1}, [3]float64{0.14, 0.08, 0.08}, [3]float64{0.17, 0.11, 0.14}, [3]float64{0.24, 0.1, 0.13}, [3]float64{0.26, 0.05, 0.06})
		b.winX(-0.032, -0.12, 0.12, 0.465, 0.02, 5)
		b.emblemEFF(0.202, 0, 0.16, 0.04, 1)
		b.mast(-0.14, 0, 0.52, 0.16, 0.025, R)
		b.teamBand(-0.06, 0, 0.24, 0.26, 0.2)
		if k == BKrepost {
			b.dish(-0.3, 0, 0.33, 0.08, 0.08, 0.3)
		}
	case BTower:
		b.slab(0.4, 0.4, 0.03, b.dark.Scale(1.6))
		b.box(0, 0, 0.03, 0.2, 0.2, 0.08, W)
		b.rectStack(0, 0, 0.11, 0.02, gray, [3]float64{0, 0.12, 0.12}, [3]float64{0.42, 0.07, 0.07})
		for i := 0; i < 3; i++ {
			b.teamBand(0, 0, 0.2+float64(i)*0.11, 0.105-float64(i)*0.014, 0.105-float64(i)*0.014)
		}
		b.rectStack(0, 0, 0.53, 0.03, W, [3]float64{0, 0.1, 0.1}, [3]float64{0.03, 0.17, 0.17}, [3]float64{0.13, 0.17, 0.17}, [3]float64{0.16, 0.12, 0.12})
		b.winX(0.171, -0.14, 0.14, 0.63, 0.03, 4)
		b.winY(0.171, -0.14, 0.14, 0.63, 0.03, 4)
		b.box(0, 0, 0.69, 0.13, 0.13, 0.02, B)
		for _, s := range []float64{-1, 1} {
			b.m.Rod(v3(0.1, s*0.05, 0.585), v3(0.36, s*0.05, 0.6), 0.012, 0.01, 6, b.metal)
		}
		b.dish(-0.06, -0.06, 0.71, 0.07, 0.07, 0.7)
		b.lamp(0.14, 0.14, 0.72, 0.03, hexc(0xfff0a0))
		b.box(0.14, 0.14, 0.69, 0.02, 0.02, 0.03, b.dark)
	case BWonder:
		rock, moss := hexc(0x7a7f6c), hexc(0x56723f)
		b.slab(0.49, 0.49, 0.03, moss.Scale(0.8))
		b.stack(0, -0.02, 0.03, 7, 0.3, rock, [2]float64{0, 0.47}, [2]float64{0.16, 0.45}, [2]float64{0.2, 0.4}, [2]float64{0.34, 0.36}, [2]float64{0.38, 0.28}, [2]float64{0.5, 0.24})
		b.stack(-0.08, -0.08, 0.5, 6, 0.8, moss, [2]float64{0, 0.25}, [2]float64{0.03, 0.2})
		for i := 0; i < 4; i++ {
			a := 0.1 + float64(i)*0.45
			x, y := math.Cos(a)*0.4, math.Sin(a)*0.4-0.04
			f := Frame{O: v3(x, y, 0.03), X: v3(-math.Sin(a), math.Cos(a), 0), Y: v3(math.Cos(a), math.Sin(a), 0), Z: v3(0, 0, 1)}
			b.ext(f, [][2]float64{{-0.075, 0}, {0.075, 0}, {0.075, 0.1}, {0.05, 0.15}, {-0.05, 0.15}, {-0.075, 0.1}}, -0.03, 0.06, 0.004, W, b.dark)
			b.ext(f, [][2]float64{{-0.055, 0}, {0.055, 0}, {0.055, 0.09}, {0.035, 0.125}, {-0.035, 0.125}, {-0.055, 0.09}}, 0.058, 0.064, 0, b.dark, b.dark)
			b.ext(f, [][2]float64{{-0.07, 0.155}, {0.07, 0.155}, {0.07, 0.17}, {-0.07, 0.17}}, 0.04, 0.066, 0, yel, yel)
		}
		b.ngon(0.18, -0.16, 0.36, 0.06, 0.1, 0.1, 8, math.Pi/8, W)
		b.ngon(0.18, -0.16, 0.4, 0.025, 0.08, 0.08, 8, math.Pi/8, b.dark)
		for _, s := range []float64{-1, 1} {
			b.bevel(WorldFrame().At(0.18, -0.16+s*0.12, 0.45).Roll(s*0.9), 0.08, 0.05, 0.006, 0, W, yel)
		}
		b.rectStack(-0.12, 0.02, 0.53, 0.015, W, [3]float64{0, 0.09, 0.09}, [3]float64{0.16, 0.07, 0.07}, [3]float64{0.19, 0.11, 0.11}, [3]float64{0.26, 0.11, 0.11}, [3]float64{0.29, 0.06, 0.06})
		b.winX(-0.008, -0.07, 0.11, 0.755, 0.022, 4)
		b.winY(0.132, -0.21, -0.03, 0.755, 0.022, 4)
		b.mast(-0.12, 0.02, 0.82, 0.14, 0.022, R)
		b.dish(-0.3, -0.2, 0.52, 0.1, 0.1, 0.9)
		b.dish(0.06, 0.16, 0.5, 0.08, 0.07, 1.4)
		b.emblemEFF(-0.008, 0.02, 0.63, 0.04, 1)
		b.prof(0.34, 0.03, hexc(0x8fc6dc), hexc(0x8fc6dc), [2]float64{0.02, 0.5}, [2]float64{0.1, 0.5}, [2]float64{0.26, 0.2}, [2]float64{0.3, 0.035}, [2]float64{0.26, 0.035}, [2]float64{0.2, 0.2})
		for i := 0; i < 5; i++ {
			a := 2.2 + float64(i)*0.8
			b.stack(math.Cos(a)*0.42, math.Sin(a)*0.42, 0.03, 5, a, moss, [2]float64{0, 0.05}, [2]float64{0.1, 0.04}, [2]float64{0.16, 0.005})
		}
		b.teamFlag(0.44, 0.44, 0.03, 0.4)
	case BAirbase:
		base()
		b.box(0.1, 0.18, 0.03, 0.38, 0.26, 0.03, gray)
		for i := 0; i < 7; i++ {
			b.box(-0.2+float64(i)*0.1, 0.18, 0.06, 0.03, 0.01, 0.003, W)
			b.lamp(-0.2+float64(i)*0.1, 0.4, 0.066, 0.012, b.glow)
			b.lamp(-0.2+float64(i)*0.1, -0.04, 0.066, 0.012, b.glow)
		}
		b.prof(0.18, 0.1, W, gray, [2]float64{0.2, 0.06}, [2]float64{0.48, 0.06}, [2]float64{0.48, 0.16}, [2]float64{0.44, 0.16})
		b.hazard(0.3, 0.48, 0.3, 0.012, 0.062)
		b.archHall(-0.14, -0.26, 0.03, 0.3, 0.2, 0.13, 0.1, W, B)
		b.doorX(0.161, -0.26, 0.03, 0.15, 0.14, W)
		b.winY(-0.059, -0.4, 0.1, 0.11, 0.014, 6)
		b.rectStack(-0.36, 0.3, 0.03, 0.015, W, [3]float64{0, 0.07, 0.07}, [3]float64{0.34, 0.055, 0.055}, [3]float64{0.37, 0.1, 0.1}, [3]float64{0.45, 0.1, 0.1}, [3]float64{0.47, 0.05, 0.05})
		b.winX(-0.258, 0.22, 0.38, 0.44, 0.024, 3)
		b.winY(0.402, -0.44, -0.28, 0.44, 0.024, 3)
		b.dish(-0.36, 0.3, 0.5, 0.06, 0.06, 0.4)
		b.teamBand(-0.36, 0.3, 0.2, 0.065, 0.065)
		b.emblemEFF(0.162, -0.26, 0.2, 0.03, 1)
	case BDefInf:
		b.slab(0.4, 0.4, 0.03, b.dark.Scale(1.6))
		b.ngon(0, 0, 0.03, 0.14, 0.3, 0.24, 8, math.Pi/8, W)
		b.ngon(0, 0, 0.17, 0.05, 0.16, 0.16, 8, math.Pi/8, gray)
		b.box(0, 0, 0.22, 0.12, 0.1, 0.14, B)
		b.winX(0.121, -0.06, 0.06, 0.31, 0.016, 2)
		for _, s := range []float64{-1, 1} {
			b.box(0.02, s*0.15, 0.24, 0.08, 0.045, 0.09, W)
			for i := 0; i < 4; i++ {
				a := float64(i)*math.Pi/2 + math.Pi/4
				b.m.Rod(v3(0.1, s*0.15+0.018*math.Cos(a), 0.285+0.018*math.Sin(a)), v3(0.42, s*0.15+0.018*math.Cos(a), 0.3+0.018*math.Sin(a)), 0.008, 0.008, 5, b.metal)
			}
			b.m.Torus(v3(0.3, s*0.15, 0.295), v3(1, 0, 0), 0.026, 0.006, 6, 4, b.dark)
		}
		b.box(-0.14, 0, 0.22, 0.04, 0.08, 0.1, yel.Scale(0.85))
		b.teamBand(0, 0, 0.1, 0.2, 0.2)
	case BDefVeh:
		b.slab(0.4, 0.4, 0.03, b.dark.Scale(1.6))
		b.rectStack(0, 0, 0.03, 0.04, W, [3]float64{0, 0.3, 0.3}, [3]float64{0.12, 0.22, 0.22})
		b.ngon(0, 0, 0.15, 0.04, 0.15, 0.15, 8, math.Pi/8, gray)
		b.prof(0, 0.11, B, B, [2]float64{-0.2, 0.19}, [2]float64{0.12, 0.19}, [2]float64{0.18, 0.25}, [2]float64{0.1, 0.34}, [2]float64{-0.16, 0.36})
		b.m.Rod(v3(0.1, 0, 0.28), v3(0.46, 0, 0.31), 0.03, 0.022, 8, b.metal)
		for i := 0; i < 4; i++ {
			b.m.Torus(v3(0.2+float64(i)*0.06, 0, 0.288+float64(i)*0.005), v3(1, 0, 0.08), 0.036, 0.007, 8, 4, W)
		}
		b.lamp(0.47, 0, 0.311, 0.03, b.glow)
		for _, s := range []float64{-1, 1} {
			b.stack(-0.1, s*0.16, 0.19, 6, 0, yel.Scale(0.9), [2]float64{0, 0.04}, [2]float64{0.14, 0.04}, [2]float64{0.17, 0.02})
		}
		b.teamBand(0, 0, 0.09, 0.25, 0.25)
	case BDefAir:
		b.slab(0.4, 0.4, 0.03, b.dark.Scale(1.6))
		b.ngon(0, 0, 0.03, 0.1, 0.3, 0.26, 6, 0, W)
		b.box(0, 0, 0.13, 0.07, 0.07, 0.16, gray)
		for _, s := range []float64{-1, 1} {
			fr := WorldFrame().At(0.02, s*0.17, 0.33).Pitch(0.5)
			b.bevel(fr, 0.15, 0.085, 0.06, 0.008, W, W)
			for i := 0; i < 6; i++ {
				p := fr.P(0.151, (float64(i%3)-1)*0.052, (float64(i/3)-0.5)*0.055)
				b.bevel(Frame{O: p, X: fr.X, Y: fr.Y, Z: fr.Z}, 0.004, 0.018, 0.018, 0, R, R)
			}
			b.bevel(fr.At(-0.02, 0, 0.062), 0.1, 0.087, 0.004, 0, B, B)
		}
		b.dish(-0.12, 0, 0.29, 0.1, 0.07, 0)
		b.teamBand(0, 0, 0.08, 0.22, 0.22)
	case BTech:
		base()
		b.box(-0.3, 0, 0.03, 0.14, 0.34, 0.16, W)
		b.box(-0.3, 0, 0.19, 0.15, 0.35, 0.02, B)
		b.winX(-0.159, -0.3, 0.3, 0.12, 0.016, 8)
		b.m.Torus(v3(0.14, 0, 0.14), v3(0, 0, 1), 0.26, 0.04, 8, 6, W)
		b.m.Torus(v3(0.14, 0, 0.14), v3(0, 0, 1), 0.26, 0.046, 8, 3, B)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			b.box(0.14+0.26*math.Cos(a), 0.26*math.Sin(a), 0.03, 0.03, 0.03, 0.1, gray)
		}
		b.stack(0.14, 0, 0.03, 8, math.Pi/8, gray, [2]float64{0, 0.1}, [2]float64{0.2, 0.08}, [2]float64{0.24, 0.1}, [2]float64{0.3, 0.1}, [2]float64{0.34, 0.06})
		b.stack(0.14, 0, 0.37, 6, 0, b.glow, [2]float64{0, 0.05}, [2]float64{0.06, 0.06}, [2]float64{0.12, 0.01})
		for _, y := range []float64{-0.38, 0.38} {
			b.stack(-0.3, y*0.7, 0.21, 8, math.Pi/8, W, [2]float64{0, 0.07}, [2]float64{0.1, 0.05}, [2]float64{0.2, 0.06})
		}
		b.pipe(v3(-0.16, 0, 0.14), v3(-0.1, 0, 0.14), 0.02, b.metal)
		b.teamFlag(0.44, 0.44, 0.03, 0.36)
	case BShieldGen:
		b.slab(0.42, 0.42, 0.03, b.dark.Scale(1.6))
		b.ngon(0, 0, 0.03, 0.1, 0.32, 0.26, 6, 0, W)
		b.ngon(0, 0, 0.13, 0.04, 0.2, 0.2, 6, 0, B)
		for i := 0; i < 3; i++ {
			a := float64(i)*2*math.Pi/3 + 0.5
			p := v3(0.2*math.Cos(a), 0.2*math.Sin(a), 0.17)
			q := v3(0.26*math.Cos(a), 0.26*math.Sin(a), 0.46)
			r := v3(0.12*math.Cos(a), 0.12*math.Sin(a), 0.62)
			b.m.HDLimb(p, q, v3(0, 0, 1), 0.07, 0.05, 0.06, 0.04, 0.05, 0.035, 0.01, W)
			b.m.HDLimb(q, r, v3(0, 0, 1), 0.05, 0.035, 0.04, 0.03, 0.02, 0.02, 0.008, B)
			b.lamp(r.X, r.Y, r.Z, 0.02, b.glow)
		}
		b.stack(0, 0, 0.36, 4, 0, b.glow, [2]float64{0, 0.005}, [2]float64{0.09, 0.09}, [2]float64{0.18, 0.005})
		b.m.Torus(v3(0, 0, 0.45), v3(0, 0, 1), 0.14, 0.012, 12, 4, b.metal)
		b.teamBand(0, 0, 0.09, 0.2, 0.2)
	case BPowerGen:
		base()
		b.stack(-0.12, -0.1, 0.03, 8, math.Pi/8, W, [2]float64{0, 0.22}, [2]float64{0.26, 0.22}, [2]float64{0.34, 0.14}, [2]float64{0.4, 0.14}, [2]float64{0.43, 0.08})
		b.ngon(-0.12, -0.1, 0.2, 0.03, 0.228, 0.228, 8, math.Pi/8, B)
		b.lamp(-0.12, -0.1, 0.47, 0.05, b.glow)
		for i := 0; i < 8; i++ {
			a := float64(i)*math.Pi/4 + math.Pi/8
			b.boxR(-0.12+0.25*math.Cos(a), -0.1+0.25*math.Sin(a), 0.03, 0.035, 0.008, 0.2, a, gray)
		}
		b.archHall(0.24, 0.26, 0.03, 0.2, 0.14, 0.1, 0.07, W, B)
		b.pipe(v3(-0.12, 0.1, 0.12), v3(0.1, 0.26, 0.12), 0.03, b.metal)
		for i := 0; i < 3; i++ {
			b.box(0.34, -0.3+float64(i)*0.1, 0.03, 0.09, 0.035, 0.16, gray)
			b.box(0.34, -0.3+float64(i)*0.1, 0.19, 0.07, 0.025, 0.012, yel)
		}
		b.winY(0.401, 0.08, 0.4, 0.1, 0.014, 4)
		b.teamFlag(-0.44, 0.44, 0.03, 0.36)
	default:
		return false
	}
	return true
}

type gdmB struct {
	m                                          *Mesh
	c                                          *SFBCtx
	main, sec, acc, metal, dark, glow, pc, win RGB
	age                                        int
}

func gdmNewB(m *Mesh, c *SFBCtx) *gdmB {
	return &gdmB{m: m, c: c, main: c.Main, sec: c.Sec, acc: c.Acc, metal: c.Metal, dark: c.Dark, glow: c.Glow, pc: c.PC, win: c.Glow.Scale(0.85), age: c.Age}
}

func (b *gdmB) box(x, y, z0, hx, hy, h float64, col RGB) {
	b.m.BevelBox(WorldFrame().At(x, y, z0+h/2), hx, hy, h/2, math.Min(0.012, math.Min(hx, math.Min(hy, h/2))*0.4), col, col.Scale(1.12))
	if col.R+col.G+col.B > 0.6 {
		b.dress(x, y, z0, hx, hy, h, col)
	}
}

func (b *gdmB) boxR(x, y, z0, hx, hy, h, a float64, col RGB) {
	b.m.BevelBox(WorldFrame().At(x, y, z0+h/2).Yaw(a), hx, hy, h/2, math.Min(0.012, math.Min(hx, math.Min(hy, h/2))*0.4), col, col.Scale(1.12))
}

func (b *gdmB) slab(hx, hy, h float64, col RGB) {
	b.box(0, 0, 0, hx, hy, h, col)
	b.slabDress(hx, hy, h)
}

func (b *gdmB) ngon(x, y, z0, h, r0, r1 float64, n int, rot float64, col RGB) {
	sec := func(r float64) [][2]float64 {
		o := make([][2]float64, n)
		for i := range o {
			a := rot + float64(i)/float64(n)*2*math.Pi
			o[i] = [2]float64{math.Cos(a) * r, math.Sin(a) * r}
		}
		return o
	}
	f := Frame{O: v3(x, y, z0), X: v3(0, 0, 1), Y: v3(1, 0, 0), Z: v3(0, 1, 0)}
	b.m.LoftF(f, []float64{0, h}, [][][2]float64{sec(r0), sec(r1)}, col, true)
	if col.R+col.G+col.B > 0.6 && n >= 5 && math.Max(r0, r1) >= 0.06 {
		b.ringDress(x, y, z0, n, rot, col, [][2]float64{{0, r0}, {h, r1}})
	}
}

func (b *gdmB) stack(x, y, z0 float64, n int, rot float64, col RGB, prof ...[2]float64) {
	xs := make([]float64, len(prof))
	secs := make([][][2]float64, len(prof))
	for i, p := range prof {
		xs[i] = p[0]
		o := make([][2]float64, n)
		for j := range o {
			a := rot + float64(j)/float64(n)*2*math.Pi
			o[j] = [2]float64{math.Cos(a) * p[1], math.Sin(a) * p[1]}
		}
		secs[i] = o
	}
	f := Frame{O: v3(x, y, z0), X: v3(0, 0, 1), Y: v3(1, 0, 0), Z: v3(0, 1, 0)}
	b.m.LoftF(f, xs, secs, col, true)
	if col.R+col.G+col.B > 0.6 && n >= 5 {
		b.ringDress(x, y, z0, n, rot, col, prof)
	}
}

func (b *gdmB) rectStack(x, y, z0, ch float64, col RGB, prof ...[3]float64) {
	xs := make([]float64, len(prof))
	secs := make([][][2]float64, len(prof))
	for i, p := range prof {
		xs[i] = p[0]
		secs[i] = secOctC(p[1]*2, p[2]*2, math.Min(ch, math.Min(p[1], p[2])*0.8))
	}
	f := Frame{O: v3(x, y, z0), X: v3(0, 0, 1), Y: v3(1, 0, 0), Z: v3(0, 1, 0)}
	b.m.LoftF(f, xs, secs, col, true)
	if col.R+col.G+col.B > 0.6 {
		b.rectDress(x, y, z0, col, prof)
	}
}

func (b *gdmB) pipe(a, c V3, r float64, col RGB) {
	b.m.Rod(a, c, r, r, 6, col)
}

func (b *gdmB) winX(x, y0, y1, z, hh float64, n int) {
	w := (y1 - y0) / float64(n)
	sg := 1.0
	if x < 0 {
		sg = -1
	}
	for i := 0; i < n; i++ {
		yc := y0 + (float64(i)+0.5)*w
		b.window(func(u, v, off float64) V3 {
			return v3(x+sg*off, yc+u, z+v)
		}, w*0.36, hh, i, z)
	}
}

func (b *gdmB) winY(y, x0, x1, z, hh float64, n int) {
	w := (x1 - x0) / float64(n)
	sg := 1.0
	if y < 0 {
		sg = -1
	}
	for i := 0; i < n; i++ {
		xc := x0 + (float64(i)+0.5)*w
		b.window(func(u, v, off float64) V3 {
			return v3(xc+u, y+sg*off, z+v)
		}, w*0.36, hh, i, z+xc)
	}
}

func (b *gdmB) window(P func(u, v, off float64) V3, hw, hh float64, i int, seed float64) {
	o := b.m.SetMat(MatFlat)
	f := hw*0.22 + 0.003
	b.m.Face(b.dark, P(-hw-f, -hh-f, 0.002), P(hw+f, -hh-f, 0.002), P(hw+f, hh+f, 0.002), P(-hw-f, hh+f, 0.002))
	k := dtHash(i*5+3, int(seed*97))
	if k < 0.22 {
		b.m.Face(hexc(0x1c2a38), P(-hw, -hh, 0.004), P(hw, -hh, 0.004), P(hw, hh, 0.004), P(-hw, hh, 0.004))
	} else {
		b.m.Glow(b.win.Scale(0.65+0.45*k), P(-hw, -hh, 0.004), P(hw, -hh, 0.004), P(hw, hh, 0.004), P(-hw, hh, 0.004))
	}
	if hw > 0.012 {
		b.m.Face(b.dark, P(-0.0025, -hh, 0.005), P(0.0025, -hh, 0.005), P(0.0025, hh, 0.005), P(-0.0025, hh, 0.005))
	}
	b.m.SetMat(MatMetal)
	sl := b.metal.Scale(1.1)
	b.m.Face(sl, P(-hw-f, -hh-f, 0.002), P(hw+f, -hh-f, 0.002), P(hw+f, -hh-f, 0.012), P(-hw-f, -hh-f, 0.012))
	b.wbox(P, -hw-f*1.2, hw+f*1.2, -hh-f-0.006, -hh-f, 0.002, 0.014, sl)
	b.wbox(P, -hw-f*1.3, hw+f*1.3, hh+f, hh+f+0.007, 0.002, 0.016, b.metal.Scale(0.9))
	for _, s := range []float64{-1, 1} {
		b.wbox(P, s*(hw+f*0.5)-f*0.5, s*(hw+f*0.5)+f*0.5, -hh-f, hh+f, 0.002, 0.008, b.dark.Scale(1.3))
	}
	b.m.SetMat(o)
}

func (b *gdmB) doorX(x, y, z0, hw, h float64, col RGB) {
	sg := 1.0
	if x < 0 {
		sg = -1
	}
	b.m.BevelBox(WorldFrame().At(x, y, z0+h/2), 0.006, hw, h/2, 0, b.dark, b.dark)
	n := int(math.Max(3, h/0.035))
	for i := 0; i < n; i++ {
		z := z0 + (float64(i)+0.5)*h/float64(n)
		b.m.BevelBox(WorldFrame().At(x+sg*0.006, y, z), 0.004, hw*0.94, h/float64(n)*0.36, 0, col.Scale(0.8), col)
	}
	b.m.BevelBox(WorldFrame().At(x+sg*0.004, y, z0+h+0.012), 0.012, hw*1.08, 0.012, 0.003, col, col.Scale(1.1))
	for _, s := range []float64{-1, 1} {
		b.m.BevelBox(WorldFrame().At(x+sg*0.004, y+s*(hw+0.008), z0+h/2), 0.008, 0.007, h/2, 0, b.metal, b.metal)
		b.lamp(x+sg*0.014, y+s*(hw+0.008), z0+h*0.8, 0.007, ternRGB(s > 0, hexc(0x60ff90), hexc(0xffb030)))
	}
}

func (b *gdmB) doorY(y, x, z0, hw, h float64, col RGB) {
	sg := 1.0
	if y < 0 {
		sg = -1
	}
	b.m.BevelBox(WorldFrame().At(x, y, z0+h/2), hw, 0.006, h/2, 0, b.dark, b.dark)
	n := int(math.Max(3, h/0.035))
	for i := 0; i < n; i++ {
		z := z0 + (float64(i)+0.5)*h/float64(n)
		b.m.BevelBox(WorldFrame().At(x, y+sg*0.006, z), hw*0.94, 0.004, h/float64(n)*0.36, 0, col.Scale(0.8), col)
	}
	b.m.BevelBox(WorldFrame().At(x, y+sg*0.004, z0+h+0.012), hw*1.08, 0.012, 0.012, 0.003, col, col.Scale(1.1))
	for _, s := range []float64{-1, 1} {
		b.m.BevelBox(WorldFrame().At(x+s*(hw+0.008), y+sg*0.004, z0+h/2), 0.007, 0.008, h/2, 0, b.metal, b.metal)
		b.lamp(x+s*(hw+0.008), y+sg*0.014, z0+h*0.8, 0.007, ternRGB(s > 0, hexc(0x60ff90), hexc(0xffb030)))
	}
}

func (b *gdmB) hazard(x0, x1, y, hw, z float64) {
	n := int(math.Max(2, (x1-x0)/0.045))
	for i := 0; i < n; i++ {
		col := hexc(0xe8c23a)
		if i%2 == 1 {
			col = hexc(0x23262b)
		}
		xc := x0 + (float64(i)+0.5)*(x1-x0)/float64(n)
		b.m.BevelBox(WorldFrame().At(xc, y, z), (x1-x0)/float64(n)/2, hw, 0.003, 0, col, col)
	}
}

func (b *gdmB) lamp(x, y, z, r float64, col RGB) {
	b.m.GlowDot(col, v3(x, y, z), r)
}

func (b *gdmB) dish(x, y, z0, h, r, yaw float64) {
	b.pipe(v3(x, y, z0), v3(x, y, z0+h), r*0.12, b.metal)
	b.box(x, y, z0, r*0.3, r*0.3, h*0.25, b.dark)
	d := v3(math.Cos(yaw)*0.75, math.Sin(yaw)*0.75, 0.66).Norm()
	c := v3(x, y, z0+h)
	b.m.LatheAxis(c, d, r*0.42, [][2]float64{{0, r * 0.16}, {0.45, r * 0.62}, {1, r}}, 8, b.main.Scale(1.05), false)
	b.m.LatheAxis(c, d, r*0.4, [][2]float64{{0, r * 0.13}, {0.45, r * 0.58}, {1, r * 0.96}}, 8, b.dark.Scale(1.6), true)
	b.m.Rod(c, c.Add(d.Mul(r*0.8)), r*0.035, r*0.02, 5, b.metal)
	b.m.GlowDot(b.glow, c.Add(d.Mul(r*0.82)), r*0.07)
}

func (b *gdmB) mast(x, y, z0, h, w float64, lamp RGB) {
	for _, s := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		b.m.Rod(v3(x+s[0]*w, y+s[1]*w, z0), v3(x+s[0]*w*0.25, y+s[1]*w*0.25, z0+h), 0.006, 0.004, 4, b.metal)
	}
	for i := 1; i <= 3; i++ {
		t := float64(i) / 4
		ww := w * (1 - 0.75*t)
		z := z0 + h*t
		b.m.BevelBox(WorldFrame().At(x, y, z), ww+0.004, ww+0.004, 0.004, 0, b.metal, b.metal)
	}
	b.m.Rod(v3(x, y, z0+h), v3(x, y, z0+h*1.28), 0.004, 0.002, 4, b.metal)
	b.m.BevelBox(WorldFrame().At(x, y, z0+h*1.08), 0.003, w*1.3, 0.003, 0, b.metal, b.metal)
	b.m.GlowDot(lamp, v3(x, y, z0+h*1.3), 0.012)
}

func (b *gdmB) spike(p, d V3, l, r float64, col RGB) {
	b.m.LatheAxis(p, d.Norm(), l, [][2]float64{{0, r}, {0.25, r * 0.8}, {1, 0.001}}, 4, col, true)
}

func (b *gdmB) tank(x, y, z0, h, r float64, col, band RGB) {
	b.stack(x, y, z0, 8, math.Pi/8, col, [2]float64{0, r}, [2]float64{h * 0.86, r}, [2]float64{h, r * 0.62})
	b.ngon(x, y, z0+h*0.22, h*0.05, r*1.04, r*1.04, 8, math.Pi/8, band)
	b.ngon(x, y, z0+h*0.62, h*0.05, r*1.04, r*1.04, 8, math.Pi/8, band)
	b.ngon(x, y, z0+h, h*0.05, r*0.3, r*0.3, 6, 0, b.metal)
}

func (b *gdmB) archHall(x, y, z0, hx, hy, hw, hr float64, wall, roof RGB) {
	prof := [][2]float64{{-hy, 0}, {hy, 0}, {hy, hw}, {hy * 0.72, hw + hr*0.62}, {hy * 0.3, hw + hr}, {-hy * 0.3, hw + hr}, {-hy * 0.72, hw + hr*0.62}, {-hy, hw}}
	f := Frame{O: v3(x, y, z0), X: v3(0, 1, 0), Y: v3(1, 0, 0), Z: v3(0, 0, 1)}
	b.m.Extrude(f, prof, -hx, hx, 0.006, roof, wall)
	if wall.R+wall.G+wall.B > 0.6 {
		b.capGrid(func(u, v float64) V3 {
			return v3(x+hx+0.0015, y+u, z0+v)
		}, v3(1, 0, 0), prof, 0.1, wall)
	}
	n := int(math.Max(2, hx*2/0.14))
	for i := 0; i <= n; i++ {
		xx := -hx + float64(i)*2*hx/float64(n)
		rib := [][2]float64{{-hy * 1.02, hw * 0.9}, {hy * 1.02, hw * 0.9}, {hy * 1.02, hw}, {hy * 0.74, hw + hr*0.64}, {hy * 0.31, hw + hr*1.03}, {-hy * 0.31, hw + hr*1.03}, {-hy * 0.74, hw + hr*0.64}, {-hy * 1.02, hw}}
		b.m.Extrude(f, rib, xx-0.008, xx+0.008, 0, roof.Scale(0.78), roof.Scale(0.78))
	}
}

func (b *gdmB) gableHall(x, y, z0, hx, hy, hw, hr float64, wall, roof RGB) {
	f := Frame{O: v3(x, y, z0), X: v3(0, 1, 0), Y: v3(1, 0, 0), Z: v3(0, 0, 1)}
	b.ext(f, [][2]float64{{-hy, 0}, {hy, 0}, {hy, hw}, {0, hw + hr}, {-hy, hw}}, -hx, hx, 0.005, wall, wall)
	b.ext(f, [][2]float64{{-hy * 1.12, hw * 0.94}, {-hy * 1.12, hw*0.94 + 0.012}, {0, hw + hr + 0.02}, {hy * 1.12, hw*0.94 + 0.012}, {hy * 1.12, hw * 0.94}, {0, hw + hr}}, -hx*1.04, hx*1.04, 0, roof, roof.Scale(0.9))
}

func (b *gdmB) prof(y, hy float64, col, cap RGB, pts ...[2]float64) {
	b.m.Extrude(WorldFrame().At(0, y, 0), pts, -hy, hy, 0.006, col, cap)
	if col.R+col.G+col.B > 0.6 {
		b.profDress(y, hy, col, pts)
	}
}

func (b *gdmB) plan(z0, z1 float64, col, top RGB, pts ...[2]float64) {
	b.m.ExtrudeZ(WorldFrame(), pts, z0, z1, 0.005, col, top)
	if col.R+col.G+col.B > 0.6 {
		b.planDress(z0, z1, col, top, pts)
	}
}

func (b *gdmB) gantry(x, hy, z0, h float64, col RGB) {
	for _, s := range []float64{-1, 1} {
		b.box(x, s*hy, z0, 0.014, 0.014, h, b.metal)
		b.m.Rod(v3(x-0.06, s*hy, z0), v3(x, s*hy, z0+h*0.7), 0.006, 0.006, 4, b.metal)
		b.m.Rod(v3(x+0.06, s*hy, z0), v3(x, s*hy, z0+h*0.7), 0.006, 0.006, 4, b.metal)
	}
	b.box(x, 0, z0+h, 0.024, hy+0.02, 0.03, col)
	b.box(x, hy*0.3, z0+h-0.03, 0.03, 0.03, 0.03, b.dark)
	b.pipe(v3(x, hy*0.3, z0+h-0.03), v3(x, hy*0.3, z0+h*0.45), 0.004, b.metal)
	b.box(x, hy*0.3, z0+h*0.4, 0.02, 0.02, 0.02, hexc(0xe8c23a))
}

func (b *gdmB) emblemEFF(x, y, z, r, sg float64) {
	fr := WorldFrame().At(x, y, z)
	b.m.BevelBox(fr, 0.005, r, r, 0, b.sec, b.sec)
	gold := hexc(0xe6c552)
	b.m.BevelBox(fr.At(sg*0.004, 0, 0), 0.004, r*0.2, r*0.8, 0, gold, gold)
	b.m.BevelBox(fr.At(sg*0.004, 0, r*0.15), 0.004, r*0.8, r*0.18, 0, gold, gold)
	b.m.BevelBox(fr.At(sg*0.005, 0, r*0.15), 0.004, r*0.3, r*0.3, 0, hexc(0xf2f2ea), hexc(0xf2f2ea))
}

func (b *gdmB) emblemDuv(x, y, z, r, sg float64) {
	gold := hexc(0xdcb04a)
	f := Frame{O: v3(x, y, z), X: v3(0, 1, 0), Y: v3(sg, 0, 0), Z: v3(0, 0, 1)}
	b.m.Extrude(f, [][2]float64{{-r, r * 0.7}, {r, r * 0.7}, {r, -r * 0.2}, {0, -r}, {-r, -r * 0.2}}, 0, 0.006, 0, b.sec.Scale(0.9), b.sec.Scale(0.9))
	b.m.Extrude(f, [][2]float64{{0, r * 0.62}, {r * 0.16, r * 0.1}, {0, -r * 0.8}, {-r * 0.16, r * 0.1}}, 0.006, 0.011, 0, gold, gold)
	for _, s := range []float64{-1, 1} {
		b.m.Extrude(f, [][2]float64{{s * r * 0.2, r * 0.05}, {s * r * 0.8, r * 0.52}, {s * r * 0.62, r * 0.05}, {s * r * 0.3, -r * 0.3}}, 0.006, 0.011, 0, gold, gold)
	}
}

func (b *gdmB) emblemBort(x, y, z, r float64) {
	b.m.Torus(v3(x, y, z), v3(1, 0, 0), r, r*0.14, 6, 4, b.glow.Scale(0.8))
	b.m.GlowDot(b.glow, v3(x+0.004, y, z), r*0.4)
}

func (b *gdmB) teamFlag(x, y, z0, h float64) {
	b.pipe(v3(x, y, z0), v3(x, y, z0+h), 0.005, b.metal)
	b.m.BevelBox(WorldFrame().At(x-h*0.16, y, z0+h*0.84), h*0.16, 0.003, h*0.11, 0, b.pc, b.pc)
}

func (b *gdmB) teamBand(x, y, z, hx, hy float64) {
	b.m.BevelBox(WorldFrame().At(x, y, z), hx+0.004, hy+0.004, 0.012, 0.002, b.pc, b.pc)
}

func (b *gdmB) fence(x0, y0, x1, y1, z0, h float64, post, rail RGB, gap0, gap1 float64, spike bool) {
	seg := func(ax, ay, bx, by float64) {
		l := math.Hypot(bx-ax, by-ay)
		n := int(math.Max(1, math.Round(l/0.1)))
		for i := 0; i <= n; i++ {
			t := float64(i) / float64(n)
			px, py := ax+(bx-ax)*t, ay+(by-ay)*t
			b.box(px, py, z0, 0.009, 0.009, h, post)
			if spike {
				b.spike(v3(px, py, z0+h), v3(0, 0, 1), h*0.45, 0.011, post.Scale(1.2))
			}
		}
		for _, zz := range []float64{0.45, 0.85} {
			b.m.Rod(v3(ax, ay, z0+h*zz), v3(bx, by, z0+h*zz), 0.005, 0.005, 4, rail)
		}
	}
	seg(x0, y0, x1, y0)
	seg(x0, y0, x0, y1)
	seg(x1, y0, x1, y1)
	if gap1 > gap0 {
		seg(x0, y1, gap0, y1)
		seg(gap1, y1, x1, y1)
	} else {
		seg(x0, y1, x1, y1)
	}
}

func (b *gdmB) padDress(r float64) {
	for i, c := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		x, y := c[0]*r, c[1]*r
		switch b.c.F.Key {
		case "sn_league":
			b.box(x, y, 0.03, 0.03, 0.03, 0.07, b.main)
			b.box(x, y, 0.1, 0.034, 0.034, 0.012, hexc(0xe8c23a))
			b.lamp(x, y, 0.125, 0.012, hexc(0xfff0a0))
		case "sn_rebels":
			b.ngon(x, y, 0.03, 0.05, 0.035, 0.03, 8, 0, b.sec)
			b.spike(v3(x, y, 0.08), v3(c[0]*0.3, c[1]*0.3, 1), 0.1, 0.018, b.main.Scale(1.15))
		default:
			b.ngon(x, y, 0.03, 0.08, 0.03, 0.026, 6, 0, b.sec)
			b.lamp(x, y, 0.12, 0.014, b.glow)
		}
		if i%2 == 0 {
			b.box(x*0.45, y, 0.03, 0.05, 0.03, 0.04, b.metal)
			b.box(x*0.45, y, 0.07, 0.04, 0.022, 0.006, b.dark)
		} else {
			b.box(x, y*0.4, 0.03, 0.025, 0.045, 0.03, b.dark.Scale(1.6))
			b.pipe(v3(x, y*0.4, 0.045), v3(x*0.5, y*0.2, 0.045), 0.006, b.metal)
		}
	}
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		b.m.Stud(v3(r*0.7*math.Cos(a), r*0.7*math.Sin(a), 0.03), v3(0, 0, 1), 0.01, 0.006, b.metal)
	}
}

func (b *gdmB) wbox(P func(u, v, off float64) V3, u0, u1, v0, v1, o0, o1 float64, col RGB) {
	q := func(u, v, o float64) V3 {
		return P(u, v, o)
	}
	b.m.Face(col, q(u0, v0, o1), q(u1, v0, o1), q(u1, v1, o1), q(u0, v1, o1))
	b.m.Face(col.Scale(1.1), q(u0, v1, o0), q(u1, v1, o0), q(u1, v1, o1), q(u0, v1, o1))
	b.m.Face(col.Scale(0.8), q(u0, v0, o0), q(u1, v0, o0), q(u1, v0, o1), q(u0, v0, o1))
	b.m.Face(col.Scale(0.9), q(u0, v0, o0), q(u0, v1, o0), q(u0, v1, o1), q(u0, v0, o1))
	b.m.Face(col.Scale(0.9), q(u1, v0, o0), q(u1, v1, o0), q(u1, v1, o1), q(u1, v0, o1))
}

func gdmDuvBld(b *gdmB, k BKind) bool {
	G, M := b.main, b.sec
	dk := b.main.Scale(0.62)
	gold := hexc(0xdcb04a)
	rock := hexc(0x6e665c)
	base := func() {
		b.slab(0.49, 0.49, 0.03, b.dark.Scale(1.5))
	}
	up := v3(0, 0, 1)
	helm := func(x, y, z0, r, h float64, col RGB) {
		b.stack(x, y, z0, 8, math.Pi/8, col, [2]float64{0, r}, [2]float64{h * 0.42, r}, [2]float64{h * 0.7, r * 0.86}, [2]float64{h * 0.9, r * 0.55}, [2]float64{h, r * 0.2})
		b.ngon(x, y, z0+h*0.3, h*0.1, r*1.03, r*1.03, 8, math.Pi/8, b.dark)
		b.lamp(x+r*0.75, y+r*0.75, z0+h*0.35, r*0.16, b.glow)
		b.ngon(x, y, z0+h*0.42, h*0.03, r*1.05, r*1.05, 8, math.Pi/8, col.Scale(1.15))
	}
	skirt := func(x, y, z0, hx, hy, h float64, col RGB) {
		b.rectStack(x, y, z0, 0.03, col, [3]float64{0, hx * 1.18, hy * 1.18}, [3]float64{h * 0.35, hx * 1.05, hy * 1.05}, [3]float64{h, hx, hy})
	}
	spire := func(x, y, z0, r, h float64, col RGB) {
		b.stack(x, y, z0, 4, math.Pi/4, col, [2]float64{0, r}, [2]float64{h * 0.5, r * 0.8}, [2]float64{h * 0.56, r * 1.1}, [2]float64{h * 0.6, r * 0.7}, [2]float64{h, 0.003})
	}
	hose := func(a, c V3, sag float64) {
		mid := a.Add(c).Mul(0.5).Add(v3(0, 0, -sag))
		b.m.TubePath(Spline([]V3{a, mid, c}, 4), 0.014, 0.014, 6, hexc(0x3c3f42))
	}
	switch k {
	case BTownCenter:
		base()
		skirt(0, 0, 0.03, 0.38, 0.38, 0.12, dk)
		b.box(0, 0, 0.15, 0.32, 0.32, 0.1, G)
		b.teamBand(0, 0, 0.24, 0.32, 0.32)
		helm(-0.04, 0, 0.25, 0.22, 0.34, G)
		b.m.HDLimb(v3(0.02, 0, 0.56), v3(0.14, 0, 0.84), v3(1, 0, 0), 0.03, 0.05, 0.02, 0.035, 0.004, 0.006, 0.004, gold)
		for _, s := range []float64{-1, 1} {
			b.rectStack(0.02, s*0.36, 0.15, 0.03, M, [3]float64{0, 0.14, 0.1}, [3]float64{0.1, 0.15, 0.11}, [3]float64{0.18, 0.1, 0.07})
			for i := -1; i <= 1; i++ {
				b.spike(v3(0.02+float64(i)*0.08, s*0.4, 0.3), v3(0, s*0.5, 1), 0.12, 0.025, G.Scale(1.15))
			}
			hose(v3(0.1, s*0.12, 0.4), v3(0.2, s*0.3, 0.3), 0.04)
			b.winX(0.321, s*0.2-0.07, s*0.2+0.07, 0.2, 0.012, 3)
		}
		f := Frame{O: v3(0.32, 0, 0.03), X: v3(0, 1, 0), Y: v3(1, 0, 0), Z: up}
		b.ext(f, [][2]float64{{-0.1, 0}, {0.1, 0}, {0.1, 0.12}, {0, 0.2}, {-0.1, 0.12}}, 0, 0.08, 0.006, M, M)
		b.ext(f, [][2]float64{{-0.07, 0}, {0.07, 0}, {0.07, 0.1}, {0, 0.16}, {-0.07, 0.1}}, 0.08, 0.086, 0, b.dark, b.dark)
		b.emblemDuv(0.4, 0, 0.26, 0.05, 1)
		b.winY(0.321, -0.28, 0.28, 0.2, 0.012, 9)
		if b.age >= 2 {
			spire(-0.34, -0.34, 0.15, 0.05, 0.5, M)
			spire(-0.34, 0.34, 0.15, 0.05, 0.5, M)
		}
		b.teamFlag(0.44, 0.44, 0.03, 0.4)
	case BHouse:
		base()
		for i, p := range [][2]float64{{-0.24, -0.22}, {0.2, -0.14}, {-0.08, 0.24}} {
			h := 0.36 + float64(i)*0.05
			helm(p[0], p[1], 0.03, 0.17, h, []RGB{G, G.Scale(0.9), G}[i])
			b.spike(v3(p[0], p[1], 0.03+h*0.96), up, 0.1, 0.02, M)
			b.doorY(p[1]+0.158, p[0], 0.03, 0.03, 0.08, M)
		}
		b.box(-0.02, -0.18, 0.06, 0.1, 0.03, 0.05, dk)
		b.box(-0.16, 0.02, 0.06, 0.03, 0.1, 0.05, dk)
		hose(v3(0.2, -0.0, 0.2), v3(-0.0, 0.14, 0.2), 0.05)
		b.teamBand(-0.24, -0.22, 0.05, 0.13, 0.13)
		b.teamFlag(0.42, 0.4, 0.03, 0.36)
	case BLumber:
		base()
		skirt(-0.22, -0.1, 0.03, 0.2, 0.28, 0.2, G)
		b.gableHall(-0.22, -0.1, 0.23, 0.2, 0.28, 0.012, 0.1, G, M)
		for _, y := range []float64{-0.24, 0.0} {
			b.m.LatheAxis(v3(0.02, y, 0.14), v3(1, 0, 0), 0.3, [][2]float64{{0, 0.07}, {0.08, 0.085}, {0.92, 0.085}, {1, 0.07}}, 8, dk, true)
			for i := 0; i < 5; i++ {
				for j := 0; j < 4; j++ {
					a := float64(j)*math.Pi/2 + float64(i)*0.5
					b.spike(v3(0.06+float64(i)*0.055, y+0.08*math.Cos(a), 0.14+0.08*math.Sin(a)), v3(0, math.Cos(a), math.Sin(a)), 0.035, 0.012, b.metal)
				}
			}
		}
		b.box(0.17, -0.12, 0.03, 0.17, 0.27, 0.04, M)
		spire(-0.34, 0.3, 0.03, 0.06, 0.6, dk)
		for i := 0; i < 6; i++ {
			b.box(0.14+float64(i%3)*0.09, 0.32, 0.03+float64(i/3)*0.052, 0.04, 0.07, 0.048, hexc(0x2b2e33))
		}
		b.m.HDLimb(v3(-0.04, 0.2, 0.03), v3(0.02, 0.26, 0.36), v3(1, 0, 0), 0.05, 0.05, 0.04, 0.04, 0.03, 0.03, 0.008, M)
		b.m.HDLimb(v3(0.02, 0.26, 0.36), v3(0.24, 0.3, 0.26), up, 0.03, 0.03, 0.025, 0.025, 0.02, 0.02, 0.006, G)
		for _, s := range []float64{-1, 1} {
			b.spike(v3(0.24, 0.3+s*0.012, 0.26), v3(0.4, s*0.5, -1), 0.08, 0.01, b.metal)
		}
		b.winX(-0.019, -0.3, 0.1, 0.17, 0.012, 5)
		b.teamFlag(0.44, -0.44, 0.03, 0.36)
	case BMining:
		base()
		b.stack(-0.2, -0.2, 0.03, 7, 0.4, rock, [2]float64{0, 0.24}, [2]float64{0.12, 0.26}, [2]float64{0.26, 0.2}, [2]float64{0.36, 0.1}, [2]float64{0.4, 0.02})
		b.stack(-0.38, 0.02, 0.03, 5, 1, rock.Scale(0.9), [2]float64{0, 0.1}, [2]float64{0.12, 0.08}, [2]float64{0.18, 0.01})
		for i := 0; i < 3; i++ {
			a := float64(i)*2*math.Pi/3 + 0.3
			b.m.Rod(v3(-0.2+0.2*math.Cos(a), -0.2+0.2*math.Sin(a), 0.3), v3(-0.2, -0.2, 0.74), 0.012, 0.01, 5, b.metal)
		}
		b.box(-0.2, -0.2, 0.7, 0.04, 0.04, 0.06, M)
		b.m.LatheAxis(v3(-0.2, -0.2, 0.7), v3(0, 0, -1), 0.3, [][2]float64{{0, 0.025}, {0.8, 0.02}, {1, 0.002}}, 6, b.metal, true)
		b.stack(0.22, 0.22, 0.03, 8, math.Pi/8, G, [2]float64{0, 0.17}, [2]float64{0.1, 0.19}, [2]float64{0.3, 0.1}, [2]float64{0.5, 0.06}, [2]float64{0.52, 0.075}, [2]float64{0.56, 0.075})
		b.ngon(0.22, 0.22, 0.12, 0.03, 0.2, 0.19, 8, math.Pi/8, M)
		b.lamp(0.4, 0.22, 0.1, 0.03, hexc(0xff8a4a))
		b.spike(v3(0.22, 0.38, 0.2), v3(0, 1, 1), 0.1, 0.02, M)
		b.spike(v3(0.38, 0.38, 0.2), v3(1, 1, 1), 0.1, 0.02, M)
		b.prof(0.0, 0.03, dk, dk, [2]float64{-0.02, 0.22}, [2]float64{0.2, 0.3}, [2]float64{0.2, 0.33}, [2]float64{-0.02, 0.25})
		for i := 0; i < 3; i++ {
			b.box(0.1+float64(i)*0.11, -0.3, 0.03, 0.04, 0.035, 0.05, M)
			b.box(0.1+float64(i)*0.11, -0.3, 0.08, 0.03, 0.025, 0.015, rock.Scale(1.2))
		}
		b.box(0.22, -0.3, 0.03, 0.2, 0.012, 0.012, b.metal)
		b.teamFlag(0.44, -0.44, 0.03, 0.36)
	case BMill:
		base()
		for i, x := range []float64{-0.3, -0.06, 0.18} {
			h := 0.42 + float64(i%2)*0.08
			b.stack(x, -0.24, 0.03, 8, math.Pi/8, G, [2]float64{0, 0.085}, [2]float64{h * 0.6, 0.085}, [2]float64{h * 0.72, 0.105}, [2]float64{h * 0.9, 0.05}, [2]float64{h, 0.012})
			b.ngon(x, -0.24, 0.03+h*0.58, 0.02, 0.09, 0.09, 8, math.Pi/8, M)
			b.spike(v3(x, -0.24, 0.03+h), up, 0.08, 0.014, gold)
		}
		b.gableHall(0.0, 0.2, 0.03, 0.34, 0.15, 0.12, 0.1, G, M)
		b.doorX(0.341, 0.2, 0.03, 0.08, 0.1, M)
		b.winY(0.351, -0.3, 0.3, 0.1, 0.012, 7)
		hose(v3(-0.3, -0.16, 0.2), v3(-0.2, 0.06, 0.16), 0.06)
		hose(v3(0.18, -0.16, 0.2), v3(0.1, 0.06, 0.16), 0.06)
		b.emblemDuv(0.342, 0.2, 0.2, 0.03, 1)
		b.teamFlag(0.44, 0.44, 0.03, 0.36)
	case BFarm, BPasture, BFishTrap:
		b.slab(0.49, 0.49, 0.02, b.dark.Scale(1.5))
		glass := hexc(0xb0c8a8)
		for i := 0; i < 3; i++ {
			y := -0.32 + float64(i)*0.32
			b.box(0, y, 0.02, 0.44, 0.13, 0.02, dk)
			for j := 0; j < 9; j++ {
				b.box(-0.4+float64(j)*0.1, y, 0.04, 0.03, 0.1, 0.025, hexc(0x6a9a40))
			}
			f := Frame{O: v3(0, y, 0.04), X: v3(0, 1, 0), Y: v3(1, 0, 0), Z: up}
			for j := 0; j <= 3; j++ {
				x := -0.44 + float64(j)*0.293
				b.ext(f, [][2]float64{{-0.14, 0}, {-0.12, 0.07}, {0, 0.13}, {0.12, 0.07}, {0.14, 0}, {0.125, 0}, {0.108, 0.062}, {0, 0.115}, {-0.108, 0.062}, {-0.125, 0}}, x-0.008, x+0.008, 0, M, M)
			}
			b.bevel(WorldFrame().At(0, y-0.06, 0.1).Roll(-0.5), 0.43, 0.065, 0.003, 0, glass, glass)
			b.spike(v3(-0.45, y, 0.17), up, 0.07, 0.014, G)
			b.spike(v3(0.45, y, 0.17), up, 0.07, 0.014, G)
		}
	case BDock:
		for _, y := range []float64{-0.38, 0.38} {
			b.box(0, y, 0, 0.47, 0.09, 0.07, dk)
			for i := 0; i < 4; i++ {
				b.spike(v3(-0.36+float64(i)*0.24, y, 0.07), up, 0.1, 0.02, M)
			}
		}
		b.box(-0.28, 0, 0, 0.2, 0.3, 0.07, dk)
		f := Frame{O: v3(-0.28, 0, 0.07), X: v3(0, 1, 0), Y: v3(1, 0, 0), Z: up}
		b.ext(f, [][2]float64{{-0.28, 0}, {0.28, 0}, {0.28, 0.1}, {0.18, 0.2}, {0, 0.24}, {-0.18, 0.2}, {-0.28, 0.1}}, -0.2, 0.2, 0.008, G, G)
		b.ext(f, [][2]float64{{-0.2, 0}, {0.2, 0}, {0.2, 0.08}, {0.12, 0.15}, {-0.12, 0.15}, {-0.2, 0.08}}, 0.2, 0.206, 0, b.dark, b.dark)
		b.box(0.1, 0, 0, 0.18, 0.2, 0.012, hexc(0x1c2a34))
		b.prof(0, 0.07, M, M, [2]float64{-0.02, 0.0}, [2]float64{0.4, 0.0}, [2]float64{0.36, 0.05}, [2]float64{0.02, 0.05})
		b.prof(0, 0.03, M, M, [2]float64{0.12, 0.05}, [2]float64{0.24, 0.05}, [2]float64{0.21, 0.13}, [2]float64{0.14, 0.13})
		b.lamp(0.245, 0, 0.1, 0.014, b.glow)
		helm(-0.34, 0, 0.3, 0.09, 0.16, M)
		b.spike(v3(-0.34, 0, 0.45), up, 0.1, 0.016, gold)
		b.emblemDuv(-0.074, 0, 0.27, 0.035, 1)
		b.teamFlag(-0.44, 0.44, 0.07, 0.36)
	case BBarracks:
		base()
		skirt(-0.26, 0, 0.03, 0.18, 0.34, 0.3, G)
		b.gableHall(-0.26, 0, 0.33, 0.18, 0.34, 0.012, 0.1, G, M)
		f := Frame{O: v3(-0.06, 0, 0.03), X: v3(0, 1, 0), Y: v3(1, 0, 0), Z: up}
		b.ext(f, [][2]float64{{-0.3, 0}, {-0.2, 0}, {-0.2, 0.5}, {0, 0.76}, {0.2, 0.5}, {0.2, 0}, {0.3, 0}, {0.3, 0.52}, {0, 0.9}, {-0.3, 0.52}}, 0, 0.42, 0.008, G, M)
		for _, s := range []float64{-1, 1} {
			for i := 0; i < 3; i++ {
				b.spike(v3(0.04+float64(i)*0.14, s*0.3, 0.5), v3(0, s, 0.6), 0.1, 0.022, M)
				b.box(0.14, s*0.19, 0.18+float64(i)*0.16, 0.18, 0.02, 0.01, b.metal)
			}
		}
		b.spike(v3(0.15, 0, 0.92), up, 0.14, 0.025, gold)
		b.emblemDuv(0.364, 0, 0.78, 0.04, 1)
		zg := hexc(0x5f8a52)
		b.box(0.14, 0, 0.03, 0.06, 0.1, 0.2, dk)
		b.box(0.14, 0, 0.23, 0.075, 0.12, 0.15, zg)
		b.box(0.2, 0, 0.26, 0.02, 0.06, 0.08, dk)
		b.stack(0.15, 0, 0.4, 8, math.Pi/8, zg, [2]float64{0, 0.055}, [2]float64{0.05, 0.06}, [2]float64{0.09, 0.045}, [2]float64{0.11, 0.015})
		b.ngon(0.15, 0, 0.435, 0.015, 0.062, 0.062, 8, math.Pi/8, b.dark)
		b.lamp(0.21, 0, 0.443, 0.012, b.glow)
		b.box(0.14, -0.16, 0.3, 0.05, 0.02, 0.12, zg)
		b.stack(0.14, 0.16, 0.34, 8, 0, zg, [2]float64{0, 0.05}, [2]float64{0.04, 0.05}, [2]float64{0.07, 0.02})
		b.spike(v3(0.14, 0.19, 0.39), v3(0, 0.6, 1), 0.06, 0.014, zg)
		hose(v3(0.2, -0.08, 0.24), v3(0.2, 0.08, 0.24), 0.03)
		b.winY(0.341, -0.42, -0.1, 0.2, 0.012, 5)
		b.teamFlag(0.44, 0.44, 0.03, 0.36)
	case BStable:
		base()
		b.rectStack(-0.1, 0, 0.03, 0.05, G, [3]float64{0, 0.38, 0.44}, [3]float64{0.08, 0.34, 0.4}, [3]float64{0.2, 0.3, 0.36}, [3]float64{0.26, 0.2, 0.26}, [3]float64{0.28, 0.1, 0.14})
		b.ngon(-0.1, 0, 0.3, 0.03, 0.09, 0.09, 8, math.Pi/8, b.dark)
		b.lamp(-0.02, 0.07, 0.32, 0.03, b.glow)
		for _, y := range []float64{-0.2, 0.2} {
			f := Frame{O: v3(0.2, y, 0.03), X: v3(0, 1, 0), Y: v3(1, 0, 0), Z: up}
			b.ext(f, [][2]float64{{-0.11, 0}, {0.11, 0}, {0.11, 0.1}, {0, 0.19}, {-0.11, 0.1}}, 0, 0.07, 0.006, M, M)
			b.ext(f, [][2]float64{{-0.08, 0}, {0.08, 0}, {0.08, 0.09}, {0, 0.15}, {-0.08, 0.09}}, 0.07, 0.076, 0, b.dark, b.dark)
		}
		b.ngon(0.38, 0, 0.03, 0.02, 0.1, 0.1, 8, math.Pi/8, dk)
		b.m.Torus(v3(0.38, 0, 0.055), up, 0.075, 0.008, 8, 4, b.glow.Scale(0.8))
		spire(-0.4, -0.38, 0.03, 0.045, 0.56, M)
		spire(-0.4, 0.38, 0.03, 0.045, 0.56, M)
		b.emblemDuv(0.272, 0, 0.26, 0.035, 1)
		b.winY(0.401, -0.36, 0.1, 0.12, 0.012, 6)
		b.teamBand(-0.1, 0, 0.23, 0.3, 0.36)
	case BBlacksmith:
		base()
		skirt(-0.18, -0.1, 0.03, 0.26, 0.28, 0.2, G)
		b.gableHall(-0.18, -0.1, 0.23, 0.26, 0.28, 0.012, 0.09, G, M)
		for _, y := range []float64{-0.26, 0.06} {
			spire(-0.34, y, 0.24, 0.05, 0.42, dk)
		}
		b.doorX(0.081, -0.1, 0.03, 0.1, 0.12, M)
		b.lamp(0.09, -0.1, 0.18, 0.024, hexc(0xff7a3a))
		b.pipe(v3(0.28, 0.3, 0.03), v3(0.28, 0.3, 0.34), 0.012, b.metal)
		b.ext(Frame{O: v3(0.28, 0.3, 0.3), X: v3(1, 0, 0), Y: v3(0, 1, 0), Z: up}, [][2]float64{{0, 0.05}, {0.12, 0.09}, {0.15, 0}, {0.12, -0.09}, {0, -0.05}}, -0.008, 0.008, 0, hexc(0xff9a3a), hexc(0xffc060))
		b.box(0.28, 0.3, 0.03, 0.06, 0.06, 0.03, dk)
		for i := 0; i < 3; i++ {
			b.bevel(WorldFrame().At(0.26+float64(i)*0.07, -0.34, 0.11).Roll(0.2), 0.028, 0.006, 0.08, 0, []RGB{G, M, G}[i], G)
			b.spike(v3(0.26+float64(i)*0.07, -0.33, 0.14), v3(0, 1, 0), 0.04, 0.01, b.metal)
		}
		b.box(0.02, 0.32, 0.03, 0.14, 0.04, 0.05, dk)
		b.m.Rod(v3(-0.08, 0.32, 0.1), v3(0.14, 0.32, 0.1), 0.012, 0.01, 6, b.metal)
		b.ngon(0.0, 0.32, 0.1, 0.014, 0.035, 0.035, 8, 0, b.dark)
		b.winY(0.181, -0.42, 0.06, 0.14, 0.012, 6)
		b.teamFlag(-0.44, 0.44, 0.03, 0.36)
	case BMarket:
		base()
		b.ngon(-0.14, -0.12, 0.03, 0.03, 0.24, 0.22, 8, math.Pi/8, dk)
		b.stack(-0.14, -0.12, 0.06, 8, math.Pi/8, G, [2]float64{0, 0.15}, [2]float64{0.06, 0.17}, [2]float64{0.3, 0.12}, [2]float64{0.48, 0.05}, [2]float64{0.52, 0.01})
		b.ngon(-0.14, -0.12, 0.2, 0.03, 0.152, 0.146, 8, math.Pi/8, M)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			b.stack(-0.14+0.17*math.Cos(a), -0.12+0.17*math.Sin(a), 0.06, 6, 0, M, [2]float64{0, 0.035}, [2]float64{0.2, 0.03}, [2]float64{0.26, 0.004})
		}
		b.rectStack(-0.4, -0.38, 0.03, 0.008, b.metal, [3]float64{0, 0.03, 0.03}, [3]float64{0.5, 0.02, 0.02})
		b.box(-0.3, -0.28, 0.4, 0.1, 0.012, 0.012, b.metal)
		for i := 0; i < 5; i++ {
			b.stack(0.28+float64(i%2)*0.12, -0.34+float64(i/2)*0.12, 0.03, 6, 0, []RGB{M, G, gold, G, M}[i], [2]float64{0, 0.045}, [2]float64{0.08, 0.045}, [2]float64{0.1, 0.02})
		}
		for _, x := range []float64{-0.3, 0.1, 0.42} {
			b.box(x, 0.22, 0.03, 0.012, 0.012, 0.18, b.metal)
			b.box(x, 0.44, 0.03, 0.012, 0.012, 0.18, b.metal)
			b.spike(v3(x, 0.44, 0.27), up, 0.06, 0.012, G)
		}
		b.prof(0.33, 0.14, M, M, [2]float64{-0.34, 0.21}, [2]float64{0.46, 0.21}, [2]float64{0.46, 0.225}, [2]float64{0.06, 0.29}, [2]float64{-0.34, 0.225})
		b.box(-0.1, 0.32, 0.03, 0.08, 0.05, 0.05, G)
		b.box(0.2, 0.32, 0.03, 0.08, 0.05, 0.05, dk)
		b.teamFlag(0.44, 0.02, 0.03, 0.36)
	case BMonastery:
		base()
		skirt(0, 0, 0.03, 0.34, 0.34, 0.08, dk)
		b.stack(-0.08, -0.08, 0.11, 8, math.Pi/8, G, [2]float64{0, 0.2}, [2]float64{0.16, 0.18}, [2]float64{0.22, 0.12}, [2]float64{0.5, 0.07}, [2]float64{0.56, 0.09}, [2]float64{0.74, 0.004})
		for i := 0; i < 3; i++ {
			b.m.Torus(v3(-0.08, -0.08, 0.4+float64(i)*0.09), up, 0.16-float64(i)*0.03, 0.01, 10, 4, gold)
		}
		b.lamp(-0.08, -0.08, 0.86, 0.03, b.glow)
		b.ngon(-0.08, -0.08, 0.2, 0.03, 0.2, 0.2, 8, math.Pi/8, b.dark)
		b.lamp(0.07, 0.07, 0.215, 0.03, b.glow)
		for i := 0; i < 4; i++ {
			x := 0.12 + float64(i%2)*0.14
			y := 0.16 + float64(i/2)*0.14
			b.pipe(v3(x, y, 0.11), v3(x, y, 0.22), 0.008, b.metal)
			b.m.LatheAxis(v3(x, y, 0.22), up, 0.12, [][2]float64{{0, 0.012}, {0.3, 0.035}, {1, 0.008}}, 6, M, true)
		}
		f := Frame{O: v3(0.2, -0.2, 0.11), X: v3(0, 1, 0), Y: v3(1, 0, 0), Z: up}
		b.ext(f, [][2]float64{{-0.12, 0}, {0.12, 0}, {0.12, 0.08}, {0, 0.17}, {-0.12, 0.08}}, 0, 0.14, 0.006, M, b.dark)
		b.teamFlag(0.44, 0.44, 0.03, 0.36)
	case BUniversity:
		base()
		skirt(0.0, -0.08, 0.03, 0.36, 0.26, 0.12, G)
		helm(-0.06, -0.08, 0.15, 0.2, 0.3, G)
		b.m.Torus(v3(-0.06, -0.08, 0.5), v3(0.3, 0, 1), 0.16, 0.008, 10, 4, gold)
		spire(0.3, -0.26, 0.15, 0.05, 0.5, M)
		spire(0.3, 0.1, 0.15, 0.05, 0.5, M)
		b.winX(0.361, -0.3, 0.14, 0.1, 0.012, 6)
		b.winY(0.181, -0.34, 0.34, 0.1, 0.012, 9)
		b.box(-0.1, 0.32, 0.03, 0.3, 0.1, 0.08, dk)
		b.bevel(WorldFrame().At(-0.1, 0.34, 0.15).Roll(0.5), 0.29, 0.08, 0.004, 0, hexc(0xb0c8a8), hexc(0xc8dcc0))
		b.doorX(0.361, -0.08, 0.03, 0.04, 0.09, M)
		b.emblemDuv(0.362, -0.08, 0.2, 0.03, 1)
		b.teamFlag(0.44, 0.44, 0.03, 0.36)
	case BSiege:
		base()
		b.prof(-0.1, 0.28, G, G, [2]float64{-0.44, 0.03}, [2]float64{0.14, 0.03}, [2]float64{0.14, 0.14}, [2]float64{0.04, 0.24}, [2]float64{-0.34, 0.24}, [2]float64{-0.44, 0.14})
		b.doorX(0.141, -0.1, 0.03, 0.16, 0.1, M)
		for i := 0; i < 4; i++ {
			b.spike(v3(-0.3+float64(i)*0.1, -0.1, 0.24), up, 0.09, 0.022, M)
		}
		b.ngon(0.28, 0.28, 0.03, 0.05, 0.12, 0.11, 8, math.Pi/8, dk)
		b.prof(0.28, 0.06, G, G, [2]float64{0.18, 0.08}, [2]float64{0.38, 0.08}, [2]float64{0.36, 0.17}, [2]float64{0.2, 0.19})
		b.m.Rod(v3(0.3, 0.28, 0.14), v3(0.49, 0.28, 0.3), 0.02, 0.014, 6, b.metal)
		b.ngon(0.24, 0.28, 0.19, 0.03, 0.03, 0.03, 8, 0, b.dark)
		b.lamp(0.27, 0.31, 0.205, 0.012, b.glow)
		for i := 0; i < 6; i++ {
			b.m.LatheAxis(v3(-0.36+float64(i%3)*0.06, 0.3+float64(i/3)*0.06, 0.03), up, 0.12, [][2]float64{{0, 0.022}, {0.7, 0.022}, {1, 0.004}}, 6, gold.Scale(0.85), true)
		}
		b.winY(0.181, -0.4, 0.1, 0.1, 0.012, 6)
		b.emblemDuv(0.142, -0.1, 0.19, 0.03, 1)
		b.teamFlag(0.44, -0.44, 0.03, 0.36)
	case BCastle, BKrepost:
		base()
		b.stack(-0.04, 0, 0.03, 7, 0.2, rock, [2]float64{0, 0.48}, [2]float64{0.1, 0.46}, [2]float64{0.2, 0.36}, [2]float64{0.26, 0.3})
		b.rectStack(-0.06, 0, 0.26, 0.04, G, [3]float64{0, 0.26, 0.28}, [3]float64{0.16, 0.22, 0.24}, [3]float64{0.22, 0.14, 0.16})
		b.teamBand(-0.06, 0, 0.41, 0.225, 0.245)
		spire(-0.1, 0, 0.48, 0.1, 0.44, M)
		spire(-0.22, -0.22, 0.3, 0.06, 0.44, M)
		spire(-0.22, 0.22, 0.3, 0.06, 0.44, M)
		b.emblemDuv(0.18, 0, 0.36, 0.07, 1)
		f := Frame{O: v3(0.3, 0, 0.03), X: v3(0, 1, 0), Y: v3(1, 0, 0), Z: up}
		b.ext(f, [][2]float64{{-0.1, 0}, {0.1, 0}, {0.1, 0.1}, {0, 0.18}, {-0.1, 0.1}}, 0, 0.12, 0.006, G, G)
		b.ext(f, [][2]float64{{-0.07, 0}, {0.07, 0}, {0.07, 0.085}, {0, 0.14}, {-0.07, 0.085}}, 0.12, 0.126, 0, b.dark, b.dark)
		for _, s := range []float64{-1, 1} {
			b.ngon(0.16, s*0.3, 0.2, 0.05, 0.08, 0.07, 8, math.Pi/8, dk)
			b.box(0.16, s*0.3, 0.25, 0.05, 0.05, 0.06, M)
			b.m.Rod(v3(0.18, s*0.3, 0.28), v3(0.42, s*0.3, 0.36), 0.02, 0.014, 6, b.metal)
			b.lamp(0.425, s*0.3, 0.362, 0.016, b.glow)
			b.winX(0.201, s*0.14-0.05, s*0.14+0.05, 0.32, 0.012, 2)
		}
		for i := 0; i < 5; i++ {
			a := 1.3 + float64(i)*0.9
			b.spike(v3(-0.04+0.36*math.Cos(a), 0.36*math.Sin(a), 0.1), v3(math.Cos(a), math.Sin(a), 1.6), 0.16, 0.03, rock.Scale(1.15))
		}
		if k == BKrepost {
			b.m.Torus(v3(-0.1, 0, 0.7), up, 0.12, 0.008, 10, 4, gold)
		}
	case BTower:
		b.slab(0.4, 0.4, 0.03, b.dark.Scale(1.5))
		b.stack(0, 0, 0.03, 8, math.Pi/8, dk, [2]float64{0, 0.24}, [2]float64{0.06, 0.18}, [2]float64{0.14, 0.11}, [2]float64{0.5, 0.085}, [2]float64{0.54, 0.13})
		for i := 0; i < 3; i++ {
			b.ngon(0, 0, 0.2+float64(i)*0.1, 0.014, 0.1, 0.1, 8, math.Pi/8, b.pc)
		}
		helm(0, 0, 0.57, 0.15, 0.22, G)
		b.m.HDLimb(v3(0.04, 0, 0.77), v3(0.1, 0, 0.98), v3(1, 0, 0), 0.02, 0.035, 0.014, 0.024, 0.003, 0.004, 0.003, gold)
		b.m.Rod(v3(0.1, -0.08, 0.6), v3(0.36, -0.08, 0.6), 0.014, 0.011, 6, b.metal)
		b.ngon(0.12, -0.08, 0.6, 0.012, 0.035, 0.035, 8, 0, b.dark)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			b.spike(v3(0.2*math.Cos(a), 0.2*math.Sin(a), 0.06), v3(math.Cos(a), math.Sin(a), 1.2), 0.1, 0.02, M)
		}
	case BWonder:
		stone := hexc(0xb9bdaa)
		b.slab(0.49, 0.49, 0.03, b.dark.Scale(1.5))
		for i := 0; i < 5; i++ {
			b.box(0.3+float64(i)*0.035, 0, 0.03, 0.02, 0.2-float64(i)*0.01, 0.1-float64(i)*0.018, stone.Scale(0.9))
		}
		b.box(-0.06, 0, 0.03, 0.34, 0.44, 0.12, stone)
		b.box(-0.08, 0, 0.15, 0.28, 0.36, 0.1, stone)
		b.winX(0.201, -0.34, 0.34, 0.2, 0.02, 12)
		for i := 0; i < 9; i++ {
			b.ngon(0.24, -0.36+float64(i)*0.09, 0.15, 0.1, 0.012, 0.012, 6, 0, stone.Scale(1.1))
		}
		b.rectStack(-0.1, 0, 0.25, 0.03, stone, [3]float64{0, 0.16, 0.16}, [3]float64{0.3, 0.13, 0.13}, [3]float64{0.34, 0.16, 0.16}, [3]float64{0.4, 0.1, 0.1}, [3]float64{0.62, 0.05, 0.05}, [3]float64{0.74, 0.004, 0.004})
		for _, s := range []float64{-1, 1} {
			for i := 0; i < 3; i++ {
				b.box(0.035, s*(0.03+float64(i)*0.045), 0.25, 0.006, 0.01, 0.3, M)
			}
			path := Spline([]V3{v3(-0.1, s*0.2, 0.25), v3(-0.1, s*0.34, 0.36), v3(-0.1, s*0.42, 0.56), v3(-0.1, s*0.36, 0.84)}, 5)
			b.m.SweepF(path, v3(1, 0, 0), func(i int, t float64) [][2]float64 {
				w := 0.13 * (1 - t*0.9)
				return [][2]float64{{-w, -w * 0.5}, {w, -w * 0.5}, {w, w * 0.5}, {-w, w * 0.5}}
			}, stone, true)
			b.box(-0.1, s*0.32, 0.15, 0.2, 0.1, 0.16, stone.Scale(0.95))
			b.winX(0.101, s*0.32-0.08, s*0.32+0.08, 0.26, 0.016, 3)
			spire(0.2, s*0.4, 0.15, 0.035, 0.34, M)
		}
		b.emblemDuv(0.062, 0, 0.66, 0.08, 1)
		b.spike(v3(-0.1, 0, 0.98), up, 0.12, 0.016, gold)
		b.lamp(-0.1, 0, 0.99, 0.02, b.glow)
		b.teamFlag(0.44, 0.44, 0.03, 0.4)
	case BAirbase:
		base()
		b.plan(0.03, 0.2, M, M.Scale(1.15), [2]float64{0.16, -0.46}, [2]float64{0.16, 0.2}, [2]float64{-0.02, 0.3}, [2]float64{-0.44, 0.24}, [2]float64{-0.44, -0.46})
		b.plan(0.2, 0.27, G, G.Scale(1.15), [2]float64{0.06, -0.36}, [2]float64{0.06, 0.12}, [2]float64{-0.06, 0.2}, [2]float64{-0.38, 0.16}, [2]float64{-0.38, -0.36})
		for _, y := range []float64{-0.32, -0.12, 0.08} {
			b.doorX(0.161, y, 0.03, 0.075, 0.12, G)
		}
		b.box(0.32, -0.12, 0.03, 0.16, 0.3, 0.02, dk)
		for i := 0; i < 5; i++ {
			b.lamp(0.2+float64(i)*0.06, -0.12, 0.056, 0.012, b.glow)
		}
		b.box(0.32, -0.32, 0.05, 0.14, 0.008, 0.008, b.metal)
		b.box(0.32, 0.08, 0.05, 0.14, 0.008, 0.008, b.metal)
		b.stack(-0.3, 0.36, 0.03, 8, math.Pi/8, G, [2]float64{0, 0.1}, [2]float64{0.08, 0.07}, [2]float64{0.4, 0.055}, [2]float64{0.44, 0.1}, [2]float64{0.52, 0.1}, [2]float64{0.6, 0.03})
		b.ngon(-0.3, 0.36, 0.48, 0.03, 0.104, 0.104, 8, math.Pi/8, b.dark)
		b.lamp(-0.22, 0.44, 0.495, 0.02, b.glow)
		b.spike(v3(-0.3, 0.36, 0.63), up, 0.12, 0.016, gold)
		b.emblemDuv(0.062, -0.12, 0.24, 0.03, 1)
		b.teamFlag(0.44, 0.44, 0.03, 0.36)
	case BDefInf:
		b.slab(0.4, 0.4, 0.03, b.dark.Scale(1.5))
		b.stack(0, 0, 0.03, 8, math.Pi/8, dk, [2]float64{0, 0.3}, [2]float64{0.06, 0.24}, [2]float64{0.14, 0.2})
		helm(0, 0, 0.17, 0.17, 0.2, G)
		for _, s := range []float64{-1, 1} {
			b.box(0.08, s*0.19, 0.24, 0.07, 0.03, 0.05, b.dark)
			b.m.Rod(v3(0.12, s*0.19, 0.27), v3(0.44, s*0.19, 0.29), 0.014, 0.011, 6, b.metal)
			b.m.LatheAxis(v3(0.1, s*0.19, 0.3), up, 0.02, [][2]float64{{0, 0.05}, {1, 0.05}}, 8, M, true)
			b.spike(v3(-0.08, s*0.2, 0.2), v3(-0.5, s, 0.8), 0.1, 0.022, M)
		}
		b.teamBand(0, 0, 0.1, 0.2, 0.2)
	case BDefVeh:
		b.slab(0.4, 0.4, 0.03, b.dark.Scale(1.5))
		for i := 0; i < 3; i++ {
			a := float64(i)*2*math.Pi/3 + math.Pi
			b.m.HDLimb(v3(0.08*math.Cos(a), 0.08*math.Sin(a), 0.2), v3(0.32*math.Cos(a), 0.32*math.Sin(a), 0.03), up, 0.08, 0.06, 0.07, 0.05, 0.1, 0.03, 0.01, dk)
		}
		b.stack(0, 0, 0.14, 8, math.Pi/8, G, [2]float64{0, 0.1}, [2]float64{0.06, 0.19}, [2]float64{0.16, 0.19}, [2]float64{0.24, 0.1}, [2]float64{0.26, 0.03})
		b.ngon(0, 0, 0.22, 0.03, 0.195, 0.195, 8, math.Pi/8, b.dark)
		b.m.Rod(v3(0.1, 0, 0.24), v3(0.46, 0, 0.27), 0.04, 0.03, 8, M)
		b.m.Rod(v3(0.4, 0, 0.265), v3(0.47, 0, 0.271), 0.045, 0.045, 8, b.metal)
		b.lamp(0.48, 0, 0.272, 0.035, b.glow)
		b.spike(v3(0, 0, 0.4), up, 0.1, 0.02, gold)
		b.teamBand(0, 0, 0.21, 0.14, 0.14)
	case BDefAir:
		b.slab(0.4, 0.4, 0.03, b.dark.Scale(1.5))
		b.stack(0, 0, 0.03, 6, 0, dk, [2]float64{0, 0.28}, [2]float64{0.08, 0.2}, [2]float64{0.2, 0.1}, [2]float64{0.3, 0.1})
		b.ngon(0, 0, 0.3, 0.06, 0.12, 0.12, 8, math.Pi/8, G)
		b.lamp(0.09, 0.09, 0.33, 0.022, b.glow)
		for _, s := range []float64{-1, 1} {
			for i := 0; i < 3; i++ {
				o := v3(-0.06, s*(0.17+float64(i%2)*0.07), 0.33+float64(i/2)*0.07+float64(i%2)*0.0)
				if i == 2 {
					o = v3(-0.06, s*0.205, 0.39)
				}
				d := v3(1, 0, 0.6).Norm()
				b.m.LatheAxis(o, d, 0.26, [][2]float64{{0, 0.032}, {1, 0.032}}, 6, M, true)
				b.m.LatheAxis(o.Add(d.Mul(0.26)), d, 0.05, [][2]float64{{0, 0.024}, {1, 0.003}}, 6, hexc(0xd8d0c0), true)
			}
			b.spike(v3(-0.1, s*0.1, 0.36), v3(-1, s*0.3, 0.6), 0.1, 0.02, G)
		}
		b.teamBand(0, 0, 0.14, 0.15, 0.15)
	case BTech:
		base()
		skirt(0, 0, 0.03, 0.34, 0.34, 0.1, dk)
		b.stack(0, 0, 0.13, 6, 0, b.glow.Scale(0.9), [2]float64{0, 0.08}, [2]float64{0.2, 0.13}, [2]float64{0.5, 0.06}, [2]float64{0.7, 0.004})
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			p := v3(0.3*math.Cos(a), 0.3*math.Sin(a), 0.13)
			q := v3(0.24*math.Cos(a), 0.24*math.Sin(a), 0.44)
			b.m.HDLimb(p, q, up, 0.09, 0.07, 0.07, 0.05, 0.05, 0.04, 0.012, G)
			b.spike(q, v3(-math.Cos(a)*0.5, -math.Sin(a)*0.5, 1), 0.28, 0.03, M)
		}
		b.m.Torus(v3(0, 0, 0.36), up, 0.2, 0.012, 12, 4, gold)
		b.m.Torus(v3(0, 0, 0.56), up, 0.12, 0.01, 12, 4, gold)
		b.box(0.3, 0, 0.03, 0.06, 0.1, 0.14, G)
		b.winX(0.361, -0.08, 0.08, 0.12, 0.012, 3)
		b.emblemDuv(0.362, 0, 0.2, 0.025, 1)
		b.teamFlag(0.44, 0.44, 0.03, 0.36)
	case BShieldGen:
		b.slab(0.42, 0.42, 0.03, b.dark.Scale(1.5))
		b.stack(0, 0, 0.03, 6, 0, dk, [2]float64{0, 0.32}, [2]float64{0.06, 0.26}, [2]float64{0.12, 0.2})
		for i := 0; i < 3; i++ {
			a := float64(i)*2*math.Pi/3 + 0.5
			cs, sn := math.Cos(a), math.Sin(a)
			path := Spline([]V3{v3(0.2*cs, 0.2*sn, 0.15), v3(0.32*cs, 0.32*sn, 0.36), v3(0.26*cs, 0.26*sn, 0.58), v3(0.08*cs, 0.08*sn, 0.66)}, 4)
			b.m.SweepF(path, v3(-cs, -sn, 0), func(i int, t float64) [][2]float64 {
				w := 0.05 * (1 - t*0.85)
				return [][2]float64{{-w, 0}, {0, -w * 0.7}, {w, 0}, {0, w * 0.7}}
			}, G, true)
			b.spike(v3(0.3*cs, 0.3*sn, 0.36), v3(cs, sn, 0.3), 0.08, 0.02, M)
		}
		b.stack(0, 0, 0.34, 4, 0, b.glow, [2]float64{0, 0.005}, [2]float64{0.1, 0.1}, [2]float64{0.2, 0.005})
		b.m.Torus(v3(0, 0, 0.44), up, 0.13, 0.01, 12, 4, gold)
		b.teamBand(0, 0, 0.1, 0.2, 0.2)
	case BPowerGen:
		base()
		b.stack(-0.06, -0.06, 0.03, 8, math.Pi/8, G, [2]float64{0, 0.2}, [2]float64{0.1, 0.26}, [2]float64{0.26, 0.26}, [2]float64{0.36, 0.16}, [2]float64{0.4, 0.06})
		b.ngon(-0.06, -0.06, 0.2, 0.04, 0.265, 0.265, 8, math.Pi/8, M)
		b.lamp(-0.06, -0.06, 0.44, 0.05, b.glow)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + 0.2
			cs, sn := math.Cos(a), math.Sin(a)
			hose(v3(-0.06+0.2*cs, -0.06+0.2*sn, 0.36), v3(-0.06+0.4*cs, -0.06+0.4*sn, 0.06), -0.06)
			b.spike(v3(-0.06+0.25*math.Cos(a+0.8), -0.06+0.25*math.Sin(a+0.8), 0.26), v3(math.Cos(a+0.8), math.Sin(a+0.8), 0.9), 0.14, 0.025, M)
		}
		spire(0.34, 0.34, 0.03, 0.06, 0.5, dk)
		b.box(0.34, -0.2, 0.03, 0.08, 0.14, 0.12, G)
		b.winX(0.421, -0.3, -0.1, 0.1, 0.012, 3)
		b.teamFlag(-0.44, 0.44, 0.03, 0.36)
	default:
		return false
	}
	return true
}

func gdmPen(b *gdmB) {
	grass, dirt := hexc(0x6f8a4e), hexc(0x8a7550)
	b.slab(0.49, 0.49, 0.03, b.dark.Scale(1.5))
	b.box(0.08, 0.1, 0.03, 0.36, 0.33, 0.012, grass)
	b.box(0.1, 0.22, 0.03, 0.2, 0.12, 0.014, dirt)
	switch b.c.F.Key {
	case "sn_league":
		b.archHall(-0.02, -0.3, 0.03, 0.3, 0.14, 0.13, 0.1, b.main, b.sec)
		b.doorY(-0.16, -0.12, 0.03, 0.07, 0.12, b.main)
		b.doorY(-0.16, 0.1, 0.03, 0.07, 0.12, b.main)
		b.winY(-0.158, -0.3, 0.26, 0.2, 0.012, 7)
		b.hazard(-0.3, 0.26, -0.13, 0.014, 0.045)
		b.tank(-0.38, 0.0, 0.03, 0.42, 0.075, b.main, b.sec)
		b.tank(-0.38, 0.19, 0.03, 0.3, 0.065, b.main, b.sec)
		b.pipe(v3(-0.38, 0.0, 0.36), v3(-0.3, -0.2, 0.3), 0.012, b.metal)
		b.fence(-0.27, -0.1, 0.45, 0.44, 0.03, 0.11, hexc(0xe8e8e0), hexc(0xd0d4d0), 0.02, 0.2, false)
		b.emblemEFF(0.285, -0.3, 0.2, 0.05, 1)
		b.dish(0.36, -0.4, 0.03, 0.2, 0.05, 0.6)
	case "sn_rebels":
		b.gableHall(-0.02, -0.3, 0.03, 0.3, 0.13, 0.12, 0.14, b.main, b.sec)
		for i := 0; i < 4; i++ {
			b.spike(v3(-0.26+float64(i)*0.16, -0.3, 0.29), v3(0, 0, 1), 0.08, 0.016, b.sec.Scale(1.2))
		}
		b.doorY(-0.17, 0.0, 0.03, 0.09, 0.11, b.sec)
		b.winY(-0.168, -0.3, -0.12, 0.11, 0.01, 3)
		b.winY(-0.168, 0.12, 0.26, 0.11, 0.01, 3)
		b.stack(-0.38, 0.05, 0.03, 8, math.Pi/8, b.main, [2]float64{0, 0.085}, [2]float64{0.26, 0.085}, [2]float64{0.32, 0.1}, [2]float64{0.4, 0.07}, [2]float64{0.46, 0.02})
		b.ngon(-0.38, 0.05, 0.3, 0.02, 0.103, 0.103, 8, math.Pi/8, b.dark)
		b.lamp(-0.275, 0.05, 0.31, 0.022, b.glow)
		b.spike(v3(-0.38, 0.05, 0.49), v3(0, 0, 1), 0.12, 0.02, b.sec.Scale(1.2))
		b.fence(-0.27, -0.1, 0.45, 0.44, 0.03, 0.1, b.main.Scale(0.8), b.sec, 0.02, 0.2, true)
		b.emblemDuv(0.285, -0.3, 0.19, 0.05, 1)
	default:
		for i, x := range []float64{-0.2, 0.14} {
			b.stack(x, -0.3, 0.03, 6, 0, b.main, [2]float64{0, 0.15}, [2]float64{0.13, 0.15}, [2]float64{0.19, 0.11}, [2]float64{0.2, 0.04})
			b.ngon(x, -0.3, 0.13, 0.016, 0.155, 0.155, 6, 0, b.sec)
			b.m.BevelBox(WorldFrame().At(x, -0.3, 0.27).Roll(0.5-float64(i)), 0.11, 0.07, 0.005, 0, hexc(0x2c3a66), hexc(0x4460a8))
			b.pipe(v3(x, -0.3, 0.2), v3(x, -0.3, 0.27), 0.008, b.metal)
			b.doorY(-0.168, x, 0.03, 0.05, 0.09, b.sec)
		}
		b.stack(-0.38, 0.1, 0.03, 6, math.Pi/6, b.sec, [2]float64{0, 0.07}, [2]float64{0.3, 0.07}, [2]float64{0.36, 0.03})
		b.m.Torus(v3(-0.38, 0.1, 0.25), v3(0, 0, 1), 0.08, 0.008, 6, 4, b.glow.Scale(0.8))
		b.lamp(-0.38, 0.1, 0.41, 0.02, b.glow)
		b.fence(-0.27, -0.1, 0.45, 0.44, 0.03, 0.1, b.metal, b.glow.Scale(0.55), 0.02, 0.2, false)
		b.emblemBort(0.3, -0.3, 0.2, 0.04)
	}
	b.box(0.3, 0.32, 0.042, 0.1, 0.022, 0.03, b.metal)
	b.box(0.3, 0.32, 0.066, 0.09, 0.014, 0.008, hexc(0xc9b25c))
	b.box(-0.12, 0.34, 0.042, 0.05, 0.022, 0.028, b.metal)
	b.box(-0.12, 0.34, 0.064, 0.04, 0.014, 0.008, hexc(0x5aa0c8))
	for i, p := range [][2]float64{{0.38, -0.02}, {0.33, 0.02}, {0.36, -0.02}} {
		b.box(p[0], p[1], 0.042+float64(i/2)*0.036, 0.022, 0.03, 0.034, hexc(0xc8ad55))
	}
	b.teamFlag(0.44, -0.44, 0.03, 0.34)
}

func gdmBuilding(b *gdmB, k BKind) bool {
	switch k {
	case BNursery:
		gdmPen(b)
		b.detail2(k)
		b.ageDress(k)
		return true
	case BWall, BGate, BPalisade, BPalGate:
		return false
	}
	switch k {
	case BDefInf, BDefVeh, BDefAir, BTower, BShieldGen:
		b.padDress(0.34)
	}
	ok := false
	switch b.c.F.Key {
	case "sn_league":
		ok = gdmFedBld(b, k)
	case "sn_rebels":
		ok = gdmDuvBld(b, k)
	default:
		ok = gdmBortBld(b, k)
	}
	if ok {
		gdmBExtra(b, k)
		b.detail2(k)
		b.ageDress(k)
	}
	return ok
}

var (
	hwuOlive   = hexc(0x66704a)
	hwuOliveD  = hexc(0x4c5537)
	hwuOliveL  = hexc(0x7f8a5c)
	hwuGun     = hexc(0x4a4f52)
	hwuGunD    = hexc(0x2e3235)
	hwuSteel   = hexc(0x8a8f93)
	hwuTire    = hexc(0x1f2020)
	hwuFat     = hexc(0x5d6646)
	hwuVest    = hexc(0x4f5a3a)
	hwuSkin    = hexc(0xd9a882)
	hwuAmber   = hexc(0xffc46a)
	hwuVisor   = hexc(0x1c2a30)
	hwuGold    = hexc(0xe0a030)
	hwuHazard  = hexc(0xd9a521)
	hwuIce     = hexc(0x9fdcff)
	hwuIceL    = hexc(0xdcefff)
	hwuFire    = hexc(0xff7a22)
	hwuForer   = hexc(0xa9adb3)
	hwuForerG  = hexc(0x6ad2ff)
	hwuSentOr  = hexc(0xffa030)
	hwuNavy    = hexc(0x2c3442)
	hwuBlackAr = hexc(0x2b2f33)
)

func hwuDuct(m *Mesh, c *SFCtx, p V3, r, l float64, body RGB) {
	m.LatheAxis(p.Add(v3(l*0.5, 0, 0)), v3(-1, 0, 0), l, [][2]float64{{0, r * 0.85}, {0.2, r}, {0.85, r}, {1, r * 0.9}}, 10, body, false)
	m.LatheAxis(p.Add(v3(l*0.4, 0, 0)), v3(-1, 0, 0), l*0.8, [][2]float64{{0, r * 0.55}, {1, r * 0.55}}, 8, hwuGunD, true)
	m.GlowDot(c.Glow, p.Add(v3(-l*0.5, 0, 0)), r*0.45)
}

func hwuHornetMesh(kind int) func(m *Mesh, c *SFCtx) {
	return func(m *Mesh, c *SFCtx) {
		body := hwuOlive
		if kind == 1 {
			body = hexc(0x6e7a84)
		}
		k := 1.0
		if kind == 1 {
			k = 1.08
		}
		m.Begin(2)
		m.Loft([]float64{-0.8 * k, -0.6 * k, 0.25 * k, 0.6 * k, 0.78 * k}, [][][2]float64{secOct(0.18*k, 0.16*k, -0.02*k, 0.04*k), secOct(0.36*k, 0.32*k, -0.12*k, 0.08*k), secOct(0.42*k, 0.38*k, -0.16*k, 0.1*k), secOct(0.34*k, 0.3*k, -0.14*k, 0.08*k), secOct(0.14*k, 0.12*k, -0.08*k, 0.04*k)}, body, true)
		m.SetMat(MatGlass)
		m.Ellipsoid(v3(0.12*k, 0, 0.18*k), v3(0.55*k, 0, 0.1*k), 0.15*k, 10, hexc(0x2e4654))
		m.SetMat(MatMetal)
		m.Plate(body.Scale(0.9), v3(-0.55*k, 0, 0.12*k), v3(-0.8*k, 0, 0.12*k), v3(-0.9*k, 0, 0.42*k), v3(-0.72*k, 0, 0.42*k))
		m.Begin(1)
		for _, d := range []float64{-1, 1} {
			if kind == 1 {
				m.Plate(body.Scale(0.95), v3(0.15*k, d*0.2*k, 0.02*k), v3(-0.35*k, d*0.2*k, 0.02*k), v3(-0.45*k, d*0.95*k, 0.05*k), v3(-0.2*k, d*0.95*k, 0.05*k))
			} else {
				m.Box(-0.15*k, d*0.2*k-ternF(d < 0, 0.4*k, 0), -0.02*k, 0.1*k, d*0.2*k+ternF(d > 0, 0.4*k, 0), 0.04*k, body.Scale(0.9), body)
			}
			hwuDuct(m, c, v3(-0.05*k, d*0.66*k, 0.0), 0.17*k, 0.5*k, body.Scale(1.05))
			m.Box(-0.3*k, d*0.25*k-0.06*k, -0.24*k, 0.25*k, d*0.25*k+0.06*k, -0.21*k, hwuGunD, hwuGun)
			m.Rod(v3(-0.45*k, d*0.18*k, -0.32*k), v3(0.45*k, d*0.18*k, -0.32*k), 0.02*k, 0.02*k, 5, hwuGunD)
			m.Rod(v3(0.2*k, d*0.16*k, -0.12*k), v3(0.2*k, d*0.18*k, -0.32*k), 0.015*k, 0.015*k, 4, hwuGunD)
			m.Rod(v3(-0.3*k, d*0.16*k, -0.12*k), v3(-0.3*k, d*0.18*k, -0.32*k), 0.015*k, 0.015*k, 4, hwuGunD)
		}
		m.Begin(3)
		for _, d := range []float64{-1, 1} {
			m.Face(c.PC, v3(-0.45*k, d*0.181*k, -0.02*k), v3(0.05*k, d*0.211*k, -0.02*k), v3(0.05*k, d*0.211*k, 0.12*k), v3(-0.45*k, d*0.181*k, 0.12*k))
		}
		if kind == 0 {
			for _, d := range []float64{-1, 1} {
				m.Rod(v3(0.4, d*0.08, -0.14), v3(0.85, d*0.08, -0.14), 0.02, 0.018, 5, hwuGunD)
				m.Rod(v3(-0.2, d*0.66, -0.2), v3(0.25, d*0.66, -0.2), 0.04, 0.04, 6, hexc(0xd8d8d0))
			}
			hwuRider(m, v3(-0.05, 0.25, -0.21), 0.85, hexc(0x5a6440))
			hwuRider(m, v3(-0.05, -0.25, -0.21), 0.85, hexc(0x5a6440))
		} else {
			m.Rod(v3(0.2*k, 0, -0.18*k), v3(1.0*k, 0, -0.18*k), 0.045*k, 0.035*k, 8, hwuGunD)
			m.LatheAxis(v3(0.5*k, 0, -0.18*k), v3(1, 0, 0), 0.06*k, [][2]float64{{0, 0.07 * k}, {1, 0.07 * k}}, 8, hwuSteel, true)
			m.GlowDot(hexc(0xff5040), v3(1.02*k, 0, -0.18*k), ternF(c.Fight && c.Atk > 0.5, 0.08, 0.03)*k)
		}
		if c.Fight && c.Atk > 0.6 && kind == 0 {
			m.GlowDot(hexc(0xffe8a0), v3(0.9, 0, -0.14), 0.06)
		}
	}
}

func hwuBeam(m *Mesh, a, b V3, w, h float64, side, top RGB) {
	u := b.Sub(a).Norm()
	s := u.Cross(v3(0, 0, 1))
	if s.Len() < 0.1 {
		s = u.Cross(v3(1, 0, 0))
	}
	s = s.Norm()
	up := s.Cross(u).Norm()
	if up.Z < 0 {
		up = up.Mul(-1)
	}
	cs := func(p V3) [4]V3 {
		return [4]V3{p.Add(s.Mul(-w / 2)).Add(up.Mul(-h / 2)), p.Add(s.Mul(w / 2)).Add(up.Mul(-h / 2)), p.Add(s.Mul(w / 2)).Add(up.Mul(h / 2)), p.Add(s.Mul(-w / 2)).Add(up.Mul(h / 2))}
	}
	A, B := cs(a), cs(b)
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		col := side
		if i == 2 {
			col = top
		}
		m.Face(col, A[i], A[j], B[j], B[i])
	}
	m.Face(side.Scale(0.9), A[0], A[1], A[2], A[3])
	m.Face(side.Scale(0.9), B[0], B[1], B[2], B[3])
}

var (
	hwuBConc  = hexc(0x8c8a82)
	hwuBConcD = hexc(0x66645e)
	hwuBWall  = hexc(0x78806a)
	hwuBWallL = hexc(0x949c84)
	hwuBSteel = hexc(0x7a7f84)
	hwuBDark  = hexc(0x34383a)
	hwuBRoof  = hexc(0x646b5a)
	hwuBWin   = hexc(0xffc46a)
	hwuBGlass = hexc(0x2c3c46)
)

func hwuBFrust(m *Mesh, x0, y0, x1, y1, z0, z1, in float64, side, top RGB) {
	a := []V3{v3(x0, y0, z0), v3(x1, y0, z0), v3(x1, y1, z0), v3(x0, y1, z0)}
	b := []V3{v3(x0+in, y0+in, z1), v3(x1-in, y0+in, z1), v3(x1-in, y1-in, z1), v3(x0+in, y1-in, z1)}
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		m.Face(side, a[i], a[j], b[j], b[i])
	}
	m.Face(top, b[0], b[1], b[2], b[3])
}

func hwuBBlock(m *Mesh, x0, y0, x1, y1, z0, z1, ch float64, wall, roof RGB) {
	m.Box(x0, y0, z0, x1, y1, z1-ch, wall, wall)
	hwuBFrust(m, x0, y0, x1, y1, z1-ch, z1, ch*0.8, wall.Scale(1.06), roof)
	m.Box(x0-0.02, y0-0.02, z0, x1+0.02, y1+0.02, z0+0.07, wall.Scale(0.62), wall.Scale(0.7))
}

func hwuBPad(m *Mesh, x0, y0, x1, y1, h float64) {
	o := m.SetMat(MatFerro)
	m.Box(x0, y0, 0, x1, y1, h, hwuBConcD, hwuBConc)
	m.SetMat(o)
}

func hwuBOct(m *Mesh, cx, cy, r, h float64) {
	o := m.SetMat(MatFerro)
	m.Lathe(cx, cy, 0, h, [][2]float64{{0, r}, {1, r * 0.97}}, 8, hwuBConc, true)
	m.SetMat(o)
}

func hwuBStripes(m *Mesh, p0, along, up V3, n int) {
	for i := 0; i < n; i++ {
		a := p0.Add(along.Mul(float64(i) / float64(n)))
		b := p0.Add(along.Mul(float64(i+1) / float64(n)))
		col := hwuHazard
		if i%2 == 1 {
			col = hexc(0x1e1e1e)
		}
		sh := along.Mul(0.5 / float64(n))
		m.Face(col, a, b, b.Add(up).Add(sh), a.Add(up).Add(sh))
	}
}

func hwuBWinX(m *Mesh, x, y0, y1, z, h float64) {
	m.Glow(hwuBWin.Scale(0.9), v3(x+0.006, y0, z), v3(x+0.006, y1, z), v3(x+0.006, y1, z+h), v3(x+0.006, y0, z+h))
}

func hwuBWinY(m *Mesh, y, x0, x1, z, h float64) {
	m.Glow(hwuBWin.Scale(0.9), v3(x0, y+0.006, z), v3(x1, y+0.006, z), v3(x1, y+0.006, z+h), v3(x0, y+0.006, z+h))
}

func hwuBDoorX(m *Mesh, x, y0, y1, z1 float64) {
	o := m.SetMat(MatGrate)
	m.Face(hexc(0x3a3e40), v3(x+0.008, y0, 0.08), v3(x+0.008, y1, 0.08), v3(x+0.008, y1, z1), v3(x+0.008, y0, z1))
	m.SetMat(o)
	hwuBStripes(m, v3(x+0.012, y0-0.05, z1), v3(0, y1-y0+0.1, 0), v3(0, 0, 0.06), int((y1-y0)/0.1)|1)
}

func hwuEmblem(m *Mesh, c V3, n int, r float64, col, bg RGB) {
	m.Begin(m.cur.Layer)
	u, nn := v3(0, 1, 0), v3(1, 0, 0)
	if n == 1 {
		u, nn = v3(-1, 0, 0), v3(0, 1, 0)
	}
	P := func(a, b, off float64) V3 {
		return c.Add(u.Mul(a * r)).Add(v3(0, 0, b*r)).Add(nn.Mul(off))
	}
	disc := []V3{}
	for i := 0; i < 8; i++ {
		a := float64(i)*math.Pi/4 + math.Pi/8
		disc = append(disc, P(math.Cos(a), math.Sin(a), 0.022))
	}
	m.Face(bg, disc...)
	for _, s := range []float64{-1, 1} {
		m.Face(col, P(s*0.08, 0.12, 0.03), P(s*0.95, 0.6, 0.03), P(s*0.85, 0.3, 0.03), P(s*0.62, 0.12, 0.03), P(s*0.5, -0.05, 0.03), P(s*0.08, -0.18, 0.03))
	}
	m.Face(col, P(0, 0.5, 0.03), P(0.13, 0.15, 0.03), P(0, -0.42, 0.03), P(-0.13, 0.15, 0.03))
	m.Face(col, P(-0.2, -0.32, 0.03), P(0.2, -0.32, 0.03), P(0, -0.72, 0.03))
}

func hwuHalfCyl(m *Mesh, x0, x1, yc, z0, r float64, n int, col RGB) {
	sec := make([][2]float64, n+1)
	for i := 0; i <= n; i++ {
		a := math.Pi * float64(i) / float64(n)
		sec[i] = [2]float64{yc + r*math.Cos(a), z0 + r*math.Sin(a)}
	}
	m.Loft([]float64{x0, x1}, [][][2]float64{sec, sec}, col, true)
}

func hwuBMast(m *Mesh, x, y, z0, h float64) {
	m.Rod(v3(x, y, z0), v3(x, y, z0+h), 0.025, 0.012, 5, hwuBDark)
	m.GlowDot(hexc(0xff3020), v3(x, y, z0+h+0.02), 0.035)
}

func hwuBDish(m *Mesh, base, ax V3, r float64) {
	m.Rod(base.Add(v3(0, 0, -0.3)), base, 0.03, 0.03, 5, hwuBDark)
	m.LatheAxis(base, ax, r*0.4, [][2]float64{{0, r * 0.15}, {0.5, r * 0.65}, {1, r}}, 10, hexc(0xc8ccc8), false)
	m.Rod(base, base.Add(ax.Norm().Mul(r*0.7)), 0.012, 0.01, 4, hwuBDark)
}

func hwuCrate(m *Mesh, x, y, z, l, w, h float64, col RGB) {
	m.Box(x, y, z, x+l, y+w, z+h, col, col.Scale(1.1))
	m.Box(x-0.01, y-0.01, z+h*0.42, x+l+0.01, y+w+0.01, z+h*0.52, col.Scale(0.8), col.Scale(0.85))
	m.Face(hexc(0xe8e4d8), v3(x+l+0.006, y+w*0.25, z+h*0.62), v3(x+l+0.006, y+w*0.75, z+h*0.62), v3(x+l+0.006, y+w*0.75, z+h*0.82), v3(x+l+0.006, y+w*0.25, z+h*0.82))
}

func hwuBLight(m *Mesh, x, y, h float64) {
	m.Rod(v3(x, y, 0), v3(x, y, h), 0.02, 0.015, 5, hwuBDark)
	m.Box(x-0.05, y-0.05, h, x+0.05, y+0.05, h+0.05, hwuBDark, hwuBDark)
	m.GlowDot(hexc(0xfff0c8), v3(x+0.03, y+0.03, h+0.02), 0.035)
}

func hwuLandingPad(m *Mesh, cx, cy, r, z float64) {
	o := m.SetMat(MatFerro)
	m.Lathe(cx, cy, 0, z, [][2]float64{{0, r}, {1, r * 0.96}}, 8, hwuBConcD.Mix(hwuBConc, 0.5), true)
	m.SetMat(MatFlat)
	m.Begin(m.cur.Layer)
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		a2 := a + math.Pi/8
		r0, r1 := r*0.72, r*0.8
		m.Face(hwuHazard, v3(cx+math.Cos(a)*r0, cy+math.Sin(a)*r0, z+0.004), v3(cx+math.Cos(a2)*r0, cy+math.Sin(a2)*r0, z+0.004), v3(cx+math.Cos(a2)*r1, cy+math.Sin(a2)*r1, z+0.004), v3(cx+math.Cos(a)*r1, cy+math.Sin(a)*r1, z+0.004))
	}
	h := r * 0.35
	w := r * 0.08
	for _, s := range []float64{-1, 1} {
		m.Face(hexc(0xe8e4d8), v3(cx-h, cy+s*h*0.6-w, z+0.005), v3(cx+h, cy+s*h*0.6-w, z+0.005), v3(cx+h, cy+s*h*0.6+w, z+0.005), v3(cx-h, cy+s*h*0.6+w, z+0.005))
	}
	m.Face(hexc(0xe8e4d8), v3(cx-w, cy-h*0.6, z+0.005), v3(cx+w, cy-h*0.6, z+0.005), v3(cx+w, cy+h*0.6, z+0.005), v3(cx-w, cy+h*0.6, z+0.005))
	m.SetMat(o)
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		m.GlowDot(hwuBWin, v3(cx+math.Cos(a)*r*0.9, cy+math.Sin(a)*r*0.9, z+0.02), 0.03)
	}
}

func hwuBTurret(m *Mesh, cx, cy, sz float64, kind int, c *SFBCtx) {
	m.Begin(1)
	o := m.SetMat(MatFerro)
	m.Lathe(cx, cy, 0, 0.12*sz, [][2]float64{{0, 0.45 * sz}, {1, 0.42 * sz}}, 6, hwuBConc, true)
	m.SetMat(o)
	m.Frustum(cx, cy, 0.12*sz, 0.25*sz, 0.34*sz, 0.26*sz, 6, hwuBWall)
	m.Face(c.PC, v3(cx+0.3*sz, cy-0.08*sz, 0.18*sz), v3(cx+0.3*sz, cy+0.08*sz, 0.18*sz), v3(cx+0.27*sz, cy+0.08*sz, 0.3*sz), v3(cx+0.27*sz, cy-0.08*sz, 0.3*sz))
	m.Begin(2)
	tz := 0.37 * sz
	m.Cylinder(cx, cy, tz, 0.06*sz, 0.22*sz, 10, hwuBDark)
	m.Begin(3)
	hz := tz + 0.06*sz
	switch kind {
	case 0:
		m.OBox(v3(cx, cy, hz+0.12*sz), v3(1, 0, 0), 0.2*sz, 0.16*sz, 0.12*sz, hwuBWall, hwuBWallL)
		m.Plate(hwuBWall.Scale(0.9), v3(cx+0.21*sz, cy-0.2*sz, hz+0.02*sz), v3(cx+0.21*sz, cy+0.2*sz, hz+0.02*sz), v3(cx+0.17*sz, cy+0.2*sz, hz+0.3*sz), v3(cx+0.17*sz, cy-0.2*sz, hz+0.3*sz))
		for _, d := range []float64{-1, 1} {
			m.Rod(v3(cx+0.15*sz, cy+d*0.07*sz, hz+0.14*sz), v3(cx+0.62*sz, cy+d*0.07*sz, hz+0.14*sz), 0.025*sz, 0.022*sz, 6, hwuBDark)
		}
		m.Box(cx-0.22*sz, cy+0.1*sz, hz, cx-0.08*sz, cy+0.22*sz, hz+0.1*sz, hwuOlive, hwuOliveL)
	case 1:
		m.OBox(v3(cx-0.05*sz, cy, hz+0.14*sz), v3(1, 0, 0), 0.24*sz, 0.18*sz, 0.14*sz, hwuBWall, hwuBWallL)
		for _, d := range []float64{-1, 1} {
			m.OBox(v3(cx+0.55*sz, cy+d*0.06*sz, hz+0.16*sz), v3(1, 0, 0), 0.45*sz, 0.025*sz, 0.05*sz, hwuBDark, hwuGun)
		}
		for i := 0; i < 3; i++ {
			m.OBox(v3(cx+(0.3+float64(i)*0.22)*sz, cy, hz+0.16*sz), v3(1, 0, 0), 0.03*sz, 0.12*sz, 0.08*sz, hwuSteel, hwuSteel)
		}
		m.GlowDot(hexc(0x9fe0ff), v3(cx+1.0*sz, cy, hz+0.16*sz), 0.04*sz)
		for _, d := range []float64{-1, 1} {
			m.Cylinder(cx-0.2*sz, cy+d*0.2*sz, hz, 0.25*sz, 0.06*sz, 8, hwuOlive)
		}
	case 2:
		m.OBox(v3(cx, cy, hz+0.08*sz), v3(1, 0, 0), 0.12*sz, 0.12*sz, 0.08*sz, hwuBDark, hwuGun)
		el := 0.6
		d := v3(math.Cos(el), 0, math.Sin(el))
		for _, s := range []float64{-1, 1} {
			p := v3(cx, cy+s*0.22*sz, hz+0.3*sz)
			m.Plate(hwuBWall, p.Add(d.Mul(-0.3*sz)).Add(v3(0, -s*0.1*sz, 0)), p.Add(d.Mul(0.3*sz)).Add(v3(0, -s*0.1*sz, 0)), p.Add(d.Mul(0.3*sz)).Add(v3(0, s*0.1*sz, 0)), p.Add(d.Mul(-0.3*sz)).Add(v3(0, s*0.1*sz, 0)))
			m.Rod(p.Add(d.Mul(-0.28*sz)), p.Add(d.Mul(0.28*sz)), 0.1*sz, 0.1*sz, 8, hwuBWall.Scale(1.05))
			for i := 0; i < 3; i++ {
				q := p.Add(d.Mul(0.285 * sz)).Add(v3(0, (float64(i)-1)*0.055*sz, 0))
				m.GlowDot(hexc(0x202020), q, 0.025*sz)
			}
		}
		m.Rod(v3(cx-0.15*sz, cy, hz+0.1*sz), v3(cx-0.15*sz, cy, hz+0.55*sz), 0.015*sz, 0.012*sz, 4, hwuBDark)
		m.Box(cx-0.2*sz, cy-0.1*sz, hz+0.55*sz, cx-0.1*sz, cy+0.1*sz, hz+0.62*sz, hwuSteel, hwuSteel)
	}
}

func hwuBld(m *Mesh, k BKind, c *SFBCtx) bool {
	s := c.S
	A := float64(c.Age)
	ag := 1 + 0.08*A
	pc := c.PC
	m.SetMat(MatMetal)
	switch k {
	case BTownCenter:
		hwuFirebase(m, c)
	case BHouse:
		hwuGenerator(m, c)
	case BMining, BLumber:
		hwuSupplyPad(m, c, k == BLumber)
	case BMill:
		hwuDepot(m, c)
	case BFarm:
		hwuFarm(m, c)
	case BDock:
		hwuDock(m, c)
	case BNursery:
		hwuPen(m, c)
	case BTech:
		hwuReactor(m, c)
	case BBarracks:
		hwuBarracks(m, c)
	case BStable, BSiege:
		hwuVehicleDepot(m, c, k == BSiege)
	case BAirbase:
		hwuAirPad(m, c)
	case BBlacksmith:
		hwuFieldArmory(m, c)
	case BUniversity:
		hwuLab(m, c)
	case BCastle:
		hwuArmory(m, c)
	case BMonastery:
		hwuForerunnerLab(m, c)
	case BMarket:
		hwuSpaceport(m, c)
	case BTower:
		hwuWatchTower(m, c)
	case BDefInf:
		hwuBTurret(m, s/2, s/2, 1.0*ag, 0, c)
	case BDefVeh:
		hwuBTurret(m, s/2-0.15, s/2, 1.5*ag, 1, c)
	case BDefAir:
		hwuBTurret(m, s/2, s/2, 1.6*ag, 2, c)
	case BSpecA:
		hwuDropBase(m, c)
	case BSpecB:
		hwuUplink(m, c)
	case BWonder:
		hwuGroundMAC(m, c)
	default:
		return false
	}
	_ = pc
	hwuBExtra(m, k, c)
	return true
}

func hwuFirebase(m *Mesh, c *SFBCtx) {
	A := c.Age
	ag := 1 + 0.08*float64(A)
	pc := c.PC
	m.Begin(0)
	hwuBOct(m, 2, 2, 1.98, 0.1)
	m.Begin(1)
	z1 := 0.95 * ag
	hwuBBlock(m, 0.7, 0.75, 3.25, 3.25, 0.1, z1, 0.16, hwuBWall, hwuBRoof)
	hwuBDoorX(m, 3.25, 1.45, 2.45, 0.62)
	hwuBWinX(m, 3.25, 0.95, 1.3, 0.7*ag, 0.07)
	hwuBWinX(m, 3.25, 2.6, 3.05, 0.7*ag, 0.07)
	hwuBWinY(m, 3.25, 0.9, 1.6, 0.7*ag, 0.07)
	hwuEmblem(m, v3(2.35, 3.25, 0.45*ag), 1, 0.27, hexc(0xd8d4c4), hwuBDark)
	m.Begin(2)
	for _, y := range []float64{1.05, 2.85} {
		m.Face(pc, v3(3.272, y-0.1, 0.2), v3(3.272, y+0.1, 0.2), v3(3.272, y+0.1, 0.62*ag), v3(3.272, y-0.1, 0.62*ag))
	}
	m.Face(pc, v3(2.95, 3.272, 0.22), v3(3.15, 3.272, 0.22), v3(3.15, 3.272, 0.62*ag), v3(2.95, 3.272, 0.62*ag))
	m.Begin(2)
	z2 := z1 + 0.45*ag
	hwuBBlock(m, 1.1, 1.15, 2.85, 2.9, z1, z2, 0.12, hwuBWallL, hwuBRoof)
	hwuBWinX(m, 2.85, 1.3, 2.7, z1+0.18*ag, 0.1)
	hwuBWinY(m, 2.9, 1.25, 2.7, z1+0.18*ag, 0.1)
	m.Begin(3)
	tz := z2 + 0.9*ag
	m.Box(0.95, 0.95, z1, 1.45, 1.45, tz, hwuBSteel, hwuBSteel)
	hwuBFrust(m, 0.75, 0.75, 1.65, 1.65, tz, tz+0.32, -0.08, hwuBDark, hwuBRoof)
	m.SetMat(MatGlass)
	m.Glow(hwuBWin.Scale(0.7), v3(1.75, 0.72, tz+0.08), v3(1.75, 1.75, tz+0.08), v3(1.75, 1.75, tz+0.25), v3(1.75, 0.72, tz+0.25))
	m.Glow(hwuBWin.Scale(0.7), v3(0.72, 1.75, tz+0.08), v3(1.75, 1.75, tz+0.08), v3(1.75, 1.75, tz+0.25), v3(0.72, 1.75, tz+0.25))
	m.SetMat(MatMetal)
	m.Box(0.75, 0.75, tz+0.32, 1.65, 1.65, tz+0.38, hwuBRoof, hwuBRoof.Scale(1.1))
	hwuBMast(m, 1.0, 1.0, tz+0.38, 0.8)
	hwuBDish(m, v3(1.45, 1.4, tz+0.7), v3(0.6, 0.6, 0.8), 0.28)
	sfFlag(m, 1.0, 1.0, tz+1.1, pc)
	m.Begin(1)
	hwuLandingPad(m, 3.35, 3.35, 0.5, 0.14)
	if A >= 1 {
		m.Begin(1)
		hwuBBlock(m, 0.25, 2.2, 0.75, 3.4, 0.1, 0.7*ag, 0.1, hwuBWall, hwuBRoof)
		hwuBBlock(m, 2.2, 0.25, 3.4, 0.75, 0.1, 0.7*ag, 0.1, hwuBWall, hwuBRoof)
		hwuBWinY(m, 3.4, 0.3, 0.7, 0.45*ag, 0.06)
		hwuBWinX(m, 3.4, 0.3, 0.7, 0.45*ag, 0.06)
	}
	if A >= 2 {
		for _, q := range [][2]float64{{0.35, 0.35}, {3.65, 0.4}, {0.4, 3.65}} {
			sub := NewMesh()
			hwuBTurret(sub, q[0], q[1], 0.6, 0, c)
			m.Append(sub)
		}
	}
	if A >= 3 {
		m.Begin(3)
		m.Box(2.55, 1.15, z2, 2.85, 1.45, z2+0.7, hwuBSteel, hwuBSteel)
		hwuBDish(m, v3(2.7, 1.3, z2+0.95), v3(0.5, 0.2, 1), 0.3)
		sfFlag(m, 2.7, 1.3, z2+1.25, pc)
		m.Rod(v3(2.7, 1.3, z2+0.7), v3(2.7, 1.3, z2+1.25), 0.015, 0.01, 4, hwuBDark)
	}
}

func hwuGenerator(m *Mesh, c *SFBCtx) {
	ag := 1 + 0.08*float64(c.Age)
	m.Begin(0)
	hwuBPad(m, 0.15, 0.15, 1.85, 1.85, 0.08)
	m.Begin(1)
	hwuBBlock(m, 0.3, 0.3, 1.2, 1.7, 0.08, 0.7*ag, 0.1, hwuBWall, hwuBRoof)
	hwuBDoorX(m, 1.2, 0.75, 1.15, 0.45)
	m.Face(c.PC, v3(1.222, 1.3, 0.25), v3(1.222, 1.6, 0.25), v3(1.222, 1.6, 0.55*ag), v3(1.222, 1.3, 0.55*ag))
	m.Begin(2)
	m.LatheAxis(v3(1.3, 1.0, 0.38), v3(1, 0, 0), 0.45, [][2]float64{{0, 0.24}, {0.1, 0.28}, {0.9, 0.28}, {1, 0.24}}, 10, hwuBSteel, true)
	for i := 0; i < 3; i++ {
		m.LatheAxis(v3(1.38+float64(i)*0.13, 1.0, 0.38), v3(1, 0, 0), 0.03, [][2]float64{{0, 0.29}, {1, 0.29}}, 10, hwuBDark, true)
	}
	m.Glow(hexc(0x80d8ff), v3(1.751, 0.85, 0.28), v3(1.751, 1.15, 0.28), v3(1.751, 1.15, 0.48), v3(1.751, 0.85, 0.48))
	for _, y := range []float64{0.7, 1.3} {
		m.Cylinder(0.75, y, 0.7*ag, 0.08, 0.22, 10, hwuBDark)
		m.Face(hexc(0x1a1a1a), v3(0.6, y-0.15, 0.7*ag+0.081), v3(0.9, y-0.15, 0.7*ag+0.081), v3(0.9, y+0.15, 0.7*ag+0.081), v3(0.6, y+0.15, 0.7*ag+0.081))
	}
	m.Rod(v3(0.3, 1.7, 0.5), v3(0.15, 1.9, 0.1), 0.02, 0.02, 4, hexc(0x1a1a1a))
	hwuBStripes(m, v3(0.3, 1.71, 0.1), v3(0.9, 0, 0), v3(0, 0, 0.05), 9)
}

func hwuSupplyPad(m *Mesh, c *SFBCtx, heavy bool) {
	m.Begin(0)
	hwuBPad(m, 0.08, 0.08, 1.92, 1.92, 0.06)
	m.Begin(1)
	hwuLandingPad(m, 0.85, 0.85, 0.72, 0.1)
	m.Begin(2)
	ol := hexc(0x5e6840)
	hwuCrate(m, 1.25, 0.2, 0.06, 0.55, 0.45, 0.4, ol)
	hwuCrate(m, 1.25, 0.7, 0.06, 0.55, 0.45, 0.4, ol.Scale(0.92))
	hwuCrate(m, 0.2, 1.3, 0.06, 0.45, 0.5, 0.4, ol.Scale(1.05))
	hwuCrate(m, 0.7, 1.3, 0.06, 0.45, 0.5, 0.4, hexc(0x6e6a50))
	hwuCrate(m, 1.25, 1.3, 0.06, 0.55, 0.5, 0.4, ol)
	if heavy || c.Age >= 2 {
		hwuCrate(m, 1.28, 0.25, 0.46, 0.5, 0.4, 0.36, hexc(0x6e6a50))
		hwuCrate(m, 0.75, 1.33, 0.46, 0.4, 0.45, 0.36, ol.Scale(0.95))
	}
	if heavy {
		hwuCrate(m, 1.28, 1.35, 0.46, 0.5, 0.42, 0.36, ol.Scale(1.05))
		hwuCrate(m, 0.6, 0.55, 0.1, 0.5, 0.5, 0.35, hexc(0x6e6a50))
	}
	m.Begin(3)
	h := 1.15
	if heavy {
		h = 1.45
	}
	m.Box(0.12, 0.12, 0.06, 0.32, 0.32, h, hwuHazard.Scale(0.85), hwuHazard)
	m.Rod(v3(0.22, 0.22, h), v3(1.3, 0.9, h+0.05), 0.035, 0.03, 5, hwuHazard)
	m.Rod(v3(1.3, 0.9, h+0.05), v3(1.3, 0.9, 0.7), 0.006, 0.006, 3, hexc(0x1a1a1a))
	m.Box(1.2, 0.8, 0.62, 1.4, 1.0, 0.7, hwuBDark, hwuBDark)
	m.Face(c.PC, v3(0.321, 0.15, 0.4), v3(0.321, 0.29, 0.4), v3(0.321, 0.29, 0.8), v3(0.321, 0.15, 0.8))
	m.Face(c.PC, v3(0.15, 0.321, 0.4), v3(0.29, 0.321, 0.4), v3(0.29, 0.321, 0.8), v3(0.15, 0.321, 0.8))
	hwuBLight(m, 1.85, 1.85, 0.7)
}

func hwuDepot(m *Mesh, c *SFBCtx) {
	m.Begin(0)
	hwuBPad(m, 0.1, 0.1, 1.9, 1.9, 0.06)
	m.Begin(1)
	m.Box(0.2, 0.25, 0.06, 1.35, 1.75, 0.4, hwuBWall, hwuBWall)
	hwuHalfCyl(m, 0.2, 1.35, 1.0, 0.4, 0.75, 8, hwuBRoof)
	hwuBDoorX(m, 1.36, 0.7, 1.3, 0.5)
	m.Face(c.PC, v3(1.37, 0.35, 0.15), v3(1.37, 0.6, 0.15), v3(1.37, 0.6, 0.38), v3(1.37, 0.35, 0.38))
	m.Begin(2)
	hwuCrate(m, 1.45, 0.25, 0.06, 0.35, 0.35, 0.28, hexc(0x5e6840))
	hwuCrate(m, 1.45, 1.4, 0.06, 0.35, 0.35, 0.28, hexc(0x7a6a48))
	hwuCrate(m, 1.5, 1.45, 0.34, 0.28, 0.28, 0.22, hexc(0x5e6840))
}

func hwuFarm(m *Mesh, c *SFBCtx) {
	s := c.S
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(0.05, 0.05, 0, s-0.05, s-0.05, 0.04, hexc(0x6a5a3a), hexc(0x7a6a44))
	m.SetMat(MatMetal)
	m.Begin(1)
	for i := 0; i < 7; i++ {
		y := 0.25 + float64(i)*0.38
		m.SetMat(MatLeaf)
		m.Box(0.2, y, 0.04, s-0.2, y+0.2, 0.2, hexc(0xb89a3a), hexc(0xd8b84a))
		m.SetMat(MatMetal)
	}
	m.Rod(v3(0.12, 0.12, 0.25), v3(s-0.12, 0.12, 0.25), 0.03, 0.03, 5, hwuBSteel)
	for _, x := range []float64{0.12, s - 0.12} {
		m.Rod(v3(x, 0.12, 0), v3(x, 0.12, 0.25), 0.03, 0.03, 5, hwuBSteel)
	}
	m.Begin(2)
	m.Box(1.8, 1.1, 0.12, 2.5, 1.7, 0.45, hexc(0xc8a030), hexc(0xd8b040))
	m.Box(2.5, 1.0, 0.12, 2.6, 1.8, 0.3, hwuBDark, hwuBDark)
	for _, q := range [][2]float64{{1.9, 1.08}, {1.9, 1.72}, {2.4, 1.08}, {2.4, 1.72}} {
		m.LatheAxis(v3(q[0], q[1]-0.04, 0.12), v3(0, 1, 0), 0.08, [][2]float64{{0, 0.12}, {1, 0.12}}, 8, hwuTire, true)
	}
	m.Face(c.PC, v3(1.85, 1.701, 0.25), v3(2.4, 1.701, 0.25), v3(2.4, 1.701, 0.4), v3(1.85, 1.701, 0.4))
}

func hwuDock(m *Mesh, c *SFBCtx) {
	s := c.S
	m.Begin(0)
	hwuBPad(m, 0.1, 0.1, s-0.1, s-0.1, 0.12)
	hwuBStripes(m, v3(s-0.1, 0.15, 0.121), v3(0, s-0.3, 0), v3(-0.1, 0, 0), 13)
	m.Begin(1)
	hwuBBlock(m, 0.2, 0.2, 1.2, 1.4, 0.12, 0.8, 0.1, hwuBWall, hwuBRoof)
	hwuBDoorX(m, 1.2, 0.45, 1.15, 0.55)
	hwuEmblem(m, v3(0.7, 1.4, 0.5), 1, 0.2, hexc(0xd8d4c4), hwuBDark)
	m.Begin(2)
	for _, y := range []float64{1.6, 2.7} {
		m.Box(1.6, y-0.06, 0.12, 1.72, y+0.06, 1.3, hwuHazard.Scale(0.85), hwuHazard)
		m.Box(2.75, y-0.06, 0.12, 2.87, y+0.06, 1.3, hwuHazard.Scale(0.85), hwuHazard)
	}
	m.Box(1.55, 1.5, 1.3, 2.92, 2.8, 1.4, hwuHazard.Scale(0.85), hwuHazard)
	m.Box(2.1, 2.0, 1.15, 2.4, 2.3, 1.3, hwuBDark, hwuBDark)
	m.Face(c.PC, v3(2.921, 1.6, 1.31), v3(2.921, 2.7, 1.31), v3(2.921, 2.7, 1.39), v3(2.921, 1.6, 1.39))
	hwuBLight(m, 2.85, 0.25, 0.9)
}

func hwuPen(m *Mesh, c *SFBCtx) {
	s := c.S
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(0.1, 0.1, 0, s-0.1, s-0.1, 0.03, hexc(0x6a6040), hexc(0x7a7048))
	m.SetMat(MatMetal)
	m.Begin(1)
	for _, w := range [][4]float64{{0.15, 0.15, s - 0.15, 0.2}, {0.15, s - 0.2, s - 0.15, s - 0.15}, {0.15, 0.15, 0.2, s - 0.15}, {s - 0.2, 0.15, s - 0.15, 1.2}, {s - 0.2, 1.9, s - 0.15, s - 0.15}} {
		m.Box(w[0], w[1], 0.15, w[2], w[3], 0.2, hwuBSteel, hwuBSteel)
		m.Box(w[0], w[1], 0.3, w[2], w[3], 0.35, hwuBSteel, hwuBSteel)
	}
	for i := 0; i < 6; i++ {
		t := 0.15 + float64(i)*0.54
		for _, q := range [][2]float64{{t, 0.17}, {t, s - 0.17}, {0.17, t}} {
			m.Box(q[0]-0.03, q[1]-0.03, 0, q[0]+0.03, q[1]+0.03, 0.4, hwuBDark, hwuBDark)
		}
	}
	m.Begin(2)
	hwuBBlock(m, 0.35, 0.35, 1.4, 1.5, 0.03, 0.75, 0.12, hwuBWall, hwuBRoof)
	hwuBDoorX(m, 1.4, 0.65, 1.2, 0.5)
	m.Face(c.PC, v3(0.5, 1.522, 0.3), v3(1.2, 1.522, 0.3), v3(1.2, 1.522, 0.45), v3(0.5, 1.522, 0.45))
}

func hwuReactor(m *Mesh, c *SFBCtx) {
	ag := 1 + 0.08*float64(c.Age)
	m.Begin(0)
	hwuBOct(m, 1.5, 1.5, 1.45, 0.1)
	m.Begin(1)
	hwuBFrust(m, 0.4, 0.4, 2.6, 2.6, 0.1, 0.55, 0.15, hwuBWall, hwuBRoof)
	hwuBDoorX(m, 2.55, 1.2, 1.8, 0.4)
	m.Begin(2)
	h := 1.5 * ag
	m.Cylinder(1.5, 1.5, 0.55, h, 0.62, 12, hwuBSteel)
	for i := 0; i < 3; i++ {
		z := 0.8 + float64(i)*0.38*ag
		m.Begin(2)
		m.LatheAxis(v3(1.5, 1.5, z), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.635}, {1, 0.635}}, 12, hexc(0x60c8ff), true)
		for j := len(m.cur.F) - 14; j < len(m.cur.F); j++ {
			if j >= 0 {
				m.cur.F[j].Glow = true
			}
		}
	}
	m.Frustum(1.5, 1.5, 0.55+h, 0.25, 0.62, 0.42, 12, hwuBDark)
	m.Glow(hexc(0xa0e8ff), v3(1.2, 1.2, 0.81+h), v3(1.8, 1.2, 0.81+h), v3(1.8, 1.8, 0.81+h), v3(1.2, 1.8, 0.81+h))
	m.Begin(3)
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		dx, dy := math.Cos(a), math.Sin(a)
		p0 := v3(1.5+dx*0.6, 1.5+dy*0.6, 0.55)
		p1 := v3(1.5+dx*1.05, 1.5+dy*1.05, 0.55)
		m.Face(hwuBWallL, p0, p1, p1.Add(v3(0, 0, 0.5*ag)), p0.Add(v3(0, 0, h*0.85)))
		m.Face(hwuBWall, p0.Add(v3(-dy*0.04, dx*0.04, 0)), p1.Add(v3(-dy*0.04, dx*0.04, 0)), p1.Add(v3(-dy*0.04, dx*0.04, 0.5*ag)), p0.Add(v3(-dy*0.04, dx*0.04, h*0.85)))
	}
	m.Face(c.PC, v3(2.622, 0.55, 0.2), v3(2.622, 0.95, 0.2), v3(2.622, 0.95, 0.45), v3(2.622, 0.55, 0.45))
	hwuBStripes(m, v3(0.45, 2.56, 0.12), v3(2.1, 0, 0), v3(0, 0, 0.06), 15)
}

func hwuBarracks(m *Mesh, c *SFBCtx) {
	ag := 1 + 0.08*float64(c.Age)
	pc := c.PC
	m.Begin(0)
	hwuBPad(m, 0.08, 0.08, 2.92, 2.92, 0.08)
	m.Begin(1)
	z1 := 0.85 * ag
	hwuBBlock(m, 0.3, 0.35, 2.2, 2.65, 0.08, z1, 0.14, hwuBWall, hwuBRoof)
	hwuBDoorX(m, 2.2, 0.9, 2.1, 0.6)
	hwuBWinY(m, 2.65, 0.45, 2.05, 0.62*ag, 0.07)
	hwuEmblem(m, v3(1.25, 2.65, 0.38), 1, 0.24, hexc(0xd8d4c4), hwuBDark)
	m.Face(pc, v3(2.222, 0.45, 0.2), v3(2.222, 0.75, 0.2), v3(2.222, 0.75, 0.7*ag), v3(2.222, 0.45, 0.7*ag))
	m.Face(pc, v3(2.222, 2.25, 0.2), v3(2.222, 2.55, 0.2), v3(2.222, 2.55, 0.7*ag), v3(2.222, 2.25, 0.7*ag))
	m.Begin(2)
	m.Box(0.6, 0.7, z1, 1.1, 1.3, z1+0.15, hwuBDark, hwuBSteel)
	hwuBMast(m, 0.55, 2.4, z1, 0.6)
	if c.Age >= 2 {
		hwuBBlock(m, 0.5, 1.5, 1.6, 2.45, z1, z1+0.35, 0.08, hwuBWallL, hwuBRoof)
		hwuBWinY(m, 2.45, 0.6, 1.5, z1+0.12, 0.08)
	}
	m.Begin(1)
	m.SetMat(MatCloth)
	for i := 0; i < 5; i++ {
		y := 0.3 + float64(i)*0.25
		if y > 0.75 && y < 2.2 {
			continue
		}
		m.Ellipsoid(v3(2.6, y, 0.14), v3(2.6, y+0.24, 0.14), 0.09, 6, hexc(0xa89a70))
		m.Ellipsoid(v3(2.6, y+0.12, 0.27), v3(2.6, y+0.36, 0.27), 0.09, 6, hexc(0x9a8c64))
	}
	m.SetMat(MatMetal)
	m.Begin(3)
	m.Rod(v3(2.7, 2.7, 0.08), v3(2.7, 2.7, 1.5*ag), 0.02, 0.015, 5, hwuBSteel)
	sfFlag(m, 2.7, 2.7, 1.5*ag, pc)
}

func hwuVehicleDepot(m *Mesh, c *SFBCtx, heavy bool) {
	s := c.S
	ag := 1 + 0.08*float64(c.Age)
	pc := c.PC
	m.Begin(0)
	hwuBPad(m, 0.06, 0.06, s-0.06, s-0.06, 0.08)
	m.Begin(1)
	x1 := s - 0.75
	z1 := 1.0 * ag
	if heavy {
		z1 = 1.2 * ag
	}
	hwuBBlock(m, 0.25, 0.3, x1, s-0.3, 0.08, z1, 0.18, hwuBWall, hwuBRoof)
	if heavy {
		hwuBDoorX(m, x1, 0.55, 1.75, 0.85*ag)
		hwuBDoorX(m, x1, 2.25, 3.45, 0.85*ag)
	} else {
		hwuBDoorX(m, x1, 0.65, 2.35, 0.75*ag)
	}
	hwuBWinY(m, s-0.3, 0.4, x1-0.2, z1-0.32, 0.07)
	hwuEmblem(m, v3((x1+0.25)/2, s-0.3, z1*0.45), 1, 0.26, hexc(0xd8d4c4), hwuBDark)
	m.Face(pc, v3(x1+0.022, 0.35, 0.2), v3(x1+0.022, 0.5, 0.2), v3(x1+0.022, 0.5, z1-0.25), v3(x1+0.022, 0.35, z1-0.25))
	m.Face(pc, v3(x1+0.022, s-0.5, 0.2), v3(x1+0.022, s-0.35, 0.2), v3(x1+0.022, s-0.35, z1-0.25), v3(x1+0.022, s-0.5, z1-0.25))
	m.Begin(1)
	m.SetMat(MatGrate)
	m.Face(hwuBDark.Scale(1.2), v3(x1, 0.6, 0.09), v3(s-0.1, 0.6, 0.03), v3(s-0.1, s-0.6, 0.03), v3(x1, s-0.6, 0.09))
	m.SetMat(MatMetal)
	hwuBStripes(m, v3(s-0.12, 0.6, 0.032), v3(0, s-1.2, 0), v3(-0.08, 0, 0), int((s-1.2)/0.12)|1)
	m.Begin(2)
	for _, y := range []float64{0.5, s - 0.5} {
		m.Box(0.4, y-0.05, z1, x1-0.1, y+0.05, z1+0.1, hwuHazard.Scale(0.85), hwuHazard)
	}
	gx := x1 * 0.55
	m.Box(gx-0.06, 0.45, z1+0.1, gx+0.06, s-0.45, z1+0.22, hwuHazard.Scale(0.85), hwuHazard)
	m.Box(gx-0.1, s*0.5-0.1, z1+0.22, gx+0.1, s*0.5+0.1, z1+0.32, hwuBDark, hwuBDark)
	if heavy {
		m.Begin(3)
		m.Box(0.15, 0.15, 0.08, 0.35, 0.35, z1+0.7, hwuHazard.Scale(0.85), hwuHazard)
		m.Rod(v3(0.25, 0.25, z1+0.7), v3(1.2, 0.9, z1+0.85), 0.04, 0.035, 5, hwuHazard)
		m.Rod(v3(1.2, 0.9, z1+0.85), v3(1.2, 0.9, z1+0.4), 0.006, 0.006, 3, hexc(0x1a1a1a))
		m.OBox(v3(1.2, 0.9, z1+0.3), v3(1, 0, 0), 0.3, 0.24, 0.1, hwuOlive, hwuOliveL)
		m.Rod(v3(1.45, 0.9, z1+0.32), v3(2.1, 0.9, z1+0.32), 0.04, 0.035, 6, hwuGunD)
	}
	hwuBLight(m, s-0.15, 0.15, 0.85)
	hwuBLight(m, s-0.15, s-0.15, 0.85)
}
