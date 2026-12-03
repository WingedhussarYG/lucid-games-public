package main

import "math"

// 탈것 정밀 모형(4.8): 근육이 붙은 몸통·아치진 목·쐐기꼴 머리, 관절이 있는 다리(무릎·발목·발굽), 늘어진 갈기·꼬리.
// 좌표는 unitmodel.go와 같다(+x 앞). s는 이미 크기 배율을 곱한 값, h는 다리 위 몸통 높이.

// horseLegHD: 말 다리 한 짝. front면 앞다리(무릎이 앞으로 꺾임), 아니면 뒷다리(비절이 뒤로 꺾임).
// a는 걸음 각(앞으로 +), 위 끝 top에서 시작해 발굽까지 그린다.
func horseLegHD(m *Mesh, top V3, s, a float64, front bool, leg, hoof RGB) {
	sa, ca := math.Sincos(a)
	dir := func(ang, l float64) V3 { si, co := math.Sincos(ang); return v3(si*l*s, 0, -co*l*s) }
	var upper, joint, cannon, fet V3
	if front {
		// 팔뚝(굵다) → 무릎 → 정강이(가늘다) → 구절 → 발목뼈 → 발굽
		bend := math.Max(0, -a) * 1.1 // 뒤로 차올릴 때 무릎을 접는다
		upper = top
		joint = top.Add(v3(sa*0.15*s, 0, -ca*0.15*s))
		cannon = joint.Add(dir(a+bend, 0.11))
		fet = cannon
		m.Loft(upper, joint.Sub(upper), v3(1, 0, 0), joint.Sub(upper).Len(), []ring{
			{0, 0.04 * s, 0.032 * s, 0.006 * s, 0, 0},
			{0.35, 0.034 * s, 0.027 * s, 0.004 * s, 0, 0},
			{0.8, 0.021 * s, 0.019 * s, 0, 0, 0},
			{1, 0.019 * s, 0.018 * s, 0, 0, 0},
		}, 10, 0, leg, false)
	} else {
		// 넓적다리·정강이(뒤로 비스듬히) → 비절 → 정강이뼈 → 구절
		bend := math.Max(0, a) * 0.7
		hock := top.Add(dir(a-0.32, 0.16))
		upper = top
		joint = hock
		cannon = hock.Add(dir(a+0.05-bend*0.4, 0.11))
		fet = cannon
		m.Loft(upper, joint.Sub(upper), v3(-1, 0, 0), joint.Sub(upper).Len(), []ring{
			{0, 0.048 * s, 0.036 * s, 0.006 * s, 0, 0},
			{0.4, 0.04 * s, 0.028 * s, 0.008 * s, 0, 0},
			{0.8, 0.022 * s, 0.018 * s, 0.004 * s, 0, 0},
			{1, 0.019 * s, 0.017 * s, 0, 0, 0},
		}, 10, 0, leg, false)
		// 비절 끝(뒤로 튀어나온 뼈)
		m.Sphere(joint.X-0.008*s, joint.Y, joint.Z+0.006*s, 0.016*s, 7, leg)
	}
	m.Sphere(joint.X, joint.Y, joint.Z, 0.019*s, 7, leg)
	lc := leg.Scale(0.78) // 아랫다리는 짙게
	m.Loft(joint, cannon.Sub(joint), v3(1, 0, 0), cannon.Sub(joint).Len(), []ring{
		{0, 0.016 * s, 0.015 * s, 0, 0, 0},
		{0.5, 0.0135 * s, 0.013 * s, -0.002 * s, 0, 0},
		{1, 0.015 * s, 0.014 * s, 0, 0, 0},
	}, 8, 0, lc, false)
	// 구절(동그란 관절)과 비스듬한 발목뼈, 발굽
	m.Sphere(fet.X, fet.Y, fet.Z, 0.017*s, 7, lc)
	ground := 0.0
	hoofTop := v3(fet.X+0.018*s, fet.Y, math.Max(ground+0.03*s, fet.Z-0.035*s))
	m.Loft(fet, hoofTop.Sub(fet), v3(1, 0, 0), hoofTop.Sub(fet).Len(), []ring{{0, 0.015 * s, 0.014 * s, 0, 0, 0}, {1, 0.014 * s, 0.013 * s, 0, 0, 0}}, 8, 0, lc.Scale(0.95), false)
	hb := v3(hoofTop.X+0.004*s, hoofTop.Y, math.Max(ground, hoofTop.Z-0.03*s))
	m.SetMat(MatFlat)
	m.Loft(hb, v3(0, 0, 1), v3(1, 0, 0), hoofTop.Z-hb.Z, []ring{{0, 0.022 * s, 0.019 * s, 0.003 * s, 0, 0}, {1, 0.015 * s, 0.014 * s, -0.002 * s, 0, 0}}, 10, 0, hoof, true)
	m.SetMat(MatSkin)
}

