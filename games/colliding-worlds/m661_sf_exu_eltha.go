package main

func init() {
	sfDefine(&SFFaction{Key: "eltha", Name: "진영", NameEn: "Faction", Franchise: "exu", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"항목", "", ""},
		Pal:     SFPal{Main: hexc(0x1e1e22), Sec: hexc(0x8e1b1b), Acc: hexc(0xe9e1cf), Metal: hexc(0xb08d3c), Glow: hexc(0xffa860), Dark: hexc(0x0e0e10)},
		ProjCol: hexc(0xffb040), Style: "exu_eltha",
		Voice: SFVoice{Lang: "eltha", FX: 9, Female: true},
		BldName: map[BKind]string{BMonastery: "시설", BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BStable: "시설", BSiege: "시설",
			BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설", BCastle: "시설", BAirbase: "시설", BTower: "시설",
			BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BSpecA: "시설", BSpecB: "시설", BWonder: "시설"},
		BldDesc: map[BKind]string{BMonastery: "", BCastle: "", BSpecA: "",
			BSpecB: "", BDefVeh: ""},

		Supers: []SFSuper{
			{Key: "elt_faith", Name: "작전", Desc: "작전", Bld: BTownCenter, Age: 1, Cost: Cost{G: 100}, Cool: 150,
				Kind: SupBuff, Dmg: 1.3, Radius: 6, Dur: 15, Col: hexc(0xffe080)},
			{Key: "elt_nuke", Name: "작전", Desc: "작전", Bld: BWonder, Age: 3, Cost: Cost{G: 300, S: 300}, Cool: 420,
				Kind: SupStrike, Dmg: 2200, Radius: 6, Delay: 6, Count: 1, Col: hexc(0xfff0b0)},
			{Key: "elt_lofazek", Name: "작전", Desc: "작전", Bld: BWonder, Age: 3, Cost: Cost{G: 300}, Cool: 480,
				Kind: SupStrike, Dmg: 400, Radius: 7, Delay: 3, Count: 10, Col: hexc(0xff8030)},
		},
		Build: buildQWEltha,
	})
}

var (
	qwISisArmor = hexc(0x1e1e22)
	qwISisRobe  = hexc(0xe4ddcc)
	qwISisHair  = hexc(0xe8e4dc)
)

func buildQWEltha(f *SFFaction) {
	blk, robe := qwISisArmor, qwISisRobe

	publicRegisterUnit(f, 52258, "elt_pomefor", "")
	publicRegisterUnit(f, 52259, "elt_lekedif", "")
	publicRegisterUnit(f, 52260, "elt_missionary", "")
	publicRegisterUnit(f, 52261, "elt_zalibod", "")
	publicRegisterUnit(f, 52262, "elt_votary", "elt_bs")
	publicRegisterUnit(f, 52263, "elt_votary_vet", "elt_bs")
	publicRegisterUnit(f, 52264, "elt_sasokim", "")
	publicRegisterUnit(f, 52265, "elt_lofivef", "")
	publicRegisterUnit(f, 52266, "elt_vikodol", "")
	publicRegisterUnit(f, 52267, "elt_zumakep", "")
	publicRegisterUnit(f, 52268, "elt_pafufib", "")
	publicRegisterUnit(f, 52269, "elt_saint", "")
	f.U(SFUnit{Key: "elt_neroku", Name: "항목", Role: RLightVeh, Bld: BStable, Age: 1, H: 2.2, Pow: 1.2, Src: "expansion", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 8 },
	})
	f.U(SFUnit{Key: "elt_voriras", Name: "항목", Role: RLightVeh, Bld: BStable, Age: 1, H: 2.2, Pow: 1.4, Proj: 10, ProjCol: hexc(0xff8020), Rng: 3, Src: "expansion", Bonus: [][2]int{{clsInf, 6}},
		Desc: "", Tune: func(u *UnitData) { u.Garrison = 6 },
	})
	publicRegisterUnit(f, 52272, "elt_galanep", "")
	publicRegisterUnit(f, 52273, "elt_tagatad", "")
	publicRegisterUnit(f, 52274, "elt_lightning", "")

	publicRegisterUnit(f, 52275, "elt_gotepez", "")
	publicRegisterUnit(f, 52276, "elt_dugagav", "")
	publicRegisterUnit(f, 52277, "elt_zaguzif", "")
	publicRegisterUnit(f, 52278, "elt_makagaf", "")
	publicRegisterUnit(f, 52279, "elt_bidene", "")
	publicRegisterUnit(f, 52280, "elt_kiru", "")
	publicRegisterUnit(f, 52281, "elt_dca", "")
	publicRegisterUnit(f, 52282, "elt_vozamiz", "")
	publicRegisterUnit(f, 52283, "elt_interrogator", "")
	publicRegisterUnit(f, 52284, "elt_pevonom", "")
	publicRegisterUnit(f, 52285, "elt_throne", "")
	saints := []struct {
		k, n string
		arm  RGB
	}{{"elt_roponuf", "부대", hexc(0xc09a40)}, {"elt_mazane", "부대", hexc(0xb0b4bc)}, {"elt_munigum", "부대", hexc(0x8a2020)}, {"elt_fozemo", "부대", hexc(0x3a5aa0)}}
	for _, q := range saints {

		f.U(SFUnit{Key: q.k, Name: q.n, Role: RHero, Bld: BCastle, Age: 3, H: 1.3, Pow: 1.5, Hover: true, Src: "mod", Desc: ""})
	}
	publicRegisterUnit(f, 52290, "elt_sentinel", "")
	publicRegisterUnit(f, 52291, "elt_galanep_mk2", "")
	publicRegisterUnit(f, 52292, "elt_nosupeg", "")
	publicRegisterUnit(f, 52293, "elt_lightning_strike", "")
	B := BSpecB
	publicRegisterUnit(f, 52294, "elt_arch_angel", "")
	f.U(SFUnit{Key: "elt_capitol", Name: "항목", Role: RSuper, Bld: B, Age: 3, H: 8, Pow: 2.4, Hero: true, AA: 1, Src: "mod", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 20 }})
	qwIEcoUnits(f, "sob", blk, robe, hexc(0xd8d0b8))
}
