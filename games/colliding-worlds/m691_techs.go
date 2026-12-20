package main

import (
	"fmt"
	"strings"
)

type Line struct {
	Key   string
	Bld   BKind
	Tiers [][]int
	Ages  []int
	Hero  bool
}

var genericLines = []Line{
	{Key: "villager", Bld: BTownCenter, Tiers: [][]int{{83}}, Ages: []int{0}},
	{Key: "militia", Bld: BBarracks, Tiers: [][]int{{74}, {75}, {77}, {473}, {567}}, Ages: []int{0, 1, 2, 3, 3}},
	{Key: "spear", Bld: BBarracks, Tiers: [][]int{{93}, {358}, {359}}, Ages: []int{1, 2, 3}},
	{Key: "eagle", Bld: BBarracks, Tiers: [][]int{{751}, {753}, {752}}, Ages: []int{1, 2, 3}},
	{Key: "archer", Bld: BArchery, Tiers: [][]int{{4}, {24}, {492}}, Ages: []int{1, 2, 3}},
	{Key: "skirm", Bld: BArchery, Tiers: [][]int{{7}, {6}, {1155}}, Ages: []int{1, 2, 3}},
	{Key: "cavarcher", Bld: BArchery, Tiers: [][]int{{39}, {474}}, Ages: []int{2, 3}},
	{Key: "handcannon", Bld: BArchery, Tiers: [][]int{{5}}, Ages: []int{3}},
	{Key: "elearcher", Bld: BArchery, Tiers: [][]int{{873}, {875}}, Ages: []int{2, 3}},
	{Key: "scout", Bld: BStable, Tiers: [][]int{{448}, {546}, {441, 1707}}, Ages: []int{1, 2, 3}},
	{Key: "knight", Bld: BStable, Tiers: [][]int{{38}, {283}, {569}}, Ages: []int{2, 3, 3}},
	{Key: "camel", Bld: BStable, Tiers: [][]int{{329}, {330}, {207}}, Ages: []int{2, 3, 3}},
	{Key: "battleele", Bld: BStable, Tiers: [][]int{{1132}, {1134}}, Ages: []int{2, 3}},
	{Key: "lancer", Bld: BStable, Tiers: [][]int{{1370}, {1372}}, Ages: []int{2, 3}},
	{Key: "ram", Bld: BSiege, Tiers: [][]int{{1258}, {422}, {548}}, Ages: []int{2, 3, 3}},
	{Key: "mangonel", Bld: BSiege, Tiers: [][]int{{280, hwachaID}, {550, heavyHwachaID}, {588}}, Ages: []int{2, 3, 3}},
	{Key: "scorpion", Bld: BSiege, Tiers: [][]int{{279}, {542}}, Ages: []int{2, 3}},
	{Key: "bombard", Bld: BSiege, Tiers: [][]int{{36}, {1709}}, Ages: []int{3, 3}},
	{Key: "monk", Bld: BMonastery, Tiers: [][]int{{125}}, Ages: []int{2}},
	{Key: "missionary", Bld: BMonastery, Tiers: [][]int{{775}}, Ages: []int{2}},
	{Key: "trebuchet", Bld: BCastle, Tiers: [][]int{{331}}, Ages: []int{3}},
	{Key: "petard", Bld: BCastle, Tiers: [][]int{{440}}, Ages: []int{2}},

	{Key: "genitour", Bld: BArchery, Tiers: [][]int{{1010}, {1012}}, Ages: []int{2, 3}},
	{Key: "champiskirm", Bld: BArchery, Tiers: [][]int{{2588}}, Ages: []int{1}},
	{Key: "mxbow", Bld: BArchery, Tiers: [][]int{{2700}, {2701}}, Ages: []int{2, 3}},
	{Key: "condottiero", Bld: BBarracks, Tiers: [][]int{{882}}, Ages: []int{3}},
	{Key: "flemish", Bld: BBarracks, Tiers: [][]int{{1699}}, Ages: []int{3}},
	{Key: "legionary", Bld: BBarracks, Tiers: [][]int{{1793}}, Ages: []int{2}},
	{Key: "champi", Bld: BBarracks, Tiers: [][]int{{2552}, {2554}}, Ages: []int{1, 3}},
	{Key: "champiscout", Bld: BBarracks, Tiers: [][]int{{2550}}, Ages: []int{1}},
	{Key: "varguard", Bld: BBarracks, Tiers: [][]int{{2703}, {2704}}, Ages: []int{2, 3}},
	{Key: "camelscout", Bld: BStable, Tiers: [][]int{{1755}}, Ages: []int{1}},
	{Key: "firelancer", Bld: BStable, Tiers: [][]int{{1901}, {1903}}, Ages: []int{2, 3}},
	{Key: "heiguang", Bld: BStable, Tiers: [][]int{{1944}, {1946}}, Ages: []int{2, 3}},
	{Key: "fishing", Bld: BDock, Tiers: [][]int{{13}}, Ages: []int{0}},
	{Key: "transport", Bld: BDock, Tiers: [][]int{{545}}, Ages: []int{0}},
	{Key: "tradecog", Bld: BDock, Tiers: [][]int{{17}}, Ages: []int{1}},
	{Key: "tradecart", Bld: BMarket, Tiers: [][]int{{128}}, Ages: []int{1}},
	{Key: "galley", Bld: BDock, Tiers: [][]int{{539}, {21}, {442}}, Ages: []int{1, 2, 3}},
	{Key: "fire", Bld: BDock, Tiers: [][]int{{1103}, {529}, {532}}, Ages: []int{1, 2, 3}},
	{Key: "demo", Bld: BDock, Tiers: [][]int{{1104}, {527}, {528}}, Ages: []int{1, 2, 3}},
	{Key: "cannongalleon", Bld: BDock, Tiers: [][]int{{420}, {691}}, Ages: []int{3, 3}},
	{Key: "dromon", Bld: BDock, Tiers: [][]int{{1795}}, Ages: []int{3}},
}

