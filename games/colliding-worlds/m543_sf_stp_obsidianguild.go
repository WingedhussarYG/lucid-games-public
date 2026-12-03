package main

func init() {
	sfDefine(&SFFaction{Key: "obsidianguild", Name: "진영", NameEn: "Faction", Franchise: "stp", Origin: qsDOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: bsBlack, Sec: bsRed, Acc: bsGold, Metal: hexc(0x7a7280), Glow: hexc(0xff4a30), Dark: hexc(0x0a0808)},
		ProjCol: hexc(0xff3020), Style: "stp_obsidianguild",
		Voice:   SFVoice{Lang: "en_noble", FX: 1, Pitch: 0.9},
		BldName: qsDBldNames("항목", "항목"),
		BldDesc: qsABldDesc("", ""),
		Build:   buildBlackSun,
	})
}

var (
	bsBlack = hexc(0x4a4250)
	bsRed   = hexc(0xb8262c)
	bsGold  = hexc(0xe8b840)
	bsSkin  = hexc(0xd8b094)
	bsArmor = hexc(0x3a3440)
	bsGreen = hexc(0x5a9a50)
	bsMagic = hexc(0x60ff70)
)

func buildBlackSun(f *SFFaction) {
	pw := []float64{1, 1.25, 1.5, 1.8}
	add := ""
	qsDU(f, "obg_worker", "항목", RWorker, BTownCenter, 0, "", 1, 1, "항목")
	qsDU(f, "obg_medic", "항목", RMedic, BTownCenter, 0, "", 1, 1, "항목").Note = ""
	for i, n := range []string{"항목", "항목", "항목", "항목"} {
		qsDU(f, []string{"obg_trooper_recruit", "obg_trooper", "obg_heavy_trooper", "obg_repeater_trooper"}[i], n, RTrooper, BBarracks, i, "obg_trooper", 1+0.03*float64(i), pw[i], []string{"", "", "", ""}[i])
	}
	for i, n := range []string{"항목", "항목", "항목"} {
		u := qsDU(f, []string{"obg_mounted", "obg_mounted_heavy", "obg_mounted_adv"}[i], n, RMounted, BBarracks, i+1, "obg_mounted", 1.7+0.05*float64(i), pw[i], "항목")
		u.Hover = true
	}
	u := qsDU(f, "obg_grenade", "항목", RHeavyInf, BBarracks, 1, "", 1, 1, "항목")
	u.Proj = 8
	for i, n := range []string{"항목", "항목"} {
		u = qsDU(f, []string{"obg_aa_trooper", "obg_aa_trooper_heavy"}[i], n, RAntiAir, BBarracks, i+1, "obg_aa", 1+0.05*float64(i), pw[i], "항목")
		u.AA = 2
	}
	qsDU(f, "obg_scout", "항목", RScout, BStable, 1, "", 1.4, 1, "항목").Hover = true
	for i, n := range []string{"항목", ""} {
		qsDU(f, []string{"obg_strike", "obg_strike_heavy"}[i], n, RWalker, BStable, 1+2*i, "obg_strike", 2.0+0.1*float64(i), pw[i], "항목")
	}
	for i, n := range []string{"항목", ""} {
		qsDU(f, []string{"obg_destroyer", "obg_destroyer_heavy"}[i], n, RTank, BStable, 2+i, "obg_destroyer", 2.2+0.1*float64(i), pw[i], "항목").Hover = true
	}
	for i, n := range []string{"항목", "항목"} {
		qsDU(f, []string{"obg_assault", "obg_assault_heavy"}[i], n, RAssault, BStable, 2+i, "obg_assault", 4.0+0.2*float64(i), pw[i], "항목")
	}
	for i, n := range []string{"항목", "항목"} {
		qsDU(f, []string{"obg_artillery", "obg_artillery_heavy"}[i], n, RArtillery, BSiege, 2+i, "obg_artillery", 2.4+0.1*float64(i), pw[i], "항목")
	}
	for i, n := range []string{"항목", "항목"} {
		qsDU(f, []string{"obg_aa_mobile", "obg_aa_mobile_heavy"}[i], n, RMobileAA, BSiege, 2+i, "obg_aa_mobile", 2.2+0.1*float64(i), pw[i], "항목").Hover = true
	}
	for i, n := range []string{"항목", "항목"} {
		u = qsDU(f, []string{"obg_pummel", "obg_pummel_heavy"}[i], n, RTank, BSiege, 2+i, "obg_pummel", 2.4, pw[i], "항목")
		u.Hover, u.Rng, u.Bonus = true, 1.2, [][2]int{{clsBld2, 40}}
	}
	qsDU(f, "obg_decimator", "항목", RArtillery, BSiege, 3, "", 2.8, 1.5, "항목")
	for i, n := range []string{"항목", "항목", "항목"} {
		u = qsDU(f, []string{"obg_fighter", "obg_fighter_fast", "obg_fighter_adv"}[i], n, RFighter, BAirbase, 1+i, "obg_fighter", 1.6+0.05*float64(i), pw[i], "항목")
		u.Note = ""
	}
	for i, n := range []string{"항목", "항목", "항목"} {
		qsDU(f, []string{"obg_bomber", "obg_bomber_enh", "obg_bomber_adv"}[i], n, RBomber, BAirbase, 2+i/2, "obg_bomber", 2.0+0.1*float64(i), pw[i], "항목")
	}
	qsDU(f, "obg_air_transport", "항목", RAirTrans, BAirbase, 1, "", 2.6, 1, "항목")
	qsDU(f, "obg_trawler", "항목", RFisher, BDock, 0, "", 2.0, 1, "항목")
	for i, n := range []string{"항목", "항목", "항목"} {
		qsDU(f, []string{"obg_frigate", "obg_frigate_med", "obg_frigate_adv"}[i], n, RNavalLight, BDock, 1+i, "obg_frigate", 2.8+0.1*float64(i), pw[i], "항목")
	}
	for i, n := range []string{"항목", "항목"} {
		qsDU(f, []string{"obg_destroyer_ship", "obg_destroyer_ship_heavy"}[i], n, RNaval, BDock, 2+i, "obg_destroyer_ship", 3.2+0.1*float64(i), pw[i], "항목")
	}
	for i, n := range []string{"항목", "항목"} {
		qsDU(f, []string{"obg_cruiser", "obg_cruiser_heavy"}[i], n, RNavalHeavy, BDock, 3, "obg_cruiser", 4.0+0.2*float64(i), pw[i], "항목")
	}
	for i, n := range []string{"항목", "항목"} {
		qsDU(f, []string{"obg_aa_destroyer", "obg_aa_destroyer_heavy"}[i], n, RNavalAA, BDock, 2+i, "obg_aa_destroyer", 3.0+0.1*float64(i), pw[i], "항목")
	}
	qsDU(f, "obg_transport_ship", "항목", RTransport, BDock, 1, "", 3.0, 1, "항목")
	qsDU(f, "obg_rizosa", "항목", RDuelist, BMonastery, 2, "obg_ns", 1, 0.85, "항목").Note = ""
	qsDU(f, "obg_knight", "항목", RDuelist, BMonastery, 2, "obg_ns", 1, 1.1, "항목")
	qsDU(f, "obg_master", "항목", RCaster, BMonastery, 3, "", 1, 1, "항목")
	qsDU(f, "obg_cargo", "항목", RTrader, BMarket, 1, "", 2.0, 1, "항목")
	qsDU(f, "obg_bounty_hunter", "항목", RSniper, BCastle, 2, "", 1.05, 1.2, "항목")
	u = qsDU(f, "obg_gladiator_autom", "항목", RMelee, BCastle, 2, "", 1.6, 1.8, "항목")
	u.Note = ""
	qsDU(f, "obg_rilodad_hunter", "항목", RTrooper, BCastle, 2, "", 1, 1.4, "항목").ProjCol = bsMagic
	u = qsDU(f, "obg_somu", "항목", RElite, BCastle, 3, "", 1.02, 1.2, "항목")
	u.Note = add + "항목"
	u = qsDU(f, "obg_cannon", "항목", RArtillery, BCastle, 3, "", 3.2, 1.6, "항목")
	u.Rng = 15
	qsDU(f, "obg_air_cruiser", "항목", RCapital, BCastle, 3, "", 5.0, 1, "항목")
	u = qsDU(f, "obg_gara", "항목", RHero, BCastle, 3, "", 1.0, 1.1, "항목")
	u.Note = ""
	qsDU(f, "obg_piferi", "항목", RLeader, BCastle, 0, "", 1.05, 1, "항목").Note = ""
	qsRAddPower(f, "obg_power", "", "mod", bsArmor, bsGold)
}
