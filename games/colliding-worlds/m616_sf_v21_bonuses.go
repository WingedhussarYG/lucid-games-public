package main

import (
	"fmt"
	"sort"
	"strings"
)

type v21Bonus struct {
	Target, Stat string
	Value        float64
}
type v21FactionBonus struct {
	Economy, Military []v21Bonus
	Team              v21Bonus
}

func vb(target, stat string, value float64) v21Bonus { return v21Bonus{target, stat, value} }
func vs(eco v21Bonus, team v21Bonus, military ...v21Bonus) v21FactionBonus {
	return v21FactionBonus{Economy: []v21Bonus{eco}, Military: military, Team: team}
}

var v21FactionBonuses = map[string]v21FactionBonus{
	"spacecorp":      vs(vb("worker", "cost", -.10), vb("trader", "spd", .10), vb("foot", "train", .20), vb("siege", "spd", .15)),
	"ironcohort":     vs(vb("all", "research", .10), vb("foot", "hp", .05), vb("foot", "hp", .15)),
	"exilefleet":     vs(vb("worker", "gather", .10), vb("vehicle", "atk", .05), vb("foot", "cost", -.15), vb("vehicle", "hp", .10), vb("melee", "atk", .10)),
	"eva":            vs(vb("trader", "spd", .20), vb("foot", "train", .05), vb("foot", "atk", .15), vb("foot", "train", .15)),
	"rebels":         vs(vb("all", "research", .15), vb("air", "los", 1), vb("air", "hp", .10)),
	"capasia":        vs(vb("food", "gather", .10), vb("medic", "work", .10), vb("vehicle", "hp", .15), vb("air", "train", .10)),
	"blightform":     vs(vb("food", "gather", .15), vb("melee", "spd", .05), vb("foot", "cost", -.20), vb("foot", "spd", .10), vb("building", "hp", .10)),
	"kabilafleet":    vs(vb("worker", "gather", .10), vb("melee", "hp", .05), vb("foot", "train", .20)),
	"kabilavanguard": vs(vb("worker", "train", .15), vb("army", "spd", .05), vb("army", "time", -.15), vb("melee", "spd", .10)),
	"kabilareap":     vs(vb("goldstone", "gather", .10), vb("air", "hp", .05), vb("air", "hp", .15), vb("hover", "spd", .10)),
	"guard":          vs(vb("building", "cost", -.10), vb("siege", "train", .05), vb("foot", "train", .15), vb("siege", "rng", 1)),
	"reconcorps":     vs(vb("all", "research", .20), vb("medic", "work", .10), vb("ship", "hp", .15), vb("medic", "work", .25)),
	"bronzex":        vs(vb("trader", "spd", .15), vb("army", "cost", -.03), vb("vehicle", "hp", .10)),
	"crownsquad":     vs(vb("age", "cost", -.10), vb("foot", "atk", .05), vb("foot", "atk", .10), vb("siege", "atk", .10)),
	"barbarians":     vs(vb("house", "cost", -.25), vb("melee", "train", .05), vb("melee", "sefoni", 1)),
	"cw_allies":      vs(vb("all", "research", .10), vb("air", "train", .05), vb("air", "hp", .15), vb("defense", "hp", .20), vb("vehicle", "spd", .10)),
	"kdaux":          vs(vb("gold", "gather", .10), vb("melee", "atk", .05), vb("foot", "sefoni", 1), vb("army", "train", .15)),
	"leonard":        vs(vb("building", "build", .10), vb("vehicle", "los", 1), vb("foot", "hp", .10), vb("siege", "rng", 1)),
	"eltha":          vs(vb("food", "gather", .10), vb("medic", "work", .10), vb("flame", "atk", .20), vb("medic", "work", .25)),
	"obsidianguild":  vs(vb("all", "lekuvuk", -.15), vb("trader", "cost", -.10), vb("army", "train", .10)),
	"hetebozan":      vs(vb("building", "build", .15), vb("foot", "spd", .05), vb("foot", "spd", .10), vb("caster", "train", .10)),
	"irkein":         vs(vb("worker", "time", -.15), vb("caster", "train", .05), vb("air", "hp", .10)),
	"velokia":        vs(vb("building", "cost", -.10), vb("vehicle", "hp", .05), vb("vehicle", "hp", .15), vb("flame", "atk", .20)),
	"remnant":        vs(vb("worker", "cost", -.10), vb("vehicle", "pa", 1), vb("defense", "hp", .20), vb("vehicle", "armor", 1), vb("air", "train", .10)),
	"gavin":          vs(vb("worker", "gather", .05), vb("medic", "cost", -.10), vb("caster", "cost", -.15), vb("air", "los", 2), vb("medic", "work", .25)),
	"marchleague":    vs(vb("worker", "time", -.10), vb("vehicle", "train", .05), vb("foot", "cost", -.10), vb("vehicle", "train", .10)),
	"pactguard":      vs(vb("all", "research", .15), vb("zavizus", "los", 1), vb("zavizus", "rng", 1), vb("vehicle", "train", .10)),
	"cw_soviets":     vs(vb("stone", "gather", .15), vb("vehicle", "cost", -.03), vb("vehicle", "hp", .15), vb("foot", "cost", -.10), vb("vehicle", "armor", 1)),
	"resistance":     vs(vb("worker", "repair", .25), vb("worker", "cost", -.05), vb("air", "hp", .15), vb("vehicle", "cost", -.10)),
	"columbia":       vs(vb("worker", "gather", .05), vb("vehicle", "hp", .05), vb("foot", "hp", .10), vb("vehicle", "hp", .10), vb("air", "spd", .10)),
	"iloin":          vs(vb("building", "build", .20), vb("worker", "hp", .10), vb("vehicle", "hp", .15)),
	"synod":          vs(vb("gold", "gather", .10), vb("hover", "spd", .05), vb("hover", "spd", .10), vb("foot", "cost", -.15), vb("hero", "hp", .15)),
	"hellhost":       vs(vb("gold", "gather", .10), vb("caster", "hp", .05), vb("foot", "ma", 1), vb("barracks", "train", .15)),
	"empire":         vs(vb("worker", "train", .10), vb("foot", "pa", 1), vb("vehicle", "hp", .15), vb("air", "train", .10), vb("foot", "rng", 1)),
	"amberhivers":    vs(vb("building", "build", .25), vb("worker", "carry", .10), vb("foot", "pa", 1)),
	"fallenhet":      vs(vb("worker", "gather", .10), vb("army", "los", 1), vb("melee", "sefoni", 1), vb("hover", "spd", .10)),
	"cw_panasia":     vs(vb("building", "build", .15), vb("vehicle", "spd", .05), vb("vehicle", "train", .10)),
	"yamin":          vs(vb("wood", "gather", .15), vb("worker", "carry", .10), vb("foot", "hp", .20)),
	"republic":       vs(vb("worker", "cost", -.10), vb("caster", "hp", .05), vb("foot", "train", .15), vb("caster", "hp", .10)),
	"krasia":         vs(vb("all", "research", .15), vb("hero", "los", 1), vb("hero", "atk", .10), vb("caster", "hp", .10)),
	"cw_vampires":    vs(vb("building", "build", .15), vb("caster", "los", 1), vb("foot", "hp", .10)),
	"automata":       vs(vb("worker", "repair", .20), vb("army", "pa", 1), vb("foot", "hp", .10), vb("foot", "spd", -.10)),
	"kakaruku":       vs(vb("food", "gather", .10), vb("melee", "spd", .05), vb("vehicle", "train", .20), vb("melee", "hp", .10)),
	"ibrebel":        vs(vb("gold", "gather", .10), vb("army", "spd", .05), vb("vehicle", "spd", .10), vb("foot", "cost", -.10), vb("siege", "rng", 1)),
	"sn_league":      vs(vb("building", "cost", -.10), vb("vehicle", "train", .05), vb("vehicle", "hp", .10), vb("votomat", "atk", .05)),
	"sn_rebels":      vs(vb("gold", "gather", .10), vb("hero", "hp", .05), vb("vehicle", "atk", .10), vb("hero", "train", .10)),
	"sn_council":     vs(vb("all", "research", .15), vb("vehicle", "spd", .05), vb("vehicle", "cost", -.10), vb("air", "hp", .10)),
	"fva_valentine":  vs(vb("building", "build", .15), vb("medic", "work", .10), vb("foot", "pa", 1), vb("vehicle", "hp", .10)),
	"fva_tribes":     vs(vb("food", "gather", .10), vb("melee", "hp", .05), vb("melee", "atk", .10), vb("foot", "hp", .10)),
	"fva_warlords":   vs(vb("worker", "cost", -.10), vb("foot", "train", .05), vb("foot", "hp", .10), vb("caster", "train", .10)),
	"fva_nightwood":  vs(vb("wood", "gather", .15), vb("zavizus", "los", 1), vb("zavizus", "atk", .10), vb("army", "spd", .05)),
	"fva_infernal":   vs(vb("gold", "gather", .15), vb("caster", "train", .05), vb("melee", "atk", .15), vb("caster", "hp", .10)),
}

