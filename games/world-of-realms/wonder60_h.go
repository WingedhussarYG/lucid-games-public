package main

import "math"

// 6.0.0 대기념물 세밀화 — H 묶음(고대 서아시아·이집트·초원):
// 아케메네스(페르세폴리스 아파다나), 아시리아(니네베 궁전), 바빌로니아(에테메난키), 수메르(우르의 지구라트),
// 이집트(기자의 피라미드), 히타이트(하투샤 사자문), 몽골(황금 오르도), 타타르(울루그 베그 천문대), 쿠만(사르켈 요새).
// 정면은 햇빛을 받는 +y 쪽에 둔다(+x 면은 그늘이라 세부가 덜 보인다).

func init() {
	wonderFine60["achaemenid"] = apadanaWonderH60
	wonderFine60["ashur"] = ninevehWonderH60
	wonderFine60["babylon"] = etemenankiWonderH60
	wonderFine60["sumer"] = urWonderH60
	wonderFine60["kemet"] = gizaWonderH60
	wonderFine60["hatti"] = lionGateWonderH60
	wonderFine60["ulus"] = goldenOrdoWonderH60
	wonderFine60["timurid"] = ulughBegWonderH60
	wonderFine60["kipchaks"] = sarkelWonderH60
}

var darkH60 = hexc(0x1c1610)

// ---- 공통 도우미 ----

// taperH60: 벽이 안으로 기운 상자(경사 벽 기단). in은 윗면이 들어간 너비
func taperH60(m *Mesh, x0, y0, x1, y1, z0, z1, in float64, side, top RGB) {
	defer m.primBegin().primEnd()
	a := [4]V3{v3(x0, y0, z0), v3(x1, y0, z0), v3(x1, y1, z0), v3(x0, y1, z0)}
	b := [4]V3{v3(x0+in, y0+in, z1), v3(x1-in, y0+in, z1), v3(x1-in, y1-in, z1), v3(x0+in, y1-in, z1)}
	m.Face(top, b[0], b[1], b[2], b[3])
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		m.Face(side, a[i], a[j], b[j], b[i])
	}
}

// pilasterH60: 벽면에 붙는 버팀벽(벽기둥). a(아래)·b(위)는 벽면 위 중심선, (tx,ty)는 벽 방향, (nx,ny)는 바깥쪽
func pilasterH60(m *Mesh, a, b V3, tx, ty, nx, ny, w, d float64, c RGB) {
	defer m.primBegin().primEnd()
	t, n := v3(tx*w/2, ty*w/2, 0), v3(nx*d, ny*d, 0)
	a0, a1, b0, b1 := a.Sub(t), a.Add(t), b.Sub(t), b.Add(t)
	m.Face(c, a0.Add(n), a1.Add(n), b1.Add(n), b0.Add(n))
	m.Face(c.Scale(.88), a0, a0.Add(n), b0.Add(n), b0)
	m.Face(c.Scale(.88), a1, a1.Add(n), b1.Add(n), b1)
	m.Face(c.Scale(1.06), b0, b1, b1.Add(n), b0.Add(n))
}

// flightH60: (x0,y0,z0)에서 (x1,y1,z1)로 오르는 곧은 계단(축 방향만). w 폭, zb 밑면 높이, n 단
func flightH60(m *Mesh, x0, y0, z0, x1, y1, z1, w, zb float64, n int, c RGB) {
	alongX := math.Abs(x1-x0) > math.Abs(y1-y0)
	for i := 0; i < n; i++ {
		t0, t1 := float64(i)/float64(n), float64(i+1)/float64(n)
		z := z0 + (z1-z0)*t1
		top := c.Scale(ternF(i%2 == 0, 1.04, .94))
		if alongX {
			a, b := x0+(x1-x0)*t0, x0+(x1-x0)*t1
			m.Box(math.Min(a, b), y0-w/2, zb, math.Max(a, b), y0+w/2, z, c.Scale(.84), top)
		} else {
			a, b := y0+(y1-y0)*t0, y0+(y1-y0)*t1
			m.Box(x0-w/2, math.Min(a, b), zb, x0+w/2, math.Max(a, b), z, c.Scale(.84), top)
		}
	}
}

// rampWallH60: 계단 옆 난간 벽. a(아래 끝)·b(위 끝)를 잇는 비탈을 따라 윗변이 hgt만큼 올라온다. t 두께, zb 밑면
func rampWallH60(m *Mesh, a, b V3, t, zb, hgt float64, c RGB) {
	defer m.primBegin().primEnd()
	dx, dy := b.X-a.X, b.Y-a.Y
	l := math.Hypot(dx, dy)
	n := v3(-dy/l*t/2, dx/l*t/2, 0)
	lo := func(p V3, s float64) V3 { q := p.Add(n.Mul(s)); q.Z = zb; return q }
	hi := func(p V3, s float64) V3 { q := p.Add(n.Mul(s)); q.Z = p.Z + hgt; return q }
	for _, s := range []float64{-1, 1} {
		m.Face(c, lo(a, s), lo(b, s), hi(b, s), hi(a, s))
	}
	m.Face(c.Scale(1.08), hi(a, -1), hi(b, -1), hi(b, 1), hi(a, 1))
	m.Face(c.Scale(.9), lo(a, -1), lo(a, 1), hi(a, 1), hi(a, -1))
	m.Face(c.Scale(.9), lo(b, -1), lo(b, 1), hi(b, 1), hi(b, -1))
}

// merlonsH60: 선분 (x0,y0)-(x1,y1)(축 방향)을 따라 총안을 놓는다. kind 0 네모, 1 계단꼴(메소포타미아·페르시아), 2 둥근 세모(히타이트)
func merlonsH60(m *Mesh, x0, y0, x1, y1, z, w, h, t float64, kind int, c RGB) {
	l := math.Hypot(x1-x0, y1-y0)
	n := int(l / (w * 1.75))
	if n < 1 {
		return
	}
	gap := (l - float64(n)*w) / float64(n)
	ux, uy := math.Abs(x1-x0)/l, math.Abs(y1-y0)/l
	sx, sy := (x1-x0)/l, (y1-y0)/l
	for i := 0; i < n; i++ {
		s := gap/2 + float64(i)*(w+gap) + w/2
		cx, cy := x0+sx*s, y0+sy*s
		hx, hy := ux*w/2+uy*t/2, uy*w/2+ux*t/2
		switch kind {
		case 1:
			m.Box(cx-hx, cy-hy, z, cx+hx, cy+hy, z+h*.5, c, c.Scale(1.06))
			hx, hy = ux*w/4+uy*t/2, uy*w/4+ux*t/2
			m.Box(cx-hx, cy-hy, z+h*.5, cx+hx, cy+hy, z+h, c, c.Scale(1.06))
		case 2:
			m.Box(cx-hx, cy-hy, z, cx+hx, cy+hy, z+h*.45, c, c)
			m.Pyramid(cx-hx, cy-hy, cx+hx, cy+hy, z+h*.45, h*.55, c.Scale(1.04))
		default:
			m.Box(cx-hx, cy-hy, z, cx+hx, cy+hy, z+h, c, c.Scale(1.06))
		}
	}
}

// oboxH60: 중심 (cx,cy), 방향 ang으로 돌린 상자(길이 반 hl, 폭 반 hw)
func oboxH60(m *Mesh, cx, cy, ang, hl, hw, z0, z1 float64, side, top RGB) {
	defer m.primBegin().primEnd()
	c, s := math.Cos(ang), math.Sin(ang)
	p := func(u, v, z float64) V3 { return v3(cx+c*u-s*v, cy+s*u+c*v, z) }
	q := [4][2]float64{{-hl, -hw}, {hl, -hw}, {hl, hw}, {-hl, hw}}
	m.Face(top, p(q[0][0], q[0][1], z1), p(q[1][0], q[1][1], z1), p(q[2][0], q[2][1], z1), p(q[3][0], q[3][1], z1))
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		m.Face(side, p(q[i][0], q[i][1], z0), p(q[j][0], q[j][1], z0), p(q[j][0], q[j][1], z1), p(q[i][0], q[i][1], z1))
	}
}

// placeH60: 따로 짠 부품을 ang만큼 돌려 (x,y,z)에 놓는다(부품의 원점 기준)
func placeH60(m *Mesh, sub *Mesh, x, y, z, ang float64) {
	sub.Transform(func(p V3) V3 { return rotZ(p, ang).Add(v3(x, y, z)) })
	m.Append(sub)
}

// palmH60: 대추야자
func palmH60(m *Mesh, x, y, z0, h float64) {
	om := m.SetMat(MatBark)
	defer m.SetMat(om)
	t := v3(x+.03, y+.015, z0+h)
	m.Rod(v3(x, y, z0), t, .024, .017, 5, hexc(0x7c6444))
	m.SetMat(MatLeaf)
	for i := 0; i < 8; i++ {
		a := 2*math.Pi*float64(i)/8 + x*3.1 + y*1.7
		dx, dy := math.Cos(a), math.Sin(a)
		g := hexc(0x4e7a32).Scale(.9 + .2*float64(i%3)/2)
		mid := t.Add(v3(dx*.12, dy*.12, .05))
		end := t.Add(v3(dx*.27, dy*.27, -.08))
		px, py := -dy*.04, dx*.04
		m.Face(g, t, mid.Add(v3(px, py, 0)), mid.Sub(v3(px, py, 0)))
		m.Face(g.Scale(.9), mid.Add(v3(px, py, 0)), end, mid.Sub(v3(px, py, 0)))
	}
	m.SetMat(MatFlat)
	m.Sphere(t.X, t.Y, t.Z-.02, .03, 5, hexc(0xa86a2a))
}

// ---- 수메르: 우르의 지구라트 ----

