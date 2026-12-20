package main

import "math"

// The gun wagon unfolds from the same bed and wheel centres. The draught
// horse is unhitched before a firing line is formed.
func hussiteWagon(m *Mesh, st *ArtStyle, pc RGB, anim int, walk, attack float64, veteran bool) {
	f := frameFor(st)
	wood, edge := f.wood, f.trim
	iron := hexc(0x423d39)
	if anim == 1 {
		horseMesh(m, hexc(0x765239), false, pc, walk, .85)
		m.Transform(func(p V3) V3 { return p.Add(v3(.30, 0, 0)) })
		m.Begin(1)
		m.SetMat(MatPlank)
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(-.028, .11*s, .151), v3(.416, .104*s, .328), .014, .011, 4, wood)
			m.Rod(v3(.416, .105*s, .328), v3(.408, .055*s, .427), .016, .012, 4, edge)
		}
	}
	m.Begin(1)
	m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		f.wheel(m, -.15, s*.2, .12)
	}
	m.Box(-.4, -.18, .12, .05, .18, .2, wood, wood.Scale(1.25))
	for _, x := range []float64{-.397, .039} {
		m.Box(x, -.18, .195, x+.011, .18, .331, wood, edge)
	}
	for _, s := range []float64{-1, 1} {
		y := .164 * s
		m.SetMat(MatPlank)
		m.Box(-.4, y-.016, .193, .05, y+.016, .318, wood, edge)
		// Lower rail is fixed. The upper shutter tilts out to free the muzzle.
		open := ternF(anim == 2, .53+.77*attack, .0)
		p := func(x, t float64) V3 { return v3(x, y+.158*t*math.Sin(open)*s, .318+.158*t*math.Cos(open)) }
		for i := 0; i < 6; i++ {
			x := -.40 + float64(i)*.075
			col := ternRGB(i%2 == 0, wood.Scale(1.18), wood)
			m.Face(col, p(x, .0), p(x+.074, .0), p(x+.074, 1), p(x, 1))
		}
		for _, x := range []float64{-.384, -.165, .035} {
			m.Rod(p(x, 0), p(x, 1), .012, .012, 4, iron)
		}
		m.Rod(p(-.4, 1), p(.05, 1), .016, .016, 4, edge)
		// Distinct firing apertures and pivoting front corners.
		for _, x := range []float64{-.303, -.044} {
			m.Box(x-.037, y-.019, .254, x+.037, y+.019, .308, iron, iron)
		}
		if veteran {
			m.Begin(1)
			y0, y1 := y-.016, y+.016
			m.Box(-.39, y0, .47, .039, y1, .56, edge, wood)
			for _, x := range []float64{-.381, -.165, .028} {
				m.Rod(v3(x, y, .285), v3(x, y, .56), .014, .014, 4, iron)
			}
			m.Rod(v3(-.397, y, .565), v3(.039, y, .565), .014, .014, 4, pc)
		}
	}
	if anim != 1 {
		// Both crew stand on the bed. The second firing station is occupied
		// only on the veteran wagon.
		crew := Look{Scale: .445, Helm: HelmKettle, Armor: .42, Weapon: WCrossbow}
		humanMesh(m, st, crew, pc, v3(-.143, -.075, .201), humanPose{attack: attack, fight: anim == 2})
		if veteran {
			crew.Weapon = WGun
			humanMesh(m, st, crew, pc, v3(-.305, .09, .201), humanPose{attack: attack, fight: anim == 2})
		}
	}
}

