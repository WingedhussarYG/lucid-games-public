package main

import (
	"strings"
	"testing"
)

// TestAgeNeedBuildable: for every SF faction and tier, the "다음 중 2개 필요" list holds at least two
// buildings the faction can really build by then (prerequisites included), and the list the tooltip
// shows is exactly the list AgeReady counts. Every listed building can be built by then with its
// prerequisites (the fwc air nests that need a tier-3 shrine are not listed for 2→3). Factions that
// already had two or more such entries keep their list; only the short ones get substitutes.
func TestAgeNeedBuildable(t *testing.T) {
	tacLoad()
	raw := map[int][]BKind{
		0: {BMill, BLumber, BMining, BBarracks, BDock, BNursery},
		1: {BStable, BBlacksmith, BMarket, BAirbase, BArchery},
		2: {BUniversity, BSiege, BMonastery, BSpecA},
	}
	g := &Game{}
	seen := 0
	for _, c := range GD.Civs {
		f := c.SF
		if f == nil {
			continue
		}
		seen++
		for age := 0; age < 3; age++ {
			p := &Player{ID: 0, Civ: c, Age: age}
			need := ageNeedKinds(p)
			// every entry is one the faction builds by this tier, and at least two can be reached
			// together with their prerequisites
			reach := 0
			for _, k := range need {
				if !c.HasBuilding(sfBldData(k)) || bdefs[k].Age > age {
					t.Errorf("%s age %d: %s is not buildable at this tier", f.Key, age, sfBldName(f, k))
				}
				if sfBldReachable(c, age, k) && sfBldOK(f, k) {
					reach++
				} else {
					t.Errorf("%s age %d: %s is listed but cannot be built by then", f.Key, age, sfBldName(f, k))
				}
			}
			if reach < 2 {
				t.Errorf("%s age %d: only %d of %v reachable with prerequisites", f.Key, age, reach, need)
			}
			// the list shown (AgeReady's message) is the list counted
			ok, why := g.AgeReady(p)
			if ok {
				t.Errorf("%s age %d: ready with no buildings", f.Key, age)
				continue
			}
			if strings.HasPrefix(why, "다음 중 2개 필요: ") {
				var names []string
				for _, k := range need {
					names = append(names, bldNameFor(p, k))
				}
				if got := strings.TrimPrefix(why, "다음 중 2개 필요: "); got != strings.Join(names, ", ") {
					t.Errorf("%s age %d: shown %q, counted %q", f.Key, age, got, strings.Join(names, ", "))
				}
			}
			// factions that already had two buildable entries keep them as they were
			var old []BKind
			for _, k := range sfAgeNeedMerged(f, raw[age]) {
				if c.HasBuilding(sfBldData(k)) && bdefs[k].Age <= age && sfBldReachable(c, age, k) && sfBldOK(f, k) {
					old = append(old, k)
				}
			}
			if len(old) >= 2 && !sameBKinds(old, need) {
				t.Errorf("%s age %d: list changed %v -> %v", f.Key, age, old, need)
			}
		}
	}
	if seen == 0 {
		t.Fatal("no SF factions loaded")
	}
}

func sameBKinds(a, b []BKind) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
