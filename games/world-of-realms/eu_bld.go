package main

import "math"

// 유럽 23문명 견본(견본 조사 europe.md): 사원·성·회관·망루·시장을 꼴부터 가른다.
// 사원: 라운드 타워·스타브·원형 교회·벨 게이블·요새 성당·로툰다·투구 돔·독립 종탑 등.
// 성: 동심원 성·버(흙 둔덕+목책)·원형 토성·수도원형 벽돌 성·탑가옥·단독 천수·바위 위 성 등.

func euNave(m *Mesh, x0, y0, x1, y1, h float64, wall RGB, wmat Mat, roof RGB, rmat Mat, pitch float64, round bool) float64 {
	m.Begin(1)
	m.SetMat(wmat)
	m.Box(x0, y0, 0, x1, y1, h, wall, wall)
	alongX := x1-x0 >= y1-y0
	n := max(2, int(math.Max(x1-x0, y1-y0)/0.4))
	for i := 0; i < n; i++ {
		t := (float64(i) + 0.5) / float64(n)
		if alongX {
			u := x0 + (x1-x0)*t
			if round {
				archDoor(m, wface{'y', y1}, u, 0.09, h*0.8)
			} else {
				pointedArch(m, wface{'y', y1}, u, h*0.3, 0.09, h*0.5, darkDoor)
			}
		} else {
			u := y0 + (y1-y0)*t
			if round {
				archDoor(m, wface{'x', x1}, u, 0.09, h*0.8)
			} else {
				pointedArch(m, wface{'x', x1}, u, h*0.3, 0.09, h*0.5, darkDoor)
			}
		}
	}
	m.Begin(2)
	return h + eaRoof(m, &eaRoofP{form: eaGable, o: 0.06, pitch: pitch, roof: roof, eave: wall.Scale(0.8), gable: wall, ridgeH: 0.025, mat: rmat}, x0, y0, x1, y1, h)
}

// euTower: 네모 탑 몸(창 줄 포함). 꼭대기 높이
func euTower(m *Mesh, cx, cy, w, h float64, wall RGB, wmat Mat) float64 {
	m.Begin(2)
	m.SetMat(wmat)
	m.Box(cx-w, cy-w, 0, cx+w, cy+w, h, wall, wall)
	for _, z := range []float64{h * 0.55, h * 0.8} {
		slits(m, wface{'y', cy + w}, cx-w*0.6, cx+w*0.6, z, h*0.1, 2)
		slits(m, wface{'x', cx + w}, cy-w*0.6, cy+w*0.6, z, h*0.1, 2)
	}
	return h
}

// 탑 꼭대기 꼴
func capBattle(m *Mesh, cx, cy, w, z float64, c RGB, pinnacles bool) float64 {
	pts := []V3{v3(cx-w, cy-w, 0), v3(cx-w, cy+w, 0), v3(cx+w, cy+w, 0), v3(cx+w, cy-w, 0)}
	for i := 0; i < 4; i++ {
		parapet(m, parSquare, pts[i], pts[(i+1)%4], z, w*0.35, c, RGB{})
	}
	if pinnacles {
		for _, p := range pts {
			m.SetMat(MatCut)
			m.Box(p.X-0.03, p.Y-0.03, z, p.X+0.03, p.Y+0.03, z+w*0.6, c, c)
			m.Pyramid(p.X-0.035, p.Y-0.035, p.X+0.035, p.Y+0.035, z+w*0.6, w*0.6, c.Scale(1.05))
		}
	}
	return z + w*1.2
}

func capSpire(m *Mesh, cx, cy, w, z, h float64, roof RGB, mat Mat, pinn int) float64 {
	m.SetMat(mat)
	m.Cone(cx, cy, z, h, w*1.05, 8, roof)
	if pinn > 0 {
		for i := 0; i < 4; i++ {
			a := float64(i)/4*2*math.Pi + math.Pi/4
			px, py := cx+math.Cos(a)*w*1.2, cy+math.Sin(a)*w*1.2
			m.Cone(px, py, z, h*0.35, w*0.22, 6, roof)
			if pinn > 1 {
				m.Cone(cx+math.Cos(a+math.Pi/4)*w*0.95, cy+math.Sin(a+math.Pi/4)*w*0.95, z+h*0.25, h*0.25, w*0.15, 6, roof)
			}
		}
	}
	return z + h
}

// swallowMerlons: 제비꼬리(기벨린) 총안
func swallowMerlons(m *Mesh, a, b V3, z, s float64, c RGB) {
	d := b.Sub(a)
	l := d.Len()
	if l < 1e-6 {
		return
	}
	dn := d.Mul(1 / l)
	nrm := v3(-dn.Y, dn.X, 0)
	old := m.SetMat(MatBrick)
	defer m.SetMat(old)
	n := max(1, int(l/(s*1.8)))
	for i := 0; i < n; i++ {
		t := (float64(i) + 0.5) / float64(n)
		p := lerp3(a, b, t).Sub(nrm.Mul(s * 0.3))
		for _, sd := range []float64{-1, 1} {
			q := p.Add(dn.Mul(sd * s * 0.3))
			m.Box(q.X-s*0.18, q.Y-s*0.18, z, q.X+s*0.18, q.Y+s*0.18, z+s*0.9, c, c)
		}
		m.Box(p.X-s*0.45, p.Y-s*0.18, z, p.X+s*0.45, p.Y+s*0.18, z+s*0.5, c, c)
	}
}

// staveChurch: 겹겹 처마 + 용머리 박공 + 검은 타르 목조(보르군)
func staveChurch(m *Mesh, cx, cy, s float64, tar, roof RGB) {
	m.Begin(1)
	m.SetMat(MatPlank)
	// 둘레 회랑(스발강)
	m.Box(cx-0.7*s, cy-0.45*s, 0, cx+0.7*s, cy+0.45*s, 0.25*s, tar, tar)
	m.Begin(2)
	eaRoof(m, &eaRoofP{form: eaHip, o: 0.06 * s, pitch: 0.45, roof: roof, eave: tar, ridgeH: 0.01, mat: MatSlate}, cx-0.7*s, cy-0.45*s, cx+0.7*s, cy+0.45*s, 0.25*s)
	m.Begin(3)
	m.SetMat(MatPlank)
	m.Box(cx-0.5*s, cy-0.3*s, 0.25*s, cx+0.5*s, cy+0.3*s, 0.6*s, tar, tar)
	eaRoof(m, &eaRoofP{form: eaGable, o: 0.05 * s, pitch: 1.6, roof: roof, eave: tar, gable: tar, ridgeH: 0.015, mat: MatSlate}, cx-0.5*s, cy-0.3*s, cx+0.5*s, cy+0.3*s, 0.6*s)
	m.Begin(4)
	m.SetMat(MatPlank)
	m.Box(cx-0.17*s, cy-0.17*s, 0.9*s, cx+0.17*s, cy+0.17*s, 1.2*s, tar, tar)
	eaRoof(m, &eaRoofP{form: eaHip, o: 0.05 * s, pitch: 0.7, roof: roof, eave: tar, ridgeH: 0.01, mat: MatSlate}, cx-0.17*s, cy-0.17*s, cx+0.17*s, cy+0.17*s, 1.2*s)
	m.SetMat(MatSlate)
	m.Cone(cx, cy, 1.32*s, 0.5*s, 0.1*s, 8, roof)
	// 용머리 박공 끝
	m.SetMat(MatPlank)
	for _, sx := range []float64{-1, 1} {
		p := v3(cx+sx*0.52*s, cy, 0.6*s+0.3*s*1.6)
		m.Rod(p, p.Add(v3(sx*0.1*s, 0, 0.1*s)), 0.02, 0.012, 4, tar.Scale(1.3))
		m.Rod(p.Add(v3(sx*0.1*s, 0, 0.1*s)), p.Add(v3(sx*0.16*s, 0, 0.06*s)), 0.012, 0.006, 4, tar.Scale(1.3))
	}
}

// roundChurch: 흰 원통 몸 + 버팀벽 + 검게 칠한 원뿔 너와 지붕(보른홀름)
func roundChurch(m *Mesh, cx, cy, r, h float64, white, black RGB) {
	m.Begin(1)
	m.SetMat(MatPlaster)
	m.Cylinder(cx, cy, 0, h, r, 16, white)
	for i := 0; i < 5; i++ {
		a := float64(i)/5*2*math.Pi + 0.4
		px, py := cx+math.Cos(a)*r, cy+math.Sin(a)*r
		m.Frustum(px, py, 0, h*0.7, 0.07, 0.04, 6, white.Scale(0.95))
	}
	slits(m, wface{'y', cy + r}, cx-0.1, cx+0.1, h*0.55, h*0.15, 2)
	m.Begin(2)
	m.SetMat(MatSlate)
	m.Cone(cx, cy, h, r*1.6, r*1.08, 16, black)
	// 동쪽 반원 후진 + 낮은 본당
	m.Begin(1)
	m.SetMat(MatPlaster)
	m.Box(cx+r*0.6, cy-r*0.45, 0, cx+r*1.8, cy+r*0.45, h*0.55, white, white)
	m.Begin(2)
	eaRoof(m, &eaRoofP{form: eaGable, o: 0.04, pitch: 1.0, roof: black.Mix(hexc(0x9a3a28), 0.6), eave: white, gable: white, ridgeH: 0.02}, cx+r*0.6, cy-r*0.45, cx+r*1.8, cy+r*0.45, h*0.55)
}

// ringFort: 원형 흙 둔덕 + 목책 + 십자로 문 넷(트렐레보르)
func ringFort(m *Mesh, cx, cy, r float64, earth, wood RGB, gates int) {
	m.Begin(1)
	n := 24
	pts := ringPts(cx, cy, r, r, n)
	gap := map[int]bool{}
	for g := 0; g < gates; g++ {
		gap[g*n/gates] = true
	}
	for i := 0; i < n; i++ {
		if gap[i] {
			continue
		}
		earthBank(m, []V3{pts[i], pts[(i+1)%n]}, 0.35, 0.42, earth, false)
		p0 := len(m.Parts)
		eaFence(m, 3, pts[i], pts[(i+1)%n], 0.38, 0.05, wood, RGB{})
		liftParts(m, p0, 0, 0, 0.33)
	}
}

// logRampart: 흙 둔덕 위 통나무 상자벽(고로드냐) 한 변
func logRampart(m *Mesh, a, b V3, h float64, earth, log RGB) {
	earthBank(m, []V3{a, b}, 0.22, 0.45, earth, false)
	p0 := len(m.Parts)
	eaCityWall(m, 4, a, b, h, 0.2, log, log)
	d := b.Sub(a)
	l := d.Len()
	m.SetMat(MatFlat)
	nrm := v3(-d.Y, d.X, 0).Norm()
	for z := 0.06; z < h; z += 0.07 {
		off := nrm.Mul(0.104)
		m.Face(log.Scale(0.75), a.Add(off).Add(v3(0, 0, z)), b.Add(off).Add(v3(0, 0, z)), b.Add(off).Add(v3(0, 0, z+0.008)), a.Add(off).Add(v3(0, 0, z+0.008)))
	}
	_ = l
	liftParts(m, p0, 0, 0, 0.2)
}

// rockOutcrop: 성을 얹을 바위 언덕(높이 h)
func rockOutcrop(m *Mesh, cx, cy, r, h float64, c RGB) {
	m.Begin(0)
	old := m.SetMat(MatRock)
	defer m.SetMat(old)
	m.Lathe(cx, cy, 0, h, [][2]float64{{0, r}, {0.4, r * 0.92}, {0.8, r * 0.82}, {1, r * 0.75}}, 9, c, true)
}

