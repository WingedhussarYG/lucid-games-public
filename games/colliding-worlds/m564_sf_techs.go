package main

import (
	"fmt"
	"strings"
)

var (
	selSFFoot = func(u *UnitData) bool {
		return u.Cat == "infantry" || u.Cat == "archer" || u.Cat == "gunner"
	}
	selSFVeh = func(u *UnitData) bool {
		return u.Cat == "vehicle" || u.Cat == "cavalry" || u.Cat == "horsearcher" || u.Cat == "siege" || u.Cat == "camel" || u.Cat == "elephant"
	}
	selSFAir    = func(u *UnitData) bool { return u.Cat == "air" }
	selSFMedic  = func(u *UnitData) bool { return u.Cat == "medic" }
	selSFMount  = func(u *UnitData) bool { return u.Cat == "cavalry" || u.Cat == "horsearcher" || u.Cat == "vehicle" }
	selSFCaster = func(u *UnitData) bool { return u.Cat == "monk" }
)

type sfTechSpec struct {
	id      int
	bld     BKind
	age     int
	req     int
	name    string
	desc    string
	cost    Cost
	time    float64
	apply   func(g *Game, p *Player)
	defTune func(k BKind, s *Stats)
}

var sfTechSpecs = []sfTechSpec{

	{id: 70001, bld: BTownCenter, age: 0, name: "작업 장비 개량", desc: "일꾼 체력 +15, 방어 +1/+2.", cost: Cost{F: 100}, time: 25,
		apply: eco(func(p *Player) { p.mod(selVil, "hp", 15); p.mod(selVil, "ma", 1); p.mod(selVil, "pa", 2) })},
	{id: 70002, bld: BTownCenter, age: 1, name: "반중력 운반대", desc: "일꾼 이동 속도 +10%, 운반량 +25%.", cost: Cost{F: 175, W: 50}, time: 40,
		apply: eco(func(p *Player) { p.mul(selVil, "spd", 1.1); p.mul(selVil, "carry", 1.25) })},
	{id: 70003, bld: BTownCenter, age: 2, req: 70002, name: "고급 반중력 운반대", desc: "일꾼 이동 속도 +10%, 운반량 +40%.", cost: Cost{F: 250, W: 150}, time: 60,
		apply: eco(func(p *Player) { p.mul(selVil, "spd", 1.1); p.mul(selVil, "carry", 1.4) })},

	{id: 70010, bld: BMill, age: 1, name: "수경 재배", desc: "농장 식량 +75.", cost: Cost{F: 75, W: 75}, time: 20, apply: eco(func(p *Player) { p.Eco.FarmFood += 75 })},
	{id: 70011, bld: BMill, age: 2, req: 70010, name: "유전자 개량 작물", desc: "농장 식량 +125, 운반 +1.", cost: Cost{F: 125, W: 125}, time: 50,
		apply: eco(func(p *Player) { p.Eco.FarmFood += 125; p.Eco.CarryBonus += 1 })},
	{id: 70012, bld: BMill, age: 3, req: 70011, name: "합성 단백질 배양", desc: "농장 식량 +175.", cost: Cost{F: 250, W: 250}, time: 70, apply: eco(func(p *Player) { p.Eco.FarmFood += 175 })},

	{id: 70020, bld: BLumber, age: 1, name: "진동 절단기", desc: "섬유 채집 +20%.", cost: Cost{F: 100, W: 50}, time: 25, apply: eco(func(p *Player) { p.Eco.Gather[RWood] *= 1.2 })},
	{id: 70021, bld: BLumber, age: 2, req: 70020, name: "분자 분해기", desc: "섬유 채집 +20%.", cost: Cost{F: 150, W: 100}, time: 50, apply: eco(func(p *Player) { p.Eco.Gather[RWood] *= 1.2 })},
	{id: 70022, bld: BLumber, age: 3, req: 70021, name: "섬유 압축 정제", desc: "섬유 채집 +10%.", cost: Cost{F: 250, W: 150}, time: 60, apply: eco(func(p *Player) { p.Eco.Gather[RWood] *= 1.1 })},

	{id: 70030, bld: BMining, age: 1, name: "에테르 채굴 레이저", desc: "에테르 채집 +15%.", cost: Cost{F: 100, W: 75}, time: 30, apply: eco(func(p *Player) { p.Eco.Gather[RGold] *= 1.15 })},
	{id: 70031, bld: BMining, age: 2, req: 70030, name: "에테르 수정 정제", desc: "에테르 채집 +15%.", cost: Cost{F: 200, W: 150}, time: 75, apply: eco(func(p *Player) { p.Eco.Gather[RGold] *= 1.15 })},
	{id: 70032, bld: BMining, age: 1, name: "광석 굴착 드릴", desc: "광석 채집 +15%.", cost: Cost{F: 100, W: 75}, time: 30, apply: eco(func(p *Player) { p.Eco.Gather[RStone] *= 1.15 })},
	{id: 70033, bld: BMining, age: 2, req: 70032, name: "광석 정련로", desc: "광석 채집 +15%.", cost: Cost{F: 200, W: 150}, time: 75, apply: eco(func(p *Player) { p.Eco.Gather[RStone] *= 1.15 })},

	{id: 70040, bld: BBlacksmith, age: 1, name: "보병 무기 개량 1", desc: "보병 공격 +1.", cost: Cost{F: 150, G: 50}, time: 40, apply: eco(func(p *Player) { p.mod(selSFFoot, "atk", 1) })},
	{id: 70041, bld: BBlacksmith, age: 2, req: 70040, name: "보병 무기 개량 2", desc: "보병 공격 +1.", cost: Cost{F: 250, G: 150}, time: 55, apply: eco(func(p *Player) { p.mod(selSFFoot, "atk", 1) })},
	{id: 70042, bld: BBlacksmith, age: 3, req: 70041, name: "보병 무기 개량 3", desc: "보병 공격 +2.", cost: Cost{F: 350, G: 250}, time: 70, apply: eco(func(p *Player) { p.mod(selSFFoot, "atk", 2) })},
	{id: 70043, bld: BBlacksmith, age: 1, name: "보병 장갑 1", desc: "보병 방어 +1/+1.", cost: Cost{F: 100, G: 50}, time: 40, apply: eco(func(p *Player) { p.mod(selSFFoot, "ma", 1); p.mod(selSFFoot, "pa", 1) })},
	{id: 70044, bld: BBlacksmith, age: 2, req: 70043, name: "보병 장갑 2", desc: "보병 방어 +1/+1.", cost: Cost{F: 200, G: 100}, time: 55, apply: eco(func(p *Player) { p.mod(selSFFoot, "ma", 1); p.mod(selSFFoot, "pa", 1) })},
	{id: 70045, bld: BBlacksmith, age: 3, req: 70044, name: "보병 장갑 3", desc: "보병 방어 +1/+2.", cost: Cost{F: 300, G: 200}, time: 70, apply: eco(func(p *Player) { p.mod(selSFFoot, "ma", 1); p.mod(selSFFoot, "pa", 2) })},
	{id: 70046, bld: BBlacksmith, age: 1, name: "차량 무기 개량 1", desc: "기승·차량·보행기·포병 공격 +1.", cost: Cost{W: 100, G: 100}, time: 40, apply: eco(func(p *Player) { p.mod(selSFVeh, "atk", 1) })},
	{id: 70047, bld: BBlacksmith, age: 2, req: 70046, name: "차량 무기 개량 2", desc: "기승·차량·보행기·포병 공격 +1.", cost: Cost{W: 200, G: 150}, time: 55, apply: eco(func(p *Player) { p.mod(selSFVeh, "atk", 1) })},
	{id: 70048, bld: BBlacksmith, age: 3, req: 70047, name: "차량 무기 개량 3", desc: "기승·차량·보행기·포병 공격 +2.", cost: Cost{W: 300, G: 250}, time: 70, apply: eco(func(p *Player) { p.mod(selSFVeh, "atk", 2) })},
	{id: 70049, bld: BBlacksmith, age: 1, name: "차량 장갑 1", desc: "기승·차량 방어 +1/+1.", cost: Cost{W: 100, G: 100}, time: 40, apply: eco(func(p *Player) { p.mod(selSFVeh, "ma", 1); p.mod(selSFVeh, "pa", 1) })},
	{id: 70050, bld: BBlacksmith, age: 2, req: 70049, name: "차량 장갑 2", desc: "기승·차량 방어 +1/+1.", cost: Cost{W: 200, G: 150}, time: 55, apply: eco(func(p *Player) { p.mod(selSFVeh, "ma", 1); p.mod(selSFVeh, "pa", 1) })},
	{id: 70051, bld: BBlacksmith, age: 3, req: 70050, name: "차량 장갑 3", desc: "기승·차량 방어 +1/+2.", cost: Cost{W: 300, G: 250}, time: 70, apply: eco(func(p *Player) { p.mod(selSFVeh, "ma", 1); p.mod(selSFVeh, "pa", 2) })},

	{id: 70060, bld: BAirbase, age: 2, name: "항공 엔진 개량", desc: "공중 유닛 이동 속도 +15%.", cost: Cost{W: 150, G: 150}, time: 50, apply: eco(func(p *Player) { p.mul(selSFAir, "spd", 1.15) })},
	{id: 70061, bld: BAirbase, age: 2, name: "항공 무장 개량", desc: "공중 유닛 공격 +2.", cost: Cost{W: 200, G: 150}, time: 55, apply: eco(func(p *Player) { p.mod(selSFAir, "atk", 2) })},
	{id: 70062, bld: BAirbase, age: 3, req: 70061, name: "항공 장갑 개량", desc: "공중 유닛 체력 +15%, 원거리 방어 +2.", cost: Cost{W: 300, G: 250}, time: 70,
		apply: eco(func(p *Player) { p.mul(selSFAir, "hp", 1.15); p.mod(selSFAir, "pa", 2) })},
	{id: 70063, bld: BAirbase, age: 3, name: "공대공 유도탄", desc: "공중 유닛의 공중 공격 +4.", cost: Cost{W: 250, G: 300}, time: 60, apply: eco(func(p *Player) { p.mod(selSFAir, "vs40", 4) })},

	{id: 70070, bld: BBarracks, age: 2, name: "강습 훈련", desc: "보병 이동 속도 +10%.", cost: Cost{F: 175, G: 50}, time: 40, apply: eco(func(p *Player) { p.mul(selSFFoot, "spd", 1.1) })},
	{id: 70071, bld: BBarracks, age: 3, name: "결전 훈령", desc: "보병 체력 +10.", cost: Cost{F: 300, G: 200}, time: 60, apply: eco(func(p *Player) { p.mod(selSFFoot, "hp", 10) })},
	{id: 70072, bld: BStable, age: 2, name: "강화 동력원", desc: "기승·차량 이동 속도 +10%.", cost: Cost{F: 150, W: 100}, time: 50, apply: eco(func(p *Player) { p.mul(selSFMount, "spd", 1.1) })},
	{id: 70073, bld: BStable, age: 3, name: "복합 장갑판", desc: "기승·차량 체력 +15%.", cost: Cost{W: 250, G: 200}, time: 60, apply: eco(func(p *Player) { p.mul(selSFMount, "hp", 1.15) })},
	{id: 70074, bld: BSiege, age: 3, name: "포병 사거리 연장", desc: "포병 사거리 +1, 건물 피해 +10.", cost: Cost{W: 300, G: 250}, time: 60,
		apply: eco(func(p *Player) { p.mod(selSiege, "rng", 1); p.mod(selSiege, "vs21", 10) })},

	{id: 70080, bld: BUniversity, age: 2, name: "정밀 조준 장치", desc: "원거리 공격이 움직이는 목표를 미리 겨눕니다. 명중 +15.", cost: Cost{W: 200, G: 175}, time: 50,
		apply: eco(func(p *Player) { p.Techs[93] = true; p.mod(nil, "acc", 15) })},
	{id: 70081, bld: BUniversity, age: 2, name: "방어 시설 강화 1", desc: "방어 시설 체력 +25%, 공격 +2.", cost: Cost{F: 100, S: 250}, time: 60, apply: eco(func(p *Player) {}),
		defTune: func(k BKind, s *Stats) { s.HP *= 1.25; s.Atk += 2; s.Attacks[clsPierce] += 2 }},
	{id: 70082, bld: BUniversity, age: 3, req: 70081, name: "방어 시설 강화 2", desc: "방어 시설 체력 +25%, 공격 +3.", cost: Cost{F: 200, S: 400}, time: 75, apply: eco(func(p *Player) {}),
		defTune: func(k BKind, s *Stats) { s.HP *= 1.25; s.Atk += 3; s.Attacks[clsPierce] += 3 }},
	{id: 70083, bld: BUniversity, age: 2, name: "표적 추적기", desc: "방어 시설·사령부·요새 사거리 +1.", cost: Cost{W: 150, G: 100}, time: 40, apply: eco(func(p *Player) {}),
		defTune: func(k BKind, s *Stats) { s.Rng++; s.LOS++ }},
	{id: 70084, bld: BUniversity, age: 2, name: "조립식 공법", desc: "건설 속도 +20%.", cost: Cost{F: 200, W: 100}, time: 40, apply: eco(func(p *Player) { p.Eco.BuildSpeed += 0.2 })},
	{id: 70085, bld: BUniversity, age: 3, name: "보호막 발생기", desc: "모든 건물 체력 +10%, 방어 +1/+1.", cost: Cost{W: 250, G: 250}, time: 60, apply: eco(func(p *Player) {}),
		defTune: func(k BKind, s *Stats) {
			s.HP *= 1.1
			s.MA++
			s.PA++
			s.Armors[clsMelee]++
			s.Armors[clsPierce]++
		}},
	{id: 70086, bld: BUniversity, age: 2, name: "의료 장비 개량", desc: "메딕 치료 속도 +50%, 체력 +20.", cost: Cost{F: 150, G: 150}, time: 40,
		apply: eco(func(p *Player) { p.mod(selSFMedic, "hp", 20); p.mul(selSFMedic, "work", 1.5) })},

	{id: 70090, bld: BDock, age: 2, name: "선체 강화", desc: "배 원거리 방어 +1.", cost: Cost{W: 150, G: 150}, time: 50, apply: eco(func(p *Player) { p.mod(selShip, "pa", 1) })},
	{id: 70091, bld: BDock, age: 3, req: 70090, name: "고급 추진기", desc: "배 원거리 방어 +1, 이동 속도 +15%.", cost: Cost{W: 300, G: 300}, time: 60,
		apply: eco(func(p *Player) { p.mod(selShip, "pa", 1); p.mul(selShip, "spd", 1.15) })},

	{id: 70095, bld: BMonastery, age: 2, name: "정신 집중", desc: "능력자 체력 +15.", cost: Cost{G: 120}, time: 30, apply: eco(func(p *Player) { p.mod(selSFCaster, "hp", 15) })},
	{id: 70096, bld: BMonastery, age: 2, name: "질주", desc: "능력자 이동 속도 +15%.", cost: Cost{G: 100}, time: 30, apply: eco(func(p *Player) { p.mul(selSFCaster, "spd", 1.15) })},

	{id: 70098, bld: BMarket, age: 1, name: "은하 교역로", desc: "화물 유닛 이동 속도 +20%.", cost: Cost{F: 100, W: 75}, time: 40, apply: eco(func(p *Player) { p.Eco.TradeSpd = 1.2 })},
}

