package main

import "math"

// 동아시아 견본 부품: 탑(석탑·누각식 벽돌탑·밀첨탑·목조 5층탑), 담장, 성벽, 문루, 이시가키, 궐, 망루.

// eaSlab은 얇은 처마판(석탑 옥개석·탑 처마) 하나다: 가운데가 두껍고 네 모서리가 살짝 든다.
func eaSlab(m *Mesh, cx, cy, z, r, t, lift float64, c RGB) {
	defer m.primBegin().primEnd()
	cs := [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}
	var bot, top []V3
	for _, d := range cs {
		bot = append(bot, v3(cx+d[0]*r, cy+d[1]*r, z+lift))
		top = append(top, v3(cx+d[0]*r*0.55, cy+d[1]*r*0.55, z+t+lift*0.4))
	}
	// 옆면 가운데는 처지고 모서리가 든다: 각 변을 둘로 나눈다
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		mid := lerp3(bot[i], bot[j], 0.5)
		mid.Z = z
		m.Face(c, bot[i], mid, lerp3(top[i], top[j], 0.5), top[i])
		m.Face(c, mid, bot[j], top[j], lerp3(top[i], top[j], 0.5))
		m.Face(c.Scale(0.7), bot[i], mid, mid.Add(v3(0, 0, -t*0.5)), bot[i].Add(v3(0, 0, -t*0.5)))
		m.Face(c.Scale(0.7), mid, bot[j], bot[j].Add(v3(0, 0, -t*0.5)), mid.Add(v3(0, 0, -t*0.5)))
	}
	m.Face(c, top...)
}

// stonePagoda: 화강암 석탑(이중 기단 + 몸돌·옥개석 n층 + 상륜). 꼭대기 높이를 돌려준다.
func stonePagoda(m *Mesh, cx, cy, s float64, n int, c RGB) float64 {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	z := 0.0
	for i, r := range []float64{0.26, 0.2} {
		h := []float64{0.1, 0.13}[i] * s / 1
		m.Box(cx-r*s, cy-r*s, z, cx+r*s, cy+r*s, z+h, c.Scale(0.96), c)
		m.Box(cx-r*s*1.05, cy-r*s*1.05, z+h, cx+r*s*1.05, cy+r*s*1.05, z+h+0.025*s, c, c.Scale(1.04))
		z += h + 0.025*s
	}
	for i := 0; i < n; i++ {
		f := 1 - 0.12*float64(i)
		b := 0.1 * s * f
		h := ternF(i == 0, 0.2, 0.09) * s * f
		m.Box(cx-b, cy-b, z, cx+b, cy+b, z+h, c, c)
		// 우주(모서리 기둥) 새김
		m.SetMat(MatFlat)
		for _, u := range []float64{-b + 0.012*s, b - 0.012*s} {
			wface{'y', cy + b}.quad(m, c.Scale(0.85), cx+u-0.004*s, z+0.01, cx+u+0.004*s, z+h-0.01, 0.002)
			wface{'x', cx + b}.quad(m, c.Scale(0.85), cy+u-0.004*s, z+0.01, cy+u+0.004*s, z+h-0.01, 0.002)
		}
		m.SetMat(MatCut)
		z += h
		eaSlab(m, cx, cy, z, 0.2*s*f, 0.035*s, 0.012*s, c.Scale(0.98))
		z += 0.04 * s
	}
	m.SetMat(MatMetal)
	m.Rod(v3(cx, cy, z), v3(cx, cy, z+0.16*s), 0.012*s, 0.006*s, 6, c.Scale(0.8))
	for k := 0; k < 3; k++ {
		m.Cylinder(cx, cy, z+0.03*s+0.035*s*float64(k), 0.012*s, 0.028*s, 8, c.Scale(0.75))
	}
	return z + 0.16*s
}

