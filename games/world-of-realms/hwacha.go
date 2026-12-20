package main

import "math"

// 동아시아 일제 사격 병기. 같은 전투 계통이지만 조선만 신기전 발사틀을 쓴다.
// 한 번에 신기전 여러 발을 차례로 쏘아 넓게 흩뿌리며, 모인 보병·궁수에 강하고 건물에는 약하다.

const (
	hwachaID      = 9101
	heavyHwachaID = 9102
)

// 동아시아 문명권(기와 곡선 지붕 양식)
func isEastAsian(c *CivData) bool { return c.Art == "eastasia" }

func addHwacha() {
	for _, pair := range [][2]int{{hwachaID, 1904}, {heavyHwachaID, 1907}} {
		base := *GD.Units[pair[1]]
		base.ID = pair[0]
		base.Name = "신기전 화차"
		base.Int = "HWACHA"
		if pair[0] == heavyHwachaID {
			base.Name = "중형 신기전 화차"
			base.Int = "HHWACHA"
		}
		GD.Units[pair[0]] = &base
	}
	if up := GD.Upgrades[1907]; up != nil {
		cp := *up
		GD.Upgrades[heavyHwachaID] = &cp
	}
	for _, c := range GD.Civs {
		if !isEastAsian(c) {
			continue
		}
		for _, id := range []int{280, 550, 588} {
			delete(c.unitSet, id)
		}
		c.unitSet[hwachaID] = true
		c.unitSet[heavyHwachaID] = true
	}
}

// hwachaVolley: 한 번 쏠 때 신기전 수
func hwachaVolley(u *UnitData) int {
	switch u.Int {
	case "HWACHA":
		return 8
	case "HHWACHA":
		return 10
	}
	return 0
}

// hwachaMesh: 두 바퀴 수레 위에 비스듬히 세운 신기전 발사틀(구멍마다 화살촉이 보인다).
func hwachaMesh(m *Mesh, st *ArtStyle, pc RGB, anim float64, tier int) {
	switch st.Civ {
	case "khitan_liao":
		liaoThrower(m, st, pc, anim, tier)
		return
	case "haedong":
		// 조선형은 아래에서 그린다. 고려 임무는 fieldUnitMesh에서 분기한다.
	default:
		volleyBowCart(m, st, pc, anim, tier)
		return
	}
	wood := hexc(0x7a5634)
	dark := wood.Scale(0.7)
	iron := hexc(0x4a4a4e)
	wheel(m, v3(-0.05, 0.2, 0.13), 0.13, dark)
	wheel(m, v3(-0.05, -0.2, 0.13), 0.13, dark)
	m.Begin(1)
	m.SetMat(MatPlank)
	// 수레 바닥과 끌채
	m.Box(-0.3, -0.17, 0.13, 0.2, 0.17, 0.18, wood, wood.Scale(1.1))
	for _, y := range []float64{-0.12, 0.12} {
		m.Rod(v3(-0.3, y, 0.16), v3(-0.62, y*1.3, 0.05), 0.016, 0.014, 5, wood)
	}
	m.Rod(v3(0.12, -0.12, 0.18), v3(0.12, -0.12, 0.3), 0.015, 0.015, 4, dark)
	m.Rod(v3(0.12, 0.12, 0.18), v3(0.12, 0.12, 0.3), 0.015, 0.015, 4, dark)
	// 발사틀: 앞이 들린 상자(약 30도)
	rows, cols := 5, 5
	if tier >= 1 {
		rows, cols = 6, 6
	}
	ang := 0.52
	ax := v3(math.Cos(ang), 0, math.Sin(ang)) // 발사 방향
	up := v3(-math.Sin(ang), 0, math.Cos(ang))
	side := v3(0, 1, 0)
	base := v3(-0.22, 0, 0.2)
	L, W, H := 0.32, 0.3, 0.26
	if tier >= 1 {
		W, H = 0.34, 0.3
	}
	P := func(a, b, c float64) V3 { return base.Add(ax.Mul(a)).Add(side.Mul(b)).Add(up.Mul(c)) }
	box := func(a0, a1, b0, b1, c0, c1 float64, col RGB) {
		q := [8]V3{P(a0, b0, c0), P(a1, b0, c0), P(a1, b1, c0), P(a0, b1, c0), P(a0, b0, c1), P(a1, b0, c1), P(a1, b1, c1), P(a0, b1, c1)}
		m.Face(col, q[4], q[5], q[6], q[7])
		m.Face(col.Scale(0.9), q[0], q[1], q[5], q[4])
		m.Face(col.Scale(0.9), q[3], q[2], q[6], q[7])
		m.Face(col.Scale(0.85), q[1], q[2], q[6], q[5])
		m.Face(col.Scale(0.8), q[0], q[3], q[7], q[4])
	}
	box(0, L, -W/2, W/2, 0, H, wood.Mix(hexc(0xa07a50), 0.2))
	// 앞면 구멍과 화살촉
	m.SetMat(MatFlat)
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			b := -W/2 + W*(float64(j)+0.5)/float64(cols)
			c := H * (float64(i) + 0.5) / float64(rows)
			p := P(L+0.002, b, c)
			hs := 0.012
			m.Face(hexc(0x1a1410), p.Add(side.Mul(-hs)).Add(up.Mul(-hs)), p.Add(side.Mul(hs)).Add(up.Mul(-hs)), p.Add(side.Mul(hs)).Add(up.Mul(hs)), p.Add(side.Mul(-hs)).Add(up.Mul(hs)))
			if anim < 0.4 {
				tip := p.Add(ax.Mul(0.05))
				m.Rod(p, tip, 0.004, 0.001, 3, hexc(0xc8c8c8))
			}
		}
	}
	// 화약 통(뒤쪽 꼬리)과 쇠테
	m.SetMat(MatMetal)
	for _, a := range []float64{0.05, L - 0.05} {
		box(a-0.012, a+0.012, -W/2-0.008, W/2+0.008, -0.008, H+0.008, iron)
	}
	if tier >= 1 {
		box(L*0.5-0.012, L*0.5+0.012, -W/2-0.008, W/2+0.008, -0.008, H+0.008, iron)
	}
	// 받침 다리
	m.SetMat(MatPlank)
	m.Rod(P(L*0.8, -W/2+0.02, 0), v3(0.12, -0.12, 0.3), 0.014, 0.014, 4, dark)
	m.Rod(P(L*0.8, W/2-0.02, 0), v3(0.12, 0.12, 0.3), 0.014, 0.014, 4, dark)
	// 작은 깃발(수레 뒤)
	m.SetMat(MatPlank)
	m.Rod(v3(-0.28, 0.15, 0.18), v3(-0.28, 0.15, 0.62), 0.008, 0.007, 4, dark)
	m.SetMat(MatCloth)
	m.Face(pc, v3(-0.28, 0.15, 0.62), v3(-0.28, 0.02, 0.57), v3(-0.28, 0.15, 0.51))
	if anim > 0.3 {
		// 발사 순간: 뒤로 뿜는 불꽃과 연기
		m.SetMat(MatFlat)
		bk := P(-0.01, 0, H/2)
		m.Glow(hexc(0xff9020), bk.Add(side.Mul(-W/2)), bk.Add(side.Mul(W/2)), bk.Add(ax.Mul(-0.22)))
		m.Glow(hexc(0xffe080), bk.Add(side.Mul(-W/4)), bk.Add(side.Mul(W/4)), bk.Add(ax.Mul(-0.12)))
	}
}
