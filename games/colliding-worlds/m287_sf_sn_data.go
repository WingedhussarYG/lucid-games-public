package main

import "fmt"

const qgOrigin = ""

func init() {
	for _, d := range []struct {
		key, name, en, style, desc string
		main, sec, glow            uint32
		build                      func(*SFFaction)
	}{
		{"sn_league", "부대", "Unit", "sn_fed", "", 0xe0e6df, 0x325a8b, 0x68e8cc, qgBuildFederation},
		{"sn_rebels", "부대", "Unit", "sn_duvanaz", "", 0x718b66, 0x6a3c54, 0xff5e9b, qgBuildNovenGuard},
		{"sn_council", "부대", "Unit", "sn_council", "", 0xb2bacd, 0x555685, 0x72d7ff, qgBuildCouncilguard},
	} {
		f := sfDefine(&SFFaction{Key: d.key, Name: d.name, NameEn: d.en, Franchise: "skyframe", Origin: qgOrigin,
			Type: "진영", Desc: d.desc, Style: d.style, Build: d.build, ScoutKey: d.key + "_scout",
			Pal:     SFPal{Main: hexc(d.main), Sec: hexc(d.sec), Acc: hexc(0xc54f45), Metal: hexc(0x79838c), Dark: hexc(0x202b35), Glow: hexc(d.glow)},
			ProjCol: hexc(d.glow), Voice: SFVoice{Lang: "en_mil"},

			BldName: qgBuildingNames(d.key), BldDesc: qgBuildingDescs(d.key),
			AgeNames: []string{"항목", "항목", "항목", "항목"},
		})
		switch d.key {
		case "sn_league":
			f.Bonuses = []string{"항목", "항목"}
		case "sn_rebels":
			f.Bonuses = []string{"항목", "항목"}
		case "sn_council":
			f.Bonuses = []string{"항목", "항목"}
		}

	}
}

func qgUnit(f *SFFaction, key, name, model string, role Role, bld BKind, age int) *SFUnit {
	h := 2.7
	switch role {
	case RWorker:
		h = 2
	case RArtillery:
		h = 2.8
	case RCapital:
		h = 5.2
	case RAirTrans, RTransport:
		h = 3.5
	case RFisher, RTrader:
		h = 2.5
	case RSuper:
		h = 4.6
	}
	u := SFUnit{Key: key, Name: name, Role: role, Bld: bld, Age: age, H: h, Size: 1, R: 0.48, AA: -1, Src: "mod",
		Desc: fmt.Sprintf("%s. 유인 기동병기로 운용합니다.", name), Note: ""}
	u.Tune = func(d *UnitData) {
		qgMechanical(d)
		if role != RWorker && role != RHarvester && role != RFisher && role != RTransport && role != RTrader && !d.Fly {
			d.Cat = "vehicle"
		}
	}
	return f.U(u)
}

func qgMechanical(d *UnitData) {
	var armour [][2]int
	heavy := false
	for _, a := range d.Armors {
		if a[0] == clsInf || a[0] == clsMount || a[0] == clsRanged {
			continue
		}
		armour = append(armour, a)
		heavy = heavy || a[0] == clsHeavy
	}
	if !heavy {
		armour = append(armour, [2]int{clsHeavy, 0})
	}
	d.Armors = armour
}

func qgAdded(u *SFUnit, desc string) *SFUnit {
	u.Src = "campaign"
	u.Note = fmt.Sprintf("게임용 추가: %s", desc)
	return u
}
func qgHero(u *SFUnit) *SFUnit {
	u.Hero = true
	u.Line = u.Key
	u.HP = 720
	u.Pow = 1.35
	u.Cost = &Cost{W: 220, G: 280, S: 80}
	u.Time = 80
	return u
}
func qgAA(u *SFUnit) *SFUnit                      { u.AA = 1; return u }
func qgSpell(u *SFUnit, as ...*SFAbility) *SFUnit { u.Abilities = append(u.Abilities, as...); return u }