// octRing은 팔각 처마 고리(밀첨탑·벽돌탑 처마) 하나다.
func octRing(m *Mesh, cx, cy, z, r0, r1, h float64, c RGB) {
	m.Frustum(cx, cy, z, h, r0, r1, 8, c)
	m.Cylinder(cx, cy, z+h, 0.0001, r1, 8, c)
}

// brickPagoda: 누각식 팔각 벽돌탑(층마다 처마·창, 층 높이 비슷). 꼭대기 높이.
func brickPagoda(m *Mesh, cx, cy, r, h float64, n int, body, eave RGB) float64 {
	old := m.SetMat(MatBrick)
	defer m.SetMat(old)
	z := 0.0
	m.SetMat(MatCut)
	m.Prism(cx, cy, z, 0.12, r*1.35, 8, body.Mix(hexc(0xd8d4c8), 0.4))
	z += 0.12
	sh := h / float64(n)
	for i := 0; i < n; i++ {
		f := 1 - 0.07*float64(i)
		rr := r * f
		m.SetMat(MatBrick)
		m.Prism(cx, cy, z, sh*0.72, rr, 8, body)
		// 창(앞 두 면)
		m.SetMat(MatFlat)
		for _, a := range []float64{math.Pi / 8, math.Pi/8 + math.Pi/2} {
			ca, sa := math.Cos(a+math.Pi/8), math.Sin(a+math.Pi/8)
			p := v3(cx+ca*rr*0.93, cy+sa*rr*0.93, z+sh*0.2)
			sd := v3(-sa, ca, 0).Mul(rr * 0.16)
			m.Face(hexc(0x2a2018), p.Sub(sd), p.Add(sd), p.Add(sd).Add(v3(0, 0, sh*0.34)), p.Sub(sd).Add(v3(0, 0, sh*0.34)))
		}
		m.SetMat(MatTile)
		octRing(m, cx, cy, z+sh*0.72, rr*1.02, rr*1.45, sh*0.08, eave)
		m.Frustum(cx, cy, z+sh*0.8, sh*0.2, rr*1.3, rr*0.9, 8, eave.Scale(1.05))
		z += sh
	}
	m.SetMat(MatMetal)
	m.Lathe(cx, cy, z, 0.35, [][2]float64{{0, 0.06}, {0.2, 0.08}, {0.4, 0.04}, {0.7, 0.05}, {1, 0.005}}, 10, hexc(0x6a5a40), false)
	return z + 0.35
}

// denseEave: 요식 팔각 밀첨탑(수미좌 + 높은 1층 몸 + 촘촘한 처마 n겹 + 탑찰). 꼭대기 높이.
func denseEave(m *Mesh, cx, cy, r, h1 float64, n int, body, eave RGB) float64 {
	old := m.SetMat(MatPlaster)
	defer m.SetMat(old)
	z := 0.0
	m.SetMat(MatCut)
	m.Prism(cx, cy, 0, 0.1, r*1.55, 8, body.Scale(0.92))
	m.Prism(cx, cy, 0.1, 0.12, r*1.3, 8, body.Scale(0.96))
	octRing(m, cx, cy, 0.22, r*1.3, r*1.45, 0.03, body)
	z = 0.25
	m.SetMat(MatPlaster)
	m.Prism(cx, cy, z, h1, r, 8, body)
	// 1층 문과 창(가짜 문 새김)
	m.SetMat(MatFlat)
	for i, a := range []float64{math.Pi / 8 * 2, math.Pi/8*2 + math.Pi/4*2} {
		ca, sa := math.Cos(a), math.Sin(a)
		p := v3(cx+ca*r*0.93, cy+sa*r*0.93, z+h1*0.15)
		sd := v3(-sa, ca, 0).Mul(r * 0.2)
		c := ternRGB(i == 0, hexc(0x2a2018), body.Scale(0.75))
		m.Face(c, p.Sub(sd), p.Add(sd), p.Add(sd).Add(v3(0, 0, h1*0.55)), p.Sub(sd).Add(v3(0, 0, h1*0.55)))
	}
	z += h1
	m.SetMat(MatTile)
	gap := r * 0.3
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		f := 1 - 0.55*math.Pow(t, 1.7) // 아래는 거의 그대로, 위로 갈수록 빨리 좁아지는 방추형
		octRing(m, cx, cy, z, r*f*0.95, r*f*1.6, gap*0.5, eave)
		m.SetMat(MatPlaster)
		m.Prism(cx, cy, z+gap*0.5, gap*0.5, r*f*0.9, 8, body)
		m.SetMat(MatTile)
		z += gap
	}
	m.SetMat(MatMetal)
	m.Lathe(cx, cy, z, 0.3, [][2]float64{{0, 0.07}, {0.25, 0.09}, {0.45, 0.05}, {0.8, 0.03}, {1, 0.004}}, 10, hexc(0x8a7a5a), false)
	return z + 0.3
}

