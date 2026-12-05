package main

import "math"

// 아메리카·스텝 견본 건물(견본 조사 americas.md, mideast_steppe_asia.md).
// 아메리카: 유럽식 성·교회 첨탑·굴뚝·유리창을 빼고 테크판·레인지 궁전·칼랑카·콜카·세르카도·오카로.
// 스텝: 돌 성채를 흙 성벽(몽골·타타르)·목책(훈)·수레 원진(쿠만)으로, 막사·시장·대장간은 게르·수레로.

func sbAmAztec(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	white, red, blue := hexc(0xeee6d0), hexc(0xb8442a), hexc(0x2a6aa8)
	switch k {
	case BTownCenter:
		// 테크판: 낮은 기단 위 단층 네모 건물들이 안뜰을 두르고 평지붕, 붉은 띠
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xd0c8b0))
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.3, 0.3, 0, 3.7, 3.7, 0.14, white.Scale(0.95), white)
		for _, b := range [][4]float64{{0.4, 0.4, 3.6, 1.2}, {0.4, 1.2, 1.2, 3.6}, {2.8, 1.2, 3.6, 3.6}} {
			flatBox(m, b[0], b[1], b[2], b[3], 0.14, 0.52, MatPlaster, white, parLip, 0.05, RGB{})
			m.SetMat(MatFlat)
			wface{'y', b[3]}.quad(m, red, b[0], 0.56, b[2], 0.62, 0.004)
			wface{'x', b[2]}.quad(m, red, b[1], 0.56, b[3], 0.62, 0.004)
		}
		for _, x := range []float64{1.0, 2.0, 3.0} {
			door(m, wface{'y', 1.2}, x, 0.2, 0.14, 0.34)
		}
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BHouse:
		// 창 없는 흰 아도베 단칸집 + 갈대 지붕
		m.Begin(1)
		m.SetMat(MatMud)
		m.Box(0.5, 0.5, 0, 1.5, 1.4, 0.4, white, white)
		door(m, wface{'y', 1.4}, 1.0, 0.18, 0, 0.3)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.1, pitch: 0.7, sag: 0.2, roof: hexc(0xb89a5a), eave: hexc(0x8a6a3a), ridgeH: 0.03, mat: MatThatch}, 0.5, 0.5, 1.5, 1.4, 0.4)
	case BBarracks:
		// 독수리 전사의 집: 기단 위 홀 + 벽 아래 전사 행렬 띠 + 독수리 전사상
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xd0c8b0))
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.3, 0.3, 0, 2.7, 1.6, 0.2, white, white)
		flatBox(m, 0.4, 0.4, 2.6, 1.4, 0.2, 0.55, MatPlaster, white, parLip, 0.05, RGB{})
		m.SetMat(MatFlat)
		for x := 0.5; x < 2.5; x += 0.12 {
			wface{'y', 1.4}.quad(m, ternRGB(int(x*8)%2 == 0, red, blue), x, 0.24, x+0.07, 0.32, 0.004)
		}
		door(m, wface{'y', 1.4}, 1.5, 0.3, 0.2, 0.4)
		for _, x := range []float64{1.1, 1.9} {
			m.SetMat(MatMud)
			m.Box(x-0.05, 1.65, 0.2, x+0.05, 1.75, 0.5, hexc(0xb07a4a), hexc(0xb07a4a))
			m.Sphere(x, 1.7, 0.55, 0.05, 6, hexc(0xb07a4a))
		}
	case BMarket:
		// 틀라텔롤코: 깊은 회랑이 광장을 두르고, 흰 면 차양 노점
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xd0c8b0))
		for _, b := range [][5]float64{{0.3, 0.3, 3.7, 0.8, 0}, {0.3, 0.8, 0.8, 3.7, 1}} {
			m.Begin(1)
			flatBox(m, b[0], b[1], b[2], b[3], 0, 0.42, MatPlaster, white, parLip, 0.04, RGB{})
			if b[4] == 0 {
				colRow(m, v3(0.4, 0.88, 0), v3(3.6, 0.88, 0), 9, 0.42, 0.03, colPost, white.Scale(0.9), RGB{})
			} else {
				colRow(m, v3(0.88, 0.9, 0), v3(0.88, 3.6, 0), 8, 0.42, 0.03, colPost, white.Scale(0.9), RGB{})
			}
		}
		cot := &eaRoofP{form: eaGable, o: 0.05, pitch: 0.35, roof: hexc(0xf0ece0), eave: hexc(0xc8c0b0), gable: hexc(0xf0ece0), mat: MatCloth}
		for _, p := range [][2]float64{{1.3, 1.4}, {2.5, 1.4}, {1.3, 2.6}, {2.5, 2.6}} {
			stall(m, p[0], p[1], 0.7, 0.55, cot, hexc(0x6a5030))
		}
	case BCastle:
		// 코아테판틀리: 낮고 두꺼운 흰 사각 성벽 + 소라 단면 메를론 + 뱀머리, 안쪽 작은 신전
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xd0c8b0))
		m.Begin(1)
		pts := []V3{v3(0.3, 0.3, 0), v3(0.3, 3.7, 0), v3(3.7, 3.7, 0), v3(3.7, 0.3, 0)}
		for i := 0; i < 4; i++ {
			a, b := pts[i], pts[(i+1)%4]
			if i == 1 {
				mid := lerp3(a, b, 0.5)
				shellWall(m, a, mid.Sub(v3(0.3, 0, 0)), 0.62, 0.32, white, red)
				shellWall(m, mid.Add(v3(0.3, 0, 0)), b, 0.62, 0.32, white, red)
				continue
			}
			shellWall(m, a, b, 0.62, 0.32, white, red)
		}
		m.Begin(1)
		for i := 0; i < 3; i++ {
			f := float64(i) * 0.18
			m.SetMat(MatCut)
			m.Box(1.3+f, 1.2+f, float64(i)*0.22, 2.7-f, 2.6-f, float64(i+1)*0.22, white.Scale(0.95), white)
		}
		flatBox(m, 1.75, 1.65, 2.25, 2.15, 0.66, 0.38, MatPlaster, red, parLip, 0.04, RGB{})
		flagAt(m, 3.6, 3.6, 1.5, pc)
	case BTower:
		// 작은 계단 단 위 평지붕 사당(둑길 쇼록의 '탑')
		m.Begin(1)
		for i := 0; i < 3; i++ {
			f := float64(i) * 0.08
			m.SetMat(MatCut)
			m.Box(0.15+f, 0.15+f, float64(i)*0.25, 0.85-f, 0.85-f, float64(i+1)*0.25, white.Scale(0.95), white)
		}
		flatBox(m, 0.35, 0.35, 0.65, 0.65, 0.75, 0.4, MatPlaster, white, parLip, 0.04, RGB{})
		m.SetMat(MatFlat)
		wface{'y', 0.65}.quad(m, red, 0.35, 1.05, 0.65, 1.13, 0.004)
		door(m, wface{'y', 0.65}, 0.5, 0.12, 0.75, 0.22)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BBlacksmith:
		// 구리 공방: 노천 화덕 + 취관 부는 자리(굴뚝·풀무 없음)
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc8b898))
		m.Begin(1)
		flatBox(m, 0.3, 0.3, 1.9, 1.0, 0, 0.45, MatPlaster, white, parLip, 0.04, RGB{})
		forge(m, 1.2, 1.8)
		m.SetMat(MatPlank)
		for _, p := range [][2]float64{{1.6, 2.3}, {2.2, 2.3}, {1.6, 1.6}, {2.2, 1.6}} {
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 0.4), 0.015, 0.015, 4, hexc(0x6a5030))
		}
		m.SetMat(MatThatch)
		m.Box(1.55, 1.55, 0.4, 2.25, 2.35, 0.44, hexc(0xb89a5a), hexc(0xb89a5a))
	default:
		return false
	}
	return true
}

