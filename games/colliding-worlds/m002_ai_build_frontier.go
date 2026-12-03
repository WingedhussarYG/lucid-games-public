package main

func aiBuilderCanReach(g *Game, e *Ent, x, y, size int) bool {
	if e == nil || e.Dead || e.In != 0 || e.T != EUnit || e.U == nil {
		return false
	}
	if e.Flies() {
		return true
	}
	m := g.Map
	who, hover, crush, found := m.Who, m.Hover, m.crush, m.LastFound
	m.Who, m.Hover, m.crush = e.Owner, e.hoverMove(), g9Massive(e)
	m.FindPath(int(e.X), int(e.Y), x, y, x+size-1, y+size-1, e.IsShip(), true, 2000)
	reachable := m.LastFound
	m.Who, m.Hover, m.crush, m.LastFound = who, hover, crush, found
	return reachable
}
