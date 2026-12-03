package main

import "math"

// 사람 몸 모형 도구(4.8): 타원 단면 몸통, 주름진 옷자락, 머리·머리칼 곡면, 주먹·신발.
// 좌표는 unitmodel.go와 같다(+x 앞, +y 왼쪽, +z 위).

// ring은 단면 하나: t(축 위치 0~1), 앞뒤 반지름 rx, 좌우 반지름 ry, 중심 이동 dx(앞)·dy(왼쪽), 주름 깊이 fold
type ring struct{ t, rx, ry, dx, dy, fold float64 }

// Loft는 base에서 axis 방향(길이 L)으로 타원 단면을 이어 붙인 곡면이다. fwd는 rx가 놓일 방향.
// foldN은 한 바퀴의 주름 수(fold가 0이 아닌 단면에만).
func (m *Mesh) Loft(base, axis, fwd V3, L float64, rs []ring, n, foldN int, c RGB, capTop bool) {
	defer m.primBegin().primEnd()
	defer m.SmoothEnd(m.SmoothBegin())
	ax := axis.Norm()
	u := fwd.Sub(ax.Mul(fwd.Dot(ax))).Norm()
	if u.Len() < 1e-9 {
		u = ax.Cross(V3{0, 0, 1}).Norm()
	}
	w := ax.Cross(u).Norm()
	ringPts := func(r ring) []V3 {
		ctr := base.Add(ax.Mul(r.t * L)).Add(u.Mul(r.dx)).Add(w.Mul(r.dy))
		pts := make([]V3, n)
		for i := 0; i < n; i++ {
			a := 2 * math.Pi * float64(i) / float64(n)
			s, co := math.Sincos(a)
			k := 1.0
			if r.fold != 0 && foldN > 0 {
				k = 1 + r.fold*math.Cos(float64(foldN)*a)
			}
			pts[i] = ctr.Add(u.Mul(co * r.rx * k)).Add(w.Mul(s * r.ry * k))
		}
		return pts
	}
	prev := ringPts(rs[0])
	for k := 1; k < len(rs); k++ {
		cur := ringPts(rs[k])
		z0, z1 := rs[k-1].rx+rs[k-1].ry < 1e-9, rs[k].rx+rs[k].ry < 1e-9
		for i := 0; i < n; i++ {
			j := (i + 1) % n
			switch {
			case z1:
				m.Face(c, prev[i], prev[j], cur[i])
			case z0:
				m.Face(c, prev[i], cur[j], cur[i])
			default:
				m.Face(c, prev[i], prev[j], cur[j], cur[i])
			}
		}
		prev = cur
	}
	if capTop && rs[len(rs)-1].rx > 1e-9 {
		m.Face(c.Scale(1.04), prev...)
	}
}

// Surf는 매개 곡면 f(u,v)(u: 둘레 0~1, v: 길이 0~1)를 nu×nv 칸으로 그린다. closed면 u=1이 u=0과 이어진다.
func (m *Mesh) Surf(nu, nv int, f func(u, v float64) V3, c RGB, closed bool) {
	defer m.primBegin().primEnd()
	defer m.SmoothEnd(m.SmoothBegin())
	cols := nu + 1
	if closed {
		cols = nu
	}
	g := make([][]V3, cols)
	for i := range g {
		g[i] = make([]V3, nv+1)
		for j := 0; j <= nv; j++ {
			g[i][j] = f(float64(i)/float64(nu), float64(j)/float64(nv))
		}
	}
	for i := 0; i < nu; i++ {
		i1 := i + 1
		if closed {
			i1 %= nu
		}
		for j := 0; j < nv; j++ {
			m.Face(c, g[i][j], g[i1][j], g[i1][j+1], g[i][j+1])
		}
	}
}

