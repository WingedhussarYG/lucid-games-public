package main

import "math"

type publicUniform struct{ cloth, shell, trim, dark RGB }

func publicUniformFor(c *SFCtx, p publicArtProfile) publicUniform {
	shell := []uint32{0xbca78d, 0xc1b5a2, 0xa79473, 0x9eaaaf, 0x984b35, 0x717459, 0x615765, 0xc0ad88, 0xa28258, 0x674a50, 0x788776, 0x536d73, 0xa78157, 0xb8b2a6, 0xb88a3c}[p.culture]
	pcol := hexc(shell)
	return publicUniform{c.Main.Mix(pcol, .42), pcol.Mix(c.Sec, .24), c.PC.Mix(c.Acc, .38), pcol.Scale(.40)}
}

func publicUnitModel(m *Mesh, c *SFCtx) {
	if publicSernia(c.U) { // 세르니아 연방: cephalopods drawn in code, in the old model's bounds (m760_public_sernia.go)
		serniaDraw(m, c)
		return
	}
	publicUnitModelStd(m, c)
}

func publicUnitModelStd(m *Mesh, c *SFCtx) {
	m.ZBuf = true
	r := RTrooper
	h := 1.
	if c.U != nil {
		r = c.U.Role
		if c.U.H > 0 {
			h = c.U.H
		}
		if span := publicSummonSpan(c.U); span > 0 && publicSummonCreature(c.U) {
			h *= span / publicSummonFrames[c.U.Key].tall // sfUnitMesh scales the height, not the longest side
		}
	}
	p := publicStyle(c.F)

	if c.U != nil {
		variant := pubKeySeed(c.U.Key)
		p.pattern += int(variant%97) + 2*c.Tier
	}
	u := publicUniformFor(c, p)
	fantasy := c.F != nil && v22FantasyFaction(c.F)
	if creature := publicSummonCreature(c.U); creature || sfLandTrader(c.U) {
		if creature {
			publicSummonModel(m, c)
		} else {
			publicHoverTrader(m, c, p, u, fantasy)
		}
		if !creature {
			h *= tradeBodyFit
		}
		lo, hi := meshBounds(m)
		if creature && c.U.Key == "azuredragon" {
			// flapping wings change the bounds every frame: size by the resting pose so the
			// dragon does not pulse (m731_public_summon_creatures.go)
			lo, hi = publicSummonRestBounds(c)
		}
		if span := math.Max(hi.Z-lo.Z, math.Max(hi.X-lo.X, hi.Y-lo.Y)); span > 0 {
			m.Transform(func(a V3) V3 { return v3(a.X*h/span, a.Y*h/span, (a.Z-lo.Z)*h/span) })
		}
		return
	}
	hd := publicHDModel(m, c, p, u, r)
	fleet := !hd && c.F == sfCheatFac && publicChronicaFleet(m, c)
	if !hd && !fleet && !publicChassisModel(m, c, p, u) && !publicOriusMounted(m, c) && !publicSeonhwanModel(m, c, u, r) {
		switch {
		case r >= RFighter && r <= RCapital || r == RDetector || c.U != nil && (c.U.Fly || c.U.U != nil && c.U.U.Fly):
			if p.culture == publicHive || p.culture == publicSpire && fantasy {
				publicCreature(m, c, p, u, r, true)
			} else {
				publicVessel(m, c, p, u, r, fantasy, true)
			}
		case r >= RNavalLight && r <= RFisher || r == RTrader && c.U != nil && c.U.Bld == BDock:
			publicVessel(m, c, p, u, r, fantasy, false)
		case p.culture == publicHive || r == RBeast || r == RHerd || fantasy && (r == RMounted || r == RScout):
			publicCreature(m, c, p, u, r, false)
		case r == RWalker || p.culture == publicMachine && (r == RSuper || r == RAssault) || p.culture == publicJoseon && (r == RTank || r == RSuper || r == RAssault):
			publicWalker(m, c, p, u, r)
		case r >= RLightVeh && r <= RMobileAA || r == RHarvester || r == RTrader || r == RScout || r == RMounted:
			publicVehicle(m, c, p, u, r, fantasy)
		default:
			publicPerson(m, c, p, u, r, fantasy)
		}
	}
	lo, hi := meshBounds(m)
	span := math.Max(hi.Z-lo.Z, math.Max(hi.X-lo.X, hi.Y-lo.Y))
	if span > 0 {
		m.Transform(func(a V3) V3 { return v3(a.X*h/span, a.Y*h/span, (a.Z-lo.Z)*h/span) })
	}
}

