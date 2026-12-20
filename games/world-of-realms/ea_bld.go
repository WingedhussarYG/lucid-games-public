package main

import "math"

// 동아시아 문명별 견본 건물. eaSampleMesh가 처리하면 true.
// 사료 요약(견본 조사): 중국=붉은 담·황유리·벽돌 성 문루·누각식 벽돌탑, 조선=흰 양성·석간주·뇌록 단청·
// 석탑·돌 읍성과 옹성, 일본=석축 위 천수각·흰 벽·노송 껍질·목조 5층탑, 금=송식 전각+통나무집·
// 따로 선 굴뚝·판축, 요=동향·큰 두공·밀첨탑·판축·천막, 촉=돌 쌍궐·간란집, 위=업성 판축 고대,
// 오=석두성·목책·혼병 누각. 촉·위·오는 한대식 곧은 지붕.
func eaSampleMesh(m *Mesh, k BKind, civ *CivData, st *ArtStyle, age int, pc RGB) bool {
	c := eaCivOf(civ)
	if c == nil {
		return false
	}
	key := civ.Key
	if alias, ok := samgukLayout60[key]; ok {
		key = alias // 삼국은 배치만 빌리고 색·지붕·기단은 자기 것(eaCivs)
	}
	switch k {
	case BTownCenter:
		eaTC(m, c, key, st, pc, civ)
	case BHouse:
		if !eaHouse(m, c, key, st, civ, age) {
			return false
		}
	case BBarracks:
		eaBarracks(m, c, key, st, pc)
	case BMarket:
		eaMarket(m, c, key, st, pc)
	case BMonastery:
		eaTemple(m, c, key, st)
	case BCastle:
		eaCastle(m, c, key, st, pc)
	case BTower:
		eaTower(m, c, key, st, pc)
	case BBlacksmith:
		eaSmithy(m, c, key, st)
	default:
		return eaExtraMesh(m, k, c, key, st, pc)
	}
	return true
}

// pave: 마당 포석(낮은 판 + 줄눈)
func pave(m *Mesh, x0, y0, x1, y1 float64, c RGB) {
	m.Begin(0)
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	m.Box(x0, y0, 0, x1, y1, 0.012, c, c)
}

func minorOf(c *eaCiv, f func(*eaRoofP)) *eaRoofP { return roofWith(c.minor, f) }
func hallOf(c *eaCiv, f func(*eaRoofP)) *eaRoofP  { return roofWith(c.hall, f) }

// ---- 중심 회당 ----
func eaTC(m *Mesh, c *eaCiv, key string, st *ArtStyle, pc RGB, civ *CivData) {
	switch key {
	case "zhongyuan":
		// 흰 돌난간 2단 기단 위 겹처마 우진각(황유리) + 곁채 + 붉은 담과 문
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb8b4aa))
		m.Begin(1)
		eaBase(m, c, 0.45, 0.45, 2.95, 2.45, 0.14, true)
		lower := hallOf(c, func(p *eaRoofP) { p.form, p.o, p.pitch = eaHip, 0.24, 0.55 })
		upper := hallOf(c, func(p *eaRoofP) { p.form, p.pitch = eaHip, 0.95 })
		cc := *c
		eaHall2Story(m, &cc, lower, upper, 0.65, 0.65, 2.75, 2.2, 0.3, 0.58, 0.3, 0.3)
		side := hallOf(c, func(p *eaRoofP) { p.o, p.pitch, p.figs, p.ridgeH = 0.2, 0.9, 2, 0.05 })
		eaHall2(m, c, side, 3.1, 0.35, 3.7, 2.0, 0.1, 0.5, false)
		m.Begin(1)
		yel := hexc(0xd8a830)
		eaFence(m, 4, v3(0.2, 3.78, 0), v3(1.55, 3.78, 0), 0.34, 0.08, c.wall, yel)
		eaFence(m, 4, v3(2.45, 3.78, 0), v3(3.8, 3.78, 0), 0.34, 0.08, c.wall, yel)
		eaFence(m, 4, v3(3.8, 2.3, 0), v3(3.8, 3.78, 0), 0.34, 0.08, c.wall, yel)
		gate := hallOf(c, func(p *eaRoofP) { p.o, p.pitch, p.figs, p.ridgeH = 0.16, 0.8, 0, 0.045 })
		eaHall2(m, c, gate, 1.55, 3.55, 2.45, 3.95, 0.08, 0.42, false)
	case "haedong":
		// 2단 월대 위 중층 팔작(흰 양성) + 회랑(행각) + 정문 + 품계석
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc4beb0))
		m.Begin(1)
		eaBase(m, c, 0.4, 0.4, 2.95, 2.55, 0.1, true)
		cc := *c
		lower := hallOf(c, func(p *eaRoofP) { p.o, p.pitch, p.gableV, p.figs = 0.26, 0.6, 0.6, 0 })
		upper := hallOf(c, func(p *eaRoofP) { p.pitch = 0.9 })
		eaHall2Story(m, &cc, lower, upper, 0.65, 0.65, 2.7, 2.25, 0.26, 0.55, 0.3, 0.28)
		// 행각: 앞(+y)과 옆(+x)을 두르는 낮은 맞배 회랑, 앞 가운데 정문
		hg := minorOf(c, func(p *eaRoofP) { p.o, p.pitch = 0.14, 0.75 })
		eaHall2(m, c, hg, 3.25, 0.2, 3.7, 3.25, 0.06, 0.38, false)
		eaHall2(m, c, hg, 0.2, 3.3, 1.45, 3.75, 0.06, 0.38, false)
		eaHall2(m, c, hg, 2.55, 3.3, 3.7, 3.75, 0.06, 0.38, false)
		gate := hallOf(c, func(p *eaRoofP) { p.o, p.pitch, p.figs, p.ridgeH, p.liftL = 0.18, 0.85, 0, 0.045, 0.5 })
		eaHall2(m, c, gate, 1.45, 3.25, 2.55, 3.8, 0.1, 0.5, false)
		// 품계석은 후기 조선 장면에만 둔다. 신라의 중문 앞은 비운다.
		if civ.Key == "baekje" {
			// Low edging to the central path, with a pair of broad side yards.
			pave(m, .42, 2.58, 1.52, 3.22, hexc(0xb9966b))
			pave(m, 2.37, 2.58, 3.18, 3.22, hexc(0xb9966b))
			m.Begin(1)
			m.SetMat(MatCut)
			for _, x := range []float64{1.58, 2.3} {
				m.Box(x, 2.56, .012, x+.04, 3.24, .045, c.baseC, c.baseC)
			}
		} else if civ.Key == "haedong" && civ.heritageYear >= 1777 {
			// 품계석: 정전 앞 마당 양쪽에 작은 돌 줄
			m.Begin(1)
			m.SetMat(MatCut)
			for i := 0; i < 4; i++ {
				y := 2.75 + 0.12*float64(i)
				for _, x := range []float64{1.2, 2.2} {
					m.Box(x-0.025, y-0.02, 0, x+0.025, y+0.02, 0.07, c.baseC, c.baseC)
				}
			}
		}
	case "nihon":
		// 침전·서원: 노송 껍질 지붕 본채(들린 마루·카라하후 현관) + 건넛복도 + 곁채 + 연못 + 흰 담
		bark := hexc(0x6b4a32)
		hr := hallOf(c, func(p *eaRoofP) {
			p.roof, p.mat, p.orn, p.ridgeH, p.eave = bark, MatSlate, ornNone, 0.07, hexc(0x5a4632)
		})
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8c0ac))
		top := eaHall2(m, c, hr, 0.4, 0.45, 2.6, 2.05, 0.26, 0.6, true)
		_ = top
		m.Begin(3)
		karahafu(m, 1.5, 2.25, 0.4, 0.55, 0.92, 0.26, bark, hexc(0xd8c8a0))
		sr := hallOf(c, func(p *eaRoofP) {
			p.roof, p.mat, p.orn, p.ridgeH, p.o, p.eave = bark, MatSlate, ornNone, 0.05, 0.26, hexc(0x5a4632)
		})
		eaHall2(m, c, sr, 2.85, 0.4, 3.7, 1.5, 0.2, 0.45, false)
		// 건넛복도(지붕 덮인 회랑)
		wr := minorOf(c, func(p *eaRoofP) { p.roof, p.mat, p.o, p.pitch = bark, MatSlate, 0.1, 0.6 })
		cc := *c
		cc.fill = fillJapan
		eaHall2(m, &cc, wr, 2.6, 0.75, 2.85, 1.2, 0.2, 0.32, false)
		// 연못과 돌
		m.Begin(0)
		m.SetMat(MatFlat)
		var pond []V3
		for i := 0; i < 14; i++ {
			a := float64(i) / 14 * 2 * math.Pi
			r := 0.42 + 0.08*math.Sin(a*3)
			pond = append(pond, v3(3.05+math.Cos(a)*r, 3.0+math.Sin(a)*r*0.8, 0.014))
		}
		m.Face(hexc(0x3a6a7a), pond...)
		m.SetMat(MatRock)
		for _, p := range [][3]float64{{2.7, 2.6, 0.07}, {3.4, 3.35, 0.06}, {3.45, 2.7, 0.05}} {
			m.Sphere(p[0], p[1], 0.03, p[2], 6, hexc(0x8a8478))
		}
		m.Begin(1)
		eaFence(m, 0, v3(0.2, 3.8, 0), v3(2.3, 3.8, 0), 0.32, 0.07, c.wall, c.hall.roof)
	case "jurchen_jin":
		// 송식 팔작 전각(회색 기와 + 황유리 마루·치미) + 판축 담 + 통나무집과 따로 선 굴뚝
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb0a690))
		eaHall2(m, c, &c.hall, 0.5, 0.5, 2.9, 2.2, 0.22, 0.68, true)
		m.Begin(1)
		eaFenceRect(m, 2, 0.15, 0.15, 3.85, 3.85, 0.3, 0.12, 0.8, hexc(0xb89a6a), RGB{}, false)
		jurchenLogHouse(m, c, 2.95, 2.55, 3.7, 3.4)
	case "khitan_liao":
		// 동향(정면 +x) 큰 두공·낮은 우진각 전각 + 펠트 천막 둘 + 판축 담(동문)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb8a888))
		eaHall2(m, c, &c.hall, 0.6, 0.4, 2.4, 2.9, 0.2, 0.62, true)
		for _, p := range [][2]float64{{1.0, 3.35}, {2.3, 3.4}} {
			yurt(m, st, p[0], p[1], 0.36, 0.32)
		}
		m.Begin(1)
		eaFenceRect(m, 2, 0.15, 0.15, 3.85, 3.85, 0.3, 0.14, 0.8, c.baseC, RGB{}, true)
	case "shuhan":
		// 판축 기단 위 2층 전각(곧은 우진각) + 앞 돌 쌍궐
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xa89a80))
		lower := hallOf(c, func(p *eaRoofP) { p.pitch, p.o = 0.45, 0.22 })
		eaHall2Story(m, c, lower, &c.hall, 0.6, 0.5, 2.9, 2.1, 0.2, 0.55, 0.38, 0.26)
		m.Begin(2)
		for _, x := range []float64{0.9, 2.6} {
			que(m, x, 3.2, 0.24, 0.16, 0.62, hexc(0xa08a78), c.hall.roof, true)
		}
		m.Begin(1)
		eaFence(m, 2, v3(3.8, 0.2, 0), v3(3.8, 3.8, 0), 0.28, 0.1, c.baseC, RGB{})
	case "caowei":
		// 업성 삼대: 높은 판축 대 위 전각 + 옆 대 + 대를 잇는 공중 회랑(각도)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb8a888))
		m.Begin(1)
		earthTerrace(m, 0.35, 0.4, 2.6, 2.7, 0.62, c.baseC)
		eaHall2(m, c, &c.hall, 0.6, 0.75, 2.35, 2.2, 0.62, 0.5, false)
		earthTerrace(m, 2.95, 0.5, 3.75, 1.4, 0.5, c.baseC)
		pr := hallOf(c, func(p *eaRoofP) { p.o, p.pitch = 0.16, 0.8 })
		eaHall2(m, c, pr, 3.1, 0.65, 3.6, 1.25, 0.5, 0.35, false)
		// 공중 회랑
		m.Begin(2)
		m.SetMat(MatPlank)
		m.Box(2.6, 0.85, 0.56, 2.95, 1.05, 0.6, c.col, c.col)
		for _, x := range []float64{2.68, 2.87} {
			m.Rod(v3(x, 0.86, 0), v3(x, 0.86, 0.56), 0.02, 0.02, 5, c.col)
			m.Rod(v3(x, 1.04, 0), v3(x, 1.04, 0.56), 0.02, 0.02, 5, c.col)
		}
		cr := minorOf(c, func(p *eaRoofP) { p.o, p.pitch = 0.06, 0.6 })
		m.Box(2.6, 0.87, 0.6, 2.95, 1.03, 0.78, c.wall, c.wall)
		eaRoof(m, cr, 2.6, 0.87, 2.95, 1.03, 0.78)
		// 대로 오르는 경사로
		m.Begin(1)
		m.SetMat(MatMud)
		m.Face(c.baseC.Scale(0.9), v3(1.25, 2.8, 0), v3(1.75, 2.8, 0), v3(1.75, 2.45, 0.62), v3(1.25, 2.45, 0.62))
		m.Face(c.baseC.Scale(0.8), v3(1.75, 2.8, 0), v3(1.75, 2.45, 0.62), v3(1.75, 2.45, 0))
	case "dongwu":
		// Low granaries and a waterside walk. Keep the high tower for the wonder.
		pave(m, .15, .15, 3.85, 3.85, hexc(0xa89a80))
		eaHall2(m, c, &c.hall, .44, .5, 2.59, 1.83, .2, .59, true)
		roof := minorOf(c, func(p *eaRoofP) { p.o = .12; p.pitch = .54 })
		eaHall2(m, c, roof, .35, 2.25, 2.94, 2.66, .11, .35, false)
		m.Begin(1)
		water(m, v3(.14, 3, .022), v3(3.69, 3, .022), v3(3.69, 3.68, .022), v3(.14, 3.68, .022))
		m.SetMat(MatPlank)
		for i := 0; i < 12; i++ {
			x := .32 + float64(i)*.26
			m.Box(x, 2.79, .02, x+.25, 3.2, .125, c.col, c.beam)
			if i%2 == 0 {
				m.Cylinder(x, 3.17, .02, .29, .036, 6, c.col)
			}
		}
		for _, p := range [][2]float64{{3.2, 0.6}, {3.2, 1.25}} {
			granary(m, p[0], p[1], 0.24, 0.38, c)
		}
		m.Begin(1)
		eaFence(m, 3, v3(3.75, 1.8, 0), v3(3.75, 3.8, 0), 0.42, 0.05, hexc(0x6a5034), RGB{})
		eaFence(m, 3, v3(0.2, 3.75, 0), v3(3.75, 3.75, 0), 0.42, 0.05, hexc(0x6a5034), RGB{})
	}
	m.Begin(4)
	m.SetMat(MatCloth)
	m.Flag(3.7, 3.7, 0.1, 1.5, pc)
}