// headShape: 머리 단면표(머리 중심 기준, s=1). z 높이, 앞뒤 반지름, 좌우 반지름, 앞쪽 이동
// 턱 끝 → 턱뼈 → 광대 → 이마 → 정수리. 뒤통수가 뒤로 나오고 얼굴은 앞으로 좁아진다.
var headShape = [][4]float64{
	{-0.064, 0.010, 0.012, 0.030},
	{-0.058, 0.022, 0.022, 0.022},
	{-0.044, 0.032, 0.030, 0.012},
	{-0.024, 0.041, 0.037, 0.004},
	{-0.004, 0.047, 0.041, -0.001},
	{0.018, 0.050, 0.043, -0.005},
	{0.040, 0.046, 0.040, -0.008},
	{0.056, 0.034, 0.030, -0.009},
	{0.064, 0.016, 0.014, -0.009},
	{0.067, 0.000, 0.000, -0.009},
}

// headAt: t(0 턱 끝 ~ 1 정수리)에서의 단면을 매끄럽게 잇는다
func headAt(t float64) (z, rx, ry, dx float64) {
	t = clamp01(t)
	f := t * float64(len(headShape)-1)
	i := int(f)
	if i >= len(headShape)-1 {
		i = len(headShape) - 2
	}
	k := f - float64(i)
	k = k * k * (3 - 2*k)
	a, b := headShape[i], headShape[i+1]
	return a[0] + (b[0]-a[0])*k, a[1] + (b[1]-a[1])*k, a[2] + (b[2]-a[2])*k, a[3] + (b[3]-a[3])*k
}

// headPt: 머리 곡면 위 점(a: 0이 정면, 왼쪽으로 돈다), grow는 바깥으로 부풀리는 비율(머리칼·두건)
func headPt(head V3, s, t, a, grow float64) V3 {
	z, rx, ry, dx := headAt(t)
	sa, ca := math.Sincos(a)
	return head.Add(v3((dx+ca*rx*grow)*s, sa*ry*grow*s, z*s+(grow-1)*0.012*s))
}

