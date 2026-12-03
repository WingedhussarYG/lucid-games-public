package main

import "math"

func r24cPal(civ *CivData) SFPal {
	if f := sfOf(civ); f != nil {
		return f.Pal
	}
	return SFPal{Main: hexc(0x7d8a94), Sec: hexc(0x566270), Acc: hexc(0xd0a040), Metal: hexc(0x8d979e), Glow: hexc(0x6fe0ee), Dark: hexc(0x2a3138)}
}

func r24cSlab(m *Mesh, half float64, side, top RGB) {
	m.BevelBox(WorldFrame().At(0, 0, .03), half, half, .03, .015, side, top)
}

func r24cWideMesh(civ *CivData, pc RGB, env string, kind int) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	p := r24cPal(civ)
	switch kind {
	case cbSpaceCenter:
		r24cSpaceCenter(m, p, pc)
	case cbHyperGate:
		r24cHyperGate(m, p, pc)
	case cbRingPort:
		r24cRingPort(m, p, pc)
	case cbMonFaction:
		r24cFactionMonument(m, civ, p, pc)
	case cbMonTomb:
		r24cTomb(m, p, pc)
	case cbMonTree:
		r24cWorldTree(m, p, pc)
	case cbMonPalace:
		r24cPalace(m, p, pc)
	case cbMonLibrary:
		r24cLibrary(m, p, pc)
	case cbMonColossus:
		r24cColossus(m, p, pc)
	case cbMonLighthouse:
		r24cLighthouse(m, p, pc)
	default:
		m.SetMat(MatCut)
		r24cSlab(m, .44, hexc(0x5c5a55), hexc(0x77746c))
	}
	return m
}

func r24cSpaceCenter(m *Mesh, p SFPal, pc RGB) {
	con := hexc(0x6f767c)
	m.SetMat(MatFerro)
	r24cSlab(m, 1.42, con.Scale(.7), con)

	m.Prism(-.62, -.55, .06, .1, .52, 8, con.Scale(.82))
	m.Box(-.75, -.2, .06, -.49, .55, .08, hexc(0x2c3136), hexc(0x383d42))

	m.SetMat(MatPaint)
	white := hexc(0xdfe3e6)
	m.Lathe(-.62, -.55, .2, 1.75, [][2]float64{{0, .15}, {.6, .15}, {.64, .12}, {.86, .12}, {1, 0}}, 8, white, false)
	m.Cylinder(-.62, -.55, .2+1.75*.42, .09, .153, 8, pc)
	for i := 0; i < 4; i++ {
		a := math.Pi/4 + float64(i)*math.Pi/2
		x, y := -.62+math.Cos(a)*.21, -.55+math.Sin(a)*.21
		m.Lathe(x, y, .18, .8, [][2]float64{{0, .07}, {.8, .07}, {1, 0}}, 6, p.Main, false)
		m.Cone(x, y, .1, .1, .06, 6, p.Dark)
	}

	m.SetMat(MatMetal)
	tx, ty := -.98, -.55
	for _, d := range [][2]float64{{-.09, -.09}, {.09, -.09}, {.09, .09}, {-.09, .09}} {
		m.Rod(v3(tx+d[0], ty+d[1], .06), v3(tx+d[0], ty+d[1], 1.85), .014, .014, 4, p.Metal)
	}
	for i := 0; i < 8; i++ {
		z := .2 + float64(i)*.22
		m.Rod(v3(tx-.09, ty-.09, z), v3(tx+.09, ty+.09, z+.22), .008, .008, 4, p.Metal.Scale(.8))
		m.Box(tx-.1, ty-.1, z, tx+.1, ty+.1, z+.015, p.Metal.Scale(.7), p.Metal)
	}
	for _, z := range []float64{.75, 1.25, 1.6} {
		m.Box(tx+.08, ty-.03, z, -.74, ty+.03, z+.035, p.Sec, p.Sec.Scale(1.1))
	}

	m.SetMat(MatPaint)
	m.BevelBox(WorldFrame().At(.7, -.62, .56), .52, .5, .5, .03, p.Main, p.Main.Scale(1.1))
	m.Box(.42, -.11, .08, .98, -.1, .96, p.Dark, p.Dark)
	m.Box(.2, -.115, .7, 1.2, -.105, .8, pc, pc)
	for i := 0; i < 5; i++ {
		m.Box(.25+float64(i)*.2, -1.0, 1.06, .31+float64(i)*.2, -.24, 1.1, p.Metal, p.Metal.Scale(1.1))
	}

	m.Prism(.86, .82, .06, 1.05, .1, 8, p.Sec)
	m.Frustum(.86, .82, 1.11, .1, .1, .2, 8, p.Main)
	m.SetMat(MatGlass)
	m.Prism(.86, .82, 1.21, .1, .2, 8, p.Glow.Mix(hexc(0x1c3d4a), .55))
	m.SetMat(MatMetal)
	m.Frustum(.86, .82, 1.31, .05, .21, .14, 8, p.Metal)
	m.Rod(v3(.86, .82, 1.36), v3(.86, .82, 1.75), .012, .004, 4, p.Metal)
	m.GlowDot(hexc(0xff5540), v3(.86, .82, 1.76), .03)
	m.SetMat(MatPaint)
	m.Box(.45, .62, .06, 1.25, 1.02, .28, p.Main.Scale(.9), p.Main)

	m.SetMat(MatMetal)
	m.Frustum(-.72, .78, .06, .32, .16, .07, 6, p.Sec)
	m.LatheAxis(v3(-.72, .78, .42), v3(.45, .45, .77), .2, [][2]float64{{0, .05}, {.4, .26}, {1, .42}}, 12, white.Scale(.9), false)
	m.Rod(v3(-.72, .78, .42), v3(-.57, .93, .68), .01, .006, 4, p.Metal)

	for i := 0; i < 3; i++ {
		m.Sphere(-.1+float64(i)*.3, .98, .2, .13, 8, white.Scale(.85))
		m.Cylinder(-.1+float64(i)*.3, .98, .06, .06, .07, 6, p.Metal)
	}
	for i := 0; i < 6; i++ {
		m.GlowDot(p.Glow, v3(-.2+float64(i)*.22, .3, .07), .022)
	}
}

