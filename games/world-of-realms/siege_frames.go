package main

import "math"

// Shared engineering families. Roof profiles, wheel patterns, the position of
// the winch and local shields are artistic distinctions, not claims that every
// culture fielded every machine in the unrestricted production list.
type siegeFrame struct {
	spokes                  int
	cover                   int
	bays                    int
	brace                   float64
	wood, trim, fabric, rim RGB
}

const (
	siegeGable = iota
	siegeRound
	siegeEaves
	siegeFlat
	siegeHide
)

func frameFor(st *ArtStyle) siegeFrame {
	f := siegeFrame{spokes: 8, cover: siegeGable, bays: 3, brace: .16}
	switch st.Civ {
	case "norse", "denmark", "gaels", "heptarchy", "rusnorse", "gothia":
		f.spokes, f.cover, f.bays, f.brace = 6, siegeHide, 3, .186
	case "hungary", "poland", "lithuania", "slavia", "bulgaria", "georgia", "armenia":
		f.spokes, f.cover, f.bays, f.brace = 8, siegeGable, 4, .196
	case "ulus", "khitan_liao", "jurchen_jin", "hunnic", "timurid", "kipchaks":
		f.spokes, f.cover, f.bays, f.brace = 10, siegeRound, 3, .15
	case "zhongyuan", "haedong", "nihon", "shuhan", "caowei", "dongwu", "goguryeo", "silla", "baekje", "yamato_court", "gojoseon", "yinshang":
		f.spokes, f.cover, f.bays, f.brace = 12, siegeEaves, 4, .21
	case "irrawaddy", "angkor_realm", "nusantara", "siam_realm", "daiviet", "aulac":
		f.spokes, f.cover, f.bays, f.brace = 8, siegeEaves, 3, .155
	case "hindsultan", "bengal", "rajput", "tamil", "paurava":
		f.spokes, f.cover, f.bays, f.brace = 8, siegeRound, 4, .181
	case "eastrome", "comuni", "portugal", "castile", "sicily":
		f.spokes, f.cover, f.bays, f.brace = 10, siegeFlat, 4, .16
	case "eranshahr", "osman", "caliphate", "maghreb", "abyssinia", "manden":
		f.spokes, f.cover, f.bays, f.brace = 8, siegeRound, 3, .207
	case "mexica", "maya_cities", "tawantin", "arauco", "zipa", "tupinamba":
		f.spokes, f.cover, f.bays, f.brace = 0, siegeHide, 4, .146
	case "roma", "hellas", "athens", "lakedaimon", "makedon", "thracia", "carthage", "phoenicia", "knossos":
		f.spokes, f.cover, f.bays, f.brace = 6, siegeFlat, 3, .167
	case "ashur", "babylon", "kemet", "hatti", "sumer", "achaemenid", "palmyra":
		f.spokes, f.cover, f.bays, f.brace = chariotStyleOf(st.Civ).spokes, siegeHide, 4, .21
	}
	// Bracing and panels follow each faction's existing infantry and building kit.
	if st.ShieldK == 1 || st.ShieldK == 4 {
		f.bays++
	}
	if st.Has(FHalfTimber | FShinkabe | FPortico) {
		f.brace -= .027
	}
	f.wood = st.Wood.Mix(hexc(0x996844), .29)
	f.trim = st.Trim.Mix(f.wood, .33)
	f.fabric = st.Cloth.Mix(st.Wall, .24)
	if st.Tunic != (RGB{}) {
		f.fabric = f.fabric.Mix(st.Tunic, .31)
	}
	f.rim = f.trim.Mix(st.Metal, .32)
	return f
}

func (f siegeFrame) wheel(m *Mesh, x, y, r float64) {
	chariotWheel(m, v3(x, y, r), r, f.spokes, f.wood, f.rim, .021)
}

// A shield fixed to a machine uses the same field mark as its infantry.
func (f siegeFrame) plate(m *Mesh, st *ArtStyle, pc RGB, x, y, z, r float64) {
	m.Begin(1)
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	s := math.Copysign(1, y)
	if f.cover == siegeRound || st.ShieldK == 1 || st.ShieldK == 4 || f.bays == 3 && f.cover == siegeHide {
		m.LatheAxis(v3(x, y, z), v3(0, s, 0), .014, [][2]float64{{0, r}, {1, r * .91}}, 10, f.rim, true)
		m.LatheAxis(v3(x, y+.014*s, z), v3(0, s, 0), .005, [][2]float64{{0, r * .82}, {1, r * .82}}, 10, pc, true)
	} else {
		m.Box(x-r*.8, y-.011, z-r, x+r*.8, y+.011, z+r, f.trim, f.wood)
		a := y + s*.013
		m.Face(pc, v3(x-r*.72, a, z-r*.91), v3(x+r*.72, a, z-r*.91), v3(x+r*.72, a, z+r*.91), v3(x-r*.72, a, z+r*.91))
	}
	color := st.EmCol
	if color == (RGB{}) {
		color = hexc(0xe2c285)
	}
	emblemOn(m, st.Emblem, color, func(a, b float64) V3 { return v3(x+a, y+s*.021, z+b) }, r*.88)
}

