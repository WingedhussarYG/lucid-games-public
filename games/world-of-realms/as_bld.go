package main

import "math"

// 중동·아프리카·남아시아·동남아 견본 건물(견본 조사 mideast_steppe_asia.md).
// 돔은 사원·회관에만 두고, 일상 건물은 문명별 지붕(평지붕 흙, 초록 기와, 납 돔 줄, 토론, 휜 초가)으로 가른다.

// 중동 공용: 평지붕 상자에 문 줄
func meBox(m *Mesh, x0, y0, x1, y1, h float64, mat Mat, c RGB, par int, doors int) {
	m.Begin(1)
	flatBox(m, x0, y0, x1, y1, 0, h, mat, c, par, 0.06, RGB{})
	for i := 0; i < doors; i++ {
		u := x0 + (x1-x0)*(float64(i)+0.5)/float64(doors)
		pointedArch(m, wface{'y', y1}, u, 0, 0.18, h*0.65, darkDoor)
	}
}

// stalls: 문명 천 색 차양 노점 줄
func stallsRow(m *Mesh, xs []float64, y float64, awn, wood RGB, mat Mat) {
	rp := &eaRoofP{form: eaGable, o: 0.05, pitch: 0.4, roof: awn, eave: awn.Scale(0.8), gable: awn, mat: mat}
	for _, x := range xs {
		stall(m, x, y, 0.72, 0.55, rp, wood)
	}
}

func sbMePersia(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	mud, tq, rib, brick := hexc(0xd8c09a), hexc(0x2a8ab0), hexc(0x1a5a7a), hexc(0xb88a5a)
	switch k {
	case BBarracks:
		// 흙벽돌 담 + 이완 문 하나(돔 없음)
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc8b898))
		m.Begin(1)
		wallLoop(m, 0.2, 0.2, 2.8, 2.8, 0.4, 0.1, MatMud, mud, parLip, 0.05, 0, 0, 0, 0, RGB{}, 0)
		meBox(m, 0.35, 0.35, 2.65, 1.1, 0.55, MatMud, mud, parLip, 4)
		m.Begin(2)
		pishtaq(m, wface{'y', 2.8}, 1.5, 0.5, 0.75, brick, darkDoor)
	case BMarket:
		// 캐러밴서라이(리바트): 네모 안뜰 + 4이완 + 피시타크 정문 + 구운 벽돌 무늬
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8b898))
		m.Begin(1)
		for _, b := range [][4]float64{{0.3, 0.3, 3.7, 0.9}, {0.3, 0.9, 0.9, 3.7}, {3.1, 0.9, 3.7, 3.7}, {0.9, 3.1, 1.6, 3.7}, {2.4, 3.1, 3.1, 3.7}} {
			flatBox(m, b[0], b[1], b[2], b[3], 0, 0.6, MatBrick, brick, parLip, 0.05, RGB{})
		}
		for _, f := range []struct {
			f wface
			u float64
		}{{wface{'y', 0.9}, 2.0}, {wface{'x', 0.9}, 2.0}} {
			pishtaq(m, f.f, f.u, 0.5, 0.75, brick.Scale(1.05), darkDoor)
		}
		m.Begin(2)
		pishtaq(m, wface{'y', 3.7}, 2.0, 0.8, 1.05, tq, darkDoor)
		cart(m, 2.0, 2.0)
	case BMonastery:
		// 4이완 금요 모스크: 높은 드럼 위 청록 늑골 돔 + 정문 양옆 원통 쌍미너렛
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc8b898))
		meBox(m, 0.35, 0.35, 2.4, 2.0, 0.62, MatBrick, brick, parLip, 0)
		m.Begin(2)
		domeP(m, 1.35, 1.15, 0.66, 0.5, 0.32, 1, tq, tq.Mix(brick, 0.5), true)
		m.Begin(2)
		pishtaq(m, wface{'y', 2.0}, 1.35, 0.7, 1.0, tq, darkDoor)
		for _, x := range []float64{0.92, 1.78} {
			m.Begin(3)
			minaretRound(m, x, 2.12, 1.55, 0.08, 1, 1, tq, tq, false)
		}
		_ = rib
	case BCastle:
		// 흙벽돌 아르그: 둥근 탑이 줄지은 흙 성벽 + 계단처럼 높아지는 내성
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xc8b898))
		wallLoop(m, 0.2, 0.2, 3.8, 3.8, 0.55, 0.2, MatMud, mud, parSquare, 0.06, 0.32, 0.7, 0.9, 2, RGB{}, 0.6)
		m.Begin(1)
		flatBox(m, 0.9, 0.8, 3.0, 2.8, 0, 0.6, MatMud, mud, parSquare, 0.06, RGB{})
		m.Begin(2)
		flatBox(m, 1.3, 1.1, 2.6, 2.2, 0.6, 0.45, MatMud, mud.Scale(1.04), parSquare, 0.06, RGB{})
		m.Begin(3)
		flatBox(m, 1.7, 1.3, 2.3, 1.9, 1.05, 0.4, MatMud, mud.Scale(1.06), parSquare, 0.06, RGB{})
		windCatcher(m, st, 2.0, 1.7, 1.45, 0.4)
		flagAt(m, 3.6, 0.4, 1.5, pc)
	case BTower:
		// 셀주크 원통 벽돌 탑: 위로 가늘어지고 발코니 1~2단
		m.Begin(1)
		minaretRound(m, 0.5, 0.5, 1.6, 0.17, 2, 1, brick, tq, true)
		flagAt(m, 0.5, 0.5, 1.9, pc)
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc8b898))
		meBox(m, 0.3, 0.3, 2.1, 1.1, 0.5, MatMud, mud, parLip, 2)
		windCatcher(m, st, 0.5, 0.5, 0.5, 0.35)
		forge(m, 1.4, 1.9)
	default:
		return false
	}
	return true
}

func sbMeSaracen(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	stone, dark, wood := hexc(0xe8d6aa), hexc(0x3a3430), hexc(0x6a4a2a)
	ablaq := func(x0, y0, x1, y1, z0, z1 float64) {
		m.SetMat(MatFlat)
		for z := z0 + 0.06; z < z1-0.03; z += 0.12 {
			wface{'y', y1}.quad(m, dark, x0, z, x1, z+0.05, 0.004)
			wface{'x', x1}.quad(m, dark, y0, z, y1, z+0.05, 0.004)
		}
	}
	switch k {
	case BTownCenter:
		// 마드라사·묘 복합체: 무카르나스 정문 + 깎은 돌 돔 + 3단 미너렛
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xd8c8a0))
		meBox(m, 0.4, 0.4, 3.0, 2.6, 0.8, MatCut, stone, parStepped, 0)
		ablaq(0.4, 0.4, 3.0, 2.6, 0, 0.8)
		m.Begin(2)
		pishtaq(m, wface{'y', 2.6}, 1.7, 0.6, 1.0, stone, darkDoor)
		carvedDome(m, 2.4, 1.0, 0.84, 0.42, stone)
		m.Begin(3)
		minaret3(m, 3.3, 2.9, 2.1, 0.13, stone)
		flagAt(m, 3.7, 0.4, 1.4, pc)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xd8c8a0))
		meBox(m, 0.3, 0.3, 2.7, 1.2, 0.6, MatCut, stone, parStepped, 4)
		ablaq(0.3, 0.3, 2.7, 1.2, 0, 0.6)
	case BMarket:
		// 와칼라: 여러 층 안뜰 건물, 1층 가게 아치 줄, 위층 격자창
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xd8c8a0))
		meBox(m, 0.3, 0.3, 3.7, 1.3, 1.0, MatCut, stone, parLip, 0)
		for x := 0.55; x < 3.6; x += 0.45 {
			pointedArch(m, wface{'y', 1.3}, x, 0, 0.28, 0.42, darkDoor)
			m.SetMat(MatPlank)
			wface{'y', 1.3}.box(m, x-0.12, 0.55, x+0.12, 0.85, 0, 0.06, wood, wood)
		}
		stallsRow(m, []float64{0.6, 1.7, 2.8}, 2.4, hexc(0xe0d0a8), wood, MatCloth)
	case BMonastery:
		// 깎은 돌 돔(지그재그 무늬) + 3단 미너렛
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xd8c8a0))
		meBox(m, 0.4, 0.4, 2.2, 2.2, 0.72, MatCut, stone, parStepped, 1)
		ablaq(0.4, 0.4, 2.2, 2.2, 0, 0.72)
		m.Begin(2)
		carvedDome(m, 1.3, 1.3, 0.78, 0.55, stone)
		m.Begin(3)
		minaret3(m, 2.5, 2.5, 2.2, 0.13, stone)
	case BCastle:
		// 알레포 성채: 돌판 글라시스 둔덕 + 해자 위 아치 돌다리 + 높은 네모 문루
		water(m, ringPts(2, 2, 1.95, 1.95, 22)...)
		m.Begin(0)
		m.SetMat(MatCut)
		m.Lathe(2.0, 1.9, 0, 0.75, [][2]float64{{0, 1.75}, {1, 1.25}}, 18, stone.Scale(0.92), true)
		p0 := len(m.Parts)
		wallLoop(m, 1.0, 0.9, 3.0, 2.9, 0.4, 0.14, MatCut, stone, parSquare, 0.06, 0.24, 0.55, 0.9, 0, RGB{}, 0)
		meBox(m, 1.5, 1.4, 2.5, 2.4, 0.5, MatCut, stone, parSquare, 0)
		liftParts(m, p0, 0, 0, 0.75)
		// 문루와 아치 다리
		m.Begin(2)
		flatBox(m, 1.7, 3.0, 2.3, 3.4, 0, 1.25, MatCut, stone, parSquare, 0.08, RGB{})
		ablaq(1.7, 3.0, 2.3, 3.4, 0, 1.25)
		pointedArch(m, wface{'y', 3.4}, 2.0, 0.45, 0.22, 0.5, darkDoor)
		m.SetMat(MatCut)
		m.Box(1.85, 3.4, 0.4, 2.15, 3.95, 0.48, stone, stone)
		for _, y := range []float64{3.6, 3.85} {
			m.Box(1.87, y-0.05, 0, 2.13, y+0.05, 0.4, stone.Scale(0.95), stone)
		}
		flagAt(m, 2.0, 3.2, 1.8, pc)
	case BTower:
		m.Begin(1)
		flatBox(m, 0.22, 0.22, 0.78, 0.78, 0, 1.2, MatCut, stone, parSquare, 0.09, RGB{})
		ablaq(0.22, 0.22, 0.78, 0.78, 0, 1.2)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xd8c8a0))
		meBox(m, 0.3, 0.3, 2.1, 1.1, 0.5, MatCut, stone, parLip, 2)
		ablaq(0.3, 0.3, 2.1, 1.1, 0.25, 0.45)
		forge(m, 1.4, 1.9)
	default:
		return false
	}
	return true
}

