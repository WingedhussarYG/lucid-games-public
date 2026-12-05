package main

const v20BDACSignatureResearch = 79720

var v20BDACSegmentKeys = []string{"bdac20_segment_shard", "bdac20_segment_disc", "bdac20_segment_tibama", "bdac20_segment_toxin"}

func init() {
	add := func(units, key, name, desc, original string, target int, cooldown, distance float64) {
		a := v17OtherAbility(key, name, original, AbCustom, target, cooldown, distance)
		a.Desc = desc
		v17OtherAdd(units, a)
		sfAbCustom[key] = v20BDACCast
		sfAbCustomAI[key] = v20NUKALI
	}
	add("iloin_rifle iloin_rifle2", "bdac20_dig_in", "항목", "", "", AtGround, 30, 2)
	add("iloin_apc", "bdac20_mines", "항목", "", "", AtGround, 25, 3)
	add("iloin_rifle iloin_rifle2 iloin_missile iloin_grenadier iloin_sniper iloin_engineer iloin_dasesar iloin_zone iloin_pobeta iloin_commando iloin_nelazu iloin_nelazu2 iloin_punigal iloin_punigal2 iloin_apc iloin_slingshot iloin_gibisip iloin_vikapag iloin_brawler iloin_maka", "bdac20_transport", "항목", "", "", AtSelf, 45, 0)
	add("ibrebel_militant ibrebel_rocket ibrebel_saboteur ibrebel_fanatic ibrebel_bh ibrebel_bh2 ibrebel_shadow ibrebel_commando ibrebel_bike ibrebel_buggy ibrebel_buggy2 ibrebel_scorpion ibrebel_scorpion2", "bdac20_transport", "항목", "", "", AtSelf, 45, 0)
	v17OtherAdd("iloin_sniper", SFAbility{Key: "bdac20_sniper_cloak", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Passive: true, Est: true, Desc: ""})
	add("iloin_nazegap", "bdac20_bombs", "항목", "", "", AtSelf, 3, 0)
	add("iloin_nazegap", "bdac20_missiles", "항목", "", "", AtSelf, 3, 0)
	add("ibrebel_saboteur", "bdac20_bizegeg", "항목", "", "", AtGround, 25, 4)
	add("ibrebel_beam", "bdac20_reflect", "항목", "", "", AtGround, 5, 19)
	add("ibrebel_beam", "bdac20_supercharge", "항목", "", "", AtGround, 20, 7)
	add("ibrebel_venom", "bdac20_signature", "항목", "", "", AtSelf, 45, 0)
	for i := range g7Abil["ibrebel_venom"] {
		if g7Abil["ibrebel_venom"][i].Key == "bdac20_signature" {
			g7Abil["ibrebel_venom"][i].ReqTech = v20BDACSignatureResearch
		}
	}
	add("khv_zipove", "bdac20_attach", "항목", "", "", AtAlly, 3, 2)
	add("khv_homing khv_visuzir khv_kegidun khv_gakotom khv_seduvag khv_annihilator khv_dumono", "bdac20_detach", "항목", "", "", AtSelf, 3, 0)
	add("khv_bodigek khv_zomili", "kabilareap_mc", "항목", "", "", AtEnemy, 20, 8)
	add("khv_bodigek khv_zomili", "bdac20_structure_mc", "항목", "", "", AtGround, 20, 8)
	add("khv_cultist", "cultist_mc", "항목", "", "", AtEnemy, 20, 7)
	add("khv_zomili", "bdac20_area_mc", "항목", "", "", AtGround, 50, 8)
	for i, name := range []string{"항목", "항목", "항목", "항목"} {
		desc := []string{
			"",
			"",
			"",
			"",
		}[i]
		add("khv_mechazafo", v20BDACSegmentKeys[i], name, desc, "", AtSelf, 2, 0)
	}
	add("khv_donoze", "bdac20_agitation", "항목", "", "", AtGround, 25, 7)
	add("khv_hexapod", "bdac20_hex_teleport", "항목", "", "", AtGround, 30, 14)
	v17OtherAdd("khv_hexapod", SFAbility{Key: "bdac20_recycle", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Passive: true, Est: true, Desc: ""})
	v17OtherAdd("iloin_valo", SFAbility{Key: "bdac20_harvest", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Passive: true, Est: true, Desc: ""})

	v19BDACCapacities["iloin_foxhole"] = 2
	sfExtraUnits["iloin"] = append(sfExtraUnits["iloin"], func(f *SFFaction) {
		f.U(SFUnit{Key: "iloin_foxhole", Name: "항목", Desc: "", Role: RScout, Bld: NumBKinds, HP: 350, H: 1, Cost: &Cost{}, Tune: func(u *UnitData) { ith17Still(u); u.Garrison = 2; u.MA, u.PA = 4, 8 }})
		f.U(SFUnit{Key: "iloin_minefield", Name: "항목", Desc: "", Role: RScout, Bld: NumBKinds, HP: 10, H: .3, Cost: &Cost{}, Tune: ith17Still})
		f.U(SFUnit{Key: "iloin_ox_transport", Name: "항목", Desc: "", Role: RAirTrans, Bld: NumBKinds, HP: 150, H: 3, Cost: &Cost{G: 50}, Tune: v20BDACTransportTune})
	})
	sfExtraUnits["ibrebel"] = append(sfExtraUnits["ibrebel"], func(f *SFFaction) {
		f.U(SFUnit{Key: "ibrebel_netikel_transport", Name: "항목", Desc: "", Role: RAirTrans, Bld: NumBKinds, HP: 150, H: 3, Cost: &Cost{G: 50}, Tune: v20BDACTransportTune})
		f.Techs = append(f.Techs, SFTech{ID: v20BDACSignatureResearch, Bld: BUniversity, Age: 3, Name: "항목", Cost: Cost{W: 100, G: 150}, Time: 40, Desc: ""})
	})
	for _, key := range []string{"iloin_foxhole", "iloin_minefield", "iloin_ox_transport", "ibrebel_netikel_transport"} {
		ith17MorphOnly[key] = true
	}

	sfExtraUnits["iloin"] = append(sfExtraUnits["iloin"], func(f *SFFaction) { f.byKey["iloin_nazegap"].AA = 1 })
	sfTickHooks = append(sfTickHooks, v20BDACTick)
}

func v20BDACTransportTune(u *UnitData) {
	u.Garrison, u.Atk, u.Attacks = 1, 0, nil
}

func v20BDACNoPop(e *Ent) bool {
	k := v17OtherKey(e)
	return k == "iloin_foxhole" || k == "iloin_minefield"
}