// horseBodyHD: 몸통·목·머리·갈기·꼬리. 머리 위치(hd)와 목 아래·위 끝(n0, n1)을 돌려준다(장구·마갑이 쓴다).
func horseBodyHD(m *Mesh, coat, mane RGB, s, h, walk float64) (hd, n0, n1 V3) {
	P := func(x, y, z float64) V3 { return v3(x*s, y*s, z*s) }
	m.Begin(1)
	m.SetMat(MatFur)
	// 몸통: 엉덩이 끝에서 가슴까지(앞뒤 축). 단면 위아래 반지름 rx, 너비 ry, 위아래 이동 dx
	body := []ring{
		{0, 0.02 * s, 0.02 * s, 0.07 * s, 0, 0},
		{0.05, 0.072 * s, 0.07 * s, 0.05 * s, 0, 0},
		{0.15, 0.106 * s, 0.098 * s, 0.03 * s, 0, 0}, // 엉덩이
		{0.32, 0.11 * s, 0.104 * s, 0.012 * s, 0, 0},
		{0.52, 0.112 * s, 0.106 * s, 0.0, 0, 0}, // 배
		{0.7, 0.112 * s, 0.1 * s, 0.01 * s, 0, 0},
		{0.84, 0.108 * s, 0.092 * s, 0.022 * s, 0, 0}, // 어깨·가슴
		{0.95, 0.082 * s, 0.072 * s, 0.01 * s, 0, 0},
		{1, 0.03 * s, 0.03 * s, 0.0, 0, 0},
	}
	m.SetMat(MatSkin) // 짧은 털: 매끈하게(갈기·꼬리만 털 무늬)
	m.Loft(P(-0.3, 0, h+0.1), v3(1, 0, 0), v3(0, 0, 1), 0.6*s, body, 16, 0, coat, false)
	// 가슴 근육: 몸통 앞과 목 아래를 둥글게 잇는다
	m.Ellipsoid(P(0.14, 0, h+0.1), P(0.31, 0, h+0.19), 0.078*s, 12, coat)
	// 목: 어깨에서 머리 뒤(정수리)까지 아치진 굵은 목
	n0, n1 = P(0.2, 0, h+0.15), P(0.35, 0, h+0.38)
	nax := n1.Sub(n0)
	crest := v3(-nax.Z, 0, nax.X).Norm() // 목 위쪽(갈기 쪽)
	m.Loft(n0, nax, crest, nax.Len(), []ring{
		{0, 0.09 * s, 0.064 * s, -0.008 * s, 0, 0},
		{0.3, 0.07 * s, 0.05 * s, 0.004 * s, 0, 0},
		{0.65, 0.052 * s, 0.038 * s, 0.006 * s, 0, 0},
		{1, 0.042 * s, 0.034 * s, 0.002 * s, 0, 0},
	}, 12, 0, coat, false)
	// 머리: 정수리에서 아래 앞으로 내려간 쐐기꼴(볼이 넓고 주둥이가 좁다)
	hd = n1.Add(v3(0.005*s, 0, 0.0))
	muz := hd.Add(v3(0.12*s, 0, -0.1*s))
	hax := muz.Sub(hd)
	throat := v3(-hax.Z, 0, hax.X).Norm().Mul(-1) // 아래턱 쪽
	m.Loft(hd.Add(hax.Norm().Mul(-0.02*s)), hax, throat, hax.Len()+0.02*s, []ring{
		{0, 0.03 * s, 0.03 * s, -0.004 * s, 0, 0},
		{0.18, 0.046 * s, 0.035 * s, 0.006 * s, 0, 0}, // 볼
		{0.45, 0.036 * s, 0.029 * s, 0.002 * s, 0, 0},
		{0.78, 0.03 * s, 0.025 * s, 0.0, 0, 0},
		{0.94, 0.032 * s, 0.027 * s, 0.002 * s, 0, 0}, // 주둥이
		{1, 0.016 * s, 0.016 * s, 0.0, 0, 0},
	}, 12, 0, coat, false)
	// 주둥이 끝은 짙게, 콧구멍·눈·귀
	m.Sphere(muz.X+0.002*s, muz.Y, muz.Z-0.004*s, 0.026*s, 8, coat.Scale(0.62))
	m.SetMat(MatFlat)
	for _, d := range []float64{-1, 1} {
		ns := muz.Add(v3(0.018*s, d*0.012*s, 0.006*s))
		m.Sphere(ns.X, ns.Y, ns.Z, 0.006*s, 5, hexc(0x140e0a))
		e := hd.Add(v3(0.018*s, d*0.03*s, -0.012*s))
		m.Sphere(e.X, e.Y, e.Z, 0.0075*s, 6, hexc(0x0e0a08))
	}
	m.SetMat(MatSkin)
	for _, d := range []float64{-1, 1} {
		eb := hd.Add(v3(-0.012*s, d*0.018*s, 0.022*s))
		m.Loft(eb, v3(-0.15, d*0.25, 1), v3(1, 0, 0), 0.05*s, []ring{{0, 0.011 * s, 0.009 * s, 0, 0, 0}, {0.5, 0.012 * s, 0.009 * s, 0, 0, 0}, {1, 0, 0, 0, 0, 0}}, 8, 0, coat.Scale(0.88), false)
	}
	// 갈기: 목 위 능선에서 한쪽으로 늘어진 털, 앞머리
	m.Begin(1)
	m.SetMat(MatFur)
	m.Surf(10, 3, func(u, v float64) V3 {
		p := lerp3(n0.Add(v3(-0.03*s, 0, 0.02*s)), n1.Add(v3(-0.01*s, 0, 0.0)), u)
		p = p.Add(crest.Mul((0.07 - 0.03*u) * s))
		// v: 능선(0)에서 왼쪽 아래로 늘어진 끝(1)
		w := math.Sin(u*37) * 0.004 * v // 털 다발 물결
		return p.Add(v3(-0.004*s*v+w*s, (0.014+0.032*v)*s, -0.05*v*s*(1-0.3*u)))
	}, mane, false)
	m.Surf(10, 2, func(u, v float64) V3 {
		p := lerp3(n0.Add(v3(-0.03*s, 0, 0.02*s)), n1.Add(v3(-0.01*s, 0, 0.0)), u)
		p = p.Add(crest.Mul((0.072 - 0.03*u) * s))
		return p.Add(v3(0, -0.012*s*(1-v)+0.012*s*v, 0.012*s*(1-v)))
	}, mane.Scale(1.1), false)
	m.Ellipsoid(hd.Add(v3(0.0, 0, 0.03*s)), hd.Add(v3(0.04*s, 0, -0.01*s)), 0.014*s, 6, mane)
	// 꼬리: 뿌리에서 아치를 그리며 내려와 퍼지는 털
	m.Begin(1)
	tw := walk * 0.03
	t0 := P(-0.29, 0, h+0.17)
	t1 := P(-0.35, tw, h+0.08)
	t2 := P(-0.37, tw*1.6, h-0.14)
	m.Loft(t0, t1.Sub(t0), v3(0, 0, 1), t1.Sub(t0).Len(), []ring{{0, 0.02 * s, 0.018 * s, 0, 0, 0}, {1, 0.026 * s, 0.022 * s, 0, 0, 0}}, 8, 0, mane, false)
	m.Loft(t1, t2.Sub(t1), v3(1, 0, 0), t2.Sub(t1).Len(), []ring{{0, 0.026 * s, 0.022 * s, 0, 0, 0}, {0.5, 0.03 * s, 0.024 * s, -0.003 * s, 0, 0.12}, {0.9, 0.022 * s, 0.018 * s, -0.004 * s, 0, 0.18}, {1, 0.004 * s, 0.004 * s, 0, 0, 0}}, 12, 5, mane, false)
	return hd, n0, n1
}

