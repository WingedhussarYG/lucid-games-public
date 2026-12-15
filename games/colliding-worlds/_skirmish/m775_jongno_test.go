package main

import (
	"math"
	"testing"
)

func TestSkirmishJongno(t *testing.T) {
	tacLoad()
	prev := curPlanet
	defer func() { curPlanet = prev }()
	for _, size := range []int{96, 120, 144, 168, 200} {
		s := Settings{Mode: "random", FactionFamily: v22Science, MapType: "p_kolari", MapSize: size, Difficulty: 1, Seed: 2027}
		for i := 0; i < 8; i++ {
			s.Players = append(s.Players, PlayerSetup{CivKey: v22FamilyCivs(v22Science)[0].Key, Color: i})
		}
		g := NewGame(s)
		if g.megas[0].K != mkGyeongbok {
			t.Fatal("missing central palace")
		}
		b := jongnoOrigin(g.megas[0])
		m := g.Map
		seen := map[int8]bool{}
		for _, o := range g.megas {
			if o.K == mkSeoulBlock {
				seen[o.V] = true
			}
			if o.K != mkSeoulRoad {
				continue
			}
			if int(o.X)+int(o.FP) > m.W || int(o.Y)+int(o.FP) > m.H {
				t.Fatal("out of bounds", o)
			}
			me := megaMesh(curPlanet, o)
			for _, part := range me.Parts {
				for _, f := range part.F {
					for _, q := range f.P {
						if math.IsNaN(q.X+q.Y+q.Z) || math.Max(math.Abs(q.X), math.Abs(q.Y)) > b.s*.501 {
							t.Fatal("invalid road surface", o, q)
						}
					}
				}
			}
		}
		for v := int8(12); v <= 20; v++ {
			if !seen[v] {
				t.Error("district", v, size)
			}
		}
		for _, x := range jongnoBridges {
			a, z := int(b.x+x*b.s), int(b.y+cheonggye(x)*b.s)
			if a >= m.W {
				continue
			}
			for y := z - 1; y <= z+1; y++ {
				if !isLandT(m.T[m.I(a, y)]) || m.Occ[m.I(a, y)] == megaOcc {
					t.Error("blocked bridge", size, x, a, y)
				}
			}
		}
		water := 0
		for _, t := range m.T {
			if t == TWater {
				water++
			}
		}
		if water < size/5 {
			t.Error("stream", size, water)
		}
	}
}
