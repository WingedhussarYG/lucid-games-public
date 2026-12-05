package main

const bdacOrigin = ""

func init() {

	sfDefine(&SFFaction{Key: "iloin", Name: "진영", NameEn: "Faction", Franchise: "bdac", Origin: bdacOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: hexc(0x767a5a), Sec: hexc(0x4e555c), Acc: hexc(0xe3b23c), Metal: hexc(0x9ea3a8), Glow: hexc(0x60c0ff), Dark: hexc(0x2a2e2e)},
		ProjCol: hexc(0xffc040), Style: "bdac_iloin",
		Voice: SFVoice{Lang: "en_iloin", FX: 1},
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
		Build: buildBdacILOIN,
	})
}

func buildBdacILOIN(f *SFFaction) {

	publicRegisterUnit(f, 50000, "iloin_engineer", "")
	publicRegisterUnit(f, 50001, "iloin_rifle", "iloin_rifle")
	publicRegisterUnit(f, 50002, "iloin_rifle2", "iloin_rifle")
	publicRegisterUnit(f, 50003, "iloin_missile", "")
	publicRegisterUnit(f, 50004, "iloin_grenadier", "")
	publicRegisterUnit(f, 50005, "iloin_sniper", "")
	publicRegisterUnit(f, 50006, "iloin_zone", "")
	publicRegisterUnit(f, 50007, "iloin_commando", "")
	publicRegisterUnit(f, 50008, "iloin_nelazu", "iloin_nelazu")
	publicRegisterUnit(f, 50009, "iloin_nelazu2", "iloin_nelazu")
	publicRegisterUnit(f, 50010, "iloin_punigal", "iloin_pred")
	publicRegisterUnit(f, 50011, "iloin_punigal2", "iloin_pred")
	publicRegisterUnit(f, 50012, "iloin_apc", "")
	publicRegisterUnit(f, 50013, "iloin_harvester", "")
	publicRegisterUnit(f, 50014, "iloin_loru", "")
	publicRegisterUnit(f, 50015, "iloin_rig", "")
	publicRegisterUnit(f, 50016, "iloin_slingshot", "")
	publicRegisterUnit(f, 50017, "iloin_fadebe", "iloin_fadebe")
	publicRegisterUnit(f, 50018, "iloin_fadebe2", "iloin_fadebe")
	publicRegisterUnit(f, 50019, "iloin_gibisip", "")
	publicRegisterUnit(f, 50020, "iloin_bulwark", "iloin_bulwark")
	publicRegisterUnit(f, 50021, "iloin_behemoth", "iloin_bulwark")
	publicRegisterUnit(f, 50022, "iloin_momo", "")
	publicRegisterUnit(f, 50023, "iloin_gunship", "")
	publicRegisterUnit(f, 50024, "iloin_nazegap", "")
	publicRegisterUnit(f, 50025, "iloin_granger", "")

	publicRegisterUnit(f, 50026, "iloin_hover", "")
	publicRegisterUnit(f, 50027, "iloin_fisher", "")
	publicRegisterUnit(f, 50028, "iloin_surveyor", "")

	publicRegisterUnit(f, 50029, "iloin_dasesar", "")
	publicRegisterUnit(f, 50030, "iloin_maka", "")
	publicRegisterUnit(f, 50031, "iloin_giant", "")
	publicRegisterUnit(f, 50032, "iloin_brawler", "")
	publicRegisterUnit(f, 50033, "iloin_timeza", "")
	publicRegisterUnit(f, 50034, "iloin_pobeta", "")
	publicRegisterUnit(f, 50035, "iloin_vikapag", "")
	publicRegisterUnit(f, 50036, "iloin_finetad", "")
	publicRegisterUnit(f, 50037, "iloin_lumosu", "")
	publicRegisterUnit(f, 50038, "iloin_mizuzi", "")

	publicRegisterUnit(f, 50039, "iloin_valo", "")
}
