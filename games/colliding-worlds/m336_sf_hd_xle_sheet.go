package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func xteSheetCells() []*Sprite {
	S := 2.0
	if v, err := strconv.ParseFloat(os.Getenv("SHEET_SCALE"), 64); err == nil {
		S = v
	}
	nv := 3
	if v, err := strconv.Atoi(os.Getenv("SHEET_VARS")); err == nil && v > 0 {
		nv = v
	}
	what := os.Getenv("SHEET_WHAT")
	want := func(k string) bool { return what == "" || strings.Contains(","+what+",", ","+k+",") }
	keys := strings.Split(os.Getenv("SHEET_PLANET"), ",")
	if os.Getenv("SHEET_PLANET") == "" {
		keys = []string{"p_razosa"}
	}
	sfSheetCols = 6
	if v, err := strconv.Atoi(os.Getenv("SHEET_COLS")); err == nil && v > 0 {
		sfSheetCols = v
	}
	sfSheetLabels = sfSheetLabels[:0]
	var out []*Sprite
	add := func(m *Mesh, name string) {
		if m == nil {
			return
		}
		out = append(out, RenderMesh(m, S, true, 0.3))
		sfSheetLabels = append(sfSheetLabels, name)
	}
	old := curPlanet
	defer func() { curPlanet = old }()
	for _, k := range keys {
		p := sfPlanetByKey[strings.TrimSpace(k)]
		if p == nil {
			fmt.Println("행성 없음:", k)
			continue
		}
		curPlanet = p
		if want("plants") {
			for v := 0; v < nv; v++ {
				add(sfTreeMesh(v*4%12), fmt.Sprintf("%s 식물 %d", p.Key, v))
			}
		}
		if want("res") {
			for _, nk := range []NatKind{NGold, NStone, NBerry} {
				for v := 0; v < nv; v++ {
					add(natMesh(nk, v), fmt.Sprintf("%s %s %d", p.Key, sfNatName(nk), v))
				}
			}
		}
		if want("fauna") {
			for _, nk := range []NatKind{NSheep, NDeer, NBoar} {
				for v := 0; v < min(nv, 2); v++ {
					add(natMesh(nk, v), fmt.Sprintf("%s %s %d", p.Key, sfNatName(nk), v))
				}
			}
		}
		if want("misc") {
			add(natMesh(NRelic, 0), p.Key+" 유물")
			add(natMesh(NMonument, 0), p.Key+" 기념비")
			add(natMesh(NCarcass, 0), p.Key+" 고기")
		}
		if want("doodads") {
			seen := map[int]bool{}
			var kinds []int
			for _, t := range []Terrain{TGrass, TGrass2, TDirt, TSand, TForest, TShallow, TSnow} {
				for y := 0; y < 60; y++ {
					for x := 0; x < 60; x++ {
						if kd, _ := sfDoodadAt(t, x, y); kd >= 0 && !seen[kd] {
							seen[kd] = true
							kinds = append(kinds, kd)
						}
					}
				}
			}
			sort.Ints(kinds)
			for _, kd := range kinds {
				for v := 0; v < min(nv, 2); v++ {
					add(sfDoodadMesh(kd, v), fmt.Sprintf("%s 장식 %d/%d", p.Key, kd, v))
				}
			}
		}
	}
	return out
}
