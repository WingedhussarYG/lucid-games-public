package main

import "math"

// 6.0.0 대기념물 세밀화 — G 묶음(고대 지중해: 로마·아테네·스파르타·마케도니아·트라키아·그리스·미노아·카르타고·페니키아·팔미라).
// 기둥 신전이 여럿이라 평면(주랑 수·켈라 꼴), 색(채색한 그리스 엔타블러처 / 로마 흰 대리석과 금도금 기와 / 팔미라 황금빛 석회암),
// 놓인 자리(바위 언덕·인공 대지·성역 안뜰)로 나눈다. 근거는 wonders60-g.md.

func init() {
	wonderFine60["roma"] = romansWonderG60
	wonderFine60["hellas"] = greeksWonderG60
	wonderFine60["athens"] = atheniansWonderG60
	wonderFine60["lakedaimon"] = spartansWonderG60
	wonderFine60["makedon"] = macedoniansWonderG60
	wonderFine60["thracia"] = thraciansWonderG60
	wonderFine60["knossos"] = minoansWonderG60
	wonderFine60["carthage"] = carthaginiansWonderG60
	wonderFine60["phoenicia"] = phoeniciansWonderG60
	wonderFine60["palmyra"] = palmyransWonderG60
}

// ---- 공통 도우미 ----

// swapAppendG60: x축을 긴 축(정면 +x)으로 짠 모형을 x↔y로 뒤집어 붙인다(정면이 볕 드는 +y 쪽으로 온다)
func swapAppendG60(m *Mesh, sub *Mesh) {
	sub.Transform(func(p V3) V3 { return v3(p.Y, p.X, p.Z) })
	m.Append(sub)
}

// moveAppendG60: 따로 짠 모형을 옮겨(필요하면 z축으로 돌려) 붙인다
func moveAppendG60(m *Mesh, sub *Mesh, ang float64, d V3) {
	sub.Transform(func(p V3) V3 { return rotZ(p, ang).Add(d) })
	m.Append(sub)
}

// colG60: 고전 기둥 하나. order 0 도리스(주초 없이 에키누스와 네모 아바쿠스), 1 이오니아(주초와 납작한 소용돌이 주두),
// 2 코린트(주초와 종 모양 잎 주두). shaft는 기둥 몸, capc는 주두 색.
func colG60(m *Mesh, x, y, z, h, r float64, order, n int, shaft, capc RGB) {
	switch order {
	case 0:
		m.Lathe(x, y, z, h*.95, [][2]float64{{0, r}, {.4, r * .96}, {.9, r * .8}, {.93, r * .82}, {1, r * 1.25}}, n, shaft, false)
		m.Box(x-r*1.3, y-r*1.3, z+h*.95, x+r*1.3, y+r*1.3, z+h, capc, capc)
	case 1:
		m.Lathe(x, y, z, h*.92, [][2]float64{{0, r * 1.3}, {.03, r * 1.3}, {.05, r}, {1, r * .85}}, n, shaft, false)
		m.Box(x-r*1.5, y-r*1.5, z+h*.92, x+r*1.5, y+r*1.5, z+h*.97, capc, capc)
		m.Box(x-r*1.1, y-r*1.1, z+h*.97, x+r*1.1, y+r*1.1, z+h, shaft, shaft)
	default:
		m.Lathe(x, y, z, h*.84, [][2]float64{{0, r * 1.3}, {.035, r * 1.3}, {.06, r}, {1, r * .86}}, n, shaft, false)
		m.Lathe(x, y, z+h*.84, h*.13, [][2]float64{{0, r * .9}, {.5, r * 1.08}, {1, r * 1.45}}, n, capc, false)
		m.Box(x-r*1.4, y-r*1.4, z+h*.97, x+r*1.4, y+r*1.4, z+h, capc, capc)
	}
}

// stepsG60: 사방으로 도는 기단 계단(크레피도마). (x0,y0)-(x1,y1)은 맨 윗단. 윗면 높이를 돌려준다.
func stepsG60(m *Mesh, x0, y0, x1, y1, z float64, n int, sh, sw float64, c RGB) float64 {
	for i := 0; i < n; i++ {
		o := sw * float64(n-1-i)
		m.Box(x0-o, y0-o, z+sh*float64(i), x1+o, y1+o, z+sh*float64(i+1), c.Scale(.9), c)
	}
	return z + sh*float64(n)
}

// peristyleG60: 네모 둘레에 기둥을 돌린다. nF는 x 끝 면(정면·뒷면)의 기둥 수, nS는 긴 변의 기둥 수(모서리 포함).
func peristyleG60(x0, y0, x1, y1 float64, nF, nS int, col func(x, y float64)) {
	for i := 0; i < nF; i++ {
		y := y0 + (y1-y0)*float64(i)/float64(nF-1)
		col(x0, y)
		col(x1, y)
	}
	for i := 1; i < nS-1; i++ {
		x := x0 + (x1-x0)*float64(i)/float64(nS-1)
		col(x, y0)
		col(x, y1)
	}
}

// doricEntabG60: 도리스식 엔타블러처. 아키트레이브, 붉은 띠(타이니아), 검푸른 트리글리프와 메토프, 내민 코니스.
// (x0,y0)-(x1,y1)은 기둥 중심선, r은 기둥 반지름. 무늬는 보이는 +x·+y 면에만 붙인다. 코니스가 내민 폭을 돌려준다.
func doricEntabG60(m *Mesh, x0, y0, x1, y1, z, h, r float64, nF, nS int, stone, tri, band RGB) float64 {
	a := r * 1.1
	m.Box(x0-a, y0-a, z, x1+a, y1+a, z+h*.86, stone, stone)
	o := a + h*.22
	m.Box(x0-o, y0-o, z+h*.86, x1+o, y1+o, z+h, stone.Scale(1.03), stone)
	om := m.SetMat(MatFlat)
	const e = .007
	xf, yf := x1+a+e, y1+a+e
	m.Face(band, v3(xf, y0-a, z+h*.37), v3(xf, y1+a, z+h*.37), v3(xf, y1+a, z+h*.44), v3(xf, y0-a, z+h*.44))
	m.Face(band, v3(x0-a, yf, z+h*.37), v3(x1+a, yf, z+h*.37), v3(x1+a, yf, z+h*.44), v3(x0-a, yf, z+h*.44))
	zt0, zt1 := z+h*.46, z+h*.85
	k := 2 * (nF - 1)
	w := (y1 - y0) / float64(k) * .42
	for i := 0; i <= k; i++ {
		y := math.Max(y0-a+w/2, math.Min(y1+a-w/2, y0+(y1-y0)*float64(i)/float64(k)))
		m.Face(tri, v3(xf, y-w/2, zt0), v3(xf, y+w/2, zt0), v3(xf, y+w/2, zt1), v3(xf, y-w/2, zt1))
	}
	k = 2 * (nS - 1)
	w = (x1 - x0) / float64(k) * .42
	for i := 0; i <= k; i++ {
		x := math.Max(x0-a+w/2, math.Min(x1+a-w/2, x0+(x1-x0)*float64(i)/float64(k)))
		m.Face(tri, v3(x-w/2, yf, zt0), v3(x+w/2, yf, zt0), v3(x+w/2, yf, zt1), v3(x-w/2, yf, zt1))
	}
	m.SetMat(om)
	return o
}

// pedRoofG60: 박공지붕과 양끝 페디먼트. 용마루는 x축(swap이면 y축). (x0,y0)-(x1,y1)은 코니스 바깥 둘레, h는 박공 높이.
// 덮개 기와 줄(rib 간격)을 긋고, 경사 코니스 안쪽에 tymp 색 팀파눔을 들여 넣는다. 용마루 높이를 돌려준다.
func pedRoofG60(m *Mesh, swap bool, x0, y0, x1, y1, z, h float64, mat Mat, roof, stone, tymp RGB, rib float64) float64 {
	P := func(x, y, z float64) V3 {
		if swap {
			return v3(y, x, z)
		}
		return v3(x, y, z)
	}
	if swap {
		x0, y0, x1, y1 = y0, x0, y1, x1
	}
	ym := (y0 + y1) / 2
	const t = .03 // 지붕 판 두께(시마)
	om := m.SetMat(mat)
	m.primBegin()
	m.Face(roof, P(x0, y0, z+t), P(x1, y0, z+t), P(x1, ym, z+h+t), P(x0, ym, z+h+t))
	m.Face(roof, P(x0, y1, z+t), P(x1, y1, z+t), P(x1, ym, z+h+t), P(x0, ym, z+h+t))
	m.SetMat(MatFlat)
	sc := stone.Scale(.96)
	m.Face(sc, P(x0, y1, z), P(x1, y1, z), P(x1, y1, z+t), P(x0, y1, z+t))
	m.Face(sc, P(x0, y0, z), P(x1, y0, z), P(x1, y0, z+t), P(x0, y0, z+t))
	s := h / (ym - y0)
	tv := .034 * math.Sqrt(1+s*s)
	hw := (t + h - tv) / s
	for _, x := range []float64{x0, x1} {
		in := x + .05
		if x == x1 {
			in = x - .05
		}
		m.Face(stone, P(x, y0, z), P(x, y0, z+t), P(x, ym, z+h+t), P(x, ym, z+h+t-tv), P(x, ym-hw, z))
		m.Face(stone, P(x, y1, z), P(x, y1, z+t), P(x, ym, z+h+t), P(x, ym, z+h+t-tv), P(x, ym+hw, z))
		m.Face(tymp, P(in, ym-hw, z), P(in, ym+hw, z), P(in, ym, z+h+t-tv))
		// 경사 코니스 밑면(팀파눔까지 들어간 깊이)
		m.Face(stone.Scale(.8), P(x, ym-hw, z), P(x, ym, z+h+t-tv), P(in, ym, z+h+t-tv), P(in, ym-hw, z))
		m.Face(stone.Scale(.8), P(x, ym+hw, z), P(x, ym, z+h+t-tv), P(in, ym, z+h+t-tv), P(in, ym+hw, z))
	}
	m.primEnd()
	if rib > 0 {
		rc := roof.Scale(.8)
		const e, w = .007, .011
		n := int(math.Round((x1 - x0) / rib))
		for i := 0; i < n; i++ {
			x := x0 + (x1-x0)*(float64(i)+.5)/float64(n)
			m.Face(rc, P(x-w, y0, z+t+e), P(x+w, y0, z+t+e), P(x+w, ym, z+h+t+e), P(x-w, ym, z+h+t+e))
			m.Face(rc, P(x-w, y1, z+t+e), P(x+w, y1, z+t+e), P(x+w, ym, z+h+t+e), P(x-w, ym, z+h+t+e))
		}
	}
	// 용마루
	m.SetMat(mat)
	a, b := P(x0, ym-.014, z+h+t-.006), P(x1, ym+.014, z+h+t+.012)
	m.Box(math.Min(a.X, b.X), math.Min(a.Y, b.Y), a.Z, math.Max(a.X, b.X), math.Max(a.Y, b.Y), b.Z, roof.Scale(.85), roof.Scale(.95))
	m.SetMat(om)
	return z + h + t
}

// pedFigG60: 페디먼트 조각 군상. 가운데 신상이 가장 크고 양 구석으로 갈수록 낮아진다(앉거나 누운 인물).
// 팀파눔 면이 x(swap이면 y)이고 폭 y0~y1, 바닥 z, 박공 높이 h.
func pedFigG60(m *Mesh, swap bool, x, y0, y1, z, h float64, n int, c, c2 RGB) {
	ym := (y0 + y1) / 2
	hw := (y1 - y0) / 2
	box := func(xa, ya, za, xb, yb, zb float64, c RGB) {
		if swap {
			xa, ya, xb, yb = ya, xa, yb, xb
		}
		m.Box(xa, ya, za, xb, yb, zb, c, c)
	}
	for i := 0; i < n; i++ {
		t := (float64(i)+.5)/float64(n)*2 - 1
		y := ym + t*hw*.86
		fh := h * (1 - math.Abs(t)*1.02) * .78
		if fh < .02 {
			fh = .02
		}
		w := math.Min(.022, hw*.8/float64(n))
		if fh < h*.3 {
			w *= 1.8 // 구석의 누운 인물
		}
		cc := c
		if i%2 == 1 {
			cc = c2
		}
		box(x, y-w, z, x+.035, y+w, z+fh*.8, cc)
		box(x+.004, y-w*.6, z+fh*.8, x+.03, y+w*.6, z+fh, cc.Scale(1.04))
	}
}

// arcBoxG60: 고리 조각 상자(중심 cx,cy / 반지름 r0~r1 / 높이 z0~z1 / 각 a0~a1 라디안을 n칸). 윗면, 안팎 옆면, 양끝 마구리.
func arcBoxG60(m *Mesh, cx, cy, r0, r1, z0, z1, a0, a1 float64, n int, side, top RGB) {
	defer m.primBegin().primEnd()
	p := func(r, a, z float64) V3 { return v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, z) }
	for i := 0; i < n; i++ {
		b0 := a0 + (a1-a0)*float64(i)/float64(n)
		b1 := a0 + (a1-a0)*float64(i+1)/float64(n)
		m.Face(top, p(r0, b0, z1), p(r1, b0, z1), p(r1, b1, z1), p(r0, b1, z1))
		m.Face(side, p(r1, b0, z0), p(r1, b1, z0), p(r1, b1, z1), p(r1, b0, z1))
		if r0 > 1e-6 {
			m.Face(side, p(r0, b0, z0), p(r0, b1, z0), p(r0, b1, z1), p(r0, b0, z1))
		}
	}
	if a1-a0 < 2*math.Pi-1e-6 {
		for _, b := range []float64{a0, a1} {
			m.Face(side, p(r0, b, z0), p(r1, b, z0), p(r1, b, z1), p(r0, b, z1))
		}
	}
}

// arcLatheG60: 수직축 회전체의 일부(각 a0~a1). prof는 (높이 비율, 반지름). col(k, i)는 띠 k·칸 i의 색.
func arcLatheG60(m *Mesh, cx, cy, z0, h float64, prof [][2]float64, a0, a1 float64, n int, smooth bool, col func(k, i int) RGB) {
	defer m.primBegin().primEnd()
	if smooth && hdModels {
		o := m.sg
		m.sgN++
		m.sg = m.sgN
		defer func() { m.sg = o }()
	}
	p := func(k int, a float64) V3 {
		return v3(cx+math.Cos(a)*prof[k][1], cy+math.Sin(a)*prof[k][1], z0+h*prof[k][0])
	}
	for k := 1; k < len(prof); k++ {
		for i := 0; i < n; i++ {
			b0 := a0 + (a1-a0)*float64(i)/float64(n)
			b1 := a0 + (a1-a0)*float64(i+1)/float64(n)
			c := col(k, i)
			switch {
			case prof[k][1] < 1e-6:
				m.Face(c, p(k-1, b0), p(k-1, b1), p(k, b0))
			case prof[k-1][1] < 1e-6:
				m.Face(c, p(k-1, b0), p(k, b1), p(k, b0))
			default:
				m.Face(c, p(k-1, b0), p(k-1, b1), p(k, b1), p(k, b0))
			}
		}
	}
}

// discG60: x면(swap이면 y면)에 붙이는 둥근 판(방패·원반 장식)
func discG60(m *Mesh, swap bool, x, y, z, r float64, n int, c RGB) {
	pts := make([]V3, n)
	for i := range pts {
		a := 2 * math.Pi * (float64(i) + .5) / float64(n)
		if swap {
			pts[i] = v3(y+math.Cos(a)*r, x, z+math.Sin(a)*r)
		} else {
			pts[i] = v3(x, y+math.Cos(a)*r, z+math.Sin(a)*r)
		}
	}
	m.Face(c, pts...)
}

// figG60: 작은 입상(신상·봉헌상). 받침 없이 몸과 머리만.
func figG60(m *Mesh, x, y, z, h float64, c RGB) {
	m.Lathe(x, y, z, h*.84, [][2]float64{{0, h * .15}, {.5, h * .11}, {.85, h * .15}, {1, h * .05}}, 5, c, false)
	m.Lathe(x, y, z+h*.82, h*.18, [][2]float64{{0, h * .04}, {.5, h * .085}, {1, h * .03}}, 5, c, true)
}

// treeG60: 작은 나무(올리브·플라타너스). 굽은 줄기와 잎 덩이 셋.
func treeG60(m *Mesh, x, y, z, s float64, leaf RGB) {
	om := m.SetMat(MatBark)
	m.Rod(v3(x, y, z), v3(x+.03*s, y, z+.3*s), .035*s, .025*s, 5, hexc(0x6a5840))
	m.SetMat(MatLeaf)
	m.Sphere(x+.03*s, y, z+.42*s, .19*s, 6, leaf)
	m.Sphere(x-.1*s, y+.08*s, z+.36*s, .13*s, 5, leaf.Scale(.9))
	m.Sphere(x+.12*s, y-.07*s, z+.34*s, .12*s, 5, leaf.Scale(1.08))
	m.SetMat(om)
}

// cypressG60: 사이프러스(가늘고 뾰족한 늘푸른나무)
func cypressG60(m *Mesh, x, y, z, h float64) {
	om := m.SetMat(MatBark)
	m.Rod(v3(x, y, z), v3(x, y, z+h*.15), h*.03, h*.03, 4, hexc(0x5a4630))
	m.SetMat(MatLeaf)
	m.Lathe(x, y, z+h*.1, h*.9, [][2]float64{{0, h * .06}, {.25, h * .12}, {.6, h * .09}, {1, 0}}, 7, hexc(0x2f5a34), false)
	m.SetMat(om)
}

// groundG60: 모서리를 접은 땅 판(네모반듯한 받침 대신)
func groundG60(m *Mesh, x0, y0, x1, y1, z, cut float64, mat Mat, c RGB) {
	om := m.SetMat(mat)
	m.primBegin()
	m.Face(c, v3(x0+cut, y0, z), v3(x1-cut, y0, z), v3(x1, y0+cut, z), v3(x1, y1-cut, z), v3(x1-cut, y1, z), v3(x0+cut, y1, z), v3(x0, y1-cut, z), v3(x0, y0+cut, z))
	m.primEnd()
	m.SetMat(om)
}

// dtG60: doricPeripteralG60이 돌려주는 치수(기둥 중심선, 스타일로베이트·엔타블러처 높이, 코니스 내민 폭, 켈라 문 면)
type dtG60 struct{ x0, y0, x1, y1, z, ze, zr, top, o, door float64 }

