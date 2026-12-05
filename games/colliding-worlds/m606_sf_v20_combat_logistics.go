package main

import "math"

func init() {
	a := v20CombatAbility("v20_blighted_sapwell", "항목", "항목", AbCustom, AtAlly, 8, 4)
	a.Desc = ""
	v20CombatBind("kvg_inf_siege", a)
	sfAbCustom[a.Key] = v20CombatLogisticsCast
	sfAbCustomAI[a.Key] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
		if e.HP >= e.St.HP && e.Ord != OAttack {
			return false
		}
		return v20CombatAI(ai, g, p, e, a)
	}
	a = v20CombatAbility("v20_blighted_tunnel", "항목", "항목", AbCustom, AtGround, 30, 999)
	a.Desc = ""
	v20CombatBind("kvg_inf_siege", a)
	sfAbCustom[a.Key] = v20CombatLogisticsCast
	a = v20CombatAbility("v20_array_deploy", "항목", "항목", AbCustom, AtSelf, 2, 0)
	a.Desc = ""
	v20CombatBind("irk_xn_void_array", a)
	sfAbCustom[a.Key] = v20CombatLogisticsCast

	delete(sfAbCustomAI, a.Key)
	a = v20CombatAbility("v20_array_link", "항목", "항목", AbCustom, AtAlly, 15, 999)
	a.Desc = ""
	v20CombatBind("irk_xn_void_array", a)
	sfAbCustom[a.Key] = v20CombatLogisticsCast
}

func v20CombatLogisticsCast(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	s := ith17St(g, e)
	switch a.Key {
	case "v20_blighted_sapwell":
		if t == nil || t.Owner != e.Owner || t == e || ith17Key(t) != "kvg_inf_civilian" && ith17Key(t) != "kvg_inf_trooper" {
			return false
		}
		g.removeQuiet(t)
		e.HP = math.Min(e.St.HP, e.HP+20)
		g.abMods(e, &SFAbility{Dur: 12, Mul: 1.4})
	case "v20_blighted_tunnel", "v20_primal_tunnel":
		p := g.P[e.Owner]
		if !g.Map.In(int(x), int(y)) || !g.Map.Passable(int(x), int(y), false) || a.Key == "v20_blighted_tunnel" && !g.onBiomat(int(x), int(y), 1) {
			return false
		}
		i := g.Map.I(int(x), int(y))
		if !p.NoFog && (i >= len(p.Visible) || !p.Visible[i]) {
			return false
		}
		e.X, e.Y, e.Path, e.Ord, e.Tgt = x, y, nil, OIdle, 0
	case "v20_array_deploy":
		if s.Cool["_v20_array_deployed"] > 0 {
			delete(s.Cool, "_v20_array_deployed")
		} else {
			s.Cool["_v20_array_deployed"] = 1
		}
		v20CombatArrayTick(g, e, 0)
	case "v20_array_link":
		if t == nil || t == e || t.Owner != e.Owner || ith17Key(t) != "irk_xn_void_array" || ith17State(e, "_v20_array_deployed") == 0 || ith17State(t, "_v20_array_deployed") == 0 || t.StunT > g.Time {
			return false
		}
		n := 0
		for _, o := range g.Kuli {
			if n >= 16 || o.Dead || o.T != EUnit || o.Owner != e.Owner || o.Flies() || o.IsShip() || o.In != 0 && o.In != e.ID || o.In == 0 && math.Hypot(e.X-o.X, e.Y-o.Y) > 3 {
				continue
			}
			angle := float64(n)*2.4 + .5
			d := 1 + .35*math.Sqrt(float64(n))
			px, py, ok := g.Map.FreeNear(int(t.X+math.Cos(angle)*d), int(t.Y+math.Sin(angle)*d), false)
			if !ok {
				continue
			}
			if o.In == e.ID {
				for i, id := range e.Inside {
					if id == o.ID {
						e.Inside = append(e.Inside[:i], e.Inside[i+1:]...)
						break
					}
				}
			}
			o.In, o.X, o.Y, o.Path, o.Ord, o.Tgt = 0, float64(px)+.5, float64(py)+.5, nil, OIdle, 0
			n++
		}
		if n == 0 {
			return false
		}
		g.abFXAdd(afxBeve, e.X, e.Y, e.X, e.Y, 3, abcMind, .8)
		g.abFXAdd(afxBeve, t.X, t.Y, t.X, t.Y, 3, abcMind, .8)
	default:
		return false
	}
	return true
}

func v20CombatArrayTick(g *Game, e *Ent, dt float64) {
	if ith17Key(e) != "irk_xn_void_array" {
		return
	}
	base := *entStats(g.P[e.Owner], e)
	e.St = &base
	if ith17State(e, "_v20_array_deployed") == 0 {
		return
	}
	e.St.Spd = 0
	e.Ord, e.Path = OIdle, nil
	if e.In != 0 || e.StunT > g.Time {
		return
	}
	for _, o := range g.Kuli {
		if o.Dead || o.T != EUnit || o.Owner < 0 || o.In != 0 || !g.Allied(e.Owner, o.Owner) || o.St.Shield <= 0 || math.Hypot(e.X-o.X, e.Y-o.Y) > 4.5 || ith17State(o, "_v20_array_shield_tick") >= g.Time {
			continue
		}
		ith17St(g, o).Cool["_v20_array_shield_tick"] = g.Time
		o.Shield = math.Min(o.St.Shield, o.Shield+2*dt)
	}
}
