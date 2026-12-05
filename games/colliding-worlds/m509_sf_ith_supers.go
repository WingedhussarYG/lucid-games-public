package main

func scLeonardSupers(f *SFFaction) {
	f.Supers = append(f.Supers,
		SFSuper{Key: "ith_nuke", Name: "항목", Bld: BCastle, Age: 3, Cost: Cost{G: 100, S: 100}, Cool: 240, Kind: SupStrike,
			Dmg: 520, Radius: 4, Delay: 8, Count: 1, Col: hexc(0xffb040),
			Desc: ""},
		SFSuper{Key: "ith_nivotav", Name: "항목", Bld: BSpecB, Age: 3, Cool: 420, Kind: SupSummon, Unit: "subu_nivotav", Count: 1, Dur: 60, Delay: 1,
			Col: hexc(0x70b8ff), Desc: ""},
		SFSuper{Key: "ith_dufope_strike", Name: "항목", Bld: BAirbase, Age: 2, Cool: 180, Kind: SupSummon, Unit: "subu_bekagem", Count: 4, Dur: 25,
			Col: hexc(0xc080ff), Desc: ""},
		SFSuper{Key: "ith_kopi", Name: "항목", Bld: BArchery, Age: 3, Cool: 480, Kind: SupSummon, Unit: "subu_bagurig", Count: 1, Dur: 60, Delay: 2,
			Col: hexc(0xff4020), Desc: ""},
		SFSuper{Key: "ith_griffin", Name: "항목", Bld: BMonastery, Age: 2, Cool: 150, Kind: SupStrike, Dmg: 150, Radius: 3, Delay: 2.5, Count: 6,
			Col: hexc(0x60e0ff), Desc: ""},
		SFSuper{Key: "ith_precision", Name: "항목", Bld: BSpecB, Age: 2, Cool: 120, Kind: SupStrike, Dmg: 120, Radius: 2.5, Delay: 3, Count: 5,
			Col: hexc(0x88c4ff), Desc: ""},
		SFSuper{Key: "ith_laser_drill", Name: "항목", Bld: BBlacksmith, Age: 2, Cool: 150, Kind: SupBeam, Dmg: 60, Radius: 1.2, Delay: 1, Dur: 10,
			Col: hexc(0xff3020), Desc: ""},
		SFSuper{Key: "ith_combat_drop", Name: "항목", Bld: BSpecA, Age: 2, Cool: 240, Kind: SupSummon, Unit: "subu_ares", Count: 4, Dur: 30, Delay: 1,
			Col: hexc(0xffb040), Desc: ""},
		SFSuper{Key: "ith_contaminated", Name: "항목", Bld: BDefVeh, Age: 3, Cool: 200, Kind: SupStrike, Dmg: 90, Radius: 4, Delay: 3, Count: 8,
			Col: hexc(0x9cff3a), Desc: ""},
	)
	f.Techs = append(f.Techs,
		SFTech{ID: 79000, Bld: BBarracks, Age: 1, Name: "항목", Cost: Cost{F: 100, G: 100}, Time: 60,
			Desc: "", Bonus: []string{"항목"}},
		SFTech{ID: 79001, Bld: BUniversity, Age: 2, Name: "항목", Cost: Cost{W: 150, G: 150}, Time: 70,
			Desc: "", Bonus: []string{"항목"}},
		SFTech{ID: 79002, Bld: BSpecA, Age: 2, Name: "항목", Cost: Cost{F: 150, G: 200}, Time: 60,
			Desc: "", Bonus: []string{""}},
	)
}

func scIrkeinSupers(f *SFFaction) {
	f.Supers = append(f.Supers,
		SFSuper{Key: "ith_shadow_guard", Name: "항목", Bld: BArchery, Age: 2, Cool: 240, Kind: SupSummon, Unit: "irk_shadow_guard", Count: 2, Dur: 45, Delay: 1,
			Col: hexc(0x58ff90), Desc: ""},
		SFSuper{Key: "ith_merakov_legion", Name: "항목", Bld: BSpecA, Age: 3, Cost: Cost{G: 300}, Cool: 180, Kind: SupSummon, Unit: "irk_bideki", Count: 1, Dur: 45, Delay: 1,
			Col: hexc(0x60ff90), Desc: ""},
		SFSuper{Key: "ith_death_fleet", Name: "항목", Bld: BCastle, Age: 3, Cool: 360, Kind: SupSummon, Unit: "irk_destroyer", Count: 4, Dur: 30, Delay: 1.5,
			Col: hexc(0xff3030), Desc: ""},
	)
	f.Techs = append(f.Techs,
		SFTech{ID: 79050, Bld: BSpecA, Age: 1, Name: "항목", Cost: Cost{W: 100, G: 100}, Time: 50,
			Desc: "", Bonus: []string{"항목"}},
		SFTech{ID: 79051, Bld: BSpecA, Age: 2, Name: "항목", Cost: Cost{G: 250}, Time: 70,
			Desc: "", Bonus: []string{""}},
	)
}

func scKabilavanguardSupers(f *SFFaction) {
	f.Supers = append(f.Supers,
		SFSuper{Key: "ith_blighted_drop", Name: "항목", Bld: BArchery, Age: 2, Cool: 180, Kind: SupSummon, Unit: "kvg_ribike", Count: 8, Dur: 25, Delay: 1.5,
			Col: hexc(0x9cff3a), Desc: ""},
		SFSuper{Key: "ith_mass_frenzy", Name: "항목", Bld: BBarracks, Age: 2, Cool: 180, Kind: SupBuff, Dmg: 1.4, Radius: 8, Dur: 15,
			Col: hexc(0xff6040), Desc: ""},
		SFSuper{Key: "ith_bile", Name: "항목", Bld: BDefVeh, Age: 1, Cool: 120, Kind: SupStrike, Dmg: 80, Radius: 3, Delay: 3, Count: 6,
			Col: hexc(0xff8a20), Desc: ""},
		SFSuper{Key: "ith_malopup", Name: "항목", Bld: BSpecB, Age: 3, Cool: 480, Kind: SupSummon, Unit: "kvg_malopup", Count: 1, Dur: 60, Delay: 2,
			Col: hexc(0x60e040), Desc: ""},
		SFSuper{Key: "ith_firozan", Name: "항목", Bld: BSpecB, Age: 3, Cool: 480, Kind: SupSummon, Unit: "kvg_firozan", Count: 1, Dur: 60, Delay: 2,
			Col: hexc(0x60e040), Desc: ""},
		SFSuper{Key: "ith_pack_leader", Name: "항목", Bld: BSpecA, Age: 3, Cool: 300, Kind: SupSummon, Unit: "kvg_likoge", Count: 1, Dur: 60, Delay: 1.5,
			Col: hexc(0x60f0d0), Desc: ""},
	)
	f.Techs = append(f.Techs,
		SFTech{ID: 79100, Bld: BSiege, Age: 3, Name: "항목", Cost: Cost{F: 150, G: 150}, Time: 80,
			Desc: "", Bonus: []string{"항목"}},
		SFTech{ID: 79101, Bld: BStable, Age: 2, Name: "항목", Cost: Cost{F: 100, G: 100}, Time: 70,
			Desc: "", Bonus: []string{""}},
	)
}
