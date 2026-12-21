package main

import (
	"bytes"
	"math"
	"math/rand"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// Retain the original scan as an independent order and de-duplication oracle.
func oldRealmNear(g *Game, x, y, r float64, f func(*Ent) bool) {
	seen := map[int32]bool{}
	for ty := int(y-r) - 1; ty <= int(y+r)+1; ty++ {
		for tx := int(x-r) - 1; tx <= int(x+r)+1; tx++ {
			if !g.Map.In(tx, ty) {
				continue
			}
			for _, id := range g.grid[g.Map.I(tx, ty)] {
				if seen[id] {
					continue
				}
				seen[id] = true
				if e := g.byID[int(id)]; e != nil && !e.Dead && f(e) {
					return
				}
			}
		}
	}
}

func realmSparseFixture() *Game {
	g := &Game{Map: NewMap(200, 200), byID: map[int]*Ent{}}
	rng := rand.New(rand.NewSource(915))
	for i := 1; i <= 1000; i++ {
		e := &Ent{ID: i, T: EUnit, X: rng.Float64() * 200, Y: rng.Float64() * 200}
		if i%7 == 0 {
			e.T = EBuilding
			e.Size = 4
		}
		if i%11 == 0 {
			e.T = ENature
		}
		if i%13 == 0 {
			e.Dead = true
		}
		if i%19 == 0 {
			e.In = 2
		}
		if i == 1 {
			e.X, e.Y, e.T, e.Size = 62, 0, EBuilding, 4
		}
		if i == 2 {
			e.X, e.Y = 63, 1
		}
		g.Ents = append(g.Ents, e)
		g.byID[i] = e
		g.nextID = i
	}
	g.rebuildGrid()
	return g
}
func TestRealtimeGridAndSearch(t *testing.T) {
	g := realmSparseFixture()
	g.fast.stamp = ^uint32(0)
	rng := rand.New(rand.NewSource(404))
	for step := 0; step < 4; step++ {
		if step == 1 {
			g.Ents[0].Dead = true
			g.Ents[1].X = 128
		}
		if step == 2 {
			g.Map = NewMap(144, 144)
		}
		if step == 3 {
			g.Map = NewMap(96, 96)
		}
		g.rebuildGrid()
		if step == 1 && slices.Contains(g.grid[g.Map.I(63, 1)], int32(2)) {
			t.Fatal("moved unit left a stale grid entry")
		}
		for i := 0; i < 260; i++ {
			x, y, r := rng.Float64()*230-10, rng.Float64()*224-8, rng.Float64()*24
			if i == 0 {
				x, y, r = 63, 1, 5
			}
			if i == 1 {
				x, y, r = 100, 100, 100
			}
			var want, got []int
			limit := 1 + i%33
			oldRealmNear(g, x, y, r, func(e *Ent) bool { want = append(want, e.ID); return len(want) == limit })
			g.near(x, y, r, func(e *Ent) bool {
				if len(got) == 0 {
					g.near(x, y, r, func(*Ent) bool { return false })
				}
				got = append(got, e.ID)
				return len(got) == limit
			})
			if !slices.Equal(got, want) {
				t.Fatalf("scan %d/%d got %v, want %v", step, i, got, want)
			}
		}
	}
}

func TestRealtimeSightAndUpload(t *testing.T) {
	g := &Game{Map: NewMap(16, 16), P: []*Player{{ID: 0, Team: 1}, {ID: 1, Team: 1}, {ID: 2, Team: 2}}}
	e := &Ent{ID: 3, T: EUnit, Owner: 0, X: 4, Y: 4}
	g.Ents = []*Ent{e}
	g.updateVisibility()
	index := g.Map.I(4, 4)
	if !g.P[1].Visible[index] || g.P[2].Visible[index] {
		t.Fatal("ally vision mismatch")
	}
	r := &Renderer{mapPix: make([]byte, 16*16*4), depth: make([]byte, 16*16)}
	r.depth[index] = 13
	if !r.changedMap(g) || r.mapPix[index*4+1] != 141 {
		t.Fatal("packed fog or coast changed")
	}
	for i := 0; i < 60; i++ {
		if r.changedMap(g) {
			t.Fatal("unchanged map uploaded")
		}
	}
	g.updateVisibility()
	if r.changedMap(g) {
		t.Fatal("identical visibility uploaded")
	}
	g.P[1].Team = 2
	e.X, e.Y = 13, 13
	g.updateVisibility()
	if g.P[1].Visible[index] || g.P[1].Visible[g.Map.I(13, 13)] || !g.P[1].Explored[index] {
		t.Fatal("stale ally vision")
	}
	if !r.changedMap(g) || r.mapPix[index*4+1] != 77 {
		t.Fatal("missed exploration change")
	}
	g.Map.T[index] = TWater
	if !r.changedMap(g) || r.mapPix[index*4] != byte(TWater) {
		t.Fatal("missed terrain edit")
	}
	b := &Ent{T: EBuilding, Owner: 0, ID: 7, X: 1, Y: 1, Size: 3, BK: BTownCenter}
	g.Ents = append(g.Ents, b)
	if !r.changedMap(g) || r.mapPix[g.Map.I(2, 2)*4+2] == 0 {
		t.Fatal("missing building wear")
	}
	b.X = 10
	if !r.changedMap(g) || r.mapPix[g.Map.I(2, 2)*4+2] != 0 {
		t.Fatal("relocated building wear")
	}
	b.Dead = true
	if !r.changedMap(g) || r.mapPix[g.Map.I(11, 2)*4+2] != 0 {
		t.Fatal("empty map retained wear")
	}
	g.Human = 2
	if !r.changedMap(g) || r.mapPix[index*4+1] != 13 {
		t.Fatal("missed spectator switch")
	}
}

func TestRealtimeRasterAndGeometry(t *testing.T) {
	shader, err := ebiten.NewShader([]byte(terrainShaderSrc))
	if err != nil {
		t.Fatal(err)
	}
	shader.Deallocate()
	for _, d := range [][2]int{{256, 240}, {24, 63}, {62, 13}, {260, 267}} {
		w, h := d[0], d[1]
		a, b := newSWRaster(w, h, .004), takeRealmRaster(w, h, .004)
		if a.w != b.w || a.h != b.h || a.eps != b.eps || a.decEps != b.decEps || !bytes.Equal(a.col, b.col) || !bytes.Equal(a.dep, b.dep) || !slices.Equal(a.z, b.z) {
			t.Fatal("raster reuse changed a pixel or depth value")
		}
		for i := range b.col {
			b.col[i] = 7
			b.dep[i] = 100
		}
		for i := range b.z {
			b.z[i] = float32(math.Pi)
		}
		b.decEps = .016
		releaseRealmRaster(b)
	}
	r := &Renderer{}
	count := 0
	build := func() *Mesh { count++; return &Mesh{} }
	k := sprKey{k: 2, nature: realmSite{"korea", groveEast}, id: int32(NTree), zb: 1}
	a := r.modelForSprite(k, build)
	k.zb = 12
	if r.modelForSprite(k, build) != a || count != 1 {
		t.Fatal("recreated geometry across zoom")
	}
	k.nature.zone = groveFrost
	if r.modelForSprite(k, build) == a || count != 2 {
		t.Fatal("wrong habitat after zoom")
	}
	k.anim++
	if r.modelForSprite(k, build) == a || count != 3 {
		t.Fatal("missed animation frame")
	}
}

func BenchmarkRealtimeSearch(b *testing.B) {
	g := realmSparseFixture()
	visit := func(*Ent) bool { return false }
	for _, mode := range []string{"reference", "sparse"} {
		b.Run(mode, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				x, y := float64(i%200), float64(i*17%200)
				if mode == "reference" {
					oldRealmNear(g, x, y, 8, visit)
				} else {
					g.near(x, y, 8, visit)
				}
			}
		})
	}
}
func BenchmarkRealtimeRaster(b *testing.B) {
	for _, mode := range []string{"fresh", "pooled"} {
		b.Run(mode, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if mode == "fresh" {
					_ = newSWRaster(384, 384, .004)
				} else {
					releaseRealmRaster(takeRealmRaster(384, 384, .004))
				}
			}
		})
	}
}
