package main

import "math"

func (a *AI) aiAbilities(g *Game, p *Player, s *aiState) {
	if p.Civ == nil || p.Civ.SF == nil {
		return
	}
	if a.tick%8 == 3 {
		a.aiTrainCasters(g, p, s)
	}
	every := []float64{2.5, 1.5, 1, 0.8}[clampi(a.Diff, 0, 3)]
	var army []*Ent
	for _, e := range s.mil {
		if e.Ord == OAttack || e.Ord == OAttackMove {
			army = append(army, e)
		}
	}
	for _, e := range g.Kuli {
		if e.Dead || e.Owner != p.ID || e.T != EUnit || e.In != 0 {
			continue
		}
		abs := abList(e)
		if len(abs) == 0 {
			continue
		}
		st := g.abSt(e)
		if st.PKey != "" || st.aiT > g.Time || e.StunT > g.Time {
			continue
		}
		st.aiT = g.Time + every
		cast := false
		for _, ab := range abs {
			if ok, _, _ := g.AbilityState(e, ab); ok && a.aiTryCast(g, p, s, e, ab) {
				cast = true
				break
			}
		}
		if !cast && e.IsMonk() {
			a.aiFollow(g, p, s, e, army)
		}
	}
}

func (a *AI) aiTrainCasters(g *Game, p *Player, s *aiState) {
	want := 1 + a.Diff/2
	if p.Age >= 3 {
		want++
	}
	if p.Pop >= p.PopCap || len(s.mil) < 6 {
		return
	}
	reserve := a.reserve(g, p, s)
	have := map[int]int{}
	for _, e := range g.Kuli {
		if !e.Dead && e.Owner == p.ID && e.T == EUnit && len(abList(e)) > 0 {
			have[e.U.ID]++
		}
	}
	for _, l := range LinesFor(p.Civ) {
		t := p.Tier[l.Key]
		if t >= len(l.Ages) || p.Age < l.Ages[t] || l.Hero {
			continue
		}
		uid := p.LineUnit(l)
		su := sfUnitByID[uid]
		if su == nil || su.Role != RCaster || len(abByUID[uid]) == 0 {
			continue
		}
		n := 0
		for _, tier := range l.Tiers {
			n += have[tier[0]]
		}
		if n >= want {
			continue
		}
		if ok, _ := g.unitNeed(p, uid); !ok {
			continue
		}
		c := p.UnitCost(GD.Units[uid])
		if p.Res[0]-c.F < reserve[0] || p.Res[1]-c.W < reserve[1] || p.Res[2]-c.G < reserve[2] || p.Res[3]-c.S < reserve[3] {
			continue
		}
		for _, b := range s.bld[l.Bld] {
			if b.Built && len(b.BQueue) < 2 && lineAtB(p.Civ, l, b.BK) {
				queued := false
				for _, q := range b.BQueue {
					if q.Unit == uid {
						queued = true
					}
				}
				if !queued && g.CmdTrain(p, b, uid, false) {
					return
				}
			}
		}
	}
}

func (a *AI) aiFollow(g *Game, p *Player, s *aiState, e *Ent, army []*Ent) {
	if e.Ord != OIdle && e.Ord != OMove {
		return
	}
	if e.HP < e.St.HP*0.3 && s.tc != nil {
		if math.Hypot(s.tc.CX()-e.X, s.tc.CY()-e.Y) > 6 {
			g.CmdMove(e, s.tc.CX()+1, s.tc.CY()+1)
		}
		return
	}
	if len(army) < 3 {
		return
	}

	var best *Ent
	bd := math.Inf(1)
	for _, o := range army {
		if d := math.Hypot(o.X-e.X, o.Y-e.Y); d < bd {
			best, bd = o, d
		}
	}
	if best == nil || bd < 4 {
		return
	}
	if e.Ord == OMove && math.Hypot(e.GoalX-best.X, e.GoalY-best.Y) < 3 {
		return
	}
	g.CmdMove(e, best.X-math.Cos(best.Dir)*1.5, best.Y-math.Sin(best.Dir)*1.5)
}