// shellWall: 흰 성벽 + 위에 소라 단면(둥근 판) 메를론 줄 + 붉은 띠
func shellWall(m *Mesh, a, b V3, h, t float64, white, red RGB) {
	eaCityWall(m, 3, a, b, h, t, white, white)
	d := b.Sub(a)
	l := d.Len()
	nrm := v3(-d.Y, d.X, 0).Norm()
	m.SetMat(MatFlat)
	for u := 0.12; u < l-0.05; u += 0.24 {
		p := lerp3(a, b, u/l).Add(nrm.Mul(t/2 + 0.004))
		m.Face(red, p.Add(d.Norm().Mul(-0.1)).Add(v3(0, 0, h*0.6)), p.Add(d.Norm().Mul(0.1)).Add(v3(0, 0, h*0.6)), p.Add(d.Norm().Mul(0.1)).Add(v3(0, 0, h*0.7)), p.Add(d.Norm().Mul(-0.1)).Add(v3(0, 0, h*0.7)))
	}
	m.SetMat(MatCut)
	for u := 0.12; u < l-0.05; u += 0.2 {
		p := lerp3(a, b, u/l).Add(nrm.Mul(t * 0.3))
		m.LatheAxis(v3(p.X, p.Y, h+0.06), d.Norm(), 0.04, [][2]float64{{0, 0.06}, {1, 0.06}}, 10, white.Scale(1.04), true)
		m.SetMat(MatFlat)
		m.LatheAxis(v3(p.X, p.Y, h+0.06).Add(d.Norm().Mul(0.041)), d.Norm(), 0.002, [][2]float64{{0, 0.03}, {1, 0.03}}, 8, red, true)
		m.SetMat(MatCut)
	}
}

func sbAmMaya(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	red, stuc, thatch := hexc(0xb8503a), hexc(0xd8c8a8), hexc(0xa88a4a)
	switch k {
	case BTownCenter:
		// 긴 단층 레인지 궁전: 문 여러 개 + 경사진 윗벽(코벨 볼트) + 모자이크 프리즈
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8c0a8))
		mayaRange(m, 0.3, 0.6, 3.7, 1.5, 0.2, red, stuc)
		mayaRange(m, 2.6, 1.7, 3.6, 3.5, 0.12, red, stuc)
		flagAt(m, 0.4, 3.6, 1.4, pc)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc0b498))
		mayaRange(m, 0.3, 0.3, 2.7, 1.0, 0.12, red, stuc)
		m.Begin(1)
		eaFenceRect(m, 3, 0.2, 1.2, 2.8, 2.8, 0.42, 0.05, 0.6, hexc(0x6a5030), RGB{}, true)
	case BMarket:
		// 낮은 기단 위 노점 + 초가 차양(치크 나브 벽화의 장터)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8c0a8))
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.4, 0.4, 0, 3.6, 3.6, 0.1, stuc, stuc)
		th := &eaRoofP{form: eaHip, o: 0.08, pitch: 0.7, sag: 0.2, roof: thatch, eave: hexc(0x7a5a3a), ridgeH: 0.03, mat: MatThatch}
		for _, p := range [][2]float64{{0.7, 0.7}, {2.3, 0.7}, {0.7, 2.3}, {2.3, 2.3}} {
			p0 := len(m.Parts)
			stall(m, p[0], p[1], 0.8, 0.7, th, hexc(0x6a5030))
			liftParts(m, p0, 0, 0, 0.1)
		}
	case BCastle:
		// 동심 잡석 벽 위 나무 목책 + 마른 해자 + 볼트 대문
		m.Begin(0)
		m.SetMat(MatGround)
		m.Box(0.05, 0.05, 0, 3.95, 3.95, 0.01, hexc(0x8a7a5a), hexc(0x8a7a5a))
		m.Begin(1)
		pts := []V3{v3(0.3, 0.3, 0), v3(0.3, 3.7, 0), v3(3.7, 3.7, 0), v3(3.7, 0.3, 0)}
		for i := 0; i < 4; i++ {
			a, b := pts[i], pts[(i+1)%4]
			if i == 1 {
				mid := lerp3(a, b, 0.5)
				for _, s := range [][2]V3{{a, mid.Sub(v3(0.35, 0, 0))}, {mid.Add(v3(0.35, 0, 0)), b}} {
					eaCityWall(m, 4, s[0], s[1], 0.32, 0.3, hexc(0xb0a890), hexc(0xb0a890))
					p0 := len(m.Parts)
					eaFence(m, 3, s[0], s[1], 0.45, 0.05, hexc(0x6a5030), RGB{})
					liftParts(m, p0, 0, 0, 0.32)
				}
				continue
			}
			eaCityWall(m, 4, a, b, 0.32, 0.3, hexc(0xb0a890), hexc(0xb0a890))
			p0 := len(m.Parts)
			eaFence(m, 3, a, b, 0.45, 0.05, hexc(0x6a5030), RGB{})
			liftParts(m, p0, 0, 0, 0.32)
		}
		// 볼트 대문(경사진 코벨 아치)
		m.Begin(2)
		m.SetMat(MatCut)
		m.Box(1.6, 3.55, 0, 2.4, 3.85, 0.62, stuc, stuc)
		m.SetMat(MatFlat)
		f := wface{'y', 3.85}
		m.Face(darkDoor, f.p(1.82, 0, 0.004), f.p(2.18, 0, 0.004), f.p(2.18, 0.3, 0.004), f.p(2.0, 0.5, 0.004), f.p(1.82, 0.3, 0.004))
		mayaRange(m, 1.0, 1.0, 3.0, 1.8, 0.15, red, stuc)
		flagAt(m, 3.6, 0.4, 1.5, pc)
	case BTower:
		// 툴룸 모서리 '망루': 평지붕 석조 소사당
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(0.15, 0.15, 0, 0.85, 0.85, 0.45, hexc(0xb0a890), hexc(0xb0a890))
		flatBox(m, 0.3, 0.3, 0.7, 0.7, 0.45, 0.4, MatPlaster, red, parLip, 0.04, RGB{})
		door(m, wface{'y', 0.7}, 0.5, 0.14, 0.45, 0.26)
		flagAt(m, 0.5, 0.5, 1.5, pc)
	case BBlacksmith:
		// 석기(흑요석) 공방: 초가 헛간 + 검은 돌 무더기(굴뚝 없음)
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc0b498))
		m.Begin(1)
		m.SetMat(MatMud)
		m.Box(0.4, 0.4, 0, 1.8, 1.1, 0.4, stuc, stuc)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.12, pitch: 1.0, sag: 0.2, roof: thatch, eave: hexc(0x7a5a3a), ridgeH: 0.03, mat: MatThatch}, 0.4, 0.4, 1.8, 1.1, 0.4)
		m.Begin(1)
		m.SetMat(MatRock)
		for i := 0; i < 6; i++ {
			m.Sphere(1.4+float64(i%3)*0.12, 1.8+float64(i/3)*0.12, 0.03, 0.05, 5, hexc(0x2a2a30))
		}
	default:
		return false
	}
	return true
}

