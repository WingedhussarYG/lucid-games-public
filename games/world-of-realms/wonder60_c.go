package main

import "math"

// 6.0.0 대기념물 세밀화 — 묶음 C(동로마·캅카스·서아시아·북아프리카·사하라 이남).
// 실제 유적의 평면·탑·돔·창 배열을 기준으로 다시 짰다. 근거와 추정은 wonders60-c.md.

func init() {
	wonderFine60["eastrome"] = byzantinesWonderC60
	wonderFine60["armenia"] = armeniansWonderC60
	wonderFine60["georgia"] = georgiansWonderC60
	wonderFine60["eranshahr"] = persiansWonderC60
	wonderFine60["caliphate"] = saracensWonderC60
	wonderFine60["osman"] = turksWonderC60
	wonderFine60["maghreb"] = berbersWonderC60
	wonderFine60["abyssinia"] = ethiopiansWonderC60
	wonderFine60["manden"] = maliansWonderC60
}

// ---- 도우미 ----

// wallC60: 세로 벽면 위의 좌표계. P(u, z, d) = o + t·u + n·d, 높이는 o.Z+z.
// 벽에 붙이는 창·아치·띠(장식 면)와 튀어나온 덩이를 벽 방향과 상관없이 같은 식으로 놓는다.
type wallC60 struct {
	m    *Mesh
	o    V3
	t, n V3
}

// wallYC60: +y를 보는 벽(왼쪽 앞면). u는 +x 방향
func wallYC60(m *Mesh, x0, y, z float64) wallC60 {
	return wallC60{m, v3(x0, y, z), v3(1, 0, 0), v3(0, 1, 0)}
}

// wallXC60: +x를 보는 벽(오른쪽 앞면). u는 +y 방향
func wallXC60(m *Mesh, x, y0, z float64) wallC60 {
	return wallC60{m, v3(x, y0, z), v3(0, 1, 0), v3(1, 0, 0)}
}

// wallAC60: (cx, cy) 둘레 반지름 r, 각도 a에서 바깥을 보는 벽(원통·다각 기둥의 한 면). u=0이 가운데
func wallAC60(m *Mesh, cx, cy, z, r, a float64) wallC60 {
	s, c := math.Sincos(a)
	return wallC60{m, v3(cx+c*r, cy+s*r, z), v3(-s, c, 0), v3(c, s, 0)}
}

func (w wallC60) p(u, z, d float64) V3 {
	return v3(w.o.X+w.t.X*u+w.n.X*d, w.o.Y+w.t.Y*u+w.n.Y*d, w.o.Z+z)
}

// vis: 화면 쪽을 보는 벽인가(뒤쪽 벽의 장식은 생략)
func (w wallC60) vis() bool { return w.n.X+w.n.Y > -0.25 }

func (w wallC60) rect(c RGB, u0, z0, u1, z1, d float64) {
	w.m.Face(c, w.p(u0, z0, d), w.p(u1, z0, d), w.p(u1, z1, d), w.p(u0, z1, d))
}

// 아치 머리 꼴
const (
	archRoundC60 = iota // 반원
	archPointC60        // 뾰족
	archShoeC60         // 말굽
)

// archHeadC60: 아치 머리 곡선(오른쪽 받침 → 꼭대기 → 왼쪽 받침). 폭 1 기준 (du, dz)와 꼭대기 높이
func archHeadC60(kind, steps int) ([][2]float64, float64) {
	var pts [][2]float64
	switch kind {
	case archPointC60:
		R, c := 0.8, 0.3
		top := math.Sqrt(R*R - c*c)
		a1 := math.Atan2(top, c)
		h := steps / 2
		for i := 0; i <= h; i++ {
			a := a1 * float64(i) / float64(h)
			pts = append(pts, [2]float64{-c + R*math.Cos(a), R * math.Sin(a)})
		}
		for i := h - 1; i >= 0; i-- {
			a := a1 * float64(i) / float64(h)
			pts = append(pts, [2]float64{c - R*math.Cos(a), R * math.Sin(a)})
		}
		return pts, top
	case archShoeC60:
		R := 0.56
		c := math.Sqrt(R*R - 0.25)
		a0 := -math.Asin(c / R)
		for i := 0; i <= steps; i++ {
			a := a0 + (math.Pi-2*a0)*float64(i)/float64(steps)
			pts = append(pts, [2]float64{R * math.Cos(a), c + R*math.Sin(a)})
		}
		return pts, c + R
	}
	for i := 0; i <= steps; i++ {
		a := math.Pi * float64(i) / float64(steps)
		pts = append(pts, [2]float64{0.5 * math.Cos(a), 0.5 * math.Sin(a)})
	}
	return pts, 0.5
}

// arch: 아치 꼴 면(창·문·벽감). u 가운데, z0 바닥, z1 꼭대기, wd 폭, d 벽에서 띄우는 거리
func (w wallC60) arch(c RGB, u, z0, z1, wd, d float64, kind int) {
	w.m.Face(c, w.archPts(u, z0, z1, wd, d, kind)...)
}

func (w wallC60) archPts(u, z0, z1, wd, d float64, kind int) []V3 {
	steps := 8
	if wd > 0.5 {
		steps = 14
	}
	head, top := archHeadC60(kind, steps)
	k, zs := 1.0, z1-top*wd
	if zs < z0 { // 받침 없이 머리만(납작해진다)
		k, zs = (z1-z0)/(top*wd), z0
	}
	mid := len(head) / 2
	pts := make([]V3, 0, len(head)+2)
	// 꼭대기에서 시작한다(부채꼴 삼각 분할이 말굽 아치에서도 맞다)
	for i := mid; i < len(head); i++ {
		pts = append(pts, w.p(u+head[i][0]*wd, zs+head[i][1]*wd*k, d))
	}
	pts = append(pts, w.p(u-wd/2, z0, d), w.p(u+wd/2, z0, d))
	for i := 0; i < mid; i++ {
		pts = append(pts, w.p(u+head[i][0]*wd, zs+head[i][1]*wd*k, d))
	}
	return pts
}

// archBand: 아치 둘레의 띠(홍예 테). z1은 안쪽 아치 꼭대기, th는 띠 두께
func (w wallC60) archBand(c RGB, u, z0, z1, wd, th, d float64, kind int) {
	steps := 8
	if wd > 0.5 {
		steps = 14
	}
	head, top := archHeadC60(kind, steps)
	zs := z1 - top*wd
	if zs < z0 {
		zs = z0
	}
	s := (wd + 2*th) / wd
	for i := 0; i+1 < len(head); i++ {
		a, b := head[i], head[i+1]
		w.m.Face(c, w.p(u+a[0]*wd, zs+a[1]*wd, d), w.p(u+a[0]*wd*s, zs+a[1]*wd*s, d),
			w.p(u+b[0]*wd*s, zs+b[1]*wd*s, d), w.p(u+b[0]*wd, zs+b[1]*wd, d))
	}
	if zs > z0 {
		w.rect(c, u-wd/2-th, z0, u-wd/2, zs, d)
		w.rect(c, u+wd/2, z0, u+wd/2+th, zs, d)
	}
}

// win: 테를 두른 아치 창(테 색 fr, 속 색 c)
func (w wallC60) win(fr, c RGB, u, z0, z1, wd, th float64, kind int) {
	w.arch(fr, u, z0-th*0.5, z1+th, wd+2*th, 0.003, kind)
	w.arch(c, u, z0, z1, wd, 0.008, kind)
}

func (w wallC60) disc(c RGB, u, z, r, d float64, n int) {
	pts := make([]V3, n)
	for i := range pts {
		a := 2 * math.Pi * float64(i) / float64(n)
		pts[i] = w.p(u+r*math.Cos(a), z+r*math.Sin(a), d)
	}
	w.m.Face(c, pts...)
}

// box: 벽에서 d0~d1만큼 튀어나온 덩이(버팀벽·벽기둥·돌림띠)
func (w wallC60) box(side, top RGB, u0, z0, u1, z1, d0, d1 float64) {
	m := w.m
	defer m.primBegin().primEnd()
	m.Face(side, w.p(u0, z0, d1), w.p(u1, z0, d1), w.p(u1, z1, d1), w.p(u0, z1, d1))
	m.Face(side, w.p(u0, z0, d0), w.p(u0, z0, d1), w.p(u0, z1, d1), w.p(u0, z1, d0))
	m.Face(side, w.p(u1, z0, d0), w.p(u1, z0, d1), w.p(u1, z1, d1), w.p(u1, z1, d0))
	m.Face(top, w.p(u0, z1, d0), w.p(u1, z1, d0), w.p(u1, z1, d1), w.p(u0, z1, d1))
}

// arcLatheC60: 각도 a0~a1만 도는 회전체(반돔·앱스 벽). prof는 (z, r)
func arcLatheC60(m *Mesh, cx, cy float64, prof [][2]float64, a0, a1 float64, n int, c RGB) {
	defer m.primBegin().primEnd()
	defer m.SmoothEnd(m.smoothBeginN(2 * n))
	pt := func(k, i int) V3 {
		a := a0 + (a1-a0)*float64(i)/float64(n)
		return v3(cx+math.Cos(a)*prof[k][1], cy+math.Sin(a)*prof[k][1], prof[k][0])
	}
	for k := 0; k+1 < len(prof); k++ {
		for i := 0; i < n; i++ {
			if prof[k+1][1] < 1e-6 {
				m.Face(c, pt(k, i), pt(k, i+1), pt(k+1, i))
			} else {
				m.Face(c, pt(k, i), pt(k, i+1), pt(k+1, i+1), pt(k+1, i))
			}
		}
	}
}

// domeProfC60: 반구(높이 h) 단면 (z, r)
func domeProfC60(z0, r, h float64, steps int) [][2]float64 {
	prof := make([][2]float64, 0, steps+1)
	for i := 0; i <= steps; i++ {
		a := float64(i) / float64(steps) * math.Pi / 2
		rr := r * math.Cos(a)
		if i == steps {
			rr = 0
		}
		prof = append(prof, [2]float64{z0 + h*math.Sin(a), rr})
	}
	return prof
}

// semiDomeC60: a0~a1 쪽으로 열린 반돔
func semiDomeC60(m *Mesh, cx, cy, z0, r, h, a0, a1 float64, n int, c RGB) {
	arcLatheC60(m, cx, cy, domeProfC60(z0, r, h, 5), a0, a1, n, c)
}

// domeRibsC60: 돔 겉의 갈빗대(자오선 띠). n줄
func domeRibsC60(m *Mesh, cx, cy, z0, r, h float64, n int, hw float64, c RGB) {
	const st = 5
	for i := 0; i < n; i++ {
		a := 2 * math.Pi * (float64(i) + 0.5) / float64(n)
		s, co := math.Sincos(a)
		if co+s < -0.6 {
			continue
		}
		for k := 0; k < st; k++ {
			b0, b1 := float64(k)/st*math.Pi/2, float64(k+1)/st*math.Pi/2
			r0, r1 := r*math.Cos(b0)+0.004, r*math.Cos(b1)+0.004
			z, zz := z0+h*math.Sin(b0)+0.004, z0+h*math.Sin(b1)+0.004
			w0, w1 := hw, hw*math.Max(0.25, math.Cos(b1))
			if k > 0 {
				w0 = hw * math.Max(0.25, math.Cos(b0))
			}
			m.Face(c, v3(cx+co*r0+s*w0, cy+s*r0-co*w0, z), v3(cx+co*r0-s*w0, cy+s*r0+co*w0, z),
				v3(cx+co*r1-s*w1, cy+s*r1+co*w1, zz), v3(cx+co*r1+s*w1, cy+s*r1-co*w1, zz))
		}
	}
}

// crossC60: 꼭대기 십자가(팔은 화면에 넓게 보이도록 대각선으로)
func crossC60(m *Mesh, x, y, z, h float64, c RGB) {
	om := m.SetMat(MatMetal)
	defer m.SetMat(om)
	t := math.Max(0.012, h*0.06)
	m.Box(x-t, y-t, z, x+t, y+t, z+h, c, c)
	a := h * 0.3 * 0.7071
	zc := z + h*0.66
	defer m.primBegin().primEnd()
	m.Face(c, v3(x-a, y+a, zc-t), v3(x+a, y-a, zc-t), v3(x+a, y-a, zc+t), v3(x-a, y+a, zc+t))
	m.Face(c.Scale(1.1), v3(x-a, y+a, zc+t), v3(x+a, y-a, zc+t), v3(x+a+t, y-a+t, zc+t), v3(x-a+t, y+a+t, zc+t))
	m.Face(c, v3(x-a+t, y+a+t, zc-t), v3(x+a+t, y-a+t, zc-t), v3(x+a+t, y-a+t, zc+t), v3(x-a+t, y+a+t, zc+t))
}

// leanToC60: 한쪽으로 기운 지붕(외쪽지붕). hi: 높은 쪽 0=x0, 1=x1, 2=y0, 3=y1. zl 처마, zh 높은 쪽
func leanToC60(m *Mesh, x0, y0, x1, y1, zl, zh float64, hi int, rm Mat, roof, gable RGB) {
	z := [4]float64{zl, zl, zl, zl} // (x0,y0) (x1,y0) (x1,y1) (x0,y1)
	switch hi {
	case 0:
		z[0], z[3] = zh, zh
	case 1:
		z[1], z[2] = zh, zh
	case 2:
		z[0], z[1] = zh, zh
	default:
		z[2], z[3] = zh, zh
	}
	p := [4]V3{v3(x0, y0, z[0]), v3(x1, y0, z[1]), v3(x1, y1, z[2]), v3(x0, y1, z[3])}
	defer m.primBegin().primEnd()
	om := m.SetMat(rm)
	m.Face(roof, p[0], p[1], p[2], p[3])
	m.SetMat(om)
	for i := 0; i < 4; i++ {
		a, b := p[i], p[(i+1)%4]
		if a.Z == zl && b.Z == zl {
			continue
		}
		m.Face(gable, v3(a.X, a.Y, zl), v3(b.X, b.Y, zl), b, a)
	}
}