// woodPagoda: 목조 5층탑(네모 몸, 층마다 큰 처마, 상륜). 꼭대기 높이.
func woodPagoda(m *Mesh, c *eaCiv, rp *eaRoofP, cx, cy, r float64, n int) float64 {
	z := 0.0
	m.SetMat(MatCut)
	m.Box(cx-r*1.3, cy-r*1.3, 0, cx+r*1.3, cy+r*1.3, 0.1, c.baseC, c.baseC)
	z = 0.1
	sh := r * 0.85
	for i := 0; i < n; i++ {
		f := 1 - 0.09*float64(i)
		rr := r * f
		m.SetMat(MatPlank)
		m.Box(cx-rr, cy-rr, z, cx+rr, cy+rr, z+sh, c.col.Mix(hexc(0x8a6a48), 0.2), c.col)
		m.SetMat(MatFlat)
		for _, f2 := range []wface{{'y', cy + rr}, {'x', cx + rr}} {
			f2.quad(m, hexc(0x2a2018), cx+0-rr*0.3+ternF(f2.axis == 'x', cy-cx, 0), z+sh*0.15, cx+rr*0.3+ternF(f2.axis == 'x', cy-cx, 0), z+sh*0.75, 0.004)
			f2.quad(m, c.wall, cx-rr+ternF(f2.axis == 'x', cy-cx, 0)+0.01, z+sh*0.15, cx-rr*0.4+ternF(f2.axis == 'x', cy-cx, 0), z+sh*0.75, 0.004)
		}
		p := roofWith(*rp, func(q *eaRoofP) {
			q.form, q.o, q.pitch, q.hips, q.orn, q.ridgeH, q.figs = eaHip, rr*1.0, 0.55, false, ornNone, 0.01, 0
		})
		m.Begin(2 + i)
		rh := eaRoof(m, p, cx-rr, cy-rr, cx+rr, cy+rr, z+sh)
		z += sh + rh*0.45
	}
	m.SetMat(MatMetal)
	top := z + 0.55
	m.Rod(v3(cx, cy, z), v3(cx, cy, top), 0.018, 0.01, 6, hexc(0x5a5040))
	for k := 0; k < 9; k++ {
		m.Cylinder(cx, cy, z+0.08+0.04*float64(k), 0.012, 0.045-0.002*float64(k), 8, hexc(0x6a5a40))
	}
	return top
}

