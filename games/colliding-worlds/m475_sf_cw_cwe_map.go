package main

import "math"

const (
	kabuDLantern = sdExtra + 260 + iota
	kabuDTorii
	kabuDBamboo
	kabuDPetals
	kabuDWreck
)

func init() {
	planetFXs["p_paribuz"] = planetFX{wxNone, dtNone, 0.55, RGB{}}
	qhmSkies["p_paribuz"] = qhmSky{Top: hexc(0x3e7ac8), Hor: hexc(0xf2dce4), Cloud: hexc(0xffffff), Sun: hexc(0xfff2e0), SunX: 0.32, SunY: 0.24}
	sfDoodadPick["p_paribuz"] = func(t Terrain, r, v int) (int, int) {
		land := []qhmPick{{8, kabuDLantern}, {11, kabuDTorii}, {30, kabuDBamboo}, {80, kabuDPetals}, {84, kabuDWreck}, {120, dTuft}, {150, dFlowers}, {165, dRock}, {185, dPebbles}}
		forest := []qhmPick{{120, kabuDPetals}, {150, dFern}, {170, kabuDBamboo}}
		sand := []qhmPick{{6, kabuDLantern}, {12, kabuDWreck}, {50, dPebbles}, {62, dRock}}
		return qhmTable(t, r, v, land, forest, sand, qhmSnow)
	}
	prev := sfDoodadMeshX
	sfDoodadMeshX = func(kind, v int) *Mesh {
		if kind >= kabuDLantern && kind <= kabuDWreck {
			return kabuDoodad(kind, v)
		}
		if prev != nil {
			return prev(kind, v)
		}
		return NewMesh()
	}
}

func kabuDoodad(kind, v int) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	rot := qhmRot(v, 0.3)
	rnd := func(i int) float64 { return qhmRnd(v, i) }
	stone := hexc(0x9a968c)
	switch kind {
	case kabuDLantern:
		m.SetMat(MatStone)
		W := WorldFrame()
		kabuBox(m, W.At(0, 0, 0.03), 0.09, 0.09, 0.03, stone)
		kabuTube(m, v3(0, 0, 0.06), v3(0, 0, 0.26), 0.035, 6, stone)
		kabuBox(m, W.At(0, 0, 0.28), 0.07, 0.07, 0.02, stone)
		kabuBox(m, W.At(0, 0, 0.34), 0.055, 0.055, 0.045, stone.Scale(0.95))
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xffd890), v3(0.057, 0, 0.34), 0.02)
		m.SetMat(MatStone)
		kabuPlan(m, W.At(0, 0, 0.385), [][2]float64{{-0.11, 0}, {0, -0.11}, {0.11, 0}, {0, 0.11}}, 0, 0.04, stone, stone.Scale(1.05))
		kabuFin(m, v3(0, 0, 0.42), v3(0, 0, 0.48), v3(1, 0, 0), 0.03, 0.03, stone)
		m.Transform(func(p V3) V3 { return rot(p.X+0.1*(rnd(1)-0.5), p.Y+0.1*(rnd(2)-0.5), p.Z) })
	case kabuDTorii:
		kabuTorii(m, v3(0, 0, 0), 0.22, 0.42, v%2)
	case kabuDBamboo:
		n := 4 + v
		for i := 0; i < n; i++ {
			a := float64(i)*2.3 + rnd(3)
			r := 0.06 + 0.12*rnd(i+4)
			b := v3(math.Cos(a)*r, math.Sin(a)*r, 0)
			h := 0.4 + 0.35*rnd(i+9)
			top := b.Add(v3(0.04*(rnd(i)-0.5), 0.04*(rnd(i+1)-0.5), h))
			m.SetMat(MatBark)
			kabuTube(m, b, top, 0.012, 5, hexc(0x7a9a40))
			m.SetMat(MatLeaf)
			for k := 0; k < 3; k++ {
				q := kabuLerp(b, top, 0.6+0.15*float64(k))
				d := v3(math.Cos(a+float64(k)*2), math.Sin(a+float64(k)*2), 0.2)
				kabuFin(m, q, q.Add(d.Mul(0.12)), v3(0, 0, 1), 0.03, 0.004, hexc(0x5a8a30))
			}
		}
	case kabuDPetals:
		m.SetMat(MatFlat)
		for i := 0; i < 9; i++ {
			a := float64(i)*2.4 + rnd(1)*3
			r := 0.32 * math.Sqrt(rnd(i+2))
			p := v3(math.Cos(a)*r, math.Sin(a)*r, 0.004)
			s := 0.02 + 0.015*rnd(i+5)
			col := hexc(0xf6b8cc).Mix(hexc(0xfff0f4), rnd(i+7)*0.6)
			m.Face(col, p.Add(v3(-s, 0, 0)), p.Add(v3(0, -s*0.6, 0)), p.Add(v3(s, 0, 0)), p.Add(v3(0, s*0.6, 0)))
		}
	case kabuDWreck:
		m.SetMat(MatPaint)
		W := WorldFrame()
		kabuHull(m, W.Yaw(rnd(1)*3), []float64{-0.18, -0.12, 0.12, 0.2}, []float64{0.12, 0.2, 0.2, 0.1}, []float64{0.1, 0.16, 0.15, 0.08}, []float64{0.07, 0.07, 0.07, 0.06},
			func(w, h float64) [][2]float64 { return kabuHex(w, h, 0.3) }, kabuWhite.Scale(0.7))
		m.SetMat(MatScrap)
		kabuBox(m, W.At(0.2, 0.12, 0.03).Yaw(0.7), 0.12, 0.025, 0.025, kabuJoint)
		kabuFin(m, v3(-0.1, -0.1, 0.02), v3(-0.3, -0.2, 0.12), v3(0, 0, 1), 0.12, 0.012, kabuWhite.Scale(0.6))
		m.SetMat(MatFlat)
		m.Face(hexc(0x2a2828), v3(-0.25, -0.25, 0.003), v3(0.3, -0.2, 0.003), v3(0.28, 0.25, 0.003), v3(-0.2, 0.22, 0.003))
		m.Transform(func(p V3) V3 { return rot(p.X, p.Y, p.Z) })
	}
	return m
}
