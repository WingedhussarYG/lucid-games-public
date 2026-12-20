package main

import "math"

// 6.0.0 대기념물 세밀화 — 묶음 F: 아스텍·마야·잉카·마푸체·무이스카·고조선·상·야마토·락비엣.
// 실제 유적의 평면·단 수·계단·재질·색을 기준으로 다시 짰다(wonders60-f.md에 근거 정리).

func init() {
	wonderFine60["mexica"] = aztecsWonderF60
	wonderFine60["maya_cities"] = mayansWonderF60
	wonderFine60["tawantin"] = incasWonderF60
	wonderFine60["arauco"] = mapucheWonderF60
	wonderFine60["zipa"] = muiscaWonderF60
	wonderFine60["gojoseon"] = chosonWonderF60
	wonderFine60["yinshang"] = shangWonderF60
	wonderFine60["yamato_court"] = yamatoWonderF60
	wonderFine60["aulac"] = lacVietWonderF60
}

// ---- 공용 도우미 ----

// hashF60: 번호마다 고정된 난수(0~1). 바위·말뚝의 들쭉날쭉함에 쓴다
func hashF60(i int) float64 {
	s := math.Sin(float64(i)*12.9898+78.233) * 43758.5453
	return s - math.Floor(s)
}

// talusF60: 윗면이 네 변에서 in만큼 들어간 네모 단(경사 벽, 바닥면 생략)
func talusF60(m *Mesh, x0, y0, x1, y1, z0, z1, in float64, side, top RGB) {
	defer m.primBegin().primEnd()
	a := [4]V3{v3(x0, y0, z0), v3(x1, y0, z0), v3(x1, y1, z0), v3(x0, y1, z0)}
	b := [4]V3{v3(x0+in, y0+in, z1), v3(x1-in, y0+in, z1), v3(x1-in, y1-in, z1), v3(x0+in, y1-in, z1)}
	m.Face(top, b[0], b[1], b[2], b[3])
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		m.Face(side, a[i], a[j], b[j], b[i])
	}
}

// talusFaceF60: talusF60 단의 +y 면(front) 또는 +x 면의 네 꼭짓점(왼쪽 아래부터 시계 반대 방향)
func talusFaceF60(x0, y0, x1, y1, z0, z1, in float64, front bool) (a, b, c, d V3) {
	if front {
		return v3(x0, y1, z0), v3(x1, y1, z0), v3(x1-in, y1-in, z1), v3(x0+in, y1-in, z1)
	}
	return v3(x1, y1, z0), v3(x1, y0, z0), v3(x1-in, y0+in, z1), v3(x1-in, y1-in, z1)
}

// decalF60: 면 a·b·c·d 위 (u0, v0)~(u1, v1) 자리에 살짝 띄운 색 조각을 붙인다
func decalF60(m *Mesh, col RGB, a, b, c, d V3, u0, v0, u1, v1 float64) {
	n := b.Sub(a).Cross(d.Sub(a)).Norm()
	if n.Dot(viewDir) < 0 {
		n = n.Mul(-1)
	}
	n = n.Mul(.012)
	p := func(u, v float64) V3 { return lerp3(lerp3(a, b, u), lerp3(d, c, u), v).Add(n) }
	m.Face(col, p(u0, v0), p(u1, v0), p(u1, v1), p(u0, v1))
}

// dotF60: 면 a·b·c·d 위 (u, v)에 반지름 r의 둥근 점
func dotF60(m *Mesh, col RGB, a, b, c, d V3, u, v, r float64) {
	n := b.Sub(a).Cross(d.Sub(a)).Norm()
	if n.Dot(viewDir) < 0 {
		n = n.Mul(-1)
	}
	e1 := b.Sub(a).Norm()
	e2 := n.Cross(e1).Norm()
	o := lerp3(lerp3(a, b, u), lerp3(d, c, u), v).Add(n.Mul(.013))
	var pts []V3
	for i := 0; i < 6; i++ {
		s, co := math.Sincos(2 * math.Pi * float64(i) / 6)
		pts = append(pts, o.Add(e1.Mul(co*r)).Add(e2.Mul(s*r)))
	}
	m.Face(col, pts...)
}

// prismXF60: (y, z) 볼록 단면을 x0~x1로 밀어 낸 기둥(난간·경사 벽)
func prismXF60(m *Mesh, x0, x1 float64, prof [][2]float64, side, cap RGB) {
	defer m.primBegin().primEnd()
	n := len(prof)
	p0, p1 := make([]V3, n), make([]V3, n)
	for i, q := range prof {
		p0[i], p1[i] = v3(x0, q[0], q[1]), v3(x1, q[0], q[1])
	}
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		m.Face(side, p0[i], p0[j], p1[j], p1[i])
	}
	m.Face(cap, p0...)
	m.Face(cap, p1...)
}

// prismYF60: (x, z) 볼록 단면을 y0~y1로 밀어 낸 기둥
func prismYF60(m *Mesh, y0, y1 float64, prof [][2]float64, side, cap RGB) {
	defer m.primBegin().primEnd()
	n := len(prof)
	p0, p1 := make([]V3, n), make([]V3, n)
	for i, q := range prof {
		p0[i], p1[i] = v3(q[0], y0, q[1]), v3(q[0], y1, q[1])
	}
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		m.Face(side, p0[i], p0[j], p1[j], p1[i])
	}
	m.Face(cap, p0...)
	m.Face(cap, p1...)
}

// rboxF60: (cx, cy)를 중심으로 ang만큼 돌린 상자. hl·hw는 길이·폭의 절반
func rboxF60(m *Mesh, cx, cy, ang, hl, hw, z0, z1 float64, side, top RGB) {
	defer m.primBegin().primEnd()
	dx, dy := math.Cos(ang), math.Sin(ang)
	p := func(u, v, z float64) V3 { return v3(cx+dx*u-dy*v, cy+dy*u+dx*v, z) }
	c := [4][2]float64{{-hl, -hw}, {hl, -hw}, {hl, hw}, {-hl, hw}}
	m.Face(top, p(c[0][0], c[0][1], z1), p(c[1][0], c[1][1], z1), p(c[2][0], c[2][1], z1), p(c[3][0], c[3][1], z1))
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		m.Face(side, p(c[i][0], c[i][1], z0), p(c[j][0], c[j][1], z0), p(c[j][0], c[j][1], z1), p(c[i][0], c[i][1], z1))
	}
}

// bandF60: 점 수가 같은 두 윤곽 사이를 잇는 띠(closed면 끝과 처음도 잇는다)
func bandF60(m *Mesh, a, b []V3, c RGB, closed bool) {
	defer m.primBegin().primEnd()
	n := len(a)
	for i := 0; i < n; i++ {
		j := i + 1
		if j == n {
			if !closed {
				break
			}
			j = 0
		}
		m.Face(c, a[i], a[j], b[j], b[i])
	}
}

// rockF60: 울퉁불퉁한 바윗덩이. 바닥 중심 (cx, cy, z0), 반지름 rx·ry, 높이 h. flat이 클수록 윗면이 넓다
func rockF60(m *Mesh, cx, cy, z0, rx, ry, h, flat float64, n, seed int, c RGB) {
	defer m.primBegin().primEnd()
	prof := [][2]float64{{0, 1.04}, {.3, 1.0}, {.72, .86 + .1*flat}, {1, .45 + .45*flat}}
	rings := make([][]V3, len(prof))
	for k, pr := range prof {
		rings[k] = make([]V3, n)
		for i := 0; i < n; i++ {
			a := 2 * math.Pi * (float64(i) + .5*hashF60(seed*17+i)) / float64(n)
			j := (.84 + .3*hashF60(seed*31+i*7)) * (.95 + .1*hashF60(seed*53+i*11+k*5))
			zz := z0 + h*pr[0]*(.9+.2*hashF60(seed*71+i*13+k))
			if k == 0 {
				zz = z0
			}
			rings[k][i] = v3(cx+math.Cos(a)*rx*pr[1]*j, cy+math.Sin(a)*ry*pr[1]*j, zz)
		}
	}
	for k := 1; k < len(prof); k++ {
		for i := 0; i < n; i++ {
			j := (i + 1) % n
			m.Face(c.Scale(.9+.2*hashF60(seed*7+i*3+k*19)), rings[k-1][i], rings[k-1][j], rings[k][j], rings[k][i])
		}
	}
	top := rings[len(prof)-1]
	ctr := v3(cx, cy, z0+h*1.02)
	for i := 0; i < n; i++ {
		m.Face(c.Scale(1+.1*hashF60(seed*3+i*5)), top[i], top[(i+1)%n], ctr)
	}
}

// stairYF60: +y 면을 오르는 계단. 발치 yf(높이 z0)에서 yt(높이 z1)까지 n단, 단마다 zb까지 채운다
func stairYF60(m *Mesh, x0, x1, yf, yt, zb, z0, z1 float64, n int, c RGB) {
	for i := 0; i < n; i++ {
		ya := yf + (yt-yf)*float64(i)/float64(n)
		yb := yf + (yt-yf)*float64(i+1)/float64(n)
		zt := z0 + (z1-z0)*float64(i+1)/float64(n)
		m.Box(x0, yb, zb, x1, ya, zt, c.Scale(.86), c.Scale(ternF(i%2 == 0, 1, .95)))
	}
}

// brazierF60: 모래시계 꼴 화로와 불꽃
func brazierF60(m *Mesh, x, y, z, s float64, c RGB) {
	old := m.SetMat(MatCut)
	m.Lathe(x, y, z, s, [][2]float64{{0, s * .42}, {.35, s * .22}, {.6, s * .26}, {1, s * .5}}, 8, c, true)
	m.SetMat(MatFlat)
	f := s * .5
	m.Glow(hexc(0xffb040), v3(x-f*.7, y, z+s), v3(x+f*.7, y, z+s), v3(x, y, z+s+f*1.7))
	m.Glow(hexc(0xff7a2a), v3(x, y-f*.7, z+s), v3(x, y+f*.7, z+s), v3(x, y, z+s+f*1.4))
	m.SetMat(old)
}

// ---- 아스텍: 테노치티틀란 대신전 ----

