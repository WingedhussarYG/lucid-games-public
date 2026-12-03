package main

import "strings"

func v20RosterAdd(keys string, a SFAbility, evidence, source, adaptation string) {
	a.Est = true
	a.Add = evidence == "project"
	if a.Orig == "" {
		a.Orig = "세계관"
	}
	v17OtherAdd(keys, a)

}

func v20RosterAbility(key, name string, kind, tgt int, cool, rng float64, desc string) SFAbility {
	return SFAbility{Key: key, Name: name, Kind: kind, Tgt: tgt, Cool: cool, Range: rng, Desc: desc, Col: abcGold}
}

func init() {
	project := func(keys string, a SFAbility, source string) {
		v20RosterAdd(keys, a, "project", source, a.Desc)
	}
	author := func(keys string, a SFAbility, source string) {
		a.Orig = "세계관"
		v20RosterAdd(keys, a, "author", source, a.Desc)
	}
	passive := func(key, name, desc string) SFAbility {
		a := v20RosterAbility(key, name, AbCustom, AtSelf, 0, 0, desc)
		a.Passive = true
		return a
	}
	const overview = "UA-BETA-OVERVIEW"
	const changes = "UA-BETA-UNIT-CHANGELOG"
	author("kmn_tyrant kmn_dekudom kmn_warrior kmn_kosuler kmn_gidopus kmn_nobumap", passive("v20_synapse", "항목", "항목"), "KONODOT-0.45-README; UA-BETA-UNIT-CHANGELOG")
	project("elt_saint elt_roponuf elt_mazane elt_munigum elt_fozemo", passive("v20_saint_rebirth", "항목", "항목"), "sf_exu_eltha.go")
	author("elt_arch_angel", passive("v20_angel_rebirth", "항목", "항목"), "UA-1.85-CHANGELOG")
	a := v20RosterAbility("summary_exec", "항목", AbCustom, AtAlly, 45, 3, "")
	a.Radius, a.Dur, a.Only = 5, 15, OnlyBio
	project("enf_kidavom", a, "sf_exu_guard.go; sf_g7_data_wh.go")
	project("kax_plague kax_champ_salavi fhr_warrior fhr_rotuge", passive("v20_poison", "항목", "항목"), "sf_exu_kdaux.go; sf_exu_fallenhet.go")
	project("kax_brass_scorpion", passive("v20_death_blast", "항목", "항목"), "sf_exu_kdaux.go")
	project("kax_icon", passive("v20_icon_aura", "항목", "항목"), "sf_exu_kdaux.go")
	project("barbarian_komalo", passive("v20_mob", "항목", "항목"), "sf_exu_barbarians.go")
	project("barbarian_befedav", passive("v20_naleme_aura", "항목", "항목"), "sf_exu_barbarians.go")
	project("barbarian_kuriri", passive("v20_muba_field", "항목", "항목"), "sf_exu_barbarians.go")
	a = v20RosterAbility("v20_muba_repair", "항목", AbHeal, AtAlly, 18, 5, "")
	a.Dmg, a.Only = 120, OnlyMech
	project("barbarian_kuriri", a, "sf_exu_barbarians.go")
	project("kmn_fenuvi", passive("v20_tyrant_guard", "항목", "항목"), "sf_exu_kabilafleet.go")
	a = v20RosterAbility("v20_brood", "항목", AbCustom, AtSelf, 30, 0, "")
	a.Unit, a.Count = "kmn_firinat", 3
	project("kmn_temorop", a, "sf_exu_kabilafleet.go")
	author("kmn_temorop", passive("v20_temorop_aura", "항목", "항목"), changes)
	a = v20RosterAbility("v20_bioelectric", "항목", AbBlast, AtSelf, 28, 0, "")
	a.Radius, a.Dmg, a.Stun = 3, 120, 2
	author("kmn_kifiza", a, changes)
	a = v20RosterAbility("v20_dapugif", "항목", AbBlast, AtGround, 30, 7, "")
	a.Radius, a.Dmg, a.Dur, a.Spd = 2, 90, 5, .5
	author("kmn_kifiza", a, changes)
	project("kmn_pazadet", a, "sf_exu_kabilafleet.go")
	a = v20RosterAbility("v20_tunnel", "항목", AbBlink, AtGround, 35, 12, "")
	project("kmn_kifiza", a, "sf_exu_kabilafleet.go")
	sfAddBurrower("kmn_nifati", SFBurrow{Move: true, Speed: .9, Name: "항목", Est: true, Add: true})

	a = v20RosterAbility("v20_mesiteb", "항목", AbCustom, AtSelf, 35, 0, "")
	a.Unit, a.Count, a.Age = "kmf_panilog", 2, 2
	author("kmf_zuzo", a, overview)
	a = v20RosterAbility("v20_salavi_mend", "항목", AbCustom, AtSelf, 50, 0, "")
	a.Radius, a.Dur = 5, 10
	author("kmf_zuzo", a, overview)
	a = v20RosterAbility("v20_plague_rust", "항목", AbDebuff, AtSelf, 35, 0, "")
	a.Radius, a.Dur, a.Taken, a.Only = 4, 12, 1.25, OnlyMech
	author("kmf_pebazug", a, overview)
	a = v20RosterAbility("v20_hellspawn_step", "항목", AbBlink, AtGround, 30, 9, "")
	a.Age = 2
	author("kmf_refigof kmf_refigof_nebi", a, overview)
	project("fhr_buzano", passive("v20_soul_siphon", "항목", "항목"), "")
	project("sac_barge", passive("v20_liposo", "항목", "항목"), "sf_exu_automata.go")
	project("sac_pariah", passive("v20_pariah_dread", "항목", "항목"), "sf_exu_automata.go")
	a = v20RosterAbility("v20_gravity_web", "항목", AbBlast, AtSelf, 35, 0, "")
	a.Radius, a.Dmg, a.Dur, a.Spd, a.Push, a.Only = 6, 80, 6, .4, -2, OnlyAir
	project("sac_obelisk", a, "sf_exu_automata.go")
	project("sac_spirit_barge", passive("v20_repair_ark", "항목", "항목"), "sf_exu_automata.go")
	a = v20RosterAbility("dfs_orb", "항목", AbCustom, AtSelf, 60, 0, "")
	a.Radius = 4
	project("sac_spirit_barge", a, "sf_exu_automata.go")
	a = v20RosterAbility("v20_vox_barrage", "항목", AbStorm, AtGround, 60, 14, "")
	a.Radius, a.Dur, a.Dmg, a.Bld = 2.5, 4, 180, true
	project("enf_vox", a, "sf_exu_guard.go")
	a = v20RosterAbility("v20_valor", "항목", AbBuff, AtSelf, 40, 0, "")
	a.Radius, a.Dur, a.Mul, a.Taken = 5, 15, 1.25, .8
	author("enf_general", a, overview)
	a = v20RosterAbility("v20_fonagi", "항목", AbBlast, AtSelf, 35, 0, "")
	a.Radius, a.Stun, a.Dur, a.Mul, a.Only = 3, 2, 6, .8, OnlyBio
	project("het_dufope kax_raptor", a, "sf_exu_hetebozan.go; sf_exu_kdaux.go")
	project("het_night_spinner", passive("v20_monofilament", "항목", "항목"), "sf_exu_hetebozan.go")
	for _, keys := range []string{"irc_scout irc_scout_sniper", "het_ranger", "krs_death_cult"} {
		a = passive("v20_infiltrate", "항목", "항목")
		a.Kind = AbCloak
		project(keys, a, "sf_exu_ironcohort.go; sf_exu_hetebozan.go; sf_exu_krasia.go")
	}
	a = passive("v20_kinesi_cloak", "항목", "항목")
	a.Age = 2
	author("enf_kinesi", a, overview)
	project("bronzex_tizuro bronzex_tizuro_veteran krs_gk_nigufut", passive("v20_detector", "항목", "항목"), "sf_stp_bronzex.go; sf_exu_krasia.go")
	author("bronzex_nusure", passive("v20_detector", "항목", "항목"), "EF-FORCES-OF-CORRUPTION")
	author("bronzex_nusure", passive("v20_force_hunter", "항목", "항목"), "EF-1.1-RELEASE; EF-1.5.4-CHANGELOG")
	project("marchleague_fanafad bronzex_fanafad", passive("v20_native_shield", "항목", "항목"), "sf_stp_marchleague.go; sf_stp_bronzex.go")
	project("het_wave_serpent krs_scholars", passive("v20_native_shield", "항목", "항목"), "sf_exu_hetebozan.go; sf_exu_krasia.go")
	const oldUA = "UA-1.85-CHANGELOG"
	a = v20RosterAbility("v20_saint_guard", "항목", AbBuff, AtSelf, 90, 0, "")
	a.Radius, a.Dur, a.Taken = 4, 8, .15
	author("elt_saint elt_roponuf elt_mazane elt_munigum elt_fozemo", a, oldUA)
	a = v20RosterAbility("v20_hunter_killer", "항목", AbBolt, AtEnemy, 45, 12, "")
	a.Dmg, a.Only = 200, OnlyMech
	author("elt_galanep elt_galanep_mk2", a, oldUA)
	a = v20RosterAbility("v20_hospitaller_jump", "항목", AbBlink, AtGround, 30, 9, "")
	a.Age = 3
	author("elt_makagaf", a, oldUA)
	a = v20RosterAbility("v20_commander_barrage", "항목", AbBlast, AtGround, 55, 10, "")
	a.Radius, a.Dmg, a.Bld = 2.5, 160, true
	author("pactguard_commander pactguard_xv89", a, oldUA)
	a = passive("v20_ethereal_shield", "항목", "항목")
	a.Age = 3
	author("pactguard_ethereal", a, oldUA)
	author("barbarian_kiladub", passive("v20_detector", "항목", "항목"), oldUA)
	a = v20RosterAbility("v20_gukufu_grenade", "항목", AbBlast, AtGround, 25, 6, "")
	a.Radius, a.Dmg = 1.5, 55
	author("barbarian_gikugo", a, oldUA)
	a = v20RosterAbility("v20_gukufu_tedupa", "항목", AbBuff, AtSelf, 60, 0, "")
	a.Radius, a.Dur, a.Mul, a.Spd = 5, 10, 1.2, 1.1
	author("barbarian_gikugo", a, oldUA)
	a = v20RosterAbility("v20_mega_zap", "항목", AbBolt, AtEnemy, 35, 8, "")
	a.Dmg, a.Stun = 100, 3
	author("barbarian_rudigu", a, oldUA)
	a = v20RosterAbility("v20_nuclear_bomb", "항목", AbCustom, AtGround, 180, 6, "")
	a.Radius, a.Dmg, a.Bld = 5, 700, true
	author("barbarian_panopif", a, oldUA)
	a = v20RosterAbility("v20_bomb_charge", "항목", AbCustom, AtSelf, 30, 0, "")
	a.Dur, a.Mul = 20, 2
	author("barbarian_lokezeb", a, oldUA)
	a = v20RosterAbility("v17_deploy", "항목", AbCustom, AtSelf, 2, 0, "")
	author("elt_capitol", a, changes)

	for _, key := range strings.Fields("summary_exec v20_brood v20_mesiteb v20_salavi_mend v20_nuclear_bomb v20_bomb_charge") {
		sfAbCustom[key] = v20RosterCast
		sfAbCustomAI[key] = v20RosterAI
	}
	for _, faction := range strings.Fields("ironcohort guard kdaux hellhost hetebozan automata barbarians eltha pactguard fallenhet krasia kabilafleet") {
		sfAddUnits(faction, func(f *SFFaction) {

			for _, u := range f.Units {
				if u.Role != RNavalLight && u.Role != RNaval && u.Role != RNavalHeavy && u.Role != RNavalAA {
					continue
				}
				u.Src = "game"
				if !strings.Contains(u.Note, "게임용 추가") {
					u.Note = strings.TrimSpace(u.Note + "")
				}
			}
		})
	}
	sfTickHooks = append(sfTickHooks, v20RosterTick)
}
