package main

import "math"

// 6.0.0 대기념물 세밀화 — D 묶음(동아시아 11종).
// 천단 기년전, 도다이지 대불전, 황룡사 구층목탑(조선·신라), 정림사지 오층석탑, 장군총,
// 인산 탑림, 불궁사 석가탑, 청두 무후사, 업성 동작대, 오나라 누각.
// 탑이 많으므로 평면(네모·팔각·육각), 층수, 처마 간격, 기단, 색으로 서로 갈리게 한다.

func init() {
	wonderFine60["zhongyuan"] = templeHeavenD60
	wonderFine60["nihon"] = daibutsudenD60
	wonderFine60["haedong"] = hwangnyongKoreansD60
	wonderFine60["silla"] = hwangnyongSillaD60
	wonderFine60["baekje"] = jeongnimsaD60
	wonderFine60["goguryeo"] = janggunchongD60
	wonderFine60["jurchen_jin"] = yinshanD60
	wonderFine60["khitan_liao"] = fogongD60
	wonderFine60["shuhan"] = wuhouD60
	wonderFine60["caowei"] = tongqueD60
	wonderFine60["dongwu"] = wuTowerD60
}

// ---- 공용 도우미 ----

// ngonD60: 정n각형 꼭짓점(중심에서 변까지 거리 a, 첫 꼭짓점 각 rot). 네모는 rot=π/4, 축을 보는 팔각은 π/8.
func ngonD60(cx, cy, a float64, n int, rot float64) [][2]float64 {
	r := a / math.Cos(math.Pi/float64(n))
	pts := make([][2]float64, n)
	for k := range pts {
		ang := rot + 2*math.Pi*float64(k)/float64(n)
		pts[k] = [2]float64{cx + r*math.Cos(ang), cy + r*math.Sin(ang)}
	}
	return pts
}

// rectD60: 네모 꼭짓점(ngonD60과 같은 차례: +x+y 모서리부터 반시계)
func rectD60(x0, y0, x1, y1 float64) [][2]float64 {
	return [][2]float64{{x1, y1}, {x0, y1}, {x0, y0}, {x1, y0}}
}

// sideD60: 다각형 몸체의 한 변. 변을 따라 u(0~1), 높이 z, 바깥으로 off만큼 띄워 장식 면을 붙인다.
type sideD60 struct {
	a, b [2]float64
	nx   float64
	ny   float64
}

func sidesD60(pts [][2]float64) []sideD60 {
	var cx, cy float64
	for _, p := range pts {
		cx += p[0]
		cy += p[1]
	}
	cx /= float64(len(pts))
	cy /= float64(len(pts))
	out := make([]sideD60, len(pts))
	for k := range pts {
		a, b := pts[k], pts[(k+1)%len(pts)]
		dx, dy := b[0]-a[0], b[1]-a[1]
		l := math.Hypot(dx, dy)
		nx, ny := dy/l, -dx/l
		if nx*((a[0]+b[0])/2-cx)+ny*((a[1]+b[1])/2-cy) < 0 {
			nx, ny = -nx, -ny
		}
		out[k] = sideD60{a, b, nx, ny}
	}
	return out
}

// vis: 화면 쪽을 보는 변인가(앞 +x, +y)
func (s sideD60) vis() bool   { return s.nx+s.ny > -0.2 }
func (s sideD60) l() float64  { return math.Hypot(s.b[0]-s.a[0], s.b[1]-s.a[1]) }
func (s sideD60) mid() V3     { return s.p(.5, 0, 0) }
func (s sideD60) out() V3     { return v3(s.nx, s.ny, 0) }
func (s sideD60) along() V3   { return v3(s.b[0]-s.a[0], s.b[1]-s.a[1], 0).Norm() }
func (s sideD60) front() bool { return s.ny > .7 } // 정면(+y)

func (s sideD60) p(u, z, off float64) V3 {
	return v3(s.a[0]+(s.b[0]-s.a[0])*u+s.nx*off, s.a[1]+(s.b[1]-s.a[1])*u+s.ny*off, z)
}

func (s sideD60) quad(m *Mesh, c RGB, u0, z0, u1, z1, off float64) {
	m.Face(c, s.p(u0, z0, off), s.p(u1, z0, off), s.p(u1, z1, off), s.p(u0, z1, off))
}

// post: 변 위 u 자리에 폭 w(길이 단위)인 세로 띠
func (s sideD60) post(m *Mesh, c RGB, u, z0, z1, w, off float64) {
	du := w / 2 / s.l()
	s.quad(m, c, u-du, z0, u+du, z1, off)
}

// prismD60: 다각기둥(밑 pts, z0~z1). 옆면과 윗면.
func prismD60(m *Mesh, pts [][2]float64, z0, z1 float64, side, top RGB) {
	defer m.primBegin().primEnd()
	n := len(pts)
	cap := make([]V3, n)
	for k := range pts {
		a, b := pts[k], pts[(k+1)%n]
		m.Face(side, v3(a[0], a[1], z0), v3(b[0], b[1], z0), v3(b[0], b[1], z1), v3(a[0], a[1], z1))
		cap[k] = v3(a[0], a[1], z1)
	}
	m.Face(top, cap...)
}

// taperD60: 밑(p0, z0)과 위(p1, z1)가 다른 다각뿔대(공포대·기단 경사면). 윗면을 덮는다.
func taperD60(m *Mesh, p0, p1 [][2]float64, z0, z1 float64, side, top RGB) {
	defer m.primBegin().primEnd()
	n := len(p0)
	cap := make([]V3, n)
	for k := range p0 {
		j := (k + 1) % n
		m.Face(side, v3(p0[k][0], p0[k][1], z0), v3(p0[j][0], p0[j][1], z0), v3(p1[j][0], p1[j][1], z1), v3(p1[k][0], p1[k][1], z1))
		cap[k] = v3(p1[k][0], p1[k][1], z1)
	}
	m.Face(top, cap...)
}

// roofD60: 바깥 테(처마 끝)에서 안쪽 테(윗층 벽선·용마루)로 올라가는 기와 지붕면.
// 바깥·안쪽 꼭짓점 수가 같으면 네모·팔각 탑 처마, 우진각(안쪽 테가 용마루 선), 모임지붕(안쪽 테가 한 점)을 모두 그린다.
type roofD60 struct {
	sag   float64 // 지붕면 오목함(0 곧음)
	lift  float64 // 모서리 처마 들림
	liftL float64 // 들림이 퍼지는 길이(0이면 변의 절반)
	liftP float64 // 들림 곡선 지수
	flare float64 // 모서리가 평면에서 밖으로 뻗는 양
	seg   float64 // 처마를 나누는 길이
	nv    int
	roof  RGB
	eave  RGB     // 처마 끝 띠
	ridge RGB     // 추녀마루
	eaveT float64 // 처마 두께
	hipH  float64 // 추녀마루 굵기(0이면 없음)
	mat   Mat
}

func (r *roofD60) draw(m *Mesh, outer, inner [][2]float64, z0, rise float64) {
	defer m.primBegin().primEnd()
	n := len(outer)
	var ox, oy float64
	for _, p := range outer {
		ox += p[0]
		oy += p[1]
	}
	ox /= float64(n)
	oy /= float64(n)
	nv := r.nv
	if nv == 0 {
		nv = ternI(r.sag > 0, 3, 1)
	}
	lp := r.liftP
	if lp == 0 {
		lp = 2
	}
	seg := r.seg
	if seg == 0 {
		seg = .3
	}
	pt := func(k int, u, v float64) V3 {
		k1 := (k + 1) % n
		ax := outer[k][0] + (outer[k1][0]-outer[k][0])*u
		ay := outer[k][1] + (outer[k1][1]-outer[k][1])*u
		bx := inner[k][0] + (inner[k1][0]-inner[k][0])*u
		by := inner[k][1] + (inner[k1][1]-inner[k][1])*u
		x, y := ax+(bx-ax)*v, ay+(by-ay)*v
		z := z0 + rise*((1-r.sag)*v+r.sag*v*v)
		if r.lift != 0 || r.flare != 0 {
			L := math.Hypot(outer[k1][0]-outer[k][0], outer[k1][1]-outer[k][1])
			ll := L / 2
			if r.liftL > 0 && r.liftL < ll {
				ll = r.liftL
			}
			w := math.Pow(clamp01(1-math.Min(u, 1-u)*L/ll), lp) * (1 - v) * (1 - v)
			z += r.lift * w
			if r.flare != 0 {
				dx, dy := x-ox, y-oy
				if d := math.Hypot(dx, dy); d > 1e-6 {
					x += dx / d * r.flare * w
					y += dy / d * r.flare * w
				}
			}
		}
		return v3(x, y, z)
	}
	old := m.SetMat(MatTile)
	if r.mat != 0 {
		m.SetMat(r.mat)
	}
	defer m.SetMat(old)
	t := r.eaveT
	if t == 0 {
		t = .03
	}
	nus := make([]int, n)
	for k := 0; k < n; k++ {
		k1 := (k + 1) % n
		L := math.Hypot(outer[k1][0]-outer[k][0], outer[k1][1]-outer[k][1])
		nu := 1
		if r.lift != 0 {
			nu = min(12, max(4, int(math.Round(L/seg))))
			if nu%2 == 1 {
				nu++
			}
		}
		nus[k] = nu
		so := m.smoothBeginN(16)
		for i := 0; i < nu; i++ {
			for j := 0; j < nv; j++ {
				u0, u1 := float64(i)/float64(nu), float64(i+1)/float64(nu)
				v0, v1 := float64(j)/float64(nv), float64(j+1)/float64(nv)
				q00, q10, q11, q01 := pt(k, u0, v0), pt(k, u1, v0), pt(k, u1, v1), pt(k, u0, v1)
				if q11.Sub(q01).Len() < 1e-6 {
					m.Face(r.roof, q00, q10, q11)
				} else {
					m.Face(r.roof, q00, q10, q11, q01)
				}
			}
		}
		m.SmoothEnd(so)
	}
	// 처마 끝 두께(서까래 마구리 띠)
	m.SetMat(MatPlank)
	for k := 0; k < n; k++ {
		for i := 0; i < nus[k]; i++ {
			a, b := pt(k, float64(i)/float64(nus[k]), 0), pt(k, float64(i+1)/float64(nus[k]), 0)
			m.Face(r.eave, a, b, b.Add(v3(0, 0, -t)), a.Add(v3(0, 0, -t)))
		}
	}
	// 추녀마루
	if r.hipH > 0 {
		m.SetMat(MatTile)
		for k := 0; k < n; k++ {
			var hp []V3
			for j := 0; j <= nv; j++ {
				hp = append(hp, pt(k, 0, float64(j)/float64(nv)))
			}
			ridgeBeam(m, hp, r.hipH, r.hipH*.9, r.ridge.Scale(.85), r.ridge)
		}
	}
}

// railD60: 다각형 둘레 난간(동자기둥 per개 + 난간대·하방). 화면 쪽 변만 촘촘히, 뒤쪽은 난간대만.
func railD60(m *Mesh, pts [][2]float64, z, h float64, per int, c RGB) {
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	for _, s := range sidesD60(pts) {
		s.quad(m, c, 0, z+h*.82, 1, z+h, 0)
		if !s.vis() {
			continue
		}
		s.quad(m, c, 0, z+h*.3, 1, z+h*.42, 0)
		w := h * .16
		for i := 0; i <= per; i++ {
			s.post(m, c, float64(i)/float64(per), z, z+h, w, .001)
		}
	}
}

// bracketD60: 공포대(아래 a0에서 위 a1로 벌어지는 띠)와 그 위 화면 쪽에 붙인 두공 덩이(per개씩, 두 색 번갈아)
func bracketD60(m *Mesh, p0, p1 [][2]float64, z0, z1 float64, per int, base, c1, c2 RGB) {
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	taperD60(m, p0, p1, z0, z1, base, base)
	m.SetMat(MatFlat)
	s0, s1 := sidesD60(p0), sidesD60(p1)
	for k := range s0 {
		if !s0[k].vis() {
			continue
		}
		for i := 0; i < per; i++ {
			u := (float64(i) + .5) / float64(per)
			du := .28 / float64(per)
			c := ternRGB(i%2 == 0, c1, c2)
			m.Face(c, s0[k].p(u-du*.6, z0, .004), s0[k].p(u+du*.6, z0, .004), s1[k].p(u+du, z1, .004), s1[k].p(u-du, z1, .004))
		}
	}
}

// finialD60: 탑 꼭대기 상륜(노반·복발·앙화·보륜 rings겹·보개·보주). 꼭대기 높이를 돌려준다.
func finialD60(m *Mesh, cx, cy, z, h, r float64, rings int, c, jewel RGB) float64 {
	old := m.SetMat(MatMetal)
	defer m.SetMat(old)
	m.Box(cx-r*1.3, cy-r*1.3, z, cx+r*1.3, cy+r*1.3, z+h*.07, c.Scale(.85), c) // 노반
	m.Lathe(cx, cy, z+h*.07, h*.1, [][2]float64{{0, r * 1.1}, {.5, r * 1.05}, {1, r * .5}}, 10, c, true)
	m.Lathe(cx, cy, z+h*.17, h*.05, [][2]float64{{0, r * .5}, {1, r * 1.15}}, 10, c.Scale(1.05), true) // 앙화
	m.Rod(v3(cx, cy, z+h*.2), v3(cx, cy, z+h), r*.22, r*.1, 5, c.Scale(.8))
	for k := 0; k < rings; k++ {
		t := float64(k) / float64(max(1, rings-1))
		zz := z + h*(.27+.43*t)
		rr := r * (1.05 - .5*t)
		m.Lathe(cx, cy, zz, h*.022, [][2]float64{{0, rr * .7}, {.5, rr}, {1, rr * .7}}, 10, c, true)
	}
	m.Lathe(cx, cy, z+h*.75, h*.05, [][2]float64{{0, r * .2}, {.3, r * .75}, {1, r * .15}}, 10, c.Scale(1.05), true) // 보개
	m.Sphere(cx, cy, z+h*.88, r*.4, 8, jewel)
	m.Sphere(cx, cy, z+h*.97, r*.24, 6, jewel)
	return z + h
}

// arcQuadD60: 원통 벽(반지름 r) 위 각 a0~a1, 높이 z0~z1에 붙이는 장식 면
func arcQuadD60(m *Mesh, c RGB, cx, cy, r, a0, a1, z0, z1 float64) {
	p := func(a, z float64) V3 { return v3(cx+r*math.Cos(a), cy+r*math.Sin(a), z) }
	m.Face(c, p(a0, z0), p(a1, z0), p(a1, z1), p(a0, z1))
}

// visAngD60: 원통에서 화면 쪽을 보는 각인가
func visAngD60(a float64) bool { return math.Cos(a)+math.Sin(a) > -.25 }

// stairD60: (ax, ay)에서 방향 (dx, dy)로 내려가는 계단. 꼭대기 높이 z1, 바닥 z0, 길이 run, 폭 w, 단 수 n.
func stairD60(m *Mesh, ax, ay, dx, dy, z0, z1, run, w float64, n int, c RGB) {
	px, py := -dy, dx
	for i := 0; i < n; i++ {
		f0, f1 := float64(i)/float64(n), float64(i+1)/float64(n)
		zt := z1 - (z1-z0)*float64(i+1)/float64(n+1)
		x0, y0 := ax+dx*run*f0-px*w/2, ay+dy*run*f0-py*w/2
		x1, y1 := ax+dx*run*f1+px*w/2, ay+dy*run*f1+py*w/2
		m.Box(math.Min(x0, x1), math.Min(y0, y1), z0, math.Max(x0, x1), math.Max(y0, y1), zt, c.Scale(.93), c.Scale(1.04))
	}
}

