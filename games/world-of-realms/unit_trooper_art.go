package main

import "math"

func (k *roleKit) quiver(a, b V3, bolts bool) {
	k.SetMat(MatFlat)
	k.Rod(a, b, .025, .038, 7, roleHide)
	k.Rod(lerp3(a, b, .84), lerp3(a, b, .94), .039, .04, 7, k.trim)
	d := b.Sub(a).Norm()
	w := d.Cross(v3(0, 1, 0)).Norm()
	for i := -1; i <= 1; i++ {
		j := float64(i)
		t := b.Add(w.Mul(.019 * j))
		q := t.Add(d.Mul(.095 - .015*math.Abs(j))).Add(w.Mul(.013 * j))
		k.Rod(t, q, .004, .003, 4, roleIvory)
		if bolts {
			k.Rod(q, q.Add(d.Mul(.026)), .01, .001, 4, hexc(0xb38a4b))
		} else {
			k.Face(roleIvory, lerp3(t, q, .52), q, q.Add(w.Mul(.012)), lerp3(t, q, .76).Add(w.Mul(.012)))
		}
	}
}
func (k *roleKit) bowcase(side float64) {
	k.SetMat(MatFlat)
	a, b, c := v3(-.041, side*.139, -.148), v3(-.219, side*.152, .019), v3(-.321, side*.177, .149)
	k.Rod(a, b, .02, .043, 7, roleHide)
	k.Rod(lerp3(a, b, .91), b, .044, .045, 7, k.trim)
	q := lerp3(b, c, .5).Add(v3(.01, .02*side, .013))
	k.Rod(b, q, .012, .009, 5, k.st.Wood)
	k.Rod(q, c, .009, .005, 4, k.st.Wood)
}
func (k *roleKit) darts(a, b V3, spread float64) {
	k.SetMat(MatFlat)
	k.Rod(a, b, .024, .033, 7, roleHide)
	k.Rod(lerp3(a, b, .81), b, .036, .036, 7, k.trim)
	for _, d := range []float64{-1, 1} {
		p := b.Add(v3(0, .017*d, 0))
		q := p.Add(b.Sub(a).Norm().Mul(.173)).Add(v3(-.034*math.Abs(k.step), d*spread, .014*d))
		k.Rod(p, q, .008, .007, 5, k.st.Wood)
		k.Rod(q, q.Add(q.Sub(p).Norm().Mul(.055)), .015, .001, 5, k.metal)
	}
}
func (k *roleKit) pennon() {
	// The lance is vertical at rest, level in the couched pose.
	dir := v3(.05, -.02, 1).Norm()
	if k.pose.fight {
		dir = v3(1, -.08, .3).Norm()
	}
	p := k.right.Add(dir.Mul(.39 * k.ws))
	k.SetMat(MatCloth)
	for _, d := range []float64{-1, 1} {
		q := p.Add(dir.Mul(.039 * d))
		k.Face(k.cloth, q, q.Add(dir.Mul(.031)), q.Add(v3(-.084, -.079, -.067-.022*d)))
	}
}
func (k *roleKit) veteranDarts() {
	switch k.st.Civ {
	case "zhongyuan", "jurchen_jin":
		k.darts(v3(.009, -.085, -.116), v3(-.099, -.108, .075), .048)
		k.shoulders(1, 1, .157, k.metal)
	case "nihon":
		k.darts(v3(.041, .102, -.081), v3(-.077, .136, .088), .024)
		k.sleeves(false, k.metal)
	case "ulus", "bengal":
		a := k.left.Add(v3(.106, .014, -.082))
		k.darts(a, a.Add(v3(-.149, 0, .142)), .027)
		if k.st.Civ == "ulus" {
			k.wrap(0, .184, .156, .157, false, k.cloth)
		} else {
			k.sleeves(false, roleHide)
		}
	case "haedong":
		k.sleeves(false, k.metal)
		k.darts(v3(-.069, .064, -.081), v3(-.101, .029, .128), .077)
	case "tawantin":
		k.sash(1, k.cloth)
		k.darts(v3(-.074, -.058, -.049), v3(-.096, .064, .151), .038)
		if k.pose.fight && k.pose.attack == 0 {
			k.er = v3(-.108, -.142, .229)
			k.right = v3(-.127, -.021, .295)
		}
	case "manden", "arauco":
		k.darts(v3(-.084, .076, -.055), v3(-.143, -.065, .116), .028)
		k.wrap(1, .198, .157, .189, false, k.cloth)
	case "nusantara":
		k.darts(v3(.029, -.092, -.091), v3(-.083, -.132, .081), .034)
		k.rim(.085, roleHide)
	case "khitan_liao":
		k.helmGuard(.124, false)
		k.darts(v3(-.077, .082, -.054), v3(-.104, -.065, .151), .017)
	case "tupinamba":
		k.plume(2, .079, .121, .477, k.trim)
		k.darts(v3(-.068, -.04, -.088), v3(-.126, .025, .072), .038)
	default:
		k.darts(v3(-.066, -.063, -.072), v3(-.106, .022, .124), .023)
	}
}