// karahafu: 가운데가 둥글게 솟고 양끝이 휘어 내려오는 현관 지붕(카라하후). 앞면 +y.
func karahafu(m *Mesh, cx, y0, w, d, z0, zp float64, roof, trim RGB) {
	defer m.primBegin().primEnd()
	old := m.SetMat(MatSlate)
	defer m.SetMat(old)
	H := w * 0.55
	prof := func(u float64) float64 { // u -1..1
		a := math.Abs(u)
		return H * (0.5 + 0.5*math.Cos(math.Pi*math.Min(1, a))) * (1 - 0.15*a)
	}
	nu, nv := 12, 3
	pt := func(i, j int) V3 {
		u := -1 + 2*float64(i)/float64(nu)
		v := float64(j) / float64(nv)
		return v3(cx+u*w*(1+0.15*v), y0-0.05+d*v*1.15, z0+prof(u)-0.02*v)
	}
	for i := 0; i < nu; i++ {
		for j := 0; j < nv; j++ {
			m.Face(roof, pt(i, j), pt(i+1, j), pt(i+1, j+1), pt(i, j+1))
		}
	}
	// 앞 박공널(흰·금빛 띠)과 받침 기둥
	m.SetMat(MatPlank)
	for i := 0; i < nu; i++ {
		a, b := pt(i, nv), pt(i+1, nv)
		m.Face(trim, a, b, b.Add(v3(0, 0, -0.035)), a.Add(v3(0, 0, -0.035)))
	}
	for _, x := range []float64{cx - w*0.85, cx + w*0.85} {
		m.Rod(v3(x, y0+d*0.95, zp), v3(x, y0+d*0.95, z0), 0.022, 0.022, 6, hexc(0x5a4632))
	}
}

// earthTerrace: 판축 고대(층층 줄 + 위 가장자리)
func earthTerrace(m *Mesh, x0, y0, x1, y1, h float64, c RGB) {
	old := m.SetMat(MatMud)
	defer m.SetMat(old)
	m.Frustum((x0+x1)/2, (y0+y1)/2, 0, h, (x1-x0)/2*1.41*1.04, (x1-x0)/2*1.41, 4, c) // 대충의 경사
	m.Box(x0, y0, 0, x1, y1, h, c, c.Scale(1.06))
	m.SetMat(MatFlat)
	for z := 0.06; z < h-0.02; z += 0.06 {
		wface{'y', y1}.quad(m, c.Scale(0.85), x0, z, x1, z+0.006, 0.003)
		wface{'x', x1}.quad(m, c.Scale(0.85), y0, z, y1, z+0.006, 0.003)
	}
}

// wuBirds: 오 혼병 누각 지붕 위 새 장식
func wuBirds(m *Mesh, cx, cy, z, r float64) {
	m.Begin(5)
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	for i := 0; i < 5; i++ {
		a := float64(i)/5*2*math.Pi + 0.3
		p := v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, z-0.12-0.04*float64(i%2))
		m.Sphere(p.X, p.Y, p.Z+0.03, 0.025, 5, hexc(0xc8c0a0))
		m.Rod(p.Add(v3(0, 0, 0.03)), p.Add(v3(math.Cos(a)*0.04, math.Sin(a)*0.04, 0.05)), 0.012, 0.006, 4, hexc(0xc8c0a0))
	}
}

// granary: 둥근 곡식 창고(곧은 원뿔 초가)
func granary(m *Mesh, cx, cy, r, h float64, c *eaCiv) {
	m.Begin(1)
	old := m.SetMat(MatMud)
	defer m.SetMat(old)
	m.Cylinder(cx, cy, 0, h, r, 12, c.wall.Scale(0.95))
	m.SetMat(MatFlat)
	m.Face(hexc(0x2a2018), v3(cx+r*0.98, cy-0.04, h*0.55), v3(cx+r*0.98, cy+0.04, h*0.55), v3(cx+r*0.98, cy+0.04, h*0.8), v3(cx+r*0.98, cy-0.04, h*0.8))
	m.Begin(2)
	m.SetMat(MatTile)
	m.Cone(cx, cy, h, r*0.9, r*1.3, 12, c.hall.roof)
}

