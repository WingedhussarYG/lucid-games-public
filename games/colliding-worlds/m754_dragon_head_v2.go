package main

// 사실적인 동양 용 머리 (뱃머리 장식). dragonHead(m679_ships.go)가 이 모형을 쓴다.
//
// 기존 dragonHead(m679_ships.go)는 막대 1 + 6각 타원체 1 + 삼각형 2장(혀·턱) + 직선 뿔 2 + 공 눈 2로
// 이루어져 "갈색 감자에 노란 이쑤시개"처럼 보인다. 이 견본은 같은 엔진 기본기(Face/Rod/Ellipsoid/Cone)만
// 써서 다음을 만든다.
//   - 단면을 이어 붙인 로프트(꼭짓점 공유 → zbuf 경로에서 법선이 부드럽게 이어진다. 둘레 16각 = 22.5°라
//     zCrease 40° 안에 들어간다. 기존 8각 타원체는 45°라 매끈하게 이어지지 않는다).
//   - 두개골(뒤통수→눈두덩→콧등 잘록→코망울), 따로 벌어지는 아래턱, 입천장·목구멍, 윗/아랫니와 송곳니,
//     눈두덩 능선과 노란 눈+세로 동공, 뒤로 휘는 사슴뿔(가지 포함), 휘어 늘어지는 수염, 턱수염·뺨 갈기,
//     등 비늘 돌기, 위는 짙고 배(턱 밑)는 밝은 색 그라데이션 + 비늘 줄 무늬.
// dragonHeadV2는 dragonHead와 같은 인자(밑점, 크기, 목 길이, 몸 색, 금색)를 받는 drop-in 대체다.

import "math"

type rvSec struct {
	x, w, h, zc float64 // 앞뒤 위치, 반너비, 반높이, 중심 높이 (머리 길이 = 1 기준)
	flatTop     float64 // 위쪽 납작함(1 = 원형)
	flatBot     float64 // 아래쪽 납작함
}

// rvLoft: 단면 고리를 이어 매끈한 몸을 만든다. 끝은 tipX에서 한 점으로 모인다(0이면 막는 면).
func rvLoft(m *Mesh, secs []rvSec, n int, tipX, tipZ float64, xf func(V3) V3, col func(i, k int, up float64) RGB) {
	ring := func(s rvSec) []V3 {
		pts := make([]V3, n)
		for k := 0; k < n; k++ {
			a := 2 * math.Pi * float64(k) / float64(n)
			c, sn := math.Cos(a), math.Sin(a)
			h := s.h
			if sn > 0 {
				h *= s.flatTop
			} else {
				h *= s.flatBot
			}
			// 약간 각진 초타원(완전 원통보다 두개골답게)
			cy := math.Copysign(math.Pow(math.Abs(c), 0.8), c)
			sz := math.Copysign(math.Pow(math.Abs(sn), 0.9), sn)
			pts[k] = xf(v3(s.x, cy*s.w, s.zc+sz*h))
		}
		return pts
	}
	prev := ring(secs[0])
	// 뒤 막음
	back := make([]V3, n)
	for k := range back {
		back[n-1-k] = prev[k]
	}
	m.Face(col(0, 0, 0), back...)
	for i := 1; i < len(secs); i++ {
		cur := ring(secs[i])
		for k := 0; k < n; k++ {
			j := (k + 1) % n
			up := math.Sin(2 * math.Pi * (float64(k) + 0.5) / float64(n))
			m.Face(col(i, k, up), prev[k], prev[j], cur[j], cur[k])
		}
		prev = cur
	}
	if tipX != 0 {
		tip := xf(v3(tipX, 0, tipZ))
		for k := 0; k < n; k++ {
			j := (k + 1) % n
			up := math.Sin(2 * math.Pi * (float64(k) + 0.5) / float64(n))
			m.Face(col(len(secs), k, up), prev[k], prev[j], tip)
		}
	} else {
		m.Face(col(len(secs), 0, 0), prev...)
	}
}

// rvCurve: 점열을 따라 가늘어지는 막대(뿔·수염).
func rvCurve(m *Mesh, pts []V3, r0, r1 float64, n int, c RGB) {
	for i := 1; i < len(pts); i++ {
		t0 := float64(i-1) / float64(len(pts)-1)
		t1 := float64(i) / float64(len(pts)-1)
		m.Rod(pts[i-1], pts[i], r0+(r1-r0)*t0, r0+(r1-r0)*t1, n, c)
	}
}

