package main

import (
	"math"
	"sort"
	"strings"
)

func v20RosterControlImmune(e *Ent) bool { return ith17Key(e) == "bronzex_nusure" }

func v20RosterNativeShield(e *Ent) float64 {
	switch ith17Key(e) {
	case "marchleague_fanafad", "bronzex_fanafad":
		return .5
	case "het_tide_skiff", "krs_scholars":
		return .3
	case "pactguard_envoy":
		if ith17State(e, "_v20_ethereal_shield") > 0 {
			return .3
		}
	}
	return 0
}

func v20RosterTakenMul(g *Game, e *Ent) float64 {
	if ith17State(e, "_v20_rebirth_due") > g.Time {
		return 0
	}
	m := 1.0
	for _, key := range []string{"synapse", "muba", "guard"} {
		if ith17State(e, "_v20_"+key+"_until") > g.Time {
			m = math.Min(m, ith17State(e, "_v20_"+key+"_taken"))
		}
	}
	return m
}

func v20RosterDamageMul(g *Game, src int, target *Ent) float64 {
	e := g.byID[src]
	m := 1.0
	for _, key := range []string{"icon", "naleme", "brood", "mob"} {
		if ith17State(e, "_v20_"+key+"_until") > g.Time {
			m = math.Max(m, ith17State(e, "_v20_"+key+"_attack"))
		}
	}
	if ith17State(e, "_v20_dread_until") > g.Time && ith17State(e, "_v20_synapse_until") <= g.Time && ith17State(e, "_v20_icon_until") <= g.Time && ith17State(e, "_v20_naleme_until") <= g.Time {
		m *= .85
	}
	if ith17Key(e) == "bronzex_nusure" && target != nil && target.U != nil && abHasArmor(target, clsCaster) {
		m *= 1.5
	}
	if ith17State(e, "_v201_miasma_until") > g.Time {
		m *= .85
	}
	return m
}

func v20RosterProtect(g *Game, e *Ent, key string, taken float64) {
	s := ith17St(g, e)
	s.Cool["_v20_"+key+"_until"] = g.Time + .8
	s.Cool["_v20_"+key+"_taken"] = taken
}

func v20RosterInspire(g *Game, e *Ent, key string, mul float64) {
	s := ith17St(g, e)
	s.Cool["_v20_"+key+"_until"] = g.Time + .8
	s.Cool["_v20_"+key+"_attack"] = mul
}

func v20RosterRally(g *Game, e *Ent) {
	if s := e.Ab; s != nil {
		delete(s.Cool, "_v20_dread_until")
		if s.AtkT > g.Time && s.AtkMul > 0 && s.AtkMul < 1 {
			s.AtkT = g.Time
		}
		if s.SpdT > g.Time && s.SpdMul > 0 && s.SpdMul < 1 {
			s.SpdT = g.Time
		}
	}
}

func v20RosterAllies(g *Game, e *Ent, radius float64, visit func(*Ent)) {
	g.near(e.CX(), e.CY(), radius+1, func(o *Ent) bool {
		if o.T == EUnit && !o.Dead && o.In == 0 && o.Owner >= 0 && o.St != nil && g.Allied(e.Owner, o.Owner) && math.Hypot(o.X-e.CX(), o.Y-e.CY()) <= radius {
			visit(o)
		}
		return false
	})
}

func v20RosterSacrificeOK(e, t *Ent) bool {
	if t == nil || t == e || t.Dead || t.In != 0 || t.U == nil || t.Owner != e.Owner || t.U.FacKey != "guard" || t.IsVillager() || abBig(t) {
		return false
	}
	r, ok := sfRoleOf(t.U)
	return ok && (r == RTrooper || r == RMelee || r == RHeavyInf || r == RAntiArmor || r == RAntiAir || r == RElite)
}

