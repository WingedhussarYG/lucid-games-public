package main

import "strings"

type abDef = SFAbility

var g7Abil = func() map[string][]SFAbility {
	m := map[string][]SFAbility{}
	add := func(keys string, abs ...SFAbility) {
		for _, k := range strings.Fields(keys) {
			m[k] = append(m[k], abs...)
		}
	}
	g7SC(add)
	g7BDAC(add)
	g7Ffr(add)
	g7Ryp(add)
	g7QS(add)
	g7QW(add)
	return m
}()

func sfG7Assign() {
	abByUID = map[int][]*SFAbility{}
	seen := map[string]bool{}
	for _, f := range sfDefs {
		for _, su := range f.Units {
			for i := range g7Abil[su.Key] {
				a := g7Abil[su.Key][i]
				su.Abilities = append(su.Abilities, &a)
			}
			if len(g7Abil[su.Key]) > 0 {
				seen[su.Key] = true
			}
			if len(su.Abilities) > 0 && su.U != nil {
				abByUID[su.ID] = su.Abilities
			}
		}
	}

}

var (
	abcMind           = hexc(0x6aa8ff)
	abcVoid           = hexc(0xa070ff)
	abcStillness      = hexc(0x9ae6ff)
	abcKabilavanguard = hexc(0x9ad040)
	abcEMP            = hexc(0x60d8ff)
	abcHeal           = hexc(0x70ff90)
	abcGold           = hexc(0xffd070)
	abcRed            = hexc(0xff4a3a)
	abcForce          = hexc(0x8cc8ff)
	abcOracleguard    = hexc(0xb88cff)
	abcRift           = hexc(0xc060ff)
	abcDuva           = hexc(0x40ff70)
	abcBarbarian      = hexc(0x70ff40)
	abcFire           = hexc(0xff7a30)
	abcBuluna         = hexc(0x40c8ff)
	abcLigi           = hexc(0x80ff40)
	abcKabilareap     = hexc(0x50ffd0)
	abcSive           = hexc(0xc080ff)
	abcBlightform     = hexc(0xc8d070)
	abcCloak          = hexc(0x9ad8ff)
)