// gableC60: 맞배지붕. 지붕은 rm 재질, 박공벽은 지금 재질로(기본 Gable은 박공벽까지 지붕 재질이 된다)
func gableC60(m *Mesh, alongX bool, x0, y0, x1, y1, z0, h, o float64, rm Mat, roof, gable RGB) {
	om := m.SetMat(rm)
	if alongX {
		m.GableX(x0, y0, x1, y1, z0, h, o, roof, gable)
	} else {
		m.GableY(x0, y0, x1, y1, z0, h, o, roof, gable)
	}
	m.SetMat(om)
	if alongX {
		ym := (y0 + y1) / 2
		for _, x := range []float64{x0 - 0.003, x1 + 0.003} {
			m.Face(gable, v3(x, y0, z0), v3(x, y1, z0), v3(x, ym, z0+h*0.97))
		}
	} else {
		xm := (x0 + x1) / 2
		for _, y := range []float64{y0 - 0.003, y1 + 0.003} {
			m.Face(gable, v3(x0, y, z0), v3(x1, y, z0), v3(xm, y, z0+h*0.97))
		}
	}
}

// ringC60: 둥근 돌림띠(코니스)
func ringC60(m *Mesh, cx, cy, z, h, r float64, n int, c RGB) {
	m.Lathe(cx, cy, z, h, [][2]float64{{0, r}, {1, r}}, n, c, true)
}

// prismC60: 첫 꼭짓점 각도 a0를 정하는 다각 기둥(위 반지름 r1로 좁힐 수 있다. 0이면 뿔)
func prismC60(m *Mesh, cx, cy, z0, h, r0, r1 float64, n int, a0 float64, side, top RGB) {
	defer m.primBegin().primEnd()
	lo, hi := make([]V3, n), make([]V3, n)
	for i := range lo {
		s, c := math.Sincos(a0 + 2*math.Pi*float64(i)/float64(n))
		lo[i] = v3(cx+c*r0, cy+s*r0, z0)
		hi[i] = v3(cx+c*r1, cy+s*r1, z0+h)
	}
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		if r1 < 1e-6 {
			m.Face(side, lo[i], lo[j], hi[i])
		} else {
			m.Face(side, lo[i], lo[j], hi[j], hi[i])
		}
	}
	if r1 > 1e-6 {
		m.Face(top, hi...)
	}
}

// frustum4C60: 네모뿔대(축에 나란한 네 면). 반 변 h0(z0) → h1(z1)
func frustum4C60(m *Mesh, cx, cy, z0, z1, h0, h1 float64, side, top RGB) {
	defer m.primBegin().primEnd()
	d := [4][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}
	for i := 0; i < 4; i++ {
		a, b := d[i], d[(i+1)%4]
		m.Face(side, v3(cx+a[0]*h0, cy+a[1]*h0, z0), v3(cx+b[0]*h0, cy+b[1]*h0, z0), v3(cx+b[0]*h1, cy+b[1]*h1, z1), v3(cx+a[0]*h1, cy+a[1]*h1, z1))
	}
	if h1 > 1e-6 {
		m.Face(top, v3(cx-h1, cy-h1, z1), v3(cx+h1, cy-h1, z1), v3(cx+h1, cy+h1, z1), v3(cx-h1, cy+h1, z1))
	}
}

// hashC60: 정해진 흩뿌림 값(0~1)
func hashC60(i, j int) float64 {
	v := math.Sin(float64(i)*12.9898+float64(j)*78.233) * 43758.5453
	return v - math.Floor(v)
}

// ---- 동로마: 하기아 소피아 ----

// byzantinesWonderC60: 하기아 소피아(537, 동로마 때 모습 — 첨탑 없음).
// 네모 몸채 위 얕고 넓은 큰 돔(밑동에 창 40개와 버팀 살), 동·서 반돔과 그 옆 작은 반돔(엑세드라),
// 남·북의 큰 아치 팀파눔(창 7+5), 네 버팀탑, 서쪽 이중 나르텍스와 공중 버팀벽, 세례당,
// 남서쪽 아우구스타이온의 유스티니아누스 기마상 기둥(추정 복원).
func byzantinesWonderC60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.25, 2.5
	wall, wallD, wallL := hexc(0xd09674), hexc(0xb47c5e), hexc(0xdcae8c)
	trim := hexc(0xe6d4b4)
	lead, leadL := hexc(0x7a848c), hexc(0x98a2a8)
	dark := hexc(0x241c1a)
	gold := hexc(0xd8b040)

	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(.1, .1, 0, 4.9, 4.9, .06, hexc(0xa49e90), hexc(0xb6b0a0))

	// 몸채(측랑과 2층 갤러리): 납판 지붕
	m.Begin(1)
	m.SetMat(MatPlaster)
	m.Box(.75, 1.1, .06, 3.75, 3.9, 1.12, wall, lead)
	// 가운데 네모 받침(돔 아래)
	const hs = .8 // 받침 반 변
	m.Box(cx-hs, cy-hs, 1.12, cx+hs, cy+hs, 2.0, wall, lead)
	// 네 버팀탑(남·북으로 둘씩): 벽돌, 납 지붕
	m.SetMat(MatBrick)
	for _, bx := range []float64{cx - hs, cx + hs} {
		m.Box(bx-.18, cy+hs, .06, bx+.18, 4.02, 1.74, wallD, wallD)
		m.Box(bx-.18, .98, .06, bx+.18, cy-hs, 1.74, wallD, wallD)
	}
	m.SetMat(MatPlaster)
	// 동쪽 앱스
	arcLatheC60(m, .75, cy, [][2]float64{{.06, .42}, {1.3, .42}}, math.Pi/2, 3*math.Pi/2, 8, wall)
	// 서쪽 나르텍스(안: 2층, 바깥: 단층)
	m.Box(3.75, 1.2, .06, 4.1, 3.8, .98, wall, lead)
	m.Box(4.1, 1.2, .06, 4.36, 3.8, .6, wall, lead)
	// 서쪽 큰 창이 난 벽
	m.Box(3.6, cy-.56, 1.0, 3.77, cy+.56, 1.6, wall, lead)
	// 반돔 아래 둥근 벽, 엑세드라 벽
	arcLatheC60(m, cx+hs, cy, [][2]float64{{1.12, .7}, {1.52, .7}}, -math.Pi/2, math.Pi/2, 14, wall)
	arcLatheC60(m, cx-hs, cy, [][2]float64{{1.12, .7}, {1.52, .7}}, math.Pi/2, 3*math.Pi/2, 14, wall)
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			m.Cylinder(cx+sx*1.17, cy+sy*.6, 1.12, .2, .3, 12, wall)
		}
	}
	// 공중 버팀벽(서쪽 정면 넷)
	m.SetMat(MatBrick)
	for _, y := range []float64{1.45, 2.15, 2.85, 3.55} {
		m.Box(4.36, y-.07, .06, 4.6, y+.07, .74, wallD, wallD)
		m.primBegin()
		m.Face(wallD, v3(4.6, y-.07, .74), v3(4.6, y+.07, .74), v3(4.1, y+.07, 1.0), v3(4.1, y-.07, 1.0))
		for _, s := range []float64{-.07, .07} {
			m.Face(wallD.Scale(.95), v3(4.6, y+s, .74), v3(4.1, y+s, 1.0), v3(4.1, y+s, .74))
		}
		m.primEnd()
	}
	// 돔 밑동 고리
	m.SetMat(MatPlaster)
	m.Cylinder(cx, cy, 2.0, .2, .77, 40, wall)

	// 지붕
	m.Begin(2)
	m.SetMat(MatMetal)
	for _, bx := range []float64{cx - hs, cx + hs} {
		m.Hip(bx-.18, cy+hs, bx+.18, 4.02, 1.74, .13, .03, .5, lead)
		m.Hip(bx-.18, .98, bx+.18, cy-hs, 1.74, .13, .03, .5, lead)
	}
	leanToC60(m, 3.75, 1.2, 4.1, 3.8, .98, 1.08, 0, MatMetal, lead, wall)
	leanToC60(m, 4.1, 1.2, 4.36, 3.8, .6, .7, 0, MatMetal, lead, wall)
	semiDomeC60(m, cx+hs, cy, 1.52, .72, .48, -math.Pi/2, math.Pi/2, 14, lead)
	semiDomeC60(m, cx-hs, cy, 1.52, .72, .48, math.Pi/2, 3*math.Pi/2, 14, lead)
	semiDomeC60(m, .75, cy, 1.3, .44, .22, math.Pi/2, 3*math.Pi/2, 8, lead)
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			m.Dome(cx+sx*1.17, cy+sy*.6, 1.32, .31, .24, 12, lead)
		}
	}
	// 측랑 지붕의 얕은 둥근 천장 등
	for _, x := range []float64{cx - .42, cx, cx + .42} {
		m.Dome(x, 3.62, 1.12, .17, .07, 10, leadL)
		m.Dome(x, 1.38, 1.12, .17, .07, 10, leadL)
	}
	m.Dome(3.5, 3.62, 1.12, .17, .07, 10, leadL)
	m.Dome(1.0, 3.62, 1.12, .17, .07, 10, leadL)
	// 큰 돔: 얕고 넓게, 갈빗대 40줄 가운데 20줄만 그린다
	m.Dome(cx, cy, 2.2, .75, .56, 28, lead)
	m.SetMat(MatFlat)
	domeRibsC60(m, cx, cy, 2.2, .75, .56, 20, .014, leadL)
	m.SetMat(MatMetal)
	m.Sphere(cx, cy, 2.79, .05, 8, gold)
	crossC60(m, cx, cy, 2.82, .3, gold)

	// 장식: 창·띠
	m.Begin(3)
	m.SetMat(MatFlat)
	// 돔 밑동: 창 40개와 창 사이 버팀 살
	for i := 0; i < 40; i++ {
		a := 2 * math.Pi * (float64(i) + .5) / 40
		wa := wallAC60(m, cx, cy, 2.0, .77, a)
		if !wa.vis() {
			continue
		}
		wa.arch(dark, 0, .04, .17, .055, .002, archRoundC60)
		wb := wallAC60(m, cx, cy, 2.0, .76, 2*math.Pi*float64(i)/40)
		m.SetMat(MatPlaster)
		wb.box(wallD, lead, -.016, 0, .016, .21, 0, .075)
		m.SetMat(MatFlat)
	}
	// 남쪽 팀파눔: 큰 아치 안에 창 7 + 5
	wt := wallYC60(m, cx, cy+hs, 1.12)
	wt.arch(wallL, 0, 0, .84, 1.2, .002, archRoundC60)
	wt.archBand(trim, 0, 0, .84, 1.2, .045, .004, archRoundC60)
	for i := -3; i <= 3; i++ {
		wt.win(trim, dark, float64(i)*.15, .07, .3, .08, .014, archRoundC60)
	}
	for i := -2; i <= 2; i++ {
		wt.win(trim, dark, float64(i)*.15, .42, .65, .08, .014, archRoundC60)
	}
	// 남쪽 측랑 벽: 아래·위 두 줄 창, 돌림띠
	ws := wallYC60(m, 0, 3.9, .06)
	bays := [][3]float64{{.75, cx - hs - .18, 2}, {cx - hs + .18, cx + hs - .18, 6}, {cx + hs + .18, 3.75, 2}}
	for _, b := range bays {
		ws.rect(trim, b[0], .52, b[1], .57, .003)
		ws.rect(trim, b[0], 1.0, b[1], 1.06, .003)
		n := int(b[2])
		for i := 0; i < n; i++ {
			u := b[0] + (b[1]-b[0])*(float64(i)+.5)/float64(n)
			ws.win(trim, dark, u, .2, .44, .085, .014, archRoundC60)
			ws.win(trim, dark, u, .66, .94, .1, .014, archRoundC60)
		}
	}
	// 버팀탑: 벽돌 띠와 작은 창
	for _, bx := range []float64{cx - hs, cx + hs} {
		wb := wallYC60(m, bx, 4.02, .06)
		for _, z := range []float64{.5, 1.0, 1.5} {
			wb.rect(trim.Scale(.92), -.18, z, .18, z+.035, .003)
		}
		wb.arch(dark, 0, 1.15, 1.4, .09, .004, archRoundC60)
		wb.arch(dark, 0, .2, .42, .09, .004, archRoundC60)
		wx := wallXC60(m, bx+.18, 3.65, .06)
		for _, z := range []float64{1.0, 1.5} {
			wx.rect(trim.Scale(.92), -.37, z, .37, z+.035, .003)
		}
		wx.arch(dark, -.12, 1.18, 1.4, .08, .004, archRoundC60)
		wx.arch(dark, .14, 1.18, 1.4, .08, .004, archRoundC60)
	}
	// 서쪽 반돔 밑 창 다섯, 서쪽 큰 창(세 칸 반원창)
	for i := -2; i <= 2; i++ {
		a := float64(i) * .52
		if math.Abs(a) < .6 {
			continue // 큰 창 벽 뒤
		}
		wa := wallAC60(m, cx+hs, cy, 1.12, .7, a)
		wa.arch(dark, 0, .12, .34, .1, .003, archRoundC60)
	}
	ww := wallXC60(m, 3.77, cy, 1.0)
	ww.arch(trim, 0, .08, .56, .96, .003, archRoundC60)
	ww.arch(dark, 0, .12, .52, .86, .008, archRoundC60)
	for _, u := range []float64{-.15, .15} {
		ww.rect(trim, u-.015, .12, u+.015, .5, .012)
	}
	ww.rect(trim, -.43, .26, .43, .285, .012)
	// 엑세드라 창
	for _, sy := range []float64{-1, 1} {
		for _, a := range []float64{-.3, .5, 1.3} {
			wa := wallAC60(m, cx+1.17, cy+sy*.6, 1.12, .3, a*sy)
			if wa.vis() {
				wa.arch(dark, 0, .05, .17, .06, .003, archRoundC60)
			}
		}
	}
	// 나르텍스: 2층 창 줄, 바깥 나르텍스의 문 셋과 창
	wn := wallXC60(m, 4.1, cy, .06)
	for i := -4; i <= 4; i++ {
		if i == -3 || i == -1 || i == 1 || i == 3 {
			continue // 공중 버팀벽 자리
		}
		wn.win(trim, dark, float64(i)*.35, .68, .88, .1, .012, archRoundC60)
	}
	we := wallXC60(m, 4.36, cy, .06)
	we.rect(trim, -1.3, .5, 1.3, .54, .003)
	we.win(trim, hexc(0x4a3220), 0, 0, .38, .2, .02, archRoundC60)
	for _, u := range []float64{-.7, .7} {
		we.win(trim, hexc(0x4a3220), u, 0, .3, .15, .016, archRoundC60)
	}
	for _, u := range []float64{-1.18, 1.18} {
		we.win(trim, dark, u, .16, .4, .09, .012, archRoundC60)
	}
	wy := wallYC60(m, 0, 3.8, .06)
	wy.win(trim, dark, 3.92, .62, .86, .09, .012, archRoundC60)
	wy.win(trim, dark, 3.92, .18, .42, .09, .012, archRoundC60)
	wy.win(trim, dark, 4.23, .18, .42, .09, .012, archRoundC60)

	// 세례당(남서쪽): 팔각 몸채와 납 돔
	m.Begin(2)
	m.SetMat(MatPlaster)
	bx, by := 3.3, 4.42
	m.Prism(bx, by, .06, .46, .3, 8, wall)
	m.SetMat(MatMetal)
	m.Lathe(bx, by, .52, .05, [][2]float64{{0, .33}, {1, .27}}, 8, lead, true)
	m.Dome(bx, by, .57, .27, .2, 12, lead)
	crossC60(m, bx, by, .76, .14, gold)
	m.SetMat(MatFlat)
	for i := 0; i < 8; i++ {
		wa := wallAC60(m, bx, by, .06, .3*math.Cos(math.Pi/8), 2*math.Pi*(float64(i)+.5)/8)
		if wa.vis() {
			wa.win(trim, dark, 0, .16, .36, .07, .012, archRoundC60)
		}
	}

	// 유스티니아누스 기둥: 층계 받침, 청동 띠를 두른 기둥, 기마상(추정 복원)
	m.Begin(3)
	jx, jy := 4.4, 4.4
	m.SetMat(MatMarble)
	for k := 0; k < 4; k++ {
		r := .26 - .04*float64(k)
		m.Box(jx-r, jy-r, .06+.04*float64(k), jx+r, jy+r, .1+.04*float64(k), hexc(0xd8d2c4), hexc(0xe6e0d2))
	}
	m.SetMat(MatMetal)
	bronze := hexc(0x9a7a44)
	m.Cylinder(jx, jy, .22, 1.2, .075, 10, bronze.Scale(.9))
	for k := 0; k < 6; k++ {
		ringC60(m, jx, jy, .3+.2*float64(k), .03, .085, 10, bronze.Scale(1.15))
	}
	m.Lathe(jx, jy, 1.42, .1, [][2]float64{{0, .08}, {.6, .14}, {1, .14}}, 10, hexc(0xd8d2c4), true)
	// 말과 기수(동쪽을 본다)
	m.Ellipsoid(v3(jx+.1, jy, 1.66), v3(jx-.1, jy, 1.66), .055, 6, bronze)
	for _, d := range [][2]float64{{.07, .03}, {.07, -.03}, {-.07, .03}, {-.07, -.03}} {
		m.Rod(v3(jx+d[0], jy+d[1], 1.52), v3(jx+d[0], jy+d[1], 1.64), .013, .013, 4, bronze)
	}
	m.Rod(v3(jx-.09, jy, 1.68), v3(jx-.15, jy, 1.78), .03, .02, 5, bronze)
	m.Sphere(jx-.17, jy, 1.79, .03, 5, bronze)
	m.Rod(v3(jx, jy, 1.69), v3(jx, jy, 1.84), .03, .025, 5, bronze)
	m.Sphere(jx, jy, 1.87, .03, 6, bronze)
	m.Rod(v3(jx, jy, 1.8), v3(jx-.04, jy+.09, 1.9), .012, .01, 4, bronze)
	m.Sphere(jx-.04, jy+.1, 1.93, .022, 5, gold)

	// 깃발(정문 옆)
	m.Flag(4.72, 3.95, .06, 1.1, pc)
}

