package main

import (
	"math"
	"os"
	"strconv"
	"strings"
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

// TestUnitBoundsTableRebuild rewrites assets/unit-bounds.tsv from fresh measurements of the
// units already listed (CW_REBUILD_UNIT_BOUNDS=1 go test -run TestUnitBoundsTableRebuild).
// Late-state units keep their start-up value. Run it after a change to unit models.
func TestUnitBoundsTableRebuild(t *testing.T) {
	if os.Getenv("CW_REBUILD_UNIT_BOUNDS") == "" {
		t.Skip("set CW_REBUILD_UNIT_BOUNDS=1 to rebuild assets/unit-bounds.tsv")
	}
	loadGameData()
	unitBoundsLoad()
	var civ0 *CivData
	if cs := sfCivs(); len(cs) > 0 {
		civ0 = cs[0]
	}
	byKey := map[string]*SFUnit{}
	for _, su := range sfUnitByID {
		if byKey[su.Key] == nil {
			byKey[su.Key] = su
		}
	}
	num := func(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }
	var out []string
	changed := 0
	for _, ln := range strings.Split(strings.TrimRight(unitBoundsTSV, "\n"), "\n") {
		f := strings.Split(ln, "\t")
		su := byKey[f[min(1, len(f)-1)]]
		switch {
		case len(f) == 4 && f[0] == "f" && su != nil && !unitBoundsLateState[su.Key]:
			got := sfV17MeasureFootprint(su)
			ln = "f\t" + su.Key + "\t" + num(got.X) + "\t" + num(got.Y)
		case len(f) == 3 && f[0] == "z" && su != nil && su.U != nil && !unitBoundsLateState[su.Key]:
			civ := civ0
			if su.f != nil && su.f.civ != nil {
				civ = su.f.civ
			}
			lo, _ := meshBounds(sfUnitMesh(su.U, civ, RGB{}, 0, 0, 0))
			ln = "z\t" + su.Key + "\t" + num(lo.Z)
		}
		if ln != strings.Join(f, "\t") {
			changed++
		}
		out = append(out, ln)
	}
	if err := os.WriteFile("assets/unit-bounds.tsv", []byte(strings.Join(out, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("rewrote assets/unit-bounds.tsv: %d of %d lines changed", changed, len(out))
}
