package main

import "math"

// 고대 문명 견본 건물(견본 조사 ancient.md). 처리하면 true, 아니면 지금 모형을 쓴다.
// 큰 줄기: 중세식 돌 성(아성+모서리 탑)을 성벽·성문·탑·테라스·흙 둑·목책으로 바꾸고,
// 같은 권역(그리스 넷·메소포타미아 셋·레반트 셋·페르시아 둘·고대 동아시아 셋)을 꼴로 가른다.
func ancSampleMesh(m *Mesh, k BKind, civ *CivData, st *ArtStyle, age int, pc RGB) bool {
	if !archV2 {
		return false
	}
	if f := ancBuilders[civ.Key]; f != nil && f(m, k, st, pc) {
		return true
	}
	return ancFallback(m, k, st, civ, pc)
}

type ancFn func(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool

var (
	marble   = hexc(0xf0eadc)
	terraTil = hexc(0xb4583a)
	mudBrick = hexc(0xc8a878)
	darkDoor = hexc(0x1e1a16)
)

// 작은 공용 소품
func flagAt(m *Mesh, x, y, h float64, pc RGB) {
	m.Begin(5)
	m.SetMat(MatCloth)
	m.Flag(x, y, 0.05, h, pc)
}

func door(m *Mesh, f wface, u, w, z0, h float64) {
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	f.quad(m, darkDoor, u-w/2, z0, u+w/2, z0+h, 0.005)
}

// slits: 벽면 좁은 창 줄
func slits(m *Mesh, f wface, u0, u1, z, h float64, n int) {
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	for i := 0; i < n; i++ {
		u := u0 + (u1-u0)*(float64(i)+0.5)/float64(n)
		f.quad(m, darkDoor, u-0.012, z, u+0.012, z+h, 0.004)
	}
}

// tent: 작은 맞배 천막
func tent(m *Mesh, x, y, w, d, h float64, c RGB) {
	m.Begin(1)
	old := m.SetMat(MatCloth)
	defer m.SetMat(old)
	m.Face(c, v3(x, y, 0), v3(x+w, y, 0), v3(x+w, y+d/2, h), v3(x, y+d/2, h))
	m.Face(c.Scale(0.9), v3(x, y+d, 0), v3(x+w, y+d, 0), v3(x+w, y+d/2, h), v3(x, y+d/2, h))
	m.Face(c.Scale(0.8), v3(x+w, y, 0), v3(x+w, y+d, 0), v3(x+w, y+d/2, h))
}

func amphorae(m *Mesh, x, y float64, n int, c RGB) {
	m.Begin(1)
	old := m.SetMat(MatMud)
	defer m.SetMat(old)
	for i := 0; i < n; i++ {
		xx := x + float64(i%3)*0.09
		yy := y + float64(i/3)*0.09
		m.Lathe(xx, yy, 0, 0.16, [][2]float64{{0, 0.01}, {0.2, 0.035}, {0.6, 0.04}, {0.85, 0.018}, {1, 0.02}}, 8, c, true)
	}
}

func hopliteShields(m *Mesh, x0, x1, y float64, c RGB) {
	m.Begin(2)
	old := m.SetMat(MatMetal)
	defer m.SetMat(old)
	for x := x0; x <= x1; x += 0.13 {
		m.LatheAxis(v3(x, y, 0.13), v3(0.3, 1, 0.25), 0.015, [][2]float64{{0, 0.1}, {1, 0.09}}, 12, c, true)
		m.Rod(v3(x+0.05, y-0.04, 0), v3(x+0.06, y-0.05, 0.55), 0.006, 0.004, 3, hexc(0x5a4a3a))
	}
}

// forge: 화덕 불빛 + 모루
func forge(m *Mesh, x, y float64) {
	m.Begin(1)
	old := m.SetMat(MatMud)
	defer m.SetMat(old)
	m.Box(x-0.12, y-0.12, 0, x+0.12, y+0.12, 0.16, hexc(0x8a7a60), hexc(0x6a5a48))
	m.Glow(hexc(0xff8a2a), v3(x-0.06, y, 0.16), v3(x+0.06, y, 0.16), v3(x, y, 0.28))
	m.SetMat(MatMetal)
	m.Box(x+0.2, y-0.05, 0, x+0.32, y+0.05, 0.12, hexc(0x4a4a4a), hexc(0x6a6a6a))
}

// ---- 헬라스 ----

func saAthens(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	blue, red := hexc(0x2a5aa8), hexc(0xa83a2a)
	switch k {
	case BTownCenter:
		// 아고라: 긴 스토아(한 면 기둥 회랑) + 원형 톨로스(프리타네이온) + 제단
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8c0a8))
		stoa(m, 0.3, 0.3, 3.7, 1.25, 0.6, colDoric, marble, hexc(0xe0d4b8), terraTil, false)
		m.Begin(1)
		m.SetMat(MatMarble)
		m.Cylinder(1.0, 2.6, 0, 0.08, 0.62, 18, marble)
		m.Cylinder(1.0, 2.6, 0.08, 0.5, 0.52, 18, hexc(0xe8dcc4))
		colRing(m, 1.0, 2.6, 0.58, 0.08, 0.48, 12, colDoric, marble)
		m.Begin(2)
		m.SetMat(MatTile)
		m.Cone(1.0, 2.6, 0.58, 0.32, 0.68, 18, terraTil)
		fireAltar(m, 2.8, 2.6, marble)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BMonastery:
		// 흰 대리석 도리스식 둘레 기둥 신전 + 청·적 프리즈
		periTemple(m, 0.45, 0.7, 2.55, 2.3, 0.62, 6, colDoric, marble, hexc(0xe8dcc4), terraTil, blue, red)
	case BCastle:
		// 아크로폴리스: 바위 언덕 + 옹벽 + 정면 기둥 문(프로필라이아) + 언덕 위 신전
		m.Begin(1)
		m.SetMat(MatRock)
		m.Lathe(2.0, 1.8, 0, 0.55, [][2]float64{{0, 1.85}, {0.5, 1.7}, {1, 1.45}}, 10, hexc(0x9a9080), true)
		m.SetMat(MatStone)
		m.Box(0.7, 0.6, 0.3, 3.3, 3.0, 0.62, hexc(0xc8bca4), hexc(0xb8b09c))
		pts := []V3{v3(0.7, 0.6, 0), v3(0.7, 3.0, 0), v3(3.3, 3.0, 0), v3(3.3, 0.6, 0)}
		for i := 0; i < 4; i++ {
			parapet(m, parLip, pts[i], pts[(i+1)%4], 0.62, 0.08, hexc(0xc8bca4), RGB{})
		}
		p0 := len(m.Parts)
		periTemple(m, 1.1, 0.9, 2.8, 2.1, 0.5, 6, colDoric, marble, hexc(0xe8dcc4), terraTil, blue, red)
		liftParts(m, p0, 0, 0, 0.62)
		// 프로필라이아: 앞 계단과 기둥 문
		m.Begin(2)
		m.SetMat(MatMarble)
		for i := 0; i < 5; i++ {
			f := float64(i) * 0.12
			m.Box(1.4, 3.0+0.6-f, float64(i)*0.124, 2.6, 3.0+0.72-f, float64(i+1)*0.124, marble.Scale(0.95), marble)
		}
		colRow(m, v3(1.5, 3.1, 0.62), v3(2.5, 3.1, 0.62), 6, 0.4, 0.035, colDoric, marble, marble)
		gableP(m, 1.42, 2.98, 2.58, 3.22, 1.02, terraTil, marble, RGB{}, RGB{}, 0.4)
		flagAt(m, 3.2, 0.7, 1.6, pc)
	case BTower:
		// 평평한 꼭대기 사각 돌탑
		m.Begin(1)
		flatBox(m, 0.2, 0.2, 0.8, 0.8, 0, 1.25, MatStone, hexc(0xc8bca4), parSquare, 0.1, RGB{})
		slits(m, wface{'y', 0.8}, 0.3, 0.7, 0.75, 0.16, 2)
		slits(m, wface{'x', 0.8}, 0.3, 0.7, 0.45, 0.16, 2)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BBarracks:
		// 팔라이스트라: 기둥 회랑이 둘러싼 모래 마당
		peristyleCourt(m, 0.3, 0.3, 2.7, 2.7, 0.45, colDoric, marble, terraTil, hexc(0xd8c49a))
		flagAt(m, 2.8, 2.8, 1.2, pc)
	case BMarket:
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8c0a8))
		stoa(m, 0.3, 0.3, 0.95, 3.7, 0.55, colDoric, marble, hexc(0xe0d4b8), terraTil, true)
		for _, p := range [][2]float64{{1.6, 1.0}, {2.6, 1.0}, {1.6, 2.4}, {2.6, 2.4}} {
			tent(m, p[0], p[1], 0.6, 0.5, 0.32, hexc(0xe8dcc0))
			amphorae(m, p[0]+0.1, p[1]+0.6, 3, hexc(0xb8683a))
		}
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8ac94))
		m.Begin(1)
		flatBox(m, 0.3, 0.3, 2.2, 1.2, 0, 0.55, MatPlaster, hexc(0xe0d4b8), parNone, 0, RGB{})
		gableP(m, 0.28, 0.28, 2.22, 1.22, 0.55, terraTil, hexc(0xe0d4b8), RGB{}, RGB{}, 0.4)
		door(m, wface{'y', 1.2}, 1.25, 0.24, 0, 0.38)
		forge(m, 1.2, 1.9)
	default:
		return false
	}
	return true
}

// colRing: 원형 기둥 줄
func colRing(m *Mesh, cx, cy, r, z0, h float64, n int, kind int, c RGB) {
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		acol(m, cx+math.Cos(a)*r, cy+math.Sin(a)*r, z0, h, 0.03, kind, c, c)
	}
}

// peristyleCourt: 네 면 기둥 회랑이 안뜰을 둘러싼다(지붕은 바깥으로 기운 외쪽)
func peristyleCourt(m *Mesh, x0, y0, x1, y1, h float64, kind int, c, roof, court RGB) {
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(x0+0.35, y0+0.35, 0, x1-0.35, y1-0.35, 0.015, court, court)
	m.Begin(1)
	m.SetMat(MatMarble)
	d := 0.32
	// 바깥 벽
	m.Box(x0, y0, 0, x1, y0+0.08, h, c.Scale(0.95), c)
	m.Box(x0, y0, 0, x0+0.08, y1, h, c.Scale(0.95), c)
	m.Box(x0, y1-0.08, 0, x1, y1, h, c.Scale(0.95), c)
	m.Box(x1-0.08, y0, 0, x1, y1, h, c.Scale(0.95), c)
	n := max(4, int((x1-x0-2*d)/0.25))
	colRow(m, v3(x0+d, y1-d, 0), v3(x1-d, y1-d, 0), n, h, 0.03, kind, c, c)
	colRow(m, v3(x0+d, y0+d, 0), v3(x1-d, y0+d, 0), n, h, 0.03, kind, c, c)
	colRow(m, v3(x1-d, y0+d, 0), v3(x1-d, y1-d, 0), n, h, 0.03, kind, c, c)
	colRow(m, v3(x0+d, y0+d, 0), v3(x0+d, y1-d, 0), n, h, 0.03, kind, c, c)
	m.Begin(2)
	m.SetMat(MatTile)
	rz := h + 0.14
	for _, s := range [][8]float64{
		{x0, y1, x1, y1, x1 - d, y1 - d, x0 + d, y1 - d}, {x1, y0, x1, y1, x1 - d, y1 - d, x1 - d, y0 + d},
		{x0, y0, x1, y0, x1 - d, y0 + d, x0 + d, y0 + d}, {x0, y0, x0, y1, x0 + d, y1 - d, x0 + d, y0 + d}} {
		m.Face(roof, v3(s[0], s[1], rz), v3(s[2], s[3], rz), v3(s[4], s[5], h), v3(s[6], s[7], h))
	}
}

func saSparta(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	lime, mud, til := hexc(0xc4baa4), hexc(0xd8c8a8), hexc(0x9a4a2a)
	switch k {
	case BTownCenter:
		// 작고 낮은 박공 건물, 정면 기둥 둘(인 안티스) + 빈 마당
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb8ac90))
		templeInAntis(m, 1.0, 0.9, 3.0, 2.3, 0.55, lime, mud, til)
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(0.4, 3.3, 0, 3.6, 3.42, 0.18, lime, lime)
		flagAt(m, 3.7, 3.7, 1.3, pc)
	case BMonastery:
		// 아르테미스 오르티아: 작은 인 안티스 신전 + 앞의 긴 제단
		templeInAntis(m, 0.5, 0.4, 2.2, 1.5, 0.5, lime, mud, til)
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(0.7, 2.1, 0, 2.0, 2.35, 0.22, lime, lime.Scale(1.05))
		m.Glow(hexc(0xff8a20), v3(1.2, 2.2, 0.22), v3(1.5, 2.2, 0.22), v3(1.35, 2.2, 0.36))
	case BCastle:
		// 성벽 없는 진영: 낮은 돌담, 세워 둔 방패 줄, 천막, 작은 언덕 위 성소
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xa89c80))
		m.Begin(1)
		m.SetMat(MatStone)
		for _, s := range [][4]float64{{0.2, 3.8, 3.8, 3.8}, {3.8, 0.2, 3.8, 3.8}, {0.2, 0.2, 3.8, 0.2}, {0.2, 0.2, 0.2, 3.8}} {
			eaFence(m, 1, v3(s[0], s[1], 0), v3(s[2], s[3], 0), 0.18, 0.1, lime, lime)
		}
		m.SetMat(MatGround)
		m.Lathe(1.2, 1.2, 0, 0.3, [][2]float64{{0, 0.85}, {1, 0.55}}, 14, hexc(0x8a8a5a), true)
		p0 := len(m.Parts)
		templeInAntis(m, 0.9, 0.9, 1.5, 1.4, 0.36, lime, mud, til)
		liftParts(m, p0, 0, 0, 0.3)
		for _, p := range [][2]float64{{2.2, 1.0}, {2.9, 1.0}, {2.2, 1.9}, {2.9, 1.9}} {
			tent(m, p[0], p[1], 0.5, 0.5, 0.34, hexc(0xc8b890))
		}
		hopliteShields(m, 0.8, 3.2, 3.2, hexc(0xb88a3a))
		flagAt(m, 3.6, 3.6, 1.4, pc)
	case BTower:
		woodTower(m, 0.5, 0.5, 0.26, 1.2, hexc(0x7a5a3a), til)
		flagAt(m, 0.5, 0.5, 1.5, pc)
	case BBarracks:
		// 쉬시티아(공동 식사장): 긴 단층 박공 홀 + 창·방패 걸이
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb0a488))
		m.Begin(1)
		flatBox(m, 0.3, 0.3, 2.7, 1.1, 0, 0.42, MatMud, mud, parNone, 0, RGB{})
		gableP(m, 0.28, 0.28, 2.72, 1.12, 0.42, til, mud, RGB{}, RGB{}, 0.4)
		door(m, wface{'y', 1.1}, 1.5, 0.2, 0, 0.32)
		hopliteShields(m, 0.5, 2.5, 1.45, hexc(0xb88a3a))
	case BHouse:
		m.Begin(1)
		flatBox(m, 0.35, 0.35, 1.65, 1.65, 0, 0.42, MatMud, mud, parNone, 0, RGB{})
		gableP(m, 0.33, 0.33, 1.67, 1.67, 0.42, til, mud, RGB{}, RGB{}, 0.4)
		door(m, wface{'y', 1.65}, 1.0, 0.18, 0, 0.3)
	case BMarket:
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb0a488))
		for _, p := range [][2]float64{{0.8, 0.8}, {2.2, 0.8}, {1.5, 2.2}} {
			tent(m, p[0], p[1], 0.7, 0.6, 0.36, hexc(0xc8b890))
			amphorae(m, p[0], p[1]+0.75, 3, hexc(0xa8603a))
		}
	default:
		return false
	}
	return true
}

// templeInAntis: 정면(+y) 기둥 둘을 양 벽 끝 사이에 둔 작은 박공 신전
func templeInAntis(m *Mesh, x0, y0, x1, y1, h float64, c, wall, roof RGB) {
	m.Begin(1)
	z := steps(m, x0-0.08, y0-0.08, x1+0.08, y1+0.08, 2, 0.05, 0.04, c)
	m.SetMat(MatStone)
	m.Box(x0, y0, z, x1, y1-0.3, z+h, wall, wall)
	m.Box(x0, y1-0.3, z, x0+0.1, y1, z+h, wall, wall)
	m.Box(x1-0.1, y1-0.3, z, x1, y1, z+h, wall, wall)
	colRow(m, v3(x0+(x1-x0)*0.35, y1-0.05, z), v3(x0+(x1-x0)*0.65, y1-0.05, z), 2, h, 0.04, colDoric, c, c)
	door(m, wface{'y', y1 - 0.3}, (x0+x1)/2, 0.18, z, h*0.7)
	m.Begin(2)
	gableP(m, x0-0.04, y0-0.04, x1+0.04, y1+0.04, z+h, roof, c, RGB{}, RGB{}, 0.4)
}

