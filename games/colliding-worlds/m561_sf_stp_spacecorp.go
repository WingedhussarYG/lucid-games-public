package main

var (
	tfB1     = hexc(0xc8b48a)
	tfTan    = hexc(0xa88b5e)
	tfBrown  = hexc(0x5a4030)
	tfRust   = hexc(0x9a4a2a)
	tfBronze = hexc(0x8a6a44)
	tfLight  = hexc(0xffc040)
	tfDark   = hexc(0x2e2620)
)

func init() {
	sfDefine(&SFFaction{Key: "spacecorp", Name: "진영", NameEn: "Faction", Franchise: "stp", Origin: qsBOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: hexc(0xb09060), Sec: hexc(0x7a5a3a), Acc: tfRust, Metal: hexc(0x9a8a74), Glow: tfLight, Dark: tfDark},
		ProjCol: hexc(0xff3020), Style: "stp_spacecorp",
		Voice:   SFVoice{Lang: "autom", FX: 2},
		BldName: qsBBldNames(map[BKind]string{BMonastery: "시설", BWonder: "시설"}),
		BldDesc: qsBBldDescs(map[BKind]string{
			BTownCenter: "시설",
			BMonastery:  "시설",
			BCastle:     "시설",
			BWonder:     "시설",
		}),
		Build: buildTradeFed,
	})
}

func buildTradeFed(f *SFFaction) {
	ex := "expansion"

	publicRegisterUnit(f, 51565, "spc_worker", "")
	publicRegisterUnit(f, 51566, "spc_repair", "")
	qsRPower(publicRegisterUnit(f, 51567, "spc_power", ""))
	publicRegisterUnit(f, 51568, "spc_b1beta", "spc_b1")
	publicRegisterUnit(f, 51569, "spc_b1", "spc_b1")
	publicRegisterUnit(f, 51570, "spc_b1heavy", "spc_b1")
	publicRegisterUnit(f, 51571, "spc_b1rep", "spc_b1")
	publicRegisterUnit(f, 51572, "spc_beetle", "")
	publicRegisterUnit(f, 51573, "spc_grenade", "")
	publicRegisterUnit(f, 51574, "spc_aa", "spc_aa")
	publicRegisterUnit(f, 51575, "spc_aa2", "spc_aa")
	publicRegisterUnit(f, 51576, "spc_scout", "")
	publicRegisterUnit(f, 51577, "spc_stap", "spc_stap")
	publicRegisterUnit(f, 51578, "spc_stap2", "spc_stap")
	publicRegisterUnit(f, 51579, "spc_paka", "spc_paka")
	publicRegisterUnit(f, 51580, "spc_paka2", "spc_paka")
	publicRegisterUnit(f, 51581, "spc_bopu", "spc_bopu")
	publicRegisterUnit(f, 51582, "spc_bopu2", "spc_bopu")
	publicRegisterUnit(f, 51583, "spc_art", "spc_art")
	publicRegisterUnit(f, 51584, "spc_art2", "spc_art")
	publicRegisterUnit(f, 51585, "spc_dabuno", "spc_dabuno")
	publicRegisterUnit(f, 51586, "spc_dabuno2", "spc_dabuno")
	publicRegisterUnit(f, 51587, "spc_pummel", "spc_rizi")
	publicRegisterUnit(f, 51588, "spc_pummel2", "spc_rizi")
	qsRDecimator(publicRegisterUnit(f, 51589, "spc_decimator", ""))
	publicRegisterUnit(f, 51590, "spc_tipilo", "spc_liti")
	publicRegisterUnit(f, 51591, "spc_tipilo2", "spc_liti")
	publicRegisterUnit(f, 51592, "spc_tipilo3", "spc_liti")
	publicRegisterUnit(f, 51593, "spc_bomber", "spc_bomb")
	publicRegisterUnit(f, 51594, "spc_bomber2", "spc_bomb")
	publicRegisterUnit(f, 51595, "spc_bomber3", "spc_bomb")
	publicRegisterUnit(f, 51596, "spc_lander", "")
	publicRegisterUnit(f, 51597, "spc_trawler", "")
	publicRegisterUnit(f, 51598, "spc_frigate", "spc_frig")
	publicRegisterUnit(f, 51599, "spc_frigate2", "spc_frig")
	publicRegisterUnit(f, 51600, "spc_frigate3", "spc_frig")
	publicRegisterUnit(f, 51601, "spc_destroyer", "spc_dest")
	publicRegisterUnit(f, 51602, "spc_destroyer2", "spc_dest")
	publicRegisterUnit(f, 51603, "spc_cruiser", "spc_cru")
	publicRegisterUnit(f, 51604, "spc_cruiser2", "spc_cru")
	publicRegisterUnit(f, 51605, "spc_aaship", "spc_aas")
	publicRegisterUnit(f, 51606, "spc_aaship2", "spc_aas")
	publicRegisterUnit(f, 51607, "spc_transport", "")
	publicRegisterUnit(f, 51608, "spc_bounty", "")
	publicRegisterUnit(f, 51609, "spc_cannon", "")
	f.U(SFUnit{Key: "spc_fasipat", Name: "항목", Role: RCapital, Bld: BCastle, Age: 3, H: 6, Src: ex, Tune: func(u *UnitData) { u.AA = 0 },
		Desc: "", Note: ""})
	publicRegisterUnit(f, 51611, "spc_apprentice", "spc_oracleguard")
	publicRegisterUnit(f, 51612, "spc_bebunas", "spc_oracleguard")
	publicRegisterUnit(f, 51613, "spc_magotig", "")
	publicRegisterUnit(f, 51614, "spc_cargo", "")
	publicRegisterUnit(f, 51615, "spc_fanafad", "spc_rago")
	publicRegisterUnit(f, 51616, "spc_fanafad2", "spc_rago")
	publicRegisterUnit(f, 51617, "spc_gunray", "")

}
