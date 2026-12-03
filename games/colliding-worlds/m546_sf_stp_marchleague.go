package main

func init() {
	sfDefine(&SFFaction{Key: "marchleague", Name: "진영", NameEn: "Faction", Franchise: "stp", Origin: qsAOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: hexc(0xa07a4a), Sec: hexc(0x6a4a30), Acc: hexc(0x5f6b78), Metal: hexc(0x8a7a60), Glow: hexc(0x80b0ff), Dark: hexc(0x3a2c20)},
		ProjCol: hexc(0xff4030), Style: "stp_marchleague",
		Voice:   SFVoice{Lang: "autom", FX: 2},
		BldName: qsABldNames("항목", "항목"),
		BldDesc: qsABldDesc("", ""),
		Build:   buildMARCHLEAGUE,
	})
}

var (
	marchleagueB2Col  = hexc(0x5f6b78)
	marchleagueB1Col  = hexc(0xd8c8a0)
	marchleagueGeoSk  = hexc(0x9a5230)
	marchleagueBronze = hexc(0xa07a4a)
)

func buildMARCHLEAGUE(f *SFFaction) {
	ex := "expansion"
	add := ""
	pw := []float64{1, 1.25, 1.5, 1.8}
	qsAU(f, "marchleague_worker", "항목", RWorker, BTownCenter, 0, "", 1, 1, "")
	qsAU(f, "marchleague_medic", "항목", RMedic, BTownCenter, 0, "", 0.8, 1, "").Note = ""
	for i, n := range []string{"부대", "부대", "부대", "부대"} {
		qsAU(f, []string{"marchleague_trooper_recruit", "marchleague_trooper", "marchleague_heavy_trooper", "marchleague_repeater_trooper"}[i], n, RTrooper, BBarracks, i, "marchleague_trooper", 1.05+0.03*float64(i), pw[i], []string{"", "", "", ""}[i])
	}
	u := qsAU(f, "marchleague_b1", "항목", RTrooper, BBarracks, 0, "", 1.05, 0.75, "")
	u.Cost, u.Note = &Cost{F: 30, G: 10}, add
	u = qsAU(f, "marchleague_fanafad", "항목", RElite, BBarracks, 2, "", 1.3, 1, "")
	u.Note = add
	u = qsAU(f, "marchleague_grenade", "항목", RHeavyInf, BBarracks, 1, "", 1.05, 1, "")
	u.Proj = 8
	for i, n := range []string{"부대", "부대"} {
		u = qsAU(f, []string{"marchleague_aa_trooper", "marchleague_aa_trooper_heavy"}[i], n, RAntiAir, BBarracks, i+1, "marchleague_aa", 1.05, pw[i], "")
		u.AA = 2
	}
	qsAU(f, "marchleague_scout", "항목", RScout, BStable, 1, "", 1.4, 1, "").Hover = true
	u = qsAU(f, "marchleague_stap", "항목", RMounted, BStable, 1, "", 1.4, 1, "")
	u.Hover, u.Note = true, add
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"marchleague_strike", "marchleague_strike_heavy"}[i], n, RWalker, BStable, 1+2*i, "marchleague_strike", 2.0+0.1*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"marchleague_destroyer", "marchleague_destroyer_heavy"}[i], n, RTank, BStable, 2+i, "marchleague_destroyer", 2.6+0.1*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"marchleague_assault", "marchleague_assault_heavy"}[i], n, RAssault, BStable, 2+i, "marchleague_assault", 3.6+0.2*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"marchleague_artillery", "marchleague_artillery_heavy"}[i], n, RArtillery, BSiege, 2+i, "marchleague_artillery", 2.4, pw[i], "").Hover = true
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"marchleague_aa_mobile", "marchleague_aa_mobile_heavy"}[i], n, RMobileAA, BSiege, 2+i, "marchleague_aa_mobile", 2.2+0.1*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		u = qsAU(f, []string{"marchleague_pummel", "marchleague_pummel_heavy"}[i], n, RTank, BSiege, 2+i, "marchleague_pummel", 2.4, pw[i], "")
		u.Hover, u.Rng, u.Bonus = true, 1.2, [][2]int{{clsBld2, 40}}
	}
	u = qsAU(f, "marchleague_paka", "항목", RTank, BSiege, 2, "", 2.4, 1.2, "")
	u.Hover, u.Note = true, add
	qsRDecimator(qsAU(f, "marchleague_decimator", "항목", RAssault, BStable, 3, "", 2.8, 1.4, "")).Hover = true
	for i, n := range []string{"부대", "부대", "부대"} {
		qsAU(f, []string{"marchleague_fighter", "marchleague_fighter_fast", "marchleague_fighter_adv"}[i], n, RFighter, BAirbase, 1+i, "marchleague_fighter", 1.6+0.05*float64(i), pw[i], "")
	}
	u = qsAU(f, "marchleague_tipilo", "항목", RFighter, BAirbase, 1, "", 1.5, 0.9, "")
	u.Note = add
	for i, n := range []string{"부대", "부대", "부대"} {
		u = qsAU(f, []string{"marchleague_bomber", "marchleague_bomber_enh", "marchleague_bomber_adv"}[i], n, RBomber, BAirbase, 2+i/2, "marchleague_bomber", 1.8+0.05*float64(i), pw[i], "")
		u.Note = ""
	}
	qsAU(f, "marchleague_air_transport", "항목", RAirTrans, BAirbase, 1, "", 2.6, 1, "")
	qsAU(f, "marchleague_trawler", "항목", RFisher, BDock, 0, "", 2.0, 1, "")
	for i, n := range []string{"부대", "부대", "부대"} {
		qsAU(f, []string{"marchleague_frigate", "marchleague_frigate_med", "marchleague_frigate_adv"}[i], n, RNavalLight, BDock, 1+i, "marchleague_frigate", 2.8+0.1*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"marchleague_destroyer_ship", "marchleague_destroyer_ship_heavy"}[i], n, RNaval, BDock, 2+i, "marchleague_destroyer_ship", 3.2, pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"marchleague_cruiser", "marchleague_cruiser_heavy"}[i], n, RNavalHeavy, BDock, 3, "marchleague_cruiser", 4.0+0.2*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"marchleague_aa_destroyer", "marchleague_aa_destroyer_heavy"}[i], n, RNavalAA, BDock, 2+i, "marchleague_aa_destroyer", 3.0, pw[i], "")
	}
	qsAU(f, "marchleague_transport_ship", "항목", RTransport, BDock, 1, "", 3.0, 1, "")
	qsAU(f, "marchleague_rizosa", "항목", RDuelist, BMonastery, 2, "marchleague_oracleguard", 1, 0.85, "")
	qsAU(f, "marchleague_knight", "항목", RDuelist, BMonastery, 2, "marchleague_oracleguard", 1, 1.1, "")
	qsAU(f, "marchleague_master", "항목", RCaster, BMonastery, 3, "", 1, 1, "")
	qsAU(f, "marchleague_cargo", "항목", RTrader, BMarket, 1, "", 2.0, 1, "")
	qsAU(f, "marchleague_bounty_hunter", "항목", RSniper, BCastle, 2, "", 1.12, 1.2, "").Note = ""
	for i, n := range []string{"부대", "부대"} {
		u = qsAU(f, []string{"marchleague_amberhive_warrior", "marchleague_amberhive_warrior_elite"}[i], n, RFighter, BCastle, 2+i, "marchleague_geo", 1.2+0.05*float64(i), pw[i]*0.9, "")
		u.Alt, u.ProjCol, u.Proj = 1.0, hexc(0x80ff60), 9
	}
	u = qsAU(f, "marchleague_zibeki", "항목", RMelee, BCastle, 2, "", 1.1, 1.6, "")
	u.Src = ex
	u = qsAU(f, "marchleague_cannon", "항목", RArtillery, BCastle, 3, "", 3.2, 1.6, "")
	u.Rng, u.Src = 15, ex
	qsRAirCruiser(qsAU(f, "marchleague_air_cruiser", "항목", RCapital, BCastle, 3, "", 4.4, 1, ""))
	qsAU(f, "marchleague_velan", "항목", RLeader, BCastle, 0, "", 1.02, 1, "").Note = ""
	qsRAddPower(f, "marchleague_power", "", ex, hexc(0x8a6a44), marchleagueB2Col)
}
