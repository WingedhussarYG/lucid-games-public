package main

import "math"

const (
	v19AdaptiveResearch = 79394
	v19PodResearch      = 79395
)

func init() {
	a := v17OtherAbility("hallucinogen", "항목", "", AbCustom, AtGround, 30, 7)
	a.Radius, a.Dur, a.Only = 1.8, 8, OnlyBio
	a.Desc = ""
	v17OtherAdd("ibrebel_zalibod", a)
	sfAbCustom[a.Key] = v19BDACKdaux
	a = v17OtherAbility("v19_rage", "항목", "", AbCustom, AtSelf, 60, 0)
	a.Radius, a.Dur = 10, 10
	a.Desc = ""
	v17OtherAdd("ibrebel_redeemer", a)
	sfAbCustom[a.Key] = v19BDACKdaux
	a = v17OtherAbility("v19_adaptive", "항목", "", AbCustom, AtSelf, 40, 0)
	a.ReqTech, a.Dur = v19AdaptiveResearch, 15
	a.Desc = ""
	v17OtherAdd("iloin_giant iloin_fadebe iloin_fadebe2", a)
	sfAbCustom[a.Key] = func(g *Game, e *Ent, a *SFAbility, x, y float64, target *Ent) bool {
		v17OtherState(e).AdaptiveEnd = g.Time + a.Dur
		g.v17OtherStats(e)
		return true
	}
	sfExtraUnits["iloin"] = append(sfExtraUnits["iloin"], func(f *SFFaction) {
		f.Techs = append(f.Techs, SFTech{ID: v19AdaptiveResearch, Bld: BUniversity, Age: 3, Name: "항목", Cost: Cost{W: 150, G: 200}, Time: 50, Desc: ""})
	})
	a = v17OtherAbility("v19_artillery_beacon", "항목", "", AbCustom, AtGround, 30, 5)
	a.Dur, a.Radius = 60, 6
	a.Desc = ""
	v17OtherAdd("ibrebel_shadow", a)
	sfAbCustom[a.Key] = func(g *Game, e *Ent, a *SFAbility, x, y float64, target *Ent) bool {
		g.V17Other.BDACBeacons = append(g.V17Other.BDACBeacons, V17OtherSmoke{Owner: e.Owner, X: x, Y: y, R: a.Radius, End: g.Time + a.Dur})
		g.ab.reveals = append(g.ab.reveals, abReveal{Owner: e.Owner, X: x, Y: y, Rad: a.Radius, T1: g.Time + a.Dur})
		g.abFXAdd(afxPulse, x, y, x, y, 1, abcGold, a.Dur)
		return true
	}
	a = v17OtherAbility("v19_bombard_beacon", "항목", "", AbCustom, AtGround, 20, 999)
	a.Radius, a.Dmg, a.Bld = 2.5, 160, true
	a.Desc = ""
	v17OtherAdd("ibrebel_specter", a)
	sfAbCustom[a.Key] = v19BDACBombard
	a.Key, a.Name, a.Orig = "v19_sniper_bombard", "항목", "세계관"
	a.Desc = ""
	v17OtherAdd("iloin_bulwark", a)
	sfAbCustom[a.Key] = v19BDACBombard
	a = v17OtherAbility("v19_disruption_pod", "항목", "", AbCustom, AtGround, 30, 7)
	a.Radius, a.Dur, a.ReqTech = 5, 60, v19PodResearch
	a.Desc = ""
	v17OtherAdd("ibrebel_gereka", a)
	sfAbCustom[a.Key] = func(g *Game, e *Ent, a *SFAbility, x, y float64, target *Ent) bool {
		g.V17Other.BDACPods = append(g.V17Other.BDACPods, V17OtherSmoke{Owner: e.Owner, X: x, Y: y, R: a.Radius, End: g.Time + a.Dur})
		return true
	}
	sfExtraUnits["ibrebel"] = append(sfExtraUnits["ibrebel"], func(f *SFFaction) {
		f.Techs = append(f.Techs, SFTech{ID: v19PodResearch, Bld: BAirbase, Age: 2, Name: "항목", Cost: Cost{W: 150, G: 150}, Time: 45, Desc: ""})
	})
	for _, key := range []string{"hallucinogen", "v19_rage", "v19_adaptive", "v19_artillery_beacon", "v19_bombard_beacon", "v19_sniper_bombard", "v19_disruption_pod"} {
		sfAbCustomAI[key] = v19BDACTacticalAI
	}
	sfTickHooks = append(sfTickHooks, v19BDACTacticalTick)
}