func ebBritons(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	stone, flint, lime, tile := st.Stone, hexc(0x3c3a38), hexc(0xe0d8c0), hexc(0x9a4a32)
	switch k {
	case BMonastery:
		// 서쪽 사각탑(흉벽 + 모서리 작은 첨탑, 첨탑 지붕 없음) + 플린트 벽 본당
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa8a090))
		euNave(m, 0.3, 0.9, 2.3, 1.7, 0.6, flint, MatStone, st.Roof, st.RoofM, 1.0, false)
		quoins(m, lime, 0.3, 0.9, 2.3, 1.7, 0, 0.6)
		top := euTower(m, 2.55, 1.3, 0.24, 1.35, lime.Scale(0.95), MatCut)
		capBattle(m, 2.55, 1.3, 0.24, top, lime, true)
	case BCastle:
		// 동심원 성: 해자 + 바깥 성벽 + 높은 안 성벽, 굵은 원통탑 평탑, 쌍탑 성문
		moatRing(m, 0.0, 0.0, 4.0, 4.0, 0.2)
		pave(m, 0.2, 0.2, 3.8, 3.8, hexc(0xa8a090))
		wallLoop(m, 0.3, 0.3, 3.7, 3.7, 0.45, 0.14, MatStone, stone, parSquare, 0.06, 0.34, 0.6, 1.1, 2, RGB{}, 0.5)
		wallLoop(m, 0.8, 0.8, 3.2, 3.2, 0.85, 0.2, MatStone, stone, parSquare, 0.08, 0.5, 1.05, 2.4, 2, RGB{}, 0.4)
		m.Begin(2)
		for _, s := range []float64{-1, 1} {
			m.SetMat(MatStone)
			m.Cylinder(2.0+s*0.32, 3.2, 0, 1.2, 0.2, 14, stone)
			m.Cylinder(2.0+s*0.32, 3.2, 1.2, 0.08, 0.22, 14, stone)
		}
		flagAt(m, 2.0, 2.0, 1.6, pc)
	case BTower:
		// 지붕 없는 원통탑 + 흉벽
		m.Begin(1)
		m.SetMat(MatStone)
		m.Cylinder(0.5, 0.5, 0, 1.3, 0.3, 14, stone)
		m.Cylinder(0.5, 0.5, 1.3, 0.1, 0.33, 14, stone)
		slits(m, wface{'y', 0.8}, 0.42, 0.58, 0.7, 0.18, 1)
		flagAt(m, 0.5, 0.5, 1.7, pc)
	case BMarket:
		// 기둥 위 2층 시장 홀(1층은 트인 기둥)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xa8a090))
		m.Begin(1)
		colRow(m, v3(1.0, 1.0, 0), v3(3.0, 1.0, 0), 5, 0.42, 0.04, colPost, st.Wood, RGB{})
		colRow(m, v3(1.0, 2.2, 0), v3(3.0, 2.2, 0), 5, 0.42, 0.04, colPost, st.Wood, RGB{})
		m.SetMat(MatPlaster)
		m.Box(0.9, 0.9, 0.42, 3.1, 2.3, 0.85, st.base.Wall, st.base.Wall)
		halfTimber(m, st, 0.9, 0.9, 3.1, 2.3, 0.42, 0.85)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.08, pitch: 0.9, roof: tile, eave: st.Wood, ridgeH: 0.025, mat: st.RoofM}, 0.9, 0.9, 3.1, 2.3, 0.85)
		stallsRow(m, []float64{0.5, 1.6, 2.7}, 2.8, hexc(0x2a4a7a).Mix(hexc(0xf0ece0), 0.4), st.Wood, MatCloth)
	default:
		return false
	}
	return true
}

func ebCelts(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	stone, lime, thatch := hexc(0x8e8a80), hexc(0xece6d6), st.Roof
	switch k {
	case BTownCenter, BCastle:
		// 탑가옥(좁고 높은 석탑, 계단형 아일랜드식 총안) + 바운 담
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0x9a9480))
		m.Begin(1)
		pts := []V3{v3(0.4, 0.4, 0), v3(0.4, 3.6, 0), v3(3.6, 3.6, 0), v3(3.6, 0.4, 0)}
		for i := 0; i < 4; i++ {
			a, b := pts[i], pts[(i+1)%4]
			if i == 1 {
				mid := lerp3(a, b, 0.5)
				eaCityWall(m, 4, a, mid.Sub(v3(0.3, 0, 0)), 0.55, 0.16, stone, stone)
				eaCityWall(m, 4, mid.Add(v3(0.3, 0, 0)), b, 0.55, 0.16, stone, stone)
				continue
			}
			eaCityWall(m, 4, a, b, 0.55, 0.16, stone, stone)
		}
		for _, p := range []V3{pts[1], pts[3]} {
			m.SetMat(MatStone)
			m.Cylinder(p.X, p.Y, 0, 0.75, 0.16, 12, stone)
			m.Cone(p.X, p.Y, 0.75, 0.2, 0.18, 12, stone.Scale(0.9))
		}
		th := 1.9
		if k == BTownCenter {
			th = 1.6
		}
		m.Begin(2)
		m.SetMat(MatStone)
		m.Box(1.4, 1.3, 0, 2.4, 2.2, th, stone, stone)
		slits(m, wface{'y', 2.2}, 1.5, 2.3, th*0.4, 0.16, 2)
		slits(m, wface{'y', 2.2}, 1.5, 2.3, th*0.7, 0.16, 2)
		slits(m, wface{'x', 2.4}, 1.4, 2.1, th*0.55, 0.16, 2)
		pp := []V3{v3(1.4, 1.3, 0), v3(1.4, 2.2, 0), v3(2.4, 2.2, 0), v3(2.4, 1.3, 0)}
		for i := 0; i < 4; i++ {
			parapet(m, parStepped, pp[i], pp[(i+1)%4], th, 0.1, stone, RGB{})
		}
		if k == BTownCenter {
			m.Begin(1)
			m.SetMat(MatPlaster)
			m.Box(2.6, 1.0, 0, 3.3, 2.6, 0.4, lime, lime)
			m.Begin(2)
			eaRoof(m, &eaRoofP{form: eaHip, o: 0.12, pitch: 1.0, roof: thatch, eave: st.Wood, ridgeH: 0.03, mat: MatThatch}, 2.6, 1.0, 3.3, 2.6, 0.4)
		}
		flagAt(m, 1.9, 1.75, th+0.6, pc)
	case BMonastery:
		// 작은 석조 본당(가파른 돌지붕) + 따로 선 라운드 타워(원뿔 돌모자)
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0x9a9480))
		euNave(m, 0.3, 0.5, 1.6, 1.3, 0.45, stone, MatStone, stone.Scale(0.85), MatStone, 1.8, true)
		irishRoundTower(m, 2.2, 2.2, 0.17, 1.9, stone)
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(1.0, 2.2, 0, 1.08, 2.28, 0.5, stone.Scale(1.1), stone)
		m.Box(0.88, 2.2, 0.32, 1.2, 2.28, 0.4, stone.Scale(1.1), stone)
	case BTower:
		irishRoundTower(m, 0.5, 0.5, 0.2, 1.7, stone)
		flagAt(m, 0.4, 0.6, 1.2, pc)
	case BMarket:
		// 하이 크로스 둘레 노천 장터
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0x9a9480))
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(1.85, 1.85, 0, 2.15, 2.15, 0.12, stone, stone)
		m.Box(1.95, 1.95, 0.12, 2.05, 2.05, 0.8, stone, stone)
		m.Box(1.8, 1.95, 0.55, 2.2, 2.05, 0.63, stone, stone)
		m.LatheAxis(v3(2.0, 1.94, 0.59), v3(0, 1, 0), 0.12, [][2]float64{{0, 0.13}, {1, 0.13}}, 12, stone.Scale(0.95), false)
		for _, p := range [][2]float64{{0.6, 0.6}, {2.8, 0.6}, {0.6, 2.8}} {
			tent(m, p[0], p[1], 0.7, 0.55, 0.36, hexc(0x3a6a3a).Mix(hexc(0xf0ece0), 0.4))
		}
	default:
		return false
	}
	return true
}

func irishRoundTower(m *Mesh, cx, cy, r, h float64, c RGB) {
	m.Begin(2)
	old := m.SetMat(MatStone)
	defer m.SetMat(old)
	m.Frustum(cx, cy, 0, h, r, r*0.85, 14, c)
	m.SetMat(MatFlat)
	m.Face(darkDoor, v3(cx+r*0.95, cy-0.035, h*0.25), v3(cx+r*0.95, cy+0.035, h*0.25), v3(cx+r*0.95, cy+0.035, h*0.33), v3(cx+r*0.95, cy-0.035, h*0.33))
	for i := 0; i < 4; i++ {
		a := float64(i) / 4 * 2 * math.Pi
		p := v3(cx+math.Cos(a)*r*0.87, cy+math.Sin(a)*r*0.87, h*0.9)
		tg := v3(-math.Sin(a), math.Cos(a), 0).Mul(0.025)
		m.Face(darkDoor, p.Sub(tg), p.Add(tg), p.Add(tg).Add(v3(0, 0, 0.06)), p.Sub(tg).Add(v3(0, 0, 0.06)))
	}
	m.SetMat(MatStone)
	m.Cone(cx, cy, h, r*1.6, r*0.9, 14, c.Scale(0.88))
}

func ebFranks(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	tuf, slate := hexc(0xefe8d8), hexc(0x3e4656)
	switch k {
	case BMonastery:
		// 쌍탑 고딕 정면 + 플라잉 버트레스
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8b0a0))
		euNave(m, 0.4, 0.9, 2.2, 1.9, 0.85, tuf, MatCut, slate, MatSlate, 1.3, false)
		m.Begin(1)
		m.SetMat(MatCut)
		for x := 0.6; x < 2.2; x += 0.4 {
			m.Box(x-0.04, 1.9, 0, x+0.04, 2.15, 0.6, tuf, tuf)
			m.Rod(v3(x, 2.12, 0.6), v3(x, 1.92, 0.82), 0.02, 0.02, 4, tuf)
		}
		for _, y := range []float64{0.95, 1.85} {
			top := euTower(m, 2.4, y, 0.2, 1.45, tuf, MatCut)
			capBattle(m, 2.4, y, 0.2, top, tuf, false)
		}
		m.Begin(2)
		m.SetMat(MatFlat)
		m.LatheAxis(v3(2.61, 1.4, 0.95), v3(1, 0, 0), 0.01, [][2]float64{{0, 0.18}, {1, 0.18}}, 12, hexc(0x3a4a8a), true)
	case BMarket:
		// 기둥 위에 지붕만 얹은 목조 장옥(halle)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb8b0a0))
		m.Begin(1)
		for x := 0.6; x <= 3.41; x += 0.4 {
			for _, y := range []float64{0.8, 1.9, 3.0} {
				acol(m, x, y, 0, 0.5, 0.035, colPost, st.Wood, RGB{})
			}
		}
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.12, pitch: 1.0, roof: slate, eave: st.Wood, ridgeH: 0.03, mat: MatSlate}, 0.5, 0.7, 3.5, 3.1, 0.5)
	default:
		return false
	}
	return true
}

func ebBurgundy(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	brick, lime := hexc(0xa85a3e), st.Stone
	switch k {
	case BTownCenter, BMarket:
		// 직물 회관(긴 2층 벽돌) + 높은 팔각 상부 종루(회관만)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb0a898))
		m.Begin(1)
		m.SetMat(MatBrick)
		m.Box(0.3, 0.4, 0, 3.0, 1.4, 0.85, brick, brick)
		for x := 0.5; x < 2.9; x += 0.3 {
			pointedArch(m, wface{'y', 1.4}, x, 0.08, 0.14, 0.32, darkDoor)
			pointedArch(m, wface{'y', 1.4}, x, 0.48, 0.12, 0.28, darkDoor)
		}
		stepGable(m, brick, true, 0.3, 0.4, 3.0, 1.4, 0.85, 0.7)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.04, pitch: 1.3, roof: st.Roof, eave: brick, gable: brick, ridgeH: 0.025}, 0.3, 0.4, 3.0, 1.4, 0.85)
		if st.Has(FPattern) {
			diamondPattern(m, true, 0.3, 0.4, 3.0, 1.4, 0.85, 0.65, 0.04, st.Roof2)
		}
		if k == BTownCenter {
			top := euTower(m, 3.35, 0.9, 0.26, 1.8, brick, MatBrick)
			m.SetMat(MatCut)
			m.Prism(3.35, 0.9, top, 0.45, 0.2, 8, lime)
			capBattle(m, 3.35, 0.9, 0.26, top, brick, true)
			m.SetMat(MatSlate)
			m.Cone(3.35, 0.9, top+0.45, 0.45, 0.21, 8, hexc(0x3a3a40))
			flagAt(m, 3.7, 3.7, 1.4, pc)
		} else {
			stallsRow(m, []float64{0.6, 1.7, 2.8}, 2.4, hexc(0x7a2a2a).Mix(hexc(0xf0ece0), 0.4), st.Wood, MatCloth)
		}
	case BMonastery:
		// 로마네스크 수도원 + 교차부 팔각탑
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb0a898))
		euNave(m, 0.3, 1.0, 2.7, 1.8, 0.7, lime, MatCut, st.Roof, st.RoofM, 0.9, true)
		euNave(m, 1.2, 0.4, 2.0, 2.4, 0.66, lime, MatCut, st.Roof, st.RoofM, 0.9, true)
		m.Begin(3)
		m.SetMat(MatCut)
		m.Prism(1.6, 1.4, 0.9, 0.55, 0.3, 8, lime)
		m.SetMat(st.RoofM)
		m.Cone(1.6, 1.4, 1.45, 0.5, 0.32, 8, st.Roof)
	case BCastle:
		// 해자에 둘러싸인 물 위 성(그라벤스테인)
		moatRing(m, 0.0, 0.0, 4.0, 4.0, 0.42)
		wallLoop(m, 0.45, 0.45, 3.55, 3.55, 0.7, 0.18, MatStone, lime, parSquare, 0.07, 0.3, 0.85, 0.75, 0, RGB{}, 0.6)
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(1.3, 1.2, 0, 2.7, 2.6, 1.5, lime, lime)
		pp := []V3{v3(1.3, 1.2, 0), v3(1.3, 2.6, 0), v3(2.7, 2.6, 0), v3(2.7, 1.2, 0)}
		for i := 0; i < 4; i++ {
			parapet(m, parSquare, pp[i], pp[(i+1)%4], 1.5, 0.09, lime, RGB{})
		}
		for _, p := range pp {
			m.SetMat(MatStone)
			m.Cylinder(p.X, p.Y, 1.2, 0.45, 0.1, 10, lime)
			m.SetMat(MatSlate)
			m.Cone(p.X, p.Y, 1.65, 0.3, 0.11, 10, hexc(0x3a3a40))
		}
		m.SetMat(MatPlank)
		m.Box(1.8, 3.55, 0.25, 2.2, 4.0, 0.3, st.Wood, st.Wood)
		flagAt(m, 2.0, 1.9, 2.2, pc)
	default:
		return false
	}
	return true
}

