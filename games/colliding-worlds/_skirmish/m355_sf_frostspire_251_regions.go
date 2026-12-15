package main

import "math"

func iceStandard251(m *Mesh, f Frame, h float64, cloth, device RGB) {
	p := func(x, y, z float64) V3 { return f.P(x*h, y*h, z*h) }
	m.SetMat(MatMetal)
	m.Rod(p(0, 0, 0), p(0, 0, 1.05), h*.023, h*.015, 6, iceSteel251)
	m.Rod(p(-.216, 0, .865), p(.216, 0, .865), h*.017, h*.017, 5, device)
	iceBlade251(m, p(0, 0, .995), p(0, 0, 1.10), p(0, 0, 1.17), h*.052, device)
	m.SetMat(MatCloth)
	for _, s := range []float64{-1, 1} {
		m.Face(cloth, p(0, -.021, .85), p(.19*s, 0, .85), p(.17*s, -.017, .29), p(.084*s, -.032, .357), p(0, -.032, .29))
		m.Face(device, p(0, -.035, .728), p(.09*s, -.026, .578), p(.044*s, -.031, .568), p(0, -.038, .49))
	}
}

func iceLonghouse251(m *Mesh, f Frame, k float64) {
	p := func(x, y, z float64) V3 { return f.P(x*k, y*k, z*k) }
	wood, iron, thatch := hexc(0x765340), hexc(0x526379), hexc(0x566771)
	m.SetMat(MatBark)
	m.BevelBox(f.At(0, 0, k*.105), .25*k, .149*k, .105*k, .012*k, wood, wood.Scale(1.09))
	var prev [5]V3
	for i, x := range []float64{-.303, -.232, -.115, .08, .225, .301} {
		bend := .069 * math.Pow(math.Abs(x)/.302, 2)
		row := [5]V3{p(x, -.201, .174+bend*.43), p(x, -.116, .268+bend), p(x, 0, .372+bend), p(x, .116, .268+bend), p(x, .201, .174+bend*.43)}
		if i > 0 {
			m.SetMat(MatSlate)
			for j := 0; j < 4; j++ {
				col := thatch
				if j == 1 || j == 2 {
					col = hexc(0xaab8bd)
				}
				m.Face(col.Scale(.94+.035*float64(i%3)), prev[j], prev[j+1], row[j+1], row[j])
			}
		}
		m.SetMat(MatBark)
		deremevLimb27(m, row[:], []float64{.010 * k, .014 * k, .015 * k, .014 * k, .010 * k}, 5, wood.Scale(1.06), .42)
		prev = row
	}
	for _, s := range []float64{-1, 1} {
		x := s * .251
		m.Face(wood, p(x, -.162, .17), p(x, .162, .17), p(x, 0, .404))

		m.Face(hexc(0x342b2b), p(s*.257, -.045, .015), p(s*.257, .045, .015), p(s*.257, .044, .139), p(s*.257, 0, .165), p(s*.257, -.044, .139))
		m.SetMat(MatMetal)
		m.Rod(p(s*.257, 0, .251), p(s*.267, 0, .251), k*.043, k*.043, 9, iron)
		m.SetMat(MatBark)
		curve := []V3{p(s*.22, 0, .36), p(s*.294, 0, .425), p(s*.337, 0, .429), p(s*.359, 0, .486), p(s*.345, 0, .51)}
		deremevLimb27(m, curve, []float64{.029 * k, .026 * k, .017 * k, .022 * k, .009 * k}, 6, wood, .3)
		iceBlade251(m, p(s*.351, 0, .477), p(s*.381, 0, .487), p(s*.394, 0, .514), k*.015, wood)
		for i := 0; i < 4; i++ {
			xi := -.192 + .129*float64(i)
			m.Rod(p(xi, s*.159, .124), p(xi, s*.174, .124), k*.041, k*.041, 9,
				[]RGB{hexc(0x864e48), iron, hexc(0x7b7254), iron}[i])
			m.Rod(p(xi, s*.171, .124), p(xi, s*.184, .124), k*.013, k*.010, 6, hexc(0xb3a18a))
		}
	}
}