// aztecsWonderF60: 테노치티틀란 대신전(우에이 테오칼리, 템플로 마요르).
// 서쪽을 보는 네 단 경사 기단, 이중 난간으로 나뉜 쌍둥이 계단과 난간 발치의 뱀 머리, 위쪽이 가팔라지는 난간 끝,
// 꼭대기 북쪽의 틀랄록 신전(흰 바탕 푸른 줄)과 남쪽의 우이칠로포치틀리 신전(붉은 바탕 흰 점), 착몰·희생석·화로,
// 계단 발치의 코욜사우키 원반. 신전 지붕 높이와 채색은 고문서 그림과 박물관 복원 모형을 따른 추정이다.
func aztecsWonderF60(m *Mesh, civ *CivData, pc RGB) {
	stucco, stone := hexc(0xdcd3bb), hexc(0xb4a88f)
	red, blue, white, dark := hexc(0xb0342a), hexc(0x2c6cb4), hexc(0xece6d6), hexc(0x241c18)
	// 광장 바닥과 큰 기단(앞에 낮은 계단)
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(.1, .1, 0, 4.9, 4.9, .05, stone.Scale(.8), stone.Scale(.92))
	m.Box(.32, .18, .05, 4.68, 4.68, .22, stone.Scale(.95), stone.Scale(1.05))
	for i := 0; i < 2; i++ {
		f := float64(i)
		m.Box(.5, 4.68+.07*f, .05, 4.5, 4.75+.07*f, .165-.057*f, stone.Scale(.9), stone)
	}

	// 네 단 경사 기단: 단마다 위에 얇은 돌림띠와 좁은 통로
	m.Begin(1)
	const tiers = 4
	const z0, th, step, slope = .22, .52, .23, .16
	for i := 0; i < tiers; i++ {
		f := step * float64(i)
		x0, y0, x1, y1 := .55+f, .3+f, 4.45-f, 3.85-f
		za := z0 + th*float64(i)
		m.SetMat(MatPlaster)
		c := stucco.Scale(1 - .02*float64(i%2))
		talusF60(m, x0, y0, x1, y1, za, za+th, slope, c, stucco.Scale(1.04))
		m.SetMat(MatCut)
		m.Box(x0+slope-.025, y0+slope-.025, za+th-.05, x1-slope+.025, y1-slope+.025, za+th+.004, stone, stone.Scale(1.08))
	}
	top := z0 + th*tiers // 2.30

	// 쌍둥이 계단(한 덩어리로 놓고 난간이 둘로 나눈다)
	const sx0, sx1, yf, yt = 1.40, 3.60, 4.42, 3.00
	m.Begin(2)
	m.SetMat(MatCut)
	stairYF60(m, sx0+.1, sx1-.1, yf, yt, z0, z0, top, 40, stone.Scale(1.06))
	// 난간: 아래는 계단과 같은 기울기, 위 5분의 1은 거의 곧게 선다
	m.SetMat(MatPlaster)
	yk, zk := yt+.2*(yf-yt), z0+.8*(top-z0)+.07
	for _, b := range [][2]float64{{sx0, sx0 + .13}, {2.39, 2.61}, {sx1 - .13, sx1}} {
		prismXF60(m, b[0], b[1], [][2]float64{{yf + .05, z0}, {yf + .05, z0 + .13}, {yk, zk}, {yk, z0}}, stucco, stucco.Scale(.94))
		prismXF60(m, b[0], b[1], [][2]float64{{yk, z0}, {yk, zk}, {yk - .12, top + .1}, {yt - .02, top + .1}, {yt - .02, z0}}, stucco, stucco.Scale(.94))
		// 난간 끝 테두리(붉은 띠)
		m.SetMat(MatFlat)
		m.Box(b[0]-.01, yt-.03, top+.1, b[1]+.01, yk-.1, top+.135, red.Scale(.9), red)
		m.SetMat(MatPlaster)
	}
	// 난간 발치의 뱀 머리(채색 석조)
	m.Begin(3)
	for _, x := range []float64{sx0 + .065, 2.44, 2.56, sx1 - .065} {
		w := .06
		y := yf + .05
		m.SetMat(MatCut)
		green := hexc(0x4f8a62)
		m.Box(x-w, y, z0+.07, x+w, y+.2, z0+.16, green, green.Scale(1.1))              // 위턱·머리
		m.Box(x-w, y, z0, x+w, y+.16, z0+.035, green.Scale(.9), green)                 // 아래턱
		m.Box(x-w*.8, y, z0+.16, x+w*.8, y+.09, z0+.2, hexc(0xd8b040), hexc(0xe0c050)) // 깃털 볏
		m.SetMat(MatFlat)
		m.Box(x-w*.7, y, z0+.035, x+w*.7, y+.13, z0+.07, red, red) // 벌린 입
		m.Box(x-w-.004, y+.12, z0+.11, x+w+.004, y+.16, z0+.145, white, white)
		m.Box(x-w*.9, y+.17, z0+.035, x+w*.9, y+.185, z0+.07, white, white) // 송곳니
	}

	// 꼭대기 쌍둥이 신전
	shrine := func(x0, x1 float64, tlaloc bool) {
		const y0, y1 = 1.25, 2.2
		z := top
		accent := ternRGB(tlaloc, blue, red)
		m.Begin(2)
		m.SetMat(MatPlaster)
		m.Box(x0-.05, y0-.05, z, x1+.05, y1+.08, z+.06, stucco.Scale(.92), stucco)
		m.Box(x0, y0, z+.06, x1, y1, z+.56, white, white)
		m.Box(x0-.045, y0-.045, z+.56, x1+.045, y1+.045, z+.62, stucco, stucco.Scale(1.05))
		// 문과 문설주, 상인방 위 색 띠
		xm := (x0 + x1) / 2
		m.SetMat(MatFlat)
		m.Face(dark, v3(xm-.2, y1+.012, z+.06), v3(xm+.2, y1+.012, z+.06), v3(xm+.2, y1+.012, z+.43), v3(xm-.2, y1+.012, z+.43))
		m.Box(x0-.012, y0-.012, z+.45, x1+.012, y1+.014, z+.55, accent, accent)
		for _, s := range []float64{-1, 1} {
			m.Box(xm+s*.23-.03, y1, z+.06, xm+s*.23+.03, y1+.03, z+.45, accent.Scale(.85), accent)
		}
		// 높은 지붕(위로 조금 좁아진다)
		const in = .09
		rx0, ry0, rx1, ry1, rz0, rz1 := x0-.02, y0-.02, x1+.02, y1+.02, z+.62, z+1.34
		roofC := ternRGB(tlaloc, white, red)
		m.SetMat(MatPlaster)
		talusF60(m, rx0, ry0, rx1, ry1, rz0, rz1, in, roofC, roofC.Scale(.92))
		m.Begin(3)
		m.SetMat(MatFlat)
		for _, front := range []bool{true, false} {
			a, b, c, d := talusFaceF60(rx0, ry0, rx1, ry1, rz0, rz1, in, front)
			if tlaloc {
				// 비를 뜻하는 푸른 세로 줄과 아래 띠
				decalF60(m, blue, a, b, c, d, 0, 0, 1, .16)
				for k := 0; k < 5; k++ {
					u := .1 + .2*float64(k)
					decalF60(m, blue, a, b, c, d, u-.045, .24, u+.045, .94)
				}
				for k := 0; k < 6; k++ {
					dotF60(m, white, a, b, c, d, .1+.16*float64(k), .08, .028)
				}
			} else {
				// 붉은 바탕에 흰 점(해골·별)과 검은 아래 띠
				decalF60(m, dark, a, b, c, d, 0, 0, 1, .16)
				for k := 0; k < 6; k++ {
					dotF60(m, white, a, b, c, d, .1+.16*float64(k), .08, .028)
				}
				for r := 0; r < 3; r++ {
					for k := 0; k < 5; k++ {
						u := .14 + .18*float64(k) + ternF(r%2 == 1, .09, 0)
						if u > .93 {
							continue
						}
						dotF60(m, white, a, b, c, d, u, .34+.24*float64(r), .036)
					}
				}
			}
		}
		// 지붕 마루의 돌 장식(알메나)
		m.SetMat(MatPlaster)
		ax0, ay0, ax1, ay1 := rx0+in, ry0+in, rx1-in, ry1-in
		m.Box(ax0-.02, ay0-.02, rz1, ax1+.02, ay1+.02, rz1+.04, accent, accent.Scale(1.1))
		ac := ternRGB(tlaloc, white, hexc(0xe8dcc0))
		for k := 0; k < 5; k++ {
			t := (float64(k) + .5) / 5
			x := ax0 + (ax1-ax0)*t
			y := ay0 + (ay1-ay0)*t
			for _, yy := range []float64{ay0, ay1} {
				m.Box(x-.045, yy-.03, rz1+.04, x+.045, yy+.03, rz1+.13, ac, ac)
				m.Box(x-.025, yy-.03, rz1+.13, x+.025, yy+.03, rz1+.18, ac, ac)
			}
			for _, xx := range []float64{ax0, ax1} {
				m.Box(xx-.03, y-.045, rz1+.04, xx+.03, y+.045, rz1+.13, ac, ac)
				m.Box(xx-.03, y-.025, rz1+.13, xx+.03, y+.025, rz1+.18, ac, ac)
			}
		}
	}
	shrine(1.47, 2.42, true)
	shrine(2.58, 3.53, false)

	// 신전 앞: 착몰(틀랄록)과 희생석(우이칠로포치틀리), 화로
	m.Begin(3)
	m.SetMat(MatCut)
	m.Box(1.83, 2.52, top, 2.07, 2.62, top+.06, red, red.Scale(1.1))
	m.Box(1.83, 2.52, top+.06, 1.9, 2.62, top+.13, blue, blue)
	m.Box(2.0, 2.52, top+.06, 2.07, 2.62, top+.11, hexc(0xd8b040), hexc(0xd8b040))
	m.Box(3.0, 2.5, top, 3.1, 2.66, top+.12, hexc(0x3a4a40), hexc(0x4a5a50))
	for _, p := range [][3]float64{{1.52, 2.86, top}, {3.48, 2.86, top}, {.95, 4.3, z0}, {4.05, 4.3, z0}} {
		brazierF60(m, p[0], p[1], p[2], .2, hexc(0xc8b89a))
	}
	// 기단 벽에 박힌 돌 못(클라보)
	m.SetMat(MatFlat)
	for i := 0; i < tiers; i++ {
		f := step * float64(i)
		za := z0 + th*float64(i)
		for _, front := range []bool{true, false} {
			a, b, c, d := talusFaceF60(.55+f, .3+f, 4.45-f, 3.85-f, za, za+th, slope, front)
			nd := 9 - i
			for k := 0; k < nd; k++ {
				u := (float64(k) + .5) / float64(nd)
				if front && u > .2 && u < .8 {
					continue // 계단 뒤
				}
				dotF60(m, stone.Scale(.8), a, b, c, d, u, .42+.2*float64(k%2), .028)
			}
		}
	}
	// 큰 기단 위에 누운 뱀(계단 양옆)과 깃대잡이 석상
	for _, sgn := range []float64{-1, 1} {
		xs := 2.5 + sgn*1.62
		green := hexc(0x4f8a62)
		m.SetMat(MatCut)
		for k := 0; k < 9; k++ {
			y := 3.98 + .07*float64(k)
			x := xs + .05*math.Sin(float64(k)*1.3)
			m.Box(x-.045, y, z0, x+.045, y+.075, z0+.06+.02*float64(k%2), green.Scale(.9+.1*float64(k%2)), green)
		}
		m.Box(xs-.065, 4.61, z0, xs+.065, 4.67, z0+.13, green, hexc(0xd8b040))
		m.SetMat(MatFlat)
		m.Box(xs-.05, 4.655, z0+.02, xs+.05, 4.675, z0+.06, red, red)
	}
	m.SetMat(MatCut)
	for i, x := range []float64{1.2, 1.32, 3.68, 3.8} {
		y := 4.3 + .1*float64(i%2)
		m.Box(x-.04, y-.035, z0, x+.04, y+.035, z0+.16, stone.Scale(.9), stone)
		m.Box(x-.032, y-.03, z0+.16, x+.032, y+.03, z0+.22, stone, stone.Scale(1.1))
		m.Rod(v3(x, y+.04, z0+.1), v3(x, y+.04, z0+.42), .008, .008, 3, hexc(0x6a4a2a))
		m.SetMat(MatCloth)
		m.Face(white, v3(x, y+.04, z0+.42), v3(x+.09, y+.04, z0+.4), v3(x+.09, y+.04, z0+.3), v3(x, y+.04, z0+.32))
		m.SetMat(MatCut)
	}
	// 광장 모서리의 작은 제단(해골 띠)
	m.SetMat(MatPlaster)
	talusF60(m, .42, 4.0, .9, 4.5, z0, z0+.2, .03, stucco, stucco.Scale(1.04))
	m.SetMat(MatFlat)
	{
		a, b, c, d := talusFaceF60(.42, 4.0, .9, 4.5, z0, z0+.2, .03, true)
		decalF60(m, red, a, b, c, d, 0, .25, 1, .75)
		for k := 0; k < 5; k++ {
			dotF60(m, white, a, b, c, d, .1+.2*float64(k), .5, .028)
		}
		a, b, c, d = talusFaceF60(.42, 4.0, .9, 4.5, z0, z0+.2, .03, false)
		decalF60(m, red, a, b, c, d, 0, .25, 1, .75)
		for k := 0; k < 5; k++ {
			dotF60(m, white, a, b, c, d, .1+.2*float64(k), .5, .028)
		}
	}
	// 코욜사우키 원반(남쪽 계단 발치)
	m.SetMat(MatCut)
	m.Cylinder(3.04, 4.56, z0, .025, .12, 12, hexc(0xc89a80))
	m.SetMat(MatFlat)
	m.Cylinder(3.04, 4.56, z0+.026, .004, .07, 8, hexc(0xd8b060))
	// 기단 모서리의 종이 깃발
	for _, x := range []float64{.5, 4.5} {
		m.SetMat(MatPlank)
		m.Rod(v3(x, 4.5, z0), v3(x, 4.5, z0+1.0), .016, .012, 5, hexc(0x6a4a2a))
		m.SetMat(MatCloth)
		m.Face(pc, v3(x, 4.5, z0+.98), v3(x, 4.2, z0+.94), v3(x, 4.2, z0+.66), v3(x, 4.5, z0+.7))
		m.Face(white, v3(x, 4.5, z0+.7), v3(x, 4.2, z0+.66), v3(x, 4.26, z0+.56), v3(x, 4.5, z0+.6))
	}
}

// ---- 마야: 티칼 1호 신전 ----

// mayansWonderF60: 티칼 1호 신전(대재규어 신전).
// 모서리를 들여 쌓은 가파른 아홉 단(단마다 아래 들임띠와 위 경사 돌림), 난간 없는 외줄 계단, 꼭대기의 문 하나짜리 신전과
// 뒤쪽에 솟은 높은 지붕 장식(크레스테리아: 앉은 왕의 부조), 앞 광장의 비석·둥근 제단 줄. 붉은 칠은 원래 모습의 추정이다.
func mayansWonderF60(m *Mesh, civ *CivData, pc RGB) {
	lime := hexc(0xcbc4ad)
	shade := lime.Scale(.7)
	redP := hexc(0xb4553c)
	dark := hexc(0x221a16)
	// 회반죽을 바른 광장
	m.Begin(0)
	m.SetMat(MatPlaster)
	m.Box(.15, .15, 0, 4.85, 4.85, .06, hexc(0xa9a28c), hexc(0xc4bda6))

	// 아홉 단: 두 덩어리를 십자로 겹쳐 모서리를 들인다
	m.Begin(1)
	const n = 9
	const bx0, by0, bx1, by1 = 1.0, .62, 4.0, 3.62
	const th, st = .29, .082
	z := .06
	for i := 0; i < n; i++ {
		f := st * float64(i)
		cn := .16 - .009*float64(i)
		col := lime.Scale(1 - .03*float64(i%2))
		m.SetMat(MatStone)
		for k := 0; k < 2; k++ {
			x0, y0, x1, y1 := bx0+f, by0+f, bx1-f, by1-f
			if k == 0 {
				y0, y1 = y0+cn, y1-cn
			} else {
				x0, x1 = x0+cn, x1-cn
			}
			m.Box(x0+.035, y0+.035, z, x1-.035, y1-.035, z+th*.36, shade, shade)
			talusF60(m, x0, y0, x1, y1, z+th*.36, z+th, .045, col, col.Scale(1.06))
			// 단 윗머리의 돌림띠
			m.Box(x0+.03, y0+.03, z+th-.04, x1-.03, y1-.03, z+th+.003, col.Scale(1.05), col.Scale(1.1))
			// 빗물 자국(석회암의 검은 얼룩)
			if k == 1 {
				om := m.SetMat(MatFlat)
				a, b, c, d := talusFaceF60(x0, y0, x1, y1, z+th*.36, z+th, .045, true)
				for j := 0; j < 4; j++ {
					u := .08 + .28*float64(j) + .1*hashF60(i*7+j)
					if u > .36 && u < .64 {
						continue
					}
					decalF60(m, col.Scale(.72), a, b, c, d, u, .0, u+.03+.03*hashF60(i+j*3), .5+.4*hashF60(i*3+j))
				}
				m.SetMat(om)
			} else {
				om := m.SetMat(MatFlat)
				a, b, c, d := talusFaceF60(x0, y0, x1, y1, z+th*.36, z+th, .045, false)
				for j := 0; j < 4; j++ {
					u := .1 + .22*float64(j) + .1*hashF60(i*5+j+40)
					decalF60(m, col.Scale(.72), a, b, c, d, u, .0, u+.03+.03*hashF60(i+j*3+9), .5+.4*hashF60(i*3+j+20))
				}
				m.SetMat(om)
			}
		}
		z += th
	}
	top := z // 2.67

	// 외줄 계단
	m.Begin(2)
	m.SetMat(MatCut)
	yt := by1 - st*n - .045 + .02
	stairYF60(m, 2.14, 2.86, 4.52, yt, .06, .06, top, 54, lime.Scale(1.04))
	m.SetMat(MatStone)
	for _, x := range []float64{2.09, 2.86} {
		prismXF60(m, x, x+.05, [][2]float64{{4.58, .06}, {4.58, .14}, {yt, top + .03}, {yt, .06}}, lime.Scale(.94), lime.Scale(.9))
	}

	// 꼭대기 신전: 낮은 덧기단, 문 하나, 경사진 윗벽
	m.SetMat(MatPlaster)
	m.Box(1.82, 1.5, top, 3.18, 2.8, top+.12, lime, lime.Scale(1.05))
	stairYF60(m, 2.3, 2.7, 2.86, 2.76, top, top, top+.12, 3, lime)
	zt := top + .12
	wallC := redP.Mix(lime, .25)
	m.Box(1.9, 1.56, zt, 3.1, 2.5, zt+.34, wallC, wallC)
	m.Box(1.87, 1.53, zt+.34, 3.13, 2.53, zt+.39, lime, lime)
	talusF60(m, 1.89, 1.55, 3.11, 2.51, zt+.39, zt+.74, .08, wallC, lime.Scale(.95))
	m.Box(1.95, 1.61, zt+.74, 3.05, 2.45, zt+.78, lime, lime)
	m.Begin(3)
	m.SetMat(MatFlat)
	m.Face(dark, v3(2.36, 2.512, zt), v3(2.64, 2.512, zt), v3(2.64, 2.512, zt+.27), v3(2.36, 2.512, zt+.27))
	m.SetMat(MatPlank)
	m.Box(2.32, 2.5, zt+.27, 2.68, 2.52, zt+.31, hexc(0x5a3a22), hexc(0x5a3a22)) // 사포딜라 나무 상인방
	// 윗벽 띠 장식(가면 자리)
	m.SetMat(MatFlat)
	{
		a, b, c, d := talusFaceF60(1.89, 1.55, 3.11, 2.51, zt+.39, zt+.74, .08, true)
		for k := 0; k < 3; k++ {
			u := .2 + .3*float64(k)
			decalF60(m, lime, a, b, c, d, u-.08, .2, u+.08, .8)
			decalF60(m, redP.Scale(.7), a, b, c, d, u-.035, .35, u+.035, .65)
		}
		a, b, c, d = talusFaceF60(1.89, 1.55, 3.11, 2.51, zt+.39, zt+.74, .08, false)
		for k := 0; k < 2; k++ {
			u := .3 + .4*float64(k)
			decalF60(m, lime, a, b, c, d, u-.09, .2, u+.09, .8)
		}
	}

	// 지붕 장식(크레스테리아): 뒤쪽에 세 층으로 좁아지며 솟는다
	m.Begin(2)
	m.SetMat(MatStone)
	zc := zt + .78
	type stg struct{ x0, y0, x1, y1, h, in float64 }
	stages := []stg{{1.98, 1.62, 3.02, 2.28, .5, .05}, {2.07, 1.68, 2.93, 2.2, .36, .05}, {2.2, 1.75, 2.8, 2.1, .2, .04}}
	for k, s := range stages {
		c := redP.Mix(lime, .35+.1*float64(k))
		talusF60(m, s.x0, s.y0, s.x1, s.y1, zc, zc+s.h, s.in, c, lime)
		a, b, cc, d := talusFaceF60(s.x0, s.y0, s.x1, s.y1, zc, zc+s.h, s.in, true)
		om := m.SetMat(MatFlat)
		switch k {
		case 0: // 앉은 왕: 몸통·팔·무릎
			decalF60(m, lime.Scale(1.04), a, b, cc, d, .36, .3, .64, 1)
			decalF60(m, lime.Scale(1.04), a, b, cc, d, .22, .08, .78, .34)
			decalF60(m, lime.Scale(.92), a, b, cc, d, .06, .1, .16, .9)
			decalF60(m, lime.Scale(.92), a, b, cc, d, .84, .1, .94, .9)
		case 1: // 머리와 깃털 머리 장식
			decalF60(m, lime.Scale(1.04), a, b, cc, d, .4, 0, .6, .5)
			decalF60(m, lime.Scale(1.04), a, b, cc, d, .2, .5, .8, .72)
			decalF60(m, lime.Scale(.92), a, b, cc, d, .08, .15, .2, .85)
			decalF60(m, lime.Scale(.92), a, b, cc, d, .8, .15, .92, .85)
		case 2:
			decalF60(m, lime.Scale(1.04), a, b, cc, d, .3, .15, .7, .8)
		}
		// 옆면의 세로 홈(속이 빈 방)
		a, b, cc, d = talusFaceF60(s.x0, s.y0, s.x1, s.y1, zc, zc+s.h, s.in, false)
		decalF60(m, dark.Scale(1.6), a, b, cc, d, .42, .2, .58, .8)
		m.SetMat(om)
		zc += s.h
	}

	// 광장의 비석과 둥근 제단 줄
	m.Begin(3)
	for i := 0; i < 16; i++ {
		x := 1.05 + .3*float64(i%4)
		if i%8 >= 4 {
			x += 1.75
		}
		y := 4.3 + .12*hashF60(i*5)
		if i >= 8 {
			// 북쪽 아크로폴리스 쪽 줄(오른쪽 가장자리)
			x, y = 4.42+.1*hashF60(i*5), .9+.42*float64(i-8)
		}
		h := .3 + .1*hashF60(i*3+1)
		m.SetMat(MatCut)
		c := lime.Scale(.84 + .1*hashF60(i))
		m.Box(x-.07, y-.03, .06, x+.07, y+.03, .06+h, c, c)
		m.Box(x-.05, y-.03, .06+h, x+.05, y+.03, .06+h+.04, c, c)
		m.SetMat(MatFlat)
		m.Face(redP.Mix(lime, .5), v3(x-.045, y+.042, .12), v3(x+.045, y+.042, .12), v3(x+.045, y+.042, .04+h), v3(x-.045, y+.042, .04+h))
		m.SetMat(MatCut)
		m.Cylinder(x, y+ternF(i >= 8, 0, .2), .06, .05, .075, 10, c.Scale(1.05))
	}
	// 신전 앞 덧기단 모서리의 깃발
	for _, s := range []float64{-1, 1} {
		x := 2.5 + s*.6
		m.SetMat(MatPlank)
		m.Rod(v3(x, 2.72, zt), v3(x, 2.72, zt+.55), .012, .01, 4, hexc(0x5a3a22))
		m.SetMat(MatCloth)
		m.Face(pc, v3(x, 2.72, zt+.53), v3(x+.15, 2.72, zt+.53), v3(x+.15, 2.72, zt+.26), v3(x, 2.72, zt+.26))
	}
}

