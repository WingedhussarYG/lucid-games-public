package main

import "math"

const (
	krabiID            = 95200
	krabiEliteID       = 95201
	elephantGunID      = 95202
	elephantGunEliteID = 95203
	sanghaID           = 95204
	chaturongTech      = 95210
	royalElephantTech  = 95211
)

func addSiam() {
	siamArchitecture52()
	base := GD.CivByKey["irrawaddy"]
	c := *base
	c.Key, c.Name, c.DLC, c.Type = "siam_realm", "아유타야 왕국", "역사 확장", "코끼리·경제·방어 문명"
	c.Art = "ayutthaya"
	c.Index = len(GD.Civs)
	c.Ancient = AncientNone
	c.unitSet = map[int]bool{}
	for id, on := range base.unitSet {
		c.unitSet[id] = on
	}
	for _, u := range base.UU {
		delete(c.unitSet, u.ID)
		delete(c.unitSet, u.Elite)
	}
	c.techSet = map[int]bool{}
	for id, on := range base.techSet {
		c.techSet[id] = on
	}
	for _, ut := range base.UT {
		delete(c.techSet, ut.ID)
	}
	c.bldSet = map[int]bool{}
	for id, on := range base.bldSet {
		c.bldSet[id] = on
	}
	c.Bonuses = []string{"경작지 식량 +150.", "방앗간·경작지·중심 회당의 목재 비용을 같은 양의 식량으로 지불합니다.", "코끼리 금 비용 -15%.", "건물 체력 +15%."}
	c.Team = "고깃배 작업 속도 +10%."
	c.Wonder.Name, c.Wonder.Recipe, c.Wonder.Verified = "왓 마하탓 (아유타야)", "wat_mahathat", true
	c.UU = []CivUU{{ID: krabiID, Elite: krabiEliteID, Name: "크라비-크라봉 전사", Kind: "보병"}}
	c.UT = []CivUT{{ID: chaturongTech, Name: "사군 진법", Effect: "크라비-크라봉 전사 곁의 아군 코끼리가 받는 피해 -20%."}, {ID: royalElephantTech, Name: "왕실 코끼리대", Effect: "코끼리 체력 +20%, 승가 치유 속도 +25%."}}
	for _, id := range []int{krabiID, krabiEliteID, elephantGunID, elephantGunEliteID, sanghaID, 873, 875, 1132, 1134, 5, 36, 1105} {
		c.unitSet[id] = true
	}
	for _, id := range []int{435, 39, 437, chaturongTech, royalElephantTech, 47, 233, 319, 441} {
		c.techSet[id] = true
	}
	for _, id := range []int{569, 588, 691} {
		delete(c.unitSet, id)
	}
	c.Units = nil
	for id := range c.unitSet {
		c.Units = append(c.Units, id)
	}
	c.Techs = nil
	for id := range c.techSet {
		c.Techs = append(c.Techs, id)
	}
	GD.Civs = append(GD.Civs, &c)
	GD.CivByKey[c.Key] = &c
	clone := func(id, from int, name, in string) *UnitData {
		u := *GD.Units[from]
		u.ID, u.Name, u.Int = id, name, in
		u.Attacks = append([][2]int(nil), u.Attacks...)
		u.Armors = append([][2]int(nil), u.Armors...)
		GD.Units[id] = &u
		return &u
	}
	u := clone(krabiID, 77, "크라비-크라봉 전사", "KRABI")
	u.HP, u.Atk, u.Spd, u.Reload, u.MA, u.PA = 65, 9, 1.25, 1.8, 1, 1
	u.Cost = Cost{F: 55, G: 25}
	u.Time = 18
	u.Attacks = [][2]int{{4, 9}, {21, 2}}
	u.Armors = [][2]int{{4, 1}, {3, 1}, {1, 0}, {19, 0}, {31, 0}}
	u.Desc = "빠른 쌍검 보병. 반경 4칸 내 적 유닛의 이동 속도·공격 속도·공격력 -10%. 여러 전사의 효과는 중첩되지 않습니다."
	u = clone(krabiEliteID, krabiID, "숙련 크라비-크라봉 전사", "EKRABI")
	u.HP, u.Atk = 80, 12
	u.Attacks = [][2]int{{4, 12}, {21, 3}}
	GD.Upgrades[krabiEliteID] = &UpgradeData{Cost: Cost{F: 700, G: 500}, Time: 60}
	u = clone(elephantGunID, 873, "코끼리 화승총병", "ELEPHANTARQUEBUSIER")
	u.HP, u.Atk, u.Rng, u.Reload, u.Acc, u.Spd = 230, 16, 5, 3.45, 65, .8
	u.Cost = Cost{F: 110, G: 85}
	u.Time = 30
	u.Attacks = [][2]int{{3, 16}, {1, 6}}
	u.Cat = "horsearcher"
	u.Desc = "코끼리 등에 화승총 사수를 태운 기병양성소 유닛. 보병에 강하고 창병과 성직자에 약합니다."
	u = clone(elephantGunEliteID, elephantGunID, "숙련 코끼리 화승총병", "EELEPHANTARQUEBUSIER")
	u.HP, u.Atk = 280, 20
	u.Attacks = [][2]int{{3, 20}, {1, 8}}
	GD.Upgrades[elephantGunEliteID] = &UpgradeData{Cost: Cost{F: 900, G: 600}, Time: 70}
	u = clone(sanghaID, 125, "승가 코끼리", "SANGHA")
	u.HP, u.Spd = 100, .8
	u.Cost = Cost{F: 100, G: 130}
	u.Time = 45
	u.Desc = "코끼리를 탄 승려. 아군 치유·전향·유물 운반이 가능하며 기병양성소에서 양성합니다."
	genericLines = append(genericLines, Line{Key: "elephantgun", Bld: BStable, Tiers: [][]int{{elephantGunID}, {elephantGunEliteID}}, Ages: []int{2, 3}}, Line{Key: "sangha", Bld: BStable, Tiers: [][]int{{sanghaID}}, Ages: []int{3}})
	for _, d := range []struct {
		id         int
		name, desc string
		cost       Cost
	}{{chaturongTech, "사군 진법", c.UT[0].Effect, Cost{F: 400, G: 250}}, {royalElephantTech, "왕실 코끼리대", c.UT[1].Effect, Cost{F: 700, G: 500}}} {
		GD.Techs[d.id] = &TechData{ID: d.id, Name: d.name, Int: d.name, Desc: d.desc, Cost: d.cost, Time: 60}
	}
	utEffects[chaturongTech] = func(g *Game, p *Player) {}
	utEffects[royalElephantTech] = func(g *Game, p *Player) { p.mul(siamElephant, "hp", 1.2) }
	unitKeys["krabi"], unitKeys["elephantgun"], unitKeys["sangha"] = krabiID, elephantGunID, sanghaID
}
func siamElephant(u *UnitData) bool {
	return u.Cat == "elephant" || u.ID == elephantGunID || u.ID == elephantGunEliteID || u.ID == sanghaID || u.ID == 873 || u.ID == 875
}
func isKrabi(u *UnitData) bool { return u != nil && (u.ID == krabiID || u.ID == krabiEliteID) }

