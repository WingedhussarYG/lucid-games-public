package main

import "math"

// 6.0.0 대기념물 세밀화 — 묶음 B(북·동유럽): 고트, 바이킹, 훈, 마자르, 슬라브, 불가르, 리투아니아,
// 보헤미아, 폴란드, 데인, 바랑인. 실제 유적의 평면·탑 배치·창 리듬·재질을 기준으로 다시 짰다.
// 좌표는 바닥 5×5칸, 보이는 면은 +x(오른쪽 앞)와 +y(왼쪽 앞, 볕 드는 쪽)다.

func init() {
	wonderFine60["gothia"] = gothsWonderB60
	wonderFine60["norse"] = vikingsWonderB60
	wonderFine60["hunnic"] = hunsWonderB60
	wonderFine60["hungary"] = magyarsWonderB60
	wonderFine60["slavia"] = slavsWonderB60
	wonderFine60["bulgaria"] = bulgariansWonderB60
	wonderFine60["lithuania"] = lithuaniansWonderB60
	wonderFine60["bohemia"] = bohemiansWonderB60
	wonderFine60["poland"] = polesWonderB60
	wonderFine60["denmark"] = danesWonderB60
	wonderFine60["rusnorse"] = varangiansWonderB60
}

// ---- 공통 도우미 ----

// wallB60: 벽면 좌표계. o는 벽 아래 기준점, u는 벽을 따라가는 수평 단위 벡터, n은 바깥 법선.
type wallB60 struct{ o, u, n V3 }

// p: 벽을 따라 s, 높이 z, 바깥으로 out만큼 나간 점
func (w wallB60) p(s, z, out float64) V3 {
	return v3(w.o.X+w.u.X*s+w.n.X*out, w.o.Y+w.u.Y*s+w.n.Y*out, w.o.Z+z)
}

// wallXB60: x 평면의 +x 면(s는 y 좌표), wallYB60: y 평면의 +y 면(s는 x 좌표)
func wallXB60(x, z float64) wallB60 { return wallB60{v3(x, 0, z), v3(0, 1, 0), v3(1, 0, 0)} }
func wallYB60(y, z float64) wallB60 { return wallB60{v3(0, y, z), v3(1, 0, 0), v3(0, 1, 0)} }

// wallAB60: (cx, cy)에서 ang 방향으로 r만큼 떨어진 면(둥근 몸·다각 몸의 한 면, s=0이 가운데)
func wallAB60(cx, cy, r, ang, z float64) wallB60 {
	c, s := math.Cos(ang), math.Sin(ang)
	return wallB60{v3(cx+c*r, cy+s*r, z), v3(-s, c, 0), v3(c, s, 0)}
}

// archB60: 창·문 윤곽(왼쪽 아래부터). kind 0 네모, 1 반원 아치, 2 뾰족 아치, 3 낮은 활꼴
func archB60(w wallB60, s, z0, wd, h, out float64, kind int) []V3 {
	hw := wd / 2
	pts := []V3{w.p(s-hw, z0, out), w.p(s+hw, z0, out)}
	switch kind {
	case 1:
		zs := math.Max(z0, z0+h-hw)
		for i := 0; i <= 6; i++ {
			a := math.Pi * float64(i) / 6
			pts = append(pts, w.p(s+hw*math.Cos(a), zs+(z0+h-zs)*math.Sin(a), out))
		}
	case 2:
		rise := math.Min(h, wd*.866)
		zs := z0 + h - rise
		for i := 0; i <= 3; i++ {
			a := math.Pi / 3 * float64(i) / 3
			pts = append(pts, w.p(s-hw+wd*math.Cos(a), zs+rise/.866*math.Sin(a), out))
		}
		for i := 2; i >= 0; i-- {
			a := math.Pi / 3 * float64(i) / 3
			pts = append(pts, w.p(s+hw-wd*math.Cos(a), zs+rise/.866*math.Sin(a), out))
		}
	case 3:
		rise := math.Min(h, wd*.22)
		zs := z0 + h - rise
		for i := 0; i <= 4; i++ {
			a := math.Pi * float64(i) / 4
			pts = append(pts, w.p(s+hw*math.Cos(a), zs+rise*math.Sin(a), out))
		}
	default:
		pts = append(pts, w.p(s+hw, z0+h, out), w.p(s-hw, z0+h, out))
	}
	return pts
}

// winB60: 벽에서 조금 띄운 창·문(무늬 없는 면)
func winB60(m *Mesh, w wallB60, s, z0, wd, h float64, kind int, c RGB) {
	om := m.SetMat(MatFlat)
	m.Face(c, archB60(w, s, z0, wd, h, .012, kind)...)
	m.SetMat(om)
}

// winFB60: 테두리(fr 두께)를 두른 창
func winFB60(m *Mesh, w wallB60, s, z0, wd, h, fr float64, kind int, frame, glass RGB) {
	om := m.SetMat(MatFlat)
	m.Face(frame, archB60(w, s, z0-fr*.5, wd+2*fr, h+fr*1.5, .009, kind)...)
	m.Face(glass, archB60(w, s, z0, wd, h, .018, kind)...)
	m.SetMat(om)
}

// glowWinB60: 불빛이 새는 창
func glowWinB60(m *Mesh, w wallB60, s, z0, wd, h float64, kind int, c RGB) {
	om := m.SetMat(MatFlat)
	m.Glow(c, archB60(w, s, z0, wd, h, .014, kind)...)
	m.SetMat(om)
}

// bandB60: 벽면에 붙인 가로 띠(s0~s1, z0~z1)
func bandB60(m *Mesh, w wallB60, s0, s1, z0, z1, out float64, c RGB) {
	m.Face(c, w.p(s0, z0, out), w.p(s1, z0, out), w.p(s1, z1, out), w.p(s0, z1, out))
}

// archWallB60: 벽 판(s0~s1, z0~z1)에 아치 구멍(가운데 cs, 폭 wd, 높이 h)을 실제로 뚫는다.
// depth만큼 들어간 문틀 면(reveal)과 안벽(back)을 만든다. through면 안벽 없이 뚫린 통로.
func archWallB60(m *Mesh, w wallB60, s0, s1, z0, z1, cs, wd, h, depth float64, kind int, wall, reveal, back RGB, through bool) {
	defer m.primBegin().primEnd()
	o := archB60(w, cs, z0, wd, h, 0, kind)
	hw := wd / 2
	if cs-hw > s0+1e-6 {
		m.Face(wall, w.p(s0, z0, 0), w.p(cs-hw, z0, 0), w.p(cs-hw, z1, 0), w.p(s0, z1, 0))
	}
	if s1 > cs+hw+1e-6 {
		m.Face(wall, w.p(cs+hw, z0, 0), w.p(s1, z0, 0), w.p(s1, z1, 0), w.p(cs+hw, z1, 0))
	}
	top := w.o.Z + z1
	for i := 2; i < len(o)-1; i++ {
		a, b := o[i], o[i+1]
		m.Face(wall, a, b, v3(b.X, b.Y, top), v3(a.X, a.Y, top))
	}
	d := w.n.Mul(-depth)
	if depth > 1e-6 {
		for i := 1; i < len(o); i++ {
			j := (i + 1) % len(o)
			m.Face(reveal, o[i], o[j], o[j].Add(d), o[i].Add(d))
		}
	}
	if !through {
		bp := make([]V3, len(o))
		for i := range o {
			bp[i] = o[i].Add(d)
		}
		m.Face(back, bp...)
	}
}

// polyB60: 정다각 기둥·뿔대(a0는 첫 꼭짓점 각도, r1이 0이면 뿔). 면마다 평평하게 칠한다.
func polyB60(m *Mesh, cx, cy, z0, z1, r0, r1 float64, n int, a0 float64, c RGB, cap bool) {
	defer m.primBegin().primEnd()
	pt := func(i int, r, z float64) V3 {
		a := a0 + 2*math.Pi*float64(i)/float64(n)
		return v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, z)
	}
	var topPts []V3
	for i := 0; i < n; i++ {
		if r1 < 1e-6 {
			m.Face(c, pt(i, r0, z0), pt(i+1, r0, z0), v3(cx, cy, z1))
		} else {
			m.Face(c, pt(i, r0, z0), pt(i+1, r0, z0), pt(i+1, r1, z1), pt(i, r1, z1))
			topPts = append(topPts, pt(i, r1, z1))
		}
	}
	if cap && len(topPts) > 0 {
		m.Face(c.Scale(1.05), topPts...)
	}
}

// sqB60: 네모 뿔대(반변 h0 → h1). 탑 몸·달개지붕·첨탑에 쓴다
func sqB60(m *Mesh, cx, cy, z0, z1, h0, h1 float64, c RGB, cap bool) {
	polyB60(m, cx, cy, z0, z1, h0*math.Sqrt2, h1*math.Sqrt2, 4, math.Pi/4, c, cap)
}

// oboxB60: (cx, cy) 중심, ang 방향 반길이 hl, 직각 방향 반폭 hw인 돌린 상자
func oboxB60(m *Mesh, cx, cy, z0, z1, hl, hw, ang float64, side, top RGB) {
	defer m.primBegin().primEnd()
	c, s := math.Cos(ang), math.Sin(ang)
	q := func(a, b, z float64) V3 { return v3(cx+c*a-s*b, cy+s*a+c*b, z) }
	k := [4][2]float64{{-hl, -hw}, {hl, -hw}, {hl, hw}, {-hl, hw}}
	m.Face(top, q(k[0][0], k[0][1], z1), q(k[1][0], k[1][1], z1), q(k[2][0], k[2][1], z1), q(k[3][0], k[3][1], z1))
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		m.Face(side, q(k[i][0], k[i][1], z0), q(k[j][0], k[j][1], z0), q(k[j][0], k[j][1], z1), q(k[i][0], k[i][1], z1))
	}
}

// skirtB60: 네모 둘레의 달개지붕(바깥 테두리 z0에서 안쪽으로 in만큼 들어가며 h만큼 오른다).
// bands 단으로 나눠 단마다 밝기를 달리해 너와·기와 줄을 낸다
func skirtB60(m *Mesh, x0, y0, x1, y1, z0, in, h float64, bands int, c RGB) {
	defer m.primBegin().primEnd()
	for b := 0; b < bands; b++ {
		t0, t1 := float64(b)/float64(bands), float64(b+1)/float64(bands)
		a0, a1 := in*t0, in*t1
		za, zb := z0+h*t0, z0+h*t1
		cc := c.Scale(1 - .07*float64(b%2))
		p := func(a, z float64) [4]V3 {
			return [4]V3{v3(x0+a, y0+a, z), v3(x1-a, y0+a, z), v3(x1-a, y1-a, z), v3(x0+a, y1-a, z)}
		}
		lo, hi := p(a0, za), p(a1, zb)
		for i := 0; i < 4; i++ {
			j := (i + 1) % 4
			m.Face(cc, lo[i], lo[j], hi[j], hi[i])
		}
	}
	// 처마 끝 두께
	e := c.Scale(.6)
	k := [4]V3{v3(x0, y0, z0), v3(x1, y0, z0), v3(x1, y1, z0), v3(x0, y1, z0)}
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		m.Face(e, k[i], k[j], k[j].Add(v3(0, 0, -.03)), k[i].Add(v3(0, 0, -.03)))
	}
}

// crossB60: 십자가. 가로대는 화면에서 가로로 보이는 방향으로 둔다. orth면 정교회 팔단 십자가
func crossB60(m *Mesh, x, y, z, h float64, c RGB, orth bool) {
	om := m.SetMat(MatFlat)
	defer m.SetMat(om)
	r := math.Max(.011, h*.045)
	m.Rod(v3(x, y, z), v3(x, y, z+h), r, r, 4, c)
	d := v3(.7071, -.7071, 0)
	bar := func(zz, l, tilt float64) {
		m.Rod(v3(x, y, zz+tilt).Sub(d.Mul(l)), v3(x, y, zz-tilt).Add(d.Mul(l)), r*.9, r*.9, 4, c)
	}
	if orth {
		bar(z+h*.62, h*.3, 0)
		bar(z+h*.84, h*.15, 0)
		bar(z+h*.32, h*.2, h*.07)
		return
	}
	bar(z+h*.68, h*.3, 0)
}

// finialB60: 꼭대기 장식(가는 대와 구슬)
func finialB60(m *Mesh, x, y, z, h float64, c RGB) {
	om := m.SetMat(MatMetal)
	m.Rod(v3(x, y, z), v3(x, y, z+h), .012, .008, 4, c)
	m.Sphere(x, y, z+h*.55, h*.16, 5, c)
	m.SetMat(om)
}

// treeB60: 뾰족한 나무(사이프러스·가문비). 바닥 장식용
func treeB60(m *Mesh, x, y, h, r float64, leaf RGB) {
	om := m.SetMat(MatBark)
	m.Rod(v3(x, y, 0), v3(x, y, h*.25), r*.18, r*.14, 5, hexc(0x5a4632))
	m.SetMat(MatLeaf)
	m.Lathe(x, y, h*.12, h*.88, [][2]float64{{0, r * .45}, {.18, r}, {.5, r * .8}, {.8, r * .4}, {1, 0}}, 7, leaf, false)
	m.SetMat(om)
}

// statueB60: 작은 입상(몸통과 머리)
func statueB60(m *Mesh, x, y, z, h float64, c RGB) {
	m.Lathe(x, y, z, h*.8, [][2]float64{{0, h * .13}, {.45, h * .12}, {.6, h * .15}, {.85, h * .2}, {.93, h * .17}, {1, h * .07}}, 6, c, true)
	m.Sphere(x, y, z+h*.9, h*.11, 5, c.Scale(1.04))
}

// reliefB60: 부조 판(테두리, 바탕, 사람 꼴 n개)
func reliefB60(m *Mesh, w wallB60, s0, s1, z0, z1 float64, frame, base RGB, n int) {
	om := m.SetMat(MatFlat)
	defer m.SetMat(om)
	bandB60(m, w, s0, s1, z0, z1, .008, frame)
	f := math.Min(.03, (s1-s0)*.08)
	bandB60(m, w, s0+f, s1-f, z0+f, z1-f, .016, base)
	hh := z1 - z0 - 2*f
	for i := 0; i < n; i++ {
		s := s0 + f + (s1-s0-2*f)*(float64(i)+.5)/float64(n)
		wd := (s1 - s0 - 2*f) / float64(n) * .62
		h := hh * (.72 + .12*float64((i*7)%3)/2)
		m.Face(base.Scale(1.2), archB60(w, s, z0+f, wd, h, .024, 1)...)
	}
}

// ---- 고트: 테오도리크 영묘 ----

// gothsWonderB60: 라벤나의 테오도리크 영묘(520년경).
// 이스트리아 석회암 마름돌로 쌓은 십각형 2층: 아래층은 면마다 깊은 반원 아치 벽감(맞물린 홍예석),
// 위층은 물러앉은 십각형 위에 둥근 고리 벽과 집게 무늬 띠, 지름 약 11m의 통돌 지붕과 둘레의 손잡이 돌기 12개.
func gothsWonderB60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.5
	const n = 10
	st := hexc(0xdcd5c2)
	stD := st.Scale(.84)
	dark := hexc(0x2c2822)
	a0 := math.Pi / 4 // 문이 난 면이 앞(+x+y)을 본다
	step := 2 * math.Pi / n

	// 잔디 뜰과 둥근 포장, 문 앞 길
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .05, hexc(0x6f8a4a), hexc(0x7c9a54))
	m.SetMat(MatCut)
	m.Lathe(cx, cy, .05, .05, [][2]float64{{0, 2.22}, {1, 2.18}}, 24, hexc(0xb4ad9c), true)
	m.Lathe(cx, cy, .1, .04, [][2]float64{{0, 1.86}, {1, 1.84}}, 24, hexc(0xc4bdaa), true)
	m.SetMat(MatFlat)
	m.Face(hexc(0xbdb49c), v3(3.86, 4.22, .052), v3(4.22, 3.86, .052), v3(4.9, 4.54, .052), v3(4.9, 4.9, .052), v3(4.54, 4.9, .052))

	// 아래층: 십각형, 면마다 깊은 아치 벽감
	m.Begin(1)
	m.SetMat(MatCut)
	const z1, h1 = .14, 1.2
	r1 := 1.6
	ap1 := r1 * math.Cos(math.Pi/n)
	fw1 := 2 * r1 * math.Sin(math.Pi/n)
	polyB60(m, cx, cy, z1-.04, z1+.08, r1+.06, r1+.05, n, a0-step/2, stD, true)
	const nw, nh, nd = .52, .86, .24
	for k := 0; k < n; k++ {
		a := a0 + step*float64(k)
		w := wallAB60(cx, cy, ap1, a, z1)
		archWallB60(m, w, -fw1/2, fw1/2, 0, h1, 0, nw, nh, nd, 1, st.Scale(1-.03*float64(k%2)), stD, st.Scale(.66), false)
		// 맞물린 홍예석 줄눈과 홍예 받침 띠
		m.SetMat(MatFlat)
		zs := nh - nw/2
		for i := 0; i < 9; i++ {
			t0, t1 := math.Pi*float64(i)/9, math.Pi*float64(i+1)/9
			ra, rb := nw/2, nw/2+ternF(i%2 == 0, .15, .11)
			m.Face(st.Scale(ternF(i%2 == 0, 1.08, .88)), w.p(math.Cos(t0)*ra, zs+math.Sin(t0)*ra, .008), w.p(math.Cos(t1)*ra, zs+math.Sin(t1)*ra, .008),
				w.p(math.Cos(t1)*rb, zs+math.Sin(t1)*rb, .008), w.p(math.Cos(t0)*rb, zs+math.Sin(t0)*rb, .008))
		}
		for _, sd := range []float64{-1, 1} {
			bandB60(m, w, sd*nw/2, sd*fw1/2, zs-.035, zs+.02, .009, st.Scale(1.07))
		}
		for _, zz := range []float64{.2, .42, .98} {
			for _, sd := range []float64{-1, 1} {
				bandB60(m, w, sd*nw/2, sd*fw1/2, zz-.006, zz+.006, .007, stD.Scale(.86))
			}
		}
		bandB60(m, w, -fw1/2, fw1/2, 1.06, 1.072, .007, stD.Scale(.86))
		// 벽감 안: 정면은 청동 문, 나머지는 좁은 채광 구멍
		wb := wallAB60(cx, cy, ap1-nd, a, z1)
		if k == 0 {
			winFB60(m, wb, 0, 0, .3, .62, .035, 0, st.Scale(.95), hexc(0x4a3a26))
			bandB60(m, wb, -.006, .006, 0, .62, .022, hexc(0x2a2016))
		} else {
			winB60(m, wb, 0, .34, .07, .26, 0, dark)
		}
		m.SetMat(MatCut)
	}
	// 층 사이 돌림띠와 테라스
	polyB60(m, cx, cy, z1+h1-.02, z1+h1+.07, r1+.04, r1+.06, n, a0-step/2, st.Scale(1.04), true)
	// 문 앞 계단
	for i := 0; i < 3; i++ {
		f := float64(i)
		oboxB60(m, cx+(ap1+.1+.09*f)*.7071, cy+(ap1+.1+.09*f)*.7071, .05, z1+.02-.035*f, .09, .34, a0, stD, st)
	}

	// 위층: 물러앉은 십각형(얕은 장식 벽감), 그 위 둥근 고리 벽
	m.Begin(2)
	z2 := z1 + h1 + .07
	const h2 = .72
	r2 := 1.28
	ap2 := r2 * math.Cos(math.Pi/n)
	fw2 := 2 * r2 * math.Sin(math.Pi/n)
	polyB60(m, cx, cy, z2, z2+h2, r2, r2, n, a0-step/2, st, false)
	for k := 0; k < n; k++ {
		a := a0 + step*float64(k)
		w := wallAB60(cx, cy, ap2, a, z2)
		m.SetMat(MatFlat)
		// 모서리 벽기둥과 위쪽 띠
		for _, sd := range []float64{-1, 1} {
			bandB60(m, w, sd*fw2/2, sd*(fw2/2-.055), 0, h2, .008, st.Scale(1.07))
		}
		bandB60(m, w, -fw2/2, fw2/2, h2-.1, h2-.05, .012, st.Scale(1.08))
		if k == 0 {
			// 위층 문(네모 문틀)
			winFB60(m, w, 0, .02, .26, .5, .04, 0, st.Scale(1.1), hexc(0x3a2e22))
		} else {
			// 사라진 회랑의 흔적: 두 칸 얕은 벽감과 반달 창
			for _, sd := range []float64{-1, 1} {
				m.Face(st.Scale(.83), archB60(w, sd*.17, .08, .2, .46, .009, 1)...)
				m.Face(st.Scale(.7), archB60(w, sd*.17, .36, .12, .1, .016, 1)...)
			}
			m.Face(st.Scale(.76), w.p(-.035, .56, .009), w.p(.035, .56, .009), w.p(0, .5, .009))
		}
		m.SetMat(MatCut)
	}
	z3 := z2 + h2
	m.Lathe(cx, cy, z3-.02, .06, [][2]float64{{0, 1.27}, {1, 1.3}}, 20, st.Scale(1.05), true)
	const h3 = .36
	m.Cylinder(cx, cy, z3+.04, h3, 1.2, 20, st.Scale(.98))
	for k := 0; k < n; k++ {
		a := a0 + step*float64(k)
		w := wallAB60(cx, cy, 1.2*math.Cos(math.Pi/20), a, z3+.04)
		winB60(m, w, 0, .1, .07, .17, 0, dark)
	}
	// 집게 무늬 띠(창첸프리스)
	z4 := z3 + .04 + h3
	m.Lathe(cx, cy, z4, .13, [][2]float64{{0, 1.25}, {1, 1.25}}, 40, st.Scale(1.05), true)
	m.SetMat(MatFlat)
	for j := 0; j < 40; j++ {
		a := (float64(j) + .5) * 2 * math.Pi / 40
		if math.Cos(a-math.Pi/4) < -.2 {
			continue // 뒤쪽은 보이지 않는다
		}
		w := wallAB60(cx, cy, 1.25*math.Cos(math.Pi/40), a, z4)
		m.Face(stD.Scale(.62), w.p(-.05, .11, .008), w.p(.05, .11, .008), w.p(.012, .03, .008), w.p(-.012, .03, .008))
	}

	// 지붕 아래 까치발 줄
	m.SetMat(MatCut)
	for j := 0; j < 30; j++ {
		a := (float64(j) + .5) * 2 * math.Pi / 30
		oboxB60(m, cx+math.Cos(a)*1.27, cy+math.Sin(a)*1.27, z4+.07, z4+.14, .035, .04, a, st.Scale(.9), st)
	}

	// 통돌 지붕: 얕은 접시 꼴, 둘레에 구멍 뚫린 손잡이 돌기 12개, 꼭대기 원반, 갈라진 금
	m.Begin(3)
	m.SetMat(MatCut)
	z5 := z4 + .13
	roof := hexc(0xcfc8b6)
	prof := [][2]float64{{0, 1.33}, {.12, 1.36}, {.26, 1.3}, {.46, 1.12}, {.66, .86}, {.83, .55}, {.95, .28}, {1, .22}}
	const hd = .52
	m.Lathe(cx, cy, z5, hd, prof, 24, roof, true)
	m.Lathe(cx, cy, z5+hd, .035, [][2]float64{{0, .2}, {1, .17}}, 12, roof.Scale(1.05), true)
	for j := 0; j < 12; j++ {
		a := (float64(j) + .5) * 2 * math.Pi / 12
		px, py := cx+math.Cos(a)*1.25, cy+math.Sin(a)*1.25
		oboxB60(m, px, py, z5+.1, z5+.3, .09, .055, a, roof.Scale(.95), roof.Scale(1.06))
		// 밧줄 구멍
		m.SetMat(MatFlat)
		for _, sd := range []float64{-1, 1} {
			w := wallAB60(px, py, .055, a+sd*math.Pi/2, z5+.1)
			winB60(m, w, 0, .07, .06, .07, 1, dark)
		}
		m.SetMat(MatCut)
	}
	m.SetMat(MatFlat)
	var prev V3
	for i := 0; i <= 5; i++ {
		t := float64(i) / 5
		a := 1.15 + .12*math.Sin(t*7)
		// 지붕 단면을 따라 올라가는 금
		k := 1 + t*4.6
		i0 := int(k)
		f := k - float64(i0)
		r := prof[i0][1]*(1-f) + prof[i0+1][1]*f
		z := z5 + hd*(prof[i0][0]*(1-f)+prof[i0+1][0]*f)
		p := v3(cx+math.Cos(a)*(r+.008), cy+math.Sin(a)*(r+.008), z+.01)
		if i > 0 {
			m.Rod(prev, p, .008, .008, 3, hexc(0x5a5446))
		}
		prev = p
	}

	// 움푹한 뜰을 두른 낮은 돌담(앞쪽은 트였다), 사이프러스, 깃발
	m.Begin(1)
	m.SetMat(MatStone)
	for i := 0; i < 28; i++ {
		a := 2 * math.Pi * (float64(i) + .5) / 28
		if math.Cos(a-math.Pi/4) > .93 {
			continue
		}
		oboxB60(m, cx+math.Cos(a)*2.2, cy+math.Sin(a)*2.2, .05, .24, .05, .25, a, hexc(0xa39d8c), hexc(0xb3ad9c))
	}
	for _, p := range [][3]float64{{4.45, .55, 1.5}, {4.6, 1.15, 1.15}, {.55, 4.45, 1.5}, {1.15, 4.6, 1.15}, {.45, 3.75, 1.3}, {3.75, .45, 1.3}, {.4, .4, 1.4}} {
		treeB60(m, p[0], p[1], p[2], .17, hexc(0x355a34))
	}
	// 뜰에 놓인 옛 석관 조각
	m.SetMat(MatCut)
	m.Box(3.55, 4.28, .05, 3.95, 4.46, .2, stD, st)
	m.Box(4.3, 3.5, .05, 4.46, 3.86, .17, stD, st)
	m.Begin(3)
	m.Flag(4.7, 3.35, .05, 1.2, pc)
}

