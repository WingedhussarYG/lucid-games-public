package main

import "math"

// Work in the same normalized units as the source buildings. Skip legacy tree
// markers, whose extent is used by old-save camera and landmark calculations.
func refineSite35(m *Mesh, p *Planet, o megaObj) {
	if xteOld || p == nil || o.FP < 1 || o.K == mkTerovak || (o.K == mkDeremevCrag251 && o.V == 0 && o.H == 0) {
		return
	}
	scale := float64(o.FP)
	add := NewMesh()
	a := publicPainter(add, o)
	switch o.K {
	case mkTree:
		if p.Key == "e_zikikar" {
			canopy35(m, o)
		}
	case mkSeoulRoad:
		road35(m, scale)
	case mkSeoulSquare:
		plaza35(add)
	case mkSeoulStatue:
		plinth35(add, o.V)
	case mkGyeongbok:
		palace35(add)
	case mkSeoulBlock:
		switch o.V {
		case 15, 17, 18, 19:
			hanok35(add, o.V)
		default:
			fortification35(m, o)
		}
	case mkTusevoBridge251:
		a.trusses35(false)
	case mkIceHarbor251:
		a.dock35()
	case mkTusevoFarm251, mkTusevoLogging251, mkIceLists251:
		a.yard35(o.K)
	case mkTusevoVillage251, mkTusevoAbbey251, mkTusevoTower251, mkTusevoMine251, mkTusevoGarrison251,
		mkIceVault251, mkIceSonu251, mkIceForge251, mkIceBabebek251, mkIceOutpost251:
		a.court35(o.K)
	case mkIbrebelRuin, mkStuttgartBlock, mkStuttgartPower:
		a.plant35(o.K)
	case mkDeremevShrine251, mkDeremevCinders251:
		a.sanctuary35(o)
	case mkTifelit:
		switch o.V {
		case redcoastBridge251:
			a.trusses35(true)
		case redcoastMast251:
			a.dock35()
		case redcoastStilts251, redcoastAtoll251, redcoastTotems251, redcoastCamp251:
			a.pilings35(o.V)
		case redcoastCrag251, redcoastMesa251, redcoastRavine251:
			rockStrata35(m, o)
		case redcoastPalm251:
			a.palmFruit35()
		case 0, redcoastCapital251, redcoastGate251:
			fortification35(m, o)
		default:
			a.court35(o.K)
		}
	case mkDeremevCliff251, mkDeremevCrag251, mkMount, mkIceCliff251, mkTusevoCairn251, mkTusevoRock251, mkLigiSpire:
		rockStrata35(m, o)
	case mkTemple, mkSoridas, mkOrvane, mkTemplePrime, mkRuin, mkRainkeep, mkThresholdTower, mkDeremevPorubul251,
		mkPlaguehostWall, mkPlaguehostGate, mkWolfKeep, mkFrostward:
		fortification35(m, o)
	}
	if meshFaces(add) == 0 {
		return
	}
	add.Transform(func(v V3) V3 { return v.Mul(scale) })
	lo, hi := meshBounds(m)
	l, h := meshBounds(add)
	if l.X >= lo.X && l.Y >= lo.Y && l.Z >= lo.Z && h.X <= hi.X && h.Y <= hi.Y && h.Z <= hi.Z {
		m.Append(add)
	}
}