func v22FactionBonusText(f *SFFaction) {
	spec, ok := v21FactionBonuses[f.Key]
	if !ok {
		return
	}
	f.Bonuses = nil
	for _, list := range [][]v21Bonus{spec.Economy, spec.Military} {
		for _, b := range list {
			f.Bonuses = append(f.Bonuses, b.Text())
		}
	}
	if f.Key == "kabilafleet" {
		f.Bonuses = append(f.Bonuses, "인구 건물이 필요하지 않음")
	}
}

var v21BonusTargetNames = map[string]string{
	"worker": "일꾼", "trader": "교역 유닛", "foot": "보병", "zavizus": "원거리 보병", "army": "군사 유닛", "votomat": "원거리 군사 유닛",
	"vehicle": "차량·보행기·포병", "air": "공중 유닛", "ship": "함선", "siege": "공성 유닛", "melee": "근접 군사 유닛", "medic": "치료 유닛",
	"caster": "마법·염동 사용자", "hero": "영웅", "hover": "호버 유닛", "flame": "화염 무기 유닛", "barracks": "병영 유닛",
	"all": "모든", "building": "건물", "defense": "대보병·대차량·대공 포탑", "house": "인구 건물", "age": "기술 레벨 상승",
	"food": "식량", "wood": "섬유", "gold": "에테르", "stone": "광석", "goldstone": "에테르·광석",
}

