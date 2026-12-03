package main

import "strings"

func init() {

	sfDefine(&SFFaction{Key: "columbia", Name: "진영", NameEn: "Faction", Franchise: "ffr", Origin: "세계관",
		Type:    "진영",
		Desc:    "",
		Bonuses: []string{"", "", "", ""},
		Pal:     SFPal{Main: hexc(0x66704a), Sec: hexc(0x4a4f52), Acc: hexc(0xd9a521), Metal: hexc(0x8a8f93), Glow: hexc(0xffc46a), Dark: hexc(0x2a2d2e)},
		ProjCol: hexc(0xffd068), Style: "ffr_columbia",
		Voice: SFVoice{Lang: "en_columbia", FX: 1},
		BldName: map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설", BFarm: "시설",
			BBarracks: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설",
			BDock: "시설", BBlacksmith: "시설", BUniversity: "시설", BCastle: "시설", BMonastery: "시설",
			BMarket: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설",
			BSpecA: "시설", BSpecB: "시설", BTech: "시설", BNursery: "시설", BWonder: "시설",
			BWall: "시설", BGate: "시설",
		},
		BldReq: map[BKind]BKind{BTech: BBarracks, BSpecB: BTech},
		BldDesc: map[BKind]string{
			BTownCenter: "",
			BHouse:      "",
			BMining:     "",
			BLumber:     "",
			BMill:       "",
			BFarm:       "",
			BBarracks:   "",
			BStable:     "",
			BSiege:      "",
			BAirbase:    "",
			BDock:       "",
			BBlacksmith: "",
			BUniversity: "",
			BCastle:     "",
			BMonastery:  "",
			BMarket:     "",
			BTower:      "",
			BDefInf:     "",
			BDefVeh:     "",
			BDefAir:     "",
			BSpecA:      "",
			BSpecB:      "",
			BTech:       "",
			BNursery:    "",
			BWonder:     "",
		},
		AgeReq: map[int][]int{3: {79624}},
		Build:  buildCOLUMBIA,
	})
}

var (
	zimuOlive   = hexc(0x66704a)
	zimuOliveD  = hexc(0x4c5537)
	zimuOliveL  = hexc(0x7f8a5c)
	zimuGun     = hexc(0x4a4f52)
	zimuGunD    = hexc(0x2e3235)
	zimuSteel   = hexc(0x8a8f93)
	zimuTire    = hexc(0x1f2020)
	zimuFat     = hexc(0x5d6646)
	zimuVest    = hexc(0x4f5a3a)
	zimuSkin    = hexc(0xd9a882)
	zimuAmber   = hexc(0xffc46a)
	zimuVisor   = hexc(0x1c2a30)
	zimuGold    = hexc(0xe0a030)
	zimuHazard  = hexc(0xd9a521)
	zimuIce     = hexc(0x9fdcff)
	zimuIceL    = hexc(0xdcefff)
	zimuFire    = hexc(0xff7a22)
	zimuForer   = hexc(0xa9adb3)
	zimuForerG  = hexc(0x6ad2ff)
	zimuSentOr  = hexc(0xffa030)
	zimuNavy    = hexc(0x2c3442)
	zimuBlackAr = hexc(0x2b2f33)
)

func buildCOLUMBIA(f *SFFaction) {

	publicRegisterUnit(f, 50379, "cfw_engineer", "")
	publicRegisterUnit(f, 50380, "cfw_jackrabbit", "")

	publicRegisterUnit(f, 50381, "cfw_lineman", "")
	publicRegisterUnit(f, 50382, "cfw_mileres", "")
	publicRegisterUnit(f, 50383, "cfw_corpsman", "")
	publicRegisterUnit(f, 50384, "cfw_flamer", "flame")
	publicRegisterUnit(f, 50385, "cfw_kemaneb", "flame")
	publicRegisterUnit(f, 50386, "cfw_sniper", "")
	publicRegisterUnit(f, 50387, "cfw_cyclops", "")
	publicRegisterUnit(f, 50388, "cfw_lodage", "")

	publicRegisterUnit(f, 50389, "cfw_cutter", "")
	publicRegisterUnit(f, 50390, "cfw_mafoga", "")
	publicRegisterUnit(f, 50391, "cfw_bonado", "")
	publicRegisterUnit(f, 50392, "cfw_munizu", "")
	publicRegisterUnit(f, 50393, "cfw_togaful", "")
	publicRegisterUnit(f, 50394, "cfw_pezovi", "")
	publicRegisterUnit(f, 50395, "cfw_naroti", "")
	publicRegisterUnit(f, 50396, "cfw_fobudo", "")
	publicRegisterUnit(f, 50397, "cfw_bison", "")

	publicRegisterUnit(f, 50398, "cfw_ganimu", "hog")
	publicRegisterUnit(f, 50399, "cfw_mubopos", "hog")
	publicRegisterUnit(f, 50400, "cfw_nofamuk", "")
	publicRegisterUnit(f, 50401, "cfw_wolverine", "")
	publicRegisterUnit(f, 50402, "cfw_scorpion", "")
	publicRegisterUnit(f, 50403, "cfw_cobra", "")

	publicRegisterUnit(f, 50404, "cfw_mizuzi", "")
	publicRegisterUnit(f, 50405, "cfw_neroku", "")
	publicRegisterUnit(f, 50406, "cfw_elephant", "")

	publicRegisterUnit(f, 50407, "cfw_hornet", "")
	publicRegisterUnit(f, 50408, "cfw_nightingale", "")
	publicRegisterUnit(f, 50409, "cfw_tipilo", "tipilo")
	publicRegisterUnit(f, 50410, "cfw_condor", "tipilo")
	publicRegisterUnit(f, 50411, "cfw_zivezi", "")
	publicRegisterUnit(f, 50412, "cfw_volopip", "")

	publicRegisterUnit(f, 50413, "cfw_pusi", "")
	publicRegisterUnit(f, 50414, "cfw_grizzly", "")
	publicRegisterUnit(f, 50415, "cfw_hawk", "")
	publicRegisterUnit(f, 50416, "cfw_mantis", "")
	publicRegisterUnit(f, 50417, "cfw_sibosuf", "")
	publicRegisterUnit(f, 50418, "cfw_botitol", "")
	publicRegisterUnit(f, 50419, "cfw_tenisun", "")

	publicRegisterUnit(f, 50420, "cfw_fakami", "")
	publicRegisterUnit(f, 50421, "cfw_protector", "")
	publicRegisterUnit(f, 50422, "cfw_retriever", "")

	publicRegisterUnit(f, 50423, "cfw_fekazaf", "")
	publicRegisterUnit(f, 50424, "cfw_frigate", "")
	publicRegisterUnit(f, 50425, "cfw_fadebe", "")

	publicRegisterUnit(f, 50426, "cfw_trawler", "")
	publicRegisterUnit(f, 50427, "cfw_landing", "")
	publicRegisterUnit(f, 50428, "cfw_truck", "")

	for _, u := range f.Units {
		if u.Src != "mod" && !strings.Contains(u.Note, "한국어 표기") {
			u.Note += ""
		}
	}
	zimuSupers(f)
}

