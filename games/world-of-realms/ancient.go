package main

import (
	"sort"
	"strings"
)

// ---- 고대 문명 ----
//
// 고대 역사 문명은 공용 생산 계열에 시대별 부대와 공성 장비를 등록한다.

const (
	AncientNone = iota
	AncientBoth
	AncientOnly
)

// 고대 시대 이름(1편)
var ancientAges = []string{"원시 부락기", "농경 정착기", "청동 왕국기", "철기 제국기"}

// AgeName: 이 플레이어가 부르는 시대 이름
func (p *Player) AgeName(a int) string {
	a = clampi(a, 0, 3)
	if p != nil && p.Civ != nil && p.Civ.Ancient != AncientNone {
		return ancientAges[a]
	}
	return GD.Ages[a]
}

// 고대 유닛 ID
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

// 연대기 문명 고유 유닛
const (
	aImmortal = 9250 + iota
	aImmortalE
	aEpibatai
	aEpibataiE
	aSpartan
	aSpartanE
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
	bonus      [][2]int // 더할 공격 보너스(방어 등급, 값)
	armor      [][2]int // 더할 방어 등급
	desc       string
}

var ancUnitDefs = []ancUnitDef{
	{id: aClub, base: 74, name: "몽둥이 전사", int_: "A_cudgel_fighter", hp: 40, atk: 3, cost: Cost{F: 50}, desc: "원시 부락기의 몽둥이 전사. 싸고 빠르게 모을 수 있습니다."},
	{id: aAxe, base: 75, name: "돌도끼 전사", int_: "A_stone_axe_fighter", hp: 50, atk: 5, cost: Cost{F: 50}, desc: "돌·청동 도끼를 든 전사. 몽둥이 전사보다 단단합니다."},
	{id: aShortSword, base: 77, name: "청동 단검병", int_: "A_bronze_shortblade", hp: 60, atk: 8, ma: 1, pa: 1, desc: "청동 단검과 방패를 든 보병. 건물을 잘 부숩니다."},
	{id: aLongSword, base: 473, name: "철검 보병", int_: "A_iron_blade_footman", hp: 70, atk: 11, ma: 2, pa: 1, desc: "철검을 든 보병."},
	{id: aLegion, base: 567, name: "중장 군단 보병", int_: "A_heavy_cohort_footman", hp: 85, atk: 13, ma: 2, pa: 2, desc: "철기 제국기 최강의 단양정병."},
	{id: aHoplite, base: 77, name: "호플리테스", int_: "A_bronze_shield_spearman", hp: 90, atk: 7, ma: 3, pa: 1, spd: 0.85, cost: Cost{F: 60, G: 40}, bonus: [][2]int{{8, 6}, {30, 4}, {5, 6}}, armor: [][2]int{{27, 0}}, desc: "큰 둥근 방패와 창을 든 중장 보병. 근접전과 기병에 강하고 활에 약합니다."},
	{id: aPhalanx, base: 77, name: "팔랑크스", int_: "A_close_order_spearman", hp: 120, atk: 9, ma: 4, pa: 1, spd: 0.85, cost: Cost{F: 60, G: 40}, bonus: [][2]int{{8, 8}, {30, 6}, {5, 8}}, armor: [][2]int{{27, 0}}, desc: "밀집 대형으로 싸우는 장창 보병."},
	{id: aCenturion, base: 77, name: "백인대장", int_: "A_guard_close_order_spearman", hp: 160, atk: 11, ma: 5, pa: 2, spd: 0.85, cost: Cost{F: 60, G: 40}, bonus: [][2]int{{8, 9}, {30, 7}, {5, 9}}, armor: [][2]int{{27, 0}}, desc: "철기 제국기의 정예 중장 보병."},
	{id: aSlinger, base: 7, name: "물매병", int_: "A_sling_thrower", atk: 3, cost: Cost{F: 40, S: 10}, bonus: [][2]int{{15, 3}, {21, 1}}, desc: "돌팔매로 싸웁니다. 궁수에 강하고 건물도 조금 부숩니다."},
	{id: aSlinger2, base: 6, name: "숙련 물매병", int_: "A_sling_thrower_v", atk: 4, cost: Cost{F: 40, S: 10}, bonus: [][2]int{{15, 4}, {21, 2}}, desc: "가죽끈을 늘려 더 멀리, 세게 던집니다."},
	{id: aBowman, base: 4, name: "단궁 사수", int_: "A_short_bow_shooter", atk: 3, desc: "짧은 나무활을 쏘는 궁수."},
	{id: aImpBowman, base: 24, name: "강궁 사수", int_: "A_stiff_bow_shooter", desc: "힘줄로 감은 활을 쏘는 궁수."},
	{id: aCompBowman, base: 492, name: "각궁 사수", int_: "A_horn_bow_shooter", rng: 6, desc: "뿔·나무·힘줄을 붙인 합성궁으로 멀리 쏩니다."},
	{id: aHorseArcher, base: 39, name: "말 탄 사수", int_: "A_horseback_shooter", desc: "말 위에서 활을 쏩니다."},
	{id: aHeavyHorseArcher, base: 474, name: "중장 말 탄 사수", int_: "A_armoured_horseback_shooter", desc: "갑옷을 두른 말 탄 사수."},
	{id: aEleArcher, base: 873, name: "코끼리 등 사수", int_: "A_elephant_back_shooter", desc: "코끼리 등의 망루에서 활을 쏩니다."},
	{id: aEleArcher2, base: 875, name: "숙련 코끼리 등 사수", int_: "A_elephant_back_shooter_v", desc: "더 튼튼한 코끼리 등 사수."},
	{id: aScout, base: 448, name: "척후 기병", int_: "A_outrider", desc: "빠른 말을 탄 정찰병."},
	{id: aCavalry, base: 38, name: "창 기수", int_: "A_spear_horseman", hp: 90, atk: 9, desc: "창과 방패를 든 기병."},
	{id: aHeavyCavalry, base: 283, name: "중장 창 기수", int_: "A_armoured_spear_horseman", hp: 115, atk: 11, desc: "청동 갑옷을 두른 기병."},
	{id: aCataphract, base: 569, name: "카타프락트", int_: "A_scale_clad_spear_horseman", hp: 150, atk: 13, desc: "사람과 말 모두 비늘 갑옷을 두른 중장 기병."},
	{id: aCamel, base: 329, name: "낙타병", int_: "A_camel_trooper", desc: "기병에 강한 낙타병."},
	{id: aCamel2, base: 330, name: "중장 낙타병", int_: "A_armoured_camel_trooper", desc: "갑옷을 두른 낙타병."},
	{id: aWarEle, base: 1132, name: "전상병", int_: "A_battle_tusker", desc: "적진을 짓밟는 코끼리."},
	{id: aArmorEle, base: 1134, name: "중갑 전상병", int_: "A_armoured_battle_tusker", bonus: [][2]int{{21, 15}}, desc: "청동판을 두른 코끼리. 건물에도 강합니다."},
	{id: aChariot, base: 38, name: "이륜 병거", int_: "A_two_wheel_chariot", cat: "cavalry", hp: 110, atk: 8, ma: 1, pa: 2, spd: 1.2, cost: Cost{F: 60, W: 60}, bonus: [][2]int{{25, 10}}, desc: "두 마리 말이 끄는 전차. 성직자·사제에 강합니다."},
	{id: aScythe, base: 283, name: "낫날 병거", int_: "A_blade_wheel_chariot", cat: "cavalry", hp: 140, atk: 10, ma: 1, pa: 3, spd: 1.2, cost: Cost{F: 60, W: 60}, bonus: [][2]int{{25, 12}, {1, 4}}, desc: "바퀴에 낫을 단 전차. 보병 무리를 휩씁니다."},
	{id: aChariotArcher, base: 39, name: "병거 사수", int_: "A_chariot_shooter", hp: 70, atk: 5, rng: 5, spd: 1.2, cost: Cost{F: 40, W: 70}, bonus: [][2]int{{25, 6}}, desc: "전차 위에서 활을 쏩니다. 금이 들지 않습니다."},
	{id: aStoneThrower, base: 280, name: "돌 던지개", int_: "A_rock_hurler", desc: "돌을 던지는 비틀림 투석기."},
	{id: aCatapult, base: 550, name: "큰 돌 던지개", int_: "A_great_rock_hurler", desc: "더 큰 돌을 더 멀리 던집니다."},
	{id: aHeavyCatapult, base: 588, name: "공성 돌 던지개", int_: "A_siege_rock_hurler", desc: "철기 제국기의 거대한 투석기."},
	{id: aBallista, base: 279, name: "발리스타", int_: "A_great_bolt_bow", desc: "커다란 화살을 쏘는 쇠뇌. 줄지어 선 적을 꿰뚫습니다."},
	{id: aHelepolis, base: 542, name: "헬레폴리스", int_: "A_rapid_bolt_bow", rng: 8, desc: "여러 층의 탑 위에서 쇠뇌를 쏘는 공성 탑."},
	{id: aPriest, base: 125, name: "사제", int_: "A_priest", desc: "신전의 사제. 적을 개종시키고 아군을 치료합니다."},
	{id: aScoutShip, base: 539, name: "척후선", int_: "A_lookout_boat", desc: "노를 젓는 가벼운 전투선."},
	{id: aWarGalley, base: 21, name: "전투 갤리", int_: "A_war_oarboat", desc: "궁수를 태운 두 줄 노 갤리선."},
	{id: aTrireme, base: 442, name: "삼단노선", int_: "A_three_bank_oarship", desc: "노를 세 줄로 젓는 빠른 전투선. 충각을 달았습니다."},
	{id: aCatTrireme, base: 420, name: "투석 삼단노선", int_: "A_stone_engine_three_banker", rng: 10, desc: "갑판에 투석기를 실은 삼단노선. 해안 건물을 부숩니다."},
	{id: aJuggernaut, base: 691, name: "거대 투석함", int_: "A_colossus_stone_ship", rng: 11, desc: "거대한 투석기를 실은 대형 전투선."},
	{id: aFireGalley, base: 1103, name: "화공 갤리", int_: "A_flame_oarboat", desc: "불붙은 기름 항아리를 던지는 갤리선."},
	{id: aFireGalley2, base: 529, name: "중장 화공 갤리", int_: "A_armoured_flame_oarboat", desc: "더 큰 불항아리를 싣습니다."},
	// 연대기 문명 고유 유닛
	{id: aImmortal, base: 77, name: "불사 부대", int_: "A_the_immortals", hp: 75, atk: 8, ma: 2, pa: 3, cost: Cost{F: 60, G: 45}, bonus: [][2]int{{8, 3}}, desc: "아케메네스 왕의 친위대. 1만 명이 늘 채워져 '불사'라 불렸습니다. 활에도 잘 버팁니다."},
	{id: aImmortalE, base: 77, name: "숙련 불사 부대", int_: "A_the_immortals_v", hp: 90, atk: 10, ma: 2, pa: 4, cost: Cost{F: 60, G: 45}, bonus: [][2]int{{8, 4}}, desc: "숙련 불사 부대."},
	{id: aEpibatai, base: 77, name: "에피바타이", int_: "A_epibatai", hp: 80, atk: 9, ma: 3, pa: 2, cost: Cost{F: 55, G: 40}, bonus: [][2]int{{16, 6}, {8, 3}}, desc: "아테네 삼단노선에 타는 해병 중장 보병. 배와 해안 싸움에 강합니다."},
	{id: aEpibataiE, base: 77, name: "숙련 에피바타이", int_: "A_epibatai_v", hp: 95, atk: 11, ma: 3, pa: 3, cost: Cost{F: 55, G: 40}, bonus: [][2]int{{16, 8}, {8, 4}}, desc: "숙련 에피바타이."},
	{id: aSpartan, base: 77, name: "스파르타 방패 창병", int_: "A_spartan_shield_spearman", hp: 110, atk: 10, ma: 4, pa: 2, spd: 0.9, cost: Cost{F: 60, G: 50}, bonus: [][2]int{{8, 6}, {1, 2}}, armor: [][2]int{{27, 0}}, desc: "어려서부터 아고게에서 길러진 스파르타의 중장 보병."},
	{id: aSpartanE, base: 77, name: "숙련 스파르타 방패 창병", int_: "A_spartan_shield_spearman_v", hp: 135, atk: 12, ma: 5, pa: 3, spd: 0.9, cost: Cost{F: 60, G: 50}, bonus: [][2]int{{8, 8}, {1, 3}}, armor: [][2]int{{27, 0}}, desc: "숙련 스파르타 방패 창병."},
	{id: aHetairoi, base: 38, name: "헤타이로이", int_: "A_hetairoi", hp: 120, atk: 12, ma: 2, pa: 2, spd: 1.4, cost: Cost{F: 70, G: 75}, desc: "마케도니아 왕의 동료 기병. 쐐기 대형으로 적진을 뚫습니다."},
	{id: aHetairoiE, base: 38, name: "숙련 헤타이로이", int_: "A_hetairoi_v", hp: 145, atk: 14, ma: 3, pa: 2, spd: 1.4, cost: Cost{F: 70, G: 75}, desc: "숙련 헤타이로이."},
	{id: aRhomphaia, base: 473, name: "롬파이아 전사", int_: "A_rhomphaia_warrior", hp: 65, atk: 13, ma: 0, pa: 1, spd: 1.05, cost: Cost{F: 55, G: 30}, bonus: [][2]int{{1, 3}, {8, 2}}, desc: "길게 휜 양손 칼 롬파이아를 휘두르는 트라키아 전사."},
	{id: aRhomphaiaE, base: 473, name: "숙련 롬파이아 전사", int_: "A_rhomphaia_warrior_v", hp: 80, atk: 16, ma: 0, pa: 2, spd: 1.05, cost: Cost{F: 55, G: 30}, bonus: [][2]int{{1, 4}, {8, 3}}, desc: "숙련 롬파이아 전사."},
	{id: aPauravaEle, base: 1132, name: "파우라바 코끼리", int_: "A_paurava_elephant", hp: 300, atk: 14, ma: 2, pa: 2, desc: "푸루 왕 포로스의 전상병. 히다스페스에서 마케도니아 긴창병과 맞섰습니다."},
	{id: aPauravaEleE, base: 1134, name: "숙련 파우라바 코끼리", int_: "A_paurava_elephant_v", hp: 360, atk: 16, ma: 2, pa: 3, desc: "숙련 파우라바 코끼리."},
}