func r24cHyperGate(m *Mesh, p SFPal, pc RGB) {
	con := hexc(0x5d646c)
	m.SetMat(MatFerro)
	r24cSlab(m, 1.42, con.Scale(.7), con)
	side := v3(1, -1, 0).Norm()
	c := v3(-.1, -.1, 0)
	zc, R := 1.35, 1.1
	at := func(a float64) V3 { return c.Add(side.Mul(math.Cos(a) * R)).Add(v3(0, 0, zc+math.Sin(a)*R)) }
	// hexagonal leap frame with corner nodes
	m.SetMat(MatMetal)
	for i := 0; i < 6; i++ {
		a0, a1 := float64(i)*math.Pi/3, float64(i+1)*math.Pi/3
		m.Rod(at(a0), at(a1), .085, .085, 6, p.Main)
		m.Rod(at(a0).Add(v3(0, 0, -.03)), at(a1).Add(v3(0, 0, -.03)), .03, .03, 4, p.Sec)
		n := at(a0)
		m.Sphere(n.X, n.Y, n.Z, .14, 8, p.Sec)
		m.GlowDot(p.Glow, n, .06)
	}
	// support pylons under the lower edge
	for _, a := range []float64{4 * math.Pi / 3, 5 * math.Pi / 3} {
		b := at(a)
		m.Lathe(b.X, b.Y, .06, b.Z-.06, [][2]float64{{0, .2}, {.2, .14}, {1, .1}}, 6, p.Sec, true)
	}
	// energy lattice: horizontal bands clipped to the hexagon
	m.SetMat(MatFlat)
	for z := zc - R*.82; z < zc+R*.82; z += .13 {
		hw := (R - math.Abs(z-zc)/math.Sqrt(3)) * .9
		a := c.Add(side.Mul(-hw))
		b := c.Add(side.Mul(hw))
		m.Glow(p.Glow.Mix(hexc(0x1b2a55), .3), v3(a.X, a.Y, z), v3(b.X, b.Y, z), v3(b.X, b.Y, z+.035), v3(a.X, a.Y, z+.035))
	}
	for i := -2; i <= 2; i++ {
		q := c.Add(side.Mul(float64(i) * .3))
		hz := (R - math.Abs(float64(i)*.3)) * math.Sqrt(3) / 2 * .95
		m.Glow(hexc(0xffffff).Mix(p.Glow, .5), v3(q.X, q.Y, zc-hz), v3(q.X+.012, q.Y+.012, zc-hz), v3(q.X+.012, q.Y+.012, zc+hz), v3(q.X, q.Y, zc+hz))
	}
	// approach rails toward the frame
	m.SetMat(MatMetal)
	ax := v3(1, 1, 0).Norm()
	for _, s := range []float64{-.25, .25} {
		a := c.Add(side.Mul(s)).Add(ax.Mul(-1.2))
		b := c.Add(side.Mul(s)).Add(ax.Mul(-.15))
		m.Rod(v3(a.X, a.Y, .1), v3(b.X, b.Y, .4), .03, .03, 5, p.Metal)
	}
	for _, q := range [][2]float64{{1.05, -.3}, {-.3, 1.05}, {1.1, 1.1}, {.55, .55}} {
		h := 1.0
		if q[0] == .55 {
			h = .35
		}
		m.Prism(q[0], q[1], .06, h, .11, 6, p.Sec)
		for z := .25; z < h; z += .22 {
			m.Torus(v3(q[0], q[1], z), v3(0, 0, 1), .14, .022, 10, 4, p.Glow)
		}
		m.Cone(q[0], q[1], .06+h, .16, .09, 6, p.Main)
		m.TubePath([]V3{v3(q[0], q[1], .1), v3((q[0]+c.X)/2, (q[1]+c.Y)/2, .1), v3(c.X+.2, c.Y+.2, .12)}, .03, .03, 5, p.Dark)
	}
	m.SetMat(MatPaint)
	m.BevelBox(WorldFrame().At(-1.0, -1.0, .22), .3, .3, .16, .02, p.Main, p.Main.Scale(1.1))
	m.Box(-1.25, -.72, .2, -.75, -.7, .28, pc, pc)
}

