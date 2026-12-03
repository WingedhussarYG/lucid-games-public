package main

import "math"

// Role detail layer for the shared high-detail unit builders: wheeled
// vehicles, howitzers, cannon carts, aircraft hulls, war beasts, bio-artillery,
// casters and heroes get the fittings their role calls for (bull bars, roof
// racks, recoil gear, pylons, harness, regalia), plus a merchant wagon for
// fantasy traders.

// phArcBand extrudes an arc band (fender, wheel guard) around a y axis.
func phArcBand(m *Mesh, cx, cy, cz, r0, r1, a0, a1, w float64, n int, col RGB) {
	var prof [][2]float64
	for i := 0; i <= n; i++ {
		a := a0 + (a1-a0)*float64(i)/float64(n)
		prof = append(prof, [2]float64{r1 * math.Cos(a), r1 * math.Sin(a)})
	}
	for i := n; i >= 0; i-- {
		a := a0 + (a1-a0)*float64(i)/float64(n)
		prof = append(prof, [2]float64{r0 * math.Cos(a), r0 * math.Sin(a)})
	}
	m.Extrude(Frame{v3(cx, cy, cz), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, prof, -w/2, w/2, 0, col, col)
}

func phBox(m *Mesh, c V3, hx, hy, hz float64, side, top RGB) {
	m.BevelBox(axisFrame(c), hx, hy, hz, math.Min(hx, math.Min(hy, hz))*.3, side, top)
}

// phRack: a tube frame rectangle with corner posts.
func phRack(m *Mesh, x0, x1, y0, y1, zb, zt, r float64, col RGB) {
	for _, x := range []float64{x0, x1} {
		for _, y := range []float64{y0, y1} {
			m.Rod(v3(x, y, zb), v3(x, y, zt), r, r, 5, col)
		}
	}
	m.Tube(v3(x0, y0, zt), v3(x1, y0, zt), r, 6, col)
	m.Tube(v3(x0, y1, zt), v3(x1, y1, zt), r, 6, col)
	n := 3
	for i := 0; i <= n; i++ {
		x := x0 + (x1-x0)*float64(i)/float64(n)
		m.Tube(v3(x, y0, zt), v3(x, y1, zt), r*.8, 6, col)
	}
}

// phJerryCan: small fuel can with handle ridge.
func phJerryCan(m *Mesh, c V3, col, dark RGB) {
	phBox(m, c, .02, .035, .045, col, col)
	m.Groove(c.Add(v3(.021, -.03, .0)), c.Add(v3(.021, .03, .0)), v3(1, 0, 0), .006, dark)
	m.Rod(c.Add(v3(-.01, -.02, .045)), c.Add(v3(-.01, .02, .045)), .005, .005, 5, dark)
}

// phTruckDetail: fittings common to every wheeled utility vehicle, then role kit.
func phTruckDetail(m *Mesh, c *SFCtx, k phMachine, kind int) {
	m.dtBegin(2, DtArmor)
	dk := k.dark
	// bull bar and bumper
	phBox(m, v3(.505, 0, .135), .018, .2, .018, dk, dk)
	for _, y := range []float64{-.15, .15} {
		m.Tube(v3(.53, y, .12), v3(.53, y, .25), .011, 8, k.metal)
		m.Tube(v3(.53, y, .25), v3(.49, y, .28), .011, 8, k.metal)
	}
	m.Tube(v3(.53, -.15, .25), v3(.53, .15, .25), .011, 8, k.metal)
	for i := 0; i < 4; i++ {
		y := -.09 + .06*float64(i)
		m.Rod(v3(.53, y, .14), v3(.53, y, .245), .006, .006, 5, k.metal)
	}
	// grille slats on the nose
	for i := 0; i < 4; i++ {
		z := .21 + .012*float64(i)
		m.Groove(v3(.506+.01*float64(i), -.1, z), v3(.506+.01*float64(i), .1, z), v3(.9, 0, .45), .006, dk)
	}
	// mirrors, door seams, handles
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(.3, s*.2, .36), v3(.33, s*.27, .39), .005, .005, 5, dk)
		phBox(m, v3(.33, s*.275, .405), .008, .012, .022, dk, k.metal)
		m.Groove(v3(.14, s*.2015, .27), v3(.14, s*.2015, .42), v3(0, s, 0), .006, dk)
		m.Groove(v3(.3, s*.2015, .27), v3(.3, s*.2015, .38), v3(0, s, 0), .006, dk)
		m.Stud(v3(.17, s*.201, .33), v3(0, s, 0), .008, .006, k.metal)
		// mud flaps behind each wheel
		n := 2
		if kind >= 2 {
			n = 3
		}
		for i := 0; i < n; i++ {
			x := -.32 + .64*float64(i)/float64(n-1)
			phBox(m, v3(x-.12, s*.25, .09), .004, .042, .055, dk, dk)
		}
		// tail lights
		m.Glow(hexc(0xff4030), v3(-.505, s*.14, .19), v3(-.505, s*.19, .19), v3(-.505, s*.19, .235), v3(-.505, s*.14, .235))
	}
	// tow hitch
	m.Tube(v3(-.5, 0, .14), v3(-.52, 0, .14), .012, 8, dk)
	m.Torus(v3(-.525, 0, .14), v3(0, 0, 1), .012, .005, 10, 4, k.metal)
	// exhaust stack, a boiler funnel on steam vehicles
	if k.steam {
		m.Lathe(.06, -.17, .26, .32, [][2]float64{{0, .03}, {.8, .028}, {.9, .042}, {1, .046}}, 12, k.trim, true)
		m.Torus(v3(.06, -.17, .4), v3(0, 0, 1), .031, .006, 12, 4, k.trim.Scale(.8))
	} else {
		m.Tube(v3(.06, -.19, .24), v3(.06, -.19, .5), .012, 10, k.metal.Scale(.7))
		m.Lathe(.06, -.19, .5, .02, [][2]float64{{0, .016}, {1, .018}}, 10, dk, false)
	}
	switch kind {
	case 1:
		phTruckCargo(m, c, k)
	case 2:
		phTruckHarvester(m, c, k)
	case 3:
		phTruckAA(m, c, k)
	default:
		phTruckScout(m, c, k)
	}
	// roof rack with cans over the cab
	phRack(m, .12, .3, -.14, .14, .43, .465, .006, dk)
	phJerryCan(m, v3(.17, -.07, .5), k.trim.Mix(k.body, .5), dk)
	phJerryCan(m, v3(.24, .07, .5), k.trim.Mix(k.body, .5), dk)
	// spare wheel on the tail gate for open-backed vehicles
	if kind == 0 {
		sp := Frame{V3{}, V3{0, -1, 0}, V3{1, 0, 0}, V3{0, 0, 1}}
		m.Wheel(sp, v3(-.45, 0, .35), .085, .045, 14, hexc(0x24221e), k.metal)
	}
}