// ---- 아르메니아: 즈바르트노츠 ----

// armeniansWonderC60: 즈바르트노츠 대성당(7세기 중엽, 토라마니안의 3층 복원안 — 추정).
// 층계 기단 위 32각 1층(반기둥 블라인드 아케이드, 그 위 둥근 창 띠), 물러난 2층과 3층 북,
// 층마다 기운 돌판 지붕, 우산 꼴 원뿔 지붕. 붉은·검은 응회암.
func armeniansWonderC60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.5
	tuff, tuffD := hexc(0xcf987c), hexc(0xa9705a)
	pale := hexc(0xe8c6aa)
	black := hexc(0x5e504c)
	roof := hexc(0x8a5644)
	dark := hexc(0x2a1c1a)
	gold := hexc(0xd8b040)

	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .04, hexc(0x9c8c68), hexc(0xa89a74))
	// 둥근 층계 기단(스틸로베이트)
	m.SetMat(MatCut)
	z := .04
	for k := 0; k < 5; k++ {
		ringC60(m, cx, cy, z, .045, 2.36-.07*float64(k), 32, black.Mix(tuff, .35+.08*float64(k)))
		z += .045
	}

	// tier: 다각 몸채 한 층. n각, 반지름 r, 높이 h. 면마다 아치(win이면 뚫린 창), 위에 둥근 창
	tier := func(layer int, r, h float64, n int, aw, az0, az1 float64, win func(i int) bool, ocu bool, ocz float64) {
		m.Begin(layer)
		m.SetMat(MatCut)
		m.Prism(cx, cy, z, h, r, n, tuff)
		// 밑동 띠, 돌림띠
		ringC60(m, cx, cy, z, .05, r+.03, n, tuffD)
		ringC60(m, cx, cy, z+az1+.07, .035, r+.022, n, black)
		ringC60(m, cx, cy, z+h-.07, .07, r+.045, n, pale)
		ap := r * math.Cos(math.Pi/float64(n))
		for i := 0; i < n; i++ {
			// 모서리 반기둥과 주두
			a := 2 * math.Pi * float64(i) / float64(n)
			px, py := cx+math.Cos(a)*(r+.004), cy+math.Sin(a)*(r+.004)
			if math.Cos(a)+math.Sin(a) > -.5 {
				m.Rod(v3(px, py, z+.05), v3(px, py, z+az1-aw*.3), .024, .022, 5, pale)
				m.Lathe(px, py, z+az1-aw*.3, .05, [][2]float64{{0, .024}, {1, .042}}, 5, black, true)
			}
			wa := wallAC60(m, cx, cy, z, ap, a+math.Pi/float64(n))
			if !wa.vis() {
				continue
			}
			m.SetMat(MatFlat)
			if win(i) {
				wa.arch(dark, 0, az0, az1, aw, .003, archRoundC60)
			} else {
				wa.arch(tuffD, 0, az0, az1, aw, .003, archRoundC60)
			}
			wa.archBand(pale, 0, az0, az1, aw, aw*.16, .005, archRoundC60)
			if ocu {
				wa.disc(pale, 0, ocz, aw*.42, .003, 10)
				wa.disc(dark, 0, ocz, aw*.27, .007, 8)
			}
			m.SetMat(MatCut)
		}
		z += h
	}
	slope := func(layer int, r0, r1, h float64, n int) {
		m.Begin(layer)
		m.SetMat(MatSlate)
		m.Lathe(cx, cy, z, h, [][2]float64{{0, r0}, {1, r1}}, n, roof, false)
		// 지붕 돌판 이음 등
		for i := 0; i < n; i += 2 {
			a := 2 * math.Pi * float64(i) / float64(n)
			if math.Cos(a)+math.Sin(a) < -.5 {
				continue
			}
			s, c := math.Sincos(a)
			m.Rod(v3(cx+c*r0, cy+s*r0, z+.008), v3(cx+c*r1, cy+s*r1, z+h+.008), .014, .014, 4, roof.Scale(.8))
		}
		z += h
	}

	// 1층: 32각, 블라인드 아케이드, 둥근 창
	z1 := z
	tier(1, 1.72, 1.05, 32, .2, .1, .58, func(i int) bool { return false }, true, .8)
	// 문(앞쪽 두 곳): 박공 틀을 두른 아치문
	m.Begin(3)
	for _, i := range []int{0, 7} {
		wa := wallAC60(m, cx, cy, z1, 1.72*math.Cos(math.Pi/32), 2*math.Pi*(float64(i)+.5)/32)
		m.SetMat(MatCut)
		wa.box(pale, pale, -.15, 0, .15, .56, 0, .05)
		m.primBegin()
		m.Face(pale, wa.p(-.19, .56, .06), wa.p(.19, .56, .06), wa.p(0, .7, .06))
		m.Face(pale.Scale(.9), wa.p(-.19, .56, 0), wa.p(-.19, .56, .06), wa.p(0, .7, .06), wa.p(0, .7, 0))
		m.Face(pale.Scale(.9), wa.p(.19, .56, 0), wa.p(.19, .56, .06), wa.p(0, .7, .06), wa.p(0, .7, 0))
		m.primEnd()
		m.SetMat(MatFlat)
		wa.arch(dark, 0, 0, .46, .17, .055, archRoundC60)
	}
	slope(2, 1.8, 1.16, .26, 32)
	// 2층: 창과 블라인드 아치가 번갈아
	tier(2, 1.14, .84, 32, .13, .12, .5, func(i int) bool { return i%2 == 0 }, true, .66)
	slope(2, 1.2, .64, .24, 32)
	// 3층(북): 16각, 길쭉한 창
	tier(3, .62, .72, 16, .1, .12, .5, func(i int) bool { return true }, false, 0)
	// 우산 꼴 원뿔 지붕과 십자가
	m.Begin(3)
	m.SetMat(MatSlate)
	m.noSmooth = true
	m.Cone(cx, cy, z, .72, .7, 16, roof)
	m.noSmooth = false
	for i := 0; i < 16; i++ {
		a := 2 * math.Pi * float64(i) / 16
		s, c := math.Sincos(a)
		if c+s < -.5 {
			continue
		}
		m.Rod(v3(cx+c*.7, cy+s*.7, z+.006), v3(cx, cy, z+.726), .014, .006, 4, roof.Scale(.8))
	}
	m.SetMat(MatMetal)
	m.Sphere(cx, cy, z+.74, .04, 6, gold)
	crossC60(m, cx, cy, z+.76, .26, gold)

	m.Flag(4.45, 4.45, .04, 1.0, pc)
}

// ---- 조지아: 스베티츠호벨리 ----

