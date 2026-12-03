package main

import "strings"

// 6.0.0: 고구려·백제·신라(고대 전용)와 중세에서 넘어온 연대기 문명의 고대식 정리.
// 수치 근거는 권고안 비율을 이 게임의 고대 최종 병종(비늘갑 창 기수·중장 군단 보병·각궁 사수·전투 노배)에 적용한 값이다.

const (
	gaemaID60       = 9242 // 고구려 개마무사
	gaemaEID60      = 9243
	gyeolsaID60     = 9244 // 백제 결사대
	gyeolsaEID60    = 9245
	nodangID60      = 9246 // 신라 노당 쇠뇌병
	nodangEID60     = 9247
	baekjeShipID60  = 9248 // 백제 병선(선착장)
	baekjeShipEID60 = 9249
	repeaterID60    = 9262 // 촉 중갑 연발 쇠뇌병(궁술 훈련장)
	repeaterEID60   = 9263

	utIronBarding60 = 96901 // 철갑개마
	utSanseong60    = 96902 // 산성
	utOhbu60        = 96903 // 오부병 제도
	utGakgung60     = 96904 // 각궁
	utHwarang60     = 96905 // 화랑도
	utCheonbo60     = 96906 // 구진천의 천보노
)

// 고대 연구 목록이 없는 문명은 가까운 로마의 귀환 문명 목록을 빌려 쓰고, 문명 성격에 맞게 더하고 뺀다.
var ancResearchTemplate60 = map[string]string{
	"achaemenid": "eranshahr", "paurava": "eranshahr", "athens": "hellas", "lakedaimon": "hellas", "thracia": "makedon",
	"caowei": "yinshang", "shuhan": "yinshang", "dongwu": "yinshang", "goguryeo": "gojoseon", "baekje": "gojoseon", "silla": "gojoseon",
}

var ancResearchExtra60 = map[string][]int{
	"goguryeo": {96048, 96049, 96050, 96117},               // 사슬 갑옷 3종·철제 방패(기병 문명)
	"baekje":   {96048, 96049, 96117, 96122, 96037},        // 보병 갑옷·방패, 연금술(원거리 공격력)
	"silla":    {96048, 96049, 96050, 96117, 96122, 96035}, // 보병 갑옷·방패, 공학(공성 우수)
	"shuhan":   {96037},
	"paurava":  {96080},
}

func ancResearchKey60(key string) string {
	if t, ok := ancResearchTemplate60[key]; ok {
		return t
	}
	return key
}

type threeKingdom60 struct {
	key, name, typ, wonder, recipe string
	lines                          map[string]int
	uu                             CivUU
	ut                             []CivUT
	bonuses                        []string
	team                           string
}

