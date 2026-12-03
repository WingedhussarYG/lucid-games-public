package main

func mofiMonumentSupports(key string) []SFSuper {
	switch key {
	case "fhb_sect":
		return []SFSuper{{
			Key: "mofi_black_pyramid_call", Name: "작전",
			Desc: "작전",
			Bld:  BWonder, Age: 3, Cost: Cost{F: 150, G: 250}, Cool: 240,
			Kind: SupSummon, Unit: "fhb_sect_grave_guard", Count: 6, Dur: 60, Col: hexc(0x6be6c3),
		}}
	case "fhb_cults":
		return []SFSuper{{
			Key: "mofi_vetupip_blessing", Name: "작전",
			Desc: "작전",
			Bld:  BWonder, Age: 3, Cost: Cost{W: 150, G: 250}, Cool: 240,
			Kind: SupBuff, Dmg: 1.4, Radius: 7, Dur: 20, Col: hexc(0xf78350),
		}}
	case "fhb_horned":
		return []SFSuper{{
			Key: "mofi_miperol_wrath", Name: "작전",
			Desc: "작전",
			Bld:  BWonder, Age: 3, Cost: Cost{F: 150, G: 200}, Cool: 240,
			Kind: SupStrike, Dmg: 320, Radius: 4, Delay: 3, Count: 1, Col: hexc(0x9bce65),
		}}
	}
	return nil
}

func mofiNurseryDesc(key string) string {
	switch key {
	case "fhb_sect":
		return "게임용 추가: 망자의 군세를 보급하는 가축 우리입니다. 가축은 최대 15마리까지 수용하며 식량을 생산합니다."
	case "fhb_cults":
		return "게임용 추가: 북방 약탈 군세의 가축 우리입니다. 가축은 최대 15마리까지 수용하며 식량을 생산합니다."
	default:
		return "게임용 추가: 뿔짐승 무리가 사냥한 짐승의 우리입니다. 가축은 최대 15마리까지 수용하며 식량을 생산합니다."
	}
}
