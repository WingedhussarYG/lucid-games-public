package main

// publicSummons: the units the summon cheats create, one per role. Span is the size on the map:
// the longest side of the drawn model in tiles. The display size, selection ring and collision
// radius all follow it (publicSummonSizes in m731), so the order here is also the order of size.
// For comparison the regular flagships are 0.7 to 8.8 tiles long, half of them under 3.5.
var publicSummons = []struct {
	code string
	span float64
	unit SFUnit
}{
	{"daybreak wing", 3, SFUnit{Key: "daybreak", Name: "새벽익", Role: RFighter, H: 1.1, HP: 3000, Atk: 80, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"first light storm", 4, SFUnit{Key: "firstlight", Name: "서광폭풍", Role: RBomber, H: 2.6, HP: 1500, Atk: 40, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"silverwing trader", 4.5, SFUnit{Key: "silverwing", Name: "은익상단", Role: RAirTrans, H: 5, HP: 4000, Atk: 45, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"star king", 6.5, SFUnit{Key: "starking", Name: "성왕", Role: RCapital, H: 8, HP: 12000, Atk: 25, Volley: 6, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"boundless citadel", 9, SFUnit{Key: "boundless", Name: "무극성채", Role: RCapital, H: 8, HP: 30000, Atk: 1200, Blast: 3, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"abyss maw", 10, SFUnit{Key: "abyssdev", Name: "심연포식자", Role: RCapital, H: 8, Alt: 2.4, Proj: 11, ProjCol: hexc(0xff6f36), HP: 750, Atk: 15, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
	{"azure dragon", 11, SFUnit{Key: "azuredragon", Name: "청룡", Role: RCapital, H: 8, Alt: 3, Proj: 9, ProjCol: hexc(0xb4f2ff), HP: 900, Atk: 35, AA: 1, Rng: 8, Desc: "『신성 연대기』 소설 시리즈 원작"}},
}

// publicRetiredSummons: summons removed in public.43 because another one had the same role (six
// citadels that looked alike, two warships). A saved game that holds one loads the unit it was
// merged into (migUnit).
var publicRetiredSummons = map[string]string{
	"starkingcit": "boundless", "siriuscit": "boundless", "eternityhall": "boundless",
	"starvein": "boundless", "whiteaeon": "boundless", "resonancecit": "boundless",
	"celestialsea": "starking", "astroforgeship": "starking",
}

func publicRetiredSummon(id int) (int, bool) {
	for old, now := range publicRetiredSummons {
		if sfStableUnitID(old) == id {
			return sfStableUnitID(now), true
		}
	}
	return 0, false
}