var threeKingdoms60 = []threeKingdom60{
	{key: "goguryeo", name: "고구려", typ: "기병 및 방어 문명", wonder: "장군총", recipe: "janggun60",
		lines: map[string]int{"levy": 4, "spear": 2, "archer": 3, "javelin": 1, "mountedbow": 2, "scout": 1, "knight": 3, "stonecart": 2, "boltcart": 1, "galley": 2},
		uu:    CivUU{ID: gaemaID60, Elite: gaemaEID60, Name: "개마무사", Kind: "cavalry"},
		ut: []CivUT{{ID: utIronBarding60, Name: "철갑개마", Effect: "개마무사의 원거리 방어력 +1."},
			{ID: utSanseong60, Name: "산성 축조술", Effect: "망루·요새 체력 +20%, 사거리 +1."}},
		bonuses: []string{"모든 기병 체력 +10%", "야생동물 식량 채집 속도 +15%", "기병 갑옷 연구 비용 -15%"}, team: "척후 기병 시야 +2"},
	{key: "baekje", name: "백제", typ: "보병 및 해군 문명", wonder: "정림사지 오층석탑", recipe: "jeongnim60",
		lines: map[string]int{"levy": 4, "spear": 2, "archer": 3, "javelin": 2, "scout": 1, "knight": 2, "stonecart": 2, "boltcart": 1, "galley": 3, "fire": 2, "cannonsailer": 2},
		uu:    CivUU{ID: gyeolsaID60, Elite: gyeolsaEID60, Name: "결사대", Kind: "infantry"},
		ut: []CivUT{{ID: utOhbu60, Name: "오부병 제도", Effect: "결사대의 원거리 방어력 +1, 기병 상대 공격력 +2."},
			{ID: utGakgung60, Name: "각궁 제작", Effect: "보병 궁병 공격력 +1."}},
		bonuses: []string{"보병 궁병 목재 비용 -10%", "시장 교역 수익 +15%", "배 건조 비용 -15%", "선착장에서 고유 전투선 백제 병선 생산"}, team: "교역 수익 +10%"},
	{key: "silla", name: "신라", typ: "보병 및 쇠뇌 문명", wonder: "호국 구층목탑", recipe: "hwangnyong60",
		lines: map[string]int{"levy": 5, "spear": 3, "archer": 2, "javelin": 2, "scout": 1, "knight": 2, "stonecart": 3, "boltcart": 2, "galley": 2},
		uu:    CivUU{ID: nodangID60, Elite: nodangEID60, Name: "노당 쇠뇌병", Kind: "archer"},
		ut: []CivUT{{ID: utHwarang60, Name: "화랑도", Effect: "모든 보병의 근접·원거리 방어력 +1."},
			{ID: utCheonbo60, Name: "구진천의 천보노", Effect: "노당 쇠뇌병이 화살을 한 발 더 쏘고 사거리 +1."}},
		bonuses: []string{"보병 생산 속도 +15%", "창병(청동 방패 창병 계열) 기병 상대 공격력 +1", "성벽·성문·탑 건설 속도 +15%"}, team: "보병 생산 속도 +5%"},
}

// 위·촉·오·로마: 일반 병종은 다른 고대 문명과 같은 계열표로 다시 짠다.
// 그 문명 전용 지역 유닛(위·촉·오의 흑칠갑 기병·다층 누각선, 로마 군단 보병·화염 분사선)은 사용자 요청대로 남긴다.
var keepRegional60 = []string{"blacklacquer", "towership", "legionary", "siphonship"}

var eraLines60 = map[string]map[string]int{
	"caowei": {"levy": 4, "spear": 2, "archer": 2, "javelin": 1, "mountedbow": 2, "scout": 1, "knight": 3, "stonecart": 3, "boltcart": 2, "galley": 2},
	"shuhan": {"levy": 4, "spear": 3, "archer": 3, "javelin": 2, "scout": 1, "knight": 1, "stonecart": 2, "boltcart": 2, "galley": 2},
	"dongwu": {"levy": 4, "spear": 2, "archer": 3, "javelin": 2, "scout": 1, "knight": 1, "stonecart": 2, "boltcart": 1, "galley": 3, "fire": 2, "cannonsailer": 1},
	"roma":   {"levy": 5, "spear": 3, "archer": 2, "javelin": 2, "mountedbow": 2, "scout": 1, "knight": 2, "stonecart": 2, "boltcart": 2, "galley": 3, "fire": 2},
}

func isGaema60(u *UnitData) bool   { return u != nil && (u.ID == gaemaID60 || u.ID == gaemaEID60) }
func isGyeolsa60(u *UnitData) bool { return u != nil && (u.ID == gyeolsaID60 || u.ID == gyeolsaEID60) }
func isNodang60(u *UnitData) bool  { return u != nil && (u.ID == nodangID60 || u.ID == nodangEID60) }
func isRepeater60(u *UnitData) bool {
	return u != nil && (u.ID == repeaterID60 || u.ID == repeaterEID60)
}
func isBaekjeShip60(u *UnitData) bool {
	return u != nil && (u.ID == baekjeShipID60 || u.ID == baekjeShipEID60)
}

// 수송할 수 있는 배(수송선·백제 병선)
func isTransport60(e *Ent) bool {
	return e != nil && e.T == EUnit && e.U != nil && (e.U.Int == "troop_ferry" || isBaekjeShip60(e.U))
}

// lineSet60: 기본 유닛 + 고대 계열표 + 사제·충차
func lineSet60(lines map[string]int) map[int]bool {
	set := map[int]bool{83: true, 13: true, 17: true, 128: true, 545: true, aPriest: true}
	for _, id := range ancLineTiers["ram"] {
		set[id] = true
	}
	for k, n := range lines {
		ids := ancLineTiers[k]
		for i := 0; i < n && i < len(ids); i++ {
			set[ids[i]] = true
		}
	}
	return set
}