var sfTechDefs []TechDef

func addSFTechs() {
	if len(sfTechDefs) > 0 {
		return
	}
	for _, t := range sfTechSpecs {
		GD.Techs[t.id] = &TechData{ID: t.id, Name: t.name, Int: "NIBO", Cost: t.cost, Time: t.time, Desc: t.desc}
		d := TechDef{ID: t.id, Bld: t.bld, Age: t.age, Req: t.req, Apply: t.apply}
		sfTechDefs = append(sfTechDefs, d)
	}
	techDefs = append(techDefs, sfTechDefs...)
	sfAIPrio()
	for i := range techDefs {
		techByID[techDefs[i].ID] = &techDefs[i]
	}
}

func sfBuildingTweaks(p *Player, k BKind, s *Stats) {
	if sfOf(p.Civ) == nil {
		return
	}
	def := sfBldShoots(k) || k == BTownCenter || k == BCastle || k == BTower
	if p.Eco.DefHP != 0 && sfBldShoots(k) {
		s.HP *= 1 + p.Eco.DefHP
	}
	for _, t := range sfTechSpecs {
		if t.defTune == nil || !p.Techs[t.id] {
			continue
		}
		if t.id == 70085 || def {
			if s.Attacks == nil {
				s.Attacks = map[int]float64{}
			}
			t.defTune(k, s)
		}
	}
}

