package main

import "math"

func init() {
	sfDefine(&SFFaction{Key: "irkein", Name: "진영", NameEn: "Faction", Franchise: "ith", Origin: "세계관",
		ScoutKey: "irk_bavuvo",
		Type:     "진영", Desc: "",
		Bonuses: []string{"", "항목", ""},
		Pal:     SFPal{Main: hexc(0xd8b050), Sec: hexc(0x23366a), Acc: hexc(0xf2ead2), Metal: hexc(0xb8903c), Glow: hexc(0x48d8ff), Dark: hexc(0x182038)},
		ProjCol: hexc(0x50c8ff), Voice: SFVoice{Lang: "zuziro", FX: 5}, Style: "ith_irkein",
		AgeNames: []string{"항목", "항목", "항목", "항목"},
		BldName: map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BArchery: "시설",
			BStable: "시설", BSiege: "시설", BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설",
			BMonastery: "시설", BCastle: "시설", BMarket: "시설", BTower: "시설",
			BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BSpecA: "시설", BSpecB: "시설", BTech: "시설",
			BWonder: "시설", BWall: "시설", BGate: "시설",
		},
		BldReq: map[BKind]BKind{BTech: BBarracks, BArchery: BTech, BMonastery: BTech},
		BldDesc: map[BKind]string{
			BTownCenter: "",
			BHouse:      "",
			BMining:     "",
			BLumber:     "",
			BMill:       "",
			BFarm:       "",
			BBarracks:   "",
			BArchery:    "",
			BStable:     "",
			BSiege:      "",
			BAirbase:    "",
			BBlacksmith: "",
			BUniversity: "",
			BMonastery:  "",
			BCastle:     "",
			BMarket:     "",
			BTower:      "",
			BDefInf:     "",
			BDefVeh:     "",
			BDefAir:     "",
			BTech:       "",
			BSpecA:      "",
			BSpecB:      "",
			BWonder:     "",
		},
		Build: buildIrkein,
	})
}

func buildIrkein(f *SFFaction) {

	publicRegisterUnit(f, 50590, "irk_drudge", "")
	publicRegisterUnit(f, 50591, "irk_bavuvo", "")
	publicRegisterUnit(f, 50592, "irk_ruvobe", "")
	publicRegisterUnit(f, 50593, "irk_warder", "")
	publicRegisterUnit(f, 50594, "irk_bapabi", "")
	publicRegisterUnit(f, 50595, "irk_bazaler", "")
	publicRegisterUnit(f, 50596, "irk_sage_warden", "")
	publicRegisterUnit(f, 50597, "irk_shade_warden", "")
	publicRegisterUnit(f, 50598, "irk_bavoru", "")
	publicRegisterUnit(f, 50599, "irk_watcher", "")
	publicRegisterUnit(f, 50600, "irk_phase_relay", "")
	publicRegisterUnit(f, 50601, "irk_undying", "")
	publicRegisterUnit(f, 50602, "irk_shatterer", "")
	publicRegisterUnit(f, 50603, "irk_labudur", "")
	publicRegisterUnit(f, 50604, "irk_flamebird", "")
	publicRegisterUnit(f, 50605, "irk_seer", "")
	publicRegisterUnit(f, 50606, "irk_null_lance", "")
	publicRegisterUnit(f, 50607, "irk_interceptor", "")
	publicRegisterUnit(f, 50608, "irk_squall", "")
	publicRegisterUnit(f, 50609, "irk_carrier", "")
	publicRegisterUnit(f, 50610, "irk_semavir", "")
	publicRegisterUnit(f, 50611, "irk_torain", "")

	publicRegisterUnit(f, 50612, "irk_fisher", "")
	publicRegisterUnit(f, 50613, "irk_ark", "")
	publicRegisterUnit(f, 50614, "irk_trader", "")
	f.U(SFUnit{Key: "irk_trade_ark", Name: "항목", Role: RTrader, Bld: BDock, H: 2.0, Src: "base",
		Note: "", Desc: ""})
	scpCampaign(f)
	scpCoop(f)
	scpMerakovExtra(f)
	scIrkeinSupers(f)
	scpHybrids(f)

	for _, su := range f.Units {
		su := su
		old := su.Tune
		su.Tune = func(u *UnitData) {
			if su.Role == RCapital {
				u.HP = math.Round(u.HP * 1.1)
			}
			if su.Role == RWorker && su.Key == "irk_drudge" {
				u.Time = math.Round(u.Time * 0.85)
			}
			if old != nil {
				old(u)
			}
		}
	}
}

