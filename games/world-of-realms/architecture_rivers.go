package main

// The first wharf consists of a single pier on the right. Local ramps,
// loading floors and short piers occupy the shallow water in front of the
// storehouse. The second full pier takes this place from the next age on.
func (w worksite) landing() {
	const front = 1.15
	// The two barrels are beyond the short back deck in this age.
	w.Begin(0)
	w.parts0NoShadow()
	w.SetMat(MatBark)
	for _, y := range []float64{.182, .596} {
		w.post(v3(2.71, y, -.269), v3(2.71, y, .141), .043)
	}
	w.SetMat(MatPlank)
	w.Box(2.398, .119, .092, 2.789, .647, .14, w.wood, w.wood.Scale(1.26))
	deck := func(x, width, length float64) {
		w.Begin(0)
		w.parts0NoShadow()
		w.SetMat(MatBark)
		for _, xx := range []float64{x + .043, x + width - .043} {
			for _, yy := range []float64{front + .056, front + length - .057} {
				w.post(v3(xx, yy, -.27), v3(xx, yy, .251), .041)
			}
		}
		w.SetMat(MatPlank)
		w.Box(x, front, .071, x+width, front+length, .14, w.wood, w.wood.Scale(1.28))
	}
	// A steeply sloping cradle with rails. It reaches the water without
	// occupying the deep approach on the crane side.
	slip := func(x, width, length float64, rails int) {
		w.Begin(1)
		w.SetMat(MatPlank)
		for i := 0; i < rails; i++ {
			u := x + width*float64(i)/float64(rails-1)
			w.post(v3(u, front-.073, .161), v3(u, front+length, -.091), .046)
		}
		for j := 0; j < 5; j++ {
			t := float64(j) / 6
			z := .156 - .252*t
			y := front - .073 + t*(length+.073)
			w.post(v3(x-.056, y, z), v3(x+width+.056, y, z), .031)
		}
	}
	switch w.key {
	case "eastrome", "sicily", "carthage", "palmyra", "roma":
		deck(.193, 1.163, .588)
		w.Begin(1)
		w.SetMat(MatCut)
		for _, x := range []float64{.307, 1.242} {
			w.Box(x-.083, 1.472, -.23, x+.083, 1.645, .624, w.stone, w.wall)
			w.Box(x-.107, 1.439, .586, x+.107, 1.67, .688, w.wall, w.wall)
		}
		if w.is("eastrome", "sicily") {
			w.SetMat(MatBrick)
			w.Box(.207, 1.467, .676, 1.342, 1.65, .747, w.wall, w.wall)
			w.cover(.245, 1.076, 1.291, 1.613, .749)
		} else {
			w.SetMat(MatPlank)
			w.post(v3(.167, 1.551, .707), v3(1.387, 1.551, .707), .053)
			if w.key == "roma" {
				slip(1.534, .394, .756, 3)
			}
			if w.key == "palmyra" {
				grainJar(w.Mesh, .714, 1.36, .14, .381, w.wall)
			}
		}
	case "castile", "lakedaimon", "phoenicia", "yamato_court":
		slip(.244, .831, 1.191, 3)
		if w.key == "phoenicia" {
			deck(1.217, .464, 1.122)
			grainJar(w.Mesh, 1.432, 1.757, .14, .32, hexc(0xb86845))
		}
		if w.key == "yamato_court" {
			deck(1.234, .487, .535)
		}
	case "ulus", "hunnic", "kipchaks":
		if w.key == "hunnic" {
			slip(.342, .487, .821, 2)
			return
		}
		deck(.332, .865, .713)
		w.Begin(1)
		w.SetMat(MatBark)
		for _, y := range []float64{1.221, 1.763} {
			w.post(v3(.411, y, .121), v3(.791, y, .751), .03)
			w.post(v3(1.141, y, .121), v3(.791, y, .751), .03)
		}
		w.post(v3(.791, 1.117, .751), v3(.791, 1.889, .751), .036)
		if w.key == "kipchaks" {
			w.SetMat(MatCloth)
			w.GableY(.396, 1.217, 1.138, 1.803, .288, .461, .035, w.cloth, w.wood)
		}
	case "tawantin", "babylon", "yinshang", "knossos":
		w.Begin(0)
		w.SetMat(MatStone)
		if w.is("babylon", "yinshang") {
			w.SetMat(MatBrick)
		}
		for i := 0; i < 3; i++ {
			y := front + float64(i)*.239
			w.Box(.194, y, -.211, 1.317, y+.238, .14-float64(i)*.069, w.stone, w.stone.Scale(1.13))
		}
		if w.key == "yinshang" {
			for _, x := range []float64{.255, 1.252} {
				w.post(v3(x, 1.31, .136), v3(x, 1.31, .587), .041)
			}
		}
	case "hindsultan", "rajput", "timurid", "paurava":
		deck(.241, 1.05, .782)
		if w.key == "timurid" {
			grainJar(w.Mesh, .872, 1.539, .14, .434, hexc(0xbc814f))
			grainJar(w.Mesh, .559, 1.692, .14, .352, hexc(0x9e7249))
		} else {
			w.shed(.337, 1.262, 1.176, 1.784, .669)
		}
	case "thracia", "gojoseon", "slavia":
		deck(.237, .381, 1.157)
		for i := 0; i < 4; i++ {
			x := .679 + float64(i)*.102
			w.post(v3(x, 1.154, .081), v3(x, 1.741, .029), .05)
		}
	case "hellas":
		slip(.257, .841, .932, 4)
		deck(1.274, .426, .581)
	case "aulac", "sumer", "kemet":
		w.Begin(1)
		w.SetMat(MatThatch)
		for j := 0; j < 7; j++ {
			x := .265 + float64(j)*.113
			w.Rod(v3(x, 1.146, .082), v3(x, 2.153, .038), .067, .058, 7, hexc(0xae9059))
		}
		w.SetMat(MatBark)
		for _, y := range []float64{1.281, 1.919} {
			w.post(v3(.174, y, .113), v3(1.022, y, .113), .029)
		}
		if w.key == "kemet" {
			w.post(v3(.603, 1.567, 0), v3(.603, 1.567, .836), .027)
			w.SetMat(MatCloth)
			w.Face(hexc(0xd6c195), v3(.296, 1.567, .393), v3(.817, 1.567, .393), v3(.927, 1.567, .782), v3(.217, 1.567, .782))
		}
	}
}

