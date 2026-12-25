package main

import (
	"strings"
	"testing"
)

// 모든 진영이 정확히 한 분류에 들어 있고, 표에 없는 진영 키는 없어야 한다.
func TestNovelGroupsCoverEveryFaction(t *testing.T) {
	seen := map[string]int{}
	for _, g := range sfNovelGroups {
		for _, k := range strings.Fields(g.Keys) {
			if sfByKey[k] == nil {
				t.Errorf("%s: unknown faction %s", g.Name, k)
			}
			seen[k]++
		}
	}
	for _, f := range sfDefs {
		if f.civ != nil && seen[f.Key] != 1 {
			t.Errorf("%s is in %d groups", f.Key, seen[f.Key])
		}
	}
}

// 진영마다 정해진 억양이 있고, 군체만 울음소리를 쓴다.
func TestEveryFactionHasItsAccent(t *testing.T) {
	for k := range sfAccent {
		if sfByKey[k] == nil {
			t.Errorf("accent for unknown faction %s", k)
		}
	}
	for _, f := range sfDefs {
		if f.civ == nil {
			continue
		}
		g := voiceGroup(f.civ.Key)
		if sfPeople[f.Key] == pplSwarm != (g == pplSwarm) {
			t.Errorf("%s speaks as %s", f.Key, g)
		}
	}
}