func phTruckScout(m *Mesh, c *SFCtx, k phMachine) {
	dk := k.dark
	// gun shield around the ring mount
	for _, s := range []float64{-1, 0, 1} {
		a := s * .55
		p := v3(-.15+.085*math.Cos(a), .085*math.Sin(a), .36)
		m.BevelBox(Frame{p, V3{math.Cos(a), math.Sin(a), 0}, V3{-math.Sin(a), math.Cos(a), 0}, V3{0, 0, 1}}, .006, .045, .045, .003, k.armor, k.armor)
	}
	// ammo box and spot light on the mount
	phBox(m, v3(-.17, .07, .345), .025, .018, .02, k.trim.Mix(k.body, .4), dk)
	m.LatheAxis(v3(-.12, -.07, .36), v3(1, 0, 0), .03, [][2]float64{{0, .012}, {.7, .018}, {1, .02}}, 10, dk, true)
	m.Glow(hexc(0xfff0b0), v3(-.089, -.083, .35), v3(-.089, -.057, .35), v3(-.089, -.057, .37), v3(-.089, -.083, .37))
	// smoke launchers on the front corners
	for _, s := range []float64{-1, 1} {
		for i := 0; i < 3; i++ {
			b := v3(.4+.025*float64(i), s*.17, .27)
			m.Tube(b, b.Add(v3(.03, s*.02, .04)), .009, 8, dk)
		}
	}
	// stowage basket on the rear deck
	phRack(m, -.4, -.27, -.18, .18, .26, .31, .005, dk)
	phBox(m, v3(-.33, -.11, .29), .04, .05, .03, k.armor.Scale(.9), k.armor)
	phBox(m, v3(-.33, .11, .285), .035, .04, .025, k.trim.Mix(k.body, .5), k.body)
	m.LatheAxis(v3(-.3, -.04, .275), v3(0, 1, 0), .08, [][2]float64{{0, .02}, {.5, .022}, {1, .02}}, 10, hexc(0x6a6048).Mix(k.body, .3), true)
}

func phTruckCargo(m *Mesh, c *SFCtx, k phMachine) {
	dk := k.dark
	stripe := c.PC
	for _, s := range []float64{-1, 1} {
		y := s * .2015
		// faction livery stripe and reflectors
		m.Face(stripe, v3(-.45, y, .44), v3(0, y, .44), v3(0, y, .48), v3(-.45, y, .48))
		for i := 0; i < 4; i++ {
			x := -.42 + .13*float64(i)
			m.Glow(hexc(0xffa030), v3(x, y*1.002, .29), v3(x+.02, y*1.002, .29), v3(x+.02, y*1.002, .305), v3(x, y*1.002, .305))
		}
		// tie-down rail
		m.Tube(v3(-.46, s*.205, .275), v3(.02, s*.205, .275), .006, 6, k.metal)
	}
	// rear doors: seam, hinges, handles
	m.Groove(v3(-.4715, 0, .28), v3(-.4715, 0, .56), v3(-1, 0, 0), .006, dk)
	for _, s := range []float64{-1, 1} {
		for _, z := range []float64{.32, .5} {
			phBox(m, v3(-.475, s*.18, z), .006, .012, .01, k.metal, k.metal)
		}
		m.Rod(v3(-.476, s*.03, .36), v3(-.476, s*.03, .48), .005, .005, 5, k.metal)
	}
	// ladder up the back
	for _, y := range []float64{.1, .16} {
		m.Rod(v3(-.49, y, .28), v3(-.49, y, .6), .005, .005, 5, k.metal)
	}
	for i := 0; i < 5; i++ {
		z := .32 + .06*float64(i)
		m.Rod(v3(-.49, .1, z), v3(-.49, .16, z), .004, .004, 4, k.metal)
	}
	// roof vents and the cab wind deflector
	for i := 0; i < 2; i++ {
		x := -.35 + .2*float64(i)
		phBox(m, v3(x, 0, .59), .04, .05, .012, k.armor.Scale(.95), k.metal)
		for j := 0; j < 3; j++ {
			m.Groove(v3(x-.03, -.03+.03*float64(j), .603), v3(x+.03, -.03+.03*float64(j), .603), v3(0, 0, 1), .005, dk)
		}
	}
	m.Extrude(Frame{v3(0, 0, 0), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, [][2]float64{{.04, .43}, {.2, .43}, {.04, .57}}, -.18, .18, .01, k.body, k.body)
}

func phTruckHarvester(m *Mesh, c *SFCtx, k phMachine) {
	dk := k.dark
	// hydraulic arms to the cutter drum
	for _, s := range []float64{-1, 1} {
		a, b := v3(.34, s*.27, .25), v3(.55, s*.27, .16)
		m.Tube(a, b, .018, 10, k.armor)
		m.Tube(a.Add(v3(0, 0, .06)), lerp3(a, b, .6).Add(v3(0, 0, .04)), .011, 8, k.metal)
		m.Tube(lerp3(a, b, .6).Add(v3(0, 0, .04)), b.Add(v3(0, 0, .03)), .007, 8, k.metal.Scale(1.2))
		m.LatheAxis(v3(.55, s*.255, .16), v3(0, s, 0), .03, [][2]float64{{0, .05}, {1, .045}}, 12, dk, true)
	}
	// drum guard with hazard stripes
	phArcBand(m, .55, 0, .16, .14, .16, .25, 2.2, .5, 10, k.armor)
	for i := 0; i < 6; i++ {
		y := -.22 + .08*float64(i)
		col := hexc(0xe8c030)
		if i%2 == 1 {
			col = hexc(0x24221e)
		}
		m.Face(col, v3(.69, y, .2), v3(.69, y+.08, .2), v3(.66, y+.08, .25), v3(.66, y, .25))
	}
	// hopper on the bed with ore load
	m.Extrude(Frame{v3(-.22, 0, .54), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, [][2]float64{{-.22, 0}, {.22, 0}, {.26, .12}, {-.26, .12}}, -.2, .2, .01, k.armor.Scale(.92), dk)
	for i := 0; i < 5; i++ {
		x := -.42 + .1*float64(i)
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(x, s*.201, .54), v3(x+.018*float64(i-2)/2, s*.201, .66), .006, .006, 4, k.metal)
		}
	}
	ore := hexc(0x8a7a6a).Mix(c.Glow, .15)
	for i := 0; i < 6; i++ {
		dtBlobAt(m, v3(-.38+.07*float64(i), .06*math.Sin(float64(i)*2.1), .665), .05, .045, .03, 7, ore.Scale(.85+.05*float64(i%3)))
	}
	// intake duct from drum to hopper
	pts := []V3{v3(.5, 0, .3), v3(.38, 0, .5), v3(.18, 0, .64), v3(.0, 0, .68)}
	for i := 0; i+1 < len(pts); i++ {
		m.Tube(pts[i], pts[i+1], .032, 10, k.metal.Scale(.8))
		m.Torus(pts[i+1], pts[i+1].Sub(pts[i]).Norm(), .036, .006, 10, 4, dk)
	}
	// warning beacon and side ladder
	m.Lathe(.24, 0, .43, .025, [][2]float64{{0, .02}, {1, .018}}, 10, dk, true)
	g0 := len(m.cur.F)
	dtBlobAt(m, v3(.24, 0, .465), .018, .018, .016, 8, hexc(0xffa020))
	phGlowFrom(m, g0)
	for _, y := range []float64{-.205} {
		m.Rod(v3(-.05, y, .27), v3(-.05, y, .58), .005, .005, 5, k.metal)
		m.Rod(v3(-.1, y, .27), v3(-.1, y, .58), .005, .005, 5, k.metal)
		for i := 0; i < 5; i++ {
			z := .3 + .06*float64(i)
			m.Rod(v3(-.1, y, z), v3(-.05, y, z), .004, .004, 4, k.metal)
		}
	}
	// wheel guards, cab cage, work lights and extra load
	for _, s := range []float64{-1, 1} {
		for i := 0; i < 3; i++ {
			phArcBand(m, -.32+.32*float64(i), s*.25, .1, .105, .12, .3, math.Pi-.3, .09, 10, k.armor.Scale(.9))
		}
	}
	for i := 0; i < 5; i++ {
		y := -.16 + .08*float64(i)
		m.Rod(v3(.385, y, .29), v3(.345, y, .41), .004, .004, 4, dk)
	}
	phBox(m, v3(.24, 0, .445), .012, .17, .008, dk, dk)
	for i := 0; i < 4; i++ {
		y := -.15 + .1*float64(i)
		m.LatheAxis(v3(.25, y, .465), v3(1, 0, -.2).Norm(), .03, [][2]float64{{0, .012}, {.7, .018}, {1, .02}}, 10, dk, true)
		m.Glow(hexc(0xfff0b0), v3(.281, y-.012, .46), v3(.281, y+.012, .46), v3(.281, y+.012, .474), v3(.281, y-.012, .474))
	}
	for i := 0; i < 8; i++ {
		dtBlobAt(m, v3(-.4+.05*float64(i), -.1+.2*float64(i%2), .66), .04, .04, .025, 7, ore.Scale(.8+.05*float64(i%4)))
	}
	// discharge chute at the rear
	m.LatheAxis(v3(-.48, .1, .5), v3(-.6, 0, -.8).Norm(), .2, [][2]float64{{0, .04}, {1, .05}}, 10, k.armor.Scale(.85), false)
}