func ebSaxons(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	plank, thatch, earth, stone := hexc(0x8a6a48), st.Roof, hexc(0x8a7a50), st.Stone
	switch k {
	case BTownCenter:
		// 판자벽 긴 홀(박공 끝 높은 문, 굴뚝 없음)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0x9a9070))
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(0.4, 1.0, 0, 3.6, 2.3, 0.55, plank, plank)
		door(m, wface{'x', 3.6}, 1.65, 0.28, 0, 0.48)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.14, pitch: 1.2, sag: 0.1, roof: thatch, eave: plank, gable: plank, ridgeH: 0.035, mat: MatThatch}, 0.4, 1.0, 3.6, 2.3, 0.55)
		flagAt(m, 3.7, 3.7, 1.3, pc)
	case BHouse:
		// 반지하 오두막: 땅에 붙은 맞배 이엉 지붕만
		m.Begin(1)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.08, pitch: 1.3, sag: 0.1, roof: thatch, eave: plank, gable: plank, ridgeH: 0.03, mat: MatThatch}, 0.5, 0.55, 1.5, 1.45, 0.12)
		m.SetMat(MatPlank)
		m.Box(0.5, 0.55, 0, 1.5, 1.45, 0.12, plank, plank)
		door(m, wface{'x', 1.5}, 1.0, 0.18, 0, 0.32)
	case BMonastery:
		// 낮고 굵은 석조 탑: 롱앤쇼트 모서리 돌 + 세로 띠돌, 첨탑 없음
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0x9a9070))
		euNave(m, 0.3, 0.9, 1.9, 1.7, 0.5, st.base.Wall, MatPlaster, st.Roof, st.RoofM, 1.1, true)
		m.Begin(2)
		m.SetMat(MatPlaster)
		z := 0.0
		for i, w := range []float64{0.34, 0.3, 0.26} {
			h := 0.45
			m.Box(2.25-w, 1.3-w, z, 2.25+w, 1.3+w, z+h, st.base.Wall, st.base.Wall)
			m.SetMat(MatFlat)
			for _, u := range []float64{-w * 0.5, 0, w * 0.5} {
				wface{'y', 1.3 + w}.quad(m, stone.Scale(0.85), 2.25+u-0.012, z, 2.25+u+0.012, z+h, 0.004)
			}
			for _, c := range [][2]float64{{-1, 1}, {1, 1}} {
				for zz := z; zz < z+h; zz += 0.1 {
					l := ternF(int((zz-z)/0.1)%2 == 0, 0.08, 0.03)
					wface{'y', 1.3 + w}.quad(m, stone, 2.25+c[0]*w-ternF(c[0] > 0, l, 0), zz, 2.25+c[0]*w+ternF(c[0] < 0, l, 0), zz+0.05, 0.006)
				}
			}
			m.SetMat(MatPlaster)
			z += h
			_ = i
		}
		m.Box(2.0, 1.05, z, 2.5, 1.55, z+0.04, stone, stone)
	case BCastle:
		// 버: 흙 둔덕 + 목책 + 목책문, 석조 성 없음
		pave(m, 0.05, 0.05, 3.95, 3.95, hexc(0x9a9070))
		m.Begin(1)
		pts := []V3{v3(0.3, 0.3, 0), v3(0.3, 3.7, 0), v3(3.7, 3.7, 0), v3(3.7, 0.3, 0)}
		for i := 0; i < 4; i++ {
			a, b := pts[i], pts[(i+1)%4]
			segs := [][2]V3{{a, b}}
			if i == 1 {
				mid := lerp3(a, b, 0.5)
				segs = [][2]V3{{a, mid.Sub(v3(0.3, 0, 0))}, {mid.Add(v3(0.3, 0, 0)), b}}
			}
			for _, s := range segs {
				earthBank(m, []V3{s[0], s[1]}, 0.32, 0.5, earth, false)
				p0 := len(m.Parts)
				eaFence(m, 3, s[0], s[1], 0.45, 0.05, plank.Scale(0.8), RGB{})
				liftParts(m, p0, 0, 0, 0.3)
			}
		}
		woodTower(m, 2.0, 3.75, 0.2, 0.75, plank.Scale(0.8), thatch)
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(1.0, 1.2, 0, 3.0, 2.2, 0.45, plank, plank)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.12, pitch: 1.2, roof: thatch, eave: plank, gable: plank, ridgeH: 0.03, mat: MatThatch}, 1.0, 1.2, 3.0, 2.2, 0.45)
		flagAt(m, 3.5, 0.5, 1.4, pc)
	case BTower:
		woodTower(m, 0.5, 0.5, 0.24, 1.1, plank.Scale(0.8), thatch)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	default:
		return false
	}
	return true
}

func ebGoths(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	ash, tile := hexc(0xd8cca8), hexc(0xb8603a)
	switch k {
	case BTownCenter:
		// 낮은 경사 기와 지붕의 로마식 회랑 건물 + 말굽 아치 입구
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb8ae98))
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.4, 0.4, 0, 3.4, 2.4, 0.7, ash, ash)
		horseshoeDoor(m, wface{'y', 2.4}, 1.9, 0.36, 0.55)
		colRow(m, v3(0.5, 2.6, 0), v3(3.3, 2.6, 0), 8, 0.5, 0.035, colCorinth, ash, ash)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.1, pitch: 0.45, roof: tile, eave: ash, ridgeH: 0.02}, 0.35, 0.35, 3.45, 2.75, 0.7)
		flagAt(m, 3.7, 3.7, 1.3, pc)
	case BMonastery:
		// 작은 십자형 마름돌 교회 + 말굽 아치 문, 높은 탑 없음
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8ae98))
		euNave(m, 0.4, 1.1, 2.6, 1.8, 0.6, ash, MatCut, tile, MatTile, 0.55, true)
		euNave(m, 1.2, 0.5, 1.9, 2.4, 0.56, ash, MatCut, tile, MatTile, 0.55, true)
		horseshoeDoor(m, wface{'y', 2.4}, 1.55, 0.2, 0.4)
	case BCastle:
		// 로마 성벽 재사용(사각탑)
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb0a890))
		wallLoop(m, 0.3, 0.3, 3.7, 3.7, 0.7, 0.2, MatCut, ash, parSquare, 0.07, 0.38, 0.95, 1.1, 0, RGB{}, 0.6)
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(1.2, 1.2, 0, 2.8, 2.4, 0.65, ash, ash)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.08, pitch: 0.45, roof: tile, eave: ash, ridgeH: 0.02}, 1.2, 1.2, 2.8, 2.4, 0.65)
		flagAt(m, 3.5, 0.5, 1.5, pc)
	default:
		return false
	}
	return true
}

// horseshoeDoor: 말굽 아치 문(원이 문 폭보다 넓게 돈다)
func horseshoeDoor(m *Mesh, f wface, u, w, h float64) {
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	r := w * 0.6
	zc := h - r
	f.quad(m, darkDoor, u-w/2, 0, u+w/2, zc, 0.005)
	n := 10
	for i := 0; i < n; i++ {
		a0 := -0.35 + (math.Pi+0.7)*float64(i)/float64(n)
		a1 := -0.35 + (math.Pi+0.7)*float64(i+1)/float64(n)
		m.Face(darkDoor, f.p(u, zc, 0.005), f.p(u+math.Cos(a0)*r, zc+math.Sin(a0)*r, 0.005), f.p(u+math.Cos(a1)*r, zc+math.Sin(a1)*r, 0.005))
	}
}

func ebTeutons(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	brick, terra := hexc(0xa8583a), hexc(0xc87a54)
	switch k {
	case BTownCenter:
		// 벽돌 계단 박공 시청
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb0a090))
		m.Begin(1)
		m.SetMat(MatBrick)
		m.Box(0.6, 0.8, 0, 3.4, 2.2, 0.9, brick, brick)
		for x := 0.8; x < 3.3; x += 0.35 {
			pointedArch(m, wface{'y', 2.2}, x, 0.1, 0.16, 0.36, darkDoor)
			pointedArch(m, wface{'y', 2.2}, x, 0.5, 0.12, 0.3, darkDoor)
		}
		m.SetMat(MatTile)
		band(m, terra, 0.6, 0.8, 3.4, 2.2, 0.44, 0.48, 0)
		stepGable(m, brick, false, 0.6, 0.8, 3.4, 2.2, 0.9, 0.8)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.04, pitch: 1.2, roof: st.Roof, eave: brick, gable: brick, ridgeH: 0.025}, 0.6, 0.8, 3.4, 2.2, 0.9)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BMonastery:
		// 높은 서쪽 탑 하나 + 가파른 지붕의 벽돌 홀 교회
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb0a090))
		euNave(m, 0.3, 0.8, 2.1, 1.9, 0.85, brick, MatBrick, st.Roof, MatTile, 1.5, false)
		top := euTower(m, 2.45, 1.35, 0.26, 1.7, brick, MatBrick)
		m.SetMat(MatTile)
		m.Pyramid(2.19, 1.09, 2.71, 1.61, top, 0.9, st.Roof)
	case BCastle:
		// 수도원형 성: 높은 지붕 4동이 정사각 안뜰을 감싸고, 한 모서리 높은 사각탑, 아치 다리 끝 단츠커
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb0a090))
		moatRing(m, 0.05, 0.05, 3.95, 3.95, 0.18)
		for _, b := range [][4]float64{{0.5, 0.5, 3.0, 1.0}, {0.5, 1.0, 1.0, 3.0}, {2.5, 1.0, 3.0, 3.0}, {1.0, 2.5, 2.5, 3.0}} {
			m.Begin(1)
			m.SetMat(MatBrick)
			m.Box(b[0], b[1], 0, b[2], b[3], 0.95, brick, brick)
			for _, u := range []float64{0.3, 0.6} {
				slits(m, wface{'y', b[3]}, b[0]+0.1, b[2]-0.1, 0.95*u, 0.14, int((b[2]-b[0])/0.3))
				slits(m, wface{'x', b[2]}, b[1]+0.1, b[3]-0.1, 0.95*u, 0.14, int((b[3]-b[1])/0.3))
			}
			m.Begin(2)
			eaRoof(m, &eaRoofP{form: eaHip, o: 0.04, pitch: 1.3, roof: st.Roof, eave: brick, ridgeH: 0.02}, b[0], b[1], b[2], b[3], 0.95)
		}
		top := euTower(m, 2.75, 2.75, 0.3, 1.9, brick, MatBrick)
		m.SetMat(MatTile)
		m.Pyramid(2.45, 2.45, 3.05, 3.05, top, 0.6, st.Roof)
		// 단츠커
		m.Begin(1)
		m.SetMat(MatBrick)
		m.Box(3.0, 1.6, 0.55, 3.55, 1.9, 0.75, brick, brick)
		for _, x := range []float64{3.2, 3.42} {
			m.Box(x-0.05, 1.6, 0, x+0.05, 1.9, 0.55, brick, brick)
		}
		m.Box(3.5, 1.45, 0, 3.85, 2.05, 1.05, brick, brick)
		flagAt(m, 2.75, 2.75, 2.8, pc)
	default:
		return false
	}
	return true
}

