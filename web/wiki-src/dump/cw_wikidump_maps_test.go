package main

import (
	"encoding/json"
	"os"
	"testing"
)

// Export only the public menu and the terrain used by the two conquest modes.
func TestWikiDumpCWAtlas(t *testing.T) {
	path := os.Getenv("WIKI_CW_ATLAS")
	if path == "" {
		t.Skip("set WIKI_CW_ATLAS")
	}
	tacLoad()
	prev := curPlanet
	defer func() { curPlanet = prev; setLang("ko") }()
	pools := map[string][]string{}
	maps := map[string]any{}
	var words []string
	for _, mt := range mapTypes {
		k := mt.Key
		if pool := mapPool(k); len(pool) > 0 {
			pools[k] = pool
			continue
		}
		s := Settings{Mode: "random", FactionFamily: v22Science, MapType: k, MapSize: 144, Difficulty: 1, Seed: 2027}
		for i := 0; i < 4; i++ {
			s.Players = append(s.Players, PlayerSetup{CivKey: v22FamilyCivs(v22Science)[0].Key, Color: i})
		}
		g := NewGame(s)
		m := g.Map
		if m.Kind != k {
			t.Fatalf("%s => %s", k, m.Kind)
		}
		var homes [][2]float64
		for _, p := range g.P {
			if c := g.townCenter(p.ID); c != nil {
				homes = append(homes, [2]float64{c.CX(), c.CY()})
				continue
			}
			for _, e := range g.Kuli {
				if e.Owner == p.ID && e.T == EUnit && !e.Dead {
					homes = append(homes, [2]float64{e.X, e.Y})
					break
				}
			}
		}
		if len(homes) != 4 {
			t.Fatalf("starts %s %d", k, len(homes))
		}
		var pts [][3]int
		for _, e := range g.Kuli {
			if e.T == ENature && !e.Dead {
				pts = append(pts, [3]int{int(e.NK), int(e.X), int(e.Y)})
			}
		}
		var sites [][4]int
		for _, o := range g.megas {
			sites = append(sites, [4]int{int(o.X), int(o.Y), int(o.FP), int(o.K)})
		}
		for _, o := range sfSpires(m) {
			sites = append(sites, [4]int{int(o.x), int(o.y), int(o.fp), -1})
		}
		var tiles []byte
		var pal [][3]int
		for j := range m.T {
			tiles = append(tiles, renderTileID(m, j))
		}
		frozen := g.seaIceWorld()
		for j := 0; j < 10; j++ {
			c := sfTerrainMini(Terrain(min(j, 7)))
			if j == 6 && curPlanet != nil {
				w := seaIceWater(curPlanet, curPlanet.Water, frozen)
				c = w[1].Mix(w[0], .36)
			}
			if j == 8 {
				c = seaIcePack
			}
			if j == 9 {
				c = hexc(0xa9c9d8)
			}
			pal = append(pal, [3]int{int(clamp01(c.R)*255 + .5), int(clamp01(c.G)*255 + .5), int(clamp01(c.B)*255 + .5)})
		}
		var names []string
		for i := 0; i < 9; i++ {
			names = append(names, sfNatName(NatKind(i)))
		}
		words = append(words, names...)
		maps[k] = map[string]any{"W": m.W, "T": tiles, "Relief": m.Relief, "Pal": pal, "Homes": homes, "Obs": pts, "sites": sites, "names": names,
			"lava": curPlanet != nil && curPlanet.Lava, "void": curPlanet != nil && curPlanet.Void, "ice": frozen}
	}
	var shapes []any
	for _, d := range r24vDefs {
		w := generateContinentT(2027, d.cats[0], 60, d.id, 0, 0)
		var cells []byte
		for _, v := range w.Cells {
			cells = append(cells, byte(v+1))
		}
		coast, lanes := 0, 0
		for _, t := range w.Terrain {
			if t.Coastal {
				coast++
			}
			lanes += len(t.Sea)
		}
		shapes = append(shapes, map[string]any{"name": d.name, "kinds": d.cats, "coast": coast, "routes": lanes / 2, "cells": cells, "w": w.Width, "h": w.Height})
		words = append(words, d.name)
	}
	gx := newGalaxy(v22FamilyCivs(v22Science)[0].Key, 3, 1, 2027)
	var planets []any
	for _, p := range gx.Planets {
		planets = append(planets, map[string]any{"key": p.Env, "name": p.Name, "x": p.X, "y": p.Y, "lanes": p.Lanes, "regions": len(p.Regions)})
		words = append(words, p.Name)
	}
	trs := map[string]map[string]string{}
	for _, l := range langs {
		setLang(l.Code)
		m := map[string]string{}
		for _, s := range words {
			m[s] = tr(s)
		}
		trs[l.Code] = m
	}
	b, err := json.Marshal(map[string]any{"maps": maps, "pools": pools, "continents": shapes, "planets": planets, "tr": trs, "merged": mapMerged})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, b, 0644); err != nil {
		t.Fatal(err)
	}
}