// georgiansWonderC60: 스베티츠호벨리 대성당(므츠헤타, 1010~1029).
// 동서로 긴 십자 돔 성당: 높은 맞배 신랑·익랑과 낮은 외쪽지붕 측랑, 열여섯 창의 높은 북과 원뿔 지붕,
// 벽면 블라인드 아케이드와 서쪽 정면의 큰 장식 창, 누런 사암에 붉은 돌 띠·녹색 돌 북.
// 둘레는 에레클레 2세의 방어 성벽(1787)과 둥근 망루, 종루를 얹은 문루.
func georgiansWonderC60(m *Mesh, civ *CivData, pc RGB) {
	sand, sandD, sandL := hexc(0xdcc68e), hexc(0xbfa670), hexc(0xead9a8)
	red := hexc(0xa8584a)
	green := hexc(0xaeb890)
	roof := hexc(0x66786c)
	dark := hexc(0x221c18)
	gold := hexc(0xd8b040)
	wl := hexc(0xb2a488)
	tile := hexc(0xa85c3c)

	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .05, hexc(0x7e8850), hexc(0x8a9458))
	// 문에서 서쪽 정문까지 돌길
	m.SetMat(MatCut)
	m.Box(3.9, 2.3, .05, 4.5, 2.7, .058, hexc(0xa8a08c), hexc(0xb6ae98))
	m.Box(4.2, 1.0, .05, 4.5, 2.5, .058, hexc(0xa8a08c), hexc(0xb6ae98))

	// 둘레 성벽과 망루
	m.Begin(1)
	m.SetMat(MatStone)
	for _, s := range [][4]float64{{.25, .25, 4.75, .39}, {.25, 4.61, 4.75, 4.75}, {.25, .25, .39, 4.75}, {4.61, .25, 4.75, 4.75}} {
		m.Box(s[0], s[1], 0, s[2], s[3], .5, wl, wl.Scale(1.05))
	}
	m.Crenel(.25, .25, 4.75, 4.75, .5, .065, wl)
	for i, p := range [][2]float64{{.34, .34}, {4.66, .34}, {.34, 4.66}, {4.66, 4.66}, {.3, 2.5}, {2.5, .3}} {
		h := ternF(i == 3, .7, .85)
		m.Cylinder(p[0], p[1], 0, h, .23, 12, wl.Scale(.96))
		ringC60(m, p[0], p[1], h-.06, .06, .26, 12, wl)
		if i == 3 || i == 4 {
			// 지붕 없는 총안 망루
			for k := 0; k < 8; k++ {
				a := 2 * math.Pi * float64(k) / 8
				m.Box(p[0]+math.Cos(a)*.21-.04, p[1]+math.Sin(a)*.21-.04, h, p[0]+math.Cos(a)*.21+.04, p[1]+math.Sin(a)*.21+.04, h+.08, wl, wl)
			}
		} else {
			m.SetMat(MatTile)
			m.Cone(p[0], p[1], h, .36, .29, 12, tile)
			m.SetMat(MatStone)
		}
		m.SetMat(MatFlat)
		for _, a := range []float64{.2, 1.37} {
			wa := wallAC60(m, p[0], p[1], 0, .23, a)
			wa.rect(dark, -.018, h-.3, .018, h-.15, .004)
		}
		m.SetMat(MatStone)
	}
	// 문루와 종루(서쪽 벽)
	m.Box(4.5, .92, 0, 4.86, 1.42, .95, wl.Scale(1.04), wl)
	m.Box(4.54, .97, .95, 4.82, 1.37, 1.0, wl, wl)
	for _, d := range [][2]float64{{4.56, .99}, {4.8, .99}, {4.56, 1.35}, {4.8, 1.35}} {
		m.Box(d[0]-.03, d[1]-.03, 1.0, d[0]+.03, d[1]+.03, 1.3, sand, sand)
	}
	m.Box(4.53, .96, 1.3, 4.83, 1.38, 1.35, sand, sand)
	m.SetMat(MatTile)
	m.Pyramid(4.5, .93, 4.86, 1.41, 1.35, .32, tile)
	m.SetMat(MatFlat)
	wg := wallXC60(m, 4.86, 1.17, 0)
	wg.win(sandL, dark, 0, 0, .46, .24, .03, archRoundC60)
	wg.rect(sandL, -.25, .62, .25, .66, .003)
	wg.arch(dark, 0, .72, .88, .07, .004, archRoundC60)
	m.SetMat(MatMetal)
	m.Sphere(4.68, 1.17, 1.14, .05, 6, hexc(0x8a6a3a))
	crossC60(m, 4.68, 1.17, 1.67, .16, gold)

	// 성당 몸채
	const x0, x1 = 1.0, 3.9 // 동쪽 끝, 서쪽 끝
	const ay0, ay1 = 1.72, 3.28
	const ny0, ny1 = 2.15, 2.85
	const tx0, tx1 = 2.15, 2.85 // 익랑
	const zb = .05
	const za, zl, zn = 1.02, 1.4, 1.75 // 측랑 처마, 외쪽지붕 위 끝, 신랑 처마
	const gh = .34
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(x0, ay0, zb, x1, ay1, za, sand, sandD)
	m.Box(x0, ny0, zb, x1, ny1, zn, sand, sandD)
	m.Box(tx0, ay0, zb, tx1, ay1, zn, sand, sandD)
	// 동쪽 앱스(세 면이 살짝 내민다)
	m.Box(x0-.1, ny0+.05, zb, x0, ny1-.05, zn-.1, sand, sandD)
	// 서쪽 현관(낮은 문간)
	m.Box(x1, 2.28, zb, x1+.16, 2.72, .62, sand, sandD)
	m.Begin(2)
	gableC60(m, false, x1, 2.28, x1+.16, 2.72, .62, .13, .03, MatSlate, roof, sand)
	gableC60(m, true, x0, ny0, x1, ny1, zn, gh, .04, MatSlate, roof, sand)
	gableC60(m, false, tx0, ay0, tx1, ay1, zn, gh, .04, MatSlate, roof, sand)
	leanToC60(m, tx1, ny1, x1, ay1, za, zl, 2, MatSlate, roof, sand)
	leanToC60(m, x0, ny1, tx0, ay1, za, zl, 2, MatSlate, roof, sand)
	leanToC60(m, tx1, ay0, x1, ny0, za, zl, 3, MatSlate, roof, sand)
	leanToC60(m, x0, ay0, tx0, ny0, za, zl, 3, MatSlate, roof, sand)
	// 북: 네모 받침, 16각 북, 원뿔 지붕
	const dx, dy = 2.5, 2.5
	m.Begin(3)
	m.SetMat(MatCut)
	m.Box(tx0, ny0, zn, tx1, ny1, zn+gh+.04, sand, sandD)
	const dz, dr, dh = zn + gh + .04, .37, 1.0
	m.Prism(dx, dy, dz, dh, dr, 16, green)
	ringC60(m, dx, dy, dz, .05, dr+.025, 16, sand)
	ringC60(m, dx, dy, dz+dh-.16, .04, dr+.02, 16, red)
	ringC60(m, dx, dy, dz+dh-.06, .06, dr+.05, 16, sandL)
	for i := 0; i < 16; i++ {
		a := 2 * math.Pi * float64(i) / 16
		if math.Cos(a)+math.Sin(a) > -.5 {
			px, py := dx+math.Cos(a)*(dr+.004), dy+math.Sin(a)*(dr+.004)
			m.Rod(v3(px, py, dz+.05), v3(px, py, dz+dh-.16), .017, .017, 4, sandL)
		}
		wa := wallAC60(m, dx, dy, dz, dr*math.Cos(math.Pi/16), a+math.Pi/16)
		if !wa.vis() {
			continue
		}
		m.SetMat(MatFlat)
		wa.archBand(sandL, 0, .1, .78, .095, .018, .004, archRoundC60)
		if i%2 == 0 {
			wa.arch(dark, 0, .2, .74, .05, .004, archRoundC60)
		} else {
			wa.arch(green.Scale(.86), 0, .1, .78, .095, .003, archRoundC60)
			wa.arch(dark, 0, .36, .6, .03, .006, archRoundC60)
		}
		m.SetMat(MatCut)
	}
	m.SetMat(MatSlate)
	m.noSmooth = true
	m.Cone(dx, dy, dz+dh, .78, dr+.07, 16, roof)
	m.noSmooth = false
	m.SetMat(MatMetal)
	m.Sphere(dx, dy, dz+dh+.79, .035, 6, gold)
	crossC60(m, dx, dy, dz+dh+.8, .26, gold)

	// 벽면 장식
	m.SetMat(MatFlat)
	// 서쪽 정면: 신랑 박공 아래 큰 장식 창, 블라인드 아케이드, 측랑 앞
	ww := wallXC60(m, x1, 2.5, zb)
	ww.arch(sandD, 0, .66, 1.66, .56, .003, archRoundC60)
	ww.archBand(sandL, 0, .66, 1.66, .56, .035, .006, archRoundC60)
	ww.win(red, dark, 0, .95, 1.42, .1, .03, archRoundC60)
	for _, u := range []float64{-.17, .17} {
		ww.disc(red, u, 1.5, .035, .008, 8)
	}
	ww.disc(sandL, 0, 1.9, .05, .006, 8)
	ww.disc(dark, 0, 1.9, .028, .009, 6)
	for _, s := range []float64{-1, 1} {
		ww.arch(sandD, s*.565, 0, .88, .3, .003, archRoundC60)
		ww.archBand(sandL, s*.565, 0, .88, .3, .025, .006, archRoundC60)
		ww.win(red, dark, s*.565, .42, .7, .05, .018, archRoundC60)
	}
	ww.rect(red, -.78, .95, -.35, .98, .004)
	ww.rect(red, .35, .95, .78, .98, .004)
	wp := wallXC60(m, x1+.16, 2.5, zb)
	wp.win(sandL, hexc(0x4a3018), 0, 0, .46, .2, .03, archRoundC60)
	// 남쪽 면: 익랑의 높은 아치와 창, 측랑의 블라인드 아케이드
	ws := wallYC60(m, 0, ay1, zb)
	tc := (tx0 + tx1) / 2
	ws.arch(sandD, tc, 0, 1.6, .5, .003, archRoundC60)
	ws.archBand(sandL, tc, 0, 1.6, .5, .03, .006, archRoundC60)
	ws.win(red, dark, tc, .85, 1.3, .08, .025, archRoundC60)
	ws.win(sandL, hexc(0x4a3018), tc, 0, .42, .18, .025, archRoundC60)
	ws.disc(sandL, tc, 1.88, .05, .006, 8)
	ws.disc(dark, tc, 1.88, .028, .009, 6)
	for _, seg := range [][2]float64{{x0, tx0}, {tx1, x1}} {
		n := 3
		for i := 0; i < n; i++ {
			u := seg[0] + (seg[1]-seg[0])*(float64(i)+.5)/float64(n)
			aw := (seg[1] - seg[0]) / float64(n) * .78
			ws.arch(sandD, u, 0, .86, aw, .003, archRoundC60)
			ws.archBand(sandL, u, 0, .86, aw, .022, .006, archRoundC60)
			ws.win(red, dark, u, .4, .68, .045, .016, archRoundC60)
		}
		ws.rect(red, seg[0], .93, seg[1], .96, .004)
	}
	// 신랑 고측창
	wc := wallYC60(m, 0, ny1, zb)
	for _, u := range []float64{1.3, 1.75, 3.2, 3.6} {
		wc.win(sandL, dark, u, zl-zb+.08, zn-zb-.06, .05, .014, archRoundC60)
	}
	wcx := wallXC60(m, tx1, 0, zb)
	wcx.win(sandL, dark, 3.06, zl-zb+.08, zn-zb-.06, .05, .014, archRoundC60)

	m.Flag(4.66, 4.66, .78, .7, pc)
}

// ---- 페르시아: 타크 카스라 ----

// persiansWonderC60: 타크 카스라(크테시폰, 사산 왕조 3~6세기).
// 버팀 없이 쌓은 포물선 꼴 벽돌 볼트의 큰 이완(폭 25m·높이 37m)과, 그 양옆의 여러 층 블라인드 아케이드 정면.
// 북쪽 날개는 1888년 홍수로 무너졌으나 그 전의 사진·실측도대로 양쪽을 다 세웠다.
// 맨 위 계단 꼴 총안과 뒤쪽 궁전 방, 이완 안의 옥좌·융단은 추정.
func persiansWonderC60(m *Mesh, civ *CivData, pc RGB) {
	brick, brickD, brickL := hexc(0xcfab78), hexc(0xa8845a), hexc(0xe0c398)
	niche := hexc(0x8e6e4a)
	dark := hexc(0x2a1e14)
	const cx = 2.5
	const fy, wy0 = 3.9, 3.55 // 정면, 정면 벽 뒤
	const by = 1.25           // 이완 뒤 끝
	const a, ao = .62, .96    // 볼트 안·바깥 반 폭
	const zb = .06
	const zs, zt = .72, 1.84 // 볼트 받침 높이, 안쪽 꼭대기
	const zo, zto = 1.02, 2.0
	const wh, ztop = 1.78, 2.02 // 날개 높이, 아치 위 정면 높이
	const n = 18
	curve := func(i int, hw, z0, z1 float64) (float64, float64) {
		x := -hw + 2*hw*float64(i)/n
		return cx + x, z0 + (z1-z0)*(1-math.Pow(math.Abs(x)/hw, 2.2))
	}
	in := func(i int, y float64) V3 { x, z := curve(i, a, zs, zt); return v3(x, y, z) }
	out := func(i int, y float64) V3 { x, z := curve(i, ao, zo, zto); return v3(x, y, z) }

	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .04, hexc(0xc4ae84), hexc(0xd0bb90))
	m.SetMat(MatBrick)
	m.Box(.2, 1.0, .04, 4.8, 4.3, zb, brickD, brickL.Scale(.95))

	m.Begin(1)
	m.SetMat(MatBrick)
	// 뒤쪽 궁전 방(낮은 평지붕, 추정)
	m.SetMat(MatMud)
	mud := hexc(0xc9a878)
	m.Box(.45, 1.9, zb, cx-ao, wy0, .98, mud, mud.Scale(1.06))
	m.Box(cx+ao, 1.9, zb, 4.55, wy0, .98, mud, mud.Scale(1.06))
	m.Box(.45, 1.9, .98, cx-ao, wy0, 1.04, mud.Scale(.94), mud.Scale(.94))
	m.Box(cx+ao, 1.9, .98, 4.55, wy0, 1.04, mud.Scale(.94), mud.Scale(.94))
	m.Box(.5, 1.95, 1.0, cx-ao, wy0, 1.045, mud, mud.Scale(1.08))
	m.Box(cx+ao, 1.95, 1.0, 4.5, wy0, 1.045, mud, mud.Scale(1.08))
	m.Box(cx+ao, 1.3, zb, 4.2, 1.9, .7, mud.Scale(.97), mud.Scale(1.04))
	m.SetMat(MatBrick)
	// 이완: 안벽·볼트 속·뒷벽·바깥
	m.primBegin()
	m.Face(brickL.Scale(.9), v3(cx-a, by, zb+.004), v3(cx+a, by, zb+.004), v3(cx+a, fy, zb+.004), v3(cx-a, fy, zb+.004))
	m.Face(brickD.Scale(.92), v3(cx-a, by, zb), v3(cx-a, wy0, zb), v3(cx-a, wy0, zs), v3(cx-a, by, zs))
	m.Face(brickD.Scale(.8), v3(cx+a, by, zb), v3(cx+a, wy0, zb), v3(cx+a, wy0, zs), v3(cx+a, by, zs))
	back := []V3{v3(cx-a, by, zb), v3(cx+a, by, zb)}
	for i := n; i >= 0; i-- {
		back = append(back, in(i, by))
	}
	m.Face(brickD.Scale(.82), back...)
	m.Face(brick, v3(cx+ao, by-.2, zb), v3(cx+ao, wy0, zb), v3(cx+ao, wy0, zo), v3(cx+ao, by-.2, zo))
	m.Face(brick, v3(cx-ao, by-.2, zb), v3(cx-ao, wy0, zb), v3(cx-ao, wy0, zo), v3(cx-ao, by-.2, zo))
	sg := m.smoothBeginN(2 * n)
	for i := 0; i < n; i++ {
		t := math.Abs(float64(i)+.5-n/2) / (n / 2)
		m.Face(brickD.Scale(.66+.2*t), in(i, fy), in(i+1, fy), in(i+1, by), in(i, by))
		m.Face(brick.Scale(.97), out(i, by-.2), out(i+1, by-.2), out(i+1, wy0), out(i, wy0))
	}
	m.SmoothEnd(sg)
	// 아치 위 정면 벽
	for i := 0; i < n; i++ {
		p, q := in(i, fy), in(i+1, fy)
		m.Face(brick, p, q, v3(q.X, fy, ztop), v3(p.X, fy, ztop))
	}
	m.Face(brickL, v3(cx-a, wy0, ztop), v3(cx+a, wy0, ztop), v3(cx+a, fy, ztop), v3(cx-a, fy, ztop))
	m.Face(brick, v3(cx+a, wy0, wh), v3(cx+a, fy, wh), v3(cx+a, fy, ztop), v3(cx+a, wy0, ztop))
	m.Face(brick, v3(cx-a, wy0, wh), v3(cx-a, fy, wh), v3(cx-a, fy, ztop), v3(cx-a, wy0, ztop))
	// 뒤 끝(볼트 마구리)
	bo := []V3{v3(cx-ao, by-.2, zb), v3(cx+ao, by-.2, zb)}
	for i := n; i >= 0; i-- {
		bo = append(bo, out(i, by-.2))
	}
	m.Face(brick.Scale(.9), bo...)
	m.primEnd()
	// 양 날개 정면 벽
	m.Box(.3, wy0, zb, cx-a, fy, wh, brick, brickL)
	m.Box(cx+a, wy0, zb, 4.7, fy, wh, brick, brickL)

	// 정면 장식
	m.Begin(2)
	const W = cx - a - .3 // 날개 폭
	wing := func(w wallC60, mir bool) {
		// U: 아치 쪽에서 바깥으로 잰 거리 → 벽 좌표
		U := func(u float64) float64 {
			if mir {
				return u
			}
			return W - u
		}
		// 층: z0~z1, nb칸, 반기둥(pair면 쌍기둥), 가운데 문
		type tierT struct {
			z0, z1 float64
			nb     int
			pair   bool
		}
		for ti, t := range []tierT{{0, .5, 5, true}, {.55, .98, 5, true}, {1.03, 1.3, 10, false}, {1.34, 1.54, 14, false}, {1.58, 1.72, 14, false}} {
			u0, u1 := .09, W-.03
			bw := (u1 - u0) / float64(t.nb)
			m.SetMat(MatFlat)
			for i := 0; i < t.nb; i++ {
				uc := U(u0 + bw*(float64(i)+.5))
				aw := bw * ternF(t.pair, .56, .62)
				c := niche
				if ti == 0 && i == t.nb/2 {
					c = dark // 날개 가운데의 문
				}
				w.arch(c, uc, t.z0+.03, t.z1-.045, aw, .003, archRoundC60)
				w.archBand(brickL, uc, t.z0+.03, t.z1-.045, aw, bw*.07, .005, archRoundC60)
			}
			m.SetMat(MatBrick)
			// 반기둥
			for i := 0; i <= t.nb; i++ {
				uc := u0 + bw*float64(i)
				offs := []float64{0}
				if t.pair {
					offs = []float64{-.03, .03}
				}
				if !t.pair && i%2 == 1 {
					continue
				}
				for _, o := range offs {
					b := w.p(U(uc+o), t.z0, .012)
					m.Rod(b, b.Add(v3(0, 0, t.z1-t.z0)), .02, .02, 5, brickL)
				}
			}
			// 층 사이 돌림띠
			w.box(brickL, brickL, 0, t.z1, W, t.z1+.04, 0, .035)
		}
	}
	wing(wallYC60(m, .3, fy, zb), false)
	wing(wallYC60(m, cx+a, fy, zb), true)
	// 날개 옆면(동쪽 끝): 돌림띠만
	we := wallXC60(m, 4.7, wy0, zb)
	for _, z := range []float64{.5, .98, 1.3, 1.54} {
		we.box(brickL, brickL, 0, z, fy-wy0, z+.04, 0, .035)
	}
	// 아치 둘레 홍예 띠와 아치 위 작은 벽감 줄
	m.SetMat(MatFlat)
	for i := 0; i < n; i++ {
		p, q := in(i, fy+.004), in(i+1, fy+.004)
		k := func(v V3) V3 { return v3(cx+(v.X-cx)*(a+.07)/a, v.Y, zs+(v.Z-zs)*(zt+.08-zs)/(zt-zs)) }
		m.Face(brickL, p, q, k(q), k(p))
	}
	wc := wallYC60(m, cx, fy, zb)
	for i := -4; i <= 4; i++ {
		if i == 0 {
			continue
		}
		u := float64(i) * .135
		wc.arch(niche, u, ztop-zb-.2, ztop-zb-.05, .07, .004, archRoundC60)
	}
	// 계단 꼴 총안(사산 양식, 추정)
	m.SetMat(MatBrick)
	merl := func(x0, x1, z float64) {
		for x := x0 + .02; x < x1-.08; x += .13 {
			m.Box(x, fy-.07, z, x+.09, fy, z+.05, brickL, brickL)
			m.Box(x+.025, fy-.07, z+.05, x+.065, fy, z+.09, brickL, brickL)
		}
	}
	merl(.3, cx-a, wh)
	merl(cx+a, 4.7, wh)
	merl(cx-a, cx+a, ztop)

	// 이완 안: 뒷벽 문, 옥좌 단, 융단(추정)
	m.Begin(3)
	m.SetMat(MatFlat)
	wb := wallYC60(m, cx, by, zb)
	wb.arch(brickL.Scale(.8), 0, 0, .62, .34, .003, archRoundC60)
	wb.arch(dark, 0, 0, .56, .26, .006, archRoundC60)
	m.SetMat(MatCloth)
	crim, gold, grn := hexc(0x9a2a2a), hexc(0xd8b040), hexc(0x2f7a52)
	m.Face(gold, v3(cx-.44, 1.95, zb+.012), v3(cx+.44, 1.95, zb+.012), v3(cx+.44, 3.6, zb+.012), v3(cx-.44, 3.6, zb+.012))
	m.Face(crim, v3(cx-.39, 2.0, zb+.02), v3(cx+.39, 2.0, zb+.02), v3(cx+.39, 3.55, zb+.02), v3(cx-.39, 3.55, zb+.02))
	m.Face(grn, v3(cx-.22, 2.3, zb+.028), v3(cx+.22, 2.3, zb+.028), v3(cx+.22, 3.25, zb+.028), v3(cx-.22, 3.25, zb+.028))
	m.Face(gold, v3(cx, 2.55, zb+.036), v3(cx+.12, 2.78, zb+.036), v3(cx, 3.0, zb+.036), v3(cx-.12, 2.78, zb+.036))
	m.SetMat(MatMarble)
	m.Box(cx-.26, by+.04, zb, cx+.26, by+.5, .14, hexc(0xe0d6c0), hexc(0xece4d0))
	m.SetMat(MatMetal)
	m.Box(cx-.1, by+.12, .14, cx+.1, by+.34, .26, gold, gold)
	m.Box(cx-.1, by+.1, .14, cx+.1, by+.15, .46, gold, gold)
	// 뒤쪽 방의 문·창
	m.SetMat(MatFlat)
	wr := wallXC60(m, 4.55, 1.9, zb)
	for i := 0; i < 4; i++ {
		wr.arch(dark, .25+float64(i)*.38, ternF(i == 1, 0, .4), ternF(i == 1, .42, .66), ternF(i == 1, .16, .1), .003, archRoundC60)
	}
	wr2 := wallXC60(m, 4.2, 1.3, zb)
	wr2.arch(dark, .3, 0, .36, .14, .003, archRoundC60)

	m.Flag(.36, fy-.04, wh, .7, pc)
	m.Flag(4.64, fy-.04, wh, .7, pc)
}

