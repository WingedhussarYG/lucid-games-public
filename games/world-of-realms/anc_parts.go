package main

import "math"

// 고대 견본 부품: 기둥 주범, 박공, 스토아, 평지붕 상자와 흉벽, 성벽과 탑, 지구라트, 흙 둑, 봉분, 고인돌, 고분.

// 기둥 꼴
const (
	colDoric   = iota // 도리스: 굵은 몸 + 납작한 판 기둥머리
	colIonic          // 이오니아: 가는 몸 + 양쪽 소용돌이
	colCorinth        // 코린트: 가는 몸 + 위로 벌어진 잎 기둥머리
	colMinoan         // 미노아: 아래가 가는 붉은 나무 기둥 + 검은 둥근 머리
	colPapyrus        // 이집트: 굵은 다발 기둥 + 꽃봉오리 머리
	colPost           // 나무 기둥
	colPersian        // 페르시아: 가늘고 높은 홈 기둥 + 황소 머리
)

// acol은 기둥 하나를 세운다.
func acol(m *Mesh, x, y, z0, h, r float64, kind int, c, cap RGB) {
	old := m.SetMat(MatMarble)
	defer m.SetMat(old)
	switch kind {
	case colDoric:
		m.Lathe(x, y, z0, h*0.92, [][2]float64{{0, r}, {0.6, r * 0.93}, {1, r * 0.8}}, 10, c, false)
		m.Lathe(x, y, z0+h*0.92, h*0.04, [][2]float64{{0, r * 0.82}, {1, r * 1.12}}, 10, c, false)
		m.Box(x-r*1.2, y-r*1.2, z0+h*0.96, x+r*1.2, y+r*1.2, z0+h, c.Scale(1.05), c.Scale(1.05))
	case colIonic, colCorinth:
		m.Lathe(x, y, z0, 0.02, [][2]float64{{0, r * 1.3}, {1, r * 1.2}}, 10, c, false)
		m.Lathe(x, y, z0+0.02, h*0.88, [][2]float64{{0, r * 0.85}, {1, r * 0.75}}, 10, c, false)
		if kind == colIonic {
			m.Box(x-r*1.3, y-r*0.6, z0+h*0.9, x+r*1.3, y+r*0.6, z0+h*0.96, c, c)
			for _, s := range []float64{-1, 1} {
				m.LatheAxis(v3(x+s*r*1.1, y-r*0.6, z0+h*0.92), v3(0, 1, 0), r*1.2, [][2]float64{{0, r * 0.38}, {1, r * 0.38}}, 8, c.Scale(0.95), true)
			}
		} else {
			m.Lathe(x, y, z0+h*0.88, h*0.09, [][2]float64{{0, r * 0.78}, {0.5, r * 1.0}, {1, r * 1.35}}, 10, c.Scale(0.96), false)
		}
		m.Box(x-r*1.25, y-r*1.25, z0+h*0.96, x+r*1.25, y+r*1.25, z0+h, c.Scale(1.05), c.Scale(1.05))
	case colMinoan:
		m.SetMat(MatPlank)
		m.Lathe(x, y, z0, h*0.88, [][2]float64{{0, r * 0.7}, {1, r * 1.05}}, 10, c, false)
		m.Lathe(x, y, z0+h*0.88, h*0.08, [][2]float64{{0, r * 1.1}, {0.5, r * 1.45}, {1, r * 1.1}}, 10, cap, false)
		m.Box(x-r*1.3, y-r*1.3, z0+h*0.96, x+r*1.3, y+r*1.3, z0+h, cap, cap)
	case colPapyrus:
		m.SetMat(MatCut)
		m.Lathe(x, y, z0, h*0.8, [][2]float64{{0, r * 0.85}, {0.1, r * 1.05}, {1, r * 0.85}}, 10, c, false)
		m.Lathe(x, y, z0+h*0.8, h*0.15, [][2]float64{{0, r * 0.85}, {0.5, r * 1.35}, {1, r * 0.9}}, 10, cap, false)
		m.Box(x-r, y-r, z0+h*0.95, x+r, y+r, z0+h, c, c)
	case colPost:
		m.SetMat(MatPlank)
		m.Rod(v3(x, y, z0), v3(x, y, z0+h), r, r*0.9, 6, c)
	case colPersian:
		m.SetMat(MatCut)
		m.Lathe(x, y, z0, h*0.06, [][2]float64{{0, r * 1.6}, {0.5, r * 1.5}, {1, r * 0.9}}, 10, c, false)
		m.Lathe(x, y, z0+h*0.06, h*0.8, [][2]float64{{0, r * 0.8}, {1, r * 0.7}}, 10, c, false)
		// 황소 앞몸 둘이 등을 맞댄 기둥머리
		m.Box(x-r*2.0, y-r*0.7, z0+h*0.86, x+r*2.0, y+r*0.7, z0+h, cap, cap)
		for _, s := range []float64{-1, 1} {
			m.Sphere(x+s*r*2.1, y, z0+h*0.93, r*0.65, 6, cap)
		}
	}
}

