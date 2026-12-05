package main

import "strings"

const (
	kabuOrigin  = "항목"
	kabuOriginU = "항목"
)

var (
	kabuWhite  = hexc(0xe6e8ec)
	kabuRed    = hexc(0xc41e2a)
	kabuSilver = hexc(0xa9afba)
	kabuSteel  = hexc(0x6c727e)
	kabuDark   = hexc(0x262931)
	kabuGlowC  = hexc(0x5ad6ff)
	kabuMind   = hexc(0xd070ff)
)

func init() {

	sfDefine(&SFFaction{Key: "cw_panasia", Name: "진영", NameEn: "Faction", Franchise: "cw", Origin: kabuOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"항목", "", ""},
		Pal:     SFPal{Main: kabuWhite, Sec: kabuSilver, Acc: kabuRed, Metal: hexc(0xb8bec8), Glow: kabuGlowC, Dark: kabuDark},
		ProjCol: hexc(0x70d8ff), Style: "cw_panasia",
		Voice: SFVoice{Lang: "en_kabu", FX: 1},
		BldName: map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BLumber: "시설", BMining: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BStable: "시설",
			BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설", BCastle: "시설",
			BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설",
			BSpecA: "시설", BWonder: "시설", BWall: "시설", BGate: "시설",
		},
		BldDesc: map[BKind]string{
			BTownCenter: "",
			BHouse:      "",
			BLumber:     "",
			BMining:     "",
			BMill:       "",
			BFarm:       "",
			BNursery:    "",
			BDock:       "",
			BBarracks:   "",
			BStable:     "",
			BBlacksmith: "",
			BUniversity: "",
			BMarket:     "",
			BCastle:     "",
			BTower:      "",
			BDefInf:     "",
			BDefVeh:     "",
			BDefAir:     "",
			BSpecA:      "",
			BWonder:     "",
		},
		NoBld:  map[BKind]bool{BSiege: true, BAirbase: true},
		BldReq: map[BKind]BKind{BDefVeh: BBlacksmith, BSpecA: BBlacksmith},
		Build:  buildZRAEmpire,
	})
}

func kabuAb(u *SFUnit, abs ...SFAbility) *SFUnit {
	for i := range abs {
		a := abs[i]
		u.Abilities = append(u.Abilities, &a)
	}
	return u
}

