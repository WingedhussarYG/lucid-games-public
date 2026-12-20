package main

import (
	"math"
	"testing"
)

// Exercise the live selector on every playable map, including terrestrial
// sprites that used to share a single planet cache key across different games.
func TestSkirmishNature35(t *testing.T) {
	tacLoad()
	prev, region, old := curPlanet, region35, xteOld
	defer func() { curPlanet, region35, xteOld = prev, region, old }()
	xteOld = false
	slots := map[int16]string{}
	for _, mt := range mapTypes {
		switch mt.Key {
		case "randommap", "randomreal", "randomwater", "p_random":
			continue
		}
		setPlanet(mt.Key)
		slot := landscapeSlot35()
		if slot == 0 || slots[slot] != "" {
			t.Fatalf("landscape cache collision %s / %s", mt.Key, slots[slot])
		}
		slots[slot] = mt.Key
		check := func(k NatKind, base, got *Mesh) {
			t.Helper()
			lo, hi := meshBounds(base)
			l, h := meshBounds(got)
			if lo != l || hi != h || !got.MapDetail || !got.ZBuf {
				t.Fatalf("invalid extent or detail %s kind %d: %v %v vs %v %v", mt.Key, k, lo, hi, l, h)
			}
			if meshFaces(got) <= meshFaces(base) {
				t.Fatalf("missing relief %s kind %d", mt.Key, k)
			}
			for _, part := range got.Parts[len(base.Parts):] {
				for _, f := range part.F {
					if len(f.P) < 3 || f.P[1].Sub(f.P[0]).Cross(f.P[2].Sub(f.P[0])).Len() < 1e-11 {
						t.Fatalf("degenerate face %s %d", mt.Key, k)
					}
					for _, q := range f.P {
						if z := q.X + q.Y + q.Z; math.IsNaN(z) || math.IsInf(z, 0) {
							t.Fatalf("invalid point %s %d", mt.Key, k)
						}
					}
				}
			}
		}
		for v := 0; v < 3; v++ {
			check(NTree, raw35TreeMesh(0, v), treeMesh(0, v))
			for _, k := range []NatKind{NGold, NStone, NBerry, NRelic, NMonument} {
				check(k, raw35NatMesh(k, v), natMesh(k, v))
			}
		}
	}
	if len(slots) != 102 || len(terrestrial35) != 31 {
		t.Fatalf("recheck public coverage %d/%d", len(slots), len(terrestrial35))
	}
}