func ancUnit60(id, base int, name, in, cat, desc string, hp, atk, ma, pa, rng, spd, reload float64, cost Cost) *UnitData {
	u := cloneUnit57(id, base, name, in)
	u.Cat, u.Desc = cat, desc
	u.HP, u.Atk, u.MA, u.PA, u.Rng, u.Spd, u.Reload = hp, atk, ma, pa, rng, spd, reload
	u.Cost, u.Time, u.LOS, u.Acc, u.MinR, u.Blast = cost, 22, 6, 100, 0, 0
	switch cat {
	case "archer":
		u.Attacks = [][2]int{{3, int(atk)}}
		u.Armors = [][2]int{{4, int(ma)}, {3, int(pa)}, {15, 0}, {19, 0}, {31, 0}}
	case "cavalry":
		u.Attacks = [][2]int{{4, int(atk)}}
		u.Armors = [][2]int{{4, int(ma)}, {3, int(pa)}, {8, 0}, {19, 0}, {31, 0}}
	case "ship":
		u.Attacks = [][2]int{{3, int(atk)}, {16, 0}, {17, 3}, {60, 5}}
		u.Armors = [][2]int{{16, 0}, {4, int(ma)}, {3, int(pa)}, {19, 0}, {31, 0}, {60, 0}}
	default:
		u.Attacks = [][2]int{{4, int(atk)}}
		u.Armors = [][2]int{{1, 0}, {4, int(ma)}, {3, int(pa)}, {19, 0}, {31, 0}}
	}
	return u
}

func setAtk60(u *UnitData, class, v int) {
	for i := range u.Attacks {
		if u.Attacks[i][0] == class {
			u.Attacks[i][1] = v
			return
		}
	}
	u.Attacks = append(u.Attacks, [2]int{class, v})
}