func iceIceVillage251(m *Mesh) {
	m.SetMat(MatStone)
	ice27Tier(m, -.018, .036, 9, .1, hexc(0x53606a), iceSnow251, ice27Ring{0, .47, .418}, ice27Ring{.040, .437, .393}, ice27Ring{.051, .413, .378})
	iceLonghouse251(m, WorldFrame().At(-.10, .083, .045).Yaw(.25), .82)
	iceLonghouse251(m, WorldFrame().At(.260, -.080, .043).Yaw(-.98), .46)
	iceLonghouse251(m, WorldFrame().At(-.095, -.214, .040).Yaw(.15), .45)
	hearth := v3(.055, -.091, .055)
	m.SetMat(MatStone)
	m.Lathe(hearth.X, hearth.Y, hearth.Z, .029, [][2]float64{{0, .055}, {.48, .058}, {1, .049}}, 8, hexc(0x717376), true)
	for j := 0; j < 4; j++ {
		s, c := math.Sincos(1.5 * float64(j))
		x, y := hearth.X+.018*c, hearth.Y+.015*s
		iceBlade251(m, v3(x, y, .081), v3(x-.005, y, .114), v3(x+.008, y+.008, .143+.014*c), .014, hexc(0xf28a37))
	}
}

func iceFoundry251(m *Mesh) {
	stone, rust, liquid := hexc(0x48534f), hexc(0x796650), hexc(0x95c855)
	m.SetMat(MatStone)
	ice27Tier(m, 0, 0, 8, .15, stone, hexc(0x7c827e), ice27Ring{0, .45, .41}, ice27Ring{.018, .445, .405}, ice27Ring{.046, .404, .365})

	for i, q := range [][3]float64{{-.115, -.091, .153}, {.206, .048, .104}, {-.270, .17, .078}} {
		x, y, r := q[0], q[1], q[2]
		m.SetMat(MatMetal)
		for j := 0; j < 4; j++ {
			s, c := math.Sincos(math.Pi/4 + float64(j)*math.Pi/2)
			a, b := v3(x+.93*r*c, y+.93*r*s, .045), v3(x+.70*r*c, y+.70*r*s, .108)
			m.Rod(a, b, .014, .018, 5, rust)
		}
		h := r * 1.05
		m.Lathe(x, y, .062, h, [][2]float64{{0, .52 * r}, {.15, .73 * r}, {.71, r}, {.85, .98 * r}, {.87, 1.075 * r}, {1, 1.075 * r}, {1, .89 * r}, {.74, .85 * r}}, 10, stone, false)
		m.SetMat(MatGlass)
		var pool []V3
		for j := 0; j < 10; j++ {
			s, c := math.Sincos(math.Pi * float64(j) / 5)
			pool = append(pool, v3(x+.875*r*c, y+.875*r*s, .062+h*.789))
		}
		m.Glow(liquid.Scale(.88+.045*float64(i)), pool...)
		for j := 0; j < 4; j++ {
			s, c := math.Sincos(float64(j) * 2.4)
			rr := r * (.065 + .015*float64(j))
			m.Dome(x+r*.47*c, y+r*.47*s, .063+h*.789, rr, rr*.68, 6, liquid.Scale(1.2))
		}
	}

	m.SetMat(MatMetal)
	for _, q := range [][3]float64{{-.24, .135, .42}, {.258, -.162, .29}} {
		x, y, h := q[0], q[1], q[2]
		top := v3(x, y, h)
		jib := v3(x+.072, y-.125, h+.032)
		m.Rod(v3(x-.048, y-.028, .045), top, .030, .017, 6, rust)
		m.Rod(v3(x+.029, y+.060, .045), top, .028, .016, 6, rust)
		m.Rod(top, jib, .022, .016, 6, rust)
		m.Rod(v3(x, y, h*.65), jib, .012, .009, 5, stone)
		m.Tube(jib, jib.Add(v3(0, 0, -h*.31)), .0044, 5, iceSteel251)
		deremevLimb27(m, []V3{jib.Add(v3(0, 0, -h*.30)), jib.Add(v3(.008, 0, -h*.36)), jib.Add(v3(.022, 0, -h*.34))}, []float64{.006, .006, .002}, 5, iceSteel251, .2)
	}

	m.BevelBox(WorldFrame().At(.075, .193, .122), .104, .055, .021, .009, rust, hexc(0x917e76))
	for _, s := range []float64{-1, 1} {
		m.Box(.075+s*.079-.008, .17, .045, .075+s*.079+.008, .217, .11, stone, stone)
	}
	m.Ellipsoid(v3(-.004, .195, .154), v3(.115, .195, .157), .030, 7, hexc(0x8e7469))
	for i := 0; i < 3; i++ {
		x := .021 + .031*float64(i)
		m.Rod(v3(x, .169, .165), v3(x, .217, .163), .004, .004, 4, hexc(0x49443e))
	}
}

