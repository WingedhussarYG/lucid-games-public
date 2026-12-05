package main

func init() {

	sfDefine(&SFFaction{Key: "exilefleet", Name: "진영", NameEn: "Faction", Franchise: "ffr", Origin: "세계관",
		Type: "진영",
		Desc: "" +
			"",
		Bonuses: []string{"", "", "",
			""},
		Pal:     SFPal{Main: hexc(0x6e4636), Sec: hexc(0x38302c), Acc: hexc(0xb0281c), Metal: hexc(0x8a8076), Glow: hexc(0xff6a2a), Dark: hexc(0x1e1816)},
		ProjCol: hexc(0xff6a30), Style: "ffr_exilefleet",
		Voice: SFVoice{Lang: "puvagit", FX: 3, Pitch: 0.8},
		BldName: map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설", BFarm: "시설",
			BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설",
			BDock: "시설", BBlacksmith: "시설", BUniversity: "시설", BCastle: "시설", BMarket: "시설",
			BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설",
			BSpecA: "시설", BSpecB: "시설", BTech: "시설", BNursery: "시설", BWonder: "시설",
			BWall: "시설", BGate: "시설",
		},
		BldDesc: map[BKind]string{
			BTownCenter: "",
			BHouse:      "",
			BMining:     "",
			BLumber:     "",
			BMill:       "",
			BFarm:       "",
			BBarracks:   "",
			BArchery:    "",
			BStable:     "",
			BSiege:      "",
			BAirbase:    "",
			BDock:       "",
			BBlacksmith: "",
			BUniversity: "",
			BCastle:     "",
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
		Build: buildExilefleet,
	})
}

var (
	kikaRust   = hexc(0x7a4630)
	kikaBrown  = hexc(0x5a4234)
	kikaIron   = hexc(0x5e5852)
	kikaDarkM  = hexc(0x2c2622)
	kikaRed    = hexc(0xa8241a)
	kikaBone   = hexc(0xd8cdb4)
	kikaGlowC  = hexc(0xff6a28)
	kikaSiveP  = hexc(0x5a4a6e)
	kikaGold   = hexc(0xc89a3a)
	kikaGreenG = hexc(0x8cff3a)
)

func buildExilefleet(f *SFFaction) {

	publicRegisterUnit(f, 50246, "hxf_worker", "")

	publicRegisterUnit(f, 50247, "hxf_runt", "")
	publicRegisterUnit(f, 50248, "hxf_suicide", "")
	publicRegisterUnit(f, 50249, "hxf_fipale", "")
	publicRegisterUnit(f, 50250, "hxf_engineer", "")
	publicRegisterUnit(f, 50251, "hxf_ranger", "")
	publicRegisterUnit(f, 50252, "hxf_hunter", "")

	publicRegisterUnit(f, 50253, "hxf_ghost", "")
	publicRegisterUnit(f, 50254, "hxf_chopper", "")
	publicRegisterUnit(f, 50255, "hxf_modozof", "")

	publicRegisterUnit(f, 50256, "hxf_reromi", "")
	publicRegisterUnit(f, 50257, "hxf_tasizi", "")
	publicRegisterUnit(f, 50258, "hxf_pefele", "")

	publicRegisterUnit(f, 50259, "hxf_dufope", "")
	publicRegisterUnit(f, 50260, "hxf_vampire", "")
	publicRegisterUnit(f, 50261, "hxf_gofegak", "")
	publicRegisterUnit(f, 50262, "hxf_lifter", "")
	publicRegisterUnit(f, 50263, "hxf_cruiser", "")

	publicRegisterUnit(f, 50264, "hxf_vipora", "")
	publicRegisterUnit(f, 50265, "hxf_chosen", "")
	publicRegisterUnit(f, 50266, "hxf_nenavu", "")
	publicRegisterUnit(f, 50267, "hxf_nobeda", "")
	publicRegisterUnit(f, 50268, "hxf_sulimi", "")
	publicRegisterUnit(f, 50269, "hxf_rulufo", "")
	publicRegisterUnit(f, 50270, "hxf_depubu", "")
	publicRegisterUnit(f, 50271, "hxf_colony", "")
	publicRegisterUnit(f, 50272, "hxf_tarulu", "")
	publicRegisterUnit(f, 50273, "hxf_zufafos", "")

	publicRegisterUnit(f, 50274, "hxf_gagutul", "")
	publicRegisterUnit(f, 50275, "hxf_grenadier", "")
	publicRegisterUnit(f, 50276, "hxf_heavyrunt", "")
	publicRegisterUnit(f, 50277, "hxf_kikibik", "")
	publicRegisterUnit(f, 50278, "hxf_enforcer", "")
	publicRegisterUnit(f, 50279, "hxf_pedotil", "")
	publicRegisterUnit(f, 50280, "hxf_nidoson", "")

	publicRegisterUnit(f, 50281, "hxf_runtrider", "")
	publicRegisterUnit(f, 50282, "hxf_goblin", "")
	publicRegisterUnit(f, 50283, "hxf_vatopap", "")
	publicRegisterUnit(f, 50284, "hxf_fuduzeb", "")
	publicRegisterUnit(f, 50285, "hxf_mizilin", "")
	publicRegisterUnit(f, 50286, "hxf_polasa", "")
	publicRegisterUnit(f, 50287, "hxf_dropbarge", "")
	publicRegisterUnit(f, 50288, "hxf_frostwight", "")

	publicRegisterUnit(f, 50289, "hxf_bogale", "")
	publicRegisterUnit(f, 50290, "hxf_tizorak", "")
	publicRegisterUnit(f, 50291, "hxf_conviction", "")

	publicRegisterUnit(f, 50292, "hxf_fisher", "")
	publicRegisterUnit(f, 50293, "hxf_transport", "")
	publicRegisterUnit(f, 50294, "hxf_trader", "")
	publicRegisterUnit(f, 50295, "hxf_moa", "")
	exilefleetSupers(f)
}