// jurchenLogHouse: 통나무집 + 벽 밖에 따로 선 굴뚝(낮은 고래로 잇는다)
func jurchenLogHouse(m *Mesh, c *eaCiv, x0, y0, x1, y1 float64) {
	m.Begin(1)
	m.SetMat(MatLog)
	wood := hexc(0x7a5a3a)
	m.Box(x0, y0, 0, x1, y1, 0.32, wood, wood)
	m.SetMat(MatFlat)
	wface{'y', y1}.quad(m, hexc(0x2a2018), x0+0.1, 0, x0+0.24, 0.24, 0.004)
	wface{'y', y1}.quad(m, hexc(0xd8d0b8), x1-0.25, 0.14, x1-0.1, 0.25, 0.004)
	m.Begin(2)
	eaRoof(m, &c.minor, x0, y0, x1, y1, 0.32)
	// 굴뚝: 집 옆 땅에 따로
	m.Begin(1)
	m.SetMat(MatMud)
	gx, gy := x1+0.08, (y0+y1)/2
	m.Box(x1, gy-0.04, 0, gx, gy+0.04, 0.08, hexc(0x8a7a60), hexc(0x8a7a60))
	m.Cylinder(gx+0.04, gy, 0, 0.62, 0.06, 8, hexc(0x8a7a60))
	m.Cylinder(gx+0.04, gy, 0.62, 0.04, 0.075, 8, hexc(0x6a5a48))
}

// ---- 집 ----
func eaHouse(m *Mesh, c *eaCiv, key string, st *ArtStyle, civ *CivData, age int) bool {
	switch key {
	case "nihon":
		// 마치야: 돌로 누른 널지붕 + 격자 앞면(고시) + 노렌
		m.Begin(1)
		m.SetMat(MatPlaster)
		m.Box(0.35, 0.4, 0, 1.65, 1.6, 0.52, c.wall, c.wall)
		m.SetMat(MatPlank)
		f := wface{'y', 1.6}
		f.quad(m, hexc(0x4a3a2a), 0.35, 0, 1.65, 0.36, 0.006)
		for u := 0.4; u < 1.62; u += 0.045 {
			f.quad(m, hexc(0x2a2018), u-0.008, 0.02, u+0.008, 0.34, 0.01)
		}
		m.SetMat(MatCloth)
		f.quad(m, hexc(0x2a3a5a), 0.9, 0.22, 1.25, 0.36, 0.014)
		shinkabe(m, st, 0.35, 0.4, 1.65, 1.6, 0.36, 0.52)
		m.Begin(2)
		rp := minorOf(c, func(p *eaRoofP) { p.mat, p.roof, p.o, p.pitch = MatPlank, hexc(0x7a6650), 0.16, 0.5 })
		eaRoof(m, rp, 0.35, 0.4, 1.65, 1.6, 0.52)
		// 지붕 누름돌
		m.Begin(3)
		m.SetMat(MatRock)
		for i := 0; i < 5; i++ {
			for _, y := range []float64{0.72, 1.28} {
				x := 0.45 + 0.25*float64(i)
				z := 0.52 + 0.18*(1-math.Abs(y-1.0)/0.6)
				m.Sphere(x, y, z+0.03, 0.035, 5, hexc(0x8a8478))
			}
		}
	case "zhongyuan":
		// 사합원: 회색 벽돌 담 안에 홑처마 회색 맞배 셋(ㄷ자)
		m.Begin(1)
		pave(m, 0.2, 0.2, 1.8, 1.8, hexc(0xa8a49a))
		rp := &c.minor
		cc := *c
		cc.base, cc.baseC, cc.wall, cc.brk, cc.fill = baseBrick, hexc(0x8a8680), hexc(0x8a8a86), 0, fillChina
		eaHall2(m, &cc, rp, 0.25, 0.25, 1.75, 0.8, 0.05, 0.42, false)
		eaHall2(m, &cc, rp, 0.25, 0.85, 0.7, 1.75, 0.05, 0.36, false)
		m.Begin(1)
		eaFence(m, 0, v3(0.75, 1.75, 0), v3(1.75, 1.75, 0), 0.3, 0.07, hexc(0x8a8a86), eaGray)
		eaFence(m, 0, v3(1.75, 0.85, 0), v3(1.75, 1.75, 0), 0.3, 0.07, hexc(0x8a8a86), eaGray)
	case "haedong":
		// ㄱ자 기와 한옥: 안채 + 꺾인 날개, 장대석 기단, 낮은 굴뚝
		rp := hallOf(c, func(p *eaRoofP) {
			p.o, p.pitch, p.orn, p.figs, p.ridge, p.ridgeH, p.liftL = 0.2, 0.85, ornNone, 0, RGB{}, 0.045, 0.6
		})
		cc := *c
		cc.brk = 0
		eaHall2(m, &cc, rp, 0.25, 0.3, 1.75, 0.95, 0.12, 0.42, false)
		eaHall2(m, &cc, rp, 1.1, 0.95, 1.75, 1.75, 0.12, 0.42, false)
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(0.3, 1.5, 0, 0.42, 1.62, 0.3, hexc(0x8a8478), hexc(0x6a645a))
	case "shuhan":
		// 간란집: 아래층 기둥 사이 가축 칸, 위층 살림(곧은 맞배)
		m.Begin(1)
		m.SetMat(MatPlank)
		for _, p := range [][2]float64{{0.35, 0.45}, {1.65, 0.45}, {0.35, 1.55}, {1.65, 1.55}, {1.0, 1.55}, {1.65, 1.0}} {
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 0.3), 0.03, 0.03, 6, c.col)
		}
		m.SetMat(MatBark)
		for x := 0.45; x < 1.6; x += 0.1 {
			m.Rod(v3(x, 1.5, 0), v3(x, 1.5, 0.2), 0.012, 0.012, 4, hexc(0x8a6a48))
		}
		m.SetMat(MatPlank)
		m.Box(0.28, 0.38, 0.3, 1.72, 1.62, 0.34, c.col, c.col.Scale(1.3))
		cc := *c
		cc.brk = 0.03
		top := eaBody(m, &cc, 0.35, 0.45, 1.65, 1.55, 0.34, 0.74, false)
		m.Begin(2)
		eaRoof(m, &c.minor, 0.35, 0.45, 1.65, 1.55, top)
	case "caowei":
		// 한대 도루 명기 같은 2층 망루집
		cc := *c
		cc.brk = 0.03
		m.Begin(1)
		eaBase(m, &cc, 0.4, 0.4, 1.6, 1.6, 0.06, false)
		top := eaBody(m, &cc, 0.4, 0.4, 1.6, 1.6, 0.06, 0.46, false)
		m.Begin(2)
		lr := hallOf(c, func(p *eaRoofP) { p.o, p.pitch, p.orn, p.ridgeH = 0.16, 0.4, ornNone, 0.015 })
		lh := eaRoof(m, lr, 0.4, 0.4, 1.6, 1.6, top)
		m.Begin(3)
		top2 := eaBody(m, &cc, 0.6, 0.6, 1.4, 1.4, top+lh*0.4, top+lh*0.4+0.32, false)
		m.Begin(4)
		eaRoof(m, hallOf(c, func(p *eaRoofP) { p.o = 0.16 }), 0.6, 0.6, 1.4, 1.4, top2)
	case "dongwu":
		// 물가 말뚝 위 집(곧은 맞배)
		m.Begin(1)
		m.SetMat(MatBark)
		for _, p := range [][2]float64{{0.3, 0.4}, {1.7, 0.4}, {0.3, 1.6}, {1.7, 1.6}, {1.0, 1.6}, {1.7, 1.0}, {1.0, 0.4}, {0.3, 1.0}} {
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 0.22), 0.028, 0.028, 5, hexc(0x5a4a38))
		}
		m.SetMat(MatPlank)
		m.Box(0.25, 0.35, 0.22, 1.75, 1.65, 0.26, hexc(0x6a5038), hexc(0x8a6a48))
		cc := *c
		cc.brk = 0.03
		top := eaBody(m, &cc, 0.35, 0.45, 1.65, 1.55, 0.26, 0.66, false)
		m.Begin(2)
		eaRoof(m, minorOf(c, func(p *eaRoofP) { p.o = 0.26 }), 0.35, 0.45, 1.65, 1.55, top)
		m.Begin(0)
		m.SetMat(MatFlat)
		m.Face(hexc(0x3a6a7a), v3(1.4, 1.2, 0.01), v3(2.0, 1.2, 0.01), v3(2.0, 2.0, 0.01), v3(1.2, 2.0, 0.01))
	default:
		return false
	}
	return true
}