func buildZRAEmpire(f *SFFaction) {
	up := "expansion"
	camp := "campaign"

	publicRegisterUnit(f, 50487, "kabu_likugun", "")
	kabuAb(publicRegisterUnit(f, 50488, "kabu_engineer", ""),
		SFAbility{Key: "kabu_capture", Desc: "", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 3, Range: 1.6, Col: kabuRed},
		SFAbility{Key: "kabu_bunker", Desc: "", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 60, Col: kabuSilver})
	kabuAb(publicRegisterUnit(f, 50489, "kabu_burst", ""),
		SFAbility{Key: "kabu_latch", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 12, Range: 1.5, Dmg: 15, Spd: 0.45, Dur: 15, Only: OnlyMech, Col: kabuGlowC, Est: true},
		SFAbility{Key: "kabu_burst_emp", Desc: "", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 2, Radius: 2, Stun: 6, Col: kabuGlowC, Est: true})
	kabuAb(publicRegisterUnit(f, 50490, "kabu_warrior", ""),
		SFAbility{Key: "kabu_sakifu", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 25, Dur: 10, Mul: 1.6, Spd: 1.5, Col: kabuRed})
	kabuAb(publicRegisterUnit(f, 50491, "kabu_lanasil", ""),
		SFAbility{Key: "kabu_misevi", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 25, Dur: 20, Mul: 1.25, Spd: 0.05, Taken: 0.45, Col: kabuSilver})
	kabuAb(publicRegisterUnit(f, 50492, "kabu_archer", ""),
		SFAbility{Key: "kabu_vizotis", Name: "항목", Kind: AbStorm, Tgt: AtGround, Cool: 30, Range: 8, Radius: 1.8, Dmg: 140, Dur: 3, Col: hexc(0xffb070), Est: true})
	publicRegisterUnit(f, 50493, "kabu_medic", "")
	kabuAb(publicRegisterUnit(f, 50494, "kabu_sibubu", ""),
		SFAbility{Key: "kabu_merikot", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 20, Dur: 10, Mul: 1.8, Spd: 1.3, Col: hexc(0xd0e0ff), Est: true},
		SFAbility{Key: "kabu_smoke", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 30, Dur: 8, Col: hexc(0xb0b0b8)},
		SFAbility{Key: "kabu_infiltrate", Desc: "", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 45, Range: 1.6, Dur: 25, Col: kabuRed, Est: true})
	kabuAb(publicRegisterUnit(f, 50495, "kabu_duvinok", ""),
		SFAbility{Key: "kabu_kanji", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 20, Range: 7, Stun: 8, Only: OnlyMech, Col: hexc(0xffe060), Est: true})

	publicRegisterUnit(f, 50496, "kabu_collector", "")
	kabuAb(publicRegisterUnit(f, 50497, "kabu_loru", ""),
		SFAbility{Key: "kabu_deploy", Desc: "", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 5, Col: kabuGlowC})
	kabuAb(f.U(SFUnit{Key: "kabu_sudden", Name: "항목", Role: RLightVeh, Bld: BStable, H: 2.2, Hover: true,
		Tune: func(u *UnitData) { u.Atk, u.Attacks, u.Garrison = 0, nil, 5 },
		Desc: "", Note: ""}),
		SFAbility{Key: "kabu_disguise", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 3, Col: kabuSilver, Est: true})
	kabuAb(publicRegisterUnit(f, 50499, "kabu_rulamu", ""),
		SFAbility{Key: "kabu_totizap", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 30, Dur: 10, Taken: 0.5, Spd: 0.8, Col: kabuGlowC, Est: true})
	kabuAb(publicRegisterUnit(f, 50500, "kabu_striker", ""),
		kabuMorphAb("kabu_to_chopper", "항목", "kabu_chopper"))
	kabuAb(publicRegisterUnit(f, 50501, "kabu_chopper", ""),
		kabuMorphAb("kabu_to_striker", "항목", "kabu_striker"))
	kabuAb(publicRegisterUnit(f, 50502, "kabu_keteki", ""),
		kabuMorphAb("kabu_to_jet", "항목", "kabu_pesinu"))
	kabuAb(publicRegisterUnit(f, 50503, "kabu_pesinu", ""),
		kabuMorphAb("kabu_to_mecha", "항목", "kabu_keteki"))
	kabuAb(publicRegisterUnit(f, 50504, "kabu_nekisu", ""),
		SFAbility{Key: "kabu_dasifad", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 25, Radius: 2.4, Dmg: 90, Push: 1.2, Col: hexc(0xff7050), Est: true})
	kabuAb(publicRegisterUnit(f, 50505, "kabu_pudi", ""),
		SFAbility{Key: "kabu_bullrush", Desc: "", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 25, Range: 7, Radius: 1.3, Dmg: 120, Push: 2, Col: hexc(0xff8040)})
	kabuAb(publicRegisterUnit(f, 50506, "kabu_fagupaz", ""),
		SFAbility{Key: "kabu_ratunum", Desc: "", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 30, Range: 12, Radius: 0.9, Dmg: 260, Col: hexc(0x70e0ff), Est: true})

	kabuAb(publicRegisterUnit(f, 50507, "kabu_niza", ""),
		SFAbility{Key: "kabu_final_assault", Desc: "", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Cool: 5, Range: 6, Dmg: 380, Col: kabuRed})
	kabuAb(publicRegisterUnit(f, 50508, "kabu_dugiru", ""),
		kabuMorphAb("kabu_to_bezaba", "항목", "kabu_bezaba"))
	kabuAb(publicRegisterUnit(f, 50509, "kabu_bezaba", ""),
		kabuMorphAb("kabu_to_dugiru", "항목", "kabu_dugiru"))
	kabuAb(publicRegisterUnit(f, 50510, "kabu_nisalal", ""),
		SFAbility{Key: "kabu_torpedo_spread", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 25, Range: 11, Radius: 2.2, Dmg: 220, Col: hexc(0x80d0ff), Est: true})
	kabuAb(publicRegisterUnit(f, 50511, "kabu_batite", ""),
		SFAbility{Key: "kabu_ram", Desc: "", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 30, Range: 8, Radius: 1.6, Dmg: 300, Push: 1.5, Col: kabuRed})
	kabuAb(publicRegisterUnit(f, 50512, "kabu_giga", ""),
		kabuMorphAb("kabu_to_giga_air", "항목", "kabu_giga_air"))
	kabuAb(publicRegisterUnit(f, 50513, "kabu_giga_air", ""),
		kabuMorphAb("kabu_to_giga_sea", "항목", "kabu_giga"))
	publicRegisterUnit(f, 50514, "kabu_vapove", "")
	publicRegisterUnit(f, 50515, "kabu_fisher", "")

	publicRegisterUnit(f, 50516, "kabu_cargo", "")

	kabuAb(publicRegisterUnit(f, 50517, "kabu_mapugu", ""),
		SFAbility{Key: "kabu_teloned", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 30, Radius: 4, Dmg: 400, Only: OnlyBio, Col: kabuMind},
		SFAbility{Key: "kabu_lufozod", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 12, Range: 8, Dmg: 180, Stun: 3, Only: OnlyMech, Col: kabuMind, Est: true},
		SFAbility{Key: "kabu_tavemon", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 40, Dur: 10, Taken: 0.3, Col: kabuMind, Est: true})
	publicRegisterUnit(f, 50518, "kabu_gigoko", "")
	kabuAb(publicRegisterUnit(f, 50519, "kabu_executioner", ""),
		SFAbility{Key: "kabu_omega_shock", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 30, Radius: 4.5, Dmg: 320, Stun: 2, Bld: true, Col: hexc(0x9ad8ff)})

	for _, su := range f.Units {
		game := kabuOrigin
		switch su.Src {
		case up:
			game = kabuOriginU
		case camp:
			game = kabuOrigin + "항목"
		}
		if strings.Contains(su.Note, "게임용 추가") {
			continue
		}
		if su.Note != "" {
			su.Note = game + " · " + su.Note + ""
		} else {
			su.Note = game + ""
		}
	}
}