func haufniceMesh(m *Mesh, st *ArtStyle, pc RGB, attack float64) {
	f := frameFor(st)
	for _, s := range []float64{-1, 1} {
		f.wheel(m, -.02, s*.17, .13)
	}
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Box(-.412, -.084, .06, .138, .084, .16, f.wood, f.trim)
	m.Box(-.155, -.141, .144, .141, .141, .186, f.wood, f.trim)
	for _, s := range []float64{-1, 1} {
		y := s * .093
		m.Rod(v3(-.125, y, .171), v3(-.088, y, .275), .019, .016, 5, f.wood)
		// Elevation wedge, iron-bound cheeks and two halves of the mantlet.
		m.Face(f.wood, v3(-.118, y, .182), v3(.107, y, .18), v3(.105, y, .284))
		y0, y1 := s*.083, s*.21
		m.Box(.064, min(y0, y1), .183, .107, max(y0, y1), .376, f.trim, f.rim)
		m.Box(.100, min(y0, y1), .197, .112, max(y0, y1), .35, pc, f.fabric)
		m.Rod(v3(.11, y1, .179), v3(.11, y1, .383), .011, .011, 4, f.rim)
	}
	m.Begin(1)
	m.SetMat(MatMetal)
	base := v3(-.116-attack*.036, 0, .239)
	ax := v3(1, 0, .295).Norm()
	bronze := hexc(0x62523b)
	m.LatheAxis(base, ax, .387, [][2]float64{{0, .043}, {.12, .072}, {.28, .069}, {.31, .091}, {.78, .081}, {.86, .097}, {1, .097}, {1, .068}}, 10, bronze, false)
	m.LatheAxis(base.Add(ax.Mul(.375)), ax, .009, [][2]float64{{0, .068}, {1, .068}}, 10, hexc(0x181415), true)
	gunChocks(m, st, pc, 0)
	// Operator beside the trail. The linstock is separate from the tube.
	humanMesh(m, st, Look{Scale: .51, Helm: HelmKettle, Weapon: WNone, Armor: .28}, pc, v3(-.32, .145, 0), humanPose{attack: attack})
	m.Begin(1)
	m.SetMat(MatLog)
	m.Rod(v3(-.24, .143, .241), base.Add(v3(.027, .032, .067)), .008, .006, 4, f.wood)
}

func shangSlingTeam(m *Mesh, st *ArtStyle, pc RGB, walk, atk float64) {
	crew := Look{Scale: .48, Helm: HelmNone, Weapon: WSling}
	for i, base := range []V3{v3(.18, 0, 0), v3(-.19, -.247, 0), v3(-.19, .247, 0)} {
		crew.Helm = HelmNone
		if i == 0 {
			crew.Helm = HelmShang
		}
		humanMesh(m, st, crew, pc, base, humanPose{walk: walk * ternF(i == 0, .47, -.47), attack: atk, fight: atk > 0})
	}
	m.Begin(1)
	m.SetMat(MatCloth)
	m.Lathe(-.144, 0, 0, .112, [][2]float64{{0, .078}, {1, .108}}, 8, hexc(0x976936), true)
	m.SetMat(MatRock)
	for i := 0; i < 5; i++ {
		a := 2 * math.Pi * float64(i) / 5
		m.Sphere(-.144+.057*math.Cos(a), .057*math.Sin(a), .132, .034, 5, hexc(0x8b877d))
	}
}

// Traction ropes descend from the short arm. There is no counterweight,
// rocket rack, exhaust or powder on this cart.
func liaoThrower(m *Mesh, st *ArtStyle, pc RGB, atk float64, tier int) {
	f := frameFor(st)
	for _, s := range []float64{-1, 1} {
		f.wheel(m, -.05, s*.2, .13)
	}
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Box(-.316, -.17, .13, .192, .17, .18, f.wood, f.trim)
	pivot := v3(-.026, 0, .412)
	for _, s := range []float64{-1, 1} {
		y := s * .133
		for _, x := range []float64{-.26, .15} {
			m.Rod(v3(x, y, .174), pivot.Add(v3(0, y, 0)), .021, .016, 5, f.wood)
		}
		m.Rod(v3(-.3, y, .155), v3(-.593, y, .041), .014, .013, 5, f.trim)
		f.plate(m, st, pc, -.033, y, .293, .065)
	}
	m.Rod(pivot.Add(v3(0, -.174, 0)), pivot.Add(v3(0, .174, 0)), .021, .021, 6, f.rim)
	a := .277 + atk*1.4
	dir := v3(-math.Cos(a), 0, math.Sin(a))
	long := pivot.Add(dir.Mul(.35 + .027*float64(tier)))
	short := pivot.Sub(dir.Mul(.177))
	m.Rod(short, long, .023, .015, 6, f.wood)
	pouch := long.Add(v3(-.057, 0, -.152))
	m.SetMat(MatCloth)
	for _, s := range []float64{-1, 1} {
		m.Rod(long, pouch.Add(v3(0, s*.045, 0)), .005, .005, 4, hexc(0xcbb17c))
		m.Rod(short, v3(.192, s*.12, .106-.052*atk), .008, .007, 4, hexc(0xcbb17c))
	}
	m.Lathe(pouch.X, 0, pouch.Z-.036, .056, [][2]float64{{0, .028}, {1, .065}}, 7, f.trim, false)
	if atk < .78 {
		m.SetMat(MatRock)
		m.Sphere(pouch.X, 0, pouch.Z+.021, .045+.009*float64(tier), 6, hexc(0x8a8a83))
	}
	for i := 0; i < 3+tier; i++ {
		m.SetMat(MatRock)
		m.Sphere(-.22+.07*float64(i), 0, .218, .037, 6, hexc(0x887f70))
	}
}