func scpCampaign(f *SFFaction) {
	c := func(u SFUnit) {

		if u.Bld == 0 {
			u.Bld = BSpecA
			if u.Age == 0 {
				u.Age = 2
			}
		}
		if u.Src == "" {
			u.Src = "campaign"
		}
		f.U(u)
	}
	c(SFUnit{Key: "irk_centurion", Name: "항목", Role: RMelee, Bld: BBarracks, Pow: 1.35, Blast: 0.5, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_sentinel", Name: "항목", Role: RMelee, Bld: BBarracks, Pow: 1.3, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_dibabov", Name: "항목", Role: RMelee, Bld: BBarracks, Pow: 0.75, HP: 40, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_energizer", Name: "항목", Role: RMedic, Bld: BBarracks, Age: 1, H: 1.0, Hover: true, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_veneri", Name: "항목", Role: RTrooper, Bld: BBarracks, Age: 1, Pow: 0.75, AA: 1, H: 1.0, Hover: true, Proj: 9, ProjCol: hexc(0xff4030), Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_difavu", Name: "항목", Role: RWalker, Bld: BBarracks, Age: 1, AA: 1, H: 1.5, Pow: 1.25, Proj: 11, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_instigator", Name: "항목", Role: RWalker, Bld: BBarracks, Age: 1, AA: 1, H: 1.25, Spd: 1.2, Proj: 11, ProjCol: hexc(0xffa040), Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_slayer", Name: "항목", Role: RWalker, Bld: BBarracks, Age: 1, AA: 1, H: 1.25, Pow: 1.15, Proj: 11, ProjCol: hexc(0xff4030), Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_ludivek", Name: "항목", Role: RCaster, Bld: BMonastery, Age: 2, Pow: 1.2, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_venupud", Name: "항목", Role: RHeavyInf, Bld: BMonastery, Age: 2, Pow: 1.4, Blast: 1.0, Proj: 9, ProjCol: hexc(0xff4030), Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_vindicator", Name: "항목", Role: RDuelist, Bld: BArchery, Age: 2, Pow: 1.3, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_blood_hunter", Name: "항목", Role: RDuelist, Bld: BArchery, Age: 2, Pow: 1.35, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_shade_luminar", Name: "항목", Role: RCaster, Bld: BArchery, Age: 3, Pow: 2.2, HP: 200, H: 2.0, Hover: true, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_annihilator", Name: "항목", Role: RTank, Bld: BSiege, Age: 2, H: 1.5, Pow: 1.15, Proj: 11, ProjCol: hexc(0x60ff90), Bonus: [][2]int{{clsHeavy, 12}}, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_vanguard", Name: "항목", Role: RTank, Bld: BSiege, Age: 2, H: 1.6, Pow: 1.1, Blast: 0.7, Proj: 7, ProjCol: hexc(0xff4030), Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_pefele", Name: "항목", Role: RArtillery, Bld: BStable, Age: 2, H: 1.4, Pow: 1.2, Spd: 0.5, Proj: 8, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_dedonul", Name: "항목", Role: RAssault, Bld: BStable, Age: 3, AA: 1, H: 3.2, Pow: 0.8, Rng: 9, Proj: 11, ProjCol: hexc(0xff4030), Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_corsair", Name: "항목", Role: RFighter, Bld: BAirbase, Age: 2, AA: 2, H: 1.25, Blast: 0.4, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_shimmer", Name: "항목", Role: RFighter, Bld: BAirbase, Age: 2, AA: 1, H: 1.4, Spd: 2.5, ProjCol: hexc(0xffa040), Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_destroyer", Name: "항목", Role: RGunship, Bld: BAirbase, Age: 2, AA: 1, H: 1.8, Pow: 1.25, Proj: 9, ProjCol: hexc(0xff3030), Bonus: [][2]int{{clsHeavy, 8}}, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_scout", Name: "항목", Role: RFighter, Bld: BAirbase, Age: 2, AA: 1, H: 1.4, Pow: 1.2, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_tarulu", Name: "항목", Role: RGunship, Bld: BAirbase, Age: 3, AA: 1, H: 2.0, Pow: 1.3, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_nigufut_squall", Name: "항목", Role: RCapital, Bld: BAirbase, Age: 3, H: 3.0, Pow: 0.85, Rng: 10, Proj: 11, ProjCol: hexc(0xffa040), Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_merakov", Name: "항목", Role: RHero, Age: 2, Hero: true, H: 1.05, Pow: 1.2, AA: 1, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_masede_difavu", Name: "항목", Role: RHero, Hero: true, H: 1.55, Pow: 1.1, Rng: 6, Proj: 11, AA: 1, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_velisar", Name: "항목", Role: RHero, Hero: true, Pow: 1.15, Rng: 5, Proj: 9, AA: 1, Note: "",
		Desc: ""})
}

