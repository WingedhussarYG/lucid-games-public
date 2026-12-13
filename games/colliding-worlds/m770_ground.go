package main

import "math"

// Use the same articulated skeleton, gait, faces, hands and segmented clothing
// as the detailed public figures. The kit and its markings belong to the faction.
func (p fieldPainter) infantry(s *SFUnit, walk float64) {
	m := p.m
	r := s.Role
	b := .98
	if r == RHeavyInf || r == RElite || r == RAntiArmor {
		b = 1.16
	}
	uniform, vest, cap := p.base, p.shade, p.base
	if r == RMedic {
		vest = p.ivory
	}
	if r == RSniper {
		uniform = p.shade
		cap = uniform
	}
	if r == RLeader || r == RHero {
		cap = p.band
		uniform = p.base.Mix(p.dark, .42)
	}
	if r == RWorker {
		cap = hexc(0xc19032)
	}
	skin := hexc(0xbc8864)
	g := phPose(&SFCtx{Walk: walk, Atk: p.kick / .06, U: s, F: s.f}, r, b, false)
	pal := phPal{skin, uniform, p.shade, vest, p.band, p.dark, hexc(0x67513b), p.metal, p.canopy, p.band}
	phBody(m, &g, pal, uniform, uniform, p.shade.Mix(uniform, .53), p.dark)
	phCuirass(m, &g, vest, vest.Scale(.75), .28, .88, .022)
	phBelt(m, &g, p.dark, p.metal)
	phHelmet(m, &g, phHelmModern, cap, p.shade, p.canopy)
	if p.east {
		m.Cylinder(.019, 0, .927, .018, .102, 12, p.shade)
	} else {
		p.panel(.082, 0, .934, .083, .137, .017, cap)
	}
	if r == RLeader || r == RHero {
		p.panel(.103, 0, .96, .036, .044, .026, p.ivory)
	}
	p.bevel(-.125, 0, .55, .087, .176, .239, .023, p.shade)
	if r == RSniper {
		phCape(m, &g, .42, p.shade)
		phHelmet(m, &g, phHelmHood, uniform, p.shade, p.dark)
	}
	for i, k := range flank42 {
		p.rod(v3(.084, k*.054, .82), v3(.105, k*.074, .576), .014, p.dark)
		p.panel(.107, .069*k, .572, .045, .074, .093, p.base.Scale(.84))
		p.panel(-.004, k*.145*b, .739, .078, .043, .053, p.band)
		p.panel(g.knee[i].X+.04, g.knee[i].Y, .249, .045, .089, .078, vest)
		if r == RHeavyInf {
			phPauldron(m, &g, i, 1, .77, p.shade, p.metal)
		}
	}
	grip := g.grip(1)
	switch r {
	case RWorker:
		p.rod(grip.Sub(v3(0, 0, .09)), grip.Add(v3(.051, 0, .28)), .018, p.shade)
		p.panel(grip.X+.045, grip.Y, grip.Z+.25, .181, .051, .055, p.metal)
	case RMedic:
		p.bevel(.193, .134, .521, .094, .185, .142, .017, p.ivory)
		p.panel(.243, .133, .58, .009, .119, .028, hexc(0xa42a28))
		p.panel(.244, .133, .539, .011, .033, .111, hexc(0xa42a28))
	case RAntiArmor, RAntiAir:
		m.Rod(v3(-.247, -.163, .801), v3(.392-p.kick, -.143, .86), .056, .057, 9, p.shade)
		p.panel(.086, -.121, .762, .135, .052, .077, p.dark)
	case RSniper:
		phRifle(m, grip, v3(1, .21, .043), .737, p.shade, p.dark, p.metal)
	default:
		phRifle(m, grip, v3(1, .29, .056+p.kick), .469, p.shade, p.dark, p.metal)
	}
}
func (p fieldPainter) ground(s *SFUnit, j float64) {
	m := p.m
	r := s.Role
	id := s.Key
	mobile := id == "poza_v3" || id == "poza_v4"
	support := r == RTrader || r == RHarvester || r == RWorker || r == RSuicide
	wheeled := mobile || support || r == RLightVeh || id == "poza_ruronid" || id == "sofi_vufa"
	heavy := r == RSuper || r == RAssault
	l, w := .806, .413
	if heavy {
		l = .927
		w = .493
	}
	if wheeled {
		l = .856
		w = .359
	}
	if mobile {
		l = 1.089
	}
	if r == RBeast || r == RWalker {
		l = .59
		w = .343
	}
	// Each mission body has its own stance, not just a different roof.
	switch id {
	case "poza_mortar":
		l, w = .94, .372
	case "sofi_teforu":
		l, w = .961, .424
	case "sofi_pafuguz":
		l, w = 1.048, .423
	case "poza_v3":
		l, w = 1.214, .349
	case "poza_tizusik":
		l, w = .847, .446
	case "sofi_td":
		l, w = .926, .46
	case "poza_nido":
		l, w = .963, .528
	case "sofi_bruin":
		l, w = .889, .505
	case "poza_kozoman":
		l, w = .783, .478
	case "sofi_fortress":
		l, w = .972, .501
	case "poza_drone", "sofi_robot":
		l, w = .639, .36
	case "sofi_vufa":
		l, w = .991, .334
	case "sofi_loru", "poza_loru":
		l, w = .829, .325
	case "poza_fasane":
		l, w = .81, .367
	}
	c := p.base
	edge := p.shade
	if p.east {
		c = c.Mix(hexc(0x324943), .09+j*.26)
	} else {
		c = c.Mix(hexc(0x6e715e), j*.41)
	}
	if id == "sofi_teforu" || id == "sofi_fortress" {
		c = hexc(0x998d71)
	}
	if id == "sofi_shimmer" || id == "sofi_robot" {
		edge = hexc(0x46535c)
	}
	defer p.vehicleFinish42(s, l, w, !wheeled, c)
	p.fittings(s, l, w, !wheeled, c)
	if id == "sofi_shimmer" || r == RBeast {
		c = c.Mix(p.metal, .63)
	}
	p.bevel(-.01, 0, .108, l, w, .135, .074, edge)
	p.bevel(0, 0, .201, l*.95, w+.021, .078, .059, c)
	for _, k := range flank42 {
		y := k * (w*.5 + .022)
		n := 6
		rr := .079
		if heavy {
			n = 7
		}
		if wheeled {
			n = 3
			rr = .103
			if id == "poza_v3" {
				n = 5
				rr = .095
			} else if mobile || r == RMobileAA {
				n = 4
			}
			if r == RLightVeh {
				n = 2
			}
		}
		if !wheeled {
			p.bevel(-.024, y, .031, l+.027, .128, .155, .039, p.dark)
		}
		for i := 0; i < n; i++ {
			x := -.013 + (l-.158)*(float64(i)/float64(n-1)-.5)
			m.Rod(v3(x, y-.06*k, .105), v3(x, y+.068*k, .105), rr, rr, 10, p.dark)
			m.Rod(v3(x, y+.068*k, .105), v3(x, y+.081*k, .105), rr*.7, rr*.71, 9, edge)
			m.Rod(v3(x, y+.081*k, .105), v3(x, y+.087*k, .105), rr*.36, rr*.32, 7, p.metal)
			a := p.phase*2 + float64(i)
			p.panel(x+math.Cos(a)*rr*.48, y+.089*k, .098+math.Sin(a)*rr*.48, .012, .008, .013, c.Scale(1.22))
		}
		if !wheeled {
			p.panel(-.02, y, .181, l+.039, .145, .045, edge)
			for i := 0; i < 7; i++ {
				x := (float64(i) - 3) * l / 7
				p.panel(x-.022, y, .222, l/7-.008, .147, .032, c.Scale(.86+.14*float64((i+s.Age)%3)))
				p.panel(x-.019, y+.071*k, .175, l/7-.009, .012, .06, edge)
			}
		} else {
			for _, x := range flank42 {
				p.bevel(x*l*.337, y, .207, l*.3, .131, .039, .021, c)
			}
		}
		p.panel(l*.45, k*.14, .206, .062, .064, .039, p.dark)
		p.light(l*.493, k*.14, .239, .021, hexc(0xffe6a4))
		p.panel(-l*.37, y, .256, l*.14, .117, .016, p.band)
		p.rod(v3(-l*.458, y, .196), v3(-l*.49, y, .092), .018, edge)
	}
	for q := 0; q < 6; q++ {
		p.panel(-l*.401+.016*float64(q), 0, .28, .008, .205, .009, p.dark)
	}
	p.rod(v3(-.24, -.165, .263), v3(-.29, -.184, .538+.089*j), .007, p.dark)
	cab := func(x float64) {
		p.bevel(x, 0, .251, .245, w, .126, .042, c)
		p.bevel(x, 0, .376, .221, w-.019, .081, .026, p.canopy)
		p.panel(x+.114, 0, .364, .017, .017, .104, edge)
		p.bevel(x, 0, .455, .257, w+.012, .028, .026, c)
		if mobile {
			for i := 0; i < 5; i++ {
				p.panel(x-.083+.042*float64(i), 0, .485, .018, w-.062, .011, edge)
			}
		}
		for q := 0; q < 4; q++ {
			p.panel(x+.124, 0, .276+.021*float64(q), .009, .17, .01, p.dark)
		}
		for _, k := range flank42 {
			p.panel(x-.035, k*w*.51, .324, .124, .012, .038, p.band)
			p.rod(v3(x+.088, k*w*.45, .407), v3(x+.081, k*w*.66, .433), .01, p.metal)
		}
	}
	switch {
	case r == RArtillery || id == "poza_mortar":
		if mobile || id == "sofi_pafuguz" {
			cab(l * .337)
			p.bevel(-.141, 0, .264, .413, .319, .097, .047, p.shade)
			if id == "poza_v3" {
				m.Rod(v3(-.571, 0, .354), v3(.093, 0, .601), .096, .096, 10, p.ivory)
				m.Rod(v3(.093, 0, .601), v3(.284, 0, .673), .096, .003, 10, p.band)
				for _, k := range flank42 {
					m.Face(c, v3(-.537, 0, .396), v3(-.571, k*.165, .323), v3(-.36, 0, .454))
				}
			} else {
				for _, k := range flank42 {
					a, b := v3(-.431, k*.117, .395), v3(.093, k*.117, .614)
					if id == "poza_v4" {
						for _, off := range flank42 {
							shift := v3(0, off*.056, 0)
							m.Rod(a.Add(shift), b.Add(shift), .056, .056, 9, edge)
							m.Rod(b.Add(shift), b.Add(shift).Add(v3(.018, 0, .007)), .053, .052, 8, p.band)
						}
					} else {
						p.plate(c, .168, a.Add(v3(0, -.109, .09)), b.Add(v3(0, -.109, .09)), b.Add(v3(0, .109, .09)), a.Add(v3(0, .109, .09)))
						for i := 0; i < 3; i++ {
							for q := 0; q < 2; q++ {
								z := b.Add(v3(.004, .064*float64(i-1), .067*float64(q)-.029))
								m.Rod(z, z.Add(v3(.013, 0, .005)), .028, .026, 7, p.dark)
							}
						}
						for i := 1; i < 4; i++ {
							mid := lerp3(a, b, float64(i)/4)
							p.panel(mid.X, mid.Y, mid.Z+.089, .017, .226, .015, edge)
						}
					}
				}
			}
		} else {
			if p.east {
				m.Cylinder(-.146, 0, .26, .174, .218, 10, c)
				m.Cylinder(-.146, 0, .428, .047, .182, 10, p.shade)
				p.bevel(-.277, 0, .33, .194, .348, .096, .054, c)
			} else {
				p.bevel(-.133, 0, .254, .489, .392, .219, .059, c)
			}
			p.panel(-.302, 0, .408, .126, .398, .039, p.band)
			m.Cylinder(-.154, 0, .472, .031, .087, 9, edge)
			p.rod(v3(.014, 0, .391), v3(.263, 0, .502), .058, p.shade)
			p.rod(v3(.202, 0, .474), v3(.592-p.kick, 0, .644), .029, p.dark)
			p.rod(v3(.557-p.kick, 0, .629), v3(.641-p.kick, 0, .667), .046, p.metal)
			p.bevel(.271, .083, .279, .144, .143, .072, .021, p.canopy)
		}
	case r == RMobileAA:
		m.Cylinder(-.013, 0, .267, .12, .159, 10, edge)
		if id == "poza_ruronid" {
			cab(.272)
		}
		for _, k := range flank42 {
			for n := 0; n < 2; n++ {
				a := v3(-.173, .161*k, .329+.063*float64(n))
				d := v3(.297, 0, .163)
				if id == "poza_tizusik" {
					d = v3(.378, 0, .223)
				}
				m.Rod(a, a.Add(d), .043, .026, 7, c)
			}
		}
		m.Rod(v3(-.12, 0, .344), v3(-.12, 0, .595), .016, .016, 6, p.metal)
		dish := v3(-.12, 0, .587)
		axis := rotZ(v3(.072, 0, .04), p.phase)
		if id == "sofi_vufa" {
			p.bevel(-.117, 0, .529, .145, .342, .119, .022, edge)
			for i := 0; i < 6; i++ {
				p.panel(-.038, .05*float64(i)-.126, .54, .019, .035, .095, p.canopy)
			}
			p.panel(-.116, 0, .649, .137, .321, .014, p.band)
		} else if id == "poza_tizusik" {
			m.Dome(-.12, 0, .491, .138, .106, 11, edge)
			p.bevel(-.12, 0, .591, .144, .123, .026, .018, c)
			for _, k := range flank42 {
				p.bevel(-.151, k*.152, .378, .303, .113, .082, .023, p.shade)
			}
		} else {
			m.Rod(dish, dish.Add(axis), .04, .122, 10, p.metal)
		}
	case support || r == RLightVeh:
		cab(.251)
		switch {
		case r == RTrader:
			m.Rod(v3(-.421, 0, .392), v3(.08, 0, .392), .161, .161, 12, p.metal)
			m.Cylinder(-.17, 0, .54, .032, .081, 8, p.band)
		case r == RLightVeh:
			p.bevel(-.136, 0, .278, .363, .318, .081, .047, edge)
			m.Dome(-.137, 0, .354, .118, .101, 10, p.shade)
			p.rod(v3(-.13, 0, .426), v3(.185, 0, .49), .019, p.dark)
		default:
			for _, k := range flank42 {
				p.panel(-.156, .172*k, .266, .505, .032, .174, c)
				p.panel(-.156, .19*k, .38, .493, .008, .028, p.band)
			}
			for i := 0; i < 5; i++ {
				x := -.367 + .103*float64(i)
				p.panel(x, 0, .273, .092, .316, .062+j*.061, edge)
			}
			if id == "poza_fasane" {
				p.rod(v3(-.334, 0, .349), v3(-.468, 0, .65), .031, p.metal)
				p.panel(-.443, 0, .61, .139, .341, .027, c)
			}
		}
	case r == RWalker || r == RBeast:
		m.Dome(0, 0, .261, .174, .14, 10, c)
		for _, k := range flank42 {
			p.panel(.119, .066*k, .333, .074, .043, .052, p.canopy)
			p.rod(v3(.062, .093*k, .312), v3(.322, .136*k, .39), .022, edge)
		}
	case id == "poza_grinder":
		cab(-.117)
		for i := 0; i < 8; i++ {
			y := float64(i)*.072 - .248
			m.Rod(v3(.414, y-.033, .182), v3(.414, y+.032, .182), .137, .117, 8, edge)
			p.panel(.524, y, .187, .064, .04, .063, p.metal)
		}
	default:
		z := .412
		rad := .203
		if heavy {
			rad = .246
			z += .071
		}
		if id == "sofi_td" {
			p.bevel(.019, 0, .273, .548, .347, .107, .043, edge)
			z = .354
		} else if p.east {
			m.Dome(-.079, 0, .251, rad, z-.20, 14, c)
			m.Cylinder(-.061, 0, z-.026, .059, rad*.71, 12, edge)
		} else {
			p.bevel(-.086, 0, .268, .505, rad*1.92, z-.254, .079, c)
			p.bevel(-.162, 0, z, .307, rad*1.72, .051, .035, edge)
		}
		if id == "sofi_fortress" {
			p.bevel(-.121, 0, z-.025, .571, .419, .086, .031, p.shade)
			for _, k := range flank42 {
				p.panel(-.169, k*.211, z, .415, .056, .068, c)
			}
		}
		for _, k := range flank42 {
			p.panel(-.12, k*.171, z-.06, .239, .057, .054, p.band)
			for i := 0; i < 3; i++ {
				x := -.206 + .079*float64(i)
				p.panel(x, k*.177, z-.009, .061, .063, .034, c)
			}
		}
		m.Cylinder(-.128, .062, z+.037, .036, .071, 10, p.base)
		p.panel(-.082, -.082, z+.031, .08, .071, .066, edge)
		p.panel(-.034, -.082, z+.064, .012, .057, .024, p.canopy)
		n := 1
		if id == "poza_nido" || id == "sofi_sovizog" {
			n = 2
		}
		for i := 0; i < n; i++ {
			y := (float64(i) - .5*float64(n-1)) * .113
			a := v3(.053, y, z-.049)
			b := v3(.563+j*.134-p.kick, y, z-.016)
			p.rod(a, lerp3(a, b, .45), .048, edge)
			p.rod(lerp3(a, b, .39), b, .024, p.dark)
			p.rod(lerp3(a, b, .845), b, .034, p.metal)
		}
		if id == "sofi_beamtank" {
			m.Dome(-.043, 0, z+.067, .087, .059, 9, p.canopy)
		}
		if id == "poza_hammer" {
			for _, y := range flank42 {
				m.Rod(v3(-.423, .144*y, .304), v3(-.286, .144*y, .304), .058, .058, 8, p.metal)
			}
		}
		if id == "sofi_shimmer" {
			p.rod(v3(-.189, 0, z), v3(-.167, 0, z+.178), .02, p.metal)
			p.panel(-.168, 0, z+.169, .112, .223, .021, c)
		}
	}
}