// eaFence는 담장 한 구간(바깥 a→b, 높이 h)이다. kind: 0 기와 얹은 회벽 담, 1 돌담, 2 판축 흙담, 3 목책, 4 붉은 담(유리 기와)
func eaFence(m *Mesh, kind int, a, b V3, h, t float64, wallC, capC RGB) {
	d := b.Sub(a)
	l := d.Len()
	if l < 1e-6 {
		return
	}
	d = d.Mul(1 / l)
	s := v3(-d.Y, d.X, 0).Mul(t / 2)
	quadBox := func(p0, p1 V3, z0, z1 float64, sd V3, c, top RGB) {
		m.Face(c, p0.Add(sd).Add(v3(0, 0, z0)), p1.Add(sd).Add(v3(0, 0, z0)), p1.Add(sd).Add(v3(0, 0, z1)), p0.Add(sd).Add(v3(0, 0, z1)))
		m.Face(c, p0.Sub(sd).Add(v3(0, 0, z0)), p1.Sub(sd).Add(v3(0, 0, z0)), p1.Sub(sd).Add(v3(0, 0, z1)), p0.Sub(sd).Add(v3(0, 0, z1)))
		m.Face(top, p0.Add(sd).Add(v3(0, 0, z1)), p1.Add(sd).Add(v3(0, 0, z1)), p1.Sub(sd).Add(v3(0, 0, z1)), p0.Sub(sd).Add(v3(0, 0, z1)))
		m.Face(c.Scale(0.9), p0.Add(sd).Add(v3(0, 0, z0)), p0.Sub(sd).Add(v3(0, 0, z0)), p0.Sub(sd).Add(v3(0, 0, z1)), p0.Add(sd).Add(v3(0, 0, z1)))
		m.Face(c.Scale(0.9), p1.Add(sd).Add(v3(0, 0, z0)), p1.Sub(sd).Add(v3(0, 0, z0)), p1.Sub(sd).Add(v3(0, 0, z1)), p1.Add(sd).Add(v3(0, 0, z1)))
	}
	defer m.primBegin().primEnd()
	switch kind {
	case 0, 4:
		m.SetMat(ternMat(kind == 4, MatPlaster, MatPlaster))
		quadBox(a, b, 0, h, s, wallC, wallC)
		// 기와 지붕(작은 맞배)
		m.SetMat(MatTile)
		e := s.Mul(2.0)
		up := v3(0, 0, h)
		m.Face(capC, a.Add(e).Add(up), b.Add(e).Add(up), b.Add(v3(0, 0, h+t*0.9)), a.Add(v3(0, 0, h+t*0.9)))
		m.Face(capC.Scale(0.95), a.Sub(e).Add(up), b.Sub(e).Add(up), b.Add(v3(0, 0, h+t*0.9)), a.Add(v3(0, 0, h+t*0.9)))
	case 1:
		m.SetMat(MatStone)
		quadBox(a, b, 0, h, s, wallC, wallC.Scale(1.05))
		m.SetMat(MatTile)
		e := s.Mul(1.6)
		up := v3(0, 0, h)
		m.Face(capC, a.Add(e).Add(up), b.Add(e).Add(up), b.Add(v3(0, 0, h+t*0.7)), a.Add(v3(0, 0, h+t*0.7)))
		m.Face(capC.Scale(0.95), a.Sub(e).Add(up), b.Sub(e).Add(up), b.Add(v3(0, 0, h+t*0.7)), a.Add(v3(0, 0, h+t*0.7)))
	case 2:
		m.SetMat(MatMud)
		quadBox(a, b, 0, h, s, wallC, wallC.Scale(1.06))
		m.SetMat(MatFlat)
		for z := 0.06; z < h-0.02; z += 0.06 {
			m.Face(wallC.Scale(0.86), a.Add(s.Mul(1.02)).Add(v3(0, 0, z)), b.Add(s.Mul(1.02)).Add(v3(0, 0, z)), b.Add(s.Mul(1.02)).Add(v3(0, 0, z+0.006)), a.Add(s.Mul(1.02)).Add(v3(0, 0, z+0.006)))
		}
	case 3:
		m.SetMat(MatBark)
		n := max(2, int(l/0.07))
		for i := 0; i <= n; i++ {
			p := lerp3(a, b, float64(i)/float64(n))
			hh := h * (0.92 + 0.08*math.Sin(float64(i)*2.3))
			m.Rod(p, p.Add(v3(0, 0, hh)), 0.022, 0.016, 5, wallC.Scale(0.9+0.1*math.Sin(float64(i)*1.7)))
		}
		m.SetMat(MatPlank)
		quadBox(a, b, h*0.6, h*0.66, s.Mul(1.6), wallC.Scale(0.8), wallC.Scale(0.8))
	}
}

