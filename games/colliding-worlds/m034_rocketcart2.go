package main

import "math"

const (
	hwachaID      = 9101
	heavyHwachaID = 9102
)

func isEastAsian(c *CivData) bool { return c.Art == "eastasia" }

func addHwacha() {
	mg := GD.Units[280]
	arm := [][2]int{{4, 0}, {3, 5}, {20, 0}, {31, 0}}
	if mg != nil {
		arm = mg.Armors
	}
	GD.Units[hwachaID] = &UnitData{ID: hwachaID, Name: "신기전 화차", Int: "HWACHA", Cat: "siege",
		Cost: Cost{W: 150, G: 100}, Time: 40, HP: 60, Atk: 6, PA: 5, Rng: 7, MinR: 2, Reload: 5.5, Spd: 0.8, LOS: 9, Acc: 55, Blast: 0.35,
		Attacks: [][2]int{{3, 6}, {1, 2}, {15, 2}, {21, 1}}, Armors: arm,
		Desc: "수레에 실은 발사틀에서 신기전(로켓 화살) 8발을 한꺼번에 쏩니다. 넓게 흩어져 모인 보병·궁수에 강하고 건물에는 약합니다."}
	GD.Units[heavyHwachaID] = &UnitData{ID: heavyHwachaID, Name: "중형 신기전 화차", Int: "HHWACHA", Cat: "siege",
		Cost: Cost{W: 150, G: 100}, Time: 40, HP: 80, Atk: 7, PA: 6, Rng: 8, MinR: 2, Reload: 5, Spd: 0.8, LOS: 10, Acc: 60, Blast: 0.4,
		Attacks: [][2]int{{3, 7}, {1, 3}, {15, 3}, {21, 1}}, Armors: arm,
		Desc: "발사틀을 넓혀 신기전 12발을 쏩니다. 사거리가 늘고 더 튼튼합니다."}
	if up := GD.Upgrades[550]; up != nil {
		c := *up
		GD.Upgrades[heavyHwachaID] = &c
	} else {
		GD.Upgrades[heavyHwachaID] = &UpgradeData{Cost: Cost{F: 800, G: 500}, Time: 75}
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

func hwachaVolley(u *UnitData) int {
	switch u.Int {
	case "HWACHA":
		return 8
	case "HHWACHA":
		return 12
	}
	return 0
}

func hwachaMesh(m *Mesh, st *ArtStyle, pc RGB, anim float64, tier int) {
	wood := hexc(0x7a5634)
	dark := wood.Scale(0.7)
	iron := hexc(0x4a4a4e)
	wheel(m, v3(-0.05, 0.2, 0.13), 0.13, dark)
	wheel(m, v3(-0.05, -0.2, 0.13), 0.13, dark)
	m.Begin(1)
	m.SetMat(MatPlank)

	m.Box(-0.3, -0.17, 0.13, 0.2, 0.17, 0.18, wood, wood.Scale(1.1))
	for _, y := range []float64{-0.12, 0.12} {
		m.Rod(v3(-0.3, y, 0.16), v3(-0.62, y*1.3, 0.05), 0.016, 0.014, 5, wood)
	}
	m.Rod(v3(0.12, -0.12, 0.18), v3(0.12, -0.12, 0.3), 0.015, 0.015, 4, dark)
	m.Rod(v3(0.12, 0.12, 0.18), v3(0.12, 0.12, 0.3), 0.015, 0.015, 4, dark)

	rows, cols := 5, 5
	if tier >= 1 {
		rows, cols = 6, 6
	}
	ang := 0.52
	ax := v3(math.Cos(ang), 0, math.Sin(ang))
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

	m.SetMat(MatMetal)
	for _, a := range []float64{0.05, L - 0.05} {
		box(a-0.012, a+0.012, -W/2-0.008, W/2+0.008, -0.008, H+0.008, iron)
	}
	if tier >= 1 {
		box(L*0.5-0.012, L*0.5+0.012, -W/2-0.008, W/2+0.008, -0.008, H+0.008, iron)
	}

	m.SetMat(MatPlank)
	m.Rod(P(L*0.8, -W/2+0.02, 0), v3(0.12, -0.12, 0.3), 0.014, 0.014, 4, dark)
	m.Rod(P(L*0.8, W/2-0.02, 0), v3(0.12, 0.12, 0.3), 0.014, 0.014, 4, dark)

	m.SetMat(MatPlank)
	m.Rod(v3(-0.28, 0.15, 0.18), v3(-0.28, 0.15, 0.62), 0.008, 0.007, 4, dark)
	m.SetMat(MatCloth)
	m.Face(pc, v3(-0.28, 0.15, 0.62), v3(-0.28, 0.02, 0.57), v3(-0.28, 0.15, 0.51))
	if anim > 0.3 {

		m.SetMat(MatFlat)
		bk := P(-0.01, 0, H/2)
		m.Glow(hexc(0xff9020), bk.Add(side.Mul(-W/2)), bk.Add(side.Mul(W/2)), bk.Add(ax.Mul(-0.22)))
		m.Glow(hexc(0xffe080), bk.Add(side.Mul(-W/4)), bk.Add(side.Mul(W/4)), bk.Add(ax.Mul(-0.12)))
	}
}
