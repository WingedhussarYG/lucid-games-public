package main

func init() {
	sfDefine(&SFFaction{Key: "eva", Name: "진영", NameEn: "Faction", Franchise: "ryp", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"항목", "항목", ""},
		Pal:     SFPal{Main: hexc(0xede3cc), Sec: hexc(0xc9a227), Acc: hexc(0x8e1b1b), Metal: hexc(0x3a3a3f), Glow: hexc(0xffd070), Dark: hexc(0x2a2620)},
		ProjCol: hexc(0xffc040), Style: "ryp_eva",
		Voice: SFVoice{Lang: "en_sard", FX: 1, Pitch: 0.92},
		BldName: map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설", BFarm: "시설",
			BDock: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설",
			BAirbase: "시설", BMarket: "시설", BCastle: "시설", BUniversity: "시설", BBlacksmith: "시설",
			BTower: "시설", BWonder: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설",
			BWall: "시설", BGate: "시설",
		},
		BldDesc: map[BKind]string{
			BTownCenter: "",
			BHouse:      "",
			BMining:     "",
			BMill:       "",
			BBarracks:   "",
			BArchery:    "",
			BStable:     "",
			BSiege:      "",
			BAirbase:    "",
			BMarket:     "",
			BCastle:     "",
			BWonder:     "",
		},
		NoBld: map[BKind]bool{BNursery: true},
		Build: buildEva,
	})
}

func buildEva(f *SFFaction) {

	publicRegisterUnit(f, 50175, "evx_worker", "")

	publicRegisterUnit(f, 50176, "evx_repufuf_sword", "")
	publicRegisterUnit(f, 50177, "evx_repufuf_rifle", "")
	publicRegisterUnit(f, 50178, "evx_incinerator", "")
	publicRegisterUnit(f, 50179, "evx_suk", "")
	publicRegisterUnit(f, 50180, "evx_stp_manisez", "")

	publicRegisterUnit(f, 50181, "evx_manisez", "sard")
	publicRegisterUnit(f, 50182, "evx_manisez_elite", "sard")

	publicRegisterUnit(f, 50183, "evx_artillery_drone", "")
	publicRegisterUnit(f, 50184, "evx_kufupab", "")
	publicRegisterUnit(f, 50185, "evx_harvester", "")

	publicRegisterUnit(f, 50186, "evx_nipemu", "")
	publicRegisterUnit(f, 50187, "evx_netikel", "")
	publicRegisterUnit(f, 50188, "evx_hammer", "")
	publicRegisterUnit(f, 50189, "evx_buzano", "")

	publicRegisterUnit(f, 50190, "evx_potuza", "")
	publicRegisterUnit(f, 50191, "evx_laraneb", "")
	publicRegisterUnit(f, 50192, "evx_banefep", "")

	publicRegisterUnit(f, 50193, "evx_fisher", "")
	publicRegisterUnit(f, 50194, "evx_barge", "")
	publicRegisterUnit(f, 50195, "evx_trader", "")
}