func icePavilion251(m *Mesh, f Frame, w, d, h float64, cloth, trim RGB) {
	m.SetMat(MatCloth)
	edge := [8][2]float64{{-.68, -1}, {.68, -1}, {1, -.60}, {1, .60}, {.68, 1}, {-.68, 1}, {-1, .60}, {-1, -.60}}
	for i, a := range edge {
		b := edge[(i+1)%len(edge)]
		A, B := f.P(a[0]*w, a[1]*d, h*.48), f.P(b[0]*w, b[1]*d, h*.48)
		mid := f.P((a[0]+b[0])*.41*w, (a[1]+b[1])*.41*d, h*.61)
		apex := f.P(0, 0, h)
		col := cloth
		if i%2 == 1 {
			col = trim
		}
		m.Face(col, A, B, mid)
		m.Face(col.Scale(1.05), A, mid, apex)
		m.Face(col.Scale(.94), mid, B, apex)
		if i == 0 {
			m.Face(trim, A, f.P(-w*.53, -d*.99, 0), f.P(-w*.23, -d*.99, 0), f.P(0, -d, h*.47))
			m.Face(trim, B, f.P(w*.53, -d*.99, 0), f.P(w*.23, -d*.99, 0), f.P(0, -d, h*.47))
		} else {
			m.Face(col.Scale(.81), A, B, f.P(b[0]*w*.82, b[1]*d*.82, 0), f.P(a[0]*w*.82, a[1]*d*.82, 0))
		}
	}
	m.SetMat(MatMetal)
	m.Rod(f.P(0, 0, h*.94), f.P(0, 0, h*1.22), w*.023, w*.012, 5, trim)
	m.Face(cloth, f.P(0, 0, h*1.18), f.P(w*.47, -.02*d, h*1.16), f.P(w*.15, 0, h*1.10), f.P(0, 0, h*1.10))
}

func iceTourney251(m *Mesh) {
	wall, timber, cloth, gold := hexc(0x909b9b), hexc(0x695746), hexc(0xf2e5c1), hexc(0xbe9756)
	blue, red := hexc(0x52658c), hexc(0x984f52)
	m.SetMat(MatStone)
	ice27Tier(m, 0, .007, 12, 0, wall, hexc(0xd5d5c8), ice27Ring{0, .47, .396}, ice27Ring{.033, .442, .371})

	const n = 12
	p := func(t, rx, ry, z float64) V3 { return v3(rx*math.Cos(t), .024+ry*math.Sin(t), z) }
	for i := 0; i < n; i++ {
		a, b := float64(i)*2*math.Pi/n, float64(i+1)*2*math.Pi/n
		mid := (a + b) / 2
		lo1, lo2 := p(a, .289, .219, .037), p(b, .289, .219, .037)
		up1, up2 := p(a, .289, .219, .181), p(b, .289, .219, .181)
		m.SetMat(MatStone)
		m.Face(wall, lo1, lo2, up2, up1)
		m.Face(gold, up1, up2, p(b, .302, .231, .203), p(a, .302, .231, .203))
		m.SetMat(MatSlate)
		high1, high2 := p(a, .175, .061, .286), p(b, .175, .061, .286)
		m.Face(iceSnow251, p(a, .306, .236, .205), p(b, .306, .236, .205), high2, high1)
		m.Face(hexc(0x8b9fb3), p(a, .289, .22, .217), p(a+.034, .289, .22, .217), p(a+.034, .174, .06, .289), p(a, .174, .06, .289))
		m.Face(hexc(0x7e909d), high1, high2, v3(.008, .024, .296))
		fp := p(mid, .289, .219, .046)
		f := WorldFrame().At(fp.X, fp.Y, fp.Z).Yaw(mid + math.Pi/2)
		m.SetMat(MatBark)
		for _, s := range []float64{-1, 1} {
			m.Rod(f.P(s*.026, 0, .01), f.P(s*.026, 0, .09), .006, .006, 5, timber)
		}
		front := []V3{f.P(-.019, -.004, .015), f.P(.019, -.004, .015), f.P(.019, -.004, .061), f.P(0, -.005, .084), f.P(-.019, -.004, .061)}
		m.Face(hexc(0x485665), front...)
	}
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(s*.164, .024, .282), v3(s*.164, .024, .379), .008, .003, 5, gold)
		m.Face(switchArgent251(s, blue, red), v3(s*.163, .024, .369), v3(s*.214, .033, .368), v3(s*.196, .027, .349), v3(s*.164, .024, .353))
	}

	icePavilion251(m, WorldFrame().At(-.322, -.092, .024).Yaw(-.7), .086, .099, .176, blue, cloth)
	icePavilion251(m, WorldFrame().At(.32, -.089, .024).Yaw(.7), .082, .098, .179, red, cloth)
	icePavilion251(m, WorldFrame().At(-.166, -.262, .019), .068, .074, .130, cloth, gold)
	icePavilion251(m, WorldFrame().At(.174, -.264, .019), .064, .068, .119, cloth, blue)

	m.SetMat(MatBark)
	m.Rod(v3(-.098, -.288, .064), v3(.108, -.288, .064), .006, .006, 5, timber)
	for _, s := range []float64{-1, 1} {
		iceStandard251(m, WorldFrame().At(.106*s, -.287, .022), .075, switchArgent251(s, blue, red), gold)
	}
}

