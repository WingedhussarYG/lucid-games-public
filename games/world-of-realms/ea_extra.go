package main

// 동아시아 8문명의 나머지 건물(견본에 없던 궁술장·기마 훈련장·대학·공성 작업장·벌목·채굴장·방앗간).
// 견본 건물과 같은 기단·벽 채움·지붕(문명별 eaCiv)으로 지어 마을 전체가 한 양식으로 보이게 한다.

func eaExtraMesh(m *Mesh, k BKind, c *eaCiv, key string, st *ArtStyle, pc RGB) bool {
	wood := hexc(0x6a4a30)
	if c.col != (RGB{}) {
		wood = c.col.Mix(hexc(0x5a4030), 0.5)
	}
	shed := func(x0, y0, x1, y1, h float64, rp *eaRoofP) {
		// 기둥만 선 열린 헛간
		m.Begin(1)
		m.SetMat(MatPlank)
		for _, p := range [][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}, {(x0 + x1) / 2, y1}, {(x0 + x1) / 2, y0}} {
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], h), 0.028, 0.026, 6, wood)
		}
		m.Box(x0, y0, 0, x1, y0+0.08, h*0.55, c.wall.Scale(0.92), c.wall)
		m.Begin(2)
		eaRoof(m, rp, x0, y0, x1, y1, h)
	}
	switch k {
	case BArchery:
		// 활터: 사대(射臺) 정자와 과녁 셋, 낮은 담
		pave(m, 0.15, 0.15, 2.85, 2.85, c.baseC.Mix(hexc(0xb0a890), 0.6))
		eaHall2(m, c, &c.minor, 0.3, 0.3, 1.5, 1.4, 0.12, 0.45, false)
		m.Begin(1)
		eaFenceRect(m, 1, 0.15, 0.15, 2.85, 2.85, 0.24, 0.07, 0.8, c.wall.Scale(0.85), c.minor.roof, true)
		for _, y := range []float64{0.6, 1.4, 2.2} {
			target(m, 2.45, y, 0.26)
		}
		eaBanners(m, []float64{1.7, 2.0}, 2.5, pc, key == "nihon")
	case BStable:
		// 긴 기마 훈련장(칸막이 문) + 말 매는 가로대 + 건초
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa89a7a))
		eaHall2(m, c, &c.minor, 0.25, 0.25, 2.75, 1.15, 0.08, 0.42, false)
		m.Begin(1)
		m.SetMat(MatFlat)
		for i := 0; i < 5; i++ {
			x := 0.45 + float64(i)*0.48
			wface{'y', 1.12}.quad(m, hexc(0x2a2018), x, 0.08, x+0.26, 0.38, 0.012)
		}
		hitchRail(m, 0.5, 1.9, 1.8, wood)
		m.Begin(1)
		m.SetMat(MatThatch)
		for _, p := range [][2]float64{{0.5, 2.5}, {0.85, 2.55}} {
			m.Box(p[0], p[1], 0, p[0]+0.28, p[1]+0.22, 0.2, hexc(0xc8a860), hexc(0xd8b870))
		}
		eaBanners(m, []float64{2.5}, 2.45, pc, key == "nihon")
	case BUniversity:
		// 서원·국자감: 2층 강당과 작은 누각, 담장
		pave(m, 0.15, 0.15, 2.85, 2.85, c.baseC.Mix(hexc(0xb8b0a0), 0.5))
		eaHall2Story(m, c, &c.minor, &c.hall, 0.35, 0.3, 2.1, 1.5, 0.14, 0.5, 0.42, 0.12)
		m.Begin(1)
		eaHall2(m, c, &c.minor, 2.2, 1.85, 2.75, 2.45, 0.1, 0.4, false)
		eaFenceRect(m, 1, 0.15, 0.15, 2.85, 2.85, 0.26, 0.07, 0.7, c.wall.Scale(0.9), c.minor.roof, true)
	case BSiege:
		// 공성 작업장: 큰 열린 헛간, 목재 더미, 만들다 만 투석기 틀
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xa89a7a))
		shed(0.3, 0.3, 3.2, 1.9, 0.78, &c.minor)
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Rod(v3(2.6, 2.9, 0), v3(2.6, 2.9, 1.1), 0.05, 0.04, 6, wood)
		m.Rod(v3(2.6, 2.9, 1.05), v3(1.9, 3.2, 0.7), 0.035, 0.03, 5, wood)
		for i := 0; i < 4; i++ {
			y := 2.4 + float64(i)*0.13
			m.Rod(v3(0.5, y, 0.07), v3(1.7, y, 0.07), 0.06, 0.06, 6, wood.Scale(0.9))
		}
		eaBanners(m, []float64{3.4}, 3.4, pc, key == "nihon")
	case BLumber:
		shed(0.3, 0.3, 1.4, 1.15, 0.5, &c.minor)
		logPile(m, st, 0.5, 1.35)
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Rod(v3(1.6, 0.6, 0), v3(1.6, 0.6, 0.14), 0.11, 0.11, 8, hexc(0xb08a5a))
	case BMining:
		shed(0.3, 0.3, 1.45, 1.1, 0.5, &c.minor)
		orePile(m, 0.5, 1.4, hexc(0xd8b040))
		orePile(m, 1.2, 1.45, hexc(0x9a9a9a))
	case BMill:
		// 디딜방아·연자방아 헛간과 곡식 독
		shed(0.3, 0.3, 1.45, 1.2, 0.5, &c.minor)
		m.Begin(1)
		m.Cylinder(1.72, 0.9, 0, 0.12, 0.2, 10, hexc(0x9a948a))
		m.SetMat(MatMud)
		for _, p := range [][2]float64{{0.55, 1.65}, {0.85, 1.72}, {1.15, 1.65}} {
			m.Lathe(p[0], p[1], 0, 0.28, [][2]float64{{0, 0.08}, {0.55, 0.12}, {1, 0.07}}, 10, hexc(0x6a4a34), true)
		}
	default:
		return false
	}
	return true
}