// 고대 유닛이 들어갈 계열과 단계(기존 계열의 대체 후보, 또는 새 계열)
var ancLineTiers = map[string][]int{
	"levy":          {aClub, aAxe, aShortSword, aLongSword, aLegion},
	"spear":         {aHoplite, aPhalanx, aCenturion},
	"javelin":       {aSlinger, aSlinger2},
	"archer":        {aBowman, aImpBowman, aCompBowman},
	"mountedbow":    {aHorseArcher, aHeavyHorseArcher},
	"elearcher":     {aEleArcher, aEleArcher2},
	"scout":         {aScout},
	"knight":        {aCavalry, aHeavyCavalry, aCataphract},
	"camel":         {aCamel, aCamel2},
	"battleele":     {aWarEle, aArmorEle},
	"chariot":       {aChariot, aScythe},
	"chariotarcher": {aChariotArcher},
	"stonecart":     {aStoneThrower, aCatapult, aHeavyCatapult},
	"boltcart":      {aBallista, aHelepolis},
	"monk":          {aPriest},
	"galley":        {aScoutShip, aWarGalley, aTrireme},
	"cannonsailer":  {aCatTrireme, aJuggernaut},
	"fire":          {aFireGalley, aFireGalley2},
	"ram":           {1258, 422},
}

