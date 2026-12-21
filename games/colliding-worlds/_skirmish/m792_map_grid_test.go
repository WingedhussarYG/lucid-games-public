package main

import (
	"math"
	"slices"
	"testing"
)

type referenceTerrain37 struct {
	wearSig       int
	wearBuf       []float64
	mapPix, depth []byte
}

func scene37(n, count int) *Game {
	g := &Game{Map: NewMap(n, n), byID: make(map[int]*Ent), dirty: true}
	for j := 0; j < 6; j++ {
		g.P = append(g.P, &Player{ID: j, Team: []int{1, 2, 0, 1, 2, 1}[j], Age: j % 4, NoFog: j == 2, RevealAll: j == 3})
	}
	for i := 1; i <= count; i++ {
		u := &Ent{T: EUnit, ID: i, Owner: i % 6, X: float64((i*103+i/9)%(n+6)-3) + .29, Y: float64((i*73+i/7)%(n+6)-3) + .67, Dead: i%33 == 0, St: &Stats{LOS: []float64{.2, 1.24, 4, 7.73, 9.41, 13, 16}[i%7]}}
		if i%4 == 0 {
			u.T = EBuilding
			u.Size = 1 + i%5
			u.BK = []BKind{BTownCenter, BDock, BFarm, BWall, BGate, BHouse, BCastle}[i%7]
			u.Built = i%3 != 0
		}
		if i%9 == 0 {
			u.T = ENature
		}
		if i%43 == 0 {
			u.In = 1
		}
		if i%17 == 0 && u.T == EBuilding {
			u.FW = 5
			u.FH = 2
		}
		g.Kuli = append(g.Kuli, u)
		g.byID[i] = u
	}
	g.nextID = count
	return g
}

func TestSkirmishGridParity37(t *testing.T) {
	for _, n := range []int{17, 65, 96, 199} {
		a, b := scene37(n, 460), scene37(n, 460)
		for step := 0; step < 6; step++ {
			for _, g := range []*Game{a, b} {
				g.P[0].NoFog = step == 1
				g.P[1].RevealAll = step == 3
				g.P[3].Team = step % 3
				for i, e := range g.Kuli {
					if i%11 == 0 {
						e.X += .8
						e.Y -= .64
					}
					if i%37 == 0 {
						e.Dead = !e.Dead
					}
				}
			}
			a.baseline37rebuildGrid()
			b.rebuildGrid()
			for i, row := range a.grid {
				if !slices.Equal(row, b.grid[i]) {
					t.Fatalf("grid %d/%d/%d", n, step, i)
				}
			}
			if step == 3 {
				b.search37.epoch = ^uint32(0)
			}
			for k := 0; k < 20; k++ {
				read := func(g *Game, near func(float64, float64, float64, func(*Ent) bool)) []int {
					var got []int
					near(float64(k*9)-.88, float64(k*6)+.5, float64(3+k*2), func(e *Ent) bool {
						got = append(got, e.ID)
						if len(got) == 1 {
							near(3, 7, 8, func(q *Ent) bool { got = append(got, -q.ID); return len(got) == 7 })
						}
						return k%3 == 0 && len(got) > 9
					})
					return got
				}
				if !slices.Equal(read(a, a.baseline37near), read(b, b.near)) {
					t.Fatalf("candidate order %d/%d/%d", n, step, k)
				}
			}
			a.baseline37updateVisibility()
			b.updateVisibility()
			for i, p := range a.P {
				if !slices.Equal(p.Visible, b.P[i].Visible) || !slices.Equal(p.Explored, b.P[i].Explored) {
					t.Fatalf("visibility %d/%d/%d", n, step, i)
				}
			}
		}
	}
}

func TestSkirmishMapPixels37(t *testing.T) {
	const n = 67
	g := scene37(n, 580)
	g.Map.Ice = make([]bool, n*n)
	g.updateVisibility()
	a := &referenceTerrain37{mapPix: make([]byte, n*n*4), depth: make([]byte, n*n)}
	b := &Renderer{mapPix: make([]byte, n*n*4), depth: make([]byte, n*n)}
	for i := range g.Map.T {
		g.Map.T[i] = Terrain(i % int(NumTerrain))
		a.depth[i] = byte(i % 60)
		b.depth[i] = a.depth[i]
	}
	for i := 0; i < 14; i++ {
		switch i {
		case 1:
			g.Map.T[n*n-1] = TWater
		case 2:
			g.Map.Ice[n*n-1] = true
		case 3:
			g.Human = 1
		case 4:
			g.P[1].Visible[67] = !g.P[1].Visible[67]
		case 5:
			g.P[1].Age = 3
		case 6:
			g.Kuli[3].Dead = true
		case 7:
			g.Kuli[7].Size++
		case 8:
			g.P[1].Visible = nil
			g.P[1].Explored = nil
		case 9:
			g.Map.Ice = nil
		case 10:
			g.updateVisibility()
		case 11:
			g.Kuli = nil
		case 12:
			a.depth[67] = 1
			b.depth[67] = 1
		}
		for j := range g.Map.T {
			a.mapPix[4*j] = renderTileID(g.Map, j)
		}
		a.updateWear(g)
		a.updateFog(g)
		b.updateWear(g)
		b.refreshMapPixels37(g)
		if !slices.Equal(a.mapPix, b.mapPix) {
			t.Fatalf("different texture bytes, step %d", i)
		}
		b.updateWear(g)
		if b.refreshMapPixels37(g) {
			t.Fatalf("unchanged map uploaded, step %d", i)
		}
	}
}