// mayaRange: 긴 단층 궁전(기단 + 문 줄 + 안으로 기운 윗벽 + 모자이크 띠)
func mayaRange(m *Mesh, x0, y0, x1, y1, zb float64, red, stuc RGB) {
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(x0-0.05, y0-0.05, 0, x1+0.05, y1+0.05, zb, stuc, stuc)
	m.SetMat(MatPlaster)
	m.Box(x0, y0, zb, x1, y1, zb+0.38, red, red)
	n := max(2, int((x1-x0)/0.45))
	for i := 0; i < n; i++ {
		u := x0 + (x1-x0)*(float64(i)+0.5)/float64(n)
		door(m, wface{'y', y1}, u, 0.18, zb, 0.3)
	}
	m.Begin(2)
	batterBox(m, x0-0.04, y0-0.04, x1+0.04, y1+0.04, zb+0.38, 0.32, 0.12, red.Scale(1.05))
	m.SetMat(MatFlat)
	f := wface{'y', y1 - 0.02}
	for u := x0 + 0.08; u < x1-0.06; u += 0.16 {
		m.Face(stuc, f.p(u, zb+0.45, 0.04), f.p(u+0.08, zb+0.45, 0.04), f.p(u+0.08, zb+0.58, 0.06), f.p(u, zb+0.58, 0.06))
	}
}

func sbAmInca(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	ash, ichu, gold := hexc(0xa89a84), hexc(0xb89a5a), hexc(0xd8b040)
	switch k {
	case BTownCenter:
		// 칼랑카: 긴 단층 홀 + 가파른 이추 초가 맞배 + 긴 벽에 사다리꼴 문 여러 개 + 앞 광장 우슈누
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb8b098))
		incaHall(m, 0.3, 0.4, 3.7, 1.4, 0.5, 6, ash, ichu)
		m.Begin(1)
		for i := 0; i < 3; i++ {
			f := float64(i) * 0.16
			m.SetMat(MatCut)
			m.Box(1.5+f, 2.3+f, float64(i)*0.15, 2.5-f, 3.3-f, float64(i+1)*0.15, ash.Scale(0.95), ash)
		}
		m.Face(ash.Scale(0.85), v3(1.85, 3.55, 0), v3(2.15, 3.55, 0), v3(2.15, 2.98, 0.45), v3(1.85, 2.98, 0.45))
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BHouse:
		// 칸차: 담 안 마당 둘레 단칸 맞배집
		m.Begin(1)
		eaFenceRect(m, 4, 0.2, 0.2, 1.8, 1.8, 0.28, 0.08, 0.3, ash, ash, false)
		incaHall(m, 0.3, 0.3, 1.0, 0.85, 0.36, 1, ash, ichu)
		incaHall(m, 1.1, 0.3, 1.7, 0.85, 0.36, 1, ash, ichu)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8b098))
		m.Begin(1)
		eaFenceRect(m, 4, 0.15, 0.15, 2.85, 2.85, 0.32, 0.1, 0.6, ash, ash, true)
		incaHall(m, 0.35, 0.35, 2.65, 1.05, 0.42, 4, ash, ichu)
		incaHall(m, 0.35, 1.5, 1.4, 2.4, 0.38, 2, ash, ichu)
	case BMarket:
		// 시장 대신 국가 창고: 비탈에 줄지은 원형·사각 콜카
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xa8a088))
		for r := 0; r < 3; r++ {
			for c := 0; c < 4; c++ {
				x, y := 0.6+float64(c)*0.9, 0.6+float64(r)*1.2
				if (r+c)%2 == 0 {
					bohio(m, x, y, 0.24, 0.32, 0.3, ash, ichu)
				} else {
					incaHall(m, x-0.25, y-0.22, x+0.25, y+0.22, 0.3, 1, ash, ichu)
				}
			}
		}
	case BMonastery:
		// 코리칸차: 곡면 마름돌 벽 + 벽 중간 금띠 + 안쪽 단층 초가
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8b098))
		m.Begin(1)
		m.SetMat(MatCut)
		n := 10
		for i := 0; i < n; i++ {
			a0 := math.Pi*0.5 + math.Pi*float64(i)/float64(n)
			a1 := math.Pi*0.5 + math.Pi*float64(i+1)/float64(n)
			p0 := v3(1.5+math.Cos(a0)*1.15, 1.5+math.Sin(a0)*1.15, 0)
			p1 := v3(1.5+math.Cos(a1)*1.15, 1.5+math.Sin(a1)*1.15, 0)
			eaCityWall(m, 3, p1, p0, 0.62, 0.16, ash, ash)
			mid := lerp3(p0, p1, 0.5)
			d := v3(mid.X-1.5, mid.Y-1.5, 0).Norm()
			m.SetMat(MatMetal)
			q0, q1 := p0.Add(d.Mul(0.085)), p1.Add(d.Mul(0.085))
			m.Face(gold, q0.Add(v3(0, 0, 0.3)), q1.Add(v3(0, 0, 0.3)), q1.Add(v3(0, 0, 0.36)), q0.Add(v3(0, 0, 0.36)))
		}
		incaHall(m, 1.4, 0.6, 2.6, 1.3, 0.45, 2, ash, ichu)
		incaHall(m, 1.4, 1.6, 2.6, 2.4, 0.45, 2, ash, ichu)
	case BCastle:
		// 사크사이와만: 3단 지그재그 성벽 + 꼭대기 원형 탑(무유크 마르카)
		pave(m, 0.05, 0.05, 3.95, 3.95, hexc(0x9a9478))
		m.Begin(1)
		for i := 0; i < 3; i++ {
			y := 3.6 - float64(i)*0.45
			z := float64(i) * 0.35
			p0 := len(m.Parts)
			zigzagWall(m, v3(0.2+float64(i)*0.15, y, 0), v3(3.8-float64(i)*0.15, y, 0), 5-i, 0.22, 0.42, 0.24, ash.Scale(1-0.04*float64(i)))
			liftParts(m, p0, 0, 0, z)
			m.SetMat(MatGround)
			m.Box(0.2+float64(i)*0.15, 0.3, 0, 3.8-float64(i)*0.15, y, z, hexc(0x8a8a5a), hexc(0x8a8a5a))
		}
		m.Begin(2)
		m.SetMat(MatCut)
		for i, r := range []float64{0.6, 0.45, 0.3} {
			m.Cylinder(2.0, 1.3, 0.7, 0.4+0.35*float64(i), r, 16, ash)
		}
		m.Begin(3)
		m.SetMat(MatThatch)
		m.Cone(2.0, 1.3, 1.75, 0.35, 0.36, 16, ichu)
		flagAt(m, 0.5, 0.6, 1.5, pc)
	case BTower:
		// 낮은 원형 돌담 초소
		m.Begin(1)
		m.SetMat(MatCut)
		m.Cylinder(0.5, 0.5, 0, 0.55, 0.36, 14, ash)
		trapDoor(m, wface{'y', 0.85}, 0.5, 0, 0.16, 0.34, darkDoor)
		m.Begin(2)
		m.SetMat(MatThatch)
		m.Cone(0.5, 0.5, 0.55, 0.45, 0.42, 14, ichu)
		flagAt(m, 0.5, 0.5, 1.3, pc)
	case BBlacksmith:
		// 와이라치나: 비탈에 놓은 구멍 뚫린 작은 바람가마 여러 개
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa8a088))
		incaHall(m, 0.3, 0.3, 1.6, 0.95, 0.36, 2, ash, ichu)
		m.Begin(1)
		for i, p := range [][2]float64{{1.0, 1.7}, {1.6, 1.8}, {2.2, 1.6}, {1.8, 2.4}} {
			m.SetMat(MatMud)
			m.Lathe(p[0], p[1], 0, 0.32, [][2]float64{{0, 0.11}, {0.7, 0.1}, {1, 0.08}}, 10, hexc(0x8a6a4a), true)
			m.SetMat(MatFlat)
			for k := 0; k < 3; k++ {
				a := float64(k)*2.1 + float64(i)
				m.Face(hexc(0xff8a2a), v3(p[0]+math.Cos(a)*0.105, p[1]+math.Sin(a)*0.105, 0.1), v3(p[0]+math.Cos(a+0.25)*0.105, p[1]+math.Sin(a+0.25)*0.105, 0.1), v3(p[0]+math.Cos(a+0.25)*0.105, p[1]+math.Sin(a+0.25)*0.105, 0.15), v3(p[0]+math.Cos(a)*0.105, p[1]+math.Sin(a)*0.105, 0.15))
			}
		}
	default:
		return false
	}
	return true
}

