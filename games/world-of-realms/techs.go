package main

import "strings"

// ---- 유닛 계열 ----

type Line struct {
	Key   string
	Bld   BKind
	Tiers [][]int // 각 단계 후보 유닛(문명에 있는 첫 번째를 쓴다)
	Ages  []int
	Hero  bool
}

var genericLines = []Line{
	{Key: "livestock", Bld: BNursery, Tiers: [][]int{{sheepUnitID}}, Ages: []int{0}},
	{Key: "dragonboat", Bld: BDock, Tiers: [][]int{{250}, {533}}, Ages: []int{2, 3}},
	{Key: "slinger", Bld: BArchery, Tiers: [][]int{{185}}, Ages: []int{2}},
	{Key: "pullrope", Bld: BSiege, Tiers: [][]int{{1942}}, Ages: []int{3}},
	{Key: "towership", Bld: BDock, Tiers: [][]int{{1948}}, Ages: []int{3}},
	{Key: "stonesailer", Bld: BDock, Tiers: [][]int{{2633}}, Ages: []int{3}},
	{Key: "roundhull", Bld: BDock, Tiers: [][]int{{2626}, {2627}, {2628}}, Ages: []int{1, 2, 3}},
	{Key: "villager", Bld: BTownCenter, Tiers: [][]int{{83}}, Ages: []int{0}},
	{Key: "levy", Bld: BBarracks, Tiers: [][]int{{74}, {75}, {77}, {473}, {567}}, Ages: []int{0, 1, 2, 3, 3}},
	{Key: "spear", Bld: BBarracks, Tiers: [][]int{{93}, {358}, {359}}, Ages: []int{1, 2, 3}},
	{Key: "runner", Bld: BBarracks, Tiers: [][]int{{751}, {753}, {752}}, Ages: []int{1, 2, 3}},
	{Key: "archer", Bld: BArchery, Tiers: [][]int{{4}, {24}, {492}}, Ages: []int{1, 2, 3}},
	{Key: "javelin", Bld: BArchery, Tiers: [][]int{{7}, {6}, {1155}}, Ages: []int{1, 2, 3}},
	{Key: "mountedbow", Bld: BArchery, Tiers: [][]int{{39}, {474}}, Ages: []int{2, 3}},
	{Key: "matchlock", Bld: BArchery, Tiers: [][]int{{5}}, Ages: []int{3}},
	{Key: "elearcher", Bld: BArchery, Tiers: [][]int{{873}, {875}}, Ages: []int{2, 3}},
	{Key: "scout", Bld: BStable, Tiers: [][]int{{448}, {546}, {441, 1707}}, Ages: []int{1, 2, 3}},
	{Key: "knight", Bld: BStable, Tiers: [][]int{{38}, {283}, {569, 1813}}, Ages: []int{2, 3, 3}},
	{Key: "camel", Bld: BStable, Tiers: [][]int{{329}, {330}, {207}}, Ages: []int{2, 3, 3}},
	{Key: "battleele", Bld: BStable, Tiers: [][]int{{1132}, {1134}}, Ages: []int{2, 3}},
	{Key: "lancer", Bld: BStable, Tiers: [][]int{{1370}, {1372}}, Ages: []int{2, 3}},
	{Key: "assaulttower", Bld: BSiege, Tiers: [][]int{{1105}}, Ages: []int{2}},
	{Key: "ram", Bld: BSiege, Tiers: [][]int{{1258}, {422}, {548}}, Ages: []int{2, 3, 3}},
	{Key: "stonecart", Bld: BSiege, Tiers: [][]int{{280, hwachaID}, {550, heavyHwachaID}, {588}}, Ages: []int{2, 3, 3}},
	{Key: "boltcart", Bld: BSiege, Tiers: [][]int{{279}, {542}}, Ages: []int{2, 3}},
	{Key: "siegegun", Bld: BSiege, Tiers: [][]int{{36}, {1709}}, Ages: []int{3, 3}},
	{Key: "monk", Bld: BMonastery, Tiers: [][]int{{125}}, Ages: []int{2}},
	{Key: "itinerant", Bld: BMonastery, Tiers: [][]int{{775}}, Ages: []int{2}},
	{Key: "counterweight", Bld: BCastle, Tiers: [][]int{{331}}, Ages: []int{3}},
	{Key: "sapper", Bld: BCastle, Tiers: [][]int{{440}}, Ages: []int{2}},
	// 일반 건물에서 나오는 지역 유닛
	{Key: "lightjav", Bld: BArchery, Tiers: [][]int{{1010}, {1012}}, Ages: []int{2, 3}},

	{Key: "mountedxbow", Bld: BArchery, Tiers: [][]int{{2700}, {2701}}, Ages: []int{2, 3}},
	{Key: "contractfoot", Bld: BBarracks, Tiers: [][]int{{882}}, Ages: []int{3}},
	{Key: "townpike", Bld: BBarracks, Tiers: [][]int{{1699}}, Ages: []int{3}},
	{Key: "legionary", Bld: BBarracks, Tiers: [][]int{{1793}}, Ages: []int{2}},
	{Key: "starmace", Bld: BBarracks, Tiers: [][]int{{2550}, {2588}, {2552}, {2554}}, Ages: []int{0, 1, 2, 3}},
	{Key: "armoredele", Bld: BSiege, Tiers: [][]int{{1744}, {1746}}, Ages: []int{2, 3}},
	{Key: "pickedrider", Bld: BStable, Tiers: [][]int{{1751}, {1753}}, Ages: []int{2, 3}},
	{Key: "axeguard", Bld: BBarracks, Tiers: [][]int{{2703}, {2704}}, Ages: []int{2, 3}},
	{Key: "camelrider1", Bld: BStable, Tiers: [][]int{{1755}}, Ages: []int{1}},
	{Key: "firelancer", Bld: BStable, Tiers: [][]int{{1901}, {1903}}, Ages: []int{2, 3}},
	{Key: "blacklacquer", Bld: BStable, Tiers: [][]int{{1944}, {1946}}, Ages: []int{2, 3}},
	{Key: "fishing", Bld: BDock, Tiers: [][]int{{13}}, Ages: []int{0}},
	{Key: "transport", Bld: BDock, Tiers: [][]int{{545}}, Ages: []int{0}},
	{Key: "tradecog", Bld: BDock, Tiers: [][]int{{17}}, Ages: []int{1}},
	{Key: "tradecart", Bld: BMarket, Tiers: [][]int{{128}}, Ages: []int{1}},
	{Key: "galley", Bld: BDock, Tiers: [][]int{{539}, {21}, {442}}, Ages: []int{1, 2, 3}},
	{Key: "fire", Bld: BDock, Tiers: [][]int{{1103}, {529}, {532}}, Ages: []int{1, 2, 3}},
	{Key: "demo", Bld: BDock, Tiers: [][]int{{1104}, {527}, {528}}, Ages: []int{1, 2, 3}},
	{Key: "cannonsailer", Bld: BDock, Tiers: [][]int{{420}, {691}}, Ages: []int{3, 3}},
	{Key: "siphonship", Bld: BDock, Tiers: [][]int{{1795}}, Ages: []int{3}},
}

