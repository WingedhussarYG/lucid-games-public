package main

import (
	"math"
	"math/rand"
)

func soridasHillPos(g *Game) (int, int) {
	c := g.Map.W / 2
	if len(g.Map.Relief) > 0 {
		return namedMonumentPosition(g, c)
	}
	for _, o := range g.megas {
		if (o.K == mkSoridas || o.K == mkOrvane) && o.Big {
			return int(o.X) + int(o.FP) + 6, int(o.Y) + int(o.FP)/2
		}
	}
	return c, c
}

func soridasTemple(m *Mesh, o megaObj, r *rand.Rand) {
	megaTemple(m, o, r)
	colors := [][2]RGB{
		{hexc(0x2c2432), hexc(0x273747)}, {hexc(0x463a50), hexc(0x496176)},
		{hexc(0x1a141e), hexc(0x17232f)}, {hexc(0x5c4a66), hexc(0xb79a54)},
		{hexc(0x5c4a66).Scale(1.15), hexc(0xb79a54).Scale(1.15)},
		{hexc(0x3a2a44), hexc(0xb79a54)},
	}
	for _, part := range m.Parts {
		for i := range part.F {
			f := &part.F[i]
			if f.Glow {
				f.C = hexc(0x69e8e4).Scale(.75 + .25*math.Min(1, f.C.R))
				continue
			}
			for _, c := range colors {
				if f.C == c[0] {
					f.C = c[1]
					break
				}
			}
		}
	}
	s := float64(o.FP) / 8
	gold, dark, light := hexc(0xd0b16a), hexc(0x77633c), hexc(0x72f4eb)
	m.Begin(30)
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		a := math.Pi/4 + float64(i)*math.Pi/2
		at := func(rad, z float64) V3 { return v3(math.Cos(a)*rad*s, math.Sin(a)*rad*s, z*s) }

		path := Spline([]V3{at(3.45, 1.0), at(3.4, 3.1), at(2.8, 4.9), at(1.75, 6.3)}, 7)
		m.SweepF(path, v3(-math.Sin(a), math.Cos(a), 0), func(k int, t float64) [][2]float64 {
			w, h := (.27-.23*t)*s, (.19-.13*t)*s
			return [][2]float64{{-w, 0}, {0, -h}, {w, 0}, {0, h}}
		}, gold, true)
		inner := make([]V3, len(path))
		for j, p := range path {
			inner[j] = p.Add(v3(0, 0, .045*s))
		}
		m.TubePath(inner, .035*s, .012*s, 5, dark)
		for j := 2; j < len(path); j += 3 {
			m.GlowDot(light, path[j].Add(v3(0, 0, .12*s)), .045*s)
		}
	}
}
