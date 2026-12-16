package main

import "math"

// These maps use the fibre slot for seven visibly different objects. Attach new
// surfaces to the existing model, never to the tile/occupancy or resource data.
func refineHarvestSite(m *Mesh, p *Planet, v int) {
	seed := v*7919 + p.Plant*131 + 17
	a, b := p.PlantA, p.PlantB
	h := 1 + .4*(.5+.5*math.Sin(float64(v*13+7)))
	switch p.Key {
	case "e_ice", "p_foburor", "p_tosime":
		crystalFlanks(m, seed, a, b, true, false)
	case "p_ludipar", "p_simupa":
		crystalFlanks(m, seed, a, b, false, true)
	case "e_senike", "p_pebivo":
		crystalFlanks(m, seed, a, b, false, false)
		// The light follows the leaning central shaft, with offsets for each face.
		m.SetMat(MatCrystal)
		spine := FrameAlong(v3(0, 0, .05), v3(.04, .02, 1.05), v3(.31, .17, .93))
		for i := 0; i < 6; i++ {
			angle := math.Pi*float64(i)/3 + .3
			flank := spine.Y.Mul(math.Cos(angle)).Add(spine.Z.Mul(math.Sin(angle)))
			q := spine.O.Add(flank.Mul(.085)).Add(spine.X.Mul(.22 * h))
			xtePrism(m, q, spine.X.Add(flank.Mul(.08)), h*(.40+.24*xteH(seed, 91+i)), .032, .18, 5, a.Scale(.76+.16*float64(i%3)), i%2 == 0)
		}
	case "p_zezofal":
		engravedPylon(m, a, b, 1.5*h, seed)
	case "p_vireluk", "p_pagumaz":
		// The salvage models are built in a 1:1 frame, then displayed at 130%.
		fittings := landscapeMesh()
		if p.Key == "p_vireluk" {
			reservoirWorks(fittings, a, b, v)
		} else {
			derrickWorks(fittings, a, b, v)
		}
		xteScale(fittings, 1.3)
		m.Parts = append(m.Parts, fittings.Parts...)
	case "c_canyon":
		planterTrim(m, a, b, seed)
	default:
		return
	}
	m.MapDetail = true
}

// Pick the actual long prism faces before appending any new geometry. Frost and
// glowing seams stay attached even when a variant changes the axis of a shard.
func crystalFlanks(m *Mesh, seed int, a, b RGB, frost, vein bool) {
	var sides []Face
	for _, part := range m.Parts {
		for _, f := range part.F {
			if f.M == MatCrystal && len(f.P) == 4 && f.P[3].Z-f.P[0].Z > .068 {
				sides = append(sides, f)
			}
		}
	}
	bright := a.Mix(hexc(0xfffbef), .42)
	shade := a.Mix(b, .44)
	if frost {
		shade = a.Mix(hexc(0x4782ac), .56)
		bright = hexc(0xf6fcff)
	}
	if vein {
		bright = hexc(0xff9139)
		shade = hexc(0x934634)
	}
	m.Begin(1)
	m.SetMat(MatCrystal)
	for i, f := range sides {
		normal := faceNormal(f.P).Norm()
		at := func(u, z float64) V3 {
			return lerp3(lerp3(f.P[0], f.P[1], u), lerp3(f.P[3], f.P[2], u), z).Add(normal.Mul(.0016))
		}
		h := .27 + .36*xteH(seed, i+31)
		m.Face(shade, at(0, h), at(.7, h+.10), at(1, h+.08), at(.63, h+.18))
		m.Face(bright, at(.76, h+.073), at(1, h+.08), at(.95, .96))
		if i%3 == 0 {
			if vein {
				m.Glow(bright, at(.05, .12), at(.31, h), at(.45, h+.08), at(.22, .15))
			} else {
				m.Face(bright, at(.08, h), at(.29, .95), at(.17, .96))
			}
		}
	}
	for j := 0; j < 12; j++ {
		dir := radialXY(float64(j)*math.Pi/6 + .13*xteS(seed, 27+j))
		p := dir.Mul(.178 + .026*xteS(seed, 21+j))
		m.SetMat(MatRock)
		col := b.Scale(.82 + .22*xteH(seed, j))
		if frost {
			col = col.Mix(hexc(0xf6fbff), .72)
		}
		xteRock(m, p, .064+.027*xteH(seed, 12+j), .051+.039*xteH(seed, j+46), seed+j*13, col)
		m.SetMat(MatCrystal)
		q := p.Add(v3(0, 0, .025))
		axis := dir.Mul(.30 + .41*xteH(seed, j)).Add(v3(0, 0, 1))
		xtePrism(m, q, axis, .10+.125*xteH(seed, 71+j), .022+.017*xteH(seed, 31+j), .34, 5, bright.Mix(shade, .18+.47*xteH(seed, 79+j)), vein && j%3 == 0)
	}
}