func r24cRingPort(m *Mesh, p SFPal, pc RGB) {
	con := hexc(0x636a72)
	m.SetMat(MatFerro)
	r24cSlab(m, 1.92, con.Scale(.7), con)
	m.SetMat(MatPaint)

	for i := 0; i < 12; i++ {
		a := float64(i) * math.Pi / 6
		x, y := math.Cos(a)*1.45, math.Sin(a)*1.45
		m.Box(x-.07, y-.07, .06, x+.07, y+.07, .42, p.Sec, p.Sec)
	}
	m.Torus(v3(0, 0, .5), v3(0, 0, 1), 1.45, .13, 28, 6, p.Main)
	m.Torus(v3(0, 0, .62), v3(0, 0, 1), 1.45, .03, 28, 4, pc)

	m.SetMat(MatMetal)
	m.Lathe(0, 0, .06, 4.6, [][2]float64{{0, .62}, {.05, .5}, {.1, .3}, {.2, .2}, {.55, .13}, {1, .07}}, 8, p.Main, true)
	for i := 0; i < 4; i++ {
		a := math.Pi/4 + float64(i)*math.Pi/2
		m.Rod(v3(math.Cos(a)*1.3, math.Sin(a)*1.3, .5), v3(math.Cos(a)*.18, math.Sin(a)*.18, 1.5), .045, .03, 5, p.Sec)
		m.Rod(v3(math.Cos(a)*.85, math.Sin(a)*.85, .06), v3(math.Cos(a)*.14, math.Sin(a)*.14, 2.4), .03, .02, 5, p.Metal)
	}
	for _, z := range []float64{1.1, 1.9, 2.8, 3.6} {
		m.Torus(v3(0, 0, z), v3(0, 0, 1), .26-.03*z/1.2+.08, .03, 12, 4, p.Glow)
		m.Box(.12, -.05, z-.25, .24, .05, z-.1, pc, pc.Scale(1.1))
	}

	m.Torus(v3(0, 0, 3.95), v3(0, 0, 1), 1.75, .075, 32, 5, p.Sec)
	m.Torus(v3(0, 0, 3.95), v3(0, 0, 1), 1.62, .02, 32, 4, p.Glow)
	for i := 0; i < 8; i++ {
		a := math.Pi/8 + float64(i)*math.Pi/4
		x, y := math.Cos(a)*1.75, math.Sin(a)*1.75
		m.OBox(v3(x, y, 3.95), v3(-math.Sin(a), math.Cos(a), 0), .16, .11, .09, p.Main, pc)
		m.Rod(v3(x, y, 3.95), v3(0, 0, 4.6), .008, .008, 4, p.Metal)
		if i%2 == 0 {
			m.Rod(v3(x, y, 3.9), v3(math.Cos(a)*1.45, math.Sin(a)*1.45, .6), .012, .012, 4, p.Metal.Scale(.8))
		}
	}
	m.GlowDot(hexc(0xff5540), v3(0, 0, 4.7), .05)

	m.SetMat(MatPaint)
	for i, q := range [][2]float64{{1.3, -1.3}, {-1.3, 1.3}, {-1.35, -1.35}} {
		m.BevelBox(WorldFrame().At(q[0], q[1], .22), .36, .3, .16, .02, p.Main.Scale(.9+.05*float64(i)), p.Main)
		m.Box(q[0]-.36, q[1]+.3, .25, q[0]+.36, q[1]+.31, .31, pc, pc)
	}
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		m.GlowDot(p.Glow, v3(math.Cos(a)*1.0, math.Sin(a)*1.0, .07), .03)
	}
}

func r24cStone(p SFPal) (RGB, RGB) {
	s := p.Main.Mix(hexc(0xb9ad92), .62)
	return s.Scale(.74), s
}

func r24cFactionMonument(m *Mesh, civ *CivData, p SFPal, pc RGB) {
	side, top := r24cStone(p)
	m.SetMat(MatCut)
	r24cSlab(m, 1.92, side.Scale(.9), top.Scale(.92))
	m.BevelBox(WorldFrame().At(0, 0, .16), 1.7, 1.7, .1, .03, side, top)
	m.BevelBox(WorldFrame().At(0, 0, .34), 1.45, 1.45, .08, .03, side, top.Scale(1.04))
	{
		for i := 0; i < 5; i++ {
			z := .06 + float64(i)*.072
			m.Box(-.35, 1.9-float64(i)*.09-.09, z-.06, .35, 1.9-float64(i)*.09, z+.012, side, top)
			m.Box(1.9-float64(i)*.09-.09, -.35, z-.06, 1.9-float64(i)*.09, .35, z+.012, side, top)
		}
	}
	w := colonyFitMesh(qfCityBuildingBase(civ, pc, BWonder, 3), 2.7, 0)
	w.Transform(func(q V3) V3 { return q.Add(v3(0, 0, .42)) })
	m.Append(w)
	m.SetMat(MatCut)
	for i := 0; i < 4; i++ {
		a := math.Pi/4 + float64(i)*math.Pi/2
		x, y := math.Cos(a)*2.25, math.Sin(a)*2.25
		m.Lathe(x, y, .26, 1.5, [][2]float64{{0, .13}, {.86, .08}, {1, 0}}, 4, top, false)
		m.Box(x-.17, y-.17, .26, x+.17, y+.17, .36, side, top)
		m.GlowDot(p.Glow, v3(x, y, 1.78), .05)
		m.Flag(math.Cos(a+.5)*1.75, math.Sin(a+.5)*1.75, .42, 1.1, pc)
		m.Flag(math.Cos(a-.5)*1.75, math.Sin(a-.5)*1.75, .42, 1.1, pc)
	}
}