// stoneLanternD60: 석등(지대석·간주·화사석·옥개석)
func stoneLanternD60(m *Mesh, x, y, z, s float64, c RGB, lit bool) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	m.Prism(x, y, z, .05*s, .13*s, 8, c.Scale(.92))
	m.Lathe(x, y, z+.05*s, .28*s, [][2]float64{{0, .1 * s}, {.12, .05 * s}, {.85, .05 * s}, {1, .11 * s}}, 8, c, true)
	m.Prism(x, y, z+.33*s, .13*s, .085*s, 8, c.Scale(1.04))
	if lit {
		m.SetMat(MatFlat)
		for _, a := range []float64{math.Pi / 4, math.Pi * 3 / 4, -math.Pi / 4} {
			arcQuadD60(m, hexc(0xf8d070), x, y, .087*s, a-.3, a+.3, z+.36*s, z+.43*s)
		}
		m.SetMat(MatCut)
	}
	m.Lathe(x, y, z+.46*s, .12*s, [][2]float64{{0, .16 * s}, {.25, .12 * s}, {.8, .03 * s}, {1, .035 * s}}, 8, c.Scale(.95), true)
	m.Sphere(x, y, z+.6*s, .03*s, 6, c)
}

// ---- 중국: 천단 기년전 ----

// templeHeavenD60: 천단 기년전(祈年殿, 1420 창건·1890 중건).
// 흰 대리석 3단 원형 기단(기곡단)과 단마다 두른 난간·남쪽 어도 계단, 붉은 기둥과 금빛 살문,
// 청록 단청 띠, 위로 줄어드는 남색 유리기와 3겹 원뿔 지붕, 금빛 보정, 남쪽 처마 밑 편액.
func templeHeavenD60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.5
	marble := hexc(0xf0ece2)
	red, redD := hexc(0xa8302a), hexc(0x842620)
	blue := hexc(0x1d3c92)
	gold := hexc(0xdcb040)
	// 전돌 깐 마당
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(.08, .08, 0, 4.92, 4.92, .03, hexc(0x9c9a94), hexc(0xa8a6a0))
	// 3단 원형 기단
	m.SetMat(MatMarble)
	R := []float64{2.2, 1.95, 1.7}
	const th = .15
	zt := .03
	axes := [][2]float64{{0, 1}, {1, 0}, {-1, 0}, {0, -1}}
	for k, r := range R {
		m.Begin(0)
		m.SetMat(MatMarble)
		m.Cylinder(cx, cy, zt, th, r, 48, marble.Scale(.95))
		// 수미좌 허리 줄
		m.Lathe(cx, cy, zt+th*.55, th*.12, [][2]float64{{0, r + .008}, {1, r + .008}}, 48, marble.Scale(.8), false)
		zt += th
		// 난간: 낮은 판(난간 청판)과 망주
		m.Begin(1)
		const N = 44
		rr := r - .04
		gap := .3 / rr // 계단 자리
		for i := 0; i < N; i++ {
			a0, a1 := 2*math.Pi*float64(i)/N, 2*math.Pi*float64(i+1)/N
			am := (a0 + a1) / 2
			skip := false
			for _, ax := range axes {
				d := math.Atan2(ax[1], ax[0]) - am
				d = math.Mod(d+3*math.Pi, 2*math.Pi) - math.Pi
				if math.Abs(d) < gap {
					skip = true
				}
			}
			if skip {
				continue
			}
			p := func(a, rad, z float64) V3 { return v3(cx+rad*math.Cos(a), cy+rad*math.Sin(a), z) }
			m.Face(marble.Scale(.9), p(a0, rr, zt), p(a1, rr, zt), p(a1, rr, zt+.085), p(a0, rr, zt+.085))
			m.Face(marble, p(a0, rr, zt+.085), p(a1, rr, zt+.085), p(a1, rr-.022, zt+.085), p(a0, rr-.022, zt+.085))
			if !visAngD60(am) {
				m.Face(marble.Scale(.86), p(a0, rr-.022, zt), p(a1, rr-.022, zt), p(a1, rr-.022, zt+.085), p(a0, rr-.022, zt+.085))
			}
			q := p(a0, rr-.011, zt)
			m.Box(q.X-.018, q.Y-.018, zt, q.X+.018, q.Y+.018, zt+.125, marble.Scale(.93), marble)
		}
		// 계단(앞 두 방향은 온전히, 뒤는 윗부분만 보인다)
		m.SetMat(MatMarble)
		for ai, ax := range axes {
			sx, sy := cx+ax[0]*(r-.06), cy+ax[1]*(r-.06)
			w := ternF(ai == 0, .5, .4)
			stairD60(m, sx, sy, ax[0], ax[1], zt-th, zt, .24, w, 5, marble)
			// 계단 소맷돌
			px, py := -ax[1], ax[0]
			for _, sd := range []float64{-1, 1} {
				a := v3(sx+px*sd*(w/2+.02), sy+py*sd*(w/2+.02), zt+.07)
				b := v3(sx+ax[0]*.24+px*sd*(w/2+.02), sy+ax[1]*.24+py*sd*(w/2+.02), zt-th+.07)
				o := v3(px*sd*.018, py*sd*.018, 0)
				dn := v3(0, 0, -.11)
				m.Face(marble.Scale(.9), a.Add(o), b.Add(o), b.Add(o).Add(dn), a.Add(o).Add(dn))
				m.Face(marble.Scale(.9), a.Sub(o), b.Sub(o), b.Sub(o).Add(dn), a.Sub(o).Add(dn))
				m.Face(marble, a.Add(o), b.Add(o), b.Sub(o), a.Sub(o))
			}
			if ai == 0 {
				// 남쪽 어도: 가운데 조각 경사 판(단폐석)
				a := v3(sx, sy+.005, zt+.004)
				b := v3(sx, sy+.24, zt-th+.02)
				m.SetMat(MatCut)
				m.Face(hexc(0xcfc8b8), a.Add(v3(-.07, 0, 0)), a.Add(v3(.07, 0, 0)), b.Add(v3(.07, 0, 0)), b.Add(v3(-.07, 0, 0)))
				m.SetMat(MatMarble)
			}
		}
		_ = k
	}
	// 전각 몸: 낮은 돌 받침, 붉은 벽과 기둥 열둘, 금빛 살문
	m.Begin(2)
	m.SetMat(MatMarble)
	m.Cylinder(cx, cy, zt, .035, 1.08, 36, marble.Scale(.92))
	zb := zt + .035
	const rb = .95
	zc := zb + .66 // 기둥 머리
	m.SetMat(MatPlaster)
	m.Cylinder(cx, cy, zb, zc-zb, rb, 36, redD)
	m.SetMat(MatFlat)
	lat := hexc(0xc89a50)
	for i := 0; i < 36; i++ {
		a0, a1 := 2*math.Pi*float64(i)/36, 2*math.Pi*float64(i+1)/36
		if !visAngD60((a0 + a1) / 2) {
			continue
		}
		bay := i / 3
		door := bay%3 == 0 // 네 방위의 문
		e := .012
		zs := zb + ternF(door, .03, .2)
		if !door {
			arcQuadD60(m, hexc(0x8e8a84), cx, cy, rb+.005, a0, a1, zb, zb+.17) // 창 아래 전돌 벽
		}
		arcQuadD60(m, red, cx, cy, rb+.006, a0+e, a1-e, zs, zc-.03)
		arcQuadD60(m, lat, cx, cy, rb+.008, a0+e*2.2, a1-e*2.2, zs+ternF(door, .2, .03), zc-.06)
		// 살 줄
		am := (a0 + a1) / 2
		arcQuadD60(m, red, cx, cy, rb+.01, am-.006, am+.006, zs+.03, zc-.06)
		for _, zz := range []float64{.34, .48} {
			arcQuadD60(m, red, cx, cy, rb+.01, a0+e*2.2, a1-e*2.2, zb+zz, zb+zz+.012)
		}
		if door {
			arcQuadD60(m, gold, cx, cy, rb+.01, am-.02, am+.02, zs+.08, zs+.12) // 군판 금 장식
		}
	}
	m.SetMat(MatPlank)
	for i := 0; i < 12; i++ {
		a := 2 * math.Pi * (float64(i) + .0) / 12
		x, y := cx+(rb+.012)*math.Cos(a), cy+(rb+.012)*math.Sin(a)
		m.Rod(v3(x, y, zb), v3(x, y, zc), .04, .036, 6, red)
		m.SetMat(MatMarble)
		m.Cylinder(x, y, zb, .02, .055, 6, marble)
		m.SetMat(MatPlank)
	}
	// 세 겹 처마: 아래에서부터 [벽 반지름, 처마 반지름, 지붕 윗 반지름]
	tiers := [][3]float64{{rb, 1.34, .84}, {.78, 1.08, .64}, {.58, .84, .07}}
	z := zc
	bl, gr := hexc(0x2a5a9a), hexc(0x2f8060)
	zTab := 0.
	for ti, t := range tiers {
		// Roof courses run from bottom to top. The all-blue roof is later.
		tile := blue
		if civ.heritageYear >= 1368 && civ.heritageYear <= 1644 {
			tile = [3]RGB{gr, hexc(0xe1ad33), blue}[ti]
		}
		m.Begin(3 + ti)
		rw, re, rt := t[0], t[1], t[2]
		if ti > 0 {
			// 아래 지붕 꼭대기의 유리 테(위척)와 윗층 벽
			m.SetMat(MatTile)
			m.Lathe(cx, cy, z-.02, .07, [][2]float64{{0, rw + .09}, {.7, rw + .06}, {1, rw + .02}}, 32, blue.Scale(.8), false)
			m.SetMat(MatMetal)
			m.Lathe(cx, cy, z+.035, .012, [][2]float64{{0, rw + .05}, {1, rw + .045}}, 32, gold, false)
			z += .04
		}
		zTab = z - .01
		// 액방: 청·록이 번갈아 드는 단청 띠와 금 줄
		m.SetMat(MatFlat)
		hb := ternF(ti == 0, .1, .17)
		m.Cylinder(cx, cy, z, hb, rw+.015, 36, bl.Scale(.8))
		for i := 0; i < 36; i++ {
			a0, a1 := 2*math.Pi*float64(i)/36, 2*math.Pi*float64(i+1)/36
			if !visAngD60((a0 + a1) / 2) {
				continue
			}
			arcQuadD60(m, ternRGB(i%2 == 0, bl, gr), cx, cy, rw+.021, a0+.012, a1-.012, z+.02, z+hb-.02)
			arcQuadD60(m, gold, cx, cy, rw+.024, (a0+a1)/2-.02, (a0+a1)/2+.02, z+.04, z+hb-.04)
		}
		m.Lathe(cx, cy, z+hb-.012, .012, [][2]float64{{0, rw + .025}, {1, rw + .025}}, 36, gold.Scale(.9), false)
		z += hb
		// 두공 띠: 위로 벌어지며 처마를 받친다
		hk := ternF(ti == 0, .1, .13)
		m.SetMat(MatPlank)
		m.Lathe(cx, cy, z, hk, [][2]float64{{0, rw + .015}, {1, rw + .15}}, 36, hexc(0x1f4a5a), true)
		m.SetMat(MatFlat)
		nb := 48 - ti*10
		for i := 0; i < nb; i++ {
			a := 2 * math.Pi * (float64(i) + .5) / float64(nb)
			if !visAngD60(a) {
				continue
			}
			da := 2 * math.Pi / float64(nb) * .28
			p := func(aa, rad, zz float64) V3 { return v3(cx+rad*math.Cos(aa), cy+rad*math.Sin(aa), zz) }
			m.Face(ternRGB(i%2 == 0, gr.Scale(1.15), hexc(0x4a86c0)), p(a-da, rw+.02, z+.005), p(a+da, rw+.02, z+.005), p(a+da, rw+.155, z+hk), p(a-da, rw+.155, z+hk))
		}
		z += hk
		// 남색 유리기와 지붕(처마 쪽은 눕고 위로 갈수록 선다)
		ze := z - .045
		rise := ternF(ti == 2, .62, .36)
		m.SetMat(MatFlat)
		m.Lathe(cx, cy, ze-.035, .035, [][2]float64{{0, re - .03}, {1, re}}, 40, gr.Scale(.9), false) // 처마 끝(서까래·막새)
		m.SetMat(MatMetal)
		m.Lathe(cx, cy, ze-.006, .012, [][2]float64{{0, re + .002}, {1, re + .002}}, 40, gold.Scale(.95), false)
		m.SetMat(MatTile)
		var prof [][2]float64
		if ti == 2 {
			prof = [][2]float64{{0, re}, {.08, re * .86}, {.22, re * .7}, {.42, re * .5}, {.65, re * .31}, {.85, re * .17}, {1, rt}}
		} else {
			d := re - rt
			prof = [][2]float64{{0, re}, {.1, re - d*.3}, {.3, re - d*.58}, {.6, re - d*.83}, {1, rt}}
		}
		m.Lathe(cx, cy, ze, rise, prof, 40, tile, false)
		z = ze + rise
	}
	// 금빛 보정
	m.Begin(6)
	m.SetMat(MatMetal)
	m.Lathe(cx, cy, z-.01, .32, [][2]float64{{0, .075}, {.08, .12}, {.16, .085}, {.26, .12}, {.45, .135}, {.62, .1}, {.8, .045}, {1, 0}}, 12, gold, false)
	// 편액: 남쪽 윗 처마 밑(남색 바탕, 금 테)
	m.SetMat(MatFlat)
	tz := zTab
	m.Face(gold, v3(cx-.085, cy+.76, tz), v3(cx+.085, cy+.76, tz), v3(cx+.085, cy+.71, tz+.25), v3(cx-.085, cy+.71, tz+.25))
	m.Face(hexc(0x1a2f7a), v3(cx-.065, cy+.762, tz+.02), v3(cx+.065, cy+.762, tz+.02), v3(cx+.065, cy+.716, tz+.23), v3(cx-.065, cy+.716, tz+.23))
	for i := 0; i < 3; i++ {
		zz := tz + .055 + .06*float64(i)
		m.Face(gold, v3(cx-.03, cy+.764-.012*float64(i), zz), v3(cx+.03, cy+.764-.012*float64(i), zz), v3(cx+.03, cy+.758-.012*float64(i), zz+.035), v3(cx-.03, cy+.758-.012*float64(i), zz+.035))
	}
	// 깃발(어도 양옆)
	m.Begin(7)
	m.SetMat(MatCloth)
	for _, x := range []float64{.5, 4.5} {
		m.Flag(x, 4.6, .03, .8, pc)
	}
}

// ---- 일본: 도다이지 대불전 ----

// karahafuD60: 처마 가운데를 둥글게 들어 올린 가라하후(정면 +y). (cx, y1)은 처마 끝 가운데, w 반폭, d 깊이, z 처마 높이.
func karahafuD60(m *Mesh, cx, y1, w, d, z, slope float64, roof, trim, wall RGB) {
	H := w * .5
	prof := func(u float64) float64 { // u -1..1: 가운데가 솟고 끝이 살짝 되말린다
		a := math.Min(1, math.Abs(u))
		return H * (.5 + .5*math.Cos(math.Pi*a)) * (1 - .1*a)
	}
	const nu, nv = 12, 3
	pt := func(i, j int) V3 {
		u := -1 + 2*float64(i)/nu
		v := float64(j) / nv
		return v3(cx+u*w, y1+.03-d*v, z+prof(u)*(1-.25*v)+slope*d*v)
	}
	func() {
		defer m.primBegin().primEnd()
		old := m.SetMat(MatTile)
		defer m.SetMat(old)
		for i := 0; i < nu; i++ {
			for j := 0; j < nv; j++ {
				m.Face(roof, pt(i, j), pt(i+1, j), pt(i+1, j+1), pt(i, j+1))
			}
		}
	}()
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	// 박공 벽(흰 회벽)과 관상창, 금빛 박공널
	for i := 0; i < nu; i++ {
		a, b := pt(i, 0), pt(i+1, 0)
		a.Y, b.Y = y1-.02, y1-.02
		m.Face(wall, v3(a.X, a.Y, z-.03), v3(b.X, b.Y, z-.03), b.Add(v3(0, 0, -.02)), a.Add(v3(0, 0, -.02)))
	}
	m.Face(hexc(0x4a3a2c), v3(cx-w*.36, y1-.012, z-.01), v3(cx+w*.36, y1-.012, z-.01), v3(cx+w*.36, y1-.012, z+H*.5), v3(cx-w*.36, y1-.012, z+H*.5))
	m.Face(hexc(0x161210), v3(cx-w*.26, y1-.008, z+.01), v3(cx+w*.26, y1-.008, z+.01), v3(cx+w*.26, y1-.008, z+H*.42), v3(cx-w*.26, y1-.008, z+H*.42))
	for i := 0; i < nu; i++ {
		a, b := pt(i, 0), pt(i+1, 0)
		m.Face(trim, a, b, b.Add(v3(0, 0, -.04)), a.Add(v3(0, 0, -.04)))
	}
}