// ---- 막사 ----
func eaBarracks(m *Mesh, c *eaCiv, key string, st *ArtStyle, pc RGB) {
	pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb0a890))
	switch key {
	case "zhongyuan":
		// 회색 벽돌 담 안 맞배 긴 집 + 아기(牙旗) + 북
		cc := *c
		cc.wall, cc.fill = hexc(0x8a8a86), fillChina
		eaHall2(m, &cc, &c.minor, 0.3, 0.3, 2.6, 1.15, 0.1, 0.5, false)
		m.Begin(1)
		eaFenceRect(m, 0, 0.15, 0.15, 2.85, 2.85, 0.32, 0.07, 0.7, hexc(0x8a8a86), eaGray, true)
		warDrum(m, 1.0, 2.1, hexc(0xa8302a))
		eaBanners(m, []float64{1.7, 2.0, 2.3}, 2.4, pc, false)
	case "haedong":
		// 맞배 긴 집 + 돌담 + 과녁(활터)
		eaHall2(m, c, &c.minor, 0.3, 0.3, 2.6, 1.1, 0.12, 0.45, false)
		m.Begin(1)
		eaFenceRect(m, 1, 0.15, 0.15, 2.85, 2.85, 0.28, 0.08, 0.7, hexc(0x9a9284), c.minor.roof, true)
		target(m, 0.6, 2.4, 0.32)
		eaBanners(m, []float64{1.6, 2.0}, 2.45, pc, false)
	case "nihon":
		// 흰 회벽 긴 다문 야구라(2층, 아래 검은 판벽) + 노보리 깃발 줄
		ishigaki(m, 0.25, 0.25, 2.75, 1.15, 0.18, 0.08, hexc(0x9a9488))
		cc := *c
		cc.base, cc.fill = baseStone, fillJapan
		rp := hallOf(c, func(p *eaRoofP) { p.form, p.o, p.pitch = eaHipGable, 0.24, 0.8 })
		m.Begin(1)
		top := eaBody(m, &cc, 0.3, 0.3, 2.7, 1.1, 0.18, 0.72, false)
		m.SetMat(MatPlank)
		wface{'y', 1.07}.quad(m, c.lower, 0.3, 0.18, 2.7, 0.42, 0.01)
		m.Begin(2)
		eaRoof(m, rp, 0.3, 0.3, 2.7, 1.1, top)
		eaBanners(m, []float64{0.6, 1.0, 1.4, 1.8, 2.2}, 2.3, pc, true)
	case "jurchen_jin":
		// 목책 + 통나무 긴 집 + 말 매는 말뚝
		jurchenLogHouse(m, c, 0.35, 0.35, 2.2, 1.1)
		m.Begin(1)
		eaFenceRect(m, 3, 0.15, 0.15, 2.85, 2.85, 0.4, 0.05, 0.7, hexc(0x6a5034), RGB{}, true)
		hitchRail(m, 0.5, 2.2, 1.6, hexc(0x6a5034))
		eaBanners(m, []float64{2.3}, 2.4, pc, false)
	case "khitan_liao":
		// 천막 무리 + 목책 + 말 매는 줄
		for _, p := range [][2]float64{{0.7, 0.7}, {1.6, 0.6}, {0.6, 1.6}} {
			yurt(m, st, p[0], p[1], 0.34, 0.3)
		}
		m.Begin(1)
		eaFenceRect(m, 3, 0.15, 0.15, 2.85, 2.85, 0.36, 0.05, 0.7, hexc(0x7a6040), RGB{}, true)
		hitchRail(m, 1.3, 2.3, 1.2, hexc(0x7a6040))
		eaBanners(m, []float64{2.3}, 1.4, pc, false)
	default:
		// 한대: 판축 담 안 곧은 맞배 긴 집 + 작은 망루
		eaHall2(m, c, &c.minor, 0.3, 0.3, 2.3, 1.1, 0.1, 0.48, false)
		m.Begin(1)
		eaFenceRect(m, 2, 0.15, 0.15, 2.85, 2.85, 0.3, 0.1, 0.7, c.baseC, RGB{}, true)
		wangLou(m, c, 2.45, 0.6, 0.18, 2, 0)
		eaBanners(m, []float64{1.0, 1.4}, 2.4, pc, false)
	}
}

// warDrum: 북 받침대 위 큰 북
func warDrum(m *Mesh, x, y float64, c RGB) {
	m.Begin(1)
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	for _, d := range [][2]float64{{-0.1, -0.1}, {0.1, 0.1}, {-0.1, 0.1}, {0.1, -0.1}} {
		m.Rod(v3(x+d[0], y+d[1], 0), v3(x+d[0]*0.5, y+d[1]*0.5, 0.22), 0.012, 0.012, 4, hexc(0x6a3a22))
	}
	m.LatheAxis(v3(x-0.1, y, 0.3), v3(1, 0, 0), 0.2, [][2]float64{{0, 0.11}, {0.5, 0.13}, {1, 0.11}}, 12, c, true)
}

// target: 활터 과녁(널판 + 붉은 테 + 가운데 검은 점)
func target(m *Mesh, x, y, s float64) {
	m.Begin(1)
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	m.Box(x-s*0.5, y-0.02, 0, x+s*0.5, y+0.02, s*1.1, hexc(0xe8e0cc), hexc(0xe8e0cc))
	m.SetMat(MatFlat)
	f := wface{'y', y + 0.02}
	f.quad(m, hexc(0xb8382a), x-s*0.42, s*0.08, x+s*0.42, s*1.02, 0.004)
	f.quad(m, hexc(0xe8e0cc), x-s*0.3, s*0.2, x+s*0.3, s*0.9, 0.006)
	f.quad(m, hexc(0x2a2a2a), x-s*0.1, s*0.45, x+s*0.1, s*0.65, 0.008)
}

// hitchRail: 말 매는 가로대
func hitchRail(m *Mesh, x, y, l float64, c RGB) {
	m.Begin(1)
	old := m.SetMat(MatBark)
	defer m.SetMat(old)
	for _, xx := range []float64{x, x + l/2, x + l} {
		m.Rod(v3(xx, y, 0), v3(xx, y, 0.22), 0.018, 0.016, 5, c)
	}
	m.Rod(v3(x, y, 0.2), v3(x+l, y, 0.2), 0.012, 0.012, 4, c)
}

// eaBanners: 깃대 줄(노보리는 세로로 긴 깃발, 아니면 삼각 아기)
func eaBanners(m *Mesh, xs []float64, y float64, pc RGB, nobori bool) {
	m.Begin(3)
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	for _, x := range xs {
		m.SetMat(MatPlank)
		m.Rod(v3(x, y, 0), v3(x, y, 0.85), 0.01, 0.008, 4, hexc(0x3a2a1a))
		m.SetMat(MatCloth)
		if nobori {
			m.Rod(v3(x, y, 0.8), v3(x+0.16, y, 0.8), 0.006, 0.006, 3, hexc(0x3a2a1a))
			m.Face(pc, v3(x+0.005, y, 0.8), v3(x+0.15, y, 0.8), v3(x+0.15, y, 0.35), v3(x+0.005, y, 0.35))
			m.Face(hexc(0xf0ece4), v3(x+0.06, y+0.003, 0.7), v3(x+0.1, y+0.003, 0.7), v3(x+0.1, y+0.003, 0.55), v3(x+0.06, y+0.003, 0.55))
		} else {
			m.Face(pc, v3(x, y, 0.84), v3(x+0.2, y, 0.76), v3(x, y, 0.6))
			m.Face(pc.Scale(0.8), v3(x, y, 0.6), v3(x+0.08, y, 0.6), v3(x, y, 0.55))
		}
	}
}

// ---- 시장 ----
func eaMarket(m *Mesh, c *eaCiv, key string, st *ArtStyle, pc RGB) {
	pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb0a890))
	// 차양 천: 문명마다 흔한 천 색(중국 남색 무명, 조선 흰 무명, 일본 쪽빛 노렌)
	awn := map[string]RGB{"zhongyuan": hexc(0x2e4a72), "haedong": hexc(0xece6d6), "nihon": hexc(0x2a3a5a), "jurchen_jin": hexc(0x8a6a48), "khitan_liao": hexc(0xb89a6a)}[key]
	if awn == (RGB{}) {
		awn = hexc(0xc8b088)
	}
	switch key {
	case "nihon":
		// 마치야 두 줄 + 노렌, 가운데 길
		for _, y := range []float64{0.3, 2.45} {
			for _, x := range []float64{0.3, 1.55, 2.8} {
				machiyaShop(m, c, st, x, y, x+1.0, y+1.2, pc)
			}
		}
	case "haedong":
		// 시전 행랑(기와 맞배 긴 줄) + 초가 난전
		cc := *c
		cc.brk = 0
		eaHall2(m, &cc, &c.minor, 0.3, 0.3, 3.7, 0.95, 0.08, 0.42, false)
		thatch := minorOf(c, func(p *eaRoofP) {
			p.mat, p.roof, p.o, p.pitch, p.eave = MatThatch, hexc(0xb89a5a), 0.1, 0.6, hexc(0x8a6a3a)
		})
		for _, x := range []float64{0.5, 1.5, 2.5} {
			stall(m, x, 2.6, 0.7, 0.55, thatch, hexc(0x7a5a3a))
		}
		goods(m, 1.9, 1.7)
	case "zhongyuan":
		// 회색 맞배 점포 줄 + 천 차양 + 주기(酒旗)
		cc := *c
		cc.wall, cc.brk, cc.fill = hexc(0x8a8a86), 0, fillChina
		for _, x := range []float64{0.3, 1.6} {
			eaHall2(m, &cc, &c.minor, x, 0.3, x+1.15, 1.0, 0.06, 0.48, false)
			awning(m, x+0.1, 1.05, x+1.05, 1.35, 0.32, awn)
		}
		eaHall2(m, &cc, &c.minor, 2.9, 0.3, 3.7, 1.9, 0.06, 0.48, false)
		wineFlag(m, 1.45, 1.4, pc)
		for _, x := range []float64{0.6, 1.8} {
			stall(m, x, 2.7, 0.75, 0.55, &eaRoofP{form: eaGable, o: 0.06, pitch: 0.5, roof: awn, eave: pc, gable: awn, mat: MatCloth}, hexc(0x6a4a2a))
		}
	case "jurchen_jin":
		// 널지붕 점포 + 모피 꾸러미
		cc := *c
		cc.brk = 0
		for _, x := range []float64{0.3, 1.6} {
			eaHall2(m, &cc, &c.minor, x, 0.3, x+1.1, 1.0, 0.05, 0.44, false)
		}
		goods(m, 1.0, 1.8)
		goods(m, 2.4, 2.2)
		cart(m, 2.8, 3.0)
	case "khitan_liao":
		// 한인 구역 기와 점포 + 거란 천막 + 수레
		cc := *c
		cc.brk = 0
		eaHall2(m, &cc, &c.minor, 0.3, 0.3, 2.3, 1.0, 0.06, 0.45, false)
		yurt(m, st, 3.0, 0.9, 0.38, 0.34)
		yurt(m, st, 3.0, 2.0, 0.34, 0.3)
		cart(m, 1.2, 2.6)
		goods(m, 2.1, 2.9)
	default:
		// 한대 시: 담 두른 네모 시장 + 가운데 2층 시루(북) + 열사(점포 줄)
		m.Begin(1)
		eaFenceRect(m, 2, 0.15, 0.15, 3.85, 3.85, 0.28, 0.08, 0.7, c.baseC, RGB{}, true)
		cc := *c
		cc.brk = 0
		for _, y := range []float64{0.35, 2.9} {
			eaHall2(m, &cc, &c.minor, 0.35, y, 3.65, y+0.55, 0.05, 0.38, false)
		}
		top := wangLou(m, c, 2.0, 1.9, 0.3, 2, 0.05)
		m.Begin(5)
		warDrum(m, 2.0, 1.9, hexc(0x8a2a1a))
		_ = top
	}
}

