package main

func mofiAb(a SFAbility) *SFAbility {
	a.Key = "mofi_" + a.Key
	if a.Col == (RGB{}) {
		a.Col = hexc(0x91d8bd)
	}
	if a.Orig == "" {
		a.Orig = "세계관"
		a.Add = true
	}
	return &a
}

func mofiAbilities(fac, key string) []*SFAbility {
	heal := func() *SFAbility {
		return mofiAb(SFAbility{Key: "invocation", Name: "항목", Kind: AbHeal, Tgt: AtGround, Energy: 45, Cool: 18, Range: 7, Radius: 3.5, Dmg: 145})
	}
	wind := func() *SFAbility {
		return mofiAb(SFAbility{Key: "wind_death", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 85, Cool: 38, Range: 8, Radius: 2.8, Dmg: 285, Dur: 6, Bld: true})
	}
	cleave := func() *SFAbility {
		return mofiAb(SFAbility{Key: "savage_cleave", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 17, Radius: 2.5, Dmg: 105, Push: .5})
	}
	fury := func() *SFAbility {
		return mofiAb(SFAbility{Key: "primal_fury", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 30, Cool: 30, Radius: 3, Dur: 13, Mul: 1.3, Spd: 1.15})
	}
	ward := func() *SFAbility {
		return mofiAb(SFAbility{Key: "dark_ward", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 40, Cool: 32, Radius: 3.5, Dur: 12, Taken: .65})
	}
	raise := func(n int) *SFAbility {
		return mofiAb(SFAbility{Key: "raise_dead", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 50, Cool: 25, Range: 6, Unit: fac + "_skeleton", Count: n, Dur: 40})
	}
	switch key {
	case "necromancer":
		return []*SFAbility{heal(), raise(3), wind()}
	case "sagifo_priest":
		return []*SFAbility{heal(), mofiAb(SFAbility{Key: "desert_wind", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 35, Cool: 22, Radius: 4, Dur: 14, Spd: 1.3, Mul: 1.1})}
	case "dufope", "forotir":
		return []*SFAbility{mofiAb(SFAbility{Key: "death_shriek", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 30, Cool: 20, Range: 6, Radius: 2.4, Dmg: 125, Spd: .65, Dur: 5})}
	case "budozi_engine":
		return []*SFAbility{mofiAb(SFAbility{Key: "reliquary", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 45, Cool: 30, Range: 5, Radius: 3, Dmg: 200, Dur: 8}), heal()}
	case "casket":
		return []*SFAbility{mofiAb(SFAbility{Key: "light_death", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 55, Cool: 27, Range: 9, Radius: 3, Dmg: 170, Stun: 1.5})}
	case "gipides":
		return []*SFAbility{mofiAb(SFAbility{Key: "spirit_leech", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 35, Cool: 15, Range: 7, Dmg: 140, Drain: 40, PerE: 1})}
	case "harvester":
		return []*SFAbility{mofiAb(SFAbility{Key: "bone_harvest", Name: "항목", Kind: AbHeal, Tgt: AtSelf, Cool: 28, Radius: 3, Dmg: 100})}
	case "tifazol", "fidilod":
		return []*SFAbility{mofiAb(SFAbility{Key: "ethereal", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 26, Dur: 9, Taken: .55, Spd: 1.25})}
	case "rekedo":
		return []*SFAbility{raise(6), heal(), wind(), mofiAb(SFAbility{Key: "hand_dust", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 110, Cool: 55, Range: 5, Dmg: 420})}
	case "fugumer":
		return []*SFAbility{heal(), wind(), mofiAb(SFAbility{Key: "dozorim", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Energy: 45, Cool: 25, Range: 7, Radius: 3, Dur: 12, Mul: .7, Taken: 1.25})}
	case "natesar":
		return []*SFAbility{mofiAb(SFAbility{Key: "twilight", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 50, Cool: 32, Radius: 4, Dur: 14, Taken: .6}), mofiAb(SFAbility{Key: "vampire_beguile", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 35, Cool: 18, Range: 6, Stun: 5}), heal()}
	case "fisigi":
		return []*SFAbility{mofiAb(SFAbility{Key: "will_done", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 40, Cool: 28, Radius: 5, Dur: 16, Mul: 1.3, Taken: .85}), mofiAb(SFAbility{Key: "blessed_blade", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Energy: 40, Cool: 22, Radius: 3, Dmg: 150, Col: hexc(0xf1cb78)})}
	case "demipu":
		return []*SFAbility{raise(4), heal(), mofiAb(SFAbility{Key: "purple_sun", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 85, Cool: 40, Range: 8, Radius: 3, Dmg: 300, Dur: 7, Col: hexc(0xa978d2)})}
	case "tavukez":
		return []*SFAbility{heal(), mofiAb(SFAbility{Key: "kraken_pull", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 60, Cool: 28, Range: 8, Radius: 3, Dmg: 155, Stun: 2}), mofiAb(SFAbility{Key: "broadside", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 70, Cool: 40, Range: 9, Radius: 3.2, Dmg: 210, Bld: true})}
	case "kamosi":
		return []*SFAbility{mofiAb(SFAbility{Key: "lifting_veil", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 50, Cool: 22, Range: 6, Radius: 3, Dmg: 160, Spd: .65, Dur: 7}), mofiAb(SFAbility{Key: "grief", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Energy: 40, Cool: 24, Range: 7, Radius: 4, Dur: 14, Spd: .6, Mul: .75}), heal()}
	case "purura":
		return []*SFAbility{fury(), cleave(), mofiAb(SFAbility{Key: "delusion", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 65, Cool: 40, Radius: 5, Dur: 18, Mul: 1.35, Taken: .8})}
	case "sorcerer":
		return []*SFAbility{mofiAb(SFAbility{Key: "fireball", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 25, Cool: 9, Range: 7, Dmg: 100, Col: hexc(0xef874b)}), ward(), mofiAb(SFAbility{Key: "infernal_gateway", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 85, Cool: 40, Range: 8, Radius: 3, Dmg: 280, Dur: 7, Col: hexc(0x68aee5)})}
	case "shaman":
		if fac == "fhb_horned" {
			return []*SFAbility{mofiAb(SFAbility{Key: "flock_doom", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 40, Cool: 18, Range: 7, Radius: 3, Dmg: 170, Dur: 7}), fury(), mofiAb(SFAbility{Key: "wild_call", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 60, Cool: 38, Range: 6, Unit: fac + "_zigikur", Count: 2, Dur: 35})}
		}
		return []*SFAbility{mofiAb(SFAbility{Key: "northern_mend", Name: "항목", Kind: AbHeal, Tgt: AtGround, Energy: 40, Cool: 18, Range: 6, Radius: 3, Dmg: 125}), mofiAb(SFAbility{Key: "blizzard", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 60, Cool: 30, Range: 7, Radius: 3, Dmg: 190, Dur: 7, Spd: .65, Col: hexc(0x94c5df)})}
	case "herd_healer":
		return []*SFAbility{mofiAb(SFAbility{Key: "herd_mend", Name: "항목", Kind: AbHeal, Tgt: AtGround, Energy: 35, Cool: 17, Range: 6, Radius: 3, Dmg: 125}), fury()}
	case "rerones":
		return []*SFAbility{ward(), mofiAb(SFAbility{Key: "eye_gods", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 55, Cool: 35, Radius: 5, Dur: 16, Mul: 1.25, Spd: 1.15})}
	case "zuvofi_chosen":
		return []*SFAbility{mofiAb(SFAbility{Key: "blood_rage", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 32, Dur: 10, Mul: 1.45, Taken: 1.1})}
	case "salavi_chosen":
		return []*SFAbility{mofiAb(SFAbility{Key: "rot_mend", Name: "항목", Kind: AbHeal, Tgt: AtSelf, Cool: 28, Dmg: 110})}
	case "fipifut_chosen":
		return []*SFAbility{mofiAb(SFAbility{Key: "change_ward", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 30, Dur: 9, Taken: .5})}
	case "rukupop_chosen":
		return []*SFAbility{mofiAb(SFAbility{Key: "excess_haste", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 26, Dur: 10, Spd: 1.5, Mul: 1.15})}
	case "viligip":
		return []*SFAbility{mofiAb(SFAbility{Key: "frost_breath", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 35, Cool: 22, Range: 7, Radius: 2.6, Dmg: 150, Spd: .5, Dur: 6, Col: hexc(0x9ed4eb)})}
	case "fegodu":
		return []*SFAbility{ward(), mofiAb(SFAbility{Key: "slayer_kings", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 50, Cool: 32, Dur: 14, Mul: 1.5}), mofiAb(SFAbility{Key: "burning_head", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 70, Cool: 30, Range: 8, Radius: 2.7, Dmg: 260, Dur: 6, Col: hexc(0xf5874a)})}
	case "nifama":
		return []*SFAbility{mofiAb(SFAbility{Key: "sea_fang", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 60, Cool: 35, Range: 8, Radius: 2.8, Dmg: 200, Bld: true}), mofiAb(SFAbility{Key: "hunter_champions", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 35, Cool: 18, Range: 4, Dmg: 160, Stun: 1.5})}
	case "paviku":
		return []*SFAbility{mofiAb(SFAbility{Key: "troll_vomit", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 30, Cool: 18, Range: 4, Radius: 2.2, Dmg: 150, Spd: .75, Dur: 6}), mofiAb(SFAbility{Key: "troll_regen", Name: "항목", Kind: AbHeal, Tgt: AtSelf, Energy: 35, Cool: 28, Dmg: 220})}
	case "legese":
		return []*SFAbility{mofiAb(SFAbility{Key: "radifak", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Energy: 40, Cool: 22, Radius: 3.4, Dmg: 185, Push: 1, Bld: true}), mofiAb(SFAbility{Key: "lightning_storm", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 85, Cool: 42, Range: 8, Radius: 3.5, Dmg: 320, Dur: 7, Col: hexc(0x9fbbe8)})}
	case "minotaur", "bibufep", "rutevi", "kdaux_giant", "fadebe", "didakev":
		return []*SFAbility{cleave()}
	case "gotidop":
		return []*SFAbility{mofiAb(SFAbility{Key: "aura_madness", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 45, Cool: 30, Range: 3, Radius: 3.5, Dmg: 170, Dur: 8, Spd: .7})}
	case "cockatrice":
		return []*SFAbility{mofiAb(SFAbility{Key: "petrifying_gaze", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 35, Cool: 20, Range: 7, Dmg: 90, Stun: 4})}
	case "gefepe":
		return []*SFAbility{mofiAb(SFAbility{Key: "ambush_veil", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Energy: 45, Cool: 35, Radius: 3, Dur: 12}), fury(), cleave()}
	case "kezivo":
		return []*SFAbility{mofiAb(SFAbility{Key: "flock_doom", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 40, Cool: 18, Range: 7, Radius: 3, Dmg: 170, Dur: 7}), mofiAb(SFAbility{Key: "nufekak", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 55, Cool: 22, Range: 7, Radius: 3, Dmg: 175}), fury()}
	case "razofe":
		return []*SFAbility{mofiAb(SFAbility{Key: "spirit_corruption", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 60, Cool: 30, Range: 5, Radius: 3.5, Dmg: 240, Dur: 9}), mofiAb(SFAbility{Key: "mutant_regrowth", Name: "항목", Kind: AbHeal, Tgt: AtSelf, Energy: 35, Cool: 25, Dmg: 180})}
	case "kepera":
		return []*SFAbility{cleave(), fury(), mofiAb(SFAbility{Key: "brazen_body", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 45, Cool: 35, Dur: 14, Taken: .5})}
	}
	return nil
}
