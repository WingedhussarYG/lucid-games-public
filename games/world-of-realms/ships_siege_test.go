package main

import "testing"

// Ignore materials, faction colours and emissive flags for role comparisons.
// A paint-only change must not pass this test.
func sameUnitGeometry(a, b *Mesh) bool {
	if len(a.Parts) != len(b.Parts) {
		return false
	}
	for i, p := range a.Parts {
		q := b.Parts[i]
		if len(p.F) != len(q.F) {
			return false
		}
		for j, f := range p.F {
			g := q.F[j]
			if len(f.P) != len(g.P) {
				return false
			}
			for k, v := range f.P {
				if v != g.P[k] {
					return false
				}
			}
		}
	}
	return true
}

func TestShipAndSiegeRoles(t *testing.T) {
	checkPair := func(c *CivData, a, b int) {
		t.Helper()
		for anim := 0; anim <= 2; anim++ {
			m := unitMesh(GD.Units[a], c, playerColors[0], 0, anim, 1)
			n := unitMesh(GD.Units[b], c, playerColors[0], 0, anim, 1)
			if sameUnitGeometry(m, n) {
				t.Errorf("%s shared geometry %d/%d in pose %d", c.Key, a, b, anim)
			}
		}
	}
	for _, c := range GD.Civs {
		checkPair(c, 545, 17)
	}
	for _, p := range []struct {
		key  string
		a, b int
	}{
		{"norse", 250, 539}, {"norse", 533, 21}, {"denmark", 250, 539}, {"denmark", 533, 21},
		{"nihon", 250, 539}, {"nihon", 533, 21}, {"nihon", 442, 9237},
		{"zhongyuan", 21, 95108}, {"zhongyuan", 21, 9236}, {"zhongyuan", 95108, 9236},
		{"roma", 9237, 95135}, {"dongwu", 9241, 529}, {"dongwu", 9241, 9240},
		{"ulus", 280, 9229}, {"hunnic", 280, 9229}, {"bohemia", 36, 1709}, {"bohemia", 1704, 1706},
	} {
		checkPair(GD.CivByKey[p.key], p.a, p.b)
	}
	if shipArchOf(styleOf(GD.CivByKey["siam_realm"])) != aSEAsia {
		t.Fatal("Ayutthaya used the wrong hull")
	}
}

func TestShipAndSiegeEquipment(t *testing.T) {
	for _, sample := range []struct {
		key        string
		year, id   int
		rock, glow bool
	}{
		{"haedong", 0, 9101, false, true}, {"haedong", 1449, 9101, false, false}, {"haedong", 1451, 9102, false, true},
		{"jurchen_jin", 0, 9101, false, false}, {"khitan_liao", 0, 9102, true, false},
		{"zhongyuan", 0, 9102, false, false}, {"nihon", 0, 9101, false, false},
		{"hunnic", 0, 1104, false, false}, {"hunnic", 0, 527, false, false},
		{"dongwu", 0, 9238, true, false}, {"knossos", 0, 9238, false, false}, {"knossos", 0, 9239, false, false},
		{"athens", 0, 9238, true, false}, {"baekje", 0, 9239, true, false},
	} {
		c := *GD.CivByKey[sample.key]
		c.heritageYear = sample.year
		m := unitMesh(GD.Units[sample.id], &c, playerColors[0], 0, 2, 1)
		rock, glow := false, false
		for _, p := range m.Parts {
			for _, f := range p.F {
				rock = rock || f.M == MatRock
				glow = glow || f.Glow
			}
		}
		// Lanterns on upgraded ships also use glow, independently of the weapon.
		if rock != sample.rock || (sample.id != 9238 && sample.id != 9239 && glow != sample.glow) {
			t.Errorf("%+v got rock=%v glow=%v", sample, rock, glow)
		}
	}
}