func machiyaShop(m *Mesh, c *eaCiv, st *ArtStyle, x0, y0, x1, y1 float64, pc RGB) {
	m.Begin(1)
	m.SetMat(MatPlaster)
	m.Box(x0, y0, 0, x1, y1, 0.5, c.wall, c.wall)
	f := wface{'y', y1}
	m.SetMat(MatPlank)
	f.quad(m, hexc(0x4a3a2a), x0, 0, x1, 0.34, 0.006)
	for u := x0 + 0.04; u < x1-0.02; u += 0.045 {
		f.quad(m, hexc(0x2a2018), u-0.007, 0.02, u+0.007, 0.32, 0.01)
	}
	m.SetMat(MatCloth)
	f.quad(m, hexc(0x2a3a5a), (x0+x1)/2-0.18, 0.2, (x0+x1)/2+0.18, 0.34, 0.014)
	m.Begin(2)
	rp := minorOf(c, func(p *eaRoofP) { p.mat, p.roof, p.o, p.pitch = MatPlank, hexc(0x7a6650), 0.12, 0.45 })
	eaRoof(m, rp, x0, y0, x1, y1, 0.5)
	m.Begin(3)
	m.SetMat(MatRock)
	for i := 0; i < 3; i++ {
		m.Sphere(x0+0.2+0.3*float64(i), (y0+y1)/2+0.25, 0.5+0.1, 0.03, 5, hexc(0x8a8478))
	}
}

// stall: 기둥 넷 위 작은 지붕 노점
func stall(m *Mesh, x, y, w, d float64, rp *eaRoofP, wood RGB) {
	m.Begin(1)
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	for _, p := range [][2]float64{{0, 0}, {w, 0}, {0, d}, {w, d}} {
		m.Rod(v3(x+p[0], y+p[1], 0), v3(x+p[0], y+p[1], 0.36), 0.015, 0.015, 4, wood)
	}
	m.Box(x+0.05, y+0.05, 0, x+w-0.05, y+d*0.5, 0.16, wood, wood.Scale(1.2))
	goods(m, x+w*0.5, y+d*0.3)
	m.Begin(2)
	eaRoof(m, rp, x, y, x+w, y+d, 0.36)
}

// goods: 항아리·자루·꾸러미 더미
func goods(m *Mesh, x, y float64) {
	m.Begin(1)
	old := m.SetMat(MatCloth)
	defer m.SetMat(old)
	m.Lathe(x, y, 0, 0.12, [][2]float64{{0, 0.05}, {0.5, 0.065}, {1, 0.02}}, 8, hexc(0xc8b080), true)
	m.SetMat(MatMud)
	m.Lathe(x+0.13, y+0.05, 0, 0.14, [][2]float64{{0, 0.04}, {0.4, 0.07}, {0.85, 0.04}, {1, 0.035}}, 8, hexc(0x8a5a3a), true)
	m.SetMat(MatFur)
	m.Box(x-0.08, y+0.1, 0, x+0.06, y+0.2, 0.07, hexc(0x6a4a2a), hexc(0x7a5a3a))
}

// awning: 점포 앞 천 차양
func awning(m *Mesh, x0, y0, x1, y1, z float64, c RGB) {
	m.Begin(2)
	old := m.SetMat(MatCloth)
	defer m.SetMat(old)
	m.Face(c, v3(x0, y0, z+0.06), v3(x1, y0, z+0.06), v3(x1, y1, z-0.04), v3(x0, y1, z-0.04))
	m.SetMat(MatPlank)
	for _, x := range []float64{x0, x1} {
		m.Rod(v3(x, y1, 0), v3(x, y1, z-0.04), 0.01, 0.01, 4, hexc(0x5a3a22))
	}
}

// wineFlag: 장대에 매단 주기(세로 천)
func wineFlag(m *Mesh, x, y float64, pc RGB) {
	m.Begin(3)
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	m.Rod(v3(x, y, 0), v3(x, y, 1.0), 0.012, 0.01, 4, hexc(0x5a3a22))
	m.Rod(v3(x, y, 0.95), v3(x+0.22, y, 0.95), 0.008, 0.008, 4, hexc(0x5a3a22))
	m.SetMat(MatCloth)
	m.Face(hexc(0xe8d8b0), v3(x+0.05, y, 0.95), v3(x+0.2, y, 0.95), v3(x+0.2, y, 0.6), v3(x+0.05, y, 0.6))
	m.Face(pc, v3(x+0.05, y+0.002, 0.95), v3(x+0.2, y+0.002, 0.95), v3(x+0.2, y+0.002, 0.9), v3(x+0.05, y+0.002, 0.9))
}

// cart: 두 바퀴 수레
func cart(m *Mesh, x, y float64) {
	m.Begin(1)
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	m.Box(x-0.22, y-0.12, 0.12, x+0.22, y+0.12, 0.17, hexc(0x7a5a3a), hexc(0x8a6a48))
	for _, yy := range []float64{y - 0.14, y + 0.14} {
		m.LatheAxis(v3(x, yy-0.01, 0.12), v3(0, 1, 0), 0.02, [][2]float64{{0, 0.12}, {1, 0.12}}, 12, hexc(0x5a4030), true)
	}
	m.Rod(v3(x+0.22, y, 0.15), v3(x+0.6, y, 0.08), 0.012, 0.012, 4, hexc(0x6a4a30))
}

// ---- 사원 ----
func eaTemple(m *Mesh, c *eaCiv, key string, st *ArtStyle) {
	pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8b2a4))
	switch key {
	case "zhongyuan":
		// 누각식 팔각 벽돌탑(7층) + 작은 법당
		cc := *c
		hr := hallOf(c, func(p *eaRoofP) {
			p.roof, p.ridge, p.ornC, p.figs, p.o = hexc(0x3a7a4a), hexc(0x3a7a4a), hexc(0x3a7a4a), 2, 0.22
		})
		eaHall2(m, &cc, hr, 0.3, 0.3, 1.7, 1.15, 0.12, 0.5, false)
		m.Begin(2)
		brickPagoda(m, 2.05, 2.05, 0.3, 2.1, 7, hexc(0x8a8680), hexc(0x5a5e62))
	case "haedong":
		// 주심포 맞배 법당 + 앞마당 화강암 3층 석탑
		cc := *c
		cc.dense, cc.brk = false, 0.06
		hr := minorOf(c, func(p *eaRoofP) { p.o, p.pitch, p.ridgeH = 0.26, 0.95, 0.055 })
		eaHall2(m, &cc, hr, 0.3, 0.3, 2.2, 1.2, 0.18, 0.58, true)
		m.Begin(2)
		stonePagoda(m, 1.3, 2.1, 1.6, 3, hexc(0xb8b2a6))
	case "nihon":
		// 목조 5층탑(노송 껍질 지붕) + 작은 당
		bark := hexc(0x6b4a32)
		cc := *c
		cc.col = hexc(0xb8462a) // 탑·당은 주칠
		pr := hallOf(c, func(p *eaRoofP) { p.roof, p.mat, p.eave = bark, MatSlate, hexc(0xe8dcc0) })
		woodPagoda(m, &cc, pr, 2.0, 2.0, 0.26, 5)
		hr := hallOf(c, func(p *eaRoofP) { p.roof, p.mat, p.orn, p.o, p.eave = bark, MatSlate, ornNone, 0.26, hexc(0xe8dcc0) })
		eaHall2(m, &cc, hr, 0.3, 0.3, 1.5, 1.15, 0.16, 0.45, false)
	case "jurchen_jin":
		// 송식 큰 법당(단층 팔작) + 작은 육각 벽돌탑
		hr := hallOf(c, func(p *eaRoofP) { p.o = 0.3 })
		eaHall2(m, c, hr, 0.3, 0.3, 2.3, 1.4, 0.2, 0.62, true)
		m.Begin(2)
		brickPagoda(m, 2.35, 2.35, 0.2, 1.3, 5, hexc(0x9a9488), eaGray)
	case "khitan_liao":
		// 팔각 밀첨탑(흰 회칠, 처마 13겹) + 동향 작은 전각
		m.Begin(1)
		denseEave(m, 1.85, 1.85, 0.3, 0.6, 13, hexc(0xece8e0), hexc(0x4a4a48))
		hr := hallOf(c, func(p *eaRoofP) { p.o = 0.26 })
		eaHall2(m, c, hr, 0.3, 0.3, 1.0, 1.6, 0.14, 0.45, false)
	case "shuhan":
		// 사당(곧은 우진각) + 돌 쌍궐 + 향로
		eaHall2(m, c, &c.hall, 0.3, 0.3, 2.0, 1.2, 0.18, 0.52, true)
		m.Begin(2)
		for _, x := range []float64{0.6, 1.8} {
			que(m, x, 2.35, 0.2, 0.14, 0.55, hexc(0xa08a78), c.hall.roof, true)
		}
		ding(m, 1.2, 1.75, 0, 0.12, hexc(0x5a6a5a))
	case "caowei":
		// 다층 누각(부도) + 쌍궐
		m.Begin(1)
		eaBase(m, c, 0.9, 0.9, 2.1, 2.1, 0.12, true)
		top := wangLou(m, c, 1.5, 1.5, 0.42, 3, 0.12)
		m.Begin(5)
		m.SetMat(MatMetal)
		m.Rod(v3(1.5, 1.5, top-0.05), v3(1.5, 1.5, top+0.4), 0.014, 0.008, 5, hexc(0x6a5a40))
		for k := 0; k < 5; k++ {
			m.Cylinder(1.5, 1.5, top+0.06+0.06*float64(k), 0.012, 0.05, 8, hexc(0x8a7a5a))
		}
		for _, x := range []float64{0.6, 2.4} {
			m.Begin(2)
			que(m, x, 2.6, 0.16, 0.12, 0.42, c.baseC, c.hall.roof, false)
		}
	case "dongwu":
		// 혼병 구성: 누각 + 둥근 곡식 창고 + 새
		m.Begin(1)
		eaBase(m, c, 0.9, 0.9, 2.1, 2.1, 0.1, false)
		top := wangLou(m, c, 1.5, 1.5, 0.4, 2, 0.1)
		wuBirds(m, 1.5, 1.5, top, 0.22)
		for _, p := range [][2]float64{{0.5, 0.5}, {2.5, 0.5}, {0.5, 2.5}, {2.5, 2.5}} {
			granary(m, p[0], p[1], 0.18, 0.3, c)
		}
	}
}

