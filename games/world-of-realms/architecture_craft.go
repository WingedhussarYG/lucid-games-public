package main

import "math"

// Open sheds follow local construction practices. A pier replaces a timber
// upright where the roof has masonry bearings. The small end braces still
// sit against the same lintel, and no load-bearing part extends into the lane.
func (w worksite) bearing(x, y, h float64) {
	switch w.key {
	case "athens", "palmyra", "eastrome", "lakedaimon":
		kind := ternI(w.is("athens", "palmyra"), colIonic, colDoric)
		acol(w.Mesh, x, y, 0, h, ternF(w.key == "lakedaimon", .054, .039), kind, w.wall, w.stone)
		if w.key == "eastrome" {
			w.SetMat(MatBrick)
			w.Prism(x, y, h-.163, .03, .063, 8, w.cloth)
		}
	case "ashur", "hindsultan", "abyssinia":
		w.SetMat(MatCut)
		r := ternF(w.key == "ashur", .081, .057)
		w.Box(x-r, y-r, 0, x+r, y+r, h, w.wall, w.stone)
		w.Box(x-r-.021, y-r-.021, h-.12, x+r+.021, y+r+.021, h-.069, w.stone, w.stone)
		if w.key == "abyssinia" {
			for i := 1; i < 4; i++ {
				z := h * float64(i) / 5
				w.Box(x-.07, y-.07, z, x+.07, y+.07, z+.032, w.wood, w.wood)
			}
		}
	case "achaemenid", "rajput", "tamil":
		w.SetMat(MatStone)
		w.Prism(x, y, 0, .12, .083, 8, w.stone)
		w.Frustum(x, y, .12, h-.193, .054, .047, 8, w.stone)
		if w.key == "achaemenid" {
			w.Box(x-.089, y-.041, h-.087, x+.089, y+.041, h, w.wall, w.wall)
			for _, d := range []float64{-.067, .067} {
				w.Rod(v3(x+d, y-.075, h-.041), v3(x+d, y+.075, h-.041), .032, .032, 7, w.stone)
			}
		} else if w.key == "rajput" {
			w.Frustum(x, y, h-.076, .082, .046, .106, 8, w.stone)
		} else {
			w.Box(x-.10, y-.08, h-.079, x+.10, y+.08, h, w.wall, w.stone)
		}
	case "babylon", "timurid", "sumer", "manden", "carthage":
		w.SetMat(MatMud)
		if w.key == "sumer" {
			for _, d := range []float64{-.027, 0, .027} {
				w.post(v3(x+d, y, 0), v3(x+d, y, h), .022)
			}
			for _, z := range []float64{h * .25, h * .78} {
				w.Cylinder(x, y, z, .042, .057, 7, w.wood.Scale(1.5))
			}
		} else {
			w.SetMat(MatBrick)
			for i := 0; i < 4; i++ {
				z := float64(i) * h / 4
				r := .063
				if w.key == "manden" {
					r = .117 - .014*float64(i)
				}
				w.Box(x-r, y-r, z, x+r, y+r, z+h*.25, ternRGB(i%2 == 0, w.wall, w.stone), w.wall)
			}
			if w.key == "babylon" {
				w.Box(x-.064, y-.072, .02, x+.064, y+.119, h-.08, w.wall, w.wall)
			}
			if w.key == "timurid" {
				w.SetMat(MatTile)
				w.Prism(x, y, h-.125, .079, .099, 8, w.cloth)
			}
			if w.key == "carthage" {
				w.Prism(x, y, 0, .157, .113, 6, w.stone)
			}
		}
	case "knossos":
		w.SetMat(MatPlank)
		w.Frustum(x, y, 0, h-.068, .036, .073, 9, hexc(0xa33c26))
		w.Cylinder(x, y, h-.07, .073, .087, 9, w.wood.Scale(.57))
	case "shuhan", "yinshang", "daiviet", "eranshahr":
		w.SetMat(ternMat(w.key == "yinshang", MatMud, MatStone))
		if w.key == "yinshang" {
			w.Box(x-.086, y-.086, 0, x+.086, y+.086, .108, w.stone, w.wall)
		} else {
			w.Cylinder(x, y, 0, .123, .079, 8, w.stone)
		}
		w.SetMat(MatPlank)
		w.post(v3(x, y, .089), v3(x, y, h), .041)
		if w.key == "shuhan" {
			w.Box(x-.072, y-.09, h-.121, x+.072, y+.09, h-.079, w.wood, w.wall)
		}
	case "ulus", "hunnic", "kipchaks":
		if w.key == "hunnic" {
			w.post(v3(x, y, 0), v3(x, y, h), .047)
		} else {
			for _, dx := range []float64{-.043, .043} {
				w.post(v3(x+dx, y, 0), v3(x, y, h), .028)
			}
		}
		if w.key == "kipchaks" {
			w.Cylinder(x, y, h-.131, .074, .053, 8, w.cloth)
		}
	default:
		w.post(v3(x, y, 0), v3(x, y, h), .037)
	}
	w.SetMat(MatPlank)
}
func (w worksite) lintels(x0, y0, x1, y1, h float64) {
	w.Begin(1)
	switch w.key {
	case "ashur", "hindsultan":
		for _, x := range []float64{x0 + .033, x1 - .033} {
			w.SetMat(MatCut)
			w.Box(x-.087, y1-.096, 0, x+.087, y1+.115, h+.058, w.wall, w.stone)
		}
	case "babylon":
		w.SetMat(MatMud)
		niches(w.Mesh, wface{'y', y1}, x0+.012, x1-.012, .019, h-.019, .286, w.wall)
	case "athens", "palmyra", "eastrome":
		colRow(w.Mesh, v3(x0+.055, y1+.126, 0), v3(x1-.055, y1+.126, 0), max(3, int((x1-x0)/.277)), h-.083, .036, colIonic, w.wall, w.stone)
		w.Box(x0-.023, y1-.026, h-.082, x1+.023, y1+.186, h-.031, w.wall, w.stone)
	case "makedon":
		w.SetMat(MatPlaster)
		w.Box(x1-.218, y0+.069, 0, x1+.138, y1-.043, h*.73, w.wall, w.stone)
		w.GableY(x1-.23, y0+.053, x1+.142, y1-.019, h*.73, .119, .029, w.st.Roof, w.wall)
	case "lakedaimon":
		w.SetMat(MatStone)
		for _, x := range []float64{x0 + .092, x1 - .093} {
			w.Box(x-.066, y1, .012, x+.066, y1+.132, h, w.stone, w.wall)
		}
	case "sumer":
		w.SetMat(MatMud)
		w.Box(x0, y1, 0, x0+.237, y1+.158, h*.64, w.wall, w.wall)
	case "shuhan":
		w.SetMat(MatPlank)
		for _, x := range []float64{x0 + .061, x1 - .061} {
			w.post(v3(x, y1+.115, 0), v3(x, y1+.115, h+.036), .035)
		}
		w.Box(x0-.018, y1+.08, h-.027, x1+.018, y1+.156, h+.028, w.wood, w.wood)
	case "yinshang":
		w.SetMat(MatMud)
		for _, x := range []float64{x0 + .056, x1 - .056} {
			w.Box(x-.079, y1-.086, .015, x+.079, y1+.078, .135, w.stone, w.wall)
		}
	case "carthage":
		w.SetMat(MatCut)
		for _, z := range []float64{.126, h - .068} {
			band(w.Mesh, w.wall.Scale(.73), x0, y0, x1, y1, z, z+.034, .018)
		}
	case "irrawaddy":
		w.SetMat(MatPlank)
		for _, x := range []float64{x0 + .071, x1 - .071} {
			w.post(v3(x, y1+.145, 0), v3(x, y1+.145, h+.167), .033)
		}
		w.Box(x0, y1-.022, .112, x1, y1+.163, .161, w.wood, w.wood)
	}
}