// woodTower: 나무 망대(다리 넷 + 난간 + 지붕)
func woodTower(m *Mesh, cx, cy, r, h float64, wood, roof RGB) {
	m.Begin(1)
	m.SetMat(MatBark)
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Rod(v3(cx+d[0]*r*1.1, cy+d[1]*r*1.1, 0), v3(cx+d[0]*r*0.85, cy+d[1]*r*0.85, h), 0.025, 0.02, 5, wood)
	}
	m.Rod(v3(cx-r, cy+r, 0.2), v3(cx+r, cy+r, h*0.6), 0.012, 0.012, 4, wood)
	m.SetMat(MatPlank)
	m.Box(cx-r, cy-r, h, cx+r, cy+r, h+0.04, wood, wood.Scale(1.1))
	m.Box(cx-r, cy+r-0.02, h+0.04, cx+r, cy+r, h+0.16, wood, wood)
	m.Box(cx+r-0.02, cy-r, h+0.04, cx+r, cy+r, h+0.16, wood, wood)
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Rod(v3(cx+d[0]*r*0.85, cy+d[1]*r*0.85, h), v3(cx+d[0]*r*0.85, cy+d[1]*r*0.85, h+0.32), 0.015, 0.015, 4, wood)
	}
	m.Begin(2)
	m.SetMat(MatThatch)
	m.Pyramid(cx-r*1.2, cy-r*1.2, cx+r*1.2, cy+r*1.2, h+0.32, 0.25, roof)
}

func saMacedon(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	stucco, tri, til := hexc(0xece4d0), hexc(0x2a3a5a), hexc(0xa85030)
	switch k {
	case BTownCenter:
		// 2층 궁전 정면: 아래 도리스, 위 이오니아
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8c0a8))
		m.Begin(1)
		z := steps(m, 0.25, 0.3, 3.75, 2.15, 2, 0.05, 0.04, stucco)
		m.SetMat(MatPlaster)
		m.Box(0.35, 0.35, z, 3.65, 1.75, z+1.0, stucco, stucco)
		colRow(m, v3(0.4, 1.95, z), v3(3.6, 1.95, z), 10, 0.48, 0.04, colDoric, stucco, stucco)
		m.Box(0.32, 1.75, z+0.48, 3.68, 2.02, z+0.54, stucco, stucco)
		m.SetMat(MatFlat)
		for u := 0.4; u < 3.6; u += 0.12 {
			wface{'y', 2.02}.quad(m, tri, u, z+0.49, u+0.04, z+0.53, 0.003)
		}
		colRow(m, v3(0.45, 1.95, z+0.54), v3(3.55, 1.95, z+0.54), 12, 0.44, 0.03, colIonic, stucco, stucco)
		m.Begin(2)
		gableP(m, 0.3, 0.3, 3.7, 2.05, z+0.98, til, stucco, tri, hexc(0xd8b040), 0.3)
		flagAt(m, 3.7, 3.7, 1.5, pc)
	case BMonastery:
		// 마케도니아 무덤 정면: 흙 봉분 앞 도리스 반기둥 넷 + 박공 + 큰 문
		tumulus(m, 1.5, 1.2, 1.3, 0.95, hexc(0x7a8a4a), stucco)
		m.Begin(2)
		m.SetMat(MatMarble)
		m.Box(0.6, 2.2, 0, 2.4, 2.45, 0.85, stucco, stucco)
		for _, x := range []float64{0.75, 1.2, 1.8, 2.25} {
			acol(m, x, 2.48, 0, 0.78, 0.04, colDoric, stucco, stucco)
		}
		m.Box(0.58, 2.2, 0.78, 2.42, 2.52, 0.88, stucco, stucco)
		m.SetMat(MatFlat)
		for u := 0.62; u < 2.4; u += 0.1 {
			wface{'y', 2.52}.quad(m, tri, u, 0.8, u+0.035, 0.86, 0.003)
		}
		door(m, wface{'y', 2.45}, 1.5, 0.32, 0, 0.62)
		m.SetMat(MatMarble)
		m.Face(stucco, v3(0.58, 2.52, 0.88), v3(2.42, 2.52, 0.88), v3(1.5, 2.52, 1.2))
	case BCastle:
		// 언덕 위 큰 페리스틸 궁전(아이가이) + 낮은 성벽
		m.Begin(0)
		m.SetMat(MatGround)
		m.Box(0.1, 0.1, 0, 3.9, 3.9, 0.2, hexc(0x9a9070), hexc(0x8a8a5a))
		wallLoop(m, 0.15, 0.15, 3.85, 3.85, 0.42, 0.14, MatStone, hexc(0xb8ae98), parSquare, 0.07, 0.3, 0.55, 1.2, 0, RGB{}, 0.6)
		p0 := len(m.Parts)
		peristyleCourt(m, 0.6, 0.6, 3.4, 3.4, 0.5, colDoric, stucco, til, hexc(0xd8ccb0))
		liftParts(m, p0, 0, 0, 0.2)
		flagAt(m, 3.6, 3.6, 1.6, pc)
	case BTower:
		m.Begin(1)
		flatBox(m, 0.22, 0.22, 0.78, 0.78, 0, 1.3, MatStone, hexc(0xb8ae98), parSquare, 0.09, RGB{})
		slits(m, wface{'y', 0.78}, 0.3, 0.7, 0.4, 0.14, 2)
		slits(m, wface{'y', 0.78}, 0.3, 0.7, 0.85, 0.14, 2)
		slits(m, wface{'x', 0.78}, 0.3, 0.7, 0.62, 0.14, 2)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BBarracks:
		// 헤타이로이 기마 훈련장: 긴 단층 + 말 묶는 마당
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb0a488))
		m.Begin(1)
		flatBox(m, 0.3, 0.3, 2.7, 0.95, 0, 0.45, MatPlaster, stucco, parNone, 0, RGB{})
		gableP(m, 0.28, 0.28, 2.72, 0.97, 0.45, til, stucco, RGB{}, RGB{}, 0.4)
		for x := 0.5; x < 2.6; x += 0.4 {
			door(m, wface{'y', 0.95}, x, 0.18, 0, 0.32)
		}
		hitchRail(m, 0.5, 1.8, 2.0, hexc(0x6a4a2a))
	case BMarket:
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8c0a8))
		stoa(m, 0.3, 0.3, 3.7, 0.9, 0.5, colDoric, stucco, stucco, til, false)
		stoa(m, 0.3, 0.9, 0.9, 3.7, 0.5, colDoric, stucco, stucco, til, true)
		amphorae(m, 2.2, 2.2, 6, hexc(0xb8683a))
	case BBlacksmith:
		// 공성 무기 공방: 마당에 투석기 뼈대
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb0a488))
		m.Begin(1)
		flatBox(m, 0.3, 0.3, 1.6, 1.3, 0, 0.5, MatPlaster, stucco, parNone, 0, RGB{})
		gableP(m, 0.28, 0.28, 1.62, 1.32, 0.5, til, stucco, RGB{}, RGB{}, 0.4)
		m.Begin(1)
		m.SetMat(MatPlank)
		wd := hexc(0x7a5a3a)
		m.Box(1.9, 1.6, 0.05, 2.6, 2.4, 0.12, wd, wd)
		m.Rod(v3(2.0, 1.7, 0.12), v3(2.2, 2.0, 0.7), 0.025, 0.02, 5, wd)
		m.Rod(v3(2.0, 2.3, 0.12), v3(2.2, 2.0, 0.7), 0.025, 0.02, 5, wd)
		m.Rod(v3(2.25, 2.0, 0.3), v3(2.6, 2.0, 0.85), 0.02, 0.015, 5, wd)
		forge(m, 0.8, 2.0)
	default:
		return false
	}
	return true
}

func saMycenae(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	cyc, mud, colR := hexc(0xa8a08e), hexc(0xd8c8a8), hexc(0x8a3a2a)
	switch k {
	case BTownCenter:
		// 메가론: 긴 홀, 기둥 둘 현관, 앞마당, 지붕 연기 구멍(평지붕)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb8ac90))
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(0.6, 0.8, 0, 3.4, 2.3, 0.22, cyc, cyc)
		m.SetMat(MatMud)
		m.Box(0.6, 0.8, 0.22, 2.9, 2.3, 0.8, mud, mud)
		m.Box(2.9, 0.8, 0.22, 3.4, 0.95, 0.8, mud, mud)
		m.Box(2.9, 2.15, 0.22, 3.4, 2.3, 0.8, mud, mud)
		for _, y := range []float64{1.3, 1.8} {
			acol(m, 3.3, y, 0.22, 0.58, 0.05, colMinoan, colR, hexc(0x2a1a14))
		}
		door(m, wface{'x', 2.9}, 1.55, 0.3, 0.22, 0.42)
		m.SetMat(MatMud)
		m.Box(0.55, 0.75, 0.8, 3.45, 2.35, 0.86, mud.Scale(0.95), mud.Scale(0.9))
		m.Begin(2)
		m.SetMat(MatFlat)
		m.Box(1.6, 1.4, 0.86, 1.9, 1.7, 0.95, mud.Scale(0.8), hexc(0x2a2420))
		flagAt(m, 3.7, 3.7, 1.3, pc)
	case BCastle:
		// 키클롭스 성벽 + 사자문(두 거석 기둥, 인방 위 삼각 사자 부조)
		m.Begin(0)
		m.SetMat(MatGround)
		m.Box(0.1, 0.1, 0, 3.9, 3.9, 0.15, hexc(0x9a9070), hexc(0x8a8a5a))
		cyclopean(m, []V3{v3(0.3, 0.4, 0), v3(0.3, 3.4, 0), v3(1.6, 3.65, 0)}, 0.75, 0.35, cyc)
		cyclopean(m, []V3{v3(2.4, 3.65, 0), v3(3.6, 3.3, 0), v3(3.7, 0.4, 0), v3(0.3, 0.4, 0)}, 0.75, 0.35, cyc)
		lionGate(m, 2.0, 3.65, cyc)
		megaronSmall(m, 1.2, 1.2, 2.8, 2.3, mud, cyc, colR)
		flagAt(m, 3.5, 0.6, 1.4, pc)
	case BMonastery:
		// 성채 안 작은 제의 방 + 둥근 제단
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(0.6, 0.6, 0, 2.0, 1.6, 0.18, cyc, cyc)
		m.SetMat(MatMud)
		m.Box(0.7, 0.7, 0.18, 1.9, 1.5, 0.7, mud, mud)
		m.Box(0.65, 0.65, 0.7, 1.95, 1.55, 0.76, mud.Scale(0.95), mud.Scale(0.9))
		door(m, wface{'y', 1.5}, 1.3, 0.2, 0.18, 0.36)
		m.SetMat(MatPlaster)
		m.Cylinder(1.5, 2.3, 0, 0.18, 0.28, 14, hexc(0xe0d4b8))
		m.Glow(hexc(0xff8a20), v3(1.42, 2.3, 0.18), v3(1.58, 2.3, 0.18), v3(1.5, 2.3, 0.32))
	case BTower:
		// 성문 옆 돌출 보루
		m.Begin(1)
		cyclopean(m, []V3{v3(0.2, 0.2, 0), v3(0.2, 0.8, 0), v3(0.8, 0.8, 0), v3(0.8, 0.2, 0), v3(0.2, 0.2, 0)}, 1.0, 0.3, cyc)
		flagAt(m, 0.5, 0.5, 1.4, pc)
	case BHouse:
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(0.35, 0.35, 0, 1.65, 1.65, 0.2, cyc, cyc)
		flatBox(m, 0.35, 0.35, 1.65, 1.65, 0.2, 0.38, MatMud, mud, parLip, 0.06, RGB{})
		door(m, wface{'y', 1.65}, 1.0, 0.18, 0.0, 0.32)
	case BMarket:
		// 재분배 창고 줄(큰 항아리 피토스)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb0a488))
		for _, y := range []float64{0.4, 1.6} {
			m.Begin(1)
			flatBox(m, 0.4, y, 3.6, y+0.8, 0, 0.5, MatMud, mud, parLip, 0.05, RGB{})
		}
		for i := 0; i < 8; i++ {
			pithos(m, 0.6+float64(i)*0.4, 3.0, hexc(0xb07a4a))
		}
	default:
		return false
	}
	return true
}

// cyclopean: 다듬지 않은 큰 돌덩이를 쌓은 벽(점 사이)
func cyclopean(m *Mesh, pts []V3, h, t float64, c RGB) {
	old := m.SetMat(MatRock)
	defer m.SetMat(old)
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		// 속 채움 벽(돌덩이 사이가 비어 보이지 않게)
		eaCityWall(m, 1, a, b, h*0.92, t*0.85, c.Scale(0.85), c.Scale(0.85))
		m.SetMat(MatRock)
		l := b.Sub(a).Len()
		n := max(2, int(l/0.32))
		for j := 0; j < n; j++ {
			for row := 0; row < 3; row++ {
				t0 := (float64(j) + 0.5*float64(row%2)) / float64(n)
				if t0 > 1 {
					continue
				}
				p := lerp3(a, b, math.Min(1, t0))
				s := 0.17 + 0.04*math.Sin(float64(i*7+j*3+row))
				z := h * (float64(row) + 0.5) / 3
				m.LatheAxis(v3(p.X, p.Y, z-s*0.55), v3(0.1*math.Sin(float64(j)), 0.1*math.Cos(float64(j+row)), 1), s*1.1, [][2]float64{{0, s * 0.8}, {0.5, s}, {1, s * 0.75}}, 5, c.Scale(0.9+0.12*math.Sin(float64(j*5+row*2))), true)
			}
		}
	}
}

// lionGate: 두 거석 기둥 + 인방 + 삼각 사자 부조(앞 +y)
func lionGate(m *Mesh, cx, y float64, c RGB) {
	m.Begin(2)
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	for _, s := range []float64{-1, 1} {
		m.Box(cx+s*0.26-0.09, y-0.2, 0, cx+s*0.26+0.09, y+0.2, 0.62, c, c)
	}
	m.Box(cx-0.42, y-0.2, 0.62, cx+0.42, y+0.2, 0.74, c.Scale(1.05), c)
	m.Face(c.Scale(1.1), v3(cx-0.22, y+0.21, 0.74), v3(cx+0.22, y+0.21, 0.74), v3(cx, y+0.21, 1.02))
	m.SetMat(MatFlat)
	m.Face(c.Scale(0.7), v3(cx-0.03, y+0.215, 0.75), v3(cx+0.03, y+0.215, 0.75), v3(cx+0.02, y+0.215, 0.95), v3(cx-0.02, y+0.215, 0.95))
	for _, s := range []float64{-1, 1} {
		m.Face(c.Scale(0.8), v3(cx+s*0.05, y+0.215, 0.76), v3(cx+s*0.16, y+0.215, 0.76), v3(cx+s*0.08, y+0.215, 0.9))
	}
	wface{'y', y + 0.2}.quad(m, darkDoor, cx-0.17, 0, cx+0.17, 0.6, 0.004)
}

func megaronSmall(m *Mesh, x0, y0, x1, y1 float64, mud, stone, colR RGB) {
	m.Begin(1)
	m.SetMat(MatStone)
	m.Box(x0, y0, 0, x1, y1, 0.16, stone, stone)
	m.SetMat(MatMud)
	m.Box(x0, y0, 0.16, x1-0.4, y1, 0.6, mud, mud)
	for _, y := range []float64{y0 + (y1-y0)*0.33, y0 + (y1-y0)*0.67} {
		acol(m, x1-0.1, y, 0.16, 0.44, 0.04, colMinoan, colR, hexc(0x2a1a14))
	}
	m.Box(x0-0.03, y0-0.03, 0.6, x1+0.03, y1+0.03, 0.66, mud.Scale(0.95), mud.Scale(0.9))
}

func pithos(m *Mesh, x, y float64, c RGB) {
	m.Begin(1)
	old := m.SetMat(MatMud)
	defer m.SetMat(old)
	m.Lathe(x, y, 0, 0.3, [][2]float64{{0, 0.06}, {0.3, 0.12}, {0.7, 0.11}, {0.9, 0.07}, {1, 0.08}}, 10, c, true)
}