func (a *AI) aiTryCast(g *Game, p *Player, s *aiState, e *Ent, ab *SFAbility) bool {
	reach := ab.Range + 4
	switch ab.Kind {
	case AbStorm, AbBlast, AbDebuff:
		need := 3.0
		if ab.Kind == AbBlast && ab.Drain > 0 && ab.Dmg < 20 {
			need = 2
		}
		if a.Diff >= 2 {
			need -= 0.5
		}
		if ab.Tgt == AtSelf {
			if n := float64(len(g.abEnemiesIn(p, e.X, e.Y, ab.Radius*0.9, ab.Only, false))); n >= need {
				return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
			}
			return false
		}
		x, y, sc := g.aiAbCluster(p, e, ab, reach)
		if sc >= need && !g.aiFieldNear(ab.Key, x, y, ab.Radius) {
			return g.CmdAbility(e, ab.Key, x, y, nil)
		}
	case AbControl:
		if ab.Radius > 0 {
			x, y, sc := g.aiAbCluster(p, e, ab, reach)
			if sc >= 2 {
				return g.CmdAbility(e, ab.Key, x, y, nil)
			}
			return false
		}
		if t := g.aiAbTarget(p, e, ab, reach, func(o *Ent) float64 {
			c := o.U.Cost
			v := c.F + c.W + c.G + c.S
			if v < 120 {
				return 0
			}
			return v * (0.5 + 0.5*o.HP/math.Max(1, o.St.HP))
		}); t != nil {
			return g.CmdAbility(e, ab.Key, t.X, t.Y, t)
		}
	case AbBolt:
		feedback := ab.Drain > 0 && ab.Dmg == 0
		if t := g.aiAbTarget(p, e, ab, reach, func(o *Ent) float64 {
			if feedback {
				if o.Ab == nil || o.Ab.Energy < 40 {
					return 0
				}
				return o.Ab.Energy
			}
			v := math.Min(o.HP, ab.Dmg+ab.Drain*ab.PerE)
			if ab.Stun > 0 || ab.Push != 0 {
				v += 30
			}
			if v < 25 {
				return 0
			}
			return v
		}); t != nil {
			return g.CmdAbility(e, ab.Key, t.X, t.Y, t)
		}
	case AbHeal:
		if ab.Tgt == AtSelf {
			n := 0
			g.near(e.X, e.Y, math.Max(ab.Radius, 1), func(o *Ent) bool {
				if o.T == EUnit && !o.Dead && o.Owner == p.ID && o.In == 0 && o.HP < o.St.HP*0.75 && math.Hypot(o.X-e.X, o.Y-e.Y) <= math.Max(ab.Radius, 0.1) {
					n++
				}
				return false
			})
			if n >= 2 || ab.Radius == 0 && e.HP < e.St.HP*0.4 {
				return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
			}
			return false
		}
		if ab.Radius > 0 {
			best, bx, by := 0.0, 0.0, 0.0
			g.near(e.X, e.Y, reach, func(o *Ent) bool {
				if o.T == EUnit && !o.Dead && o.Owner == p.ID && o.In == 0 && o.HP < o.St.HP*0.7 {
					n := 0.0
					g.near(o.X, o.Y, ab.Radius, func(q *Ent) bool {
						if q.T == EUnit && !q.Dead && q.Owner == p.ID && q.HP < q.St.HP*0.8 && math.Hypot(q.X-o.X, q.Y-o.Y) <= ab.Radius {
							n++
						}
						return false
					})
					if n > best {
						best, bx, by = n, o.X, o.Y
					}
				}
				return false
			})
			if best >= 2 {
				return g.CmdAbility(e, ab.Key, bx, by, nil)
			}
			return false
		}
		var best *Ent
		bv := 0.0
		g.near(e.X, e.Y, reach, func(o *Ent) bool {
			if o.T == EUnit && !o.Dead && g.Allied(p.ID, o.Owner) && o.In == 0 && o.ID != e.ID && abOnlyOK(ab.Only, o) {
				miss := o.St.HP - o.HP
				if ab.Drain > 0 && len(abList(o)) > 0 && o.Ab != nil {
					miss += (abEMax - o.Ab.Energy) * 0.5
				}
				if miss >= math.Min(ab.Dmg*0.7, 40) && miss > bv {
					best, bv = o, miss
				}
			}
			return false
		})
		if best != nil {
			return g.CmdAbility(e, ab.Key, best.X, best.Y, best)
		}
	case AbBuff:
		if g.aiEnemiesNear(p, e.X, e.Y, 9) == 0 {
			return false
		}
		if ab.Radius == 0 {
			if ab.Tgt == AtAlly {
				return false
			}
			return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
		}
		cx, cy := e.X, e.Y
		n := 0
		g.near(cx, cy, ab.Radius, func(o *Ent) bool {
			if o.T == EUnit && !o.Dead && o.Owner == p.ID && o.IsMilitary() && math.Hypot(o.X-cx, o.Y-cy) <= ab.Radius {
				n++
			}
			return false
		})
		if n >= 3 {
			return g.CmdAbility(e, ab.Key, cx, cy, nil)
		}
	case AbCloak:
		if ab.Passive {
			return false
		}
		near := g.aiEnemiesNear(p, e.X, e.Y, 10)
		st := g.abSt(e)
		if ab.Dur == 0 {
			if !st.Cloak && near > 0 && st.Energy >= ab.Energy+40 {
				return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
			}
			if st.Cloak && g.aiEnemiesNear(p, e.X, e.Y, 14) == 0 {
				return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
			}
			return false
		}
		if near >= 2 {
			return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
		}
	case AbSummon:
		if t := g.aiNearestEnemy(p, e, ab.Range+6); t != nil {
			d := math.Hypot(t.X-e.X, t.Y-e.Y)
			k := math.Min(1, ab.Range/math.Max(0.1, d))
			x, y := e.X+(t.X-e.X)*k*0.8, e.Y+(t.Y-e.Y)*k*0.8
			return g.CmdAbility(e, ab.Key, x, y, nil)
		}
	case AbBlink:
		t := g.aiNearestEnemy(p, e, 6)
		if t == nil {
			return false
		}
		if e.HP < e.St.HP*0.35 {
			d := math.Max(0.1, math.Hypot(e.X-t.X, e.Y-t.Y))
			x, y := e.X+(e.X-t.X)/d*ab.Range, e.Y+(e.Y-t.Y)/d*ab.Range
			return g.CmdAbility(e, ab.Key, x, y, nil)
		}

		if e.IsMilitary() && e.St.Rng < 1.5 && e.Ord == OAttack {
			if tg := g.E(e.Tgt); tg != nil && tg.T == EUnit {
				if d := math.Hypot(tg.X-e.X, tg.Y-e.Y); d > 3 && d <= ab.Range {
					ok := g.CmdAbility(e, ab.Key, tg.X, tg.Y, nil)
					if ok {
						e.Ord, e.Tgt = OAttack, tg.ID
					}
					return ok
				}
			}
		}
	case AbRecall:

		best, bx, by := 0, 0.0, 0.0
		for _, o := range s.mil {
			if o.HP > o.St.HP*0.45 || math.Hypot(o.X-e.X, o.Y-e.Y) < 14 {
				continue
			}
			n := 0
			for _, q := range s.mil {
				if math.Hypot(q.X-o.X, q.Y-o.Y) <= ab.Radius {
					n++
				}
			}
			if n > best {
				best, bx, by = n, o.X, o.Y
			}
		}
		if best >= 3 && math.Hypot(bx-e.X, by-e.Y) <= ab.Range {
			return g.CmdAbility(e, ab.Key, bx, by, nil)
		}
	case AbReveal:

		for _, h := range g.Kuli {
			if h.Dead || h.T != EUnit || h.Ab == nil || !p.Enemy(h.Owner) || !g.abHidden(p, h) {
				continue
			}
			if math.Hypot(h.X-e.X, h.Y-e.Y) > ab.Range+2 {
				continue
			}
			mine := false
			g.near(h.X, h.Y, 8, func(o *Ent) bool {
				if o.Owner == p.ID && !o.Dead {
					mine = true
					return true
				}
				return false
			})
			if mine {
				return g.CmdAbility(e, ab.Key, h.X, h.Y, nil)
			}
		}
	case AbCustom:
		if fn := sfAbCustomAI[ab.Key]; fn != nil {
			return fn(a, g, p, e, ab)
		}
		return false
	case AbMorph:
		st := g.abSt(e)
		if ab.Count < 2 || st.Energy >= 50 {
			return false
		}
		for _, o := range g.Kuli {
			if o.Dead || o.T != EUnit || o.ID == e.ID || o.Owner != p.ID || o.U.ID != e.U.ID || o.In != 0 {
				continue
			}
			if math.Hypot(o.X-e.X, o.Y-e.Y) <= 6 && (o.Ab == nil || o.Ab.Energy < 50) && (o.Ab == nil || o.Ab.PKey == "") {
				return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
			}
		}
	}
	return false
}