// ---- 바이킹: 보르군 목조 교회 ----

// dragonB60: 용마루 끝에서 치켜든 용머리 장식(p에서 (dx, dy) 방향으로 뻗는다)
func dragonB60(m *Mesh, p V3, dx, dy, s float64, c RGB) {
	q := func(a, z float64) V3 { return v3(p.X+dx*a*s, p.Y+dy*a*s, p.Z+z*s) }
	m.Rod(q(-.04, -.01), q(.12, .07), .028*s, .024*s, 4, c)
	m.Rod(q(.12, .07), q(.22, .2), .024*s, .02*s, 4, c)
	m.Rod(q(.22, .2), q(.34, .25), .026*s, .012*s, 4, c)
	m.Rod(q(.3, .25), q(.24, .34), .012*s, .004*s, 3, c) // 볏
	m.Rod(q(.34, .25), q(.42, .2), .008*s, .004*s, 3, c) // 혀
}

// vikingsWonderB60: 노르웨이 보르군 목조 교회(1180년경).
// 타르를 먹인 검은 나무, 너와를 인 여섯 단 지붕(회랑 달개지붕 → 측랑 지붕 → 가파른 신랑 맞배 → 세 단 용마루 탑),
// 신랑 박공의 용머리와 아래 박공의 십자가, 서·남쪽 박공 현관, 동쪽 성단소와 둥근 제단부의 고깔 탑, 따로 선 종각.
func vikingsWonderB60(m *Mesh, civ *CivData, pc RGB) {
	wd := hexc(0x463022)   // 타르 칠한 벽 널
	rf := hexc(0x66503a)   // 너와
	trim := hexc(0x7c5e40) // 새김 문틀·기둥
	hole := hexc(0x17110c)
	const yc = 2.45

	// 교회 마당: 잔디, 돌담, 무덤
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .05, hexc(0x66843f), hexc(0x74934a))
	m.SetMat(MatFlat)
	m.Face(hexc(0xa39a82), v3(4.22, 2.3, .052), v3(4.9, 2.3, .052), v3(4.9, 2.62, .052), v3(4.22, 2.62, .052))
	m.SetMat(MatStone)
	m.Box(.8, 1.28, .05, 4.24, 3.62, .12, hexc(0x8d887c), hexc(0x9a9588))
	g := hexc(0x8a8578)
	for _, b := range [][4]float64{{.22, .22, 4.78, .34}, {.22, .34, .34, 4.78}, {.34, 4.66, 4.78, 4.78}, {4.66, .22, 4.78, 2.1}, {4.66, 2.82, 4.78, 4.66}} {
		m.Box(b[0], b[1], .05, b[2], b[3], .26, g, g.Scale(1.08))
	}
	for _, y := range []float64{2.1, 2.82} {
		m.Box(4.62, y-.07, .05, 4.82, y+.07, .4, g.Scale(.95), g.Scale(1.1))
	}

	// 회랑(스발강): 낮은 널벽, 작은 기둥이 선 열린 띠, 달개지붕
	m.Begin(1)
	m.SetMat(MatPlank)
	svalgang := func(x0, y0, x1, y1 float64) {
		m.Box(x0, y0, .12, x1, y1, .5, wd, wd)
		m.SetMat(MatFlat)
		m.Box(x0+.02, y0+.02, .5, x1-.02, y1-.02, .7, hole, hole)
		m.SetMat(MatPlank)
		for x := x0; x <= x1+1e-6; x += (x1 - x0) / math.Round((x1-x0)/.11) {
			m.Box(x-.014, y1-.03, .5, x+.014, y1, .7, trim, trim)
		}
		for y := y0; y <= y1+1e-6; y += (y1 - y0) / math.Round((y1-y0)/.11) {
			m.Box(x1-.03, y-.014, .5, x1, y+.014, .7, trim, trim)
		}
	}
	svalgang(1.8, 1.4, 3.9, 3.5)
	svalgang(.92, 1.84, 1.82, 3.06)
	// 제단부(앱스) 둘레 회랑
	m.Cylinder(1.02, yc, .12, .38, .6, 12, wd)
	m.SetMat(MatFlat)
	m.Cylinder(1.02, yc, .5, .2, .57, 12, hole)
	m.SetMat(MatPlank)
	for i := 0; i < 12; i++ {
		a := math.Pi/2 + math.Pi*float64(i)/11
		m.Rod(v3(1.02+math.Cos(a)*.585, yc+math.Sin(a)*.585, .5), v3(1.02+math.Cos(a)*.585, yc+math.Sin(a)*.585, .7), .014, .014, 4, trim)
	}

	m.Begin(2)
	m.SetMat(MatSlate)
	skirtB60(m, 1.72, 1.32, 3.98, 3.58, .68, .42, .42, 4, rf)
	skirtB60(m, .84, 1.76, 1.9, 3.14, .68, .34, .32, 3, rf)
	m.Lathe(1.02, yc, .66, .34, [][2]float64{{0, .68}, {.5, .52}, {1, .36}}, 12, rf.Scale(.97), false)

	// 측랑 벽과 지붕
	m.SetMat(MatPlank)
	m.Box(2.13, 1.73, 1.02, 3.57, 3.17, 1.3, wd, wd)
	m.SetMat(MatSlate)
	skirtB60(m, 2.06, 1.66, 3.64, 3.24, 1.27, .37, .53, 4, rf)

	// 신랑 고창층과 가파른 맞배지붕
	m.SetMat(MatPlank)
	m.Box(2.43, 2.03, 1.76, 3.27, 2.87, 2.1, wd, wd)
	m.SetMat(MatFlat)
	for _, x := range []float64{2.6, 2.85, 3.1} {
		w := wallYB60(2.87, 1.76)
		m.Face(hole, archB60(w, x, .14, .07, .07, .012, 1)...)
		m.Face(hole, archB60(w, x, .14, .07, -.035, .012, 1)...)
	}
	for _, y := range []float64{2.25, 2.65} {
		w := wallXB60(3.27, 1.76)
		m.Face(hole, archB60(w, y, .14, .07, .07, .012, 1)...)
	}
	m.SetMat(MatSlate)
	m.GableX(2.43, 2.03, 3.27, 2.87, 2.1, .82, .08, rf, wd)
	m.SetMat(MatPlank)
	// 박공널과 용마루 새김 띠, 용머리
	for _, x := range []float64{2.35, 3.35} {
		for _, sd := range []float64{-1, 1} {
			m.Rod(v3(x, yc+sd*.5, 2.07), v3(x, yc, 2.93), .022, .022, 4, trim)
		}
	}
	m.Box(2.4, yc-.012, 2.92, 3.3, yc+.012, 2.98, wd.Scale(.8), wd.Scale(.8))
	dragonB60(m, v3(3.35, yc, 2.94), 1, 0, 1, trim.Scale(.9))
	dragonB60(m, v3(2.35, yc, 2.94), -1, 0, 1, trim.Scale(.9))

	// 용마루 탑(세 단)과 뾰족지붕
	m.Begin(3)
	const tx = 2.85
	m.SetMat(MatPlank)
	sqB60(m, tx, yc, 2.6, 3.04, .19, .19, wd, false)
	m.SetMat(MatSlate)
	skirtB60(m, tx-.3, yc-.3, tx+.3, yc+.3, 3.02, .17, .32, 2, rf)
	m.SetMat(MatPlank)
	sqB60(m, tx, yc, 3.3, 3.48, .13, .13, wd, false)
	m.SetMat(MatFlat)
	winB60(m, wallYB60(yc+.13, 3.3), tx, .04, .1, .1, 0, hole)
	winB60(m, wallXB60(tx+.13, 3.3), yc, .04, .1, .1, 0, hole)
	m.SetMat(MatSlate)
	skirtB60(m, tx-.21, yc-.21, tx+.21, yc+.21, 3.46, .13, .26, 2, rf)
	sqB60(m, tx, yc, 3.7, 4.42, .085, 0, rf.Scale(.95), false)
	m.SetMat(MatPlank)
	dragonB60(m, v3(tx+.28, yc, 3.3), 1, 0, .6, trim.Scale(.9))
	dragonB60(m, v3(tx-.28, yc, 3.3), -1, 0, .6, trim.Scale(.9))
	crossB60(m, tx, yc, 4.4, .22, hexc(0x2a2018), false)

	// 성단소(동쪽)와 제단부의 고깔 탑
	m.Begin(2)
	m.SetMat(MatPlank)
	m.Box(1.2, 2.1, .94, 2.13, 2.8, 1.44, wd, wd)
	m.SetMat(MatSlate)
	m.GableX(1.2, 2.1, 2.13, 2.8, 1.44, .62, .07, rf, wd)
	m.SetMat(MatPlank)
	m.Cylinder(1.02, yc, .94, .3, .36, 12, wd)
	m.SetMat(MatSlate)
	m.Lathe(1.02, yc, 1.22, .42, [][2]float64{{0, .43}, {.5, .26}, {1, .1}}, 12, rf, false)
	m.SetMat(MatPlank)
	m.Cylinder(1.02, yc, 1.56, .2, .11, 8, wd)
	m.SetMat(MatSlate)
	m.Cone(1.02, yc, 1.74, .44, .16, 8, rf.Scale(.95))
	crossB60(m, 1.02, yc, 2.16, .16, hexc(0x2a2018), false)
	crossB60(m, 1.13, yc, 2.06, .16, hexc(0x2a2018), false)

	// 서쪽·남쪽 박공 현관과 새김 문틀
	m.SetMat(MatPlank)
	m.Box(3.9, 2.15, .12, 4.2, 2.75, .8, wd, wd)
	m.SetMat(MatSlate)
	m.GableX(3.86, 2.15, 4.2, 2.75, .8, .46, .06, rf, wd)
	wx := wallXB60(4.2, .12)
	winFB60(m, wx, yc, 0, .22, .5, .05, 1, trim, hole)
	crossB60(m, 4.24, yc, 1.26, .2, hexc(0x2a2018), false)
	m.SetMat(MatPlank)
	m.Box(2.62, 3.5, .12, 3.14, 3.78, .8, wd, wd)
	m.SetMat(MatSlate)
	m.GableY(2.62, 3.46, 3.14, 3.78, .8, .44, .06, rf, wd)
	wy := wallYB60(3.78, .12)
	winFB60(m, wy, 2.88, 0, .2, .48, .05, 1, trim, hole)
	crossB60(m, 2.88, 3.82, 1.24, .2, hexc(0x2a2018), false)
	// 측랑 지붕 위 작은 박공(남쪽 현관 위)
	m.GableY(2.74, 3.0, 3.02, 3.3, 1.42, .26, .04, rf, wd)

	// 종각(스퇴풀): 기운 널벽, 살창, 사모지붕
	m.Begin(2)
	const bx, by = .8, 4.15
	m.SetMat(MatPlank)
	sqB60(m, bx, by, .05, .66, .3, .22, wd.Scale(1.05), false)
	m.SetMat(MatFlat)
	sqB60(m, bx, by, .66, .84, .2, .2, hole, false)
	m.SetMat(MatPlank)
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}, {0, 1}, {1, 0}} {
		m.Rod(v3(bx+d[0]*.2, by+d[1]*.2, .66), v3(bx+d[0]*.2, by+d[1]*.2, .84), .02, .02, 4, trim)
	}
	m.SetMat(MatSlate)
	skirtB60(m, bx-.32, by-.32, bx+.32, by+.32, .82, .32, .56, 3, rf)
	crossB60(m, bx, by, 1.38, .16, hexc(0x2a2018), false)

	// 묘지 문(지붕 얹은 문)
	m.Begin(2)
	m.SetMat(MatSlate)
	m.GableX(4.6, 2.08, 4.84, 2.84, .4, .22, .05, rf, wd)
	// 무덤 십자가와 비석
	m.Begin(1)
	m.SetMat(MatRock)
	for i, p := range [][2]float64{{3.3, 4.2}, {3.75, 4.3}, {4.2, 4.15}, {2.2, 4.25}, {4.25, 3.5}, {.6, 2.9}, {.62, 1.5}, {1.6, .7}, {2.6, .62}, {3.6, .8},
		{1.7, 4.3}, {2.7, 4.4}, {3.5, 3.95}, {4.3, 3.9}, {4.35, 1.6}, {4.2, 1.1}, {2.1, .7}, {.6, 3.4}, {1.5, 3.7}, {1.9, 4.0}} {
		if i%3 == 0 {
			m.Box(p[0]-.05, p[1]-.02, .05, p[0]+.05, p[1]+.02, .22, hexc(0x8f8b80), hexc(0x9c988c))
		} else {
			crossB60(m, p[0], p[1], .05, .24, hexc(0x4a3828), false)
		}
	}
	// 모서리 통기둥(스타브), 지붕마루 새김 띠, 뒤뜰 가문비나무
	m.Begin(2)
	m.SetMat(MatPlank)
	for _, p := range [][4]float64{{1.8, 3.5, .12, .7}, {3.9, 3.5, .12, .7}, {3.9, 1.4, .12, .7}, {.92, 3.06, .12, .7},
		{2.13, 3.17, 1.02, 1.3}, {3.57, 3.17, 1.02, 1.3}, {3.57, 1.73, 1.02, 1.3},
		{2.43, 2.87, 1.76, 2.1}, {3.27, 2.87, 1.76, 2.1}, {3.27, 2.03, 1.76, 2.1}, {1.2, 2.8, .94, 1.44}} {
		m.Rod(v3(p[0], p[1], p[2]), v3(p[0], p[1], p[3]), .03, .03, 6, trim.Scale(.8))
	}
	m.Box(1.16, yc-.012, 2.05, 2.1, yc+.012, 2.1, wd.Scale(.8), wd.Scale(.8))
	for x := 2.46; x < 3.3; x += .09 {
		m.Box(x, yc-.01, 2.98, x+.045, yc+.01, 3.02, wd.Scale(.8), wd.Scale(.8))
	}
	m.Begin(1)
	for _, p := range [][3]float64{{.62, .62, 1.7}, {1.15, .58, 1.35}, {.58, 1.2, 1.45}, {4.3, .62, 1.5}, {3.2, .55, 1.1}} {
		treeB60(m, p[0], p[1], p[2], .26, hexc(0x2f5236))
	}
	m.Begin(3)
	m.Flag(4.72, 3.1, .26, .9, pc)
}

// ---- 훈: 로마 말기 개선문 ----

