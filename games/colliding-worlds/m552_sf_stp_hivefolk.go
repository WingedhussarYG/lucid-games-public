package main

func init() {

	sfDefine(&SFFaction{Key: "amberhivers", Name: "진영", NameEn: "Faction", Franchise: "stp", Origin: qsDOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"항목", "", ""},
		Pal:     SFPal{Main: geoRust, Sec: geoOchre, Acc: geoBronze, Metal: hexc(0x7d6a5a), Glow: geoAmber, Dark: hexc(0x3a2216)},
		ProjCol: hexc(0xffc860), Style: "stp_amberhivers",
		Voice:   SFVoice{Lang: "amberhive", FX: 4, Pitch: 1.1},
		BldName: qsDBldNames("항목", "항목"),
		BldDesc: qsABldDesc("", ""),
		Build:   buildAmberhivers,
	})
}

var (
	geoRust   = hexc(0xa0522d)
	geoOchre  = hexc(0xc98b4e)
	geoBronze = hexc(0xa0783a)
	geoAmber  = hexc(0xffb030)
	geoSkin   = hexc(0x9a5a34)
	geoEye    = hexc(0x2a1208)
)

func buildAmberhivers(f *SFFaction) {
	pw := []float64{1, 1.25, 1.5, 1.8}
	add := ""
	qsDU(f, "kdc_worker", "항목", RWorker, BTownCenter, 0, "", 0.95, 1, "항목")
	qsDU(f, "kdc_medic", "항목", RMedic, BTownCenter, 0, "", 0.95, 1, "항목").Note = add + ""
	for i, n := range []string{"항목", "항목", "항목", "항목"} {
		qsDU(f, []string{"kdc_trooper_recruit", "kdc_trooper", "kdc_heavy_trooper", "kdc_repeater_trooper"}[i], n, RTrooper, BBarracks, i, "kdc_trooper", 0.95+0.03*float64(i), pw[i], []string{"", "", "", ""}[i]).ProjCol = hexc(0xffd070)
	}
	for i, n := range []string{"항목", "항목", ""} {
		qsDU(f, []string{"kdc_mounted", "kdc_mounted_heavy", "kdc_mounted_adv"}[i], n, RMounted, BBarracks, i+1, "kdc_mounted", 1.7+0.05*float64(i), pw[i], "항목").Rng = 1.2
	}
	u := qsDU(f, "kdc_grenade", "항목", RHeavyInf, BBarracks, 1, "", 0.95, 1, "항목")
	u.Proj = 8
	for i, n := range []string{"항목", "항목"} {
		u = qsDU(f, []string{"kdc_aa_trooper", "kdc_aa_trooper_heavy"}[i], n, RAntiAir, BBarracks, i+1, "kdc_aa", 0.95+0.05*float64(i), pw[i], "항목")
		u.AA = 2
	}
	qsDU(f, "kdc_scout", "항목", RScout, BStable, 1, "", 1.4, 1, "항목").Hover = true
	for i, n := range []string{"항목", ""} {
		u = qsDU(f, []string{"kdc_strike", "kdc_strike_heavy"}[i], n, RWalker, BStable, 1+2*i, "kdc_strike", 2.0+0.1*float64(i), pw[i], "항목")
		u.Note = ""
	}
	for i, n := range []string{"", ""} {
		qsDU(f, []string{"kdc_destroyer", "kdc_destroyer_heavy"}[i], n, RTank, BStable, 2+i, "kdc_destroyer", 2.2+0.1*float64(i), pw[i], "항목").Hover = true
	}
	for i, n := range []string{"항목", "항목"} {
		u = qsDU(f, []string{"kdc_assault", "kdc_assault_heavy"}[i], n, RAssault, BStable, 2+i, "kdc_assault", 4.0+0.2*float64(i), pw[i], "항목")
		u.Note = ""
	}
	for i, n := range []string{"항목", "항목"} {
		u = qsDU(f, []string{"kdc_artillery", "kdc_artillery_heavy"}[i], n, RArtillery, BSiege, 2+i, "kdc_artillery", 2.4+0.1*float64(i), pw[i], "항목")
		u.Hover, u.Proj, u.ProjCol = true, 9, hexc(0xffd070)
	}
	for i, n := range []string{"항목", "항목"} {
		qsDU(f, []string{"kdc_aa_mobile", "kdc_aa_mobile_heavy"}[i], n, RMobileAA, BSiege, 2+i, "kdc_aa_mobile", 2.2+0.1*float64(i), pw[i], "항목")
	}
	for i, n := range []string{"항목", "항목"} {
		u = qsDU(f, []string{"kdc_pummel", "kdc_pummel_heavy"}[i], n, RTank, BSiege, 2+i, "kdc_pummel", 2.4, pw[i], "항목")
		u.Hover, u.Rng, u.Bonus = true, 1.2, [][2]int{{clsBld2, 40}}
	}
	qsDU(f, "kdc_decimator", "항목", RArtillery, BSiege, 3, "", 2.8, 1.5, "항목").Hover = true
	for i, n := range []string{"항목", "항목", "항목"} {
		qsDU(f, []string{"kdc_fighter", "kdc_fighter_fast", "kdc_fighter_adv"}[i], n, RFighter, BAirbase, 1+i, "kdc_fighter", 1.6+0.05*float64(i), pw[i], "항목")
	}
	for i, n := range []string{"항목", "항목", "항목"} {
		qsDU(f, []string{"kdc_bomber", "kdc_bomber_enh", "kdc_bomber_adv"}[i], n, RBomber, BAirbase, 2+i/2, "kdc_bomber", 2.0+0.1*float64(i), pw[i], "항목").Note = ""
	}
	qsDU(f, "kdc_air_transport", "항목", RAirTrans, BAirbase, 1, "", 2.6, 1, "항목")
	qsDU(f, "kdc_trawler", "항목", RFisher, BDock, 0, "", 2.0, 1, "항목")
	for i, n := range []string{"항목", "항목", "항목"} {
		qsDU(f, []string{"kdc_frigate", "kdc_frigate_med", "kdc_frigate_adv"}[i], n, RNavalLight, BDock, 1+i, "kdc_frigate", 2.8+0.1*float64(i), pw[i], "항목")
	}
	for i, n := range []string{"항목", "항목"} {
		qsDU(f, []string{"kdc_destroyer_ship", "kdc_destroyer_ship_heavy"}[i], n, RNaval, BDock, 2+i, "kdc_destroyer_ship", 3.2+0.1*float64(i), pw[i], "항목")
	}
	for i, n := range []string{"항목", "항목"} {
		qsDU(f, []string{"kdc_cruiser", "kdc_cruiser_heavy"}[i], n, RNavalHeavy, BDock, 3, "kdc_cruiser", 4.0+0.2*float64(i), pw[i], "항목")
	}
	for i, n := range []string{"항목", "항목"} {
		qsDU(f, []string{"kdc_aa_destroyer", "kdc_aa_destroyer_heavy"}[i], n, RNavalAA, BDock, 2+i, "kdc_aa_destroyer", 3.0+0.1*float64(i), pw[i], "항목")
	}
	qsDU(f, "kdc_transport_ship", "항목", RTransport, BDock, 1, "", 3.0, 1, "항목")
	qsDU(f, "kdc_rizosa", "항목", RDuelist, BMonastery, 2, "kdc_duelist", 1, 0.85, "항목")
	qsDU(f, "kdc_knight", "항목", RDuelist, BMonastery, 2, "kdc_duelist", 1, 1.1, "항목")
	qsDU(f, "kdc_master", "항목", RCaster, BMonastery, 3, "", 1, 1, "항목")
	qsDU(f, "kdc_cargo", "항목", RTrader, BMarket, 1, "", 2.0, 1, "항목")
	qsDU(f, "kdc_bounty_hunter", "항목", RSniper, BCastle, 2, "", 1.05, 1.2, "항목")
	u = qsDU(f, "kdc_cannon", "항목", RArtillery, BCastle, 3, "", 3.2, 1.6, "항목")
	u.Rng, u.Hover = 15, true
	qsDU(f, "kdc_air_cruiser", "항목", RCapital, BCastle, 3, "", 5.0, 1, "항목").Note = ""
	u = qsDU(f, "kdc_amberhive_warrior", "항목", RFighter, BCastle, 2, "", 1.2, 0.95, "항목")
	u.Alt, u.Proj, u.ProjCol = 1.0, 9, hexc(0xffd070)
	qsDU(f, "kdc_mami", "항목", RBeast, BNursery, 2, "", 1.3, 1, "항목")
	qsDU(f, "kdc_reek", "항목", RBeast, BNursery, 2, "", 2.2, 1.6, "항목")
	qsDU(f, "kdc_bogenu", "항목", RBeast, BNursery, 3, "", 2.8, 2.2, "항목")
	u = qsDU(f, "kdc_koveso", "항목", RHero, BCastle, 3, "", 1.08, 1.1, "항목")
	u.Note = ""
	qsDU(f, "kdc_mikugo", "항목", RLeader, BCastle, 0, "", 1.05, 1, "항목").Note = ""
	qsRAddPower(f, "kdc_power", "", "mod", geoRust, geoBronze)
}

const (
	geoGPistol = iota
	geoGRifle
	geoGLong
	geoGRepeater
	geoGNone
	geoGTool
	geoGTube
	geoGStaff
	geoGThrow
)