// horseTackHD: 굴레(머리끈·코끈·이마띠), 재갈과 고삐, 안장(앞가지·뒷가지), 뱃대끈, 등자
func horseTackHD(m *Mesh, s, h float64, hd, n0, n1 V3, pc RGB, saddle, draught bool) {
	m.Begin(1)
	m.SetMat(MatFlat)
	strap := hexc(0x3a2414)
	muz := hd.Add(v3(0.12*s, 0, -0.1*s))
	hax := muz.Sub(hd).Norm()
	// 코끈과 이마띠: 머리를 감싸는 고리
	loop := func(c V3, ax V3, r float64) {
		m.LatheAxis(c, ax, 0.008*s, [][2]float64{{0, r}, {1, r}}, 12, strap, false)
	}
	loop(hd.Add(hax.Mul(0.075*s)), hax, 0.033*s)
	loop(hd.Add(v3(0.004*s, 0, 0.012*s)), v3(0.4, 0, -1).Norm(), 0.034*s)
	// 볼끈과 재갈 고리
	for _, d := range []float64{-1, 1} {
		a := hd.Add(v3(0.004*s, d*0.031*s, 0.012*s))
		b := hd.Add(hax.Mul(0.09 * s)).Add(v3(0, d*0.028*s, -0.012*s))
		m.Rod(a, b, 0.004*s, 0.004*s, 3, strap)
		m.SetMat(MatMetal)
		m.Sphere(b.X, b.Y, b.Z, 0.007*s, 5, hexc(0xb0aca0))
		m.SetMat(MatFlat)
		if !draught {
			// 고삐: 재갈에서 기수 손 쪽으로
			m.Rod(b, v3(0.06*s, d*0.05*s, (h+0.24)*s), 0.0035*s, 0.0035*s, 3, strap)
		}
	}
	// 이마 장식(편 색)
	m.SetMat(MatCloth)
	fz := hd.Add(v3(0.03*s, 0, 0.012*s))
	m.Face(pc, fz.Add(v3(0, -0.012*s, 0.012*s)), fz.Add(v3(0, 0.012*s, 0.012*s)), fz.Add(v3(0.016*s, 0, -0.02*s)))
	if !saddle {
		return
	}
	// 안장: 앉는 자리와 높은 앞가지·뒷가지
	leather := hexc(0x5a3a1e)
	m.SetMat(MatPlank)
	seatZ := (h + 0.205) * s
	m.Loft(v3(-0.1*s, 0, seatZ), v3(1, 0, 0), v3(0, 0, 1), 0.2*s, []ring{
		{0, 0.03 * s, 0.072 * s, 0.02 * s, 0, 0},
		{0.12, 0.028 * s, 0.08 * s, 0.006 * s, 0, 0},
		{0.5, 0.022 * s, 0.084 * s, -0.004 * s, 0, 0},
		{0.85, 0.026 * s, 0.078 * s, 0.008 * s, 0, 0},
		{1, 0.034 * s, 0.06 * s, 0.022 * s, 0, 0},
	}, 14, 0, leather, true)
	// 뱃대끈과 등자
	m.SetMat(MatFlat)
	m.LatheAxis(v3(0.03*s, 0, (h+0.1)*s), v3(1, 0, 0), 0.014*s, [][2]float64{{0, 0.114 * s}, {1, 0.114 * s}}, 14, strap, false)
	for _, d := range []float64{-1, 1} {
		top := v3(-0.005*s, d*0.085*s, seatZ)
		st := v3(0.02*s, d*0.135*s, (h+0.03)*s)
		m.Rod(top, st, 0.004*s, 0.004*s, 3, strap)
		m.SetMat(MatMetal)
		m.LatheAxis(st.Add(v3(0, 0, -0.012*s)), v3(0, 1, 0), 0.006*s, [][2]float64{{0, 0.016 * s}, {1, 0.016 * s}}, 8, hexc(0x9a9a9a), false)
		m.SetMat(MatFlat)
	}
}

