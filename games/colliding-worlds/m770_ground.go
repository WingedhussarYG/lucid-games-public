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
	c := p.base
	edge := p.shade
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
			if mobile || r == RMobileAA {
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
			p.bevel(-.133, 0, .254, .489, .392, .219, .059, c)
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
		m.Rod(dish, dish.Add(axis), .04, .122, 10, p.metal)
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
