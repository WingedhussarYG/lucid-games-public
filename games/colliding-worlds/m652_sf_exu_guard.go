package main

func init() {
	sfDefine(&SFFaction{Key: "guard", Name: "진영", NameEn: "Faction", Franchise: "exu", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"항목", "항목", ""},
		Pal:     SFPal{Main: hexc(0x5d6644), Sec: hexc(0xa89d74), Acc: hexc(0xa12a20), Metal: hexc(0x5e5e5a), Glow: hexc(0xffd070), Dark: hexc(0x2c3020)},
		ProjCol: hexc(0xff4030), Style: "exu_guard",
		Voice: SFVoice{Lang: "en_guard", FX: 1},
		BldName: map[BKind]string{BMonastery: "시설", BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BStable: "시설", BSiege: "시설",
			BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설", BCastle: "시설", BAirbase: "시설", BTower: "시설",
			BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BSpecA: "시설", BSpecB: "시설", BWonder: "시설"},
		BldDesc: map[BKind]string{BMonastery: "", BCastle: "", BSpecA: "",
			BSpecB: "", BWonder: ""},

		Supers: []SFSuper{
			{Key: "enf_barrage", Name: "작전", Desc: "작전", Bld: BCastle, Age: 2, Cost: Cost{G: 80}, Cool: 120,
				Kind: SupStrike, Dmg: 120, Radius: 3.5, Delay: 2, Count: 6, Col: hexc(0xffb050)},
			{Key: "enf_vadoraf_drop", Name: "작전", Desc: "작전", Bld: BAirbase, Age: 3, Cost: Cost{F: 150, G: 150}, Cool: 200,
				Kind: SupSummon, Delay: 1, Dur: 60, Count: 3, Unit: "enf_kinesi_air", Col: hexc(0x80c0ff)},
			{Key: "enf_bovotig", Name: "작전", Desc: "작전", Bld: BSiege, Age: 3, Cost: Cost{G: 250, S: 250}, Cool: 300,
				Kind: SupStrike, Dmg: 1600, Radius: 4.5, Delay: 5, Count: 1, Col: hexc(0xfff0c0)},
			{Key: "enf_radafe", Name: "작전", Desc: "작전", Bld: BWonder, Age: 3, Cost: Cost{G: 200}, Cool: 240,
				Kind: SupStrike, Dmg: 700, Radius: 3, Delay: 4, Count: 4, Col: hexc(0xffc070)},
		},

		Techs:  []SFTech{{ID: 79213, Bld: BAirbase, Age: 2, Name: "연구", Cost: Cost{F: 400, G: 400}, Time: 60, Desc: "연구", Bonus: []string{"항목"}}},
		AgeReq: map[int][]int{3: {79213}},
		Build:  buildQWGuard,
	})
}