func saThrace(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	mud, base, thatch, grass := hexc(0xd8ccb0), hexc(0xa49a8a), hexc(0xa88a4a), hexc(0x6a8a4a)
	switch k {
	case BTownCenter:
		// 세우토폴리스 왕궁: 안쪽 담 + 기둥 문 + 마당 뒤 큰 홀
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb0a488))
		wallLoop(m, 0.25, 0.25, 3.75, 3.75, 0.36, 0.14, MatMud, mud, parSquare, 0.06, 0.28, 0.5, 1.6, 0, RGB{}, 0.6)
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(0.6, 0.6, 0, 3.4, 1.8, 0.14, base, base)
		flatBox(m, 0.65, 0.65, 3.35, 1.75, 0.14, 0.6, MatMud, mud, parNone, 0, RGB{})
		colRow(m, v3(0.9, 1.9, 0.14), v3(3.1, 1.9, 0.14), 6, 0.5, 0.035, colDoric, hexc(0xe8e0cc), hexc(0xe8e0cc))
		m.Begin(2)
		gableP(m, 0.6, 0.6, 3.4, 2.0, 0.74, terraTil, mud, RGB{}, RGB{}, 0.35)
		flagAt(m, 3.5, 3.5, 1.4, pc)
	case BMonastery:
		// 흙 봉분 + 돌 입구 길(드로모스)
		tumulus(m, 1.5, 1.3, 1.3, 1.0, grass, base)
	case BCastle:
		// 오각형 성벽(돌 기초 위 흙벽돌) + 모서리 사각 탑, 원뿔 지붕 없음
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb0a488))
		pent := ringPts(2.0, 2.0, 1.8, 1.8, 5)
		for i := range pent {
			pent[i] = rotZ(pent[i].Sub(v3(2, 2, 0)), -math.Pi/2).Add(v3(2, 2, 0))
		}
		m.Begin(1)
		for i := 0; i < 5; i++ {
			a, b := pent[i], pent[(i+1)%5]
			m.SetMat(MatStone)
			towerWall(m, a, b, 0.6, 0.18, MatMud, mud, parSquare, 0.07, 0.34, 0.85, 0, 0, RGB{})
		}
		for _, p := range pent {
			m.SetMat(MatStone)
			m.Box(p.X-0.2, p.Y-0.2, 0, p.X+0.2, p.Y+0.2, 0.2, base, base)
			flatBox(m, p.X-0.19, p.Y-0.19, p.X+0.19, p.Y+0.19, 0.2, 0.7, MatMud, mud, parSquare, 0.07, RGB{})
		}
		m.Begin(2)
		flatBox(m, 1.5, 1.4, 2.6, 2.3, 0, 0.6, MatMud, mud.Scale(0.95), parSquare, 0.06, RGB{})
		flagAt(m, 2.0, 1.8, 1.6, pc)
	case BTower:
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(0.2, 0.2, 0, 0.8, 0.8, 0.25, base, base)
		flatBox(m, 0.22, 0.22, 0.78, 0.78, 0.25, 0.95, MatMud, mud, parSquare, 0.08, RGB{})
		flagAt(m, 0.5, 0.5, 1.5, pc)
	case BHouse:
		// 외엮기 진흙 오두막 + 이엉(유럽식 창 없음)
		m.Begin(1)
		m.SetMat(MatMud)
		m.Box(0.45, 0.5, 0, 1.55, 1.5, 0.36, hexc(0xb8a080), hexc(0xb8a080))
		door(m, wface{'y', 1.5}, 0.9, 0.18, 0, 0.3)
		m.Begin(2)
		m.SetMat(MatThatch)
		m.Hip(0.45, 0.5, 1.55, 1.5, 0.36, 0.55, 0.12, 0.3, thatch)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa89a80))
		m.Begin(1)
		eaFenceRect(m, 3, 0.15, 0.15, 2.85, 2.85, 0.42, 0.05, 0.6, hexc(0x6a5034), RGB{}, true)
		for _, p := range [][2]float64{{0.5, 0.5}, {1.5, 0.5}, {0.5, 1.6}} {
			m.Begin(1)
			m.SetMat(MatMud)
			m.Box(p[0], p[1], 0, p[0]+0.7, p[1]+0.6, 0.3, hexc(0xb8a080), hexc(0xb8a080))
			m.Begin(2)
			m.SetMat(MatThatch)
			m.Hip(p[0], p[1], p[0]+0.7, p[1]+0.6, 0.3, 0.4, 0.1, 0.3, thatch)
		}
	case BMarket:
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xa89a80))
		for _, p := range [][2]float64{{0.6, 0.6}, {2.0, 0.6}, {0.6, 2.0}, {2.0, 2.0}} {
			tent(m, p[0], p[1], 0.8, 0.6, 0.38, hexc(0xc8b890))
			amphorae(m, p[0]+0.85, p[1]+0.1, 4, hexc(0xb8683a))
		}
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa89a80))
		m.Begin(1)
		m.SetMat(MatMud)
		m.Box(0.4, 0.4, 0, 1.8, 1.2, 0.38, hexc(0xb8a080), hexc(0xb8a080))
		m.Begin(2)
		m.SetMat(MatThatch)
		m.Hip(0.4, 0.4, 1.8, 1.2, 0.38, 0.5, 0.12, 0.4, thatch)
		forge(m, 1.2, 1.8)
	default:
		return false
	}
	return true
}

func saRome(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	trav, brick, til, plas := hexc(0xe6dcc6), hexc(0xa8482e), hexc(0xb9603a), hexc(0xf1e8d6)
	switch k {
	case BTownCenter:
		// 포룸 + 바실리카(긴 홀, 높은 창 줄)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xd0c8b4))
		m.Begin(1)
		m.SetMat(MatBrick)
		m.Box(0.4, 0.4, 0, 3.6, 1.7, 0.6, brick, brick)
		m.Box(0.9, 0.75, 0.6, 3.1, 1.35, 1.0, brick, brick)
		slits(m, wface{'y', 1.35}, 0.95, 3.05, 0.7, 0.2, 8)
		colRow(m, v3(0.5, 1.85, 0), v3(3.5, 1.85, 0), 10, 0.55, 0.04, colCorinth, trav, trav)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.06, pitch: 0.5, roof: til, eave: trav, gable: trav, ridgeH: 0.025}, 0.38, 0.38, 3.62, 1.95, 0.6)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.05, pitch: 0.5, roof: til, eave: trav, gable: trav, ridgeH: 0.025}, 0.9, 0.75, 3.1, 1.35, 1.0)
		m.Begin(1)
		m.SetMat(MatMarble)
		m.Box(1.8, 2.6, 0, 2.2, 3.0, 0.5, trav, trav)
		flagAt(m, 3.7, 3.7, 1.5, pc)
	case BMonastery:
		// 포디움 신전: 높은 기단, 정면 계단만, 깊은 현관, 옆은 반기둥
		m.Begin(1)
		m.SetMat(MatMarble)
		m.Box(0.6, 0.4, 0, 2.4, 2.4, 0.42, trav, trav)
		for i := 0; i < 6; i++ {
			f := float64(i) * 0.07
			m.Box(0.85, 2.4+0.42-f, 0, 2.15, 2.4+0.49-f, 0.42*(1-float64(i)/6), trav.Scale(0.95), trav)
		}
		m.Box(0.7, 0.5, 0.42, 2.3, 1.75, 1.12, plas, plas)
		for _, x := range []float64{0.7, 2.3} {
			for y := 0.65; y < 1.75; y += 0.27 {
				acol(m, x, y, 0.42, 0.68, 0.03, colCorinth, trav, trav)
			}
		}
		colRow(m, v3(0.78, 2.3, 0.42), v3(2.22, 2.3, 0.42), 6, 0.68, 0.035, colCorinth, trav, trav)
		colRow(m, v3(0.78, 1.95, 0.42), v3(2.22, 1.95, 0.42), 2, 0.68, 0.035, colCorinth, trav, trav)
		door(m, wface{'y', 1.75}, 1.5, 0.3, 0.42, 0.5)
		m.Begin(2)
		gableP(m, 0.66, 0.46, 2.34, 2.38, 1.1, til, trav, RGB{}, RGB{}, 0.4)
	case BCastle:
		// 카스트룸: 둥근 모서리 장방형, 흙둑 위 돌벽, 탑 달린 정문, 가운데 프린키피아, 막사 줄
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xa89a80))
		m.Begin(1)
		earthBank(m, roundRect(0.2, 0.3, 3.8, 3.7, 0.45, 5), 0.18, 0.35, hexc(0x8a7a50), true)
		castrumWall(m, 0.3, 0.4, 3.7, 3.6, 0.5, trav, brick)
		for _, y := range []float64{1.0, 1.4, 2.6, 3.0} {
			m.Begin(1)
			flatBox(m, 0.7, y, 1.6, y+0.28, 0, 0.26, MatPlaster, plas, parNone, 0, RGB{})
			m.Begin(2)
			eaRoof(m, &eaRoofP{form: eaGable, o: 0.04, pitch: 0.5, roof: til, eave: plas, gable: plas, ridgeH: 0.015}, 0.7, y, 1.6, y+0.28, 0.26)
		}
		m.Begin(1)
		flatBox(m, 2.1, 1.3, 3.2, 2.5, 0, 0.5, MatPlaster, plas, parNone, 0, RGB{})
		colRow(m, v3(2.2, 2.6, 0), v3(3.1, 2.6, 0), 5, 0.42, 0.03, colDoric, trav, trav)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.08, pitch: 0.45, roof: til, eave: plas, ridgeH: 0.02}, 2.1, 1.3, 3.2, 2.7, 0.5)
		flagAt(m, 2.0, 3.85, 1.5, pc)
	case BTower:
		// 국경 망루: 돌 사각탑 + 위층 나무 회랑 + 기와 모임지붕
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(0.25, 0.25, 0, 0.75, 0.75, 0.9, trav.Scale(0.9), trav)
		slits(m, wface{'y', 0.75}, 0.3, 0.7, 0.5, 0.14, 1)
		m.SetMat(MatPlank)
		m.Box(0.18, 0.18, 0.9, 0.82, 0.82, 0.94, hexc(0x7a5a3a), hexc(0x8a6a48))
		for _, d := range [][2]float64{{0.2, 0.2}, {0.8, 0.2}, {0.8, 0.8}, {0.2, 0.8}} {
			m.Rod(v3(d[0], d[1], 0.94), v3(d[0], d[1], 1.2), 0.015, 0.015, 4, hexc(0x6a4a30))
		}
		m.Box(0.2, 0.79, 0.94, 0.8, 0.81, 1.04, hexc(0x7a5a3a), hexc(0x7a5a3a))
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.08, pitch: 0.7, roof: til, eave: hexc(0x6a4a30), ridgeH: 0.02}, 0.2, 0.2, 0.8, 0.8, 1.2)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BHouse:
		// 인술라: 1층 트인 가게(타베르나), 위로 여러 층, 기와
		m.Begin(1)
		m.SetMat(MatBrick)
		m.Box(0.3, 0.3, 0, 1.7, 1.7, 1.05, brick, brick)
		for _, f := range []wface{{'y', 1.7}, {'x', 1.7}} {
			for _, u := range []float64{0.6, 1.1, 1.45} {
				door(m, f, u, 0.22, 0, 0.26)
				for _, z := range []float64{0.42, 0.72} {
					m.SetMat(MatFlat)
					f.quad(m, darkDoor, u-0.05, z, u+0.05, z+0.13, 0.004)
				}
			}
		}
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.08, pitch: 0.45, roof: til, eave: plas, ridgeH: 0.02}, 0.3, 0.3, 1.7, 1.7, 1.05)
	case BBarracks:
		// 막사 줄(긴 단층 + 기둥 현관)
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb0a488))
		for _, y := range []float64{0.3, 1.2, 2.1} {
			m.Begin(1)
			flatBox(m, 0.3, y, 2.7, y+0.45, 0, 0.32, MatPlaster, plas, parNone, 0, RGB{})
			colRow(m, v3(0.35, y+0.55, 0), v3(2.65, y+0.55, 0), 8, 0.3, 0.02, colPost, hexc(0x8a6a48), RGB{})
			m.Begin(2)
			eaRoof(m, &eaRoofP{form: eaGable, o: 0.04, pitch: 0.5, roof: til, eave: plas, gable: plas, ridgeH: 0.015}, 0.3, y, 2.7, y+0.6, 0.32)
		}
	case BMarket:
		// 포룸 둘레 타베르나 줄(아치 가게 + 기둥 회랑)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xd0c8b4))
		for _, s := range [][5]float64{{0.3, 0.3, 3.7, 0.8, 0}, {0.3, 0.8, 0.8, 3.7, 1}} {
			m.Begin(1)
			flatBox(m, s[0], s[1], s[2], s[3], 0, 0.45, MatBrick, brick, parNone, 0, RGB{})
			f := ternF(s[4] == 0, 1, 0)
			if f == 1 {
				for x := 0.5; x < 3.6; x += 0.4 {
					archDoor(m, wface{'y', s[3]}, x, 0.24, 0.34)
				}
			} else {
				for y := 1.0; y < 3.6; y += 0.4 {
					archDoor(m, wface{'x', s[2]}, y, 0.24, 0.34)
				}
			}
			m.Begin(2)
			eaRoof(m, &eaRoofP{form: eaGable, o: 0.04, pitch: 0.5, roof: til, eave: plas, gable: plas, ridgeH: 0.015}, s[0], s[1], s[2], s[3], 0.45)
		}
		amphorae(m, 2.0, 2.0, 6, hexc(0xb8683a))
	default:
		return false
	}
	return true
}

// archDoor: 반원 아치 문(벽면 f 위 u)
func archDoor(m *Mesh, f wface, u, w, h float64) {
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	f.quad(m, darkDoor, u-w/2, 0, u+w/2, h-w/2, 0.005)
	for i := 0; i < 6; i++ {
		a0 := math.Pi * float64(i) / 6
		a1 := math.Pi * float64(i+1) / 6
		m.Face(darkDoor, f.p(u, h-w/2, 0.005), f.p(u+math.Cos(a0)*w/2, h-w/2+math.Sin(a0)*w/2, 0.005), f.p(u+math.Cos(a1)*w/2, h-w/2+math.Sin(a1)*w/2, 0.005))
	}
}

// roundRect: 모서리 둥근 사각 고리 점
func roundRect(x0, y0, x1, y1, r float64, n int) []V3 {
	var p []V3
	cs := [][3]float64{{x1 - r, y1 - r, 0}, {x0 + r, y1 - r, math.Pi / 2}, {x0 + r, y0 + r, math.Pi}, {x1 - r, y0 + r, 1.5 * math.Pi}}
	for _, c := range cs {
		for i := 0; i <= n; i++ {
			a := c[2] + math.Pi/2*float64(i)/float64(n)
			p = append(p, v3(c[0]+math.Cos(a)*r, c[1]+math.Sin(a)*r, 0))
		}
	}
	return p
}

// castrumWall: 둥근 모서리 성벽 + 앞(+y) 정문 양옆 탑
func castrumWall(m *Mesh, x0, y0, x1, y1, h float64, stone, brick RGB) {
	pts := roundRect(x0, y0, x1, y1, 0.4, 4)
	m.Begin(1)
	for i := 0; i < len(pts); i++ {
		a, b := pts[i], pts[(i+1)%len(pts)]
		mid := lerp3(a, b, 0.5)
		if math.Abs(mid.Y-y1) < 0.01 && math.Abs(mid.X-(x0+x1)/2) < 0.6 {
			// 정문 자리: 가운데를 비운다
			if a.X < (x0+x1)/2-0.3 || b.X < (x0+x1)/2-0.3 {
				l, r := a, b
				if l.X > r.X {
					l, r = r, l
				}
				eaCityWall(m, 1, v3(r.X, y1, 0), v3(math.Max(l.X, (x0+x1)/2+0.25), y1, 0), h, 0.12, stone, stone)
				eaCityWall(m, 1, v3(math.Min(r.X, (x0+x1)/2-0.25), y1, 0), v3(l.X, y1, 0), h, 0.12, stone, stone)
			}
			continue
		}
		eaCityWall(m, 1, a, b, h, 0.12, stone, stone)
	}
	cx := (x0 + x1) / 2
	for _, s := range []float64{-1, 1} {
		m.Begin(2)
		flatBox(m, cx+s*0.38-0.14, y1-0.14, cx+s*0.38+0.14, y1+0.14, 0, h+0.32, MatStone, stone, parSquare, 0.07, RGB{})
	}
	m.Begin(2)
	m.SetMat(MatStone)
	m.Box(cx-0.24, y1-0.1, h-0.05, cx+0.24, y1+0.1, h+0.1, stone, stone)
}