// ---- 성 ----
func eaCastle(m *Mesh, c *eaCiv, key string, st *ArtStyle, pc RGB) {
	switch key {
	case "zhongyuan":
		// 회색 벽돌 성벽(톱니 여장) + 앞 성문 위 2층 문루 + 모서리 각루 + 옹성
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xa8a49a))
		wallRing(m, 0, 0.35, 0.35, 3.65, 3.65, 0.85, 0.3, hexc(0x8a8a86), hexc(0x7a7a76), 1.4)
		lower := hallOf(c, func(p *eaRoofP) {
			p.roof, p.ridge, p.ornC = eaGray, eaGray.Scale(0.8), eaGray.Scale(0.8)
			p.orn, p.figs, p.o, p.pitch = ornNone, 0, 0.22, 0.5
		})
		upper := hallOf(c, func(p *eaRoofP) { p.roof, p.ridge, p.ornC, p.figs = eaGray, eaGray.Scale(0.8), eaGray.Scale(0.8), 2 })
		cc := *c
		cc.base, cc.baseC = baseNone, hexc(0x8a8a86)
		m.Begin(1)
		gateBase(m, MatBrick, 1.15, 3.3, 2.85, 3.95, 0.85, hexc(0x8a8a86), false)
		m.Begin(2)
		eaHall2Story(m, &cc, lower, upper, 1.25, 3.4, 2.75, 3.85, 0.85, 0.38, 0.26, 0.12)
		// 옹성: 성문 앞 네모 담
		m.Begin(1)
		for _, s := range [][4]float64{{1.0, 3.95, 3.0, 3.95}, {1.0, 3.65, 1.0, 3.95}, {3.0, 3.65, 3.0, 3.95}} {
			eaCityWall(m, 0, v3(s[0], s[1], 0), v3(s[2], s[3], 0), 0.5, 0.14, hexc(0x8a8a86), hexc(0x7a7a76))
		}
		for _, p := range [][2]float64{{0.35, 0.35}, {3.65, 0.35}, {0.35, 3.65}, {3.65, 3.65}} {
			gateHall(m, &cc, roofWith(*upper, func(q *eaRoofP) { q.o, q.figs, q.ridgeH = 0.14, 0, 0.04 }), p[0]-0.22, p[1]-0.22, p[0]+0.22, p[1]+0.22, 0.85, 0.28)
		}
	case "haedong":
		// 화강암 읍성(낮은 여장·총안) + 정문 문루(팔작, 흰 양성) + 둥근 옹성 + 안 동헌
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb8b2a2))
		wallRing(m, 1, 0.35, 0.35, 3.65, 3.65, 0.72, 0.28, hexc(0xb0a898), hexc(0xd0ccc0), 1.0)
		m.Begin(2)
		gr := hallOf(c, func(p *eaRoofP) { p.o, p.pitch, p.figs = 0.22, 0.85, 2 })
		m.Begin(1)
		gateBase(m, MatStone, 1.35, 3.38, 2.65, 3.92, 0.72, hexc(0xb0a898), false)
		gateHall(m, c, gr, 1.4, 3.42, 2.6, 3.88, 0.72, 0.36)
		// 옹성(반원)
		m.Begin(1)
		n := 7
		for i := 0; i < n; i++ {
			a0 := math.Pi * float64(i) / float64(n)
			a1 := math.Pi * float64(i+1) / float64(n)
			p0 := v3(2.0+math.Cos(a0)*0.8, 3.65+math.Sin(a0)*0.42, 0)
			p1 := v3(2.0+math.Cos(a1)*0.8, 3.65+math.Sin(a1)*0.42, 0)
			if i == n/2 {
				continue // 옆으로 낸 문 대신 가운데를 비워 둔다
			}
			eaCityWall(m, 1, p1, p0, 0.5, 0.16, hexc(0xb0a898), hexc(0xd0ccc0))
		}
		// 치(네모 돌출부)
		for _, y := range []float64{1.2, 2.5} {
			m.SetMat(MatStone)
			m.Box(3.65, y-0.2, 0, 3.95, y+0.2, 0.72, hexc(0xb0a898), hexc(0xb8b0a0))
			eaCityWall(m, 1, v3(3.95, y-0.2, 0.72), v3(3.95, y+0.2, 0.72), 0.0001, 0.02, hexc(0xb0a898), hexc(0xd0ccc0))
		}
		hr := hallOf(c, func(p *eaRoofP) { p.ridge, p.orn, p.figs, p.o = RGB{}, ornNone, 0, 0.22 })
		eaHall2(m, c, hr, 1.0, 1.0, 2.8, 2.2, 0.14, 0.5, false)
	case "nihon":
		// 이시가키 위 천수각(3층, 흰 벽, 지도리하후, 샤치호코) + 모서리 야구라 + 흰 담
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xa8a090))
		tenshu(m, c, 1.0, 0.9, 2.9, 2.6, pc)
		m.Begin(1)
		eaFence(m, 0, v3(0.2, 3.7, 0), v3(3.0, 3.7, 0), 0.3, 0.07, c.wall, c.hall.roof)
		eaFence(m, 0, v3(3.7, 0.2, 0), v3(3.7, 3.0, 0), 0.3, 0.07, c.wall, c.hall.roof)
		yagura(m, c, 3.35, 3.35, 0.32, pc)
	case "jurchen_jin":
		// 판축 토성 + 마면(돌출부) + 나무 문루 + 안 전각
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb0a080))
		wallRing(m, 2, 0.35, 0.35, 3.65, 3.65, 0.75, 0.36, hexc(0xb89a6a), RGB{}, 1.0)
		for _, y := range []float64{1.1, 2.6} {
			m.Begin(1)
			m.SetMat(MatMud)
			m.Box(3.65, y-0.22, 0, 4.0, y+0.22, 0.75, hexc(0xb89a6a), hexc(0xc0a474))
		}
		m.Begin(2)
		gr := hallOf(c, func(p *eaRoofP) { p.o, p.pitch = 0.2, 0.75 })
		m.Begin(1)
		gateBase(m, MatMud, 1.4, 3.35, 2.6, 3.95, 0.75, hexc(0xb89a6a), false)
		gateHall(m, c, gr, 1.45, 3.4, 2.55, 3.85, 0.75, 0.34)
		eaHall2(m, c, hallOf(c, func(p *eaRoofP) { p.o = 0.24 }), 1.0, 0.9, 2.8, 2.2, 0.14, 0.5, false)
	case "khitan_liao":
		// 두꺼운 판축 황성(동문) + 안 천막 무리와 전각
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb8a888))
		wallRing(m, 2, 0.35, 0.35, 3.65, 3.65, 0.85, 0.5, c.baseC, RGB{}, -1.2)
		m.Begin(2)
		gr := hallOf(c, func(p *eaRoofP) { p.o, p.pitch = 0.22, 0.6 })
		m.Begin(1)
		gateBase(m, MatMud, 3.3, 1.35, 3.95, 2.65, 0.85, c.baseC, true)
		gateHall(m, c, gr, 3.4, 1.4, 3.9, 2.6, 0.85, 0.34)
		for _, p := range [][2]float64{{1.2, 1.2}, {2.3, 1.0}, {1.1, 2.4}} {
			yurt(m, st, p[0], p[1], 0.32, 0.3)
		}
		eaHall2(m, c, hallOf(c, func(p *eaRoofP) { p.o = 0.24 }), 1.9, 1.7, 2.8, 2.9, 0.12, 0.45, false)
	case "shuhan":
		// 검각: 두 바위 벼랑 사이 관문 + 3층 문루
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0x9a9080))
		m.Begin(1)
		rock := hexc(0x8a8070)
		for i, p := range [][4]float64{{0.55, 1.4, 0.5, 1.7}, {0.6, 2.5, 0.45, 1.4}, {0.9, 0.7, 0.4, 1.2}, {3.45, 1.5, 0.48, 1.6}, {3.4, 2.6, 0.42, 1.3}, {3.1, 0.6, 0.38, 1.1}} {
			crag(m, p[0], p[1], p[2], p[3], rock, i)
		}
		gateBase(m, MatStone, 1.0, 1.7, 3.0, 2.3, 0.72, hexc(0x9a8e7c), false)
		m.Begin(2)
		wangLou(m, c, 2.0, 2.0, 0.34, 3, 0.72)
	case "caowei":
		// 판축 성벽 + 서벽에 붙인 높은 대 셋 + 대 사이 공중 회랑
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb8a888))
		wallRing(m, 2, 0.35, 0.35, 3.65, 3.65, 0.7, 0.32, c.baseC, RGB{}, 1.0)
		pr := hallOf(c, func(p *eaRoofP) { p.o, p.pitch = 0.14, 0.75 })
		for i, y := range []float64{0.7, 1.75, 2.8} {
			m.Begin(1)
			h := ternF(i == 1, 1.1, 0.95)
			earthTerrace(m, 0.2, y-0.32, 0.85, y+0.32, h, c.baseC)
			eaHall2(m, c, pr, 0.3, y-0.2, 0.75, y+0.2, h, 0.3, false)
			if i < 2 {
				m.Begin(2)
				m.SetMat(MatPlank)
				m.Box(0.45, y+0.32, 0.9, 0.6, y+0.73, 0.94, c.col, c.col)
			}
		}
	case "dongwu":
		// 석두성: 붉은 바위 벼랑 위 판축 성 + 강 쪽 목책 둑 + 망루
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xa89a80))
		m.Begin(1)
		m.SetMat(MatRock)
		m.Box(0.2, 0.2, 0, 3.0, 3.0, 0.4, hexc(0x9a5a42), hexc(0x8a7a5a))
		m.SetMat(MatMud)
		for _, s := range [][4]float64{{0.3, 0.3, 2.9, 0.3}, {0.3, 0.3, 0.3, 2.9}, {0.3, 2.9, 2.9, 2.9}, {2.9, 0.3, 2.9, 2.9}} {
			a, b := v3(s[0], s[1], 0), v3(s[2], s[3], 0)
			p := len(m.Parts)
			eaCityWall(m, 2, a, b, 0.5, 0.22, c.baseC, RGB{})
			liftParts(m, p, 0, 0, 0.4)
		}
		m.Begin(0)
		m.SetMat(MatFlat)
		m.Face(hexc(0x3a6a7a), v3(3.1, 0, 0.01), v3(4, 0, 0.01), v3(4, 4, 0.01), v3(0, 4, 0.01), v3(0, 3.1, 0.01), v3(3.1, 3.1, 0.01))
		m.Begin(1)
		eaFence(m, 3, v3(3.2, 0.3, 0), v3(3.2, 3.2, 0), 0.4, 0.05, hexc(0x6a5034), RGB{})
		eaFence(m, 3, v3(0.3, 3.2, 0), v3(3.2, 3.2, 0), 0.4, 0.05, hexc(0x6a5034), RGB{})
		p := len(m.Parts)
		wangLou(m, c, 1.6, 1.6, 0.36, 3, 0)
		liftParts(m, p, 0, 0, 0.4)
	}
	m.Begin(5)
	m.SetMat(MatCloth)
	m.Flag(3.75, 3.75, 0.1, 1.8, pc)
}

