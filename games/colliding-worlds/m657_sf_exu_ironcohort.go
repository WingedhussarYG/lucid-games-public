package main

func init() {
	sfDefine(&SFFaction{Key: "ironcohort", Name: "진영", NameEn: "Faction", Franchise: "exu", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: hexc(0x8a1c1c), Sec: hexc(0xc9b98a), Acc: hexc(0xd4a72c), Metal: hexc(0x6e6e6e), Glow: hexc(0xffb050), Dark: hexc(0x2a1414)},
		ProjCol: hexc(0xffc060), Style: "exu_ironcohort",
		Voice: SFVoice{Lang: "en_zisigop", FX: 1, Pitch: 0.85},
		BldName: map[BKind]string{BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BStable: "시설", BSiege: "시설",
			BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설", BCastle: "시설", BAirbase: "시설", BTower: "시설",
			BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BSpecA: "시설", BSpecB: "시설", BWonder: "시설",
			BMonastery: "시설"},
		BldDesc: map[BKind]string{BCastle: "", BHouse: "",
			BMining: "", BSpecA: "",
			BSpecB: "", BMonastery: ""},

		Supers: []SFSuper{
			{Key: "irc_orbital", Name: "작전", Desc: "작전", Bld: BCastle, Age: 2, Cost: Cost{G: 100}, Cool: 180,
				Kind: SupStrike, Dmg: 180, Radius: 4, Delay: 3, Count: 8, Col: hexc(0xffa040)},
			{Key: "irc_nuke", Name: "작전", Desc: "작전", Bld: BWonder, Age: 3, Cost: Cost{G: 300, S: 300}, Cool: 420,
				Kind: SupStrike, Dmg: 2200, Radius: 6, Delay: 6, Count: 1, Col: hexc(0xfff0b0)},
		},

		Techs:  []SFTech{{ID: 79214, Bld: BCastle, Age: 2, Name: "연구", Cost: Cost{F: 400, G: 400}, Time: 60, Desc: "연구", Bonus: []string{"항목"}}},
		AgeReq: map[int][]int{3: {79214}},
		Build:  buildQWIroncohort,
	})
}