func saMinoa(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	plas, red, black, blue := hexc(0xf0e6d0), hexc(0xa82a1a), hexc(0x2a1a14), hexc(0x2a6aa0)
	switch k {
	case BTownCenter, BCastle:
		// 크노소스형 궁전 블록: 계단식 평지붕, 붉은 기둥 회랑, 지붕 위 성스러운 뿔, 가운데 안뜰
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xd0c4a8))
		m.Begin(1)
		blocks := [][6]float64{{0.3, 0.3, 1.6, 3.7, 0, 0.9}, {1.6, 0.3, 3.7, 1.3, 0, 0.6}, {2.6, 1.3, 3.7, 3.0, 0, 0.75}, {0.3, 0.3, 1.0, 1.6, 0.9, 0.4}}
		if k == BCastle {
			blocks = append(blocks, [6]float64{1.6, 3.0, 3.7, 3.7, 0, 0.45})
		}
		for _, b := range blocks {
			flatBox(m, b[0], b[1], b[2], b[3], b[4], b[5], MatPlaster, plas, parLip, 0.05, RGB{})
			m.SetMat(MatFlat)
			wface{'y', b[3]}.quad(m, blue, b[0], b[4]+b[5]-0.08, b[2], b[4]+b[5]-0.04, 0.004)
			wface{'x', b[2]}.quad(m, red, b[1], b[4]+b[5]-0.08, b[3], b[4]+b[5]-0.04, 0.004)
			hornsRow(m, b[0], b[2], b[3]-0.08, b[4]+b[5]+0.03, plas)
		}
		colRow(m, v3(1.7, 1.42, 0), v3(2.5, 1.42, 0), 4, 0.55, 0.035, colMinoan, red, black)
		colRow(m, v3(1.75, 1.45, 0), v3(1.75, 2.9, 0), 4, 0.55, 0.035, colMinoan, red, black)
		m.Begin(2)
		m.SetMat(MatPlaster)
		m.Box(1.62, 1.32, 0.55, 2.6, 1.52, 0.6, plas, plas)
		if k == BCastle {
			// 넓은 계단
			m.SetMat(MatCut)
			for i := 0; i < 5; i++ {
				m.Box(1.8, 3.7+0.16-float64(i)*0.04, 0, 2.6, 3.86-float64(i)*0.04, 0.09*float64(i+1), plas.Scale(0.95), plas)
			}
		}
		flagAt(m, 0.5, 3.6, 1.6, pc)
	case BMonastery:
		// 3부 성소 정면: 가운데가 높고 날개가 낮으며 뿔을 얹는다
		m.Begin(1)
		for _, b := range [][4]float64{{0.6, 1.1, 1.2, 0.55}, {1.2, 1.0, 1.8, 0.85}, {1.8, 1.1, 2.4, 0.55}} {
			flatBox(m, b[0], b[1], b[2], 2.0, 0, b[3], MatPlaster, plas, parLip, 0.04, RGB{})
			acol(m, (b[0]+b[2])/2, 2.1, 0, b[3]*0.85, 0.035, colMinoan, red, black)
			hornsRow(m, b[0], b[2], 1.95, b[3]+0.03, plas)
		}
		m.Begin(2)
		m.SetMat(MatMetal)
		labrys(m, 1.5, 2.3, 0, 0.6, hexc(0xd8b040))
	case BHouse:
		// 타운 모자이크 집: 2~3층, 위층에만 창, 옥상 작은 방
		m.Begin(1)
		flatBox(m, 0.4, 0.4, 1.6, 1.6, 0, 0.85, MatPlaster, plas, parLip, 0.04, RGB{})
		for _, f := range []wface{{'y', 1.6}, {'x', 1.6}} {
			for _, u := range []float64{0.75, 1.25} {
				m.SetMat(MatFlat)
				f.quad(m, red, u-0.08, 0.55, u+0.08, 0.72, 0.004)
				f.quad(m, darkDoor, u-0.06, 0.57, u+0.06, 0.7, 0.006)
			}
		}
		door(m, wface{'y', 1.6}, 1.0, 0.16, 0, 0.28)
		flatBox(m, 0.5, 0.5, 1.0, 1.0, 0.89, 0.3, MatPlaster, plas, parLip, 0.04, RGB{})
	case BTower:
		m.Begin(1)
		flatBox(m, 0.25, 0.25, 0.75, 0.75, 0, 0.75, MatPlaster, plas, parLip, 0.05, RGB{})
		colRow(m, v3(0.3, 0.8, 0.75), v3(0.7, 0.8, 0.75), 2, 0.3, 0.025, colMinoan, red, black)
		m.Begin(2)
		flatBox(m, 0.22, 0.22, 0.78, 0.85, 1.05, 0.05, MatPlaster, plas, parLip, 0.04, RGB{})
		hornsRow(m, 0.25, 0.75, 0.8, 1.13, plas)
		flagAt(m, 0.5, 0.5, 1.5, pc)
	case BMarket:
		// 궁전 서쪽 포장 마당 + 큰 항아리
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xd0c4a8))
		m.Begin(1)
		flatBox(m, 0.3, 0.3, 3.7, 0.9, 0, 0.5, MatPlaster, plas, parLip, 0.04, RGB{})
		for i := 0; i < 7; i++ {
			pithos(m, 0.6+float64(i)*0.45, 1.4, hexc(0xb07a4a))
		}
		for _, p := range [][2]float64{{1.0, 2.4}, {2.4, 2.4}} {
			tent(m, p[0], p[1], 0.7, 0.6, 0.34, hexc(0xe8dcc0))
		}
	default:
		return false
	}
	return true
}

// hornsRow: 지붕 가장자리를 따라 성스러운 뿔(U자 둘)을 줄지어 얹는다
func hornsRow(m *Mesh, x0, x1, y, z float64, c RGB) {
	old := m.SetMat(MatPlaster)
	defer m.SetMat(old)
	for x := x0 + 0.12; x < x1-0.05; x += 0.22 {
		m.Box(x-0.05, y-0.02, z, x+0.05, y+0.02, z+0.03, c, c)
		m.Rod(v3(x-0.04, y, z+0.03), v3(x-0.055, y, z+0.1), 0.012, 0.006, 4, c)
		m.Rod(v3(x+0.04, y, z+0.03), v3(x+0.055, y, z+0.1), 0.012, 0.006, 4, c)
	}
}

// ---- 이집트 ----
func saEgypt(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	mb, white, sand := hexc(0x8a7458), hexc(0xf0ece0), hexc(0xd8c09a)
	switch k {
	case BCastle:
		// 부헨형: 흙벽돌 성벽 + 바깥 버팀벽 줄 + 반원 보루 + 마른 해자
		m.Begin(0)
		m.SetMat(MatGround)
		m.Box(0.05, 0.05, 0, 3.95, 3.95, 0.01, hexc(0x9a8462), hexc(0x9a8462))
		m.SetMat(MatMud)
		earthBank(m, []V3{v3(0.15, 0.15, 0), v3(0.15, 3.85, 0), v3(3.85, 3.85, 0), v3(3.85, 0.15, 0)}, 0.12, 0.3, mb.Scale(0.9), true)
		wallLoop(m, 0.45, 0.45, 3.55, 3.55, 0.85, 0.26, MatMud, mb, parSquare, 0.08, 0.28, 0.85, 0.42, 1, RGB{}, 0.5)
		// 문 양옆 큰 보루와 정면 탑문형 문
		m.Begin(2)
		for _, s := range []float64{-1, 1} {
			flatBox(m, 2.0+s*0.42-0.2, 3.4, 2.0+s*0.42+0.2, 3.85, 0, 1.05, MatMud, mb, parSquare, 0.08, RGB{})
		}
		m.Begin(1)
		flatBox(m, 1.3, 1.3, 2.7, 2.6, 0, 0.7, MatMud, mb.Mix(white, 0.3), parSquare, 0.06, RGB{})
		flagAt(m, 2.0, 3.8, 1.6, pc)
	case BTower:
		// 미그돌: 기운 벽 + 총안
		m.Begin(1)
		pylon(m, 0.15, 0.15, 0.85, 0.85, 1.15, sand)
		parapet(m, parSquare, v3(0.27, 0.73, 0), v3(0.73, 0.73, 0), 1.28, 0.08, sand, RGB{})
		parapet(m, parSquare, v3(0.73, 0.73, 0), v3(0.73, 0.27, 0), 1.28, 0.08, sand, RGB{})
		slits(m, wface{'y', 0.8}, 0.35, 0.65, 0.5, 0.18, 2)
		flagAt(m, 0.5, 0.5, 1.7, pc)
	case BHouse:
		// 흙벽돌 평지붕 + 옥상 계단 + 흰 칠
		m.Begin(1)
		flatBox(m, 0.35, 0.35, 1.5, 1.65, 0, 0.48, MatMud, white, parLip, 0.05, RGB{})
		door(m, wface{'y', 1.65}, 0.9, 0.18, 0, 0.32)
		m.SetMat(MatMud)
		for i := 0; i < 4; i++ {
			m.Box(1.5, 0.5+float64(i)*0.12, 0, 1.68, 0.62+float64(i)*0.12, 0.12*float64(i+1), white.Scale(0.95), white)
		}
		m.SetMat(MatCloth)
		m.Face(hexc(0xd8c8a0), v3(0.5, 0.5, 0.78), v3(1.0, 0.5, 0.78), v3(1.0, 0.95, 0.72), v3(0.5, 0.95, 0.72))
		for _, p := range [][2]float64{{0.5, 0.95}, {1.0, 0.95}} {
			m.Rod(v3(p[0], p[1], 0.5), v3(p[0], p[1], 0.72), 0.01, 0.01, 3, hexc(0x6a4a2a))
		}
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8a07a))
		m.Begin(1)
		wallLoop(m, 0.2, 0.2, 2.8, 2.8, 0.42, 0.12, MatMud, mb, parSquare, 0.05, 0, 0, 0, 0, RGB{}, 0.6)
		flatBox(m, 0.35, 0.35, 2.65, 1.0, 0, 0.45, MatMud, mb.Mix(white, 0.2), parNone, 0, RGB{})
		for x := 0.6; x < 2.6; x += 0.5 {
			door(m, wface{'y', 1.0}, x, 0.14, 0, 0.3)
		}
	case BMarket:
		// 강가 노점: 물가 + 갈대 차양
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc8b088))
		water(m, v3(0, 3.0, 0), v3(4, 3.0, 0), v3(4, 4, 0), v3(0, 4, 0))
		reed := &eaRoofP{form: eaGable, o: 0.06, pitch: 0.4, roof: hexc(0xb8a060), eave: hexc(0x8a7040), gable: hexc(0xb8a060), mat: MatThatch}
		for _, x := range []float64{0.4, 1.4, 2.4} {
			stall(m, x, 2.1, 0.8, 0.6, reed, hexc(0x6a5030))
			amphorae(m, x+0.1, 1.7, 3, hexc(0xa86a3a))
		}
	case BBlacksmith:
		// 발풀무 두 쌍을 밟는 화덕(레크미레 벽화)
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8a07a))
		m.Begin(1)
		flatBox(m, 0.3, 0.3, 2.2, 1.0, 0, 0.5, MatMud, mb, parLip, 0.04, RGB{})
		m.SetMat(MatCloth)
		for _, x := range []float64{1.0, 1.6} {
			m.Lathe(x, 1.7, 0, 0.08, [][2]float64{{0, 0.1}, {0.6, 0.11}, {1, 0.05}}, 8, hexc(0x8a6a48), true)
			m.Lathe(x+0.24, 1.7, 0, 0.08, [][2]float64{{0, 0.1}, {0.6, 0.11}, {1, 0.05}}, 8, hexc(0x8a6a48), true)
		}
		forge(m, 1.42, 2.25)
	default:
		return false
	}
	return true
}

// ---- 메소포타미아·아나톨리아 ----
func saAssyria(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	mb, gyp, blue, yel, red := hexc(0xc8a878), hexc(0xd0ccbc), hexc(0x2a5aa8), hexc(0xc8a040), hexc(0xa83a2a)
	shield := hexc(0xb88a3a)
	switch k {
	case BTownCenter:
		// 라마수 한 쌍을 세운 아치 궁전 문 + 니치 벽
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc0b090))
		m.Begin(1)
		flatBox(m, 0.4, 0.4, 3.6, 2.6, 0, 0.9, MatMud, mb, parStepped, 0.1, RGB{})
		niches(m, wface{'y', 2.6}, 0.4, 3.6, 0, 0.9, 0.2, mb)
		m.SetMat(MatCut)
		wface{'y', 2.6}.quad(m, gyp, 0.4, 0, 3.6, 0.28, 0.006)
		flatBox(m, 1.4, 2.5, 2.6, 2.95, 0, 1.15, MatMud, mb, parStepped, 0.1, RGB{})
		archDoor(m, wface{'y', 2.95}, 2.0, 0.42, 0.75)
		m.Begin(2)
		for _, x := range []float64{1.5, 2.5} {
			lamassu(m, x, 3.05, gyp)
		}
		flagAt(m, 3.6, 3.6, 1.5, pc)
	case BMonastery:
		// 단마다 색을 칠한 지구라트(흰·검·적·청) + 꼭대기 사당
		ziggurat(m, 1.5, 1.4, 2.5, 2.3, []RGB{hexc(0xe0dccc), hexc(0x4a4440), red.Mix(mb, 0.35), blue.Mix(mb, 0.3)}, 0.33, 0.27, 1, mb)
	case BCastle:
		// 돌 기초 흙벽돌 성벽 + 일정한 돌출 탑 + 흉벽에 방패 줄 + 라마수 문
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb8a888))
		m.Begin(0)
		m.SetMat(MatStone)
		m.Box(0.2, 0.2, 0, 3.8, 3.8, 0.12, hexc(0x9a9080), hexc(0x9a9080))
		wallLoop(m, 0.3, 0.3, 3.7, 3.7, 0.85, 0.24, MatMud, mb, parShields, 0.1, 0.36, 1.08, 0.85, 0, shield, 0.7)
		m.Begin(2)
		for _, x := range []float64{1.62, 2.38} {
			lamassu(m, x, 3.85, gyp)
		}
		m.Begin(1)
		flatBox(m, 1.2, 1.1, 2.8, 2.4, 0, 0.9, MatMud, mb.Scale(1.04), parStepped, 0.1, RGB{})
		flagAt(m, 2.0, 1.75, 1.8, pc)
	case BTower:
		// 돌출 탑: 총안 + 나무 난간 + 둥근 방패 줄(라키시 부조)
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(0.18, 0.18, 0, 0.82, 0.82, 0.12, hexc(0x9a9080), hexc(0x9a9080))
		flatBox(m, 0.2, 0.2, 0.8, 0.8, 0.12, 1.05, MatMud, mb, parShields, 0.1, shield)
		m.SetMat(MatPlank)
		m.Box(0.16, 0.8, 0.95, 0.84, 0.88, 0.99, hexc(0x6a4a2a), hexc(0x7a5a3a))
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BBarracks:
		// 열병장을 둘러싼 병기고
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc0b090))
		m.Begin(1)
		flatBox(m, 0.3, 0.3, 2.7, 0.9, 0, 0.55, MatMud, mb, parStepped, 0.08, RGB{})
		flatBox(m, 0.3, 0.9, 0.9, 2.7, 0, 0.55, MatMud, mb, parStepped, 0.08, RGB{})
		hopliteShields(m, 1.2, 2.5, 2.4, shield)
		_ = yel
	default:
		return false
	}
	return true
}

func saBabylon(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	baked, blue, yel, mud := hexc(0xb88a5a), hexc(0x1f4ea0), hexc(0xc8a040), hexc(0xc8a878)
	switch k {
	case BMonastery:
		// 에테메난키: 높은 다단 지구라트 + 청색 꼭대기 신전
		ziggurat(m, 1.5, 1.35, 2.6, 2.4, []RGB{baked, baked.Scale(1.04), baked, baked.Scale(1.04), baked, baked.Scale(1.04)}, 0.27, 0.2, 1, blue)
	case BCastle:
		// 이중 성벽 + 구운 벽돌 해자 + 청색 유약 성문(노랑 동물 줄)
		moatRing(m, 0.0, 0.0, 4.0, 4.0, 0.18)
		wallLoop(m, 0.25, 0.25, 3.75, 3.75, 0.55, 0.14, MatBrick, baked, parStepped, 0.07, 0.24, 0.68, 0.7, 0, RGB{}, 0.6)
		wallLoop(m, 0.55, 0.55, 3.45, 3.45, 0.85, 0.2, MatBrick, baked, parStepped, 0.08, 0.3, 1.02, 0.7, 0, RGB{}, 0.6)
		ishtarGate(m, 2.0, 3.45, blue, yel)
		flagAt(m, 2.0, 2.0, 1.6, pc)
	case BTower:
		m.Begin(1)
		flatBox(m, 0.2, 0.2, 0.8, 0.8, 0, 1.15, MatBrick, baked, parStepped, 0.1, RGB{})
		m.SetMat(MatTile)
		band(m, blue, 0.2, 0.2, 0.8, 0.8, 0.82, 0.95, 0.004)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BMarket:
		// 강변 선착장
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc0b090))
		water(m, v3(3.0, 0, 0), v3(4, 0, 0), v3(4, 4, 0), v3(3.0, 4, 0))
		m.Begin(1)
		m.SetMat(MatBrick)
		m.Box(2.7, 0.2, 0, 3.0, 3.8, 0.16, baked, baked)
		for _, y := range []float64{0.5, 1.5, 2.5} {
			flatBox(m, 0.5, y, 2.2, y+0.7, 0, 0.42, MatMud, mud, parStepped, 0.06, RGB{})
		}
		amphorae(m, 2.4, 1.0, 6, hexc(0xa86a3a))
	default:
		return false
	}
	return true
}