func engravedPylon(m *Mesh, a, b RGB, h float64, seed int) {
	trim := b.Mix(hexc(0xb3a78d), .46)
	m.SetMat(MatMetal)
	for j := 0; j < 4; j++ {
		f := WorldFrame().Yaw(float64(j) * math.Pi / 2)
		m.BevelBox(f.At(.185, 0, .108), .038, .133, .038, .009, trim.Scale(.79), trim)
		for _, s := range []float64{-1, 1} {
			at := func(t float64) V3 {
				w := .13 - .06*t
				return f.P(w+.004, s*w*.54, .12+h*t)
			}
			m.Rod(at(.016), at(.986), .009, .005, 5, trim)
			m.BevelBox(f.At(.16, s*.107, .156), .034, .02, .051, .006, b, trim)
			xtePrism(m, f.P(.16, s*.107, .205), f.Z, .085+.04*xteH(seed, j), .021, .27, 5, a, true)
		}
		for k := 0; k < 6; k++ {
			t := .084 + float64(k)*.142
			x, z := .133-.06*t, .12+h*t
			for _, s := range []float64{-1, 1} {
				a0 := f.P(x, s*.027, z)
				b0 := f.P(x-.001, s*.042, z+.019)
				m.Face(trim, a0, b0, b0.Add(f.Z.Mul(.016)), a0.Add(f.Z.Mul(.009)))
			}
		}
	}
	m.Lathe(0, 0, .12+h-.065, .074, [][2]float64{{0, .081}, {.32, .101}, {.53, .104}, {.78, .083}, {1, .082}}, 8, trim, true)
	m.SetMat(MatCrystal)
	for i := 0; i < 8; i++ {
		q := radialXY(.785398 * float64(i)).Mul(.09)
		m.GlowDot(a, q.Add(v3(0, 0, .088+h)), .011)
	}
}

func reservoirWorks(m *Mesh, a, b RGB, v int) {
	m.SetMat(MatMetal)
	brass := hexc(0xd1a257)
	steel := a.Mix(hexc(0xe6ebed), .36)
	for _, tank := range [][4]float64{{-.08, 0, .2, .58}, {.22, .14, .12, .36}} {
		x, y, r, h := tank[0], tank[1], tank[2], tank[3]
		m.Lathe(x, y, h-.008, .043, [][2]float64{{0, .41 * r}, {.32, .48 * r}, {.49, .48 * r}, {.64, .37 * r}, {1, .36 * r}}, 12, steel, true)
		for i := 0; i < 8; i++ {
			d := radialXY(float64(i) * math.Pi / 4)
			p := v3(x, y, 0).Add(d.Mul(r * 1.022))
			m.Rod(p.Add(v3(0, 0, .044)), p.Add(v3(0, 0, h*.861)), .008, .008, 5, steel)
			m.Cylinder(x+.38*r*d.X, y+.38*r*d.Y, h+.029, .015, .008, 5, b)
		}
	}
	for _, x := range []float64{-.123, -.037} {
		m.Rod(v3(x, .212, .021), v3(x, .212, .556), .009, .009, 6, brass)
	}
	for i := 0; i < 8; i++ {
		z := .06 + .066*float64(i)
		m.Rod(v3(-.123, .212, z), v3(-.037, .212, z), .007, .007, 5, steel)
	}
	xteTube(m, []V3{v3(.22, .14, .38), v3(.22, .14, .462), v3(.24, -.148, .462), v3(.24, -.161, .09), v3(.15, -.18, .09)}, 3, .017, .017, 7, 0, brass)
	for i := 0; i < 3; i++ {
		c := hexc(0x90daff)
		if i == v%3 {
			c = hexc(0xffaa44)
		}
		m.GlowDot(c, v3(.066+.04*float64(i), -.24, .17), .013)
	}
}