// incaHall: 안으로 기운 마름돌 벽 + 사다리꼴 문 n개 + 가파른 이추 초가 맞배 + 박공 끝 돌못 줄
func incaHall(m *Mesh, x0, y0, x1, y1, h float64, doors int, ash, ichu RGB) {
	m.Begin(1)
	batterBox(m, x0, y0, x1, y1, 0, h, 0.04, ash)
	alongX := x1-x0 >= y1-y0
	for i := 0; i < doors; i++ {
		if alongX {
			u := x0 + (x1-x0)*(float64(i)+0.5)/float64(doors)
			trapDoor(m, wface{'y', y1 - 0.02}, u, 0, 0.18, h*0.75, darkDoor)
		} else {
			u := y0 + (y1-y0)*(float64(i)+0.5)/float64(doors)
			trapDoor(m, wface{'x', x1 - 0.02}, u, 0, 0.18, h*0.75, darkDoor)
		}
	}
	m.Begin(2)
	eaRoof(m, &eaRoofP{form: eaGable, o: 0.08, pitch: 1.35, sag: 0.05, roof: ichu, eave: ichu.Scale(0.8), gable: ash, ridgeH: 0.03, mat: MatThatch}, x0+0.04, y0+0.04, x1-0.04, y1-0.04, h)
	// 박공 끝 돌못(초가를 묶는 말뚝) 줄
	m.SetMat(MatCut)
	if alongX {
		for _, x := range []float64{x0 + 0.03, x1 - 0.03} {
			for k := 1; k < 4; k++ {
				z := h + (y1-y0)/2*1.35*float64(k)/4.5
				for _, s := range []float64{-1, 1} {
					y := (y0+y1)/2 + s*(y1-y0)/2*(1-float64(k)/4)
					m.Rod(v3(x, y, z), v3(x+ternF(x > (x0+x1)/2, 0.06, -0.06), y, z), 0.01, 0.01, 4, ash.Scale(0.9))
				}
			}
		}
	}
}

func sbAmMapuche(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	grass, wood, leaf, earth := hexc(0x9a8a5a), hexc(0x6a4a2a), hexc(0x4a6a3a), hexc(0x8a7a50)
	switch k {
	case BTownCenter:
		// 큰 타원 루카 + 앞마당 레웨 + 쿠엘 봉분
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0x8a8a5a))
		longHouse(m, st, 0.4, 0.5, 2.6, 1.8, 0.22, 0.85, false)
		rewe(m, 3.0, 2.6, 0.75, wood, leaf)
		m.Begin(1)
		m.SetMat(MatGround)
		m.Lathe(1.2, 3.0, 0, 0.35, [][2]float64{{0, 0.6}, {0.6, 0.45}, {1, 0.1}}, 14, hexc(0x7a8a4a), true)
		flagAt(m, 3.6, 0.5, 1.3, pc)
	case BBarracks:
		// 팔린 경기장: 길쭉한 풀밭 + 막대 + 루카
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0x8a8a5a))
		m.Begin(0)
		m.SetMat(MatGround)
		m.Box(0.4, 1.5, 0, 2.6, 2.6, 0.012, hexc(0x7a9a4a), hexc(0x7a9a4a))
		m.Begin(1)
		m.SetMat(MatPlank)
		for _, x := range []float64{0.45, 2.55} {
			m.Rod(v3(x, 2.05, 0), v3(x, 2.05, 0.4), 0.015, 0.015, 4, wood)
		}
		longHouse(m, st, 0.4, 0.3, 2.0, 1.2, 0.2, 0.7, false)
	case BMarket:
		// 열린 마당: 직조 베틀 + 짐 꾸러미
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0x8a8a5a))
		for _, p := range [][2]float64{{1.0, 1.0}, {2.6, 1.6}} {
			m.Begin(1)
			m.SetMat(MatPlank)
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 0.55), 0.015, 0.015, 4, wood)
			m.Rod(v3(p[0]+0.5, p[1], 0), v3(p[0]+0.5, p[1], 0.55), 0.015, 0.015, 4, wood)
			m.Rod(v3(p[0], p[1], 0.55), v3(p[0]+0.5, p[1], 0.55), 0.012, 0.012, 4, wood)
			m.SetMat(MatCloth)
			m.Face(hexc(0x2a4a8a), v3(p[0]+0.05, p[1], 0.52), v3(p[0]+0.45, p[1], 0.52), v3(p[0]+0.45, p[1], 0.15), v3(p[0]+0.05, p[1], 0.15))
		}
		goods(m, 1.6, 2.6)
		goods(m, 2.6, 2.8)
	case BMonastery:
		// 레웨(계단 깎은 기둥) + 켐아물 묘표들
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0x8a8a5a))
		rewe(m, 1.5, 1.4, 1.0, wood, leaf)
		m.Begin(1)
		for i := 0; i < 5; i++ {
			chemamull(m, 0.6+float64(i)*0.45, 2.4, 0.6+0.1*float64(i%2), wood.Scale(1.1))
		}
	case BCastle:
		// 푸카라: 언덕 위 흙둑 + 통나무 목책 + 도랑
		m.Begin(0)
		m.SetMat(MatGround)
		m.Lathe(2.0, 2.0, 0, 0.45, [][2]float64{{0, 1.95}, {0.6, 1.7}, {1, 1.45}}, 18, hexc(0x7a8a4a), true)
		water(m, ringPts(2, 2, 1.98, 1.98, 20)...)
		m.Begin(1)
		bank := ringPts(2, 2, 1.4, 1.4, 16)
		p0 := len(m.Parts)
		earthBank(m, bank, 0.25, 0.3, earth, true)
		for i := 0; i < len(bank); i++ {
			if i == 4 {
				continue
			}
			eaFence(m, 3, bank[i], bank[(i+1)%len(bank)], 0.5, 0.05, wood, RGB{})
		}
		liftParts(m, p0, 0, 0, 0.42)
		p1 := len(m.Parts)
		longHouse(m, st, 1.3, 1.5, 2.7, 2.5, 0.2, 0.7, false)
		liftParts(m, p1, 0, 0, 0.45)
		flagAt(m, 2.0, 0.8, 1.6, pc)
	case BTower:
		// 언덕 위 장대 망대
		m.Begin(0)
		m.SetMat(MatGround)
		m.Lathe(0.5, 0.5, 0, 0.2, [][2]float64{{0, 0.46}, {1, 0.3}}, 12, hexc(0x7a8a4a), true)
		p0 := len(m.Parts)
		woodTower(m, 0.5, 0.5, 0.16, 0.9, wood, grass)
		liftParts(m, p0, 0, 0, 0.2)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BBlacksmith:
		// 노천 화덕 + 켐아물 깎는 목공 마당
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0x8a8a5a))
		longHouse(m, st, 0.3, 0.3, 1.6, 1.1, 0.18, 0.6, false)
		forge(m, 1.2, 1.9)
		m.Begin(1)
		m.SetMat(MatBark)
		m.Rod(v3(2.0, 2.4, 0.05), v3(2.7, 2.2, 0.05), 0.05, 0.05, 6, wood)
	default:
		return false
	}
	return true
}