func (b v21Bonus) Text() string {
	name := v21BonusTargetNames[b.Target]
	stat := map[string]string{"cost": "생산 비용", "time": "생산 시간", "train": "생산 속도", "hp": "체력", "atk": "공격력", "sefoni": "공격력", "rng": "사거리", "los": "시야", "ma": "근접 방어", "pa": "원거리 방어", "armor": "근접·원거리 방어", "spd": "이동 속도", "gather": "채집 속도", "build": "건설 속도", "repair": "수리 속도", "research": "기술 연구 속도", "lekuvuk": "기술 연구 비용", "work": "치료량", "carry": "운반량"}[b.Stat]
	if b.Stat == "cost" && (b.Target == "building" || b.Target == "house" || b.Target == "age") {
		stat = "비용"
	}
	flat := b.Stat == "rng" || b.Stat == "los" || b.Stat == "ma" || b.Stat == "pa" || b.Stat == "armor" || b.Stat == "sefoni"
	if flat {
		return fmt.Sprintf("%s %s %+.0f", name, stat, b.Value)
	}
	return fmt.Sprintf("%s %s %+.0f%%", name, stat, b.Value*100)
}
func v21BonusSelector(target string) func(*UnitData) bool {
	return func(u *UnitData) bool {
		if u == nil {
			return false
		}
		su := sfUnitByID[u.ID]
		army := u.Atk > 0 && u.Cat != "villager" && u.Cat != "herdable"
		switch target {
		case "all":
			return true
		case "worker":
			return u.Cat == "villager"
		case "trader":
			return su != nil && su.Role == RTrader || u.Int == "h_trade_wagon" || u.Int == "h_merchant_sailer"
		case "foot":
			return selSFFoot(u)
		case "zavizus":
			return selSFFoot(u) && u.Rng > 1
		case "army":
			return army
		case "votomat":
			return army && u.Rng > 1
		case "vehicle":
			return u.Cat == "vehicle" || u.Cat == "siege" || su != nil && (su.Role == RLightVeh || su.Role == RTank || su.Role == RWalker || su.Role == RAssault || su.Role == RSuper || su.Role == RArtillery || su.Role == RMobileAA)
		case "air":
			return u.Fly || u.Cat == "air"
		case "ship":
			return u.Cat == "ship"
		case "siege":
			return u.Cat == "siege"
		case "melee":
			return army && u.Rng <= 1
		case "medic":
			return u.Cat == "medic" || u.Heal > 0
		case "caster":
			return u.Cat == "monk" || su != nil && (su.Role == RDuelist || su.Role == RCaster)
		case "hero":
			return su != nil && (su.Hero || su.Role == RHero || su.Role == RLeader)
		case "hover":
			return su != nil && su.Hover
		case "flame":
			return u.Proj == 10
		case "barracks":
			return su != nil && su.Bld == BBarracks
		}
		return false
	}
}
func (b v21Bonus) apply(p *Player) {
	e := &p.Eco
	sel := v21BonusSelector(b.Target)
	switch b.Stat {
	case "build":
		e.BuildSpeed += b.Value
		return
	case "repair":
		e.RepairSpeed += b.Value
		return
	case "research":
		if e.ResearchSpd <= 0 {
			e.ResearchSpd = 1
		}
		e.ResearchSpd *= 1 + b.Value
		return
	case "lekuvuk":
		if e.TechCost <= 0 {
			e.TechCost = 1
		}
		e.TechCost *= 1 + b.Value
		return
	case "gather":
		if b.Target == "worker" {
			p.mul(sel, "work", 1+b.Value)
			return
		}
		ids := map[string][]ResKind{"food": {RFood}, "wood": {RWood}, "gold": {RGold}, "stone": {RStone}, "goldstone": {RGold, RStone}}[b.Target]
		for _, i := range ids {
			e.Gather[i] *= 1 + b.Value
		}
		return
	case "cost":
		if b.Target == "age" {
			if e.AgeCost <= 0 {
				e.AgeCost = 1
			}
			e.AgeCost *= 1 + b.Value
			return
		}
		if b.Target == "building" || b.Target == "house" {
			if e.BldCost == nil {
				e.BldCost = map[BKind]float64{}
			}
			for k := BKind(0); k < NumBKinds; k++ {
				if b.Target == "house" && k != BHouse {
					continue
				}
				if e.BldCost[k] <= 0 {
					e.BldCost[k] = 1
				}
				e.BldCost[k] *= 1 + b.Value
			}
			return
		}
	case "hp":
		if b.Target == "building" {
			e.BldHP += b.Value
			return
		}
		if b.Target == "defense" {
			e.DefHP += b.Value
			return
		}
	case "armor":
		p.mod(sel, "ma", b.Value)
		p.mod(sel, "pa", b.Value)
		return
	case "train":
		p.mul(sel, "time", 1/(1+b.Value))
		return
	case "rng", "los", "ma", "pa":
		p.mod(sel, b.Stat, b.Value)
		return
	case "sefoni":
		p.mod(sel, "atk", b.Value)
		return
	}
	p.mul(sel, b.Stat, 1+b.Value)
}

