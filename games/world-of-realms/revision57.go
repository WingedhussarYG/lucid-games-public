package main

import (
	"sort"
	"strings"
)

const (
	panokseon57 = 9630
	sipahi57    = 9631
)

// 기존 저장의 유닛 ID와 계열 키는 유지한다. 새 병종만 새 ID를 쓴다.
func cloneUnit57(id, base int, name, internal string) *UnitData {
	u := *GD.Units[base]
	u.ID, u.Name, u.Int = id, name, internal
	u.Attacks = append([][2]int(nil), u.Attacks...)
	u.Armors = append([][2]int(nil), u.Armors...)
	GD.Units[id] = &u
	return &u
}

func nameUnits57(ids []int, name string) {
	for i, id := range ids {
		if u := GD.Units[id]; u != nil {
			oldName := u.Name
			u.Name = name
			if i%2 == 1 {
				u.Name = "숙련 " + name
			}
			u.Desc = strings.ReplaceAll(u.Desc, oldName, u.Name)
		}
	}
}

func syncCiv57(c *CivData) {
	c.Units, c.Buildings, c.Techs = nil, nil, nil
	for id, ok := range c.unitSet {
		if ok {
			c.Units = append(c.Units, id)
		}
	}
	for id, ok := range c.bldSet {
		if ok {
			c.Buildings = append(c.Buildings, id)
		}
	}
	for id, ok := range c.techSet {
		if ok {
			c.Techs = append(c.Techs, id)
		}
	}
	sort.Ints(c.Units)
	sort.Ints(c.Buildings)
	sort.Ints(c.Techs)
	for i := range c.UU {
		if u := GD.Units[c.UU[i].ID]; u != nil {
			c.UU[i].Name = u.Name
		}
	}
}

