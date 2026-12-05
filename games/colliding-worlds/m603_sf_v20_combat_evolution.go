package main

import "math"

var v20PrimalEvolutions = []struct{ from, to, name string }{
	{"kvg_primal_fise", "kvg_rokubog", "항목"},
	{"kvg_primal_ribike", "kvg_igniter", "항목"},
	{"kvg_primal_ribike", "kvg_primal_bombardwing", "항목"},
	{"kvg_primal_mafedo", "kvg_primal_buta", "항목"},
	{"kvg_primal_mafedo", "kvg_impaler", "항목"},
	{"kvg_primal_host", "kvg_creeper_host2", "항목"},
	{"kvg_primal_boferi", "kvg_timomik", "항목"},
}

func v20CombatEvolutionSetup() {
	for _, d := range v20PrimalEvolutions {
		a := v20CombatAbility("v20_primal_evolve_"+d.to, d.name, "항목", AbCustom, AtAlly, 3, 4)
		a.Unit, a.Dur = d.to, 4
		a.Desc = ""
		v20CombatBind(d.from, a)
		sfAbCustom[a.Key] = v20CombatPrimalEvolve
	}
	for _, d := range []struct{ units, key, name, desc string }{
		{"kvg_vuluve", "v20_essence", "항목", ""},
		{"kvg_primal_bombardwing", "v20_primal_fury", "항목", ""},
		{"kvg_primal_buta", "v20_evasive_flight", "항목", ""},
		{"kvg_primal_boferi kvg_timomik", "v20_primal_bash", "항목", ""},
		{"irk_enforcer", "v20_enforcer_push", "항목", ""},
	} {
		a := v20CombatAbility(d.key, d.name, "항목", AbCustom, AtSelf, 0, 0)
		a.Passive, a.Desc = true, d.desc
		v20CombatBind(d.units, a)
	}

	old := g7Abil["irk_xn_ambusher"]
	filtered := old[:0]
	for _, a := range old {
		if a.Key != "blink" {
			filtered = append(filtered, a)
		}
	}
	g7Abil["irk_xn_ambusher"] = filtered
	a := v20CombatAbility("v20_predictive_blink", "항목", "항목", AbCustom, AtGround, .25, 8)
	a.Desc = ""
	v20CombatBind("irk_xn_ambusher", a)
	sfAbCustom[a.Key] = v20CombatPredictiveBlink
	a = v20CombatAbility("v20_primal_tunnel", "항목", "항목", AbCustom, AtGround, 30, 999)
	a.Desc = ""
	v20CombatBind("kvg_vuluve kvg_likoge", a)
	sfAbCustom[a.Key] = v20CombatLogisticsCast
	a = v20CombatAbility("v20_scorching_breath", "항목", "항목", AbStorm, AtGround, 25, 8)
	a.Dmg, a.Dur, a.Radius, a.Desc = 120, 5, 2, ""
	v20CombatBind("kvg_vuluve", a)
	for _, a := range g7Abil["kvg_primal_boferi"] {
		if a.Key == "v20_brutal_charge" {
			v20CombatBind("kvg_vuluve kvg_lobila", a)
		}
	}
}

func v20CombatPrimalEvolve(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil || t == e || t.Owner != e.Owner || t.Dead || t.In != 0 || t.StunT > g.Time || e.Expire > 0 || t.Expire > 0 || ith17Key(t) != ith17Key(e) || t.Ab != nil && t.Ab.Illu || ith17Protected(g, t) {
		return false
	}
	ratio := (e.HP/e.St.HP + t.HP/t.St.HP) / 2
	if !ith17MorphStart(g, e, a, false) {
		return false
	}
	e.HP = e.St.HP * ratio
	e.Sel = e.Sel || t.Sel
	g.removeQuiet(t)
	g.updatePop()
	return true
}

func v20CombatEssenceDeath(g *Game, e *Ent) {
	if e.T != EUnit || e.Owner < 0 || e.Ab != nil && e.Ab.Illu || e.Expire > 0 {
		return
	}
	var nearest *Ent
	dist := 8.0
	for _, o := range g.Kuli {
		if o.Dead || o.Owner < 0 || o.In != 0 || o.StunT > g.Time || ith17Key(o) != "kvg_vuluve" || !g.P[o.Owner].Enemy(e.Owner) || o.Ab != nil && o.Ab.Illu {
			continue
		}
		if d := math.Hypot(o.X-e.X, o.Y-e.Y); d < dist {
			nearest, dist = o, d
		}
	}
	if nearest != nil {
		s := ith17St(g, nearest)
		s.Cool["_v20_essence"] = math.Min(50, s.Cool["_v20_essence"]+math.Max(1, math.Min(5, math.Floor(e.St.HP/100))))
		before := nearest.St.HP
		v20CombatVuluve(g, nearest)
		nearest.HP = math.Min(nearest.St.HP, nearest.HP+math.Max(0, nearest.St.HP-before))
		g.abFXAdd(afxBeam, e.X, e.Y, nearest.X, nearest.Y, 0, abcKabilavanguard, .6)
	}
}