func buildQWIroncohort(f *SFFaction) {
	red, cream := hexc(0x8a1c1c), hexc(0xc9b98a)

	publicRegisterUnit(f, 52054, "irc_pomefor", "")
	publicRegisterUnit(f, 52055, "irc_scout", "")
	publicRegisterUnit(f, 52056, "irc_scout_sniper", "")

	publicRegisterUnit(f, 52057, "irc_zitopa", "")

	publicRegisterUnit(f, 52058, "irc_tactical", "irc_tac")
	publicRegisterUnit(f, 52059, "irc_tactical_vet", "irc_tac")
	publicRegisterUnit(f, 52060, "irc_assault", "")
	publicRegisterUnit(f, 52061, "irc_rigevib", "")
	publicRegisterUnit(f, 52062, "irc_tigafir", "")
	publicRegisterUnit(f, 52063, "irc_tobomok", "")

	publicRegisterUnit(f, 52064, "irc_gagifod", "")
	publicRegisterUnit(f, 52065, "irc_gagifod_assault", "")

	f.U(SFUnit{Key: "irc_neroku", Name: "항목", Role: RLightVeh, Bld: BStable, Age: 1, H: 2.2, Pow: 1.2, Src: "base", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 8 },
	})
	f.U(SFUnit{Key: "irc_rutased", Name: "항목", Role: RLightVeh, Bld: BStable, Age: 1, H: 2.3, Pow: 1.45, Src: "base", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 4 },
	})
	publicRegisterUnit(f, 52068, "irc_tepado", "")
	publicRegisterUnit(f, 52069, "irc_ironhulk", "irc_ironhulk")
	publicRegisterUnit(f, 52070, "irc_punigal", "")
	publicRegisterUnit(f, 52071, "irc_dinekur", "irc_ww")
	f.U(SFUnit{Key: "irc_vutokur", Name: "항목", Role: RAssault, Bld: BSpecA, Age: 3, H: 3, Pow: 1.2, Src: "base",
		Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 10 }})
	publicRegisterUnit(f, 52073, "irc_tempest", "")

	A := BSpecA
	publicRegisterUnit(f, 52074, "irc_grand_commander", "")
	publicRegisterUnit(f, 52075, "irc_captain", "")
	publicRegisterUnit(f, 52076, "irc_fc_heavy", "")
	publicRegisterUnit(f, 52077, "irc_niputuz", "")
	publicRegisterUnit(f, 52078, "irc_weapon_pomefor", "")
	publicRegisterUnit(f, 52079, "irc_scan_drone", "")
	publicRegisterUnit(f, 52080, "irc_gosakav", "")
	publicRegisterUnit(f, 52081, "irc_vanguard", "")
	publicRegisterUnit(f, 52082, "irc_kebobof", "")
	publicRegisterUnit(f, 52083, "irc_bike", "")
	publicRegisterUnit(f, 52084, "irc_gladiator", "")
	publicRegisterUnit(f, 52085, "irc_bearer", "")
	publicRegisterUnit(f, 52086, "irc_legion", "")
	publicRegisterUnit(f, 52087, "irc_gunimat", "")
	publicRegisterUnit(f, 52088, "irc_bekisaz", "")
	publicRegisterUnit(f, 52089, "irc_pred_annihilator", "")
	publicRegisterUnit(f, 52090, "irc_pred_executioner", "")
	publicRegisterUnit(f, 52091, "irc_dinekur_mk1", "")
	publicRegisterUnit(f, 52092, "irc_negagel", "")
	publicRegisterUnit(f, 52093, "irc_ironhulk_hellfire", "")
	publicRegisterUnit(f, 52094, "irc_ironhulk_ironclad", "")
	publicRegisterUnit(f, 52095, "irc_ironhulk_venerable", "")
	publicRegisterUnit(f, 52096, "irc_gogokat", "")
	publicRegisterUnit(f, 52097, "irc_bapabi", "")
	lrs := []struct {
		k, n, d string
		v       int
		r       Role
	}{
		{"irc_hcv_crusader", "부대", "", 1, RAssault},
		{"irc_hcv_redeemer", "부대", "", 2, RAssault},
		{"irc_hcv_helios", "부대", "", 3, RArtillery},
		{"irc_hcv_sotomuf", "부대", "", 4, RAssault},
		{"irc_hcv_ares", "부대", "", 5, RAssault},
		{"irc_hcv_terminus", "부대", "", 6, RAssault},
	}
	for _, q := range lrs {
		f.U(SFUnit{Key: q.k, Name: q.n, Role: q.r, Bld: A, Age: 3, H: 3, Pow: 1.4, Src: "mod", Desc: q.d, Tune: func(u *UnitData) { u.Garrison = 8 }})
	}

	f.U(SFUnit{Key: "irc_sesugiv", Name: "항목", Role: RGunship, Bld: BAirbase, Age: 3, H: 5.5, Pow: 3, AA: 1, Src: "mod", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 12 }})
	f.U(SFUnit{Key: "irc_lamemog", Name: "항목", Role: RGunship, Bld: BAirbase, Age: 3, H: 3.2, Pow: 1.7, AA: 1, Src: "mod", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 6 }})

	publicRegisterUnit(f, 52106, "irc_vefozaf", "")
	publicRegisterUnit(f, 52107, "irc_pefele", "")
	publicRegisterUnit(f, 52108, "irc_warlord", "")
	publicRegisterUnit(f, 52109, "irc_furuzig", "")
	qwIEcoUnits(f, "sm", red, cream, hexc(0xb0a070))
}

func qwIEcoUnits(f *SFFaction, p string, col, trim, crate RGB) {
	f.U(SFUnit{Key: p + "_fisher", Name: "항목", Role: RFisher, Bld: BDock, H: 1.8, Src: "game", Note: "", Desc: ""})
	f.U(SFUnit{Key: p + "_barge", Name: "항목", Role: RTransport, Bld: BDock, H: 2.6, Src: "game", Note: "", Desc: ""})
	f.U(SFUnit{Key: p + "_cargo", Name: "항목", Role: RTrader, Bld: BMarket, H: 1.3, Src: "game", Note: "", Desc: ""})
	f.U(SFUnit{Key: p + "_kone", Name: "항목", Role: RHerd, Bld: BNursery, H: 1, Src: "game", Note: "", Desc: ""})
}
