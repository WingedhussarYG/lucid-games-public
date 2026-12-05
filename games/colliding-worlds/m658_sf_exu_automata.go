package main

var (
	qwNeSilver = hexc(0xb4b8b8)
	qwNeSteel  = hexc(0x7e8484)
	qwNeBlack  = hexc(0x26282a)
	qwNeBlack2 = hexc(0x3a3e40)
	qwNeGreen  = hexc(0x39ff6a)
	qwNeGold   = hexc(0xd8b040)
)

func init() {
	sfDefine(&SFFaction{Key: "automata", Name: "진영", NameEn: "Faction", Franchise: "exu", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: hexc(0x3c3f43), Sec: hexc(0x1a1a1a), Acc: qwNeGreen, Metal: hexc(0xa7aaa8), Glow: qwNeGreen, Dark: hexc(0x101214)},
		ProjCol: hexc(0x50ff70), Style: "exu_automata", Voice: SFVoice{Lang: "automaton", FX: 6},
		AgeNames: []string{"항목", "항목", "항목", "항목"},
		BldName: map[BKind]string{BMonastery: "시설", BTownCenter: "시설", BHouse: "시설", BLumber: "시설", BMining: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설",
			BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설", BCastle: "시설", BMarket: "시설",
			BDock: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설",
			BSpecA: "시설", BSpecB: "시설", BWonder: "시설"},
		BldDesc: map[BKind]string{BCastle: "",
			BMonastery: "", BTownCenter: "",
			BArchery: "",
			BStable:  "",
			BSpecA:   "",
			BSpecB:   ""},

		Supers: []SFSuper{
			{Key: "sac_annihilator", Name: "작전", Desc: "작전", Bld: BWonder, Age: 3, Cost: Cost{G: 250}, Cool: 360,
				Kind: SupBeam, Dmg: 450, Radius: 2.5, Delay: 2, Dur: 6, Col: hexc(0x40ff70)},
			{Key: "sac_tofuvop", Name: "작전", Desc: "작전", Bld: BWonder, Age: 3, Cost: Cost{G: 350}, Cool: 540,
				Kind: SupStrike, Dmg: 300, Radius: 7, Delay: 4, Count: 14, Col: hexc(0x40ff70)},
		},
		Build: buildQwAutomata,
	})
}

func buildQwAutomata(f *SFFaction) {
	mod := "mod"

	publicRegisterUnit(f, 52123, "sac_builder_bogale", "")
	publicRegisterUnit(f, 52124, "sac_warrior", "")
	publicRegisterUnit(f, 52125, "sac_semata", "")
	publicRegisterUnit(f, 52126, "sac_repair", "")
	publicRegisterUnit(f, 52127, "sac_undying", "")
	publicRegisterUnit(f, 52128, "sac_pariah", "")
	publicRegisterUnit(f, 52129, "sac_bogale", "")
	publicRegisterUnit(f, 52130, "sac_reromi", "")
	publicRegisterUnit(f, 52131, "sac_destroyer", "")
	publicRegisterUnit(f, 52132, "sac_heavy_destroyer", "")
	publicRegisterUnit(f, 52133, "sac_tomb_gikuse", "")
	publicRegisterUnit(f, 52134, "sac_vefebur", "")
	publicRegisterUnit(f, 52135, "sac_dusk_dumono", "")
	publicRegisterUnit(f, 52136, "sac_lord", "")
	publicRegisterUnit(f, 52137, "sac_dikepeb", "")
	publicRegisterUnit(f, 52138, "sac_vakolas", "")

	publicRegisterUnit(f, 52139, "sac_firekun", "")
	publicRegisterUnit(f, 52140, "sac_zulusop", "")
	publicRegisterUnit(f, 52141, "sac_destroyer_lord", "")
	publicRegisterUnit(f, 52142, "sac_tomogeg", "")
	publicRegisterUnit(f, 52143, "sac_death_lord", "")
	publicRegisterUnit(f, 52144, "sac_bovotig", "")
	publicRegisterUnit(f, 52145, "sac_vault_walker", "")
	publicRegisterUnit(f, 52146, "sac_barge", "")
	f.U(SFUnit{Key: "sac_spirit_barge", Name: "항목", Role: RLightVeh, Bld: BSiege, Age: 2, H: 3.0, Hover: true, Pow: 1.4, Src: mod, Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 10 }})
	publicRegisterUnit(f, 52148, "sac_pururod_ark", "")
	publicRegisterUnit(f, 52149, "sac_siege_vefebur", "")
	publicRegisterUnit(f, 52150, "sac_pururod_vefebur", "")
	publicRegisterUnit(f, 52151, "sac_vozugim", "")
	publicRegisterUnit(f, 52152, "sac_obelisk", "")
	publicRegisterUnit(f, 52153, "sac_gauss_sagepe", "")
	publicRegisterUnit(f, 52154, "sac_eon_orb", "")
	publicRegisterUnit(f, 52155, "sac_star_wyrm", "")

	publicRegisterUnit(f, 52156, "sac_fisher", "")
	publicRegisterUnit(f, 52157, "sac_transport", "")
	publicRegisterUnit(f, 52158, "sac_trader", "")
}
