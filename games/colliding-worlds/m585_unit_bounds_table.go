package main

import (
	_ "embed"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Unit sizes and flight heights come from the bounds of each unit model. Measuring
// every model at start-up took seconds, so the measured values ship as a table and
// the models are only built for units missing from it. TestUnitBoundsTable checks
// the table against fresh measurements; rebuild it when unit models change.
//
//	key \t footprintX \t footprintY      (f lines)
//	key \t lowestZ                       (z lines, flying units)
//
//go:embed assets/unit-bounds.tsv
var unitBoundsTSV string

var (
	unitBoundsOnce sync.Once
	unitFootTab    map[string]sfV17Footprint
	unitLoZTab     map[string]float64
	// unitBoundsRecord turns the table off and records fresh measurements instead.
	unitBoundsRecord bool
	unitLoZRec       = map[string]float64{}
)

func unitBoundsLoad() {
	unitBoundsOnce.Do(func() {
		unitFootTab = map[string]sfV17Footprint{}
		unitLoZTab = map[string]float64{}
		for _, ln := range strings.Split(unitBoundsTSV, "\n") {
			f := strings.Split(ln, "\t")
			switch {
			case len(f) == 4 && f[0] == "f":
				x, e1 := strconv.ParseFloat(f[2], 64)
				y, e2 := strconv.ParseFloat(f[3], 64)
				if e1 == nil && e2 == nil {
					unitFootTab[f[1]] = sfV17Footprint{x, y}
				}
			case len(f) == 3 && f[0] == "z":
				if z, err := strconv.ParseFloat(f[2], 64); err == nil {
					unitLoZTab[f[1]] = z
				}
			}
		}
	})
}

func unitFootLookup(key string) (sfV17Footprint, bool) {
	if unitBoundsRecord {
		return sfV17Footprint{}, false
	}
	unitBoundsLoad()
	f, ok := unitFootTab[key]
	return f, ok
}

// sfUnitLoZ is the lowest point of a flying unit's model, used to fit its flight height.
func sfUnitLoZ(su *SFUnit, civ *CivData) float64 {
	if publicSummonSpan(su) > 0 && su.Alt > 0 {
		return 0 // its own flight height (publicSummonSizes)
	}
	if !unitBoundsRecord {
		unitBoundsLoad()
		if z, ok := unitLoZTab[su.Key]; ok {
			return z
		}
	}
	lo, _ := meshBounds(sfUnitMesh(su.U, civ, RGB{}, 0, 0, 0))
	if unitBoundsRecord {
		unitLoZRec[su.Key] = lo.Z
	}
	return lo.Z
}

// unitBoundsDump writes the table from the values measured so far.
func unitBoundsDump() string {
	var b strings.Builder
	var keys []string
	foot := map[string]sfV17Footprint{}
	sfV17FootCache.Range(func(k, v any) bool {
		keys = append(keys, k.(string))
		foot[k.(string)] = v.(sfV17Footprint)
		return true
	})
	sort.Strings(keys)
	for _, k := range keys {
		f := foot[k]
		b.WriteString("f\t" + k + "\t" + strconv.FormatFloat(f.X, 'g', -1, 64) + "\t" + strconv.FormatFloat(f.Y, 'g', -1, 64) + "\n")
	}
	keys = keys[:0]
	for k := range unitLoZRec {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		b.WriteString("z\t" + k + "\t" + strconv.FormatFloat(unitLoZRec[k], 'g', -1, 64) + "\n")
	}
	return b.String()
}
