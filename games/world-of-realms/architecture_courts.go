package main

import "math"

func (w worksite) academy() {
	w.ground(3)
	switch {
	case w.is("athens", "makedon", "roma", "palmyra", "carthage"):
		style := ternI(w.is("athens", "palmyra"), colIonic, colDoric)
		stoa(w.Mesh, .28, .29, 2.72, 1.04, .58, style, marble, w.wall, w.st.Roof, false)
		stoa(w.Mesh, .28, 1.14, .91, ternF(w.key == "makedon", 2.31, 2.67), .47, style, marble, w.wall, w.st.Roof, true)
		w.Begin(1)
		w.SetMat(MatMarble)
		for _, y := range []float64{1.32, 2.53} {
			for _, x := range []float64{1.39, 2.35} {
				w.Box(x-.06, y, 0, x+.06, y+.14, .158, w.stone, marble)
			}
			w.Box(1.26, y-.032, .158, 2.47, y+.17, .218, w.stone, marble)
		}
		if w.is("athens", "makedon", "roma") {
			r := ternF(w.key == "makedon", .32, .24)
			w.Prism(1.86, 1.95, 0, .08, r, 8, w.stone)
			acol(w.Mesh, 1.86, 1.95, .08, .39, .074, style, marble, marble)
			w.Cylinder(1.86, 1.95, .47, .039, r, 12, marble)
			for i := 0; i < 9; i++ {
				a := float64(i) * math.Pi / 8
				w.Rod(v3(1.86, 1.95, .512), v3(1.86+math.Cos(a)*r, 1.95+math.Sin(a)*r, .512), .007, .006, 4, w.wood)
			}
			w.Face(w.wood, v3(1.86, 1.95, .52), v3(1.86, 1.95, .72), v3(1.86, 2.09, .52))
		}
		return
	case w.ea != nil:
		two := w.is("zhongyuan", "nihon", "haedong", "silla")
		if w.is("zhongyuan", "goguryeo") {
			eaHall2Story(w.Mesh, w.ea, &w.ea.minor, &w.ea.minor, .41, .31, 2.55, 1.19, .12, .46, .38, .129)
		} else {
			w.hall(.33, .29, 2.64, 1.11, .52, 3)
		}
		x := ternF(w.is("shuhan", "baekje", "dongwu"), .3, 2.047)
		w.hall(x, 1.42, x+.64, 2.59, .355, 1)
		if two {
			w.hall(.3, 1.42, .95, 2.59, .355, 1)
		}
		if w.is("goguryeo", "caowei", "baekje", "silla") {
			eaFenceRect(w.Mesh, ternI(w.key == "caowei", 2, 1), .123, .132, 2.864, 2.872, .26, .07, .73, w.stone, w.ea.minor.roof, false)
		}
		if w.key == "nihon" {
			w.shed(.53, 1.13, 2.49, 1.39, .37)
		}
	case w.felt():
		yurt(w.Mesh, w.st, 1.48, .89, ternF(w.key == "ulus", .697, .577), .57)
		for _, x := range []float64{.65, 2.32} {
			yurt(w.Mesh, w.st, x, 1.81, .37, .26)
		}
		if w.key == "kipchaks" {
			w.shed(.81, 1.28, 2.13, 1.64, .445)
		}
	case w.key == "tupinamba":
		longHouse(w.Mesh, w.st, .28, .37, 2.64, 1.24, .11, .74, true)
		w.SetMat(MatPlank)
		for i := 0; i < 8; i++ {
			y := 1.32 + .09*float64(i)
			w.Box(.35, y, 0, 2.56, y+.082, .136, w.wood, w.wood.Scale(1.23))
		}
	case w.is("ashur", "sumer", "babylon", "kemet", "achaemenid", "gojoseon", "yinshang"):
		w.hall(.3, .32, 2.67, 1.03, .59, 3)
		w.hall(.29, 1.24, .93, 2.51, .43, 1)
		if w.key == "ashur" {
			w.shed(1.13, 1.14, 2.64, 1.92, .48)
		}
		if w.key == "gojoseon" {
			w.SetMat(MatLog)
			w.Box(1.3, 1.14, 2e-2, 2.66, 1.29, .16, w.wood, w.wood)
		}
		if w.key == "yinshang" {
			earthTerrace(w.Mesh, .96, 1.1, 2.67, 1.56, .141, w.stone)
		}
		if w.is("kemet", "achaemenid") {
			colRow(w.Mesh, v3(1.04, 1.42, 0), v3(2.65, 1.42, 0), 6, .54, .047, colDoric, w.stone, w.wall)
			w.Box(.98, .98, .54, 2.68, 1.51, .62, w.wall, w.wall)
		}
		if w.key == "babylon" {
			niches(w.Mesh, wface{'y', 1.03}, .31, 2.64, 0, .54, .37, w.wall)
		}
		for i := 0; i < 10; i++ {
			x := 1.18 + float64(i%5)*.28
			y := 1.55 + float64(i/5)*.176
			w.SetMat(MatMud)
			w.Box(x, y, 0, x+.21, y+.134, .119, w.wall, hexc(0xc99668))
			w.Box(x+.013, y+.013, .121, x+.198, y+.125, .139, w.wall, hexc(0xdca278))
		}
		return
	default:
		// A cloister and library are distinct wings with their own eaves.
		// Neither the temple minaret nor the civic bell tower is reused.
		w.hall(.28, .28, 2.67, 1.08, .58, 3)
		w.hall(.28, 1.32, .93, 2.54, .44, 1)
		if w.is("eastrome", "hindsultan", "eranshahr", "castile", "maghreb", "manden", "timurid", "comuni", "angkor_realm") {
			w.hall(2.1, 1.32, 2.67, 2.54, .44, 1)
		}
		if w.is("england", "norse", "heptarchy", "slavia", "rusnorse", "poland", "bulgaria", "bengal", "irrawaddy") {
			w.shed(1.02, 1.13, 2.54, 1.45, .442)
		} else {
			w.arcadedPorch(.47, 2.54, 1.11, 1.47, .47, 5)
		}
		if w.key == "reich" {
			w.SetMat(MatBrick)
			w.Prism(2.24, 2.007, 0, .51, .414, 8, w.wall)
			w.SetMat(MatTile)
			w.Cone(2.24, 2.007, .51, .356, .473, 8, w.st.Roof)
		}
		if w.key == "poland" || w.key == "rusnorse" {
			w.SetMat(MatCut)
			top := euTower(w.Mesh, 2.46, 2.37, .22, .775, w.wall, MatCut)
			w.cover(2.24, 2.14, 2.68, 2.60, top)
		}
		if w.key == "hindsultan" || w.key == "timurid" || w.key == "eranshahr" {
			pishtaq(w.Mesh, wface{'y', 1.48}, 1.5, .687, .77, w.cloth, darkDoor)
		}
		if w.key == "maghreb" || w.key == "timurid" {
			w.SetMat(MatTile)
			w.Frustum(1.51, 2.1, .014, .152, .239, .348, 12, w.stone)
			w.Cylinder(1.51, 2.1, .17, .01, .277, 12, hexc(0x42899a))
			return
		}
	}
	w.Begin(1)
	w.SetMat(MatPlank)
	for _, x := range []float64{1.25, 1.76} {
		w.Box(x, 1.94, 0, x+.06, 2.25, .23, w.wood, w.wood)
	}
	w.Box(1.099, 1.94, .23, 1.91, 2.25, .281, w.wood, w.wood.Scale(1.36))
	w.SetMat(MatCloth)
	for _, x := range []float64{1.2, 1.49, 1.68} {
		w.Box(x, 1.98, .282, x+.164, 2.17, .299, hexc(0xab8656), hexc(0xf2e0b8))
		w.Rod(v3(x, 1.98, .31), v3(x, 2.17, .31), .023, .023, 6, hexc(0xe1c18c))
	}
}