// ---- 잉카: 마추픽추 태양의 신전 ----

// incasWonderF60: 마추픽추 태양의 신전(토레온).
// 자연 화강암 바위 위에 안으로 기운 정밀 석축을 반원으로 두른 탑(지붕 없음), 동지·하지 해돋이를 받는 사다리꼴 창 둘,
// 곧은 벽의 큰 사다리꼴 문(뱀의 문)과 안쪽 벽감, 탑 안의 깎은 바위 제단, 바위 밑 왕릉 굴과 층계 꼴 흰 돌,
// 둘레의 계단식 밭(안데네스)과 돌계단, 이추 풀 지붕의 맞배 집. 집 지붕은 잉카 때 모습의 추정이다.
func incasWonderF60(m *Mesh, civ *CivData, pc RGB) {
	ashlar, field, rock := hexc(0xbdb8aa), hexc(0x9f9684), hexc(0x8d887e)
	grass := hexc(0x7c9a50)
	ichu := hexc(0xb09a62)
	dark := hexc(0x1e1a16)
	// 계단식 밭: 막돌 축대와 풀 덮인 윗면
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .05, grass.Scale(.8), grass.Scale(.92))
	var tz float64
	for k := 0; k < 3; k++ {
		e := 4.72 - .34*float64(k)
		tz = .05 + .28*float64(k+1)
		m.SetMat(MatStone)
		m.Box(.14, .14, tz-.28, e, e, tz, field.Scale(1-.03*float64(k)), field.Scale(1.05))
		m.SetMat(MatGround)
		m.Face(grass.Scale(1-.04*float64(k)), v3(.2, .2, tz+.012), v3(e-.07, .2, tz+.012), v3(e-.07, e-.07, tz+.012), v3(.2, e-.07, tz+.012))
		// 축대에 박아 낸 디딤돌(뜬 계단)
		m.SetMat(MatCut)
		for j := 0; j < 4; j++ {
			y := 1.2 + .12*float64(j) + .9*float64(k)
			m.Box(e, y, tz-.25+.06*float64(j), e+.09, y+.1, tz-.22+.06*float64(j), field.Scale(1.1), field.Scale(1.2))
		}
	}
	top := tz // 0.89
	// 밭을 가로지르는 돌계단(+y 쪽)과 낮은 옆벽
	m.Begin(1)
	m.SetMat(MatCut)
	stairYF60(m, .72, 1.1, 4.86, 4.02, .05, .05, top, 14, ashlar)
	m.SetMat(MatStone)
	for _, x := range []float64{.64, 1.1} {
		prismXF60(m, x, x+.08, [][2]float64{{4.9, .05}, {4.9, .17}, {4.02, top + .12}, {4.02, .05}}, field, field.Scale(.9))
	}

	// 자연 바위와 그 위의 탑
	const cx, cy = 2.78, 2.78
	m.SetMat(MatRock)
	rockF60(m, cx, cy, top, 1.2, 1.2, .62, .8, 13, 4, rock)
	rockF60(m, cx+1.0, cy-.55, top, .4, .3, .3, .3, 7, 9, rock.Scale(.95))
	rockF60(m, cx-.75, cy+.95, top, .3, .26, .22, .3, 7, 12, rock.Scale(1.04))
	const wz0, wz1 = 1.36, 2.5
	const rb, rt, thk = .92, .85, .13
	const mid = math.Pi / 4
	const half = 116 * math.Pi / 180
	rad := func(z float64) float64 { return rb + (rt-rb)*(z-wz0)/(wz1-wz0) }
	pt := func(a, z, dr float64) V3 {
		r := rad(z) + dr
		return v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, z)
	}
	m.Begin(2)
	m.SetMat(MatCut)
	const seg = 26
	func() {
		defer m.primBegin().primEnd()
		for i := 0; i < seg; i++ {
			a0 := mid - half + 2*half*float64(i)/seg
			a1 := mid - half + 2*half*float64(i+1)/seg
			c := ashlar.Scale(1 - .03*float64(i%2))
			// 바깥·안·윗면. 가운데 높이에서 한 번 꺾어 줄눈 층을 보인다
			for b := 0; b < 4; b++ {
				za, zb := wz0+(wz1-wz0)*float64(b)/4, wz0+(wz1-wz0)*float64(b+1)/4
				m.Face(c.Scale(1+.03*float64((b+i)%2)), pt(a0, za, 0), pt(a1, za, 0), pt(a1, zb, 0), pt(a0, zb, 0))
			}
			m.Face(c.Scale(.9), pt(a0, wz0, -thk), pt(a1, wz0, -thk), pt(a1, wz1, -thk), pt(a0, wz1, -thk))
			m.Face(ashlar.Scale(1.1), pt(a0, wz1, 0), pt(a1, wz1, 0), pt(a1, wz1, -thk), pt(a0, wz1, -thk))
		}
	}()
	// 곧은 벽(반원의 두 끝을 잇는다)
	pa, pb := pt(mid-half, wz0, -thk/2), pt(mid+half, wz0, -thk/2)
	wc := lerp3(pa, pb, .5)
	wang := math.Atan2(pb.Y-pa.Y, pb.X-pa.X)
	whl := pb.Sub(pa).Len()/2 + .03
	rboxF60(m, wc.X, wc.Y, wang, whl, thk/2, wz0, wz1, ashlar.Scale(.97), ashlar.Scale(1.1))
	// 탑 안의 깎은 바위 제단
	m.SetMat(MatRock)
	rockF60(m, cx+.12, cy+.12, wz0, .52, .46, .42, .5, 8, 21, rock.Scale(1.08))

	// 사다리꼴 창과 벽감
	m.Begin(3)
	m.SetMat(MatFlat)
	trap := func(a, z, w, h, dr float64) {
		wb, wt := w/2/rb, w*.78/2/rb
		m.Face(dark, pt(a-wb, z, dr), pt(a+wb, z, dr), pt(a+wt, z+h, dr), pt(a-wt, z+h, dr))
	}
	for _, a := range []float64{mid + .72, mid - .72} {
		trap(a, 1.82, .22, .32, .014)
		// 창 둘레의 돌 돌기
		m.SetMat(MatCut)
		for _, d := range [][2]float64{{-.19, 1.8}, {.19, 1.8}, {-.17, 2.16}, {.17, 2.16}} {
			q := pt(a+d[0], d[1], .0)
			m.Box(q.X-.022, q.Y-.022, q.Z, q.X+.022, q.Y+.022, q.Z+.04, ashlar.Scale(1.08), ashlar.Scale(1.15))
		}
		m.SetMat(MatFlat)
	}
	// 곧은 벽 안쪽: 큰 문과 벽감 넷
	wd := v3(math.Cos(wang), math.Sin(wang), 0)
	wn := v3(math.Cos(mid), math.Sin(mid), 0).Mul(thk/2 + .014)
	niche := func(u, z, w, h float64) {
		o := wc.Add(wn)
		m.Face(dark, o.Add(wd.Mul(u-w/2)).Add(v3(0, 0, z)).Sub(v3(0, 0, wc.Z)), o.Add(wd.Mul(u+w/2)).Add(v3(0, 0, z)).Sub(v3(0, 0, wc.Z)),
			o.Add(wd.Mul(u+w*.39)).Add(v3(0, 0, z+h)).Sub(v3(0, 0, wc.Z)), o.Add(wd.Mul(u-w*.39)).Add(v3(0, 0, z+h)).Sub(v3(0, 0, wc.Z)))
	}
	niche(0, 1.75, .26, .5)
	for _, u := range []float64{-.52, -.28, .28, .52} {
		niche(u, 2.0, .13, .24)
	}

	// 바위 밑 왕릉 굴: 정밀 석축 벽과 세모 굴 입구, 층계 꼴로 깎은 흰 돌
	m.Begin(2)
	m.SetMat(MatCut)
	ca := mid + 1.0
	gx, gy := cx+math.Cos(ca)*1.14, cy+math.Sin(ca)*1.14
	rboxF60(m, gx, gy, ca+math.Pi/2, .36, .07, top, top+.5, ashlar, ashlar.Scale(1.1))
	m.SetMat(MatFlat)
	gd := v3(math.Cos(ca+math.Pi/2), math.Sin(ca+math.Pi/2), 0)
	go0 := v3(gx+math.Cos(ca)*.084, gy+math.Sin(ca)*.084, top)
	m.Face(dark, go0.Add(gd.Mul(-.2)), go0.Add(gd.Mul(.2)), go0.Add(gd.Mul(.02)).Add(v3(0, 0, .42)), go0.Add(gd.Mul(-.14)).Add(v3(0, 0, .3)))
	m.SetMat(MatMarble)
	for k := 0; k < 3; k++ {
		o := go0.Add(gd.Mul(-.18 + .09*float64(k))).Add(v3(math.Cos(ca)*.04, math.Sin(ca)*.04, 0))
		rboxF60(m, o.X, o.Y, ca+math.Pi/2, .045, .05, top, top+.07+.07*float64(k), hexc(0xe2ddd0), hexc(0xf0ece0))
	}

	// 샘 계단: 층층이 떨어지는 돌 물받이 넷(돌계단 옆)
	m.Begin(2)
	for k := 0; k < 4; k++ {
		y := 4.62 - .2*float64(k)
		zf := .05 + (top-.05)*(4.86-y)/.84
		m.SetMat(MatCut)
		m.Box(1.22, y-.08, .05, 1.46, y+.08, zf+.02, ashlar.Scale(.95), ashlar)
		m.Box(1.22, y-.08, zf+.02, 1.27, y+.08, zf+.1, ashlar, ashlar)
		m.Box(1.41, y-.08, zf+.02, 1.46, y+.08, zf+.1, ashlar, ashlar)
		m.Box(1.27, y-.08, zf+.02, 1.41, y-.04, zf+.14, ashlar, ashlar)
		m.SetMat(MatFlat)
		m.Face(hexc(0x6a9ab0), v3(1.27, y-.04, zf+.035), v3(1.41, y-.04, zf+.035), v3(1.41, y+.08, zf+.035), v3(1.27, y+.08, zf+.035))
		m.Glow(hexc(0xcfe6f0), v3(1.325, y-.036, zf+.035), v3(1.355, y-.036, zf+.035), v3(1.355, y-.036, zf+.12), v3(1.325, y-.036, zf+.12))
	}
	// 밭과 뜰에 박힌 바위, 이추 풀 포기
	m.Begin(1)
	for i := 0; i < 8; i++ {
		t := .5 + 3.6*hashF60(i*7+3)
		k := i % 3
		e := 4.72 - .34*float64(k) - .17
		x, y := e, t
		if i%2 == 0 {
			x, y = t, e
		}
		if x > .6 && x < 1.5 && y > 3.8 {
			continue // 계단·샘 자리
		}
		zz := .05 + .28*float64(k)
		if k == 0 {
			x, y = x+.02, y+.02
		}
		m.SetMat(MatRock)
		rockF60(m, x, y, zz, .09+.05*hashF60(i), .08, .1+.05*hashF60(i*3), .3, 6, i+70, rock.Scale(1.05))
	}
	m.SetMat(MatLeaf)
	for i := 0; i < 10; i++ {
		a := 2 * math.Pi * hashF60(i*11+5)
		r := 1.28 + .12*hashF60(i*3)
		x, y := cx+math.Cos(a)*r, cy+math.Sin(a)*r
		if x > 4.0 || y > 4.0 || x < .3 || y < .3 || (x < 1.5 && y > 1.9) {
			continue
		}
		m.Cone(x, y, top+.01, .11, .05, 5, hexc(0xa8a45a))
	}

	// 맞배 집(왼쪽: 2층 높이의 '공주의 집', 오른쪽 뒤: 작은 집): 막돌 벽과 가파른 이추 지붕
	house := func(x0, y0, x1, y1, h float64) {
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(x0, y0, top, x1, y1, top+h, field.Scale(1.05), field)
		m.Begin(2)
		eaRoof(m, &eaRoofP{form: eaGable, o: .07, pitch: 1.3, sag: .05, roof: ichu, eave: ichu.Scale(.75), gable: field.Scale(1.05), ridgeH: .03, mat: MatThatch}, x0, y0, x1, y1, top+h)
		m.Begin(3)
		m.SetMat(MatFlat)
		tw := func(px, py float64, alongX bool, z, w, hh float64) {
			var d V3
			if alongX {
				d = v3(1, 0, 0)
				py += .013
			} else {
				d = v3(0, 1, 0)
				px += .013
			}
			o := v3(px, py, top+z)
			m.Face(dark, o.Add(d.Mul(-w/2)), o.Add(d.Mul(w/2)), o.Add(d.Mul(w*.38)).Add(v3(0, 0, hh)), o.Add(d.Mul(-w*.38)).Add(v3(0, 0, hh)))
		}
		if y1-y0 > x1-x0 {
			for _, y := range []float64{y0 + .28, (y0 + y1) / 2, y1 - .28} {
				tw(x1, y, false, .04, .16, h*.62)
			}
			tw((x0+x1)/2, y1, true, h*.35, .12, h*.4)
			tw((x0+x1)/2, y1, true, h+.12, .1, .16)
		} else {
			for _, x := range []float64{x0 + .28, (x0 + x1) / 2, x1 - .28} {
				tw(x, y1, true, .04, .16, h*.62)
			}
			tw(x1, (y0+y1)/2, false, h*.35, .12, h*.4)
		}
	}
	house(.36, 2.05, 1.36, 3.75, .62)
	house(2.3, .34, 3.86, 1.18, .46)
	// 탑과 집을 잇는 낮은 담
	m.Begin(1)
	m.SetMat(MatStone)
	m.Box(1.36, 2.3, top, 1.9, 2.44, top+.4, field, field.Scale(1.08))
	// 문 옆에 건 천
	m.Begin(3)
	m.SetMat(MatCloth)
	m.Face(pc, v3(1.373, 3.42, top+.12), v3(1.373, 3.6, top+.12), v3(1.373, 3.6, top+.5), v3(1.373, 3.42, top+.5))
}

