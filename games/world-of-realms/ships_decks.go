package main

import "math"

// All measurements use the finished hull, after the shipwright has chosen
// freeboard, flare and beam. The lane stays clear from amidships to the bow.
func civilianDeck(m *Mesh, h *hull, st *ArtStyle, pc RGB, kind string, arch shipArch) {
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	if arch == aBalsa {
		// The raft is logs under a separate board floor, not a curved hull.
		floor := *h
		floor.L, floor.W, floor.H = h.L*.9, h.W*1.1, .125
		h = &floor
	}
	if kind == "transport" {
		boardingDeck(m, h, st.Civ, pc, arch)
	} else {
		tradeDeck(m, h, st.Civ, pc, arch)
	}
}

func boardingDeck(m *Mesh, h *hull, civ string, pc RGB, arch shipArch) {
	L, W, H := h.L, h.W, h.H
	wood, edge := h.wood.Mix(hexc(0xd9b27d), .52), h.wood.Scale(.62)
	m.Begin(1)
	if arch == aBalsa {
		for _, s := range []float64{-1, 1} {
			x := s * L * .66
			m.Box(x-.052, -W*.72, H-.044, x+.052, W*.72, H-.009, edge, wood)
			for _, y := range []float64{-.12, .12} {
				m.Rod(v3(x-.05, y, H-.005), v3(x+.05, y, H-.005), .007, .007, 4, edge)
			}
		}
		return
	}
	// Paired thwarts occupy only the sides. Sloped boarding planks hinge
	// on the gunwales, above the oars. Their battens are visible from astern.
	for _, s := range []float64{-1, 1} {
		for i := 0; i < 5; i++ {
			t := -.42 + .235*float64(i)
			if civ == "kemet" && i < 2 {
				continue
			}
			x, y, z := L*t, s*h.half(t)*.5, h.deckZ(t)
			w := h.half(t) * .29
			m.Box(x-.027, y-w, z-.007, x+.027, y+w, z+.036, edge, wood)
		}
		if arch == aDhow || arch == aIberian {
			y := s * W
			rope := hexc(0xd2bb86)
			for _, x := range []float64{.06, .19} {
				m.Rod(v3(x, y*.79, H-.02), v3(x, y, H+.02), .006, .006, 4, rope)
				m.Rod(v3(x, y, H+.02), v3(x, y, H-.156), .006, .006, 4, rope)
			}
			for i := 0; i < 4; i++ {
				z := H - .04*float64(i)
				m.Rod(v3(.05, y, z), v3(.20, y, z), .009, .009, 4, wood)
			}
			continue
		}
		start := ternF(arch == aJunk, .19, -.15)
		end := start + .42
		p := func(t, v float64) V3 {
			return v3(t*L, s*h.half(t)*(.97-.25*v), h.sheer(t)+.006+v*.063)
		}
		m.SetMat(MatPlank)
		m.Face(wood, p(start, 0), p(end, 0), p(end, 1), p(start, 1))
		for i := 0; i <= 4; i++ {
			t := start + (end-start)*float64(i)/4
			m.Rod(p(t, 0), p(t, 1), .006, .006, 4, edge)
		}
		m.Rod(p(start, 1), p(end, 1), .009, .009, 4, pc.Mix(wood, .27))
	}
	switch {
	case arch == aLongship:
		shieldRow(m, h, 4, pc, wood, .038)
	case arch == aCanoe && civ != "hunnic", civ == "yamato_court":
		// rolled mat behind the boarding space
		m.SetMat(MatThatch)
		m.Rod(v3(-L*.59, -W*.63, H+.006), v3(-L*.59, W*.63, H+.006), .041, .041, 7, hexc(0xc6a568))
	case arch == aJapan:
		for _, s := range []float64{-1, 1} {
			y := s * .86 * W
			m.Box(-.33, y-.011, H-.036, .32, y+.011, H+.032, edge, wood)
		}
	}
}

// A lashed load has two bands over the crown and a crossed tie at each end.
// Heights are absolute so a low canoe keeps its original crew and freeboard.
func boundCargo(m *Mesh, x0, x1, w, z, height float64, c RGB, round bool) {
	m.Begin(1)
	m.SetMat(MatCloth)
	line := hexc(0x533d25)
	light := hexc(0xe3c589)
	rise := height * .58
	if !round {
		rise = .016
	}
	bottom := z + height - rise
	m.Box(x0, -w, z, x1, w, bottom, c.Scale(.72), c)
	point := func(x float64, k int) V3 {
		a := float64(k) * math.Pi / 6
		return v3(x, -w*math.Cos(a), bottom+rise*math.Sin(a))
	}
	for i := 0; i < 6; i++ {
		a, b, p, q := point(x0, i), point(x1, i), point(x1, i+1), point(x0, i+1)
		m.Face(ternRGB(i%2 == 1, c, c.Scale(.93)), a, b, p, q)
		m.Face(c.Scale(.78), a, q, v3(x0, 0, bottom))
		m.Face(c.Scale(.82), p, b, v3(x1, 0, bottom))
	}
	for _, t := range []float64{.19, .81} {
		x := x0 + (x1-x0)*t
		for i := 0; i < 6; i++ {
			m.Rod(point(x, i), point(x, i+1), .007, .007, 3, line)
		}
		for _, sd := range []float64{-1, 1} {
			m.Rod(v3(x, sd*w, z), v3(x, sd*w, bottom), .007, .007, 3, line)
		}
	}
	for _, x := range []float64{x0 - .002, x1 + .002} {
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(x, s*w*.89, z+.01), v3(x, -s*w*.72, bottom+rise*.46), .005, .005, 3, light)
		}
	}
}

