package main

import "math"

// 견본 부품(아메리카·스텝·중동·아프리카·남/동남아): 돔·미너렛·이완·기운 벽·지그재그 성벽·
// 사다리꼴 문·천막 수레·쿠르간 석상·둥근 보히오·레웨 기둥·작은 돔 바둑판·겹지붕.

// domeP: 드럼 위 돔. kind 0 반구, 1 뾰족(이란·인도), 2 양파, 3 납작(비잔틴·튀르크 납 돔)
func domeP(m *Mesh, cx, cy, z, r, drum float64, kind int, c, drumC RGB, ribs bool) float64 {
	old := m.SetMat(MatPlaster)
	defer m.SetMat(old)
	if drum > 0 {
		m.Cylinder(cx, cy, z, drum, r*1.02, 14, drumC)
		z += drum
	}
	m.SetMat(MatTile)
	var prof [][2]float64
	h := r
	switch kind {
	case 0:
		prof = [][2]float64{{0, r}, {0.35, r * 0.94}, {0.6, r * 0.8}, {0.82, r * 0.55}, {0.95, r * 0.28}, {1, 0.001}}
	case 1:
		h = r * 1.35
		prof = [][2]float64{{0, r}, {0.3, r * 0.98}, {0.55, r * 0.82}, {0.78, r * 0.5}, {0.92, r * 0.2}, {1, 0.001}}
	case 2:
		h = r * 1.6
		prof = [][2]float64{{0, r * 0.85}, {0.2, r * 1.1}, {0.42, r * 1.05}, {0.65, r * 0.6}, {0.85, r * 0.2}, {1, 0.001}}
	case 3:
		h = r * 0.55
		prof = [][2]float64{{0, r}, {0.4, r * 0.88}, {0.75, r * 0.55}, {1, 0.001}}
	}
	m.Lathe(cx, cy, z, h, prof, 16, c, false)
	if ribs {
		for i := 0; i < 12; i++ {
			a := float64(i) / 12 * 2 * math.Pi
			var pts []V3
			for _, p := range prof {
				pts = append(pts, v3(cx+math.Cos(a)*p[1]*1.01, cy+math.Sin(a)*p[1]*1.01, z+p[0]*h))
			}
			for k := 0; k+1 < len(pts); k++ {
				m.Rod(pts[k], pts[k+1], 0.006, 0.006, 3, c.Scale(0.7))
			}
		}
	}
	m.SetMat(MatMetal)
	m.Rod(v3(cx, cy, z+h), v3(cx, cy, z+h+r*0.35), 0.008, 0.005, 4, hexc(0xc8a040))
	return z + h + r*0.35
}

// minaretRound: 원통 미너렛(발코니 n단, 꼭지 kind: 0 원뿔, 1 작은 돔, 2 연필 원뿔 길게)
func minaretRound(m *Mesh, x, y, h, r float64, n, cap int, c, capC RGB, fluted bool) float64 {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	m.Prism(x, y, 0, h*0.08, r*1.3, 8, c.Scale(0.95))
	seg := (h * 0.92) / float64(n+1)
	z := h * 0.08
	for i := 0; i <= n; i++ {
		f := 1 - 0.08*float64(i)
		nn := ternI(fluted, 16, 12)
		m.Frustum(x, y, z, seg, r*f, r*f*0.93, nn, c)
		z += seg
		if i < n {
			m.Cylinder(x, y, z-0.02, 0.04, r*f*1.45, 12, c.Scale(1.1))
		}
	}
	switch cap {
	case 0:
		m.SetMat(MatTile)
		m.Cone(x, y, z, r*2.2, r*0.95, 12, capC)
		z += r * 2.2
	case 1:
		z = domeP(m, x, y, z, r*0.9, 0, 0, capC, c, false)
	case 2:
		m.SetMat(MatMetal)
		m.Cone(x, y, z, r*4.5, r*1.0, 12, capC)
		z += r * 4.5
	}
	return z
}