// rvTube: 점열을 따라 고리를 이어 한 덩어리 관을 만든다(이음매·막음면 없이 매끈하게, 끝은 뾰족).
func rvTube(m *Mesh, pts []V3, r0, r1 float64, n int, c RGB) {
	if len(pts) < 2 {
		return
	}
	var rings [][]V3
	ref := V3{0, 0, 1}
	for i, p := range pts {
		var d V3
		switch {
		case i == 0:
			d = pts[1].Sub(p)
		case i == len(pts)-1:
			d = p.Sub(pts[i-1])
		default:
			d = pts[i+1].Sub(pts[i-1])
		}
		d = d.Norm()
		if math.Abs(d.Dot(ref)) > 0.95 {
			ref = V3{1, 0, 0}
		}
		u := d.Cross(ref).Norm()
		w := u.Cross(d).Norm()
		ref = w // 다음 고리도 비슷한 방향을 쓰게(비틀림 방지)
		t := float64(i) / float64(len(pts)-1)
		r := r0 + (r1-r0)*t
		if i == len(pts)-1 {
			r = 0
		}
		ring := make([]V3, n)
		for k := 0; k < n; k++ {
			a := 2 * math.Pi * float64(k) / float64(n)
			ring[k] = p.Add(u.Mul(math.Cos(a) * r)).Add(w.Mul(math.Sin(a) * r))
		}
		rings = append(rings, ring)
	}
	// 밑동 막음
	b := make([]V3, n)
	for k := range b {
		b[n-1-k] = rings[0][k]
	}
	m.Face(c.Scale(0.9), b...)
	for i := 1; i < len(rings); i++ {
		for k := 0; k < n; k++ {
			j := (k + 1) % n
			if i == len(rings)-1 {
				m.Face(c, rings[i-1][k], rings[i-1][j], pts[i])
			} else {
				m.Face(c, rings[i-1][k], rings[i-1][j], rings[i][j], rings[i][k])
			}
		}
	}
}

// rvTubeR: rvTube와 같되 반지름을 함수로, tip=false면 끝을 막는다.
func rvTubeR(m *Mesh, pts []V3, rf func(t float64) float64, n int, c RGB, tip bool) {
	var rings [][]V3
	ref := V3{0, 0, 1}
	for i, p := range pts {
		var d V3
		switch {
		case i == 0:
			d = pts[1].Sub(p)
		case i == len(pts)-1:
			d = p.Sub(pts[i-1])
		default:
			d = pts[i+1].Sub(pts[i-1])
		}
		d = d.Norm()
		if math.Abs(d.Dot(ref)) > 0.95 {
			ref = V3{1, 0, 0}
		}
		u := d.Cross(ref).Norm()
		w := u.Cross(d).Norm()
		ref = w
		r := rf(float64(i) / float64(len(pts)-1))
		ring := make([]V3, n)
		for k := 0; k < n; k++ {
			a := 2 * math.Pi * float64(k) / float64(n)
			ring[k] = p.Add(u.Mul(math.Cos(a) * r)).Add(w.Mul(math.Sin(a) * r))
		}
		rings = append(rings, ring)
	}
	for i := 1; i < len(rings); i++ {
		for k := 0; k < n; k++ {
			j := (k + 1) % n
			m.Face(c, rings[i-1][k], rings[i-1][j], rings[i][j], rings[i][k])
		}
	}
	_ = tip
}

// dragonHeadV2: dragonHead의 견본 대체. open: 0(다문 입)~1(크게 벌림).
func dragonHeadV2(m *Mesh, base V3, s, neck float64, col, gold RGB) {
	rvDragonHead(m, base, s, neck, col, gold, 0.35, 0.18)
}