// headZ: 높이 z(머리 중심 기준, s=1)에 해당하는 t
func headT(z float64) float64 {
	lo, hi := 0.0, 1.0
	for i := 0; i < 20; i++ {
		mid := (lo + hi) / 2
		if zz, _, _, _ := headAt(mid); zz < z {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2
}

// headFront: 높이 z에서 얼굴 앞면 x(머리 중심 기준, s=1)
func headFront(z float64) float64 {
	_, rx, _, dx := headAt(headT(z))
	return dx + rx
}

// headSurfX: 높이 z, 옆 위치 y에서 얼굴 면의 x(머리 중심 기준, s=1)
func headSurfX(z, y float64) float64 {
	_, rx, ry, dx := headAt(headT(z))
	k := 1 - (y/ry)*(y/ry)
	if k < 0 {
		k = 0
	}
	return dx + rx*math.Sqrt(k)
}

// headMesh: 두개골·턱 곡면, 귀, 코·눈썹·눈·입
func headMesh(m *Mesh, head V3, s float64, skin RGB) {
	m.SetMat(MatSkin)
	m.Surf(12, 9, func(u, v float64) V3 { return headPt(head, s, v, 2*math.Pi*u, 1) }, skin, true)
	// 귀
	for _, d := range []float64{-1, 1} {
		e := head.Add(v3(-0.006*s, d*0.04*s, -0.006*s))
		m.Ellipsoid(e.Add(v3(0, 0, -0.012*s)), e.Add(v3(-0.004*s, d*0.002*s, 0.014*s)), 0.009*s, 6, skin.Scale(0.94))
	}
	// 코: 이마에서 내려온 쐐기
	m.SetMat(MatFlat)
	nz0, nz1 := 0.008, -0.026
	top := head.Add(v3(headSurfX(nz0, 0)*s, 0, nz0*s))
	tip := head.Add(v3((headSurfX(nz1, 0)+0.012)*s, 0, (nz1+0.002)*s))
	bl := head.Add(v3(headSurfX(nz1, -0.009)*s, -0.009*s, (nz1-0.001)*s))
	br := head.Add(v3(headSurfX(nz1, 0.009)*s, 0.009*s, (nz1-0.001)*s))
	m.Face(skin.Scale(0.98), top, bl, tip)
	m.Face(skin.Scale(0.98), top, tip, br)
	m.Face(skin.Scale(0.7), bl, br, tip)
	// 눈썹 그늘·흰자·눈동자: 얼굴 곡면에 붙인다
	at := func(y, z, out float64) V3 { return head.Add(v3((headSurfX(z, y)+out)*s, y*s, z*s)) }
	quad := func(c RGB, y0, y1, z0, z1, out float64) {
		m.Face(c, at(y0, z0, out), at(y1, z0, out), at(y1, z1, out), at(y0, z1, out))
	}
	for _, d := range []float64{-1, 1} {
		yc := d * 0.0165
		quad(skin.Scale(0.72), yc-0.011, yc+0.011, 0.011, 0.016, 0.0015)
		quad(hexc(0xeee8dc), yc-0.0075, yc+0.0075, 0.0, 0.0075, 0.001)
		quad(hexc(0x2a1e14), yc-0.004, yc+0.004, 0.0, 0.0075, 0.0018)
	}
	// 입
	quad(skin.Scale(0.62), -0.01, 0.01, -0.044, -0.0405, 0.001)
}

// hairMesh: 머리칼 껍질. front는 앞 머리선 높이, back은 뒤 머리선 높이(머리 중심 기준).
// long이면 뒤로 목까지 늘어진 머리.
// top은 위쪽 끝(1이면 정수리까지, 그보다 작으면 정수리를 비운 성직자 삭발).
func hairMesh(m *Mesh, head V3, s float64, hair RGB, front, back, top float64, long bool) {
	m.SetMat(MatFur)
	t0f, t0b := headT(front), headT(back)
	m.Surf(14, 6, func(u, v float64) V3 {
		a := 2 * math.Pi * u
		// 앞(a=0)은 높게, 뒤(a=π)는 낮게. 옆은 귀 위로 비스듬히
		k := (1 - math.Cos(a)) / 2
		k = k * k * (3 - 2*k)
		t0 := t0f + (t0b-t0f)*k
		p := headPt(head, s, t0+(top-t0)*v, a, 1.075)
		if long && v < 0.34 {
			// 뒤로 늘어진 머리: 아래 단을 목 쪽으로 끌어내린다
			kb := math.Max(0, -math.Cos(a)) * (0.34 - v) / 0.34
			p = p.Add(v3(-0.01*kb*s, 0, -0.05*kb*s))
		}
		return p
	}, hair, true)
}

// beardMesh: 얼굴 앞 아래쪽 껍질(입 아래·턱·구레나룻). full이면 턱 아래로 길게 늘어진다.
func beardMesh(m *Mesh, head V3, s float64, hair RGB, full bool) {
	m.SetMat(MatFur)
	tm := headT(-0.036)
	te := headT(0.0)
	m.Surf(10, 4, func(u, v float64) V3 {
		a := (u - 0.5) * 2 * 1.75 // 앞쪽 반 바퀴
		side := math.Abs(a) / 1.75
		t1 := tm + (te-tm)*side*side
		p := headPt(head, s, t1*v, a, 1.07)
		if full && v < 0.5 {
			p = p.Add(v3(0.006*s*(1-side), 0, -0.035*(0.5-v)*2*(1-side*0.7)*s))
		}
		return p
	}, hair, false)
}

// fistMesh: 주먹(손등이 둥글고 엄지가 위로). wrist에서 hand(쥔 곳) 쪽을 향한다
func fistMesh(m *Mesh, wrist, hand V3, s float64, c RGB, glove bool) {
	ax := hand.Sub(wrist)
	if ax.Len() < 1e-9 {
		ax = v3(0, 0, -1)
	}
	dir := ax.Norm()
	r := 0.0175 * s
	if glove {
		r = 0.019 * s
	}
	a := hand.Sub(dir.Mul(0.014 * s))
	b := hand.Add(dir.Mul(0.02 * s))
	m.Ellipsoid(a, b, r, 8, c)
	// 엄지: 손 위쪽으로 짧게
	up := v3(0, 0, 1).Sub(dir.Mul(dir.Z)).Norm()
	if up.Len() < 1e-6 {
		up = v3(1, 0, 0)
	}
	t0 := hand.Add(up.Mul(0.011 * s)).Sub(dir.Mul(0.006 * s))
	m.Rod(t0, t0.Add(dir.Mul(0.016*s)).Add(up.Mul(0.004*s)), 0.0065*s, 0.0055*s, 5, c.Scale(0.97))
}

// shoeMesh: 뒤꿈치가 둥글고 바닥이 평평한 신. ground는 땅 높이, toe는 앞 방향
func shoeMesh(m *Mesh, ankle V3, ground, s float64, c RGB, toe V3, upturn bool) {
	f0 := len(m.cur.F)
	fw := v3(toe.X, toe.Y, 0).Norm()
	heel := v3(ankle.X, ankle.Y, ground+0.016*s).Sub(fw.Mul(0.026 * s))
	tip := v3(ankle.X, ankle.Y, ground+0.012*s).Add(fw.Mul(0.064 * s))
	m.Loft(heel, tip.Sub(heel), v3(0, 0, 1), tip.Sub(heel).Len(), []ring{
		{0, 0.0, 0.0, 0, 0, 0},
		{0.06, 0.014 * s, 0.016 * s, 0, 0, 0},
		{0.25, 0.021 * s, 0.021 * s, 0.003 * s, 0, 0},
		{0.55, 0.018 * s, 0.023 * s, 0, 0, 0},
		{0.85, 0.012 * s, 0.02 * s, -0.002 * s, 0, 0},
		{1, 0.0, 0.0, -0.003 * s, 0, 0},
	}, 10, 0, c, false)
	// 바닥을 평평하게, 발목 쪽은 정강이에 닿게
	for i := f0; i < len(m.cur.F); i++ {
		for j, p := range m.cur.F[i].P {
			if p.Z < ground+0.001*s {
				p.Z = ground + 0.001*s
			}
			if upturn {
				k := math.Max(0, p.Sub(heel).Dot(fw)/(0.09*s)-0.7)
				p.Z += k * k * 0.12 * s
			}
			m.cur.F[i].P[j] = p
		}
	}
}

// legMesh: 허벅지(골반에서 무릎)·종아리(무릎에서 발목)와 무릎 이음. 근육 굴곡을 단면표로
func thighMesh(m *Mesh, hip, knee V3, s float64, c RGB) {
	ax := knee.Sub(hip)
	m.Loft(hip, ax, v3(1, 0, 0), ax.Len(), []ring{
		{0, 0.036 * s, 0.038 * s, 0.002 * s, 0, 0},
		{0.2, 0.039 * s, 0.037 * s, 0.004 * s, 0, 0},
		{0.55, 0.034 * s, 0.032 * s, 0.002 * s, 0, 0},
		{0.85, 0.028 * s, 0.027 * s, 0.001 * s, 0, 0},
		{1, 0.026 * s, 0.025 * s, 0, 0, 0},
	}, 10, 0, c, false)
	m.Sphere(knee.X, knee.Y, knee.Z, 0.026*s, 8, c)
}

func shinMesh(m *Mesh, knee, ankle V3, s float64, c RGB) {
	ax := ankle.Sub(knee)
	m.Loft(knee, ax, v3(1, 0, 0), ax.Len(), []ring{
		{0, 0.025 * s, 0.024 * s, 0, 0, 0},
		{0.25, 0.029 * s, 0.026 * s, -0.004 * s, 0, 0}, // 종아리
		{0.55, 0.024 * s, 0.022 * s, -0.002 * s, 0, 0},
		{0.85, 0.019 * s, 0.018 * s, 0, 0, 0},
		{1, 0.018 * s, 0.017 * s, 0, 0, 0},
	}, 10, 0, c, false)
}

// upperArmMesh·forearmMesh: 어깨 세모근과 이두, 팔뚝은 팔꿈치 아래가 불룩하고 손목이 가늘다
func upperArmMesh(m *Mesh, sh, el V3, s, k float64, c RGB) {
	ax := el.Sub(sh)
	m.Loft(sh, ax, v3(1, 0, 0), ax.Len(), []ring{
		{0, 0.028 * s * k, 0.029 * s * k, 0, 0, 0},
		{0.25, 0.026 * s * k, 0.025 * s * k, 0, 0, 0},
		{0.6, 0.023 * s * k, 0.022 * s * k, 0.002 * s, 0, 0},
		{1, 0.019 * s * k, 0.019 * s * k, 0, 0, 0},
	}, 10, 0, c, false)
	m.Sphere(el.X, el.Y, el.Z, 0.019*s*k, 7, c)
}

func forearmMesh(m *Mesh, el, wr V3, s, k float64, c RGB) {
	ax := wr.Sub(el)
	m.Loft(el, ax, v3(0, 0, 1), ax.Len(), []ring{
		{0, 0.019 * s * k, 0.019 * s * k, 0, 0, 0},
		{0.25, 0.021 * s * k, 0.02 * s * k, 0, 0, 0},
		{0.7, 0.017 * s * k, 0.016 * s * k, 0, 0, 0},
		{1, 0.0145 * s * k, 0.0135 * s * k, 0, 0, 0},
	}, 10, 0, c, false)
}

// cuffRing: 팔다리 둘레 띠(소매 끝·장화 목·팔찌). at은 a→b 사이 위치, h는 폭
func cuffRing(m *Mesh, a, b V3, at, h, r float64, c RGB) {
	ax := b.Sub(a)
	p := lerp3(a, b, at)
	m.LatheAxis(p, ax, h, [][2]float64{{0, r}, {1, r * 0.97}}, 10, c, false)
}

// bootMesh: 무릎 아래 from 지점부터 발목까지 장화 목과 접어 내린 테
func bootMesh(m *Mesh, knee, ankle V3, from, s float64, c RGB) {
	a := lerp3(knee, ankle, from)
	ax := ankle.Sub(a)
	L := ax.Len() + 0.008*s
	m.Loft(a, ax, v3(1, 0, 0), L, []ring{
		{0, 0.0285 * s, 0.027 * s, -0.003 * s, 0, 0},
		{0.4, 0.026 * s, 0.024 * s, -0.001 * s, 0, 0},
		{1, 0.021 * s, 0.02 * s, 0.001 * s, 0, 0},
	}, 10, 0, c, false)
	cuffRing(m, knee, ankle, from-0.025, 0.024*s, 0.031*s, c.Scale(1.22))
}

func ternM(c bool, a, b Mat) Mat {
	if c {
		return a
	}
	return b
}

func ternV(c bool, a, b V3) V3 {
	if c {
		return a
	}
	return b
}

// humanArm: 어깨~팔꿈치~손. 소매(옷감·사슬·판금), 걷어 올린 소매 끝, 가죽 팔목 보호대, 판금 팔꿈치·장갑, 주먹
func humanArm(m *Mesh, l Look, s float64, arm [3]V3, sleeve, forearm, skin, metal RGB, armMat Mat, metalLimbs bool) {
	sh, el, hand := arm[0], arm[1], arm[2]
	k := 1.0
	switch {
	case metalLimbs:
		k = 1.16
	case l.Robe:
		k = 1.12
	case !l.Bare:
		k = 1.07
	}
	upperArmMesh(m, sh, el, s, k, sleeve)
	dir := hand.Sub(el)
	if dir.Len() < 1e-9 {
		dir = v3(0, 0, -1)
	}
	wrist := hand.Sub(dir.Norm().Mul(0.02 * s))
	fk := ternF(forearm == skin, 1.0, k)
	fm := armMat
	if forearm == skin {
		fm = MatSkin
	}
	m.SetMat(fm)
	forearmMesh(m, el, wrist, s, fk, forearm)
	switch {
	case l.Robe && sleeve == skin:
		// 웃통을 드러낸 사제: 소매 없음
	case l.Robe:
		// 넓게 퍼지는 수도복 소매
		ax := wrist.Sub(el)
		m.SetMat(MatCloth)
		m.Loft(el, ax, v3(0, 0, 1), ax.Len()*0.95, []ring{{0, 0.024 * s, 0.024 * s, 0, 0, 0}, {0.6, 0.027 * s, 0.027 * s, 0, 0, 0}, {1, 0.034 * s, 0.032 * s, 0, 0, 0}}, 10, 0, sleeve, false)
	case metalLimbs:
		// 팔꿈치 덮개(쿠터)와 장갑 손목
		m.SetMat(MatMetal)
		m.Sphere(el.X, el.Y, el.Z, 0.025*s, 8, metal)
		cuffRing(m, wrist, el, -0.05, 0.03*s, 0.022*s, metal.Scale(0.95))
	case forearm == skin && sleeve != skin:
		// 팔꿈치 위로 걷어 올린 소매
		m.SetMat(armMat)
		cuffRing(m, sh, el, 0.8, 0.032*s, 0.024*s*k, sleeve.Scale(1.06))
	}
	if !l.Bare && !l.Robe && !metalLimbs && l.Weapon != WTool && l.Weapon != WNone {
		// 가죽 팔목 보호대
		m.SetMat(MatFlat)
		cuffRing(m, el, wrist, 0.45, el.Sub(wrist).Len()*0.45, 0.0195*s*fk, hexc(0x6a4a2c))
	} else if !l.Bare && !metalLimbs && forearm != skin {
		// 소매 끝 단
		m.SetMat(MatCloth)
		cuffRing(m, el, wrist, 0.86, 0.014*s, 0.0175*s*fk, sleeve.Scale(0.85))
	}
	m.SetMat(ternM(metalLimbs, MatMetal, MatSkin))
	fistMesh(m, wrist, hand, s, ternRGB(metalLimbs, metal.Scale(0.9), skin), metalLimbs)
}

// coifMesh: 사슬 두건. 얼굴만 둥글게 열고 머리·목을 덮어 어깨 위로 퍼진다
func coifMesh(m *Mesh, head V3, s float64, c RGB) {
	m.SetMat(MatMail)
	const nu, nv = 16, 9
	defer m.SmoothEnd(m.SmoothBegin())
	defer m.primBegin().primEnd()
	pt := func(i, j int) V3 {
		a := 2 * math.Pi * float64(i) / nu
		v := float64(j) / nv
		if v < 0.2 {
			// 목 아래로 퍼지는 자락
			k := (0.2 - v) / 0.2
			p := headPt(head, s, 0.02, a, 1.18+0.5*k)
			return p.Add(v3(-0.004*s, 0, -0.045*k*s))
		}
		return headPt(head, s, (v-0.2)/0.8, a, 1.13)
	}
	for i := 0; i < nu; i++ {
		i1 := (i + 1) % nu
		a := 2 * math.Pi * (float64(i) + 0.5) / nu
		for j := 0; j < nv; j++ {
			v := (float64(j) + 0.5) / nv
			if math.Cos(a) > 0.55 && v > 0.27 && v < 0.62 {
				continue // 얼굴 구멍
			}
			m.Face(c, pt(i, j), pt(i1, j), pt(i1, j+1), pt(i, j+1))
		}
	}
}

// softCapMesh: 머리에 맞춘 천 모자(접어 올린 테)
func softCapMesh(m *Mesh, head V3, s float64, c RGB) {
	m.SetMat(MatCloth)
	tf, tb := headT(0.03), headT(-0.012)
	m.Surf(14, 5, func(u, v float64) V3 {
		a := 2 * math.Pi * u
		k := (1 - math.Cos(a)) / 2
		t0 := tf + (tb-tf)*k
		p := headPt(head, s, t0+(1-t0)*v, a, 1.12)
		return p.Add(v3(-0.006*s*v, 0, 0.012*s*v*v))
	}, c, true)
	m.Surf(14, 1, func(u, v float64) V3 {
		a := 2 * math.Pi * u
		k := (1 - math.Cos(a)) / 2
		t0 := tf + (tb-tf)*k
		return headPt(head, s, t0+0.06*v, a, 1.2-0.05*v)
	}, c.Scale(0.85), true)
}

// chestRings: 정밀 몸통 단면(가슴 아래 chestZ부터 0.24 높이, s·tw=1 기준 반지름과 앞 이동)
var chestRings = [][3]float64{{0, 0.066, 0}, {0.18, 0.064, 0}, {0.42, 0.071, 0.002}, {0.7, 0.082, 0.004}, {0.84, 0.083, 0.002}, {0.93, 0.074, -0.002}, {1, 0.04, -0.004}}

// chestAt: 몸통 높이 비율 t에서 반지름(tw 곱함)과 앞 이동(몸통 납작하게 하기 전 값)
func chestAt(t, tw float64) (r, dx float64) {
	for i := 1; i < len(chestRings); i++ {
		a, b := chestRings[i-1], chestRings[i]
		if t <= b[0] || i == len(chestRings)-1 {
			k := clamp01((t - a[0]) / (b[0] - a[0]))
			r = a[1] + (b[1]-a[1])*k
			if i < len(chestRings)-1 || t < 1 {
				r *= tw
			}
			return r, a[2] + (b[2]-a[2])*k
		}
	}
	return 0.066 * tw, 0
}

// chestX: 몸통 높이 비율 t, 옆 위치 y에서 몸통 앞면 x(s=1, 납작하게 하기 전)
func chestX(t, y, tw float64) float64 {
	r, dx := chestAt(t, tw)
	k := 1 - (y/r)*(y/r)
	if k < 0 {
		k = 0
	}
	return dx + r*math.Sqrt(k)
}

// chestBand: 몸통 곡면을 따라 t0~t1 높이를 감싸는 띠(깃·허리띠). out은 곡면 밖으로 띄우는 거리(s=1 기준)
func chestBand(m *Mesh, base V3, s, tw, chestZ, t0, t1, out float64, c RGB) {
	const n = 4
	var prof [][2]float64
	for i := 0; i <= n; i++ {
		t := t0 + (t1-t0)*float64(i)/n
		r, _ := chestAt(t, tw)
		prof = append(prof, [2]float64{float64(i) / n, (r + out) * s})
	}
	m.Lathe(base.X, base.Y, base.Z+(chestZ+t0*0.24)*s, (t1-t0)*0.24*s, prof, 16, c, false)
}

// wigMesh: 이마에서 끊고 옆·뒤는 턱 높이까지 곧게 내려오는 단발(이집트 가발)
func wigMesh(m *Mesh, head V3, s float64, c RGB) {
	m.SetMat(MatFur)
	tf, ts := headT(0.024), headT(-0.05)
	m.Surf(16, 6, func(u, v float64) V3 {
		a := 2 * math.Pi * u
		// 얼굴 앞(±50도)만 이마에서 끊고 그 밖은 턱 높이까지
		k := clamp01((math.Abs(math.Remainder(a, 2*math.Pi)) - 0.75) / 0.45)
		t0 := tf + (ts-tf)*k
		p := headPt(head, s, t0+(1-t0)*v, a, 1.16)
		if v < 0.2 && k > 0 {
			// 아래 단은 바깥으로 살짝 벌어진다
			p = p.Add(v3(0, 0, 0)).Add(headPt(head, s, t0, a, 1.3).Sub(headPt(head, s, t0, a, 1.16)).Mul((0.2 - v) / 0.2 * k))
		}
		return p
	}, c, true)
}
