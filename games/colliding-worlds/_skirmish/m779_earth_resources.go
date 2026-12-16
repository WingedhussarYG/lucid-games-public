package main

import "math"

// Terrestrial maps have no planet palette. Keep their gold, stone, berry and relic
// identities and use the same rock, foliage and animal builders as the other maps.
func earthResource(kind NatKind, v int) *Mesh {
	m := landscapeMesh()
	seed := 17 + v*163 + int(kind)*7919
	switch kind {
	case NGold, NStone:
		base := hexc(0x827c75)
		ore := hexc(0xd0cbc2)
		if kind == NGold {
			base = hexc(0x89735b)
			ore = hexc(0xebb73d)
		}
		m.SetMat(MatRock)
		for j := 0; j < 7; j++ {
			d := radialXY(float64(j)*2.4 + float64(v))
			r := .07 + .18*float64(j%3)/2
			h := .20 + .10*xteH(seed, j)
			q := d.Mul(r)
			xteRock(m, q, .143+.026*xteH(seed, 11+j), h, seed+7*j, base.Scale(.83+.26*xteH(seed, 74+j)))
			side := v3(-d.Y, d.X, 0)
			// Incised seams run over the crown and down the exposed face.
			m.SetMat(MatCut)
			if kind == NGold {
				m.SetMat(MatMetal)
			}
			for bar := 0; bar < 3; bar++ {
				p := q.Add(side.Mul(.048 * xteS(seed, j+33*bar))).Add(d.Mul(.045 * float64(bar))).Add(v3(0, 0, h*(.90-.14*float64(bar))))
				xteRock(m, p, .042+.027*xteH(seed, 91+j+bar), .067, seed+bar*17+j, ore.Scale(.88+.18*xteH(seed, bar+3*j)))
			}
			if kind == NGold {
				m.GlowDot(hexc(0xffefac), q.Add(v3(0, 0, h+.049)), .012)
			}
			m.SetMat(MatRock)
		}
	case NBerry:
		xteFruitBush(m, &Planet{PlantA: hexc(0x3c762f), PlantB: hexc(0x705335), Fruit: hexc(0xc52540)}, seed, false)
		m.SetMat(MatLeaf)
		for j := 0; j < 24; j++ {
			d := radialXY(float64(j)*2.4 + float64(v))
			p := d.Mul(.191).Add(v3(0, 0, .152+.12*xteH(seed, j)))
			foldedLeaf(m, p, p.Add(d.Mul(.12)).Add(v3(0, 0, .035)), v3(-d.Y, d.X, 0).Mul(.036), .026, hexc(0x568936))
		}
	case NSheep, NDeer, NBoar:
		return earthGrazer(kind, v)
	case NRelic:
		earthReliquary(m)
	case NCarcass:
		xteCarcass(m, nil, seed)
	case NMonument:
		earthMonument(m)
	default:
		return nil
	}
	return m
}

func earthReliquary(m *Mesh) {
	wood, brass := hexc(0x86512a), hexc(0xdba943)
	m.SetMat(MatPlank)
	for i := 0; i < 4; i++ {
		z := .032 * float64(i)
		m.Box(-.131, -.09, z, .131, .09, z+.031, wood.Scale(.89+.08*float64(i)), wood)
	}
	m.LatheAxis(v3(-.13, 0, .127), v3(1, 0, 0), .26, [][2]float64{{0, .089}, {1, .089}}, 16, wood, true)
	m.SetMat(MatMetal)
	for _, x := range []float64{-.122, -.079, .079, .122} {
		m.Box(x-.009, -.094, .003, x+.009, .094, .129, brass.Scale(.93), brass)
		m.LatheAxis(v3(x-.009, 0, .127), v3(1, 0, 0), .018, [][2]float64{{0, .094}, {1, .094}}, 16, brass, false)
		for _, z := range []float64{.032, .101} {
			m.Sphere(x, .095, z, .006, 5, brass.Scale(1.27))
		}
	}
	for _, z := range []float64{.009, .119} {
		m.Box(-.138, -.095, z, .138, .095, z+.013, brass, brass.Scale(1.11))
	}
	m.BevelBox(WorldFrame().At(0, .098, .11), .032, .01, .038, .005, brass, brass.Scale(1.15))
	m.SetMat(MatCrystal)
	xtePrism(m, v3(0, .103, .11), v3(0, 1, 0), .021, .023, .56, 7, hexc(0xcd2945), false)
	m.GlowDot(hexc(0xfff1b4), v3(0, 0, .251), .028)
}

func earthMonument(m *Mesh) {
	stone, marble, gold := hexc(0xd0c9ad), hexc(0xe8e2d3), hexc(0xe0b840)
	m.SetMat(MatCut)
	for i := 0; i < 3; i++ {
		w, z := 1.4-.3*float64(i), .15*float64(i)
		m.BevelBox(WorldFrame().At(0, 0, z+.075), w, w, .075, .018, stone.Scale(.92), stone)
		for j := 0; j < 4; j++ {
			f := WorldFrame().Yaw(float64(j) * math.Pi / 2)
			for k := -3; k <= 3; k++ {
				m.BevelBox(f.At(w-.092, float64(k)*w*.263, z+.153), .089, w*.128, .008, .004, stone, marble)
			}
		}
	}
	m.SetMat(MatMarble)
	m.BevelBox(WorldFrame().At(0, 0, .60), .35, .35, .15, .025, marble, marble)
	m.Frustum(0, 0, .75, 1.6, .22, .12, 4, marble)
	m.SetMat(MatMetal)
	m.Pyramid(-.12, -.12, .12, .12, 2.35, .25, gold)
	for j := 0; j < 4; j++ {
		f := WorldFrame().Yaw(float64(j) * math.Pi / 2)
		p := f.P(1.2, 1.2, 0)
		m.SetMat(MatCut)
		m.BevelBox(f.At(1.2, 1.2, .367), .112, .112, .221, .015, stone, stone)
		m.SetMat(MatMetal)
		m.Cylinder(p.X, p.Y, .57, .046, .133, 8, gold)
		xtePrism(m, v3(p.X, p.Y, .61), v3(0, 0, 1), .174, .06, .55, 6, hexc(0xffb040), true)
		for k := 0; k < 5; k++ {
			z := .86 + float64(k)*.294
			x := .22 - .10*(z-.75)/1.6
			m.BevelBox(f.At(x, 0, z), .013, .033, .041, .006, gold.Scale(.92), gold)
		}
	}
}