func switchArgent251(side float64, a, b RGB) RGB {
	if side < 0 {
		return a
	}
	return b
}

func iceWyrmBones251(m *Mesh) {
	bone, ivory := hexc(0xb8beb2), hexc(0xd7d7c4)
	m.SetMat(MatCrystal)
	ice27Tier(m, 0, 0, 10, .38, hexc(0x6a92a6), hexc(0xa7c9db), ice27Ring{.002, .474, .402}, ice27Ring{.013, .441, .371})

	for _, q := range [][4]float64{{-.32, -.17, -.129, -.105}, {-.34, -.218, -.31, -.169}, {.167, -.193, .361, -.227}, {.151, .172, .271, .267}, {-.32, .165, -.221, .10}} {
		m.Face(hexc(0x638fa5), v3(q[0], q[1], .016), v3(q[2], q[3], .016), v3(q[2]+.014, q[3]-.012, .016))
	}

	path := []V3{v3(-.425, .103, .029), v3(-.371, .080, .035), v3(-.319, .037, .042), v3(-.258, -.008, .060), v3(-.201, -.037, .072), v3(-.14, -.047, .092), v3(-.081, -.046, .108), v3(-.015, -.034, .122), v3(.045, -.028, .130), v3(.101, -.008, .145), v3(.149, .018, .167), v3(.185, .041, .191), v3(.219, .054, .184), v3(.254, .061, .157)}
	m.SetMat(MatStone)
	for i := 1; i < len(path); i++ {
		a, b := path[i-1], path[i]
		r := .010 + .011*math.Sin(float64(i)*math.Pi/float64(len(path)))
		m.Rod(a, b, r*.7, r*.7, 6, bone.Scale(.78))
		m.Ellipsoid(lerp3(a, b, .12), lerp3(a, b, .92), r, 6, ivory)
		iceBlade251(m, lerp3(a, b, .52), lerp3(a, b, .57).Add(v3(-.006, 0, r*1.2)), lerp3(a, b, .60).Add(v3(-.013, 0, r*2.35)), r*.45, bone)
	}
	for i := 3; i <= 9; i++ {
		center := path[i]
		wide := .045 + .058*math.Sin(float64(i-2)*math.Pi/9)
		for _, s := range []float64{-1, 1} {
			c := []V3{center, center.Add(v3(-.011, wide*.68*s, .021)), center.Add(v3(-.028, wide*s, -.007)), center.Add(v3(-.039, wide*.90*s, -.048)), center.Add(v3(-.044, wide*.68*s, -.058))}
			deremevLimb27(m, c, []float64{.009, .010, .008, .006, .002}, 5, ivory, float64(i))
		}
	}

	for _, s := range []float64{-1, 1} {
		root := path[8]
		hinge := v3(-.043, .171*s, .105)
		wrist := v3(.105, .247*s, .084)
		if s > 0 {
			wrist = v3(.088, .221, .065)
		}
		deremevLimb27(m, []V3{root, hinge, wrist}, []float64{.018, .015, .014}, 6, bone, .5)
		for j := 0; j < 3; j++ {
			t := float64(j)
			middle := v3(.064-.052*t, (.32-.032*t)*s, .046+.011*t)
			tip := v3(-.022-.096*t, (.365-.038*t)*s, .019)
			deremevLimb27(m, []V3{wrist, middle, tip}, []float64{.011, .008, .0022}, 5, ivory, t)
		}

		deremevLimb27(m, []V3{path[4], v3(-.258, s*.122, .069), v3(-.307, s*.198, .033), v3(-.369, s*.21, .020)}, []float64{.015, .014, .010, .004}, 6, bone, .35)
	}

	f := WorldFrame().At(.245, .061, .141).Yaw(.11)
	p := f.P
	m.Ellipsoid(p(-.026, 0, .021), p(.068, 0, .056), .045, 8, bone)
	m.BevelBox(f.At(.077, 0, .013), .056, .031, .022, .011, bone, ivory)
	m.BevelBox(f.At(.081, 0, -.020), .053, .026, .0085, .005, bone, bone)
	for _, s := range []float64{-1, 1} {
		m.Face(hexc(0x334a55), p(.003, s*.042, .051), p(.039, s*.041, .066), p(.053, s*.040, .035), p(.017, s*.045, .025))
		m.Face(hexc(0x526a72), p(.097, s*.022, .037), p(.123, s*.017, .025), p(.117, s*.011, .032))
		deremevLimb27(m, []V3{p(.002, s*.03, .065), p(-.026, s*.054, .088), p(-.066, s*.067, .111), p(-.096, s*.057, .122)}, []float64{.013, .012, .007, .0017}, 6, ivory, .42)
		for j := 0; j < 4; j++ {
			x := .047 + .020*float64(j)
			iceBlade251(m, p(x, s*.027, .001), p(x, s*.029, -.009), p(x-.004, s*.027, -.021), .0048, ivory)
		}
	}
	iceBlade251(m, p(.032, 0, .071), p(.006, 0, .108), p(-.023, 0, .125), .014, bone)
}

