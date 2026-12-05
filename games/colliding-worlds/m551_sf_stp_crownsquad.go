package main

var (
	foWhite = hexc(0xf2f3f4)
	foBlack = hexc(0x141416)
	foRed   = hexc(0xd0021b)
	foGrey  = hexc(0x4a4d52)
)

func init() {
	sfDefine(&SFFaction{Key: "crownsquad", Name: "진영", NameEn: "Faction", Franchise: "stp", Origin: qsCOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", "", ""},
		Pal:     SFPal{Main: hexc(0x1a1b1e), Sec: foWhite, Acc: foRed, Metal: foGrey, Glow: hexc(0xff3a30), Dark: hexc(0x0c0c0e)},
		ProjCol: hexc(0xff3020), Style: "stp_crownsquad",
		Voice: SFVoice{Lang: "en_mil", FX: 1},
		BldName: map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMill: "시설", BLumber: "시설", BMining: "시설",
			BFarm: "시설", BNursery: "시설", BBarracks: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설",
			BDock: "시설", BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설", BMonastery: "시설", BCastle: "시설",
			BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BWall: "시설", BGate: "시설", BWonder: "시설",
			BSpecA: "시설",
		},
		BldDesc: map[BKind]string{
			BTownCenter: "",
			BSpecA:      "",
			BMonastery:  "",
			BCastle:     "",
			BWonder:     "",
		},
		Build: buildCrownOrder,
	})
}