// ---- 마푸체: 체마물 언덕 ----

// camF60: 화면 가로(u, 오른쪽 +)·화면 앞뒤(v, 앞쪽 +) 좌표를 (cx, cy) 기준 세계 좌표로 옮긴다
func camF60(cx, cy, u, v float64) (float64, float64) {
	return cx + (u+v)*math.Sqrt2/2, cy + (v-u)*math.Sqrt2/2
}

// chemamullF60: 체마물(나무 사람) 하나. 굵은 통나무에 넓적한 얼굴, 곧은 코와 가는 눈, 가슴 앞에 모은 팔을 새긴다.
// 남자상은 납작한 모자를 쓰고 여자상은 둥근 머리에 가슴을 새긴다. ang은 얼굴이 보는 방향
func chemamullF60(m *Mesh, x, y, z, h, r, ang float64, female bool, wood RGB) {
	fx, fy := math.Cos(ang), math.Sin(ang)
	rx, ry := -fy, fx
	at := func(f, s, zz float64) V3 { return v3(x+fx*f+rx*s, y+fy*f+ry*s, z+zz) }
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	pale := wood.Mix(hexc(0xc8b89a), .35)
	// 몸통·어깨·목·머리(한 통나무)
	m.Lathe(x, y, z, h, [][2]float64{{0, r * .9}, {.5, r}, {.63, r * 1.04}, {.67, r * .62}, {.71, r * .6}, {.76, r * 1.02}, {.9, r * 1.06}, {.94, r * .96}}, 9, wood, true)
	if female {
		m.Dome(x, y, z+h*.94, r*.96, h*.06, 9, wood.Scale(1.05))
		for _, s := range []float64{-1, 1} {
			p := at(r*.86, s*r*.42, h*.5)
			m.Sphere(p.X, p.Y, p.Z, r*.3, 5, pale)
		}
	} else {
		m.Cylinder(x, y, z+h*.94, h*.012, r*1.3, 9, wood.Scale(.85))
		m.Cylinder(x, y, z+h*.952, h*.05, r*.8, 9, wood.Scale(.92))
	}
	// 깎아 낸 납작한 얼굴
	m.SetMat(MatFlat)
	f0 := r * 1.07
	m.Face(pale, at(f0, -r*.5, h*.77), at(f0, r*.5, h*.77), at(f0, r*.62, h*.83), at(f0, r*.5, h*.915), at(f0, -r*.5, h*.915), at(f0, -r*.62, h*.83))
	dk := wood.Scale(.35)
	for _, s := range []float64{-1, 1} {
		m.Face(dk, at(f0+.012, s*r*.14, h*.855), at(f0+.012, s*r*.46, h*.855), at(f0+.012, s*r*.46, h*.872), at(f0+.012, s*r*.14, h*.872))
	}
	m.Face(dk, at(f0+.012, -r*.22, h*.79), at(f0+.012, r*.22, h*.79), at(f0+.012, r*.22, h*.803), at(f0+.012, -r*.22, h*.803))
	m.Rod(at(f0, 0, h*.815), at(f0+r*.1, 0, h*.895), r*.13, r*.09, 4, pale.Scale(.92))
	// 눈썹 마루
	m.Rod(at(f0, -r*.5, h*.89), at(f0, r*.5, h*.89), r*.07, r*.07, 4, pale.Scale(.85))
	// 돋을새김 팔: 어깨에서 내려와 배 앞에서 손을 모은다
	m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		sh, el, ha := at(r*.55, s*r*.9, h*.6), at(r*.62, s*r*.86, h*.4), at(r*1.0, s*r*.18, h*.36)
		m.Rod(sh, el, r*.2, r*.18, 4, pale.Scale(.9))
		m.Rod(el, ha, r*.18, r*.16, 4, pale.Scale(.9))
	}
}

// araucariaF60: 아라우카리아(페우엔). 곧고 긴 줄기 끝에 위로 휜 가지가 우산처럼 층층이 돌려난다
func araucariaF60(m *Mesh, x, y, z, h float64, seed int) {
	old := m.SetMat(MatBark)
	defer m.SetMat(old)
	m.Rod(v3(x, y, z), v3(x, y, z+h), h*.035, h*.018, 6, hexc(0x5a4a3c))
	m.SetMat(MatLeaf)
	g := hexc(0x2f5a34)
	for k := 0; k < 4; k++ {
		zz := z + h*(.6+.115*float64(k))
		L := h * (.26 - .045*float64(k))
		nb := 7 - k
		for i := 0; i < nb; i++ {
			a := 2*math.Pi*(float64(i)+.5*float64(k%2))/float64(nb) + .9*hashF60(seed+k)
			dx, dy := math.Cos(a), math.Sin(a)
			p0 := v3(x, y, zz)
			p1 := v3(x+dx*L*.7, y+dy*L*.7, zz-L*.08)
			p2 := v3(x+dx*L, y+dy*L, zz+L*.3)
			c := g.Scale(.9 + .2*hashF60(seed*7+i+k*5))
			m.Rod(p0, p1, h*.022, h*.03, 4, c)
			m.Rod(p1, p2, h*.03, h*.012, 4, c.Scale(1.1))
		}
	}
	m.Cone(x, y, z+h*.97, h*.1, h*.05, 5, g.Scale(1.1))
}

// mapucheWonderF60: 마푸체 묘지 언덕의 체마물(나무 사람) 무리.
// 로블레(참나무) 통나무를 깎은 2~4 m 장승: 넓적한 얼굴과 곧은 코, 가슴 앞에 모은 팔, 남자상의 납작한 모자.
// 해 뜨는 쪽을 보고 선 크고 작은 상들, 마치의 층계 기둥 레웨와 카넬로 가지·깃발, 아라우카리아 나무.
func mapucheWonderF60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.5
	const H, flat = .72, .44
	grass := hexc(0x71924a)
	rEdge := func(a float64) float64 { return 2.32 * (1 + .035*math.Sin(3*a+1) + .025*math.Sin(5*a+.4)) }
	prof := func(t float64) float64 {
		if t <= flat {
			return H * (1 - .06*t/flat)
		}
		u := (t - flat) / (1 - flat)
		return H * .94 * (.5 + .5*math.Cos(math.Pi*u))
	}
	hz := func(x, y float64) float64 {
		d := math.Hypot(x-cx, y-cy)
		t := d / rEdge(math.Atan2(y-cy, x-cx))
		if t >= 1 {
			return .04
		}
		return .04 + prof(t)
	}
	// 풀 덮인 언덕
	m.Begin(0)
	m.SetMat(MatGround)
	ts := []float64{0, .22, flat, .56, .68, .8, .91, 1}
	const n = 30
	func() {
		defer m.primBegin().primEnd()
		p := func(i, k int) V3 {
			a := 2 * math.Pi * float64(i%n) / n
			r := rEdge(a) * ts[k]
			return v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, .04+prof(ts[k])*ternF(k == len(ts)-1, 0, 1))
		}
		for k := 1; k < len(ts); k++ {
			for i := 0; i < n; i++ {
				c := grass.Scale(.88 + .18*hashF60(i*13+k*7) - .03*float64(k))
				if k == 1 {
					m.Face(c, p(i, 0), p(i, 1), p(i+1, 1))
				} else {
					m.Face(c, p(i, k-1), p(i+1, k-1), p(i+1, k), p(i, k))
				}
			}
		}
	}()
	// 언덕을 오르는 흙길과 통나무 디딤단(앞쪽)
	m.Begin(1)
	dirt := hexc(0xa58c62)
	var pl, pr []V3
	for i := 0; i <= 10; i++ {
		v := .75 + 1.5*float64(i)/10
		u := .12 * math.Sin(float64(i)*.9)
		x0, y0 := camF60(cx, cy, u-.13, v)
		x1, y1 := camF60(cx, cy, u+.13, v)
		pl = append(pl, v3(x0, y0, hz(x0, y0)+.014))
		pr = append(pr, v3(x1, y1, hz(x1, y1)+.014))
		if i%2 == 1 {
			m.SetMat(MatLog)
			m.Rod(pl[i].Add(v3(0, 0, .01)), pr[i].Add(v3(0, 0, .01)), .022, .022, 4, hexc(0x6a5038))
		}
	}
	m.SetMat(MatGround)
	for i := 0; i < 10; i++ {
		m.Face(dirt, pl[i], pr[i], pr[i+1], pl[i+1])
	}

	// 체마물 무리: 뒤에 큰 상, 앞에 작은 상. 모두 앞(해 뜨는 쪽)을 본다
	type st struct {
		u, v, h, r float64
		f          bool
	}
	woods := []RGB{hexc(0x76604c), hexc(0x8a8072), hexc(0x624c3a), hexc(0x7e6e5c)}
	for i, s := range []st{
		{-.78, -.22, 1.45, .1, false}, {-.36, -.46, 1.75, .12, false}, {.06, -.56, 1.98, .135, false}, {.5, -.42, 1.6, .11, true}, {.86, -.16, 1.4, .1, false},
		{-.5, .2, 1.18, .09, true}, {-.06, .08, 1.5, .11, false}, {.4, .26, 1.25, .095, false}, {.78, .42, 1.0, .085, true},
	} {
		x, y := camF60(cx, cy, s.u, s.v)
		m.Begin(2)
		chemamullF60(m, x, y, hz(x, y)-.03, s.h, s.r, math.Pi/4+.5*(hashF60(i*9)-.5), s.f, woods[i%len(woods)])
	}

	// 레웨: 일곱 단을 판 층계 기둥과 꼭대기 얼굴, 카넬로 가지, 깃발
	m.Begin(3)
	rx, ry := camF60(cx, cy, -1.02, .5)
	rz := hz(rx, ry) - .03
	m.SetMat(MatPlank)
	base, tip := v3(rx, ry, rz), v3(rx-.12, ry-.12, rz+1.05)
	m.Rod(base, tip, .11, .09, 8, hexc(0x6e5a46))
	for k := 0; k < 7; k++ {
		p := lerp3(base, tip, .12+.11*float64(k))
		rboxF60(m, p.X+.06, p.Y+.06, math.Pi/4, .035, .075, p.Z-.02, p.Z+.025, hexc(0x4a3a2c), hexc(0x9a8468))
	}
	m.Sphere(tip.X, tip.Y, tip.Z+.07, .1, 7, hexc(0x7a6652))
	m.SetMat(MatLeaf)
	for k := 0; k < 5; k++ {
		a := 2.2 + 1.1*float64(k)
		q := v3(rx-.1+math.Cos(a)*.16, ry-.1+math.Sin(a)*.16, rz)
		t := q.Add(v3(math.Cos(a)*.12, math.Sin(a)*.12, 1.0+.2*hashF60(k)))
		m.Rod(q, t, .012, .008, 4, hexc(0x5a4a34))
		m.Ellipsoid(lerp3(q, t, .55), t.Add(v3(0, 0, .12)), .09, 5, hexc(0x4c8a3e))
	}
	for k, c := range []RGB{hexc(0xf0ece2), pc} {
		fx, fy := camF60(rx, ry, -.2+.42*float64(k), -.22)
		fz := hz(fx, fy)
		m.SetMat(MatPlank)
		m.Rod(v3(fx, fy, fz), v3(fx, fy, fz+1.5), .014, .01, 4, hexc(0xb89a5a))
		m.SetMat(MatCloth)
		m.Face(c, v3(fx, fy, fz+1.48), v3(fx+.2, fy-.2, fz+1.44), v3(fx+.2, fy-.2, fz+1.22), v3(fx, fy, fz+1.26))
	}

	// 아라우카리아와 덤불, 바위
	m.Begin(2)
	for i, t := range [][3]float64{{-1.25, -1.2, 2.5}, {1.3, -1.15, 2.0}, {-1.95, -.2, 1.35}} {
		x, y := camF60(cx, cy, t[0], t[1])
		araucariaF60(m, x, y, hz(x, y)-.03, t[2], i*5+3)
	}
	for i := 0; i < 9; i++ {
		a := 2*math.Pi*hashF60(i*3+2) + float64(i)
		r := 1.55 + .6*hashF60(i*5)
		x, y := cx+math.Cos(a)*r, cy+math.Sin(a)*r
		if math.Abs(math.Mod(a-math.Pi/4+3*math.Pi, 2*math.Pi)-math.Pi) < .35 {
			continue // 길은 비운다
		}
		if i%3 == 0 {
			m.SetMat(MatRock)
			rockF60(m, x, y, hz(x, y)-.02, .11+.05*hashF60(i), .09, .1, .3, 6, i+40, hexc(0x8a867c))
		} else {
			m.SetMat(MatLeaf)
			m.Sphere(x, y, hz(x, y)+.05, .1+.05*hashF60(i*7), 6, hexc(0x4a7a34).Scale(.9+.2*hashF60(i)))
		}
	}
}

// ---- 무이스카: 소가모소 태양 신전 ----

// thatchConeF60: 이엉을 켜켜이 인 원뿔 지붕 한 층. 처마 (r0, z0)에서 (r1, z1)까지 n켜, 켜마다 아랫단이 살짝 내민다
func thatchConeF60(m *Mesh, cx, cy, r0, z0, r1, z1 float64, courses, seg int, c RGB) {
	old := m.SetMat(MatThatch)
	defer m.SetMat(old)
	// 두툼한 처마 끝
	m.Lathe(cx, cy, z0-.07, .07, [][2]float64{{0, r0 - .1}, {1, r0 + .02}}, seg, c.Scale(.6), false)
	for k := 0; k < courses; k++ {
		t0, t1 := float64(k)/float64(courses), float64(k+1)/float64(courses)
		ra, rb := r0+(r1-r0)*t0, r0+(r1-r0)*t1
		za, zb := z0+(z1-z0)*t0, z0+(z1-z0)*t1
		m.Lathe(cx, cy, za, zb-za, [][2]float64{{0, ra + .025}, {1, rb}}, seg, c.Scale(1-.05*float64(k%2)), false)
	}
}

// muiscaHutF60: 무이스카 둥근 집(보이오). 통나무 기둥 사이 갈대 벽과 원뿔 이엉 지붕
func muiscaHutF60(m *Mesh, cx, cy, z, r, wallH, roofH, door float64, thatch RGB) {
	m.SetMat(MatPlank)
	m.Lathe(cx, cy, z, wallH, [][2]float64{{0, r}, {1, r}}, 12, hexc(0xc6ae78), false)
	m.SetMat(MatLog)
	for i := 0; i < 8; i++ {
		a := door + math.Pi/8 + 2*math.Pi*float64(i)/8
		x, y := cx+math.Cos(a)*(r+.01), cy+math.Sin(a)*(r+.01)
		m.Rod(v3(x, y, z), v3(x, y, z+wallH), .028, .028, 5, hexc(0x6a3e28))
	}
	m.SetMat(MatFlat)
	dw := .13 / r
	p := func(a, zz float64) V3 { return v3(cx+math.Cos(a)*(r+.014), cy+math.Sin(a)*(r+.014), z+zz) }
	m.Face(hexc(0x1e1610), p(door-dw, 0), p(door+dw, 0), p(door+dw, wallH*.8), p(door-dw, wallH*.8))
	thatchConeF60(m, cx, cy, r+.16, z+wallH-.04, .03, z+wallH+roofH, 3, 12, thatch)
}