// hunsWonderB60: 로마의 콘스탄티누스 개선문(315년)을 본으로 한 세 칸 개선문.
// 가운데 큰 아치와 양옆 작은 아치, 높은 대좌 위에 따로 선 누런 대리석 기둥 넷, 기둥 위로 튀어나온 엔타블러처와
// 다키아 포로 입상, 가운데 명문과 양옆 부조 판을 둔 다락층(애틱), 작은 아치 위의 둥근 부조(톤도) 쌍.
func hunsWonderB60(m *Mesh, civ *CivData, pc RGB) {
	mb := hexc(0xe6dfcd)        // 프로콘네소스 흰 대리석
	mbD := mb.Scale(.84)        // 그늘진 안쪽
	rel := hexc(0xcdbf9f)       // 부조 바탕
	giallo := hexc(0xd9b05e)    // 누런 누미디아 대리석 기둥
	porph := hexc(0x7d5560)     // 톤도 둘레 자줏빛 반암 판
	pavon := hexc(0xcfc3cc)     // 포로 입상(자줏빛 결의 흰 대리석)
	const x0, x1 = .35, 4.65    // 너비
	const y0, y1 = 1.9, 3.1     // 두께(정면은 +y)
	const zb = .08              // 바닥 포장
	const zE0, zE1 = 2.06, 2.42 // 엔타블러처
	const zA = 3.4              // 다락층 위

	// 포장 광장과 가운데를 지나는 길
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(.1, .1, 0, 4.9, 4.9, zb, hexc(0xa9a495), hexc(0xb6b1a2))
	m.SetMat(MatStone)
	m.Face(hexc(0x8d887c), v3(2.0, .1, zb+.002), v3(3.0, .1, zb+.002), v3(3.0, 4.9, zb+.002), v3(2.0, 4.9, zb+.002))

	// 몸체: 앞뒤 벽에 세 아치를 실제로 뚫는다
	m.Begin(1)
	m.SetMat(MatMarble)
	type bay struct{ s0, s1, cs, wd, h float64 }
	bays := []bay{{x0, 1.7, 1.155, .565, 1.23}, {1.7, 3.3, 2.5, 1.08, 1.9}, {3.3, x1, 3.845, .565, 1.23}}
	front := wallYB60(y1, zb)
	back := wallB60{v3(0, y0, zb), v3(1, 0, 0), v3(0, -1, 0)}
	for _, b := range bays {
		archWallB60(m, front, b.s0, b.s1, 0, zE1-zb, b.cs, b.wd, b.h, y1-y0, 1, mb, mbD, mbD, true)
		archWallB60(m, back, b.s0, b.s1, 0, zE1-zb, b.cs, b.wd, b.h, 0, 1, mbD, mbD, mbD, true)
	}
	m.Face(mb, v3(x1, y0, zb), v3(x1, y1, zb), v3(x1, y1, zE1), v3(x1, y0, zE1))
	m.Face(mb, v3(x0, y0, zb), v3(x0, y1, zb), v3(x0, y1, zE1), v3(x0, y0, zE1))
	// 아치 장식: 홍예 테두리, 받침 띠, 이맛돌
	m.SetMat(MatFlat)
	for _, b := range bays {
		zs := b.h - b.wd/2
		for i := 0; i < 8; i++ {
			t0, t1 := math.Pi*float64(i)/8, math.Pi*float64(i+1)/8
			ra, rb := b.wd/2, b.wd/2+.06
			m.Face(mb.Scale(1.07), front.p(b.cs+math.Cos(t0)*ra, zs+math.Sin(t0)*ra, .009), front.p(b.cs+math.Cos(t1)*ra, zs+math.Sin(t1)*ra, .009),
				front.p(b.cs+math.Cos(t1)*rb, zs+math.Sin(t1)*rb, .009), front.p(b.cs+math.Cos(t0)*rb, zs+math.Sin(t0)*rb, .009))
		}
		for _, sd := range []float64{-1, 1} {
			bandB60(m, front, b.cs+sd*b.wd/2, b.cs+sd*(b.wd/2+.2), zs-.05, zs, .012, mb.Scale(1.08))
		}
		m.SetMat(MatMarble)
		m.Box(b.cs-.045, y1, zb+b.h-.04, b.cs+.045, y1+.05, zb+b.h+.1, mb.Scale(1.05), mb.Scale(1.1))
		m.SetMat(MatFlat)
	}
	// 가운데 아치 스팬드럴의 날개 달린 승리의 여신, 작은 아치 위 좁은 띠 부조
	cb := bays[1]
	for _, sd := range []float64{-1, 1} {
		m.Face(rel.Scale(1.1), front.p(cb.cs+sd*.56, 1.5, .01), front.p(cb.cs+sd*.56, 1.92, .01), front.p(cb.cs+sd*.2, 1.92, .01), front.p(cb.cs+sd*.44, 1.62, .01))
	}
	for _, b := range []bay{bays[0], bays[2]} {
		reliefB60(m, front, b.cs-.46, b.cs+.46, 1.3, 1.44, mb.Scale(1.06), rel, 9)
		// 반암 판 위의 톤도 한 쌍
		bandB60(m, front, b.cs-.46, b.cs+.46, 1.5, 1.98, .008, porph)
		for _, sd := range []float64{-1, 1} {
			var ring, in []V3
			for i := 0; i < 10; i++ {
				a := 2 * math.Pi * float64(i) / 10
				ring = append(ring, front.p(b.cs+sd*.23+math.Cos(a)*.2, 1.74+math.Sin(a)*.2, .016))
				in = append(in, front.p(b.cs+sd*.23+math.Cos(a)*.16, 1.74+math.Sin(a)*.16, .024))
			}
			m.Face(mb.Scale(1.08), ring...)
			m.Face(rel, in...)
			m.Face(rel.Scale(1.2), archB60(front, b.cs+sd*.23-.05, 1.62, .07, .2, .03, 1)...)
			m.Face(rel.Scale(1.2), archB60(front, b.cs+sd*.23+.06, 1.62, .08, .16, .03, 1)...)
		}
	}
	// 옆면(+x): 톤도 하나와 띠 부조
	side := wallXB60(x1, zb)
	reliefB60(m, side, y0+.15, y1-.15, 1.3, 1.44, mb.Scale(1.06), rel, 8)
	bandB60(m, side, y0+.3, y1-.3, 1.5, 1.98, .008, porph)
	{
		var ring, in []V3
		for i := 0; i < 10; i++ {
			a := 2 * math.Pi * float64(i) / 10
			ring = append(ring, side.p(2.5+math.Cos(a)*.2, 1.74+math.Sin(a)*.2, .016))
			in = append(in, side.p(2.5+math.Cos(a)*.16, 1.74+math.Sin(a)*.16, .024))
		}
		m.Face(mb.Scale(1.08), ring...)
		m.Face(rel, in...)
	}

	// 엔타블러처: 아키트레이브, 부조 띠, 튀어나온 처마 돌림띠와 이빨 장식
	m.Begin(2)
	m.SetMat(MatFlat)
	bandB60(m, front, x0, x1, zE0-zb+.12, zE0-zb+.24, .009, rel)
	bandB60(m, side, y0, y1, zE0-zb+.12, zE0-zb+.24, .009, rel)
	bandB60(m, front, x0, x1, zE0-zb-.01, zE0-zb+.02, .009, mb.Scale(.8))
	bandB60(m, side, y0, y1, zE0-zb-.01, zE0-zb+.02, .009, mb.Scale(.8))
	m.SetMat(MatMarble)
	m.Box(x0-.06, y0-.06, zE1-.1, x1+.06, y1+.06, zE1, mb.Scale(1.04), mb.Scale(1.1))
	for x := x0 - .04; x < x1+.05; x += .075 {
		m.Box(x, y1+.06, zE1-.15, x+.04, y1+.09, zE1-.1, mb, mb)
	}
	for y := y0 - .04; y < y1+.05; y += .075 {
		m.Box(x1+.06, y, zE1-.15, x1+.09, y+.04, zE1-.1, mb, mb)
	}

	// 기둥 넷(대좌, 주초, 누런 기둥 몸, 코린트식 주두)과 그 위로 튀어나온 엔타블러처, 포로 입상
	cols := []float64{.61, 1.7, 3.3, 4.39}
	const ycol = y1 + .22
	for _, x := range cols {
		m.Begin(2)
		m.SetMat(MatMarble)
		m.Box(x-.17, y1, zb, x+.17, ycol+.17, zb+.08, mb.Scale(.95), mb)
		m.Box(x-.14, y1, zb+.08, x+.14, ycol+.14, zb+.52, mb, mb)
		m.Box(x-.17, y1, zb+.52, x+.17, ycol+.17, zb+.58, mb.Scale(1.04), mb.Scale(1.08))
		reliefB60(m, wallYB60(ycol+.14, zb), x-.11, x+.11, .12, .48, mb.Scale(1.05), rel, 2)
		reliefB60(m, wallXB60(x+.14, zb), y1+.03, ycol+.11, .12, .48, mb.Scale(1.05), rel, 2)
		m.SetMat(MatMarble)
		m.Lathe(x, ycol, zb+.58, .07, [][2]float64{{0, .12}, {.5, .11}, {1, .092}}, 8, mb, true)
		m.Lathe(x, ycol, zb+.65, 1.17, [][2]float64{{0, .088}, {.35, .088}, {1, .076}}, 8, giallo, true)
		m.Lathe(x, ycol, zb+1.82, .16, [][2]float64{{0, .078}, {.35, .1}, {.75, .13}, {1, .15}}, 8, mb.Scale(1.04), true)
		// 벽에 붙은 벽기둥
		m.Box(x-.09, y1, zb+.58, x+.09, y1+.03, zE0, mb.Scale(1.03), mb)
		// 튀어나온 엔타블러처 토막
		m.Box(x-.15, y1, zE0, x+.15, ycol+.15, zE1-.1, mb, mb)
		m.Box(x-.2, y1, zE1-.1, x+.2, ycol+.2, zE1, mb.Scale(1.04), mb.Scale(1.1))
		m.SetMat(MatFlat)
		bandB60(m, wallYB60(ycol+.15, zb), x-.15, x+.15, zE0-zb+.12, zE0-zb+.24, .009, rel)
		// 입상 받침과 다키아 포로
		m.Begin(3)
		m.SetMat(MatMarble)
		m.Box(x-.11, ycol-.13, zE1, x+.11, ycol+.11, zE1+.12, mb, mb.Scale(1.06))
		statueB60(m, x, ycol-.01, zE1+.12, .6, pavon)
		// 다락층 벽기둥
		m.Box(x-.12, y1-.06, zE1, x+.12, y1-.01, zA, mb.Scale(1.02), mb)
	}

	// 다락층: 가운데 명문, 양옆 부조 판 둘씩, 맨 위 돌림띠
	m.Begin(2)
	m.SetMat(MatMarble)
	m.Box(x0, y0+.05, zE1, x1, y1-.05, zA, mb.Scale(.98), mb)
	m.Box(x0-.07, y0-.03, zA, x1+.07, y1+.03, zA+.05, mb.Scale(1.04), mb.Scale(1.08))
	m.Box(x0-.03, y0+.01, zA+.05, x1+.03, y1-.01, zA+.1, mb, mb.Scale(1.06))
	m.Box(x0+.5, y0+.25, zA+.1, x1-.5, y1-.25, zA+.16, mb.Scale(.96), mb.Scale(1.04))
	for x := x0 - .05; x < x1+.05; x += .075 {
		m.Box(x, y1+.03, zA-.05, x+.04, y1+.055, zA, mb, mb)
	}
	for y := y0 - .01; y < y1+.03; y += .075 {
		m.Box(x1+.07, y, zA-.05, x1+.095, y+.04, zA, mb, mb)
	}
	attic := wallYB60(y1-.05, zE1)
	m.SetMat(MatFlat)
	bandB60(m, attic, 1.86, 3.14, .1, .9, .008, mb.Scale(1.08))
	bandB60(m, attic, 1.9, 3.1, .14, .86, .016, hexc(0xd8d0bb))
	for i := 0; i < 8; i++ {
		z := .78 - float64(i)*.08
		in := .04 + .05*float64(i%3)
		bandB60(m, attic, 1.96+in, 3.04-in, z-.012, z+.012, .024, hexc(0x7a6a52))
	}
	for _, c := range []float64{1.155, 3.845} {
		for _, sd := range []float64{-1, 1} {
			reliefB60(m, attic, c+sd*.2-.17, c+sd*.2+.17, .12, .88, mb.Scale(1.08), rel, 3)
		}
	}
	atticS := wallXB60(x1, zE1)
	reliefB60(m, atticS, y0+.15, y1-.15, .12, .88, mb.Scale(1.08), rel, 5)

	// 길가 표석과 깃발
	m.Begin(1)
	m.SetMat(MatCut)
	for _, p := range [][2]float64{{1.9, 4.3}, {3.1, 4.3}, {1.9, .8}, {3.1, .8}} {
		m.Lathe(p[0], p[1], zb, .22, [][2]float64{{0, .07}, {.8, .06}, {1, .03}}, 6, hexc(0x9a9486), true)
	}
	m.Begin(3)
	m.Flag(.5, 4.5, zb, 1.3, pc)
}

// ---- 마자르: 코르빈(후냐드) 성 ----

// coneRoofB60: 처마가 살짝 벌어진 고깔지붕. cols가 여럿이면 가로 띠로 나눠 칠한다(유약 기와 무늬)
func coneRoofB60(m *Mesh, cx, cy, z, r, h float64, n int, cols ...RGB) {
	k := len(cols)
	rad := func(t float64) float64 {
		if t < .12 {
			return r * (1.12 - t)
		}
		return r * (1 - t) / .88
	}
	for i := 0; i < k; i++ {
		t0, t1 := float64(i)/float64(k), float64(i+1)/float64(k)
		prof := [][2]float64{{0, rad(t0)}, {1, rad(t1)}}
		if t0 < .12 && t1 > .12 {
			prof = [][2]float64{{0, rad(t0)}, {(.12 - t0) / (t1 - t0), r}, {1, rad(t1)}}
		}
		m.Lathe(cx, cy, z+h*t0, h*(t1-t0), prof, n, cols[i], false)
	}
}

// pyrRoofB60: 가파른 사모지붕(반변 hs, 높이 h). cols로 가로 띠를 나눈다
func pyrRoofB60(m *Mesh, cx, cy, z, hs, h float64, cols ...RGB) {
	k := len(cols)
	for i := 0; i < k; i++ {
		t0, t1 := float64(i)/float64(k), float64(i+1)/float64(k)
		sqB60(m, cx, cy, z+h*t0, z+h*t1, hs*(1-t0), hs*(1-t1), cols[i], false)
	}
}

// roundTowerB60: 둥근 탑. 돌 몸(z0~z1), 돌림띠, 활구멍, 지붕 밑 나무 망루, 고깔지붕(roofH, bands 띠 색)
func roundTowerB60(m *Mesh, cx, cy, z0, z1, r float64, wall, wood RGB, roofH float64, bands ...RGB) {
	m.SetMat(MatStone)
	m.Cylinder(cx, cy, z0, z1-z0, r, 16, wall)
	zm := z0 + (z1-z0)*.58
	m.Lathe(cx, cy, zm, .04, [][2]float64{{0, r + .025}, {1, r + .025}}, 16, wall.Scale(1.08), false)
	for i, a := range []float64{math.Pi / 16, math.Pi * 5 / 16, math.Pi * 7 / 16, math.Pi * 3 / 16} {
		w := wallAB60(cx, cy, r*math.Cos(math.Pi/16), a, z0)
		z := (z1 - z0) * ternF(i < 2, .7, .42)
		winB60(m, w, 0, z, .045, .16, 0, hexc(0x24201c))
	}
	// 나무 망루(호딩)와 까치발
	m.SetMat(MatPlank)
	m.Lathe(cx, cy, z1-.26, .26, [][2]float64{{0, r}, {.25, r + .06}, {1, r + .06}}, 16, wood, false)
	m.SetMat(MatFlat)
	for i := 0; i < 16; i++ {
		a := math.Pi/16 + 2*math.Pi*float64(i)/16
		if math.Cos(a-math.Pi/4) < -.1 {
			continue
		}
		w := wallAB60(cx, cy, (r+.06)*math.Cos(math.Pi/16), a, z1-.26)
		winB60(m, w, 0, .12, .05, .08, 0, hexc(0x1c1612))
	}
	m.SetMat(MatTile)
	coneRoofB60(m, cx, cy, z1, r+.1, roofH, 16, bands...)
	finialB60(m, cx, cy, z1+roofH-.02, .2, hexc(0xd8b040))
}

// rockB60: 울퉁불퉁한 바위 언덕·섬(타원 a×b, 아래쪽은 flare배로 넓다)
func rockB60(m *Mesh, cx, cy, a, b, z0, z1, flare float64, n int, ph float64, c RGB) {
	defer m.primBegin().primEnd()
	pt := func(i int, k, z float64) V3 {
		t := 2 * math.Pi * float64(i) / float64(n)
		j := 1 + .045*math.Sin(3*t+ph) + .025*math.Sin(7*t+ph*2)
		return v3(cx+math.Cos(t)*a*j*k, cy+math.Sin(t)*b*j*k, z)
	}
	var top []V3
	for i := 0; i < n; i++ {
		m.Face(c.Scale(1-.07*float64(i%2)), pt(i, flare, z0), pt(i+1, flare, z0), pt(i+1, 1, z1), pt(i, 1, z1))
		top = append(top, pt(i, 1, z1))
	}
	m.Face(c.Scale(1.08), top...)
}

// orielB60: 벽에서 반팔각으로 튀어나온 퇴창(가운데 s, 반폭 hw, 돌출 d). 세 면에 창, 위에 작은 지붕
func orielB60(m *Mesh, w wallB60, s, z0, z1, hw, d, roofH float64, wall, roof, glass RGB) {
	k := [][2]float64{{-hw, 0}, {-hw, d * .45}, {-hw * .5, d}, {hw * .5, d}, {hw, d * .45}, {hw, 0}}
	var top []V3
	m.primBegin()
	for i := 0; i < 5; i++ {
		a, b := k[i], k[i+1]
		m.Face(wall, w.p(s+a[0], z0, a[1]), w.p(s+b[0], z0, b[1]), w.p(s+b[0], z1, b[1]), w.p(s+a[0], z1, a[1]))
	}
	for i := range k {
		top = append(top, w.p(s+k[i][0], z0, k[i][1]))
	}
	m.Face(wall.Scale(.7), top...)
	m.primEnd()
	om := m.SetMat(MatFlat)
	h := z1 - z0
	for i := 1; i < 4; i++ {
		a, b := k[i], k[i+1]
		l := math.Hypot(b[0]-a[0], b[1]-a[1])
		nx, ny := (b[1]-a[1])/l, -(b[0]-a[0])/l // (s, out) 평면의 바깥 법선
		q := func(t, z float64) V3 {
			return w.p(s+a[0]+(b[0]-a[0])*t+nx*.01, z, a[1]+(b[1]-a[1])*t+ny*.01)
		}
		m.Face(glass, q(.2, z0+h*.25), q(.8, z0+h*.25), q(.8, z0+h*.8), q(.5, z0+h*.92), q(.2, z0+h*.8))
	}
	m.SetMat(MatTile)
	m.primBegin()
	ap := w.p(s, z1+roofH, d*.25)
	for i := 0; i < 5; i++ {
		a, b := k[i], k[i+1]
		m.Face(roof, w.p(s+a[0]*1.12, z1, a[1]*1.12), w.p(s+b[0]*1.12, z1, b[1]*1.12), ap)
	}
	m.primEnd()
	m.SetMat(om)
}