// 고유 유닛 중 일반 계열에 이미 녹아든 것(별도 성 생산 제외)
var integratedUU = map[int]bool{207: true, 1155: true, 1707: true, 775: true, 1709: true,
	1010: true, 882: true, 1699: true, 1793: true, 1755: true, 1813: true, 1744: true, 1751: true, 2550: true, 2588: true, 2552: true, 2703: true} // 일반 군사 건물에서 나오는 고유 유닛

// LinesFor는 문명이 쓸 수 있는 계열 목록(고유 유닛 계열 포함)을 돌려준다.
func LinesFor(c *CivData) []Line {
	var out []Line
	for _, l := range genericLines {
		if l.Key == "legionary" && c.Key == "roma" || l.Key == "camelrider1" && c.Key == "rajput" {
			continue
		}
		tiers := [][]int{}
		ages := []int{}
		for i, t := range l.Tiers {
			for _, id := range t {
				if c.HasUnit(id) {
					tiers = append(tiers, []int{id})
					ages = append(ages, l.Ages[i])
					break
				}
			}
		}
		if len(tiers) == 0 {
			continue
		}
		// 첫 단계가 문명에 없으면(예: 독수리 없는 문명) 계열 제외
		if !inInts(l.Tiers[0], tiers[0][0]) && l.Key != "scout" && l.Key != "siegegun" {
			if !(l.Key == "javelin" || l.Key == "camel" || l.Key == "stonecart") {
				continue
			}
		}
		if l.Key == "camel" && c.Key == "rajput" && c.HasUnit(1755) {
			tiers = append([][]int{{1755}}, tiers...)
			ages = append([]int{1}, ages...)
		}
		if l.Key == "levy" && c.Key == "roma" && c.HasUnit(1793) {
			tiers = append(tiers, []int{1793})
			ages = append(ages, 3)
		}
		out = append(out, lineRules55(c, Line{Key: l.Key, Bld: l.Bld, Tiers: tiers, Ages: ages}))
	}
	for _, uu := range c.UU {
		if integratedUU[uu.ID] || !c.HasUnit(uu.ID) {
			continue
		}
		u := GD.Units[uu.ID]
		bld := BCastle
		if u.Cat == "ship" {
			bld = BDock
		}
		l := Line{Key: "uu:" + u.Int, Bld: bld, Tiers: [][]int{{uu.ID}}, Ages: []int{2}}
		if uu.Elite != 0 && c.HasUnit(uu.Elite) {
			l.Tiers = append(l.Tiers, []int{uu.Elite})
			l.Ages = append(l.Ages, 3)
		}
		if strings.Contains(uu.Kind, "영웅") {
			l.Hero = true
		}
		out = append(out, lineRules55(c, l))
	}
	return modLines(c, publicProductionLines(c, out))
}