// urWonderH60: 우르남무의 지구라트(기원전 21세기, 울리의 복원안).
// 62.5×43m의 긴네모 3층단, 안으로 기운 구운 벽돌 벽과 납작한 버팀벽·물빼기 구멍, 정면에서 한 문루로 모이는 세 갈래 계단
// (가운데 하나, 벽을 따라 오르는 둘), 계단 사이의 버팀 보루. 꼭대기 난나 신전과 문루의 꼴은 추정.
func urWonderH60(m *Mesh, civ *CivData, pc RGB) {
	sand := hexc(0xd8c498)
	brick := hexc(0xb47f52)
	lite := brick.Mix(hexc(0xecd6a8), .4)
	const z1, z2, z3, z4 = .09, 1.09, 1.64, 1.96
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.08, .08, 0, 4.92, 4.92, .05, sand.Scale(.88), sand)
	m.SetMat(MatBrick)
	m.Box(.3, .2, .05, 4.7, 4.86, z1, brick.Scale(.8), brick.Mix(sand, .55)) // 성역 마당의 벽돌 포장

	// 1층단: 안으로 기운 벽과 버팀벽
	m.Begin(1)
	taperH60(m, .55, .35, 4.45, 3.05, z1, z2, .1, brick, lite)
	for x := .75; x < 4.3; x += .35 {
		pilasterH60(m, v3(x, 3.05, z1), v3(x, 2.95, z2), 1, 0, 0, 1, .17, .04, brick.Scale(1.07))
	}
	for y := .55; y < 2.95; y += .35 {
		pilasterH60(m, v3(4.45, y, z1), v3(4.35, y, z2), 0, 1, 1, 0, .17, .04, brick.Scale(1.07))
	}
	// 2·3층단(뒤쪽으로 물려 앞 테라스가 넓다)
	taperH60(m, 1.38, .75, 3.62, 2.38, z2, z3, .05, brick.Scale(1.04), lite)
	for x := 1.56; x < 3.5; x += .3 {
		if math.Abs(x-2.5) > .2 {
			pilasterH60(m, v3(x, 2.38, z2), v3(x, 2.33, z3), 1, 0, 0, 1, .14, .03, brick.Scale(1.1))
		}
	}
	for y := .93; y < 2.3; y += .3 {
		pilasterH60(m, v3(3.62, y, z2), v3(3.57, y, z3), 0, 1, 1, 0, .14, .03, brick.Scale(1.1))
	}
	taperH60(m, 1.88, 1.05, 3.12, 1.95, z3, z4, .03, brick.Scale(1.08), lite)
	for _, x := range []float64{2.02, 2.24, 2.76, 2.98} {
		pilasterH60(m, v3(x, 1.95, z3), v3(x, 1.92, z4), 1, 0, 0, 1, .11, .025, brick.Scale(1.14))
	}
	for y := 1.2; y < 1.9; y += .22 {
		pilasterH60(m, v3(3.12, y, z3), v3(3.09, y, z4), 0, 1, 1, 0, .11, .025, brick.Scale(1.14))
	}

	// 세 갈래 계단
	step := brick.Mix(hexc(0xf0dcb0), .5)
	flightH60(m, .7, 3.2, z1, 2.2, 3.2, z2, .38, z1, 18, step)
	flightH60(m, 4.3, 3.2, z1, 2.8, 3.2, z2, .38, z1, 18, step)
	rampWallH60(m, v3(.7, 3.42, z1), v3(2.2, 3.42, z2), .06, z1, .09, brick.Scale(1.05))
	rampWallH60(m, v3(4.3, 3.42, z1), v3(2.8, 3.42, z2), .06, z1, .09, brick.Scale(1.05))
	m.Box(2.2, 2.95, z1, 2.8, 3.45, z2, brick, lite) // 세 계단이 만나는 단
	flightH60(m, 2.5, 4.8, z1, 2.5, 3.45, z2, .42, z1, 20, step)
	for _, s := range []float64{-1, 1} {
		rampWallH60(m, v3(2.5+s*.24, 4.8, z1), v3(2.5+s*.24, 3.45, z2), .06, z1, .09, brick.Scale(1.05))
		// 계단 사이의 버팀 보루
		bx := 2.5 + s*.46
		m.Box(bx-.18, 3.45, z1, bx+.18, 3.82, z1+.46, brick.Scale(.98), lite)
		pilasterH60(m, v3(bx, 3.82, z1), v3(bx, 3.82, z1+.46), 1, 0, 0, 1, .16, .03, brick.Scale(1.07))
	}
	// 문루(추정): 세 계단이 모이는 곳
	gate := brick.Scale(1.1)
	m.Box(2.16, 2.9, z2, 2.34, 3.22, z2+.5, gate, lite)
	m.Box(2.66, 2.9, z2, 2.84, 3.22, z2+.5, gate, lite)
	m.Box(2.16, 2.9, z2+.36, 2.84, 3.22, z2+.52, gate, lite)
	merlonsH60(m, 2.16, 3.19, 2.84, 3.19, z2+.52, .07, .06, .05, 1, lite)
	// 윗단으로 오르는 가운데 계단
	flightH60(m, 2.5, 2.9, z2, 2.5, 2.36, z3, .3, z2, 7, step)
	flightH60(m, 2.5, 2.3, z3, 2.5, 1.94, z4, .26, z3, 5, step)
	for _, s := range []float64{-1, 1} {
		rampWallH60(m, v3(2.5+s*.17, 2.9, z2), v3(2.5+s*.17, 2.36, z3), .04, z2, .06, brick.Scale(1.05))
	}

	// 층단 가장자리의 낮은 난간
	for _, r := range [][5]float64{{.65, .45, 4.35, 2.95, z2}, {1.43, .8, 3.57, 2.33, z3}, {1.91, 1.08, 3.09, 1.92, z4}} {
		x0, y0, x1, y1, z := r[0], r[1], r[2], r[3], r[4]
		m.Box(x1-.04, y0, z, x1, y1, z+.05, lite, lite)
		m.Box(x0, y0, z, x0+.04, y1, z+.05, lite, lite)
		m.Box(x0, y0, z, x1, y0+.04, z+.05, lite, lite)
		m.Box(x0, y1-.04, z, 2.5-.3, y1, z+.05, lite, lite)
		m.Box(2.5+.3, y1-.04, z, x1, y1, z+.05, lite, lite)
	}
	// 성역 담(에테멘니구르 테라스의 벽감 담, 줄여서): 뒤·양옆, 정면은 낮은 문 기둥
	wc := brick.Scale(1.02)
	for _, w := range [][4]float64{{.3, .2, .44, 4.3}, {4.56, .2, 4.7, 3.3}, {.3, .2, 4.7, .32}} {
		m.Box(w[0], w[1], .05, w[2], w[3], .5, wc, lite)
	}
	for y := .4; y < 4.25; y += .28 {
		pilasterH60(m, v3(.44, y, z1), v3(.44, y, .47), 0, 1, 1, 0, .12, .025, brick.Scale(1.1))
		if y < 3.25 {
			pilasterH60(m, v3(4.7, y, .05), v3(4.7, y, .47), 0, 1, 1, 0, .12, .025, brick.Scale(1.1))
		}
	}
	for x := .6; x < 4.5; x += .28 {
		pilasterH60(m, v3(x, .32, z1), v3(x, .32, .47), 1, 0, 0, 1, .12, .025, brick.Scale(1.1))
	}
	m.Box(.26, 4.3, .05, .48, 4.5, .62, wc.Scale(1.05), lite)
	m.Box(4.52, 3.3, .05, 4.74, 3.5, .62, wc.Scale(1.05), lite)

	// 꼭대기 신전: 흰 회벽에 벽감, 붉은 문
	m.Begin(2)
	m.SetMat(MatPlaster)
	white := hexc(0xe6dcc4)
	m.Box(2.08, 1.16, z4, 2.92, 1.78, z4+.46, white, hexc(0xb89a70))
	for _, x := range []float64{2.16, 2.3, 2.7, 2.84} {
		pilasterH60(m, v3(x, 1.78, z4), v3(x, 1.78, z4+.42), 1, 0, 0, 1, .07, .02, white.Scale(1.05))
	}
	for y := 1.26; y < 1.75; y += .14 {
		pilasterH60(m, v3(2.92, y, z4), v3(2.92, y, z4+.42), 0, 1, 1, 0, .07, .02, white.Scale(1.05))
	}
	m.Box(2.05, 1.13, z4+.46, 2.95, 1.81, z4+.52, white.Scale(.96), hexc(0xb89a70))
	m.SetMat(MatFlat)
	m.Face(hexc(0x7a2a1c), v3(2.38, 1.795, z4), v3(2.62, 1.795, z4), v3(2.62, 1.795, z4+.32), v3(2.38, 1.795, z4+.32))
	m.Face(darkH60, v3(2.42, 1.8, z4), v3(2.58, 1.8, z4), v3(2.58, 1.8, z4+.28), v3(2.42, 1.8, z4+.28))

	// 물빼기 구멍(1층단 벽의 두 줄)
	m.Begin(3)
	for _, zz := range []float64{.22, .46, .72} {
		in := .1 * zz
		for x := .925; x < 4.3; x += .35 {
			if zz < .55 && math.Abs(x-2.5) < 1.6 {
				continue // 옆 계단 뒤
			}
			m.Face(darkH60, v3(x-.018, 3.063-in, z1+zz), v3(x+.018, 3.063-in, z1+zz), v3(x+.018, 3.06-in, z1+zz+.06), v3(x-.018, 3.06-in, z1+zz+.06))
		}
		for y := .725; y < 2.9; y += .35 {
			m.Face(darkH60, v3(4.463-in, y-.018, z1+zz), v3(4.463-in, y+.018, z1+zz), v3(4.46-in, y+.018, z1+zz+.06), v3(4.46-in, y-.018, z1+zz+.06))
		}
	}
	// 달의 신 난나의 초승달 표지와 깃
	m.SetMat(MatMetal)
	m.Rod(v3(2.5, 1.47, z4+.52), v3(2.5, 1.47, z4+.95), .014, .012, 4, hexc(0x6a5030))
	for i := 0; i < 6; i++ {
		a0, a1 := math.Pi*(1.1+.8*float64(i)/6), math.Pi*(1.1+.8*float64(i+1)/6)
		p := func(a, r float64) V3 { return v3(2.5+math.Cos(a)*r, 1.47, z4+1.05+math.Sin(a)*r) }
		m.Face(cGold, p(a0, .1), p(a1, .1), p(a1, .1-.035*math.Sin(math.Pi*float64(i+1)/6)), p(a0, .1-.035*math.Sin(math.Pi*float64(i)/6)))
	}
	m.SetMat(MatCloth)
	m.Face(pc, v3(2.5, 1.47, z4+.9), v3(2.5, 1.25, z4+.86), v3(2.5, 1.25, z4+.74), v3(2.5, 1.47, z4+.78))

	// 성역의 부속 건물(낮은 벽감 벽 신전)과 제단, 대추야자
	m.Begin(2)
	m.SetMat(MatBrick)
	for _, b := range [][4]float64{{.38, 3.95, 1.3, 4.72}} {
		m.Box(b[0], b[1], z1, b[2], b[3], z1+.3, brick.Scale(1.04), lite.Scale(.95))
		m.Box(b[0]+.08, b[1]+.08, z1+.3, b[2]-.08, b[3]-.08, z1+.31, lite.Scale(.8), lite.Scale(.8))
		for x := b[0] + .12; x < b[2]-.05; x += .2 {
			pilasterH60(m, v3(x, b[3], z1), v3(x, b[3], z1+.28), 1, 0, 0, 1, .09, .02, brick.Scale(1.12))
		}
		for y := b[1] + .12; y < b[3]-.05; y += .2 {
			pilasterH60(m, v3(b[2], y, z1), v3(b[2], y, z1+.28), 0, 1, 1, 0, .09, .02, brick.Scale(1.12))
		}
	}
	m.Box(1.72, 4.42, z1, 1.98, 4.62, z1+.12, lite, lite)
	m.SetMat(MatFlat)
	m.Glow(hexc(0xffa030), v3(1.79, 4.52, z1+.12), v3(1.91, 4.52, z1+.12), v3(1.85, 4.52, z1+.3))
	palmH60(m, 3.5, 4.6, z1, .6)
	palmH60(m, 4.2, 4.3, z1, .5)
	palmH60(m, 4.56, 3.5, z1, .7)
	palmH60(m, .75, 3.62, z1, .66)
	palmH60(m, 3.9, 4.62, z1, .46)
	palmH60(m, 1.5, 4.25, z1, .5)
	// 봉헌 항아리
	m.SetMat(MatMud)
	for _, p := range [][2]float64{{2.05, 4.66}, {2.14, 4.58}, {2.95, 4.66}, {3.05, 4.58}} {
		m.Lathe(p[0], p[1], z1, .11, [][2]float64{{0, .02}, {.5, .04}, {.85, .025}, {1, .032}}, 6, hexc(0xa8683c), true)
	}
}

// ---- 바빌로니아: 에테메난키 ----

// etemenankiWonderH60: 바빌론의 에테메난키(네부카드네자르 2세 재건, 에사길라 서판의 치수와 슈미트 복원안).
// 밑변 91m·높이 91m, 일곱 층: 1층 33m, 2층 18m, 3~6층 6m씩, 꼭대기 15m의 푸른 유약 벽돌 신전.
// 남쪽 정면의 가운데 큰 계단(2층단 문까지)과 벽을 따라 오르는 양옆 계단. 성역 담과 푸른 문탑은 추정(줄여서 넣음).
func etemenankiWonderH60(m *Mesh, civ *CivData, pc RGB) {
	sand := hexc(0xdccaa0)
	brick := hexc(0xcaa46e)
	lite := hexc(0xecd9aa)
	blue := hexc(0x2548a8)
	blueL := hexc(0x3f6fd0)
	gold := hexc(0xe2b23a)
	const cx, cy = 2.5, 1.8
	zs := []float64{.08, 1.30, 1.97, 2.19, 2.41, 2.63, 2.85}
	ws := []float64{3.0, 2.6, 2.0, 1.7, 1.42, 1.12}
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.08, .08, 0, 4.92, 4.92, .05, sand.Scale(.88), sand)
	m.SetMat(MatBrick)
	m.Box(.34, .28, .05, 4.66, 4.86, zs[0], brick.Scale(.8), brick.Mix(sand, .6))

	// 여섯 층단: 버팀벽이 줄지은 벽돌 벽. 아래 두 단은 계단꼴 총안, 위 네 단은 푸른 유약 띠
	m.Begin(1)
	np := []int{9, 8, 6, 5, 4, 3}
	for i := 0; i < 6; i++ {
		h := ws[i] / 2
		in := ternF(i < 2, .03, .012)
		c := brick.Mix(lite, .12*float64(i))
		x0, y0, x1, y1 := cx-h, cy-h, cx+h, cy+h
		taperH60(m, x0, y0, x1, y1, zs[i], zs[i+1], in, c, lite)
		top := zs[i+1] - ternF(i < 2, .03, .05)
		sp := ws[i] / float64(np[i])
		for k := 0; k < np[i]; k++ {
			u := -h + sp*(float64(k)+.5)
			if i >= 2 || math.Abs(u) > .3 {
				pilasterH60(m, v3(cx+u, y1, zs[i]), v3(cx+u, y1-in, top), 1, 0, 0, 1, sp*.5, .035, c.Scale(1.08))
			}
			pilasterH60(m, v3(x1, cy+u, zs[i]), v3(x1-in, cy+u, top), 0, 1, 1, 0, sp*.5, .035, c.Scale(1.08))
		}
		if i < 2 {
			merlonsH60(m, x0+in, y1-in-.025, x1-in, y1-in-.025, zs[i+1], .085, .08, .05, 1, lite)
			merlonsH60(m, x1-in-.025, y0+in, x1-in-.025, y1-in, zs[i+1], .085, .08, .05, 1, lite)
		} else {
			m.SetMat(MatTile)
			e := .012
			m.Box(x0+in-e, y0+in-e, zs[i+1]-.05, x1-in+e, y1-in+e, zs[i+1], blue, lite)
			m.SetMat(MatBrick)
		}
	}

	// 정면 계단: 가운데 큰 계단은 1층단을 넘어 2층단의 문까지, 양옆 계단은 1층단 벽을 따라
	step := lite.Scale(1.02)
	yf := cy + ws[0]/2 // 1층단 정면
	flightH60(m, cx, 4.64, zs[0], cx, 3.2, 1.6, .46, zs[0], 20, step)
	for _, s := range []float64{-1, 1} {
		rampWallH60(m, v3(cx+s*.26, 4.64, zs[0]), v3(cx+s*.26, 3.2, 1.6), .06, zs[0], .1, brick.Scale(1.06))
		flightH60(m, cx+s*1.45, yf+.15, zs[0], cx+s*.3, yf+.15, zs[1], .34, zs[0], 14, step)
		rampWallH60(m, v3(cx+s*1.45, yf+.33, zs[0]), v3(cx+s*.3, yf+.33, zs[1]), .05, zs[0], .09, brick.Scale(1.06))
	}
	// 2층단의 문(푸른 유약 벽돌)
	m.SetMat(MatTile)
	m.Box(cx-.34, 3.0, zs[1], cx-.2, 3.22, 2.06, blue, blueL)
	m.Box(cx+.2, 3.0, zs[1], cx+.34, 3.22, 2.06, blue, blueL)
	m.Box(cx-.34, 3.0, 1.9, cx+.34, 3.22, 2.06, blue, blueL)
	merlonsH60(m, cx-.34, 3.19, cx+.34, 3.19, 2.06, .06, .06, .05, 1, blueL)
	m.SetMat(MatFlat)
	m.Face(gold, v3(cx-.34, 3.225, 1.93), v3(cx+.34, 3.225, 1.93), v3(cx+.34, 3.225, 1.96), v3(cx-.34, 3.225, 1.96))
	m.Face(darkH60, v3(cx-.2, 3.05, 1.6), v3(cx+.2, 3.05, 1.6), v3(cx+.2, 3.05, 1.9), v3(cx-.2, 3.05, 1.9))
	// 윗단을 잇는 가운데 계단
	m.SetMat(MatBrick)
	for i := 2; i < 6; i++ {
		ya, yb := cy+ws[i-1]/2-.02, cy+ws[i]/2-.03
		flightH60(m, cx, ya, zs[i], cx, yb, zs[i+1], .26, zs[i], 4, step)
	}

	// 꼭대기 신전: 푸른 유약 벽돌, 금빛 띠와 뿔
	m.Begin(2)
	m.SetMat(MatTile)
	zt := zs[6]
	tx0, ty0, tx1, ty1 := cx-.4, cy-.37, cx+.4, cy+.37
	m.Box(tx0, ty0, zt, tx1, ty1, zt+.5, blue, blue.Scale(.8))
	for k := 0; k < 5; k++ {
		u := -.32 + .16*float64(k)
		if k != 2 {
			pilasterH60(m, v3(cx+u, ty1, zt), v3(cx+u, ty1, zt+.44), 1, 0, 0, 1, .07, .025, blueL)
		}
		pilasterH60(m, v3(tx1, cy+u*.92, zt), v3(tx1, cy+u*.92, zt+.44), 0, 1, 1, 0, .07, .025, blueL)
	}
	m.SetMat(MatMetal)
	m.Box(tx0-.02, ty0-.02, zt+.44, tx1+.02, ty1+.02, zt+.5, gold, blue.Scale(.8))
	m.SetMat(MatTile)
	merlonsH60(m, tx0, ty1-.02, tx1, ty1-.02, zt+.5, .07, .07, .05, 1, blueL)
	merlonsH60(m, tx1-.02, ty0, tx1-.02, ty1, zt+.5, .07, .07, .05, 1, blueL)
	m.SetMat(MatMetal)
	for _, p := range [][2]float64{{tx0, ty0}, {tx1, ty0}, {tx1, ty1}, {tx0, ty1}} {
		m.Rod(v3(p[0], p[1], zt+.5), v3(p[0]+(p[0]-cx)*.12, p[1]+(p[1]-cy)*.12, zt+.72), .03, .004, 5, gold)
	}
	m.SetMat(MatFlat)
	m.Face(gold, v3(cx-.11, ty1+.012, zt), v3(cx+.11, ty1+.012, zt), v3(cx+.11, ty1+.012, zt+.34), v3(cx-.11, ty1+.012, zt+.34))
	m.Face(darkH60, v3(cx-.07, ty1+.018, zt), v3(cx+.07, ty1+.018, zt), v3(cx+.07, ty1+.018, zt+.29), v3(cx-.07, ty1+.018, zt+.29))
	m.SetMat(MatCloth)
	m.Rod(v3(cx, cy, zt+.5), v3(cx, cy, zt+.95), .012, .01, 4, hexc(0x6a5030))
	m.Face(pc, v3(cx, cy, zt+.94), v3(cx, cy-.24, zt+.9), v3(cx, cy-.24, zt+.78), v3(cx, cy, zt+.8))

	// 성역 담(버팀 탑과 계단꼴 총안)과 정면의 푸른 문탑 한 쌍
	m.Begin(1)
	m.SetMat(MatBrick)
	wc := brick.Scale(1.02)
	m.Box(.2, .14, .05, 4.8, .3, .44, wc, lite)
	for _, x := range []float64{.2, 4.64} {
		m.Box(x, .14, .05, x+.16, 4.2, .44, wc, lite)
		for y := .14; y < 4.3; y += 1.0 {
			m.Box(x-.04, y, .05, x+.2, y+.3, .56, wc.Scale(1.05), lite)
			merlonsH60(m, x+.17, y, x+.17, y+.3, .56, .06, .06, .05, 1, lite)
		}
		merlonsH60(m, x+.13, .44, x+.13, 4.2, .44, .07, .07, .05, 1, lite)
	}
	m.SetMat(MatTile)
	for _, s := range []float64{-1, 1} {
		px := cx + s*.62
		m.Box(px-.16, 4.4, zs[0], px+.16, 4.78, .86, blue, blueL)
		merlonsH60(m, px-.16, 4.75, px+.16, 4.75, .86, .06, .07, .05, 1, blueL)
		merlonsH60(m, px+.13, 4.4, px+.13, 4.78, .86, .06, .07, .05, 1, blueL)
		m.SetMat(MatFlat)
		for _, zz := range []float64{.3, .74} {
			m.Face(gold, v3(px-.16, 4.792, zz), v3(px+.16, 4.792, zz), v3(px+.16, 4.792, zz+.035), v3(px-.16, 4.792, zz+.035))
			m.Face(gold, v3(px+.172, 4.4, zz), v3(px+.172, 4.78, zz), v3(px+.172, 4.78, zz+.035), v3(px+.172, 4.4, zz+.035))
		}
		// 유약 벽돌의 짐승 무늬(황소·용)를 점으로
		for r := 0; r < 2; r++ {
			for k := 0; k < 2; k++ {
				x, zz := px-.08+.16*float64(k), .42+.16*float64(r)
				m.Face(ternRGB((r+k)%2 == 0, gold, hexc(0xe8e0d0)), v3(x-.04, 4.792, zz), v3(x+.04, 4.792, zz), v3(x+.04, 4.792, zz+.06), v3(x-.04, 4.792, zz+.06))
			}
		}
		m.SetMat(MatTile)
	}
	palmH60(m, .75, 4.5, zs[0], .7)
	palmH60(m, 1.2, 4.2, zs[0], .56)
	palmH60(m, 4.25, 4.45, zs[0], .66)
	palmH60(m, 3.85, 4.15, zs[0], .52)
}