func publicPerson(m *Mesh, c *SFCtx, p publicArtProfile, u publicUniform, r Role, fantasy bool) {
	shoulder := .16 + .009*float64(p.pattern%6)
	if r == RHeavyInf || r == RLeader || r == RElite {
		shoulder += .045
	}
	for _, s := range []float64{-1, 1} {
		hip := v3(0, .10*s, .48)
		knee := v3(.055+.10*s*c.Walk, .10*s, .27)
		heel := v3(-.04+.15*s*c.Walk, .10*s, .06)
		publicBeam(m, hip, knee, .088, .065, u.cloth)
		publicBeam(m, knee, heel, .065, .050, u.shell)
		m.Box(heel.X-.045, heel.Y-.053, .012, heel.X+.105, heel.Y+.053, .076, u.dark, u.shell)
		hand := v3(.16+.11*c.Atk-.055*s*c.Walk, (shoulder-.03)*s, .52)
		if r == RMelee || r == RDuelist || r == RCaster {
			hand.Z += .12 * c.Atk
		}
		elbow := v3(-.023, (shoulder+.041)*s, .60)
		publicBeam(m, v3(0, shoulder*s, .75), elbow, .078, .063, u.shell)
		publicBeam(m, elbow, hand, .056, .046, u.cloth)
	}
	m.Frustum(0, 0, .44, .28, .12, shoulder, 7, u.cloth)
	m.Frustum(0, 0, .64, .14, shoulder+.012, shoulder-.015, 6, u.shell)
	m.Ellipsoid(v3(.015, 0, .79), v3(.02, 0, .98), .099, 8, u.cloth)
	m.Frustum(.018, 0, .895, .075, .110, .073, 7, u.shell)
	if c.F != nil && c.F.Key == "fhb_orius" {
		publicOriusWarrior(m, c, u, r, shoulder)
		return
	}
	culture := p.culture
	if c.F != nil && c.F.Key == "fhb_seonhwan" {
		publicSeonhwanDress(m, c, u, r, shoulder)
		if r == RMelee || r == RElite || r == RLeader || r == RHero {
			return
		}
		culture = -1
	}
	switch culture {
	case publicVampire:
		publicFin(m, v3(-.09, -shoulder, .74), v3(-.18, -.23, .17), v3(-.18, .23, .17), .02, u.dark)
		publicFin(m, v3(-.09, -shoulder, .74), v3(-.18, .23, .17), v3(-.09, shoulder, .74), .02, u.dark)
		for _, s := range []float64{-1, 1} {
			publicFin(m, v3(-.12, .13*s, .75), v3(-.10, .16*s, .90), v3(.024, .092*s, .77), .015, u.trim)
		}
	case publicSpire:
		for _, s := range []float64{-1, 1} {
			a := v3(-.025, .074*s, .94)
			b := v3(-.06, .16*s, .99)
			publicBeam(m, a, b, .045, .029, u.shell)
			publicBeam(m, b, v3(.012, .165*s, 1.10), .029, .004, u.trim)
		}
	case publicGarden, publicJoseon, publicSteppe:
		m.Frustum(.024, 0, .916, .042, .166, .105, 9, u.dark)
		m.Cone(.02, 0, .956, .068, .097, 8, u.shell)
	case publicMachine:
		m.Box(-.10, -.10, .81, .12, .10, .96, u.dark, u.shell)
		m.Box(.115, -.09, .878, .125, .09, .909, u.trim, u.trim)
	case publicCourt, publicCanopy:
		publicFin(m, v3(-.07, .015, .89), v3(-.18, .016, 1.08), v3(.05, 0, .965), .02, u.trim)
	case publicTundra:
		fur := hexc(0xd8d2c4)
		m.Frustum(0, 0, .66, .13, shoulder+.07, shoulder-.02, 8, fur)
		m.Frustum(.01, 0, .90, .10, .118, .09, 8, fur.Scale(.92))
		m.Ellipsoid(v3(-.02, 0, .99), v3(-.06, 0, 1.03), .07, 7, fur)
		for _, s := range []float64{-1, 1} {
			publicBeam(m, v3(.03, .10*s, .98), v3(.05, .17*s, 1.06), .022, .008, hexc(0xe0d6b8))
			m.Sphere(.105, .06*s, .60, .016, 4, hexc(0x5ab8e8))
		}
		for i := -2; i <= 2; i++ {
			m.Sphere(.11, .035*float64(i), .72-.006*float64(i*i), .014, 4, hexc(0xe0d6b8))
		}
	case -1:
	case publicKiln:
		m.Frustum(0, shoulder, .71, .11, .093, .063, 5, u.dark)
		m.Cone(0, shoulder, .82, .08, .048, 5, u.shell)
	default:
		m.Box(-.15, -.10, .49, -.08, .10, .72, u.dark, u.cloth)
	}

	hand := v3(.17+.11*c.Atk, -shoulder+.03, .55)
	switch r {
	case RSuicide:
		for _, y := range []float64{-.074, .074} {
			m.Cylinder(-.13, y, .46, .22, .053, 7, u.shell)
			m.Frustum(-.13, y, .65, .05, .054, .038, 7, u.trim)
		}
	case RWorker:
		publicBeam(m, hand, v3(.29, -.12, .87), .022, .021, u.dark)
		m.Box(.21, -.15, .84, .37, -.10, .90, u.shell, u.shell)
	case RMedic:
		m.Box(.13, .08, .32, .29, .22, .51, u.cloth, u.trim)
		m.Frustum(.2, .15, .51, .05, .047, .047, 6, u.trim)
	case RCaster, RDuelist:
		publicBeam(m, v3(.21, -.15, .08), v3(.24, -.16, 1.08+c.Atk*.11), .018, .022, u.shell)
		m.Frustum(.24, -.16, 1.08+c.Atk*.11, .07, .06, .02, 6, u.trim)
	case RMelee, RHero, RLeader:
		publicFin(m, hand, hand.Add(v3(.18, 0, .49)), hand.Add(v3(.082, -.028, .10)), .019, u.shell)
		m.Frustum(.06, shoulder, .46, .21, .074, .10, 5, u.trim)
	case RHeavyInf, RAntiArmor, RAntiAir:
		publicBeam(m, v3(-.14, -.14, .76), v3(.43+.07*c.Atk, -.14, .80), .066, .056, u.dark)
	case RSniper:
		publicBeam(m, v3(-.07, -.12, .69), v3(.66, -.12, .72), .035, .017, u.dark)
		m.Box(.12, -.15, .72, .21, -.10, .77, u.shell, u.shell)
	default:
		if fantasy {
			a := v3(.26, -.15, .72)
			publicBeam(m, a, v3(.14, -.15, .96), .021, .012, u.shell)
			publicBeam(m, a, v3(.13, -.15, .45), .021, .012, u.shell)
			publicBeam(m, v3(.14, -.15, .96), v3(.13, -.15, .45), .006, .006, u.trim)
		} else {
			publicBeam(m, v3(.04, -.14, .62), v3(.41+.045*c.Atk, -.14, .64), .047, .026, u.dark)
			m.Box(.13, -.17, .56, .21, -.11, .67, u.shell, u.shell)
		}
	}
}

