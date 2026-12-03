package main

func qfAHSupers(faction string) []SFSuper {
	if faction == "fva_valentine" {
		return []SFSuper{{Key: "fva_valentine_royal_reinforcements", Name: "작전",
			Desc: "작전",
			Bld:  BWonder, Age: 3, Cost: Cost{F: 200, G: 160}, Cool: 240,
			Kind: SupSummon, Unit: "fva_valentine_knight", Count: 5, Dur: 60, Col: hexc(0x86b9ef)}}
	}
	return []SFSuper{{Key: "fva_tribes_kavegak_drums", Name: "작전",
		Desc: "작전",
		Bld:  BWonder, Age: 3, Cost: Cost{F: 150, G: 150}, Cool: 180,
		Kind: SupBuff, Dmg: 1.35, Radius: 8, Dur: 20, Col: hexc(0xe3a25c)}}
}

func qfAHNurseryDesc(faction string) string {
	if faction == "fva_valentine" {
		return "우림성 영지의 양 목장. 양을 최대 15마리까지 수용하여 식량을 얻습니다. 우리 안에서는 번식하지 않습니다."
	}
	return "부족 보급대를 위한 양 목장. 양을 최대 15마리까지 수용하여 식량을 얻습니다. 우리 안에서는 번식하지 않습니다."
}