var integratedUU = map[int]bool{207: true, 1155: true, 1707: true, 775: true, 1709: true,
	1010: true, 882: true, 1699: true, 1793: true, 1755: true}

func LinesFor(c *CivData) []Line {
	if c.SF != nil {
		return modLines(c, sfLines(c.SF)) // lines user mods add (m734_mods.go)
	}
	var out []Line
	for _, l := range genericLines {
		tiers := [][]int{}
		ages := []int{}
		for i, t := range l.Tiers {
			for _, id := range t {
				if c.HasUnit(id) || (l.Key == "villager") || (l.Key == "fishing") || (l.Key == "transport") || l.Key == "tradecart" || l.Key == "tradecog" {
					tiers = append(tiers, []int{id})
					ages = append(ages, l.Ages[i])
					break
				}
			}
		}
		if len(tiers) == 0 {
			continue
		}

		if !inInts(l.Tiers[0], tiers[0][0]) && l.Key != "scout" && l.Key != "bombard" {
			if !(l.Key == "skirm" || l.Key == "camel" || l.Key == "mangonel") {
				continue
			}
		}
		out = append(out, Line{Key: l.Key, Bld: l.Bld, Tiers: tiers, Ages: ages})
	}
	for _, uu := range c.UU {
		if integratedUU[uu.ID] {
			continue
		}
		u := GD.Units[uu.ID]
		bld := BCastle
		if u.Cat == "ship" {
			bld = BDock
		}
		l := Line{Key: "uu:" + u.Int, Bld: bld, Tiers: [][]int{{uu.ID}}, Ages: []int{2}}
		if uu.Elite != 0 {
			l.Tiers = append(l.Tiers, []int{uu.Elite})
			l.Ages = append(l.Ages, 3)
		}
		if strings.Contains(uu.Kind, "영웅") {
			l.Hero = true
		}
		out = append(out, l)
	}
	return out
}