// ---- 이집트: 기자의 피라미드 ----

// pyramidH60: 겉돌(화장석)을 입힌 피라미드. 켜마다 밝기를 조금 달리하고 꼭대기에 금빛 머릿돌. gran>0이면 아래 그 비율은 붉은 화강암
func pyramidH60(m *Mesh, cx, cy, z0, base, h float64, c RGB, gran float64) {
	defer m.primBegin().primEnd()
	const n = 20
	om := m.M
	defer m.SetMat(om)
	for k := 0; k < n; k++ {
		t0, t1 := float64(k)/n, float64(k+1)/n
		if k == n-1 {
			t1 = .93
		}
		col := c.Scale(ternF(k%2 == 0, 1, .955))
		m.SetMat(MatCut)
		if t1 <= gran+1e-9 {
			col = hexc(0xb47a66).Scale(ternF(k%2 == 0, 1, .94))
		}
		r0, r1 := base/2*(1-t0), base/2*(1-t1)
		ring := func(r, z float64) [4]V3 {
			return [4]V3{v3(cx-r, cy-r, z), v3(cx+r, cy-r, z), v3(cx+r, cy+r, z), v3(cx-r, cy+r, z)}
		}
		a, b := ring(r0, z0+h*t0), ring(r1, z0+h*t1)
		for i := 0; i < 4; i++ {
			j := (i + 1) % 4
			m.Face(col, a[i], a[j], b[j], b[i])
		}
	}
	m.SetMat(MatMetal)
	r := base / 2 * .07
	m.Pyramid(cx-r, cy-r, cx+r, cy+r, z0+h*.93, h*.07, hexc(0xf0c648))
}

// gizaTempleH60: 장제전·하곡 신전(안뜰이 있는 낮은 석조 건물). 문은 +x(동쪽)
func gizaTempleH60(m *Mesh, x0, y0, x1, y1, z0, h float64, c RGB) {
	m.Box(x0, y0, z0, x1, y1, z0+h, c, c.Scale(1.06))
	om := m.SetMat(MatFlat)
	ix, iy := (x1-x0)*.22, (y1-y0)*.22
	m.Face(c.Scale(.6), v3(x0+ix, y0+iy, z0+h+.004), v3(x1-ix, y0+iy, z0+h+.004), v3(x1-ix, y1-iy, z0+h+.004), v3(x0+ix, y1-iy, z0+h+.004))
	for _, t := range []float64{.3, .7} {
		y := y0 + (y1-y0)*t
		m.Face(darkH60, v3(x1+.008, y-.025, z0), v3(x1+.008, y+.025, z0), v3(x1+.008, y+.025, z0+h*.7), v3(x1+.008, y-.025, z0+h*.7))
	}
	m.SetMat(om)
}

// gizaWonderH60: 기자 고원. 동쪽(나일 쪽)이 +x, 남쪽이 +y — 남동쪽에서 바라본 배치.
// 쿠푸(230m)·카프레(215m, 조금 높은 암반 위, 더 가파름)·멘카우레(103m, 아래 16켜는 붉은 화강암)가 북동~남서 대각선으로 서고,
// 쿠푸 동쪽과 멘카우레 남쪽에 왕비 피라미드 셋씩, 동쪽 면의 장제전에서 하곡 신전으로 내려가는 참배길, 카프레 하곡 신전 옆의 스핑크스.
// 흰 투라 석회암 겉돌과 금빛 머릿돌은 지어진 때의 모습(추정 복원).
func gizaWonderH60(m *Mesh, civ *CivData, pc RGB) {
	sand := hexc(0xe4d3a6)
	lime := hexc(0xf3ead2)
	stone := hexc(0xd9c8a0)
	rock := hexc(0xcdb98c)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.08, .08, 0, 4.92, 4.92, .05, sand.Scale(.86), sand)
	// 고원의 암반 단(서쪽이 높다)과 나일 쪽 물길·경작지
	m.SetMat(MatRock)
	m.Box(.1, .1, .05, 2.84, 3.72, .11, rock.Scale(.9), sand.Mix(rock, .5))
	m.SetMat(MatFlat)
	m.Face(hexc(0x7f9a52), v3(4.3, 3.95, .052), v3(4.92, 3.95, .052), v3(4.92, 4.92, .052), v3(3.5, 4.92, .052), v3(3.5, 4.5, .052), v3(4.3, 4.5, .052))
	m.Face(hexc(0x4a7fa0), v3(4.42, 4.06, .056), v3(4.92, 4.06, .056), v3(4.92, 4.42, .056), v3(4.42, 4.42, .056))

	// 세 피라미드(중심 x, y, 밑변, 바닥 높이)
	ku := [4]float64{3.6, 1.2, 2.0, .05}
	kh := [4]float64{1.6, 2.5, 1.9, .11}
	me := [4]float64{.6, 3.98, .94, .05}
	m.Begin(1)
	pyramidH60(m, ku[0], ku[1], ku[3], ku[2], ku[2]*.636*1.12, lime, 0)
	pyramidH60(m, kh[0], kh[1], kh[3], kh[2], kh[2]*.667*1.12, lime.Scale(.985), .04)
	pyramidH60(m, me[0], me[1], me[3], me[2], me[2]*.633*1.12, lime.Scale(.97), .3)
	// 피라미드 둘레 담
	m.SetMat(MatCut)
	for _, p := range [][4]float64{ku, kh, me} {
		r, z := p[2]/2+.06, p[3]
		for _, b := range [][4]float64{{-r, -r, r, -r + .025}, {-r, r - .025, r, r}, {-r, -r, -r + .025, r}, {r - .025, -r, r, r}} {
			m.Box(p[0]+b[0], p[1]+b[1], z, p[0]+b[2], p[1]+b[3], z+.035, stone, stone.Scale(1.06))
		}
	}
	// 왕비 피라미드: 쿠푸 동쪽 셋(참뿔), 멘카우레 남쪽 셋(하나는 참뿔, 둘은 계단꼴)
	m.Begin(2)
	for i := 0; i < 3; i++ {
		pyramidH60(m, 4.78, 1.42+.26*float64(i), .05, .22, .16, lime.Scale(.96), 0)
	}
	pyramidH60(m, .93, 4.7, .05, .23, .16, lime.Scale(.96), 0)
	m.SetMat(MatCut)
	for _, x := range []float64{.33, .63} {
		for k := 0; k < 4; k++ {
			r := .115 - .025*float64(k)
			m.Box(x-r, 4.7-r, .05+.036*float64(k), x+r, 4.7+r, .05+.036*float64(k+1), stone, stone.Scale(1.08))
		}
	}
	// 장제전(동쪽 면)·참배길·하곡 신전
	gizaTempleH60(m, 4.67, .9, 4.9, 1.24, .05, .1, stone)     // 쿠푸 장제전
	gizaTempleH60(m, 2.62, 2.3, 2.94, 2.72, .11, .13, stone)  // 카프레 장제전
	gizaTempleH60(m, 4.1, 3.42, 4.46, 3.8, .05, .16, stone)   // 카프레 하곡 신전
	gizaTempleH60(m, 4.14, 2.92, 4.46, 3.28, .05, .12, stone) // 스핑크스 신전
	gizaTempleH60(m, 1.14, 3.84, 1.36, 4.12, .05, .1, stone)  // 멘카우레 장제전
	gizaTempleH60(m, 2.7, 4.14, 3.02, 4.44, .05, .12, stone)  // 멘카우레 하곡 신전
	way := func(x0, y0, x1, y1, z0, z1 float64) {
		defer m.primBegin().primEnd()
		dx, dy := x1-x0, y1-y0
		l := math.Hypot(dx, dy)
		nx, ny := -dy/l*.035, dx/l*.035
		a0, a1, b0, b1 := v3(x0-nx, y0-ny, z0), v3(x0+nx, y0+ny, z0), v3(x1-nx, y1-ny, z1), v3(x1+nx, y1+ny, z1)
		up := v3(0, 0, .055)
		m.Face(stone.Scale(1.08), a0.Add(up), a1.Add(up), b1.Add(up), b0.Add(up))
		m.Face(stone.Scale(.92), a0, b0, b0.Add(up), a0.Add(up))
		m.Face(stone.Scale(.92), a1, b1, b1.Add(up), a1.Add(up))
	}
	way(2.94, 2.56, 4.1, 3.6, .11, .05)
	way(1.36, 3.98, 2.7, 4.28, .05, .05)
	// 배 구덩이(쿠푸 남쪽)와 가운데 묘역의 마스타바
	m.SetMat(MatFlat)
	for _, x := range []float64{3.2, 4.0} {
		m.Face(hexc(0x4a3c2a), v3(x-.2, 2.36, .054), v3(x-.12, 2.33, .054), v3(x+.12, 2.33, .054), v3(x+.2, 2.36, .054), v3(x+.12, 2.39, .054), v3(x-.12, 2.39, .054))
	}
	m.SetMat(MatCut)
	for i := 0; i < 5; i++ {
		for j := 0; j < 2; j++ {
			x, y := 3.25+.22*float64(i), 2.5+.14*float64(j)
			taperH60(m, x, y, x+.16, y+.085, .05, .09, .012, stone.Scale(.97), stone.Scale(1.05))
		}
	}
	for i := 0; i < 4; i++ {
		x, y := 1.5+.24*float64(i), 3.72+.05*float64(i%2)
		taperH60(m, x, y, x+.17, y+.09, .05, .09, .012, stone.Scale(.97), stone.Scale(1.05))
	}

	// 신전 안뜰의 네모 기둥(화강암)
	m.SetMat(MatCut)
	gran := hexc(0xb47a66)
	for _, t := range [][5]float64{{4.67, .9, 4.9, 1.24, .15}, {2.62, 2.3, 2.94, 2.72, .24}, {4.1, 3.42, 4.46, 3.8, .21}, {4.14, 2.92, 4.46, 3.28, .17}, {2.7, 4.14, 3.02, 4.44, .17}} {
		for i := 0; i < 3; i++ {
			for j := 0; j < 2; j++ {
				x := t[0] + (t[2]-t[0])*(.36+.28*float64(j))
				y := t[1] + (t[3]-t[1])*(.32+.18*float64(i))
				m.Box(x-.012, y-.012, t[4]-.01, x+.012, y+.012, t[4]+.035, gran, gran)
			}
		}
	}
	// 카프레의 위성 피라미드, 켄트카우스의 계단 무덤, 일꾼 마을 쪽의 '까마귀 벽'
	pyramidH60(m, 1.6, 3.62, .11, .16, .11, lime.Scale(.95), 0)
	m.SetMat(MatCut)
	m.Box(3.3, 3.78, .05, 3.62, 4.02, .13, rock, rock.Scale(1.06))
	m.Box(3.36, 3.82, .13, 3.56, 3.98, .2, stone, stone.Scale(1.06))
	m.Box(3.1, 4.6, .05, 3.45, 4.66, .14, stone.Scale(.95), stone)
	// 동쪽 묘역의 마스타바(쿠푸 왕비 피라미드 남쪽)
	for i := 0; i < 2; i++ {
		for j := 0; j < 3; j++ {
			x, y := 4.5+.2*float64(i), 2.2+.15*float64(j)
			taperH60(m, x, y, x+.15, y+.09, .05, .09, .012, stone.Scale(.97), stone.Scale(1.05))
		}
	}
	// 나루의 배 두 척
	m.SetMat(MatPlank)
	for _, b := range [][2]float64{{4.55, 4.16}, {4.6, 4.32}} {
		m.Ellipsoid(v3(b[0], b[1], .075), v3(b[0]+.26, b[1], .075), .035, 5, hexc(0x8a6238))
		m.Rod(v3(b[0]+.13, b[1], .08), v3(b[0]+.13, b[1], .26), .006, .005, 3, hexc(0x6a4a2c))
		m.SetMat(MatCloth)
		m.Face(hexc(0xece4d0), v3(b[0]+.13, b[1]-.07, .14), v3(b[0]+.13, b[1]+.07, .14), v3(b[0]+.13, b[1]+.07, .25), v3(b[0]+.13, b[1]-.07, .25))
		m.SetMat(MatPlank)
	}

	// 스핑크스: 동쪽(+x)을 보는 사자 몸, 네메스 두건을 쓴 머리
	m.Begin(3)
	sp := NewMesh()
	gizaSphinxH60(sp, hexc(0xd6b67a))
	sp.Transform(func(p V3) V3 { return v3(3.66+p.X*1.35, 3.1+p.Y*1.35, .05+p.Z*1.35) })
	m.Append(sp)
	m.Begin(3)
	palmH60(m, 4.5, 4.58, .05, .55)
	palmH60(m, 4.3, 4.6, .05, .46)
	palmH60(m, 4.0, 4.6, .05, .5)
	palmH60(m, 3.75, 4.62, .05, .44)
	palmH60(m, 4.34, 4.2, .05, .42)
	palmH60(m, 4.6, 4.52, .05, .4)
	m.SetMat(MatCloth)
	for _, y := range []float64{3.5, 3.72} {
		m.Rod(v3(4.49, y, .05), v3(4.49, y, .52), .008, .007, 4, hexc(0x8a6a40))
		m.Face(pc, v3(4.49, y, .52), v3(4.49, y-.11, .49), v3(4.49, y, .41))
	}
}

