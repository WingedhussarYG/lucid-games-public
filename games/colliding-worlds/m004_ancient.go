package main

import (
	"sort"
	"strings"
)

const (
	AncientNone = iota
	AncientBoth
	AncientOnly
)

var ancientAges = []string{"석기 시대", "도구 시대", "청동기 시대", "철기 시대"}

func (p *Player) AgeName(a int) string {
	a = clampi(a, 0, 3)
	if p != nil && p.Civ != nil && p.Civ.SF != nil {
		return sfAgeName(p.Civ.SF, a)
	}
	if p != nil && p.Civ != nil && p.Civ.Ancient != AncientNone {
		return ancientAges[a]
	}
	return GD.Ages[a]
}

const (
	aClub = 9201 + iota
	aAxe
	aShortSword
	aLongSword
	aLegion
	aHoplite
	aPhalanx
	aCenturion
	aSlinger
	aSlinger2
	aBowman
	aImpBowman
	aCompBowman
	aHorseArcher
	aHeavyHorseArcher
	aEleArcher
	aEleArcher2
	aScout
	aCavalry
	aHeavyCavalry
	aCataphract
	aCamel
	aCamel2
	aWarEle
	aArmorEle
	aChariot
	aScythe
	aChariotArcher
	aStoneThrower
	aCatapult
	aHeavyCatapult
	aBallista
	aHelepolis
	aPriest
	aScoutShip
	aWarGalley
	aTrireme
	aCatTrireme
	aJuggernaut
	aFireGalley
	aFireGalley2
)

const (
	aUndying = 9250 + iota
	aUndyingE
	aEpibatai
	aEpibataiE
	aLodage
	aLodageE
	aHetairoi
	aHetairoiE
	aRhomphaia
	aRhomphaiaE
	aPauravaEle
	aPauravaEleE
)

type ancUnitDef struct {
	id, base   int
	name, int_ string
	cat        string
	hp, atk    float64
	ma, pa     float64
	rng, spd   float64
	cost       Cost
	bonus      [][2]int
	armor      [][2]int
	desc       string
}