func addThreeKingdomUnits60() {
	// 개마무사: 비늘갑 창 기수보다 체력 +10%, 원거리 방어 +1, 이동 속도 -10%, 비용 +25%. 첫 근접 공격 +20%.
	u := ancUnit60(gaemaID60, aCataphract, "개마무사", "GAEMA", "cavalry",
		"말과 기수가 모두 철제 찰갑을 두른 고구려 중장기병. 첫 근접 공격 피해 +20%. 느리고 비싸며 창병에 약합니다.",
		165, 14, 2, 4, 0, 1.22, 1.9, Cost{F: 75, G: 95})
	u.Time, u.LOS = 30, 6
	v := ancUnit60(gaemaEID60, gaemaID60, "숙련 개마무사", "EGAEMA", "cavalry", u.Desc, 185, 16, 3, 5, 0, 1.22, 1.9, u.Cost)
	v.Time, v.LOS = 30, 6
	// 결사대: 중장 군단 보병보다 체력 +15%, 근접 방어 +1, 비용 +20%. 체력 35% 이하에서 공격 속도 +15%.
	u = ancUnit60(gyeolsaID60, aLegion, "결사대", "GYEOLSA", "infantry",
		"황산벌의 결사대를 모티브로 한 백제 정예 보병. 체력이 35% 이하로 떨어지면 공격 속도 +15%(체력·방어는 회복하지 않음).",
		98, 14, 3, 2, 0, .96, 2, Cost{F: 60, G: 24})
	u.Time = 21
	ancUnit60(gyeolsaEID60, gyeolsaID60, "숙련 결사대", "EGYEOLSA", "infantry", u.Desc, 118, 16, 4, 3, 0, .96, 2, u.Cost).Time = 21
	// 노당 쇠뇌병: 각궁 사수보다 공격력이 높고 공격이 빠른 유리 대포형. 체력은 궁병보다 -10%.
	u = ancUnit60(nodangID60, aCompBowman, "노당 쇠뇌병", "NODANG", "archer",
		"신라 노당의 쇠뇌병. 한 발 공격력이 높고 쏘는 간격이 짧아 일반 궁병보다 강하지만 몸은 약합니다. 기병 추가 피해 +5, 보병 추가 피해 +3.",
		36, 8, 0, 0, 6, .96, 1.7, Cost{W: 40, G: 40})
	u.Time, u.LOS, u.Acc = 22, 8, 95
	u.Attacks = append(u.Attacks, [2]int{8, 5}, [2]int{1, 3})
	v = ancUnit60(nodangEID60, nodangID60, "숙련 노당 쇠뇌병", "ENODANG", "archer", u.Desc, 36, 10, 0, 1, 6, .96, 1.6, u.Cost)
	v.Time, v.LOS, v.Acc = 22, 8, 100
	v.Attacks = append(v.Attacks, [2]int{8, 6}, [2]int{1, 4})
	// 중갑 연발 쇠뇌병: 연발 쇠뇌병을 바탕으로, 한 발 공격력은 낮지만 세 발씩 쏘고(빗나갈 수 있음) 일반 궁병보다 튼튼하다.
	u = ancUnit60(repeaterID60, 73, "중갑 연발 쇠뇌병", "ARMREPEAT", "archer",
		"갑옷을 입은 촉한의 연발 쇠뇌병. 한 번에 화살 3발을 쏘며 한 발씩 빗나갈 수 있습니다. 한 발 공격력은 낮지만 일반 궁병보다 체력과 방어력이 높습니다.",
		55, 5, 1, 2, 5, .96, 3, Cost{W: 45, G: 35})
	u.Time, u.LOS, u.Acc = 20, 7, 70
	v = ancUnit60(repeaterEID60, repeaterID60, "숙련 중갑 연발 쇠뇌병", "EARMREPEAT", "archer", u.Desc, 65, 6, 1, 3, 5, .96, 3, u.Cost)
	v.Time, v.LOS, v.Acc = 18, 7, 75
	// 백제 병선: 전투 노배보다 빠르고 보병 등 땅 유닛 5기를 태울 수 있다.
	u = ancUnit60(baekjeShipID60, aWarGalley, "백제 병선", "BAEKJESHIP", "ship",
		"통나무 바닥에 판재를 올린 백제의 전투선. 전투 노배보다 빠르고 땅 유닛 5기를 태워 강과 바다로 실어 나릅니다.",
		140, 7, 0, 4, 6, 1.6, 3, Cost{W: 90, G: 35})
	u.Time, u.LOS = 30, 8
	v = ancUnit60(baekjeShipEID60, baekjeShipID60, "숙련 백제 병선", "EBAEKJESHIP", "ship", u.Desc, 165, 9, 0, 5, 6, 1.65, 3, u.Cost)
	v.Time, v.LOS = 30, 8
	for _, id := range []int{gaemaEID60, gyeolsaEID60, nodangEID60} {
		GD.Upgrades[id] = &UpgradeData{Cost: Cost{F: 650, G: 450}, Time: 60}
	}
	GD.Upgrades[repeaterEID60] = &UpgradeData{Cost: Cost{W: 500, G: 400}, Time: 50}
	GD.Upgrades[baekjeShipEID60] = &UpgradeData{Cost: Cost{W: 500, G: 350}, Time: 50}
	genericLines = append(genericLines,
		Line{Key: "armrepeater", Bld: BArchery, Tiers: [][]int{{repeaterID60}, {repeaterEID60}}, Ages: []int{2, 3}},
		Line{Key: "baekjeship", Bld: BDock, Tiers: [][]int{{baekjeShipID60}, {baekjeShipEID60}}, Ages: []int{2, 3}})
	integratedUU[repeaterID60], integratedUU[baekjeShipID60] = true, true
	unitKeys["gaema"], unitKeys["gyeolsa"], unitKeys["nodang"] = gaemaID60, gyeolsaID60, nodangID60
	unitKeys["baekjeship"], unitKeys["armrepeater"] = baekjeShipID60, repeaterID60
}