// Build the bow and its string as one moving assembly. Resting tips are
// shortened below the grip if necessary to stay clear of the ground.
func (k *roleKit) bow(l *Look) {
	if l.Weapon != WBow && l.Weapon != WLongbow {
		return
	}
	// The generic bow includes a hand-relative quiver, which would slide
	// during the draw. Replace it only on this local rendering copy.
	l.Weapon = WNone
	c := k.left
	n := k.right
	h := .178
	bend, recurve := .069, .018
	switch k.id {
	case aImpBowman:
		h = .298
		bend = .118
		switch k.st.Civ {
		case "shuhan", "hatti":
			k.quiver(v3(-.067, .045, -.064), v3(-.179, -.037, .226), false)
		case "caowei", "aulac", "dongwu":
			k.quiver(v3(.036, -.081, -.034), v3(-.215, -.121, .048), false)
			if k.st.Civ == "caowei" {
				k.shoulders(-1, 1, .131, k.metal)
			}
		case "achaemenid", "babylon":
			k.quiver(v3(.027, -.091, -.093), v3(-.157, -.128, .067), false)
			k.bundle(v3(-.027, -.102, -.123), v3(-.211, -.135, .081), .025, k.st.Wood)
			recurve = .056
		case "paurava", "ashur", "phoenicia", "silla":
			k.quiver(v3(-.071, .047, -.063), v3(-.107, -.078, .24), false)
			k.sleeves(false, roleHide)
			h = .318
		case "gojoseon", "yinshang", "knossos":
			k.quiver(v3(.014, -.105, -.089), v3(-.182, -.135, .037), false)
			recurve = .057
		case "kemet":
			k.sash(-1, roleHide)
			k.quiver(v3(-.073, -.052, -.036), v3(-.109, .087, .263), false)
		case "goguryeo":
			k.shoulders(-1, 2, .146, k.metal)
			recurve = .064
			k.quiver(v3(-.067, .03, -.081), v3(-.148, -.058, .199), false)
		default:
			k.quiver(v3(-.062, .029, -.059), v3(-.126, -.054, .234), false)
		}
		if k.pose.fight {
			c.X += .033
			c.Y += .017
			if k.st.Civ == "goguryeo" {
				c.Y += .032
			}
			k.left = c
		}
	case 1968:
		h = .221
		for _, d := range []float64{-1, 1} {
			k.quiver(v3(-.072, d*.022, -.035), v3(-.119, d*.102, .208), false)
		}
	case 11: // mounted archer with bow case and spare saddle quiver
		h = .232
		recurve = .051
		k.bowcase(1)
		k.quiver(v3(-.075, .043, .003), v3(-.101, -.085, .243), false)
		k.quiver(v3(-.082, -.151, -.154), v3(-.25, -.172, .043), false)
		if k.pose.fight && k.pose.attack == 0 {
			n = v3(-.12, -.115, .326)
			k.right = n
			k.er = v3(-.085, -.165, .207)
		}
	case aHorseArcher:
		k.quiver(v3(-.036, -.115, -.125), v3(-.206, -.148, -.012), false)
		k.wrap(0, .23, .154, .183, false, k.cloth)
	default:
		k.quiver(v3(.038, -.085, -.054), v3(-.111, -.113, .043), false)
	}
	k.SetMat(MatPlank)
	top, bottom := h, h
	if !k.pose.sit {
		bottom = math.Min(bottom, c.Z+.301)
	}
	at := func(t float64) V3 {
		u := math.Abs(t)
		x := -bend*u*u + recurve*math.Max(0, (u-.76)/.24)
		return c.Add(v3(x, 0, t*ternF(t > 0, top, bottom)))
	}
	for i := -6; i < 6; i++ {
		a, b := at(float64(i)/6), at(float64(i+1)/6)
		k.Rod(a, b, .009, .008, 5, ternRGB(i < -4 || i >= 4, k.trim, roleHide))
	}
	k.SetMat(MatFlat)
	if !k.pose.fight || (k.id == 11 && k.pose.attack == 0) {
		k.Rod(at(-1), at(1), .002, .002, 3, roleIvory)
		return
	}
	k.Rod(at(1), n, .002, .002, 3, roleIvory)
	k.Rod(at(-1), n, .002, .002, 3, roleIvory)
	d := c.Sub(n).Norm()
	tip := c.Add(d.Mul(.092))
	k.Rod(n, tip, .004, .003, 4, roleHide)
	if k.id == 1968 {
		k.Rod(tip, tip.Add(d.Mul(.047)), .015, .003, 6, roleIron)
		if k.pose.attack >= .99 {
			k.Glow(hexc(0xff9231), tip.Sub(v3(0, .014, 0)), tip.Add(v3(0, .014, 0)), tip.Add(v3(-.018, 0, .056)))
		}
	}
}
func (k *roleKit) priest(l *Look) {
	switch k.st.Civ {
	case "goguryeo":
		k.sleeves(true, k.cloth)
	case "baekje":
		k.cloakAndClasp(-1, k.cloth)
	case "silla":
		l.Weapon = WNone
		p := k.right.Add(v3(.011, 0, .243))
		k.Rod(v3(k.right.X, k.right.Y, -.315), p, .012, .009, 6, roleHide)
		k.SetMat(MatMetal)
		for j := -1; j <= 1; j++ {
			q := p.Add(v3(.049*float64(j), 0, .044-.029*math.Abs(float64(j))))
			r := ternF(j == 0, .048, .025)
			for i := 0; i < 10; i++ {
				a, b := float64(i)*math.Pi/5, float64(i+1)*math.Pi/5
				k.Rod(q.Add(v3(math.Cos(a)*r, 0, math.Sin(a)*r)), q.Add(v3(math.Cos(b)*r, 0, math.Sin(b)*r)), .005, .005, 4, k.trim)
			}
		}
	case "zhongyuan", "ulus":
		l.Weapon = WNone
		k.wrap(ternF(k.st.Civ == "ulus", -1, 0), .185, .158, .19, false, k.cloth)
		p := k.right.Add(v3(0, 0, .153))
		k.Rod(k.right.Add(v3(0, 0, ternF(k.st.Civ == "ulus", -.32, -.111))), p, .011, .009, 6, roleHide)
		k.Sphere(p.X, p.Y, p.Z, .024, 5, k.trim)
	case "gothia":
		k.wrap(0, .166, .145, .198, false, k.cloth)
		k.el = v3(.015, .124, .125)
		k.left = v3(.136, .075, .154)
		k.Frustum(.136, .075, .164, .044, .033, .062, 9, roleHide)
	case "comuni":
		k.sash(1, k.trim)
		k.el = v3(.014, .138, .153)
		k.left = v3(.109, .079, .108)
		k.Box(.071, .031, .111, .117, .142, .254, roleHide, roleIvory)
	}
}