// magyarsWonderB60: 트란실바니아 후네도아라의 코르빈(후냐드) 성(15세기).
// 즐라슈티 개울 위 바위에 선 성: 높은 돌 교각의 긴 나무다리와 가파른 지붕의 네모 문탑, 그 옆 기사의 방·의회실 날개의
// 버팀벽 위 퇴창 넷, 고깔지붕 둥근 탑들(카피스트라노·무늬 칠한 부즈두간·북치기·버려진 탑), 회랑으로 이어진 외딴 네보이사 탑.
func magyarsWonderB60(m *Mesh, civ *CivData, pc RGB) {
	wl := hexc(0xd6cdb8) // 석회암 벽
	wlD := wl.Scale(.86)
	tile := hexc(0x94452f)
	tileD := hexc(0x6e3222)
	ochre := hexc(0xc79a4a)
	green := hexc(0x4f6a48)
	wood := hexc(0x5c4532)
	glass := hexc(0x262630)
	const zc = .6 // 안뜰 높이(바위 위)

	// 풀밭, 다리 밑을 지나는 개울, 바위 언덕
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .05, hexc(0x66843f), hexc(0x74934a))
	m.SetMat(MatFlat)
	wat := hexc(0x4d7f9c)
	m.Face(wat, v3(1.5, 4.04, .053), v3(4.9, 4.0, .053), v3(4.9, 4.4, .053), v3(1.5, 4.5, .053))
	m.Face(wat, v3(1.5, 4.04, .053), v3(1.5, 4.5, .053), v3(1.62, 4.9, .053), v3(1.1, 4.9, .053), v3(1.12, 4.3, .053))
	m.Face(wat.Scale(1.25), v3(2.0, 4.2, .056), v3(3.0, 4.17, .056), v3(3.0, 4.2, .056), v3(2.0, 4.24, .056))
	m.Face(wat.Scale(1.25), v3(3.7, 4.26, .056), v3(4.6, 4.23, .056), v3(4.6, 4.26, .056), v3(3.7, 4.3, .056))
	m.SetMat(MatRock)
	rockB60(m, 2.47, 2.3, 2.1, 1.74, .05, .34, 1.1, 18, .7, hexc(0x8a8272))
	rockB60(m, 2.47, 2.3, 1.98, 1.62, .34, zc, 1.05, 18, 2.1, hexc(0x958d7c))

	// 기사의 방·의회실 날개(앞, +y): 높은 맞배지붕, 버팀벽 위 퇴창 넷
	m.Begin(1)
	m.SetMat(MatStone)
	m.Box(.95, 2.55, zc-.2, 2.95, 3.45, 2.0, wl, wl)
	pal := wallYB60(3.45, 0)
	for _, x := range []float64{1.07, 1.525, 1.975, 2.425, 2.83} {
		winFB60(m, pal, x, zc+.16, .1, .42, .025, 2, wl.Scale(1.1), glass)
		winFB60(m, pal, x, 1.42, .09, .3, .02, 2, wl.Scale(1.1), glass)
	}
	m.SetMat(MatFlat)
	bandB60(m, pal, .95, 2.95, 1.22, 1.26, .008, wl.Scale(1.1))
	bandB60(m, pal, .95, 2.95, 1.93, 2.0, .008, wl.Scale(1.1))
	for _, x := range []float64{1.3, 1.75, 2.2, 2.65} {
		m.SetMat(MatStone)
		m.Box(x-.1, 3.45, .3, x+.1, 3.63, 1.16, wlD, wl)
		m.Box(x-.13, 3.45, 1.16, x+.13, 3.66, 1.24, wl.Scale(1.05), wl.Scale(1.1))
		orielB60(m, pal, x, 1.24, 1.8, .15, .24, .32, wl, tile, glass)
	}
	m.Begin(2)
	m.SetMat(MatTile)
	m.GableX(.95, 2.55, 2.95, 3.45, 2.0, 1.0, .06, tile, wl)
	// 지붕창과 굴뚝
	for _, x := range []float64{1.4, 1.95, 2.5} {
		m.SetMat(MatStone)
		m.Box(x-.06, 3.2, 2.2, x+.06, 3.36, 2.42, wl, wl)
		winB60(m, wallYB60(3.36, 2.2), x, .08, .06, .12, 0, glass)
		m.SetMat(MatTile)
		m.GableY(x-.06, 3.14, x+.06, 3.36, 2.42, .1, .03, tileD, wl)
	}
	m.SetMat(MatStone)
	for _, x := range []float64{1.2, 2.7} {
		m.Box(x-.05, 2.92, 2.7, x+.05, 3.02, 3.14, wlD, wlD)
	}

	// 뒤쪽·옆 날개
	m.Begin(1)
	m.SetMat(MatStone)
	m.Box(1.25, 1.02, zc-.2, 3.7, 1.55, 1.6, wl, wl)
	m.Box(.95, 1.5, zc-.2, 1.42, 2.6, 1.72, wl, wl)
	m.Box(3.62, 1.25, zc-.2, 4.12, 3.1, 1.5, wl, wl)
	east := wallXB60(4.12, 0)
	for _, y := range []float64{1.6, 1.85, 2.55, 2.8} {
		winFB60(m, east, y, .95, .08, .28, .02, 2, wl.Scale(1.1), glass)
	}
	m.Begin(2)
	m.SetMat(MatTile)
	m.GableX(1.25, 1.02, 3.7, 1.55, 1.6, .6, .05, tile.Scale(.96), wl)
	m.GableY(.95, 1.5, 1.42, 2.6, 1.72, .55, .05, tile, wl)
	m.GableY(3.62, 1.25, 4.12, 3.1, 1.5, .62, .05, tile, wl)
	// 예배당 제단부(동쪽 날개에서 튀어나온 다각 앱스)와 작은 종탑
	m.SetMat(MatStone)
	polyB60(m, 4.12, 2.2, zc-.25, 1.62, .27, .27, 8, math.Pi/8, wl, false)
	for _, a := range []float64{-math.Pi / 4, 0, math.Pi / 4} {
		winFB60(m, wallAB60(4.12, 2.2, .27*math.Cos(math.Pi/8), a, zc), 0, .3, .07, .5, .02, 2, wl.Scale(1.1), glass)
	}
	m.SetMat(MatTile)
	polyB60(m, 4.12, 2.2, 1.62, 2.1, .31, 0, 8, math.Pi/8, tile, false)
	m.SetMat(MatStone)
	sqB60(m, 3.87, 2.2, 2.0, 2.3, .06, .06, wl, false)
	m.SetMat(MatTile)
	sqB60(m, 3.87, 2.2, 2.3, 2.7, .08, 0, tileD, false)

	// 새 문탑: 네모 몸, 내민 꼭대기 층, 띠무늬 가파른 지붕과 모서리 작은 탑
	m.Begin(2)
	const gx, gy = 3.35, 3.42
	m.SetMat(MatStone)
	sqB60(m, gx, gy, .25, 2.3, .37, .36, wl, false)
	for i := 0; i < 5; i++ {
		t := -.3 + .15*float64(i)
		m.Box(gx+t-.03, gy+.36, 2.18, gx+t+.03, gy+.43, 2.3, wlD, wl)
		m.Box(gx+.36, gy+t-.03, 2.18, gx+.43, gy+t+.03, 2.3, wlD, wl)
	}
	sqB60(m, gx, gy, 2.3, 2.62, .43, .43, wl.Scale(1.04), true)
	gf, gs := wallYB60(gy+.36, 0), wallXB60(gx+.36, 0)
	winFB60(m, gf, gx, .72, .26, .44, .04, 2, wl.Scale(1.12), hexc(0x1e1814))
	winFB60(m, gf, gx, 1.72, .1, .26, .02, 0, wl.Scale(1.1), glass)
	winFB60(m, gs, gy, 1.3, .1, .26, .02, 0, wl.Scale(1.1), glass)
	winFB60(m, gs, gy, 1.8, .1, .26, .02, 0, wl.Scale(1.1), glass)
	// 문 위 문장(플레이어 색 방패)
	m.SetMat(MatCloth)
	m.Face(pc, gf.p(gx-.08, 1.5, .012), gf.p(gx+.08, 1.5, .012), gf.p(gx+.08, 1.38, .012), gf.p(gx, 1.28, .012), gf.p(gx-.08, 1.38, .012))
	gt := wallYB60(gy+.43, 2.3)
	gu := wallXB60(gx+.43, 2.3)
	for _, t := range []float64{-.24, 0, .24} {
		winB60(m, gt, gx+t, .1, .09, .14, 0, glass)
		winB60(m, gu, gy+t, .1, .09, .14, 0, glass)
	}
	m.Begin(3)
	m.SetMat(MatTile)
	pyrRoofB60(m, gx, gy, 2.62, .47, 1.3, tile, tile.Scale(.94), ochre, tile, green, tile, tileD)
	finialB60(m, gx, gy, 3.9, .24, hexc(0xd8b040))
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		tx, ty := gx+d[0]*.43, gy+d[1]*.43
		m.SetMat(MatStone)
		m.Cylinder(tx, ty, 2.26, .46, .075, 8, wl)
		m.SetMat(MatTile)
		m.Cone(tx, ty, 2.72, .36, .1, 8, tileD)
	}

	// 나무다리: 높은 돌 교각 둘, 난간
	m.Begin(1)
	m.SetMat(MatStone)
	for _, y := range []float64{4.18, 4.62} {
		sqB60(m, gx, y, .05, .64, .16, .13, wlD, true)
	}
	m.SetMat(MatPlank)
	m.Box(gx-.15, gy+.36, .64, gx+.15, 4.9, .7, wood, wood.Scale(1.2))
	for _, sd := range []float64{-1, 1} {
		x := gx + sd*.14
		m.Box(x-.012, gy+.36, .8, x+.012, 4.9, .825, wood, wood)
		for y := 3.85; y < 4.9; y += .15 {
			m.Box(x-.012, y-.012, .7, x+.012, y+.012, .8, wood, wood)
		}
	}
	// 교각을 받치는 빗대
	for _, y := range []float64{4.18, 4.62} {
		for _, sd := range []float64{-1, 1} {
			m.Rod(v3(gx, y+sd*.04, .5), v3(gx, y+sd*.2, .64), .015, .015, 4, wood)
		}
	}

	// 둥근 탑들
	m.Begin(2)
	roundTowerB60(m, .92, 3.42, .22, 2.12, .36, wl, wood, .98, tile, tile.Scale(.94), tile, tileD) // 카피스트라노 탑
	roundTowerB60(m, 1.02, 1.22, .22, 2.0, .3, wl, wood, .85, tile, tileD, tile)                   // 북치기 탑
	roundTowerB60(m, 2.5, .98, .22, 1.9, .27, wl, wood, .72, tile, tile.Scale(.94), tileD)         // 버려진 탑
	// 부즈두간(철퇴) 탑: 마름모 무늬를 칠한 몸
	const bx, by, br = 3.98, 1.18, .34
	roundTowerB60(m, bx, by, .22, 2.5, br, wl, wood, 1.05, tile, ochre, tile, green, tile, tileD)
	m.SetMat(MatFlat)
	for row := 0; row < 4; row++ {
		for i := 0; i < 16; i++ {
			a := math.Pi/16 + 2*math.Pi*float64(i)/16
			if math.Cos(a-math.Pi/4) < -.1 {
				continue
			}
			w := wallAB60(bx, by, br*math.Cos(math.Pi/16)+.004, a, 1.28+.22*float64(row))
			c := []RGB{hexc(0xa33b2a), green, ochre}[(row+i)%3]
			m.Face(c, w.p(0, 0, .008), w.p(.058, .1, .008), w.p(0, .2, .008), w.p(-.058, .1, .008))
		}
	}

	// 네보이사 탑(외딴 네모 탑)과 교각 위 회랑
	const nx, ny = .58, 4.42
	m.SetMat(MatStone)
	sqB60(m, nx, ny, .05, 1.7, .31, .27, wl, false)
	sqB60(m, nx, ny, 1.7, 2.0, .31, .31, wl.Scale(1.04), true)
	nf, ns := wallYB60(ny+.31, 1.7), wallXB60(nx+.31, 1.7)
	for _, t := range []float64{-.16, .16} {
		winB60(m, nf, nx+t, .08, .08, .14, 0, glass)
		winB60(m, ns, ny+t, .08, .08, .14, 0, glass)
	}
	winB60(m, wallYB60(ny+.29, 0), nx, 1.0, .05, .2, 0, glass)
	winB60(m, wallXB60(nx+.29, 0), ny, 1.0, .05, .2, 0, glass)
	m.SetMat(MatTile)
	pyrRoofB60(m, nx, ny, 2.0, .36, .8, tile, tile.Scale(.94), tileD)
	finialB60(m, nx, ny, 2.78, .18, hexc(0xd8b040))
	// 회랑: 카피스트라노 탑에서 네보이사 탑까지
	ga := math.Atan2(4.14-3.74, .66-.84)
	m.SetMat(MatStone)
	oboxB60(m, .75, 3.94, 1.02, 1.3, .24, .075, ga, wl, wl)
	oboxB60(m, .75, 3.94, .05, 1.02, .07, .07, ga, wlD, wl)
	m.SetMat(MatTile)
	oboxB60(m, .75, 3.94, 1.3, 1.36, .25, .09, ga, tileD, tile)
	oboxB60(m, .75, 3.94, 1.36, 1.41, .25, .04, ga, tileD, tile)

	m.Begin(3)
	m.Flag(gx, gy, 3.95, .45, pc)
}

// ---- 슬라브: 키지 포고스트 변모 교회 ----

// bochkaB60: 러시아 목조 교회의 통 꼴 박공 지붕(보치카). (cx, cy)에서 ang 방향 r 거리에 앞면이 서고 뒤로 d만큼 이어진다
func bochkaB60(m *Mesh, cx, cy, r, ang, z, w, h, d float64, shingle, wood RGB) {
	fr := wallAB60(cx, cy, r, ang, z)
	prof := [][2]float64{{.5, 0}, {.56, .16}, {.52, .38}, {.36, .58}, {.16, .78}, {0, 1}}
	var pts [][2]float64
	for _, p := range prof {
		pts = append(pts, [2]float64{p[0] * w, p[1] * h})
	}
	for i := len(prof) - 2; i >= 0; i-- {
		pts = append(pts, [2]float64{-prof[i][0] * w, prof[i][1] * h})
	}
	m.primBegin()
	om := m.SetMat(MatLog)
	// 앞면(통나무 박공)
	face := []V3{fr.p(0, 0, 0)}
	for _, p := range pts {
		face = append(face, fr.p(p[0]*.93, p[1]*.95, 0))
	}
	m.Face(wood, face...)
	// 너와를 인 통 지붕(앞으로 조금 내민다)
	m.SetMat(MatSlate)
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		c := shingle.Scale(1 - .08*float64(i%2))
		m.Face(c, fr.p(a[0], a[1], .05), fr.p(b[0], b[1], .05), fr.p(b[0], b[1], -d), fr.p(a[0], a[1], -d))
	}
	m.SetMat(om)
	m.primEnd()
}

// onionB60: 너와를 인 양파 돔과 목, 정교회 십자가
func onionB60(m *Mesh, x, y, z, r float64, shingle RGB) {
	om := m.SetMat(MatSlate)
	m.Cylinder(x, y, z, r*1.0, r*.46, 8, shingle.Scale(.9))
	m.Onion(x, y, z+r*.9, r, r*2.1, 8, shingle)
	m.SetMat(om)
	crossB60(m, x, y, z+r*2.9, r*1.7, hexc(0x4a4034), true)
}

// slavsWonderB60: 오네가 호수 키지 섬의 변모 교회(1714년). 못 없이 짠 소나무 통나무 팔각 몸을 세 단으로 줄여 올리고
// 네 방향 날개(두 단)를 붙였다. 날개 단마다, 팔각 단마다 보치카 위에 사시나무 너와 양파 돔을 얹어 모두 22개
// (날개 4+4, 아래 팔각 8, 둘째 팔각 4, 꼭대기 1, 동쪽 제단 1). 서쪽에 낮은 식당채와 두 갈래 계단 현관.
func slavsWonderB60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.25, 2.45
	lg := hexc(0x907a62) // 비바람에 바랜 통나무
	lgD := lg.Scale(.84)
	sh := hexc(0xb9bcc0) // 은빛 사시나무 너와
	plank := hexc(0x6b5a48)
	glass := hexc(0x23201c)
	a8 := math.Pi / 8

	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .05, hexc(0x6c8845), hexc(0x7a964e))
	m.SetMat(MatPlank)
	m.Box(4.3, cy+.74, .05, 4.9, cy+1.0, .065, plank.Scale(1.2), plank.Scale(1.3))
	m.SetMat(MatStone)
	polyB60(m, cx, cy, .05, .12, 1.2, 1.18, 8, a8, hexc(0x8d887c), true)

	// 아래 팔각 몸과 네 날개(안쪽 단은 높고 바깥 단은 낮다)
	m.Begin(1)
	m.SetMat(MatLog)
	const zA, zB, zC = 1.9, 2.72, 3.18
	rA := .98 / math.Cos(a8)
	polyB60(m, cx, cy, .1, zA, rA, rA, 8, a8, lg, true)
	polyB60(m, cx, cy, zA-.16, zA, rA, rA*1.07, 8, a8, lgD, true)
	type dome struct{ x, y, z, r float64 }
	var domes []dome
	at := func(r, ang float64) (float64, float64) { return cx + math.Cos(ang)*r, cy + math.Sin(ang)*r }
	for d := 0; d < 4; d++ {
		ang := math.Pi / 2 * float64(d)
		x, y := at(1.19, ang)
		oboxB60(m, x, y, .1, 1.28, .24, .5, ang, lg, lgD)
		x, y = at(1.63, ang)
		oboxB60(m, x, y, .1, .9, .21, .42, ang, lg.Scale(.97), lgD)
		// 처마 밑으로 벌어진 통나무(포발)
		x, y = at(1.2, ang)
		oboxB60(m, x, y, 1.18, 1.28, .26, .54, ang, lgD, lgD)
		x, y = at(1.64, ang)
		oboxB60(m, x, y, .8, .9, .23, .46, ang, lgD, lgD)
		bochkaB60(m, cx, cy, 1.86, ang, .9, .92, .5, .44, sh, lg)
		bochkaB60(m, cx, cy, 1.45, ang, 1.28, 1.08, .56, .47, sh, lg)
		x, y = at(1.64, ang)
		domes = append(domes, dome{x, y, 1.36, .15})
		x, y = at(1.22, ang)
		domes = append(domes, dome{x, y, 1.8, .15})
		// 날개 끝 창
		if d < 2 {
			w := wallAB60(cx, cy, 1.84, ang, .1)
			winFB60(m, w, 0, .38, .1, .16, .02, 0, hexc(0xd8d2c4), glass)
			m.SetMat(MatLog)
		}
	}
	// 동쪽 제단부: 한 단 더 낮게 내민 방과 스물두 번째 돔
	{
		x, y := at(1.95, math.Pi)
		oboxB60(m, x, y, .1, .6, .11, .3, math.Pi, lg, lgD)
		bochkaB60(m, cx, cy, 2.07, math.Pi, .6, .66, .36, .22, sh, lg)
		x, y = at(1.97, math.Pi)
		domes = append(domes, dome{x, y, .92, .1})
	}

	// 아래 팔각 위: 여덟 면마다 보치카와 돔
	m.Begin(2)
	for k := 0; k < 8; k++ {
		ang := math.Pi / 4 * float64(k)
		bochkaB60(m, cx, cy, 1.04, ang, zA, .8, .46, .36, sh, lg)
		x, y := at(.87, ang)
		domes = append(domes, dome{x, y, zA + .42, .13})
	}
	// 둘째 팔각과 네 돔
	m.SetMat(MatLog)
	rB := .68 / math.Cos(a8)
	polyB60(m, cx, cy, zA, zB, rB, rB, 8, a8, lg, true)
	polyB60(m, cx, cy, zB-.14, zB, rB, rB*1.08, 8, a8, lgD, true)
	for d := 0; d < 4; d++ {
		ang := math.Pi / 2 * float64(d)
		bochkaB60(m, cx, cy, .73, ang, zB, .6, .4, .3, sh, lg)
		x, y := at(.59, ang)
		domes = append(domes, dome{x, y, zB + .36, .12})
	}
	// 셋째 팔각과 꼭대기 큰 돔
	m.Begin(3)
	m.SetMat(MatLog)
	rC := .42 / math.Cos(a8)
	polyB60(m, cx, cy, zB, zC, rC, rC, 8, a8, lg, true)
	polyB60(m, cx, cy, zC-.12, zC, rC, rC*1.1, 8, a8, lgD, true)
	m.SetMat(MatSlate)
	polyB60(m, cx, cy, zC, zC+.16, rC*1.12, .2, 8, a8, sh.Scale(.92), false)
	domes = append(domes, dome{cx, cy, zC + .14, .35})
	for _, d := range domes {
		onionB60(m, d.x, d.y, d.z, d.r, sh)
	}
	// 팔각 몸의 작은 창
	m.Begin(2)
	for _, a := range []float64{math.Pi / 4} {
		winFB60(m, wallAB60(cx, cy, .98, a, .1), 0, .7, .1, .16, .02, 0, hexc(0xd8d2c4), glass)
		winFB60(m, wallAB60(cx, cy, .68, a, zA), 0, .5, .08, .12, .02, 0, hexc(0xd8d2c4), glass)
	}

	// 서쪽 식당채(트라페즈나야)와 두 갈래 계단 현관
	m.Begin(1)
	m.SetMat(MatLog)
	const rx0, rx1 = cx + 1.3, cx + 2.15
	m.Box(rx0, cy-.74, .1, rx1, cy+.74, .86, lg, lgD)
	rs, rw := wallYB60(cy+.74, .1), wallXB60(rx1, .1)
	for _, x := range []float64{rx0 + .2, rx0 + .45, rx0 + .7} {
		winFB60(m, rs, x, .34, .09, .15, .02, 0, hexc(0xd8d2c4), glass)
	}
	for _, y := range []float64{cy - .5, cy + .5} {
		winFB60(m, rw, y, .34, .09, .15, .02, 0, hexc(0xd8d2c4), glass)
	}
	m.Begin(2)
	m.SetMat(MatPlank)
	m.GableX(rx0, cy-.74, rx1, cy+.74, .86, .42, .07, plank, lg)
	// 현관: 높은 마루, 기둥과 지붕, 남북으로 내려가는 계단
	m.SetMat(MatLog)
	m.Box(rx1, cy-.3, .1, rx1+.3, cy+.3, .5, lg, plank.Scale(1.2))
	m.SetMat(MatPlank)
	for _, d := range [][2]float64{{.27, -.27}, {.27, .27}, {.27, 0}} {
		m.Rod(v3(rx1+d[0], cy+d[1], .5), v3(rx1+d[0], cy+d[1], .92), .022, .022, 5, lgD)
	}
	m.GableX(rx1, cy-.3, rx1+.3, cy+.3, .92, .26, .05, plank, lg)
	winB60(m, wallXB60(rx1, .5), cy, 0, .16, .34, 0, glass)
	for _, sd := range []float64{-1, 1} {
		for i := 0; i < 4; i++ {
			y0 := cy + sd*(.3+.11*float64(i))
			y1 := y0 + sd*.11
			m.Box(rx1+.04, math.Min(y0, y1), .1, rx1+.28, math.Max(y0, y1), .5-.1*float64(i+1)+.1, lg, plank.Scale(1.2))
		}
		// 계단 지붕(널)
		ya, yb := cy+sd*.3, cy+sd*.8
		m.Face(plank, v3(rx1, ya, .92), v3(rx1+.33, ya, .92), v3(rx1+.33, yb, .6), v3(rx1, yb, .6))
		m.Rod(v3(rx1+.3, yb-sd*.02, .1), v3(rx1+.3, yb-sd*.02, .6), .02, .02, 5, lgD)
	}

	// 뒤쪽 통나무 울타리(돌 받침, 널 지붕)
	m.Begin(1)
	for _, b := range [][4]float64{{.2, .2, 4.8, .3}, {.2, .3, .3, 4.8}} {
		m.SetMat(MatStone)
		m.Box(b[0], b[1], .05, b[2], b[3], .14, hexc(0x8d887c), hexc(0x99948a))
		m.SetMat(MatLog)
		m.Box(b[0]+.015, b[1]+.015, .14, b[2]-.015, b[3]-.015, .36, lg, lgD)
	}
	m.SetMat(MatPlank)
	m.GableX(.2, .2, 4.8, .3, .36, .07, .04, plank, plank)
	m.GableY(.2, .3, .3, 4.8, .36, .07, .04, plank, plank)
	m.Begin(3)
	m.Flag(4.6, .55, .05, 1.2, pc)
	// 실물 비례(높이 37m)에 맞춰 전체 높이를 조금 누른다
	m.Transform(func(p V3) V3 { return v3(p.X, p.Y, p.Z*.93) })
}

// ---- 불가르: 프레슬라프 원형 교회 ----

// stripedBoxB60: 흰 석회암 사이에 벽돌 띠를 넣어 쌓은 벽(보이는 +x, +y 면에 띠 nb줄)
func stripedBoxB60(m *Mesh, x0, y0, z0, x1, y1, z1 float64, nb int, stone, brick RGB) {
	m.Box(x0, y0, z0, x1, y1, z1, stone, stone.Scale(1.05))
	om := m.SetMat(MatBrick)
	wx, wy := wallXB60(x1, z0), wallYB60(y1, z0)
	for i := 0; i < nb; i++ {
		z := (z1 - z0) * (float64(i) + .5) / float64(nb)
		bandB60(m, wx, y0, y1, z-.02, z+.02, .006, brick)
		bandB60(m, wy, x0, x1, z-.02, z+.02, .006, brick)
	}
	m.SetMat(om)
}

