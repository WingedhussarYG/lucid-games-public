package main

import "strings"

const v20RypWorm = "cap_ramafun"

func v20RypAbility(keys, key, name, source, desc string, tgt int, cool, radius float64) {
	a := v17OtherAbility(key, name, source, AbCustom, tgt, cool, 0)
	a.Radius, a.Desc = radius, desc
	ith17Set(keys, a)
	sfAbCustom[key], sfAbCustomAI[key] = v20RypCast, v20RypAI
}

func v20RypPassive(keys, key, name, source, desc string, estimated bool) {
	ith17Set(keys, SFAbility{Key: key, Name: name, Orig: source, Desc: desc, Kind: AbCustom, Tgt: AtSelf, Passive: true, Est: estimated})
}

func init() {
	v20RypPassive("vel_pebudu", "v20_pebudu", "항목", "항목", "", false)
	v20RypAbility("vel_flamer vel_mesilib evx_incinerator", "v20_ignite_pebudu", "항목", "항목", "항목", AtGround, 2, 0)
	for _, k := range strings.Fields("vel_flamer vel_mesilib evx_incinerator") {
		for i := range g7Abil[k] {
			if g7Abil[k][i].Key == "v20_ignite_pebudu" {
				g7Abil[k][i].Range = 4
			}
		}
	}
	v20RypAbility("cap_begomak", "v20_sorula", "항목", "항목", "항목", AtSelf, 75, 0)
	v20RypAbility(v20RypWorm, "v20_dismount", "항목", "항목", "항목", AtSelf, 1, 0)
	v20RypPassive("cap_harvester vel_harvester evx_harvester", "v20_worm_risk", "항목", "항목", "", true)
	v20RypPassive("cap_muzobi cap_begomak", "v20_penabuv", "항목", "항목", "", false)
	v20RypPassive("cap_apc", "v20_apc", "항목", "항목", "", true)
	v20RypPassive("cap_repair", "v20_repair", "항목", "항목", "", false)
	v20RypPassive("cap_sniper", "v20_sniper", "항목", "항목", "", true)
	v20RypPassive("vel_flamer vel_mesilib", "v20_flame_stream", "항목", "항목", "", true)
	v20RypPassive("cap_nipemu vel_gunship", "v20_rearm", "항목", "항목", "", true)
	v20RypAbility("vel_daroze", "v20_sufino_cut", "항목", "항목", "항목", AtGround, 8, 1.5)
	for i := range g7Abil["vel_daroze"] {
		if g7Abil["vel_daroze"][i].Key == "v20_sufino_cut" {
			g7Abil["vel_daroze"][i].Range = 1.5
		}
	}
	v20RypAbility("cap_netikel2 vel_netikel2", "v20_lift_vehicle", "항목", "항목", "항목", AtEnemy, 25, 0)
	for _, k := range []string{"cap_netikel2", "vel_netikel2"} {
		for i := range g7Abil[k] {
			if g7Abil[k][i].Key == "v20_lift_vehicle" {
				g7Abil[k][i].Range = 2.5
			}
		}
	}
	v20RypPassive("evx_manisez_elite", "v20_dual_weapon", "항목", "항목", "", true)
	v20RypPassive("cap_tenosuv vel_missile", "v20_salvo", "항목", "항목", "", true)
	v20RypAbility("evx_artillery_drone", "v20_ryp_deploy", "항목", "항목", "항목", AtSelf, 2, 0)
	v20RypPassive("cap_stp_drone", "v20_drone_recovery", "항목", "항목", "", true)
	v20RypPassive("cap_stp_kraken", "v20_kraken", "항목", "항목", "", true)
	v20RypPassive("evx_buzano", "v20_buzano", "항목", "항목", "", true)
	v20RypPassive("cap_stp_ranger", "v20_suppression", "항목", "항목", "", true)
	v20RypPassive("cap_stp_hawk", "v20_hawk", "항목", "항목", "", true)
	v20RypPassive("cap_suruso", "v20_heroism", "항목", "항목", "", true)
	v20RypAbility("cap_suruso", "v20_last_stand", "항목", "항목", "항목", AtSelf, 55, 2)
	v20RypAbility("cap_gurney", "v20_forced_march", "항목", "항목", "항목", AtSelf, 40, 5)
	v20RypPassive("cap_gurney", "v20_mentor", "항목", "항목", "", true)
	v20RypAbility("vel_tebata", "v20_combat_drugs", "항목", "항목", "항목", AtSelf, 50, 4)
	v20RypAbility("evx_laraneb", "v20_reinforcements", "항목", "항목", "항목", AtSelf, 45, 5)
	v20RypPassive("evx_laraneb", "v20_princess", "항목", "항목", "", true)
	v20RypPassive("evx_banefep", "v20_sovereign_hand", "항목", "항목", "", true)
	v20RypAbility("evx_banefep", "v20_finishing_move", "항목", "항목", "항목", AtEnemy, 25, 0)
	for i := range g7Abil["evx_banefep"] {
		if g7Abil["evx_banefep"][i].Key == "v20_finishing_move" {
			g7Abil["evx_banefep"][i].Range = 1.5
			g7Abil["evx_banefep"][i].Only = OnlyBio
		}
	}

	oldSelfDestruct := sfAbCustom["v17_self_destruct"]
	sfAbCustom["v17_self_destruct"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		if ith17Key(e) != "vel_gosakav" {
			return oldSelfDestruct != nil && oldSelfDestruct(g, e, a, x, y, t)
		}
		for _, o := range g.Kuli {
			if o != e && !o.Dead && o.In == 0 && o.Owner >= 0 && o.St != nil && (o.T == EUnit || o.T == EBuilding) && edgeDist(e, o) <= a.Radius {
				g.abHurt(e.Owner, e.ID, o, a.Dmg)
			}
		}
		g.abFXAdd(afxBeve, e.X, e.Y, e.X, e.Y, a.Radius, hexc(0xffa040), .7)
		g.kill(e, e.Owner)
		return true
	}
	for _, fac := range []string{"capasia", "velokia", "eva"} {
		sfAddUnits(fac, v20RypSetup)
	}
	sfAddUnits("capasia", func(f *SFFaction) {
		f.U(SFUnit{Key: v20RypWorm, Name: "항목", Role: RBeast, Bld: NumBKinds, H: 6, R: 1.2, HP: 900, Atk: 130, Spd: 1.6, Rng: 1.6, Cost: &Cost{}, Src: "base", Note: "", Desc: ""})
		ith17MorphOnly[v20RypWorm] = true
	})
	previousGarrison := sfGarrisonRule
	sfGarrisonRule = func(g *Game, u, b *Ent) (int, bool) {
		if ith17Key(b) == "cap_apc" || ith17Key(b) == "cap_stp_drone" {
			if u != nil && !v20RypBio(u) {
				return 0, true
			}
			return b.U.Garrison, true
		}
		return previousGarrison(g, u, b)
	}
	sfTickHooks = append(sfTickHooks, v20RypTick)
}

func v20RypSetup(f *SFFaction) {
	for _, su := range f.Units {
		key := su.Key
		n := map[string]int{"cap_apc": 5, "cap_stp_drone": 2, "cap_stp_kraken": 10, "evx_buzano": 6}[key]
		volley := map[string]int{"cap_tenosuv": 4, "vel_missile": 8}[key]
		if volley > 0 {
			su.Volley, su.VolleySpread = volley, .7
		}
		old := su.Tune
		su.Tune = func(u *UnitData) {
			if old != nil {
				old(u)
			}
			if n > 0 {
				u.Garrison = n
			}
			if key == "vel_zini" || key == "vel_gosakav" || key == "vel_trooper" {
				u.AA = 1
			}
			if key == "evx_repufuf_rifle" {
				u.Attacks = append(u.Attacks, [2]int{clsHeavy, 5})
			}
		}
	}
}