// ---- 사라센: 사마라 대모스크 ----

// saracensWonderC60: 사마라 대모스크(아바스 왕조 알무타와킬, 848~852)와 말위야 첨탑.
// 네모 기단 위에서 시계 반대 방향으로 다섯 바퀴 감아 오르는 나선 경사로, 꼭대기의 뾰족 벽감 여덟 개 정자,
// 반원 버팀탑(실물 44개)을 두른 구운 벽돌 담, 담 윗단의 네모 벽감 띠.
// 예배당·회랑의 평지붕과 안뜰 샘은 복원 추정(지금은 담만 남았다). 모스크는 첨탑에 견주어 줄여 놓았다.
func saracensWonderC60(m *Mesh, civ *CivData, pc RGB) {
	brick, brickD, brickL := hexc(0xd2b07c), hexc(0xb08e5e), hexc(0xe4c798)
	dark := hexc(0x30241a)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .05, hexc(0xc8b288), hexc(0xd6c198))
	const zb = .05

	// 바깥 울(지야다): 낮은 담
	m.Begin(1)
	m.SetMat(MatBrick)
	for _, s := range [][4]float64{{.18, .42, 4.82, .5}, {.18, 4.5, 4.82, 4.58}, {.18, .42, .26, 4.58}} {
		m.Box(s[0], s[1], zb, s[2], s[3], .22, brickD, brick)
	}

	// 말위야 첨탑
	const cx, cy = .98, 2.5
	m.Box(cx-.72, cy-.72, zb, cx+.72, cy+.72, .2, brick, brickL)
	m.Box(cx-.66, cy-.66, .2, cx+.66, cy+.66, .3, brick, brickL)
	m.SetMat(MatFlat)
	for _, w := range []wallC60{wallYC60(m, cx, cy+.72, zb), wallXC60(m, cx+.72, cy, zb)} {
		for i := -4; i <= 4; i++ {
			w.arch(brickD.Scale(.85), float64(i)*.15, .02, .13, .09, .003, archPointC60)
		}
	}
	m.SetMat(MatBrick)
	const zr, H = .3, 2.6 // 경사로 시작 높이, 나선 높이
	const R0, R1 = .62, .25
	const turns = 5.0
	const seg = 48
	R := func(th float64) float64 { return R0 - (R0-R1)*th/(turns*2*math.Pi) }
	Z := func(th float64) float64 {
		return zr + H*math.Max(0, math.Min(th, turns*2*math.Pi))/(turns*2*math.Pi)
	}
	// 시계 반대 방향(위에서 볼 때)으로 오른다. 시작은 모스크 쪽(+x)
	P := func(th, r, z float64) V3 { return v3(cx+math.Cos(-th)*r, cy+math.Sin(-th)*r, z) }
	m.primBegin()
	sg := m.smoothBeginN(seg)
	nseg := int(turns+1) * seg
	for i := 0; i < nseg; i++ {
		t0, t1 := 2*math.Pi*float64(i)/seg, 2*math.Pi*float64(i+1)/seg
		// 경사로 바깥 끝 아래의 벽
		m.Face(brick, P(t0, R(t0), Z(t0-2*math.Pi)), P(t1, R(t1), Z(t1-2*math.Pi)), P(t1, R(t1), Z(t1)), P(t0, R(t0), Z(t0)))
	}
	m.SmoothEnd(sg)
	for i := 0; i < nseg-seg; i++ {
		t0, t1 := 2*math.Pi*float64(i)/seg, 2*math.Pi*float64(i+1)/seg
		// 경사로 바닥
		m.Face(brickL, P(t0, R(t0), Z(t0)), P(t1, R(t1), Z(t1)), P(t1, R(t1+2*math.Pi), Z(t1)), P(t0, R(t0+2*math.Pi), Z(t0)))
	}
	var top []V3
	for i := 0; i < seg; i++ {
		th := turns*2*math.Pi + 2*math.Pi*float64(i)/seg
		top = append(top, P(th, R(th), zr+H))
	}
	m.Face(brickL, top...)
	m.primEnd()
	// 꼭대기 정자: 뾰족 벽감 여덟
	zt := zr + H
	m.Cylinder(cx, cy, zt, .34, .155, 16, brick)
	ringC60(m, cx, cy, zt+.3, .04, .17, 16, brickL)
	m.SetMat(MatFlat)
	for i := 0; i < 8; i++ {
		wa := wallAC60(m, cx, cy, zt, .155, 2*math.Pi*float64(i)/8+.39)
		if wa.vis() {
			wa.arch(dark, 0, .04, .26, .075, .003, archPointC60)
		}
	}
	// 첨탑과 모스크를 잇던 다리
	m.SetMat(MatBrick)
	m.Box(cx+.72, cy-.1, zb, 1.95, cy+.1, .2, brick, brickL)

	// 모스크: 담과 반원 버팀탑
	const mx0, mx1, my0, my1 = 1.95, 4.78, 1.3, 3.7
	const wh, wt = .5, .09
	m.Box(mx0, my0, zb, mx1, my0+wt, wh, brick, brickL)
	m.Box(mx0, my1-wt, zb, mx1, my1, wh, brick, brickL)
	m.Box(mx0, my0, zb, mx0+wt, my1, wh, brick, brickL)
	m.Box(mx1-wt, my0, zb, mx1, my1, wh, brick, brickL)
	const nl, ns = 7, 5 // 긴 변·짧은 변의 버팀탑 수(모서리 빼고)
	tower := func(x, y float64) {
		m.Cylinder(x, y, zb, wh-zb+.02, .06, 10, brick.Scale(.97))
	}
	for i := 0; i <= nl+1; i++ {
		x := mx0 + (mx1-mx0)*float64(i)/float64(nl+1)
		tower(x, my0)
		tower(x, my1)
	}
	for i := 1; i <= ns; i++ {
		y := my0 + (my1-my0)*float64(i)/float64(ns+1)
		tower(mx0, y)
		tower(mx1, y)
	}
	// 안: 예배당(남쪽, +x)과 세 회랑의 평지붕(추정), 안뜰
	m.Begin(2)
	m.SetMat(MatMud)
	rf, rfL := hexc(0xcfb688), hexc(0xdcc59a)
	const rz = .4
	const hx = 3.72 // 예배당 앞줄
	m.Box(hx, my0+wt, zb, mx1-wt, my1-wt, rz, rf, rfL)
	m.Box(mx0+wt, my0+wt, zb, mx0+wt+.26, my1-wt, rz, rf, rfL)
	m.Box(mx0+wt+.26, my0+wt, zb, hx, my0+wt+.32, rz, rf, rfL)
	m.Box(mx0+wt+.26, my1-wt-.32, zb, hx, my1-wt, rz, rf, rfL)
	// 안뜰 둘레 지붕 턱
	for _, s := range [][4]float64{{mx0 + wt + .23, my0 + wt + .29, hx + .03, my0 + wt + .32}, {mx0 + wt + .23, my1 - wt - .32, hx + .03, my1 - wt - .29},
		{mx0 + wt + .23, my0 + wt + .29, mx0 + wt + .26, my1 - wt - .29}, {hx, my0 + wt + .29, hx + .03, my1 - wt - .29}} {
		m.Box(s[0], s[1], rz, s[2], s[3], rz+.035, rf.Scale(.95), rfL)
	}
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(mx0+wt+.26, my0+wt+.32, zb, hx, my1-wt-.32, zb+.008, hexc(0xd8c8a4), hexc(0xe2d4b2))
	// 안뜰 샘
	m.Begin(3)
	fx, fy := (mx0+wt+.26+hx)/2, (my0+my1)/2
	m.SetMat(MatCut)
	m.Cylinder(fx, fy, zb, .06, .12, 12, hexc(0xd8d0c0))
	m.SetMat(MatFlat)
	m.Cylinder(fx, fy, zb+.05, .015, .095, 12, hexc(0x4a8aa8))
	// 안뜰을 보는 회랑 기둥 사이(어두운 칸)
	wn := wallXC60(m, mx0+wt+.26, my0+wt+.32, zb)
	for i := 0; i < 13; i++ {
		wn.rect(dark, .035+float64(i)*.12, .02, .035+float64(i)*.12+.075, rz-zb-.07, .003)
	}
	wsd := wallYC60(m, mx0+wt+.26, my0+wt+.32, zb)
	for i := 0; i < 11; i++ {
		wsd.rect(dark, .04+float64(i)*.12, .02, .04+float64(i)*.12+.075, rz-zb-.07, .003)
	}
	// 담 윗단의 네모 벽감 띠와 문
	for i := 0; i <= nl; i++ {
		xa := mx0 + (mx1-mx0)*float64(i)/float64(nl+1)
		w := wallYC60(m, xa, my1, zb)
		bw := (mx1 - mx0) / float64(nl+1)
		for k := 0; k < 5; k++ {
			u := .07 + (bw-.14)*(float64(k)+.5)/5
			w.rect(brickD.Scale(.72), u-.02, wh-zb-.11, u+.02, wh-zb-.05, .003)
			w.disc(brickD.Scale(.5), u, wh-zb-.08, .011, .006, 6)
		}
		if i == 1 || i == 3 || i == 6 {
			w.win(brickL, dark, bw/2, 0, .22, .09, .012, archPointC60)
		}
	}
	for i := 0; i <= ns; i++ {
		ya := my0 + (my1-my0)*float64(i)/float64(ns+1)
		w := wallXC60(m, mx1, ya, zb)
		bw := (my1 - my0) / float64(ns+1)
		for k := 0; k < 5; k++ {
			u := .07 + (bw-.14)*(float64(k)+.5)/5
			w.rect(brickD.Scale(.72), u-.02, wh-zb-.11, u+.02, wh-zb-.05, .003)
			w.disc(brickD.Scale(.5), u, wh-zb-.08, .011, .006, 6)
		}
		if i == 1 || i == 4 {
			w.win(brickL, dark, bw/2, 0, .22, .09, .012, archPointC60)
		}
		// 키블라 벽의 다엽 아치 창(칸마다 둘)
		for _, f := range []float64{.33, .67} {
			if i == 1 || i == 4 {
				continue
			}
			w.arch(dark, bw*f, .2, .3, .045, .004, archRoundC60)
		}
	}
	// 미흐라브(키블라 벽 가운데의 네모 돌출)
	m.SetMat(MatBrick)
	m.Box(mx1, fy-.09, zb, mx1+.07, fy+.09, wh-.04, brick, brickL)

	m.Flag(mx1-.05, my1-.05, wh, .7, pc)
}