// eaFenceRect: 사각 담(앞 +x 면 가운데에 문 너비 gap만큼 비운다)
func eaFenceRect(m *Mesh, kind int, x0, y0, x1, y1, h, t, gap float64, wallC, capC RGB, gateX bool) {
	pts := []V3{v3(x0, y0, 0), v3(x1, y0, 0), v3(x1, y1, 0), v3(x0, y1, 0)}
	for i := 0; i < 4; i++ {
		a, b := pts[i], pts[(i+1)%4]
		front := (gateX && i == 1) || (!gateX && i == 2)
		if front && gap > 0 {
			mid := lerp3(a, b, 0.5)
			d := b.Sub(a).Norm().Mul(gap / 2)
			eaFence(m, kind, a, mid.Sub(d), h, t, wallC, capC)
			eaFence(m, kind, mid.Add(d), b, h, t, wallC, capC)
			continue
		}
		eaFence(m, kind, a, b, h, t, wallC, capC)
	}
}

// eaCityWall: 성벽 한 변(a→b). 바깥(out 쪽)에 여장(톱니), 안쪽은 평평. kind: 0 회색 벽돌, 1 화강암 돌, 2 판축 흙, 3 다듬은 돌(여장 없음), 4 막돌(여장 없음)
func eaCityWall(m *Mesh, kind int, a, b V3, h, t float64, c RGB, merlon RGB) {
	d := b.Sub(a)
	l := d.Len()
	d = d.Mul(1 / l)
	nrm := v3(-d.Y, d.X, 0) // 바깥(진행 방향 왼쪽)
	defer m.primBegin().primEnd()
	mat := []Mat{MatBrick, MatStone, MatMud, MatCut, MatStone}[kind] // 3 다듬은 돌·4 막돌: 여장 없음
	m.SetMat(mat)
	batter := ternF(kind == 2, 0.12, 0.05)
	o0, o1 := nrm.Mul(t/2+batter), nrm.Mul(t/2)
	i0, i1 := nrm.Mul(-t/2-batter*0.5), nrm.Mul(-t/2)
	up := v3(0, 0, h)
	m.Face(c, a.Add(o0), b.Add(o0), b.Add(o1).Add(up), a.Add(o1).Add(up))
	m.Face(c.Scale(0.94), a.Add(i0), b.Add(i0), b.Add(i1).Add(up), a.Add(i1).Add(up))
	m.Face(c.Scale(1.05), a.Add(o1).Add(up), b.Add(o1).Add(up), b.Add(i1).Add(up), a.Add(i1).Add(up))
	m.Face(c.Scale(0.9), a.Add(o0), a.Add(i0), a.Add(i1).Add(up), a.Add(o1).Add(up))
	m.Face(c.Scale(0.9), b.Add(o0), b.Add(i0), b.Add(i1).Add(up), b.Add(o1).Add(up))
	if kind >= 3 {
		return
	}
	if kind == 2 {
		m.SetMat(MatFlat)
		for z := 0.07; z < h-0.03; z += 0.07 {
			k := 1 - z/h
			off := nrm.Mul(t/2 + batter*k + 0.003)
			m.Face(c.Scale(0.85), a.Add(off).Add(v3(0, 0, z)), b.Add(off).Add(v3(0, 0, z)), b.Add(off).Add(v3(0, 0, z+0.007)), a.Add(off).Add(v3(0, 0, z+0.007)))
		}
		return
	}
	// 여장: 바깥 가장자리 톱니(벽돌은 촘촘한 네모, 돌은 낮고 넓은 판에 총안)
	m.SetMat(ternMat(kind == 0, MatBrick, MatCut))
	mh := ternF(kind == 0, 0.09, 0.075)
	step := ternF(kind == 0, 0.13, 0.2)
	n := max(1, int(l/step))
	for i := 0; i < n; i++ {
		t0 := (float64(i) + 0.15) / float64(n)
		t1 := (float64(i) + ternF(kind == 0, 0.7, 0.92)) / float64(n)
		p0, p1 := lerp3(a, b, t0).Add(up), lerp3(a, b, t1).Add(up)
		q0, q1 := p0.Add(o1), p1.Add(o1)
		r0, r1 := q0.Sub(nrm.Mul(0.04)), q1.Sub(nrm.Mul(0.04))
		mz := v3(0, 0, mh)
		m.Face(merlon, q0, q1, q1.Add(mz), q0.Add(mz))
		m.Face(merlon.Scale(1.05), q0.Add(mz), q1.Add(mz), r1.Add(mz), r0.Add(mz))
		m.Face(merlon.Scale(0.9), q0, r0, r0.Add(mz), q0.Add(mz))
		m.Face(merlon.Scale(0.9), q1, r1, r1.Add(mz), q1.Add(mz))
		if kind == 1 {
			// 총안 구멍
			cc := lerp3(q0, q1, 0.5).Add(nrm.Mul(0.002)).Add(v3(0, 0, mh*0.45))
			sd := d.Mul(0.012)
			m.Face(hexc(0x2a2620), cc.Sub(sd).Add(v3(0, 0, -0.012)), cc.Add(sd).Add(v3(0, 0, -0.012)), cc.Add(sd).Add(v3(0, 0, 0.012)), cc.Sub(sd).Add(v3(0, 0, 0.012)))
		}
	}
	if kind == 1 {
		// 큰 돌 줄눈(쌓은 돌 느낌)
		m.SetMat(MatFlat)
		for z := 0.12; z < h-0.04; z += 0.12 {
			k := 1 - z/h
			off := nrm.Mul(t/2 + batter*k + 0.003)
			m.Face(c.Scale(0.8), a.Add(off).Add(v3(0, 0, z)), b.Add(off).Add(v3(0, 0, z)), b.Add(off).Add(v3(0, 0, z+0.006)), a.Add(off).Add(v3(0, 0, z+0.006)))
		}
	}
}