// doricPeripteralG60: 도리스식 주랑 신전(긴 축 x, 정면 +x). (ox,oy)가 기둥 중심선의 모서리, bay 기둥 간격, nF×nS 기둥,
// 기둥 높이 ch·반지름 cr·각 수 cn, 엔타블러처 eh, 박공 ph. 세 단 크레피도마, 안타 사이 기둥 둘의 프로나오스가 있는 켈라,
// 트리글리프 프리즈, 팀파눔(tymp)과 기와 지붕(tile)까지 짓는다.
func doricPeripteralG60(t *Mesh, ox, oy, z0, bay float64, nF, nS int, ch, cr float64, cn int, eh, ph float64, stone, tri, red, tymp, tile RGB, rib float64) dtG60 {
	d := dtG60{x0: ox, y0: oy, x1: ox + bay*float64(nS-1), y1: oy + bay*float64(nF-1)}
	t.Begin(1)
	t.SetMat(MatCut)
	d.z = stepsG60(t, d.x0-cr*1.4, d.y0-cr*1.4, d.x1+cr*1.4, d.y1+cr*1.4, z0, 3, cr, cr*1.15, stone.Scale(.97))
	z := d.z
	wall := stone.Scale(.93)
	cx0, cx1 := d.x0+bay*1.8, d.x1-bay*2.05
	cy0, cy1 := d.y0+bay*.95, d.y1-bay*.95
	t.Box(cx0, cy0, z, cx1, cy1, z+ch, wall, wall)
	aw := bay * .28
	t.Box(cx1, cy0, z, cx1+bay*1.1, cy0+aw, z+ch, wall, wall)
	t.Box(cx1, cy1-aw, z, cx1+bay*1.1, cy1, z+ch, wall, wall)
	ym := (d.y0 + d.y1) / 2
	dw := (cy1 - cy0) * .2
	d.door = cx1 + .007
	t.SetMat(MatFlat)
	t.Face(hexc(0x1c1612), v3(d.door, ym-dw, z), v3(d.door, ym+dw, z), v3(d.door, ym+dw, z+ch*.8), v3(d.door, ym-dw, z+ch*.8))
	t.SetMat(MatMarble)
	for _, s := range []float64{-1, 1} {
		colG60(t, cx1+bay*.95, ym+s*(cy1-cy0)*.17, z, ch, cr*.85, 0, 6, stone, stone)
	}
	peristyleG60(d.x0, d.y0, d.x1, d.y1, nF, nS, func(x, y float64) { colG60(t, x, y, z, ch, cr, 0, cn, stone, stone) })
	t.Begin(2)
	t.SetMat(MatCut)
	d.ze = z + ch
	d.o = doricEntabG60(t, d.x0, d.y0, d.x1, d.y1, d.ze, eh, cr, nF, nS, stone, tri, red)
	d.zr = d.ze + eh
	d.top = pedRoofG60(t, false, d.x0-d.o, d.y0-d.o, d.x1+d.o, d.y1+d.o, d.zr, ph, MatTile, tile, stone, tymp, rib)
	return d
}

// ringRoofG60: 안뜰을 두른 건물의 지붕. 바깥 처마(o, 높이 zo), 용마루(r, zr), 안쪽 처마(in, zi) 세 네모를 잇는 경사면 여덟.
// 네모는 {x0, y0, x1, y1}.
func ringRoofG60(m *Mesh, o, r, in [4]float64, zo, zr, zi float64, roof RGB) {
	defer m.primBegin().primEnd()
	cs := func(q [4]float64, z float64) [4]V3 {
		return [4]V3{v3(q[0], q[1], z), v3(q[2], q[1], z), v3(q[2], q[3], z), v3(q[0], q[3], z)}
	}
	O, R, I := cs(o, zo), cs(r, zr), cs(in, zi)
	for s := 0; s < 4; s++ {
		k := (s + 1) % 4
		m.Face(roof, O[s], O[k], R[k], R[s])
		m.Face(roof.Scale(.96), R[s], R[k], I[k], I[s])
		m.Face(roof.Scale(.6), O[s], O[k], O[k].Add(v3(0, 0, -.03)), O[s].Add(v3(0, 0, -.03)))
		m.Face(roof.Scale(.6), I[s], I[k], I[k].Add(v3(0, 0, -.03)), I[s].Add(v3(0, 0, -.03)))
	}
}

// triglyphRowG60: 한 면에만 붙이는 트리글리프 줄. swap이 false면 y 고정 면(+y)에 x 방향으로, true면 x 고정 면(+x)에 y 방향으로.
func triglyphRowG60(m *Mesh, swap bool, fix, a0, a1, z0, z1 float64, n int, c RGB) {
	w := (a1 - a0) / float64(n-1) * .42
	for i := 0; i < n; i++ {
		u := math.Max(a0+w/2, math.Min(a1-w/2, a0+(a1-a0)*float64(i)/float64(n-1)))
		if swap {
			m.Face(c, v3(fix, u-w/2, z0), v3(fix, u+w/2, z0), v3(fix, u+w/2, z1), v3(fix, u-w/2, z1))
		} else {
			m.Face(c, v3(u-w/2, fix, z0), v3(u+w/2, fix, z0), v3(u+w/2, fix, z1), v3(u-w/2, fix, z1))
		}
	}
}

// ---- 그리스: 올림피아 제우스 신전 ----

// greeksWonderG60: 올림피아 제우스 신전(기원전 470~456년, 엘리스의 리본).
// 도리스식 주랑 6×13, 세 단 크레피도마와 동쪽 경사로, 회반죽을 바른 조개 석회암에 검푸른 트리글리프,
// 대리석 기와, 동쪽 페디먼트 군상(가운데 제우스), 용마루 끝의 금빛 니케와 모서리 금 솥, 박공 꼭대기의 금 방패.
// 둘레: 파이오니오스의 니케(세모 기둥 위), 제우스의 재 제단, 성스러운 올리브.
func greeksWonderG60(m *Mesh, civ *CivData, pc RGB) {
	t := NewMesh() // 긴 축을 x로 짜서 뒤집는다(동쪽 정면이 +y)
	stucco := hexc(0xf0e8d6)
	tri, red := hexc(0x26406e), hexc(0xa8382a)
	tile := hexc(0xe4dfd2)
	bronze := hexc(0x8a7446)
	// 알티스의 땅과 신전 둘레의 다진 마당
	t.Begin(0)
	groundG60(t, .08, .15, 4.92, 4.85, .03, .5, MatGround, hexc(0xb7a67e))
	groundG60(t, .25, 1.25, 4.85, 3.65, .04, .2, MatGround, hexc(0xcabb96))
	// 도리스식 주랑 6×13, 세 단 크레피도마
	d := doricPeripteralG60(t, .62, 1.72, .04, .29, 6, 13, .8, .066, 8, .2, .27, stucco, tri, red, hexc(0x3a5f9a), tile, .145)
	x0, y0, x1, y1, z, ze, zr, top, o := d.x0, d.y0, d.x1, d.y1, d.z, d.ze, d.zr, d.top, d.o
	const cr, eh = .066, .2
	// 동쪽 경사로
	t.Begin(1)
	t.SetMat(MatCut)
	t.primBegin()
	rx0, rx1, ry0, ry1 := x1+cr*1.4+cr*2.3, 4.82, 2.16, 2.73
	t.Face(stucco.Scale(.93), v3(rx0-.16, ry0, z), v3(rx0-.16, ry1, z), v3(rx1, ry1, .04), v3(rx1, ry0, .04))
	t.Face(stucco.Scale(.85), v3(rx0-.16, ry1, .04), v3(rx0-.16, ry1, z), v3(rx1, ry1, .04))
	t.Face(stucco.Scale(.85), v3(rx0-.16, ry0, .04), v3(rx0-.16, ry0, z), v3(rx1, ry0, .04))
	t.primEnd()
	// 켈라 안의 금과 상아 제우스 좌상(문 틈으로 비치는 금빛)
	t.SetMat(MatFlat)
	t.Glow(hexc(0xe8b848), v3(d.door+.008, 2.39, z+.08), v3(d.door+.008, 2.5, z+.08), v3(d.door+.008, 2.5, z+.5), v3(d.door+.008, 2.39, z+.5))
	t.Begin(2)
	// 동쪽 페디먼트: 펠롭스와 오이노마오스의 전차 경주를 지켜보는 제우스
	t.Begin(3)
	t.SetMat(MatMarble)
	pedFigG60(t, false, x1+o-.05, y0-o+.12, y1+o-.12, zr, .27, 9, hexc(0xf6f0e2), hexc(0xe6c9a0))
	// 박공 꼭대기의 금 방패, 금빛 니케, 모서리의 금 솥
	gold := hexc(0xe2b540)
	t.SetMat(MatMetal)
	ym := (y0 + y1) / 2
	t.Lathe(x1+o-.03, ym, top-.14, .07, [][2]float64{{0, .012}, {.5, .05}, {1, .012}}, 8, gold, true)
	t.Box(x1+o-.03, ym-.02, top, x1+o+.01, ym+.02, top+.04, stucco, stucco)
	figG60(t, x1+o-.01, ym, top+.04, .17, gold)
	t.primBegin()
	for _, s := range []float64{-1, 1} {
		t.Face(gold.Scale(.92), v3(x1+o-.01, ym+s*.02, top+.12), v3(x1+o-.03, ym+s*.12, top+.2), v3(x1+o-.02, ym+s*.09, top+.1))
	}
	t.primEnd()
	for _, y := range []float64{y0 - o + .03, y1 + o - .03} {
		t.Lathe(x1+o-.04, y, zr+.03, .09, [][2]float64{{0, .012}, {.3, .012}, {.5, .04}, {.85, .045}, {1, .03}}, 6, gold, true)
	}
	for _, x := range []float64{x0 - o + .04} {
		for _, y := range []float64{y1 + o - .03} {
			t.Lathe(x, y, zr+.03, .09, [][2]float64{{0, .012}, {.3, .012}, {.5, .04}, {.85, .045}, {1, .03}}, 6, gold, true)
		}
	}
	// 정면 메토프에 건 금 방패(뭄미우스의 봉헌)
	t.SetMat(MatFlat)
	for i := 0; i < 10; i++ {
		y := y0 + (y1-y0)*(float64(i)+.5)/10
		discG60(t, false, x1+cr*1.1+.012, y, ze+eh*.655, .028, 6, gold)
	}
	// 파이오니오스의 니케: 높은 세모 기둥 위에 날개를 편 승리의 여신(신전 남동쪽)
	t.SetMat(MatMarble)
	nx, ny := 4.5, 1.0
	t.Box(nx-.12, ny-.12, .04, nx+.12, ny+.12, .1, stucco.Scale(.9), stucco)
	t.Lathe(nx, ny, .1, .9, [][2]float64{{0, .1}, {1, .07}}, 3, hexc(0xf2eee2), true)
	figG60(t, nx, ny, 1.0, .26, hexc(0xfaf6ec))
	t.primBegin()
	for _, s := range []float64{-1, 1} {
		t.Face(hexc(0xf4f0e6), v3(nx-.02, ny+s*.02, 1.19), v3(nx-.1, ny+s*.17, 1.32), v3(nx-.08, ny+s*.1, 1.1))
	}
	t.SetMat(MatCloth)
	t.Face(hexc(0xe8dcc8), v3(nx-.02, ny-.03, 1.2), v3(nx-.02, ny+.03, 1.2), v3(nx-.16, ny+.05, 1.04), v3(nx-.16, ny-.05, 1.04))
	t.primEnd()
	// 제우스의 재 제단: 돌 받침 위에 제물의 재를 쌓아 올린 원뿔
	t.SetMat(MatCut)
	ax, ay := 2.9, 4.2
	t.Lathe(ax, ay, .03, .12, [][2]float64{{0, .5}, {1, .46}}, 14, stucco.Scale(.85), true)
	t.SetMat(MatGround)
	t.Lathe(ax, ay, .15, .5, [][2]float64{{0, .4}, {.5, .26}, {.85, .12}, {1, .05}}, 12, hexc(0x9c968c), true)
	t.SetMat(MatFlat)
	t.Glow(hexc(0xff9a30), v3(ax-.04, ay, .65), v3(ax+.04, ay, .65), v3(ax, ay, .78))
	t.Glow(hexc(0xffd070), v3(ax, ay-.03, .65), v3(ax, ay+.03, .65), v3(ax, ay, .74))
	// 봉헌 청동상과 받침, 세발솥
	t.SetMat(MatCut)
	for i, p := range [][2]float64{{4.55, 1.75}, {4.55, 3.15}, {4.25, 3.75}, {3.7, 1.05}} {
		t.Box(p[0]-.06, p[1]-.06, .04, p[0]+.06, p[1]+.06, .17, stucco.Scale(.88), stucco)
		t.SetMat(MatMetal)
		figG60(t, p[0], p[1], .17, .24, bronze.Mix(hexc(0x4a7a5a), .15*float64(i%2)))
		t.SetMat(MatCut)
	}
	// 알티스의 숲: 성스러운 올리브와 플라타너스
	olive := hexc(0x7d9060)
	treeG60(t, .75, 4.2, .03, 1.25, olive)
	treeG60(t, 1.75, 4.45, .03, 1.0, hexc(0x5f8a48))
	treeG60(t, .7, .85, .03, 1.1, olive.Scale(.95))
	treeG60(t, 1.9, .7, .03, .9, hexc(0x5f8a48))
	treeG60(t, 4.45, 4.35, .03, .85, olive)
	// 승자의 띠를 맨 올리브 가지 대신 작은 깃
	t.SetMat(MatCloth)
	t.primBegin()
	t.Face(pc, v3(.75, 4.2, .42), v3(.75, 4.36, .34), v3(.75, 4.3, .2))
	t.primEnd()
	swapAppendG60(m, t)
}

// ---- 로마: 베누스와 로마 신전 ----

// romansWonderG60: 베누스와 로마 신전(하드리아누스, 135년 봉헌).
// 145×100m 인공 대지 위의 코린트식 10×20 주랑(전면 10주식), 등을 맞댄 두 켈라(양끝에 문), 일곱 단을 줄인 낮은 계단,
// 금도금 청동 기와, 대지 긴 변을 따라 선 회색 화강암 이중 열주와 가운데 프로필라이아, 포룸 쪽 큰 계단.
func romansWonderG60(m *Mesh, civ *CivData, pc RGB) {
	marble := hexc(0xf2f0ea)
	trav := hexc(0xd9d1bd)
	granite := hexc(0x8c8e94)
	gilt := hexc(0xcfa238)
	dark := hexc(0x1c1814)
	// 인공 대지와 하부 구조의 아치 벽감
	m.Begin(0)
	m.SetMat(MatCut)
	const pz = .3
	m.Box(.12, .7, 0, 4.48, 4.3, pz, trav.Scale(.9), trav)
	for i := 0; i < 6; i++ {
		m.Box(4.48, 1.25, 0, 4.48+.07*float64(6-i), 3.75, pz*float64(i+1)/6, trav.Scale(.93), trav.Scale(1.04))
	}
	m.Box(4.48, .95, 0, 4.9, 1.25, pz, trav.Scale(.9), trav)
	m.Box(4.48, 3.75, 0, 4.9, 4.05, pz, trav.Scale(.9), trav)
	m.SetMat(MatFlat)
	for x := .4; x < 4.4; x += .29 {
		m.WinY(4.3, x, .03, .22, .13, trav.Scale(.45), true)
	}
	for y := .85; y < 1.2; y += .29 {
		m.WinX(4.9, y+.12, .03, .2, .11, trav.Scale(.45), true)
		m.WinX(4.9, y+2.92, .03, .2, .11, trav.Scale(.45), true)
	}
	// 긴 변의 화강암 이중 열주(지붕 낮은 포르티코)와 가운데 프로필라이아
	m.Begin(1)
	for _, ys := range [][2]float64{{.8, 1.02}, {3.98, 4.2}} {
		m.SetMat(MatRock)
		for x := .3; x < 4.31; x += .2 {
			if x > 2.02 && x < 2.6 {
				continue
			}
			for _, y := range ys {
				m.Rod(v3(x, y, pz), v3(x, y, pz+.4), .028, .024, 5, granite)
				m.Box(x-.036, y-.036, pz+.4, x+.036, y+.036, pz+.43, marble, marble)
			}
		}
		m.SetMat(MatMarble)
		m.Box(.24, ys[0]-.05, pz+.43, 4.36, ys[1]+.05, pz+.5, marble, marble)
		pedRoofG60(m, false, .21, ys[0]-.08, 4.39, ys[1]+.08, pz+.5, .09, MatTile, hexc(0xb9744e), marble, marble.Scale(.93), 0)
		// 프로필라이아: 큰 기둥 넷과 바깥을 보는 박공
		for i := 0; i < 4; i++ {
			x := 2.08 + .16*float64(i)
			for _, y := range []float64{ys[0] - .06, ys[1] + .06} {
				colG60(m, x, y, pz, .56, .034, 2, 6, granite, marble)
			}
		}
		m.Box(2.02, ys[0]-.1, pz+.56, 2.62, ys[1]+.1, pz+.64, marble, marble)
		pedRoofG60(m, true, 1.99, ys[0]-.13, 2.65, ys[1]+.13, pz+.64, .13, MatTile, gilt, marble, marble.Scale(.93), 0)
	}
	// 신전: 낮은 계단 위 코린트식 주랑 10×20
	const x0, y0, x1, y1 = .62, 1.668, 4.135, 3.332
	const cr, ch = .046, .84
	m.Begin(1)
	m.SetMat(MatMarble)
	z := stepsG60(m, x0-.07, y0-.07, x1+.07, y1+.07, pz, 4, .04, .045, marble.Scale(.97))
	// 등을 맞댄 두 켈라(동쪽 베누스, 서쪽 로마): 긴 벽체 하나에 양끝 문, 안타 사이 기둥 넷
	wall := marble.Scale(.94)
	m.Box(1.03, 1.93, z, 3.73, 3.07, z+ch, wall, wall)
	m.Box(3.73, 1.93, z, 3.95, 2.01, z+ch, wall, wall)
	m.Box(3.73, 2.99, z, 3.95, 3.07, z+ch, wall, wall)
	m.SetMat(MatFlat)
	m.Face(dark, v3(3.737, 2.3, z), v3(3.737, 2.7, z), v3(3.737, 2.7, z+ch*.78), v3(3.737, 2.3, z+ch*.78))
	m.Face(gilt.Scale(.8), v3(3.744, 2.3, z), v3(3.744, 2.36, z), v3(3.744, 2.36, z+ch*.78), v3(3.744, 2.3, z+ch*.78))
	m.Face(gilt.Scale(.8), v3(3.744, 2.64, z), v3(3.744, 2.7, z), v3(3.744, 2.7, z+ch*.78), v3(3.744, 2.64, z+ch*.78))
	// Second pronaos and doorway, also visible in the rotated model.
	m.SetMat(MatMarble)
	for _, y := range []float64{1.93, 2.99} {
		m.Box(.81, y, z, 1.03, y+.08, z+ch, wall, wall)
	}
	for _, y := range []float64{2.13, 2.376, 2.624, 2.87} {
		colG60(m, .84, y, z, ch, cr*.9, 2, 6, marble, marble)
	}
	m.SetMat(MatFlat)
	m.Box(1.022, 2.3, z, 1.03, 2.7, z+ch*.78, dark, dark)
	for _, y := range []float64{2.3, 2.64} {
		m.Box(1.016, y, z, 1.022, y+.06, z+ch*.78, gilt, gilt)
	}
	// 켈라 옆벽의 벽기둥 줄눈
	for x := 1.2; x < 3.7; x += .37 {
		m.Face(wall.Scale(.86), v3(x, 3.077, z), v3(x+.04, 3.077, z), v3(x+.04, 3.077, z+ch), v3(x, 3.077, z+ch))
	}
	m.SetMat(MatMarble)
	for _, y := range []float64{2.13, 2.376, 2.624, 2.87} {
		colG60(m, 3.92, y, z, ch, cr*.9, 2, 6, marble, marble)
	}
	peristyleG60(x0, y0, x1, y1, 10, 20, func(x, y float64) { colG60(m, x, y, z, ch, cr, 2, 6, marble, marble.Scale(1.02)) })
	// 엔타블러처(아키트레이브·부조 프리즈·덴틸 코니스)와 금도금 청동 기와 지붕
	m.Begin(2)
	ze := z + ch
	const eh = .18
	a := cr * 1.15
	m.Box(x0-a, y0-a, ze, x1+a, y1+a, ze+eh*.7, marble, marble)
	o := a + .05
	m.Box(x0-o, y0-o, ze+eh*.7, x1+o, y1+o, ze+eh, marble.Scale(1.02), marble)
	m.SetMat(MatFlat)
	fr := hexc(0xd9d3c4)
	m.Face(fr, v3(x1+a+.007, y0-a, ze+eh*.34), v3(x1+a+.007, y1+a, ze+eh*.34), v3(x1+a+.007, y1+a, ze+eh*.6), v3(x1+a+.007, y0-a, ze+eh*.6))
	m.Face(fr, v3(x0-a, y1+a+.007, ze+eh*.34), v3(x1+a, y1+a+.007, ze+eh*.34), v3(x1+a, y1+a+.007, ze+eh*.6), v3(x0-a, y1+a+.007, ze+eh*.6))
	dn := marble.Scale(.68)
	for x := x0 - a; x < x1+a-.02; x += .06 {
		m.Face(dn, v3(x, y1+a+.008, ze+eh*.62), v3(x+.03, y1+a+.008, ze+eh*.62), v3(x+.03, y1+a+.008, ze+eh*.7), v3(x, y1+a+.008, ze+eh*.7))
	}
	for y := y0 - a; y < y1+a-.02; y += .06 {
		m.Face(dn, v3(x1+a+.008, y, ze+eh*.62), v3(x1+a+.008, y+.03, ze+eh*.62), v3(x1+a+.008, y+.03, ze+eh*.7), v3(x1+a+.008, y, ze+eh*.7))
	}
	zr := ze + eh
	top := pedRoofG60(m, false, x0-o, y0-o, x1+o, y1+o, zr, .3, MatTile, gilt, marble, hexc(0xc9c6c0), .12)
	m.Begin(3)
	m.SetMat(MatMarble)
	pedFigG60(m, false, x1+o-.05, y0-o+.14, y1+o-.14, zr, .3, 9, hexc(0xfaf7f0), hexc(0xe9e2d2))
	// 용마루와 모서리의 금빛 조각(아크로테리온)
	m.SetMat(MatMetal)
	ym := (y0 + y1) / 2
	m.Box(x1+o-.05, ym-.05, top, x1+o, ym+.05, top+.04, marble, marble)
	figG60(m, x1+o-.025, ym, top+.04, .2, gilt)
	figG60(m, x0-o+.025, ym, top+.04, .2, gilt)
	for _, y := range []float64{y0 - o + .04, y1 + o - .04} {
		figG60(m, x1+o-.04, y, zr+.03, .15, gilt)
	}
	figG60(m, x0-o+.04, y1+o-.04, zr+.03, .15, gilt)
	// 계단 양옆 받침 위의 금빛 조각상과 군기
	for _, y := range []float64{1.1, 3.9} {
		m.SetMat(MatMarble)
		m.Box(4.6, y-.09, pz, 4.78, y+.09, pz+.2, marble.Scale(.92), marble)
		m.SetMat(MatMetal)
		figG60(m, 4.69, y, pz+.2, .3, gilt)
		m.SetMat(MatPlank)
		m.Rod(v3(4.42, y+.02, pz), v3(4.42, y+.02, pz+.62), .012, .01, 4, hexc(0x6a4a2a))
		m.SetMat(MatCloth)
		m.primBegin()
		m.Face(pc, v3(4.425, y-.06, pz+.6), v3(4.425, y+.1, pz+.6), v3(4.425, y+.1, pz+.44), v3(4.425, y-.06, pz+.44))
		m.primEnd()
		m.SetMat(MatMetal)
		m.Sphere(4.42, y+.02, pz+.64, .022, 5, gilt)
	}
}