func scpCoop(f *SFFaction) {
	c := func(u SFUnit) {

		if u.Bld == 0 {
			u.Bld = BSpecA
			if u.Age == 0 {
				u.Age = 2
			}
		}
		u.Src = "coop"
		f.U(u)
	}
	c(SFUnit{Key: "irk_shadow_guard", Name: "항목", Role: RDuelist, Pow: 1.5, H: 1.15, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_deneka", Name: "항목", Role: RHero, Hero: true, H: 1.25, Pow: 1.3, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_tafidar_semavir", Name: "항목", Role: RCapital, Bld: BCastle, Age: 3, Hero: true, H: 4.5, Pow: 1.8, ProjCol: hexc(0xff4030), Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_legionnaire", Name: "항목", Role: RMelee, Bld: BBarracks, Age: 1, Pow: 1.45, H: 1.15, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_giluboz", Name: "항목", Role: RMedic, Bld: BBarracks, Age: 1, H: 1.2, Hover: true, Pow: 1.3, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_masede_praetor", Name: "항목", Role: RHero, Hero: true, H: 1.5, Pow: 1.4, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_masede_scout", Name: "항목", Role: RFighter, Hero: true, AA: 1, H: 1.5, Pow: 2.2, ProjCol: hexc(0xffa040), Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_masede_tarulu", Name: "항목", Role: RGunship, Hero: true, Age: 3, AA: 1, H: 2.0, Pow: 2.0, ProjCol: hexc(0xffa040), Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_dinaka", Name: "항목", Role: RTrooper, Bld: BBarracks, Age: 1, Hero: true, Pow: 2.0, Proj: 11, ProjCol: hexc(0xffa040), Bonus: [][2]int{{clsInf, 8}}, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_zavasef", Name: "항목", Role: RMelee, Bld: BBarracks, Age: 1, Hero: true, H: 1.2, Pow: 2.3, Blast: 0.6, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_mojo", Name: "항목", Role: RFighter, Bld: BAirbase, Age: 2, Hero: true, AA: 1, H: 1.45, Pow: 2.0, ProjCol: hexc(0xffa040), Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_sanemev", Name: "항목", Role: RCapital, Bld: BAirbase, Hero: true, Age: 3, H: 3.5, Pow: 1.4, ProjCol: hexc(0xffa040), Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_nugeges", Name: "항목", Role: RTank, Bld: BSiege, Age: 2, Hero: true, H: 1.55, Pow: 2.0, Proj: 11, ProjCol: hexc(0xffa040), Bonus: [][2]int{{clsHeavy, 16}}, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_pugazif", Name: "항목", Role: RAssault, Bld: BStable, Hero: true, Age: 3, H: 5.0, Pow: 1.3, Rng: 7, Blast: 0.9, Proj: 9, ProjCol: hexc(0xffa040), Bonus: [][2]int{{clsInf, 12}}, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_null_warden", Name: "항목", Role: RDuelist, Pow: 1.4, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_enforcer", Name: "항목", Role: RElite, AA: 1, Pow: 1.1, Proj: 9, ProjCol: hexc(0x60ff90), Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_nepeve", Name: "항목", Role: RMelee, Hero: true, Pow: 2.4, H: 1.1, Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_bideki", Name: "항목", Role: RGunship, Hero: true, Age: 3, AA: 1, H: 1.9, Pow: 2.2, Proj: 9, ProjCol: hexc(0x60ff90), Note: "",
		Desc: ""})
	c(SFUnit{Key: "irk_vulope", Name: "항목", Role: RElite, Hero: true, Age: 3, AA: 1, H: 2.0, Pow: 2.4, Rng: 3, Blast: 0.6, Proj: 9, ProjCol: hexc(0x60ff90), Hover: true, Note: "",
		Desc: ""})
}
