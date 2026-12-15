package main

import "math"

func jongnoBuilding(m *Mesh, v int) {
	stone, ivory, glass, bronze := seoulGranite, seoulIvory, hexc(0x3e6576), hexc(0x735744)
	m.SetMat(MatCut)
	m.Box(-.444, -.442, 0, .444, .442, .012, stone, hexc(0xcac3b8))
	steps := func(x, d float64, n int) {
		for i := 0; i < n; i++ {
			t := float64(i)
			m.Box(x-t*.017, -d, .012, x+.017-t*.017, d, .02+t*.009, stone, ivory)
		}
	}
	switch v {
	case 12: // 세종문화회관의 지붕과 동측 돌기둥, 넓은 계단
		steps(.4, .326, 9)
		m.Box(-.37, -.366, .012, .271, .366, .111, stone, ivory)
		m.Box(-.315, -.312, .11, .136, .312, .363, glass, bronze)
		m.Box(-.41, -.411, .36, .306, .411, .402, stone, ivory)
		m.Box(-.364, -.361, .402, .25, .361, .427, bronze, hexc(0x586365))
		m.Box(-.33, -.195, .424, -.05, .195, .537, stone, hexc(0x8c887a))
		for j := -6; j <= 6; j++ {
			y := float64(j) * .056
			m.Box(.194, y-.013, .1, .247, y+.013, .369, stone, ivory)
			m.Box(.18, y-.021, .324, .25, y+.021, .36, ivory, ivory)
			for _, s := range seoulSides {
				m.Box(.151, y+.019*s, .122, .158, y+.019*s+.005, .334, hexc(0xcdae79), bronze)
			}
		}
		for j := 0; j < 9; j++ {
			x := -.335 + .066*float64(j)
			m.Box(x, .321, .11, x+.019, .367, .362, stone, ivory)
		}
	case 13, 14: // 정부청사와 동편의 석재 사무동
		floors := 17
		if v == 14 {
			floors = 8
		}
		for i := 0; i < floors; i++ {
			z := .012 + float64(i)*.039
			m.SetMat(MatGlass)
			m.Box(-.209, -.344, z, .209, .344, z+.028, glass, stone)
			m.SetMat(MatCut)
			m.Box(-.215, -.35, z+.028, .215, .35, z+.039, stone, ivory)
			for j := -6; j <= 6; j++ {
				y := .054 * float64(j)
				m.Box(.209, y-.006, z, .221, y+.006, z+.04, stone, ivory)
			}
		}
		top := .012 + .039*float64(floors)
		m.Box(-.146, -.17, top, .083, .256, top+.067, stone, ivory)
		for j := 0; j < 3; j++ {
			m.Cylinder(.12, .09*float64(j), top, .043, .04, 9, hexc(0x657077))
		}
		for _, s := range seoulSides {
			for j := -2; j <= 2; j++ {
				seoulPine(m, s*.344, float64(j)*.14, .012, .154, j+3)
			}
		}
	case 15: // 보신각과 범종
		for j := 0; j < 4; j++ {
			t := float64(j)
			m.Box(-.39+t*.019, -.32+t*.016, .011+t*.015, .39-t*.019, .32-t*.016, .026+t*.015, stone, ivory)
		}
		seoulHall(m, 0, 0, .07, .306, .239, .201, 5, true, true)
		m.SetMat(MatMetal)
		m.Lathe(0, 0, .089, .162, [][2]float64{{0, .079}, {.08, .08}, {.11, .066}, {.78, .056}, {.91, .044}, {1, .008}}, 18, hexc(0x907649), true)
		for i := -2; i <= 2; i++ {
			x := float64(i) * .123
			m.Cylinder(x, .214, .073, .187, .014, 8, seoulTimber)
		}
	case 16: // 서울도서관 뒤로 물결 모양의 유리 청사
		for j := 0; j < 20; j++ {
			x := -.38 + .039*float64(j)
			h := .338 + .083*math.Cos(x*8)
			for k := 0; k < 9; k++ {
				t := float64(k) / 9
				y := -.23 + .25*math.Pow(t, 3) + x*.043
				m.SetMat(MatGlass)
				m.Box(x, -.304, .012+h*t, x+.038, y, .012+h*(t+.113), hexc(0x548b9c), glass)
				m.SetMat(MatMetal)
				m.Box(x, y, .011+h*t, x+.002, y+.005, .012+h*(t+.113), stone, ivory)
			}
		}
		m.Box(-.346, .016, .012, .346, .271, .15, stone, ivory)
		m.Box(-.064, .227, .15, .064, .275, .212, ivory, stone)
		m.Box(-.347, .015, .15, .347, .212, .166, bronze, seoulJade)
		for i := -8; i <= 8; i++ {
			x := .038 * float64(i)
			for j := 0; j < 3; j++ {
				z := .031 + .039*float64(j)
				m.Box(x-.01, .27, z, x+.01, .274, z+.026, glass, glass)
			}
		}
	case 17, 18: // 서촌·북촌의 마당과 골목을 끼고 있는 기와집
		for j := -1; j <= 1; j++ {
			y := float64(j) * .264
			w := .151
			if (j+v)%2 == 0 {
				w = .132
			}
			for _, s := range seoulSides {
				x := s * .202
				seoulHall(m, x, y-.041, .013, w, .059, .077, 4, false, false)
				m.SetMat(MatCut)
				m.Box(x-w, y+.09, .013, x+w, y+.1, .051, stone, seoulTile)
				m.Box(x+s*w-.006, y-.06, .013, x+s*w+.006, y+.09, .051, stone, seoulTile)
				seoulPine(m, x+s*.065, y+.054, .014, .092, j+v)
			}
		}
	case 20: // 광화문 사거리의 넓은 수평 창과 옥상 설비
		m.Box(-.35, -.319, .012, .33, .329, .097, bronze, ivory)
		for i := 0; i < 16; i++ {
			z := .097 + float64(i)*.037
			m.SetMat(MatGlass)
			m.Box(-.241, -.34, z, .241, .34, z+.024, hexc(0x344a55), stone)
			m.SetMat(MatCut)
			m.Box(-.253, -.346, z+.024, .253, .346, z+.037, hexc(0xb9a991), ivory)
		}
		for _, s := range seoulSides {
			for j := -1; j <= 1; j++ {
				x := float64(j) * .193
				m.Box(x-.017, s*.338-.022, .012, x+.017, s*.338+.022, .692, stone, ivory)
			}
		}
		m.Box(-.16, -.24, .688, .181, .175, .743, stone, ivory)
		for j := 0; j < 4; j++ {
			m.Cylinder(-.09+.06*float64(j), .22, .69, .038, .028, 8, hexc(0x576568))
		}
		for j := 0; j < 6; j++ {
			seoulPine(m, -.384, -.29+.112*float64(j), .013, .123, 2+j)
		}
	case 19: // 종묘 숲 안의 긴 정전과 돌마당
		m.Box(-.419, -.41, .012, .419, .41, .021, stone, hexc(0x7a8c51))
		m.Box(-.35, -.23, .021, .35, .226, .031, stone, ivory)
		seoulHall(m, 0, -.145, .031, .329, .072, .082, 19, false, false)
		seoulHall(m, 0, .248, .021, .09, .04, .06, 3, false, true)
		for _, s := range seoulSides {
			for i := 0; i < 9; i++ {
				seoulPine(m, s*.388, -.338+.085*float64(i), .022, .135, i)
			}
		}
	}
}