// gizaSphinxH60: 원점을 몸 가운데로 +x를 보는 스핑크스
func gizaSphinxH60(m *Mesh, c RGB) {
	const x, y, z0 = 0., 0., 0.
	m.SetMat(MatRock)
	// 몸통·엉덩이·앞발
	m.Box(x-.3, y-.075, z0, x+.14, y+.075, z0+.13, c, c.Scale(1.05))
	m.Ellipsoid(v3(x-.34, y, z0+.08), v3(x-.12, y, z0+.1), .095, 6, c)
	for _, s := range []float64{-1, 1} {
		m.Box(x+.1, y+s*.07-.03, z0, x+.42, y+s*.07+.03, z0+.055, c, c.Scale(1.06))
		m.Box(x-.34, y+s*.1-.03, z0, x-.14, y+s*.1+.03, z0+.05, c, c.Scale(1.06))
	}
	// 가슴과 머리
	m.Box(x+.06, y-.07, z0+.1, x+.2, y+.07, z0+.2, c, c)
	m.Sphere(x+.16, y, z0+.27, .065, 7, c.Scale(1.04))
	// 네메스 두건: 금·청 줄무늬 천이 양옆과 뒤로 퍼진다
	m.SetMat(MatCloth)
	gold, blue := hexc(0xe0b84a), hexc(0x2f55a0)
	top := v3(x+.13, y, z0+.36)
	for _, s := range []float64{-1, 1} {
		a, b := v3(x+.19, y+s*.06, z0+.33), v3(x+.2, y+s*.12, z0+.16)
		cc, d := v3(x+.04, y+s*.11, z0+.16), v3(x+.06, y+s*.05, z0+.34)
		m.Face(gold, top, a, b, cc, d)
		m.Face(blue, lerp3(a, b, .35).Add(v3(.004, s*.004, 0)), lerp3(a, b, .6).Add(v3(.004, s*.004, 0)), lerp3(d, cc, .6).Add(v3(0, s*.006, 0)), lerp3(d, cc, .35).Add(v3(0, s*.006, 0)))
	}
	m.Face(gold, top, v3(x+.06, y-.05, z0+.34), v3(x+.04, y-.11, z0+.16), v3(x+.04, y+.11, z0+.16), v3(x+.06, y+.05, z0+.34))
	m.SetMat(MatFlat)
	m.Face(hexc(0x8a4a30), v3(x+.226, y-.03, z0+.24), v3(x+.226, y+.03, z0+.24), v3(x+.226, y+.03, z0+.29), v3(x+.226, y-.03, z0+.29))
}

// qyH60·qxH60: +y 면(y)·+x 면(x)에 살짝 띄워 붙이는 네모 장식
func qyH60(m *Mesh, c RGB, x0, x1, y, z0, z1 float64) {
	m.Face(c, v3(x0, y+.008, z0), v3(x1, y+.008, z0), v3(x1, y+.008, z1), v3(x0, y+.008, z1))
}

func qxH60(m *Mesh, c RGB, y0, y1, x, z0, z1 float64) {
	m.Face(c, v3(x+.008, y0, z0), v3(x+.008, y1, z0), v3(x+.008, y1, z1), v3(x+.008, y0, z1))
}

// ---- 아케메네스: 페르세폴리스 아파다나 ----

// apadanaColumnH60: 종 모양 주춧돌, 가는 기둥 몸, 꽃받침과 쌍황소 주두. axisX면 황소 두 마리가 x축으로 등을 맞댄다
func apadanaColumnH60(m *Mesh, x, y, z0, h float64, axisX bool, shaft, bull RGB) {
	m.SetMat(MatCut)
	m.Lathe(x, y, z0, h*.09, [][2]float64{{0, .078}, {.5, .07}, {1, .046}}, 8, bull.Scale(1.12), false)
	m.SetMat(MatMarble)
	m.Lathe(x, y, z0+h*.09, h*.66, [][2]float64{{0, .044}, {1, .036}}, 8, shaft, false)
	m.SetMat(MatCut)
	m.Lathe(x, y, z0+h*.75, h*.1, [][2]float64{{0, .036}, {.55, .062}, {1, .044}}, 8, shaft.Scale(.92), false)
	zc := z0 + h*.85
	m.Box(x-.04, y-.04, zc, x+.04, y+.04, zc+h*.045, shaft.Scale(.86), shaft.Scale(.86))
	zb, bh := zc+h*.045, h*.105
	dx, dy := .125, .042
	if !axisX {
		dx, dy = dy, dx
	}
	m.Box(x-dx, y-dy, zb, x+dx, y+dy, zb+bh*.72, bull, bull.Scale(1.08))
	for _, s := range []float64{-1, 1} {
		hx, hy := x+s*.145, y
		if !axisX {
			hx, hy = x, y+s*.145
		}
		m.Box(hx-.038, hy-.038, zb-bh*.25, hx+.038, hy+.038, zb+bh, bull.Scale(1.06), bull.Scale(1.12))
		om := m.SetMat(MatMetal)
		m.Box(hx-.022, hy-.022, zb+bh, hx+.022, hy+.022, zb+bh+.02, hexc(0xe0b23c), hexc(0xe0b23c))
		m.SetMat(om)
	}
}

// apadanaStairH60: 북쪽(+y) 겹계단. 양 끝에서 오르는 바깥 계단 둘, 가운데 튀어나온 단으로 모이는 안쪽 계단 둘,
// 벽면에는 세 단으로 늘어선 조공 사절·근위병 부조
func apadanaStairH60(m *Mesh, stone, pale RGB) {
	const zg, zp, y0, xc = .06, .46, 4.0, 2.25
	m.SetMat(MatCut)
	dk := stone.Scale(.84)
	top := stone.Mix(pale, .5)
	step := pale.Scale(.94)
	for _, s := range []float64{-1, 1} {
		flightH60(m, xc+s*1.72, y0+.1, zg, xc+s*1.25, y0+.1, zp, .2, zg, 6, step)
		rampWallH60(m, v3(xc+s*1.72, y0+.215, zg), v3(xc+s*1.25, y0+.215, zp), .03, zg, .075, dk)
		flightH60(m, xc+s*.74, y0+.3, zg, xc+s*.2, y0+.3, zp, .2, zg, 6, step)
		rampWallH60(m, v3(xc+s*.74, y0+.415, zg), v3(xc+s*.2, y0+.415, zp), .03, zg, .075, dk)
		merlonsH60(m, xc+s*.74, y0+.18, xc+s*.22, y0+.18, zp, .06, .06, .035, 1, top)
		merlonsH60(m, xc+s*1.75, y0-.02, xc+s*1.27, y0-.02, zp, .06, .06, .035, 1, top)
	}
	m.Box(xc-.74, y0, zg, xc+.74, y0+.2, zp, dk, top)
	m.Box(xc-.2, y0+.2, zg, xc+.2, y0+.43, zp, dk, top)
	m.Box(xc-.2, y0+.4, zp, xc+.2, y0+.43, zp+.075, dk, top)
	// 부조: 뒤 벽의 세 단 행렬, 가운데 판의 근위병, 세모 면의 사자와 황소
	m.SetMat(MatFlat)
	fig := pale
	for _, s := range []float64{-1, 1} {
		for r := 0; r < 3; r++ {
			z := zg + .03 + .125*float64(r)
			for k := 0; k < 8; k++ {
				x := xc + s*(.8+.055*float64(k))
				qyH60(m, fig, x-.013, x+.013, y0, z, z+.085)
			}
			qyH60(m, dk.Scale(.7), xc+s*.76, xc+s*1.23, y0, z+.098, z+.108)
		}
		x := xc + s*.33
		m.Face(fig, v3(x-.07, y0+.44, zg+.03), v3(x+.07, y0+.44, zg+.03), v3(x+s*.07, y0+.44, zg+.2), v3(x, y0+.44, zg+.14))
	}
	qyH60(m, dk.Scale(1.12), xc-.19, xc+.19, y0+.43, zg+.04, zp+.03)
	for k := 0; k < 7; k++ {
		x := xc - .15 + .05*float64(k)
		qyH60(m, fig, x-.013, x+.013, y0+.434, zg+.09, zg+.3)
	}
}

// apadanaWonderH60: 다리우스·크세르크세스의 알현전(크레프터 복원안).
// 2.6m 기단 위 한 변 60m의 네모 홀(안에 6×6=36개 기둥), 북·동·서 세 면의 12개 기둥 주랑(두 줄 여섯),
// 네 모서리의 흙벽돌 탑(유약 벽돌 띠), 쌍황소 주두를 얹은 19m 기둥, 삼나무 들보와 계단꼴 총안의 평지붕,
// 북·동쪽의 부조 겹계단. 홀 안의 36개 기둥은 벽에 가려 보이지 않는다(높이는 1.6배쯤 과장).
func apadanaWonderH60(m *Mesh, civ *CivData, pc RGB) {
	stone := hexc(0xa59e90)
	pale := hexc(0xddd7c9)
	bull := hexc(0x7d786f)
	wall := hexc(0xd8c8a2)
	wood := hexc(0x5c3b22)
	mud := hexc(0xb8a27a)
	blue, turq, gold := hexc(0x2c58a4), hexc(0x38a09a), hexc(0xe0b23c)
	const zg, zp, colH = .06, .46, 1.22
	zr := zp + colH*.97
	zt := zr + .54
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(.08, .08, 0, 4.92, 4.92, zg, stone.Scale(.85), stone.Mix(hexc(0xd8d0bc), .55))
	m.Box(.5, .5, zg, 4.0, 4.0, zp, stone, stone.Mix(pale, .5))
	for side := 0; side < 2; side++ {
		st := NewMesh()
		apadanaStairH60(st, stone, pale)
		if side == 1 {
			st.Transform(func(p V3) V3 { return v3(p.Y, p.X, p.Z) })
		}
		m.Append(st)
	}

	// 홀과 남쪽 방(흙벽돌에 회칠), 돌 문틀
	m.Begin(1)
	m.SetMat(MatPlaster)
	m.Box(1.2, 1.2, zp, 3.3, 3.3, zr, wall, wall)
	m.Box(1.2, .6, zp, 3.3, 1.2, zr, wall.Scale(.97), wall)
	m.SetMat(MatFlat)
	frame := pale.Scale(.92)
	for _, u := range []float64{1.9, 2.6} {
		qyH60(m, frame, u-.13, u+.13, 3.3, zp, zp+.8)
		qyH60(m, darkH60, u-.08, u+.08, 3.304, zp, zp+.7)
		qxH60(m, frame, u-.13, u+.13, 3.3, zp, zp+.8)
		qxH60(m, darkH60, u-.08, u+.08, 3.304, zp, zp+.7)
	}
	for _, u := range []float64{1.4, 2.25, 3.1} {
		qyH60(m, frame, u-.07, u+.07, 3.3, zp+.3, zp+.62)
		qyH60(m, wall.Scale(.6), u-.04, u+.04, 3.304, zp+.34, zp+.58)
		qxH60(m, frame, u-.07, u+.07, 3.3, zp+.3, zp+.62)
		qxH60(m, wall.Scale(.6), u-.04, u+.04, 3.304, zp+.34, zp+.58)
	}
	qyH60(m, blue, 1.2, 3.3, 3.3, zr-.2, zr-.1)
	qxH60(m, blue, 1.2, 3.3, 3.3, zr-.2, zr-.1)

	// 모서리 탑: 유약 벽돌 띠와 세로 벽감
	for _, tx := range []float64{.55, 3.3} {
		for _, ty := range []float64{.55, 3.3} {
			x1, y1 := tx+.65, ty+.65
			m.SetMat(MatPlaster)
			m.Box(tx, ty, zp, x1, y1, zt, wall.Scale(.95), mud)
			m.SetMat(MatFlat)
			for _, d := range []float64{.2, .45} {
				qyH60(m, wall.Scale(.66), tx+d-.035, tx+d+.035, y1, zp+.3, zt-.36)
				qxH60(m, wall.Scale(.66), ty+d-.035, ty+d+.035, x1, zp+.3, zt-.36)
			}
			qyH60(m, stone, tx, x1, y1, zp, zp+.14)
			qxH60(m, stone, ty, y1, x1, zp, zp+.14)
			qyH60(m, blue, tx, x1, y1, zt-.24, zt-.1)
			qxH60(m, blue, ty, y1, x1, zt-.24, zt-.1)
			qyH60(m, turq, tx, x1, y1, zt-.1, zt-.07)
			qxH60(m, turq, ty, y1, x1, zt-.1, zt-.07)
			for k := 0; k < 5; k++ {
				u := .09 + .118*float64(k)
				c := ternRGB(k%2 == 0, gold, hexc(0xf0ead8))
				qyH60(m, c, tx+u-.025, tx+u+.025, y1+.003, zt-.2, zt-.14)
				qxH60(m, c, ty+u-.025, ty+u+.025, x1+.003, zt-.2, zt-.14)
			}
			m.SetMat(MatPlaster)
			merlonsH60(m, tx, y1-.025, x1, y1-.025, zt, .08, .09, .05, 1, wall)
			merlonsH60(m, tx, ty+.025, x1, ty+.025, zt, .08, .09, .05, 1, wall)
			merlonsH60(m, x1-.025, ty, x1-.025, y1, zt, .08, .09, .05, 1, wall)
			merlonsH60(m, tx+.025, ty, tx+.025, y1, zt, .08, .09, .05, 1, wall)
		}
	}

	// 주랑: 북(+y)·동(+x)은 두 줄 여섯 기둥, 서쪽(뒤)은 간략하게
	for i := 0; i < 6; i++ {
		u := 1.2 + 2.1*(float64(i)+.5)/6
		for _, v := range []float64{3.48, 3.76} {
			apadanaColumnH60(m, u, v, zp, colH, true, pale, bull)
			apadanaColumnH60(m, v, u, zp, colH, false, pale, bull)
		}
		m.SetMat(MatMarble)
		for _, v := range []float64{.74, 1.02} {
			m.Lathe(v, u, zp, colH*.97, [][2]float64{{0, .044}, {1, .036}}, 6, pale, false)
		}
	}

	// 삼나무 들보, 유약 벽돌 프리즈, 평지붕과 계단꼴 총안
	m.Begin(2)
	m.SetMat(MatPlank)
	m.Box(.6, .6, zr, 3.9, 3.9, zr+.09, wood, wood)
	m.SetMat(MatTile)
	m.Box(.58, .58, zr+.09, 3.92, 3.92, zr+.2, blue, mud)
	m.SetMat(MatMud)
	m.Face(mud, v3(.6, .6, zr+.204), v3(3.9, .6, zr+.204), v3(3.9, 3.9, zr+.204), v3(.6, 3.9, zr+.204))
	m.SetMat(MatFlat)
	for u := 1.26; u < 3.3; u += .105 {
		qyH60(m, gold, u-.016, u+.016, 3.9, zr+.03, zr+.062)
		qxH60(m, gold, u-.016, u+.016, 3.9, zr+.03, zr+.062)
	}
	for k := 0; k < 14; k++ {
		u := 1.27 + .15*float64(k)
		c := ternRGB(k%2 == 0, gold, hexc(0xf0ead8))
		qyH60(m, c, u-.04, u+.04, 3.92, zr+.12, zr+.17)
		qxH60(m, c, u-.04, u+.04, 3.92, zr+.12, zr+.17)
	}
	m.SetMat(MatPlaster)
	merlonsH60(m, 1.2, 3.89, 3.3, 3.89, zr+.2, .08, .08, .05, 1, wall)
	merlonsH60(m, 3.89, 1.2, 3.89, 3.3, zr+.2, .08, .08, .05, 1, wall)
	merlonsH60(m, 1.2, .61, 3.3, .61, zr+.2, .08, .08, .05, 1, wall)
	merlonsH60(m, .61, 1.2, .61, 3.3, zr+.2, .08, .08, .05, 1, wall)

	// 앞 탑의 군기와 테라스의 사이프러스
	m.Begin(3)
	for _, p := range [][2]float64{{.87, 3.62}, {3.62, 3.62}, {3.62, .87}} {
		m.SetMat(MatMetal)
		m.Rod(v3(p[0], p[1], zt), v3(p[0], p[1], zt+.55), .012, .01, 4, gold)
		m.Sphere(p[0], p[1], zt+.57, .028, 5, gold)
		m.SetMat(MatCloth)
		m.Face(pc, v3(p[0], p[1], zt+.52), v3(p[0]+.02, p[1]-.24, zt+.5), v3(p[0]+.02, p[1]-.24, zt+.34), v3(p[0], p[1], zt+.36))
	}
	m.SetMat(MatLeaf)
	for _, p := range [][3]float64{{4.55, 4.55, .8}, {4.3, 4.68, .62}, {4.68, 4.28, .66}, {.4, 4.6, .7}, {4.6, .4, .7}} {
		m.Rod(v3(p[0], p[1], zg), v3(p[0], p[1], zg+.12), .02, .02, 4, hexc(0x5a4630))
		m.Lathe(p[0], p[1], zg+.08, p[2], [][2]float64{{0, .05}, {.18, .11}, {.55, .08}, {1, 0}}, 7, hexc(0x2f5a34), false)
	}
}