var ancUnitDefs = []ancUnitDef{
	{id: aClub, base: 74, name: "곤봉 전사", int_: "A_CLUB", hp: 40, atk: 3, cost: Cost{F: 50}, desc: "석기 시대의 곤봉 전사. 싸고 빠르게 모을 수 있습니다."},
	{id: aAxe, base: 75, name: "도끼 전사", int_: "A_AXE", hp: 50, atk: 5, cost: Cost{F: 50}, desc: "돌·청동 도끼를 든 전사. 곤봉 전사보다 단단합니다."},
	{id: aShortSword, base: 77, name: "단검 보병", int_: "A_SSWD", hp: 60, atk: 8, ma: 1, pa: 1, desc: "청동 단검과 방패를 든 보병. 건물을 잘 부숩니다."},
	{id: aLongSword, base: 473, name: "장검 보병", int_: "A_LSWD", hp: 70, atk: 11, ma: 2, pa: 1, desc: "철검을 든 보병."},
	{id: aLegion, base: 567, name: "군단 보병", int_: "A_LEGN", hp: 85, atk: 13, ma: 2, pa: 2, desc: "철기 시대 최강의 검 보병."},
	{id: aHoplite, base: 77, name: "호플리테스", int_: "A_HOPL", hp: 90, atk: 7, ma: 3, pa: 1, spd: 0.85, cost: Cost{F: 60, G: 40}, bonus: [][2]int{{8, 6}, {30, 4}, {5, 6}}, armor: [][2]int{{27, 0}}, desc: "큰 둥근 방패와 창을 든 중장 보병. 근접전과 기병에 강하고 활에 약합니다."},
	{id: aPhalanx, base: 77, name: "팔랑크스", int_: "A_PHAL", hp: 120, atk: 9, ma: 4, pa: 1, spd: 0.85, cost: Cost{F: 60, G: 40}, bonus: [][2]int{{8, 8}, {30, 6}, {5, 8}}, armor: [][2]int{{27, 0}}, desc: "밀집 대형으로 싸우는 장창 보병."},
	{id: aCenturion, base: 77, name: "백인대장", int_: "A_CENT", hp: 160, atk: 11, ma: 5, pa: 2, spd: 0.85, cost: Cost{F: 60, G: 40}, bonus: [][2]int{{8, 9}, {30, 7}, {5, 9}}, armor: [][2]int{{27, 0}}, desc: "철기 시대의 정예 중장 보병."},
	{id: aSlinger, base: 7, name: "물매병", int_: "A_SLING", atk: 3, cost: Cost{F: 40, S: 10}, bonus: [][2]int{{15, 3}, {21, 1}}, desc: "돌팔매로 싸웁니다. 궁수에 강하고 건물도 조금 부숩니다."},
	{id: aSlinger2, base: 6, name: "숙련 투석병", int_: "A_SLING2", atk: 4, cost: Cost{F: 40, S: 10}, bonus: [][2]int{{15, 4}, {21, 2}}, desc: "가죽끈을 늘려 더 멀리, 세게 던집니다."},
	{id: aBowman, base: 4, name: "궁수", int_: "A_BOW", atk: 3, desc: "짧은 나무활을 쏘는 궁수."},
	{id: aImpBowman, base: 24, name: "개량 궁수", int_: "A_IBOW", desc: "힘줄로 감은 활을 쏘는 궁수."},
	{id: aCompBowman, base: 492, name: "합성궁수", int_: "A_CBOW", rng: 6, desc: "뿔·나무·힘줄을 붙인 합성궁으로 멀리 쏩니다."},
	{id: aHorseArcher, base: 39, name: "기마 궁수", int_: "A_HARCH", desc: "말 위에서 활을 쏩니다."},
	{id: aHeavyHorseArcher, base: 474, name: "중기마 궁수", int_: "A_HHARC", desc: "갑옷을 두른 기마 궁수."},
	{id: aEleArcher, base: 873, name: "코끼리 궁수", int_: "A_ELEAR", desc: "코끼리 등의 망루에서 활을 쏩니다."},
	{id: aEleArcher2, base: 875, name: "정예 코끼리 궁수", int_: "A_ELEAR2", desc: "더 튼튼한 코끼리 궁수."},
	{id: aScout, base: 448, name: "척후 기병", int_: "A_SCOUT", desc: "빠른 말을 탄 정찰병."},
	{id: aCavalry, base: 38, name: "기병", int_: "A_CAV", hp: 90, atk: 9, desc: "창과 방패를 든 기병."},
	{id: aHeavyCavalry, base: 283, name: "중기병", int_: "A_HCAV", hp: 115, atk: 11, desc: "청동 갑옷을 두른 기병."},
	{id: aCataphract, base: 569, name: "카타프락트", int_: "A_CATA", hp: 150, atk: 13, desc: "사람과 말 모두 비늘 갑옷을 두른 중장 기병."},
	{id: aCamel, base: 329, name: "낙타병", int_: "A_CAMEL", desc: "기병에 강한 낙타 기병."},
	{id: aCamel2, base: 330, name: "중장 낙타 기병", int_: "A_CAMEL2", desc: "갑옷을 두른 낙타 기병."},
	{id: aWarEle, base: 1132, name: "전상병", int_: "A_WELE", desc: "적진을 짓밟는 코끼리."},
	{id: aArmorEle, base: 1134, name: "중장 코끼리", int_: "A_AELE", bonus: [][2]int{{21, 15}}, desc: "청동판을 두른 코끼리. 건물에도 강합니다."},
	{id: aChariot, base: 38, name: "장갑 전투 수레", int_: "A_CHAR", cat: "cavalry", hp: 110, atk: 8, ma: 1, pa: 2, spd: 1.2, cost: Cost{F: 60, W: 60}, bonus: [][2]int{{25, 10}}, desc: "두 마리 말이 끄는 전차. 수도사·사제에 강합니다."},
	{id: aScythe, base: 283, name: "낫 전차", int_: "A_SCYTHE", cat: "cavalry", hp: 140, atk: 10, ma: 1, pa: 3, spd: 1.2, cost: Cost{F: 60, W: 60}, bonus: [][2]int{{25, 12}, {1, 4}}, desc: "바퀴에 낫을 단 전차. 보병 무리를 휩씁니다."},
	{id: aChariotArcher, base: 39, name: "전차 궁수", int_: "A_CHARA", hp: 70, atk: 5, rng: 5, spd: 1.2, cost: Cost{F: 40, W: 70}, bonus: [][2]int{{25, 6}}, desc: "전차 위에서 활을 쏩니다. 금이 들지 않습니다."},
	{id: aStoneThrower, base: 280, name: "투석기", int_: "A_STONE", desc: "돌을 던지는 비틀림 투석기."},
	{id: aCatapult, base: 550, name: "대형 투석기", int_: "A_CATAP", desc: "더 큰 돌을 더 멀리 던집니다."},
	{id: aHeavyCatapult, base: 588, name: "중투석기", int_: "A_HCATA", desc: "철기 시대의 거대한 투석기."},
	{id: aBallista, base: 279, name: "발리스타", int_: "A_BALL", desc: "커다란 화살을 쏘는 쇠뇌. 줄지어 선 적을 꿰뚫습니다."},
	{id: aHelepolis, base: 542, name: "헬레폴리스", int_: "A_HELE", rng: 8, desc: "여러 층의 탑 위에서 쇠뇌를 쏘는 공성 탑."},
	{id: aPriest, base: 125, name: "사제", int_: "A_PRIEST", desc: "신전의 사제. 적을 개종시키고 아군을 치료합니다."},
	{id: aScoutShip, base: 539, name: "정찰선", int_: "A_SSHIP", desc: "노를 젓는 가벼운 전투선."},
	{id: aWarGalley, base: 21, name: "전투 갤리", int_: "A_WGAL", desc: "궁수를 태운 두 줄 노 갤리선."},
	{id: aTrireme, base: 442, name: "삼단노선", int_: "A_TRIR", desc: "노를 세 줄로 젓는 빠른 전투선. 충각을 달았습니다."},
	{id: aCatTrireme, base: 420, name: "투석 삼단노선", int_: "A_CTRI", rng: 10, desc: "갑판에 투석기를 실은 삼단노선. 해안 건물을 부숩니다."},
	{id: aJuggernaut, base: 691, name: "저거너트", int_: "A_BULWARK", rng: 11, desc: "거대한 투석기를 실은 대형 전투선."},
	{id: aFireGalley, base: 1103, name: "화공 갤리", int_: "A_FGAL", desc: "불붙은 기름 항아리를 던지는 갤리선."},
	{id: aFireGalley2, base: 529, name: "중장 화공 갤리", int_: "A_FGAL2", desc: "더 큰 불항아리를 싣습니다."},

	{id: aUndying, base: 77, name: "불사 부대", int_: "A_IMMO", hp: 75, atk: 8, ma: 2, pa: 3, cost: Cost{F: 60, G: 45}, bonus: [][2]int{{8, 3}}, desc: "아케메네스 왕의 친위대. 1만 명이 늘 채워져 '불사'라 불렸습니다. 활에도 잘 버팁니다."},
	{id: aUndyingE, base: 77, name: "정예 불사 부대", int_: "A_IMMOE", hp: 90, atk: 10, ma: 2, pa: 4, cost: Cost{F: 60, G: 45}, bonus: [][2]int{{8, 4}}, desc: "정예 불사 부대."},
	{id: aEpibatai, base: 77, name: "에피바타이", int_: "A_EPIB", hp: 80, atk: 9, ma: 3, pa: 2, cost: Cost{F: 55, G: 40}, bonus: [][2]int{{16, 6}, {8, 3}}, desc: "아테네 삼단노선에 타는 해병 중장 보병. 배와 해안 싸움에 강합니다."},
	{id: aEpibataiE, base: 77, name: "정예 에피바타이", int_: "A_EPIBE", hp: 95, atk: 11, ma: 3, pa: 3, cost: Cost{F: 55, G: 40}, bonus: [][2]int{{16, 8}, {8, 4}}, desc: "정예 에피바타이."},
	{id: aLodage, base: 77, name: "스파르타 호플리테스", int_: "A_SPHO", hp: 110, atk: 10, ma: 4, pa: 2, spd: 0.9, cost: Cost{F: 60, G: 50}, bonus: [][2]int{{8, 6}, {1, 2}}, armor: [][2]int{{27, 0}}, desc: "어려서부터 아고게에서 길러진 스파르타의 중장 보병."},
	{id: aLodageE, base: 77, name: "정예 스파르타 호플리테스", int_: "A_SPHOE", hp: 135, atk: 12, ma: 5, pa: 3, spd: 0.9, cost: Cost{F: 60, G: 50}, bonus: [][2]int{{8, 8}, {1, 3}}, armor: [][2]int{{27, 0}}, desc: "정예 스파르타 호플리테스."},
	{id: aHetairoi, base: 38, name: "헤타이로이", int_: "A_HETA", hp: 120, atk: 12, ma: 2, pa: 2, spd: 1.4, cost: Cost{F: 70, G: 75}, desc: "마케도니아 왕의 동료 기병. 쐐기 대형으로 적진을 뚫습니다."},
	{id: aHetairoiE, base: 38, name: "정예 헤타이로이", int_: "A_HETAE", hp: 145, atk: 14, ma: 3, pa: 2, spd: 1.4, cost: Cost{F: 70, G: 75}, desc: "정예 헤타이로이."},
	{id: aRhomphaia, base: 473, name: "롬파이아 전사", int_: "A_RHOM", hp: 65, atk: 13, ma: 0, pa: 1, spd: 1.05, cost: Cost{F: 55, G: 30}, bonus: [][2]int{{1, 3}, {8, 2}}, desc: "길게 휜 양손 칼 롬파이아를 휘두르는 트라키아 전사."},
	{id: aRhomphaiaE, base: 473, name: "정예 롬파이아 전사", int_: "A_RHOME", hp: 80, atk: 16, ma: 0, pa: 2, spd: 1.05, cost: Cost{F: 55, G: 30}, bonus: [][2]int{{1, 4}, {8, 3}}, desc: "정예 롬파이아 전사."},
	{id: aPauravaEle, base: 1132, name: "파우라바 코끼리", int_: "A_PURU", hp: 300, atk: 14, ma: 2, pa: 2, desc: "푸루 왕 포로스의 전투 코끼리. 히다스페스에서 마케도니아 장창병과 맞섰습니다."},
	{id: aPauravaEleE, base: 1134, name: "정예 파우라바 코끼리", int_: "A_PURUE", hp: 360, atk: 16, ma: 2, pa: 3, desc: "정예 파우라바 코끼리."},
}