func sbAmMuisca(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	mud, reed, wood, gold := hexc(0xc8b088), hexc(0xb8a060), hexc(0x7a4a2a), hexc(0xd8b040)
	pal := hexc(0x8a4a32)
	switch k {
	case BTownCenter:
		// 추장의 세르카도: 가운데 큰 보히오 + 둘레 작은 보히오 + 두 겹 목책
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0x9a9070))
		muiscaPalisade(m, 2.0, 2.0, 1.85, pal, wood)
		muiscaPalisade(m, 2.0, 2.0, 1.45, pal, wood)
		bohio(m, 2.0, 2.0, 0.55, 0.55, 0.7, mud, reed)
		for _, p := range [][2]float64{{1.1, 1.3}, {2.9, 1.3}, {1.1, 2.8}} {
			bohio(m, p[0], p[1], 0.24, 0.32, 0.36, mud, reed)
		}
		flagAt(m, 3.0, 3.0, 1.4, pc)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0x9a9070))
		muiscaPalisade(m, 1.5, 1.5, 1.3, pal, wood)
		for _, p := range [][2]float64{{1.0, 1.0}, {2.0, 1.0}, {1.5, 2.0}} {
			bohio(m, p[0], p[1], 0.3, 0.35, 0.4, mud, reed)
		}
	case BMarket:
		// 정기 시장: 흰 소금 덩어리 더미 + 면 망토 묶음
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0x9a9070))
		m.Begin(1)
		m.SetMat(MatCut)
		for i := 0; i < 9; i++ {
			x, y := 0.8+float64(i%3)*0.18, 0.8+float64(i/3)*0.18
			m.Lathe(x, y, 0, 0.16, [][2]float64{{0, 0.07}, {0.7, 0.06}, {1, 0.02}}, 8, hexc(0xf0ece4), true)
		}
		m.SetMat(MatCloth)
		for i := 0; i < 4; i++ {
			m.Box(2.2+float64(i)*0.22, 1.0, 0, 2.38+float64(i)*0.22, 1.3, 0.12, hexc(0xe0d4b0), hexc(0xb83a2a))
		}
		bohio(m, 1.8, 2.8, 0.3, 0.32, 0.38, mud, reed)
		bohio(m, 2.9, 2.6, 0.3, 0.32, 0.38, mud, reed)
	case BMonastery:
		// 소가모소 태양신전: 창 없는 큰 원형 목조 + 원뿔 갈대 지붕 + 동심 3겹 나무 기둥 열
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0x9a9070))
		bohio(m, 1.5, 1.5, 0.62, 0.62, 0.95, mud.Scale(0.95), reed)
		m.Begin(1)
		m.SetMat(MatBark)
		for k2, r := range []float64{0.82, 1.0, 1.18} {
			n := 12 + 4*k2
			for i := 0; i < n; i++ {
				a := float64(i)/float64(n)*2*math.Pi + float64(k2)*0.2
				m.Rod(v3(1.5+math.Cos(a)*r, 1.5+math.Sin(a)*r, 0), v3(1.5+math.Cos(a)*r, 1.5+math.Sin(a)*r, 0.5-0.08*float64(k2)), 0.025, 0.022, 5, wood)
			}
		}
		m.SetMat(MatMetal)
		m.Sphere(1.5, 1.5, 1.62, 0.06, 6, gold)
	case BCastle:
		// 두 겹 굵은 말뚝 목책(12걸음 간격) + 문마다 망대 얹은 높은 장대
		pave(m, 0.05, 0.05, 3.95, 3.95, hexc(0x9a9070))
		m.Begin(1)
		eaFenceRect(m, 3, 0.2, 0.2, 3.8, 3.8, 0.7, 0.06, 0.6, pal, RGB{}, false)
		eaFenceRect(m, 3, 0.65, 0.65, 3.35, 3.35, 0.62, 0.06, 0.6, pal, RGB{}, false)
		for _, x := range []float64{1.65, 2.35} {
			for _, y := range []float64{3.8, 3.35} {
				garita(m, x, y, 1.5, wood)
			}
		}
		bohio(m, 2.0, 2.0, 0.5, 0.5, 0.62, mud, reed)
		flagAt(m, 2.0, 2.0, 1.8, pc)
	case BTower:
		// 망대 얹은 높은 장대
		m.Begin(1)
		garita(m, 0.5, 0.5, 1.6, wood)
		flagAt(m, 0.5, 0.5, 1.9, pc)
	case BBlacksmith:
		// 금세공 공방: 보히오 + 화덕 + 금 투호
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0x9a9070))
		bohio(m, 1.0, 1.0, 0.5, 0.45, 0.6, mud, reed)
		forge(m, 2.0, 1.9)
		m.Begin(1)
		m.SetMat(MatMetal)
		for i := 0; i < 3; i++ {
			m.Box(1.7+float64(i)*0.1, 2.4, 0, 1.75+float64(i)*0.1, 2.43, 0.1, gold, gold)
		}
	default:
		return false
	}
	return true
}

// muiscaPalisade: 둥근 굵은 말뚝 목책(칠한 말뚝)
func muiscaPalisade(m *Mesh, cx, cy, r float64, c, top RGB) {
	m.Begin(1)
	pts := ringPts(cx, cy, r, r, 20)
	for i := 0; i < len(pts); i++ {
		if i == 5 {
			continue
		}
		eaFence(m, 3, pts[i], pts[(i+1)%len(pts)], 0.6, 0.06, c, RGB{})
	}
}

// garita: 꼭대기에 작은 목조 망대를 얹은 높은 장대
func garita(m *Mesh, x, y, h float64, wood RGB) {
	old := m.SetMat(MatBark)
	defer m.SetMat(old)
	m.Rod(v3(x, y, 0), v3(x, y, h), 0.04, 0.03, 6, wood)
	m.SetMat(MatPlank)
	m.Box(x-0.12, y-0.12, h, x+0.12, y+0.12, h+0.03, wood, wood)
	m.Box(x-0.1, y-0.1, h+0.03, x+0.1, y+0.1, h+0.16, wood.Scale(1.1), wood)
	m.SetMat(MatThatch)
	m.Pyramid(x-0.14, y-0.14, x+0.14, y+0.14, h+0.16, 0.14, hexc(0xb8a060))
}