func deckJar(m *Mesh, x, y, z float64, c RGB) {
	m.SetMat(MatMud)
	m.Lathe(x, y, z, .128, [][2]float64{{0, .027}, {.33, .048}, {.72, .042}, {.87, .021}, {1, .023}}, 7, c, true)
	m.SetMat(MatFlat)
	m.Cylinder(x, y, z+.098, .012, .033, 7, hexc(0xd5b173))
}

func tradeDeck(m *Mesh, h *hull, civ string, pc RGB, arch shipArch) {
	L, W, H := h.L, h.W, h.H
	z := H - .031
	ochre := hexc(0xbe8548)
	canvas := hexc(0xf1d496).Mix(pc, .12)
	basket := hexc(0xd2a25e)
	m.Begin(1)
	// Basins with special decks use the ancient ship tradition, even for
	// modern unit identifiers inherited by all production lists.
	if a, ok := ancShipArch[civ]; ok {
		switch a {
		case aaMerchant:
			for i := 0; i < 3; i++ {
				boundCargo(m, -L*.53, -L*.06, W*(.66-.08*float64(i)), z+float64(i)*.052, .053, []RGB{ochre, pc, canvas}[i], false)
			}
		case aaEgypt:
			boundCargo(m, L*.2, L*.59, W*.64, z, .196, canvas, true)
			for _, s := range []float64{-1, 1} {
				y := s * W * .74
				m.SetMat(MatThatch)
				for i := 0; i < 3; i++ {
					off := float64(i) * .024
					m.Rod(v3(-.24, y, z+.031+off), v3(.115, y, z+.031+off), .022, .018, 5, basket)
				}
				for _, x := range []float64{-.18, .05} {
					m.Rod(v3(x, y+s*.02, z+.005), v3(x, y+s*.02, z+.096), .008, .008, 4, h.wood)
				}
			}
		case aaReed, aaHaniwa, aaBird, aaLongCanoe, aaPlank:
			boundCargo(m, -L*.52, L*.005, W*.58, z, .198, canvas, a == aaReed || samgukCiv60(civ))
			for _, s := range []float64{-1, 1} {
				y := s * W * .32
				x := L * .32
				m.SetMat(MatThatch)
				m.Lathe(x, y, z, .102, [][2]float64{{0, .033}, {.7, .055}, {1, .05}}, 7, basket, true)
				m.Cylinder(x, y, z+.07, .014, .056, 7, ochre)
				if s > 0 {
					m.Cylinder(x, y, z+.102, .055, .042, 7, canvas)
				}
				if samgukCiv60(civ) {
					m.Ellipsoid(v3(-L*.6, y, z+.02), v3(-L*.6, y, z+.128), .047, 6, basket)
				}
			}
			if a == aaPlank {
				for _, sd := range []float64{-1, 1} {
					m.Rod(v3(-L*.52, -sd*W*.55, z+.193), v3(0, sd*W*.55, z+.193), .009, .009, 4, h.wood)
				}
			}
		default:
			boundCargo(m, L*.18, L*.59, W*.65, z, .201, canvas, a == aaMinoan)
			for _, sd := range []float64{-1, 1} {
				y := sd * W * .37
				for i := 0; i < 3; i++ {
					deckJar(m, -L*.48+float64(i)*.1, y, z, ochre)
				}
				m.Rod(v3(-L*.51, y, z+.114), v3(-L*.48+.22, y, z+.114), .006, .006, 4, h.wood.Scale(.67))
			}
		}
		return
	}
	switch arch {
	case aBalsa:
		boundCargo(m, -L*.59, -L*.07, W*.67, z, .209, basket, true)
		for _, s := range []float64{-1, 1} {
			y := s * W * .45
			m.Box(.14, y-.066, z, .31, y+.066, z+.11, ochre, canvas)
			m.Rod(v3(.22, y-.07, z+.11), v3(.22, y+.07, z+.11), .009, .009, 4, h.wood)
		}
	case aAfrica:
		for _, sd := range []float64{-1, 1} {
			for i := 0; i < 4; i++ {
				x := L * (-.42 + .209*float64(i))
				y := sd * W * .64
				m.Ellipsoid(v3(x, y, z+.015), v3(x, y, z+.122), .054, 6, ochre)
			}
		}
	case aCanoe:
		boundCargo(m, -L*.42, L*.14, W*.64, z, .2, basket, true)
		for i := 0; i < 2; i++ {
			x := L * (.21 + float64(i)*.24)
			boundCargo(m, x, x+.132, W*.41, z, .107, ternRGB(i == 0, canvas, ochre), false)
		}
	case aDhow:
		m.SetMat(MatCloth)
		for _, y := range []float64{-.159, .159} {
			m.Rod(v3(-.27, y, z), v3(-.27, y, z+.224), .009, .009, 5, h.wood)
			m.Rod(v3(.035, y, z), v3(.035, y, z+.144), .009, .009, 5, h.wood)
		}
		m.Face(canvas, v3(-.28, -.18, z+.228), v3(-.28, .18, z+.228), v3(.05, .18, z+.14), v3(.05, -.18, z+.14))
		for i := -1; i <= 1; i++ {
			y := .129 * float64(i)
			m.Ellipsoid(v3(-.23, y, z+.065), v3(.02, y, z+.065), .062, 6, basket)
			m.Cylinder(.216, y, z, .119, .057, 7, ochre)
			m.Cylinder(.216, y, z+.085, .01, .06, 7, h.wood)
		}
	case aIberian:
		boundCargo(m, -L*.57, -L*.20, W*.68, z, .205, ochre, false)
		for i := -1; i <= 1; i++ {
			y := .121 * float64(i)
			m.SetMat(MatPlank)
			m.Cylinder(.05, y, z, .15, .054, 8, ochre)
			for _, k := range []float64{.03, .12} {
				m.Cylinder(.05, y, z+k, .013, .056, 8, h.wood.Scale(.58))
			}
		}
	case aJunk, aSEAsia, aMalay:
		x0 := ternF(arch == aSEAsia, -.38, -.49)
		boundCargo(m, L*x0, -L*.065, W*.69, z, .158, canvas, false)
		for i := -1; i <= 1; i++ {
			y := float64(i) * W * .46
			if arch == aJunk {
				for k := 0; k < 2; k++ {
					b := z + float64(k)*.092
					m.Box(.108, y-.054, b, .28, y+.054, b+.09, ochre, canvas)
					m.Rod(v3(.19, y-.054, b+.09), v3(.19, y+.054, b+.09), .006, .006, 4, h.wood)
				}
				m.Rod(v3(.282, y, z), v3(.282, y, z+.182), .006, .006, 4, h.wood)
			} else {
				m.SetMat(MatThatch)
				m.Cylinder(.172, y, z, .111, .056, 8, basket)
				m.Cylinder(.172, y, z+.079, .008, .057, 8, h.wood)
				if i != 0 {
					m.Cylinder(.172, y, z+.111, .079, .046, 8, canvas)
				}
			}
		}
	case aJapan, aKorea:
		x0 := ternF(arch == aKorea, -.237, -.356)
		boundCargo(m, x0, -.02, W*.64, z, .218, basket, true)
		for _, s := range []float64{-1, 1} {
			y := s * W * .55
			m.SetMat(MatCloth)
			m.Ellipsoid(v3(.12, y, z+.06), v3(.365, y, z+.06), .058, 6, canvas)
			m.Rod(v3(.22, y-.047, z+.108), v3(.22, y+.047, z+.108), .008, .008, 4, h.wood)
		}
	case aMedGalley, aOttoman:
		boundCargo(m, .24*L, .674*L, W*.63, z, .211, canvas, true)
		for i := -1; i <= 1; i++ {
			y := float64(i) * .114
			deckJar(m, -.043, y, z, ochre)
			if arch == aOttoman {
				m.Box(-.31, y-.051, z, -.19, y+.051, z+.093, basket, canvas)
			}
		}
	default:
		x0, x1 := -.51, -.045
		if arch == aIndia {
			x0, x1 = .168, .46
		}
		boundCargo(m, x0*L, x1*L, W*.69, z, .229, canvas, arch == aLodya || arch == aLongship)
		if arch == aLodya {
			m.SetMat(MatCloth)
			for i := 0; i < 3; i++ {
				m.Lathe(.24, 0, z+float64(i)*.025, .027, [][2]float64{{0, .093}, {.5, .105}, {1, .095}}, 10, basket, false)
			}
		} else if arch == aIndia {
			boundCargo(m, -L*.5, -L*.05, W*.65, z, .14, ochre, false)
			boundCargo(m, -L*.44, -L*.12, W*.38, z+.14, .104, basket, false)
		} else {
			boundCargo(m, L*.18, L*.48, W*.57, z, .139, basket, false)
		}
	}
}