// wallRing: 네모 성벽(앞 +y 가운데에 문 너비 gap; gap<0이면 +x 쪽 문)
func wallRing(m *Mesh, kind int, x0, y0, x1, y1, h, t float64, c, merlon RGB, gap float64) {
	m.Begin(1)
	if merlon == (RGB{}) {
		merlon = c
	}
	gx := gap < 0
	g := math.Abs(gap)
	pts := []V3{v3(x0, y0, 0), v3(x0, y1, 0), v3(x1, y1, 0), v3(x1, y0, 0)} // 바깥이 오른쪽에 오도록 반시계
	for i := 0; i < 4; i++ {
		a, b := pts[i], pts[(i+1)%4]
		front := (!gx && i == 1) || (gx && i == 2)
		if front {
			mid := lerp3(a, b, 0.5)
			d := b.Sub(a).Norm().Mul(g / 2)
			eaCityWall(m, kind, a, mid.Sub(d), h, t, c, merlon)
			eaCityWall(m, kind, mid.Add(d), b, h, t, c, merlon)
			continue
		}
		eaCityWall(m, kind, a, b, h, t, c, merlon)
	}
}

// tenshu: 이시가키 위 3층 천수각(층마다 팔작 + 앞 지도리하후 박공, 꼭대기 샤치호코)
func tenshu(m *Mesh, c *eaCiv, x0, y0, x1, y1 float64, pc RGB) {
	m.Begin(1)
	ishigaki(m, x0, y0, x1, y1, 0.55, 0.22, hexc(0x9a9488))
	cc := *c
	cc.fill, cc.brk = fillJapan, 0.02
	cc.lower = c.wall
	z := 0.55
	ins := 0.0
	for i := 0; i < 3; i++ {
		f := 0.24 * float64(i)
		ins = f
		bx0, by0, bx1, by1 := x0+0.05+ins, y0+0.05+ins, x1-0.05-ins, y1-0.05-ins
		h := ternF(i == 0, 0.42, 0.34)
		m.Begin(2 + i*2)
		m.SetMat(MatPlaster)
		m.Box(bx0, by0, z, bx1, by1, z+h, c.wall, c.wall)
		// 창(검은 격자)과 기둥 선
		m.SetMat(MatFlat)
		for _, fc := range []struct {
			f      wface
			u0, u1 float64
		}{{wface{'y', by1}, bx0, bx1}, {wface{'x', bx1}, by0, by1}} {
			n := max(2, int((fc.u1-fc.u0)/0.3))
			for k := 0; k < n; k++ {
				u := fc.u0 + (fc.u1-fc.u0)*(float64(k)+0.5)/float64(n)
				fc.f.quad(m, hexc(0x2a2622), u-0.05, z+h*0.42, u+0.05, z+h*0.72, 0.006)
			}
			fc.f.quad(m, hexc(0x2a2622), fc.u0, z+h*0.02, fc.u1, z+h*0.2, 0.004)
		}
		m.Begin(3 + i*2)
		last := i == 2
		rp := hallOf(c, func(p *eaRoofP) {
			p.o, p.pitch, p.eave = 0.24, ternF(last, 0.95, 0.5), c.wall
			if last {
				p.orn, p.ornC = ornShachi, hexc(0xd8b040)
			} else {
				p.orn, p.ridgeH = ornNone, 0.03
			}
		})
		rh := eaRoof(m, rp, bx0, by0, bx1, by1, z+h)
		if !last {
			// 지도리하후: 아래 지붕 앞면에 세운 삼각 박공
			chidori(m, (bx0+bx1)/2, by1+0.1, z+h+rh*0.22, 0.3, 0.22, c.hall.roof, c.wall)
			z += h + rh*0.45
		}
	}
}

// chidori: 지붕면 위에 앞(+y)으로 세운 작은 삼각 박공
func chidori(m *Mesh, cx, y, z, w, h float64, roof, wall RGB) {
	defer m.primBegin().primEnd()
	old := m.SetMat(MatPlaster)
	defer m.SetMat(old)
	a, b, t := v3(cx-w/2, y, z), v3(cx+w/2, y, z), v3(cx, y, z+h)
	m.Face(wall, a, b, t)
	m.SetMat(MatTile)
	back := v3(0, -w*0.8, 0)
	m.Face(roof, a.Add(v3(-0.04, 0.02, -0.03)), t.Add(v3(0, 0.03, 0.02)), t.Add(back).Add(v3(0, 0, 0.02)), a.Add(back).Add(v3(-0.04, 0, -0.03)))
	m.Face(roof.Scale(0.95), b.Add(v3(0.04, 0.02, -0.03)), t.Add(v3(0, 0.03, 0.02)), t.Add(back).Add(v3(0, 0, 0.02)), b.Add(back).Add(v3(0.04, 0, -0.03)))
}

// yagura: 석축 위 2층 망루(흰 벽, 팔작)
func yagura(m *Mesh, c *eaCiv, cx, cy, r float64, pc RGB) float64 {
	m.Begin(1)
	ishigaki(m, cx-r, cy-r, cx+r, cy+r, 0.32, 0.1, hexc(0x9a9488))
	z := 0.32
	for i := 0; i < 2; i++ {
		rr := r * (1 - 0.22*float64(i))
		h := 0.28
		m.Begin(2 + i*2)
		m.SetMat(MatPlaster)
		m.Box(cx-rr, cy-rr, z, cx+rr, cy+rr, z+h, c.wall, c.wall)
		m.SetMat(MatFlat)
		wface{'y', cy + rr}.quad(m, hexc(0x2a2622), cx-0.06, z+h*0.4, cx+0.06, z+h*0.7, 0.006)
		wface{'x', cx + rr}.quad(m, hexc(0x2a2622), cy-0.06, z+h*0.4, cy+0.06, z+h*0.7, 0.006)
		m.Begin(3 + i*2)
		last := i == 1
		rp := hallOf(c, func(p *eaRoofP) {
			p.o, p.pitch, p.eave = 0.14, ternF(last, 0.9, 0.45), c.wall
			if !last {
				p.orn, p.ridgeH = ornNone, 0.02
			}
		})
		rh := eaRoof(m, rp, cx-rr, cy-rr, cx+rr, cy+rr, z+h)
		if last {
			return z + h + rh
		}
		z += h + rh*0.4
	}
	return z
}