// colRow: a에서 b까지 n개 기둥
func colRow(m *Mesh, a, b V3, n int, h, r float64, kind int, c, cap RGB) {
	for i := 0; i < n; i++ {
		t := ternF(n == 1, 0.5, float64(i)/float64(max(1, n-1)))
		p := lerp3(a, b, t)
		acol(m, p.X, p.Y, p.Z, h, r, kind, c, cap)
	}
}

// gableP: 그리스·로마식 낮은 박공 지붕(채색 프리즈 + 박공벽)
func gableP(m *Mesh, x0, y0, x1, y1, z float64, roof, tymp, frieze, frieze2 RGB, pitch float64) float64 {
	m.SetMat(MatMarble)
	m.Box(x0, y0, z, x1, y1, z+0.08, tymp, tymp)
	if frieze != (RGB{}) {
		m.SetMat(MatFlat)
		alongX := x1-x0 >= y1-y0
		f := wface{'y', y1}
		u0, u1 := x0, x1
		if !alongX {
			f, u0, u1 = wface{'x', x1}, y0, y1
		}
		k := 0
		for u := u0; u+0.06 <= u1; u += 0.08 {
			f.quad(m, ternRGB(k%2 == 0, frieze, frieze2), u, z+0.015, u+0.05, z+0.065, 0.003)
			k++
		}
	}
	p := &eaRoofP{form: eaGable, o: 0.05, pitch: pitch, sag: 0, roof: roof, eave: tymp.Scale(0.92), gable: tymp, ridgeH: 0.02}
	return 0.08 + eaRoof(m, p, x0, y0, x1, y1, z+0.08)
}

// steps: 계단 기단(층마다 안으로)
func steps(m *Mesh, x0, y0, x1, y1 float64, n int, sh, in float64, c RGB) float64 {
	old := m.SetMat(MatMarble)
	defer m.SetMat(old)
	for i := 0; i < n; i++ {
		f := float64(i) * in
		m.Box(x0+f, y0+f, float64(i)*sh, x1-f, y1-f, float64(i+1)*sh, c.Scale(0.95), c)
	}
	return float64(n) * sh
}

