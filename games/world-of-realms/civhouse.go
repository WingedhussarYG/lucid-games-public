package main

import "math"

// 나라별 집 모양(2×2칸). 처리했으면 true.
func houseByCiv(m *Mesh, st *ArtStyle, civ *CivData, age int) bool {
	wm := wallM(st, age)
	wall := wallOf(st, age)
	plaster := st.base.Wall
	if st.House >= hPitHouse {
		return ancientHouse(m, st, civ, age)
	}
	switch st.House {
	case hCrossGable:
		// 긴 본채 + 앞으로 내민 맞배 날개(T자), 돌 굴뚝 둘
		hall(m, st, age, 0.25, 0.3, 1.75, 1.1, 0.68, false)
		m.Begin(2)
		hall(m, st, age, 1.0, 0.6, 1.7, 1.75, 0.62, false)
	case hTallHip:
		// 높은 우진각 지붕 + 지붕창 + 높은 굴뚝(프랑스식)
		m.Begin(1)
		m.SetMat(wm)
		h := []float64{0.55, 0.7, 0.78, 0.86}[age]
		m.Box(0.3, 0.35, 0, 1.7, 1.65, h, wall, wall)
		if age >= 2 {
			quoins(m, wall.Mix(hexc(0xfff8ec), 0.2), 0.3, 0.35, 1.7, 1.65, 0, h)
		}
		for _, x := range []float64{0.65, 1.35} {
			opening(m, st, wface{'y', 1.65}, x, h*0.4, h*0.8, 0.12, age >= 2, false)
		}
		opening(m, st, wface{'x', 1.7}, 1.0, 0, h*0.62, 0.2, age >= 2, true)
		m.Begin(2)
		m.SetMat(st.RoofM)
		rh := 0.75 * st.Pitch
		m.Hip(0.3, 0.35, 1.7, 1.65, h, rh, 0.08, 0.3, st.Roof)
		if age >= 1 {
			dormer(m, st, false, 0.3, 0.35, 1.7, 1.65, h, rh*0.9, 0.08, 1.0)
			dormer(m, st, true, 0.3, 0.35, 1.7, 1.65, h, rh*0.9, 0.08, 1.0)
		}
		chimney(m, st, 0.55, 0.6, h, h+rh+0.12)
		chimney(m, st, 1.45, 0.6, h, h+rh+0.12)
	case hJetty:
		// 아래층(돌·회벽) 위로 튀어나온 목조 골조 위층
		m.Begin(1)
		m.SetMat(wm)
		h0, h1 := 0.36, 0.78
		if age == 0 {
			h1 = 0.62
		}
		m.Box(0.4, 0.4, 0, 1.6, 1.6, h0, wall, wall)
		opening(m, st, wface{'x', 1.6}, 1.0, 0, h0*0.85, 0.18, false, true)
		m.SetMat(MatPlaster)
		m.Box(0.3, 0.3, h0, 1.7, 1.7, h1, plaster, plaster)
		// 내민 들보 끝
		m.SetMat(MatPlank)
		for t := 0.45; t < 1.6; t += 0.25 {
			m.Box(t-0.025, 1.6, h0-0.05, t+0.025, 1.72, h0, st.Trim, st.Trim)
			m.Box(1.6, t-0.025, h0-0.05, 1.72, t+0.025, h0, st.Trim, st.Trim)
		}
		halfTimber(m, st, 0.3, 0.3, 1.7, 1.7, h0, h1)
		for _, u := range []float64{0.65, 1.35} {
			opening(m, st, wface{'y', 1.7}, u, h0+0.1, h1-0.08, 0.12, false, false)
			opening(m, st, wface{'x', 1.7}, u, h0+0.1, h1-0.08, 0.12, false, false)
		}
		m.Begin(2)
		roofOn(m, st, 0.3, 0.3, 1.7, 1.7, h1, false)
	case hLonghouse:
		// 낮은 벽 위로 땅 가까이 내려온 긴 지붕(바이킹 홀)
		m.Begin(1)
		m.SetMat(ternMat(st.Key == "nordic", MatLog, MatPlank))
		h := []float64{0.3, 0.36, 0.4, 0.44}[age]
		m.Box(0.15, 0.55, 0, 1.85, 1.45, h, st.Wood.Mix(wall, 0.4), st.Wood)
		opening(m, st, wface{'x', 1.85}, 1.0, 0, h*0.9, 0.18, false, true)
		m.Begin(2)
		m.SetMat(st.RoofM)
		rh := 0.62
		m.GableX(0.15, 0.55, 1.85, 1.45, h, rh, 0.14, st.Roof, st.Wood)
		ridgeCap(m, v3(0.01, 1.0, h+rh), v3(1.99, 1.0, h+rh), st.Roof.Scale(0.6))
		// 박공 끝 X자 장식판(용머리)
		m.SetMat(MatPlank)
		for _, x := range []float64{0.01, 1.99} {
			d := ternF(x < 1, -1, 1)
			m.Rod(v3(x, 1.0, h+rh), v3(x+d*0.06, 0.8, h+rh+0.22), 0.022, 0.012, 4, st.Trim)
			m.Rod(v3(x, 1.0, h+rh), v3(x+d*0.06, 1.2, h+rh+0.22), 0.022, 0.012, 4, st.Trim)
		}
	case hHipCottage:
		// 낮은 흰 회벽 + 두툼한 초가 우진각(아일랜드 오두막)
		m.Begin(1)
		m.SetMat(MatPlaster)
		h := 0.42
		m.Box(0.3, 0.5, 0, 1.7, 1.5, h, plaster, plaster)
		opening(m, st, wface{'y', 1.5}, 0.7, 0.18, 0.34, 0.1, false, false)
		opening(m, st, wface{'y', 1.5}, 1.3, 0.18, 0.34, 0.1, false, false)
		opening(m, st, wface{'x', 1.7}, 1.0, 0, 0.36, 0.16, false, true)
		m.Begin(2)
		m.SetMat(MatThatch)
		m.Hip(0.3, 0.5, 1.7, 1.5, h, 0.55, 0.14, 0.5, ternRGB(age >= 2, st.Roof.Scale(0.9), st.Roof))
		chimney(m, st, 0.45, 1.0, h, h+0.55)
		chimney(m, st, 1.55, 1.0, h, h+0.55)
	case hTowerHouse:
		// 좁고 높은 탑 집 + 낮은 곁채
		hall(m, st, age, 0.25, 0.9, 1.15, 1.75, 0.55, false)
		m.Begin(2)
		th := []float64{0.95, 1.25, 1.5, 1.7}[age]
		m.SetMat(wm)
		tw := wallOf(st, max(age, 1))
		m.Box(1.0, 0.3, 0, 1.65, 0.95, th, tw, tw)
		for z := 0.3; z < th-0.15; z += 0.35 {
			opening(m, st, wface{'x', 1.65}, 0.62, z, z+0.16, 0.08, true, false)
			opening(m, st, wface{'y', 0.95}, 1.32, z+0.1, z+0.26, 0.08, true, false)
		}
		if st.Cap == cSvan {
			svanTop(m, st, 1.325, 0.625, 0.33, th)
		} else {
			// 제비꼬리 흉벽
			m.Begin(3)
			swallowTail(m, tw, 1.0, 0.3, 1.65, 0.95, th)
		}
	case hManor:
		// 흰 장원: 높은 우진각 지붕 + 기둥 4개 현관과 삼각 박공
		m.Begin(1)
		m.SetMat(MatPlaster)
		h := 0.55
		m.Box(0.2, 0.4, 0, 1.6, 1.6, h, plaster, plaster)
		for _, u := range []float64{0.6, 1.2} {
			opening(m, st, wface{'y', 1.6}, u, h*0.35, h*0.8, 0.12, false, false)
		}
		m.Begin(2)
		m.SetMat(st.RoofM)
		m.Hip(0.2, 0.4, 1.6, 1.6, h, 0.65, 0.1, 0.35, st.Roof)
		portico(m, st, 1.6, 0.65, 1.35, h)
	case hOverhang:
		// 돌 1층 + 내민 회벽 나무 2층 + 퇴창(쿰바) + 넓은 처마 기와
		m.Begin(1)
		m.SetMat(MatStone)
		h0, h1 := 0.32, 0.72
		m.Box(0.4, 0.4, 0, 1.6, 1.6, h0, st.Stone, st.Stone)
		opening(m, st, wface{'x', 1.6}, 0.8, 0, h0*0.85, 0.16, true, true)
		m.SetMat(MatPlaster)
		m.Box(0.3, 0.3, h0, 1.7, 1.7, h1, plaster, plaster)
		shinkabeLite(m, st, 0.3, 0.3, 1.7, 1.7, h0, h1)
		// 퇴창
		m.Box(1.7, 0.9, h0+0.04, 1.85, 1.5, h1-0.04, plaster, plaster)
		m.SetMat(MatFlat)
		for _, u := range []float64{1.0, 1.2, 1.4} {
			m.Face(st.Win, v3(1.851, u-0.06, h0+0.12), v3(1.851, u+0.06, h0+0.12), v3(1.851, u+0.06, h1-0.1), v3(1.851, u-0.06, h1-0.1))
		}
		for _, u := range []float64{0.6, 1.0, 1.4} {
			opening(m, st, wface{'y', 1.7}, u, h0+0.1, h1-0.08, 0.1, false, false)
		}
		m.Begin(2)
		m.SetMat(st.RoofM)
		m.Hip(0.3, 0.3, 1.85, 1.7, h1, 0.32, 0.18, 0.35, st.Roof)
	case hCourtyard:
		courtyardHouse(m, st, age)
	case hIzba:
		// 통나무 집 + 흰 조각 박공판과 창틀
		m.Begin(1)
		m.SetMat(MatLog)
		h := []float64{0.45, 0.55, 0.6, 0.65}[age]
		logc := st.Wood.Mix(hexc(0x8a6a44), 0.4)
		m.Box(0.35, 0.4, 0, 1.65, 1.6, h, logc, logc)
		// 통나무 끝(모서리)
		m.SetMat(MatBark)
		for z := 0.05; z < h; z += 0.1 {
			m.Rod(v3(1.65, 1.6, z), v3(1.72, 1.67, z), 0.04, 0.04, 6, logc.Scale(0.85))
		}
		carv := hexc(0xf0ece0)
		if st.Accent != (RGB{}) {
			carv = carv.Mix(st.Accent, 0.25)
		}
		for _, u := range []float64{0.7, 1.3} {
			opening(m, st, wface{'y', 1.6}, u, h*0.35, h*0.75, 0.12, false, false)
			// 조각 창틀(위가 뾰족)
			m.SetMat(MatFlat)
			m.Face(carv, v3(u-0.1, 1.615, h*0.75), v3(u+0.1, 1.615, h*0.75), v3(u, 1.615, h*0.9))
		}
		opening(m, st, wface{'x', 1.65}, 1.0, 0, h*0.75, 0.18, false, true)
		m.Begin(2)
		m.SetMat(st.RoofM)
		rh := 0.55
		m.GableY(0.35, 0.4, 1.65, 1.6, h, rh, 0.1, st.Roof, logc)
		// 박공판 장식
		m.SetMat(MatFlat)
		for _, y := range []float64{1.71} {
			m.Face(carv, v3(0.25, y, h-0.04), v3(1.0, y, h+rh+0.04), v3(1.0, y, h+rh-0.06), v3(0.3, y, h-0.1))
			m.Face(carv, v3(1.75, y, h-0.04), v3(1.0, y, h+rh+0.04), v3(1.0, y, h+rh-0.06), v3(1.7, y, h-0.1))
		}
		chimney(m, st, 0.7, 0.7, h, h+rh+0.1)
	case hGassho:
		if age >= 2 {
			return false // 연맹기부터는 회벽·검은 기둥 마치야(기본 집 + 신카베)
		}
		// 가파른 갓쇼즈쿠리 초가
		m.Begin(1)
		m.SetMat(MatPlank)
		h := 0.32
		tb := hexc(0x5a4030)
		m.Box(0.4, 0.3, 0, 1.6, 1.7, h, tb, tb.Scale(1.1))
		opening(m, st, wface{'x', 1.6}, 1.0, 0, 0.28, 0.2, false, true)
		m.Begin(2)
		m.SetMat(MatThatch)
		m.GableY(0.4, 0.3, 1.6, 1.7, h, 1.05, 0.12, hexc(0x9a8a5a), hexc(0xd8d0bc))
		// 박공 창
		m.SetMat(MatFlat)
		m.Face(st.Win, v3(0.9, 1.71, 0.7), v3(1.1, 1.71, 0.7), v3(1.1, 1.71, 0.85), v3(0.9, 1.71, 0.85))
	case hHanok:
		// ㄱ자 한옥: 돌 기단, 나무 기둥, 흰 벽, 완만한 곡선 지붕
		hall(m, st, age, 0.25, 0.3, 1.75, 0.95, 0.5, false)
		m.Begin(2)
		hall(m, st, age, 1.1, 0.95, 1.75, 1.75, 0.5, false)
	case hApsidal:
		longHouse(m, st, 0.3, 0.55, 1.7, 1.45, 0.32, 0.85, false)
		m.Begin(1)
		m.SetMat(MatFlat)
		m.Face(st.Trim, v3(0.3, 1.452, 0.08), v3(1.7, 1.452, 0.08), v3(1.7, 1.452, 0.14), v3(0.3, 1.452, 0.14))
	case hHazarashen:
		// 평지붕 돌집 + 가운데 층층이 쌓은 통나무 천창
		m.Begin(1)
		m.SetMat(wm)
		h := 0.5
		m.Box(0.3, 0.3, 0, 1.7, 1.7, h, wall, wall)
		opening(m, st, wface{'x', 1.7}, 1.0, 0, 0.4, 0.18, true, true)
		opening(m, st, wface{'y', 1.7}, 1.0, 0.2, 0.38, 0.1, true, false)
		m.SetMat(MatMud)
		m.Box(0.3, 0.3, h, 1.7, 1.7, h+0.06, hexc(0x8a7a5a), hexc(0x9a8a6a))
		m.Begin(2)
		m.SetMat(MatLog)
		for i := 0; i < 4; i++ {
			r := 0.38 - float64(i)*0.08
			z := h + 0.06 + float64(i)*0.07
			m.Box(1.0-r, 1.0-r, z, 1.0+r, 1.0+r, z+0.07, st.Wood, st.Wood.Scale(1.1))
		}
		m.SetMat(MatFlat)
		m.Face(hexc(0x1a1410), v3(0.9, 0.9, h+0.35), v3(1.1, 0.9, h+0.35), v3(1.1, 1.1, h+0.35), v3(0.9, 1.1, h+0.35))
	case hMashrabiya:
		// 2층 흙·돌 집 + 위층 나무 격자 퇴창(마슈라비야)
		m.Begin(1)
		m.SetMat(wm)
		h := 0.85
		m.Box(0.35, 0.35, 0, 1.65, 1.65, h, wall, wall)
		opening(m, st, wface{'x', 1.65}, 0.75, 0, 0.36, 0.16, true, true)
		lat := hexc(0x6a4a2a)
		m.SetMat(MatPlank)
		for _, f := range []struct {
			f wface
			u float64
		}{{wface{'x', 1.65}, 1.2}, {wface{'y', 1.65}, 0.8}} {
			f.f.box(m, f.u-0.2, 0.45, f.u+0.2, 0.75, 0, 0.12, lat, lat)
			m.SetMat(MatFlat)
			for i := 0; i < 4; i++ {
				uu := f.u - 0.15 + float64(i)*0.1
				f.f.quad(m, lat.Scale(0.5), uu-0.012, 0.5, uu+0.012, 0.7, 0.122)
			}
			for z := 0.52; z < 0.72; z += 0.06 {
				f.f.quad(m, lat.Scale(0.5), f.u-0.18, z, f.u+0.18, z+0.012, 0.122)
			}
			m.SetMat(MatPlank)
		}
		m.Begin(2)
		roofOn(m, st, 0.35, 0.35, 1.65, 1.65, h, false)
	case hKasbah:
		// 기운 모서리 탑 넷과 톱니 흉벽의 흙 성채 집
		m.Begin(1)
		m.SetMat(MatMud)
		h := 0.7
		m.Box(0.4, 0.4, 0, 1.6, 1.6, h, wall, wall)
		for _, p := range [][2]float64{{0.4, 0.4}, {1.6, 0.4}, {1.6, 1.6}, {0.4, 1.6}} {
			m.Lathe(p[0], p[1], 0, h+0.25, [][2]float64{{0, 0.17}, {1, 0.11}}, 4, wall.Scale(1.03), true)
		}
		kasbahCrenel(m, wall, 0.4, 0.4, 1.6, 1.6, h)
		opening(m, st, wface{'x', 1.6}, 1.0, 0, 0.38, 0.16, true, true)
		for _, z := range []float64{0.45} {
			opening(m, st, wface{'y', 1.6}, 1.0, z, z+0.1, 0.06, false, false)
		}
		m.SetMat(MatFlat)
		// 기하학 무늬 띠
		for i := 0; i < 5; i++ {
			u := 0.55 + float64(i)*0.22
			m.Face(wall.Scale(0.75), v3(u-0.05, 1.605, h-0.15), v3(u, 1.605, h-0.08), v3(u+0.05, 1.605, h-0.15), v3(u, 1.605, h-0.22))
		}
	case hGranary:
		// 네모 흙집 + 원뿔 초가 곳간 둘
		m.Begin(1)
		m.SetMat(MatMud)
		m.Box(0.25, 0.25, 0, 1.15, 1.1, 0.5, wall, wall)
		opening(m, st, wface{'x', 1.15}, 0.7, 0, 0.36, 0.14, false, true)
		m.Begin(2)
		m.Box(0.25, 0.25, 0.5, 1.15, 1.1, 0.55, wall.Scale(0.95), wall.Scale(0.95))
		for _, p := range [][3]float64{{1.45, 0.6, 0.22}, {1.35, 1.45, 0.26}, {0.6, 1.5, 0.2}} {
			m.SetMat(MatMud)
			m.Lathe(p[0], p[1], 0, 0.45, [][2]float64{{0, p[2] * 0.85}, {0.3, p[2]}, {1, p[2] * 0.9}}, 10, wall.Scale(1.05), true)
			m.SetMat(MatThatch)
			m.Cone(p[0], p[1], 0.42, 0.35, p[2]*1.3, 10, st.Roof.Mix(hexc(0xb89a52), 0.6))
		}
	case hSiheyuan:
		// 담으로 두른 사합원: 기와 얹은 담 + 대문 + 안채
		m.Begin(1)
		m.SetMat(MatPlaster)
		gw := hexc(0x8a8a8a)
		if age < 1 {
			gw = st.Wall
		}
		for _, b := range [][4]float64{{0.1, 0.1, 1.9, 0.18}, {0.1, 1.82, 1.9, 1.9}, {0.1, 0.1, 0.18, 1.9}, {1.82, 0.1, 1.9, 1.9}} {
			m.Box(b[0], b[1], 0, b[2], b[3], 0.3, gw, gw)
			m.SetMat(MatTile)
			m.Box(b[0]-0.02, b[1]-0.02, 0.3, b[2]+0.02, b[3]+0.02, 0.34, st.Roof, st.Roof)
			m.SetMat(MatPlaster)
		}
		// 대문
		m.SetMat(MatPlank)
		m.Box(1.8, 0.85, 0, 1.94, 1.15, 0.42, st.Trim, st.Trim)
		m.SetMat(MatTile)
		m.CurvedHip(1.76, 0.8, 1.98, 1.2, 0.42, 0.14, 0.04, st.Roof)
		m.Begin(2)
		hall(m, st, age, 0.4, 0.4, 1.45, 1.45, 0.5, false)
	case hHanTower:
		// 한나라 망루식 다층 집(층마다 처마)
		m.Begin(1)
		m.SetMat(MatPlaster)
		tw := st.Wall
		levels := 2 + min(age, 2)
		z := 0.0
		r := 0.55
		for i := 0; i < levels; i++ {
			hh := 0.32
			m.SetMat(MatPlaster)
			m.Box(1.0-r, 1.0-r, z, 1.0+r, 1.0+r, z+hh, tw, tw)
			m.SetMat(MatPlank)
			for _, p := range [][2]float64{{1 + r, 1 + r}, {1 - r, 1 + r}, {1 + r, 1 - r}} {
				m.Rod(v3(p[0], p[1], z), v3(p[0], p[1], z+hh), 0.025, 0.025, 5, st.Trim)
			}
			opening(m, st, wface{'x', 1.0 + r}, 1.0, z+0.08, z+0.24, 0.14, false, i == 0)
			m.SetMat(MatTile)
			m.CurvedHip(1.0-r, 1.0-r, 1.0+r, 1.0+r, z+hh, 0.12, 0.06, st.Roof)
			z += hh + 0.06
			r *= 0.82
		}
		m.SetMat(MatTile)
		m.CurvedHip(1.0-r, 1.0-r, 1.0+r, 1.0+r, z, 0.25, 0.06, st.Roof)
	case hStiltCurve:
		// 물가 기둥 집(강남): 기둥 위 마루 + 곡선 지붕
		m.Begin(1)
		m.SetMat(MatBark)
		for _, x := range []float64{0.35, 1.0, 1.65} {
			for _, y := range []float64{0.45, 1.55} {
				m.Rod(v3(x, y, 0), v3(x, y, 0.3), 0.03, 0.03, 5, st.Wood.Scale(0.8))
			}
		}
		m.SetMat(MatPlank)
		m.Box(0.25, 0.35, 0.28, 1.85, 1.65, 0.34, st.Wood, st.Wood)
		m.Box(1.65, 0.6, 0.0, 1.95, 1.4, 0.06, st.Wood.Scale(0.9), st.Wood) // 계단 받침
		m.Begin(2)
		hall(m, st, age, 0.35, 0.45, 1.6, 1.55, 0.5+0.34, false)
	case hStoneBase:
		// 높은 돌 축대 위 집(산지)
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(0.2, 0.2, 0, 1.8, 1.8, 0.28, st.Stone.Scale(0.9), st.Stone)
		m.Box(1.8, 0.85, 0, 1.95, 1.15, 0.14, st.Stone.Scale(0.85), st.Stone)
		hb := NewMesh()
		hb.Edges = true
		hall(hb, st, age, 0.35, 0.35, 1.65, 1.65, 0.55, false)
		hb.Transform(func(p V3) V3 { return p.Add(v3(0, 0, 0.28)) })
		m.Append(hb)
	case hLogKang:
		// 통나무 집 + 옆에 따로 세운 큰 굴뚝(온돌)
		m.Begin(1)
		m.SetMat(MatLog)
		logc := st.Wood.Mix(hexc(0x8a6a44), 0.5)
		h := 0.5
		m.Box(0.3, 0.45, 0, 1.45, 1.55, h, logc, logc)
		opening(m, st, wface{'x', 1.45}, 1.0, 0, 0.4, 0.16, false, true)
		opening(m, st, wface{'y', 1.55}, 0.85, 0.2, 0.38, 0.12, false, false)
		m.Begin(2)
		m.SetMat(MatThatch)
		m.Hip(0.3, 0.45, 1.45, 1.55, h, 0.45, 0.1, 0.5, st.Roof.Mix(hexc(0x9a8a5a), 0.4))
		m.SetMat(MatMud)
		m.Box(1.6, 0.6, 0, 1.78, 0.78, 1.05, hexc(0x8a7a6a), hexc(0x8a7a6a))
		m.Box(1.45, 0.65, 0.05, 1.6, 0.73, 0.15, hexc(0x8a7a6a), hexc(0x8a7a6a))
	case hFeltGate:
		yurt(m, st, 0.95, 0.95, 0.6, 0.45)
		m.Begin(2)
		m.SetMat(MatPlank)
		for _, y := range []float64{1.65, 1.95} {
			m.Rod(v3(1.75, y-0.2, 0), v3(1.75, y-0.2, 0.55), 0.03, 0.03, 5, st.Trim)
		}
		m.SetMat(MatTile)
		m.CurvedHip(1.65, 1.35, 1.85, 1.85, 0.55, 0.14, 0.05, st.Roof)
	case hWagon:
		// 바퀴 넷 수레 위 펠트 천막(키비트카)
		m.Begin(1)
		m.SetMat(MatPlank)
		for _, x := range []float64{0.55, 1.45} {
			for _, y := range []float64{0.6, 1.4} {
				wheel(m, v3(x, y, 0.16), 0.16, st.Wood.Scale(0.7))
			}
		}
		m.Box(0.35, 0.55, 0.2, 1.65, 1.45, 0.3, st.Wood, st.Wood)
		m.Rod(v3(1.65, 1.0, 0.25), v3(2.0, 1.0, 0.1), 0.02, 0.02, 4, st.Wood)
		m.Begin(2)
		m.SetMat(MatCloth)
		m.Lathe(1.0, 1.0, 0.3, 0.6, [][2]float64{{0, 0.5}, {0.4, 0.46}, {0.8, 0.25}, {1, 0.04}}, 12, st.Wall, false)
		m.Lathe(1.0, 1.0, 0.45, 0.04, [][2]float64{{0, 0.49}, {1, 0.49}}, 12, st.Roof2, false)
	case hBalbal:
		yurt(m, st, 0.9, 0.9, 0.62, 0.45)
		// 돌 석인상(쿠만 발발)
		m.Begin(2)
		m.SetMat(MatStone)
		sc := hexc(0x8a8478)
		m.Box(1.55, 1.45, 0, 1.75, 1.6, 0.42, sc, sc)
		m.Sphere(1.65, 1.525, 0.5, 0.09, 6, sc)
		m.SetMat(MatFlat)
		m.Face(sc.Scale(0.7), v3(1.751, 1.48, 0.25), v3(1.751, 1.57, 0.25), v3(1.751, 1.57, 0.3), v3(1.751, 1.48, 0.3))
	case hOrnateYurt:
		yurt(m, st, 1.0, 1.0, 0.68, 0.5)
		m.Begin(2)
		m.SetMat(MatFlat)
		// 무늬 띠(마름모 줄)
		for i := 0; i < 12; i++ {
			a := float64(i) / 12 * 2 * math.Pi
			p := v3(1.0+math.Cos(a)*0.685, 1.0+math.Sin(a)*0.685, 0.3)
			t := v3(-math.Sin(a), math.Cos(a), 0).Mul(0.07)
			m.Face(ternRGB(i%2 == 0, st.Accent, emGold), p.Sub(t), p.Add(v3(0, 0, 0.06)), p.Add(t), p.Add(v3(0, 0, -0.06)))
		}
		m.SetMat(MatPlank)
		m.Box(1.66, 0.85, 0, 1.72, 1.15, 0.38, hexc(0xa83a2a), hexc(0xc84a3a))
	case hHaveli:
		// 붉은 사암 2층 + 돌출 발코니(자로카) + 지붕 차트리
		m.Begin(1)
		m.SetMat(MatCut)
		h := 0.85
		m.Box(0.35, 0.35, 0, 1.65, 1.65, h, wall, wall)
		opening(m, st, wface{'x', 1.65}, 0.8, 0, 0.38, 0.16, true, true)
		for _, f := range []struct {
			f wface
			u float64
		}{{wface{'x', 1.65}, 1.25}, {wface{'y', 1.65}, 0.9}} {
			f.f.box(m, f.u-0.16, 0.42, f.u+0.16, 0.48, 0, 0.13, st.Stone.Scale(1.05), st.Stone.Scale(1.1))
			f.f.box(m, f.u-0.14, 0.48, f.u+0.14, 0.7, 0.02, 0.11, wall.Mix(hexc(0xfff4e0), 0.3), wall)
			m.SetMat(MatFlat)
			f.f.quad(m, st.Win, f.u-0.08, 0.5, f.u+0.08, 0.66, 0.112)
			m.SetMat(MatCut)
			p := f.f.p(f.u, 0.7, 0.065)
			m.Dome(p.X, p.Y, p.Z, 0.13, 0.1, 8, st.Roof)
		}
		m.Box(0.35, 0.35, h, 1.65, 1.65, h+0.08, wall.Scale(1.05), wall.Scale(1.05))
		m.Begin(2)
		chhatri(m, st, 0.6, 0.6, h+0.08, 0.16)
	case hVeranda:
		// 평지붕 흰 집 + 앞 기둥 베란다 + 난간
		m.Begin(1)
		m.SetMat(MatPlaster)
		h := 0.55
		m.Box(0.3, 0.3, 0, 1.4, 1.7, h, wall, wall)
		opening(m, st, wface{'x', 1.4}, 1.0, 0, 0.42, 0.16, true, true)
		m.SetMat(MatCut)
		for _, y := range []float64{0.35, 0.8, 1.2, 1.65} {
			m.Lathe(1.75, y, 0, h, [][2]float64{{0, 0.035}, {0.5, 0.045}, {1, 0.035}}, 8, st.Stone.Mix(hexc(0xfff4e0), 0.2), true)
		}
		m.Box(1.35, 0.25, h, 1.82, 1.75, h+0.06, st.Stone, st.Stone)
		m.Box(0.3, 0.3, h, 1.4, 1.7, h+0.06, wall.Scale(1.05), wall.Scale(1.05))
		m.Begin(2)
		m.SetMat(MatCut)
		m.Box(0.3, 0.3, h+0.06, 1.82, 0.36, h+0.16, st.Accent, st.Accent)
		m.Box(0.3, 1.64, h+0.06, 1.82, 1.7, h+0.16, st.Accent, st.Accent)
	case hGableTown:
		// 박공을 길로 낸 높고 좁은 상인 집(계단식 박공)
		m.Begin(1)
		m.SetMat(wm)
		h := []float64{0.6, 0.85, 0.95, 1.05}[age]
		m.Box(0.55, 0.3, 0, 1.6, 1.7, h, wall, wall)
		if age == 1 {
			halfTimber(m, st, 0.55, 0.3, 1.6, 1.7, 0, h)
		}
		for z := 0.3; z < h-0.1; z += 0.3 {
			for _, u := range []float64{0.85, 1.3} {
				opening(m, st, wface{'x', 1.6}, u, z, z+0.17, 0.12, false, false)
			}
		}
		opening(m, st, wface{'x', 1.6}, 1.0, 0, 0.26, 0.16, false, true)
		m.Begin(2)
		m.SetMat(st.RoofM)
		rh := 0.75
		m.GableY(0.55, 0.3, 1.6, 1.7, h, rh, 0.04, st.Roof, wallOfZ(st))
		if age >= 1 {
			stepGable(m, ternRGB(age >= 2, st.Stone, wallOfZ(st)), false, 0.55, 0.3, 1.6, 1.7, h, rh)
		}
		// 앞으로 낸 박공(+x 쪽): 길을 향한 계단식 박공 벽
		m.Begin(2)
		m.SetMat(wm)
		for i := 0; i < 5; i++ {
			y0 := 0.3 + float64(i)*0.14
			y1 := 1.7 - float64(i)*0.14
			m.Box(1.56, y0, h, 1.64, y1, h+0.15*float64(i+1), wall, wall.Scale(1.05))
		}
		hall(m, st, age, 0.15, 0.6, 0.55, 1.4, 0.45, false)
	case hBaroque:
		// 둥근 바로크 박공의 도시 집
		m.Begin(1)
		m.SetMat(wm)
		h := []float64{0.55, 0.75, 0.85, 0.95}[age]
		m.Box(0.4, 0.35, 0, 1.6, 1.65, h, wall, wall)
		for z := 0.28; z < h-0.1; z += 0.3 {
			for _, u := range []float64{0.75, 1.25} {
				opening(m, st, wface{'x', 1.6}, u, z, z+0.17, 0.12, false, false)
			}
		}
		m.Begin(2)
		m.SetMat(st.RoofM)
		m.GableY(0.4, 0.35, 1.6, 1.65, h, 0.55, 0.05, st.Roof, wallOfZ(st))
		// 곡선 박공 벽(+x 정면에 붙인 볼록한 윤곽)
		m.SetMat(wm)
		var pts []V3
		for i := 0; i <= 12; i++ {
			t := float64(i) / 12
			y := 0.35 + 1.3*t
			bump := 0.5 * math.Pow(math.Sin(t*math.Pi), 0.7)
			if t > 0.3 && t < 0.7 {
				bump += 0.12
			}
			pts = append(pts, v3(1.61, y, h+bump))
		}
		pts = append(pts, v3(1.61, 1.65, h), v3(1.61, 0.35, h))
		m.Face(wall.Scale(1.04), pts...)
		m.SetMat(MatFlat)
		m.Face(st.Win, v3(1.62, 0.92, h+0.18), v3(1.62, 1.08, h+0.18), v3(1.62, 1.08, h+0.36), v3(1.62, 0.92, h+0.36))
	case hPorchLong:
		// 흰 긴 집 + 옆으로 기둥 툇마루(토르나츠) + 초가·기와 우진각
		m.Begin(1)
		m.SetMat(MatPlaster)
		h := 0.48
		m.Box(0.2, 0.45, 0, 1.8, 1.15, h, plaster, plaster)
		for _, u := range []float64{0.5, 1.0, 1.5} {
			opening(m, st, wface{'y', 1.15}, u, 0.15, 0.36, 0.1, false, u == 1.0)
		}
		m.SetMat(MatPlank)
		for _, x := range []float64{0.3, 0.75, 1.25, 1.7} {
			m.Lathe(x, 1.5, 0, h, [][2]float64{{0, 0.04}, {1, 0.035}}, 6, plaster.Scale(0.95), true)
		}
		m.Begin(2)
		m.SetMat(st.RoofM)
		m.Hip(0.2, 0.45, 1.8, 1.55, h, 0.48, 0.08, 0.5, st.Roof)
	case hByzDome:
		hall(m, st, age, 0.35, 0.35, 1.65, 1.65, 0.6, false)
		m.Begin(3)
		m.SetMat(wm)
		top := 0.6 * []float64{0.82, 1, 1.08, 1.22}[age]
		m.Prism(1.0, 1.0, top+0.12, 0.18, 0.2, 8, wall)
		m.SetMat(MatTile)
		m.Dome(1.0, 1.0, top+0.3, 0.21, 0.18, 10, ternRGB(age >= 1, st.Roof2, st.Roof))
	case hCubeDome:
		m.Begin(1)
		m.SetMat(wm)
		h := 0.65
		m.Box(0.4, 0.4, 0, 1.6, 1.6, h, wall, wall)
		opening(m, st, wface{'x', 1.6}, 1.0, 0, 0.42, 0.18, true, true)
		for _, u := range []float64{0.7, 1.3} {
			opening(m, st, wface{'y', 1.6}, u, 0.36, 0.52, 0.08, true, false)
		}
		m.SetMat(MatCut)
		m.Box(0.38, 0.38, h, 1.62, 1.62, h+0.05, st.Stone, st.Stone)
		m.Begin(2)
		m.SetMat(MatPlaster)
		m.Dome(1.0, 1.0, h+0.05, 0.4, 0.36, 12, ternRGB(age >= 1, st.Roof2, st.Wall))
	case hViet:
		if age == 0 {
			return false
		}
		vietHouse(m, st, age)
	case hAdobeShrine:
		if age == 0 {
			return false
		}
		hall(m, st, age, 0.3, 0.3, 1.5, 1.5, 0.55, false)
		// 지붕 위 작은 신당
		m.Begin(3)
		m.SetMat(MatPlaster)
		top := 0.55*[]float64{0.82, 1, 1.08, 1.22}[age] + 0.12
		m.Box(0.55, 0.55, top, 0.95, 0.95, top+0.25, st.Wall, st.Wall)
		m.Box(0.52, 0.52, top+0.25, 0.98, 0.98, top+0.3, st.Trim, st.Trim)
		m.SetMat(MatFlat)
		m.Face(hexc(0x1a1410), v3(0.951, 0.68, top), v3(0.951, 0.82, top), v3(0.951, 0.82, top+0.17), v3(0.951, 0.68, top+0.17))
	default:
		return false
	}
	return true
}

