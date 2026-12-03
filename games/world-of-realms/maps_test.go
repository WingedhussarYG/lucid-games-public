package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"testing"
)

// TestAllMaps: 모든 지도를 2·4·8인으로 만들어 보고, 물로 갈라지지 않는 지도는 땅길로 이어지는지 본다.
// MAPSHEET=경로 를 주면 4인 지도들을 한 장의 그림으로 저장한다.
func TestAllMaps(t *testing.T) {
	civs := []string{"england", "francia", "ulus", "nihon", "mexica", "eranshahr", "haedong", "norse"}
	var sheet *image.RGBA
	cols, cell := 10, 160
	if p := os.Getenv("MAPSHEET"); p != "" {
		rows := (len(mapDefs) + cols - 1) / cols
		sheet = image.NewRGBA(image.Rect(0, 0, cols*cell, rows*cell))
		defer func() {
			f, _ := os.Create(p)
			png.Encode(f, sheet)
			f.Close()
		}()
	}
	for di, d := range mapDefs {
		for _, np := range []int{2, 4, 8} {
			size := map[int]int{2: 96, 4: 144, 8: 200}[np]
			s := Settings{Mode: "random", MapType: d.Key, MapSize: size, Difficulty: 1, Seed: int64(11 + di)}
			for i := 0; i < np; i++ {
				s.Players = append(s.Players, PlayerSetup{CivKey: civs[i], Team: 1 + i%2, Color: i})
			}
			g := NewGame(s)
			def := mapDefOf(g.Map.Kind)
			var tcs []*Ent
			for _, e := range g.Ents {
				if e.T == EBuilding && e.BK == BTownCenter {
					tcs = append(tcs, e)
				}
			}
			if !def.Nomad && len(tcs) != np {
				t.Errorf("%s %d인: 중심 회당 %d개", d.Key, np, len(tcs))
			}
			nshallow := 0
			for _, tt := range g.Map.T {
				if tt == TShallow {
					nshallow++
				}
			}
			if !def.Naval && !def.NoLink && !def.Nomad {
				reach := landReach(g, int(tcs[0].X)+2, int(tcs[0].Y)+5)
				for _, tc := range tcs[1:] {
					ok := false
					for dy := -2; dy <= 5 && !ok; dy++ {
						for dx := -2; dx <= 5 && !ok; dx++ {
							x, y := int(tc.X)+dx, int(tc.Y)+dy
							if g.Map.In(x, y) && reach[g.Map.I(x, y)] {
								ok = true
							}
						}
					}
					if !ok {
						t.Errorf("%s %d인: 시작 위치가 땅으로 이어지지 않음 (%v)", d.Key, np, tc.Owner)
					}
				}
			}
			for i := 0; i < 20*20; i++ {
				g.Update(0.05)
			}
			if np == 4 && sheet != nil {
				drawMapCell(sheet, g, (di%cols)*cell, (di/cols)*cell, cell)
			}
			if np == 4 {
				t.Logf("%-16s %-14s ents=%d shallow=%d", d.Key, d.Name, len(g.Ents), nshallow)
			}
		}
	}
}

func landReach(g *Game, sx, sy int) []bool {
	m := g.Map
	seen := make([]bool, m.W*m.H)
	x, y, _ := m.FreeNear(sx, sy, false)
	q := []int{m.I(x, y)}
	seen[q[0]] = true
	for len(q) > 0 {
		i := q[0]
		q = q[1:]
		cx, cy := i%m.W, i/m.W
		for _, d := range dirs8[:4] {
			nx, ny := cx+d[0], cy+d[1]
			if !m.In(nx, ny) {
				continue
			}
			j := m.I(nx, ny)
			if seen[j] {
				continue
			}
			// 나무는 베면 지나가므로 숲도 길로 친다(건물·광산만 막힘)
			t := m.T[j]
			if t == TWater {
				continue
			}
			if id := m.Occ[j]; id != 0 {
				if e := g.byID[int(id)]; e != nil && e.T == EBuilding {
					continue
				}
			}
			seen[j] = true
			q = append(q, j)
		}
	}
	return seen
}