func publicCreature(m *Mesh, c *SFCtx, p publicArtProfile, u publicUniform, r Role, winged bool) {
	n := 2
	if p.culture == publicHive {
		n = 3 + p.pattern%2
	}
	bulk := .25 + .025*float64((p.pattern+int(r))%5)
	publicHull(m, []float64{-.62, -.38, .07, .37, .56}, []float64{.04, bulk * 1.6, bulk * 1.8, bulk, .10}, []float64{.06, .30, .38, .25, .11}, 0, .50, u.cloth)
	m.Ellipsoid(v3(.31, 0, .52), v3(.63, 0, .61), .125, 7, u.shell)
	for i := 0; i < n; i++ {
		x := -.33 + .63*float64(i)/float64(n-1)
		for _, s := range []float64{-1, 1} {
			stride := .075 * s * c.Walk
			if i%2 == 0 {
				stride = -stride
			}
			a, b, d := v3(x, .12*s, .48), v3(x-.07+stride, (bulk+.09)*s, .32), v3(x+.09+stride*2, (bulk+.05)*s, .035)
			publicBeam(m, a, b, .076, .058, u.shell)
			publicBeam(m, b, d, .054, .024, u.cloth)
			if winged {
				publicFin(m, a, v3(x-.23, (.69+.07*float64(i%2))*s, .58+.08*c.Walk), v3(x+.26, .26*s, .55), .026, u.shell)
			}
		}
	}
	for i := 0; i < 2+p.pattern%4; i++ {
		x := -.35 + .13*float64(i)
		m.Cone(x, 0, .62, .105+.04*float64(i%2), .061, 5, u.trim)
	}
	if r == RMounted || r == RScout {
		m.Frustum(0, 0, .62, .23, .09, .11, 7, u.cloth)
		m.Cone(0, 0, .86, .13, .08, 7, u.shell)
	}
	if r != RHerd && r != RWorker {
		for _, s := range []float64{-1, 1} {
			publicBeam(m, v3(.48, .085*s, .57), v3(.71+.11*c.Atk, .13*s, .50), .044, .004, u.shell)
		}
	}
}

