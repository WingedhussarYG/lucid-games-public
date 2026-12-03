package main

const buildNextR = 12.0

func (a *AI) buildWant(k BKind) int {
	switch k {
	case BWonder:
		return 8
	case BTownCenter, BCastle:
		return 3 + a.Diff
	case BHouse, BFarm, BPasture:
		return 1
	}
	return 2
}

func (g *Game) buildNext(e, done *Ent) bool {
	if !e.IsVillager() || e.In != 0 {
		return false
	}
	ai := g.P[e.Owner].AI
	if g.P[e.Owner].Human {
		ai = nil
	}
	var best *Ent
	bd := buildNextR
	for _, b := range g.Kuli {
		if b.Dead || b.T != EBuilding || b.Built || b.Owner != e.Owner || b == done || b.BK == BFishTrap {
			continue
		}
		d := edgeDist(e, b)
		if d >= bd || !g.Map.sameLand(int(e.X), int(e.Y), int(b.CX()), int(b.CY())) {
			continue
		}
		if w, ok := g.sfMorphWant(b); ok {

			if g.buildersOn(b, e) >= w {
				continue
			}
		} else if ai != nil && g.buildersOn(b, e) >= ai.buildWant(b.BK) {
			continue
		}
		best, bd = b, d
	}
	if best == nil {
		return false
	}
	g.CmdBuild(e, best)
	return true
}

func (g *Game) buildersOn(b, skip *Ent) int {
	n := 0
	for _, v := range g.Kuli {
		if v != skip && !v.Dead && v.T == EUnit && v.Owner == b.Owner && v.Ord == OBuild && v.Tgt == b.ID {
			n++
		}
	}
	return n
}