func g7SC(add func(string, ...SFAbility)) {
	storm := abDef{Key: "nerve_squall", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 75, Cool: 2, Range: 9, Radius: 1.5, Dmg: 80, Dur: 2.85, Col: abcMind}
	feedback := abDef{Key: "feedback", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 50, Cool: 1, Range: 10, Drain: 200, PerE: 0.5, Only: OnlyEnergy, Col: abcMind}
	bavoru := abDef{Key: "bavoru", Name: "항목", Kind: AbMorph, Tgt: AtSelf, Cool: 1, Unit: "irk_bavoru", Count: 2, Col: abcMind, Est: true}
	add("irk_sage_warden", storm, feedback, bavoru)

	fbDark := feedback
	fbDark.PerE, fbDark.Orig = 1, "세계관"
	mc := abDef{Key: "will_seize", Name: "항목", Kind: AbControl, Tgt: AtEnemy, Energy: 150, Cool: 3, Range: 8, Col: abcVoid}
	maelstrom := abDef{Key: "maelstrom", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 100, Cool: 3, Range: 10, Radius: 1.6, Stun: 5, Only: OnlyBio, Col: abcVoid, Est: true}
	add("irk_shade_luminar", mc, fbDark, maelstrom)
	add("irk_ludivek", mc, feedback)

	stormT := storm
	stormT.Dmg, stormT.Radius, stormT.Orig = 110, 1.8, "세계관"
	add("irk_velisar", stormT, feedback)
	add("irk_venupud",
		abDef{Key: "mind_orb", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 50, Cool: 2, Range: 9, Radius: 1.6, Dmg: 60, Col: hexc(0xff4060), Est: true},
		abDef{Key: "mind_blast", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 75, Cool: 2, Range: 7, Dmg: 120, Col: hexc(0xff4060), Est: true})
	cloakDT := abDef{Key: "perma_cloak", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Passive: true, Col: abcVoid}
	stride := abDef{Key: "shadow_stride", Name: "항목", Kind: AbBlink, Tgt: AtGround, Cool: 14, Range: 8, Col: abcVoid}
	add("irk_shade_warden irk_vindicator irk_shadow_guard irk_merakov", cloakDT, stride)
	add("irk_blood_hunter", cloakDT, stride,
		abDef{Key: "void_stillness", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 20, Range: 6, Stun: 5, Col: abcVoid, Est: true})
	add("irk_null_warden", stride,
		abDef{Key: "void_mend", Name: "항목", Kind: AbHeal, Tgt: AtSelf, Cool: 40, Dmg: 120, Col: abcVoid, Est: true})

	add("irk_warder",
		abDef{Key: "guardian_shield", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 75, Cool: 2, Radius: 4.5, Dur: 8, Taken: 0.75, Col: abcMind})
	stillness := abDef{Key: "still_field", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 100, Cool: 3, Range: 9, Radius: 2, Stun: 10, Taken: 0.05, Dur: 10, Col: abcStillness}
	add("irk_seer",
		abDef{Key: "revelation", Name: "항목", Kind: AbReveal, Tgt: AtGround, Energy: 25, Cool: 1, Range: 9, Radius: 4, Dur: 20, Col: abcMind},
		abDef{Key: "still_totem", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 50, Cool: 3, Range: 6, Radius: 1.5, Stun: 6, Col: abcStillness, Est: true})
	recallM := abDef{Key: "mass_recall", Name: "항목", Kind: AbRecall, Tgt: AtGround, Cool: 120, Range: 999, Radius: 6.5, Col: abcMind}
	add("irk_semavir irk_tafidar_semavir",
		abDef{Key: "time_drag", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 75, Cool: 3, Range: 9, Radius: 3.5, Dur: 7, Spd: 0.5, Col: abcMind},
		recallM,
		abDef{Key: "cloak_field", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Energy: 100, Cool: 30, Radius: 5, Dur: 20, Col: abcCloak, Est: true})
	recallA := abDef{Key: "recall", Name: "항목", Kind: AbRecall, Tgt: AtGround, Energy: 150, Cool: 3, Range: 999, Radius: 2.5, Col: abcMind}
	add("irk_tarulu irk_masede_tarulu", stillness, recallA,
		abDef{Key: "tarulu_cloak", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Energy: 50, Cool: 20, Radius: 4, Dur: 15, Col: abcCloak, Est: true})
	add("irk_fused_bane", stillness)
	add("irk_flamebird",
		abDef{Key: "graviton", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 50, Cool: 2, Range: 4, Stun: 6, Only: OnlyBio, Col: abcMind})
	add("irk_corsair",
		abDef{Key: "disruption_web", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Energy: 125, Cool: 3, Range: 9, Radius: 2, Dur: 8, Mul: 0.05, Col: abcMind})

	snipe := abDef{Key: "steady_targeting", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 50, Cool: 1.5, Range: 10, Dmg: 170, Only: OnlyBio, Col: abcEMP}
	emp := abDef{Key: "etr_round", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 75, Cool: 2, Range: 10, Radius: 1.5, Drain: 100, Col: abcEMP}
	cloakG := abDef{Key: "personal_cloak", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Energy: 25, Cool: 1, Drain: 1.3, Col: abcCloak}
	add("subu_ghost subu_pikopam", snipe, emp, cloakG)
	add("subu_beve", cloakG, snipe,
		abDef{Key: "holo_decoy", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 50, Cool: 5, Range: 6, Unit: "subu_guregos", Count: 1, Dur: 12, Col: abcEMP, Est: true})
	add("subu_buzova", cloakG,
		abDef{Key: "ultrasonic_pulse", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 50, Cool: 2, Range: 6, Radius: 1.8, Stun: 3, Only: OnlyBio, Col: hexc(0xff5050)},
		abDef{Key: "mental_lash", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 75, Cool: 2, Range: 8, Dmg: 200, Col: hexc(0xff5050)})
	add("subu_zigopa", cloakG, emp,
		abDef{Key: "pyrokinesis", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 75, Cool: 3, Range: 9, Radius: 1.5, Dmg: 100, Dur: 3, Col: abcFire, Est: true})
	add("subu_paku",
		abDef{Key: "dominate", Name: "항목", Kind: AbControl, Tgt: AtEnemy, Energy: 150, Cool: 3, Range: 8, Col: hexc(0xc060ff), Est: true})
	add("subu_medic",
		abDef{Key: "optical_flare", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 75, Cool: 2, Range: 9, Mul: 0.5, Dur: 15, Col: hexc(0xfff0b0), Est: true})
	add("subu_kapide",
		abDef{Key: "auto_turret", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 50, Cool: 1, Range: 3, Unit: "subu_autoturret", Count: 1, Dur: 15, Col: abcEMP},
		abDef{Key: "interference", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 50, Cool: 1, Range: 9, Stun: 8, Only: OnlyMech, Col: abcEMP},
		abDef{Key: "anti_armor", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Energy: 75, Cool: 2, Range: 10, Radius: 2.9, Dur: 21, Taken: 1.3, Col: hexc(0xffb040)})
	add("subu_vessel",
		abDef{Key: "def_matrix", Name: "항목", Kind: AbBuff, Tgt: AtAlly, Energy: 100, Cool: 2, Range: 10, Dur: 15, Taken: 0.3, Col: hexc(0xff7050)},
		abDef{Key: "etr_shock", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 100, Cool: 2, Range: 8, Radius: 2, Drain: 100, Col: abcEMP},
		abDef{Key: "taint", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 75, Cool: 2, Range: 9, Radius: 1.2, Dmg: 120, Dur: 10, Only: OnlyAll, Col: hexc(0x90ff50), Est: true})
	add("subu_dufope subu_gugubik subu_reromi subu_bofaran",
		abDef{Key: "air_cloak", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Energy: 25, Cool: 1, Drain: 1.3, Col: abcCloak})

	fungal := abDef{Key: "fungal", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 75, Cool: 1, Range: 10, Radius: 2.25, Dmg: 30, Spd: 0.01, Dur: 2.85, Col: abcKabilavanguard}
	neural := abDef{Key: "neural", Name: "항목", Kind: AbControl, Tgt: AtEnemy, Energy: 100, Cool: 2, Range: 9, Dur: 11, Col: abcKabilavanguard}
	add("kvg_rumemon", fungal, neural,
		abDef{Key: "blighted_leonard", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 25, Cool: 1, Range: 9, Unit: "kvg_blighted_leonard", Count: 1, Dur: 21, Col: abcKabilavanguard})
	add("kvg_mecha_rumemon", fungal, neural)
	add("kvg_lasher",
		abDef{Key: "abduct", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 75, Cool: 1, Range: 9, Push: -9, Col: abcKabilavanguard},
		abDef{Key: "blinding_cloud", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Energy: 100, Cool: 2, Range: 11, Radius: 2, Dur: 5.7, Mul: 0.35, Col: hexc(0x80a060), Est: true},
		abDef{Key: "cling_burst", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 125, Cool: 2, Range: 8, Radius: 3, Dmg: 120, Dur: 7, Only: OnlyAir, Col: abcKabilavanguard, Est: true})
	add("kvg_matron kvg_swarm_matron",
		abDef{Key: "transfuse", Name: "항목", Kind: AbHeal, Tgt: AtAlly, Energy: 50, Cool: 1, Range: 7, Dmg: 110, Col: abcHeal})
	add("kvg_tomogeg kvg_mecha_tomogeg",
		abDef{Key: "vegisut", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 50, Cool: 1, Range: 3, Unit: "kvg_vegisut", Count: 1, Dur: 150, Col: abcKabilavanguard})
	grip := abDef{Key: "crushing_grip", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 50, Cool: 15, Range: 7, Radius: 2, Dmg: 100, Stun: 3, Col: hexc(0xc070ff), Est: true}
	add("kvg_ivran kvg_zesa kvg_ivran_primal", grip)
}