var ancLineTiers = map[string][]int{
	"militia":       {aClub, aAxe, aShortSword, aLongSword, aLegion},
	"spear":         {aHoplite, aPhalanx, aCenturion},
	"skirm":         {aSlinger, aSlinger2},
	"archer":        {aBowman, aImpBowman, aCompBowman},
	"cavarcher":     {aHorseArcher, aHeavyHorseArcher},
	"elearcher":     {aEleArcher, aEleArcher2},
	"scout":         {aScout},
	"knight":        {aCavalry, aHeavyCavalry, aCataphract},
	"camel":         {aCamel, aCamel2},
	"battleele":     {aWarEle, aArmorEle},
	"chariot":       {aChariot, aScythe},
	"chariotarcher": {aChariotArcher},
	"mangonel":      {aStoneThrower, aCatapult, aHeavyCatapult},
	"scorpion":      {aBallista, aHelepolis},
	"monk":          {aPriest},
	"galley":        {aScoutShip, aWarGalley, aTrireme},
	"cannongalleon": {aCatTrireme, aJuggernaut},
	"fire":          {aFireGalley, aFireGalley2},
	"ram":           {1258, 422},
}

var ancNewLines = []Line{
	{Key: "chariot", Bld: BStable, Tiers: [][]int{{aChariot}, {aScythe}}, Ages: []int{2, 3}},
	{Key: "chariotarcher", Bld: BArchery, Tiers: [][]int{{aChariotArcher}}, Ages: []int{1}},
}

func addAncientUnits() {
	for _, d := range ancUnitDefs {
		b := GD.Units[d.base]
		if b == nil {
			continue
		}
		u := *b
		u.ID, u.Name, u.Int, u.Desc = d.id, d.name, d.int_, d.desc
		if d.cat != "" {
			u.Cat = d.cat
		}
		set := func(dst *float64, v float64) {
			if v != 0 {
				*dst = v
			}
		}
		set(&u.HP, d.hp)
		set(&u.Atk, d.atk)
		set(&u.MA, d.ma)
		set(&u.PA, d.pa)
		set(&u.Rng, d.rng)
		set(&u.Spd, d.spd)
		if d.cost != (Cost{}) {
			u.Cost = d.cost
		}
		u.Attacks = append([][2]int(nil), b.Attacks...)
		for _, a := range d.bonus {
			u.Attacks = append(u.Attacks, a)
		}
		u.Armors = append([][2]int(nil), b.Armors...)
		for _, a := range d.armor {
			u.Armors = append(u.Armors, a)
		}
		GD.Units[d.id] = &u
		if up := GD.Upgrades[d.base]; up != nil {
			c := *up
			GD.Upgrades[d.id] = &c
		}
	}

	for i := range genericLines {
		l := &genericLines[i]
		ids, ok := ancLineTiers[l.Key]
		if !ok || l.Key == "ram" {
			continue
		}
		for t := range l.Tiers {
			if t < len(ids) {
				l.Tiers[t] = append(l.Tiers[t], ids[t])
			}
		}
	}
	genericLines = append(genericLines, ancNewLines...)
}