// carvedDome: 겉면에 지그재그 무늬를 깎은 돌 돔(맘루크)
func carvedDome(m *Mesh, cx, cy, z, r float64, c RGB) {
	top := domeP(m, cx, cy, z, r, r*0.5, 1, c, c, false)
	_ = top
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	zd := z + r*0.5
	for ring := 0; ring < 3; ring++ {
		t0 := 0.12 + 0.22*float64(ring)
		for i := 0; i < 14; i++ {
			a := float64(i) / 14 * 2 * math.Pi
			rr := r * math.Sqrt(1-t0*t0) * 1.02
			p := v3(cx+math.Cos(a)*rr, cy+math.Sin(a)*rr, zd+t0*r*1.35)
			tg := v3(-math.Sin(a), math.Cos(a), 0).Mul(0.04)
			m.Face(c.Scale(0.75), p.Sub(tg), p.Add(tg), p.Add(v3(0, 0, 0.06)))
		}
	}
}

func sbMeTurk(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	stone, lead := hexc(0xe8e2d2), hexc(0x7a828a)
	switch k {
	case BTownCenter:
		// 쿨리예: 납 돔 줄 + 연필 미너렛
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xd0c8b4))
		meBox(m, 0.4, 0.4, 3.6, 1.4, 0.55, MatCut, stone, parNone, 5)
		domeGrid(m, 0.4, 0.4, 3.6, 1.4, 0.58, 5, 1, 0.26, 3, lead)
		meBox(m, 0.4, 1.8, 2.0, 3.2, 0.7, MatCut, stone, parNone, 1)
		m.Begin(2)
		domeP(m, 1.2, 2.5, 0.72, 0.6, 0.12, 3, lead, stone, false)
		m.Begin(3)
		minaretRound(m, 2.3, 3.2, 2.0, 0.08, 2, 2, stone, lead, false)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BBarracks:
		// 셀주크 한: 부벽 탑 박힌 높은 돌담 + 무카르나스 정문
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xd0c8b4))
		wallLoop(m, 0.2, 0.2, 2.8, 2.8, 0.7, 0.16, MatCut, stone, parNone, 0, 0.18, 0.7, 0.6, 0, RGB{}, 0)
		m.Begin(2)
		pishtaq(m, wface{'y', 2.8}, 1.5, 0.6, 0.95, stone.Scale(1.04), darkDoor)
	case BMarket:
		// 베데스텐: 네모 돌 건물 위 작은 납 돔 2줄
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xd0c8b4))
		meBox(m, 0.6, 0.8, 3.4, 2.4, 0.62, MatCut, stone, parNone, 4)
		domeGrid(m, 0.6, 0.8, 3.4, 2.4, 0.65, 4, 2, 0.28, 3, lead)
		stallsRow(m, []float64{0.6, 1.7, 2.8}, 2.8, hexc(0xa83a2a).Mix(hexc(0xf0ece0), 0.4), hexc(0x6a4a2a), MatCloth)
	case BMonastery:
		// 큰 납 돔 아래 반 돔이 계단처럼 + 모서리 연필 미너렛
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xd0c8b4))
		meBox(m, 0.5, 0.5, 2.3, 2.3, 0.62, MatCut, stone, parNone, 1)
		m.Begin(2)
		for _, p := range [][2]float64{{1.4, 2.05}, {2.05, 1.4}, {1.4, 0.75}, {0.75, 1.4}} {
			domeP(m, p[0], p[1], 0.62, 0.3, 0.06, 3, lead, stone, false)
		}
		m.Begin(3)
		domeP(m, 1.4, 1.4, 0.7, 0.62, 0.22, 3, lead, stone, false)
		m.Begin(3)
		for _, p := range [][2]float64{{2.5, 2.5}, {0.3, 2.5}} {
			minaretRound(m, p[0], p[1], 2.2, 0.07, 2, 2, stone, lead, false)
		}
	case BCastle:
		// 해협 요새: 큰 원통 탑 + 원뿔 지붕 + 성벽
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xd0c8b4))
		wallLoop(m, 0.4, 0.4, 3.6, 3.6, 0.6, 0.18, MatCut, stone, parSquare, 0.07, 0, 0, 0, 0, RGB{}, 0.6)
		for _, p := range [][3]float64{{0.5, 0.5, 0.42}, {3.5, 0.5, 0.36}, {0.5, 3.5, 0.36}, {3.4, 3.4, 0.5}} {
			m.Begin(2)
			m.SetMat(MatCut)
			m.Cylinder(p[0], p[1], 0, 1.1+p[2], p[2], 16, stone)
			m.SetMat(MatTile)
			m.Cone(p[0], p[1], 1.1+p[2], p[2]*1.6, p[2]*1.08, 16, lead)
		}
		flagAt(m, 3.4, 3.4, 2.6, pc)
	case BTower:
		m.Begin(1)
		m.SetMat(MatCut)
		m.Cylinder(0.5, 0.5, 0, 1.2, 0.3, 14, stone)
		slits(m, wface{'y', 0.8}, 0.42, 0.58, 0.7, 0.16, 1)
		m.Begin(2)
		m.SetMat(MatTile)
		m.Cone(0.5, 0.5, 1.2, 0.5, 0.33, 14, lead)
		flagAt(m, 0.5, 0.5, 1.9, pc)
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xd0c8b4))
		meBox(m, 0.3, 0.3, 2.1, 1.1, 0.5, MatCut, stone, parNone, 2)
		m.Begin(2)
		domeP(m, 1.2, 0.7, 0.52, 0.28, 0.03, 3, lead, stone, false)
		forge(m, 1.4, 1.9)
	default:
		return false
	}
	return true
}