func ebBohemia(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	plas, red, dark, stone := hexc(0xf0e8d8), st.Roof, hexc(0x3a3a40), st.Stone
	switch k {
	case BTownCenter:
		// 구시청: 모서리 높은 사각 석탑 + 꼭대기 회랑과 네 모서리 작은 첨탑 + 돌출 예배당 창
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb0a898))
		m.Begin(1)
		m.SetMat(MatPlaster)
		m.Box(0.4, 0.6, 0, 2.7, 2.2, 0.85, plas, plas)
		for x := 0.6; x < 2.6; x += 0.35 {
			pointedArch(m, wface{'y', 2.2}, x, 0.35, 0.12, 0.3, darkDoor)
		}
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.05, pitch: 1.1, roof: red, eave: plas, gable: plas, ridgeH: 0.025}, 0.4, 0.6, 2.7, 2.2, 0.85)
		top := euTower(m, 3.15, 1.4, 0.32, 2.0, stone, MatCut)
		capBattle(m, 3.15, 1.4, 0.32, top, stone, true)
		m.SetMat(MatSlate)
		m.Pyramid(2.9, 1.15, 3.4, 1.65, top+0.12, 0.6, dark)
		clockFace(m, 3.47, 1.4, top-0.35, 0.12)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BMonastery:
		// 틴 성당: 쌍탑마다 작은 첨탑을 두 단 두른 검은 바늘 첨탑
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb0a898))
		euNave(m, 0.3, 0.8, 2.0, 1.9, 0.85, stone, MatCut, red, MatTile, 1.3, false)
		for _, y := range []float64{0.9, 1.8} {
			top := euTower(m, 2.35, y, 0.2, 1.5, stone, MatCut)
			capSpire(m, 2.35, y, 0.2, top, 1.05, dark, MatSlate, 2)
		}
	case BCastle:
		// 높은 바위 위 층층 성: 아래 궁전 → 가운데 탑 → 꼭대기 사각 대탑(카를슈테인)
		rockOutcrop(m, 2.0, 2.0, 1.9, 0.5, hexc(0x8a8070))
		p0 := len(m.Parts)
		m.Begin(1)
		wallLoop(m, 0.4, 0.4, 3.6, 3.6, 0.45, 0.14, MatStone, stone, parSquare, 0.06, 0, 0, 0, 0, RGB{}, 0.6)
		m.Begin(1)
		m.SetMat(MatPlaster)
		m.Box(0.6, 2.4, 0, 2.4, 3.3, 0.7, plas, plas)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.04, pitch: 1.1, roof: red, eave: plas, gable: plas, ridgeH: 0.02}, 0.6, 2.4, 2.4, 3.3, 0.7)
		top := euTower(m, 1.6, 1.5, 0.3, 1.25, stone, MatCut)
		m.SetMat(MatSlate)
		m.Pyramid(1.3, 1.2, 1.9, 1.8, top, 0.5, dark)
		m.Begin(3)
		m.SetMat(MatCut)
		m.Box(2.4, 0.7, 0, 3.3, 1.6, 2.0, stone, stone)
		capBattle(m, 2.85, 1.15, 0.45, 2.0, stone, false)
		m.SetMat(MatSlate)
		m.Pyramid(2.45, 0.75, 3.25, 1.55, 2.1, 0.55, dark)
		liftParts(m, p0, 0, 0, 0.5)
		flagAt(m, 2.85, 1.15, 3.3, pc)
	case BTower:
		top := euTower(m, 0.5, 0.5, 0.26, 1.35, stone, MatCut)
		capBattle(m, 0.5, 0.5, 0.26, top, stone, true)
		m.SetMat(MatSlate)
		m.Pyramid(0.3, 0.3, 0.7, 0.7, top+0.1, 0.4, dark)
		flagAt(m, 0.5, 0.5, 2.0, pc)
	default:
		return false
	}
	return true
}

func ebVikings(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	turf, tar, wood, earth := hexc(0x5a6a3a), hexc(0x2a1e16), st.Wood, hexc(0x7a6a48)
	switch k {
	case BTownCenter:
		// 족장 긴집: 배처럼 불룩한 벽 + 잔디 지붕, 창 없음
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0x8a8a5a))
		vikingHall(m, 0.4, 1.0, 3.6, 2.6, turf, wood)
		flagAt(m, 3.7, 3.7, 1.3, pc)
	case BMonastery:
		// 스타브 교회
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0x8a8a5a))
		staveChurch(m, 1.4, 1.4, 1.2, tar, tar.Scale(1.4))
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0x8a8a5a))
		vikingHall(m, 0.3, 0.3, 2.7, 1.2, turf, wood)
		vikingHall(m, 0.3, 1.6, 1.9, 2.5, turf, wood)
	case BCastle:
		// 흙 둔덕 + 목책(노르웨이에는 석성 드묾) + 긴집
		pave(m, 0.05, 0.05, 3.95, 3.95, hexc(0x8a8a5a))
		m.Begin(1)
		pts := []V3{v3(0.3, 0.3, 0), v3(0.3, 3.7, 0), v3(3.7, 3.7, 0), v3(3.7, 0.3, 0)}
		for i := 0; i < 4; i++ {
			a, b := pts[i], pts[(i+1)%4]
			if i == 1 {
				mid := lerp3(a, b, 0.5)
				for _, s := range [][2]V3{{a, mid.Sub(v3(0.3, 0, 0))}, {mid.Add(v3(0.3, 0, 0)), b}} {
					logRampart(m, s[0], s[1], 0.35, earth, wood.Scale(0.85))
				}
				continue
			}
			logRampart(m, a, b, 0.35, earth, wood.Scale(0.85))
		}
		vikingHall(m, 0.9, 1.1, 3.1, 2.4, turf, wood)
		woodTower(m, 2.0, 3.6, 0.18, 0.8, wood, turf)
		flagAt(m, 3.5, 0.5, 1.4, pc)
	case BTower:
		woodTower(m, 0.5, 0.5, 0.24, 1.1, wood, turf)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BMarket:
		// 해안 교역지: 판자 노점 + 선창
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0x9a9070))
		water(m, v3(0, 3.0, 0), v3(4, 3.0, 0), v3(4, 4, 0), v3(0, 4, 0))
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(1.2, 2.6, 0, 1.6, 3.9, 0.08, wood, wood)
		for _, x := range []float64{0.5, 2.0, 3.0} {
			m.Box(x, 1.2, 0, x+0.6, 1.5, 0.25, wood, wood.Scale(1.1))
			goods(m, x+0.3, 1.7)
		}
	default:
		return false
	}
	return true
}

// vikingHall: 벽이 바깥으로 불룩한 긴집 + 땅까지 내려온 잔디·이엉 지붕
func vikingHall(m *Mesh, x0, y0, x1, y1 float64, roof, wood RGB) {
	m.Begin(1)
	m.SetMat(MatPlank)
	cx := (x0 + x1) / 2
	n := 8
	for i := 0; i < n; i++ {
		t0, t1 := float64(i)/float64(n), float64(i+1)/float64(n)
		b0 := 0.08 * math.Sin(math.Pi*t0)
		b1 := 0.08 * math.Sin(math.Pi*t1)
		xa, xb := x0+(x1-x0)*t0, x0+(x1-x0)*t1
		m.Face(wood, v3(xa, y1+b0, 0), v3(xb, y1+b1, 0), v3(xb, y1+b1, 0.34), v3(xa, y1+b0, 0.34))
		m.Face(wood, v3(xa, y0-b0, 0), v3(xb, y0-b1, 0), v3(xb, y0-b1, 0.34), v3(xa, y0-b0, 0.34))
	}
	m.Face(wood.Scale(0.9), v3(x1, y0, 0), v3(x1, y1, 0), v3(x1, y1, 0.34), v3(x1, y0, 0.34))
	m.Face(wood.Scale(0.9), v3(x0, y0, 0), v3(x0, y1, 0), v3(x0, y1, 0.34), v3(x0, y0, 0.34))
	door(m, wface{'x', x1 + 0.002}, (y0+y1)/2, 0.22, 0, 0.3)
	m.Begin(2)
	eaRoof(m, &eaRoofP{form: eaHip, o: 0.16, pitch: 1.0, sag: 0.1, rSag: 0.08, roof: roof, eave: wood, ridgeH: 0.03, mat: MatThatch}, x0, y0-0.04, x1, y1+0.04, 0.34)
	_ = cx
}

func ebDanes(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	white, black, red, earth, wood := hexc(0xf2ede2), hexc(0x2a2622), hexc(0x9a3a28), hexc(0x7a6a48), st.Wood
	switch k {
	case BTownCenter:
		// 흰 회칠 + 계단 박공 큰 박공집(스타브 겹지붕 없음)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xa8a090))
		m.Begin(1)
		m.SetMat(MatPlaster)
		m.Box(0.6, 0.9, 0, 3.4, 2.3, 0.85, white, white)
		for x := 0.9; x < 3.2; x += 0.45 {
			archDoor(m, wface{'y', 2.3}, x, 0.12, 0.6)
		}
		stepGable(m, white, true, 0.6, 0.9, 3.4, 2.3, 0.85, 0.75)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.04, pitch: 1.1, roof: red, eave: white, gable: white, ridgeH: 0.025}, 0.6, 0.9, 3.4, 2.3, 0.85)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BMonastery:
		// 보른홀름 원형 요새 교회
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa8a090))
		roundChurch(m, 1.2, 1.5, 0.6, 0.95, white, black)
	case BCastle:
		// 트렐레보르: 원형 흙 둔덕 + 목책 + 십자로 문 넷 + 사분면 긴집
		pave(m, 0.05, 0.05, 3.95, 3.95, hexc(0x8a8a5a))
		ringFort(m, 2.0, 2.0, 1.75, earth, wood, 4)
		for _, q := range [][2]float64{{1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
			cx, cy := 2.0+q[0]*0.62, 2.0+q[1]*0.62
			vikingHall(m, cx-0.45, cy-0.16, cx+0.45, cy+0.16, hexc(0x8a7a4a), wood)
		}
		flagAt(m, 2.0, 2.0, 1.4, pc)
	case BTower:
		// 흰 회칠 사각탑 + 계단 박공
		m.Begin(1)
		m.SetMat(MatPlaster)
		m.Box(0.22, 0.22, 0, 0.78, 0.78, 1.2, white, white)
		slits(m, wface{'y', 0.78}, 0.35, 0.65, 0.75, 0.18, 2)
		stepGable(m, white, true, 0.22, 0.22, 0.78, 0.78, 1.2, 0.45)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.02, pitch: 1.4, roof: red, eave: white, gable: white, ridgeH: 0.02}, 0.22, 0.22, 0.78, 0.78, 1.2)
		flagAt(m, 0.5, 0.5, 1.9, pc)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0x8a8a5a))
		vikingHall(m, 0.3, 0.4, 2.7, 1.2, hexc(0x8a7a4a), wood)
		vikingHall(m, 0.3, 1.7, 2.7, 2.5, hexc(0x8a7a4a), wood)
	default:
		return false
	}
	return true
}

func ebVarang(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	log, earth, lime, lead, gold := hexc(0x8a6040), hexc(0x7a6a48), hexc(0xece4d0), hexc(0x7a8590), hexc(0xd8b040)
	switch k {
	case BTownCenter:
		// 데티네츠 안 2층 통나무 저택(테렘)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0x9a9070))
		logTerem(m, 0.8, 0.8, 3.2, 2.4, log)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BMonastery:
		// 석조 교회 + 투구 돔(양파 돔 아님)
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa8a090))
		m.Begin(1)
		m.SetMat(MatPlaster)
		m.Box(0.6, 0.6, 0, 2.2, 2.2, 0.85, lime, lime)
		for _, f := range []wface{{'y', 2.2}, {'x', 2.2}} {
			for _, u := range []float64{1.0, 1.4, 1.8} {
				archDoor(m, f, u, 0.1, 0.7)
			}
		}
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.03, pitch: 0.45, roof: lead, eave: lime, ridgeH: 0.02}, 0.6, 0.6, 2.2, 2.2, 0.85)
		m.Begin(3)
		domeP(m, 1.4, 1.4, 1.0, 0.28, 0.4, 1, gold, lime, false)
	case BCastle:
		// 흙 둔덕 위 통나무 상자벽 + 목탑, 안 테렘
		pave(m, 0.05, 0.05, 3.95, 3.95, hexc(0x9a9070))
		m.Begin(1)
		pts := []V3{v3(0.3, 0.3, 0), v3(0.3, 3.7, 0), v3(3.7, 3.7, 0), v3(3.7, 0.3, 0)}
		for i := 0; i < 4; i++ {
			a, b := pts[i], pts[(i+1)%4]
			if i == 1 {
				mid := lerp3(a, b, 0.5)
				logRampart(m, a, mid.Sub(v3(0.3, 0, 0)), 0.5, earth, log)
				logRampart(m, mid.Add(v3(0.3, 0, 0)), b, 0.5, earth, log)
				continue
			}
			logRampart(m, a, b, 0.5, earth, log)
		}
		for _, p := range [][2]float64{{0.3, 0.3}, {3.7, 0.3}, {0.3, 3.7}, {3.7, 3.7}, {2.0, 3.7}} {
			m.Begin(2)
			m.SetMat(MatLog)
			m.Box(p[0]-0.22, p[1]-0.22, 0, p[0]+0.22, p[1]+0.22, 1.0, log, log)
			m.SetMat(MatPlank)
			m.Pyramid(p[0]-0.27, p[1]-0.27, p[0]+0.27, p[1]+0.27, 1.0, 0.4, log.Scale(0.8))
		}
		logTerem(m, 1.2, 1.2, 2.8, 2.5, log)
		flagAt(m, 2.0, 3.7, 1.8, pc)
	case BTower:
		m.Begin(1)
		m.SetMat(MatLog)
		m.Box(0.22, 0.22, 0, 0.78, 0.78, 1.15, log, log)
		m.SetMat(MatPlank)
		m.Box(0.16, 0.16, 0.9, 0.84, 0.84, 1.15, log.Scale(1.1), log)
		m.Begin(2)
		m.Pyramid(0.12, 0.12, 0.88, 0.88, 1.15, 0.5, log.Scale(0.8))
		flagAt(m, 0.5, 0.5, 1.9, pc)
	default:
		return false
	}
	return true
}

