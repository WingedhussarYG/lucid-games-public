package main

import "math"

const (
	pozaDHedgehog = sdExtra + 620 + iota
	pozaDLamp
	pozaDFlag
	pozaDSnow
	pozaDBags
	pozaDWreck
	pozaDPaving
)

func init() {
	planetFXs["p_muvesab"] = planetFX{wxSnow, dtSnow, 0.5, RGB{0.32, 0.36, 0.44}}
	prev := sfDoodadMeshX
	sfDoodadMeshX = func(kind, v int) *Mesh {
		if kind >= pozaDHedgehog && kind <= pozaDPaving {
			return pozaDoodad(kind, v)
		}
		if prev != nil {
			return prev(kind, v)
		}
		return NewMesh()
	}
	sfDoodadPick["p_muvesab"] = func(t Terrain, r, v int) (int, int) {
		land := [][2]int{{8, pozaDPaving}, {12, pozaDLamp}, {15, pozaDHedgehog}, {17, pozaDFlag}, {20, pozaDBags}, {21, pozaDWreck}, {40, pozaDSnow}, {52, dRock}, {64, dPebbles}}
		switch t {
		case TForest:
			land = [][2]int{{30, pozaDSnow}, {40, dRock}}
		case TSand, TDirt:
			land = [][2]int{{10, pozaDPaving}, {16, pozaDHedgehog}, {20, pozaDBags}, {22, pozaDWreck}, {40, dPebbles}}
		}
		for _, q := range land {
			if r < q[0] {
				return q[1], v
			}
		}
		return -1, 0
	}
}

func pozaDoodad(kind, v int) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	m.Edges = true
	yaw := float64(v)*1.5708 + 0.4
	W := WorldFrame().Yaw(yaw)
	snow := hexc(0xf0f4f8)
	switch kind {
	case pozaDHedgehog:
		m.SetMat(MatMetal)
		for k := 0; k < 3; k++ {
			a := float64(k) * math.Pi / 3
			d := v3(math.Cos(a)*0.7, math.Sin(a)*0.7, 0.7).Norm()
			if k == 1 {
				d = v3(math.Cos(a)*0.7, math.Sin(a)*0.7, -0.7).Norm()
			}
			p := W.P(0, 0, 0.11)
			m.BevelBox(Frame{p, d, v3(-d.Y, d.X, 0).Norm(), d.Cross(v3(-d.Y, d.X, 0).Norm())}, 0.15, 0.014, 0.014, 0.003, hexc(0x4a4640), hexc(0x5a564e))
		}
		m.SetMat(MatFlat)
		m.Face(snow, W.P(-0.05, -0.04, 0.2), W.P(0.05, -0.04, 0.2), W.P(0.04, 0.04, 0.21))
	case pozaDLamp:
		m.SetMat(MatMetal)
		m.Tube(v3(0, 0, 0), v3(0, 0, 0.55), 0.012, 6, hexc(0x2a2a2a))
		m.LatheAxis(v3(0, 0, 0), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.035}, {1, 0.02}}, 6, hexc(0x2a2a2a), true)
		for _, s := range []float64{-1, 1} {
			a := W.P(0, 0, 0.5)
			b := W.P(0, s*0.1, 0.52)
			m.Tube(a, b, 0.006, 4, hexc(0x2a2a2a))
			m.GlowDot(hexc(0xffe0a0), b.Add(v3(0, 0, -0.02)), 0.022)
		}
		m.Sphere(0, 0, 0.57, 0.015, 6, pozaGold)
	case pozaDFlag:
		m.SetMat(MatMetal)
		m.Tube(v3(0, 0, 0), v3(0, 0, 0.7), 0.01, 6, hexc(0x8a8a88))
		m.SetMat(MatCloth)
		a, b := v3(0, 0, 0.68), W.P(0.0, 0.22, 0.66)
		m.Face(hexc(0xc02020), a, b, b.Add(v3(0, 0, -0.14)), a.Add(v3(0, 0, -0.14)))
		m.Face(hexc(0xa01818), b, a, a.Add(v3(0, 0, -0.14)), b.Add(v3(0, 0, -0.14)))
		m.SetMat(MatPaint)
		pozaStar(m, lerp3(a, b, 0.25).Add(v3(0, 0, -0.04)), W.X, v3(0, 0, 1), 0.025, pozaGold)
	case pozaDSnow:
		m.SetMat(MatFlat)
		r := 0.12 + 0.04*float64(v%3)
		m.LatheAxis(W.P(0, 0, 0), v3(0, 0, 1), r*0.5, [][2]float64{{0, r}, {0.5, r * 0.7}, {1, r * 0.15}}, 6, snow, true)
		m.LatheAxis(W.P(r*0.8, 0.02, 0), v3(0, 0, 1), r*0.3, [][2]float64{{0, r * 0.6}, {1, r * 0.1}}, 6, snow.Scale(0.95), true)
	case pozaDBags:
		var pts []V3
		for k := 0; k <= 3; k++ {
			a := -0.9 + float64(k)*0.6
			pts = append(pts, W.P(math.Cos(a)*0.22, math.Sin(a)*0.22, 0))
		}
		pozaSandbags(m, pts, 2)
	case pozaDWreck:
		m.SetMat(MatScrap)
		m.BevelBox(W.At(0, 0, 0.08), 0.28, 0.16, 0.07, 0.02, hexc(0x3a3632), hexc(0x4a4640))
		m.BevelBox(W.At(-0.04, 0.02, 0.18).Yaw(0.5), 0.12, 0.1, 0.04, 0.015, hexc(0x34302c), hexc(0x403c36))
		m.Tube(W.P(0.0, 0.04, 0.2), W.P(0.25, 0.14, 0.12), 0.015, 6, hexc(0x2a2826))
		m.SetMat(MatFlat)
		m.Face(snow, W.P(-0.2, -0.1, 0.151), W.P(0.1, -0.12, 0.151), W.P(0.0, 0.1, 0.152))
	case pozaDPaving:
		m.SetMat(MatStone)
		for i := 0; i < 4; i++ {
			for j := 0; j < 3; j++ {
				col := hexc(0x6a645c).Scale(0.92 + 0.05*float64((i+j+v)%3))
				m.BevelBox(W.At(-0.2+float64(i)*0.13, -0.13+float64(j)*0.13, 0.008), 0.06, 0.06, 0.008, 0.004, col, col.Scale(1.05))
			}
		}
	}
	return m
}
