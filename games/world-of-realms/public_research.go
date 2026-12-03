package main

import "strings"

const (
	fieldCivic = iota
	fieldFieldwork
	fieldFortress
	fieldTransport
	fieldSupply
)

type publicStudy struct {
	id, field, stage, age int
	building              BKind
	name, effect          string
	fee                   Cost
	seconds               float64
	apply                 func(*Player)
}

var publicStudies = []publicStudy{
	{97200, 0, 0, 0, BTownCenter, "작업반 등록", "주민의 운반량 +2", Cost{F: 85, W: 28}, 32, func(p *Player) { p.Eco.CarryBonus += 2 }},
	{97201, 0, 1, 1, BMarket, "창고 표찰", "교역 속도 +8%", Cost{W: 100, G: 60}, 42, func(p *Player) { p.Eco.TradeSpd *= 1.08 }},
	{97210, 1, 0, 1, BMill, "물길 측량", "식량 채집 속도 +7%", Cost{F: 80, W: 65}, 38, func(p *Player) { p.Eco.Gather[RFood] *= 1.07 }},
	{97211, 1, 1, 2, BLumber, "순환 벌채구", "목재 채집 속도 +11%", Cost{F: 140, G: 75}, 56, func(p *Player) { p.Eco.Gather[RWood] *= 1.11 }},
	{97212, 1, 2, 3, BMill, "수로 관리인", "경작지당 식량 +108", Cost{W: 235, G: 145}, 85, func(p *Player) { p.Eco.FarmFood += 108 }},
	{97220, 2, 0, 1, BBarracks, "야간 초번", "보병 시야 +2", Cost{F: 70, W: 85}, 36, func(p *Player) { p.mod(selInf, "los", 2) }},
	{97221, 2, 1, 2, BBlacksmith, "수비 공방", "건물 체력 +12%", Cost{S: 85, G: 110}, 55, func(p *Player) { p.Eco.BldHP += .12 }},
	{97222, 2, 2, 3, BCastle, "교대 수비대", "보병 체력 +14%", Cost{F: 210, S: 125, G: 60}, 78, func(p *Player) { p.mul(selInf, "hp", 1.14) }},
	{97230, 3, 0, 1, BMarket, "역참 교대표", "주민 이동 속도 +6%", Cost{F: 96, W: 45}, 38, func(p *Player) { p.mul(selVil, "spd", 1.06) }},
	{97231, 3, 1, 2, BDock, "조수 항로표", "선박 이동 속도 +9%", Cost{W: 115, G: 95}, 48, func(p *Player) { p.mul(selShip, "spd", 1.09) }},
	{97232, 3, 2, 3, BMarket, "대상 호송로", "교역 속도 +17%", Cost{W: 180, G: 145}, 83, func(p *Player) { p.Eco.TradeSpd *= 1.17 }},
	{97240, 4, 0, 1, BBarracks, "행군 보급표", "보병 이동 속도 +6%", Cost{F: 96, G: 40}, 34, func(p *Player) { p.mul(selInf, "spd", 1.06) }},
	{97241, 4, 1, 2, BMarket, "규격 짐틀", "주민의 운반량 +4", Cost{W: 125, G: 65}, 58, func(p *Player) { p.Eco.CarryBonus += 4 }},
	{97242, 4, 2, 3, BBarracks, "야전 취사대", "보병 양성 속도 +18%", Cost{F: 205, W: 140}, 79, func(p *Player) { p.Eco.TrainSpeed[BBarracks] *= 1.18 }},
}

func publicFields(c *CivData) (int, int) {
	switch {
	case strings.Contains(" norse denmark rusnorse nusantara tamil portugal phoenicia carthage knossos dongwu comuni castile nihon Sogdians ", " "+c.Key+" "):
		return fieldTransport, fieldSupply
	case strings.Contains(" maghreb caliphate ulus hunnic khitan_liao timurid hungary kipchaks jurchen_jin eranshahr achaemenid paurava Parthians bulgaria arauco ", " "+c.Key+" "):
		return fieldSupply, fieldTransport
	case strings.Contains(" gaels gothia francia roma reich heptarchy england eastrome georgia armenia goguryeo caowei ashur hatti shuhan bohemia tawantin silla ", " "+c.Key+" "):
		return fieldFortress, fieldFieldwork
	default:
		return fieldFieldwork, fieldFortress
	}
}
func configurePublicResearch() {
	for _, s := range publicStudies {
		GD.Techs[s.id] = &TechData{ID: s.id, Name: s.name, Desc: s.effect, Cost: s.fee, Time: s.seconds}
	}
	for _, c := range GD.Civs {
		civBonuses58[c.Key] = publicBonus(c)
		describeCiv58(c)
		primary, other := publicFields(c)
		thumbRing := c.HasTech(437)
		c.techSet = map[int]bool{101: true, 102: true, 103: true, 47: true, 64: true}
		for _, heritage := range c.UT {
			if GD.Techs[heritage.ID] != nil {
				c.techSet[heritage.ID] = true
			}
		}
		if thumbRing {
			c.techSet[437] = true
		}
		for _, s := range publicStudies {
			if s.field == 0 || s.field == primary || s.field == other && s.stage < 2 {
				c.techSet[s.id] = true
			}
		}
		for i := range c.UU {
			if k, ok := uuKindKo[c.UU[i].Kind]; ok {
				c.UU[i].Kind = k
			}
		}
		syncCiv57(c)
	}
}

// uuKindKo: 고유 유닛 분류에 남은 영어 표기를 화면용 한국어로 바꾼다.
var uuKindKo = map[string]string{"infantry": "보병", "cavalry": "기병", "archer": "궁병", "elephant": "코끼리 부대", "camel": "낙타병", "ship": "전투선"}

func publicPrerequisite(p *Player, id int) int {
	for _, s := range publicStudies {
		if s.id == id && s.stage == 2 {
			_, side := publicFields(p.Civ)
			other := 97200 + 10*side
			if !p.Techs[other] {
				return other
			}
		}
	}
	return 0
}
func publicStudyDefs() []TechDef {
	var result []TechDef
	for _, s := range publicStudies {
		req := 97200
		if s.id == 97200 {
			req = 0
		} else if s.stage > 0 {
			req = s.id - 1
		}
		result = append(result, TechDef{ID: s.id, Bld: s.building, Age: s.age, Req: req, Apply: eco(s.apply)})
	}
	return result
}
