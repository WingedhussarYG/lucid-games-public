package main

func init() {
	sfDefine(&SFFaction{Key: "synod", Name: "진영", NameEn: "Faction", Franchise: "ffr", Origin: "세계관",
		Type:    "진영",
		Desc:    "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: hexc(0x6e4aa0), Sec: hexc(0x3e2a66), Acc: hexc(0x58c8ff), Metal: hexc(0xa496c8), Glow: hexc(0x60c8ff), Dark: hexc(0x221634)},
		ProjCol: hexc(0x60d8ff), Style: "ffr_sive",
		Voice: SFVoice{Lang: "bituter", FX: 0, Pitch: 0.85},
		BldName: map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설", BFarm: "시설",
			BNursery: "시설", BDock: "시설", BBarracks: "시설", BStable: "시설", BAirbase: "시설",
			BBlacksmith: "시설", BUniversity: "시설", BCastle: "시설", BTower: "시설", BMarket: "시설",
			BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BSpecB: "시설",
			BWonder: "시설", BWall: "시설", BGate: "시설",
		},
		NoBld:  map[BKind]bool{BSiege: true},
		BldReq: map[BKind]BKind{BSpecB: BAirbase},
		BldDesc: map[BKind]string{
			BTownCenter: "",
			BHouse:      "",
			BMining:     "",
			BLumber:     "",
			BMill:       "",
			BFarm:       "",
			BNursery:    "",
			BDock:       "",
			BBarracks:   "",
			BStable:     "",
			BAirbase:    "",
			BBlacksmith: "",
			BUniversity: "",
			BCastle:     "",
			BTower:      "",
			BDefInf:     "",
			BDefVeh:     "",
			BDefAir:     "",
			BMarket:     "",
			BSpecB:      "",
			BWonder:     "",
			BWall:       "",
			BGate:       "",
		},
		AgeReq: map[int][]int{2: {79660}, 3: {79661}},
		Build:  buildSynod,
	})
}

func buildSynod(f *SFFaction) {

	publicRegisterUnit(f, 50305, "has_laborer", "")
	publicRegisterUnit(f, 50306, "has_bogale", "")

	publicRegisterUnit(f, 50307, "has_runt", "")
	publicRegisterUnit(f, 50308, "has_fipale", "")
	publicRegisterUnit(f, 50309, "has_hunter", "")
	publicRegisterUnit(f, 50310, "has_suicide", "")
	publicRegisterUnit(f, 50311, "has_vivani", "")

	publicRegisterUnit(f, 50312, "has_ghost", "")
	publicRegisterUnit(f, 50313, "has_chopper", "")
	publicRegisterUnit(f, 50314, "has_reromi", "")
	publicRegisterUnit(f, 50315, "has_tasizi", "")

	publicRegisterUnit(f, 50316, "has_dufope", "")
	publicRegisterUnit(f, 50317, "has_vampire", "")
	publicRegisterUnit(f, 50318, "has_engineer", "")
	publicRegisterUnit(f, 50319, "has_spirit", "")

	publicRegisterUnit(f, 50320, "has_tarulu", "")
	publicRegisterUnit(f, 50321, "has_suzula", "")
	publicRegisterUnit(f, 50322, "has_zufafos", "")
	publicRegisterUnit(f, 50323, "has_kikibik", "")

	publicRegisterUnit(f, 50324, "has_lize", "")
	publicRegisterUnit(f, 50325, "has_zogu", "")

	publicRegisterUnit(f, 50326, "has_thorn", "")
	publicRegisterUnit(f, 50327, "has_fisher", "")
	publicRegisterUnit(f, 50328, "has_lander", "")
	f.U(SFUnit{Key: "has_cargo", Name: "항목", Role: RTrader, Bld: BDock, Age: 1, H: 2.6, Note: "",
		Desc: ""})
	publicRegisterUnit(f, 50329, "has_shadow", "")
	siveSupers(f)
}

func siveSupers(f *SFFaction) {
	f.Supers = append(f.Supers,
		SFSuper{Key: "has_cleansing", Name: "항목", Bld: BCastle, Age: 2, Cost: Cost{G: 150}, Cool: 180, Kind: SupBeam, Dmg: 75, Radius: 1.4, Delay: 1.5, Dur: 10,
			Col: hexc(0x7cd8ff), Desc: ""},
		SFSuper{Key: "has_rage", Name: "항목", Bld: BCastle, Age: 2, Cool: 150, Kind: SupBuff, Dmg: 1.6, Radius: 6, Dur: 20,
			Col: hexc(0xff5a30), Desc: ""},
		SFSuper{Key: "has_vortex", Name: "항목", Bld: BCastle, Age: 2, Cool: 150, Kind: SupStrike, Dmg: 140, Radius: 2.2, Delay: 2, Count: 6,
			Col: hexc(0x8aa0ff), Desc: ""},
		SFSuper{Key: "has_lifipim", Name: "항목", Bld: BSpecB, Age: 3, Cost: Cost{G: 300, S: 200}, Cool: 360, Kind: SupStrike, Dmg: 220, Radius: 5, Delay: 5, Count: 12,
			Col: hexc(0xff7a30), Desc: ""},
		SFSuper{Key: "has_zogu_call", Name: "항목", Bld: BSpecB, Age: 3, Cool: 480, Kind: SupSummon, Unit: "has_zogu", Count: 1, Dur: 60, Delay: 2,
			Col: hexc(0x60c8ff), Desc: ""},
	)
	f.Techs = append(f.Techs,
		SFTech{ID: 79660, Bld: BBlacksmith, Age: 1, Name: "항목", Cost: Cost{W: 150, G: 200}, Time: 60,
			Desc: ""},
		SFTech{ID: 79661, Bld: BBlacksmith, Age: 2, Req: 79660, Name: "항목", Cost: Cost{W: 300, G: 400}, Time: 90,
			Desc: ""},
		SFTech{ID: 79662, Bld: BBarracks, Age: 1, Name: "항목", Cost: Cost{F: 100, G: 100}, Time: 45,
			Desc: "", Bonus: []string{"항목"}},
		SFTech{ID: 79663, Bld: BStable, Age: 2, Name: "항목", Cost: Cost{W: 150, G: 150}, Time: 60,
			Desc: "", Bonus: []string{"항목"}},
		SFTech{ID: 79664, Bld: BAirbase, Age: 2, Name: "항목", Cost: Cost{W: 125, G: 125}, Time: 50,
			Desc: "", Bonus: []string{"항목"}},
	)
}