// ishtarGate: 청색 유약 벽돌 쌍탑 성문(앞 +y)
func ishtarGate(m *Mesh, cx, y float64, blue, yel RGB) {
	m.Begin(2)
	for _, s := range []float64{-1, 1} {
		flatBox(m, cx+s*0.38-0.2, y-0.2, cx+s*0.38+0.2, y+0.25, 0, 1.25, MatTile, blue, parStepped, 0.1, RGB{})
	}
	flatBox(m, cx-0.2, y-0.2, cx+0.2, y+0.2, 0, 1.05, MatTile, blue, parStepped, 0.1, RGB{})
	archDoor(m, wface{'y', y + 0.2}, cx, 0.26, 0.65)
	m.SetMat(MatFlat)
	for _, z := range []float64{0.3, 0.55, 0.8} {
		for _, s := range []float64{-1, 1} {
			for k := 0; k < 3; k++ {
				u := cx + s*0.38 - 0.13 + float64(k)*0.13
				wface{'y', y + 0.25}.quad(m, yel, u-0.04, z, u+0.04, z+0.06, 0.005)
			}
		}
	}
}

func saSumer(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	white, mud, baked, bit := hexc(0xf0ece0), hexc(0xc8a070), hexc(0xb07a50), hexc(0x2a2420)
	_ = bit
	switch k {
	case BTownCenter:
		// 니치·버팀벽 벽면의 흙벽돌 궁전
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc0b090))
		m.Begin(1)
		flatBox(m, 0.5, 0.5, 3.5, 2.6, 0, 0.85, MatMud, mud, parLip, 0.06, RGB{})
		niches(m, wface{'y', 2.6}, 0.5, 3.5, 0, 0.85, 0.16, mud)
		niches(m, wface{'x', 3.5}, 0.5, 2.6, 0, 0.85, 0.16, mud)
		door(m, wface{'y', 2.6}, 2.0, 0.3, 0, 0.55)
		flagAt(m, 3.6, 3.6, 1.4, pc)
	case BMonastery:
		// 우르 지구라트: 3단 + 정면·양옆 세 계단
		ziggurat(m, 1.5, 1.3, 2.6, 2.2, []RGB{baked, mud, white}, 0.42, 0.32, 3, white)
	case BCastle:
		// 흙벽돌 성벽 + 촘촘한 반원 보루
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb8a888))
		wallLoop(m, 0.3, 0.3, 3.7, 3.7, 0.75, 0.24, MatMud, mud, parLip, 0.06, 0.34, 0.85, 0.5, 1, RGB{}, 0.6)
		m.Begin(1)
		flatBox(m, 1.2, 1.2, 2.8, 2.5, 0, 0.75, MatMud, mud.Scale(1.04), parLip, 0.06, RGB{})
		niches(m, wface{'y', 2.5}, 1.2, 2.8, 0, 0.75, 0.16, mud)
		flagAt(m, 2.0, 1.8, 1.6, pc)
	case BTower:
		m.Begin(1)
		m.SetMat(MatMud)
		m.Cylinder(0.5, 0.5, 0, 1.05, 0.32, 14, mud)
		m.Cylinder(0.5, 0.5, 1.05, 0.06, 0.34, 14, mud.Scale(1.05))
		flagAt(m, 0.5, 0.5, 1.5, pc)
	case BBarracks:
		// 갈대 다발 기둥 무디프(아치 볼트 갈대 집)
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xc0b090))
		mudhif(m, 0.4, 0.5, 2.6, 1.5, hexc(0xc8b078))
	default:
		return false
	}
	return true
}

// mudhif: 갈대 다발 아치를 줄지어 세우고 거적을 덮은 긴 집(볼트 축 x)
func mudhif(m *Mesh, x0, y0, x1, y1 float64, c RGB) {
	m.Begin(1)
	old := m.SetMat(MatThatch)
	defer m.SetMat(old)
	cy := (y0 + y1) / 2
	r := (y1 - y0) / 2
	nu, nv := 8, 8
	pt := func(i, j int) V3 {
		x := x0 + (x1-x0)*float64(i)/float64(nu)
		a := math.Pi * float64(j) / float64(nv)
		return v3(x, cy+math.Cos(a)*r, math.Sin(a)*r*1.25)
	}
	for i := 0; i < nu; i++ {
		for j := 0; j < nv; j++ {
			m.Face(c.Scale(1-0.04*float64(i%2)), pt(i, j), pt(i+1, j), pt(i+1, j+1), pt(i, j+1))
		}
	}
	// 끝면 + 다발 기둥
	m.SetMat(MatPlank)
	for j := 0; j < nv; j++ {
		m.Face(c.Scale(0.85), v3(x1, cy, 0), pt(nu, j), pt(nu, j+1))
	}
	for _, y := range []float64{y0 + 0.05, y1 - 0.05} {
		m.Rod(v3(x1+0.05, y, 0), v3(x1+0.05, y, r*1.45), 0.05, 0.02, 6, c.Scale(0.8))
	}
	door(m, wface{'x', x1 + 0.002}, cy, 0.24, 0, r*0.8)
}

func saHittite(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	stone, mb, gab, lime := hexc(0x8a8478), hexc(0xb8946a), hexc(0x3a4a3a), hexc(0xe0dcd0)
	switch k {
	case BTownCenter:
		// 성채 언덕 궁전: 돌 기초 위 흙벽돌 2층
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xa89a80))
		m.Begin(1)
		m.SetMat(MatRock)
		m.Box(0.4, 0.4, 0, 3.6, 2.6, 0.35, stone, stone)
		flatBox(m, 0.5, 0.5, 3.5, 2.5, 0.35, 0.8, MatMud, mb, parSquare, 0.08, RGB{})
		slits(m, wface{'y', 2.5}, 0.6, 3.4, 0.75, 0.16, 8)
		door(m, wface{'y', 2.5}, 2.0, 0.3, 0.35, 0.45)
		flagAt(m, 3.6, 3.6, 1.5, pc)
	case BMonastery:
		// 대신전: 흰 석회암 방들이 안뜰을 두르고 짙은 녹색 반려암 성소
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8ae98))
		m.Begin(1)
		for _, b := range [][4]float64{{0.3, 0.3, 2.7, 0.7}, {0.3, 0.7, 0.7, 2.7}, {2.3, 0.7, 2.7, 2.0}, {0.7, 2.3, 2.3, 2.7}} {
			flatBox(m, b[0], b[1], b[2], b[3], 0, 0.42, MatCut, lime, parLip, 0.04, RGB{})
		}
		flatBox(m, 2.15, 2.0, 2.85, 2.85, 0, 0.7, MatRock, gab, parLip, 0.05, RGB{})
		colRow(m, v3(1.1, 2.25, 0), v3(1.9, 2.25, 0), 3, 0.38, 0.03, colPost, hexc(0x5a3a20), RGB{})
	case BCastle:
		// 회색 거석 아랫벽 + 흙벽돌 윗벽 + 촘촘한 탑 + 포물선 아치 사자문
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xa89a80))
		m.Begin(0)
		earthBank(m, []V3{v3(0.15, 0.15, 0), v3(0.15, 3.85, 0), v3(3.85, 3.85, 0), v3(3.85, 0.15, 0)}, 0.2, 0.4, hexc(0x9a8a6a), true)
		hittiteWall(m, 0.3, 0.3, 3.7, 3.7, stone, mb)
		hittiteGate(m, 2.0, 3.7, stone, mb)
		m.Begin(1)
		m.SetMat(MatRock)
		m.Box(1.2, 1.1, 0, 2.8, 2.4, 0.25, stone, stone)
		flatBox(m, 1.25, 1.15, 2.75, 2.35, 0.25, 0.6, MatMud, mb, parSquare, 0.07, RGB{})
		flagAt(m, 2.0, 1.75, 1.6, pc)
	case BTower:
		m.Begin(1)
		m.SetMat(MatRock)
		m.Box(0.18, 0.18, 0, 0.82, 0.82, 0.38, stone, stone)
		flatBox(m, 0.2, 0.2, 0.8, 0.8, 0.38, 0.85, MatMud, mb, parSquare, 0.1, RGB{})
		slits(m, wface{'y', 0.8}, 0.3, 0.7, 0.8, 0.16, 2)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	default:
		return false
	}
	return true
}

// hittiteWall: 돌 기초 + 흙벽돌 벽 + 촘촘한 네모 탑(바깥 +y 가운데 문 자리 비움)
func hittiteWall(m *Mesh, x0, y0, x1, y1 float64, stone, mb RGB) {
	m.Begin(1)
	pts := []V3{v3(x0, y0, 0), v3(x0, y1, 0), v3(x1, y1, 0), v3(x1, y0, 0)}
	for i := 0; i < 4; i++ {
		a, b := pts[i], pts[(i+1)%4]
		segs := [][2]V3{{a, b}}
		if i == 1 {
			mid := lerp3(a, b, 0.5)
			segs = [][2]V3{{a, mid.Sub(v3(0.45, 0, 0))}, {mid.Add(v3(0.45, 0, 0)), b}}
		}
		for _, s := range segs {
			m.SetMat(MatRock)
			towerWall(m, s[0], s[1], 0.3, 0.26, MatRock, stone, parNone, 0, 0, 0, 0, 0, RGB{})
			p0 := len(m.Parts)
			towerWall(m, s[0], s[1], 0.5, 0.22, MatMud, mb, parSquare, 0.08, 0.3, 0.75, 0.55, 0, RGB{})
			liftParts(m, p0, 0, 0, 0.3)
		}
	}
}

// hittiteGate: 두 탑 사이 내쌓기 포물선 아치 문 + 탑 바깥 사자
func hittiteGate(m *Mesh, cx, y float64, stone, mb RGB) {
	m.Begin(2)
	for _, s := range []float64{-1, 1} {
		m.SetMat(MatRock)
		m.Box(cx+s*0.6-0.22, y-0.25, 0, cx+s*0.6+0.22, y+0.25, 0.4, stone, stone)
		flatBox(m, cx+s*0.6-0.21, y-0.24, cx+s*0.6+0.21, y+0.24, 0.4, 0.75, MatMud, mb, parSquare, 0.09, RGB{})
		lion(m, cx+s*0.4, y+0.33, 0, stone.Scale(1.05))
	}
	m.SetMat(MatRock)
	m.Box(cx-0.4, y-0.2, 0, cx+0.4, y+0.2, 0.75, stone, stone)
	m.SetMat(MatFlat)
	f := wface{'y', y + 0.2}
	var poly []V3
	for i := 0; i <= 10; i++ {
		t := -1 + 2*float64(i)/10
		poly = append(poly, f.p(cx+t*0.2, 0.62*(1-t*t), 0.005))
	}
	m.Face(darkDoor, poly...)
}

// ---- 페르시아 둘 ----
func saAchaemenid(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	lime, black, glaze, gold := hexc(0xa8a294), hexc(0x3a3a3a), hexc(0x5aa08a), hexc(0xc8a040)
	switch k {
	case BCastle:
		// 높은 돌 테라스 + 쌍 계단 + 만국의 문(라마수) + 기둥 홀
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.2, 0.2, 0, 3.8, 3.2, 0.5, lime, lime.Scale(1.05))
		for _, s := range []float64{-1, 1} {
			for i := 0; i < 5; i++ {
				f := float64(i) / 5
				x := 2.0 + s*(0.45+f*0.6)
				m.Box(x-0.18, 3.2, f*0.5, x+0.18, 3.75-f*0.5, (f+0.2)*0.5, lime.Scale(0.95), lime)
			}
		}
		m.SetMat(MatFlat)
		for u := 0.3; u < 3.7; u += 0.18 {
			wface{'y', 3.2}.quad(m, lime.Scale(0.78), u, 0.12, u+0.08, 0.38, 0.004)
		}
		m.Begin(2)
		flatBox(m, 1.6, 2.4, 2.4, 3.0, 0.5, 0.85, MatCut, lime, parStepped, 0.08, RGB{})
		archDoor(m, wface{'y', 3.0}, 2.0, 0.3, 1.0)
		for _, x := range []float64{1.72, 2.28} {
			p := len(m.Parts)
			lamassu(m, x, 3.08, lime.Scale(1.1))
			liftParts(m, p, 0, 0, 0.45)
		}
		for x := 0.6; x < 3.5; x += 0.5 {
			for y := 0.6; y < 2.2; y += 0.5 {
				acol(m, x, y, 0.5, 0.95, 0.03, colPersian, lime, black)
			}
		}
		m.SetMat(MatPlank)
		m.Box(0.4, 0.4, 1.45, 3.6, 2.2, 1.52, hexc(0x6a4a2a), hexc(0x7a5a3a))
		_ = glaze
		flagAt(m, 3.6, 0.4, 1.8, pc)
	case BTower:
		// 검은 돌 테를 두른 사각 돌탑(젠단)
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.22, 0.22, 0, 0.78, 0.78, 1.25, hexc(0xe0d8c8), hexc(0xe0d8c8))
		m.SetMat(MatFlat)
		for _, z := range []float64{0.3, 0.75} {
			for _, f := range []wface{{'y', 0.78}, {'x', 0.78}} {
				f.quad(m, black, 0.35, z, 0.65, z+0.26, 0.004)
				f.quad(m, darkDoor, 0.4, z+0.04, 0.6, z+0.22, 0.006)
			}
		}
		m.SetMat(MatCut)
		m.Box(0.2, 0.2, 1.25, 0.8, 0.8, 1.32, black, black)
		_ = gold
		flagAt(m, 0.5, 0.5, 1.6, pc)
	default:
		return false
	}
	return true
}

func saMedia(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	mb, wood := hexc(0xc4a47a), hexc(0x6a4a2a)
	rings := []RGB{hexc(0xf0ece0), hexc(0x2a2420), hexc(0x6a2a6a), hexc(0x2a5aa8), hexc(0xd8802a), hexc(0xc0c4c8), hexc(0xd8b040)}
	switch k {
	case BTownCenter:
		// 흙벽돌 벽 + 나무 기둥 홀(고딘 테페)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb8a888))
		m.Begin(1)
		flatBox(m, 0.4, 0.4, 3.6, 2.6, 0, 0.75, MatMud, mb, parLip, 0.06, RGB{})
		colRow(m, v3(0.6, 2.8, 0), v3(3.4, 2.8, 0), 8, 0.68, 0.035, colPost, wood, RGB{})
		m.SetMat(MatPlank)
		m.Box(0.4, 2.6, 0.68, 3.6, 2.9, 0.75, wood, wood.Scale(1.1))
		door(m, wface{'y', 2.6}, 2.0, 0.3, 0, 0.5)
		flagAt(m, 3.6, 3.6, 1.4, pc)
	case BMonastery:
		// 누시잔 중앙 신전: 바위 위 탑형 흙벽돌 건물, 좁은 창과 화살 구멍 니치
		m.Begin(1)
		m.SetMat(MatRock)
		m.Lathe(1.5, 1.5, 0, 0.45, [][2]float64{{0, 1.3}, {0.6, 1.0}, {1, 0.8}}, 9, hexc(0x9a9080), true)
		flatBox(m, 1.0, 1.0, 2.0, 2.0, 0.45, 1.1, MatMud, mb, parSquare, 0.08, RGB{})
		for _, f := range []wface{{'y', 2.0}, {'x', 2.0}} {
			slits(m, f, 1.1, 1.9, 0.75, 0.42, 4)
		}
	case BCastle:
		// 엑바타나: 7겹 동심 성벽, 흉벽 색이 바깥부터 흰·검·자주·청·주황·은·금, 안쪽일수록 높다
		pave(m, 0.05, 0.05, 3.95, 3.95, hexc(0xa89a80))
		for i, c := range rings {
			f := 0.12 + float64(i)*0.24
			h := 0.28 + float64(i)*0.13
			m.Begin(1 + i/3)
			pts := []V3{v3(f, f, 0), v3(f, 4-f, 0), v3(4-f, 4-f, 0), v3(4-f, f, 0)}
			for j := 0; j < 4; j++ {
				a, b := pts[j], pts[(j+1)%4]
				if j == 1 {
					mid := lerp3(a, b, 0.5)
					towerWall(m, a, mid.Sub(v3(0.14, 0, 0)), h, 0.1, MatMud, mb, parNone, 0, 0, 0, 0, 0, RGB{})
					towerWall(m, mid.Add(v3(0.14, 0, 0)), b, h, 0.1, MatMud, mb, parNone, 0, 0, 0, 0, 0, RGB{})
					parapet(m, parSquare, a.Add(v3(0, 0.05, 0)), mid.Add(v3(-0.14, 0.05, 0)), h, 0.06, c, RGB{})
					parapet(m, parSquare, mid.Add(v3(0.14, 0.05, 0)), b.Add(v3(0, 0.05, 0)), h, 0.06, c, RGB{})
					continue
				}
				towerWall(m, a, b, h, 0.1, MatMud, mb, parNone, 0, 0, 0, 0, 0, RGB{})
				d := b.Sub(a).Norm()
				o := v3(-d.Y, d.X, 0).Mul(0.05)
				parapet(m, parSquare, a.Add(o), b.Add(o), h, 0.06, c, RGB{})
			}
		}
		flagAt(m, 2.0, 2.0, 1.9, pc)
	case BTower:
		// 버팀벽 박은 흙벽돌 탑 + 화살 구멍
		m.Begin(1)
		flatBox(m, 0.25, 0.25, 0.75, 0.75, 0, 1.1, MatMud, mb, parSquare, 0.09, RGB{})
		m.SetMat(MatMud)
		for _, u := range []float64{0.32, 0.68} {
			m.Box(u-0.04, 0.75, 0, u+0.04, 0.82, 1.0, mb.Scale(0.95), mb)
			m.Box(0.75, u-0.04, 0, 0.82, u+0.04, 1.0, mb.Scale(0.95), mb)
		}
		slits(m, wface{'y', 0.75}, 0.38, 0.62, 0.55, 0.2, 2)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BBarracks:
		// 누시잔 '요새': 2층 창고·거처 + 화살 구멍
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb8a888))
		m.Begin(1)
		flatBox(m, 0.4, 0.4, 2.6, 1.5, 0, 0.95, MatMud, mb, parSquare, 0.08, RGB{})
		slits(m, wface{'y', 1.5}, 0.5, 2.5, 0.55, 0.22, 8)
	default:
		return false
	}
	return true
}