// ---- 튀르크: 셀리미예 모스크 ----

// ottoMinaretC60: 오스만 연필 첨탑 — 받침, 모난 홈 몸, 무카르나스 받침 발코니(셰레페) 셋, 납 원뿔 지붕과 알렘
func ottoMinaretC60(m *Mesh, x, y, z0, h, r float64, stone, lead, gold RGB) {
	m.SetMat(MatCut)
	m.Box(x-r*2, y-r*2, z0, x+r*2, y+r*2, z0+h*.2, stone, stone)
	prismC60(m, x, y, z0+h*.2, h*.05, r*2.4, r, 8, math.Pi/8, stone.Scale(.95), stone)
	zs := z0 + h*.25
	m.Prism(x, y, zs, h*.57, r, 12, stone)
	m.Prism(x, y, z0+h*.82, h*.06, r*.82, 12, stone)
	for _, f := range []float64{.46, .64, .82} {
		z := z0 + h*f
		m.Lathe(x, y, z-.11, .11, [][2]float64{{0, r}, {.5, r * 1.35}, {1, r * 1.95}}, 12, stone.Scale(.9), true)
		ringC60(m, x, y, z, .05, r*1.95, 12, stone.Scale(1.05))
		m.Lathe(x, y, z+.05, .008, [][2]float64{{0, r * 1.8}, {1, r * 1.8}}, 12, stone.Scale(.8), true)
	}
	m.SetMat(MatMetal)
	m.Cone(x, y, z0+h*.88, h*.12, r*.95, 12, lead)
	m.Rod(v3(x, y, z0+h), v3(x, y, z0+h+.12), .012, .006, 4, gold)
	m.Sphere(x, y, z0+h+.03, .022, 5, gold)
}

// turksWonderC60: 셀리미예 모스크(에디르네, 미마르 시난, 1568~1575).
// 여덟 기둥이 받치는 지름 31m 큰 돔과 그 둘레의 팔각 무게탑 여덟, 모서리의 작은 반돔 넷, 키블라 쪽 미흐라브 돌출,
// 예배당 네 귀의 발코니 셋짜리 가는 첨탑 넷(71m), 작은 돔 회랑을 두른 앞뜰과 샤드르반, 꿀빛 사암에 붉은 돌 홍예.
func turksWonderC60(m *Mesh, civ *CivData, pc RGB) {
	stone, stoneD, stoneL := hexc(0xe0cda2), hexc(0xc2ac80), hexc(0xeedfba)
	red := hexc(0xb4664e)
	lead, leadL := hexc(0x76808a), hexc(0x949ea6)
	dark := hexc(0x221c1a)
	gold := hexc(0xd8b040)
	const cx, cy = 1.75, 2.5
	const hx0, hx1, hy0, hy1 = .75, 2.75, 1.3, 3.7 // 예배당
	const qx1 = 4.62                               // 앞뜰 끝
	const zb = .05

	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(.1, .1, 0, 4.9, 4.9, zb, hexc(0xb8b09c), hexc(0xc8c0aa))

	// 예배당 몸채
	m.Begin(1)
	m.SetMat(MatCut)
	const zh = 1.0
	m.Box(hx0, hy0, zb, hx1, hy1, zh, stone, lead)
	// 미흐라브 돌출(키블라, -x)
	m.Box(hx0-.28, cy-.42, zb, hx0, cy+.42, .9, stone, lead)
	// 팔각 받침과 무게탑
	const ro = .95
	prismC60(m, cx, cy, zh, .42, ro, ro, 8, math.Pi/8, stone, lead)
	for i := 0; i < 8; i++ {
		a := math.Pi/8 + math.Pi/4*float64(i)
		tx, ty := cx+math.Cos(a)*(ro+.03), cy+math.Sin(a)*(ro+.03)
		m.SetMat(MatCut)
		prismC60(m, tx, ty, zh, .68, .12, .12, 8, math.Pi/8, stoneD.Mix(stone, .5), stone)
		ringC60(m, tx, ty, zh+.64, .04, .135, 8, stoneL)
		m.SetMat(MatMetal)
		m.Lathe(tx, ty, zh+.68, .2, [][2]float64{{0, .125}, {.35, .11}, {.7, .06}, {1, 0}}, 8, lead, false)
		m.Rod(v3(tx, ty, zh+.88), v3(tx, ty, zh+.96), .008, .004, 4, gold)
	}
	// 모서리 반돔(엑세드라)과 그 벽
	for i := 0; i < 4; i++ {
		a := math.Pi/4 + math.Pi/2*float64(i)
		ex, ey := cx+math.Cos(a)*.86, cy+math.Sin(a)*.86
		m.SetMat(MatCut)
		arcLatheC60(m, ex, ey, [][2]float64{{zh, .4}, {zh + .2, .4}}, a-math.Pi/2, a+math.Pi/2, 10, stone)
		m.SetMat(MatMetal)
		semiDomeC60(m, ex, ey, zh+.2, .41, .26, a-math.Pi/2, a+math.Pi/2, 10, lead)
		if math.Cos(a)+math.Sin(a) > -.2 {
			m.SetMat(MatFlat)
			for _, da := range []float64{-.9, -.3, .3, .9} {
				wa := wallAC60(m, ex, ey, zh, .4, a+da)
				if wa.vis() {
					wa.arch(dark, 0, .04, .16, .06, .003, archPointC60)
				}
			}
		}
	}
	// 돔 북과 큰 돔
	m.Begin(2)
	m.SetMat(MatCut)
	const zd = zh + .42
	m.Cylinder(cx, cy, zd, .16, .86, 32, stone)
	m.SetMat(MatMetal)
	m.Dome(cx, cy, zd+.16, .86, .66, 32, lead)
	m.SetMat(MatFlat)
	domeRibsC60(m, cx, cy, zd+.16, .86, .66, 16, .01, leadL)
	m.SetMat(MatMetal)
	m.Rod(v3(cx, cy, zd+.8), v3(cx, cy, zd+1.12), .02, .008, 5, gold)
	m.Sphere(cx, cy, zd+.9, .045, 6, gold)
	m.Sphere(cx, cy, zd+.99, .03, 6, gold)
	m.SetMat(MatFlat)
	for i := 0; i < 32; i++ {
		wa := wallAC60(m, cx, cy, zd, .86, 2*math.Pi*(float64(i)+.5)/32)
		if wa.vis() {
			wa.arch(dark, 0, .03, .13, .06, .003, archPointC60)
		}
	}
	// 팔각 받침의 큰 아치와 창(바른 방향 면)
	for _, a := range []float64{0, math.Pi / 2} {
		wa := wallAC60(m, cx, cy, zh, ro*math.Cos(math.Pi/8), a)
		wa.arch(stoneL, 0, 0, .4, .56, .003, archPointC60)
		wa.archBand(red, 0, 0, .4, .56, .03, .005, archPointC60)
		for _, u := range []float64{-.16, 0, .16} {
			wa.arch(dark, u, .05, ternF(u == 0, .3, .22), .07, .008, archPointC60)
		}
	}
	// 예배당 옆면(+y): 아래 아케이드 갤러리, 위 두 줄 창
	wy := wallYC60(m, hx0, hy1, zb)
	for i := 0; i < 6; i++ {
		u := .34 + float64(i)*.265
		wy.arch(dark, u, .04, .4, .17, .004, archPointC60)
		wy.archBand(red, u, .04, .4, .17, .025, .006, archPointC60)
		wy.win(stoneL, dark, u, .52, .68, .07, .012, archPointC60)
		wy.win(stoneL, dark, u, .76, .9, .07, .012, archPointC60)
	}
	wy.rect(stoneD, .14, .455, 1.86, .48, .003)
	// 예배당 앞면(+x)에서 앞뜰 위로 보이는 창
	wx := wallXC60(m, hx1, cy, zb)
	for i := -3; i <= 3; i++ {
		wx.win(stoneL, dark, float64(i)*.28, .76, .9, .07, .012, archPointC60)
	}

	// 앞뜰: 담, 작은 돔 회랑, 샤드르반
	m.Begin(1)
	m.SetMat(MatCut)
	const qh, qt = .58, .07
	m.Box(hx1, hy0, zb, qx1, hy0+qt, qh, stone, stoneL)
	m.Box(hx1, hy1-qt, zb, qx1, hy1, qh, stone, stoneL)
	m.Box(qx1-qt, hy0, zb, qx1, hy1, qh, stone, stoneL)
	// 회랑 지붕(납)과 작은 돔
	const pd = .3                                                // 회랑 깊이
	m.Box(hx1, hy0+qt, zb, hx1+pd+.04, hy1-qt, .72, stone, lead) // 예배당 앞 높은 회랑(손 제마트 예리)
	m.Box(qx1-qt-pd, hy0+qt, zb, qx1-qt, hy1-qt, .5, stone, lead)
	m.Box(hx1+pd+.04, hy0+qt, zb, qx1-qt-pd, hy0+qt+pd, .5, stone, lead)
	m.Box(hx1+pd+.04, hy1-qt-pd, zb, qx1-qt-pd, hy1-qt, .5, stone, lead)
	m.Begin(2)
	m.SetMat(MatMetal)
	for i := 0; i < 5; i++ {
		y := hy0 + qt + (hy1-hy0-2*qt)*(float64(i)+.5)/5
		r := ternF(i == 2, .17, .15)
		m.Cylinder(hx1+pd/2+.02, y, .72, .03, r, 10, stone)
		m.Dome(hx1+pd/2+.02, y, .75, r, r*.7, 10, lead)
		m.Cylinder(qx1-qt-pd/2, y, .5, .025, .14, 10, stone)
		m.Dome(qx1-qt-pd/2, y, .525, .14, .1, 10, lead)
	}
	for i := 0; i < 3; i++ {
		x := hx1 + pd + .04 + (qx1-qt-pd-hx1-pd-.04)*(float64(i)+.5)/3
		for _, y := range []float64{hy0 + qt + pd/2, hy1 - qt - pd/2} {
			m.Cylinder(x, y, .5, .025, .14, 10, stone)
			m.Dome(x, y, .525, .14, .1, 10, lead)
		}
	}
	// 정문(앞뜰 서쪽 가운데의 높은 문틀)
	m.SetMat(MatCut)
	m.Box(qx1-qt-.02, cy-.24, zb, qx1+.05, cy+.24, .86, stone, stoneL)
	m.Begin(3)
	m.SetMat(MatFlat)
	wp := wallXC60(m, qx1+.05, cy, zb)
	wp.arch(stoneD, 0, 0, .74, .3, .003, archPointC60)
	wp.archBand(red, 0, 0, .74, .3, .025, .005, archPointC60)
	wp.arch(dark, 0, 0, .36, .16, .008, archRoundC60)
	wp.rect(stoneL, -.2, .76, .2, .79, .004)
	// 앞뜰 담의 창(두 줄)
	wq := wallXC60(m, qx1, cy, zb)
	for _, u := range []float64{-1.0, -.72, -.44, .44, .72, 1.0} {
		wq.win(stoneL, dark, u, .1, .25, .07, .012, archRoundC60)
		wq.win(stoneL, dark, u, .36, .5, .06, .012, archPointC60)
	}
	wqy := wallYC60(m, hx1, hy1, zb)
	for i := 0; i < 6; i++ {
		u := .2 + float64(i)*.29
		wqy.win(stoneL, dark, u, .1, .25, .07, .012, archRoundC60)
		wqy.win(stoneL, dark, u, .36, .5, .06, .012, archPointC60)
	}
	// 회랑 아케이드(안뜰 쪽): 붉고 흰 홍예
	wa1 := wallXC60(m, hx1+pd+.04, cy, zb)
	for i := -2; i <= 2; i++ {
		u := float64(i) * (hy1 - hy0 - 2*qt) / 5
		wa1.arch(dark, u, 0, .6, .3, .004, archPointC60)
		wa1.archBand(red, u, .0, .6, .3, .03, .006, archPointC60)
	}
	wa2 := wallYC60(m, hx1+pd+.04, hy0+qt+pd, zb)
	for i := 0; i < 3; i++ {
		u := (qx1 - qt - pd - hx1 - pd - .04) * (float64(i) + .5) / 3
		wa2.arch(dark, u, 0, .4, .24, .004, archPointC60)
		wa2.archBand(red, u, 0, .4, .24, .025, .006, archPointC60)
	}
	// 샤드르반(세정 샘)
	sx, sy := (hx1+pd+.04+qx1-qt-pd)/2, cy
	m.SetMat(MatMarble)
	m.Prism(sx, sy, zb, .1, .14, 12, hexc(0xe8e2d4))
	m.SetMat(MatFlat)
	m.Cylinder(sx, sy, zb+.09, .02, .11, 12, hexc(0x4a8aa8))
	m.SetMat(MatMarble)
	m.Cylinder(sx, sy, zb+.1, .1, .025, 6, hexc(0xe8e2d4))

	// 첨탑 넷(예배당 네 귀)
	m.Begin(3)
	for _, p := range [][2]float64{{hx0 + .1, hy0 + .1}, {hx0 + .1, hy1 - .1}, {hx1 - .1, hy0 + .1}, {hx1 - .1, hy1 - .1}} {
		ottoMinaretC60(m, p[0], p[1], zb, 3.75, .075, stone, lead, gold)
	}
	m.Flag(qx1+.02, hy1-.03, qh, .6, pc)
}

// ---- 베르베르: 하산 탑 ----

