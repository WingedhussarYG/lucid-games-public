package main

import "math"

func ritualCourt(key string) bool {
	switch key {
	case "francia", "osman", "norse", "mexica", "arauco", "zipa", "thracia", "babylon", "gojoseon", "palmyra", "phoenicia", "sumer", "yamato_court", "caowei", "dongwu", "goguryeo", "lakedaimon", "aulac", "paurava", "tupinamba", "hellas", "khitan_liao", "jurchen_jin", "hunnic", "slavia", "abyssinia", "siam_realm":
		return true
	}
	return false
}
func (w worksite) sanctuary() bool {
	if !ritualCourt(w.key) {
		return false
	}
	switch w.key {
	case "francia":
		w.ground(3)
		euNave(w.Mesh, .33, .306, 2.324, 1.311, .74, w.wall, MatCut, w.st.Roof, MatSlate, 1.04, true)
		top := euTower(w.Mesh, 2.32, .919, .266, 1.32, w.wall, MatCut)
		capSpire(w.Mesh, 2.32, .919, .258, top, .74, w.st.Roof, MatSlate, 4)
		w.shed(.399, 1.41, .75, 2.55, .385)
		w.arcadedPorch(.47, 2.40, 2.28, 2.574, .47, 5)
		w.shed(2.18, 1.37, 2.59, 2.19, .39)
	case "osman":
		w.ground(3)
		flatBox(w.Mesh, .42, .395, 2.18, 1.827, .013, .739, MatCut, w.wall, parLip, .067, RGB{})
		domeP(w.Mesh, 1.3, 1.124, .752, .662, .163, 0, w.st.Roof, w.wall, true)
		minaretRound(w.Mesh, 2.445, .714, 1.628, .112, 2, 2, w.wall, w.st.Roof, true)
		w.arcadedPorch(.591, 2.051, 1.79, 2.231, .479, 4)
		for _, x := range []float64{.788, 1.31, 1.824} {
			domeP(w.Mesh, x, 2.01, .558, .207, .033, 0, w.st.Roof, w.wall, false)
		}
		stairs52(w.Mesh, .814, 2.234, 1.914, 2.71, .159, w.stone)
	case "norse":
		w.ground(3)
		euNave(w.Mesh, .364, .49, 2.23, 1.62, .614, w.wood, MatPlank, w.st.Roof, MatPlank, 1.18, false)
		w.SetMat(MatBark)
		for _, x := range []float64{.378, .766, 1.164, 1.547, 1.949, 2.211} {
			w.post(v3(x, 1.637, 0), v3(x, 1.637, .637), .039)
		}
		w.shed(1.937, 1.865, 2.589, 2.446, .848)
		w.SetMat(MatMetal)
		w.Frustum(2.271, 2.163, .437, .27, .148, .053, 10, hexc(0xb08e45))
		w.Rod(v3(2.271, 2.163, .707), v3(2.271, 2.163, .866), .021, .021, 6, w.wood)
		door(w.Mesh, wface{'y', 1.62}, 1.333, .261, 0, .483)
	case "mexica", "sumer", "babylon":
		w.ground(3)
		n := ternI(w.key == "babylon", 3, 2)
		z := steps(w.Mesh, .27, .24, 2.724, 1.941, n, .112, .104, w.stone)
		p := len(w.Parts)
		w.Begin(1)
		w.SetMat(ternMat(w.key == "mexica", MatPlaster, MatMud))
		if w.key == "mexica" {
			batterBox(w.Mesh, .821, .714, 2.177, 1.567, 0, .621, .082, w.wall)
			w.Box(.772, .617, .615, 2.252, 1.646, .734, hexc(0x9c4130), w.wall)
			door(w.Mesh, wface{'y', 1.563}, 1.5, .354, .013, .493)
		} else {
			flatBox(w.Mesh, .711, .632, 2.287, 1.44, 0, .559, MatMud, w.wall, parLip, .073, RGB{})
			for _, x := range []float64{.751, 1.181, 1.814, 2.21} {
				w.Box(x-.07, 1.425, 0, x+.071, 1.527, .582, w.wall, w.wall.Scale(1.2))
			}
			door(w.Mesh, wface{'y', 1.44}, 1.491, .308, 0, .39)
		}
		liftParts(w.Mesh, p, 0, 0, z)
		stairs52(w.Mesh, 1.012, 1.79, 1.99, 2.495, z, w.stone)
		for _, x := range []float64{.725, 2.285} {
			w.Cylinder(x, 2.373, 0, .224, .132, 8, w.wall)
			w.Frustum(x, 2.373, .224, .077, .121, .193, 9, w.wood)
		}
	case "arauco", "zipa":
		w.ground(3)
		w.Begin(1)
		w.SetMat(MatStone)
		w.Cylinder(1.48, 1.41, .013, .071, 1.068, 16, w.stone)
		if w.key == "arauco" {
			rewe(w.Mesh, 1.5, 1.391, 1.21, w.wood, hexc(0x65804a))
			for j := 0; j < 6; j++ {
				z := float64(j) * .139
				w.Box(1.337, 1.42, z, 1.65, 1.77-z*.296, z+.063, w.wood, w.wood.Scale(1.24))
			}
		} else {
			for i := 0; i <= 12; i++ {
				a := math.Pi * float64(i) / 12
				x, y := 1.5+math.Cos(a)*1.083, 1.481-math.Sin(a)*1.045
				w.SetMat(MatBark)
				w.post(v3(x, y, 0), v3(x, y, .714), .057)
				if i == 12 {
					break
				}
				b := a + math.Pi/12
				v := func(t, r, z float64) V3 { return v3(1.5+r*math.Cos(t), 1.481-r*math.Sin(t), z) }
				w.SetMat(MatThatch)
				w.Face(w.st.Roof, v(a, .817, .968), v(a, 1.289, .614), v(b, 1.289, .614), v(b, .817, .968))
			}
			w.Frustum(1.471, 1.351, .08, .242, .377, .256, 12, w.wall)
			w.Cylinder(1.471, 1.351, .322, .069, .172, 12, hexc(0xc89842))
		}
		for i := 0; i < 9; i++ {
			a := math.Pi * float64(i) / 8
			w.SetMat(MatRock)
			w.Sphere(1.46+1.085*math.Cos(a), 1.481+1.093*math.Sin(a), .062, .104, 6, w.stone)
		}
	case "thracia", "palmyra", "phoenicia":
		w.ground(3)
		if w.key == "palmyra" {
			stoa(w.Mesh, .38, .34, 2.57, 1.428, .647, colIonic, w.wall, w.stone, w.st.Roof, false)
		} else {
			if w.key == "thracia" {
				wallLoop(w.Mesh, .192, .209, 2.814, 2.78, .196, .09, MatStone, w.stone, parLip, .05, 0, 0, 0, 0, RGB{}, .923)
				w.hall(.536, .502, 2.464, 1.35, .526, 1)
			} else {
				flatBox(w.Mesh, .531, .324, 2.403, 1.31, 0, .638, MatCut, w.wall, parLip, .063, RGB{})
				door(w.Mesh, wface{'y', 1.31}, 1.48, .371, .011, .466)
				for _, x := range []float64{.726, 2.23} {
					acol(w.Mesh, x, 1.58, .013, .829, .074, colDoric, w.stone, w.wall)
				}
			}
		}
		steps(w.Mesh, .953, 1.839, 2.025, 2.524, 3, .086, .078, w.stone)
		w.Frustum(1.493, 2.144, .262, .143, .129, .225, 12, w.wood)
		w.Glow(hexc(0xffad36), v3(1.38, 2.144, .405), v3(1.617, 2.144, .405), v3(1.48, 2.144, .641))
	case "gojoseon":
		w.ground(3)
		w.Begin(1)
		w.SetMat(MatRock)
		dolmen(w.Mesh, 1.413, 1.223, .976, w.stone)
		for _, x := range []float64{.81, 1.19, 1.604, 2.051} {
			w.Frustum(x, 2.282, .014, .186, .07, .133, 8, w.wall)
			w.Cylinder(x, 2.282, .199, .011, .117, 8, w.wood.Scale(.6))
		}
	case "yamato_court":
		w.ground(3)
		raisedHall(w.Mesh, .724, .462, 2.312, 1.562, .286, .478, eaGable, w.st.Roof, w.wood, 5)
		loadingLadder(w.Mesh, 1.52, 1.589, .294, .318, w.wood)
		for j := 0; j < 9; j++ {
			haniwa(w.Mesh, .447+.269*float64(j), 2.262, .015, hexc(0xb57046))
		}
		eaFenceRect(w.Mesh, 3, .182, .192, 2.802, 2.821, .244, .045, .75, w.wood, w.wood, false)
	case "caowei", "dongwu", "goguryeo":
		w.ground(3)
		w.hall(.484, .31, 2.501, 1.197, .518, 2)
		for _, x := range []float64{.512, 2.486} {
			if w.key == "dongwu" {
				granary(w.Mesh, x, 1.673, .224, .405, w.ea)
				w.shed(x-.142, 1.965, x+.142, 2.49, .343)
			} else {
				w.shed(x-.175, 1.45, x+.175, 2.13, .399)
				que(w.Mesh, x, 2.54, .19, .131, .578, w.ea.baseC, w.ea.minor.roof, true)
			}
		}
		eaBase(w.Mesh, w.ea, 1.057, 1.534, 1.943, 2.322, .124, false)
		ding(w.Mesh, 1.5, 1.91, .126, .179, hexc(0x5c7057))
		if w.key == "dongwu" {
			wuBirds(w.Mesh, 1.51, 1.945, .378, .19)
		}
	case "aulac":
		w.ground(3)
		stiltBoatHouse(w.Mesh, .512, .415, 2.343, 1.268, w.wood, w.st.Roof)
		w.Begin(1)
		w.SetMat(MatPlank)
		w.Box(.76, 1.569, 0, 2.24, 2.42, .151, w.wood, w.wood.Scale(1.13))
		for _, x := range []float64{.899, 2.097} {
			bronzeDrum(w.Mesh, x, 2.117, .154, .192, .302, hexc(0x898657))
		}
	case "paurava":
		w.ground(3)
		w.Begin(1)
		w.SetMat(MatBrick)
		c := hexc(0xad6343)
		for i := 0; i < 5; i++ {
			z := .046 * float64(i)
			w.Box(1.33, .739, z, 1.665, 2.199, z+.045, c, c.Scale(1.16))
			w.Box(.324, 1.184, z, 2.674, 1.638, z+.044, c, c.Scale(1.15))
			w.Box(1.158, 2.14, z, 1.84, 2.438, z+.045, c, c)
		}
		w.shed(.971, .61, 2.028, 2.483, .872)
		w.Glow(hexc(0xff8c29), v3(1.404, 1.409, .23), v3(1.61, 1.437, .23), v3(1.51, 1.529, .41))
	case "khitan_liao":
		w.ground(3)
		eaHall2(w.Mesh, w.ea, &w.ea.hall, .461, .411, 1.418, 2.271, .162, .493, false)
		denseEave(w.Mesh, 2.32, 2.128, .283, .588, 13, hexc(0xece8e0), hexc(0x4a4a48))
	default:
		return false
	}
	return true
}
func (w worksite) watch() bool {
	if !w.is("england", "armenia", "hellas", "georgia", "phoenicia", "caowei", "dongwu", "goguryeo") {
		return false
	}
	w.Begin(1)
	w.SetMat(MatStone)
	h := 1.016
	switch w.key {
	case "armenia":
		w.Frustum(.5, .5, 0, h, .376, .276, 14, w.stone)
	case "dongwu":
		w.SetMat(MatPlank)
		for _, x := range []float64{.264, .731} {
			for _, y := range []float64{.244, .691} {
				w.post(v3(x, y, 0), v3(x, y, h), .051)
			}
		}
		for j := 0; j < 7; j++ {
			x := .073 + float64(j)*.123
			w.Box(x, .64, .113, x+.116, .964, .176, w.wood, w.wood.Scale(1.14))
		}
		w.post(v3(.264, .675, .16), v3(.731, .675, .913), .029)
	case "goguryeo", "caowei":
		earthTerrace(w.Mesh, .107, .109, .889, .898, .572, w.ea.baseC)
		w.SetMat(MatMud)
		w.Box(.248, .236, .566, .754, .738, h, w.wall, w.wall)
	default:
		w.Box(.166, .168, 0, .834, .832, h, w.stone, w.stone)
		for _, z := range []float64{.14, .814} {
			band(w.Mesh, w.wall, .165, .167, .835, .831, z, z+.063, .035)
		}
		for _, u := range []float64{.37, .62} {
			w.WinY(.836, u, .428, .642, .063, darkDoor, false)
			w.WinX(.839, u, .421, .654, .065, darkDoor, false)
		}
	}
	w.Begin(1)
	w.SetMat(MatPlank)
	w.Box(.078, .076, h, .922, .924, h+.073, w.wood, w.wood.Scale(1.186))
	for _, x := range []float64{.173, .827} {
		for _, y := range []float64{.16, .84} {
			w.post(v3(x, y, h), v3(x, y, h+.64), .038)
		}
		for _, z := range []float64{h + .151, h + .256} {
			w.post(v3(x, .142, z), v3(x, .864, z), .023)
			w.post(v3(.156, x, z), v3(.85, x, z), .023)
		}
	}
	if w.key == "georgia" {
		w.SetMat(MatMetal)
		w.Frustum(.5, .5, h+.08, .178, .137, .211, 10, w.wood)
		w.Glow(hexc(0xff972f), v3(.34, .492, h+.26), v3(.653, .492, h+.26), v3(.513, .511, h+.681))
	} else {
		w.cover(.16, .155, .84, .845, h+.642)
	}
	w.Begin(5)
	w.Flag(.21, .212, h+.525, .725, w.pc)
	return true
}

