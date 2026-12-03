package main

import (
	_ "embed"
	"encoding/json"
)

//go:embed assets/ancient_research52.json
var ancientResearchJSON52 []byte

type ancResearchRecord52 struct {
	Original, ID, Age, Req   int
	Name, English, Bld, Desc string
	Cost                     Cost
	Time                     float64
	Civs                     map[string]int
}

var ancResearch52 []ancResearchRecord52

func init() {
	if err := json.Unmarshal(ancientResearchJSON52, &ancResearch52); err != nil {
		panic(err)
	}
}
func ancientDefinitions52() []TechDef {
	var out []TechDef
	for _, d := range ancResearch52 {
		id := d.Original
		out = append(out, TechDef{ID: d.ID, Bld: ancResearchBuilding52(d.Bld), Age: d.Age, Req: d.Req, Apply: func(g *Game, p *Player) { applyAncResearch52(g, p, id) }})
	}
	return out
}
func ancResearchBuilding52(s string) BKind {
	switch s {
	case "BMill":
		return BMill
	case "BMonastery":
		return BMonastery
	case "BMarket":
		return BMarket
	case "BBlacksmith":
		return BBlacksmith
	default:
		return BUniversity
	}
}
func addAncientResearch52() {
	for _, d := range ancResearch52 {
		GD.Techs[d.ID] = &TechData{ID: d.ID, Name: d.Name, Int: d.English, Cost: d.Cost, Time: d.Time, Desc: d.Desc}
	}
	for _, c := range GD.Civs {
		if c.Ancient == AncientOnly {
			setAncientResearch52(c)
		}
	}
}
func setAncientResearch52(c *CivData) {
	key := ancResearchKey60(c.Key)
	if key == "AncPersians" {
		key = "eranshahr"
	}
	known := false
	for _, d := range ancResearch52 {
		if _, ok := d.Civs[key]; ok {
			known = true
			break
		}
	}
	if !known {
		return
	}
	c.techSet = map[int]bool{}
	for _, d := range ancResearch52 {
		if _, ok := d.Civs[key]; ok {
			c.techSet[d.ID] = true
		}
	}
	for _, id := range ancResearchExtra60[c.Key] {
		c.techSet[id] = true
	}
	for _, t := range c.UT { // 고유 기술은 고대 연구 목록으로 바꿔도 남긴다
		c.techSet[t.ID] = true
	}
	c.Techs = nil
	for id := range c.techSet {
		c.Techs = append(c.Techs, id)
	}
}

