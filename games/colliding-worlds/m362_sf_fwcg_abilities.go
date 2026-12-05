package main

func reseAb(a SFAbility) *SFAbility {
	a.Key = "rese_" + a.Key
	if a.Orig == "" {
		a.Orig = "세계관"
	}
	if a.Col == (RGB{}) {
		a.Col = hexc(0xc7deb1)
	}
	return &a
}

func reseLeadership(key, name string) *SFAbility {
	return reseAb(SFAbility{Key: key, Name: name, Kind: AbBuff, Tgt: AtSelf, Cool: 45, Radius: 5, Dur: 18, Mul: 1.2, Taken: .85,
		Desc: ""})
}

func reseAbilities(fac, key string) []*SFAbility {
	heal := func() *SFAbility {
		return reseAb(SFAbility{Key: "dobavi", Name: "항목", Kind: AbHeal, Tgt: AtSelf, Cool: 45, Radius: 4, Dmg: 160})
	}
	strike := func(k, name string, dmg float64) *SFAbility {
		return reseAb(SFAbility{Key: k, Name: name, Kind: AbBolt, Tgt: AtEnemy, Cool: 22, Range: 8, Dmg: dmg})
	}
	switch key {
	case "altarin":
		return []*SFAbility{heal(), reseAb(SFAbility{Key: "sesibar", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 55, Dur: 18, Mul: 1.7, Taken: .65}),
			reseAb(SFAbility{Key: "tatapu", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 40, Radius: 4, Stun: 3, Push: 1.5}),
			reseAb(SFAbility{Key: "army_dead", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 100, Cool: 100, Range: 6, Unit: fac + "_dead", Count: 5, Dur: 30, Age: 3})}
	case "mavren":
		return []*SFAbility{reseAb(SFAbility{Key: "wizard_blast", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 18, Range: 5, Radius: 2.5, Dmg: 100, Push: 2}),
			reseAb(SFAbility{Key: "lightning_sword", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 55, Cool: 40, Range: 7, Radius: 2, Dmg: 250, Dur: 4, Bld: true}),
			strike("nakefu_light", "항목", 240), reseAb(SFAbility{Key: "word_power", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Energy: 100, Cool: 100, Radius: 6, Dmg: 260, Push: 3, Age: 3})}
	case "zefemo":
		return []*SFAbility{reseAb(SFAbility{Key: "horn_goldmarch", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 45, Radius: 5, Stun: 5}), reseLeadership("goldmarch_leadership", "항목")}
	case "gubera", "vobelep":
		return []*SFAbility{strike("wounding_arrow", "항목", 170), reseLeadership("ranger_leadership", "항목")}
	case "zoturu", "dol_futuvo", "dadeke":
		return []*SFAbility{reseLeadership("mounted_inspiration", "항목"), reseAb(SFAbility{Key: "glorious_charge", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 65, Radius: 4, Dur: 12, Mul: 1.35, Spd: 1.35, Taken: .35, Age: 2})}
	case "fufalu":
		return []*SFAbility{strike("spear_throw", "항목", 190), reseLeadership("horse_lord", "항목")}
	case "tibovo":
		return []*SFAbility{strike("smite", "항목", 220), reseAb(SFAbility{Key: "ridakan", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 45, Dur: 15, Taken: .45}), reseAb(SFAbility{Key: "disguise", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 45, Dur: 15})}
	case "divero":
		return []*SFAbility{heal(), reseAb(SFAbility{Key: "blightform", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 60, Range: 7, Radius: 3.5, Dmg: 160, Push: 3, Stun: 1.5})}
	case "vellian":
		return []*SFAbility{heal(), reseLeadership("elven_leadership", "항목"), reseAb(SFAbility{Key: "povibev", Name: "항목", Kind: AbReveal, Tgt: AtGround, Cool: 35, Range: 18, Radius: 8, Dur: 25}),
			reseAb(SFAbility{Key: "dinekur", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 90, Cool: 80, Range: 8, Radius: 3, Dmg: 240, Dur: 8, Spd: .4, Age: 3})}
	case "teraref":
		return []*SFAbility{reseAb(SFAbility{Key: "blade_purity", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 50, Dur: 18, Mul: 1.7, Taken: .55}), reseAb(SFAbility{Key: "gale_rider", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 40, Dur: 14, Spd: 1.5, Taken: .75})}
	case "zizave":
		return []*SFAbility{reseLeadership("disoge_leadership", "항목"), strike("golden_arrow", "항목", 220)}
	case "elenvar":
		return []*SFAbility{reseAb(SFAbility{Key: "hawk_strike", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 18, Range: 9, Radius: 1.5, Dmg: 120}),
			reseLeadership("train_archers", "항목"), reseAb(SFAbility{Key: "arrow_wind", Name: "항목", Kind: AbStorm, Tgt: AtGround, Cool: 70, Range: 10, Radius: 3.2, Dmg: 280, Dur: 6, Age: 3})}
	case "amarion":
		return []*SFAbility{reseAb(SFAbility{Key: "move_unseen", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 60, Radius: 3, Dur: 18}),
			reseAb(SFAbility{Key: "deadeye", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 40, Dur: 15, Mul: 1.65}), strike("thorn_vengeance", "항목", 300)}
	case "defaka_warrior":
		return []*SFAbility{reseAb(SFAbility{Key: "weapon_song", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 50, Dur: 15, Mul: 1.5, Taken: .6}),
			reseAb(SFAbility{Key: "defaka_bombard", Name: "항목", Kind: AbStorm, Tgt: AtGround, Cool: 35, Range: 8, Radius: 2, Dmg: 145, Dur: 4})}
	case "zufuran":
		return []*SFAbility{reseLeadership("ent_moot", "항목"), reseAb(SFAbility{Key: "rock_throw", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 28, Range: 10, Radius: 2.5, Dmg: 170, Bld: true})}
	case "merisan":
		return []*SFAbility{reseAb(SFAbility{Key: "merisan_blast", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 22, Range: 7, Radius: 3, Dmg: 170, Push: 3}),
			reseAb(SFAbility{Key: "tornado", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 100, Cool: 95, Range: 9, Radius: 5, Dmg: 360, Dur: 10, Spd: .35})}
	case "defato":
		return []*SFAbility{reseAb(SFAbility{Key: "slam", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 22, Range: 3, Radius: 2, Dmg: 130, Push: 1.5, Bld: true}),
			reseAb(SFAbility{Key: "shake_foundations", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 55, Range: 4, Radius: 2, Dmg: 300, Bld: true}),
			reseAb(SFAbility{Key: "shatter_hammer", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 85, Radius: 5, Dmg: 220, Stun: 2, Age: 3})}
	case "durven":
		return []*SFAbility{strike("axe_throw", "항목", 150), reseAb(SFAbility{Key: "leap_attack", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 30, Range: 4, Radius: 2.5, Dmg: 170, Stun: 1.5}),
			reseAb(SFAbility{Key: "slayer", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 65, Dur: 20, Mul: 1.8, Spd: 1.4, Taken: .75})}
	case "tizu":
		return []*SFAbility{reseLeadership("king_tizu", "항목"), reseAb(SFAbility{Key: "mighty_rage", Name: "항목", Kind: AbHeal, Tgt: AtSelf, Cool: 50, Radius: 5, Dmg: 180}),
			reseAb(SFAbility{Key: "royal_guard", Name: "항목", Kind: AbSummon, Tgt: AtGround, Cool: 90, Range: 5, Unit: fac + "_royal_guard", Count: 4, Dur: 40, Age: 3})}
	case "brand":
		return []*SFAbility{reseAb(SFAbility{Key: "slam_shot", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 22, Range: 8, Radius: 1.8, Dmg: 130, Push: 2}), reseLeadership("vale_training", "항목"), strike("beast_slayer", "항목", 260)}
	case "bavuvo":
		return []*SFAbility{strike("bavuvo_axes", "항목", 85), reseAb(SFAbility{Key: "feberoz", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 50, Dur: 15, Mul: 1.8, Taken: .6})}
	case "vosako", "fufuba", "babivo":
		return []*SFAbility{reseLeadership("transylv_kings", "항목"), reseAb(SFAbility{Key: "northern_resolve", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 60, Radius: 4, Dur: 18, Taken: .55, Add: true}),
			reseAb(SFAbility{Key: "tamoneg_sight", Name: "항목", Kind: AbReveal, Tgt: AtGround, Cool: 45, Range: 16, Radius: 7, Dur: 25, Add: true})}
	case "healer":
		return []*SFAbility{reseAb(SFAbility{Key: "healing_herbs", Name: "항목", Kind: AbHeal, Tgt: AtAlly, Cool: 20, Range: 5, Dmg: 90, Add: true})}
	case "battleship":
		return []*SFAbility{reseAb(SFAbility{Key: "ship_volley", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 28, Range: 8, Radius: 1.8, Dmg: 105, Add: true})}
	case "stormship":
		return []*SFAbility{reseAb(SFAbility{Key: "sea_whirlpool", Name: "항목", Kind: AbStorm, Tgt: AtGround, Cool: 60, Range: 6, Radius: 3, Dmg: 240, Dur: 8, Spd: .3, Desc: ""})}
	}
	return nil
}

