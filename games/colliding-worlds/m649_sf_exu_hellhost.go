package main

var (
	qwDmZuvofi = hexc(0xb02018)
	qwDmSalavi = hexc(0x8a9a4a)
	qwDmVafomu = hexc(0xd8a0d8)
	qwDmPink   = hexc(0xe070b0)
	qwDmBrass  = hexc(0xb08a3a)
)

func init() {
	sfDefine(&SFFaction{Key: "hellhost", Name: "진영", NameEn: "Faction", Franchise: "exu", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"", ""},
		Pal:     SFPal{Main: hexc(0x5a2450), Sec: hexc(0xd99ab8), Acc: hexc(0x8fbf3a), Metal: qwDmBrass, Glow: hexc(0xc060ff), Dark: hexc(0x1e0e1e)},
		ProjCol: hexc(0xc060ff), Style: "exu_hellhost", Voice: SFVoice{Lang: "kdaux", FX: 7, Pitch: 0.75},
		AgeNames: []string{"항목", "항목", "항목", "항목"},
		BldName: map[BKind]string{BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BBarracks: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설",
			BBlacksmith: "시설", BUniversity: "시설", BMonastery: "시설", BCastle: "시설", BMarket: "시설", BDock: "시설",
			BSpecB: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BWonder: "시설"},
		BldDesc: map[BKind]string{BSpecB: "",
			BCastle: ""},

		Supers: []SFSuper{
			{Key: "kmf_rift", Name: "작전", Desc: "작전", Bld: BTownCenter, Age: 1, Cost: Cost{G: 120}, Cool: 180,
				Kind: SupSummon, Delay: 1, Dur: 45, Count: 3, Unit: "kmf_nimaved", Col: hexc(0xff3020)},
			{Key: "kmf_fury", Name: "작전", Desc: "작전", Bld: BCastle, Age: 2, Cost: Cost{G: 100}, Cool: 150,
				Kind: SupBuff, Dmg: 1.3, Radius: 6, Dur: 20, Col: hexc(0xff4030)},
			{Key: "kmf_riftstorm", Name: "작전", Desc: "작전", Bld: BWonder, Age: 3, Cost: Cost{G: 300}, Cool: 360,
				Kind: SupStrike, Dmg: 350, Radius: 6, Delay: 3, Count: 10, Col: hexc(0xc040ff)},
		},
		Build: buildQwHellhost,
	})
}

func buildQwHellhost(f *SFFaction) {

	publicRegisterUnit(f, 51796, "kmf_soul", "")
	publicRegisterUnit(f, 51797, "kmf_nimaved", "")
	publicRegisterUnit(f, 51798, "kmf_pebazug", "")
	publicRegisterUnit(f, 51799, "kmf_refigof", "")
	publicRegisterUnit(f, 51800, "kmf_horror", "")
	publicRegisterUnit(f, 51801, "kmf_panilog", "")
	publicRegisterUnit(f, 51802, "kmf_healer", "")
	publicRegisterUnit(f, 51803, "kmf_flamer", "")
	publicRegisterUnit(f, 51804, "kmf_hound", "")
	publicRegisterUnit(f, 51805, "kmf_tidurar", "")
	publicRegisterUnit(f, 51806, "kmf_fiend", "")
	publicRegisterUnit(f, 51807, "kmf_juggernaut", "")
	publicRegisterUnit(f, 51808, "kmf_fury", "")
	publicRegisterUnit(f, 51809, "kmf_herald", "")
	publicRegisterUnit(f, 51810, "kmf_engine", "")
	publicRegisterUnit(f, 51811, "kmf_mutofer", "")
	publicRegisterUnit(f, 51812, "kmf_gitarod", "")
	publicRegisterUnit(f, 51813, "kmf_rotezok", "")
	publicRegisterUnit(f, 51814, "kmf_zuzo", "")
	publicRegisterUnit(f, 51815, "kmf_kos", "")
	publicRegisterUnit(f, 51816, "kmf_loc", "")
	publicRegisterUnit(f, 51817, "kmf_prince", "")
	publicRegisterUnit(f, 51818, "kmf_lord", "")
	publicRegisterUnit(f, 51819, "kmf_scorpion", "")
	publicRegisterUnit(f, 51820, "kmf_vumu", "")
	publicRegisterUnit(f, 51821, "kmf_latafi", "")

	publicRegisterUnit(f, 51822, "kmf_refigof_nebi", "")
	publicRegisterUnit(f, 51823, "kmf_warp_spawn", "")
	publicRegisterUnit(f, 51824, "kmf_fisher", "")
	publicRegisterUnit(f, 51825, "kmf_transport", "")
	publicRegisterUnit(f, 51826, "kmf_trader", "")
}