// muiscaWonderF60: 소가모소(수아모스)의 태양 신전.
// 1537년에 불탄 신전을 엘리에세르 실바 셀리스가 발굴 자료로 다시 세운 복원 건물(소가모소 고고학 박물관)이 기준:
// 과야칸 통나무 기둥을 둥글게 세우고 갈대를 엮어 붉은 띠를 그린 벽, 세 층으로 켜켜이 인 높은 원뿔 이엉 지붕과 꼭대기 장대.
// 문 곁의 금판, 둘레 울타리(세르카도)와 문 앞의 붉은 장대, 작은 보이오는 연대기 기록에 따른 추정이다.
func muiscaWonderF60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.5
	const door = math.Pi / 4
	thatch := hexc(0xc2a25a)
	post := hexc(0x6e3a26)
	cane := hexc(0xcab27c)
	gold := hexc(0xe6bc3c)
	// 다진 흙 마당과 신전 바닥(둘레 돌)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Lathe(cx, cy, 0, .06, [][2]float64{{0, 2.4}, {1, 2.36}}, 32, hexc(0xa8946a), true)
	m.Lathe(cx, cy, .06, .09, [][2]float64{{0, 1.62}, {1, 1.58}}, 28, hexc(0xbca87c), true)
	m.SetMat(MatStone)
	m.Lathe(cx, cy, .06, .1, [][2]float64{{0, 1.66}, {1, 1.63}}, 28, hexc(0x9a9484), false)
	m.Lathe(cx, cy, .16, .001, [][2]float64{{0, 1.63}, {1, 1.56}}, 28, hexc(0xa8a292), false)

	// 벽: 갈대를 엮은 벽과 붉은·검은 띠, 바깥 기둥 스물넷
	const z0, wr, wh = .15, 1.22, 1.2
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Lathe(cx, cy, z0, wh, [][2]float64{{0, wr}, {1, wr}}, 24, cane, false)
	m.SetMat(MatFlat)
	m.Lathe(cx, cy, z0+.34, .1, [][2]float64{{0, wr + .008}, {1, wr + .008}}, 24, hexc(0xa03a28), false)
	m.Lathe(cx, cy, z0+.48, .03, [][2]float64{{0, wr + .008}, {1, wr + .008}}, 24, hexc(0x2a201a), false)
	m.Lathe(cx, cy, z0+.8, .05, [][2]float64{{0, wr + .008}, {1, wr + .008}}, 24, hexc(0xa03a28), false)
	// 띠 사이의 마름모 무늬
	wp := func(a, zz, dr float64) V3 { return v3(cx+math.Cos(a)*(wr+dr), cy+math.Sin(a)*(wr+dr), z0+zz) }
	for i := 0; i < 24; i++ {
		a := door + 2*math.Pi*(float64(i)+.5)/24
		if math.Cos(a-math.Pi/4) < -.2 {
			continue // 뒤쪽은 생략
		}
		m.Face(hexc(0x2a201a), wp(a-.05, .64, .012), wp(a, .56, .014), wp(a+.05, .64, .012), wp(a, .72, .014))
	}
	m.SetMat(MatBark)
	for i := 0; i < 24; i++ {
		a := door + 2*math.Pi*(float64(i)+.5)/24
		x, y := cx+math.Cos(a)*(wr+.27), cy+math.Sin(a)*(wr+.27)
		m.Rod(v3(x, y, z0), v3(x, y, z0+wh+.05), .05, .045, 6, post.Scale(.9+.2*hashF60(i)))
	}
	// 문: 굵은 문기둥과 상인방, 양옆의 금판
	m.Begin(2)
	dw := .2 / wr
	for _, s := range []float64{-1, 1} {
		a := door + s*dw
		x, y := cx+math.Cos(a)*(wr+.07), cy+math.Sin(a)*(wr+.07)
		m.Rod(v3(x, y, z0), v3(x, y, z0+.92), .065, .06, 6, post)
	}
	m.Rod(wp(door-dw*1.25, .9, .07), wp(door+dw*1.25, .9, .07), .05, .05, 6, post.Scale(1.1))
	m.SetMat(MatFlat)
	m.Face(hexc(0x1c140e), wp(door-dw, 0, .03), wp(door+dw, 0, .03), wp(door+dw, .86, .03), wp(door-dw, .86, .03))
	m.SetMat(MatMetal)
	for _, s := range []float64{-1, 1} {
		for k := 0; k < 2; k++ {
			o := wp(door+s*(dw+.115), .42+.3*float64(k), .03)
			tx, ty := -math.Sin(door+s*(dw+.115)), math.Cos(door+s*(dw+.115))
			var pts []V3
			for j := 0; j < 8; j++ {
				sn, cs := math.Sincos(2 * math.Pi * float64(j) / 8)
				pts = append(pts, o.Add(v3(tx*cs*.062, ty*cs*.062, sn*.062)))
			}
			m.Face(gold, pts...)
		}
	}

	// 세 층 원뿔 이엉 지붕과 꼭대기 장대
	m.Begin(2)
	thatchConeF60(m, cx, cy, 1.74, z0+wh-.1, 1.02, 2.2, 4, 28, thatch)
	thatchConeF60(m, cx, cy, 1.18, 2.14, .56, 3.08, 4, 28, thatch.Scale(.97))
	thatchConeF60(m, cx, cy, .7, 3.02, .05, 4.02, 4, 24, thatch.Scale(1.03))
	m.Begin(3)
	m.SetMat(MatPlank)
	m.Rod(v3(cx, cy, 3.95), v3(cx, cy, 4.42), .03, .02, 6, post)
	m.SetMat(MatMud)
	m.Lathe(cx, cy, 4.0, .16, [][2]float64{{0, .05}, {.4, .1}, {.8, .07}, {1, .04}}, 8, hexc(0xa8583a), true)
	m.SetMat(MatMetal)
	m.Sphere(cx, cy, 4.45, .045, 6, gold)

	// 둘레 울타리(세르카도): 가는 말뚝과 가로대, 문 앞의 높은 붉은 장대
	m.Begin(1)
	const fr = 2.35
	const nf = 72
	near := func(a, b, w float64) bool {
		return math.Abs(math.Mod(a-b+3*math.Pi, 2*math.Pi)-math.Pi) < w
	}
	var ra, rb []V3
	for i := 0; i <= nf; i++ {
		a := 2 * math.Pi * float64(i) / nf
		x, y := cx+math.Cos(a)*fr, cy+math.Sin(a)*fr
		gap := near(a, door, .3)
		if !gap && i < nf {
			m.SetMat(MatLog)
			h := .36 + .08*hashF60(i*3)
			m.Rod(v3(x, y, .05), v3(x, y, .05+h), .022, .018, 4, hexc(0x7a5a3a).Scale(.9+.2*hashF60(i)))
		}
		if gap {
			if len(ra) > 1 {
				m.SetMat(MatFlat)
				bandF60(m, ra, rb, hexc(0xb8a070), false)
			}
			ra, rb = nil, nil
			continue
		}
		ra = append(ra, v3(x+math.Cos(a)*.024, y+math.Sin(a)*.024, .24))
		rb = append(rb, v3(x+math.Cos(a)*.024, y+math.Sin(a)*.024, .28))
	}
	if len(ra) > 1 {
		m.SetMat(MatFlat)
		bandF60(m, ra, rb, hexc(0xb8a070), false)
	}
	m.Begin(3)
	for _, s := range []float64{-1, 1} {
		a := door + s*.34
		x, y := cx+math.Cos(a)*fr, cy+math.Sin(a)*fr
		m.SetMat(MatPlank)
		m.Rod(v3(x, y, .05), v3(x, y, 2.3), .04, .026, 6, hexc(0xa8382a))
		m.SetMat(MatPlank)
		m.Cylinder(x, y, 1.9, .03, .09, 6, hexc(0x7a5a3a)) // 망대(가비아)
		m.SetMat(MatCloth)
		m.Face(pc, v3(x, y, 2.28), v3(x+s*.22, y-s*.22, 2.24), v3(x+s*.22, y-s*.22, 2.02), v3(x, y, 2.06))
	}
	// 작은 보이오 넷
	for i, a := range []float64{door + 1.42, door - 1.42, door + 2.39, door - 2.39} {
		m.Begin(2)
		muiscaHutF60(m, cx+math.Cos(a)*2.04, cy+math.Sin(a)*2.04, .06, .245, .34, .5, a+math.Pi-ternF(i%2 == 0, .9, -.9), thatch.Scale(.94))
	}
}

// ---- 고조선: 고인돌 제단 ----

// slabF60: 넓적한 덮개돌. 중심 (cx, cy), 반지름 a(x)·b(y), 밑 z0, 두께 h. tilt는 x 방향 기울기
func slabF60(m *Mesh, cx, cy, a, b, z0, h, tilt float64, n, seed int, c RGB) {
	defer m.primBegin().primEnd()
	prof := [][2]float64{{0, .8}, {.38, 1.0}, {.82, .97}, {1, .74}}
	rings := make([][]V3, len(prof))
	for k, pr := range prof {
		rings[k] = make([]V3, n)
		for i := 0; i < n; i++ {
			ang := 2 * math.Pi * (float64(i) + .4*hashF60(seed*19+i)) / float64(n)
			j := (.86 + .24*hashF60(seed*37+i*5)) * (.97 + .06*hashF60(seed*11+i*3+k*7))
			// 모난 덩어리가 되도록 타원을 네모 쪽으로 조금 부풀린다
			sq := 1 / math.Pow(math.Pow(math.Abs(math.Cos(ang)), 3)+math.Pow(math.Abs(math.Sin(ang)), 3), 1./3)
			x := cx + math.Cos(ang)*a*pr[1]*j*sq
			y := cy + math.Sin(ang)*b*pr[1]*j*sq
			rings[k][i] = v3(x, y, z0+h*pr[0]*(.94+.12*hashF60(seed*23+i*7+k))+tilt*(x-cx))
		}
	}
	for k := 1; k < len(prof); k++ {
		for i := 0; i < n; i++ {
			j := (i + 1) % n
			m.Face(c.Scale(.9+.18*hashF60(seed*5+i*3+k*13)), rings[k-1][i], rings[k-1][j], rings[k][j], rings[k][i])
		}
	}
	top := rings[len(prof)-1]
	ctr := v3(cx, cy, z0+h*1.04)
	for i := 0; i < n; i++ {
		m.Face(c.Scale(1.02+.1*hashF60(seed*3+i*5)), top[i], top[(i+1)%n], ctr)
	}
}

// propF60: 기울어 선 굄돌. 밑면 (x0..x1, y±t)에서 위로 가며 lean만큼 y로 쏠린다
func propF60(m *Mesh, x0, x1, y, t, z0, z1, lean float64, seed int, c RGB) {
	defer m.primBegin().primEnd()
	j := func(k int) float64 { return .06 * (hashF60(seed*13+k) - .5) }
	b := [4]V3{v3(x0+j(0), y-t, z0), v3(x1+j(1), y-t, z0), v3(x1+j(2), y+t, z0), v3(x0+j(3), y+t, z0)}
	u := [4]V3{v3(x0+.08+j(4), y-t*.8+lean, z1+j(8)), v3(x1-.1+j(5), y-t*.8+lean, z1+j(9)), v3(x1-.1+j(6), y+t*.8+lean, z1+j(10)), v3(x0+.08+j(7), y+t*.8+lean, z1+j(11))}
	m.Face(c.Scale(1.08), u[0], u[1], u[2], u[3])
	for i := 0; i < 4; i++ {
		k := (i + 1) % 4
		m.Face(c.Scale(.94+.1*hashF60(seed+i)), b[i], b[k], u[k], u[i])
	}
}

// sotdaeF60: 솟대(장대 끝의 나무 새)
func sotdaeF60(m *Mesh, x, y, z, h, ang float64) {
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	wood := hexc(0x7a5e40)
	m.Rod(v3(x, y, z), v3(x, y, z+h), .02, .014, 5, wood)
	dx, dy := math.Cos(ang), math.Sin(ang)
	m.Ellipsoid(v3(x-dx*.09, y-dy*.09, z+h+.03), v3(x+dx*.07, y+dy*.07, z+h+.05), .04, 5, wood.Scale(1.1))
	m.Rod(v3(x+dx*.05, y+dy*.05, z+h+.05), v3(x+dx*.1, y+dy*.1, z+h+.13), .018, .014, 4, wood.Scale(1.1))
	m.Rod(v3(x+dx*.1, y+dy*.1, z+h+.13), v3(x+dx*.17, y+dy*.17, z+h+.11), .014, .004, 4, wood.Scale(.8))
}

// pineF60: 굽은 붉은 줄기의 소나무
func pineF60(m *Mesh, x, y, z, h float64, seed int) {
	old := m.SetMat(MatBark)
	defer m.SetMat(old)
	bark := hexc(0x8a5038)
	bx, by := .12*h*(hashF60(seed)-.5), .12*h*(hashF60(seed+1)-.5)
	p1 := v3(x+bx, y+by, z+h*.5)
	p2 := v3(x-bx*.3, y-by*.3, z+h*.86)
	m.Rod(v3(x, y, z), p1, h*.04, h*.03, 5, bark)
	m.Rod(p1, p2, h*.03, h*.018, 5, bark)
	m.SetMat(MatLeaf)
	g := hexc(0x345e36)
	for k := 0; k < 4; k++ {
		a := 2*math.Pi*float64(k)/4 + hashF60(seed+k*3)*2
		d := h * (.16 + .08*hashF60(seed+k*7))
		c := p2.Add(v3(math.Cos(a)*d, math.Sin(a)*d, h*(-.08+.06*float64(k%2))))
		if k == 3 {
			c = p2.Add(v3(0, 0, h*.06))
		}
		m.Rod(lerp3(p1, p2, .5+.1*float64(k)), c, h*.014, h*.01, 4, bark)
		m.Ellipsoid(c.Add(v3(-h*.14, 0, 0)), c.Add(v3(h*.14, 0, h*.02)), h*.1, 6, g.Scale(.9+.2*hashF60(seed+k)))
	}
}