func publicWalker(m *Mesh, c *SFCtx, p publicArtProfile, u publicUniform, r Role) {
	wide := .24 + .018*float64(p.pattern%4)
	for _, s := range []float64{-1, 1} {
		foot := v3(.14*c.Walk*s, wide*s, .065)
		knee := v3(.14+.09*c.Walk*s, wide*s, .43)
		hip := v3(-.02, .15*s, .71)
		m.Box(foot.X-.11, foot.Y-.078, 0, foot.X+.19, foot.Y+.078, .11, u.dark, u.shell)
		publicBeam(m, foot, knee, .081, .098, u.shell)
		publicBeam(m, knee, hip, .11, .092, u.cloth)
		elbow := v3(-.03, (wide+.12)*s, .79)
		publicBeam(m, v3(0, wide*s, .99), elbow, .10, .086, u.shell)
		publicBeam(m, elbow, v3(.32+.09*c.Atk, (wide+.12)*s, .82), .079, .046, u.dark)
	}
	m.Frustum(0, 0, .65, .32, .18, wide+.03, 6, u.cloth)
	m.Frustum(0, 0, .97, .10, wide+.04, .16, 6, u.shell)
	m.Box(-.11, -.12, 1.06, .13, .12, 1.18, u.dark, u.shell)
	if p.culture == publicJoseon {
		m.CurvedHip(-.19, -.22, .18, .22, 1.17, .12, .035, u.shell)
		for _, s := range []float64{-1, 1} {
			publicFin(m, v3(.16, .13*s, .96), v3(-.31, .45*s, 1.18+.11*c.Walk), v3(-.24, .12*s, .98), .038, u.trim)
		}
	} else {
		m.Cylinder(-.03, 0, 1.17, .08, .073, 7, u.trim)
	}
	if p.culture == publicJoseon && r == RSuper {
		for _, s := range []float64{-1, 1} {
			a, b := v3(-.06, .15*s, .99), v3(-.31, .39*s, .89+.09*c.Atk)
			publicBeam(m, a, b, .065, .06, u.shell)
			publicBeam(m, b, v3(-.33, .39*s, .63+.28*c.Atk), .06, .039, u.dark)
		}
	}
	if r == RSuper || r == RAssault {
		m.Box(-.27, -.17, .83, -.11, .17, 1.13, u.dark, u.cloth)
	}
}

