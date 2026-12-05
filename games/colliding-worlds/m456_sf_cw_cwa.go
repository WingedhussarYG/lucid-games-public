package main

const (
	sofiZRA2 = "항목"
	sofiYR   = ""
	sofiZRA3 = "항목"
	sofiUp   = "항목"
)

func init() {

	sfDefine(&SFFaction{Key: "cw_allies", Name: "진영", NameEn: "Faction", Franchise: "cw", Origin: sofiZRA2,
		Type:    "진영",
		Desc:    "",
		Bonuses: []string{"항목", "항목", "항목"},
		Pal:     SFPal{Main: hexc(0x9ea6ae), Sec: hexc(0x5a6878), Acc: hexc(0x2f5fae), Metal: hexc(0xa8b0b8), Glow: hexc(0x80d8ff), Dark: hexc(0x2a3038)},
		ProjCol: hexc(0xffd070), Style: "cw_allies",
		Voice: SFVoice{Lang: "en_allies", FX: 1},
		BldName: map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BArchery: "시설",
			BStable: "시설", BSiege: "시설", BAirbase: "시설", BBlacksmith: "시설", BTech: "시설",
			BUniversity: "시설", BMarket: "시설", BCastle: "시설", BTower: "시설",
			BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BWonder: "시설",
			BSpecA: "시설", BSpecB: "시설", BWall: "시설", BGate: "시설",
		},
		BldDesc: map[BKind]string{
			BTownCenter: "",
			BHouse:      "",
			BMining:     "",
			BLumber:     "",
			BMill:       "",
			BFarm:       "",
			BNursery:    "",
			BDock:       "",
			BBarracks:   "",
			BArchery:    "",
			BStable:     "",
			BSiege:      "",
			BAirbase:    "",
			BBlacksmith: "",
			BTech:       "",
			BUniversity: "",
			BMarket:     "",
			BCastle:     "",
			BTower:      "",
			BDefInf:     "",
			BDefVeh:     "",
			BDefAir:     "",
			BWonder:     "",
			BSpecA:      "",
			BSpecB:      "",
		},
		BldReq: map[BKind]BKind{BTech: BAirbase, BSpecA: BTech, BSpecB: BTech, BArchery: BBarracks},
		BldTune: map[BKind]func(d *BuildingData){
			BTower: func(d *BuildingData) { d.Atk, d.Attacks, d.Rng = 0, nil, 0 },
			BDefVeh: func(d *BuildingData) {
				d.Attacks = append(d.Attacks, [2]int{clsInf, 8})
			},
			BCastle: func(d *BuildingData) { d.Rng += 3; d.LOS += 3 },
		},
		Build: buildZRAAllies,
	})
}

