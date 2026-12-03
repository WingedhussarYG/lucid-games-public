package main

import "math"

func v20BDACTick(g *Game, dt float64) {
	charged := map[int]int{}
	for _, e := range g.Kuli {
		if e.Dead {
			continue
		}
		if controller := int(v20BDACGet(e, "controller")); controller != 0 {
			c := g.E(controller)
			end := v20BDACGet(e, "control_end")
			if c == nil || c.In != 0 || c.Owner != int(v20BDACGet(e, "control_owner"))-1 || (end > 0 && end <= g.Time) || e.Owner != int(v20BDACGet(e, "control_owner"))-1 {
				v20BDACRelease(g, e)
			}
		}
		if v20BDACGet(e, "trap_end") > 0 {
			v20BDACTrapTick(g, e)
		}
		if e.Owner < 0 || e.St == nil {
			continue
		}
		k := v17OtherKey(e)
		if k == "iloin_sniper" {
			if v20BDACGet(e, "revealed") <= g.Time {
				g.abSt(e).HideT = g.Time + .3
			}
		}
		if k == "iloin_minefield" && e.Expire > g.Time && v20BDACGet(e, "mine_arm") <= g.Time {
			g.abSt(e).HideT = g.Time + .3
			if e.StunT <= g.Time && g.S.Treaty <= g.Time {
				trigger := false
				g.near(e.X, e.Y, 1.1, func(o *Ent) bool {
					trigger = o.T == EUnit && !o.Dead && o.In == 0 && o.Owner >= 0 && g.P[e.Owner].Enemy(o.Owner) && !o.Flies() && math.Hypot(e.X-o.X, e.Y-o.Y) <= 1.1
					return trigger
				})
				if trigger {
					g.removeQuiet(e)
					for _, o := range g.abEnemiesIn(g.P[e.Owner], e.X, e.Y, 1.5, OnlyAll, false) {
						if !o.Flies() {
							g.abHurt(e.Owner, e.ID, o, 70)
						}
					}
					g.abFXAdd(afxBeve, e.X, e.Y, e.X, e.Y, 1.5, abcGold, .7)
				}
			}
		}
		if target := int(v20BDACGet(e, "charge_target")); target != 0 {
			b := g.E(target)
			if b == nil || b.Owner != e.Owner || e.In != 0 || e.StunT > g.Time || v20BDACGet(e, "charge_end") <= g.Time || edgeDist(e, b) > 7 {
				v20BDACSet(g, e, "charge_target", 0)
				v20BDACSet(g, e, "charge_end", 0)
			} else {
				charged[b.ID]++
				if v20BDACGet(e, "beam_fx") <= g.Time {
					v20BDACSet(g, e, "beam_fx", g.Time+.6)
					g.abFXAdd(afxBeam, e.X, e.Y, b.CX(), b.CY(), .2, abcRed, .65)
				}
			}
		}
		if k == "khv_zipove" && e.In != 0 && int(v20BDACGet(e, "buzzer_host")) == e.In {
			host := g.E(e.In)
			if host == nil {
				continue
			}
			if host.Owner != e.Owner {
				v20BDACDetach(g, host, e)
				continue
			}
			e.X, e.Y = host.X, host.Y
			if host.StunT > g.Time || e.StunT > g.Time || v20BDACGet(e, "buzzer_next") > g.Time || g.S.Treaty > g.Time {
				continue
			}
			for _, o := range g.abEnemiesIn(g.P[e.Owner], host.X, host.Y, 2.2, OnlyBio, false) {
				if o.Flies() {
					continue
				}
				g.abHurt(e.Owner, e.ID, o, 18)
				v20BDACSet(g, e, "buzzer_next", g.Time+1)
				g.abFXAdd(afxPulse, host.X, host.Y, o.X, o.Y, .7, abcLigi, .3)
				break
			}
		}
		if e.In != 0 || e.StunT > g.Time {
			continue
		}
		if k == "iloin_valo" {
			v20BDACHarvest(g, e, dt)
		}
		if k == "khv_mechazafo" && v20BDACGet(e, "bdac20_segment_toxin") > 0 {
			rate := 3 * v20BDACGet(e, "bdac20_segment_toxin") * dt
			g.near(e.X, e.Y, 3, func(o *Ent) bool {
				if o != e && !o.Dead && o.In == 0 && o.T == EUnit && o.U != nil && o.U.FacKey == "kabilareap" && o.Owner == e.Owner && o.St != nil && math.Hypot(e.X-o.X, e.Y-o.Y) <= 3 {
					o.HP = math.Min(o.St.HP, o.HP+rate)
				}
				return false
			})
		}
	}

	for _, b := range g.Kuli {
		if b.Dead || b.T != EBuilding || b.Owner < 0 || charged[b.ID] == 0 && v20BDACGet(b, "charged") == 0 {
			continue
		}
		b.St = buildingStats(g.P[b.Owner], b.BK)
		n := min(charged[b.ID], 4)
		v20BDACSet(g, b, "charged", float64(n))
		if n > 0 {
			old := b.St.Atk
			b.St.Atk *= 1 + .25*float64(n)
			b.St.Rng += math.Min(3, float64(n))
			v19SyncAttack(b.St, old)
		}
	}
}