func addRevision57() {
	nameUnits57([]int{2711, 2712}, "후스카를")
	nameUnits57([]int{232, 534}, "갈로글러")
	nameUnits57([]int{879, 881}, "와카이차크")
	nameUnits57([]int{281, 531}, "프랑시스카 전사")
	nameUnits57([]int{1751, 1753}, "프라티하라 정예 기병")
	nameUnits57([]int{1811}, "말하즈얀 연대")
	nameUnits57([]int{1974}, "단양정병")
	nameUnits57([]int{1013, 1015}, "만데 소파")
	nameUnits57([]int{1790, 1792}, "백인대장")
	nameUnits57([]int{755, 757, 886, 887}, "훈족 약탈기병")
	nameUnits57([]int{41, 555, 759, 761}, "바랑인 전위대")
	nameUnits57([]int{2708, 2709}, "고트 귀족 기병대")
	for _, ids := range [][]int{{1738, 1740}, {1759, 1761}} {
		nameUnits57(ids, "팔라 왕실 근위 전차")
	}
	for _, id := range []int{1738, 1740, 1759, 1761} {
		u := GD.Units[id]
		_ = u
	}
	for _, id := range []int{2711, 2712} {
		GD.Units[id].Desc = "적 유닛에 마지막 타격을 가해 처치할 때마다 식량·목재·금을 각각 1 얻습니다."
	}
	for _, id := range []int{232, 534} {
		GD.Units[id].Desc = fieldAxeText
	}
	for _, id := range []int{282, 556} {
		u := GD.Units[id]
		u.Cat = "cavalry"
		u.Armors = [][2]int{{4, int(u.MA)}, {3, int(u.PA)}, {8, 0}, {19, 0}, {31, 0}}
		u.Desc = "군마를 탄 충격 기병. 가까운 적은 근접 공격, 먼 적은 원거리 공격합니다. 기병 추가 피해를 주지만 맘루크끼리는 적용하지 않으며, 낙타의 추가 피해를 받지 않습니다."
	}
	for _, id := range []int{1751, 1753} {
		u := GD.Units[id]
		u.HP += 35
		u.MA += 2
		u.PA += 1
		u.Spd = 1.2
		u.Armors = [][2]int{{4, int(u.MA)}, {3, int(u.PA)}, {8, 0}, {19, 0}, {31, 0}}
		u.Desc = "중기병. 공격 모드와 방패 방어 모드를 수동 전환합니다. 방어 모드에서는 근접·원거리 방어 +10, 공격 불가, 대열 최선두에 배치됩니다."
	}
	rome := GD.CivByKey["roma"]
	for i, uu := range rome.UU {
		if uu.ID == 1790 {
			rome.UU[i].Kind = "보병"
		}
	}
	for _, id := range []int{1790, 1792} {
		u := GD.Units[id]
		u.Cat, u.Spd = "infantry", .9
		u.Armors = [][2]int{{1, 0}, {4, int(u.MA)}, {3, int(u.PA)}, {19, 0}, {31, 0}}
		u.Desc = "중무장 보병 지휘관. 반경 2칸 내 다른 아군 보병의 근접·원거리 방어 +5. 여러 백인대장의 효과는 중첩되지 않습니다."
	}
	GD.Units[1811].Desc = "아르메니아 왕의 근위 연대에서 이름을 딴 중보병 지휘대. 보병 훈련장에서 생산합니다. 반경 3칸 내 다른 아군 보병의 기본 공격력·근접 방어·원거리 방어 +10%. 중첩되지 않습니다."
	for _, id := range []int{2562, 2564} {
		GD.Units[id].Desc = "공격받으면 반경 3칸 내 아군 군사 유닛의 공격력·공격 속도 +10%가 8초간 지속됩니다. 중첩되지 않습니다."
	}
	for _, id := range []int{2586, 2587} {
		GD.Units[id].Desc = "공격을 적중할 때마다 공격 속도 +5%, 최대 +30%. 8초 동안 공격하지 않으면 사라집니다."
	}
	for _, id := range []int{1701, 1703} {
		GD.Units[id].Desc = "공격할 때 적 유닛의 근접·원거리 방어를 1씩 감소시킵니다. 하한은 -1이며 마지막 타격으로부터 30초 뒤 회복됩니다."
	}
	for _, id := range []int{725, 726} {
		GD.Units[id].Desc = "적 군사 유닛을 직접 처치할 때 공격력 +1. 강화는 연구를 포함한 기본 공격력의 30%까지만 누적됩니다."
	}
	for _, id := range []int{755, 757, 886, 887} {
		GD.Units[id].Desc = "철퇴 중기병. 유닛에는 근접 공격, 건물에는 거리 3에서 폭발물을 던집니다. 반경 1칸 내 적의 이동을 5초간 막고 공격력을 20% 낮춥니다. 재사용 12초, 대상별 재적용 간격 12초."
	}
	// 고트와 바랑인의 성 유닛만 교환한다. 바랑인 병영 친위대는 그대로 둔다.
	gc, vc := GD.CivByKey["gothia"], GD.CivByKey["rusnorse"]
	for _, id := range []int{41, 555, 759, 761} {
		delete(gc.unitSet, id)
	}
	for _, id := range []int{2708, 2709} {
		delete(vc.unitSet, id)
		gc.unitSet[id] = true
	}
	vc.unitSet[41], vc.unitSet[555] = true, true
	gc.UU = []CivUU{{ID: 2708, Elite: 2709, Name: "고트 귀족 기병대", Kind: "기병"}}
	vc.UU = []CivUU{{ID: 41, Elite: 555, Name: "바랑인 전위대", Kind: "보병"}}
	for _, id := range []int{2708, 2709} {
		u := GD.Units[id]
		u.Rng, u.LOS = 0, 5
		u.Desc = "근접 중기병. 항상 대열 최선두에 섭니다. 바라보는 방향의 뒤 3칸, 폭 1.4칸 안 아군이 정면에서 날아오는 투사체에 받는 피해를 절반으로 줄입니다. 중첩되지 않습니다."
	}
	for _, id := range []int{41, 555, 759, 761} {
		GD.Units[id].Desc = "원거리 방어가 높은 바랑인 보병. 궁병과 건물에 강합니다."
	}
	for i := range gc.UT {
		if gc.UT[i].ID == 16 {
			gc.UT[i].Effect = "기마 훈련장에서도 고트 귀족 기병대를 생산합니다."
		}
	}
	if t := GD.Techs[16]; t != nil {
		t.Desc = "기마 훈련장에서도 고트 귀족 기병대를 생산합니다."
	}
	// 선박·중기병의 최종 단계는 다른 문명의 공통 유닛을 바꾸지 않는다.
	u := cloneUnit57(panokseon57, 442, "판옥선", "PANOKSEON")
	u.HP *= 1.05
	u.MA++
	u.PA++
	u.Armors = append([][2]int(nil), u.Armors...)
	for i := range u.Armors {
		if u.Armors[i][0] == 3 || u.Armors[i][0] == 4 {
			u.Armors[i][1]++
		}
	}
	u.Desc = "조선 갤리선 계열의 최종 단계. 갤리온선보다 체력 +5%, 근접·원거리 방어 +1, 추가 투사체 1발."
	up := *GD.Upgrades[442]
	GD.Upgrades[panokseon57] = &up
	kc := GD.CivByKey["haedong"]
	delete(kc.unitSet, 442)
	kc.unitSet[panokseon57] = true
	kc.UU = append(kc.UU, CivUU{ID: panokseon57, Name: "판옥선", Kind: "전투선"})
	integratedUU[panokseon57] = true
	u = cloneUnit57(sipahi57, 569, "시파히", "SIPAHI")
	u.Desc = "근위 기사와 같은 기본 능력치를 가진 튀르크 중기병. 낙타의 추가 피해를 받지 않습니다. 반경 2칸 안에 다른 아군 시파히가 있으면 초당 체력 0.5 회복."
	up = *GD.Upgrades[569]
	GD.Upgrades[sipahi57] = &up
	tc := GD.CivByKey["osman"]
	tc.unitSet[sipahi57] = true
	delete(tc.unitSet, 569)
	tc.UU = append(tc.UU, CivUU{ID: sipahi57, Name: "시파히", Kind: "기병"})
	integratedUU[sipahi57] = true
	for i := range genericLines {
		l := &genericLines[i]
		if l.Key == "galley" && !inInts(l.Tiers[2], panokseon57) {
			l.Tiers[2] = append([]int{panokseon57}, l.Tiers[2]...)
		}
		if l.Key == "knight" && !inInts(l.Tiers[2], sipahi57) {
			l.Tiers[2] = append([]int{sipahi57}, l.Tiers[2]...)
		}
	}
	for i := range tc.UT {
		if tc.UT[i].ID == 491 {
			tc.UT[i].Name = "소년 징집제"
			tc.UT[i].Effect = "시파히·예니체리 생산 비용 -15%."
		}
	}
	GD.Techs[491].Name, GD.Techs[491].Desc = "소년 징집제", "시파히·예니체리 생산 비용 -15%."
	utEffects[491] = func(g *Game, p *Player) {
		p.mul(func(u *UnitData) bool { return u.ID == sipahi57 || u.ID == 46 || u.ID == 557 }, "cost", .85)
	}
	if c := GD.CivByKey["denmark"]; c != nil {
		c.Wonder.Name, c.Wonder.Recipe, c.Wonder.Verified = "옐링 왕실 기념물군", "jelling57", true
	}
	for key, change := range map[string][2]string{} {
		c := GD.CivByKey[key]
		for i := range c.Bonuses {
			c.Bonuses[i] = strings.ReplaceAll(c.Bonuses[i], change[0], change[1])
		}
		for i := range c.UT {
			c.UT[i].Effect = strings.ReplaceAll(c.UT[i].Effect, change[0], change[1])
			if t := GD.Techs[c.UT[i].ID]; t != nil {
				t.Desc = strings.ReplaceAll(t.Desc, change[0], change[1])
			}
		}
	}
	addAncient57()
	for i, c := range GD.Civs {
		c.Index = i
		syncCiv57(c)
	}
}