func phTruckAA(m *Mesh, c *SFCtx, k phMachine) {
	dk := k.dark
	el := .7 + .1*c.Atk
	d := v3(math.Cos(el), 0, math.Sin(el))
	for _, s := range []float64{-1, 1} {
		b := v3(-.18, s*.08, .4)
		e := b.Add(d.Mul(.45))
		// flash hiders and ammo drums
		m.LatheAxis(e.Sub(d.Mul(.05)), d, .06, [][2]float64{{0, .02}, {.5, .024}, {1, .02}}, 10, dk, true)
		m.LatheAxis(v3(-.2, s*.13, .38), v3(0, s, 0), .05, [][2]float64{{0, .045}, {.1, .05}, {.9, .05}, {1, .045}}, 12, k.armor.Scale(.9), true)
		// launch rails with two missiles
		for j := 0; j < 2; j++ {
			mb := v3(-.28, s*(.2+.035*float64(j)), .42)
			md := v3(math.Cos(el*.8), 0, math.Sin(el*.8))
			m.Tube(mb, mb.Add(md.Mul(.2)), .012, 8, hexc(0xe0ddd2))
			m.LatheAxis(mb.Add(md.Mul(.2)), md, .04, [][2]float64{{0, .012}, {1, 0}}, 8, c.PC, false)
		}
		phBox(m, v3(-.24, s*.215, .4), .06, .008, .012, dk, dk)
		// outrigger jacks
		for _, x := range []float64{-.4, .3} {
			m.Rod(v3(x, s*.22, .2), v3(x, s*.33, .02), .01, .01, 6, k.metal)
			m.Lathe(x, s*.33, 0, .015, [][2]float64{{0, .035}, {1, .03}}, 10, dk, true)
		}
	}
	// search radar on a mast
	m.Tube(v3(-.42, 0, .26), v3(-.42, 0, .5), .014, 8, k.metal)
	ax := v3(math.Cos(c.Walk), math.Sin(c.Walk), .5).Norm()
	m.LatheAxis(v3(-.42, 0, .52), ax, .05, [][2]float64{{0, .015}, {.3, .06}, {.7, .1}, {1, .115}}, 14, k.armor, false)
	m.Rod(v3(-.42, 0, .52), v3(-.42, 0, .52).Add(ax.Mul(.1)), .005, .003, 5, dk)
	phBox(m, v3(-.42, 0, .46), .03, .04, .025, dk, k.metal)
	m.Rod(v3(-.3, .12, .32), v3(-.33, .14, .6), .004, .002, 5, dk)
}