func addSFFactionTechs(f *SFFaction) {
	ageNeed := map[int]bool{}
	for _, ids := range f.AgeReq {
		for _, id := range ids {
			ageNeed[id] = true
		}
	}
	for _, t := range f.Techs {
		if GD.Techs[t.ID] != nil {
			continue
		}
		t := t
		GD.Techs[t.ID] = &TechData{ID: t.ID, Name: t.Name, Int: "NIBO", Cost: t.Cost, Time: t.Time, Desc: t.Desc}
		techDefs = append(techDefs, TechDef{ID: t.ID, Bld: t.Bld, Age: t.Age, Req: t.Req, Apply: func(g *Game, p *Player) {
			for _, b := range t.Bonus {
				sfParseBonus(f, p, b)
			}
		}})
		aiTechPrio[t.ID] = ternInt(ageNeed[t.ID], 1, 11)
	}
	for i := range techDefs {
		techByID[techDefs[i].ID] = &techDefs[i]
	}
}

func sfAgeReq(p *Player) string {
	f := p.Civ.SF
	if f == nil {
		return ""
	}
	miss := ""
	for _, id := range f.AgeReq[p.Age+1] {
		if p.Techs[id] {
			continue
		}
		if miss != "" {
			miss += "\n"
		}
		// "건물에서 연구명 연구": which building does the required research
		if bn := sfTechBldName(p, id); bn != "" {
			miss += fmt.Sprintf("%s에서 %s 연구가 필요", bn, techNameFor(p, id))
		} else {
			miss += fmt.Sprintf("%s 연구 필요", techNameFor(p, id))
		}
	}
	return miss
}

