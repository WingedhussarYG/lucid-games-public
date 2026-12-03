package main

import "math"

// 동남아(버마·크메르·말레이) 건축과 베트남 독자 양식.
//   동남아: 기둥 위 마루(고상) + 난간 툇마루 + 낮은 우진각 치마 위로 가파른 맞배를 겹친 지붕,
//           박공 끝의 불꽃 장식(초파)과 금빛 박공판. 버마는 금빛 겹지붕 첨탑(파야탓),
//           크메르는 연맹기부터 사암 기단과 옥수수 탑(프랑), 말레이는 뿔 지붕.
//   베트남: 동아시아 기와지붕이되 황토색 벽, 붉은 옻칠 기둥, 크게 휘어 오른 추녀(다오),
//           큰 건물의 겹처마, 용마루의 해(구슬) 장식, 삼문, 일주사·석탑.

func isSeaStyle(st *ArtStyle) bool { return st.RoofK == RoofTiered }
func isViet(st *ArtStyle) bool     { return st.Civ == "daiviet" }

// seaBase는 동남아 집의 바닥(고상 기둥 또는 크메르 사암 기단)과 벽을 짓고, 벽 영역과 벽 시작 높이를 돌려준다.
func seaBase(m *Mesh, st *ArtStyle, age int, x0, y0, x1, y1, h float64, wall RGB) (float64, float64, float64, float64, float64) {
	pile := st.Wood.Scale(0.75)
	deck := st.Wood.Mix(hexc(0xa08060), 0.35)
	stone := st.Civ == "angkor_realm" && age >= 2
	zb := 0.3
	if stone {
		// 라테라이트·사암 기단(층계 둘)과 앞 계단
		lat := hexc(0xa8764e)
		m.SetMat(MatCut)
		m.Box(x0-0.1, y0-0.1, 0, x1+0.12, y1+0.12, 0.14, lat, lat.Scale(1.05))
		m.Box(x0-0.03, y0-0.03, 0.14, x1+0.05, y1+0.05, 0.28, st.Stone, st.Stone.Scale(1.05))
		for i := 0; i < 3; i++ {
			z := float64(i) * 0.09
			m.Box(x1+0.05+float64(2-i)*0.07, (y0+y1)/2-0.18, 0, x1+0.12+float64(2-i)*0.07, (y0+y1)/2+0.18, z+0.09, st.Stone.Scale(0.95), st.Stone)
		}
		zb = 0.28
		m.SetMat(MatCut)
		m.Box(x0, y0, zb, x1, y1, h, st.Stone, st.Stone)
		return x0, y0, x1, y1, zb
	}
	// 고상 기둥(가새 포함)
	m.SetMat(MatBark)
	nx := int(math.Max(2, math.Round((x1-x0)/0.5)))
	ny := int(math.Max(2, math.Round((y1-y0)/0.5)))
	for i := 0; i <= nx; i++ {
		for j := 0; j <= ny; j++ {
			if i != 0 && i != nx && j != 0 && j != ny {
				continue
			}
			x := x0 + (x1-x0)*float64(i)/float64(nx)
			y := y0 + (y1-y0)*float64(j)/float64(ny)
			m.Rod(v3(x, y, 0), v3(x, y, zb), 0.032, 0.03, 5, pile)
		}
	}
	m.Rod(v3(x1, y0, 0.04), v3(x1, y1, zb-0.04), 0.012, 0.012, 4, pile)
	m.Rod(v3(x0, y1, 0.04), v3(x1, y1, zb-0.04), 0.012, 0.012, 4, pile)
	// 마루 + 앞·옆 툇마루
	m.SetMat(MatPlank)
	m.Box(x0-0.02, y0-0.02, zb-0.05, x1+0.16, y1+0.16, zb, deck.Scale(0.85), deck)
	// 난간
	m.SetMat(MatBark)
	for t := 0.0; t <= 1.0001; t += 0.125 {
		x := x0 + (x1+0.14-x0)*t
		y := y0 + (y1+0.14-y0)*t
		m.Rod(v3(x, y1+0.14, zb), v3(x, y1+0.14, zb+0.1), 0.008, 0.008, 3, pile)
		if math.Abs(y-(y0+y1)/2) > 0.2 {
			m.Rod(v3(x1+0.14, y, zb), v3(x1+0.14, y, zb+0.1), 0.008, 0.008, 3, pile)
		}
	}
	m.Rod(v3(x0, y1+0.14, zb+0.1), v3(x1+0.14, y1+0.14, zb+0.1), 0.01, 0.01, 4, pile)
	// 앞 계단(사다리)
	ym := (y0 + y1) / 2
	m.SetMat(MatPlank)
	for i := 0; i < 3; i++ {
		z := zb - 0.08 - float64(i)*0.09
		x := x1 + 0.2 + float64(i)*0.07
		m.Box(x, ym-0.14, z, x+0.07, ym+0.14, z+0.03, deck.Scale(0.9), deck)
	}
	// 벽(판자)
	m.SetMat(ternMat(st.WallM == MatThatch, MatThatch, MatPlank))
	m.Box(x0+0.04, y0+0.04, zb, x1-0.04, y1-0.04, h, wall, wall)
	return x0 + 0.04, y0 + 0.04, x1 - 0.04, y1 - 0.04, zb
}