// logTerem: 높은 반지하층 위 2층 통나무 저택 + 판자 지붕
func logTerem(m *Mesh, x0, y0, x1, y1 float64, log RGB) {
	m.Begin(1)
	m.SetMat(MatLog)
	m.Box(x0, y0, 0, x1, y1, 0.9, log, log)
	m.SetMat(MatFlat)
	for _, u := range []float64{0.3, 0.55, 0.8} {
		x := x0 + (x1-x0)*u
		wface{'y', y1}.quad(m, darkDoor, x-0.07, 0.5, x+0.07, 0.68, 0.004)
		wface{'y', y1}.quad(m, hexc(0xd8b890), x-0.1, 0.48, x+0.1, 0.5, 0.006)
	}
	m.SetMat(MatPlank)
	for i := 0; i < 5; i++ {
		m.Box(x1+0.02, (y0+y1)/2-0.15, float64(i)*0.08, x1+0.3-float64(i)*0.06, (y0+y1)/2+0.15, float64(i+1)*0.08, log.Scale(0.9), log)
	}
	m.Begin(2)
	eaRoof(m, &eaRoofP{form: eaGable, o: 0.12, pitch: 1.3, roof: log.Scale(0.75), eave: log, gable: log, ridgeH: 0.03, mat: MatPlank}, x0, y0, x1, y1, 0.9)
}

func ebByz(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	lime, brick, lead := hexc(0xd8c8a8), hexc(0xa8583a), hexc(0x7a8590)
	bands := func(x0, y0, x1, y1, z0, z1 float64) {
		m.SetMat(MatFlat)
		for z := z0 + 0.12; z < z1-0.04; z += 0.16 {
			wface{'y', y1}.quad(m, brick, x0, z, x1, z+0.05, 0.004)
			wface{'x', x1}.quad(m, brick, y0, z, y1, z+0.05, 0.004)
		}
	}
	switch k {
	case BTownCenter:
		// 벽돌 띠 석조 2층 궁(돔 없음)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc0b498))
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.5, 0.6, 0, 3.5, 2.4, 1.0, lime, lime)
		bands(0.5, 0.6, 3.5, 2.4, 0, 1.0)
		for x := 0.8; x < 3.3; x += 0.4 {
			archDoor(m, wface{'y', 2.4}, x, 0.14, 0.38)
			archDoor(m, wface{'y', 2.4}, x, 0.1, 0.8)
		}
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.06, pitch: 0.4, roof: hexc(0xb8603a), eave: lime, ridgeH: 0.02}, 0.5, 0.6, 3.5, 2.4, 1.0)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BCastle:
		// 테오도시우스식: 해자 + 바깥 낮은 성벽 + 안 높은 성벽, 사각·팔각 탑, 석회암에 벽돌 띠, 평탑
		moatRing(m, 0.0, 0.0, 4.0, 4.0, 0.18)
		wallLoop(m, 0.25, 0.25, 3.75, 3.75, 0.45, 0.12, MatCut, lime, parSquare, 0.06, 0.3, 0.6, 1.1, 0, RGB{}, 0.6)
		wallLoop(m, 0.7, 0.7, 3.3, 3.3, 0.95, 0.2, MatCut, lime, parSquare, 0.08, 0.42, 1.25, 0.85, 0, RGB{}, 0.6)
		m.Begin(2)
		for _, p := range [][2]float64{{0.7, 3.3}, {3.3, 3.3}, {3.3, 0.7}} {
			bands(p[0]-0.21, p[1]-0.21, p[0]+0.21, p[1]+0.21, 0, 1.25)
		}
		flagAt(m, 2.0, 2.0, 1.6, pc)
	case BTower:
		m.Begin(1)
		m.SetMat(MatCut)
		m.Prism(0.5, 0.5, 0, 1.25, 0.32, 8, lime)
		m.SetMat(MatFlat)
		for z := 0.15; z < 1.2; z += 0.18 {
			m.Cylinder(0.5, 0.5, z, 0.05, 0.325, 8, brick)
		}
		m.SetMat(MatCut)
		m.Cylinder(0.5, 0.5, 1.25, 0.1, 0.34, 8, lime)
		flagAt(m, 0.5, 0.5, 1.7, pc)
	case BBarracks, BMarket:
		// 벽돌 띠 석조(돔 없음). 시장은 주랑(엠볼로스) 길가 가게
		pave(m, 0.15, 0.15, 2.85+ternF(k == BMarket, 1, 0), 2.85+ternF(k == BMarket, 1, 0), hexc(0xc0b498))
		m.Begin(1)
		x1 := ternF(k == BMarket, 3.7, 2.7)
		m.SetMat(MatCut)
		m.Box(0.3, 0.3, 0, x1, 1.1, 0.7, lime, lime)
		bands(0.3, 0.3, x1, 1.1, 0, 0.7)
		for x := 0.55; x < x1-0.1; x += 0.4 {
			archDoor(m, wface{'y', 1.1}, x, 0.18, 0.42)
		}
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.04, pitch: 0.45, roof: hexc(0xb8603a), eave: lime, gable: lime, ridgeH: 0.02}, 0.3, 0.3, x1, 1.1, 0.7)
		if k == BMarket {
			colRow(m, v3(0.4, 1.35, 0), v3(3.6, 1.35, 0), 9, 0.5, 0.03, colCorinth, lime, lime)
			m.SetMat(MatTile)
			m.Face(hexc(0xb8603a), v3(0.3, 1.1, 0.62), v3(3.7, 1.1, 0.62), v3(3.7, 1.45, 0.5), v3(0.3, 1.45, 0.5))
			stallsRow(m, []float64{0.6, 1.7, 2.8}, 2.5, hexc(0x5a2a6a).Mix(hexc(0xf0ece0), 0.4), st.Wood, MatCloth)
		}
	case BHouse:
		// 돔 없는 2층 집(위층 발코니)
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.4, 0.4, 0, 1.6, 1.6, 0.85, lime, lime)
		bands(0.4, 0.4, 1.6, 1.6, 0, 0.85)
		m.SetMat(MatPlank)
		m.Box(0.6, 1.6, 0.45, 1.4, 1.8, 0.5, st.Wood, st.Wood)
		door(m, wface{'y', 1.6}, 1.0, 0.18, 0, 0.32)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.06, pitch: 0.45, roof: hexc(0xb8603a), eave: lime, ridgeH: 0.02}, 0.4, 0.4, 1.6, 1.6, 0.85)
	default:
		return false
	}
	_ = lead
	return true
}

func ebSpanish(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	ochre, brick, green, white, stone := hexc(0xe6d2a8), hexc(0xb0603e), hexc(0x2a7a4a), hexc(0xf0ece0), st.Stone
	mudejar := func(cx, cy, w, h float64) float64 {
		top := euTower(m, cx, cy, w, h, brick, MatBrick)
		m.SetMat(MatFlat)
		for _, z := range []float64{h * 0.35, h * 0.62, h * 0.85} {
			for _, f := range []wface{{'y', cy + w}, {'x', cx + w}} {
				u := ternF(f.axis == 'y', cx, cy)
				for k2 := -2; k2 <= 2; k2++ {
					c := ternRGB(k2%2 == 0, green, white)
					f.quad(m, c, u+float64(k2)*w*0.32-0.025, z, u+float64(k2)*w*0.32+0.025, z+0.05, 0.006)
				}
			}
		}
		return top
	}
	switch k {
	case BTownCenter:
		// 초록·흰 도자를 박은 무데하르 벽돌 탑이 붙은 회관
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8b898))
		m.Begin(1)
		m.SetMat(MatPlaster)
		m.Box(0.4, 0.6, 0, 2.7, 2.4, 0.8, ochre, ochre)
		for x := 0.7; x < 2.6; x += 0.45 {
			archDoor(m, wface{'y', 2.4}, x, 0.16, 0.4)
		}
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.06, pitch: 0.45, roof: hexc(0xb8603a), eave: ochre, ridgeH: 0.02}, 0.4, 0.6, 2.7, 2.4, 0.8)
		top := mudejar(3.2, 1.4, 0.26, 1.7)
		m.SetMat(MatTile)
		m.Pyramid(2.94, 1.14, 3.46, 1.66, top, 0.4, green)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BHouse:
		// 낮은 황토 벽 안뜰 집 + 기둥 위 곡물창(오레오)
		m.Begin(1)
		m.SetMat(MatPlaster)
		m.Box(0.3, 0.3, 0, 1.3, 1.7, 0.5, ochre, ochre)
		door(m, wface{'x', 1.3}, 1.0, 0.18, 0, 0.34)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.06, pitch: 0.45, roof: hexc(0xb8603a), eave: ochre, ridgeH: 0.02}, 0.3, 0.3, 1.3, 1.7, 0.5)
		m.Begin(1)
		m.SetMat(MatCut)
		for _, p := range [][2]float64{{1.45, 0.45}, {1.85, 0.45}, {1.45, 0.85}, {1.85, 0.85}} {
			m.Box(p[0]-0.03, p[1]-0.03, 0, p[0]+0.03, p[1]+0.03, 0.26, stone, stone)
			m.Box(p[0]-0.06, p[1]-0.06, 0.26, p[0]+0.06, p[1]+0.06, 0.29, stone, stone)
		}
		m.SetMat(MatPlank)
		m.Box(1.38, 0.38, 0.29, 1.92, 0.92, 0.52, st.Wood, st.Wood)
		m.Begin(2)
		m.SetMat(MatTile)
		m.Pyramid(1.33, 0.33, 1.97, 0.97, 0.52, 0.22, hexc(0xb8603a))
	case BMonastery:
		// 단층 로마네스크 교회 + 정면 벨 게이블(종 2~3개), 돔 없음
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc8b898))
		euNave(m, 0.3, 0.9, 2.2, 1.8, 0.6, stone, MatCut, hexc(0xb8603a), MatTile, 0.6, true)
		m.Begin(2)
		m.SetMat(MatCut)
		m.Box(2.2, 1.0, 0, 2.34, 1.7, 1.25, stone, stone)
		m.Face(stone, v3(2.34, 1.0, 1.25), v3(2.34, 1.7, 1.25), v3(2.34, 1.35, 1.45))
		m.Face(stone, v3(2.2, 1.0, 1.25), v3(2.2, 1.7, 1.25), v3(2.2, 1.35, 1.45))
		for _, y := range []float64{1.17, 1.53} {
			archDoor(m, wface{'x', 2.34}, y, 0.14, 1.18)
			m.SetMat(MatMetal)
			m.Lathe(2.27, y, 0.98, 0.1, [][2]float64{{0, 0.05}, {1, 0.02}}, 8, hexc(0xb08a3a), true)
		}
	case BCastle:
		// 바깥 성벽 한쪽에 높은 사각 천수 + 모서리 작은 망루탑 + 벽돌 무늬
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xc0b090))
		wallLoop(m, 0.3, 0.3, 3.7, 3.7, 0.7, 0.18, MatCut, ochre, parSquare, 0.07, 0.3, 0.85, 1.15, 2, RGB{}, 0.6)
		top := euTower(m, 2.8, 1.2, 0.5, 2.1, ochre, MatCut)
		capBattle(m, 2.8, 1.2, 0.5, top, ochre, false)
		for _, p := range [][2]float64{{2.3, 1.7}, {3.3, 1.7}, {3.3, 0.7}} {
			m.SetMat(MatCut)
			m.Cylinder(p[0], p[1], top-0.25, 0.3, 0.07, 10, ochre)
			m.Cone(p[0], p[1], top+0.05, 0.12, 0.08, 10, ochre.Scale(0.95))
		}
		flagAt(m, 2.8, 1.2, 3.1, pc)
	case BTower:
		// 알바라나 탑: 성벽 앞에 떨어져 서서 아치 다리로 잇는다
		m.Begin(1)
		m.SetMat(MatCut)
		m.Prism(0.62, 0.62, 0, 1.25, 0.26, 8, ochre)
		capBattle(m, 0.62, 0.62, 0.2, 1.25, ochre, false)
		m.Box(0.05, 0.5, 0.75, 0.42, 0.74, 0.88, ochre, ochre)
		m.Box(0.05, 0.5, 0, 0.15, 0.74, 0.88, ochre, ochre)
		flagAt(m, 0.62, 0.62, 1.7, pc)
	case BMarket:
		// 아케이드 광장
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xd0c0a0))
		for _, b := range [][4]float64{{0.3, 0.3, 3.7, 0.9}, {0.3, 0.9, 0.9, 3.7}} {
			m.Begin(1)
			m.SetMat(MatPlaster)
			m.Box(b[0], b[1], 0, b[2], b[3], 0.75, ochre, ochre)
			m.Begin(2)
			eaRoof(m, &eaRoofP{form: eaGable, o: 0.04, pitch: 0.45, roof: hexc(0xb8603a), eave: ochre, gable: ochre, ridgeH: 0.02}, b[0], b[1], b[2], b[3], 0.75)
		}
		for x := 1.1; x < 3.6; x += 0.4 {
			archDoor(m, wface{'y', 0.9}, x, 0.24, 0.42)
		}
		stallsRow(m, []float64{1.4, 2.5}, 2.2, hexc(0x2a5a8a).Mix(hexc(0xf0ece0), 0.4), st.Wood, MatCloth)
	default:
		return false
	}
	return true
}

