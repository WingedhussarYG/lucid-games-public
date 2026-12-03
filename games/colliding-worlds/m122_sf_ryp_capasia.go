package main

func init() {
	sfDefine(&SFFaction{Key: "capasia", Name: "진영", NameEn: "Faction", Franchise: "ryp", Origin: "세계관",
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: hexc(0x3f6e4a), Sec: hexc(0x6f7f8c), Acc: hexc(0xcdd2d0), Metal: hexc(0x8c98a6), Glow: hexc(0x8ad0ff), Dark: hexc(0x1f2e24)},
		ProjCol: hexc(0x9ad8ff), Style: "ryp_capasia",
		Voice: SFVoice{Lang: "en_house", FX: 1},
		BldName: map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설", BFarm: "시설",
			BDock: "시설", BBarracks: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설", BMarket: "시설",
			BCastle: "시설", BUniversity: "시설", BBlacksmith: "시설", BTower: "시설", BWonder: "시설",
			BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BSpecA: "시설", BWall: "시설", BGate: "시설",
		},
		BldDesc: map[BKind]string{
			BTownCenter: "",
			BHouse:      "",
			BMining:     "",
			BLumber:     "",
			BMill:       "",
			BFarm:       "",
			BBarracks:   "",
			BStable:     "",
			BSiege:      "",
			BAirbase:    "",
			BMarket:     "",
			BCastle:     "",
			BUniversity: "",
			BWonder:     "",
			BSpecA:      "",
		},
		NoBld: map[BKind]bool{BNursery: true},
		Build: buildCapasia,
	})
}

func buildCapasia(f *SFFaction) {

	publicRegisterUnit(f, 50132, "cap_engineer", "")
	publicRegisterUnit(f, 50133, "cap_scout", "")

	publicRegisterUnit(f, 50134, "cap_light_inf", "inf")
	publicRegisterUnit(f, 50135, "cap_light_inf2", "inf")
	publicRegisterUnit(f, 50136, "cap_sniper", "")
	publicRegisterUnit(f, 50137, "cap_kindjal", "")

	publicRegisterUnit(f, 50138, "cap_kizunal", "")
	publicRegisterUnit(f, 50139, "cap_nofamuk", "")
	publicRegisterUnit(f, 50140, "cap_apc", "")
	publicRegisterUnit(f, 50141, "cap_repair", "")
	publicRegisterUnit(f, 50142, "cap_tenosuv", "")
	publicRegisterUnit(f, 50143, "cap_sonic", "")
	publicRegisterUnit(f, 50144, "cap_harvester", "")
	publicRegisterUnit(f, 50145, "cap_loru", "")

	publicRegisterUnit(f, 50146, "cap_drone", "")
	publicRegisterUnit(f, 50147, "cap_nipemu", "")
	publicRegisterUnit(f, 50148, "cap_netikel", "netikel")
	publicRegisterUnit(f, 50149, "cap_netikel2", "netikel")

	publicRegisterUnit(f, 50150, "cap_gibi", "")
	publicRegisterUnit(f, 50151, "cap_muzobi", "")
	publicRegisterUnit(f, 50152, "cap_begomak", "")
	publicRegisterUnit(f, 50153, "cap_suruso", "")
	publicRegisterUnit(f, 50154, "cap_gurney", "")

	publicRegisterUnit(f, 50155, "cap_stp_trooper", "")
	publicRegisterUnit(f, 50156, "cap_stp_ranger", "")
	publicRegisterUnit(f, 50157, "cap_stp_heavy", "")
	publicRegisterUnit(f, 50158, "cap_stp_drone", "")
	publicRegisterUnit(f, 50159, "cap_stp_warden", "")
	publicRegisterUnit(f, 50160, "cap_stp_hawk", "")
	publicRegisterUnit(f, 50161, "cap_stp_nipemu", "")
	publicRegisterUnit(f, 50162, "cap_stp_kraken", "")

	publicRegisterUnit(f, 50163, "cap_fisher", "")
	publicRegisterUnit(f, 50164, "cap_barge", "")
	publicRegisterUnit(f, 50165, "cap_trader", "")
}

const (
	rypHawk = iota
	rypGriffin
	rypLion
	rypLionP
)
