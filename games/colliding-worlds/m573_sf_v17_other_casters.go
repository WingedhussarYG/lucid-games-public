package main

import "math"

func init() {
	a := v17OtherAbility("v17_lightning_field", "항목", "", AbCustom, AtSelf, 25, 0)
	a.Radius = 4
	a.Desc = ""
	v17OtherAdd("sac_lord sac_tomogeg", a)
	sfAbCustom[a.Key] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		s := v17OtherState(e)
		if s.Lightning <= 0 {
			return false
		}
		dmg := s.Lightning
		s.Lightning = 0
		for _, o := range g.abEnemiesIn(g.P[e.Owner], e.X, e.Y, a.Radius, OnlyAll, false) {
			g.abHurt(e.Owner, e.ID, o, dmg)
		}
		g.abFXAdd(afxBeve, e.X, e.Y, e.X, e.Y, a.Radius, abcDuva, .7)
		return true
	}
	sfAbCustomAI[a.Key] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
		if e.V17Other != nil && e.V17Other.Lightning >= 50 && g.findEnemy(e, a.Radius) != nil {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
		return false
	}
	a = v17OtherAbility("v17_snare", "항목", "", AbCustom, AtGround, 30, 6)
	a.Radius, a.Dur, a.Stun = 2.5, 60, 5
	a.Desc = ""
	v17OtherAdd("pactguard_commander pactguard_ks89", a)
	sfAbCustom[a.Key] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		if !g.Map.Passable(int(x), int(y), false) {
			return false
		}
		g.V17Other.Traps = append(g.V17Other.Traps, V17OtherSmoke{e.Owner, x, y, a.Radius, g.Time + a.Dur})
		g.abFXAdd(afxBeve, x, y, x, y, 1, abcGold, .7)
		return true
	}
	sfAbCustomAI[a.Key] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
		if o := g.findEnemy(e, 8); o != nil {
			return g.CmdAbility(e, a.Key, (e.X+o.X)/2, (e.Y+o.Y)/2, nil)
		}
		return false
	}
	a = v17OtherAbility("v17_target_acquired", "항목", "", AbBolt, AtEnemy, 35, 9)
	a.Dmg = 180
	v17OtherAdd("pactguard_commander pactguard_ks89", a)
	a = v17OtherAbility("v17_shred", "항목", "", AbCustom, AtGround, 25, 1.5)
	a.Dur = 15
	a.Desc = ""
	v17OtherAdd("pactguard_stingwing", a)
	sfAbCustom[a.Key] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		b := v17OtherBuilding(g, x, y)
		if b == nil || b.Owner < 0 || !g.P[e.Owner].Enemy(b.Owner) || edgeDist(e, b) > a.Range+.4 {
			return false
		}
		g.abMods(b, &SFAbility{Dur: a.Dur, Taken: 1.3})
		return true
	}
	sfAbCustomAI[a.Key] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
		for _, b := range g.Kuli {
			if b.T == EBuilding && !b.Dead && b.Owner >= 0 && p.Enemy(b.Owner) && edgeDist(e, b) < 2 {
				return g.CmdAbility(e, a.Key, b.CX(), b.CY(), nil)
			}
		}
		return false
	}
}
func (g *Game) v17OtherTraps() {
	keep := g.V17Other.Traps[:0]
	for _, v := range g.V17Other.Traps {
		if g.Time >= v.End {
			continue
		}
		trigger := false
		for _, e := range g.abEnemiesIn(g.P[v.Owner], v.X, v.Y, 1.25, OnlyAll, false) {
			if !e.Flies() {
				trigger = true
				break
			}
		}
		if !trigger {
			keep = append(keep, v)
			continue
		}
		for _, e := range g.abEnemiesIn(g.P[v.Owner], v.X, v.Y, v.R, OnlyAll, false) {
			if !e.Flies() {
				e.StunT = math.Max(e.StunT, g.Time+5)
			}
		}
		g.abFXAdd(afxBeve, v.X, v.Y, v.X, v.Y, v.R, abcGold, .8)
	}
	g.V17Other.Traps = keep
}
