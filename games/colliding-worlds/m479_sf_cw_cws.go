package main

const (
	pozaO2  = "항목"
	pozaOYR = ""
	pozaO3  = "항목"
	pozaO3U = "항목"
)

func init() {
	sfDefine(&SFFaction{Key: "cw_soviets", Name: "진영", NameEn: "Faction", Franchise: "cw", Origin: pozaO2,
		Type: "진영", Desc: "",
		Bonuses: []string{"", "항목", "항목"},
		Pal:     SFPal{Main: hexc(0x8a2a22), Sec: hexc(0x6e6a52), Acc: hexc(0xd8b040), Metal: hexc(0x8a8c88), Glow: hexc(0x70c8ff), Dark: hexc(0x2a2624)},
		ProjCol: hexc(0xffb050), Style: "cw_soviets",
		Voice: SFVoice{Lang: "en_mil", FX: 1, Pitch: 0.86},
		BldName: map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BLumber: "시설", BMining: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BStable: "시설", BSiege: "시설",
			BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설", BCastle: "시설",
			BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BWonder: "시설",
			BTech: "시설", BMonastery: "시설", BSpecA: "시설", BSpecB: "시설",
			BWall: "시설", BGate: "시설",
		},
		BldDesc: map[BKind]string{
			BTownCenter: "",
			BHouse:      "",
			BLumber:     "",
			BMining:     "",
			BMill:       "",
			BFarm:       "",
			BNursery:    "",
			BDock:       "",
			BBarracks:   "",
			BStable:     "",
			BSiege:      "",
			BAirbase:    "",
			BBlacksmith: "",
			BUniversity: "",
			BMarket:     "",
			BCastle:     "",
			BTower:      "",
			BDefInf:     "",
			BDefVeh:     "",
			BDefAir:     "",
			BWonder:     "",
			BTech:       "",
			BMonastery:  "",
			BSpecA:      "",
			BSpecB:      "",
		},
		BldReq: map[BKind]BKind{BTech: BMining, BUniversity: BTech, BBlacksmith: BStable, BSiege: BStable, BSpecA: BUniversity, BMonastery: BUniversity},
		Build:  buildZraSoviets,
	})
}