func qgBuildFederation(f *SFFaction) {
	u := qgUnit(f, "sn_fed_ball", "항목", "ball", RWorker, BTownCenter, 0)
	u.Desc = ""
	u.Tune = func(d *UnitData) { qgMechanical(d); d.Atk = 0; d.Attacks = nil }
	u = qgUnit(f, "sn_league_scout", "항목", "zobe", RScout, BStable, 0)
	qgAdded(u, "항목")
	qgUnit(f, "sn_fed_zobe_custom", "항목", "zobe_custom", RTrooper, BBarracks, 0).HP = 150
	qgSpell(f.byKey["sn_fed_zobe_custom"], qgOverdrive())
	u = qgUnit(f, "sn_fed_arccannon2", "항목", "arccannon2", RHeavyInf, BBarracks, 1)
	u.HP = 210
	u.Rng = 6
	u.Volley = 2
	u.Blast = 0.5
	qgSpell(u, qgOverdrive())
	u = qgUnit(f, "sn_fed_zobe_sniper", "항목", "zobe_sniper", RMedic, BTownCenter, 0)
	u.Heal = 6
	u.HP = 150
	qgSpell(u, qgRepair(), qgRestore(), qgOpticalFlare())
	u.Desc = ""
	u = qgAA(qgUnit(f, "sn_fed_poga02", "항목", "poga02", RAntiArmor, BCastle, 3))
	u.HP = 420
	qgSpell(u, qgNuke(), qgLockdown(), qgCloak("sn_poga02_cloak", "항목"))
	u.NeedTech = true
	u = qgUnit(f, "sn_fed_zobe", "항목", "zobe", RLightVeh, BStable, 1)
	u.HP = 220
	qgSpell(u, qgMinefield())
	u = qgUnit(f, "sn_fed_arctank", "항목", "arctank", RTank, BSiege, 1)
	u.HP = 350
	u.Rng = 6
	u.Volley = 2
	qgTransform(f, u, "sn_fed_arctank_siege", "항목", "arctank_siege", false, true, 12)
	u = qgAA(qgUnit(f, "sn_fed_ground_skyframe", "항목", "ground", RWalker, BStable, 2))
	u.HP = 340
	qgSpell(u, qgGrenade())
	u = qgUnit(f, "sn_fed_zobe_commando", "항목", "zobe_commando", RFighter, BAirbase, 1)
	u.HP = 220
	qgSpell(u, qgCloak("sn_commando_cloak", "항목"))
	u.Note = ""
	qgUnit(f, "sn_fed_gifezu", "항목", "gifezu", RAirTrans, BAirbase, 1)
	u = qgUnit(f, "sn_fed_nuseder", "항목", "nuseder", RDetector, BAirbase, 3)
	u.H = 4.2
	u.HP = 450
	u.R = 0.85
	qgSpell(u, qgBarrier(), qgEMP(), qgRadiation())
	u.Desc = ""
	u = qgAA(qgUnit(f, "sn_fed_maruka", "항목", "maruka", RCapital, BAirbase, 2))
	u.H = 4.4
	u.HP = 850
	u.Pow = 0.7
	u.Volley = 3
	u.Cost = &Cost{W: 260, G: 220, S: 60}
	u = qgUnit(f, "sn_fed_vigobed", "항목", "femoto", RCapital, BCastle, 3)
	u.H = 6
	u.HP = 1800
	u.Volley = 4
	u.NeedTech = true
	qgSpell(u, qgMegaParticle())
	u.Desc = ""
	u = qgAdded(qgHero(qgAA(qgUnit(f, "sn_fed_kede78", "항목", "kede78", RHero, BCastle, 2))), "항목")
	u.Rng = 5
	u.Atk = 28
	qgSpell(u, qgBeamSaber(), qgBegibo())
	qgAdded(qgUnit(f, "sn_fed_command", "항목", "zobe_command", RLeader, BTownCenter, 0), "항목")
	qgEconomy(f, "sn_fed", "항목", "zananon", "davumo", "maruka")
}