type ancientUnique57 struct {
	key, name, in, cat, desc          string
	id, base                          int
	hp, atk, ma, pa, rng, spd, reload float64
	cost                              Cost
}

var ancientUniques57 = []ancientUnique57{
	{"hellas", "신성부대", "SACREDBAND", "infantry", "반경 3칸 안에 신성부대가 자신을 포함해 3기 이상 모이면 공격력 +15%. 다른 병종은 효과를 주거나 받지 않습니다.", 9270, aHoplite, 105, 9, 3, 2, 0, .9, 2, Cost{F: 65, G: 40}},
	{"kemet", "메자이 정찰병", "MEDJAY", "infantry", "빠른 보병 정찰대. 넓은 시야로 주변 적을 발견하고 모래 지형에서 20% 빠르게 이동합니다.", 9272, aShortSword, 60, 7, 1, 1, 0, 1.25, 1.8, Cost{F: 45, G: 25}},
	{"babylon", "성벽 궁병", "WALLARCHER", "archer", "탑·요새에 주둔하면 주둔 화살을 1발 더 제공하고 주둔 건물의 원거리 방어 +2. 방어 효과는 중첩되지 않습니다.", 9274, aImpBowman, 55, 6, 1, 2, 5, .9, 2.2, Cost{W: 55, G: 35}},
	{"ashur", "공성 공병", "SIEGEENGINEER", "infantry", "성벽·성문에 추가 피해 +15. 반경 3칸 내 아군 충차의 공격력 +15%, 중첩되지 않습니다.", 9276, aLongSword, 75, 9, 2, 2, 0, .85, 2.2, Cost{F: 55, G: 40}},
	{"sumer", "전투 수레", "SUMERCART", "cavalry", "느린 네 바퀴 전투 수레. 첫 근접 공격은 짧게 돌진해 기본 공격력의 50% 추가 피해를 줍니다.", 9278, aChariot, 145, 12, 3, 2, 0, .9, 2.3, Cost{F: 80, W: 50, G: 25}},
	{"hatti", "히타이트 중전차", "HITTITECHARIOT", "cavalry", "보병 전열을 돌파하는 중전차. 보병 추가 피해 +6, 첫 공격은 기본 공격력의 50% 추가 피해.", 9280, aChariot, 160, 12, 3, 2, 0, 1.1, 2.2, Cost{F: 80, W: 55, G: 35}},
	{"knossos", "팔자방패병", "FIGUREEIGHT", "infantry", "반경 2칸 내 다른 아군 보병 궁병이 받는 투사체 피해 -25%. 여러 방패병의 효과는 중첩되지 않습니다.", 9282, aHoplite, 100, 8, 3, 5, 0, .85, 2.2, Cost{F: 55, G: 35}},
	{"phoenicia", "티레 화공 방어병", "TYRIANFIRE", "infantry", "공성 무기에 추가 피해 +12. 사거리 3에서 화공 투사체를 던집니다.", 9284, aShortSword, 60, 8, 1, 2, 3, 1, 2.5, Cost{F: 40, G: 50}},
	{"carthage", "발레아레스 물매병", "BALEARIC", "archer", "사거리 6의 물매병. 궁병 추가 피해 +5.", 9286, aSlinger, 55, 5, 1, 2, 6, 1.05, 2, Cost{F: 40, G: 35}},
	{"yinshang", "과병", "GEWARRIOR", "infantry", "청동 과를 든 보병. 기병·전차 추가 피해 +10, 접근하는 기병을 긴 무기로 저지합니다.", 9288, aHoplite, 85, 8, 2, 1, 1, .95, 2, Cost{F: 55, W: 25}},
	{"gojoseon", "세형동검 전사", "SLENDERDAGGER", "infantry", "빠른 근접 보병. 기본 근접 방어가 1 이하인 적 보병에게 추가 피해 +4.", 9290, aShortSword, 70, 10, 1, 2, 0, 1.2, 1.8, Cost{F: 55, G: 25}},
	{"aulac", "꼬로아 쇠뇌병", "COLOA", "archer", "강한 단발 공격과 긴 재장전 시간을 가진 쇠뇌병.", 9292, aImpBowman, 55, 13, 1, 1, 6, .95, 4, Cost{W: 65, G: 40}},
	{"yamato_court", "고분시대 갑주병", "KOFUNWARRIOR", "infantry", "단갑을 입은 보병. 아군 요새 또는 보병 궁병의 반경 2칸 안에서 근접·원거리 방어 +2. 효과는 중첩되지 않습니다.", 9294, aLongSword, 95, 10, 4, 3, 0, .9, 2.1, Cost{F: 60, G: 40}},
	{"palmyra", "팔미라 낙타병", "PALMYRENE", "camel", "교역로 호위 기병. 모래에서 이동 속도 +20%, 반경 3칸 내 아군 교역 유닛의 근접·원거리 방어 +3. 효과는 중첩되지 않습니다.", 9296, aCamel, 110, 9, 2, 2, 0, 1.35, 2, Cost{F: 65, G: 50}},
}