func sbMeBerber(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	tabia, green := hexc(0xc08a5a), hexc(0x2a7a4a)
	greenRoof := &eaRoofP{form: eaHip, o: 0.06, pitch: 0.75, roof: green, eave: green.Scale(0.7), ridgeH: 0.025}
	switch k {
	case BTownCenter:
		// 안뜰 건물 + 초록 기와 박공 입구 + 네모 미너렛
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8a880))
		meBox(m, 0.4, 0.4, 3.2, 2.6, 0.7, MatMud, tabia, parSquare, 0)
		m.Begin(2)
		flatBox(m, 1.4, 2.4, 2.2, 2.85, 0, 0.8, MatMud, tabia, parNone, 0, RGB{})
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.06, pitch: 0.8, roof: green, eave: green.Scale(0.7), gable: tabia, ridgeH: 0.02}, 1.4, 2.4, 2.2, 2.85, 0.8)
		pointedArch(m, wface{'y', 2.85}, 1.8, 0, 0.3, 0.6, darkDoor)
		m.Begin(3)
		minaretSquare(m, 3.4, 0.7, 1.7, 0.18, tabia, green)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BBarracks:
		// 다진 흙 카스바 + 네 모서리 네모 탑
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc8a880))
		wallLoop(m, 0.3, 0.3, 2.7, 2.7, 0.62, 0.16, MatMud, tabia, parSquare, 0.06, 0.4, 0.95, 2.4, 0, RGB{}, 0.6)
		meBox(m, 0.6, 0.6, 2.4, 1.4, 0.55, MatMud, tabia, parSquare, 2)
	case BMarket:
		// 푼두크: 큰 문 하나인 2층 안뜰 여관
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8a880))
		m.Begin(1)
		for _, b := range [][4]float64{{0.3, 0.3, 3.7, 0.9}, {0.3, 0.9, 0.9, 3.7}, {3.1, 0.9, 3.7, 3.7}, {0.9, 3.1, 1.7, 3.7}, {2.3, 3.1, 3.1, 3.7}} {
			flatBox(m, b[0], b[1], b[2], b[3], 0, 0.85, MatMud, tabia, parSquare, 0.05, RGB{})
		}
		m.Begin(2)
		flatBox(m, 1.7, 3.15, 2.3, 3.7, 0, 1.0, MatMud, tabia, parSquare, 0.06, RGB{})
		pointedArch(m, wface{'y', 3.7}, 2.0, 0, 0.36, 0.7, darkDoor)
		cart(m, 2.0, 2.0)
	case BMonastery:
		// 칸마다 초록 피라미드 지붕 + 네모 미너렛(꼭대기 구슬)
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc8a880))
		m.Begin(1)
		flatBox(m, 0.3, 0.3, 2.2, 2.2, 0, 0.55, MatMud, tabia, parNone, 0, RGB{})
		m.Begin(2)
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				x, y := 0.3+float64(i)*0.633, 0.3+float64(j)*0.633
				eaRoof(m, greenRoof, x+0.02, y+0.02, x+0.61, y+0.61, 0.55)
			}
		}
		m.Begin(3)
		minaretSquare(m, 2.5, 2.5, 1.9, 0.2, tabia, green)
	case BCastle:
		// 타비아 성벽 + 네모 탑 + 톱니 흉벽 + 말굽 아치 큰 문(바브)
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xc8a880))
		wallLoop(m, 0.25, 0.25, 3.75, 3.75, 0.7, 0.2, MatMud, tabia, parSquare, 0.07, 0.36, 0.95, 0.85, 0, RGB{}, 0.6)
		m.Begin(2)
		for _, s := range []float64{-1, 1} {
			flatBox(m, 2.0+s*0.48-0.2, 3.55, 2.0+s*0.48+0.2, 3.95, 0, 1.05, MatMud, tabia, parSquare, 0.07, RGB{})
		}
		flatBox(m, 1.72, 3.6, 2.28, 3.9, 0, 0.95, MatMud, tabia, parSquare, 0.07, RGB{})
		archDoor(m, wface{'y', 3.9}, 2.0, 0.34, 0.66)
		meBox(m, 1.2, 1.2, 2.8, 2.6, 0.6, MatMud, tabia, parSquare, 0)
		m.Begin(3)
		minaretSquare(m, 2.6, 1.4, 1.3, 0.13, tabia, green)
		flagAt(m, 0.5, 0.5, 1.5, pc)
	case BTower:
		m.Begin(1)
		flatBox(m, 0.22, 0.22, 0.78, 0.78, 0, 1.2, MatMud, tabia, parSquare, 0.1, RGB{})
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc8a880))
		meBox(m, 0.3, 0.3, 2.1, 1.1, 0.5, MatMud, tabia, parSquare, 2)
		forge(m, 1.4, 1.9)
	default:
		return false
	}
	return true
}

func sbAfEthiopia(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	stone, beam, thatch, gold := hexc(0xc8b898), hexc(0x4a2e1a), hexc(0xb89a52), hexc(0xd8b040)
	aksum := func(x0, y0, x1, y1, h float64) {
		m.Begin(1)
		flatBox(m, x0, y0, x1, y1, 0, h, MatStone, stone, parSquare, 0.06, RGB{})
		// 들어간 나무 들보 켜와 튀어나온 회칠 돌 켜, 원숭이 머리 들보 끝
		m.SetMat(MatFlat)
		for z := 0.15; z < h-0.05; z += 0.18 {
			wface{'y', y1}.quad(m, beam, x0, z, x1, z+0.035, 0.004)
			wface{'x', x1}.quad(m, beam, y0, z, y1, z+0.035, 0.004)
			for u := x0 + 0.1; u < x1; u += 0.2 {
				wface{'y', y1}.box(m, u-0.02, z, u+0.02, z+0.035, 0, 0.03, beam, beam)
			}
		}
	}
	switch k {
	case BTownCenter:
		// 악숨식 띠벽 네모 건물 + 흉벽 평지붕(돔 없음)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb8a888))
		m.Begin(1)
		steps(m, 0.4, 0.4, 3.6, 3.0, 3, 0.07, 0.08, stone.Scale(0.9))
		p0 := len(m.Parts)
		aksum(0.8, 0.8, 3.2, 2.6, 0.95)
		liftParts(m, p0, 0, 0, 0.21)
		door(m, wface{'y', 2.6}, 2.0, 0.3, 0.21, 0.45)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8a888))
		aksum(0.3, 0.3, 2.7, 1.2, 0.6)
	case BMarket:
		// 열린 장터 + 초가 차양
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb8a888))
		th := &eaRoofP{form: eaHip, o: 0.06, pitch: 0.6, roof: thatch, eave: thatch.Scale(0.8), ridgeH: 0.02, mat: MatThatch}
		for _, p := range [][2]float64{{0.6, 0.6}, {2.2, 0.6}, {0.6, 2.2}, {2.2, 2.2}} {
			stall(m, p[0], p[1], 0.9, 0.7, th, hexc(0x5a3a22))
		}
	case BMonastery:
		// 원형 교회: 원뿔 초가 + 꼭대기 금속 십자가 + 둘레 회랑
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8a888))
		m.Begin(1)
		m.SetMat(MatStone)
		m.Cylinder(1.5, 1.5, 0, 0.12, 1.25, 18, stone.Scale(0.9))
		m.SetMat(MatPlaster)
		m.Cylinder(1.5, 1.5, 0.12, 0.7, 0.75, 18, hexc(0xe8e0cc))
		colRing(m, 1.5, 1.5, 1.08, 0.12, 0.5, 14, colPost, hexc(0x6a4a2a))
		m.Begin(2)
		m.SetMat(MatThatch)
		m.Lathe(1.5, 1.5, 0.6, 0.35, [][2]float64{{0, 1.3}, {1, 0.78}}, 18, thatch, false)
		m.Cone(1.5, 1.5, 0.82, 0.75, 0.82, 18, thatch)
		m.SetMat(MatMetal)
		m.Rod(v3(1.5, 1.5, 1.55), v3(1.5, 1.5, 1.9), 0.012, 0.012, 4, gold)
		m.Rod(v3(1.5, 1.42, 1.8), v3(1.5, 1.58, 1.8), 0.01, 0.01, 4, gold)
		m.Rod(v3(1.42, 1.5, 1.8), v3(1.58, 1.5, 1.8), 0.01, 0.01, 4, gold)
	case BCastle:
		// 암바: 평평한 꼭대기 바위산 + 위의 돌담과 교회
		m.Begin(0)
		m.SetMat(MatRock)
		m.Lathe(2.0, 2.0, 0, 0.85, [][2]float64{{0, 1.9}, {0.2, 1.75}, {0.8, 1.55}, {1, 1.45}}, 9, hexc(0x8a7a62), true)
		p0 := len(m.Parts)
		m.Begin(1)
		pts := ringPts(2, 2, 1.35, 1.35, 12)
		for i := 0; i < len(pts); i++ {
			eaCityWall(m, 1, pts[(i+1)%len(pts)], pts[i], 0.35, 0.14, hexc(0x6a6258), hexc(0x6a6258))
		}
		aksum(1.4, 1.4, 2.6, 2.4, 0.6)
		liftParts(m, p0, 0, 0, 0.85)
		flagAt(m, 2.0, 1.9, 2.2, pc)
	case BTower:
		m.Begin(1)
		m.SetMat(MatStone)
		m.Cylinder(0.5, 0.5, 0, 1.05, 0.32, 14, hexc(0x8a8070))
		m.Cylinder(0.5, 0.5, 1.05, 0.08, 0.34, 14, hexc(0x8a8070))
		flagAt(m, 0.5, 0.5, 1.5, pc)
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8a888))
		roundHouse(m, st, 1.0, 1.0, 0.55, 0.45, MatMud, hexc(0x9a7a5a))
		forge(m, 2.0, 2.0)
	default:
		return false
	}
	return true
}