func ancT(p *Player, id int) bool { return p != nil && p.Techs[96000+id] }
func applyAncResearch52(g *Game, p *Player, id int) {
	switch id {
	case 21:
		p.mod(selMonk, "hp", 20)
	case 23:
		p.mod(selVil, "hp", 40)
		p.mod(selVil, "atk", 7)
		p.mul(selVil, "spd", 1.3)
	case 24:
		p.mul(selMonk, "spd", 1.4)
	case 28:
		p.mul(selVil, "spd", 1.6)
	case 30, 108:
		p.Eco.Gather[RGold] *= 1.15
	case 31:
		p.Eco.FarmFood += 100
	case 80:
		p.Eco.FarmFood += 125
	case 81:
		p.Eco.FarmFood += 75
	case 32, 107, 110:
		p.Eco.Gather[RWood] *= 1.2
		p.mod(selOr(selArcher, selInt("A_lookout_boat", "A_war_oarboat", "A_three_bank_oarship")), "rng", 1)
	case 34:
		p.mul(func(u *UnitData) bool {
			return selMounted(u) && !siamElephant(u) && u.Int != "A_elephant_back_shooter" && u.Int != "A_elephant_back_shooter_v"
		}, "hp", 1.15)
	case 35:
		p.mod(selOr(selSiege, selInt("A_stone_engine_three_banker", "A_colossus_stone_ship")), "rng", 2)
	case 37:
		p.mod(func(u *UnitData) bool {
			return u.Rng > 1 || u.Int == "A_flame_oarboat" || u.Int == "A_armoured_flame_oarboat"
		}, "atk", 1)
	case 40, 43, 48:
		p.mod(selInf, "ma", 2)
	case 41, 44, 49:
		p.mod(selArcher, "ma", 2)
	case 42, 45, 50:
		p.mod(selCav, "ma", 2)
	case 46, 51:
		p.mod(func(u *UnitData) bool { return u.Rng <= 1 && u.Cat != "villager" && u.Cat != "monk" }, "atk", 2)
	case 52:
		p.mod(func(u *UnitData) bool { return u.Rng <= 1 && u.Cat != "villager" && u.Cat != "monk" }, "atk", 3)
	case 47, 117, 122:
		p.mod(selInf, "pa", 1)
	case 109, 111:
		p.Eco.Gather[RStone] *= 1.15
		p.mod(selInt("A_sling_thrower", "A_sling_thrower_v"), "atk", 1)
		p.mod(selInt("A_sling_thrower", "A_sling_thrower_v"), "rng", 1)
		if id == 111 {
			p.mod(selVil, "vs17", 15)
			p.mod(selVil, "vs22", 15)
		}
	case 112:
		p.Eco.BuildSpeed *= 1 / .67
		p.Eco.BldHP += .2
	case 113:
		p.mul(selInt("A_bronze_shield_spearman", "A_close_order_spearman", "A_guard_close_order_spearman", "A_spartan_shield_spearman", "A_spartan_shield_spearman_v"), "spd", 1.25)
	case 129:
		for _, b := range []BKind{BBarracks, BArchery, BStable, BSiege, BCastle} {
			p.Eco.TrainSpeed[b] *= 1.25
		}
	}
}
func ancientCarry52(p *Player, e *Ent) float64 {
	if e.IsVillager() && ancT(p, 23) {
		return 2
	}
	n := e.St.Carry + p.Eco.CarryBonus + p.teamEco58.CarryBonus
	if !e.IsVillager() {
		return n
	}
	switch e.CarryK {
	case RWood:
		for _, i := range []int{107, 32, 110} {
			if ancT(p, i) {
				n += 2
			}
		}
	case RGold:
		for _, i := range []int{108, 30} {
			if ancT(p, i) {
				n += 3
			}
		}
	case RStone:
		for _, i := range []int{109, 111} {
			if ancT(p, i) {
				n += 3
			}
		}
	}
	return n
}
func ancientUnitReady52(p *Player, id int) bool {
	if !p.Civ.HasTech(96028) {
		return true
	}
	switch id {
	case aChariot, aScythe, aChariotArcher, 128:
		return ancT(p, 28)
	}
	return true
}
func ancientBuildingStats52(p *Player, k BKind, s *Stats) {
	if !p.Civ.HasTech(96028) {
		return
	}
	if ancT(p, 128) {
		s.LOS += 3
	}
	if k == BWall || k == BGate {
		s.HP, s.MA, s.PA = 200, 0, 3
		if ancT(p, 13) {
			s.HP, s.PA = 300, 4
		}
		if ancT(p, 14) {
			s.HP, s.PA = 400, 5
		}
		s.Armors[4], s.Armors[3] = s.MA, s.PA
	}
	if k == BTower {
		s.HP, s.Atk, s.PA, s.Rng, s.Reload = 125, 5, 3, 6, 1.5
		if ancT(p, 12) {
			s.HP, s.Atk, s.PA, s.Rng = 185, 6, 4, 7
		}
		if ancT(p, 15) {
			s.HP, s.Atk, s.PA, s.Rng = 240, 8, 5, 8
		}
		if ancT(p, 2) {
			s.Atk = 18
		}
		s.MA, s.MinR = 0, 0
		s.Attacks[3], s.Armors[4], s.Armors[3] = s.Atk, s.MA, s.PA
		if ancT(p, 37) {
			s.Atk++
			s.Attacks[3]++
		}
	}
}

// 5.1 saves used medieval IDs with ancient display names. Migrate those
// identities once so the same research cannot be bought a second time.
func migrateResearchID52(p *Player, id int) int {
	if id == 9411 {
		return techDomestic
	}
	if id == 9412 {
		return techPastoralism
	}
	if p == nil || !p.Civ.HasTech(96028) {
		return id
	}
	m := map[int]int{213: 28, 202: 107, 203: 32, 221: 110, 55: 108, 182: 30, 278: 109, 279: 111,
		14: 81, 13: 31, 12: 80, 67: 46, 68: 51, 75: 52, 74: 40, 76: 43, 77: 48, 81: 42, 82: 45, 80: 50,
		211: 41, 212: 44, 219: 49, 93: 106, 51: 112, 140: 15, 63: 2, 54: 35, 194: 14,
		231: 22, 252: 21, 230: 19, 316: 24, 45: 18, 439: 20, 233: 119}
	if v, ok := m[id]; ok {
		return 96000 + v
	}
	return id
}
func migrateResearch52(p *Player, in map[int]bool) map[int]bool {
	out := map[int]bool{}
	for id, on := range in {
		if on {
			out[migrateResearchID52(p, id)] = true
		}
	}
	// Upgraded walls/towers imply their prerequisites even in older saves.
	for _, chain := range [][]int{{96002, 96015, 96012, 96016}, {96014, 96013, 96011}} {
		seen := false
		for _, id := range chain {
			seen = seen || out[id]
			if seen {
				out[id] = true
			}
		}
	}
	return out
}
func isAncBarracks52(u *UnitData) bool {
	return u != nil && (u.ID == aClub || u.ID == aAxe || u.ID == aShortSword || u.ID == aLongSword || u.ID == aLegion)
}
