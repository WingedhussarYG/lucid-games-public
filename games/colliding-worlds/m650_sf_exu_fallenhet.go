package main

var (
	qwDeBlack  = hexc(0x1c1820)
	qwDePurple = hexc(0x4b1e5e)
	qwDePurp2  = hexc(0x6a2a86)
	qwDeTeal   = hexc(0x2fbf8f)
	qwDeBlade  = hexc(0x50ffb0)
	qwDeBone   = hexc(0xd8ccb0)
	qwDeSteel  = hexc(0x7a7f86)
	qwDeSkin   = hexc(0xe6dcd8)
	qwDeEye    = hexc(0x60ffa0)
	qwDeGlow   = hexc(0xc060ff)
)

func init() {
	sfDefine(&SFFaction{Key: "fallenhet", Name: "진영", NameEn: "Faction", Franchise: "exu", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: qwDeBlack, Sec: qwDePurple, Acc: qwDeTeal, Metal: qwDeSteel, Glow: qwDeGlow, Dark: hexc(0x0c0a10)},
		ProjCol: hexc(0x80ff90), Style: "exu_fallenhet", Voice: SFVoice{Lang: "fallenhet", FX: 5, Pitch: 0.9},
		AgeNames: []string{"항목", "항목", "항목", "항목"},
		BldName: map[BKind]string{BMonastery: "시설", BTownCenter: "시설", BHouse: "시설", BLumber: "시설", BMining: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설",
			BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설", BCastle: "시설", BMarket: "시설",
			BDock: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설",
			BSpecA: "시설", BSpecB: "시설", BWonder: "시설"},
		BldDesc: map[BKind]string{BMonastery: "", BHouse: "",
			BArchery: "",
			BSpecA:   "",
			BSpecB:   ""},

		Supers: []SFSuper{
			{Key: "fhr_bombard", Name: "작전", Desc: "작전", Bld: BWonder, Age: 3, Cost: Cost{G: 200}, Cool: 150,
				Kind: SupStrike, Dmg: 220, Radius: 6, Delay: 2, Count: 12, Col: hexc(0xb040ff)},
			{Key: "fhr_bebanim", Name: "작전", Desc: "작전", Bld: BTownCenter, Age: 3, Cost: Cost{G: 250}, Cool: 300,
				Kind: SupBeam, Dmg: 450, Radius: 2, Delay: 2, Dur: 6, Col: hexc(0xff40c0)},
		},

		Techs:  []SFTech{{ID: 79211, Bld: BTownCenter, Age: 2, Name: "연구", Cost: Cost{F: 400, G: 400}, Time: 60, Desc: "연구", Bonus: []string{"항목"}}},
		AgeReq: map[int][]int{3: {79211}},
		Build:  buildQwFallenhet,
	})
}

func buildQwFallenhet(f *SFFaction) {

	publicRegisterUnit(f, 51836, "fhr_slave", "")
	publicRegisterUnit(f, 51837, "fhr_warrior", "")
	publicRegisterUnit(f, 51838, "fhr_rusitet", "")
	publicRegisterUnit(f, 51839, "fhr_vavuser", "")
	publicRegisterUnit(f, 51840, "fhr_fomapo", "")
	publicRegisterUnit(f, 51841, "fhr_plaguehost", "")
	publicRegisterUnit(f, 51842, "fhr_kevo", "")
	publicRegisterUnit(f, 51843, "fhr_rift_beast", "")
	publicRegisterUnit(f, 51844, "fhr_pefele", "")
	f.U(SFUnit{Key: "fhr_raider", Name: "항목", Role: RLightVeh, Bld: BStable, Age: 1, H: 2.8, Hover: true, Pow: 1.3, Spd: 1.5, Src: "expansion", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 10 }})
	publicRegisterUnit(f, 51846, "fhr_donoze", "")
	publicRegisterUnit(f, 51847, "fhr_rotuge", "")
	publicRegisterUnit(f, 51848, "fhr_kapide", "")
	publicRegisterUnit(f, 51849, "fhr_dais", "")
	publicRegisterUnit(f, 51850, "fhr_bavoru", "")

	publicRegisterUnit(f, 51851, "fhr_kibote", "")
	publicRegisterUnit(f, 51852, "fhr_titusim", "")
	publicRegisterUnit(f, 51853, "fhr_bavese", "")
	publicRegisterUnit(f, 51854, "fhr_fiend", "")
	publicRegisterUnit(f, 51855, "fhr_buzano", "")
	publicRegisterUnit(f, 51856, "fhr_dumono", "")
	publicRegisterUnit(f, 51857, "fhr_pumifok", "")
	publicRegisterUnit(f, 51858, "fhr_gilobes", "")
	publicRegisterUnit(f, 51859, "fhr_fitonuv", "")
	publicRegisterUnit(f, 51860, "fhr_rampage", "")
	publicRegisterUnit(f, 51861, "fhr_shadow", "")
	publicRegisterUnit(f, 51862, "fhr_tormentor", "")
	publicRegisterUnit(f, 51863, "fhr_instigator", "")
	publicRegisterUnit(f, 51864, "fhr_agony", "")

	publicRegisterUnit(f, 51865, "fhr_fisher", "")
	publicRegisterUnit(f, 51866, "fhr_transport", "")
	publicRegisterUnit(f, 51867, "fhr_trader", "")
}
