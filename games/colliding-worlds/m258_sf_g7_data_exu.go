package main

func g7QW(add func(string, ...SFAbility)) {

	smite := abDef{Key: "smite", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 20, Range: 8, Dmg: 110, Col: abcBuluna, Est: true}
	add("irc_tobomok", smite,
		abDef{Key: "word_emperor", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 45, Range: 8, Radius: 2.5, Stun: 4, Col: abcGold, Est: true},
		abDef{Key: "force_barrier", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 50, Radius: 3, Dur: 10, Taken: 0.5, Col: abcBuluna, Est: true})
	add("irc_rigevib krs_rigevib_term",
		abDef{Key: "litany_hate", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 45, Radius: 4, Dur: 15, Mul: 1.35, Col: abcGold, Est: true})
	add("irc_bearer",
		abDef{Key: "banner_rally", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 40, Radius: 4.5, Dur: 15, Taken: 0.75, Mul: 1.15, Col: abcGold, Est: true})
	add("krs_tasadat",
		abDef{Key: "scry", Name: "항목", Kind: AbReveal, Tgt: AtGround, Cool: 30, Range: 40, Radius: 6, Dur: 15, Col: abcHeal, Est: true},
		abDef{Key: "tasadat_hood", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Cool: 35, Range: 9, Radius: 2.5, Dur: 10, Mul: 0.6, Col: abcHeal, Est: true})

	add("enf_foloso",
		abDef{Key: "psychic_storm", Name: "항목", Kind: AbStorm, Tgt: AtGround, Cool: 40, Range: 9, Radius: 1.8, Dmg: 90, Dur: 4, Col: abcBuluna, Est: true},
		abDef{Key: "enf_scry", Name: "항목", Kind: AbReveal, Tgt: AtGround, Cool: 30, Range: 40, Radius: 6, Dur: 15, Col: abcBuluna, Est: true})
	add("enf_doputol",
		abDef{Key: "lightning_arc", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 15, Range: 8, Dmg: 140, Col: abcBuluna, Est: true},
		abDef{Key: "muvagot", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 45, Radius: 3.5, Dur: 12, Taken: 0.6, Col: hexc(0x6070c0), Est: true})
	add("enf_kidavom",
		abDef{Key: "summary_exec", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 45, Radius: 4.5, Dur: 15, Mul: 1.3, Spd: 1.1, Col: abcRed, Est: true})

	add("kax_sorcerer",
		abDef{Key: "silarop", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 20, Range: 8, Dmg: 120, Col: abcWarp, Est: true},
		abDef{Key: "wings_fear", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Cool: 40, Range: 8, Radius: 2.5, Dur: 10, Mul: 0.6, Spd: 0.7, Col: abcWarp, Est: true},
		abDef{Key: "corruption", Name: "항목", Kind: AbControl, Tgt: AtEnemy, Cool: 60, Range: 7, Dur: 15, Only: OnlyBio, Col: abcWarp, Est: true})
	add("kax_foloso",
		abDef{Key: "warp_fire", Name: "항목", Kind: AbStorm, Tgt: AtGround, Cool: 35, Range: 8, Radius: 1.6, Dmg: 80, Dur: 4, Col: abcBuluna, Est: true})
	add("kax_sorc_lord",
		abDef{Key: "bolt_change", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 18, Range: 9, Dmg: 170, Col: abcBuluna, Est: true},
		abDef{Key: "fipifut_storm", Name: "항목", Kind: AbStorm, Tgt: AtGround, Cool: 45, Range: 9, Radius: 2.2, Dmg: 130, Dur: 5, Col: abcBuluna, Est: true})
	add("kmf_herald",
		abDef{Key: "blood_rage", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 40, Radius: 4, Dur: 12, Mul: 1.4, Spd: 1.15, Col: abcRed, Est: true})

	storm := abDef{Key: "eldritch_storm", Name: "항목", Kind: AbStorm, Tgt: AtGround, Cool: 60, Range: 10, Radius: 2.5, Dmg: 120, Dur: 6, Spd: 0.5, Col: abcBuluna, Est: true}
	mindwar := abDef{Key: "mind_war", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 25, Range: 8, Dmg: 90, Stun: 3, Col: abcBuluna, Est: true}
	fortune := abDef{Key: "fortune", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 45, Radius: 3.5, Dur: 12, Taken: 0.55, Col: abcBuluna, Est: true}
	add("het_dosire", storm, mindwar, fortune)
	add("het_seer_council", mindwar, fortune)
	add("het_warlock",
		abDef{Key: "destructor", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 25, Range: 5, Radius: 1.8, Dmg: 70, Col: abcBuluna, Est: true},
		abDef{Key: "conceal", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 50, Radius: 3, Dur: 15, Col: abcCloak, Est: true})
	add("het_mulodap",
		abDef{Key: "veil_tears", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 50, Radius: 4, Dur: 15, Col: abcCloak, Est: true},
		abDef{Key: "hallucinogen_e", Name: "항목", Kind: AbControl, Tgt: AtGround, Cool: 45, Range: 7, Radius: 2, Dur: 8, Only: OnlyBio, Col: hexc(0xe070ff), Est: true})
	add("het_harlequin",
		abDef{Key: "holo_suit", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 30, Dur: 8, Taken: 0.5, Spd: 1.3, Col: hexc(0xe070ff), Est: true})
	add("het_warp_spider",
		abDef{Key: "warp_jump", Name: "항목", Kind: AbBlink, Tgt: AtGround, Cool: 12, Range: 8, Col: abcWarp, Est: true})

	orb := abDef{Key: "dfs_orb", Name: "항목", Kind: AbHeal, Tgt: AtSelf, Cool: 60, Radius: 4, Dmg: 150, Col: abcDuva, Est: true}
	veil := abDef{Key: "veil_dark", Name: "항목", Kind: AbBlink, Tgt: AtGround, Cool: 40, Range: 16, Col: abcDuva, Est: true}
	shroud := abDef{Key: "nightmare", Name: "항목", Kind: AbDebuff, Tgt: AtSelf, Cool: 45, Radius: 4, Dur: 10, Mul: 0.6, Spd: 0.7, Col: abcDuva, Est: true}
	add("sac_tomogeg sac_lord", orb, veil, shroud)
	add("sac_vakolas",
		abDef{Key: "deceive", Name: "항목", Kind: AbControl, Tgt: AtGround, Cool: 60, Range: 8, Radius: 2.5, Dur: 12, Col: abcGold, Est: true})

	add("kmn_kosuler",
		abDef{Key: "warp_blast", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 15, Range: 9, Dmg: 220, Only: OnlyMech, Col: hexc(0x60e0ff), Est: true},
		abDef{Key: "warp_field", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 35, Dur: 10, Taken: 0.45, Col: hexc(0x60e0ff), Est: true})
	add("kmn_tyrant kmn_gidopus",
		abDef{Key: "psychic_scream", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 45, Radius: 4, Dmg: 60, Stun: 2, Col: hexc(0xd060ff), Est: true})
	add("barbarian_kiladub",
		abDef{Key: "tedupa_energy", Name: "항목", Kind: AbStorm, Tgt: AtGround, Cool: 40, Range: 8, Radius: 2, Dmg: 110, Dur: 3, Col: abcBarbarian, Est: true},
		abDef{Key: "da_jump", Name: "항목", Kind: AbRecall, Tgt: AtGround, Cool: 60, Range: 999, Radius: 2.5, Col: abcBarbarian, Est: true})
	add("barbarian_bofufo",
		abDef{Key: "tedupa", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 60, Radius: 5, Dur: 15, Mul: 1.3, Spd: 1.2, Col: abcBarbarian, Est: true})

	add("elt_missionary",
		abDef{Key: "prayer_faith", Name: "항목", Kind: AbHeal, Tgt: AtSelf, Cool: 40, Radius: 3.5, Dmg: 60, Col: abcGold, Est: true})
	add("elt_pafufib",
		abDef{Key: "litany_faith", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 40, Radius: 4.5, Dur: 15, Mul: 1.25, Taken: 0.8, Col: abcGold, Est: true})
	add("elt_lekedif",
		abDef{Key: "divine_retribution", Name: "항목", Kind: AbStorm, Tgt: AtGround, Cool: 60, Range: 9, Radius: 2.2, Dmg: 150, Dur: 4, Col: abcGold, Est: true})
	add("elt_vozamiz",
		abDef{Key: "tuvamab", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 45, Dur: 20, Col: abcCloak, Est: true},
		abDef{Key: "neural_shredder", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 30, Range: 5, Radius: 1.8, Dmg: 60, Stun: 3, Only: OnlyBio, Col: hexc(0xd060ff), Est: true})
	add("pactguard_ethereal",
		abDef{Key: "greater_good", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 45, Radius: 4.5, Dur: 15, Mul: 1.25, Taken: 0.85, Col: hexc(0x70d0ff), Est: true},
		abDef{Key: "ethereal_calm", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Cool: 45, Range: 8, Radius: 2.5, Dur: 10, Mul: 0.6, Col: hexc(0x70d0ff), Est: true})
	add("pactguard_stealth pactguard_xv25",
		abDef{Key: "stealth_field", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Energy: 25, Cool: 1, Drain: 0.8, Col: abcCloak, Est: true})
	add("fhr_rusitet",
		abDef{Key: "rusitet_shadow", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 40, Dur: 20, Col: abcCloak, Est: true})
}
