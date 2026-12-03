package main

func fireShip52(u *UnitData) bool {
	return u != nil && (u.Int == "flame_oarship" || u.Int == "flame_ship" || u.Int == "swift_flame_ship")
}
func (g *Game) navalBurst52(e *Ent, x, y, damage, radius float64) {
	st := &Stats{Atk: damage, Acc: 100, Attacks: map[int]float64{4: damage}, DebuffSnapshot: true}
	g.FX = append(g.FX, &FX{X: x, Y: y, Dur: .6, Kind: 1})
	g.near(x, y, radius, func(t *Ent) bool {
		if t != e && !t.Dead && t.Owner >= 0 && g.P[e.Owner].Enemy(t.Owner) {
			g.dealDamage(e.Owner, e.ID, st, t, 1)
		}
		return false
	})
}
func (g *Game) navalTier52(p *Player, tier int) {
	for _, l := range LinesFor(p.Civ) {
		if l.Key != "galley" && l.Key != "fire" && l.Key != "roundhull" {
			continue
		}
		goal := tier
		if goal >= len(l.Tiers) {
			goal = len(l.Tiers) - 1
		}
		for p.Tier[l.Key] < goal {
			ti := p.Tier[l.Key] + 1
			g.researchDone(p, QItem{Tech: -l.Tiers[ti][0], Line: l.Key})
			if p.Tier[l.Key] < ti {
				break
			}
		}
	}
}
func (g *Game) researchCost52(p *Player, id int) Cost {
	if id != 408 {
		return p.TechCost(id)
	}
	n := 0
	for _, e := range g.Ents {
		if !e.Dead && e.IsVillager() && e.Owner >= 0 && p.Enemy(e.Owner) {
			n++
		}
	}
	return Cost{G: float64(min(30000, max(200, n*200)))}
}
