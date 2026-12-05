package main

var (
	qwChRed   = hexc(0x7a1a16)
	qwChRed2  = hexc(0x5a1210)
	qwChBrass = hexc(0xc9a23a)
	qwChBlack = hexc(0x1c1818)
	qwChBone  = hexc(0xd8ccb0)
)

func init() {
	sfDefine(&SFFaction{Key: "kdaux", Name: "진영", NameEn: "Faction", Franchise: "exu", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"", ""},
		Pal:     SFPal{Main: hexc(0x6a1814), Sec: hexc(0x2a1a18), Acc: qwChBrass, Metal: hexc(0x5a4e3c), Glow: hexc(0xff3a1a), Dark: hexc(0x1a0c0c)},
		ProjCol: hexc(0xff6a2a), Style: "exu_kdaux", Voice: SFVoice{Lang: "kdaux", FX: 7},
		AgeNames: []string{"항목", "항목", "항목", "항목"},
		BldName: map[BKind]string{BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BBarracks: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설",
			BBlacksmith: "시설", BUniversity: "시설", BMonastery: "시설", BCastle: "시설", BMarket: "시설", BDock: "시설",
			BSpecA: "시설", BSpecB: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설",
			BWonder: "시설"},
		BldDesc: map[BKind]string{BMonastery: "",
			BSpecA: "",
			BSiege: "",
			BSpecB: ""},

		Supers: []SFSuper{
			{Key: "kax_summon", Name: "작전", Desc: "작전", Bld: BSpecA, Age: 2, Cost: Cost{G: 150}, Cool: 240,
				Kind: SupSummon, Delay: 1, Dur: 60, Count: 4, Unit: "kax_nimaved", Col: hexc(0xff3020)},
			{Key: "kax_riftstorm", Name: "작전", Desc: "작전", Bld: BWonder, Age: 3, Cost: Cost{G: 300}, Cool: 360,
				Kind: SupStrike, Dmg: 350, Radius: 6, Delay: 3, Count: 10, Col: hexc(0xc040ff)},
		},

		Techs:  []SFTech{{ID: 79210, Bld: BSpecA, Age: 2, Name: "연구", Cost: Cost{F: 400, G: 400}, Time: 60, Desc: "연구", Bonus: []string{"항목"}}},
		AgeReq: map[int][]int{3: {79210}},
		Build:  buildQwKdaux,
	})
}

func buildQwKdaux(f *SFFaction) {

	publicRegisterUnit(f, 51731, "kax_heretic", "")
	publicRegisterUnit(f, 51732, "kax_cultist", "")
	publicRegisterUnit(f, 51733, "kax_lineman", "")
	publicRegisterUnit(f, 51734, "kax_raptor", "")
	publicRegisterUnit(f, 51735, "kax_fisitef", "")
	publicRegisterUnit(f, 51736, "kax_tigafir", "")
	publicRegisterUnit(f, 51737, "kax_sorcerer", "")
	publicRegisterUnit(f, 51738, "kax_horror", "")
	publicRegisterUnit(f, 51739, "kax_possessed", "")
	publicRegisterUnit(f, 51740, "kax_gagifod", "")
	publicRegisterUnit(f, 51741, "kax_tofuvop", "")
	publicRegisterUnit(f, 51742, "kax_neroku", "")
	publicRegisterUnit(f, 51743, "kax_punigal", "")
	publicRegisterUnit(f, 51744, "kax_tizuro", "")
	publicRegisterUnit(f, 51745, "kax_niti_talon", "")
	publicRegisterUnit(f, 51746, "kax_rotezok", "")
	publicRegisterUnit(f, 51747, "kax_lord", "")

	publicRegisterUnit(f, 51748, "kax_renegade", "")
	publicRegisterUnit(f, 51749, "kax_foloso", "")
	publicRegisterUnit(f, 51750, "kax_sorc_lord", "")
	publicRegisterUnit(f, 51751, "kax_icon", "")
	publicRegisterUnit(f, 51752, "kax_veneri", "")
	publicRegisterUnit(f, 51753, "kax_plague", "")
	publicRegisterUnit(f, 51754, "kax_noise", "")
	publicRegisterUnit(f, 51755, "kax_zemeru", "")
	publicRegisterUnit(f, 51756, "kax_champ_zuvofi", "")
	publicRegisterUnit(f, 51757, "kax_champ_rukupop", "")
	publicRegisterUnit(f, 51758, "kax_champ_salavi", "")
	publicRegisterUnit(f, 51759, "kax_lord_heavy", "")
	publicRegisterUnit(f, 51760, "kax_kavimi", "")
	publicRegisterUnit(f, 51761, "kax_tugenol", "")
	publicRegisterUnit(f, 51762, "kax_nimaved", "")
	publicRegisterUnit(f, 51763, "kax_refigof", "")
	publicRegisterUnit(f, 51764, "kax_pebazug", "")
	publicRegisterUnit(f, 51765, "kax_tidurar", "")
	publicRegisterUnit(f, 51766, "kax_zatifum", "")
	publicRegisterUnit(f, 51767, "kax_bike", "")
	publicRegisterUnit(f, 51768, "kax_ironhulk", "")
	publicRegisterUnit(f, 51769, "kax_bekisaz", "")
	publicRegisterUnit(f, 51770, "kax_pinisas", "")
	publicRegisterUnit(f, 51771, "kax_heavy_carrier", "")
	publicRegisterUnit(f, 51772, "kax_brass_scorpion", "")
	publicRegisterUnit(f, 51773, "kax_fiend_prince", "")
	publicRegisterUnit(f, 51774, "kax_zuzo", "")
	publicRegisterUnit(f, 51775, "kax_kos", "")
	publicRegisterUnit(f, 51776, "kax_loc", "")
	publicRegisterUnit(f, 51777, "kax_norezuf", "")
	publicRegisterUnit(f, 51778, "kax_sesugiv", "")
	publicRegisterUnit(f, 51779, "kax_ponupeb", "")
	publicRegisterUnit(f, 51780, "kax_plague_dumono", "")
	publicRegisterUnit(f, 51781, "kax_feral", "")
	publicRegisterUnit(f, 51782, "kax_donoze", "")

	publicRegisterUnit(f, 51783, "kax_fisher", "")
	publicRegisterUnit(f, 51784, "kax_transport", "")
	publicRegisterUnit(f, 51785, "kax_trader", "")
}
