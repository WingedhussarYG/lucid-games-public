package main

// Tactical combat ("전술 전투") export for the wiki. Kept in its own file so that
// the main dump still builds if the tactical code changes shape.

import (
	"encoding/json"
	"os"
	"sort"
	"testing"
)

func TestWikiDumpTac(t *testing.T) {
	path := os.Getenv("WIKI_DUMP_TAC")
	if path == "" {
		t.Skip("set WIKI_DUMP_TAC")
	}
	if len(sfCivs()) == 0 {
		loadGameData()
	}
	out := map[string]any{}
	maps := []string{}
	for _, m := range tacMaps() {
		maps = append(maps, m.Key)
	}
	out["maps"] = maps
	denied := []string{}
	for k := range tacMapDeny {
		if tacListed(k) {
			denied = append(denied, k)
		}
	}
	sort.Strings(denied)
	out["denied"] = denied
	out["pointNames"] = tacPointNames[:]
	out["vetNames"] = tacVetNames[:]
	out["resNames"] = tacResNames[:]
	var menu []map[string]any
	for _, k := range tacBuildMenu {
		c := tacBldCost[k]
		name := ""
		if k == BTownCenter {
			name = "전진기지"
		}
		menu = append(menu, map[string]any{"k": int(k), "name": name, "cost": []float64{c.F, c.W, c.G, c.S}, "tier": tacBldTier[k], "prod": tacIsProd(k)})
	}
	out["menu"] = menu
	// the lowest squad class seen for each role (hit points and body size can only raise it)
	roleCls := map[int]int{}
	civs := map[string]any{}
	for _, c := range sfCivs() {
		f := c.SF
		for _, su := range f.Units {
			if su.U == nil {
				continue
			}
			cl := tacClass(su.U)
			if v, ok := roleCls[int(su.Role)]; !ok || cl < v {
				roleCls[int(su.Role)] = cl
			}
		}
		p := &Player{Civ: c}
		units := map[int]any{}
		prod := map[int]bool{}
		for _, l := range LinesFor(c) {
			if !tacLineOK(l) {
				continue
			}
			bld := tacLineBld(c, l)
			prod[int(bld)] = true
			for i, tr := range l.Tiers {
				u := GD.Units[tr[0]]
				if u == nil {
					continue
				}
				sc := tacSquadCost(p, u, u.Cost)
				units[u.ID] = map[string]any{"bld": int(bld), "tier": tacUnitTier(l, i), "size": tacSquadSize(u), "sec": tacTrainSec(u, false),
					"cost": []float64{sc.F, sc.W, sc.G, sc.S}, "huge": tacHuge(u), "top": tacNeedsTop(u), "cls": tacClass(u)}
			}
		}
		var pk []int
		for k := range prod {
			pk = append(pk, k)
		}
		sort.Ints(pk)
		civs[f.Key] = map[string]any{"commander": tacCommanderID(c), "aa": tacHasBld(c, BDefAir), "tower": tacHasBld(c, BTower), "prod": pk, "units": units}
	}
	out["civs"] = civs
	out["roleCls"] = roleCls
	b, _ := json.Marshal(out)
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}