// seaRoof: 낮은 우진각 치마 + 가파른 맞배(불꽃 장식 박공) 겹지붕. 큰 건물에는 버마 파야탓이나 크메르 석조 탑을 얹는다.
func seaRoof(m *Mesh, st *ArtStyle, x0, y0, x1, y1, z0 float64, big bool) float64 {
	old := m.SetMat(st.RoofM)
	defer m.SetMat(old)
	w, d := x1-x0, y1-y0
	short := math.Min(w, d)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	if st.Civ == "angkor_realm" && st.Age >= 2 && big {
		// 크메르 석조: 받쳐 쌓은 돌지붕 층 + 가운데 프랑
		m.SetMat(MatCut)
		z := z0
		ins := 0.0
		for i := 0; i < 3; i++ {
			m.Box(x0+ins-0.05, y0+ins-0.05, z, x1-ins+0.05, y1-ins+0.05, z+0.1, st.Stone.Scale(1.04), st.Stone)
			z += 0.1
			ins += short * 0.1
		}
		prang(m, st, cx, cy, z, short*0.22, short*0.95)
		return z - z0 + short*0.95
	}
	edge := st.Roof2
	if edge == (RGB{}) {
		edge = st.Roof.Scale(0.8)
	}
	// 치마 지붕(완만하고 처마가 깊다)
	h1 := short * 0.22
	m.Hip(x0, y0, x1, y1, z0, h1, 0.2, 0.75, st.Roof)
	// 처마 끝 띠(크메르 두 색 기와, 버마 금테)
	m.SetMat(MatFlat)
	o := 0.2
	for _, f := range [][4]float64{{x0 - o, y1 + o, x1 + o, y1 + o}, {x1 + o, y0 - o, x1 + o, y1 + o}} {
		a, b := v3(f[0], f[1], z0-o*0.3), v3(f[2], f[3], z0-o*0.3)
		m.Face(edge, a, b, b.Add(v3(0, 0, 0.035)), a.Add(v3(0, 0, 0.035)))
	}
	m.SetMat(st.RoofM)
	// 위쪽 가파른 맞배
	ins := short * 0.2
	z1 := z0 + h1*0.7
	h2 := short * 0.62 * st.Pitch
	gx0, gy0, gx1, gy1 := x0+ins, y0+ins, x1-ins, y1-ins
	gable := ternRGB(st.Civ == "nusantara", st.Wood, st.Trim)
	alongX := w >= d
	if alongX {
		m.GableX(gx0, gy0, gx1, gy1, z1, h2, 0.08, st.Roof.Scale(1.05), gable)
	} else {
		m.GableY(gx0, gy0, gx1, gy1, z1, h2, 0.08, st.Roof.Scale(1.05), gable)
	}
	// 박공 장식: 금빛 햇살 무늬 + 꼭대기 불꽃(초파) + 박공 테두리 톱니
	gold := hexc(0xd8b040)
	ends := [][2]V3{}
	if alongX {
		for _, x := range []float64{gx0 - 0.08, gx1 + 0.08} {
			ends = append(ends, [2]V3{v3(x, cy, z1+h2), v3(ternF(x < cx, -1, 1), 0, 0)})
		}
	} else {
		for _, y := range []float64{gy0 - 0.08, gy1 + 0.08} {
			ends = append(ends, [2]V3{v3(cx, y, z1+h2), v3(0, ternF(y < cy, -1, 1), 0)})
		}
	}
	m.SetMat(MatFlat)
	for _, e := range ends {
		p, out := e[0], e[1]
		side := v3(-out.Y, out.X, 0)
		base := p.Add(v3(0, 0, -h2*0.75))
		for k := -2; k <= 2; k++ {
			q := base.Add(side.Mul(float64(k) * h2 * 0.12))
			m.Rod(base.Add(out.Mul(0.01)), q.Add(v3(0, 0, h2*0.45)).Add(out.Mul(0.01)), 0.006, 0.004, 3, gold)
		}
		// 초파: 바깥으로 휘어 오른 뿔
		a := p.Add(out.Mul(0.06)).Add(v3(0, 0, 0.08))
		b := a.Add(out.Mul(0.02)).Add(v3(0, 0, 0.12))
		m.SetMat(MatMetal)
		m.Rod(p, a, 0.02, 0.014, 4, gold)
		m.Rod(a, b, 0.014, 0.004, 4, gold)
		// 박공 양 끝 아래 꼬리(나가 꼬리)
		for _, sd := range []float64{-1, 1} {
			lo := p.Add(side.Mul(sd * short * 0.3)).Add(v3(0, 0, -h2*0.95))
			m.Rod(lo, lo.Add(out.Mul(0.06)).Add(v3(0, 0, 0.09)), 0.012, 0.004, 3, gold)
		}
		m.SetMat(MatFlat)
	}
	top := h1*0.7 + h2
	if st.Has(FGoldSpire) && big {
		// 버마 파야탓: 용마루 가운데 금빛 겹지붕 첨탑
		m.SetMat(MatPlank)
		m.Box(cx-short*0.14, cy-short*0.14, z0+top-0.12, cx+short*0.14, cy+short*0.14, z0+top+0.02, st.Trim, st.Trim)
		goldTiers(m, st, cx, cy, z0+top+0.02, short*0.18)
		return top + short*1.4
	}
	return top
}

