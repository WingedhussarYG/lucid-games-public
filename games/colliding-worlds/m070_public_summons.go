package main

// publicSummons: every unit a chat code has ever summoned. A row without a code stays in the game
// data, so that older saves holding the unit still load, but it cannot be summoned and is not listed.
var publicSummons = []struct {
	code string
	unit SFUnit
	span float64 // tiles along the longest side of the model (the hull for ships); 0: the size of the older releases
	desc string  // the line in the help, when it is not the usual one
}{
	{unit: SFUnit{Key: "daybreak", Name: "새벽익", Role: RFighter, H: 1.1, HP: 3000, Atk: 80, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{unit: SFUnit{Key: "silverwing", Name: "은익상단", Role: RAirTrans, H: 5, HP: 4000, Atk: 45, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{code: "boundless citadel", span: 12, unit: SFUnit{Key: "boundless", Name: "무극성채", Role: RCapital, H: 8, HP: 30000, Atk: 1200, Blast: 3, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{unit: SFUnit{Key: "starkingcit", Name: "성왕성채", Role: RCapital, H: 8, HP: 15000, Atk: 90, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{unit: SFUnit{Key: "siriuscit", Name: "천랑성채", Role: RAssault, H: 2.6, HP: 2000, Atk: 120, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{unit: SFUnit{Key: "firstlight", Name: "서광폭풍", Role: RBomber, H: 2.6, HP: 1500, Atk: 40, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{code: "isolde", span: 9.52, desc: "미르 종족의 여왕 이졸데를 내 기지 옆에 불러옵니다",
		unit: SFUnit{Key: "azuredragon", Name: "이졸데", Role: RCapital, H: 8, Alt: 3, Proj: 9, ProjCol: hexc(0xffe27a), HP: 900, Atk: 35, AA: 1, Rng: 8, Desc: "미르 종족의 여왕. 황금빛 용의 모습으로 전장을 다스립니다."}},
	{unit: SFUnit{Key: "celestialsea", Name: "천해", Role: RCapital, H: 4.2, HP: 4500, Atk: 25, Volley: 6, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{code: "star king", span: 8.7, unit: SFUnit{Key: "starking", Name: "성왕", Role: RCapital, H: 8, HP: 12000, Atk: 25, Volley: 6, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{unit: SFUnit{Key: "astroforgeship", Name: "연성", Role: RCapital, H: 3.6, HP: 3500, Atk: 25, Volley: 5, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{code: "abyss maw", span: 10.7, unit: SFUnit{Key: "abyssdev", Name: "심연포식자", Role: RCapital, H: 8, Alt: 2.4, Proj: 11, ProjCol: hexc(0xff6f36), HP: 750, Atk: 15, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{unit: SFUnit{Key: "eternityhall", Name: "영원의 전당", Role: RCapital, H: 6, HP: 12000, Atk: 25, Volley: 6, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{unit: SFUnit{Key: "starvein", Name: "성맥성채", Role: RCapital, H: 8, HP: 15000, Atk: 90, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{unit: SFUnit{Key: "whiteaeon", Name: "백겁성채", Role: RCapital, H: 8, HP: 12000, Atk: 25, Volley: 6, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{unit: SFUnit{Key: "resonancecit", Name: "공명성채", Role: RCapital, H: 8, HP: 12000, Atk: 25, Volley: 6, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{code: "I am Void", span: 10, desc: "검은 외계 생물 보이드를 내 기지 옆에 불러옵니다",
		unit: SFUnit{Key: "void", Name: "보이드", Role: RCapital, H: 8, Alt: 1.4, Proj: 9, ProjCol: hexc(0x9a5cff), HP: 12000, Atk: 25, Volley: 6, Spd: .5, AA: 1, Rng: 8,
			Desc: "등 뒤에서 수많은 촉수가 꿈틀거리고 그 사이로 검은 에너지가 흘러나오는, 반쯤 혼령 같은 외계 생물."}},
	{code: "hollow world", span: 16.2, desc: "크라시아 공화국의 인공 행성 벨라토르를 내 기지 옆에 불러옵니다",
		unit: SFUnit{Key: "bellator", Name: "벨라토르", Role: RCapital, H: 8, Alt: 3, ProjCol: hexc(0x7fe0ff), HP: 30000, Atk: 1200, Blast: 3, Spd: .35, AA: 1, Rng: 12, Bonus: [][2]int{{clsBld2, 3000}},
			Desc: "크라시아 공화국의 기술로 만든 행성형 인공 구조물. 꽃잎처럼 열리는 주포로 모든 것을 부숩니다."}},
	{code: "the black eagle", span: 1.6, desc: "죽음의 기사단장 검독수리를 내 기지 옆에 불러옵니다",
		unit: SFUnit{Key: "blackeagle", Name: "검독수리", Role: RDuelist, H: 2, Hover: true, HP: 3000, Atk: 250, Spd: 1.35,
			Desc: "『마지막 기사단』과 『신성 연대기』에 등장하는 죽음의 기사 기사단장. 땅과 물 위를 떠서 이동합니다."}},
	{code: "he-who-laughs", span: 6.2, desc: "웃는 신의 기함 나글파르를 내 기지 옆에 불러옵니다",
		unit: SFUnit{Key: "naglfar", Name: "나글파르", Role: RCapital, H: 8, Alt: 1.6, Proj: 1, ProjCol: hexc(0xffa04a), HP: 4000, Atk: 25, Volley: 6, AA: 1, Rng: 8,
			Desc: "죽은 이들의 뼈로 만들고, 선체 아래에 죽은 신들의 시체를 매단 웃는 신의 기함."}},
}
