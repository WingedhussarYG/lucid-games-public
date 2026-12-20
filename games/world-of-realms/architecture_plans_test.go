package main

import (
	"math"
	"testing"
)

// Geometry, not the building name, paint or cost, must carry the distinction.
func TestWorksitePlans(t *testing.T) {
	if !archV2 {
		t.Skip("legacy architecture")
	}
	for _, c := range GD.Civs {
		if c.Ancient == AncientOnly {
			c = playerCiv(c, false, true)
		}
		for age := 0; age < 4; age++ {
			for _, group := range [][]BKind{{BLumber, BMining, BMill}, {BBarracks, BArchery, BStable, BBlacksmith, BSiege}} {
				seen := map[[32]byte]BKind{}
				for _, k := range group {
					m := buildingMesh(k, c, playerColors[0], age)
					id := geometryDigest(m)
					if prev, ok := seen[id]; ok {
						t.Errorf("%s age %d: %v = %v", c.Key, age, k, prev)
					}
					seen[id] = k
					for _, p := range m.Parts {
						for _, f := range p.F {
							for _, v := range f.P {
								if math.IsNaN(v.X+v.Y+v.Z) || math.IsInf(v.X+v.Y+v.Z, 0) {
									t.Fatalf("%s kind %d age %d invalid vertex %v", c.Key, k, age, v)
								}
							}
						}
					}
				}
			}
			st := ageStyle(styleOf(c), age)
			wood, stone := NewMesh(), NewMesh()
			if !planBuilding(wood, BLumber, c, st, playerColors[0], age) || !planBuilding(stone, BMining, c, st, playerColors[0], age) {
				t.Fatalf("%s: missing economic plan", c.Key)
			}
			for _, m := range []*Mesh{wood, stone} {
				a, b, x, y := footprint60(m)
				if a < 0 || b < 0 || x > 2 || y > 2 {
					t.Errorf("%s: economic footprint %.3f %.3f %.3f %.3f", c.Key, a, b, x, y)
				}
			}
		}
	}
}
func TestPriorityBuildingVariants(t *testing.T) {
	for _, tc := range []struct {
		key     string
		k       BKind
		variant int
	}{{"poland", BMill, bFolwark}, {"armenia", BMonastery, bFortChurch}, {"tupinamba", BMill, bSettlement}} {
		c := GD.CivByKey[tc.key]
		if civVariant(c, tc.k) != tc.variant {
			t.Fatalf("%s: variant %d unavailable", c.Key, tc.variant)
		}
		for age := 0; age < 4; age++ {
			got := buildingMesh(tc.k, c, playerColors[0], age)
			want := NewMesh()
			st := ageStyle(styleOf(c), age)
			want.Edges = true
			want.SetMat(wallM(st, age))
			s := float64(bldSize(c, tc.k))
			if !uniqueBldMesh(want, tc.k, c, st, age, playerColors[0]) {
				t.Fatal("missing unique mesh")
			}
			sampleAge(want, tc.k, age, playerColors[0], s)
			ageShape60(want, tc.k, c, st, age, playerColors[0], s)
			delete(aged60, want)
			decorateSample(want, tc.k, st, age, s)
			if geometryDigest(got) != geometryDigest(want) {
				t.Errorf("%s: generic plan shadowed variant %d at age %d", c.Key, tc.variant, age)
			}
		}
	}
}
func TestCivicLandmarkPlans(t *testing.T) {
	for _, tc := range []struct {
		key  string
		a, b BKind
	}{
		{"lithuania", BTownCenter, BCastle}, {"burgundy", BMarket, BTownCenter},
		{"haedong", BBarracks, BArchery}, {"baekje", BBarracks, BArchery}, {"silla", BBarracks, BArchery},
		{"makedon", BBarracks, BStable}, {"makedon", BBlacksmith, BSiege}, {"goguryeo", BMonastery, BTower},
		{"dongwu", BMonastery, BTower}, {"dongwu", BMonastery, BTownCenter},
		{"zipa", BMonastery, BWonder}, {"yamato_court", BMonastery, BWonder}, {"carthage", BMarket, BWonder},
	} {
		c := GD.CivByKey[tc.key]
		if c.Ancient == AncientOnly {
			c = playerCiv(c, false, true)
		}
		st := ageStyle(styleOf(c), 3)
		if !planBuilding(NewMesh(), tc.a, c, st, playerColors[0], 3) {
			t.Errorf("%s: no plan for %d", c.Key, tc.a)
		}
		a := buildingMesh(tc.a, c, playerColors[0], 3)
		b := buildingMesh(tc.b, c, playerColors[0], 3)
		if geometryDigest(a) == geometryDigest(b) {
			t.Errorf("%s: civic roles %v and %v share geometry", c.Key, tc.a, tc.b)
		}
	}
}

func TestRegionalFieldAndLandingPlans(t *testing.T) {
	if !archV2 || !age60On {
		t.Skip("legacy architecture")
	}
	for _, k := range []BKind{BFarm, BDock, BTower} {
		age := bdefs[k].Age
		seen := map[[32]byte]string{}
		for _, c := range GD.Civs {
			if c.Ancient == AncientOnly {
				c = playerCiv(c, false, true)
			}
			if !c.HasBuilding(bdefs[k].DataID) {
				continue
			}
			m := buildingMesh(k, c, playerColors[0], age)
			if k == BFarm {
				if _, ok := cropPlans[c.Key]; !ok {
					t.Errorf("missing crop plan for %s", c.Key)
				}
				for _, part := range m.Parts {
					for _, face := range part.F {
						for _, v := range face.P {
							if v.X < 0 || v.Y < 0 || v.X > 3 || v.Y > 3 || v.Z > .4 {
								t.Fatalf("%s field vertex outside planting area: %v", c.Key, v)
							}
						}
					}
				}
			}
			h := geometryDigest(m)
			if prev, ok := seen[h]; ok {
				t.Errorf("%s and %s share early building %d", prev, c.Key, k)
			}
			seen[h] = c.Key
		}
	}
}
