package main

const g8FreeEnergyKey = "freeenergy"

func g8FreeEnergy(p *Player) bool { return p != nil && p.Cheats[g8FreeEnergyKey] }

func (g *Game) g8FreeEnergyOf(e *Ent) bool {
	return e != nil && e.Owner >= 0 && e.Owner < len(g.P) && g8FreeEnergy(g.P[e.Owner])
}