func inInts(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func (p *Player) LineUnit(l Line) int {
	t := p.Tier[l.Key]
	if t >= len(l.Tiers) {
		t = len(l.Tiers) - 1
	}
	return l.Tiers[t][0]
}

type TechDef struct {
	ID    int
	Bld   BKind
	Age   int
	Req   int
	Apply func(g *Game, p *Player)
}

var (
	selInf     = func(u *UnitData) bool { return u.Cat == "infantry" }
	selFootArc = func(u *UnitData) bool { return u.Cat == "archer" }
	selArcher  = func(u *UnitData) bool {
		return u.Cat == "archer" || u.Cat == "horsearcher" || u.Int == "h_howdah_bowman" || u.Int == "h_howdah_bowman_v"
	}
	selCav = func(u *UnitData) bool {
		return (u.Cat == "cavalry" || u.Cat == "camel" || u.Cat == "elephant") && u.Rng <= 1
	}
	selMounted = func(u *UnitData) bool {
		return u.Cat == "cavalry" || u.Cat == "camel" || u.Cat == "elephant" || u.Cat == "horsearcher"
	}
	selCavArc = func(u *UnitData) bool { return u.Cat == "horsearcher" }
	selVil    = func(u *UnitData) bool { return u.Cat == "villager" }
	selSiege  = func(u *UnitData) bool { return u.Cat == "siege" }
	selShip   = func(u *UnitData) bool { return u.Cat == "ship" }
	selMonk   = func(u *UnitData) bool { return u.Cat == "monk" }
	selGun    = func(u *UnitData) bool { return hasArmor(u, 23) }
	selUU     = func(u *UnitData) bool { return hasArmor(u, 19) }
	selMil    = func(u *UnitData) bool { return u.Cat != "villager" && u.Cat != "monk" && u.Int != "h_fishing_skiff" }
	selCamel  = func(u *UnitData) bool { return u.Cat == "camel" }
	selEle    = func(u *UnitData) bool { return u.Cat == "elephant" }
	selSpear  = func(u *UnitData) bool { return hasArmor(u, 27) }
	selSkirm  = func(u *UnitData) bool { return hasArmor(u, 38) }
	selScout  = func(u *UnitData) bool {
		return u.Int == "h_outrider" || u.Int == "h_light_horseman" || u.Int == "h_raider_horseman" || u.Int == "h_winged_lancer" || u.Int == "h_plains_lancer" || u.Int == "Eh_plains_lancer"
	}
	selKnight = func(u *UnitData) bool {
		return u.Int == "h_knight" || u.Int == "h_senior_knight" || u.Int == "h_guard_knight"
	}
	selGalley = func(u *UnitData) bool {
		return u.Int == "h_light_oarship" || u.Int == "h_war_oarship" || u.Int == "h_great_sail_oarship" || u.Int == "h_fire_siphon_ship"
	}
	selMilitia = func(u *UnitData) bool {
		return strings2(u.Int, "h_levy_footman", "h_mailed_footman", "h_sword_footman", "h_greatsword_footman", "h_guard_swordsman", "h_cohort_footman")
	}
)

func selInt(names ...string) func(u *UnitData) bool {
	return func(u *UnitData) bool {
		for _, n := range names {
			if u.Int == n || u.Int == "U"+n || u.Int == "E"+n {
				return true
			}
		}
		return false
	}
}

func selOr(a, b func(u *UnitData) bool) func(u *UnitData) bool {
	return func(u *UnitData) bool { return a(u) || b(u) }
}

func hasArmor(u *UnitData, c int) bool {
	for _, a := range u.Armors {
		if a[0] == c {
			return true
		}
	}
	return false
}

func (p *Player) mod(sel func(u *UnitData) bool, stat string, v float64) {
	p.Mods = append(p.Mods, Mod{Sel: sel, Stat: stat, Val: v})
}
func (p *Player) mul(sel func(u *UnitData) bool, stat string, v float64) {
	p.Mods = append(p.Mods, Mod{Sel: sel, Stat: stat, Mul: true, Val: v})
}

func eco(f func(p *Player)) func(g *Game, p *Player) { return func(g *Game, p *Player) { f(p) } }

var techDefs = []TechDef{

	{ID: 22, Bld: BTownCenter, Age: 0, Apply: eco(func(p *Player) { p.mod(selVil, "hp", 15); p.mod(selVil, "ma", 1); p.mod(selVil, "pa", 2) })},
	{ID: 213, Bld: BTownCenter, Age: 1, Apply: eco(func(p *Player) { p.mul(selVil, "spd", 1.1); p.mul(selVil, "carry", 1.25) })},
	{ID: 249, Bld: BTownCenter, Age: 2, Req: 213, Apply: eco(func(p *Player) { p.mul(selVil, "spd", 1.1); p.mul(selVil, "carry", 1.4) })},
	{ID: 8, Bld: BTownCenter, Age: 1, Apply: eco(func(p *Player) {})},
	{ID: 280, Bld: BTownCenter, Age: 2, Req: 8, Apply: eco(func(p *Player) {})},

	{ID: 48, Bld: BMarket, Age: 1, Apply: eco(func(p *Player) { p.Eco.TradeSpd = 1.2 })},

	{ID: 202, Bld: BLumber, Age: 1, Apply: eco(func(p *Player) { p.Eco.Gather[RWood] *= 1.2 })},
	{ID: 203, Bld: BLumber, Age: 2, Req: 202, Apply: eco(func(p *Player) { p.Eco.Gather[RWood] *= 1.2 })},
	{ID: 221, Bld: BLumber, Age: 3, Req: 203, Apply: eco(func(p *Player) { p.Eco.Gather[RWood] *= 1.1 })},

	{ID: 55, Bld: BMining, Age: 1, Apply: eco(func(p *Player) { p.Eco.Gather[RGold] *= 1.15 })},
	{ID: 182, Bld: BMining, Age: 2, Req: 55, Apply: eco(func(p *Player) { p.Eco.Gather[RGold] *= 1.15 })},
	{ID: 278, Bld: BMining, Age: 1, Apply: eco(func(p *Player) { p.Eco.Gather[RStone] *= 1.15 })},
	{ID: 279, Bld: BMining, Age: 2, Req: 278, Apply: eco(func(p *Player) { p.Eco.Gather[RStone] *= 1.15 })},

	{ID: 14, Bld: BMill, Age: 1, Apply: eco(func(p *Player) { p.Eco.FarmFood += 75 })},
	{ID: 13, Bld: BMill, Age: 2, Req: 14, Apply: eco(func(p *Player) { p.Eco.FarmFood += 125; p.Eco.CarryBonus += 1 })},
	{ID: 12, Bld: BMill, Age: 3, Req: 13, Apply: eco(func(p *Player) { p.Eco.FarmFood += 175 })},

	{ID: 67, Bld: BBlacksmith, Age: 1, Apply: eco(func(p *Player) { p.mod(selOr(selInf, selCav), "atk", 1) })},
	{ID: 68, Bld: BBlacksmith, Age: 2, Req: 67, Apply: eco(func(p *Player) { p.mod(selOr(selInf, selCav), "atk", 1) })},
	{ID: 75, Bld: BBlacksmith, Age: 3, Req: 68, Apply: eco(func(p *Player) { p.mod(selOr(selInf, selCav), "atk", 2) })},
	{ID: 199, Bld: BBlacksmith, Age: 1, Apply: eco(func(p *Player) { p.mod(selArcher, "atk", 1); p.mod(selArcher, "rng", 1) })},
	{ID: 200, Bld: BBlacksmith, Age: 2, Req: 199, Apply: eco(func(p *Player) { p.mod(selArcher, "atk", 1); p.mod(selArcher, "rng", 1) })},
	{ID: 201, Bld: BBlacksmith, Age: 3, Req: 200, Apply: eco(func(p *Player) { p.mod(selArcher, "atk", 1); p.mod(selArcher, "rng", 1) })},
	{ID: 74, Bld: BBlacksmith, Age: 1, Apply: eco(func(p *Player) { p.mod(selInf, "ma", 1); p.mod(selInf, "pa", 1) })},
	{ID: 76, Bld: BBlacksmith, Age: 2, Req: 74, Apply: eco(func(p *Player) { p.mod(selInf, "ma", 1); p.mod(selInf, "pa", 1) })},
	{ID: 77, Bld: BBlacksmith, Age: 3, Req: 76, Apply: eco(func(p *Player) { p.mod(selInf, "ma", 1); p.mod(selInf, "pa", 2) })},
	{ID: 81, Bld: BBlacksmith, Age: 1, Apply: eco(func(p *Player) { p.mod(selCav, "ma", 1); p.mod(selCav, "pa", 1) })},
	{ID: 82, Bld: BBlacksmith, Age: 2, Req: 81, Apply: eco(func(p *Player) { p.mod(selCav, "ma", 1); p.mod(selCav, "pa", 1) })},
	{ID: 80, Bld: BBlacksmith, Age: 3, Req: 82, Apply: eco(func(p *Player) { p.mod(selCav, "ma", 1); p.mod(selCav, "pa", 2) })},
	{ID: 211, Bld: BBlacksmith, Age: 1, Apply: eco(func(p *Player) { p.mod(selArcher, "ma", 1); p.mod(selArcher, "pa", 1) })},
	{ID: 212, Bld: BBlacksmith, Age: 2, Req: 211, Apply: eco(func(p *Player) { p.mod(selArcher, "ma", 1); p.mod(selArcher, "pa", 1) })},
	{ID: 219, Bld: BBlacksmith, Age: 3, Req: 212, Apply: eco(func(p *Player) { p.mod(selArcher, "ma", 1); p.mod(selArcher, "pa", 2) })},

	{ID: 215, Bld: BBarracks, Age: 2, Apply: eco(func(p *Player) { p.mul(selInf, "spd", 1.1) })},
	{ID: 602, Bld: BBarracks, Age: 2, Apply: eco(func(p *Player) { p.mod(selInf, "vs21", 2) })},
	{ID: 437, Bld: BArchery, Age: 2, Apply: eco(func(p *Player) { p.mul(selArcher, "reload", 1/1.15); p.mod(selArcher, "acc", 100) })},
	{ID: 436, Bld: BArchery, Age: 3, Apply: eco(func(p *Player) { p.mod(selCavArc, "ma", 1); p.mod(selCavArc, "pa", 2) })},
	{ID: 435, Bld: BStable, Age: 2, Apply: eco(func(p *Player) { p.mod(selMounted, "hp", 20) })},
	{ID: 39, Bld: BStable, Age: 2, Apply: eco(func(p *Player) { p.mul(selMounted, "spd", 1.1) })},

	{ID: 93, Bld: BUniversity, Age: 2, Apply: eco(func(p *Player) {})},
	{ID: 50, Bld: BUniversity, Age: 2, Apply: eco(func(p *Player) {})},
	{ID: 51, Bld: BUniversity, Age: 3, Req: 50, Apply: eco(func(p *Player) {})},
	{ID: 47, Bld: BUniversity, Age: 3, Apply: eco(func(p *Player) { p.mod(selArcher, "atk", 1) })},
	{ID: 140, Bld: BUniversity, Age: 2, Apply: eco(func(p *Player) {})},
	{ID: 63, Bld: BUniversity, Age: 3, Req: 140, Apply: eco(func(p *Player) {})},
	{ID: 322, Bld: BUniversity, Age: 2, Apply: eco(func(p *Player) {})},
	{ID: 377, Bld: BUniversity, Age: 3, Apply: eco(func(p *Player) { p.mod(selSiege, "rng", 1); p.mod(selSiege, "vs21", 10) })},
	{ID: 54, Bld: BUniversity, Age: 2, Apply: eco(func(p *Player) { p.Eco.BuildSpeed += 0.2 })},
	{ID: 608, Bld: BUniversity, Age: 2, Apply: eco(func(p *Player) {})},
	{ID: 380, Bld: BUniversity, Age: 2, Apply: eco(func(p *Player) {})},
	{ID: 194, Bld: BUniversity, Age: 2, Apply: eco(func(p *Player) {})},
	{ID: 64, Bld: BUniversity, Age: 3, Req: 47, Apply: eco(func(p *Player) {})},

	{ID: 231, Bld: BMonastery, Age: 2, Apply: eco(func(p *Player) { p.mod(selMonk, "hp", 15) })},
	{ID: 252, Bld: BMonastery, Age: 2, Apply: eco(func(p *Player) { p.mul(selMonk, "spd", 1.15) })},
	{ID: 230, Bld: BMonastery, Age: 2, Apply: eco(func(p *Player) {})},
	{ID: 316, Bld: BMonastery, Age: 2, Apply: eco(func(p *Player) {})},
	{ID: 45, Bld: BMonastery, Age: 3, Apply: eco(func(p *Player) {})},
	{ID: 439, Bld: BMonastery, Age: 3, Apply: eco(func(p *Player) {})},

	{ID: 315, Bld: BCastle, Age: 3, Apply: eco(func(p *Player) {
		for _, k := range []BKind{BBarracks, BArchery, BStable, BCastle} {
			p.Eco.TrainSpeed[k] *= 1.33
		}
	})},
	{ID: 379, Bld: BCastle, Age: 3, Apply: eco(func(p *Player) {})},

	{ID: 65, Bld: BDock, Age: 1, Apply: eco(func(p *Player) { p.Eco.FishMul *= 1.1 })},
	{ID: 374, Bld: BDock, Age: 2, Apply: eco(func(p *Player) { p.mod(selShip, "pa", 1) })},
	{ID: 375, Bld: BDock, Age: 3, Req: 374, Apply: eco(func(p *Player) { p.mod(selShip, "pa", 1); p.mul(selShip, "spd", 1.15) })},
}

var techByID = map[int]*TechDef{}

func init() {
	techDefs = append(techDefs, pastureTechDefs...)
	for i := range techDefs {
		techByID[techDefs[i].ID] = &techDefs[i]
	}
}

func techTime(p *Player, id int) float64 {
	if id < 0 {
		if up := GD.Upgrades[-id]; up != nil {
			return up.Time
		}
		return 30
	}
	if t := GD.Techs[id]; t != nil {
		return t.Time
	}
	return 30
}

func (p *Player) TechCost(id int) Cost {
	var c Cost
	if id < 0 {
		if up := GD.Upgrades[-id]; up != nil {
			c = up.Cost
		}
	} else if t := GD.Techs[id]; t != nil {
		c = t.Cost
	}
	if id >= 101 && id <= 103 && p.Eco.AgeCost > 0 {
		c = c.Scale(p.Eco.AgeCost)
	}
	if p.Eco.TechCost > 0 && !(id >= 101 && id <= 103) {
		c = c.Scale(p.Eco.TechCost)
	}
	if p.Eco.FreeTechs[id] {
		c = Cost{}
	}
	return c
}

type TechOpt struct {
	ID   int
	Line string
	Name string
	Desc string
	Cost Cost
	OK   bool
	Why  string
}

func (g *Game) TechOptions(p *Player, b *Ent) []TechOpt {
	if g.Tac != nil {
		return nil // 전술 전투는 연구 대신 기술 단계만 올린다
	}
	var out []TechOpt
	add := func(o TechOpt) { out = append(out, o) }
	if b.BK == BTownCenter && p.Age < 3 {
		id := ageTechs[p.Age]
		ok, why := g.AgeReady(p)
		if p.Busy[id] {
			ok, why = false, "연구 중"
		}
		desc := why
		if p.Civ.SF != nil {
			desc = g.sfAgeUpDesc(p)
		}
		add(TechOpt{ID: id, Name: p.AgeName(p.Age+1) + "로 발전", Desc: desc, Cost: p.TechCost(id), OK: ok, Why: why})
	}
	for _, t := range techDefs {
		if !techAt(p.Civ, t.Bld, b.BK) || p.Techs[t.ID] || !p.Civ.HasTech(t.ID) && (t.ID != 54 || p.Civ.SF != nil) {
			continue
		}
		td := GD.Techs[t.ID]
		if td == nil {
			continue
		}
		ok, why := true, ""
		if p.Age < t.Age {
			ok, why = false, p.AgeName(t.Age)+" 필요"
		}
		if t.Req != 0 && !p.Techs[t.Req] {
			ok, why = false, techNameFor(p, t.Req)+" 필요"
		}
		if p.Busy[t.ID] {
			ok, why = false, "연구 중"
		}
		desc := td.Desc
		if lv := sfAgeReqOf(p, t.ID); lv > p.Age {
			desc += "\n" + fmt.Sprintf("%s로 오르려면 꼭 필요한 연구입니다. 마친 뒤 %s에서 기술 레벨을 올리세요.", p.AgeName(lv), bldNameFor(p, BTownCenter))
		}
		add(TechOpt{ID: t.ID, Name: techNameFor(p, t.ID), Desc: desc, Cost: p.TechCost(t.ID), OK: ok, Why: why})
	}

	if b.BK == BCastle {
		for i, ut := range p.Civ.UT {
			if ut.ID == 0 || p.Techs[ut.ID] {
				continue
			}
			age := 2 + i
			ok, why := p.Age >= age, ""
			if !ok {
				why = p.AgeName(age) + " 필요"
			}
			if p.Busy[ut.ID] {
				ok, why = false, "연구 중"
			}
			add(TechOpt{ID: ut.ID, Name: ut.Name, Desc: ut.Effect, Cost: p.TechCost(ut.ID), OK: ok, Why: why})
		}
	}

	for _, l := range LinesFor(p.Civ) {
		if l.Bld != b.BK && !(strings.HasPrefix(l.Key, "uu:") && b.BK == BCastle && l.Bld == BDock) {
			continue
		}
		if l.Bld != b.BK {
			continue
		}
		t := p.Tier[l.Key]
		if t+1 >= len(l.Tiers) {
			continue
		}
		next := l.Tiers[t+1][0]
		if !p.Civ.HasUnit(next) {
			continue
		}
		key := -next
		if p.Busy[key] {
			continue
		}
		ok, why := p.Age >= l.Ages[t+1], ""
		if !ok {
			why = p.AgeName(l.Ages[t+1]) + " 필요"
		}
		if t == 0 && p.Age < l.Ages[0] {
			continue
		}
		add(TechOpt{ID: key, Line: l.Key, Name: GD.Units[next].Name + "(으)로 업그레이드", Desc: GD.Units[next].Desc, Cost: p.TechCost(key), OK: ok, Why: why})
	}
	return out
}

func techName(id int) string {
	if t := GD.Techs[id]; t != nil {
		return strings.TrimSuffix(strings.TrimSuffix(t.Name, " 연구"), " 업그레이드")
	}
	return "?"
}

func (g *Game) CmdResearch(p *Player, b *Ent, o TechOpt) bool {
	if b == nil || b.Dead || b.T != EBuilding || b.Owner != p.ID || !b.Built || !o.OK || len(b.BQueue) >= 15 {
		return false
	}
	c := p.TechCost(o.ID)
	if !p.Pay(c) {
		return false
	}
	p.Busy[o.ID] = true
	b.BQueue = append(b.BQueue, QItem{Tech: o.ID, Line: o.Line, Cost: c})
	return true
}

func (g *Game) unitNeed(p *Player, uid int) (bool, string) {
	if why := ith17TrainBlock(uid); why != "" {
		return false, why
	}
	if ok, why := g.g8SingleOK(p, uid); !ok {
		return false, why
	}
	su := sfUnitByID[uid]
	if su != nil && su.NeedTech {
		if g.count(p.ID, func(e *Ent) bool { return e.T == EBuilding && e.BK == BTech && e.Built }) == 0 {
			return false, bldNameFor(p, BTech) + " 필요"
		}
	}
	if su != nil && su.NeedRelics > 0 {
		if n := g.relicsHeld(p); n < su.NeedRelics {
			return false, fmt.Sprintf("유물 %d개 필요(보관 %d개)", su.NeedRelics, n)
		}
	}
	return true, ""
}

func (g *Game) relicsHeld(p *Player) int {
	n := 0
	for _, e := range g.Kuli {
		if e.T == EBuilding && e.Owner == p.ID && !e.Dead {
			for _, id := range e.Garrison {
				if id == -1 {
					n++
				}
			}
		}
	}
	return n
}

func (g *Game) CmdTrain(p *Player, b *Ent, uid int, hero bool) bool {
	if g.Tac != nil {
		return g.tacCmdTrain(p, b, uid)
	}
	uid = sfSubst(p.Civ, uid)
	if b == nil || b.Dead || b.T != EBuilding || b.Owner != p.ID || len(b.BQueue) >= 15 || !b.Built {
		return false
	}
	if su := sfUnitByID[uid]; publicFleetTier(su) > 0 && !modLineAt(p.Civ, b.BK, uid) {
		// Also enforce yard, age and research for queued network and AI commands.
		if b.BK != BDock || !p.Civ.HasUnit(uid) || p.Age < su.Age || p.Tier["sf:"+su.Line]+1 != publicFleetTier(su) {
			return false
		}
	}
	if b.BK == BCastle || (sfUnitByID[uid] != nil && sfUnitByID[uid].Bld == BCastle) {
		if !publicCastleRecruit(p, b, uid) && !modLineAt(p.Civ, b.BK, uid) {
			return false
		}
	}
	if ok, _ := g.productionAvailable(p, uid, hero, true); !ok {
		return false
	}
	if ok, _ := g.unitNeed(p, uid); !ok {
		return false
	}
	if hero && !productionHero(p, uid) {
		if ok, _ := g.productionAvailable(p, uid, true, true); !ok {
			return false
		}
	}
	hero = hero || productionHero(p, uid)
	c := p.UnitCost(GD.Units[uid])
	if !p.Pay(c) {
		return false
	}
	if hero {
		p.HeroMade[uid] = true
	}
	b.BQueue = append(b.BQueue, QItem{Unit: uid, Cost: c, Hero: hero})
	return true
}

func (g *Game) CancelQueue(p *Player, b *Ent, i int) {
	if i < 0 || i >= len(b.BQueue) {
		return
	}
	q := b.BQueue[i]
	p.Refund(q.Cost)
	if q.Tech != 0 {
		delete(p.Busy, q.Tech)
	}
	if q.Hero {
		delete(p.HeroMade, q.Unit)
	}
	b.BQueue = append(b.BQueue[:i], b.BQueue[i+1:]...)
}

func (g *Game) researchDone(p *Player, q QItem) {
	delete(p.Busy, q.Tech)
	if g.Time > 1 {
		g.sndAlert(sChime, p.ID)
	}
	id := q.Tech
	if id < 0 {

		uid := -id
		p.Tier[q.Line]++
		for _, l := range LinesFor(p.Civ) {
			if l.Key != q.Line {
				continue
			}
			for _, e := range g.Kuli {
				if e.T == EUnit && e.Owner == p.ID && !e.Dead {
					for ti, t := range l.Tiers {
						if t[0] == e.U.ID && ti < p.Tier[q.Line] {
							e.U = GD.Units[uid]
						}
					}
					if x, ok := sideUpgrade[e.U.ID]; ok && x[0] == uid && GD.Units[x[1]] != nil {
						e.U = GD.Units[x[1]]
					}
				}
			}
		}
		g.refreshStats(p)
		if p.ID == g.Human {
			g.msg(GD.Units[uid].Name+" 업그레이드 완료", hexc(0xc0e0a0))
		}
		return
	}
	p.Techs[id] = true
	p.TechCount++
	p.TechValue += q.Cost.F + q.Cost.W + q.Cost.G + q.Cost.S
	switch id {
	case 101:
		g.setAge(p, 1)
		return
	case 102:
		g.setAge(p, 2)
		return
	case 103:
		g.setAge(p, 3)
		return
	}
	if t := techByID[id]; t != nil && t.Apply != nil {
		t.Apply(g, p)
	}
	if f, ok := utEffects[id]; ok {
		f(g, p)
	}
	g.refreshStats(p)
	if p.ID == g.Human {
		g.msg(techNameFor(p, id)+" 연구 완료", hexc(0xc0e0a0))
	}
}
