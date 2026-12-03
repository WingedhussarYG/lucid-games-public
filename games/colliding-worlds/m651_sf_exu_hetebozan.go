package main

var (
	qwElGreen  = hexc(0x1f6b3a)
	qwElGreen2 = hexc(0x2f8a4e)
	qwElBone   = hexc(0xe8e3d3)
	qwElBone2  = hexc(0xc8c2b0)
	qwElGem    = hexc(0xff3a2a)
	qwElLens   = hexc(0x60ffc0)
	qwElSuit   = hexc(0x1a2a22)
	qwElGun    = hexc(0x2a3a30)
	qwElPsy    = hexc(0x70e0ff)
)

func init() {
	sfDefine(&SFFaction{Key: "hetebozan", Name: "진영", NameEn: "Faction", Franchise: "exu", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: qwElGreen, Sec: qwElBone, Acc: hexc(0xc8302a), Metal: hexc(0xb9c2c8), Glow: hexc(0x7affd8), Dark: hexc(0x0e3a20)},
		ProjCol: hexc(0xc0fff0), Style: "exu_hetebozan", Voice: SFVoice{Lang: "hetebozan", FX: 5},
		AgeNames: []string{"항목", "항목", "항목", "항목"},
		BldName: map[BKind]string{BTownCenter: "시설", BHouse: "시설", BLumber: "시설", BMining: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BBarracks: "시설", BStable: "시설", BSiege: "시설",
			BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설", BMonastery: "시설", BCastle: "시설",
			BMarket: "시설", BDock: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설",
			BDefAir: "시설", BSpecA: "시설", BSpecB: "시설", BWonder: "시설"},
		BldDesc: map[BKind]string{BHouse: "",
			BCastle: "",
			BSpecA:  "",
			BSpecB:  "",
			BWonder: ""},

		Supers: []SFSuper{
			{Key: "het_storm", Name: "작전", Desc: "작전", Bld: BMonastery, Age: 2, Cost: Cost{G: 100}, Cool: 150,
				Kind: SupStrike, Dmg: 150, Radius: 3.5, Delay: 1.5, Count: 5, Col: hexc(0x60e0ff)},
			{Key: "het_niveruf", Name: "작전", Desc: "작전", Bld: BTownCenter, Age: 3, Cost: Cost{G: 300, S: 200}, Cool: 420,
				Kind: SupStrike, Dmg: 1800, Radius: 5, Delay: 4, Count: 1, Col: hexc(0x90ffd0)},
			{Key: "het_cannon", Name: "작전", Desc: "작전", Bld: BWonder, Age: 3, Cost: Cost{G: 250}, Cool: 300,
				Kind: SupBeam, Dmg: 400, Radius: 2.5, Delay: 2, Dur: 6, Col: hexc(0x60e0ff)},
		},

		Techs:  []SFTech{{ID: 79212, Bld: BCastle, Age: 2, Name: "연구", Cost: Cost{F: 400, G: 400}, Time: 60, Desc: "연구", Bonus: []string{"항목"}}},
		AgeReq: map[int][]int{3: {79212}},
		Build:  buildQwHetebozan,
	})
}

func buildQwHetebozan(f *SFFaction) {
	mod := "mod"

	publicRegisterUnit(f, 51877, "het_vepifav", "")
	publicRegisterUnit(f, 51878, "het_guardian", "")
	publicRegisterUnit(f, 51879, "het_ranger", "")
	publicRegisterUnit(f, 51880, "het_dufope", "")
	publicRegisterUnit(f, 51881, "het_dire_avenger", "")
	publicRegisterUnit(f, 51882, "het_dark_dumono", "")
	publicRegisterUnit(f, 51883, "het_fire_dragon", "")
	publicRegisterUnit(f, 51884, "het_warp_spider", "")
	publicRegisterUnit(f, 51885, "het_harlequin", "")
	publicRegisterUnit(f, 51886, "het_fuzevap", "")
	publicRegisterUnit(f, 51887, "het_warlock", "")
	publicRegisterUnit(f, 51888, "het_seer_council", "")
	publicRegisterUnit(f, 51889, "het_voduko", "")
	f.U(SFUnit{Key: "het_wave_serpent", Name: "항목", Role: RLightVeh, Bld: BStable, Age: 1, H: 2.5, Hover: true, Pow: 1.4, Src: "base", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 8 }})
	publicRegisterUnit(f, 51891, "het_divanum", "")
	f.U(SFUnit{Key: "het_falcon", Name: "항목", Role: RTank, Bld: BSiege, Age: 2, H: 2.6, Hover: true, Src: "base", Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 4 }})
	publicRegisterUnit(f, 51893, "het_fire_prism", "")
	publicRegisterUnit(f, 51894, "het_night_spinner", "")
	publicRegisterUnit(f, 51895, "het_zodusog", "")
	publicRegisterUnit(f, 51896, "het_avatar", "")
	publicRegisterUnit(f, 51897, "het_dosire", "")

	publicRegisterUnit(f, 51898, "het_storm_guardian", "")
	publicRegisterUnit(f, 51899, "het_scorpion", "")
	publicRegisterUnit(f, 51900, "het_swooping_hawk", "")
	publicRegisterUnit(f, 51901, "het_mulodap", "")
	publicRegisterUnit(f, 51902, "het_corsair", "")
	publicRegisterUnit(f, 51903, "het_autarch", "")
	publicRegisterUnit(f, 51904, "het_mureziz", "het_fideli")
	publicRegisterUnit(f, 51905, "het_mureziz_ancient", "het_fideli")
	publicRegisterUnit(f, 51906, "het_jetbike", "")
	publicRegisterUnit(f, 51907, "het_shining_spears", "")
	publicRegisterUnit(f, 51908, "het_platform", "")
	publicRegisterUnit(f, 51909, "het_war_walker", "")
	publicRegisterUnit(f, 51910, "het_hornet", "")
	f.U(SFUnit{Key: "het_storm_serpent", Name: "항목", Role: RLightVeh, Bld: BSpecA, Age: 3, H: 3.2, Hover: true, Pow: 2.0, Src: mod, Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 12 }})
	publicRegisterUnit(f, 51912, "het_soul_walker", "")
	publicRegisterUnit(f, 51913, "het_divanum_ancient", "")
	publicRegisterUnit(f, 51914, "het_laughing_god", "")
	publicRegisterUnit(f, 51915, "het_phoenix", "")
	f.U(SFUnit{Key: "het_vampire", Name: "항목", Role: RCapital, Bld: BSpecB, Age: 3, H: 5, Pow: 0.8, HP: 2600, NeedRelics: 1, Src: mod, Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 12 }})
	publicRegisterUnit(f, 51917, "het_lemepig", "")
	publicRegisterUnit(f, 51918, "het_cobra", "")
	publicRegisterUnit(f, 51919, "het_scorpion_tank", "")
	publicRegisterUnit(f, 51920, "het_void_spinner", "")
	publicRegisterUnit(f, 51921, "het_revenant", "")
	publicRegisterUnit(f, 51922, "het_phantom", "")

	publicRegisterUnit(f, 51923, "het_fisher", "")
	publicRegisterUnit(f, 51924, "het_transport", "")
	publicRegisterUnit(f, 51925, "het_trader", "")
}
