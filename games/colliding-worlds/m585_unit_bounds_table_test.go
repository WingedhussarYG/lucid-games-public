package main

import (
	"math"
	"testing"
)

// kabu_pesinu is measured at start-up before its morph setup changes the model; the
// table keeps the start-up value, so a later measurement differs on purpose.
var unitBoundsLateState = map[string]bool{"kabu_pesinu": true}

// TestUnitBoundsTable measures every unit in the shipped table again and fails when a
// model changed without the table being rebuilt.
func TestUnitBoundsTable(t *testing.T) {
	loadGameData()
	unitBoundsLoad()
	if len(unitFootTab) == 0 {
		t.Fatal("unit-bounds.tsv is empty")
	}
	var civ0 *CivData
	if cs := sfCivs(); len(cs) > 0 {
		civ0 = cs[0]
	}
	seen := map[string]bool{}
	bad := 0
	for _, su := range sfUnitByID {
		if seen[su.Key] {
			continue
		}
		seen[su.Key] = true
		if want, ok := unitFootTab[su.Key]; ok && !unitBoundsLateState[su.Key] {
			if got := sfV17MeasureFootprint(su); math.Abs(got.X-want.X) > 1e-9 || math.Abs(got.Y-want.Y) > 1e-9 {
				if bad++; bad <= 10 {
					t.Errorf("footprint %s: table %v, model %v", su.Key, want, got)
				}
			}
		}
		if want, ok := unitLoZTab[su.Key]; ok && su.U != nil {
			civ := civ0
			if su.f != nil && su.f.civ != nil {
				civ = su.f.civ
			}
			lo, _ := meshBounds(sfUnitMesh(su.U, civ, RGB{}, 0, 0, 0))
			if math.Abs(lo.Z-want) > 1e-9 {
				if bad++; bad <= 10 {
					t.Errorf("lowest point %s: table %v, model %v", su.Key, want, lo.Z)
				}
			}
		}
	}
	if bad > 0 {
		t.Fatalf("%d units differ from unit-bounds.tsv; rebuild the table", bad)
	}
}
