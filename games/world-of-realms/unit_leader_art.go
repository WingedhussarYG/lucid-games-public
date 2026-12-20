package main

import "math"

func (k *roleKit) crest(transverse bool, h, spread float64, c RGB) {
	k.SetMat(MatCloth)
	at := func(t, level float64) V3 {
		r := t * (.056 + level*spread)
		p := v3(-.012, 0, .41+h*level-.043*t*t)
		if transverse {
			p.Y = r
		} else {
			p.X += r - .036*level
		}
		return p
	}
	for i := 0; i < 8; i++ {
		u, v := -1+float64(i)*.25, -1+float64(i+1)*.25
		k.Face(c.Scale(.91+.09*float64(i%2)), at(u, 0), at(v, 0), at(v, 1), at(u, 1))
		k.Rod(at(u, .99), at(v, .99), .012, .012, 5, c)
	}
}
func (k *roleKit) collar(rows int, c RGB) {
	for i := 0; i < rows; i++ {
		t := float64(i)
		k.band(.272-.019*t, .068+.014*t, .016, c.Scale(1-.06*t))
	}
}
func (k *roleKit) veil(c RGB) {
	k.SetMat(MatCloth)
	for _, d := range []float64{-1, 1} {
		a, b := v3(-.057, d*.016, .402), v3(-.022, d*.07, .401)
		p, q := v3(-.161-.016*math.Abs(k.step), d*.02, .108), v3(-.136, d*.135, .117)
		k.Face(c, a, b, q, p)
		k.Rod(p, q, .007, .007, 5, k.trim)
	}
}
func (k *roleKit) beard(c RGB) {
	k.SetMat(MatFur)
	for i := 0; i < 3; i++ {
		t := float64(i)
		k.Rod(v3(.048+.008*t, 0, .336-.026*t), v3(.058+.008*t, 0, .303-.029*t), .043-.008*t, .039-.008*t, 7, c.Scale(1-.11*t))
	}
}
func (k *roleKit) tallHat(r float64, c RGB) {
	k.SetMat(MatCloth)
	k.Frustum(0, 0, .371, .112, .071, r, 9, c)
	k.band(.376, .076, .021, k.trim)
}
func (k *roleKit) frontPlate(c RGB) {
	k.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		k.Face(c, v3(.062, 0, .258), v3(.049, d*.073, .234), v3(.061, d*.068, .13), v3(.086, 0, .091))
	}
	k.Rod(v3(.064, 0, .256), v3(.086, 0, .091), .007, .006, 4, k.trim)
}
func (k *roleKit) mapCase(side float64) {
	k.bundle(v3(-.272, .157*side, -.132), v3(-.066, .164*side, .037), .032, roleIvory)
}
func (k *roleKit) watch() {
	if k.anim == 0 {
		k.right = v3(.076, -.056, .379)
		k.er = v3(.117, -.136, .28)
	}
}
func (k *roleKit) badgeHorns() {
	k.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		k.Face(k.trim, v3(.048, .02*d, .382), v3(.073, .152*d, .45), v3(.064, .116*d, .394), v3(.055, .06*d, .378))
	}
}
func (k *roleKit) saddleRoll() {
	k.bundle(v3(-.206, -.17, .019), v3(-.206, .17, .019), .048, roleHide)
}
func (k *roleKit) pointedShield(c RGB) {
	k.SetMat(MatPlank)
	k.Face(c, k.shieldPoint(-.062, .058), k.shieldPoint(.062, .058), k.shieldPoint(.052, -.055), k.shieldPoint(0, -.182), k.shieldPoint(-.052, -.055))
	k.shieldBand(-.058, .025, .058, .025, .014, k.trim)
}
func (k *roleKit) ovalShield() {
	k.SetMat(MatPlank)
	var pts []V3
	for i := 0; i < 16; i++ {
		a := 2 * math.Pi * float64(i) / 16
		pts = append(pts, k.shieldPoint(.102*math.Cos(a), .147*math.Sin(a)))
	}
	k.Face(k.cloth, pts...)
	for i, p := range pts {
		k.Rod(p, pts[(i+1)%len(pts)], .008, .008, 4, k.trim)
	}
	k.boss(.026)
}
func (k *roleKit) cloakAndClasp(side float64, c RGB) {
	k.wrap(side, .322, .177, .34, false, c)
	k.sash(-side, c)
}
func (k *roleKit) clawAxe() {
	k.SetMat(MatPlank)
	k.Rod(v3(-.183, -.153, -.168), v3(.055, -.114, .089), .013, .011, 6, roleHide)
	k.SetMat(MatMetal)
	k.Face(k.trim, v3(.036, -.125, .055), v3(-.046, -.139, -.03), v3(-.144, -.143, .046), v3(-.075, -.134, .132))
}
func (k *roleKit) commander() {
	switch k.leader {
	case "england":
		k.crown()
		k.wrap(0, .39, .184, .336, true, roleRed.Mix(k.pc, .31))
	case "eastrome":
		k.plume(1, .216, 0, .451, roleRed)
		k.cloakAndClasp(-1, k.cloth)
		k.crinet(2, .092, k.metal)
	case "gothia":
		k.helmGuard(.081, true)
		k.ovalShield()
		k.wrap(0, .173, .158, .179, false, k.cloth)
		k.chestStraps(1, .027, roleHide)
	case "nihon":
		k.banner(-1, k.pc)
		k.badgeHorns()
	case "ulus":
		k.tails(v3(-.046, 0, .455), 4, .287, .024, roleIron)
		k.fringes(1, .192, roleIvory)
	case "eranshahr":
		k.band(.374, .084, .044, roleIvory)
		k.Frustum(0, 0, .407, .129, .053, .017, 9, roleRed)
		k.barding(2, .294, true, k.cloth)
	case "reich":
		k.beard(hexc(0xa54821))
		k.wrap(0, .298, .209, .268, false, k.cloth)
		k.barding(2, .307, true, k.pc)
	case "osman":
		k.band(.367, .092, .056, roleIvory)
		k.band(.418, .078, .025, roleIvory)
		k.cloakAndClasp(-1, k.cloth)
		k.rosettes(5, .024)
	case "mexica":
		k.plume(7, .095, .189, .552, hexc(0x26856a))
		k.collar(3, roleGold)
		k.boss(.041)
	case "hunnic":
		k.bowcase(-1)
		k.fringes(2, .155, k.pc)
		k.shoulders(0, 2, .148, roleHide)
	case "maya_cities":
		k.plume(3, .177, .09, .515, roleIvory)
		k.frontPlate(k.trim)
		k.fringes(3, .121, k.cloth)
	case "castile":
		k.helmGuard(.122, false)
		k.pointedShield(k.cloth)
		k.highGrip()
		k.pennon()
	case "tawantin":
		k.band(.365, .069, .023, roleRed)
		k.plume(2, .043, .063, .493, roleIvory)
		k.wrap(0, .203, .145, .23, false, k.cloth)
		k.collar(2, k.trim)
	case "hindsultan":
		k.band(.378, .084, .034, k.cloth)
		k.tails(v3(-.061, 0, .398), 2, .211, .055, roleIvory)
		k.bowcase(-1)
		k.quiver(v3(-.071, .142, -.134), v3(-.241, .174, .058), false)
	case "comuni":
		k.shoulders(1, 3, .175, k.metal)
		k.plume(1, .204, 0, .462, k.pc)
		k.chanfron(k.metal)
		k.crinet(4, .083, k.metal)
	case "hungary":
		k.crest(false, .054, .037, k.trim)
		k.signal(1)
		k.Face(k.pc, k.shieldPoint(-.062, .039), k.shieldPoint(.062, .04), k.shieldPoint(.077, .145))
	case "slavia":
		k.tallHat(.057, roleRed)
		k.Sphere(.082, 0, .402, .022, 6, roleGold)
		k.wrap(0, .27, .216, .391, true, k.cloth)
	case "maghreb":
		k.veil(roleIvory)
		k.saddleBags(1)
	case "abyssinia":
		k.wrap(0, .161, .196, .185, false, k.cloth)
		k.boss(.044)
		k.saddleRoll()
		k.saddleBags(1)
	case "manden":
		k.wrap(0, .25, .232, .346, false, k.cloth)
		k.chestStraps(1, .036, k.trim)
		if k.pose.fight {
			k.left.X += .075 * k.pose.attack
		}
	case "portugal":
		k.plume(5, .11, .069, .49, roleIvory)
		k.signal(-1)
	case "irrawaddy":
		k.band(.415, .056, .029, k.trim)
		k.band(.444, .032, .035, k.trim)
		k.helmGuard(.089, false)
		k.horseCrest(5, .102, .094)
	case "angkor_realm":
		k.tallHat(.012, k.trim)
		k.collar(3, k.trim)
		k.horseCrest(3, .09, .122)
	case "nusantara":
		k.band(.371, .071, .032, roleRed)
		k.tails(v3(-.069, 0, .388), 2, .142, .061, k.cloth)
		k.sash(-1, k.pc)
		k.fringes(2, .196, k.trim)
	case "bulgaria":
		k.helmGuard(.124, false)
		k.wrap(0, .202, .17, .199, false, roleHide)
		k.chestStraps(1, .03, roleHide)
	case "kipchaks":
		k.band(.362, .081, .036, roleHide)
		k.barding(3, .271, true, k.cloth)
		k.bowcase(1)
	case "lithuania":
		k.tails(v3(-.036, 0, .461), 2, .294, .047, roleRed)
		k.cloakAndClasp(-1, k.cloth)
	case "timurid":
		k.band(.37, .08, .044, hexc(0x242224))
		k.Sphere(.082, 0, .394, .014, 5, k.trim)
		k.scabbards(1)
		for _, p := range [][2]float64{{0, .041}, {-.039, -.023}, {.039, -.023}} {
			q := k.shieldPoint(p[0], p[1])
			k.Sphere(q.X, q.Y, q.Z, .016, 6, k.trim)
		}
	case "burgundy":
		k.plume(5, .135, .094, .56, roleIvory)
		k.barding(5, .31, true, k.cloth)
	case "sicily":
		k.helmGuard(.144, false)
		k.pointedShield(k.pc)
		k.barding(1, .177, false, k.cloth)
	case "bohemia":
		k.band(.372, .111, .013, k.metal)
		k.Face(roleIron, v3(.059, .006, .383), v3(.055, .046, .382), v3(.055, .044, .353), v3(.062, .011, .351))
		k.rim(.059, roleHide)
		for i := 0; i < 3; i++ {
			t := math.Pi * float64(i) / 3
			x, z := .057*math.Cos(t), .057*math.Sin(t)
			k.shieldBand(-x, -z, x, z, .006, roleHide)
		}
	case "poland":
		k.crown()
		k.wrap(0, .404, .139, .274, false, k.pc)
		k.barding(2, .283, false, k.cloth)
	case "bengal":
		k.band(.371, .087, .032, roleIvory)
		k.veil(k.cloth)
		k.saddleRoll()
		k.rosettes(3, .031)
	case "tamil":
		k.tallHat(.025, roleGold)
		k.collar(2, k.trim)
		for _, d := range []float64{-1, 1} {
			k.tails(v3(-.041, d*.125, -.035), 3, .266, .04, k.cloth)
		}
	case "rajput":
		k.feather(v3(.074, 0, .399), v3(-.036, 0, .542), .025, k.cloth)
		k.boss(.042)
		k.chestStraps(2, .015, roleHide)
	case "armenia":
		k.helmGuard(.161, false)
		k.saddleShield(-1, .121)
		k.wrap(0, .335, .193, .25, true, k.cloth)
	case "georgia":
		k.crown()
		k.veil(roleIvory)
		k.wrap(0, .366, .178, .322, false, k.cloth)
	case "jurchen_jin":
		k.plume(4, .106, .143, .491, roleRed)
		k.horseCrest(1, 0, .125)
	case "khitan_liao":
		k.signal(1)
		k.bowcase(-1)
		k.tails(v3(-.042, 0, .453), 4, .277, .038, roleIvory)
	case "caowei":
		k.helmGuard(.147, true)
		k.pack(v3(-.129, -.152, -.048), roleHide)
		k.wrap(1, .312, .196, .354, false, k.cloth)
	case "dongwu":
		k.crest(false, .052, .105, roleRed)
		k.signal(1)
		k.signal(-1)
		if k.anim == 0 {
			k.el = v3(.087, .134, .204)
			k.left = v3(.13, .111, .326)
		}
	case "arauco":
		k.band(.374, .078, .019, roleRed)
		k.sash(-1, roleIvory)
		k.barding(2, .218, false, k.cloth)
	case "zipa":
		k.plume(5, .026, .142, .485, k.trim)
		k.collar(3, roleGold)
		k.frontPlate(k.trim)
	case "tupinamba":
		k.plume(4, .097, .122, .505, roleRed)
		k.sash(1, k.trim)
		k.fringes(2, .117, roleIvory)
	case "denmark":
		k.crown()
		k.rim(.086, k.metal)
		k.wrap(0, .199, .156, .197, false, k.pc)
		k.chestStraps(1, .021, roleHide)
	case "heptarchy":
		k.crest(false, .05, .034, k.trim)
		k.wrap(-1, .199, .155, .214, false, k.cloth)
		k.rim(.085, roleHide)
		k.barding(2, .158, false, k.pc)
	case "rusnorse":
		k.helmGuard(.151, false)
		k.saddleShield(-1, .134)
		k.highGrip()
	case "achaemenid":
		k.veil(k.cloth)
		k.bowcase(-1)
		k.quiver(v3(-.048, -.118, -.123), v3(-.225, -.145, .098), false)
		k.wrap(0, .329, .173, .304, true, k.cloth)
	case "athens":
		k.crest(true, .059, .06, k.pc)
		k.prow()
		k.signal(-1)
		k.signal(1)
	case "lakedaimon":
		k.crest(true, .106, .12, roleRed)
		k.wrap(0, .337, .196, .381, false, roleRed)
		k.rim(.114, k.pc)
	case "makedon":
		k.plume(2, .137, .111, .527, roleIvory)
		k.wrap(-1, .259, .178, .202, false, k.cloth)
		k.highGrip()
	case "thracia":
		k.shoulders(-1, 3, .156, k.metal)
		k.wrap(1, .223, .162, .201, false, k.cloth)
		k.Rod(k.er, k.right, .037, .032, 7, k.metal)
	case "paurava":
		k.band(.414, .074, .057, k.cloth)
		k.sash(-1, k.pc)
		k.breast(.19, k.cloth)
		k.rosettes(3, .023)
	case "ashur":
		k.tallHat(.018, k.cloth)
		k.beard(roleIron)
		k.fringes(5, .176, k.cloth)
		k.wrap(0, .281, .14, .331, false, k.pc)
	case "babylon":
		k.tallHat(.071, k.trim)
		k.wrap(0, .218, .128, .281, false, k.cloth)
		k.tails(v3(-.205, 0, .016), 6, .091, .028, k.trim)
		k.barding(1, .196, false, hexc(0x295ba4))
	case "carthage":
		k.helmGuard(.09, true)
		k.cloakAndClasp(-1, k.cloth)
		k.saddleShield(1, .112)
		k.rosettes(4, .027)
	case "gojoseon":
		k.band(.376, .067, .019, k.cloth)
		k.tails(v3(-.061, 0, .384), 2, .252, .066, k.cloth)
		k.scabbards(1)
		k.frontPlate(hexc(0xc09054))
	case "kemet":
		k.tallHat(.055, hexc(0x23539a))
		k.collar(4, k.trim)
		k.horseCrest(1, 0, .111)
	case "hellas":
		k.crest(false, .114, .069, k.cloth)
		for _, d := range []float64{-1, 1} {
			k.Face(k.pc, k.shieldPoint(-.066, .045*d), k.shieldPoint(.066, .045*d), k.shieldPoint(.097, .123*d), k.shieldPoint(-.097, .123*d))
		}
		k.highGrip()
	case "hatti":
		k.band(.373, .077, .034, k.cloth)
		k.wrap(0, .312, .139, .171, true, k.cloth)
		k.chestStraps(2, .02, roleHide)
	case "aulac":
		k.plume(7, .093, .15, .526, k.trim)
		k.frontPlate(k.trim)
		k.rim(.086, k.trim)
		k.rim(.065, k.metal)
	case "knossos":
		k.band(.37, .068, .023, roleRed)
		k.plume(1, .171, 0, .505, roleIvory)
		k.barding(1, .291, false, k.cloth)
		for _, d := range []float64{-1, 1} {
			p := v3(-.195, .17*d, -.212)
			for i := 1; i <= 19; i++ {
				t := float64(i) * .54
				q := v3(-.195+.0067*t*math.Cos(t), .17*d, -.212+.0067*t*math.Sin(t))
				k.Rod(p, q, .006, .006, 4, k.trim)
				p = q
			}
		}
	case "palmyra":
		k.veil(roleIvory)
		k.band(.377, .073, .016, k.trim)
		k.rosettes(5, .028)
		k.banner(-1, k.cloth)
	case "phoenicia":
		k.tallHat(.066, k.cloth)
		k.wrap(0, .221, .175, .231, false, k.cloth)
		k.tails(v3(-.21, 0, .051), 6, .077, .031, hexc(0x803a7d))
		k.pack(v3(-.156, -.137, -.081), roleHide)
	case "yinshang":
		k.crest(false, .053, .056, k.metal)
		k.clawAxe()
	case "sumer":
		k.Dome(0, 0, .373, .08, .081, 10, k.metal)
		k.shoulders(0, 3, .13, k.cloth)
		k.barding(3, .232, true, k.cloth)
		k.chestStraps(1, .031, roleHide)
	case "yamato_court":
		k.helmGuard(.105, false)
		k.shoulders(0, 2, .181, k.metal)
		for i := 0; i < 4; i++ {
			k.band(.086+.035*float64(i), .09, .029, k.metal)
		}
		k.tails(v3(-.216, 0, .012), 4, .23, .079, k.cloth)
	case "baekje":
		k.plume(1, .223, 0, .483, roleRed)
		k.wrap(0, .224, .174, .211, false, hexc(0x428d84))
		k.saddleShield(1, .092)
	}
}

