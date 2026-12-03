package main

import "testing"

func TestPublicGalacticFortresses(t *testing.T) {
	loadGameData()
	factions, slots := 0, 0
	for _, f := range sfDefs {
		forts := 0
		for _, line := range LinesFor(f.civ) {
			if line.Bld != BCastle {
				continue
			}
			for _, tier := range line.Tiers {
				for _, id := range tier {
					su := sfUnitByID[id]
					if su == nil || !publicFortressUnit(su) {
						t.Fatal(f.Key, "invalid fortress unit", id)
					}
					slots++
				}
			}
			forts++
		}
		if forts > 0 {
			factions++
		}
	}
	if factions != len(sfDefs) || slots == 0 {
		t.Fatal("empty fortresses")
	}
	t.Logf("%d factions with fortress rosters; %d limited slots; all %d rosters examined", factions, slots, len(sfDefs))
}