func r24cTomb(m *Mesh, p SFPal, pc RGB) {
	side, top := r24cStone(p)
	gold := p.Acc.Mix(hexc(0xe2b84a), .6)
	m.SetMat(MatCut)
	r24cSlab(m, 1.42, side.Scale(.9), top.Scale(.9))
	z := .06
	for i := 0; i < 5; i++ {
		h := 1.12 - float64(i)*.19
		m.BevelBox(WorldFrame().At(-.12, -.12, z+.15), h, h, .15, .02, side.Scale(1-.03*float64(i)), top)
		z += .3
	}

	for i := 0; i < 14; i++ {
		t := float64(i) / 14
		zz := .06 + t*1.5
		d := 1.3 - t*.95
		m.Box(-.3, d-.02, .06, .06, d+.08, zz+.11, side.Scale(.9), top.Scale(1.05))
		m.Box(d-.02, -.3, .06, d+.08, .06, zz+.11, side.Scale(.9), top.Scale(1.05))
	}

	for _, q := range [][2]float64{{-.36, -.36}, {.12, -.36}, {-.36, .12}, {.12, .12}} {
		m.Prism(q[0], q[1], z, .36, .05, 6, top)
	}
	m.Box(-.44, -.44, z+.36, .2, .2, z+.44, side, top)
	m.SetMat(MatMetal)
	m.Pyramid(-.4, -.4, .16, .16, z+.44, .3, gold)
	m.GlowDot(p.Glow, v3(-.12, -.12, z+.2), .09)

	m.SetMat(MatCut)
	for _, q := range [][3]float64{{.5, 1.15, 0}, {1.15, .5, 1}, {-.75, 1.15, 0}, {1.15, -.75, 1}} {
		x, y := q[0], q[1]
		m.Box(x-.17, y-.17, .06, x+.17, y+.17, .2, side, top)
		m.BevelBox(WorldFrame().At(x, y, .37), .12, .12, .17, .02, top.Scale(.95), top)
		m.BevelBox(WorldFrame().At(x, y, .68), .1, .1, .15, .03, top, top.Scale(1.05))
		m.Prism(x, y, .83, .14, .07, 6, top)
		m.SetMat(MatMetal)
		m.Pyramid(x-.08, y-.08, x+.08, y+.08, .97, .1, gold)
		m.SetMat(MatCut)
	}
	for _, q := range [][2]float64{{1.2, 1.2}, {-1.22, .6}, {.6, -1.22}} {
		m.Lathe(q[0], q[1], .06, 1.25, [][2]float64{{0, .09}, {.88, .055}, {1, 0}}, 4, top, false)
	}
	m.Flag(-.12, -.12, z+.7, .5, pc)
	for _, q := range [][2]float64{{.25, 1.3}, {1.3, .25}} {
		m.Cylinder(q[0], q[1], .06, .16, .06, 6, side)
		m.GlowDot(hexc(0xffa040), v3(q[0], q[1], .27), .06)
	}
}