// minaretSquare: 네모 미너렛(마그레브): 몸 + 꼭대기 작은 탑 + 금속 구슬
func minaretSquare(m *Mesh, x, y, h, w float64, c, trim RGB) float64 {
	old := m.SetMat(MatMud)
	defer m.SetMat(old)
	m.Box(x-w, y-w, 0, x+w, y+w, h, c, c)
	m.SetMat(MatFlat)
	for _, z := range []float64{h * 0.35, h * 0.6, h * 0.82} {
		for _, f := range []wface{{'y', y + w}, {'x', x + w}} {
			f.quad(m, trim, ternF(f.axis == 'y', x, y)-w*0.5, z, ternF(f.axis == 'y', x, y)+w*0.5, z+h*0.1, 0.004)
		}
	}
	m.SetMat(MatMud)
	parapet(m, parSquare, v3(x-w, y+w, 0), v3(x+w, y+w, 0), h, w*0.5, c, RGB{})
	parapet(m, parSquare, v3(x+w, y+w, 0), v3(x+w, y-w, 0), h, w*0.5, c, RGB{})
	m.Box(x-w*0.45, y-w*0.45, h, x+w*0.45, y+w*0.45, h+w*1.1, c, c)
	m.SetMat(MatTile)
	m.Pyramid(x-w*0.5, y-w*0.5, x+w*0.5, y+w*0.5, h+w*1.1, w*0.6, trim)
	m.SetMat(MatMetal)
	top := h + w*1.7
	for i := 0; i < 3; i++ {
		m.Sphere(x, y, top+0.03+float64(i)*0.05, 0.025-0.005*float64(i), 6, hexc(0xd8b040))
	}
	return top + 0.18
}

// minaret3: 궁정 낙타 창병 3단 미너렛(네모 → 팔각 → 원통, 꼭대기 맙카라)
func minaret3(m *Mesh, x, y, h, w float64, c RGB) float64 {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	m.Box(x-w, y-w, 0, x+w, y+w, h*0.42, c, c)
	m.Cylinder(x, y, h*0.42, 0.03, w*1.35, 8, c.Scale(1.1))
	m.Prism(x, y, h*0.45, h*0.28, w*0.95, 8, c)
	m.Cylinder(x, y, h*0.73, 0.03, w*1.2, 12, c.Scale(1.1))
	m.Cylinder(x, y, h*0.76, h*0.16, w*0.6, 12, c)
	m.Lathe(x, y, h*0.92, h*0.12, [][2]float64{{0, w * 0.55}, {0.4, w * 0.62}, {0.8, w * 0.3}, {1, 0.001}}, 12, c.Scale(1.05), false)
	return h * 1.04
}

// pointedArch: 벽면 f의 뾰족 아치 구멍(색 c)
func pointedArch(m *Mesh, f wface, u, z0, w, h float64, c RGB) {
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	zs := z0 + h - w*0.9
	f.quad(m, c, u-w/2, z0, u+w/2, zs, 0.005)
	m.Face(c, f.p(u-w/2, zs, 0.005), f.p(u+w/2, zs, 0.005), f.p(u+w*0.3, zs+w*0.55, 0.005), f.p(u, z0+h, 0.005), f.p(u-w*0.3, zs+w*0.55, 0.005))
}

// pishtaq: 사각 틀 안의 깊은 뾰족 아치(이완 정문)
func pishtaq(m *Mesh, f wface, u, w, h float64, frame, inner RGB) {
	old := m.SetMat(MatTile)
	defer m.SetMat(old)
	f.box(m, u-w/2, 0, u+w/2, h, 0, 0.06, frame, frame)
	f2 := wface{f.axis, f.at + 0.06}
	pointedArch(m, f2, u, 0, w*0.64, h*0.82, inner)
}