func ancAltFor(c *CivData, id int) int {
	for _, l := range genericLines {
		for t, tier := range l.Tiers {
			if tier[0] != id {
				continue
			}

			for k := t; k >= 0; k-- {
				for _, x := range l.Tiers[k] {
					if isAncientUnit(x) && c.HasUnit(x) {
						return x
					}
				}
			}

			for k := t + 1; k < len(l.Tiers); k++ {
				for _, x := range l.Tiers[k] {
					if isAncientUnit(x) && c.HasUnit(x) {
						return x
					}
				}
			}
		}
	}

	u := GD.Units[id]
	if u == nil {
		return 0
	}
	try := func(ids ...int) int {
		for _, x := range ids {
			if c.HasUnit(x) {
				return x
			}
		}
		return 0
	}
	switch u.Cat {
	case "infantry":
		return try(aLongSword, aShortSword, aAxe, aClub)
	case "archer", "gunner":
		return try(aCompBowman, aImpBowman, aBowman, aSlinger)
	case "cavalry", "camel":
		return try(aHeavyCavalry, aCavalry, aChariot, aScout)
	case "horsearcher":
		return try(aHeavyHorseArcher, aHorseArcher, aChariotArcher, aBowman)
	case "elephant":
		return try(aWarEle, aEleArcher, aCavalry)
	case "siege":
		return try(aCatapult, aStoneThrower, aBallista)
	case "ship":
		return try(aTrireme, aWarGalley, aScoutShip)
	}
	return 0
}

func isAncientUnit(id int) bool { return id >= 9200 && id < 9300 }

type ancCivDef struct {
	key, name, art, typ string
	mode                int
	lines               map[string]int
	uu                  [2]int
	uuName              string
	wonder, recipe      string
	bonuses             []string
	team                string
}