// seaTC: 동남아 중심 회당(고상 큰 집 + 앞 정자 둘)
func seaTC(m *Mesh, st *ArtStyle, civ *CivData, age int, pc RGB) {
	m.Begin(1)
	hall(m, st, age, 0.85, 0.85, 3.0, 3.0, 1.0, true)
	for _, p := range [][2]float64{{3.25, 0.55}, {0.55, 3.25}} {
		sala(m, st, age, p[0], p[1], 0.33)
	}
	m.Begin(3)
	m.SetMat(MatCloth)
	m.Flag(3.7, 3.7, 0.1, 1.5, pc)
	_ = civ
}

// sala: 기둥 넷의 열린 정자(겹지붕)
func sala(m *Mesh, st *ArtStyle, age int, cx, cy, r float64) {
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Box(cx-r-0.04, cy-r-0.04, 0, cx+r+0.04, cy+r+0.04, 0.08, st.Wood, st.Wood.Scale(1.1))
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Rod(v3(cx+d[0]*r, cy+d[1]*r, 0.08), v3(cx+d[0]*r, cy+d[1]*r, 0.55), 0.025, 0.025, 5, st.Trim)
	}
	m.Begin(2)
	if st.Has(FHornRoof) {
		saddleRoof(m, cx-r, cy-r, cx+r, cy+r, 0.55, 0.4, 0.08, -0.5, st.Roof, st.Wood)
		return
	}
	m.SetMat(st.RoofM)
	m.Hip(cx-r, cy-r, cx+r, cy+r, 0.55, 0.15, 0.12, 0.5, st.Roof)
	m.Pyramid(cx-r*0.6, cy-r*0.6, cx+r*0.6, cy+r*0.6, 0.62, 0.42, st.Roof.Scale(1.05))
	m.SetMat(MatMetal)
	m.Rod(v3(cx, cy, 1.04), v3(cx, cy, 1.22), 0.012, 0.004, 4, hexc(0xd8b040))
}