// ---- 아테네: 아크로폴리스와 파르테논 ----

// atheniansWonderG60: 아테네 아크로폴리스(기원전 5세기 페리클레스의 재건). 남서쪽(필로파포스 언덕)에서 본 모습이라 x가 남, y가 서.
// 벼랑 위에 마름돌 성벽을 두른 바위 언덕, 남쪽의 파르테논(도리스식 8×17, 대리석 기와, 서쪽 페디먼트 군상),
// 북쪽의 에렉테이온(남쪽 카리아티드 현관), 서쪽 끝의 프로필라이아(도리스식 여섯 기둥과 양 날개)와
// 능보 위 아테나 니케 신전, 그 사이의 청동 아테나 프로마코스.
func atheniansWonderG60(m *Mesh, civ *CivData, pc RGB) {
	rock := hexc(0xa59c8a)
	poros := hexc(0xcdbf9f)
	marble := hexc(0xf4f0e6)
	tile := hexc(0xe6e2d6)
	tri, red, blue := hexc(0x26406e), hexc(0xa8382a), hexc(0x3a5f9a)
	const cx, cy, rx, ry, top = 2.45, 2.3, 1.45, 1.85, 1.05
	// 바위 언덕: 모서리가 둥근 긴 네모 고원, 가파른 벼랑, 위쪽의 성벽
	const n = 36
	edge := func(i int, d, j, z float64) V3 {
		a := 2 * math.Pi * float64(i) / n
		c, s := math.Cos(a), math.Sin(a)
		k := math.Pow(math.Pow(math.Abs(c), 3)+math.Pow(math.Abs(s), 3), -1./3)
		d += j * math.Sin(float64(i)*2.7+z*9)
		return v3(cx+c*(k*rx+d), cy+s*(k*ry+d), z)
	}
	lv := [][3]float64{{0, .3, .07}, {.36, .2, .06}, {.66, .07, .03}, {.76, 0, 0}}
	m.Begin(0)
	m.SetMat(MatRock)
	m.primBegin()
	for k := 1; k < len(lv); k++ {
		for i := 0; i < n; i++ {
			c := rock.Scale(.86 + .22*math.Abs(math.Sin(float64(i*7+k*3)*1.3)))
			m.Face(c, edge(i, lv[k-1][1], lv[k-1][2], lv[k-1][0]), edge(i+1, lv[k-1][1], lv[k-1][2], lv[k-1][0]),
				edge(i+1, lv[k][1], lv[k][2], lv[k][0]), edge(i, lv[k][1], lv[k][2], lv[k][0]))
		}
	}
	m.SetMat(MatCut)
	for i := 0; i < n; i++ {
		m.Face(poros.Scale(.92+.06*float64(i%2)), edge(i, 0, 0, .76), edge(i+1, 0, 0, .76), edge(i+1, 0, 0, top), edge(i, 0, 0, top))
	}
	m.SetMat(MatGround)
	for i := 0; i < n; i++ {
		m.Face(hexc(0xc9bea4), v3(cx, cy, top), edge(i, 0, 0, top), edge(i+1, 0, 0, top))
	}
	m.primEnd()
	// 서쪽 오름길(큰 계단)과 니케 능보
	m.Begin(1)
	m.SetMat(MatCut)
	for i := 0; i < 10; i++ {
		y := 4.12 + .078*float64(i)
		m.Box(2.1, y, 0, 2.8, y+.078, top-.095*float64(i+1), poros.Scale(.9), marble.Scale(.95))
	}
	m.Box(2.9, 4.1, .2, 3.38, 4.5, top, poros.Scale(.93), poros)
	m.SetMat(MatFlat)
	for z := .42; z < top-.05; z += .16 {
		m.Face(poros.Scale(.78), v3(2.9, 4.507, z), v3(3.38, 4.507, z), v3(3.38, 4.507, z+.012), v3(2.9, 4.507, z+.012))
		m.Face(poros.Scale(.78), v3(3.387, 4.1, z), v3(3.387, 4.5, z), v3(3.387, 4.5, z+.012), v3(3.387, 4.1, z+.012))
	}
	// 파르테논: 긴 축이 동서(y). x축으로 짜서 뒤집는다
	t := NewMesh()
	d := doricPeripteralG60(t, 1.0, 2.58, top, .13, 8, 17, .52, .037, 6, .14, .17, marble, tri, red, blue, tile, .13)
	t.Begin(3)
	t.SetMat(MatMarble)
	// 서쪽 페디먼트: 아테나와 포세이돈의 겨룸
	pedFigG60(t, false, d.x1+d.o-.05, d.y0-d.o+.08, d.y1+d.o-.08, d.zr, .17, 9, hexc(0xfbf8f0), hexc(0xe8cfa8))
	ymP := (d.y0 + d.y1) / 2
	t.SetMat(MatMetal)
	discG60(t, false, d.x1+d.o+.006, ymP, d.top+.05, .05, 7, hexc(0xe2b540))
	for _, y := range []float64{d.y0 - d.o + .03, d.y1 + d.o - .03} {
		t.Sphere(d.x1+d.o-.03, y, d.zr+.06, .03, 5, hexc(0xe2b540))
	}
	swapAppendG60(m, t)
	// 에렉테이온: 동서로 긴 몸채, 서쪽 벽의 반기둥과 창, 남쪽 카리아티드 현관, 북쪽 현관 지붕
	m.Begin(2)
	m.SetMat(MatMarble)
	const ex0, ey0, ex1, ey1, eh = 1.22, 1.85, 1.6, 2.6, .4
	m.Box(ex0, ey0, top, ex1, ey1, top+eh, marble.Scale(.96), marble)
	for i := 0; i < 6; i++ {
		colG60(m, ex0+.03+.064*float64(i), ey0-.07, top, eh-.05, .017, 1, 5, marble, marble)
	}
	m.Box(ex0-.01, ey0-.1, top+eh-.05, ex1+.01, ey0, top+eh, marble, marble)
	pedRoofG60(m, true, ex0-.03, ey0-.12, ex1+.03, ey1+.03, top+eh, .1, MatTile, tile, marble, marble.Scale(.92), .11)
	m.Box(ex0-.24, 2.3, top-.02, ex0, 2.62, top+eh-.06, marble.Scale(.95), marble)
	m.SetMat(MatTile)
	m.GableX(ex0-.26, 2.28, ex0, 2.64, top+eh-.06, .08, .01, tile, marble)
	m.SetMat(MatFlat)
	for i := 0; i < 4; i++ {
		x := ex0 + .04 + .1*float64(i)
		m.Face(marble.Scale(1.04), v3(x-.014, ey1+.008, top+.14), v3(x+.014, ey1+.008, top+.14), v3(x+.014, ey1+.008, top+eh-.03), v3(x-.014, ey1+.008, top+eh-.03))
		if i < 3 {
			m.Face(hexc(0x2a2620), v3(x+.03, ey1+.008, top+.2), v3(x+.07, ey1+.008, top+.2), v3(x+.07, ey1+.008, top+.31), v3(x+.03, ey1+.008, top+.31))
		}
	}
	m.Face(marble.Scale(.8), v3(ex0, ey1+.008, top+.13), v3(ex1, ey1+.008, top+.13), v3(ex1, ey1+.008, top+.145), v3(ex0, ey1+.008, top+.145))
	// 카리아티드 현관: 낮은 난간벽 위 처녀상 여섯이 지붕을 인다
	m.SetMat(MatMarble)
	m.Box(ex1, 2.28, top, ex1+.2, 2.58, top+.15, marble.Scale(.95), marble)
	kore := hexc(0xf0e2c8)
	for _, p := range [][2]float64{{ex1 + .17, 2.31}, {ex1 + .17, 2.39}, {ex1 + .17, 2.47}, {ex1 + .17, 2.55}, {ex1 + .08, 2.31}, {ex1 + .08, 2.55}} {
		figG60(m, p[0], p[1], top+.15, .2, kore)
	}
	m.Box(ex1, 2.27, top+.35, ex1+.21, 2.59, top+.39, marble, marble)
	// 아테나의 올리브 나무와 큰 제단
	treeG60(m, 1.42, 2.88, top, .55, hexc(0x7d9060))
	m.SetMat(MatCut)
	m.Box(2.0, 1.2, top, 2.3, 1.42, top+.1, poros, poros)
	// 프로필라이아: 가운데 문간채(서쪽 도리스식 여섯 기둥과 박공), 앞으로 나온 양 날개(북쪽이 피나코테케)
	m.Begin(2)
	m.SetMat(MatMarble)
	const ph = .44
	m.Box(2.05, 3.5, top, 2.11, 3.9, top+ph, marble.Scale(.95), marble)
	m.Box(2.79, 3.5, top, 2.85, 3.9, top+ph, marble.Scale(.95), marble)
	m.Box(2.05, 3.66, top, 2.85, 3.72, top+ph, marble.Scale(.93), marble)
	m.SetMat(MatFlat)
	for i := 0; i < 5; i++ {
		x := 2.45 + []float64{-.27, -.14, 0, .14, .27}[i]
		w := []float64{.035, .045, .06, .045, .035}[i]
		m.Face(hexc(0x1e1a16), v3(x-w, 3.727, top), v3(x+w, 3.727, top), v3(x+w, 3.727, top+ph*.78), v3(x-w, 3.727, top+ph*.78))
	}
	m.SetMat(MatMarble)
	for i := 0; i < 6; i++ {
		colG60(m, 2.09+.144*float64(i), 3.9, top, ph, .034, 0, 6, marble, marble)
	}
	m.Box(2.03, 3.5, top+ph, 2.87, 3.94, top+ph+.1, marble, marble)
	m.SetMat(MatFlat)
	m.Face(red, v3(2.03, 3.947, top+ph+.035), v3(2.87, 3.947, top+ph+.035), v3(2.87, 3.947, top+ph+.045), v3(2.03, 3.947, top+ph+.045))
	triglyphRowG60(m, false, 3.947, 2.03, 2.87, top+ph+.048, top+ph+.088, 11, tri)
	pedRoofG60(m, true, 2.0, 3.47, 2.9, 3.97, top+ph+.1, .13, MatTile, tile, marble, blue, .13)
	m.SetMat(MatMarble)
	for _, w := range [][2]float64{{1.62, 2.03}, {2.87, 3.26}} {
		m.Box(w[0], 3.72, top, w[1], 4.12, top+.34, marble.Scale(.95), marble)
		m.SetMat(MatTile)
		m.Hip(w[0], 3.72, w[1], 4.12, top+.34, .09, .03, .3, tile)
		m.SetMat(MatMarble)
	}
	for _, y := range []float64{3.96, 4.03, 4.1} {
		colG60(m, 2.06, y, top, .3, .02, 0, 5, marble, marble)
	}
	m.Box(2.03, 3.92, top+.3, 2.09, 4.12, top+.34, marble, marble)
	// 아테나 니케 신전: 능보 위의 작은 이오니아식 네 기둥 신전
	m.Box(3.03, 4.18, top, 3.27, 4.36, top+.24, marble.Scale(.95), marble)
	for i := 0; i < 4; i++ {
		colG60(m, 3.05+.066*float64(i), 4.42, top, .24, .014, 1, 5, marble, marble)
	}
	m.Box(3.02, 4.16, top+.24, 3.28, 4.45, top+.28, marble, marble)
	pedRoofG60(m, true, 3.0, 4.14, 3.3, 4.47, top+.28, .06, MatTile, tile, marble, blue, 0)
	// 아테나 프로마코스: 창과 방패를 든 큰 청동상
	m.Begin(3)
	m.SetMat(MatCut)
	px, py := 2.2, 2.98
	m.Box(px-.09, py-.09, top, px+.09, py+.09, top+.14, poros, marble)
	m.SetMat(MatMetal)
	bz := hexc(0x9a7a3a)
	figG60(m, px, py, top+.14, .42, bz)
	m.Rod(v3(px+.07, py+.03, top+.14), v3(px+.07, py+.03, top+.66), .008, .006, 4, bz)
	m.Cone(px+.07, py+.03, top+.66, .05, .014, 4, hexc(0xe2b540))
	discG60(m, true, py+.07, px-.05, top+.3, .06, 7, hexc(0xc79a40))
	m.Rod(v3(px, py, top+.56), v3(px, py, top+.63), .02, .004, 4, hexc(0xe2b540))
	// 벼랑 아래의 사이프러스와 올리브, 능보에 건 깃
	cypressG60(m, 4.5, 3.75, 0, .7)
	cypressG60(m, 4.62, 1.15, 0, .6)
	cypressG60(m, 1.1, 4.6, 0, .65)
	treeG60(m, 4.45, 2.4, 0, .8, hexc(0x7d9060))
	treeG60(m, 3.9, 4.55, 0, .7, hexc(0x7d9060))
	m.SetMat(MatPlank)
	m.Rod(v3(3.33, 4.45, top), v3(3.33, 4.45, top+.5), .01, .008, 4, hexc(0x6a4a2a))
	m.SetMat(MatCloth)
	m.primBegin()
	m.Face(pc, v3(3.33, 4.45, top+.5), v3(3.5, 4.45, top+.46), v3(3.5, 4.45, top+.34), v3(3.33, 4.45, top+.36))
	m.primEnd()
}

// ---- 스파르타: 아르테미스 오르티아 성소 ----