func ternMat(c bool, a, b Mat) Mat {
	if c {
		return a
	}
	return b
}

// shinkabeLite: 회벽 위 검은 기둥만(오스만·발칸 목조 2층)
func shinkabeLite(m *Mesh, st *ArtStyle, x0, y0, x1, y1, zA, zB float64) {
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	c := st.Wood.Scale(0.7)
	for _, f := range []struct {
		f      wface
		u0, u1 float64
	}{{wface{'y', y1}, x0, x1}, {wface{'x', x1}, y0, y1}} {
		for u := f.u0; u <= f.u1+1e-6; u += (f.u1 - f.u0) / 4 {
			f.f.beam(m, c, u, zA, u, zB, 0.025, 0.009)
		}
		f.f.beam(m, c, f.u0, zA+0.02, f.u1, zA+0.02, 0.03, 0.009)
	}
}

// courtyardHouse: 가운데 안뜰을 둔 ㅁ자 집(로마 아트리움·에스파냐 파티오·페르시아 마당)
func courtyardHouse(m *Mesh, st *ArtStyle, age int) {
	wm := wallM(st, age)
	wall := wallOf(st, age)
	h := []float64{0.42, 0.5, 0.55, 0.6}[age]
	t := 0.42
	m.Begin(1)
	m.SetMat(wm)
	wings := [][4]float64{{0.2, 0.2, 1.8, 0.2 + t}, {0.2, 1.8 - t, 1.8, 1.8}, {0.2, 0.2, 0.2 + t, 1.8}, {1.8 - t, 0.2, 1.8, 1.8}}
	for _, w := range wings {
		m.Box(w[0], w[1], 0, w[2], w[3], h, wall, wall)
	}
	opening(m, st, wface{'x', 1.8}, 1.0, 0, h*0.75, 0.2, true, true)
	for _, u := range []float64{0.5, 1.5} {
		opening(m, st, wface{'y', 1.8}, u, h*0.4, h*0.8, 0.1, st.RoofK != RoofTerra || age >= 2, false)
	}
	// 안뜰 바닥과 웅덩이(빗물받이)
	m.SetMat(MatCut)
	m.Face(st.Stone.Scale(1.05), v3(0.2+t, 0.2+t, 0.02), v3(1.8-t, 0.2+t, 0.02), v3(1.8-t, 1.8-t, 0.02), v3(0.2+t, 1.8-t, 0.02))
	m.SetMat(MatFlat)
	c := 0.12
	m.Face(hexc(0x3a7a9a), v3(1-c, 1-c, 0.03), v3(1+c, 1-c, 0.03), v3(1+c, 1+c, 0.03), v3(1-c, 1+c, 0.03))
	m.Begin(2)
	switch st.RoofK {
	case RoofTerra, RoofGable, RoofThatch:
		// 안쪽으로 기운 외쪽 기와 지붕
		m.SetMat(st.RoofM)
		in := 0.2 + t
		out := 0.2
		lift := 0.22
		rc := st.Roof
		m.Face(rc, v3(out-0.06, out-0.06, h+lift), v3(2-out+0.06, out-0.06, h+lift), v3(2-in, in, h), v3(in, in, h))
		m.Face(rc.Scale(0.97), v3(out-0.06, 2-out+0.06, h+lift), v3(2-out+0.06, 2-out+0.06, h+lift), v3(2-in, 2-in, h), v3(in, 2-in, h))
		m.Face(rc, v3(out-0.06, out-0.06, h+lift), v3(out-0.06, 2-out+0.06, h+lift), v3(in, 2-in, h), v3(in, in, h))
		m.Face(rc.Scale(0.95), v3(2-out+0.06, out-0.06, h+lift), v3(2-out+0.06, 2-out+0.06, h+lift), v3(2-in, 2-in, h), v3(2-in, in, h))
		// 바깥 벽 윗부분
		m.SetMat(wm)
		m.Face(wall, v3(1.8, 0.2, h), v3(1.8, 1.8, h), v3(1.86, 1.86, h+lift), v3(1.86, 0.14, h+lift))
		m.Face(wall, v3(0.2, 1.8, h), v3(1.8, 1.8, h), v3(1.86, 1.86, h+lift), v3(0.14, 1.86, h+lift))
	default:
		m.SetMat(MatMud)
		for _, w := range wings {
			m.Box(w[0], w[1], h, w[2], w[3], h+0.03, st.Roof, st.Roof)
		}
		m.SetMat(wm)
		for _, w := range [][4]float64{{0.2, 0.2, 1.8, 0.26}, {0.2, 1.74, 1.8, 1.8}, {0.2, 0.2, 0.26, 1.8}, {1.74, 0.2, 1.8, 1.8}} {
			m.Box(w[0], w[1], h, w[2], w[3], h+0.1, wall, wall)
		}
		if st.Has(FWindCatcher) {
			windCatcher(m, st, 0.42, 0.42, h, 0.45)
		}
	}
}