func sbAfMali(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	mud, toron, mat := hexc(0xb07a4a), hexc(0x5a3a22), hexc(0xb89a5a)
	toronWall := func(x0, y0, x1, y1, z float64) {
		m.SetMat(MatPlank)
		for x := x0 + 0.15; x < x1; x += 0.3 {
			m.Rod(v3(x, y1, z), v3(x, y1+0.1, z), 0.012, 0.012, 4, toron)
		}
		for y := y0 + 0.15; y < y1; y += 0.3 {
			m.Rod(v3(x1, y, z), v3(x1+0.1, y, z), 0.012, 0.012, 4, toron)
		}
	}
	pinnacles := func(x0, y0, x1, y1, z float64) {
		m.SetMat(MatMud)
		for x := x0 + 0.1; x < x1; x += 0.3 {
			m.Box(x-0.06, y1-0.1, z-0.6, x+0.06, y1+0.03, z+0.1, mud, mud)
			m.Cone(x, y1-0.04, z+0.1, 0.12, 0.05, 6, mud)
		}
	}
	switch k {
	case BTownCenter:
		// 2층 흙 평지붕 집: 정면 벽기둥 줄과 뾰족 돌기 + 토론
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc09a70))
		m.Begin(1)
		flatBox(m, 0.5, 0.5, 3.5, 2.6, 0, 1.0, MatMud, mud, parLip, 0.06, RGB{})
		pinnacles(0.5, 0.5, 3.5, 2.6, 1.05)
		toronWall(0.5, 0.5, 3.5, 2.6, 0.5)
		door(m, wface{'y', 2.63}, 2.0, 0.28, 0, 0.45)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc09a70))
		m.Begin(1)
		wallLoop(m, 0.2, 0.2, 2.8, 2.8, 0.42, 0.12, MatMud, mud, parLip, 0.04, 0, 0, 0, 0, RGB{}, 0.6)
		flatBox(m, 0.35, 0.35, 2.65, 1.1, 0, 0.6, MatMud, mud, parLip, 0.05, RGB{})
		toronWall(0.35, 0.35, 2.65, 1.1, 0.35)
	case BMarket:
		// 열린 마당 + 거적 차양
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc09a70))
		mt := &eaRoofP{form: eaGable, o: 0.05, pitch: 0.25, roof: mat, eave: mat.Scale(0.8), gable: mat, mat: MatThatch}
		for _, p := range [][2]float64{{0.5, 0.6}, {1.7, 0.6}, {2.9, 0.6}, {1.1, 2.2}, {2.3, 2.2}} {
			stall(m, p[0], p[1], 0.75, 0.6, mt, toron)
		}
	case BCastle:
		// 왕궁 알현실 + 흙 담장(돔 없음) + 토론
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xc09a70))
		wallLoop(m, 0.25, 0.25, 3.75, 3.75, 0.62, 0.22, MatMud, mud, parLip, 0.05, 0.36, 0.85, 0.85, 0, RGB{}, 0.6)
		m.Begin(1)
		flatBox(m, 1.0, 1.0, 3.0, 2.6, 0, 1.0, MatMud, mud, parLip, 0.06, RGB{})
		pinnacles(1.0, 1.0, 3.0, 2.6, 1.05)
		toronWall(1.0, 1.0, 3.0, 2.6, 0.5)
		flagAt(m, 3.5, 0.5, 1.5, pc)
	case BTower:
		// 위로 좁아지는 흙탑 + 토론 + 꼭대기 뾰족 돌기
		m.Begin(1)
		m.SetMat(MatMud)
		m.Frustum(0.5, 0.5, 0, 1.2, 0.36, 0.22, 4, mud)
		for _, z := range []float64{0.35, 0.7} {
			m.SetMat(MatPlank)
			m.Rod(v3(0.5, 0.82-z*0.12, z), v3(0.5, 0.94-z*0.12, z), 0.012, 0.012, 4, toron)
			m.Rod(v3(0.82-z*0.12, 0.5, z), v3(0.94-z*0.12, 0.5, z), 0.012, 0.012, 4, toron)
		}
		m.SetMat(MatMud)
		m.Cone(0.5, 0.5, 1.2, 0.22, 0.12, 6, mud)
		flagAt(m, 0.5, 0.5, 1.7, pc)
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc09a70))
		roundHut(m, st, 1.0, 1.0, 0.5, 0.42)
		forge(m, 2.0, 2.0)
	default:
		return false
	}
	return true
}

// ---- 남아시아 ----
func sbSaHind(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	red, marble, rubble := hexc(0xb8604a), hexc(0xf2eee4), hexc(0x8a847a)
	switch k {
	case BTownCenter:
		// 기운 벽 붉은 사암 네모 건물 + 대리석 띠 + 흰 돔
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8a890))
		m.Begin(1)
		batterBox(m, 0.5, 0.5, 3.5, 2.8, 0, 0.9, 0.12, red)
		m.SetMat(MatMarble)
		band(m, marble, 0.6, 0.6, 3.4, 2.7, 0.55, 0.62, 0.012)
		pointedArch(m, wface{'y', 2.69}, 2.0, 0, 0.36, 0.62, darkDoor)
		m.Begin(2)
		domeP(m, 2.0, 1.65, 0.9, 0.62, 0.15, 0, marble, red, false)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc8a890))
		m.Begin(1)
		batterBox(m, 0.3, 0.3, 2.7, 1.2, 0, 0.6, 0.08, red)
		parapet(m, parSquare, v3(0.38, 1.12, 0), v3(2.62, 1.12, 0), 0.6, 0.07, red, RGB{})
		for x := 0.6; x < 2.6; x += 0.5 {
			pointedArch(m, wface{'y', 1.15}, x, 0, 0.16, 0.38, darkDoor)
		}
	case BMarket:
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8a890))
		meBox(m, 0.3, 0.3, 3.7, 1.0, 0.55, MatCut, red, parLip, 7)
		stallsRow(m, []float64{0.6, 1.7, 2.8}, 2.2, hexc(0xd8a830).Mix(hexc(0xf0ece0), 0.3), hexc(0x6a4a2a), MatCloth)
	case BMonastery:
		// 흰 돔 + 홈 파인 붉은 사암 원통 탑(발코니 여러 단, 위층 대리석)
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc8a890))
		meBox(m, 0.4, 0.4, 2.0, 2.2, 0.65, MatCut, red, parLip, 1)
		m.Begin(2)
		domeP(m, 1.2, 1.3, 0.68, 0.55, 0.12, 0, marble, red, false)
		m.Begin(3)
		minaretRound(m, 2.45, 2.45, 2.4, 0.16, 3, 1, red, marble, true)
	case BCastle:
		// 투글루카바드: 비스듬한 막돌 성벽 + 둥근 보루 + 톱니 흉벽(차트리 없음)
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb8a890))
		m.Begin(1)
		for _, s := range [][4]float64{{0.25, 0.25, 3.75, 0.55}, {0.25, 0.25, 0.55, 3.75}, {3.45, 0.25, 3.75, 3.75}, {0.25, 3.45, 1.65, 3.75}, {2.35, 3.45, 3.75, 3.75}} {
			batterBox(m, s[0], s[1], s[2], s[3], 0, 0.8, 0.08, rubble)
		}
		for _, p := range [][2]float64{{0.4, 0.4}, {3.6, 0.4}, {0.4, 3.6}, {3.6, 3.6}, {2.0, 0.4}, {0.4, 2.0}, {3.6, 2.0}, {1.5, 3.6}, {2.5, 3.6}} {
			m.SetMat(MatStone)
			m.Frustum(p[0], p[1], 0, 0.95, 0.32, 0.24, 14, rubble)
			m.Cylinder(p[0], p[1], 0.95, 0.08, 0.26, 14, rubble.Scale(1.05))
		}
		m.Begin(1)
		batterBox(m, 1.2, 1.2, 2.8, 2.6, 0, 0.8, 0.1, red)
		flagAt(m, 2.0, 1.9, 1.4, pc)
	case BTower:
		// 위로 좁아지는 둥근 보루탑
		m.Begin(1)
		m.SetMat(MatStone)
		m.Frustum(0.5, 0.5, 0, 1.1, 0.38, 0.27, 14, rubble)
		m.Cylinder(0.5, 0.5, 1.1, 0.1, 0.3, 14, rubble.Scale(1.05))
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc8a890))
		meBox(m, 0.3, 0.3, 2.1, 1.1, 0.5, MatCut, red, parLip, 2)
		forge(m, 1.4, 1.9)
	case BHouse:
		m.Begin(1)
		flatBox(m, 0.4, 0.4, 1.6, 1.6, 0, 0.5, MatMud, hexc(0xc8906a), parLip, 0.05, RGB{})
		door(m, wface{'y', 1.6}, 1.0, 0.18, 0, 0.34)
	default:
		return false
	}
	return true
}