// chosonWonderF60: 고인돌 제단 — 강화 부근리 탁자식 고인돌이 기준.
// 길이 6.4 m·두께 1.1 m의 넓적한 덮개돌을 한쪽으로 기운 긴 굄돌 둘이 받치고 마구리(막음돌)는 트여 있다.
// 둘레의 돌 두른 제의 터(묘역식 고인돌의 구획석), 선돌, 작은 탁자식·바둑판식 고인돌, 솟대, 청동 검·거울을 올린 제단은
// 다른 청동기 유적(창원 덕천리 묘역, 농경문 청동기의 새)에서 빌린 추정 구성이다.
func chosonWonderF60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.42, 2.42
	grass := hexc(0x7b9450)
	gneiss := hexc(0x9a968a)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .05, grass.Scale(.8), grass)
	// 다진 흙 제의 터와 잔돌 깐 안마당
	m.Lathe(cx, cy, .05, .03, [][2]float64{{0, 2.12}, {1, 2.08}}, 30, hexc(0xb2a27c), true)
	m.SetMat(MatRock)
	m.Lathe(cx, cy, .08, .025, [][2]float64{{0, 1.5}, {1, 1.46}}, 26, hexc(0xb0a892), true)
	// 터를 두른 구획석
	m.Begin(1)
	m.SetMat(MatRock)
	const nk = 30
	for i := 0; i < nk; i++ {
		a := 2*math.Pi*float64(i)/nk + .1
		if math.Abs(math.Mod(a-math.Pi/4+3*math.Pi, 2*math.Pi)-math.Pi) < .16 {
			continue // 들머리
		}
		r := 2.1 + .04*(hashF60(i)-.5)
		rockF60(m, cx+math.Cos(a)*r, cy+math.Sin(a)*r, .06, .12+.04*hashF60(i*3), .1+.03*hashF60(i*5), .1+.06*hashF60(i*7), .4, 6, i+3, gneiss.Scale(.9+.2*hashF60(i*11)))
	}

	// 큰 탁자식 고인돌: 기운 굄돌 둘과 덮개돌
	m.Begin(1)
	propF60(m, cx-1.05, cx+1.0, cy-.52, .15, .08, 1.08, .2, 1, gneiss.Scale(.92))
	propF60(m, cx-.95, cx+1.08, cy+.5, .14, .08, 1.02, .22, 2, gneiss.Scale(.97))
	m.Begin(2)
	slabF60(m, cx+.02, cy+.16, 1.42, 1.08, 1.0, .5, .05, 16, 5, gneiss)

	// 선돌
	m.Begin(2)
	for i, s := range [][3]float64{{-1.72, .3, .95}, {-1.2, -1.3, 1.2}, {.4, -1.74, .8}, {1.72, -.5, 1.05}, {-.9, 1.55, .7}} {
		rockF60(m, cx+s[0], cy+s[1], .07, .13, .1, s[2], .15, 6, i*7+60, gneiss.Scale(.95+.1*hashF60(i)))
	}
	// 작은 고인돌: 탁자식(왼쪽 모서리)과 바둑판식(오른쪽 모서리)
	{
		x, y := .78, 4.2
		propF60(m, x-.3, x+.3, y-.14, .05, .05, .32, .03, 7, gneiss)
		propF60(m, x-.3, x+.3, y+.14, .05, .05, .32, .03, 8, gneiss)
		slabF60(m, x, y, .42, .32, .3, .14, 0, 9, 9, gneiss.Scale(1.04))
		x, y = 4.2, .8
		for k := 0; k < 4; k++ {
			a := float64(k)*math.Pi/2 + .6
			rockF60(m, x+math.Cos(a)*.22, y+math.Sin(a)*.2, .05, .09, .09, .13, .5, 5, k+90, gneiss.Scale(.9))
		}
		slabF60(m, x, y, .4, .34, .16, .22, 0, 10, 13, gneiss.Scale(1.02))
	}

	// 들머리의 제단 돌: 비파형 동검과 청동 거울, 민무늬 토기, 모닥불
	m.Begin(3)
	// A separate forecourt beyond the burial mound.
	ax, ay := camF60(cx, cy, 0, 2.36)
	m.SetMat(MatGround)
	oboxB60(m, ax, ay, .05, .081, .69, .45, -math.Pi/4, cMud, hexc(0xd9c599))
	for _, s := range []float64{-1, 1} {
		for j := 0; j < 5; j++ {
			x, y := camF60(cx, cy, .37*s, 1.42+.12*float64(j))
			m.Cylinder(x, y, .08, .063, .056, 6, gneiss)
		}
	}
	slabF60(m, ax, ay, .32, .24, .08, .12, 0, 9, 17, gneiss.Scale(1.08))
	m.SetMat(MatMetal)
	bz := hexc(0xc09a4a)
	bl := func(u, v float64) V3 { x, y := camF60(ax, ay, u, v); return v3(x, y, .225) }
	m.Face(bz, bl(-.2, -.02), bl(-.12, -.07), bl(-.04, -.035), bl(.04, -.05), bl(.1, 0), bl(.04, .05), bl(-.04, .035), bl(-.12, .07))
	m.Face(bz.Scale(.8), bl(.1, -.012), bl(.19, -.012), bl(.19, .012), bl(.1, .012))
	mx, my := camF60(ax, ay, -.02, -.13)
	m.Cylinder(mx, my, .21, .012, .05, 8, bz.Scale(1.1))
	m.SetMat(MatMud)
	px, py := camF60(ax, ay, .42, .02)
	m.Lathe(px, py, .08, .17, [][2]float64{{0, .04}, {.45, .075}, {.85, .06}, {1, .068}}, 8, hexc(0xa87650), true)
	fx, fy := camF60(ax, ay, -.5, .05)
	m.SetMat(MatRock)
	for k := 0; k < 6; k++ {
		a := 2 * math.Pi * float64(k) / 6
		m.Sphere(fx+math.Cos(a)*.09, fy+math.Sin(a)*.09, .1, .035, 5, gneiss.Scale(.8))
	}
	m.SetMat(MatFlat)
	m.Glow(hexc(0xffb040), v3(fx-.06, fy, .1), v3(fx+.06, fy, .1), v3(fx, fy, .32))
	m.Glow(hexc(0xff7a2a), v3(fx, fy-.06, .1), v3(fx, fy+.06, .1), v3(fx, fy, .26))
	// 솟대 한 쌍과 금줄에 건 천
	sx0, sy0 := camF60(cx, cy, -.61, 2.73)
	sx1, sy1 := camF60(cx, cy, .61, 2.73)
	sotdaeF60(m, sx0, sy0, .05, 1.25, math.Pi/4+.4)
	sotdaeF60(m, sx1, sy1, .05, 1.4, math.Pi/4-.5)
	m.SetMat(MatCloth)
	m.Rod(v3(sx0, sy0, .95), v3(sx1, sy1, .95), .008, .008, 3, hexc(0xc8b070))
	for k := 0; k < 5; k++ {
		p := lerp3(v3(sx0, sy0, .95), v3(sx1, sy1, .95), (float64(k)+.5)/5)
		m.Face(ternRGB(k%2 == 0, pc, hexc(0xf0ece0)), p.Add(v3(-.03, .03, 0)), p.Add(v3(.03, -.03, 0)), p.Add(v3(.03, -.03, -.16)), p.Add(v3(-.03, .03, -.16)))
	}
	// 뒤쪽의 소나무
	m.Begin(2)
	pineF60(m, .6, .62, .05, 1.7, 3)
	pineF60(m, 1.25, .4, .05, 1.35, 8)
	pineF60(m, .42, 1.3, .05, 1.2, 14)
}

// ---- 상: 은허 궁전 ----

// rammedF60: 판축(다진 흙) 기단. 앞(+y)·오른쪽(+x) 면에 다짐 켜 줄을 긋는다
func rammedF60(m *Mesh, x0, y0, x1, y1, z0, z1 float64, c RGB) {
	old := m.SetMat(MatMud)
	m.Box(x0, y0, z0, x1, y1, z1, c, c.Scale(1.08))
	m.SetMat(MatFlat)
	n := int((z1 - z0) / .055)
	for i := 1; i <= n; i++ {
		z := z0 + (z1-z0)*float64(i)/float64(n+1)
		m.Face(c.Scale(.78), v3(x0, y1+.006, z), v3(x1, y1+.006, z), v3(x1, y1+.006, z+.012), v3(x0, y1+.006, z+.012))
		m.Face(c.Scale(.78), v3(x1+.006, y0, z), v3(x1+.006, y1, z), v3(x1+.006, y1, z+.012), v3(x1+.006, y0, z+.012))
	}
	m.SetMat(old)
}

// shangChariotF60: 은허 수레 구덩이의 두 바퀴 전차(살 많은 큰 바퀴, 작은 수레 상자, 긴 끌채와 멍에)
func shangChariotF60(m *Mesh, x, y, z, ang float64) {
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	wood, dark := hexc(0x8a5a32), hexc(0x4a3220)
	fx, fy := math.Cos(ang), math.Sin(ang)
	sx, sy := -fy, fx
	const wr = .15
	for _, s := range []float64{-1, 1} {
		c := v3(x+sx*s*.17, y+sy*s*.17, z+wr)
		m.LatheAxis(c.Sub(v3(sx*.012, sy*.012, 0)), v3(sx, sy, 0), .024, [][2]float64{{0, wr}, {1, wr}}, 12, dark, false)
		for k := 0; k < 6; k++ {
			a := math.Pi * float64(k) / 6
			d := v3(fx*math.Cos(a)*wr, fy*math.Cos(a)*wr, math.Sin(a)*wr)
			m.Rod(c.Sub(d), c.Add(d), .009, .009, 3, wood)
		}
	}
	m.Rod(v3(x-sx*.2, y-sy*.2, z+wr), v3(x+sx*.2, y+sy*.2, z+wr), .016, .016, 4, dark)
	rboxF60(m, x, y, ang, .085, .12, z+wr+.01, z+wr+.035, wood, wood.Scale(1.1))
	rboxF60(m, x-fx*.08, y-fy*.08, ang, .008, .12, z+wr+.035, z+wr+.12, wood, wood)
	for _, s := range []float64{-1, 1} {
		rboxF60(m, x+sx*s*.115, y+sy*s*.115, ang, .085, .008, z+wr+.035, z+wr+.12, wood, wood)
	}
	tip := v3(x+fx*.48, y+fy*.48, z+wr+.1)
	m.Rod(v3(x, y, z+wr), tip, .014, .012, 4, wood)
	m.Rod(tip.Sub(v3(sx*.13, sy*.13, 0)), tip.Add(v3(sx*.13, sy*.13, 0)), .012, .012, 4, dark)
}

// shangHallF60: 판축 기단 위의 띠집. 붉은 나무 기둥 회랑, 흙벽, 초가 우진각 지붕.
// double이면 아래 처마 위로 몸채가 솟아 지붕이 두 겹(중옥)이 된다. 긴 쪽이 x면 앞은 +y, y면 앞은 +x
func shangHallF60(m *Mesh, x0, y0, x1, y1, z float64, colH float64, double bool, thatch RGB) float64 {
	col, wall, dado := hexc(0x8a3222), hexc(0xdccca4), hexc(0x9a3a2a)
	alongX := x1-x0 >= y1-y0
	const in = .26
	// 회랑 기둥과 주춧돌
	m.Begin(1)
	post := func(x, y float64) {
		m.SetMat(MatCut)
		m.Cylinder(x, y, z, .02, .06, 6, hexc(0xa8a090))
		m.SetMat(MatPlank)
		m.Rod(v3(x, y, z+.02), v3(x, y, z+colH), .042, .038, 6, col)
	}
	nx := int(math.Round((x1 - x0) / .4))
	ny := int(math.Round((y1 - y0) / .4))
	for i := 0; i <= nx; i++ {
		x := x0 + (x1-x0)*float64(i)/float64(nx)
		post(x, y0)
		post(x, y1)
	}
	for i := 1; i < ny; i++ {
		y := y0 + (y1-y0)*float64(i)/float64(ny)
		post(x0, y)
		post(x1, y)
	}
	// 도리(기둥 위 가로 나무)
	m.SetMat(MatPlank)
	m.Box(x0-.04, y0-.04, z+colH, x1+.04, y0+.04, z+colH+.05, col.Scale(.8), col.Scale(.9))
	m.Box(x0-.04, y1-.04, z+colH, x1+.04, y1+.04, z+colH+.05, col.Scale(.8), col.Scale(.9))
	m.Box(x0-.04, y0-.04, z+colH, x0+.04, y1+.04, z+colH+.05, col.Scale(.8), col.Scale(.9))
	m.Box(x1-.04, y0-.04, z+colH, x1+.04, y1+.04, z+colH+.05, col.Scale(.8), col.Scale(.9))
	// 몸채: 흰 흙을 바른 벽과 붉은 아랫단, 문
	bx0, by0, bx1, by1 := x0+in, y0+in, x1-in, y1-in
	bodyH := colH + .05
	if double {
		bodyH = colH + .52
	}
	m.SetMat(MatPlaster)
	m.Box(bx0, by0, z, bx1, by1, z+bodyH, wall, wall)
	m.SetMat(MatFlat)
	m.Box(bx0-.008, by0-.008, z, bx1+.008, by1+.008, z+.12, dado, dado)
	dk := hexc(0x241a14)
	if alongX {
		n := int(math.Round((bx1 - bx0) / .85))
		for i := 0; i < n; i++ {
			x := bx0 + (bx1-bx0)*(float64(i)+.5)/float64(n)
			m.Face(dk, v3(x-.13, by1+.014, z), v3(x+.13, by1+.014, z), v3(x+.13, by1+.014, z+colH*.72), v3(x-.13, by1+.014, z+colH*.72))
			m.Box(x-.16, by1, z+colH*.72, x+.16, by1+.02, z+colH*.72+.035, col, col)
		}
		m.Face(dk, v3(bx1+.014, (by0+by1)/2-.1, z+colH*.4), v3(bx1+.014, (by0+by1)/2+.1, z+colH*.4), v3(bx1+.014, (by0+by1)/2+.1, z+colH*.66), v3(bx1+.014, (by0+by1)/2-.1, z+colH*.66))
	} else {
		n := int(math.Round((by1 - by0) / .7))
		for i := 0; i < n; i++ {
			y := by0 + (by1-by0)*(float64(i)+.5)/float64(n)
			m.Face(dk, v3(bx1+.014, y-.12, z), v3(bx1+.014, y+.12, z), v3(bx1+.014, y+.12, z+colH*.72), v3(bx1+.014, y-.12, z+colH*.72))
			m.Box(bx1, y-.15, z+colH*.72, bx1+.02, y+.15, z+colH*.72+.035, col, col)
		}
	}
	// 지붕
	m.Begin(2)
	eave := thatch.Scale(.62)
	rp := &eaRoofP{form: eaHip, o: .2, pitch: .8, sag: .12, roof: thatch.Scale(.96), eave: eave, ridgeH: .02, mat: MatThatch, eaveT: .06}
	if !double {
		rp.pitch = 1.15
		rp.sag = .08
		h := eaRoof(m, rp, x0, y0, x1, y1, z+colH+.05)
		return z + colH + .05 + h
	}
	eaRoof(m, rp, x0, y0, x1, y1, z+colH+.05)
	// 겹처마 사이 벽의 살창
	m.SetMat(MatFlat)
	zw := z + bodyH - .2
	if alongX {
		for x := bx0 + .22; x < bx1-.1; x += .3 {
			m.Face(dk, v3(x-.06, by1+.014, zw), v3(x+.06, by1+.014, zw), v3(x+.06, by1+.014, zw+.1), v3(x-.06, by1+.014, zw+.1))
		}
	}
	m.Begin(2)
	up := &eaRoofP{form: eaHip, o: .24, pitch: 1.3, sag: .1, roof: thatch, eave: eave, ridgeH: .02, mat: MatThatch, eaveT: .07}
	h := eaRoof(m, up, bx0, by0, bx1, by1, z+bodyH)
	return z + bodyH + h
}

// shangWonderF60: 은허(안양 샤오툰) 궁전·종묘 구역.
// 판축 기단 위에 나무 기둥을 줄지어 세우고 흙벽을 친 긴 전각, 이엉을 인 겹처마 우진각 지붕("은나라 사람의 중옥", 은허 박물원 복원 건물),
// 마당의 네모난 큰 청동 솥(후모무정), 수레 구덩이의 전차, 흰 깃발. 건물 높이와 지붕 꼴은 복원안에 따른 추정이다.
func shangWonderF60(m *Mesh, civ *CivData, pc RGB) {
	earth := hexc(0xb4945e)
	thatch := hexc(0xb89c58)
	// 다진 흙 마당
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .06, earth.Scale(.8), earth.Scale(.96))
	// 정전: 두 단 판축 기단과 세 줄 계단
	m.Begin(1)
	rammedF60(m, .85, .35, 4.7, 2.75, .06, .34, earth)
	rammedF60(m, 1.0, .5, 4.55, 2.6, .34, .6, earth.Scale(1.04))
	m.SetMat(MatMud)
	for _, x := range []float64{1.92, 2.78, 3.64} {
		stairYF60(m, x-.24, x+.24, 3.2, 2.6, .06, .06, .6, 7, earth.Scale(1.12))
	}
	top := shangHallF60(m, 1.2, .7, 4.35, 2.4, .6, .74, true, thatch)
	// 용마루 누름대와 양 끝 장식
	m.Begin(3)
	m.SetMat(MatThatch)
	rx0, rx1, ry := 1.2+.26+.6, 4.35-.26-.6, 1.55
	m.Rod(v3(rx0-.06, ry, top+.01), v3(rx1+.06, ry, top+.01), .05, .05, 6, thatch.Scale(.8))
	m.SetMat(MatPlank)
	for i := 0; i < 6; i++ {
		x := rx0 + (rx1-rx0)*float64(i)/5
		m.Rod(v3(x, ry-.12, top-.1), v3(x, ry+.05, top+.1), .014, .014, 4, hexc(0x5a3a22))
		m.Rod(v3(x, ry+.12, top-.1), v3(x, ry-.05, top+.1), .014, .014, 4, hexc(0x5a3a22))
	}

	// 서쪽 곁채(낮은 기단, 홑처마)
	m.Begin(1)
	rammedF60(m, .3, 3.02, 1.45, 4.72, .06, .3, earth.Scale(.98))
	m.SetMat(MatMud)
	stairXF60(m, 2.9, 3.4, 1.85, 1.45, .06, .06, .3, 4, earth.Scale(1.12))
	shangHallF60(m, .5, 3.2, 1.25, 4.54, .3, .56, false, thatch.Scale(.95))

	// 마당: 흙 단 위의 큰 청동 솥과 작은 제기, 전차, 깃발
	m.Begin(2)
	rammedF60(m, 2.72, 3.62, 3.38, 4.28, .06, .16, earth.Scale(1.06))
	bronze := hexc(0xb08a3c)
	ding(m, 3.05, 3.95, .16, .34, bronze)
	m.SetMat(MatMetal)
	for _, p := range [][2]float64{{2.3, 4.0}, {2.42, 4.25}} {
		m.Lathe(p[0], p[1], .06, .2, [][2]float64{{0, .045}, {.25, .02}, {.55, .03}, {1, .06}}, 7, bronze.Scale(.95), true)
	}
	m.Begin(2)
	shangChariotF60(m, 4.1, 3.75, .06, math.Pi/2+.25)
	m.Begin(3)
	for i, x := range []float64{2.2, 3.9} {
		m.SetMat(MatPlank)
		m.Rod(v3(x, 4.62, .06), v3(x, 4.62, 1.5), .02, .014, 5, hexc(0x6a4a2a))
		m.SetMat(MatCloth)
		c := ternRGB(i == 0, hexc(0xf2eee2), pc)
		m.Face(c, v3(x, 4.62, 1.48), v3(x+.3, 4.62, 1.42), v3(x+.42, 4.62, 1.22), v3(x+.28, 4.62, 1.12), v3(x, 4.62, 1.08))
	}
}