func zimuSupers(f *SFFaction) {
	f.Supers = append(f.Supers,
		SFSuper{Key: "cfw_mac", Name: "항목", Bld: BTownCenter, Age: 1, Cool: 150, Kind: SupStrike, Dmg: 650, Radius: 2.2, Delay: 2.5, Count: 1, Col: hexc(0xfff0b0),
			Desc: ""},
		SFSuper{Key: "cfw_gezabof", Name: "항목", Bld: BBarracks, Age: 2, Cost: Cost{F: 150, G: 150}, Cool: 150, Kind: SupSummon, Unit: "cfw_pusi", Count: 4, Delay: 1.5, Col: hexc(0xffa040),
			Desc: ""},
		SFSuper{Key: "cfw_archer", Name: "항목", Bld: BCastle, Age: 2, Cool: 180, Kind: SupStrike, Dmg: 110, Radius: 4, Delay: 3, Count: 10, Col: hexc(0xffb050),
			Desc: ""},
		SFSuper{Key: "cfw_carpet", Name: "항목", Bld: BAirbase, Age: 2, Cool: 180, Kind: SupStrike, Dmg: 140, Radius: 4.5, Delay: 2.5, Count: 8, Col: hexc(0xff8030),
			Desc: ""},
		SFSuper{Key: "cfw_cryo", Name: "항목", Bld: BUniversity, Age: 2, Cool: 200, Kind: SupStun, Radius: 5, Dur: 8, Delay: 1.5, Col: zimuIce,
			Desc: ""},
		SFSuper{Key: "cfw_doni", Name: "항목", Bld: BAirbase, Age: 3, Cool: 210, Kind: SupSummon, Unit: "cfw_volopip", Count: 3, Dur: 25, Delay: 1, Col: hexc(0xffc070),
			Desc: ""},
		SFSuper{Key: "cfw_danofol", Name: "항목", Bld: BSpecA, Age: 3, Cool: 300, Kind: SupSummon, Unit: "cfw_grizzly", Count: 3, Dur: 45, Delay: 1.5, Col: hexc(0xffc070),
			Desc: ""},
		SFSuper{Key: "cfw_scatter", Name: "항목", Bld: BSiege, Age: 2, Cool: 140, Kind: SupStrike, Dmg: 90, Radius: 3, Delay: 2, Count: 6, Col: hexc(0xffa040),
			Desc: ""},
		SFSuper{Key: "cfw_beacon", Name: "항목", Bld: BMonastery, Age: 2, Cool: 180, Kind: SupSummon, Unit: "cfw_protector", Count: 4, Dur: 40, Delay: 1, Col: zimuSentOr,
			Desc: ""},
		SFSuper{Key: "cfw_napalm", Name: "항목", Bld: BSpecA, Age: 2, Cool: 150, Kind: SupStrike, Dmg: 75, Radius: 3.5, Delay: 2, Count: 8, Col: zimuFire,
			Desc: ""},
		SFSuper{Key: "cfw_hardened", Name: "항목", Bld: BCastle, Age: 1, Cool: 150, Kind: SupBuff, Dmg: 1.3, Radius: 7, Dur: 15, Col: hexc(0xffe080),
			Desc: ""},
	)
	f.Techs = append(f.Techs,
		SFTech{ID: 79620, Bld: BBarracks, Age: 1, Name: "항목", Cost: Cost{F: 100, G: 100}, Time: 60,
			Desc: "", Bonus: []string{"항목"}},
		SFTech{ID: 79621, Bld: BStable, Age: 2, Name: "항목", Cost: Cost{W: 150, G: 150}, Time: 70,
			Desc: "", Bonus: []string{"항목"}},
		SFTech{ID: 79622, Bld: BAirbase, Age: 2, Name: "항목", Cost: Cost{W: 150, G: 120}, Time: 60,
			Desc: "", Bonus: []string{"항목"}},
		SFTech{ID: 79623, Bld: BBlacksmith, Age: 2, Name: "항목", Cost: Cost{W: 200, G: 150}, Time: 80,
			Desc: "", Bonus: []string{"항목"}},
		SFTech{ID: 79624, Bld: BTech, Age: 2, Name: "항목", Cost: Cost{W: 250, G: 250}, Time: 70,
			Desc: "", Bonus: []string{""}},
	)
}