func ebPortugal(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	granite, white, tile := hexc(0x9a9890), hexc(0xf6f2ea), hexc(0xc0603a)
	switch k {
	case BTownCenter:
		// 사각 천수 꼴 회관
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8c0b0))
		m.Begin(1)
		m.SetMat(MatPlaster)
		m.Box(0.4, 0.6, 0, 2.4, 2.4, 0.75, white, white)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.06, pitch: 0.45, roof: tile, eave: white, ridgeH: 0.02}, 0.4, 0.6, 2.4, 2.4, 0.75)
		top := euTower(m, 3.1, 1.5, 0.45, 1.6, granite, MatStone)
		capBattle(m, 3.1, 1.5, 0.45, top, granite, false)
		flagAt(m, 3.1, 1.5, 2.4, pc)
	case BMonastery:
		// 흉벽 달린 뭉툭한 쌍탑 요새 성당
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc8c0b0))
		euNave(m, 0.3, 0.85, 2.0, 1.95, 0.75, granite, MatStone, tile, MatTile, 0.6, true)
		for _, y := range []float64{0.85, 1.95} {
			top := euTower(m, 2.3, y, 0.25, 1.25, granite, MatStone)
			capBattle(m, 2.3, y, 0.25, top, granite, false)
		}
		m.Begin(2)
		m.SetMat(MatStone)
		m.Box(2.05, 1.1, 0, 2.55, 1.7, 0.95, granite, granite)
		archDoor(m, wface{'x', 2.55}, 1.4, 0.28, 0.6)
		capBattle(m, 2.3, 1.4, 0.25, 0.95, granite, false)
	case BCastle:
		// 바위 언덕 위 불규칙 성벽 + 가운데 높은 사각 천수 1기(기마랑이스)
		rockOutcrop(m, 2.0, 2.0, 1.85, 0.35, hexc(0x8a8478))
		p0 := len(m.Parts)
		m.Begin(1)
		pts := []V3{v3(0.5, 0.7, 0), v3(0.4, 2.9, 0), v3(1.6, 3.5, 0), v3(3.2, 3.3, 0), v3(3.6, 1.6, 0), v3(2.6, 0.5, 0)}
		for i := 0; i < len(pts); i++ {
			a, b := pts[i], pts[(i+1)%len(pts)]
			eaCityWall(m, 1, b, a, 0.75, 0.16, granite, granite)
		}
		for _, p := range pts {
			m.SetMat(MatStone)
			m.Box(p.X-0.18, p.Y-0.18, 0, p.X+0.18, p.Y+0.18, 0.95, granite, granite)
			capBattle(m, p.X, p.Y, 0.18, 0.95, granite, false)
		}
		top := euTower(m, 2.0, 2.0, 0.4, 2.0, granite, MatStone)
		capBattle(m, 2.0, 2.0, 0.4, top, granite, false)
		liftParts(m, p0, 0, 0, 0.35)
		flagAt(m, 2.0, 2.0, 3.0, pc)
	case BTower:
		top := euTower(m, 0.5, 0.5, 0.28, 1.3, granite, MatStone)
		capBattle(m, 0.5, 0.5, 0.28, top, granite, false)
		flagAt(m, 0.5, 0.5, 1.9, pc)
	default:
		return false
	}
	return true
}

func ebItaly(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	brick, trav, tile, white, green := hexc(0xa8583a), hexc(0xece4d0), hexc(0xb85a30), hexc(0xf0ece4), hexc(0x3a5a4a)
	switch k {
	case BTownCenter:
		// 팔라초 푸블리코: 붉은 벽돌 회관 + 가늘고 높은 벽돌 탑, 꼭대기만 흰 트래버틴 종루
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8b098))
		m.Begin(1)
		m.SetMat(MatBrick)
		m.Box(0.4, 0.5, 0, 2.8, 2.0, 1.0, brick, brick)
		for x := 0.7; x < 2.7; x += 0.4 {
			pointedArch(m, wface{'y', 2.0}, x, 0.5, 0.14, 0.32, darkDoor)
			archDoor(m, wface{'y', 2.0}, x, 0.2, 0.36)
		}
		pp := []V3{v3(0.4, 0.5, 0), v3(0.4, 2.0, 0), v3(2.8, 2.0, 0), v3(2.8, 0.5, 0)}
		for i := 0; i < 4; i++ {
			swallowMerlons(m, pp[i], pp[(i+1)%4], 1.0, 0.1, brick)
		}
		top := euTower(m, 3.25, 1.2, 0.2, 2.5, brick, MatBrick)
		m.SetMat(MatCut)
		m.Box(3.01, 0.96, top, 3.49, 1.44, top+0.1, trav, trav)
		colRow(m, v3(3.08, 1.03, top+0.1), v3(3.42, 1.03, top+0.1), 3, 0.3, 0.015, colPost, trav, RGB{})
		colRow(m, v3(3.42, 1.03, top+0.1), v3(3.42, 1.37, top+0.1), 3, 0.3, 0.015, colPost, trav, RGB{})
		m.Box(3.05, 1.0, top+0.4, 3.45, 1.4, top+0.46, trav, trav)
		m.SetMat(MatTile)
		m.Pyramid(3.1, 1.05, 3.4, 1.35, top+0.46, 0.25, trav)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BMonastery:
		// 줄무늬 정면 바실리카 + 옆에 따로 선 사각 종탑
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc8c0b0))
		euNave(m, 0.3, 0.9, 2.1, 1.9, 0.85, white, MatMarble, tile, MatTile, 0.5, true)
		m.Begin(1)
		m.SetMat(MatFlat)
		for z := 0.1; z < 0.85; z += 0.12 {
			wface{'y', 1.9}.quad(m, green, 0.3, z, 2.1, z+0.05, 0.004)
			wface{'x', 2.1}.quad(m, green, 0.9, z, 1.9, z+0.05, 0.004)
		}
		top := euTower(m, 2.5, 0.6, 0.18, 1.85, brick, MatBrick)
		m.SetMat(MatFlat)
		for z := 0.3; z < top; z += 0.35 {
			wface{'y', 0.78}.quad(m, brick.Scale(0.8), 2.32, z, 2.68, z+0.025, 0.004)
		}
		m.SetMat(MatTile)
		m.Pyramid(2.3, 0.4, 2.7, 0.8, top, 0.3, tile)
	case BCastle:
		// 스칼리제리식: 네모 성벽·사각탑 모두 제비꼬리 총안 + 높은 사각 천수
		moatRing(m, 0.0, 0.0, 4.0, 4.0, 0.2)
		m.Begin(1)
		pts := []V3{v3(0.35, 0.35, 0), v3(0.35, 3.65, 0), v3(3.65, 3.65, 0), v3(3.65, 0.35, 0)}
		for i := 0; i < 4; i++ {
			a, b := pts[i], pts[(i+1)%4]
			towerWall(m, a, b, 0.75, 0.2, MatBrick, brick, parNone, 0, 0, 0, 0, 0, RGB{})
			d := b.Sub(a).Norm()
			swallowMerlons(m, a.Add(v3(-d.Y, d.X, 0).Mul(0.1)), b.Add(v3(-d.Y, d.X, 0).Mul(0.1)), 0.75, 0.1, brick)
		}
		for _, p := range pts {
			m.Begin(2)
			m.SetMat(MatBrick)
			m.Box(p.X-0.22, p.Y-0.22, 0, p.X+0.22, p.Y+0.22, 1.05, brick, brick)
			pp := []V3{v3(p.X-0.22, p.Y-0.22, 0), v3(p.X-0.22, p.Y+0.22, 0), v3(p.X+0.22, p.Y+0.22, 0), v3(p.X+0.22, p.Y-0.22, 0)}
			for j := 0; j < 4; j++ {
				swallowMerlons(m, pp[j], pp[(j+1)%4], 1.05, 0.09, brick)
			}
		}
		top := euTower(m, 2.0, 2.0, 0.42, 2.0, brick, MatBrick)
		pp := []V3{v3(1.58, 1.58, 0), v3(1.58, 2.42, 0), v3(2.42, 2.42, 0), v3(2.42, 1.58, 0)}
		for j := 0; j < 4; j++ {
			swallowMerlons(m, pp[j], pp[(j+1)%4], top, 0.11, brick)
		}
		flagAt(m, 2.0, 2.0, 2.9, pc)
	case BTower:
		m.Begin(1)
		m.SetMat(MatBrick)
		m.Box(0.24, 0.24, 0, 0.76, 0.76, 1.35, brick, brick)
		pp := []V3{v3(0.24, 0.24, 0), v3(0.24, 0.76, 0), v3(0.76, 0.76, 0), v3(0.76, 0.24, 0)}
		for j := 0; j < 4; j++ {
			swallowMerlons(m, pp[j], pp[(j+1)%4], 1.35, 0.09, brick)
		}
		flagAt(m, 0.5, 0.5, 1.8, pc)
	case BMarket:
		// 1층 아치 회랑 로지아
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8b098))
		m.Begin(1)
		colRow(m, v3(0.8, 2.2, 0), v3(3.2, 2.2, 0), 6, 0.55, 0.04, colCorinth, trav, trav)
		m.SetMat(MatCut)
		m.Box(0.7, 1.2, 0, 3.3, 1.35, 0.6, brick, brick)
		m.Box(0.7, 1.2, 0.55, 3.3, 2.3, 0.62, trav, trav)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.08, pitch: 0.45, roof: tile, eave: trav, ridgeH: 0.02}, 0.7, 1.2, 3.3, 2.3, 0.62)
		stallsRow(m, []float64{0.6, 1.7, 2.8}, 2.8, green.Mix(hexc(0xf0ece0), 0.4), st.Wood, MatCloth)
	default:
		return false
	}
	return true
}

func ebSicily(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	sand, lava, red, white := hexc(0xd8c49a), hexc(0x4e4844), hexc(0xc04a32), hexc(0xf0e8d8)
	switch k {
	case BTownCenter:
		// 지사 궁처럼 평지붕 입방체 + 뾰족 아치(돔 없음)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8b898))
		meBox(m, 0.5, 0.5, 3.5, 2.6, 1.15, MatCut, sand, parLip, 0)
		for x := 0.8; x < 3.3; x += 0.42 {
			pointedArch(m, wface{'y', 2.6}, x, 0.15, 0.22, 0.75, sand.Scale(0.8))
			pointedArch(m, wface{'y', 2.6}, x, 0.3, 0.12, 0.45, darkDoor)
		}
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BMonastery:
		// 입방체 몸체 위 작은 붉은 돔 여럿 + 뾰족 아치 창(산조반니 델리 에레미티)
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc8b898))
		m.Begin(1)
		for _, b := range [][4]float64{{0.4, 0.8, 1.2, 1.8}, {1.2, 0.8, 2.0, 1.8}, {2.0, 0.9, 2.6, 1.7}} {
			flatBox(m, b[0], b[1], b[2], b[3], 0, 0.75, MatCut, sand, parNone, 0, RGB{})
			pointedArch(m, wface{'y', b[3]}, (b[0]+b[2])/2, 0.3, 0.12, 0.35, darkDoor)
		}
		m.Begin(2)
		for _, p := range [][3]float64{{0.8, 1.3, 0.3}, {1.6, 1.3, 0.3}, {2.3, 1.3, 0.22}} {
			domeP(m, p[0], p[1], 0.75, p[2], 0.08, 0, red, sand, false)
		}
		top := euTower(m, 1.6, 2.2, 0.18, 1.3, sand, MatCut)
		m.Begin(3)
		domeP(m, 1.6, 2.2, top, 0.16, 0.05, 0, red, sand, false)
	case BBarracks, BMarket:
		// 평지붕 석조 + 뾰족 아치(돔 없음), 시장은 아랍식 수크 노점
		pave(m, 0.15, 0.15, 2.85+ternF(k == BMarket, 1, 0), 2.85+ternF(k == BMarket, 1, 0), hexc(0xc8b898))
		x1 := ternF(k == BMarket, 3.7, 2.7)
		meBox(m, 0.3, 0.3, x1, 1.1, 0.62, MatCut, sand, parLip, int((x1-0.3)/0.45))
		if k == BMarket {
			stallsRow(m, []float64{0.6, 1.7, 2.8}, 2.2, hexc(0x6a4a2a).Mix(hexc(0xf0ece0), 0.5), st.Wood, MatCloth)
		}
	case BCastle:
		// 성벽 없이 우뚝 선 직사각 노르만 천수(용암석)
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb0a890))
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(1.1, 1.0, 0, 3.0, 2.6, 2.1, lava, lava)
		for _, z := range []float64{0.9, 1.5} {
			for _, u := range []float64{1.4, 2.0, 2.6} {
				pointedArch(m, wface{'y', 2.6}, u, z, 0.16, 0.36, white.Scale(0.85))
			}
			for _, u := range []float64{1.4, 2.2} {
				pointedArch(m, wface{'x', 3.0}, u, z, 0.16, 0.36, white.Scale(0.85))
			}
		}
		capBattle(m, 2.05, 1.8, 0.95, 2.1, lava, false)
		m.Begin(0)
		m.SetMat(MatStone)
		m.Box(0.4, 0.4, 0, 3.6, 3.4, 0.2, sand.Scale(0.8), sand.Scale(0.85))
		flagAt(m, 2.0, 1.8, 2.8, pc)
	default:
		return false
	}
	return true
}

