package main

import "math"

func init() {
	sfDefine(&SFFaction{Key: "kabilavanguard", Name: "진영", NameEn: "Faction", Franchise: "ith", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: hexc(0x6a3a58), Sec: hexc(0x7a5a3a), Acc: hexc(0xe0d4b0), Metal: hexc(0x3a2a32), Glow: hexc(0xb8e03c), Dark: hexc(0x2a1622)},
		ProjCol: hexc(0x9cff3a), Style: "ith_kabilavanguard",
		Voice:    SFVoice{Lang: "kabilavanguard", FX: 4},
		AgeNames: []string{"항목", "항목", "항목", "항목"},
		BldName: map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMill: "시설", BLumber: "시설", BMining: "시설",
			BFarm: "시설", BNursery: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설",
			BSiege: "시설", BAirbase: "시설", BDock: "시설", BBlacksmith: "시설", BUniversity: "시설",
			BMarket: "시설", BMonastery: "시설", BCastle: "시설", BTower: "시설", BDefInf: "시설",
			BDefVeh: "시설", BDefAir: "시설", BSpecA: "시설", BSpecB: "시설", BTech: "시설", BWonder: "시설",
			BWall: "시설", BGate: "시설",
		},
		BldReq: map[BKind]BKind{BTech: BBarracks},
		BldDesc: map[BKind]string{
			BTownCenter: "",
			BHouse:      "",
			BMill:       "",
			BLumber:     "",
			BMining:     "",
			BFarm:       "",
			BNursery:    "",
			BBarracks:   "",
			BArchery:    "",
			BStable:     "",
			BSiege:      "",
			BAirbase:    "",
			BDock:       "",
			BBlacksmith: "",
			BUniversity: "",
			BMarket:     "",
			BMonastery:  "",
			BCastle:     "",
			BTower:      "",
			BDefInf:     "",
			BDefVeh:     "",
			BDefAir:     "",
			BTech:       "",
			BSpecA:      "",
			BSpecB:      "",
			BWonder:     "",
		},
		Build: buildKabilavanguard,
	})
}