func ramCover(m *Mesh, st *ArtStyle, pc RGB, tier int) {
	f := frameFor(st)
	m.Begin(1)
	m.SetMat(MatFur)
	length, width := .345+.01*float64(tier), .195+.011*float64(tier)
	cover := hexc(0x98704c).Mix(f.fabric, .28)
	switch tier {
	case 1:
		m.SetMat(MatPlank)
		cover = f.wood.Scale(1.16)
	case 2:
		m.SetMat(MatMetal)
		cover = st.Metal.Mix(f.trim, .49)
	}
	roofMat := m.M
	// Eaves, shoulders and ridge sit above the stroke of the ramming log.
	mid, z, rise := .5, .419, .22+.009*float64(tier)
	switch f.cover {
	case siegeRound:
		mid, z = .68, .502
	case siegeEaves:
		mid, z = .54, .375
	case siegeFlat:
		mid, z = .47, .507
	case siegeHide:
		mid, z = .72, .443
	}
	for _, s := range []float64{-1, 1} {
		m.Begin(1)
		m.SetMat(roofMat)
		p := func(x float64, i int) V3 {
			return v3(x, s*[]float64{width, width * mid, 0}[i], []float64{.312, z, .32 + rise}[i])
		}
		for i := 0; i < 2; i++ {
			m.Face(cover.Scale(1-.11*float64(1-i)), p(-length, i), p(length, i), p(length, i+1), p(-length, i+1))
		}
		for _, x := range []float64{-length, length} {
			m.Face(f.wood, p(x, 0), p(x, 1), p(x, 2), v3(x, 0, .311))
		}
		for k := 0; k <= f.bays; k++ {
			x := length * (float64(k)*2/float64(f.bays) - 1)
			for j := 0; j < 2; j++ {
				m.Rod(p(x, j), p(x, j+1), .011, .011, 4, f.rim)
			}
		}
		m.Begin(1)
		m.SetMat(MatFur)
		m.Box(-.312, s*.154-.005, .194-.017*float64(tier), .312, s*.154+.005, .31, f.fabric, f.trim)
		for i := 0; i < f.bays; i++ {
			x := -.31 + .62*(float64(i)+.5)/float64(f.bays)
			f.plate(m, st, ternRGB(i%2 == 0, pc, f.fabric), x, s*.161, .248, .06)
		}
	}
}

// A reinforced hand winch, the A-frame's outboard leg and the torsion
// bundle are distinct from the free-hanging ropes of a traction machine.
func stoneFrame(m *Mesh, st *ArtStyle, pc RGB, tier int) {
	f := frameFor(st)
	m.Begin(1)
	m.SetMat(MatPlank)
	for _, sd := range []float64{-1, 1} {
		y := sd * .12
		m.Rod(v3(.055+f.brace, y, .143), v3(.06, y, .416), .018, .017, 4, f.trim)
		m.Rod(v3(-.06, y, .247), v3(.053+.64*f.brace, y, .247), .015, .013, 4, f.wood)
		f.plate(m, st, pc, .058, sd*.139, .30, .048)
	}
	m.SetMat(MatCloth)
	for i := 0; i < f.bays; i++ {
		x := .077 + float64(i)*.019
		m.Rod(v3(x, -.125, .175), v3(x, .125, .175), .012, .012, 5, hexc(0xc7ad7d))
	}
	x := .121 + .35*f.brace
	m.SetMat(MatPlank)
	m.Box(x-.076, -.101, .15, x+.076, .101, .202, f.trim, f.fabric)
	m.SetMat(MatRock)
	for _, y := range []float64{-.057, .057} {
		m.Sphere(x, y, .218, .041, 6, hexc(0x898777))
	}
	if tier > 0 {
		m.Sphere(x, 0, .264, .043, 6, hexc(0x918e85))
	}
}