// spartansWonderG60: 스파르타 아르테미스 오르티아 성소(에우로타스 강가 림나이). x가 동쪽.
// 기원전 6세기의 작은 도리스식 신전(안타 사이 기둥 둘, 채색 테라코타 지붕과 라코니아식 원반 아크로테리온, 사자를 그린 박공),
// 신전 동쪽에 가로로 긴 큰 제단, 3세기에 제단을 말굽 꼴로 에워싼 돌 관람석(신전 정면이 무대 자리), 낫을 박은 봉헌 비석, 강가 갈대.
func spartansWonderG60(m *Mesh, civ *CivData, pc RGB) {
	lime := hexc(0xdcd2b6)
	seat := hexc(0xc9c2b0)
	terra := hexc(0xa9563a)
	tri, red := hexc(0x2a2a30), hexc(0xa8382a)
	water := hexc(0x4a7a8e)
	// 강가 늪지의 땅, 동쪽 가장자리의 에우로타스 강
	m.Begin(0)
	groundG60(m, .1, .1, 4.9, 4.9, .03, .45, MatGround, hexc(0xa89c74))
	m.SetMat(MatFlat)
	m.primBegin()
	m.Face(water, v3(4.5, .58, .036), v3(4.9, .58, .036), v3(4.9, 4.42, .036), v3(4.5, 4.42, .036))
	m.Face(water.Scale(1.15), v3(4.6, .9, .038), v3(4.72, .9, .038), v3(4.76, 4.1, .038), v3(4.64, 4.1, .038))
	m.primEnd()
	m.SetMat(MatGround)
	m.Box(4.42, .56, 0, 4.5, 4.44, .07, hexc(0x8a8058), hexc(0x97905e))
	// 성역 담(뒤쪽 두 변)
	m.Begin(1)
	m.SetMat(MatStone)
	m.Box(.2, .72, 0, .32, 4.28, .3, lime.Scale(.8), lime.Scale(.9))
	m.Box(.72, .2, 0, 4.0, .32, .3, lime.Scale(.8), lime.Scale(.9))
	// 신전: 두 단 기단, 켈라와 안타, 안타 사이 도리스 기둥 둘
	const x0, y0, x1, y1 = .52, 2.14, 1.72, 2.86
	const cr, ch = .05, .62
	m.SetMat(MatCut)
	z := stepsG60(m, x0-.12, y0-.1, x1+.1, y1+.1, .03, 2, .05, .06, lime.Scale(.95))
	m.Box(x0-.04, y0, z, 1.5, y1, z+ch, lime, lime)
	m.Box(1.5, y0, z, x1+.02, y0+.09, z+ch, lime, lime)
	m.Box(1.5, y1-.09, z, x1+.02, y1, z+ch, lime, lime)
	m.SetMat(MatFlat)
	m.Face(hexc(0x1c1612), v3(1.507, 2.37, z), v3(1.507, 2.63, z), v3(1.507, 2.63, z+ch*.78), v3(1.507, 2.37, z+ch*.78))
	m.Face(hexc(0x5a3a22), v3(1.514, 2.37, z), v3(1.514, 2.43, z), v3(1.514, 2.43, z+ch*.78), v3(1.514, 2.37, z+ch*.78))
	m.Face(hexc(0x5a3a22), v3(1.514, 2.57, z), v3(1.514, 2.63, z), v3(1.514, 2.63, z+ch*.78), v3(1.514, 2.57, z+ch*.78))
	// 벽 아랫단의 세운 돌(오르토스타트)
	m.Face(lime.Scale(.84), v3(x0-.04, y1+.007, z+.16), v3(1.74, y1+.007, z+.16), v3(1.74, y1+.007, z+.175), v3(x0-.04, y1+.007, z+.175))
	m.SetMat(MatCut)
	for _, y := range []float64{2.38, 2.62} {
		colG60(m, x1-.03, y, z, ch, cr, 0, 8, lime, lime)
	}
	m.Begin(2)
	o := doricEntabG60(m, x0, y0+.04, x1-.03, y1-.04, z+ch, .15, cr, 4, 6, lime, tri, red)
	zr := z + ch + .15
	top := pedRoofG60(m, false, x0-o, y0+.04-o, x1-.03+o, y1-.04+o, zr, .2, MatTile, terra, lime, hexc(0xe4cf96), .1)
	// 박공의 마주 본 사자 한 쌍과 가운데 원반, 용마루 끝의 큰 채색 원반(라코니아식)
	m.Begin(3)
	m.SetMat(MatFlat)
	xf := x1 - .03 + o
	for _, s := range []float64{-1, 1} {
		m.Box(xf-.05, 2.5+s*.08, zr, xf-.02, 2.5+s*.26, zr+.06, hexc(0x8a4a2a), hexc(0x8a4a2a))
		m.Box(xf-.05, 2.5+s*.08, zr+.06, xf-.02, 2.5+s*.14, zr+.1, hexc(0x8a4a2a), hexc(0x8a4a2a))
	}
	discG60(m, false, xf+.008, 2.5, top+.07, .1, 10, hexc(0xe8dcc0))
	discG60(m, false, xf+.016, 2.5, top+.07, .072, 10, red)
	discG60(m, false, xf+.024, 2.5, top+.07, .04, 8, hexc(0x24242a))
	for _, y := range []float64{y0 + .04 - o + .03, y1 - .04 + o - .03} {
		discG60(m, false, xf+.008, y, zr+.05, .04, 6, terra.Scale(1.1))
	}
	// 큰 제단: 신전 정면과 나란한 긴 돌 제단, 불과 재
	m.Begin(2)
	m.SetMat(MatCut)
	m.Box(2.24, 1.84, .03, 2.62, 3.16, .1, lime.Scale(.88), lime.Scale(.95))
	m.Box(2.3, 1.9, .1, 2.56, 3.1, .3, lime.Scale(.9), hexc(0x8a8478))
	m.Box(2.28, 1.88, .3, 2.58, 3.12, .33, lime, hexc(0x7a756c))
	m.SetMat(MatFlat)
	for _, y := range []float64{2.2, 2.5, 2.8} {
		m.Glow(hexc(0xff8a20), v3(2.43, y-.07, .33), v3(2.43, y+.07, .33), v3(2.43, y, .52))
		m.Glow(hexc(0xffd060), v3(2.39, y, .33), v3(2.47, y, .33), v3(2.43, y, .45))
	}
	if civ.heritageYear >= 200 {
		// 말굽 꼴 관람석: 제단을 에워싸고 신전 쪽으로 열린 다섯 단, 바깥 옹벽
		const cx, cy = 2.85, 2.5
		a0, a1 := -125*math.Pi/180, 125*math.Pi/180
		m.Begin(1)
		m.SetMat(MatFlat)
		m.Lathe(cx, cy, .03, .012, [][2]float64{{0, .9}, {1, .9}}, 24, hexc(0xc8bc98), true)
		m.SetMat(MatCut)
		for k := 0; k < 5; k++ {
			r0 := .86 + .115*float64(k)
			arcBoxG60(m, cx, cy, r0, r0+.115, .03, .1+.075*float64(k+1), a0, a1, 28, seat.Scale(.82), seat.Scale(1-.02*float64(k%2)))
		}
		m.SetMat(MatStone)
		arcBoxG60(m, cx, cy, 1.435, 1.52, .03, .56, a0, a1, 28, lime.Scale(.82), lime.Scale(.95))
		m.SetMat(MatFlat)
		// 관람석을 가르는 계단 통로와 바깥 벽의 아치 벽감
		for _, ad := range []float64{-90, -45, 0, 45, 90} {
			a := ad * math.Pi / 180
			c, s := math.Cos(a), math.Sin(a)
			px, py := -s*.03, c*.03
			m.Face(hexc(0xece4cc), v3(cx+c*.86-px, cy+s*.86-py, .19), v3(cx+c*.86+px, cy+s*.86+py, .19),
				v3(cx+c*1.43+px, cy+s*1.43+py, .49), v3(cx+c*1.43-px, cy+s*1.43-py, .49))
		}
		for i := 0; i < 14; i++ {
			a := a0 + (a1-a0)*(float64(i)+.5)/14
			if math.Cos(a)+math.Sin(a) < .2 {
				continue
			}
			c, s := math.Cos(a), math.Sin(a)
			px, py := -s*.07, c*.07
			r := 1.53
			m.Face(lime.Scale(.5), v3(cx+c*r-px, cy+s*r-py, .05), v3(cx+c*r+px, cy+s*r+py, .05), v3(cx+c*r+px, cy+s*r+py, .3),
				v3(cx+c*r, cy+s*r, .37), v3(cx+c*r-px, cy+s*r-py, .3))
		}

	} else {
		// Open classical sanctuary with two groups of offerings.
		m.Begin(2)
		m.SetMat(MatCut)
		for _, y := range []float64{1.22, 3.77} {
			m.Box(2.22, y-.15, .03, 3.73, y+.15, .16, lime, lime)
			for i := 0; i < 6; i++ {
				x := 2.35 + .244*float64(i)
				m.SetMat(MatMetal)
				m.Lathe(x, y, .16, .23, [][2]float64{{0, .082}, {.15, .046}, {.45, .085}, {.83, .102}, {1, .064}}, 9, ternRGB(i%2 == 0, terra, hexc(0x7d8c72)), true)
			}
			m.SetMat(MatCut)
		}

	}
	// 낫을 박은 봉헌 비석(소년 경기 우승자), 향로 받침
	m.Begin(3)
	m.SetMat(MatCut)
	for i, p := range [][2]float64{{.75, 3.3}, {1.05, 3.36}, {1.35, 3.3}, {1.0, 1.72}, {1.35, 1.66}} {
		h := .2 + .04*float64(i%3)
		m.Box(p[0]-.04, p[1]-.025, .03, p[0]+.04, p[1]+.025, .03+h, lime.Scale(.9), lime)
		m.Pyramid(p[0]-.04, p[1]-.025, p[0]+.04, p[1]+.025, .03+h, .04, lime)
		m.SetMat(MatMetal)
		m.primBegin()
		m.Face(hexc(0x5a5a60), v3(p[0]-.02, p[1]+.03, .03+h*.5), v3(p[0]+.02, p[1]+.03, .03+h*.62), v3(p[0]+.025, p[1]+.03, .03+h*.85), v3(p[0]+.005, p[1]+.03, .03+h*.7))
		m.primEnd()
		m.SetMat(MatCut)
	}
	// 강가 갈대와 버드나무
	m.SetMat(MatLeaf)
	for i := 0; i < 13; i++ {
		y := .75 + .28*float64(i)
		x := 4.44 + .03*math.Sin(float64(i)*1.9)
		for k := 0; k < 3; k++ {
			dx, dy := .03*math.Cos(float64(k)*2.1+float64(i)), .04*math.Sin(float64(k)*2.1+float64(i))
			m.Cone(x+dx, y+dy, .05, .2+.05*float64((i+k)%3), .018, 3, hexc(0x7f9a4a).Scale(.9+.1*float64(k%2)))
		}
	}
	treeG60(m, .7, .75, .03, 1.2, hexc(0x6f9450))
	treeG60(m, 3.75, .6, .03, 1.0, hexc(0x6f9450))
	treeG60(m, .65, 4.3, .03, .9, hexc(0x7d9060))
	// 제단 옆 장대의 깃
	m.SetMat(MatPlank)
	m.Rod(v3(2.1, 1.6, .03), v3(2.1, 1.6, .75), .012, .009, 4, hexc(0x6a4a2a))
	m.SetMat(MatCloth)
	m.primBegin()
	m.Face(pc, v3(2.1, 1.6, .73), v3(2.1, 1.82, .68), v3(2.1, 1.82, .54), v3(2.1, 1.6, .56))
	m.primEnd()
}

// ---- 마케도니아: 아이가이 궁전 ----

// macedoniansWonderG60: 아이가이(베르기나) 궁전(필리포스 2세, 기원전 4세기 중엽). x가 북, y가 동.
// 한 변에 도리스 기둥 열여섯씩 두른 큰 네모 안뜰, 동쪽 정면 가운데의 2층 프로필론(아래 도리스·위 이오니아 반기둥과 가짜 창, 박공),
// 그 양옆의 도리스식 스토아, 프로필론 남쪽 동익랑의 둥근 방(톨로스), 평야를 내려다보는 북쪽 베란다. 위층 높이·지붕 꼴은 복원안에 따른 추정.
func macedoniansWonderG60(m *Mesh, civ *CivData, pc RGB) {
	stucco := hexc(0xf1ecdf)
	poros := hexc(0xd3c7aa)
	tile := hexc(0xb5643f)
	tri, red, blue := hexc(0x26406e), hexc(0xa33a2c), hexc(0x3a5f9a)
	dark := hexc(0x1e1a16)
	gold := hexc(0xe2b540)
	const tz = .22
	// 비탈을 깎아 돋운 대지와 옹벽, 정면 계단
	m.Begin(0)
	m.SetMat(MatStone)
	m.Box(.25, .3, 0, 4.86, 4.8, tz, poros.Scale(.78), hexc(0xc9bc9c))
	m.SetMat(MatCut)
	for i := 0; i < 4; i++ {
		m.Box(1.95, 4.8, 0, 2.8, 4.8+.04*float64(4-i), tz*float64(i+1)/5, poros.Scale(.9), stucco.Scale(.95))
	}
	// 안뜰 바닥
	m.SetMat(MatGround)
	m.primBegin()
	m.Face(hexc(0xcbbb92), v3(1.3, 1.35, tz+.004), v3(3.45, 1.35, tz+.004), v3(3.45, 3.45, tz+.004), v3(1.3, 3.45, tz+.004))
	m.primEnd()
	// 안뜰을 두른 네 익랑(연회실들)
	m.Begin(1)
	m.SetMat(MatPlaster)
	zw := tz + .6
	for _, w := range [][4]float64{{.45, .5, 4.3, 1.35}, {.45, 3.45, 4.3, 4.3}, {.45, .5, 1.3, 4.3}, {3.45, .5, 4.3, 4.3}} {
		m.Box(w[0], w[1], tz, w[2], w[3], zw-.03, stucco, stucco)
	}
	// 안뜰 벽의 문과 붉은 허리띠
	m.SetMat(MatFlat)
	for i := 0; i < 7; i++ {
		u := 1.5 + .3*float64(i)
		m.Face(dark, v3(u-.05, 1.357, tz), v3(u+.05, 1.357, tz), v3(u+.05, 1.357, tz+.3), v3(u-.05, 1.357, tz+.3))
		m.Face(dark, v3(1.307, u+.02, tz), v3(1.307, u+.12, tz), v3(1.307, u+.12, tz+.3), v3(1.307, u+.02, tz+.3))
	}
	m.Face(red, v3(1.3, 1.356, tz+.34), v3(3.45, 1.356, tz+.34), v3(3.45, 1.356, tz+.37), v3(1.3, 1.356, tz+.37))
	m.Face(red, v3(1.306, 1.35, tz+.34), v3(1.306, 3.45, tz+.34), v3(1.306, 3.45, tz+.37), v3(1.306, 1.35, tz+.37))
	// 안뜰 열주: 한 변에 도리스 기둥 열여섯
	m.SetMat(MatCut)
	const px0, py0, px1, py1 = 1.5, 1.55, 3.25, 3.25
	peristyleG60(px0, py0, px1, py1, 16, 16, func(x, y float64) { colG60(m, x, y, tz, .44, .024, 0, 5, stucco, stucco) })
	for _, b := range [][4]float64{{px0 - .03, py0 - .03, px1 + .03, py0 + .03}, {px0 - .03, py1 - .03, px1 + .03, py1 + .03},
		{px0 - .03, py0 - .03, px0 + .03, py1 + .03}, {px1 - .03, py0 - .03, px1 + .03, py1 + .03}} {
		m.Box(b[0], b[1], tz+.44, b[2], b[3], tz+.5, stucco, stucco)
	}
	m.Begin(2)
	m.SetMat(MatTile)
	ringRoofG60(m, [4]float64{.4, .45, 4.35, 4.35}, [4]float64{.87, .92, 3.88, 3.88}, [4]float64{px0 + .05, py0 + .05, px1 - .05, py1 - .05}, zw, zw+.22, tz+.5, tile)
	// 북쪽 베란다: 평야 쪽으로 열린 긴 주랑
	m.Begin(1)
	m.SetMat(MatCut)
	for y := .62; y < 4.25; y += .24 {
		colG60(m, 4.7, y, tz, .4, .028, 0, 5, stucco, stucco)
	}
	m.Box(4.65, .5, tz+.4, 4.75, 4.3, tz+.46, stucco, stucco)
	m.SetMat(MatFlat)
	for y := .8; y < 4.2; y += .48 {
		m.Face(dark, v3(4.307, y-.05, tz), v3(4.307, y+.05, tz), v3(4.307, y+.05, tz+.28), v3(4.307, y-.05, tz+.28))
	}
	m.Begin(2)
	m.SetMat(MatTile)
	m.primBegin()
	m.Face(tile.Scale(.97), v3(4.3, .46, zw-.02), v3(4.3, 4.34, zw-.02), v3(4.79, 4.34, tz+.47), v3(4.79, .46, tz+.47))
	m.Face(tile.Scale(.6), v3(4.79, .46, tz+.47), v3(4.79, 4.34, tz+.47), v3(4.79, 4.34, tz+.44), v3(4.79, .46, tz+.44))
	m.primEnd()
	// 동익랑 위층과 맞배지붕
	m.Begin(1)
	m.SetMat(MatPlaster)
	z2 := tz + 1.0
	m.Box(.45, 3.56, zw-.03, 4.3, 4.3, z2, stucco, stucco)
	m.Begin(2)
	zr2 := pedRoofG60(m, false, .4, 3.51, 4.35, 4.35, z2, .2, MatTile, tile, stucco, stucco.Scale(.95), 0)
	// 정면 스토아: 프로필론 양옆의 도리스 열주와 달개지붕, 위층의 이오니아 벽기둥과 창
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(.45, 4.3, 0, 4.3, 4.58, tz+.02, poros.Scale(.9), stucco.Scale(.96))
	for x := .58; x < 4.25; x += .19 {
		if x > 1.85 && x < 2.9 {
			continue
		}
		colG60(m, x, 4.5, tz+.02, .46, .033, 0, 6, stucco, stucco)
	}
	for _, s := range [][2]float64{{.47, 1.93}, {2.82, 4.28}} {
		m.Box(s[0], 4.45, tz+.48, s[1], 4.55, tz+.57, stucco, stucco)
		m.SetMat(MatFlat)
		m.Face(red, v3(s[0], 4.557, tz+.515), v3(s[1], 4.557, tz+.515), v3(s[1], 4.557, tz+.525), v3(s[0], 4.557, tz+.525))
		triglyphRowG60(m, false, 4.557, s[0], s[1], tz+.528, tz+.565, 17, tri)
		m.SetMat(MatTile)
		m.primBegin()
		m.Face(tile, v3(s[0], 4.3, tz+.68), v3(s[1], 4.3, tz+.68), v3(s[1], 4.6, tz+.58), v3(s[0], 4.6, tz+.58))
		m.Face(tile.Scale(.6), v3(s[0], 4.6, tz+.58), v3(s[1], 4.6, tz+.58), v3(s[1], 4.6, tz+.55), v3(s[0], 4.6, tz+.55))
		m.primEnd()
		m.SetMat(MatFlat)
		// 아래층 벽의 붉은 허리벽과 문, 위층 창
		m.Face(red, v3(s[0], 4.307, tz+.02), v3(s[1], 4.307, tz+.02), v3(s[1], 4.307, tz+.16), v3(s[0], 4.307, tz+.16))
		for x := s[0] + .13; x < s[1]-.05; x += .24 {
			m.Face(dark, v3(x-.04, 4.307, tz+.02), v3(x+.04, 4.307, tz+.02), v3(x+.04, 4.307, tz+.3), v3(x-.04, 4.307, tz+.3))
			m.Face(hexc(0x3a3a40), v3(x-.035, 4.307, tz+.76), v3(x+.035, 4.307, tz+.76), v3(x+.035, 4.307, tz+.9), v3(x-.035, 4.307, tz+.9))
			m.Face(stucco.Scale(.86), v3(x+.1, 4.307, tz+.69), v3(x+.125, 4.307, tz+.69), v3(x+.125, 4.307, tz+.96), v3(x+.1, 4.307, tz+.96))
		}
		m.Face(blue, v3(s[0], 4.307, tz+.96), v3(s[1], 4.307, tz+.96), v3(s[1], 4.307, tz+.985), v3(s[0], 4.307, tz+.985))
		m.SetMat(MatCut)
	}
	// 북쪽 벽 위층 띠(동익랑 북쪽 마구리의 창)
	m.SetMat(MatFlat)
	for _, y := range []float64{3.75, 4.05} {
		m.Face(hexc(0x3a3a40), v3(4.307, y-.04, tz+.74), v3(4.307, y+.04, tz+.74), v3(4.307, y+.04, tz+.88), v3(4.307, y-.04, tz+.88))
	}
	// 프로필론: 아래 도리스 기둥 넷과 세 통로, 위 이오니아 반기둥과 가짜 창, 박공의 금빛 별
	m.Begin(2)
	m.SetMat(MatCut)
	const gx0, gx1, gy = 1.95, 2.8, 4.72
	m.Box(gx0-.05, 4.3, 0, gx1+.05, gy+.07, tz+.02, poros.Scale(.9), stucco.Scale(.96))
	m.Box(gx0, 4.3, tz, gx0+.07, gy-.06, tz+.52, stucco, stucco)
	m.Box(gx1-.07, 4.3, tz, gx1, gy-.06, tz+.52, stucco, stucco)
	m.Box(gx0, 4.3, tz, gx1, 4.38, tz+.52, stucco.Scale(.95), stucco)
	m.SetMat(MatFlat)
	for i, x := range []float64{2.13, 2.375, 2.62} {
		w := ternF(i == 1, .075, .055)
		m.Face(dark, v3(x-w, 4.387, tz+.02), v3(x+w, 4.387, tz+.02), v3(x+w, 4.387, tz+.42), v3(x-w, 4.387, tz+.42))
	}
	m.SetMat(MatCut)
	for i := 0; i < 4; i++ {
		colG60(m, gx0+.06+(gx1-gx0-.12)*float64(i)/3, gy, tz+.02, .5, .045, 0, 8, stucco, stucco)
	}
	m.Box(gx0-.02, 4.3, tz+.52, gx1+.02, gy+.05, tz+.63, stucco, stucco)
	m.SetMat(MatFlat)
	m.Face(red, v3(gx0-.02, gy+.057, tz+.56), v3(gx1+.02, gy+.057, tz+.56), v3(gx1+.02, gy+.057, tz+.572), v3(gx0-.02, gy+.057, tz+.572))
	triglyphRowG60(m, false, gy+.057, gx0-.02, gx1+.02, tz+.575, tz+.625, 9, tri)
	triglyphRowG60(m, true, gx1+.027, 4.32, gy+.05, tz+.575, tz+.625, 5, tri)
	m.SetMat(MatPlaster)
	z3 := tz + 1.1
	m.Box(gx0, 4.3, tz+.63, gx1, gy+.03, z3, stucco, stucco)
	m.SetMat(MatFlat)
	for i := 0; i < 4; i++ {
		x := gx0 + .04 + (gx1-gx0-.08)*float64(i)/3
		m.Box(x-.025, gy+.03, tz+.63, x+.025, gy+.05, z3-.05, stucco.Scale(1.03), stucco)
		if i < 3 {
			xm := x + (gx1-gx0-.08)/6
			m.Face(hexc(0x40444e), v3(xm-.06, gy+.037, tz+.74), v3(xm+.06, gy+.037, tz+.74), v3(xm+.06, gy+.037, tz+.98), v3(xm-.06, gy+.037, tz+.98))
			m.Face(stucco.Scale(.8), v3(xm-.005, gy+.044, tz+.74), v3(xm+.005, gy+.044, tz+.74), v3(xm+.005, gy+.044, tz+.98), v3(xm-.005, gy+.044, tz+.98))
		}
	}
	m.Box(gx0-.02, 4.3, z3-.05, gx1+.02, gy+.07, z3, stucco, stucco)
	m.Face(hexc(0x40444e), v3(gx1+.007, 4.45, tz+.74), v3(gx1+.007, 4.58, tz+.74), v3(gx1+.007, 4.58, tz+.98), v3(gx1+.007, 4.45, tz+.98))
	ztop := pedRoofG60(m, true, gx0-.06, 3.6, gx1+.06, gy+.11, z3, .2, MatTile, tile, stucco, blue, 0)
	m.Begin(3)
	m.SetMat(MatMetal)
	gm := (gx0 + gx1) / 2
	sy := gy + .11 - .042
	discG60(m, true, sy, gm, z3+.085, .04, 8, gold)
	m.primBegin()
	for i := 0; i < 8; i++ {
		a := math.Pi / 4 * float64(i)
		c, s := math.Cos(a), math.Sin(a)
		m.Face(gold, v3(gm+c*.075, sy+.002, z3+.085+s*.075), v3(gm-s*.018, sy+.002, z3+.085+c*.018), v3(gm+s*.018, sy+.002, z3+.085-c*.018))
	}
	m.primEnd()
	m.Sphere(gm, gy+.09, ztop+.04, .035, 6, gold)
	// 톨로스: 동익랑 지붕 위로 솟은 둥근 방의 원뿔 지붕
	m.Begin(3)
	m.SetMat(MatPlaster)
	const hx, hy = 1.3, 3.93
	m.Lathe(hx, hy, z2-.05, .36, [][2]float64{{0, .36}, {1, .36}}, 16, stucco, false)
	m.SetMat(MatFlat)
	m.Lathe(hx, hy, z2+.24, .03, [][2]float64{{0, .365}, {1, .365}}, 16, blue, false)
	m.SetMat(MatTile)
	m.Lathe(hx, hy, z2+.3, .3, [][2]float64{{0, .41}, {.6, .2}, {1, 0}}, 16, tile.Scale(1.05), false)
	m.SetMat(MatMetal)
	m.Sphere(hx, hy, z2+.63, .035, 6, gold)
	_ = zr2
	// 정면 모서리 장대의 깃
	for _, x := range []float64{.52, 4.22} {
		m.SetMat(MatPlank)
		m.Rod(v3(x, 4.66, tz), v3(x, 4.66, tz+.95), .012, .009, 4, hexc(0x6a4a2a))
		m.SetMat(MatCloth)
		m.primBegin()
		m.Face(pc, v3(x, 4.66, tz+.93), v3(x+.2, 4.66, tz+.88), v3(x+.2, 4.66, tz+.74), v3(x, 4.66, tz+.76))
		m.primEnd()
	}
}