// ishigaki: 휜 경사 석축(아래가 넓고 위로 가며 가팔라진다). 윗면 높이 h.
func ishigaki(m *Mesh, x0, y0, x1, y1, h, spread float64, c RGB) {
	defer m.primBegin().primEnd()
	old := m.SetMat(MatStone)
	defer m.SetMat(old)
	prof := func(t float64) float64 { return spread * (1 - t) * (1 - t) } // t=0 바닥 ~ 1 꼭대기
	corners := [][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
	dirs := [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}
	nz := 5
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		for k := 0; k < nz; k++ {
			t0, t1 := float64(k)/float64(nz), float64(k+1)/float64(nz)
			p := func(ci int, t float64) V3 {
				e := prof(t)
				return v3(corners[ci][0]+dirs[ci][0]*e, corners[ci][1]+dirs[ci][1]*e, h*t)
			}
			m.Face(c.Scale(ternF(i%2 == 0, 0.94, 1)), p(i, t0), p(j, t0), p(j, t1), p(i, t1))
		}
	}
	m.Face(c.Scale(1.05), v3(x0, y0, h), v3(x1, y0, h), v3(x1, y1, h), v3(x0, y1, h))
}

// que: 한대 궐(네모 몸 + 층층 처마 지붕). 돌궐은 몸에 들보·두공 새김.
func que(m *Mesh, cx, cy, w, d, h float64, body, roof RGB, stone bool) float64 {
	old := m.SetMat(ternMat(stone, MatCut, MatMud))
	defer m.SetMat(old)
	m.Box(cx-w/2-0.03, cy-d/2-0.03, 0, cx+w/2+0.03, cy+d/2+0.03, 0.06, body.Scale(0.92), body)
	m.Box(cx-w/2, cy-d/2, 0.06, cx+w/2, cy+d/2, h, body, body)
	// 몸 위 들보 층(새긴 두공)
	m.SetMat(MatFlat)
	for _, z := range []float64{h * 0.78, h * 0.9} {
		wface{'y', cy + d/2}.quad(m, body.Scale(0.75), cx-w/2, z, cx+w/2, z+0.015, 0.003)
		wface{'x', cx + w/2}.quad(m, body.Scale(0.75), cy-d/2, z, cy+d/2, z+0.015, 0.003)
	}
	m.SetMat(ternMat(stone, MatCut, MatPlank))
	m.Box(cx-w/2-0.03, cy-d/2-0.03, h, cx+w/2+0.03, cy+d/2+0.03, h+0.05, body.Scale(1.05), body)
	p := &eaRoofP{form: eaHip, o: 0.08, pitch: 0.7, sag: 0.05, roof: roof, eave: body.Scale(0.7), ridgeH: 0.025, hips: true, orn: ornHanUp}
	return h + 0.05 + eaRoof(m, p, cx-w/2-0.02, cy-d/2-0.02, cx+w/2+0.02, cy+d/2+0.02, h+0.05)
}