func drawMapCell(img *image.RGBA, g *Game, ox, oy, cell int) {
	m := g.Map
	for py := 0; py < cell-4; py++ {
		for px := 0; px < cell-4; px++ {
			x, y := px*m.W/(cell-4), py*m.H/(cell-4)
			c := terrainMini[m.T[m.I(x, y)]]
			col := color.RGBA{uint8(c.R * 255), uint8(c.G * 255), uint8(c.B * 255), 255}
			if id := m.Occ[m.I(x, y)]; id != 0 {
				if e := g.byID[int(id)]; e != nil {
					switch {
					case e.T == EBuilding:
						col = color.RGBA{255, 40, 40, 255}
					case e.NK == NGold:
						col = color.RGBA{250, 210, 40, 255}
					case e.NK == NStone:
						col = color.RGBA{170, 170, 170, 255}
					case e.NK == NTree:
						col = color.RGBA{20, 70, 20, 255}
					}
				}
			}
			img.Set(ox+px, oy+py, col)
		}
	}
}

// 실제 지형: 고정·무작위 시작 위치 모두 땅 위에 서로 떨어져 있어야 한다.
func TestRealMapStartModes(t *testing.T) {
	for _, d := range realMaps() {
		for _, rnd := range []bool{false, true} {
			s := Settings{Mode: "random", MapType: d.Key, MapSize: 144, PopLimit: 200, RandStart: rnd, Seed: 7,
				Players: []PlayerSetup{{CivKey: "england", Human: true, Team: 1}, {CivKey: "francia", Team: 2, Color: 1}, {CivKey: "haedong", Team: 1, Color: 2}, {CivKey: "osman", Team: 2, Color: 3}}}
			g := NewGame(s)
			var tcs []*Ent
			for pid := range g.P {
				tc := g.townCenter(pid)
				if tc == nil {
					t.Fatalf("%s rnd=%v: %d번 중심 회당 없음", d.Key, rnd, pid)
				}
				tcs = append(tcs, tc)
			}
			for i := range tcs {
				for j := i + 1; j < len(tcs); j++ {
					if dd := math.Hypot(tcs[i].X-tcs[j].X, tcs[i].Y-tcs[j].Y); dd < ternF(rnd, 14, 11) {
						t.Errorf("%s rnd=%v: 시작 위치가 너무 가깝다 %.1f", d.Key, rnd, dd)
					}
				}
			}
		}
	}
}

// 무작위 시작 위치: 게임마다 자리가 바뀌고, 팀전이면 같은 팀이 서로 가까이 모인다.
func TestRandomStartsVary(t *testing.T) {
	for _, mk := range []string{"aruen_plain", "karmin_plain", "britain", "serban_shelf"} {
		seen := map[[2]int]bool{}
		for seed := int64(1); seed <= 6; seed++ {
			s := Settings{Mode: "random", MapType: mk, MapSize: 144, PopLimit: 200, RandStart: true, Seed: seed,
				Players: []PlayerSetup{{CivKey: "england", Human: true, Team: 1}, {CivKey: "francia", Team: 2, Color: 1}, {CivKey: "haedong", Team: 1, Color: 2}, {CivKey: "osman", Team: 2, Color: 3}}}
			g := NewGame(s)
			tc := func(pid int) *Ent { return g.townCenter(pid) }
			h := tc(0)
			seen[[2]int{int(h.X) / 8, int(h.Y) / 8}] = true
			if mk == "aruen_plain" || mk == "karmin_plain" {
				mate := math.Hypot(tc(0).X-tc(2).X, tc(0).Y-tc(2).Y)
				foe := math.Min(math.Hypot(tc(0).X-tc(1).X, tc(0).Y-tc(1).Y), math.Hypot(tc(0).X-tc(3).X, tc(0).Y-tc(3).Y))
				if mate >= foe {
					t.Errorf("%s seed %d: 팀원(%.0f)이 적(%.0f)보다 멀다", mk, seed, mate, foe)
				}
			}
		}
		if len(seen) < 4 {
			t.Errorf("%s: 무작위 시작 위치가 거의 바뀌지 않는다(%d곳)", mk, len(seen))
		}
	}
}
