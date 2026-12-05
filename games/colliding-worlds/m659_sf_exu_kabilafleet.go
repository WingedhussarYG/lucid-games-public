package main

var (
	qwTySkin  = hexc(0xe6dcc4)
	qwTyCara  = hexc(0x8a2440)
	qwTyCara2 = hexc(0x6a1a3a)
	qwTyRed   = hexc(0xc03028)
)

func init() {
	sfDefine(&SFFaction{Key: "kabilafleet", Name: "진영", NameEn: "Faction", Franchise: "exu", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"항목", ""},
		Pal:     SFPal{Main: hexc(0x7a2a48), Sec: hexc(0xd8c9a8), Acc: qwTyRed, Metal: hexc(0x4a2a34), Glow: hexc(0xff60a0), Dark: hexc(0x2a1018)},
		ProjCol: hexc(0xa0ff60), Style: "exu_kabilafleet", Voice: SFVoice{Lang: "nid", FX: 4},
		AgeNames: []string{"항목", "항목", "항목", "항목"},
		BldName: map[BKind]string{BMonastery: "시설", BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설",
			BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설", BCastle: "시설", BMarket: "시설", BDock: "시설",
			BSpecA: "시설", BSpecB: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설",
			BWonder: "시설"},
		BldDesc: map[BKind]string{BMonastery: "", BArchery: "", BSpecA: "",
			BSpecB: "", BTownCenter: ""},

		Supers: []SFSuper{
			{Key: "kmn_spores", Name: "작전", Desc: "작전", Bld: BTownCenter, Age: 2, Cost: Cost{F: 150}, Cool: 180,
				Kind: SupSummon, Delay: 1.5, Dur: 45, Count: 6, Unit: "kmn_rodesuf", Col: hexc(0xa0ff60)},
			{Key: "kmn_acid", Name: "작전", Desc: "작전", Bld: BWonder, Age: 3, Cost: Cost{G: 300}, Cool: 360,
				Kind: SupStrike, Dmg: 300, Radius: 6, Delay: 3, Count: 10, Col: hexc(0xc0ff40)},
		},

		Build: buildQwKabilafleet,
	})
}

func buildQwKabilafleet(f *SFFaction) {

	publicRegisterUnit(f, 52168, "kmn_ripper", "")
	publicRegisterUnit(f, 52169, "kmn_firinat", "")
	publicRegisterUnit(f, 52170, "kmn_rodesuf", "")
	publicRegisterUnit(f, 52171, "kmn_tezesug", "")
	publicRegisterUnit(f, 52172, "kmn_momimuf", "")
	publicRegisterUnit(f, 52173, "kmn_biomorph", "")
	publicRegisterUnit(f, 52174, "kmn_spore", "")
	publicRegisterUnit(f, 52175, "kmn_stonewing", "")
	publicRegisterUnit(f, 52176, "kmn_harpy", "")
	publicRegisterUnit(f, 52177, "kmn_warrior", "")
	publicRegisterUnit(f, 52178, "kmn_nemiko", "")
	publicRegisterUnit(f, 52179, "kmn_nifati", "")
	publicRegisterUnit(f, 52180, "kmn_fenuvi", "")
	publicRegisterUnit(f, 52181, "kmn_kosuler", "")
	publicRegisterUnit(f, 52182, "kmn_kosagi", "")
	publicRegisterUnit(f, 52183, "kmn_dekudom", "")
	publicRegisterUnit(f, 52184, "kmn_zorapot", "")
	publicRegisterUnit(f, 52185, "kmn_pazadet", "")
	publicRegisterUnit(f, 52186, "kmn_katugo", "")
	publicRegisterUnit(f, 52187, "kmn_kifiza", "")
	publicRegisterUnit(f, 52188, "kmn_tyrant", "")

	publicRegisterUnit(f, 52189, "kmn_gidopus", "")
	publicRegisterUnit(f, 52190, "kmn_temorop", "")
	publicRegisterUnit(f, 52191, "kmn_munipi", "")
	publicRegisterUnit(f, 52192, "kmn_nobumap", "")
	publicRegisterUnit(f, 52193, "kmn_fisher", "")
	publicRegisterUnit(f, 52194, "kmn_transport", "")
	publicRegisterUnit(f, 52195, "kmn_trader", "")
}