// stripedCylB60: 벽돌 띠를 두른 둥근 벽
func stripedCylB60(m *Mesh, cx, cy, z0, h, r float64, n, nb int, stone, brick RGB) {
	m.Cylinder(cx, cy, z0, h, r, n, stone)
	om := m.SetMat(MatBrick)
	for i := 0; i < nb; i++ {
		z := z0 + h*(float64(i)+.5)/float64(nb)
		m.Lathe(cx, cy, z-.02, .04, [][2]float64{{0, r + .007}, {1, r + .007}}, n, brick, false)
	}
	m.SetMat(om)
}

// bulgariansWonderB60: 벨리키 프레슬라프의 원형 교회(황금 교회, 900년경). 지금은 터와 기둥만 남아 윗부분은 추정 복원이다.
// 안뜰(아트리움) → 둥근 계단탑 둘이 낀 나르텍스 → 열두 벽감과 열두 기둥의 원형 본당(지름 10.5m)이 한 축에 놓인다.
// 흰 석회암과 벽돌 띠, 버팀벽을 두른 둥근 벽, 창 뚫린 북 위의 금빛 돔, 기둥 선 안뜰과 채색 도기 타일 바닥.
func bulgariansWonderB60(m *Mesh, civ *CivData, pc RGB) {
	st := hexc(0xe2d8c2)
	br := hexc(0xb4573a)
	tile := hexc(0xb65c3c)
	gold := hexc(0xe2b844)
	mbl := hexc(0xf0ebdf)
	glass := hexc(0x2a2620)
	const cx, cy = 2.5, 1.62
	const r = 1.12

	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .05, hexc(0x748c4a), hexc(0x829a54))
	m.SetMat(MatCut)
	m.Box(1.05, .15, .05, 3.95, 4.85, .1, hexc(0xb8b09c), hexc(0xc6beaa))
	// 안뜰 바닥: 채색 도기 타일
	m.SetMat(MatFlat)
	for i := 0; i < 8; i++ {
		for j := 0; j < 7; j++ {
			x, y := 1.66+.21*float64(i), 3.17+.2*float64(j)
			c := []RGB{hexc(0xd9c48a), hexc(0xb9774a), hexc(0x6f8a5a)}[(i+2*j)%3]
			m.Face(c, v3(x, y, .102), v3(x+.19, y, .102), v3(x+.19, y+.18, .102), v3(x, y+.18, .102))
		}
	}

	// 원형 본당: 버팀벽을 두른 둥근 벽, 벽돌 띠, 사이사이 아치 창
	m.Begin(1)
	m.SetMat(MatCut)
	stripedCylB60(m, cx, cy, .1, 1.45, r, 24, 5, st, br)
	for k := 0; k < 12; k++ {
		a := math.Pi/12 + math.Pi/6*float64(k)
		bx, by := cx+math.Cos(a)*(r+.06), cy+math.Sin(a)*(r+.06)
		m.SetMat(MatCut)
		oboxB60(m, bx, by, .1, 1.22, .09, .06, a, st.Scale(.97), st)
		oboxB60(m, bx, by, 1.22, 1.3, .06, .06, a, st, tile)
		a2 := math.Pi / 6 * float64(k)
		if math.Cos(a2-math.Pi/4) > -.2 {
			w := wallAB60(cx, cy, r, a2, .1)
			winFB60(m, w, 0, .62, .1, .46, .03, 1, br, glass)
		}
	}
	m.SetMat(MatBrick)
	m.Lathe(cx, cy, 1.5, .06, [][2]float64{{0, r + .02}, {1, r + .05}}, 24, br, false)
	m.SetMat(MatCut)
	m.Lathe(cx, cy, 1.56, .05, [][2]float64{{0, r + .06}, {1, r + .08}}, 24, st.Scale(1.05), true)
	// 제단부(동쪽)
	stripedCylB60(m, cx, .58, .1, 1.1, .42, 12, 4, st, br)
	m.SetMat(MatTile)
	m.Dome(cx, .58, 1.2, .44, .3, 12, tile)

	// 둘레 지붕과 창 뚫린 북, 금빛 돔
	m.Begin(2)
	m.SetMat(MatTile)
	m.Lathe(cx, cy, 1.6, .36, [][2]float64{{0, r + .1}, {.5, .96}, {1, .76}}, 24, tile, false)
	m.SetMat(MatCut)
	stripedCylB60(m, cx, cy, 1.9, .72, .72, 24, 3, st, br)
	for k := 0; k < 12; k++ {
		a := math.Pi/24 + math.Pi/6*float64(k)
		if math.Cos(a-math.Pi/4) > -.25 {
			w := wallAB60(cx, cy, .72*math.Cos(math.Pi/24), a, 1.9)
			winFB60(m, w, 0, .14, .12, .44, .03, 1, br, glass)
		}
		a += math.Pi / 12
		px, py := cx+math.Cos(a)*.74, cy+math.Sin(a)*.74
		m.SetMat(MatMarble)
		m.Rod(v3(px, py, 1.98), v3(px, py, 2.56), .028, .028, 5, mbl)
	}
	m.SetMat(MatCut)
	m.Lathe(cx, cy, 2.6, .07, [][2]float64{{0, .76}, {1, .82}}, 24, st.Scale(1.05), true)
	m.SetMat(MatMetal)
	m.Dome(cx, cy, 2.67, .78, .62, 20, gold)
	m.Sphere(cx, cy, 3.32, .06, 6, gold)
	crossB60(m, cx, cy, 3.36, .3, gold, false)

	// 나르텍스와 두 계단탑
	m.Begin(1)
	m.SetMat(MatCut)
	stripedBoxB60(m, 1.72, 2.5, .1, 3.28, 3.15, 1.5, 5, st, br)
	nf := wallYB60(3.15, .1)
	winFB60(m, nf, 2.5, 0, .34, .74, .05, 1, br, hexc(0x3a2a1e))
	for _, x := range []float64{2.14, 2.86} {
		winFB60(m, nf, x, .78, .1, .34, .03, 1, br, glass)
		m.SetMat(MatMarble)
		m.Rod(v3(x+ternF(x < 2.5, .12, -.12), 3.2, .1), v3(x+ternF(x < 2.5, .12, -.12), 3.2, .92), .035, .03, 6, mbl)
	}
	m.Begin(2)
	m.SetMat(MatTile)
	m.GableX(1.72, 2.5, 3.28, 3.15, 1.5, .4, .06, tile, st)
	for _, x := range []float64{1.72, 3.28} {
		m.SetMat(MatCut)
		stripedCylB60(m, x, 3.02, .1, 2.0, .3, 12, 7, st, br)
		for _, a := range []float64{math.Pi / 12, math.Pi * 5 / 12} {
			w := wallAB60(x, 3.02, .3*math.Cos(math.Pi/12), a, .1)
			winFB60(m, w, 0, 1.5, .07, .26, .02, 1, br, glass)
			winB60(m, w, 0, .7, .05, .18, 0, glass)
		}
		m.Lathe(x, 3.02, 2.1, .06, [][2]float64{{0, .31}, {1, .35}}, 12, st.Scale(1.05), true)
		m.SetMat(MatTile)
		m.Dome(x, 3.02, 2.16, .34, .3, 12, tile)
		crossB60(m, x, 3.02, 2.44, .22, gold, false)
	}

	// 안뜰(아트리움): 벽감 벽과 기둥 줄, 달개지붕, 문루, 우물
	m.Begin(1)
	m.SetMat(MatCut)
	stripedBoxB60(m, 1.5, 3.15, .1, 1.63, 4.72, .95, 3, st, br)
	stripedBoxB60(m, 3.37, 3.3, .1, 3.5, 4.72, .95, 3, st, br)
	stripedBoxB60(m, 1.5, 4.59, .1, 2.18, 4.72, .95, 3, st, br)
	stripedBoxB60(m, 2.82, 4.59, .1, 3.5, 4.72, .95, 3, st, br)
	// 바깥 버팀벽과 안쪽 벽감
	for i := 0; i < 4; i++ {
		y := 3.42 + .36*float64(i)
		m.Box(3.5, y-.06, .1, 3.58, y+.06, .8, st.Scale(.97), tile)
		winB60(m, wallXB60(1.63, .1), y+.02, .1, .2, .5, 1, st.Scale(.72))
	}
	for _, x := range []float64{1.72, 2.0, 3.0, 3.28} {
		m.Box(x-.06, 4.72, .1, x+.06, 4.8, .8, st.Scale(.97), tile)
	}
	m.SetMat(MatTile)
	for _, b := range [][4]float64{{1.48, 3.15, 1.65, 4.74}, {3.35, 3.3, 3.52, 4.74}, {1.48, 4.57, 2.18, 4.74}, {2.82, 4.57, 3.52, 4.74}} {
		m.Box(b[0], b[1], .95, b[2], b[3], 1.0, tile, tile.Scale(1.05))
	}
	// 서쪽 벽을 따라 선 기둥과 달개지붕(동쪽도 같으나 벽에 가린다)
	for i := 0; i < 6; i++ {
		y := 3.3 + .25*float64(i)
		m.SetMat(MatMarble)
		m.Rod(v3(1.84, y, .1), v3(1.84, y, .74), .032, .028, 6, mbl)
		m.Box(1.8, y-.04, .74, 1.88, y+.04, .79, mbl, mbl)
		m.Rod(v3(3.16, y, .1), v3(3.16, y, .74), .032, .028, 6, mbl)
	}
	m.SetMat(MatCut)
	m.Box(1.8, 3.2, .79, 1.88, 4.59, .85, st, st)
	m.SetMat(MatTile)
	m.Face(tile, v3(1.63, 3.15, .97), v3(1.63, 4.59, .97), v3(1.92, 4.59, .85), v3(1.92, 3.15, .85))
	m.Face(tile.Scale(.6), v3(1.92, 3.15, .85), v3(1.92, 4.59, .85), v3(1.92, 4.59, .82), v3(1.92, 3.15, .82))
	// 문루: 아치 문과 박공 지붕
	m.Begin(2)
	m.SetMat(MatCut)
	gf := wallYB60(4.76, .1)
	gb := wallB60{v3(0, 4.55, .1), v3(1, 0, 0), v3(0, -1, 0)}
	archWallB60(m, gf, 2.18, 2.82, 0, 1.25, 2.5, .36, .86, .21, 1, st, st.Scale(.82), st, true)
	archWallB60(m, gb, 2.18, 2.82, 0, 1.25, 2.5, .36, .86, 0, 1, st.Scale(.9), st, st, true)
	m.Face(st, v3(2.82, 4.55, .1), v3(2.82, 4.76, .1), v3(2.82, 4.76, 1.35), v3(2.82, 4.55, 1.35))
	m.Face(st, v3(2.18, 4.55, .1), v3(2.18, 4.76, .1), v3(2.18, 4.76, 1.35), v3(2.18, 4.55, 1.35))
	m.SetMat(MatBrick)
	for _, z := range []float64{.3, .62, 1.05} {
		bandB60(m, gf, 2.18, 2.32, z-.02, z+.02, .006, br)
		bandB60(m, gf, 2.68, 2.82, z-.02, z+.02, .006, br)
	}
	for i := 0; i < 7; i++ {
		t0, t1 := math.Pi*float64(i)/7, math.Pi*float64(i+1)/7
		if i%2 == 0 {
			m.Face(br, gf.p(2.5+math.Cos(t0)*.18, .68+math.Sin(t0)*.18, .008), gf.p(2.5+math.Cos(t1)*.18, .68+math.Sin(t1)*.18, .008),
				gf.p(2.5+math.Cos(t1)*.25, .68+math.Sin(t1)*.25, .008), gf.p(2.5+math.Cos(t0)*.25, .68+math.Sin(t0)*.25, .008))
		}
	}
	m.SetMat(MatTile)
	m.GableY(2.18, 4.55, 2.82, 4.76, 1.35, .26, .05, tile, st)
	crossB60(m, 2.5, 4.66, 1.6, .2, gold, false)
	for _, x := range []float64{2.24, 2.76} {
		m.SetMat(MatMarble)
		m.Rod(v3(x, 4.82, .1), v3(x, 4.82, .82), .035, .03, 6, mbl)
		m.Box(x-.05, 4.77, .82, x+.05, 4.87, .88, mbl, mbl)
	}
	// 우물(세례반)
	m.Begin(1)
	m.SetMat(MatMarble)
	polyB60(m, 2.5, 3.9, .1, .28, .15, .15, 8, 0, mbl, false)
	m.SetMat(MatFlat)
	polyB60(m, 2.5, 3.9, .25, .255, .12, .12, 8, 0, hexc(0x4d7f9c), true)

	// 둘레의 나무와 깃발
	for _, p := range [][3]float64{{.55, .6, 1.3}, {.5, 2.4, 1.15}, {4.45, .6, 1.3}, {4.5, 2.2, 1.1}, {.6, 4.3, 1.2}} {
		treeB60(m, p[0], p[1], p[2], .2, hexc(0x3a5f38))
	}
	m.Begin(3)
	m.Flag(4.4, 3.4, .05, 1.2, pc)
}

// ---- 리투아니아: 트라카이 섬 성 ----

// arcadeRowB60: 벽면에 n칸 아치 줄(막힌 벽감·창)을 그린다. gap은 칸 사이 벽 비율
func arcadeRowB60(m *Mesh, w wallB60, s0, s1, z0, h float64, n, kind int, gap float64, c RGB) {
	om := m.SetMat(MatFlat)
	step := (s1 - s0) / float64(n)
	for i := 0; i < n; i++ {
		m.Face(c, archB60(w, s0+step*(float64(i)+.5), z0, step*(1-gap), h, .012, kind)...)
	}
	m.SetMat(om)
}

// brickHallB60: 아래는 막돌, 위는 붉은 벽돌인 고딕 벽체(리투아니아 벽돌 고딕)
func brickHallB60(m *Mesh, x0, y0, x1, y1, z0, zs, z1 float64, stone, brick RGB) {
	m.SetMat(MatStone)
	m.Box(x0-.012, y0-.012, z0, x1+.012, y1+.012, zs, stone, stone)
	m.SetMat(MatBrick)
	m.Box(x0, y0, zs, x1, y1, z1, brick, brick)
}

// lithuaniansWonderB60: 갈베 호수 섬의 트라카이 성(14~15세기, 20세기 복원).
// 막돌 받침 위 붉은 벽돌 고딕: 안뜰을 낀 세 날개 대공 궁과 그 앞의 높은 네모 주탑(주탑), 해자 건너 사다리꼴 앞성과
// 네모 받침에서 둥글게 올라가는 모서리 탑 셋, 문탑, 호수를 건너는 긴 나무다리. 붉은 기와 고깔·맞배지붕.
func lithuaniansWonderB60(m *Mesh, civ *CivData, pc RGB) {
	stone := hexc(0x9d988a)
	brick := hexc(0xa9553a)
	tile := hexc(0xa04a32)
	white := hexc(0xe6ddcb)
	wood := hexc(0x6a5038)
	glass := hexc(0x24201e)
	const zi = .15 // 섬 위 땅 높이

	// 호수와 섬
	m.Begin(0)
	m.SetMat(MatFlat)
	wat := hexc(0x41789c)
	m.Box(.1, .1, 0, 4.9, 4.9, .04, wat.Scale(.8), wat)
	for i := 0; i < 14; i++ {
		x := .3 + math.Mod(float64(i)*1.37, 4.3)
		y := .25 + math.Mod(float64(i)*2.11, 4.4)
		m.Face(wat.Scale(1.2), v3(x, y, .043), v3(x+.3, y-.02, .043), v3(x+.3, y+.01, .043), v3(x, y+.03, .043))
	}
	m.SetMat(MatStone)
	rockB60(m, 2.33, 2.47, 2.1, 2.06, .04, .1, 1.03, 22, .4, hexc(0x8f8a7c))
	m.SetMat(MatGround)
	rockB60(m, 2.33, 2.47, 2.04, 2.0, .1, zi, 1.02, 22, .4, hexc(0x6f8c48))
	// 궁과 앞성 사이 해자
	m.SetMat(MatFlat)
	m.Face(wat.Scale(.9), v3(2.3, 1.1, zi+.003), v3(2.5, 1.1, zi+.003), v3(2.5, 3.85, zi+.003), v3(2.3, 3.85, zi+.003))

	// 대공 궁: 남·북 날개와 뒤 날개가 좁은 안뜰을 감싼다
	m.Begin(1)
	const px0, px1, py0, py1 = .42, 1.9, 1.65, 3.25
	const zs, zw = .55, 1.52
	brickHallB60(m, px0, 2.72, px1, py1, zi, zs, zw, stone, brick)
	brickHallB60(m, px0, py0, px1, 2.18, zi, zs, zw, stone, brick)
	brickHallB60(m, px0, 2.18, .84, 2.72, zi, zs, zw, stone, brick)
	brickHallB60(m, 1.74, 2.18, px1, 2.72, zi, zs, 1.3, stone, brick)
	pf := wallYB60(py1, zi)
	for i := 0; i < 6; i++ {
		x := px0 + .16 + .235*float64(i)
		winB60(m, pf, x, .18, .05, .1, 0, glass)
		winFB60(m, pf, x, .52, .08, .3, .025, 2, white, glass)
		winFB60(m, pf, x, 1.02, .06, .17, .02, 2, white, glass)
	}
	// 날개 끝 박공(동쪽, +x): 흰 회칠 뾰족 벽감
	for _, yc := range []float64{1.915, 2.985} {
		pe := wallXB60(px1, zi)
		winFB60(m, pe, yc-.12, .55, .07, .28, .02, 2, white, glass)
		winFB60(m, pe, yc+.12, .55, .07, .28, .02, 2, white, glass)
		arcadeRowB60(m, pe, yc-.2, yc+.2, zw-zi+.04, .2, 3, 2, .3, white)
	}
	m.Begin(2)
	m.SetMat(MatTile)
	m.GableX(px0, 2.72, px1, py1, zw, .5, .04, tile, brick)
	m.GableX(px0, py0, px1, 2.18, zw, .5, .04, tile.Scale(.96), brick)
	m.GableY(px0, 2.1, .84, 2.8, zw, .46, .04, tile, brick)
	// 안뜰 나무 회랑(지붕 사이로 보이는 부분)
	m.SetMat(MatPlank)
	m.Box(.84, 2.18, 1.0, 1.74, 2.26, 1.06, wood, wood)
	m.Box(.84, 2.64, 1.0, 1.74, 2.72, 1.06, wood, wood)

	// 주탑(주탑): 여섯 층, 사모지붕
	const dx, dy, dh = 1.97, 2.45, .33
	m.SetMat(MatStone)
	sqB60(m, dx, dy, zi, .62, dh+.015, dh+.015, stone, false)
	m.SetMat(MatBrick)
	sqB60(m, dx, dy, .62, 2.72, dh, dh, brick, false)
	sqB60(m, dx, dy, 2.56, 2.76, dh+.03, dh+.03, brick.Scale(1.05), true)
	df, ds := wallYB60(dy+dh, 0), wallXB60(dx+dh, 0)
	for k := 0; k < 4; k++ {
		z := .8 + .44*float64(k)
		winFB60(m, df, dx, z, .08, .22, .022, 2, white, glass)
		winFB60(m, ds, dy, z, .08, .22, .022, 2, white, glass)
	}
	arcadeRowB60(m, wallYB60(dy+dh+.03, 2.56), dx-.3, dx+.3, .03, .14, 5, 2, .35, white)
	arcadeRowB60(m, wallXB60(dx+dh+.03, 2.56), dy-.3, dy+.3, .03, .14, 5, 2, .35, white)
	// 해자 쪽 문과 도개교
	winFB60(m, ds, dy, zi+.02, .16, .32, .03, 2, white, hexc(0x1c1814))
	m.SetMat(MatPlank)
	m.Box(dx+dh, dy-.09, zi+.01, 2.52, dy+.09, zi+.04, wood, wood.Scale(1.2))
	m.Begin(3)
	m.SetMat(MatTile)
	pyrRoofB60(m, dx, dy, 2.76, dh+.07, .78, tile, tile.Scale(.94), tile)
	finialB60(m, dx, dy, 3.52, .16, hexc(0xd8b040))
	m.Flag(dx, dy, 3.6, .5, pc)

	// 앞성: 포대 건물이 붙은 성벽
	m.Begin(1)
	const fx0, fx1, fy0, fy1 = 2.52, 4.1, .95, 3.95
	brickHallB60(m, 2.85, 3.6, 3.82, fy1, zi, .5, .95, stone, brick)
	brickHallB60(m, 2.85, fy0, 3.82, 1.3, zi, .5, .95, stone, brick)
	brickHallB60(m, fx1-.13, 1.2, fx1, 3.7, zi, .5, .88, stone, brick)
	brickHallB60(m, fx0, 1.2, fx0+.1, 3.7, zi, .42, .68, stone, brick)
	ff := wallYB60(fy1, zi)
	for i := 0; i < 5; i++ {
		x := 2.98 + .18*float64(i)
		winB60(m, ff, x, .5, .05, .13, 0, glass)
	}
	fe := wallXB60(fx1, zi)
	for _, y := range []float64{1.5, 1.8, 3.1, 3.4} {
		winB60(m, fe, y, .45, .04, .13, 0, glass)
	}
	m.SetMat(MatBrick)
	m.Crenel(fx1-.13, 1.25, fx1, 3.65, .88, .07, brick)
	m.Begin(2)
	m.SetMat(MatTile)
	m.GableX(2.85, 3.6, 3.82, fy1, .95, .26, .04, tile, brick)
	m.GableX(2.85, fy0, 3.82, 1.3, .95, .26, .04, tile, brick)
	// 모서리 탑 셋: 네모 돌 받침 → 둥근 벽돌 몸 → 고깔지붕
	for _, t := range [][2]float64{{fx1, fy1}, {fx1, fy0}, {2.62, fy1}} {
		m.SetMat(MatStone)
		sqB60(m, t[0], t[1], .06, .78, .34, .31, stone, true)
		m.SetMat(MatBrick)
		m.Cylinder(t[0], t[1], .78, .98, .3, 16, brick)
		m.Lathe(t[0], t[1], 1.66, .1, [][2]float64{{0, .3}, {.4, .33}, {1, .33}}, 16, brick.Scale(1.06), false)
		for i, a := range []float64{math.Pi / 16, math.Pi * 7 / 16, math.Pi * 3 / 16, math.Pi * 5 / 16} {
			w := wallAB60(t[0], t[1], .3*math.Cos(math.Pi/16), a, .78)
			if i < 2 {
				winFB60(m, w, 0, .5, .055, .18, .018, 2, white, glass)
			} else {
				winB60(m, w, 0, .16, .04, .13, 0, glass)
			}
		}
		winB60(m, wallYB60(t[1]+.325, 0), t[0], .4, .05, .13, 0, glass)
		winB60(m, wallXB60(t[0]+.325, 0), t[1], .4, .05, .13, 0, glass)
		m.SetMat(MatTile)
		coneRoofB60(m, t[0], t[1], 1.76, .34, .72, 16, tile, tile.Scale(.94), tile)
		finialB60(m, t[0], t[1], 2.46, .14, hexc(0xd8b040))
	}
	// 문탑: 아치 통로, 사모지붕
	const gy, gh = 2.45, .27
	m.SetMat(MatStone)
	gfr := wallXB60(fx1+gh, zi)
	gbk := wallB60{v3(fx1-gh, 0, zi), v3(0, 1, 0), v3(-1, 0, 0)}
	archWallB60(m, gfr, gy-gh, gy+gh, 0, .7, gy, .24, .48, 2*gh, 2, stone, stone.Scale(.8), stone, true)
	archWallB60(m, gbk, gy-gh, gy+gh, 0, .7, gy, .24, .48, 0, 2, stone, stone, stone, true)
	m.Face(stone, v3(fx1-gh, gy+gh, zi), v3(fx1+gh, gy+gh, zi), v3(fx1+gh, gy+gh, zi+.7), v3(fx1-gh, gy+gh, zi+.7))
	m.Face(stone, v3(fx1-gh, gy-gh, zi), v3(fx1+gh, gy-gh, zi), v3(fx1+gh, gy-gh, zi+.7), v3(fx1-gh, gy-gh, zi+.7))
	m.SetMat(MatBrick)
	sqB60(m, fx1, gy, zi+.7, 1.72, gh, gh, brick, true)
	gw := wallXB60(fx1+gh, zi+.7)
	winFB60(m, gw, gy, .2, .08, .22, .02, 2, white, glass)
	arcadeRowB60(m, gw, gy-.22, gy+.22, .58, .16, 3, 2, .35, white)
	arcadeRowB60(m, wallYB60(gy+gh, zi+.7), fx1-.22, fx1+.22, .58, .16, 3, 2, .35, white)
	m.SetMat(MatTile)
	pyrRoofB60(m, fx1, gy, 1.72, gh+.05, .6, tile, tile.Scale(.94), tile)
	finialB60(m, fx1, gy, 2.3, .14, hexc(0xd8b040))

	// 긴 나무다리(말뚝, 난간)와 궁 앞 작은 다리, 안마당 우물
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Box(fx1+gh, gy-.11, zi-.02, 4.9, gy+.11, zi+.02, wood, wood.Scale(1.25))
	for x := 4.48; x < 4.9; x += .2 {
		for _, sd := range []float64{-1, 1} {
			m.Rod(v3(x, gy+sd*.1, .04), v3(x, gy+sd*.1, zi+.14), .014, .014, 4, wood.Scale(.8))
		}
	}
	for _, sd := range []float64{-1, 1} {
		m.Box(fx1+gh, gy+sd*.1-.01, zi+.12, 4.9, gy+sd*.1+.01, zi+.14, wood, wood)
	}
	m.SetMat(MatStone)
	m.Cylinder(3.3, 2.2, zi, .12, .08, 8, stone)
	m.SetMat(MatPlank)
	m.Rod(v3(3.22, 2.2, zi), v3(3.22, 2.2, zi+.3), .012, .012, 4, wood)
	m.Rod(v3(3.38, 2.2, zi), v3(3.38, 2.2, zi+.3), .012, .012, 4, wood)
	m.Rod(v3(3.2, 2.2, zi+.3), v3(3.4, 2.2, zi+.3), .012, .012, 4, wood)
	// 호수의 작은 배 둘
	for _, b := range [][3]float64{{4.2, 4.55, .5}, {.75, 4.45, -.4}} {
		m.SetMat(MatPlank)
		oboxB60(m, b[0], b[1], .04, .1, .2, .06, b[2], wood, wood.Scale(.6))
		m.Rod(v3(b[0], b[1], .1), v3(b[0], b[1], .5), .01, .008, 4, wood)
		m.SetMat(MatCloth)
		m.Face(hexc(0xe0d8c4), v3(b[0], b[1], .46), v3(b[0]+.16*math.Cos(b[2]), b[1]+.16*math.Sin(b[2]), .18), v3(b[0], b[1], .16))
	}
	// 성벽 위 나무 회랑과 앞성 마당의 헛간
	m.SetMat(MatPlank)
	m.Box(fx1-.2, 1.25, .88, fx1-.13, 2.18, .93, wood, wood)
	m.Box(fx1-.2, 2.72, .88, fx1-.13, 3.65, .93, wood, wood)
	m.Box(2.75, 1.5, zi, 3.15, 1.9, .5, wood.Scale(1.1), wood)
	m.SetMat(MatTile)
	m.GableX(2.75, 1.5, 3.15, 1.9, .5, .2, .04, tile, wood)
	for _, y := range []float64{1.8, 2.0, 2.9, 3.1} {
		winFB60(m, wallXB60(px1, zi), y, 1.02, .05, .15, .018, 2, white, glass)
	}
	for i := 0; i < 6; i++ {
		winFB60(m, wallYB60(2.18, zi), px0+.16+.235*float64(i), .9, .06, .2, .02, 2, white, glass)
	}
	// 섬 가장자리 나무
	for _, p := range [][3]float64{{.7, .95, .7}, {1.3, .75, .85}, {.5, 3.7, .75}, {1.2, 3.95, .8}, {3.3, .6, .6}} {
		treeB60(m, p[0], p[1], p[2]+zi, .2, hexc(0x3f6a3a))
	}
}