func v19BDACKdaux(g *Game, e *Ent, a *SFAbility, x, y float64, target *Ent) bool {
	if a.Tgt == AtSelf {
		x, y = e.X, e.Y
	}
	hit := false
	for _, o := range g.abEnemiesIn(g.P[e.Owner], x, y, a.Radius, a.Only, false) {
		if o.Flies() || abBig(o) {
			continue
		}
		zraV17St(g, o).KdauxT = g.Time + a.Dur
		hit = true
	}
	if hit {
		g.abFXAdd(afxBeve, x, y, x, y, a.Radius, abcLigi, 1)
	}
	return hit
}

func v19BDACBombardAllowed(g *Game, e *Ent, key string, x, y float64) bool {
	if key == "v19_bombard_beacon" {
		for _, b := range g.V17Other.BDACBeacons {
			if b.End > g.Time && g.Allied(e.Owner, b.Owner) && math.Hypot(x-b.X, y-b.Y) <= b.R {
				return true
			}
		}
	} else {
		for _, s := range g.Kuli {
			if !s.Dead && s.In == 0 && s.StunT <= g.Time && v17OtherKey(s) == "iloin_sniper" && g.Allied(e.Owner, s.Owner) && math.Hypot(x-s.X, y-s.Y) <= s.St.LOS {
				return true
			}
		}
	}
	return false
}

func v19BDACBombard(g *Game, e *Ent, a *SFAbility, x, y float64, target *Ent) bool {
	if !v19BDACBombardAllowed(g, e, a.Key, x, y) {
		return false
	}
	for _, o := range g.abEnemiesIn(g.P[e.Owner], x, y, a.Radius, OnlyAll, true) {
		if !o.Flies() {
			g.abHurt(e.Owner, e.ID, o, a.Dmg)
		}
	}
	g.abFXAdd(afxBeam, e.X, e.Y, x, y, 1, abcGold, .7)
	g.abFXAdd(afxBeve, x, y, x, y, a.Radius, abcGold, .9)
	return true
}

func v19BDACTacticalTick(g *Game, dt float64) {
	w := &g.V17Other
	for _, list := range []*[]V17OtherSmoke{&w.BDACBeacons, &w.BDACPods} {
		keep := (*list)[:0]
		for _, z := range *list {
			if z.End > g.Time {
				keep = append(keep, z)
			}
		}
		*list = keep
	}
	for _, pod := range w.BDACPods {
		g.near(pod.X, pod.Y, pod.R, func(o *Ent) bool {
			if !o.Dead && o.T == EUnit && o.In == 0 && o.Owner >= 0 && g.Allied(o.Owner, pod.Owner) && math.Hypot(o.X-pod.X, o.Y-pod.Y) <= pod.R {
				g.abSt(o).HideT = math.Max(g.abSt(o).HideT, math.Min(pod.End, g.Time+.3))
			}
			return false
		})
	}

	for _, f := range g.ab.fields {
		if f.Key != "v17_ion_storm" || f.T1 <= g.Time {
			continue
		}
		g.near(f.X, f.Y, f.Rad, func(o *Ent) bool {
			if o.Dead || !o.Flies() || o.Owner < 0 || !g.Allied(f.Owner, o.Owner) || o.U.FacKey != "kabilareap" || math.Hypot(o.X-f.X, o.Y-f.Y) > f.Rad {
				return false
			}
			s := g.abSt(o)
			if s.TakenT <= g.Time+.3 || s.TakenMul > .75 {
				s.TakenT, s.TakenMul = g.Time+.3, .75
			}
			return false
		})
	}
}

func v19BDACTacticalAI(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
	if a.Tgt == AtSelf {
		if g.findEnemy(e, 10) != nil {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
		return false
	}
	x, y, score := g.aiAbCluster(p, e, a, a.Range)
	if score > 0 {
		return g.CmdAbility(e, a.Key, x, y, nil)
	}
	return false
}