func exilefleetSupers(f *SFFaction) {
	f.Supers = append(f.Supers,
		SFSuper{Key: "kika_raid", Name: "항목", Bld: BTownCenter, Age: 1, Cool: 150, Kind: SupSummon, Unit: "hxf_ghost", Count: 3, Dur: 30, Delay: 1,
			Col: kikaGlowC, Desc: ""},
		SFSuper{Key: "kika_pitigo_above", Name: "항목", Bld: BBarracks, Age: 1, Cool: 120, Kind: SupSummon, Unit: "hxf_runt", Count: 6, Dur: 35, Delay: 1.5,
			Col: hexc(0xffc040), Desc: ""},
		SFSuper{Key: "kika_grenadier_drop", Name: "항목", Bld: BArchery, Age: 2, Cool: 180, Kind: SupSummon, Unit: "hxf_grenadier", Count: 3, Dur: 35, Delay: 1.5,
			Col: kikaGreenG, Desc: ""},
		SFSuper{Key: "kika_colony_drop", Name: "항목", Bld: BArchery, Age: 3, Cool: 240, Kind: SupSummon, Unit: "hxf_hunter", Count: 2, Dur: 40, Delay: 1.5,
			Col: hexc(0xff8a30), Desc: ""},
		SFSuper{Key: "kika_nenavu_drop", Name: "항목", Bld: BSpecA, Age: 2, Cool: 300, Kind: SupSummon, Unit: "hxf_nenavu", Count: 1, Dur: 45, Delay: 1.5,
			Col: kikaGlowC, Desc: ""},
		SFSuper{Key: "kika_boundless_fury", Name: "항목", Bld: BSpecA, Age: 3, Cool: 200, Kind: SupBuff, Dmg: 1.5, Radius: 7, Dur: 15,
			Col: hexc(0xff4020), Desc: ""},
		SFSuper{Key: "kika_vortex", Name: "항목", Bld: BSiege, Age: 2, Cool: 140, Kind: SupStrike, Dmg: 75, Radius: 3, Delay: 1.5, Count: 6,
			Col: hexc(0x9ad0ff), Desc: ""},
		SFSuper{Key: "kika_lifipim", Name: "항목", Bld: BAirbase, Age: 3, Cool: 300, Kind: SupBeam, Dmg: 90, Radius: 1.4, Delay: 2, Dur: 8,
			Col: hexc(0xff5a20), Desc: ""},
		SFSuper{Key: "kika_frostwight", Name: "항목", Bld: BAirbase, Age: 3, Cool: 360, Kind: SupSummon, Unit: "hxf_frostwight", Count: 1, Dur: 45, Delay: 2,
			Col: hexc(0xff8a40), Desc: ""},
		SFSuper{Key: "kika_phantom", Name: "항목", Bld: BAirbase, Age: 2, Cool: 200, Kind: SupSummon, Unit: "hxf_dropbarge", Count: 1, Dur: 40, Delay: 1.5,
			Col: hexc(0xc080ff), Desc: ""},
		SFSuper{Key: "kika_eradication", Name: "항목", Bld: BCastle, Age: 3, Cost: Cost{G: 150, S: 100}, Cool: 360, Kind: SupStrike, Dmg: 900, Radius: 4.5, Delay: 4, Count: 1,
			Col: hexc(0xff4020), Desc: ""},
		SFSuper{Key: "kika_unbreakable", Name: "항목", Bld: BCastle, Age: 2, Cool: 240, Kind: SupBuff, Dmg: 1.3, Radius: 9, Dur: 12,
			Col: hexc(0xffd060), Desc: ""},
		SFSuper{Key: "kika_chosen", Name: "항목", Bld: BCastle, Age: 2, Cool: 240, Kind: SupSummon, Unit: "hxf_chosen", Count: 2, Dur: 40, Delay: 1,
			Col: hexc(0xffb040), Desc: ""},
		SFSuper{Key: "kika_cataclysm", Name: "항목", Bld: BTech, Age: 3, Cool: 300, Kind: SupStrike, Dmg: 120, Radius: 4, Delay: 2.5, Count: 10,
			Col: kikaGreenG, Desc: ""},
		SFSuper{Key: "kika_mass_stillness", Name: "항목", Bld: BTech, Age: 3, Cool: 300, Kind: SupStun, Radius: 6, Dur: 8,
			Col: hexc(0x60c0ff), Desc: ""},
		SFSuper{Key: "kika_rain_of_fire", Name: "항목", Bld: BDefVeh, Age: 2, Cool: 180, Kind: SupStrike, Dmg: 80, Radius: 3.5, Delay: 3, Count: 8,
			Col: hexc(0xff7020), Desc: ""},
	)
	f.Techs = append(f.Techs,
		SFTech{ID: 79780, Bld: BBlacksmith, Age: 1, Name: "항목", Cost: Cost{F: 100, W: 100}, Time: 50,
			Desc: "", Bonus: []string{""}},
		SFTech{ID: 79781, Bld: BUniversity, Age: 2, Name: "항목", Cost: Cost{W: 150, G: 150}, Time: 70,
			Desc: "", Bonus: []string{"항목"}},
		SFTech{ID: 79782, Bld: BTech, Age: 2, Name: "항목", Cost: Cost{G: 200}, Time: 70,
			Desc: "", Bonus: []string{"항목"}},
		SFTech{ID: 79783, Bld: BCastle, Age: 2, Name: "항목", Cost: Cost{F: 150, G: 150}, Time: 60,
			Desc: "", Bonus: []string{"항목"}},
	)
}