// berbersWonderC60: 하산 탑(라바트, 알모하드 왕조 야쿠브 알만수르, 1195~1199 — 미완성).
// 붉은 사암 네모 탑(한 변 16m, 높이 44m에서 공사 중단)의 면마다 다른 세 단 장식: 다엽 블라인드 아치와
// 맨 위의 세브카(마름모 그물) 무늬. 남쪽으로 미완성 모스크의 돌기둥 밭(약 348개)과 다진 흙 담의 자취.
func berbersWonderC60(m *Mesh, civ *CivData, pc RGB) {
	stone, stoneD, stoneL := hexc(0xc88e64), hexc(0xa46c4a), hexc(0xdcaa80)
	dark := hexc(0x2e1e16)
	col := hexc(0xd6cebc)
	pise := hexc(0xb0825e)
	const zb = .06
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(.1, .1, 0, 4.9, 4.9, zb, hexc(0xb4a890), hexc(0xcabfa6))

	// 탑
	const tx0, tx1, ty0, ty1 = .42, 1.52, 1.95, 3.05
	const th = 3.15
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(tx0-.06, ty0-.06, zb, tx1+.06, ty1+.06, zb+.08, stoneD, stoneL)
	m.Box(tx0, ty0, zb, tx1, ty1, th, stone, stoneD)
	// 미완성 꼭대기: 들쭉날쭉 남은 돌 켜
	for i := 0; i < 7; i++ {
		u := float64(i) * .157
		h := .04 + .1*hashC60(i, 3)
		m.Box(tx0+u, ty1-.14, th, tx0+u+.15, ty1, th+h, stone, stoneD)
		h = .04 + .1*hashC60(i, 5)
		m.Box(tx1-.14, ty0+u, th, tx1, ty0+u+.15, th+h, stone, stoneD)
		h = .03 + .08*hashC60(i, 7)
		m.Box(tx0+u, ty0, th, tx0+u+.15, ty0+.14, th+h, stone, stoneD)
		m.Box(tx0, ty0+u, th, tx0+.14, ty0+u+.15, th+h, stone, stoneD)
	}
	m.Box(tx0+.3, ty0+.3, th, tx1-.3, ty1-.3, th+.1, stoneD, stoneD.Scale(.9))

	// 면 장식(두 앞면이 서로 다르다)
	m.Begin(2)
	m.SetMat(MatFlat)
	// lobed: 다엽 아치(아치 가장자리를 작은 원으로 깎아 낸다)
	lobed := func(w wallC60, u, z0, z1, wd float64, bg RGB, kind int) {
		w.arch(dark.Mix(stoneD, .45), u, z0, z1, wd, .006, kind)
		head, top := archHeadC60(kind, 8)
		zs := z1 - top*wd
		for i := 1; i < len(head); i += 1 {
			w.disc(bg, u+head[i][0]*wd*1.02, zs+head[i][1]*wd*1.02, wd*.085, .009, 6)
		}
	}
	// sebka: 마름모 그물
	sebka := func(w wallC60, u0, z0, u1, z1, sp float64) {
		const k = 1.7 // 기울기
		for _, dir := range []float64{1, -1} {
			for ua := u0 - (z1-z0)/k; ua < u1; ua += sp {
				t0 := math.Max(0, u0-ua)
				t1 := math.Min((z1-z0)/k, u1-ua)
				if t1-t0 < .02 {
					continue
				}
				p := func(t, o float64) V3 {
					uu := ua + t + o
					if dir < 0 {
						uu = u0 + u1 - uu
					}
					return w.p(uu, z0+k*t, .01)
				}
				m.Face(stoneL, p(t0, -.011), p(t0, .011), p(t1, .011), p(t1, -.011))
			}
		}
	}
	face := func(w wallC60, v int) {
		const hw = .44
		panel := stoneD.Mix(stone, .35)
		// 아랫단: 말굽 아치 문(남쪽 면)과 좁은 창
		if v == 0 {
			w.rect(stoneL, -.2, .08, .2, .56, .003)
			w.arch(panel, 0, .08, .52, .3, .006, archShoeC60)
			w.arch(dark, 0, .08, .44, .19, .009, archShoeC60)
		} else {
			w.rect(stoneL, -.1, .22, .1, .5, .003)
			w.arch(dark, 0, .26, .46, .09, .006, archShoeC60)
		}
		// 1단: 네모 틀 안의 큰 다엽 아치
		w.rect(panel, -hw, .7, hw, 1.38, .003)
		if v == 0 {
			lobed(w, 0, .74, 1.34, .62, panel, archPointC60)
			w.arch(dark, -.1, .78, 1.02, .09, .012, archShoeC60)
			w.arch(dark, .1, .78, 1.02, .09, .012, archShoeC60)
		} else {
			for _, u := range []float64{-.21, .21} {
				lobed(w, u, .74, 1.32, .36, panel, archRoundC60)
				w.arch(dark, u, .78, 1.0, .08, .012, archShoeC60)
			}
		}
		// 2단: 다엽 아치 셋(가운데 창)
		w.rect(panel, -hw, 1.5, hw, 2.12, .003)
		for i := -1; i <= 1; i++ {
			u := float64(i) * .28
			lobed(w, u, 1.54, 2.06, .23, panel, ternI(v == 0, archRoundC60, archPointC60))
			if i == 0 || v == 1 {
				w.arch(dark, u, 1.58, 1.82, .07, .012, archShoeC60)
			}
		}
		// 3단: 작은 아치 줄에서 솟는 세브카
		w.rect(panel.Scale(.9), -hw, 2.24, hw, 3.02, .003)
		na := 3 + v
		for i := 0; i < na; i++ {
			u := -hw + 2*hw*(float64(i)+.5)/float64(na)
			w.arch(dark.Mix(stoneD, .5), u, 2.26, 2.5, 2*hw/float64(na)*.6, .006, archShoeC60)
		}
		sebka(w, -hw, 2.52, hw, 3.0, 2*hw/float64(na)/2)
		// 단 사이 띠
		for _, z := range []float64{.6, 1.42, 2.16, 3.05} {
			w.rect(stoneL, -.55, z, .55, z+.03, .004)
		}
	}
	face(wallXC60(m, tx1, (ty0+ty1)/2, zb), 0)
	face(wallYC60(m, (tx0+tx1)/2, ty1, zb), 1)

	// 다진 흙 담의 자취(북쪽·동쪽), 군데군데 무너졌다
	m.Begin(1)
	m.SetMat(MatMud)
	for i := 0; i < 12; i++ {
		y := .3 + float64(i)*.37
		if y+.33 > ty0-.1 && y < ty1+.1 {
			continue
		}
		h := .14 + .3*hashC60(i, 11)
		m.Box(.84, y, zb, .96, y+.35, zb+h, pise, pise.Scale(1.08))
	}
	for i := 0; i < 11; i++ {
		x := 1.0 + float64(i)*.35
		h := .1 + .28*hashC60(i, 13)
		if i%4 == 3 {
			continue
		}
		m.Box(x, .3, zb, x+.33, .42, zb+h, pise, pise.Scale(1.08))
	}

	// 기둥 밭: 돌 북을 쌓은 둥근 기둥, 높이가 제각각
	m.Begin(2)
	m.SetMat(MatCut)
	for i := 0; i < 10; i++ {
		for j := 0; j < 14; j++ {
			x := 1.88 + float64(i)*.3
			y := .62 + float64(j)*.29
			if j == 6 || j == 7 {
				y += ternF(j == 6, -.03, .03) // 가운데 통로는 조금 넓다
			}
			r := hashC60(i, j)
			h := .2 + .34*r
			if hashC60(j, i+20) < .08 {
				h = .08 // 밑동만 남은 것
			}
			c := col.Scale(.92 + .12*hashC60(i+7, j))
			m.Cylinder(x, y, zb, h, .052, 7, c)
			ringC60(m, x, y, zb, .025, .066, 7, c.Scale(.9))
		}
	}
	m.Flag(1.7, 3.6, zb, 1.1, pc)
}

// ---- 에티오피아: 비에테 아마누엘 ----

// ethiopiansWonderC60: 비에테 아마누엘(랄리벨라, 12~13세기).
// 붉은 응회암 암반을 네모나게 파 내려가 남긴 통돌 성당(18×12m, 높이 약 11.5m). 층계 기단 위에서
// 벽기둥과 가로 돌림띠가 번갈아 들고 나는 악숨 양식 벽, 세 줄 창(아래 십자 꼴·가운데 아치·위 네모 — 창 꼴은 추정),
// 살짝 기운 평지붕. 둘레는 구덩이 벽과 굴 문, 내려가는 도랑길.
func ethiopiansWonderC60(m *Mesh, civ *CivData, pc RGB) {
	rock, rockD, rockL := hexc(0xa8644c), hexc(0x804836), hexc(0xbc7a60)
	ch, chD, chL := hexc(0xbc745a), hexc(0x8e5240), hexc(0xd08e72)
	grass := hexc(0x9c8e58)
	dark := hexc(0x24140e)
	const zf = .04
	// 암반 윗면(뒤가 높고 앞이 낮은 비탈)
	hgt := func(x, y float64) float64 { return 1.62 - .14*(x-.1) - .14*(y-.1) }
	const px0, px1, py0, py1 = 1.0, 4.3, 1.15, 3.95 // 구덩이

	m.Begin(0)
	m.SetMat(MatRock)
	m.Box(.1, .1, 0, 4.9, 4.9, zf, rockD, rockD.Scale(.9))

	m.Begin(1)
	// block: 윗면이 비탈을 따르는 바위 덩이
	block := func(x0, y0, x1, y1 float64) {
		m.primBegin()
		a, b, c, d := v3(x0, y0, hgt(x0, y0)), v3(x1, y0, hgt(x1, y0)), v3(x1, y1, hgt(x1, y1)), v3(x0, y1, hgt(x0, y1))
		m.Face(grass.Mix(rockL, .45), a, b, c, d)
		fl := func(p V3) V3 { return v3(p.X, p.Y, 0) }
		m.Face(rock, fl(d), fl(c), c, d)
		m.Face(rock.Scale(.94), fl(b), fl(c), c, b)
		m.Face(rock, fl(a), fl(b), b, a)
		m.Face(rock, fl(a), fl(d), d, a)
		m.primEnd()
	}
	block(.15, .15, 4.85, py0)
	block(.15, py0, px0, 4.85)
	block(px0, py1, 4.85, 4.85)
	block(px1, py0, 4.85, 3.2)
	block(px1, 3.52, 4.85, py1)
	// 도랑길 바닥(밖에서 구덩이로 내려가는 계단)
	for k := 0; k < 5; k++ {
		x := px1 + .11*float64(k)
		m.Box(x, 3.2, 0, x+.11, 3.52, zf+.03*float64(k), rockD, rockL.Scale(.9))
	}
	// 바위 결: 구덩이 벽과 바깥 벼랑의 가로 줄, 굴 문
	m.SetMat(MatFlat)
	wbx := wallXC60(m, px0, py0, 0)
	wby := wallYC60(m, px0, py0, 0)
	for k := 0; k < 4; k++ {
		z := .3 + .28*float64(k)
		// 벽 높이(비탈)를 넘지 않는 데까지만
		lim := (hgt(px0, py0) - z - .06) / .14
		if lim > .2 {
			wbx.rect(rockD, 0, z, math.Min(py1-py0, lim), z+.025, .003)
			wby.rect(rockD, 0, z, math.Min(px1-px0, lim), z+.025, .003)
		}
	}
	for _, u := range []float64{.5, 1.5, 2.35} {
		wbx.arch(dark, u, zf, .42, .2, .005, archRoundC60)
	}
	for _, u := range []float64{.45, 2.9} {
		wby.arch(dark, u, zf, .4, .18, .005, archRoundC60)
	}
	wby.rect(dark, 1.5, .55, 1.62, .75, .005)
	wby.rect(dark, 2.0, .55, 2.12, .75, .005)
	wox := wallXC60(m, 4.85, .15, 0)
	woy := wallYC60(m, .15, 4.85, 0)
	for k := 0; k < 2; k++ {
		z := .12 + .2*float64(k)
		woy.rect(rockD, 0, z, 4.7-1.4*float64(k), z+.025, .003)
		wox.rect(rockD, 0, z, 3.05-1.2*float64(k), z+.025, .003)
	}
	// 바위 덩이와 풀 자리
	m.SetMat(MatRock)
	for i := 0; i < 44; i++ {
		x, y := .3+4.4*hashC60(i, 1), .3+4.4*hashC60(i, 2)
		if x > px0-.15 && x < px1+.15 && y > py0-.15 && y < py1+.15 {
			continue
		}
		r := .05 + .07*hashC60(i, 3)
		m.Sphere(x, y, hgt(x, y)+r*.3, r, 6, rock.Scale(.9+.2*hashC60(i, 4)))
	}
	m.SetMat(MatFlat)
	for i := 0; i < 14; i++ {
		x, y := .35+4.3*hashC60(i, 21), .35+4.3*hashC60(i, 22)
		if x > px0-.25 && x < px1+.25 && y > py0-.25 && y < py1+.25 {
			continue
		}
		r := .1 + .1*hashC60(i, 23)
		var pts []V3
		for k := 0; k < 7; k++ {
			a := 2 * math.Pi * float64(k) / 7
			qx, qy := x+math.Cos(a)*r, y+math.Sin(a)*r*.7
			pts = append(pts, v3(qx, qy, hgt(qx, qy)+.004))
		}
		m.Face(hexc(0x8a8650).Scale(.9+.15*hashC60(i, 24)), pts...)
	}

	// 암반 위의 올리브·향나무(뒤쪽 높은 데)
	for i, p := range [][2]float64{{.45, .5}, {1.3, .4}, {2.6, .55}, {3.7, .45}, {.5, 1.7}, {.45, 3.0}, {.6, 4.3}, {4.55, .6}} {
		z := hgt(p[0], p[1])
		h := .3 + .2*hashC60(i, 31)
		m.SetMat(MatBark)
		m.Rod(v3(p[0], p[1], z-.02), v3(p[0]+.02, p[1], z+h), .035, .02, 5, hexc(0x5a4632))
		m.SetMat(MatLeaf)
		lf := hexc(0x5c7040).Scale(.9 + .25*hashC60(i, 32))
		if i%3 == 0 { // 향나무: 뾰족
			m.Lathe(p[0]+.02, p[1], z+h*.45, h*1.5, [][2]float64{{0, .1}, {.25, .15}, {.7, .08}, {1, 0}}, 7, lf.Scale(.85), false)
		} else {
			m.Sphere(p[0]+.02, p[1], z+h+.08, .19, 7, lf)
			m.Sphere(p[0]-.1, p[1]+.08, z+h, .13, 6, lf.Scale(.92))
			m.Sphere(p[0]+.13, p[1]-.06, z+h+.02, .12, 6, lf.Scale(1.06))
		}
	}

	// 구덩이 바닥
	m.Begin(0)
	m.SetMat(MatRock)
	m.primBegin()
	m.Face(rockD.Scale(1.05), v3(px0, py0, zf+.002), v3(px1, py0, zf+.002), v3(px1, py1, zf+.002), v3(px0, py1, zf+.002))
	m.primEnd()

	// 성당
	const cx0, cx1, cy0, cy1 = 1.55, 3.75, 1.85, 3.25
	m.Begin(2)
	m.SetMat(MatRock)
	for k := 0; k < 3; k++ {
		o := .14 - .045*float64(k)
		m.Box(cx0-o, cy0-o, zf, cx1+o, cy1+o, zf+.05*float64(k+1), ch.Scale(.92), chL)
	}
	const z0, z1 = .19, 1.5
	m.SetMat(MatPlaster)
	m.Box(cx0, cy0, z0, cx1, cy1, z1, chD, chD)
	// 벽기둥과 돌림띠가 만드는 격자(악숨 양식), 칸마다 창
	const pd = .045
	sz := []float64{z0, .62, 1.05, z1 - .06} // 돌림띠 아래 끝
	wall := func(w wallC60, L float64, nb int, pw float64, door int) {
		bw := (L - pw*float64(nb+1)) / float64(nb)
		for i := 0; i <= nb; i++ {
			u := (pw + bw) * float64(i)
			w.box(ch, chL, u, 0, u+pw, z1-z0, 0, pd)
		}
		for _, z := range sz {
			w.box(chL, chL, 0, z-z0, L, z-z0+.06, 0, pd+.012)
		}
		// 층 가운데의 얕은 가로 켜(나무·돌을 번갈아 쌓은 벽을 본뜬 것)
		om := m.SetMat(MatFlat)
		for i := 0; i < nb; i++ {
			uc := pw + (pw+bw)*float64(i) + bw/2
			u0, u1 := uc-bw/2, uc+bw/2
			for s := 0; s < 3; s++ {
				zl, zh := sz[s]-z0+.06, sz[s+1]-z0
				zm := (zl + zh) / 2
				w.rect(ch.Scale(.93), u0, zl+.04, u1, zl+.075, .003)
				w.rect(ch.Scale(.93), u0, zh-.075, u1, zh-.04, .003)
				ww := math.Min(.12, bw*.5)
				switch {
				case s == 0 && i == door:
					// 문: 모서리가 내민 악숨 문틀
					w.rect(chL, uc-ww*.9, 0, uc+ww*.9, zh-.05, .006)
					w.rect(dark, uc-ww*.6, 0, uc+ww*.6, zh-.1, .01)
				case s == 0:
					// 십자 꼴 창
					w.rect(chL, uc-ww*.62, zm-ww*.62, uc+ww*.62, zm+ww*.62, .006)
					w.rect(dark, uc-ww*.16, zm-ww*.5, uc+ww*.16, zm+ww*.5, .01)
					w.rect(dark, uc-ww*.5, zm-ww*.16, uc+ww*.5, zm+ww*.16, .01)
				case s == 1:
					// 아치 창: 받침이 내민 악숨 창틀
					w.rect(chL, uc-ww*.6, zm-ww*.7, uc+ww*.6, zm+ww*.75, .006)
					w.arch(dark, uc, zm-ww*.55, zm+ww*.6, ww*.75, .01, archRoundC60)
					w.rect(chL, uc-ww*.5, zm+ww*.1, uc+ww*.5, zm+ww*.2, .013)
				default:
					w.rect(chL, uc-ww*.55, zm-ww*.55, uc+ww*.55, zm+ww*.55, .006)
					w.rect(dark, uc-ww*.36, zm-ww*.36, uc+ww*.36, zm+ww*.36, .01)
				}
			}
		}
		m.SetMat(om)
	}
	wall(wallYC60(m, cx0, cy1, z0), cx1-cx0, 5, .16, 2)
	wall(wallXC60(m, cx1, cy0, z0), cy1-cy0, 3, .16, 1)
	// 뒤쪽 두 면은 격자 없이 띠만
	m.Box(cx0-pd, cy0-pd, z1-.06, cx1+pd, cy1+pd, z1, chL, chL)
	// 지붕: 내민 처마 돌과 살짝 기운 두 면
	m.Begin(3)
	m.Box(cx0-.07, cy0-.07, z1, cx1+.07, cy1+.07, z1+.05, chL, chL)
	gableC60(m, true, cx0-.03, cy0-.03, cx1+.03, cy1+.03, z1+.05, .09, 0, MatPlaster, ch.Scale(1.06), chL)
	// 정문 앞 층계
	m.SetMat(MatRock)
	m.Box(cx1+.14, 2.42, zf, cx1+.3, 2.68, zf+.05, ch.Scale(.92), chL)
	// 전례용 양산(문 옆)
	m.SetMat(MatCloth)
	ux, uy := cx1+.36, 2.95
	m.Rod(v3(ux, uy, zf), v3(ux, uy, .5), .01, .01, 4, hexc(0x5a4028))
	m.Lathe(ux, uy, .46, .09, [][2]float64{{0, .13}, {.6, .09}, {1, 0}}, 10, pc, false)
	m.Lathe(ux, uy, .44, .02, [][2]float64{{0, .13}, {1, .13}}, 10, hexc(0xd8b040), false)
}