func ebMagyar(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	white, thatch, stone, wood, earth := hexc(0xeae2cc), hexc(0xb89a5a), st.Stone, st.Wood, hexc(0x8a7a50)
	switch k {
	case BTownCenter:
		// 둔덕 위 목조 이슈판 관저
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0x9a9070))
		m.Begin(0)
		m.SetMat(MatGround)
		m.Lathe(2.0, 1.8, 0, 0.3, [][2]float64{{0, 1.6}, {1, 1.3}}, 14, hexc(0x8a8a5a), true)
		p0 := len(m.Parts)
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(1.0, 1.0, 0, 3.0, 2.4, 0.6, wood, wood)
		door(m, wface{'y', 2.4}, 2.0, 0.26, 0, 0.42)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.14, pitch: 1.0, roof: thatch, eave: wood, ridgeH: 0.03, mat: MatThatch}, 1.0, 1.0, 3.0, 2.4, 0.6)
		liftParts(m, p0, 0, 0, 0.3)
		flagAt(m, 3.7, 3.7, 1.3, pc)
	case BMonastery:
		// 마을 원형 교회(로툰다): 둥근 몸 + 작은 반원 후진
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa8a088))
		m.Begin(1)
		m.SetMat(MatPlaster)
		m.Cylinder(1.4, 1.4, 0, 0.8, 0.55, 16, white)
		m.Cylinder(1.95, 1.4, 0, 0.55, 0.25, 12, white)
		archDoor(m, wface{'y', 1.95}, 1.4, 0.14, 0.4)
		m.Begin(2)
		m.SetMat(MatSlate)
		m.Cone(1.4, 1.4, 0.8, 0.55, 0.6, 16, hexc(0x7a4a2a))
		m.Cone(1.95, 1.4, 0.55, 0.22, 0.27, 12, hexc(0x7a4a2a))
	case BCastle:
		// 1241년 이후 언덕 위 석조 탑성
		rockOutcrop(m, 2.0, 2.0, 1.8, 0.45, hexc(0x8a8070))
		p0 := len(m.Parts)
		m.Begin(1)
		pts := ringPts(2.0, 2.0, 1.4, 1.2, 9)
		for i := 0; i < len(pts); i++ {
			eaCityWall(m, 1, pts[(i+1)%len(pts)], pts[i], 0.6, 0.16, stone, stone)
		}
		top := euTower(m, 2.0, 1.9, 0.42, 1.9, stone, MatStone)
		capBattle(m, 2.0, 1.9, 0.42, top, stone, false)
		m.SetMat(MatSlate)
		m.Pyramid(1.62, 1.52, 2.38, 2.28, top+0.08, 0.5, hexc(0x7a4a2a))
		liftParts(m, p0, 0, 0, 0.45)
		flagAt(m, 2.0, 1.9, 3.3, pc)
		_ = earth
	default:
		return false
	}
	return true
}

func ebSlavs(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	log, earth, wood, gold := hexc(0xa7764a), hexc(0x7a6a48), hexc(0x8a6040), hexc(0xd8b040)
	switch k {
	case BTownCenter:
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0x9a9070))
		logTerem(m, 0.8, 0.8, 3.2, 2.5, log)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BMonastery:
		// 목조 교회 + 판자 지붕 위 작은 투구 돔
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0x9a9070))
		m.Begin(1)
		m.SetMat(MatLog)
		m.Box(0.6, 0.8, 0, 2.2, 1.8, 0.7, log, log)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.1, pitch: 1.4, roof: log.Scale(0.7), eave: log, gable: log, ridgeH: 0.03, mat: MatPlank}, 0.6, 0.8, 2.2, 1.8, 0.7)
		m.Begin(3)
		m.SetMat(MatLog)
		m.Prism(1.4, 1.3, 1.1, 0.3, 0.16, 8, log)
		domeP(m, 1.4, 1.3, 1.4, 0.17, 0, 1, gold, log, false)
	case BCastle:
		// 그로드: 원형 흙 둔덕 + 목책 + 목책문탑 + 안 통나무집 무리
		pave(m, 0.05, 0.05, 3.95, 3.95, hexc(0x9a9070))
		ringFort(m, 2.0, 2.0, 1.75, earth, wood, 1)
		woodTower(m, 3.75, 2.0, 0.2, 0.85, wood, wood.Scale(0.8))
		for _, p := range [][2]float64{{1.3, 1.3}, {2.5, 1.3}, {1.3, 2.5}, {2.4, 2.6}} {
			m.Begin(1)
			m.SetMat(MatLog)
			m.Box(p[0]-0.3, p[1]-0.24, 0, p[0]+0.3, p[1]+0.24, 0.36, log, log)
			m.Begin(2)
			eaRoof(m, &eaRoofP{form: eaGable, o: 0.06, pitch: 1.2, roof: log.Scale(0.7), eave: log, gable: log, ridgeH: 0.02, mat: MatPlank}, p[0]-0.3, p[1]-0.24, p[0]+0.3, p[1]+0.24, 0.36)
		}
		flagAt(m, 2.0, 2.0, 1.3, pc)
	case BTower:
		m.Begin(1)
		m.SetMat(MatLog)
		m.Box(0.24, 0.24, 0, 0.76, 0.76, 1.1, log, log)
		m.Begin(2)
		m.SetMat(MatPlank)
		m.Pyramid(0.16, 0.16, 0.84, 0.84, 1.1, 0.5, log.Scale(0.7))
		flagAt(m, 0.5, 0.5, 1.8, pc)
	default:
		return false
	}
	return true
}

func ebBulgar(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	lime, brick, green, stone := hexc(0xe0d4b8), hexc(0xa8583a), hexc(0x4a7a5a), st.Stone
	striped := func(x0, y0, x1, y1, z0, z1 float64) {
		m.SetMat(MatFlat)
		for z := z0 + 0.06; z < z1-0.03; z += 0.1 {
			wface{'y', y1}.quad(m, brick, x0, z, x1, z+0.04, 0.004)
			wface{'x', x1}.quad(m, brick, y0, z, y1, z+0.04, 0.004)
		}
	}
	switch k {
	case BMonastery:
		// 작은 십자형 교회: 붉은 벽돌·흰 돌 줄무늬 + 블라인드 아치 + 도자 원판 + 드럼 위 작은 돔
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8ae98))
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.5, 1.0, 0, 2.5, 1.8, 0.7, lime, lime)
		m.Box(1.1, 0.5, 0, 1.9, 2.3, 0.7, lime, lime)
		striped(0.5, 1.0, 2.5, 1.8, 0, 0.7)
		striped(1.1, 0.5, 1.9, 2.3, 0, 0.7)
		for _, u := range []float64{1.3, 1.7} {
			archDoor(m, wface{'y', 2.3}, u, 0.14, 0.55)
		}
		m.SetMat(MatTile)
		for _, u := range []float64{0.75, 2.25} {
			m.LatheAxis(v3(u, 1.8, 0.55), v3(0, 1, 0), 0.01, [][2]float64{{0, 0.04}, {1, 0.04}}, 8, green, true)
		}
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.04, pitch: 0.6, roof: hexc(0x9a4a2a), eave: lime, gable: lime, ridgeH: 0.02}, 0.5, 1.0, 2.5, 1.8, 0.7)
		m.Begin(3)
		domeP(m, 1.5, 1.4, 0.9, 0.22, 0.3, 0, hexc(0x9a4a2a), lime, false)
	case BCastle:
		// 차레베츠: 언덕 등고선을 따라 굽이치는 긴 성벽 + 탑 여럿 + 꼭대기 궁과 교회
		rockOutcrop(m, 2.0, 2.0, 1.9, 0.4, hexc(0x8a8a6a))
		p0 := len(m.Parts)
		m.Begin(1)
		var pts []V3
		for i := 0; i < 14; i++ {
			a := float64(i) / 14 * 2 * math.Pi
			r := 1.5 + 0.18*math.Sin(a*3)
			pts = append(pts, v3(2+math.Cos(a)*r, 2+math.Sin(a)*r*0.9, 0))
		}
		for i := 0; i < len(pts); i++ {
			eaCityWall(m, 1, pts[(i+1)%len(pts)], pts[i], 0.55, 0.15, stone, stone)
			if i%3 == 0 {
				p := pts[i]
				m.SetMat(MatStone)
				m.Box(p.X-0.16, p.Y-0.16, 0, p.X+0.16, p.Y+0.16, 0.8, stone, stone)
				capBattle(m, p.X, p.Y, 0.16, 0.8, stone, false)
			}
		}
		meBox(m, 1.3, 1.4, 2.4, 2.2, 0.65, MatCut, lime, parSquare, 0)
		m.Begin(2)
		domeP(m, 2.6, 2.3, 0.4, 0.18, 0.28, 0, hexc(0x9a4a2a), lime, false)
		liftParts(m, p0, 0, 0, 0.4)
		flagAt(m, 1.8, 1.8, 1.9, pc)
	case BTower:
		// 흐렐요 탑식 5층 사각 석탑
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(0.22, 0.22, 0, 0.78, 0.78, 1.45, stone, stone)
		for z := 0.28; z < 1.4; z += 0.28 {
			slits(m, wface{'y', 0.78}, 0.35, 0.65, z, 0.1, 2)
			m.SetMat(MatFlat)
			wface{'x', 0.78}.quad(m, stone.Scale(0.85), 0.22, z-0.03, 0.78, z-0.01, 0.004)
		}
		capBattle(m, 0.5, 0.5, 0.28, 1.45, stone, false)
		flagAt(m, 0.5, 0.5, 1.9, pc)
	default:
		return false
	}
	return true
}

func ebLithuania(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	log, earth, brick, grass := hexc(0x8a6a44), hexc(0x7a6a48), hexc(0xa8553a), hexc(0x7a8a4a)
	switch k {
	case BTownCenter, BCastle:
		// 평평한 꼭대기 언덕 요새(필리아칼니스) 위 목조 성
		m.Begin(0)
		m.SetMat(MatGround)
		h := ternF(k == BCastle, 0.65, 0.45)
		m.Lathe(2.0, 2.0, 0, h, [][2]float64{{0, 1.95}, {0.5, 1.7}, {1, 1.35}}, 16, grass, true)
		p0 := len(m.Parts)
		m.Begin(1)
		pts := ringPts(2, 2, 1.3, 1.3, 14)
		for i := 0; i < len(pts); i++ {
			if i == 3 {
				continue
			}
			eaCityWall(m, 4, pts[(i+1)%len(pts)], pts[i], 0.45, 0.16, log, log)
		}
		woodTower(m, 2.0, 0.75, 0.18, 0.75, log, log.Scale(0.8))
		m.Begin(1)
		m.SetMat(MatLog)
		m.Box(1.4, 1.5, 0, 2.6, 2.4, 0.55, log, log)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.08, pitch: 1.2, roof: log.Scale(0.7), eave: log, gable: log, ridgeH: 0.03, mat: MatPlank}, 1.4, 1.5, 2.6, 2.4, 0.55)
		// 박공 끝 엇갈린 말머리
		m.SetMat(MatPlank)
		for _, x := range []float64{1.38, 2.62} {
			p := v3(x, 1.95, 0.55+0.45*1.2)
			m.Rod(p, p.Add(v3(0, -0.1, 0.12)), 0.012, 0.012, 4, log)
			m.Rod(p, p.Add(v3(0, 0.1, 0.12)), 0.012, 0.012, 4, log)
		}
		if k == BCastle {
			// A paired gatehouse overlooks the palisade and its inner plank walk.
			m.Begin(2)
			for _, x := range []float64{1.54, 2.46} {
				woodTower(m, x, 3.16, .23, 1.48, log, log.Scale(.69))
			}
			m.SetMat(MatPlank)
			m.Box(1.57, 3.05, .8, 2.43, 3.28, .94, log, log)
			m.GableX(1.58, 3.01, 2.42, 3.32, 1.04, .21, .04, log.Scale(.75), log)
			for i := 0; i < 14; i++ {
				if i == 3 {
					continue
				}
				a := (float64(i) + .5) * math.Pi / 7
				oboxB60(m, 2+1.1*math.Cos(a), 2+1.1*math.Sin(a), .26, .32, .27, .1, a+math.Pi/2, log, log.Scale(1.23))
			}
		}
		liftParts(m, p0, 0, 0, h)
		flagAt(m, 2.0, 2.0, h+1.2, pc)
	case BMonastery:
		// 붉은 벽돌 고딕 교회(박공 정면 블라인드 창)
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb0a090))
		euNave(m, 0.3, 0.8, 2.3, 1.9, 0.8, brick, MatBrick, hexc(0x8a3a28), MatTile, 1.3, false)
		stepGable(m, brick, true, 0.3, 0.8, 2.3, 1.9, 0.8, 0.7)
	default:
		return false
	}
	_ = earth
	return true
}

