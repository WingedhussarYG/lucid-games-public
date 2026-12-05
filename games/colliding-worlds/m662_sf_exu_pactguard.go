package main

var (
	qwTaOchre  = hexc(0xc7a46b)
	qwTaSand   = hexc(0xe8dcc0)
	qwTaGrey   = hexc(0x4a4e52)
	qwTaGrey2  = hexc(0x2e3134)
	qwTaBlue   = hexc(0x60c8ff)
	qwTaSkin   = hexc(0x7a8aa6)
	qwTaRed    = hexc(0xb02a20)
	qwTaPogako = hexc(0x7a8656)
)

func init() {
	sfDefine(&SFFaction{Key: "pactguard", Name: "진영", NameEn: "Faction", Franchise: "exu", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: qwTaOchre, Sec: qwTaGrey, Acc: hexc(0x3b6e8f), Metal: hexc(0x6a6f73), Glow: qwTaBlue, Dark: qwTaGrey2},
		ProjCol: hexc(0x80d8ff), Style: "exu_pactguard", Voice: SFVoice{Lang: "pactguard", FX: 1},
		AgeNames: []string{"항목", "항목", "항목", "항목"},
		BldName: map[BKind]string{BTownCenter: "시설", BHouse: "시설", BLumber: "시설", BMining: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설",
			BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설", BMonastery: "시설", BCastle: "시설",
			BMarket: "시설", BDock: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설",
			BDefAir: "시설", BSpecA: "시설", BSpecB: "시설", BWonder: "시설"},
		BldDesc: map[BKind]string{BCastle: "",
			BArchery:   "",
			BMonastery: "",
			BSpecA:     "",
			BSpecB:     ""},

		Supers: []SFSuper{
			{Key: "pactguard_fadogad", Name: "작전", Desc: "작전", Bld: BAirbase, Age: 2, Cost: Cost{F: 150, G: 200}, Cool: 240,
				Kind: SupSummon, Delay: 1, Dur: 60, Count: 3, Unit: "pactguard_assault_suit", Col: hexc(0x60c0ff)},
			{Key: "pactguard_ion", Name: "작전", Desc: "작전", Bld: BWonder, Age: 3, Cost: Cost{G: 250}, Cool: 200,
				Kind: SupBeam, Dmg: 500, Radius: 2.5, Delay: 2, Dur: 6, Col: hexc(0x60d0ff)},
			{Key: "pactguard_gipizi", Name: "작전", Desc: "작전", Bld: BWonder, Age: 3, Cost: Cost{G: 300, S: 250}, Cool: 420,
				Kind: SupStrike, Dmg: 2000, Radius: 6, Delay: 6, Count: 1, Col: hexc(0xa0e0ff)},
		},

		Techs: []SFTech{
			{ID: 79200, Bld: BUniversity, Age: 2, Name: "연구", Cost: Cost{F: 300, G: 400}, Time: 50,
				Desc:  "연구",
				Bonus: []string{"", "", "", "항목"}},
			{ID: 79201, Bld: BUniversity, Age: 2, Name: "연구", Cost: Cost{F: 350, G: 450}, Time: 60,
				Desc:  "연구",
				Bonus: []string{"", "", "", "항목"}},
		},
		AgeReq: map[int][]int{3: {79200, 79201}},
		Build:  buildQwPactguard,
	})
}

func buildQwPactguard(f *SFFaction) {
	mod := "mod"

	publicRegisterUnit(f, 52309, "pactguard_builder", "")
	publicRegisterUnit(f, 52310, "pactguard_line_trooper", "")
	publicRegisterUnit(f, 52311, "pactguard_pathfinder", "")
	publicRegisterUnit(f, 52312, "pactguard_med_drone", "")
	publicRegisterUnit(f, 52313, "pactguard_stealth", "")
	publicRegisterUnit(f, 52314, "pactguard_assault_suit", "")
	publicRegisterUnit(f, 52315, "pactguard_heavy_suit", "")
	publicRegisterUnit(f, 52316, "pactguard_pogako", "")
	publicRegisterUnit(f, 52317, "pactguard_pogako_hound", "")
	publicRegisterUnit(f, 52318, "pactguard_dopale", "")
	publicRegisterUnit(f, 52319, "pactguard_stingwing", "")
	publicRegisterUnit(f, 52320, "pactguard_great_tufore", "")
	publicRegisterUnit(f, 52321, "pactguard_envoy", "")
	publicRegisterUnit(f, 52322, "pactguard_kkr_drone", "")
	publicRegisterUnit(f, 52323, "pactguard_light_skiff", "")
	f.U(SFUnit{Key: "pactguard_carrier_skiff", Name: "항목", Role: RLightVeh, Bld: BStable, Age: 1, H: 2.7, Hover: true, Pow: 1.4, Src: "base", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 8 }})
	publicRegisterUnit(f, 52325, "pactguard_gun_skiff", "")
	publicRegisterUnit(f, 52326, "pactguard_robabo", "")
	publicRegisterUnit(f, 52327, "pactguard_barracuda", "")
	publicRegisterUnit(f, 52328, "pactguard_commander", "")

	publicRegisterUnit(f, 52329, "pactguard_ks30", "")
	publicRegisterUnit(f, 52330, "pactguard_ks25", "")
	publicRegisterUnit(f, 52331, "pactguard_dugaki", "")
	publicRegisterUnit(f, 52332, "pactguard_ks9", "")
	publicRegisterUnit(f, 52333, "pactguard_kigivo", "")
	publicRegisterUnit(f, 52334, "pactguard_ks89", "")
	publicRegisterUnit(f, 52335, "pactguard_shaper", "")
	publicRegisterUnit(f, 52336, "pactguard_tufore_rider", "")
	publicRegisterUnit(f, 52337, "pactguard_sniper_drone", "")
	publicRegisterUnit(f, 52338, "pactguard_tetra", "")
	publicRegisterUnit(f, 52339, "pactguard_remora", "")
	publicRegisterUnit(f, 52340, "pactguard_koragon", "")
	publicRegisterUnit(f, 52341, "pactguard_swordfish", "")
	publicRegisterUnit(f, 52342, "pactguard_stingray", "")
	publicRegisterUnit(f, 52343, "pactguard_eel", "")
	publicRegisterUnit(f, 52344, "pactguard_momo", "")
	publicRegisterUnit(f, 52345, "pactguard_mazikad", "")
	publicRegisterUnit(f, 52346, "pactguard_great_suit", "")
	publicRegisterUnit(f, 52347, "pactguard_great_suit_k", "")
	publicRegisterUnit(f, 52348, "pactguard_disazo", "")
	publicRegisterUnit(f, 52349, "pactguard_mako", "")
	f.U(SFUnit{Key: "pactguard_manta", Name: "항목", Role: RCapital, Bld: BSpecB, Age: 3, H: 8, Pow: 1.3, NeedRelics: 1, Src: mod, Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 20 }})
	publicRegisterUnit(f, 52351, "pactguard_satellite", "")

	publicRegisterUnit(f, 52352, "pactguard_fisher", "")
	publicRegisterUnit(f, 52353, "pactguard_transport", "")
	publicRegisterUnit(f, 52354, "pactguard_trader", "")
}