func BenchmarkGridWork37(b *testing.B) {
	for _, mode := range []string{"original", "optimized"} {
		g := scene37(200, 1550)
		build, near, vision := g.rebuildGrid, g.near, g.updateVisibility
		if mode == "original" {
			build, near, vision = g.baseline37rebuildGrid, g.baseline37near, g.baseline37updateVisibility
		}
		build()
		b.Run(mode+"/grid", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				build()
			}
		})
		b.Run(mode+"/near", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				near(float64(i%200), 97, 16, func(e *Ent) bool { return false })
			}
		})
		b.Run(mode+"/vision", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				vision()
			}
		})
	}
}

func (g *Game) baseline37rebuildGrid() {
	n := g.Map.W * g.Map.H
	if len(g.grid) != n {
		g.grid = make([][]int32, n)
	}
	for i := range g.grid {
		g.grid[i] = g.grid[i][:0]
	}
	for _, e := range g.Kuli {
		if e.Dead || e.T == ENature || e.In != 0 {
			continue
		}
		if e.T == EUnit {
			x, y := int(e.X), int(e.Y)
			if g.Map.In(x, y) {
				i := g.Map.I(x, y)
				g.grid[i] = append(g.grid[i], int32(e.ID))
			}
		} else {
			for y := int(e.Y); y < int(e.Y)+e.fh(); y++ {
				for x := int(e.X); x < int(e.X)+e.fw(); x++ {
					if g.Map.In(x, y) {
						i := g.Map.I(x, y)
						g.grid[i] = append(g.grid[i], int32(e.ID))
					}
				}
			}
		}
	}
}

func (g *Game) baseline37near(x, y, r float64, f func(e *Ent) bool) {
	x0, y0 := int(x-r)-1, int(y-r)-1
	x1, y1 := int(x+r)+1, int(y+r)+1
	seen := map[int32]bool{}
	for ty := y0; ty <= y1; ty++ {
		for tx := x0; tx <= x1; tx++ {
			if !g.Map.In(tx, ty) {
				continue
			}
			for _, id := range g.grid[g.Map.I(tx, ty)] {
				if seen[id] {
					continue
				}
				seen[id] = true
				e := g.byID[int(id)]
				if e == nil || e.Dead {
					continue
				}
				if f(e) {
					return
				}
			}
		}
	}
}

func (g *Game) baseline37updateVisibility() {
	for _, p := range g.P {
		if p.Visible == nil {
			p.Visible = make([]bool, g.Map.W*g.Map.H)
			p.Explored = make([]bool, g.Map.W*g.Map.H)
		}
		for i := range p.Visible {
			p.Visible[i] = p.NoFog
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
		los := 4.0
		if e.St != nil && e.St.LOS > 0 {
			los = e.St.LOS
		}
		if e.T == EBuilding && !e.Built {
			los = 2
		}
		cx, cy := e.CX(), e.CY()
		r := int(math.Ceil(los))
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if float64(dx*dx+dy*dy) > los*los+0.5 {
					continue
				}
				x, y := int(cx)+dx, int(cy)+dy
				if !g.Map.In(x, y) {
					continue
				}
				i := g.Map.I(x, y)
				p.Visible[i] = true
				p.Explored[i] = true

				for _, q := range g.P {
					if q.ID != p.ID && q.Team == p.Team && p.Team != 0 {
						if q.Visible != nil {
							q.Visible[i] = true
							q.Explored[i] = true
						}
					}
				}
			}
		}
	}
	g.abVisibility()
}

func (r *referenceTerrain37) updateFog(g *Game) {
	p := g.P[g.Human]
	for i := range g.Map.T {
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
		r.mapPix[i*4+1] = v
	}

}

func (r *referenceTerrain37) updateWear(g *Game) {
	sig := 0
	for _, e := range g.Kuli {
		if e.T == EBuilding && !e.Dead && !isFieldK(e.BK) && wallFam(e.BK) == 0 {
			sig = sig*31 + e.ID*7 + e.Size
			if e.Owner >= 0 && g.P[e.Owner].Age >= 2 {
				sig += 3
			}
		}
	}
	if sig == r.wearSig && r.wearBuf != nil {
		return
	}
	r.wearSig = sig
	n := g.Map.W
	if len(r.wearBuf) != n*n*2 {
		r.wearBuf = make([]float64, n*n*2)
	}
	for i := range r.wearBuf {
		r.wearBuf[i] = 0
	}
	stamp := func(cx, cy, rad float64, ch int, v float64) {
		for y := int(cy - rad - 1); y <= int(cy+rad+1); y++ {
			for x := int(cx - rad - 1); x <= int(cx+rad+1); x++ {
				if x < 0 || y < 0 || x >= n || y >= n {
					continue
				}
				d := math.Max(math.Abs(float64(x)+0.5-cx), math.Abs(float64(y)+0.5-cy))
				if d > rad+1 {
					continue
				}
				w := v * (1 - math.Max(0, d-rad))
				if i := (y*n+x)*2 + ch; w > r.wearBuf[i] {
					r.wearBuf[i] = w
				}
			}
		}
	}
	for _, e := range g.Kuli {
		if e.T != EBuilding || e.Dead || isFieldK(e.BK) || wallFam(e.BK) != 0 {
			continue
		}
		half := float64(e.Size) / 2
		stamp(e.CX(), e.CY(), half+0.7, 0, 1)
		if paveK[e.BK] && e.Owner >= 0 && g.P[e.Owner].Age >= 2 {
			stamp(e.CX(), e.CY(), half+1.3, 1, 1)
		}
	}
	for i := 0; i < n*n; i++ {
		d := int(math.Round(clamp01(r.wearBuf[i*2]) * 15))
		p := int(math.Round(clamp01(r.wearBuf[i*2+1]) * 15))
		r.mapPix[i*4+2] = byte(d*16 + p)
	}
}
