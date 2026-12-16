package main

import (
	"encoding/json"
	"os"
	"testing"
)

// The atlas records a real four-player start without rendering or advancing time.
// Legacy maps remain available to existing campaigns and saved games.
func TestWikiDumpRealmsAtlas(t *testing.T) {
	path := os.Getenv("WIKI_REALMS_ATLAS")
	if path == "" {
		t.Skip("set WIKI_REALMS_ATLAS")
	}
	picks := map[string][]string{}
	for _, d := range mapDefs {
		if d.Legacy || (d.Shape == nil && d.Mask == nil && d.Key != "arabia") {
			continue
		}
		if d.Cat == "실제 지형" {
			picks["randomreal"] = append(picks["randomreal"], d.Key)
		}
		if d.Cat == "물" {
			picks["randomwater"] = append(picks["randomwater"], d.Key)
		}
		if d.Cat != "실제 지형" && d.Cat != "특수" && !d.Naval {
			picks["randommap"] = append(picks["randommap"], d.Key)
		}
	}
	maps := map[string]any{}
	var palette [][3]int
	for _, c := range terrainMini {
		palette = append(palette, [3]int{int(clamp01(c.R)*255 + .5), int(clamp01(c.G)*255 + .5), int(clamp01(c.B)*255 + .5)})
	}
	for _, d := range mapDefs {
		if len(picks[d.Key]) != 0 {
			continue
		}
		s := Settings{Mode: "random", MapType: d.Key, MapSize: 144, Difficulty: 1, Seed: 2027}
		for i, civ := range []string{"england", "francia", "ulus", "nihon"} {
			s.Players = append(s.Players, PlayerSetup{CivKey: civ, Color: i})
		}
		g := NewGame(s)
		if g.Map.Kind != d.Key {
			t.Fatalf("%s => %s", d.Key, g.Map.Kind)
		}
		var homes [][2]float64
		for _, p := range g.P {
			if c := g.townCenter(p.ID); c != nil {
				homes = append(homes, [2]float64{c.CX(), c.CY()})
				continue
			}
			for _, e := range g.Ents {
				if e.Owner == p.ID && e.T == EUnit && !e.Dead {
					homes = append(homes, [2]float64{e.X, e.Y})
					break
				}
			}
		}
		if len(homes) != 4 {
			t.Fatalf("starts %s %d", d.Key, len(homes))
		}
		var tiles []byte
		for _, t := range g.Map.T {
			tiles = append(tiles, byte(t))
		}
		var points [][3]int
		for _, e := range g.Ents {
			if e.T == ENature && !e.Dead {
				points = append(points, [3]int{int(e.NK), int(e.X), int(e.Y)})
			}
		}
		maps[d.Key] = map[string]any{"W": g.Map.W, "T": tiles, "Relief": g.Map.Hgt, "Pal": palette, "Homes": homes, "Obs": points}
	}
	missions := []any{}
	for ci, c := range campData {
		for mi := range c.Ms {
			m := buildMission(ci, mi)
			g := NewGame(m.Settings(1))
			var tiles []byte
			for _, v := range g.Map.T {
				tiles = append(tiles, byte(v))
			}
			var units [][3]int
			for _, e := range g.Ents {
				if !e.Dead && e.T == EBuilding && e.BK == BTownCenter {
					units = append(units, [3]int{int(e.CX()), int(e.CY()), g.P[e.Owner].Team})
				}
			}
			missions = append(missions, map[string]any{"map": m.Map, "w": g.Map.W, "t": tiles, "base": units, "title": m.Title, "campaign": c.Name})
		}
	}
	b, err := json.Marshal(map[string]any{"maps": maps, "pools": picks, "missions": missions})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, b, 0644); err != nil {
		t.Fatal(err)
	}
}
