package main

import "math"

func init() {

	sfAddUnits("irkein", func(f *SFFaction) {
		keys := []string{"irk_masede_praetor", "irk_masede_difavu", "irk_masede_scout", "irk_masede_tarulu"}
		for i, k := range keys {
			su := f.byKey[k]
			if su == nil {
				continue
			}
			if i > 0 {
				su.Bld = NumBKinds
				ith17MorphOnly[k] = true
			}
			for _, to := range keys {
				if to == k || f.byKey[to] == nil {
					continue
				}
				target := f.byKey[to]
				a := SFAbility{Key: "ith17_mode_" + to, Name: target.Name + " 전환", Kind: AbCustom, Tgt: AtSelf, Cool: 15, Dur: 2, Unit: to, Age: target.Age, Col: abcGold, Desc: ""}
				ith17Set(k, a)
				sfAbCustom[a.Key] = ith17FreeMorph
			}
		}
	})
	for _, d := range []struct {
		keys string
		a    SFAbility
	}{
		{"kvg_creeper_bearer kvg_primal_sune", SFAbility{Key: "deep_tunnel", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 30, Range: 999, Col: abcKabilavanguard, Desc: "", Est: true}},
		{"kvg_likoge", SFAbility{Key: "spawn_primal_pack", Name: "항목", Kind: AbSummon, Tgt: AtGround, Cool: 30, Range: 6, Unit: "kvg_primal_fise", Count: 4, Dur: 30, Col: abcKabilavanguard, Est: true}},
		{"kvg_noxious_boferi", SFAbility{Key: "toxic_aura", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Passive: true, Radius: 2, Dmg: 5, Col: abcKabilavanguard, Desc: "", Est: true}},
		{"kvg_raptor kvg_hunter_bane kvg_mecha_bane", SFAbility{Key: "ith17_leap", Name: "항목", Kind: AbBlink, Tgt: AtGround, Cool: 10, Range: 6, Col: abcKabilavanguard, Est: true}},
		{"irk_veneri", SFAbility{Key: "target_lock", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Cool: 15, Range: 9, Radius: 3, Taken: 1.3, Dur: 10, Col: abcRed, Desc: "", Est: true}},
		{"irk_shimmer", SFAbility{Key: "phase_armor", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 20, Dur: 2, Taken: .01, Col: abcGold, Est: true}},
	} {
		ith17Set(d.keys, d.a)
	}
	sfAbCustom["deep_tunnel"] = ith17Tunnel
	sfAbCustomAI["deep_tunnel"] = ith17CombatAI
	sfTickHooks = append(sfTickHooks, func(g *Game, dt float64) {
		for _, e := range g.Kuli {
			if e.Dead || e.In != 0 || e.StunT > g.Time || ith17Key(e) != "kvg_noxious_boferi" {
				continue
			}
			for _, o := range g.Kuli {
				if !o.Dead && o.Owner >= 0 && o.T == EUnit && !o.Flies() && o.In == 0 && g.P[e.Owner].Enemy(o.Owner) && math.Hypot(e.X-o.X, e.Y-o.Y) < 2 {
					g.abHurt(e.Owner, e.ID, o, 5*dt)
				}
			}
		}
	})
}
func ith17Tunnel(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if !g.Map.Passable(int(x), int(y), false) || !g.onBiomat(int(x), int(y), 1) {
		return false
	}
	e.X, e.Y = x, y
	e.Path = nil
	e.Ord = OIdle
	if ith17Key(e) == "kvg_creeper_bearer" {
		n := g.SpawnUnit(e.Owner, sfByKey["kabilavanguard"].ID(ith17Bud), x, y)
		if n != nil {
			ith17St(g, n).Cool["_ith17_bud_ready"] = g.Time + 13.6
		}
	}
	return true
}
