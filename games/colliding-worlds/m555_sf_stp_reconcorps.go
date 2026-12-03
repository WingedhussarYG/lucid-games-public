package main

var (
	nrWhite  = hexc(0xe4e6e8)
	nrBlue   = hexc(0x2f5fa8)
	nrOrange = hexc(0xe07a28)
	nrGreen  = hexc(0x5a6450)
	nrHelm   = hexc(0x8a9098)
	nrSkin   = hexc(0xe0b494)
)

func init() {
	sfDefine(&SFFaction{Key: "reconcorps", Name: "진영", NameEn: "Faction", Franchise: "stp", Origin: qsCOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"항목", "", "항목", ""},
		Pal:     SFPal{Main: nrWhite, Sec: nrBlue, Acc: nrOrange, Metal: hexc(0x9aa0a8), Glow: hexc(0x70c8ff), Dark: hexc(0x2a3038)},
		ProjCol: hexc(0xff5030), Style: "stp_reconcorps",
		Voice: SFVoice{Lang: "en_rebel", FX: 1},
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
		Build: buildNewRepublic,
	})
}

func buildNewRepublic(f *SFFaction) {
	L := qsCLooks[qsNR]
	publicRegisterUnit(f, 51285, "drc_worker", "")
	publicRegisterUnit(f, 51286, "drc_medic", "")
	qsRPower(publicRegisterUnit(f, 51287, "drc_power_autom", ""))
	tr := []struct{ k, n, d string }{
		{"drc_trooper_recruit", "부대", ""},
		{"drc_trooper", "부대", ""},
		{"drc_heavy_trooper", "부대", ""},
		{"drc_repeater_trooper", "부대", ""},
	}
	for i, t := range tr {
		f.U(SFUnit{Key: t.k, Name: t.n, Role: RTrooper, Bld: BBarracks, Age: i, Line: "drc_trooper", Pow: 1 + 0.25*float64(i), H: ternF(i >= 2, 1.05, 1), Src: "mod", Desc: t.d})
	}
	mt := []struct{ k, n string }{{"drc_mounted", "부대"}, {"drc_mounted_heavy", "부대"}, {"drc_mounted_adv", "부대"}}
	for i, t := range mt {
		f.U(SFUnit{Key: t.k, Name: t.n, Role: RMounted, Bld: BBarracks, Age: i + 1, Line: "drc_mounted", H: 1.7 + 0.05*float64(i), Pow: 1 + 0.3*float64(i), Src: "mod",
			Desc: "", Note: ""})
	}
	publicRegisterUnit(f, 51295, "drc_grenade", "")
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"drc_aa_trooper", "drc_aa_trooper_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RAntiAir, Bld: BBarracks,
			Age: i + 1, Line: "drc_aa", AA: 2, Pow: 1 + 0.35*float64(i), H: 1 + 0.05*float64(i), Src: "mod", Desc: ""})
	}
	publicRegisterUnit(f, 51298, "drc_scout", "")
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"drc_strike", "drc_strike_heavy"}[i], Name: []string{"항목", ""}[i], Role: RLightVeh, Bld: BStable,
			Age: 1 + 2*i, Line: "drc_strike", H: 2.0 + 0.1*float64(i), Pow: 1 + 0.35*float64(i), Hover: true, Src: "mod",
			Desc: "", Note: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"drc_destroyer", "drc_destroyer_heavy"}[i], Name: []string{"항목", ""}[i], Role: RLightVeh, Bld: BStable,
			Age: 2 + i, Line: "drc_destroyer", H: 2.2 + 0.1*float64(i), Pow: 1.1 + 0.3*float64(i), Hover: true, Bonus: [][2]int{{clsHeavy, 12}, {clsMount, 4}}, Src: "mod",
			Desc: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"drc_assault", "drc_assault_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RAssault, Bld: BStable,
			Age: 2 + i, Line: "drc_assault", H: 4.0 + 0.2*float64(i), Pow: 1 + 0.3*float64(i), Hover: true, Bonus: [][2]int{{clsBld2, 8}}, Src: "mod",
			Desc: "", Note: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"drc_artillery", "drc_artillery_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RArtillery, Bld: BSiege,
			Age: 2 + i, Line: "drc_art", H: 2.4 + 0.1*float64(i), Pow: 1 + 0.3*float64(i), Hover: true, Src: "mod",
			Desc: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"drc_aa_mobile", "drc_aa_mobile_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RMobileAA, Bld: BSiege,
			Age: 2 + i, Line: "drc_gafo", H: 2.2 + 0.1*float64(i), Pow: 1 + 0.3*float64(i), Hover: true, Src: "mod",
			Desc: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"drc_pummel", "drc_pummel_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RTank, Bld: BSiege, Age: 2 + i, Line: "drc_pummel",
			H: 2.4 + 0.1*float64(i), Pow: 1 + 0.3*float64(i), Rng: 0.6, Arm: [2]float64{0, 4}, Bonus: [][2]int{{clsBld2, 50}}, Hover: true, Src: "mod",
			Desc: ""})
	}
	publicRegisterUnit(f, 51311, "drc_decimator", "")
	publicRegisterUnit(f, 51312, "drc_fighter", "drc_fighter")
	publicRegisterUnit(f, 51313, "drc_fighter_fast", "drc_fighter")
	publicRegisterUnit(f, 51314, "drc_fighter_adv", "drc_fighter")
	bm := []struct{ k, n string }{{"drc_bomber", "부대"}, {"drc_bomber_enh", "부대"}, {"drc_bomber_adv", "부대"}}
	for i, b := range bm {
		f.U(SFUnit{Key: b.k, Name: b.n, Role: RBomber, Bld: BAirbase, Age: []int{2, 2, 3}[i], Line: "drc_bomber", H: 1.9 + 0.1*float64(i), Pow: 1 + 0.25*float64(i), Src: "mod",
			Desc: ""})
	}
	publicRegisterUnit(f, 51318, "drc_air_transport", "")
	publicRegisterUnit(f, 51319, "drc_trawler", "")
	qsCNavy(f, "nr", L, "항목")
	publicRegisterUnit(f, 51330, "drc_bounty_hunter", "")
	publicRegisterUnit(f, 51331, "drc_cannon", "")
	publicRegisterUnit(f, 51332, "drc_air_cruiser", "")
	publicRegisterUnit(f, 51333, "drc_rizosa", "drc_duelist")
	publicRegisterUnit(f, 51334, "drc_knight", "drc_duelist")
	publicRegisterUnit(f, 51335, "drc_master", "")
	publicRegisterUnit(f, 51336, "drc_cargo", "")
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"drc_v_wing_mosarim", "drc_v_wing_mosarim_elite"}[i], Name: []string{"항목", "항목"}[i], Role: RGunship, Bld: BCastle,
			Age: 2 + i, Line: "drc_rutogo", H: 1.8 + 0.05*float64(i), Pow: 1.1 + 0.35*float64(i), Alt: 1.2, Bonus: [][2]int{{clsHeavy, 6}}, Src: "mod",
			Desc: ""})
	}
	publicRegisterUnit(f, 51339, "drc_goto", "")
	publicRegisterUnit(f, 51340, "drc_pesifi", "")
}