// Campaign characters have stable IDs. A mission and a castle may recruit
// the very same person, so both paths deliberately get the same garments.
func (k *roleKit) campaign() {
	switch k.id {
	case 95100: // Joan
		k.wrap(0, .309, .159, .253, true, roleIvory)
		k.sash(1, k.pc)
	case 95101: // Baybars
		k.helmGuard(.147, false)
		k.plume(1, .204, 0, .441, roleIvory)
	case 95102: // Qutuz
		k.band(.367, .092, .049, roleIvory)
		k.rosettes(1, .064)
	case 95103:
		k.plume(1, .042, 0, .558, roleRed)
		k.wrap(0, .234, .174, .201, true, k.cloth)
	case 95104:
		k.shoulders(0, 3, .143, k.metal)
		k.sash(1, roleRed)
		k.rim(.086, roleIron)
	case 95105:
		k.helmGuard(.092, true)
		k.Box(.114, -.114, -.053, .14, .114, .051, roleHide, k.trim)
	case 95106:
		k.sleeves(true, k.cloth)
		k.pack(v3(-.169, -.146, -.078), roleHide)
	case 95107:
		k.cloakAndClasp(1, k.cloth)
		k.tails(v3(-.084, -.087, .055), 2, .274, .055, roleIvory)
	case 95109:
		k.crest(false, .117, .085, k.pc)
		k.cloakAndClasp(-1, k.cloth)
	case 95110:
		k.chestStraps(1, .032, k.trim)
		k.signal(-1)
	case 95111: // Yang Gyu
		k.plume(1, .078, 0, .49, roleRed)
		k.wrap(0, .366, .185, .266, true, k.cloth)
	case 95112:
		k.helmGuard(.086, true)
		k.frontPlate(k.metal)
		k.saddleShield(-1, .11)
	case 95113: // Gang Gam-chan
		k.helmGuard(.143, false)
		k.mapCase(-1)
	case 95114:
		k.shoulders(0, 3, .158, k.metal)
		k.plume(1, .226, 0, .417, roleRed)
	case 95115:
		k.band(.378, .076, .023, roleGold)
		k.breast(.228, k.cloth)
	case 95116:
		k.highGrip()
		k.helmGuard(.139, true)
		k.tails(v3(-.051, 0, .417), 3, .195, .033, roleRed)
	case 95117:
		k.sleeves(false, k.metal)
		k.plume(2, .055, .139, .462, k.pc)
		if k.pose.fight {
			k.right.X += .048 * k.pose.attack
		}
	case 95118:
		k.collar(2, k.trim)
		k.sash(-1, k.pc)
	case 95119:
		k.shoulders(0, 2, .133, k.trim)
		k.band(.38, .074, .029, k.cloth)
	case 95120: // Bruce
		k.crown()
		k.barding(2, .312, false, k.cloth)
	case 95121:
		k.wrap(-1, .212, .185, .412, false, roleIron)
		k.shieldBand(-.047, .084, .043, -.031, .013, roleIvory)
	case 95122:
		k.plume(5, .068, .108, .479, roleIvory)
		k.shieldBand(-.059, .09, -.055, .132, .013, k.metal)
		k.shieldBand(.059, .09, .055, .132, .013, k.metal)
	case 95123:
		k.plume(1, .205, 0, .433, k.trim)
		k.barding(1, .271, false, k.pc)
	case 95124:
		k.shoulders(-1, 3, .176, k.metal)
		k.breast(.261, k.cloth)
	case 95125:
		k.plume(2, .112, .122, .581, roleIvory)
		k.trim = roleGold
		k.breast(.237, k.pc)
	case 95126:
		k.saddleRoll()
		k.bowcase(-1)
	case 95127:
		k.shoulders(0, 3, .171, k.metal)
		k.saddleShield(1, .124)
	case 95128:
		k.helmGuard(.087, true)
		k.shieldBand(-.066, .028, .066, .028, .013, k.metal)
	case 95129:
		k.plume(1, .071, 0, .508, k.trim)
		k.wrap(0, .359, .162, .354, true, k.cloth)
	case 95130:
		k.crest(false, .068, .074, k.pc)
		k.mapCase(1)
	case 95131:
		k.plume(1, .202, 0, .499, roleIvory)
		k.shieldBand(-.059, .118, .059, .118, .012, k.trim)
		for _, x := range []float64{-.049, 0, .049} {
			k.shieldBand(x, .117, x, .153, .014, k.trim)
		}
	case 95132:
		k.scabbards(4)
		k.crinet(4, .105, k.metal)
	case 95133:
		k.plume(2, .172, .059, .436, k.trim)
		k.pack(v3(-.178, -.136, -.088), roleHide)
		k.mapCase(1)
	case 95134:
		k.crown()
		k.wrap(0, .339, .221, .391, true, k.cloth)
	case 95136:
		k.crest(true, .071, .116, roleRed)
		k.rim(.086, k.trim)
	case 95137:
		k.helmGuard(.106, true)
		k.shieldBand(0, -.121, 0, .119, .009, k.trim)
		k.sash(-1, k.cloth)
	case 95138:
		k.cloakAndClasp(1, roleRed)
		k.rosettes(5, .028)
	case 95139:
		k.tails(v3(-.058, 0, .402), 2, .255, .088, roleIron)
		for i := -2; i <= 2; i++ {
			j := float64(i)
			k.feather(v3(.03, .091, -.067), v3(-.05+.034*j, .111, .115-.012*math.Abs(j)), .022, roleIvory)
		}
	case 95140:
		k.shoulders(0, 3, .166, k.metal)
		k.highGrip()
	case 95141:
		k.helmGuard(.113, false)
		k.plume(2, .123, .07, .477, roleIvory)
		k.shieldBand(-.046, -.102, .046, -.102, .013, k.trim)
	case 95142:
		k.pack(v3(-.025, .099, .091), roleHide)
		for i := 0; i < 5; i++ {
			y := -.09 - .011*float64(i)
			k.bundle(v3(-.102, y, -.028), v3(.039, y, .045), .01, roleIvory)
		}
		k.sleeves(false, k.cloth)
	case 95143:
		k.barding(2, .201, false, k.cloth)
		k.plume(2, .076, .186, .498, roleRed)
	case 95144:
		k.crown()
		k.sash(-1, roleRed)
		k.horseCrest(3, .097, .079)
	case 95145:
		k.veil(roleIvory)
		k.collar(3, k.trim)
		k.signal(-1)
	case 95146:
		k.highGrip()
		k.sleeves(true, k.cloth)
		k.barding(1, .309, false, k.cloth)
	case 95147:
		k.shoulders(1, 3, .196, roleHide)
		k.rosettes(5, .026)
		k.fringes(3, .126, k.pc)
	case 95148:
		k.shoulders(-1, 2, .179, roleHide)
		k.wrap(-1, .182, .186, .174, false, roleHide)
		k.rim(.086, k.metal)
	case 95149:
		k.crest(false, .058, .057, k.metal)
		k.wrap(1, .233, .166, .416, false, k.cloth)
	case 95150:
		k.shieldBand(-.076, .033, .076, .033, .011, roleHide)
		k.shieldBand(-.076, -.033, .076, -.033, .011, roleHide)
		k.highGrip()
	case 95151:
		k.helmGuard(.157, false)
		k.boss(.045)
	}
}
func (k *roleKit) prow() {
	k.shieldBand(-.093, -.028, .069, -.028, .014, roleIvory)
	k.shieldBand(.06, -.03, .092, .055, .015, roleIvory)
	k.shieldBand(.071, -.036, .11, -.018, .009, k.trim)
}