// Open arches are built from voussoirs so the court remains visible below them.
func (w worksite) arcadedPorch(left, right, rear, front, h float64, n int) {
	w.Begin(1)
	w.SetMat(MatCut)
	span := (right - left) / float64(n)
	for j := 0; j <= n; j++ {
		x := left + span*float64(j)
		acol(w.Mesh, x, front, 0, h-.131, .042, colDoric, w.wall, w.stone)
		if j == n {
			break
		}
		for i := 0; i < 7; i++ {
			loc := func(k int, r float64) V3 {
				a := math.Pi * float64(k) / 7
				return v3(x+span*.5+math.Cos(a)*span*r, front, h-.14+math.Sin(a)*r*.29)
			}
			a, b, c, d := loc(i, .405), loc(i+1, .405), loc(i+1, .588), loc(i, .588)
			dz := v3(0, .048, 0)
			w.Face(ternRGB(i == 3, w.stone, w.wall), a.Add(dz), b.Add(dz), c.Add(dz), d.Add(dz))
			w.Face(w.stone.Scale(.74), a, b, b.Add(dz), a.Add(dz))
		}
	}
	w.Box(left-.074, rear, h-.01, right+.074, front+.068, h+.072, w.wall, w.stone.Scale(1.17))
}
func (w worksite) bazaar() {
	w.ground(4)
	switch {
	case w.key == "carthage":
		water(w.Mesh, v3(.15, .15, 0), v3(3.83, .15, 0), v3(3.83, .70, 0), v3(.15, .70, 0))
		w.Begin(1)
		w.SetMat(MatPlank)
		for i := 0; i < 16; i++ {
			x := .22 + float64(i)*.22
			w.Box(x, .34, 0, x+.21, 1.14, .126, w.wood, w.wood.Scale(1.16))
		}
		for _, x := range []float64{.3, 1.15, 2.72, 3.6} {
			w.post(v3(x, .36, 0), v3(x, .36, .42), .071)
		}
	case w.key == "tupinamba":
		longHouse(w.Mesh, w.st, .34, .34, 3.61, 1.01, .104, .56, true)
		for _, x := range []float64{.58, 1.78, 2.95} {
			w.Begin(1)
			w.SetMat(MatPlank)
			for _, dx := range []float64{-.33, .33} {
				w.post(v3(x+dx, 1.19, 0), v3(x+dx, 1.19, .53), .025)
			}
			w.SetMat(MatCloth)
			for _, d := range []float64{-1, 1} {
				w.Face(hexc(0xeac494), v3(x+d*.33, 1.19, .51), v3(x, 1.096, .294), v3(x, 1.291, .294))
			}
		}
	case w.felt():
		if w.key == "hunnic" {
			tent(w.Mesh, .495, .259, 3, .823, .661, w.kt.tent)
			break
		}
		if w.key == "ulus" {
			yurt(w.Mesh, w.st, 2, .678, .436, .397)
		}
		for _, x := range []float64{.78, 2.93} {
			wagonTent(w.Mesh, x, .71, .77, w.kt.tent, w.wood)
		}
	case w.is("eastrome", "sicily", "tamil", "palmyra"):
		w.hall(.33, .28, 3.63, .96, .56, 6)
		w.arcadedPorch(.44, 3.56, .91, 1.24, .51, 7)
	case w.key == "denmark":
		vikingHall(w.Mesh, .41, .32, 3.57, 1.12, w.st.Roof, w.wood)
	default:
		w.hall(.32, .34, 1.68, 1.07, .54, 2)
		w.hall(2.32, .34, 3.68, 1.07, .476, 2)
	}
	// Two rows of independent stalls leave the middle route entirely clear.
	for j, x := range []float64{.41, 2.63} {
		for i := 0; i < 3; i++ {
			y := 1.44 + float64(i)*.774
			shade := w.cloth.Mix(hexc(0xffefd3), .18+.23*float64((i+j)%3))
			mat := MatCloth
			if w.is("mexica", "gojoseon", "tupinamba", "sumer") {
				shade, mat = hexc(0xc4a369), MatThatch
			}
			r := rpk(eaGable, .49+.23*float64((i+j)%2), shade, shade.Scale(.77), shade, mat, .053)
			stall(w.Mesh, x, y, .87, .58, r, w.wood)
			if w.key == "burgundy" || w.key == "tamil" {
				w.SetMat(MatCloth)
				for k := 0; k < 4; k++ {
					xx := x + .207*float64(k)
					w.Face(ternRGB(k%2 == 0, shade, w.pc), v3(xx, y+.605, .39), v3(xx+.188, y+.605, .39), v3(xx+.188, y+.697, .12), v3(xx, y+.697, .12))
				}
			}
			if (i+j)%2 == 0 {
				goods(w.Mesh, x+.364, y+.225)
			} else {
				grainJar(w.Mesh, x+.433, y+.341, .20, .21, w.wall)
			}
		}
	}
	for _, x := range []float64{.63, 3.12} {
		if w.key == "tupinamba" {
			tupiPot(w.Mesh, x, 3.71, .132, hexc(0xf4eacd), hexc(0x9c4a32), darkDoor)
		} else {
			amphorae(w.Mesh, x, 3.65, 5, w.wall.Mix(hexc(0xaa6241), .61))
		}
	}
}
func estateHouse(key string) bool {
	switch key {
	case "gojoseon", "yinshang", "hatti", "ashur", "babylon", "sumer", "athens", "makedon", "slavia", "rusnorse", "tamil", "hindsultan", "irrawaddy", "angkor_realm", "lithuania", "palmyra", "phoenicia", "aulac", "goguryeo", "silla", "shuhan", "caowei", "dongwu", "yamato_court", "siam_realm", "abyssinia", "zipa", "tawantin", "bengal", "hellas":
		return true
	}
	return false
}
func (w worksite) house() bool {
	switch w.key {
	case "gojoseon":
		w.SetMat(MatMud)
		w.Frustum(.86, .83, 0, .19, .675, .61, 10, w.wall)
		w.SetMat(MatThatch)
		w.Hip(.32, .34, 1.42, 1.31, .17, .52, .108, .36, w.st.Roof)
		w.SetMat(MatBark)
		for _, x := range []float64{.594, .981} {
			w.post(v3(x, 1.468, 0), v3(x, 1.468, .348), .047)
		}
		w.GableY(.564, 1.03, 1.015, 1.541, .338, .157, .044, w.st.Roof, w.wood)
		door(w.Mesh, wface{'y', 1.405}, .796, .23, 0, .316)
		woodpile(w.Mesh, 1.60, .67, w.st)
		pot(w.Mesh, 1.51, 1.124)
	case "yinshang":
		earthTerrace(w.Mesh, .23, .27, 1.77, 1.43, .113, w.stone)
		w.Begin(1)
		w.SetMat(MatMud)
		w.Box(.32, .39, .113, 1.64, 1.27, .521, w.wall, w.wall)
		door(w.Mesh, wface{'y', 1.27}, .98, .222, .113, .337)
		w.SetMat(MatBark)
		for _, x := range []float64{.34, .78, 1.18, 1.63} {
			w.post(v3(x, 1.32, .113), v3(x, 1.32, .538), .032)
		}
		w.cover(.32, .36, 1.64, 1.34, .535)
		stairs52(w.Mesh, .747, 1.413, 1.22, 1.773, .113, w.stone)
	case "ashur", "babylon", "sumer", "hatti":
		w.SetMat(MatMud)
		flatBox(w.Mesh, .27, .23, 1.71, .94, 0, .569, MatMud, w.wall, parLip, .067, RGB{})
		w.Box(.27, .94, 0, .784, 1.59, .406, w.wall, w.wall)
		if w.key != "sumer" {
			w.Box(1.288, .937, 0, 1.709, 1.42, .475, w.wall, w.wall)
		}
		door(w.Mesh, wface{'y', .94}, 1.039, .237, 0, .371)
		if w.key == "ashur" {
			for _, x := range []float64{.829, 1.21} {
				w.Box(x-.042, .94, 0, x+.042, 1.115, .458, w.wall, w.stone)
			}
			w.Box(.757, .94, .426, 1.304, 1.146, .50, w.wall, w.stone)
		}
		if w.key == "babylon" {
			niches(w.Mesh, wface{'y', 1.59}, .274, .782, 0, .39, .161, w.wall)
		}
		if w.key == "hatti" {
			stairs52(w.Mesh, 1.46, .945, 1.76, 1.795, .58, w.stone)
		}
		pot(w.Mesh, 1.126, 1.327)
	case "makedon":
		w.hall(.28, .23, 1.61, .939, .54, 2)
		w.hall(.29, 1.11, .791, 1.71, .34, 1)
		w.SetMat(MatMarble)
		colRow(w.Mesh, v3(.95, 1.146, 0), v3(1.59, 1.146, 0), 3, .46, .036, colDoric, w.stone, w.wall)
		w.Box(.886, .9, .45, 1.666, 1.237, .494, w.wall, w.stone)
		amphorae(w.Mesh, 1.18, 1.45, 4, w.wood)
	case "athens":
		stoa(w.Mesh, .26, .24, 1.75, .97, .41, colIonic, w.wall, w.wall, w.st.Roof, false)
		w.SetMat(MatPlaster)
		flatBox(w.Mesh, .25, 1.044, .763, 1.685, 0, .44, MatPlaster, w.wall, parLip, .052, RGB{})
		door(w.Mesh, wface{'x', .763}, 1.283, .21, .01, .32)
		amphorae(w.Mesh, 1.36, 1.46, 5, w.wood)
	default:
		return false
	}
	return true
}

