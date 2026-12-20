package main

import "math"

// A zone is pinned on first use to a tile actually reachable on its terrain.
// Persist the tile, so building a wall, losing a ship or reloading does not move it.
func classicalZone(o *operation, k, target string, sea bool) string {
	g := o.g
	mp := g.Map
	id := "pin/" + k
	if o.v[id] == 0 {
		p := o.at(target)
		src := o.at("home")
		for _, e := range g.Ents {
			if !e.Dead && e.Owner == g.Human && e.T == EUnit && e.In == 0 && e.IsShip() == sea {
				src = fpt{e.X, e.Y}
				break
			}
		}
		x, y, ok := mp.FreeNear(int(src.X), int(src.Y), sea)
		if !ok {
			return target
		}
		seen := make([]bool, len(mp.T))
		q := []Pt{{x, y}}
		seen[mp.I(x, y)] = true
		best := math.MaxFloat64
		for i := 0; i < len(q); i++ {
			a := q[i]
			d := math.Hypot(float64(a.X)+.5-p.X, float64(a.Y)+.5-p.Y)
			if d < best {
				o.v[id] = float64(mp.I(a.X, a.Y) + 1)
				best = d
				if d < .75 {
					break
				}
			}
			for _, b := range []Pt{{a.X + 1, a.Y}, {a.X - 1, a.Y}, {a.X, a.Y + 1}, {a.X, a.Y - 1}} {
				if mp.Passable(b.X, b.Y, sea) && !seen[mp.I(b.X, b.Y)] {
					seen[mp.I(b.X, b.Y)] = true
					q = append(q, b)
				}
			}
		}
	}
	n := int(o.v[id]) - 1
	return classicalPos(g, float64(n%mp.W)+.5, float64(n/mp.W)+.5)
}
func classicalPos(g *Game, x, y float64) string {
	return ftoa(x/float64(g.Map.W)) + "," + ftoa(y/float64(g.Map.W))
}
