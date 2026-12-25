package main

import (
	"fmt"
	"math"
	"testing"
)

func TestAirDisplay41(t *testing.T) {
	tacLoad()
	flags, top, cheats, mir, dragons := 0, 0, 0, 0, 0
	factions := map[string]bool{}
	for _, u := range sfUnitByID {
		if u.U == nil || u.f == nil {
			continue
		}
		r := fleetScale41(u)
		if u.f.Key == "amberhivers" {
			if u.U.Fly {
				mir++
			}
			if r != 1 {
				t.Fatal("Mir")
			}
			continue
		}
		if u.f == sfCheatFac {
			if publicSummonSpan(u) > 0 {
				dragons++
				if r != 1 {
					t.Fatal("dragon")
				}
				continue
			}
			cheats++
			if r >= 1 {
				t.Fatal("cheat")
			}
		} else if !u.U.Fly {
			if r != 1 {
				t.Fatal("ground")
			}
			continue
		} else if productionLimited(nil, u.ID) {
			flags++
			if r > .601 || r < .539 {
				t.Fatal("flagship")
			}
		} else if u.Age >= 3 || u.Role == RCapital || u.Role == RSuper {
			top++
			if r > .701 || r < .639 {
				t.Fatal("top")
			}
		} else if r != 1 {
			t.Fatal("ordinary")
		}
		if r == 1 {
			continue
		}
		factions[u.f.Key] = true
		lo, hi := meshBounds(unitMesh(u.U, u.f.civ, RGB{}, 0, 0, 0))
		span := math.Max(hi.X-lo.X, hi.Y-lo.Y)
		a, b := meshBounds(sfUnitMesh(u.U, u.f.civ, RGB{}, 0, 0, 0))
		if math.Abs(span-r*math.Max(b.X-a.X, b.Y-a.Y)) > 1e-6 {
			t.Fatal("visual factor", u.ID)
		}
		if !(span > 0) || math.IsInf(span, 0) {
			t.Fatal("bad mesh", u.ID)
		}
		fmt.Printf("AIR41 %s %s %d %.2f %.2f %.2f\n", u.f.Key, u.Key, u.Age, r, span/r, span)
	}
	t.Log("SIZE41", flags, top, cheats, mir, dragons, len(factions))
	if top == 0 || mir == 0 || cheats == 0 || dragons == 0 || flags == 0 {
		t.Fatal("empty group")
	}
}
