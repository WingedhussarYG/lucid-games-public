package main

func mavaAb(a SFAbility) *SFAbility {
	a.Key = "mava_" + a.Key
	if a.Col == (RGB{}) {
		a.Col = hexc(0xaecad5)
	}
	if a.Orig == "" {
		a.Orig = "세계관"
	}
	return &a
}
func mavaAbilities(fac, key string) []*SFAbility {
	var out []*SFAbility
	add := func(a SFAbility) { out = append(out, mavaAb(a)) }
	fear := func() {
		add(SFAbility{Key: "screech", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 35, Radius: 4.5, Stun: 3, Mul: .75, Dur: 8, Col: hexc(0xaabac7), Desc: ""})
	}
	lead := func() {
		add(SFAbility{Key: "leadership", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 35, Radius: 5, Dur: 16, Mul: 1.25, Taken: .85, Desc: ""})
	}
	switch key {
	case "stoneborn", "pikeman", "deathbringer", "black_sizobam":
		add(SFAbility{Key: "shieldwall", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 25, Dur: 12, Taken: .6, Spd: .65})
	case "berserker", "bune":
		add(SFAbility{Key: "fury", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 30, Dur: 12, Mul: 1.8, Taken: 1.15})
	case "rigo", "rigo_rider", "wolf_rider":
		add(SFAbility{Key: "howl", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 28, Dur: 10, Mul: 1.35, Spd: 1.25})
	case "lurumef":
		add(SFAbility{Key: "venom", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Cool: 25, Range: 6, Radius: 3, Dur: 12, Mul: .65, Spd: .7})
		add(SFAbility{Key: "escape", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 40, Dur: 12})
		add(SFAbility{Key: "defection", Name: "항목", Kind: AbControl, Tgt: AtEnemy, Energy: 90, Cool: 75, Range: 5, Dur: 18, Age: 3})
	case "sipobi":
		add(SFAbility{Key: "cripple", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 25, Range: 7, Dmg: 100, Stun: 5})
		add(SFAbility{Key: "carnage", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 35, Dur: 12, Mul: 1.7, Taken: .7})
		lead()
	case "donovo":
		lead()
		add(SFAbility{Key: "donovo_hunt", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 25, Radius: 2, Dmg: 110, Push: 1})
		add(SFAbility{Key: "donovo_mend", Name: "항목", Kind: AbHeal, Tgt: AtSelf, Cool: 40, Dmg: 220})
	case "orvel":
		add(SFAbility{Key: "wizard_blast", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 35, Cool: 18, Range: 5, Radius: 2.5, Dmg: 130, Push: 2})
		add(SFAbility{Key: "fireball", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 45, Cool: 22, Range: 8, Radius: 2, Dmg: 180, Bld: true, Col: abcFire})
		add(SFAbility{Key: "dominate", Name: "항목", Kind: AbControl, Tgt: AtGround, Energy: 100, Cool: 80, Range: 6, Radius: 2.5, Dur: 20, Age: 3})
	case "drummer_troll", "fegivi", "nefogu":
		lead()
	case "mountain_troll", "cave_troll", "attack_troll", "hill_troll":
		add(SFAbility{Key: "troll_smash", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 22, Radius: 2, Dmg: 85, Push: 1})
	case "colossant", "snow_troll":
		add(SFAbility{Key: "trample", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 28, Dur: 10, Spd: 1.45, Mul: 1.35})
		add(SFAbility{Key: "stomp", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 30, Radius: 2.5, Dmg: 120, Stun: 1.5})
	case "corsair":
		add(SFAbility{Key: "firepot", Name: "항목", Kind: AbStorm, Tgt: AtGround, Cool: 20, Range: 5, Radius: 1.6, Dur: 5, Dmg: 110, Col: abcFire})
	case "shadow_rider", "wraithrider", "gupufi":
		fear()
	case "mikarap":
		fear()
		add(SFAbility{Key: "pupigo", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 28, Range: 4, Dmg: 150, Stun: 3})
		if fac == "fwc_north" {
			lead()
		}
	case "mouth":
		add(SFAbility{Key: "dissent", Name: "항목", Kind: AbControl, Tgt: AtGround, Energy: 75, Cool: 50, Range: 6, Radius: 2, Dur: 8})
		add(SFAbility{Key: "evil_eye", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 45, Cool: 25, Range: 7, Dmg: 220})
		add(SFAbility{Key: "doubt", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Cool: 30, Range: 6, Radius: 3, Dur: 12, Mul: .65, Taken: 1.3})
	case "zusutar":
		fear()
		add(SFAbility{Key: "zusutar_hour", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 90, Cool: 65, Range: 6, Radius: 3, Drain: 150, Stun: 4, Age: 3})
		lead()
	case "goblin", "archer", "gunolib", "spider", "spider_rider":
		if fac == "fwc_cavern" {
			add(SFAbility{Key: "poison", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 18, Range: 4, Dmg: 45, Spd: .6, Dur: 6, Col: abcKabilavanguard})
		}
	case "kobepu":
		lead()
		add(SFAbility{Key: "poison_sting", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 28, Range: 3, Dmg: 180, Stun: 4, Col: abcKabilavanguard})
		add(SFAbility{Key: "drake_call", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 100, Cool: 95, Range: 5, Unit: fac + "_drake_brood", Count: 2, Dur: 35, Age: 3})
	case "sepeta":
		add(SFAbility{Key: "sepeta_venom", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 25, Range: 3, Dmg: 210, Stun: 4, Col: abcKabilavanguard})
		add(SFAbility{Key: "terror", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 30, Radius: 4, Stun: 3})
		add(SFAbility{Key: "tunnel", Name: "항목", Kind: AbBlink, Tgt: AtGround, Cool: 35, Range: 8})
	case "fire_drake", "drake_brood":
		add(SFAbility{Key: "inferno", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 24, Range: 5, Radius: 2, Dmg: 150, Bld: true, Col: abcFire})
	case "rubasi":
		add(SFAbility{Key: "rubasi_fireball", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 22, Range: 8, Radius: 2.5, Dmg: 220, Bld: true, Col: abcFire})
		add(SFAbility{Key: "wing_blast", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 30, Radius: 4, Dmg: 100, Push: 3})
		add(SFAbility{Key: "dragon_inferno", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 100, Cool: 80, Range: 8, Radius: 4, Dur: 7, Dmg: 420, Age: 3, Col: abcFire})
	case "varek":
		for i, v := range []struct{ k, n string }{{"gunrikevo", "항목"}, {"kenune_spear", "항목"}, {"kenune_axe", "항목"}, {"wolf_rider", "항목"}} {
			add(SFAbility{Key: "varek_" + v.k, Name: v.n, Kind: AbSummon, Tgt: AtGround, Energy: 45, Cool: 50 + float64(i)*2, Range: 4, Unit: fac + "_" + v.k, Count: 2, Dur: 35, Desc: ""})
		}
	case "sorcerer":
		add(SFAbility{Key: "fell_strength", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 30, Cool: 24, Radius: 4, Dur: 12, Mul: 1.35})
		add(SFAbility{Key: "soul_freeze", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 50, Cool: 30, Range: 7, Radius: 2.3, Stun: 5})
		add(SFAbility{Key: "corpse_rain", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 70, Cool: 45, Range: 7, Radius: 3, Dur: 6, Dmg: 240, Age: 2})
		add(SFAbility{Key: "well_souls", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 70, Cool: 50, Range: 6, Unit: fac + "_wight", Count: 2, Dur: 30, Age: 2, Desc: ""})
	case "dark_ranger":
		add(SFAbility{Key: "longshot", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 25, Range: 9, Radius: 2, Dmg: 95})
	case "dufifi":
		add(SFAbility{Key: "chill_soul", Name: "항목", Kind: AbStorm, Tgt: AtSelf, Cool: 30, Radius: 3, Dur: 8, Dmg: 200, Spd: .6})
		add(SFAbility{Key: "whisper_death", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 60, Cool: 35, Range: 5, Dmg: 260})
		add(SFAbility{Key: "dufifi_blink", Name: "항목", Kind: AbBlink, Tgt: AtGround, Cool: 35, Range: 7})
	case "fivoni":
		add(SFAbility{Key: "fivoni_leap", Name: "항목", Kind: AbBlink, Tgt: AtGround, Cool: 30, Range: 7})
		add(SFAbility{Key: "fivoni_smash", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 25, Radius: 3, Dmg: 160, Push: 1.5})
		add(SFAbility{Key: "fivoni_dominate", Name: "항목", Kind: AbControl, Tgt: AtEnemy, Energy: 80, Cool: 70, Range: 4, Dur: 20, Desc: "", Only: OnlyBio})
	case "pyrebeast":
		add(SFAbility{Key: "tumadug", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 10, Range: 7, Dmg: 250, Col: abcFire})
		add(SFAbility{Key: "pyrebeast_fire", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 18, Range: 6, Radius: 3, Dmg: 260, Bld: true, Col: abcFire})
	case "shade_wolf":
		add(SFAbility{Key: "fibigoz", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 20, Range: 6, Radius: 3, Dmg: 230, Spd: .5, Dur: 6})
	case "varnek":
		add(SFAbility{Key: "varnek_mace", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 25, Radius: 3.5, Dmg: 200, Push: 2, Bld: true, Col: abcFire})
		add(SFAbility{Key: "varnek_fires", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 100, Cool: 70, Range: 8, Radius: 4, Dur: 8, Dmg: 450, Col: abcFire})
		fear()
	case "healer":
		add(SFAbility{Key: "mending", Name: "항목", Kind: AbHeal, Tgt: AtAlly, Energy: 25, Cool: 12, Range: 5, Dmg: 100, Add: true})
	}
	return out
}
func mavaSupers(fac string) []SFSuper {
	s := []SFSuper{{Key: fac + "_war_chant", Name: "작전", Desc: "작전", Bld: BMonastery, Age: 1, Kind: SupBuff, Dmg: 1.25, Radius: 6, Dur: 18, Cool: 120, Cost: Cost{G: 80}, Col: hexc(0xc9ad70)}}
	switch fac {
	case "fwc_iron":
		s = append(s, SFSuper{Key: fac + "_dragon_strike", Name: "항목", Desc: "", Bld: BSpecB, Age: 3, Kind: SupStrike, Dmg: 280, Radius: 4, Count: 6, Delay: 4, Cool: 240, Cost: Cost{G: 250}, Col: abcFire})
	case "fwc_atlantica", "fwc_cavern":
		s = append(s, SFSuper{Key: fac + "_pyrebeast", Name: "항목", Desc: "", Bld: BSpecB, Age: 3, Kind: SupSummon, Unit: fac + "_pyrebeast", Count: 1, Dur: 40, Cool: 240, Cost: Cost{G: 250}, Col: abcFire})
	case "fwc_north":
		s = append(s, SFSuper{Key: fac + "_shade_wolf", Name: "항목", Desc: "", Bld: BSpecB, Age: 3, Kind: SupSummon, Unit: fac + "_shade_wolf", Count: 1, Dur: 40, Cool: 240, Cost: Cost{G: 250}, Col: abcStillness})
	}
	return s
}