func g7BDAC(add func(string, ...SFAbility)) {
	mcS := abDef{Key: "kabilareap_mc", Name: "항목", Kind: AbControl, Tgt: AtEnemy, Energy: 100, Cool: 20, Range: 8, Col: abcKabilareap, Est: true}
	tele := abDef{Key: "kabilareap_teleport", Name: "항목", Kind: AbRecall, Tgt: AtGround, Energy: 75, Cool: 30, Range: 999, Radius: 3, Col: abcKabilareap, Est: true}
	add("khv_bodigek", mcS, tele)
	add("khv_zomili", mcS, tele,
		abDef{Key: "zomili_blink", Name: "항목", Kind: AbBlink, Tgt: AtGround, Cool: 20, Range: 14, Col: abcKabilareap, Est: true})
	add("khv_cultist",
		abDef{Key: "cultist_mc", Name: "항목", Kind: AbControl, Tgt: AtGround, Cool: 45, Range: 6, Radius: 2.5, Dur: 15, Only: OnlyBio, Col: abcLigi, Est: true})
	add("ibrebel_zalibod",
		abDef{Key: "hallucinogen", Name: "항목", Kind: AbControl, Tgt: AtGround, Cool: 30, Range: 7, Radius: 1.8, Dur: 8, Only: OnlyBio, Col: hexc(0xd060ff)})
	add("ibrebel_shadow",
		abDef{Key: "shadow_stealth", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 40, Dur: 20, Col: abcCloak, Est: true})
}