// swallowTail: 제비꼬리 흉벽(이탈리아 기벨린)
func swallowTail(m *Mesh, c RGB, x0, y0, x1, y1, z float64) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	for _, f := range []struct {
		f      wface
		u0, u1 float64
	}{{wface{'y', y1}, x0, x1}, {wface{'x', x1}, y0, y1}, {wface{'y', y0 + 0.06}, x0, x1}, {wface{'x', x0 + 0.06}, y0, y1}} {
		for u := f.u0 + 0.02; u+0.12 < f.u1+0.01; u += 0.17 {
			m.Face(c, f.f.p(u, z, -0.03), f.f.p(u+0.12, z, -0.03), f.f.p(u+0.12, z+0.14, -0.03), f.f.p(u+0.06, z+0.09, -0.03), f.f.p(u, z+0.14, -0.03))
		}
	}
}

// svanTop: 조지아 스반 탑 꼭대기(돌출 망루 층 + 낮은 피라미드 지붕)
func svanTop(m *Mesh, st *ArtStyle, cx, cy, r, z float64) {
	old := m.SetMat(MatStone)
	defer m.SetMat(old)
	c := st.Stone.Scale(0.95)
	m.Box(cx-r*1.15, cy-r*1.15, z, cx+r*1.15, cy+r*1.15, z+0.22, c, c)
	m.SetMat(MatFlat)
	for _, d := range []float64{-0.5, 0, 0.5} {
		m.Face(hexc(0x1a1410), v3(cx+r*1.151, cy+d*r-0.025, z+0.06), v3(cx+r*1.151, cy+d*r+0.025, z+0.06), v3(cx+r*1.151, cy+d*r+0.025, z+0.16), v3(cx+r*1.151, cy+d*r-0.025, z+0.16))
	}
	m.SetMat(MatSlate)
	m.Pyramid(cx-r*1.25, cy-r*1.25, cx+r*1.25, cy+r*1.25, z+0.22, r*0.9, st.Roof)
}