var ancCivDefs = []ancCivDef{

	{key: "Achaemenids", name: "아케메네스", art: "persia_anc", typ: "기마 궁사 및 보병 문명", mode: AncientBoth,
		lines: map[string]int{"militia": 4, "spear": 2, "archer": 3, "skirm": 1, "cavarcher": 2, "scout": 1, "knight": 2, "camel": 2, "chariot": 2, "battleele": 1, "mangonel": 2, "scorpion": 1, "galley": 3, "fire": 1},
		uu:    [2]int{aUndying, aUndyingE}, uuName: "불사 부대", wonder: "페르세폴리스 아파다나", recipe: "apadana",
		bonuses: []string{"마을 회관에서 일꾼 생산 속도 +10%", "기마 궁수 비용 -15%", "왕의 길: 교역 유닛 이동 속도 +15%"}, team: "궁사 양성소 작업 속도 +10%"},
	{key: "Athenians", name: "아테네", art: "hellenic", typ: "해군 및 보병 문명", mode: AncientBoth,
		lines: map[string]int{"militia": 4, "spear": 3, "archer": 2, "skirm": 2, "scout": 1, "knight": 2, "mangonel": 2, "scorpion": 2, "galley": 3, "cannongalleon": 2, "fire": 2},
		uu:    [2]int{aEpibatai, aEpibataiE}, uuName: "에피바타이", wonder: "아크로폴리스와 파르테논", recipe: "acropolis",
		bonuses: []string{"전투선 체력 +15%", "라우리온 은광: 금 채굴 +15%", "아카데미·신전 기술 연구 속도 +20%"}, team: "부두 작업 속도 +15%"},
	{key: "Spartans", name: "스파르타", art: "hellenic", typ: "보병 문명", mode: AncientBoth,
		lines: map[string]int{"militia": 3, "spear": 3, "archer": 1, "skirm": 2, "scout": 1, "knight": 1, "mangonel": 1, "scorpion": 1, "galley": 2},
		uu:    [2]int{aLodage, aLodageE}, uuName: "스파르타 호플리테스", wonder: "아르테미스 오르티아 성소", recipe: "orthia",
		bonuses: []string{"보병 체력 +15%", "헤일로타이: 농부 작업 속도 +10%", "보병 생산 속도 +15%"}, team: "보병 공격력 +1"},
	{key: "Macedonians", name: "마케도니아", art: "hellenic", typ: "기병 및 공성 문명", mode: AncientBoth,
		lines: map[string]int{"militia": 3, "spear": 3, "archer": 2, "skirm": 1, "cavarcher": 1, "scout": 1, "knight": 3, "mangonel": 3, "scorpion": 2, "galley": 2},
		uu:    [2]int{aHetairoi, aHetairoiE}, uuName: "헤타이로이", wonder: "아이가이 궁전", recipe: "aigai",
		bonuses: []string{"공성 무기 비용 -25%", "장창 보병(호플리테스 계열) 근접 방어 +1", "기병 시야 +2"}, team: "공성 무기 제작소 작업 속도 +20%"},
	{key: "Thracians", name: "트라키아", art: "thrace", typ: "보병 및 척후 문명", mode: AncientBoth,
		lines: map[string]int{"militia": 3, "spear": 1, "archer": 2, "skirm": 2, "cavarcher": 1, "scout": 1, "knight": 2, "mangonel": 1, "galley": 1},
		uu:    [2]int{aRhomphaia, aRhomphaiaE}, uuName: "롬파이아 전사", wonder: "카잔락 고분", recipe: "tumulus",
		bonuses: []string{"금 채굴 +10%", "투석병(펠타스트) 비용 -20%", "보병 이동 속도 +10%"}, team: "척후 계열 체력 +10%"},
	{key: "Puru", name: "푸루", art: "india_anc", typ: "코끼리 및 전차 문명", mode: AncientBoth,
		lines: map[string]int{"militia": 2, "spear": 1, "archer": 2, "skirm": 1, "elearcher": 2, "scout": 1, "knight": 1, "chariot": 2, "battleele": 2, "mangonel": 1, "galley": 2},
		uu:    [2]int{aPauravaEle, aPauravaEleE}, uuName: "파우라바 코끼리", wonder: "탁실라 대탑", recipe: "stupa",
		bonuses: []string{"코끼리 비용 -15%", "전차 체력 +20%", "숲 채집 +10%"}, team: "마구간 작업 속도 +15%"},

	{key: "Assyrians", name: "아시리아", art: "mesopotamia", typ: "궁사 문명", mode: AncientOnly,
		lines:  map[string]int{"militia": 4, "spear": 1, "archer": 3, "skirm": 1, "cavarcher": 2, "chariotarcher": 1, "scout": 1, "knight": 2, "chariot": 2, "mangonel": 2, "scorpion": 2, "galley": 2},
		wonder: "니네베 궁전", recipe: "assyrian_palace",
		bonuses: []string{"주민 이동 속도 +10%", "궁사 공격 속도 +25%"}, team: "궁사 양성소 작업 속도 +10%"},
	{key: "Babylonians", name: "바빌로니아", art: "mesopotamia", typ: "방어 문명", mode: AncientOnly,
		lines:  map[string]int{"militia": 3, "spear": 1, "archer": 2, "chariotarcher": 1, "scout": 1, "knight": 1, "chariot": 2, "battleele": 2, "mangonel": 3, "scorpion": 1, "galley": 2},
		wonder: "바벨의 지구라트", recipe: "ziggurat",
		bonuses: []string{"성벽·탑 체력 +100%", "석재 채굴 +30%", "사제 신앙 회복 +50%"}, team: "탑 사거리 +1"},
	{key: "Carthaginians", name: "카르타고", art: "levant_anc", typ: "코끼리 및 해군 문명", mode: AncientOnly,
		lines:  map[string]int{"militia": 3, "spear": 3, "archer": 2, "skirm": 2, "elearcher": 2, "scout": 1, "knight": 2, "camel": 1, "battleele": 2, "mangonel": 2, "scorpion": 1, "galley": 3, "cannongalleon": 2, "fire": 2},
		wonder: "카르타고 코톤 군항", recipe: "cothon",
		bonuses: []string{"코끼리·호플리테스 계열 체력 +25%", "화공 갤리 공격력 +25%", "수송선 속도 +30%"}, team: "부두 작업 속도 +10%"},
	{key: "Choson", name: "고조선", art: "eastasia_anc", typ: "보병 및 탑 문명", mode: AncientOnly,
		lines:  map[string]int{"militia": 5, "spear": 2, "archer": 2, "skirm": 1, "cavarcher": 1, "scout": 1, "knight": 1, "chariot": 1, "mangonel": 2, "scorpion": 2, "galley": 2},
		wonder: "고인돌 제단", recipe: "dolmen",
		bonuses: []string{"철기 시대 검 보병(장검 보병·군단병) 체력 +40", "사제 비용 -30%", "탑 사거리 +2"}, team: "보병 생산 속도 +10%"},
	{key: "Egyptians", name: "이집트", art: "egypt", typ: "전차 및 사제 문명", mode: AncientOnly,
		lines:  map[string]int{"militia": 3, "spear": 1, "archer": 2, "skirm": 1, "chariotarcher": 1, "scout": 1, "knight": 1, "camel": 1, "chariot": 2, "battleele": 1, "mangonel": 2, "scorpion": 1, "galley": 3, "fire": 1},
		wonder: "기자의 피라미드", recipe: "pyramid",
		bonuses: []string{"금 채굴 +20%", "전차 체력 +33%", "사제 사거리 +3"}, team: "신전 작업 속도 +15%"},
	{key: "Greeks", name: "그리스", art: "hellenic", typ: "보병 및 해군 문명", mode: AncientOnly,
		lines:  map[string]int{"militia": 4, "spear": 3, "archer": 2, "skirm": 1, "scout": 1, "knight": 3, "mangonel": 2, "scorpion": 2, "galley": 3, "cannongalleon": 2},
		wonder: "제우스 신전", recipe: "greek_temple",
		bonuses: []string{"호플리테스 계열 이동 속도 +30%", "전투선 이동 속도 +30%"}, team: "아카데미 작업 속도 +10%"},
	{key: "Hittites", name: "히타이트", art: "anatolia_anc", typ: "궁사 및 공성 문명", mode: AncientOnly,
		lines:  map[string]int{"militia": 3, "spear": 1, "archer": 3, "skirm": 1, "cavarcher": 2, "chariotarcher": 1, "scout": 1, "knight": 2, "chariot": 2, "mangonel": 3, "scorpion": 2, "galley": 2},
		wonder: "하투샤 사자문", recipe: "lion_gate",
		bonuses: []string{"투석기 계열 체력 +100%", "궁사 공격력 +1", "전투선 사거리 +4"}, team: "궁수 체력 +10%"},
	{key: "LacViet", name: "락비엣", art: "dongson", typ: "궁사 문명", mode: AncientOnly,
		lines:  map[string]int{"militia": 3, "spear": 1, "archer": 3, "skirm": 2, "elearcher": 1, "scout": 1, "knight": 1, "battleele": 1, "mangonel": 2, "scorpion": 1, "galley": 2},
		wonder: "꼬로아 성", recipe: "bronze_drum",
		bonuses: []string{"궁사 생산 속도 +40%", "주민 체력 +5", "시장 기술 비용 -30%"}, team: "궁사 시야 +2"},
	{key: "Minoans", name: "미노아", art: "minoan", typ: "궁사 및 해군 문명", mode: AncientOnly,
		lines:  map[string]int{"militia": 3, "spear": 2, "archer": 3, "skirm": 2, "scout": 1, "knight": 1, "mangonel": 2, "scorpion": 1, "galley": 3, "cannongalleon": 2, "fire": 1},
		wonder: "크노소스 궁전", recipe: "minoan_palace",
		bonuses: []string{"합성궁수 사거리 +2", "농장 식량 +60", "배 비용 -30%"}, team: "부두 작업 속도 +10%"},
	{key: "Palmyrans", name: "팔미라", art: "levant_anc", typ: "낙타 및 교역 문명", mode: AncientOnly,
		lines:  map[string]int{"militia": 3, "spear": 1, "archer": 2, "skirm": 1, "cavarcher": 2, "scout": 1, "knight": 3, "camel": 2, "mangonel": 1, "scorpion": 1, "galley": 2},
		wonder: "벨 신전", recipe: "bel_temple",
		bonuses: []string{"주민 작업 속도 +20%(비용 +10%)", "낙타 기병 속도 +20%", "교역 유닛 이동 속도 +20%"}, team: "낙타 체력 +10%"},
	{key: "AncPersians", name: "고대 페르시아", art: "persia_anc", typ: "코끼리 및 기병 문명", mode: AncientOnly,
		lines:  map[string]int{"militia": 3, "spear": 1, "archer": 2, "skirm": 1, "cavarcher": 2, "elearcher": 2, "chariotarcher": 1, "scout": 1, "knight": 2, "camel": 1, "battleele": 2, "mangonel": 2, "galley": 3},
		wonder: "파사르가대의 키루스 무덤", recipe: "cyrus_tomb",
		bonuses: []string{"사냥 +60%", "코끼리 이동 속도 +30%", "삼단노선 공격 속도 +25%"}, team: "마구간 작업 속도 +10%"},
	{key: "Phoenicians", name: "페니키아", art: "levant_anc", typ: "해군 및 코끼리 문명", mode: AncientOnly,
		lines:  map[string]int{"militia": 3, "spear": 1, "archer": 2, "skirm": 2, "elearcher": 1, "scout": 1, "knight": 1, "battleele": 2, "mangonel": 2, "scorpion": 1, "galley": 3, "cannongalleon": 2, "fire": 2},
		wonder: "멜카르트 신전", recipe: "phoenician_temple",
		bonuses: []string{"나무 채집 +20%", "코끼리 비용 -25%", "투석 삼단노선 계열 공격 속도 +40%"}, team: "교역 수입 +10%"},
	{key: "Shang", name: "상", art: "eastasia_anc", typ: "주민 및 성벽 문명", mode: AncientOnly,
		lines:  map[string]int{"militia": 4, "spear": 1, "archer": 2, "skirm": 1, "cavarcher": 1, "chariotarcher": 1, "scout": 1, "knight": 1, "chariot": 2, "mangonel": 2, "scorpion": 2, "galley": 2},
		wonder: "은허 궁전", recipe: "ding_palace",
		bonuses: []string{"주민 비용 -20%", "성벽 체력 +60%"}, team: "주민 생명력 +10"},
	{key: "Sumerians", name: "수메르", art: "mesopotamia", typ: "공성 및 농업 문명", mode: AncientOnly,
		lines:  map[string]int{"militia": 3, "spear": 1, "archer": 2, "skirm": 1, "chariotarcher": 1, "scout": 1, "knight": 1, "chariot": 2, "mangonel": 3, "scorpion": 1, "galley": 2},
		wonder: "우르의 지구라트", recipe: "ziggurat",
		bonuses: []string{"주민 체력 +15", "투석기 계열 공격 속도 +25%", "농장 식량 +125"}, team: "제분소 작업 속도 +10%"},
	{key: "Sopuvi", name: "야마토", art: "sopuvi", typ: "기병 및 해군 문명", mode: AncientOnly,
		lines:  map[string]int{"militia": 4, "spear": 1, "archer": 2, "skirm": 1, "cavarcher": 2, "scout": 1, "knight": 2, "mangonel": 1, "scorpion": 1, "galley": 3},
		wonder: "다이센 고분", recipe: "kofun",
		bonuses: []string{"기병 비용 -20%", "주민 이동 속도 +15%", "배 체력 +25%"}, team: "기병 궁수 시야 +2"},
}

