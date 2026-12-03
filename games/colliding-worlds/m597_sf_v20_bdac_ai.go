package main

import "math"

func v20NUKALI(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
	cast := func(x, y float64, t *Ent) bool { return g.CmdAbility(e, a.Key, x, y, t) }
	for i, key := range v20BDACSegmentKeys {
		if a.Key == key {

			return int(v20BDACSegments(e))%4 == i && v20BDACSegments(e) < 8 && cast(e.X, e.Y, nil)
		}
	}
	switch a.Key {
	case "bdac20_transport":
		if e.Ord != OMove || math.Hypot(e.GoalX-e.X, e.GoalY-e.Y) < 22 {
			return false
		}
		x, y := e.GoalX, e.GoalY
		if !cast(e.X, e.Y, nil) {
			return false
		}
		if ship := g.E(e.In); ship != nil {
			g.CmdUnload(ship, x, y)
		}
		return true
	case "bdac20_detach":
		return false
	case "bdac20_attach":
		for _, t := range g.Kuli {
			if !t.Dead && t.In == 0 && t.Owner == p.ID && abFind(t, "bdac20_detach") != nil && v20BDACGet(t, "buzzer") == 0 && edgeDist(e, t) < 2 {
				return cast(t.X, t.Y, t)
			}
		}
	case "bdac20_bombs", "bdac20_missiles":
		if !v20BDACNearbyBuilding(g, e, BAirbase, 5) {
			return false
		}
		air := false
		for _, t := range g.Kuli {
			if !t.Dead && t.Owner >= 0 && p.Enemy(t.Owner) && t.Flies() && g.VisibleTo(p, t) && edgeDist(e, t) < 15 {
				air = true
				break
			}
		}
		if air == (a.Key == "bdac20_missiles") {
			return cast(e.X, e.Y, nil)
		}
	case "bdac20_dig_in":
		if e.HP < e.St.HP*.65 && g.findEnemy(e, 7) != nil {
			return cast(e.X, e.Y, nil)
		}
	case "bdac20_mines":
		if t := g.findEnemy(e, 8); t != nil && !t.Flies() {
			return cast(e.X, e.Y, nil)
		}
	case "bdac20_signature":
		if g.findEnemy(e, 12) != nil {
			return cast(e.X, e.Y, nil)
		}
	case "bdac20_bizegeg", "bdac20_supercharge":
		for _, b := range g.Kuli {
			if b.Dead || b.T != EBuilding || b.Owner != e.Owner || edgeDist(e, b) > a.Range {
				continue
			}
			if a.Key == "bdac20_supercharge" && b.BK == BDefVeh && g.findEnemy(e, 12) != nil {
				return cast(b.CX(), b.CY(), nil)
			}
			if a.Key == "bdac20_bizegeg" && v20BDACTrapStructure(g, b) && v20BDACGet(b, "trap_end") <= g.Time {
				return cast(b.CX(), b.CY(), nil)
			}
		}
	case "kabilareap_mc", "bdac20_structure_mc", "cultist_mc", "bdac20_area_mc", "bdac20_agitation", "bdac20_reflect":
		for _, t := range g.Kuli {
			if t.Dead || t.In != 0 || t.Owner < 0 || !p.Enemy(t.Owner) || !g.VisibleTo(p, t) || edgeDist(e, t) > a.Range {
				continue
			}
			if a.Key == "bdac20_agitation" && !v20BDACPesoselStorage(g, t) {
				continue
			}
			if (a.Key == "kabilareap_mc" || a.Key == "bdac20_structure_mc" || a.Key == "cultist_mc" || a.Key == "bdac20_area_mc") && !v20BDACControlAllowed(g, e, t, a.Key == "kabilareap_mc" || a.Key == "bdac20_structure_mc") {
				continue
			}
			if a.Key == "bdac20_structure_mc" && t.T != EBuilding {
				continue
			}
			if cast(t.CX(), t.CY(), t) {
				return true
			}
		}
	case "bdac20_hex_teleport":
		if e.HP < e.St.HP*.35 {
			for _, b := range g.Kuli {
				if b.Dead || b.Owner != e.Owner || b.T != EBuilding || b.BK != BTownCenter {
					continue
				}
				d := math.Hypot(b.CX()-e.X, b.CY()-e.Y)
				if d < 2 {
					continue
				}
				f := math.Min(1, 12/d)
				x, y := e.X+(b.CX()-e.X)*f, e.Y+(b.CY()-e.Y)*f
				if cast(x, y, nil) {
					return true
				}
			}
		}
	}
	_ = ai
	return false
}

func v20BDACTrapStructure(g *Game, b *Ent) bool {
	if b.BK == BGate {
		return true
	}
	if b.Owner >= 0 {
		return g.garrisonCap(b) > 0
	}
	switch b.BK {
	case BTownCenter, BTower, BCastle, BBarracks, BArchery, BStable, BSiege, BMonastery:
		return true
	}
	return false
}
