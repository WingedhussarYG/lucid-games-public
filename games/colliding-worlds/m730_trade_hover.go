package main

import (
	"math"
	"sort"
	"sync"
)

// Land trade units of every SF faction (the units that run market trade routes) are hover
// vehicles: they cross land and water alike, but cliffs, rocks, buildings and other blocked
// tiles still stop them (Map.Passable checks Occ before the terrain). They all share one size,
// taken from the standard armoured transport (tradeRefKey) after the size tables have run.

// tradeRefKey: the faction-neutral standard armoured transport whose size every land trader uses.
const tradeRefKey = "iloin_apc"

// tradeBodyFit shrinks the trader hull inside the reference transport's size. The transport's
// longest span includes its gun, aerial and open frame, while the trader is a solid hull with a
// lift field round it, so at the same span the trader looks clearly bigger on screen.
const tradeBodyFit = .92

// sfLandTrader: a market trade unit (not the dock trade ship) of an SF faction.
func sfLandTrader(su *SFUnit) bool {
	return su != nil && su.Role == RTrader && su.Bld != BDock && su.f != nil && su.f != sfCheatFac
}

// tradeHoverUnit: the unit moves as a land trade hover vehicle.
func tradeHoverUnit(u *UnitData) bool {
	return u != nil && u.Int == "h_trade_wagon" && u.FacKey != ""
}

// sfUnifyTraders gives every land trader the display size, height, selection radius and
// collision radius of the reference transport. It runs after sfInitDisplaySizes and g9InitRadii.
func sfUnifyTraders() {
	var ref *SFUnit
	for _, f := range sfDefs {
		for _, su := range f.Units {
			if su.Key == tradeRefKey && su.U != nil {
				ref = su
			}
		}
	}
	if ref == nil {
		return
	}
	disp, h := sfDisplaySize(ref), ref.H
	rad, ok := g9RadByUID[ref.ID]
	for _, f := range sfDefs {
		for _, su := range f.Units {
			if !sfLandTrader(su) || su.U == nil {
				continue
			}
			su.H = h
			su.displaySize = disp
			su.U.SFH = ref.U.SFH
			su.U.Radius = ref.U.Radius
			if ok {
				g9RadByUID[su.ID] = rad
			}
		}
	}
}

// tradeRouteOK: whether a trader with the given mobility can drive from one trade building to
// another. Results are kept for two minutes (walls and new buildings can change the answer).
func (g *Game) tradeRouteOK(owner int, from, to *Ent, hover bool) bool {
	if from == nil || to == nil || g.Map == nil {
		return false
	}
	key := [3]int{from.ID, to.ID, 0}
	if hover {
		key[2] = 1
	}
	if g.tradeReach == nil {
		g.tradeReach = map[[3]int]tradeReachMemo{}
	}
	if v, ok := g.tradeReach[key]; ok && g.Time-v.t < 120 {
		return v.ok
	}
	m := g.Map
	sx, sy, ok := m.FreeNear(int(from.CX()), int(from.CY()), false)
	found := false
	if ok {
		who, hov, crush, last := m.Who, m.Hover, m.crush, m.LastFound
		m.Who, m.Hover, m.crush = owner, hover, false
		x0, y0 := int(to.X), int(to.Y)
		m.FindPath(sx, sy, x0, y0, x0+to.fw()-1, y0+to.fh()-1, false, true, 40000)
		found = m.LastFound
		m.Who, m.Hover, m.crush, m.LastFound = who, hov, crush, last
	}
	g.tradeReach[key] = tradeReachMemo{found, g.Time}
	return found
}

type tradeReachMemo struct {
	ok bool
	t  float64
}

// playerTradeHover: the player's market trade unit hovers (every SF faction).
func playerTradeHover(p *Player) bool {
	return p != nil && p.Civ != nil && p.Civ.SF != nil
}

// meshBodyExtent: the extent of a mesh along X, Y and Z, area-weighted and trimmed to the 1-99%
// range, so thin parts (an aerial, a gun barrel) do not count as body.
func meshBodyExtent(m *Mesh) V3 {
	type wv struct {
		v [3]float64
		w float64
	}
	var all []wv
	tot := 0.
	for _, p := range m.Parts {
		for _, f := range p.F {
			a := 0.
			for i := 1; i+1 < len(f.P); i++ {
				a += f.P[i].Sub(f.P[0]).Cross(f.P[i+1].Sub(f.P[0])).Len() / 2
			}
			for _, q := range f.P {
				all = append(all, wv{[3]float64{q.X, q.Y, q.Z}, a / float64(len(f.P))})
				tot += a / float64(len(f.P))
			}
		}
	}
	var out [3]float64
	for k := 0; k < 3; k++ {
		sort.Slice(all, func(i, j int) bool { return all[i].v[k] < all[j].v[k] })
		lo, hi, acc := 0., 0., 0.
		for _, e := range all {
			if acc < tot*.01 {
				lo = e.v[k]
			}
			if acc < tot*.99 {
				hi = e.v[k]
			}
			acc += e.w
		}
		out[k] = hi - lo
	}
	return v3(out[0], out[1], out[2])
}

var (
	tradeRefBodyOnce sync.Once
	tradeRefBodyV    V3
)

// tradeRefBody: the body box of the standard transport as drawn (its baked concept model when the
// pack is in), measured once at rest.
func tradeRefBody() V3 {
	tradeRefBodyOnce.Do(func() {
		for _, su := range sfUnitByID {
			if su.Key == tradeRefKey && su.U != nil {
				tradeRefBodyV = meshBodyExtent(sfUnitMesh(su.U, nil, playerColors[0], 0, 0, 0))
				return
			}
		}
	})
	return tradeRefBodyV
}

// tradeFitRef fits a land trader (already at its display scale, facing +X) to the transport's body
// box: as long as the transport, no wider and no taller, and not much lower. Each hull keeps
// its own look; only its proportions follow the transport, so every trader reads as the same size.
func tradeFitRef(m *Mesh) {
	rb := tradeRefBody()
	lo, hi := meshBounds(m)
	d := hi.Sub(lo)
	if rb.X <= 0 || d.X <= 0 || d.Y <= 0 || d.Z <= 0 {
		return
	}
	sx := .97 * rb.X / d.X
	sy := math.Min(1, rb.Y/d.Y)
	sz := math.Min(1, rb.Z/d.Z)
	if d.Z*sz < .9*rb.Z {
		sz = .9 * rb.Z / d.Z
	}
	cx, cy := (lo.X+hi.X)/2, (lo.Y+hi.Y)/2
	m.Transform(func(p V3) V3 { return v3(cx+(p.X-cx)*sx, cy+(p.Y-cy)*sy, lo.Z+(p.Z-lo.Z)*sz) })
}