// daibutsudenD60: 도다이지 대불전(1709 재건, 정면 7칸, 높이 48m).
// 높은 돌 기단, 차양칸(모코시) 지붕과 그 위 큰 우진각 지붕의 두 겹 처마, 정면 가운데 가라하후와 관상창,
// 흰 회벽과 짙은 나무 기둥·인방, 용마루 양끝의 금빛 치미(구쓰가타), 앞마당의 청동 팔각 등롱.
func daibutsudenD60(m *Mesh, civ *CivData, pc RGB) {
	stone := hexc(0xb4aea2)
	wood, woodD := hexc(0x5c4230), hexc(0x46301f)
	wall := hexc(0xf0ece2)
	tile := hexc(0x5a5d62)
	gold := hexc(0xe0b640)
	// 땅: 잔디와 참배길
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.05, .05, 0, 4.95, 4.95, .03, hexc(0x8a9460), hexc(0x8e9864))
	m.SetMat(MatCut)
	m.Box(2.1, 4.1, .03, 2.9, 4.95, .04, stone.Scale(1.05), stone.Scale(1.1))
	// 기단(두 단)과 정면 계단
	const zb = .2
	m.Box(.36, .5, .03, 4.64, 4.12, zb*.55, stone.Scale(.9), stone)
	m.Box(.44, .58, zb*.55, 4.56, 4.04, zb, stone.Scale(.95), stone.Scale(1.06))
	stairD60(m, 2.5, 4.02, 0, 1, .03, zb, .34, 1.5, 4, stone)
	stairD60(m, 4.54, 2.3, 1, 0, .03, zb, .3, .8, 4, stone)

	// 아래층: 7칸 × 7칸
	const x0, y0, x1, y1 = .8, .95, 4.2, 3.65
	const zw = 1.1 // 아래층 벽 높이
	m.Begin(1)
	m.SetMat(MatPlaster)
	m.Box(x0, y0, zb, x1, y1, zw, wall, wall)
	type fc struct {
		f      wface
		u0, u1 float64
		front  bool
	}
	for _, f := range []fc{{wface{'y', y1}, x0, x1, true}, {wface{'x', x1}, y0, y1, false}} {
		bw := (f.u1 - f.u0) / 7
		m.SetMat(MatFlat)
		for i := 0; i < 7; i++ {
			u0, u1 := f.u0+bw*float64(i)+.035, f.u0+bw*float64(i+1)-.035
			d := i - 3
			if d < 0 {
				d = -d
			}
			switch {
			case f.front && d <= 2 || !f.front && d == 0:
				// 판문(가운데 칸이 가장 높다)과 그 위 살창
				zt := zb + ternF(d == 0 && f.front, .68, .56)
				f.f.quad(m, woodD, u0, zb, u1, zt, .006)
				f.f.quad(m, hexc(0x6e3a28), u0+.03, zb+.02, u1-.03, zt-.03, .008)
				f.f.quad(m, woodD, (u0+u1)/2-.006, zb+.02, (u0+u1)/2+.006, zt-.03, .01)
				f.f.quad(m, hexc(0x8a8a62), u0+.02, zt+.04, u1-.02, zt+.16, .008)
				for k := 1; k < 6; k++ {
					u := u0 + .02 + (u1-u0-.04)*float64(k)/6
					f.f.quad(m, woodD, u-.005, zt+.04, u+.005, zt+.16, .01)
				}
			default:
				// 흰 벽 + 인방 두 줄
				f.f.quad(m, wood, u0-.035, zb+.34, u1+.035, zb+.365, .008)
			}
			f.f.quad(m, wood, u0-.035, zb+.6, u1+.035, zb+.63, .008)
		}
		// 하인방·창방
		f.f.quad(m, wood, f.u0, zb, f.u1, zb+.035, .009)
		f.f.quad(m, wood, f.u0, zw-.06, f.u1, zw, .009)
		m.SetMat(MatPlank)
		for i := 0; i <= 7; i++ {
			u := f.u0 + bw*float64(i)
			f.f.box(m, u-.034, zb, u+.034, zw, -.02, .022, wood, wood)
			m.SetMat(MatCut)
			f.f.box(m, u-.05, zb, u+.05, zb+.02, -.02, .04, stone, stone)
			m.SetMat(MatPlank)
		}
	}
	// 아래층 공포
	bracketD60(m, rectD60(x0-.01, y0-.01, x1+.01, y1+.01), rectD60(x0-.09, y0-.09, x1+.09, y1+.09), zw, zw+.09, 15, woodD, wall, wood)

	// 차양칸 지붕(모코시)
	const ins = .44
	ux0, uy0, ux1, uy1 := x0+ins, y0+ins, x1-ins, y1-ins
	lo := &roofD60{sag: .25, lift: .035, liftL: .7, liftP: 2.5, flare: .015, roof: tile, eave: hexc(0xd8d0c0), ridge: tile.Scale(.72), eaveT: .04, hipH: .035, nv: 3}
	m.Begin(2)
	const ze = zw + .06
	const o1 = .38
	lo.draw(m, rectD60(x0-o1, y0-o1, x1+o1, y1+o1), rectD60(ux0-.02, uy0-.02, ux1+.02, uy1+.02), ze, .36)
	karahafuD60(m, 2.5, y1+o1, .44, .46, ze+.01, .42, tile.Scale(1.04), gold, wall)

	// 위층 몸: 흰 벽과 기둥, 두 겹 공포
	m.Begin(3)
	const zu0, zu1 = ze + .3, ze + .95
	m.SetMat(MatPlaster)
	m.Box(ux0, uy0, zu0, ux1, uy1, zu1, wall, wall)
	for _, f := range []fc{{wface{'y', uy1}, ux0, ux1, true}, {wface{'x', ux1}, uy0, uy1, false}} {
		n := ternI(f.front, 5, 5)
		bw := (f.u1 - f.u0) / float64(n)
		m.SetMat(MatFlat)
		f.f.quad(m, wood, f.u0, zu1-.05, f.u1, zu1, .009)
		f.f.quad(m, wood, f.u0, zu0+.38, f.u1, zu0+.405, .009)
		m.SetMat(MatPlank)
		for i := 0; i <= n; i++ {
			u := f.u0 + bw*float64(i)
			f.f.box(m, u-.03, zu0, u+.03, zu1, -.02, .02, wood, wood)
		}
	}
	bracketD60(m, rectD60(ux0-.01, uy0-.01, ux1+.01, uy1+.01), rectD60(ux0-.08, uy0-.08, ux1+.08, uy1+.08), zu1, zu1+.08, 13, woodD, wall, wood)
	bracketD60(m, rectD60(ux0-.08, uy0-.08, ux1+.08, uy1+.08), rectD60(ux0-.17, uy0-.17, ux1+.17, uy1+.17), zu1+.08, zu1+.16, 13, woodD, wall, wood)

	// 큰 우진각 지붕과 용마루, 금빛 치미
	m.Begin(4)
	const o2 = .46
	zr := zu1 + .1
	const rise = 1.12
	const rl = .68 // 용마루 반 길이
	ym := (uy0 + uy1) / 2
	up := &roofD60{sag: .42, lift: .05, liftL: .8, liftP: 2.5, flare: .02, roof: tile, eave: hexc(0xd8d0c0), ridge: tile.Scale(.72), eaveT: .05, hipH: .045, nv: 5}
	up.draw(m, rectD60(ux0-o2, uy0-o2, ux1+o2, uy1+o2), [][2]float64{{2.5 + rl, ym}, {2.5 - rl, ym}, {2.5 - rl, ym}, {2.5 + rl, ym}}, zr, rise)
	m.SetMat(MatTile)
	zt := zr + rise
	m.Box(2.5-rl-.04, ym-.045, zt-.04, 2.5+rl+.04, ym+.045, zt+.09, tile.Scale(.7), tile.Scale(.85))
	m.SetMat(MatFlat)
	wface{'y', ym + .045}.quad(m, hexc(0xd8d4c8), 2.5-rl-.04, zt+.02, 2.5+rl+.04, zt+.045, .003)
	m.Begin(5)
	for _, sd := range []float64{-1, 1} {
		ridgeOrn(m, ornChiwen, v3(2.5+sd*(rl+.01), ym, zt+.08), v3(sd, 0, 0), .095, gold, gold)
	}
	// 청동 팔각 등롱(앞마당)
	m.Begin(6)
	m.SetMat(MatCut)
	m.Prism(2.5, 4.62, .04, .06, .15, 8, stone)
	m.SetMat(MatMetal)
	br := hexc(0x5c7a62)
	m.Lathe(2.5, 4.62, .1, .2, [][2]float64{{0, .09}, {.2, .045}, {.85, .045}, {1, .1}}, 8, br, true)
	m.Prism(2.5, 4.62, .3, .16, .085, 8, br.Scale(1.1))
	m.Lathe(2.5, 4.62, .46, .12, [][2]float64{{0, .15}, {.3, .1}, {1, .02}}, 8, br.Scale(.9), true)
	m.Sphere(2.5, 4.62, .6, .03, 6, gold)
	// 참배길 양옆 석등과 마당의 소나무, 향로
	stoneLanternD60(m, 1.95, 4.6, .03, .8, stone, false)
	stoneLanternD60(m, 3.05, 4.6, .03, .8, stone, false)
	pineD60(m, .5, 4.5, .03, .8, 11)
	pineD60(m, 4.52, 4.48, .03, .75, 12)
	m.SetMat(MatMetal)
	m.Lathe(2.5, 4.3, .2, .16, [][2]float64{{0, .035}, {.3, .025}, {.5, .075}, {.9, .085}, {1, .06}}, 8, hexc(0x4a4a44), true)
	// 번(깃발) 장대
	m.Begin(7)
	m.SetMat(MatCloth)
	for _, x := range []float64{.62, 4.38} {
		m.Rod(v3(x, 4.5, .03), v3(x, 4.5, 1.5), .014, .01, 4, woodD)
		m.Face(pc, v3(x, 4.51, 1.45), v3(x+.09, 4.51, 1.45), v3(x+.09, 4.51, .85), v3(x+.045, 4.51, .92), v3(x, 4.51, .85))
	}
}

// ---- 한국: 황룡사 구층목탑 ----

// hwangStyleD60: 황룡사 목탑의 두 가지 차림(신라 가람 안의 탑 / 큰 돌 기단 위 홀로 선 탑)
type hwangStyleD60 struct {
	roof, ridge, eave RGB
	col, wall, lat    RGB
	beam, beam2       RGB
	metal, jewel      RGB
	lift              float64
	chains            bool
}

// hwangTowerD60: 황룡사 구층목탑(645 완공, 1238 소실 — 추정 복원). 정면 7칸 네모 평면, 아홉 층이 위로 줄어들고
// 층마다 깊은 처마·공포·평좌 난간, 꼭대기에 높은 금동 상륜과 찰주 쇠줄. 꼭대기 높이를 돌려준다.
func hwangTowerD60(m *Mesh, cx, cy, z0, s float64, st *hwangStyleD60) float64 {
	sq := func(w float64) [][2]float64 { return ngonD60(cx, cy, w, 4, math.Pi/4) }
	rf := &roofD60{sag: .3, lift: st.lift * s, liftP: 2.2, flare: .02 * s, roof: st.roof, eave: st.eave, ridge: st.ridge, eaveT: .026 * s, hipH: .022 * s, seg: .25 * s}
	z := z0
	var topW float64
	for k := 0; k < 9; k++ {
		w := s * (.6 - .037*float64(k))
		wn := s * (.6 - .037*float64(k+1))
		h := s * ternF(k == 0, .34, .25-.004*float64(k))
		bays := 7
		if k >= 6 {
			bays = 3
		} else if k >= 3 {
			bays = 5
		}
		m.Begin(1 + k)
		m.SetMat(MatPlaster)
		prismD60(m, sq(w), z, z+h, st.wall, st.wall)
		m.SetMat(MatFlat)
		for _, sd := range sidesD60(sq(w)) {
			if !sd.vis() {
				continue
			}
			sd.quad(m, st.beam, 0, z+h*.84, 1, z+h, .006)            // 창방(단청)
			sd.quad(m, st.beam2, 0, z+h*.89, 1, z+h*.94, .008)       // 띠
			sd.quad(m, st.col.Scale(.8), 0, z, 1, z+h*.2, .004)      // 머름·하방
			sd.quad(m, st.wall, .012, z+.02*s, .988, z+h*.17, .0055) // 머름 청판
			for i := 0; i < bays; i++ {
				u0, u1 := float64(i)/float64(bays), float64(i+1)/float64(bays)
				g := .16 / float64(bays)
				if i == bays/2 {
					// 가운데 칸: 판문(1층) 또는 열린 창
					sd.quad(m, ternRGB(k == 0, hexc(0x6a3524), hexc(0x241a14)), u0+g, z+ternF(k == 0, 0, h*.22), u1-g, z+h*.8, .007)
				} else {
					// 살창
					sd.quad(m, st.lat, u0+g, z+h*.34, u1-g, z+h*.76, .007)
				}
			}
			for i := 0; i <= bays; i++ {
				sd.post(m, st.col, float64(i)/float64(bays), z, z+h*.86, .034*s, .009)
			}
		}
		z += h
		// 공포
		bracketD60(m, sq(w+.004), sq(w+.07*s), z, z+.05*s, bays*2+1, st.beam.Scale(.7), st.beam2, st.wall)
		z += .05 * s
		// 처마
		e := w + s*(.215-.004*float64(k))
		m.Begin(11 + k)
		if k < 8 {
			rise := .1 * s
			rf.draw(m, sq(e), sq(wn+.03*s), z-.03*s, rise)
			z += rise - .04*s
			// 평좌 난간
			m.Begin(11 + k)
			railD60(m, sq(wn+.085*s), z-.012*s, .075*s, ternI(k >= 5, 3, 5), st.col.Scale(.9))
		} else {
			rise := .36 * s
			rf2 := *rf
			rf2.sag, rf2.nv = .45, 4
			rf2.draw(m, sq(e), sq(.035*s), z-.03*s, rise)
			z += rise - .03*s
			topW = e
		}
	}
	// 상륜
	m.Begin(21)
	top := finialD60(m, cx, cy, z-.02*s, .78*s, .085*s, 9, st.metal, st.jewel)
	if st.chains {
		// 찰주에서 지붕 네 귀로 늘어뜨린 쇠줄
		m.SetMat(MatMetal)
		for _, c := range sq(topW * .93) {
			m.Rod(v3(cx, cy, top-.14*s), v3(c[0], c[1], z-.33*s), .006, .006, 3, st.metal.Scale(.8))
		}
	}
	return top
}

// stoneBaseD60: 장대석 기단 한 단(면석 줄눈·갑석)
func stoneBaseD60(m *Mesh, x0, y0, x1, y1, z0, z1 float64, c RGB) {
	m.SetMat(MatCut)
	m.Box(x0, y0, z0, x1, y1, z1-.025, c.Scale(.92), c)
	m.Box(x0-.025, y0-.025, z1-.025, x1+.025, y1+.025, z1, c, c.Scale(1.06)) // 갑석
	m.SetMat(MatFlat)
	n := int(math.Round((x1 - x0) / .32))
	for i := 0; i <= n; i++ {
		u := x0 + (x1-x0)*float64(i)/float64(n)
		wface{'y', y1}.quad(m, c.Scale(.78), u-.012, z0, u+.012, z1-.025, .003)
		u = y0 + (y1-y0)*float64(i)/float64(n)
		wface{'x', x1}.quad(m, c.Scale(.78), u-.012, z0, u+.012, z1-.025, .003)
	}
	m.SetMat(MatCut)
}