func slingCart(m *Mesh, st *ArtStyle, pc RGB, attack float64, tier int) {
	f := frameFor(st)
	m.Begin(1)
	m.SetMat(MatPlank)
	// low skid bed, not the four high wheels of the later mangonel
	for _, s := range []float64{-1, 1} {
		y := s * .128
		m.Box(-.28, y-.024, 0, .28, y+.024, .069, f.wood, f.trim)
		for _, e := range []float64{-1, 1} {
			m.Rod(v3(.04+f.brace*e, y, .058), v3(.04, y, .237), .019, .017, 5, f.wood)
		}
		m.Rod(v3(-.237, y, .072), v3(.244, y, .072), .017, .017, 4, f.trim)
		f.plate(m, st, pc, .04, y, .164, .046)
	}
	m.Rod(v3(.04, -.17, .235), v3(.04, .17, .235), .023, .023, 6, f.rim)
	m.Rod(v3(-.16, -.163, .075), v3(-.16, .163, .075), .021, .021, 6, f.wood)
	m.Box(.136, -.112, .056, .264, .112, .112, f.trim, f.fabric)
	for i := -1; i <= 1; i++ {
		m.SetMat(MatRock)
		m.Sphere(.192, float64(i)*.073, .132, .038, 6, hexc(0x8b8a84))
	}
	a := .186 + attack*1.55
	arm := v3(-math.Cos(a), 0, math.Sin(a))
	pivot := v3(.04, 0, .235)
	tip := pivot.Add(arm.Mul(.304 + .025*float64(tier)))
	short := pivot.Sub(arm.Mul(.106))
	m.SetMat(MatLog)
	m.Rod(short, tip, .021, .016, 6, f.wood)
	m.SetMat(MatCloth)
	// A twisted skein runs across the axle, not from the short arm to a puller.
	for i := -2; i <= 2; i++ {
		off := float64(i) * .014
		m.Rod(v3(.04+off, -.145, .235), v3(.04-off, .145, .235), .009, .009, 5, hexc(0xc8ad70))
	}
	m.Rod(short, v3(.15, 0, .154), .006, .006, 4, hexc(0x9f7746))
	m.Lathe(tip.X, 0, tip.Z-.015, .057, [][2]float64{{0, .025}, {.8, .076}, {1, .079}}, 8, f.trim, false)
	m.Cylinder(tip.X, 0, tip.Z+.033, .012, .081, 8, hexc(0xcaa165))
	if attack < .78 {
		m.SetMat(MatRock)
		m.Sphere(tip.X, 0, tip.Z+.043, .045+.006*float64(tier), 6, hexc(0x98988f))
	}
	if tier > 0 {
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(-.237, s*.143, .064), v3(.04, s*.143, .224), .016, .016, 4, f.rim)
		}
	}
}

func boltCarriage(m *Mesh, st *ArtStyle, pc RGB, tier int) {
	f := frameFor(st)
	m.Begin(1)
	m.SetMat(MatPlank)
	x := .025 + f.brace*.28
	m.Rod(v3(x, -.174, .087), v3(x, .174, .087), .017, .017, 5, f.trim)
	for _, s := range []float64{-1, 1} {
		f.wheel(m, x, s*.152, .087)
		m.Rod(v3(x, s*.12, .087), v3(0, 0, .196), .017, .017, 4, f.wood)
		m.Rod(v3(0, 0, .184), v3(-f.brace, s*.082, 0), .016, .012, 5, f.wood)
		m.Box(-.228, s*.027-.009, .276, .23, s*.027+.009, .304, f.trim, f.fabric)
		m.Rod(v3(-.21, s*.086, .246), v3(-.18, s*.086, .318+.021*float64(tier)), .007, .007, 5, f.rim)
		m.Rod(v3(-.18, s*.086, .318+.021*float64(tier)), v3(-.18, s*.13, .318+.021*float64(tier)), .009, .009, 5, f.wood)
		f.plate(m, st, pc, .15, s*.062, .23, .036)
	}
	m.Rod(v3(-.21, -.086, .246), v3(-.21, .086, .246), .014, .014, 5, f.rim)
}