// The existing parapet, stair and door determine the centerline of the gate.
// Even small settlements get a legible entrance at normal map zoom.
func (a sitePainter) court35(k int8) {
	m := a.m
	m.SetMat(MatCut)
	for _, x := range []float64{-.158, -.014} {
		m.Box(x-.018, .217, .045, x+.018, .279, .185, a.stone, a.trim)
		m.Box(x-.023, .211, .176, x+.023, .283, .189, a.trim, a.trim)
		m.Pyramid(x-.024, .211, x+.024, .284, .189, .037, a.slate)
		m.Box(x-.006, .279, .105, x+.006, .281, .148, a.glass, a.trim)
	}
	m.SetMat(MatPlank)
	for i := 0; i < 8; i++ {
		x := -.139 + .01335*float64(i)
		m.Box(x, .277, .046, x+.0126, .284, .138, a.wood.Scale(.91+.17*xteH(i, 12)), a.wood)
	}
	m.SetMat(MatMetal)
	for _, z := range []float64{.063, .106, .132} {
		m.Box(-.142, .283, z, -.030, .287, z+.007, a.glass, a.trim)
		for _, x := range []float64{-.134, -.097, -.075, -.041} {
			m.Rod(v3(x, .286, z+.003), v3(x, .289, z+.003), .0026, .0024, 6, a.trim)
		}
	}
	m.SetMat(MatSlate)
	m.GableX(-.145, .226, -.027, .275, .154, .04, .009, a.slate, a.wood)
	for _, x := range []float64{-.133, -.038} {
		m.Rod(v3(x, .278, .13), v3(x, .282, .171), .005, .006, 6, a.wood)
	}
	switch k {
	case mkTusevoMine251, mkIceForge251:
		// Lift gantry, winch drum, hanging tackle and ore tub between the stacks.
		m.SetMat(MatMetal)
		for _, x := range []float64{.147, .283} {
			m.Rod(v3(x, -.19, .046), v3(x, -.175, .252), .009, .007, 8, a.wood)
			m.Rod(v3(x, -.09, .046), v3(x, -.175, .252), .009, .007, 8, a.wood)
		}
		m.Rod(v3(.134, -.175, .252), v3(.294, -.175, .252), .012, .012, 9, a.wood)
		m.Rod(v3(.187, -.175, .239), v3(.245, -.175, .239), .021, .021, 12, a.slate)
		for i := 0; i < 6; i++ {
			x := .192 + .009*float64(i)
			m.Rod(v3(x, -.175, .239), v3(x+.005, -.175, .239), .022, .022, 10, a.trim)
		}
		for _, x := range []float64{.193, .237} {
			m.Rod(v3(x, -.181, .228), v3(x, -.188, .124), .003, .003, 6, a.wood)
		}
		m.Lathe(.215, -.188, .075, .055, [][2]float64{{0, .027}, {.84, .036}, {1, .039}, {1, .033}, {.78, .031}}, 12, a.slate, false)
		m.Cylinder(.215, -.188, .107, .011, .031, 12, a.glass)
		if k == mkIceForge251 {
			for i := 0; i < 5; i++ {
				x := .196 + .008*float64(i)
				m.Glow(hexc(0xec9441), v3(x, -.194, .119), v3(x+.006, -.19, .119), v3(x+.004, -.181, .126))
			}
		}
	case mkTusevoAbbey251, mkIceBabebek251:
		// Three recessed lancets on the upper gable-facing wall.
		h := .18 + .045*float64(a.variant%3)
		s := bay35{m, v3(-.24, .12, .067), v3(.11, .12, .067), v3(.11, .12, h), v3(-.24, .12, h), v3(0, .017, 0), .35, h - .067, a.stone, a.trim, a.glass, a.slate.Mix(hexc(0xd5af76), .52)}
		for _, u := range []float64{.15, .50, .85} {
			s.lancet(u, .090, .62, .345)
		}
	case mkTusevoVillage251, mkIceSonu251, mkIceVault251:
		// Rain shelter supported by rafters at the side storehouse.
		m.SetMat(MatPlank)
		for _, x := range []float64{.144, .202, .26} {
			m.Cylinder(x, .063, .045, .077, .006, 8, a.wood)
			m.Rod(v3(x, .007, .14), v3(x, .086, .109), .005, .005, 6, a.wood)
		}
		for j := 0; j < 8; j++ {
			x := .132 + float64(j)*.018
			col := a.slate
			if j%2 == 0 {
				col = a.trim
			}
			m.Face(col, v3(x, .012, .145), v3(x+.018, .012, .145), v3(x+.018, .084, .115), v3(x, .084, .115))
			m.Face(col.Scale(.8), v3(x, .084, .115), v3(x+.018, .084, .115), v3(x+.018, .084, .101), v3(x, .084, .101))
		}
	default:
		// Diagonal counterforts and course caps along the exposed curtain wall.
		m.SetMat(MatCut)
		for _, x := range []float64{-.289, -.217, .041, .117, .193, .264} {
			for j := 0; j < 4; j++ {
				z := .043 + .021*float64(j)
				m.Box(x-.011, .259, z, x+.011, .289-.005*float64(j), z+.020, a.stone, a.trim)
			}
		}
	}
}