func buildQWGuard(f *SFFaction) {

	publicRegisterUnit(f, 51935, "enf_lamitig", "")
	publicRegisterUnit(f, 51936, "enf_general", "")
	publicRegisterUnit(f, 51937, "enf_zasekus", "enf_zobe")
	publicRegisterUnit(f, 51938, "enf_zasekus_vet", "enf_zobe")
	publicRegisterUnit(f, 51939, "enf_misa", "")
	publicRegisterUnit(f, 51940, "enf_kidavom", "")
	publicRegisterUnit(f, 51941, "enf_priest", "")
	publicRegisterUnit(f, 51942, "enf_foloso", "")
	publicRegisterUnit(f, 51943, "enf_kinesi", "")
	publicRegisterUnit(f, 51944, "enf_kuberi", "")
	publicRegisterUnit(f, 51945, "enf_sentinel", "")
	f.U(SFUnit{Key: "enf_zidugo", Name: "항목", Role: RLightVeh, Bld: BStable, Age: 1, H: 2.2, Pow: 1.3, Src: "base", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 10 },
	})
	publicRegisterUnit(f, 51947, "enf_pizamif", "")
	publicRegisterUnit(f, 51948, "enf_nake", "")
	publicRegisterUnit(f, 51949, "enf_milebot", "")
	publicRegisterUnit(f, 51950, "enf_modozof", "")

	f.U(SFUnit{Key: "enf_negoret", Name: "항목", Role: RSuper, Bld: BSpecA, Age: 3, H: 5, Pow: 1.1, HP: 1700, Atk: 55, Src: "base", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 10 }})

	A := BSpecA
	publicRegisterUnit(f, 51952, "enf_repufuf", "")
	publicRegisterUnit(f, 51953, "enf_brawler", "")
	publicRegisterUnit(f, 51954, "enf_support_weapons", "")
	publicRegisterUnit(f, 51955, "enf_lance_riders", "")
	publicRegisterUnit(f, 51956, "enf_medic", "")
	publicRegisterUnit(f, 51957, "enf_vox", "")
	publicRegisterUnit(f, 51958, "enf_fikutel", "")
	publicRegisterUnit(f, 51959, "enf_lieutenant", "")
	publicRegisterUnit(f, 51960, "enf_colonel", "")
	publicRegisterUnit(f, 51961, "enf_doputol", "")
	publicRegisterUnit(f, 51962, "enf_kinesi_air", "")
	publicRegisterUnit(f, 51963, "enf_griffon", "")
	publicRegisterUnit(f, 51964, "enf_mafedo", "")
	publicRegisterUnit(f, 51965, "enf_posagiz", "")
	publicRegisterUnit(f, 51966, "enf_laser_destroyer", "")
	publicRegisterUnit(f, 51967, "enf_bovotig", "")

	rv := []struct {
		k, n, d string
		w, s    int
		r       Role
		bon     [][2]int
	}{
		{"enf_nake_executioner", "부대", "", 7, 1, RTank, nil},
		{"enf_nake_demolisher", "부대", "", 8, 0, RTank, [][2]int{{clsBld2, 25}}},
		{"enf_nake_kanuvig", "부대", "", 9, 0, RTank, [][2]int{{clsHeavy, 14}}},
		{"enf_nake_segusod", "부대", "", 10, 0, RTank, [][2]int{{clsInf, 10}}},
		{"enf_nake_vosifit", "부대", "", 11, 0, RTank, nil},
		{"enf_nake_sufadaf", "부대", "", 12, 0, RTank, [][2]int{{clsInf, 6}}},
		{"enf_nake_risezum", "부대", "", 6, 0, RTank, nil},
		{"enf_nake_inferno", "부대", "", 15, 0, RTank, [][2]int{{clsInf, 8}}},
		{"enf_nake_annihilator", "부대", "", 1, 1, RTank, [][2]int{{clsHeavy, 12}}},
	}

	for _, q := range rv {
		f.U(SFUnit{Key: q.k, Name: q.n, Role: q.r, Bld: BSiege, Age: 3, H: 2.6, Pow: 1.6, Src: "mod", Desc: q.d, Bonus: q.bon})
	}

	f.U(SFUnit{Key: "enf_vadoraf", Name: "항목", Role: RGunship, Bld: BAirbase, Age: 2, H: 3, AA: 1, Src: "mod", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 8 }})
	publicRegisterUnit(f, 51978, "enf_tipilo", "")
	publicRegisterUnit(f, 51979, "enf_vigilant", "")

	bv := []struct {
		k, n, d string
		v       int
	}{
		{"enf_nitizol", "부대", "", 1},
		{"enf_sinotut", "부대", "", 2},
		{"enf_papapub", "부대", "", 3},
		{"enf_danupom", "부대", "", 4},
		{"enf_tobodek", "부대", "", 5},
		{"enf_gazuvup", "부대", "", 6},
	}
	for _, q := range bv {

		u := SFUnit{Key: q.k, Name: q.n, Role: RSuper, Bld: A, Age: 3, H: 5, Pow: 1.2, HP: 1700, Atk: 55, Src: "mod", Desc: q.d}
		switch q.v {
		case 2:
			u.HP, u.Atk = 1300, 95
		case 6:
			u.HP = 2100
		}
		if q.v == 4 {
			u.Tune = func(u *UnitData) { u.Garrison = 16 }
		}
		f.U(u)
	}
	publicRegisterUnit(f, 51986, "enf_vefozaf", "")
	publicRegisterUnit(f, 51987, "enf_cavalier", "")
	publicRegisterUnit(f, 51988, "enf_pefele", "")
	publicRegisterUnit(f, 51989, "enf_pefele_cmd", "")
	publicRegisterUnit(f, 51990, "enf_warlord", "")
	publicRegisterUnit(f, 51991, "enf_furuzig", "")
	publicRegisterUnit(f, 51992, "enf_mars_convoy", "")
	publicRegisterUnit(f, 51993, "enf_fisher", "")
	publicRegisterUnit(f, 51994, "enf_barge", "")
	publicRegisterUnit(f, 51995, "enf_kone", "")
}
