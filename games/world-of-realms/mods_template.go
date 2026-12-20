package main

// mod-template.json (written at build time by packaging/web_module.py, like the sports games' portable/mod-template.mjs):
// the stock ids a user mod refers to, with their public names and numbers. The launcher's "Export mod template"
// copies it next to an empty mod. See docs/MODDING.md section 6.

import (
	"encoding/json"
	"os"
	"sort"
)

type modTemplateNames struct {
	Name  string            `json:"name"`
	Names map[string]string `json:"names,omitempty"`
}

// modTemplateLangs: each UI language's table, loaded once (setLang reads the gzip file every time).
var modTemplateLangs map[string]modTemplateLang

type modTemplateLang struct {
	tr   map[string]string
	memo map[string]trRes
}

func modTemplateName(ko string, civ bool) modTemplateNames {
	out := modTemplateNames{Name: ko, Names: map[string]string{}}
	oldLang, oldMap, oldMemo := curLang, trMap, trPatMemo
	defer func() { curLang, trMap, trPatMemo = oldLang, oldMap, oldMemo }()
	if modTemplateLangs == nil {
		modTemplateLangs = map[string]modTemplateLang{}
		for _, l := range langs[1:] {
			setLang(l.Code)
			modTemplateLangs[l.Code] = modTemplateLang{trMap, map[string]trRes{}}
		}
	}
	for _, l := range langs[1:] {
		x := modTemplateLangs[l.Code]
		curLang, trMap, trPatMemo = l.Code, x.tr, x.memo
		v := T(ko)
		if civ {
			v = TCiv(ko)
		}
		if v != ko {
			out.Names[l.Code] = v
		}
	}
	return out
}

func modTemplate() map[string]any {
	type faction struct {
		ID string `json:"id"`
		modTemplateNames
		Units     []string `json:"units"`
		Buildings []string `json:"buildings"`
	}
	type unit struct {
		ID  string `json:"id"`
		Num int    `json:"num"`
		modTemplateNames
		Category string             `json:"category"`
		Stats    map[string]float64 `json:"stats"`
		Cost     map[string]float64 `json:"cost"`
		Abil     []string           `json:"abilities,omitempty"`
	}
	type building struct {
		ID string `json:"id"`
		modTemplateNames
		Stats    map[string]float64 `json:"stats"`
		Cost     map[string]float64 `json:"cost"`
		Produces []string           `json:"produces"`
	}
	type ability struct {
		ID string `json:"id"`
		modTemplateNames
		Description string             `json:"description"`
		Params      map[string]float64 `json:"params"`
		Units       []string           `json:"units"`
	}
	count := map[string]int{}
	for _, u := range GD.Units {
		count[lowerInt(u)]++
	}
	key := func(id int) string { return stockUnitKey(GD.Units[id], count) }
	cost := func(c Cost) map[string]float64 {
		m := map[string]float64{}
		for k, v := range map[string]float64{"food": c.F, "wood": c.W, "gold": c.G, "stone": c.S} {
			if v != 0 {
				m[k] = v
			}
		}
		return m
	}
	var units []unit
	ids := make([]int, 0, len(GD.Units))
	for id := range GD.Units {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		u := GD.Units[id]
		x := unit{ID: key(id), Num: id, modTemplateNames: modTemplateName(u.Name, false), Category: u.Cat, Cost: cost(u.Cost),
			Stats: map[string]float64{"hp": u.HP, "attack": u.Atk, "armor": u.MA, "pierceArmor": u.PA, "speed": u.Spd, "range": u.Rng, "sight": u.LOS, "buildTime": u.Time, "attackSpeed": u.Reload, "population": 1}}
		for _, s := range stockAbilities {
			if inInts(s.Carriers, id) {
				x.Abil = append(x.Abil, s.ID)
			}
		}
		units = append(units, x)
	}
	produces := map[BKind][]string{}
	var factions []faction
	for _, stock := range GD.Civs {
		c := playerCiv(stock, false, stock.Ancient == AncientOnly)
		f := faction{ID: c.Key, modTemplateNames: modTemplateName(c.Name, true)}
		for _, l := range LinesFor(c) {
			for _, t := range l.Tiers {
				f.Units = append(f.Units, key(t[0]))
			}
		}
		for k := BKind(0); k < NumBKinds; k++ {
			if c.HasBuilding(bdefs[k].DataID) || civVariant(c, k) != 0 {
				f.Buildings = append(f.Buildings, modBuildingIDs[k])
			}
		}
		factions = append(factions, f)
	}
	for _, l := range LinesFor(GD.CivByKey["england"]) {
		produces[l.Bld] = append(produces[l.Bld], key(l.Tiers[0][0]))
	}
	var blds []building
	for k := BKind(0); k < NumBKinds; k++ {
		d := k.Data()
		if d == nil {
			continue
		}
		blds = append(blds, building{ID: modBuildingIDs[k], modTemplateNames: modTemplateName(k.Name(), false), Cost: cost(d.Cost), Produces: produces[k],
			Stats: map[string]float64{"hp": d.HP, "armor": d.MA, "pierceArmor": d.PA, "buildTime": d.Time, "sight": d.LOS, "population": float64(bdefs[k].Pop)}})
	}
	var abil []ability
	for _, s := range stockAbilities {
		a := ability{ID: s.ID, modTemplateNames: modTemplateName(s.Name, false), Description: s.Desc, Params: map[string]float64{}}
		p := map[string]float64{"cooldown": s.P.Cooldown, "range": s.P.Range, "damage": s.P.Damage, "radius": s.P.Radius, "duration": s.P.Duration, "cost": s.P.Cost}
		for _, k := range s.Params {
			a.Params[k] = p[k]
		}
		for _, id := range s.Carriers {
			if GD.Units[id] != nil {
				a.Units = append(a.Units, key(id))
			}
		}
		abil = append(abil, a)
	}
	return map[string]any{
		"fields": map[string]any{
			"factions":  []string{"name", "names", "basedOn", "emblem", "units", "buildings", "description"},
			"units":     []string{"name", "names", "faction", "basedOn", "stats.hp", "stats.attack", "stats.armor", "stats.pierceArmor", "stats.speed", "stats.range", "stats.sight", "stats.buildTime", "stats.population", "stats.attackSpeed", "stats.cost", "abilities", "sprite", "portrait", "description"},
			"buildings": []string{"name", "names", "faction", "basedOn", "stats.hp", "stats.armor", "stats.pierceArmor", "stats.buildTime", "stats.sight", "stats.population", "stats.cost", "produces", "description"},
			"abilities": []string{"name", "names", "basedOn", "params", "icon"},
		},
		"factions": factions, "units": units, "buildings": blds, "abilities": abil,
	}
}

func lowerInt(u *UnitData) string { return stockUnitKey(u, map[string]int{}) }

func writeModTemplate(path string) error {
	b, err := json.Marshal(modTemplate())
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