// hwangnyongKoreansD60: 황룡사 구층목탑 — 넓은 이중 돌 기단 위에 홀로 선 탑(추정 복원).
// 사방 돌계단과 돌난간, 청회색 기와와 뇌록 단청, 앞마당의 석등 한 쌍과 당간(깃발).
func hwangnyongKoreansD60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.5
	stone := hexc(0xc2bcae)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.05, .05, 0, 4.95, 4.95, .03, hexc(0xb4a684), hexc(0xb8aa88))
	m.SetMat(MatCut)
	m.Box(2.2, 3.9, .03, 2.8, 4.95, .038, stone, stone.Scale(1.05))
	m.Box(3.9, 2.2, .03, 4.95, 2.8, .038, stone, stone.Scale(1.05))
	// 이중 기단
	stoneBaseD60(m, .95, .95, 4.05, 4.05, .03, .17, stone)
	stoneBaseD60(m, 1.4, 1.4, 3.6, 3.6, .17, .34, stone.Scale(1.03))
	for _, d := range [][2]float64{{0, 1}, {1, 0}, {-1, 0}, {0, -1}} {
		stairD60(m, cx+d[0]*1.58, cy+d[1]*1.58, d[0], d[1], .03, .17, .22, .7, 3, stone)
		stairD60(m, cx+d[0]*1.1, cy+d[1]*1.1, d[0], d[1], .17, .34, .26, .56, 4, stone)
	}
	// 윗 기단 돌난간(계단 자리는 비운다)
	m.Begin(1)
	m.SetMat(MatFlat)
	for _, sd := range sidesD60(rectD60(1.43, 1.43, 3.57, 3.57)) {
		for _, seg := range [][2]float64{{0, .36}, {.64, 1}} {
			sd.quad(m, stone.Scale(1.05), seg[0], .34+.07, seg[1], .34+.085, 0)
			if sd.vis() {
				sd.quad(m, stone.Scale(.95), seg[0], .34+.02, seg[1], .34+.035, 0)
			}
			for i := 0; i <= 4; i++ {
				u := seg[0] + (seg[1]-seg[0])*float64(i)/4
				p := sd.p(u, .34, 0)
				m.Box(p.X-.014, p.Y-.014, .34, p.X+.014, p.Y+.014, .34+.105, stone.Scale(.92), stone)
			}
		}
	}
	st := &hwangStyleD60{
		roof: hexc(0x566270), ridge: hexc(0xdcd8cc), eave: hexc(0x4f7a5e),
		col: hexc(0x9a3a2a), wall: hexc(0xf0ece2), lat: hexc(0x4f7a5e),
		beam: hexc(0x3f7a62), beam2: hexc(0xc8442e),
		metal: hexc(0x8a7a52), jewel: hexc(0xd8b040), lift: .05, chains: true,
	}
	hwangTowerD60(m, cx, cy, .34, 1.0, st)
	// 석등 한 쌍과 당간
	m.Begin(30)
	stoneLanternD60(m, 3.25, 4.45, .03, 1.0, stone, true)
	stoneLanternD60(m, 4.45, 3.25, .03, 1.0, stone, true)
	m.SetMat(MatCut)
	for _, dx := range []float64{-.06, .06} {
		m.Box(.95+dx-.025, 4.47, .03, .95+dx+.025, 4.53, .5, stone.Scale(.9), stone) // 당간지주
	}
	m.SetMat(MatMetal)
	m.Rod(v3(.95, 4.5, .05), v3(.95, 4.5, 2.2), .02, .012, 5, hexc(0x4a4640))
	m.SetMat(MatCloth)
	m.Face(pc, v3(.95, 4.51, 2.15), v3(1.11, 4.51, 2.15), v3(1.11, 4.51, 1.45), v3(1.03, 4.51, 1.53), v3(.95, 4.51, 1.45))
}

// hwangnyongSillaD60: 신라 황룡사 — 가람 안의 구층목탑(추정 복원).
// 뒤쪽 두 변을 두른 회랑, 남쪽 중문, 검은 기와에 금빛 마루와 금동 상륜(자장의 건의로 선덕여왕이 세운 호국탑).
func hwangnyongSillaD60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.55, 2.55
	stone := hexc(0xc0bab0)
	tile := hexc(0x30333a)
	red := hexc(0xa8382a)
	gold := hexc(0xd8b040)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.05, .05, 0, 4.95, 4.95, .03, hexc(0xbcae8c), hexc(0xc0b290))
	// 회랑(뒤 두 변): 안마당 쪽이 트인 기둥 줄과 맞배 기와지붕
	cr := &roofD60{roof: tile, eave: hexc(0x7a2a1e), ridge: hexc(0xb8902e), eaveT: .025, sag: .2}
	for i := 0; i < 2; i++ {
		var x0, y0, x1, y1 float64
		if i == 0 {
			x0, y0, x1, y1 = .2, .2, 4.8, .62
		} else {
			x0, y0, x1, y1 = .2, .62, .62, 4.8
		}
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(x0-.03, y0-.03, .03, x1+.03, y1+.03, .1, stone.Scale(.9), stone)
		m.SetMat(MatPlaster)
		if i == 0 {
			m.Box(x0, y0, .1, x1, y0+.05, .5, hexc(0xece6da), hexc(0xece6da))
		} else {
			m.Box(x0, y0, .1, x0+.05, y1, .5, hexc(0xece6da), hexc(0xece6da))
		}
		m.SetMat(MatPlank)
		L := ternF(i == 0, x1-x0, y1-y0)
		n := int(math.Round(L / .38))
		for k := 0; k <= n; k++ {
			t := float64(k) / float64(n)
			x, y := x1-.03, y0+(y1-y0)*t
			if i == 0 {
				x, y = x0+(x1-x0)*t, y1-.03
			}
			m.Rod(v3(x, y, .1), v3(x, y, .5), .026, .022, 5, red)
		}
		if i == 0 {
			m.Box(x0, y1-.05, .46, x1, y1-.01, .52, hexc(0x2f5a6e), hexc(0x2f5a6e))
		} else {
			m.Box(x1-.05, y0, .46, x1-.01, y1, .52, hexc(0x2f5a6e), hexc(0x2f5a6e))
		}
		m.Begin(2)
		o := .1
		if i == 0 {
			ym := (y0 + y1) / 2
			cr.draw(m, rectD60(x0-o, y0-o, x1+o, y1+o), [][2]float64{{x1 + o, ym}, {x0 - o, ym}, {x0 - o, ym}, {x1 + o, ym}}, .5, .2)
			m.Box(x0-o, ym-.02, .69, x1+o, ym+.02, .73, gold.Scale(.8), gold.Scale(.9))
		} else {
			xm := (x0 + x1) / 2
			cr.draw(m, rectD60(x0-o, y0-o, x1+o, y1+o), [][2]float64{{xm, y1 + o}, {xm, y1 + o}, {xm, y0 - o}, {xm, y0 - o}}, .5, .2)
			m.Box(xm-.02, y0-o, .69, xm+.02, y1+o, .73, gold.Scale(.8), gold.Scale(.9))
		}
	}
	// 남쪽 중문(3칸)
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(1.9, 4.3, .03, 3.2, 4.8, .1, stone.Scale(.9), stone)
	m.SetMat(MatPlank)
	for _, x := range []float64{1.97, 2.36, 2.74, 3.13} {
		for _, y := range []float64{4.37, 4.73} {
			m.Rod(v3(x, y, .1), v3(x, y, .52), .028, .024, 5, red)
		}
	}
	m.Box(1.95, 4.35, .5, 3.15, 4.75, .56, hexc(0x2f5a6e), hexc(0x2f5a6e))
	m.SetMat(MatFlat)
	m.Face(hexc(0x7a2a1e), v3(2.4, 4.55, .1), v3(2.7, 4.55, .1), v3(2.7, 4.55, .46), v3(2.4, 4.55, .46)) // 문짝
	m.Begin(2)
	gr := &roofD60{roof: tile, eave: hexc(0x7a2a1e), ridge: hexc(0xb8902e), eaveT: .028, sag: .3, lift: .04, liftP: 2.2, hipH: .025}
	gr.draw(m, rectD60(1.75, 4.15, 3.35, 4.95), [][2]float64{{2.95, 4.55}, {2.15, 4.55}, {2.15, 4.55}, {2.95, 4.55}}, .55, .3)
	m.SetMat(MatTile)
	m.Box(2.13, 4.53, .83, 2.97, 4.57, .89, gold.Scale(.8), gold.Scale(.9))
	for _, sd := range []float64{-1, 1} {
		ridgeOrn(m, ornChiwen, v3(2.55+sd*.42, 4.55, .88), v3(sd, 0, 0), .04, gold, gold)
	}
	// 탑 기단(한 단, 사방 계단)
	m.Begin(1)
	stoneBaseD60(m, cx-.85, cy-.85, cx+.85, cy+.85, .03, .2, stone)
	for _, d := range [][2]float64{{0, 1}, {1, 0}} {
		stairD60(m, cx+d[0]*.85, cy+d[1]*.85, d[0], d[1], .03, .2, .2, .46, 3, stone)
	}
	st := &hwangStyleD60{
		roof: tile, ridge: hexc(0xc8a040), eave: hexc(0x7a2a1e),
		col: red, wall: hexc(0xece6da), lat: hexc(0x2f5a6e),
		beam: hexc(0x2f5a6e), beam2: gold,
		metal: gold, jewel: hexc(0xf0d060), lift: .035,
	}
	hwangTowerD60(m, cx, cy, .2, .86, st)
	// 석등과 깃발
	m.Begin(30)
	stoneLanternD60(m, 2.55, 3.85, .03, .85, stone, true)
	m.SetMat(MatCloth)
	m.Flag(4.6, 3.5, .03, 1.1, pc)
}

// pineD60: 소나무(굽은 줄기 + 납작한 잎 층)
func pineD60(m *Mesh, x, y, z, h float64, seed int) {
	old := m.SetMat(MatBark)
	defer m.SetMat(old)
	dx := .08 * h * math.Sin(float64(seed)*1.7)
	dy := .08 * h * math.Cos(float64(seed)*2.3)
	m.Rod(v3(x, y, z), v3(x+dx, y+dy, z+h*.6), .035*h, .022*h, 5, hexc(0x5a4030))
	m.SetMat(MatLeaf)
	for k := 0; k < 3; k++ {
		f := float64(k)
		m.Lathe(x+dx*(.8+.2*f), y+dy*(.8+.2*f), z+h*(.45+.17*f), h*.26, [][2]float64{{0, h * (.34 - .08*f)}, {.4, h * (.26 - .07*f)}, {1, .01}}, 7, hexc(0x3f6238).Scale(1+.08*f), false)
	}
}

// ---- 백제: 정림사지 오층석탑 ----

// jeongnimsaD60: 부여 정림사지 오층석탑(7세기, 높이 8.33m).
// 좁고 낮은 단층 기단, 배흘림 모서리 기둥을 세운 높은 1층 몸돌과 급히 낮아지는 2~5층 몸돌,
// 목조 공포를 본뜬 2단 받침(위는 비스듬히 깎음), 얇고 넓으며 네 귀가 살짝 들린 지붕돌, 꼭대기에는 노반만 남았다.
// 둘레는 절터 배치를 따른다: 남쪽 연못 한 쌍과 가운데 길, 석등, 뒤쪽 낮은 담.
func jeongnimsaD60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.35
	const u = .46 // 1m
	g := hexc(0xc9c5ba)
	gd := g.Scale(.76)
	sq := func(w float64) [][2]float64 { return ngonD60(cx, cy, w*u/2, 4, math.Pi/4) }
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.05, .05, 0, 4.95, 4.95, .03, hexc(0xbfb08c), hexc(0xc4b592))
	m.SetMat(MatCut)
	m.Box(2.15, 3.3, .03, 2.85, 4.95, .038, g.Scale(.95), g) // 가운데 길
	// 연못 한 쌍(돌로 두른 네모 못과 연잎)
	for i, x0 := range []float64{.45, 3.15} {
		m.SetMat(MatCut)
		m.Box(x0-.06, 3.8, .03, x0+1.46, 4.75, .07, g.Scale(.85), g.Scale(.95))
		m.SetMat(MatFlat)
		m.Face(hexc(0x3f6f84), v3(x0, 3.86, .072), v3(x0+1.4, 3.86, .072), v3(x0+1.4, 4.69, .072), v3(x0, 4.69, .072))
		for k := 0; k < 11; k++ {
			a := float64(k*7+i*3) * 1.37
			px := x0 + .14 + 1.12*(.5+.5*math.Sin(a*1.3))
			py := 3.97 + .6*(.5+.5*math.Cos(a*2.1))
			r := .05 + .02*math.Sin(a*3)
			var leaf []V3
			for j := 0; j < 6; j++ {
				leaf = append(leaf, v3(px+r*math.Cos(float64(j)*math.Pi/3), py+r*math.Sin(float64(j)*math.Pi/3), .078))
			}
			m.Face(hexc(0x5c8a4a).Scale(.9+.2*math.Sin(a)), leaf...)
			if k%3 == 0 {
				m.SetMat(MatCloth)
				m.Cone(px+.03, py+.02, .078, .06, .022, 5, hexc(0xf0b8c8))
				m.SetMat(MatFlat)
			}
		}
	}
	// 뒤 담(기와 얹은 흙담)과 소나무
	m.Begin(1)
	eaFence(m, 0, v3(.25, .25, 0), v3(4.75, .25, 0), .42, .1, hexc(0xe6dfcf), hexc(0x6a7478))
	eaFence(m, 0, v3(.25, .25, 0), v3(.25, 3.4, 0), .42, .1, hexc(0xe6dfcf), hexc(0x6a7478))
	pineD60(m, .85, .85, .03, 1.15, 1)
	pineD60(m, 4.2, .75, .03, .95, 2)
	pineD60(m, .75, 2.9, .03, .85, 3)
	pineD60(m, 1.7, .7, .03, .8, 4)
	pineD60(m, 3.3, .8, .03, 1.05, 5)
	pineD60(m, 4.6, 1.9, .03, .8, 6)
	// 뒤 담 가운데 작은 문(맞배지붕)
	m.SetMat(MatPlank)
	for _, x := range []float64{2.3, 2.7} {
		m.Rod(v3(x, .25, .03), v3(x, .25, .6), .03, .026, 5, hexc(0x8a3a2a))
	}
	m.SetMat(MatFlat)
	m.Face(hexc(0x5a3324), v3(2.32, .262, .03), v3(2.68, .262, .03), v3(2.68, .262, .52), v3(2.32, .262, .52))
	(&hanD60{tile: hexc(0x6a7478), eave: hexc(0x3a6a52), ridge: hexc(0x5a6266)}).gable(m, 2.12, .05, 2.88, .45, .58, .16, true)
	// 마당 박석
	m.SetMat(MatCut)
	for i := 0; i < 5; i++ {
		for j := 0; j < 5; j++ {
			if (i+j)%2 == 0 {
				x, y := 1.2+.55*float64(i), 1.05+.5*float64(j)
				m.Box(x, y, .03, x+.5, y+.45, .036, g.Scale(.9), hexc(0xb9ae94))
			}
		}
	}

	// 지대석과 기단
	m.Begin(2)
	m.SetMat(MatCut)
	z := .03
	prismD60(m, sq(4.5), z, z+.2*u, gd.Scale(1.1), g.Scale(.97))
	z += .2 * u
	prismD60(m, sq(3.95), z, z+.22*u, g.Scale(.9), g)
	z += .22 * u
	hb := .78 * u
	prismD60(m, sq(3.55), z, z+hb, g.Scale(.95), g)
	m.SetMat(MatFlat)
	for _, sd := range sidesD60(sq(3.55)) {
		if !sd.vis() {
			continue
		}
		for _, uu := range []float64{.045, .5, .955} { // 우주·탱주
			sd.post(m, g.Scale(1.06), uu, z, z+hb, .3*u, .004)
			sd.post(m, gd, uu-.045, z, z+hb, .02*u, .005)
			sd.post(m, gd, uu+.045, z, z+hb, .02*u, .005)
		}
	}
	m.SetMat(MatCut)
	z += hb
	taperD60(m, sq(4.0), sq(3.9), z, z+.2*u, g.Scale(.88), g.Scale(1.03)) // 갑석
	z += .2 * u
	prismD60(m, sq(2.75), z, z+.1*u, g.Scale(.9), g)
	z += .1 * u

	// 몸돌과 지붕돌 다섯 층
	bw := []float64{2.42, 2.02, 1.82, 1.62, 1.42}
	bh := []float64{1.62, .62, .57, .52, .48}
	rw := []float64{3.95, 3.58, 3.22, 2.86, 2.5}
	rs := &roofD60{sag: .0, lift: .05 * u, liftP: 2.4, roof: g, eave: g.Scale(.8), ridge: g.Scale(1.06), eaveT: .13 * u, hipH: .03 * u, nv: 1, mat: MatCut, seg: .22}
	for k := 0; k < 5; k++ {
		m.Begin(3 + k)
		m.SetMat(MatCut)
		w, h := bw[k], bh[k]*u
		prismD60(m, sq(w), z, z+h, g, g)
		m.SetMat(MatFlat)
		for _, sd := range sidesD60(sq(w)) {
			if !sd.vis() {
				continue
			}
			// 모서리 기둥(배흘림: 위가 좁다)과 면석 이음
			pw := .13
			for _, e := range []float64{0, 1} {
				in := ternF(e == 0, 1., -1.)
				m.Face(g.Scale(1.07), sd.p(e, z, .004), sd.p(e+in*pw, z, .004), sd.p(e+in*pw*.78, z+h, .004), sd.p(e, z+h, .004))
				m.Face(gd, sd.p(e+in*pw, z, .005), sd.p(e+in*(pw+.012), z, .005), sd.p(e+in*(pw*.78+.012), z+h, .005), sd.p(e+in*pw*.78, z+h, .005))
			}
			if k == 0 {
				sd.post(m, gd, .5, z, z+h, .025*u, .005)
				sd.quad(m, g.Scale(.93), .14, z+h*.02, .49, z+h*.98, .003)
			}
		}
		m.SetMat(MatCut)
		z += h
		// 2단 받침: 낮은 네모 단 + 비스듬히 벌어지는 단(공포 흉내)
		prismD60(m, sq(w+.2), z, z+.11*u, g.Scale(.88), g)
		z += .11 * u
		taperD60(m, sq(w+.34), sq(w+.9), z, z+.2*u, g.Scale(.84), g)
		z += .2 * u
		// 지붕돌: 얇고 넓다. 윗면은 완만하고 귀가 든다
		r := rw[k]
		rs.draw(m, sq(r), sq(r*.56), z+.13*u, .17*u)
		m.SetMat(MatFlat)
		for _, sd := range sidesD60(sq(r)) {
			if !sd.vis() {
				continue
			}
			for _, uu := range []float64{.27, .5, .73} { // 여러 장으로 짠 지붕돌의 이음
				sd.post(m, gd, uu, z+.01, z+.13*u, .012, .004)
			}
		}
		m.SetMat(MatCut)
		z += .13*u + .17*u
		prismD60(m, sq(r*.56), z-.02, z+.06*u, g.Scale(.9), g) // 윗층 몸돌 굄
		z += .06 * u
	}
	// 노반과 덮개돌(상륜은 전하지 않는다)
	m.Begin(9)
	prismD60(m, sq(.95), z, z+.32*u, g.Scale(.92), g)
	prismD60(m, sq(1.2), z+.32*u, z+.42*u, g.Scale(.88), g.Scale(1.04))
	prismD60(m, sq(.5), z+.42*u, z+.56*u, g.Scale(.85), g)
	// 석등과 깃발
	m.Begin(10)
	stoneLanternD60(m, 2.5, 3.55, .038, .8, g, false)
	m.SetMat(MatCloth)
	m.Flag(4.55, 3.45, .03, 1.0, pc)
}