// phHowitzerDetail: recoil gear, muzzle brake, spades, shell racks and fenders.
func phHowitzerDetail(m *Mesh, c *SFCtx, k phMachine) {
	m.dtBegin(2, DtArmor)
	dk := k.dark
	tc := v3(-.18, 0, .3)
	el := .35 + .1*c.Atk
	base := tc.Add(v3(.2, 0, .1))
	d := v3(math.Cos(el), 0, math.Sin(el))
	up := v3(-math.Sin(el), 0, math.Cos(el))
	end := base.Add(d.Mul(.75))
	// recoil cylinders above the barrel
	for _, s := range []float64{-1, 1} {
		o := up.Mul(.045).Add(v3(0, s*.028, 0))
		m.Tube(base.Add(o), base.Add(d.Mul(.28)).Add(o), .014, 10, k.metal.Scale(.85))
		m.Torus(base.Add(d.Mul(.28)).Add(o), d, .016, .004, 10, 4, dk)
	}
	// muzzle brake with ports
	mb := end.Sub(d.Mul(.07))
	for _, s := range []float64{-1, 1} {
		m.BevelBox(Frame{mb.Add(v3(0, s*.045, 0)), d, V3{0, 1, 0}, up}, .03, .012, .03, .005, k.metal.Scale(.5), k.metal.Scale(.6))
		for j := 0; j < 3; j++ {
			p := mb.Add(d.Mul(-.02 + .02*float64(j))).Add(v3(0, s*.058, 0))
			m.Groove(p.Add(up.Mul(-.018)), p.Add(up.Mul(.018)), v3(0, s, 0), .006, hexc(0x141210))
		}
	}
	m.Torus(base.Add(d.Mul(.5)), d, .033, .006, 12, 4, dk)
	// commander cupola, machine gun, hatches and antennas on the turret
	m.Lathe(-.3, .1, .48, .04, [][2]float64{{0, .05}, {.7, .048}, {1, .04}}, 14, k.armor, true)
	for i := 0; i < 5; i++ {
		a := float64(i) / 5 * 2 * math.Pi
		m.Glow(hexc(0x9ad0ff).Mix(k.glow, .3), v3(-.3+.049*math.Cos(a), .1+.049*math.Sin(a), .495), v3(-.3+.049*math.Cos(a+.4), .1+.049*math.Sin(a+.4), .495), v3(-.3+.049*math.Cos(a+.4), .1+.049*math.Sin(a+.4), .51), v3(-.3+.049*math.Cos(a), .1+.049*math.Sin(a), .51))
	}
	m.Tube(v3(-.28, .1, .535), v3(-.16, .1, .55), .007, 8, dk)
	phBox(m, v3(-.29, .13, .53), .015, .01, .012, dk, dk)
	m.Lathe(-.32, -.1, .48, .012, [][2]float64{{0, .04}, {1, .036}}, 12, k.armor.Scale(.9), true)
	for _, y := range []float64{-.15, .16} {
		m.Rod(v3(-.4, y, .48), v3(-.43, y, .64), .004, .0015, 5, dk)
	}
	// smoke dischargers on the turret cheeks
	for _, s := range []float64{-1, 1} {
		for i := 0; i < 3; i++ {
			b := v3(-.04-.03*float64(i), s*.2, .44)
			m.Tube(b, b.Add(v3(.03, s*.03, .03)), .009, 8, dk)
		}
	}
	// shell racks on the turret bustle sides
	shell, brass := hexc(0x6a7048).Mix(k.body, .2), hexc(0xc8a048)
	for _, s := range []float64{-1, 1} {
		phBox(m, v3(-.28, s*.21, .33), .12, .006, .006, dk, dk)
		for i := 0; i < 5; i++ {
			p := v3(-.38+.05*float64(i), s*.225, .33)
			m.LatheAxis(p, v3(0, 0, 1), .11, [][2]float64{{0, .016}, {.45, .016}, {.5, .017}, {.75, .016}, {1, .004}}, 8, shell, true)
			m.LatheAxis(p.Add(v3(0, 0, -.012)), v3(0, 0, 1), .012, [][2]float64{{0, .017}, {1, .017}}, 8, brass, true)
		}
	}
	// fenders over the road wheels
	for _, s := range []float64{-1, 1} {
		for i := 0; i < 3; i++ {
			x := -.32 + float64(i)*.3
			phArcBand(m, x, s*.27, .09, .1, .115, .25, math.Pi-.25, .085, 12, k.armor.Scale(.9))
		}
		// tools on the hull side
		m.Rod(v3(-.4, s*.242, .22), v3(-.05, s*.242, .22), .006, .006, 5, hexc(0x6a4a30))
		phBox(m, v3(-.02, s*.244, .22), .03, .004, .018, dk, dk)
		m.Rod(v3(.05, s*.242, .17), v3(.3, s*.242, .17), .006, .006, 5, hexc(0x6a4a30))
		phBox(m, v3(.32, s*.244, .17), .012, .004, .03, dk, dk)
		// trail spades at the rear
		hinge := v3(-.52, s*.17, .16)
		m.Extrude(Frame{hinge, V3{-1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, [][2]float64{{0, -.02}, {.035, -.09}, {.045, -.14}, {.03, -.04}, {.01, .02}}, -.045, .045, .006, k.armor.Scale(.85), dk)
		m.Tube(hinge.Add(v3(0, -.05, 0)), hinge.Add(v3(0, .05, 0)), .012, 8, k.metal)
		m.Glow(hexc(0xff4030), v3(-.521, s*.19, .25), v3(-.521, s*.22, .25), v3(-.521, s*.22, .27), v3(-.521, s*.19, .27))
	}
	// travel lock A-frame on the glacis
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(.4, s*.08, .3), v3(.43, s*.02, .4), .008, .008, 6, dk)
	}
	m.Tube(v3(.43, -.03, .4), v3(.43, .03, .4), .014, 8, dk)
}