func rvDragonHead(m *Mesh, base V3, s, neck float64, col, gold RGB, open, pitch float64) {
	L := 0.15 * s // 머리 길이(기존 머리+턱 길이와 비슷)
	neckTop := base.Add(v3(0.1*s*neck, 0, 0.1*s*neck))
	head := neckTop.Add(v3(0.02*s, 0, 0.0))
	cp, sp := math.Cos(pitch), math.Sin(pitch)
	// 머리 좌표(길이 1) → 세계: 약간 아래로 숙이고(pitch) 크기 L, head에 둔다
	xf := func(p V3) V3 {
		q := v3(p.X*cp+p.Z*sp, p.Y, -p.X*sp+p.Z*cp)
		return head.Add(q.Mul(L))
	}
	dark := col.Scale(0.62)
	belly := col.Mix(hexc(0xe8d39a), 0.55)
	mouth := hexc(0x6a1414)
	tooth := hexc(0xf2ead2)
	horn := gold.Mix(hexc(0xe8dcc0), 0.45)
	mane := gold.Mix(col, 0.25)
	whisk := gold.Mix(hexc(0xf4ecd8), 0.3)
	skinCol := func(i, k int, up float64) RGB {
		c := col
		if up > 0.35 {
			c = col.Mix(dark, (up-0.35)*0.9) // 위는 짙게
		} else if up < -0.2 {
			c = col.Mix(belly, math.Min(1, (-up-0.2)*1.6)) // 아래(턱 밑)는 밝은 배색
		}
		if (i+k)%2 == 0 { // 비늘 줄: 아주 옅은 체크로 결만 비친다
			c = c.Scale(0.95)
		}
		return c
	}

	m.Begin(1)
	old := m.SetMat(MatSkin)
	// 목: 머리 뒤통수 속으로 이어지는 하나의 관(비늘 띠 대신 위짙음/배밝음은 머리와 같은 규칙)
	nd := neckTop.Sub(base)
	if nd.Len() > 1e-6 {
		var np []V3
		for i := 0; i <= 5; i++ {
			t := float64(i) / 5
			np = append(np, base.Add(nd.Mul(t)).Add(v3(0, 0, 0.01*s*math.Sin(t*math.Pi))))
		}
		np = append(np, xf(v3(0.05, 0, 0.08))) // 머리 속까지
		rvTubeR(m, np, func(t float64) float64 { return (0.026 + 0.018*t) * s }, 14, col.Scale(0.95), false)
		// 목 아래 배 비늘판(밝은 색 반달)
		ax := nd.Norm()
		for i := 0; i < 4; i++ {
			p := base.Add(nd.Mul(0.15 + 0.22*float64(i)))
			r := (0.026 + 0.018*(0.15+0.22*float64(i))) * s
			m.Ellipsoid(p.Add(ax.Mul(-0.012*s)).Add(v3(0.004*s, 0, -r*0.6)), p.Add(ax.Mul(0.012*s)).Add(v3(0.004*s, 0, -r*0.6)), r*0.55, 10, belly)
		}
	}

	// 두개골 + 윗턱
	m.Begin(1)
	m.SetMat(MatSkin)
	rvLoft(m, []rvSec{
		{-0.26, 0.10, 0.10, 0.07, 1, 1},
		{-0.20, 0.18, 0.18, 0.07, 1, 0.9},
		{-0.02, 0.27, 0.27, 0.10, 1, 0.8},
		{0.16, 0.30, 0.28, 0.12, 0.95, 0.65}, // 광대
		{0.30, 0.27, 0.24, 0.12, 0.9, 0.55},  // 눈두덩
		{0.44, 0.20, 0.17, 0.08, 0.85, 0.6},  // 콧등 잘록
		{0.60, 0.17, 0.14, 0.06, 0.9, 0.65},
		{0.76, 0.19, 0.155, 0.07, 1.05, 0.65}, // 코망울
		{0.88, 0.18, 0.14, 0.065, 1.0, 0.7},
		{0.97, 0.12, 0.10, 0.05, 0.9, 0.7},
	}, 16, 1.02, 0.045, xf, skinCol)

	// 아래턱(경첩 x=0.02, z=-0.08에서 벌어진다)
	m.Begin(1)
	ja := 0.12 + 0.45*open
	hx, hz := 0.02, -0.08
	cj, sj := math.Cos(ja), math.Sin(ja)
	jxf := func(p V3) V3 {
		dx, dz := p.X-hx, p.Z-hz
		return xf(v3(hx+dx*cj+dz*sj, p.Y, hz-dx*sj+dz*cj))
	}
	jawCol := func(i, k int, up float64) RGB {
		if up < 0.2 {
			c := belly
			if (i+k)%2 == 0 {
				c = c.Scale(0.94)
			}
			return c
		}
		return col.Scale(0.92)
	}
	rvLoft(m, []rvSec{
		{-0.02, 0.22, 0.10, -0.08, 0.6, 1},
		{0.25, 0.21, 0.085, -0.11, 0.5, 1},
		{0.55, 0.16, 0.065, -0.11, 0.5, 1},
		{0.80, 0.13, 0.055, -0.10, 0.5, 1},
		{0.90, 0.10, 0.05, -0.095, 0.6, 1},
	}, 14, 0.95, -0.095, jxf, jawCol)

	// 입 안: 목구멍과 혀
	m.Begin(2)
	m.SetMat(MatFlat)
	m.Ellipsoid(xf(v3(0.0, 0, -0.06)), jxf(v3(0.78, 0, -0.06)), 0.11*L, 10, mouth)
	m.SetMat(MatSkin)
	rvTube(m, []V3{jxf(v3(0.1, 0, -0.05)), jxf(v3(0.45, 0, -0.04)), jxf(v3(0.72, 0, -0.02)), jxf(v3(0.82, 0, 0.02))}, 0.06*L, 0.02*L, 8, hexc(0xb83a32))

	// 이빨: 윗니는 아래로, 아랫니는 위로. 앞쪽 송곳니는 길게
	m.Begin(3)
	m.SetMat(MatCeramic)
	for _, sd := range []float64{-1, 1} {
		for k := 0; k < 6; k++ {
			x := 0.40 + 0.09*float64(k)
			w := 0.155 - 0.02*float64(k)*0.5
			if x > 0.84 {
				w = 0.12
			}
			ln := 0.05
			if k == 4 {
				ln = 0.12 // 위 송곳니
			}
			top := v3(x, sd*w, -0.015)
			m.Rod(xf(top), xf(top.Add(v3(0.01, -sd*0.01, -ln))), 0.022*L, 0.002*L, 6, tooth)
			lx := 0.30 + 0.09*float64(k)
			lw := 0.17 - 0.012*float64(k)
			lln := 0.045
			if k == 5 {
				lln = 0.1 // 아래 송곳니
			}
			lb := v3(lx, sd*lw, -0.05)
			m.Rod(jxf(lb), jxf(lb.Add(v3(0.0, 0, lln))), 0.02*L, 0.002*L, 6, tooth)
		}
	}

	// 눈두덩 능선, 눈, 콧구멍
	m.Begin(3)
	m.SetMat(MatSkin)
	for _, sd := range []float64{-1, 1} {
		m.Ellipsoid(xf(v3(0.12, sd*0.21, 0.31)), xf(v3(0.44, sd*0.17, 0.25)), 0.055*L, 10, col.Mix(dark, 0.5))
		// 눈 위로 솟은 눈썹 비늘
		for k := 0; k < 3; k++ {
			p := v3(0.18+0.09*float64(k), sd*(0.22-0.01*float64(k)), 0.33-0.02*float64(k))
			m.Rod(xf(p), xf(p.Add(v3(-0.12, sd*0.05, 0.07))), 0.025*L, 0.003*L, 6, mane)
		}
		m.SetMat(MatFlat)
		eye := v3(0.31, sd*0.235, 0.19)
		m.Ellipsoid(xf(eye.Add(v3(-0.06, 0, 0.005))), xf(eye.Add(v3(0.06, 0, -0.005))), 0.05*L, 10, hexc(0xf0c030))
		// 세로 동공
		pp := xf(eye.Add(v3(0.0, sd*0.045, 0)))
		m.Glow(hexc(0x140a04), pp.Add(v3(0, 0, 0.035*L)), pp.Add(v3(0.008*L, 0, 0)), pp.Add(v3(0, 0, -0.035*L)), pp.Add(v3(-0.008*L, 0, 0)))
		m.SetMat(MatSkin)
		// 콧구멍: 코망울 위 말린 콧방울 + 어두운 구멍
		nb := v3(0.86, sd*0.09, 0.16)
		m.Ellipsoid(xf(nb.Add(v3(-0.06, 0, -0.01))), xf(nb.Add(v3(0.07, sd*0.02, 0.0))), 0.05*L, 10, col)
		m.SetMat(MatFlat)
		m.Ellipsoid(xf(nb.Add(v3(0.04, sd*0.025, 0.025))), xf(nb.Add(v3(0.08, sd*0.03, 0.02))), 0.022*L, 8, hexc(0x1a0c08))
		m.SetMat(MatSkin)
	}

	// 사슴뿔: 뒤로 휘며 솟고 끝이 살짝 위로. 가지 하나
	m.Begin(4)
	m.SetMat(MatCeramic)
	hornPt := func(t, sd float64) V3 {
		return v3(0.06-0.25*t-0.55*t*t, sd*(0.15+0.12*t+0.06*t*t), 0.30+0.50*t-0.30*t*t)
	}
	for _, sd := range []float64{-1, 1} {
		var pts []V3
		for i := 0; i <= 8; i++ {
			pts = append(pts, xf(hornPt(float64(i)/8, sd)))
		}
		rvTube(m, pts, 0.08*L, 0.018*L, 10, horn)
		bp := hornPt(0.45, sd)
		rvTube(m, []V3{xf(bp.Add(v3(0.01, 0, -0.01))), xf(bp.Add(v3(0.05, sd*0.04, 0.09))), xf(bp.Add(v3(0.03, sd*0.07, 0.19)))}, 0.05*L, 0.016*L, 8, horn)
		// 뿔 밑동 고리(각질 마디)
		m.SetMat(MatSkin)
		m.Ellipsoid(xf(hornPt(-0.03, sd)), xf(hornPt(0.05, sd)), 0.09*L, 10, col.Mix(dark, 0.4))
		m.SetMat(MatCeramic)
	}

	// 수염: 코끝 옆에서 옆으로 나가 바람에 날리듯 뒤로 늘어지고 끝이 말린다
	m.Begin(4)
	m.SetMat(MatSkin)
	for _, sd := range []float64{-1, 1} {
		var pts []V3
		for i := 0; i <= 10; i++ {
			t := float64(i) / 10
			x := 0.86 + 0.06*t - 0.75*t*t
			y := sd * (0.17 + 0.40*t)
			z := 0.06 - 0.55*t + 0.22*t*t + 0.03*math.Sin(t*7)
			pts = append(pts, xf(v3(x, y, z)))
		}
		rvTube(m, pts, 0.026*L, 0.008*L, 6, whisk)
	}

	// 턱수염: 아래턱 끝에서 뒤로 흐르는 다발
	m.Begin(4)
	m.SetMat(MatSkin)
	for k := -2; k <= 2; k++ {
		y := 0.045 * float64(k)
		a := v3(0.6-0.04*math.Abs(float64(k)), y, -0.15)
		rvTube(m, []V3{jxf(a), jxf(a.Add(v3(-0.06, y*0.3, -0.12))), jxf(a.Add(v3(-0.16, y*0.6, -0.2))), jxf(a.Add(v3(-0.3, y, -0.22)))}, 0.04*L, 0.015*L, 7, mane.Scale(0.95-0.03*math.Abs(float64(k))))
	}
	// 뺨·뒤통수 갈기: 불꽃처럼 뒤로 휘는 털 다발(얇은 판 대신 관 → 어느 각도에서도 부피가 보인다)
	for _, sd := range []float64{-1, 1} {
		for k := 0; k < 4; k++ {
			fk := float64(k)
			// 부채꼴로 퍼지는 갈기: 위 다발은 위로, 아래 다발은 아래로 휘고 길이도 다르다
			root := v3(0.02+0.03*fk, sd*(0.25-0.01*fk), 0.24-0.11*fk)
			ln := []float64{0.42, 0.5, 0.4, 0.3}[k]
			lift := []float64{0.16, 0.06, -0.04, -0.12}[k]
			pts := []V3{xf(root),
				xf(root.Add(v3(-ln*0.35, sd*0.09, lift*0.3))),
				xf(root.Add(v3(-ln*0.7, sd*(0.14+0.02*fk), lift*0.75))),
				xf(root.Add(v3(-ln, sd*(0.15+0.03*fk), lift+0.06)))}
			rvTube(m, pts, 0.065*L, 0.022*L, 7, mane.Scale(1-0.07*float64(k%2)))
		}
	}

	// 등 비늘 돌기(뒤통수~목)
	m.Begin(4)
	m.SetMat(MatCeramic)
	for k := 0; k < 4; k++ {
		x := 0.12 - 0.13*float64(k)
		p := v3(x, 0, 0.35-0.04*float64(k))
		rvTube(m, []V3{xf(p), xf(p.Add(v3(-0.05, 0, 0.08))), xf(p.Add(v3(-0.13, 0, 0.12-0.02*float64(k))))}, 0.045*L, 0.015*L, 8, gold.Mix(col, 0.35))
	}
	m.SetMat(old)
}