// periTemple: 둘레 기둥 신전(기단 + 안 몸체 + 기둥 + 박공). 꼭대기 높이
func periTemple(m *Mesh, x0, y0, x1, y1, h float64, nFront int, kind int, c, wall, roof, fr1, fr2 RGB) float64 {
	m.Begin(1)
	z := steps(m, x0-0.15, y0-0.15, x1+0.15, y1+0.15, 3, 0.055, 0.05, c)
	m.SetMat(MatMarble)
	m.Box(x0+0.25, y0+0.25, z, x1-0.25, y1-0.25, z+h, wall, wall)
	alongX := x1-x0 >= y1-y0
	r := ternF(kind == colDoric, 0.05, 0.04)
	if alongX {
		nSide := int(math.Round(float64(nFront)*(x1-x0)/(y1-y0))) + 1
		colRow(m, v3(x1, y0, z), v3(x1, y1, z), nFront, h, r, kind, c, c)
		colRow(m, v3(x0, y0, z), v3(x0, y1, z), nFront, h, r, kind, c, c)
		colRow(m, v3(x0, y1, z), v3(x1, y1, z), nSide, h, r, kind, c, c)
		colRow(m, v3(x0, y0, z), v3(x1, y0, z), nSide, h, r, kind, c, c)
	} else {
		nSide := int(math.Round(float64(nFront)*(y1-y0)/(x1-x0))) + 1
		colRow(m, v3(x0, y1, z), v3(x1, y1, z), nFront, h, r, kind, c, c)
		colRow(m, v3(x0, y0, z), v3(x1, y0, z), nFront, h, r, kind, c, c)
		colRow(m, v3(x1, y0, z), v3(x1, y1, z), nSide, h, r, kind, c, c)
		colRow(m, v3(x0, y0, z), v3(x0, y1, z), nSide, h, r, kind, c, c)
	}
	m.Begin(2)
	return z + h + gableP(m, x0-0.06, y0-0.06, x1+0.06, y1+0.06, z+h, roof, c, fr1, fr2, 0.42)
}

// stoa: 뒷벽 + 앞(+y 또는 +x) 기둥 한 줄 + 외쪽 지붕. 2층이면 위층 기둥 꼴 kind2
func stoa(m *Mesh, x0, y0, x1, y1, h float64, kind int, c, wall, roof RGB, frontX bool) {
	m.Begin(1)
	z := steps(m, x0-0.06, y0-0.06, x1+0.06, y1+0.06, 2, 0.04, 0.03, c)
	m.SetMat(MatMarble)
	if frontX {
		m.Box(x0, y0, z, x0+0.12, y1, z+h, wall, wall)
		n := max(3, int((y1-y0)/0.28))
		colRow(m, v3(x1-0.05, y0+0.05, z), v3(x1-0.05, y1-0.05, z), n, h, 0.04, kind, c, c)
		for i := 0; i < n-1; i++ {
			y := y0 + 0.05 + (y1-y0-0.1)*(float64(i)+0.5)/float64(n-1)
			m.SetMat(MatFlat)
			wface{'x', x0 + 0.12}.quad(m, hexc(0x2a2420), y-0.06, z, y+0.06, z+h*0.7, 0.003)
		}
	} else {
		m.Box(x0, y0, z, x1, y0+0.12, z+h, wall, wall)
		n := max(3, int((x1-x0)/0.28))
		colRow(m, v3(x0+0.05, y1-0.05, z), v3(x1-0.05, y1-0.05, z), n, h, 0.04, kind, c, c)
		for i := 0; i < n-1; i++ {
			x := x0 + 0.05 + (x1-x0-0.1)*(float64(i)+0.5)/float64(n-1)
			m.SetMat(MatFlat)
			wface{'y', y0 + 0.12}.quad(m, hexc(0x2a2420), x-0.06, z, x+0.06, z+h*0.7, 0.003)
		}
	}
	m.Begin(2)
	gableP(m, x0-0.04, y0-0.04, x1+0.04, y1+0.04, z+h, roof, c, RGB{}, RGB{}, 0.35)
}

// 평지붕 흉벽 꼴
const (
	parLip     = iota // 낮은 턱
	parStepped        // 계단 흉벽(메소포타미아·페르시아·팔미라)
	parSquare         // 네모 톱니
	parShields        // 네모 톱니 + 바깥에 둥근 방패 줄(아시리아)
	parNone
)