func v20RosterCast(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	switch a.Key {
	case "summary_exec":
		if !v20RosterSacrificeOK(e, t) {
			return false
		}
		t.HP = 0
		g.kill(t, -1)
		v20RosterAllies(g, e, a.Radius, func(o *Ent) {
			if abOnlyOK(OnlyBio, o) {
				v20RosterRally(g, o)
				g.abMods(o, &SFAbility{Dur: a.Dur, Mul: 1.3, Spd: 1.1})
			}
		})
		g.abFXAdd(afxBeve, e.X, e.Y, e.X, e.Y, a.Radius, abcRed, .5)
		return true
	case "v20_brood", "v20_mesiteb":
		capN, n := 9, 0
		if a.Key == "v20_mesiteb" {
			capN = 8
		}
		for _, o := range g.Kuli {
			if !o.Dead && int(ith17State(o, "_v20_brood_parent")) == e.ID {
				n++
			}
		}
		g.updatePop()
		p, spawned := g.P[e.Owner], 0
		for i := 0; i < a.Count && n+spawned < capN && p.Pop < p.PopCap; i++ {
			sx, sy, ok := g.Map.FreeNear(int(e.X)+i%2, int(e.Y)+1, false)
			if !ok {
				continue
			}
			o := g.SpawnUnit(e.Owner, g.abUnitID(e, a.Unit), float64(sx)+.5, float64(sy)+.5)
			if o != nil {
				ith17St(g, o).Cool["_v20_brood_parent"] = float64(e.ID)
				spawned++
				p.Pop++
			}
		}
		return spawned > 0
	case "v20_salavi_mend":
		ith17St(g, e).Cool["_v20_mend_until"] = g.Time + a.Dur
		g.abFXAdd(afxBeve, e.X, e.Y, e.X, e.Y, a.Radius, abcKabilavanguard, .8)
		return true
	case "v20_nuclear_bomb":
		if !g.P[e.Owner].Pay(Cost{G: 200, S: 150}) {
			return false
		}
		for _, o := range g.abEnemiesIn(g.P[e.Owner], x, y, a.Radius, OnlyAll, true) {
			if !o.Flies() {
				g.abHurt(e.Owner, e.ID, o, a.Dmg)
			}
		}
		g.abFXAdd(afxBeve, x, y, x, y, a.Radius, abcFire, 1.5)
		g.FX = append(g.FX, &FX{X: x, Y: y, Dur: 1.8, Kind: 4, Col: abcFire})
		return true
	case "v20_bomb_charge":
		if !g.P[e.Owner].Pay(Cost{S: 75}) {
			return false
		}
		g.abMods(e, a)
		return true
	}
	return false
}

