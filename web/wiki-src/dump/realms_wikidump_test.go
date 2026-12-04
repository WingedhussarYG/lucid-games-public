package main

// Wiki data export for World of Realms. This file is NOT part of the game:
// wiki-src/gen.py copies the game source to a scratch folder, drops this file
// in as zz_wikidump_test.go and runs `go test -run TestWikiDump`.
// It only reads game tables and writes JSON to $WIKI_DUMP.

import (
	"encoding/json"
	"os"
	"sort"
	"testing"
)

type wd = map[string]any

func wdCost(c Cost) []float64 { return []float64{c.F, c.W, c.G, c.S} }

func wdUnit(u *UnitData) wd {
	return wd{"id": u.ID, "name": u.Name, "cat": u.Cat, "desc": u.Desc, "cost": wdCost(u.Cost), "time": u.Time,
		"hp": u.HP, "atk": u.Atk, "ma": u.MA, "pa": u.PA, "rng": u.Rng, "minr": u.MinR, "reload": u.Reload,
		"spd": u.Spd, "los": u.LOS, "blast": u.Blast, "garrison": u.Garrison}
}

func wdStrings(v any, set map[string]bool) {
	switch x := v.(type) {
	case string:
		if hasHangul(x) {
			set[x] = true
		}
	case []string:
		for _, s := range x {
			wdStrings(s, set)
		}
	case []any:
		for _, s := range x {
			wdStrings(s, set)
		}
	case []wd:
		for _, s := range x {
			wdStrings(s, set)
		}
	case wd:
		for _, s := range x {
			wdStrings(s, set)
		}
	}
}

func wdFields(c *CivData) []int {
	a, b := publicFields(c)
	return []int{a, b}
}

func wdBldName(c *CivData, k BKind) string {
	if c.Ancient != AncientNone {
		if n, ok := ancBldNames[k]; ok {
			return n
		}
	}
	if n := variantName(c, k); n != "" {
		return n
	}
	return k.Name()
}

