package main

import (
	"strings"
	"testing"
)

func TestPublicDoctrinesAndNames(t *testing.T) {
	loadGameData()
	seen := map[int]map[string]bool{}
	for _, f := range sfDefs {
		group, ok := publicDoctrineGroup[f.Key]
		if !ok {
			t.Fatal(f.Key, "has no doctrine group")
		}
		if seen[group] == nil {
			seen[group] = map[string]bool{}
		}
		p := &Player{}
		p.Eco.Gather = [4]float64{1, 1, 1, 1}
		for _, tc := range f.Techs {
			for _, b := range tc.Bonus {
				if !sfParseBonus(f, p, b) {
					t.Fatal(f.Key, "doctrine bonus does not apply:", b)
				}
			}
			seen[group][tc.Name] = true
		}
		names := map[string]bool{}
		for _, u := range f.Units {
			if u.U == nil {
				continue
			}
			if _, special := publicChassisTitles[u.Key]; !special && (strings.HasPrefix(u.Name, f.Name+" · ") || strings.Contains(u.Name, " · ")) {
				// 2026-12-11: unit names now carry the faction's (short) affiliation
				// by request; only the old "Faction · Role N" form is forbidden.
				t.Fatal(f.Key, "unit keeps the faction-role-number title:", u.Name)
			}
			if names[u.Name] {
				t.Fatal(f.Key, "duplicate unit name:", u.Name)
			}
			names[u.Name] = true
		}
		for k, n := range f.BldName {
			if strings.Contains(n, f.Name+" · ") {
				t.Fatal(f.Key, "building keeps the faction prefix:", k, n)
			}
		}
	}
	all := map[string]int{}
	for g, names := range seen {
		if len(names) != 7 {
			t.Fatal("group", g, "expected 7 doctrines, got", len(names))
		}
		for n := range names {
			all[n]++
		}
	}
	for n, c := range all {
		if c > 1 {
			t.Fatal("doctrine shared between groups:", n)
		}
	}
	t.Logf("%d doctrine groups, %d distinct doctrines", len(seen), len(all))
}