// ---- 아시리아: 니네베 궁전 ----

// lamassuH60: 사람 머리에 날개 달린 황소(라마수). 원점은 발 밑 가운데, +x를 본다. 높이 약 .64
func lamassuH60(c RGB) *Mesh {
	m := NewMesh()
	m.SetMat(MatCut)
	d := c.Scale(.8)
	m.Box(-.3, -.05, 0, .14, .05, .12, d, d) // 다리 사이를 메운 판(높은 돋을새김)
	for _, u := range []float64{-.3, -.18, .02, .1} {
		for _, s := range []float64{-1, 1} {
			m.Box(u, s*.07-.022, 0, u+.05, s*.07+.022, .13, c, c)
		}
	}
	m.Box(-.32, -.075, .12, .14, .075, .34, c, c.Scale(1.05))
	m.Box(.04, -.07, .3, .16, .07, .44, c, c)
	m.Sphere(.12, 0, .5, .066, 7, c.Scale(1.03))
	m.Box(.13, -.045, .36, .2, .045, .47, d, d) // 땋은 수염
	m.Cylinder(.11, 0, .54, .1, .06, 8, c.Scale(1.06))
	m.Cylinder(.11, 0, .64, .02, .045, 8, d)
	// 날개: 어깨에서 등 뒤로 치켜 올라간 깃
	for _, s := range []float64{-1, 1} {
		v := s * .08
		m.Face(c.Scale(1.06), v3(.08, v, .3), v3(-.06, v, .62), v3(-.38, v, .58), v3(-.3, v, .32))
		m.Face(d, v3(.02, v+s*.004, .36), v3(-.08, v+s*.004, .54), v3(-.34, v+s*.004, .5), v3(-.3, v+s*.004, .46), v3(-.1, v+s*.004, .46))
	}
	m.Face(c.Scale(1.1), v3(-.06, -.08, .62), v3(-.38, -.08, .58), v3(-.38, .08, .58), v3(-.06, .08, .62))
	return m
}

// ninevehWonderH60: 센나케리브의 '비길 데 없는 궁전'(쿠윤지크 언덕, 레이어드의 발굴과 복원도).
// 석회암으로 싼 높은 테라스, 버팀 탑과 계단꼴 총안이 줄지은 흙벽돌 성벽, 라마수 한 쌍이 지키는 아치 문,
// 벽 아래의 설화석고 부조 판, 파란 유약 벽돌 띠(노란 장미 무늬), 창이 난 위층. 안채의 층 구성과 뒤쪽 신전 탑은 추정.
func ninevehWonderH60(m *Mesh, civ *CivData, pc RGB) {
	sand := hexc(0xd6c69c)
	brick := hexc(0xd2b98c)
	lite := hexc(0xe8d8b0)
	lime := hexc(0xcfc6ae)
	alab := hexc(0xece6d6)
	blue, yel := hexc(0x2a56a6), hexc(0xe4b63a)
	const zt, zw = .45, 1.2
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.08, .08, 0, 4.92, 4.92, .05, sand.Scale(.88), sand)
	m.SetMat(MatCut)
	taperH60(m, .3, .3, 4.7, 4.3, .05, zt, .04, lime, lime.Mix(sand, .5))
	for x := .5; x < 4.6; x += .3 {
		if math.Abs(x-2.5) > .5 {
			pilasterH60(m, v3(x, 4.3, .05), v3(x, 4.26, zt), 1, 0, 0, 1, .14, .03, lime.Scale(1.07))
		}
	}
	for y := .5; y < 4.2; y += .3 {
		pilasterH60(m, v3(4.7, y, .05), v3(4.66, y, zt), 0, 1, 1, 0, .14, .03, lime.Scale(1.07))
	}
	// 문으로 오르는 계단
	flightH60(m, 2.5, 4.88, .05, 2.5, 4.28, zt, .72, .05, 7, lime.Scale(1.08))
	for _, s := range []float64{-1, 1} {
		rampWallH60(m, v3(2.5+s*.4, 4.88, .05), v3(2.5+s*.4, 4.28, zt), .08, .05, .1, lime)
	}

	// 바깥 성벽과 버팀 탑
	m.Begin(1)
	m.SetMat(MatBrick)
	for _, b := range [][4]float64{{.45, 3.93, 4.55, 4.15}, {4.33, .45, 4.55, 4.15}, {.45, .45, 4.55, .67}, {.45, .45, .67, 4.15}} {
		m.Box(b[0], b[1], zt, b[2], b[3], zw, brick, lite)
	}
	merlonsH60(m, .45, 4.125, 4.55, 4.125, zw, .07, .08, .05, 1, lite)
	merlonsH60(m, 4.525, .45, 4.525, 4.15, zw, .07, .08, .05, 1, lite)
	merlonsH60(m, .475, .45, .475, 4.15, zw, .07, .08, .05, 1, lite)
	tower := func(x0, y0, x1, y1, top float64) {
		m.SetMat(MatBrick)
		m.Box(x0, y0, zt, x1, y1, top, brick.Scale(1.03), lite)
		merlonsH60(m, x0, y1-.025, x1, y1-.025, top, .08, .09, .05, 1, lite)
		merlonsH60(m, x0, y0+.025, x1, y0+.025, top, .08, .09, .05, 1, lite)
		merlonsH60(m, x1-.025, y0, x1-.025, y1, top, .08, .09, .05, 1, lite)
		merlonsH60(m, x0+.025, y0, x0+.025, y1, top, .08, .09, .05, 1, lite)
		m.SetMat(MatFlat)
		qyH60(m, blue, x0, x1, y1, top-.19, top-.08)
		qxH60(m, blue, y0, y1, x1, top-.19, top-.08)
		for u := x0 + .07; u < x1-.03; u += .11 {
			qyH60(m, yel, u-.02, u+.02, y1+.003, top-.155, top-.115)
		}
		for u := y0 + .07; u < y1-.03; u += .11 {
			qxH60(m, yel, u-.02, u+.02, x1+.003, top-.155, top-.115)
		}
	}
	for _, p := range [][2]float64{{.38, .38}, {4.14, .38}, {.38, 3.74}, {4.14, 3.74}} {
		tower(p[0], p[1], p[0]+.48, p[1]+.48, 1.5)
	}
	tower(1.28, 3.9, 1.68, 4.27, 1.45)
	tower(3.32, 3.9, 3.72, 4.27, 1.45)
	tower(4.3, 1.3, 4.67, 1.7, 1.45)
	tower(4.3, 2.4, 4.67, 2.8, 1.45)
	tower(1.8, 3.85, 2.24, 4.38, 1.82) // 문 양옆의 큰 탑
	tower(2.76, 3.85, 3.2, 4.38, 1.82)
	// 성벽의 유약 벽돌 띠와 벽 아래 부조 판
	m.SetMat(MatFlat)
	qyH60(m, blue, .86, 4.14, 4.15, zw-.18, zw-.08)
	qxH60(m, blue, .86, 3.74, 4.55, zw-.18, zw-.08)
	for u := .93; u < 4.1; u += .12 {
		qyH60(m, yel, u-.02, u+.02, 4.153, zw-.15, zw-.11)
	}
	for u := .93; u < 3.7; u += .12 {
		qxH60(m, yel, u-.02, u+.02, 4.553, zw-.15, zw-.11)
	}
	qyH60(m, alab, .86, 4.14, 4.15, zt, zt+.17)
	for u := .9; u < 4.1; u += .075 {
		qyH60(m, alab.Scale(.72), u-.012, u+.012, 4.153, zt+.03, zt+.14)
	}
	for _, x := range []float64{2.02, 2.98} {
		qyH60(m, alab, x-.17, x+.17, 4.38, zt, zt+.52)
		qyH60(m, alab.Scale(.72), x-.05, x+.05, 4.383, zt+.06, zt+.44) // 사자를 안은 영웅상
		qyH60(m, alab.Scale(.72), x-.13, x-.09, 4.383, zt+.06, zt+.3)
		qyH60(m, alab.Scale(.72), x+.09, x+.13, 4.383, zt+.06, zt+.3)
	}
	// 아치 문과 유약 벽돌 아치 띠
	var arch, ring []V3
	const ax, ar, asz = 2.5, .2, zt + .42
	arch = append(arch, v3(ax-ar, 4.166, zt), v3(ax+ar, 4.166, zt))
	for i := 0; i <= 8; i++ {
		a := math.Pi * float64(i) / 8
		arch = append(arch, v3(ax+ar*math.Cos(a), 4.166, asz+ar*math.Sin(a)))
		ring = append(ring, v3(ax+(ar+.08)*math.Cos(a), 4.16, asz+(ar+.08)*math.Sin(a)))
	}
	m.Face(blue, append([]V3{v3(ax-ar-.08, 4.16, zt), v3(ax+ar+.08, 4.16, zt)}, ring...)...)
	m.Face(darkH60, arch...)
	for i := 1; i < 8; i += 2 {
		a := math.Pi * float64(i) / 8
		x, z := ax+(ar+.04)*math.Cos(a), asz+(ar+.04)*math.Sin(a)
		m.Face(yel, v3(x-.018, 4.17, z-.018), v3(x+.018, 4.17, z-.018), v3(x+.018, 4.17, z+.018), v3(x-.018, 4.17, z+.018))
	}
	// 라마수 한 쌍: 몸은 문길 벽을 따라, 머리는 밖을 본다
	for _, s := range []float64{-1, 1} {
		l := lamassuH60(alab)
		l.Transform(func(p V3) V3 { return v3(p.X*.86, p.Y*.86, p.Z*.86) })
		placeH60(m, l, 2.5+s*.215, 4.34, zt, math.Pi/2)
	}

	// 안채: 옥좌의 방 정면(세 문), 창이 난 위층, 뒤쪽의 신전 탑
	m.Begin(2)
	m.SetMat(MatBrick)
	const zb, zc = 1.72, 2.3
	m.Box(.67, .67, zt, 4.33, 2.7, zb, brick.Scale(1.04), lite)
	merlonsH60(m, .67, 2.675, 4.33, 2.675, zb, .07, .08, .05, 1, lite)
	merlonsH60(m, 4.305, .67, 4.305, 2.7, zb, .07, .08, .05, 1, lite)
	for _, x := range []float64{1.0, 2.05, 2.95, 4.0} {
		m.Box(x-.17, 2.7, zt, x+.17, 2.8, zb+.1, brick.Scale(1.08), lite)
		merlonsH60(m, x-.17, 2.775, x+.17, 2.775, zb+.1, .07, .08, .05, 1, lite)
	}
	m.SetMat(MatFlat)
	qyH60(m, blue, .67, 4.33, 2.7, zb-.2, zb-.09)
	qxH60(m, blue, .67, 2.7, 4.33, zb-.2, zb-.09)
	for u := .74; u < 4.3; u += .12 {
		qyH60(m, yel, u-.02, u+.02, 2.703, zb-.165, zb-.125)
	}
	for u := .74; u < 2.7; u += .12 {
		qxH60(m, yel, u-.02, u+.02, 4.333, zb-.165, zb-.125)
	}
	for _, d := range [][2]float64{{1.52, .5}, {2.5, .62}, {3.48, .5}} {
		m.WinY(2.7, d[0], zt, zt+d[1]+.25, d[1]*.5, darkH60, true)
	}
	m.SetMat(MatBrick)
	m.Box(1.3, .9, zb, 3.7, 2.25, zc, brick.Scale(1.07), lite)
	merlonsH60(m, 1.3, 2.225, 3.7, 2.225, zc, .07, .08, .05, 1, lite)
	merlonsH60(m, 3.675, .9, 3.675, 2.25, zc, .07, .08, .05, 1, lite)
	m.SetMat(MatFlat)
	qyH60(m, blue, 1.3, 3.7, 2.25, zc-.14, zc-.06)
	qxH60(m, blue, .9, 2.25, 3.7, zc-.14, zc-.06)
	for u := 1.5; u < 3.6; u += .2 { // 작은 기둥 사이의 창(비트 힐라니풍)
		m.WinY(2.25, u, zb+.14, zb+.4, .09, darkH60, false)
		qyH60(m, alab, u+.085, u+.115, 2.25, zb+.12, zb+.42)
	}
	for u := 1.1; u < 2.2; u += .2 {
		m.WinX(3.7, u, zb+.14, zb+.4, .09, darkH60, false)
		qxH60(m, alab, u+.085, u+.115, 3.7, zb+.12, zb+.42)
	}
	m.SetMat(MatBrick)
	tz := []float64{zb, 2.18, 2.52, 2.8}
	for i := 0; i < 3; i++ {
		f := .09 * float64(i)
		m.Box(3.74+f, .67+f, tz[i], 4.33-f, 1.26-f, tz[i+1], brick.Scale(1.05+.03*float64(i)), lite)
		m.SetMat(MatFlat)
		qyH60(m, blue, 3.74+f, 4.33-f, 1.26-f, tz[i+1]-.07, tz[i+1]-.02)
		qxH60(m, blue, .67+f, 1.26-f, 4.33-f, tz[i+1]-.07, tz[i+1]-.02)
		m.SetMat(MatBrick)
	}

	// 안뜰과 테라스 아래의 대추야자, 문 탑의 군기
	m.Begin(3)
	palmH60(m, 1.05, 3.42, zt, .82)
	palmH60(m, 3.98, 3.4, zt, .8)
	palmH60(m, .55, 4.58, .05, .62)
	palmH60(m, 1.1, 4.6, .05, .5)
	palmH60(m, 4.45, 4.58, .05, .6)
	palmH60(m, 3.75, 4.6, .05, .48)
	for _, x := range []float64{2.02, 2.98} {
		m.SetMat(MatMetal)
		m.Rod(v3(x, 4.1, 1.82), v3(x, 4.1, 2.4), .012, .01, 4, hexc(0x6a5030))
		m.Cylinder(x, 4.1, 2.4, .012, .05, 8, yel) // 원반 군기
		m.SetMat(MatCloth)
		m.Face(pc, v3(x, 4.1, 2.36), v3(x+.02, 3.88, 2.33), v3(x+.02, 3.88, 2.2), v3(x, 4.1, 2.22))
	}
}

