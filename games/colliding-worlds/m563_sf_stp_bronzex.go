package main

func init() {
	sfDefine(&SFFaction{Key: "bronzex", Name: "진영", NameEn: "Faction", Franchise: "stp", Origin: qsDOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: znGreen, Sec: znBlack, Acc: znBrass, Metal: hexc(0x8a867c), Glow: hexc(0xff8a2a), Dark: hexc(0x121410)},
		ProjCol: hexc(0xff6a20), Style: "stp_bronzex",
		Voice:   SFVoice{Lang: "en_rebel", FX: 1, Pitch: 0.95},
		BldName: qsDBldNames("항목", "항목"),
		BldDesc: qsABldDesc("", ""),
		Build:   buildBronzex,
	})
}

var (
	znGreen = hexc(0x4e5c42)
	znBlack = hexc(0x2a2c28)
	znBrass = hexc(0xb08d3c)
	znSkin  = hexc(0xd2a888)
	znCloth = hexc(0x4a5840)
)

func buildBronzex(f *SFFaction) {
	pw := []float64{1, 1.25, 1.5, 1.8}
	add := ""
	qsDU(f, "bronzex_worker", "항목", RWorker, BTownCenter, 0, "", 1, 1, "항목")
	qsDU(f, "bronzex_medic", "항목", RMedic, BTownCenter, 0, "", 1, 1, "항목")
	for i, n := range []string{"항목", "항목", "항목", "항목"} {
		qsDU(f, []string{"bronzex_trooper_recruit", "bronzex_trooper", "bronzex_heavy_trooper", "bronzex_repeater_trooper"}[i], n, RTrooper, BBarracks, i, "bronzex_trooper", 1+0.03*float64(i), pw[i]*0.92, []string{"", "", "", ""}[i])
	}
	for i, n := range []string{"항목", "항목", "항목"} {
		u := qsDU(f, []string{"bronzex_mounted", "bronzex_mounted_heavy", "bronzex_mounted_adv"}[i], n, RMounted, BBarracks, i+1, "bronzex_mounted", 1.7+0.05*float64(i), pw[i], "항목")
		u.Hover = true
		if i > 0 {
			u.Note = ""
		}
	}
	u := qsDU(f, "bronzex_grenade", "항목", RHeavyInf, BBarracks, 1, "", 1, 1, "항목")
	u.Proj = 8
	for i, n := range []string{"항목", "항목"} {
		u = qsDU(f, []string{"bronzex_aa_trooper", "bronzex_aa_trooper_heavy"}[i], n, RAntiAir, BBarracks, i+1, "bronzex_aa", 1+0.05*float64(i), pw[i], "항목")
		u.AA = 2
	}
	qsDU(f, "bronzex_scout", "항목", RScout, BStable, 1, "", 1.4, 1, "항목").Hover = true
	for i, n := range []string{"항목", ""} {
		u = qsDU(f, []string{"bronzex_strike", "bronzex_strike_heavy"}[i], n, RLightVeh, BStable, 1+2*i, "bronzex_strike", 2.0+0.1*float64(i), pw[i], "항목")
		u.Hover = true
	}
	for i, n := range []string{"항목", ""} {
		u = qsDU(f, []string{"bronzex_destroyer", "bronzex_destroyer_heavy"}[i], n, RTank, BStable, 2+i, "bronzex_destroyer", 2.2+0.1*float64(i), pw[i], "항목")
		u.Hover = true
	}
	for i, n := range []string{"항목", "항목"} {
		u = qsDU(f, []string{"bronzex_assault", "bronzex_assault_heavy"}[i], n, RAssault, BStable, 2+i, "bronzex_assault", 3.8+0.3*float64(i), pw[i], "항목")
		u.Hover = true
	}
	for i, n := range []string{"항목", "항목"} {
		u = qsDU(f, []string{"bronzex_artillery", "bronzex_artillery_heavy"}[i], n, RArtillery, BSiege, 2+i, "bronzex_artillery", 2.4+0.1*float64(i), pw[i], "항목")
		u.Note = ""
	}
	for i, n := range []string{"항목", "항목"} {
		qsDU(f, []string{"bronzex_aa_mobile", "bronzex_aa_mobile_heavy"}[i], n, RMobileAA, BSiege, 2+i, "bronzex_aa_mobile", 2.2+0.1*float64(i), pw[i], "항목").Hover = true
	}
	for i, n := range []string{"항목", "항목"} {
		u = qsDU(f, []string{"bronzex_pummel", "bronzex_pummel_heavy"}[i], n, RTank, BSiege, 2+i, "bronzex_pummel", 2.4, pw[i], "항목")
		u.Hover, u.Rng, u.Bonus = true, 1.2, [][2]int{{clsBld2, 40}}
	}
	qsDU(f, "bronzex_decimator", "항목", RArtillery, BSiege, 3, "", 2.8, 1.5, "항목")
	for i, n := range []string{"항목", "항목", "항목"} {
		qsDU(f, []string{"bronzex_fighter", "bronzex_fighter_fast", "bronzex_fighter_adv"}[i], n, RFighter, BAirbase, 1+i, "bronzex_fighter", 1.6+0.05*float64(i), pw[i], "항목")
	}
	for i, n := range []string{"항목", "항목", "항목"} {
		qsDU(f, []string{"bronzex_bomber", "bronzex_bomber_enh", "bronzex_bomber_adv"}[i], n, RBomber, BAirbase, 2+i/2, "bronzex_bomber", 2.0+0.1*float64(i), pw[i], "항목")
	}
	qsDU(f, "bronzex_air_transport", "항목", RAirTrans, BAirbase, 1, "", 2.6, 1, "항목")
	qsDU(f, "bronzex_trawler", "항목", RFisher, BDock, 0, "", 2.0, 1, "항목")
	for i, n := range []string{"항목", "항목", "항목"} {
		qsDU(f, []string{"bronzex_frigate", "bronzex_frigate_med", "bronzex_frigate_adv"}[i], n, RNavalLight, BDock, 1+i, "bronzex_frigate", 2.8+0.1*float64(i), pw[i], "항목")
	}
	for i, n := range []string{"항목", "항목"} {
		qsDU(f, []string{"bronzex_destroyer_ship", "bronzex_destroyer_ship_heavy"}[i], n, RNaval, BDock, 2+i, "bronzex_destroyer_ship", 3.2+0.1*float64(i), pw[i], "항목")
	}
	for i, n := range []string{"항목", "항목"} {
		qsDU(f, []string{"bronzex_cruiser", "bronzex_cruiser_heavy"}[i], n, RNavalHeavy, BDock, 3, "bronzex_cruiser", 4.0+0.2*float64(i), pw[i], "항목")
	}
	for i, n := range []string{"항목", "항목"} {
		qsDU(f, []string{"bronzex_aa_destroyer", "bronzex_aa_destroyer_heavy"}[i], n, RNavalAA, BDock, 2+i, "bronzex_aa_destroyer", 3.0+0.1*float64(i), pw[i], "항목")
	}
	qsDU(f, "bronzex_transport_ship", "항목", RTransport, BDock, 1, "", 3.0, 1, "항목")
	qsDU(f, "bronzex_rizosa", "항목", RDuelist, BMonastery, 2, "bronzex_dark", 1, 0.85, "항목").Note = ""
	qsDU(f, "bronzex_knight", "항목", RDuelist, BMonastery, 2, "bronzex_dark", 1, 1.1, "항목")
	qsDU(f, "bronzex_master", "항목", RCaster, BMonastery, 3, "", 1, 1, "항목")
	qsDU(f, "bronzex_cargo", "항목", RTrader, BMarket, 1, "", 2.0, 1, "항목")
	qsDU(f, "bronzex_bounty_hunter", "항목", RSniper, BCastle, 2, "", 1.05, 1.2, "항목").Note = ""
	for i, n := range []string{"항목", "항목"} {
		u = qsDU(f, []string{"bronzex_tizuro", "bronzex_tizuro_veteran"}[i], n, RAntiArmor, BCastle, 2+i, "bronzex_tizuro", 1.05, pw[i]*1.15, "항목")
		u.Proj, u.Blast = 8, 0.6
	}
	u = qsDU(f, "bronzex_fanafad", "항목", RElite, BCastle, 2, "", 1.3, 1, "항목")
	u.Note = add + ""
	u = qsDU(f, "bronzex_cannon", "항목", RArtillery, BCastle, 3, "", 3.2, 1.6, "항목")
	u.Rng = 15
	qsDU(f, "bronzex_air_cruiser", "항목", RCapital, BCastle, 3, "", 5.0, 1, "항목")
	qsDU(f, "bronzex_nusure", "항목", RBeast, BNursery, 2, "", 0.9, 0.9, "항목").Note = ""
	u = qsDU(f, "bronzex_tifa", "항목", RHero, BCastle, 3, "", 1.02, 1.1, "항목")
	u.Note = ""
	qsDU(f, "bronzex_fabedi", "항목", RLeader, BCastle, 0, "", 1.0, 1, "항목").Note = ""
	qsRAddPower(f, "bronzex_power", "", "mod", znGreen, znBrass)
}