// seaCastle: 동남아·베트남 성
func seaCastle(m *Mesh, st *ArtStyle, civ *CivData, age int, pc RGB) {
	imp := age >= 3
	gold := hexc(0xd8b040)
	m.Begin(0)
	m.SetMat(MatCut)
	switch {
	case civ.Key == "nusantara":
		// 통나무 목책(코타) + 모서리 망루 + 뿔 지붕 궁전
		m.Box(0.1, 0.1, 0, 3.9, 3.9, 0.06, hexc(0x8a7454), hexc(0x9a8462))
		m.Begin(1)
		m.SetMat(MatBark)
		log := st.Wood.Scale(0.85)
		for t := 0.3; t <= 3.7; t += 0.13 {
			for _, p := range [][2]float64{{t, 0.3}, {t, 3.7}, {0.3, t}, {3.7, t}} {
				if p[0] > 3.5 && p[1] > 1.6 && p[1] < 2.4 {
					continue // 문
				}
				hh := 0.85 + 0.06*math.Sin(t*13)
				m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], hh), 0.06, 0.05, 6, log)
				m.Cone(p[0], p[1], hh, 0.08, 0.05, 5, log)
			}
		}
		for _, p := range [][2]float64{{0.45, 0.45}, {3.55, 0.45}, {3.55, 3.55}, {0.45, 3.55}} {
			m.SetMat(MatBark)
			for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
				m.Rod(v3(p[0]+d[0]*0.25, p[1]+d[1]*0.25, 0), v3(p[0]+d[0]*0.22, p[1]+d[1]*0.22, 1.1), 0.04, 0.035, 5, log)
			}
			m.SetMat(MatPlank)
			m.Box(p[0]-0.3, p[1]-0.3, 1.05, p[0]+0.3, p[1]+0.3, 1.12, st.Wood, st.Wood)
			m.Begin(2)
			saddleRoof(m, p[0]-0.3, p[1]-0.3, p[0]+0.3, p[1]+0.3, 1.12, 0.45, 0.06, -0.5, st.Roof, st.Wood)
			m.Begin(1)
		}
		m.Begin(2)
		hall(m, st, max(age, 2), 1.2, 1.4, 2.8, 2.6, 1.0, true)
	case civ.Key == "angkor_realm":
		// 라테라이트 성벽 + 각 면 가운데 고푸라(탑문) + 가운데 다섯 프랑의 계단 신전
		lat := hexc(0xa8764e)
		m.Box(0.05, 0.05, 0, 3.95, 3.95, 0.06, lat.Scale(0.9), lat)
		m.Begin(1)
		h := 0.75
		t := 0.22
		for _, b := range [][4]float64{{0.3, 0.3, 3.7, 0.3 + t}, {0.3, 3.7 - t, 3.7, 3.7}, {0.3, 0.3, 0.3 + t, 3.7}, {3.7 - t, 0.3, 3.7, 3.7}} {
			m.Box(b[0], b[1], 0, b[2], b[3], h, lat, lat.Scale(1.05))
		}
		m.SetMat(MatCut)
		for _, g := range [][2]float64{{3.6, 2.0}, {2.0, 3.6}, {0.4, 2.0}, {2.0, 0.4}} {
			m.Box(g[0]-0.3, g[1]-0.3, 0, g[0]+0.3, g[1]+0.3, h+0.15, st.Stone, st.Stone)
			prang(m, st, g[0], g[1], h+0.15, 0.22, 0.75)
		}
		m.SetMat(MatFlat)
		m.Face(hexc(0x2a1a14), v3(3.901, 1.85, 0), v3(3.901, 2.15, 0), v3(3.901, 2.15, 0.5), v3(3.901, 2.0, 0.6), v3(3.901, 1.85, 0.5))
		m.Begin(2)
		m.SetMat(MatCut)
		z := 0.0
		for i := 0; i < 3; i++ {
			f := float64(i) * 0.28
			m.Box(1.0+f, 1.0+f, z, 3.0-f, 3.0-f, z+0.3, st.Stone.Scale(1.0-0.03*float64(i)), st.Stone.Scale(1.05))
			z += 0.3
		}
		m.Face(st.Stone.Scale(0.85), v3(3.01, 1.85, 0), v3(3.01, 2.15, 0), v3(2.45, 2.15, 0.9), v3(2.45, 1.85, 0.9))
		m.Begin(3)
		prang(m, st, 2.0, 2.0, z, 0.3, ternF(imp, 1.5, 1.2))
		for _, p := range [][2]float64{{1.75, 1.75}, {2.25, 1.75}, {2.25, 2.25}, {1.75, 2.25}} {
			prang(m, st, p[0], p[1], z, 0.13, 0.75)
		}
	case civ.Key == "daiviet":
		// 벽돌 성채 + 오문(午門)식 성문 누각(돌 기단 위 겹지붕 누각)
		brick := hexc(0x9a7a5a)
		m.Box(0.05, 0.05, 0, 3.95, 3.95, 0.06, brick.Scale(0.9), brick)
		m.Begin(1)
		m.SetMat(MatBrick)
		h := 0.8
		t := 0.26
		for _, b := range [][4]float64{{0.3, 0.3, 3.7, 0.3 + t}, {0.3, 3.7 - t, 3.7, 3.7}, {0.3, 0.3, 0.3 + t, 3.7}, {3.7 - t, 0.3, 3.7, 3.7}} {
			m.Box(b[0], b[1], 0, b[2], b[3], h, brick, brick.Scale(1.05))
		}
		m.Crenel(0.3, 0.3, 3.7, 3.7, h, 0.08, brick)
		// 모서리 능보
		for _, p := range [][2]float64{{0.35, 0.35}, {3.65, 0.35}, {3.65, 3.65}, {0.35, 3.65}} {
			m.Box(p[0]-0.3, p[1]-0.3, 0, p[0]+0.3, p[1]+0.3, h+0.08, brick, brick)
		}
		// 성문 누각
		m.Begin(2)
		m.SetMat(MatCut)
		gb := st.Stone.Mix(hexc(0x8a7a6a), 0.3)
		m.Box(2.9, 1.2, 0, 3.9, 2.8, 0.95, gb, gb)
		m.SetMat(MatFlat)
		for _, y := range []float64{1.5, 2.0, 2.5} {
			m.Face(hexc(0x2a1a14), v3(3.901, y-0.1, 0), v3(3.901, y+0.1, 0), v3(3.901, y+0.1, 0.4), v3(3.901, y, 0.48), v3(3.901, y-0.1, 0.4))
		}
		pav := NewMesh()
		pav.Edges = true
		hall(pav, st, max(age, 2), 3.05, 1.35, 3.75, 2.65, 0.5, true)
		pav.Transform(func(p V3) V3 { return p.Add(v3(0, 0, 0.95)) })
		m.Append(pav)
		m.Begin(2)
		hall(m, st, max(age, 2), 1.0, 1.0, 2.6, 2.6, 0.95, true)
	default:
		// 버마: 붉은 벽돌 성벽 + 연꽃 봉오리 성가퀴 + 겹지붕 첨탑 성문, 가운데 궁전
		brick := hexc(0xa85a3e)
		m.Box(0.05, 0.05, 0, 3.95, 3.95, 0.06, brick.Scale(0.9), brick)
		m.Begin(1)
		m.SetMat(MatBrick)
		h := 0.8
		t := 0.24
		for _, b := range [][4]float64{{0.3, 0.3, 3.7, 0.3 + t}, {0.3, 3.7 - t, 3.7, 3.7}, {0.3, 0.3, 0.3 + t, 3.7}, {3.7 - t, 0.3, 3.7, 3.7}} {
			m.Box(b[0], b[1], 0, b[2], b[3], h, brick, brick.Scale(1.05))
		}
		m.SetMat(MatCut)
		for tt := 0.4; tt < 3.65; tt += 0.22 {
			for _, p := range [][2]float64{{tt, 3.6}, {3.6, tt}, {tt, 0.4}, {0.4, tt}} {
				m.Lathe(p[0], p[1], h, 0.16, [][2]float64{{0, 0.05}, {0.5, 0.06}, {1, 0}}, 6, brick.Scale(1.08), false)
			}
		}
		for _, g := range [][2]float64{{3.55, 2.0}, {2.0, 3.55}} {
			m.SetMat(MatBrick)
			m.Box(g[0]-0.28, g[1]-0.28, 0, g[0]+0.28, g[1]+0.28, h+0.2, brick, brick)
			goldTiers(m, st, g[0], g[1], h+0.2, 0.26)
		}
		m.Begin(2)
		hall(m, st, max(age, 2), 1.2, 1.2, 2.8, 2.8, 0.9, true)
	}
	m.Begin(4)
	m.SetMat(MatCloth)
	m.Flag(0.45, 0.45, 0.9, 1.0, pc)
	if imp {
		m.Flag(3.55, 3.55, 0.9, 1.0, pc)
	}
	_ = gold
}