// 공간 그리드로 주변만 검사한다. 감속을 공유 Stats 캐시에 기록하지 않는다.
func (g *Game) krabiDebuff(e *Ent) float64 {
	if e == nil || e.T != EUnit || e.In != 0 {
		return 1
	}
	hit := false
	g.near(e.X, e.Y, 4, func(o *Ent) bool {
		if !o.Dead && o.T == EUnit && o.In == 0 && isKrabi(o.U) && g.P[o.Owner].Enemy(e.Owner) && math.Hypot(o.X-e.X, o.Y-e.Y) <= 4 {
			hit = true
			return true
		}
		return false
	})
	if hit {
		return .9
	}
	return 1
}
func (g *Game) siamProtection(e *Ent) float64 {
	if e == nil || e.U == nil || !siamElephant(e.U) || !g.P[e.Owner].Techs[chaturongTech] {
		return 1
	}
	hit := false
	g.near(e.X, e.Y, 4, func(o *Ent) bool {
		if !o.Dead && o.In == 0 && isKrabi(o.U) && g.Allied(o.Owner, e.Owner) && math.Hypot(o.X-e.X, o.Y-e.Y) <= 4 {
			hit = true
			return true
		}
		return false
	})
	if hit {
		return .8
	}
	return 1
}

// 발사 순간 공격력 약화를 기록해 사수가 죽어도 날아간 화살의 성질을 보존한다.
func (g *Game) attackSnapshot(e *Ent, st *Stats) *Stats {
	if st.DebuffSnapshot {
		return st
	}
	st = g.attack57(e, st)
	c := *st
	c.DebuffSnapshot = true
	f := g.krabiDebuff(e)
	if f != 1 {
		c.Atk *= f
		c.Attacks = map[int]float64{}
		for k, v := range st.Attacks {
			c.Attacks[k] = v * f
		}
	}
	return &c
}

func (g *Game) siamFishingTeam52(p *Player) bool {
	for _, q := range g.P {
		if !q.Defeated && q.Civ.Key == "siam_realm" && g.Allied(p.ID, q.ID) {
			return true
		}
	}
	return false
}