func sbAmTupi(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	palm, wood := hexc(0x8a8a4a), hexc(0x6a5034)
	white, red, black := hexc(0xece4d8), hexc(0xa83a2a), hexc(0x2a2018)
	switch k {
	case BTownCenter:
		// 오카 넷이 중앙 마당을 둘러싼 마을(타바)
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0x9a9070))
		longHouse(m, st, 0.3, 0.25, 2.6, 0.95, 0.1, 0.65, true)
		longHouse(m, st, 1.4, 3.05, 3.7, 3.75, 0.1, 0.65, true)
		longHouse(m, st, 0.25, 1.4, 0.95, 3.6, 0.1, 0.62, true)
		longHouse(m, st, 3.05, 0.3, 3.75, 2.6, 0.1, 0.62, true)
		flagAt(m, 2.0, 2.0, 1.3, pc)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0x9a9070))
		m.Begin(1)
		eaFenceRect(m, 3, 0.15, 0.15, 2.85, 2.85, 0.55, 0.05, 0.6, wood, RGB{}, true)
		longHouse(m, st, 0.35, 0.4, 2.65, 1.2, 0.1, 0.62, true)
	case BMarket:
		// 광장: 카우잉 큰 항아리 + 그물침대
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0x9a9070))
		for i := 0; i < 5; i++ {
			tupiPot(m, 1.0+float64(i)*0.45, 1.2, 0.18, white, red, black)
		}
		m.Begin(1)
		m.SetMat(MatPlank)
		for _, p := range [][2]float64{{1.0, 2.6}, {2.4, 2.6}} {
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 0.5), 0.02, 0.02, 4, wood)
			m.Rod(v3(p[0]+0.9, p[1], 0), v3(p[0]+0.9, p[1], 0.5), 0.02, 0.02, 4, wood)
			m.SetMat(MatCloth)
			m.Face(hexc(0xe0d4b0), v3(p[0], p[1]-0.08, 0.45), v3(p[0]+0.9, p[1]-0.08, 0.45), v3(p[0]+0.6, p[1]+0.08, 0.28), v3(p[0]+0.3, p[1]+0.08, 0.28))
			m.SetMat(MatPlank)
		}
	case BMonastery:
		// 사원 없음: 의례 광장 + 깃털 장식 장대 + 마라카
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0x9a9070))
		m.Begin(1)
		for i, p := range [][2]float64{{1.0, 1.0}, {2.0, 1.0}, {1.0, 2.0}, {2.0, 2.0}} {
			m.SetMat(MatBark)
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 1.0), 0.03, 0.025, 5, wood)
			m.SetMat(MatCloth)
			for kk := 0; kk < 4; kk++ {
				a := float64(kk)*1.57 + float64(i)
				c := []RGB{red, hexc(0xd8b040), hexc(0x2a6aa8), hexc(0x3a8a3a)}[kk]
				m.Rod(v3(p[0], p[1], 0.95), v3(p[0]+math.Cos(a)*0.12, p[1]+math.Sin(a)*0.12, 1.08), 0.02, 0.004, 3, c)
			}
		}
		m.SetMat(MatMud)
		m.Sphere(1.5, 1.5, 0.12, 0.1, 8, hexc(0xb88a4a))
	case BCastle:
		// 목책 마을: 오카들을 목책 하나로 두르고 문 장대에 두개골
		pave(m, 0.05, 0.05, 3.95, 3.95, hexc(0x9a9070))
		m.Begin(1)
		pts := ringPts(2, 2, 1.85, 1.85, 22)
		for i := 0; i < len(pts); i++ {
			if i == 5 {
				continue
			}
			eaFence(m, 3, pts[i], pts[(i+1)%len(pts)], 0.7, 0.05, wood, RGB{})
		}
		for _, d := range []float64{-0.25, 0.25} {
			a := 2 * math.Pi * 5.5 / 22
			x, y := 2+math.Cos(a)*1.85+d*math.Sin(a), 2+math.Sin(a)*1.85-d*math.Cos(a)
			skullPole(m, x, y, 1.0, wood)
		}
		longHouse(m, st, 0.8, 0.9, 2.6, 1.6, 0.1, 0.6, true)
		longHouse(m, st, 1.2, 2.3, 3.0, 3.0, 0.1, 0.6, true)
		flagAt(m, 3.0, 1.2, 1.4, pc)
	case BTower:
		m.Begin(1)
		skullPole(m, 0.5, 0.5, 1.3, wood)
		flagAt(m, 0.4, 0.6, 1.4, pc)
	case BBlacksmith:
		// 금속 없음: 토기 공방(흰 바탕 빨강·검정 무늬 큰 항아리)
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0x9a9070))
		longHouse(m, st, 0.3, 0.3, 1.9, 1.0, 0.08, 0.55, true)
		for i := 0; i < 4; i++ {
			tupiPot(m, 0.7+float64(i)*0.5, 2.0, 0.14+0.03*float64(i%2), white, red, black)
		}
		m.Begin(1)
		m.Glow(hexc(0xff8a2a), v3(2.3, 1.4, 0.02), v3(2.5, 1.4, 0.02), v3(2.4, 1.4, 0.12))
		_ = palm
	default:
		return false
	}
	return true
}

func tupiPot(m *Mesh, x, y, r float64, white, red, black RGB) {
	m.Begin(1)
	old := m.SetMat(MatMud)
	defer m.SetMat(old)
	m.Lathe(x, y, 0, r*1.6, [][2]float64{{0, r * 0.4}, {0.4, r}, {0.8, r * 0.75}, {1, r * 0.6}}, 12, white, true)
	m.SetMat(MatFlat)
	m.Lathe(x, y, r*0.6, r*0.08, [][2]float64{{0, r * 1.01}, {1, r * 1.0}}, 12, red, false)
	m.Lathe(x, y, r*0.85, r*0.05, [][2]float64{{0, r * 0.97}, {1, r * 0.95}}, 12, black, false)
}

func skullPole(m *Mesh, x, y, h float64, wood RGB) {
	old := m.SetMat(MatBark)
	defer m.SetMat(old)
	m.Rod(v3(x, y, 0), v3(x, y, h), 0.03, 0.025, 5, wood)
	m.SetMat(MatCut)
	m.Sphere(x, y, h+0.04, 0.045, 6, hexc(0xe8e0cc))
}