func qgBuildNovenGuard(f *SFFaction) {
	u := qgUnit(f, "sn_nz_tupemi", "항목", "tupemi", RWorker, BTownCenter, 0)
	u.Desc = ""
	qgAdded(qgSpell(qgUnit(f, "sn_nz_repair", "항목", "tupemi_repair", RMedic, BTownCenter, 0), qgRepair()), "항목")
	u = qgUnit(f, "sn_nz_varen2", "항목", "varen", RTrooper, BBarracks, 0)
	u.HP = 165
	u = qgUnit(f, "sn_nz_zafunu", "항목", "memu", RTank, BStable, 1)
	u.HP = 310
	u.Hover = true
	qgSpell(u, qgFlash())
	u = qgAA(qgUnit(f, "sn_nz_gakunu", "항목", "gakunu", RAntiArmor, BBarracks, 2))
	u.HP = 280
	qgSpell(u, qgChainMine(), qgBazooka(), qgMineStorm(), qgDecoy())
	u = qgAA(qgUnit(f, "sn_nz_poga02", "항목", "poga02_duvanaz", RAssault, BCastle, 3))
	u.HP = 750
	u.H = 3.3
	qgSpell(u, qgNuke())
	u.NeedTech = true
	u = qgUnit(f, "sn_nz_livi", "항목", "livi", RMelee, BBarracks, 1)
	u.HP = 250
	qgSpell(u, qgHeatRod(), qgCloak("sn_livi_cloak", "항목"))
	u = qgUnit(f, "sn_nz_livi_flight", "항목", "livi_flight", RCaster, BMonastery, 2)
	u.HP = 240
	u.Fly = true
	u.Alt = 1.8
	qgSpell(u, qgBedezak(), qgFlash(), qgFeedback())
	u.Note = ""
	qgUnit(f, "sn_nz_semuli", "항목", "semuli", RAirTrans, BAirbase, 1)
	u = qgUnit(f, "sn_nz_nomavo", "항목", "nomavo", RArtillery, BSiege, 2)
	u.HP = 400
	u.Rng = 13
	u.Blast = 1.3
	u = qgUnit(f, "sn_nz_rusive", "항목", "rusive", RDetector, BAirbase, 1)
	u.H = 2.7
	qgSpell(u, qgCloak("sn_rusive_cloak", "항목"))
	u.Note = ""
	u = qgUnit(f, "sn_nz_drac", "항목", "drac", RFighter, BAirbase, 1)
	u.HP = 230
	u = qgUnit(f, "sn_nz_neueziel", "항목", "neueziel", RCapital, BAirbase, 3)
	u.H = 4.8
	u.HP = 1550
	u.Volley = 5
	u.NeedTech = true
	qgSpell(u, qgWiredArm(), qgBarrier())
	u.Note = ""
	u = qgUnit(f, "sn_nz_tetapa", "항목", "tetapa", RCapital, BCastle, 3)
	u.H = 5.3
	u.HP = 1300
	qgSpell(u, qgFleetCloak(), qgStasis(), qgRecall())
	u = qgUnit(f, "sn_nz_bupiko", "항목", "bupiko", RFighter, BAirbase, 2)
	u.HP = 300
	qgSpell(u, qgDisruption())
	u.Note = ""
	u = qgUnit(f, "sn_rebels_scout", "항목", "varen_recon", RScout, BStable, 0)
	qgAdded(u, "항목")
	u = qgAdded(qgHero(qgAA(qgUnit(f, "sn_nz_getoto", "항목", "getoto", RHero, BCastle, 3))), "항목")
	u.H = 3.2
	u.Rng = 6
	u.Atk = 30
	qgSpell(u, qgDikizu("sn_getoto_rofane", "항목"), qgPobugoField())
	qgAdded(qgUnit(f, "sn_nz_command", "항목", "varen_command", RLeader, BTownCenter, 0), "항목")
	qgEconomy(f, "sn_nz", "항목", "gallop", "luggun", "tetapa")
}