func buildCrownOrder(f *SFFaction) {
	L := qsCLooks[qsFO]
	publicRegisterUnit(f, 51062, "ecs_worker", "")
	publicRegisterUnit(f, 51063, "ecs_medic", "")
	qsRPower(publicRegisterUnit(f, 51064, "ecs_power_autom", ""))
	tr := []struct{ k, n, d string }{
		{"ecs_trooper_recruit", "부대", ""},
		{"ecs_trooper", "부대", ""},
		{"ecs_heavy_trooper", "부대", ""},
		{"ecs_repeater_trooper", "부대", ""},
	}
	for i, t := range tr {
		f.U(SFUnit{Key: t.k, Name: t.n, Role: RTrooper, Bld: BBarracks, Age: i, Line: "ecs_trooper", Pow: 1.1 + 0.25*float64(i), H: ternF(i >= 2, 1.05, 1), Src: "mod", Desc: t.d})
	}
	fl := []string{"항목", "항목", "항목"}
	for i, n := range fl {
		f.U(SFUnit{Key: []string{"ecs_mounted", "ecs_mounted_heavy", "ecs_mounted_adv"}[i], Name: n, Role: RHeavyInf, Bld: BBarracks, Age: i + 1, Line: "ecs_flame", H: 1.05,
			Pow: 1.1 + 0.3*float64(i), Rng: 2.5, Spd: 1.05, Proj: 10, ProjCol: hexc(0xff8020), Blast: 0.7, Bonus: [][2]int{{clsInf, 4}, {clsMount, 3}}, Src: "mod",
			Desc: "", Note: ""})
	}
	publicRegisterUnit(f, 51072, "ecs_grenade", "")
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"ecs_aa_trooper", "ecs_aa_trooper_heavy"}[i], Name: []string{"항목", ""}[i], Role: RAntiAir, Bld: BBarracks,
			Age: i + 1, Line: "ecs_aa", AA: 2, Rng: 7, Pow: 1 + 0.35*float64(i), H: 1 + 0.05*float64(i), Src: "mod",
			Desc: ""})
	}
	publicRegisterUnit(f, 51075, "ecs_scout", "")
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"ecs_strike", "ecs_strike_heavy"}[i], Name: []string{"항목", ""}[i], Role: RWalker, Bld: BStable,
			Age: 1 + 2*i, Line: "ecs_strike", H: 2.0 + 0.1*float64(i), Pow: 1 + 0.35*float64(i), Src: "mod",
			Desc: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"ecs_destroyer", "ecs_destroyer_heavy"}[i], Name: []string{"항목", ""}[i], Role: RLightVeh, Bld: BStable,
			Age: 2 + i, Line: "ecs_destroyer", H: 2.2 + 0.1*float64(i), Pow: 1.1 + 0.3*float64(i), Hover: true, Bonus: [][2]int{{clsHeavy, 12}, {clsMount, 4}}, Src: "mod",
			Desc: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"ecs_assault", "ecs_assault_heavy"}[i], Name: []string{"AT-M6", "항목"}[i], Role: RAssault, Bld: BStable, Age: 2 + i, Line: "ecs_assault",
			H: 5.5 + 0.1*float64(i), Pow: 1.15 + 0.3*float64(i), Bonus: [][2]int{{clsBld2, 12}}, Src: "mod",
			Desc: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"ecs_artillery", "ecs_artillery_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RArtillery, Bld: BSiege,
			Age: 2 + i, Line: "ecs_art", H: 2.4 + 0.1*float64(i), Pow: 1 + 0.3*float64(i), Src: "mod",
			Desc: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"ecs_aa_mobile", "ecs_aa_mobile_heavy"}[i], Name: []string{"항목", ""}[i], Role: RMobileAA, Bld: BSiege,
			Age: 2 + i, Line: "ecs_gafo", H: 2.2 + 0.1*float64(i), Pow: 1.1 + 0.3*float64(i), Rng: 8, Hover: true, Src: "mod",
			Desc: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"ecs_pummel", "ecs_pummel_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RTank, Bld: BSiege, Age: 2 + i, Line: "ecs_pummel",
			H: 2.4 + 0.1*float64(i), Pow: 1 + 0.3*float64(i), Rng: 0.6, Arm: [2]float64{0, 4}, Bonus: [][2]int{{clsBld2, 50}}, Hover: true, Src: "mod",
			Desc: ""})
	}
	publicRegisterUnit(f, 51088, "ecs_decimator", "")
	tie := []struct{ k, n, d string }{
		{"ecs_fighter", "부대", ""},
		{"ecs_fighter_fast", "부대", ""},
		{"ecs_fighter_adv", "부대", ""},
	}
	for i, t := range tie {
		f.U(SFUnit{Key: t.k, Name: t.n, Role: RFighter, Bld: BAirbase, Age: i + 1, Line: "ecs_goko", H: []float64{1.6, 1.6, 1.75}[i], Pow: 1 + 0.3*float64(i), Src: "mod", Desc: t.d})
	}
	bm := []struct{ k, n string }{{"ecs_bomber", "부대"}, {"ecs_bomber_enh", "부대"}, {"ecs_bomber_adv", "부대"}}
	for i, b := range bm {
		f.U(SFUnit{Key: b.k, Name: b.n, Role: RBomber, Bld: BAirbase, Age: []int{2, 2, 3}[i], Line: "ecs_bomber", H: 1.8 + 0.1*float64(i), Pow: 1 + 0.25*float64(i), Src: "mod",
			Desc: ""})
	}
	publicRegisterUnit(f, 51095, "ecs_air_transport", "")
	publicRegisterUnit(f, 51096, "ecs_trawler", "")
	qsCNavy(f, "fo", L, "항목")
	publicRegisterUnit(f, 51107, "ecs_bounty_hunter", "")
	publicRegisterUnit(f, 51108, "ecs_cannon", "")
	publicRegisterUnit(f, 51109, "ecs_air_cruiser", "")
	publicRegisterUnit(f, 51110, "ecs_rizosa", "ecs_gefo")
	publicRegisterUnit(f, 51111, "ecs_knight", "ecs_gefo")
	publicRegisterUnit(f, 51112, "ecs_master", "")
	publicRegisterUnit(f, 51113, "ecs_cargo", "")
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"ecs_jet_trooper", "ecs_jet_trooper_elite"}[i], Name: []string{"항목", "항목"}[i], Role: RScout, Bld: BCastle, Age: 2 + i, Line: "ecs_jet",
			H: 1.1, Fly: true, Alt: 0.8, Rng: 4, Pow: 1.2 + 0.35*float64(i), Src: "mod",
			Desc: ""})
	}
	publicRegisterUnit(f, 51116, "ecs_fofo", "")
}

var (
	foNavG  = hexc(0x4a4d53)
	foNavD  = hexc(0x2a2c31)
	foNavW  = hexc(0xc8cacc)
	foNavRd = hexc(0xff3a2a)
)