// ---- 스텝 ----
func sbStMongol(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	earth, wood := hexc(0xc8b48a), hexc(0x7a5a3a)
	switch k {
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa8a080))
		for _, p := range [][2]float64{{0.8, 0.8}, {2.0, 0.8}, {0.8, 2.0}} {
			yurt(m, st, p[0], p[1], 0.36, 0.3)
		}
		hitchRail(m, 1.6, 2.3, 1.0, wood)
		flagAt(m, 2.6, 2.6, 1.3, pc)
	case BMarket:
		// 카라코룸 '사라센 구역' 장터: 흙벽 가게 줄 + 수레
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb0a080))
		m.Begin(1)
		flatBox(m, 0.3, 0.3, 3.7, 1.0, 0, 0.42, MatMud, earth, parLip, 0.04, RGB{})
		for x := 0.6; x < 3.6; x += 0.6 {
			door(m, wface{'y', 1.0}, x, 0.24, 0, 0.3)
		}
		cart(m, 1.2, 2.2)
		cart(m, 2.6, 2.6)
		yurt(m, st, 2.8, 1.6, 0.3, 0.26)
	case BMonastery:
		// 기와 불당(카라코룸의 우상 사원) + 게르 사당
		cc := *eaCivs["zhongyuan"]
		cc.base, cc.baseC, cc.brk = baseStone, hexc(0xb0a890), 0.04
		cc.wall, cc.col = hexc(0xe8e0cc), hexc(0xa83a2a)
		hr := roofWith(cc.hall, func(p *eaRoofP) {
			p.roof, p.ridge, p.ornC, p.figs, p.o = eaGray, eaGray.Scale(0.8), eaGray.Scale(0.8), 0, 0.22
		})
		eaHall2(m, &cc, hr, 0.4, 0.4, 2.2, 1.5, 0.14, 0.5, true)
		yurt(m, st, 2.3, 2.3, 0.34, 0.3)
	case BCastle:
		// 다진 흙 네모 성벽(탑·흉벽 없음) + 사방 문 + 안 게르
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb0a080))
		m.Begin(1)
		pts := []V3{v3(0.25, 0.25, 0), v3(0.25, 3.75, 0), v3(3.75, 3.75, 0), v3(3.75, 0.25, 0)}
		for i := 0; i < 4; i++ {
			a, b := pts[i], pts[(i+1)%4]
			mid := lerp3(a, b, 0.5)
			dd := b.Sub(a).Norm().Mul(0.3)
			eaCityWall(m, 2, a, mid.Sub(dd), 0.5, 0.3, earth, RGB{})
			eaCityWall(m, 2, mid.Add(dd), b, 0.5, 0.3, earth, RGB{})
		}
		yurt(m, st, 2.0, 2.0, 0.62, 0.48)
		for _, p := range [][2]float64{{1.0, 1.0}, {3.0, 1.0}, {1.0, 3.0}} {
			yurt(m, st, p[0], p[1], 0.3, 0.26)
		}
		flagAt(m, 2.0, 2.0, 1.6, pc)
	case BTower:
		woodTower(m, 0.5, 0.5, 0.24, 1.1, wood, hexc(0xd8ccb0))
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa8a080))
		yurt(m, st, 1.0, 1.0, 0.45, 0.38)
		forge(m, 2.0, 2.0)
	default:
		return false
	}
	return true
}

func sbStHun(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	plank, felt, wood := hexc(0x9a7a50), hexc(0x6a5a40), hexc(0x6a4a2a)
	switch k {
	case BTownCenter:
		// 통나무 받침 위 판자 저택 + 망루 단 나무 울타리(프리스쿠스)
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xa89a78))
		m.Begin(1)
		eaFenceRect(m, 3, 0.2, 0.2, 3.8, 3.8, 0.62, 0.06, 0.7, wood, RGB{}, false)
		woodTower(m, 1.5, 3.8, 0.14, 0.85, wood, felt)
		woodTower(m, 2.5, 3.8, 0.14, 0.85, wood, felt)
		plankHall(m, 0.8, 0.8, 3.2, 2.3, plank, wood)
		flagAt(m, 3.5, 0.5, 1.4, pc)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa89a78))
		m.Begin(1)
		eaFenceRect(m, 3, 0.15, 0.15, 2.85, 2.85, 0.5, 0.05, 0.6, wood, RGB{}, true)
		for _, p := range [][2]float64{{0.8, 0.8}, {1.9, 0.8}, {0.8, 1.9}} {
			wagonTent(m, p[0], p[1], 1.4, felt, wood)
		}
	case BMarket:
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xa89a78))
		m.Begin(1)
		eaFenceRect(m, 3, 0.2, 0.2, 3.8, 3.8, 0.45, 0.05, 0.8, wood, RGB{}, true)
		goods(m, 1.2, 1.2)
		goods(m, 2.4, 1.6)
		wagonTent(m, 1.4, 2.6, 1.3, felt, wood)
		cart(m, 2.8, 2.8)
	case BMonastery:
		// 사원 없음: 깃대 + 말머리 장대 + 제단
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa89a78))
		m.Begin(1)
		m.SetMat(MatBark)
		m.Rod(v3(1.5, 1.5, 0), v3(1.5, 1.5, 1.2), 0.03, 0.025, 5, wood)
		m.SetMat(MatCut)
		m.Box(1.42, 1.45, 1.15, 1.6, 1.55, 1.25, hexc(0xd8d0c0), hexc(0xd8d0c0))
		fireAltar(m, 1.5, 2.2, hexc(0x8a8478))
		flagAt(m, 1.6, 1.0, 1.4, pc)
	case BCastle:
		// 나무 목책 + 나무 망루 + 판자 저택
		pave(m, 0.05, 0.05, 3.95, 3.95, hexc(0xa89a78))
		m.Begin(1)
		eaFenceRect(m, 3, 0.2, 0.2, 3.8, 3.8, 0.75, 0.06, 0.7, wood, RGB{}, false)
		for _, p := range [][2]float64{{0.2, 0.2}, {3.8, 0.2}, {0.2, 3.8}, {3.8, 3.8}, {1.55, 3.8}, {2.45, 3.8}} {
			woodTower(m, p[0], p[1], 0.15, 0.95, wood, felt)
		}
		plankHall(m, 1.0, 1.0, 3.0, 2.4, plank, wood)
		flagAt(m, 2.0, 1.7, 1.8, pc)
	case BTower:
		woodTower(m, 0.5, 0.5, 0.25, 1.15, wood, felt)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa89a78))
		wagonTent(m, 1.0, 1.0, 1.4, felt, wood)
		forge(m, 2.0, 2.0)
	default:
		return false
	}
	return true
}

// plankHall: 통나무 받침 위 매끈한 판자 저택(낮은 맞배)
func plankHall(m *Mesh, x0, y0, x1, y1 float64, plank, wood RGB) {
	m.Begin(1)
	m.SetMat(MatLog)
	for x := x0; x <= x1+1e-6; x += (x1 - x0) / 4 {
		for _, y := range []float64{y0, y1} {
			m.Rod(v3(x, y, 0), v3(x, y, 0.16), 0.04, 0.04, 6, wood)
		}
	}
	m.SetMat(MatPlank)
	m.Box(x0-0.05, y0-0.05, 0.16, x1+0.05, y1+0.05, 0.2, wood, wood)
	m.Box(x0, y0, 0.2, x1, y1, 0.68, plank, plank)
	door(m, wface{'y', y1}, (x0+x1)/2, 0.24, 0.2, 0.36)
	m.Begin(2)
	eaRoof(m, &eaRoofP{form: eaGable, o: 0.1, pitch: 0.6, roof: plank.Scale(0.8), eave: wood, gable: plank, ridgeH: 0.03, mat: MatPlank}, x0, y0, x1, y1, 0.68)
}

