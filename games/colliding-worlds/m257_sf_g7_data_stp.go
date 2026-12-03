package main

func g7QS(add func(string, ...SFAbility)) {

	push := abDef{Key: "force_push", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 25, Range: 6, Radius: 2, Dmg: 30, Push: 3, Stun: 1.5, Col: abcForce, Add: true}
	protect := abDef{Key: "force_protect", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 40, Radius: 3.5, Dur: 10, Taken: 0.6, Col: abcForce, Add: true}
	lightning := abDef{Key: "force_lightning", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 18, Range: 7, Dmg: 120, Stun: 1, Col: abcOracleguard, Add: true}
	wave := abDef{Key: "force_wave", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 30, Radius: 3, Dmg: 50, Push: 3, Stun: 1, Col: hexc(0xff4060), Add: true}

	pushK := push
	pushK.Key, pushK.Cool, pushK.Range, pushK.Radius, pushK.Dmg, pushK.Push, pushK.Stun = "force_push_k", 20, 4, 1.5, 20, 2.5, 1
	leap := abDef{Key: "force_leap", Name: "항목", Kind: AbBlink, Tgt: AtGround, Cool: 15, Range: 7, Col: abcForce, Add: true}
	choke := abDef{Key: "force_choke", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 20, Range: 5, Dmg: 70, Stun: 2, Only: OnlyBio, Col: hexc(0xff4060), Add: true}
	leapS := leap
	leapS.Col = hexc(0xff4060)

	speed := abDef{Key: "force_speed", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 25, Dur: 6, Spd: 1.6, Col: abcForce, Add: true}
	speedS := speed
	speedS.Col = hexc(0xff4060)

	add("elb_master dmc_master kkr_master gvn_master drc_master dfs_master yam_master kdc_master", push, protect)
	add("elb_knight dmc_knight kkr_knight gvn_knight drc_knight dfs_knight yam_knight kdc_knight", pushK, leap)
	add("elb_rizosa dmc_rizosa kkr_rizosa gvn_rizosa drc_rizosa dfs_rizosa yam_rizosa kdc_rizosa", speed)

	add("etr_master marchleague_master spc_magotig emg_master ecs_master bronzex_master", lightning, wave)
	add("etr_knight marchleague_knight spc_bebunas emg_knight ecs_knight bronzex_knight", choke, leapS)
	add("etr_rizosa marchleague_rizosa spc_apprentice emg_rizosa ecs_rizosa bronzex_rizosa", speedS)

	add("obg_master",
		abDef{Key: "ns_lightning", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 18, Range: 7, Dmg: 110, Stun: 1, Col: hexc(0x60ff70), Add: true},
		abDef{Key: "ns_ichor", Name: "항목", Kind: AbHeal, Tgt: AtSelf, Cool: 35, Radius: 3.5, Dmg: 60, Col: hexc(0x60ff70), Add: true})
	add("obg_knight",
		abDef{Key: "ns_curse", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Cool: 25, Range: 6, Radius: 1.8, Dur: 8, Mul: 0.6, Spd: 0.6, Col: hexc(0x60ff70), Add: true})
	add("obg_rizosa", speed)

	add("emg_konidis emg_konidis_elite",
		abDef{Key: "shadow_cloak", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Energy: 25, Cool: 1, Drain: 0.8, Col: abcCloak, Add: true})

	lightP := lightning
	lightP.Key, lightP.Dmg, lightP.Cool, lightP.Range = "valerent_lightning", 180, 12, 8
	add("etr_valerent", lightP)
}