// ---- 히타이트: 하투샤 사자문 ----

// hattusaLionH60: 문설주 거석에서 앞몸만 튀어나온 사자. 원점은 설주 앞면 밑, +x를 본다. 높이 약 .5
func hattusaLionH60(c RGB) *Mesh {
	m := NewMesh()
	m.SetMat(MatRock)
	d := c.Scale(.82)
	m.Box(-.16, -.1, 0, 0, .1, .56, c.Scale(.95), c) // 설주 거석
	m.Box(0, -.075, .12, .1, .075, .36, c, c)        // 가슴
	for _, s := range []float64{-1, 1} {
		m.Box(.02, s*.055-.028, 0, .1, s*.055+.028, .16, c, c)
		m.Box(.08, s*.055-.032, 0, .17, s*.055+.032, .05, c.Scale(1.05), c.Scale(1.08))
	}
	m.Sphere(.045, 0, .4, .105, 8, d) // 갈기
	m.Sphere(.11, 0, .42, .075, 8, c.Scale(1.05))
	m.Box(.14, -.042, .355, .225, .042, .43, c.Scale(1.05), c.Scale(1.08))
	for _, s := range []float64{-1, 1} {
		m.Pyramid(.07, s*.06-.02, .11, s*.06+.02, .47, .045, d)
	}
	m.SetMat(MatFlat)
	m.Face(hexc(0x4a2a20), v3(.227, -.03, .36), v3(.227, .03, .36), v3(.227, .03, .39), v3(.227, -.03, .39)) // 벌린 입
	for _, s := range []float64{-1, 1} {
		m.Face(darkH60, v3(.172, s*.03-.012, .435), v3(.172, s*.03+.012, .435), v3(.168, s*.03+.012, .455), v3(.168, s*.03-.012, .455))
	}
	return m
}

// lionGateWonderH60: 하투샤 윗도시 남서쪽의 사자문(기원전 14~13세기)과 양옆 성벽(2005년 복원 성벽 구간 참조).
// 다각형 거석을 맞물린 하부와 그 위의 흙벽돌 벽(나무 들보 띠, 둥근 세모꼴 총안), 문 양옆의 네모 탑,
// 두 거석이 휘어 올라 만나는 포물선 문, 바깥 설주에 새긴 사자 한 쌍. 돌 깐 비탈(글라시)과 오르는 길, 성 안의 건물은 추정.
func lionGateWonderH60(m *Mesh, civ *CivData, pc RGB) {
	earth := hexc(0x9c9474)
	rock := hexc(0x9a9080)
	mud := hexc(0xc9aa7c)
	wood := hexc(0x5a4028)
	lionC := hexc(0xcfc6b0)
	const zr = .5 // 성벽 밑(비탈 위)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.08, .08, 0, 4.92, 4.92, .05, earth.Scale(.86), earth)
	m.SetMat(MatStone)
	taperH60(m, .1, 1.7, 4.9, 4.5, .05, zr, .42, rock.Scale(.92), earth.Mix(rock, .4))
	rampWallH60(m, v3(2.5, 4.86, .05), v3(2.5, 4.05, zr), .8, .05, 0, rock.Scale(1.03))

	qband := func(x0, y0, x1, y1, z float64) {
		om := m.SetMat(MatPlank)
		qyH60(m, wood, x0, x1, y1, z, z+.03)
		qxH60(m, wood, y0, y1, x1, z, z+.03)
		m.SetMat(om)
	}
	// 탑: 거석 하부(zs까지), 흙벽돌 상부, 들보 띠와 보 머리, 창, 총안
	tower := func(x0, y0, x1, y1, zs, top float64) {
		m.SetMat(MatStone)
		taperH60(m, x0-.04, y0-.04, x1+.04, y1+.04, zr, zs, .04, rock, rock)
		m.SetMat(MatMud)
		m.Box(x0, y0, zs, x1, y1, top, mud, mud.Scale(.85))
		m.Box(x0-.035, y0-.035, top, x1+.035, y1+.035, top+.07, mud.Scale(1.06), mud.Scale(.8))
		merlonsH60(m, x0-.035, y1+.01, x1+.035, y1+.01, top+.07, .09, .12, .05, 2, mud.Scale(1.06))
		merlonsH60(m, x0-.035, y0-.01, x1+.035, y0-.01, top+.07, .09, .12, .05, 2, mud.Scale(1.06))
		merlonsH60(m, x1+.01, y0-.035, x1+.01, y1+.035, top+.07, .09, .12, .05, 2, mud.Scale(1.06))
		merlonsH60(m, x0-.01, y0-.035, x0-.01, y1+.035, top+.07, .09, .12, .05, 2, mud.Scale(1.06))
		qband(x0, y0, x1, y1, zs+.02)
		qband(x0, y0, x1, y1, (zs+top)/2-.02)
		m.SetMat(MatFlat)
		for u := x0 + .06; u < x1-.02; u += .09 {
			qyH60(m, wood.Scale(.8), u-.014, u+.014, y1+.003, top-.1, top-.07)
		}
		for u := y0 + .06; u < y1-.02; u += .09 {
			qxH60(m, wood.Scale(.8), u-.014, u+.014, x1+.003, top-.1, top-.07)
		}
		zwn := (zs+top)/2 + .1
		for _, t := range []float64{.3, .7} {
			u := x0 + (x1-x0)*t
			qyH60(m, darkH60, u-.03, u+.03, y1, zwn, zwn+.13)
		}
		for u := y0 + .2; u < y1-.1; u += .32 {
			qxH60(m, darkH60, u-.03, u+.03, x1, zwn, zwn+.13)
		}
	}
	// 성벽: 거석 하부와 흙벽돌 상부, 위의 순찰로
	m.Begin(1)
	const zs, zw = 1.05, 1.58
	for _, b := range [][2]float64{{.95, 1.6}, {3.4, 4.05}, {2.15, 2.85}} {
		y1 := 3.3
		if b[0] > 2 && b[0] < 3 {
			y1 = 3.5 // 문 위 벽은 조금 앞으로
		}
		m.SetMat(MatStone)
		taperH60(m, b[0], 2.66, b[1], y1+.04, zr, zs+ternF(y1 > 3.4, .42, 0), .04, rock, rock)
		m.SetMat(MatMud)
		m.Box(b[0], 2.7, zs+ternF(y1 > 3.4, .42, 0), b[1], y1, zw, mud, mud.Scale(.82))
		m.Box(b[0], y1-.07, zw, b[1], y1+.03, zw+.07, mud.Scale(1.06), mud.Scale(.9))
		merlonsH60(m, b[0], y1+.005, b[1], y1+.005, zw+.07, .09, .12, .05, 2, mud.Scale(1.06))
		merlonsH60(m, b[0], 2.72, b[1], 2.72, zw, .09, .12, .05, 2, mud.Scale(1.06))
		if y1 < 3.4 {
			qband(b[0], 2.7, b[1], y1, zs+.02)
			qband(b[0], 2.7, b[1], y1, zs+.26)
		}
	}
	tower(.55, 2.6, .95, 3.48, 1.2, 1.98)
	tower(4.05, 2.6, 4.45, 3.48, 1.2, 1.98)
	tower(1.6, 2.5, 2.15, 3.78, 1.3, 2.25)
	tower(2.85, 2.5, 3.4, 3.78, 1.3, 2.25)

	// 포물선 문: 휘어 올라 만나는 두 설주 거석과 어두운 문길
	m.Begin(2)
	m.SetMat(MatRock)
	const gx, gy, gh = 2.5, 3.5, .84
	var in, out []V3
	for i := 0; i <= 12; i++ {
		t := float64(i)/6 - 1
		in = append(in, v3(gx+t*.2, gy+.05, zr+gh*(1-t*t)))
		out = append(out, v3(gx+t*.34, gy+.045, zr+(gh+.2)*(1-t*t)))
	}
	for i := 0; i < 12; i++ {
		m.Face(lionC.Scale(ternF(i%2 == 0, .98, .9)), out[i], out[i+1], in[i+1], in[i])
	}
	m.SetMat(MatFlat)
	m.Face(darkH60, in...)
	for _, s := range []float64{-1, 1} {
		l := hattusaLionH60(lionC)
		l.Transform(func(p V3) V3 { return v3(p.X*1.3, p.Y*1.3*s, p.Z*1.3) })
		placeH60(m, l, gx+s*.31, gy+.2, zr, math.Pi/2)
	}

	// 성 안: 바위 언덕 위의 건물(추정 배경)
	m.Begin(1)
	m.SetMat(MatRock)
	m.Lathe(1.25, 1.2, .05, 1.25, [][2]float64{{0, .95}, {.5, .8}, {.85, .62}, {1, .5}}, 7, rock.Scale(.95), true)
	m.SetMat(MatMud)
	m.Box(.95, .9, 1.3, 1.6, 1.5, 1.85, mud.Scale(.97), mud.Scale(.8))
	qband(.95, .9, 1.6, 1.5, 1.6)
	merlonsH60(m, .95, 1.48, 1.6, 1.48, 1.85, .09, .1, .05, 2, mud)
	merlonsH60(m, 1.58, .9, 1.58, 1.5, 1.85, .09, .1, .05, 2, mud)

	// 문 탑의 깃
	m.Begin(3)
	for _, x := range []float64{1.87, 3.13} {
		m.SetMat(MatPlank)
		m.Rod(v3(x, 3.4, 2.32), v3(x, 3.4, 2.95), .014, .011, 4, wood)
		m.SetMat(MatCloth)
		m.Face(pc, v3(x, 3.4, 2.93), v3(x+.02, 3.14, 2.9), v3(x+.02, 3.14, 2.74), v3(x, 3.4, 2.76))
	}
}

// ---- 몽골: 칭기즈 칸의 황금 오르도 ----

// gerH60: 게르(유르트). 흰 펠트 벽과 둥근 지붕, 처마 띠와 허리 밧줄, 천창 테. rich면 지붕에 금빛 살 무늬와 처마 드림
func gerH60(m *Mesh, cx, cy, z0, r, wh, rh float64, n int, felt, trim RGB, rich bool) {
	prof := [][2]float64{{0, r * 1.04}, {.12, r * .93}, {.6, r * .5}, {.9, r * .2}, {1, r * .17}}
	m.SetMat(MatCloth)
	m.Lathe(cx, cy, z0, wh, [][2]float64{{0, r}, {1, r}}, n, felt, false)
	m.Lathe(cx, cy, z0+wh, rh, prof, n, felt.Scale(1.03), true)
	m.Lathe(cx, cy, z0+wh*.88, wh*.14, [][2]float64{{0, r + .012}, {1, r*1.04 + .012}}, n, trim, false)
	m.SetMat(MatFlat)
	for _, t := range []float64{.3, .58} {
		m.Lathe(cx, cy, z0+wh*t, wh*.04, [][2]float64{{0, r + .008}, {1, r + .008}}, n, hexc(0x6a5038), false)
	}
	m.SetMat(MatPlank)
	m.Cylinder(cx, cy, z0+wh+rh, rh*.1, r*.19, n/2, trim)
	if !rich {
		return
	}
	gold, red, blue := hexc(0xe6b83a), hexc(0xb03226), hexc(0x2a4f9c)
	m.SetMat(MatMetal)
	m.Lathe(cx, cy, z0, wh*.1, [][2]float64{{0, r + .012}, {1, r + .012}}, n, gold, false)
	// 지붕의 금빛 살(천창에서 처마로)
	for k := 0; k < 12; k++ {
		a := 2 * math.Pi * (float64(k) + .5) / 12
		for i := 0; i+1 < len(prof); i++ {
			q := func(j int, da float64) V3 {
				rr := prof[j][1] + .012
				return v3(cx+math.Cos(a+da)*rr, cy+math.Sin(a+da)*rr, z0+wh+rh*prof[j][0]+.012)
			}
			w0, w1 := .05/(prof[i][1]+.2), .05/(prof[i+1][1]+.2)
			m.Face(gold, q(i, -w0), q(i, w0), q(i+1, w1), q(i+1, -w1))
		}
	}
	// 처마 드림(붉고 푸른 세모 천)
	m.SetMat(MatCloth)
	for k := 0; k < n; k++ {
		a0, a1 := 2*math.Pi*float64(k)/float64(n), 2*math.Pi*float64(k+1)/float64(n)
		rr := r*1.04 + .02
		z := z0 + wh*.9
		m.Face(ternRGB(k%2 == 0, red, blue), v3(cx+math.Cos(a0)*rr, cy+math.Sin(a0)*rr, z), v3(cx+math.Cos(a1)*rr, cy+math.Sin(a1)*rr, z), v3(cx+math.Cos((a0+a1)/2)*rr, cy+math.Sin((a0+a1)/2)*rr, z-wh*.17))
	}
}

// tugH60: 말총 기(툭·술데). 장대, 금빛 삼지창 끝과 둥근 받침, 드리운 말총
func tugH60(m *Mesh, x, y, z0, h float64, hair RGB) {
	m.SetMat(MatPlank)
	m.Rod(v3(x, y, z0), v3(x, y, z0+h), .012, .01, 4, hexc(0x5a4028))
	m.SetMat(MatFur)
	m.Lathe(x, y, z0+h-.24, .22, [][2]float64{{0, .03}, {.5, .055}, {1, .03}}, 6, hair, false)
	m.SetMat(MatMetal)
	gold := hexc(0xe6b83a)
	m.Cylinder(x, y, z0+h-.02, .015, .06, 6, gold)
	m.Rod(v3(x, y, z0+h), v3(x, y, z0+h+.12), .016, .002, 4, gold)
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(x, y, z0+h), v3(x+s*.035, y-s*.035, z0+h+.08), .008, .002, 3, gold)
	}
}