func sbSaBengal(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	terra, thatch, bamboo := hexc(0xc87a54), hexc(0xc8a868), hexc(0xa89060)
	curved := func(x0, y0, x1, y1, z, h float64, c RGB, mat Mat) {
		m.SetMat(mat)
		saddleRoof(m, x0, y0, x1, y1, z, h, 0.1, 0.32, c, terra)
	}
	switch k {
	case BTownCenter:
		// 휜 처마 벽돌 네모 건물 + 모서리 탑 넷 + 북 없는 낮은 돔
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc0a088))
		m.Begin(1)
		flatBox(m, 0.6, 0.6, 3.4, 3.0, 0, 0.75, MatBrick, terra, parNone, 0, RGB{})
		bengalCornice(m, 0.6, 0.6, 3.4, 3.0, 0.75, terra)
		for _, p := range [][2]float64{{0.6, 0.6}, {3.4, 0.6}, {0.6, 3.0}, {3.4, 3.0}} {
			m.SetMat(MatBrick)
			m.Prism(p[0], p[1], 0, 0.95, 0.14, 8, terra.Scale(0.95))
			domeP(m, p[0], p[1], 0.95, 0.12, 0, 0, terra, terra, false)
		}
		pointedArch(m, wface{'y', 3.0}, 2.0, 0, 0.36, 0.6, darkDoor)
		m.Begin(2)
		domeP(m, 2.0, 1.8, 0.8, 0.9, 0, 3, terra.Scale(0.95), terra, false)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BHouse:
		// 대나무·흙벽 + 활꼴로 휜 도찰라 초가
		m.Begin(1)
		m.SetMat(MatMud)
		m.Box(0.4, 0.55, 0, 1.6, 1.45, 0.42, hexc(0xc8a880), hexc(0xc8a880))
		door(m, wface{'y', 1.45}, 1.0, 0.18, 0, 0.3)
		m.Begin(2)
		curved(0.4, 0.55, 1.6, 1.45, 0.42, 0.42, thatch, MatThatch)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc0a088))
		m.Begin(1)
		flatBox(m, 0.3, 0.3, 2.7, 1.2, 0, 0.6, MatBrick, terra, parNone, 0, RGB{})
		bengalCornice(m, 0.3, 0.3, 2.7, 1.2, 0.6, terra)
		for x := 0.6; x < 2.6; x += 0.5 {
			pointedArch(m, wface{'y', 1.2}, x, 0, 0.16, 0.36, darkDoor)
		}
	case BMarket:
		// 휜 초가 지붕 노점 줄
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc0a088))
		for _, x := range []float64{0.4, 1.6, 2.8} {
			for _, y := range []float64{0.6, 2.2} {
				m.Begin(1)
				m.SetMat(MatPlank)
				for _, d := range [][2]float64{{0, 0}, {0.8, 0}, {0, 0.6}, {0.8, 0.6}} {
					m.Rod(v3(x+d[0], y+d[1], 0), v3(x+d[0], y+d[1], 0.34), 0.015, 0.015, 4, bamboo)
				}
				goods(m, x+0.4, y+0.3)
				m.Begin(2)
				curved(x, y, x+0.8, y+0.6, 0.34, 0.25, thatch, MatThatch)
			}
		}
	case BMonastery:
		// 작은 돔 바둑판(3×5) + 휜 처마 + 모서리 탑, 연필 미너렛 없음
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc0a088))
		m.Begin(1)
		flatBox(m, 0.3, 0.4, 2.7, 2.2, 0, 0.62, MatBrick, terra, parNone, 0, RGB{})
		bengalCornice(m, 0.3, 0.4, 2.7, 2.2, 0.62, terra)
		for x := 0.7; x < 2.6; x += 0.5 {
			pointedArch(m, wface{'y', 2.2}, x, 0, 0.16, 0.4, darkDoor)
		}
		m.Begin(2)
		domeGrid(m, 0.3, 0.4, 2.7, 2.2, 0.66, 5, 3, 0.2, 0, terra.Scale(0.95))
		for _, p := range [][2]float64{{0.3, 0.4}, {2.7, 0.4}, {0.3, 2.2}, {2.7, 2.2}} {
			m.SetMat(MatBrick)
			m.Prism(p[0], p[1], 0, 0.85, 0.12, 8, terra.Scale(0.92))
			domeP(m, p[0], p[1], 0.85, 0.1, 0, 0, terra, terra, false)
		}
	case BCastle:
		// 벽돌 성문(다킬 다르와자) + 모서리 다각 탑 + 흙 둑 성벽
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb0a080))
		m.Begin(1)
		earthBank(m, []V3{v3(0.3, 0.3, 0), v3(0.3, 3.7, 0), v3(1.4, 3.7, 0)}, 0.5, 0.5, hexc(0x8a7a50), false)
		earthBank(m, []V3{v3(2.6, 3.7, 0), v3(3.7, 3.7, 0), v3(3.7, 0.3, 0), v3(0.3, 0.3, 0)}, 0.5, 0.5, hexc(0x8a7a50), false)
		m.Begin(2)
		flatBox(m, 1.4, 3.4, 2.6, 3.9, 0, 1.0, MatBrick, terra, parNone, 0, RGB{})
		bengalCornice(m, 1.4, 3.4, 2.6, 3.9, 1.0, terra)
		pointedArch(m, wface{'y', 3.9}, 2.0, 0, 0.4, 0.75, darkDoor)
		for _, x := range []float64{1.4, 2.6} {
			m.SetMat(MatBrick)
			m.Prism(x, 3.9, 0, 1.3, 0.16, 12, terra.Scale(0.95))
			m.Cylinder(x, 3.9, 1.3, 0.06, 0.18, 12, terra)
		}
		m.Begin(1)
		flatBox(m, 1.2, 1.2, 2.8, 2.6, 0, 0.7, MatBrick, terra, parNone, 0, RGB{})
		bengalCornice(m, 1.2, 1.2, 2.8, 2.6, 0.7, terra)
		flagAt(m, 2.0, 1.9, 1.4, pc)
	case BTower:
		// 층마다 띠를 두른 다층 벽돌 탑(피로즈 미나르)
		m.Begin(1)
		minaretRound(m, 0.5, 0.5, 1.6, 0.2, 3, 1, terra, terra, true)
		flagAt(m, 0.5, 0.5, 1.9, pc)
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc0a088))
		m.Begin(1)
		m.SetMat(MatMud)
		m.Box(0.4, 0.4, 0, 1.9, 1.2, 0.4, hexc(0xc8a880), hexc(0xc8a880))
		m.Begin(2)
		curved(0.4, 0.4, 1.9, 1.2, 0.4, 0.38, thatch, MatThatch)
		forge(m, 1.4, 1.9)
	default:
		return false
	}
	return true
}

// bengalCornice: 가운데가 처지고 모서리가 올라가는 휜 처마 띠(벵골)
func bengalCornice(m *Mesh, x0, y0, x1, y1, z float64, c RGB) {
	old := m.SetMat(MatBrick)
	defer m.SetMat(old)
	defer m.primBegin().primEnd()
	sag := 0.1
	n := 8
	for _, f := range []struct {
		a, b V3
		out  V3
	}{{v3(x0, y1, 0), v3(x1, y1, 0), v3(0, 1, 0)}, {v3(x1, y1, 0), v3(x1, y0, 0), v3(1, 0, 0)}} {
		for i := 0; i < n; i++ {
			t0, t1 := float64(i)/float64(n), float64(i+1)/float64(n)
			z0 := z - sag*math.Sin(math.Pi*t0)
			z1 := z - sag*math.Sin(math.Pi*t1)
			p0, p1 := lerp3(f.a, f.b, t0), lerp3(f.a, f.b, t1)
			o := f.out.Mul(0.06)
			m.Face(c.Scale(1.05), p0.Add(v3(0, 0, z0)), p1.Add(v3(0, 0, z1)), p1.Add(o).Add(v3(0, 0, z1-0.02)), p0.Add(o).Add(v3(0, 0, z0-0.02)))
			m.Face(c.Scale(0.8), p0.Add(o).Add(v3(0, 0, z0-0.02)), p1.Add(o).Add(v3(0, 0, z1-0.02)), p1.Add(o).Add(v3(0, 0, z1-0.07)), p0.Add(o).Add(v3(0, 0, z0-0.07)))
		}
	}
}