// ---- 보헤미아: 프라하 화약탑 ----

// bohemiansWonderB60: 프라하 구시가의 화약탑(1475년 마테이 레이세크, 19세기 모커 복원).
// 그을린 검은 사암의 네모 문탑: 아래층을 꿰뚫는 뾰족 아치 길, 층마다 돌림띠와 천개 아래 왕·성인 조각 줄,
// 큰 트레이서리 창, 꼭대기 회랑 네 모서리의 뾰족 지붕 작은 탑, 지붕창이 난 가파른 쐐기 지붕과 금빛 꼭대기 장식.
func bohemiansWonderB60(m *Mesh, civ *CivData, pc RGB) {
	st := hexc(0x625c54)  // 그을린 사암
	stL := hexc(0x8a8274) // 덜 그을린 돋을새김
	stD := st.Scale(.8)
	slate := hexc(0x3c4450)
	gold := hexc(0xd8b040)
	glass := hexc(0x15161c)
	const x0, x1, y0, y1 = 1.88, 3.12, 1.95, 3.05
	const zb = .08
	const cx, cy = 2.5, 2.5

	// 포장한 길(탑 밑을 지난다)과 옛 성벽 자리
	m.Begin(0)
	m.SetMat(MatStone)
	m.Box(.1, .1, 0, 4.9, 4.9, zb, hexc(0x8f8a80), hexc(0x9c978c))
	m.Face(hexc(0x77736b), v3(2.12, .1, zb+.002), v3(2.88, .1, zb+.002), v3(2.88, 4.9, zb+.002), v3(2.12, 4.9, zb+.002))

	// 아래층: 앞뒤로 뚫린 뾰족 아치 문길
	m.Begin(1)
	m.SetMat(MatCut)
	const z1 = 1.08 // 첫 돌림띠
	fr := wallYB60(y1, zb)
	bk := wallB60{v3(0, y0, zb), v3(1, 0, 0), v3(0, -1, 0)}
	archWallB60(m, fr, x0, x1, 0, z1-zb, cx, .66, .84, y1-y0, 2, st, stD, stD, true)
	archWallB60(m, bk, x0, x1, 0, z1-zb, cx, .66, .84, 0, 2, st, stD, stD, true)
	m.Face(st, v3(x1, y0, zb), v3(x1, y1, zb), v3(x1, y1, z1), v3(x1, y0, z1))
	m.Face(st, v3(x0, y0, zb), v3(x0, y1, zb), v3(x0, y1, z1), v3(x0, y0, z1))
	// 문 테두리(겹 아치)와 양옆 받침 조각
	m.SetMat(MatFlat)
	for i := 0; i < 6; i++ {
		a0, a1 := archB60(fr, cx, 0, .66, .84, .009, 2), archB60(fr, cx, 0, .78, .93, .009, 2)
		m.Face(stL, a0[2+i], a0[3+i], a1[3+i], a1[2+i])
	}
	for _, sd := range []float64{-1, 1} {
		bandB60(m, fr, cx+sd*.33, cx+sd*.39, 0, .34, .009, stL)
		m.SetMat(MatCut)
		m.Box(cx+sd*.5-.05, y1, zb, cx+sd*.5+.05, y1+.06, zb+.56, st, stL)
		statueB60(m, cx+sd*.5, y1+.035, zb+.58, .22, stL)
		m.SetMat(MatFlat)
		m.Face(stL, fr.p(cx+sd*.5-.06, .84, .012), fr.p(cx+sd*.5+.06, .84, .012), fr.p(cx+sd*.5, .98, .012))
	}

	// 몸체 위층들
	const zG = 2.78 // 회랑 바닥
	m.SetMat(MatCut)
	m.Box(x0, y0, z1, x1, y1, zG, st, st)
	// 모서리 버팀 기둥(층마다 조금씩 물러난다)과 작은 첨탑
	for _, c := range [][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}} {
		sqB60(m, c[0], c[1], zb, z1, .09, .09, st.Scale(1.05), false)
		sqB60(m, c[0], c[1], z1, 1.86, .075, .075, st.Scale(1.05), false)
		sqB60(m, c[0], c[1], 1.86, 2.4, .06, .06, st.Scale(1.05), false)
	}
	// 돌림띠
	for _, z := range []float64{z1, 1.86, 2.5} {
		m.Box(x0-.04, y0-.04, z-.03, x1+.04, y1+.04, z+.03, stL.Scale(.9), stL)
	}
	// 정면(+y) 조각 줄: 1층 왕과 문장, 2층 큰 트레이서리 창과 성인
	fu := wallYB60(y1, 0)
	su := wallXB60(x1, 0)
	deco := func(w wallB60, c, hw float64, rich bool) {
		m.SetMat(MatFlat)
		// 1층: 천개 아래 조각 줄
		n := 5
		for i := 0; i < n; i++ {
			s := c - hw + 2*hw*(float64(i)+.5)/float64(n)
			m.Face(stD.Scale(.8), archB60(w, s, z1+.12, 2*hw/float64(n)*.7, .5, .01, 2)...)
			if rich || i%2 == 0 {
				p := w.p(s, 0, .03)
				m.SetMat(MatCut)
				statueB60(m, p.X, p.Y, z1+.16, .3, stL)
				m.SetMat(MatFlat)
			}
			m.Face(stL, w.p(s-hw/float64(n)*.8, z1+.62, .014), w.p(s+hw/float64(n)*.8, z1+.62, .014), w.p(s, z1+.74, .014))
		}
		// 문장 방패 줄
		for i := 0; i < n+1; i++ {
			s := c - hw + 2*hw*float64(i)/float64(n)
			col := []RGB{hexc(0xa8342a), gold, hexc(0x2a4a8a)}[i%3]
			m.Face(col, w.p(s-.03, z1+.1, .016), w.p(s+.03, z1+.1, .016), w.p(s+.03, z1+.05, .016), w.p(s, z1+.02, .016), w.p(s-.03, z1+.05, .016))
		}
		// 2층: 가운데 큰 창(트레이서리), 양옆 막힌 창
		m.Face(stL, archB60(w, c, 1.94, .28, .5, .009, 2)...)
		m.Face(glass, archB60(w, c, 1.97, .22, .44, .016, 2)...)
		bandB60(m, w, c-.012, c+.012, 1.97, 2.3, .022, stL)
		bandB60(m, w, c-.11, c+.11, 2.2, 2.22, .022, stL)
		for _, sd := range []float64{-1, 1} {
			m.Face(stD.Scale(.8), archB60(w, c+sd*hw*.66, 1.94, .16, .46, .01, 2)...)
			if rich {
				p := w.p(c+sd*hw*.66, 0, .03)
				m.SetMat(MatCut)
				statueB60(m, p.X, p.Y, 1.98, .26, stL)
				m.SetMat(MatFlat)
			}
		}
		// 3층: 회랑 아래 막힌 아치 줄과 금빛 점
		arcadeRowB60(m, w, c-hw, c+hw, 2.54, .2, 8, 2, .3, stD.Scale(.8))
		for i := 0; i < 5; i++ {
			s := c - hw + 2*hw*(float64(i)+.5)/5
			m.Face(gold, w.p(s-.015, 2.44, .016), w.p(s+.015, 2.44, .016), w.p(s+.015, 2.47, .016), w.p(s-.015, 2.47, .016))
		}
	}
	deco(fu, cx, .5, true)
	deco(su, cy, .43, false)

	// 회랑: 내민 난간과 까치발, 모서리 작은 탑 넷
	m.Begin(2)
	m.SetMat(MatCut)
	for x := x0; x < x1+.01; x += .124 {
		m.Box(x-.02, y1, zG-.1, x+.02, y1+.07, zG, stD, st)
	}
	for y := y0; y < y1+.01; y += .1222 {
		m.Box(x1, y-.02, zG-.1, x1+.07, y+.02, zG, stD, st)
	}
	m.Box(x0-.08, y0-.08, zG, x1+.08, y1+.08, zG+.04, stL.Scale(.9), stL)
	m.Box(x0-.08, y0-.08, zG+.04, x1+.08, y1+.08, zG+.2, st, st)
	m.SetMat(MatFlat)
	m.Box(x0-.04, y0-.04, zG+.2, x1+.04, y1+.04, zG+.205, stD.Scale(.7), stD.Scale(.7))
	arcadeRowB60(m, wallYB60(y1+.08, zG), x0-.02, x1+.02, .06, .11, 12, 2, .35, glass)
	arcadeRowB60(m, wallXB60(x1+.08, zG), y0-.02, y1+.02, .06, .11, 11, 2, .35, glass)
	for _, c := range [][2]float64{{x0 - .04, y0 - .04}, {x1 + .04, y0 - .04}, {x1 + .04, y1 + .04}, {x0 - .04, y1 + .04}} {
		m.SetMat(MatCut)
		polyB60(m, c[0], c[1], 2.36, 2.56, .03, .13, 8, math.Pi/8, st, false)
		polyB60(m, c[0], c[1], 2.56, 3.16, .13, .13, 8, math.Pi/8, st.Scale(1.04), false)
		polyB60(m, c[0], c[1], 3.12, 3.18, .15, .15, 8, math.Pi/8, stL, true)
		for _, a := range []float64{0, math.Pi / 2, math.Pi / 4} {
			winB60(m, wallAB60(c[0], c[1], .13*math.Cos(math.Pi/8), a, 2.56), 0, .3, .05, .2, 2, glass)
		}
		m.SetMat(MatSlate)
		polyB60(m, c[0], c[1], 3.18, 3.82, .15, 0, 8, math.Pi/8, slate, false)
		finialB60(m, c[0], c[1], 3.8, .16, gold)
	}

	// 가파른 쐐기 지붕: 지붕창, 용마루 양끝 금빛 장식
	m.Begin(3)
	m.SetMat(MatSlate)
	const zr, rh = zG + .2, 1.5
	m.Hip(x0+.04, y0+.04, x1-.04, y1-.04, zr, rh, 0, .3, slate)
	for _, sd := range []float64{-1, 1} {
		// 지붕창(+y 경사면과 +x 경사면)
		xx := cx + sd*.25
		m.SetMat(MatCut)
		m.Box(xx-.06, y1-.24, zr+.2, xx+.06, y1-.1, zr+.42, st, st)
		winB60(m, wallYB60(y1-.1, zr+.2), xx, .06, .06, .13, 2, glass)
		m.SetMat(MatSlate)
		m.GableY(xx-.06, y1-.3, xx+.06, y1-.1, zr+.42, .16, .02, slate.Scale(.9), st)
		rx := cx + sd*.19
		finialB60(m, rx, cy, zr+rh-.02, .3, gold)
		m.SetMat(MatSlate)
	}
	m.SetMat(MatCut)
	m.Box(x1-.26, cy-.06, zr+.2, x1-.1, cy+.06, zr+.42, st, st)
	winB60(m, wallXB60(x1-.1, zr+.2), cy, .06, .06, .13, 2, glass)
	m.SetMat(MatSlate)
	m.GableX(x1-.32, cy-.06, x1-.1, cy+.06, zr+.42, .16, .02, slate.Scale(.9), st)
	m.Box(cx-.19, cy-.012, zr+rh-.01, cx+.19, cy+.012, zr+rh+.03, slate.Scale(.8), slate.Scale(.8))

	// 양옆에 남은 옛 성벽 토막과 가로등, 깃발
	m.Begin(1)
	m.SetMat(MatStone)
	wl := hexc(0x8c867a)
	m.Box(.3, 2.3, zb, x0, 2.7, .8, wl, wl.Scale(1.06))
	m.Box(x1, 2.3, zb, 4.7, 2.7, .8, wl, wl.Scale(1.06))
	m.Crenel(.3, 2.3, x0, 2.7, .8, .09, wl)
	m.Crenel(x1, 2.3, 4.7, 2.7, .8, .09, wl)
	m.SetMat(MatMetal)
	for _, p := range [][2]float64{{2.0, 4.2}, {3.0, 4.2}} {
		m.Rod(v3(p[0], p[1], zb), v3(p[0], p[1], .62), .014, .012, 4, hexc(0x2a2a2a))
		m.SetMat(MatFlat)
		m.Glow(hexc(0xffd070), v3(p[0]-.03, p[1], .62), v3(p[0]+.03, p[1], .62), v3(p[0]+.02, p[1], .7), v3(p[0]-.02, p[1], .7))
		m.SetMat(MatMetal)
	}
	m.Begin(3)
	m.Flag(4.55, 2.5, .8, .8, pc)
}

// ---- 폴란드: 바벨 대성당 ----

// chapelB60: 르네상스 예배당(네모 몸, 팔각 북의 둥근 창, 돔, 채광탑). 지그문트 예배당과 바사 예배당
func chapelB60(m *Mesh, cx, cy, hs, z0 float64, wall, dome, lant RGB, scales bool) {
	m.SetMat(MatCut)
	sqB60(m, cx, cy, z0, z0+.95, hs, hs, wall, true)
	m.Box(cx-hs-.02, cy-hs-.02, z0+.88, cx+hs+.02, cy+hs+.02, z0+.95, wall.Scale(1.06), wall.Scale(1.1))
	f, s := wallYB60(cy+hs, z0), wallXB60(cx+hs, z0)
	om := m.SetMat(MatFlat)
	for _, w := range []struct {
		w wallB60
		c float64
	}{{f, cx}, {s, cy}} {
		// 벽기둥과 벽감
		for _, sd := range []float64{-1, 0, 1} {
			if sd != 0 {
				bandB60(m, w.w, w.c+sd*hs-.05*sd, w.c+sd*hs, 0, .88, .008, wall.Scale(1.08))
				bandB60(m, w.w, w.c+sd*hs*.36-.015, w.c+sd*hs*.36+.015, .08, .82, .008, wall.Scale(1.08))
			}
		}
		m.Face(wall.Scale(.8), archB60(w.w, w.c, .2, hs*.5, .5, .01, 1)...)
		bandB60(m, w.w, w.c-hs, w.c+hs, .08, .11, .012, wall.Scale(.88))
	}
	m.SetMat(MatCut)
	r := hs * .98
	polyB60(m, cx, cy, z0+.95, z0+1.32, r, r, 8, math.Pi/8, wall, true)
	polyB60(m, cx, cy, z0+1.28, z0+1.34, r+.03, r+.03, 8, math.Pi/8, wall.Scale(1.08), true)
	m.SetMat(MatFlat)
	for k := 0; k < 8; k++ {
		a := math.Pi / 4 * float64(k)
		if math.Cos(a-math.Pi/4) < -.1 {
			continue
		}
		w := wallAB60(cx, cy, r*math.Cos(math.Pi/8), a, z0+.95)
		var ring []V3
		for i := 0; i < 8; i++ {
			t := 2 * math.Pi * float64(i) / 8
			ring = append(ring, w.p(math.Cos(t)*.06, .17+math.Sin(t)*.06, .012))
		}
		m.Face(hexc(0x24222a), ring...)
	}
	if scales {
		m.SetMat(MatMetal)
	} else {
		m.SetMat(MatSlate)
	}
	m.Lathe(cx, cy, z0+1.34, .4, [][2]float64{{0, r}, {.2, r * .97}, {.45, r * .82}, {.7, r * .56}, {.9, r * .26}, {1, r * .2}}, 12, dome, true)
	// 채광탑과 꼭대기 장식
	m.SetMat(MatCut)
	m.Cylinder(cx, cy, z0+1.74, .16, r*.19, 8, lant)
	m.SetMat(MatMetal)
	m.Lathe(cx, cy, z0+1.9, .12, [][2]float64{{0, r * .24}, {.5, r * .16}, {1, 0}}, 8, dome, false)
	m.Sphere(cx, cy, z0+2.05, .03, 5, hexc(0xe2b844))
	crossB60(m, cx, cy, z0+2.07, .14, hexc(0xe2b844), false)
	m.SetMat(om)
}

