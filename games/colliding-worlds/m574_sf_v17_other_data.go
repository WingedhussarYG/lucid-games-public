package main

import "strings"

func v17OtherAdd(keys string, abs ...SFAbility) {
	for _, key := range strings.Fields(keys) {
		for _, a := range abs {
			old, found := g7Abil[key], false
			for i := range old {
				if old[i].Key == a.Key {
					old[i], found = a, true
					break
				}
			}
			if !found {
				old = append(old, a)
			}
			g7Abil[key] = old
		}
	}
}
func v17OtherAbility(key, name, orig string, kind, tgt int, cool, rng float64) SFAbility {
	return SFAbility{Key: key, Name: name, Orig: orig, Kind: kind, Tgt: tgt, Cool: cool, Range: rng, Est: true, Col: abcGold}
}
func init() {
	add := v17OtherAdd
	ability := v17OtherAbility
	custom := func(key, name, orig string, tgt int, cool, rng float64) SFAbility {
		return ability(key, name, orig, AbCustom, tgt, cool, rng)
	}
	cloak := func(key, orig string) SFAbility {
		return SFAbility{Key: key, Name: "항목", Orig: orig, Kind: AbCloak, Tgt: AtSelf, Passive: true, Col: abcCloak}
	}
	passive := func(key, name, desc string) SFAbility {
		return SFAbility{Key: key, Name: name, Orig: desc, Desc: desc, Kind: AbCustom, Tgt: AtSelf, Passive: true, Col: abcGold}
	}
	add("iloin_zone iloin_pobeta iloin_commando irc_assault irc_vanguard kax_raptor barbarian_storm elt_sasokim pactguard_assault_suit pactguard_commander pactguard_ks89 pactguard_dugaki pactguard_ks9 het_corsair het_longstrider krs_ash_strike krs_ash_interceptor irc_gagifod kax_lord_heavy fhr_instigator hxf_gagutul hxf_nenavu", ability("v17_jump", "항목", "항목", AbBlink, AtGround, 25, 9))
	add("khv_shock2", ability("v17_blink_pack", "항목", "항목", AbBlink, AtGround, 20, 10))
	add("ibrebel_shadow", cloak("shadow_stealth", "항목"))
	add("ibrebel_stealth ibrebel_specter ibrebel_gereka ibrebel_harvester ibrebel_commando", cloak("v17_ibrebel_stealth", "항목"))
	add("pactguard_stealth pactguard_ks25", cloak("stealth_field", "항목"))
	add("pactguard_carrier_skiff pactguard_remora barbarian_takitib kmn_nemiko", cloak("v17_infiltrate", "항목"))
	add("fhr_rusitet", cloak("rusitet_shadow", "항목"))
	add("cap_muzobi cap_begomak", cloak("muzobi_camo", "항목"))
	add("cap_apc vel_scout vel_stp_surveyor khv_pipari", cloak("v17_stationary_cloak", "항목"))
	a := custom("v17_etr_coil", "항목", "항목", AtSelf, 30, 0)
	a.Radius, a.Dur = 3.5, 7
	a.Desc = ""
	add("ibrebel_buggy2", a)
	a = custom("v17_etr_grenade", "항목", "항목", AtGround, 30, 7)
	a.Radius, a.Dur = 2.2, 6
	a.Desc = ""
	add("ibrebel_awakened ibrebel_enlightened pactguard_stealth pactguard_ks25", a)
	a = custom("v17_capture", "항목", "항목", AtGround, 1, 1.2)
	a.Bld = true
	a.Desc = ""
	add("iloin_engineer iloin_dasesar ibrebel_saboteur khv_pipari cap_engineer vel_engineer", a)
	a = custom("v17_demolish", "항목", "항목", AtGround, 25, 1.5)
	a.Dmg, a.Bld = 1200, true
	add("iloin_commando ibrebel_commando ibrebel_shadow", a)
	a = custom("v17_deploy", "항목", "항목", AtSelf, 2, 0)
	a.Desc = ""
	add("iloin_rig ibrebel_reckoner pactguard_heavy_suit pactguard_kigivo cfw_cobra cfw_mizuzi cfw_neroku", a)
	a = custom("v17_commandeer", "항목", "항목", AtAlly, 2, 2)
	a.Only = OnlyMech
	a.Desc = ""
	add("ibrebel_effigy", a)
	a = custom("v17_overload", "항목", "항목", AtEnemy, 25, 8)
	a.Dmg, a.Radius = 200, 1.5
	a.Desc = ""
	add("iloin_vikapag", a)
	a = ability("v17_corrupt_heal", "항목", "항목", AbHeal, AtAlly, 8, 6)
	a.Dmg = 100
	add("khv_gakotom", a)
	a = custom("v17_convert_beam", "항목", "항목", AtGround, 20, 4)
	a.Dur = 20
	a.Desc = ""
	add("khv_seduvag khv_dumono", a)
	a = custom("v17_loru", "항목", "항목", AtGround, 1, 5)
	a.Bld = true
	a.Desc = ""
	add("iloin_loru ibrebel_loru khv_droneship cap_loru vel_loru", a)
	a = ability("v17_guide", "항목", "항목", AbBuff, AtAlly, 35, 8)
	a.Dur, a.Mul = 15, 1.35
	add("het_dosire", a)
	a = ability("v17_doom", "항목", "항목", AbBolt, AtEnemy, 35, 9)
	a.Dur, a.Taken = 15, 1.4
	add("het_dosire", a)
	a = custom("dfs_orb", "항목", "항목", AtSelf, 60, 0)
	a.Radius = 5
	a.Desc = ""
	add("sac_lord sac_tomogeg sac_tomb_gikuse", a)
	a = custom("veil_dark", "항목", "항목", AtSelf, 40, 0)
	a.Radius, a.Dur = 4, 20
	a.Desc = ""
	add("sac_lord sac_tomogeg", a)
	add("sac_lord sac_tomogeg", ability("v17_automaton_teleport", "항목", "항목", AbBlink, AtGround, 40, 16))
	a = custom("v17_solar_pulse", "항목", "항목", AtGround, 45, 9)
	a.Radius, a.Dur = 4, 10
	a.Desc = ""
	add("sac_lord sac_tomogeg", a)
	a = custom("v17_phase", "항목", "항목", AtSelf, 60, 0)
	a.Radius, a.Dur = 3, 8
	a.Desc = ""
	add("sac_lord sac_tomogeg", a)
	a.Radius, a.Cool = 0, 30
	a.Desc = ""
	add("sac_reromi", a)
	a = custom("nightmare", "항목", "항목", AtSelf, 45, 0)
	a.Radius, a.Dur = 4, 5
	a.Desc = ""
	add("sac_lord sac_tomogeg", a)
	a = custom("v17_phylactery", "항목", "항목", AtSelf, 45, 0)
	a.Dur = 15
	a.Desc = ""
	add("sac_lord sac_tomogeg", a)
	a = ability("v17_fekatop", "항목", "항목", AbDebuff, AtSelf, 45, 0)
	a.Radius, a.Dur, a.Spd = 5, 10, .5
	add("sac_lord sac_tomogeg", a)
	a = custom("v17_dikepeb", "항목", "항목", AtSelf, 180, 0)
	a.Dur, a.Age = 20, 3
	a.Desc = ""
	add("sac_lord sac_tomogeg", a)
	a = custom("v17_possess", "항목", "항목", AtEnemy, 60, 2)
	a.Only = OnlyMech
	a.Desc = ""
	add("sac_destroyer_lord", a)
	a = ability("v17_automaton_stillness", "항목", "항목", AbBlast, AtGround, 35, 8)
	a.Radius, a.Stun = 2, 7
	add("sac_destroyer_lord", a)
	a = custom("v17_scarabs", "항목", "항목", AtSelf, 30, 0)
	a.Desc = ""
	add("sac_tomb_gikuse", a)
	a = custom("v17_summoning", "항목", "항목", AtGround, 45, 999)
	a.Desc = ""
	add("sac_warrior sac_semata", a)
	add("pactguard_envoy", passive("greater_good", "항목", "항목"))
	a = custom("v17_holo", "항목", "항목", AtAlly, 40, 7)
	a.Dur, a.Count = 30, 1
	a.Desc = ""
	add("pactguard_envoy", a)
	a = ability("v17_bodyguard", "항목", "항목", AbSummon, AtGround, 90, 5)
	a.Count, a.Unit, a.Dur = 3, "pactguard_line_trooper", 60
	add("pactguard_envoy", a)
	a = ability("v17_air_strike", "항목", "항목", AbBlast, AtGround, 90, 20)
	a.Radius, a.Dmg, a.Bld = 3, 240, true
	add("pactguard_envoy", a)
	a = ability("v17_photon", "항목", "항목", AbBlast, AtGround, 30, 6)
	a.Radius, a.Dmg, a.Push, a.Only = 2, 65, 1.5, OnlyBio
	add("pactguard_line_trooper", a)
	a = ability("v17_gidaram", "항목", "항목", AbBolt, AtEnemy, 20, 10)
	a.Dur, a.Taken = 15, 1.4
	add("pactguard_pathfinder", a)
	a = ability("v17_missile_barrage", "항목", "항목", AbBlast, AtGround, 40, 11)
	a.Radius, a.Dmg = 2.7, 180
	add("pactguard_robabo", a)
	a = ability("v17_koragon_drones", "항목", "항목", AbSummon, AtGround, 30, 4)
	a.Count, a.Unit, a.Dur = 3, "pactguard_kkr_drone", 30
	add("pactguard_koragon", a)
	a = custom("v17_feral_leap", "항목", "항목", AtEnemy, 25, 7)
	a.Dmg, a.Stun, a.Only = 60, 2, OnlyBio
	add("pactguard_pogako pactguard_pogako_hound", a)
	a = custom("v17_cannibalise", "항목", "항목", AtGround, 8, 2)
	a.Desc = ""
	add("pactguard_pogako", a)
	sfAddBurrower("pactguard_kkr_drone", SFDig{Down: 1, Up: .5, Cast: true, Name: "항목"})
	a = custom("lodage_jack", "항목", "항목", AtEnemy, 60, 1.5)
	a.Only = OnlyMech
	a.Desc = ""
	add("cfw_lodage cfw_mafoga cfw_bonado cfw_munizu", a)
	a = custom("v17_lodage_slam", "항목", "항목", AtEnemy, 25, 7)
	a.Dmg, a.Radius = 90, 2
	add("cfw_lodage cfw_mafoga cfw_bonado cfw_munizu", a)
	a = custom("v17_smoke", "항목", "항목", AtGround, 35, 10)
	a.Radius, a.Dur = 3.5, 15
	a.Desc = ""
	add("cfw_nightingale", a)
	a = ability("v17_grenade", "항목", "항목", AbBlast, AtGround, 20, 6)
	a.Radius, a.Dmg = 1.7, 55
	add("cfw_lineman cfw_pusi", a)
	a = custom("v17_ram", "항목", "항목", AtEnemy, 25, 6)
	a.Dmg, a.Stun = 100, 2
	add("cfw_ganimu cfw_mubopos hxf_chopper", a)
	a = ability("v17_vortex", "항목", "항목", AbStorm, AtGround, 50, 8)
	a.Radius, a.Dur, a.Dmg, a.Spd = 3, 6, 180, .3
	add("has_zufafos", a)
	a = ability("v17_spores", "항목", "항목", AbSummon, AtGround, 30, 8)
	a.Unit, a.Count, a.Dur = "kmn_spore", 3, 45
	add("kmn_harpy kmn_kosagi", a)
	a = ability("v17_void_mine", "항목", "항목", AbBlast, AtGround, 40, 4)
	a.Radius, a.Dmg = 3, 180
	add("fhr_fitonuv", a)
	a = custom("v17_self_destruct", "항목", "항목", AtSelf, 1, 0)
	a.Radius, a.Dmg = 3.5, 400
	add("vel_gosakav", a)
	add("cap_stp_warden", passive("v17_guard_aura", "항목", "항목"))
	add("evx_repufuf_sword", passive("v17_strength_numbers", "항목", "항목"))
	add("kkr_shield kkr_shield2", passive("v17_mobile_shield", "항목", "항목"))
	for _, fac := range strings.Fields("kdaux velokia obsidianguild reconcorps bronzex gavin yamin eva marchleague kakaruku pactguard spacecorp blightform amberhivers resistance capasia eltha exilefleet barbarians kabilareap kabilafleet crownsquad republic guard ibrebel empire remnant automata hetebozan iloin rebels synod ironcohort columbia fallenhet krasia hellhost") {
		sfExtraUnits[fac] = append(sfExtraUnits[fac], v17OtherSetup)
	}
	sfTickHooks = append(sfTickHooks, func(g *Game, dt float64) { g.v17OtherUpdate(dt) })
	for _, k := range strings.Fields("v17_etr_coil v17_etr_grenade v17_capture v17_demolish v17_deploy v17_commandeer v17_overload v17_convert_beam v17_loru dfs_orb veil_dark v17_solar_pulse v17_phase nightmare v17_phylactery v17_dikepeb v17_possess v17_scarabs v17_summoning v17_holo v17_feral_leap v17_cannibalise lodage_jack v17_lodage_slam v17_smoke v17_ram v17_self_destruct") {
		sfAbCustom[k] = v17OtherCast
		sfAbCustomAI[k] = v17OtherAI
	}
}
func v17OtherSetup(f *SFFaction) {
	v17OtherExtraSetup(f)
	for _, su := range f.Units {
		if strings.HasSuffix(su.Key, "_power") || strings.HasSuffix(su.Key, "_power_autom") {
			v17OtherAdd(su.Key, SFAbility{Key: "v17_mobile_power", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Passive: true, Desc: ""})
		}
		if su.Key == "kkr_shield" || su.Key == "kkr_shield2" {
			su.Heal = 0
			oldTune := su.Tune
			su.Tune = func(u *UnitData) {
				if oldTune != nil {
					oldTune(u)
				}
				u.Heal = 0
			}
			su.Note = ""
		}
	}
}