func sfTechBldName(p *Player, id int) string {
	if t := techByID[id]; t != nil {
		return bldNameFor(p, t.Bld)
	}
	return ""
}

func sfAgeReqOf(p *Player, id int) int {
	if p.Civ.SF == nil {
		return -1
	}
	for lv, ids := range p.Civ.SF.AgeReq {
		for _, x := range ids {
			if x == id {
				return lv
			}
		}
	}
	return -1
}

func (g *Game) sfAgeUpDesc(p *Player) string {
	f := p.Civ.SF
	next := p.Age + 1
	var lines []string
	reqs := f.AgeReq[next]
	if len(reqs) == 0 {
		lines = append(lines, "필요 연구: 없음")
	}
	for _, id := range reqs {
		st := "미완료"
		switch {
		case p.Techs[id]:
			st = "완료"
		case p.Busy[id]:
			st = "연구 중"
		}
		bn := sfTechBldName(p, id)
		if t := techByID[id]; t != nil && !p.Techs[id] && !p.Busy[id] &&
			g.count(p.ID, func(e *Ent) bool { return e.T == EBuilding && e.BK == t.Bld && e.Built }) == 0 {
			st = fmt.Sprintf("미완료, %s 먼저 짓기", bn)
		}
		lines = append(lines, fmt.Sprintf("필요 연구: %s에서 %s 연구 — %s", bn, techNameFor(p, id), st))
	}
	have := map[BKind]bool{}
	for _, e := range g.Kuli {
		if e.T == EBuilding && e.Owner == p.ID && e.Built && !e.Dead {
			have[e.BK] = true
		}
	}
	n := 0
	var names []string
	for _, k := range ageNeedKinds(p) {
		if !p.Civ.HasBuilding(sfBldData(k)) {
			continue
		}
		if have[k] {
			n++
			names = append(names, fmt.Sprintf("%s(있음)", bldNameFor(p, k)))
		} else {
			names = append(names, bldNameFor(p, k))
		}
	}
	lines = append(lines, fmt.Sprintf("필요 건물 2개 (지음 %d개): %s", min(n, 2), strings.Join(names, ", ")))
	if p.Age == 2 && p.Civ.HasBuilding(sfBldData(BCastle)) {
		lines = append(lines, fmt.Sprintf("또는 %s 하나", bldNameFor(p, BCastle)))
	}
	return strings.Join(lines, "\n")
}
