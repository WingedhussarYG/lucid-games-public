package main

import "math"

// The snapshots are independent of game state. They catch direct edits from
// cheats, tactical vision, ice, or a map load without relying on tick timing.
type terrainPixels37 struct {
	terrain                []Terrain
	ice, visible, explored []bool
	depth                  []byte
	fogReady, wearDirty    bool
	buildings              []pavingStamp37
	paved                  []int
}

type pavingStamp37 struct {
	x, y  float64
	size  int
	paved bool
}

// Exact block comparisons give Go a fixed-width equality operation. No checksums
// or unsafe conversion, and every tail cell is compared even on odd map sizes.
func sameLayer37[T ~bool | ~uint8](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	for len(a) >= 64 {
		if *(*[64]T)(a) != *(*[64]T)(b) {
			return false
		}
		a, b = a[64:], b[64:]
	}
	for i, v := range a {
		if b[i] != v {
			return false
		}
	}
	return true
}

func (r *Renderer) updateFog(g *Game) {
	if r.refreshMapPixels37(g) {
		r.mapTex.WritePixels(r.mapPix)
	}
}

func (r *Renderer) refreshMapPixels37(g *Game) bool {
	c := &r.pixels37
	m, p := g.Map, g.P[g.Human]
	changed := c.wearDirty
	c.wearDirty = false
	if g.dirty && (!sameLayer37(c.terrain, m.T) || !sameLayer37(c.ice, m.Ice)) {
		c.terrain = append(c.terrain[:0], m.T...)
		c.ice = append(c.ice[:0], m.Ice...)
		for i := range m.T {
			v := renderTileID(m, i)
			if r.mapPix[i*4] != v {
				r.mapPix[i*4] = v
				changed = true
			}
		}
	}
	if c.fogReady && sameLayer37(c.visible, p.Visible) && sameLayer37(c.explored, p.Explored) && sameLayer37(c.depth, r.depth) {
		return changed
	}
	c.fogReady = true
	c.visible = append(c.visible[:0], p.Visible...)
	c.explored = append(c.explored[:0], p.Explored...)
	c.depth = append(c.depth[:0], r.depth...)
	for i := range m.T {
		v := byte(0)
		if p.Visible != nil {
			if p.Visible[i] {
				v = 128
			} else if p.Explored[i] {
				v = 64
			}
		}
		if i < len(r.depth) {
			v += r.depth[i]
		}
		if r.mapPix[i*4+1] != v {
			r.mapPix[i*4+1] = v
			changed = true
		}
	}
	return changed
}

// Store the exact inputs to each ground stamp, including mobile-building
// positions. Comparing the previous list avoids hash collisions and redraws.
func (r *Renderer) updateWear(g *Game) {
	c := &r.pixels37
	changed := false
	n := g.Map.W
	count := 0
	for _, e := range g.Kuli {
		if e.T != EBuilding || e.Dead || isFieldK(e.BK) || wallFam(e.BK) != 0 {
			continue
		}
		stamp := pavingStamp37{e.CX(), e.CY(), e.Size, paveK[e.BK] && e.Owner >= 0 && g.P[e.Owner].Age >= 2}
		if count >= len(c.buildings) {
			c.buildings = append(c.buildings, stamp)
			changed = true
		} else if c.buildings[count] != stamp {
			c.buildings[count] = stamp
			changed = true
		}
		count++
	}
	if count == len(c.buildings) && !changed {
		return
	}
	c.buildings = c.buildings[:count]
	c.wearDirty = true
	// The two 4-bit channels are maxima of values in [0,1]. Quantization
	// is monotone, so taking maxima after rounding is bit-for-bit equivalent.
	for _, i := range c.paved {
		r.mapPix[i] = 0
	}
	c.paved = c.paved[:0]
	stamp := func(cx, cy, rad float64, shift uint) {
		y0, y1 := max(0, int(cy-rad-1)), min(n-1, int(cy+rad+1))
		x0, x1 := max(0, int(cx-rad-1)), min(n-1, int(cx+rad+1))
		mask := byte(15 << shift)
		for y := y0; y <= y1; y++ {
			dy := math.Abs(float64(y) + .5 - cy)
			for x := x0; x <= x1; x++ {
				d := math.Max(math.Abs(float64(x)+.5-cx), dy)
				if d > rad+1 {
					continue
				}
				v := byte(math.Round(clamp01(1-math.Max(0, d-rad))*15)) << shift
				i := (y*n+x)*4 + 2
				old := r.mapPix[i]
				if v <= old&mask {
					continue
				}
				if old == 0 {
					c.paved = append(c.paved, i)
				}
				r.mapPix[i] = (old &^ mask) | v
			}
		}
	}
	for _, s := range c.buildings {
		half := float64(s.size) / 2
		stamp(s.x, s.y, half+.7, 4)
		if s.paved {
			stamp(s.x, s.y, half+1.3, 0)
		}
	}
}