// cartWheelH60: 수레바퀴(축은 x 방향). 테·바퀴통·살 여덟
func cartWheelH60(m *Mesh, x, y, z, r float64, wood RGB, spokes bool) {
	m.SetMat(MatPlank)
	if !spokes {
		m.LatheAxis(v3(x-.04, y, z), v3(1, 0, 0), .08, [][2]float64{{0, r}, {1, r}}, 12, wood.Scale(.8), true)
		return
	}
	m.LatheAxis(v3(x-.045, y, z), v3(1, 0, 0), .09, [][2]float64{{0, r * .84}, {.001, r}, {.999, r}, {1, r * .84}}, 16, wood, false)
	m.LatheAxis(v3(x-.06, y, z), v3(1, 0, 0), .12, [][2]float64{{0, r * .16}, {1, r * .13}}, 8, wood.Scale(.8), true)
	for k := 0; k < 8; k++ {
		a := math.Pi * float64(k) / 4
		m.Rod(v3(x, y+math.Cos(a)*r*.13, z+math.Sin(a)*r*.13), v3(x, y+math.Cos(a)*r*.86, z+math.Sin(a)*r*.86), .022, .018, 4, wood.Scale(1.1))
	}
	m.SetMat(MatMetal)
	m.LatheAxis(v3(x-.05, y, z), v3(1, 0, 0), .1, [][2]float64{{0, r + .006}, {1, r + .006}}, 16, hexc(0x4a4640), false)
}

// goldenOrdoWonderH60: 칭기즈 칸의 황금 오르도(알탄 오르도). 뤼브룩·카르피니가 적은 몽골 궁정 천막 —
// 수레에 실은 채 옮기는 큰 게르(황소 스물두 마리가 끄는 게르 수레), 흰 펠트에 금실 무늬, 금으로 싼 기둥,
// 남쪽으로 낸 문과 그 앞의 아홉 갈래 흰 말총 기(이순 쾰트 차강 툭)와 검은 술데. 수레 꼴·바퀴 수·문 앞 차양은 추정 복원.
func goldenOrdoWonderH60(m *Mesh, civ *CivData, pc RGB) {
	grass := hexc(0x98a060)
	wood := hexc(0x7a5a38)
	felt := hexc(0xf2eee2)
	gold, red := hexc(0xe6b83a), hexc(0xb03226)
	const zd = .62 // 수레 바닥 윗면
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.08, .08, 0, 4.92, 4.92, .05, grass.Scale(.85), grass)
	m.Face(hexc(0xb0a478), v3(1.6, 3.9, .052), v3(3.2, 3.9, .052), v3(3.6, 4.9, .052), v3(1.2, 4.9, .052))

	// 게르 수레: 굵은 굴대 셋, 큰 바퀴, 널 바닥, 금으로 싼 난간 기둥
	m.Begin(1)
	for _, y := range []float64{1.0, 2.15, 3.3} {
		m.SetMat(MatPlank)
		m.Rod(v3(.5, y, .47), v3(4.3, y, .47), .05, .05, 6, wood.Scale(.8))
		cartWheelH60(m, 4.24, y, .47, .44, wood, true)
		cartWheelH60(m, .56, y, .47, .44, wood, false)
	}
	m.SetMat(MatPlank)
	m.Box(.72, .45, .5, 4.08, 3.85, zd, wood, wood.Scale(1.15))
	for _, s := range []float64{1.35, 3.45} { // 끌채와 멍에
		m.Rod(v3(s, 3.8, .52), v3(s, 4.88, .3), .04, .03, 5, wood.Scale(.85))
	}
	m.Rod(v3(1.1, 4.8, .33), v3(3.7, 4.8, .33), .03, .03, 5, wood.Scale(.85))
	post := func(x, y float64) {
		m.SetMat(MatMetal)
		m.Rod(v3(x, y, zd), v3(x, y, zd+.26), .022, .02, 5, gold)
		m.Sphere(x, y, zd+.28, .03, 5, gold)
	}
	for i := 0; i <= 6; i++ {
		t := float64(i) / 6
		post(4.03, .5+3.3*t)
		if math.Abs(.77+3.26*t-2.4) > .4 {
			post(.77+3.26*t, 3.8)
		}
	}
	m.SetMat(MatCloth)
	m.Rod(v3(4.03, .5, zd+.2), v3(4.03, 3.8, zd+.2), .012, .012, 4, red)
	m.Rod(v3(.77, 3.8, zd+.2), v3(1.95, 3.8, zd+.2), .012, .012, 4, red)
	m.Rod(v3(2.85, 3.8, zd+.2), v3(4.03, 3.8, zd+.2), .012, .012, 4, red)
	// 오르는 계단
	m.SetMat(MatPlank)
	flightH60(m, 2.4, 4.5, .05, 2.4, 3.85, zd, .66, .05, 5, wood.Scale(1.2))

	// 큰 게르
	m.Begin(2)
	const gx, gy, gr, wh, rh = 2.4, 2.1, 1.4, .8, .92
	gerH60(m, gx, gy, zd, gr, wh, rh, 28, felt, gold, true)
	// 천창 위 목 테와 금 꼭지
	m.SetMat(MatMetal)
	m.Lathe(gx, gy, zd+wh+rh+.09, .3, [][2]float64{{0, .2}, {.3, .12}, {.6, .16}, {.8, .07}, {1, 0}}, 10, gold, false)
	m.SetMat(MatCloth)
	m.Face(pc, v3(gx, gy, zd+wh+rh+.36), v3(gx-.3, gy-.3, zd+wh+rh+.3), v3(gx, gy, zd+wh+rh+.24))
	// 문(남쪽): 붉은 문틀, 금 문짝
	m.SetMat(MatPlank)
	m.Box(gx-.24, gy+gr-.05, zd, gx+.24, gy+gr+.05, zd+wh*.95, red, red)
	m.SetMat(MatFlat)
	qyH60(m, gold, gx-.18, gx-.01, gy+gr+.05, zd+.03, zd+wh*.86)
	qyH60(m, gold, gx+.01, gx+.18, gy+gr+.05, zd+.03, zd+wh*.86)
	for _, dx := range []float64{-.095, .095} {
		qyH60(m, red, gx+dx-.05, gx+dx+.05, gy+gr+.054, zd+.3, zd+.42)
	}
	// 문 앞 차양: 금으로 싼 기둥 넷과 금란 천
	m.SetMat(MatMetal)
	for _, dx := range []float64{-.42, .42} {
		m.Rod(v3(gx+dx, 3.78, zd), v3(gx+dx, 3.78, zd+.84), .03, .026, 6, gold)
		m.Sphere(gx+dx, 3.78, zd+.87, .04, 6, gold)
	}
	m.SetMat(MatCloth)
	m.Face(hexc(0xe8c452), v3(gx-.46, 3.82, zd+.82), v3(gx+.46, 3.82, zd+.82), v3(gx+.4, gy+gr-.02, zd+.98), v3(gx-.4, gy+gr-.02, zd+.98))
	m.Face(red, v3(gx-.46, 3.824, zd+.82), v3(gx+.46, 3.824, zd+.82), v3(gx+.46, 3.824, zd+.74), v3(gx-.46, 3.824, zd+.74))

	// 곁의 작은 게르(비빈·시위의 천막)
	gerH60(m, .62, 4.2, .05, .44, .3, .3, 14, felt.Scale(.95), hexc(0xb86a3a), false)
	gerH60(m, 4.42, .68, .05, .42, .3, .3, 14, felt.Scale(.95), hexc(0xb86a3a), false)
	m.SetMat(MatPlank)
	m.Box(.56, 4.6, .05, .68, 4.66, .28, red, red)

	// 아홉 갈래 흰 말총 기와 검은 술데
	m.Begin(3)
	m.SetMat(MatPlank)
	const bx, by = 4.32, 4.3
	m.Cylinder(bx, by, .05, .07, .34, 12, wood)
	white := hexc(0xf4f0e6)
	tugH60(m, bx, by, .12, 1.7, white)
	for k := 0; k < 8; k++ {
		a := 2*math.Pi*float64(k)/8 + .2
		tugH60(m, bx+math.Cos(a)*.26, by+math.Sin(a)*.26, .12, 1.05, white)
	}
	tugH60(m, 1.3, 4.62, .05, 1.5, hexc(0x26221e))
	m.SetMat(MatCloth)
	m.Face(pc, v3(bx, by, 1.5), v3(bx+.02, by-.2, 1.42), v3(bx+.02, by-.16, 1.22), v3(bx, by, 1.34))
	m.Face(pc, v3(1.3, 4.62, 1.26), v3(1.32, 4.44, 1.18), v3(1.32, 4.48, 1.0), v3(1.3, 4.62, 1.1))
	// 문 앞의 정화의 불 두 곳
	for _, x := range []float64{1.75, 3.05} {
		m.SetMat(MatRock)
		m.Cylinder(x, 4.62, .05, .05, .09, 7, hexc(0x6a645a))
		m.SetMat(MatFlat)
		m.Glow(hexc(0xffa838), v3(x-.06, 4.62, .1), v3(x+.06, 4.62, .1), v3(x, 4.62, .32))
		m.Glow(hexc(0xff7a28), v3(x, 4.56, .1), v3(x, 4.68, .1), v3(x, 4.62, .26))
	}
}

// ---- 타타르: 울루그 베그 천문대 ----

// ulughBegWonderH60: 사마르칸트 쿠하크 언덕의 울루그 베그 천문대(1420년대, 닐센의 복원도와 박물관 모형).
// 지름 46m·높이 30m쯤의 3층 원통 건물, 층마다 뾰족 아치 벽감과 청·옥색 타일 띠, 건물을 남북으로 가르는 자오선 틈과
// 그 안에서 땅속 도랑부터 지붕까지 휘어 오르는 반지름 40m의 대리석 호(파흐리 육분의). 남쪽을 화면 앞(대각선)으로 두어
// 틈 안의 호가 들여다보인다. 틈을 감싼 문틀(피슈타크)과 지붕의 혼천의·해시계는 추정.
func ulughBegWonderH60(m *Mesh, civ *CivData, pc RGB) {
	brick := hexc(0xd4b684)
	lite := hexc(0xe8d4a6)
	cobalt, turq := hexc(0x2444a0), hexc(0x2fa3a0)
	white := hexc(0xf2efe6)
	const cx, cy, R, z0, sh = 2.42, 2.42, 1.72, .2, .74
	const n = 32
	zr := z0 + 3*sh
	const hw = .169 // 자오선 틈의 반 너비
	sq := math.Sqrt2 / 2
	// (u: 남쪽=화면 앞, v: 가로)
	uv := func(u, v, z float64) V3 { return v3(cx+(u-v)*sq, cy+(u+v)*sq, z) }
	rim := func(k int, r, z float64) V3 {
		a := math.Pi/4 + (float64(k)-.5)*2*math.Pi/n
		return v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, z)
	}
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.08, .08, 0, 4.92, 4.92, .05, hexc(0xa89a6c), hexc(0xbcae80))
	m.SetMat(MatRock)
	m.Lathe(cx, cy, .05, .1, [][2]float64{{0, 2.36}, {1, 2.2}}, 14, hexc(0xa09478), true)
	m.SetMat(MatBrick)
	m.Lathe(cx, cy, .15, .05, [][2]float64{{0, 1.95}, {1, 1.92}}, n, brick.Scale(.85), true)

	// 원통 벽(앞 판은 자오선 틈으로 위가 열린다)과 지붕
	m.Begin(1)
	const sill = 1.0
	func() {
		defer m.primBegin().primEnd()
		for k := 0; k < n; k++ {
			top := zr + .1
			if k == 0 {
				top = sill
			}
			m.Face(brick, rim(k, R, z0), rim(k+1, R, z0), rim(k+1, R, top), rim(k, R, top))
		}
		m.SetMat(MatBrick)
		un := -R + .3
		roof := brick.Mix(lite, .6)
		var a, b []V3
		for k := 1; k <= 16; k++ {
			a = append(a, rim(k, R, zr))
		}
		for k := 17; k <= 32; k++ {
			b = append(b, rim(k, R, zr))
		}
		m.Face(roof, a...)
		m.Face(roof, b...)
		m.Face(roof, rim(16, R, zr), rim(17, R, zr), uv(un, -hw, zr), uv(un, hw, zr))
	}()

	// 파흐리 육분의: 틈 안에서 휘어 오르는 대리석 호(두 줄 난간 사이의 계단)
	m.Begin(2)
	m.SetMat(MatMarble)
	const uc = R - .12
	rho := uc - (-R + .3)
	const na = 30
	arc := func(i int, v, lift float64) V3 {
		th := (32 + 58*float64(i)/na) * math.Pi / 180
		return uv(uc-(rho-lift)*math.Sin(th), v, zr-(rho-lift)*math.Cos(th))
	}
	for i := 0; i < na; i++ {
		c := white.Scale(ternF(i%2 == 0, .8, .68))
		m.Face(c, arc(i, -hw, 0), arc(i, hw, 0), arc(i+1, hw, 0), arc(i+1, -hw, 0))
		for _, s := range []float64{-1, 1} {
			m.Face(white, arc(i, s*.05, .012), arc(i, s*.115, .012), arc(i+1, s*.115, .012), arc(i+1, s*.05, .012))
		}
		if i%3 == 1 { // 눈금 놋쇠판
			m.Face(hexc(0xc89a3a), arc(i, -.12, .02), arc(i, .12, .02), lerp3(arc(i, .12, .02), arc(i+1, .12, .02), .25), lerp3(arc(i, -.12, .02), arc(i+1, -.12, .02), .25))
		}
	}

	// 층마다의 뾰족 아치 벽감과 타일 띠
	m.Begin(3)
	m.SetMat(MatFlat)
	for k := 0; k < n; k++ {
		a := math.Pi/4 + float64(k)*2*math.Pi/n
		if math.Cos(a-math.Pi/4) < -.3 {
			continue // 뒤쪽은 보이지 않는다
		}
		p0, p1 := rim(k, R+.009, 0), rim(k+1, R+.009, 0)
		q := func(t, z float64) V3 { p := lerp3(p0, p1, t); p.Z = z; return p }
		for s := 0; s < 3; s++ {
			zb := z0 + sh*float64(s)
			if k == 0 && s > 0 {
				continue
			}
			tile := ternRGB(s == 1, turq, cobalt)
			door := s == 0 && (k == 4 || k == 28)
			zs, zt := zb+.4, zb+.58
			if k == 0 {
				zs, zt = zb+.36, zb+.52
			}
			// 벽감 둘레의 흰 타일 테와 아치 어깨의 마름모 무늬
			m.Face(white, q(.11, zb+.04), q(.89, zb+.04), q(.89, zs+.02), q(.5, zt+.05), q(.11, zs+.02))
			for _, t := range []float64{.17, .83} {
				z := zt + .01
				m.Face(ternRGB(s == 1, cobalt, turq), q(t-.07, z), q(t, z-.04), q(t+.07, z), q(t, z+.04))
			}
			m.Face(tile, q(.16, zb+.07), q(.84, zb+.07), q(.84, zs), q(.5, zt), q(.16, zs))
			if door {
				m.Face(darkH60, q(.26, zb+.07), q(.74, zb+.07), q(.74, zs-.04), q(.5, zt-.08), q(.26, zs-.04))
			} else {
				m.Face(darkH60, q(.36, zb+.2), q(.64, zb+.2), q(.64, zs-.02), q(.5, zt-.1), q(.36, zs-.02))
				m.Face(lite, q(.36, zb+.2), q(.64, zb+.2), q(.64, zb+.27), q(.36, zb+.27)) // 창살(판자라) 아랫단
			}
			if k != 0 || s == 0 {
				band := ternRGB(s == 2, cobalt, turq)
				m.Face(band, q(0, zb+sh-.085), q(1, zb+sh-.085), q(1, zb+sh-.015), q(0, zb+sh-.015))
				m.Face(white, q(.3, zb+sh-.065), q(.7, zb+sh-.065), q(.7, zb+sh-.035), q(.3, zb+sh-.035))
			}
		}
		if k != 0 {
			m.Face(lite, q(0, zr), q(1, zr), q(1, zr+.1), q(0, zr+.1))
			m.Face(cobalt, q(0, zr+.03), q(1, zr+.03), q(1, zr+.075), q(0, zr+.075))
			m.Face(white, q(.2, zr+.045), q(.8, zr+.045), q(.8, zr+.06), q(.2, zr+.06)) // 명문 띠
		}
		if k > 1 { // 벽감 사이의 옥색 붙임기둥
			e := rim(k, R+.012, z0)
			m.Rod(e, v3(e.X, e.Y, zr), .024, .022, 4, turq)
		}
	}
	// 북·동쪽 문으로 오르는 계단
	m.SetMat(MatCut)
	flightH60(m, cx, 4.8, .05, cx, cy+R+.1, z0, .5, .05, 5, lite)
	flightH60(m, 4.8, cy, .05, cx+R+.1, cy, z0, .5, .05, 5, lite)
	m.SetMat(MatFlat)

	// 자오선 틈을 감싼 문틀(피슈타크): 두 기둥벽과 뾰족 아치, 타일 판
	m.Begin(2)
	const pu, pt = R + .02, 2.78
	for _, s := range []float64{-1, 1} {
		c := uv(pu, s*(hw+.15), 0)
		m.SetMat(MatBrick)
		oboxH60(m, c.X, c.Y, math.Pi/4, .1, .15, z0, pt, brick.Scale(1.05), lite)
		m.SetMat(MatFlat)
		f := func(v0, v1, za, zb float64, col RGB) {
			m.Face(col, uv(pu+.108, s*v0, za), uv(pu+.108, s*v1, za), uv(pu+.108, s*v1, zb), uv(pu+.108, s*v0, zb))
		}
		f(hw+.05, hw+.25, z0+.25, pt-.25, cobalt)
		f(hw+.09, hw+.21, z0+.32, pt-.32, turq)
		for i := 0; i < 6; i++ {
			z := z0 + .42 + .33*float64(i)
			f(hw+.12, hw+.18, z, z+.14, white)
		}
		// 아치 어깨
		m.Face(cobalt, uv(pu+.1, s*hw, 2.12), uv(pu+.1, 0, 2.42), uv(pu+.1, 0, pt), uv(pu+.1, s*hw, pt))
		m.Face(hexc(0xe0b23c), uv(pu+.106, s*hw, pt-.16), uv(pu+.106, 0, pt-.16), uv(pu+.106, 0, pt-.08), uv(pu+.106, s*hw, pt-.08))
	}
	m.SetMat(MatBrick)
	cc := uv(pu, 0, 0)
	oboxH60(m, cc.X, cc.Y, math.Pi/4, .1, hw+.3, pt, pt+.06, lite, lite)
	// 문틀 모서리의 둥근 붙임기둥(굴다스타): 옥색 몸에 흰 띠, 작은 돔
	for _, s := range []float64{-1, 1} {
		g := uv(pu+.04, s*(hw+.35), 0)
		m.SetMat(MatTile)
		m.Cylinder(g.X, g.Y, z0, pt+.1-z0, .06, 8, turq)
		m.SetMat(MatFlat)
		for i := 0; i < 5; i++ {
			m.Lathe(g.X, g.Y, z0+.3+.5*float64(i), .05, [][2]float64{{0, .066}, {1, .066}}, 8, white, false)
		}
		m.SetMat(MatTile)
		m.Dome(g.X, g.Y, pt+.1, .07, .1, 8, cobalt)
	}

	// 지붕의 관측 기구: 혼천의(놋쇠 고리 셋)와 해시계, 깃
	m.Begin(3)
	ap := uv(.15, .95, zr)
	m.SetMat(MatCut)
	m.Cylinder(ap.X, ap.Y, zr, .12, .1, 8, white)
	m.SetMat(MatMetal)
	brass := hexc(0xd8a83a)
	ac := v3(ap.X, ap.Y, zr+.36)
	for _, ax := range []V3{v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1), v3(1, 1, .8)} {
		ax = ax.Norm()
		m.LatheAxis(ac.Sub(ax.Mul(.012)), ax, .024, [][2]float64{{0, .22}, {1, .22}}, 14, brass, false)
	}
	m.Sphere(ac.X, ac.Y, ac.Z, .05, 6, hexc(0x3a5a9a))
	gp := uv(.2, -.95, zr)
	m.SetMat(MatCut)
	m.Cylinder(gp.X, gp.Y, zr, .04, .22, 12, white)
	m.Face(brass, v3(gp.X-.15, gp.Y, zr+.045), v3(gp.X+.12, gp.Y, zr+.045), v3(gp.X+.12, gp.Y, zr+.3))
	// 방위환(눈금 새긴 놋쇠 고리)
	zp := uv(-.75, .85, zr)
	m.SetMat(MatCut)
	m.Cylinder(zp.X, zp.Y, zr, .05, .24, 12, white)
	m.SetMat(MatMetal)
	m.Lathe(zp.X, zp.Y, zr+.05, .07, [][2]float64{{0, .2}, {1, .2}}, 14, brass, false)
	m.Rod(v3(zp.X, zp.Y, zr+.05), v3(zp.X, zp.Y, zr+.3), .012, .008, 4, brass)
	fp := uv(-1.3, 0, zr)
	m.SetMat(MatPlank)
	m.Rod(fp, fp.Add(v3(0, 0, .7)), .014, .011, 4, hexc(0x5a4028))
	m.SetMat(MatCloth)
	m.Face(pc, fp.Add(v3(0, 0, .68)), fp.Add(v3(.02, -.28, .64)), fp.Add(v3(.02, -.28, .48)), fp.Add(v3(0, 0, .5)))
	// 언덕 아래의 뽕나무·포플러
	m.SetMat(MatLeaf)
	for _, p := range [][3]float64{{4.55, 3.9, .7}, {3.9, 4.6, .6}, {.45, 4.3, .66}, {4.5, .5, .6}, {4.6, 3.2, .5}, {3.3, 4.65, .52}, {1.2, 4.6, .56}, {.4, 3.6, .5}} {
		m.Rod(v3(p[0], p[1], .05), v3(p[0], p[1], .2), .02, .02, 4, hexc(0x5a4630))
		m.Lathe(p[0], p[1], .15, p[2], [][2]float64{{0, .05}, {.2, .12}, {.6, .09}, {1, 0}}, 7, hexc(0x4a7a3a), false)
	}
}