// parapet: a→b 선 위(높이 z)에 흉벽을 세운다. out은 바깥 쪽 법선
func parapet(m *Mesh, kind int, a, b V3, z, s float64, c, shield RGB) {
	d := b.Sub(a)
	l := d.Len()
	if l < 1e-6 || kind == parNone {
		return
	}
	d = d.Mul(1 / l)
	nrm := v3(-d.Y, d.X, 0)
	defer m.primBegin().primEnd()
	box := func(t0, t1, z0, z1, th float64, col RGB) {
		p0, p1 := lerp3(a, b, t0), lerp3(a, b, t1)
		q := nrm.Mul(th)
		m.Box(math.Min(p0.X, p1.X)-math.Abs(q.X)*0+math.Min(0, q.X), math.Min(p0.Y, p1.Y)+math.Min(0, q.Y), z0, math.Max(p0.X, p1.X)+math.Max(0, q.X), math.Max(p0.Y, p1.Y)+math.Max(0, q.Y), z1, col, col.Scale(1.05))
	}
	switch kind {
	case parLip:
		box(0, 1, z, z+s*0.5, -s*0.6, c)
	case parStepped:
		n := max(1, int(l/(s*2.2)))
		for i := 0; i < n; i++ {
			t0 := float64(i) / float64(n)
			t1 := float64(i+1) / float64(n)
			w := (t1 - t0)
			box(t0+w*0.1, t1-w*0.1, z, z+s*0.45, -s*0.5, c)
			box(t0+w*0.28, t1-w*0.28, z+s*0.45, z+s*0.9, -s*0.5, c)
			box(t0+w*0.42, t1-w*0.42, z+s*0.9, z+s*1.3, -s*0.5, c)
		}
	case parSquare, parShields:
		n := max(1, int(l/(s*1.8)))
		box(0, 1, z, z+s*0.3, -s*0.6, c)
		for i := 0; i < n; i++ {
			t0 := (float64(i) + 0.2) / float64(n)
			t1 := (float64(i) + 0.75) / float64(n)
			box(t0, t1, z+s*0.3, z+s*1.0, -s*0.6, c)
			if kind == parShields {
				pp := lerp3(a, b, (t0+t1)/2).Add(nrm.Mul(0.012)).Add(v3(0, 0, z+s*0.45))
				m.LatheAxis(pp, nrm, 0.012, [][2]float64{{0, s * 0.42}, {1, s * 0.38}}, 10, shield.Scale(ternF(i%2 == 0, 1, 0.85)), true)
			}
		}
	}
}

// flatBox: 흙벽돌·돌 상자 + 평지붕 + 흉벽(보이는 두 면만 흉벽 꼼꼼히)
func flatBox(m *Mesh, x0, y0, x1, y1, z0, h float64, mat Mat, wall RGB, par int, ps float64, shield RGB) float64 {
	m.SetMat(mat)
	m.Box(x0, y0, z0, x1, y1, z0+h, wall, wall.Scale(1.04))
	m.SetMat(mat)
	pts := []V3{v3(x0, y0, 0), v3(x0, y1, 0), v3(x1, y1, 0), v3(x1, y0, 0)}
	for i := 0; i < 4; i++ {
		parapet(m, par, pts[i], pts[(i+1)%4], z0+h, ps, wall, shield)
	}
	return z0 + h + ps
}

// niches: 벽면 세로 홈(니치·버팀벽 반복)
func niches(m *Mesh, f wface, u0, u1, z0, z1, step float64, c RGB) {
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	for u := u0 + step*0.5; u < u1-step*0.3; u += step {
		f.quad(m, c.Scale(0.78), u-step*0.18, z0+0.02, u+step*0.18, z1-0.03, 0.003)
	}
}