// ---- 베트남 ----

// vietRoofExtras: 크게 휘어 오른 추녀(다오), 용마루 가운데 해(구슬) 장식, 큰 건물의 겹처마
func vietRoofExtras(m *Mesh, st *ArtStyle, x0, y0, x1, y1, z0, h float64, big bool) {
	old := m.SetMat(MatTile)
	defer m.SetMat(old)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	if big {
		// 아래 처마(겹처마): 벽 가운데 높이에 두른 짧은 기와 처마
		zz := z0 - 0.3
		lo := 0.24
		m.Hip(x0-0.02, y0-0.02, x1+0.02, y1+0.02, zz, 0.16, lo, 0.9, st.Roof.Scale(0.95))
		eaveTips(m, x0-lo-0.02, y0-lo-0.02, x1+lo+0.02, y1+lo+0.02, zz-lo*0.3, 1.2, st.Roof)
	}
	// 해(구슬)와 불꽃
	m.SetMat(MatMetal)
	p := v3(cx, cy, z0+h+0.04)
	m.Sphere(p.X, p.Y, p.Z+0.04, 0.045, 8, hexc(0xd8b040))
	for i := 0; i < 5; i++ {
		a := float64(i)/5*2*math.Pi + 0.3
		m.Rod(p.Add(v3(0, 0, 0.04)), p.Add(v3(math.Cos(a)*0.08, math.Sin(a)*0.08, 0.1)), 0.008, 0.002, 3, hexc(0xe8c050))
	}
}