func (g *Game) aiAbCluster(p *Player, e *Ent, ab *SFAbility, reach float64) (float64, float64, float64) {
	var cand []*Ent
	g.near(e.X, e.Y, reach, func(o *Ent) bool {
		if o.T == EUnit && !o.Dead && o.In == 0 && o.Owner >= 0 && p.Enemy(o.Owner) && !o.IsHerd() && g.VisibleTo(p, o) && abOnlyOK(ab.Only, o) {
			if ab.Kind == AbControl && abBig(o) {
				return false
			}
			cand = append(cand, o)
		}
		return false
	})
	bx, by, bs := 0.0, 0.0, 0.0
	for i, c := range cand {
		if i > 40 {
			break
		}
		sc := 0.0
		for _, o := range cand {
			if math.Hypot(o.X-c.X, o.Y-c.Y) <= ab.Radius*0.9 {
				w := 1.0
				if ab.Drain > 0 && o.Ab != nil && o.Ab.Energy > 20 {
					w += 1.5
				}
				if o.U.Cost.G+o.U.Cost.S > 150 {
					w += 0.5
				}
				sc += w
			}
		}
		if sc > bs {
			bx, by, bs = c.X, c.Y, sc
		}
	}
	return bx, by, bs
}

func (g *Game) aiAbTarget(p *Player, e *Ent, ab *SFAbility, reach float64, val func(o *Ent) float64) *Ent {
	var best *Ent
	bv := 0.0
	g.near(e.X, e.Y, reach, func(o *Ent) bool {
		if o.T != EUnit || !g.abValidTarget(e, ab, o) {
			return false
		}
		if v := val(o); v > bv {
			best, bv = o, v
		}
		return false
	})
	return best
}

func (g *Game) aiEnemiesNear(p *Player, x, y, r float64) int {
	n := 0
	g.near(x, y, r, func(o *Ent) bool {
		if o.T == EUnit && !o.Dead && o.In == 0 && o.Owner >= 0 && p.Enemy(o.Owner) && !o.IsHerd() && g.VisibleTo(p, o) && math.Hypot(o.X-x, o.Y-y) <= r {
			n++
		}
		return false
	})
	return n
}

func (g *Game) aiNearestEnemy(p *Player, e *Ent, r float64) *Ent {
	var best *Ent
	bd := math.Inf(1)
	g.near(e.X, e.Y, r, func(o *Ent) bool {
		if o.T == EUnit && !o.Dead && o.In == 0 && o.Owner >= 0 && p.Enemy(o.Owner) && !o.IsHerd() && g.VisibleTo(p, o) {
			if d := math.Hypot(o.X-e.X, o.Y-e.Y); d < bd && d <= r {
				best, bd = o, d
			}
		}
		return false
	})
	return best
}

func (g *Game) aiFieldNear(key string, x, y, rad float64) bool {
	for _, f := range g.ab.fields {
		if f.Key == key && math.Hypot(f.X-x, f.Y-y) < rad {
			return true
		}
	}
	return false
}