// ---- 레반트 ----
func saCarthage(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	stucco, sand, red := hexc(0xf0ece0), hexc(0xd8c8a4), hexc(0xb0503a)
	switch k {
	case BTownCenter:
		// 비르사 언덕 위 관청과 신전
		m.Begin(0)
		m.SetMat(MatGround)
		m.Lathe(2.0, 2.0, 0, 0.3, [][2]float64{{0, 1.9}, {1, 1.6}}, 14, hexc(0x9a9070), true)
		p0 := len(m.Parts)
		m.Begin(1)
		flatBox(m, 0.6, 0.6, 3.0, 2.2, 0, 0.8, MatPlaster, stucco, parLip, 0.06, RGB{})
		door(m, wface{'y', 2.2}, 1.8, 0.3, 0, 0.5)
		templeInAntis(m, 2.6, 2.4, 3.5, 3.4, 0.5, sand, stucco, hexc(0xb4583a))
		liftParts(m, p0, 0, 0, 0.3)
		flagAt(m, 3.7, 3.7, 1.5, pc)
	case BMonastery:
		// 토펫: 지붕 없는 구역에 석회암 비석(타니트 표지) 줄
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb0a488))
		m.Begin(1)
		eaFenceRect(m, 1, 0.2, 0.2, 2.8, 2.8, 0.26, 0.08, 0.5, sand, sand, true)
		m.SetMat(MatCut)
		for i := 0; i < 6; i++ {
			for j := 0; j < 5; j++ {
				x, y := 0.5+float64(i)*0.36, 0.5+float64(j)*0.42+0.08*float64(i%2)
				h := 0.16 + 0.06*math.Sin(float64(i*3+j))
				m.Box(x-0.04, y-0.02, 0, x+0.04, y+0.02, h, sand, sand)
				m.Pyramid(x-0.04, y-0.02, x+0.04, y+0.02, h, 0.04, sand.Scale(1.05))
			}
		}
	case BCastle:
		// 육지 쪽 3중 성벽(벽 속 아래층 아치: 코끼리 우리) + 탑
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xb0a488))
		for i, y := range []float64{3.75, 3.35, 2.95} {
			m.Begin(1 + i)
			h := 0.55 + 0.15*float64(i)
			towerWall(m, v3(3.8, y, 0), v3(0.2, y, 0), h, 0.22, MatPlaster, ternRGB(i == 2, stucco, sand), parSquare, 0.08, 0.34, h+0.3, 1.2, 0, RGB{})
			if i == 2 {
				for x := 0.45; x < 3.6; x += 0.4 {
					archDoor(m, wface{'y', y + 0.11}, x, 0.24, 0.32)
				}
			}
		}
		m.Begin(1)
		flatBox(m, 0.8, 0.6, 3.2, 2.5, 0, 0.8, MatPlaster, stucco, parLip, 0.06, RGB{})
		flagAt(m, 2.0, 1.5, 1.7, pc)
	case BHouse:
		// 안뜰 집 + 욕실(붉은 테라코타 바닥)
		m.Begin(0)
		m.SetMat(MatCut)
		m.Box(0.6, 0.6, 0, 1.4, 1.4, 0.012, red, red)
		m.Begin(1)
		for _, b := range [][4]float64{{0.3, 0.3, 1.7, 0.6}, {0.3, 0.6, 0.6, 1.7}, {1.4, 0.6, 1.7, 1.7}, {0.6, 1.55, 1.4, 1.7}} {
			flatBox(m, b[0], b[1], b[2], b[3], 0, 0.62, MatPlaster, stucco, parLip, 0.04, RGB{})
		}
		door(m, wface{'y', 1.7}, 1.0, 0.16, 0, 0.36)
		m.SetMat(MatCut)
		m.Box(0.7, 0.7, 0, 1.0, 1.0, 0.1, red, red.Scale(1.1))
	case BBarracks:
		// 성벽 속 아치 기마 훈련장 줄(코끼리)
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb0a488))
		m.Begin(1)
		flatBox(m, 0.3, 0.3, 2.7, 1.2, 0, 0.75, MatPlaster, sand, parSquare, 0.07, RGB{})
		for x := 0.55; x < 2.6; x += 0.5 {
			archDoor(m, wface{'y', 1.2}, x, 0.32, 0.55)
		}
	case BMarket:
		// 원형 군항 코톤: 둥근 물 + 둘레 배 창고 + 가운데 섬
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc0b498))
		water(m, ringPts(2.0, 2.0, 1.45, 1.45, 20)...)
		m.Begin(1)
		m.SetMat(MatPlaster)
		m.Cylinder(2.0, 2.0, 0, 0.12, 0.42, 16, stucco)
		flatBox(m, 1.75, 1.75, 2.25, 2.25, 0.12, 0.42, MatPlaster, stucco, parLip, 0.04, RGB{})
		for i := 0; i < 10; i++ {
			a := float64(i)/10*2*math.Pi + 0.3
			x, y := 2.0+math.Cos(a)*1.6, 2.0+math.Sin(a)*1.6
			m.Begin(1)
			m.SetMat(MatPlaster)
			m.Box(x-0.14, y-0.14, 0, x+0.14, y+0.14, 0.3, sand, sand)
		}
	default:
		return false
	}
	return true
}

func saPhoenicia(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	sand, cedar, purple := hexc(0xd8c8a4), hexc(0x7a4a2a), hexc(0x6a1a5a)
	switch k {
	case BTownCenter:
		// 4~5층 평지붕 건물(스트라본)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc0b498))
		m.Begin(1)
		for i, b := range [][5]float64{{0.4, 0.4, 2.0, 2.2, 1.6}, {2.0, 0.4, 3.4, 1.6, 1.25}, {0.4, 2.2, 1.6, 3.4, 1.0}} {
			flatBox(m, b[0], b[1], b[2], b[3], 0, b[4], MatPlaster, sand.Scale(1-0.03*float64(i)), parLip, 0.05, RGB{})
			for z := 0.3; z < b[4]-0.2; z += 0.3 {
				slits(m, wface{'y', b[3]}, b[0]+0.1, b[2]-0.1, z, 0.12, int((b[2]-b[0])/0.25))
				slits(m, wface{'x', b[2]}, b[1]+0.1, b[3]-0.1, z, 0.12, int((b[3]-b[1])/0.25))
			}
		}
		flagAt(m, 3.7, 3.7, 1.5, pc)
	case BCastle:
		// 바다에서 바로 솟는 섬 도시의 높은 돌벽
		water(m, v3(0, 0, 0), v3(4, 0, 0), v3(4, 4, 0), v3(0, 4, 0))
		m.Begin(0)
		m.SetMat(MatRock)
		m.Box(0.4, 0.4, 0, 3.6, 3.6, 0.12, hexc(0x9a9080), hexc(0x9a9080))
		wallLoop(m, 0.5, 0.5, 3.5, 3.5, 1.05, 0.22, MatCut, sand, parSquare, 0.09, 0.32, 1.3, 1.0, 0, RGB{}, 0)
		m.Begin(1)
		flatBox(m, 1.2, 1.2, 2.6, 2.4, 0, 1.2, MatPlaster, sand.Scale(1.04), parLip, 0.05, RGB{})
		flagAt(m, 1.9, 1.8, 1.8, pc)
	case BTower:
		m.Begin(1)
		flatBox(m, 0.22, 0.22, 0.78, 0.78, 0, 1.2, MatCut, sand, parSquare, 0.09, RGB{})
		water(m, v3(0.6, 0.6, 0), v3(1, 0.6, 0), v3(1, 1, 0), v3(0.6, 1, 0))
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BHouse:
		// 층이 많은 좁은 집
		m.Begin(1)
		flatBox(m, 0.55, 0.45, 1.45, 1.55, 0, 1.25, MatPlaster, sand, parLip, 0.05, RGB{})
		for z := 0.35; z < 1.1; z += 0.3 {
			slits(m, wface{'y', 1.55}, 0.6, 1.4, z, 0.12, 3)
		}
		door(m, wface{'y', 1.55}, 1.0, 0.16, 0, 0.26)
	case BMarket:
		// 항구 선착장 + 자주 염료 통
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xc0b498))
		water(m, v3(0, 2.9, 0), v3(4, 2.9, 0), v3(4, 4, 0), v3(0, 4, 0))
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(0.2, 2.6, 0, 3.8, 2.9, 0.08, cedar, cedar)
		for _, x := range []float64{0.6, 1.2, 1.8} {
			m.SetMat(MatCut)
			m.Cylinder(x, 1.4, 0, 0.18, 0.2, 12, sand)
			m.SetMat(MatFlat)
			m.Cylinder(x, 1.4, 0.18, 0.005, 0.17, 12, purple)
		}
		amphorae(m, 2.6, 1.0, 6, hexc(0xa86a3a))
	case BBlacksmith:
		// 유리·자주 공방: 둥근 가마 + 작업장
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb0a488))
		m.Begin(1)
		flatBox(m, 0.3, 0.3, 1.8, 1.1, 0, 0.55, MatPlaster, sand, parLip, 0.04, RGB{})
		m.SetMat(MatMud)
		m.Lathe(2.2, 1.8, 0, 0.45, [][2]float64{{0, 0.3}, {0.6, 0.28}, {1, 0.08}}, 12, hexc(0x9a7a5a), true)
		m.Glow(hexc(0xff8a2a), v3(2.5, 1.72, 0.05), v3(2.5, 1.88, 0.05), v3(2.5, 1.8, 0.2))
	default:
		return false
	}
	return true
}

func saPalmyra(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	lime, light, gold := hexc(0xe0c49a), hexc(0xece4d0), hexc(0xc8902a)
	switch k {
	case BTownCenter, BMarket:
		// 아고라·대열주 거리: 기둥 회랑 + 테트라필론
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xd0c0a0))
		if k == BTownCenter {
			peristyleCourt(m, 0.3, 0.3, 3.0, 3.0, 0.5, colCorinth, light, lime.Scale(0.9), hexc(0xd8c8a8))
		} else {
			colRow(m, v3(0.3, 1.6, 0), v3(3.7, 1.6, 0), 12, 0.6, 0.035, colCorinth, light, light)
			colRow(m, v3(0.3, 2.4, 0), v3(3.7, 2.4, 0), 12, 0.6, 0.035, colCorinth, light, light)
			for _, y := range []float64{1.6, 2.4} {
				m.SetMat(MatMarble)
				m.Box(0.25, y-0.05, 0.6, 3.75, y+0.05, 0.66, light, light)
			}
			for _, y := range []float64{0.5, 3.0} {
				m.Begin(1)
				flatBox(m, 0.4, y, 3.6, y+0.6, 0, 0.42, MatCut, lime, parLip, 0.04, RGB{})
			}
		}
		// 테트라필론
		m.Begin(2)
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.SetMat(MatCut)
			m.Box(3.3+d[0]*0.25-0.1, 3.3+d[1]*0.25-0.1, 0, 3.3+d[0]*0.25+0.1, 3.3+d[1]*0.25+0.1, 0.12, lime, lime)
			colRow(m, v3(3.3+d[0]*0.25, 3.3+d[1]*0.25, 0.12), v3(3.3+d[0]*0.25, 3.3+d[1]*0.25, 0.12), 1, 0.6, 0.04, colCorinth, light, light)
		}
		if k == BTownCenter {
			flagAt(m, 3.7, 0.4, 1.4, pc)
		}
	case BMonastery:
		// 벨 신전: 평지붕 + 계단 흉벽 + 긴 옆면 입구 + 둘레 기둥
		m.Begin(1)
		z := steps(m, 0.3, 0.5, 2.7, 2.5, 2, 0.05, 0.04, lime)
		flatBox(m, 0.7, 0.9, 2.3, 2.1, z, 0.65, MatCut, lime, parStepped, 0.1, RGB{})
		colRow(m, v3(0.45, 2.35, z), v3(2.55, 2.35, z), 8, 0.62, 0.035, colCorinth, light, gold)
		colRow(m, v3(2.55, 0.65, z), v3(2.55, 2.35, z), 6, 0.62, 0.035, colCorinth, light, gold)
		door(m, wface{'y', 2.1}, 1.2, 0.3, z, 0.45)
		m.Begin(2)
		m.SetMat(MatCut)
		m.Box(0.4, 0.6, z+0.62, 2.6, 2.4, z+0.67, light, light)
	case BCastle:
		// 회랑 경내 담장이 성채(높은 담 + 모서리 탑)
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xc8b898))
		wallLoop(m, 0.25, 0.25, 3.75, 3.75, 0.75, 0.2, MatCut, lime, parStepped, 0.09, 0.36, 0.95, 1.7, 0, RGB{}, 0.7)
		colRow(m, v3(0.6, 3.4, 0), v3(3.4, 3.4, 0), 10, 0.5, 0.03, colCorinth, light, light)
		m.Begin(1)
		flatBox(m, 1.3, 1.1, 2.7, 2.3, 0, 0.75, MatCut, lime, parStepped, 0.09, RGB{})
		flagAt(m, 3.5, 0.5, 1.6, pc)
	case BTower:
		// 탑무덤 꼴: 사각 4층, 위로 조금 좁아짐
		m.Begin(1)
		m.SetMat(MatCut)
		for i := 0; i < 4; i++ {
			f := float64(i) * 0.025
			m.Box(0.2+f, 0.2+f, float64(i)*0.36, 0.8-f, 0.8-f, float64(i+1)*0.36, lime, lime)
			m.Box(0.18+f, 0.18+f, float64(i+1)*0.36-0.03, 0.82-f, 0.82-f, float64(i+1)*0.36, light, light)
		}
		m.SetMat(MatFlat)
		wface{'y', 0.8}.quad(m, light, 0.4, 0.75, 0.6, 1.0, 0.004)
		door(m, wface{'y', 0.8}, 0.5, 0.14, 0, 0.3)
		flagAt(m, 0.5, 0.5, 1.8, pc)
	default:
		return false
	}
	return true
}