func ebPoles(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	limeRock, brick, white, shingle := hexc(0xece6d8), hexc(0xb0603e), hexc(0xf0ece4), hexc(0x6a5a48)
	switch k {
	case BMarket:
		// 수키엔니체: 길쭉한 단층 벽돌 직물 회관(가운데 통로 양쪽에 가게)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc0b098))
		m.Begin(1)
		m.SetMat(MatBrick)
		m.Box(0.3, 1.3, 0, 3.7, 2.4, 0.7, brick, brick)
		for x := 0.55; x < 3.6; x += 0.35 {
			pointedArch(m, wface{'y', 2.4}, x, 0, 0.18, 0.45, darkDoor)
		}
		archDoor(m, wface{'x', 3.7}, 1.85, 0.32, 0.55)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.04, pitch: 0.9, roof: st.Roof, eave: brick, gable: brick, ridgeH: 0.025}, 0.3, 1.3, 3.7, 2.4, 0.7)
		stallsRow(m, []float64{0.6, 1.7, 2.8}, 2.8, hexc(0xb82a2a).Mix(hexc(0xf0ece0), 0.4), st.Wood, MatCloth)
	case BMonastery:
		// 붉은 벽돌 고딕 + 높은 서쪽 탑 하나
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8a898))
		euNave(m, 0.3, 0.8, 2.0, 1.9, 0.9, brick, MatBrick, st.Roof, MatTile, 1.4, false)
		top := euTower(m, 2.4, 1.35, 0.25, 1.75, brick, MatBrick)
		m.SetMat(MatTile)
		m.Prism(2.4, 1.35, top, 0.2, 0.2, 8, brick)
		m.Cone(2.4, 1.35, top+0.2, 0.7, 0.22, 8, hexc(0x3a7a6a))
	case BCastle:
		// 흰 석회암 바위 위, 바위 모양을 따라 붙은 성벽 + 원통탑
		m.Begin(0)
		m.SetMat(MatRock)
		for i, p := range [][4]float64{{1.4, 1.6, 1.1, 0.8}, {2.6, 1.4, 0.9, 1.0}, {2.0, 2.6, 1.0, 0.7}} {
			crag(m, p[0], p[1], p[2], p[3], limeRock.Scale(0.9), i+7)
		}
		m.Begin(1)
		pts := []V3{v3(0.6, 0.9, 0.6), v3(0.8, 2.6, 0.55), v3(1.8, 3.3, 0.5), v3(3.2, 2.7, 0.7), v3(3.4, 1.0, 0.8), v3(2.2, 0.5, 0.75)}
		for i := 0; i < len(pts); i++ {
			a, b := pts[i], pts[(i+1)%len(pts)]
			p0 := len(m.Parts)
			eaCityWall(m, 1, v3(b.X, b.Y, 0), v3(a.X, a.Y, 0), 0.5, 0.14, white, white)
			liftParts(m, p0, 0, 0, math.Min(a.Z, b.Z))
		}
		m.Begin(2)
		m.SetMat(MatStone)
		m.Cylinder(2.6, 1.4, 0.9, 1.1, 0.26, 14, white)
		m.Cylinder(2.6, 1.4, 2.0, 0.08, 0.29, 14, white)
		m.SetMat(MatPlaster)
		m.Box(1.2, 1.4, 0.75, 2.2, 2.2, 1.3, white, white)
		m.Begin(3)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.05, pitch: 1.0, roof: st.Roof, eave: white, gable: white, ridgeH: 0.02}, 1.2, 1.4, 2.2, 2.2, 1.3)
		flagAt(m, 2.6, 1.4, 2.7, pc)
	case BTower:
		m.Begin(0)
		m.SetMat(MatRock)
		crag(m, 0.5, 0.5, 0.42, 0.35, limeRock.Scale(0.9), 3)
		m.Begin(1)
		m.SetMat(MatStone)
		m.Cylinder(0.5, 0.5, 0.3, 1.0, 0.27, 14, white)
		m.Cylinder(0.5, 0.5, 1.3, 0.08, 0.3, 14, white)
		flagAt(m, 0.5, 0.5, 1.8, pc)
	default:
		return false
	}
	_ = shingle
	return true
}

func ebArmenia(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	tuff, basalt, red, black := hexc(0xc08878), hexc(0x4a4644), hexc(0x9a3a2a), hexc(0x2a2624)
	switch k {
	case BTownCenter:
		// 가비트처럼 낮은 정사각 홀 + 지붕 가운데 팔각 빛 구멍 탑
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb8a090))
		meBox(m, 0.6, 0.6, 3.4, 3.0, 0.75, MatCut, tuff, parLip, 0)
		archDoor(m, wface{'y', 3.0}, 2.0, 0.32, 0.56)
		m.Begin(2)
		m.SetMat(MatCut)
		m.Prism(2.0, 1.8, 0.8, 0.3, 0.3, 8, tuff)
		m.Cone(2.0, 1.8, 1.1, 0.35, 0.32, 8, tuff.Scale(0.9))
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BMonastery:
		// 다각 드럼 위 원뿔 돌돔 + 서쪽 가비트 + 앞뜰 하치카르
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8a090))
		armenianChurch(m, 1.4, 1.2, 0.95, tuff, 1.0)
		m.Begin(1)
		meBox(m, 0.4, 1.75, 2.4, 2.55, 0.5, MatCut, tuff.Scale(0.95), parLip, 1)
		m.SetMat(MatCut)
		m.Box(2.55, 2.4, 0, 2.7, 2.48, 0.42, tuff, tuff)
		m.SetMat(MatFlat)
		wface{'y', 2.48}.quad(m, tuff.Scale(0.75), 2.6, 0.12, 2.65, 0.36, 0.003)
		wface{'y', 2.48}.quad(m, tuff.Scale(0.75), 2.56, 0.26, 2.69, 0.3, 0.003)
	case BCastle:
		// 이중 성벽, 높은 안 성벽에 촘촘한 반원 탑, 색돌 바둑판 무늬와 검은 십자(아니)
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb0a090))
		wallLoop(m, 0.25, 0.25, 3.75, 3.75, 0.45, 0.12, MatCut, tuff, parSquare, 0.05, 0, 0, 0, 0, RGB{}, 0.6)
		wallLoop(m, 0.6, 0.6, 3.4, 3.4, 0.9, 0.22, MatCut, tuff, parSquare, 0.08, 0.36, 1.05, 0.55, 1, RGB{}, 0.6)
		m.Begin(2)
		m.SetMat(MatFlat)
		for _, f := range []wface{{'y', 3.52}, {'x', 3.52}} {
			for i := 0; i < 6; i++ {
				u := 0.9 + float64(i)*0.42
				for j := 0; j < 2; j++ {
					c := ternRGB((i+j)%2 == 0, red, black)
					f.quad(m, c, u-0.05, 0.35+float64(j)*0.12, u+0.05, 0.45+float64(j)*0.12, 0.006)
				}
			}
			u := 2.0
			f.quad(m, black, u-0.015, 0.4, u+0.015, 0.75, 0.008)
			f.quad(m, black, u-0.1, 0.6, u+0.1, 0.64, 0.008)
		}
		armenianChurch(m, 2.0, 2.0, 0.75, tuff, 0.85)
		flagAt(m, 3.4, 0.6, 1.6, pc)
	case BTower:
		// 반원 평면 석탑, 벽이 안쪽으로 기운다(암베르드)
		m.Begin(1)
		m.SetMat(MatStone)
		m.Frustum(0.5, 0.5, 0, 1.15, 0.36, 0.28, 14, basalt)
		m.Cylinder(0.5, 0.5, 1.15, 0.08, 0.3, 14, basalt)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	default:
		return false
	}
	return true
}

// armenianChurch: 십자형 몸 + 다각 드럼 + 원뿔 돌돔. dr는 드럼 높이 비율
func armenianChurch(m *Mesh, cx, cy, s float64, c RGB, dr float64) {
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(cx-0.5*s, cy-0.25*s, 0, cx+0.5*s, cy+0.25*s, 0.62*s, c, c)
	m.Box(cx-0.25*s, cy-0.5*s, 0, cx+0.25*s, cy+0.5*s, 0.62*s, c, c)
	archDoor(m, wface{'y', cy + 0.5*s}, cx, 0.12*s, 0.4*s)
	m.Begin(2)
	for _, a := range []struct{ x0, y0, x1, y1 float64 }{{cx - 0.5*s, cy - 0.25*s, cx + 0.5*s, cy + 0.25*s}, {cx - 0.25*s, cy - 0.5*s, cx + 0.25*s, cy + 0.5*s}} {
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.02, pitch: 0.55, roof: c.Scale(0.85), eave: c, gable: c, ridgeH: 0.015, mat: MatCut}, a.x0, a.y0, a.x1, a.y1, 0.62*s)
	}
	m.Begin(3)
	m.SetMat(MatCut)
	z := 0.62*s + 0.18*s
	m.Prism(cx, cy, z-0.08*s, 0.4*s*dr, 0.2*s, 12, c)
	slits(m, wface{'y', cy + 0.2*s}, cx-0.08*s, cx+0.08*s, z+0.1*s*dr, 0.12*s, 2)
	m.Cone(cx, cy, z-0.08*s+0.4*s*dr, 0.32*s, 0.23*s, 12, c.Scale(0.88))
}

func ebGeorgia(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	sand, slate, wood, stone := hexc(0xd8c8a0), hexc(0x6a6a5a), hexc(0x7a5a3a), hexc(0x9a9488)
	switch k {
	case BTownCenter:
		// 다르바지: 가운데 기둥이 받치는 계단식 통나무 피라미드 지붕 + 꼭대기 구멍
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb0a088))
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(0.7, 0.7, 0, 3.3, 3.1, 0.45, stone, stone)
		door(m, wface{'y', 3.1}, 2.0, 0.28, 0, 0.38)
		m.Begin(2)
		m.SetMat(MatLog)
		for i := 0; i < 6; i++ {
			f := 0.16 * float64(i)
			m.Box(0.75+f, 0.75+f, 0.45+float64(i)*0.1, 3.25-f, 3.05-f, 0.55+float64(i)*0.1, wood.Scale(1-0.03*float64(i%2)), wood)
		}
		m.SetMat(MatFlat)
		m.Box(1.85, 1.75, 1.05, 2.15, 2.05, 1.06, darkDoor, darkDoor)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BMonastery:
		// 십자형 몸 + 높은 원통 드럼 + 원뿔 돔 + 정면 큰 부조 십자
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb0a088))
		armenianChurch(m, 1.4, 1.3, 1.0, sand, 1.6)
		m.Begin(3)
		m.SetMat(MatFlat)
		f := wface{'y', 1.8}
		f.quad(m, sand.Scale(0.75), 1.37, 0.12, 1.43, 0.55, 0.01)
		f.quad(m, sand.Scale(0.75), 1.25, 0.38, 1.55, 0.44, 0.01)
	case BCastle:
		// 산비탈 성벽 + 스반 탑 + 안 교회
		rockOutcrop(m, 2.0, 2.0, 1.9, 0.3, hexc(0x8a8a70))
		p0 := len(m.Parts)
		wallLoop(m, 0.4, 0.4, 3.6, 3.6, 0.6, 0.16, MatStone, stone, parSquare, 0.06, 0, 0, 0, 0, RGB{}, 0.6)
		for _, p := range [][2]float64{{0.6, 0.6}, {3.4, 0.6}, {0.6, 3.4}} {
			svanTower(m, p[0], p[1], 0.22, 1.6, stone, slate)
		}
		armenianChurch(m, 2.2, 2.2, 0.8, sand, 1.4)
		liftParts(m, p0, 0, 0, 0.3)
		flagAt(m, 3.4, 3.4, 1.6, pc)
	case BTower:
		svanTower(m, 0.5, 0.5, 0.25, 1.6, stone, slate)
		flagAt(m, 0.5, 0.5, 2.1, pc)
	default:
		return false
	}
	return true
}

// svanTower: 위로 좁아지는 사각 탑 + 꼭대기 총안층 + 슬레이트 지붕
func svanTower(m *Mesh, cx, cy, r, h float64, c, slate RGB) {
	m.Begin(2)
	old := m.SetMat(MatStone)
	defer m.SetMat(old)
	batterBox(m, cx-r, cy-r, cx+r, cy+r, 0, h, r*0.18, c)
	rr := r * 0.88
	m.Box(cx-rr-0.02, cy-rr-0.02, h-0.18, cx+rr+0.02, cy+rr+0.02, h, c, c)
	slits(m, wface{'y', cy + rr + 0.02}, cx-rr*0.6, cx+rr*0.6, h-0.15, 0.1, 3)
	slits(m, wface{'x', cx + rr + 0.02}, cy-rr*0.6, cy+rr*0.6, h-0.15, 0.1, 3)
	m.SetMat(MatSlate)
	m.Pyramid(cx-rr-0.05, cy-rr-0.05, cx+rr+0.05, cy+rr+0.05, h, r*0.9, slate)
}

func init() {
	for k, f := range map[string]ancFn{
		"england": ebBritons, "gaels": ebCelts, "francia": ebFranks, "burgundy": ebBurgundy, "heptarchy": ebSaxons,
		"gothia": ebGoths, "reich": ebTeutons, "bohemia": ebBohemia, "norse": ebVikings, "denmark": ebDanes, "rusnorse": ebVarang,
		"eastrome": ebByz, "castile": ebSpanish, "portugal": ebPortugal, "comuni": ebItaly, "sicily": ebSicily,
		"hungary": ebMagyar, "slavia": ebSlavs, "bulgaria": ebBulgar, "lithuania": ebLithuania, "poland": ebPoles,
		"armenia": ebArmenia, "georgia": ebGeorgia,
	} {
		ancBuilders[k] = f
	}
}