// phCannonCartDetail: powder barrels, shot pile, rammer, bucket and handspike.
func phCannonCartDetail(m *Mesh, c *SFCtx, wood, bronze, iron RGB) {
	m.dtBegin(2, DtArmor)
	for i, p := range []V3{v3(-.45, .3, 0), v3(-.33, .36, 0)} {
		h := .14 - .02*float64(i)
		m.Lathe(p.X, p.Y, p.Z, h, [][2]float64{{0, .045}, {.5, .055}, {1, .045}}, 12, wood.Scale(.95), true)
		for _, t := range []float64{.15, .85} {
			m.Torus(v3(p.X, p.Y, h*t), v3(0, 0, 1), .05, .005, 12, 4, iron)
		}
	}
	// pyramid of shot
	for i, q := range [][3]float64{{0, 0, 0}, {.05, 0, 0}, {.025, .043, 0}, {.025, .015, .04}} {
		_ = i
		m.Sphere(-.2+q[0], -.34+q[1], .024+q[2], .024, 8, iron.Scale(.7))
	}
	m.Sphere(-.1, -.34, .024, .024, 8, iron.Scale(.7))
	m.Sphere(-.125, -.3, .024, .024, 8, iron.Scale(.7))
	// rammer and sponge staff leaning on the carriage
	m.Rod(v3(-.55, -.2, .02), v3(.1, -.17, .28), .008, .008, 6, wood.Scale(.75))
	m.LatheAxis(v3(.1, -.17, .28), v3(.65, .05, .26).Norm(), .06, [][2]float64{{0, .02}, {.3, .026}, {1, .022}}, 10, hexc(0x3a3430), true)
	// water bucket and trail handspike
	m.Lathe(-.42, -.1, 0, .07, [][2]float64{{0, .03}, {1, .04}}, 12, wood.Scale(.85), false)
	m.Torus(v3(-.42, -.1, .055), v3(0, 0, 1), .038, .004, 12, 4, iron)
	m.Rod(v3(-.6, 0, .08), v3(-.75, 0, .22), .01, .008, 6, wood.Scale(.8))
	// cap squares and trunnion bolts
	for _, s := range []float64{-1, 1} {
		phBox(m, v3(-.03, s*.12, .345), .025, .03, .006, iron, iron)
		m.Stud(v3(-.03, s*.15, .33), v3(0, s, 0), .012, .01, iron.Scale(1.1))
	}
}

// phGunshipDetail: skids, chin sensor, pylons with missiles, wing lights and
// panel lines; capitals add a bridge tower and dorsal turrets.
func phGunshipDetail(m *Mesh, c *SFCtx, k phMachine, wide float64, guns int) {
	m.dtBegin(2, DtArmor)
	dk := k.dark
	// landing skids
	for _, s := range []float64{-1, 1} {
		y := s * .11 * wide
		m.Tube(v3(-.35, y, .22), v3(.3, y, .22), .012, 8, dk)
		m.Tube(v3(.3, y, .22), v3(.36, y, .25), .012, 8, dk)
		for _, x := range []float64{-.2, .15} {
			m.Rod(v3(x, y, .22), v3(x, y*.7, .32), .009, .009, 6, k.metal)
		}
	}
	// chin sensor ball
	dtBlobAt(m, v3(.52, 0, .3), .04, .04, .04, 10, dk)
	m.Glow(k.glow, v3(.56, -.015, .29), v3(.56, .015, .29), v3(.56, .015, .31), v3(.56, -.015, .31))
	// pylons with missiles under the wings
	for _, s := range []float64{-1, 1} {
		for j := 0; j < 2; j++ {
			y := s * (.3 + .14*float64(j)) * wide
			phBox(m, v3(-.12, y, .37), .06, .008, .015, dk, dk)
			mb := v3(-.22, y, .34)
			m.Tube(mb, mb.Add(v3(.24, 0, 0)), .014, 8, hexc(0xe0ddd2))
			m.LatheAxis(mb.Add(v3(.24, 0, 0)), v3(1, 0, 0), .05, [][2]float64{{0, .014}, {1, 0}}, 8, c.PC, false)
			for _, a := range []float64{0, math.Pi / 2, math.Pi, 3 * math.Pi / 2} {
				o := v3(0, math.Cos(a), math.Sin(a)).Mul(.014)
				m.Face(dk, mb.Add(o), mb.Add(v3(.05, 0, 0)).Add(o), mb.Add(o.Mul(2.5)))
			}
		}
		// wing tip navigation lights and panel lines
		tip := v3(-.15, s*.6*wide, .405)
		col := hexc(0x40ff60)
		if s < 0 {
			col = hexc(0xff4030)
		}
		m.GlowDot(col, tip.Add(v3(.0, 0, .07)), .014)
		// wingtip engine nacelle
		nc := tip.Add(v3(.12, 0, 0))
		m.LatheAxis(nc, v3(-1, 0, 0), .42, [][2]float64{{0, .045}, {.08, .06}, {.7, .058}, {.92, .05}, {1, .045}}, 14, k.armor, true)
		m.Torus(nc.Add(v3(-.01, 0, 0)), v3(1, 0, 0), .058, .008, 14, 4, k.trim)
		g0 := len(m.cur.F)
		m.LatheAxis(nc.Add(v3(-.42, 0, 0)), v3(-1, 0, 0), .005, [][2]float64{{0, .04}, {1, .04}}, 14, k.glow, true)
		phGlowFrom(m, g0)
		for j := 0; j < 3; j++ {
			y := s * (.22 + .12*float64(j)) * wide
			m.Groove(v3(-.3, y, .418), v3(.08, y, .418), v3(0, 0, 1), .006, dk)
		}
	}
	// dorsal hump with intake and antennas
	dtBlobAt(m, v3(-.15, 0, .53), .14, .07, .05, 12, k.armor)
	phBox(m, v3(-.05, 0, .56), .04, .05, .02, dk, k.metal)
	m.Rod(v3(-.25, 0, .56), v3(-.3, 0, .7), .005, .002, 5, dk)
	m.Rod(v3(-.1, .03, .58), v3(-.12, .05, .66), .004, .0015, 5, dk)
	m.GlowDot(hexc(0xff4030), v3(-.66, 0, .72), .01)
	if guns >= 4 {
		// bridge tower with windows
		m.BevelBox(axisFrame(v3(-.3, 0, .62)), .09, .06, .06, .012, k.armor, k.armor)
		m.BevelBox(axisFrame(v3(-.28, 0, .7)), .06, .045, .025, .01, k.body, k.trim)
		for _, s := range []float64{-1, 1} {
			for i := 0; i < 4; i++ {
				x := -.37 + .045*float64(i)
				m.Glow(hexc(0xfff0b0).Mix(k.glow, .4), v3(x, s*.061, .63), v3(x+.025, s*.061, .63), v3(x+.025, s*.061, .65), v3(x, s*.061, .65))
			}
		}
		m.Lathe(-.28, 0, .725, .12, [][2]float64{{0, .012}, {1, .006}}, 8, dk, true)
		m.Rod(v3(-.28, -.06, .8), v3(-.28, .06, .8), .005, .005, 5, dk)
		// two dorsal turrets
		for i := 0; i < 2; i++ {
			x := .05 + .2*float64(i)
			m.Lathe(x, 0, .53-.03*float64(i), .04, [][2]float64{{0, .055}, {.8, .05}, {1, .04}}, 14, k.armor, true)
			for _, s := range []float64{-1, 1} {
				b := v3(x+.03, s*.018, .56-.03*float64(i))
				m.Tube(b, b.Add(v3(.15, 0, .02+.02*c.Atk)), .008, 8, k.metal.Scale(.6))
			}
		}
	}
}