// wangLou: 한대 다층 목조 망루(층마다 내민 난간과 곧은 처마). 꼭대기 높이.
func wangLou(m *Mesh, c *eaCiv, cx, cy, r float64, n int, z0 float64) float64 {
	z := z0
	sh := r * 1.7
	for i := 0; i < n; i++ {
		f := 1 - 0.08*float64(i)
		rr := r * f
		m.Begin(1 + i)
		m.SetMat(MatPlaster)
		m.Box(cx-rr, cy-rr, z, cx+rr, cy+rr, z+sh, c.wall, c.wall)
		// 짙은 골조
		m.SetMat(MatPlank)
		for _, f2 := range []wface{{'y', cy + rr}, {'x', cx + rr}} {
			u0 := ternF(f2.axis == 'y', cx-rr, cy-rr)
			for _, u := range []float64{u0, u0 + rr, u0 + 2*rr} {
				f2.beam(m, c.col, u, z, u, z+sh, 0.03, 0.006)
			}
			f2.quad(m, hexc(0x2a2018), u0+rr*0.55, z+sh*0.35, u0+rr*1.45, z+sh*0.7, 0.008)
		}
		// 내민 들보와 난간(평좌)
		if i > 0 {
			m.Box(cx-rr-0.08, cy-rr-0.08, z-0.02, cx+rr+0.08, cy+rr+0.08, z+0.02, c.col, c.col.Scale(1.2))
			for _, f2 := range []wface{{'y', cy + rr + 0.075}, {'x', cx + rr + 0.075}} {
				u0 := ternF(f2.axis == 'y', cx-rr-0.08, cy-rr-0.08)
				for k := 0; k <= 4; k++ {
					u := u0 + (2*rr+0.16)*float64(k)/4
					f2.box(m, u-0.006, z+0.02, u+0.006, z+0.09, -0.006, 0.006, c.col, c.col)
				}
				f2.box(m, u0, z+0.08, u0+2*rr+0.16, z+0.095, -0.008, 0.008, c.col, c.col)
			}
		}
		// 처마를 받치는 내민 두공
		zt := z + sh
		for _, d := range [][2]float64{{1, 1}, {-1, 1}, {1, -1}} {
			m.Box(cx+d[0]*rr-0.02, cy+d[1]*rr-0.02, zt-0.05, cx+d[0]*rr+0.02, cy+d[1]*rr+0.02, zt, c.beam2, c.beam2)
		}
		m.Begin(2 + i)
		p := roofWith(c.hall, func(q *eaRoofP) {
			q.o, q.pitch = rr*0.75, ternF(i == n-1, 0.75, 0.45)
			if i < n-1 {
				q.orn, q.ridgeH = ornNone, 0.015
			}
		})
		rh := eaRoof(m, p, cx-rr, cy-rr, cx+rr, cy+rr, zt)
		if i == n-1 {
			return zt + rh
		}
		z = zt + rh*0.35
	}
	return z
}