func r24cWorldTree(m *Mesh, p SFPal, pc RGB) {
	bark := hexc(0x6b4a2e).Mix(p.Dark, .15)
	leaf := hexc(0x3f8a45).Mix(p.Sec, .12)
	m.SetMat(MatCut)
	r24cSlab(m, 1.42, hexc(0x4d5a3c), hexc(0x62754a))
	m.SetMat(MatBark)
	for i := 0; i < 8; i++ {
		a := float64(i)*math.Pi/4 + .2
		l := 1.0 + .3*math.Sin(float64(i)*2.3)
		m.TubePath([]V3{v3(math.Cos(a)*.3, math.Sin(a)*.3, .55), v3(math.Cos(a)*.6, math.Sin(a)*.6, .22), v3(math.Cos(a+.25)*l, math.Sin(a+.25)*l, .07)}, .15, .04, 6, bark.Scale(.9+.1*math.Sin(float64(i))))
	}
	m.Lathe(0, 0, .06, 2.3, [][2]float64{{0, .62}, {.12, .43}, {.35, .33}, {.7, .27}, {1, .2}}, 7, bark, false)
	type bough struct{ a, r, z, s float64 }
	boughs := []bough{{.3, .95, 2.5, .62}, {1.7, 1.0, 2.75, .6}, {2.9, .9, 2.45, .58}, {4.2, 1.0, 2.7, .6}, {5.4, .85, 2.55, .56}, {0, 0, 3.3, .8}, {1.0, .5, 3.15, .6}, {3.6, .5, 3.2, .6}}
	for i, b := range boughs {
		x, y := math.Cos(b.a)*b.r, math.Sin(b.a)*b.r
		m.SetMat(MatBark)
		m.TubePath([]V3{v3(0, 0, 1.75), v3(x*.5, y*.5, b.z-.5), v3(x, y, b.z-.1)}, .13, .05, 6, bark)
		m.SetMat(MatCloth)
		m.rock(x, y, b.z-.35, b.s, b.s*1.05, float64(i)*.7, 7, leaf.Scale(.86+.07*float64(i%4)), i+3)
		m.rock(x*.82, y*.82, b.z+.12, b.s*.62, b.s*.7, float64(i)*1.3, 6, leaf.Scale(1.02+.05*float64(i%3)), i+11)
	}
	m.SetMat(MatFlat)
	for i := 0; i < 14; i++ {
		a := float64(i) * 2.4
		rr := .55 + .5*math.Abs(math.Sin(float64(i)*1.7))
		z := 2.05 + .5*math.Abs(math.Cos(float64(i)*.9))
		m.Rod(v3(math.Cos(a)*rr, math.Sin(a)*rr, z+.3), v3(math.Cos(a)*rr, math.Sin(a)*rr, z), .006, .006, 3, leaf.Scale(.7))
		m.GlowDot(p.Glow.Mix(hexc(0xfff0a0), .5), v3(math.Cos(a)*rr, math.Sin(a)*rr, z-.03), .045)
	}

	m.SetMat(MatCut)
	st := hexc(0x8f8a7c)
	for i := 0; i < 8; i++ {
		a := float64(i)*math.Pi/4 + math.Pi/8
		m.rock(math.Cos(a)*1.22, math.Sin(a)*1.22, .06, .09, .34, a, 5, st, i)
	}
	m.Box(.75, .75, .06, 1.0, 1.0, .18, st.Scale(.8), st)
	m.GlowDot(p.Glow, v3(.875, .875, .24), .06)
	m.Flag(1.15, .6, .06, .6, pc)
}

func r24cPalace(m *Mesh, p SFPal, pc RGB) {
	side, top := r24cStone(p)
	roof := p.Sec.Mix(hexc(0x3d5a8c), .35)
	gold := p.Acc.Mix(hexc(0xe2b84a), .6)
	m.SetMat(MatCut)
	r24cSlab(m, 1.42, side.Scale(.9), top.Scale(.9))
	m.BevelBox(WorldFrame().At(0, 0, .14), 1.3, 1.3, .08, .02, side, top)

	m.Box(-.6, -.6, .22, .6, .6, 1.0, top.Scale(.96), top)
	m.SetMat(MatTile)
	m.Hip(-.6, -.6, .6, .6, 1.0, .3, .06, .3, roof)
	m.SetMat(MatCut)
	m.Prism(0, 0, 1.2, .35, .36, 8, top)
	m.SetMat(MatMetal)
	m.Onion(0, 0, 1.55, .4, .62, 10, gold)
	m.Rod(v3(0, 0, 2.15), v3(0, 0, 2.5), .015, .004, 4, gold)

	for _, q := range [][4]float64{{-1.2, -.5, -.6, .3}, {-.5, -1.2, .3, -.6}} {
		m.SetMat(MatCut)
		m.Box(q[0], q[1], .22, q[2], q[3], .72, top.Scale(.93), top)
		m.SetMat(MatTile)
		m.Hip(q[0], q[1], q[2], q[3], .72, .2, .04, .6, roof)
	}

	for _, q := range [][2]float64{{-1.15, -1.15}, {1.1, -1.15}, {-1.15, 1.1}, {1.1, 1.1}} {
		m.SetMat(MatCut)
		m.Prism(q[0], q[1], .22, 1.15, .16, 8, top.Scale(.98))
		m.Prism(q[0], q[1], 1.37, .08, .2, 8, side)
		m.SetMat(MatTile)
		m.Cone(q[0], q[1], 1.45, .5, .2, 8, roof)
		m.Flag(q[0], q[1], 1.9, .4, pc)
	}

	m.SetMat(MatCut)
	for i := 0; i < 6; i++ {
		t := -.5 + float64(i)*.2
		m.Cylinder(t, .78, .22, .6, .04, 6, top.Scale(1.05))
		m.Cylinder(.78, t, .22, .6, .04, 6, top.Scale(1.05))
	}
	m.Box(-.6, .6, .82, .6, .86, .9, side, top)
	m.Box(.6, -.6, .82, .86, .6, .9, side, top)
	m.SetMat(MatFlat)
	for i := 0; i < 5; i++ {
		t := -.4 + float64(i)*.2
		m.Box(t-.04, .601, .4, t+.04, .605, .62, hexc(0xffd27a), hexc(0xffd27a))
		m.Box(.601, t-.04, .4, .605, t+.04, .62, hexc(0xffd27a), hexc(0xffd27a))
	}

	m.SetMat(MatCut)
	m.Torus(v3(.95, .95, .26), v3(0, 0, 1), .16, .03, 10, 4, top)
	m.GlowDot(hexc(0x8fd6ee), v3(.95, .95, .3), .07)
}

