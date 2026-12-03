package main

func init() {
	sfDefine(&SFFaction{Key: "rebels", Name: "진영", NameEn: "Faction", Franchise: "stp", Origin: qsAOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: hexc(0xc9b48a), Sec: hexc(0x7a6a52), Acc: hexc(0xd9822b), Metal: hexc(0xa8a49c), Glow: hexc(0xffa060), Dark: hexc(0x3a3228)},
		ProjCol: hexc(0xff3a2a), Style: "stp_rebel",
		Voice:   SFVoice{Lang: "en_rebel", FX: 0},
		BldName: qsABldNames("항목", "항목"),
		BldDesc: qsABldDesc("", ""),
		Build:   buildRebels,
	})
}

var (
	rebTan    = hexc(0xc9b48a)
	rebBrown  = hexc(0x6a5440)
	rebOrange = hexc(0xd9822b)
	rebWhite  = hexc(0xe8e4dc)
	rebSkin   = hexc(0xe0b494)
)

func buildRebels(f *SFFaction) {
	ex := "expansion"
	pw := []float64{1, 1.25, 1.5, 1.8}
	qsAU(f, "elb_worker", "항목", RWorker, BTownCenter, 0, "", 1, 1, "")
	qsAU(f, "elb_medic", "항목", RMedic, BTownCenter, 0, "", 1, 1, "")
	for i, n := range []string{"부대", "부대", "부대", "부대"} {
		qsAU(f, []string{"elb_trooper_recruit", "elb_trooper", "elb_heavy_trooper", "elb_repeater_trooper"}[i], n, RTrooper, BBarracks, i, "elb_trooper", 1+0.02*float64(i), pw[i], []string{"", "", "", ""}[i])
	}
	for i, n := range []string{"부대", "부대", "부대"} {
		qsAU(f, []string{"elb_mounted", "elb_mounted_heavy", "elb_mounted_adv"}[i], n, RMounted, BBarracks, i+1, "elb_mounted", 1.7+0.05*float64(i), pw[i], "")
	}
	u := qsAU(f, "elb_grenade", "항목", RHeavyInf, BBarracks, 1, "", 1, 1, "")
	u.Proj = 8
	for i, n := range []string{"부대", "부대"} {
		u = qsAU(f, []string{"elb_aa_trooper", "elb_aa_trooper_heavy"}[i], n, RAntiAir, BBarracks, i+1, "elb_aa", 1, pw[i], "")
		u.AA = 2
	}
	qsAU(f, "elb_scout", "항목", RScout, BStable, 1, "", 1.4, 1, "").Hover = true
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"elb_strike", "elb_strike_heavy"}[i], n, RLightVeh, BStable, 1+2*i, "elb_strike", 2.0+0.1*float64(i), pw[i], "").Hover = true
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"elb_destroyer", "elb_destroyer_heavy"}[i], n, RTank, BStable, 2+i, "elb_destroyer", 2.2+0.1*float64(i), pw[i], "").Hover = true
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"elb_assault", "elb_assault_heavy"}[i], n, RAssault, BStable, 2+i, "elb_assault", 3.6+0.2*float64(i), pw[i], "").Hover = true
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"elb_artillery", "elb_artillery_heavy"}[i], n, RArtillery, BSiege, 2+i, "elb_artillery", 2.4, pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"elb_aa_mobile", "elb_aa_mobile_heavy"}[i], n, RMobileAA, BSiege, 2+i, "elb_aa_mobile", 2.2, pw[i], "").Hover = true
	}
	for i, n := range []string{"부대", "부대"} {
		u = qsAU(f, []string{"elb_pummel", "elb_pummel_heavy"}[i], n, RTank, BSiege, 2+i, "elb_pummel", 2.4, pw[i], "")
		u.Hover, u.Rng, u.Bonus = true, 1.2, [][2]int{{clsBld2, 40}}
	}
	qsRDecimator(qsAU(f, "elb_decimator", "항목", RAssault, BStable, 3, "", 2.8, 1.4, "")).Hover = true
	for i, n := range []string{"부대", "부대", "부대"} {
		qsAU(f, []string{"elb_fighter", "elb_fighter_fast", "elb_fighter_adv"}[i], n, RFighter, BAirbase, 1+i, "elb_fighter", 1.5+0.15*float64(min(i, 1)), pw[i], []string{"", "", ""}[i])
	}
	qsAU(f, "elb_a_wing", "항목", RFighter, BAirbase, 3, "", 1.4, 1.5, "").Src = ex
	for i, n := range []string{"부대", "부대", "부대"} {
		qsAU(f, []string{"elb_bomber", "elb_bomber_enh", "elb_bomber_adv"}[i], n, RBomber, BAirbase, 2+i/2, "elb_bomber", 1.9+0.05*float64(i), pw[i], "")
	}
	u = qsAU(f, "elb_b_wing", "항목", RBomber, BAirbase, 3, "", 1.9, 1.7, "")
	u.Note = ""
	qsAU(f, "elb_air_transport", "항목", RAirTrans, BAirbase, 1, "", 2.6, 1, "")
	qsAU(f, "elb_trawler", "항목", RFisher, BDock, 0, "", 2.0, 1, "")
	for i, n := range []string{"부대", "부대", "부대"} {
		qsAU(f, []string{"elb_frigate", "elb_frigate_med", "elb_frigate_adv"}[i], n, RNavalLight, BDock, 1+i, "elb_frigate", 2.8+0.1*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"elb_destroyer_ship", "elb_destroyer_ship_heavy"}[i], n, RNaval, BDock, 2+i, "elb_destroyer_ship", 3.2, pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"elb_cruiser", "elb_cruiser_heavy"}[i], n, RNavalHeavy, BDock, 3, "elb_cruiser", 4.0+0.2*float64(i), pw[i], "")
	}
	for i, n := range []string{"부대", "부대"} {
		qsAU(f, []string{"elb_aa_destroyer", "elb_aa_destroyer_heavy"}[i], n, RNavalAA, BDock, 2+i, "elb_aa_destroyer", 3.0, pw[i], "")
	}
	qsAU(f, "elb_transport_ship", "항목", RTransport, BDock, 1, "", 3.0, 1, "")
	qsAU(f, "elb_rizosa", "항목", RDuelist, BMonastery, 2, "elb_duelist", 1, 0.85, "").Src = ex
	qsAU(f, "elb_knight", "항목", RDuelist, BMonastery, 2, "elb_duelist", 1, 1.1, "")
	qsAU(f, "elb_master", "항목", RCaster, BMonastery, 3, "", 1, 1, "")
	qsAU(f, "elb_cargo", "항목", RTrader, BMarket, 1, "", 2.0, 1, "")
	qsAU(f, "elb_bounty_hunter", "항목", RSniper, BCastle, 2, "", 1.05, 1.2, "")
	for i, n := range []string{"부대", "부대"} {
		u = qsAU(f, []string{"elb_mosarim", "elb_mosarim_armored"}[i], n, RGunship, BCastle, 2+i, "elb_mosarim", 1.8, pw[i]*1.1, "")
		u.Alt = 1.0
	}
	u = qsAU(f, "elb_cannon", "항목", RArtillery, BCastle, 3, "", 3.2, 1.6, "")
	u.Rng, u.Src = 15, ex
	qsRAirCruiser(qsAU(f, "elb_air_cruiser", "항목", RCapital, BCastle, 3, "", 5.0, 1, ""))
	qsAU(f, "elb_pesifi", "항목", RLeader, BCastle, 0, "", 1, 1, "").Note = ""
	qsRAddPower(f, "elb_power", "", ex, hexc(0xb8a27a), rebOrange)
}