// batterBox: 아래가 넓고 위로 좁아지는 기운 벽 상자(투글루크·카스바)
func batterBox(m *Mesh, x0, y0, x1, y1, z0, h, in float64, c RGB) {
	defer m.primBegin().primEnd()
	b := []V3{v3(x0, y0, z0), v3(x1, y0, z0), v3(x1, y1, z0), v3(x0, y1, z0)}
	t := []V3{v3(x0+in, y0+in, z0+h), v3(x1-in, y0+in, z0+h), v3(x1-in, y1-in, z0+h), v3(x0+in, y1-in, z0+h)}
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		m.Face(c.Scale(ternF(i%2 == 0, 0.95, 1)), b[i], b[j], t[j], t[i])
	}
	m.Face(c.Scale(1.05), t...)
}

// trapDoor: 사다리꼴 문·벽감(잉카)
func trapDoor(m *Mesh, f wface, u, z0, w, h float64, c RGB) {
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	m.Face(c, f.p(u-w/2, z0, 0.005), f.p(u+w/2, z0, 0.005), f.p(u+w*0.32, z0+h, 0.005), f.p(u-w*0.32, z0+h, 0.005))
}

// wagonTent: 두 바퀴 수레 위 둥근 펠트 천막(앞 +x)
func wagonTent(m *Mesh, x, y, s float64, felt, wood RGB) {
	m.Begin(1)
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	m.Box(x-0.3*s, y-0.18*s, 0.14*s, x+0.3*s, y+0.18*s, 0.19*s, wood, wood)
	for _, yy := range []float64{y - 0.2*s, y + 0.2*s} {
		m.LatheAxis(v3(x, yy-0.01, 0.14*s), v3(0, 1, 0), 0.02, [][2]float64{{0, 0.14 * s}, {1, 0.14 * s}}, 12, wood.Scale(0.8), true)
	}
	m.Rod(v3(x+0.3*s, y, 0.17*s), v3(x+0.7*s, y, 0.08*s), 0.012, 0.012, 4, wood)
	m.SetMat(MatCloth)
	m.Lathe(x, y, 0.19*s, 0.32*s, [][2]float64{{0, 0.24 * s}, {0.6, 0.2 * s}, {1, 0.04 * s}}, 12, felt, true)
}

// kurganBalbal: 쿠르간(풀 덮인 무덤 언덕) + 위에 잔 든 돌 석상(동쪽 = +x를 본다)
func kurganBalbal(m *Mesh, cx, cy, r, h float64, n int, grass, stone RGB) {
	m.Begin(1)
	old := m.SetMat(MatGround)
	defer m.SetMat(old)
	m.Lathe(cx, cy, 0, h, [][2]float64{{0, r}, {0.5, r * 0.75}, {1, r * 0.25}}, 14, grass, true)
	m.SetMat(MatRock)
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*2*math.Pi + 0.4
		x, y := cx+math.Cos(a)*r*0.15, cy+math.Sin(a)*r*0.15
		if n == 1 {
			x, y = cx, cy
		}
		m.Box(x-0.05, y-0.05, h, x+0.05, y+0.05, h+0.32, stone, stone)
		m.Sphere(x, y, h+0.36, 0.05, 6, stone)
		m.Box(x+0.05, y-0.03, h+0.18, x+0.09, y+0.03, h+0.23, stone.Scale(0.9), stone)
	}
}

// bohio: 둥근 흙벽 + 가운데 기둥이 받친 원뿔 갈대 지붕
func bohio(m *Mesh, cx, cy, r, h, rh float64, wall, roof RGB) {
	m.Begin(1)
	old := m.SetMat(MatMud)
	defer m.SetMat(old)
	m.Cylinder(cx, cy, 0, h, r, 14, wall)
	m.SetMat(MatFlat)
	m.Face(darkDoor, v3(cx+r*0.99, cy-0.06, 0), v3(cx+r*0.99, cy+0.06, 0), v3(cx+r*0.99, cy+0.06, h*0.75), v3(cx+r*0.99, cy-0.06, h*0.75))
	m.Begin(2)
	m.SetMat(MatThatch)
	m.Cone(cx, cy, h-0.02, rh, r*1.25, 14, roof)
	m.SetMat(MatPlank)
	m.Rod(v3(cx, cy, h+rh-0.05), v3(cx, cy, h+rh+0.12), 0.015, 0.01, 4, hexc(0x5a3a22))
}

