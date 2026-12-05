package main

// mod-template.json (written at build time by packaging/web_module.py, like World of Realms): the stock ids a user
// mod refers to, with their public names and numbers. The launcher's "Export mod template" copies it next to an
// empty mod. See docs/MODDING.md section 6.

import (
	"encoding/json"
	"os"
	"sort"
)

type modTemplateNames struct {
	Name  string            `json:"name"`
	Names map[string]string `json:"names,omitempty"`
}

// modTemplateTranslate: each Korean name in every other UI language (one language table loaded at a time)
func modTemplateTranslate(kos []string) map[string]map[string]string {
	out := map[string]map[string]string{}
	old := curLang
	defer setLang(old)
	for _, l := range langs[1:] {
		setLang(l.Code)
		if curLang != l.Code {
			continue
		}
		for _, ko := range kos {
			if v := tr(ko); v != ko && v != "" {
				if out[ko] == nil {
					out[ko] = map[string]string{}
				}
				out[ko][l.Code] = v
			}
		}
	}
	return out
}

func modTemplate() map[string]any {
	type faction struct {
		ID    string `json:"id"`
		Short string `json:"short"`
		modTemplateNames
		Family    string              `json:"family"`
		Units     []string            `json:"units"`
		Buildings []string            `json:"buildings"`
		Lines     map[string][]string `json:"produces"`
		BldNames  map[string]string   `json:"buildingNames"`
	}
	type unit struct {
		ID  string `json:"id"`
		Num int    `json:"num"`
		modTemplateNames
		Faction  string             `json:"faction"`
		Category string             `json:"category"`
		Stats    map[string]float64 `json:"stats"`
		Cost     map[string]float64 `json:"cost"`
		Abil     []string           `json:"abilities,omitempty"`
	}
	type building struct {
		ID string `json:"id"`
		modTemplateNames
		Stats map[string]float64 `json:"stats"`
		Cost  map[string]float64 `json:"cost"`
	}
	type ability struct {
		ID  string `json:"id"`
		Key string `json:"key"`
		modTemplateNames
		Params map[string]float64 `json:"params"`
		Units  []string           `json:"units"`
	}
	cost := func(c Cost) map[string]float64 {
		m := map[string]float64{}
		for k, v := range map[string]float64{"food": c.F, "wood": c.W, "gold": c.G, "stone": c.S} {
			if v != 0 {
				m[k] = v
			}
		}
		return m
	}
	keys := stockUnitKeys()
	keyOf := map[int]string{}
	for k, id := range keys {
		keyOf[id] = k
	}
	abilOf := map[int][]string{}
	for _, s := range stockAbilities() {
		for _, id := range s.Carriers {
			abilOf[id] = append(abilOf[id], s.ID)
		}
	}
	var kos []string
	ids := make([]int, 0, len(keyOf))
	for id := range keyOf {
		ids = append(ids, id)
		kos = append(kos, GD.Units[id].Name)
	}
	sort.Ints(ids)
	civs := stockFactionCivs()
	for _, c := range civs {
		kos = append(kos, c.Name)
		for k := BKind(0); k < NumBKinds; k++ {
			kos = append(kos, sfBldName(c.SF, k))
		}
	}
	bname := func(k BKind) string {
		if n, ok := sfBldNames[k]; ok {
			return n
		}
		return k.Name()
	}
	for k := BKind(0); k < NumBKinds; k++ {
		kos = append(kos, bname(k))
	}
	for _, s := range stockAbilities() {
		kos = append(kos, s.A.Name)
	}
	names := modTemplateTranslate(kos)
	nm := func(ko string) modTemplateNames { return modTemplateNames{Name: ko, Names: names[ko]} }

	var units []unit
	for _, id := range ids {
		u := GD.Units[id]
		x := unit{ID: keyOf[id], Num: id, modTemplateNames: nm(u.Name), Category: u.Cat, Cost: cost(u.Cost), Abil: abilOf[id],
			Stats: map[string]float64{"hp": u.HP, "attack": u.Atk, "armor": u.MA, "pierceArmor": u.PA, "speed": u.Spd, "range": u.Rng, "sight": u.LOS, "buildTime": u.Time, "attackSpeed": u.Reload, "population": 1}}
		if f := sfByKey[u.FacKey]; f != nil && f.civ != nil {
			x.Faction = f.civ.Key
		}
		units = append(units, x)
	}
	var factions []faction
	for _, c := range civs {
		fam := v22Science
		if v22FantasyFaction(c.SF) {
			fam = v22Fantasy
		}
		f := faction{ID: c.Key, Short: c.SF.Key, modTemplateNames: nm(c.Name), Family: fam, Lines: map[string][]string{}, BldNames: map[string]string{}}
		seen := map[string]bool{}
		for _, l := range LinesFor(c) {
			for _, t := range l.Tiers {
				if k := keyOf[t[0]]; k != "" && !seen[k] {
					seen[k] = true
					f.Units = append(f.Units, k)
					if l.Bld >= 0 && l.Bld < NumBKinds {
						b := modBuildingIDs[l.Bld]
						f.Lines[b] = append(f.Lines[b], k)
					}
				}
			}
		}
		for k := BKind(0); k < NumBKinds; k++ {
			if sfBldOK(c.SF, k) {
				f.Buildings = append(f.Buildings, modBuildingIDs[k])
				f.BldNames[modBuildingIDs[k]] = sfBldName(c.SF, k)
			}
		}
		factions = append(factions, f)
	}
	var blds []building
	for k := BKind(0); k < NumBKinds; k++ {
		d := k.Data()
		if d == nil {
			continue
		}
		blds = append(blds, building{ID: modBuildingIDs[k], modTemplateNames: nm(bname(k)), Cost: cost(d.Cost),
			Stats: map[string]float64{"hp": d.HP, "armor": d.MA, "pierceArmor": d.PA, "buildTime": d.Time, "sight": d.LOS, "population": float64(bdefs[k].Pop)}})
	}
	var abil []ability
	for _, s := range stockAbilities() {
		a := ability{ID: s.ID, Key: s.A.Key, modTemplateNames: nm(s.A.Name), Params: map[string]float64{}}
		p := abParamsOf(s.A)
		for k, v := range map[string]float64{"cooldown": p.Cooldown, "range": p.Range, "damage": p.Damage, "radius": p.Radius, "duration": p.Duration, "cost": p.Cost} {
			if v != 0 {
				a.Params[k] = v
			}
		}
		for _, id := range s.Carriers {
			if k := keyOf[id]; k != "" {
				a.Units = append(a.Units, k)
			}
		}
		abil = append(abil, a)
	}
	return map[string]any{
		"fields": map[string]any{
			"factions":  []string{"name", "names", "basedOn", "emblem", "units", "buildings", "description"},
			"units":     []string{"name", "names", "faction", "basedOn", "stats.hp", "stats.attack", "stats.armor", "stats.pierceArmor", "stats.speed", "stats.range", "stats.sight", "stats.buildTime", "stats.population", "stats.attackSpeed", "stats.cost", "abilities", "sprite", "portrait", "description"},
			"buildings": []string{"name", "names", "faction", "basedOn", "stats.hp", "stats.armor", "stats.pierceArmor", "stats.buildTime", "stats.sight", "stats.population", "stats.cost", "produces", "description"},
			"abilities": []string{"name", "names", "basedOn", "params.cooldown", "params.range", "params.damage", "params.radius", "params.duration", "params.cost", "icon", "description"},
		},
		"factions": factions, "units": units, "buildings": blds, "abilities": abil,
	}
}

func writeModTemplate(path string) error {
	b, err := json.Marshal(modTemplate())
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