// towerWall: 성벽 한 변(a→b)에 일정 간격으로 돌출 탑. kind: 0 네모 탑, 1 반원 보루, 2 둥근 탑
func towerWall(m *Mesh, a, b V3, h, t float64, mat Mat, c RGB, par int, ps float64, tw, th float64, every float64, kind int, shield RGB) {
	d := b.Sub(a)
	l := d.Len()
	d = d.Mul(1 / l)
	nrm := v3(-d.Y, d.X, 0)
	m.SetMat(mat)
	o0, i0 := nrm.Mul(t/2), nrm.Mul(-t/2)
	q := []V3{a.Add(o0), b.Add(o0), b.Add(i0), a.Add(i0)}
	var lo, hi V3
	lo, hi = q[0], q[0]
	for _, p := range q {
		lo = v3(math.Min(lo.X, p.X), math.Min(lo.Y, p.Y), 0)
		hi = v3(math.Max(hi.X, p.X), math.Max(hi.Y, p.Y), 0)
	}
	m.Box(lo.X, lo.Y, 0, hi.X, hi.Y, h, c, c.Scale(1.04))
	parapet(m, par, a.Add(o0), b.Add(o0), h, ps, c, shield)
	if every <= 0 {
		return
	}
	n := max(1, int(l/every))
	for i := 0; i <= n; i++ {
		p := lerp3(a, b, float64(i)/float64(n)).Add(nrm.Mul(t * 0.3))
		m.SetMat(mat)
		switch kind {
		case 0:
			m.Box(p.X-tw/2, p.Y-tw/2, 0, p.X+tw/2, p.Y+tw/2, th, c.Scale(0.97), c)
			pts := []V3{v3(p.X-tw/2, p.Y-tw/2, 0), v3(p.X-tw/2, p.Y+tw/2, 0), v3(p.X+tw/2, p.Y+tw/2, 0), v3(p.X+tw/2, p.Y-tw/2, 0)}
			for k := 0; k < 4; k++ {
				parapet(m, par, pts[k], pts[(k+1)%4], th, ps, c, shield)
			}
		case 1, 2:
			m.Cylinder(p.X, p.Y, 0, th, tw/2, 12, c.Scale(0.97))
			if par != parNone {
				m.Cylinder(p.X, p.Y, th, ps*0.6, tw/2*1.02, 12, c)
			}
		}
	}
}

// wallLoop: 네모 성벽(네 변) + 탑. 앞(+y) 가운데 gap만큼 문
func wallLoop(m *Mesh, x0, y0, x1, y1, h, t float64, mat Mat, c RGB, par int, ps, tw, th, every float64, kind int, shield RGB, gap float64) {
	m.Begin(1)
	pts := []V3{v3(x0, y0, 0), v3(x0, y1, 0), v3(x1, y1, 0), v3(x1, y0, 0)}
	for i := 0; i < 4; i++ {
		a, b := pts[i], pts[(i+1)%4]
		if i == 1 && gap > 0 {
			mid := lerp3(a, b, 0.5)
			dd := b.Sub(a).Norm().Mul(gap / 2)
			towerWall(m, a, mid.Sub(dd), h, t, mat, c, par, ps, tw, th, every, kind, shield)
			towerWall(m, mid.Add(dd), b, h, t, mat, c, par, ps, tw, th, every, kind, shield)
			continue
		}
		towerWall(m, a, b, h, t, mat, c, par, ps, tw, th, every, kind, shield)
	}
}

