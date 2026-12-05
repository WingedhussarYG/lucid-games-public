package main

func init() {
	sfDefine(&SFFaction{Key: "ibrebel", Name: "진영", NameEn: "Faction", Franchise: "bdac", Origin: bdacOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"항목", "항목", ""},
		Pal:     SFPal{Main: hexc(0x38383e), Sec: hexc(0x8e1b1b), Acc: hexc(0xe8402a), Metal: hexc(0x5a5d63), Glow: hexc(0xff3020), Dark: hexc(0x141416)},
		ProjCol: hexc(0xff3020), Style: "bdac_ibrebel",
		Voice: SFVoice{Lang: "en_ibrebel", FX: 1},
		BldName: map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BStable: "시설", BSiege: "시설",
			BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설", BCastle: "시설",
			BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BWonder: "시설",
			BSpecA: "시설", BSpecB: "시설", BWall: "시설", BGate: "시설",
		},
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
			BSiege:      "",
			BAirbase:    "",
			BBlacksmith: "",
			BUniversity: "",
			BMarket:     "",
			BCastle:     "",
			BTower:      "",
			BDefInf:     "",
			BDefVeh:     "",
			BDefAir:     "",
			BWonder:     "",
			BSpecA:      "",
			BSpecB:      "",
		},
		Build: buildBdacIbrebel,
	})
}

func buildBdacIbrebel(f *SFFaction) {

	publicRegisterUnit(f, 50050, "ibrebel_saboteur", "")
	publicRegisterUnit(f, 50051, "ibrebel_militant", "")
	publicRegisterUnit(f, 50052, "ibrebel_rocket", "")
	publicRegisterUnit(f, 50053, "ibrebel_fanatic", "")
	publicRegisterUnit(f, 50054, "ibrebel_bh", "ibrebel_bh")
	publicRegisterUnit(f, 50055, "ibrebel_bh2", "ibrebel_bh")
	publicRegisterUnit(f, 50056, "ibrebel_shadow", "")
	publicRegisterUnit(f, 50057, "ibrebel_commando", "")
	publicRegisterUnit(f, 50058, "ibrebel_buggy", "ibrebel_buggy")
	publicRegisterUnit(f, 50059, "ibrebel_buggy2", "ibrebel_buggy")
	publicRegisterUnit(f, 50060, "ibrebel_bike", "")
	publicRegisterUnit(f, 50061, "ibrebel_scorpion", "ibrebel_pinafi")
	publicRegisterUnit(f, 50062, "ibrebel_scorpion2", "ibrebel_pinafi")
	publicRegisterUnit(f, 50063, "ibrebel_mesilib", "")
	publicRegisterUnit(f, 50064, "ibrebel_stealth", "")
	publicRegisterUnit(f, 50065, "ibrebel_harvester", "")
	publicRegisterUnit(f, 50066, "ibrebel_loru", "")
	publicRegisterUnit(f, 50067, "ibrebel_drone", "")
	publicRegisterUnit(f, 50068, "ibrebel_reckoner", "")
	publicRegisterUnit(f, 50069, "ibrebel_beam", "")
	publicRegisterUnit(f, 50070, "ibrebel_specter", "")
	publicRegisterUnit(f, 50071, "ibrebel_effigy", "")
	publicRegisterUnit(f, 50072, "ibrebel_venom", "")
	publicRegisterUnit(f, 50073, "ibrebel_gereka", "")
	publicRegisterUnit(f, 50074, "ibrebel_voma", "")
	publicRegisterUnit(f, 50075, "ibrebel_hover", "")
	publicRegisterUnit(f, 50076, "ibrebel_fisher", "")
	publicRegisterUnit(f, 50077, "ibrebel_emissary", "")

	publicRegisterUnit(f, 50078, "ibrebel_zalibod", "")
	publicRegisterUnit(f, 50079, "ibrebel_awakened", "")
	publicRegisterUnit(f, 50080, "ibrebel_ludirin", "")
	publicRegisterUnit(f, 50081, "ibrebel_enlightened", "")
	publicRegisterUnit(f, 50082, "ibrebel_stomper", "")
	publicRegisterUnit(f, 50083, "ibrebel_nigufut", "")

	publicRegisterUnit(f, 50084, "ibrebel_redeemer", "")
}
