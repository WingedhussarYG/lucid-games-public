package main

func init() {
	sfDefine(&SFFaction{Key: "republic", Name: "진영", NameEn: "Faction", Franchise: "stp", Origin: qsAOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: hexc(0xe4e6e8), Sec: hexc(0x9e2a2b), Acc: hexc(0xc9a33a), Metal: hexc(0x9ea6ae), Glow: hexc(0x70b8ff), Dark: hexc(0x3a3e44)},
		ProjCol: hexc(0x40a0ff), Style: "stp_republic",
		Voice:   SFVoice{Lang: "en_mil", FX: 1},
		BldName: qsABldNames("항목", "항목"),
		BldDesc: qsABldDesc("", ""),
		Build:   buildRepublic,
	})
}

var (
	repWhite = hexc(0xe8eaec)
	repRed   = hexc(0xa82a2a)
	repGrey  = hexc(0x8a9098)
	repSkin  = hexc(0xc89a78)
)

func buildRepublic(f *SFFaction) {
	pw := []float64{1, 1.25, 1.5, 1.8}
	qsAU(f, "dmc_worker", "항목", RWorker, BTownCenter, 0, "", 1, 1, "")
	qsAU(f, "dmc_medic", "항목", RMedic, BTownCenter, 0, "", 1, 1, "")
	for i, n := range []string{"부대", "부대", "부대", "부대"} {
		qsAU(f, []string{"dmc_trooper_recruit", "dmc_trooper", "dmc_heavy_trooper", "dmc_repeater_trooper"}[i], n, RTrooper, BBarracks, i, "dmc_trooper", 1+0.02*float64(i), pw[i], []string{"", "", "", ""}[i])
	}
	for i, n := range []string{"부대", "부대", "부대"} {
		qsAU(f, []string{"dmc_mounted", "dmc_mounted_heavy", "dmc_mounted_adv"}[i], n, RMounted, BBarracks, i+1, "dmc_mounted", 1.7+0.05*float64(i), pw[i], "")
	}
	u := qsAU(f, "dmc_grenade", "항목", RHeavyInf, BBarracks, 1, "", 1, 1, "")
	u.Proj = 8
	for i, n := range []string{"부대", "부대"} {
		u = qsAU(f, []string{"dmc_aa_trooper", "dmc_aa_trooper_heavy"}[i], n, RAntiAir, BBarracks, i+1, "dmc_aa", 1, pw[i], "")
		u.AA = 2
	}
	qsAU(f, "dmc_scout", "항목", RScout, BStable, 1, "", 1.4, 1, "").Hover = true
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"dmc_strike", "dmc_strike_heavy"}[i], n, RWalker, BStable, 1+2*i, "dmc_strike", 2.0+0.1*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"dmc_destroyer", "dmc_destroyer_heavy"}[i], n, RTank, BStable, 2+i, "dmc_destroyer", 2.2+0.1*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"dmc_assault", "dmc_assault_heavy"}[i], n, RAssault, BStable, 2+i, "dmc_assault", 3.2+0.1*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"dmc_artillery", "dmc_artillery_heavy"}[i], n, RArtillery, BSiege, 2+i, "dmc_artillery", 2.6, pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"dmc_aa_mobile", "dmc_aa_mobile_heavy"}[i], n, RMobileAA, BSiege, 2+i, "dmc_aa_mobile", 2.2, pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		u = qsAU(f, []string{"dmc_pummel", "dmc_pummel_heavy"}[i], n, RTank, BSiege, 2+i, "dmc_pummel", 2.4, pw[i], "")
		u.Hover, u.Rng, u.Bonus = true, 1.2, [][2]int{{clsBld2, 40}}
	}
	qsRDecimator(qsAU(f, "dmc_decimator", "항목", RAssault, BStable, 3, "", 2.8, 1.4, ""))
	for i, n := range []string{"부대", "부대", "부대"} {
		qsAU(f, []string{"dmc_fighter", "dmc_fighter_fast", "dmc_fighter_adv"}[i], n, RFighter, BAirbase, 1+i, "dmc_fighter", 1.9+0.05*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대", "부대"} {
		u = qsAU(f, []string{"dmc_bomber", "dmc_bomber_enh", "dmc_bomber_adv"}[i], n, RBomber, BAirbase, 2+i/2, "dmc_bomber", 1.9+0.05*float64(i), pw[i], "")
		u.Note = ""
	}
	qsAU(f, "dmc_air_transport", "항목", RAirTrans, BAirbase, 1, "", 2.6, 1, "")
	qsAU(f, "dmc_trawler", "항목", RFisher, BDock, 0, "", 2.0, 1, "")
	for i, n := range []string{"부대", "부대", "부대"} {
		qsAU(f, []string{"dmc_frigate", "dmc_frigate_med", "dmc_frigate_adv"}[i], n, RNavalLight, BDock, 1+i, "dmc_frigate", 2.8+0.1*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"dmc_destroyer_ship", "dmc_destroyer_ship_heavy"}[i], n, RNaval, BDock, 2+i, "dmc_destroyer_ship", 3.2, pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"dmc_cruiser", "dmc_cruiser_heavy"}[i], n, RNavalHeavy, BDock, 3, "dmc_cruiser", 4.0+0.2*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"dmc_aa_destroyer", "dmc_aa_destroyer_heavy"}[i], n, RNavalAA, BDock, 2+i, "dmc_aa_destroyer", 3.0, pw[i], "")
	}
	qsAU(f, "dmc_transport_ship", "항목", RTransport, BDock, 1, "", 3.0, 1, "")
	qsAU(f, "dmc_rizosa", "항목", RDuelist, BMonastery, 2, "dmc_duelist", 1, 0.85, "")
	qsAU(f, "dmc_knight", "항목", RDuelist, BMonastery, 2, "dmc_duelist", 1, 1.1, "")
	qsAU(f, "dmc_master", "항목", RCaster, BMonastery, 3, "", 1, 1, "")
	qsAU(f, "dmc_cargo", "항목", RTrader, BMarket, 1, "", 2.0, 1, "")
	qsAU(f, "dmc_bounty_hunter", "항목", RSniper, BCastle, 2, "", 1.05, 1.2, "")
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"dmc_duelist_lukemeb", "dmc_duelist_lukemeb_adv"}[i], n, RFighter, BCastle, 2+i, "dmc_vute", 1.6+0.05*float64(i), pw[i+1], "")
	}
	u = qsAU(f, "dmc_cannon", "항목", RArtillery, BCastle, 3, "", 3.2, 1.6, "")
	u.Rng, u.Src = 15, "expansion"
	qsRAirCruiser(qsAU(f, "dmc_air_cruiser", "항목", RCapital, BCastle, 3, "", 5.0, 1, ""))
	qsAU(f, "dmc_valerent", "항목", RLeader, BCastle, 0, "", 1, 1, "").Note = ""
	qsRAddPower(f, "dmc_power", "", "expansion", hexc(0xd8dadc), repRed)
}