// phBeastExtra: dorsal spikes, war harness, shoulder plates, collar and packs
// for fighting beasts.
func phBeastExtra(m *Mesh, c *SFCtx, b phBeastSpec, body *DtSurf, back float64) {
	if body == nil {
		return
	}
	L, G := b.L, b.girth
	leather := hexc(0x4a3424)
	metal := hexc(0x9a9a9a).Mix(b.barding, .2)
	m.dtBegin(2, DtArmor)
	// dorsal spikes along the spine behind the saddle
	for i := 0; i < 13; i++ {
		t := .97 - .045*float64(i)
		p := body.P(t, DtFront, -.005)
		n := body.N(t, DtFront).Add(v3(-.5, 0, 0)).Norm()
		h := G * (.75 - .035*float64(i))
		m.LatheAxis(p, n, h, [][2]float64{{0, G * .13}, {1, 0}}, 6, hexc(0xe8dcc0).Mix(b.horn, .3), false)
	}
	// girth straps with buckles
	for _, t := range []float64{.4, .58} {
		dtShell(m, body, t, t+.035, 0, 2*math.Pi, 1, 18, .004, .006, 0, leather, leather)
		p := body.P(t+.017, DtLeft, .012)
		m.Torus(p, body.N(t, DtLeft), G*.06, G*.012, 8, 4, metal)
	}
	// shoulder plates with rivets
	for _, a := range []float64{DtLeft, DtRight} {
		dtShell(m, body, .68, .96, a-1.15, a+1.15, 3, 6, .022, .022, .35, hexc(0x4a4e56), c.PC)
		for j := 0; j < 3; j++ {
			p := body.P(.83, a-.5+.5*float64(j), .022)
			m.Stud(p, body.N(.83, a-.5+.5*float64(j)), G*.035, G*.03, metal.Scale(1.15))
		}
	}
	// spiked collar at the neck root
	nc := v3(.4*L, 0, back+.04*L)
	ax := v3(.8, 0, .6).Norm()
	m.Torus(nc, ax, G*.5, G*.06, 16, 4, leather)
	for i := 0; i < 6; i++ {
		a := float64(i)/6*2*math.Pi + .5
		dir := v3(-.6*math.Sin(a)*ax.Z, math.Cos(a), math.Sin(a)*ax.X).Norm()
		m.LatheAxis(nc.Add(dir.Mul(G*.52)), dir, G*.14, [][2]float64{{0, G * .05}, {1, 0}}, 5, metal, false)
	}
	// saddle packs
	for _, s := range []float64{-1, 1} {
		p := body.P(.25, DtLeft, G*.08)
		if s < 0 {
			p = body.P(.25, DtRight, G*.08)
		}
		dtBlobAt(m, p.Add(v3(0, 0, -G*.1)), G*.22, G*.12, G*.2, 10, hexc(0x6a5034).Mix(b.barding, .15))
		m.Rod(p.Add(v3(-G*.15, 0, G*.1)), p.Add(v3(G*.15, 0, G*.1)), G*.02, G*.02, 5, leather)
	}
}

// phBioMortar: an organic launcher with spore sacs on a crawler's back.
func phBioMortar(m *Mesh, c *SFCtx, flesh, chitin, glow RGB, big float64) {
	G := .26 * big
	top := v3(-.12, 0, .5+G*.85)
	m.dtBegin(1, DtOrganic)
	for _, s := range []float64{-1, 1} {
		dtBlobAt(m, top.Add(v3(-.12, s*G*.45, -.01)), G*.4, G*.32, G*.3, 12, flesh.Mix(glow, .25))
		g0 := len(m.cur.F)
		for i := 0; i < 4; i++ {
			a := float64(i) * 1.4
			dtBlobAt(m, top.Add(v3(-.12+G*.3*math.Cos(a), s*G*.45+G*.25*math.Sin(a), G*.22)), G*.06, G*.06, G*.05, 6, glow)
		}
		phGlowFrom(m, g0)
	}
	el := .9 + .15*c.Atk
	d := v3(math.Cos(el), 0, math.Sin(el))
	m.dtBegin(2, DtOrganic)
	m.LatheAxis(top, d, .42*big, [][2]float64{{0, G * .32}, {.3, G * .26}, {.75, G * .22}, {.9, G * .27}, {1, G * .24}}, 14, chitin, false)
	for i := 0; i < 4; i++ {
		m.Torus(top.Add(d.Mul((.08+.09*float64(i))*big)), d, G*(.29-.015*float64(i)), G*.035, 14, 4, chitin.Scale(.75))
	}
	g0 := len(m.cur.F)
	m.LatheAxis(top.Add(d.Mul(.41*big)), d, .004, [][2]float64{{0, G * .2}, {1, G * .2}}, 14, glow, true)
	phGlowFrom(m, g0)
	for _, s := range []float64{-1, 1} {
		m.Rod(top.Add(v3(-.05, s*G*.6, -.04)), top.Add(d.Mul(.2*big)).Add(v3(0, s*G*.25, 0)), G*.07, G*.04, 8, flesh.Scale(.9))
	}
}

