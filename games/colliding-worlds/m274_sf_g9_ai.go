package main

import "math"

func init() {
	sfAbCustomAI["force_field"] = func(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		x, y, ok := g.g9AIFFSpot(p, e, ab)
		return ok && g.CmdAbility(e, ab.Key, x, y, nil)
	}
	sfAbCustomAI["hallucination"] = func(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		if g.aiEnemiesNear(p, e.X, e.Y, 10) < 2 {
			return false
		}
		var best *Ent
		bv := 0.0
		mil := 0
		g.near(e.X, e.Y, ab.Range, func(o *Ent) bool {
			if o.T != EUnit || o.Dead || o.Owner != p.ID || o.In != 0 || !o.IsMilitary() || o.Ab != nil && o.Ab.Illu || abBig(o) || o.IsShip() {
				return false
			}
			mil++
			c := o.U.Cost
			if v := c.F + c.W + c.G + c.S; v > bv && o.ID != e.ID {
				best, bv = o, v
			}
			return false
		})
		if best == nil || mil < 3 {
			return false
		}
		return g.CmdAbility(e, ab.Key, best.X, best.Y, best)
	}
	sfAbCustomAI["burrow"] = func(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		s := g.abSt(e)
		b := g9Bur(e)
		if b == nil {
			return false
		}
		switch {
		case b.Mine != nil:
			if s.Bur == burUp && (e.Ord == OIdle || g.aiEnemiesNear(p, e.X, e.Y, 7) > 0) {
				return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
			}
		case b.MustAttack:
			if s.Bur == burUp && g.g9GroundFoeNear(p, e, e.St.Rng+0.5) {
				return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
			}
		case abFind(e, "explode") != nil:
			if s.Bur == burUp && e.Ord == OIdle && g.aiEnemiesNear(p, e.X, e.Y, 9) == 0 && g.g9AIMines(p) < 2+a.Diff/2 && e.ID%3 == 0 {
				return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
			}
		case s.Bur == burUp:
			if e.HP < e.St.HP*0.35 && g.aiEnemiesNear(p, e.X, e.Y, 8) > 0 && !g.g9EnemyDetects(p, e) {
				return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
			}
		case s.Bur == burDown:
			if e.HP >= e.St.HP*0.9 || g.g9EnemyDetects(p, e) {
				return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
			}
		}
		return false
	}
	sfAbCustomAI["explode"] = func(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {

		if e.Ab == nil || e.Ab.Bur != burDown {
			return false
		}
		rad := math.Max(e.St.Blast, 1) + 0.2
		n, wk := 0, false
		g.near(e.X, e.Y, rad+1, func(o *Ent) bool {
			if o.T == EUnit && !o.Dead && o.In == 0 && o.Owner >= 0 && p.Enemy(o.Owner) && !o.Flies() && math.Hypot(o.X-e.X, o.Y-e.Y) <= rad {
				n++
				wk = wk || o.IsVillager()
			}
			return false
		})
		if n >= 2 || wk {
			return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
		}
		return false
	}
	sfAbCustomAI["microbial_shroud"] = func(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		best, bx, by := 0, 0.0, 0.0
		g.near(e.X, e.Y, ab.Range+3, func(o *Ent) bool {
			if o.T != EUnit || o.Dead || o.Owner != p.ID || o.Flies() || o.In != 0 {
				return false
			}
			air := 0
			g.near(o.X, o.Y, 9, func(q *Ent) bool {
				if q.T == EUnit && !q.Dead && q.Flies() && q.Owner >= 0 && p.Enemy(q.Owner) && g.VisibleTo(p, q) && q.St.Atk > 0 {
					air++
				}
				return false
			})
			if air < 2 {
				return false
			}
			n := 0
			g.near(o.X, o.Y, ab.Radius, func(q *Ent) bool {
				if q.T == EUnit && !q.Dead && q.Owner == p.ID && !q.Flies() && math.Hypot(q.X-o.X, q.Y-o.Y) <= ab.Radius {
					n++
				}
				return false
			})
			if n > best {
				best, bx, by = n, o.X, o.Y
			}
			return false
		})
		if best >= 3 && !g.g9ShroudNear(p.ID, bx, by) {
			return g.CmdAbility(e, ab.Key, bx, by, nil)
		}
		return false
	}
	sfAbCustomAI["consume"] = func(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		s := g.abSt(e)
		if s.Energy >= 75 || s.ConsT > g.Time || g.aiEnemiesNear(p, e.X, e.Y, 10) > 0 {
			return false
		}
		var best *Ent
		bd := 14.0
		for _, b := range g.Kuli {
			if b.T != EBuilding || b.Dead || !b.Built || b.Owner != p.ID || isFieldK(b.BK) || wallFam(b.BK) != 0 || b.HP < b.St.HP*0.6 || b.HP < ab.Dmg*2 {
				continue
			}
			if d := math.Hypot(b.CX()-e.X, b.CY()-e.Y); d < bd {
				best, bd = b, d
			}
		}
		return best != nil && g.CmdAbility(e, ab.Key, best.CX(), best.CY(), nil)
	}
	sfAbCustomAI["irradiate"] = func(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		return g.g9AICastOnCluster(p, e, ab, 3)
	}
	sfAbCustomAI["parasitic_bomb"] = func(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		return g.g9AICastOnCluster(p, e, ab, 2)
	}
	sfAbCustomAI["seeker_missile"] = func(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		return g.g9AICastOnCluster(p, e, ab, 3)
	}
	sfAbCustomAI["restoration"] = func(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		var best *Ent
		g.near(e.X, e.Y, ab.Range+3, func(o *Ent) bool {
			if o.T == EUnit && !o.Dead && o.Owner == p.ID && o.In == 0 && g9HasAilment(g, o) {
				best = o
				return true
			}
			return false
		})
		return best != nil && g.CmdAbility(e, ab.Key, best.X, best.Y, best)
	}
	sfAbCustomAI["contaminate"] = func(a *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		var best *Ent
		bd := ab.Range + 6
		g.near(e.X, e.Y, bd+3, func(o *Ent) bool {
			if o.T != EBuilding || o.Dead || !o.Built || o.Owner < 0 || !p.Enemy(o.Owner) || len(o.BQueue) == 0 || g.g9Contaminated(o) || !g.VisibleTo(p, o) {
				return false
			}
			if d := math.Hypot(o.CX()-e.X, o.CY()-e.Y); d < bd {
				best, bd = o, d
			}
			return false
		})
		return best != nil && g.CmdAbility(e, ab.Key, best.CX(), best.CY(), nil)
	}
}

func (g *Game) g9GroundFoeNear(p *Player, e *Ent, r float64) bool {
	found := false
	g.near(e.X, e.Y, r+1, func(o *Ent) bool {
		if o.T == EUnit && !o.Dead && o.In == 0 && o.Owner >= 0 && p.Enemy(o.Owner) && !o.Flies() && !o.IsHerd() && g.VisibleTo(p, o) && edgeDist(e, o) <= r {
			found = true
			return true
		}
		return false
	})
	return found
}

func (g *Game) g9AIMines(p *Player) int {
	n := 0
	for _, e := range g.Kuli {
		if !e.Dead && e.Owner == p.ID && e.Ab != nil && e.Ab.Bur != burUp && abFind(e, "explode") != nil {
			n++
		}
	}
	return n
}

func (g *Game) g9EnemyDetects(p *Player, e *Ent) bool {
	if e.Ab != nil && e.Ab.detBy != 0 {
		for _, q := range g.P {
			if e.Ab.detBy&(1<<uint(q.ID)) != 0 && p.Enemy(q.ID) {
				return true
			}
		}
	}
	found := false
	g.near(e.X, e.Y, 11, func(o *Ent) bool {
		if o.Owner >= 0 && p.Enemy(o.Owner) && !o.Dead {
			if r := abDetectR(o); r > 0 && math.Hypot(o.CX()-e.X, o.CY()-e.Y) <= r {
				found = true
				return true
			}
		}
		return false
	})
	return found
}

func (g *Game) g9ShroudNear(owner int, x, y float64) bool {
	for _, s := range g.ab.g9.shrouds {
		if s.Owner == owner && math.Hypot(s.X-x, s.Y-y) < s.Rad {
			return true
		}
	}
	return false
}

func (g *Game) g9AICastOnCluster(p *Player, e *Ent, ab *SFAbility, need int) bool {
	rad := math.Max(ab.Radius, 1.5)
	var best *Ent
	bn := 0
	g.near(e.X, e.Y, ab.Range+4, func(o *Ent) bool {
		if o.T != EUnit || !g.abValidTarget(e, ab, o) {
			return false
		}
		for _, a := range g.ab.g9.attach {
			if a.Tgt == o.ID && a.Key == ab.Key {
				return false
			}
		}
		n := 0
		g.near(o.X, o.Y, rad+1, func(q *Ent) bool {
			if q.T == EUnit && !q.Dead && q.Owner >= 0 && p.Enemy(q.Owner) && abOnlyOK(ab.Only, q) && math.Hypot(q.X-o.X, q.Y-o.Y) <= rad {
				n++
			}
			return false
		})
		if n > bn {
			best, bn = o, n
		}
		return false
	})
	return best != nil && bn >= need && g.CmdAbility(e, ab.Key, best.X, best.Y, best)
}

func (g *Game) g9AIFFSpot(p *Player, e *Ent, ab *SFAbility) (float64, float64, bool) {

	ax, ay, an := 0.0, 0.0, 0.0
	g.near(e.X, e.Y, 9, func(o *Ent) bool {
		if o.T == EUnit && !o.Dead && o.Owner == p.ID && o.IsMilitary() && !o.Flies() && o.In == 0 {
			ax, ay, an = ax+o.X, ay+o.Y, an+1
		}
		return false
	})
	if an < 3 {
		return 0, 0, false
	}
	ax, ay = ax/an, ay/an

	var foes []*Ent
	g.near(ax, ay, ab.Range+3, func(o *Ent) bool {
		if o.T == EUnit && !o.Dead && o.In == 0 && o.Owner >= 0 && p.Enemy(o.Owner) && !o.Flies() && !o.IsShip() && !o.IsHerd() && g.VisibleTo(p, o) &&
			math.Hypot(o.X-ax, o.Y-ay) <= 7 && !g9Massive(o) {
			foes = append(foes, o)
		}
		return false
	})
	if len(foes) < 3 {
		return 0, 0, false
	}
	fx, fy := 0.0, 0.0
	for _, o := range foes {
		fx, fy = fx+o.X, fy+o.Y
	}
	fx, fy = fx/float64(len(foes)), fy/float64(len(foes))
	d := math.Hypot(fx-ax, fy-ay)
	if d < 1.5 {
		return 0, 0, false
	}
	x, y := fx+(fx-ax)/d*0.8, fy+(fy-ay)/d*0.8
	if math.Hypot(x-e.X, y-e.Y) > ab.Range+2 || !g.Map.In(int(x), int(y)) {
		return 0, 0, false
	}
	for _, f := range g.ab.g9.ffs {
		if math.Hypot(f.X-x, f.Y-y) < f.Rad*1.5 {
			return 0, 0, false
		}
	}

	n := 0
	for _, o := range foes {
		if math.Hypot(o.X-x, o.Y-y) <= ffRad+1.5 {
			n++
		}
	}
	if n < 2 {
		return 0, 0, false
	}
	return x, y, true
}