func (a sitePainter) trusses35(coast bool) {
	m := a.m
	m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		y := s * .117
		for k := -5; k < 5; k++ {
			x := .08 * float64(k)
			left, right := .162, .219
			if k%2 == 0 {
				left, right = right, left
			}
			m.Rod(v3(x, y, left), v3(x+.08, y, right), .005, .005, 6, a.wood)
			m.Rod(v3(x, y, .165), v3(x, y+.013*s, .165), .007, .007, 7, a.trim)
		}
		piers := []float64{-.29, .29}
		if coast {
			piers = []float64{-.311, 0, .311}
		}
		for _, x := range piers {
			for _, d := range []float64{-1, 1} {
				m.Rod(v3(x+.025*d, .108*s, .021), v3(x+.109*d, .108*s, .117), .012, .009, 7, a.wood)
			}
			m.SetMat(MatCut)
			for i := 0; i < 3; i++ {
				z := .014 + .034*float64(i)
				m.Box(x-.045, .102*s-.029, z, x+.045, .102*s+.029, z+.011, a.stone, a.trim)
			}
			m.SetMat(MatPlank)
		}
	}
}

func (a sitePainter) dock35() {
	m := a.m
	m.SetMat(MatPlank)
	// Tapered cargo derrick and its stays attach directly to the existing mast.
	joint, head := v3(-.24, .17, .19), v3(-.088, .067, .296)
	m.Rod(joint, head, .013, .008, 9, a.wood)
	m.Rod(head, v3(-.24, .17, .405), .003, .003, 6, a.glass)
	for _, y := range []float64{-.048, .297} {
		m.Rod(v3(-.24, .17, .377), v3(-.233, y, .089), .0028, .0028, 6, a.glass)
	}
	m.SetMat(MatMetal)
	for _, z := range []float64{.152, .19, .215, .371, .403} {
		m.Cylinder(-.24, .17, z, .014, .019, 10, a.trim)
	}
	m.Rod(head, v3(-.088, .067, .191), .003, .003, 6, a.glass)
	m.SetMat(MatPlank)
	for _, x := range []float64{-.088, -.15, -.045} {
		y, z := -.168, .089
		if x == -.088 {
			y, z = .067, .105
		}
		m.Box(x-.034, y-.032, z, x+.034, y+.032, z+.071, a.wood, a.wood.Scale(1.19))
		for _, d := range []float64{-.024, .024} {
			m.Box(x+d-.003, y-.034, z, x+d+.003, y+.035, z+.073, a.slate, a.trim)
			m.Rod(v3(x+d, y, z+.072), v3(x, y, z+.088), .002, .002, 6, a.wood)
		}
	}
}

func (a sitePainter) yard35(k int8) {
	m := a.m
	for j := 0; j < 4; j++ {
		y := -.28 + .13*float64(j)
		switch k {
		case mkTusevoLogging251:
			m.SetMat(MatBark)
			for _, x := range []float64{-.129, .239} {
				m.Box(x-.017, y-.014, .006, x+.017, y+.079, .047, a.wood, a.trim)
				m.Rod(v3(x, y-.013, .046), v3(x, y+.078, .046), .005, .005, 7, a.glass)
			}
			for i := 0; i < 5; i++ {
				yy := y + .006 + .012*float64(i)
				m.Rod(v3(-.155, yy, .053), v3(.319, yy, .053), .007, .007, 8, a.wood.Scale(1+.13*float64(i%2)))
				m.Rod(v3(.319, yy, .053), v3(.321, yy, .053), .006, .006, 8, hexc(0xd3b586))
			}
		case mkIceLists251:
			m.SetMat(MatMetal)
			for i := 0; i < 3; i++ {
				x := -.091 + .175*float64(i)
				m.Cylinder(x, y+.023, .03, .049, .006, 7, a.wood)
				for j, col := range []RGB{a.slate, a.trim, a.glass} {
					r := .023 - .007*float64(j)
					m.Rod(v3(x, y+.022, .079), v3(x, y+.031+.003*float64(j), .079), r, r, 12, col)
				}
			}
		default:
			m.SetMat(MatLeaf)
			for i := 0; i < 8; i++ {
				x := -.129 + .056*float64(i)
				center := v3(x, y+.026, .033)
				for j := 0; j < 5; j++ {
					t := float64(j) * 2.4
					u, v := v3(math.Cos(t), math.Sin(t), 0), v3(-math.Sin(t), math.Cos(t), 0)
					tip := center.Add(u.Mul(.021)).Add(v3(0, 0, .039))
					b := center.Add(u.Mul(.011)).Add(v3(0, 0, .021))
					m.Face(hexc(0x728247), center, b.Sub(v.Mul(.008)), tip)
					m.Face(hexc(0xc0ac54), center, tip, b.Add(v.Mul(.008)))
				}
			}
		}
	}
}