func iceLookout251(m *Mesh) {
	wood, blue, cloth, gold := hexc(0x79614c), hexc(0x415f82), hexc(0xe5deca), hexc(0xc1a060)
	m.SetMat(MatStone)
	ice27Tier(m, 0, 0, 8, math.Pi/8, hexc(0x77838a), iceSnow251, ice27Ring{0, .467, .437}, ice27Ring{.029, .456, .418})
	icePavilion251(m, WorldFrame().At(-.068, .114, .029).Yaw(-.14), .171, .143, .288, cloth, blue)
	icePavilion251(m, WorldFrame().At(.219, .037, .029).Yaw(.38), .096, .107, .179, blue, cloth)
	icePavilion251(m, WorldFrame().At(-.183, -.148, .029).Yaw(-.3), .084, .072, .147, cloth, gold)
	for _, s := range []float64{-1, 1} {

		for j := 0; j < 6; j++ {
			t := float64(j)
			x := s * (.124 + .050*t)
			y := -.250 + .010*t*t*.44
			m.SetMat(MatBark)
			m.Rod(v3(x, y, .029), v3(x, y, .110), .010, .009, 5, wood)
			m.Cone(x, y, .107, .027, .012, 5, wood.Scale(1.10))
			if j > 0 {
				m.Tube(v3(x-.05*s, y-.014, .075), v3(x, y, .075), .009, 5, wood)
			}
		}
		iceStandard251(m, WorldFrame().At(s*.096, -.232, .028), .207, blue, gold)
	}
	m.SetMat(MatBark)
	x, y := .258, .210
	for _, a := range []float64{-1, 1} {
		for _, b := range []float64{-1, 1} {
			m.Rod(v3(x+a*.053, y+b*.053, .028), v3(x+a*.049, y+b*.049, .302), .008, .006, 6, wood)
		}
	}
	m.BevelBox(WorldFrame().At(x, y, .219), .066, .066, .014, .005, wood, wood.Scale(1.18))
	icePavilion251(m, WorldFrame().At(x, y, .268), .078, .078, .109, blue, cloth)
}

