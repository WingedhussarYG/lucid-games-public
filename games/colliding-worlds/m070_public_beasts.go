package main

import "math"

type publicDinoKind int

const (
	publicRaptor publicDinoKind = iota
	publicTheropod
	publicCeratops
	publicStego
	publicSauropod
)

type publicDinoPaint struct{ skin, belly, armor, dark, accent RGB }

type publicSeat struct {
	at    V3
	scale float64
}

func publicDinoLeg(m *Mesh, hip, knee, foot V3, r float64, skin, dark RGB) {
	m.Rod(hip, knee, r, r*.72, 7, skin)
	m.Rod(knee, foot, r*.72, r*.52, 6, skin)
	m.Ellipsoid(foot, v3(foot.X+r*1.25, foot.Y, foot.Z), r*.55, 6, dark)
}

// publicDino draws a dinosaur facing +X and returns the saddle point on its back.
func publicDino(m *Mesh, c *SFCtx, kind publicDinoKind, pt publicDinoPaint) publicSeat {
	if phOn {
		return phDino(m, c, kind, pt)
	}
	w := c.Walk
	switch kind {
	case publicRaptor, publicTheropod:
		big := kind == publicTheropod
		s := 1.
		if big {
			s = 1.25
		}
		m.Ellipsoid(v3(-.26*s, 0, .56*s), v3(.24*s, 0, .64*s), .14*s, 9, pt.skin)
		m.Ellipsoid(v3(-.16*s, 0, .50*s), v3(.18*s, 0, .55*s), .10*s, 8, pt.belly)
		neckTop := v3(.40*s, 0, .86*s)
		m.Rod(v3(.20*s, 0, .66*s), neckTop, .085*s, .06*s, 7, pt.skin)
		head := .17
		if big {
			head = .26
		}
		m.Ellipsoid(neckTop.Add(v3(-.02, 0, .02)), neckTop.Add(v3(head*s, 0, -.02*s)), .075*s*(1+.3*b2f(big)), 8, pt.skin)
		m.Ellipsoid(neckTop.Add(v3(.03*s, 0, -.05*s)), neckTop.Add(v3((head-.02)*s, 0, -.07*s)), .045*s*(1+.4*b2f(big)), 7, pt.belly)
		for _, sd := range []float64{-1, 1} {
			m.Sphere(neckTop.X+.06*s, sd*.05*s, neckTop.Z+.035*s, .016*s, 4, pt.dark)
		}
		m.Rod(v3(-.24*s, 0, .58*s), v3(-.58*s, .05*w, .52*s), .10*s, .05*s, 7, pt.skin)
		m.Rod(v3(-.58*s, .05*w, .52*s), v3(-.82*s, .10*w, .55*s), .05*s, .01, 6, pt.skin)
		for _, sd := range []float64{-1, 1} {
			step := sd * w * .12 * s
			publicDinoLeg(m, v3(-.04*s, sd*.10*s, .55*s), v3(.06*s+step, sd*.13*s, .32*s), v3(-.05*s-step, sd*.12*s, .05*s), .085*s, pt.skin, pt.dark)
			arm := .05
			if big {
				arm = .035
			}
			m.Rod(v3(.22*s, sd*.07*s, .60*s), v3(.32*s, sd*.09*s, .50*s), arm*s, arm*.6*s, 5, pt.skin)
		}
		if !big {
			for i := 0; i < 4; i++ {
				x := (-.2 + .12*float64(i)) * s
				m.Cone(x, 0, .68*s, .07, .03, 4, pt.accent)
			}
		}
		return publicSeat{v3(-.02*s, 0, .70*s), s}
	case publicCeratops, publicStego:
		stego := kind == publicStego
		m.Ellipsoid(v3(-.46, 0, .50), v3(.34, 0, .52), .27, 10, pt.skin)
		m.Ellipsoid(v3(-.36, 0, .38), v3(.26, 0, .40), .19, 9, pt.belly)
		for i, x := range []float64{-.30, .22} {
			for _, sd := range []float64{-1, 1} {
				step := sd * w * .09 * (1 - 2*float64(i))
				hip := v3(x, sd*.17, .42)
				foot := v3(x+step, sd*.20, .04)
				m.Rod(hip, v3(x+.02-step*.4, sd*.20, .22), .095, .08, 7, pt.skin)
				m.Rod(v3(x+.02-step*.4, sd*.20, .22), foot, .08, .075, 7, pt.skin)
				m.Cylinder(foot.X, foot.Y, 0, .05, .085, 7, pt.dark)
			}
		}
		m.Rod(v3(-.44, 0, .50), v3(-.86, .06*w, .34), .13, .03, 7, pt.skin)
		if stego {
			m.Rod(v3(.30, 0, .44), v3(.52, 0, .30), .10, .07, 7, pt.skin)
			m.Ellipsoid(v3(.50, 0, .30), v3(.66, 0, .26), .07, 7, pt.skin)
			for i := 0; i < 7; i++ {
				x := -.58 + .16*float64(i)
				hgt := .16 + .09*math.Sin(float64(i)/6*math.Pi)
				z := .70 - .30*math.Pow((x+.06)/.7, 2)
				sd := float64(1 - 2*(i%2))
				publicFin(m, v3(x-.07, .03*sd, z), v3(x+.01, .05*sd, z+hgt), v3(x+.08, .03*sd, z), .02, pt.accent)
			}
			for _, sd := range []float64{-1, 1} {
				m.Rod(v3(-.80, .02*sd, .37), v3(-.88, .17*sd, .47), .025, .004, 5, pt.belly)
				m.Rod(v3(-.72, .03*sd, .40), v3(-.78, .19*sd, .52), .025, .004, 5, pt.belly)
			}
			return publicSeat{v3(-.04, 0, .74), 1}
		}
		head := v3(.48, 0, .46)
		m.Ellipsoid(v3(.28, 0, .50), head.Add(v3(.22, 0, -.06)), .15, 9, pt.skin)
		m.Ellipsoid(head.Add(v3(.10, 0, -.10)), head.Add(v3(.28, 0, -.15)), .07, 7, pt.belly)
		for i := 0; i < 7; i++ {
			a := -math.Pi*.55 + float64(i)/6*math.Pi*1.1
			o := v3(.33, math.Sin(a)*.36, .55+math.Cos(a)*.30)
			nxt := v3(.33, math.Sin(a+math.Pi*1.1/6)*.36, .55+math.Cos(a+math.Pi*1.1/6)*.30)
			publicFin(m, v3(.38, 0, .52), o, nxt, .02, pt.accent)
			m.Sphere(o.X-.01, o.Y, o.Z, .025, 4, pt.dark)
		}
		for _, sd := range []float64{-1, 1} {
			m.Rod(v3(.46, .08*sd, .58), v3(.78, .13*sd, .74), .04, .006, 6, pt.belly)
		}
		m.Rod(head.Add(v3(.20, 0, -.02)), head.Add(v3(.30, 0, .12)), .035, .005, 5, pt.belly)
		return publicSeat{v3(-.10, 0, .76), 1}
	default:
		m.Ellipsoid(v3(-.48, 0, .62), v3(.40, 0, .66), .34, 11, pt.skin)
		m.Ellipsoid(v3(-.38, 0, .46), v3(.30, 0, .48), .25, 9, pt.belly)
		neck := []V3{v3(.36, 0, .74), v3(.62, 0, 1.02), v3(.80, .03*w, 1.32), v3(.92, .05*w, 1.55)}
		m.TubePath(neck, .14, .06, 8, pt.skin)
		m.Ellipsoid(neck[3].Add(v3(-.03, 0, .02)), neck[3].Add(v3(.17, 0, -.02)), .065, 7, pt.skin)
		m.TubePath([]V3{v3(-.46, 0, .64), v3(-.82, .08*w, .52), v3(-1.12, .16*w, .40), v3(-1.32, .22*w, .36)}, .15, .02, 7, pt.skin)
		for i, x := range []float64{-.32, .24} {
			for _, sd := range []float64{-1, 1} {
				step := sd * w * .07 * (1 - 2*float64(i))
				m.Rod(v3(x, sd*.22, .52), v3(x+step, sd*.24, .02), .12, .11, 8, pt.skin)
				m.Cylinder(x+step, sd*.24, 0, .05, .12, 8, pt.dark)
			}
		}
		return publicSeat{v3(-.08, 0, .96), 1.25}
	}
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// publicRider seats a small armoured figure; style: 0 Kakaruku pilot, 1 Orius warrior, 2 Seonhwan rider.
func publicRider(m *Mesh, c *SFCtx, seat publicSeat, style int, body, trim, dark RGB, weapon int) {
	if phOn {
		st := []phStyle{phHan, phMeso, phHan}[style%3]
		r := RMounted
		if weapon == 3 {
			r = RTrooper
		}
		p := publicStyle(c.F)
		phRiderOn(m, c, publicUniformFor(c, p), st, r, seat.at, .55*seat.scale)
		return
	}
	s := seat.scale * .9
	o := seat.at
	P := func(x, y, z float64) V3 { return o.Add(v3(x*s, y*s, z*s)) }
	m.Box(o.X-.10*s, o.Y-.11*s, o.Z-.02*s, o.X+.10*s, o.Y+.11*s, o.Z+.04*s, dark, trim)
	for _, sd := range []float64{-1, 1} {
		m.Rod(P(0, .07*sd, .05), P(.08, .14*sd, -.10), .035*s, .028*s, 5, body)
	}
	m.Rod(P(0, 0, .04), P(.02, 0, .30), .075*s, .062*s, 7, body)
	m.Sphere(o.X+.03*s, o.Y, o.Z+.36*s, .052*s, 6, body.Mix(hexc(0xc89a74), .5))
	switch style {
	case 1:
		m.Frustum(o.X+.03*s, o.Y, o.Z+.37*s, .05*s, .062*s, .055*s, 7, trim)
		for i := -3; i <= 3; i++ {
			a := float64(i) * .28
			col := []RGB{hexc(0x2f9a6a), hexc(0xd8b03a), hexc(0xc0402c), hexc(0x2f9a6a)}[(i+3)%4]
			publicFin(m, P(.0, 0, .40), P(-.10, math.Sin(a)*.16, .40+math.Cos(a)*.20), P(-.03, math.Sin(a)*.05, .44), .008, col)
		}
	case 2:
		m.Cone(o.X+.03*s, o.Y, o.Z+.38*s, .11*s, .06*s, 7, dark)
		m.Rod(P(.03, 0, .48), P(.03, 0, .56), .006*s, .006*s, 4, trim)
		m.Sphere(o.X+.03*s, o.Y, o.Z+.57*s, .022*s, 4, hexc(0xc0302a))
	default:
		m.Box(o.X-.03*s, o.Y-.06*s, o.Z+.32*s, o.X+.09*s, o.Y+.06*s, o.Z+.42*s, dark, trim)
		m.Box(o.X+.088*s, o.Y-.05*s, o.Z+.35*s, o.X+.095*s, o.Y+.05*s, o.Z+.38*s, trim, trim)
	}
	hand := P(.14+.08*c.Atk, -.12, .18)
	switch weapon {
	case 1: // obsidian blade-club
		tip := P(.20+.10*c.Atk, -.14, .62-.25*c.Atk)
		m.Rod(hand, tip, .018*s, .018*s, 4, hexc(0x6b4a2c))
		d := tip.Sub(hand)
		for i := 1; i <= 4; i++ {
			q := hand.Add(d.Mul(.35 + .15*float64(i)))
			m.Box(q.X-.012*s, q.Y-.035*s, q.Z-.012*s, q.X+.012*s, q.Y+.035*s, q.Z+.012*s, hexc(0x15131a), hexc(0x2b2633))
		}
	case 2: // lance
		m.Rod(P(-.12, -.12, .16), P(.62+.08*c.Atk, -.14, .30), .012*s, .008*s, 4, hexc(0x6b4a2c))
		m.Cone(o.X+(.62+.08*c.Atk)*s, o.Y-.14*s, o.Z+.29*s, .07*s, .02*s, 4, trim)
	case 3: // rifle
		m.Rod(P(.02, -.10, .22), P(.42, -.10, .24), .022*s, .016*s, 5, dark)
	default: // bow
		m.Rod(P(.16, -.14, .42), P(.18, -.14, .00), .01*s, .01*s, 4, hexc(0x6b4a2c))
	}
}

func publicHowdah(m *Mesh, seat publicSeat, body, trim, dark RGB, weapon int, atk float64) {
	if phOn {
		phHowdah(m, seat, body, trim, dark, weapon, atk)
		return
	}
	s := seat.scale
	o := seat.at
	m.Box(o.X-.20*s, o.Y-.17*s, o.Z-.02*s, o.X+.18*s, o.Y+.17*s, o.Z+.10*s, body, trim)
	for _, x := range []float64{-.18, .16} {
		for _, y := range []float64{-.15, .15} {
			m.Rod(v3(o.X+x*s, o.Y+y*s, o.Z+.10*s), v3(o.X+x*s, o.Y+y*s, o.Z+.24*s), .012*s, .012*s, 4, dark)
		}
	}
	switch weapon {
	case 1: // ballista
		base := o.Add(v3(.02*s, 0, .16*s))
		m.Box(base.X-.10*s, base.Y-.04*s, base.Z-.02*s, base.X+.16*s, base.Y+.04*s, base.Z+.03*s, dark, trim)
		for _, sd := range []float64{-1, 1} {
			m.Rod(base.Add(v3(.12*s, 0, .01)), base.Add(v3(.04*s, .26*sd*s, .03*s)), .016*s, .01*s, 4, hexc(0x6b4a2c))
		}
		m.Rod(base.Add(v3(.04*s, -.26*s, .03*s)), base.Add(v3((-.08+.06*atk)*s, 0, .02*s)), .004*s, .004*s, 3, trim)
		m.Rod(base.Add(v3(.04*s, .26*s, .03*s)), base.Add(v3((-.08+.06*atk)*s, 0, .02*s)), .004*s, .004*s, 3, trim)
		m.Rod(base.Add(v3(-.10*s, 0, .04*s)), base.Add(v3(.30*s, 0, .04*s)), .01*s, .004*s, 4, hexc(0x15131a))
	case 2: // cannon turret
		m.Cylinder(o.X, o.Y, o.Z+.10*s, .10*s, .13*s, 8, body)
		m.Rod(v3(o.X+.06*s, o.Y, o.Z+.15*s), v3(o.X+(.48-.05*atk)*s, o.Y, o.Z+.18*s), .04*s, .032*s, 6, dark)
	case 3: // twin anti-air
		m.Cylinder(o.X, o.Y, o.Z+.10*s, .08*s, .12*s, 8, body)
		for _, sd := range []float64{-1, 1} {
			m.Rod(v3(o.X, o.Y+.06*sd*s, o.Z+.16*s), v3(o.X+.30*s, o.Y+.06*sd*s, o.Z+.40*s), .02*s, .016*s, 5, dark)
		}
	case 4: // missile rack
		m.Box(o.X-.14*s, o.Y-.13*s, o.Z+.10*s, o.X+.14*s, o.Y+.13*s, o.Z+.26*s, dark, body)
		for _, y := range []float64{-.08, 0, .08} {
			for _, z := range []float64{.14, .21} {
				m.Cylinder(o.X+.142*s, o.Y+y*s, o.Z+z*s-.02*s, .001, .025*s, 5, trim)
			}
		}
	case 5: // war tower
		m.Box(o.X-.22*s, o.Y-.18*s, o.Z+.10*s, o.X+.20*s, o.Y+.18*s, o.Z+.34*s, body, trim)
		m.Crenel(o.X-.22*s, o.Y-.18*s, o.X+.20*s, o.Y+.18*s, o.Z+.34*s, .05*s, trim)
		m.Rod(v3(o.X, o.Y, o.Z+.34*s), v3(o.X, o.Y, o.Z+.62*s), .01*s, .01*s, 4, dark)
	case 6: // shield dome
		m.Dome(o.X, o.Y, o.Z+.10*s, .18*s, .16*s, 9, trim)
	case 7: // cargo
		for i := 0; i < 3; i++ {
			x := o.X + (-.14+.12*float64(i))*s
			m.Box(x, o.Y-.12*s, o.Z+.10*s, x+.10*s, o.Y+.12*s, o.Z+.22*s, dark, body)
		}
	}
}

func publicKakarukuPaint(c *SFCtx) publicDinoPaint {
	return publicDinoPaint{hexc(0x6f7f4c), hexc(0xbcae7a), hexc(0x737e74).Mix(c.PC, .25), hexc(0x3c4636), c.PC.Mix(hexc(0xc8a24a), .4)}
}

func publicOriusPaint(c *SFCtx) publicDinoPaint {
	return publicDinoPaint{hexc(0x3f8a7a), hexc(0xd8c890), hexc(0xb88a3c).Mix(c.PC, .2), hexc(0x24343a), c.PC.Mix(hexc(0x2f9a6a), .45)}
}

func publicArmorStrap(m *Mesh, seat publicSeat, pt publicDinoPaint) {
	s := seat.scale
	o := seat.at
	m.Box(o.X-.16*s, o.Y-.15*s, o.Z-.06*s, o.X+.14*s, o.Y+.15*s, o.Z+.0, pt.armor, pt.armor.Scale(1.1))
	for _, sd := range []float64{-1, 1} {
		m.Box(o.X-.14*s, o.Y+sd*.15*s-.012, o.Z-.22*s, o.X+.12*s, o.Y+sd*.15*s+.012, o.Z-.02*s, pt.armor.Scale(.9), pt.armor)
	}
}

// publicKakarukuGround: armed dinosaurs (small theropods = infantry, theropods = cavalry,
// ceratopsians/stegosaurs = medium armour, sauropods = heavy armour).
func publicKakarukuGround(m *Mesh, c *SFCtx) bool {
	if c.F == nil || c.U == nil || c.F.NameEn != "Kakaruku" {
		return false
	}
	u := c.U
	if u.Fly || u.U != nil && u.U.Fly || u.Role >= RFighter && u.Role <= RFisher || u.Role == RDetector || u.Role == RTrader && u.Bld == BDock {
		return false
	}
	m.ZBuf, m.Own = true, true
	pt := publicKakarukuPaint(c)
	gun := pt.dark
	switch u.Role {
	case RMounted, RScout, RLightVeh:
		seat := publicDino(m, c, publicTheropod, pt)
		publicArmorStrap(m, seat, pt)
		publicRider(m, c, seat, 0, pt.armor, pt.accent, gun, 3)
	case RTank:
		kind := publicCeratops
		if containsStr(u.Key, "dino") {
			kind = publicStego
		}
		seat := publicDino(m, c, kind, pt)
		publicArmorStrap(m, seat, pt)
		publicHowdah(m, seat, pt.armor, pt.accent, gun, 2, c.Atk)
	case RArtillery:
		if u.H >= 3 {
			seat := publicDino(m, c, publicCeratops, pt)
			publicArmorStrap(m, seat, pt)
			publicHowdah(m, seat, pt.armor, pt.accent, gun, 2, c.Atk)
		} else {
			seat := publicDino(m, c, publicStego, pt)
			publicHowdah(m, seat, pt.armor, pt.accent, gun, 4, c.Atk)
		}
	case RMobileAA:
		seat := publicDino(m, c, publicCeratops, pt)
		publicArmorStrap(m, seat, pt)
		publicHowdah(m, seat, pt.armor, pt.accent, gun, 3, c.Atk)
	case RAssault, RSuper:
		seat := publicDino(m, c, publicSauropod, pt)
		publicHowdah(m, seat, pt.armor, pt.accent, gun, 5, c.Atk)
		publicHowdah(m, publicSeat{seat.at.Add(v3(0, 0, .26)), seat.scale * .7}, pt.armor, pt.accent, gun, 2, c.Atk)
	case RTrader, RHarvester:
		seat := publicDino(m, c, publicSauropod, pt)
		publicHowdah(m, seat, pt.armor, pt.accent, gun, 7, c.Atk)
	default:
		if u.H >= 2.5 {
			seat := publicDino(m, c, publicStego, pt)
			publicHowdah(m, seat, pt.armor, pt.accent, gun, 6, c.Atk)
			break
		}
		seat := publicDino(m, c, publicRaptor, pt)
		publicArmorStrap(m, publicSeat{seat.at.Add(v3(0, 0, -.02)), .8}, pt)
		o := seat.at
		switch u.Role {
		case RWorker:
			m.Box(o.X-.12, -.09, o.Z, o.X+.08, .09, o.Z+.12, pt.belly, pt.accent)
			m.Rod(v3(o.X+.05, -.10, o.Z+.10), v3(o.X+.32, -.14, o.Z+.22), .015, .015, 4, gun)
		case RMedic, RCaster:
			m.Box(o.X-.10, -.08, o.Z, o.X+.08, .08, o.Z+.10, pt.armor, pt.accent)
			m.Rod(v3(o.X-.04, 0, o.Z+.08), v3(o.X-.04, 0, o.Z+.36), .012, .012, 4, gun)
			m.Sphere(o.X-.04, 0, o.Z+.38, .035, 5, c.Glow)
		case RAntiAir, RAntiArmor, RHeavyInf:
			m.Box(o.X-.12, -.08, o.Z, o.X+.10, .08, o.Z+.08, pt.armor, pt.accent)
			m.Rod(v3(o.X-.10, -.06, o.Z+.12), v3(o.X+.30, -.06, o.Z+.24+.10*b2f(u.Role == RAntiAir)), .04, .035, 6, gun)
		case RSniper:
			m.Rod(v3(o.X-.12, -.05, o.Z+.08), v3(o.X+.52, -.05, o.Z+.12), .016, .010, 5, gun)
		case RDuelist, RHero, RLeader:
			m.Rod(v3(o.X+.10, -.10, o.Z), v3(o.X+.42, -.10, o.Z+.22), .014, .006, 4, c.Glow)
			m.Box(o.X-.10, -.10, o.Z, o.X+.08, .10, o.Z+.06, pt.accent, pt.armor)
		default:
			m.Rod(v3(o.X-.08, -.06, o.Z+.08), v3(o.X+.30, -.06, o.Z+.12), .025, .018, 5, gun)
		}
	}
	publicNormalize(m, u.H)
	return true
}

func publicNormalize(m *Mesh, h float64) {
	if h <= 0 {
		h = 1
	}
	lo, hi := meshBounds(m)
	span := math.Max(hi.Z-lo.Z, math.Max(hi.X-lo.X, hi.Y-lo.Y))
	if span > 0 {
		m.Transform(func(a V3) V3 { return v3(a.X*h/span, a.Y*h/span, (a.Z-lo.Z)*h/span) })
	}
}

func containsStr(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// publicOriusMounted: Orius cavalry, siege and ranged beasts ride armoured dinosaurs.
func publicOriusMounted(m *Mesh, c *SFCtx) bool {
	if c.F == nil || c.U == nil || c.F.Key != "fhb_orius" {
		return false
	}
	u := c.U
	if u.Fly || u.U != nil && u.U.Fly || u.Role >= RFighter && u.Role <= RFisher || u.Role == RTrader || u.Role == RHerd {
		return false
	}
	pt := publicOriusPaint(c)
	gold := hexc(0xd8b03a)
	m.Own = true
	switch {
	case u.Role == RMounted || u.Role == RScout && u.H >= 1.2:
		kind := publicRaptor
		if u.H >= 1.85 {
			kind = publicTheropod
		}
		seat := publicDino(m, c, kind, pt)
		publicArmorStrap(m, seat, pt)
		w := 1
		if u.Role == RScout {
			w = 2
		}
		publicRider(m, c, seat, 1, pt.armor, gold, pt.dark, w)
	case u.Role == RArtillery || u.Role == RAntiAir && u.H >= 1.4:
		seat := publicDino(m, c, publicCeratops, pt)
		publicArmorStrap(m, seat, pt)
		publicHowdah(m, seat, pt.armor, gold, pt.dark, 1, c.Atk)
		if phOn {
			// ballista crew: a loader behind the weapon
			publicRider(m, c, publicSeat{seat.at.Add(v3(-.16*seat.scale, .06*seat.scale, .03*seat.scale)), seat.scale * .9}, 1, pt.armor, gold, pt.dark, 3)
		}
	case u.Role == RBeast || u.Role == RTank || u.Role == RHeavyInf && u.H >= 2.4 || u.Role == RHero && u.H >= 2.5:
		switch {
		case u.H >= 3.6:
			seat := publicDino(m, c, publicSauropod, pt)
			publicHowdah(m, seat, pt.armor, gold, pt.dark, 5, c.Atk)
			publicHowdah(m, publicSeat{seat.at.Add(v3(0, 0, .26)), seat.scale * .7}, pt.armor, gold, pt.dark, 1, c.Atk)
		case u.H >= 2.6:
			kind := publicCeratops
			if (len(u.Key)+int(u.Role))%2 == 0 {
				kind = publicStego
			}
			seat := publicDino(m, c, kind, pt)
			publicArmorStrap(m, seat, pt)
			publicHowdah(m, seat, pt.armor, gold, pt.dark, 1, c.Atk)
			publicRider(m, c, publicSeat{seat.at.Add(v3(-.16, 0, .10)), .8}, 1, pt.armor, gold, pt.dark, 0)
		default:
			seat := publicDino(m, c, publicTheropod, pt)
			publicArmorStrap(m, seat, pt)
			if u.Role != RBeast {
				publicRider(m, c, seat, 1, pt.armor, gold, pt.dark, 1)
			}
		}
	case u.Role == RHero && u.H >= 1.8, u.Role == RCaster && u.H >= 1.6:
		seat := publicDino(m, c, publicTheropod, pt)
		publicArmorStrap(m, seat, pt)
		publicRider(m, c, seat, 1, pt.armor, gold, pt.dark, 1)
	default:
		m.Own = false
		return false
	}
	return true
}

// publicOriusWarrior adds the mixed Maya-Aztec armour: feather crest, beast helm, quilted armour,
// round shield and the obsidian-edged greatsword.
func publicOriusWarrior(m *Mesh, c *SFCtx, u publicUniform, r Role, shoulder float64) {
	jade, gold, red := hexc(0x2f9a6a), hexc(0xd8b03a), hexc(0xc0402c)
	m.Frustum(0, 0, .46, .22, shoulder+.03, shoulder-.01, 8, hexc(0xe6dcc0))
	m.Box(-.02, -.12, .58, .12, .12, .66, gold, gold)
	m.Frustum(.02, 0, .88, .08, .125, .115, 8, jade)
	m.Box(.06, -.10, .93, .16, .10, .97, gold, gold)
	for i := -3; i <= 3; i++ {
		a := float64(i) * .27
		col := []RGB{jade, gold, red, jade}[(i+3)%4]
		publicFin(m, v3(-.02, 0, .96), v3(-.14, math.Sin(a)*.20, .98+math.Cos(a)*.24), v3(-.05, math.Sin(a)*.07, 1.02), .01, col)
	}
	m.Cylinder(.07, shoulder+.03, .40, .02, .15, 10, gold.Mix(red, .3))
	m.Cylinder(.075, shoulder+.05, .40, .022, .07, 8, jade)
	hand := v3(.17+.11*c.Atk, -shoulder+.03, .55)
	switch r {
	case RTrooper, RAntiAir, RSniper:
		m.Rod(v3(-.10, -shoulder, .60), v3(.30+.15*c.Atk, -shoulder, .80), .012, .010, 4, hexc(0x6b4a2c))
		m.Cone(.30+.15*c.Atk, -shoulder, .80, .06, .02, 4, hexc(0x15131a))
	default:
		tip := hand.Add(v3(.16, -.01, .52-.30*c.Atk))
		m.Rod(hand, tip, .02, .02, 4, hexc(0x6b4a2c))
		d := tip.Sub(hand)
		for i := 1; i <= 5; i++ {
			q := hand.Add(d.Mul(.25 + .14*float64(i)))
			m.Box(q.X-.014, q.Y-.045, q.Z-.012, q.X+.014, q.Y+.045, q.Z+.012, hexc(0x15131a), hexc(0x2b2633))
		}
	}
}

// Seonhwan: Korean armour coats and helmets, horses, haetae guardians, fire-arrow carts and long dragons.
func publicSeonhwanModel(m *Mesh, c *SFCtx, u publicUniform, r Role) bool {
	if c.F == nil || c.U == nil || c.F.Key != "fhb_seonhwan" {
		return false
	}
	key := c.U.Key
	red, green, gold := hexc(0xb83a2a), hexc(0x2f7a5a), hexc(0xd8b03a)
	m.Own = true
	switch {
	case containsStr(key, "_dragon"):
		col := []RGB{hexc(0xdfe6ee), hexc(0x8a8e92), hexc(0x3a9a6e)}[len(key)%3]
		var path []V3
		for i := 0; i <= 10; i++ {
			t := float64(i) / 10
			path = append(path, v3(.9-1.9*t, .32*math.Sin(t*math.Pi*2.2+c.Walk), .55+.25*math.Sin(t*math.Pi*1.4)))
		}
		m.TubePath(path, .13, .03, 8, col)
		for i := 1; i < 10; i += 2 {
			p := path[i]
			m.Cone(p.X, p.Y, p.Z+.08, .10, .035, 4, gold)
		}
		h := path[0]
		m.Ellipsoid(h, h.Add(v3(.26, 0, -.02)), .11, 8, col)
		for _, sd := range []float64{-1, 1} {
			m.Rod(h.Add(v3(-.02, .05*sd, .08)), h.Add(v3(-.20, .14*sd, .26)), .02, .005, 5, gold)
			m.Rod(h.Add(v3(.22, .05*sd, -.03)), h.Add(v3(.36, .22*sd, -.10)), .008, .002, 4, gold)
			m.Rod(path[2].Add(v3(0, .08*sd, -.06)), path[2].Add(v3(.08, .20*sd, -.30)), .03, .02, 5, col)
			m.Rod(path[7].Add(v3(0, .08*sd, -.06)), path[7].Add(v3(.08, .20*sd, -.30)), .03, .02, 5, col)
		}
		m.Sphere(h.X+.36, h.Y, h.Z+.02, .05, 6, hexc(0xf0d070))
	case r == RMounted || r == RScout:
		horse := hexc(0x6b4a30)
		if containsStr(key, "jade") {
			horse = hexc(0xd9d4c8)
		}
		w := c.Walk
		m.Ellipsoid(v3(-.32, 0, .58), v3(.26, 0, .62), .16, 9, horse)
		m.Rod(v3(.20, 0, .66), v3(.40, 0, .90), .08, .06, 7, horse)
		m.Ellipsoid(v3(.38, 0, .92), v3(.58, 0, .82), .06, 7, horse)
		m.Rod(v3(.24, 0, .76), v3(.38, 0, .96), .03, .01, 4, hexc(0x2a2522))
		m.Rod(v3(-.34, 0, .62), v3(-.52, 0, .40), .04, .02, 5, hexc(0x2a2522))
		for i, x := range []float64{-.24, .18} {
			for _, sd := range []float64{-1, 1} {
				step := sd * w * .12 * (1 - 2*float64(i))
				m.Rod(v3(x, sd*.08, .52), v3(x+step*.5, sd*.09, .28), .045, .032, 6, horse)
				m.Rod(v3(x+step*.5, sd*.09, .28), v3(x+step, sd*.09, .02), .03, .025, 5, horse)
			}
		}
		m.Box(-.20, -.17, .70, .12, .17, .74, red, gold)
		w2 := 2
		if r == RScout {
			w2 = 0
		}
		publicRider(m, c, publicSeat{v3(-.06, 0, .74), 1.15}, 2, u.cloth.Mix(red, .3), gold, hexc(0x2a2a30), w2)
	case r == RBeast:
		col := hexc(0xd8b04a)
		if containsStr(key, "jade") {
			col = hexc(0x4f9a80)
		} else if containsStr(key, "jet") {
			col = hexc(0x34383f)
		}
		w := c.Walk
		m.Ellipsoid(v3(-.34, 0, .50), v3(.24, 0, .56), .20, 9, col)
		m.Sphere(.36, 0, .70, .18, 9, col.Mix(hexc(0xf0e0b0), .2))
		m.Ellipsoid(v3(.42, 0, .64), v3(.58, 0, .60), .09, 7, col.Scale(.9))
		m.Rod(v3(.36, 0, .86), v3(.42, 0, 1.02), .03, .005, 5, gold)
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			m.Sphere(.26, math.Cos(a)*.16, .70+math.Sin(a)*.16, .07, 5, red.Mix(col, .4))
		}
		for _, sd := range []float64{-1, 1} {
			m.Sphere(.50, .08*sd, .76, .025, 4, hexc(0x1a1a1a))
		}
		for i, x := range []float64{-.26, .16} {
			for _, sd := range []float64{-1, 1} {
				step := sd * w * .1 * (1 - 2*float64(i))
				m.Rod(v3(x, sd*.12, .44), v3(x+step, sd*.13, .04), .07, .055, 6, col)
				m.Sphere(x+step+.03, sd*.13, .04, .06, 5, col.Scale(.8))
			}
		}
		m.TubePath([]V3{v3(-.40, 0, .56), v3(-.55, 0, .72), v3(-.60, 0, .86)}, .05, .02, 6, col)
		for i := 0; i < 3; i++ {
			m.Sphere(-.60, .05*float64(i-1), .90, .06, 5, red.Mix(col, .4))
		}
	case r == RArtillery:
		wood := hexc(0x7a5636)
		for _, sd := range []float64{-1, 1} {
			m.Wheel(WorldFrame(), v3(0, .26*sd, .18), .18, .04, 10, wood, hexc(0x3a2a1c))
		}
		m.Box(-.34, -.22, .26, .34, .22, .32, wood, wood.Scale(1.1))
		publicBeam(m, v3(-.34, 0, .29), v3(-.66, 0, .14), .03, .025, wood)
		if containsStr(key, "fire_rain") {
			m.Box(-.20, -.20, .32, .16, .20, .58, wood.Scale(.8), wood)
			for i := 0; i < 5; i++ {
				for j := 0; j < 3; j++ {
					y := -.16 + .08*float64(i)
					z := .38 + .08*float64(j)
					m.Rod(v3(-.18, y, z), v3(.22, y, z+.18), .018, .018, 4, hexc(0x2a2a2a))
					m.Cone(.22, y, z+.18, .04, .016, 4, red)
				}
			}
		} else {
			m.Rod(v3(-.24, 0, .40), v3(.46-.06*c.Atk, 0, .52), .085, .06, 9, hexc(0x4a4a44))
			m.Torus(v3(.0, 0, .45), v3(1, 0, .15), .09, .02, 9, 4, gold)
			m.Torus(v3(.34, 0, .50), v3(1, 0, .15), .07, .016, 9, 4, gold)
		}
	default:
		m.Own = false
		return false
	}
	_ = green
	return true
}

// publicSeonhwanDress adds the studded armour coat, helmet with tassel and polearm of Seonhwan infantry.
func publicSeonhwanDress(m *Mesh, c *SFCtx, u publicUniform, r Role, shoulder float64) {
	red, gold, iron := hexc(0xb83a2a), hexc(0xd8b03a), hexc(0x3a3a40)
	coat := u.cloth.Mix(red, .45)
	if r == RCaster || r == RMedic || r == RWorker {
		coat = u.cloth.Mix(hexc(0xe8e2d0), .55)
	}
	m.Frustum(0, 0, .22, .30, shoulder+.07, shoulder-.01, 9, coat)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		m.Sphere(math.Cos(a)*(shoulder+.03), math.Sin(a)*(shoulder+.03), .40, .012, 3, gold)
	}
	m.Box(-.02, -.13, .47, .13, .13, .52, gold, gold)
	if r == RCaster || r == RMedic || r == RWorker {
		m.Cylinder(.015, 0, .965, .012, .17, 12, hexc(0x1a1a1e))
		m.Cylinder(.015, 0, .975, .09, .065, 9, hexc(0x1a1a1e))
	} else {
		m.Cone(.018, 0, .93, .17, .10, 8, iron)
		m.Frustum(.018, 0, .86, .06, .13, .115, 8, iron.Mix(coat, .3))
		m.Rod(v3(.018, 0, 1.08), v3(.018, 0, 1.15), .006, .006, 4, gold)
		m.Sphere(.018, 0, 1.16, .03, 5, red)
	}
	hand := v3(.17+.11*c.Atk, -shoulder+.03, .55)
	switch r {
	case RMelee, RElite, RLeader, RHero:
		top := hand.Add(v3(.10, 0, .78))
		m.Rod(hand.Add(v3(-.05, 0, -.45)), top, .014, .014, 4, hexc(0x6b4a2c))
		publicFin(m, top.Add(v3(0, 0, -.20)), top.Add(v3(.16, 0, -.10)), top.Add(v3(.02, 0, .06)), .01, hexc(0xc8ccd0))
		m.Sphere(top.X, top.Y, top.Z-.22, .03, 4, red)
	}
}