func reseSupers(fac string) []SFSuper {
	col := hexc(0xd4dfae)
	out := []SFSuper{{Key: fac + "_rally", Name: "작전", Desc: "작전", Bld: BWonder, Age: 3, Cool: 160, Cost: Cost{F: 150, G: 150}, Kind: SupBuff, Radius: 8, Dmg: 1.35, Dur: 22, Col: col}}
	switch fac {
	case "fwc_talons":
		out = append(out, SFSuper{Key: fac + "_tosepi_allies", Name: "항목", Desc: "", Bld: BCastle, Age: 3, Cool: 200, Cost: Cost{F: 180, G: 160}, Kind: SupSummon, Unit: fac + "_puzapez", Count: 5, Dur: 60, Col: col})
	case "fwc_aurelian":
		out = append(out, SFSuper{Key: fac + "_kuli", Name: "항목", Desc: "", Bld: BWonder, Age: 3, Cool: 220, Cost: Cost{W: 200, G: 180}, Kind: SupSummon, Unit: fac + "_ent", Count: 2, Dur: 50, Col: col})
	case "fwc_veinguard":
		out = append(out, SFSuper{Key: fac + "_barrage", Name: "항목", Desc: "", Bld: BWonder, Age: 3, Cool: 200, Cost: Cost{W: 200, S: 120}, Kind: SupStrike, Count: 8, Radius: 4, Dmg: 85, Delay: 2, Col: col})
	case "fwc_transylvania":
		out = append(out, SFSuper{Key: fac + "_rangers", Name: "항목", Desc: "", Bld: BCastle, Age: 3, Cool: 180, Cost: Cost{F: 150, G: 150}, Kind: SupSummon, Unit: fac + "_ranger", Count: 5, Dur: 60, Col: col})
	}
	return out
}
