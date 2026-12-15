package main

import "math"

// 보행 광장은 지면으로 렌더링한다. 받침대와 동상은 독립된 깊이와 점유 칸을 갖는다.
func seoulSquare(m *Mesh) {
	slab := func(x, y, u, v, z float64, c RGB) {
		m.Face(c, v3(x, y, z), v3(u, y, z), v3(u, v, z), v3(x, v, z))
	}
	m.SetMat(MatGround)
	stone := hexc(0xc5c2b5)
	slab(-.31, -.5, .31, .5, 0, stone.Scale(.81))
	for i := -6; i < 3; i++ {
		x := float64(i) * .05
		for j := 0; j < 32; j++ {
			y := float64(j)/32 - .5
			slab(x, y, x+.049, y+.0306, .001, stone.Scale(.95+.021*float64((j*3+i+6)%5)))
		}
	}
	// 동편 세종대로, 중앙선과 차로, 양쪽 횡단보도
	asphalt, paint := hexc(0x434d57), hexc(0xd8dcd6)
	slab(.16, -.5, .30, .5, .001, asphalt)
	for i := 0; i <= 4; i++ {
		x := .16 + .035*float64(i)
		switch i {
		case 0, 4:
			slab(x-.001, -.5, x+.001, .5, .002, paint)
		case 2:
			for _, s := range seoulSides {
				slab(x+.002*s-.0009, -.5, x+.002*s+.0009, .5, .002, seoulGold)
			}
		default:
			for j := 0; j < 24; j++ {
				y := -.5 + float64(j)/24
				slab(x, y, x+.002, y+.021, .002, paint)
			}
		}
	}
	for _, s := range seoulSides {
		y := .43 * s
		slab(.16, y-.029, .3, y+.029, .003, asphalt)
		for i := 0; i < 12; i++ {
			x := .163 + float64(i)*.0115
			slab(x, y-.021, x+.0065, y+.021, .004, paint)
		}
	}
	// 화단 사이의 물길과 보행로, 광장 가장자리의 가로수와 벤치
	water := hexc(0x559eae)
	slab(-.223, -.44, -.199, .45, .002, water)
	for i := 0; i < 22; i++ {
		y := -.44 + float64(i)*.04
		slab(-.223, y, -.199, y+.003, .003, hexc(0xb7d9cf))
		if i%5 == 0 {
			slab(-.23, y, -.19, y+.028, .004, seoulIvory)
		}
	}
	for _, x := range []float64{-.265, -.159, .124} {
		for i := 0; i < 6; i++ {
			y := -.39 + float64(i)*.139
			grass := hexc(0x729354).Scale(.93 + .085*float64(i%3))
			m.SetMat(MatCut)
			m.BevelBox(WorldFrame().At(x, y+.044, .002), .026, .055, .002, .002, seoulGranite, grass)
			m.SetMat(MatPlank)
			m.Box(x+.018, y+.021, .004, x+.026, y+.066, .010, seoulTimber, hexc(0x996245))
			seoulPine(m, x-.006, y+.012, .004, .062, i)
			seoulPine(m, x-.004, y+.074, .004, .052, i+7)
		}
	}
	m.SetMat(MatGround)
	for _, s := range seoulSides {
		x := s * .054
		slab(x-.033, -.383, x+.033, -.202, .003, hexc(0x87a761))
		for i := 0; i < 5; i++ {
			y := -.374 + .036*float64(i)
			slab(x-.03, y, x+.03, y+.013, .004, hexc(0x7d9e57))
		}
		slab(x-.026, -.011, x+.026, .16, .003, hexc(0xbeb39d))
		for i := 0; i < 10; i++ {
			y := .006 + .015*float64(i)
			slab(x-.017, y, x+.017, y+.0016, .004, seoulIvory)
		}
	}
	// 남쪽 분수대. 낮은 수반과 분수 고리는 통행과 건설을 방해하지 않는다.
	m.SetMat(MatCut)
	for _, y := range []float64{-.10, .29} {
		m.Cylinder(0, y, .002, .002, .089, 32, seoulGranite)
		m.Cylinder(0, y, .004, .001, .082, 32, seoulIvory)
		m.Cylinder(0, y, .005, .001, .075, 32, stone)
	}
	m.SetMat(MatGlass)
	for j := 0; j < 24; j++ {
		a := math.Pi * float64(j) / 12
		x, y := .085*math.Cos(a), .29+.085*math.Sin(a)
		m.Cylinder(x, y, .004, .002, .008, 7, water)
		m.Rod(v3(x, y, .006), v3(x*.92, y-.006*math.Sin(a), .018+.010*float64(j%3)), .0025, .0009, 5, hexc(0xa4d7df))
	}
}