// stairXF60: +x 면을 오르는 계단(stairYF60의 x 방향)
func stairXF60(m *Mesh, y0, y1, xf, xt, zb, z0, z1 float64, n int, c RGB) {
	for i := 0; i < n; i++ {
		xa := xf + (xt-xf)*float64(i)/float64(n)
		xb := xf + (xt-xf)*float64(i+1)/float64(n)
		zt := z0 + (z1-z0)*float64(i+1)/float64(n)
		m.Box(xb, y0, zb, xa, y1, zt, c.Scale(.86), c.Scale(ternF(i%2 == 0, 1, .95)))
	}
}

// ---- 야마토: 다이센 고분 ----

// keyholeF60: 열쇠 구멍 꼴 윤곽. 뒤의 원(중심 cx·cy, 반지름 R)과 앞(+x)으로 벌어지는 네모(앞변 xf, 반폭 wf)를 d만큼 안으로 들인다.
// 돌려주는 점: 원 둘레 nArc+1개(목 위→뒤→목 아래) 다음에 앞 모서리 둘
func keyholeF60(cx, cy, R, xf, wf, d float64, nArc int, z float64) []V3 {
	const neck = 38 * math.Pi / 180
	r := R - d
	var pts []V3
	for i := 0; i <= nArc; i++ {
		a := neck + (2*math.Pi-2*neck)*float64(i)/float64(nArc)
		pts = append(pts, v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, z))
	}
	return append(pts, v3(xf-d, cy-(wf-d), z), v3(xf-d, cy+(wf-d), z))
}

// shieldF60: 해자·둑의 방패 꼴 윤곽(뒤는 둥글고 앞은 모난 닫힌 곡선). ab·af는 뒤·앞 길이, b는 반폭
func shieldF60(cx, cy, ab, af, b float64, n int, z float64) []V3 {
	pts := make([]V3, n)
	for i := 0; i < n; i++ {
		t := 2 * math.Pi * float64(i) / float64(n)
		s, c := math.Sincos(t)
		var x, y float64
		if c < 0 {
			x, y = ab*c, b*s
		} else {
			x = af * math.Pow(c, .5)
			y = b * math.Copysign(math.Pow(math.Abs(s), .5), s)
		}
		w := x / af
		if c < 0 {
			w = x / ab
		}
		pts[i] = v3(cx+x, cy+y*(1+.1*w), z)
	}
	return pts
}

// alongF60: 닫힌 윤곽을 따라 step 간격으로 f를 부른다
func alongF60(pts []V3, step float64, f func(p V3, i int)) {
	acc, k := step/2, 0
	for i := range pts {
		a, b := pts[i], pts[(i+1)%len(pts)]
		L := b.Sub(a).Len()
		for acc < L {
			f(lerp3(a, b, acc/L), k)
			k++
			acc += step
		}
		acc -= L
	}
}

// haniwaF60: 원통 하니와(붉은 질그릇 통). k가 드문드문 나팔꽃 꼴(위가 벌어진 것)이 된다
func haniwaF60(m *Mesh, p V3, k int, c RGB) {
	if k%6 == 3 {
		m.Lathe(p.X, p.Y, p.Z, .075, [][2]float64{{0, .016}, {.6, .016}, {.75, .01}, {1, .026}}, 5, c.Scale(1.06), true)
		return
	}
	m.Cylinder(p.X, p.Y, p.Z, .055, .016, 5, c.Scale(.94+.12*hashF60(k)))
}

// yamatoWonderF60: 다이센 고분(닌토쿠 천황릉 고분, 사카이).
// 길이 486 m의 전방후원분: 둥근 뒷부분과 앞으로 벌어지는 네모 앞부분을 세 단으로 쌓고 목 양쪽에 내민 단(쓰쿠리다시)을 둔다.
// 세 겹 해자와 두 줄 둑, 딸린무덤(배총). 지금은 숲에 덮였으나 쌓았을 때의 모습(비탈의 이음돌, 단마다 늘어선 원통 하니와,
// 꼭대기의 집 모양 하니와)으로 그렸다 — 고시키즈카 고분 복원을 참고한 추정이며 높이는 실제보다 과장했다.
func yamatoWonderF60(m *Mesh, civ *CivData, pc RGB) {
	const cy = 2.5
	const rcx, R, xf, wf = 1.82, .8, 3.82, .88
	grass := hexc(0x76934c)
	stone := hexc(0xbdb6a2)
	terra := hexc(0xb8683e)
	water := hexc(0x3f6f86)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .05, grass.Scale(.8), grass)
	// 세 겹 해자(물 한 장)와 두 줄 둑
	const mcx, ab, af, mb = 2.2, 1.36, 1.84, 1.0
	const ns = 48
	sh := func(d, z float64) []V3 { return shieldF60(mcx, cy, ab+d, af+d, mb+d, ns, z) }
	m.SetMat(MatFlat)
	m.Face(water, sh(.56, .062)...)
	m.SetMat(MatGround)
	bandF60(m, sh(.56, .064), sh(.61, .075), hexc(0x8a8456), true)
	m.Begin(1)
	for k, bk := range [][4]float64{{0, .04, .13, .17}, {.31, .345, .42, .455}} {
		h := .16 - .03*float64(k)
		bandF60(m, sh(bk[0], .062), sh(bk[1], h), grass.Scale(.86), true)
		bandF60(m, sh(bk[1], h), sh(bk[2], h), grass.Scale(1.06), true)
		bandF60(m, sh(bk[2], h), sh(bk[3], .062), grass.Scale(.92), true)
		m.SetMat(MatMud)
		alongF60(sh((bk[1]+bk[2])/2, h), .15, func(p V3, i int) { haniwaF60(m, p, i+1, terra) })
		m.SetMat(MatGround)
	}

	// 봉분 세 단: 비탈은 이음돌, 단 위는 풀밭과 하니와 줄
	const nArc = 26
	const th, sl, tr = .21, .1, .08
	z := .062
	for k := 0; k < 3; k++ {
		d := float64(k) * (sl + tr)
		lo := keyholeF60(rcx, cy, R, xf, wf, d, nArc, z)
		hi := keyholeF60(rcx, cy, R, xf, wf, d+sl, nArc, z+th)
		m.Begin(1)
		m.SetMat(MatRock)
		bandF60(m, lo, hi, stone.Scale(1-.03*float64(k)), true)
		m.SetMat(MatGround)
		func() {
			defer m.primBegin().primEnd()
			c := grass.Scale(1.02 + .03*float64(k))
			if k == 2 {
				c = hexc(0xa89868) // 꼭대기는 다진 흙
			}
			m.Face(c, hi[:nArc+1]...)
			m.Face(c, hi[0], hi[nArc], hi[nArc+1], hi[nArc+2])
		}()
		m.Begin(2)
		m.SetMat(MatMud)
		row := keyholeF60(rcx, cy, R, xf, wf, d+sl+.03, nArc, z+th)
		alongF60(row, .085, func(p V3, i int) { haniwaF60(m, p, i, terra) })
		z += th
	}
	// 목 양쪽의 내민 단(쓰쿠리다시)
	m.Begin(1)
	for _, s := range []float64{-1, 1} {
		y := cy + s*.66
		m.SetMat(MatStone)
		m.SetMat(MatRock)
		talusF60(m, 2.36, y-.16, 2.78, y+.16, .062, .2, .05, stone.Scale(.96), grass)
		m.SetMat(MatMud)
		for i := 0; i < 4; i++ {
			haniwaF60(m, v3(2.45+.08*float64(i), y+s*.07, .2), i, terra)
		}
	}
	// 뒷부분 꼭대기: 낮은 단과 네모 하니와 울, 집 모양·덮개 모양 하니와
	m.Begin(2)
	m.SetMat(MatRock)
	m.Lathe(rcx, cy, z, .09, [][2]float64{{0, .3}, {1, .24}}, 16, stone, false)
	m.SetMat(MatGround)
	m.Cylinder(rcx, cy, z+.09, .002, .24, 16, hexc(0xa89868))
	zt := z + .092
	m.Begin(3)
	m.SetMat(MatMud)
	for i := 0; i < 5; i++ {
		t := -.13 + .065*float64(i)
		for _, s := range []float64{-1, 1} {
			haniwaF60(m, v3(rcx+t, cy+s*.13, zt), i, terra)
			haniwaF60(m, v3(rcx+s*.13, cy+t, zt), i+1, terra)
		}
	}
	for i, p := range [][2]float64{{rcx - .03, cy - .04}, {rcx + .05, cy + .05}} {
		w := .05 - .008*float64(i)
		m.Box(p[0]-w, p[1]-w*.7, zt, p[0]+w, p[1]+w*.7, zt+.05, terra, terra)
		m.GableX(p[0]-w, p[1]-w*.7, p[0]+w, p[1]+w*.7, zt+.05, .05, .012, terra.Scale(.85), terra)
	}
	// 앞부분 꼭대기의 하니와 줄과 깃발
	for i := 0; i < 6; i++ {
		haniwaF60(m, v3(3.1, cy-.2+.08*float64(i), z), i+2, terra)
	}
	m.SetMat(MatPlank)
	m.Rod(v3(3.3, cy, z), v3(3.3, cy, z+.62), .014, .01, 4, hexc(0x6a4a2a))
	m.SetMat(MatCloth)
	m.Face(pc, v3(3.3, cy, z+.6), v3(3.3, cy+.26, z+.56), v3(3.3, cy+.26, z+.36), v3(3.3, cy, z+.4))

	// 딸린무덤(배총): 둥근 것 둘, 네모난 것 하나
	m.Begin(1)
	for i, p := range [][2]float64{{.58, .62}, {.6, 4.38}} {
		m.SetMat(MatRock)
		m.Lathe(p[0], p[1], .05, .13, [][2]float64{{0, .3}, {1, .22}}, 14, stone.Scale(.96), false)
		m.Lathe(p[0], p[1], .18, .1, [][2]float64{{0, .16}, {1, .1}}, 12, stone, true)
		m.SetMat(MatGround)
		m.Lathe(p[0], p[1], .18, .001, [][2]float64{{0, .22}, {1, .16}}, 14, grass, false)
		m.SetMat(MatMud)
		for j := 0; j < 10; j++ {
			a := 2 * math.Pi * float64(j) / 10
			haniwaF60(m, v3(p[0]+math.Cos(a)*.19, p[1]+math.Sin(a)*.19, .18), j+i, terra)
		}
	}
	m.SetMat(MatRock)
	talusF60(m, 4.2, .4, 4.72, .92, .05, .2, .07, stone.Scale(.96), grass)
	talusF60(m, 4.33, .53, 4.59, .79, .2, .3, .05, stone, hexc(0xa89868))
	// 해자 밖의 솔숲
	m.Begin(2)
	pineF60(m, 4.55, 4.5, .05, .7, 21)
	pineF60(m, 4.3, 4.68, .05, .55, 25)
	pineF60(m, .4, 3.7, .05, .6, 33)
}

// ---- 락비엣: 꼬로아 성 ----

// rampartF60: 닫힌 곡선 rf를 따라 쌓은 흙 성벽(사다리꼴 단면, 폭 w·높이 h)과 그 밖의 해자. gates 방향은 틔운다
func rampartF60(m *Mesh, cx, cy float64, rf func(a float64) float64, w, h, moat float64, n int, gates []float64, gw float64, slope, top, water RGB) {
	p := func(a, dr, z float64) V3 {
		r := rf(a) + dr
		return v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, z)
	}
	const zg = .05
	open := func(a float64) bool {
		for _, g := range gates {
			if math.Abs(math.Mod(a-g+3*math.Pi, 2*math.Pi)-math.Pi) < gw/rf(g) {
				return true
			}
		}
		return false
	}
	om := m.SetMat(MatFlat)
	defer m.SetMat(om)
	for i := 0; i < n; i++ {
		a0, a1 := 2*math.Pi*float64(i)/float64(n), 2*math.Pi*float64(i+1)/float64(n)
		// 해자(성문 앞은 흙다리)
		m.SetMat(MatFlat)
		if !open((a0 + a1) / 2) {
			m.Face(water, p(a0, w/2+.015, zg+.012), p(a1, w/2+.015, zg+.012), p(a1, w/2+.015+moat, zg+.012), p(a0, w/2+.015+moat, zg+.012))
		}
		if open((a0 + a1) / 2) {
			continue
		}
		m.SetMat(MatGround)
		func() {
			defer m.primBegin().primEnd()
			c := slope.Scale(.94 + .12*hashF60(i*7+n))
			m.Face(c, p(a0, -w/2, zg), p(a1, -w/2, zg), p(a1, -w*.24, zg+h), p(a0, -w*.24, zg+h))
			m.Face(top, p(a0, -w*.24, zg+h), p(a1, -w*.24, zg+h), p(a1, w*.24, zg+h), p(a0, w*.24, zg+h))
			m.Face(c, p(a0, w*.24, zg+h), p(a1, w*.24, zg+h), p(a1, w/2, zg), p(a0, w/2, zg))
			// 성문 쪽 끝은 단면을 막는다
			for _, a := range []float64{a0, a1} {
				b := a + (a1-a0)*ternF(a == a0, -1, 1)
				if open((a + b) / 2) {
					m.Face(slope.Scale(.82), p(a, -w/2, zg), p(a, -w*.24, zg+h), p(a, w*.24, zg+h), p(a, w/2, zg))
				}
			}
		}()
	}
}