func councilCourt(key string) bool {
	switch key {
	case "eastrome", "gaels", "zhongyuan", "ulus", "eranshahr", "reich", "osman", "norse", "mexica", "hunnic", "haedong", "maya_cities", "castile", "tawantin", "hindsultan", "comuni", "hungary", "slavia", "abyssinia", "manden", "portugal", "irrawaddy", "kipchaks", "lithuania", "timurid", "burgundy", "bohemia", "rajput", "roma", "armenia", "jurchen_jin", "khitan_liao", "shuhan", "dongwu", "arauco", "zipa", "denmark", "heptarchy", "rusnorse", "achaemenid", "lakedaimon", "makedon", "paurava", "kemet", "hatti", "aulac", "knossos", "yinshang", "sumer", "siam_realm", "baekje", "silla":
		return true
	}
	return false
}
func (w worksite) assemblyHall() bool {
	switch w.key {
	case "lithuania":
		w.Begin(0)
		w.SetMat(MatGround)
		w.Lathe(2, 2, 0, .36, [][2]float64{{0, 1.95}, {.45, 1.82}, {1, 1.53}}, 18, hexc(0x7f8948), true)
		p0 := len(w.Parts)
		w.Begin(1)
		pts := ringPts(2, 2, 1.48, 1.48, 18)
		for i, p := range pts {
			if p.Y > 2.35 {
				continue
			}
			eaFence(w.Mesh, 3, p, pts[(i+1)%len(pts)], .396, .057, w.wood, w.wood)
		}
		w.hall(.84, 1.22, 3.11, 2.19, .661, 3)
		w.shed(.95, 2.28, 3.03, 2.644, .446)
		w.SetMat(MatPlank)
		for _, x := range []float64{.79, 3.165} {
			for _, d := range []float64{-.157, .157} {
				w.post(v3(x, 1.711, .998), v3(x, 1.711+d, 1.393), .034)
			}
		}
		liftParts(w.Mesh, p0, 0, 0, .36)
		w.Begin(1)
		w.SetMat(MatPlank)
		w.Box(1.198, 2.597, .351, 2.809, 3.484, .411, w.wood, w.wood.Scale(1.22))
		stairs52(w.Mesh, 1.328, 3.483, 2.672, 3.927, .443, w.wood)
	case "gaels":
		w.ground(4)
		w.hall(.49, .698, 3.39, 2.152, .762, 3)
		w.arcadedPorch(.688, 3.31, 2.115, 2.533, .607, 5)
		stairs52(w.Mesh, 1.172, 2.54, 2.864, 3.277, .214, w.stone)
		for _, x := range []float64{.43, 3.569} {
			w.SetMat(MatStone)
			w.Cylinder(x, 2.766, .015, .64, .166, 10, w.stone)
		}
	case "denmark":
		w.ground(4)
		vikingHall(w.Mesh, .44, .622, 3.547, 2.198, w.st.Roof, w.wood)
		for _, x := range []float64{.766, 3.181} {
			w.Begin(1)
			w.SetMat(MatPlank)
			w.Box(x-.238, 1.97, 0, x+.238, 2.395, .872, w.wood, w.wall)
			door(w.Mesh, wface{'y', 2.395}, x, .316, 0, .741)
			stepGable(w.Mesh, w.wall, false, x-.238, 1.99, x+.238, 2.393, .878, .337)
		}
		stairs52(w.Mesh, .77, 2.39, 3.204, 3.152, .234, w.stone)
	case "hunnic", "kipchaks", "ulus":
		w.ground(4)
		if w.key == "hunnic" {
			plankHall(w.Mesh, .645, .523, 3.331, 2.18, w.wall, w.wood)
		} else {
			yurt(w.Mesh, w.st, 1.98, 1.513, .924, .747)
			for _, x := range []float64{.534, 3.411} {
				if w.key == "ulus" {
					yurt(w.Mesh, w.st, x, 2.32, .421, .381)
				} else {
					wagonTent(w.Mesh, x, 2.397, .76, w.kt.tent, w.wood)
				}
			}
		}
		w.Begin(1)
		w.SetMat(MatPlank)
		w.Box(1.19, 2.18, 0, 2.773, 2.854, .172, w.wood, w.wood.Scale(1.2))
		stairs52(w.Mesh, 1.367, 2.839, 2.593, 3.36, .176, w.wood)
		for _, x := range []float64{1.22, 2.72} {
			w.post(v3(x, 2.788, 0), v3(x, 2.788, .875), .042)
		}
		w.SetMat(MatCloth)
		w.Face(w.cloth, v3(1.14, 2.056, 1.06), v3(2.84, 2.056, 1.06), v3(2.84, 2.89, .857), v3(1.14, 2.89, .857))
	case "zipa":
		w.ground(4)
		bohio(w.Mesh, 1.996, 1.37, .731, .653, .826, w.wall, w.st.Roof)
		for _, x := range []float64{.718, 3.28} {
			bohio(w.Mesh, x, 2.143, .437, .384, .511, w.wall, w.st.Roof)
			w.SetMat(MatBark)
			w.post(v3(x, 2.904, 0), v3(x, 2.904, .766), .05)
		}
		for i := 0; i < 13; i++ {
			a, b := float64(i)*math.Pi/13, float64(i+1)*math.Pi/13
			eaFence(w.Mesh, 3, v3(2+1.836*math.Cos(a), 2-1.836*math.Sin(a), 0), v3(2+1.836*math.Cos(b), 2-1.836*math.Sin(b), 0), .41, .044, w.wood, w.wood)
		}
	case "yinshang":
		w.ground(4)
		earthTerrace(w.Mesh, .285, .41, 3.711, 2.573, .338, w.stone)
		p0 := len(w.Parts)
		w.hall(.565, .664, 3.461, 1.89, .59, 3)
		w.SetMat(MatPlank)
		for i := 0; i < 8; i++ {
			x := .653 + float64(i)*.39
			w.post(v3(x, 2.148, 0), v3(x, 2.148, .527), .048)
		}
		w.cover(.563, 1.867, 3.462, 2.237, .52)
		liftParts(w.Mesh, p0, 0, 0, .338)
		stairs52(w.Mesh, 1.147, 2.533, 2.872, 3.48, .341, w.stone)
	default:
		return false
	}
	flagAt(w.Mesh, 3.558, .472, 1.372, w.pc)
	return true
}