// ---- 고구려: 장군총 ----

// leanStoneD60: 기단에 기대 세운 호석. (px, py) 밑동 가운데, (nx, ny) 바깥 방향.
func leanStoneD60(m *Mesh, px, py, nx, ny, w, h, t, lean float64, c RGB) {
	defer m.primBegin().primEnd()
	tx, ty := -ny, nx
	P := func(a, d, z float64) V3 { return v3(px+tx*a+nx*d, py+ty*a+ny*d, z) }
	// 아래는 바깥에, 위는 벽에 기댄다. 위가 좁고 한쪽 어깨가 낮은 판돌
	b := []V3{P(-w/2, 0, 0), P(w/2, 0, 0), P(w/2, -t, 0), P(-w/2, -t, 0)}
	tp := []V3{P(-w*.42, -lean, h*.86), P(w*.3, -lean, h), P(w*.3, -lean-t*.7, h), P(-w*.42, -lean-t*.7, h*.86)}
	m.Face(c, b[0], b[1], tp[1], tp[0])
	m.Face(c.Scale(.9), b[1], b[2], tp[2], tp[1])
	m.Face(c.Scale(.9), b[3], b[0], tp[0], tp[3])
	m.Face(c.Scale(.8), b[2], b[3], tp[3], tp[2])
	m.Face(c.Scale(1.08), tp...)
}

// janggunchongD60: 지안 장군총(5세기, 한 변 약 31.6m·높이 약 12.4m).
// 다듬은 화강암 장대석을 일곱 단으로 들여쌓은 네모 돌무지무덤(단마다 3~4켜), 변마다 셋씩 기대 세운 큰 호석,
// 다섯째 단에 뚫린 널방 입구, 꼭대기의 둥근 덮개와 기와 건물(기와·난간 구멍으로 본 추정), 곁의 고인돌꼴 배총.
func janggunchongD60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.38, 2.5
	stone := hexc(0xbdb7a9)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.05, .05, 0, 4.95, 4.95, .03, hexc(0x6f8c4c), hexc(0x73904f))
	m.Box(cx-2.2, cy-2.2, .03, cx+2.2, cy+2.2, .045, hexc(0xa49c84), hexc(0xaca48c)) // 자갈 깐 둘레
	z := .045
	half := 1.92
	rnd := func(i int) float64 { return math.Mod(math.Abs(math.Sin(float64(i)*12.9898)*43758.5453), 1) }
	var topZ, topHalf float64
	for k := 0; k < 7; k++ {
		m.Begin(1 + k)
		courses := ternI(k == 0, 4, 3)
		ht := ternF(k == 0, .3, .235)
		ch := ht / float64(courses)
		for c := 0; c < courses; c++ {
			hw := half - .014*float64(c)
			col := stone.Scale(1 - .025*float64((k+c)%2))
			m.SetMat(MatCut)
			m.Box(cx-hw, cy-hw, z, cx+hw, cy+hw, z+ch, col.Scale(.94), col.Scale(1.04))
			// 장대석 줄눈(켜마다 어긋나게)과 돌마다 다른 빛
			m.SetMat(MatFlat)
			nb := int(math.Round(2 * hw / .46))
			for _, f := range []wface{{'y', cy + hw}, {'x', cx + hw}} {
				c0 := ternF(f.axis == 'y', cx, cy)
				for i := 0; i <= nb; i++ {
					uu := c0 - hw + 2*hw*(float64(i)+ternF(c%2 == 0, 0, .5))/float64(nb)
					if uu > c0+hw-.03 || uu < c0-hw+.03 {
						continue
					}
					if r := rnd(k*97 + c*31 + i*7 + int(f.axis)); r < .4 {
						f.quad(m, col.Scale(.9+.3*r), uu+.008, z+.004, math.Min(uu+2*hw/float64(nb), c0+hw)-.004, z+ch-.004, .002)
					}
					f.quad(m, col.Scale(.66), uu-.006, z, uu+.006, z+ch, .003)
				}
				f.quad(m, col.Scale(.7), c0-hw, z+ch-.008, c0+hw, z+ch, .003)
			}
			z += ch
		}
		if k == 4 {
			// 널방 입구(다섯째 단 정면 가운데)
			m.SetMat(MatFlat)
			f := wface{'y', cy + half - .014}
			f.quad(m, stone.Scale(1.1), cx-.24, z-ht, cx+.24, z, .006)
			f.quad(m, hexc(0x15120f), cx-.16, z-ht+.012, cx+.16, z-.05, .009)
		}
		topZ, topHalf = z, half
		half -= .158
	}
	// 호석: 앞 두 변에 셋씩(뒤 두 변은 가려진다)
	m.Begin(9)
	m.SetMat(MatRock)
	for i := 0; i < 3; i++ {
		t := (float64(i) - 1) * 1.2
		v := .12 * math.Sin(float64(i)*2.1+1)
		leanStoneD60(m, cx+t, cy+1.92+.3, 0, 1, .46+v, .62+v*.6, .15, .27, stone.Scale(.86))
		leanStoneD60(m, cx+1.92+.3, cy+t, 1, 0, .5-v, .58-v*.5, .15, .27, stone.Scale(.83))
	}
	for i := 0; i < 3; i++ {
		t := (float64(i) - 1) * 1.2
		leanStoneD60(m, cx+t, cy-1.92-.3, 0, -1, .46, .6, .15, .27, stone.Scale(.8))
		leanStoneD60(m, cx-1.92-.3, cy+t, -1, 0, .48, .6, .15, .27, stone.Scale(.8))
	}
	// 둘레의 강돌과 소나무
	m.SetMat(MatRock)
	for i := 0; i < 14; i++ {
		a := float64(i)*.47 + .2
		r := 2.28 + .1*math.Sin(float64(i)*3.1)
		x, y := cx+r*math.Cos(a)*1.02, cy+r*math.Sin(a)*1.02
		if x > .15 && x < 4.85 && y > .15 && y < 4.85 {
			m.rock(x, y, .03, .05+.02*rnd(i), .05, a, 5, stone.Scale(.8+.2*rnd(i+50)), i)
		}
	}
	pineD60(m, .5, .5, .03, .9, 21)
	pineD60(m, 4.6, 1.4, .03, .75, 22)
	pineD60(m, .45, 4.55, .03, .8, 23)
	pineD60(m, 1.3, .3, .03, .7, 24)
	// 꼭대기: 석회·자갈로 덮은 둥근 마루와 기와 건물(추정), 가장자리 난간(기둥 구멍으로 본 추정)
	m.Begin(10)
	railD60(m, rectD60(cx-topHalf+.05, cy-topHalf+.05, cx+topHalf-.05, cy+topHalf-.05), topZ, .1, 8, hexc(0x7a3a2a))
	m.SetMat(MatGround)
	m.Lathe(cx, cy, topZ, .07, [][2]float64{{0, topHalf * .92}, {.6, topHalf * .8}, {1, topHalf * .45}}, 16, hexc(0xc9c2ae), true)
	zs := topZ + .06
	m.SetMat(MatCut)
	m.Box(cx-.56, cy-.44, zs-.02, cx+.56, cy+.44, zs+.04, stone.Scale(.95), stone.Scale(1.05))
	zs += .04
	m.SetMat(MatPlaster)
	m.Box(cx-.4, cy-.28, zs, cx+.4, cy+.28, zs+.3, hexc(0xe8e0cc), hexc(0xe8e0cc))
	m.SetMat(MatPlank)
	redC := hexc(0x9a3a2a)
	for i := 0; i <= 3; i++ {
		x := cx - .47 + .94*float64(i)/3
		m.Rod(v3(x, cy+.35, zs), v3(x, cy+.35, zs+.3), .026, .022, 5, redC)
	}
	for i := 0; i <= 2; i++ {
		y := cy - .35 + .7*float64(i)/2
		m.Rod(v3(cx+.47, y, zs), v3(cx+.47, y, zs+.3), .026, .022, 5, redC)
	}
	m.SetMat(MatFlat)
	wface{'y', cy + .28}.quad(m, hexc(0x5a2a1e), cx-.1, zs, cx+.1, zs+.24, .004)
	m.Box(cx-.5, cy-.38, zs+.3, cx+.5, cy+.38, zs+.345, hexc(0x2a3a2a), hexc(0x2a3a2a))
	m.Begin(11)
	tile := hexc(0x7c4638)
	rf := &roofD60{sag: .25, lift: .035, liftP: 2, flare: .015, roof: tile, eave: hexc(0x3a2a20), ridge: hexc(0x6a3428), eaveT: .03, hipH: .028}
	rf.draw(m, rectD60(cx-.68, cy-.56, cx+.68, cy+.56), [][2]float64{{cx + .26, cy}, {cx - .26, cy}, {cx - .26, cy}, {cx + .26, cy}}, zs+.33, .32)
	m.SetMat(MatTile)
	m.Box(cx-.28, cy-.025, zs+.63, cx+.28, cy+.025, zs+.69, hexc(0x7a3a2a), hexc(0x8a4a38))
	for _, sd := range []float64{-1, 1} {
		ridgeOrn(m, ornChiwen, v3(cx+sd*.27, cy, zs+.68), v3(sd, 0, 0), .04, hexc(0x7a3a2a), hexc(0x7a3a2a))
	}
	// 배총(고인돌꼴 딸린무덤)
	m.Begin(12)
	m.SetMat(MatCut)
	m.Box(4.3, .22, .03, 4.86, .78, .11, stone.Scale(.9), stone)
	m.Box(4.36, .28, .11, 4.8, .72, .18, stone.Scale(.88), stone.Scale(.98))
	m.SetMat(MatRock)
	m.Box(4.42, .34, .18, 4.74, .66, .34, stone.Scale(.7), stone.Scale(.8))
	m.Box(4.36, .27, .34, 4.81, .73, .42, stone.Scale(.92), stone.Scale(1.04))
	// 깃발
	m.SetMat(MatCloth)
	m.Flag(cx-.75, cy+.75, topZ, .8, pc)
}

// ---- 여진: 인산 탑림 ----

// denseEaveD60: 요·금식 밀첨 전탑. 높은 수미좌(안상 새긴 허리·두공·난간·앙련) 위에 문과 창을 새긴 높은 1층 몸,
// 그 위에 촘촘한 처마 eaves겹이 방추형으로 줄어들고 꼭대기에 탑찰. n은 평면 각 수(8·6). 꼭대기 높이를 돌려준다.
func denseEaveD60(m *Mesh, cx, cy, z0, s float64, n, eaves int, rot float64, body, eave RGB) float64 {
	pg := func(a float64) [][2]float64 { return ngonD60(cx, cy, a*s, n, rot) }
	z := z0
	stone := body.Mix(hexc(0xd0ccc0), .45)
	m.SetMat(MatCut)
	prismD60(m, pg(.37), z, z+.05*s, stone.Scale(.9), stone)
	z += .05 * s
	m.SetMat(MatBrick)
	prismD60(m, pg(.33), z, z+.05*s, body.Scale(.92), body)
	z += .05 * s
	// 허리(안상)
	prismD60(m, pg(.275), z, z+.1*s, body.Scale(.85), body)
	m.SetMat(MatFlat)
	for _, sd := range sidesD60(pg(.275)) {
		if sd.vis() {
			sd.quad(m, body.Scale(.55), .18, z+.02*s, .82, z+.08*s, .003)
			sd.quad(m, body.Scale(1.1), .3, z+.035*s, .7, z+.065*s, .004)
		}
	}
	z += .1 * s
	// 두공과 난간(평좌)
	bracketD60(m, pg(.28), pg(.35), z, z+.05*s, 4, body.Scale(.8), body.Scale(1.12), body.Scale(.62))
	z += .05 * s
	m.SetMat(MatBrick)
	prismD60(m, pg(.355), z, z+.055*s, body, body.Scale(1.05))
	m.SetMat(MatFlat)
	for _, sd := range sidesD60(pg(.355)) {
		if sd.vis() {
			sd.quad(m, body.Scale(.62), .06, z+.012*s, .94, z+.04*s, .003)
			for i := 1; i < 4; i++ {
				sd.post(m, body.Scale(1.05), float64(i)/4, z+.012*s, z+.04*s, .02*s, .004)
			}
		}
	}
	z += .055 * s
	// 앙련(연꽃 받침)
	m.SetMat(MatCut)
	taperD60(m, pg(.25), pg(.32), z, z+.06*s, stone.Scale(.95), stone)
	z += .06 * s
	// 1층 몸: 모서리 기둥, 홍예문(정면·옆)과 살창
	const ab = .24
	hb := .42 * s
	m.SetMat(MatBrick)
	prismD60(m, pg(ab), z, z+hb, body, body)
	m.SetMat(MatFlat)
	for k, sd := range sidesD60(pg(ab)) {
		if !sd.vis() {
			continue
		}
		sd.post(m, body.Scale(1.12), .04, z, z+hb, .03*s, .003)
		sd.post(m, body.Scale(1.12), .96, z, z+hb, .03*s, .003)
		sd.quad(m, body.Scale(.8), 0, z+hb*.88, 1, z+hb*.93, .003)
		if k%2 == 0 {
			// 홍예문
			var arch []V3
			arch = append(arch, sd.p(.3, z+hb*.12, .004), sd.p(.7, z+hb*.12, .004))
			for i := 0; i <= 6; i++ {
				a := math.Pi * float64(i) / 6
				arch = append(arch, sd.p(.5+.2*math.Cos(a), z+hb*(.56+.2*math.Sin(a)), .004))
			}
			m.Face(hexc(0x241e1a), arch...)
			sd.quad(m, body.Scale(1.1), .26, z+hb*.08, .74, z+hb*.12, .005)
		} else {
			sd.quad(m, body.Scale(.6), .28, z+hb*.3, .72, z+hb*.66, .004)
			for i := 1; i < 5; i++ {
				sd.post(m, body.Scale(1.05), .28+.44*float64(i)/5, z+hb*.32, z+hb*.64, .012*s, .005)
			}
		}
	}
	z += hb
	// 밀첨: 받침(벌어짐) + 기와 처마(물매)
	gap := ternF(eaves > 9, .1, .125) * s
	fAt := func(i float64) float64 { return 1 - .5*math.Pow(i/float64(eaves), 1.7) }
	for i := 0; i < eaves; i++ {
		f0, f1 := fAt(float64(i)), fAt(float64(i+1))
		m.SetMat(MatBrick)
		taperD60(m, pg(ab*f0*.97), pg(ab*f0*1.52), z, z+gap*.4, body.Scale(.82), body.Scale(.82))
		m.SetMat(MatTile)
		taperD60(m, pg(ab*f0*1.56), pg(ab*f1*.99), z+gap*.4, z+gap*.86, eave, eave.Scale(.9))
		m.SetMat(MatBrick)
		prismD60(m, pg(ab*f1*.97), z+gap*.86, z+gap, body.Scale(.9), body)
		z += gap
	}
	// 탑찰
	m.SetMat(MatCut)
	ft := fAt(float64(eaves))
	m.Lathe(cx, cy, z, .34*s, [][2]float64{{0, ab * ft * .8 * s}, {.1, ab * ft * .95 * s}, {.2, ab * ft * .5 * s}, {.32, ab * ft * .75 * s}, {.5, ab * ft * .7 * s}, {.6, ab * ft * .25 * s}, {.72, ab * ft * .4 * s}, {.82, ab * ft * .18 * s}, {1, 0}}, 8, body.Scale(.82), false)
	return z + .34*s
}