// camelBodyHD: 단봉낙타. 높은 혹, 길게 휜 목, 굵은 무릎과 넓은 발. 기수 자리를 돌려준다
func camelBodyHD(m *Mesh, walk, s float64) V3 {
	P := func(x, y, z float64) V3 { return v3(x*s, y*s, z*s) }
	coat := hexc(0xc8a46a)
	h := 0.4
	m.SetMat(MatSkin)
	for _, lg := range [][3]float64{{0.15, 0.065, 1}, {0.15, -0.065, -1}, {-0.15, 0.065, -1}, {-0.15, -0.065, 1}} {
		m.Begin(1)
		a := walk * lg[2] * 0.35
		top := P(lg[0], lg[1], h+0.02)
		knee := top.Add(v3(math.Sin(a)*0.2*s, 0, -math.Cos(a)*0.2*s))
		foot := knee.Add(v3(math.Sin(a*0.5)*0.19*s, 0, -math.Cos(a*0.5)*0.19*s))
		if foot.Z < 0.015*s {
			foot.Z = 0.015 * s
		}
		lc := coat.Scale(0.88)
		m.Loft(top, knee.Sub(top), v3(1, 0, 0), knee.Sub(top).Len(), []ring{{0, 0.042 * s, 0.032 * s, 0, 0, 0}, {0.45, 0.03 * s, 0.024 * s, 0, 0, 0}, {1, 0.018 * s, 0.017 * s, 0, 0, 0}}, 10, 0, lc, false)
		m.Sphere(knee.X, knee.Y, knee.Z, 0.024*s, 7, lc.Scale(0.85)) // 굳은살 무릎
		m.Loft(knee, foot.Sub(knee), v3(1, 0, 0), foot.Sub(knee).Len(), []ring{{0, 0.017 * s, 0.016 * s, 0, 0, 0}, {0.6, 0.014 * s, 0.013 * s, 0, 0, 0}, {1, 0.016 * s, 0.015 * s, 0, 0, 0}}, 8, 0, lc, false)
		m.Ellipsoid(v3(foot.X-0.015*s, foot.Y, 0.012*s), v3(foot.X+0.035*s, foot.Y, 0.012*s), 0.022*s, 8, lc.Scale(0.8))
	}
	m.Begin(1)
	m.Loft(P(-0.27, 0, h+0.08), v3(1, 0, 0), v3(0, 0, 1), 0.52*s, []ring{
		{0, 0.02 * s, 0.02 * s, 0.03 * s, 0, 0},
		{0.08, 0.075 * s, 0.07 * s, 0.02 * s, 0, 0},
		{0.3, 0.1 * s, 0.092 * s, 0.0, 0, 0},
		{0.55, 0.11 * s, 0.095 * s, -0.01 * s, 0, 0},
		{0.8, 0.095 * s, 0.085 * s, 0.0, 0, 0},
		{1, 0.04 * s, 0.04 * s, 0.01 * s, 0, 0},
	}, 14, 0, coat, false)
	// 혹
	m.Loft(P(-0.04, 0, h+0.1), v3(0, 0, 1), v3(1, 0, 0), 0.16*s, []ring{{0, 0.11 * s, 0.075 * s, 0, 0, 0}, {0.5, 0.085 * s, 0.06 * s, 0.004 * s, 0, 0}, {0.85, 0.05 * s, 0.035 * s, 0.004 * s, 0, 0}, {1, 0, 0, 0, 0, 0}}, 12, 0, coat.Scale(1.04), false)
	// 안장 천
	m.SetMat(MatCloth)
	for _, d := range []float64{-1, 1} {
		m.Face(hexc(0xa83a2a), P(-0.14, d*0.095, h+0.2), P(0.08, d*0.095, h+0.2), P(0.07, d*0.112, h+0.02), P(-0.13, d*0.112, h+0.02))
	}
	m.SetMat(MatFur)
	// 아래로 처졌다 올라가는 목과 머리
	m.Begin(1)
	n0, n1, n2 := P(0.2, 0, h+0.1), P(0.33, 0, h+0.1), P(0.36, 0, h+0.36)
	m.Loft(n0, n1.Sub(n0), v3(0, 0, 1), n1.Sub(n0).Len(), []ring{{0, 0.06 * s, 0.045 * s, 0, 0, 0}, {1, 0.04 * s, 0.034 * s, 0, 0, 0}}, 10, 0, coat, false)
	m.Sphere(n1.X, n1.Y, n1.Z, 0.04*s, 8, coat)
	m.Loft(n1, n2.Sub(n1), v3(1, 0, 0), n2.Sub(n1).Len(), []ring{{0, 0.04 * s, 0.034 * s, 0, 0, 0}, {1, 0.03 * s, 0.028 * s, 0, 0, 0}}, 10, 0, coat, false)
	hd := n2
	muz := hd.Add(v3(0.13*s, 0, -0.03*s))
	m.Loft(hd.Add(v3(-0.02*s, 0, 0.01*s)), muz.Sub(hd), v3(0, 0, 1), muz.Sub(hd).Len()+0.02*s, []ring{{0, 0.032 * s, 0.03 * s, 0, 0, 0}, {0.3, 0.038 * s, 0.034 * s, 0.004 * s, 0, 0}, {0.75, 0.026 * s, 0.024 * s, -0.004 * s, 0, 0}, {1, 0.02 * s, 0.02 * s, -0.006 * s, 0, 0}}, 10, 0, coat, true)
	m.SetMat(MatFlat)
	for _, d := range []float64{-1, 1} {
		e := hd.Add(v3(0.02*s, d*0.03*s, 0.012*s))
		m.Sphere(e.X, e.Y, e.Z, 0.007*s, 5, hexc(0x140e0a))
		m.SetMat(MatFur)
		m.Ellipsoid(hd.Add(v3(-0.01*s, d*0.025*s, 0.025*s)), hd.Add(v3(-0.02*s, d*0.04*s, 0.045*s)), 0.008*s, 5, coat.Scale(0.9))
		m.SetMat(MatFlat)
	}
	m.SetMat(MatFur)
	m.Rod(P(-0.26, 0, h+0.12), P(-0.3, 0, h-0.08), 0.012*s, 0.006*s, 5, coat.Scale(0.6))
	return P(-0.05, 0, h+0.26)
}