// vietPagoda: 팔각 7층 석탑(티엔무)
func vietPagoda(m *Mesh, st *ArtStyle, cx, cy float64, n int) {
	old := m.SetMat(MatPlaster)
	defer m.SetMat(old)
	z := 0.0
	r := 0.32
	for i := 0; i < n; i++ {
		hh := 0.28 - float64(i)*0.015
		m.Prism(cx, cy, z, hh, r, 8, st.Wall)
		m.SetMat(MatFlat)
		for k := 0; k < 8; k += 2 {
			a := float64(k)/8*2*math.Pi + math.Pi/8
			q := v3(cx+math.Cos(a)*r*1.0, cy+math.Sin(a)*r*1.0, z+hh*0.3)
			t := v3(-math.Sin(a), math.Cos(a), 0).Mul(0.03)
			m.Face(hexc(0x2a1a14), q.Sub(t), q.Add(t), q.Add(t).Add(v3(0, 0, hh*0.45)), q.Sub(t).Add(v3(0, 0, hh*0.45)))
		}
		m.SetMat(MatTile)
		m.Prism(cx, cy, z+hh, 0.03, r*1.25, 8, st.Roof)
		m.SetMat(MatPlaster)
		z += hh + 0.03
		r *= 0.9
	}
	m.SetMat(MatMetal)
	m.Lathe(cx, cy, z, 0.35, [][2]float64{{0, 0.08}, {0.3, 0.05}, {1, 0}}, 8, hexc(0xd8b040), false)
}

