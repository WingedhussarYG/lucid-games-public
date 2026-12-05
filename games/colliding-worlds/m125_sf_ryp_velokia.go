package main

func init() {
	sfDefine(&SFFaction{Key: "velokia", Name: "진영", NameEn: "Faction", Franchise: "ryp", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"항목", "", ""},
		Pal:     SFPal{Main: hexc(0x2a2a2c), Sec: hexc(0x8e1414), Acc: hexc(0xe06a1b), Metal: hexc(0x4a4d52), Glow: hexc(0xff3a20), Dark: hexc(0x121214)},
		ProjCol: hexc(0xff4020), Style: "ryp_velokia",
		Voice: SFVoice{Lang: "en_hark", FX: 3, Pitch: 0.82},
		BldName: map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설", BFarm: "시설",
			BDock: "시설", BBarracks: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설", BMarket: "시설",
			BCastle: "시설", BUniversity: "시설", BBlacksmith: "시설", BTower: "시설", BWonder: "시설",
			BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BSpecA: "시설", BWall: "시설", BGate: "시설",
		},
		BldDesc: map[BKind]string{
			BTownCenter: "",
			BHouse:      "",
			BMining:     "",
			BFarm:       "",
			BBarracks:   "",
			BStable:     "",
			BSiege:      "",
			BAirbase:    "",
			BCastle:     "",
			BWonder:     "",
			BSpecA:      "",
		},
		NoBld: map[BKind]bool{BNursery: true},
		Build: buildVelokia,
	})
}

func buildVelokia(f *SFFaction) {

	publicRegisterUnit(f, 50205, "vel_engineer", "")
	publicRegisterUnit(f, 50206, "vel_scout", "")

	publicRegisterUnit(f, 50207, "vel_light_inf", "inf")
	publicRegisterUnit(f, 50208, "vel_light_inf2", "inf")
	publicRegisterUnit(f, 50209, "vel_trooper", "")
	publicRegisterUnit(f, 50210, "vel_flamer", "")
	publicRegisterUnit(f, 50211, "vel_drugger", "")

	publicRegisterUnit(f, 50212, "vel_daroze", "")
	publicRegisterUnit(f, 50213, "vel_assault", "")
	publicRegisterUnit(f, 50214, "vel_mesilib", "")
	publicRegisterUnit(f, 50215, "vel_pebudu", "")
	publicRegisterUnit(f, 50216, "vel_missile", "")
	publicRegisterUnit(f, 50217, "vel_gosakav", "")
	publicRegisterUnit(f, 50218, "vel_harvester", "")
	publicRegisterUnit(f, 50219, "vel_loru", "")

	publicRegisterUnit(f, 50220, "vel_zini", "")
	publicRegisterUnit(f, 50221, "vel_gunship", "")
	publicRegisterUnit(f, 50222, "vel_netikel", "netikel")
	publicRegisterUnit(f, 50223, "vel_netikel2", "netikel")

	publicRegisterUnit(f, 50224, "vel_baron", "")
	publicRegisterUnit(f, 50225, "vel_tebata", "")

	publicRegisterUnit(f, 50226, "vel_stp_trooper", "")
	publicRegisterUnit(f, 50227, "vel_stp_gunner", "")
	publicRegisterUnit(f, 50228, "vel_stp_refizop", "")
	publicRegisterUnit(f, 50229, "vel_stp_surveyor", "")
	publicRegisterUnit(f, 50230, "vel_stp_executioner", "")
	publicRegisterUnit(f, 50231, "vel_stp_harpy", "")
	publicRegisterUnit(f, 50232, "vel_stp_nipemu", "")
	publicRegisterUnit(f, 50233, "vel_stp_nabofez", "")

	publicRegisterUnit(f, 50234, "vel_fisher", "")
	publicRegisterUnit(f, 50235, "vel_barge", "")
	publicRegisterUnit(f, 50236, "vel_trader", "")
}
