package main

import "math"

// Select an actual floor plan before the old fallback has placed a complete
// outbuilding. Nothing here changes bdefs, entrance tests or deployment tiles.
func planBuilding(m *Mesh, k BKind, c *CivData, st *ArtStyle, pc RGB, age int) bool {
	if c == nil {
		return false
	}
	w := siteOf(m, c, st, pc, age)
	switch k {
	case BLumber:
		w.timberYard()
	case BMining:
		w.quarry()
	case BMill:
		if w.kt != nil && w.kt.wind && age >= 2 {
			return false
		}
		w.granaryYard()
	case BBarracks:
		w.barracks()
	case BArchery:
		w.rangeYard()
	case BStable:
		w.stables()
	case BBlacksmith:
		if w.is("zhongyuan", "haedong", "goguryeo", "baekje", "silla", "mexica", "tawantin", "tupinamba", "maya_cities", "zipa", "kemet", "phoenicia", "daiviet", "timurid", "manden") {
			return false
		}
		w.smithy()
	case BSiege:
		w.assemblyYard()
	case BUniversity:
		if !w.is("england", "eastrome", "zhongyuan", "nihon", "ulus", "eranshahr", "caliphate", "reich", "norse", "haedong", "castile", "hindsultan", "comuni", "slavia", "maghreb", "manden", "bulgaria", "kipchaks", "timurid", "poland", "bengal", "roma", "shuhan", "caowei", "dongwu", "tupinamba", "heptarchy", "rusnorse", "achaemenid", "athens", "makedon", "ashur", "babylon", "carthage", "kemet", "palmyra", "sumer", "goguryeo", "baekje", "silla", "gojoseon", "yinshang", "tamil", "rajput", "hunnic", "irrawaddy", "angkor_realm") {
			return false
		}
		w.academy()
	case BMarket:
		if !w.is("eastrome", "francia", "gothia", "mexica", "hunnic", "portugal", "burgundy", "sicily", "tamil", "tupinamba", "denmark", "carthage", "ashur", "sumer", "gojoseon", "yinshang", "phoenicia", "palmyra", "kipchaks", "ulus") {
			return false
		}
		w.bazaar()
	case BHouse:
		return w.house()
	case BMonastery:
		return w.sanctuary()
	case BTownCenter:
		return w.assemblyHall()
	case BTower:
		return w.watch()
	default:
		return false
	}
	return true
}
func (w worksite) rack(x, y float64, n int) {
	w.Begin(1)
	w.SetMat(MatPlank)
	for _, xx := range []float64{x - .08, x + float64(n-1)*.272 + .08} {
		w.post(v3(xx, y, 0), v3(xx, y, .58), .038)
		w.post(v3(xx, y-.21, 0), v3(xx, y, .37), .021)
	}
	w.post(v3(x-.12, y, .39), v3(x+float64(n-1)*.272+.12, y, .39), .039)
	for i := 0; i < n; i++ {
		xx := x + float64(i)*.272
		zz := ternF(w.key == "makedon", 1.52, 1.02) + float64(i%2)*.13
		a := v3(xx, y-.066, .015)
		b := v3(xx+.065, y-.09, zz)
		w.SetMat(MatPlank)
		w.post(a, b, .019)
		w.SetMat(MatMetal)
		w.Rod(b, b.Add(v3(.008, 0, .15)), .047, .002, 5, w.stone.Scale(1.27))
		col := ternRGB(i%2 == 0, w.pc.Mix(w.cloth, .38), w.cloth.Mix(hexc(0xa94828), .56))
		w.SetMat(MatPlank)
		if w.ea != nil || w.is("ashur", "babylon", "hatti", "england", "reich", "burgundy", "roma", "francia", "eastrome", "castile", "georgia", "tawantin") {
			f := wface{'y', y + .045}
			f.box(w.Mesh, xx-.109, .139, xx+.109, .49, 0, .03, col, col)
			f.quad(w.Mesh, w.stone.Scale(1.25), xx-.018, .15, xx+.018, .49, .033)
			w.Face(col, f.p(xx-.109, .14, .03), f.p(xx+.109, .14, .03), f.p(xx, .026, .03))
		} else {
			axis := v3(.12, 1, .24)
			p := v3(xx, y+.04, .293)
			w.Rod(p, p.Add(axis.Mul(.056)), .139, .14, 10, w.wood)
			w.Rod(p.Add(axis.Mul(.057)), p.Add(axis.Mul(.077)), .113, .117, 10, col)
			w.SetMat(MatMetal)
			w.Sphere(xx+.008, y+.128, .31, .039, 6, hexc(0xd4ad64))
		}
	}
}
func (w worksite) trainingGate() {
	w.Begin(1)
	mat, col := MatPlank, w.wood
	if w.is("georgia", "armenia", "gaels", "poland", "portugal", "comuni", "sicily", "francia", "eastrome", "castile", "angkor_realm") {
		mat, col = MatCut, w.stone
	}
	if w.is("reich", "burgundy", "bulgaria", "manden", "bengal", "hindsultan") {
		mat, col = MatBrick, w.wall
	}
	if w.ea != nil {
		col = w.ea.col
	}
	w.SetMat(mat)
	b := ternF(mat == MatPlank, .06, .115)
	h := ternF(w.is("england", "hungary", "comuni", "daiviet", "hindsultan", "georgia"), .97, .76)
	for _, x := range []float64{1.12, 1.88} {
		w.Box(x-b, 2.56, 0, x+b, 2.77, h, col, col)
		w.Box(x-b-.032, 2.53, h-.15, x+b+.032, 2.79, h-.081, col.Scale(1.2), col)
	}
	w.Box(.94, 2.56, h-.07, 2.06, 2.77, h+.029, col, col.Scale(1.07))
	if w.is("reich", "burgundy", "bulgaria", "poland") {
		for i := 0; i < 4; i++ {
			a := float64(i) * .12
			w.Box(.99+a, 2.56, h+a*.8, 2.01-a, 2.77, h+a*.8+.10, col, col.Scale(1.25))
		}
	} else if w.ea != nil || w.is("lithuania", "slavia", "daiviet", "siam_realm", "nusantara", "england", "irrawaddy") {
		w.cover(.97, 2.48, 2.03, 2.78, h+.03)
	} else if mat == MatCut || w.is("caliphate", "eranshahr", "hindsultan") {
		for i := 0; i < 10; i++ {
			arc := func(u float64) V3 { return v3(1.5+.292*math.Cos(u), 2.756, h-.27+.23*math.Sin(u)) }
			w.Rod(arc(math.Pi*float64(i)/10), arc(math.Pi*float64(i+1)/10), .056, .056, 6, col.Scale(1.15))
		}
	}
}
func (w worksite) barracks() {
	// Preserve native arcades, temple terraces and barrack houses. Only the
	// layouts that used civilian or cavalry kit need new quarters.
	custom := w.is("norse", "makedon", "ulus", "hunnic", "kipchaks", "zipa", "tupinamba", "kemet", "irrawaddy", "angkor_realm", "rajput")
	if f := ancBuilders[w.key]; f != nil && !custom && f(w.Mesh, BBarracks, w.st, w.pc) {
		switch w.key {
		case "denmark", "roma", "gojoseon":
			return
		case "arauco":
			w.SetMat(MatBark)
			for _, x := range []float64{.31, 2.69} {
				w.post(v3(x, 1.45, 0), v3(x, 1.45, .98), .048)
			}
			return
		case "ashur", "athens", "lakedaimon", "carthage":
			w.rack(1.11, 1.53, 4)
		case "sicily", "eastrome", "manden", "maghreb", "hindsultan", "abyssinia", "tamil", "osman", "caliphate", "eranshahr":
			w.rack(.4, 2.48, 3)
			w.rack(2.08, 2.48, 3)
		default:
			w.rack(.45, 2.49, 3)
		}
		return
	}
	w.ground(3)
	switch {
	case w.key == "norse":
		vikingHall(w.Mesh, .33, .33, 2.36, .96, w.st.Roof, w.wood)
		vikingHall(w.Mesh, .35, 1.07, 1.04, 2.16, w.st.Roof, w.wood)
	case w.key == "jurchen_jin":
		jurchenLogHouse(w.Mesh, w.ea, .35, .35, 2.44, 1.14)
	case w.key == "khitan_liao" || w.felt():
		count := ternI(w.is("kipchaks", "hunnic"), 2, 3)
		for i := 0; i < count; i++ {
			x := .72 + float64(i)*ternF(count == 3, .78, 1.43)
			if w.key == "hunnic" {
				tent(w.Mesh, x-.42, .33, .88, 1, .74, w.kt.tent)
			} else {
				yurt(w.Mesh, w.st, x, .72, .355, .42)
			}
		}
	case w.key == "zipa":
		roundHouse(w.Mesh, w.st, .83, .89, .49, .44, MatMud, w.wall)
	case w.key == "tupinamba":
		longHouse(w.Mesh, w.st, .33, .39, 2.54, 1.14, .088, .72, true)
	case w.is("nusantara", "lithuania", "georgia", "bulgaria", "irrawaddy", "sumer"):
		w.hall(.32, .29, 2.56, 1, .54, 2)
		w.hall(.33, 1.24, 1.02, 2.13, .45, 1)
	case w.is("burgundy", "poland", "bohemia", "rajput"):
		w.hall(.29, .28, 1.32, 1.18, .58, 1)
		w.hall(1.67, .28, 2.7, 1.18, .58, 1)
		if w.key == "burgundy" {
			for _, x := range []float64{.29, 1.67} {
				stepGable(w.Mesh, w.wall, true, x, .28, x+1.03, 1.18, .58, .49)
			}
		}
		if w.key == "bohemia" {
			cart(w.Mesh, .44, 1.58)
		}
		if w.key == "rajput" {
			for _, x := range []float64{.69, 2.21} {
				chhatri(w.Mesh, w.st, x, .73, .61, .23)
			}
		}
	case w.key == "makedon":
		stoa(w.Mesh, .38, .28, 2.61, 1.07, .51, colDoric, marble, w.wall, w.st.Roof, false)
	case w.ea != nil:
		w.hall(.31, .32, ternF(w.is("shuhan", "caowei", "dongwu"), 2.11, 2.63), 1.12, .49, 3)
		if w.key == "goguryeo" {
			wangLou(w.Mesh, w.ea, 2.51, 2.18, .192, 2, 0)
		}
		if w.is("shuhan", "caowei", "dongwu") {
			wangLou(w.Mesh, w.ea, 2.54, .63, .18, 2, 0)
		}
	default:
		w.hall(.31, .33, 2.65, 1.12, .54, 3)
	}
	w.Begin(1)
	switch {
	case w.ea != nil:
		eaFenceRect(w.Mesh, ternI(w.key == "jurchen_jin", 3, 1), .155, .155, 2.845, 2.845, .31, .07, .86, w.stone, w.ea.minor.roof, false)
		eaBanners(w.Mesh, []float64{.37, .67}, 1.54, w.pc, w.key == "nihon")
		if w.is("zhongyuan", "silla") {
			warDrum(w.Mesh, 2.22, 1.76, hexc(0xa83323))
		}
	case w.kt != nil:
		kitYard(w.Mesh, w.kt, .15, .15, 2.85, 2.85)
	default:
		wallLoop(w.Mesh, .15, .15, 2.85, 2.85, .275, .09, MatStone, w.stone, parLip, .038, 0, 0, 0, 0, RGB{}, .83)
	}
	if !w.is("zipa", "tupinamba", "hunnic", "ulus", "kipchaks", "makedon", "paurava", "khitan_liao") {
		w.trainingGate()
	}
	if w.is("makedon", "shuhan", "silla", "baekje", "haedong", "caowei", "paurava", "hunnic", "ulus", "khitan_liao") {
		w.rack(.66, 2.035, 7)
	} else if w.key == "kipchaks" {
		w.rack(.4, 1.57, 2)
		w.rack(1.11, 2.23, 4)
		w.rack(2.34, 1.57, 2)
	} else {
		w.rack(.38, 2.49, 3)
		if w.key != "goguryeo" {
			w.rack(2.12, 2.49, 3)
		}
	}
	if w.key == "heptarchy" || w.key == "england" {
		w.post(v3(1.55, 1.75, 0), v3(1.55, 1.75, .57), .047)
		w.post(v3(1.37, 1.75, .45), v3(1.73, 1.75, .45), .039)
		w.Sphere(1.55, 1.75, .64, .096, 6, hexc(0xc89e59))
	}
	if w.ea == nil {
		flagAt(w.Mesh, .28, 1.77, 1.22, w.pc)
	}
}
func (w worksite) rangeYard() {
	w.ground(3)
	// Archers stand under a narrow side roof. A clear strip the full
	// length of the yard leads to three stepped butts visible from +x,+y.
	w.shed(2.05, .32, 2.62, 2.65, .49)
	w.Begin(1)
	w.SetMat(MatPlank)
	for _, y := range []float64{.37, 1.47, 2.57} {
		w.post(v3(2.05, y, 0), v3(2.05, y, .49), .035)
		w.Box(1.77, y-.088, 0, 2.63, y+.088, .061, w.wood, w.wood.Scale(1.27))
	}
	timber := w.is("lithuania", "slavia", "rusnorse", "heptarchy", "burgundy", "dongwu", "norse")
	if timber {
		w.SetMat(MatLog)
		for j := 0; j < 6; j++ {
			z := .061 + .117*float64(j)
			w.post(v3(.29, .2, z), v3(.29, 2.8, z), .068)
		}
	} else {
		w.SetMat(MatMud)
		for j := 0; j < 4; j++ {
			a := .06 * float64(j)
			w.Box(.14+.38*a, .18+a, a*2, .68-a, 2.82-a, a*2+.129, w.stone.Mix(hexc(0x987344), .58), w.stone.Mix(hexc(0xab8f52), .55))
		}
	}
	for j, y := range []float64{.63, 1.48, 2.33} {
		h := .68 + .115*float64(j)
		if w.is("baekje", "silla", "zhongyuan", "goguryeo", "haedong") {
			h += .08
		}
		w.SetMat(MatPlank)
		for _, dy := range []float64{-.134, .134} {
			w.post(v3(.74, y+dy, .01), v3(.58, y+dy, h+.18), .029)
		}
		if w.ea != nil || w.is("siam_realm", "angkor_realm", "daiviet", "tamil", "jurchen_jin") {
			f := wface{'x', .638}
			f.box(w.Mesh, y-.263, h-.264, y+.263, h+.265, -.045, 0, hexc(0xe1cfad), hexc(0x99764d))
			for i, r := range []float64{.213, .148, .073} {
				f.quad(w.Mesh, []RGB{hexc(0xb53c26), hexc(0xf6e9ca), hexc(0x262025)}[i], y-r, h-r, y+r, h+r, .005+.004*float64(i))
			}
		} else {
			for i, r := range []float64{.267, .209, .135, .072} {
				x := .602 + .029*float64(i)
				w.Rod(v3(x, y, h), v3(x+.031, y, h+.006), r, r, 14, []RGB{hexc(0xdac292), hexc(0xb53925), hexc(0xf3e3bc), hexc(0x73251a)}[i])
			}
		}
	}
	if w.key == "ashur" || w.key == "babylon" {
		w.SetMat(MatBrick)
		niches(w.Mesh, wface{'x', .64}, .23, 2.71, .02, .41, .31, w.wall)
	}
	flagAt(w.Mesh, 2.71, .25, 1.11, w.pc)
}
func (w worksite) stables() {
	w.ground(3)
	w.Begin(1)
	split := w.is("eastrome", "daiviet", "poland", "norse", "caowei")
	if w.felt() {
		yurt(w.Mesh, w.st, .76, .76, .49, .46)
		w.shed(1.39, .34, 2.69, 1.11, .55)
	} else if split {
		w.shed(.32, .35, 1.27, 1.17, .58)
		w.shed(1.73, .35, 2.68, 1.17, .58)
	} else {
		w.shed(.31, .33, 2.68, 1.2, .58)
	}
	w.Begin(1)
	w.SetMat(MatPlank)
	for j := 0; j < 5; j++ {
		x := .30 + .48*float64(j)
		if (split && j == 2) || (w.felt() && j < 2) {
			continue
		}
		w.Box(x, .31, 0, x+.475, .401, .56, w.wood.Scale(.62), w.wood)
		for _, dx := range []float64{.0, .467} {
			w.post(v3(x+dx, 1.17, 0), v3(x+dx, 1.17, .58), .034)
			end := ternF(w.is("irrawaddy", "siam_realm", "georgia", "dongwu", "goguryeo", "baekje", "silla", "haedong"), 1.89, 1.63)
			w.post(v3(x+dx, end, 0), v3(x+dx, end, .36), .031)
			for _, z := range []float64{.12, .281} {
				w.Box(x+dx-.018, .37, z, x+dx+.018, end, z+.061, w.wood, w.wood.Scale(1.18))
			}
		}
		if w.is("burgundy", "sicily", "eastrome", "carthage", "caliphate") {
			w.SetMat(MatCut)
			for i := 0; i < 8; i++ {
				a := func(i int) V3 {
					t := float64(i) * math.Pi / 8
					return v3(x+.235+.225*math.Cos(t), 1.18, .36+.19*math.Sin(t))
				}
				w.Rod(a(i), a(i+1), .041, .041, 5, w.wall)
			}
			w.SetMat(MatPlank)
		}
		if j%2 == 0 {
			w.Box(x+.06, 1.03, .08, x+.39, 1.23, .18, w.wood, hexc(0xc4a559))
		}
	}
	if w.is("caowei", "slavia", "hungary", "heptarchy", "lakedaimon", "lithuania", "gothia", "norse") {
		w.shed(.31, 1.43, .83, 2.54, .69)
		for j := 0; j < 3; j++ {
			z := float64(j) * .18
			w.SetMat(MatThatch)
			w.Box(.35, 1.57, z, .78, 2.19, z+.17, hexc(0xbc9148), hexc(0xd1b562))
		}
	}
	hitchRail(w.Mesh, .93, 2.05, 1.62, w.wood)
	w.Begin(1)
	w.SetMat(MatPlank)
	for _, x := range []float64{1.15, 1.61, 2.07} {
		w.post(v3(x, 2.05, 0), v3(x, 2.05, .439), .029)
		w.Rod(v3(x-.13, 2.05, .397), v3(x+.13, 2.05, .397), .051, .051, 6, w.wood)
		w.Face(w.cloth.Mix(hexc(0x8b4629), .61), v3(x-.116, 2.02, .437), v3(x+.116, 2.02, .437), v3(x+.15, 2.16, .235), v3(x-.15, 2.16, .235))
	}
	for _, y := range []float64{2.4, 2.64} {
		w.Box(1.27, y, 0, 2.57, y+.038, .199, w.wood, w.wood.Scale(1.2))
	}
	for _, x := range []float64{1.27, 2.54} {
		w.Box(x, 2.4, 0, x+.036, 2.66, .202, w.wood, w.wood)
	}
	w.SetMat(MatFlat)
	w.Box(1.31, 2.438, .08, 2.53, 2.64, .147, w.stone, hexc(0x517c82))
	for _, side := range []float64{.16, 2.84} {
		nurseryFence58(w.Mesh, w.wood, side, 1.14, side, 2.73)
	}
	if !w.is("caowei", "slavia", "hungary", "heptarchy", "lakedaimon", "lithuania", "gothia", "norse") {
		hay(w.Mesh, .56, 2.28)
	}
	flagAt(w.Mesh, .27, .24, 1.04, w.pc)
}
func (w worksite) smithy() {
	w.ground(3)
	if w.key == "arauco" {
		longHouse(w.Mesh, w.st, .24, .33, 1.88, 1.08, .16, .46, false)
		w.Begin(1)
		w.SetMat(MatPlank)
		for i := 0; i < 3; i++ {
			y := 1.46 + .228*float64(i)
			w.post(v3(.48, y, .14), v3(2.34, y+.42, .14), .093)
		}
		for _, x := range []float64{.69, 2.08} {
			w.post(v3(x, 1.33, .09), v3(x, 2.53, .09), .08)
		}
		return
	}
	if w.key == "kipchaks" {
		wagonTent(w.Mesh, .868, .715, 1.26, w.kt.tent, w.wood)
	} else if w.felt() || w.key == "khitan_liao" {
		tent(w.Mesh, .34, .43, 1.27, .92, .82, w.wall)
	} else {
		w.hall(.32, .30, 1.89, 1.12, .52, 2)
	}
	if w.is("shuhan", "caowei", "nusantara", "bengal", "jurchen_jin", "maghreb", "england", "slavia", "irrawaddy", "angkor_realm", "abyssinia", "hunnic", "eastrome", "siam_realm") {
		w.shed(.38, 1.34, 1.05, 2.35, .532)
	}
	ancient := isAncientArt(w.st) || w.st.Key == "roman" || w.is("shuhan", "caowei", "dongwu")
	col := w.stone.Mix(hexc(0x984330), .42)
	if w.is("athens", "reich", "burgundy", "denmark", "comuni", "eastrome", "poland", "bengal") {
		col = hexc(0xa35139)
	}
	w.Begin(1)
	w.SetMat(MatBrick)
	for _, x := range []float64{2.29, .57} {
		if x < 1 && !w.is("hindsultan", "roma", "caliphate", "denmark") {
			break
		}
		if ancient {
			w.Frustum(x, 1.31, 0, .58, .363, .29, 11, col)
			w.Frustum(x, 1.31, .58, .245, .29, .171, 11, col.Scale(.86))
			w.Cylinder(x, 1.31, .83, .026, .142, 10, darkDoor)
		} else {
			h := ternF(w.is("nihon", "gaels", "reich", "denmark", "norse"), 1.48, 1.22)
			w.Box(x-.265, 1.04, 0, x+.265, 1.57, .63, col, col)
			w.Box(x-.156, 1.11, .63, x+.156, 1.41, h, col.Scale(.91), col)
			w.Box(x-.191, 1.07, h-.117, x+.191, 1.45, h, col, col.Scale(1.2))
			w.Box(x-.112, 1.15, h, x+.112, 1.37, h+.012, darkDoor, darkDoor)
		}
		w.Box(x-.246, 1.46, .032, x+.246, 1.77, .27, col, col.Scale(1.23))
		w.Box(x-.156, 1.51, .26, x+.156, 1.64, .49, darkDoor, darkDoor)
		w.Glow(hexc(0xff8822), v3(x-.145, 1.647, .27), v3(x+.14, 1.647, .27), v3(x+.076, 1.647, .411), v3(x-.086, 1.647, .46))
		w.Glow(hexc(0xffca48), v3(x-.09, 1.66, .27), v3(x+.08, 1.66, .27), v3(x, 1.66, .38))
	}
	w.Begin(1)
	w.SetMat(MatPlank)
	for j := 0; j < ternI(w.key == "denmark", 2, 1); j++ {
		x := 1.44 - .25*float64(j)
		w.Rod(v3(x, 2.08, .255), v3(2.11, 1.52, .34), .137, .031, 8, hexc(0x89472a))
		for _, z := range []float64{.155, .356} {
			w.post(v3(x-.13, 2.2, z), v3(2.06, 1.53, .34), .027)
		}
	}
	w.Box(.53, 1.89, 0, 1.16, 2.22, .259, w.wood, w.wood.Scale(1.21))
	w.SetMat(MatMetal)
	iron := hexc(0x45413d)
	w.Box(.68, 1.96, .26, .92, 2.16, .44, iron, iron)
	w.Box(.56, 1.94, .44, 1, 2.18, .508, iron, iron.Scale(1.45))
	w.Rod(v3(.99, 2.06, .47), v3(1.17, 2.06, .49), .067, .008, 5, iron)
	w.SetMat(MatPlank)
	w.Frustum(2.31, 2.30, 0, .284, .156, .196, 9, w.wood)
	w.Cylinder(2.31, 2.30, .285, .012, .17, 9, hexc(0x507781))
}
func (w worksite) assemblyYard() {
	w.ground(4)
	if w.felt() {
		for _, x := range []float64{.75, 3.13} {
			if w.key == "kipchaks" {
				wagonTent(w.Mesh, x, .81, 1.21, w.kt.tent, w.wood)
			} else if w.key == "hunnic" {
				tent(w.Mesh, x-.541, .375, 1.134, 1.089, .91, w.kt.tent)
			} else {
				yurt(w.Mesh, w.st, x, .84, .548, .51)
			}
		}
	} else if w.key == "siam_realm" {
		w.shed(.34, .31, 1.57, 1.47, .772)
		w.shed(2.33, .31, 3.53, 1.47, .696)
	} else {
		w.shed(.36, .33, 2.16, 1.94, .87)
		for _, y := range []float64{.33, 1.94} {
			w.post(v3(1.26, y, 0), v3(1.26, y, .87), .049)
		}
	}
	w.Begin(1)
	w.SetMat(MatPlank)
	for i := 0; i < 5; i++ {
		x := .56 + .15*float64(i)
		w.post(v3(x, 1.96, .08), v3(x, 3.57, .08), .069)
	}
	for _, y := range []float64{1.95, 3.24} {
		w.post(v3(1.79, y, .344), v3(3.48, y, .344), .054)
		for _, x := range []float64{1.92, 3.36} {
			w.post(v3(x, y, .344), v3(2.68, y, 1.596), .061)
		}
		w.Box(1.78, y-.064, .29, 3.49, y+.064, .48, w.wood, w.wood.Scale(1.21))
		if y > 3 {
			for _, x := range []float64{2.035, 3.22} {
				wheel(w.Mesh, v3(x, y+.085, .345), .34, w.wood)
			}
		}
	}
	w.post(v3(2.68, 1.76, 1.596), v3(2.68, 3.43, 1.596), .077)
	w.post(v3(2.12, 2.61, .53), v3(3.2, 2.61, 2.51), .084)
	for _, z := range []float64{1.39, 1.54, 1.68} {
		x := 2.12 + (z-.53)*1.08/1.98
		w.Rod(v3(x, 2.47, z), v3(x, 2.75, z), .101, .101, 8, hexc(0xc59c62))
	}
	w.post(v3(3.21, 2.61, 2.5), v3(3.34, 2.56, 1.87), .014)
	flagAt(w.Mesh, .26, 2.33, 1.17, w.pc)
}