// phWagon: covered merchant wagon drawn by a horse, for fantasy traders.
func phWagon(m *Mesh, c *SFCtx, u publicUniform, st phStyle) {
	wood, iron := hexc(0x7a5434), hexc(0x3a3430)
	canvas := hexc(0xe6dcc4).Mix(c.PC, .12)
	hm := NewMesh()
	hm.Unit, hm.ZBuf = true, m.ZBuf
	hm.SetMat(MatMetal)
	phQuad(hm, c, phBeastSpec{L: .62, legH: .28, girth: .13, head: phHeadHorse, mane: true, hooves: true, tail: 0,
		skin: hexc(0x7a5a3a), hair: hexc(0x2a2018), horn: hexc(0x3a3430), barding: c.PC.Mix(c.Main, .3)})
	hm.Transform(func(p V3) V3 { return p.Add(v3(.42, 0, 0)) })
	m.Parts = append(m.Parts, hm.Parts...)
	wf := WorldFrame()
	m.dtBegin(1, DtArmor)
	// bed and wheels
	m.BevelBox(axisFrame(v3(-.3, 0, .2)), .3, .14, .03, .008, wood, wood.Scale(1.05))
	for _, s := range []float64{-1, 1} {
		m.BevelBox(axisFrame(v3(-.3, s*.135, .27)), .3, .008, .05, .004, wood.Scale(.9), wood)
		for _, x := range []float64{-.5, -.1} {
			r := .11
			if x < -.3 {
				r = .13
			}
			m.Wheel(wf, v3(x, s*.18, r), r, .025, 14, wood.Scale(.8), iron)
			for q := 0; q < 8; q++ {
				a := float64(q) / 8 * 2 * math.Pi
				m.Rod(v3(x, s*.183, r), v3(x+r*.85*math.Cos(a), s*.183, r+r*.85*math.Sin(a)), .006, .006, 4, wood.Scale(.7))
			}
		}
		// shafts to the horse
		m.Rod(v3(-.02, s*.1, .22), v3(.42, s*.12, .3), .01, .008, 6, wood.Scale(.85))
	}
	// canvas hood over hoops
	m.dtBegin(1, DtOrganic)
	n := 10
	x0, x1 := -.56, -.06
	for i := 0; i < n; i++ {
		a0 := float64(i) / float64(n) * math.Pi
		a1 := float64(i+1) / float64(n) * math.Pi
		p := func(x, a float64) V3 { return v3(x, .14*math.Cos(a), .3+.17*math.Sin(a)) }
		for j := 0; j < 3; j++ {
			xa := x0 + (x1-x0)*float64(j)/3
			xb := x0 + (x1-x0)*float64(j+1)/3
			m.Face(canvas, p(xa, a0), p(xb, a0), p(xb, a1), p(xa, a1))
			m.Face(canvas.Scale(.92), p(xa, a1), p(xb, a1), p(xb, a0), p(xa, a0))
		}
	}
	m.dtBegin(2, DtArmor)
	for _, x := range []float64{x0, -.31, x1} {
		var prev V3
		for i := 0; i <= n; i++ {
			a := float64(i) / float64(n) * math.Pi
			q := v3(x, .145*math.Cos(a), .3+.175*math.Sin(a))
			if i > 0 {
				m.Rod(prev, q, .007, .007, 4, wood.Scale(.75))
			}
			prev = q
		}
	}
	// driver bench, lantern and cargo at the tail
	m.BevelBox(axisFrame(v3(.02, 0, .34)), .04, .12, .012, .004, wood.Scale(.9), wood)
	m.Rod(v3(-.04, .12, .3), v3(-.04, .12, .52), .005, .005, 5, iron)
	g0 := len(m.cur.F)
	dtBlobAt(m, v3(-.04, .12, .5), .018, .018, .024, 8, hexc(0xffc860))
	phGlowFrom(m, g0)
	for i, y := range []float64{-.07, .07} {
		m.Lathe(-.62, y, .23, .1, [][2]float64{{0, .04}, {.5, .048}, {1, .04}}, 10, wood.Scale(.95-.05*float64(i)), true)
		m.Torus(v3(-.62, y, .28), v3(0, 0, 1), .049, .004, 10, 4, iron)
	}
	m.BevelBox(axisFrame(v3(-.5, -.04, .36)), .05, .05, .04, .006, wood.Scale(1.1), wood)
	for _, s := range []float64{-1, 1} {
		m.Face(c.PC, v3(-.5, s*.1428, .35), v3(-.12, s*.1428, .35), v3(-.12, s*.1435, .41), v3(-.5, s*.1435, .41))
	}
}

// phRoleRegalia: caster foci and hero insignia on a humanoid rig.
func phRoleRegalia(m *Mesh, c *SFCtx, g *phRig, p phPal, r Role) {
	m.dtBegin(2, DtArmor)
	switch r {
	case RCaster:
		// orbiting focus stones around the off hand
		h := g.wr[1]
		g0 := len(m.cur.F)
		for i := 0; i < 5; i++ {
			a := float64(i)/5*2*math.Pi + 1.3*c.Atk
			q := h.Add(v3(.06*math.Cos(a), .06*math.Sin(a), .05+.02*math.Sin(2*a)))
			dtBlobAt(m, q, .011, .011, .014, 6, p.glow)
		}
		phGlowFrom(m, g0)
		// ground aura ring with rune marks and a large floating focus
		g0 = len(m.cur.F)
		m.Torus(v3(g.pelvis.X, g.pelvis.Y, .02), v3(0, 0, 1), .27, .008, 24, 3, p.glow)
		phGlowFrom(m, g0)
		for i := 0; i < 6; i++ {
			a := float64(i)/6*2*math.Pi + .4*c.Atk
			q := v3(g.pelvis.X+.3*math.Cos(a), g.pelvis.Y+.3*math.Sin(a), .012)
			t := v3(-math.Sin(a), math.Cos(a), 0).Mul(.025)
			m.Glow(p.glow, q.Sub(t), q.Add(t), q.Add(t).Add(v3(0, 0, .004)), q.Sub(t).Add(v3(0, 0, .004)))
		}
		g0 = len(m.cur.F)
		dtBlobAt(m, h.Add(v3(.02, 0, .13)), .035, .035, .035, 10, p.glow)
		phGlowFrom(m, g0)
		m.Torus(h.Add(v3(.02, 0, .13)), v3(.3, 0, 1).Norm(), .055, .004, 14, 3, p.trim)
		// book at the belt and amulet
		bk := g.pelvis.Add(v3(.02, -.09*g.bulk, .04))
		m.BevelBox(axisFrame(bk), .025, .012, .032, .004, hexc(0x5a2a1a), p.trim)
		m.Torus(g.chest.Add(v3(.075*g.bulk, 0, .02)), v3(1, 0, 0), .014, .003, 10, 4, p.trim)
		dtBlobAt(m, g.chest.Add(v3(.078*g.bulk, 0, .02)), .006, .009, .009, 6, p.glow)
	case RHero:
		// chest medallion, shoulder cords and belt pouches
		mc := g.chest.Add(v3(.085*g.bulk, 0, .03))
		m.Torus(mc, v3(1, 0, 0), .022, .005, 12, 4, p.trim)
		m.LatheAxis(mc, v3(1, 0, 0), .006, [][2]float64{{0, .019}, {1, .015}}, 12, p.trim.Scale(.85), true)
		for _, s := range []int{0, 1} {
			sh := g.sh[s]
			m.Torus(sh.Add(v3(0, 0, .015)), v3(0, 0, 1), .045*g.bulk, .006, 12, 4, p.trim)
			m.Rod(sh.Add(v3(.03, 0, -.01)), mc, .004, .004, 5, p.trim)
		}
		// back banner on a pole, top level with the head
		top := g.head.Z + g.headR*.9
		pb := g.chest.Add(v3(-.09*g.bulk, -.03, -.05))
		pt := v3(pb.X-.02, pb.Y, top)
		m.Rod(pb, pt, .008, .006, 6, p.leather.Scale(.8))
		m.Tube(pt.Add(v3(0, -.12, -.02)), pt.Add(v3(0, .005, -.02)), .006, 6, p.trim)
		fl := []V3{pt.Add(v3(-.002, -.12, -.025)), pt.Add(v3(-.002, -.005, -.025)), pt.Add(v3(-.002, -.005, -.3)), pt.Add(v3(-.01, -.065, -.25)), pt.Add(v3(-.002, -.12, -.3))}
		m.Face(p.pc, fl...)
		m.Face(p.pc.Scale(.85), fl[4], fl[3], fl[2], fl[1], fl[0])
		dtBlobAt(m, pt.Add(v3(0, 0, .015)), .014, .014, .018, 6, p.trim)
		for _, s := range []float64{-1, 1} {
			pp := g.pelvis.Add(v3(.03, s*.08*g.bulk, .05))
			m.BevelBox(axisFrame(pp), .018, .012, .022, .004, p.leather, p.leather)
			m.Stud(pp.Add(v3(.019, 0, .01)), v3(1, 0, 0), .005, .004, p.trim)
		}
	}
}