func publicVehicle(m *Mesh, c *SFCtx, p publicArtProfile, u publicUniform, r Role, fantasy bool) {
	w := .54 + .030*float64(p.pattern%5)
	count := 3
	if r == RTank || r == RAssault || r == RSuper {
		count = 5
	}
	publicHull(m, []float64{-.59, -.46, .31, .57}, []float64{w * .7, w, w, w * .63}, []float64{.21, .32, .32, .17}, 0, .29, u.cloth)
	for _, s := range []float64{-1, 1} {
		for i := 0; i < count; i++ {
			x := -.41 + .82*float64(i)/float64(count-1)
			publicBeam(m, v3(x, (w/2-.075)*s, .15), v3(x, (w/2+.047)*s, .15), .126, .126, u.dark)
			publicBeam(m, v3(x, (w/2+.044)*s, .15), v3(x, (w/2+.057)*s, .15), .063, .063, u.shell)
		}
		if count == 5 {
			m.Box(-.54, w*s/2-.07, .23, .50, w*s/2+.07, .31, u.shell, u.cloth)
		}
	}
	if r == RTrader {
		m.Box(-.49, -.21, .38, .12, .21, .57, u.shell, u.cloth)
		for _, x := range []float64{-.42, -.24, -.06} {
			m.Box(x, -.215, .39, x+.027, .215, .59, u.dark, u.trim)
		}
		return
	}
	if r == RScout || r == RMounted {
		m.Ellipsoid(v3(-.03, 0, .43), v3(.02, 0, .69), .094, 7, u.cloth)
		m.Frustum(.02, 0, .68, .12, .075, .07, 7, u.shell)
		for _, s := range []float64{-1, 1} {
			publicBeam(m, v3(-.01, .085*s, .61), v3(.18, .12*s, .50), .031, .024, u.cloth)
		}
		return
	}
	if r == RHarvester {
		m.Box(-.49, -.23, .32, .09, .23, .56, u.shell, u.cloth)
		publicBeam(m, v3(.28, 0, .37), v3(.69, 0, .19), .091, .13, u.dark)
		return
	}
	if fantasy {
		m.Box(-.21, -.12, .42, .18, .12, .61, u.cloth, u.shell)
		publicBeam(m, v3(-.31, 0, .79), v3(.49, 0, .43+.15*c.Atk), .04, .025, u.dark)
		publicBeam(m, v3(-.22, -.25, .74), v3(-.22, .25, .74), .024, .024, u.shell)
		return
	}
	m.Frustum(-.06, 0, .42, .15, w*.38, w*.31, 7, u.shell)
	if r == RMobileAA {
		for _, s := range []float64{-1, 1} {
			publicBeam(m, v3(-.07, .13*s, .52), v3(.34, .13*s, .77), .046, .04, u.dark)
		}
	} else {
		leng := .57
		if r == RArtillery {
			leng = .82
		}
		publicBeam(m, v3(.02, 0, .51), v3(leng-.045*c.Atk, 0, .55+.12*c.Atk), .054, .033, u.dark)
	}
}

func publicVessel(m *Mesh, c *SFCtx, p publicArtProfile, u publicUniform, r Role, fantasy, air bool) {
	if fantasy && air {
		publicCreature(m, c, p, u, r, true)
		return
	}
	w := .39 + .024*float64((int(r)+p.pattern)%6)
	publicHull(m, []float64{-.77, -.51, .28, .80}, []float64{w * .36, w, w * .80, .024}, []float64{.11, .29, .25, .031}, 0, .22, u.cloth)
	if !air {
		m.Box(-.36, -w*.22, .31, .02, w*.22, .43, u.shell, u.cloth)
		if fantasy || r == RFisher || r == RTrader {
			publicBeam(m, v3(-.13, 0, .37), v3(-.13, 0, .89), .029, .015, u.dark)
			publicFin(m, v3(-.13, 0, .85), v3(.34, 0, .48), v3(-.13, 0, .46), .012, u.trim)
		} else {
			m.Frustum(-.17, 0, .43, .21, .10, .067, 7, u.shell)
			publicBeam(m, v3(.33, 0, .32), v3(.58, 0, .38+.06*c.Atk), .038, .02, u.dark)
		}
		return
	}
	span := .62
	if r == RBomber || r == RAirTrans {
		span = .81
	}
	for _, s := range []float64{-1, 1} {
		publicFin(m, v3(.37, .085*s, .25), v3(-.45, span*s, .24), v3(-.30, .12*s, .27), .033, u.shell)
		publicFin(m, v3(-.43, .09*s, .25), v3(-.74, .28*s, .49), v3(-.22, .09*s, .30), .018, u.trim)
		if r == RAirTrans || r == RCapital {
			publicHull(m, []float64{-.64, -.4, .29}, []float64{.12, .22, .086}, []float64{.12, .22, .12}, .31*s, .23, u.cloth)
		}
	}
	if r == RDetector {
		m.Cylinder(-.21, 0, .32, .17, .042, 7, u.dark)
		m.Frustum(-.21, 0, .48, .055, .16, .13, 9, u.shell)
	}
	m.Ellipsoid(v3(.22, 0, .32), v3(.45, 0, .30), .078, 7, u.dark)
	if r == RGunship && p.culture == publicOutpost {
		a := float64(c.Frame) * .86
		publicBeam(m, v3(-.08, 0, .33), v3(-.08, 0, .55), .028, .022, u.dark)
		for i := 0; i < 4; i++ {
			t := a + float64(i)*math.Pi/2
			end := v3(-.08+.68*math.Cos(t), .68*math.Sin(t), .55)
			publicFin(m, v3(-.08, 0, .55), end, end.Add(v3(-.042, -.042, 0)), .012, u.dark)
		}
	}
}