// polesWonderB60: 크라쿠프 바벨 언덕의 대성당(14세기 고딕 본체, 16~18세기 예배당과 탑 머리).
// 남서쪽에서 본 모습: 벽돌과 석회암의 삼랑식 본당, 북쪽의 시계탑(바로크 투구 지붕)과 지그문트 탑,
// 남쪽의 은종탑, 그 옆 금빛 비늘 돔의 지그문트 예배당과 쌍둥이 바사 예배당, 서쪽 박공 정면과 양옆 작은 예배당.
func polesWonderB60(m *Mesh, civ *CivData, pc RGB) {
	lime := hexc(0xd9d0ba)  // 석회암
	brick := hexc(0xa5583e) // 고딕 벽돌
	cop := hexc(0x5f9684)   // 녹청 낀 구리 지붕
	copD := cop.Scale(.8)
	gold := hexc(0xe2b844)
	glass := hexc(0x23222c)
	const zb = .1
	const nx0, nx1 = .95, 3.85 // 본당 길이(서쪽 정면이 +x)
	const ny0, ny1 = 2.0, 2.72 // 중랑
	const ay0, ay1 = 1.62, 3.1 // 측랑 바깥

	// 언덕 위 포장 마당
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(.1, .1, 0, 4.9, 4.9, zb, hexc(0xaaa493), hexc(0xb8b2a0))
	m.SetMat(MatFlat)
	m.Face(hexc(0x9a9484), v3(3.85, 2.16, zb+.002), v3(4.9, 2.16, zb+.002), v3(4.9, 2.56, zb+.002), v3(3.85, 2.56, zb+.002))

	// 측랑과 회랑(낮은 석회암 벽, 달개지붕)
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(nx0, ay0, zb, nx1, ay1, 1.0, lime, lime)
	m.Box(.55, 1.75, zb, nx0, 2.97, .9, lime, lime)
	m.SetMat(MatSlate)
	m.Face(cop, v3(nx0, ay1+.03, 1.0), v3(nx1, ay1+.03, 1.0), v3(nx1, ny1, 1.3), v3(nx0, ny1, 1.3))
	m.Face(cop, v3(nx0, ay0-.03, 1.0), v3(nx1, ay0-.03, 1.0), v3(nx1, ny0, 1.3), v3(nx0, ny0, 1.3))
	m.Hip(.55, 1.75, nx0+.1, 2.97, .9, .3, .03, .5, cop)

	// 중랑: 벽돌 고창층과 뾰족 창, 버팀벽, 구리 맞배지붕
	m.Begin(2)
	m.SetMat(MatBrick)
	m.Box(nx0, ny0, 1.0, nx1, ny1, 1.82, brick, brick)
	cl := wallYB60(ny1, 1.0)
	for i := 0; i < 7; i++ {
		x := nx0 + .22 + .39*float64(i)
		winFB60(m, cl, x, .32, .1, .38, .022, 2, lime, glass)
		m.SetMat(MatCut)
		m.Box(x+.165, ny1, 1.25, x+.225, ny1+.05, 1.78, lime, lime)
		m.SetMat(MatBrick)
	}
	m.SetMat(MatCut)
	m.Box(nx0-.02, ny0-.02, 1.78, nx1+.02, ny1+.02, 1.84, lime.Scale(1.04), lime.Scale(1.08))
	m.SetMat(MatSlate)
	m.GableX(nx0, ny0, nx1, ny1, 1.84, .52, .04, cop, brick)
	// 익랑(남북 박공)과 교차부 작은 첨탑
	m.SetMat(MatBrick)
	m.Box(1.42, ay0+.1, 1.0, 1.86, ay1-.1, 1.82, brick, brick)
	winFB60(m, wallYB60(ay1-.1, 1.0), 1.64, .2, .14, .5, .025, 2, lime, glass)
	m.SetMat(MatSlate)
	m.GableY(1.42, ay0+.1, 1.86, ay1-.1, 1.82, .5, .04, cop, brick)
	m.SetMat(MatMetal)
	polyB60(m, 1.64, 2.36, 2.3, 2.5, .07, .07, 8, 0, copD, false)
	polyB60(m, 1.64, 2.36, 2.5, 3.0, .09, 0, 8, 0, cop, false)
	crossB60(m, 1.64, 2.36, 2.98, .16, gold, false)

	// 서쪽 정면: 계단식 박공, 큰 뾰족 창과 둥근 창, 바로크 문, 양옆 작은 고딕 예배당
	m.SetMat(MatCut)
	wf := wallXB60(nx1, zb)
	m.Box(nx1-.05, ny0-.06, zb, nx1+.03, ny1+.06, 1.84, lime, lime)
	wf2 := wallXB60(nx1+.03, zb)
	m.SetMat(MatBrick)
	m.Face(brick, wf2.p(ny0-.06, 1.74, .004), wf2.p(ny1+.06, 1.74, .004), wf2.p(2.36, 2.42, .004))
	m.SetMat(MatCut)
	for i := 0; i < 5; i++ {
		t := float64(i) / 5
		yy := (ny1 + .06 - 2.36) * (1 - t)
		m.Box(nx1-.05, 2.36-yy, 1.74+.68*t, nx1+.035, 2.36+yy, 1.74+.68*t+.03, lime, lime)
	}
	m.Box(nx1-.03, 2.33, 2.38, nx1+.035, 2.39, 2.52, lime, lime)
	crossB60(m, nx1, 2.36, 2.52, .16, gold, false)
	winFB60(m, wf2, 2.36, 1.02, .2, .52, .03, 2, lime.Scale(1.1), glass)
	{
		var ring, in []V3
		for i := 0; i < 10; i++ {
			t := 2 * math.Pi * float64(i) / 10
			ring = append(ring, wf2.p(2.36+math.Cos(t)*.1, 1.86+math.Sin(t)*.1, .009))
			in = append(in, wf2.p(2.36+math.Cos(t)*.07, 1.86+math.Sin(t)*.07, .016))
		}
		m.SetMat(MatFlat)
		m.Face(lime.Scale(1.1), ring...)
		m.Face(glass, in...)
	}
	// 바로크 문과 계단
	m.SetMat(MatCut)
	m.Box(nx1+.03, 2.18, zb, nx1+.14, 2.54, .82, lime.Scale(1.04), lime.Scale(1.08))
	m.Face(lime.Scale(1.08), v3(nx1+.14, 2.16, .82), v3(nx1+.14, 2.56, .82), v3(nx1+.14, 2.36, .98))
	winFB60(m, wallXB60(nx1+.14, zb), 2.36, 0, .16, .52, .03, 1, hexc(0x4a4038), hexc(0x2a2018))
	for i := 0; i < 3; i++ {
		m.Box(nx1+.14, 2.14-.03*float64(i), zb, nx1+.2+.06*float64(i), 2.58+.03*float64(i), zb+.09-.03*float64(i), lime.Scale(.92), lime)
	}
	_ = wf
	// 정면 양옆 예배당(성 삼위일체·성 십자가)
	for _, c := range [][2]float64{{ay0, ny0 - .06}, {ny1 + .06, ay1}} {
		m.SetMat(MatCut)
		m.Box(nx1-.5, c[0], zb, nx1+.1, c[1], 1.12, lime, lime)
		w := wallXB60(nx1+.1, zb)
		winFB60(m, w, (c[0]+c[1])/2, .3, .1, .46, .022, 2, lime.Scale(1.1), glass)
		m.SetMat(MatSlate)
		m.Hip(nx1-.5, c[0], nx1+.1, c[1], 1.12, .34, .03, .3, cop)
	}

	// 시계탑(북서, 가장 높다): 석회암 아래층, 벽돌 위층, 시계, 성인상이 선 바로크 투구 지붕
	m.Begin(2)
	const kx, ky, kh = 3.42, 1.45, .32
	m.SetMat(MatCut)
	sqB60(m, kx, ky, zb, 1.5, kh+.01, kh+.01, lime, false)
	m.SetMat(MatBrick)
	sqB60(m, kx, ky, 1.5, 2.86, kh, kh, brick, false)
	m.SetMat(MatCut)
	sqB60(m, kx, ky, 2.86, 2.96, kh+.04, kh+.04, lime, true)
	for _, z := range []float64{1.5, 2.2} {
		sqB60(m, kx, ky, z-.03, z+.03, kh+.03, kh+.03, lime.Scale(1.05), true)
	}
	for _, w := range []struct {
		w wallB60
		c float64
	}{{wallYB60(ky+kh, 0), kx}, {wallXB60(kx+kh, 0), ky}} {
		winFB60(m, w.w, w.c, 1.66, .1, .34, .02, 2, lime, glass)
		winFB60(m, w.w, w.c-.12, 2.3, .09, .3, .02, 2, lime, glass)
		winFB60(m, w.w, w.c+.12, 2.3, .09, .3, .02, 2, lime, glass)
		winB60(m, w.w, w.c, .6, .06, .2, 0, glass)
		// 시계
		var ring, in []V3
		for i := 0; i < 10; i++ {
			t := 2 * math.Pi * float64(i) / 10
			ring = append(ring, w.w.p(w.c+math.Cos(t)*.1, 2.74+math.Sin(t)*.1, .01))
			in = append(in, w.w.p(w.c+math.Cos(t)*.075, 2.74+math.Sin(t)*.075, .018))
		}
		m.SetMat(MatFlat)
		m.Face(gold, ring...)
		m.Face(hexc(0x1c2434), in...)
		m.Face(gold, w.w.p(w.c-.006, 2.74, .024), w.w.p(w.c+.006, 2.74, .024), w.w.p(w.c+.006, 2.8, .024), w.w.p(w.c-.006, 2.8, .024))
	}
	m.Begin(3)
	if civ.heritageYear >= 1715 {
		m.SetMat(MatMetal)
		m.Lathe(kx, ky, 2.96, 1.4, [][2]float64{{0, .4}, {.06, .38}, {.16, .3}, {.26, .17}, {.3, .15}, {.46, .15}, {.48, .21}, {.56, .2}, {.66, .11}, {.74, .06}, {.8, .08}, {.86, .04}, {1, .01}}, 8, cop, false)
		m.SetMat(MatFlat)
		for i := 0; i < 8; i++ {
			a := math.Pi/8 + math.Pi/4*float64(i)
			if math.Cos(a-math.Pi/4) > -.1 {
				winB60(m, wallAB60(kx, ky, .15*math.Cos(math.Pi/8), a, 2.96+1.4*.3), 0, .04, .06, .16, 1, glass)
			}
		}
		m.SetMat(MatMetal)
		m.Sphere(kx, ky, 4.38, .035, 5, gold)
		crossB60(m, kx, ky, 4.4, .2, gold, false)
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			statueB60(m, kx+d[0]*.3, ky+d[1]*.3, 2.96, .26, gold.Scale(.95))
		}

	} else {
		m.SetMat(MatSlate)
		m.Pyramid(kx-.38, ky-.38, kx+.38, ky+.38, 2.96, .71, cLead)
		crossB60(m, kx, ky, 3.67, .18, gold, false)
	}
	// 지그문트 탑(북쪽, 굵고 조금 낮다): 큰 종 창, 낮은 투구 지붕
	m.Begin(2)
	const sx, sy, shh = 2.5, 1.36, .36
	m.SetMat(MatCut)
	sqB60(m, sx, sy, zb, 1.3, shh+.01, shh+.01, lime, false)
	m.SetMat(MatBrick)
	sqB60(m, sx, sy, 1.3, 2.42, shh, shh, brick, false)
	m.SetMat(MatCut)
	sqB60(m, sx, sy, 2.42, 2.5, shh+.04, shh+.04, lime, true)
	sqB60(m, sx, sy, 1.27, 1.33, shh+.03, shh+.03, lime.Scale(1.05), true)
	for _, w := range []struct {
		w wallB60
		c float64
	}{{wallYB60(sy+shh, 0), sx}, {wallXB60(sx+shh, 0), sy}} {
		winFB60(m, w.w, w.c-.14, 1.82, .12, .42, .022, 2, lime, glass)
		winFB60(m, w.w, w.c+.14, 1.82, .12, .42, .022, 2, lime, glass)
		winB60(m, w.w, w.c, 1.45, .06, .2, 0, glass)
	}
	m.Begin(3)
	m.SetMat(MatMetal)
	m.Lathe(sx, sy, 2.5, .95, [][2]float64{{0, .43}, {.1, .4}, {.3, .28}, {.42, .14}, {.46, .12}, {.62, .12}, {.64, .17}, {.74, .12}, {.86, .04}, {1, .01}}, 8, cop.Scale(.94), false)
	m.Sphere(sx, sy, 3.46, .03, 5, gold)
	crossB60(m, sx, sy, 3.47, .18, gold, false)

	// 남쪽 예배당 줄: (서쪽부터) 성 십자가, 포토츠키, 은종탑, 바사, 지그문트(금빛 돔), 동쪽 낮은 예배당들
	m.Begin(2)
	m.SetMat(MatCut)
	m.Box(.95, ay1, zb, 1.3, ay1+.42, .85, lime, lime)
	m.SetMat(MatSlate)
	m.Hip(.95, ay1, 1.3, ay1+.42, .85, .26, .03, .2, cop)
	winFB60(m, wallYB60(ay1+.42, zb), 1.12, .25, .09, .36, .02, 2, lime.Scale(1.1), glass)
	chapelB60(m, 1.62, ay1+.28, .27, zb, lime, gold, lime, true)                       // 지그문트 예배당
	chapelB60(m, 2.22, ay1+.28, .27, zb, lime.Scale(.97), hexc(0x6a6258), lime, false) // 바사 예배당
	// 은종탑: 로마네스크 아래층, 뾰족한 구리 지붕과 모서리 작은 탑
	const bx, by, bh = 2.82, 3.36, .24
	m.SetMat(MatCut)
	sqB60(m, bx, by, zb, 1.7, bh+.01, bh+.01, lime.Scale(.95), false)
	m.SetMat(MatBrick)
	sqB60(m, bx, by, 1.7, 2.38, bh, bh, brick, false)
	m.SetMat(MatCut)
	sqB60(m, bx, by, 2.38, 2.45, bh+.03, bh+.03, lime, true)
	sqB60(m, bx, by, 1.67, 1.73, bh+.025, bh+.025, lime.Scale(1.05), true)
	for _, w := range []struct {
		w wallB60
		c float64
	}{{wallYB60(by+bh, 0), bx}, {wallXB60(bx+bh, 0), by}} {
		winFB60(m, w.w, w.c, 1.86, .1, .34, .02, 2, lime, glass)
		winB60(m, w.w, w.c, 1.1, .05, .2, 1, glass)
		winB60(m, w.w, w.c, .5, .05, .16, 1, glass)
	}
	m.Begin(3)
	m.SetMat(MatMetal)
	polyB60(m, bx, by, 2.45, 2.6, .32, .2, 8, math.Pi/8, cop, false)
	polyB60(m, bx, by, 2.6, 3.55, .2, 0, 8, math.Pi/8, cop, false)
	m.Sphere(bx, by, 3.55, .028, 5, gold)
	crossB60(m, bx, by, 3.56, .16, gold, false)
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		tx, ty := bx+d[0]*.23, by+d[1]*.23
		polyB60(m, tx, ty, 2.45, 2.56, .05, .05, 6, 0, lime, false)
		polyB60(m, tx, ty, 2.56, 2.82, .06, 0, 6, 0, cop, false)
	}
	// 포토츠키 예배당(낮은 돔과 채광탑)
	m.Begin(2)
	m.SetMat(MatCut)
	m.Box(3.1, ay1, zb, 3.56, ay1+.44, .95, lime, lime)
	winFB60(m, wallYB60(ay1+.44, zb), 3.33, .3, .1, .36, .02, 1, lime.Scale(1.1), glass)
	m.SetMat(MatSlate)
	m.Dome(3.33, ay1+.22, .95, .22, .2, 10, hexc(0x6a6258))
	m.SetMat(MatCut)
	m.Cylinder(3.33, ay1+.22, 1.14, .1, .045, 6, lime)
	m.SetMat(MatMetal)
	m.Cone(3.33, ay1+.22, 1.24, .1, .06, 6, cop)

	// 예배당 사이 버팀벽(작은 첨탑)과 동쪽 회랑 창
	m.Begin(2)
	for _, x := range []float64{1.32, 1.92, 2.52, 3.08, 3.58} {
		m.SetMat(MatCut)
		m.Box(x-.03, ay1, zb, x+.03, ay1+.1, 1.05, lime, lime)
		sqB60(m, x, ay1+.05, 1.05, 1.3, .035, 0, lime.Scale(1.05), false)
	}
	for _, x := range []float64{.66, .84} {
		winFB60(m, wallYB60(2.97, zb), x, .22, .07, .34, .02, 2, lime.Scale(1.1), glass)
	}
	// 북쪽 측랑의 버팀벽, 마당 담과 문, 깃발
	m.Begin(1)
	m.SetMat(MatCut)
	for _, x := range []float64{1.15, 1.95, 3.0} {
		m.Box(x-.04, ay0-.08, zb, x+.04, ay0, .9, lime, lime)
	}
	m.Box(4.3, .3, zb, 4.42, 2.0, .45, lime.Scale(.95), lime)
	m.Box(4.3, 2.72, zb, 4.42, 4.7, .45, lime.Scale(.95), lime)
	m.Box(4.26, 1.96, zb, 4.46, 2.1, .85, lime, lime)
	m.Box(4.26, 2.62, zb, 4.46, 2.76, .85, lime, lime)
	m.Sphere(4.36, 2.03, .9, .05, 6, lime)
	m.Sphere(4.36, 2.69, .9, .05, 6, lime)
	m.Begin(3)
	m.Flag(4.36, 4.6, .45, .9, pc)
}

// ---- 데인: 옐링 왕실 기념물군 ----