func buildKabilavanguard(f *SFFaction) {
	var c func(fd, g float64) *Cost
	_ = c

	publicRegisterUnit(f, 50783, "kvg_drone", "")
	publicRegisterUnit(f, 50784, "kvg_matron", "")
	publicRegisterUnit(f, 50785, "kvg_nabofez", "")
	publicRegisterUnit(f, 50786, "kvg_tomogeg", "")
	f.U(SFUnit{Key: "kvg_vegisut", Name: "항목", Role: RScout, Bld: BTownCenter, Age: 1, H: 0.9, Spd: 1.5, Src: "base",
		Tune: sczNoAtk, Desc: ""})
	publicRegisterUnit(f, 50788, "kvg_grub", "")

	publicRegisterUnit(f, 50789, "kvg_kavilastrider", "kavilastrider")
	publicRegisterUnit(f, 50790, "kvg_kavilastrider2", "kavilastrider")
	publicRegisterUnit(f, 50791, "kvg_vigaboz", "")

	publicRegisterUnit(f, 50792, "kvg_ribike", "")
	publicRegisterUnit(f, 50793, "kvg_donoze", "")

	publicRegisterUnit(f, 50794, "kvg_barbstrider", "")
	publicRegisterUnit(f, 50795, "kvg_luguri", "")

	publicRegisterUnit(f, 50796, "kvg_rumemon", "")
	publicRegisterUnit(f, 50797, "kvg_blighted_leonard", "")
	publicRegisterUnit(f, 50798, "kvg_brood_bearer", "")
	publicRegisterUnit(f, 50799, "kvg_tasizi", "")
	publicRegisterUnit(f, 50800, "kvg_armourback", "")

	publicRegisterUnit(f, 50801, "kvg_shalewing", "")
	publicRegisterUnit(f, 50802, "kvg_meranez", "")
	publicRegisterUnit(f, 50803, "kvg_dekudom", "")
	publicRegisterUnit(f, 50804, "kvg_gezafom", "")
	publicRegisterUnit(f, 50805, "kvg_lasher", "")

	publicRegisterUnit(f, 50806, "kvg_ivran", "")

	publicRegisterUnit(f, 50807, "kvg_fisher", "")
	publicRegisterUnit(f, 50808, "kvg_omega_burrower", "")
	publicRegisterUnit(f, 50809, "kvg_hauler", "")

	camp := func(u SFUnit) {
		u.Src = "campaign"
		if u.Bld == 0 {
			u.Bld = BSpecA
		}
		f.U(u)
	}
	camp(SFUnit{Key: "kvg_raptor", Name: "항목", Role: RBeast, Bld: BBarracks, H: 0.8, Pow: 0.6, Spd: 1.85, Note: "",
		Desc: ""})
	camp(SFUnit{Key: "kvg_vavosuk", Name: "항목", Role: RBeast, Bld: BBarracks, H: 0.66, Pow: 0.42, Spd: 1.8, Cost: &Cost{F: 40}, Time: 12, Note: "",
		Desc: ""})
	camp(SFUnit{Key: "kvg_splitter", Name: "항목", Role: RSuicide, Bld: BBarracks, Age: 1, NeedTech: true, H: 0.9, Pow: 0.9, Blast: 1.3, Note: "",
		Desc: ""})
	camp(SFUnit{Key: "kvg_hunter_bane", Name: "항목", Role: RSuicide, Bld: BBarracks, Age: 1, NeedTech: true, H: 0.9, Pow: 1, Spd: 1.4, Blast: 1.2, Note: "",
		Desc: ""})
	camp(SFUnit{Key: "kvg_vile_ribike", Name: "항목", Role: RHeavyInf, Bld: BArchery, Age: 1, H: 1.2, Pow: 1.4, HP: 115, Proj: 11, Note: "",
		Desc: ""})
	camp(SFUnit{Key: "kvg_dedonu_ribike", Name: "항목", Role: RHeavyInf, Bld: BArchery, Age: 1, H: 1.2, Pow: 1.35, HP: 115, Proj: 11, Note: "",
		Desc: ""})
	camp(SFUnit{Key: "kvg_impaler", Name: "항목", Role: RAntiArmor, Bld: BStable, Age: 2, H: 1.7, Pow: 1.6, HP: 140, Rng: 7, Proj: 7, Note: "",
		Desc: ""})
	camp(SFUnit{Key: "kvg_carrion_host", Name: "항목", Role: RArtillery, Bld: BMonastery, Age: 2, H: 1.6, Pow: 0.95, Rng: 9, Proj: 11, Note: "",
		Desc: ""})
	camp(SFUnit{Key: "kvg_creeper_bearer", Name: "항목", Role: RArtillery, Bld: BMonastery, Age: 2, H: 1.6, Pow: 0.95, Rng: 9, Proj: 11, Note: "",
		Desc: ""})
	camp(SFUnit{Key: "kvg_noxious_boferi", Name: "항목", Role: RBeast, Bld: BSiege, Age: 3, H: 3.0, Pow: 4.2, Blast: 0.9, Note: "",
		Desc: ""})
	camp(SFUnit{Key: "kvg_kubogem", Name: "항목", Role: RBeast, Bld: BSiege, Age: 3, H: 3.1, Pow: 4.5, Blast: 0.8, Note: "",
		Desc: ""})
	camp(SFUnit{Key: "kvg_aberration", Name: "항목", Role: RMelee, Bld: BArchery, Age: 2, H: 2.2, Pow: 2.6, HP: 280, Note: "",
		Desc: ""})
	camp(SFUnit{Key: "kvg_hunter_killer", Name: "항목", Role: RElite, Bld: BStable, Age: 2, H: 1.85, Pow: 1.2, AA: 1, Proj: 7, ProjCol: hexc(0xd8d0b0), Note: "",
		Desc: ""})
	camp(SFUnit{Key: "kvg_migonuv", Name: "항목", Role: RBeast, Bld: BSiege, Age: 3, H: 3.6, Pow: 5.5, HP: 850, Blast: 1.0, Note: "",
		Desc: ""})
	camp(SFUnit{Key: "kvg_ivran_primal", Name: "항목", Role: RHero, Bld: BCastle, Age: 2, H: 1.3, AA: 1, Pow: 1.2, Hero: true, Note: "",
		Desc: ""})
	camp(SFUnit{Key: "kvg_zesa", Name: "항목", Role: RHero, Bld: BCastle, Age: 2, H: 1.25, AA: 1, Hero: true, Note: "",
		Desc: ""})
	camp(SFUnit{Key: "kvg_leviathan", Name: "항목", Role: RCapital, Bld: BSpecB, Age: 3, H: 8, Pow: 2.2, AA: 1, Note: "",
		Desc: ""})

	coop := func(cmd string, u SFUnit) {
		u.Src = "coop"
		switch u.Bld {
		case sczHatch:
			u.Bld = BTownCenter
		case 0:
			u.Bld = BSpecA
		}
		u.Note = "항목" + cmd + ". " + u.Note
		f.U(u)
	}

	coop("항목", SFUnit{Key: "kvg_vomaze", Name: "항목", Role: RHero, Age: 2, H: 2.2, Pow: 1.4, AA: 1, Rng: 4, Hero: true,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_plaguehost", Name: "항목", Role: RFighter, Bld: BAirbase, Age: 2, H: 1.0, Pow: 0.6, AA: 2, Rng: 0.5, Spd: 2.6, Note: "",
		Bonus: [][2]int{{clsAir, 12}}, Desc: ""})
	coop("항목", SFUnit{Key: "kvg_corrupted_abom", Name: "항목", Role: RMelee, Age: 3, H: 2.7, Pow: 3.4, Note: "",
		Desc: ""})

	coop("항목", SFUnit{Key: "kvg_swarm_matron", Name: "항목", Role: RMedic, Bld: sczHatch, Age: 1, H: 2.0, HP: 200, Atk: 7, Rng: 5, AA: 1, Heal: 7, Note: "",
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_bombardwing", Name: "항목", Role: RBomber, Bld: BAirbase, Age: 3, H: 2.4, Pow: 1.1, Rng: 8, Proj: 8, Note: "",
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_seduvag", Name: "항목", Role: RFighter, Bld: BAirbase, Age: 3, H: 2.3, Pow: 1.3, AA: 2, Rng: 6, Proj: 11, ProjCol: hexc(0xa0ff40), Note: "",
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_samulom", Name: "항목", Role: RBeast, Bld: BSpecB, Age: 3, H: 4.0, Pow: 6, Blast: 1.0, Note: "",
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_toxic_nest", Name: "항목", Role: RSuicide, Age: 1, H: 0.7, Pow: 1.2, Spd: 0.12, Blast: 1.4, Note: "",
		Desc: ""})

	coop("항목", SFUnit{Key: "kvg_inf_civilian", Name: "항목", Role: RMelee, Age: 0, H: 1.0, Pow: 0.55, Spd: 1.2, Cost: &Cost{F: 25}, Note: "",
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_inf_trooper", Name: "항목", Role: RTrooper, Age: 1, H: 1.0, Pow: 0.9,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_inf_lineman", Name: "항목", Role: RTrooper, Age: 1, H: 1.05, Pow: 1.2, AA: 1,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_volatile", Name: "항목", Role: RSuicide, Age: 1, H: 1.0, Pow: 0.8, Note: "",
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_inf_kilubun", Name: "항목", Role: RTank, Age: 2, H: 1.6, Pow: 0.9, AA: 1, Hover: true,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_inf_siege", Name: "항목", Role: RArtillery, Age: 2, H: 1.7, Pow: 1,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_inf_dufope", Name: "항목", Role: RGunship, Bld: BSpecB, Age: 2, H: 1.7, Pow: 1, Proj: 7,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_inf_semomot", Name: "항목", Role: RFighter, Bld: BSpecB, Age: 3, H: 1.8, Pow: 1.2, AA: 2, Proj: 7,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_clutch_mother", Name: "항목", Role: RGunship, Bld: BSpecB, Age: 2, H: 2.2, Pow: 1, AA: 1, Proj: 11, Note: "",
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_malopup", Name: "항목", Role: RSuper, Bld: BSpecB, Age: 3, H: 5.0, Pow: 0.9, AA: 1, Rng: 1,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_firozan", Name: "항목", Role: RCapital, Bld: BSpecB, Age: 3, H: 5.0, Pow: 1.3,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_guveno", Name: "항목", Role: RHero, Age: 2, H: 1.1, Pow: 1.1, AA: 1, Hero: true, Note: "",
		Desc: ""})

	coop("항목", SFUnit{Key: "kvg_primal_fise", Name: "항목", Role: RBeast, Age: 1, H: 0.85, Pow: 0.6, Spd: 1.8,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_rokubog", Name: "항목", Role: RMounted, Age: 2, H: 1.3, Pow: 0.9, Proj: 11,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_primal_ribike", Name: "항목", Role: RHeavyInf, Age: 1, H: 1.25, Pow: 1.35, HP: 115, Proj: 11,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_igniter", Name: "항목", Role: RHeavyInf, Age: 2, H: 1.6, Pow: 1.6, Rng: 3, Proj: 10, ProjCol: hexc(0xff8a20),
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_primal_bombardwing", Name: "항목", Role: RArtillery, Age: 2, H: 1.7, Pow: 1, Proj: 8,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_primal_mafedo", Name: "항목", Role: RTrooper, Age: 1, H: 1.7, Pow: 1.4, AA: 1, Proj: 7,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_primal_buta", Name: "항목", Role: RFighter, Bld: BSpecB, Age: 2, H: 1.5, Pow: 1.1, Proj: 11,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_primal_host", Name: "항목", Role: RArtillery, Age: 2, H: 1.7, Pow: 1, Rng: 9, Proj: 11, Note: "",
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_creeper_host2", Name: "항목", Role: RArtillery, Age: 3, H: 1.8, Pow: 1.3, Rng: 9, Proj: 11, Note: "",
		Bonus: [][2]int{{clsBld2, 20}}, Desc: ""})
	coop("항목", SFUnit{Key: "kvg_primal_boferi", Name: "항목", Role: RBeast, Age: 3, H: 3.0, Pow: 4,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_timomik", Name: "항목", Role: RAssault, Age: 3, H: 3.4, Pow: 1, AA: 1, Rng: 5, Proj: 7,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_primal_sune", Name: "항목", Role: RArtillery, Age: 2, H: 2.3, Pow: 1, AA: 1, Spd: 0.3, Rng: 8, Proj: 7,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_vuluve", Name: "항목", Role: RHero, Age: 2, H: 2.0, Pow: 1.4, Hero: true,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_likoge", Name: "항목", Role: RHero, Age: 3, H: 2.6, Pow: 1.6, Hero: true, Note: "",
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_limozu", Name: "항목", Role: RHero, Age: 3, H: 2.4, Pow: 1.5, Hero: true, Rng: 6, Note: "",
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_lobila", Name: "항목", Role: RHero, Age: 3, H: 3.2, Pow: 2, Hero: true, Note: "",
		Desc: ""})

	coop("항목", SFUnit{Key: "kvg_mecha_drone", Name: "항목", Role: RWorker, Age: 0, H: 1.0, Pow: 1.1, Hover: true, Note: "",
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_mecha_fise", Name: "항목", Role: RBeast, Age: 1, H: 0.75, Pow: 0.6, Spd: 1.8,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_mecha_bane", Name: "항목", Role: RSuicide, Age: 1, H: 0.85, Pow: 0.9,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_mecha_mafedo", Name: "항목", Role: RTrooper, Age: 2, H: 1.7, Pow: 1.5, AA: 1, Hover: true, Proj: 7, ProjCol: hexc(0x60d0ff),
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_mecha_luguri", Name: "항목", Role: RHeavyInf, Age: 2, H: 1.6, Pow: 1.9, HP: 140, Rng: 8, Blast: 0.6, Proj: 7,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_mecha_rumemon", Name: "항목", Role: RCaster, Age: 2, H: 1.5,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_mecha_boferi", Name: "항목", Role: RBeast, Age: 3, H: 3.0, Pow: 4, Blast: 0.8,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_mecha_tomogeg", Name: "항목", Role: RDetector, Bld: BSpecB, Age: 1, H: 2.0,
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_mecha_meranez", Name: "항목", Role: RFighter, Bld: BSpecB, Age: 2, H: 1.7, Pow: 1.3, AA: 2, Rng: 6, Proj: 11, ProjCol: hexc(0x60d0ff),
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_mecha_lamabi", Name: "항목", Role: RCapital, Bld: BSpecB, Age: 3, H: 3.6, Pow: 1.1, ProjCol: hexc(0x60d0ff),
		Desc: ""})
	coop("항목", SFUnit{Key: "kvg_kese", Name: "항목", Role: RMedic, Age: 2, H: 1.0, Heal: 6, Note: "",
		Desc: ""})

	sczPass4(f)
	sczBosses(f)
	scKabilavanguardSupers(f)

	for _, u := range f.Units {
		u := u
		prev := u.Tune
		beast := u.Role == RBeast
		u.Tune = func(d *UnitData) {
			if prev != nil {
				prev(d)
			}
			d.Time = math.Max(5, math.Round(d.Time*0.85))
			if beast {
				d.Spd *= 1.1
			}
		}
	}
}

func sczNoAtk(u *UnitData) { u.Atk, u.Attacks = 0, nil }