func v21ParseFactionBonus(f *SFFaction, p *Player, line string) bool {
	if f == nil {
		return false
	}
	spec, ok := v21FactionBonuses[f.Key]
	if !ok {
		return false
	}
	for _, list := range [][]v21Bonus{spec.Economy, spec.Military} {
		for _, b := range list {
			if line == b.Text() {
				b.apply(p)
				return true
			}
		}
	}
	return false
}
func v21TeamText(f *SFFaction) string {
	if f == nil {
		return ""
	}
	s, ok := v21FactionBonuses[f.Key]
	if !ok {
		return ""
	}
	return s.Team.Text()
}

type v21TeamBonusState struct {
	Signature    string
	Start, Count int
}

func (g *Game) v21RefreshTeamBonuses() {
	for _, p := range g.P {
		donors := map[string]bool{}
		for _, q := range g.P {
			if q == nil || q.Civ == nil || q.Civ.SF == nil || q.Defeated {
				continue
			}
			if p.ID != q.ID && (!g.Allied(p.ID, q.ID) || !g.Allied(q.ID, p.ID)) {
				continue
			}
			if _, ok := v21FactionBonuses[q.Civ.SF.Key]; ok {
				donors[q.Civ.SF.Key] = true
			}
		}
		keys := make([]string, 0, len(donors))
		for key := range donors {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		sig := strings.Join(keys, "|")
		if p.v21Team != nil && p.v21Team.Signature == sig {
			continue
		}
		if old := p.v21Team; old != nil && old.Count > 0 {
			p.Mods = append(p.Mods[:old.Start], p.Mods[old.Start+old.Count:]...)
		}
		state := &v21TeamBonusState{Signature: sig, Start: len(p.Mods)}
		for _, key := range keys {
			v21FactionBonuses[key].Team.apply(p)
		}
		state.Count = len(p.Mods) - state.Start

		team := append([]Mod(nil), p.Mods[state.Start:]...)
		p.Mods = append(team, p.Mods[:state.Start]...)
		state.Start = 0
		p.v21Team = state
		g.refreshStats(p)
	}
}
