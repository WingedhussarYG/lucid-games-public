package main

import "math"

// keepByCiv: 나라별 성 본성(가운데 1.2~2.8 영역). kh는 기본 본성 높이.
func keepByCiv(m *Mesh, st *ArtStyle, kh float64, wall RGB, imp bool) {
	gold := hexc(0xd8b040)
	switch st.Keep {
	case kDonjon:
		// 높은 원형 주탑: 돌출 총안대 + 가파른 원뿔 지붕
		h := kh + 0.45
		m.Cylinder(2.0, 2.0, 0, h, 0.72, 16, wall)
		m.Frustum(2.0, 2.0, h-0.12, 0.08, 0.72, 0.82, 16, wall.Scale(0.95))
		m.Cylinder(2.0, 2.0, h-0.04, 0.16, 0.82, 16, wall)
		m.SetMat(MatFlat)
		for _, a := range []float64{0, 0.8, -0.8} {
			p := v3(2.0+math.Cos(a)*0.725, 2.0+math.Sin(a)*0.725, h*0.6)
			t := v3(-math.Sin(a), math.Cos(a), 0).Mul(0.03)
			m.Face(st.Win, p.Sub(t), p.Add(t), p.Add(t).Add(v3(0, 0, 0.18)), p.Sub(t).Add(v3(0, 0, 0.18)))
		}
		m.Begin(3)
		m.SetMat(st.RoofM)
		m.Cone(2.0, 2.0, h+0.12, 1.3, 0.86, 16, st.Roof)
	case kNorman:
		// 네모 노르만 본성: 모서리마다 솟은 작은 탑 + 흉벽
		h := kh + 0.25
		m.Box(1.25, 1.25, 0, 2.75, 2.75, h, wall, wall)
		quoins(m, wall.Mix(hexc(0xfff8ec), 0.2), 1.25, 1.25, 2.75, 2.75, 0, h)
		for _, z := range []float64{h * 0.45, h * 0.75} {
			opening(m, st, wface{'x', 2.75}, 2.0, z, z+0.2, 0.08, true, false)
			opening(m, st, wface{'y', 2.75}, 2.0, z, z+0.2, 0.08, true, false)
		}
		m.Begin(3)
		m.Crenel(1.25, 1.25, 2.75, 2.75, h, 0.1, wall)
		for _, p := range [][2]float64{{1.25, 1.25}, {2.75, 1.25}, {2.75, 2.75}, {1.25, 2.75}} {
			m.Box(p[0]-0.14, p[1]-0.14, h, p[0]+0.14, p[1]+0.14, h+0.3, wall, wall)
			m.Crenel(p[0]-0.14, p[1]-0.14, p[0]+0.14, p[1]+0.14, h+0.3, 0.06, wall)
		}
	case kOrden:
		// 벽돌 기사단 성: 긴 몸채 + 가파른 붉은 지붕 + 네모 탑
		h := kh * 0.85
		m.SetMat(MatBrick)
		bc := st.Stone
		m.Box(1.0, 1.35, 0, 3.0, 2.65, h, bc, bc)
		for _, u := range []float64{1.4, 2.0, 2.6} {
			opening(m, st, wface{'y', 2.65}, u, h*0.55, h*0.85, 0.12, true, false)
		}
		m.Begin(3)
		m.SetMat(MatTile)
		m.GableX(1.0, 1.35, 3.0, 2.65, h, 0.95, 0.06, st.Roof, bc)
		stepGable(m, bc, true, 1.0, 1.35, 3.0, 2.65, h, 0.95)
		m.SetMat(MatBrick)
		th := h + 1.0
		if imp {
			th += 0.3
		}
		m.Box(2.45, 1.0, 0, 2.95, 1.5, th, bc, bc)
		m.SetMat(MatTile)
		m.Pyramid(2.4, 0.95, 3.0, 1.55, th, 0.75, st.Roof)
	case kKremlin:
		// 가운데 대성당: 흰 몸채 + 금빛·색 양파 돔 다섯
		h := kh * 0.8
		m.SetMat(MatPlaster)
		cw := hexc(0xf0ece0)
		m.Box(1.3, 1.3, 0, 2.7, 2.7, h, cw, cw)
		for _, u := range []float64{1.65, 2.35} {
			opening(m, st, wface{'x', 2.7}, u, h*0.45, h*0.8, 0.12, true, false)
			opening(m, st, wface{'y', 2.7}, u, h*0.45, h*0.8, 0.12, true, false)
		}
		m.Begin(3)
		m.SetMat(MatPlaster)
		m.Box(1.3, 1.3, h, 2.7, 2.7, h+0.08, cw, cw)
		for i, p := range [][3]float64{{2.0, 2.0, 1.0}, {1.6, 1.6, 0.65}, {2.4, 1.6, 0.65}, {2.4, 2.4, 0.65}, {1.6, 2.4, 0.65}} {
			r := 0.17 * p[2] / 0.65
			if i == 0 {
				r = 0.24
			}
			m.SetMat(MatPlaster)
			m.Cylinder(p[0], p[1], h+0.08, 0.35*p[2], r, 10, cw)
			m.SetMat(MatMetal)
			c := ternRGB(i == 0, gold, ternRGB(st.Roof2 != RGB{}, st.Roof2, hexc(0x3a6a9a)))
			m.Onion(p[0], p[1], h+0.08+0.35*p[2], r*1.25, r*2.6, 12, c)
			m.Rod(v3(p[0], p[1], h+0.08+0.35*p[2]+r*2.6), v3(p[0], p[1], h+0.08+0.35*p[2]+r*2.6+0.14), 0.01, 0.008, 4, gold)
		}
	case kRedFort:
		// 붉은 사암 성문: 팔각 탑 둘 사이 아치 문 + 차트리 + 흰 대리석 돔 궁전
		red := hexc(0xb05a44)
		m.SetMat(MatCut)
		m.Box(1.3, 1.3, 0, 2.6, 2.7, kh*0.65, red, red)
		m.Begin(3)
		m.SetMat(MatMarble)
		m.Cylinder(1.95, 2.0, kh*0.65, 0.15, 0.5, 14, hexc(0xf4f0e8))
		m.Dome(1.95, 2.0, kh*0.65+0.15, 0.5, 0.55, 14, hexc(0xf4f0e8))
		m.SetMat(MatCut)
		for _, y := range []float64{1.45, 2.55} {
			m.Prism(2.85, y, 0, kh*0.85, 0.22, 8, red)
			chhatri(m, st, 2.85, y, kh*0.85, 0.2)
		}
		m.Box(2.6, 1.6, 0, 2.95, 2.4, kh*0.7, red, red)
		m.SetMat(MatFlat)
		m.Face(hexc(0x2a1a14), v3(2.951, 1.8, 0), v3(2.951, 2.2, 0), v3(2.951, 2.2, kh*0.42), v3(2.951, 2.0, kh*0.52), v3(2.951, 1.8, kh*0.42))
		m.Face(hexc(0xf0e8d8), v3(2.952, 1.65, kh*0.6), v3(2.952, 2.35, kh*0.6), v3(2.952, 2.35, kh*0.64), v3(2.952, 1.65, kh*0.64))
	case kAlcazar:
		// 높은 오마주 탑(네 귀 망대) + 낮은 궁전채
		m.Box(1.2, 1.6, 0, 2.8, 2.8, kh*0.6, wall, wall)
		m.Crenel(1.2, 1.6, 2.8, 2.8, kh*0.6, 0.08, wall)
		h := kh + 0.75
		if imp {
			h += 0.25
		}
		m.Box(1.3, 1.1, 0, 2.1, 1.9, h, wall, wall)
		for _, z := range []float64{h * 0.4, h * 0.7} {
			opening(m, st, wface{'x', 2.1}, 1.5, z, z+0.2, 0.08, true, false)
		}
		m.Begin(3)
		capOn(m, &ArtStyle{Cap: cBartizan, RoofM: st.RoofM, Roof: st.Roof, Civ: st.Civ, StoneM: st.StoneM, Stone: st.Stone}, 1.7, 1.5, 0.4, h, false, wall)
	}
}