// 좌상과 입상은 실루엣, 재질, 계단 높이를 달리한다.
func seoulStatue(m *Mesh, v int) {
	m.SetMat(MatCut)
	for i := 0; i < 4; i++ {
		z, w := .016+.024*float64(i), .249-.019*float64(i)
		m.BevelBox(WorldFrame().At(0, 0, z+.012), w, w*.86, .012, .009, seoulGranite, seoulIvory)
	}
	if v == 0 {
		m.Box(-.145, -.121, .11, .145, .11, .219, seoulGranite, seoulIvory)
		m.SetMat(MatMetal)
		gold := hexc(0xd9a444)
		m.BevelBox(WorldFrame().At(0, -.065, .34), .137, .038, .142, .013, gold.Scale(.65), gold)
		m.Lathe(0, .019, .218, .252, [][2]float64{{0, .129}, {.18, .122}, {.43, .102}, {.56, .077}, {.9, .094}, {1, .058}}, 12, gold, true)
		for i := -2; i <= 2; i++ {
			x := float64(i) * .034
			m.Rod(v3(x, .074, .347), v3(x*1.5, .132, .23), .012, .017, 6, gold.Scale(1.12))
		}
		for _, s := range seoulSides {
			m.Rod(v3(.064*s, 0, .438), v3(.13*s, .039, .357), .045, .054, 8, gold)
			m.Rod(v3(.13*s, .039, .357), v3(.116*s, .121, .4-.044*s), .044, .018, 8, gold)
			m.Sphere(.116*s, .121, .4-.044*s, .023, 8, gold)
		}
		m.Box(.019, .082, .348, .13, .161, .365, gold.Scale(.72), hexc(0xf8d787))
		m.Sphere(0, .032, .503, .056, 10, gold)
		m.Rod(v3(0, .078, .483), v3(0, .092, .429), .025, .01, 7, gold.Scale(.74))
		m.Cylinder(0, .018, .538, .046, .057, 10, gold.Scale(.76))
		m.Rod(v3(-.099, .002, .55), v3(.099, .002, .55), .014, .014, 6, gold)
		return
	}
	basalt, bronze := hexc(0x4c5558), hexc(0x41716a)
	m.BevelBox(WorldFrame().At(0, 0, .265), .103, .093, .155, .012, basalt, seoulGranite)
	m.Box(-.119, -.105, .414, .119, .105, .448, basalt, hexc(0x89928e))
	m.SetMat(MatMetal)
	m.Box(-.031, .093, .227, .031, .096, .39, bronze, bronze)
	for j := 0; j < 4; j++ {
		z := .248 + float64(j)*.037
		m.Box(-.016, .096, z, .016, .099, z+.018, seoulGold, seoulGold)
	}
	for _, s := range seoulSides {
		m.Rod(v3(s*.051, 0, .446), v3(s*.039, 0, .607), .029, .037, 7, bronze)
		m.Box(s*.051-.027, -.018, .446, s*.051+.027, .055, .474, bronze, bronze)
		m.Rod(v3(s*.067, 0, .727), v3(s*.106, .027, .63), .038, .032, 8, bronze)
		m.Rod(v3(s*.106, .027, .63), v3(s*.071, .08, .61), .03, .021, 8, bronze)
	}
	m.Lathe(0, 0, .519, .238, [][2]float64{{0, .10}, {.45, .063}, {.54, .065}, {.89, .088}, {1, .043}}, 12, bronze, true)
	m.Cylinder(0, 0, .63, .015, .072, 12, bronze.Scale(.65))
	m.Sphere(0, .015, .791, .049, 9, bronze)
	m.Cylinder(0, .005, .817, .012, .066, 10, bronze.Scale(.79))
	m.Lathe(0, .005, .824, .076, [][2]float64{{0, .051}, {.48, .034}, {.62, .013}, {1, .008}}, 9, bronze, true)
}

// 반복되는 시가지에도 유리 외벽, 창틀과 옥탑, 저층 상가를 별도로 둔다.
func seoulCityBlock(m *Mesh, v int) {
	if v >= 21 {
		seoulFrontage(m, v)
		return
	}
	if v >= 12 {
		jongnoBuilding(m, v)
		return
	}
	stone := hexc(0xc0b7a6)
	m.SetMat(MatCut)
	m.Box(-.417, -.413, 0, .417, .413, .016, seoulGranite, stone)
	for i := 0; i < 4; i++ {
		a := (i*5 + v*7) % 13
		x, y := float64(i%2)*.39-.2, float64(i/2)*.39-.215
		w, d := .128+.012*float64(a%3), .119+.012*float64((a+1)%3)
		glass := []RGB{hexc(0x446477), hexc(0x547b81), hexc(0x5c6c88), hexc(0x406078)}[a%4]
		trim := []RGB{hexc(0xb0aea0), hexc(0xd2c8b1), hexc(0x6c737b)}[a%3]
		m.SetMat(MatCut)
		m.Box(x-.168, y-.157, .016, x+.168, y+.16, .095, glass.Scale(.64), stone)
		m.SetMat(MatPanel)
		m.Box(x-.075, y+.139, .077, x+.075, y+.192, .089, trim, trim)
		floors := 4 + a%8
		z := .095
		for j := 0; j < floors; j++ {
			if j == floors-2 && a%2 == 0 {
				w *= .76
				d *= .71
			}
			m.SetMat(MatGlass)
			m.Box(x-w, y-d, z, x+w, y+d, z+.041, glass.Scale(.90+.096*float64((j+v)%3)), trim)
			m.SetMat(MatPanel)
			m.Box(x-w-.004, y-d-.004, z+.041, x+w+.004, y+d+.004, z+.052, trim, trim)
			for k := 1; k < 5; k++ {
				u := float64(k)*.4 - 1
				m.Box(x+w*u-.003, y+d, z, x+w*u+.003, y+d+.004, z+.043, trim, trim)
				m.Box(x+w, y+d*u-.003, z, x+w+.004, y+d*u+.003, z+.043, trim, trim)
			}
			z += .052
		}
		m.SetMat(MatMetal)
		m.Box(x-w*.66, y-d*.58, z, x+.021, y+.01, z+.047, trim, stone)
		for j := 0; j < 2; j++ {
			m.Cylinder(x+.052, y+.055*float64(j), z, .029, .024, 8, seoulGranite)
		}
		if a%4 == 0 {
			m.Cylinder(x, y, z+.046, .124, .004, 6, trim)
		}
	}
	for i := 0; i < 4; i++ {
		seoulPine(m, -.315+.209*float64(i), .374, .016, .102, i)
	}
}
