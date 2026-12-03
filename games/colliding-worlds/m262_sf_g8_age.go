package main

import "math"

func (g *Game) g8MorphCredit(p *Player) int {
	if !sfMorphs(p) {
		return 0
	}
	n := 0
	for _, e := range g.Kuli {
		if e.Dead || e.T != EBuilding || e.Owner != p.ID || e.BK == BTownCenter {
			continue
		}
		if (e.Built || e.Progress > 0) && sfMorphKind(p, e.BK) {
			n++
		}
	}
	return min(n, 6)
}

func (a *AI) g8MillNearFood(g *Game, p *Player, s *aiState) bool {
	if s.tc == nil || len(s.bld[BMill]) > 0 {
		return false
	}
	walk := func(n *Ent) bool { return g.walkOK(p, int(n.X), int(n.Y), 1, 1) }
	n := g.nearestResF(s.tc.CX(), s.tc.CY(), []NatKind{NBerry}, 18, 0, walk)
	if n == nil || math.Hypot(n.X-s.tc.CX(), n.Y-s.tc.CY()) < 5 {
		return false
	}
	before := len(s.bld[BMill])
	a.dropNear(g, p, s, BMill, n)
	return len(s.bld[BMill]) > before
}