func derrickWorks(m *Mesh, a, b RGB, v int) {
	tow := WorldFrame().At(-.05, 0, .1).Yaw(.4).Roll(.35)
	iron := a.Mix(hexc(0xc1b8a9), .48)
	brass := hexc(0xb77d39)
	m.SetMat(MatMetal)
	for j := 0; j < 4; j++ {
		f := tow.Yaw(float64(j) * math.Pi / 2)
		for k := 0; k < 3; k++ {
			z := .08 + .12*float64(k)
			m.Rod(f.P(.084, -.077, z), f.P(.084, .077, z+.12), .010, .010, 5, iron)
			m.Rod(f.P(.086, .077, z), f.P(.086, -.077, z+.12), .009, .009, 5, brass)
		}
		m.Rod(f.P(.069, .069, .48), f.P(.037, .037, .584), .011, .008, 6, iron)
	}
	m.LatheAxis(tow.P(0, 0, .492), tow.Z, .042, [][2]float64{{0, .095}, {.36, .1}, {.78, .1}, {1, .084}}, 12, brass, true)
	m.GlowDot(hexc(0xff934a), tow.P(0, 0, .681), .023)
	for i := 0; i < 2; i++ {
		y := .115 + .046*float64(i)
		xteTube(m, []V3{tow.P(.09, .065, .206), v3(.147, y, .245), v3(.245, y, .16), v3(.229, -.036, .113)}, 3, .015, .015, 6, 0, iron)
	}
	for i := 0; i < 4; i++ {
		d := radialXY(float64(i)*math.Pi/2 + .28*float64(v))
		m.Rod(v3(-.05, 0, .118), d.Mul(.275).Add(v3(0, 0, .035)), .039, .021, 6, b.Scale(1.34))
	}
}

func planterTrim(m *Mesh, a, b RGB, seed int) {
	m.SetMat(MatMetal)
	for _, s := range []float64{-1, 1} {
		for j := -3; j <= 3; j++ {
			x := float64(j) * .096
			m.BevelBox(WorldFrame().At(x, s*.24, .091), .042, .009, .058, .004, b.Scale(.86), b.Scale(1.28))
		}
		m.Rod(v3(-.334, s*.245, .139), v3(.334, s*.245, .139), .007, .007, 5, b.Scale(1.29))
	}
	for j, x := range []float64{-.18, .17} {
		h := .5 + .08*xteH(seed, j)
		crown := v3(x, 0, h+.08)
		m.SetMat(MatLeaf)
		for k := 0; k < 21; k++ {
			d := radialXY(float64(k) * 2.4)
			q := crown.Add(d.Mul(.121)).Add(v3(0, 0, .078*xteS(seed, k)))
			end := q.Add(d.Mul(.075)).Add(v3(0, 0, .045*xteS(seed, k+33)))
			foldedLeaf(m, q, end, v3(-d.Y, d.X, 0).Mul(.031), .016, a.Scale(.89+.34*xteH(seed, 3*k)))
		}
	}
	m.SetMat(MatGround)
	for i := -4; i <= 4; i++ {
		xteRock(m, v3(.069*float64(i), -.15, .192), .031, .028, seed+i+100, b.Scale(.73))
	}
}
