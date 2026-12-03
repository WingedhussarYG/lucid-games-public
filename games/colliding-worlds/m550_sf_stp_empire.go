package main

func init() {
	sfDefine(&SFFaction{Key: "empire", Name: "진영", NameEn: "Faction", Franchise: "stp", Origin: qsAOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: hexc(0x9a9ea4), Sec: hexc(0x2a2c30), Acc: hexc(0xc8102e), Metal: hexc(0x6e7278), Glow: hexc(0xff5a3a), Dark: hexc(0x1c1e22)},
		ProjCol: hexc(0xff3020), Style: "stp_empire",
		Voice:   SFVoice{Lang: "en_mil", FX: 1},
		BldName: qsABldNames("항목", "항목"),
		BldDesc: qsABldDesc("", ""),
		Build:   buildEmpire,
	})
}

func buildEmpire(f *SFFaction) {
	ex := "expansion"
	pw := []float64{1, 1.25, 1.5, 1.8}
	qsAU(f, "etr_worker", "항목", RWorker, BTownCenter, 0, "", 1, 1, "")
	qsAU(f, "etr_medic", "항목", RMedic, BTownCenter, 0, "", 1, 1, "")

	for i, n := range []string{"부대", "부대", "부대", "부대"} {
		u := qsAU(f, []string{"etr_trooper_recruit", "etr_trooper", "etr_heavy_trooper", "etr_repeater_trooper"}[i], n, RTrooper, BBarracks, i, "etr_trooper", 1+0.02*float64(i), pw[i], []string{"", "", "", ""}[i])
		_ = u
	}
	for i, n := range []string{"부대", "부대", "부대"} {
		qsAU(f, []string{"etr_mounted", "etr_mounted_heavy", "etr_mounted_adv"}[i], n, RMounted, BBarracks, i+1, "etr_mounted", 1.7+0.05*float64(i), pw[i], "")
	}
	u := qsAU(f, "etr_grenade", "항목", RHeavyInf, BBarracks, 1, "", 1, 1, "")
	u.Proj = 8
	for i, n := range []string{"부대", "부대"} {
		u = qsAU(f, []string{"etr_aa_trooper", "etr_aa_trooper_heavy"}[i], n, RAntiAir, BBarracks, i+1, "etr_aa", 1, pw[i], "")
		u.AA = 2
	}

	qsAU(f, "etr_scout", "항목", RScout, BStable, 1, "", 1.4, 1, "").Hover = true
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"etr_strike", "etr_strike_heavy"}[i], n, RWalker, BStable, 1+2*i, "etr_strike", 2.0+0.1*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"etr_destroyer", "etr_destroyer_heavy"}[i], n, RTank, BStable, 2+i, "etr_destroyer", 2.4+0.2*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"etr_assault", "etr_assault_heavy"}[i], n, RAssault, BStable, 2+i, "etr_assault", 4.4+0.2*float64(i), pw[i]*1.15, "")
	}

	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"etr_artillery", "etr_artillery_heavy"}[i], n, RArtillery, BSiege, 2+i, "etr_artillery", 2.4, pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"etr_aa_mobile", "etr_aa_mobile_heavy"}[i], n, RMobileAA, BSiege, 2+i, "etr_aa_mobile", 2.2, pw[i], "").Hover = true
	}
	for i, n := range []string{"부대", "부대"} {
		u = qsAU(f, []string{"etr_pummel", "etr_pummel_heavy"}[i], n, RTank, BSiege, 2+i, "etr_pummel", 2.4, pw[i], "")
		u.Hover, u.Rng, u.Bonus = true, 1.2, [][2]int{{clsBld2, 40}}
	}
	qsRDecimator(qsAU(f, "etr_decimator", "항목", RAssault, BStable, 3, "", 2.8, 1.4, ""))

	for i, n := range []string{"부대", "부대", "부대"} {
		qsAU(f, []string{"etr_fighter", "etr_fighter_fast", "etr_fighter_adv"}[i], n, RFighter, BAirbase, 1+i, "etr_fighter", 1.4+0.1*float64(i), pw[i], []string{"", "", ""}[i])
	}
	for i, n := range []string{"부대", "부대", "부대"} {
		qsAU(f, []string{"etr_bomber", "etr_bomber_enh", "etr_bomber_adv"}[i], n, RBomber, BAirbase, 2+i/2, "etr_bomber", 1.8+0.05*float64(i), pw[i], "")
	}
	qsAU(f, "etr_air_transport", "항목", RAirTrans, BAirbase, 1, "", 2.6, 1, "")

	qsAU(f, "etr_trawler", "항목", RFisher, BDock, 0, "", 2.0, 1, "")
	for i, n := range []string{"부대", "부대", "부대"} {
		qsAU(f, []string{"etr_frigate", "etr_frigate_med", "etr_frigate_adv"}[i], n, RNavalLight, BDock, 1+i, "etr_frigate", 2.8+0.1*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"etr_destroyer_ship", "etr_destroyer_ship_heavy"}[i], n, RNaval, BDock, 2+i, "etr_destroyer_ship", 3.2, pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"etr_cruiser", "etr_cruiser_heavy"}[i], n, RNavalHeavy, BDock, 3, "etr_cruiser", 4.0+0.2*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"etr_aa_destroyer", "etr_aa_destroyer_heavy"}[i], n, RNavalAA, BDock, 2+i, "etr_aa_destroyer", 3.0, pw[i], "")
	}
	qsAU(f, "etr_transport_ship", "항목", RTransport, BDock, 1, "", 3.0, 1, "")

	qsAU(f, "etr_rizosa", "항목", RDuelist, BMonastery, 2, "etr_oracleguard", 1, 0.85, "").Src = ex
	qsAU(f, "etr_knight", "항목", RDuelist, BMonastery, 2, "etr_oracleguard", 1, 1.1, "")
	qsAU(f, "etr_master", "항목", RCaster, BMonastery, 3, "", 1, 1, "")
	qsAU(f, "etr_cargo", "항목", RTrader, BMarket, 1, "", 2.0, 1, "")
	u = qsAU(f, "etr_figutu", "항목", RScout, BTownCenter, 1, "", 1.3, 1, "")
	u.Hover, u.Src = true, ex
	qsAU(f, "etr_bounty_hunter", "항목", RSniper, BCastle, 2, "", 1.05, 1.2, "")
	for i, n := range []string{"부대", "부대"} {
		r := RMelee
		if i == 1 {
			r = RElite
		}
		qsAU(f, []string{"etr_dark_trooper", "etr_dark_trooper_2"}[i], n, r, BCastle, 2+i, "etr_dark", 1.3+0.2*float64(i), 1.2+0.3*float64(i), []string{"", ""}[i])
	}
	u = qsAU(f, "etr_cannon", "항목", RArtillery, BCastle, 3, "", 3.2, 1.6, "")
	u.Rng, u.Src = 15, ex
	qsRAirCruiser(qsAU(f, "etr_air_cruiser", "항목", RCapital, BCastle, 3, "", 5.0, 1, ""))
	qsAU(f, "etr_valerent", "항목", RLeader, BCastle, 0, "", 0.95, 1, "").Note = ""
	u = qsAU(f, "etr_zikoda", "항목", RHero, BCastle, 3, "", 1.12, 1.2, "")
	u.Hero, u.Src = true, "campaign"
	qsRAddPower(f, "etr_power", "", ex, hexc(0x5c6066), hexc(0x2a2c30))
}

var (
	empWhite = hexc(0xeceef0)
	empBlack = hexc(0x16181a)
)