// ziggurat: 층층 기단(층마다 색), 계단 수(1 앞, 3 앞·양옆), 꼭대기 사당. 꼭대기 높이
func ziggurat(m *Mesh, cx, cy, w, d float64, tiers []RGB, th, in float64, stairs int, shrine RGB) float64 {
	old := m.SetMat(MatBrick)
	defer m.SetMat(old)
	z := 0.0
	for i, c := range tiers {
		f := float64(i) * in
		m.Box(cx-w/2+f, cy-d/2+f, z, cx+w/2-f, cy+d/2-f, z+th, c, c.Scale(1.05))
		niches(m, wface{'y', cy + d/2 - f}, cx-w/2+f, cx+w/2-f, z, z+th, 0.16, c)
		niches(m, wface{'x', cx + w/2 - f}, cy-d/2+f, cy+d/2-f, z, z+th, 0.16, c)
		m.SetMat(MatBrick)
		z += th
	}
	top := z
	// 정면 계단(+y)
	m.SetMat(MatCut)
	sc := tiers[0].Scale(0.85)
	m.Face(sc, v3(cx-0.12, cy+d/2+0.35, 0), v3(cx+0.12, cy+d/2+0.35, 0), v3(cx+0.12, cy+d/2-in*float64(len(tiers)-1), top), v3(cx-0.12, cy+d/2-in*float64(len(tiers)-1), top))
	if stairs >= 3 {
		for _, s := range []float64{-1, 1} {
			m.Face(sc, v3(cx+s*w*0.48, cy+d/2+0.1, 0), v3(cx+s*w*0.48, cy+d/2+0.3, 0), v3(cx+s*0.14, cy+d/2+0.05, th*1.0), v3(cx+s*0.14, cy+d/2-0.12, th*1.0))
		}
	}
	if shrine != (RGB{}) {
		f := float64(len(tiers)) * in
		m.SetMat(MatMud)
		m.Box(cx-w/2+f+0.05, cy-d/2+f+0.05, top, cx+w/2-f-0.05, cy+d/2-f-0.05, top+0.28, shrine, shrine)
		top += 0.28
	}
	return top
}

// earthBank: 점들(닫힌 고리)을 따라 흙 둑(사다리꼴 단면)
func earthBank(m *Mesh, pts []V3, h, w float64, c RGB, closed bool) {
	old := m.SetMat(MatMud)
	defer m.SetMat(old)
	defer m.primBegin().primEnd()
	n := len(pts)
	lim := n - 1
	if closed {
		lim = n
	}
	for i := 0; i < lim; i++ {
		a, b := pts[i], pts[(i+1)%n]
		d := b.Sub(a)
		if d.Len() < 1e-6 {
			continue
		}
		s := v3(-d.Y, d.X, 0).Norm()
		ob, ib := s.Mul(w/2), s.Mul(-w/2)
		ot, it := s.Mul(w*0.18), s.Mul(-w*0.18)
		up := v3(0, 0, h)
		m.Face(c, a.Add(ob), b.Add(ob), b.Add(ot).Add(up), a.Add(ot).Add(up))
		m.Face(c.Scale(0.92), a.Add(ib), b.Add(ib), b.Add(it).Add(up), a.Add(it).Add(up))
		m.Face(c.Scale(1.06), a.Add(ot).Add(up), b.Add(ot).Add(up), b.Add(it).Add(up), a.Add(it).Add(up))
	}
}

// ringPts: 원(또는 타원) 위 점
func ringPts(cx, cy, rx, ry float64, n int) []V3 {
	var p []V3
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		p = append(p, v3(cx+math.Cos(a)*rx, cy+math.Sin(a)*ry, 0))
	}
	return p
}

// water: 물 면(해자·강)
func water(m *Mesh, pts ...V3) {
	m.Begin(0)
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	for i := range pts {
		pts[i].Z = 0.012
	}
	m.Face(hexc(0x3a6a7a), pts...)
}

// moatRing: 사각 해자(바깥 x0..x1, 폭 w)
func moatRing(m *Mesh, x0, y0, x1, y1, w float64) {
	water(m, v3(x0, y1-w, 0), v3(x1, y1-w, 0), v3(x1, y1, 0), v3(x0, y1, 0))
	water(m, v3(x1-w, y0, 0), v3(x1, y0, 0), v3(x1, y1-w, 0), v3(x1-w, y1-w, 0))
	water(m, v3(x0, y0, 0), v3(x1-w, y0, 0), v3(x1-w, y0+w, 0), v3(x0, y0+w, 0))
	water(m, v3(x0, y0+w, 0), v3(x0+w, y0+w, 0), v3(x0+w, y1-w, 0), v3(x0, y1-w, 0))
}

