package main

import "math"

func v201CombatBuildingTarget(a *SFAbility, t *Ent) bool {
	return a != nil && a.Key == "v20_dapina_beam" && a.Bld && a.Tgt == AtAlly &&
		t != nil && t.T == EBuilding && t.Built && t.St != nil && t.St.Atk > 0
}

func v201CombatDapinaCast(g *Game, e *Ent, a *SFAbility, t *Ent) bool {
	if !g.abValidTarget(e, a, t) {
		return false
	}
	s := ith17St(g, t)

	s.Cool["_v20_haste_end"] = g.Time + 15
	s.Cool["_v201_haste_owner"] = float64(t.Owner + 1)
	g.abFXAdd(afxBeam, e.X, e.Y, t.CX(), t.CY(), 0, abcGold, .6)
	return true
}

func v201CombatOwnHasteEnd(e *Ent) float64 {
	owner := ith17State(e, "_v201_haste_owner")
	if owner != 0 && int(owner) != e.Owner+1 {
		return 0
	}
	return ith17State(e, "_v20_haste_end")
}

func v201CombatHasteEnd(g *Game, e *Ent) float64 {
	if e == nil || e.Dead || e.In != 0 || e.Ab != nil && e.Ab.Illu {
		return 0
	}
	end := v201CombatOwnHasteEnd(e)

	key := ith17Key(e)
	if key != "irk_interceptor" && key != "kvg_gezafom" {
		return end
	}
	parent := g.E(int(ith17State(e, "_ith17_spawn_parent")))
	if parent == nil || parent.Dead || parent.Owner != e.Owner || parent.In != 0 || parent.Ab != nil && parent.Ab.Illu {
		return end
	}
	parentKey := ith17Key(parent)
	if key == "irk_interceptor" && (parentKey == "irk_carrier" || parentKey == "irk_sanemev") ||
		key == "kvg_gezafom" && parentKey == "kvg_dekudom" {
		end = math.Max(end, v201CombatOwnHasteEnd(parent))
	}
	return end
}

func v201CombatDapinaMoveMul(g *Game, e *Ent) float64 {
	if e != nil && e.T == EUnit && v201CombatHasteEnd(g, e) > g.Time {
		return 1.5
	}
	return 1
}

func v201CombatHasteTick(g *Game, e *Ent, dt float64) {
	if dt <= 0 || e == nil || e.Owner < 0 || e.Owner >= len(g.P) || e.StunT > g.Time || v201CombatHasteEnd(g, e) <= g.Time {
		return
	}
	extra := dt * .25
	if e.T == EBuilding {
		if !e.Built || e.St == nil || e.St.Atk <= 0 || !shootsArrows(g.P[e.Owner], e) || !g.sfPowered(e) {
			return
		}
		extra *= g.powerMul(e)
	}
	e.Cool = math.Max(0, e.Cool-extra)
	switch ith17Key(e) {
	case "irk_carrier", "irk_sanemev", "kvg_dekudom":
		if due := ith17State(e, "_ith17_spawn_attack"); due > g.Time {
			e.Ab.Cool["_ith17_spawn_attack"] = math.Max(g.Time, due-extra)
		}
	}
}

func v201CombatDapinaAI(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
	var best *Ent
	bestScore := 0.0
	for _, o := range g.Kuli {
		if o == e || o.St == nil || o.St.Atk <= 0 || v201CombatHasteEnd(g, o) > g.Time ||
			!g.abValidTarget(e, a, o) || edgeDist(e, o) > a.Range || o.StunT > g.Time {
			continue
		}
		if o.T == EBuilding && !g.sfPowered(o) {
			continue
		}
		if o.Ord != OAttack && o.Cool <= 0 && ith17State(o, "_ith17_spawn_attack") <= g.Time {
			continue
		}
		score := o.St.Atk / math.Max(.1, o.St.Reload)
		if score > bestScore {
			best, bestScore = o, score
		}
	}
	return best != nil && g.CmdAbility(e, a.Key, best.CX(), best.CY(), best)
}