func (k *roleKit) trooper(l *Look) {
	switch k.id {
	case 6:
		k.veteranDarts()
	case 11, aBowman, aImpBowman, aHorseArcher, 1968:
		k.bow(l)
	case 546:
		switch k.st.Civ {
		case "zhongyuan":
			k.chestStraps(2, .012, roleHide)
			k.shoulders(0, 1, .139, k.metal)
		case "nihon":
			k.shoulders(0, 1, .149, k.metal)
			k.band(.368, .107, .011, k.metal)
		case "ulus":
			k.mapCase(-1)
			k.shoulders(0, 1, .138, k.metal)
			k.chestStraps(1, .027, roleHide)
		case "haedong":
			k.sleeves(false, k.metal)
			k.band(.007, .106, .046, k.metal)
			for _, d := range []float64{-1, 1} {
				k.Rod(v3(.27, d*.108, -.073), v3(.355, -d*.053, -.205), .012, .012, 5, roleHide)
			}
		case "jurchen_jin":
			k.helmGuard(.106, false)
			k.chanfron(k.metal)
		case "khitan_liao":
			k.shoulders(0, 2, .133, k.metal)
			k.saddleBags(1)
		default:
			k.chestStraps(2, .012, roleHide)
		}
	case 283:
		k.crinet(4, .092, k.metal)
		switch k.st.Civ {
		case "ulus":
			k.sleeves(false, k.metal)
		case "jurchen_jin":
			k.chestStraps(3, .028, k.metal)
		case "khitan_liao":
			k.shoulders(0, 2, .172, k.metal)
		}
	case aHeavyHorseArcher:
		// Armoured bowmen have a layered shooting sleeve, the other arm
		// free to reach the spare shafts by the saddle.
		k.shoulders(1, 2, .148, k.metal)
		k.quiver(v3(-.09, -.144, -.136), v3(-.243, -.157, .036), false)
		if k.st.Civ == "hatti" {
			k.helmGuard(.088, true)
		} else {
			k.sash(-1, roleHide)
		}
	case aCamel2:
		k.shoulders(0, 2, .147, k.metal)
		k.frontPlate(k.metal)
		for _, d := range []float64{-1, 1} {
			a, b := v3(-.09, .092*d, -.054), v3(-.199, .123*d, -.182+.017*k.step*d)
			k.Rod(a, b, .013, .013, 5, roleHide)
			if k.st.Civ == "palmyra" {
				k.pack(b, roleHide)
			} else {
				k.bundle(b.Add(v3(0, 0, -.048)), b.Add(v3(.029, 0, .077)), .045, k.cloth)
			}
		}
	case 9243:
		// Shoulder lames and overlapping plates over the existing neck
		// armour. Keep the same head armour, gait and plain lance.
		k.trim = hexc(0xab3429)
		k.shoulders(0, 3, .159, hexc(0xc49249))
		k.crinet(5, .094, hexc(0x5c6068))
	case aCataphract:
		k.crinet(6, .091, k.metal)
		k.chanfron(k.metal)
		k.barding(5, .305, false, k.metal)
	case aCenturion:
		if k.st.Civ == "silla" {
			k.plume(2, .057, .138, .497, roleRed)
			k.shoulders(0, 3, .148, k.metal)
			k.band(-.034, .107, .068, k.metal)
			if !k.pose.fight {
				k.left.Z += .077
			}
		} else {
			k.shoulders(0, 2, .155, k.metal)
			k.tails(v3(-.063, 0, .439), 3, .239, .032, roleRed)
			if l.Shield > 0 {
				k.Face(k.cloth, k.shieldPoint(-.053, -.052), k.shieldPoint(.053, -.052), k.shieldPoint(.042, -.182), k.shieldPoint(-.042, -.182))
			}
		}
	case aClub, aAxe:
		switch k.st.Civ {
		case "shuhan":
			k.tails(v3(-.061, .041, .042), 2, .188, .072, k.cloth)
		case "caowei":
			k.band(.019, .09, .034, k.cloth)
			k.sash(-1, k.pc)
		case "dongwu":
			k.wrap(1, .147, .128, .121, false, k.cloth)
			k.rim(.081, k.trim)
		}
	case 751, 752, 753:
		if k.st.Civ == "tawantin" {
			k.plume(1, .087, 0, .451, k.trim)
			k.wrap(0, .177, .14, .192, false, k.cloth)
		} else {
			k.pack(v3(-.088, .021, .085), roleHide)
			k.darts(v3(-.078, -.085, -.06), v3(-.129, -.073, .151), .048)
		}
	case aPriest:
		k.priest(l)
	case 879:
		k.SetMat(MatCloth)
		for r := 0; r < 4; r++ {
			for j := 0; j < 4; j++ {
				x, y, z := .067, -.065+.032*float64(j), .077+.043*float64(r)
				k.Face(ternRGB((r+j)%2 == 0, roleIron, roleIvory), v3(x, y, z), v3(x, y+.032, z), v3(x, y+.032, z+.043), v3(x, y, z+.043))
			}
		}
		for _, d := range []float64{-1, 1} {
			k.Rod(v3(.07, .062*d, .244), v3(.076, 0, .167), .012, .012, 4, roleRed)
		}
		axis := lerp3(v3(.25, -.05, 1).Norm(), v3(1, 0, .12).Norm(), k.pose.attack).Norm()
		if !k.pose.fight {
			axis = v3(.05, -.02, 1).Norm()
		}
		for _, t := range []float64{.085, .138} {
			k.Rod(k.right.Add(axis.Mul(t)), k.right.Add(axis.Mul(t+.026)), .013, .013, 6, roleRed)
		}
	case aImmortal, aImmortalE:
		k.sash(1, roleHide)
		k.shoulders(-1, 1, .137, k.cloth)
	case aEpibatai, aEpibataiE:
		k.wrap(-1, .172, .147, .166, false, k.cloth)
	case 9287:
		k.band(.372, .066, .019, roleHide)
		k.band(.018, .094, .013, roleHide)
		if k.pose.fight {
			t := 1 - k.pose.attack
			k.left = lerp3(k.left, v3(-.027, .112, -.029), t)
			k.el = lerp3(k.el, v3(.025, .149, .113), t)
		}
	case 9291:
		k.scabbards(1)
		k.rim(.087, hexc(0xc28e4a))
		if k.anim == 0 {
			k.highGrip()
		}
	case 9273:
		k.wrap(1, .157, .152, .122, false, k.cloth)
		k.pack(v3(-.091, -.023, .044), roleHide)
		k.Ellipsoid(v3(-.04, -.098, -.071), v3(-.023, -.102, .062), .043, 7, roleHide)
		k.watch()
	case 9247, 9293:
		if k.id == 9247 {
			k.collar(2, k.metal)
			k.quiver(v3(.021, -.103, -.103), v3(-.192, -.139, .063), true)
		} else {
			for _, d := range []float64{-1, 1} {
				k.quiver(v3(.03, d*.091, -.125), v3(-.117, d*.11, -.006), true)
			}
		}
		w := k.ws * l.WLen
		if w == 0 {
			w = k.ws
		}
		c := lerp3(k.left, k.right, .5).Add(v3(.02, 0, .02).Mul(k.ws))
		for _, d := range []float64{-1, 1} {
			k.Rod(c.Add(v3(.071, .05*d, .005).Mul(w)), c.Add(v3(.062, .102*d, .005).Mul(w)), .012, .011, 6, k.trim)
		}
	}
}