// ---- 쿠만: 사르켈 요새 ----

// sarkelWonderH60: 돈강 왼쪽 기슭의 하자르 요새 사르켈('흰 집', 830년대, 비잔티움 기술자 페트로나스가 지음; 아르타모노프 발굴).
// 193×133m의 긴네모 벽돌 성벽(두께 3.75m)과 모서리·중간의 네모 탑, 탑 속으로 난 큰 문과 강 쪽 작은 문,
// 안을 둘로 가르는 가로 벽과 남동쪽 내성의 네모 망루(주탑). 구운 붉은 벽돌에 흰 회칠('벨라야 베자')은 이름에서 미룬 추정,
// 성벽 높이는 네 배쯤 과장. 안의 병영 지붕과 유르트는 추정.
func sarkelWonderH60(m *Mesh, civ *CivData, pc RGB) {
	grass := hexc(0x9aa262)
	red := hexc(0xa8583a)
	white := hexc(0xe6dfcc)
	water := hexc(0x4a7fa6)
	wood := hexc(0x6a4a2c)
	const x0, y0, x1, y1 = .45, .7, 4.2, 3.45
	const zb, zw = .1, .88
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.08, .08, 0, 4.92, 4.92, .05, grass.Scale(.85), grass)
	m.Box(.25, .5, .05, 4.4, 3.65, zb, grass.Scale(.8), hexc(0xb4a67a)) // 성 안팎의 다진 땅
	m.SetMat(MatFlat)
	m.Face(water, v3(.08, 4.12, .054), v3(4.92, 4.12, .054), v3(4.92, 4.92, .054), v3(.08, 4.92, .054)) // 돈강
	m.Face(water, v3(4.56, .08, .054), v3(4.92, .08, .054), v3(4.92, 4.12, .054), v3(4.56, 4.12, .054)) // 해자
	m.Face(water.Scale(1.15), v3(.08, 4.4, .056), v3(4.92, 4.5, .056), v3(4.92, 4.56, .056), v3(.08, 4.46, .056))

	// 성벽: 붉은 벽돌 밑동, 흰 회칠 몸, 총안
	m.Begin(1)
	wallBox := func(a, b, c, d, top float64) {
		m.SetMat(MatBrick)
		m.Box(a, b, zb, c, d, zb+.16, red, red)
		m.Box(a, b, zb+.16, c, d, top, white, hexc(0xc8b890))
	}
	const t = .2
	wallBox(x0, y1-t, x1, y1, zw)
	wallBox(x1-t, y0, x1, y1, zw)
	wallBox(x0, y0, x1, y0+t, zw)
	wallBox(x0, y0, x0+t, y1, zw)
	wallBox(1.75, y0, 1.75+t*.8, y1, zw) // 안을 가르는 가로 벽
	m.SetMat(MatBrick)
	merlonsH60(m, x0, y1-.025, x1, y1-.025, zw, .07, .08, .05, 0, white)
	merlonsH60(m, x1-.025, y0, x1-.025, y1, zw, .07, .08, .05, 0, white)
	merlonsH60(m, x0, y0+.025, x1, y0+.025, zw, .07, .08, .05, 0, white)
	merlonsH60(m, x0+.025, y0, x0+.025, y1, zw, .07, .08, .05, 0, white)
	m.SetMat(MatFlat)
	qyH60(m, red, x0, x1, y1, zw-.1, zw-.06)
	qxH60(m, red, y0, y1, x1, zw-.1, zw-.06)
	tower := func(a, b, c, d, top float64) {
		wallBox(a, b, c, d, top)
		m.SetMat(MatBrick)
		merlonsH60(m, a, d-.025, c, d-.025, top, .08, .09, .05, 0, white)
		merlonsH60(m, a, b+.025, c, b+.025, top, .08, .09, .05, 0, white)
		merlonsH60(m, c-.025, b, c-.025, d, top, .08, .09, .05, 0, white)
		merlonsH60(m, a+.025, b, a+.025, d, top, .08, .09, .05, 0, white)
		m.SetMat(MatFlat)
		qyH60(m, red, a, c, d, top-.14, top-.09)
		qxH60(m, red, b, d, c, top-.14, top-.09)
		qyH60(m, darkH60, (a+c)/2-.018, (a+c)/2+.018, d, top-.42, top-.26)
		qxH60(m, darkH60, (b+d)/2-.018, (b+d)/2+.018, c, top-.42, top-.26)
	}
	for _, p := range [][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} { // 모서리 탑
		tower(p[0]-.3, p[1]-.3, p[0]+.3, p[1]+.3, 1.24)
	}
	for _, x := range []float64{1.2, 3.55} { // 앞·뒤 벽의 중간 탑
		tower(x-.2, y1-.26, x+.2, y1+.16, 1.16)
		tower(x-.2, y0-.16, x+.2, y0+.26, 1.16)
	}
	tower(x0-.16, 1.9, x0+.26, 2.3, 1.16)
	tower(x1-.3, 1.72, x1+.3, 2.42, 1.5) // 큰 문 탑(동쪽)
	tower(2.62, y1-.3, 3.02, y1+.2, 1.3) // 강 쪽 작은 문 탑
	tower(1.68, 1.85, 2.02, 2.25, 1.2)   // 가로 벽의 안문
	// 문과 다리
	m.SetMat(MatFlat)
	m.WinX(x1+.3, 2.07, zb, zb+.62, .3, darkH60, true)
	m.WinY(y1+.2, 2.82, zb, zb+.38, .18, darkH60, true)
	m.WinX(2.02, 2.05, zb, zb+.4, .18, darkH60, true)
	m.SetMat(MatPlank)
	m.Box(x1+.3, 1.92, zb-.02, 4.92, 2.22, zb+.03, wood, wood.Scale(1.2))
	for _, y := range []float64{1.92, 2.22} {
		m.Rod(v3(x1+.32, y, zb+.14), v3(4.9, y, zb+.14), .012, .012, 4, wood)
		for x := x1 + .34; x < 4.92; x += .14 {
			m.Rod(v3(x, y, zb), v3(x, y, zb+.15), .012, .012, 4, wood)
		}
	}
	// 강 나루: 잔교와 배
	m.Box(2.72, y1+.2, .06, 2.92, 4.42, .1, wood, wood.Scale(1.2))
	m.Ellipsoid(v3(3.15, 4.34, .08), v3(3.75, 4.4, .08), .07, 6, wood.Scale(.8))
	m.Rod(v3(3.45, 4.37, .1), v3(3.45, 4.37, .5), .01, .008, 4, wood)

	// 내성(서쪽 구역): 네모 망루와 작은 탑
	m.Begin(2)
	tower(.8, 1.05, 1.42, 1.67, 1.95)
	tower(.85, 2.6, 1.25, 3.0, 1.45)
	m.SetMat(MatPlank) // 망루의 나무 지붕(추정)
	m.Pyramid(.84, 1.09, 1.38, 1.63, 2.05, .34, hexc(0x6a4a30))
	for _, p := range [][2]float64{{.86, 1.11}, {1.36, 1.11}, {.86, 1.61}, {1.36, 1.61}} {
		m.Rod(v3(p[0], p[1], 1.95), v3(p[0], p[1], 2.07), .014, .014, 4, wood)
	}
	// 바깥 구역: 벽돌 병영(갈대 지붕)과 수비대의 유르트
	for _, b := range [][4]float64{{2.2, 1.05, 3.85, 1.42}, {2.2, 2.62, 3.85, 2.98}} {
		m.SetMat(MatBrick)
		m.Box(b[0], b[1], zb, b[2], b[3], zb+.34, red.Mix(white, .35), red)
		m.SetMat(MatThatch)
		m.GableX(b[0], b[1], b[2], b[3], zb+.34, .24, .04, hexc(0xa89858), red.Mix(white, .35))
		m.SetMat(MatFlat)
		for x := b[0] + .2; x < b[2]-.1; x += .3 {
			qyH60(m, darkH60, x-.03, x+.03, b[3], zb+.04, zb+.22)
		}
	}
	for _, p := range [][2]float64{{2.45, 1.95}, {2.95, 2.1}, {3.45, 1.9}} {
		gerH60(m, p[0], p[1], zb, .19, .15, .15, 10, hexc(0xddd6c4), hexc(0x8a5a3a), false)
	}

	// 망루의 말총 기와 깃
	m.Begin(3)
	tugH60(m, 1.11, 1.36, 2.36, .55, hexc(0x2a2622))
	m.SetMat(MatPlank)
	m.Rod(v3(4.2, 2.07, 1.5), v3(4.2, 2.07, 2.1), .014, .011, 4, wood)
	m.SetMat(MatCloth)
	m.Face(pc, v3(4.2, 2.07, 2.08), v3(4.22, 1.8, 2.04), v3(4.22, 1.8, 1.88), v3(4.2, 2.07, 1.9))
	m.Face(pc, v3(1.11, 1.36, 2.72), v3(1.13, 1.16, 2.66), v3(1.11, 1.36, 2.6))
}