var ancNoTech = map[int]bool{47: true, 64: true, 883: true, 884: true, 906: true, 907: true, 908: true}
var ancCastleTech = map[int]bool{315: true, 379: true, 408: true}

func addAncientCivs() {
	rom := GD.CivByKey["Romans"]
	if rom == nil {
		return
	}
	rom.Ancient = AncientBoth
	for _, d := range ancCivDefs {
		c := &CivData{Key: d.key, Name: d.name, DLC: ternS(d.mode == AncientBoth, "고대 그리스·알렉산드로스(연대기)", "로마의 귀환"),
			Type: d.typ, Bonuses: d.bonuses, Team: d.team, Art: d.art, Ancient: d.mode}
		c.Wonder.Name, c.Wonder.Recipe = d.wonder, d.recipe
		c.unitSet, c.techSet, c.bldSet = map[int]bool{}, map[int]bool{}, map[int]bool{}
		for _, id := range []int{83, 13, 17, 128, 545} {
			c.unitSet[id] = true
		}
		for _, id := range ancLineTiers["ram"] {
			c.unitSet[id] = true
		}
		for k, n := range d.lines {
			ids := ancLineTiers[k]
			for i := 0; i < n && i < len(ids); i++ {
				c.unitSet[ids[i]] = true
			}
		}
		if d.uu[0] != 0 {
			c.UU = []CivUU{{ID: d.uu[0], Elite: d.uu[1], Name: d.uuName, Kind: GD.Units[d.uu[0]].Cat}}
			c.unitSet[d.uu[0]], c.unitSet[d.uu[1]] = true, true
		}
		for id := range rom.techSet {
			if ancNoTech[id] || d.mode == AncientOnly && ancCastleTech[id] {
				continue
			}
			c.techSet[id] = true
		}
		for id := range rom.bldSet {
			if d.mode == AncientOnly && id == 82 {
				continue
			}
			c.bldSet[id] = true
		}
		for id := range c.unitSet {
			c.Units = append(c.Units, id)
		}
		sort.Ints(c.Units)
		c.Index = len(GD.Civs)
		GD.Civs = append(GD.Civs, c)
		GD.CivByKey[c.Key] = c
	}
}

