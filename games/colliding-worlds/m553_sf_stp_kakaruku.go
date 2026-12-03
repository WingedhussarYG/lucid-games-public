package main

var (
	gunSkin    = hexc(0xd29a5e)
	gunLeather = hexc(0x6e4a2c)
	gunCloth   = hexc(0x7a6040)
	gunBlue    = hexc(0x40a8ff)
	gunShell   = hexc(0xb8a8c8)
	gunOrange  = hexc(0xe08a3c)
	gunWood    = hexc(0x6a4a2a)
	gunBubble  = hexc(0x9ad8f0)
)

func init() {
	sfDefine(&SFFaction{Key: "kakaruku", Name: "진영", NameEn: "Faction", Franchise: "stp", Origin: qsBOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", "항목"},
		Pal:     SFPal{Main: hexc(0x7aa070), Sec: hexc(0x5a8ab8), Acc: hexc(0xd8b080), Metal: hexc(0xa8b8b0), Glow: gunBlue, Dark: hexc(0x2a3a30)},
		ProjCol: hexc(0x40a0ff), Style: "stp_kakaru",
		Voice:   SFVoice{Lang: "kakaru", FX: 8},
		BldName: qsBBldNames(map[BKind]string{BStable: "시설", BWonder: "시설"}),
		BldDesc: qsBBldDescs(map[BKind]string{
			BTownCenter: "시설",
			BStable:     "시설",
			BCastle:     "시설",
			BWonder:     "시설",
		}),
		Build: buildKakaruku,
	})
}

func buildKakaruku(f *SFFaction) {
	ex := "expansion"

	publicRegisterUnit(f, 51175, "kkr_worker", "")
	publicRegisterUnit(f, 51176, "kkr_medic", "")
	qsRPower(publicRegisterUnit(f, 51177, "kkr_power", ""))
	publicRegisterUnit(f, 51178, "kkr_recruit", "kkr_trooper")
	publicRegisterUnit(f, 51179, "kkr_trooper", "kkr_trooper")
	publicRegisterUnit(f, 51180, "kkr_mapuler", "kkr_trooper")
	publicRegisterUnit(f, 51181, "kkr_zifavap", "kkr_trooper")
	publicRegisterUnit(f, 51182, "kkr_sadasi", "kkr_sadasi")
	publicRegisterUnit(f, 51183, "kkr_sadasi2", "kkr_sadasi")
	publicRegisterUnit(f, 51184, "kkr_sadasi3", "kkr_sadasi")
	publicRegisterUnit(f, 51185, "kkr_linenu", "")
	publicRegisterUnit(f, 51186, "kkr_aa", "kkr_aa")
	publicRegisterUnit(f, 51187, "kkr_aa2", "kkr_aa")
	publicRegisterUnit(f, 51188, "kkr_scout", "")
	publicRegisterUnit(f, 51189, "kkr_cav", "kkr_cav")
	publicRegisterUnit(f, 51190, "kkr_cav2", "kkr_cav")
	publicRegisterUnit(f, 51191, "kkr_tekina", "kkr_tekina")
	publicRegisterUnit(f, 51192, "kkr_tekina2", "kkr_tekina")
	publicRegisterUnit(f, 51193, "kkr_badola", "kkr_badola")
	publicRegisterUnit(f, 51194, "kkr_badola2", "kkr_badola")
	publicRegisterUnit(f, 51195, "kkr_catapult", "kkr_cat")
	publicRegisterUnit(f, 51196, "kkr_catapult2", "kkr_cat")
	publicRegisterUnit(f, 51197, "kkr_gatara", "kkr_roro")
	publicRegisterUnit(f, 51198, "kkr_gatara2", "kkr_roro")
	publicRegisterUnit(f, 51199, "kkr_dinomuv", "kkr_gofi")
	publicRegisterUnit(f, 51200, "kkr_dinomuv2", "kkr_gofi")
	qsRDecimator(publicRegisterUnit(f, 51201, "kkr_decimator", ""))
	publicRegisterUnit(f, 51202, "kkr_fighter", "kkr_luvo")
	publicRegisterUnit(f, 51203, "kkr_fighter2", "kkr_luvo")
	publicRegisterUnit(f, 51204, "kkr_fighter3", "kkr_luvo")
	publicRegisterUnit(f, 51205, "kkr_bomber", "kkr_bomb")
	publicRegisterUnit(f, 51206, "kkr_bomber2", "kkr_bomb")
	publicRegisterUnit(f, 51207, "kkr_bomber3", "kkr_bomb")
	publicRegisterUnit(f, 51208, "kkr_flop", "")
	publicRegisterUnit(f, 51209, "kkr_trawler", "")
	publicRegisterUnit(f, 51210, "kkr_bongo", "kkr_bongo")
	publicRegisterUnit(f, 51211, "kkr_bongo2", "kkr_bongo")
	publicRegisterUnit(f, 51212, "kkr_bongo3", "kkr_bongo")
	publicRegisterUnit(f, 51213, "kkr_rizudi", "kkr_rizudi")
	publicRegisterUnit(f, 51214, "kkr_rizudi2", "kkr_rizudi")
	publicRegisterUnit(f, 51215, "kkr_behemoth", "kkr_giba")
	publicRegisterUnit(f, 51216, "kkr_behemoth2", "kkr_giba")
	publicRegisterUnit(f, 51217, "kkr_valatun", "kkr_kugu")
	publicRegisterUnit(f, 51218, "kkr_valatun2", "kkr_kugu")
	publicRegisterUnit(f, 51219, "kkr_transport", "")
	publicRegisterUnit(f, 51220, "kkr_bounty", "")
	publicRegisterUnit(f, 51221, "kkr_cannon", "")
	f.U(SFUnit{Key: "kkr_fasipat", Name: "항목", Role: RCapital, Bld: BCastle, Age: 3, H: 6, Proj: 11, Src: ex, Tune: func(u *UnitData) { u.AA = 0 },
		Desc: "", Note: ""})
	publicRegisterUnit(f, 51223, "kkr_rizosa", "kkr_duelist")
	publicRegisterUnit(f, 51224, "kkr_knight", "kkr_duelist")
	publicRegisterUnit(f, 51225, "kkr_master", "")
	publicRegisterUnit(f, 51226, "kkr_cargo", "")
	publicRegisterUnit(f, 51227, "kkr_shield", "kkr_shield")
	publicRegisterUnit(f, 51228, "kkr_shield2", "kkr_shield")
	publicRegisterUnit(f, 51229, "kkr_tufi", "")
}
