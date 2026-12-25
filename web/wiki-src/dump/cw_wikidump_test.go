package main

// Wiki data export for The Colliding Worlds. Not part of the game: wiki-src/gen.py
// copies the game source to a scratch folder, adds this file as zz_wikidump_test.go
// and runs `go test -run TestWikiDump`. It only reads game tables.

import (
	"encoding/json"
	"os"
	"sort"
	"testing"
)

type wd = map[string]any

func wdCost(c Cost) []float64 { return []float64{c.F, c.W, c.G, c.S} }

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

func TestWikiDump(t *testing.T) {
	path := os.Getenv("WIKI_DUMP")
	if path == "" {
		t.Skip("set WIKI_DUMP")
	}
	loadGameData()
	out := wd{"title": gameTitle, "ages": sfAgeNames, "help": helpLines, "res": resNames[:], "menuUnits": len(sfUnitByID)}
	if b, err := os.ReadFile("VERSION"); err == nil {
		out["version"] = string(b)
	}
	var extra []string
	if p := os.Getenv("WIKI_EXTRA"); p != "" {
		if b, err := os.ReadFile(p); err == nil {
			json.Unmarshal(b, &extra)
		}
	}
	out["extra"] = extra

	bldInfo := func(f *SFFaction, k BKind) wd {
		e := wd{"k": int(k), "name": sfBldName(f, k), "desc": sfBldDesc(f, k), "age": bdefs[k].Age}
		if b := GD.Blds[sfBldData(k)]; b != nil {
			e["base"] = b.Name
			e["cost"] = wdCost(b.Cost)
			e["hp"] = b.HP
			e["atk"] = b.Atk
			e["rng"] = b.Rng
			e["time"] = b.Time
		}
		return e
	}
	var facs []wd
	for _, c := range sfCivs() {
		f := c.SF
		family := "sf"
		if v22FantasyFaction(f) {
			family = "fantasy"
		}
		if f.Key == "hellhost" {
			family = "both"
		}
		var units []wd
		for _, su := range f.Units {
			u := su.U
			if u == nil {
				continue
			}
			var abs []wd
			for _, a := range su.Abilities {
				abs = append(abs, wd{"name": a.Name, "desc": abDesc(a), "passive": a.Passive, "energy": a.Energy, "cool": a.Cool})
			}
			bn := ""
			if su.Bld >= 0 && su.Bld < NumBKinds {
				bn = sfBldName(f, su.Bld)
			}
			units = append(units, wd{"id": u.ID, "name": u.Name, "desc": u.Desc, "role": int(su.Role), "cat": u.Cat, "bld": int(su.Bld), "bldName": bn,
				"age": su.Age, "hero": su.Hero || su.Role == RHero, "fly": u.Fly, "aa": u.AA, "cost": wdCost(u.Cost), "time": u.Time, "hp": u.HP, "atk": u.Atk,
				"ma": u.MA, "pa": u.PA, "rng": u.Rng, "reload": u.Reload, "spd": u.Spd, "los": u.LOS, "blast": u.Blast, "heal": u.Heal, "garrison": u.Garrison,
				"relics": su.NeedRelics, "abs": abs})
		}
		var lines []wd
		for _, l := range LinesFor(c) {
			var ids []int
			for _, tr := range l.Tiers {
				ids = append(ids, tr[0])
			}
			lines = append(lines, wd{"key": l.Key, "bld": int(l.Bld), "ids": ids, "ages": l.Ages, "hero": l.Hero})
		}
		var blds []wd
		for k := BKind(0); k < NumBKinds; k++ {
			if c.HasBuilding(bdefs[k].DataID) && GD.Blds[bdefs[k].DataID] != nil {
				blds = append(blds, bldInfo(f, k))
			}
		}
		var techs []wd
		for _, td := range f.Techs {
			bn := ""
			if td.Bld >= 0 && td.Bld < NumBKinds {
				bn = sfBldName(f, td.Bld)
			}
			techs = append(techs, wd{"id": td.ID, "name": td.Name, "desc": td.Desc, "cost": wdCost(td.Cost), "time": td.Time, "age": td.Age, "req": td.Req, "bldName": bn})
		}
		var supers []wd
		for _, s := range f.Supers {
			bn := ""
			if s.Bld >= 0 && s.Bld < NumBKinds {
				bn = sfBldName(f, s.Bld)
			}
			supers = append(supers, wd{"name": s.Name, "desc": s.Desc, "cost": wdCost(s.Cost), "cool": s.Cool, "age": s.Age, "bldName": bn, "dmg": s.Dmg, "radius": s.Radius})
		}
		// tier-up requirements, as the game checks them (AgeReady, sfAgeReq, sfAgeUpDesc):
		// the faction's required research, each with the building that researches it, and
		// "2 of these buildings" (or a castle for the last level).
		var ageReq []wd
		for lv := 1; lv <= 3; lv++ {
			p := &Player{Civ: c, Age: lv - 1}
			var rs []wd
			for _, id := range f.AgeReq[lv] {
				rs = append(rs, wd{"id": id, "name": techNameFor(p, id), "bld": sfTechBldName(p, id)})
			}
			var need []string
			for _, k := range ageNeedKinds(p) {
				if c.HasBuilding(sfBldData(k)) {
					need = append(need, sfBldName(f, k))
				}
			}
			castle := ""
			if lv == 3 && c.HasBuilding(sfBldData(BCastle)) {
				castle = sfBldName(f, BCastle)
			}
			ageReq = append(ageReq, wd{"age": lv, "techs": rs, "need": need, "castle": castle})
		}
		facs = append(facs, wd{"key": f.Key, "name": f.Name, "nameEn": f.NameEn, "group": sfGroupName(f), "family": family,
			"desc": f.Desc, "origin": f.Origin, "bonuses": c.Bonuses, "team": c.Team, "wonder": c.Wonder.Name, "units": units, "lines": lines,
			"blds": blds, "techs": techs, "supers": supers, "ageReq": ageReq})
	}
	out["factions"] = facs
	var groups []string
	for _, g := range sfNovelGroups {
		groups = append(groups, g.Name)
	}
	out["groups"] = groups

	// shared technologies
	var shared []wd
	for _, d := range sfTechDefs {
		td := GD.Techs[d.ID]
		if td == nil {
			continue
		}
		bn := ""
		if d.Bld >= 0 && d.Bld < NumBKinds {
			bn = d.Bld.Name()
		}
		shared = append(shared, wd{"id": d.ID, "name": techName(d.ID), "desc": td.Desc, "cost": wdCost(td.Cost), "time": td.Time, "age": d.Age, "req": d.Req, "bldName": bn})
	}
	sort.Slice(shared, func(i, j int) bool { return shared[i]["id"].(int) < shared[j]["id"].(int) })
	out["sharedTechs"] = shared
	ageUp := []wd{}
	for _, id := range ageTechs {
		if td := GD.Techs[id]; td != nil {
			ageUp = append(ageUp, wd{"name": td.Name, "cost": wdCost(td.Cost), "time": td.Time})
		}
	}
	out["ageUp"] = ageUp

	var modes []wd
	for _, m := range gameModes {
		modes = append(modes, wd{"key": m.Key, "name": m.Name, "desc": m.Desc})
	}
	out["modes"] = modes
	var sizes []wd
	for _, s := range mapSizes {
		sizes = append(sizes, wd{"n": s.N, "name": s.Name})
	}
	out["setup"] = wd{"sizes": sizes, "diff": diffNames, "res": resNamesSet, "startRes": startRes, "reveal": revealNames, "pop": popVals,
		"speed": speedVals, "treaty": treatyVals, "yearSec": yearSec, "wonderYears": wonderYears, "relicYears": relicYears,
		"hillYears": hillYears, "ctrYears": ctrYears, "defendSec": defendSec, "mapCats": mapCats}
	var maps []wd
	for _, m := range mapTypes {
		d := mapDefOf(m.Key)
		maps = append(maps, wd{"key": m.Key, "name": d.Name, "cat": d.Cat, "desc": d.Desc, "naval": d.Naval, "nolink": d.NoLink,
			"island": d.Island, "nomad": d.Nomad, "real": d.Mask != nil})
	}
	out["maps"] = maps
	out["bk"] = wd{"tc": int(BTownCenter), "house": int(BHouse), "lumber": int(BLumber), "mining": int(BMining), "mill": int(BMill), "farm": int(BFarm), "dock": int(BDock), "barracks": int(BBarracks), "archery": int(BArchery), "stable": int(BStable), "monastery": int(BMonastery), "siege": int(BSiege), "castle": int(BCastle), "tower": int(BTower), "wonder": int(BWonder), "airbase": int(BAirbase), "defair": int(BDefAir)}
	if u := GD.Units[125]; u != nil {
		out["brUnit"] = u.Name
	}
	if u := GD.Units[kingUnitID]; u != nil {
		out["kingName"] = u.Name
	}
	var planets []wd
	for _, p := range sfPlanets {
		planets = append(planets, wd{"key": p.Key, "name": p.Name, "cat": p.Cat, "desc": p.Desc})
	}
	out["planets"] = planets

	var roles []wd
	for r := Role(0); r < NumRoles; r++ {
		t := roleTmpls[r]
		roles = append(roles, wd{"role": int(r), "cat": t.cat, "hp": t.hp, "atk": t.atk, "ma": t.ma, "pa": t.pa, "rng": t.rng, "reload": t.rel, "spd": t.spd,
			"desc": publicRoleDescs[r], "los": t.los, "cost": wdCost(t.cost), "time": t.time, "aa": t.aa, "fly": t.fly, "garrison": t.garrison, "heal": t.heal})
	}
	out["roles"] = roles
	// campaign city management
	var cb []wd
	for _, d := range colonyBuildDefs {
		cb = append(cb, wd{"kind": d.Kind, "name": d.Name, "desc": d.Desc, "cost": d.Cost, "upkeep": d.Upkeep, "unlock": d.Unlock})
	}
	var fcb []wd
	if cs := v22FamilyCivs(v22Fantasy); len(cs) > 0 {
		for k := 0; k < cbCount; k++ {
			d := fantasyCityBuildDef(cs[0], k)
			fcb = append(fcb, wd{"kind": d.Kind, "name": d.Name, "desc": d.Desc, "cost": d.Cost, "upkeep": d.Upkeep, "unlock": d.Unlock})
		}
	}
	var ob []wd
	for _, d := range colonyOrbitDefs {
		ob = append(ob, wd{"name": d.Name, "desc": d.Desc, "cost": d.Cost, "upkeep": d.Upkeep, "tech": d.Tech})
	}
	out["colony"] = wd{"build": cb, "fantasyBuild": fcb, "orbit": ob, "policies": colonyPolicyNames, "research": colonyResearchNames,
		"continentKinds": continentKinds, "continentSizes": continentSizes, "regionNames": len(gxRegionNames), "planetNames": len(gxPlanetNames),
		"sfCount": len(v22FamilyCivs(v22Science)), "fantasyCount": len(v22FamilyCivs(v22Fantasy))}

	set := map[string]bool{}
	wdStrings(out, set)
	trs := wd{}
	for _, l := range langs {
		if l.Code == "ko" {
			continue
		}
		setLang(l.Code)
		m := map[string]string{}
		for s := range set {
			if v := tr(s); v != s {
				m[s] = v
			}
		}
		trs[l.Code] = m
	}
	setLang("ko")
	out["tr"] = trs
	b, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}