// rowG60: 한 면에 같은 네모를 n개 고르게 늘어놓는다(창·문·벽기둥). swap이 false면 y 고정 면(+y)에 x 방향으로, true면 x 고정 면(+x)에 y 방향으로.
func rowG60(m *Mesh, swap bool, fix, a0, a1, z0, z1 float64, n int, w float64, c RGB) {
	for i := 0; i < n; i++ {
		u := a0 + (a1-a0)*(float64(i)+.5)/float64(n)
		if swap {
			m.Face(c, v3(fix, u-w/2, z0), v3(fix, u+w/2, z0), v3(fix, u+w/2, z1), v3(fix, u-w/2, z1))
		} else {
			m.Face(c, v3(u-w/2, fix, z0), v3(u+w/2, fix, z0), v3(u+w/2, fix, z1), v3(u-w/2, fix, z1))
		}
	}
}

// merlonRowG60: 계단 꼴 총안(레반트·팔미라식 톱니 장식) 한 줄. alongX면 x 방향으로 a0~a1, fix는 가운데 선.
func merlonRowG60(m *Mesh, alongX bool, fix, a0, a1, z, w, h float64, n int, c RGB) {
	for i := 0; i < n; i++ {
		u := a0 + (a1-a0)*(float64(i)+.5)/float64(n)
		if alongX {
			m.Box(u-w/2, fix-.03, z, u+w/2, fix+.03, z+h*.5, c, c)
			m.Box(u-w/4, fix-.03, z+h*.5, u+w/4, fix+.03, z+h, c, c)
		} else {
			m.Box(fix-.03, u-w/2, z, fix+.03, u+w/2, z+h*.5, c, c)
			m.Box(fix-.03, u-w/4, z+h*.5, fix+.03, u+w/4, z+h, c, c)
		}
	}
}

// cavettoG60: 이집트풍 오목 코니스(위로 벌어지는 띠와 덮개 판)
func cavettoG60(m *Mesh, x0, y0, x1, y1, z, h, o float64, c RGB) {
	m.primBegin()
	a := [4]V3{v3(x0, y0, z), v3(x1, y0, z), v3(x1, y1, z), v3(x0, y1, z)}
	b := [4]V3{v3(x0-o, y0-o, z+h), v3(x1+o, y0-o, z+h), v3(x1+o, y1+o, z+h), v3(x0-o, y1+o, z+h)}
	for i := 0; i < 4; i++ {
		k := (i + 1) % 4
		m.Face(c.Scale(1.04), a[i], a[k], b[k], b[i])
	}
	m.primEnd()
	m.Box(x0-o, y0-o, z+h, x1+o, y1+o, z+h+.04, c, c)
}

// ---- 트라키아: 카잔락 고분 ----

// thraciansWonderG60: 카잔락의 트라키아 무덤(기원전 4세기 말~3세기 초).
// 풀 덮인 봉분 속의 벽돌 무덤: 좁은 널길(드로모스), 네모난 앞방, 벌집 꼴(종 모양) 둥근 널방.
// 속이 보이도록 봉분 앞쪽을 걷어 낸 단면 표현이고, 널방 한쪽을 터서 벽화(폼페이 붉은 띠, 잔치 장면 띠, 천장의 전차 경주)를 색 띠로 보인다.
func thraciansWonderG60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.35, 2.35
	grass := hexc(0x5f8040)
	soil := hexc(0x8a6c4a)
	stone := hexc(0xa9a090)
	brick := hexc(0xb86c4a)
	rad := func(d float64) float64 { return d * math.Pi / 180 }
	a0, a1 := rad(118), rad(328) // 남은 봉분의 범위(나머지는 걷어 냈다)
	mp := [][2]float64{{0, 2.15}, {.25, 1.98}, {.5, 1.66}, {.75, 1.15}, {.92, .55}, {1, 0}}
	const mh = 1.7
	// 걷어 낸 자리의 다진 바닥과 무덤길
	m.Begin(0)
	m.SetMat(MatGround)
	m.primBegin()
	for i := 0; i < 12; i++ {
		b0 := a1 + (a0+2*math.Pi-a1)*float64(i)/12
		b1 := a1 + (a0+2*math.Pi-a1)*float64(i+1)/12
		m.Face(hexc(0xa8946c), v3(cx, cy, .02), v3(cx+math.Cos(b0)*2.3, cy+math.Sin(b0)*2.3, .02), v3(cx+math.Cos(b1)*2.3, cy+math.Sin(b1)*2.3, .02))
	}
	m.primEnd()
	m.SetMat(MatStone)
	m.Box(2.12, 4.3, 0, 2.58, 4.9, .035, stone.Scale(.85), stone.Scale(.95))
	// 봉분과 둘레돌
	m.SetMat(MatLeaf)
	arcLatheG60(m, cx, cy, 0, mh, mp, a0, a1, 26, false, func(k, i int) RGB {
		return grass.Scale(.9 + .05*float64(k%2) + .1*math.Abs(math.Sin(float64(i*5+k*3))))
	})
	m.SetMat(MatStone)
	arcBoxG60(m, cx, cy, 2.13, 2.3, 0, .2, a0, a1, 30, stone.Scale(.82), stone)
	// 걷어 낸 단면: 흙 층과 그 앞의 돌 옹벽
	for _, a := range []float64{a0, a1} {
		c, s := math.Cos(a), math.Sin(a)
		nx, ny := s, -c
		if a == a1 {
			nx, ny = -s, c
		}
		q := func(r, z, off float64) V3 { return v3(cx+c*r+nx*off, cy+s*r+ny*off, z) }
		// 널방 자리(반지름 .64 안쪽)는 비우고, 그 위쪽만 봉분 마루까지 잇는다
		pts := []V3{q(.64, 0, 0)}
		for _, p := range mp[:len(mp)-2] {
			pts = append(pts, q(p[1], p[0]*mh, 0))
		}
		pts = append(pts, q(.64, mh*.9, 0))
		m.SetMat(MatGround)
		m.primBegin()
		m.Face(soil, pts...)
		m.Face(soil, q(0, 1.24, 0), q(.64, 1.24, 0), q(.64, mh*.9, 0), q(.5, mh*.92, 0), q(0, mh, 0))
		m.Face(soil.Scale(.8), q(.7, 1.3, .006), q(1.7, .7, .006), q(1.72, .75, .006), q(.7, 1.36, .006))
		m.primEnd()
		m.SetMat(MatStone)
		m.primBegin()
		m.Face(stone, q(.72, 0, .012), q(2.13, 0, .012), q(2.13, .2, .012), q(1.75, .5, .012), q(.72, .66, .012))
		m.Face(stone.Scale(1.06), q(.72, .66, .012), q(1.75, .5, .012), q(1.75, .5, .09), q(.72, .66, .09))
		m.Face(stone.Scale(1.06), q(1.75, .5, .012), q(2.13, .2, .012), q(2.13, .2, .09), q(1.75, .5, .09))
		m.Face(stone.Scale(.9), q(.72, 0, .09), q(2.13, 0, .09), q(2.13, .2, .09), q(1.75, .5, .09), q(.72, .66, .09))
		m.primEnd()
	}
	// 널방을 감싼 흙(봉분 쪽 반 바퀴)
	m.SetMat(MatGround)
	arcLatheG60(m, cx, cy, 0, 1.24, [][2]float64{{0, .64}, {1, .64}}, a0, a1, 14, false, func(k, i int) RGB { return soil.Scale(1.25) })
	// 벌집 꼴 널방: 벽돌 겉면(한쪽을 터서 속을 보인다), 맨 위 마개돌
	b0, b1 := rad(62), rad(335)
	op := [][2]float64{{0, .62}, {.3, .61}, {.55, .52}, {.75, .37}, {.9, .2}, {1, .1}}
	const oh = 1.15
	m.Begin(1)
	m.SetMat(MatBrick)
	arcLatheG60(m, cx, cy, 0, oh, op, b0, b1, 20, false, func(k, i int) RGB { return brick.Scale(.95 + .07*float64(k%2)) })
	m.SetMat(MatCut)
	m.Lathe(cx, cy, oh, .06, [][2]float64{{0, .14}, {1, .12}}, 10, stone.Scale(1.08), true)
	// 안벽의 벽화 띠: 흰 굽도리, 검은 띠, 폼페이 붉은 벽, 흰 장식 띠, 잔치 장면, 붉은 띠, 천장의 전차 경주
	rin := func(t float64) float64 {
		for k := 1; k < len(op); k++ {
			if t <= op[k][0] {
				f := (t - op[k-1][0]) / (op[k][0] - op[k-1][0])
				return math.Max(.03, op[k-1][1]+(op[k][1]-op[k-1][1])*f-.09)
			}
		}
		return .03
	}
	ts := []float64{0, .1, .16, .44, .5, .72, .77, .94, 1}
	bc := []RGB{hexc(0xece6d6), hexc(0x24201e), hexc(0xa8322a), hexc(0xece6d6), hexc(0xe6d2a4), hexc(0xa8322a), hexc(0xf0ead8), hexc(0x3a3430)}
	var ip [][2]float64
	for _, t := range ts {
		ip = append(ip, [2]float64{t, rin(t)})
	}
	const iz, ih = .03, 1.06
	m.SetMat(MatPlaster)
	arcLatheG60(m, cx, cy, iz, ih, ip, b0, b1, 20, false, func(k, i int) RGB { return bc[k-1] })
	// 잔치 장면과 전차 경주의 인물(색 점)
	m.SetMat(MatFlat)
	fc := []RGB{hexc(0x8a4a2a), hexc(0xf4f0e4), hexc(0x4a6a9a), hexc(0xb86a3a), hexc(0x3a2a22)}
	for i := 0; i < 11; i++ {
		a := rad(140 + 15*float64(i))
		for j, tt := range [][2]float64{{.53, .69}, {.8, .9}} {
			if j == 1 && i%2 == 1 {
				continue
			}
			ra, rb := rin(tt[0])-.012, rin(tt[1])-.012
			d := rad(3.2)
			m.Face(fc[(i+j*2)%5], v3(cx+math.Cos(a-d)*ra, cy+math.Sin(a-d)*ra, iz+ih*tt[0]), v3(cx+math.Cos(a+d)*ra, cy+math.Sin(a+d)*ra, iz+ih*tt[0]),
				v3(cx+math.Cos(a+d)*rb, cy+math.Sin(a+d)*rb, iz+ih*tt[1]), v3(cx+math.Cos(a-d)*rb, cy+math.Sin(a-d)*rb, iz+ih*tt[1]))
		}
	}
	// 벽돌 벽의 잘린 면, 널방 바닥과 주검받침, 금 화관
	m.SetMat(MatBrick)
	m.primBegin()
	for _, a := range []float64{b0, b1} {
		c, s := math.Cos(a), math.Sin(a)
		for k := 1; k < len(op); k++ {
			t0, t1 := op[k-1][0], op[k][0]
			m.Face(brick.Scale(.72), v3(cx+c*op[k-1][1], cy+s*op[k-1][1], oh*t0), v3(cx+c*op[k][1], cy+s*op[k][1], oh*t1),
				v3(cx+c*rin(t1), cy+s*rin(t1), iz+ih*t1), v3(cx+c*rin(t0), cy+s*rin(t0), iz+ih*t0))
		}
	}
	m.primEnd()
	m.SetMat(MatCut)
	m.Lathe(cx, cy, 0, .035, [][2]float64{{0, .56}, {1, .56}}, 16, stone.Scale(1.05), true)
	m.Box(cx-.3, cy-.12, .035, cx+.05, cy+.1, .13, stone, hexc(0xd8cfbc))
	m.SetMat(MatFlat)
	m.Glow(hexc(0xf0c040), v3(cx-.2, cy-.05, .135), v3(cx-.08, cy-.05, .135), v3(cx-.08, cy+.04, .135), v3(cx-.2, cy+.04, .135))
	// 앞방(벽돌, 맞배 꼴 지붕)과 널길(돌벽), 돌 문틀
	m.Begin(2)
	m.SetMat(MatBrick)
	m.Box(2.1, 2.85, 0, 2.6, 3.5, .55, brick, brick)
	m.GableY(2.1, 2.85, 2.6, 3.5, .55, .17, .02, brick.Scale(.9), brick)
	m.SetMat(MatStone)
	m.Box(2.17, 3.5, 0, 2.53, 4.24, .48, stone.Scale(.9), stone)
	m.SetMat(MatCut)
	m.Box(2.06, 4.24, 0, 2.64, 4.33, .6, stone, stone.Scale(1.06))
	m.Box(2.02, 4.22, .6, 2.68, 4.35, .68, stone.Scale(1.04), stone.Scale(1.08))
	m.SetMat(MatFlat)
	m.Face(hexc(0x16120e), v3(2.24, 4.337, 0), v3(2.46, 4.337, 0), v3(2.46, 4.337, .44), v3(2.24, 4.337, .44))
	m.Face(hexc(0xa8322a), v3(2.06, 4.337, .5), v3(2.64, 4.337, .5), v3(2.64, 4.337, .55), v3(2.06, 4.337, .55))
	// 무덤 앞: 제물 항아리, 제사 화덕, 선돌, 봉분 위 덤불
	m.Begin(3)
	m.SetMat(MatMud)
	for i, p := range [][2]float64{{2.85, 4.45}, {2.98, 4.36}, {1.85, 4.5}} {
		m.Lathe(p[0], p[1], .02, .2, [][2]float64{{0, .02}, {.3, .06}, {.65, .05}, {.85, .022}, {1, .03}}, 7, hexc(0xb86a3a).Scale(1-.08*float64(i)), true)
	}
	m.SetMat(MatRock)
	for i := 0; i < 6; i++ {
		a := float64(i) * math.Pi / 3
		m.Sphere(3.35+math.Cos(a)*.1, 3.9+math.Sin(a)*.1, .04, .035, 4, stone.Scale(.8))
	}
	m.SetMat(MatFlat)
	m.Glow(hexc(0xff9a30), v3(3.3, 3.9, .04), v3(3.4, 3.9, .04), v3(3.35, 3.9, .24))
	m.Glow(hexc(0xffd070), v3(3.35, 3.86, .04), v3(3.35, 3.94, .04), v3(3.35, 3.9, .18))
	m.SetMat(MatRock)
	m.rock(1.7, 4.2, .02, .08, .42, .3, 5, stone.Scale(.95), 3)
	m.rock(3.05, 4.2, .02, .07, .36, 1.1, 5, stone.Scale(.9), 5)
	m.SetMat(MatLeaf)
	for i := 0; i < 12; i++ {
		a := a0 + (a1-a0)*(float64(i)+.5)/12
		t := .2 + .5*math.Abs(math.Sin(float64(i)*2.3))
		var r float64
		for k := 1; k < len(mp); k++ {
			if t <= mp[k][0] {
				r = mp[k-1][1] + (mp[k][1]-mp[k-1][1])*(t-mp[k-1][0])/(mp[k][0]-mp[k-1][0])
				break
			}
		}
		m.Sphere(cx+math.Cos(a)*r, cy+math.Sin(a)*r, mh*t+.02, .07+.02*float64(i%3), 5, hexc(0x4a6a34))
	}
	m.SetMat(MatPlank)
	m.Rod(v3(1.72, 4.62, .02), v3(1.72, 4.62, .8), .012, .009, 4, hexc(0x6a4a2a))
	m.SetMat(MatCloth)
	m.primBegin()
	m.Face(pc, v3(1.72, 4.62, .78), v3(1.92, 4.62, .73), v3(1.92, 4.62, .59), v3(1.72, 4.62, .61))
	m.primEnd()
}