func ancientTrim(n *CivData) {
	if n.Ancient == AncientNone {
		for id := range n.unitSet {
			if isAncientUnit(id) {
				delete(n.unitSet, id)
			}
		}
		return
	}
	for _, l := range genericLines {
		for _, tier := range l.Tiers {
			hasAnc := false
			for _, id := range tier {
				hasAnc = hasAnc || isAncientUnit(id)
			}
			if !hasAnc {
				continue
			}
			for _, id := range tier {
				if !isAncientUnit(id) {
					delete(n.unitSet, id)
				}
			}
		}
	}
	for id := range n.unitSet {
		if u := GD.Units[id]; u != nil && hasArmor(u, 23) {
			delete(n.unitSet, id)
		}
	}
	for _, id := range []int{5, 36, 1709, 331, hwachaID, heavyHwachaID} {
		delete(n.unitSet, id)
	}
	for id := range ancNoTech {
		delete(n.techSet, id)
	}
	delete(n.bldSet, 236)
	if n.Ancient == AncientOnly {
		delete(n.bldSet, 82)
	}
}

func init() {
	for k, id := range map[string]int{"club": aClub, "axe": aAxe, "shortsword": aShortSword, "legion": aLegion,
		"hoplite": aHoplite, "phalanx": aPhalanx, "centurion": aCenturion, "slinger": aSlinger, "bowman": aBowman, "compbow": aCompBowman,
		"harcher": aHorseArcher, "hharcher": aHeavyHorseArcher, "elearcher": aEleArcher, "cav": aCavalry, "hcav": aHeavyCavalry,
		"cataphract": aCataphract, "warele": aWarEle, "armorele": aArmorEle, "chariot": aChariot, "scythe": aScythe,
		"chariotarcher": aChariotArcher, "stonethrower": aStoneThrower, "catapult": aCatapult, "hcatapult": aHeavyCatapult,
		"ballista": aBallista, "helepolis": aHelepolis, "priest": aPriest, "scoutship": aScoutShip, "warship": aWarGalley,
		"trireme": aTrireme, "cattrireme": aCatTrireme, "juggernaut": aJuggernaut, "firegalley": aFireGalley} {
		unitKeys[k] = id
	}
}

var eraUUOK = map[string]bool{"Celts": true, "Chinese": true, "Huns": true, "Mongols": true, "Persians": true, "Goths": true,
	"Ethiopians": true, "Berbers": true, "Romans": true, "Wei": true, "Shu": true, "Wu": true}

func eraize(n *CivData) {
	for _, l := range genericLines {
		anc, ok := ancLineTiers[l.Key]
		if !ok || l.Key == "ram" {
			continue
		}
		for t, tier := range l.Tiers {
			if t >= len(anc) {
				continue
			}
			for _, id := range tier {
				if !isAncientUnit(id) && n.unitSet[id] {
					n.unitSet[anc[t]] = true
					break
				}
			}
		}
	}
	n.unitSet[aPriest] = true
	if !eraUUOK[n.Key] {
		for _, u := range n.UU {
			delete(n.unitSet, u.ID)
			delete(n.unitSet, u.Elite)
		}
		for _, t := range n.UT {
			delete(n.techSet, t.ID)
		}
		n.UU, n.UT = nil, nil
	}
	if nm, ok := eraNames[n.Key]; ok {
		n.Name = nm
	}
	n.Ancient = AncientBoth
	ancientTrim(n)
}

func dispCivName(key string, ancient bool) string {
	if ancient {
		if nm, ok := eraNames[key]; ok {
			return nm
		}
	}
	if c := GD.CivByKey[key]; c != nil {
		return c.Name
	}
	return key
}

var eraNames = map[string]string{"Koreans": "고대 한국", "Chinese": "고대 중국", "Wei": "진나라", "Wu": "초나라",
	"Mongols": "고원 기마 민족", "Huns": "초원 유목민", "Celts": "갈리아·켈트"}

var theApp *App

func civAllowed(c *CivData, ancient bool) bool {
	if sfOnly {
		return c.SF != nil
	}
	return civAllowedRaw(c, ancient)
}

func civAllowedRaw(c *CivData, ancient bool) bool {
	if c.SF != nil {
		return false
	}
	if ancient {
		return c.Ancient != AncientNone
	}
	return c.Ancient != AncientOnly
}