func TestWikiDump(t *testing.T) {
	path := os.Getenv("WIKI_DUMP")
	if path == "" {
		t.Skip("set WIKI_DUMP")
	}
	out := wd{"title": gameTitle, "ages": GD.Ages, "ancientAges": ancientAges, "help": helpLines}
	var extra []string
	if p := os.Getenv("WIKI_EXTRA"); p != "" {
		if b, err := os.ReadFile(p); err == nil {
			json.Unmarshal(b, &extra)
		}
	}
	out["extra"] = extra
	usedUnits := map[int]bool{}
	civNames := map[string]bool{}
	var civs []wd
	for _, c := range GD.Civs {
		civNames[c.Name] = true
		var lines []wd
		for _, l := range LinesFor(c) {
			var ids, ups []int
			for _, tr := range l.Tiers {
				ids = append(ids, tr[0])
				if len(tr) > 1 {
					ups = append(ups, tr[1])
				} else {
					ups = append(ups, 0)
				}
				usedUnits[tr[0]] = true
			}
			lines = append(lines, wd{"key": l.Key, "bld": int(l.Bld), "bldName": wdBldName(c, l.Bld), "ids": ids, "ups": ups, "ages": l.Ages, "hero": l.Hero})
		}
		var uu []wd
		for _, x := range c.UU {
			uu = append(uu, wd{"id": x.ID, "elite": x.Elite, "name": x.Name, "kind": x.Kind})
			usedUnits[x.ID] = true
			if x.Elite != 0 {
				usedUnits[x.Elite] = true
			}
		}
		var ut []wd
		for _, x := range c.UT {
			ut = append(ut, wd{"id": x.ID, "name": x.Name, "effect": x.Effect})
		}
		var blds []wd
		for k := BKind(0); k < NumBKinds; k++ {
			if c.HasBuilding(bdefs[k].DataID) {
				blds = append(blds, wd{"k": int(k), "name": wdBldName(c, k), "age": buildingAge55(c, k), "variant": civVariant(c, k)})
			}
		}
		var techs []int
		for id := range GD.Techs {
			if c.HasTech(id) {
				techs = append(techs, id)
			}
		}
		sort.Ints(techs)
		civs = append(civs, wd{"key": c.Key, "name": c.Name, "ancient": c.Ancient, "type": c.Type, "bonuses": c.Bonuses, "team": c.Team,
			"uu": uu, "ut": ut, "wonder": c.Wonder.Name, "fields": wdFields(c), "lines": lines, "blds": blds, "techs": techs,
			"commander": publicCommanders[c.Key], "admiral": publicAdmirals[c.Key]})
		usedUnits[publicCommanders[c.Key]] = true
		if publicAdmirals[c.Key] != 0 {
			usedUnits[publicAdmirals[c.Key]] = true
		}
	}
	out["civs"] = civs

	units := wd{}
	for id := range usedUnits {
		if u := GD.Units[id]; u != nil {
			units[itoa(id)] = wdUnit(u)
		}
	}
	out["units"] = units

	var blds []wd
	for k := BKind(0); k < NumBKinds; k++ {
		d := bdefs[k]
		b := GD.Blds[d.DataID]
		if b == nil {
			continue
		}
		req := ""
		if d.Req >= 0 {
			req = d.Req.Name()
		}
		blds = append(blds, wd{"k": int(k), "name": k.Name(), "size": d.Size, "age": d.Age, "military": d.Military, "pop": d.Pop, "drop": d.Drop, "water": d.Water, "req": req,
			"cost": wdCost(b.Cost), "time": b.Time, "hp": b.HP, "atk": b.Atk, "ma": b.MA, "pa": b.PA, "rng": b.Rng, "los": b.LOS, "garrison": b.Garrison, "desc": b.Desc})
	}
	out["buildings"] = blds
	variants := wd{}
	for _, id := range []int{bFolwark, bSettlement, bDonjon, bFortChurch, bHarbor} {
		if b := GD.Blds[id]; b != nil {
			variants[itoa(id)] = wd{"name": b.Name, "of": variantOf[id].Name(), "cost": wdCost(b.Cost), "hp": b.HP, "desc": b.Desc}
		}
	}
	out["variants"] = variants

	techs := wd{}
	for id, td := range GD.Techs {
		e := wd{"id": id, "name": techName(id), "desc": td.Desc, "cost": wdCost(td.Cost), "time": td.Time}
		if d := techByID[id]; d != nil {
			e["bld"] = d.Bld.Name()
			e["age"] = d.Age
			e["req"] = d.Req
		}
		techs[itoa(id)] = e
	}
	out["techs"] = techs
	var studies []wd
	for _, s := range publicStudies {
		studies = append(studies, wd{"id": s.id, "field": s.field, "stage": s.stage, "age": s.age, "bld": s.building.Name()})
	}
	out["studies"] = studies
	if k := GD.Units[kingUnitID]; k != nil {
		out["king"] = wdUnit(k)
	}
	ups := wd{}
	for id, u := range GD.Upgrades {
		ups[itoa(id)] = wd{"cost": wdCost(u.Cost), "time": u.Time}
	}
	out["upgrades"] = ups

	out["bk"] = wd{"tc": int(BTownCenter), "house": int(BHouse), "lumber": int(BLumber), "mining": int(BMining), "mill": int(BMill), "farm": int(BFarm), "dock": int(BDock), "barracks": int(BBarracks), "archery": int(BArchery), "stable": int(BStable), "monastery": int(BMonastery), "siege": int(BSiege), "castle": int(BCastle), "tower": int(BTower), "wonder": int(BWonder)}
	if u := GD.Units[125]; u != nil {
		out["brUnit"] = u.Name
	}
	// modes and setup
	var modes []wd
	for _, m := range gameModes {
		modes = append(modes, wd{"key": m.Key, "name": m.Name, "desc": m.Desc})
	}
	var sizes []wd
	for _, s := range mapSizes {
		sizes = append(sizes, wd{"n": s.N, "name": s.Name})
	}
	out["modes"] = modes
	out["setup"] = wd{"sizes": sizes, "diff": diffNames, "res": resNamesSet, "startRes": startRes, "reveal": revealNames, "pop": popVals,
		"speed": speedVals, "treaty": treatyVals, "yearSec": yearSec, "wonderYears": wonderYears, "relicYears": relicYears,
		"hillYears": hillYears, "ctrYears": ctrYears, "defendSec": defendSec, "mapCats": mapCats}
	var maps []wd
	for _, m := range mapTypes {
		d := mapDefOf(m.Key)
		maps = append(maps, wd{"key": m.Key, "name": d.Name, "cat": d.Cat, "desc": d.Desc, "naval": d.Naval, "nolink": d.NoLink,
			"island": d.Island, "nomad": d.Nomad, "real": d.Mask != nil, "legacy": d.Legacy})
	}
	out["maps"] = maps

	// campaigns
	var camps []wd
	for ci := range campData {
		c := &campData[ci]
		var ms []wd
		for mi := range c.Ms {
			m := buildMission(ci, mi)
			var objs []wd
			for _, o := range m.Obj {
				objs = append(objs, wd{"text": o.Text, "opt": o.Optional, "hidden": o.Hidden, "protect": o.Protect})
			}
			var allies, enemies, neutrals []string
			for _, f := range m.facs {
				switch f.Stance {
				case 1:
					allies = append(allies, f.Name)
				case 2:
					neutrals = append(neutrals, f.Name)
				default:
					enemies = append(enemies, f.Name)
				}
			}
			civName := ""
			if cv := GD.CivByKey[m.Civ]; cv != nil {
				civName = cv.Name
				civNames[cv.Name] = true
			}
			ms = append(ms, wd{"title": m.Title, "year": m.Year, "civ": m.Civ, "civName": civName, "brief": m.Brief, "guide": m.Guide,
				"map": m.Map, "size": m.Size, "age": m.StartAge, "obj": objs, "allies": allies, "enemies": enemies, "neutrals": neutrals})
		}
		civName := ""
		if cv := GD.CivByKey[c.Civ]; cv != nil {
			civName = cv.Name
		}
		camps = append(camps, wd{"cont": c.Cont, "name": c.Name, "civ": c.Civ, "civName": civName, "era": c.Era, "desc": c.Desc, "ms": ms})
	}
	out["campaigns"] = camps
	out["continents"] = continents

	// translations
	set := map[string]bool{}
	wdStrings(out, set)
	for _, s := range []string{"식량", "나무", "금", "석재", "쉬움", "보통", "어려움", "매우 어려움"} {
		set[s] = true
	}
	tr := wd{}
	trc := wd{}
	for _, l := range langs {
		if l.Code == "ko" {
			continue
		}
		setLang(l.Code)
		m := map[string]string{}
		for s := range set {
			if v := T(s); v != s {
				m[s] = v
			}
		}
		tr[l.Code] = m
		mc := map[string]string{}
		for s := range civNames {
			if v := TCiv(s); v != s {
				mc[s] = v
			}
		}
		trc[l.Code] = mc
	}
	setLang("ko")
	out["tr"] = tr
	out["trciv"] = trc
	b, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}
