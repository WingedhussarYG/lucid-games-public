package main

import "math"

func init() {
	for _, d := range []struct{ key, name, desc string }{
		{"v20_jack_frag", "항목", ""},
		{"v20_jack_drone", "항목", ""},
	} {
		a := v20CombatAbility(d.key, d.name, "항목", AbCustom, AtSelf, 1, 0)
		a.Desc = d.desc
		v20CombatBind("cfw_jackrabbit", a)
		sfAbCustom[d.key] = v20FfrUpgrade
		sfAbCustomAI[d.key] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
	}
	a := v20CombatAbility("v20_ffr_detector", "항목", "항목", AbCustom, AtSelf, 0, 0)
	a.Passive, a.Radius = true, 8
	a.Desc = ""
	v20CombatBind("cfw_wolverine cfw_nightingale", a)
	a = v20CombatAbility("v20_grizzly_missiles", "항목", "항목", AbCustom, AtGround, 35, 9)
	a.Dmg, a.Radius = 160, 2.5
	a.Desc = ""
	v20CombatBind("cfw_grizzly", a)
	sfAbCustom[a.Key] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		for _, o := range g.abEnemiesIn(g.P[e.Owner], x, y, a.Radius, OnlyAll, true) {
			if !o.Flies() {
				g.abHurt(e.Owner, e.ID, o, a.Dmg)
			}
		}
		g.abFXAdd(afxBeve, x, y, x, y, a.Radius, abcFire, .7)
		return true
	}
	for _, a := range g7Abil["cfw_ganimu"] {
		if a.Key == "v17_ram" {
			v17OtherAdd("has_ghost has_chopper cfw_togaful", a)
		}
	}
	a = v20CombatAbility("v20_dufope_boost", "항목", "항목", AbBuff, AtSelf, 20, 0)
	a.Dur, a.Spd = 6, 1.7
	v20CombatBind("has_dufope", a)
	sfExtraUnits["columbia"] = append(sfExtraUnits["columbia"], func(f *SFFaction) {
		if u := f.byKey["cfw_jackrabbit"]; u != nil {
			old := u.Tune
			u.Tune = func(d *UnitData) {
				if old != nil {
					old(d)
				}
				d.Atk, d.Attacks = 0, nil
			}
			u.Desc = ""
		}
	})
	sfTickHooks = append(sfTickHooks, v20FfrSupportTick)
}

func v20FfrUpgrade(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	s := sc17St(g, e)
	flag := "_v20_jack_frag"
	cost := Cost{W: 100, G: 50}
	if a.Key == "v20_jack_drone" {
		if s.Cool["_v20_jack_frag"] == 0 {
			return false
		}
		flag, cost = "_v20_jack_drone", Cost{W: 100, G: 100}
	}
	if s.Cool[flag] > 0 || !g.P[e.Owner].Pay(cost) {
		return false
	}
	s.Cool[flag] = 1
	v20FfrSupportUnit(g, e, 0)
	return true
}

func v20FfrSupportUnit(g *Game, e *Ent, dt float64) {
	switch sc17Key(e) {
	case "cfw_wolverine", "cfw_nightingale":
		v17OtherState(e).Scanner = true
	case "cfw_jackrabbit":
		base := *entStats(g.P[e.Owner], e)
		e.St = &base
		if sc17State(e, "_v20_jack_frag") > 0 {
			e.St.Atk, e.St.Rng = 12, 5
			e.St.Attacks = map[int]float64{clsPierce: 12}
		}
		if sc17State(e, "_v20_jack_drone") > 0 {
			v17OtherState(e).Scanner = true
			e.St.LOS += 3
			if e.In == 0 && e.StunT <= g.Time {
				e.HP = math.Min(e.St.HP, e.HP+2*dt)
			}
		}
	}
}

func v20FfrSupportTick(g *Game, dt float64) {
	for _, e := range g.Kuli {
		if !e.Dead && e.U != nil && (e.Ab == nil || !e.Ab.Illu) {
			v20FfrSupportUnit(g, e, dt)
		}
	}
}