func inInts(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

// 현재 생산 가능한 단계 유닛
func (p *Player) LineUnit(l Line) int {
	t := clampi(p.Tier[l.Key], 0, len(l.Tiers)-1)
	return l.Tiers[t][0]
}

// ---- 기술 정의 ----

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
		return u.Cat == "archer" || u.Cat == "horsearcher" || u.Int == "howdah_bowman" || u.Int == "howdah_bowman_v" || u.Int == "A_elephant_back_shooter" || u.Int == "A_elephant_back_shooter_v"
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
	selMil    = func(u *UnitData) bool {
		return u.Cat != "villager" && u.Cat != "monk" && u.Cat != "herdable" && u.Int != "fishing_skiff"
	}
	selCamel = func(u *UnitData) bool { return u.Cat == "camel" }
	selEle   = func(u *UnitData) bool { return u.Cat == "elephant" }
	selSpear = func(u *UnitData) bool { return hasArmor(u, 27) }
	selSkirm = func(u *UnitData) bool { return hasArmor(u, 38) }
	selScout = func(u *UnitData) bool {
		return u.Int == "outrider" || u.Int == "light_horseman" || u.Int == "raider_horseman" || u.Int == "winged_lancer" || u.Int == "plains_lancer" || u.Int == "plains_lancer_v"
	}
	selKnight = func(u *UnitData) bool {
		return u.Int == "knight" || u.Int == "senior_knight" || u.Int == "guard_knight" || u.ID == sipahi57
	}
	selGalley = func(u *UnitData) bool {
		return u.Int == "light_oarship" || u.Int == "war_oarship" || u.Int == "great_sail_oarship" || u.Int == "fire_siphon_ship" || u.ID == panokseon57
	}
	selMilitia = func(u *UnitData) bool {
		return strings2(u.Int, "levy_footman", "mailed_footman", "sword_footman", "greatsword_footman", "guard_swordsman", "cohort_footman")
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
	{ID: 437, Bld: BArchery, Age: 2, Req: 97200, Apply: eco(func(p *Player) { p.mul(selArcher, "reload", 1/1.10) })},
	{ID: techArrowheads, Bld: BUniversity, Age: 3, Apply: eco(func(p *Player) { p.mod(selArcher, "atk", 1) })},
	{ID: 47, Bld: BUniversity, Age: 3, Apply: eco(func(p *Player) { p.mod(selArcher, "atk", 1) })},
	{ID: 64, Bld: BUniversity, Age: 3, Req: 47, Apply: eco(func(p *Player) {})}, // 화포 망루 건설 가능
}

var techByID = map[int]*TechDef{}

func init() {
	techDefs = append(techDefs, publicStudyDefs()...)
	techDefs = append(techDefs, ancientDefinitions52()...)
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
	if !(id >= 101 && id <= 103) {
		c = c.Scale(teamMul58(p.teamEco58.TechCost))
	}
	if f := techCostMul60(p, id); f != 1 {
		c = c.Scale(f)
	}
	if p.Eco.TechCost > 0 && !(id >= 101 && id <= 103) {
		c = c.Scale(p.Eco.TechCost)
	}
	if p.Eco.FreeTechs[id] {
		c = Cost{}
	}
	return c
}

// AvailableTechs: 건물에서 지금 연구할 수 있는 기술(시대 발전·업그레이드·고유 기술 포함)
type TechOpt struct {
	ID   int // 기술 ID, 유닛 업그레이드는 음수
	Line string
	Name string
	Desc string
	Cost Cost
	OK   bool
	Why  string
}

func (g *Game) TechOptions(p *Player, b *Ent) []TechOpt {
	if g.Tac != nil {
		return nil // 전술 전투: 연구 대신 기술 단계
	}
	var out []TechOpt
	add := func(o TechOpt) { out = append(out, o) }
	if b.BK == BTownCenter && p.Age < 3 {
		id := ageTechs[p.Age]
		ok, why := g.AgeReady(p)
		if p.Busy[id] {
			ok, why = false, "연구 중"
		}
		add(TechOpt{ID: id, Name: p.AgeName(p.Age+1) + "로 발전", Desc: why, Cost: p.TechCost(id), OK: ok, Why: why})
	}
	for _, t := range techDefs {
		if !researchAt55(p.Civ, t, b.BK) || p.Techs[t.ID] || !p.Civ.HasTech(t.ID) {
			continue
		}
		td := GD.Techs[t.ID]
		if td == nil {
			continue
		}
		ok, why := true, ""
		if age := researchAge55(p, t); p.Age < age {
			ok, why = false, p.AgeName(age)+" 필요"
		}
		if t.Req != 0 && !p.Techs[t.Req] {
			ok, why = false, techNameFor(p, t.Req)+" 필요"
		}
		if extra := publicPrerequisite(p, t.ID); extra != 0 {
			ok, why = false, techNameFor(p, extra)+" 필요"
		}
		if t.ID == 96002 && !ancT(p, 106) {
			ok, why = false, "탄도학 필요"
		}
		if p.Busy[t.ID] {
			ok, why = false, "연구 중"
		}
		add(TechOpt{ID: t.ID, Name: techNameFor(p, t.ID), Desc: td.Desc, Cost: g.researchCost52(p, t.ID), OK: ok, Why: why})
	}
	// 고유 기술(성)
	if b.BK == BCastle {
		for i, ut := range p.Civ.UT {
			if ut.ID == 0 || p.Techs[ut.ID] || !p.Civ.HasTech(ut.ID) {
				continue
			}
			age := researchAge55(p, TechDef{ID: ut.ID, Age: 2 + i})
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
	// 유닛 업그레이드
	for _, l := range LinesFor(p.Civ) {
		if (l.Key == "galley" || l.Key == "fire" || l.Key == "roundhull") && p.Civ.HasTech(34) {
			continue
		}
		if !upgradeAt551(p.Civ, l, b.BK) {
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
		age, at := productionAge551(p.Civ, l, t+1, b.BK)
		if !at {
			continue
		}
		ok, why := p.Age >= age, ""
		if !ok {
			why = p.AgeName(age) + " 필요"
		}
		firstAge, _ := productionAge551(p.Civ, l, 0, b.BK)
		if t == 0 && p.Age < firstAge {
			continue
		}
		add(TechOpt{ID: key, Line: l.Key, Name: serviceName(p.Civ, GD.Units[next]) + "(으)로 업그레이드", Desc: unitDescForArms(p.Civ, GD.Units[next]), Cost: p.TechCost(key), OK: ok, Why: why})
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
	if !ownsProduction55(p, b) || len(b.BQueue) >= 15 {
		return false
	}
	var ok bool
	if o, ok = g.researchOption55(p, b, o.ID, o.Line, false); !ok {
		return false
	}
	c := o.Cost
	if !p.Pay(c) {
		return false
	}
	p.Busy[o.ID] = true
	b.BQueue = append(b.BQueue, QItem{Tech: o.ID, Line: o.Line, Cost: c})
	return true
}

func (g *Game) CmdTrain(p *Player, b *Ent, uid int, hero bool) bool {
	if !ownsProduction55(p, b) || len(b.BQueue) >= 15 {
		return false
	}
	if _, ok := trainUnit55(p, b, uid, false); !ok {
		return false
	}
	hero = unitHero551(p, uid)
	if hero {
		if g.heroPresent58(p.ID, uid) {
			return false
		}
		for _, q := range b.BQueue {
			if q.Unit == uid {
				return false
			}
		}
	}
	if g.Tac != nil && !hero && g.tacSquadCount(p.ID)+g.tacQueued(p.ID) >= g.tacSquadCap(p) {
		return false // 분대 한도
	}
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
	if q.Tech > 0 && (!allowedResearch55(p, q.Tech) || p.Techs[q.Tech]) {
		delete(p.Busy, q.Tech)
		return
	}
	if q.Tech < 0 {
		valid := false
		for _, l := range LinesFor(p.Civ) {
			next := p.Tier[l.Key] + 1
			if l.Key == q.Line && next > 0 && next < len(l.Tiers) && l.Tiers[next][0] == -q.Tech && p.Age >= l.Ages[next] {
				valid = true
			}
		}
		if !valid {
			delete(p.Busy, q.Tech)
			return
		}
	}
	delete(p.Busy, q.Tech)
	if g.Time > 1 {
		g.sndAlert(sChime, p.ID)
	}
	id := q.Tech
	if id < 0 {
		// 유닛 업그레이드: 계열 단계 올리고 기존 유닛 교체
		uid := -id
		p.Tier[q.Line]++
		for _, l := range LinesFor(p.Civ) {
			if l.Key != q.Line {
				continue
			}
			for _, e := range g.Ents {
				if e.T == EUnit && e.Owner == p.ID && !e.Dead {
					for ti, t := range l.Tiers {
						if t[0] == e.U.ID && ti < p.Tier[q.Line] {
							e.U = GD.Units[uid]
						}
					}
					if x, ok := sideUpgrade[e.U.ID]; ok && x[0] == uid && GD.Units[x[1]] != nil {
						e.U = GD.Units[x[1]] // 다른 모드(라타 근접·도보 콘니크)도 함께
					}
				}
			}
		}
		g.refreshStats(p)
		if p.ID == g.Human {
			g.msg(serviceName(p.Civ, GD.Units[uid])+" 업그레이드 완료", hexc(0xc0e0a0))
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