// yinshanD60: 베이징 창핑 인산 탑림(銀山塔林, 금대 법화사 고승 묘탑).
// 금대 밀첨 전탑 다섯(가운데·뒤는 팔각 13겹, 앞은 육각 7겹)이 가운데를 두고 벌려 서고, 작은 원대 탑 둘,
// 뒤로는 '은산 철벽'이라 부르는 검은 바위 벼랑.
func yinshanD60(m *Mesh, civ *CivData, pc RGB) {
	brick := hexc(0xaca598)
	eave := hexc(0x5e5c5a)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.05, .05, 0, 4.95, 4.95, .03, hexc(0x7a8c56), hexc(0x7e9058))
	m.SetMat(MatStone)
	m.Box(.6, .6, .03, 4.7, 4.7, .09, hexc(0x9a968a), hexc(0xa4a094)) // 절터 돌 축대
	m.SetMat(MatCut)
	stairD60(m, 4.7, 3.5, 1, 0, .03, .09, .14, .6, 2, hexc(0xa4a094))
	stairD60(m, 3.5, 4.7, 0, 1, .03, .09, .14, .6, 2, hexc(0xa4a094))
	// 뒤 벼랑과 소나무
	m.Begin(1)
	rock := hexc(0x6e6c6a)
	crag(m, .62, .62, .55, 2.1, rock, 1)
	crag(m, 1.55, .42, .4, 1.45, rock.Scale(1.08), 2)
	crag(m, .42, 1.6, .42, 1.6, rock.Scale(.94), 3)
	crag(m, 2.5, .3, .28, .8, rock.Scale(1.05), 4)
	crag(m, .3, 2.6, .28, .9, rock, 5)
	pineD60(m, 1.15, 1.35, .09, .9, 4)
	pineD60(m, 3.55, .65, .09, .8, 5)
	pineD60(m, .65, 3.6, .09, .85, 6)
	// 탑들(뒤에서 앞으로)
	type pg struct {
		x, y, s float64
		n, e    int
		rot     float64
		tint    float64
	}
	for i, p := range []pg{
		{2.65, 1.3, 1.2, 8, 13, math.Pi / 8, .97},
		{1.3, 2.65, 1.2, 8, 13, math.Pi / 8, 1.03},
		{2.4, 2.4, 1.42, 8, 13, math.Pi / 8, 1},
		{4.0, 2.75, 1.02, 6, 7, math.Pi/4 + math.Pi/6, 1.04},
		{2.75, 4.0, 1.02, 6, 7, math.Pi/4 + math.Pi/6, .96},
	} {
		m.Begin(2 + i)
		denseEaveD60(m, p.x, p.y, .09, p.s, p.n, p.e, p.rot, brick.Scale(p.tint), eave)
	}
	// 원대 작은 탑 둘: 육각 받침과 처마 위에 복발과 상륜을 올린 꼴
	for i, p := range [][2]float64{{1.25, 4.15}, {4.15, 1.25}} {
		if civ.heritageYear <= 1234 {
			break
		}
		m.Begin(8 + i)
		x, y := p[0], p[1]
		c := hexc(0xb8b2a4)
		h6 := func(a float64) [][2]float64 { return ngonD60(x, y, a, 6, math.Pi/4+math.Pi/6) }
		m.SetMat(MatCut)
		prismD60(m, h6(.24), .09, .15, c.Scale(.9), c)
		prismD60(m, h6(.18), .15, .3, c.Scale(.85), c)
		taperD60(m, h6(.18), h6(.23), .3, .35, c.Scale(.95), c)
		m.SetMat(MatBrick)
		prismD60(m, h6(.16), .35, .62, c, c)
		m.SetMat(MatFlat)
		for _, sd := range sidesD60(h6(.16)) {
			if sd.vis() {
				sd.quad(m, hexc(0x2a2420), .3, .4, .7, .55, .003)
			}
		}
		z := .62
		for k := 0; k < 3; k++ {
			f := 1 - .12*float64(k)
			m.SetMat(MatBrick)
			taperD60(m, h6(.16*f), h6(.25*f), z, z+.035, c.Scale(.85), c.Scale(.85))
			m.SetMat(MatTile)
			taperD60(m, h6(.26*f), h6(.15*f), z+.035, z+.085, eave, eave)
			z += .09
		}
		m.SetMat(MatPlaster)
		m.Lathe(x, y, z, .24, [][2]float64{{0, .1}, {.2, .15}, {.55, .16}, {.85, .1}, {1, .05}}, 10, hexc(0xd2ccbc), true)
		m.SetMat(MatCut)
		m.Lathe(x, y, z+.24, .3, [][2]float64{{0, .06}, {.1, .07}, {.15, .045}, {.8, .015}, {.86, .05}, {.92, .02}, {1, 0}}, 8, c.Scale(.85), false)
	}
	m.Begin(12)
	m.SetMat(MatCloth)
	m.Flag(4.45, 4.45, .09, .9, pc)
}

// ---- 거란: 불궁사 석가탑 ----

// fogongD60: 응현 불궁사 석가탑(1056, 높이 67.3m의 팔각 목탑).
// 네모 아랫단·팔각 윗단의 돌 기단과 남쪽 월대, 1층을 두른 차양칸(부계)의 넓은 처마까지 처마 여섯 겹,
// 층마다 두공으로 받친 평좌 난간, 팔각 모임지붕 위 쇠 탑찰과 쇠줄, 남쪽 면의 편액들.
func fogongD60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.4
	oct := func(a float64) [][2]float64 { return ngonD60(cx, cy, a, 8, math.Pi/8) }
	stone := hexc(0xaaa598)
	wood := hexc(0x7c4a34)
	col := hexc(0x8c3a2a)
	brk, brkL := hexc(0x5e4232), hexc(0xb89a78)
	plaster := hexc(0xd9cba8)
	tile := hexc(0x5e6266)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.05, .05, 0, 4.95, 4.95, .03, hexc(0xb09e7a), hexc(0xb4a27e))
	// 기단: 네모 아랫단 + 월대, 팔각 윗단
	m.SetMat(MatCut)
	m.Box(cx-1.45, cy-1.45, .03, cx+1.45, cy+1.45, .16, stone.Scale(.9), stone)
	m.Box(cx-.6, cy+1.45, .03, cx+.6, cy+2.05, .16, stone.Scale(.9), stone)
	stairD60(m, cx, cy+2.05, 0, 1, .03, .16, .2, .7, 3, stone)
	stairD60(m, cx+1.45, cy, 1, 0, .03, .16, .2, .6, 3, stone)
	prismD60(m, oct(1.2), .16, .28, stone.Scale(.94), stone.Scale(1.05))
	stairD60(m, cx, cy+1.2, 0, 1, .16, .28, .16, .5, 2, stone)
	stairD60(m, cx+1.2, cy, 1, 0, .16, .28, .16, .5, 2, stone)
	rf := &roofD60{sag: .3, lift: .035, liftP: 2.2, flare: .012, roof: tile, eave: wood.Scale(.75), ridge: tile.Scale(.7), eaveT: .03, hipH: .03, seg: .22}

	// 몸체 한 층: 기둥(모서리 + 사이 둘), 가운데 칸 문, 옆 칸 흙벽
	body := func(a, z, h float64, ground bool) {
		m.SetMat(MatPlank)
		prismD60(m, oct(a), z, z+h, wood, wood)
		m.SetMat(MatFlat)
		for _, sd := range sidesD60(oct(a)) {
			if !sd.vis() {
				continue
			}
			card := math.Abs(sd.nx) > .9 || math.Abs(sd.ny) > .9
			if ground {
				sd.quad(m, hexc(0xa8503a), .04, z, .96, z+h*.9, .003) // 1층 두꺼운 붉은 흙벽
				if card {
					sd.quad(m, hexc(0x1e1814), .36, z, .64, z+h*.72, .005)
				}
			} else {
				for i := 0; i < 3; i++ {
					u0, u1 := float64(i)/3+.03, float64(i+1)/3-.03
					if i == 1 && card {
						sd.quad(m, hexc(0x221a16), u0, z+h*.05, u1, z+h*.82, .004)
						sd.post(m, wood, .5, z+h*.05, z+h*.82, .012, .005)
					} else {
						sd.quad(m, plaster, u0, z+h*.08, u1, z+h*.8, .004)
						// 빗살 버팀(흙벽 속 가새)
						m.Face(wood.Scale(.8), sd.p(u0, z+h*.08, .005), sd.p(u0+.02, z+h*.08, .005), sd.p(u1, z+h*.8, .005), sd.p(u1-.02, z+h*.8, .005))
					}
				}
			}
			sd.quad(m, brk, 0, z+h*.86, 1, z+h, .005)
			for i := 0; i <= 3; i++ {
				sd.post(m, col, float64(i)/3, z, z+h*.88, .034, .007)
			}
		}
	}
	// 1층: 부계(차양칸) 기둥 줄과 안쪽 몸
	m.Begin(1)
	z := .28
	const hg = .42
	body(.78, z, hg+.36, true)
	m.SetMat(MatPlank)
	for _, sd := range sidesD60(oct(1.0)) {
		for i := 0; i < 3; i++ {
			p := sd.p(float64(i)/3, z, 0)
			m.Rod(p, p.Add(v3(0, 0, hg)), .028, .024, 5, col)
		}
		if sd.vis() {
			m.SetMat(MatFlat)
			sd.quad(m, brk, 0, z+hg-.05, 1, z+hg, 0)
			m.SetMat(MatPlank)
		}
	}
	bracketD60(m, oct(1.0), oct(1.08), z+hg, z+hg+.08, 7, brk, brkL, brk.Scale(1.3))
	m.Begin(2)
	rf.draw(m, oct(1.27), oct(.8), z+hg+.04, .2)
	z += hg + .21
	// 부계 지붕 위로 솟은 1층 윗몸과 첫 처마
	m.Begin(3)
	bracketD60(m, oct(.785), oct(.88), z+.07, z+.17, 7, brk, brkL, brk.Scale(1.3))
	rf.draw(m, oct(1.05), oct(.76), z+.13, .16)
	z += .13 + .16 - .03
	// 2~5층: 평좌 두공·난간, 몸, 두공, 처마
	as := []float64{.72, .67, .62, .57}
	var zTop float64
	for k, a := range as {
		m.Begin(4 + k*2)
		bracketD60(m, oct(a+.01), oct(a+.1), z, z+.07, 7, brk, brkL, brk.Scale(1.3))
		z += .07
		m.SetMat(MatPlank)
		prismD60(m, oct(a+.105), z-.012, z+.008, wood.Scale(.8), wood.Scale(1.1))
		railD60(m, oct(a+.1), z+.008, .075, 4, col.Scale(.85))
		const hb = .3
		body(a, z, hb, false)
		// 편액(남쪽 면)
		m.SetMat(MatFlat)
		f := wface{'y', cy + a + .012}
		if k == 1 {
			f.quad(m, hexc(0xc8a040), cx-.06, z+.07, cx+.06, z+.25, 0)
			f.quad(m, hexc(0x1e2a5a), cx-.043, z+.085, cx+.043, z+.235, .003)
		} else {
			f.quad(m, hexc(0xc8a040), cx-.13, z+.12, cx+.13, z+.21, 0)
			f.quad(m, hexc(0x22262e), cx-.113, z+.135, cx+.113, z+.195, .003)
		}
		z += hb
		bracketD60(m, oct(a+.005), oct(a+.11), z, z+.1, 7, brk, brkL, brk.Scale(1.3))
		z += .1
		m.Begin(5 + k*2)
		if k < 3 {
			rf.draw(m, oct(a+.27), oct(as[k+1]+.04), z-.035, .15)
			z += .15 - .035 - .03
		} else {
			top := *rf
			top.sag, top.nv, top.hipH = .22, 4, .035
			top.draw(m, oct(a+.27), oct(.05), z-.035, .62)
			zTop = z - .035
			z += .62 - .06
		}
	}
	// 쇠 탑찰과 여덟 가닥 쇠줄
	m.Begin(14)
	iron := hexc(0x4a4640)
	m.SetMat(MatBrick)
	m.Lathe(cx, cy, z, .1, [][2]float64{{0, .1}, {.5, .13}, {1, .09}}, 8, hexc(0x8a7a6a), true)
	top := finialD60(m, cx, cy, z+.1, .6, .07, 5, iron, hexc(0x8a8478))
	m.SetMat(MatMetal)
	for _, c := range oct(.5) {
		m.Rod(v3(cx, cy, top-.12), v3(c[0], c[1], zTop+.2), .005, .005, 3, iron)
	}
	// 앞마당 향로와 깃발
	m.Begin(15)
	m.SetMat(MatMetal)
	m.Lathe(cx, 4.72, .03, .2, [][2]float64{{0, .05}, {.3, .03}, {.5, .09}, {.85, .1}, {1, .07}}, 8, hexc(0x4a4a44), true)
	m.SetMat(MatCloth)
	m.Flag(4.5, 4.3, .03, 1.0, pc)
}

// ---- 촉: 청두 무후사 ----

// bambooD60: 대나무 한 무더기(가는 줄기 셋과 잎 뭉치)
func bambooD60(m *Mesh, x, y, z, h float64, seed int) {
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	for k := 0; k < 3; k++ {
		a := float64(seed*3+k) * 2.4
		bx, by := x+.05*math.Cos(a), y+.05*math.Sin(a)
		tx, ty := bx+.07*math.Cos(a+1), by+.07*math.Sin(a+1)
		hh := h * (.85 + .15*math.Sin(a*1.7))
		m.Rod(v3(bx, by, z), v3(tx, ty, z+hh), .009, .006, 3, hexc(0x7a9a4a))
		m.SetMat(MatLeaf)
		m.Lathe(tx, ty, z+hh*.55, hh*.55, [][2]float64{{0, .03}, {.35, .1}, {.7, .07}, {1, .005}}, 5, hexc(0x5f8a3e).Scale(.9+.1*float64(k)), false)
		m.SetMat(MatFlat)
	}
}