// vietMonastery: 연못 위 외기둥 정자(일주사) + 팔각 석탑 + 작은 법당
func vietMonastery(m *Mesh, st *ArtStyle, age int) {
	imp := age >= 3
	m.Begin(0)
	m.SetMat(MatFlat)
	// 연못
	var pts []V3
	for i := 0; i < 16; i++ {
		a := float64(i) / 16 * 2 * math.Pi
		pts = append(pts, v3(1.0+math.Cos(a)*0.62, 2.0+math.Sin(a)*0.62, 0.012))
	}
	m.Face(hexc(0x3a6a7a), pts...)
	m.Begin(1)
	m.SetMat(MatCut)
	m.Cylinder(1.0, 2.0, 0, 0.55, 0.11, 10, st.Stone)
	m.SetMat(MatPlank)
	m.Box(0.7, 1.7, 0.55, 1.3, 2.3, 0.62, st.Trim, st.Trim)
	m.Box(0.75, 1.75, 0.62, 1.25, 2.25, 0.95, st.Wall, st.Wall)
	m.SetMat(MatTile)
	m.CurvedHip(0.75, 1.75, 1.25, 2.25, 0.95, 0.3, 0.08, st.Roof)
	eaveTips(m, 0.55, 1.55, 1.45, 2.45, 0.99, 1.5, st.Roof)
	// 석탑
	m.Begin(2)
	vietPagoda(m, st, 2.45, 0.75, ternI(imp, 7, 5))
	// 작은 법당
	m.Begin(1)
	hall(m, st, max(age, 2), 1.7, 1.6, 2.8, 2.6, 0.6, false)
}

func ternI(c bool, a, b int) int {
	if c {
		return a
	}
	return b
}

// vietTamQuan: 중심 회당 앞 삼문(세 칸 문, 가운데가 높은 겹지붕)
func vietTamQuan(m *Mesh, st *ArtStyle, x, ym float64) {
	old := m.SetMat(MatPlaster)
	defer m.SetMat(old)
	for i, dy := range []float64{-0.45, 0, 0.45} {
		hh := 0.5
		w := 0.18
		if i == 1 {
			hh, w = 0.7, 0.22
		}
		y := ym + dy
		m.SetMat(MatPlaster)
		m.Box(x-0.1, y-w, 0, x+0.1, y-w+0.06, hh, st.Wall, st.Wall)
		m.Box(x-0.1, y+w-0.06, 0, x+0.1, y+w, hh, st.Wall, st.Wall)
		m.SetMat(MatPlank)
		m.Box(x-0.11, y-w, hh-0.08, x+0.11, y+w, hh, st.Trim, st.Trim)
		m.SetMat(MatTile)
		m.CurvedHip(x-0.12, y-w-0.02, x+0.12, y+w+0.02, hh, 0.18, 0.05, st.Roof)
	}
}