// 고대 전용 새 계열(일반 문명에는 없다)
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
		u.Armors = nil
		for _, a := range b.Armors {
			// 대포 갤리온선에서 복제한 투석선은 화약 병종에 속하지 않는다.
			if a[0] != 23 {
				u.Armors = append(u.Armors, a)
			}
		}
		for _, a := range d.armor {
			u.Armors = append(u.Armors, a)
		}
		GD.Units[d.id] = &u
		if up := GD.Upgrades[d.base]; up != nil {
			c := *up
			GD.Upgrades[d.id] = &c
		}
	}
	// 계열에 대체 후보로 넣는다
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

// ancAltFor: 일반 유닛 ID를 이 고대 문명이 쓰는 같은 자리의 고대 유닛으로(없으면 0)
func ancAltFor(c *CivData, id int) int {
	for _, l := range genericLines {
		for t, tier := range l.Tiers {
			if tier[0] != id {
				continue
			}
			// 같은 계열에서 이 단계 이하로 문명이 가진 가장 높은 고대 유닛
			for k := t; k >= 0; k-- {
				for _, x := range l.Tiers[k] {
					if isAncientUnit(x) && c.HasUnit(x) {
						return x
					}
				}
			}
			// 위 단계라도
			for k := t + 1; k < len(l.Tiers); k++ {
				for _, x := range l.Tiers[k] {
					if isAncientUnit(x) && c.HasUnit(x) {
						return x
					}
				}
			}
		}
	}
	// 화약·없는 병종: 역할이 비슷한 고대 유닛으로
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

// isAncientUnit: 고대 전용 유닛인가(일반 문명의 '모든 기술'에 섞이지 않게)
func isAncientUnit(id int) bool { return id >= 9200 && id < 9300 }

// ---- 고대 문명 정의 ----

type ancCivDef struct {
	key, name, art, typ string
	mode                int // AncientBoth / AncientOnly
	lines               map[string]int
	uu                  [2]int // 고유 유닛(성)
	uuName              string
	wonder, recipe      string
	bonuses             []string
	team                string
}

var ancCivDefs = []ancCivDef{
	// 연대기·알렉산드로스 문명(두 모드 모두)
	{key: "achaemenid", name: "아케메네스", art: "persia_anc", typ: "기마 궁병 및 보병 문명", mode: AncientBoth,
		lines: map[string]int{"levy": 4, "spear": 2, "archer": 3, "javelin": 1, "mountedbow": 2, "scout": 1, "knight": 2, "camel": 2, "chariot": 2, "battleele": 1, "stonecart": 2, "boltcart": 1, "galley": 3, "fire": 1},
		uu:    [2]int{aImmortal, aImmortalE}, uuName: "불사 부대", wonder: "페르세폴리스 아파다나", recipe: "apadana",
		bonuses: []string{"중심 회당에서 일꾼 생산 속도 +10%", "말 탄 사수 비용 -15%", "왕의 길: 교역 유닛 이동 속도 +15%"}, team: "궁술 훈련장 작업 속도 +10%"},
	{key: "athens", name: "아테네 해상 동맹", art: "hellenic", typ: "해군 및 보병 문명", mode: AncientBoth,
		lines: map[string]int{"levy": 4, "spear": 3, "archer": 2, "javelin": 2, "scout": 1, "knight": 2, "stonecart": 2, "boltcart": 2, "galley": 3, "cannonsailer": 2, "fire": 2},
		uu:    [2]int{aEpibatai, aEpibataiE}, uuName: "에피바타이", wonder: "아크로폴리스와 파르테논", recipe: "acropolis",
		bonuses: []string{"전투선 체력 +15%", "라우리온 은광: 금 채굴 +15%", "아카데미·신전 기술 연구 속도 +20%"}, team: "선착장 작업 속도 +15%"},
	{key: "lakedaimon", name: "라케다이몬", art: "hellenic", typ: "보병 문명", mode: AncientBoth,
		lines: map[string]int{"levy": 3, "spear": 3, "archer": 1, "javelin": 2, "scout": 1, "knight": 1, "stonecart": 1, "boltcart": 1, "galley": 2},
		uu:    [2]int{aSpartan, aSpartanE}, uuName: "스파르타 방패 창병", wonder: "아르테미스 오르티아 성소", recipe: "orthia",
		bonuses: []string{"보병 체력 +15%", "헤일로타이: 농부 작업 속도 +10%", "보병 생산 속도 +15%"}, team: "보병 공격력 +1"},
	{key: "makedon", name: "마케도니아 왕국", art: "hellenic", typ: "기병 및 공성 문명", mode: AncientBoth,
		lines: map[string]int{"levy": 3, "spear": 3, "archer": 2, "javelin": 1, "mountedbow": 1, "scout": 1, "knight": 3, "stonecart": 3, "boltcart": 2, "galley": 2},
		uu:    [2]int{aHetairoi, aHetairoiE}, uuName: "헤타이로이", wonder: "아이가이 궁전", recipe: "aigai",
		bonuses: []string{"공성 무기 비용 -25%", "장창 보병(호플리테스 계열) 근접 방어 +1", "기병 시야 +2"}, team: "공성 공방 작업 속도 +20%"},
	{key: "thracia", name: "트라키아 부족", art: "thrace", typ: "보병 및 척후 문명", mode: AncientBoth,
		lines: map[string]int{"levy": 3, "spear": 1, "archer": 2, "javelin": 2, "mountedbow": 1, "scout": 1, "knight": 2, "stonecart": 1, "galley": 1},
		uu:    [2]int{aRhomphaia, aRhomphaiaE}, uuName: "롬파이아 전사", wonder: "카잔락 고분", recipe: "tumulus",
		bonuses: []string{"금 채굴 +10%", "물매병(펠타스트) 비용 -20%", "보병 이동 속도 +10%"}, team: "척후 계열 체력 +10%"},
	{key: "paurava", name: "파우라바 왕국", art: "india_anc", typ: "코끼리 및 전차 문명", mode: AncientBoth,
		lines: map[string]int{"levy": 2, "spear": 1, "archer": 2, "javelin": 1, "elearcher": 2, "scout": 1, "knight": 1, "chariot": 2, "battleele": 2, "stonecart": 1, "galley": 2},
		uu:    [2]int{aPauravaEle, aPauravaEleE}, uuName: "파우라바 코끼리", wonder: "탁실라 대탑", recipe: "stupa",
		bonuses: []string{"코끼리 비용 -15%", "전차 체력 +20%", "숲 채집 +10%"}, team: "기마 훈련장 작업 속도 +15%"},
	// 로마의 귀환(1편) 문명: 고대 게임 전용
	{key: "ashur", name: "아시리아 제국", art: "mesopotamia", typ: "궁병 문명", mode: AncientOnly,
		lines:  map[string]int{"levy": 4, "spear": 1, "archer": 3, "javelin": 1, "mountedbow": 2, "chariotarcher": 1, "scout": 1, "knight": 2, "chariot": 2, "stonecart": 2, "boltcart": 2, "galley": 2},
		wonder: "니네베 궁전", recipe: "assyrian_palace",
		bonuses: []string{"주민 이동 속도 +10%", "궁병 공격 속도 +25%"}, team: "궁술 훈련장 작업 속도 +10%"},
	{key: "babylon", name: "바빌로니아 왕국", art: "mesopotamia", typ: "방어 문명", mode: AncientOnly,
		lines:  map[string]int{"levy": 3, "spear": 1, "archer": 2, "chariotarcher": 1, "scout": 1, "knight": 1, "chariot": 2, "battleele": 2, "stonecart": 3, "boltcart": 1, "galley": 2},
		wonder: "바벨의 지구라트", recipe: "ziggurat",
		bonuses: []string{"성벽·탑 체력 +100%", "석재 채굴 +30%", "사제 신앙 회복 +50%"}, team: "탑 사거리 +1"},
	{key: "carthage", name: "카르타고 공화국", art: "levant_anc", typ: "코끼리 및 해군 문명", mode: AncientOnly,
		lines:  map[string]int{"levy": 3, "spear": 3, "archer": 2, "javelin": 2, "elearcher": 2, "scout": 1, "knight": 2, "camel": 1, "battleele": 2, "stonecart": 2, "boltcart": 1, "galley": 3, "cannonsailer": 2, "fire": 2},
		wonder: "카르타고 코톤 군항", recipe: "cothon",
		bonuses: []string{"코끼리·호플리테스 계열 체력 +25%", "화공 갤리 공격력 +25%", "수송선 속도 +30%"}, team: "선착장 작업 속도 +10%"},
	{key: "gojoseon", name: "고조선", art: "eastasia_anc", typ: "보병 및 탑 문명", mode: AncientOnly,
		lines:  map[string]int{"levy": 5, "spear": 2, "archer": 2, "javelin": 1, "mountedbow": 1, "scout": 1, "knight": 1, "chariot": 1, "stonecart": 2, "boltcart": 2, "galley": 2},
		wonder: "고인돌 제단", recipe: "dolmen",
		bonuses: []string{"철기 제국기 단양정병(철검 보병·중장 군단 보병) 체력 +40", "사제 비용 -30%", "탑 사거리 +2"}, team: "보병 생산 속도 +10%"},
	{key: "kemet", name: "이집트 왕조", art: "egypt", typ: "전차 및 사제 문명", mode: AncientOnly,
		lines:  map[string]int{"levy": 3, "spear": 1, "archer": 2, "javelin": 1, "chariotarcher": 1, "scout": 1, "knight": 1, "camel": 1, "chariot": 2, "battleele": 1, "stonecart": 2, "boltcart": 1, "galley": 3, "fire": 1},
		wonder: "기자의 피라미드", recipe: "pyramid",
		bonuses: []string{"금 채굴 +20%", "전차 체력 +33%", "사제 사거리 +3"}, team: "신전 작업 속도 +15%"},
	{key: "hellas", name: "헬라스 동맹", art: "hellenic", typ: "보병 및 해군 문명", mode: AncientOnly,
		lines:  map[string]int{"levy": 4, "spear": 3, "archer": 2, "javelin": 1, "scout": 1, "knight": 3, "stonecart": 2, "boltcart": 2, "galley": 3, "cannonsailer": 2},
		wonder: "제우스 신전", recipe: "greek_temple",
		bonuses: []string{"호플리테스 계열 이동 속도 +30%", "전투선 이동 속도 +30%"}, team: "아카데미 작업 속도 +10%"},
	{key: "hatti", name: "하티 왕국", art: "anatolia_anc", typ: "궁병 및 공성 문명", mode: AncientOnly,
		lines:  map[string]int{"levy": 3, "spear": 1, "archer": 3, "javelin": 1, "mountedbow": 2, "chariotarcher": 1, "scout": 1, "knight": 2, "chariot": 2, "stonecart": 3, "boltcart": 2, "galley": 2},
		wonder: "하투샤 사자문", recipe: "lion_gate",
		bonuses: []string{"투석기 계열 체력 +100%", "궁병 공격력 +1", "전투선 사거리 +4"}, team: "궁수 체력 +10%"},
	{key: "aulac", name: "어우락", art: "dongson", typ: "궁병 문명", mode: AncientOnly,
		lines:  map[string]int{"levy": 3, "spear": 1, "archer": 3, "javelin": 2, "elearcher": 1, "scout": 1, "knight": 1, "battleele": 1, "stonecart": 2, "boltcart": 1, "galley": 2},
		wonder: "꼬로아 성", recipe: "bronze_drum",
		bonuses: []string{"궁병 생산 속도 +40%", "주민 체력 +5", "시장 기술 비용 -30%"}, team: "궁병 시야 +2"},
	{key: "knossos", name: "크레타 궁전국", art: "minoan", typ: "궁병 및 해군 문명", mode: AncientOnly,
		lines:  map[string]int{"levy": 3, "spear": 2, "archer": 3, "javelin": 2, "scout": 1, "knight": 1, "stonecart": 2, "boltcart": 1, "galley": 3, "cannonsailer": 2, "fire": 1},
		wonder: "크노소스 궁전", recipe: "minoan_palace",
		bonuses: []string{"각궁 사수 사거리 +2", "경작지 식량 +60", "배 비용 -30%"}, team: "선착장 작업 속도 +10%"},
	{key: "palmyra", name: "팔미라 제국", art: "levant_anc", typ: "낙타 및 교역 문명", mode: AncientOnly,
		lines:  map[string]int{"levy": 3, "spear": 1, "archer": 2, "javelin": 1, "mountedbow": 2, "scout": 1, "knight": 3, "camel": 2, "stonecart": 1, "boltcart": 1, "galley": 2},
		wonder: "벨 신전", recipe: "bel_temple",
		bonuses: []string{"주민 작업 속도 +20%(비용 +10%)", "낙타병 속도 +20%", "교역 유닛 이동 속도 +20%"}, team: "낙타 체력 +10%"},
	{key: "AncPersians", name: "고대 페르시아", art: "persia_anc", typ: "코끼리 및 기병 문명", mode: AncientOnly,
		lines:  map[string]int{"levy": 3, "spear": 1, "archer": 2, "javelin": 1, "mountedbow": 2, "elearcher": 2, "chariotarcher": 1, "scout": 1, "knight": 2, "camel": 1, "battleele": 2, "stonecart": 2, "galley": 3},
		wonder: "파사르가대의 키루스 무덤", recipe: "cyrus_tomb",
		bonuses: []string{"사냥 +60%", "코끼리 이동 속도 +30%", "삼단노선 공격 속도 +25%"}, team: "기마 훈련장 작업 속도 +10%"},
	{key: "phoenicia", name: "페니키아 도시 동맹", art: "levant_anc", typ: "해군 및 코끼리 문명", mode: AncientOnly,
		lines:  map[string]int{"levy": 3, "spear": 1, "archer": 2, "javelin": 2, "elearcher": 1, "scout": 1, "knight": 1, "battleele": 2, "stonecart": 2, "boltcart": 1, "galley": 3, "cannonsailer": 2, "fire": 2},
		wonder: "멜카르트 신전", recipe: "phoenician_temple",
		bonuses: []string{"나무 채집 +20%", "코끼리 비용 -25%", "투석 삼단노선 계열 공격 속도 +40%"}, team: "교역 수입 +10%"},
	{key: "yinshang", name: "상 왕조", art: "eastasia_anc", typ: "주민 및 성벽 문명", mode: AncientOnly,
		lines:  map[string]int{"levy": 4, "spear": 1, "archer": 2, "javelin": 1, "mountedbow": 1, "chariotarcher": 1, "scout": 1, "knight": 1, "chariot": 2, "stonecart": 2, "boltcart": 2, "galley": 2},
		wonder: "은허 궁전", recipe: "ding_palace",
		bonuses: []string{"주민 비용 -20%", "성벽 체력 +60%"}, team: "주민 생명력 +10"},
	{key: "sumer", name: "수메르 도시국가", art: "mesopotamia", typ: "공성 및 농업 문명", mode: AncientOnly,
		lines:  map[string]int{"levy": 3, "spear": 1, "archer": 2, "javelin": 1, "chariotarcher": 1, "scout": 1, "knight": 1, "chariot": 2, "stonecart": 3, "boltcart": 1, "galley": 2},
		wonder: "우르의 지구라트", recipe: "ziggurat",
		bonuses: []string{"주민 체력 +15", "투석기 계열 공격 속도 +25%", "경작지 식량 +125"}, team: "방앗간 작업 속도 +10%"},
	{key: "yamato_court", name: "야마토 왕권", art: "yamato", typ: "기병 및 해군 문명", mode: AncientOnly,
		lines:  map[string]int{"levy": 4, "spear": 1, "archer": 2, "javelin": 1, "mountedbow": 2, "scout": 1, "knight": 2, "stonecart": 1, "boltcart": 1, "galley": 3},
		wonder: "다이센 고분", recipe: "kofun",
		bonuses: []string{"기병 비용 -20%", "주민 이동 속도 +15%", "배 체력 +25%"}, team: "기병 궁수 시야 +2"},
}

// 고대 문명에서 빼는 기술(화약·성 관련)과 성(1편 문명)
// 낚싯줄(906)은 그물(65)의 선행 기술이므로 어업 연구를 가진 문명에 남겨 둔다.
var ancNoTech = map[int]bool{47: true, 64: true, 883: true, 884: true, 907: true, 908: true}
var ancCastleTech = map[int]bool{315: true, 379: true, 408: true}

func addAncientCivs() {
	rom := GD.CivByKey["roma"]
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
		// 신전 사제: 문명 정의의 계열 목록에 '성직자'가 빠져 있어 신전(수도원)에 생산 단추가 없었다
		c.unitSet[aPriest] = true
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
			if d.mode == AncientOnly && id == 82 { // 1편 문명에는 성이 없다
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

// ancientTrim: '모든 기술'로 합친 뒤 시대에 맞지 않는 것을 덜어 낸다.
// 일반 문명은 고대 전용 유닛을 갖지 않고, 고대 문명은 화약 유닛과 같은 자리의 일반 유닛(고대 대체 유닛이 있는 것)을 갖지 않는다.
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
		if u := GD.Units[id]; u != nil && hasArmor(u, 23) { // 화약 유닛
			delete(n.unitSet, id)
		}
	}
	for _, id := range []int{5, 36, 1709, 331, 440, hwachaID, heavyHwachaID} { // 핸드캐논·사석포·트레뷰셋 투석기·화차
		delete(n.unitSet, id)
	}
	for id := range ancNoTech {
		delete(n.techSet, id)
	}
	delete(n.bldSet, 236) // 화포 망루
	if n.Ancient != AncientNone {
		n.bldSet[82] = true
	}
}

// 시나리오에서 쓰는 고대 유닛 이름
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

// 고대 캠페인에서도 고유 유닛을 그대로 쓰는 일반 문명(그 시대에도 있던 병종)
var eraUUOK = map[string]bool{"gaels": true, "zhongyuan": true, "hunnic": true, "ulus": true, "eranshahr": true, "gothia": true,
	"abyssinia": true, "maghreb": true, "roma": true, "caowei": true, "shuhan": true, "dongwu": true}

// eraize: 일반 문명을 고대 캠페인용으로 바꾼다. 같은 계열·같은 단계의 고대 유닛을 주고,
// 화약·중세 병종·그 시대에 없던 고유 유닛과 고유 기술을 뺀다. 시대·건물 이름도 고대식으로 부른다.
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

// dispCivName: 화면에 보일 문명 이름(고대 캠페인에서는 일반 문명을 시대 이름으로)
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

// 고대 캠페인에서 부르는 일반 문명 이름(중세 왕조 이름 대신)
var eraNames = map[string]string{"haedong": "고대 한국", "zhongyuan": "고대 중국", "caowei": "진나라", "dongwu": "초나라",
	"ulus": "고원 기마 민족", "hunnic": "초원 유목민", "gaels": "갈리아·켈트"}

// theApp: 문명 선택 창이 지금 고르는 묶음(일반/고대)을 알려고 쓴다
var theApp *App

func ternSS(c bool, a, b []string) []string {
	if c {
		return a
	}
	return b
}

// civAllowed: 이 게임 묶음(일반/고대)에서 쓸 수 있는 문명인가
func civAllowed(c *CivData, ancient bool) bool {
	if ancient {
		return c.Ancient != AncientNone
	}
	return c.Ancient != AncientOnly
}

// ---- 고대 문명 보너스 ----

// ---- 이름 바꾸기(고대 문명이 부르는 기술·건물 이름) ----

var ancTechNames = map[int]string{}

var ancBldNames = map[BKind]string{BMonastery: "신전", BUniversity: "서기관 학당", BCastle: "요새", BBlacksmith: "장인 공방", BMill: "곡물 저장고"}

// techNameFor: 플레이어가 부르는 기술 이름
func techNameFor(p *Player, id int) string {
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

// bldNameFor: 플레이어가 부르는 건물 이름
func bldNameFor(p *Player, k BKind) string {
	if p != nil && modRT != nil {
		if n := modBldName(p.Civ, k); n != "" {
			return n
		}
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

// nameGame: 건물 이름을 주인 문명(고대)에 맞게 부르려고 현재 게임을 기억한다
var nameGame *Game

func ancBldName(e *Ent) string {
	g := nameGame
	if g == nil || e.Owner < 0 || e.Owner >= len(g.P) || g.P[e.Owner] == nil {
		return ""
	}
	p := g.P[e.Owner]
	if p.Civ == nil || p.Civ.Ancient == AncientNone {
		return ""
	}
	return ancBldNames[e.BK]
}

// ancientKeys: 고대 문명 키(가나다순)
func ancientKeys() []string {
	var out []string
	for _, c := range GD.Civs {
		if c.Ancient != AncientNone {
			out = append(out, c.Key)
		}
	}
	sort.Slice(out, func(i, j int) bool { return GD.CivByKey[out[i]].Name < GD.CivByKey[out[j]].Name })
	return out
}

var _ = strings.Contains
