package main

var (
	wokFur    = hexc(0x7a5a3a)
	wokFurD   = hexc(0x5a4028)
	wokWood   = hexc(0x7a5432)
	wokWoodD  = hexc(0x553820)
	wokLeaf   = hexc(0x4e6e3a)
	wokMetal  = hexc(0x8a8a80)
	wokSilver = hexc(0xb8bcc0)
	wokOrange = hexc(0xffa040)
)

func init() {
	sfDefine(&SFFaction{Key: "yamin", Name: "진영", NameEn: "Faction", Franchise: "stp", Origin: qsBOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"항목", "", "항목"},
		Pal:     SFPal{Main: wokWood, Sec: wokLeaf, Acc: hexc(0xc89a50), Metal: wokMetal, Glow: wokOrange, Dark: hexc(0x3a2818)},
		ProjCol: hexc(0xff8020), Style: "stp_yaminfolk",
		Voice:   SFVoice{Lang: "yaminfolk", FX: 3},
		BldName: qsBBldNames(map[BKind]string{BWonder: "시설"}),
		BldDesc: qsBBldDescs(map[BKind]string{
			BTownCenter: "시설",
			BCastle:     "시설",
			BWonder:     "시설",
		}),
		Build: buildYamin,
	})
}

func buildYamin(f *SFFaction) {
	ex := "expansion"

	publicRegisterUnit(f, 51618, "yam_worker", "")
	publicRegisterUnit(f, 51619, "yam_medic", "")
	qsRPower(publicRegisterUnit(f, 51620, "yam_power", ""))
	publicRegisterUnit(f, 51621, "yam_recruit", "yam_trooper")
	publicRegisterUnit(f, 51622, "yam_trooper", "yam_trooper")
	publicRegisterUnit(f, 51623, "yam_mapuler", "yam_trooper")
	publicRegisterUnit(f, 51624, "yam_zifavap", "yam_trooper")
	publicRegisterUnit(f, 51625, "yam_dragon", "yam_dragon")
	publicRegisterUnit(f, 51626, "yam_dragon2", "yam_dragon")
	publicRegisterUnit(f, 51627, "yam_dragon3", "yam_dragon")
	publicRegisterUnit(f, 51628, "yam_grenade", "")
	publicRegisterUnit(f, 51629, "yam_aa", "yam_aa")
	publicRegisterUnit(f, 51630, "yam_aa2", "yam_aa")
	publicRegisterUnit(f, 51631, "yam_togiduk", "")
	publicRegisterUnit(f, 51632, "yam_sentinel", "yam_sent")
	publicRegisterUnit(f, 51633, "yam_sentinel2", "yam_sent")
	publicRegisterUnit(f, 51634, "yam_kas", "yam_kas")
	publicRegisterUnit(f, 51635, "yam_kas2", "yam_kas")
	publicRegisterUnit(f, 51636, "yam_scythe", "yam_scythe")
	publicRegisterUnit(f, 51637, "yam_scythe2", "yam_scythe")
	publicRegisterUnit(f, 51638, "yam_catapult", "yam_cat")
	publicRegisterUnit(f, 51639, "yam_catapult2", "yam_cat")
	publicRegisterUnit(f, 51640, "yam_torpedo", "yam_zafu")
	publicRegisterUnit(f, 51641, "yam_torpedo2", "yam_zafu")
	publicRegisterUnit(f, 51642, "yam_pummel", "yam_rizi")
	publicRegisterUnit(f, 51643, "yam_pummel2", "yam_rizi")
	qsRDecimator(publicRegisterUnit(f, 51644, "yam_decimator", ""))
	publicRegisterUnit(f, 51645, "yam_blade", "yam_blade")
	publicRegisterUnit(f, 51646, "yam_blade2", "yam_blade")
	publicRegisterUnit(f, 51647, "yam_blade3", "yam_blade")
	publicRegisterUnit(f, 51648, "yam_bomber", "yam_bomb")
	publicRegisterUnit(f, 51649, "yam_bomber2", "yam_bomb")
	publicRegisterUnit(f, 51650, "yam_bomber3", "yam_bomb")
	publicRegisterUnit(f, 51651, "yam_mover", "")
	publicRegisterUnit(f, 51652, "yam_aqua", "")
	publicRegisterUnit(f, 51653, "yam_frigate", "yam_frig")
	publicRegisterUnit(f, 51654, "yam_frigate2", "yam_frig")
	publicRegisterUnit(f, 51655, "yam_frigate3", "yam_frig")
	publicRegisterUnit(f, 51656, "yam_destroyer", "yam_dest")
	publicRegisterUnit(f, 51657, "yam_destroyer2", "yam_dest")
	publicRegisterUnit(f, 51658, "yam_cruiser", "yam_cru")
	publicRegisterUnit(f, 51659, "yam_cruiser2", "yam_cru")
	publicRegisterUnit(f, 51660, "yam_aaship", "yam_aas")
	publicRegisterUnit(f, 51661, "yam_aaship2", "yam_aas")
	publicRegisterUnit(f, 51662, "yam_transport", "")
	publicRegisterUnit(f, 51663, "yam_bounty", "")
	publicRegisterUnit(f, 51664, "yam_cannon", "")
	f.U(SFUnit{Key: "yam_fasipat", Name: "항목", Role: RCapital, Bld: BCastle, Age: 3, H: 6, Src: ex, Tune: func(u *UnitData) { u.AA = 0 },
		Desc: "", Note: ""})
	publicRegisterUnit(f, 51666, "yam_rizosa", "yam_duelist")
	publicRegisterUnit(f, 51667, "yam_knight", "yam_duelist")
	publicRegisterUnit(f, 51668, "yam_master", "")
	publicRegisterUnit(f, 51669, "yam_cargo", "")
	publicRegisterUnit(f, 51670, "yam_berserker", "yam_rapu")
	publicRegisterUnit(f, 51671, "yam_berserker2", "yam_rapu")
	publicRegisterUnit(f, 51672, "yam_divimad", "")
}