func (w worksite) earlyWatch() {
	w.Begin(1)
	w.SetMat(MatPlank)
	if w.key == "lithuania" {
		for j := 0; j < 8; j++ {
			z := .086 + float64(j)*.143
			for _, v := range []float64{.184, .816} {
				w.Rod(v3(.12, v, z), v3(.88, v, z), .071, .071, 7, w.wood)
				w.Rod(v3(v, .121, z+.071), v3(v, .879, z+.071), .071, .071, 7, w.wood)
			}
		}
		w.Box(.113, .113, 1.241, .887, .887, 1.311, w.wood, w.wood)
		return
	}
	for _, x := range []float64{.14, .86} {
		for _, y := range []float64{.14, .86} {
			w.post(v3(x, y, .055), v3(x, y, 1.499), .033)
		}
		for _, z := range []float64{.09, .751} {
			w.post(v3(x, .131, z), v3(x, .869, z+.628), .032)
			w.post(v3(.131, x, z+.628), v3(.869, x, z), .032)
		}
	}
	w.Box(.083, .083, 1.389, .917, .917, 1.462, w.wood, w.wood.Scale(1.24))
	for i := 0; i < 8; i++ {
		x := .107 + float64(i)*.099
		w.Box(x, .864, 1.452, x+.089, .907, 1.633, w.wood, w.wood)
	}
}