func v20CombatVuluve(g *Game, e *Ent) {
	level := math.Floor(ith17State(e, "_v20_essence") / 5)
	e.St = v20CombatPermanentStats(g.P[e.Owner], e, entStats(g.P[e.Owner], e))
	if level >= 2 {
		v17OtherState(e).Scanner = true
	}
	u := *sfUnitByID[e.U.ID].U
	u.SFH *= 1 + .03*level
	u.Radius *= 1 + .02*level
	if level >= 4 {
		u.AA = 1
	}
	e.U = &u
}

func v20CombatBlinkCharges(g *Game, e *Ent) {
	s := ith17St(g, e)
	if s.Cool["_v20_blink_init"] == 0 {
		s.Cool["_v20_blink_init"], s.Cool["_v20_blink_charges"] = 1, 3
	}
	for s.Cool["_v20_blink_charges"] < 3 && s.Cool["_v20_blink_due"] > 0 && s.Cool["_v20_blink_due"] <= g.Time {
		s.Cool["_v20_blink_charges"]++
		s.Cool["_v20_blink_due"] += 8
	}
	if s.Cool["_v20_blink_charges"] >= 3 {
		delete(s.Cool, "_v20_blink_due")
	}
}

func v20CombatPredictiveBlink(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	v20CombatBlinkCharges(g, e)
	if ith17State(e, "_v20_blink_charges") <= 0 {
		return false
	}
	ox, oy := e.X, e.Y
	b := *a
	b.Kind = AbBlink
	if !g.abApply(e, &b, x, y, nil, abcMind) {
		return false
	}
	s := ith17St(g, e)
	s.Cool["_v20_blink_charges"]--
	if s.Cool["_v20_blink_due"] <= 0 {
		s.Cool["_v20_blink_due"] = g.Time + 8
	}
	for _, o := range g.abEnemiesIn(g.P[e.Owner], ox, oy, 7, OnlyAll, false) {
		if canHit(e, o) && g.VisibleTo(g.P[e.Owner], o) {
			g.abHurt(e.Owner, e.ID, o, e.St.Atk*2)
			g.abFXAdd(afxBeam, ox, oy, o.X, o.Y, 0, abcMind, .5)
			break
		}
	}
	return true
}

func v20CombatEvolutionHit(g *Game, e, t *Ent, dmg float64) {
	key := ith17Key(e)
	if key != "kvg_primal_bombardwing" && key != "kvg_primal_boferi" && key != "kvg_timomik" && key != "irk_enforcer" {
		return
	}
	s := ith17St(g, e)
	if s.Cool["_v20_trait_hit"] == g.Time {
		return
	}
	s.Cool["_v20_trait_hit"] = g.Time
	if key == "kvg_primal_bombardwing" {
		if s.Cool["_v20_fury_end"] <= g.Time {
			s.Cool["_v20_fury"] = 0
		}
		s.Cool["_v20_fury"] = math.Min(5, s.Cool["_v20_fury"]+1)
		s.Cool["_v20_fury_end"] = g.Time + 6
	}
	if (key == "kvg_primal_boferi" || key == "kvg_timomik") && t.T == EUnit && !t.Flies() {
		s.Cool["_v20_bash_hits"]++
		if int(s.Cool["_v20_bash_hits"])%3 == 0 {
			t.StunT = math.Max(t.StunT, g.Time+1)
		}
	}
	if key == "irk_enforcer" && t.T == EUnit && t.Flies() {
		ox, oy := t.X, t.Y
		g.abPush(t, e.X, e.Y, 2, e)
		s.Cool["_v20_damage_guard"] = 1
		for _, o := range g.abEnemiesIn(g.P[e.Owner], ox, oy, 1.5, OnlyAir, false) {
			if o != t {
				g.abHurt(e.Owner, e.ID, o, dmg*.5)
			}
		}
		delete(s.Cool, "_v20_damage_guard")
	}
}

func v20CombatEvolutionTick(g *Game, e *Ent, dt float64) {
	switch ith17Key(e) {
	case "kvg_vuluve":
		v20CombatVuluve(g, e)
	case "irk_xn_ambusher":
		v20CombatBlinkCharges(g, e)
	case "kvg_primal_bombardwing":
		if ith17State(e, "_v20_fury_end") > g.Time {
			e.Cool = math.Max(0, e.Cool-dt*.1*ith17State(e, "_v20_fury"))
		}
	case "kvg_primal_buta":
		if e.Moving {
			g.abMods(e, &SFAbility{Dur: .5, Taken: .5})
		}
	}
}