// Fit different mission bodies on top of the common chassis. Details that span
// a moving part stay in its coordinate frame and do not change the game stats.
func (p fieldPainter) fittings(s *SFUnit, l, w float64, tracked bool, c RGB) {
	id := s.Key
	m := p.m
	for _, k := range flank42 {
		y := k * (w*.5 + .022)
		if tracked {
			for i := 0; i < 7; i++ {
				x := -.022 + (float64(i)-3)*l/7
				p.bevel(x, y, .254, l/7-.019, .099, .014, .012, c.Scale(.79+.11*float64(i%3)))
				p.panel(x+.026, y+.026*k, .268, .01, .024, .006, p.metal)
				p.panel(x, y+.079*k, .173, .071, .011, .019, p.metal)
			}
			for i := 0; i < 3; i++ {
				x := l*.298 + .053*float64(i)
				p.rod(v3(x, k*.038, .282), v3(x-.049, k*.165, .282), .009, p.shade)
			}
			m.Cylinder(l*.33, k*.129, .28, .008, .022, 8, p.metal)
			p.rod(v3(l*.42, k*.159, .278), v3(l*.422, k*.051, .279), .01, c.Scale(1.27))
		} else if s.Role != RMobileAA && id != "poza_v3" && id != "poza_v4" {
			p.panel(.25, 0, .484, .191, w-.048, .006, p.shade)
			for i := 0; i < 5; i++ {
				p.panel(.186+.034*float64(i), 0, .49, .01, w-.093, .008, c.Scale(1.19))
			}
			p.panel(.252, y*.925, .279, .148, .022, .016, p.metal)
			p.rod(v3(.299, y*.941, .348), v3(.31, y*.98, .468), .008, p.shade)
			p.panel(.335, y*1.194, .406, .025, .017, .052, p.dark)
			p.panel(.267, y*.86, .485, .08, .033, .015, p.band)
		}
		p.panel(-l*.46, y, .138, .024, .048, .031, hexc(0xc1452e))
	}
	switch id {
	case "poza_drone":
		for _, k := range flank42 {
			for i := 0; i < 3; i++ {
				x := float64(i-1) * .222
				m.TubePath([]V3{v3(.47*x, k*.13, .31), v3(x, k*.319, .327), v3(1.38*x, k*.403, .036)}, .036, .019, 6, p.metal)
				p.bevel(x, k*.319, .311, .084, .071, .049, .021, p.band)
			}
		}
	case "poza_dovagi":
		for _, k := range flank42 {
			p.bevel(-.095, k*.165, .288, .232, .102, .113, .031, p.shade)
		}
		m.Torus(v3(0, 0, .385), v3(0, 0, 1), .143, .014, 12, 5, p.metal)
	case "poza_maserar":
		for i := -1; i <= 1; i++ {
			y := float64(i) * .097
			m.Rod(v3(-.394, y, .443), v3(.074, y, .443), .048, .048, 9, p.metal)
		}
		for _, x := range []float64{-.32, -.004} {
			p.panel(x, 0, .489, .043, .319, .019, p.band)
		}
	case "sofi_loru", "poza_loru":
		x := -.246
		p.bevel(x, 0, .396, .22, .234, .088, .028, c)
		p.rod(v3(x, 0, .459), v3(-.056, 0, .684), .042, p.metal)
		p.rod(v3(-.056, 0, .684), v3(-.396, 0, .658), .029, p.band)
		p.rod(v3(-.397, 0, .657), v3(-.398, 0, .511), .007, p.dark)
		m.Torus(v3(-.397, 0, .499), v3(0, 1, 0), .024, .008, 9, 5, p.metal)
	case "sofi_miner", "poza_harvester":
		for _, k := range flank42 {
			for i := 0; i < 5; i++ {
				p.panel(-.358+.099*float64(i), k*.192, .32, .023, .023, .204, c)
			}
			p.panel(-.15, k*.177, .499, .535, .042, .027, p.metal)
		}
		p.bevel(-.152, 0, .425, .48, .316, .047, .022, p.shade)
		for i := 0; i < 4; i++ {
			m.Dome(-.313+.109*float64(i), 0, .459, .093, .073, 7, p.metal)
		}
	case "sofi_great_suit":
		p.bevel(-.094, 0, .401, .233, .312, .153, .053, c)
		p.bevel(-.034, 0, .553, .194, .213, .064, .031, p.canopy)
		p.rod(v3(-.147, 0, .548), v3(-.243, 0, .768), .014, p.metal)
	case "poza_kozoman", "sofi_bruin":
		for _, k := range flank42 {
			for i := 0; i < 4; i++ {
				x := -.203 + .091*float64(i)
				p.bevel(x, k*.191, .319, .088, .082, .084, .016, c.Scale(.81+.12*float64(i%2)))
				p.panel(x, k*.195, .406, .038, .014, .006, p.metal)
			}
		}
	case "poza_neroku":
		for _, k := range flank42 {
			p.rod(v3(.268, k*.192, .227), v3(.434, k*.231, .112), .023, p.metal)
			p.rod(v3(.401, k*.01, .143), v3(.477, k*.323, .146), .077, c)
		}
	case "sofi_vozake":
		p.bevel(-.235, 0, .421, .261, .376, .113, .048, p.shade)
		for i := 0; i < 4; i++ {
			p.panel(-.235, .09*float64(i)-.135, .536, .224, .057, .021, c)
		}
	case "sofi_fortress":
		for _, k := range flank42 {
			p.bevel(-.104, k*.234, .489, .446, .102, .119, .027, c)
			for i := 0; i < 4; i++ {
				p.panel(-.262+.1*float64(i), k*.287, .534, .056, .012, .029, p.canopy)
			}
		}
	case "sofi_sovizog", "poza_nido":
		for _, k := range flank42 {
			p.bevel(-.163, k*.202, .469, .265, .127, .104, .043, p.shade)
			for i := 0; i < 3; i++ {
				p.panel(-.245+.086*float64(i), k*.201, .574, .071, .113, .029, c)
			}
		}
	case "sofi_teforu", "poza_mortar":
		for _, k := range flank42 {
			m.Rod(v3(-.268, .201*k, .387), v3(-.043, .201*k, .387), .043, .043, 8, p.shade)
			p.panel(-.183, k*.135, .481, .251, .049, .022, p.metal)
			for i := 0; i < 4; i++ {
				p.panel(-.26+.054*float64(i), k*.133, .502, .011, .052, .01, p.dark)
			}
		}
		if p.east {
			m.Torus(v3(-.154, 0, .51), v3(0, 0, 1), .092, .019, 11, 5, p.metal)
			m.Cylinder(-.154, 0, .511, .024, .069, 9, p.dark)
		}
	case "poza_v4", "poza_v3", "sofi_pafuguz":
		for _, k := range flank42 {
			p.rod(v3(-.253, k*.149, .286), v3(-.079, k*.123, .499), .024, p.metal)
			p.bevel(-.293, k*.199, .253, .215, .098, .115, .016, c)
			p.panel(-.292, k*.25, .285, .174, .014, .04, p.band)
			for i := 0; i < 3; i++ {
				p.panel(-.353+.061*float64(i), k*.25, .264, .012, .018, .097, p.shade)
			}
		}
	}
}