// cypressD60: 측백(곧은 줄기와 뾰족한 잎 기둥)
func cypressD60(m *Mesh, x, y, z, h float64) {
	old := m.SetMat(MatBark)
	defer m.SetMat(old)
	m.Rod(v3(x, y, z), v3(x, y, z+h*.3), .022, .018, 4, hexc(0x5a4030))
	m.SetMat(MatLeaf)
	m.Lathe(x, y, z+h*.2, h*.8, [][2]float64{{0, .04}, {.2, .11}, {.55, .09}, {1, .005}}, 6, hexc(0x34553a), false)
}

// wuhouD60: 청두 무후사(촉한 소열제 유비의 능과 사당·제갈량 사당, 지금 건물은 1672년 중건).
// 남북 축 위에 대문 — 문무 회랑을 낀 마당 — 유비전(소열묘) — 과청 — 한 단 낮은 제갈량전(정원당)이 늘어서고,
// 서쪽에는 둥근 봉분 혜릉과 그리로 가는 붉은 담장 대숲 길. 회색 기와의 팔작지붕은 쓰촨식으로 추녀가 높이 솟는다.
func wuhouD60(m *Mesh, civ *CivData, pc RGB) {
	gray := hexc(0x5c605e)
	redW := hexc(0xa83c30)
	stone := hexc(0xa8a498)
	c := &eaCiv{
		hall:  eaRoofP{form: eaHipGable, o: .2, pitch: .95, lift: .13, liftL: .45, liftP: 2.6, flare: .05, tip: .08, sag: .45, gableV: .5, roof: gray, eave: hexc(0x3a2a22), gable: hexc(0xe6e0d0), ridge: hexc(0xd4d0c4), ridgeT: hexc(0x4a4e4c), ridgeH: .05, hips: true, orn: ornHanUp},
		minor: eaRoofP{form: eaGable, o: .14, pitch: .8, sag: .3, roof: gray, eave: hexc(0x3a2a22), gable: hexc(0xe6e0d0), ridgeH: .04},
		col:   hexc(0x5e2a22), beam: hexc(0x3a2a22), beam2: hexc(0x9a7a3a),
		wall: hexc(0xe6e0d0), lower: hexc(0x8a8a86), door: hexc(0x8a5a38), lat: hexc(0x4a2e20),
		base: baseStone, baseC: stone, brk: .05, fill: fillChina,
	}
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.05, .05, 0, 4.95, 4.95, .03, hexc(0x8a9a5c), hexc(0x8e9e60))
	m.SetMat(MatCut)
	m.Box(1.85, .2, .03, 4.8, 4.8, .045, hexc(0xa09c92), hexc(0xaaa69c))  // 전돌 깐 사당 마당
	m.Box(.68, 2.35, .03, 1.22, 4.8, .04, hexc(0x9a968c), hexc(0xa4a096)) // 혜릉 가는 길
	// 붉은 담
	m.Begin(1)
	wall := func(x0, y0, x1, y1, h float64) {
		eaFence(m, 4, v3(x0, y0, 0), v3(x1, y1, 0), h, .07, redW, gray)
	}
	wall(1.85, .2, 4.8, .2, .5)
	wall(4.8, .2, 4.8, 4.72, .42)
	wall(1.85, .2, 1.85, 4.72, .5)
	wall(1.85, 4.72, 2.55, 4.72, .42)
	wall(4.15, 4.72, 4.8, 4.72, .42)
	// 제갈량전(뒤, 한 단 낮다)과 종루·고루
	rz := roofWith(c.hall, func(q *eaRoofP) { q.ridgeH = .045 })
	eaHall2(m, c, rz, 2.6, .85, 4.1, 1.55, .1, .46, false)
	hn := &hanD60{col: c.col, wall: c.wall, lat: c.lat, tile: gray, eave: hexc(0x3a2a22), ridge: hexc(0xd4d0c4), lift: .06}
	for _, x := range []float64{2.22, 4.48} {
		m.Begin(3)
		hn.body(m, x-.15, 1.75, x+.15, 2.05, .045, .34, 1, 1, false)
		hn.pent(m, [4]float64{x - .27, 1.63, x + .27, 2.17}, [4]float64{x - .11, 1.79, x + .11, 2.01}, .4, .1)
		hn.body(m, x-.11, 1.79, x+.11, 2.01, .47, .2, 1, 1, false)
		m.Begin(4)
		hn.pent(m, [4]float64{x - .25, 1.65, x + .25, 2.15}, [4]float64{x - .01, 1.89, x + .01, 1.91}, .68, .2)
		m.SetMat(MatMetal)
		m.Sphere(x, 1.9, .9, .025, 5, hexc(0xc8a040))
	}
	// 과청(두 전각을 잇는 통로)
	m.Begin(3)
	m.SetMat(MatPlank)
	for _, x := range []float64{3.1, 3.6} {
		for _, y := range []float64{1.7, 2.05, 2.4} {
			m.Rod(v3(x, y, .045), v3(x, y, .5), .024, .02, 5, c.col)
		}
	}
	m.Begin(4)
	hn.gable(m, 3.0, 1.55, 3.7, 2.5, .5, .2, false)
	// 유비전(소열묘): 가장 크고 높다
	top := eaHall2(m, c, roofWith(c.hall, func(q *eaRoofP) { q.pitch = 1.1 }), 2.2, 2.45, 4.5, 3.25, .2, .7, true)
	m.SetMat(MatTile)
	m.Lathe(3.35, 2.85, top-.02, .14, [][2]float64{{0, .05}, {.3, .07}, {.6, .03}, {1, .012}}, 6, hexc(0xd4d0c4), false) // 용마루 가운데 장식(중퇴)
	// 문무 회랑(마당 양옆)
	for _, x0 := range []float64{1.93, 4.44} {
		m.Begin(3)
		m.SetMat(MatCut)
		m.Box(x0, 3.45, .03, x0+.3, 4.2, .08, stone.Scale(.92), stone)
		m.SetMat(MatPlaster)
		xw := ternF(x0 < 3, x0, x0+.26)
		m.Box(xw, 3.45, .08, xw+.04, 4.2, .42, c.wall, c.wall)
		m.SetMat(MatPlank)
		xc := ternF(x0 < 3, x0+.27, x0+.03)
		for k := 0; k <= 3; k++ {
			y := 3.48 + .69*float64(k)/3
			m.Rod(v3(xc, y, .08), v3(xc, y, .42), .022, .018, 5, c.col)
		}
		m.Begin(4)
		hn.gable(m, x0-.06, 3.4, x0+.36, 4.25, .42, .16, false)
	}
	// 대문
	rg := roofWith(c.hall, func(q *eaRoofP) { q.ridgeH, q.o = .04, .17 })
	eaHall2(m, c, rg, 2.6, 4.28, 4.1, 4.62, .08, .42, false)
	// 마당의 측백과 비각
	m.Begin(5)
	for _, p := range [][2]float64{{2.55, 3.75}, {4.15, 3.75}, {2.35, 2.2}, {4.35, 2.2}, {4.5, .6}, {2.2, .6}} {
		cypressD60(m, p[0], p[1], .045, .75)
	}
	hn.body(m, 3.22, 3.6, 3.48, 3.86, .045, .26, 1, 1, false)
	hn.pent(m, [4]float64{3.1, 3.48, 3.6, 3.98}, [4]float64{3.34, 3.72, 3.36, 3.74}, .32, .2)
	// 혜릉: 벽돌 호석을 두른 둥근 봉분과 능 앞 문, 붉은 담장 대숲 길
	m.Begin(6)
	const tx, ty = .95, 1.45
	m.SetMat(MatBrick)
	m.Cylinder(tx, ty, .03, .24, .74, 24, redW.Scale(.9))
	m.SetMat(MatTile)
	m.Lathe(tx, ty, .27, .04, [][2]float64{{0, .77}, {1, .72}}, 24, gray, true)
	m.SetMat(MatGround)
	m.Dome(tx, ty, .3, .7, .46, 20, hexc(0x6f8f4c))
	pineD60(m, tx-.1, ty-.05, .7, .5, 7)
	pineD60(m, tx+.3, ty+.2, .58, .42, 8)
	cypressD60(m, tx-.3, ty+.3, .55, .5)
	hn.body(m, .78, 2.22, 1.12, 2.38, .04, .32, 1, 1, true)
	hn.gable(m, .7, 2.14, 1.2, 2.46, .36, .16, true)
	wall(.68, 2.46, .68, 4.75, .46)
	wall(1.22, 2.46, 1.22, 4.75, .46)
	for k := 0; k < 7; k++ {
		y := 2.6 + .33*float64(k)
		bambooD60(m, .42+.04*math.Sin(float64(k)*2), y, .03, .95, k)
		bambooD60(m, 1.5+.05*math.Cos(float64(k)*3), y+.12, .03, .9, k+9)
	}
	for k := 0; k < 3; k++ {
		bambooD60(m, .3+.25*float64(k), .45+.1*float64(k%2), .03, .85, k+20)
	}
	m.Begin(7)
	m.SetMat(MatCloth)
	m.Flag(2.4, 4.85, .03, 1.0, pc)
}

// ---- 한대식 누각 부품(위·오) ----

// hanD60: 한·삼국 시대 목조 누각의 차림(곧은 기와지붕, 흰 벽과 칠한 골조, 살창)
type hanD60 struct {
	col, wall, lat    RGB
	tile, eave, ridge RGB
	lift              float64
}

// body: 네모 몸체(보이는 두 면에 기둥·인방·살창, door면 정면 가운데 문)
func (h *hanD60) body(m *Mesh, x0, y0, x1, y1, z, ht float64, bx, by int, door bool) {
	m.SetMat(MatPlaster)
	m.Box(x0, y0, z, x1, y1, z+ht, h.wall, h.wall)
	m.SetMat(MatFlat)
	for i, sd := range sidesD60(rectD60(x0, y0, x1, y1)) {
		if !sd.vis() {
			continue
		}
		n := ternI(i == 0, bx, by)
		sd.quad(m, h.col, 0, z+ht*.86, 1, z+ht, .004)
		sd.quad(m, h.col, 0, z, 1, z+ht*.07, .004)
		sd.quad(m, h.col, 0, z+ht*.4, 1, z+ht*.45, .004)
		for k := 0; k < n; k++ {
			u0, u1 := (float64(k)+.2)/float64(n), (float64(k)+.8)/float64(n)
			if door && i == 0 && k == n/2 {
				sd.quad(m, hexc(0x3a2018), u0, z, u1, z+ht*.7, .006)
				continue
			}
			sd.quad(m, h.lat, u0, z+ht*.5, u1, z+ht*.8, .006)
			for j := 1; j < 4; j++ {
				uu := u0 + (u1-u0)*float64(j)/4
				sd.post(m, h.wall.Scale(.9), uu, z+ht*.52, z+ht*.78, .012, .007)
			}
		}
		for k := 0; k <= n; k++ {
			sd.post(m, h.col, float64(k)/float64(n), z, z+ht, .035, .008)
		}
	}
}

func (h *hanD60) roofP() *roofD60 {
	return &roofD60{sag: ternF(h.lift > 0, .3, .08), lift: h.lift, liftP: 2.4, roof: h.tile, eave: h.eave, ridge: h.ridge, eaveT: .028, hipH: .022}
}

// pent: 바깥 네모(처마)에서 안 네모(윗층 벽)로 오르는 차양 지붕
func (h *hanD60) pent(m *Mesh, o, in [4]float64, z, rise float64) {
	h.roofP().draw(m, rectD60(o[0], o[1], o[2], o[3]), rectD60(in[0], in[1], in[2], in[3]), z, rise)
}

// hip: 우진각 지붕과 용마루(끝이 살짝 들린다). 꼭대기 높이를 돌려준다.
func (h *hanD60) hip(m *Mesh, x0, y0, x1, y1, z, rise float64) float64 {
	cx, cy := (x0+x1)/2, (y0+y1)/2
	w, d := x1-x0, y1-y0
	var in [][2]float64
	var a, b V3
	if w >= d {
		rl := (w-d)/2 + d*.18
		in = [][2]float64{{cx + rl, cy}, {cx - rl, cy}, {cx - rl, cy}, {cx + rl, cy}}
		a, b = v3(cx-rl, cy, z+rise), v3(cx+rl, cy, z+rise)
	} else {
		rl := (d-w)/2 + w*.18
		in = [][2]float64{{cx, cy + rl}, {cx, cy + rl}, {cx, cy - rl}, {cx, cy - rl}}
		a, b = v3(cx, cy-rl, z+rise), v3(cx, cy+rl, z+rise)
	}
	h.roofP().draw(m, rectD60(x0, y0, x1, y1), in, z, rise)
	old := m.SetMat(MatTile)
	defer m.SetMat(old)
	ridgeBeam(m, []V3{a, b}, .05, .05, h.ridge.Scale(.85), h.ridge)
	d3 := b.Sub(a).Norm()
	ridgeOrn(m, ornHanUp, a.Add(v3(0, 0, .04)), d3.Mul(-1), .05, h.ridge, h.ridge)
	ridgeOrn(m, ornHanUp, b.Add(v3(0, 0, .04)), d3, .05, h.ridge, h.ridge)
	return z + rise + .05
}

// gable: 긴 축을 따라 용마루가 놓인 맞배지붕(회랑·문). alongX면 용마루가 x축.
func (h *hanD60) gable(m *Mesh, x0, y0, x1, y1, z, rise float64, alongX bool) {
	p := h.roofP()
	p.lift, p.hipH = 0, 0
	var in [][2]float64
	if alongX {
		ym := (y0 + y1) / 2
		in = [][2]float64{{x1, ym}, {x0, ym}, {x0, ym}, {x1, ym}}
		defer ridgeBeam(m, []V3{v3(x0, ym, z+rise), v3(x1, ym, z+rise)}, .03, .04, h.ridge.Scale(.85), h.ridge)
	} else {
		xm := (x0 + x1) / 2
		in = [][2]float64{{xm, y1}, {xm, y1}, {xm, y0}, {xm, y0}}
		defer ridgeBeam(m, []V3{v3(xm, y0, z+rise), v3(xm, y1, z+rise)}, .03, .04, h.ridge.Scale(.85), h.ridge)
	}
	p.draw(m, rectD60(x0, y0, x1, y1), in, z, rise)
}

// ---- 위: 업성 동작대 ----

// earthTaperD60: 판축 흙 대(아래 r0, 위 r1 네모 — x0, y0, x1, y1). 층층이 다진 줄을 보이는 면에 긋는다.
func earthTaperD60(m *Mesh, r0, r1 [4]float64, z0, z1 float64, c RGB) {
	p0, p1 := rectD60(r0[0], r0[1], r0[2], r0[3]), rectD60(r1[0], r1[1], r1[2], r1[3])
	old := m.SetMat(MatMud)
	defer m.SetMat(old)
	taperD60(m, p0, p1, z0, z1, c, c.Scale(1.07))
	m.SetMat(MatFlat)
	s0, s1 := sidesD60(p0), sidesD60(p1)
	n := int((z1 - z0) / .075)
	for k := range s0 {
		if !s0[k].vis() {
			continue
		}
		for i := 1; i < n; i++ {
			t := float64(i) / float64(n)
			a := lerp3(s0[k].p(0, z0, .003), s1[k].p(0, z1, .003), t)
			b := lerp3(s0[k].p(1, z0, .003), s1[k].p(1, z1, .003), t)
			m.Face(c.Scale(.84), a, b, b.Add(v3(0, 0, .008)), a.Add(v3(0, 0, .008)))
		}
	}
}