func r24cLibrary(m *Mesh, p SFPal, pc RGB) {
	side, top := r24cStone(p)
	roof := p.Sec.Mix(hexc(0x6a7f8f), .4)
	m.SetMat(MatCut)
	r24cSlab(m, 1.42, side.Scale(.9), top.Scale(.9))
	for i := 0; i < 3; i++ {
		m.Prism(-.1, -.1, .06+float64(i)*.07, .07, 1.08-float64(i)*.1, 12, side.Scale(1+.04*float64(i)))
	}
	m.Prism(-.1, -.1, .27, .78, .66, 12, top)
	for i := 0; i < 12; i++ {
		a := float64(i)*math.Pi/6 + math.Pi/12
		m.Cylinder(-.1+math.Cos(a)*.8, -.1+math.Sin(a)*.8, .27, .7, .045, 6, top.Scale(1.06))
	}
	m.Prism(-.1, -.1, .97, .1, .88, 12, side)
	m.Prism(-.1, -.1, 1.07, .22, .58, 12, top)
	m.SetMat(MatTile)
	m.Dome(-.1, -.1, 1.29, .6, .55, 12, roof)
	m.SetMat(MatCut)
	m.Prism(-.1, -.1, 1.8, .16, .12, 8, top)
	m.SetMat(MatGlass)
	m.Prism(-.1, -.1, 1.86, .08, .125, 8, p.Glow.Mix(hexc(0xfff0b0), .5))
	m.SetMat(MatTile)
	m.Cone(-.1, -.1, 1.96, .2, .14, 8, roof)

	for _, q := range [][4]float64{{.55, -1.25, 1.3, -.55}, {-1.25, .55, -.55, 1.3}} {
		m.SetMat(MatCut)
		m.Box(q[0], q[1], .06, q[2], q[3], .6, top.Scale(.94), top)
		m.SetMat(MatTile)
		if q[0] > 0 {
			m.GableY(q[0], q[1], q[2], q[3], .6, .24, .04, roof, top)
		} else {
			m.GableX(q[0], q[1], q[2], q[3], .6, .24, .04, roof, top)
		}
	}

	m.SetMat(MatCut)
	m.Prism(1.0, 1.0, .06, 1.5, .2, 8, top.Scale(.97))
	m.Prism(1.0, 1.0, 1.56, .07, .25, 8, side)
	m.SetMat(MatMetal)
	brass := p.Acc.Mix(hexc(0xd9aa4e), .6)
	m.Torus(v3(1.0, 1.0, 1.95), v3(1, 0, .3), .26, .018, 14, 4, brass)
	m.Torus(v3(1.0, 1.0, 1.95), v3(0, 1, .3), .22, .018, 14, 4, brass)
	m.Torus(v3(1.0, 1.0, 1.95), v3(0, 0, 1), .26, .018, 14, 4, brass)
	m.Rod(v3(1.0, 1.0, 1.63), v3(1.0, 1.0, 1.95), .02, .02, 4, brass)
	m.GlowDot(p.Glow, v3(1.0, 1.0, 1.95), .07)
	m.Flag(-1.2, -1.2, .06, .9, pc)
	m.SetMat(MatFlat)
	for i := 0; i < 12; i += 2 {
		a := float64(i)*math.Pi/6 + math.Pi/4
		m.GlowDot(hexc(0xffd27a), v3(-.1+math.Cos(a)*.67, -.1+math.Sin(a)*.67, .62), .04)
	}
}