// horseMeshHD: 정밀 말(horseMesh의 정밀 모형 경로). 기수 자리를 돌려준다
func horseMeshHD(m *Mesh, coat RGB, barding bool, pc RGB, walk, s, h float64, leg, mane, hoof RGB) V3 {
	P := func(x, y, z float64) V3 { return v3(x*s, y*s, z*s) }
	// 다리(대각선 걸음): 앞다리 둘, 뒷다리 둘
	for _, lg := range [][3]float64{{0.165, 0.058, 1}, {0.165, -0.058, -1}, {-0.17, 0.06, -1}, {-0.17, -0.06, 1}} {
		m.Begin(1)
		m.SetMat(MatSkin)
		a := walk * lg[2] * 0.38
		horseLegHD(m, P(lg[0], lg[1], h+0.05), s, a, lg[0] > 0, leg, hoof)
	}
	hd, n0, n1 := horseBodyHD(m, coat, mane, s, h, walk)
	m.Begin(1)
	m.SetMat(MatCloth)
	switch {
	case barding && horseKit.lam != (RGB{}):
		lamellarBarding(m, s, h, hd, n0, n1, horseKit.lam, horseKit.lace)
	case barding:
		// 마갑: 몸을 덮어 무릎까지 내려오는 천 + 금색 단, 쇠 머리 덮개
		m.drape(-0.31*s, 0.3*s, (h+0.1)*s, 0.126*s, 0.162*s, 1.75, (h-0.1)*s, pc, hexc(0xd8b040))
		m.SetMat(MatMetal)
		muz := hd.Add(v3(0.12*s, 0, -0.1*s))
		hax := muz.Sub(hd)
		m.Loft(hd.Add(hax.Norm().Mul(-0.025*s)), hax, v3(-hax.Z, 0, hax.X), hax.Len()*0.92, []ring{{0, 0.036 * s, 0.038 * s, 0.004 * s, 0, 0}, {0.3, 0.044 * s, 0.04 * s, 0.006 * s, 0, 0}, {0.8, 0.034 * s, 0.03 * s, 0.006 * s, 0, 0}, {1, 0.028 * s, 0.026 * s, 0.004 * s, 0, 0}}, 12, 0, hexc(0xb8b8c0), false)
	case horseKit.draught:
		// 수레 끄는 말: 가슴걸이·뱃대끈, (있으면) 등덮개와 머리 깃털
		m.SetMat(MatFlat)
		strap := hexc(0x5a3a1e)
		if horseKit.trap != (RGB{}) {
			m.SetMat(MatCloth)
			m.drape(-0.12*s, 0.14*s, (h+0.1)*s, 0.118*s, 0.118*s, 1.25, (h+0.0)*s, horseKit.trap, hexc(0xe0c050))
			m.SetMat(MatFlat)
		}
		m.Rod(P(0.3, -0.07, h+0.13), P(0.3, 0.07, h+0.13), 0.012*s, 0.012*s, 4, strap)
		for _, sd := range []float64{-1, 1} {
			m.Rod(P(0.3, sd*0.07, h+0.13), P(0.1, sd*0.105, h+0.16), 0.009*s, 0.009*s, 4, strap)
		}
		m.LatheAxis(P(0.06, 0, h+0.1), v3(1, 0, 0), 0.014*s, [][2]float64{{0, 0.112 * s}, {1, 0.112 * s}}, 12, strap, false)
		if horseKit.plume != (RGB{}) {
			m.Rod(hd.Add(v3(-0.01*s, 0, 0.03*s)), hd.Add(v3(-0.03*s, 0, 0.13*s)), 0.012*s, 0.022*s, 5, horseKit.plume)
		}
	default:
		// 안장 깔개
		m.drape(-0.11*s, 0.09*s, (h+0.1)*s, 0.116*s, 0.126*s, 1.2, (h+0.05)*s, pc, hexc(0xe0c050))
		if horseKit.tassel {
			eaTack(m, s, h)
		}
	}
	horseTackHD(m, s, h, hd, n0, n1, pc, !horseKit.draught, horseKit.draught)
	m.SetMat(MatFlat)
	return P(-0.01, 0, h+0.23)
}