// ---- 동선·푸루·고조선·상·야마토 ----
func saLacViet(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	earth, wood, thatch, bronze := hexc(0x8a6a44), hexc(0x6a4a2a), hexc(0x8a7a4a), hexc(0xb08a3a)
	switch k {
	case BTownCenter, BMonastery:
		// 높은 기둥 위 집, 양끝이 배처럼 휜 큰 지붕, 박공 끝 새머리, 창 없음
		x0, y0, x1, y1 := 0.5, 0.8, 3.3, 2.6
		if k == BMonastery {
			x0, y0, x1, y1 = 0.4, 0.6, 2.4, 2.0
		}
		stiltBoatHouse(m, x0, y0, x1, y1, wood, thatch)
		if k == BMonastery {
			bronzeDrum(m, 2.5, 2.5, 0, 0.22, 0.25, bronze)
		} else {
			flagAt(m, 3.7, 3.7, 1.4, pc)
		}
	case BCastle:
		// 꼬로아: 나선처럼 겹친 흙 둑 + 해자 + 나무 망루
		pave(m, 0.05, 0.05, 3.95, 3.95, hexc(0x8a8a5a))
		var outer []V3
		for i := 0; i <= 30; i++ {
			a := float64(i) / 30 * 2.1 * math.Pi
			r := 1.85 - 0.5*float64(i)/30
			outer = append(outer, v3(2+math.Cos(a)*r, 2+math.Sin(a)*r, 0))
		}
		water(m, ringPts(2, 2, 1.95, 1.95, 22)...)
		m.Begin(0)
		m.SetMat(MatGround)
		m.Cylinder(2, 2, 0, 0.013, 1.72, 22, hexc(0x8a8a5a))
		m.Begin(1)
		earthBank(m, outer, 0.42, 0.34, earth, false)
		earthBank(m, ringPts(2, 2, 0.8, 0.75, 16), 0.5, 0.3, earth, true)
		for _, p := range [][2]float64{{0.6, 2.0}, {3.4, 2.0}, {2.0, 3.4}} {
			p0 := len(m.Parts)
			woodTower(m, p[0], p[1], 0.14, 0.6, wood, thatch)
			liftParts(m, p0, 0, 0, 0.35)
		}
		flagAt(m, 2.0, 2.0, 1.5, pc)
	case BTower:
		woodTower(m, 0.5, 0.5, 0.24, 1.15, wood, thatch)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	default:
		return false
	}
	return true
}

// stiltBoatHouse: 기둥 위 마루 + 배 모양 안장 지붕(양끝 솟음) + 새머리 박공
func stiltBoatHouse(m *Mesh, x0, y0, x1, y1 float64, wood, thatch RGB) {
	m.Begin(1)
	m.SetMat(MatPlank)
	for x := x0 + 0.1; x < x1; x += 0.45 {
		for _, y := range []float64{y0 + 0.1, y1 - 0.1} {
			m.Rod(v3(x-0.05, y, 0), v3(x, y, 0.45), 0.035, 0.035, 6, wood)
		}
	}
	m.Box(x0, y0, 0.43, x1, y1, 0.5, wood.Scale(0.9), wood)
	m.Box(x0+0.15, y0+0.15, 0.5, x1-0.15, y1-0.15, 0.78, wood.Scale(1.1), wood.Scale(1.1))
	m.Begin(2)
	m.SetMat(MatThatch)
	h := (y1 - y0) * 0.55
	saddleRoof(m, x0+0.05, y0, x1-0.05, y1, 0.78, h, 0.14, -0.7, thatch, wood)
	// 박공 끝 새머리
	m.SetMat(MatPlank)
	cy := (y0 + y1) / 2
	for _, s := range []float64{-1, 1} {
		x := ternF(s > 0, x1+0.05, x0-0.05)
		p := v3(x, cy, 0.78+h*1.55)
		m.Rod(p, p.Add(v3(s*0.12, 0, 0.12)), 0.02, 0.015, 5, wood.Scale(0.8))
		m.Sphere(p.X+s*0.14, p.Y, p.Z+0.15, 0.035, 5, wood.Scale(0.8))
		m.Rod(v3(p.X+s*0.16, p.Y, p.Z+0.15), v3(p.X+s*0.24, p.Y, p.Z+0.13), 0.012, 0.004, 4, wood.Scale(0.7))
	}
}

func saPuru(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	wood, thatch, clay, brick := hexc(0x6a4024), hexc(0x8a6a44), hexc(0xc8a078), hexc(0xa8603a)
	switch k {
	case BTownCenter:
		// 나무 기둥 큰 홀 + 이엉
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xb0a080))
		m.Begin(1)
		m.SetMat(MatMud)
		m.Box(0.5, 0.6, 0, 3.5, 2.6, 0.12, clay, clay)
		for x := 0.65; x < 3.5; x += 0.45 {
			for _, y := range []float64{0.75, 2.45} {
				acol(m, x, y, 0.12, 0.62, 0.035, colPost, wood, RGB{})
			}
		}
		m.SetMat(MatMud)
		m.Box(0.8, 0.9, 0.12, 3.2, 2.3, 0.62, clay, clay)
		door(m, wface{'y', 2.3}, 2.0, 0.3, 0.12, 0.4)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.2, pitch: 0.75, sag: 0.35, roof: thatch, eave: wood, ridgeH: 0.04, mat: MatThatch}, 0.6, 0.7, 3.4, 2.5, 0.74)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BMonastery:
		// 신전 없음: 매 모양 벽돌 불 제단 + 기둥 넷 이엉 차양(야즈냐샬라)
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xb0a080))
		m.Begin(1)
		m.SetMat(MatBrick)
		// 매: 몸 + 두 날개 + 꼬리(다섯 겹 벽돌)
		for i := 0; i < 5; i++ {
			z := float64(i) * 0.04
			m.Box(1.35, 0.8, z, 1.65, 2.2, z+0.04, brick, brick.Scale(1.05))
			m.Box(0.55, 1.2, z, 2.45, 1.6, z+0.04, brick, brick.Scale(1.05))
			m.Box(1.25, 2.2, z, 1.75, 2.45, z+0.04, brick, brick.Scale(1.05))
		}
		m.Glow(hexc(0xff8a20), v3(1.42, 1.5, 0.2), v3(1.58, 1.5, 0.2), v3(1.5, 1.5, 0.36))
		for _, p := range [][2]float64{{0.4, 0.5}, {2.6, 0.5}, {0.4, 2.6}, {2.6, 2.6}} {
			acol(m, p[0], p[1], 0, 0.85, 0.035, colPost, wood, RGB{})
		}
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.12, pitch: 0.55, sag: 0.3, roof: thatch, eave: wood, ridgeH: 0.03, mat: MatThatch}, 0.4, 0.5, 2.6, 2.6, 0.85)
	case BCastle:
		// 화살 구멍 낸 나무 목책 + 앞 해자 + 촘촘한 나무 탑
		moatRing(m, 0.0, 0.0, 4.0, 4.0, 0.22)
		pave(m, 0.22, 0.22, 3.78, 3.78, hexc(0xa89a78))
		m.Begin(1)
		eaFenceRect(m, 3, 0.35, 0.35, 3.65, 3.65, 0.65, 0.06, 0.6, wood, RGB{}, false)
		for _, p := range [][2]float64{{0.35, 0.35}, {3.65, 0.35}, {0.35, 3.65}, {3.65, 3.65}, {2.0, 0.35}, {0.35, 2.0}, {3.65, 2.0}, {1.55, 3.65}, {2.45, 3.65}} {
			woodTower(m, p[0], p[1], 0.13, 0.8, wood, thatch)
		}
		m.Begin(1)
		m.SetMat(MatMud)
		m.Box(1.2, 1.2, 0, 2.8, 2.4, 0.55, clay, clay)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.16, pitch: 0.7, sag: 0.3, roof: thatch, eave: wood, ridgeH: 0.03, mat: MatThatch}, 1.2, 1.2, 2.8, 2.4, 0.55)
		flagAt(m, 2.0, 3.7, 1.5, pc)
	case BTower:
		woodTower(m, 0.5, 0.5, 0.25, 1.15, wood, thatch)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	case BHouse:
		// 대나무 서까래·이엉·옆기둥을 밧줄로 묶은 집(둥근 이엉 지붕)
		m.Begin(1)
		m.SetMat(MatMud)
		m.Box(0.5, 0.55, 0, 1.5, 1.45, 0.34, clay, clay)
		door(m, wface{'y', 1.45}, 1.0, 0.18, 0, 0.28)
		for _, p := range [][2]float64{{0.5, 1.45}, {1.5, 1.45}, {1.5, 0.55}} {
			acol(m, p[0], p[1], 0, 0.36, 0.02, colPost, hexc(0x9a8a50), RGB{})
		}
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.12, pitch: 0.9, sag: -0.3, roof: thatch, eave: wood, gable: clay, ridgeH: 0.03, mat: MatThatch}, 0.5, 0.55, 1.5, 1.45, 0.34)
	default:
		return false
	}
	return true
}

func saChoson(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	thatch, wood, rock, earth := hexc(0xa88a4a), hexc(0x6a4a2a), hexc(0x8a8478), hexc(0x8a6a44)
	switch k {
	case BTownCenter:
		// 큰 장방형 움집: 긴 초가 지붕이 땅까지
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xa89a78))
		m.Begin(1)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.05, pitch: 0.95, sag: 0.15, roof: thatch, eave: wood, ridgeH: 0.04, mat: MatThatch}, 0.6, 0.9, 3.4, 2.7, 0.02)
		m.SetMat(MatFlat)
		m.Face(darkDoor, v3(3.2, 1.65, 0), v3(3.2, 1.95, 0), v3(2.95, 1.95, 0.4), v3(2.95, 1.65, 0.4))
		flagAt(m, 3.7, 3.7, 1.3, pc)
	case BMonastery:
		// 탁자식 고인돌
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa8a080))
		dolmen(m, 1.5, 1.5, 1.6, rock)
	case BCastle:
		// 환호(도랑) + 목책 마을
		water(m, ringPts(2, 2, 1.9, 1.9, 22)...)
		m.Begin(0)
		m.SetMat(MatGround)
		m.Cylinder(2, 2, 0, 0.013, 1.65, 22, hexc(0x9a8a62))
		m.Begin(1)
		pts := ringPts(2, 2, 1.55, 1.55, 18)
		for i := 0; i < len(pts); i++ {
			if i == 4 {
				continue // 문
			}
			eaFence(m, 3, pts[i], pts[(i+1)%len(pts)], 0.55, 0.05, wood, RGB{})
		}
		for _, p := range [][2]float64{{1.4, 1.3}, {2.5, 1.5}, {1.6, 2.5}} {
			m.Begin(1)
			eaRoof(m, &eaRoofP{form: eaHip, o: 0.04, pitch: 0.9, sag: 0.1, roof: thatch, eave: wood, ridgeH: 0.03, mat: MatThatch}, p[0]-0.35, p[1]-0.25, p[0]+0.35, p[1]+0.25, 0.02)
		}
		woodTower(m, 3.1, 3.1, 0.14, 0.75, wood, thatch)
		flagAt(m, 2.0, 2.0, 1.4, pc)
	case BTower:
		woodTower(m, 0.5, 0.5, 0.24, 1.05, wood, thatch)
		flagAt(m, 0.5, 0.5, 1.5, pc)
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa89a78))
		m.Begin(1)
		eaFenceRect(m, 3, 0.2, 0.2, 2.8, 2.8, 0.5, 0.05, 0.6, wood, RGB{}, true)
		for _, p := range [][2]float64{{0.9, 0.9}, {1.9, 1.0}, {1.0, 1.9}} {
			eaRoof(m, &eaRoofP{form: eaHip, o: 0.04, pitch: 0.9, sag: 0.1, roof: thatch, eave: wood, ridgeH: 0.03, mat: MatThatch}, p[0]-0.35, p[1]-0.25, p[0]+0.35, p[1]+0.25, 0.02)
		}
		_ = earth
	default:
		return false
	}
	return true
}

func saShang(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	earth, thatch, black, red := hexc(0xb89a6a), hexc(0xa88a4a), hexc(0x1e1a18), hexc(0xa82a1a)
	switch k {
	case BTownCenter:
		// 판축 기단 + 초가 우진각 겹지붕 회당(四阿重屋)
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xa89a78))
		m.Begin(1)
		earthTerrace(m, 0.4, 0.6, 3.6, 2.8, 0.32, earth)
		for x := 0.6; x < 3.5; x += 0.4 {
			for _, y := range []float64{0.8, 2.6} {
				acol(m, x, y, 0.32, 0.55, 0.035, colPost, black, RGB{})
			}
		}
		m.SetMat(MatMud)
		m.Box(0.75, 0.95, 0.32, 3.25, 2.45, 0.87, earth.Scale(1.05), earth)
		door(m, wface{'y', 2.45}, 2.0, 0.3, 0.32, 0.42)
		m.Begin(2)
		lower := &eaRoofP{form: eaHip, o: 0.22, pitch: 0.45, sag: 0.15, roof: thatch, eave: black, ridgeH: 0.02, mat: MatThatch}
		lt := eaRoof(m, lower, 0.55, 0.75, 3.45, 2.65, 0.87)
		m.Begin(3)
		m.SetMat(MatMud)
		m.Box(1.0, 1.15, 0.87+lt*0.5, 3.0, 2.25, 0.87+lt*0.5+0.25, earth, earth)
		m.Begin(4)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.18, pitch: 0.8, sag: 0.15, roof: thatch, eave: red, ridgeH: 0.03, mat: MatThatch}, 1.0, 1.15, 3.0, 2.25, 0.87+lt*0.5+0.25)
		flagAt(m, 3.7, 3.7, 1.5, pc)
	case BCastle:
		// 판축 토성(돌 성 아님) + 안 기단 회당
		pave(m, 0.1, 0.1, 3.9, 3.9, hexc(0xa89a78))
		wallRing(m, 2, 0.35, 0.35, 3.65, 3.65, 0.75, 0.42, earth, RGB{}, 0.8)
		m.Begin(1)
		earthTerrace(m, 1.1, 1.0, 2.9, 2.5, 0.25, earth)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaHip, o: 0.16, pitch: 0.75, sag: 0.15, roof: thatch, eave: black, ridgeH: 0.03, mat: MatThatch}, 1.2, 1.1, 2.8, 2.4, 0.62)
		m.Begin(1)
		for x := 1.3; x < 2.8; x += 0.35 {
			acol(m, x, 2.35, 0.25, 0.37, 0.03, colPost, black, RGB{})
		}
		flagAt(m, 2.0, 3.7, 1.5, pc)
	case BTower:
		// 판축 대 위 나무 망루
		m.Begin(1)
		earthTerrace(m, 0.12, 0.12, 0.88, 0.88, 0.4, earth)
		p0 := len(m.Parts)
		woodTower(m, 0.5, 0.5, 0.22, 0.7, hexc(0x5a3a22), thatch)
		liftParts(m, p0, 0, 0, 0.4)
		flagAt(m, 0.5, 0.5, 1.6, pc)
	default:
		return false
	}
	return true
}

func saYamato(m *Mesh, k BKind, st *ArtStyle, pc RGB) bool {
	thatch, wood, stone, terra, grass := hexc(0xa88a4a), hexc(0x7a5a3a), hexc(0x9a9488), hexc(0xb86a3a), hexc(0x6a8a4a)
	switch k {
	case BTownCenter:
		// 팔작 초가 높은 마루 큰 집 + 가쓰오기
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xa89a78))
		raisedHall(m, 0.7, 0.9, 3.1, 2.5, 0.42, 0.55, eaHipGable, thatch, wood, 5)
		flagAt(m, 3.7, 3.7, 1.4, pc)
	case BMonastery:
		// 열쇠 구멍 고분 + 하니와 줄
		pave(m, 0.05, 0.05, 2.95, 2.95, hexc(0x8a8a5a))
		kofun(m, 1.5, 1.45, 1.5, grass, terra)
	case BCastle:
		// 호족 거관: 네모 터 + 안쪽 돌쌓기 해자 + 2~3겹 목책 + 튀어나온 대
		moatRing(m, 0.0, 0.0, 4.0, 4.0, 0.36)
		m.Begin(0)
		m.SetMat(MatStone)
		for _, s := range [][4]float64{{0.36, 0.36, 3.64, 0.42}, {0.36, 3.58, 3.64, 3.64}, {0.36, 0.36, 0.42, 3.64}, {3.58, 0.36, 3.64, 3.64}} {
			m.Box(s[0], s[1], 0, s[2], s[3], 0.1, stone, stone)
		}
		pave(m, 0.42, 0.42, 3.58, 3.58, hexc(0xa89a78))
		m.Begin(1)
		eaFenceRect(m, 3, 0.5, 0.5, 3.5, 3.5, 0.5, 0.05, 0.5, wood, RGB{}, false)
		eaFenceRect(m, 3, 0.8, 0.8, 3.2, 3.2, 0.42, 0.05, 0.5, wood, RGB{}, false)
		m.Begin(1)
		m.SetMat(MatGround)
		m.Box(3.5, 1.6, 0, 3.95, 2.4, 0.18, hexc(0x8a7a5a), hexc(0x8a8a5a))
		raisedHall(m, 1.3, 1.3, 2.7, 2.4, 0.34, 0.42, eaHipGable, thatch, wood, 3)
		woodTower(m, 3.7, 2.0, 0.14, 0.75, wood, thatch)
		flagAt(m, 2.0, 3.6, 1.4, pc)
	case BTower:
		woodTower(m, 0.5, 0.5, 0.24, 1.1, wood, thatch)
		flagAt(m, 0.5, 0.5, 1.5, pc)
	case BMarket:
		// 높은 마루 창고 줄
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xa89a78))
		for _, x := range []float64{0.4, 1.6, 2.8} {
			for _, y := range []float64{0.5, 2.2} {
				raisedHall(m, x, y, x+0.8, y+0.8, 0.36, 0.34, eaGable, thatch, wood, 0)
			}
		}
	default:
		return false
	}
	return true
}

