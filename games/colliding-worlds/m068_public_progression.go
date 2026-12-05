package main

var publicStructureTitles = map[BKind]string{
	BTownCenter:   "의정청",
	BHouse:        "공동 숙영지",
	BLumber:       "섬유 집하장",
	BMining:       "광맥 분석소",
	BMill:         "식량 분배소",
	BFarm:         "계단 경작지",
	BDock:         "조류 선착장",
	BBarracks:     "전열 연병장",
	BArchery:      "사격 교습소",
	BStable:       "기동 차고",
	BBlacksmith:   "재료 공방",
	BMarket:       "교환 회관",
	BMonastery:    "의식 학당",
	BUniversity:   "응용 연구원",
	BSiege:        "중장 조립소",
	BCastle:       "경계 사령부",
	BTower:        "감시 망루",
	BWonder:       "서약 기념관",
	BPalisade:     "목재 차단선",
	BPalGate:      "외곽 출입구",
	BWall:         "복합 방벽",
	BGate:         "방벽 관문",
	BBombard:      "곡사 거점",
	BFishTrap:     "연안 양식장",
	BPasture:      "공동 방목지",
	BFeitoria:     "교역 관사",
	BCaravanserai: "운송 역참",
	BKrepost:      "길목 보루",
	BAirbase:      "비행 정비창",
	BNursery:      "가축 집산소",
	BDefInf:       "근접 방어소",
	BDefVeh:       "장갑 저지선",
	BDefAir:       "상공 감시소",
	BSpecA:        "특임 전당",
	BSpecB:        "중장 실험장",
	BTech:         "선행 설계원",
	BShieldGen:    "차폐 지지대",
	BPowerGen:     "동력 축전소",
	BRANuclear:    "기저 발전소",
	BRAVacuum:     "압력 집속기",
}
var publicDoctrineGroup = map[string]int{
	"irkein":           0,
	"eltha":            0,
	"eva":              0,
	"capasia":          0,
	"velokia":          0,
	"leonard":          0,
	"gavin":            0,
	"krasia":           0,
	"empire":           0,
	"crownsquad":       0,
	"remnant":          0,
	"rebels":           0,
	"guard":            1,
	"ironcohort":       1,
	"sn_league":        1,
	"sn_rebels":        1,
	"sn_council":       1,
	"automata":         1,
	"republic":         1,
	"marchleague":      1,
	"reconcorps":       1,
	"resistance":       1,
	"hetebozan":        2,
	"fallenhet":        2,
	"pactguard":        2,
	"synod":            2,
	"exilefleet":       2,
	"kabilavanguard":   3,
	"kabilafleet":      3,
	"kabilareap":       3,
	"amberhivers":      3,
	"blightform":       3,
	"hellhost":         4,
	"kdaux":            4,
	"fhb_cults":        4,
	"fhb_deep":         4,
	"fhb_sect":         4,
	"fva_warlords":     4,
	"fwc_north":        4,
	"fwc_iron":         4,
	"fva_infernal":     4,
	"spacecorp":        5,
	"obsidianguild":    5,
	"bronzex":          5,
	"yamin":            5,
	"barbarians":       5,
	"kakaruku":         5,
	"cw_allies":        6,
	"cw_soviets":       6,
	"cw_panasia":       6,
	"cw_vampires":      6,
	"iloin":            6,
	"columbia":         6,
	"ibrebel":          6,
	"fva_valentine":    7,
	"fhb_romulia":      7,
	"fwc_transylvania": 7,
	"fhb_silien":       7,
	"fwc_aurelian":     7,
	"fhb_seonhwan":     7,
	"fhb_orius":        7,
	"fwc_atlantica":    7,
	"fva_nightwood":    7,
	"fwc_talons":       7,
	"fva_tribes":       8,
	"fhb_horned":       8,
	"fhb_wasteland":    8,
	"fhb_giants":       8,
	"fwc_cavern":       8,
	"fhb_halfmen":      8,
	"fwc_veinguard":    8,
}

