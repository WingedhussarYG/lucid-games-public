package main

func init() {
	sfDefine(&SFFaction{Key: "krasia", Name: "진영", NameEn: "Faction", Franchise: "exu", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: hexc(0x9ba3ab), Sec: hexc(0xa01820), Acc: hexc(0xd8c070), Metal: hexc(0xc9cdd1), Glow: hexc(0x70b8ff), Dark: hexc(0x2b3038)},
		ProjCol: hexc(0x80c0ff), Style: "exu_krasia",
		Voice: SFVoice{Lang: "en_zisigop", FX: 1},
		BldName: map[BKind]string{BMonastery: "시설", BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BArchery: "시설",
			BStable: "시설", BSiege: "시설", BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설",
			BCastle: "시설", BAirbase: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설",
			BSpecB: "시설", BWonder: "시설"},
		BldDesc: map[BKind]string{BMonastery: "", BArchery: "", BCastle: "",
			BAirbase: "", BSpecB: "", BWonder: ""},

		Supers: []SFSuper{
			{Key: "krs_orbital", Name: "작전", Desc: "작전", Bld: BCastle, Age: 2, Cost: Cost{G: 100}, Cool: 180,
				Kind: SupStrike, Dmg: 180, Radius: 4, Delay: 3, Count: 8, Col: hexc(0xffa040)},
			{Key: "krs_teleport", Name: "작전", Desc: "작전", Bld: BArchery, Age: 2, Cost: Cost{F: 150, G: 200}, Cool: 240,
				Kind: SupSummon, Delay: 1, Dur: 60, Count: 3, Unit: "krs_ash_strike", Col: hexc(0x90c0ff)},
		},

		Build: buildQWKrasia,
	})
}

func buildQWKrasia(f *SFFaction) {
	red := hexc(0xa01820)

	publicRegisterUnit(f, 52005, "krs_archivist", "")
	publicRegisterUnit(f, 52006, "krs_vipa_lord", "")
	publicRegisterUnit(f, 52007, "krs_scholars", "")
	publicRegisterUnit(f, 52008, "krs_pomefor_weapon", "")
	publicRegisterUnit(f, 52009, "krs_pomefor_assault", "")
	publicRegisterUnit(f, 52010, "krs_palaceguards", "")
	publicRegisterUnit(f, 52011, "krs_grenadiers", "")
	publicRegisterUnit(f, 52012, "krs_death_cult", "")
	publicRegisterUnit(f, 52013, "krs_tasadat", "")
	publicRegisterUnit(f, 52014, "krs_servo_skull", "")

	publicRegisterUnit(f, 52015, "krs_ash_strike", "")
	publicRegisterUnit(f, 52016, "krs_ash_interceptor", "")
	publicRegisterUnit(f, 52017, "krs_ash_vukurov", "")
	publicRegisterUnit(f, 52018, "krs_ash_nigufut", "")
	publicRegisterUnit(f, 52019, "krs_champion", "")
	publicRegisterUnit(f, 52020, "krs_rigevib_term", "")

	publicRegisterUnit(f, 52021, "krs_ash_gagifod", "")
	publicRegisterUnit(f, 52022, "krs_ash_paladin", "")
	publicRegisterUnit(f, 52023, "krs_grand_master", "")

	f.U(SFUnit{Key: "krs_neroku", Name: "항목", Role: RLightVeh, Bld: BStable, Age: 1, H: 2.2, Pow: 1.2, Src: "mod", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 8 }})
	f.U(SFUnit{Key: "krs_rutased", Name: "항목", Role: RLightVeh, Bld: BStable, Age: 1, H: 2.3, Pow: 1.4, Src: "mod", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 4 }})
	f.U(SFUnit{Key: "krs_zidugo", Name: "항목", Role: RLightVeh, Bld: BStable, Age: 1, H: 2.2, Pow: 1.2, Src: "mod", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 10 },
	})
	publicRegisterUnit(f, 52027, "krs_punigal", "")
	publicRegisterUnit(f, 52028, "krs_negagel", "")
	publicRegisterUnit(f, 52029, "krs_ironhulk_purgation", "")
	publicRegisterUnit(f, 52030, "krs_ironhulk_venerable", "")
	publicRegisterUnit(f, 52031, "krs_gekelam", "")
	lr := []struct {
		k, n, d string
		v       int
	}{{"krs_lr", "부대", "", 0}, {"krs_hcv_crusader", "부대", "", 1}, {"krs_hcv_redeemer", "부대", "", 2}}
	for _, q := range lr {

		f.U(SFUnit{Key: q.k, Name: q.n, Role: RAssault, Bld: BSiege, Age: 3, H: 3, Pow: 1.2, Src: "mod", Desc: q.d,
			Tune: func(u *UnitData) { u.Garrison = 8 }})
	}

	f.U(SFUnit{Key: "krs_vadoraf", Name: "항목", Role: RGunship, Bld: BAirbase, Age: 2, H: 3, AA: 1, Src: "mod", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 8 }})
	publicRegisterUnit(f, 52036, "krs_tipilo", "")
	f.U(SFUnit{Key: "krs_lamemog", Name: "항목", Role: RGunship, Bld: BAirbase, Age: 3, H: 3.2, Pow: 1.7, AA: 1, Src: "mod", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 6 }})
	publicRegisterUnit(f, 52038, "krs_tempest", "")

	publicRegisterUnit(f, 52039, "krs_vefozaf", "")
	publicRegisterUnit(f, 52040, "krs_sovereign_giant", "")
	qwIEcoUnits(f, "dh", hexc(0x5a6068), red, hexc(0xc8c0a8))
}