func addThreeKingdomTechs60() {
	for _, d := range []struct {
		id         int
		name, desc string
		cost       Cost
	}{
		{utIronBarding60, "철갑개마", "개마무사의 원거리 방어력 +1.", Cost{F: 500, G: 400}},
		{utSanseong60, "산성 축조술", "망루·요새 체력 +20%, 사거리 +1.", Cost{W: 400, S: 300}},
		{utOhbu60, "오부병 제도", "결사대의 원거리 방어력 +1, 기병 상대 공격력 +2.", Cost{F: 400, G: 300}},
		{utGakgung60, "각궁 제작", "보병 궁병 공격력 +1.", Cost{W: 450, G: 350}},
		{utHwarang60, "화랑도", "모든 보병의 근접·원거리 방어력 +1.", Cost{F: 450, G: 350}},
		{utCheonbo60, "구진천의 천보노", "노당 쇠뇌병이 화살을 한 발 더 쏘고 사거리 +1.", Cost{W: 500, G: 450}},
	} {
		GD.Techs[d.id] = &TechData{ID: d.id, Name: d.name, Int: d.name, Desc: d.desc, Cost: d.cost, Time: 60}
	}
	utEffects[utIronBarding60] = func(g *Game, p *Player) { p.mod(isGaema60, "pa", 1) }
	utEffects[utSanseong60] = func(g *Game, p *Player) { p.Eco.BldHP += 0 } // 건물 쪽 효과는 sanseongMul60에서
	utEffects[utOhbu60] = func(g *Game, p *Player) { p.mod(isGyeolsa60, "pa", 1); p.mod(isGyeolsa60, "vs8", 2) }
	utEffects[utGakgung60] = func(g *Game, p *Player) { p.mod(selFootArc, "atk", 1) }
	utEffects[utHwarang60] = func(g *Game, p *Player) { p.mod(selInf, "ma", 1); p.mod(selInf, "pa", 1) }
	utEffects[utCheonbo60] = func(g *Game, p *Player) { p.mod(isNodang60, "proj", 1); p.mod(isNodang60, "rng", 1) }
}

func addThreeKingdoms60() {
	ch := GD.CivByKey["gojoseon"]
	for _, d := range threeKingdoms60 {
		if GD.CivByKey[d.key] != nil {
			continue
		}
		c := &CivData{Key: d.key, Name: d.name, DLC: "삼국(고대)", Type: d.typ, Bonuses: d.bonuses, Team: d.team, Art: ch.Art, Ancient: AncientOnly}
		c.Wonder.Name, c.Wonder.Recipe, c.Wonder.Verified = d.wonder, d.recipe, true
		c.unitSet, c.techSet, c.bldSet = lineSet60(d.lines), map[int]bool{}, map[int]bool{}
		for id := range ch.bldSet {
			c.bldSet[id] = true
		}
		c.bldSet[82] = true
		c.UU = []CivUU{d.uu}
		c.unitSet[d.uu.ID], c.unitSet[d.uu.Elite] = true, true
		c.UT = append([]CivUT(nil), d.ut...)
		if d.key == "baekje" {
			c.unitSet[baekjeShipID60], c.unitSet[baekjeShipEID60] = true, true
			c.UU = append(c.UU, CivUU{ID: baekjeShipID60, Elite: baekjeShipEID60, Name: "백제 병선", Kind: "ship"})
		}
		setAncientResearch52(c)
		c.Index = len(GD.Civs)
		GD.Civs = append(GD.Civs, c)
		GD.CivByKey[c.Key] = c
		syncCiv57(c)
	}
}

