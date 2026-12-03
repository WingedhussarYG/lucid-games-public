package main

var (
	nabTunic   = hexc(0x3866b0)
	nabLeather = hexc(0x6e4628)
	nabSkin    = hexc(0xe0b090)
	nabCream   = hexc(0xeae2cc)
	nabBlue    = hexc(0x2f5fa8)
	nabGold    = hexc(0xd8aa3a)
	nabChrome  = hexc(0xd4dae0)
	nabYellow  = hexc(0xeec428)
	nabTeal    = hexc(0x5e9c8c)
	nabGreen   = hexc(0xb8ff50)
)

func init() {
	sfDefine(&SFFaction{Key: "gavin", Name: "진영", NameEn: "Faction", Franchise: "stp", Origin: qsBOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: hexc(0xeae6dc), Sec: nabBlue, Acc: nabGold, Metal: nabChrome, Glow: hexc(0xa8f0ff), Dark: hexc(0x28344c)},
		ProjCol: hexc(0xc0ff40), Style: "stp_gavin",
		Voice:   SFVoice{Lang: "en_noble", FX: 1},
		BldName: qsBBldNames(map[BKind]string{BWonder: "시설"}),
		BldDesc: qsBBldDescs(map[BKind]string{
			BTownCenter: "시설",
			BCastle:     "시설",
			BWonder:     "시설",
		}),
		Build: buildGavin,
	})
}

func buildGavin(f *SFFaction) {
	ex := "expansion"
	publicRegisterUnit(f, 51230, "gvn_worker", "")
	publicRegisterUnit(f, 51231, "gvn_medic", "")
	qsRPower(publicRegisterUnit(f, 51232, "gvn_power", ""))
	publicRegisterUnit(f, 51233, "gvn_recruit", "gvn_trooper")
	publicRegisterUnit(f, 51234, "gvn_trooper", "gvn_trooper")
	publicRegisterUnit(f, 51235, "gvn_mapuler", "gvn_trooper")
	publicRegisterUnit(f, 51236, "gvn_zifavap", "gvn_trooper")
	publicRegisterUnit(f, 51237, "gvn_tusk", "gvn_mount")
	publicRegisterUnit(f, 51238, "gvn_tusk2", "gvn_mount")
	publicRegisterUnit(f, 51239, "gvn_tusk3", "gvn_mount")
	publicRegisterUnit(f, 51240, "gvn_grenade", "")
	publicRegisterUnit(f, 51241, "gvn_aa", "gvn_aa")
	publicRegisterUnit(f, 51242, "gvn_aa2", "gvn_aa")
	publicRegisterUnit(f, 51243, "gvn_flash", "")
	publicRegisterUnit(f, 51244, "gvn_lupu", "gvn_lupu")
	publicRegisterUnit(f, 51245, "gvn_lupu2", "gvn_lupu")
	publicRegisterUnit(f, 51246, "gvn_champion", "gvn_champ")
	publicRegisterUnit(f, 51247, "gvn_champion2", "gvn_champ")
	publicRegisterUnit(f, 51248, "gvn_steadfast", "gvn_stead")
	publicRegisterUnit(f, 51249, "gvn_steadfast2", "gvn_stead")
	publicRegisterUnit(f, 51250, "gvn_catapult", "gvn_cat")
	publicRegisterUnit(f, 51251, "gvn_catapult2", "gvn_cat")
	publicRegisterUnit(f, 51252, "gvn_dibe", "gvn_dibe")
	publicRegisterUnit(f, 51253, "gvn_dibe2", "gvn_dibe")
	publicRegisterUnit(f, 51254, "gvn_pummel", "gvn_rizi")
	publicRegisterUnit(f, 51255, "gvn_pummel2", "gvn_rizi")
	qsRDecimator(publicRegisterUnit(f, 51256, "gvn_decimator", ""))
	publicRegisterUnit(f, 51257, "gvn_n1l", "gvn_n1")
	publicRegisterUnit(f, 51258, "gvn_n1", "gvn_n1")
	publicRegisterUnit(f, 51259, "gvn_n1a", "gvn_n1")
	publicRegisterUnit(f, 51260, "gvn_bomber", "gvn_bomb")
	publicRegisterUnit(f, 51261, "gvn_bomber2", "gvn_bomb")
	publicRegisterUnit(f, 51262, "gvn_bomber3", "gvn_bomb")
	publicRegisterUnit(f, 51263, "gvn_lifter", "")
	publicRegisterUnit(f, 51264, "gvn_trawler", "")
	publicRegisterUnit(f, 51265, "gvn_frigate", "gvn_frig")
	publicRegisterUnit(f, 51266, "gvn_frigate2", "gvn_frig")
	publicRegisterUnit(f, 51267, "gvn_frigate3", "gvn_frig")
	publicRegisterUnit(f, 51268, "gvn_destroyer", "gvn_dest")
	publicRegisterUnit(f, 51269, "gvn_destroyer2", "gvn_dest")
	publicRegisterUnit(f, 51270, "gvn_cruiser", "gvn_cru")
	publicRegisterUnit(f, 51271, "gvn_cruiser2", "gvn_cru")
	publicRegisterUnit(f, 51272, "gvn_aaship", "gvn_aas")
	publicRegisterUnit(f, 51273, "gvn_aaship2", "gvn_aas")
	publicRegisterUnit(f, 51274, "gvn_transport", "")
	publicRegisterUnit(f, 51275, "gvn_bounty", "")
	publicRegisterUnit(f, 51276, "gvn_cannon", "")
	f.U(SFUnit{Key: "gvn_fasipat", Name: "항목", Role: RCapital, Bld: BCastle, Age: 3, H: 6, Src: ex, Tune: func(u *UnitData) { u.AA = 0 },
		Desc: "", Note: ""})
	publicRegisterUnit(f, 51278, "gvn_rizosa", "gvn_duelist")
	publicRegisterUnit(f, 51279, "gvn_knight", "gvn_duelist")
	publicRegisterUnit(f, 51280, "gvn_master", "")
	publicRegisterUnit(f, 51281, "gvn_cargo", "")
	publicRegisterUnit(f, 51282, "gvn_crusader", "gvn_crus")
	publicRegisterUnit(f, 51283, "gvn_crusader2", "gvn_crus")
	publicRegisterUnit(f, 51284, "gvn_musoga", "")
}