// ---- 말리: 상코레 ----

// maliansWonderC60: 상코레 모스크·마드라사(팀북투, 14~15세기 창건, 1578~1582년 재건).
// 진흙 벽돌(방코)로 쌓은 뿔대 꼴 첨탑(약 15m)에 줄줄이 박은 야자나무 장대(토론), 버팀기둥마다 뾰족 마루를 올린 담,
// 평지붕 예배당(동쪽)과 회랑이 둘러싼 안뜰, 키블라 벽의 원뿔 미흐라브 탑. 평면은 줄여서 정리했다.
func maliansWonderC60(m *Mesh, civ *CivData, pc RGB) {
	mud, mudL := hexc(0xcaa478), hexc(0xdcb98e)
	wood := hexc(0x4a3422)
	dark := hexc(0x2a1c12)
	const zb = .05
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, zb, hexc(0xd2bc90), hexc(0xdcc89e))

	const x0, x1, y0, y1 = .55, 4.45, .55, 4.45
	const wh = .74
	// 토론: 면에서 수직으로 내민 장대 줄
	toron := func(cx, cy, hw, z float64, n int, ln float64) {
		for _, d := range [][2]float64{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
			for i := 0; i < n; i++ {
				t := (float64(i)+.5)/float64(n)*2 - 1
				bx := cx + d[0]*hw - d[1]*t*hw*.8
				by := cy + d[1]*hw + d[0]*t*hw*.8
				m.Rod(v3(bx-d[0]*.03, by-d[1]*.03, z), v3(bx+d[0]*ln, by+d[1]*ln, z+.015), .016, .013, 4, wood)
			}
		}
	}

	// 담과 지붕 덩이
	m.Begin(1)
	m.SetMat(MatMud)
	const hy = 1.95                                 // 예배당(동쪽, -y) 앞줄
	m.Box(x0, y0, zb, x1, hy, wh+.06, mud, mudL)    // 예배당
	m.Box(x0, hy, zb, x0+.7, y1, wh, mud, mudL)     // 북 회랑
	m.Box(x0+.7, y1-.55, zb, x1, y1, wh, mud, mudL) // 서 회랑
	m.Box(x1-.5, hy, zb, x1, y1-.55, wh, mud, mudL) // 남 회랑
	// 지붕 난간(얕은 턱)
	for _, s := range [][4]float64{{x0, y1 - .05, x1, y1}, {x1 - .05, y0, x1, y1}, {x0, y0, x0 + .05, y1}, {x0, y0, x1, y0 + .05}} {
		m.Box(s[0], s[1], wh, s[2], s[3], wh+.1, mud, mudL)
	}
	// 안뜰 바닥
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(x0+.7, hy, zb, x1-.5, y1-.55, zb+.006, hexc(0xd8c296), hexc(0xe2cea4))

	// 담의 버팀기둥과 뾰족 마루
	m.Begin(2)
	m.SetMat(MatMud)
	pier := func(x, y, hw, top float64) {
		frustum4C60(m, x, y, zb, top-.16, hw, hw*.8, mud.Scale(.96), mudL)
		frustum4C60(m, x, y, top-.16, top, hw*.8, hw*.3, mudL, mudL)
	}
	for i := 0; i <= 9; i++ {
		t := x0 + (x1-x0)*float64(i)/9
		big := i == 0 || i == 9
		hw, top := ternF(big, .1, .065), ternF(big, 1.12, .98)
		pier(t, y1+.02, hw, top)
		pier(x1+.02, t, hw, top)
		if i%3 == 0 {
			pier(t, y0-.02, hw, top)
			pier(x0-.02, t, hw, top)
		}
	}
	// 문: 벽기둥 사이의 높은 문틀(서쪽·남쪽)
	gate := func(w wallC60) {
		w.box(mud, mudL, -.28, 0, .28, 1.0, 0, .07)
		pa, pb := w.p(-.22, 0, .1), w.p(.22, 0, .1)
		pier(pa.X, pa.Y, .06, 1.24)
		pier(pb.X, pb.Y, .06, 1.24)
		om := m.SetMat(MatFlat)
		w.rect(dark, -.11, 0, .11, .5, .075)
		w.rect(wood, -.09, 0, .09, .46, .08)
		for k := 0; k < 3; k++ {
			w.rect(dark, -.12+float64(k)*.1, .68, -.08+float64(k)*.1, .8, .075)
		}
		m.SetMat(om)
	}
	gate(wallYC60(m, 1.85, y1, zb))
	gate(wallXC60(m, x1, 1.25, zb))
	// 지붕 물받이(나무 홈통)와 벽의 작은 창
	m.SetMat(MatPlank)
	for i := 0; i < 4; i++ {
		y := y0 + .45 + float64(i)*.38
		m.Rod(v3(x1-.02, y, wh-.03), v3(x1+.16, y, wh-.07), .014, .012, 4, wood)
	}
	m.SetMat(MatFlat)
	wy := wallYC60(m, x0, y1, zb)
	for _, u := range []float64{.24, .66, 2.4, 2.84, 3.26, 3.68} {
		wy.rect(dark, u-.025, .38, u+.025, .5, .004)
	}
	wx := wallXC60(m, x1, y0, zb)
	for _, u := range []float64{.24, 1.52, 1.95, 2.38, 2.81, 3.24, 3.67} {
		wx.rect(dark, u-.025, .38, u+.025, .5, .004)
	}
	// 안뜰 쪽 회랑·예배당의 기둥 사이
	wc := wallYC60(m, x0+.7, hy, zb)
	for i := 0; i < 8; i++ {
		wc.arch(dark, .2+float64(i)*.36, .02, .56, .2, .004, archRoundC60)
	}
	wn := wallXC60(m, x0+.7, hy, zb)
	for i := 0; i < 5; i++ {
		wn.arch(dark, .22+float64(i)*.36, .02, .5, .2, .004, archRoundC60)
	}
	// 지붕의 빛구멍 뚜껑(구운 흙 단지)
	m.SetMat(MatMud)
	for i := 0; i < 9; i++ {
		for j := 0; j < 2; j++ {
			m.Sphere(x0+.4+float64(i)*.42, y0+.45+float64(j)*.55, wh+.07, .035, 5, hexc(0x9a6a48))
		}
	}

	// 뿔대 첨탑(남쪽, 안뜰에 붙어 선다)
	m.Begin(3)
	const mx, my = 3.5, 2.95
	m.SetMat(MatMud)
	lv := [][2]float64{{zb, .64}, {.95, .52}, {1.75, .37}, {2.4, .24}, {2.8, .15}}
	for k := 0; k+1 < len(lv); k++ {
		frustum4C60(m, mx, my, lv[k][0], lv[k+1][0], lv[k][1], lv[k+1][1], mud.Scale(1-.02*float64(k)), mudL)
	}
	frustum4C60(m, mx, my, 2.8, 2.86, .19, .19, mudL, mudL)
	frustum4C60(m, mx, my, 2.86, 3.1, .12, .03, mud, mudL)
	hwAt := func(z float64) float64 {
		for k := 0; k+1 < len(lv); k++ {
			if z <= lv[k+1][0] {
				t := (z - lv[k][0]) / (lv[k+1][0] - lv[k][0])
				return lv[k][1] + (lv[k+1][1]-lv[k][1])*t
			}
		}
		return lv[len(lv)-1][1]
	}
	m.SetMat(MatPlank)
	for k, z := range []float64{.82, 1.1, 1.38, 1.66, 1.94, 2.22, 2.5} {
		n := []int{5, 5, 4, 4, 3, 3, 2}[k]
		toron(mx, my, hwAt(z), z, n, .22)
	}
	m.SetMat(MatFlat)
	wm := wallXC60(m, mx+hwAt(.3), my, zb)
	wm.rect(dark, -.07, 0, .07, .4, .012)
	// 미흐라브 탑(키블라 벽 바깥, 동쪽): 낮은 원뿔 탑과 토론
	m.SetMat(MatMud)
	const qx, qy = 2.4, .5
	lq := [][2]float64{{zb, .3}, {.9, .22}, {1.45, .1}}
	for k := 0; k+1 < len(lq); k++ {
		frustum4C60(m, qx, qy, lq[k][0], lq[k+1][0], lq[k][1], lq[k+1][1], mud, mudL)
	}
	frustum4C60(m, qx, qy, 1.45, 1.62, .07, .02, mudL, mudL)
	m.SetMat(MatPlank)
	toron(qx, qy, .25, .95, 2, .16)
	toron(qx, qy, .17, 1.22, 2, .16)
	// 안뜰의 물 항아리와 깃발
	m.SetMat(MatMud)
	m.Lathe(2.0, 3.0, zb, .16, [][2]float64{{0, .04}, {.5, .08}, {.85, .05}, {1, .06}}, 8, hexc(0x9a6a48), true)
	m.Lathe(2.2, 3.15, zb, .13, [][2]float64{{0, .035}, {.5, .065}, {.85, .04}, {1, .05}}, 8, hexc(0x8a5a3c), true)
	m.Flag(x1-.03, y1-.03, 1.12, .55, pc)
}