// elephantBodyHD: 코끼리. 기둥 같은 다리와 발톱, 둥근 등, 솟은 이마, 펄럭이는 큰 귀, 마디진 코, 휜 엄니
func elephantBodyHD(m *Mesh, walk, s, h float64, skin RGB) {
	P := func(x, y, z float64) V3 { return v3(x*s, y*s, z*s) }
	skin = skin.Scale(0.9)
	m.SetMat(MatSkin)
	for _, lg := range [][3]float64{{0.2, 0.125, 1}, {0.2, -0.125, -1}, {-0.22, 0.125, -1}, {-0.22, -0.125, 1}} {
		m.Begin(1)
		m.SetMat(MatSkin)
		a := walk * lg[2] * 0.22
		top := P(lg[0], lg[1], h+0.04)
		knee := top.Add(v3(math.Sin(a)*0.24*s, 0, -math.Cos(a)*0.24*s))
		bend := math.Max(0, -a*lg[2]) * 0.0
		foot := knee.Add(v3(math.Sin(a+bend)*(h-0.2)*s, 0, -math.Cos(a+bend)*(h-0.2)*s))
		foot.Z = math.Max(0, foot.Z)
		lc := skin.Scale(0.92)
		m.Loft(top, knee.Sub(top), v3(1, 0, 0), knee.Sub(top).Len(), []ring{{0, 0.085 * s, 0.075 * s, 0, 0, 0}, {0.6, 0.07 * s, 0.064 * s, 0, 0, 0}, {1, 0.062 * s, 0.058 * s, 0, 0, 0}}, 12, 0, lc, false)
		m.Sphere(knee.X, knee.Y, knee.Z, 0.062*s, 9, lc)
		m.Loft(knee, foot.Sub(knee), v3(1, 0, 0), foot.Sub(knee).Len(), []ring{{0, 0.06 * s, 0.056 * s, 0, 0, 0}, {0.7, 0.056 * s, 0.054 * s, 0, 0, 0}, {0.92, 0.066 * s, 0.064 * s, 0, 0, 0}, {1, 0.068 * s, 0.066 * s, 0, 0, 0}}, 12, 0, lc, true)
		m.SetMat(MatFlat)
		for _, t := range []float64{-0.6, 0, 0.6} {
			m.Ellipsoid(v3(foot.X+0.05*s, foot.Y+t*0.04*s, foot.Z+0.008*s), v3(foot.X+0.06*s, foot.Y+t*0.042*s, foot.Z+0.03*s), 0.013*s, 6, hexc(0xe8e0d0))
		}
	}
	m.Begin(1)
	m.SetMat(MatSkin)
	// 몸통: 엉덩이에서 어깨까지, 등이 둥글게 솟고 배가 처진다
	m.Loft(P(-0.38, 0, h+0.16), v3(1, 0, 0), v3(0, 0, 1), 0.68*s, []ring{
		{0, 0.06 * s, 0.06 * s, 0.02 * s, 0, 0},
		{0.06, 0.17 * s, 0.17 * s, 0.01 * s, 0, 0},
		{0.25, 0.235 * s, 0.215 * s, 0.0, 0, 0},
		{0.55, 0.245 * s, 0.225 * s, -0.01 * s, 0, 0},
		{0.82, 0.235 * s, 0.205 * s, 0.01 * s, 0, 0},
		{1, 0.16 * s, 0.15 * s, 0.03 * s, 0, 0},
	}, 18, 0, skin, false)
	// 머리: 솟은 이마와 볼, 앞으로 숙인 얼굴
	m.Begin(1)
	hc := P(0.39, 0, h+0.28)
	m.Loft(P(0.26, 0, h+0.27), v3(1, 0, -0.35), v3(0, 0, 1), 0.27*s, []ring{
		{0, 0.15 * s, 0.13 * s, 0.0, 0, 0},
		{0.35, 0.165 * s, 0.135 * s, 0.03 * s, 0, 0},
		{0.7, 0.13 * s, 0.11 * s, 0.03 * s, 0, 0},
		{0.9, 0.08 * s, 0.075 * s, 0.0, 0, 0},
		{1, 0.055 * s, 0.055 * s, -0.01 * s, 0, 0},
	}, 16, 0, skin, false)
	// 귀: 머리 옆에 붙은 두꺼운 부채(가장자리가 휜다)
	for _, d := range []float64{-1, 1} {
		ec := hc.Add(v3(-0.07*s, d*0.14*s, -0.03*s))
		m.Surf(8, 6, func(u, v float64) V3 {
			a := (u - 0.5) * math.Pi
			r := (0.04 + 0.12*v)
			sw := math.Sin(walk*math.Pi) * 0.01
			return ec.Add(v3((-math.Abs(math.Sin(a))*0.03-0.06*v-sw*v)*s, d*(0.01+0.035*v+0.02*math.Cos(a)*v)*s, math.Sin(a)*r*s-0.04*v*s))
		}, skin.Scale(0.88), false)
	}
	// 코: 이마에서 아래로 굽어 내려오는 마디진 관(끝은 살짝 말림)
	tr := []V3{P(0.5, 0, h+0.22), P(0.58, 0, h+0.08), P(0.61, 0, h-0.08), P(0.62+walk*0.02, 0, h-0.24), P(0.6+walk*0.03, 0, h-0.33)}
	for i := 0; i+1 < len(tr); i++ {
		r0 := 0.062 - float64(i)*0.011
		r1 := r0 - 0.011
		ax := tr[i+1].Sub(tr[i])
		m.Loft(tr[i], ax, v3(1, 0, 0), ax.Len(), []ring{{0, r0 * s, r0 * s * 0.95, 0, 0, 0.04}, {0.5, (r0 + r1) / 2 * s, (r0 + r1) / 2 * s * 0.95, 0, 0, 0.04}, {1, r1 * s, r1 * s * 0.95, 0, 0, 0.04}}, 12, 6, skin.Scale(0.96-0.02*float64(i)), false)
		m.Sphere(tr[i+1].X, tr[i+1].Y, tr[i+1].Z, r1*s, 8, skin.Scale(0.95-0.02*float64(i)))
	}
	// 눈, 엄니(아래로 나왔다 앞으로 휜다)
	m.SetMat(MatFlat)
	for _, d := range []float64{-1, 1} {
		e := hc.Add(v3(0.06*s, d*0.105*s, 0.02*s))
		m.Sphere(e.X, e.Y, e.Z, 0.01*s, 6, hexc(0x1a1410))
		t0 := P(0.47, d*0.065, h+0.15)
		t1 := P(0.56, d*0.085, h+0.05)
		t2 := P(0.66, d*0.09, h+0.07)
		m.Rod(t0, t1, 0.022*s, 0.016*s, 8, hexc(0xf0ead8))
		m.Rod(t1, t2, 0.016*s, 0.005*s, 8, hexc(0xf0ead8))
	}
	// 꼬리
	m.SetMat(MatSkin)
	m.Rod(P(-0.37, 0, h+0.22), P(-0.43, 0, h-0.06), 0.015*s, 0.008*s, 6, skin.Scale(0.8))
	m.SetMat(MatFur)
	m.Ellipsoid(P(-0.43, 0, h-0.04), P(-0.44, 0, h-0.12), 0.012*s, 6, hexc(0x2a2420))
}
