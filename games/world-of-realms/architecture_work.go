package main

import "math"

// A court owns its working space. The age pass can change materials and
// elevations as usual but must not fill a firing lane or loading aisle with houses.
func reservedCourt(k BKind, c *CivData) bool {
	if !archV2 || c == nil {
		return false
	}
	switch k {
	case BLumber, BMining, BMill, BBarracks, BArchery, BStable, BBlacksmith, BMarket, BUniversity, BSiege:
		return true
	case BHouse:
		return estateHouse(c.Key)
	case BMonastery:
		return civVariant(c, k) == bFortChurch || ritualCourt(c.Key)
	case BTownCenter:
		return councilCourt(c.Key)
	}
	return false
}

// Builders share the local timber, masonry, column treatments and roof recipes.
// Working shelters use the minor roof, never the adjacent palace's ornament.
type worksite struct {
	*Mesh
	key                          string
	st                           *ArtStyle
	kt                           *sKit
	ea                           *eaCiv
	pc, wood, stone, wall, cloth RGB
	age                          int
}

func siteOf(m *Mesh, c *CivData, st *ArtStyle, pc RGB, age int) worksite {
	w := worksite{m, c.Key, st, kitOf(c), eaCivOf(c), pc, st.Wood, st.Stone, st.Wall, st.Accent, age}
	if c.Key == "siam_realm" {
		w.kt = siamKit(age)
	}
	if w.ea != nil {
		w.wood, w.wall, w.stone = w.ea.col.Mix(hexc(0x715139), .78), w.ea.wall, w.ea.baseC
	} else if t := w.kt; t != nil {
		w.wood, w.wall, w.cloth = t.wood, t.wall, t.awn
		if t.base != (RGB{}) {
			w.stone = t.base
		}
	}
	return w
}
func (w worksite) is(keys ...string) bool {
	for _, key := range keys {
		if key == w.key {
			return true
		}
	}
	return false
}
func (w worksite) felt() bool              { return w.kt != nil && w.kt.tent != (RGB{}) }
func (w worksite) post(a, b V3, r float64) { w.Rod(a, b, r, r, 5, w.wood) }
func (w worksite) ground(s float64) {
	col := w.stone.Mix(hexc(0xb49a75), .68)
	if w.kt != nil {
		col = w.kt.pave
	}
	pave(w.Mesh, .13, .13, s-.13, s-.13, col)
}
func (w worksite) hall(x0, y0, x1, y1, h float64, n int) {
	switch {
	case w.ea != nil:
		roof := w.ea.minor
		roof.o = math.Min(.135, roof.o)
		eaHall2(w.Mesh, w.ea, &roof, x0, y0, x1, y1, .075, h, false)
	case w.kt != nil:
		t := *w.kt
		if t.roof != nil {
			roof := *t.roof
			roof.o = math.Min(.13, roof.o)
			t.roof = &roof
		}
		kitHall(w.Mesh, &t, x0, y0, x1, y1, h, n, true)
	default:
		ancHall(w.Mesh, w.st, x0, y0, x1, y1, h)
		for j := 0; j < n; j++ {
			door(w.Mesh, wface{'y', y1}, x0+(x1-x0)*(float64(j)+.5)/float64(n), .18, 0, h*.64)
		}
	}
	w.lintels(x0, y0, x1, y1, h)
}
func (w worksite) cover(x0, y0, x1, y1, h float64) {
	w.Begin(2)
	var r eaRoofP
	switch {
	case w.ea != nil:
		r = w.ea.minor
	case w.kt != nil && w.kt.roof != nil:
		r = *w.kt.roof
	case w.is("gojoseon", "yinshang", "yamato_court", "aulac", "paurava"):
		r = *rpk(eaGable, .84, w.st.Roof, w.wood, w.wall, MatThatch, .09)
		switch w.key {
		case "gojoseon":
			r.pitch = .58
		case "yamato_court":
			r.pitch = 1.18
		case "yinshang":
			r.form = eaHip
			r.hips = true
		case "aulac":
			r.sag = .31
		}
	case w.st.Key == "hellenic" || w.st.Key == "thrace" || w.st.Key == "roman":
		r = *rpk(eaGable, .46, w.st.Roof, w.wall, w.wall, MatTile, .065)
		if w.key == "makedon" {
			r.pitch = .64
		}
	default:
		w.SetMat(MatPlank)
		for x := x0; x <= x1+.01; x += .21 {
			w.Box(x-.022, y0-.09, h-.045, x+.022, y1+.09, h, w.wood, w.wood)
		}
		mat, top := MatThatch, w.cloth.Mix(hexc(0xc7a468), .77)
		if w.felt() {
			mat, top = MatCloth, w.kt.tent
		}
		w.SetMat(mat)
		w.Box(x0-.045, y0-.05, h, x1+.045, y1+.05, h+.055, top.Scale(.75), top)
		return
	}
	r.o = math.Min(r.o, .105)
	eaRoof(w.Mesh, &r, x0, y0, x1, y1, h)
}
func (w worksite) shed(x0, y0, x1, y1, h float64) {
	w.Begin(1)
	w.SetMat(MatPlank)
	for _, x := range []float64{x0, x1} {
		for _, y := range []float64{y0, y1} {
			w.bearing(x, y, h)
			d := ternF(x == x0, 1, -1)
			w.post(v3(x, y, h*.6), v3(x+d*math.Min(.2, (x1-x0)*.32), y, h-.026), .02)
		}
	}
	for _, y := range []float64{y0, y1} {
		w.Box(x0-.06, y-.036, h-.06, x1+.06, y+.036, h, w.wood, w.wood.Scale(1.16))
	}
	w.cover(x0, y0, x1, y1, h)
}
func (w worksite) timberYard() {
	w.ground(2)
	// The drying rack is open on both long sides. The stock projects past
	// the roof and the pale cut ends face the camera.
	h := .52
	if w.is("yamato_court", "aulac", "siam_realm", "irrawaddy") {
		h = .69
	}
	if w.is("ashur", "eranshahr", "slavia", "manden") {
		h = .61
	}
	if w.is("gaels", "heptarchy", "shuhan", "athens", "osman", "maghreb") {
		w.Begin(1)
		w.SetMat(MatPlank)
		for _, x := range []float64{.267, 1.699} {
			if w.is("gaels", "athens") {
				w.Cylinder(x, .919, 0, .197, .091, 8, w.stone)
			}
			if w.is("heptarchy", "shuhan", "maghreb") {
				w.post(v3(x, .278, .04), v3(x, .894, h+.061), .035)
			}
		}
		if w.is("shuhan", "osman") {
			w.Box(.162, .859, h+.074, 1.828, .923, h+.136, w.wood, w.wood.Scale(1.16))
		}
	}
	if w.is("sumer", "caliphate", "hindsultan", "maghreb", "francia", "baekje", "shuhan", "athens", "gaels", "bulgaria", "thracia", "heptarchy", "osman") {
		w.Begin(1)
		w.SetMat(MatPlank)
		for _, x := range []float64{.23, 1.71} {
			w.post(v3(x, .26, 0), v3(x, .26, h-.10), .039)
			w.post(v3(x, .91, 0), v3(x, .91, h+.13), .039)
			w.post(v3(x, .20, h-.12), v3(x, .98, h+.155), .042)
		}
		w.Begin(2)
		col, mat := w.st.Roof, w.st.RoofM
		if w.ea != nil {
			col, mat = w.ea.minor.roof, MatTile
		}
		if w.is("hindsultan", "caliphate", "sumer", "osman") {
			col, mat = w.cloth.Mix(hexc(0xdec288), .67), MatCloth
		}
		if w.kt != nil && w.kt.roof != nil {
			col, mat = w.kt.roof.roof, kitRoofMat(w.kt, MatTile)
		}
		w.SetMat(mat)
		for i := 0; i < 9; i++ {
			x := .14 + float64(i)*.185
			w.Face(col.Scale(1-.07*float64(i%2)), v3(x, .17, h-.09), v3(x+.185, .17, h-.09), v3(x+.185, 1, h+.20), v3(x, 1, h+.20))
		}
		w.SetMat(MatPlank)
		w.Box(.135, .949, h+.13, 1.81, 1, h+.196, w.wood, w.wood.Scale(1.2))
	} else {
		w.shed(.26, .28, ternF(w.is("makedon", "portugal", "gojoseon", "silla"), 1.39, 1.7), .91, h)
	}
	w.Begin(1)
	w.SetMat(MatPlank)
	for _, x := range []float64{.45, 1.5} {
		for _, d := range []float64{-1, 1} {
			w.post(v3(x, 1.4-d*.24, 0), v3(x, 1.4+d*.18, .42), .035)
		}
		w.Box(x-.055, .23, .015, x+.055, .99, .095, w.wood, w.wood)
	}
	cut := hexc(0xd3a66b)
	log := func(x0, x1, y, z, r float64) {
		w.SetMat(MatBark)
		w.Rod(v3(x0, y, z), v3(x1, y, z), r, r*.95, 8, w.wood.Scale(.85))
		w.SetMat(MatPlank)
		w.Rod(v3(x1, y, z), v3(x1+.009, y, z), r*.78, r*.78, 8, cut)
	}
	for row := 0; row < 3; row++ {
		for j := 0; j < 4-row; j++ {
			log(.17, 1.8-.04*float64(j), .37+.15*float64(j)+.075*float64(row), .17+.13*float64(row), .075)
		}
	}
	for i := 0; i < 3; i++ {
		log(.09, 1.89, 1.32+.16*float64(i%2), .345+.139*float64(i/2), .085)
	}
	switch w.key {
	case "hunnic", "kipchaks", "khitan_liao", "ulus":
		w.Box(.23, 1.18, .14, 1.78, 1.65, .20, w.wood, cut)
		for _, x := range []float64{.54, 1.46} {
			if w.key != "ulus" {
				wheel(w.Mesh, v3(x, 1.71, .19), .19, w.wood)
			} else {
				w.post(v3(x, 1.52, .06), v3(x+.17, 1.68, .17), .045)
			}
		}
	case "daiviet", "jurchen_jin":
		for i := 0; i < 4; i++ {
			y := .36 + .14*float64(i)
			w.post(v3(1.8, y, 0), v3(1.62, y, .91), .065)
		}
	case "yamato_court", "aulac", "siam_realm", "irrawaddy", "haedong", "yinshang", "zhongyuan":
		w.Box(.25, .25, .445, 1.74, .87, .50, w.wood, cut)
		for j := 0; j < 4; j++ {
			y := .25 + float64(j)*.16
			w.Box(.15, y, .50, 1.86, y+.11, .56, w.wood, cut)
		}
	case "england", "reich", "comuni", "slavia", "thracia", "tamil", "carthage", "ashur", "manden":
		for i := 0; i < 4; i++ {
			log(.21, 1.64, .23, .115+.12*float64(i), .063)
		}
	default:
		w.Cylinder(1.75, 1.03, 0, .17, .12, 9, w.wood)
		w.Cylinder(1.75, 1.03, .17, .015, .114, 9, cut)
		w.post(v3(1.75, 1.03, .17), v3(1.87, 1.02, .42), .018)
	}
}
func (w worksite) quarry() {
	w.ground(2)
	stone := w.stone.Mix(hexc(0x908376), .46)
	if w.is("hindsultan", "tamil", "rajput", "comuni", "angkor_realm", "eastrome", "reich") {
		stone = stone.Mix(hexc(0xab5437), .52)
	}
	stair := w.is("mexica", "maya_cities", "tawantin", "arauco", "tupinamba", "manden", "paurava", "yamato_court", "carthage", "sumer", "zipa")
	cave := w.is("gojoseon", "roma", "ashur", "hatti", "eastrome")
	ramp := w.is("timurid", "tamil", "angkor_realm", "daiviet", "athens", "makedon", "lakedaimon", "hellas", "aulac", "achaemenid", "baekje", "siam_realm", "rusnorse", "dongwu", "babylon", "thracia")
	w.Begin(1)
	w.SetMat(MatStone)
	for j := 0; j < 3; j++ {
		y := .18 + .36*float64(j)
		h := .16 + float64(2-j)*ternF(stair || ramp, .145, .06)
		w.Box(.15, y, 0, 1.23, y+.36, h, stone.Scale(.84), stone)
		for i := 0; i < 3; i++ {
			x := .16 + float64(i)*.36
			w.Box(x, y+.27, h-.1, x+.34, y+.375, h+.02, stone.Scale(.91), stone.Scale(1.16))
		}
	}
	if w.is("tawantin", "manden", "mexica", "tupinamba", "gojoseon") {
		w.SetMat(MatStone)
		for _, x := range []float64{.114, 1.126} {
			w.Box(x, .192, 0, x+.084, 1.247, .304, stone, stone.Scale(1.18))
		}
		if w.is("mexica", "manden") {
			stairs52(w.Mesh, .261, .504, .783, 1.294, .481, stone)
		}
		if w.key == "tupinamba" {
			w.SetMat(MatThatch)
			w.Frustum(.74, .386, .482, .172, .127, .227, 9, w.cloth)
		}
	}
	if cave {
		w.Box(.23, .18, .14, 1.14, .73, .78, stone, stone)
		w.WinY(.735, .67, .14, .68, .45, darkDoor, w.key == "eastrome" || w.key == "roma")
		w.Box(.29, .72, .68, 1.05, .86, .8, stone, stone.Scale(1.18))
		for _, x := range []float64{.35, .99} {
			w.Box(x-.065, .71, .15, x+.065, .84, .68, stone, stone)
		}
	} else if !stair {
		w.shed(.25, .24, .98, .84, ternF(ramp, .83, .68))
	}
	w.Begin(1)
	w.SetMat(MatPlank)
	if ramp || cave {
		for i := 0; i < 9; i++ {
			y := .44 + .135*float64(i)
			z := .69 - .068*float64(i)
			w.Face(w.wood.Scale(1+.08*float64(i%2)), v3(1.2, y, z), v3(1.77, y, z), v3(1.77, y+.135, z-.068), v3(1.2, y+.135, z-.068))
		}
		for _, x := range []float64{1.2, 1.77} {
			w.post(v3(x, .44, 0), v3(x, .44, .84), .048)
			w.post(v3(x, .44, .73), v3(x, 1.69, .09), .047)
		}
	} else if !stair || w.key == "zipa" {
		// A short prop for early and ancient sites. Only the later lifting
		// frames have a turning drum and a pulley.
		h := 1.14
		if w.is("ulus", "yinshang", "paurava", "zipa") {
			h = .91
		}
		if w.is("gaels", "gothia", "eranshahr", "slavia", "rajput", "jurchen_jin", "shuhan", "ashur", "england", "reich") {
			for _, x := range []float64{1.20, 1.77} {
				w.post(v3(x, .71, 0), v3(x, .71, h), .059)
			}
			w.post(v3(1.11, .71, h), v3(1.87, .71, h), .064)
		} else {
			for _, p := range []V3{v3(1.13, .37, 0), v3(1.76, .44, 0), v3(1.54, 1.11, 0)} {
				w.post(p, v3(1.46, .70, h), .047)
			}
		}
		w.post(v3(1.46, .42, h-.08), v3(1.46, 1.19, h+.08), .044)
		if w.age >= 1 && w.st.Key != "eastasia_anc" && !w.is("zipa", "hunnic", "kipchaks", "ulus", "goguryeo", "silla") {
			w.Rod(v3(1.386, 1.15, h), v3(1.534, 1.15, h), .088, .088, 9, w.wood.Scale(.78))
			w.Rod(v3(1.46, .7, .48), v3(1.46, 1.06, h), .014, .014, 5, hexc(0xd8bc89))
		}
		for _, x := range []float64{1.32, 1.6} {
			w.post(v3(x, 1.15, .51), v3(1.46, 1.15, h+.03), .014)
		}
		w.Frustum(1.46, 1.15, .32, .20, .114, .173, 9, hexc(0xb18251))
		w.Cylinder(1.46, 1.15, .52, .01, .151, 9, stone)
	} else {
		w.SetMat(MatStone)
		for i := 0; i < 3; i++ {
			y := .25 + .33*float64(i)
			z := .4 - .1*float64(i)
			w.Box(1.24, y, 0, 1.77, y+.34, z, stone, stone.Scale(1.12))
			w.SetMat(MatThatch)
			w.Frustum(1.5, y+.17, z, .24, .116, .159, 8, hexc(0xb98753))
			w.Cylinder(1.5, y+.17, z+.24, .012, .14, 8, stone)
			w.SetMat(MatStone)
		}
	}
	for _, q := range []V3{v3(.38, 1.56, 0), v3(.91, 1.58, 0), v3(.92, 1.07, .18)} {
		rocks := NewMesh()
		orePile(rocks, q.X, q.Y, ternRGB(q.X < .5, hexc(0xcda249), stone.Scale(1.18)))
		rocks.Transform(func(p V3) V3 { p.Z += q.Z; return p })
		w.Append(rocks)
	}
	if w.key == "dongwu" {
		w.Box(1.24, 1.53, .12, 1.77, 1.82, .32, w.wood, w.wood.Scale(1.23))
		wheel(w.Mesh, v3(1.51, 1.84, .14), .14, w.wood)
	}
}
func loadingLadder(m *Mesh, x, y, h, d float64, wood RGB) {
	m.SetMat(MatPlank)
	for _, dx := range []float64{-.098, .098} {
		m.Rod(v3(x+dx, y+d, 0), v3(x+dx, y, h+.07), .021, .021, 5, wood)
	}
	for j := 1; j < 6; j++ {
		t := float64(j) / 6
		m.Rod(v3(x-.098, y+d*(1-t), h*t), v3(x+.098, y+d*(1-t), h*t), .016, .016, 5, wood.Scale(1.3))
	}
}
func grainJar(m *Mesh, x, y, z, h float64, c RGB) {
	m.SetMat(MatMud)
	m.Lathe(x, y, z, h, [][2]float64{{0, .072}, {.36, .114}, {.68, .123}, {.89, .074}, {1, .083}}, 9, c, true)
	m.SetMat(MatThatch)
	m.Cone(x, y, z+h, .048, .097, 9, hexc(0xd9b66e))
}
func (w worksite) granaryYard() {
	w.ground(2)
	raised := w.is("gojoseon", "aulac", "yamato_court", "yinshang", "goguryeo", "paurava", "irrawaddy", "angkor_realm", "nusantara", "daiviet", "baekje", "silla")
	z := ternF(raised, .32, .09)
	if w.key == "yinshang" {
		z = .23
	}
	if w.felt() || w.key == "khitan_liao" {
		if w.key == "hunnic" {
			tent(w.Mesh, .176, .319, 1.144, .842, .774, w.kt.tent)
		} else if w.key == "kipchaks" {
			wagonTent(w.Mesh, .766, .662, 1.307, w.kt.tent, w.wood)
		} else {
			yurt(w.Mesh, w.st, .78, .72, .52, .42)
		}
	} else {
		if raised {
			w.SetMat(MatPlank)
			for _, x := range []float64{.29, .79, 1.24} {
				for _, y := range []float64{.30, 1.02} {
					w.post(v3(x, y, 0), v3(x, y, z), .055)
					w.Cylinder(x, y, z*.71, .035, .104, 8, w.wood.Scale(1.22))
				}
			}
		}
		w.SetMat(ternMat(raised, MatPlank, MatStone))
		w.Box(.14, .17, ternF(raised, z-.075, 0), 1.38, 1.25, z, w.wood, w.wood.Scale(1.2))
		store := NewMesh()
		s := w
		s.Mesh = store
		if w.kt != nil {
			kt := *w.kt
			kt.stilt = 0
			s.kt = &kt
		}
		s.hall(.235, .24, 1.28, 1.07, .58, ternI(w.key == "sumer", 2, 1))
		store.Transform(func(p V3) V3 { p.Z += z; return p })
		w.Append(store)
		w.Begin(1)
		w.SetMat(MatPlank)
		for i := 0; i < 5; i++ {
			x := .598 + .064*float64(i)
			w.Box(x, 1.088, z, x+.06, 1.111, z+.43, w.wood.Scale(.86), w.wood)
		}
		for _, h := range []float64{.075, .337} {
			w.Box(.57, 1.112, z+h, .942, 1.13, z+h+.029, w.wood.Scale(1.38), w.wood)
		}
		if raised {
			loadingLadder(w.Mesh, .75, 1.23, z, .435, w.wood)
		}
	}
	if w.key == "rajput" {
		w.shed(1.441, .284, 1.799, .927, .542)
	}
	w.Begin(1)
	w.SetMat(MatPlank)
	b := ternF(raised, .14, .08)
	w.Box(.16, 1.47, 0, 1.22, 1.79, b, w.wood, w.wood.Scale(1.13))
	clay := w.wall.Mix(hexc(0x9a5434), .65)
	for i, x := range []float64{.295, .56, .825, 1.09} {
		if raised && (i == 1 || i == 2) {
			continue
		}
		grainJar(w.Mesh, x, 1.63, b, .33+.038*float64(i%2), clay)
	}
	if w.is("dongwu", "roma", "ashur", "babylon", "lakedaimon", "achaemenid", "hatti", "palmyra", "sumer", "tamil") {
		for i := 0; i < 3; i++ {
			x := 1.53
			if w.key == "achaemenid" && i == 1 {
				x += .15
			}
			grainJar(w.Mesh, x, .33+.295*float64(i), 0, .358, clay)
		}
	}
	w.SetMat(MatStone)
	x, y := 1.54, 1.48
	if w.is("tupinamba", "mexica", "maya_cities", "zipa", "tawantin", "arauco", "gojoseon", "yinshang", "yamato_court", "aulac", "goguryeo", "baekje", "silla") {
		w.Frustum(x, y, 0, .28, .14, .223, 10, w.stone)
		w.Cylinder(x, y, .28, .015, .145, 10, w.wood.Scale(.58))
		w.post(v3(x, y, .29), v3(x+.23, y+.10, .75), .047)
		return
	}
	w.Cylinder(x, y, 0, .125, .305, 12, hexc(0x786c58))
	w.Frustum(x, y, .126, .135, .26, .212, 12, hexc(0xb7aea0))
	w.Cylinder(x, y, .26, .012, .065, 9, darkDoor)
	w.SetMat(MatPlank)
	w.post(v3(x-.145, y, .22), v3(x-.145, y, .37), .022)
	w.post(v3(x-.145, y, .37), v3(x+.24, y-.06, .37), .027)
	if w.is("irrawaddy", "angkor_realm", "daiviet", "jurchen_jin", "zhongyuan", "haedong", "nusantara") {
		w.post(v3(1.66, .34, 0), v3(1.66, .34, .61), .041)
		w.post(v3(1.66, .19, .67), v3(1.56, 1.4, .46), .046)
		w.Frustum(1.58, 1.19, .46, .25, .066, .15, 7, w.wood.Scale(1.18))
	}
}
