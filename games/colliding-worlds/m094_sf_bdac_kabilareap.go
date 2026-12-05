package main

func init() {
	sfDefine(&SFFaction{Key: "kabilareap", Name: "진영", NameEn: "Faction", Franchise: "bdac", Origin: bdacOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"항목", "", ""},
		Pal:     SFPal{Main: hexc(0x8e86aa), Sec: hexc(0x5b2a86), Acc: hexc(0x30e0c8), Metal: hexc(0xc8ccd6), Glow: hexc(0x40f0d0), Dark: hexc(0x2a1a40)},
		ProjCol: hexc(0x60ffa0), Style: "bdac_kabilareap",
		Voice: SFVoice{Lang: "kabilareap", FX: 4, Pitch: 1.1},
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
		Build: buildBdacKabilareap,
	})
}

var (
	scrShell  = hexc(0x9e98b8)
	scrPurple = hexc(0x5b2a86)
	scrDark   = hexc(0x2e2040)
	scrTeal   = hexc(0x40f0d0)
	scrGreen  = hexc(0x60ff70)
)

func buildBdacKabilareap(f *SFFaction) {

	publicRegisterUnit(f, 50094, "khv_pipari", "")
	publicRegisterUnit(f, 50095, "khv_zipove", "")
	publicRegisterUnit(f, 50096, "khv_tibama", "")
	publicRegisterUnit(f, 50097, "khv_donoze", "")
	publicRegisterUnit(f, 50098, "khv_shock", "khv_shock")
	publicRegisterUnit(f, 50099, "khv_shock2", "khv_shock")
	publicRegisterUnit(f, 50100, "khv_bodigek", "khv_mind")
	publicRegisterUnit(f, 50101, "khv_zomili", "khv_mind")
	publicRegisterUnit(f, 50102, "khv_homing", "")
	publicRegisterUnit(f, 50103, "khv_visuzir", "")
	publicRegisterUnit(f, 50104, "khv_gakotom", "")
	publicRegisterUnit(f, 50105, "khv_seduvag", "")
	publicRegisterUnit(f, 50106, "khv_harvester", "")
	publicRegisterUnit(f, 50107, "khv_droneship", "")
	publicRegisterUnit(f, 50108, "khv_drone", "")
	publicRegisterUnit(f, 50109, "khv_annihilator", "")
	publicRegisterUnit(f, 50110, "khv_mechazafo", "")
	publicRegisterUnit(f, 50111, "khv_sovokur", "")
	publicRegisterUnit(f, 50112, "khv_gosakav", "")
	publicRegisterUnit(f, 50113, "khv_pac", "")
	publicRegisterUnit(f, 50114, "khv_semavir", "")
	publicRegisterUnit(f, 50115, "khv_foreman", "")
	publicRegisterUnit(f, 50116, "khv_transport", "")
	publicRegisterUnit(f, 50117, "khv_fisher", "")
	publicRegisterUnit(f, 50118, "khv_explorer", "")

	publicRegisterUnit(f, 50119, "khv_cultist", "")
	publicRegisterUnit(f, 50120, "khv_kegidun", "")
	publicRegisterUnit(f, 50121, "khv_dumono", "")

	publicRegisterUnit(f, 50122, "khv_hexapod", "")
}