// rewe: 계단을 깎은 통나무 기둥 + 꼭대기 사람 머리 + 나뭇가지 울타리
func rewe(m *Mesh, x, y, h float64, wood, leaf RGB) {
	m.Begin(1)
	old := m.SetMat(MatBark)
	defer m.SetMat(old)
	m.Rod(v3(x, y, 0), v3(x, y, h), 0.05, 0.045, 6, wood)
	for i := 0; i < 4; i++ {
		z := h * (0.2 + 0.17*float64(i))
		m.Box(x+0.03, y-0.04, z, x+0.08, y+0.04, z+0.02, wood.Scale(1.15), wood.Scale(1.2))
	}
	m.Sphere(x, y, h+0.04, 0.05, 6, wood.Scale(1.1))
	m.SetMat(MatLeaf)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		m.Rod(v3(x+math.Cos(a)*0.14, y+math.Sin(a)*0.14, 0), v3(x+math.Cos(a)*0.1, y+math.Sin(a)*0.1, h*0.55), 0.02, 0.005, 3, leaf)
	}
}

// chemamull: 사람꼴 나무 묘표(높이 h)
func chemamull(m *Mesh, x, y, h float64, wood RGB) {
	old := m.SetMat(MatBark)
	defer m.SetMat(old)
	m.Box(x-0.04, y-0.03, 0, x+0.04, y+0.03, h*0.75, wood, wood)
	m.Box(x-0.05, y-0.035, h*0.75, x+0.05, y+0.035, h*0.95, wood.Scale(1.1), wood)
	m.Box(x-0.06, y-0.04, h*0.95, x+0.06, y+0.04, h, wood.Scale(0.9), wood)
}

// domeGrid: 평지붕 위 작은 돔 바둑판(벵골 다돔 모스크·튀르크 베데스텐)
func domeGrid(m *Mesh, x0, y0, x1, y1, z float64, nx, ny int, r float64, kind int, c RGB) {
	for i := 0; i < nx; i++ {
		for j := 0; j < ny; j++ {
			x := x0 + (x1-x0)*(float64(i)+0.5)/float64(nx)
			y := y0 + (y1-y0)*(float64(j)+0.5)/float64(ny)
			domeP(m, x, y, z, r, 0.03, kind, c, c, false)
		}
	}
}

// tierRoof: 겹지붕(말레이 궁전·모스크): 아래부터 n단, 단마다 작아진다
func tierRoof(m *Mesh, cx, cy, w, d, z float64, n int, c, gold RGB, mat Mat) float64 {
	h := 0.0
	for i := 0; i < n; i++ {
		f := 1 - float64(i)/float64(n)*0.75
		p := &eaRoofP{form: eaHip, o: 0.06, pitch: ternF(i == n-1, 1.1, 0.55), sag: 0.25, roof: c, eave: c.Scale(0.7), ridgeH: 0.02, mat: mat}
		m.Begin(2 + i)
		rh := eaRoof(m, p, cx-w*f/2, cy-d*f/2, cx+w*f/2, cy+d*f/2, z+h)
		h += rh * 0.55
	}
	m.SetMat(MatMetal)
	m.Rod(v3(cx, cy, z+h), v3(cx, cy, z+h+0.3), 0.015, 0.004, 5, gold)
	return z + h + 0.3
}

// zigzagWall: 지그재그 꺾인 성벽 한 단(a→b, 이빨 n개)
func zigzagWall(m *Mesh, a, b V3, n int, depth, h, t float64, c RGB) {
	d := b.Sub(a)
	nrm := v3(-d.Y, d.X, 0).Norm()
	var pts []V3
	for i := 0; i <= n*2; i++ {
		p := lerp3(a, b, float64(i)/float64(n*2))
		if i%2 == 1 {
			p = p.Add(nrm.Mul(depth))
		}
		pts = append(pts, p)
	}
	for i := 0; i+1 < len(pts); i++ {
		eaCityWall(m, 3, pts[i], pts[i+1], h, t, c, c)
	}
}
