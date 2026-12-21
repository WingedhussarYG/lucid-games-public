package main

import (
	"math"
	"math/bits"
)

// Grid iteration is still row-major, and each cell keeps its old entity order.
// Only cells that were populated during the previous build need clearing.
type searchGrid37 struct {
	used     []int
	mask     []uint64
	marks    []uint32
	epoch    uint32
	querying bool
	vision   map[float64][]int
	trueRow  []bool
}

func (g *Game) rebuildGrid() {
	m := g.Map
	n := m.W * m.H
	c := &g.search37
	if len(g.grid) != n || len(c.mask) != (n+63)/64 {
		if len(g.grid) != n {
			g.grid = make([][]int32, n)
		} else {
			for i := range g.grid {
				g.grid[i] = g.grid[i][:0]
			}
		}
		c.mask = make([]uint64, (n+63)/64)
	} else {
		for _, i := range c.used {
			g.grid[i] = g.grid[i][:0]
		}
		clear(c.mask)
	}
	c.used = c.used[:0]
	for _, e := range g.Kuli {
		if e.Dead || e.T == ENature || e.In != 0 {
			continue
		}
		x, y := int(e.X), int(e.Y)
		if e.T == EUnit {
			if m.In(x, y) {
				g.addGrid37(m.I(x, y), int32(e.ID))
			}
			continue
		}
		x1, y1 := min(m.W, x+e.fw()), min(m.H, y+e.fh())
		x = max(x, 0)
		for yy := max(y, 0); yy < y1; yy++ {
			base := yy * m.W
			for xx := x; xx < x1; xx++ {
				g.addGrid37(base+xx, int32(e.ID))
			}
		}
	}
}

func (g *Game) addGrid37(i int, id int32) {
	if len(g.grid[i]) == 0 {
		g.search37.used = append(g.search37.used, i)
		g.search37.mask[i>>6] |= uint64(1) << uint(i&63)
	}
	g.grid[i] = append(g.grid[i], id)
}

// Reuse visit stamps for the common case. Recursive callbacks must not erase
// the caller's visited set. Sparse imported IDs use the original local map.
func (g *Game) near(x, y, r float64, f func(e *Ent) bool) {
	m := g.Map
	x0, y0 := max(0, int(x-r)-1), max(0, int(y-r)-1)
	x1, y1 := min(m.W-1, int(x+r)+1), min(m.H-1, int(y+r)+1)
	if x0 > x1 || y0 > y1 {
		return
	}
	c := &g.search37
	var seen map[int32]bool
	var marks []uint32
	if !c.querying {
		c.querying = true
		defer func() { c.querying = false }()
		if g.nextID >= len(c.marks) && g.nextID < 1<<20 {
			c.marks = make([]uint32, max(256, 2*len(c.marks), g.nextID+1))
		}
		c.epoch++
		if c.epoch == 0 {
			clear(c.marks)
			c.epoch = 1
		}
		marks = c.marks
	}
	epoch := c.epoch
	for ty := y0; ty <= y1; ty++ {
		last := ty*m.W + x1
		for i := ty*m.W + x0; i <= last; i++ {
			// Read each mask again after a visit. A callback may rebuild the
			// grid (mobile structures) or initiate a nested search.
			if i>>6 < len(c.mask) {
				word := c.mask[i>>6] >> uint(i&63)
				if word == 0 {
					i |= 63
					continue
				}
				i += bits.TrailingZeros64(word)
				if i > last {
					break
				}
			}
			for _, id := range g.grid[i] {
				if uint32(id) < uint32(len(marks)) {
					if marks[id] == epoch {
						continue
					}
					marks[id] = epoch
				} else {
					if seen == nil {
						seen = make(map[int32]bool)
					}
					if seen[id] {
						continue
					}
					seen[id] = true
				}
				if e := g.byID[int(id)]; e != nil && !e.Dead && f(e) {
					return
				}
			}
		}
	}
}

// The integer circle predicate is exactly the one used by the simulation.
// Each entry gives the inclusive half-width at abs(dy). No rounding via sqrt.
func (c *searchGrid37) sightRows(los float64) []int {
	if row := c.vision[los]; row != nil {
		return row
	}
	r := int(math.Ceil(los))
	row := make([]int, r+1)
	x := r
	for y := 0; y <= r; y++ {
		for x >= 0 && float64(x*x+y*y) > los*los+.5 {
			x--
		}
		row[y] = x
	}
	if c.vision == nil {
		c.vision = make(map[float64][]int)
	}
	// Bound auxiliary cache memory for mods with continuously changing ranges.
	if len(c.vision) < 256 {
		c.vision[los] = row
	}
	return row
}

func (g *Game) updateVisibility() {
	m := g.Map
	c := &g.search37
	if len(c.trueRow) < m.W {
		c.trueRow = make([]bool, m.W)
		for i := range c.trueRow {
			c.trueRow[i] = true
		}
	}
	for _, p := range g.P {
		if p.Visible == nil {
			p.Visible = make([]bool, m.W*m.H)
			p.Explored = make([]bool, m.W*m.H)
		}
		if !p.NoFog {
			clear(p.Visible)
		} else {
			for i := range p.Visible {
				p.Visible[i] = true
			}
		}
		if p.RevealAll {
			for i := range p.Explored {
				p.Explored[i] = true
			}
		}
	}
	for _, e := range g.Kuli {
		if e.Dead || e.Owner < 0 || e.T == ENature {
			continue
		}
		p := g.P[e.Owner]
		los := 4.
		if e.St != nil && e.St.LOS > 0 {
			los = e.St.LOS
		}
		if e.T == EBuilding && !e.Built {
			los = 2
		}
		cx, cy := int(e.CX()), int(e.CY())
		rows := c.sightRows(los)
		r := len(rows) - 1
		// Both visibility channels are monotone inside this pass. Copy a
		// complete contiguous span once per recipient, before ability reveals.
		reveal := func(q *Player) {
			for dy := max(-r, -cy); dy <= min(r, m.H-1-cy); dy++ {
				k := dy
				if k < 0 {
					k = -k
				}
				dx := rows[k]
				x0, x1 := max(0, cx-dx), min(m.W, cx+dx+1)
				if x0 >= x1 {
					continue
				}
				base := (cy + dy) * m.W
				copy(q.Visible[base+x0:base+x1], c.trueRow)
				copy(q.Explored[base+x0:base+x1], c.trueRow)
			}
		}
		reveal(p)
		if p.Team != 0 {
			for _, q := range g.P {
				if q.ID != p.ID && q.Team == p.Team && q.Visible != nil {
					reveal(q)
				}
			}
		}
	}
	g.abVisibility()
}