func r24cColossus(m *Mesh, p SFPal, pc RGB) {
	side, top := r24cStone(p)
	br := p.Metal.Mix(hexc(0xb07a3c), .6)
	hi := br.Scale(1.18)
	m.SetMat(MatCut)
	r24cSlab(m, 1.42, side.Scale(.9), top.Scale(.9))
	m.BevelBox(WorldFrame().At(0, 0, .2), 1.0, 1.0, .14, .03, side, top)
	m.BevelBox(WorldFrame().At(0, 0, .46), .72, .72, .12, .03, side, top.Scale(1.04))
	m.Box(-.5, .72, .34, .5, .735, .52, pc, pc)
	m.Box(.72, -.5, .34, .735, .5, .52, pc, pc)
	m.SetMat(MatMetal)
	f := v3(1, 1, 0).Norm()
	l := v3(-1, 1, 0).Norm()
	at := func(a, b, z float64) V3 { return f.Mul(a).Add(l.Mul(b)).Add(v3(0, 0, z)) }

	for _, s := range []float64{-1, 1} {
		m.OBox(at(.06, s*.2, .64), f, .2, .11, .06, br.Scale(.8), br)
		m.HDLimb(at(0, s*.2, .68), at(.02, s*.19, 1.3), f, .13, .13, .12, .12, .11, .11, .02, br)
		m.HDLimb(at(.02, s*.19, 1.3), at(0, s*.15, 1.95), f, .15, .15, .16, .16, .14, .14, .02, br)
		m.OBox(at(.1, s*.19, 1.3), f, .05, .1, .1, hi, hi)
	}

	m.LatheAxis(at(0, 0, 1.75), v3(0, 0, 1), .35, [][2]float64{{0, .36}, {1, .27}}, 6, br.Scale(.9), false)
	m.LatheAxis(at(0, 0, 2.05), v3(0, 0, 1), .75, [][2]float64{{0, .26}, {.5, .33}, {.85, .36}, {1, .2}}, 6, br, true)
	m.OBox(at(.2, 0, 2.5), f, .06, .2, .16, hi, hi)
	for _, s := range []float64{-1, 1} {
		m.OBox(at(0, s*.44, 2.72), f, .16, .13, .1, hi, hi.Scale(1.05))
	}

	m.LatheAxis(at(0, 0, 2.8), v3(0, 0, 1), .14, [][2]float64{{0, .1}, {1, .1}}, 6, br, false)
	m.LatheAxis(at(0, 0, 2.92), v3(0, 0, 1), .34, [][2]float64{{0, .15}, {.45, .18}, {.85, .13}, {1, .04}}, 6, hi, true)
	m.OBox(at(-.02, 0, 3.3), f, .2, .025, .1, pc, pc)

	m.HDLimb(at(0, -.46, 2.72), at(.12, -.6, 3.05), f, .1, .1, .1, .1, .09, .09, .02, br)
	m.HDLimb(at(.12, -.6, 3.05), at(.2, -.6, 3.45), f, .09, .09, .09, .09, .08, .08, .02, br)
	m.OBox(at(.2, -.6, 3.5), l, .16, .03, .03, hi, hi)
	m.Lathe(at(.2, -.6, 0).X, at(.2, -.6, 0).Y, 3.5, 1.1, [][2]float64{{0, .06}, {.85, .045}, {1, 0}}, 4, hexc(0xd9dde0), false)

	m.HDLimb(at(0, .46, 2.72), at(.1, .56, 2.3), f, .1, .1, .1, .1, .09, .09, .02, br)
	m.HDLimb(at(.1, .56, 2.3), at(.3, .5, 2.05), f, .09, .09, .09, .09, .08, .08, .02, br)
	m.LatheAxis(at(.38, .5, 2.1), f, .07, [][2]float64{{0, .42}, {.6, .4}, {1, .12}}, 8, hi, true)
	m.LatheAxis(at(.45, .5, 2.1), f, .03, [][2]float64{{0, .2}, {1, .16}}, 8, pc, true)

	m.SetMat(MatCut)
	for _, q := range [][2]float64{{1.15, 1.15}, {-1.15, 1.15}, {1.15, -1.15}} {
		m.Frustum(q[0], q[1], .06, .3, .07, .13, 6, side)
		m.GlowDot(hexc(0xff9a3a), v3(q[0], q[1], .42), .09)
	}
}