func iceRidgeMesh251(m *Mesh, v int) {
	f := WorldFrame().Yaw(float64(v%16) * math.Pi / 8)
	phase := float64(v) * .718
	var previous [7]V3
	for j := 0; j <= 12; j++ {
		t := float64(j) / 12
		x := -.479 + .958*t
		shoulder := .055 + .094*math.Sin(math.Pi*t)
		ridge := .038 * math.Sin(11*t+phase)
		wave := math.Pow(math.Sin(math.Pi*t), .52)
		height := .025 + wave*(.174+.106*math.Pow(math.Abs(math.Sin(10*t+phase)), 1.45)+.047*math.Cos(21*t+.54))
		p := f.P
		row := [7]V3{p(x, ridge-shoulder*1.26, .002), p(x-.004, ridge-shoulder*.91, .033+height*.27), p(x+.009, ridge-shoulder*.66, height*.74), p(x+.013, ridge, height), p(x-.008, ridge+shoulder*.39, height*.69), p(x+.003, ridge+shoulder*.81, height*.28), p(x, ridge+shoulder*1.23, .002)}
		if j > 0 {
			for k := 0; k < 6; k++ {
				c := []RGB{hexc(0x758a98), hexc(0x597788), hexc(0xc3d9e1), iceSnow251, hexc(0x88a6b8), hexc(0x758791)}[k]
				if k == 1 && j%3 == 0 {
					c = hexc(0x81aabc)
				}
				m.SetMat(MatStone)
				m.Face(c.Scale(.95+.029*float64(j%3)), previous[k], row[k], row[k+1])
				m.Face(c.Scale(.90+.034*float64((j+k)%4)), previous[k], row[k+1], previous[k+1])
				if k == 1 && j%3 != 0 {
					m.SetMat(MatCrystal)
					a, b := lerp3(previous[k+1], previous[k], .18), lerp3(row[k+1], row[k], .55)
					m.Face(hexc(0xa1c5d2), a.Add(f.Y.Mul(-.0018)), b.Add(f.Y.Mul(-.0018)), lerp3(b, row[k], .12).Add(f.Y.Mul(-.0018)))
				}
			}
		}
		previous = row
	}
}

func iceHarbor251(m *Mesh, v int) {
	wood, stone, red := hexc(0x705747), hexc(0x829097), hexc(0x935357)
	m.SetMat(MatStone)
	ice27Tier(m, 0, .166, 8, math.Pi/8, hexc(0x526674), iceSnow251, ice27Ring{0, .441, .255}, ice27Ring{.065, .414, .223}, ice27Ring{.084, .39, .192})

	for _, s := range []float64{-1, 1} {
		x := s * .215
		for j := 0; j < 10; j++ {
			y := -.360 + .049*float64(j)
			m.SetMat(MatBark)
			m.Box(x-.050, y, .050, x+.050, y+.045, .069, wood, wood.Scale(1.16))
			if j%3 == 0 {
				for _, a := range []float64{-1, 1} {
					m.Rod(v3(x+a*.046, y, .002), v3(x+a*.046, y, .078), .009, .009, 5, wood)
				}
			}
		}
	}
	col := hexc(0x465670)
	if v%3 == 1 {
		col = red
	}
	for _, s := range []float64{-1, 1} {
		var a, b V3
		for j := 0; j <= 8; j++ {
			t := float64(j) / 8
			win := math.Sin(math.Pi * t)
			low, hi := v3(.068+s*.039*win, -.331+.312*t, .027), v3(.068+s*.054*win, -.331+.312*t, .048+.047*(1-win))
			if j > 0 {
				m.Face(wood, a, low, hi, b)
				m.Face(col, b, hi, hi.Add(v3(0, 0, .005)), b.Add(v3(0, 0, .005)))
			}
			a, b = low, hi
		}
	}
	m.Rod(v3(.068, -.163, .035), v3(.068, -.163, .241), .006, .004, 5, wood)
	m.Tube(v3(.068, -.163, .232), v3(.068, -.324, .086), .0023, 4, wood)
	m.Rod(v3(.025, -.163, .188), v3(.116, -.163, .188), .0035, .003, 5, wood)
	m.SetMat(MatCloth)
	m.Face(col, v3(.028, -.164, .185), v3(.112, -.164, .185), v3(.102, -.172, .162), v3(.041, -.173, .159))
	if v%3 == 0 {
		iceSpire251(m, v3(-.096, .150, .085), .084, .345, false)
		iceStandard251(m, WorldFrame().At(.128, .10, .081), .193, hexc(0x293442), iceFrost251)
	} else if v%3 == 1 {

		m.SetMat(MatStone)
		m.BevelBox(WorldFrame().At(-.085, .163, .160), .110, .075, .079, .012, stone, iceSnow251)
		m.GableX(-.204, .079, .034, .247, .235, .101, .011, red, stone)
		m.Lathe(.159, .171, .081, .212, [][2]float64{{0, .056}, {.67, .047}, {.71, .058}, {1, .059}}, 8, stone, true)
		m.Cone(.159, .171, .291, .088, .072, 8, red)
		iceStandard251(m, WorldFrame().At(.031, .098, .079), .142, red, iceSnow251)
	} else {
		iceLonghouse251(m, WorldFrame().At(-.050, .158, .084), .67)
	}
}
