package main

import (
	"math"
	"os"
)

// wonderFine60: 문명 키 → 세밀화한 대기념물 그리기(각 wonder60_*.go의 init에서 등록)
var wonderFine60 = map[string]func(m *Mesh, civ *CivData, pc RGB){}

// 비교 시트용: REALMS_WONDER60=0이면 예전 대기념물
var wonder60On = os.Getenv("REALMS_WONDER60") != "0"

// 6.0.0 대기념물 보강.
// wonder60은 새로 만든 대기념물(투피남바 방책 마을)을 그리고, wonderFine60(wonder60_fine.go)은
// 기존 대기념물 위에 실제 유적의 세부(창·기둥·처마·장식 띠 등)를 덧붙인다.
// 굽는 것은 대기념물을 지을 때 한 번이라 실행 중 부담은 없다.

// wonder60: 새 조리법이면 그리고 true
func wonder60(m *Mesh, civ *CivData, pc RGB) bool {
	if !wonder60On {
		return false
	}
	switch civ.Wonder.Recipe {
	case "tupinamba60":
		tupinambaVillage60(m, pc)
		return true
	}
	return false
}

// maloca60: 투피남바 긴 집(말로카·오카). 땅까지 내려온 둥근 등 모양 야자 잎 지붕, 낮은 문.
// (cx, cy) 중심에서 ang 방향으로 길이 L, 폭 W, 높이 H. door는 문이 나는 쪽(+1/-1, 길이 축의 옆)
func maloca60(m *Mesh, cx, cy, ang, L, W, H float64, thatch, wood RGB, door float64) {
	dx, dy := math.Cos(ang), math.Sin(ang)
	px, py := -dy, dx
	const n = 8
	p := func(u, a float64) V3 {
		v := -math.Cos(a) * W / 2
		return v3(cx+dx*u+px*v, cy+dy*u+py*v, math.Sin(a)*H)
	}
	m.Begin(2)
	om := m.SetMat(MatThatch)
	defer m.SetMat(om)
	for i := 0; i < n; i++ {
		a0, a1 := math.Pi*float64(i)/n, math.Pi*float64(i+1)/n
		// 엮은 잎 층: 띠마다 밝기를 달리한다
		c := thatch.Scale(.9 + .12*math.Sin((a0+a1)/2))
		if i%2 == 1 {
			c = c.Scale(.95)
		}
		m.Face(c, p(-L/2, a0), p(L/2, a0), p(L/2, a1), p(-L/2, a1))
	}
	for _, u := range []float64{-L / 2, L / 2} {
		var pts []V3
		for i := 0; i <= n; i++ {
			pts = append(pts, p(u, math.Pi*float64(i)/n))
		}
		if u > 0 {
			for i, j := 0, len(pts)-1; i < j; i, j = i+1, j-1 {
				pts[i], pts[j] = pts[j], pts[i]
			}
		}
		m.Face(thatch.Scale(.8), pts...)
	}
	// 등마루를 누르는 장대와 지붕 띠
	m.SetMat(MatPlank)
	m.Rod(p(-L/2-.03, math.Pi/2).Add(v3(0, 0, .012)), p(L/2+.03, math.Pi/2).Add(v3(0, 0, .012)), .014, .014, 4, wood)
	// 낮은 문(안마당 쪽으로 셋)
	m.Begin(3)
	m.SetMat(MatFlat)
	a := math.Pi / 2 * (1 - door) // door +1 → 각도 0 쪽, -1 → π 쪽
	for _, u := range []float64{-L * .3, 0, L * .3} {
		lo, hi := a+.02*door, a+.42*door
		q := func(du, aa float64) V3 {
			b := p(u+du, aa)
			return v3(b.X-px*math.Cos(aa)*.012, b.Y-py*math.Cos(aa)*.012, b.Z+.004)
		}
		m.Face(hexc(0x1e1810), q(-.05, lo), q(.05, lo), q(.05, hi), q(-.05, hi))
	}
}