func buildZRAAllies(f *SFFaction) {
	camp := "campaign"
	exp := "expansion"
	U := func(u SFUnit) *SFUnit { return f.U(u) }

	U(SFUnit{Key: "sofi_crew", Name: "항목", Role: RWorker, Bld: BTownCenter, Src: "mod",
		Desc: "", Note: ""})
	U(SFUnit{Key: "sofi_engineer", Name: "항목", Role: RWorker, Bld: BBarracks, Pow: 1.2,
		Desc: "", Note: sofiZRA2 + ""})
	U(SFUnit{Key: "sofi_medic", Name: "항목", Role: RMedic, Bld: BBarracks, H: 1, Src: "mod",
		Desc: "", Note: ""})
	U(SFUnit{Key: "sofi_loru", Name: "항목", Role: RWorker, Bld: BStable, Age: 1, H: 3.4, Pow: 3,
		Desc: "", Note: sofiZRA2})
	U(SFUnit{Key: "sofi_miner", Name: "항목", Role: RHarvester, Bld: BStable, H: 2.6,
		Desc: "", Note: sofiZRA2 + ""})
	U(SFUnit{Key: "sofi_trader", Name: "항목", Role: RTrader, Bld: BMarket, H: 1.6, Hover: true, Src: "mod",
		Desc: "", Note: ""})

	U(SFUnit{Key: "sofi_gi", Name: "항목", Role: RTrooper, Bld: BBarracks,
		Desc: "", Note: sofiZRA2})
	U(SFUnit{Key: "sofi_dog", Name: "항목", Role: RBeast, Bld: BBarracks, H: 0.6, Pow: 0.7, Spd: 1.6, Bonus: [][2]int{{clsInf, 14}},
		Desc: "", Note: sofiZRA2 + ""})
	U(SFUnit{Key: "sofi_sudaza", Name: "항목", Role: RAntiArmor, Bld: BBarracks, Age: 1, AA: 1, Src: exp,
		Desc: "", Note: sofiYR})
	U(SFUnit{Key: "sofi_rozevir", Name: "항목", Role: RGunship, Bld: BBarracks, Age: 1, H: 1, Size: 1, Alt: 1.2, AA: 1, Pow: 0.55, Proj: 6,
		Desc: "", Note: sofiZRA2})
	U(SFUnit{Key: "sofi_spy", Name: "항목", Role: RScout, Bld: BBarracks, Age: 1, H: 1, Tune: sofiNoAttack,
		Desc: "", Note: sofiZRA2})
	U(SFUnit{Key: "sofi_sniper", Name: "항목", Role: RSniper, Bld: BBarracks, Age: 1, Pow: 1.2,
		Desc: "", Note: sofiZRA2 + "항목"})
	U(SFUnit{Key: "sofi_dapina", Name: "항목", Role: RElite, Bld: BBarracks, Age: 2, NeedTech: true, Proj: 9, ProjCol: hexc(0x70c8ff),
		Desc: "", Note: sofiZRA2})

	U(SFUnit{Key: "sofi_gesupo", Name: "항목", Role: RHero, Bld: BCastle, Age: 2, Hero: true, Rng: 4, Proj: 6,
		Desc: "", Note: sofiZRA2 + ""})
	U(SFUnit{Key: "sofi_frogman", Name: "항목", Role: RElite, Bld: BCastle, Age: 2, Src: camp,
		Desc: "", Note: sofiZRA2 + ""})
	U(SFUnit{Key: "sofi_samuto", Name: "항목", Role: RLeader, Bld: BCastle, H: 1.02, Src: "mod",
		Desc: "", Note: ""})
	U(SFUnit{Key: "sofi_ccommando", Name: "항목", Role: RElite, Bld: BSpecA, Age: 3, Pow: 1.4, Src: camp,
		Desc: "", Note: sofiZRA2 + ""})

	U(SFUnit{Key: "sofi_tisavav", Name: "항목", Role: RTrooper, Bld: BArchery, Age: 1, Pow: 1.15, Rng: 3.5, Bonus: [][2]int{{clsInf, 4}},
		Desc: "", Note: sofiZRA3})
	U(SFUnit{Key: "sofi_javelin", Name: "항목", Role: RAntiArmor, Bld: BArchery, Age: 1, AA: 1,
		Desc: "", Note: sofiZRA3})
	U(SFUnit{Key: "sofi_mezogi", Name: "항목", Role: RElite, Bld: BSpecB, Age: 3, AA: 1, Proj: 9, ProjCol: hexc(0xb0f0ff), Src: exp,
		Desc: "", Note: sofiUp + ""})

	U(SFUnit{Key: "sofi_bruin", Name: "항목", Role: RTank, Bld: BStable, Age: 1, H: 2.2, Pow: 0.9,
		Desc: "", Note: sofiZRA2})
	U(SFUnit{Key: "sofi_vufa", Name: "항목", Role: RMobileAA, Bld: BStable, Age: 1, H: 2.2, AA: 1,
		Desc: "", Note: sofiZRA2 + ""})
	U(SFUnit{Key: "sofi_shimmer", Name: "항목", Role: RTank, Bld: BStable, Age: 2, H: 2.3, Pow: 1.05, Proj: 9, ProjCol: hexc(0xc8ffb0),
		Desc: "", Note: sofiZRA2})
	U(SFUnit{Key: "sofi_td", Name: "항목", Role: RTank, Bld: BStable, Age: 2, H: 2.4, Pow: 1.05, Bonus: [][2]int{{clsHeavy, 14}},
		Desc: "", Note: sofiZRA2 + "항목"})
	U(SFUnit{Key: "sofi_robot", Name: "항목", Role: RLightVeh, Bld: BStable, Age: 2, H: 2.0, Hover: true, Pow: 1.2, Src: exp,
		Desc: "", Note: sofiYR})
	U(SFUnit{Key: "sofi_beamtank", Name: "항목", Role: RTank, Bld: BStable, Age: 2, H: 2.4, NeedTech: true, Rng: 8, Blast: 0.9, Proj: 9, ProjCol: hexc(0x9ae4ff),
		Desc: "", Note: sofiZRA2})
	U(SFUnit{Key: "sofi_fortress", Name: "항목", Role: RAssault, Bld: BStable, Age: 3, H: 3.6, NeedTech: true, Src: exp,
		Desc: "", Note: sofiYR})

	U(SFUnit{Key: "sofi_great_suit", Name: "항목", Role: RLightVeh, Bld: BSiege, Age: 2, H: 2.4, Hover: true, AA: 0,
		Desc: "", Note: sofiZRA3})
	U(SFUnit{Key: "sofi_vozake", Name: "항목", Role: RTank, Bld: BSiege, Age: 2, H: 2.5,
		Desc: "", Note: sofiZRA3})
	U(SFUnit{Key: "sofi_teforu", Name: "항목", Role: RArtillery, Bld: BSiege, Age: 3, H: 2.6, Proj: 9, ProjCol: hexc(0x9ae4ff),
		Desc: "", Note: sofiZRA3})
	U(SFUnit{Key: "sofi_pafuguz", Name: "항목", Role: RArtillery, Bld: BSiege, Age: 3, H: 2.7, Pow: 1.1, Src: exp,
		Desc: "", Note: sofiUp})
	U(SFUnit{Key: "sofi_sovizog", Name: "항목", Role: RSuper, Bld: BSiege, Age: 3, H: 4.0, NeedTech: true, Hero: true, Pow: 0.75, Proj: 9, ProjCol: hexc(0x9ae4ff), Src: exp,
		Desc: "", Note: sofiUp + ""})

	U(SFUnit{Key: "sofi_strikejet", Name: "항목", Role: RBomber, Bld: BAirbase, Age: 1, H: 2.0, Proj: 7,
		Desc: "", Note: sofiZRA2})
	U(SFUnit{Key: "sofi_rizapof", Name: "항목", Role: RBomber, Bld: BAirbase, Age: 2, H: 2.2, Pow: 1.3, Proj: 7,
		Desc: "", Note: sofiZRA2 + "항목"})
	U(SFUnit{Key: "sofi_budusas", Name: "항목", Role: RAirTrans, Bld: BAirbase, Age: 1, H: 2.6,
		Desc: "", Note: sofiZRA2})
	U(SFUnit{Key: "sofi_bekisaz", Name: "항목", Role: RBomber, Bld: BAirbase, Age: 1, H: 2.0, Pow: 0.9,
		Desc: "", Note: sofiZRA3})
	U(SFUnit{Key: "sofi_sunjet", Name: "항목", Role: RFighter, Bld: BAirbase, Age: 1, H: 2.0, AA: 2,
		Desc: "", Note: sofiZRA3})
	U(SFUnit{Key: "sofi_fefevos", Name: "항목", Role: RGunship, Bld: BAirbase, Age: 2, H: 2.2, Pow: 0.8, Proj: 9, ProjCol: hexc(0xb0f0ff),
		Desc: "", Note: sofiZRA3})
	U(SFUnit{Key: "sofi_century", Name: "항목", Role: RBomber, Bld: BAirbase, Age: 3, H: 3.4, Pow: 1.6, Blast: 1.3,
		Desc: "", Note: sofiZRA3})
	U(SFUnit{Key: "sofi_koragon", Name: "항목", Role: RCapital, Bld: BAirbase, Age: 3, H: 4.6, NeedTech: true, AA: 0, Pow: 0.85, Proj: 9, ProjCol: hexc(0x9ae4ff), Src: exp,
		Desc: "", Note: sofiUp})

	U(SFUnit{Key: "sofi_kobelo", Name: "항목", Role: RTransport, Bld: BDock, H: 1.4, Hover: true,
		Desc: "", Note: sofiZRA2})
	U(SFUnit{Key: "sofi_fisher", Name: "항목", Role: RFisher, Bld: BDock, H: 1.0, Src: "mod",
		Desc: "", Note: ""})
	U(SFUnit{Key: "sofi_dolphin", Name: "항목", Role: RNavalLight, Bld: BDock, Age: 1, H: 0.8, Pow: 0.9, Proj: 9, ProjCol: hexc(0xc0f0ff), Bonus: [][2]int{{clsShip, 8}},
		Desc: "", Note: sofiZRA2 + ""})
	U(SFUnit{Key: "sofi_destroyer", Name: "항목", Role: RNaval, Bld: BDock, Age: 1, H: 1.5,
		Desc: "", Note: sofiZRA2})
	U(SFUnit{Key: "sofi_bastion", Name: "항목", Role: RNavalAA, Bld: BDock, Age: 1, H: 1.5, Pow: 1.2,
		Desc: "", Note: sofiZRA2})
	U(SFUnit{Key: "sofi_hydrofoil", Name: "항목", Role: RNavalAA, Bld: BDock, Age: 1, H: 1.2, Pow: 0.8,
		Desc: "", Note: sofiZRA3})
	U(SFUnit{Key: "sofi_sisugos", Name: "항목", Role: RNaval, Bld: BDock, Age: 2, H: 1.8, Pow: 1.4,
		Desc: "", Note: sofiZRA3})
	U(SFUnit{Key: "sofi_carrier", Name: "항목", Role: RNavalHeavy, Bld: BDock, Age: 3, H: 2.4, NeedTech: true, Rng: 14, Volley: 3, VolleyAt: 0.3, VolleySpread: 1, Proj: 7,
		Desc: "", Note: sofiZRA2 + ""})

	U(SFUnit{Key: "sofi_cow", Name: "항목", Role: RHerd, Bld: BNursery, H: 0.9, Src: "mod",
		Desc: "", Note: ""})
	sofiAbilities(f)
}

func sofiNoAttack(u *UnitData) {
	u.Atk = 0
	u.Attacks = nil
}
