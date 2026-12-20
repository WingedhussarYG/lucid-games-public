package main

// A field is a passable ground model. The table selects a planting system,
// the number of crop rows per bed, the number of plots, and the direction
// of the long side. A bund is never a wall or an additional occupied tile.
type planting struct {
	system      byte
	rows, plots int
	across      bool
}

const (
	stripCrop byte = iota
	ridgeCrop
	paddyCrop
	canalCrop
	terraceCrop
	moundCrop
)

var cropPlans = map[string]planting{
	"england": {stripCrop, 7, 2, false}, "francia": {stripCrop, 6, 2, true}, "reich": {stripCrop, 8, 2, false},
	"gothia": {stripCrop, 6, 1, false}, "heptarchy": {stripCrop, 5, 2, true}, "slavia": {stripCrop, 8, 1, false},
	"poland": {stripCrop, 9, 2, true}, "hungary": {stripCrop, 6, 3, false}, "bulgaria": {stripCrop, 7, 1, true},
	"bohemia": {stripCrop, 8, 2, true}, "lithuania": {stripCrop, 5, 2, false}, "lakedaimon": {stripCrop, 7, 1, false},
	"thracia": {stripCrop, 6, 2, false}, "makedon": {stripCrop, 7, 2, true}, "roma": {stripCrop, 5, 3, true},
	"eastrome": {stripCrop, 5, 3, false}, "sicily": {stripCrop, 6, 1, true}, "burgundy": {stripCrop, 8, 1, true},
	"ulus": {ridgeCrop, 4, 1, false}, "hunnic": {ridgeCrop, 5, 1, true}, "kipchaks": {ridgeCrop, 4, 2, true},
	"gaels": {ridgeCrop, 5, 2, false}, "norse": {ridgeCrop, 6, 1, false}, "denmark": {ridgeCrop, 7, 2, true},
	"rusnorse": {ridgeCrop, 5, 2, true}, "gojoseon": {ridgeCrop, 7, 2, false}, "yinshang": {ridgeCrop, 6, 2, true},
	"caowei": {ridgeCrop, 8, 1, true}, "jurchen_jin": {ridgeCrop, 6, 2, false}, "goguryeo": {ridgeCrop, 8, 2, false},
	"manden": {ridgeCrop, 5, 3, false}, "arauco": {ridgeCrop, 4, 3, true}, "hatti": {ridgeCrop, 6, 1, true},
	"haedong": {paddyCrop, 7, 2, true}, "silla": {paddyCrop, 6, 3, false}, "baekje": {paddyCrop, 6, 2, true},
	"nihon": {paddyCrop, 8, 2, false}, "yamato_court": {paddyCrop, 5, 2, false}, "dongwu": {paddyCrop, 7, 3, false},
	"zhongyuan": {paddyCrop, 8, 2, true}, "shuhan": {paddyCrop, 5, 3, true}, "aulac": {paddyCrop, 5, 2, true},
	"angkor_realm": {paddyCrop, 7, 2, false}, "irrawaddy": {paddyCrop, 6, 2, false}, "siam_realm": {paddyCrop, 6, 3, true},
	"nusantara": {paddyCrop, 4, 3, false}, "daiviet": {paddyCrop, 8, 3, true}, "bengal": {paddyCrop, 5, 3, false},
	"tamil": {paddyCrop, 7, 3, true}, "paurava": {paddyCrop, 4, 2, true},
	"ashur": {canalCrop, 5, 2, true}, "babylon": {canalCrop, 7, 2, true}, "sumer": {canalCrop, 6, 3, false},
	"kemet": {canalCrop, 6, 2, false}, "hindsultan": {canalCrop, 8, 2, true}, "timurid": {canalCrop, 6, 2, true},
	"eranshahr": {canalCrop, 7, 3, false}, "achaemenid": {canalCrop, 7, 2, false}, "AncPersians": {canalCrop, 4, 2, true},
	"rajput": {canalCrop, 4, 2, false}, "caliphate": {canalCrop, 5, 3, true}, "maghreb": {canalCrop, 5, 3, false},
	"palmyra": {canalCrop, 4, 3, false}, "osman": {canalCrop, 5, 2, false}, "carthage": {canalCrop, 6, 3, true},
	"castile": {terraceCrop, 6, 2, true}, "portugal": {terraceCrop, 7, 2, true}, "comuni": {terraceCrop, 5, 3, false},
	"hellas": {terraceCrop, 5, 2, true}, "athens": {terraceCrop, 6, 3, true}, "knossos": {terraceCrop, 4, 3, false},
	"phoenicia": {terraceCrop, 4, 2, true}, "georgia": {terraceCrop, 5, 2, false}, "armenia": {terraceCrop, 6, 2, false},
	"abyssinia": {terraceCrop, 5, 3, true}, "tawantin": {terraceCrop, 4, 4, false},
	"mexica": {moundCrop, 6, 4, true}, "zipa": {moundCrop, 5, 4, false}, "maya_cities": {moundCrop, 4, 4, true},
	"tupinamba": {moundCrop, 5, 3, true},
}

