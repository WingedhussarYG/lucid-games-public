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

// publicHoverTrader draws a land trader as a hover vehicle in the faction's palette: a cargo hull
// on a hover skirt with glowing lift pads and a shadow gap underneath, no wheels. The look follows
// the faction's art culture (organic for hive factions, timber and brass for fantasy factions,
// panelled metal otherwise). The mesh is normalised by publicUnitModel like every other unit.
func publicHoverTrader(m *Mesh, c *SFCtx, p publicArtProfile, u publicUniform, fantasy bool) {
	glow := c.Glow
	// hoverBase draws the lift skirt: a continuous panel that comes down almost to the
	// ground, a wide glowing lift field under it and long flat vent strips along its
	// lower edge. Nothing under the hull is round or dark, so it never reads as wheels.
	hoverBase := func(x0, x1, hw float64, skirt RGB) {
		const zb, zt = .03, .15
		in, ch := .025, .07
		oct := func(x0, x1, hw, z float64) []V3 {
			c := math.Min(ch, hw*.6)
			return []V3{v3(x0+c, -hw, z), v3(x1-c, -hw, z), v3(x1, -hw+c, z), v3(x1, hw-c, z), v3(x1-c, hw, z), v3(x0+c, hw, z), v3(x0, hw-c, z), v3(x0, -hw+c, z)}
		}
		// lift field on the ground, wider than the hull so the glow shows round the skirt
		m.Glow(glow.Mix(hexc(0xffffff), .15), oct(x0-.05, x1+.05, hw+.05, .004)...)
		lo, hi := oct(x0+in, x1-in, hw-in, zb), oct(x0, x1, hw, zt)
		for i := range lo {
			k := (i + 1) % len(lo)
			m.Face(skirt, lo[i], lo[k], hi[k], hi[i])
		}
		m.Face(skirt.Scale(1.1), hi...)
		// glowing vent strips just above the skirt's lower edge, on all four sides
		for _, s := range []float64{-1, 1} {
			y := (hw - in*.8) * s
			m.Glow(glow, v3(x0+ch+.02, y-.002*s, zb+.012), v3(x1-ch-.02, y-.002*s, zb+.012), v3(x1-ch-.02, y+.004*s, zb+.05), v3(x0+ch+.02, y+.004*s, zb+.05))
			x := x0 + in*.8
			if s > 0 {
				x = x1 - in*.8
			}
			m.Glow(glow, v3(x, -hw*.45, zb+.012), v3(x, hw*.45, zb+.012), v3(x+.004*s, hw*.45, zb+.05), v3(x+.004*s, -hw*.45, zb+.05))
		}
	}
	w := .27 + .012*float64(p.pattern%4)
	switch {
	case p.culture == publicHive:
		// living hover beast-barge: segmented carapace over a glowing lift membrane
		hoverBase(-.52, .52, w*.86, u.shell.Mix(glow, .18))
		m.Ellipsoid(v3(-.54, 0, .3), v3(.54, 0, .3), w*.8, 9, u.cloth)
		for i, x := range []float64{-.36, -.12, .12, .36} {
			col := u.shell
			if i%2 == 1 {
				col = u.shell.Scale(.9)
			}
			m.Ellipsoid(v3(x-.13, 0, .42), v3(x+.13, 0, .42), w*.78, 8, col)
		}
		m.Ellipsoid(v3(.42, 0, .3), v3(.66, 0, .3), .1, 7, u.trim)
		m.Glow(glow, v3(.62, -.05, .33), v3(.62, .05, .33), v3(.66, 0, .36))
	case fantasy:
		// timber-and-brass levitating barge with a canopy over a glowing rune skirt
		m.SetMat(MatPlank)
		publicHull(m, []float64{-.6, -.45, .35, .62}, []float64{w * 1.5, w * 1.9, w * 1.9, w * .1}, []float64{.18, .24, .24, .05}, 0, .2, u.cloth.Mix(hexc(0x7a5634), .45))
		m.SetMat(MatMetal)
		m.Box(-.5, -w*.98, .3, .52, w*.98, .33, u.trim, u.trim)
		hoverBase(-.62, .62, w*.95, u.trim.Mix(hexc(0x7a5634), .35))
		m.SetMat(MatCloth)
		m.Box(-.4, -w*.85, .33, .18, w*.85, .52, u.shell, u.shell.Scale(1.1))
		m.Face(u.trim, v3(-.42, -w*.9, .52), v3(.2, -w*.9, .52), v3(.2, 0, .64), v3(-.42, 0, .64))
		m.Face(u.trim.Scale(.9), v3(-.42, w*.9, .52), v3(-.42, 0, .64), v3(.2, 0, .64), v3(.2, w*.9, .52))
		m.SetMat(MatMetal)
		publicBeam(m, v3(.48, 0, .3), v3(.72, 0, .46), .03, .02, u.trim)
		m.Glow(glow, v3(.7, -.03, .44), v3(.7, .03, .44), v3(.75, 0, .5))
	default:
		// panelled hover hauler: lift skirt, cargo pods and cab
		hoverBase(-.6, .6, w*1.05, u.trim)
		m.Loft([]float64{-.62, -.5, .38, .62}, [][][2]float64{secOct(w*1.7, .2, .14, .05), secOct(w*2, .26, .14, .06), secOct(w*2, .26, .14, .06), secOct(w*1.3, .16, .15, .04)}, u.cloth, true)
		for i, x := range []float64{-.48, -.22} {
			col := u.shell
			if i == 1 {
				col = u.shell.Scale(.92)
			}
			m.Box(x, -w*.82, .4, x+.24, w*.82, .6, col, col.Scale(1.08))
			m.Box(x+.02, -w*.83, .48, x+.22, w*.83, .51, u.trim, u.trim)
		}
		m.Loft([]float64{.12, .5}, [][][2]float64{secOct(w*1.6, .22, .4, .05), secOct(w*1.1, .14, .4, .04)}, u.shell, true)
		m.Glow(glow.Mix(hexc(0xffffff), .3), v3(.47, -w*.4, .47), v3(.47, w*.4, .47), v3(.36, w*.55, .58), v3(.36, -w*.55, .58))
		for _, s := range []float64{-1, 1} {
			publicFin(m, v3(-.58, w*.75*s, .4), v3(-.42, w*.75*s, .4), v3(-.6, w*.75*s, .62), .02, u.trim)
		}
	}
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
