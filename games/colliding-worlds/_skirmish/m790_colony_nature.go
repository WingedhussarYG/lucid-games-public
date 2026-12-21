package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Colony models are generated on a cache miss using the colony's own planet.
// Its environment also keys the ground and sprite caches. No selection of a
// planet in this file sets the global planet used by a battle or saved game.
func colonySlot36(p *Planet) int {
	for i, candidate := range sfPlanets {
		if candidate.Key == p.Key {
			return i + 1
		}
	}
	return 0
}

// Capture the legacy mineral envelopes once. They are independent of colour.
// Only the bounds survive. Every rendered mineral uses the combat ore builder.
var colonyOreBounds36 = func() [3]confines35 {
	var bounds [3]confines35
	for v := range bounds {
		bounds[v].lo, bounds[v].hi = meshBounds(sfOreMesh(RGB{}, v))
	}
	return bounds
}()

// Match all six planes before the original colonyFitMesh scale and translation.
// This retains even the narrower axis of each asymmetric resource variant.
func colonyEnclose36(m *Mesh, bounds confines35) *Mesh {
	lo, hi := meshBounds(m)
	if bounds.lo == lo && bounds.hi == hi {
		return m
	}
	fit := func(q, a, b, c, d float64) float64 {
		if q <= a {
			return c
		}
		if q >= b {
			return d
		}
		return c + (d-c)*((q-a)/(b-a))
	}
	m.Transform(func(q V3) V3 {
		return v3(fit(q.X, lo.X, hi.X, bounds.lo.X, bounds.hi.X),
			fit(q.Y, lo.Y, hi.Y, bounds.lo.Y, bounds.hi.Y),
			fit(q.Z, lo.Z, hi.Z, bounds.lo.Z, bounds.hi.Z))
	})
	return m
}

func colonyPlant36(p *Planet, variant int) *Mesh {
	m := xtePlantFor36(p.Plant, p.PlantA, p.PlantB, variant, p)
	if m == nil {
		return sfPlantMesh(p.Plant, p.PlantA, p.PlantB, variant)
	}
	lo, hi := meshBounds(m)
	refineHarvestSite(m, p, variant)
	refineNaturePlanet35(m, NTree, p.Plant*3+variant, p, colonySlot36(p))
	return colonyEnclose36(m, confines35{lo, hi})
}

func colonyOre36(p *Planet, ore RGB, variant int) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	seed := variant*977 + int(NStone)*53 + 5
	// Retain native ore colour and the shore/ice tint supplied by scenery.
	xteOreNode(m, ore, seed)
	refineNaturePlanet35(m, NStone, variant, p, colonySlot36(p))
	return colonyEnclose36(m, colonyOreBounds36[variant%3])
}

// Low relief and ground markings are painted into the cached ground, never
// inserted as game objects. A single mark belongs to one empty terrain cell.
func colonyGrain36(dst *ebiten.Image, proj colonyProjection, land colonyLandscape, x, y int, seed int, terrain uint8, base RGB) {
	r := fxHash(x, y, seed+159)
	if r > .39 {
		return
	}
	p := land.planet
	f, g := float64(x)+.39+.22*fxHash(x, y, seed+127), float64(y)+.39+.22*fxHash(y, x, seed+138)
	if f < -2 || g < -2 || f > float64(proj.n)+2 || g > float64(proj.n)+2 {
		if land.style == "ocean" {
			n := float64(proj.n)
			d := math.Max(math.Max(-f, f-n), math.Max(-g, g-n))
			if d > 2.3+.8*math.Sin(f*.6)+.7*math.Cos(g*.5) {
				terrain = 1
			}
		}
	}
	mark := func(col RGB, x0, y0, x1, y1, x2, y2 float64) {
		colonyWorldPolygon(dst, proj, col, [2]float64{f + x0, g + y0}, [2]float64{f + x1, g + y1}, [2]float64{f + x2, g + y2})
	}
	dark, light := base.Scale(.79), base.Scale(1.17)
	switch {
	case p.Lava || land.style == "forge":
		// Cooling crust along the bright edge of a fissure.
		mark(dark, -.32, .15, -.04, -.05, .14, -.08)
		mark(base.Mix(p.Lights, .49), -.09, .03, .28, -.22, .07, -.03)
	case terrain == 1:
		// Two broken ripples following the contour of a lagoon.
		foam := base.Mix(hexc(0xdffaff), .38)
		mark(foam, -.32, .19, -.09, -.08, .21, -.31)
		mark(foam, -.06, .25, .03, .12, .16, .05)
	case p.Void || land.style == "city" || land.style == "hulk":
		mark(dark, -.3, -.16, .29, -.16, .29, -.11)
		mark(light, .29, -.1, .29, .23, .24, .23)
	case p.Biome == bSnow || land.style == "ice":
		mark(base.Mix(p.Water[1], .46), -.29, -.1, .09, -.06, .04, .01)
		mark(base.Mix(hexc(0xffffff), .75), .09, -.06, .05, .04, .26, .23)
		mark(dark, .1, .03, .08, .07, .02, .26)
	case terrain == 2 || land.style == "mining" || land.style == "ruins":
		mark(dark, -.25, .04, .13, -.18, .24, -.09)
		mark(base.Mix(p.Ore, .55), -.25, .04, .24, -.09, .1, .14)
		mark(light, -.1, .05, .19, -.07, .15, .02)
	case p.Biome == bDesert || land.style == "desert":
		// Wind ridges with a shallow, cooler lee face.
		mark(light, -.33, -.1, .01, -.19, .32, -.03)
		mark(dark, -.33, -.1, .32, -.03, .05, 0)
	case land.style == "agri":
		for _, a := range []float64{-.19, 0, .19} {
			mark(base.Mix(p.PlantA, .35), a, -.26, a+.05, .05, a, .27)
		}
	default:
		leaf := base.Mix(p.PlantA, .48)
		mark(leaf.Scale(.81), -.23, .08, .04, -.13, .15, .12)
		mark(leaf.Scale(1.28), -.02, .05, -.11, -.21, .05, -.03)
		if p.Biome == bTropical || land.style == "jungle" || r < .13 {
			mark(leaf.Scale(1.16), .08, .07, .29, -.11, .23, .12)
		}
	}
}