// ---- 미노아: 크노소스 궁전 ----

// minoanColG60: 아래로 갈수록 가는 붉은 나무 기둥, 검은 방석 주두, 누런 덮개 판
func minoanColG60(m *Mesh, x, y, z, h, r float64) {
	om := m.SetMat(MatPlank)
	m.Lathe(x, y, z, h*.8, [][2]float64{{0, r * .66}, {1, r}}, 6, hexc(0xa8301e), false)
	m.SetMat(MatFlat)
	m.Lathe(x, y, z+h*.8, h*.12, [][2]float64{{0, r * 1.05}, {.5, r * 1.55}, {1, r * 1.3}}, 6, hexc(0x1e1a18), false)
	m.Box(x-r*1.5, y-r*1.5, z+h*.92, x+r*1.5, y+r*1.5, z+h, hexc(0xd9b25a), hexc(0xd9b25a))
	m.SetMat(om)
}

// hornsG60: 성스러운 뿔(봉헌의 뿔). s는 반폭, alongX면 x 방향으로 벌어진다.
func hornsG60(m *Mesh, x, y, z, s float64, alongX bool, c RGB) {
	dx, dy := 0., 1.
	if alongX {
		dx, dy = 1, 0
	}
	om := m.SetMat(MatPlaster)
	m.Box(x-dx*s-dy*s*.22, y-dy*s-dx*s*.22, z, x+dx*s+dy*s*.22, y+dy*s+dx*s*.22, z+s*.24, c, c)
	for _, sd := range []float64{-1, 1} {
		m.Rod(v3(x+dx*s*.7*sd, y+dy*s*.7*sd, z+s*.2), v3(x+dx*s*1.02*sd, y+dy*s*1.02*sd, z+s*1.05), s*.22, s*.05, 4, c)
	}
	m.SetMat(om)
}

// minoanBlockG60: 평지붕 건물 덩이. 흰 회벽, 내민 처마 판, 처마 밑 둥근 들보 끝 줄, 벽 허리의 나무 띠(보이는 +x·+y 면).
func minoanBlockG60(m *Mesh, x0, y0, x1, y1, z0, z1 float64, wall RGB) {
	om := m.SetMat(MatPlaster)
	m.Box(x0, y0, z0, x1, y1, z1-.04, wall, wall)
	m.Box(x0-.03, y0-.03, z1-.04, x1+.03, y1+.03, z1, hexc(0xdccb9e), hexc(0xcdbd94))
	m.SetMat(MatFlat)
	beam := hexc(0x4a3222)
	rowG60(m, false, y1+.007, x0, x1, z1-.085, z1-.05, int((x1-x0)/.085)+1, .032, beam)
	rowG60(m, true, x1+.007, y0, y1, z1-.085, z1-.05, int((y1-y0)/.085)+1, .032, beam)
	if z1-z0 > .34 {
		zb := z0 + (z1-z0)*.46
		m.Face(beam.Scale(1.3), v3(x0, y1+.007, zb), v3(x1, y1+.007, zb), v3(x1, y1+.007, zb+.016), v3(x0, y1+.007, zb+.016))
		m.Face(beam.Scale(1.3), v3(x1+.007, y0, zb), v3(x1+.007, y1, zb), v3(x1+.007, y1, zb+.016), v3(x1+.007, y0, zb+.016))
	}
	m.SetMat(om)
}

// minoansWonderG60: 크노소스 궁전(신궁전기, 기원전 1700~1450년쯤; 에번스의 복원을 참고). x가 북, y가 동.
// 남북으로 긴 가운데 뜰, 여러 층 평지붕이 층층이 물린 서익랑(뜰 쪽의 세 칸 성소와 옥좌의 방 문, 위층 주랑),
// 비탈을 따라 단을 지어 내려가는 동익랑, 북쪽 문길의 돌 능보 위 붉은 기둥 주랑과 황소 부조 벽화, 지붕 가장자리의 성스러운 뿔.
func minoansWonderG60(m *Mesh, civ *CivData, pc RGB) {
	wall := hexc(0xf1e8d2)
	ochre := hexc(0xe3c98c)
	dark := hexc(0x231a14)
	horn := hexc(0xf4eee0)
	red := hexc(0xa8301e)
	blue := hexc(0x3f7fb0)
	const cz = .5 // 가운데 뜰 높이(케팔라 언덕 마루)
	// 언덕 받침과 가운데 뜰
	m.Begin(0)
	m.SetMat(MatStone)
	m.Box(.25, .2, 0, 4.76, 4.82, .12, hexc(0xb9ab88), hexc(0xcbbd9a))
	m.SetMat(MatCut)
	m.Box(1.3, 1.9, .12, 3.8, 3.1, cz, ochre, hexc(0xdcd0ae))
	// 서익랑: 서쪽 창고, 뜰에 면한 1층, 물러 앉은 2층(피아노 노빌레), 3층
	m.Begin(1)
	minoanBlockG60(m, .8, .3, 4.2, .8, .12, .94, wall)
	minoanBlockG60(m, 1.0, .8, 4.1, 1.9, .12, cz+.5, wall)
	minoanBlockG60(m, 4.1, .8, 4.6, 1.9, .12, .88, wall.Scale(.97))
	minoanBlockG60(m, 1.0, .6, 4.1, 1.7, cz+.5, cz+1.0, wall)
	minoanBlockG60(m, 1.6, .45, 3.2, 1.45, cz+1.0, cz+1.45, wall.Scale(1.02))
	m.SetMat(MatFlat)
	rowG60(m, false, 1.707, 1.1, 4.0, cz+.66, cz+.84, 11, .09, dark)
	rowG60(m, false, 1.457, 1.7, 3.1, cz+1.14, cz+1.3, 5, .1, dark)
	rowG60(m, true, 4.107, .7, 1.65, cz+.66, cz+.84, 4, .09, dark)
	rowG60(m, true, 3.207, .55, 1.4, cz+1.14, cz+1.3, 3, .1, dark)
	rowG60(m, true, 4.607, .9, 1.8, .4, .58, 4, .08, dark)
	rowG60(m, true, 4.207, .36, .76, .45, .62, 2, .08, dark)
	// 2층 앞 주랑(뜰을 내려다보는 붉은 기둥 줄)
	for x := 1.75; x < 3.4; x += .2 {
		minoanColG60(m, x, 1.84, cz+.5, .36, .028)
	}
	m.SetMat(MatPlaster)
	m.Box(1.64, 1.7, cz+.86, 3.46, 1.9, cz+.91, hexc(0xdccb9e), hexc(0xcdbd94))
	// 뜰 쪽 정면: 옥좌의 방 문 넷, 계단 현관, 세 칸 성소
	m.SetMat(MatFlat)
	rowG60(m, false, 1.907, 3.08, 3.68, cz, cz+.3, 4, .1, dark)
	rowG60(m, false, 1.914, 3.08, 3.68, cz+.3, cz+.33, 1, .64, red)
	rowG60(m, false, 1.907, 1.38, 2.02, cz+.02, cz+.34, 3, .13, dark)
	m.SetMat(MatCut)
	for i := 0; i < 3; i++ {
		m.Box(1.38, 1.9, cz, 2.02, 2.14-.07*float64(i), cz+.035*float64(i+1), ochre, hexc(0xdcd0ae))
	}
	minoanColG60(m, 1.7, 1.96, cz+.105, .3, .03)
	m.Begin(2)
	m.SetMat(MatPlaster)
	m.Box(2.43, 1.9, cz, 2.67, 2.03, cz+.44, wall, wall)
	m.Box(2.15, 1.9, cz, 2.43, 2.01, cz+.33, wall, wall)
	m.Box(2.67, 1.9, cz, 2.95, 2.01, cz+.33, wall, wall)
	m.SetMat(MatFlat)
	m.Face(dark, v3(2.46, 2.037, cz+.08), v3(2.64, 2.037, cz+.08), v3(2.64, 2.037, cz+.38), v3(2.46, 2.037, cz+.38))
	m.Face(dark, v3(2.18, 2.017, cz+.08), v3(2.4, 2.017, cz+.08), v3(2.4, 2.017, cz+.28), v3(2.18, 2.017, cz+.28))
	m.Face(dark, v3(2.7, 2.017, cz+.08), v3(2.92, 2.017, cz+.08), v3(2.92, 2.017, cz+.28), v3(2.7, 2.017, cz+.28))
	m.Face(blue, v3(2.15, 2.017, cz), v3(2.95, 2.017, cz), v3(2.95, 2.017, cz+.07), v3(2.15, 2.017, cz+.07))
	minoanColG60(m, 2.55, 2.05, cz+.08, .3, .024)
	for _, x := range []float64{2.24, 2.34, 2.76, 2.86} {
		minoanColG60(m, x, 2.03, cz+.08, .2, .02)
	}
	hornsG60(m, 2.55, 1.97, cz+.44, .09, true, horn)
	hornsG60(m, 2.29, 1.96, cz+.33, .07, true, horn)
	hornsG60(m, 2.81, 1.96, cz+.33, .07, true, horn)
	// 남익랑: 남쪽 프로필라이온과 행렬 벽화 복도, 지붕 끝의 큰 뿔
	m.Begin(1)
	minoanBlockG60(m, .4, .8, 1.3, 3.9, .12, cz+.55, wall)
	minoanBlockG60(m, .4, .8, 1.15, 2.3, cz+.55, cz+1.0, wall)
	m.SetMat(MatFlat)
	rowG60(m, true, 1.307, 2.0, 3.8, cz, cz+.32, 6, .16, dark)
	m.Face(blue, v3(1.307, 1.95, cz+.36), v3(1.307, 3.85, cz+.36), v3(1.307, 3.85, cz+.44), v3(1.307, 1.95, cz+.44))
	rowG60(m, true, 1.314, 1.95, 3.85, cz+.37, cz+.43, 9, .05, hexc(0xb85a34))
	for y := 2.15; y < 3.8; y += .3 {
		minoanColG60(m, 1.34, y, cz, .32, .024)
	}
	rowG60(m, true, 1.157, .9, 2.2, cz+.68, cz+.84, 4, .1, dark)
	hornsG60(m, .56, 3.2, cz+.55, .2, false, horn)
	hornsG60(m, .5, 1.55, cz+1.0, .1, false, horn)
	// 북쪽 문길: 내려가는 비탈길, 서쪽 능보 위의 주랑(황소 부조 벽화), 동쪽 능보
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(3.8, 1.9, .12, 4.6, 2.3, .78, ochre.Scale(.95), ochre)
	m.Box(3.8, 2.75, .12, 4.6, 3.1, .62, ochre.Scale(.95), ochre)
	m.primBegin()
	m.Face(hexc(0xd3c7a4), v3(3.8, 2.3, cz), v3(3.8, 2.75, cz), v3(4.76, 2.75, .12), v3(4.76, 2.3, .12))
	m.primEnd()
	m.SetMat(MatPlaster)
	m.Box(3.82, 1.9, .78, 4.58, 1.98, 1.16, wall, wall)
	m.SetMat(MatFlat)
	m.Face(hexc(0xd9b46a), v3(3.86, 1.987, .82), v3(4.54, 1.987, .82), v3(4.54, 1.987, 1.1), v3(3.86, 1.987, 1.1))
	m.Face(blue, v3(3.86, 1.994, .82), v3(4.54, 1.994, .82), v3(4.54, 1.994, .88), v3(3.86, 1.994, .88))
	m.Face(hexc(0x9a4a2a), v3(4.02, 1.994, .9), v3(4.4, 1.994, .9), v3(4.44, 1.994, 1.0), v3(4.3, 1.994, 1.06), v3(4.05, 1.994, 1.03))
	m.Face(hexc(0x9a4a2a), v3(4.38, 1.994, .98), v3(4.5, 1.994, .96), v3(4.5, 1.994, 1.04), v3(4.42, 1.994, 1.07))
	for _, x := range []float64{3.92, 4.2, 4.48} {
		minoanColG60(m, x, 2.25, .78, .38, .034)
	}
	m.SetMat(MatPlaster)
	m.Box(3.78, 1.88, 1.16, 4.62, 2.32, 1.21, hexc(0xdccb9e), hexc(0xcdbd94))
	hornsG60(m, 4.2, 2.26, 1.21, .1, true, horn)
	minoanBlockG60(m, 3.8, 3.1, 4.6, 3.9, .12, .9, wall.Scale(.98))
	m.SetMat(MatFlat)
	rowG60(m, true, 4.607, 3.15, 3.85, .5, .68, 3, .09, dark)
	// 동익랑: 뜰 쪽 높은 채(남쪽은 한 층 더), 비탈 아래 단의 기둥 현관
	minoanBlockG60(m, 1.3, 3.1, 3.8, 3.85, .12, cz+.5, wall)
	minoanBlockG60(m, 1.3, 3.1, 2.3, 3.85, cz+.5, cz+.85, wall.Scale(1.02))
	minoanBlockG60(m, 1.3, 3.85, 3.9, 4.6, .12, cz, wall.Scale(.98))
	m.SetMat(MatFlat)
	rowG60(m, false, 3.857, 1.4, 2.25, cz+.58, cz+.74, 3, .1, dark)
	rowG60(m, false, 3.857, 1.4, 3.75, cz+.06, cz+.34, 9, .12, dark)
	rowG60(m, false, 4.607, 1.4, 3.8, .14, .4, 10, .13, dark)
	rowG60(m, true, 3.907, 3.92, 4.55, .2, .38, 3, .09, dark)
	for x := 1.48; x < 3.75; x += .26 {
		minoanColG60(m, x, 3.92, cz, .36, .026)
	}
	m.SetMat(MatPlaster)
	m.Box(1.34, 3.85, cz+.36, 3.84, 3.99, cz+.41, hexc(0xdccb9e), hexc(0xcdbd94))
	for x := 1.5; x < 3.8; x += .22 {
		minoanColG60(m, x, 4.68, .12, .32, .028)
	}
	m.SetMat(MatPlaster)
	m.Box(1.34, 4.6, .44, 3.86, 4.75, .49, hexc(0xdccb9e), hexc(0xcdbd94))
	// 지붕 가장자리의 성스러운 뿔
	m.Begin(3)
	for x := 1.75; x < 3.2; x += .42 {
		hornsG60(m, x, 1.4, cz+1.45, .07, true, horn)
	}
	for x := 3.45; x < 4.05; x += .3 {
		hornsG60(m, x, 1.64, cz+1.0, .06, true, horn)
	}
	for x := 1.5; x < 3.8; x += .46 {
		hornsG60(m, x, 4.55, cz, .06, true, horn)
	}
	for x := 2.5; x < 3.75; x += .4 {
		hornsG60(m, x, 3.8, cz+.5, .06, true, horn)
	}
	for y := .95; y < 1.6; y += .3 {
		hornsG60(m, 4.05, y, cz+1.0, .06, false, horn)
	}
	// 둘레의 사이프러스와 올리브, 깃
	cypressG60(m, 4.55, 4.5, .12, .75)
	cypressG60(m, .75, 4.45, .12, .65)
	treeG60(m, 4.3, 4.3, .12, .7, hexc(0x7d9060))
	m.SetMat(MatPlank)
	m.Rod(v3(4.5, 3.8, .9), v3(4.5, 3.8, 1.45), .012, .009, 4, hexc(0x6a4a2a))
	m.SetMat(MatCloth)
	m.primBegin()
	m.Face(pc, v3(4.5, 3.8, 1.43), v3(4.5, 3.6, 1.38), v3(4.5, 3.6, 1.24), v3(4.5, 3.8, 1.26))
	m.primEnd()
}