func sbSaDravid(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	granite, plaster := hexc(0xb8a890), hexc(0xf0ece0)
	mandapa := func(x0, y0, x1, y1, h float64) {
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(x0-0.06, y0-0.06, 0, x1+0.06, y1+0.06, 0.12, granite.Scale(0.95), granite)
		for x := x0; x <= x1+1e-6; x += (x1 - x0) / math.Max(2, math.Round((x1-x0)/0.3)) {
			for y := y0; y <= y1+1e-6; y += (y1 - y0) / math.Max(1, math.Round((y1-y0)/0.3)) {
				m.Box(x-0.035, y-0.035, 0.12, x+0.035, y+0.035, 0.12+h, granite, granite)
			}
		}
		m.Box(x0-0.08, y0-0.08, 0.12+h, x1+0.08, y1+0.08, 0.17+h, granite.Scale(1.04), granite)
	}
	switch k {
	case BTownCenter:
		// 화강암 기둥 만다파(평평한 돌 지붕) + 작은 고푸람 문
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc0b498))
		mandapa(0.4, 0.4, 3.0, 2.4, 0.55)
		m.Begin(2)
		gopuram(m, st, 3.2, 2.0, 0, 0.8, 0.5, 1.3)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BHouse:
		m.Begin(1)
		flatBox(m, 0.4, 0.4, 1.6, 1.6, 0, 0.5, MatMud, hexc(0xc8a880), parLip, 0.05, RGB{})
		door(m, wface{'y', 1.6}, 1.0, 0.18, 0, 0.34)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc0b498))
		wallLoop(m, 0.15, 0.15, 2.85, 2.85, 0.4, 0.12, MatCut, granite, parLip, 0.04, 0, 0, 0, 0, RGB{}, 0.6)
		mandapa(0.5, 0.5, 2.5, 1.2, 0.4)
	case BMarket:
		// 함피 바자르: 길 양쪽 돌기둥 만다파 줄
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc0b498))
		mandapa(0.4, 0.4, 3.6, 1.1, 0.42)
		mandapa(0.4, 2.7, 3.6, 3.4, 0.42)
		goods(m, 1.4, 1.9)
		goods(m, 2.6, 2.0)
	case BMonastery:
		// 계단 피라미드 비마나 + 고푸람
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc0b498))
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.4, 0.4, 0, 1.8, 1.8, 0.5, granite, granite)
		for i := 0; i < 5; i++ {
			f := 0.12 * float64(i)
			m.Box(0.45+f, 0.45+f, 0.5+float64(i)*0.2, 1.75-f, 1.75-f, 0.7+float64(i)*0.2, granite.Mix(plaster, 0.2*float64(i%2)), granite)
		}
		m.Lathe(1.1, 1.1, 1.5, 0.3, [][2]float64{{0, 0.2}, {0.5, 0.24}, {1, 0.02}}, 8, granite, false)
		m.Begin(2)
		gopuram(m, st, 2.3, 2.0, 0, 0.8, 0.5, 1.5)
	case BCastle:
		// 비자야나가르 성벽: 큰 화강암 덩어리 마른 쌓기 + 굽은 문
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb8a890))
		m.Begin(1)
		for _, s := range [][4]float64{{0.3, 0.3, 0.3, 3.7}, {0.3, 3.7, 1.5, 3.7}, {2.5, 3.7, 3.7, 3.7}, {3.7, 3.7, 3.7, 0.3}, {3.7, 0.3, 0.3, 0.3}} {
			graniteWall(m, v3(s[0], s[1], 0), v3(s[2], s[3], 0), 0.75, 0.3, hexc(0x9a8a78))
		}
		// 굽은 문: 문 앞에 엇갈린 담
		graniteWall(m, v3(1.3, 3.95, 0), v3(2.4, 3.95, 0), 0.6, 0.22, hexc(0x9a8a78))
		mandapa(1.2, 1.2, 2.8, 2.4, 0.5)
		flagAt(m, 3.5, 0.5, 1.5, pc)
	case BTower:
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.22, 0.22, 0, 0.78, 0.78, 0.9, granite, granite)
		for i := 0; i < 3; i++ {
			f := 0.06 * float64(i)
			m.Box(0.25+f, 0.25+f, 0.9+float64(i)*0.12, 0.75-f, 0.75-f, 1.02+float64(i)*0.12, granite, granite)
		}
		m.Lathe(0.5, 0.5, 1.26, 0.2, [][2]float64{{0, 0.12}, {0.5, 0.14}, {1, 0.01}}, 8, granite, false)
		flagAt(m, 0.5, 0.5, 1.7, pc)
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc0b498))
		m.Begin(1)
		flatBox(m, 0.3, 0.3, 2.1, 1.1, 0, 0.5, MatCut, granite, parLip, 0.04, RGB{})
		forge(m, 1.4, 1.9)
	default:
		return false
	}
	return true
}

// graniteWall: 큰 화강암 덩어리를 마른 쌓기 한 벽(줄눈 엇갈림)
func graniteWall(m *Mesh, a, b V3, h, t float64, c RGB) {
	eaCityWall(m, 3, a, b, h, t, c, c)
	d := b.Sub(a)
	l := d.Len()
	nrm := v3(-d.Y, d.X, 0).Norm()
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	for row := 0; row < 4; row++ {
		z := h * float64(row) / 4
		off := nrm.Mul(t/2 + 0.004)
		m.Face(c.Scale(0.75), a.Add(off).Add(v3(0, 0, z)), b.Add(off).Add(v3(0, 0, z)), b.Add(off).Add(v3(0, 0, z+0.008)), a.Add(off).Add(v3(0, 0, z+0.008)))
		for u := 0.15 + 0.12*float64(row%2); u < l; u += 0.3 {
			p := lerp3(a, b, u/l).Add(off)
			m.Face(c.Scale(0.75), p.Add(v3(0, 0, z)), p.Add(d.Norm().Mul(0.008)).Add(v3(0, 0, z)), p.Add(d.Norm().Mul(0.008)).Add(v3(0, 0, z+h/4)), p.Add(v3(0, 0, z+h/4)))
		}
	}
}

func sbSaGurjara(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	return rajputBuilding(m, k, st, pc, true)
}
func rajputBuilding(m *Mesh, k BKind, st *ArtStyle, pc RGB, victory bool) bool {
	sand, marble := hexc(0xd8b890), hexc(0xf0ece0)
	switch k {
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xd0b898))
		meBox(m, 0.3, 0.3, 2.7, 1.2, 0.55, MatCut, sand, parLip, 4)
		chhatri(m, st, 0.6, 0.6, 0.6, 0.18)
		chhatri(m, st, 2.4, 0.6, 0.6, 0.18)
	case BMarket:
		// 계단 우물 옆 장터 + 토라나 문
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xd0b898))
		m.Begin(0)
		m.SetMat(MatCut)
		for i := 0; i < 4; i++ {
			f := float64(i) * 0.16
			m.Box(0.6+f, 0.6+f, -0.002*float64(i), 2.0-f, 2.0-f, 0.012, sand.Scale(1-0.08*float64(i)), sand.Scale(1-0.08*float64(i)))
		}
		water(m, v3(1.08, 1.08, 0), v3(1.52, 1.08, 0), v3(1.52, 1.52, 0), v3(1.08, 1.52, 0))
		torana(m, 3.3, 1.3, 0.8, sand)
		stallsRow(m, []float64{0.6, 1.8, 2.8}, 2.6, hexc(0xa8583a).Mix(hexc(0xf0ece0), 0.35), hexc(0x6a4a2a), MatCloth)
	case BCastle:
		// 라지푸트 산성: 능선 따라 긴 성벽 + 반원 보루 + 9층 승전탑(금빛 돔 없음)
		m.Begin(0)
		m.SetMat(MatRock)
		m.Box(0.2, 0.9, 0, 3.8, 3.1, 0.35, hexc(0x9a8a70), hexc(0x8a8a5a))
		p0 := len(m.Parts)
		m.Begin(1)
		pts := []V3{v3(0.3, 1.0, 0), v3(0.3, 3.0, 0), v3(3.7, 3.0, 0), v3(3.7, 1.0, 0)}
		for i := 0; i < 4; i++ {
			towerWall(m, pts[i], pts[(i+1)%4], 0.55, 0.16, MatCut, sand, parSquare, 0.06, 0.34, 0.6, 0.7, 1, RGB{})
		}
		meBox(m, 0.8, 1.4, 2.0, 2.6, 0.6, MatCut, sand, parLip, 2)
		chhatri(m, st, 1.1, 1.7, 0.6, 0.16)
		liftParts(m, p0, 0, 0, 0.35)
		m.Begin(2)
		if victory {
			victoryTower(m, 2.9, 2.0, 0.35, 9, sand, marble)
		} else {
			m.SetMat(MatCut)
			m.Box(2.41, 1.44, .35, 3.25, 2.58, .85, sand, sand)
			m.Crenel(2.41, 1.44, 3.25, 2.58, .85, .066, sand)
		}
		flagAt(m, 0.5, 2.0, 1.6, pc)
	case BTower:
		victoryTower(m, 0.5, 0.5, 0, 5, sand, marble)
		flagAt(m, 0.5, 0.5, 1.9, pc)
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xd0b898))
		meBox(m, 0.3, 0.3, 2.1, 1.1, 0.5, MatCut, sand, parLip, 2)
		forge(m, 1.4, 1.9)
	default:
		return false
	}
	return true
}

