package main

var (
	irWhite = hexc(0xdcdcd4)
	irGrey  = hexc(0x4c4f52)
	irOlive = hexc(0x5a5e3c)
	irNavy  = hexc(0x223452)
	irBlack = hexc(0x161618)
)

func init() {
	sfDefine(&SFFaction{Key: "remnant", Name: "진영", NameEn: "Faction", Franchise: "stp", Origin: qsCOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"항목", "항목", "", ""},
		Pal:     SFPal{Main: irGrey, Sec: irOlive, Acc: irNavy, Metal: hexc(0x6e7276), Glow: hexc(0x60ff70), Dark: hexc(0x1c1e20)},
		ProjCol: hexc(0x50ff50), Style: "stp_remnant",
		Voice: SFVoice{Lang: "en_mil", FX: 1, Pitch: 0.92},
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
		Build: buildRemnant,
	})
}

func buildRemnant(f *SFFaction) {
	L := qsCLooks[qsIR]
	publicRegisterUnit(f, 51398, "emg_worker", "")
	publicRegisterUnit(f, 51399, "emg_medic", "")
	qsRPower(publicRegisterUnit(f, 51400, "emg_power_autom", ""))
	tr := []struct{ k, n, d string }{
		{"emg_trooper_recruit", "부대", ""},
		{"emg_trooper", "부대", ""},
		{"emg_heavy_trooper", "부대", ""},
		{"emg_repeater_trooper", "부대", ""},
	}
	for i, t := range tr {
		f.U(SFUnit{Key: t.k, Name: t.n, Role: RTrooper, Bld: BBarracks, Age: i, Line: "emg_trooper", Pow: 1 + 0.25*float64(i), H: ternF(i >= 2, 1.05, 1), Src: "mod", Desc: t.d})
	}
	mt := []struct{ k, n string }{{"emg_mounted", "부대"}, {"emg_mounted_heavy", "부대"}, {"emg_mounted_adv", "부대"}}
	for i, t := range mt {
		f.U(SFUnit{Key: t.k, Name: t.n, Role: RMounted, Bld: BBarracks, Age: i + 1, Line: "emg_mounted", H: 1.7 + 0.05*float64(i), Pow: 1 + 0.3*float64(i), Spd: 1.25, Src: "mod",
			Desc: ""})
	}
	publicRegisterUnit(f, 51408, "emg_grenade", "")
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"emg_aa_trooper", "emg_aa_trooper_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RAntiAir, Bld: BBarracks,
			Age: i + 1, Line: "emg_aa", AA: 2, Pow: 1 + 0.35*float64(i), H: 1 + 0.05*float64(i), Src: "mod", Desc: ""})
	}
	publicRegisterUnit(f, 51411, "emg_scout", "")
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"emg_strike", "emg_strike_heavy"}[i], Name: []string{"항목", ""}[i], Role: RWalker, Bld: BStable,
			Age: 1 + 2*i, Line: "emg_strike", H: 2.0 + 0.1*float64(i), Pow: 1 + 0.35*float64(i), Src: "mod",
			Desc: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"emg_destroyer", "emg_destroyer_heavy"}[i], Name: []string{"항목", ""}[i], Role: RLightVeh, Bld: BStable,
			Age: 2 + i, Line: "emg_destroyer", H: 2.2 + 0.1*float64(i), Pow: 1.1 + 0.3*float64(i), Hover: true, Bonus: [][2]int{{clsHeavy, 12}, {clsMount, 4}}, Src: "mod",
			Desc: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"emg_assault", "emg_assault_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RAssault, Bld: BStable,
			Age: 2 + i, Line: "emg_assault", H: 4.4 + 0.1*float64(i), Pow: 1.1 + 0.3*float64(i), Bonus: [][2]int{{clsBld2, 8}}, Src: "mod",
			Desc: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"emg_artillery", "emg_artillery_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RArtillery, Bld: BSiege,
			Age: 2 + i, Line: "emg_art", H: 2.4 + 0.1*float64(i), Pow: 1 + 0.3*float64(i), Src: "mod",
			Desc: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"emg_aa_mobile", "emg_aa_mobile_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RMobileAA, Bld: BSiege,
			Age: 2 + i, Line: "emg_gafo", H: 2.2 + 0.1*float64(i), Pow: 1 + 0.3*float64(i), Hover: true, Src: "mod",
			Desc: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"emg_pummel", "emg_pummel_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RTank, Bld: BSiege, Age: 2 + i, Line: "emg_pummel",
			H: 2.4 + 0.1*float64(i), Pow: 1 + 0.3*float64(i), Rng: 0.6, Arm: [2]float64{0, 4}, Bonus: [][2]int{{clsBld2, 50}}, Hover: true, Src: "mod",
			Desc: ""})
	}
	publicRegisterUnit(f, 51424, "emg_decimator", "")
	tie := []struct{ k, n, d string }{
		{"emg_fighter", "부대", ""},
		{"emg_fighter_fast", "부대", ""},
		{"emg_fighter_adv", "부대", ""},
	}
	for i, t := range tie {
		f.U(SFUnit{Key: t.k, Name: t.n, Role: RFighter, Bld: BAirbase, Age: i + 1, Line: "emg_goko", H: []float64{1.5, 1.55, 1.7}[i], Pow: 1 + 0.35*float64(i), Src: "mod", Desc: t.d})
	}
	bm := []struct{ k, n, d string }{
		{"emg_bomber", "부대", ""},
		{"emg_bomber_enh", "부대", ""},
		{"emg_bomber_adv", "부대", ""},
	}
	for i, b := range bm {

		f.U(SFUnit{Key: b.k, Name: b.n, Role: RBomber, Bld: BAirbase, Age: []int{2, 2, 3}[i], Line: "emg_bomber", H: 1.8 + 0.1*float64(i), Pow: 1 + 0.25*float64(i), Src: "mod", Desc: b.d})
	}
	publicRegisterUnit(f, 51431, "emg_air_transport", "")
	publicRegisterUnit(f, 51432, "emg_trawler", "")
	qsCNavy(f, "ir", L, "항목")
	publicRegisterUnit(f, 51443, "emg_stilt_swimmer", "")
	publicRegisterUnit(f, 51444, "emg_bounty_hunter", "")
	publicRegisterUnit(f, 51445, "emg_cannon", "")
	publicRegisterUnit(f, 51446, "emg_air_cruiser", "")
	publicRegisterUnit(f, 51447, "emg_rizosa", "emg_oracleguard")
	publicRegisterUnit(f, 51448, "emg_knight", "emg_oracleguard")
	publicRegisterUnit(f, 51449, "emg_master", "")
	publicRegisterUnit(f, 51450, "emg_cargo", "")
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"emg_konidis", "emg_konidis_elite"}[i], Name: []string{"항목", "항목"}[i], Role: RDuelist, Bld: BCastle, Age: 2 + i,
			Line: "emg_shadow", H: 1.05, Pow: 1.2 + 0.35*float64(i), Src: "mod",
			Desc: ""})
	}
	publicRegisterUnit(f, 51453, "emg_devuni", "")
}