// raisedHall: 기둥 위 높은 마루 + 판벽 + 초가 지붕(용마루에 가쓰오기 n개)
func raisedHall(m *Mesh, x0, y0, x1, y1, fz, h float64, form int, thatch, wood RGB, katsuo int) {
	m.Begin(1)
	m.SetMat(MatPlank)
	for x := x0; x <= x1+1e-6; x += (x1 - x0) / 3 {
		for _, y := range []float64{y0, y1} {
			m.Rod(v3(x, y, 0), v3(x, y, fz), 0.035, 0.035, 6, wood)
		}
	}
	m.Box(x0-0.08, y0-0.08, fz, x1+0.08, y1+0.08, fz+0.04, wood.Scale(0.9), wood)
	m.Box(x0+0.04, y0+0.04, fz+0.04, x1-0.04, y1-0.04, fz+h, wood.Scale(1.1), wood)
	door(m, wface{'y', y1 - 0.04}, (x0+x1)/2, 0.2, fz+0.04, h*0.7)
	m.Begin(2)
	rp := &eaRoofP{form: form, o: 0.18, pitch: 1.1, sag: 0.1, gableV: 0.5, roof: thatch, eave: wood, gable: wood.Scale(1.1), ridgeH: 0.06, mat: MatThatch, hips: true}
	rh := eaRoof(m, rp, x0, y0, x1, y1, fz+h)
	if katsuo > 0 {
		m.Begin(3)
		m.SetMat(MatBark)
		alongX := x1-x0 >= y1-y0
		top := fz + h + rh - 0.01
		for i := 0; i < katsuo; i++ {
			t := (float64(i) + 0.5) / float64(katsuo)
			if alongX {
				x := x0 + 0.2 + (x1-x0-0.4)*t
				m.Rod(v3(x, (y0+y1)/2-0.07, top), v3(x, (y0+y1)/2+0.07, top), 0.025, 0.025, 6, wood.Scale(0.85))
			} else {
				y := y0 + 0.2 + (y1-y0-0.4)*t
				m.Rod(v3((x0+x1)/2-0.07, y, top), v3((x0+x1)/2+0.07, y, top), 0.025, 0.025, 6, wood.Scale(0.85))
			}
		}
	}
}

var ancBuilders = map[string]ancFn{
	"athens": saAthens, "lakedaimon": saSparta, "makedon": saMacedon, "hellas": saMycenae,
	"thracia": saThrace, "roma": saRome, "knossos": saMinoa, "kemet": saEgypt,
	"ashur": saAssyria, "babylon": saBabylon, "sumer": saSumer, "hatti": saHittite,
	"achaemenid": saAchaemenid, "AncPersians": saMedia,
	"carthage": saCarthage, "phoenicia": saPhoenicia, "palmyra": saPalmyra,
	"aulac": saLacViet, "paurava": saPuru, "gojoseon": saChoson, "yinshang": saShang, "yamato_court": saYamato,
}

// ancHall: 고대 권역 재료로 지은 집채 하나(선착장 창고 등). ancFallback의 body와 같은 재료 규칙
func ancHall(m *Mesh, st *ArtStyle, x0, y0, x1, y1, h float64) {
	class := 0
	switch st.Key {
	case "hellenic", "roman", "thrace":
		class = 1
	case "eastasia_anc", "yamato", "dongson", "india_anc":
		class = 2
	}
	par := map[string]int{"mesopotamia": parStepped, "persia_anc": parStepped, "anatolia_anc": parSquare, "levant_anc": parLip, "egypt": parLip, "minoan": parLip}[st.Key]
	wall := st.Wall
	m.Begin(1)
	switch class {
	case 0:
		flatBox(m, x0, y0, x1, y1, 0, h, MatMud, wall.Mix(mudBrick, 0.3), par, 0.07, RGB{})
	case 1:
		flatBox(m, x0, y0, x1, y1, 0, h, MatPlaster, wall, parNone, 0, RGB{})
	default:
		m.SetMat(MatMud)
		m.Box(x0, y0, 0, x1, y1, h, wall, wall)
	}
	door(m, wface{'x', x1}, (y0+y1)/2, 0.18, 0, h*0.62)
	m.Begin(2)
	switch class {
	case 1:
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.06, pitch: 0.45, roof: st.Roof, eave: st.Wall.Scale(0.9), gable: st.Wall, ridgeH: 0.02}, x0, y0, x1, y1, h)
	case 2:
		eaRoof(m, &eaRoofP{form: eaGable, o: 0.12, pitch: 0.85, sag: 0.25, roof: st.Roof, eave: st.Wood, gable: st.Wall, ridgeH: 0.035, mat: MatThatch}, x0, y0, x1, y1, h)
	}
}

// ancFallback: 문명별 견본이 없는 일상 건물(집·막사·시장·대장간)을 권역 재료로 짓는다.
// 평지붕 흙벽돌(이집트·메소포타미아·아나톨리아·페르시아·레반트·미노아), 기와 박공(헬라스·로마), 초가·나무(고대 동아시아·동선·인도)
func ancFallback(m *Mesh, k BKind, st *ArtStyle, civ *CivData, pc RGB) bool {
	if !archV2 || !isAncientArt(st) && st.Key != "roman" {
		return false
	}
	class := 0 // 평지붕
	switch st.Key {
	case "hellenic", "roman", "thrace":
		class = 1
	case "eastasia_anc", "yamato", "dongson", "india_anc":
		class = 2
	}
	par := map[string]int{"mesopotamia": parStepped, "persia_anc": parStepped, "anatolia_anc": parSquare, "levant_anc": parLip, "egypt": parLip, "minoan": parLip}[st.Key]
	wall := st.Wall
	if class == 0 {
		wall = st.Wall.Mix(mudBrick, 0.3)
	}
	awn := st.Accent.Mix(hexc(0xf0ece0), 0.45)
	if class == 2 {
		awn = st.Roof
	}
	thatch := &eaRoofP{form: eaGable, o: 0.12, pitch: 0.85, sag: 0.25, roof: st.Roof, eave: st.Wood, gable: st.Wall, ridgeH: 0.035, mat: MatThatch}
	tile := &eaRoofP{form: eaGable, o: 0.06, pitch: 0.45, roof: st.Roof, eave: st.Wall.Scale(0.9), gable: st.Wall, ridgeH: 0.02}
	body := func(x0, y0, x1, y1, h float64, doors int, frontY bool) {
		m.Begin(1)
		switch class {
		case 0:
			flatBox(m, x0, y0, x1, y1, 0, h, MatMud, wall, par, 0.07, RGB{})
		case 1:
			flatBox(m, x0, y0, x1, y1, 0, h, MatPlaster, wall, parNone, 0, RGB{})
		case 2:
			m.SetMat(MatMud)
			m.Box(x0, y0, 0, x1, y1, h, wall, wall)
		}
		f := wface{'y', y1}
		u0, u1 := x0, x1
		if !frontY {
			f, u0, u1 = wface{'x', x1}, y0, y1
		}
		for i := 0; i < doors; i++ {
			door(m, f, u0+(u1-u0)*(float64(i)+0.5)/float64(doors), 0.18, 0, h*0.62)
		}
		m.Begin(2)
		switch class {
		case 1:
			eaRoof(m, tile, x0, y0, x1, y1, h)
		case 2:
			eaRoof(m, thatch, x0, y0, x1, y1, h)
		}
	}
	switch k {
	case BHouse:
		if class == 1 {
			return false // 안뜰 집(지금 모형)이 맞다
		}
		body(0.4, 0.4, 1.6, 1.6, ternF(class == 2, 0.36, 0.5), 1, true)
		if class == 0 {
			m.SetMat(MatMud)
			for i := 0; i < 3; i++ {
				m.Box(1.6, 0.6+float64(i)*0.12, 0, 1.75, 0.72+float64(i)*0.12, 0.16*float64(i+1), wall.Scale(0.95), wall)
			}
		}
	case BBarracks:
		pave(m, 0.15, 0.15, 2.85, 2.85, st.Wall.Mix(hexc(0xa89a78), 0.6))
		m.Begin(1)
		switch class {
		case 2:
			eaFenceRect(m, 3, 0.15, 0.15, 2.85, 2.85, 0.45, 0.05, 0.6, st.Wood, RGB{}, true)
		default:
			wallLoop(m, 0.15, 0.15, 2.85, 2.85, 0.34, 0.1, ternMat(class == 0, MatMud, MatStone), wall, ternI(class == 0, par, parLip), 0.05, 0, 0, 0, 0, RGB{}, 0.6)
		}
		body(0.35, 0.35, 2.65, 1.05, 0.5, 4, true)
		hitchRail(m, 0.5, 2.1, 1.0, st.Wood)
		m.Begin(1)
		m.SetMat(MatPlank)
		for i := 0; i < 5; i++ {
			x := 1.9 + float64(i)*0.1
			m.Rod(v3(x, 2.2, 0), v3(x+0.02, 2.25, 0.72), 0.01, 0.006, 3, st.Wood)
		}
		flagAt(m, 2.7, 2.7, 1.1, pc)
	case BMarket:
		pave(m, 0.15, 0.15, 3.85, 3.85, st.Wall.Mix(hexc(0xb0a488), 0.6))
		body(0.3, 0.3, 3.7, 0.95, 0.5, 5, true)
		rp := &eaRoofP{form: eaGable, o: 0.05, pitch: 0.4, roof: awn, eave: awn.Scale(0.8), gable: awn, mat: ternMat(class == 2, MatThatch, MatCloth)}
		for _, x := range []float64{0.5, 1.6, 2.7} {
			stall(m, x, 2.0, 0.75, 0.6, rp, st.Wood)
		}
		amphorae(m, 1.6, 3.1, 6, st.Roof.Mix(hexc(0xa86a3a), 0.6))
	case BBlacksmith:
		pave(m, 0.15, 0.15, 2.85, 2.85, st.Wall.Mix(hexc(0xa89a80), 0.6))
		body(0.3, 0.3, 2.1, 1.15, 0.5, 2, true)
		forge(m, 1.3, 1.9)
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Lathe(2.3, 2.3, 0, 0.14, [][2]float64{{0, 0.1}, {1, 0.11}}, 10, st.Wood, true)
	case BArchery:
		// 활터: 낮은 집과 과녁 셋
		pave(m, 0.15, 0.15, 2.85, 2.85, st.Wall.Mix(hexc(0xa89a78), 0.6))
		body(0.3, 0.3, 1.6, 1.3, 0.48, 1, true)
		for _, y := range []float64{0.6, 1.4, 2.2} {
			target(m, 2.45, y, 0.26)
		}
		flagAt(m, 0.4, 2.6, 1.0, pc)
	case BStable:
		// 긴 기마 훈련장(칸막이 문)과 말 매는 가로대, 건초
		pave(m, 0.15, 0.15, 2.85, 2.85, hexc(0xa89a7a))
		body(0.25, 0.25, 2.75, 1.1, 0.42, 5, true)
		hitchRail(m, 0.5, 1.9, 1.8, st.Wood)
		m.Begin(1)
		m.SetMat(MatThatch)
		for _, p := range [][2]float64{{0.5, 2.5}, {0.85, 2.55}} {
			m.Box(p[0], p[1], 0, p[0]+0.28, p[1]+0.22, 0.2, hexc(0xc8a860), hexc(0xd8b870))
		}
	case BUniversity:
		// 배움터: 헬라스·로마는 주랑(스토아), 그 밖은 안뜰을 둔 평지붕 서고·초가 강당
		pave(m, 0.15, 0.15, 2.85, 2.85, st.Wall.Mix(hexc(0xb8b0a0), 0.5))
		if class == 1 {
			stoa(m, 0.3, 0.3, 2.7, 1.3, 0.62, colDoric, marble, st.Wall, st.Roof, false)
			m.Begin(1)
			m.SetMat(MatMarble)
			m.Box(1.1, 1.8, 0, 1.9, 2.6, 0.06, marble, marble)
			m.Lathe(1.5, 2.2, 0.06, 0.4, [][2]float64{{0, 0.06}, {0.6, 0.05}, {1, 0.07}}, 10, marble, true) // 해시계 기둥
		} else {
			body(0.3, 0.3, 2.6, 1.15, 0.55, 3, true)
			body(1.8, 1.4, 2.6, 2.6, 0.45, 1, false)
			m.Begin(1)
			m.SetMat(MatMud)
			for i := 0; i < 4; i++ {
				m.Box(0.5+float64(i)*0.25, 1.6, 0, 0.68+float64(i)*0.25, 1.75, 0.12, hexc(0xb89a6a), hexc(0xc8aa7a)) // 점토판 더미
			}
		}
	case BSiege:
		// 공성 작업장: 큰 열린 헛간, 목재 더미, 만들다 만 틀
		pave(m, 0.15, 0.15, 3.85, 3.85, hexc(0xa89a7a))
		m.Begin(1)
		m.SetMat(MatPlank)
		for _, p := range [][2]float64{{0.3, 0.3}, {3.2, 0.3}, {0.3, 1.9}, {3.2, 1.9}, {1.75, 1.9}, {1.75, 0.3}} {
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 0.75), 0.03, 0.028, 6, st.Wood)
		}
		m.Begin(2)
		switch class {
		case 1:
			eaRoof(m, tile, 0.3, 0.3, 3.2, 1.9, 0.75)
		case 2:
			eaRoof(m, thatch, 0.3, 0.3, 3.2, 1.9, 0.75)
		default:
			m.SetMat(MatPlank)
			m.Box(0.25, 0.25, 0.75, 3.25, 1.95, 0.8, st.Wood, st.Wood.Scale(1.1))
		}
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Rod(v3(2.6, 2.9, 0), v3(2.6, 2.9, 1.1), 0.05, 0.04, 6, st.Wood)
		m.Rod(v3(2.6, 2.9, 1.05), v3(1.9, 3.2, 0.7), 0.035, 0.03, 5, st.Wood)
		for i := 0; i < 4; i++ {
			y := 2.4 + float64(i)*0.13
			m.Rod(v3(0.5, y, 0.07), v3(1.7, y, 0.07), 0.06, 0.06, 6, st.Wood.Scale(0.9))
		}
		flagAt(m, 3.5, 3.5, 1.2, pc)
	case BLumber, BMining:
		// 기둥만 선 헛간(권역 지붕)과 통나무·광석 더미
		m.Begin(1)
		m.SetMat(MatPlank)
		for _, p := range [][2]float64{{0.3, 0.3}, {1.4, 0.3}, {0.3, 1.15}, {1.4, 1.15}} {
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 0.5), 0.028, 0.026, 6, st.Wood)
		}
		m.Begin(2)
		switch class {
		case 1:
			eaRoof(m, tile, 0.3, 0.3, 1.4, 1.15, 0.5)
		case 2:
			eaRoof(m, thatch, 0.3, 0.3, 1.4, 1.15, 0.5)
		default:
			m.SetMat(MatPlank)
			m.Box(0.25, 0.25, 0.5, 1.45, 1.2, 0.55, st.Wood, awn.Mix(hexc(0xb89a5a), 0.7))
		}
		if k == BLumber {
			logPile(m, st, 0.5, 1.35)
		} else {
			orePile(m, 0.5, 1.4, hexc(0xd8b040))
			orePile(m, 1.2, 1.45, hexc(0x9a9a9a))
		}
	case BMill:
		// 고대에는 풍차가 없다: 맷돌 헛간과 곡식 독
		body(0.3, 0.3, 1.45, 1.2, 0.42, 1, true)
		m.Begin(1)
		m.SetMat(MatStone)
		m.Cylinder(1.72, 0.9, 0, 0.1, 0.2, 10, hexc(0x9a948a))
		m.Cylinder(1.72, 0.9, 0.1, 0.06, 0.16, 10, hexc(0xa8a298))
		m.SetMat(MatMud)
		for _, p := range [][2]float64{{0.55, 1.65}, {0.85, 1.72}, {1.15, 1.65}} {
			m.Lathe(p[0], p[1], 0, 0.28, [][2]float64{{0, 0.07}, {0.55, 0.12}, {0.9, 0.08}, {1, 0.09}}, 10, st.Roof.Mix(hexc(0xa86a3a), 0.6), true)
		}
	default:
		return false
	}
	return true
}