var publicGroupStructures = [...]map[BKind]string{
	{BTownCenter: "성주청", BHouse: "거주 탑", BBarracks: "근위 연병장", BArchery: "사격 훈련관", BStable: "기갑 격납고", BSiege: "공성 조병창", BAirbase: "함재 비행장", BDock: "왕립 조선소", BBlacksmith: "왕실 병기창", BMarket: "성간 상관", BMonastery: "성좌 예배당", BUniversity: "왕립 학술원", BTech: "천문 설계국", BCastle: "원수 지휘성", BTower: "성벽 포탑", BWonder: "군주 기념궁"},
	{BTownCenter: "집행 본청", BHouse: "병영 거주구", BBarracks: "규율 훈련소", BArchery: "화력 시험장", BStable: "기계화 정비창", BSiege: "중포 공창", BAirbase: "궤도 발진대", BDock: "전단 정박지", BBlacksmith: "표준 병기창", BMarket: "보급청", BMonastery: "맹세 전당", BUniversity: "전술 연산소", BTech: "원형 개발국", BCastle: "통제 사령탑", BTower: "점방어 포대", BWonder: "집행 기념비"},
	{BTownCenter: "성좌 핵", BHouse: "공명 첨탑", BBarracks: "수련 회랑", BArchery: "광선 정렬소", BStable: "부유 조형소", BSiege: "파쇄 공명기", BAirbase: "비상 둥지", BDock: "조수 정원", BBlacksmith: "결정 단조소", BMarket: "교감 시장", BMonastery: "사념 성소", BUniversity: "기억 서고", BTech: "차원 직조실", BCastle: "서약 성채", BTower: "수정 감시탑", BWonder: "별빛 영묘"},
	{BTownCenter: "군락 심장", BHouse: "양육 굴", BBarracks: "전사 배양조", BArchery: "가시 분비샘", BStable: "변태 굴", BSiege: "산성 낭", BAirbase: "날개 둥지", BDock: "해초 부화장", BBlacksmith: "껍질 경화소", BMarket: "양분 저장낭", BMonastery: "공명 신경절", BUniversity: "형질 각인소", BTech: "유전 모체", BCastle: "모후 둥지", BTower: "뿌리 가시탑", BWonder: "대군락 모태"},
	{BTownCenter: "검은 왕좌", BHouse: "납골 회랑", BBarracks: "망자 소집소", BArchery: "저주 사격장", BStable: "악몽 마구간", BSiege: "해골 투석장", BAirbase: "박쥐 탑", BDock: "망령 나루", BBlacksmith: "흑철 대장간", BMarket: "영혼 경매장", BMonastery: "금지 제단", BUniversity: "사령 서고", BTech: "심연 균열", BCastle: "군주 묘성", BTower: "해골 첨탑", BWonder: "심연 대성당"},
	{BTownCenter: "지점 본사", BHouse: "임대 주거동", BBarracks: "경비 용역소", BArchery: "사격 대행소", BStable: "차량 대여소", BSiege: "중장비 하청소", BAirbase: "화물 비행장", BDock: "자유 항구", BBlacksmith: "무기 도매상", BMarket: "거래소", BMonastery: "계약 공증소", BUniversity: "연구 개발부", BTech: "특허 설계실", BCastle: "이사회 탑", BTower: "경비 포탑", BWonder: "대상회 본관"},
	{BTownCenter: "작전 본부", BHouse: "조립식 막사", BBarracks: "보병 훈련소", BArchery: "화기 사격장", BStable: "전차 정비창", BSiege: "포병 공창", BAirbase: "공군 기지", BDock: "해군 조선소", BBlacksmith: "병기 정비소", BMarket: "군수 보급창", BMonastery: "군종 예배소", BUniversity: "국방 연구소", BTech: "전략 기술국", BCastle: "지휘 벙커", BTower: "토치카", BWonder: "승전 기념탑"},
	{BTownCenter: "왕성", BHouse: "성하 민가", BBarracks: "기사 수련장", BArchery: "궁수 사장", BStable: "군마 마구간", BSiege: "공성 목공소", BAirbase: "비룡 둥지", BDock: "항구 조선대", BBlacksmith: "대장간", BMarket: "장터", BMonastery: "수도원", BUniversity: "마도 학원", BTech: "연금 공방", BCastle: "기사단 본성", BTower: "궁수탑", BWonder: "대성당"},
	{BTownCenter: "족장 천막", BHouse: "가죽 움막", BBarracks: "전사 집회장", BArchery: "투창 훈련장", BStable: "짐승 우리", BSiege: "투석기 작업장", BAirbase: "맹금 횃대", BDock: "뗏목 나루", BBlacksmith: "뼈 무기 작업장", BMarket: "물물 교환터", BMonastery: "주술 움막", BUniversity: "장로 회합소", BTech: "토템 조각장", BCastle: "군벌 요새", BTower: "망루", BWonder: "거석 환상열"},
}