// danesWonderB60: 유틀란트 옐링의 왕실 기념물군(10세기). 북쪽·남쪽의 꼭대기가 평평한 큰 봉분 둘, 그 사이의 교회,
// 교회 앞 하랄 블로탄의 큰 룬 비석(세 면: 뱀에 감긴 짐승, 그리스도, 명문)과 고름의 작은 비석,
// 두 봉분을 꿰는 뾰족한 배 모양 석렬, 전체를 두른 나무 울과 트렐레보르 꼴 긴 집.
// 교회는 지금의 석조 교회가 아니라 하랄 시대의 목조 교회로 그렸다(터만 남아 모습은 추정).
func danesWonderB60(m *Mesh, civ *CivData, pc RGB) {
	grass := hexc(0x74904e)
	turf := hexc(0x67873f)
	grey := hexc(0xa5a294)
	wd := hexc(0x7c5c40)
	rf := hexc(0x5c4a36)
	d := v3(.7071, -.7071, 0) // 북쪽 봉분 방향(석렬의 긴 축)
	e := v3(.7071, .7071, 0)

	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .06, grass.Scale(.9), grass)
	m.SetMat(MatFlat)
	m.Face(hexc(0xb3a57e), v3(3.05, 2.38, .062), v3(4.9, 2.38, .062), v3(4.9, 2.62, .062), v3(3.05, 2.62, .062))
	m.Face(hexc(0xb3a57e), v3(2.2, 2.82, .062), v3(2.9, 2.82, .062), v3(2.9, 3.5, .062), v3(2.2, 3.5, .062))

	// 두 봉분: 꼭대기가 평평하고, 오르는 길이 있다
	type mound struct{ x, y, r, h, pa float64 }
	mounds := []mound{{3.74, 1.26, .98, .76, 1.9}, {1.28, 3.72, 1.06, .88, .25}}
	prof := [][2]float64{{0, 1}, {.14, .95}, {.42, .8}, {.72, .6}, {.93, .42}, {1, .37}}
	for _, md := range mounds {
		m.Begin(1)
		m.SetMat(MatGround)
		var pr [][2]float64
		for _, q := range prof {
			pr = append(pr, [2]float64{q[0], q[1] * md.r})
		}
		m.Lathe(md.x, md.y, .06, md.h, pr, 22, turf, true)
		m.Lathe(md.x, md.y, .06+md.h, .012, [][2]float64{{0, md.r * .33}, {1, md.r * .3}}, 16, turf.Scale(1.12), true)
		m.SetMat(MatFlat)
		for k := 0; k+1 < len(prof); k++ {
			dl := .07
			q := func(i int, sd float64) V3 {
				r := prof[i][1]*md.r + .012
				return v3(md.x+math.Cos(md.pa+sd*dl/r)*r, md.y+math.Sin(md.pa+sd*dl/r)*r, .07+md.h*prof[i][0])
			}
			m.Face(hexc(0xb3a57e), q(k, -1), q(k, 1), q(k+1, 1), q(k+1, -1))
		}
	}
	// 북쪽 봉분 꼭대기의 기념 기둥
	m.Begin(2)
	m.SetMat(MatPlank)
	m.Rod(v3(3.74, 1.26, .82), v3(3.74, 1.26, 1.3), .025, .02, 5, wd.Scale(.8))
	m.SetMat(MatCloth)
	m.Face(pc, v3(3.74, 1.26, 1.28), v3(3.9, 1.1, 1.24), v3(3.9, 1.1, 1.08), v3(3.74, 1.26, 1.1))

	// 배 모양 석렬: 두 봉분을 꿰는 뾰족한 타원으로 선돌을 세웠다
	m.Begin(1)
	m.SetMat(MatRock)
	const ns = 30
	for i := 0; i < ns; i++ {
		t := -1 + 2*(float64(i)+.5)/ns
		for _, sd := range []float64{-1, 1} {
			al := t * 3.12
			ac := sd * .98 * math.Pow(1-t*t, .7)
			x, y := 2.5+d.X*al+e.X*ac, 2.5+d.Y*al+e.Y*ac
			skip := x > 1.35 && x < 3.2 && y > 2.0 && y < 3.0
			for _, md := range mounds {
				if math.Hypot(x-md.x, y-md.y) < md.r*1.02 {
					skip = true
				}
			}
			if skip {
				continue
			}
			h := .2 + .06*math.Sin(float64(i)*2.7+sd)
			m.Lathe(x, y, .06, h, [][2]float64{{0, .075}, {.55, .065}, {.9, .035}, {1, .015}}, 5, grey.Scale(.92+.1*math.Sin(float64(i))), true)
		}
	}

	// 하랄 시대 목조 교회: 통기둥 사이 세로 널벽, 너와 맞배지붕, 좁은 성단소
	m.Begin(2)
	m.SetMat(MatPlank)
	m.Box(2.0, 2.18, .06, 3.05, 2.82, .74, wd, wd)
	m.Box(1.52, 2.3, .06, 2.0, 2.7, .6, wd, wd)
	for _, x := range []float64{2.0, 2.26, 2.52, 2.78, 3.05} {
		m.Rod(v3(x, 2.82, .06), v3(x, 2.82, .74), .028, .028, 6, wd.Scale(.75))
	}
	for _, y := range []float64{2.18, 2.82} {
		m.Rod(v3(3.05, y, .06), v3(3.05, y, .74), .028, .028, 6, wd.Scale(.75))
	}
	m.Rod(v3(1.52, 2.7, .06), v3(1.52, 2.7, .6), .026, .026, 6, wd.Scale(.75))
	m.SetMat(MatSlate)
	m.GableX(2.0, 2.18, 3.05, 2.82, .74, .58, .07, rf, wd)
	m.GableX(1.52, 2.3, 2.02, 2.7, .6, .4, .06, rf, wd)
	m.SetMat(MatPlank)
	m.Box(1.96, 2.49, 1.3, 3.09, 2.51, 1.36, wd.Scale(.7), wd.Scale(.7))
	dragonB60(m, v3(3.1, 2.5, 1.32), 1, 0, .7, wd.Scale(.85))
	dragonB60(m, v3(1.95, 2.5, 1.32), -1, 0, .7, wd.Scale(.85))
	crossB60(m, 1.5, 2.5, 1.0, .2, hexc(0x3a2c20), false)
	winFB60(m, wallXB60(3.05, .06), 2.5, 0, .18, .42, .04, 1, wd.Scale(1.3), hexc(0x1c1612))
	cw := wallYB60(2.82, .06)
	for _, x := range []float64{2.13, 2.39, 2.65, 2.91} {
		winB60(m, cw, x, .4, .05, .14, 1, hexc(0x1c1612))
	}
	winB60(m, wallYB60(2.7, .06), 1.76, .3, .05, .12, 1, hexc(0x1c1612))

	// 하랄의 큰 룬 비석(세 면, 채색 추정)과 고름의 작은 비석
	m.Begin(3)
	m.SetMat(MatRock)
	const hx, hy, hh = 2.38, 3.28, .56
	a0 := 40 * math.Pi / 180
	polyB60(m, hx, hy, .06, .06+hh, .22, .13, 3, a0, grey, true)
	hp := func(a, s, z float64) V3 {
		ap := (.22-.09*z/hh)/2 + .01
		return wallAB60(hx, hy, ap, a, .06).p(s*(1-.4*z/hh), z, 0)
	}
	m.SetMat(MatFlat)
	red, yel, blu := hexc(0xa8402e), hexc(0xd8b040), hexc(0x35588a)
	for i, a := range []float64{100 * math.Pi / 180, -20 * math.Pi / 180} {
		line := func(s0, z0, s1, z1, t float64, c RGB) {
			m.Face(c, hp(a, s0, z0), hp(a, s1, z1), hp(a, s1, z1+t), hp(a, s0, z0+t))
		}
		line(-.15, .05, .15, .05, .02, red)
		line(-.15, .46, .15, .46, .02, red)
		line(-.15, .05, -.13, .46, .02, red)
		line(.13, .05, .15, .46, .02, red)
		if i == 0 {
			// 뱀에 감긴 큰 짐승
			m.Face(yel, hp(a, -.09, .14), hp(a, .08, .12), hp(a, .1, .3), hp(a, .0, .36), hp(a, -.1, .28))
			line(-.11, .2, .11, .3, .025, red)
			line(-.08, .33, .1, .16, .02, blu)
		} else {
			// 팔 벌린 그리스도
			line(-.012, .1, .012, .1, .3, yel)
			line(-.1, .28, .1, .28, .035, yel)
			m.Face(red, hp(a, -.03, .4), hp(a, .03, .4), hp(a, .03, .45), hp(a, -.03, .45))
			line(-.1, .16, .1, .2, .02, blu)
		}
	}
	m.SetMat(MatRock)
	m.Lathe(2.82, 3.22, .06, .34, [][2]float64{{0, .12}, {.5, .125}, {.85, .08}, {1, .04}}, 5, grey.Scale(.95), true)
	m.SetMat(MatFlat)
	for k := 0; k < 4; k++ {
		z := .14 + .055*float64(k)
		m.Rod(v3(2.76, 3.325, z), v3(2.88, 3.325, z+.012), .008, .008, 3, red)
	}

	// 뒤쪽 나무 울(마름모 울의 두 변)과 트렐레보르 꼴 긴 집
	m.Begin(1)
	m.SetMat(MatLog)
	for i := 0; i < 47; i++ {
		t := .22 + float64(i)*.099
		h := .34 + .04*math.Sin(float64(i)*1.9)
		c := wd.Scale(.85 + .1*float64(i%2))
		m.Rod(v3(t, .22, .06), v3(t, .22, h), .03, .012, 4, c)
		if i > 0 {
			m.Rod(v3(.22, t, .06), v3(.22, t, h), .03, .012, 4, c)
		}
	}
	m.SetMat(MatPlank)
	m.Box(.62, .62, .06, 1.9, 1.0, .36, wd, wd)
	m.SetMat(MatThatch)
	m.GableX(.62, .62, 1.9, 1.0, .36, .34, .08, hexc(0xb09a5c), wd)
	winB60(m, wallYB60(1.0, .06), 1.26, 0, .12, .24, 0, hexc(0x1c1612))
	m.SetMat(MatPlank)
	for _, x := range []float64{.75, 1.0, 1.52, 1.77} {
		m.Rod(v3(x, 1.2, .06), v3(x, 1.0, .34), .016, .016, 4, wd.Scale(.8))
	}
	// 봉분 사이 나무와 깃발
	for _, p := range [][3]float64{{2.5, .7, 1.0}, {.75, 1.6, .9}, {.6, 2.2, .9}} {
		treeB60(m, p[0], p[1], p[2], .22, hexc(0x4a7038))
	}
	m.Begin(3)
	m.Flag(3.3, 3.1, .06, 1.0, pc)
}

// ---- 바랑인: 야를의 배 무덤 ----

// varangiansWonderB60: 야를의 배 무덤. 오세베르그·고크스타드 배 무덤과 이븐 파들란이 적은 루스 족장의 장례를 본으로,
// 봉분을 쌓아 가는 장면으로 그렸다(구성은 추정): 뭍에 끌어올려 받침목으로 괸 클링커 이음 긴 배, 소용돌이로 말린 이물·고물,
// 돛대 뒤의 통나무 무덤방, 뱃전에 건 방패, 부장품, 배를 말굽처럼 둘러 뒤쪽부터 높아지는 뗏장 봉분.
func varangiansWonderB60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.5
	u := v3(.7071, -.7071, 0) // 배의 길이 방향(이물이 화면 오른쪽)
	v := v3(.7071, .7071, 0)  // 앞쪽
	P := func(l, b, z float64) V3 { return v3(cx+u.X*l+v.X*b, cy+u.Y*l+v.Y*b, z) }
	grass := hexc(0x6c8a46)
	turf := hexc(0x5f8040)
	earth := hexc(0x6e5a42)
	oak := hexc(0x9a7046)
	oakD := oak.Scale(.78)

	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .05, grass.Scale(.9), grass)

	// 뗏장 봉분: 배를 타원으로 둘러 뒤(북서)쪽은 다 쌓였고 앞쪽은 첫 단만 놓였다
	const ea, eb, mh = 2.72, 1.86, 1.2
	const nm = 40
	fh := func(th float64) float64 { return .1 + .9*math.Pow((1-math.Sin(th))/2, 1.3) }
	ring := func(th, rho, zf float64) V3 {
		return P(math.Cos(th)*ea*rho, math.Sin(th)*eb*rho, .05+mh*fh(th)*zf)
	}
	sec := [][2]float64{{1, 0}, {.95, .36}, {.9, .7}, {.84, 1}, {.73, 1}, {.61, .04}}
	cols := []RGB{turf, turf.Scale(.88), turf, turf.Scale(1.12), earth}
	m.Begin(1)
	m.primBegin()
	var floor []V3
	for i := 0; i < nm; i++ {
		t0, t1 := 2*math.Pi*float64(i)/nm, 2*math.Pi*float64(i+1)/nm
		for k := 0; k+1 < len(sec); k++ {
			m.SetMat(ternMatB60(k == 4, MatMud, MatGround))
			c := cols[k]
			if k == 4 && i%2 == 0 {
				c = c.Scale(.9)
			}
			m.Face(c, ring(t0, sec[k][0], sec[k][1]), ring(t1, sec[k][0], sec[k][1]), ring(t1, sec[k+1][0], sec[k+1][1]), ring(t0, sec[k+1][0], sec[k+1][1]))
		}
		floor = append(floor, P(math.Cos(t0)*ea*.61, math.Sin(t0)*eb*.61, .058))
	}
	m.SetMat(MatMud)
	m.Face(earth.Scale(1.1), floor...)
	m.primEnd()

	// 배: 용골에서 뱃전까지 다섯 장 널을 겹쳐 댄 선체
	m.Begin(2)
	m.SetMat(MatPlank)
	const lh, bm = 1.58, .4
	zk := func(t float64) float64 { return .12 + .24*math.Pow(math.Abs(t), 3.2) }
	zg := func(t float64) float64 { return .54 + .36*math.Pow(math.Abs(t), 2.6) }
	hb := func(t float64) float64 { return bm * math.Pow(math.Max(0, 1-t*t), .55) }
	hull := func(t, s, sd float64) V3 {
		return P(t*lh, sd*hb(t)*math.Pow(s, .55), zk(t)+(zg(t)-zk(t))*math.Pow(s, 1.5))
	}
	const nst, nk = 16, 5
	m.primBegin()
	for i := 0; i < nst; i++ {
		t0, t1 := -1+2*float64(i)/nst, -1+2*float64(i+1)/nst
		for k := 0; k < nk; k++ {
			s0, s1 := float64(k)/nk, float64(k+1)/nk
			c := oak.Scale(1 - .1*float64(k%2))
			if k == nk-1 {
				c = oak.Scale(1.12)
			}
			for _, sd := range []float64{-1, 1} {
				m.Face(c, hull(t0, s0, sd), hull(t1, s0, sd), hull(t1, s1, sd), hull(t0, s1, sd))
			}
		}
		// 갑판 널
		if math.Abs(t0) < .86 && math.Abs(t1) < .86 {
			zd := .33
			m.Face(oakD.Scale(1-.06*float64(i%2)), P(t0*lh, -hb(t0)*.8, zd), P(t1*lh, -hb(t1)*.8, zd), P(t1*lh, hb(t1)*.8, zd), P(t0*lh, hb(t0)*.8, zd))
		}
	}
	m.primEnd()
	// 뱃전 테와 가로 들보
	for i := 0; i < nst; i++ {
		t0, t1 := -1+2*float64(i)/nst, -1+2*float64(i+1)/nst
		for _, sd := range []float64{-1, 1} {
			m.Rod(hull(t0, 1, sd), hull(t1, 1, sd), .018, .018, 4, oakD)
		}
		if i > 1 && i < nst-1 {
			m.Rod(hull(t0, .92, -1), hull(t0, .92, 1), .014, .014, 4, oakD)
		}
	}
	// 이물·고물 기둥: 높이 솟아 소용돌이로 말린다
	for _, sd := range []float64{-1, 1} {
		pts := [][2]float64{{1, .34}, {1.0, .9}, {1.05, 1.14}, {1.06, 1.34}, {1.02, 1.48}, {.95, 1.52}, {.9, 1.46}, {.92, 1.39}, {.96, 1.41}}
		for i := 0; i+1 < len(pts); i++ {
			r0 := .034 - .003*float64(i)
			m.Rod(P(sd*pts[i][0]*lh, 0, pts[i][1]), P(sd*pts[i+1][0]*lh, 0, pts[i+1][1]), r0, r0-.003, 5, oakD)
		}
	}
	// 받침목(앞쪽)
	for _, t := range []float64{-.7, -.35, 0, .35, .7} {
		m.Rod(P(t*lh, hb(t)+.26, .06), hull(t, .8, 1), .018, .018, 4, oak.Scale(1.15))
	}
	// 뱃전에 건 방패(노랑과 검정, 사이사이 플레이어 색)
	m.Begin(3)
	for i := 0; i < 11; i++ {
		t := -.75 + .15*float64(i)
		p := hull(t, .93, 1).Add(v.Mul(.035))
		c := ternRGB(i%2 == 0, hexc(0xd8b434), hexc(0x2c2824))
		if i%4 == 1 {
			c = pc
		}
		m.SetMat(MatPlank)
		m.LatheAxis(p, v, .02, [][2]float64{{0, .088}, {1, .088}}, 8, c, true)
		m.SetMat(MatMetal)
		m.Sphere(p.X+v.X*.03, p.Y+v.Y*.03, p.Z, .026, 5, hexc(0xb0b0a8))
	}
	// 돛대와 내려 묶은 돛
	m.SetMat(MatPlank)
	m.Rod(P(.12, 0, .33), P(.12, 0, 1.4), .036, .026, 6, oakD)
	m.Box(cx+u.X*.12-.07, cy+u.Y*.12-.07, .33, cx+u.X*.12+.07, cy+u.Y*.12+.07, .4, oak, oak)
	m.Rod(P(.26, -.1, .56), P(1.24, -.08, .68), .016, .016, 4, oakD)
	m.SetMat(MatCloth)
	m.Rod(P(.34, -.1, .53), P(1.16, -.08, .65), .05, .045, 6, hexc(0xd9d0b8))
	for _, l := range []float64{.5, .75, 1.0} {
		m.Rod(P(l-.02, -.1, .56+(l-.3)*.13), P(l+.02, -.1, .56+(l-.3)*.13), .054, .054, 6, hexc(0x9a3a2a))
	}
	// 통나무 무덤방(돛대 뒤, 천막 꼴)
	m.SetMat(MatLog)
	const c0, c1 = -1.0, -.12
	for j := 0; j < 7; j++ {
		q := (float64(j) + .5) / 7
		for _, sd := range []float64{-1, 1} {
			b := sd * .31 * (1 - q)
			z := .36 + .6*q
			m.Rod(P(c0, b, z), P(c1, b, z), .046, .046, 5, hexc(0x8a6a48).Scale(1-.06*float64(j%2)))
		}
	}
	m.SetMat(MatPlank)
	for _, l := range []float64{c0 + .01, c1 - .01} {
		m.Face(oak, P(l, -.29, .34), P(l, .29, .34), P(l, 0, .94))
		for _, sd := range []float64{-1, 1} {
			m.Rod(P(l, sd*.32, .33), P(l, -sd*.08, 1.1), .02, .016, 4, oakD)
		}
	}
	m.Rod(P(c0-.05, 0, .98), P(c1+.05, 0, .98), .024, .024, 5, oakD)
	// 부장품: 이물 쪽 갑판의 궤, 통, 노 다발
	m.SetMat(MatPlank)
	q := P(.55, .05, .33)
	m.Box(q.X-.07, q.Y-.05, .33, q.X+.07, q.Y+.05, .44, hexc(0x6a4a30), hexc(0x7a5a3a))
	for i, l := range []float64{.8, .95} {
		q := P(l, .08-.14*float64(i), .33)
		m.Lathe(q.X, q.Y, .33, .16, [][2]float64{{0, .05}, {.5, .062}, {1, .05}}, 8, hexc(0x8a6a44), true)
	}
	for j := 0; j < 5; j++ {
		b := -.2 + .03*float64(j)
		m.Rod(P(-.05, b+.3, .35+.015*float64(j)), P(.95, b+.22, .36+.015*float64(j)), .01, .01, 4, hexc(0xa88a5c))
		m.Rod(P(.95, b+.22, .36+.015*float64(j)), P(1.12, b+.2, .36+.015*float64(j)), .022, .012, 4, hexc(0xa88a5c))
	}

	// 봉분 앞: 쌓을 뗏장 더미, 룬 비석, 네 바퀴 수레, 횃불, 이름을 새긴 자작나무 기둥
	m.Begin(1)
	m.SetMat(MatGround)
	for i := 0; i < 9; i++ {
		x := 3.45 + .13*float64(i%3)
		y := 4.45 + .1*float64((i/3)%2)
		z := .05 + .07*float64(i/3)
		if i >= 6 {
			x += .06
		}
		m.Box(x, y, z, x+.12, y+.09, z+.07, earth, ternRGB(i%2 == 0, turf, turf.Scale(1.1)))
	}
	m.SetMat(MatRock)
	m.Lathe(4.0, 4.4, .05, .52, [][2]float64{{0, .13}, {.5, .14}, {.85, .1}, {1, .05}}, 5, hexc(0xa5a294), true)
	m.SetMat(MatFlat)
	for k := 0; k < 5; k++ {
		z := .16 + .07*float64(k)
		m.Rod(v3(3.94, 4.525, z), v3(4.1, 4.5, z+.015), .009, .009, 3, hexc(0xa8402e))
	}
	// 수레
	m.SetMat(MatPlank)
	oboxB60(m, 4.5, 3.6, .16, .28, .2, .1, -math.Pi/4, hexc(0x7a5a3a), hexc(0x8a6a48))
	for _, a := range [][2]float64{{-.13, -1}, {.13, -1}, {-.13, 1}, {.13, 1}} {
		w := v3(4.5+u.X*a[0]+v.X*a[1]*.11, 3.6+u.Y*a[0]+v.Y*a[1]*.11, .13)
		m.LatheAxis(w.Sub(v.Mul(.012)), v, .024, [][2]float64{{0, .08}, {1, .08}}, 8, hexc(0x5a4230), true)
	}
	m.Rod(v3(4.5+u.X*.2, 3.6+u.Y*.2, .2), v3(4.5+u.X*.5, 3.6+u.Y*.5, .1), .012, .012, 4, hexc(0x5a4230))
	// 횃불과 삽
	for _, p := range [][2]float64{{3.55, 3.95}, {3.95, 3.55}} {
		m.SetMat(MatPlank)
		m.Rod(v3(p[0], p[1], .05), v3(p[0], p[1], .55), .016, .014, 4, oakD)
		m.SetMat(MatFlat)
		m.Glow(hexc(0xffb040), v3(p[0]-.045, p[1]+.045, .55), v3(p[0]+.045, p[1]-.045, .55), v3(p[0], p[1], .74))
		m.Glow(hexc(0xffe080), v3(p[0]-.02, p[1]+.02, .56), v3(p[0]+.02, p[1]-.02, .56), v3(p[0], p[1], .66))
	}
	m.SetMat(MatPlank)
	m.Rod(v3(3.3, 4.6, .05), v3(3.22, 4.55, .5), .012, .012, 4, hexc(0xa88a5c))
	m.Rod(v3(3.36, 4.66, .05), v3(3.42, 4.58, .48), .012, .012, 4, hexc(0xa88a5c))
	// 자작나무 기둥과 깃발
	m.Begin(3)
	m.Rod(v3(4.7, 4.25, .05), v3(4.7, 4.25, 1.0), .03, .024, 6, hexc(0xdcd8cc))
	for k := 0; k < 4; k++ {
		z := .25 + .18*float64(k)
		m.Rod(v3(4.7, 4.25, z), v3(4.7, 4.25, z+.02), .032, .032, 6, hexc(0x3a3630))
	}
	m.Flag(4.7, 4.25, 1.0, .5, pc)
}

// ternMatB60: 조건에 따라 재질을 고른다
func ternMatB60(c bool, a, b Mat) Mat {
	if c {
		return a
	}
	return b
}