func fieldRows(m *Mesh, st *ArtStyle, age int) {
	p, ok := cropPlans[st.Civ]
	if !ok {
		p = planting{stripCrop, 7, 1, false}
	}
	m.Begin(0)
	m.parts0NoShadow()
	soil := hexc(0x7a5a38)
	water := hexc(0x587c79)
	leaf := hexc(0x9ab03a)
	if age >= 2 {
		leaf = hexc(0xc8b04a)
	}
	if p.system == paddyCrop {
		leaf = leaf.Mix(hexc(0x90bb50), .46)
	}
	if p.system == moundCrop {
		leaf = leaf.Mix(hexc(0x5e933d), .83)
	}
	box := func(x, y, z, u, v, h float64, c RGB) {
		if p.across {
			x, y, u, v = y, x, v, u
		}
		m.Box(x, y, z, u, v, h, c, c.Scale(1.123))
	}
	m.SetMat(MatMud)
	m.Face(soil, v3(.1, .1, .01), v3(2.9, .1, .01), v3(2.9, 2.9, .01), v3(.1, 2.9, .01))
	x0, x1 := .22, 2.78
	switch p.system {
	case paddyCrop:
		m.SetMat(MatFlat)
		box(.18, .18, .012, 2.82, 2.82, .018, water)
		m.SetMat(MatMud)
		for _, u := range []float64{.161, 2.768} {
			box(u, .162, .015, u+.071, 2.837, .063, soil)
		}
	case canalCrop:
		m.SetMat(MatFlat)
		box(.16, .175, .013, .341, 2.817, .021, water)
		x0 = .403
	case terraceCrop:
		x0 = .309
	}
	step := (x1 - x0) / float64(p.rows)
	depth := 2.622 / float64(p.plots)
	for j := 0; j < p.plots; j++ {
		y := .189 + depth*float64(j)
		z := .01
		m.SetMat(MatMud)
		switch p.system {
		case paddyCrop:
			z = .018
			box(.199, y, .019, 2.813, y+.064, .061, soil)
			if j == p.plots-1 {
				box(.182, 2.772, .019, 2.809, 2.84, .06, soil)
			}
		case canalCrop:
			m.SetMat(MatFlat)
			box(.32, y, .012, 2.792, y+.096, .021, water)
		case terraceCrop:
			z += float64(p.plots-j) * .037
			box(.249, y, .016, 2.802, y+depth-.015, z, soil)
			m.SetMat(MatStone)
			box(.231, y+depth-.073, .022, 2.811, y+depth-.011, z+.017, st.Stone)
		case stripCrop:
			box(.187, y+.042, .013, 2.801, y+.088, .026, soil.Scale(.78))
		}
		for i := 0; i < p.rows; i++ {
			x := x0 + step*float64(i)
			m.SetMat(MatMud)
			h, width := .063, .58
			switch p.system {
			case ridgeCrop:
				box(x+.024, y+.094, .011, x+step-.024, y+depth-.039, .056, soil.Scale(1.24))
				h, width = .094, .47
			case moundCrop:
				h, width = .138, .68
				if (i+j)%2 == 0 {
					h = .094
				}
			case paddyCrop:
				width = .39
			}
			bed := leaf
			if (i+j)%3 == 0 {
				bed = leaf.Scale(.91)
			}
			x += (1 - width) * step * .5
			box(x, y+.133, z, x+width*step, y+depth-.089, z+h, bed)
		}
	}
}
