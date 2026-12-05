package main

import "math"

func v20BDACControlAllowed(g *Game, caster, target *Ent, buildings bool) bool {
	if target == nil || target.Dead || target.Owner < 0 || !g.P[caster.Owner].Enemy(target.Owner) || target.In != 0 || !g.VisibleTo(g.P[caster.Owner], target) || v20RosterControlImmune(target) || v20BDACGet(target, "controller") != 0 || target.Ab != nil && target.Ab.CtrlT > 0 {
		return false
	}
	if target.T == EBuilding {
		return buildings && target.Built && target.BK != BWall && target.BK != BGate
	}
	return target.T == EUnit && (buildings || !target.Flies()) && !abBig(target) && !ith17Protected(g, target)
}

func v20BDACControl(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if a.Key == "bdac20_area_mc" {
		n := 0
		for _, o := range g.Kuli {
			if !v20BDACControlAllowed(g, e, o, false) || math.Hypot(o.X-x, o.Y-y) > 3 {
				continue
			}
			v20BDACBind(g, e, o, g.Time+10, true)
			n++
			if n == 5 {
				break
			}
		}
		return n > 0
	}
	if a.Key == "bdac20_structure_mc" {
		t = v17OtherBuilding(g, x, y)
	} else {
		t = v20BDACTarget(g, x, y, t)
	}
	if !v20BDACControlAllowed(g, e, t, a.Key == "kabilareap_mc" || a.Key == "bdac20_structure_mc") {
		return false
	}

	for _, o := range g.Kuli {
		if !o.Dead && int(v20BDACGet(o, "controller")) == e.ID && v20BDACGet(o, "control_area") == 0 {
			v20BDACRelease(g, o)
		}
	}
	v20BDACBind(g, e, t, 0, false)
	if a.Key == "kabilareap_mc" || a.Key == "bdac20_structure_mc" {
		s := ith17St(g, e)
		s.Cool["kabilareap_mc"], s.Cool["bdac20_structure_mc"] = g.Time+20, g.Time+20
	}
	return true
}

func v20BDACBind(g *Game, e, t *Ent, end float64, area bool) {
	v20BDACSet(g, t, "control_from", float64(t.Owner+1))
	v20BDACSet(g, t, "control_owner", float64(e.Owner+1))
	v20BDACSet(g, t, "controller", float64(e.ID))
	v20BDACSet(g, t, "control_end", end)
	value := 0.0
	if area {
		value = 1
	}
	v20BDACSet(g, t, "control_area", value)
	v20BDACOwner(g, t, e.Owner)
	g.abFXAdd(afxBeam, e.X, e.Y, t.CX(), t.CY(), .4, abcLigi, 1)
}

func v20BDACRelease(g *Game, t *Ent) {
	from, assigned := int(v20BDACGet(t, "control_from"))-1, int(v20BDACGet(t, "control_owner"))-1
	for _, k := range []string{"controller", "control_from", "control_owner", "control_end", "control_area"} {
		v20BDACSet(g, t, k, 0)
	}
	if from >= 0 && from < len(g.P) && t.Owner == assigned {
		v20BDACOwner(g, t, from)
	}
}

func v20BDACOwner(g *Game, t *Ent, to int) {
	if t.T != EBuilding {
		g.abSetOwner(t, to)
		before := t.St
		g.v17OtherStats(t)
		if t.St != before {
			t.St = v20CombatPermanentStats(g.P[to], t, t.St)
		}
		return
	}

	g.eject(t, 0)
	if t.Owner >= 0 {
		for _, q := range t.BQueue {
			g.P[t.Owner].Refund(q.Cost)
			if q.Tech != 0 {
				delete(g.P[t.Owner].Busy, q.Tech)
			}
		}
	}
	ratio := t.HP / math.Max(1, t.St.HP)
	t.BQueue = nil
	t.Owner = to
	t.St = buildingStats(g.P[to], t.BK)
	t.HP = t.St.HP * ratio
	t.Sel = false
	t.Tgt, t.Ord, t.Path = 0, OIdle, nil
	g.dirty = true
}

func (g *Game) v20BDACOnDeath(e *Ent, by int) {

	for _, o := range g.Kuli {
		if !o.Dead && int(v20BDACGet(o, "controller")) == e.ID {
			v20BDACRelease(g, o)
		}
	}
	if b := g.E(int(v20BDACGet(e, "buzzer"))); b != nil {
		if !v20BDACDetach(g, e, b) {
			v20BDACSet(g, b, "buzzer_host", 0)
		}
	}
	if host := g.E(int(v20BDACGet(e, "buzzer_host"))); host != nil {
		v20BDACSet(g, host, "buzzer", 0)
	}
	if e.T != EUnit || e.U == nil || e.Owner < 0 || e.In != 0 || e.Expire > 0 || v20BDACNoPop(e) || v20BDACGet(e, "recycled") != 0 {
		return
	}
	v20BDACSet(g, e, "recycled", 1)
	var best *Ent
	distance := 6.0
	for _, hex := range g.Kuli {
		if hex == e || hex.Dead || hex.In != 0 || hex.Owner < 0 || !g.P[hex.Owner].Enemy(e.Owner) || v17OtherKey(hex) != "khv_hexapod" || hex.StunT > g.Time {
			continue
		}
		if d := math.Hypot(hex.X-e.X, hex.Y-e.Y); d < distance {
			best, distance = hex, d
		}
	}
	if best == nil {
		return
	}
	c := e.U.Cost
	amount := (c.F + c.W + c.G + c.S) * .15
	if amount <= 0 {
		return
	}
	g.P[best.Owner].Res[RGold] += amount
	g.P[best.Owner].Gathered[RGold] += amount
	g.abFXAdd(afxBeam, e.X, e.Y, best.X, best.Y, .4, abcLigi, .8)
	_ = by
}
