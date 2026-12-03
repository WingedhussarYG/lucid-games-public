package main

var (
	resOlive  = hexc(0x6a6c46)
	resBrown  = hexc(0x6a5038)
	resTan    = hexc(0xa89a78)
	resOrange = hexc(0xd9782a)
	resSkin   = hexc(0xd8a882)
)

func init() {
	sfDefine(&SFFaction{Key: "resistance", Name: "진영", NameEn: "Faction", Franchise: "stp", Origin: qsCOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"항목", "", "항목", ""},
		Pal:     SFPal{Main: resOrange, Sec: hexc(0xe8e4da), Acc: resOlive, Metal: hexc(0x8a8878), Glow: hexc(0xffa040), Dark: hexc(0x3a3a2c)},
		ProjCol: hexc(0xff4a30), Style: "stp_resistance",
		Voice: SFVoice{Lang: "en_rebel", FX: 0},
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
		Build: buildResistance,
	})
}

func buildResistance(f *SFFaction) {
	L := qsCLooks[qsRes]
	publicRegisterUnit(f, 51509, "dfs_worker", "")
	publicRegisterUnit(f, 51510, "dfs_medic", "")
	qsRPower(publicRegisterUnit(f, 51511, "dfs_power_autom", ""))
	tr := []struct{ k, n, d string }{
		{"dfs_trooper_recruit", "부대", ""},
		{"dfs_trooper", "부대", ""},
		{"dfs_heavy_trooper", "부대", ""},
		{"dfs_repeater_trooper", "부대", ""},
	}
	for i, t := range tr {
		f.U(SFUnit{Key: t.k, Name: t.n, Role: RTrooper, Bld: BBarracks, Age: i, Line: "dfs_trooper", Pow: 1 + 0.25*float64(i), H: ternF(i >= 2, 1.05, 1), Src: "mod", Desc: t.d})
	}
	mt := []struct{ k, n string }{{"dfs_mounted", "부대"}, {"dfs_mounted_heavy", "부대"}, {"dfs_mounted_adv", "부대"}}
	for i, t := range mt {
		f.U(SFUnit{Key: t.k, Name: t.n, Role: RMounted, Bld: BBarracks, Age: i + 1, Line: "dfs_mounted", H: 1.7 + 0.05*float64(i), Pow: 1 + 0.3*float64(i), Src: "mod",
			Desc: "", Note: ""})
	}
	publicRegisterUnit(f, 51519, "dfs_grenade", "")
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"dfs_aa_trooper", "dfs_aa_trooper_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RAntiAir, Bld: BBarracks,
			Age: i + 1, Line: "dfs_aa", AA: 2, Pow: 1 + 0.35*float64(i), H: 1 + 0.05*float64(i), Src: "mod", Desc: ""})
	}
	publicRegisterUnit(f, 51522, "dfs_scout", "")
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"dfs_strike", "dfs_strike_heavy"}[i], Name: []string{"항목", ""}[i], Role: RLightVeh, Bld: BStable,
			Age: 1 + 2*i, Line: "dfs_strike", H: 2.0 + 0.1*float64(i), Pow: 1 + 0.35*float64(i), Hover: true, Src: "mod",
			Desc: "", Note: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"dfs_destroyer", "dfs_destroyer_heavy"}[i], Name: []string{"", ""}[i], Role: RLightVeh, Bld: BStable,
			Age: 2 + i, Line: "dfs_destroyer", H: 2.2 + 0.1*float64(i), Pow: 1.1 + 0.3*float64(i), Hover: true, Bonus: [][2]int{{clsHeavy, 12}, {clsMount, 4}}, Src: "mod",
			Desc: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"dfs_assault", "dfs_assault_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RAssault, Bld: BStable,
			Age: 2 + i, Line: "dfs_assault", H: 4.0 + 0.2*float64(i), Pow: 1 + 0.3*float64(i), Bonus: [][2]int{{clsBld2, 8}}, Src: "mod",
			Desc: "", Note: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"dfs_artillery", "dfs_artillery_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RArtillery, Bld: BSiege,
			Age: 2 + i, Line: "dfs_art", H: 2.4 + 0.1*float64(i), Pow: 1 + 0.3*float64(i), Src: "mod",
			Desc: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"dfs_aa_mobile", "dfs_aa_mobile_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RMobileAA, Bld: BSiege,
			Age: 2 + i, Line: "dfs_gafo", H: 2.2 + 0.1*float64(i), Pow: 1 + 0.3*float64(i), Src: "mod",
			Desc: ""})
	}
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"dfs_pummel", "dfs_pummel_heavy"}[i], Name: []string{"항목", "항목"}[i], Role: RTank, Bld: BSiege, Age: 2 + i, Line: "dfs_pummel",
			H: 2.4 + 0.1*float64(i), Pow: 1 + 0.3*float64(i), Rng: 0.6, Arm: [2]float64{0, 4}, Bonus: [][2]int{{clsBld2, 50}}, Hover: true, Src: "mod",
			Desc: ""})
	}
	publicRegisterUnit(f, 51535, "dfs_decimator", "")
	publicRegisterUnit(f, 51536, "dfs_fighter", "dfs_fighter")
	publicRegisterUnit(f, 51537, "dfs_fighter_fast", "dfs_fighter")
	publicRegisterUnit(f, 51538, "dfs_fighter_adv", "dfs_fighter")
	publicRegisterUnit(f, 51539, "dfs_bomber", "dfs_bomber")
	publicRegisterUnit(f, 51540, "dfs_bomber_enh", "dfs_bomber")
	publicRegisterUnit(f, 51541, "dfs_bomber_adv", "dfs_bomber")
	publicRegisterUnit(f, 51542, "dfs_air_transport", "")
	publicRegisterUnit(f, 51543, "dfs_trawler", "")
	qsCNavy(f, "res", L, "항목")
	publicRegisterUnit(f, 51554, "dfs_bounty_hunter", "")
	publicRegisterUnit(f, 51555, "dfs_cannon", "")
	publicRegisterUnit(f, 51556, "dfs_air_cruiser", "")
	publicRegisterUnit(f, 51557, "dfs_rizosa", "dfs_duelist")
	publicRegisterUnit(f, 51558, "dfs_knight", "dfs_duelist")
	publicRegisterUnit(f, 51559, "dfs_master", "")
	publicRegisterUnit(f, 51560, "dfs_cargo", "")
	for i := 0; i < 2; i++ {
		f.U(SFUnit{Key: []string{"dfs_ski_tepado", "dfs_ski_tepado_elite"}[i], Name: []string{"항목", "항목"}[i], Role: RLightVeh, Bld: BCastle, Age: 2 + i,
			Line: "dfs_ski", H: 1.8 + 0.05*float64(i), Pow: 1.1 + 0.35*float64(i), Hover: true, Spd: 1.6, Bonus: [][2]int{{clsHeavy, 8}, {clsSiege, 8}}, Src: "mod",
			Desc: ""})
	}
	publicRegisterUnit(f, 51563, "dfs_gusata", "")
	publicRegisterUnit(f, 51564, "dfs_geze", "")
}
