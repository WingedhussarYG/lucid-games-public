package main

var (
	qwOkSkin   = hexc(0x4f7a26)
	qwOkCloth  = hexc(0x4a3a28)
	qwOkPlate  = hexc(0x6a6458)
	qwOkRust   = hexc(0x7a5034)
	qwOkRed    = hexc(0xb02018)
	qwOkYellow = hexc(0xd8a820)
	qwOkBlack  = hexc(0x181410)
	qwOkBone   = hexc(0xe8e0d0)
)

func init() {
	sfDefine(&SFFaction{Key: "barbarians", Name: "진영", NameEn: "Faction", Franchise: "exu", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"", ""},
		Pal:     SFPal{Main: hexc(0x6a5a44), Sec: qwOkRust, Acc: qwOkYellow, Metal: qwOkPlate, Glow: hexc(0xffa030), Dark: hexc(0x2a2218)},
		ProjCol: hexc(0xffc040), Style: "exu_barbarians", Voice: SFVoice{Lang: "barbarian", FX: 3},
		AgeNames: []string{"항목", "항목", "항목", "항목"},
		BldName: map[BKind]string{BMonastery: "시설", BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BBarracks: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설",
			BBlacksmith: "시설", BUniversity: "시설", BCastle: "시설", BMarket: "시설", BDock: "시설",
			BSpecA: "시설", BSpecB: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설",
			BWonder: "시설"},
		BldDesc: map[BKind]string{BCastle: "",
			BMonastery: "", BSpecA: "", BSpecB: "",
			BHouse: ""},
		BldTune: map[BKind]func(d *BuildingData){BHouse: func(d *BuildingData) { d.Cost = d.Cost.Scale(0.75) }},

		Supers: []SFSuper{
			{Key: "barbarian_tedupa", Name: "작전", Desc: "작전", Bld: BHouse, Age: 1, Cost: Cost{F: 100}, Cool: 120,
				Kind: SupBuff, Dmg: 1.3, Radius: 7, Dur: 20, Col: hexc(0x60ff40)},
			{Key: "barbarian_zomusef", Name: "작전", Desc: "작전", Bld: BCastle, Age: 2, Cost: Cost{F: 150, G: 50}, Cool: 180,
				Kind: SupSummon, Delay: 1, Dur: 60, Count: 5, Unit: "barbarian_ard", Col: hexc(0x60ff40)},
			{Key: "barbarian_kubo", Name: "작전", Desc: "작전", Bld: BAirbase, Age: 3, Cost: Cost{G: 250}, Cool: 360,
				Kind: SupStrike, Dmg: 400, Radius: 5, Delay: 3, Count: 8, Col: hexc(0xffa030)},
		},

		Build: buildQwBarbarians,
	})
}

func buildQwBarbarians(f *SFFaction) {
	mod := "mod"
	publicRegisterUnit(f, 52205, "barbarian_vavepor", "")
	publicRegisterUnit(f, 52206, "barbarian_komalo", "")
	publicRegisterUnit(f, 52207, "barbarian_gotole", "")
	publicRegisterUnit(f, 52208, "barbarian_kamuzi", "")
	publicRegisterUnit(f, 52209, "barbarian_storm", "")
	publicRegisterUnit(f, 52210, "barbarian_bekikam", "")
	publicRegisterUnit(f, 52211, "barbarian_vekamo", "")
	publicRegisterUnit(f, 52212, "barbarian_bama", "")
	publicRegisterUnit(f, 52213, "barbarian_flash", "")
	publicRegisterUnit(f, 52214, "barbarian_kuriri", "")
	publicRegisterUnit(f, 52215, "barbarian_nidarag", "")
	publicRegisterUnit(f, 52216, "barbarian_zokelus", "")
	publicRegisterUnit(f, 52217, "barbarian_bali", "")
	publicRegisterUnit(f, 52218, "barbarian_looted", "")
	publicRegisterUnit(f, 52219, "barbarian_kunuban", "")
	publicRegisterUnit(f, 52220, "barbarian_damike", "")
	publicRegisterUnit(f, 52221, "barbarian_bofufo", "")

	publicRegisterUnit(f, 52222, "barbarian_ard", "")
	publicRegisterUnit(f, 52223, "barbarian_soduda", "")
	publicRegisterUnit(f, 52224, "barbarian_gikugo", "")
	publicRegisterUnit(f, 52225, "barbarian_takitib", "")
	publicRegisterUnit(f, 52226, "barbarian_talato", "")
	publicRegisterUnit(f, 52227, "barbarian_kiladub", "")
	publicRegisterUnit(f, 52228, "barbarian_grots", "")
	publicRegisterUnit(f, 52229, "barbarian_kusomak", "")
	publicRegisterUnit(f, 52230, "barbarian_lokezeb", "")
	publicRegisterUnit(f, 52231, "barbarian_notezir", "")
	publicRegisterUnit(f, 52232, "barbarian_wagongun", "")
	publicRegisterUnit(f, 52233, "barbarian_battlewagon", "")
	publicRegisterUnit(f, 52234, "barbarian_biteleg", "")
	publicRegisterUnit(f, 52235, "barbarian_zodovim", "")
	publicRegisterUnit(f, 52236, "barbarian_fortress", "")
	publicRegisterUnit(f, 52237, "barbarian_panopif", "")
	publicRegisterUnit(f, 52238, "barbarian_gofekag", "")
	publicRegisterUnit(f, 52239, "barbarian_rudigu", "")
	publicRegisterUnit(f, 52240, "barbarian_dimigug", "")
	publicRegisterUnit(f, 52241, "barbarian_naleme", "")
	publicRegisterUnit(f, 52242, "barbarian_befedav", "")

	f.U(SFUnit{Key: "barbarian_looted_neroku", Name: "항목", Role: RLightVeh, Bld: BSpecA, Age: 2, H: 2.1, Pow: 0.9, Src: mod, Desc: "",
		Tune: func(u *UnitData) { u.Garrison = 8 }})
	publicRegisterUnit(f, 52244, "barbarian_arm_wagon", "")
	publicRegisterUnit(f, 52245, "barbarian_arm_fortress", "")
	publicRegisterUnit(f, 52246, "barbarian_fisher", "")
	publicRegisterUnit(f, 52247, "barbarian_transport", "")
	publicRegisterUnit(f, 52248, "barbarian_trader", "")
}
