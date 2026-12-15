package main

import "testing"

func TestSkirmishSeoulStreets(t *testing.T) {
	tacLoad()
	prev := curPlanet
	defer func() { curPlanet = prev }()
	for _, cfg := range [][2]int{{96, 2}, {120, 3}, {144, 4}, {168, 6}, {200, 8}, {96, 8}} {
		for _, seed := range []int64{11, 2027, 90001, 73141} {
			size := cfg[0]
			s := Settings{Mode: "random", FactionFamily: v22Science, MapType: skirmishWorlds[6].key, MapSize: size, Difficulty: 1, Seed: seed}
			for i := 0; i < cfg[1]; i++ {
				s.Players = append(s.Players, PlayerSetup{CivKey: v22FamilyCivs(v22Science)[0].Key, Color: i})
			}
			g := NewGame(s)
			m := g.Map
			blocks, sites := 0, 0
			mix := [3]int{}
			for _, o := range g.megas {
				if o.K != mkSeoulBlock {
					continue
				}
				blocks++
				sites += int(o.FP) * int(o.FP)
				switch {
				case o.V >= 28:
					mix[2]++
				case o.V >= 25:
					mix[1]++
				case o.V >= 21:
					mix[0]++
				}
				if o.V < 21 {
					continue
				}
				for y := int(o.Y); y < int(o.Y)+int(o.FP); y++ {
					for x := int(o.X); x < int(o.X)+int(o.FP); x++ {
						if !m.In(x, y) || m.Occ[m.I(x, y)] != megaOcc || !isLandT(m.T[m.I(x, y)]) {
							t.Fatalf("invalid urban lot %v at %d,%d", o, x, y)
						}
					}
				}
			}
			if blocks < 110 || sites*100 < 16*size*size || mix[0] == 0 || mix[1] == 0 || mix[2] == 0 {
				t.Errorf("sparse city %d/%d/%d: blocks=%d area=%d mix=%v", size, cfg[1], seed, blocks, sites, mix)
			}
			t.Logf("districts %d/%d/%d blocks=%d area=%d mix=%v", size, cfg[1], seed, blocks, sites, mix)
		}
	}
}