// gateHall: 성문 위 문루(기둥 칸 + 지붕). 성벽 윗면 zb에 세운다.
func gateHall(m *Mesh, c *eaCiv, rp *eaRoofP, x0, y0, x1, y1, zb, h float64) float64 {
	cc := *c
	cc.base = baseStone
	cc.baseC = c.wall.Mix(c.baseC, 0.5)
	m.Begin(2)
	top := eaBody(m, &cc, x0, y0, x1, y1, zb, zb+h, false)
	m.Begin(3)
	return top + eaRoof(m, rp, x0, y0, x1, y1, top)
}

// gateBase: 성문 받침(돌·벽돌·흙 덩이)과 앞뒤로 뚫린 홍예(아치) 문길. 앞면 +y
func gateBase(m *Mesh, mat Mat, x0, y0, x1, y1, h float64, c RGB, faceX bool) {
	old := m.SetMat(mat)
	defer m.SetMat(old)
	m.Box(x0, y0, 0, x1, y1, h, c, c.Scale(1.04))
	m.SetMat(MatFlat)
	cx := (x0 + x1) / 2
	w := math.Min(0.22, (x1-x0)*0.22)
	f := wface{'y', y1}
	if faceX {
		cx, w, f = (y0+y1)/2, math.Min(0.22, (y1-y0)*0.22), wface{'x', x1}
	}
	hh := h * 0.62
	f.quad(m, hexc(0x1e1a16), cx-w, 0, cx+w, hh, 0.004)
	// 아치 머리(반원을 부채꼴로)
	n := 6
	for i := 0; i < n; i++ {
		a0 := math.Pi * float64(i) / float64(n)
		a1 := math.Pi * float64(i+1) / float64(n)
		m.Face(hexc(0x1e1a16), f.p(cx, hh, 0.004), f.p(cx+math.Cos(a0)*w, hh+math.Sin(a0)*w, 0.004), f.p(cx+math.Cos(a1)*w, hh+math.Sin(a1)*w, 0.004))
	}
	// 홍예 테두리 돌
	for i := 0; i <= n; i++ {
		a := math.Pi * float64(i) / float64(n)
		p := f.p(cx+math.Cos(a)*(w+0.02), hh+math.Sin(a)*(w+0.02), 0.006)
		m.Face(c.Scale(1.15), p.Add(v3(-0.012, 0, -0.012)), p.Add(v3(0.012, 0, -0.012)), p.Add(v3(0.012, 0, 0.012)), p.Add(v3(-0.012, 0, 0.012)))
	}
}

// crag: 모난 바위 벼랑(층층이 좁아지는 육각 덩이를 비스듬히 쌓는다)
func crag(m *Mesh, x, y, r, h float64, c RGB, seed int) {
	old := m.SetMat(MatRock)
	defer m.SetMat(old)
	z := 0.0
	k := 3
	for i := 0; i < k; i++ {
		f := 1 - float64(i)/float64(k)
		hh := h / float64(k) * (1.1 - 0.2*float64(i%2))
		dx := 0.06 * math.Sin(float64(seed*3+i)*1.7) * r
		dy := 0.06 * math.Cos(float64(seed*5+i)*1.3) * r
		m.LatheAxis(v3(x+dx, y+dy, z), v3(0.08*math.Sin(float64(seed+i)), 0.06*math.Cos(float64(seed+i)), 1), hh, [][2]float64{{0, r * f}, {0.6, r * f * 0.85}, {1, r * f * 0.62}}, 6, c.Scale(0.92+0.08*float64(i%2)), true)
		z += hh * 0.92
	}
}