// stiltHouseF60: 동선 청동북에 새겨진 기둥 집. 높은 마루, 널벽, 양 끝이 뿔처럼 솟은 배 모양 이엉 지붕
func stiltHouseF60(m *Mesh, x0, y0, x1, y1, z, legH, wallH, roofH float64, thatch RGB, bird bool) {
	wood := hexc(0x6e4a2c)
	m.Begin(1)
	m.SetMat(MatPlank)
	nx := int(math.Max(1, math.Round((x1-x0)/.3)))
	for i := 0; i <= nx; i++ {
		x := x0 + .04 + (x1-x0-.08)*float64(i)/float64(nx)
		for _, y := range []float64{y0 + .04, y1 - .04} {
			m.Rod(v3(x, y, z), v3(x, y, z+legH), .024, .022, 5, wood)
		}
	}
	m.Box(x0-.04, y0-.04, z+legH, x1+.04, y1+.04, z+legH+.04, wood.Scale(.9), wood.Scale(1.1))
	wl := hexc(0xa8804e)
	m.Box(x0, y0, z+legH+.04, x1, y1, z+legH+.04+wallH, wl, wl)
	m.SetMat(MatFlat)
	xm := (x0 + x1) / 2
	dw := math.Min(.1, (x1-x0)*.16)
	zf := z + legH + .04
	m.Face(hexc(0x1e1610), v3(xm-dw, y1+.012, zf), v3(xm+dw, y1+.012, zf), v3(xm+dw, y1+.012, zf+wallH*.8), v3(xm-dw, y1+.012, zf+wallH*.8))
	// 사다리
	m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(xm+s*dw*.8, y1+.05+legH*.6, z), v3(xm+s*dw*.8, y1+.04, zf), .01, .01, 3, wood.Scale(1.2))
	}
	m.Begin(2)
	m.SetMat(MatThatch)
	if !bird {
		m.GableX(x0, y0, x1, y1, zf+wallH, roofH, .06, thatch, wl.Scale(.9))
		return
	}
	saddleRoof(m, x0-.02, y0-.02, x1+.02, y1+.02, zf+wallH, roofH, .1, -.55, thatch, wl.Scale(.9))
	{
		// 용마루 끝의 새 장식
		m.SetMat(MatPlank)
		zr := zf + wallH + roofH*1.55
		for _, s := range []float64{-1, 1} {
			x := ternF(s < 0, x0-.3, x1+.3)
			m.Ellipsoid(v3(x-s*.05, (y0+y1)/2, zr), v3(x+s*.08, (y0+y1)/2, zr+.05), .03, 5, wood.Scale(1.3))
		}
	}
}

// dongsonDrumF60: 동선 청동북. 불룩한 어깨·잘록한 허리·벌어진 발, 북면 가운데의 햇살 별과 둘레 띠
func dongsonDrumF60(m *Mesh, cx, cy, z, r, h float64) {
	old := m.SetMat(MatMetal)
	defer m.SetMat(old)
	c := hexc(0xa8843e)
	m.Lathe(cx, cy, z, h, [][2]float64{{0, r * 1.02}, {.3, r * .84}, {.36, r * .72}, {.6, r * .74}, {.68, r * 1.04}, {.86, r * 1.12}, {.96, r * 1.04}, {1, r}}, 16, c, true)
	// 손잡이
	for _, s := range []float64{-1, 1} {
		for _, d := range []float64{-.25, .25} {
			a := math.Pi/4 + s*math.Pi/2 + d
			m.Box(cx+math.Cos(a)*r*.86-.015, cy+math.Sin(a)*r*.86-.015, z+h*.5, cx+math.Cos(a)*r*.86+.015, cy+math.Sin(a)*r*.86+.015, z+h*.72, c.Scale(.8), c)
		}
	}
	m.SetMat(MatFlat)
	zt := z + h + .004
	ring := func(r0, r1 float64, col RGB) {
		var a, b []V3
		for i := 0; i < 16; i++ {
			s, co := math.Sincos(2 * math.Pi * float64(i) / 16)
			a = append(a, v3(cx+co*r0, cy+s*r0, zt))
			b = append(b, v3(cx+co*r1, cy+s*r1, zt))
		}
		bandF60(m, a, b, col, true)
	}
	ring(r*.5, r*.58, hexc(0x5e4a22))
	ring(r*.72, r*.8, hexc(0x5e4a22))
	ring(r*.9, r*.96, hexc(0x5e4a22))
	star := hexc(0xf0d684)
	ctr := v3(cx, cy, zt+.002)
	const rays = 12
	for i := 0; i < rays; i++ {
		a0 := 2 * math.Pi * float64(i) / rays
		a1 := 2 * math.Pi * (float64(i) + .5) / rays
		a2 := 2 * math.Pi * float64(i+1) / rays
		in0 := v3(cx+math.Cos(a0)*r*.16, cy+math.Sin(a0)*r*.16, zt+.002)
		tip := v3(cx+math.Cos(a1)*r*.44, cy+math.Sin(a1)*r*.44, zt+.002)
		in1 := v3(cx+math.Cos(a2)*r*.16, cy+math.Sin(a2)*r*.16, zt+.002)
		m.Face(star, ctr, in0, tip, in1)
	}
}

// lacVietWonderF60: 꼬로아 성(어우락의 도성, 기원전 3세기).
// 소라처럼 감긴 세 겹 흙 성: 울퉁불퉁한 닫힌 곡선의 바깥·가운데 성과 네모난 안쪽 성(돈대가 튀어나온다), 성마다 두른 해자와
// 서로 엇갈린 성문. 안쪽 성의 기둥 집 전각과 꼬로아에서 나온 동선 청동북은 북의 무늬(배 모양 지붕 집)에 따른 추정이다.
func lacVietWonderF60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.5
	earth, topC := hexc(0xa08c50), hexc(0xcdb47e)
	water := hexc(0x44768a)
	thatch := hexc(0xb89a58)
	field := hexc(0x86a04c)
	wob := func(a float64) float64 { return 1 + .025*math.Sin(2*a+.6) + .02*math.Sin(3*a+2.1) }
	rOut := func(a float64) float64 { return 1.96 * wob(a) }
	rMid := func(a float64) float64 { return 1.42 * wob(a+1.3) }
	gOut, gMid := math.Pi/4, math.Pi/4+1.5
	// 들판
	m.Begin(0)
	m.SetMat(MatGround)
	m.Lathe(cx, cy, 0, .05, [][2]float64{{0, 2.42}, {1, 2.4}}, 36, field.Scale(.92), true)
	// 논(바깥 성과 가운데 성 사이)
	m.SetMat(MatFlat)
	pp := func(a, r float64) V3 { return v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, .058) }
	for i := 0; i < 9; i++ {
		a := gOut + .55 + float64(i)*.62
		if math.Abs(math.Mod(a-gMid+3*math.Pi, 2*math.Pi)-math.Pi) < .3 {
			continue
		}
		for k := 0; k < 2; k++ {
			a0 := a + .24*float64(k)
			c := hexc(0x9cc058).Scale(.9 + .2*hashF60(i*2+k))
			m.Face(c, pp(a0, 1.63), pp(a0+.2, 1.63), pp(a0+.2, 1.78), pp(a0, 1.78))
		}
	}
	// 길: 바깥 문 → 성 사이를 돌아 → 가운데 문 → 안쪽 성 남문
	m.SetMat(MatGround)
	road := hexc(0xc8b07a)
	var path []V3
	for r := 2.42; r > 1.7; r -= .12 {
		path = append(path, pp(gOut, r))
	}
	for a := gOut; a < gMid; a += .12 {
		path = append(path, pp(a, 1.7))
	}
	for r := 1.7; r > 1.1; r -= .12 {
		path = append(path, pp(gMid, r))
	}
	for a := gMid; a > math.Pi/2; a -= .12 {
		path = append(path, pp(a, 1.1))
	}
	path = append(path, v3(cx, cy+1.1, .058), v3(cx, cy+.66, .058))
	for i := 0; i+1 < len(path); i++ {
		a, b := path[i], path[i+1]
		d := b.Sub(a).Norm()
		s := v3(-d.Y, d.X, 0).Mul(.05)
		u := v3(0, 0, .016)
		m.Face(road, a.Add(s).Add(u), a.Sub(s).Add(u), b.Sub(s).Sub(d.Mul(-.03)).Add(u), b.Add(s).Sub(d.Mul(-.03)).Add(u))
	}

	// 바깥 성과 가운데 성
	m.Begin(1)
	rampartF60(m, cx, cy, rOut, .3, .2, .14, 72, []float64{gOut}, .17, earth, topC, water)
	rampartF60(m, cx, cy, rMid, .25, .2, .11, 56, []float64{gMid}, .15, earth.Scale(1.04), topC, water)

	// 안쪽 성: 네모난 흙 성벽과 돈대, 해자, 남문
	const hx, hy, iw, ih = .78, .62, .1, .2
	m.SetMat(MatFlat)
	for _, q := range [][4]float64{{-hx - .23, -hy - .23, hx + .23, -hy - .13}, {-hx - .23, hy + .13, hx + .23, hy + .23}, {-hx - .23, -hy - .13, -hx - .13, hy + .13}, {hx + .13, -hy - .13, hx + .23, hy + .13}} {
		m.Face(water, v3(cx+q[0], cy+q[1], .062), v3(cx+q[2], cy+q[1], .062), v3(cx+q[2], cy+q[3], .062), v3(cx+q[0], cy+q[3], .062))
	}
	m.Face(road, v3(cx-.07, cy+hy+.1, .066), v3(cx+.07, cy+hy+.1, .066), v3(cx+.07, cy+hy+.26, .066), v3(cx-.07, cy+hy+.26, .066))
	m.Face(hexc(0xc4ae7c), v3(cx-hx, cy-hy, .06), v3(cx+hx, cy-hy, .06), v3(cx+hx, cy+hy, .06), v3(cx-hx, cy+hy, .06))
	m.SetMat(MatGround)
	prof := func(c float64) [][2]float64 {
		return [][2]float64{{c - iw, .05}, {c - iw*.35, .05 + ih}, {c + iw*.35, .05 + ih}, {c + iw, .05}}
	}
	ic := earth.Scale(1.08)
	prismXF60(m, cx-hx-iw, cx+hx+iw, prof(cy-hy), ic, ic.Scale(.85))
	prismXF60(m, cx-hx-iw, cx-.13, prof(cy+hy), ic, ic.Scale(.85))
	prismXF60(m, cx+.13, cx+hx+iw, prof(cy+hy), ic, ic.Scale(.85))
	prismYF60(m, cy-hy-iw, cy+hy+iw, prof(cx-hx), ic, ic.Scale(.85))
	prismYF60(m, cy-hy-iw, cy+hy+iw, prof(cx+hx), ic, ic.Scale(.85))
	for _, b := range [][2]float64{{-hx, -hy}, {hx, -hy}, {hx, hy}, {-hx, hy}, {0, -hy - .02}, {-hx - .02, 0}, {hx + .02, 0}, {-.42, hy + .02}, {.42, hy + .02}} {
		m.Lathe(cx+b[0], cy+b[1], .05, ih+.03, [][2]float64{{0, .16}, {1, .09}}, 8, ic.Scale(.98), true)
	}

	// 성문 다락(나무 기둥 위 이엉 지붕)
	gate := func(x, y, ang, w float64) {
		m.Begin(2)
		dx, dy := -math.Sin(ang), math.Cos(ang)
		m.SetMat(MatPlank)
		wood := hexc(0x6e4a2c)
		for _, s := range []float64{-1, 1} {
			for _, f := range []float64{-.06, .06} {
				px, py := x+dx*s*w+math.Cos(ang)*f, y+dy*s*w+math.Sin(ang)*f
				m.Rod(v3(px, py, .05), v3(px, py, .62), .022, .02, 5, wood)
			}
		}
		rboxF60(m, x, y, ang+math.Pi/2, w+.05, .1, .5, .54, wood, wood.Scale(1.15))
		m.SetMat(MatThatch)
		p := func(u, v, z float64) V3 { return v3(x+dx*u+math.Cos(ang)*v, y+dy*u+math.Sin(ang)*v, z) }
		ww := w + .12
		m.Face(thatch, p(-ww, -.16, .6), p(ww, -.16, .6), p(ww*.8, 0, .82), p(-ww*.8, 0, .82))
		m.Face(thatch.Scale(.94), p(-ww, .16, .6), p(ww, .16, .6), p(ww*.8, 0, .82), p(-ww*.8, 0, .82))
		m.Face(thatch.Scale(.8), p(-ww, -.16, .6), p(-ww*.8, 0, .82), p(-ww, .16, .6))
		m.Face(thatch.Scale(.8), p(ww, -.16, .6), p(ww*.8, 0, .82), p(ww, .16, .6))
	}
	gate(cx+math.Cos(gOut)*rOut(gOut), cy+math.Sin(gOut)*rOut(gOut), gOut, .15)
	gate(cx+math.Cos(gMid)*rMid(gMid), cy+math.Sin(gMid)*rMid(gMid), gMid, .13)
	gate(cx, cy+hy, math.Pi/2, .11)

	// 안쪽 성의 전각과 곁집
	stiltHouseF60(m, cx-.5, cy-.42, cx+.5, cy+.06, .06, .26, .32, .46, thatch, true)
	stiltHouseF60(m, cx-.68, cy+.2, cx-.34, cy+.42, .06, .12, .16, .2, thatch.Scale(.94), false)
	// 청동북: 마당의 나무 단 위
	m.Begin(3)
	m.SetMat(MatPlank)
	m.Box(cx+.16, cy+.12, .06, cx+.66, cy+.56, .13, hexc(0x6e4a2c), hexc(0x8a6a44))
	dongsonDrumF60(m, cx+.41, cy+.34, .13, .2, .27)
	// 깃발
	m.SetMat(MatPlank)
	m.Rod(v3(cx-.2, cy+.5, .06), v3(cx-.2, cy+.5, 1.2), .014, .01, 4, hexc(0x6e4a2c))
	m.SetMat(MatCloth)
	m.Face(pc, v3(cx-.2, cy+.5, 1.18), v3(cx+.06, cy+.5, 1.14), v3(cx+.06, cy+.5, .94), v3(cx-.2, cy+.5, .98))

	// 성 사이의 마을 집과 해자의 통나무배
	for i, a := range []float64{gOut - 1.1, gOut + 2.9, gOut + 4.0} {
		r := 1.74
		x, y := cx+math.Cos(a)*r, cy+math.Sin(a)*r
		stiltHouseF60(m, x-.17, y-.1, x+.17, y+.1, .05, .1, .13, .17, thatch.Scale(.9+.05*float64(i)), false)
	}
	// 대숲
	m.Begin(2)
	for i, a := range []float64{gOut + .5, gOut - .55, gOut + 2.2, gOut + 3.4, gOut - 2.0, gOut + 4.6} {
		r := 1.72 + .04*float64(i%2)
		if i >= 4 {
			r = 1.12
		}
		x, y := cx+math.Cos(a)*r, cy+math.Sin(a)*r
		for k := 0; k < 6; k++ {
			b := 2 * math.Pi * float64(k) / 6
			q := v3(x+math.Cos(b)*.035, y+math.Sin(b)*.035, .05)
			t := q.Add(v3(math.Cos(b)*.1, math.Sin(b)*.1, .5+.14*hashF60(i*6+k)))
			m.SetMat(MatPlank)
			m.Rod(q, t, .009, .006, 3, hexc(0x8aa04a))
			m.SetMat(MatLeaf)
			m.Ellipsoid(lerp3(q, t, .7), t.Add(v3(math.Cos(b)*.05, math.Sin(b)*.05, .03)), .05, 4, hexc(0x5c9a3e).Scale(.9+.2*hashF60(i+k)))
		}
	}
	// 전각 앞의 큰 쇠뇌(까오로의 신기한 쇠뇌 전설)
	m.Begin(3)
	m.SetMat(MatPlank)
	{
		x, y := cx-.05, cy+.4
		wood := hexc(0x7a5230)
		m.Box(x-.03, y-.03, .06, x+.03, y+.03, .2, wood, wood)
		m.Rod(v3(x, y-.12, .22), v3(x, y+.16, .22), .014, .012, 4, wood)
		m.Rod(v3(x-.16, y+.06, .22), v3(x, y+.14, .22), .01, .008, 3, wood.Scale(1.2))
		m.Rod(v3(x+.16, y+.06, .22), v3(x, y+.14, .22), .01, .008, 3, wood.Scale(1.2))
	}
	m.Begin(3)
	m.SetMat(MatPlank)
	for _, a := range []float64{gOut + .9, gOut - 1.6} {
		r := rOut(a) + .15 + .085
		t := v3(-math.Sin(a), math.Cos(a), 0)
		c := v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, .075)
		m.Ellipsoid(c.Sub(t.Mul(.14)), c.Add(t.Mul(.14)), .03, 5, hexc(0x5a3e26))
	}
}
