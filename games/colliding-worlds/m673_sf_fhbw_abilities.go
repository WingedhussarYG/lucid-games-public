package main

func vupoAbilities(fac, key string) []*SFAbility {
	var out []*SFAbility
	add := func(a SFAbility) {
		a.Key = "vupo_" + a.Key
		if a.Col == (RGB{}) {
			a.Col = hexc(0x90d85b)
		}
		if a.Orig == "" {
			a.Orig = "세계관"
		}
		out = append(out, &a)
	}
	fonagi := func() {
		add(SFAbility{Key: "tedupa", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 45, Radius: 5, Dur: 15, Mul: 1.3, Spd: 1.15})
	}
	heal := func() {
		add(SFAbility{Key: "renew", Name: "항목", Kind: AbHeal, Tgt: AtSelf, Cool: 30, Dmg: 180})
	}
	stomp := func() {
		add(SFAbility{Key: "stomp", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 25, Radius: 2.5, Dmg: 110, Stun: 1.5, Push: 1.5, Bld: true})
	}
	if fac == "fhb_wasteland" {
		switch key {
		case "shaman", "mufefa":
			add(SFAbility{Key: "gika_foot", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 70, Cool: 30, Range: 8, Radius: 2.8, Dmg: 150, Stun: 2, Bld: true})
			add(SFAbility{Key: "gika_gaze", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 30, Cool: 10, Range: 7, Dmg: 90})
			fonagi()
		case "zegila", "belukan":
			fonagi()
			add(SFAbility{Key: "boss_challenge", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 35, Dur: 12, Mul: 1.6, Taken: .75})
		case "bavovod":
			add(SFAbility{Key: "goblin_trick", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Cool: 30, Range: 7, Radius: 3, Dur: 12, Spd: .55, Mul: .75})
			add(SFAbility{Key: "goblin_ambush", Name: "항목", Kind: AbSummon, Tgt: AtGround, Cool: 60, Range: 6, Unit: fac + "_cavegoblin", Count: 4, Dur: 35})
		case "sariral":
			add(SFAbility{Key: "befoto", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 70, Cool: 35, Range: 8, Radius: 3, Dmg: 180, Dur: 8, Spd: .65})
			add(SFAbility{Key: "moon_shroud", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 40, Cool: 30, Radius: 5, Dur: 15, Taken: .7})
		case "bupu":
			add(SFAbility{Key: "mushroom_brew", Name: "항목", Kind: AbHeal, Tgt: AtAlly, Energy: 25, Cool: 10, Range: 6, Dmg: 95})
		case "troll", "batubam":
			heal()
		case "giant":
			stomp()
		case "fanatic", "mangler":
			add(SFAbility{Key: "wild_spin", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 20, Radius: 1.8, Dmg: 75, Push: 1})
		case "molobil":
			add(SFAbility{Key: "spider_web", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 25, Range: 6, Radius: 2, Dur: 8, Spd: .3, Dmg: 25})
		}
	}
	if fac == "fhb_deep" {
		lightning := func() {
			add(SFAbility{Key: "rift_lightning", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 35, Cool: 12, Range: 7, Radius: 1.8, Dmg: 100, Col: hexc(0xa1ff4b)})
		}
		plague := func() {
			add(SFAbility{Key: "plague", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 60, Cool: 25, Range: 7, Radius: 2.8, Dmg: 180, Dur: 9, Spd: .8, Only: OnlyBio, Col: hexc(0x94ab43)})
		}
		switch key {
		case "ratavan":
			lightning()
			add(SFAbility{Key: "vermin_tide", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 45, Cool: 30, Range: 6, Unit: fac + "_givodi", Count: 4, Dur: 40})
		case "priest", "logisu":
			plague()
			add(SFAbility{Key: "wither", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Energy: 25, Cool: 15, Range: 7, Radius: 2.5, Dur: 15, Taken: 1.25, Mul: .85})
		case "engineer", "tulu":
			lightning()
			add(SFAbility{Key: "riftgale", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 30, Cool: 20, Range: 8, Only: OnlyAir, Stun: 5, Dmg: 50})
			if key == "tulu" {
				add(SFAbility{Key: "kizobev", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 120, Cool: 90, Range: 9, Radius: 3.5, Dmg: 260, Bld: true, Col: hexc(0x98ff35)})
			}
		case "dumuzez", "zizabe":
			add(SFAbility{Key: "moulder_repair", Name: "항목", Kind: AbHeal, Tgt: AtAlly, Energy: 30, Cool: 12, Range: 6, Dmg: 150, Only: OnlyBio})
			if key == "zizabe" {
				add(SFAbility{Key: "moulder_frenzy", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 45, Radius: 5, Dur: 15, Mul: 1.35, Spd: 1.15})
			}
		case "torarab", "godulel", "vesupa":
			add(SFAbility{Key: "pikebo_veil", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 25, Dur: 15})
			if key == "vesupa" {
				add(SFAbility{Key: "weeping_blade", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 20, Range: 2, Dmg: 170, Dur: 8, Spd: .55})
			}
		case "stitchbrute":
			heal()
			stomp()
		case "kikuluv":
			plague()
			lightning()
		case "mevogo":
			add(SFAbility{Key: "trophy_heads", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 40, Radius: 5, Dur: 15, Mul: 1.25, Taken: .85})
			add(SFAbility{Key: "nezuduf", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 18, Range: 2, Dmg: 140})
		case "kevuliz":
			lightning()
			plague()
			add(SFAbility{Key: "horned_rat", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 80, Cool: 75, Range: 6, Unit: fac + "_gnawbrute", Count: 2, Dur: 35})
		}
	}
	if fac == "fhb_orius" {
		comet := func() {
			add(SFAbility{Key: "comet", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 75, Cool: 35, Range: 9, Radius: 3, Dmg: 170, Stun: 1.5, Bld: true, Col: hexc(0x76d7ff)})
		}
		switch key {
		case "priest", "donini", "tapolif":
			comet()
			add(SFAbility{Key: "celestial_shield", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 40, Cool: 25, Radius: 5, Dur: 16, Taken: .65})
			if key != "priest" {
				add(SFAbility{Key: "celestial_reinforcements", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 55, Cool: 40, Range: 7, Unit: fac + "_matebu", Count: 3, Dur: 40})
			}
		case "healer":
			add(SFAbility{Key: "dobama_heal", Name: "항목", Kind: AbHeal, Tgt: AtAlly, Energy: 25, Cool: 10, Range: 6, Dmg: 100, Col: hexc(0xffc35d)})
		case "engine":
			add(SFAbility{Key: "engine_heal", Name: "항목", Kind: AbHeal, Tgt: AtSelf, Cool: 35, Radius: 5, Dmg: 110})
			add(SFAbility{Key: "engine_time", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 45, Radius: 5, Dur: 14, Mul: 1.25, Spd: 1.2})
		case "vifepe":
			add(SFAbility{Key: "deliverance", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 100, Cool: 50, Range: 8, Radius: 4, Dmg: 260, Stun: 2, Col: hexc(0x8de5ff)})
			add(SFAbility{Key: "dead_cities", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 50, Cool: 35, Radius: 6, Dur: 18, Taken: .55})
		case "likupu":
			add(SFAbility{Key: "kedu_rock", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 40, Dur: 15, Taken: .45, Mul: 1.2})
		case "fukuli":
			add(SFAbility{Key: "hand_gods", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 25, Range: 7, Dmg: 150})
			stomp()
		case "lunano", "scaleling_scout":
			add(SFAbility{Key: "chameleon_hide", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 25, Dur: 15})
			if key == "lunano" {
				add(SFAbility{Key: "loguna_dart", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 18, Range: 8, Dmg: 130, Dur: 8, Spd: .55})
			}
		case "dread", "tyrantsaur":
			add(SFAbility{Key: "primal_roar", Name: "항목", Kind: AbDebuff, Tgt: AtSelf, Cool: 35, Radius: 4, Dur: 10, Mul: .7, Spd: .8})
		case "vaseve":
			add(SFAbility{Key: "storm_shroud", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 45, Radius: 4, Dur: 12})
		}
	}
	if fac == "fhb_giants" {
		maw := func() {
			add(SFAbility{Key: "great_maw", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 70, Cool: 30, Range: 7, Radius: 2.8, Dmg: 165, Stun: 2})
		}
		switch key {
		case "bonecaller", "kekivil", "nebele":
			add(SFAbility{Key: "gasedit", Name: "항목", Kind: AbHeal, Tgt: AtGround, Energy: 40, Cool: 20, Range: 6, Radius: 3, Dmg: 120})
			add(SFAbility{Key: "furekap", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 30, Cool: 25, Radius: 5, Dur: 15, Taken: .7})
			if key != "bonecaller" {
				maw()
			}
		case "fuzapav":
			add(SFAbility{Key: "fuzapav", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 45, Cool: 20, Range: 6, Radius: 2.5, Dmg: 160, Dur: 6, Col: hexc(0xff8a39)})
		case "vogivud", "repega":
			add(SFAbility{Key: "vokebif", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 30, Range: 6, Radius: 3, Dmg: 90, Dur: 10, Spd: .4, Col: hexc(0xa4e5ff)})
			if key == "vogivud" {
				stomp()
			}
		case "kufofu", "ziziri":
			add(SFAbility{Key: "feast_command", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 45, Radius: 6, Dur: 18, Mul: 1.3, Taken: .8})
			stomp()
		case "naleme", "lurufos", "deniter", "relutin", "zomase":
			stomp()
			if key == "zomase" {
				add(SFAbility{Key: "muzila_roar", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 60, Radius: 6, Dur: 20, Mul: 1.35, Taken: .75})
			}
		}
	}
	return out
}