// ---- 카르타고: 코톤 군항 ----

// shedRingG60: 둥글게 늘어선 배 창고(네오리아). 물가 쪽 반지름 rf, 뒤쪽 rb, 칸 수 n. 칸마다 부챗살 방향 맞배지붕,
// 물가 쪽에는 칸 사이마다 이오니아 기둥과 어두운 입구, 몇 칸에는 끌어올린 배의 이물이 보인다. skip(가운데 각)이 참이면 비운다.
func shedRingG60(m *Mesh, cx, cy, rf, rb float64, n int, z0, ze, zr, rise float64, wall, roof RGB, skip func(a float64) bool) {
	p := func(r, a, z float64) V3 { return v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, z) }
	ri := rf + (rb-rf)*.06 // 입구 안쪽 면
	for i := 0; i < n; i++ {
		a0 := 2 * math.Pi * float64(i) / float64(n)
		a1 := 2 * math.Pi * float64(i+1) / float64(n)
		am := (a0 + a1) / 2
		if skip != nil && skip(am) {
			continue
		}
		m.SetMat(MatTile)
		m.primBegin()
		rc := roof.Scale(.94 + .08*float64(i%2))
		m.Face(rc, p(rf, a0, ze), p(rb, a0, ze+rise), p(rb, am, zr+rise), p(rf, am, zr))
		m.Face(rc.Scale(.95), p(rf, a1, ze), p(rb, a1, ze+rise), p(rb, am, zr+rise), p(rf, am, zr))
		m.SetMat(MatPlaster)
		m.Face(wall, p(rf, a0, ze-.03), p(rf, a1, ze-.03), p(rf, a1, ze), p(rf, am, zr), p(rf, a0, ze))
		m.Face(wall.Scale(.95), p(rb, a0, z0), p(rb, a1, z0), p(rb, a1, ze+rise), p(rb, am, zr+rise), p(rb, a0, ze+rise))
		m.SetMat(MatFlat)
		d := (a1 - a0) * .1
		m.Face(hexc(0x241c16), p(ri, a0+d, z0), p(ri, a1-d, z0), p(ri, a1-d, ze-.03), p(ri, a0+d, ze-.03))
		m.primEnd()
		m.SetMat(MatCut)
		c := p(rf, a0, z0)
		colG60(m, c.X, c.Y, z0, ze-.03-z0, .02, 1, 5, wall, wall)
		if i%3 == 1 {
			// 끌어올린 삼단노선의 이물과 청동 충각
			m.SetMat(MatPlank)
			in, out := rf+(rb-rf)*.3, rf-(rb-rf)*.22
			m.Ellipsoid(p(in, am, z0+.07), p(out, am, z0+.05), math.Abs(rf*(a1-a0))*.26, 5, hexc(0x6a4a30))
			m.SetMat(MatMetal)
			m.Rod(p(out, am, z0+.04), p(out-(rb-rf)*.12, am, z0+.03), .014, .004, 4, hexc(0xb08a4a))
		}
	}
}

// carthaginiansWonderG60: 카르타고의 코톤(기원전 3~2세기; 아피아노스의 기록과 허스트의 발굴 복원). x가 남.
// 둥근 군항: 가운데 제독의 섬(둘레에 배 창고, 한가운데 신호 탑이 있는 제독 관저), 바깥 둘레를 채운 배 창고와 칸마다 선 이오니아 기둥,
// 항구를 가린 높은 두 겹 담. 남쪽 물길로 이어진 네모난 상업 항구(선착장 창고, 암포라, 상선). 탑과 지붕의 꼴은 추정.
func carthaginiansWonderG60(m *Mesh, civ *CivData, pc RGB) {
	st := styleOf(civ)
	stucco := hexc(0xeee6d2)
	stone := hexc(0xd3c4a0)
	roof := hexc(0xb9683e)
	water := hexc(0x2f6f8c)
	const cx, cy = 1.95, 2.5
	rad := func(d float64) float64 { return d * math.Pi / 180 }
	gap := func(a float64) bool { return math.Cos(a) > math.Cos(rad(13)) }
	// 물: 고리 꼴 군항, 물길, 상업 항구
	m.Begin(0)
	m.SetMat(MatFlat)
	m.Lathe(cx, cy, 0, .04, [][2]float64{{0, 1.2}, {1, 1.2}}, 32, water, true)
	m.Box(3.0, 2.34, 0, 3.9, 2.66, .04, water, water)
	m.Box(3.85, 1.75, 0, 4.92, 3.25, .04, water, water)
	m.primBegin()
	for i := 0; i < 32; i++ {
		b0, b1 := 2*math.Pi*float64(i)/32, 2*math.Pi*float64(i+1)/32
		q := func(r, a float64) V3 { return v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, .045) }
		m.Face(water.Scale(1.18), q(.8, b0), q(.98, b0), q(.98, b1), q(.8, b1))
	}
	m.Face(water.Scale(1.18), v3(4.1, 2.0, .045), v3(4.92, 2.0, .045), v3(4.92, 3.0, .045), v3(4.1, 3.0, .045))
	m.primEnd()
	// 뭍: 섬, 바깥 고리(물길 자리는 비운다), 상업 항구의 선착장
	m.SetMat(MatCut)
	const qz = .12
	m.Lathe(cx, cy, 0, qz, [][2]float64{{0, .68}, {1, .66}}, 24, stone.Scale(.85), true)
	arcBoxG60(m, cx, cy, 1.1, 1.78, 0, qz, rad(6), rad(354), 40, stone.Scale(.82), stone)
	m.Box(cx-1.12, cy-.06, 0, cx-.62, cy+.06, qz-.01, stone.Scale(.82), stone)
	for _, b := range [][4]float64{{3.6, 1.25, 4.92, 1.75}, {3.6, 3.25, 4.92, 3.75}, {3.6, 1.75, 3.85, 2.34}, {3.6, 2.66, 3.85, 3.25}} {
		m.Box(b[0], b[1], 0, b[2], b[3], qz, stone.Scale(.82), stone)
	}
	// 바깥 둘레의 배 창고와 높은 담
	m.Begin(1)
	shedRingG60(m, cx, cy, 1.14, 1.6, 30, qz, .4, .5, .1, stucco, roof, gap)
	m.SetMat(MatPlaster)
	arcBoxG60(m, cx, cy, 1.6, 1.76, 0, .66, rad(9), rad(351), 40, stucco.Scale(.93), stucco.Scale(.98))
	for i := 0; i < 56; i++ {
		a := rad(12 + 6*float64(i))
		x, y := cx+math.Cos(a)*1.72, cy+math.Sin(a)*1.72
		m.Box(x-.028, y-.028, .66, x+.028, y+.028, .73, stucco, stucco)
	}
	// 물길 어귀의 문탑 둘
	for _, s := range []float64{-1, 1} {
		y := cy + s*.3
		m.Box(3.48, y-.14, 0, 3.78, y+.14, .92, stucco.Scale(.95), stucco)
		m.Crenel(3.48, y-.14, 3.78, y+.14, .92, .06, stucco)
		m.SetMat(MatFlat)
		m.WinX(3.78, y, .55, .72, .05, hexc(0x2a2018), false)
		m.SetMat(MatPlaster)
	}
	// 제독의 섬: 둘레의 배 창고, 가운데 관저와 신호 탑
	m.Begin(2)
	shedRingG60(m, cx, cy, .6, .3, 14, qz, .36, .45, .06, stucco, roof.Scale(1.04), nil)
	m.SetMat(MatPlaster)
	m.Prism(cx, cy, qz, .5, .26, 6, stucco)
	m.SetMat(MatFlat)
	m.Lathe(cx, cy, .62, .05, [][2]float64{{0, .3}, {1, .3}}, 6, hexc(0x2a5a8a), true)
	m.SetMat(MatPlaster)
	m.Prism(cx, cy, .67, .36, .17, 6, stucco.Scale(1.03))
	m.Lathe(cx, cy, 1.03, .04, [][2]float64{{0, .22}, {1, .22}}, 12, stucco, true)
	for i := 0; i < 6; i++ {
		a := math.Pi / 3 * (float64(i) + .5)
		colG60(m, cx+math.Cos(a)*.15, cy+math.Sin(a)*.15, 1.07, .22, .016, 1, 5, stucco, stucco)
	}
	m.SetMat(MatTile)
	m.Lathe(cx, cy, 1.29, .16, [][2]float64{{0, .21}, {1, 0}}, 12, roof, false)
	m.SetMat(MatFlat)
	for i := 0; i < 6; i++ {
		a := math.Pi / 3 * float64(i)
		if math.Cos(a)+math.Sin(a) < -.2 {
			continue
		}
		c, s := math.Cos(a), math.Sin(a)
		r := .17*math.Cos(math.Pi/6) + .006
		m.Face(hexc(0x2a2018), v3(cx+c*r+s*.025, cy+s*r-c*.025, .78), v3(cx+c*r-s*.025, cy+s*r+c*.025, .78),
			v3(cx+c*r-s*.025, cy+s*r+c*.025, .92), v3(cx+c*r+s*.025, cy+s*r-c*.025, .92))
	}
	m.SetMat(MatPlank)
	m.Rod(v3(cx, cy, 1.45), v3(cx, cy, 1.85), .012, .009, 4, hexc(0x6a4a2a))
	m.SetMat(MatCloth)
	m.primBegin()
	m.Face(pc, v3(cx, cy, 1.83), v3(cx+.02, cy-.26, 1.78), v3(cx+.02, cy-.26, 1.62), v3(cx, cy, 1.64))
	m.primEnd()
	// 상업 항구: 선착장 창고, 암포라 더미, 계선주
	m.Begin(2)
	for i := 0; i < 3; i++ {
		x := 3.68 + .41*float64(i)
		m.SetMat(MatPlaster)
		m.Box(x, 1.3, qz, x+.34, 1.66, .42, stucco.Scale(.96), stucco)
		m.SetMat(MatTile)
		m.GableY(x, 1.3, x+.34, 1.66, .42, .12, .03, roof, stucco)
		m.SetMat(MatFlat)
		m.WinY(1.66, x+.17, qz, .32, .12, hexc(0x2a2018), true)
	}
	m.SetMat(MatPlaster)
	m.Box(3.7, 3.42, qz, 4.2, 3.7, .36, stucco.Scale(.96), stucco)
	m.SetMat(MatTile)
	m.GableX(3.7, 3.42, 4.2, 3.7, .36, .1, .03, roof, stucco)
	m.SetMat(MatMud)
	for i := 0; i < 7; i++ {
		x, y := 4.36+.09*float64(i%4), 3.42+.1*float64(i/4)
		m.Lathe(x, y, qz, .15, [][2]float64{{0, .012}, {.3, .04}, {.7, .035}, {.88, .016}, {1, .022}}, 6, hexc(0xb86a3a).Scale(.9+.05*float64(i%3)), true)
	}
	m.SetMat(MatCut)
	for i := 0; i < 5; i++ {
		m.Cylinder(3.95+.22*float64(i), 3.3, qz, .05, .02, 5, stone.Scale(.7))
		m.Cylinder(3.95+.22*float64(i), 1.71, qz, .05, .02, 5, stone.Scale(.7))
	}
	// 배: 군항의 삼단노선 둘, 상업 항구의 상선
	m.Begin(3)
	for _, sp := range [][4]float64{{150, .89, .5, 0}, {292, .89, .5, 0}} {
		a := rad(sp[0])
		sm := NewMesh()
		shipMesh(sm, "galley", st, pc, 0, 2)
		scaleAppendG60(m, sm, sp[2], a+math.Pi/2, v3(cx+math.Cos(a)*sp[1], cy+math.Sin(a)*sp[1], .04))
	}
	sm := NewMesh()
	shipMesh(sm, "cog", st, pc, 0, 2)
	scaleAppendG60(m, sm, .62, .08, v3(4.42, 2.5, .04))
}

// scaleAppendG60: 배 같은 모형을 줄이고 돌려서 옮겨 붙인다
func scaleAppendG60(m *Mesh, sub *Mesh, scale, ang float64, d V3) {
	sub.Transform(func(p V3) V3 { return rotZ(p.Mul(scale), ang).Add(d) })
	m.Append(sub)
}

// ---- 페니키아: 티레의 멜카르트 신전 ----