func r24cLighthouse(m *Mesh, p SFPal, pc RGB) {
	side, top := r24cStone(p)
	sea := hexc(0x3f7f9e)
	m.SetMat(MatFlat)
	r24cSlab(m, 1.42, sea.Scale(.7), sea)
	m.SetMat(MatCut)
	rk := hexc(0x7a7468)
	for i := 0; i < 7; i++ {
		a := float64(i) * .9
		m.rock(-.2+math.Cos(a)*.62, -.2+math.Sin(a)*.62, .06, .5, .3+.1*float64(i%3), a, 6, rk.Scale(.9+.04*float64(i%3)), i)
	}
	m.Prism(-.2, -.2, .3, .25, .78, 8, side)
	m.Frustum(-.2, -.2, .55, 1.25, .5, .38, 8, top)
	m.Prism(-.2, -.2, 1.8, .07, .5, 8, side)
	m.Frustum(-.2, -.2, 1.87, 1.05, .34, .25, 8, top.Scale(1.04))
	m.Box(-.23, .29, .55, -.17, .3, 1.7, pc, pc)
	m.Box(.29, -.23, .55, .3, -.17, 1.7, pc, pc)
	m.Prism(-.2, -.2, 2.92, .06, .36, 8, side)
	m.SetMat(MatGlass)
	m.Prism(-.2, -.2, 2.98, .3, .2, 8, hexc(0xfff2b0))
	m.SetMat(MatMetal)
	m.Cone(-.2, -.2, 3.28, .34, .27, 8, p.Acc.Mix(hexc(0xb5533a), .5))
	m.GlowDot(hexc(0xfff6c8), v3(-.2, -.2, 3.13), .2)

	m.SetMat(MatFlat)
	for _, d := range []V3{v3(1, .25, -.08), v3(.25, 1, -.08)} {
		a := v3(-.2, -.2, 3.13)
		b := a.Add(d.Mul(1.5))
		m.Glow(hexc(0xfff2b0).Scale(.75), a.Add(v3(0, 0, .04)), b.Add(v3(0, 0, .22)), b.Add(v3(0, 0, -.22)), a.Add(v3(0, 0, -.04)))
	}

	m.SetMat(MatPlank)
	wood := hexc(0x7a5a3a)
	m.Box(.3, .75, .06, 1.38, 1.0, .16, wood.Scale(.7), wood)
	m.Box(.75, .3, .06, 1.0, 1.38, .16, wood.Scale(.7), wood)
	for i := 0; i < 5; i++ {
		m.Cylinder(.4+float64(i)*.22, 1.02, .06, .2, .025, 5, wood.Scale(.6))
	}
	m.SetMat(MatCut)
	m.Box(.35, .35, .06, .72, .72, .5, top.Scale(.94), top)
	m.SetMat(MatTile)
	m.Hip(.35, .35, .72, .72, .5, .2, .04, .3, p.Sec.Mix(hexc(0x9a4d3a), .5))
	m.SetMat(MatPlank)
	m.ExtrudeZ(WorldFrame().At(1.18, .45, 0), [][2]float64{{-.1, -.26}, {.1, -.26}, {.13, .1}, {0, .32}, {-.13, .1}}, .08, .2, .01, wood.Scale(.8), wood)
	m.Rod(v3(1.18, .45, .2), v3(1.18, .45, .78), .014, .01, 4, wood)
	m.SetMat(MatCloth)
	m.Face(hexc(0xe9e2cf), v3(1.18, .45, .74), v3(1.18, .2, .3), v3(1.18, .45, .3))
	m.Flag(-1.2, 1.15, .06, .7, pc)
}

func r24cGateMesh(civ *CivData, pc RGB, harbour bool, variant int) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	p := r24cPal(civ)
	fantasy := variant&2 != 0
	if harbour {
		wood := hexc(0x7a5a3a)
		if !fantasy {
			wood = hexc(0x6c757c)
		}
		m.SetMat(MatPlank)
		m.Box(-.34, -.6, .0, .34, .6, .09, wood.Scale(.7), wood)
		for _, y := range []float64{-.55, 0, .55} {
			for _, x := range []float64{-.3, .3} {
				m.Cylinder(x, y, 0, .2, .035, 5, wood.Scale(.6))
			}
		}
		if fantasy {
			m.Rod(v3(.25, -.4, .09), v3(.25, -.4, .75), .02, .015, 4, wood)
			m.Rod(v3(.25, -.4, .72), v3(.02, -.4, .72), .012, .012, 4, wood)
			m.GlowDot(hexc(0xffc060), v3(.02, -.4, .62), .06)
			m.Flag(-.25, .45, .09, .6, pc)
		} else {
			m.SetMat(MatMetal)
			m.Box(.14, -.5, .09, .3, -.34, .55, p.Sec, p.Main)
			m.Rod(v3(.22, -.42, .55), v3(-.3, -.1, .8), .022, .014, 4, p.Acc)
			m.Rod(v3(-.3, -.1, .8), v3(-.3, -.1, .35), .006, .006, 3, p.Metal)
			m.Box(-.25, .2, .09, .1, .5, .25, pc, pc.Scale(1.1))
			m.GlowDot(p.Glow, v3(.22, -.42, .6), .04)
		}
	} else if fantasy {
		st := p.Main.Mix(hexc(0xb0a58c), .6)
		m.SetMat(MatCut)
		for _, x := range []float64{-.42, .42} {
			m.Prism(x, 0, 0, .62, .13, 6, st)
			m.Prism(x, 0, .62, .06, .16, 6, st.Scale(.85))
			m.SetMat(MatTile)
			m.Cone(x, 0, .68, .26, .16, 6, p.Sec.Mix(hexc(0x7a3f33), .4))
			m.SetMat(MatCut)
		}
		m.Box(-.42, -.07, .42, .42, .07, .58, st.Scale(.85), st)
		m.Box(-.1, .071, .44, .1, .08, .56, pc, pc)
	} else {
		m.SetMat(MatMetal)
		for _, x := range []float64{-.42, .42} {
			m.BevelBox(WorldFrame().At(x, 0, .3), .06, .07, .3, .015, p.Sec, p.Main)
		}
		m.BevelBox(WorldFrame().At(0, 0, .6), .5, .06, .05, .012, p.Main, p.Main.Scale(1.1))
		m.Box(-.3, .061, .56, .3, .068, .64, pc, pc)
		m.BevelBox(WorldFrame().At(.62, 0, .14), .1, .12, .14, .015, p.Sec, p.Main)
		for _, x := range []float64{-.25, 0, .25} {
			m.GlowDot(p.Glow, v3(x, .07, .52), .03)
		}
	}
	if variant&1 == 0 {
		m.Transform(func(q V3) V3 { return v3(-q.Y, q.X, q.Z) })
	}
	return m
}