func applyAncientBonuses(g *Game, p *Player) {
	e := &p.Eco
	hop := selInt("A_HOPL", "A_PHAL", "A_CENT")
	ele := selInt("A_WELE", "A_AELE", "A_ELEAR", "A_ELEAR2", "A_PURU", "A_PURUE")
	char := selInt("A_CHAR", "A_SCYTHE", "A_CHARA")
	stone := selInt("A_STONE", "A_CATAP", "A_HCATA")
	warship := selInt("A_SSHIP", "A_WGAL", "A_TRIR", "A_CTRI", "A_BULWARK", "A_FGAL", "A_FGAL2")
	switch p.Civ.Key {
	case "Achaemenids":
		e.TrainSpeed[BTownCenter] *= 1.1
		p.mul(selCavArc, "cost", 0.85)
		e.TradeSpd = 1.15
	case "Athenians":
		p.mul(warship, "hp", 1.15)
		e.Gather[RGold] *= 1.15
		e.TechCost = 0.9
	case "Spartans":
		p.mul(selInf, "hp", 1.15)
		e.Gather[RFood] *= 1.05
		e.TrainSpeed[BBarracks] *= 1.15
	case "Macedonians":
		p.mul(selSiege, "cost", 0.75)
		p.mod(hop, "ma", 1)
		p.mod(selMounted, "los", 2)
	case "Thracians":
		e.Gather[RGold] *= 1.1
		p.mul(selInt("A_SLING", "A_SLING2"), "cost", 0.8)
		p.mul(selInf, "spd", 1.1)
	case "Puru":
		p.mul(ele, "cost", 0.85)
		p.mul(char, "hp", 1.2)
		e.Gather[RWood] *= 1.1
	case "Assyrians":
		p.mul(selVil, "spd", 1.1)
		p.mul(selArcher, "reload", 0.8)
	case "Babylonians":
		e.BldHP += 0.3
		e.Gather[RStone] *= 1.3
	case "Carthaginians":
		p.mul(selOr(ele, hop), "hp", 1.25)
		p.mul(selInt("A_FGAL", "A_FGAL2"), "atk", 1.25)
		p.mul(selInt("h_troop_ferry"), "spd", 1.3)
	case "Choson":
		p.mod(selInt("A_LSWD", "A_LEGN"), "hp", 40)
		p.mul(selMonk, "cost", 0.7)
	case "Egyptians":
		e.Gather[RGold] *= 1.2
		p.mul(char, "hp", 1.33)
		p.mod(selMonk, "rng", 3)
	case "Greeks":
		p.mul(hop, "spd", 1.3)
		p.mul(warship, "spd", 1.3)
	case "Hittites":
		p.mul(stone, "hp", 2)
		p.mod(selArcher, "atk", 1)
		p.mod(warship, "rng", 2)
	case "LacViet":
		e.TrainSpeed[BArchery] *= 1.4
		p.mod(selVil, "hp", 5)
	case "Minoans":
		p.mod(selInt("A_CBOW"), "rng", 2)
		e.FarmFood += 60
		p.mul(selShip, "cost", 0.7)
	case "Palmyrans":
		for r := 0; r < 4; r++ {
			e.Gather[r] *= 1.2
		}
		p.mul(selVil, "cost", 1.1)
		p.mul(selInt("A_CAMEL", "A_CAMEL2"), "spd", 1.2)
		e.TradeSpd = 1.2
	case "AncPersians":
		e.HuntBonus += 0.6
		p.mul(ele, "spd", 1.3)
		p.mul(selInt("A_TRIR"), "reload", 0.8)
	case "Phoenicians":
		e.Gather[RWood] *= 1.2
		p.mul(ele, "cost", 0.75)
		p.mul(selInt("A_CTRI", "A_BULWARK"), "reload", 0.7)
	case "Shang":
		p.mul(selVil, "cost", 0.8)
		e.BldHP += 0.15
	case "Sumerians":
		p.mod(selVil, "hp", 15)
		p.mul(stone, "reload", 0.8)
		e.FarmFood += 125
	case "Sopuvi":
		p.mul(selMounted, "cost", 0.8)
		p.mul(selVil, "spd", 1.15)
		p.mul(selShip, "hp", 1.25)
	}
}

var ancTechNames = map[int]string{
	22: "길쌈", 213: "바퀴", 249: "수레", 8: "망루 경비", 280: "순찰",
	202: "목공", 203: "장인술", 221: "목재 가공", 55: "금 채굴", 182: "금광 개발", 278: "석재 채굴", 279: "채석장 개발",
	14: "가축 길들이기", 13: "쟁기", 12: "관개",
	67: "도구 가공", 68: "금속 가공", 75: "야금술", 199: "사냥 활", 200: "뼈 화살촉", 201: "팔찌",
	74: "가죽 갑옷(보병)", 76: "비늘 갑옷(보병)", 77: "사슬 갑옷(보병)", 81: "가죽 갑옷(기병)", 82: "비늘 갑옷(기병)", 80: "사슬 갑옷(기병)",
	211: "가죽 갑옷(궁수)", 212: "비늘 갑옷(궁수)", 219: "사슬 갑옷(궁수)",
	215: "군기", 602: "횃불", 437: "깍지", 436: "기마 전술", 435: "말 혈통", 39: "사육",
	93: "탄도학", 50: "축성술", 51: "건축술", 140: "파수탑", 63: "발리스타 탑", 322: "총안", 377: "공성술", 54: "공학", 608: "화살 구멍", 380: "불화살", 194: "큰 성벽",
	231: "점성술", 252: "신비주의", 230: "문자", 316: "다신교", 45: "내세", 439: "광신", 233: "의술", 319: "신탁", 441: "약초", 46: "신앙",
	65: "그물", 374: "선체 보강", 375: "조선소", 373: "조선술", 48: "왕의 길", 23: "주화", 17: "도량형", 15: "상인 조합", 19: "지도 제작",
}

var ancBldNames = map[BKind]string{BMonastery: "신전", BUniversity: "아카데미", BCastle: "요새", BBlacksmith: "창고", BMill: "곡식 창고"}

func techNameFor(p *Player, id int) string {
	if p != nil && p.Civ != nil && p.Civ.SF != nil && id >= 101 && id <= 103 {
		return sfAgeName(p.Civ.SF, id-100)
	}
	if p != nil && p.Civ != nil && p.Civ.Ancient != AncientNone {
		if n, ok := ancTechNames[id]; ok {
			return n
		}
		switch id {
		case 101, 102, 103:
			return ancientAges[id-100]
		}
	}
	return techName(id)
}

func bldNameFor(p *Player, k BKind) string {
	if p != nil && modRT != nil {
		if n := modBldName(p.Civ, k); n != "" { // a user mod's building name (m734_mods.go)
			return n
		}
	}
	if p != nil && p.Civ != nil && p.Civ.SF != nil {
		return sfBldName(p.Civ.SF, k)
	}
	if p != nil && p.Civ != nil && p.Civ.Ancient != AncientNone {
		if n, ok := ancBldNames[k]; ok {
			return n
		}
	}
	if p != nil {
		if n := variantName(p.Civ, k); n != "" {
			return n
		}
	}
	return k.Name()
}

var _ = strings.Contains
