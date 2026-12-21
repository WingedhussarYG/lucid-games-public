package main

import "math"

// The game already selects the species, resource type and ground-cover pattern.
// Read only the occupied tile and its immediate neighbours. Forest tiles can
// hide the original snow or sand. Don't mistake the world border for a shore.
const (
	exposureNone36 int8 = iota
	exposureSnow36
	exposureDune36
	exposureTide36
	exposureCinder36
)

func exposure36(m *Map, x, y int, p *Planet) int8 {
	if m == nil || !m.In(x, y) {
		return exposureNone36
	}
	snowy, dry := m.Biome == bSnow, m.Biome == bDesert
	if p != nil {
		detail := planetFXs[p.Key].Detail
		if p.Void || detail == dtDeck {
			return exposureNone36
		}
		if p.Lava || detail == dtVolcano {
			return exposureCinder36
		}
		snowy = p.Biome == bSnow || detail == dtSnow || detail == dtIce
		dry = p.Biome == bDesert || detail == dtSand
	}
	tile := m.T[m.I(x, y)]
	if snowy || tile == TSnow {
		return exposureSnow36
	}
	wet := shipWaterT(tile)
	sand := tile == TSand
	for _, off := range [4][2]int{{-1, 0}, {1, 0}, {0, 1}, {0, -1}} {
		i, j := x+off[0], y+off[1]
		if !m.In(i, j) {
			continue
		}
		t := m.T[m.I(i, j)]
		if t == TSnow && tile == TForest {
			return exposureSnow36
		}
		if shipWaterT(t) {
			wet = true
		}
		if t == TSand && tile == TForest {
			sand = true
		}
	}
	if wet {
		return exposureTide36
	}
	if sand || dry {
		return exposureDune36
	}
	return exposureNone36
}

func natureExposure36(m *Map, e *Ent) int8 {
	switch e.NK {
	case NTree, NStone, NGold, NBerry:
		// Planetary firs already have layered snow, while terrestrial firs do not.
		if p := curPlanet; p != nil && e.NK == NTree && p.Plant == plConifer && p.Biome == bSnow {
			return exposureNone36
		}
		return exposure36(m, int(e.X), int(e.Y), curPlanet)
	}
	return exposureNone36
}
func coverExposure36(m *Map, x, y, k int) int8 {
	if k >= numDoodads {
		return exposureNone36
	}
	zone := exposure36(m, x, y, curPlanet)
	// xteDoodad already coats rock and pebble tops on designated winter worlds.
	if zone == exposureSnow36 && (k == dRock || k == dPebbles) && curPlanet != nil && xteSnowy(curPlanet) {
		return exposureNone36
	}
	return zone
}

// Build small folds, damp mineral edges and deposits on actual mesh faces.
// Never move the original vertices, and bound every addition within the
// original extent. Crystals, metals, lamps, food markers and wildlife retain
// their identifying colours. This runs once per sprite, never per frame.
func coatExposure36(m *Mesh, zone int8) *Mesh {
	if zone == exposureNone36 || m == nil || !m.MapDetail || meshFaces(m) == 0 {
		return m
	}
	lo, hi := meshBounds(m)
	span := math.Max(hi.Z-lo.Z, 1e-5)
	bounds := confines35{lo, hi}
	add := NewMesh()
	count := 0
	for _, part := range m.Parts {
		for i := range part.F {
			f := &part.F[i]
			if f.Glow || f.Alpha < .96 || len(f.P) < 3 {
				continue
			}
			stone := f.M == MatRock || f.M == MatStone
			if !stone && f.M != MatLeaf && f.M != MatBark {
				continue
			}
			pos := centroid(f.P)
			z := (pos.Z - lo.Z) / span
			c := f.C
			// Ignore frost already baked into planet-specific foliage.
			if zone == exposureSnow36 && c.R > .66 && c.G > .69 && c.B > .71 {
				continue
			}
			a, b, d := f.P[0], f.P[1], f.P[2]
			cross := b.Sub(a).Cross(d.Sub(a))
			area := cross.Len()
			if area < 1e-9 {
				continue
			}
			n := cross.Mul(1 / area)
			if n.Dot(viewDir) < 0 {
				n = n.Mul(-1)
			}
			up := math.Max(0, n.Z)
			tone := c
			switch zone {
			case exposureSnow36:
				if up < .24 || (!stone && z < .27) {
					continue
				}
				tone = hexc(0xe4eff9)
				f.C = c.Mix(tone, (.13+.51*up)*(.62+.38*z))
			case exposureDune36:
				tone = hexc(0xdab374)
				if f.M == MatLeaf {
					tone = hexc(0xc5ad61)
				}
				f.C = c.Mix(tone, .08+.25*(1-z)+.06*up)
			case exposureTide36:
				if z > .49 {
					continue
				}
				tone = hexc(0x518078)
				f.C = c.Scale(.70+.56*z).Mix(tone, .21)
				if !stone || z < .13 {
					continue
				}
				tone = hexc(0xb0bda3)
			case exposureCinder36:
				f.C = c.Mix(hexc(0x332526), .18+.24*(1-z))
				if !stone || z > .74 {
					continue
				}
				tone = hexc(0xd76636)
				// Some worlds use violet or green energy rivers instead of molten rock.
				if p := curPlanet; p != nil && p.Lava && p.Water[0] != (RGB{}) {
					tone = p.Water[0]
				}
			}
			if count >= 24 || area < .00026 || n.Dot(viewDir) < .2 {
				continue
			}
			center := a.Add(b).Add(d).Mul(1.0 / 3)
			rise := math.Min(.009, .077*math.Sqrt(area))
			tip := bounds.offset(center, n.Mul(rise))
			if tip.Sub(center).Len() < 1e-5 {
				continue
			}
			u, v, w := lerp3(center, a, .76), lerp3(center, b, .74), lerp3(center, d, .74)
			if zone == exposureCinder36 || zone == exposureTide36 {
				// A slender crack along one edge instead of a cap.
				w = lerp3(center, d, .13)
				tip = bounds.offset(lerp3(u, v, .51), n.Mul(.48*rise))
			}
			if v.Sub(u).Cross(tip.Sub(u)).Len() < 1e-9 || w.Sub(v).Cross(tip.Sub(v)).Len() < 1e-9 {
				continue
			}
			add.SetMat(f.M)
			add.Face(tone.Mix(f.C, .36), u, v, tip)
			add.Face(tone.Mix(f.C, .62), v, w, tip)
			count++
		}
	}
	if count != 0 {
		m.Append(add)
	}
	return m
}