// tongqueD60: 업성 동작대(210, 조조). 지금은 흙 대 일부만 남아 흔한 복원안을 따랐다(추정).
// 성벽 줄 위에 선 세 대 — 가운데 가장 높은 동작대, 양옆 금호대·빙정대 — 를 지붕 덮인 구름다리(각도)가 잇는다.
// 판축 흙 대와 긴 정면 계단, 대 위의 곧은 기와지붕 3층 누각, 용마루 위에 날개를 편 청동 참새.
func tongqueD60(m *Mesh, civ *CivData, pc RGB) {
	earth := hexc(0xbc9c70)
	hn := &hanD60{col: hexc(0x8a2a20), wall: hexc(0xe6dcc4), lat: hexc(0x2a2018), tile: hexc(0x4a4c54), eave: hexc(0x2a2420), ridge: hexc(0x3a3c44)}
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.05, .05, 0, 4.95, 4.95, .03, hexc(0xa8966e), hexc(0xac9a72))
	// 성벽(대 사이)
	m.Begin(1)
	for _, x := range [][2]float64{{.9, 1.35}, {3.65, 4.1}} {
		earthTaperD60(m, [4]float64{x[0], 1.9, x[1], 2.6}, [4]float64{x[0], 1.98, x[1], 2.52}, .03, .66, earth.Scale(.95))
		m.SetMat(MatMud)
		for k := 0; k < 3; k++ {
			xx := x[0] + .06 + .14*float64(k)
			m.Box(xx, 2.46, .66, xx+.08, 2.52, .74, earth.Scale(.9), earth)
		}
	}
	// 양옆 대(금호대·빙정대)와 그 위 전각
	for i, x0 := range []float64{.12, 4.05} {
		m.Begin(2)
		earthTaperD60(m, [4]float64{x0, 1.5, x0 + .83, 3.0}, [4]float64{x0 + .08, 1.58, x0 + .75, 2.92}, .03, .86, earth)
		hn.body(m, x0+.2, 1.8, x0+.63, 2.7, .86, .3, 1, 3, false)
		m.Begin(3)
		hn.hip(m, x0+.06, 1.66, x0+.77, 2.84, 1.14, .26)
		m.SetMat(MatCut)
		stairD60(m, x0+.415, 2.92, 0, 1, .03, .86, .7, .3, 8, earth.Scale(.9))
		railD60(m, rectD60(x0+.1, 1.6, x0+.73, 2.9), .86, .08, 5, hn.col)
		_ = i
	}
	// 가운데 동작대: 두 단 흙 대
	m.Begin(4)
	earthTaperD60(m, [4]float64{1.3, 1.05, 3.7, 3.75}, [4]float64{1.44, 1.19, 3.56, 3.61}, .03, 1.1, earth)
	earthTaperD60(m, [4]float64{1.78, 1.5, 3.22, 3.2}, [4]float64{1.84, 1.56, 3.16, 3.14}, 1.1, 1.42, earth.Scale(1.04))
	m.SetMat(MatCut)
	stairD60(m, 2.5, 3.6, 0, 1, .03, 1.1, 1.15, .62, 13, hexc(0xa8a092))
	stairD60(m, 2.5, 3.14, 0, 1, 1.1, 1.42, .3, .5, 4, hexc(0xa8a092))
	// 계단 양옆 난간 벽
	for _, sd := range []float64{-1, 1} {
		x := 2.5 + sd*.34
		m.SetMat(MatMud)
		m.Face(earth.Scale(.9), v3(x, 3.6, 1.1), v3(x, 4.75, .03), v3(x, 4.75, .2), v3(x, 3.6, 1.24))
		m.Face(earth.Scale(.8), v3(x+sd*.05, 3.6, 1.1), v3(x+sd*.05, 4.75, .03), v3(x+sd*.05, 4.75, .2), v3(x+sd*.05, 3.6, 1.24))
		m.Face(earth, v3(x, 3.6, 1.24), v3(x, 4.75, .2), v3(x+sd*.05, 4.75, .2), v3(x+sd*.05, 3.6, 1.24))
	}
	// 아랫단 둘레의 모서리 누각과 낮은 난간
	m.Begin(5)
	railD60(m, rectD60(1.47, 1.22, 3.53, 3.58), 1.1, .09, 9, hn.col)
	for _, p := range [][2]float64{{1.66, 3.36}, {3.34, 3.36}, {3.34, 1.42}} {
		hn.body(m, p[0]-.14, p[1]-.14, p[0]+.14, p[1]+.14, 1.1, .24, 1, 1, false)
		hn.pent(m, [4]float64{p[0] - .26, p[1] - .26, p[0] + .26, p[1] + .26}, [4]float64{p[0] - .01, p[1] - .01, p[0] + .01, p[1] + .01}, 1.32, .2)
	}
	railD60(m, rectD60(1.86, 1.58, 3.14, 3.12), 1.42, .08, 7, hn.col)
	// 아랫단 뒤쪽 행랑(대 위 백여 칸 집을 줄여 나타냄)
	hn.body(m, 1.5, 1.24, 3.1, 1.46, 1.1, .22, 6, 1, false)
	hn.gable(m, 1.44, 1.16, 3.16, 1.54, 1.32, .12, true)
	hn.body(m, 1.48, 1.6, 1.7, 3.0, 1.1, .22, 1, 5, false)
	hn.gable(m, 1.4, 1.54, 1.78, 3.06, 1.32, .12, false)
	// 대 위 3층 누각
	const tcx, tcy = 2.5, 2.36
	z := 1.42
	hw, hd := .58, .52
	for k := 0; k < 3; k++ {
		m.Begin(6 + k*2)
		ht := .4 - .04*float64(k)
		hn.body(m, tcx-hw, tcy-hd, tcx+hw, tcy+hd, z, ht, 5-k*2+ternI(k == 2, 2, 0), 3, k == 0)
		z += ht
		bracketD60(m, rectD60(tcx-hw, tcy-hd, tcx+hw, tcy+hd), rectD60(tcx-hw-.06, tcy-hd-.06, tcx+hw+.06, tcy+hd+.06), z, z+.05, 5, hn.eave, hn.col, hn.wall)
		z += .05
		m.Begin(7 + k*2)
		if k < 2 {
			nw, nd := hw-.14, hd-.13
			hn.pent(m, [4]float64{tcx - hw - .24, tcy - hd - .24, tcx + hw + .24, tcy + hd + .24}, [4]float64{tcx - nw - .02, tcy - nd - .02, tcx + nw + .02, tcy + nd + .02}, z-.03, .14)
			z += .1
			railD60(m, rectD60(tcx-nw-.08, tcy-nd-.08, tcx+nw+.08, tcy+nd+.08), z-.01, .08, 5, hn.col)
			hw, hd = nw, nd
		} else {
			z = hn.hip(m, tcx-hw-.26, tcy-hd-.26, tcx+hw+.26, tcy+hd+.26, z-.03, .34)
		}
	}
	// 청동 참새: 날개를 펴고 남쪽을 본다
	m.Begin(13)
	m.SetMat(MatMetal)
	bz := hexc(0xb8904a)
	m.Rod(v3(tcx, tcy, z-.04), v3(tcx, tcy, z+.12), .016, .012, 4, bz.Scale(.8))
	bzz := z + .16
	m.Ellipsoid(v3(tcx, tcy-.12, bzz), v3(tcx, tcy+.1, bzz+.05), .06, 7, bz)
	m.Rod(v3(tcx, tcy+.07, bzz+.04), v3(tcx, tcy+.14, bzz+.13), .028, .022, 5, bz)
	m.Sphere(tcx, tcy+.15, bzz+.15, .035, 6, bz)
	m.Face(bz.Scale(.9), v3(tcx, tcy+.17, bzz+.16), v3(tcx, tcy+.24, bzz+.13), v3(tcx, tcy+.17, bzz+.13))
	for _, sd := range []float64{-1, 1} {
		m.Face(bz.Scale(1.05), v3(tcx, tcy+.06, bzz+.05), v3(tcx+sd*.3, tcy-.02, bzz+.2), v3(tcx+sd*.26, tcy-.14, bzz+.15), v3(tcx, tcy-.08, bzz+.04))
		m.Face(bz.Scale(.85), v3(tcx+sd*.3, tcy-.02, bzz+.2), v3(tcx+sd*.36, tcy-.1, bzz+.24), v3(tcx+sd*.26, tcy-.14, bzz+.15))
	}
	m.Face(bz.Scale(.9), v3(tcx-.05, tcy-.1, bzz+.02), v3(tcx+.05, tcy-.1, bzz+.02), v3(tcx+.09, tcy-.27, bzz+.1), v3(tcx-.09, tcy-.27, bzz+.1))
	// 구름다리(각도): 가운데 대에서 양옆 대로 비스듬히 내려가는 지붕 덮인 다리
	m.Begin(14)
	for _, sd := range []float64{-1, 1} {
		xa, xb := 2.5+sd*1.06, 2.5+sd*1.62
		za, zb := 1.1, .86
		m.SetMat(MatPlank)
		m.Face(hexc(0x6a4a30), v3(xa, 2.12, za), v3(xb, 2.12, zb), v3(xb, 2.4, zb), v3(xa, 2.4, za))
		m.Face(hexc(0x4a3220), v3(xa, 2.4, za), v3(xb, 2.4, zb), v3(xb, 2.4, zb-.04), v3(xa, 2.4, za-.04))
		for _, y := range []float64{2.12, 2.4} {
			m.Face(hn.col, v3(xa, y, za+.06), v3(xb, y, zb+.06), v3(xb, y, zb+.085), v3(xa, y, za+.085))
			for k := 0; k <= 2; k++ {
				t := float64(k) / 2
				x, zz := xa+(xb-xa)*t, za+(zb-za)*t
				m.Rod(v3(x, y, zz), v3(x, y, zz+.26), .012, .012, 4, hn.col)
			}
		}
		m.Rod(v3((xa+xb)/2, 2.26, .66), v3((xa+xb)/2, 2.26, (za+zb)/2), .02, .02, 4, hexc(0x4a3220))
		m.SetMat(MatTile)
		up := v3(0, 0, .26)
		r0, r1 := v3(xa, 2.26, za+.1).Add(up), v3(xb, 2.26, zb+.1).Add(up)
		m.Face(hn.tile, v3(xa, 2.06, za).Add(up), v3(xb, 2.06, zb).Add(up), r1, r0)
		m.Face(hn.tile.Scale(.95), v3(xa, 2.46, za).Add(up), v3(xb, 2.46, zb).Add(up), r1, r0)
	}
	// 깃발
	m.Begin(15)
	m.SetMat(MatCloth)
	m.Flag(1.56, 3.5, 1.1, .7, pc)
	m.Flag(3.44, 3.5, 1.1, .7, pc)
}

// ---- 오: 누각 ----

// wuTowerD60: 오나라 누각(가칭, 추정). 무창 사산의 초기 황학루(223, 손권이 세운 망루)를 떠올리되
// 꼴은 한·삼국 시대 도기 누각(도루)과 오의 혼병 장식을 따랐다: 네모 평면 5층, 층마다 두공으로 내민 평좌 난간과
// 곧은 기와 차양, 흰 벽에 붉은 칠 골조와 살창, 꼭대기 우진각 용마루의 새, 담을 두른 마당과 쌍궐 문.
func wuTowerD60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.35
	hn := &hanD60{col: hexc(0xa83a2a), wall: hexc(0xeadfcc), lat: hexc(0x2a2018), tile: hexc(0x4c4642), eave: hexc(0x7a2a1a), ridge: hexc(0x3a3430)}
	stone := hexc(0xa29a8a)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.05, .05, 0, 4.95, 4.95, .03, hexc(0x9c8c6e), hexc(0xa09072))
	m.SetMat(MatCut)
	m.Box(2.2, 3.4, .03, 2.8, 4.95, .038, stone, stone.Scale(1.05))
	// 담과 쌍궐 문, 앞 모서리 망대
	m.Begin(1)
	eaFenceRect(m, 0, .6, .5, 4.4, 4.3, .46, .09, .62, hn.wall, hn.tile, false)
	for _, sd := range []float64{-1, 1} {
		que(m, cx+sd*.42, 4.3, .24, .24, .78, hexc(0xd8ccb4), hn.tile, false)
	}
	m.SetMat(MatPlank)
	m.Box(cx-.3, 4.27, .62, cx+.3, 4.33, .68, hn.col, hn.col)
	for _, p := range [][2]float64{{.6, 4.3}, {4.4, 4.3}, {4.4, .5}} {
		hn.body(m, p[0]-.16, p[1]-.16, p[0]+.16, p[1]+.16, .03, .62, 1, 1, false)
		hn.pent(m, [4]float64{p[0] - .27, p[1] - .27, p[0] + .27, p[1] + .27}, [4]float64{p[0] - .01, p[1] - .01, p[0] + .01, p[1] + .01}, .63, .2)
	}
	// 기단
	m.Begin(2)
	stoneBaseD60(m, cx-1.0, cy-1.0, cx+1.0, cy+1.0, .03, .24, stone)
	stairD60(m, cx, cy+1.0, 0, 1, .03, .24, .26, .56, 4, stone)
	// 다섯 층
	z := .24
	w := .64
	for k := 0; k < 5; k++ {
		m.Begin(3 + k*2)
		ht := ternF(k == 0, .52, .44-.02*float64(k))
		hn.body(m, cx-w, cy-w, cx+w, cy+w, z, ht, ternI(k < 2, 3, 2)+ternI(k == 0, 0, 0), ternI(k < 2, 3, 2), k == 0)
		z += ht
		// 모서리 두공(한 말 세 되): 귀에서 비스듬히 내민다
		bracketD60(m, rectD60(cx-w, cy-w, cx+w, cy+w), rectD60(cx-w-.07, cy-w-.07, cx+w+.07, cy+w+.07), z, z+.06, 4, hn.eave.Scale(.7), hn.col, hn.wall)
		m.SetMat(MatPlank)
		for _, d := range [][2]float64{{1, 1}, {-1, 1}, {1, -1}} {
			m.Rod(v3(cx+d[0]*w, cy+d[1]*w, z-.02), v3(cx+d[0]*(w+.2), cy+d[1]*(w+.2), z+.05), .022, .018, 4, hn.col)
		}
		z += .06
		m.Begin(4 + k*2)
		if k < 4 {
			nw := w - .075
			hn.pent(m, [4]float64{cx - w - .3, cy - w - .3, cx + w + .3, cy + w + .3}, [4]float64{cx - nw - .04, cy - nw - .04, cx + nw + .04, cy + nw + .04}, z-.03, .15)
			z += .11
			// 평좌: 내민 마루와 빗살 난간
			m.SetMat(MatPlank)
			bw := nw + .13
			m.Box(cx-bw, cy-bw, z-.015, cx+bw, cy+bw, z+.01, hn.col.Scale(.7), hexc(0x8a6a48))
			railD60(m, rectD60(cx-bw, cy-bw, cx+bw, cy+bw), z+.01, .1, 4, hn.col)
			m.SetMat(MatFlat)
			for _, sd := range sidesD60(rectD60(cx-bw, cy-bw, cx+bw, cy+bw)) {
				if !sd.vis() {
					continue
				}
				for i := 0; i < 4; i++ {
					u0, u1 := float64(i)/4, float64(i+1)/4
					m.Face(hn.col, sd.p(u0, z+.04, .001), sd.p(u0+.02, z+.04, .001), sd.p(u1, z+.1, .001), sd.p(u1-.02, z+.1, .001))
					m.Face(hn.col, sd.p(u1, z+.04, .001), sd.p(u1-.02, z+.04, .001), sd.p(u0, z+.1, .001), sd.p(u0+.02, z+.1, .001))
				}
			}
			w = nw
		} else {
			z = hn.hip(m, cx-w-.3, cy-w-.12, cx+w+.3, cy+w+.12, z-.03, .32)
		}
	}
	// 용마루 위의 새(황학)와 혼병식 작은 새들
	m.Begin(14)
	m.SetMat(MatMetal)
	gd := hexc(0xd0a848)
	m.Rod(v3(cx, cy, z-.03), v3(cx, cy, z+.1), .012, .01, 4, gd.Scale(.8))
	m.Ellipsoid(v3(cx-.09, cy, z+.11), v3(cx+.07, cy, z+.15), .045, 6, gd)
	m.Rod(v3(cx+.05, cy, z+.14), v3(cx+.11, cy, z+.27), .016, .012, 4, gd)
	m.Face(gd, v3(cx+.1, cy, z+.28), v3(cx+.2, cy, z+.25), v3(cx+.1, cy, z+.25))
	for _, sd := range []float64{-1, 1} {
		m.Face(gd.Scale(1.05), v3(cx+.04, cy, z+.14), v3(cx-.04, cy+sd*.2, z+.24), v3(cx-.12, cy+sd*.16, z+.19), v3(cx-.07, cy, z+.13))
	}
	// 2층 난간에 건 깃발
	m.Begin(15)
	m.SetMat(MatCloth)
	m.Flag(1.75, 4.3, .03, 1.2, pc)
	m.Flag(3.25, 4.3, .03, 1.2, pc)
}