func v20RosterAI(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
	switch a.Key {
	case "summary_exec":
		if g.aiEnemiesNear(p, e.X, e.Y, 8) == 0 {
			return false
		}
		allies := 0
		v20RosterAllies(g, e, a.Radius, func(o *Ent) {
			if o.IsMilitary() && o != e {
				allies++
			}
		})
		if allies < 4 {
			return false
		}
		t := g.aiAbTarget(p, e, a, a.Range, func(o *Ent) float64 {
			if !v20RosterSacrificeOK(e, o) {
				return 0
			}
			return 2 - o.HP/o.St.HP
		})
		if t != nil {
			return g.CmdAbility(e, a.Key, t.X, t.Y, t)
		}
	case "v20_brood", "v20_mesiteb":
		if g.aiEnemiesNear(p, e.X, e.Y, 14) > 0 {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
	case "v20_salavi_mend":
		wounded := false
		v20RosterAllies(g, e, a.Radius, func(o *Ent) {
			if abOnlyOK(OnlyBio, o) && o.HP < o.St.HP*.8 {
				wounded = true
			}
		})
		if wounded {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
	case "v20_nuclear_bomb":
		if !p.CanAfford(Cost{G: 200, S: 150}) {
			return false
		}
		if target := g.aiNearestEnemy(p, e, a.Range); target != nil && !target.Flies() && g.aiEnemiesNear(p, target.X, target.Y, a.Radius) >= 2 {
			return g.CmdAbility(e, a.Key, target.X, target.Y, nil)
		}
	case "v20_bomb_charge":
		if p.CanAfford(Cost{S: 75}) && g.aiEnemiesNear(p, e.X, e.Y, 6) > 0 {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
	}
	return false
}

func v20RosterPreventDeath(g *Game, e *Ent) bool {
	if e == nil || e.Dead || e.T != EUnit || e.St == nil || e.HP > 0 || e.Ab != nil && e.Ab.Illu {
		return false
	}
	angel := abFind(e, "v20_angel_rebirth") != nil
	if !angel && abFind(e, "v20_saint_rebirth") == nil {
		return false
	}
	s := ith17St(g, e)
	if s.Cool["_v20_rebirth_ready"] > g.Time {
		return false
	}
	cool := 180.0
	if angel {
		cool = 240
	}
	s.Cool["_v20_rebirth_due"] = g.Time + 5
	s.Cool["_v20_rebirth_ready"] = g.Time + cool
	e.HP, e.Shield, e.StunT = 1, 0, g.Time+5
	e.Ord, e.Tgt, e.Path, e.Moving = OIdle, 0, nil, false
	g.abFXAdd(afxPulse, e.X, e.Y, e.X, e.Y, 1.2, abcGold, 5)
	return true
}

func v20RosterOnDeath(g *Game, e *Ent, by int) {
	if e == nil || e.U == nil || e.Owner < 0 || e.Owner >= len(g.P) || !e.Dead || e.Ab != nil && e.Ab.Illu || ith17Key(e) != "kax_brass_scorpion" || ith17State(e, "_v20_death_done") != 0 {
		return
	}
	ith17St(g, e).Cool["_v20_death_done"] = 1
	x, y := e.X, e.Y
	if host := g.byID[e.In]; host != nil {
		x, y = host.CX(), host.CY()
	}
	for _, o := range g.abEnemiesIn(g.P[e.Owner], x, y, 4, OnlyAll, true) {
		if !o.Flies() {
			g.abHurt(e.Owner, e.ID, o, 180)
		}
	}
	g.abFXAdd(afxBeve, x, y, x, y, 4, abcRed, .9)
}

func v20RosterAfterDamage(g *Game, src int, t *Ent, damage float64) {
	e := g.byID[src]
	if e == nil || e.Dead || e.U == nil || t == nil || t.St == nil || damage <= 0 || e.Owner < 0 || !g.P[e.Owner].Enemy(t.Owner) || e.Ab != nil && e.Ab.Illu {
		return
	}
	if abFind(e, "v20_soul_siphon") != nil && abOnlyOK(OnlyBio, t) {
		e.HP = math.Min(e.St.HP, e.HP+math.Min(damage, math.Max(0, t.HP+damage))*.3)
	}
	if t.HP > 0 && abFind(e, "v20_poison") != nil && abOnlyOK(OnlyBio, t) {
		s := ith17St(g, t)
		s.Cool["_v20_poison_until"], s.Cool["_v20_poison_src"], s.Cool["_v20_poison_owner"] = g.Time+4, float64(e.ID), float64(e.Owner)
	}
	if t.HP > 0 && abFind(e, "v20_monofilament") != nil && t.T == EUnit && !t.Flies() {
		g.abMods(t, &SFAbility{Dur: 4, Spd: .6})
	}
	if abFind(e, "v20_liposo") != nil {
		var ts []*Ent
		for _, o := range g.abEnemiesIn(g.P[e.Owner], t.CX(), t.CY(), 3, 0, false) {
			if o != t {
				ts = append(ts, o)
			}
		}
		sort.Slice(ts, func(i, j int) bool {
			a, b := math.Hypot(ts[i].X-t.X, ts[i].Y-t.Y), math.Hypot(ts[j].X-t.X, ts[j].Y-t.Y)
			if a == b {
				return ts[i].ID < ts[j].ID
			}
			return a < b
		})
		for i := 0; i < len(ts) && i < 2; i++ {
			g.abHurt(e.Owner, e.ID, ts[i], damage*math.Pow(.5, float64(i+1)))
			g.abFXAdd(afxBolt, t.X, t.Y, ts[i].X, ts[i].Y, .3, abcDuva, .3)
		}
	}
}

func v20RosterTick(g *Game, dt float64) {
	for _, e := range g.Kuli {
		if e.Dead || e.Owner < 0 || e.Owner >= len(g.P) || e.St == nil {
			continue
		}
		if due := ith17State(e, "_v20_rebirth_due"); due > 0 && due <= g.Time {
			fraction := .67
			if abFind(e, "v20_angel_rebirth") != nil {
				fraction = 1
			}
			e.HP = e.St.HP * fraction
			delete(e.Ab.Cool, "_v20_rebirth_due")
		}
		if until := ith17State(e, "_v20_poison_until"); until > g.Time-dt {
			step := math.Min(dt, until-(g.Time-dt))
			g.abHurt(int(ith17State(e, "_v20_poison_owner")), int(ith17State(e, "_v20_poison_src")), e, 6*step)
			if e.Dead {
				continue
			}
		}
		if e.Ab != nil && e.Ab.Illu {
			continue
		}
		v201RosterMiasmaTick(g, e)
		if ith17State(e, "_v20_mend_until") > g.Time-dt && e.In == 0 {
			step := math.Min(dt, ith17State(e, "_v20_mend_until")-(g.Time-dt))
			v20RosterAllies(g, e, 5, func(o *Ent) {
				if abOnlyOK(OnlyBio, o) {
					o.HP = math.Min(o.St.HP, o.HP+10*step)
				}
			})
		}
		key := ith17Key(e)
		buildingSynapse := e.T == EBuilding && e.Built && e.BK == BTownCenter && g.P[e.Owner].Civ.SF != nil && g.P[e.Owner].Civ.SF.Key == "kabilafleet"
		if !buildingSynapse && (e.T != EUnit || e.In != 0 || !v20RosterAuraUnit(key)) {
			continue
		}
		s := ith17St(g, e)
		if s.Cool["_v20_aura_next"] > g.Time {
			continue
		}
		s.Cool["_v20_aura_next"] = g.Time + .5
		if abFind(e, "v20_detector") != nil {
			v17OtherState(e).Scanner = true
			g.ab.detT = 0
		}
		if key == "enf_kinesi" && g.P[e.Owner].Age >= 2 {
			s.HideT = math.Max(s.HideT, g.Time+.8)
		}
		if key == "pactguard_envoy" && g.P[e.Owner].Age >= 3 && s.Cool["_v20_ethereal_shield"] == 0 {
			s.Cool["_v20_ethereal_shield"] = 1
			g.v17OtherStats(e)
		}
		if buildingSynapse || abFind(e, "v20_synapse") != nil {
			v20RosterAllies(g, e, 6, func(o *Ent) {
				if o.U != nil && o.U.FacKey == "kabilafleet" {
					v20RosterProtect(g, o, "synapse", .8)
					v20RosterRally(g, o)
				}
			})
		}
		switch key {
		case "sac_pariah":
			for _, o := range g.abEnemiesIn(g.P[e.Owner], e.X, e.Y, 4, OnlyBio, false) {
				ith17St(g, o).Cool["_v20_dread_until"] = g.Time + .8
			}
		case "barbarian_kuriri":
			v20RosterAllies(g, e, 4, func(o *Ent) { v20RosterProtect(g, o, "muba", .75) })
		case "kmn_fenuvi":
			v20RosterAllies(g, e, 3, func(o *Ent) {
				if k := ith17Key(o); k == "kmn_tyrant" || k == "kmn_gidopus" {
					v20RosterProtect(g, o, "guard", .65)
				}
			})
		case "kax_icon", "kmn_temorop":
			fac, kind := "kdaux", "icon"
			if key == "kmn_temorop" {
				fac, kind = "kabilafleet", "brood"
			}
			v20RosterAllies(g, e, 5, func(o *Ent) {
				if o.U != nil && o.U.FacKey == fac {
					v20RosterInspire(g, o, kind, 1.15)
					v20RosterRally(g, o)
				}
			})
		case "barbarian_komalo":
			n := 0
			v20RosterAllies(g, e, 5, func(o *Ent) {
				if o != e && o.U != nil && o.U.FacKey == "barbarians" && o.IsMilitary() {
					n++
				}
			})
			v20RosterInspire(g, e, "mob", 1+math.Min(.3, float64(n)*.03))
		case "barbarian_befedav":
			for _, o := range g.Kuli {
				if !o.Dead && o.U != nil && o.U.FacKey == "barbarians" && o.Owner >= 0 && g.Allied(e.Owner, o.Owner) {
					v20RosterInspire(g, o, "naleme", 1.15)
					v20RosterRally(g, o)
				}
			}
		case "sac_spirit_barge":
			v20RosterAllies(g, e, 4, func(o *Ent) {
				if o.U != nil && o.U.FacKey == "automata" {
					o.HP = math.Min(o.St.HP, o.HP+2.5)
				}
			})
			for _, id := range e.Inside {
				if o := g.byID[id]; o != nil && !o.Dead && o.St != nil && o.U != nil && o.U.FacKey == "automata" {
					o.HP = math.Min(o.St.HP, o.HP+2.5)
				}
			}
		}
	}
}

var v20RosterAuraUnits = func() map[string]bool {
	r := map[string]bool{}
	for _, key := range strings.Fields("kmn_tyrant kmn_dekudom kmn_warrior kmn_kosuler kmn_gidopus kmn_nobumap kmn_fenuvi kmn_temorop barbarian_kuriri barbarian_komalo barbarian_befedav kax_icon sac_spirit_barge sac_pariah bronzex_nusure bronzex_tizuro bronzex_tizuro_veteran krs_ash_nigufut enf_kinesi barbarian_kiladub pactguard_envoy") {
		r[key] = true
	}
	return r
}()

func v20RosterAuraUnit(key string) bool { return v20RosterAuraUnits[key] }
