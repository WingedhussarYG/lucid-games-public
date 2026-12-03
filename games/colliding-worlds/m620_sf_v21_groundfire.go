package main

import "math"

type V21TreeStump struct {
	X, Y float64
	Var  int
}

func v21GroundArtillery(e *Ent) bool {
	if e == nil || e.T != EUnit || e.U == nil || e.St == nil || e.Flies() || e.IsShip() || e.U.AA == 2 || e.St.Rng < 1.5 || e.St.Atk <= 0 {
		return false
	}
	if su := sfUnitByID[e.U.ID]; su != nil {

		switch su.Key {
		case "kvg_brood_bearer", "kvg_carrion_host", "kvg_creeper_bearer", "kvg_primal_host", "kvg_creeper_host2", "kvg_limozu":
			return false
		}
		return su.Role == RArtillery || e.U.Cat == "siege"
	}
	return e.U.Cat == "siege"
}

func (g *Game) CmdAttackGround(e *Ent, x, y float64) bool {
	if !v21GroundArtillery(e) || !e.Alive() || e.In != 0 || math.IsNaN(x) || math.IsNaN(y) || math.IsInf(x, 0) || math.IsInf(y, 0) || x < 0 || y < 0 || x >= float64(g.Map.W) || y >= float64(g.Map.H) {
		return false
	}
	e.Ord, e.Tgt, e.Path, e.PathI = OAttackGround, 0, nil, 0
	e.GroundX, e.GroundY = x, y
	e.RepathT, e.AutoTgt, e.Moving = 0, false, false
	return true
}

func (g *Game) v21GroundStep(e *Ent, dt float64) {
	if !v21GroundArtillery(e) {
		e.Ord = OIdle
		return
	}
	x, y := e.GroundX, e.GroundY
	t := &Ent{T: ENature, X: x, Y: y, Size: 1, NK: NRelic, Owner: -1}
	if !canHit(e, t) {
		return
	}
	d := math.Hypot(e.X-x, e.Y-y)
	if d > e.St.Rng+.05 {
		if isTreb(e) && !g.trebStep(e, dt, true) {
			return
		}
		g.chase(e, t, dt)
		return
	}
	if d < e.St.MinR {
		return
	}
	if isTreb(e) && !g.trebStep(e, dt, false) {
		return
	}
	e.Path, e.Moving, e.Anim = nil, false, 2
	g.face(e, t)
	if e.Cool > 0 || g.S.Treaty > g.Time {
		return
	}
	e.Cool, e.AnimT = e.St.Reload, 0
	first := len(g.Proj)
	g.fire(e, t)
	for _, p := range g.Proj[first:] {
		p.Ground, p.Tgt, p.Home, p.Air = true, 0, false, false
		p.Splash = math.Max(.3, p.Splash)
	}
}

func (g *Game) v21GroundImpact(p *Projectile) bool {
	if !p.Ground {
		return false
	}
	if p.Owner < 0 || p.Owner >= len(g.P) || g.S.Treaty > g.Time {
		return true
	}
	radius := math.Max(.3, p.Splash)
	g.snd(sImpact, p.TX, p.TY, p.Owner)
	g.FX = append(g.FX, &FX{X: p.TX, Y: p.TY, Dur: .6, Kind: 1, Col: p.Col})
	g.addScorch(p.TX, p.TY, math.Min(1.2, .3+radius*.5))

	for y := int(math.Floor(p.TY - radius)); y <= int(math.Ceil(p.TY+radius)); y++ {
		for x := int(math.Floor(p.TX - radius)); x <= int(math.Ceil(p.TX+radius)); x++ {
			if !g.Map.In(x, y) {
				continue
			}
			e := g.byID[int(g.Map.Occ[g.Map.I(x, y)])]
			if e == nil || e.Dead || e.T != ENature || e.NK != NTree || e.ResK != RWood || math.Hypot(e.X-p.TX, e.Y-p.TY) > radius {
				continue
			}
			g.TreeStumps = append(g.TreeStumps, V21TreeStump{e.X, e.Y, e.Var})
			e.Amount = 0
			g.removeQuiet(e)
		}
	}

	g.near(p.TX, p.TY, radius, func(e *Ent) bool {
		if e.Owner < 0 || !g.P[p.Owner].Enemy(e.Owner) || e.Flies() || e.In != 0 || e.St == nil {
			return false
		}
		x0, y0, x1, y1 := bounds(e)
		x := math.Max(x0, math.Min(x1, p.TX))
		y := math.Max(y0, math.Min(y1, p.TY))
		if math.Hypot(x-p.TX, y-p.TY) <= radius {
			g.dealDamage(p.Owner, p.Src, p.St, e, .6)
		}
		return false
	})
	return true
}