func sbStCuman(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	felt, wood, grass, stone := hexc(0xc8b890), hexc(0x7a5a3a), hexc(0x7a8a4a), hexc(0x9a9488)
	switch k {
	case BTownCenter:
		// 칸 천막 + 수레 원진
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xa8a080))
		yurt(m, st, 2.0, 2.0, 0.6, 0.45)
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			wagonTent(m, 2.0+math.Cos(a)*1.45, 2.0+math.Sin(a)*1.45, 1.1, felt, wood)
		}
		flagAt(m, 2.0, 2.0, 1.6, pc)
	case BHouse:
		// 수레에 얹은 천막(베자): 몽골 게르보다 낮고 길다
		wagonTent(m, 1.0, 1.0, 1.9, felt, wood)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa8a080))
		for _, p := range [][2]float64{{0.8, 0.8}, {2.0, 0.9}} {
			yurt(m, st, p[0], p[1], 0.34, 0.28)
		}
		m.Begin(1)
		eaFenceRect(m, 3, 0.5, 1.5, 2.6, 2.7, 0.3, 0.04, 0, wood, RGB{}, true)
	case BMarket:
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xa8a080))
		for _, p := range [][2]float64{{0.9, 0.9}, {2.6, 1.1}, {1.2, 2.6}} {
			wagonTent(m, p[0], p[1], 1.4, felt, wood)
		}
		goods(m, 2.4, 2.6)
		goods(m, 2.8, 2.9)
	case BMonastery:
		// 쿠르간 + 잔 든 돌 석상(발발)
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0x9a9878))
		kurganBalbal(m, 1.5, 1.5, 1.2, 0.5, 3, grass, stone)
	case BCastle:
		// 흙 둔덕 + 목책 + 안쪽 수레 원진
		pave(m, 0.05, 0.05, 3.95, 3.95, hexc(0xa8a080))
		m.Begin(1)
		ring := ringPts(2, 2, 1.75, 1.75, 18)
		earthBank(m, ring, 0.3, 0.4, hexc(0x8a7a50), true)
		p0 := len(m.Parts)
		for i := 0; i < len(ring); i++ {
			if i == 4 {
				continue
			}
			eaFence(m, 3, ring[i], ring[(i+1)%len(ring)], 0.45, 0.05, wood, RGB{})
		}
		liftParts(m, p0, 0, 0, 0.28)
		for i := 0; i < 6; i++ {
			a := float64(i)/6*2*math.Pi + 0.3
			wagonTent(m, 2.0+math.Cos(a)*0.95, 2.0+math.Sin(a)*0.95, 1.0, felt, wood)
		}
		yurt(m, st, 2.0, 2.0, 0.42, 0.36)
		flagAt(m, 2.0, 2.0, 1.6, pc)
	case BTower:
		// 쿠르간 위 나무 망대
		m.Begin(0)
		m.SetMat(MatGround)
		m.Lathe(0.5, 0.5, 0, 0.25, [][2]float64{{0, 0.48}, {1, 0.25}}, 12, grass, true)
		p0 := len(m.Parts)
		woodTower(m, 0.5, 0.5, 0.15, 0.85, wood, felt)
		liftParts(m, p0, 0, 0, 0.25)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa8a080))
		yurt(m, st, 1.0, 1.0, 0.42, 0.34)
		forge(m, 2.0, 2.0)
	default:
		return false
	}
	return true
}

func sbStTatar(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	brick, blue, purple, lime, earth := hexc(0xb07850), hexc(0x2a5aa8), hexc(0x5a3a8a), hexc(0xe8e2d2), hexc(0xb89a6a)
	tileBand := func(x0, y0, x1, y1, z float64) {
		m.SetMat(MatTile)
		band(m, blue, x0, y0, x1, y1, z, z+0.06, 0)
		band(m, purple, x0, y0, x1, y1, z+0.06, z+0.09, 0)
	}
	switch k {
	case BTownCenter:
		// 벽돌 궁전 + 타일 띠 + 돔
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc0b498))
		m.Begin(1)
		flatBox(m, 0.5, 0.5, 3.5, 2.6, 0, 0.8, MatBrick, brick, parLip, 0.05, RGB{})
		tileBand(0.5, 0.5, 3.5, 2.6, 0.62)
		pointedArch(m, wface{'y', 2.6}, 2.0, 0, 0.36, 0.6, darkDoor)
		m.Begin(2)
		domeP(m, 2.0, 1.55, 0.85, 0.55, 0.2, 0, blue.Mix(hexc(0x2a8a8a), 0.4), brick, false)
		flagAt(m, 3.6, 3.6, 1.4, pc)
	case BMonastery:
		// 볼가르 대모스크: 네 모서리 탑을 둔 네모 모스크 + 큰 원통 미너렛
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc0b498))
		m.Begin(1)
		flatBox(m, 0.4, 0.4, 2.2, 2.2, 0, 0.6, MatCut, lime, parLip, 0.05, RGB{})
		for _, p := range [][2]float64{{0.4, 0.4}, {2.2, 0.4}, {0.4, 2.2}, {2.2, 2.2}} {
			m.SetMat(MatCut)
			m.Cylinder(p[0], p[1], 0, 0.8, 0.14, 12, lime)
			m.SetMat(MatTile)
			m.Cone(p[0], p[1], 0.8, 0.2, 0.15, 12, eaGray)
		}
		pointedArch(m, wface{'y', 2.2}, 1.3, 0, 0.3, 0.5, darkDoor)
		m.Begin(2)
		minaretRound(m, 2.55, 1.3, 1.9, 0.14, 1, 0, lime, eaGray, false)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc0b498))
		m.Begin(1)
		flatBox(m, 0.3, 0.3, 2.7, 1.2, 0, 0.55, MatBrick, brick, parLip, 0.04, RGB{})
		tileBand(0.3, 0.3, 2.7, 1.2, 0.4)
		yurt(m, st, 1.0, 2.1, 0.34, 0.3)
	case BMarket:
		// 벽돌 안뜰 여관
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc0b498))
		m.Begin(1)
		for _, b := range [][4]float64{{0.3, 0.3, 3.7, 0.9}, {0.3, 0.9, 0.9, 3.7}, {3.1, 0.9, 3.7, 3.7}, {0.9, 3.1, 1.6, 3.7}, {2.4, 3.1, 3.1, 3.7}} {
			flatBox(m, b[0], b[1], b[2], b[3], 0, 0.55, MatBrick, brick, parLip, 0.04, RGB{})
		}
		tileBand(0.3, 0.3, 3.7, 3.7, 0.4)
		cart(m, 2.0, 2.0)
	case BCastle:
		// 흙 성벽 + 해자 + 벽돌 성문
		moatRing(m, 0.0, 0.0, 4.0, 4.0, 0.2)
		pave(m, 0.2, 0.2, 3.8, 3.8, hexc(0xb0a080))
		wallRing(m, 2, 0.35, 0.35, 3.65, 3.65, 0.62, 0.32, earth, RGB{}, 0.8)
		m.Begin(2)
		flatBox(m, 1.5, 3.45, 2.5, 3.85, 0, 0.9, MatBrick, brick, parSquare, 0.08, RGB{})
		pointedArch(m, wface{'y', 3.85}, 2.0, 0, 0.32, 0.56, darkDoor)
		m.Begin(1)
		flatBox(m, 1.2, 1.2, 2.8, 2.4, 0, 0.7, MatBrick, brick, parLip, 0.05, RGB{})
		tileBand(1.2, 1.2, 2.8, 2.4, 0.5)
		m.Begin(2)
		domeP(m, 2.0, 1.8, 0.75, 0.4, 0.12, 0, blue.Mix(hexc(0x2a8a8a), 0.4), brick, false)
		flagAt(m, 3.5, 0.5, 1.6, pc)
	case BTower:
		// 천막꼴 지붕 벽돌 탑(볼가르 묘 꼴)
		m.Begin(1)
		m.SetMat(MatBrick)
		m.Prism(0.5, 0.5, 0, 1.0, 0.3, 8, brick)
		tileBand(0.2, 0.2, 0.8, 0.8, 0.75)
		m.Begin(2)
		m.SetMat(MatTile)
		m.Cone(0.5, 0.5, 1.0, 0.45, 0.33, 8, eaGray)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc0b498))
		m.Begin(1)
		flatBox(m, 0.3, 0.3, 2.1, 1.1, 0, 0.5, MatBrick, brick, parLip, 0.04, RGB{})
		forge(m, 1.4, 1.9)
	default:
		return false
	}
	return true
}