// tumulus: 흙 봉분(풀 덮임) + 돌 입구 길
func tumulus(m *Mesh, cx, cy, r, h float64, grass, stone RGB) {
	m.Begin(1)
	old := m.SetMat(MatGround)
	defer m.SetMat(old)
	m.Lathe(cx, cy, 0, h, [][2]float64{{0, r}, {0.35, r * 0.9}, {0.7, r * 0.62}, {1, r * 0.05}}, 16, grass, true)
	m.SetMat(MatCut)
	m.Box(cx-0.1, cy+r*0.75, 0, cx+0.1, cy+r*1.15, h*0.35, stone, stone)
	m.SetMat(MatFlat)
	wface{'y', cy + r*1.15}.quad(m, hexc(0x1e1a16), cx-0.05, 0, cx+0.05, h*0.26, 0.004)
}

// dolmen: 탁자식 고인돌(받침돌 둘 + 큰 덮개돌)
func dolmen(m *Mesh, cx, cy, s float64, c RGB) {
	old := m.SetMat(MatRock)
	defer m.SetMat(old)
	m.Box(cx-0.3*s, cy-0.28*s, 0, cx-0.22*s, cy+0.28*s, 0.42*s, c.Scale(0.92), c)
	m.Box(cx+0.22*s, cy-0.28*s, 0, cx+0.3*s, cy+0.28*s, 0.42*s, c.Scale(0.92), c)
	m.Box(cx-0.48*s, cy-0.4*s, 0.42*s, cx+0.5*s, cy+0.42*s, 0.52*s, c, c.Scale(1.06))
}

// haniwa: 원통 하니와 하나
func haniwa(m *Mesh, x, y, z float64, c RGB) {
	m.Cylinder(x, y, z, 0.07, 0.022, 6, c)
}

// kofun: 열쇠 구멍 모양 무덤(원분 + 사다리꼴 방분, 2단) + 둘레 하니와 줄 + 해자. 앞(방분) +y
func kofun(m *Mesh, cx, cy, s float64, grass, terra RGB) {
	water(m, ringPts(cx, cy-0.15*s, 0.9*s, 0.85*s, 18)...)
	m.Begin(1)
	old := m.SetMat(MatGround)
	defer m.SetMat(old)
	for k, f := range []float64{1, 0.7} {
		z := float64(k) * 0.14 * s
		m.Lathe(cx, cy-0.3*s, z, 0.14*s, [][2]float64{{0, 0.6 * s * f}, {1, 0.52 * s * f}}, 16, grass.Scale(1-0.05*float64(k)), true)
		w0, w1 := 0.28*s*f, 0.55*s*f
		y0, y1 := cy-0.2*s, cy+0.55*s*f
		m.Face(grass, v3(cx-w0, y0, z+0.14*s), v3(cx+w0, y0, z+0.14*s), v3(cx+w1, y1, z+0.14*s), v3(cx-w1, y1, z+0.14*s))
		m.Face(grass.Scale(0.92), v3(cx-w1, y1, z), v3(cx+w1, y1, z), v3(cx+w1, y1, z+0.14*s), v3(cx-w1, y1, z+0.14*s))
		m.Face(grass.Scale(0.95), v3(cx+w0, y0, z), v3(cx+w1, y1, z), v3(cx+w1, y1, z+0.14*s), v3(cx+w0, y0, z+0.14*s))
	}
	m.SetMat(MatMud)
	for i := 0; i < 16; i++ {
		a := float64(i) / 16 * 2 * math.Pi
		haniwa(m, cx+math.Cos(a)*0.6*s, cy-0.3*s+math.Sin(a)*0.6*s, 0, terra)
	}
	for i := 0; i < 5; i++ {
		x := cx - 0.5*s + float64(i)*0.25*s
		haniwa(m, x, cy+0.58*s, 0, terra)
	}
	// 꼭대기 가형 하니와
	m.Box(cx-0.06*s, cy-0.36*s, 0.28*s, cx+0.06*s, cy-0.24*s, 0.34*s, terra, terra)
	m.Pyramid(cx-0.07*s, cy-0.37*s, cx+0.07*s, cy-0.23*s, 0.34*s, 0.06*s, terra.Scale(0.9))
}