func gunChocks(m *Mesh, st *ArtStyle, pc RGB, tier int) {
	f := frameFor(st)
	m.Begin(1)
	m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		y := s * .17
		for _, v := range []float64{-.03, .03} {
			m.Face(f.trim, v3(-.232, y+v, 0), v3(-.091, y+v, 0), v3(-.144, y+v, .082))
		}
		m.Face(f.wood, v3(-.232, y-.03, 0), v3(-.232, y+.03, 0), v3(-.144, y+.03, .082), v3(-.144, y-.03, .082))
		m.Rod(v3(-.03, y, .132), v3(-.32, s*.053, .12), .015, .015, 5, f.trim)
		f.plate(m, st, pc, -.306, s*.064, .126, .048)
	}
	if tier > 0 {
		m.SetMat(MatMetal)
		m.Box(.146, -.109, .185, .182, .109, .248, f.rim, st.Metal)
	}
}

func towerPanels(m *Mesh, st *ArtStyle, pc RGB) {
	f := frameFor(st)
	m.Begin(1)
	for _, s := range []float64{-1, 1} {
		y := s * .335
		for j := 0; j < 4; j++ {
			z := .061 + .3*float64(j)
			m.SetMat(MatFur)
			if j == 2 || f.cover == siegeHide {
				m.Face(f.fabric, v3(-.301, y, z), v3(.301, y, z), v3(.301, y, z+.232), v3(-.301, y, z+.232))
			}
			m.SetMat(MatPlank)
			for k := 0; k < f.bays; k++ {
				p := float64(k) / float64(f.bays)
				if f.cover == siegeFlat || f.cover == siegeRound {
					m.Rod(v3(-.304, y, z+p*.239), v3(.304, y, z+p*.239), .01, .01, 4, f.trim)
				} else {
					x := -.308 + p*.613
					m.Rod(v3(x, y, z), v3(x, y, z+.237), .012, .012, 4, f.trim)
				}
			}
			m.Rod(v3(-.297, y, z), v3(.297, y, z+.233), .017, .017, 5, f.wood.Scale(1.15))
			if j == 2 {
				f.plate(m, st, pc, 0, s*.347, z+.121, .097)
			}
		}
		for i := 0; i <= f.bays; i++ {
			x := -.3 + .6*float64(i)/float64(f.bays)
			m.Rod(v3(x, y, 1.24), v3(x, y, 1.409), .013, .013, 4, f.wood)
		}
		m.Rod(v3(-.317, y, 1.39), v3(.317, y, 1.39), .021, .021, 4, f.trim)
		m.Rod(v3(.339, s*.176, .935), v3(.302, s*.265, 1.34), .008, .008, 3, f.rim)
	}
	// raised assault bridge hinged below the top floor
	m.Box(.324, -.19, .871, .357, .19, 1.25, f.wood, f.trim)
	for i := 0; i < 4; i++ {
		z := .893 + float64(i)*.099
		m.Box(.355, -.195, z, .368, .195, z+.021, f.trim, f.wood)
	}
}

// Bindings connect the crossbar to the trestles, clear of the moving arm.
// Keep the two existing pullers and their hand positions.
func tractionBindings(m *Mesh, st *ArtStyle, pc RGB) {
	f := frameFor(st)
	m.Begin(1)
	m.SetMat(MatCloth)
	for _, s := range []float64{-1, 1} {
		for i := 0; i < f.bays; i++ {
			y := s * (.148 + .021*float64(i))
			m.Rod(v3(0, y, .68), v3(0, y+s*.012, .68), .035, .035, 6, hexc(0xd9b876))
		}
		f.plate(m, st, pc, 0, s*.218, .341, .094)
	}
}

// The ancient bolt-shooting tower has a firing station on its upper floor.
// Transport towers keep the raised bridge alone.
func towerBoltDeck(m *Mesh, st *ArtStyle, attack float64) {
	f := frameFor(st)
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Box(.126, -.092, 1.249, .232, .092, 1.417, f.wood, f.trim)
	m.Box(.017, -.031, 1.415, .353, .031, 1.461, f.trim, f.wood)
	for _, s := range []float64{-1, 1} {
		bend := v3(.248, s*.15, 1.469)
		tip := v3(.181, s*.262, 1.461)
		m.Rod(v3(.275, 0, 1.469), bend, .017, .013, 5, f.wood)
		m.Rod(bend, tip, .013, .009, 5, f.wood)
		m.Rod(tip, v3(.04+.157*attack, 0, 1.469), .004, .004, 3, hexc(0xf2d9b3))
	}
	if attack < .8 {
		m.Rod(v3(.044, 0, 1.473), v3(.339, 0, 1.473), .009, .008, 4, f.wood)
		m.SetMat(MatMetal)
		m.Rod(v3(.339, 0, 1.473), v3(.383, 0, 1.473), .017, .002, 5, st.Metal)
	}
}
