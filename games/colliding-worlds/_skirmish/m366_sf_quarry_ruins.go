package main

import "math"

func quarry27Debris(m *Mesh, f Frame, variant int, stone, steel RGB) {
	m.Begin(3)
	for i := 0; i < 15; i++ {
		t := float64(i)
		a := t*2.39996 + .67*float64(variant)
		sn, cs := math.Sincos(a)
		r := .215 + .133*(.5+.5*math.Sin(t*1.54+.4))
		q := f.At(r*cs, r*sn*.89, .021).Yaw(a + .23)
		if i%4 == 0 {
			m.SetMat(MatScrap)
			quarry27Box(m, q.Pitch(.10+.05*float64(i%3)), .104, .026, .022, steel)
		} else if i%5 == 1 {
			m.SetMat(MatFerro)
			m.ExtrudeZ(q.Pitch(.16), [][2]float64{{-.081, -.027}, {-.046, -.055}, {.053, -.029}, {.085, .038}, {.028, .036}, {.011, .052}, {-.043, .054}}, .019, .047, .002, stone.Scale(.68), stone.Scale(1.2))
		} else {
			m.SetMat(MatRock)
			quarry27Rock(m, q, .037+.018*math.Cos(t*.87), .037+.010*math.Sin(t), .028+.021*(1+math.Cos(t*1.7)), t+.3*float64(variant), stone, stone.Scale(1.14))
		}
	}
}
func quarry27IbrebelRuin(m *Mesh, v int) {
	f := WorldFrame().Yaw([]float64{.07, -.11, .18, -.05}[v])
	metal, shadow, red := hexc(0x565d5b), hexc(0x2c3434), hexc(0x883b3a)
	ash, edge := hexc(0x625d53), hexc(0x838075)
	m.Begin(1)
	m.SetMat(MatFerro)
	quarry27Tier(m, f, .0, .043, .459, .395, .432, .366, .72, ash, edge)
	m.Begin(2)
	switch v {
	case 0:

		m.SetMat(MatPanel)
		m.Extrude(f, [][2]float64{{-.344, .041}, {-.312, .154}, {-.207, .229}, {-.111, .203}, {.013, .256}, {.080, .193}, {.272, .147}, {.320, .042}}, -.289, -.19, .006, shadow, metal)
		m.Extrude(f, [][2]float64{{-.282, .041}, {-.204, .137}, {-.100, .112}, {-.030, .152}, {.132, .10}, {.201, .041}}, .172, .276, .005, shadow, red)
		quarry27Beam(m, f.P(-.24, -.21, .19), f.P(-.22, .095, .29), .055, .043, metal)
		quarry27Beam(m, f.P(-.22, .095, .29), f.P(-.10, .232, .154), .041, .033, metal)
		for j := 0; j < 3; j++ {
			quarry27Box(m, f.At(-.121+float64(j)*.072, -.235, .18), .044, .111, .016, red)
		}
	case 1:

		m.SetMat(MatMetal)
		m.Lathe(-.13, -.02, .043, .219, [][2]float64{{0, .144}, {.17, .161}, {.24, .132}, {.84, .125}, {1, .110}}, 11, metal, true)
		m.Torus(f.P(-.13, -.02, .205), f.Z, .130, .013, 12, 5, red)
		m.Rod(v3(-.13, -.02, .258), v3(-.13, -.02, .266), .097, .095, 11, shadow)
		quarry27Beam(m, f.P(-.223, -.042, .265), f.P(-.068, .072, .306), .023, .025, metal)
		for j := 0; j < 6; j++ {
			sn, cs := math.Sincos(float64(j) * math.Pi / 3)
			h := .25 + .115*(.5+.5*math.Cos(float64(j)*2.55))
			quarry27Beam(m, f.P(-.13+.138*cs, -.02+.138*sn, .118), f.P(-.13+.145*cs, -.02+.145*sn, h), .028, .034, shadow)
		}
		for _, y := range []float64{-.09, .042} {
			m.Rod(f.P(.06, y, .083), f.P(.364, y+.034, .073), .041, .035, 8, metal)
			m.Rod(f.P(.125, y+.008, .083), f.P(.154, y+.011, .082), .049, .047, 8, red)
		}
	case 2:

		m.SetMat(MatPanel)
		quarry27Tier(m, f.At(-.120, -.022, .04), 0, .095, .15, .137, .12, .108, .66, shadow, metal)
		m.Extrude(f, [][2]float64{{-.253, .109}, {-.200, .221}, {-.164, .413}, {-.138, .361}, {-.120, .392}, {-.091, .280}, {-.029, .151}, {-.040, .111}}, -.104, .073, .007, shadow, metal)
		m.Extrude(f, [][2]float64{{.016, .048}, {.058, .127}, {.112, .132}, {.082, .082}, {.292, .072}, {.345, .042}}, .048, .140, .004, red, metal)
		m.SetMat(MatCrystal)
		quarry27Crystal(m, f.At(.103, .103, .055).Yaw(.09), .052, .176, .87, .44, hexc(0x773a39), hexc(0xd28266))
	case 3:

		m.SetMat(MatFerro)
		for _, s := range []float64{-1, 1} {
			ff := f.At(-.055, s*.199, .04)
			m.Extrude(ff, [][2]float64{{-.236, 0}, {-.203, .202}, {-.139, .282}, {-.09, .225}, {.047, .209}, {.125, .284}, {.202, .142}, {.227, 0}}, -.065, .065, .005, shadow, metal)
			quarry27Beam(m, ff.P(-.14, 0, .19), ff.P(.135, 0, .17), .081, .035, red)
		}
		m.SetMat(MatGrate)
		quarry27Box(m, f.At(.134, .012, .066).Yaw(-.28).Roll(.06), .278, .215, .031, metal)
		m.SetMat(MatScrap)
		quarry27Beam(m, f.P(-.19, -.235, .256), f.P(-.16, .165, .154), .058, .041, edge)
	}
	quarry27Debris(m, f, v, ash, shadow)
}