// phoeniciansWonderG60: 티레의 멜카르트 신전. 유적이 남지 않아 헤로도토스(2.44)의 기록(순금 기둥과 밤에 빛나는 에메랄드 기둥)과
// 페니키아 신전의 일반 꼴(솔로몬 성전·아므리트 성소·텔 타이나트)을 따른 추정 복원이다.
// 높은 기단 위의 긴 방 신전(현관·본당), 이집트풍 오목 코니스와 날개 달린 해, 우라에우스 띠, 삼나무 들보 띠, 현관 앞에 따로 선 두 기둥,
// 계단 꼴 총안을 얹은 성역 담과 삼나무 기둥 회랑, 뿔 달린 번제단, 청동 물두멍, 티레 동전의 불타는 올리브와 두 선돌.
func phoeniciansWonderG60(m *Mesh, civ *CivData, pc RGB) {
	t := NewMesh() // 정면 +x로 짜서 뒤집는다(정면이 볕 드는 +y)
	lime := hexc(0xeadfc4)
	cedar := hexc(0x7a4628)
	bronze := hexc(0xb08a4a)
	gold := hexc(0xe6b83c)
	emerald := hexc(0x1fae72)
	purple := hexc(0x6a1f5a)
	dark := hexc(0x1c1612)
	// 성역 마당과 담(뒤·옆은 높게, 앞은 낮게), 계단 꼴 총안
	t.Begin(0)
	t.SetMat(MatCut)
	t.Box(.2, .2, 0, 4.8, 4.8, .08, lime.Scale(.8), lime.Scale(.93))
	t.Begin(1)
	wc := lime.Scale(.95)
	t.Box(.2, .2, .08, .38, 4.8, .6, wc, wc)
	t.Box(.2, .2, .08, 4.8, .38, .6, wc, wc)
	t.Box(.2, 4.62, .08, 4.8, 4.8, .5, wc, wc)
	t.Box(4.62, .2, .08, 4.8, 1.9, .42, wc, wc)
	t.Box(4.62, 3.1, .08, 4.8, 4.8, .42, wc, wc)
	merlonRowG60(t, false, .29, .25, 4.75, .6, .1, .1, 26, wc)
	merlonRowG60(t, true, .29, .45, 4.75, .6, .1, .1, 25, wc)
	merlonRowG60(t, true, 4.71, .25, 4.75, .5, .1, .1, 26, wc)
	merlonRowG60(t, false, 4.71, .25, 1.85, .42, .1, .1, 9, wc)
	merlonRowG60(t, false, 4.71, 3.15, 4.75, .42, .1, .1, 9, wc)
	t.SetMat(MatFlat)
	for _, z := range []float64{.24, .4} {
		t.Face(cedar, v3(.2, 4.807, z), v3(4.8, 4.807, z), v3(4.8, 4.807, z+.02), v3(.2, 4.807, z+.02))
	}
	t.Face(cedar, v3(4.807, .2, .26), v3(4.807, 1.9, .26), v3(4.807, 1.9, .28), v3(4.807, .2, .28))
	t.Face(cedar, v3(4.807, 3.1, .26), v3(4.807, 4.8, .26), v3(4.807, 4.8, .28), v3(4.807, 3.1, .28))
	// 문: 오목 코니스를 얹은 두 문기둥
	t.SetMat(MatCut)
	for _, y := range []float64{1.9, 3.1} {
		t.Box(4.56, y-.12, .08, 4.86, y+.12, .72, lime, lime)
		cavettoG60(t, 4.56, y-.12, 4.86, y+.12, .72, .08, .05, lime)
		t.SetMat(MatPlank)
		t.Rod(v3(4.71, y, .84), v3(4.71, y, 1.4), .012, .009, 4, cedar)
		t.SetMat(MatCloth)
		t.primBegin()
		t.Face(pc, v3(4.71, y, 1.38), v3(4.71, y+.22, 1.33), v3(4.71, y+.22, 1.18), v3(4.71, y, 1.2))
		t.primEnd()
		t.SetMat(MatCut)
	}
	// 담 안쪽 회랑: 삼나무 기둥과 소용돌이(원시 아이올리스식) 주두
	for i := 0; i < 13; i++ {
		u := .62 + .32*float64(i)
		for k := 0; k < 2; k++ {
			x, y := .82, u
			if k == 1 {
				x, y = u+.3, .82
				if i > 10 {
					continue
				}
			}
			t.SetMat(MatPlank)
			t.Rod(v3(x, y, .08), v3(x, y, .46), .03, .026, 6, cedar)
			t.SetMat(MatCut)
			if k == 0 {
				t.Box(x-.035, y-.07, .46, x+.035, y+.07, .5, lime, lime)
			} else {
				t.Box(x-.07, y-.035, .46, x+.07, y+.035, .5, lime, lime)
			}
		}
	}
	t.Box(.38, .38, .5, .88, 4.62, .56, lime.Scale(.97), lime.Scale(.9))
	t.Box(.38, .38, .5, 4.62, .88, .56, lime.Scale(.97), lime.Scale(.9))
	// 기단과 계단
	t.Begin(1)
	t.Box(1.0, 1.6, .08, 3.3, 3.4, .42, lime.Scale(.9), lime.Scale(.98))
	for i := 0; i < 5; i++ {
		t.Box(3.3, 2.12, .08, 3.3+.11*float64(5-i), 2.88, .08+.068*float64(i+1), lime.Scale(.88), lime)
	}
	// 번제단 양옆의 돌길과 남쪽 외곽 회랑
	for _, y := range []float64{2.06, 2.82} {
		for i := 0; i < 7; i++ {
			x := 3.85 + float64(i)*.136
			t.Box(x, y, .08, x+.13, y+.12, .107, lime.Scale(.78), lime)
		}
	}
	for i := 0; i < 9; i++ {
		x := 1.0 + .31*float64(i)
		t.SetMat(MatPlank)
		t.Rod(v3(x, 4.16, .08), v3(x, 4.16, .46), .03, .026, 6, cedar)
		t.SetMat(MatCut)
		t.Box(x-.07, 4.125, .46, x+.07, 4.195, .5, lime, lime)
	}
	t.Box(.88, 4.11, .5, 3.57, 4.62, .56, lime.Scale(.97), lime.Scale(.9))
	// 신전: 본당과 현관(안타와 상인방), 삼나무 들보 띠, 청동 문과 자줏빛 휘장
	const pz, tz = .42, 1.7
	t.Box(1.15, 1.78, pz, 2.55, 3.22, tz, lime, lime)
	t.Box(2.55, 1.78, pz, 2.9, 1.96, tz, lime, lime)
	t.Box(2.55, 3.04, pz, 2.9, 3.22, tz, lime, lime)
	t.Box(2.55, 1.78, 1.42, 2.9, 3.22, tz, lime, lime)
	t.SetMat(MatFlat)
	for _, z := range []float64{pz + .4, pz + .82} {
		t.Face(cedar, v3(1.15, 3.227, z), v3(2.9, 3.227, z), v3(2.9, 3.227, z+.03), v3(1.15, 3.227, z+.03))
		t.Face(cedar, v3(2.907, 1.78, z), v3(2.907, 1.96, z), v3(2.907, 1.96, z+.03), v3(2.907, 1.78, z+.03))
		t.Face(cedar, v3(2.907, 3.04, z), v3(2.907, 3.22, z), v3(2.907, 3.22, z+.03), v3(2.907, 3.04, z+.03))
	}
	t.Face(dark, v3(2.557, 1.96, pz), v3(2.557, 3.04, pz), v3(2.557, 3.04, 1.42), v3(2.557, 1.96, 1.42))
	rowG60(t, false, 3.227, 1.3, 2.5, 1.34, 1.5, 5, .05, dark)
	t.Face(bronze, v3(2.564, 2.28, pz), v3(2.564, 2.72, pz), v3(2.564, 2.72, 1.22), v3(2.564, 2.28, 1.22))
	t.Face(dark, v3(2.571, 2.49, pz), v3(2.571, 2.51, pz), v3(2.571, 2.51, 1.22), v3(2.571, 2.49, 1.22))
	t.SetMat(MatCloth)
	t.primBegin()
	t.Face(purple, v3(2.905, 1.96, 1.2), v3(2.905, 3.04, 1.2), v3(2.905, 3.04, 1.42), v3(2.905, 1.96, 1.42))
	t.Face(gold, v3(2.908, 1.96, 1.18), v3(2.908, 3.04, 1.18), v3(2.908, 3.04, 1.205), v3(2.908, 1.96, 1.205))
	t.primEnd()
	// 오목 코니스, 날개 달린 해, 우라에우스(금빛 코브라) 띠
	t.Begin(2)
	t.SetMat(MatCut)
	t.Box(1.13, 1.76, tz-.04, 2.92, 3.24, tz, lime.Scale(.9), lime)
	cavettoG60(t, 1.15, 1.78, 2.9, 3.22, tz, .14, .1, lime)
	t.SetMat(MatMetal)
	for y := 1.74; y < 3.3; y += .085 {
		t.Box(2.95, y-.022, tz+.18, 2.99, y+.022, tz+.25, gold, gold)
	}
	for x := 1.12; x < 2.95; x += .085 {
		t.Box(x-.022, 3.27, tz+.18, x+.022, 3.31, tz+.25, gold, gold)
	}
	discG60(t, false, 2.907, 2.5, 1.56, .055, 8, gold)
	t.primBegin()
	for _, s := range []float64{-1, 1} {
		t.Face(gold.Scale(.95), v3(2.907, 2.5+s*.05, 1.59), v3(2.907, 2.5+s*.34, 1.62), v3(2.907, 2.5+s*.3, 1.53), v3(2.907, 2.5+s*.05, 1.53))
		t.Face(hexc(0x2a5a9a), v3(2.908, 2.5+s*.1, 1.545), v3(2.908, 2.5+s*.3, 1.55), v3(2.908, 2.5+s*.28, 1.53), v3(2.908, 2.5+s*.1, 1.53))
	}
	t.primEnd()
	// 두 기둥: 순금 기둥과 밤에 빛나는 에메랄드 기둥(석류 꼴 주두)
	t.Begin(3)
	for i, y := range []float64{2.0, 3.0} {
		c := gold
		if i == 1 {
			c = emerald
		}
		const x = 3.1
		t.SetMat(MatCut)
		t.Box(x-.13, y-.13, pz, x+.13, y+.13, pz+.08, lime.Scale(.95), lime)
		t.SetMat(MatMetal)
		t.Lathe(x, y, pz+.08, 1.12, [][2]float64{{0, .105}, {.03, .105}, {.05, .085}, {.96, .078}, {1, .1}}, 12, c, false)
		t.Lathe(x, y, pz+1.2, .26, [][2]float64{{0, .08}, {.25, .14}, {.6, .15}, {.85, .1}, {1, .12}}, 12, c.Scale(1.05), true)
		t.Lathe(x, y, pz+1.46, .07, [][2]float64{{0, .05}, {1, .01}}, 6, c, false)
		if i == 1 {
			t.SetMat(MatFlat)
			for k := 0; k < 4; k++ {
				a := math.Pi/2*float64(k) + math.Pi/4
				ca, sa := math.Cos(a), math.Sin(a)
				r := .09
				t.Glow(hexc(0x8affc8), v3(x+ca*r+sa*.012, y+sa*r-ca*.012, pz+.2), v3(x+ca*r-sa*.012, y+sa*r+ca*.012, pz+.2),
					v3(x+ca*r-sa*.012, y+sa*r+ca*.012, pz+1.1), v3(x+ca*r+sa*.012, y+sa*r-ca*.012, pz+1.1))
			}
		}
	}
	// 마당: 뿔 달린 번제단, 청동 물두멍, 향로, 불타는 올리브와 두 선돌(암브로시아 바위)
	t.SetMat(MatCut)
	t.Box(3.9, 2.2, .08, 4.34, 2.8, .14, lime.Scale(.88), lime.Scale(.96))
	t.Box(3.96, 2.26, .14, 4.28, 2.74, .38, lime.Scale(.92), hexc(0x8a8274))
	for _, p := range [][2]float64{{3.96, 2.26}, {4.28, 2.26}, {3.96, 2.74}, {4.28, 2.74}} {
		t.Pyramid(p[0]-.035, p[1]-.035, p[0]+.035, p[1]+.035, .38, .09, lime)
	}
	t.SetMat(MatFlat)
	t.Glow(hexc(0xff8a20), v3(4.12, 2.4, .38), v3(4.12, 2.6, .38), v3(4.12, 2.5, .62))
	t.Glow(hexc(0xffd060), v3(4.06, 2.5, .38), v3(4.18, 2.5, .38), v3(4.12, 2.5, .52))
	t.SetMat(MatMetal)
	t.Lathe(4.0, 1.25, .08, .3, [][2]float64{{0, .1}, {.15, .05}, {.5, .04}, {.75, .16}, {1, .19}}, 10, bronze, false)
	t.SetMat(MatFlat)
	t.Lathe(4.0, 1.25, .36, .005, [][2]float64{{0, .17}, {1, .17}}, 10, hexc(0x3a7a9a), true)
	for _, y := range []float64{1.92, 3.08} {
		t.SetMat(MatMetal)
		t.Lathe(3.82, y, .08, .4, [][2]float64{{0, .05}, {.1, .015}, {.85, .015}, {1, .05}}, 6, bronze, true)
		t.SetMat(MatFlat)
		t.Glow(hexc(0xffb040), v3(3.8, y, .48), v3(3.84, y, .48), v3(3.82, y, .58))
	}
	treeG60(t, 4.1, 3.8, .08, .75, hexc(0x7d9060))
	t.SetMat(MatFlat)
	t.Glow(hexc(0xff9a30), v3(4.06, 3.8, .36), v3(4.18, 3.8, .36), v3(4.12, 3.8, .56))
	t.SetMat(MatRock)
	for _, y := range []float64{3.55, 4.05} {
		t.Lathe(3.85, y, .08, .32, [][2]float64{{0, .06}, {.7, .055}, {1, .02}}, 6, hexc(0x9a9488), true)
	}
	swapAppendG60(m, t)
}

// ---- 팔미라: 벨 신전 ----

// palmyransWonderG60: 팔미라 벨 신전(32년 봉헌, 주랑과 성역 담은 1~2세기). x가 남, y가 서.
// 계단 기단 위 코린트식 주랑(8×15, 금도금 청동 주두)을 두른 켈라, 긴 서쪽 변에 남쪽으로 치우쳐 주랑을 끊고 선 큰 문과 오름 비탈길,
// 평지붕 테라스 가장자리의 계단 꼴 총안과 짧은 변의 박공, 켈라 높은 창, 205m 네모 성역을 두른 높은 담과 안쪽 주랑, 서쪽의 여덟 기둥 프로필라이아,
// 안뜰의 제단과 정결 못. 황금빛 석회암.
func palmyransWonderG60(m *Mesh, civ *CivData, pc RGB) {
	gs := hexc(0xe7c88f)
	gilt := hexc(0xdcab38)
	dark := hexc(0x1e1810)
	// 안뜰 포장과 성역 담
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(.12, .1, 0, 4.88, 4.55, .06, gs.Scale(.8), gs.Scale(.93))
	const wz = .68
	m.Begin(1)
	wc := gs.Scale(.96)
	for _, w := range [][4]float64{{.12, .1, .24, 4.55}, {.12, .1, 4.88, .22}, {4.76, .1, 4.88, 4.55}, {.12, 4.43, 1.8, 4.55}, {3.2, 4.43, 4.88, 4.55}} {
		m.Box(w[0], w[1], .06, w[2], w[3], wz, wc, wc)
		m.Box(w[0]-.015, w[1]-.015, wz, w[2]+.015, w[3]+.015, wz+.04, gs, gs)
	}
	// 담 바깥 면의 벽기둥과 박공 창
	m.SetMat(MatFlat)
	rowG60(m, true, 4.887, .1, 4.55, .06, wz, 15, .04, gs.Scale(1.05))
	rowG60(m, true, 4.887, .25, 4.4, .34, .5, 14, .08, gs.Scale(.55))
	rowG60(m, false, 4.557, .12, 1.8, .06, wz, 6, .04, gs.Scale(1.05))
	rowG60(m, false, 4.557, 3.2, 4.88, .06, wz, 6, .04, gs.Scale(1.05))
	rowG60(m, false, 4.557, .26, 1.66, .34, .5, 5, .08, gs.Scale(.55))
	rowG60(m, false, 4.557, 3.34, 4.74, .34, .5, 5, .08, gs.Scale(.55))
	// 담 안쪽 주랑: 북·동은 두 줄, 남·서는 한 줄
	m.SetMat(MatCut)
	pcol := func(x, y, h float64) {
		m.Rod(v3(x, y, .06), v3(x, y, .06+h), .027, .023, 5, gs)
		m.Box(x-.036, y-.036, .06+h, x+.036, y+.036, .1+h, gilt.Mix(gs, .5), gs)
	}
	for i := 0; i < 20; i++ {
		u := .52 + .2*float64(i)
		for _, v := range []float64{.5, .76} {
			if u > .8 {
				pcol(v, u, .46)
				pcol(u, v, .46)
			}
		}
		if u > .9 && u < 4.1 {
			pcol(4.24, u, .46)
			if u < 1.75 || u > 3.25 {
				pcol(u, 4.0, .5)
			}
		}
	}
	rc := gs.Scale(.9)
	m.Box(.24, .22, .56, .82, 4.43, .62, gs, rc)
	m.Box(.24, .22, .56, 4.76, .82, .62, gs, rc)
	m.Box(4.18, .82, .56, 4.76, 4.43, .62, gs, rc)
	m.Box(.82, 3.94, .6, 1.8, 4.43, .66, gs, rc)
	m.Box(3.2, 3.94, .6, 4.18, 4.43, .66, gs, rc)
	// 프로필라이아: 넓은 계단, 여덟 기둥 현관과 박공, 세 문
	m.Begin(2)
	m.Box(1.8, 4.35, .06, 3.2, 4.6, 1.0, wc, wc)
	m.Box(1.75, 4.6, 0, 3.25, 4.74, .3, gs.Scale(.88), gs)
	for i := 0; i < 5; i++ {
		m.Box(1.75, 4.74, 0, 3.25, 4.74+.036*float64(5-i), .05*float64(i+1), gs.Scale(.86), gs)
	}
	m.SetMat(MatFlat)
	for i, x := range []float64{2.08, 2.5, 2.92} {
		w, h := .09, .42
		if i == 1 {
			w, h = .13, .56
		}
		m.Face(dark, v3(x-w, 4.607, .3), v3(x+w, 4.607, .3), v3(x+w, 4.607, .3+h), v3(x-w, 4.607, .3+h))
	}
	m.SetMat(MatCut)
	for i := 0; i < 8; i++ {
		colG60(m, 1.86+.183*float64(i), 4.69, .3, .6, .034, 2, 6, gs, gilt)
	}
	m.Box(1.78, 4.56, .9, 3.22, 4.74, 1.0, gs, gs)
	pedRoofG60(m, true, 1.75, 4.3, 3.25, 4.77, 1.0, .2, MatCut, gs.Scale(.95), gs, gs.Scale(.88), 0)
	// 켈라: 계단 기단, 코린트식 주랑 8×15(서쪽 변의 한 칸은 큰 문)
	const x0, y0, x1, y1 = 1.35, 1.65, 3.45, 2.7
	const ch = .82
	m.Begin(1)
	z := stepsG60(m, x0-.06, y0-.06, x1+.06, y1+.06, .06, 3, .08, .05, gs.Scale(.97))
	m.Box(1.52, 1.82, z, 3.28, 2.53, z+ch, gs, gs)
	m.SetMat(MatFlat)
	for _, x := range []float64{1.72, 1.98, 2.24, 3.06} {
		m.Face(dark, v3(x-.04, 2.537, z+.5), v3(x+.04, 2.537, z+.5), v3(x+.04, 2.537, z+.66), v3(x-.04, 2.537, z+.66))
	}
	m.Face(gs.Scale(.86), v3(1.52, 2.537, z+.42), v3(3.28, 2.537, z+.42), v3(3.28, 2.537, z+.435), v3(1.52, 2.537, z+.435))
	rowG60(m, true, 3.287, 1.82, 2.53, z, z+ch, 4, .04, gs.Scale(1.05))
	m.SetMat(MatCut)
	peristyleG60(x0, y0, x1, y1, 8, 15, func(x, y float64) {
		if y == y1 && math.Abs(x-2.7) < .02 {
			return
		}
		colG60(m, x, y, z, ch, .04, 2, 6, gs, gilt)
	})
	// 큰 문: 주랑 사이에 선 문틀과 상인방, 안뜰에서 오르는 비탈길
	m.Box(2.56, 2.64, z, 2.63, 2.77, z+.72, gs, gs)
	m.Box(2.77, 2.64, z, 2.84, 2.77, z+.72, gs, gs)
	m.Box(2.53, 2.62, z+.72, 2.87, 2.79, z+.8, gs.Scale(1.03), gs)
	m.primBegin()
	m.Face(dark, v3(2.63, 2.7, z), v3(2.77, 2.7, z), v3(2.77, 2.7, z+.72), v3(2.63, 2.7, z+.72))
	m.Face(gs.Scale(.9), v3(2.5, 2.76, z), v3(2.9, 2.76, z), v3(2.9, 3.55, .06), v3(2.5, 3.55, .06))
	m.Face(gs.Scale(.8), v3(2.9, 2.76, .06), v3(2.9, 2.76, z), v3(2.9, 3.55, .06))
	m.Face(gs.Scale(.8), v3(2.5, 2.76, .06), v3(2.5, 2.76, z), v3(2.5, 3.55, .06))
	m.primEnd()
	// 엔타블러처(부조 프리즈), 평지붕 테라스, 계단 꼴 총안, 짧은 변의 박공
	m.Begin(2)
	ze := z + ch
	m.Box(x0-.05, y0-.05, ze, x1+.05, y1+.05, ze+.12, gs, gs)
	m.Box(x0-.09, y0-.09, ze+.12, x1+.09, y1+.09, ze+.17, gs.Scale(1.03), gs.Scale(.95))
	m.SetMat(MatFlat)
	fr := gs.Scale(.84)
	m.Face(fr, v3(x0-.05, y1+.057, ze+.05), v3(x1+.05, y1+.057, ze+.05), v3(x1+.05, y1+.057, ze+.1), v3(x0-.05, y1+.057, ze+.1))
	m.Face(fr, v3(x1+.057, y0-.05, ze+.05), v3(x1+.057, y1+.05, ze+.05), v3(x1+.057, y1+.05, ze+.1), v3(x1+.057, y0-.05, ze+.1))
	m.SetMat(MatCut)
	zt := ze + .17
	merlonRowG60(m, true, y1+.05, x0+.08, x1-.08, zt, .075, .13, 18, gs)
	merlonRowG60(m, true, y0-.05, x0+.08, x1-.08, zt, .075, .13, 18, gs)
	pedRoofG60(m, false, x1-.07, y0-.09, x1+.09, y1+.09, zt, .2, MatCut, gs.Scale(.95), gs, gs.Scale(.88), 0)
	pedRoofG60(m, false, x0-.09, y0-.09, x0+.07, y1+.09, zt, .2, MatCut, gs.Scale(.95), gs, gs.Scale(.88), 0)
	// 안뜰: 제단, 정결 못, 종려나무, 깃
	m.Begin(3)
	m.SetMat(MatCut)
	m.Box(1.75, 3.1, .06, 2.25, 3.6, .12, gs.Scale(.88), gs)
	m.Box(1.82, 3.17, .12, 2.18, 3.53, .4, gs.Scale(.92), hexc(0x8a8070))
	m.SetMat(MatFlat)
	m.Glow(hexc(0xff8a20), v3(1.93, 3.35, .4), v3(2.07, 3.35, .4), v3(2.0, 3.35, .6))
	m.Glow(hexc(0xffd060), v3(2.0, 3.3, .4), v3(2.0, 3.4, .4), v3(2.0, 3.35, .52))
	m.SetMat(MatCut)
	m.Box(3.15, 3.1, .06, 3.75, 3.6, .14, gs.Scale(.9), gs)
	m.SetMat(MatFlat)
	m.Face(hexc(0x3a7a9a), v3(3.2, 3.15, .147), v3(3.7, 3.15, .147), v3(3.7, 3.55, .147), v3(3.2, 3.55, .147))
	for i, p := range [][2]float64{{.75, 4.75}, {1.3, 4.78}, {3.75, 4.76}, {4.4, 4.74}} {
		pm := treeMesh(2, i)
		scaleAppendG60(m, pm, .62+.06*float64(i%2), float64(i), v3(p[0], p[1], 0))
	}
	m.Begin(3)
	for _, x := range []float64{1.86, 3.14} {
		m.SetMat(MatPlank)
		m.Rod(v3(x, 4.5, 1.0), v3(x, 4.5, 1.5), .012, .009, 4, hexc(0x6a4a2a))
		m.SetMat(MatCloth)
		m.primBegin()
		m.Face(pc, v3(x, 4.5, 1.48), v3(x+.2, 4.5, 1.43), v3(x+.2, 4.5, 1.29), v3(x, 4.5, 1.31))
		m.primEnd()
	}
}