func buildZraSoviets(f *SFFaction) {
	add := func(u SFUnit) {
		if u.Note == "" {
			u.Note = ""
		}
		s := f.U(u)
		s.Abilities = append(s.Abilities, pozaAbilities(u.Key)...)
	}

	add(SFUnit{Key: "poza_worker", Name: "항목", Role: RWorker, Bld: BTownCenter, Src: "game",
		Desc: "", Note: ""})

	add(SFUnit{Key: "poza_repufuf", Name: "항목", Role: RTrooper, Bld: BBarracks, Src: pozaO2,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_dog", Name: "항목", Role: RBeast, Bld: BBarracks, H: 0.6, Pow: 0.7, Spd: 1.75, Bonus: [][2]int{{clsInf, 14}}, Src: pozaO2,
		Desc: ""})
	add(SFUnit{Key: "poza_engineer", Name: "항목", Role: RWorker, Bld: BBarracks, Pow: 0.8, Src: pozaO2,
		Desc: ""})
	add(SFUnit{Key: "poza_flak", Name: "항목", Role: RAntiAir, Bld: BBarracks, AA: 1, Src: pozaO2,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_medic", Name: "항목", Role: RMedic, Bld: BBarracks, Src: "game",
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_liposo", Name: "항목", Role: RHeavyInf, Bld: BBarracks, Age: 1, H: 1.12, Pow: 1.35, Proj: 9, ProjCol: hexc(0x80d0ff), Blast: 0.3,
		Bonus: [][2]int{{clsHeavy, 8}}, Src: pozaO2,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_kepa", Name: "항목", Role: RHeavyInf, Bld: BBarracks, Age: 1, NeedTech: true, Proj: 8, Blast: 0.9, Bonus: [][2]int{{clsBld2, 16}}, Src: pozaO2,
		Desc: ""})
	add(SFUnit{Key: "poza_terrorist", Name: "항목", Role: RSuicide, Bld: BBarracks, Src: pozaO2,
		Desc: "", Note: ""})

	add(SFUnit{Key: "poza_dasesar", Name: "항목", Role: RWorker, Bld: BBarracks, Pow: 1.1, Src: pozaO3,
		Desc: ""})
	add(SFUnit{Key: "poza_ginoze", Name: "항목", Role: RBeast, Bld: BBarracks, Age: 1, H: 1.1, Pow: 1.2, Bonus: [][2]int{{clsInf, 10}}, Src: pozaO3,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_mortar", Name: "항목", Role: RMounted, Bld: BBarracks, Age: 1, H: 1.3, Rng: 7, Proj: 8, Blast: 0.6, Bonus: [][2]int{{clsInf, 4}}, Src: pozaO3U,
		Desc: "", Note: ""})

	add(SFUnit{Key: "poza_dozasa", Name: "항목", Role: RElite, Bld: BCastle, Age: 2, Hero: true, H: 1.08, Pow: 1.8, AA: 1, Src: pozaOYR,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_lulana", Name: "항목", Role: RSniper, Bld: BCastle, Age: 2, Hero: true, H: 1.02, Pow: 2.2, Rng: 10, Src: pozaO3,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_mizeka", Name: "항목", Role: RLeader, Bld: BCastle, H: 1.05, Src: "game",
		Desc: "", Note: ""})

	add(SFUnit{Key: "poza_vampcorps", Name: "항목", Role: RCaster, Bld: BMonastery, Age: 2, Src: pozaO2,
		Desc: "",
		Note: ""})
	add(SFUnit{Key: "poza_gizatob", Name: "항목", Role: RElite, Bld: BSpecA, Age: 2, Pow: 1.4, Proj: 8, Blast: 0.9, Bonus: [][2]int{{clsBld2, 20}}, Src: pozaO2,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_mindcommando", Name: "항목", Role: RElite, Bld: BSpecA, Age: 2, Pow: 1.5, Bonus: [][2]int{{clsBld2, 12}}, Src: pozaO2,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_zulekan", Name: "항목", Role: RHeavyInf, Bld: BSpecB, Age: 3, H: 1.12, Pow: 1.6, Proj: 10, ProjCol: hexc(0x90ff40), Blast: 0.7, Bonus: [][2]int{{clsInf, 8}}, Src: pozaO2,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_maserar", Name: "항목", Role: RSuicide, Bld: BSpecB, Age: 3, H: 2.3, Pow: 2.2, Blast: 3.0, Src: pozaO2,
		Desc: "", Note: ""})

	add(SFUnit{Key: "poza_harvester", Name: "항목", Role: RHarvester, Bld: BStable, H: 2.6, Atk: 5, Rng: 4, AA: -1, Src: pozaO2,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_loru", Name: "항목", Role: RWorker, Bld: BStable, Age: 1, H: 3.4, Pow: 3, Src: pozaO2,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_neroku", Name: "항목", Role: RTank, Bld: BStable, H: 2.5, Src: pozaO2,
		Desc: ""})
	add(SFUnit{Key: "poza_tizusik", Name: "항목", Role: RMobileAA, Bld: BStable, H: 2.1, AA: 1, Src: pozaO2,
		Desc: "", Note: "",
		Tune: func(u *UnitData) { u.Garrison = 5 }})
	add(SFUnit{Key: "poza_drone", Name: "항목", Role: RBeast, Bld: BStable, Age: 1, NeedTech: true, H: 0.75, Pow: 0.6, Spd: 1.7, Bonus: [][2]int{{clsHeavy, 10}}, Src: pozaO2,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_kozoman", Name: "항목", Role: RTank, Bld: BStable, Age: 1, H: 2.4, Pow: 1.1, Proj: 9, ProjCol: hexc(0x80d0ff), Bonus: [][2]int{{clsInf, 4}}, Src: pozaO2,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_fasane", Name: "항목", Role: RWorker, Bld: BStable, Age: 1, H: 2.4, Pow: 2, Src: pozaO3,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_dovagi", Name: "항목", Role: RWalker, Bld: BStable, Age: 1, H: 2.2, Pow: 1.1, AA: 1, Src: pozaO3,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_ruronid", Name: "항목", Role: RMobileAA, Bld: BStable, Age: 1, H: 2.4, Pow: 1.1, Src: pozaO3,
		Desc: "", Note: "",
		Tune: func(u *UnitData) { u.Garrison = 5 }})

	add(SFUnit{Key: "poza_v3", Name: "항목", Role: RArtillery, Bld: BSiege, Age: 2, NeedTech: true, H: 2.7, Rng: 13, Src: pozaO2,
		Desc: ""})
	add(SFUnit{Key: "poza_hammer", Name: "항목", Role: RTank, Bld: BSiege, Age: 2, H: 2.5, Pow: 1.2, Src: pozaO3,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_nido", Name: "항목", Role: RAssault, Bld: BSiege, Age: 3, H: 3.3, AA: 1, Src: pozaO2,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_v4", Name: "항목", Role: RArtillery, Bld: BSiege, Age: 3, H: 2.8, Pow: 1.2, Rng: 14, Src: pozaO3,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_grinder", Name: "항목", Role: RAssault, Bld: BSiege, Age: 3, H: 3.1, Pow: 0.9, Rng: 0.8, Bonus: [][2]int{{clsInf, 12}, {clsHeavy, 8}}, Src: pozaO3U,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_folule", Name: "항목", Role: RBomber, Bld: BSiege, Age: 3, H: 6, Pow: 2.6, Spd: 0.75, Blast: 1.6, Src: pozaO2,
		Desc: "", Note: ""})

	add(SFUnit{Key: "poza_mig", Name: "항목", Role: RFighter, Bld: BAirbase, Age: 1, H: 2.2, AA: 2, Bonus: [][2]int{{clsAir, 8}}, Src: pozaO3,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_rerobid", Name: "항목", Role: RGunship, Bld: BAirbase, Age: 2, H: 2.7, Pow: 1.1, Src: pozaO3,
		Desc: "", Note: "",
		Tune: func(u *UnitData) { u.Garrison = 5 }})
	add(SFUnit{Key: "poza_siege", Name: "항목", Role: RGunship, Bld: BAirbase, Age: 2, NeedTech: true, H: 2.6, Pow: 1.1, Bonus: [][2]int{{clsInf, 4}}, Src: pozaOYR,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_siege_d", Name: "항목", Role: RArtillery, Bld: BAirbase, Age: 2, NeedTech: true, H: 2.6, Rng: 12, Pow: 1.1, Src: pozaOYR,
		Desc: "", Note: ""})

	add(SFUnit{Key: "poza_kobelo", Name: "항목", Role: RTransport, Bld: BDock, H: 2.8, Hover: true, Src: pozaO2,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_fisher", Name: "항목", Role: RFisher, Bld: BDock, H: 2.0, Src: "game",
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_zodatu", Name: "항목", Role: RNaval, Bld: BDock, Age: 1, H: 3.0, Bonus: [][2]int{{clsShip, 10}}, Src: pozaO2,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_scorpion", Name: "항목", Role: RNavalAA, Bld: BDock, Age: 1, H: 2.6, AA: 1, Src: pozaO2,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_stingray", Name: "항목", Role: RNavalLight, Bld: BDock, Age: 1, H: 2.0, Proj: 9, ProjCol: hexc(0x80d0ff), Src: pozaO3,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_dozusa", Name: "항목", Role: RNaval, Bld: BDock, Age: 2, H: 2.6, Rng: 0.9, Bonus: [][2]int{{clsShip, 14}}, Src: pozaO2,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_rulisi", Name: "항목", Role: RNaval, Bld: BDock, Age: 2, H: 3.2, Pow: 1.2, Bonus: [][2]int{{clsShip, 12}}, Src: pozaO3,
		Desc: "", Note: ""})
	add(SFUnit{Key: "poza_bulwark", Name: "항목", Role: RNavalHeavy, Bld: BDock, Age: 3, H: 5, Pow: 1.5, Rng: 15, Src: pozaO2,
		Desc: "", Note: ""})

	defer pozaSupers(f)
	add(SFUnit{Key: "poza_trader", Name: "항목", Role: RTrader, Bld: BMarket, H: 2.2, Src: "game",
		Desc: "", Note: ""})
}