// phBike: armoured assault bike with a seated rider for SF mounted troops.
func phBike(m *Mesh, c *SFCtx, u publicUniform, k phMachine, st phStyle) {
	wf := WorldFrame()
	dk := k.dark
	m.dtBegin(1, DtArmor)
	for _, x := range []float64{-.3, .3} {
		m.Wheel(wf, v3(x, 0, .13), .13, .06, 16, hexc(0x24221e), k.metal)
		phArcBand(m, x, 0, .13, .145, .165, .35, math.Pi-.2, .08, 10, k.armor)
	}
	body := dtLoft(m, []V3{v3(-.3, 0, .3), v3(-.02, 0, .3), v3(.24, 0, .36)}, V3{0, 0, 1}, []DtK{
		{T: 0, W: .04, F: .03, B: .03, Sq: .4}, {T: .3, W: .07, F: .05, B: .06, Sq: .5}, {T: .7, W: .09, F: .07, B: .07, Sq: .5}, {T: 1, W: .05, F: .05, B: .05, Sq: .4}}, 14, 10, k.body)
	m.dtBegin(2, DtArmor)
	dtShell(m, body, .55, .95, DtFront-1.4, DtFront+1.4, 3, 8, .004, .012, .3, k.armor, k.trim)
	// engine block and exhausts
	phBox(m, v3(-.02, 0, .21), .09, .06, .05, dk, k.metal)
	for i := 0; i < 3; i++ {
		m.Groove(v3(-.08+.05*float64(i), -.061, .18), v3(-.08+.05*float64(i), -.061, .25), v3(0, -1, 0), .008, k.metal)
	}
	for _, s := range []float64{-1, 1} {
		m.Tube(v3(.02, s*.06, .17), v3(-.36, s*.08, .22), .016, 10, k.metal.Scale(.8))
		m.Lathe(-.36, s*.08, .2, .04, [][2]float64{{0, .02}, {1, .022}}, 10, dk, false)
		// front fork
		m.Tube(v3(.3, s*.04, .13), v3(.24, s*.04, .44), .012, 8, k.metal)
		// side armour and guns
		m.BevelBox(Frame{v3(.12, s*.085, .32), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .1, .006, .04, .004, k.armor, k.trim)
		m.Tube(v3(.15, s*.1, .27), v3(.38-.03*c.Atk, s*.1, .28), .009, 8, k.metal.Scale(.6))
		m.Glow(hexc(0xff4030), v3(-.31, s*.03, .32), v3(-.31, s*.05, .32), v3(-.31, s*.05, .34), v3(-.31, s*.03, .34))
	}
	if k.steam {
		m.Lathe(-.12, 0, .3, .12, [][2]float64{{0, .03}, {.8, .028}, {1, .04}}, 12, k.trim, true)
	}
	// handlebars, fairing and headlight
	m.Tube(v3(.24, -.13, .46), v3(.24, .13, .46), .009, 8, dk)
	for _, s := range []float64{-1, 1} {
		m.Tube(v3(.24, s*.13, .46), v3(.24, s*.16, .46), .013, 8, hexc(0x24221e))
	}
	dtBlobAt(m, v3(.29, 0, .42), .06, .08, .05, 12, k.armor)
	m.LatheAxis(v3(.33, 0, .41), v3(1, 0, 0), .03, [][2]float64{{0, .025}, {.7, .03}, {1, .028}}, 12, dk, true)
	m.Glow(hexc(0xfff0b0), v3(.361, -.02, .395), v3(.361, .02, .395), v3(.361, .02, .425), v3(.361, -.02, .425))
	m.Glow(hexc(0x9ad0ff).Mix(k.glow, .3), v3(.27, -.05, .49), v3(.27, .05, .49), v3(.22, .05, .55), v3(.22, -.05, .55))
	// saddle and pannier
	dtBlobAt(m, v3(-.1, 0, .37), .1, .06, .025, 10, hexc(0x2a2420))
	phBox(m, v3(-.24, 0, .36), .05, .07, .03, k.trim.Mix(k.body, .5), k.body)
	m.Rod(v3(-.28, .06, .38), v3(-.32, .07, .62), .004, .0015, 5, dk)
	phRiderOn(m, c, u, st, RMounted, v3(-.06, 0, .39), .55)
}

// phGlowFrom marks every face added to the current part since index n0 as glowing.
func phGlowFrom(m *Mesh, n0 int) {
	for i := n0; i < len(m.cur.F); i++ {
		m.cur.F[i].Glow = true
	}
}
