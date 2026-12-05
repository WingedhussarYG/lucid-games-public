package main

var publicSummons = []struct {
	code string
	unit SFUnit
}{
	{"daybreak wing", SFUnit{Key: "daybreak", Name: "새벽익", Role: RFighter, H: 1.1, HP: 3000, Atk: 80, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"silverwing trader", SFUnit{Key: "silverwing", Name: "은익상단", Role: RAirTrans, H: 5, HP: 4000, Atk: 45, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"boundless citadel", SFUnit{Key: "boundless", Name: "무극성채", Role: RCapital, H: 8, HP: 30000, Atk: 1200, Blast: 3, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"star king citadel", SFUnit{Key: "starkingcit", Name: "성왕성채", Role: RCapital, H: 8, HP: 15000, Atk: 90, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"sirius citadel", SFUnit{Key: "siriuscit", Name: "천랑성채", Role: RAssault, H: 2.6, HP: 2000, Atk: 120, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"first light storm", SFUnit{Key: "firstlight", Name: "서광폭풍", Role: RBomber, H: 2.6, HP: 1500, Atk: 40, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"azure dragon", SFUnit{Key: "azuredragon", Name: "청룡", Role: RCapital, H: 8, Alt: 3, R: publicBossRadius, Proj: 9, ProjCol: hexc(0xb4f2ff), HP: 900, Atk: 35, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"celestial sea", SFUnit{Key: "celestialsea", Name: "천해", Role: RCapital, H: 4.2, HP: 4500, Atk: 25, Volley: 6, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"star king", SFUnit{Key: "starking", Name: "성왕", Role: RCapital, H: 8, HP: 12000, Atk: 25, Volley: 6, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"astroforge", SFUnit{Key: "astroforgeship", Name: "연성", Role: RCapital, H: 3.6, HP: 3500, Atk: 25, Volley: 5, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"abyss maw", SFUnit{Key: "abyssdev", Name: "심연포식자", Role: RCapital, H: 8, Alt: 2.4, R: publicBossRadius, Proj: 11, ProjCol: hexc(0xff6f36), HP: 750, Atk: 15, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"hall of eternity", SFUnit{Key: "eternityhall", Name: "영원의 전당", Role: RCapital, H: 6, HP: 12000, Atk: 25, Volley: 6, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"starvein citadel", SFUnit{Key: "starvein", Name: "성맥성채", Role: RCapital, H: 8, HP: 15000, Atk: 90, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"white aeon citadel", SFUnit{Key: "whiteaeon", Name: "백겁성채", Role: RCapital, H: 8, HP: 12000, Atk: 25, Volley: 6, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"resonance citadel", SFUnit{Key: "resonancecit", Name: "공명성채", Role: RCapital, H: 8, HP: 12000, Atk: 25, Volley: 6, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
}