func v20BDACTrapTick(g *Game, b *Ent) {
	owner := int(v20BDACGet(b, "trap_owner")) - 1
	if owner < 0 || owner >= len(g.P) || v20BDACGet(b, "trap_end") <= g.Time {
		v20BDACSet(g, b, "trap_end", 0)
		return
	}
	if v20BDACGet(b, "trap_arm") > g.Time || g.S.Treaty > g.Time {
		return
	}
	trigger := false
	for _, o := range g.Kuli {
		if o.Dead || o.T != EUnit || o.Owner < 0 || !g.P[owner].Enemy(o.Owner) || o.Flies() {
			continue
		}
		if o.In == b.ID || o.In == 0 && edgeDist(o, b) <= 1.3 {
			trigger = true
			break
		}
	}
	if !trigger {
		return
	}
	v20BDACSet(g, b, "trap_end", 0)
	src := int(v20BDACGet(b, "trap_src"))
	for _, o := range g.Kuli {
		if o.Dead || o.T != EUnit || o.Owner < 0 || !g.P[owner].Enemy(o.Owner) || o.Flies() {
			continue
		}
		if o.In == b.ID || o.In == 0 && edgeDist(o, b) <= 2.3 {
			g.abHurt(owner, src, o, 120)
		}
	}
	if b.Owner >= 0 && g.P[owner].Enemy(b.Owner) {
		g.abHurt(owner, src, b, 100)
	}
	g.abFXAdd(afxBeve, b.CX(), b.CY(), b.CX(), b.CY(), 2.3, abcRed, .8)
}

func v20BDACHarvest(g *Game, e *Ent, dt float64) {
	budget := 20 * dt
	for _, n := range g.Kuli {
		if budget <= 0 {
			break
		}
		if n.Dead || n.T != ENature || n.NK != NGold || n.Amount <= 0 || math.Hypot(e.X-n.X, e.Y-n.Y) > 2 {
			continue
		}
		amount := math.Min(budget, n.Amount)
		n.Amount -= amount
		budget -= amount
		g.P[e.Owner].Res[RGold] += amount
		g.P[e.Owner].Gathered[RGold] += amount
		if n.Amount <= 0 {
			g.removeQuiet(n)
		}
		if v20BDACGet(e, "harvest_fx") <= g.Time {
			v20BDACSet(g, e, "harvest_fx", g.Time+1)
			g.abFXAdd(afxBeam, n.X, n.Y, e.X, e.Y, .2, abcLigi, .7)
		}
	}
}
