package main

func gaviMonumentSupports(key string) []SFSuper {
	switch key {
	case "fhb_romulia":
		return []SFSuper{{Key: "fhb_romulia_storm_reinforcements", Name: "작전",
			Desc: "작전",
			Bld:  BWonder, Age: 3, Cost: Cost{F: 200, G: 180}, Cool: 240,
			Kind: SupSummon, Unit: "fhb_romulia_semomot", Count: 4, Dur: 60, Col: hexc(0x91d8ff)}}
	case "fhb_seonhwan":
		return []SFSuper{{Key: "fhb_seonhwan_celestial_comet", Name: "작전",
			Desc: "작전",
			Bld:  BWonder, Age: 3, Cost: Cost{W: 160, G: 220}, Cool: 210,
			Kind: SupStrike, Dmg: 260, Radius: 4, Delay: 3, Count: 1, Col: hexc(0x85f1ce)}}
	case "fhb_silien":
		return []SFSuper{{Key: "fhb_silien_flamebird_kings_resolve", Name: "작전",
			Desc: "작전",
			Bld:  BWonder, Age: 3, Cost: Cost{F: 180, G: 180}, Cool: 180,
			Kind: SupBuff, Dmg: 1.35, Radius: 8, Dur: 20, Col: hexc(0xa3f1d2)}}
	case "fhb_halfmen":
		return []SFSuper{{Key: "fhb_halfmen_ancestral_barrage", Name: "작전",
			Desc: "작전",
			Bld:  BWonder, Age: 3, Cost: Cost{W: 200, G: 180}, Cool: 200,
			Kind: SupStrike, Dmg: 220, Radius: 4.5, Delay: 2.5, Count: 1, Col: hexc(0xffb655)}}
	}
	return nil
}

func gaviNurseryDescription(key string) string {
	switch key {
	case "fhb_romulia":
		return "로물리아 보급대를 위한 양 목장. 양을 최대 15마리 수용하여 식량을 얻으며 우리 안에서는 번식하지 않습니다."
	case "fhb_seonhwan":
		return "선환 농촌의 양 목장. 양을 최대 15마리 수용하여 식량을 얻으며 우리 안에서는 번식하지 않습니다."
	case "fhb_silien":
		return "실리엔 영지의 숲 가장자리 목장. 양을 최대 15마리 수용하여 식량을 얻으며 우리 안에서는 번식하지 않습니다."
	case "fhb_halfmen":
		return "하프맨 요새의 산악 보급 목장. 양을 최대 15마리 수용하여 식량을 얻으며 우리 안에서는 번식하지 않습니다."
	}
	return ""
}