func quarry27Facade(m *Mesh, f Frame, bays, floors, broken int, width, storey float64, plaster, sill RGB) {
	m.SetMat(MatPlaster)
	cell := width / float64(bays)
	post := cell * .31
	th := .036
	for j := 0; j <= bays; j++ {
		x := -width*.5 + float64(j)*cell
		n := floors
		if j >= broken+1 {
			n--
		}
		if n < 1 {
			continue
		}
		h := float64(n)*storey + .033*math.Sin(float64(j)*2.27+.8)
		quarry27Box(m, f.At(x, 0, h*.5), post, th, h, plaster)
	}
	for n := 0; n < floors; n++ {
		for j := 0; j < bays; j++ {
			if n == floors-1 && j >= broken {
				continue
			}
			x := -width*.5 + (float64(j)+.5)*cell
			quarry27Box(m, f.At(x, 0, float64(n)*storey+.027), cell, th, .054, plaster)
			quarry27Box(m, f.At(x, 0, float64(n+1)*storey-.018), cell, th+.006, .034, sill)
		}
	}
}
func quarry27Slab(m *Mesh, f Frame, z, w, back, front, chip float64, col RGB) {

	profile := [][2]float64{{-w * .5, back}, {w * .5, back}, {w * .5, front - .082}, {w * .31, front - .072}, {w * .20, front + chip}, {w * .07, front - .034}, {-.035, front - .013}, {-w * .14, front + .046}, {-w * .35, front + .017}, {-w * .5, front + .08}}
	m.SetMat(MatFerro)
	m.ExtrudeZ(f, profile, z-.022, z, .002, col.Scale(.72), col)
}
func quarry27Stuttgart(m *Mesh, v int) {
	f := WorldFrame().Yaw([]float64{.04, -.03, .03, .10, -.04, -.075}[v])
	brick, plaster, ash := hexc(0x926859), hexc(0xad9f86), hexc(0x655f57)
	sill, steel := hexc(0x857c6c), hexc(0x504f49)
	m.Begin(1)
	m.SetMat(MatFerro)
	quarry27Tier(m, f, 0, .038, .458, .387, .443, .371, .93, ash, hexc(0x898371))
	m.Begin(2)
	switch v {
	case 0, 2, 4:
		floors := []int{3, 0, 2, 0, 4}[v]
		w := .68
		storey := .133
		wall := plaster
		trim := sill
		if v == 2 {
			wall, trim = brick, hexc(0xad9580)
			storey = .158
		}
		if v == 4 {
			wall, trim = hexc(0x8f9b96), hexc(0x687879)
			storey = .122
		}
		ff := f.At(0, -.245, .039)
		quarry27Facade(m, ff, 5, floors, 3, w, storey, wall, trim)
		quarry27Facade(m, f.At(-.336, -.015, .039).Yaw(math.Pi/2), 3, floors, 2, .47, storey, wall, trim)
		quarry27Facade(m, f.At(.334, -.098, .039).Yaw(math.Pi/2), 2, 1, 1, .29, storey, wall, trim)
		quarry27Facade(m, f.At(-.189, .180, .039), 2, min(2, floors), 1, .271, storey, wall.Scale(.88), trim)

		for j := 0; j < min(2, floors); j++ {
			z := .046 + float64(j)*storey
			quarry27Box(m, f.At(.078, -.052, z+storey*.48), .032, .035, storey, steel)
			quarry27Box(m, f.At(-.161, -.099, z+.046), .164, .023, .089, wall.Scale(.72))
		}
		for j := 1; j <= floors; j++ {
			width := w
			if j == floors {
				width = .42
			}
			quarry27Slab(m, f.At((width-w)/2, 0, .039), float64(j)*storey, width, -.254, .202-.077*float64(j), .041, hexc(0x858177))
		}
		if v == 2 {
			m.SetMat(MatMetal)
			quarry27Box(m, f.At(-.18, .209, .184).Pitch(.055), .295, .115, .033, hexc(0x577476))
			quarry27Beam(m, f.P(-.3, .23, .057), f.P(-.29, .229, .18), .019, .021, steel)
		}
		m.SetMat(MatScrap)
		for j := 0; j < 4; j++ {
			x := -.228 + .073*float64(j)
			quarry27Beam(m, f.P(x, .021, float64(floors)*storey+.033), f.P(x+.02, .066, float64(floors)*storey+.052+.011*float64(j%2)), .008, .009, steel)
		}
	case 1:

		quarry27Facade(m, f.At(0, -.240, .040), 4, 1, 3, .70, .228, brick, sill)
		quarry27Facade(m, f.At(-.341, -.026, .040).Yaw(math.Pi/2), 3, 1, 2, .425, .222, brick, sill)
		quarry27Facade(m, f.At(.006, .150, .040), 3, 1, 2, .43, .175, brick.Scale(.89), sill)
		m.SetMat(MatScrap)
		for i := 0; i < 3; i++ {
			x := -.247 + .192*float64(i)
			quarry27Beam(m, f.P(x, -.232, .268), f.P(x, -.09, .385), .022, .024, steel)
			quarry27Beam(m, f.P(x, -.09, .385), f.P(x, .128, .24-.046*float64(i)), .023, .025, steel)
		}
		m.Face(hexc(0x7f8176), f.P(-.25, -.23, .274), f.P(-.07, -.232, .274), f.P(-.075, -.159, .345), f.P(-.116, -.161, .339), f.P(-.131, -.115, .371), f.P(-.246, -.093, .385))
		m.SetMat(MatBrick)
		m.Lathe(-.245, .177, .043, .371, [][2]float64{{0, .080}, {.12, .080}, {.15, .064}, {.66, .056}, {.71, .058}, {1, .043}}, 9, brick, true)
		m.SetMat(MatMetal)
		m.Rod(v3(-.245, .177, .413), v3(-.245, .177, .417), .029, .029, 9, hexc(0x474440))
	case 3:

		m.SetMat(MatFerro)
		quarry27Box(m, f.At(0, 0, .067), .82, .46, .072, plaster)
		quarry27Facade(m, f.At(-.041, -.146, .093), 3, 1, 2, .51, .153, brick, sill)
		m.SetMat(MatScrap)
		for i := 0; i < 3; i++ {
			x := -.306 + .275*float64(i)
			quarry27Beam(m, f.P(x, .118, .101), f.P(x+.015, .125, .306-.026*float64(i)), .023, .025, steel)
		}
		quarry27Box(m, f.At(-.150, .067, .302).Roll(-.08), .493, .306, .023, hexc(0x70807c))
		quarry27Beam(m, f.P(.07, -.052, .287), f.P(.300, .217, .137), .040, .025, steel)
		for _, y := range []float64{.279, .34} {
			quarry27Beam(m, f.P(-.390, y, .045), f.P(.390, y, .045), .014, .014, steel)
		}
	case 5:

		quarry27Facade(m, f.At(-.01, -.22, .04), 4, 2, 3, .64, .135, plaster, sill)
		quarry27Facade(m, f.At(-.328, -.025, .04).Yaw(math.Pi/2), 3, 2, 2, .41, .135, plaster, sill)
		m.SetMat(MatBrick)
		m.Extrude(f.At(-.327, -.01, 0).Yaw(math.Pi/2), [][2]float64{{-.214, .296}, {.18, .296}, {.116, .380}, {.047, .370}, {.009, .448}, {-.037, .461}, {-.101, .401}}, -.019, .019, .002, brick, plaster)
		quarry27Slab(m, f, .179, .636, -.226, .154, .049, hexc(0x82786a))
		m.SetMat(MatScrap)
		for i := 0; i < 3; i++ {
			x := -.254 + .145*float64(i)
			quarry27Beam(m, f.P(x, -.232, .315), f.P(x, -.012, .454), .021, .026, steel)
			quarry27Beam(m, f.P(x, -.012, .454), f.P(x, .126, .353-.030*float64(i)), .02, .022, steel)
		}
		m.SetMat(MatSlate)
		m.Face(hexc(0x6e7777), f.P(-.32, -.222, .323), f.P(-.015, -.220, .322), f.P(-.101, -.088, .401), f.P(-.29, -.026, .445))
	}
	quarry27Debris(m, f, v+6, ash, steel)
}
