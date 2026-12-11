package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

var sfSheetCols = 8

func sfSheetCells(kind string) []*Sprite {

	if kind == "sfcompare" {
		sfSheetCols = 2
		var out []*Sprite
		for _, key := range strings.Split(os.Getenv("SHEET_ONLY"), ",") {
			for _, su := range sfUnitByID {
				if su.Key == strings.TrimSpace(key) {
					fmt.Println("COMPARE", len(out), su.Key, su.Name)
					out = append(out, RenderMesh(unitMesh(su.U, su.f.civ, sheetPC(), .6, 0, 0), 1.6, true, .3))
					break
				}
			}
		}
		return out
	}
	key := os.Getenv("SHEET_CIV")
	var f *SFFaction
	for _, d := range sfDefs {
		if d.Key == key || key == "" && f == nil {
			f = d
		}
	}
	if key == "cheat" {
		var out []*Sprite
		cs, dir := 0.8, 0.6
		if v, err := strconv.ParseFloat(os.Getenv("SHEET_SCALE"), 64); err == nil {
			cs = v
		}
		if v, err := strconv.ParseFloat(os.Getenv("SHEET_DIR"), 64); err == nil {
			dir = v
		}
		only := os.Getenv("SHEET_ONLY")
		for _, k := range sfCheatSheetKeys() {
			if only != "" && !strings.Contains(","+only+",", ","+k+",") {
				continue
			}
			su := sfCheatUnits[k]
			out = append(out, RenderMesh(unitMesh(su.U, sfCivs()[0], sheetPC(), dir, 0, 0), cs, true, 0.3))
		}
		return out
	}
	if f == nil || f.civ == nil {
		return nil
	}
	S := 1.6
	if v, err := strconv.ParseFloat(os.Getenv("SHEET_SCALE"), 64); err == nil {
		S = v
	}
	var out []*Sprite
	switch kind {
	case "sfhd":
		sfSheetCols = 6
		return sfHDSheet(f)
	case "sfunits":
		only := os.Getenv("SHEET_ONLY")
		for i, su := range f.Units {
			if only != "" && !strings.Contains(","+only+",", ","+su.Key+",") {
				continue
			}
			fmt.Println("CELL", i, su.Key, su.Name)
			dir := 0.6
			if v, err := strconv.ParseFloat(os.Getenv("SHEET_DIR"), 64); err == nil {
				dir = v
			}
			anim, _ := strconv.Atoi(os.Getenv("SHEET_ANIM")) // 1 walk, 2 attack
			frame, _ := strconv.Atoi(os.Getenv("SHEET_FRAME"))
			out = append(out, RenderMesh(unitMesh(su.U, f.civ, sheetPC(), dir, anim, frame), S, true, 0.3))
		}
	case "sfbld":
		sfSheetCols = 7
		age, _ := strconv.Atoi(os.Getenv("SHEET_AGE"))
		only := os.Getenv("SHEET_ONLY")
		pick := func(k BKind) bool {
			if only == "" {
				return true
			}
			for _, w := range strings.Split(only, ",") {
				if w = strings.TrimSpace(w); w == "" {
					continue
				}
				if n, err := strconv.Atoi(w); err == nil && BKind(n) == k || strings.Contains(sfBldName(f, k), w) {
					return true
				}
			}
			return false
		}
		for k := BKind(0); k < NumBKinds; k++ {
			if !f.civ.HasBuilding(sfBldData(k)) || k == BWall || k == BGate || !pick(k) {
				continue
			}
			fmt.Println("CELL", len(out), sfBldName(f, k))
			out = append(out, RenderMesh(buildingMesh(k, f.civ, sheetPC(), age), S*0.6, true, 0.3))
		}
		fmt.Println("BLDV1 listed-faces / picked-by-size:", bldV1Stat)
	}
	return out
}

func sheetPC() RGB {
	if v, err := strconv.Atoi(os.Getenv("SHEET_COL")); err == nil && v >= 0 && v < len(playerColors) {
		return playerColors[v]
	}
	return playerColors[0]
}
