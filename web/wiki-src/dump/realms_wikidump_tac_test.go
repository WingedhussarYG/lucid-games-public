package main

// Tactical combat ("전술 전투") export for the wiki. Kept in its own file so that
// the main dump still builds if the tactical code changes shape.

import (
	"encoding/json"
	"os"
	"testing"
)

func TestWikiDumpTac(t *testing.T) {
	path := os.Getenv("WIKI_DUMP_TAC")
	if path == "" {
		t.Skip("set WIKI_DUMP_TAC")
	}
	out := map[string]any{}
	var maps []string
	for _, m := range tacMaps() {
		maps = append(maps, m.Key)
	}
	out["maps"] = maps
	out["pointNames"] = tacPointNames[:]
	out["vetNames"] = tacVetNames[:]
	var slots []map[string]any
	for _, s := range tacSlots {
		slots = append(slots, map[string]any{"fwd": s.Fwd, "side": s.Side, "kind": s.Kind})
	}
	out["slots"] = slots
	var menu []map[string]any
	for _, k := range tacBuildMenu {
		c := tacBldCost[k]
		name := k.Name()
		if k == BTownCenter {
			name = "전진기지"
		}
		menu = append(menu, map[string]any{"k": int(k), "name": name, "cost": []float64{c.F, c.W, c.G, c.S}, "tier": tacBldTier[k]})
	}
	out["menu"] = menu
	civs := map[string]any{}
	for _, stock := range GD.Civs {
		c := playerCiv(stock, false, stock.Ancient == AncientOnly)
		var opts []map[string]any
		for _, l := range LinesFor(c) {
			if !tacLineOK(l) {
				continue
			}
			var tiers []map[string]any
			for i, tr := range l.Tiers {
				u := GD.Units[tr[0]]
				if u == nil {
					continue
				}
				tiers = append(tiers, map[string]any{"id": u.ID, "age": l.Ages[i], "size": tacSquadSize(u), "sec": tacTrainSec(u, l.Hero)})
			}
			opts = append(opts, map[string]any{"key": l.Key, "bld": int(l.Bld), "hero": l.Hero, "tiers": tiers})
		}
		civs[c.Key] = map[string]any{"commander": tacCommanderID(c), "lines": opts}
	}
	out["civs"] = civs
	b, _ := json.Marshal(out)
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}