func qgBuildCouncilguard(f *SFFaction) {
	qgUnit(f, "sn_bt_varentank", "항목", "varentank", RWorker, BTownCenter, 0)
	u := qgUnit(f, "sn_bt_mobilewalker", "항목", "mobilewalker", RLightVeh, BBarracks, 0)
	u.H = 2.2
	u.HP = 150
	u.Cost = &Cost{W: 55, G: 30}
	u.Desc = ""
	u = qgUnit(f, "sn_council_scout", "항목", "ball_improved", RScout, BStable, 0)
	u.H = 2.2
	u.HP = 130
	u.Desc = ""
	qgUnit(f, "sn_bt_lakupas", "항목", "lakupas", RAirTrans, BAirbase, 1).H = 4.2
	u = qgAA(qgUnit(f, "sn_bt_mezude", "항목", "mezude", RWalker, BBarracks, 1))
	u.HP = 280
	u.Volley = 2
	qgSpell(u, qgTorpedo())
	u = qgUnit(f, "sn_bt_kazo", "항목", "kazo", RMelee, BBarracks, 1)
	u.HP = 300
	qgSpell(u, qgAmbush())
	u.Burrow = &SFBurrow{Attack: true, Cast: true, Name: "항목", Add: true}
	u = qgUnit(f, "sn_bt_memu", "항목", "memu_councilguard", RGunship, BAirbase, 1)
	u.HP = 330
	qgSpell(u, qgFlash())
	u.Note = ""
	u = qgUnit(f, "sn_bt_vevugom", "항목", "vevugom", RBomber, BAirbase, 2)
	u.HP = 360
	qgSpell(u, qgBazooka())
	u.Note = ""
	u = qgUnit(f, "sn_bt_fivo", "항목", "fivo", RMelee, BStable, 2)
	u.HP = 380
	u.Atk = 22
	qgSpell(u, qgShieldMissile())
	u.Note = ""
	u = qgUnit(f, "sn_bt_guvupop", "항목", "guvupop", RFighter, BAirbase, 1)
	u.HP = 160
	u.Spd = 2.5
	qgSpell(u, qgAfterburner())
	u.Note = ""
	u = qgUnit(f, "sn_bt_tevoze", "항목", "tevoze", RCaster, BMonastery, 2)
	u.HP = 360
	qgSpell(u, qgParasite(), qgEnsnare(), qgBeamStorm(), qgReinforcements())
	u.Note = ""
	u = qgUnit(f, "sn_bt_pobugo", "항목", "pobugo", RSuper, BCastle, 3)
	u.HP = 2100
	u.H = 4.6
	u.AA = 1
	u.NeedTech = true
	qgSpell(u, qgPobugoField(), qgBeamStorm())
	qgTransform(f, u, "sn_bt_pobugo_ma", "항목", "pobugo_ma", true, false, 8)

	u = qgUnit(f, "sn_bt_arccannon", "항목", "arccannon", RCaster, BMonastery, 2)
	u.HP = 340
	smoke, corrode, charge := qgFELOParticle(), qgNanocorrosion(), qgRecharge()
	smoke.Name = "항목"
	smoke.Orig = "세계관"
	corrode.Name = "항목"
	charge.Name = "항목"
	qgSpell(u, smoke, corrode, charge)
	u.Note = ""
	u = qgAdded(qgUnit(f, "sn_bt_virtue", "항목", "virtue", RCaster, BMonastery, 2), "항목")
	u.HP = 480
	qgSpell(u, qgFELOField(), qgFELOParticle(), qgNanocorrosion(), qgRecharge())
	u = qgAdded(qgUnit(f, "sn_bt_subu", "항목", "subu", RTrooper, BBarracks, 0), "항목")
	u.HP = 150
	u.Cost = &Cost{W: 50, G: 30}
	u = qgAdded(qgUnit(f, "sn_bt_zatudov", "항목", "zatudov", RAssault, BStable, 2), "항목")
	u.H = 3
	u.Rng = 0.6
	u.Atk = 38
	u.Spd = 1.2
	u.HP = 700
	qgSpell(u, qgMace(), qgLimiter())
	u = qgAdded(qgSpell(qgUnit(f, "sn_bt_repair", "항목", "mobilewalker_repair", RMedic, BTownCenter, 0), qgRepair()), "항목")
	u.Heal = 6
	qgAdded(qgUnit(f, "sn_bt_command", "항목", "mobilewalker_command", RLeader, BTownCenter, 0), "항목")
	qgEconomy(f, "sn_bt", "항목", "zananon_bt", "davumo_bt", "lakupas")
	for _, d := range []struct {
		key, name, model, series string
		role                     Role
		b                        BKind
		age                      int
		hero                     bool
		ab                       func() *SFAbility
	}{
		{"fuvasog", "부대", "fuvasog", "항목", RHeavyInf, BBarracks, 2, false, qgFullBurst},
		{"mobegul", "부대", "mobegul", "항목", RMelee, BBarracks, 2, false, qgScythe},
		{"kupupab", "부대", "kupupab", "항목", RAntiArmor, BStable, 2, false, qgDragonFang},
		{"kenogov", "부대", "kenogov", "항목", RFighter, BAirbase, 2, false, qgAfterburner},
		{"gakodez", "부대", "gakodez", "항목", RAssault, BCastle, 3, true, qgTwinBuster},
		{"pevuni", "부대", "pevuni", "항목", RArtillery, BSiege, 3, true, qgSatellite},
		{"rotozu", "부대", "rotozu", "항목", RSuper, BCastle, 3, true, qgMoonlight},
		{"sumo", "부대", "sumo", "항목", RWalker, BStable, 2, false, qgIFField},
		{"vufelof", "부대", "vufelof", "", RFighter, BAirbase, 3, true, qgHighMAT},
		{"justice", "부대", "justice", "", RGunship, BAirbase, 3, true, qgBeamSaber},
		{"destiny", "부대", "destiny", "", RAssault, BStable, 3, true, qgGomiba},
		{"meni", "부대", "meni", "항목", RMelee, BBarracks, 2, false, qgTransAm},
		{"fotufi", "부대", "fotufi", "항목", RSniper, BBarracks, 2, false, qgSniperShot},
		{"dizuri", "부대", "dizuri", "항목", RWalker, BStable, 2, false, qgTransAm},
		{"00raiser", "부대", "00raiser", "항목", RAssault, BCastle, 3, true, qgRaiserSword},
		{"kuvako", "부대", "kuvako", "항목", RHeavyInf, BBarracks, 2, false, qgScissors},
		{"aerial", "부대", "aerial", "항목", RWalker, BStable, 2, true, qgGUND},
		{"kugugop", "부대", "kugugop", "항목", RFighter, BAirbase, 3, true, qgOverride},
		{"nibezaz", "부대", "nibezaz", "항목", RAntiArmor, BStable, 2, false, qgBeamJavelin},
		{"unicorn", "부대", "unicorn", "항목", RAssault, BCastle, 3, true, qgVOZO},
		{"tazoru", "부대", "tazoru", "항목", RFighter, BAirbase, 3, true, qgHighMobility},
		{"laridek", "부대", "laridek", "항목", RAssault, BStable, 3, false, qgQuadDikizu},
		{"age1", "부대", "age1", "항목", RTrooper, BBarracks, 1, false, qgDODS},
		{"risapu", "부대", "risapu", "항목", RFighter, BAirbase, 3, true, qgPhoton},
		{"god", "부대", "god", "항목", RMelee, BCastle, 3, true, qgGodFinger},
	} {
		u = qgAdded(qgUnit(f, "sn_bt_"+d.key, d.name, d.model, d.role, d.b, d.age), "항목"+d.series)
		if d.hero {
			qgHero(u)
		}
		if d.role == RTrooper {
			u.HP = 210
		}
		if d.role == RMelee {
			u.HP = 350
			u.Atk = 25
		}
		if d.key == "rotozu" {
			u.H = 3.2
			u.HP = 1300
			u.Atk = 40
		}
		if d.key == "aerial" {
			u.HP = 620
		}
		if d.key == "pevuni" {
			u.HP = 650
		}
		qgSpell(u, d.ab())
		if d.key == "gakodez" {
			qgTransform(f, u, "sn_bt_gakodez_bird", "항목", "gakodez_bird", true, false, 6)
		}
		if d.key == "dizuri" {
			qgTransform(f, u, "sn_bt_dizuri_flight", "항목", "dizuri_flight", true, false, 5)
		}
	}
}

func qgEconomy(f *SFFaction, pre, faction, truck, scout, ship string) {
	qgAdded(qgUnit(f, pre+"_trader", fmt.Sprintf("%s 보급 차량", faction), truck, RTrader, BMarket, 0), "항목")

	zuziNavalSize(f, qgAdded(qgUnit(f, pre+"_fisher", fmt.Sprintf("%s 수상 작업정", faction), scout, RFisher, BDock, 0), "항목"))
	zuziNavalSize(f, qgAdded(qgUnit(f, pre+"_transport", fmt.Sprintf("%s 상륙 수송정", faction), ship+"_surface", RTransport, BDock, 1), "항목"))

	zuziNavalSize(f, qgAdded(qgAA(qgUnit(f, pre+"_naval", fmt.Sprintf("%s 수상 포격함", faction), ship+"_surface", RNaval, BDock, 2)), "항목"))
}
