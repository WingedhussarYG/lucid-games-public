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
		} else if kabShipSpan[u.Key] > 0 {
			continue // sized by TestKabilaFleetSizes
		} else if capitalScale44[u.Key] > 0 { // sized in TestCapitalsOutsizeFighters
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

// TestCapitalsOutsizeFighters: in every faction each flagship is drawn longer than any of its
// ordinary aircraft, and the strongest flagship of a rescaled faction is its longest.
func TestCapitalsOutsizeFighters(t *testing.T) {
	tacLoad()
	seen := 0
	for _, f := range sfDefs {
		if f == sfCheatFac || f.Key == "amberhivers" {
			continue
		}
		small, name := 0., ""
		caps := map[string]float64{}
		best, bestHP, scaled := "", -1., false
		for _, u := range f.Units {
			if u.U == nil || !u.U.Fly {
				continue
			}
			lo, hi := meshBounds(unitMesh(u.U, f.civ, RGB{}, 0, 0, 0))
			span := math.Max(hi.X-lo.X, hi.Y-lo.Y)
			switch u.Role {
			case RCapital, RSuper:
				caps[u.Key] = span
				if hp := float64(u.U.HP); hp > bestHP {
					best, bestHP = u.Key, hp
				}
				if capitalScale44[u.Key] > 0 || kabShipSpan[u.Key] > 0 {
					scaled = true
					seen++
				}
			case RFighter, RGunship, RBomber, RAirTrans, RDetector:
				if span > small {
					small, name = span, u.Key
				}
			}
		}
		for k, s := range caps {
			if s <= small {
				t.Errorf("%s: %s %.2f is not longer than %s %.2f", f.Key, k, s, name, small)
			}
			if scaled && s > caps[best]+1e-6 {
				t.Errorf("%s: %s %.2f is longer than the strongest, %s %.2f", f.Key, k, s, best, caps[best])
			}
		}
	}
	if seen != len(capitalScale44)+2 {
		t.Errorf("rescaled flagships found: %d of %d", seen, len(capitalScale44)+2)
	}
}