// tupinambaVillage60: 투피남바 방책 마을(타바).
// 한스 슈타덴(1557)의 기록과 테오도르 드 브리의 판화: 붉게 칠한 굵은 말뚝을 둥글게 두른 바깥 방책,
// 화살 구멍을 낸 흰 판자 안쪽 방책, 가운데 마당을 둘러싼 둥근 지붕 긴 집 넷, 문 양옆 장대에 건 전리품.
func tupinambaVillage60(m *Mesh, pc RGB) {
	const cx, cy = 2.5, 2.5
	red, redD := hexc(0xb04a30), hexc(0x8a3422)
	pale := hexc(0xd8c8a0)
	thatch, wood := hexc(0x8e8c48), hexc(0x6a5034)
	gate := math.Pi / 4 // 문은 앞쪽(+x, +y)
	near := func(a, b, w float64) bool {
		d := math.Mod(a-b+3*math.Pi, 2*math.Pi) - math.Pi
		return math.Abs(d) < w
	}
	// 땅: 다진 흙 마당과 둘레의 풀
	m.Begin(0)
	m.SetMat(MatGround)
	m.Lathe(cx, cy, 0, .03, [][2]float64{{0, 2.45}, {1, 2.4}}, 28, hexc(0x8a8450), true)
	m.Lathe(cx, cy, .03, .012, [][2]float64{{0, 1.95}, {1, 1.92}}, 24, hexc(0xb8a878), true)
	m.Lathe(cx, cy, .042, .008, [][2]float64{{0, .95}, {1, .93}}, 20, hexc(0xc8b88a), true)

	// 바깥 방책: 붉은 통나무 말뚝 + 덩굴로 묶은 가로 띠 두 줄
	m.Begin(1)
	m.SetMat(MatLog)
	const nOut = 56
	const rOut = 2.3
	var prev [2]V3
	for i := 0; i <= nOut; i++ {
		a := 2 * math.Pi * float64(i) / nOut
		x, y := cx+math.Cos(a)*rOut, cy+math.Sin(a)*rOut
		open := near(a, gate, .16)
		if i < nOut && !open {
			h := .74 + .06*math.Sin(float64(i)*2.3)
			m.Rod(v3(x, y, 0), v3(x, y, h), .05, .042, 6, ternRGB(i%3 == 0, redD, red))
			m.Cone(x, y, h, .07, .042, 6, redD)
		}
		cur := [2]V3{v3(x, y, .3), v3(x, y, .56)}
		if i > 0 && !open && !near(a-2*math.Pi/nOut, gate, .16) {
			for k := 0; k < 2; k++ {
				o := v3(math.Cos(a)*.035, math.Sin(a)*.035, 0)
				m.Rod(prev[k].Add(o), cur[k].Add(o), .014, .014, 4, hexc(0xc8b070))
			}
		}
		prev = cur
	}
	// 문: 양옆 굵은 기둥과 가로대
	for _, s := range []float64{-1, 1} {
		a := gate + s*.17
		x, y := cx+math.Cos(a)*rOut, cy+math.Sin(a)*rOut
		m.Rod(v3(x, y, 0), v3(x, y, .95), .065, .055, 6, redD)
	}
	g0 := v3(cx+math.Cos(gate-.17)*rOut, cy+math.Sin(gate-.17)*rOut, .9)
	g1 := v3(cx+math.Cos(gate+.17)*rOut, cy+math.Sin(gate+.17)*rOut, .9)
	m.Rod(g0, g1, .03, .03, 5, redD)

	// 안쪽 방책: 화살 구멍을 낸 흰 판자 울(여덟 면, 면 사이는 틈)
	m.SetMat(MatPlank)
	const rIn = 1.86
	for s := 0; s < 8; s++ {
		a0 := 2*math.Pi*float64(s)/8 + math.Pi/8
		a1 := a0 + 2*math.Pi/8
		mid := (a0 + a1) / 2
		if near(mid, gate, .1) {
			continue // 문 안쪽은 틔운다
		}
		x0, y0 := cx+math.Cos(a0)*rIn, cy+math.Sin(a0)*rIn
		x1, y1 := cx+math.Cos(a1)*rIn, cy+math.Sin(a1)*rIn
		const np = 13
		for i := 1; i < np; i++ {
			t := float64(i) / np
			x, y := x0+(x1-x0)*t, y0+(y1-y0)*t
			h := .56
			m.Rod(v3(x, y, 0), v3(x, y, h), .052, .05, 4, pale.Scale(ternF(i%2 == 0, 1, .93)))
			m.Sphere(x, y, h, .05, 5, pale)
			if i%3 == 1 { // 화살 구멍
				m.SetMat(MatFlat)
				ox, oy := math.Cos(mid)*.054, math.Sin(mid)*.054
				for _, sg := range []float64{1, -1} {
					m.Sphere(x+ox*sg, y+oy*sg, .36, .016, 4, hexc(0x2a2018))
				}
				m.SetMat(MatPlank)
			}
		}
	}

	// 긴 집 넷이 마당을 둘러싼다
	for i := 0; i < 4; i++ {
		a := math.Pi/4 + math.Pi/2*float64(i) + math.Pi/4 // 집 중심 방향: 문과 문 사이(축 방향)
		hx, hy := cx+math.Cos(a)*1.06, cy+math.Sin(a)*1.06
		maloca60(m, hx, hy, a+math.Pi/2, 1.42, .54, .4, thatch.Scale(ternF(i%2 == 0, 1, .94)), wood, -1)
	}

	// 문 안쪽 길 양옆의 장대(판화의 전리품 장대)
	m.Begin(3)
	for _, s := range []float64{-1, 1} {
		for k := 0; k < 3; k++ {
			r := 2.02 - float64(k)*.2
			a := gate + s*(.15+.04*float64(k))
			x, y := cx+math.Cos(a)*r, cy+math.Sin(a)*r
			m.SetMat(MatPlank)
			m.Rod(v3(x, y, 0), v3(x, y, .82), .012, .01, 4, hexc(0xc8a860))
			m.SetMat(MatFlat)
			m.Sphere(x, y, .85, .034, 6, hexc(0xe8e2d0))
		}
	}
	// 마당 가운데: 모닥불과 카우잉 항아리, 깃털 장대
	m.SetMat(MatRock)
	for i := 0; i < 7; i++ {
		a := 2 * math.Pi * float64(i) / 7
		m.Sphere(cx+math.Cos(a)*.13, cy+math.Sin(a)*.13, .06, .04, 5, hexc(0x7a7468))
	}
	m.SetMat(MatFlat)
	m.Glow(hexc(0xffb040), v3(cx-.07, cy, .06), v3(cx+.07, cy, .06), v3(cx, cy, .3))
	m.Glow(hexc(0xff8030), v3(cx, cy-.07, .06), v3(cx, cy+.07, .06), v3(cx, cy, .24))
	white, pr, black := hexc(0xece4d8), hexc(0xa83a2a), hexc(0x2a2018)
	tupiPot(m, cx-.4, cy+.15, .07, white, pr, black)
	tupiPot(m, cx-.28, cy+.32, .06, white, pr, black)
	m.Begin(3)
	m.SetMat(MatPlank)
	fx, fy := cx+.4, cy-.35
	m.Rod(v3(fx, fy, 0), v3(fx, fy, 1.15), .02, .016, 5, wood)
	m.SetMat(MatCloth)
	for k, c := range []RGB{pr, hexc(0xe0b838), hexc(0x2a6aa8), hexc(0x3a8a3a), pc} {
		a := float64(k) * 1.26
		m.Rod(v3(fx, fy, 1.1), v3(fx+math.Cos(a)*.14, fy+math.Sin(a)*.14, 1.26), .022, .004, 3, c)
	}
}