// ---- 망루 ----
func eaTower(m *Mesh, c *eaCiv, key string, st *ArtStyle, pc RGB) {
	switch key {
	case "zhongyuan":
		// 전루: 회색 벽돌 탑 + 네모 화살창 줄 + 팔작
		m.Begin(1)
		m.SetMat(MatBrick)
		m.Box(0.18, 0.18, 0, 0.82, 0.82, 1.15, hexc(0x8a8a86), hexc(0x8a8a86))
		m.SetMat(MatFlat)
		for _, z := range []float64{0.45, 0.7, 0.95} {
			for _, u := range []float64{0.32, 0.5, 0.68} {
				wface{'y', 0.82}.quad(m, hexc(0x2a2620), u-0.035, z, u+0.035, z+0.08, 0.004)
				wface{'x', 0.82}.quad(m, hexc(0x2a2620), u-0.035, z, u+0.035, z+0.08, 0.004)
			}
		}
		m.Begin(2)
		eaRoof(m, hallOf(c, func(p *eaRoofP) {
			p.roof, p.ridge, p.ornC, p.o, p.figs, p.ridgeH = eaGray, eaGray.Scale(0.8), eaGray.Scale(0.8), 0.14, 0, 0.04
		}), 0.18, 0.18, 0.82, 0.82, 1.15)
	case "haedong":
		// 포루: 돌 치(돌출 대) 위 사방이 트인 작은 팔작 누각
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(0.12, 0.12, 0, 0.88, 0.88, 0.62, hexc(0xb0a898), hexc(0xb8b0a0))
		eaCityWall(m, 1, v3(0.12, 0.88, 0), v3(0.88, 0.88, 0), 0.0001, 0.02, hexc(0xb0a898), hexc(0xd0ccc0))
		m.SetMat(MatPlank)
		for _, p := range [][2]float64{{0.25, 0.25}, {0.75, 0.25}, {0.25, 0.75}, {0.75, 0.75}} {
			m.Rod(v3(p[0], p[1], 0.62), v3(p[0], p[1], 0.98), 0.025, 0.025, 6, c.col)
		}
		m.Box(0.22, 0.22, 0.95, 0.78, 0.78, 1.0, c.beam, c.beam)
		m.Begin(2)
		eaRoof(m, hallOf(c, func(p *eaRoofP) { p.o, p.pitch, p.figs, p.ridgeH = 0.14, 0.9, 0, 0.04 }), 0.22, 0.22, 0.78, 0.78, 1.0)
	case "nihon":
		yagura(m, c, 0.5, 0.5, 0.3, pc)
	case "jurchen_jin":
		// 흙 둔덕 위 통나무 망루
		m.Begin(1)
		m.SetMat(MatMud)
		m.Frustum(0.5, 0.5, 0, 0.25, 0.46, 0.36, 10, hexc(0xa88a5a))
		m.SetMat(MatBark)
		for _, p := range [][2]float64{{0.28, 0.28}, {0.72, 0.28}, {0.28, 0.72}, {0.72, 0.72}} {
			m.Rod(v3(p[0], p[1], 0.25), v3(p[0]+(0.5-p[0])*0.2, p[1]+(0.5-p[1])*0.2, 1.05), 0.025, 0.02, 5, hexc(0x6a5034))
		}
		m.SetMat(MatLog)
		m.Box(0.26, 0.26, 1.0, 0.74, 0.74, 1.2, hexc(0x7a5a3a), hexc(0x7a5a3a))
		m.Begin(2)
		eaRoof(m, minorOf(c, func(p *eaRoofP) { p.o = 0.08 }), 0.26, 0.26, 0.74, 0.74, 1.2)
	case "khitan_liao":
		// 판축 마면 위 나무 망대
		m.Begin(1)
		earthTerrace(m, 0.12, 0.12, 0.88, 0.88, 0.7, c.baseC)
		m.SetMat(MatPlank)
		for _, p := range [][2]float64{{0.25, 0.25}, {0.75, 0.25}, {0.25, 0.75}, {0.75, 0.75}} {
			m.Rod(v3(p[0], p[1], 0.7), v3(p[0], p[1], 1.0), 0.022, 0.022, 5, c.col)
		}
		m.Begin(2)
		eaRoof(m, hallOf(c, func(p *eaRoofP) { p.o, p.orn, p.ridgeH = 0.14, ornNone, 0.03 }), 0.22, 0.22, 0.78, 0.78, 1.0)
	case "shuhan":
		wangLou(m, c, 0.5, 0.5, 0.24, 3, 0)
	case "caowei":
		m.Begin(1)
		earthTerrace(m, 0.15, 0.15, 0.85, 0.85, 0.3, c.baseC)
		wangLou(m, c, 0.5, 0.5, 0.24, 3, 0.3)
	case "dongwu":
		// 물가 말뚝 위 망루
		m.Begin(1)
		m.SetMat(MatBark)
		for _, p := range [][2]float64{{0.22, 0.22}, {0.78, 0.22}, {0.22, 0.78}, {0.78, 0.78}} {
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 0.3), 0.026, 0.026, 5, hexc(0x5a4a38))
		}
		m.SetMat(MatPlank)
		m.Box(0.16, 0.16, 0.3, 0.84, 0.84, 0.34, hexc(0x6a5038), hexc(0x8a6a48))
		wangLou(m, c, 0.5, 0.5, 0.24, 2, 0.34)
		m.Begin(0)
		m.SetMat(MatFlat)
		m.Face(hexc(0x3a6a7a), v3(0.0, 0.0, 0.01), v3(1.0, 0.0, 0.01), v3(1.0, 1.0, 0.01), v3(0.0, 1.0, 0.01))
	}
	m.Begin(5)
	m.Flag(0.5, 0.5, 0, 0, pc)
}

// ---- 대장간 ----
func eaSmithy(m *Mesh, c *eaCiv, key string, st *ArtStyle) {
	pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa89c84))
	glowAt := v3(1.6, 1.25, 0.15)
	switch key {
	case "zhongyuan":
		cc := *c
		cc.wall, cc.brk, cc.fill = hexc(0x8a8a86), 0, fillChina
		eaHall2(m, &cc, &c.minor, 0.3, 0.3, 2.3, 1.2, 0.06, 0.5, false)
		m.Begin(3)
		m.SetMat(MatBrick)
		m.Box(1.85, 0.45, 0.5, 2.1, 0.7, 1.35, hexc(0x8a8680), hexc(0x6a6660))
	case "haedong":
		// 초가 열린 헛간 + 흙벽 + 풀무 화덕
		thatch := minorOf(c, func(p *eaRoofP) {
			p.mat, p.roof, p.o, p.pitch, p.eave, p.ridgeH = MatThatch, hexc(0xb89a5a), 0.18, 0.75, hexc(0x8a6a3a), 0.06
		})
		m.Begin(1)
		m.SetMat(MatMud)
		m.Box(0.3, 0.3, 0, 2.2, 0.45, 0.48, hexc(0xb09a78), hexc(0xb09a78))
		m.Box(0.3, 0.3, 0, 0.45, 1.3, 0.48, hexc(0xb09a78), hexc(0xb09a78))
		m.SetMat(MatPlank)
		for _, p := range [][2]float64{{2.2, 1.3}, {1.25, 1.3}, {2.2, 0.8}} {
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 0.48), 0.025, 0.025, 5, hexc(0x6a4a30))
		}
		m.Begin(2)
		eaRoof(m, thatch, 0.3, 0.3, 2.2, 1.3, 0.48)
		m.Begin(1)
		m.SetMat(MatMud)
		m.Box(0.9, 0.55, 0, 1.3, 0.9, 0.22, hexc(0x8a7a60), hexc(0x6a5a48))
		glowAt = v3(1.31, 0.72, 0.12)
	case "nihon":
		cc := *c
		cc.brk = 0
		rp := minorOf(c, func(p *eaRoofP) { p.mat, p.roof, p.o, p.pitch = MatPlank, hexc(0x7a6650), 0.14, 0.5 })
		eaHall2(m, &cc, rp, 0.3, 0.3, 2.3, 1.2, 0.06, 0.48, false)
		m.Begin(3)
		m.SetMat(MatMud)
		m.Box(1.9, 0.5, 0.48, 2.1, 0.7, 1.1, hexc(0x9a8a70), hexc(0x7a6a58))
	case "jurchen_jin":
		jurchenLogHouse(m, c, 0.3, 0.3, 2.0, 1.2)
	default:
		cc := *c
		cc.brk = 0
		eaHall2(m, &cc, &c.minor, 0.3, 0.3, 2.3, 1.2, 0.06, 0.48, false)
		m.Begin(3)
		m.SetMat(MatMud)
		m.Box(1.85, 0.45, 0.48, 2.08, 0.68, 1.2, c.baseC.Scale(0.9), c.baseC.Scale(0.8))
	}
	// 모루와 담금질 통, 화덕 불빛
	m.Begin(1)
	m.SetMat(MatMetal)
	m.Box(2.45, 1.6, 0, 2.62, 1.72, 0.14, hexc(0x4a4a4a), hexc(0x5a5a5a))
	m.Box(2.4, 1.56, 0.14, 2.68, 1.76, 0.2, hexc(0x3a3a3a), hexc(0x6a6a6a))
	m.SetMat(MatPlank)
	m.Lathe(2.2, 2.2, 0, 0.16, [][2]float64{{0, 0.11}, {1, 0.12}}, 10, hexc(0x6a4a30), true)
	m.Glow(hexc(0xff8a2a), glowAt.Add(v3(0, -0.07, 0)), glowAt.Add(v3(0, 0.07, 0)), glowAt.Add(v3(0, 0.07, 0.14)), glowAt.Add(v3(0, -0.07, 0.14)))
}