func g7Ffr(add func(string, ...SFAbility)) {
	rage := abDef{Key: "tarulu_rage", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 45, Dur: 12, Mul: 1.5, Spd: 1.3, Taken: 0.7, Col: hexc(0xff6040)}
	add("has_tarulu hxf_tarulu", rage)
	slam := abDef{Key: "hammer_slam", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 20, Radius: 2.2, Dmg: 60, Stun: 1, Push: 2.5, Col: abcSive, Est: true}
	add("hxf_zufafos has_zufafos", slam)
	add("has_suzula",
		abDef{Key: "cleansing_beam", Name: "항목", Kind: AbStorm, Tgt: AtGround, Cool: 60, Range: 10, Radius: 2, Dmg: 160, Dur: 4, Bld: true, Col: abcSive, Est: true})
	add("has_engineer",
		abDef{Key: "sesazum", Name: "항목", Kind: AbBuff, Tgt: AtAlly, Cool: 25, Range: 6, Dur: 15, Taken: 0.6, Col: abcSive, Est: true})
	add("hxf_nobeda",
		abDef{Key: "nobeda_cloak", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 45, Dur: 15, Col: abcCloak, Est: true})
	add("cfw_fobudo",
		abDef{Key: "hack", Name: "항목", Kind: AbControl, Tgt: AtEnemy, Cool: 40, Range: 8, Dur: 20, Only: OnlyMech, Col: hexc(0x60c0ff), Est: true})
	add("cfw_lodage",
		abDef{Key: "lodage_jack", Name: "항목", Kind: AbControl, Tgt: AtEnemy, Cool: 60, Range: 1.5, Only: OnlyMech, Col: hexc(0x70d070)})
	add("mut_spawner",
		abDef{Key: "spawn_infection", Name: "항목", Kind: AbSummon, Tgt: AtGround, Cool: 25, Range: 5, Unit: "mut_infection", Count: 3, Dur: 30, Col: abcBlightform, Est: true})
}

func g7Ryp(add func(string, ...SFAbility)) {
	add("cap_muzobi cap_begomak",
		abDef{Key: "muzobi_camo", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Energy: 25, Cool: 1, Drain: 1.2, Col: hexc(0xd8b880), Est: true})
}