// 위·촉·오·로마의 중세 병종을 고대 계열표로 바꾼다. 고유 유닛·영웅·고유 기술은 남기되 촉 전차는 중갑 연발 쇠뇌병으로 바꾼다.
func eraizeChronicle60() {
	for key, lines := range eraLines60 {
		c := GD.CivByKey[key]
		if c == nil {
			continue
		}
		set := lineSet60(lines)
		for _, l := range genericLines {
			if !inString57(l.Key, keepRegional60...) {
				continue
			}
			for _, tier := range l.Tiers {
				for _, id := range tier {
					if c.unitSet[id] {
						set[id] = true
					}
				}
			}
		}
		var uus []CivUU
		for _, uu := range c.UU {
			switch uu.ID {
			case 1962: // 촉 전차(공성 무기) 폐기
				uu = CivUU{ID: repeaterID60, Elite: repeaterEID60, Name: "중갑 연발 쇠뇌병", Kind: "archer"}
			}
			set[uu.ID] = true
			if uu.Elite != 0 {
				set[uu.Elite] = true
			}
			uus = append(uus, uu)
		}
		c.UU = uus
		c.unitSet = set
		c.Ancient = AncientOnly
		c.bldSet[82] = true
		syncCiv57(c)
	}
	// 연노 탄창은 촉 전차 대신 중갑 연발 쇠뇌병에 적용된다(궁병 선택자에 포함).
	if t := GD.Techs[1069]; t != nil {
		t.Desc = "궁병과 중갑 연발 쇠뇌병이 화살을 한 발 더 쏩니다."
	}
	if c := GD.CivByKey["shuhan"]; c != nil {
		for i := range c.UT {
			if c.UT[i].ID == 1069 {
				c.UT[i].Effect = "궁병과 중갑 연발 쇠뇌병이 화살을 한 발 더 쏩니다."
			}
		}
	}
	if c := GD.CivByKey["dongwu"]; c != nil {
		for i, b := range c.Bonuses {
			if strings.Contains(b, "경선 수리") || strings.Contains(b, "건선거") {
				c.Bonuses[i] = "전투선 이동 속도 +15%"
			}
		}
	}
}

func addRevision60() {
	addThreeKingdomUnits60()
	addThreeKingdomTechs60()
	eraizeChronicle60()
	addThreeKingdoms60()
	for i, c := range GD.Civs {
		c.Index = i
	}
	// 중국 연발 쇠뇌병과 촉 중갑 연발 쇠뇌병, 신라 노당 쇠뇌병 이름 정리(외국어 표기는 번역 묶음에서)
	describeThreeKingdoms60()
	fixMalkhaz60()
	// 투피 대기념물: 자연 경관(이구아수 폭포) 대신 건축 유산인 투피남바 방책 마을(wonder60.go)
	if c := GD.CivByKey["tupinamba"]; c != nil {
		c.Wonder.Name, c.Wonder.Recipe, c.Wonder.Verified = "투피남바 방책 마을", "tupinamba60", true
	}
}

func describeThreeKingdoms60() {
	for _, k := range threeKingdoms60 {
		c := GD.CivByKey[k.key]
		c.Bonuses = k.bonuses
		c.Team = k.team
	}
}

// ---- 효과 연결부 ----

// 결사대 최후 항전: 체력 35% 이하에서 공격 간격 1/1.15
func reloadMul60(e *Ent) float64 {
	if e != nil && isGyeolsa60(e.U) && e.St != nil && e.HP <= e.St.HP*.35 {
		return 1 / 1.15
	}
	return 1
}

// 신라: 성벽·성문·탑 건설 속도 +15%
func buildMul60(p *Player, k BKind) float64 {
	if p != nil && p.Civ != nil && p.Civ.Key == "silla" && (k == BWall || k == BGate || k == BTower || k == BPalisade) {
		return 1.15
	}
	return 1
}

// 고구려: 기병 갑옷 연구 비용 -15%
func techCostMul60(p *Player, id int) float64 {
	if p != nil && p.Civ != nil && p.Civ.Key == "goguryeo" && (id == 96042 || id == 96045 || id == 96050) {
		return .85
	}
	return 1
}

// 고구려 산성: 망루·요새 체력 +20%, 사거리 +1
func sanseong60(p *Player, k BKind) bool {
	return p != nil && p.Techs[utSanseong60] && (k == BTower || k == BCastle)
}

// selWarship60: 싸우는 배(고깃배·수송선·무역 범선 제외)
func selWarship60(u *UnitData) bool { return u.Cat == "ship" && u.Atk > 0 }

// 말하즈얀 연대(아르메니아 고유 유닛, 1811): 성직자 분류의 잔재를 걷어 내고 보병으로 둔다.
// 치유·유물 운반은 없다. 반경 3칸 보병 +10% 지휘 효과는 combat57.go.
const malkhazID60 = 1811

func fixMalkhaz60() {
	u := GD.Units[malkhazID60]
	if u == nil {
		return
	}
	u.Cat = "infantry"
	arm := u.Armors[:0:0]
	for _, a := range u.Armors {
		if a[0] != 25 { // 성직자 방어 계열 제거
			arm = append(arm, a)
		}
	}
	u.Armors = arm
}