// Vehicle-specific bodywork. Painted markings, equipment bags, roof profiles
// and glazing are legible even when individual wheel spokes disappear.
func (p fieldPainter) vehicleFinish42(s *SFUnit, l, w float64, tracked bool, c RGB) {
	m := p.m
	dark := c.Scale(.66)
	light := c.Scale(1.23)
	for _, k := range flank42 {
		y := k * (w/2 + .093)
		if tracked {
			p.plate(c.Scale(.86), .028, v3(.219, k*.026, .292), v3(.214, k*(w*.48), .29), v3(l*.498, k*(w*.371), .23), v3(l*.52, k*.023, .23))
			for i := 0; i < 4; i++ {
				x := -l*.37 + float64(i)*.051
				p.panel(x, k*.124, .282, .035, .089, .013, dark)
				p.rod(v3(x-.011, k*.082, .298), v3(x-.011, k*.161, .298), .006, light)
			}
			if s.Role != RWalker && s.Role != RBeast {
				for i := 0; i < 5; i++ {
					x := (float64(i) - 2) * l * .164
					d := .098 + .018*float64((i+s.Age)%2)
					col := c
					if (i+s.Age)%3 == 0 {
						col = dark
					}
					p.bevel(x-.021, y, .263-d, l*.157, .022, d, .006, col)
					p.panel(x-.021, y+k*.014, .237, .064, .01, .014, light)
					if i == 2 {
						p.panel(x-.024, y+k*.017, .172, l*.1, .013, .045, p.band)
					}
				}
				p.rod(v3(-.21, k*.216, .272), v3(-.366, k*.211, .275), .022, dark)
			}
		} else {
			p.panel(.015, y-k*.028, .105, .151, .043, .079, p.shade)
			for i := 0; i < 3; i++ {
				p.panel(-.033+.045*float64(i), y, .115, .018, .013, .055, c)
			}
			p.panel(l*.476, k*.073, .18, .054, .095, .035, p.metal)
			p.panel(l*.472, k*.141, .221, .032, .044, .031, p.ivory)
		}
	}
	switch s.Key {
	case "poza_hammer":
		for _, k := range flank42 {
			for i := 0; i < 5; i++ {
				a := float64(i)*.44 - .12
				p.bevel(-.072+.17*math.Cos(a), k*.169*math.Sin(a), .369, .079, .061, .057, .014, c)
			}
			p.rod(v3(-.193, k*.13, .408), v3(-.317, k*.13, .403), .042, hexc(0x6a5e41))
			p.rod(v3(-.261, k*.13, .408), v3(-.274, k*.13, .407), .045, p.dark)
		}
		p.rod(v3(-.17, .09, .423), v3(-.21, .096, .615), .007, p.shade)
	case "sofi_bruin", "sofi_td", "sofi_beamtank":
		for _, k := range flank42 {
			depth := .207
			if s.Key == "sofi_td" {
				depth = .179
			}
			p.plate(c, .102, v3(.174, k*.038, .382), v3(.007, k*depth, .437), v3(-.202, k*depth, .435), v3(-.243, k*.032, .417))
			p.panel(-.268, k*.144, .443, .16, .084, .028, dark)
			for j := 0; j < 3; j++ {
				p.panel(-.322+.048*float64(j), k*.144, .472, .019, .073, .008, light)
			}
			p.bevel(.276, k*.13, .276, .148, .094, .034, .027, c)
		}
		if s.Key == "sofi_td" {
			p.rod(v3(-.22, 0, .421), v3(-.32, 0, .454), .056, p.metal)
		}
	case "poza_mortar", "sofi_teforu", "sofi_pafuguz", "poza_v4", "poza_v3":
		for _, k := range flank42 {
			for i := 0; i < 3; i++ {
				p.panel(-l*.424, k*(.144+.042*float64(i)), .237, .123, .023, .064, dark)
			}
			p.panel(-l*.482, k*.148, .164, .016, .062, .03, hexc(0xbd3b17))
			p.rod(v3(-l*.364, k*.232, .231), v3(-l*.26, k*.232, .285), .011, p.metal)
		}
		if s.Key == "sofi_teforu" {
			p.bevel(-.194, 0, .493, .192, .221, .039, .032, p.shade)
			m.Cylinder(-.173, .019, .531, .029, .065, 9, c)
			for i := 0; i < 4; i++ {
				p.panel(-.321, .073*float64(i)-.113, .477, .078, .019, .011, dark)
			}
			p.rod(v3(-.271, -.131, .479), v3(-.334, -.131, .654), .006, p.metal)
		}
		if s.Key == "poza_v4" {
			p.bevel(-.294, 0, .326, .247, .433, .11, .045, dark)
			for i := 0; i < 3; i++ {
				p.panel(-.357+.062*float64(i), 0, .438, .024, .412, .026, c)
			}
		}
	case "sofi_miner":
		p.bevel(-.306, 0, .506, .253, .392, .05, .02, c)
		for i := 0; i < 4; i++ {
			p.panel(-.38+.05*float64(i), 0, .556, .012, .354, .009, p.shade)
		}
	case "sofi_loru":
		p.bevel(-.103, 0, .423, .353, .315, .125, .047, hexc(0x877957))
		for _, k := range flank42 {
			p.panel(-.136, k*.152, .465, .261, .019, .035, p.ivory)
		}
	case "sofi_fortress":
		p.bevel(-.147, 0, .512, .361, .313, .103, .051, dark)
		m.Cylinder(-.132, 0, .607, .042, .116, 10, c)
		for _, k := range flank42 {
			p.rod(v3(-.198, k*.148, .59), v3(-.264, k*.146, .731), .009, p.shade)
			p.panel(-.104, k*.221, .611, .378, .073, .026, p.band)
		}
	}
}