// victoryTower: 층마다 발코니를 단 네모 승전탑(비자이 스탐바)
func victoryTower(m *Mesh, cx, cy, z0 float64, n int, c, top RGB) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	z := z0
	for i := 0; i < n; i++ {
		r := 0.22 - 0.006*float64(i)
		m.Box(cx-r, cy-r, z, cx+r, cy+r, z+0.16, c, c)
		m.Box(cx-r-0.04, cy-r-0.04, z+0.13, cx+r+0.04, cy+r+0.04, z+0.16, c.Scale(1.08), c.Scale(1.08))
		z += 0.16
	}
	chhatriLike(m, cx, cy, z, 0.2, top)
}

func chhatriLike(m *Mesh, cx, cy, z, r float64, c RGB) {
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Rod(v3(cx+d[0]*r*0.7, cy+d[1]*r*0.7, z), v3(cx+d[0]*r*0.7, cy+d[1]*r*0.7, z+r*0.9), 0.015, 0.015, 4, c)
	}
	domeP(m, cx, cy, z+r*0.9, r*0.85, 0, 0, c, c, false)
}

// ---- 동남아 ----
func sbSeBurma(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	teak, white, gold, brick, thatch := hexc(0x6a4a30), hexc(0xf0ece0), hexc(0xd8b040), hexc(0xa8583a), hexc(0xb8a070)
	switch k {
	case BHouse:
		// 대나무·티크 고상 가옥 + 단순 맞배 초가
		stiltHut(m, 0.4, 0.5, 1.6, 1.5, teak, thatch)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8a088))
		meBox(m, 0.3, 0.3, 2.7, 1.2, 0.5, MatBrick, brick, parNone, 4)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.08, pitch: 0.5, roof: teak.Scale(0.8), eave: teak, gable: brick, ridgeH: 0.02, mat: MatSlate}, 0.3, 0.3, 2.7, 1.2, 0.5)
	case BMarket:
		// 고상 목조 회랑
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb8a088))
		stiltHut(m, 0.4, 0.4, 3.6, 1.1, teak, thatch)
		stallsRow(m, []float64{0.6, 1.8, 2.8}, 2.4, hexc(0xd8b040).Mix(hexc(0xf0ece0), 0.4), teak, MatCloth)
	case BMonastery:
		// 흰 회반죽 사원 몸통 + 금 시카라 + 곁에 금 종 모양 스투파
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc8b8a0))
		m.Begin(1)
		for i := 0; i < 3; i++ {
			f := float64(i) * 0.15
			m.SetMat(MatPlaster)
			m.Box(0.4+f, 0.4+f, float64(i)*0.3, 1.9-f, 1.9-f, float64(i+1)*0.3, white, white)
		}
		pointedArch(m, wface{'y', 1.9}, 1.15, 0, 0.24, 0.26, darkDoor)
		m.Begin(2)
		m.SetMat(MatMetal)
		m.Lathe(1.15, 1.15, 0.9, 0.85, [][2]float64{{0, 0.38}, {0.3, 0.34}, {0.6, 0.2}, {0.85, 0.08}, {1, 0.01}}, 10, gold, false)
		m.Lathe(2.3, 2.3, 0, 1.0, [][2]float64{{0, 0.42}, {0.15, 0.4}, {0.35, 0.33}, {0.55, 0.18}, {0.8, 0.07}, {1, 0.01}}, 16, gold, false)
	case BTower:
		m.Begin(1)
		flatBox(m, 0.22, 0.22, 0.78, 0.78, 0, 0.95, MatBrick, brick, parLip, 0.05, RGB{})
		m.Begin(2)
		tierRoof(m, 0.5, 0.5, 0.5, 0.5, 1.0, 3, teak.Scale(0.8), gold, MatSlate)
		flagAt(m, 0.5, 0.5, 1.9, pc)
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8a088))
		stiltHut(m, 0.3, 0.3, 1.8, 1.1, teak, thatch)
		forge(m, 1.4, 1.9)
	default:
		return false
	}
	return true
}

// stiltHut: 기둥 위 마루 + 판자 벽 + 맞배 초가
func stiltHut(m *Mesh, x0, y0, x1, y1 float64, wood, thatch RGB) {
	m.Begin(1)
	m.SetMat(MatPlank)
	for x := x0; x <= x1+1e-6; x += (x1 - x0) / math.Max(2, math.Round((x1-x0)/0.45)) {
		for _, y := range []float64{y0, y1} {
			m.Rod(v3(x, y, 0), v3(x, y, 0.3), 0.025, 0.025, 5, wood)
		}
	}
	m.Box(x0-0.05, y0-0.05, 0.3, x1+0.05, y1+0.05, 0.34, wood.Scale(0.9), wood)
	m.Box(x0+0.04, y0+0.04, 0.34, x1-0.04, y1-0.04, 0.66, wood.Scale(1.15), wood)
	door(m, wface{'y', y1 - 0.04}, (x0+x1)/2, 0.18, 0.34, 0.26)
	m.Begin(2)
	eaRoof(m, &eaRoofP{form: eaGable, o: 0.14, pitch: 1.05, sag: 0.15, roof: thatch, eave: wood, gable: wood.Scale(1.15), ridgeH: 0.03, mat: MatThatch}, x0, y0, x1, y1, 0.66)
}

func sbSeKhmer(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	wood, thatch, clay, laterite, sand := hexc(0x6a4a2a), hexc(0xb8a070), hexc(0xa8582c), hexc(0xa0503a), hexc(0x9c9688)
	switch k {
	case BTownCenter:
		// 사암 기단 위 고상 목조 궁전 + 점토 기와(프랑 없음)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb8a888))
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.4, 0.4, 0, 3.6, 3.0, 0.3, sand, sand)
		p0 := len(m.Parts)
		stiltHut(m, 0.6, 0.7, 3.4, 2.7, wood, thatch)
		liftParts(m, p0, 0, 0, 0.3)
		m.Begin(3)
		eaRoof(m, &eaRoofP{form: eaHipGable, o: 0.18, pitch: 0.9, lift: 0.08, liftL: 0.4, liftP: 2, sag: 0.3, gableV: 0.55, roof: clay, eave: wood, gable: wood, ridgeH: 0.04, hips: true}, 0.6, 0.7, 3.4, 2.7, 0.98)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BHouse:
		stiltHut(m, 0.4, 0.5, 1.6, 1.5, wood, thatch)
	case BBarracks:
		// 라테라이트 담 안 초가 목조 회랑
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8a888))
		m.Begin(1)
		wallLoop(m, 0.15, 0.15, 2.85, 2.85, 0.4, 0.12, MatStone, laterite, parLip, 0.04, 0, 0, 0, 0, RGB{}, 0.6)
		stiltHut(m, 0.45, 0.45, 2.55, 1.15, wood, thatch)
	case BMarket:
		// 땅에 거적을 깐 장터 + 초가 차양
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb8a888))
		m.Begin(0)
		m.SetMat(MatCloth)
		for _, p := range [][2]float64{{0.6, 0.6}, {2.0, 0.6}, {0.6, 2.2}, {2.0, 2.2}} {
			m.Box(p[0], p[1], 0, p[0]+0.9, p[1]+0.7, 0.015, hexc(0xc8b070), hexc(0xc8b070))
			goods(m, p[0]+0.3, p[1]+0.3)
		}
		th := &eaRoofP{form: eaGable, o: 0.05, pitch: 0.5, roof: thatch, eave: wood, gable: thatch, mat: MatThatch}
		stall(m, 1.5, 3.1, 1.0, 0.6, th, wood)
	case BCastle:
		// 라테라이트 담 + 사면 얼굴 탑문 + 해자
		moatRing(m, 0.0, 0.0, 4.0, 4.0, 0.25)
		pave(m, 0.25, 0.25, 3.75, 3.75, hexc(0xb8a888))
		wallLoop(m, 0.35, 0.35, 3.65, 3.65, 0.6, 0.2, MatStone, laterite, parLip, 0.05, 0, 0, 0, 0, RGB{}, 0.7)
		m.Begin(2)
		m.SetMat(MatCut)
		m.Box(1.6, 3.5, 0, 2.4, 3.8, 0.7, sand, sand)
		archDoor(m, wface{'y', 3.8}, 2.0, 0.3, 0.55)
		faceTower(m, 2.0, 3.65, 0.7, 0.3, sand)
		m.Begin(1)
		m.SetMat(MatCut)
		for i := 0; i < 3; i++ {
			f := float64(i) * 0.2
			m.Box(1.2+f, 1.2+f, float64(i)*0.2, 2.8-f, 2.6-f, float64(i+1)*0.2, sand, sand)
		}
		prang(m, st, 2.0, 1.9, 0.6, 0.3, 0.9)
		flagAt(m, 3.5, 0.5, 1.5, pc)
	case BTower:
		m.Begin(1)
		flatBox(m, 0.22, 0.22, 0.78, 0.78, 0, 1.1, MatStone, laterite, parLip, 0.06, RGB{})
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8a888))
		stiltHut(m, 0.3, 0.3, 1.8, 1.1, wood, thatch)
		forge(m, 1.4, 1.9)
	default:
		return false
	}
	return true
}