// Finishing details depend on the actual location of the native entrance and
// do not run on an already replaced layout.
func finishCourt(m *Mesh, k BKind, c *CivData, st *ArtStyle, pc RGB, age int) {
	if c == nil || !archV2 {
		return
	}
	w := siteOf(m, c, st, pc, age)
	switch k {
	case BHouse:
		switch w.key {
		case "shuhan", "dongwu", "phoenicia", "palmyra", "aulac", "bengal":
			m.Begin(1)
			m.SetMat(MatPlank)
			m.Box(.412, 1.423, .058, 1.439, 1.724, .153, w.wood, w.wood.Scale(1.17))
			stairs52(m, .614, 1.714, 1.172, 1.925, .155, w.wood)
			pot(m, 1.313, 1.615)
		case "irrawaddy", "angkor_realm":
			loadingLadder(m, ternF(w.key == "irrawaddy", .532, 1.383), 1.416, .274, .441, w.wood)
		case "slavia", "rusnorse", "lithuania":
			m.Begin(1)
			woodpile(m, ternF(w.key == "slavia", 1.71, .297), 1.438, st)
			if w.key == "rusnorse" {
				w.shed(.332, 1.413, .972, 1.722, .374)
			}
		case "hindsultan", "tamil":
			if w.key == "tamil" {
				w.shed(.41, 1.372, 1.494, 1.69, .452)
			} else {
				w.arcadedPorch(.483, 1.407, 1.348, 1.608, .446, 3)
			}
		}
	case BTownCenter:
		if !councilCourt(c.Key) {
			return
		}
		m.Begin(1)
		m.SetMat(MatCut)
		switch w.key {
		case "reich", "hindsultan", "timurid", "armenia", "portugal", "eastrome":
			y := ternF(w.key == "reich", 2.19, 2.951)
			w.arcadedPorch(.834, 3.138, y, y+.41, .634, 5)
			stairs52(m, 1.106, y+.415, 2.883, y+.86, .208, w.stone)
			if w.key == "timurid" {
				band(m, w.cloth, .756, y, 3.217, y+.493, .654, .711, .005)
			}
		case "norse", "heptarchy", "rusnorse", "slavia", "aulac", "hungary":
			m.SetMat(MatPlank)
			m.Box(.812, 2.374, 0, 3.192, 3.217, .237, w.wood, w.wood.Scale(1.173))
			stairs52(m, 1.258, 3.216, 2.746, 3.826, .24, w.wood)
			if w.key == "slavia" || w.key == "rusnorse" {
				w.shed(.967, 2.609, 3.026, 3.152, .766)
			}
		case "lakedaimon":
			for _, x := range []float64{.441, 3.298} {
				m.Box(x, 1.76, 0, x+.218, 3.208, .171, w.stone, w.stone.Scale(1.22))
			}
		case "makedon", "roma", "hatti", "paurava", "achaemenid":
			y := ternF(w.key == "makedon", 2.148, 2.691)
			stairs52(m, .811, y, 3.188, y+.755, .225, w.stone)
			if w.key == "paurava" {
				colRow(m, v3(.713, 2.677, 0), v3(3.282, 2.677, 0), 7, .686, .043, colPost, w.wood, w.wood)
			}
		case "bohemia":
			m.Box(1.21, 2.61, .521, 2.572, 2.976, .61, w.wood, w.stone)
			for _, x := range []float64{1.237, 2.545} {
				w.post(v3(x, 2.869, 0), v3(x, 2.869, .621), .047)
			}
		case "osman":
			for i := 0; i < 5; i++ {
				x := .821 + .566*float64(i)
				m.Box(x-.243, 2.784, 0, x+.243, 3.162, .434, w.wall, w.wall)
				archDoor(m, wface{'y', 3.162}, x, .259, .384)
				domeP(m, x, 2.957, .438, .217, .046, 0, st.Roof, w.wall, false)
			}
		case "eranshahr", "rajput", "irrawaddy", "sumer", "manden", "abyssinia", "tawantin", "maya_cities", "mexica", "kemet":
			stairs52(m, .757, 2.798, 3.233, 3.714, .285, w.stone)
			for _, x := range []float64{.816, 3.171} {
				m.Box(x-.078, 2.731, 0, x+.078, 2.882, .704, w.wall, w.stone)
			}
		case "jurchen_jin":
			gateHall(m, w.ea, &w.ea.minor, 1.342, 3.279, 2.553, 3.721, .104, .401)
		}
	case BTower:
		if age == 1 && w.is("lithuania", "reich") {
			w.earlyWatch()
		}
		switch w.key {
		case "burgundy":
			m.Begin(1)
			m.SetMat(MatBrick)
			for _, z := range []float64{.321, .817} {
				band(m, w.wall, .158, .158, .842, .842, z, z+.082, .021)
			}
		case "ulus":
			m.Begin(1)
			m.SetMat(MatPlank)
			for _, x := range []float64{.149, .851} {
				w.post(v3(x, .863, 0), v3(.508, .786, .819), .033)
			}
		}
	case BUniversity:
		if w.key == "lakedaimon" {
			m.Begin(1)
			m.SetMat(MatStone)
			m.Box(.332, 1.461, 0, .576, 2.681, .187, w.stone, w.stone)
		}
	case BCastle:
		switch w.key {
		case "gaels", "irrawaddy", "maya_cities":
			for _, x := range []float64{1.437, 2.563} {
				flatBox(m, x-.187, 3.228, x+.187, 3.766, 0, 1.129, MatStone, w.stone, parSquare, .097, RGB{})
				slits(m, wface{'y', 3.766}, x-.168, x+.168, .738, .203, 2)
			}
			m.Box(1.451, 3.316, .733, 2.534, 3.698, .907, w.stone, w.stone)
		case "norse", "hunnic", "kipchaks", "tupinamba":
			for _, x := range []float64{1.417, 2.586} {
				woodTower(m, x, 3.532, .207, 1.019, w.wood, st.Roof)
			}
			if w.key == "tupinamba" {
				eaFenceRect(m, 3, .873, .862, 3.148, 3.206, .545, .058, .523, w.wood, w.wood, true)
				eaFence(m, 3, v3(1.72, 3.241, 0), v3(1.72, 3.661, 0), .602, .07, w.wood, w.wood)
			}
		case "siam_realm":
			for _, x := range []float64{.393, 3.607} {
				m.SetMat(MatBrick)
				m.Box(x-.14, .66, 1.067, x+.14, 3.326, 1.232, w.wall, w.wall)
				m.Crenel(x-.141, .66, x+.141, 3.326, 1.232, .129, w.wall)
			}
		case "knossos", "timurid":
			m.SetMat(MatBrick)
			for _, x := range []float64{1.339, 2.698} {
				m.Box(x-.24, 3.226, 0, x+.23, 3.733, 1.114, w.wall, w.wall)
			}
			m.Box(1.363, 2.996, 0, 2.15, 3.178, .729, w.wall, w.wall)
		}
	case BMonastery:
		switch w.key {
		case "tupinamba":
			w.post(v3(1.5, 1.493, 0), v3(1.5, 1.493, 1.296), .047)
			for i := 0; i < 11; i++ {
				a := math.Pi * float64(i) / 10
				m.SetMat(MatCloth)
				m.Rod(v3(1.5, 1.493, 1.121), v3(1.5+.418*math.Cos(a), 1.493, 1.191+.458*math.Sin(a)), .049, .008, 5, ternRGB(i%2 == 0, hexc(0xb73e2b), hexc(0xe8b640)))
			}
		case "hellas", "lakedaimon", "hunnic":
			for _, x := range []float64{.559, 2.361} {
				m.SetMat(MatStone)
				m.Cylinder(x, 2.313, 0, .26, .16, 8, w.stone)
				m.Frustum(x, 2.313, .26, .099, .14, .202, 8, w.wall)
			}
			stairs52(m, 1.042, 2.403, 1.928, 2.836, .126, w.stone)
		case "abyssinia":
			w.shed(1.192, 2.324, 1.862, 2.696, .558)
		}
	case BDock:
		if age == 0 {
			w.landing()
		}
		switch w.key {
		case "athens", "makedon", "achaemenid", "ashur":
			m.Begin(1)
			m.SetMat(MatPlank)
			n := ternI(w.key == "athens", 4, 2)
			for j := 0; j < n; j++ {
				x := .664 + float64(j)*.199
				w.post(v3(x, 1.201, .17), v3(x, ternF(w.key == "makedon", 2.132, 2.685), .026), .041)
			}
			if w.key == "ashur" {
				m.Box(2.196, 1.511, .145, 2.396, 1.998, .54, w.stone, w.wall)
			}
		}
	case BFarm:
		m.Begin(1)
		m.SetMat(MatThatch)
		for j := 0; j < 3; j++ {
			x := .26 + float64(j)*.117
			m.Frustum(x, .29, .068, .266, .071, .051, 7, st.Roof.Mix(hexc(0xd8bb63), .74))
			m.Cylinder(x, .29, .182, .038, .079, 7, w.wood)
		}
	}
}
func nurseryPens(m *Mesh, c *CivData, st *ArtStyle) {
	if c == nil {
		return
	}
	switch c.Key {
	case "mexica", "maya_cities", "haedong", "nusantara", "norse", "tupinamba":
		for _, side := range []float64{-1, 1} {
			x := 1.50 + side*.484
			if c.Key == "mexica" {
				nurseryFence58(m, st.Wood, x, 1.88, x+side*.23, 2.305)
				nurseryFence58(m, st.Wood, x+side*.23, 2.305, x, 2.748)
			} else {
				nurseryFence58(m, st.Wood, x, 1.88, x, 2.742)
			}
		}
	case "ashur", "babylon", "sumer", "athens", "makedon", "lakedaimon", "carthage", "palmyra", "phoenicia", "gojoseon", "yinshang", "kipchaks", "ulus", "hunnic", "hindsultan", "rajput", "eastrome", "castile":
		m.Begin(1)
		mat := ternMat(st.WallM == MatMud, MatMud, MatStone)
		m.SetMat(mat)
		for _, x := range []float64{.274, 2.725} {
			m.Box(x-.051, 1.649, 0, x+.051, 2.743, .182, st.Wall, st.Stone)
		}
		switch c.Key {
		case "ashur", "hindsultan":
			for _, x := range []float64{.943, 2.071} {
				m.Box(x-.07, 1.619, 0, x+.07, 1.713, .802, st.Wall, st.Stone)
			}
		case "babylon":
			niches(m, wface{'y', 1.585}, .417, .962, .065, .678, .178, st.Wall)
		case "athens", "palmyra":
			colRow(m, v3(.398, 1.746, 0), v3(.934, 1.746, 0), 3, .559, .043, colDoric, st.Wall, st.Stone)
		case "gojoseon", "carthage", "kipchaks", "eastrome":
			hay(m, .62, 2.618)
			hay(m, .826, 2.618)
		case "yinshang", "makedon", "rajput", "hunnic":
			nurseryFence58(m, st.Wood, 1.057, 1.94, 1.057, 2.695)
		}
	}
}
func localFinish(m *Mesh, k BKind, st *ArtStyle, c *CivData, v int) *Mesh {
	if c == nil {
		return m
	}
	// Leave connected wall masks and moving leaves intact. Trim follows the
	// same axis as the gate, including its open/fortified variants.
	if k == BGate || k == BPalGate {
		g := NewMesh()
		L := float64(gateLen(k))
		if k == BGate {
			g.SetMat(MatCut)
			col := st.Stone.Mix(st.Accent, .31)
			if c.Key == "babylon" {
				col = hexc(0x345f9c)
			}
			g.Box(1.037, .873, 1.028, L-1.037, .914, 1.147, col, col)
			if eaCivOf(c) != nil {
				r := eaCivOf(c).minor
				r.o = .056
				g.Begin(2)
				eaRoof(g, &r, 1.021, .24, L-1.021, .761, 1.344)
				for _, x := range []float64{1.098, L - 1.098} {
					g.Rod(v3(x, .535, 1.18), v3(x, .535, 1.377), .052, .052, 6, st.Wood)
				}
			}
		} else {
			g.SetMat(MatPlank)
			for _, x := range []float64{.847, L - .847} {
				g.Box(x-.056, .35, .934, x+.056, .657, 1.089, st.Accent, st.Wood)
			}
		}
		if v&vGateY != 0 {
			g.Transform(func(p V3) V3 { return v3(p.Y, p.X, p.Z) })
		}
		m.Append(g)
	} else if k == BWall && c.Key == "nusantara" {
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(.236, .239, .012, .763, .761, .181, st.Stone, st.Stone.Scale(1.14))
	} else if k == BFishTrap && v != 1 {
		m.Begin(1)
		m.SetMat(MatBark)
		for j := 0; j < 4; j++ {
			a := float64(j)*math.Pi*2/14 + .20
			m.Cylinder(1.5+1.05*math.Cos(a), 1.5+1.05*math.Sin(a), .293, .068, .052, 7, st.Accent.Mix(st.Wood, .57))
		}
	}
	return m
}
