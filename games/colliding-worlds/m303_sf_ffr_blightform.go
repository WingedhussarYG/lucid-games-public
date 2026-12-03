package main

func init() {
	sfDefine(&SFFaction{Key: "blightform", Name: "진영", NameEn: "Faction", Franchise: "ffr", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", "",
			""},
		Pal:     SFPal{Main: hexc(0xc2ad74), Sec: hexc(0x7a5434), Acc: hexc(0x9aa84a), Metal: hexc(0x5d6640), Glow: hexc(0xd6ea6a), Dark: hexc(0x3e2a1c)},
		ProjCol: hexc(0xc8e060), Style: "ffr_blightform",
		Voice:    SFVoice{Lang: "blightform", FX: 3, Pitch: 0.9},
		AgeNames: []string{"항목", "항목", "항목", "항목"},
		BldName: map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMill: "시설", BLumber: "시설", BMining: "시설",
			BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BArchery: "시설",
			BStable: "시설", BSiege: "시설", BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설",
			BMarket: "시설", BCastle: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설",
			BDefAir: "시설", BSpecA: "시설", BSpecB: "시설", BTech: "시설", BWonder: "시설",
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
			BDock:       "",
			BBarracks:   "",
			BArchery:    "",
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
			BSpecA:      "",
			BSpecB:      "",
			BTech:       "",
			BWonder:     "",
		},
		Build: buildFfrBlightform,
	})
}

func buildFfrBlightform(f *SFFaction) {
	const campaign, atn, mod = "campaign", "expansion", "mod"

	publicRegisterUnit(f, 50339, "mut_gatherer", "")
	publicRegisterUnit(f, 50340, "mut_mender", "")
	publicRegisterUnit(f, 50341, "mut_spore_cloud", "")

	publicRegisterUnit(f, 50342, "mut_biomass", "")

	publicRegisterUnit(f, 50343, "mut_infection", "infection")
	publicRegisterUnit(f, 50344, "mut_pod_infector", "infection")
	publicRegisterUnit(f, 50345, "mut_combat", "")
	publicRegisterUnit(f, 50346, "mut_combat_elite", "")
	publicRegisterUnit(f, 50347, "mut_combat_vivani", "")
	publicRegisterUnit(f, 50348, "mut_carrier", "")

	publicRegisterUnit(f, 50349, "mut_ranged", "")
	publicRegisterUnit(f, 50350, "mut_remuvab", "")

	publicRegisterUnit(f, 50351, "mut_bapabi", "")
	publicRegisterUnit(f, 50352, "mut_ganimu", "")
	publicRegisterUnit(f, 50353, "mut_ghost", "")

	publicRegisterUnit(f, 50354, "mut_scorpion", "")
	publicRegisterUnit(f, 50355, "mut_reromi", "")
	publicRegisterUnit(f, 50356, "mut_thrasher", "")

	publicRegisterUnit(f, 50357, "mut_swarm", "")
	publicRegisterUnit(f, 50358, "mut_seeder", "")
	publicRegisterUnit(f, 50359, "mut_bomber", "")
	publicRegisterUnit(f, 50360, "mut_phantom", "")

	publicRegisterUnit(f, 50361, "mut_infester", "")
	publicRegisterUnit(f, 50362, "mut_spawner", "")
	publicRegisterUnit(f, 50363, "mut_burster", "")

	publicRegisterUnit(f, 50364, "mut_abomination", "")
	publicRegisterUnit(f, 50365, "mut_zogu", "")

	publicRegisterUnit(f, 50366, "mut_proto_tefures", "")

	publicRegisterUnit(f, 50367, "mut_fisher", "")
	publicRegisterUnit(f, 50368, "mut_raft", "")
	publicRegisterUnit(f, 50369, "mut_hauler", "")

	hwfSupers(f)
}

func hwfSupers(f *SFFaction) {
	f.Supers = append(f.Supers,
		SFSuper{Key: "mut_spore_burst", Name: "항목", Bld: BTownCenter, Age: 1, Cool: 120, Kind: SupStrike, Dmg: 70, Radius: 3, Delay: 2, Count: 6,
			Col: hexc(0xd6ea6a), Desc: ""},
		SFSuper{Key: "mut_infection_surge", Name: "항목", Bld: BBarracks, Age: 1, Cool: 150, Kind: SupSummon, Unit: "mut_infection", Count: 8, Dur: 30, Delay: 1,
			Col: hexc(0xe2d6a4), Desc: ""},
		SFSuper{Key: "mut_tentacles", Name: "항목", Bld: BCastle, Age: 2, Cool: 150, Kind: SupStrike, Dmg: 140, Radius: 2.5, Delay: 1.5, Count: 5,
			Col: hexc(0xc8a060), Desc: ""},
		SFSuper{Key: "mut_blister_drop", Name: "항목", Bld: BAirbase, Age: 2, Cool: 180, Kind: SupStrike, Dmg: 60, Radius: 3.5, Delay: 3, Count: 8,
			Col: hexc(0xb8e060), Desc: ""},
		SFSuper{Key: "mut_sugasa", Name: "항목", Bld: BSpecA, Age: 2, Cool: 180, Kind: SupBuff, Dmg: 1.35, Radius: 8, Dur: 20,
			Col: hexc(0xffb050), Desc: ""},
		SFSuper{Key: "mut_spore_fog", Name: "항목", Bld: BTech, Age: 2, Cool: 200, Kind: SupStun, Radius: 5, Dur: 6,
			Col: hexc(0xa8c060), Desc: ""},
		SFSuper{Key: "mut_abomination_rise", Name: "항목", Bld: BSpecB, Age: 3, Cool: 420, Kind: SupSummon, Unit: "mut_abomination", Count: 1, Dur: 60, Delay: 2,
			Col: hexc(0xc8a060), Desc: ""},
		SFSuper{Key: "mut_ship_fall", Name: "항목", Bld: BSpecB, Age: 3, Cool: 600, Kind: SupSummon, Unit: "mut_zogu", Count: 1, Dur: 60, Delay: 2,
			Col: hexc(0xa8e070), Desc: ""},
	)
	f.Techs = append(f.Techs,
		SFTech{ID: 79790, Bld: BBarracks, Age: 1, Name: "항목", Cost: Cost{F: 100, G: 50}, Time: 45,
			Desc: "", Bonus: []string{""}},
		SFTech{ID: 79791, Bld: BBlacksmith, Age: 2, Name: "항목", Cost: Cost{F: 150, G: 150}, Time: 60,
			Desc: "", Bonus: []string{"항목"}},
		SFTech{ID: 79792, Bld: BSiege, Age: 2, Name: "항목", Cost: Cost{W: 150, G: 150}, Time: 60,
			Desc: "", Bonus: []string{"항목"}},
		SFTech{ID: 79793, Bld: BAirbase, Age: 2, Name: "항목", Cost: Cost{W: 100, G: 150}, Time: 55,
			Desc: "", Bonus: []string{""}},
	)
}