// vietHouse: 붉은 기둥 툇마루 + 황토 벽 + 휜 기와지붕의 베트남 집
func vietHouse(m *Mesh, st *ArtStyle, age int) {
	if age == 0 {
		return
	}
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(0.2, 0.3, 0, 1.8, 1.7, 0.1, st.Stone, st.Stone)
	m.SetMat(MatPlaster)
	h := 0.5
	m.Box(0.3, 0.4, 0.1, 1.45, 1.6, h, st.Wall, st.Wall)
	opening(m, st, wface{'x', 1.45}, 1.0, 0.1, 0.42, 0.22, false, true)
	opening(m, st, wface{'y', 1.6}, 0.85, 0.22, 0.4, 0.12, false, false)
	m.SetMat(MatPlank)
	for _, y := range []float64{0.45, 0.85, 1.15, 1.55} {
		m.Rod(v3(1.72, y, 0.1), v3(1.72, y, h), 0.03, 0.03, 6, st.Trim)
	}
	m.Begin(2)
	m.SetMat(MatTile)
	m.CurvedHip(0.3, 0.4, 1.75, 1.6, h, 0.45, 0.1, st.Roof)
	eaveTips(m, 0.14, 0.24, 1.91, 1.76, h+0.09, st.Upturn, st.Roof)
}

// malayMosque: 말레이 겹 피라미드 지붕 모스크(데막식) + 벽돌 미너렛(쿠두스식)
func malayMosque(m *Mesh, st *ArtStyle, age int) {
	imp := age >= 3
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(0.3, 0.3, 0, 2.5, 2.5, 0.18, st.Stone, st.Stone)
	m.SetMat(MatPlank)
	w := st.Wood.Mix(hexc(0xa08060), 0.3)
	m.Box(0.5, 0.5, 0.18, 2.3, 2.3, 0.62, w, w)
	opening(m, st, wface{'x', 2.3}, 1.4, 0.18, 0.5, 0.22, true, true)
	for _, u := range []float64{0.9, 1.9} {
		opening(m, st, wface{'y', 2.3}, u, 0.28, 0.5, 0.14, true, false)
	}
	m.Begin(2)
	m.SetMat(MatSlate)
	z := 0.62
	r := 1.05
	tiers := 3
	if imp {
		tiers = 4
	}
	for i := 0; i < tiers; i++ {
		hh := 0.3 - float64(i)*0.03
		m.Hip(1.4-r, 1.4-r, 1.4+r, 1.4+r, z, hh, 0.12, 0.0, st.Roof.Scale(1.0-0.04*float64(i)))
		z += hh * 0.75
		m.SetMat(MatPlank)
		m.Box(1.4-r*0.55, 1.4-r*0.55, z, 1.4+r*0.55, 1.4+r*0.55, z+0.1, w, w)
		m.SetMat(MatSlate)
		z += 0.1
		r *= 0.62
	}
	m.Pyramid(1.4-r, 1.4-r, 1.4+r, 1.4+r, z, 0.3, st.Roof)
	m.SetMat(MatMetal)
	m.Lathe(1.4, 1.4, z+0.28, 0.22, [][2]float64{{0, 0.05}, {0.5, 0.06}, {1, 0}}, 8, hexc(0xd8b040), false)
	// 벽돌 미너렛(힌두-자와 탑 모양)
	m.Begin(1)
	m.SetMat(MatBrick)
	br := hexc(0xa85a3e)
	m.Box(2.45, 2.45, 0, 2.85, 2.85, 1.2, br, br)
	for zz := 0.3; zz < 1.2; zz += 0.3 {
		m.Box(2.42, 2.42, zz, 2.88, 2.88, zz+0.04, br.Scale(1.1), br.Scale(1.1))
	}
	m.SetMat(MatSlate)
	m.Hip(2.45, 2.45, 2.85, 2.85, 1.2, 0.2, 0.06, 0, st.Roof)
	m.Pyramid(2.55, 2.55, 2.75, 2.75, 1.38, 0.2, st.Roof)
}