func volleyBowCart(m *Mesh, st *ArtStyle, pc RGB, atk float64, tier int) {
	f := frameFor(st)
	m.Begin(1)
	for _, s := range []float64{-1, 1} {
		f.wheel(m, -.05, .2*s, .13)
	}
	m.SetMat(MatPlank)
	m.Box(-.31, -.165, .13, .196, .165, .18, f.wood, f.trim)
	for _, s := range []float64{-1, 1} {
		y := s * .114
		m.Rod(v3(-.3, y, .16), v3(-.612, y*1.26, .042), .016, .014, 5, f.trim)
		for _, x := range []float64{-.242, .081} {
			m.Rod(v3(x, y, .162), v3(x, y, .321), .018, .017, 4, f.wood)
		}
		m.Rod(v3(-.24, y, .310), v3(.097, y, .31), .018, .018, 4, f.trim)
	}
	width := .232
	bows := 2 + tier
	switch st.Civ {
	case "nihon":
		bows = 1 + tier
	case "zhongyuan":
		bows = 1
	}
	for j := 0; j < bows; j++ {
		z := .304 + .077*float64(j)
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(-.354, -.057, z-.018, .143, .057, z+.019, f.trim, f.wood)
		for _, s := range []float64{-1, 1} {
			bend := v3(.117, s*width*.56, z)
			tip := v3(.047*atk-.013, s*width, z+.013)
			m.Rod(v3(.132, 0, z), bend, .018, .015, 5, f.wood)
			m.Rod(bend, tip, .015, .01, 5, f.wood)
			m.Rod(tip, v3(-.275+.269*atk, 0, z+.028), .004, .004, 3, hexc(0xe1ce9e))
		}
		if atk < .8 {
			for i := -1; i <= 1; i++ {
				y := float64(i) * .036
				m.Rod(v3(-.269, y, z+.031), v3(.17, y, z+.031), .007, .007, 4, hexc(0xdbb667))
				m.SetMat(MatMetal)
				m.Rod(v3(.17, y, z+.031), v3(.21, y, z+.031), .014, .001, 4, st.Metal)
			}
		}
	}
	m.SetMat(MatPlank)
	switch st.Civ {
	case "zhongyuan":
		// Vertical magazine and long cocking lever.
		top := .481 + .048*float64(tier)
		m.Box(-.238, -.072, .344, .066, .072, top, f.wood, f.trim)
		for _, s := range []float64{-1, 1} {
			y := s * .087
			m.Rod(v3(.048, y, .316), v3(-.303+.137*atk, y, top+.061), .013, .013, 4, f.trim)
			m.Rod(v3(-.221, y, .356), v3(-.221, y, top), .009, .009, 4, f.rim)
		}
		for i := -1; i <= 1; i++ {
			y := .035 * float64(i)
			m.Rod(v3(-.26, y, top+.009), v3(.092, y, top+.009), .009, .009, 4, hexc(0xe1bc7f))
		}
	case "nihon":
		for _, s := range []float64{-1, 1} {
			y := s * .11
			m.Box(-.217, y-.012, .302, -.088, y+.012, .473+.05*float64(tier), f.wood, f.trim)
			f.plate(m, st, pc, -.151, y*1.15, .39, .062)
		}
	default:
		for _, s := range []float64{-1, 1} {
			y := s * .111
			m.Box(-.161, y-.01, .262, -.125, y+.01, .461+.064*float64(tier), f.wood, f.trim)
			f.plate(m, st, pc, -.143, y*1.14, .245, .047)
		}
	}
	m.Flag(-.294, .154, .18, .414, pc)
}