// The field-side loading floor and mill housing differ between post mills and
// masonry tower mills. The sails, their reach and their orientation stay fixed.
func millHousing(m *Mesh, t *sKit, st *ArtStyle) {
	m.Begin(1)
	m.SetMat(t.wmat)
	switch st.Civ {
	case "england", "reich", "slavia", "lithuania", "hungary":
		m.SetMat(MatPlank)
		m.Box(.89, .89, 0, 1.11, 1.11, .58, t.wood, t.wood)
		for _, x := range []float64{.56, 1.44} {
			for _, y := range []float64{.59, 1.41} {
				m.Rod(v3(x, y, .025), v3(1, 1, .431), .056, .051, 5, t.wood)
			}
		}
		m.Box(.615, .633, .42, 1.385, 1.367, 1.1, t.wall, t.wood)
		m.WinY(1.371, 1, .424, .859, .196, darkDoor, false)
		if st.Civ == "lithuania" || st.Civ == "slavia" {
			for j := 0; j < 5; j++ {
				z := .46 + float64(j)*.126
				m.Rod(v3(.579, 1.373, z), v3(1.426, 1.373, z), .054, .054, 7, t.wood)
			}
			if st.Civ == "slavia" {
				loadingLadder(m, 1, 1.451, .428, .388, t.wood)
			}
		} else if st.Civ == "reich" {
			halfTimber(m, st, .615, .633, 1.385, 1.367, .42, 1.1)
		} else if st.Civ == "england" {
			m.Box(.546, 1.34, .358, 1.462, 1.584, .433, t.wood, t.wood)
			loadingLadder(m, .741, 1.565, .424, .327, t.wood)
		}
	default:
		m.Frustum(1, 1, 0, 1.1, .55, .42, 12, t.wall)
		m.WinX(1.55, 1, 0, .45, .18, darkDoor, true)
		switch st.Civ {
		case "gaels", "sicily":
			m.Frustum(1, 1, 0, .32, .648, .571, 12, t.base)
			if st.Civ == "sicily" {
				m.Cylinder(1, 1, .961, .057, .487, 12, t.trim)
			}
		case "comuni", "burgundy", "eastrome", "bulgaria":
			for j := 0; j < 3; j++ {
				z := .163 + .314*float64(j)
				m.Cylinder(1, 1, z, .05, .575-z*.118, 12, t.trim)
			}
			if st.Civ == "burgundy" || st.Civ == "eastrome" {
				m.Cylinder(1, 1, .965, .113, .494, 12, t.wall)
			}
			if st.Civ == "bulgaria" {
				m.Cylinder(1, 1, .749, .166, .554, 12, t.base)
			}
		case "portugal", "bohemia":
			m.SetMat(MatTile)
			m.Frustum(1, 1, .178, .193, .549, .526, 12, t.awn)
		case "castile":
			m.SetMat(MatCut)
			for i := 0; i < 7; i++ {
				a := float64(i) * math.Pi / 3.5
				p := v3(1+.474*math.Cos(a), 1+.474*math.Sin(a), .72)
				m.Rod(p, p.Add(v3(0, 0, .161)), .041, .039, 5, t.wood)
			}
		}
	}
}