var publicGroupTechs = [...][7][2]string{
	{{"왕실 징병령", "보병 생산 시간 -10%"}, {"근위 교범", "보병 체력 +10%"}, {"항성 항법", "공중 유닛 이동 속도 +8%"}, {"기사도 맹세", "영웅 체력 +15%"}, {"왕립 측량", "모든 유닛 시야 +1"}, {"상비 함대", "함선 체력 +10%"}, {"군주 칙령", "모든 유닛 공격 +5%"}},
	{{"표준화 생산", "차량 생산 시간 -10%"}, {"반응 장갑", "차량 체력 +10%"}, {"자동 조준", "포병 사거리 +1"}, {"집단 규율", "보병 방어 +1"}, {"연산 지휘망", "연구 속도 +10%"}, {"궤도 보급", "건설 속도 +15%"}, {"총력 집행", "모든 유닛 체력 +5%"}},
	{{"사념 공명", "능력자 체력 +20%"}, {"결정 보호막", "건물 체력 +10%"}, {"위상 도약", "모든 유닛 이동 속도 +5%"}, {"광자 집속", "공중 유닛 공격 +8%"}, {"기억 계승", "연구 속도 +12%"}, {"성좌 조율", "모든 유닛 시야 +1"}, {"별의 서약", "모든 유닛 공격 +5%"}},
	{{"급속 부화", "보병 생산 시간 -12%"}, {"키틴 경화", "근접 유닛 방어 +1"}, {"공생 채집", "식량 채집 속도 +10%"}, {"아드레날린 분비", "근접 유닛 이동 속도 +8%"}, {"재생 조직", "모든 유닛 체력 +5%"}, {"산성 침", "모든 유닛 건물 피해 +10%"}, {"카빌라 공명", "짐승 체력 +10%"}},
	{{"망자 소생", "보병 생산 비용 -8%"}, {"공포 오라", "근접 유닛 공격 +8%"}, {"영혼 수확", "에테르 채집 속도 +10%"}, {"흑철 갑주", "보병 근접 방어 +1"}, {"밤의 장막", "모든 유닛 시야 +1"}, {"저주 의식", "능력자 공격 +10%"}, {"심연 소환", "모든 유닛 체력 +5%"}},
	{{"성과급 제도", "일꾼 생산 비용 -10%"}, {"물류 최적화", "교역 수입 +15%"}, {"하청 계약", "건설 속도 +15%"}, {"용역 경호", "보병 체력 +8%"}, {"자원 선물 거래", "광석 채집 속도 +10%"}, {"신속 배송", "차량 이동 속도 +8%"}, {"독점 계약", "모든 유닛 생산 비용 -5%"}},
	{{"동원령", "보병 생산 시간 -10%"}, {"방탄 조끼", "보병 원거리 방어 +1"}, {"기계화 보병", "차량 이동 속도 +8%"}, {"항공 지원", "공중 유닛 체력 +10%"}, {"포병 관측", "포병 사거리 +1"}, {"야전 의무대", "메딕 치료 속도 +25%"}, {"총동원 체제", "모든 유닛 공격 +5%"}},
	{{"기사 서임", "보병 근접 방어 +1"}, {"전열 훈련", "보병 공격 +5%"}, {"마도 공학", "능력자 체력 +15%"}, {"성벽 축조술", "방어 시설 체력 +15%"}, {"비룡 조련", "공중 유닛 공격 +8%"}, {"순례 행렬", "메딕 치료 속도 +20%"}, {"성전 선포", "모든 유닛 체력 +5%"}},
	{{"사냥 의식", "식량 채집 속도 +12%"}, {"광폭화", "근접 유닛 공격 +10%"}, {"짐승 길들이기", "짐승 체력 +10%"}, {"유목 이동", "모든 유닛 이동 속도 +5%"}, {"뼈 갑옷", "보병 방어 +1"}, {"약탈 원정", "모든 유닛 건물 피해 +10%"}, {"피의 맹세", "모든 유닛 공격 +5%"}},
}