// faceTower: 사면에 얼굴을 새긴 탑(앙코르 톰 탑문)
func faceTower(m *Mesh, cx, cy, z0, r float64, c RGB) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	m.Box(cx-r, cy-r, z0, cx+r, cy+r, z0+r*1.6, c, c)
	m.SetMat(MatFlat)
	for _, f := range []wface{{'y', cy + r}, {'x', cx + r}} {
		u := ternF(f.axis == 'y', cx, cy)
		f.quad(m, c.Scale(0.7), u-r*0.4, z0+r*0.9, u-r*0.15, z0+r*1.0, 0.004)
		f.quad(m, c.Scale(0.7), u+r*0.15, z0+r*0.9, u+r*0.4, z0+r*1.0, 0.004)
		f.quad(m, c.Scale(0.75), u-r*0.06, z0+r*0.55, u+r*0.06, z0+r*0.85, 0.004)
		f.quad(m, c.Scale(0.7), u-r*0.3, z0+r*0.35, u+r*0.3, z0+r*0.45, 0.004)
	}
	m.SetMat(MatCut)
	m.Lathe(cx, cy, z0+r*1.6, r*1.6, [][2]float64{{0, r * 0.9}, {0.3, r * 0.8}, {0.6, r * 0.5}, {1, 0.01}}, 8, c, false)
}

func sbSeMalay(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	wood, roof, gold := hexc(0x6a4a2a), hexc(0x3a3028), hexc(0xc8a040)
	switch k {
	case BTownCenter:
		// 7단 겹지붕 목조 궁전 + 금 첨탑
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb0a080))
		m.Begin(1)
		m.SetMat(MatPlank)
		for x := 0.6; x < 3.5; x += 0.5 {
			for _, y := range []float64{0.8, 2.6} {
				m.Rod(v3(x, y, 0), v3(x, y, 0.4), 0.03, 0.03, 5, wood)
			}
		}
		m.Box(0.5, 0.7, 0.4, 3.5, 2.7, 0.45, wood, wood)
		m.Box(0.7, 0.9, 0.45, 3.3, 2.5, 0.85, wood.Scale(1.2), wood)
		tierRoof(m, 2.0, 1.7, 2.9, 2.0, 0.85, 7, roof, gold, MatSlate)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	default:
		return false
	}
	return true
}

func sbSeViet(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	stone, brick, tile, wall := hexc(0x9a9a88), hexc(0xa8583a), hexc(0x8a4a2e), hexc(0xdab45e)
	vr := &eaRoofP{form: eaHipGable, o: 0.26, pitch: 0.8, lift: 0.18, liftL: 0.55, liftP: 2.6, flare: 0.1, tip: 0.18, sag: 0.45, gableV: 0.5, roof: tile, eave: hexc(0x9a2a1a), gable: wall, ridgeH: 0.06, hips: true, orn: ornDragon, ornC: hexc(0xc8a040)}
	switch k {
	case BTownCenter:
		// 1~2층 목조 건물 + 휘어 오른 지붕(3층 누각 대신)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb8a888))
		cc := *eaCivs["zhongyuan"]
		cc.base, cc.baseC, cc.wall, cc.col, cc.beam, cc.beam2, cc.brk = baseStone, stone, wall, hexc(0x9a2a1a), hexc(0x9a2a1a), hexc(0xc8a040), 0.05
		lower := roofWith(*vr, func(p *eaRoofP) { p.form, p.pitch = eaHip, 0.45 })
		eaHall2Story(m, &cc, lower, vr, 0.6, 0.7, 3.2, 2.5, 0.22, 0.6, 0.36, 0.3)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BCastle:
		// 호 왕조 성: 회녹색 큰 돌덩이 성벽 + 아치 돌 볼트 문 + 문루
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb0a890))
		m.Begin(1)
		for _, s := range [][4]float64{{0.3, 0.3, 0.3, 3.7}, {0.3, 3.7, 1.45, 3.7}, {2.55, 3.7, 3.7, 3.7}, {3.7, 3.7, 3.7, 0.3}, {3.7, 0.3, 0.3, 0.3}} {
			graniteWall(m, v3(s[0], s[1], 0), v3(s[2], s[3], 0), 0.8, 0.34, stone)
		}
		gateBase(m, MatCut, 1.4, 3.45, 2.6, 3.95, 0.85, stone, false)
		cc := *eaCivs["zhongyuan"]
		cc.base, cc.wall, cc.col, cc.beam, cc.beam2, cc.brk = baseNone, wall, hexc(0x9a2a1a), hexc(0x9a2a1a), hexc(0xc8a040), 0.03
		gateHall(m, &cc, roofWith(*vr, func(p *eaRoofP) { p.o = 0.2 }), 1.55, 3.5, 2.45, 3.9, 0.85, 0.32)
		flagAt(m, 3.5, 0.5, 1.5, pc)
	case BTower:
		// 다층 네모 벽돌 탑(포밍 탑) + 연꽃 꼭지
		m.Begin(1)
		m.SetMat(MatBrick)
		z := 0.0
		for i := 0; i < 7; i++ {
			r := 0.28 - 0.025*float64(i)
			m.Box(0.5-r, 0.5-r, z, 0.5+r, 0.5+r, z+0.15, brick, brick)
			m.Box(0.5-r-0.03, 0.5-r-0.03, z+0.13, 0.5+r+0.03, 0.5+r+0.03, z+0.16, brick.Scale(1.1), brick.Scale(1.1))
			z += 0.16
		}
		m.Lathe(0.5, 0.5, z, 0.2, [][2]float64{{0, 0.06}, {0.4, 0.09}, {1, 0.01}}, 10, brick.Scale(1.1), false)
		flagAt(m, 0.5, 0.5, 1.7, pc)
	default:
		return false
	}
	return true
}

func init() {
	for k, f := range map[string]ancFn{
		"mexica": sbAmAztec, "maya_cities": sbAmMaya, "tawantin": sbAmInca, "arauco": sbAmMapuche, "zipa": sbAmMuisca, "tupinamba": sbAmTupi,
		"ulus": sbStMongol, "hunnic": sbStHun, "kipchaks": sbStCuman, "timurid": sbStTatar,
		"eranshahr": sbMePersia, "caliphate": sbMeSaracen, "osman": sbMeTurk, "maghreb": sbMeBerber, "abyssinia": sbAfEthiopia, "manden": sbAfMali,
		"hindsultan": sbSaHind, "bengal": sbSaBengal, "tamil": sbSaDravid, "rajput": sbSaGurjara,
		"irrawaddy": sbSeBurma, "angkor_realm": sbSeKhmer, "nusantara": sbSeMalay, "daiviet": sbSeViet,
	} {
		ancBuilders[k] = f
	}
}
