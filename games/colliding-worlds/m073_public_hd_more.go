package main

import "math"

// --- machines ---------------------------------------------------------------

type phMachine struct {
	body, armor, dark, trim, glow, metal RGB
	brass, steam, sf                     bool
}

func phMachPal(c *SFCtx, u publicUniform) phMachine {
	return phMachine{body: u.cloth, armor: u.shell, dark: u.dark, trim: u.trim, glow: c.Glow, metal: c.Metal.Mix(hexc(0x8c9096), .5)}
}

func phGlowLast(m *Mesh, n int) { publicHDGlow(m, n) }

// phTank: tracked hull, road wheels, turret, gun; L is hull half-length.
func phTank(m *Mesh, c *SFCtx, k phMachine, gun float64, twin bool, hover bool) {
	L, W := .5, .3
	m.dtBegin(1, DtArmor)
	wf := WorldFrame()
	if !hover {
		for _, s := range []float64{-1, 1} {
			y0 := s * (W - .02)
			path := [][2]float64{{-L - .02, .1}, {-L + .06, .02}, {L - .06, .02}, {L + .04, .12}, {L - .02, .2}, {-L + .02, .2}}
			yA, yB := y0-.06, y0+.06
			if s < 0 {
				yA, yB = y0-.06, y0+.06
			}
			m.TrackLoop(wf, path, yA, yB, .02, .035, float64(c.Frame)*.3, k.dark.Scale(.8))
			for i := 0; i < 6; i++ {
				x := -L + .08 + float64(i)*(2*L-.16)/5
				m.Wheel(wf, v3(x, y0, .075), .055, .05, 14, k.dark, k.metal)
			}
			m.Wheel(wf, v3(L-.02, y0, .13), .045, .05, 12, k.dark, k.metal)
			m.Wheel(wf, v3(-L+.01, y0, .12), .045, .05, 12, k.dark, k.metal)
			// side skirt
			m.BevelBox(Frame{v3(0, s*(W+.05), .2), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, L-.02, .01, .05, .008, k.armor, k.armor)
			for i := 0; i < 5; i++ {
				x := -L + .12 + float64(i)*.19
				m.Groove(v3(x, s*(W+.062), .16), v3(x, s*(W+.062), .245), v3(0, s, 0), .006, k.armor.Scale(.75))
			}
		}
	} else {
		for _, s := range []float64{-1, 1} {
			dtLoft(m, []V3{v3(-L, s*W, .14), v3(L, s*W, .14)}, V3{0, 0, 1}, []DtK{{T: 0, W: .05, F: .05, B: .05}, {T: .5, W: .08, F: .07, B: .06}, {T: 1, W: .05, F: .04, B: .05}}, 14, 8, k.armor)
			for i := 0; i < 3; i++ {
				p := v3(-L*.6+float64(i)*L*.6, s*W, .07)
				dtBlobAt(m, p, .04, .04, .012, 10, k.glow)
				phGlowLast(m, 60)
			}
		}
	}
	// hull: sloped glacis via extrusion
	hp := [][2]float64{{-L, .14}, {L - .1, .14}, {L + .04, .22}, {L - .12, .32}, {-L + .04, .33}, {-L - .02, .26}}
	m.Extrude(Frame{v3(0, 0, 0), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, hp, -W+.02, W-.02, .025, k.body, k.body.Scale(1.05))
	m.BevelBox(Frame{v3(-L+.1, 0, .345), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .1, W-.08, .02, .01, k.dark, k.body)
	for i := 0; i < 4; i++ {
		m.Groove(v3(-L+.03+float64(i)*.045, -W+.1, .357), v3(-L+.03+float64(i)*.045, W-.1, .357), v3(0, 0, 1), .01, k.dark.Scale(.6))
	}
	for _, s := range []float64{-1, 1} {
		m.BevelBox(Frame{v3(-.15, s*(W-.04), .36), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .1, .035, .03, .008, k.trim.Mix(k.body, .5), k.body)
		m.Glow(hexc(0xfff0b0), v3(L+.025, s*.2, .24), v3(L+.025, s*.24, .24), v3(L+.025, s*.24, .26), v3(L+.025, s*.2, .26))
	}
	// turret
	tc := v3(-.04, 0, .33)
	tp := [][2]float64{{-.22, 0}, {.12, 0}, {.22, .05}, {.18, .14}, {-.18, .15}, {-.25, .08}}
	m.Extrude(Frame{tc, V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, tp, -.18, .18, .03, k.armor, k.armor.Scale(1.06))
	m.Cylinder(tc.X-.08, .07, tc.Z+.15, .04, .045, 14, k.armor.Scale(.92))
	m.Lathe(tc.X-.08, .07, tc.Z+.19, .015, [][2]float64{{0, .045}, {1, .03}}, 14, k.dark, true)
	m.Rod(v3(tc.X-.12, -.09, tc.Z+.15), v3(tc.X-.2, -.12, tc.Z+.42), .005, .002, 5, k.dark)
	m.BevelBox(Frame{v3(tc.X-.27, 0, tc.Z+.08), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .05, .14, .05, .01, k.dark, k.body)
	gy := []float64{0}
	if twin {
		gy = []float64{-.06, .06}
	}
	for _, y := range gy {
		mz := tc.Z + .08
		m.BevelBox(Frame{v3(tc.X+.24, y, mz), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .04, .05, .045, .012, k.armor.Scale(.9), k.armor)
		end := v3(tc.X+.26+gun-.05*c.Atk, y, mz+.01)
		m.Tube(v3(tc.X+.26, y, mz), end, .022, 12, k.metal.Scale(.7))
		m.Tube(lerp3(v3(tc.X+.26, y, mz), end, .45), lerp3(v3(tc.X+.26, y, mz), end, .6), .03, 12, k.metal.Scale(.6))
		m.Tube(end, end.Add(v3(.06, 0, 0)), .032, 12, k.metal.Scale(.5))
		if k.sf {
			m.Glow(k.glow, end.Add(v3(.061, -.02, -.02)), end.Add(v3(.061, .02, -.02)), end.Add(v3(.061, .02, .02)), end.Add(v3(.061, -.02, .02)))
		}
	}
	if k.sf && hover {
		m.dtBegin(3, DtFacet)
		for i := 0; i < 5; i++ {
			a := float64(i)/5*math.Pi - math.Pi/2
			b := tc.Add(v3(-.12+.1*math.Sin(a), .14*math.Cos(a)*0+.0, .15))
			for _, s := range []float64{-1, 1} {
				q := b.Add(v3(0, s*(.06+.02*float64(i%2)), 0))
				m.Extrude(Frame{q, V3{1, 0, 0}, V3{0, s, 0}, V3{0, 0, 1}}, [][2]float64{{-.04, 0}, {.04, 0}, {.0, .12 + .03*float64(i%3)}}, -.006, .006, .003, hexc(0x9a6ad8), hexc(0xc8a8ff))
			}
		}
		for i := 0; i < 6; i++ {
			m.Groove(v3(-.45+.15*float64(i), -.26, .3), v3(-.45+.15*float64(i), .26, .3), v3(0, 0, 1), .008, k.dark)
		}
	}
	if k.sf {
		m.dtBegin(3, DtArmor)
		for _, s := range []float64{-1, 1} {
			m.Glow(k.glow, v3(tc.X-.15, s*.181, tc.Z+.06), v3(tc.X+.1, s*.181, tc.Z+.06), v3(tc.X+.1, s*.181, tc.Z+.075), v3(tc.X-.15, s*.181, tc.Z+.075))
		}
	}
	if k.steam {
		for _, s := range []float64{-1, 1} {
			p := v3(-L+.05, s*.18, .33)
			m.Lathe(p.X, p.Y, p.Z, .22, [][2]float64{{0, .035}, {.8, .03}, {.85, .045}, {1, .04}}, 14, hexc(0x3a3430), true)
			m.Torus(p.Add(v3(0, 0, .1)), v3(0, 0, 1), .034, .006, 14, 5, hexc(0xc89a40))
		}
		for i := 0; i < 10; i++ {
			a := float64(i) / 10 * 2 * math.Pi
			m.Stud(v3(tc.X+.2*math.Cos(a)*.9, .17*math.Sin(a), tc.Z+.15), v3(0, 0, 1), .008, .008, hexc(0xc89a40))
		}
	}
	phTankDetail(m, c, k, hover, L, W, tc)
}

// phHowitzer: wheeled self-propelled gun.
func phHowitzer(m *Mesh, c *SFCtx, k phMachine) {
	wf := WorldFrame()
	m.dtBegin(1, DtArmor)
	for _, s := range []float64{-1, 1} {
		for i := 0; i < 3; i++ {
			m.Wheel(wf, v3(-.32+float64(i)*.3, s*.27, .09), .09, .07, 16, hexc(0x24221e), k.metal)
		}
	}
	hp := [][2]float64{{-.5, .12}, {.38, .12}, {.5, .2}, {.44, .3}, {-.46, .3}, {-.52, .22}}
	m.Extrude(wf, hp, -.24, .24, .02, k.body, k.body)
	m.Extrude(Frame{v3(.3, 0, .3), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, [][2]float64{{-.12, 0}, {.1, 0}, {.08, .14}, {-.1, .14}}, -.22, .22, .02, k.armor, k.armor)
	for _, s := range []float64{-1, 1} {
		m.Glow(hexc(0x9ad0ff).Mix(k.glow, .3), v3(.39, s*.06, .41), v3(.39, s*.2, .41), v3(.385, s*.2, .37), v3(.385, s*.06, .37))
	}
	tc := v3(-.18, 0, .3)
	m.Extrude(Frame{tc, V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, [][2]float64{{-.24, 0}, {.16, 0}, {.2, .1}, {.12, .18}, {-.24, .18}}, -.2, .2, .02, k.armor, k.armor)
	el := .35 + .1*c.Atk
	base := tc.Add(v3(.2, 0, .1))
	end := base.Add(v3(math.Cos(el)*.75, 0, math.Sin(el)*.75))
	m.Tube(base, end, .03, 14, k.metal.Scale(.65))
	m.Tube(end.Sub(end.Sub(base).Norm().Mul(.08)), end, .042, 14, k.metal.Scale(.55))
	m.Tube(base, base.Add(end.Sub(base).Mul(.3)), .05, 14, k.armor.Scale(.85))
	for i := 0; i < 3; i++ {
		m.BevelBox(Frame{v3(-.3+float64(i)*.1, -.25, .26), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .04, .02, .03, .006, k.trim.Mix(k.body, .4), k.body)
	}
	phHowitzerDetail(m, c, k)
}

// phWalker: two-legged SF walker with smooth armoured limbs.
func phWalker(m *Mesh, c *SFCtx, k phMachine) {
	m.dtBegin(1, DtArmor)
	for _, s := range []float64{-1, 1} {
		sw := c.Walk * s
		hip := v3(-.02, .2*s, .72)
		knee := v3(.14+.08*sw, .24*s, .42)
		ank := v3(-.04+.12*sw, .24*s, .1)
		phSeg(m, hip, knee, .08, .095, .07, 1, k.armor)
		phBall(m, knee, .07, k.dark)
		phSeg(m, knee, ank, .07, .085, .055, 1, k.body)
		m.BevelBox(Frame{ank.Add(v3(.05, 0, -.06)), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .16, .07, .035, .015, k.dark, k.armor)
		for _, d := range []float64{-1, 1} {
			m.Rod(ank.Add(v3(.15, d*.05, -.07)), ank.Add(v3(.22, d*.08, -.09)), .02, .006, 6, k.dark)
		}
		m.Tube(hip.Add(v3(-.06, 0, -.05)), ank.Add(v3(-.06, 0, .08)), .012, 6, k.metal)
	}
	body := dtLoft(m, []V3{v3(-.3, 0, .82), v3(0, 0, .86), v3(.3, 0, .84)}, V3{0, 0, 1}, []DtK{
		{T: 0, W: .16, F: .12, B: .1, Sq: .4}, {T: .4, W: .26, F: .18, B: .14, Sq: .5}, {T: .85, W: .22, F: .14, B: .12, Sq: .5}, {T: 1, W: .12, F: .08, B: .08, Sq: .4}}, 16, 12, k.armor)
	m.dtBegin(2, DtArmor)
	dtShell(m, body, .2, .9, DtFront-1.2, DtFront+1.2, 4, 8, .005, .02, .35, k.body, k.trim)
	for _, s := range []float64{-1, 1} {
		pod := v3(.0, .34*s, .9)
		dtLoft(m, []V3{pod.Add(v3(-.2, 0, 0)), pod.Add(v3(.22, 0, 0))}, V3{0, 0, 1}, []DtK{{T: 0, W: .06, F: .06, B: .06, Sq: .5}, {T: .5, W: .08, F: .08, B: .07, Sq: .5}, {T: 1, W: .07, F: .07, B: .07, Sq: .5}}, 12, 6, k.dark)
		for i := 0; i < 2; i++ {
			for j := 0; j < 2; j++ {
				p := pod.Add(v3(.22, (-.03+.06*float64(i))*1, -.03+.06*float64(j)))
				m.Tube(p, p.Add(v3(.12-.04*c.Atk, 0, 0)), .012, 8, k.metal.Scale(.6))
			}
		}
	}
	m.Glow(k.glow, v3(.31, -.12, .87), v3(.31, .12, .87), v3(.3, .12, .9), v3(.3, -.12, .9))
	for _, s := range []float64{-1, 1} {
		sw := c.Walk * s
		knee := v3(.14+.08*sw, .24*s, .42)
		m.dtBegin(2, DtArmor)
		m.BevelBox(FrameAlong(knee.Add(v3(.04, 0, .02)), knee.Add(v3(.04, 0, .3)), V3{1, 0, 0}), .12, .07, .025, .012, k.armor, k.trim)
		for j := 0; j < 4; j++ {
			m.Groove(v3(-.2+.05*float64(j), .262*s, .8), v3(-.2+.05*float64(j), .262*s, .9), v3(0, s, 0), .012, k.dark)
		}
		m.Tube(v3(-.1, .2*s, .7), v3(.05, .24*s, .45), .015, 8, k.metal)
		m.Tube(v3(-.08, .2*s, .7), v3(.06, .24*s, .47), .009, 8, k.metal.Scale(1.2))
		for j := 0; j < 3; j++ {
			m.Stud(v3(.2-.12*float64(j), .19*s, .97), v3(0, s, 1), .012, .01, k.trim)
		}
	}
	m.Rod(v3(-.3, -.1, .98), v3(-.36, -.12, 1.25), .006, .002, 5, k.dark)
	dtBlobAt(m, v3(.2, 0, 1.0), .06, .08, .04, 12, k.dark)
	m.Glow(k.glow, v3(.255, -.04, 1.005), v3(.255, .04, 1.005), v3(.25, .04, 1.02), v3(.25, -.04, 1.02))
	m.BevelBox(Frame{v3(-.32, 0, .92), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .06, .12, .06, .015, k.dark, k.body)
	m.Rod(v3(-.33, .08, .98), v3(-.4, .1, 1.2), .006, .002, 5, k.dark)
	phWalkerDetail(m, c, k, body)
}

// phFighter: lofted fuselage with swept wings and engine glow.
func phFighter(m *Mesh, c *SFCtx, k phMachine, prop bool) {
	m.dtBegin(1, DtArmor)
	fus := dtLoft(m, []V3{v3(-.55, 0, .3), v3(0, 0, .32), v3(.55, 0, .3)}, V3{0, 0, 1}, []DtK{
		{T: 0, W: .05, F: .06, B: .05}, {T: .3, W: .09, F: .09, B: .08}, {T: .65, W: .08, F: .1, B: .07}, {T: 1, W: .02, F: .02, B: .02}}, 16, 16, k.body)
	cp := fus.P(.66, DtFront, 0)
	dtBlobAt(m, cp.Add(v3(0, 0, .01)), .12, .045, .04, 12, hexc(0x2a3a4a).Mix(k.glow, .2))
	sweep := .35
	if prop {
		sweep = .05
	}
	for _, s := range []float64{-1, 1} {
		root := v3(-.05, .06*s, .29)
		wp := [][2]float64{{-.2, 0}, {.18, 0}, {.18 - sweep*.6, .62}, {-.08 - sweep*.6, .62}}
		f := Frame{root, V3{1, 0, 0}, V3{0, 0, 1}, V3{0, s, 0}}
		m.Extrude(Frame{root, V3{1, 0, 0}, V3{0, 0, 1}, V3{0, s, 0}}, wp, -.012, .012, .006, k.armor, k.body)
		_ = f
		tip := root.Add(v3(-sweep*.6, .62*s, 0))
		m.BevelBox(Frame{tip.Add(v3(.0, 0, 0)), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .12, .012, .015, .005, k.trim, k.trim)
		tf := Frame{v3(-.42, .05*s, .33), V3{1, 0, 0}, V3{0, 0, 1}, V3{0, s, 0}}
		m.Extrude(tf, [][2]float64{{-.1, 0}, {.08, 0}, {-.04, .2}, {-.12, .2}}, -.008, .008, .004, k.armor, k.body)
		m.Extrude(Frame{v3(-.42, .05*s, .33), V3{1, 0, 0}, V3{0, s, 0}, V3{0, 0, 1}}, [][2]float64{{-.1, 0}, {.06, 0}, {-.05, .16}, {-.12, .16}}, -.006, .006, .003, k.armor, k.body)
		if prop {
			m.Tube(root.Add(v3(-.1, .3*s, -.03)), root.Add(v3(.15, .3*s, -.03)), .03, 10, k.body)
			continue
		}
		e := v3(-.56, .045*s, .3)
		m.Tube(e.Add(v3(.25, 0, 0)), e, .042, 14, k.dark)
		m.LatheAxis(e, v3(-1, 0, 0), .01, [][2]float64{{0, .036}, {1, .036}}, 14, k.glow, true)
		phGlowLast(m, 20)
	}
	if prop {
		nose := v3(.56, 0, .3)
		m.Cone(nose.X, nose.Y, nose.Z, 0, 0, 3, k.trim)
		m.LatheAxis(nose, v3(1, 0, 0), .06, [][2]float64{{0, .04}, {1, 0}}, 12, k.trim, false)
		for i := 0; i < 9; i++ {
			t := float64(i) / 9 * 2 * math.Pi
			cy := nose.Add(v3(-.03, .07*math.Cos(t), .07*math.Sin(t)))
			m.LatheAxis(cy, v3(0, math.Cos(t), math.Sin(t)), .05, [][2]float64{{0, .022}, {.2, .026}, {.4, .022}, {.6, .026}, {.8, .022}, {1, .016}}, 10, hexc(0x5a5550), true)
		}
		m.LatheAxis(nose.Add(v3(-.08, 0, 0)), v3(1, 0, 0), .06, [][2]float64{{0, .11}, {1, .1}}, 18, k.trim, false)
		for _, s := range []float64{-1, 1} {
			for j := 0; j < 2; j++ {
				w := v3(-.05+.12*float64(j), .32*s, .28)
				m.Rod(w, w.Add(v3(0, 0, .2)).Add(v3(0, -.05*s, 0)), .007, .007, 6, k.dark)
			}
			m.Tube(v3(.1, .2*s, .3), v3(.34, .2*s, .3), .008, 8, hexc(0x2a2624))
			for j := 0; j < 3; j++ {
				m.Tube(v3(.3-.05*float64(j), .085*s, .36), v3(.24-.05*float64(j), .1*s, .4), .01, 8, hexc(0x3a3430))
			}
		}
		top := v3(-.05, 0, .52)
		m.Extrude(Frame{top, V3{1, 0, 0}, V3{0, 0, 1}, V3{0, 1, 0}}, [][2]float64{{-.2, 0}, {.18, 0}, {.16, .62}, {-.1, .62}}, -.012, .012, .006, k.armor, k.body)
		m.Extrude(Frame{top, V3{1, 0, 0}, V3{0, 0, -1}, V3{0, -1, 0}}, [][2]float64{{-.2, 0}, {.18, 0}, {.16, .62}, {-.1, .62}}, -.012, .012, .006, k.armor, k.body)
		a := float64(c.Frame) * .9
		for i := 0; i < 3; i++ {
			t := a + float64(i)*2*math.Pi/3
			d := v3(0, math.Cos(t), math.Sin(t))
			m.Face(hexc(0x3a3226), nose.Add(d.Mul(.02)), nose.Add(d.Mul(.26)).Add(v3(.0, 0, 0)), nose.Add(d.Mul(.26)).Add(v3(.01, 0, 0)).Add(d.Cross(v3(1, 0, 0)).Mul(.03)), nose.Add(d.Mul(.02)).Add(d.Cross(v3(1, 0, 0)).Mul(.02)))
		}
		for i := 0; i < 8; i++ {
			m.Stud(fus.P(.15+.09*float64(i), DtFront+.6, 0), fus.N(.5, DtFront+.6), .006, .005, hexc(0xc89a40))
		}
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(.1, .08*s, .26), v3(.14, .12*s, .08), .01, .008, 6, k.dark)
			m.Wheel(WorldFrame(), v3(.14, .12*s, .06), .035, .02, 12, hexc(0x24221e), k.metal)
		}
	}
	phFighterDetail(m, c, k, fus, prop)
}

// --- organic: flesh creature and serpents ----------------------------------

func phCrawler(m *Mesh, c *SFCtx, flesh, chitin, glow RGB, legs int, big float64) {
	m.dtBegin(1, DtOrganic)
	G := .26 * big
	body := dtLoft(m, []V3{v3(-.6, 0, .4), v3(-.1, 0, .5), v3(.35, 0, .52)}, V3{0, 0, 1}, []DtK{
		{T: 0, W: G * .6, F: G * .6, B: G * .5}, {T: .4, W: G, F: G * .9, B: G * .8}, {T: .8, W: G * .85, F: G * .75, B: G * .7}, {T: 1, W: G * .55, F: G * .5, B: G * .5}}, 18, 16, flesh)
	m.dtBegin(2, DtArmor)
	for k := 0; k < 6; k++ {
		t := .08 + .15*float64(k)
		dtShell(m, body, t, t+.13, DtFront-1.3, DtFront+1.3, 2, 8, 0, .02, .3, chitin, chitin.Scale(.7))
		p := body.P(t+.06, DtFront, .03)
		m.LatheAxis(p, v3(-.4, 0, 1), .14*big, [][2]float64{{0, .03 * big}, {1, 0}}, 6, chitin.Scale(1.1), false)
	}
	m.dtBegin(1, DtOrganic)
	hd := v3(.42, 0, .52)
	dtLoft(m, []V3{hd.Add(v3(-.05, 0, 0)), hd.Add(v3(.2*big, 0, -.04))}, V3{0, 0, 1}, []DtK{{T: 0, W: G * .6, F: G * .5, B: G * .5}, {T: 1, W: G * .3, F: G * .25, B: G * .3}}, 14, 7, chitin)
	for _, s := range []float64{-1, 1} {
		m.Rod(hd.Add(v3(.15*big, .07*s, -.04)), hd.Add(v3(.32*big, .03*s, -.1+.05*c.Atk)), .02*big, .002, 6, chitin.Scale(.8))
		dtBlobAt(m, hd.Add(v3(.1*big, .08*s, .04)), .02*big, .015*big, .015*big, 6, glow)
		phGlowLast(m, 40)
		for i := 0; i < legs; i++ {
			x := .25 - .6*float64(i)/float64(max(1, legs-1))
			ph := c.Walk * s
			if i%2 == 1 {
				ph = -ph
			}
			a := v3(x, s*G*.7, .45)
			kn := v3(x+.05+.06*ph, s*(G+.25*big), .55)
			ft := v3(x+.1+.1*ph, s*(G+.35*big), 0)
			phSeg(m, a, kn, .045*big, .05*big, .03*big, 1, chitin)
			phBall(m, kn, .032*big, flesh)
			dtRodK(m, []V3{kn, lerp3(kn, ft, .5).Add(v3(0, s*.03, .03)), ft}, [][2]float64{{0, .03 * big}, {1, .004}}, 8, 6, chitin.Scale(.85))
		}
	}
	m.Glow(glow, body.P(.5, DtLeft, .005), body.P(.7, DtLeft, .005), body.P(.7, DtLeft+.15, .005), body.P(.5, DtLeft+.15, .005))
	m.Glow(glow, body.P(.5, DtRight-.15, .005), body.P(.7, DtRight-.15, .005), body.P(.7, DtRight, .005), body.P(.5, DtRight, .005))
}

// phBird: large bird mount (eagle, flamebird) returning the saddle point.
func phBird(m *Mesh, c *SFCtx, feather, belly, beak RGB, fire bool) V3 {
	m.dtBegin(1, DtOrganic)
	body := dtLoft(m, []V3{v3(-.5, 0, .55), v3(0, 0, .62), v3(.32, 0, .72), v3(.42, 0, .86)}, V3{0, 0, 1}, []DtK{
		{T: 0, W: .06, F: .05, B: .06}, {T: .35, W: .2, F: .17, B: .2}, {T: .7, W: .15, F: .13, B: .16}, {T: 1, W: .09, F: .09, B: .09}}, 16, 16, feather)
	m.dtBegin(2, DtOrganic)
	dtShell(m, body, .3, .8, DtBack-1.2, DtBack+1.2, 3, 8, 0, .01, 0, belly, belly)
	m.dtBegin(1, DtOrganic)
	hd := v3(.48, 0, .9)
	dtBlobAt(m, hd, .09, .075, .08, 14, feather.Mix(belly, .3))
	bk := hd.Add(v3(.07, 0, -.005))
	dtRodK(m, []V3{bk, bk.Add(v3(.06, 0, 0)), bk.Add(v3(.09, 0, -.05))}, [][2]float64{{0, .03}, {.6, .018}, {1, .002}}, 10, 7, beak)
	for _, s := range []float64{-1, 1} {
		dtBlobAt(m, hd.Add(v3(.05, .055*s, .02)), .012, .008, .012, 6, hexc(0xf0b020))
		phWing(m, v3(.15, .14*s, .72), s, 1.0, false, feather, feather.Scale(.9), c.Walk)
		kn := v3(-.02, .1*s, .42)
		phSeg(m, v3(-.02, .1*s, .55), kn, .05, .05, .03, 1, belly)
		ft := v3(.02, .1*s, .3)
		m.Rod(kn, ft, .018, .014, 8, beak.Scale(.8))
		for k := -1; k <= 1; k++ {
			m.Rod(ft, ft.Add(v3(.06, float64(k)*.03, -.02)), .01, .002, 5, hexc(0x201810))
		}
	}
	tb := v3(-.48, 0, .56)
	for k := 0; k < 9; k++ {
		a := (float64(k)/8 - .5) * 1.4
		col := feather.Scale(.85 + .15*float64(k%2))
		if fire {
			col = []RGB{hexc(0xff8020), hexc(0xffd040), hexc(0xff4020)}[k%3]
		}
		m.Face(col, tb, tb.Add(v3(-.4, math.Sin(a)*.25, -.04)), tb.Add(v3(-.38, math.Sin(a)*.25+.04, -.03)))
		m.Face(col.Scale(.8), tb, tb.Add(v3(-.38, math.Sin(a)*.25+.04, -.03)), tb.Add(v3(-.4, math.Sin(a)*.25, -.04)))
		if fire {
			phGlowLast(m, 2)
		}
	}
	if fire {
		for _, pt := range m.cur.F {
			_ = pt
		}
		p := m.cur
		for i := range p.F {
			if p.F[i].C == feather {
				p.F[i].C = feather.Mix(hexc(0xff7020), .35)
			}
		}
		for k := 0; k < 6; k++ {
			pt := hd.Add(v3(-.05-.03*float64(k), 0, .06+.02*float64(k%2)))
			m.Face(hexc(0xffc040), pt, pt.Add(v3(-.08, 0, .1)), pt.Add(v3(-.02, 0, .02)))
			phGlowLast(m, 1)
		}
	}
	return v3(.05, 0, .82)
}

// phFortress: hovering radial citadel for the mobile fortress summon.
func phFortress(m *Mesh, c *SFCtx, k phMachine) {
	m.dtBegin(1, DtArmor)
	m.Lathe(0, 0, .25, .28, [][2]float64{{0, .3}, {.3, .95}, {.7, 1.0}, {1, .92}}, 32, k.body, true)
	m.Lathe(0, 0, .02, .24, [][2]float64{{0, .1}, {1, .6}}, 24, k.dark, false)
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		p := v3(.95*math.Cos(a), .95*math.Sin(a), .53)
		m.Lathe(p.X, p.Y, p.Z, .16, [][2]float64{{0, .075}, {.8, .07}, {.85, .085}, {1, .085}}, 14, k.armor, true)
		m.Cone(p.X, p.Y, p.Z+.16, .12, .06, 12, k.trim)
		q := v3(.55*math.Cos(a), .55*math.Sin(a), .16)
		m.Lathe(q.X, q.Y, q.Z-.12, .12, [][2]float64{{0, .04}, {1, .08}}, 12, k.dark, false)
		m.LatheAxis(v3(q.X, q.Y, .04), v3(0, 0, -1), .06, [][2]float64{{0, .045}, {1, 0}}, 12, k.glow, false)
		phGlowLast(m, 12)
		// crenels on wall top
		for j := 0; j < 3; j++ {
			b := a + (float64(j)+.5)/3*2*math.Pi/8
			m.BevelBox(Frame{v3(.95*math.Cos(b), .95*math.Sin(b), .555), V3{math.Cos(b), math.Sin(b), 0}, V3{-math.Sin(b), math.Cos(b), 0}, V3{0, 0, 1}}, .03, .04, .025, .006, k.armor, k.armor)
		}
	}
	for i := 0; i < 4; i++ {
		a := float64(i)/4*2*math.Pi + math.Pi/4
		d := v3(math.Cos(a), math.Sin(a), 0)
		f := Frame{d.Mul(1.15).Add(v3(0, 0, .42)), d, v3(-d.Y, d.X, 0), V3{0, 0, 1}}
		m.BevelBox(Frame{d.Mul(1.0).Add(v3(0, 0, .42)), d, v3(-d.Y, d.X, 0), V3{0, 0, 1}}, .35, .09, .05, .02, k.armor, k.body)
		m.Lathe(f.O.X+d.X*.15, f.O.Y+d.Y*.15, .47, .08, [][2]float64{{0, .12}, {1, .1}}, 16, k.dark, true)
		for _, s := range []float64{-1, 1} {
			b := f.O.Add(d.Mul(.15)).Add(f.Y.Mul(.05 * s)).Add(v3(0, 0, .52))
			m.Tube(b, b.Add(d.Mul(.35-.05*c.Atk)), .018, 10, k.metal.Scale(.6))
		}
		m.Glow(k.glow, f.P(.2, -.07, .05), f.P(.2, .07, .05), f.P(.2, .07, .07), f.P(.2, -.07, .07))
	}
	// central keep: stepped tiers and spire
	for t, r := range []float64{.55, .42, .3} {
		z := .53 + .14*float64(t)
		m.Lathe(0, 0, z, .14, [][2]float64{{0, r}, {.85, r * .96}, {1, r * .9}}, 24, k.body.Mix(k.armor, float64(t)*.3), true)
		for i := 0; i < 12; i++ {
			a := float64(i) / 12 * 2 * math.Pi
			p := v3(r*.97*math.Cos(a), r*.97*math.Sin(a), z+.05)
			m.Glow(k.glow, p, p.Add(v3(0, 0, .04)), p.Add(v3(-math.Sin(a)*.03, math.Cos(a)*.03, .04)), p.Add(v3(-math.Sin(a)*.03, math.Cos(a)*.03, 0)))
		}
	}
	m.Lathe(0, 0, .95, .7, [][2]float64{{0, .14}, {.3, .09}, {.6, .05}, {1, 0}}, 16, k.trim, false)
	for _, s := range []float64{-1, 1} {
		m.Lathe(.16*s, .1, .95, .35, [][2]float64{{0, .05}, {1, 0}}, 10, k.armor, false)
		m.Lathe(-.1, .16*s, .95, .3, [][2]float64{{0, .045}, {1, 0}}, 10, k.armor, false)
	}
	phFortressDetail(m, c, k)
}

// phFortressDetail: wall panels and windows, thruster ring, secondary guns,
// sensor masts, buttresses and keep ornaments for the mobile citadel.
func phFortressDetail(m *Mesh, c *SFCtx, k phMachine) {
	m.dtBegin(2, DtArmor)
	win := hexc(0xfff0b0).Mix(k.glow, .4)
	for i := 0; i < 32; i++ {
		a := float64(i) / 32 * 2 * math.Pi
		ca, sa := math.Cos(a), math.Sin(a)
		// vertical wall ribs
		m.BevelBox(Frame{v3(1.005*ca, 1.005*sa, .4), V3{ca, sa, 0}, V3{-sa, ca, 0}, V3{0, 0, 1}}, .012, .012, .1, .004, k.armor, k.armor)
		// two rows of windows
		for j := 0; j < 2; j++ {
			b := a + math.Pi/32
			z := .34 + .1*float64(j)
			p := v3(1.0*math.Cos(b), 1.0*math.Sin(b), z)
			t := v3(-math.Sin(b), math.Cos(b), 0).Mul(.025)
			o := v3(math.Cos(b), math.Sin(b), 0).Mul(.004)
			m.Glow(win, p.Add(o).Sub(t), p.Add(o).Add(t), p.Add(o).Add(t).Add(v3(0, 0, .035)), p.Add(o).Sub(t).Add(v3(0, 0, .035)))
		}
		// underside thruster ring
		if i%2 == 0 {
			q := v3(.82*ca, .82*sa, .27)
			m.LatheAxis(q, v3(0, 0, -1), .06, [][2]float64{{0, .045}, {.6, .055}, {1, .05}}, 10, k.dark, false)
			m.LatheAxis(q.Add(v3(0, 0, -.055)), v3(0, 0, 1), .005, [][2]float64{{0, .045}, {1, .045}}, 10, k.glow, true)
			phGlowLast(m, 10)
		}
	}
	// skirts between the wall and keep
	m.Torus(v3(0, 0, .53), v3(0, 0, 1), .96, .02, 40, 5, k.trim)
	m.Torus(v3(0, 0, .28), v3(0, 0, 1), .92, .025, 40, 5, k.dark)
	// secondary turrets on the wall walk
	for i := 0; i < 8; i++ {
		a := (float64(i) + .5) / 8 * 2 * math.Pi
		d := v3(math.Cos(a), math.Sin(a), 0)
		p := d.Mul(.78).Add(v3(0, 0, .53))
		m.Lathe(p.X, p.Y, p.Z, .05, [][2]float64{{0, .06}, {1, .05}}, 12, k.armor, true)
		for _, sd := range []float64{-1, 1} {
			b := p.Add(v3(-d.Y*.02*sd, d.X*.02*sd, .035))
			m.Tube(b, b.Add(d.Mul(.14)).Add(v3(0, 0, .03+.02*c.Atk)), .007, 6, k.metal.Scale(.6))
		}
		// buttress
		m.Extrude(Frame{d.Mul(1.0), d, v3(-d.Y, d.X, 0), V3{0, 0, 1}}, [][2]float64{{0, .25}, {.12, .25}, {0, .52}}, -.025, .025, .008, k.armor.Scale(.9), k.armor)
		// sensor mast on each tower
		b := a - math.Pi/8
		tp := v3(.95*math.Cos(b), .95*math.Sin(b), .81)
		m.Rod(tp, tp.Add(v3(0, 0, .12)), .006, .004, 5, k.metal)
		m.Torus(tp.Add(v3(0, 0, .1)), v3(0, 0, 1), .025, .004, 10, 3, k.metal)
		dtBlobAt(m, tp.Add(v3(0, 0, .125)), .008, .008, .008, 6, hexc(0xff4040))
		phGlowLast(m, 40)
		// tower window band
		tw := v3(.95*math.Cos(b), .95*math.Sin(b), .6)
		for j := 0; j < 6; j++ {
			e := float64(j) / 6 * 2 * math.Pi
			o := v3(.076*math.Cos(e), .076*math.Sin(e), 0)
			tt := v3(-math.Sin(e), math.Cos(e), 0).Mul(.012)
			m.Glow(win, tw.Add(o).Sub(tt), tw.Add(o).Add(tt), tw.Add(o).Add(tt).Add(v3(0, 0, .03)), tw.Add(o).Sub(tt).Add(v3(0, 0, .03)))
		}
	}
	// keep: ribs, balconies and a glowing ring
	for t, r := range []float64{.55, .42, .3} {
		z := .53 + .14*float64(t)
		m.Torus(v3(0, 0, z+.14), v3(0, 0, 1), r*.92, .012, 28, 4, k.trim)
		for i := 0; i < 12; i++ {
			a := (float64(i) + .5) / 12 * 2 * math.Pi
			m.BevelBox(Frame{v3(r*.98*math.Cos(a), r*.98*math.Sin(a), z+.07), V3{math.Cos(a), math.Sin(a), 0}, V3{-math.Sin(a), math.Cos(a), 0}, V3{0, 0, 1}}, .01, .01, .07, .003, k.armor, k.armor)
		}
	}
	m.Torus(v3(0, 0, 1.3), v3(0, 0, 1), .16, .008, 24, 4, k.glow)
	phGlowLast(m, 96)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		m.Rod(v3(.05*math.Cos(a), .05*math.Sin(a), 1.1), v3(.16*math.Cos(a), .16*math.Sin(a), 1.3), .004, .004, 4, k.trim)
	}
}

// phCannonCart: wooden carriage with a banded bronze barrel.
func phCannonCart(m *Mesh, c *SFCtx, wood, bronze, iron RGB) {
	wf := WorldFrame()
	m.dtBegin(1, DtArmor)
	for _, s := range []float64{-1, 1} {
		m.Extrude(Frame{v3(0, s*.12, 0), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, [][2]float64{{-.55, .04}, {.2, .2}, {.3, .32}, {.1, .34}, {-.55, .1}}, -.025, .025, .008, wood, wood.Scale(1.08))
		m.Wheel(wf, v3(.08, s*.22, .2), .2, .05, 18, wood.Scale(.8), iron)
		for k := 0; k < 8; k++ {
			a := float64(k) / 8 * 2 * math.Pi
			m.Rod(v3(.08, s*.22, .2), v3(.08+.17*math.Cos(a), s*.225, .2+.17*math.Sin(a)), .008, .008, 5, wood.Scale(.7))
		}
	}
	m.BevelBox(Frame{v3(-.1, 0, .14), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .2, .11, .02, .006, wood.Scale(.9), wood)
	el := .12 + .12*c.Atk
	base := v3(-.25, 0, .32)
	d := v3(math.Cos(el), 0, math.Sin(el))
	var prof [][2]float64
	for _, q := range [][2]float64{{0, .07}, {.04, .085}, {.08, .085}, {.1, .07}, {.45, .062}, {.47, .074}, {.5, .074}, {.52, .06}, {.86, .052}, {.9, .066}, {.97, .07}, {1, .056}} {
		prof = append(prof, q)
	}
	m.LatheAxis(base, d, .85, prof, 18, bronze, true)
	m.LatheAxis(base.Sub(d.Mul(.06)), d, .06, [][2]float64{{0, 0}, {.4, .04}, {1, .06}}, 12, bronze.Scale(.85), false)
	m.LatheAxis(base.Add(d.Mul(.8499)), d, .002, [][2]float64{{0, .035}, {1, .035}}, 14, hexc(0x141210), true)
	m.Tube(v3(-.03, -.1, .33), v3(-.03, .1, .33), .02, 10, iron)
	phCannonCartDetail(m, c, wood, bronze, iron)
}

// phSpire: slender tower with a tall conical roof and finial.
func phSpire(m *Mesh, x, y, z0, h, r float64, wall, roof, trim RGB, win RGB) {
	m.dtBegin(1, DtArmor)
	m.Lathe(x, y, z0, h, [][2]float64{{0, r * 1.1}, {.06, r}, {.94, r * .92}, {1, r * 1.08}}, 16, wall, true)
	for k := 0; k < 3; k++ {
		m.Torus(v3(x, y, z0+h*(.3+.3*float64(k))), v3(0, 0, 1), r*.95, r*.06, 16, 4, trim)
	}
	for k := 0; k < 6; k++ {
		a := float64(k) / 6 * 2 * math.Pi
		for j := 0; j < 2; j++ {
			zc := z0 + h*(.45+.3*float64(j))
			p := v3(x+r*.93*math.Cos(a), y+r*.93*math.Sin(a), zc)
			t := v3(-math.Sin(a), math.Cos(a), 0).Mul(r * .22)
			m.Face(win, p.Sub(t), p.Add(t), p.Add(t).Add(v3(0, 0, h*.08)), p.Add(v3(0, 0, h*.11)), p.Sub(t).Add(v3(0, 0, h*.08)))
		}
	}
	m.Lathe(x, y, z0+h, h*.9, [][2]float64{{0, r * 1.25}, {.08, r * 1.05}, {.5, r * .5}, {1, 0}}, 16, roof, false)
	m.Rod(v3(x, y, z0+h*1.8), v3(x, y, z0+h*2.05), r*.08, r*.02, 6, trim)
	dtBlobAt(m, v3(x, y, z0+h*1.86), r*.14, r*.14, r*.14, 8, trim)
}

// publicMirCenter: Mir dragon-court palace on a rock terrace with slender
// violet-roofed spires, gold bands and bridges.
func publicMirCenter(m *Mesh, c *SFBCtx) {
	rock, wall, roof, gold, win := hexc(0x8a8478), hexc(0xe6e0d4), hexc(0x6a3aa8), hexc(0xd8b048), hexc(0x3aa0b0)
	m.dtBegin(1, DtFacet)
	m.Lathe(0, 0, 0, .1, [][2]float64{{0, .5}, {.5, .48}, {1, .44}}, 20, rock, true)
	m.dtBegin(1, DtArmor)
	m.Lathe(0, 0, .1, .06, [][2]float64{{0, .42}, {1, .4}}, 24, wall, true)
	for k := 0; k < 24; k++ {
		a := float64(k) / 24 * 2 * math.Pi
		m.BevelBox(Frame{v3(.41*math.Cos(a), .41*math.Sin(a), .175), V3{math.Cos(a), math.Sin(a), 0}, V3{-math.Sin(a), math.Cos(a), 0}, V3{0, 0, 1}}, .012, .022, .015, .004, gold, gold)
	}
	phSpire(m, 0, 0, .16, .5, .1, wall, roof, gold, win)
	for i := 0; i < 6; i++ {
		a := float64(i)/6*2*math.Pi + .3
		x, y := .3*math.Cos(a), .3*math.Sin(a)
		h := .22 + .08*float64(i%3)
		phSpire(m, x, y, .16, h, .05, wall, roof, gold, win)
		// arched bridge to the keep
		m.dtBegin(2, DtArmor)
		mid := v3(x*.55, y*.55, .16+h*.75)
		dtRodK(m, []V3{v3(x*.85, y*.85, .16+h*.7), mid.Add(v3(0, 0, .03)), v3(x*.3, y*.3, .16+h*.8)}, [][2]float64{{0, .012}, {1, .012}}, 8, 8, wall.Scale(.92))
	}
	m.dtBegin(1, DtArmor)
	for k := 0; k < 4; k++ {
		a := float64(k) / 4 * 2 * math.Pi
		p := v3(.36*math.Cos(a), .36*math.Sin(a), .16)
		m.Lathe(p.X, p.Y, p.Z, .05, [][2]float64{{0, .045}, {1, .04}}, 12, wall, true)
		m.Dome(p.X, p.Y, p.Z+.05, .045, .05, 12, roof)
	}
	m.Flag(0, -.12, .16, .3, c.PC)
}

// phTruck: wheeled utility vehicle (scout car, trader, harvester, AA carrier).
func phTruck(m *Mesh, c *SFCtx, k phMachine, kind int) {
	wf := WorldFrame()
	m.dtBegin(1, DtArmor)
	n := 2
	if kind >= 2 {
		n = 3
	}
	for _, s := range []float64{-1, 1} {
		for i := 0; i < n; i++ {
			x := -.32 + .64*float64(i)/float64(n-1)
			m.Wheel(wf, v3(x, s*.25, .1), .1, .08, 16, hexc(0x24221e), k.metal)
		}
		m.BevelBox(Frame{v3(0, s*.25, .2), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .46, .05, .02, .01, k.armor, k.armor)
	}
	m.Extrude(wf, [][2]float64{{-.5, .12}, {.48, .12}, {.52, .2}, {.46, .26}, {-.5, .26}}, -.22, .22, .02, k.body, k.body)
	m.Extrude(Frame{v3(.22, 0, .26), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, [][2]float64{{-.12, 0}, {.16, 0}, {.1, .16}, {-.12, .17}}, -.2, .2, .025, k.armor, k.armor)
	for _, s := range []float64{-1, 1} {
		m.Glow(hexc(0x9ad0ff).Mix(k.glow, .3), v3(.34, s*.05, .4), v3(.34, s*.18, .4), v3(.375, s*.18, .3), v3(.375, s*.05, .3))
		m.Glow(hexc(0xfff0b0), v3(.525, s*.12, .2), v3(.525, s*.18, .2), v3(.525, s*.18, .23), v3(.525, s*.12, .23))
	}
	switch kind {
	case 1: // cargo
		m.BevelBox(Frame{v3(-.22, 0, .42), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .25, .2, .16, .02, k.trim.Mix(k.body, .5), k.body)
		for i := 0; i < 5; i++ {
			m.Groove(v3(-.44+.11*float64(i), -.201, .28), v3(-.44+.11*float64(i), -.201, .56), v3(0, -1, 0), .012, k.dark)
		}
	case 2: // harvester drum
		m.BevelBox(Frame{v3(-.22, 0, .4), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .26, .19, .14, .04, k.armor, k.body)
		m.LatheAxis(v3(.55, -.25, .16), v3(0, 1, 0), .5, [][2]float64{{0, .1}, {.1, .12}, {.9, .12}, {1, .1}}, 16, k.dark, true)
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			m.Extrude(Frame{v3(.55+.12*math.Cos(a), 0, .16+.12*math.Sin(a)), V3{math.Cos(a), 0, math.Sin(a)}, V3{0, 1, 0}, V3{-math.Sin(a), 0, math.Cos(a)}}, [][2]float64{{0, -.01}, {.05, -.01}, {.05, .01}, {0, .01}}, -.24, .24, .004, k.metal, k.metal)
		}
	case 3: // AA turret
		m.Lathe(-.18, 0, .26, .06, [][2]float64{{0, .15}, {1, .13}}, 18, k.armor, true)
		el := .7 + .1*c.Atk
		for _, s := range []float64{-1, 1} {
			b := v3(-.18, s*.08, .4)
			m.Tube(b, b.Add(v3(math.Cos(el)*.45, 0, math.Sin(el)*.45)), .016, 10, k.metal.Scale(.6))
		}
		m.BevelBox(Frame{v3(-.18, 0, .38), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .09, .12, .06, .02, k.body, k.armor)
	default: // scout car with gun
		m.Lathe(-.15, 0, .26, .05, [][2]float64{{0, .1}, {1, .09}}, 16, k.armor, true)
		m.Tube(v3(-.1, 0, .34), v3(.3-.04*c.Atk, 0, .36), .012, 10, k.metal.Scale(.6))
		m.Rod(v3(-.4, .15, .26), v3(-.45, .17, .6), .005, .002, 5, k.dark)
	}
	phTruckDetail(m, c, k, kind)
}

// phGunship: lofted aircraft hull for bombers, gunships, transports and capitals.
func phGunship(m *Mesh, c *SFCtx, k phMachine, wide float64, guns int) {
	m.dtBegin(1, DtArmor)
	hull := dtLoft(m, []V3{v3(-.7, 0, .4), v3(-.1, 0, .44), v3(.7, 0, .4)}, V3{0, 0, 1}, []DtK{
		{T: 0, W: .1 * wide, F: .08, B: .08, Sq: .4}, {T: .3, W: .2 * wide, F: .14, B: .12, Sq: .5}, {T: .75, W: .16 * wide, F: .12, B: .1, Sq: .5}, {T: 1, W: .04, F: .03, B: .03}}, 18, 16, k.body)
	m.dtBegin(2, DtArmor)
	dtShell(m, hull, .15, .85, DtFront-1.1, DtFront+1.1, 6, 8, 0, .015, .35, k.armor, k.trim)
	for i := 0; i < 7; i++ {
		m.Groove(hull.P(.2+.1*float64(i), DtLeft+.3, .003), hull.P(.2+.1*float64(i), DtRight-.3, .003), hull.N(.4, DtBack), .01, k.dark)
	}
	dtBlobAt(m, hull.P(.82, DtFront, 0).Add(v3(0, 0, .01)), .1, .06*wide, .04, 12, hexc(0x2a3a4a).Mix(k.glow, .25))
	for _, s := range []float64{-1, 1} {
		root := v3(-.1, .15*wide*s, .4)
		m.Extrude(Frame{root, V3{1, 0, 0}, V3{0, 0, 1}, V3{0, s, 0}}, [][2]float64{{-.25, 0}, {.2, 0}, {.0, .45 * wide}, {-.3, .45 * wide}}, -.015, .015, .007, k.armor, k.body)
		for j := 0; j < 2; j++ {
			e := v3(-.55+.25*float64(j), (.2+.18*float64(j))*wide*s, .38)
			m.Tube(e.Add(v3(.28, 0, 0)), e, .055, 14, k.dark)
			m.Torus(e.Add(v3(.25, 0, 0)), v3(1, 0, 0), .055, .008, 14, 4, k.trim)
			m.LatheAxis(e, v3(-1, 0, 0), .01, [][2]float64{{0, .045}, {1, .045}}, 14, k.glow, true)
			phGlowLast(m, 20)
		}
		m.Extrude(Frame{v3(-.6, .08*s, .48), V3{1, 0, 0}, V3{0, s, 0}, V3{0, 0, 1}}, [][2]float64{{-.12, 0}, {.1, 0}, {-.04, .22}, {-.14, .22}}, -.008, .008, .004, k.armor, k.body)
	}
	for i := 0; i < guns; i++ {
		t := .3 + .4*float64(i)/math.Max(1, float64(guns-1))
		p := hull.P(t, DtFront, 0)
		m.Lathe(p.X, p.Y, p.Z, .04, [][2]float64{{0, .06}, {1, .05}}, 14, k.armor, true)
		for _, s := range []float64{-1, 1} {
			m.Tube(p.Add(v3(0, .02*s, .03)), p.Add(v3(.16-.03*c.Atk, .02*s, .04)), .008, 8, k.metal.Scale(.6))
		}
	}
	m.Rod(hull.P(.5, DtFront, 0), hull.P(.5, DtFront, 0).Add(v3(-.05, 0, .2)), .006, .002, 5, k.dark)
	phGunshipDetail(m, c, k, wide, guns)
}

// phWarship: steel hull with superstructure, turrets and mast.
func phWarship(m *Mesh, c *SFCtx, k phMachine, turrets int, sf bool) {
	m.dtBegin(1, DtArmor)
	hull := dtLoft(m, []V3{v3(-.8, 0, .14), v3(0, 0, .14), v3(.85, 0, .18)}, V3{0, 0, 1}, []DtK{
		{T: 0, W: .14, F: .1, B: .1, Sq: .7}, {T: .45, W: .2, F: .1, B: .12, Sq: .6}, {T: .85, W: .14, F: .11, B: .12, Sq: .4}, {T: 1, W: .01, F: .12, B: .02}}, 18, 18, k.body)
	m.dtBegin(2, DtArmor)
	dtShell(m, hull, .02, .98, DtBack-1.5, DtBack+1.5, 10, 6, 0, .01, 0, k.dark, k.dark)
	m.BevelBox(Frame{v3(-.12, 0, .3), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .2, .1, .06, .015, k.armor, k.armor)
	m.BevelBox(Frame{v3(-.08, 0, .42), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .1, .07, .06, .015, k.armor, k.armor)
	for _, s := range []float64{-1, 1} {
		for i := 0; i < 4; i++ {
			m.Glow(hexc(0xfff0b0).Mix(k.glow, .5), v3(-.27+.08*float64(i), s*.101, .32), v3(-.24+.08*float64(i), s*.101, .32), v3(-.24+.08*float64(i), s*.101, .34), v3(-.27+.08*float64(i), s*.101, .34))
		}
	}
	m.Lathe(-.08, 0, .48, .3, [][2]float64{{0, .02}, {1, .01}}, 8, k.dark, true)
	m.Rod(v3(-.08, -.08, .66), v3(-.08, .08, .66), .006, .006, 6, k.dark)
	m.Lathe(-.3, 0, .3, .14, [][2]float64{{0, .05}, {1, .045}}, 14, k.dark, true)
	for i := 0; i < turrets; i++ {
		x := .35 + .2*float64(i/2)
		if i%2 == 1 {
			x = -.45 - .15*float64(i/2)
		}
		dir := 1.0
		if x < 0 {
			dir = -1
		}
		m.Lathe(x, 0, .28, .06, [][2]float64{{0, .08}, {.8, .075}, {1, .06}}, 16, k.armor, true)
		for _, s := range []float64{-1, 1} {
			b := v3(x+.05*dir, .025*s, .31)
			m.Tube(b, b.Add(v3(.22*dir, 0, .02+.03*c.Atk)), .01, 8, k.metal.Scale(.6))
		}
		if sf {
			m.Glow(k.glow, v3(x-.04, -.081, .3), v3(x+.04, -.081, .3), v3(x+.04, -.081, .32), v3(x-.04, -.081, .32))
		}
	}
	phWarshipDetail(m, c, k, hull, sf)
}

// phSailShip: wooden hull with masts, sails and a castle.
func phSailShip(m *Mesh, c *SFCtx, wood, sail, trim RGB, masts int) {
	m.dtBegin(1, DtOrganic)
	hull := dtLoft(m, []V3{v3(-.75, 0, .2), v3(0, 0, .16), v3(.8, 0, .24)}, V3{0, 0, 1}, []DtK{
		{T: 0, W: .16, F: .14, B: .08, Sq: .6}, {T: .45, W: .22, F: .08, B: .14, Sq: .4}, {T: .9, W: .12, F: .1, B: .12}, {T: 1, W: .01, F: .14, B: .02}}, 18, 18, wood)
	m.dtBegin(2, DtOrganic)
	for i := 0; i < 5; i++ {
		t := .1 + .18*float64(i)
		dtShell(m, hull, t, t+.015, DtLeft-1.4, DtLeft+1.4, 1, 6, 0, .006, 0, trim, trim)
		dtShell(m, hull, t, t+.015, DtRight-1.4, DtRight+1.4, 1, 6, 0, .006, 0, trim, trim)
	}
	m.dtBegin(1, DtArmor)
	m.BevelBox(Frame{v3(-.6, 0, .34), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .13, .14, .07, .01, wood.Scale(.9), wood)
	for _, s := range []float64{-1, 1} {
		for i := 0; i < 5; i++ {
			m.Tube(v3(-.3+.15*float64(i), s*.2, .24), v3(-.3+.15*float64(i), s*.25, .245), .014, 8, hexc(0x2a2624))
		}
	}
	for j := 0; j < masts; j++ {
		x := .35 - .45*float64(j)
		h := .95 - .15*float64(j)
		m.Lathe(x, 0, .2, h, [][2]float64{{0, .018}, {1, .01}}, 8, wood.Scale(.8), true)
		for q := 0; q < 2; q++ {
			z0 := .38 + float64(q)*.32
			w := .3 - .06*float64(q)
			m.Rod(v3(x, -w, z0+.28), v3(x, w, z0+.28), .007, .007, 6, wood.Scale(.8))
			for g := 0; g < 4; g++ {
				y0, y1 := -w+float64(g)*w/2, -w+float64(g+1)*w/2
				b := .04 * math.Sin(math.Pi*(float64(g)+.5)/4)
				m.Face(sail, v3(x+.01, y0, z0+.27), v3(x+.01, y1, z0+.27), v3(x+.03+b, y1, z0), v3(x+.03+b, y0, z0))
				m.Face(sail.Scale(.85), v3(x+.01, y1, z0+.27), v3(x+.01, y0, z0+.27), v3(x+.03+b, y0, z0), v3(x+.03+b, y1, z0))
			}
		}
		m.Face(trim, v3(x, 0, .2+h), v3(x-.15, 0, .2+h-.03), v3(x, 0, .2+h-.06))
	}
	m.Rod(v3(.8, 0, .3), v3(1.05, 0, .42), .008, .004, 6, wood.Scale(.8))
}

// phFighterDetail: panel lines, canopy frame, intakes, stores and lights.
func phFighterDetail(m *Mesh, c *SFCtx, k phMachine, fus *DtSurf, prop bool) {
	m.dtBegin(2, DtArmor)
	pan := k.body.Scale(.72)
	for _, t := range []float64{.2, .32, .44, .56, .78, .88} {
		for _, a := range []float64{DtFront + .5, DtFront - .5, DtLeft + .3, DtRight - .3} {
			m.Stud(fus.P(t, a, 0), fus.N(t, a), .005, .003, pan)
		}
	}
	for _, a := range []float64{DtLeft + .2, DtRight - .2, DtBack} {
		for i := 0; i < 5; i++ {
			t0 := .1 + .17*float64(i)
			m.Groove(fus.P(t0, a, .002), fus.P(t0+.13, a, .002), fus.N(t0+.06, a), .004, pan)
		}
	}
	for i := 0; i < 4; i++ {
		t := .58 + .05*float64(i)
		m.Rod(fus.P(t, DtFront-.9, .03), fus.P(t, DtFront+.9, .03), .004, .004, 5, k.dark)
	}
	m.Rod(fus.P(.98, DtFront, 0), fus.P(.98, DtFront, 0).Add(v3(.12, 0, 0)), .004, .002, 5, k.metal)
	m.Rod(fus.P(.45, DtFront, 0), fus.P(.45, DtFront, 0).Add(v3(-.03, 0, .06)), .003, .002, 5, k.dark)
	for _, s := range []float64{-1, 1} {
		m.Glow(hexc(0xff4040), v3(-.17, .68*s, .29), v3(-.11, .68*s, .29), v3(-.11, .68*s, .305), v3(-.17, .68*s, .305))
		if s > 0 {
			m.Glow(hexc(0x40ff60), v3(-.17, .68, .29), v3(-.11, .68, .29), v3(-.11, .68, .305), v3(-.17, .68, .305))
		}
		for j := 0; j < 3; j++ {
			y := (.18 + .14*float64(j)) * s
			m.Groove(v3(-.18+float64(j)*-.02, y, .302), v3(.12-.08*float64(j), y, .302), v3(0, 0, 1), .004, k.armor.Scale(.8))
		}
		m.BevelBox(Frame{v3(-.2+.0, .3*s, .302), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .03, .12, .004, .002, k.armor.Scale(.85), k.armor.Scale(.85))
		if prop {
			for j := 0; j < 2; j++ {
				b := v3(.0-.05*float64(j), (.2+.16*float64(j))*s, .25)
				m.LatheAxis(b, v3(1, 0, 0), .14, [][2]float64{{0, 0}, {.15, .022}, {.8, .022}, {1, .012}}, 10, hexc(0x3a3a34), true)
				m.Rod(b.Add(v3(.06, 0, 0)), b.Add(v3(.06, 0, .04)), .004, .004, 4, k.dark)
			}
			continue
		}
		in := v3(.12, .1*s, .26)
		m.LatheAxis(in, v3(-1, 0, 0), .28, [][2]float64{{0, .045}, {.2, .05}, {1, .04}}, 14, k.body.Scale(.9), false)
		m.LatheAxis(in.Add(v3(-.005, 0, 0)), v3(-1, 0, 0), .01, [][2]float64{{0, .04}, {1, .04}}, 14, hexc(0x12161a), true)
		for j := 0; j < 2; j++ {
			b := v3(-.04-.04*float64(j), (.24+.17*float64(j))*s, .265)
			m.Rod(b.Add(v3(.0, 0, .025)), b.Add(v3(.04, 0, .025)), .006, .006, 4, k.dark)
			m.LatheAxis(b.Add(v3(-.12, 0, 0)), v3(1, 0, 0), .26, [][2]float64{{0, .014}, {.85, .016}, {.95, .012}, {1, 0}}, 10, hexc(0xd8dade), true)
			m.LatheAxis(b.Add(v3(.08, 0, 0)), v3(1, 0, 0), .04, [][2]float64{{0, .016}, {1, 0}}, 10, hexc(0xb83a2a), false)
			for q := 0; q < 4; q++ {
				a := float64(q)*math.Pi/2 + .78
				d := v3(0, math.Cos(a), math.Sin(a))
				m.Face(hexc(0xa8aaae), b.Add(v3(-.12, 0, 0)), b.Add(v3(-.07, 0, 0)), b.Add(v3(-.11, 0, 0)).Add(d.Mul(.04)), b.Add(v3(-.13, 0, 0)).Add(d.Mul(.04)))
				m.Face(hexc(0xa8aaae), b.Add(v3(-.07, 0, 0)), b.Add(v3(-.12, 0, 0)), b.Add(v3(-.13, 0, 0)).Add(d.Mul(.04)), b.Add(v3(-.11, 0, 0)).Add(d.Mul(.04)))
			}
		}
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			e := v3(-.565, .045*s, .3)
			m.Rod(e.Add(v3(0, .044*math.Cos(a), .044*math.Sin(a))), e.Add(v3(-.03, .036*math.Cos(a), .036*math.Sin(a))), .006, .004, 4, k.metal)
		}
	}
	if !prop {
		m.Rod(v3(.3, 0, .26), v3(.3, 0, .16), .008, .007, 6, k.dark)
		m.Wheel(Frame{v3(.3, 0, .14), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, v3(.3, 0, .14), .025, .015, 10, hexc(0x24221e), k.metal)
	}
}

// phWarshipDetail: rails, portholes, secondary guns, radar, boats.
func phWarshipDetail(m *Mesh, c *SFCtx, k phMachine, hull *DtSurf, sf bool) {
	m.dtBegin(2, DtArmor)
	deck := hexc(0x8a7a5e)
	if sf {
		deck = k.armor.Scale(.8)
	}
	for i := 0; i < 9; i++ {
		y := -.17 + .0425*float64(i)
		m.Groove(v3(-.7, y, .265), v3(.6, y*.9, .265), v3(0, 0, 1), .003, deck.Scale(.8))
	}
	for _, s := range []float64{-1, 1} {
		for i := 0; i < 14; i++ {
			t := .06 + .065*float64(i)
			p := hull.P(t, DtLeft+(1-s)*math.Pi/2, 0)
			p.Z = .27
			m.Rod(p, p.Add(v3(0, 0, .04)), .003, .003, 4, k.metal)
			if i < 13 {
				q := hull.P(t+.065, DtLeft+(1-s)*math.Pi/2, 0)
				q.Z = .31
				p.Z = .31
				m.Rod(p, q, .002, .002, 4, k.metal)
			}
			if i%2 == 0 && i > 1 && i < 12 {
				h := hull.P(t, DtLeft+(1-s)*math.Pi/2, .002)
				h.Z = .2
				m.Glow(hexc(0xffe6a0).Mix(k.glow, .3), h.Add(v3(-.01, 0, -.008)), h.Add(v3(.01, 0, -.008)), h.Add(v3(.01, 0, .008)), h.Add(v3(-.01, 0, .008)))
			}
		}
		for j := 0; j < 3; j++ {
			b := v3(-.25+.14*float64(j), .15*s, .29)
			m.Lathe(b.X, b.Y, .27, .03, [][2]float64{{0, .03}, {1, .025}}, 10, k.armor, true)
			m.Tube(b.Add(v3(0, 0, .02)), b.Add(v3(.08, .02*s, .04)), .005, 6, k.metal.Scale(.6))
		}
		lb := v3(-.08, .12*s, .4)
		dtBlobAt(m, lb, .06, .02, .015, 8, hexc(0xe0dcd0))
		m.Rod(lb.Add(v3(-.04, 0, .015)), lb.Add(v3(-.04, -.03*s, .04)), .003, .003, 4, k.dark)
		m.Rod(lb.Add(v3(.04, 0, .015)), lb.Add(v3(.04, -.03*s, .04)), .003, .003, 4, k.dark)
		for i := 0; i < 3; i++ {
			m.Face(hexc(0x1a2430), v3(-.17+.06*float64(i), .101*s, .37), v3(-.13+.06*float64(i), .101*s, .37), v3(-.13+.06*float64(i), .101*s, .39), v3(-.17+.06*float64(i), .101*s, .39))
		}
	}
	for i := 0; i < 6; i++ {
		m.Glow(hexc(0xbfe8ff), v3(.021, -.05+.02*float64(i), .44), v3(.021, -.04+.02*float64(i), .44), v3(.021, -.04+.02*float64(i), .46), v3(.021, -.05+.02*float64(i), .46))
	}
	r := v3(-.08, 0, .62)
	a := float64(c.Frame) * .3
	d := v3(math.Cos(a), math.Sin(a), 0)
	m.BevelBox(Frame{r, d, v3(-d.Y, d.X, 0), V3{0, 0, 1}}, .012, .07, .018, .004, k.metal, k.metal)
	m.Torus(v3(-.08, 0, .55), v3(0, 0, 1), .04, .006, 14, 5, k.dark)
	m.Lathe(-.3, 0, .44, .02, [][2]float64{{0, .055}, {1, .055}}, 14, k.dark.Scale(.6), true)
	m.Rod(v3(.82, 0, .3), v3(.68, 0, .44), .004, .003, 4, k.metal)
	m.Rod(v3(-.78, 0, .28), v3(-.78, 0, .5), .004, .003, 4, k.metal)
	m.Face(k.trim, v3(-.78, 0, .5), v3(-.86, 0, .48), v3(-.78, 0, .44))
	for _, s := range []float64{-1, 1} {
		m.Torus(hull.P(.9, DtLeft+(1-s)*math.Pi/2, .004), v3(0, s, 0), .02, .005, 10, 4, k.metal.Scale(.6))
	}
}

// phTankDetail: rivets, stowage, smoke dischargers, hatches, vents and
// antennas shared by every tracked or hover tank.
func phTankDetail(m *Mesh, c *SFCtx, k phMachine, hover bool, L, W float64, tc V3) {
	m.dtBegin(2, DtArmor)
	riv := k.body.Scale(.8)
	for i := 0; i < 9; i++ {
		x := -L + .06 + float64(i)*.105
		for _, s := range []float64{-1, 1} {
			m.Stud(v3(x, s*(W-.02)+s*.001, .3), v3(0, s, 0), .006, .004, riv)
		}
	}
	for i := 0; i < 7; i++ {
		y := -.18 + .06*float64(i)
		m.Stud(v3(L-.05, y, .275), v3(.6, 0, 1), .007, .005, riv)
	}
	// glacis plates and tow hooks
	for _, s := range []float64{-1, 1} {
		m.BevelBox(Frame{v3(L-.02, s*.13, .2), V3{.6, 0, -.8}, V3{0, 1, 0}, V3{.8, 0, .6}}, .05, .07, .008, .004, k.armor, k.armor)
		m.Torus(v3(L+.04, s*.18, .16), v3(0, 1, 0), .022, .007, 10, 4, k.dark)
		m.Torus(v3(-L-.03, s*.18, .2), v3(0, 1, 0), .022, .007, 10, 4, k.dark)
	}
	// rear deck: exhaust grilles and stowage
	for i := 0; i < 2; i++ {
		y := -.12 + .24*float64(i)
		m.BevelBox(Frame{v3(-L+.06, y, .34), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .05, .06, .008, .004, k.dark.Scale(.6), k.dark.Scale(.6))
		for j := 0; j < 5; j++ {
			m.Rod(v3(-L+.015+.02*float64(j), y-.055, .35), v3(-L+.015+.02*float64(j), y+.055, .35), .003, .003, 4, k.metal)
		}
	}
	for _, s := range []float64{-1, 1} {
		m.BevelBox(Frame{v3(.12, s*(W-.05), .345), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .1, .03, .018, .006, k.dark.Mix(k.body, .5), k.body)
		for j := 0; j < 3; j++ {
			m.Groove(v3(.04+.07*float64(j), s*(W-.08), .364), v3(.04+.07*float64(j), s*(W-.02), .364), v3(0, 0, 1), .004, k.dark)
		}
		dtBlobAt(m, v3(-.32, s*(W-.04), .4), .07, .03, .025, 8, hexc(0x5a5a3a).Mix(k.body, .4))
		for q := 0; q < 2; q++ {
			m.Rod(v3(-.37+.1*float64(q), s*(W-.07), .425), v3(-.37+.1*float64(q), s*(W-.01), .425), .004, .004, 4, k.dark)
		}
	}
	// turret: smoke dischargers, cupola, hatch, periscopes, MG, bustle rack
	for _, s := range []float64{-1, 1} {
		for j := 0; j < 3; j++ {
			b := tc.Add(v3(.08-.04*float64(j), s*.185, .1))
			m.LatheAxis(b, v3(.4, s*.6, .5).Norm(), .05, [][2]float64{{0, .014}, {1, .014}}, 8, k.dark, true)
		}
		for j := 0; j < 4; j++ {
			m.Stud(tc.Add(v3(-.2+.1*float64(j), s*.181, .11)), v3(0, s, 0), .007, .005, riv)
		}
	}
	cup := tc.Add(v3(-.08, .07, .19))
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		p := cup.Add(v3(.045*math.Cos(a), .045*math.Sin(a), -.01))
		m.BevelBox(Frame{p, V3{math.Cos(a), math.Sin(a), 0}, V3{-math.Sin(a), math.Cos(a), 0}, V3{0, 0, 1}}, .004, .01, .006, .002, hexc(0x2a3a4a), hexc(0x2a3a4a))
	}
	m.Rod(cup.Add(v3(.03, 0, .015)), cup.Add(v3(.03, 0, .03)), .006, .006, 6, k.dark)
	m.Tube(cup.Add(v3(.03, 0, .03)), cup.Add(v3(.18, 0, .03)), .006, 6, k.metal.Scale(.5))
	m.LatheAxis(tc.Add(v3(.0, -.08, .155)), v3(0, 0, 1), .012, [][2]float64{{0, .04}, {1, .035}}, 12, k.armor.Scale(.95), true)
	m.Torus(tc.Add(v3(.0, -.08, .17)), v3(0, 0, 1), .03, .004, 12, 4, k.dark)
	for i := 0; i < 4; i++ {
		x := tc.X - .33
		m.Rod(v3(x, -.13+.087*float64(i), tc.Z+.04), v3(x, -.13+.087*float64(i), tc.Z+.13), .004, .004, 4, k.dark)
	}
	m.Rod(v3(tc.X-.33, -.14, tc.Z+.13), v3(tc.X-.33, .14, tc.Z+.13), .004, .004, 4, k.dark)
	dtBlobAt(m, v3(tc.X-.29, -.06, tc.Z+.15), .04, .05, .03, 8, hexc(0x6a6448))
	dtBlobAt(m, v3(tc.X-.3, .07, tc.Z+.14), .035, .04, .025, 8, hexc(0x4a5238))
	m.Rod(v3(tc.X-.15, .13, tc.Z+.15), v3(tc.X-.22, .15, tc.Z+.5), .004, .002, 5, k.dark)
	dtBlobAt(m, v3(tc.X-.22, .15, tc.Z+.5), .008, .008, .008, 6, k.trim)
	if hover {
		for _, s := range []float64{-1, 1} {
			for i := 0; i < 5; i++ {
				x := -L + .12 + .19*float64(i)
				m.BevelBox(Frame{v3(x, s*(W+.02), .2), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .05, .02, .03, .006, k.armor.Scale(.9), k.armor)
				m.Glow(k.glow, v3(x-.04, s*(W+.041), .185), v3(x+.04, s*(W+.041), .185), v3(x+.04, s*(W+.041), .195), v3(x-.04, s*(W+.041), .195))
			}
			for i := 0; i < 2; i++ {
				p := v3(-L-.01, s*(.08+.08*float64(i)), .25)
				m.LatheAxis(p, v3(-1, 0, 0), .05, [][2]float64{{0, .035}, {.6, .04}, {1, .036}}, 12, k.dark, false)
				m.LatheAxis(p.Add(v3(-.04, 0, 0)), v3(1, 0, 0), .005, [][2]float64{{0, .03}, {1, .03}}, 12, k.glow, true)
				phGlowLast(m, 12)
			}
		}
		for i := 0; i < 4; i++ {
			for j := 0; j < 3; j++ {
				m.Glow(k.glow.Scale(.8), v3(-L*.7+float64(i)*.25, -.15+.15*float64(j), .1), v3(-L*.7+float64(i)*.25+.1, -.15+.15*float64(j), .1), v3(-L*.7+float64(i)*.25+.1, -.1+.15*float64(j), .1), v3(-L*.7+float64(i)*.25, -.1+.15*float64(j), .1))
			}
		}
	}
}

// phWalkerDetail: hydraulics, panel studs, sensor array, radiators, missile caps.
func phWalkerDetail(m *Mesh, c *SFCtx, k phMachine, body *DtSurf) {
	m.dtBegin(2, DtArmor)
	for _, s := range []float64{-1, 1} {
		sw := c.Walk * s
		hip := v3(-.02, .2*s, .72)
		knee := v3(.14+.08*sw, .24*s, .42)
		ank := v3(-.04+.12*sw, .24*s, .1)
		// hip actuator
		m.LatheAxis(hip.Add(v3(0, -.06*s, 0)), v3(0, s, 0), .16, [][2]float64{{0, .07}, {.2, .09}, {.8, .09}, {1, .07}}, 16, k.dark, true)
		m.Torus(hip.Add(v3(0, .1*s, 0)), v3(0, s, 0), .07, .01, 16, 5, k.metal)
		for i := 0; i < 6; i++ {
			a := float64(i) / 6 * 2 * math.Pi
			m.Stud(hip.Add(v3(.06*math.Cos(a), .1*s, .06*math.Sin(a))), v3(0, s, 0), .008, .006, k.trim)
		}
		// piston pairs
		for _, d := range []float64{-1, 1} {
			a := lerp3(hip, knee, .15).Add(v3(.08, d*.05, 0))
			b := lerp3(hip, knee, .85).Add(v3(.08, d*.05, 0))
			m.Tube(a, lerp3(a, b, .55), .016, 8, k.dark)
			m.Tube(lerp3(a, b, .5), b, .009, 8, k.metal.Scale(1.15))
			a2 := lerp3(knee, ank, .15).Add(v3(-.07, d*.04, 0))
			b2 := lerp3(knee, ank, .8).Add(v3(-.07, d*.04, 0))
			m.Tube(a2, lerp3(a2, b2, .55), .014, 8, k.dark)
			m.Tube(lerp3(a2, b2, .5), b2, .008, 8, k.metal.Scale(1.15))
		}
		// shin plates
		for j := 0; j < 3; j++ {
			p := lerp3(knee, ank, .2+.25*float64(j)).Add(v3(.07, 0, 0))
			m.BevelBox(FrameAlong(p, p.Add(ank.Sub(knee).Norm().Mul(.1)), V3{1, 0, 0}), .02, .075, .05, .008, k.armor.Scale(.95), k.armor)
		}
		// toes
		for _, d := range []float64{-1, 0, 1} {
			t := ank.Add(v3(.18, d*.06, -.08))
			m.BevelBox(Frame{t, V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .05, .022, .018, .008, k.armor, k.dark)
			m.Rod(t.Add(v3(.05, 0, 0)), t.Add(v3(.08, 0, -.015)), .014, .004, 6, k.metal.Scale(.7))
		}
		m.BevelBox(Frame{ank.Add(v3(-.12, 0, -.07)), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .04, .05, .02, .008, k.armor, k.dark)
		// pod missile caps
		pod := v3(.0, .34*s, .9)
		for i := 0; i < 3; i++ {
			for j := 0; j < 2; j++ {
				q := pod.Add(v3(-.05, s*(-.04+.04*float64(i)), .07+.0*float64(j)))
				if j == 1 {
					q = pod.Add(v3(.05, s*(-.04+.04*float64(i)), .07))
				}
				m.LatheAxis(q, v3(0, 0, 1), .015, [][2]float64{{0, .014}, {1, .012}}, 8, k.trim, true)
				m.LatheAxis(q.Add(v3(0, 0, .015)), v3(0, 0, 1), .004, [][2]float64{{0, .009}, {1, 0}}, 8, hexc(0xb83a2a), false)
			}
		}
		// radiator fins on the back
		for i := 0; i < 6; i++ {
			x := -.28 + .02*float64(i)
			m.BevelBox(Frame{v3(x, .12*s, .93), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .004, .06, .05, .002, k.metal.Scale(.8), k.metal)
		}
		m.Tube(v3(-.25, .18*s, .84), v3(-.06, .2*s, .74), .01, 6, hexc(0x2a2624))
		m.Tube(v3(-.24, .16*s, .83), v3(-.05, .17*s, .73), .008, 6, hexc(0xb83a2a).Scale(.7))
	}
	// cockpit sensor array and panel studs
	for i := 0; i < 5; i++ {
		a := -.5 + .25*float64(i)
		p := body.P(.95, DtFront+a, .002)
		dtBlobAt(m, p, .012, .012, .012, 8, hexc(0x14181c))
		m.Glow(k.glow, p.Add(v3(.012, -.006, -.006)), p.Add(v3(.012, .006, -.006)), p.Add(v3(.012, .006, .006)), p.Add(v3(.012, -.006, .006)))
	}
	for _, t := range []float64{.15, .3, .45, .6, .75} {
		for _, a := range []float64{DtLeft + .4, DtRight - .4, DtBack} {
			m.Stud(body.P(t, a, 0), body.N(t, a), .009, .006, k.trim.Mix(k.body, .5))
		}
	}
	for i := 0; i < 4; i++ {
		t := .25 + .15*float64(i)
		m.Groove(body.P(t, DtFront-1, .002), body.P(t, DtFront+1, .002), body.N(t, DtFront), .006, k.dark)
	}
	m.Torus(v3(.2, 0, 1.0), v3(1, 0, 0), .06, .008, 14, 4, k.metal)
	m.LatheAxis(v3(.24, 0, 1.0), v3(1, 0, 0), .04, [][2]float64{{0, .03}, {1, .025}}, 12, k.dark, true)
	m.LatheAxis(v3(.28, 0, 1.0), v3(1, 0, 0), .004, [][2]float64{{0, .02}, {1, .02}}, 12, k.glow, true)
	phGlowLast(m, 12)
}