var publicDoctrineIndex = map[string]int{
	"irkein":           0,
	"eltha":            1,
	"eva":              2,
	"capasia":          3,
	"velokia":          4,
	"guard":            5,
	"sn_league":        6,
	"sn_rebels":        7,
	"sn_council":       8,
	"kabilavanguard":   9,
	"kabilafleet":      10,
	"kabilareap":       11,
	"cw_allies":        12,
	"cw_soviets":       13,
	"cw_vampires":      14,
	"iloin":            15,
	"columbia":         16,
	"krasia":           17,
	"leonard":          18,
	"gavin":            19,
	"fallenhet":        20,
	"hetebozan":        21,
	"empire":           22,
	"republic":         23,
	"barbarians":       24,
	"hellhost":         25,
	"kdaux":            26,
	"pactguard":        27,
	"synod":            28,
	"yamin":            29,
	"blightform":       30,
	"spacecorp":        31,
	"kakaruku":         32,
	"cw_panasia":       33,
	"fva_valentine":    34,
	"fva_tribes":       35,
	"fhb_romulia":      36,
	"fwc_transylvania": 37,
	"fhb_cults":        38,
	"fhb_silien":       39,
	"fwc_talons":       40,
	"fwc_aurelian":     41,
	"fhb_sect":         42,
	"fva_warlords":     43,
	"fva_infernal":     44,
	"fhb_halfmen":      45,
	"fhb_seonhwan":     46,
	"fhb_orius":        47,
	"exilefleet":       48,
	"obsidianguild":    49,
	"marchleague":      50,
	"crownsquad":       51,
	"amberhivers":      52,
	"ironcohort":       53,
	"automata":         54,
	"reconcorps":       55,
	"ibrebel":          56,
	"rebels":           57,
	"remnant":          58,
	"resistance":       59,
	"bronzex":          60,
	"fva_nightwood":    61,
	"fhb_horned":       62,
	"fhb_wasteland":    63,
	"fhb_deep":         64,
	"fhb_giants":       65,
	"fwc_north":        66,
	"fwc_cavern":       67,
	"fwc_iron":         68,
	"fwc_atlantica":    69,
	"fwc_veinguard":    70,
}

var publicPowerSites = map[string]BKind{}

func publicProgression(f *SFFaction) {
	index, ok := publicDoctrineIndex[f.Key]
	if !ok {
		panic("missing public doctrine")
	}
	base := 880000 + index*10
	allowed := map[BKind]bool{}
	for k := range publicStructureTitles {
		allowed[k] = sfBldOK(f, k)
	}
	publicPowerSites[f.Key] = sfPowerGenKindF(f)
	f.BldName = map[BKind]string{}
	f.BldDesc = map[BKind]string{}
	group := publicDoctrineGroup[f.Key]
	for k, title := range publicStructureTitles {
		if allowed[k] {
			if own, ok := publicGroupStructures[group][k]; ok {
				title = own
			}
			f.BldName[k] = title
		}
	}
	if f.Key == "empire" {
		f.BldName[BWonder] = "제국 성궁"
	}

	req := [7]int{-1, -1, index % 2, (index / 2) % 3, (index / 6) % 4, (index / 24) % 5, (index/120 + index%4 + 2) % 6}
	ages := [7]int{0, 0, 1, 1, 2, 2, 3}
	labs := [7]BKind{BTownCenter, BBarracks, BTownCenter, BUniversity, BTownCenter, BMarket, BTech}
	f.Techs = nil
	for i, doctrine := range publicGroupTechs[group] {
		title, effect := doctrine[0], doctrine[1]
		b := labs[i]
		if !allowed[b] {
			b = BTownCenter
		}
		prior := 0
		if req[i] >= 0 {
			prior = base + req[i]
		}
		cost := Cost{F: float64(45 + i*19 + index%5*4), W: float64(25 + (i*13)%40), G: float64(18 + i*12 + index%4*5)}
		f.Techs = append(f.Techs, SFTech{ID: base + i, Bld: b, Age: ages[i], Req: prior, Name: title, Desc: effect, Cost: cost, Time: float64(22 + i*6), Bonus: []string{effect}})
	}
	f.AgeReq = map[int][]int{1: {base}, 2: {base + 2}, 3: {base + 4}}
}