func addAncient57() {
	// 삭제된 문명은 선택 목록에서 제거하되 과거 캠페인·저장 키는 아케메네스로 이행한다.
	cs := GD.Civs[:0]
	for _, c := range GD.Civs {
		if c.Key != "AncPersians" {
			cs = append(cs, c)
		}
	}
	GD.Civs = cs
	delete(GD.CivByKey, "AncPersians")
	GD.CivByKey["achaemenid"].Name = "아케메네스 제국"
	for _, c := range GD.Civs {
		if c.Ancient != AncientNone || inString57(c.Key, "caowei", "shuhan", "dongwu") {
			c.Ancient = AncientOnly
			c.bldSet[82] = true
		}
	}
	for _, d := range ancientUniques57 {
		c := GD.CivByKey[d.key]
		if c == nil || len(c.UU) != 0 {
			continue
		}
		u := cloneUnit57(d.id, d.base, d.name, d.in)
		u.Cat, u.Desc = d.cat, d.desc
		u.HP, u.Atk, u.MA, u.PA, u.Rng, u.Spd, u.Reload = d.hp, d.atk, d.ma, d.pa, d.rng, d.spd, d.reload
		u.Cost, u.Time, u.LOS, u.Acc, u.MinR, u.Blast = d.cost, 22, 6, 100, 0, 0
		u.Attacks = [][2]int{{4, int(d.atk)}}
		if d.cat == "archer" {
			u.Attacks = [][2]int{{3, int(d.atk)}}
		}
		u.Armors = [][2]int{{4, int(d.ma)}, {3, int(d.pa)}, {19, 0}, {31, 0}}
		switch d.cat {
		case "infantry":
			u.Armors = append(u.Armors, [2]int{1, 0})
		case "archer":
			u.Armors = append(u.Armors, [2]int{15, 0})
		case "cavalry":
			u.Armors = append(u.Armors, [2]int{8, 0})
		case "camel":
			u.Armors = append(u.Armors, [2]int{30, 0})
		}
		switch d.id {
		case 9272:
			u.LOS = 10
		case 9276:
			u.Attacks = append(u.Attacks, [2]int{11, 15})
		case 9280:
			u.Attacks = append(u.Attacks, [2]int{1, 6})
		case 9284:
			u.Attacks = append(u.Attacks, [2]int{20, 12})
		case 9286:
			u.Attacks = append(u.Attacks, [2]int{15, 5})
		case 9288:
			u.Attacks = append(u.Attacks, [2]int{8, 10}, [2]int{30, 7})
		case 9296:
			u.Attacks = append(u.Attacks, [2]int{8, 8})
		}
		v := cloneUnit57(d.id+1, d.id, "숙련 "+d.name, d.in+"_v")
		v.HP += 20
		v.Atk += 2
		v.MA++
		v.PA++
		for i := range v.Attacks {
			if v.Attacks[i][0] == 3 || v.Attacks[i][0] == 4 {
				v.Attacks[i][1] += 2
			}
		}
		for i := range v.Armors {
			if v.Armors[i][0] == 3 || v.Armors[i][0] == 4 {
				v.Armors[i][1]++
			}
		}
		c.UU = []CivUU{{ID: d.id, Elite: d.id + 1, Name: d.name, Kind: d.cat}}
		c.unitSet[d.id], c.unitSet[d.id+1] = true, true
		GD.Upgrades[d.id+1] = &UpgradeData{Cost: Cost{F: 650, G: 450}, Time: 60}
	}
	c := GD.CivByKey["yamato_court"]
	c.Type = "보병 및 해군 문명"
	c.Bonuses = []string{"고분시대 갑주병 생산 비용 -10%", "주민 이동 속도 +15%", "배 체력 +25%", "일반 기병은 철기 제국기부터 생산"}
	c.Team = "보병 시야 +1"
	for _, id := range []int{aHorseArcher, aHeavyHorseArcher, aScout, aHeavyCavalry, aCataphract} {
		delete(c.unitSet, id)
	}
	// 옛 키를 사용하는 기존 시나리오는 동일한 후계 문명을 참조한다.
	GD.CivByKey["AncPersians"] = GD.CivByKey["achaemenid"]
}

func inString57(v string, values ...string) bool {
	for _, x := range values {
		if v == x {
			return true
		}
	}
	return false
}
