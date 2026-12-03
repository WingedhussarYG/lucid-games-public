package main

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"testing"
)

func TestNarrowRiverNavigation54(t *testing.T) {
	// 3 geometries × 3 widths × 3 ship types × 2 directions = 54 actual movement simulations.
	for layout := 0; layout < 3; layout++ {
		for width := 1; width <= 3; width++ {
			for _, id := range []int{13, 539, 545} {
				for reverse := 0; reverse < 2; reverse++ {
					t.Run(fmt.Sprintf("layout%d/width%d/unit%d/direction%d", layout, width, id, reverse), func(t *testing.T) {
						g := wallTestGame(t)
						points := []Pt{{33, 36}, {60, 36}}
						if layout == 1 {
							points = []Pt{{33, 36}, {43, 36}, {43, 56}, {60, 56}}
						}
						if layout == 2 {
							points = []Pt{{33, 36}, {43, 36}, {43, 47}, {53, 47}, {53, 56}, {60, 56}}
						}
						var cells []Pt
						for k := 1; k < len(points); k++ {
							a, b := points[k-1], points[k]
							for x, y := a.X, a.Y; ; {
								cells = append(cells, Pt{x, y})
								if x == b.X && y == b.Y {
									break
								}
								if x < b.X {
									x++
								} else if y < b.Y {
									y++
								}
							}
						}
						for i, p := range cells {
							for dy := 0; dy < width; dy++ {
								for dx := 0; dx < width; dx++ {
									terrain := TWater
									if i%7 < 3 {
										terrain = TShallow
									}
									g.Map.T[g.Map.I(p.X+dx, p.Y+dy)] = terrain
								}
							}
						}
						a, b := points[0], points[len(points)-1]
						if reverse == 1 {
							a, b = b, a
						}
						u := g.SpawnUnit(0, id, float64(a.X)+.5, float64(a.Y)+.5)
						g.CmdMove(u, float64(b.X)+.5, float64(b.Y)+.5)
						for k := 0; k < 3600; k++ {
							g.Update(.05)
							if !g.Map.At(int(u.X), int(u.Y)).Water() {
								t.Fatalf("ship crossed land at %.2f,%.2f", u.X, u.Y)
							}
							if math.Hypot(u.X-float64(b.X)-.5, u.Y-float64(b.Y)-.5) < .8 {
								return
							}
						}
						t.Fatalf("ship stuck at %.2f,%.2f, target %v", u.X, u.Y, b)
					})
				}
			}
		}
	}
}

func TestRiverNavigationBoundaries54(t *testing.T) {
	m := NewMap(12, 12)
	m.T[m.I(4, 4)], m.T[m.I(5, 5)] = TWater, TShallow
	m.FindPath(4, 4, 5, 5, 5, 5, true, false, 1000)
	if m.LastFound {
		t.Fatal("diagonal-only water connection cut across land")
	}
	m.T[m.I(5, 4)] = TShallow
	m.FindPath(4, 4, 5, 5, 5, 5, true, false, 1000)
	if !m.LastFound {
		t.Fatal("connected ford is impassable")
	}
	m.Occ[m.I(5, 4)] = 1
	if m.Passable(5, 4, true) {
		t.Fatal("ship ignored an occupied ford")
	}
	if !m.Passable(5, 5, false) || m.Passable(4, 4, false) || m.Passable(3, 3, true) {
		t.Fatal("land/water separation broken")
	}
	g := &Game{Map: m}
	comp, _ := g.waterComps()
	if comp[m.I(4, 4)] != comp[m.I(5, 5)] || comp[m.I(3, 3)] != 0 {
		t.Fatal("water component disagrees with ford terrain")
	}
	for seed := int64(0); seed < 12; seed++ {
		m := NewMap(96, 96)
		c := &mapCtx{m: m, n: 96, r: rand.New(rand.NewSource(seed))}
		c.river([]fpt{{5, 48}, {48, 48}, {90, 48}}, 1.4, 9, TWater)
		c.applyFords()
		g := &Game{Map: m}
		comp, _ := g.waterComps()
		first, shallow := int32(0), 0
		for i, terrain := range m.T {
			if terrain == TShallow {
				shallow++
			}
			if terrain.Water() {
				if first == 0 {
					first = comp[i]
				}
				if first != comp[i] {
					t.Fatalf("generated river split at seed %d", seed)
				}
			}
		}
		if shallow == 0 {
			t.Fatal("generator did not create regression fixture fords")
		}
	}
}

func bruceGame54(t *testing.T, mi, diff int) (*Game, *Mission) {
	t.Helper()
	ci := 84 // 5.4에 부여한 영구 캠페인 번호
	if campData[ci].Name != bruceCampaignName || ci != 84 || len(campData[ci].Ms) != 9 {
		t.Fatal("campaign ID/count changed")
	}
	m := buildMission(ci, mi)
	return NewGame(m.Settings(diff)), m
}

func TestBruceCampaignState54(t *testing.T) {
	for diff := 0; diff < 4; diff++ {
		for mi := 0; mi < 9; mi++ {
			t.Run(fmt.Sprintf("mission%d/difficulty%d", mi+1, diff), func(t *testing.T) {
				g, m := bruceGame54(t, mi, diff)
				for _, h := range m.scn.Heroes {
					e := g.byLabel(h.Name)
					if e == nil || e.U.ID != campaignHeroID(h.Name) {
						t.Fatalf("dedicated hero missing: %s", h.Name)
					}
				}
				for step := 0; step < 40 && !g.Over; step++ {
					for k := 0; k < 10; k++ {
						g.Update(.05)
					}
					for _, h := range m.scn.Heroes {
						if e := g.byLabel(h.Name); e != nil {
							e.HP = e.St.HP
						}
					}
					autoSolve(g, m)
					g.rebuildGrid()
					g.Time += 20
				}
				if !g.Over || !strings.HasPrefix(g.WinText, "승리") {
					t.Fatalf("objectives cannot complete: %q", g.WinText)
				}
			})
		}
	}
}

func TestBruceExtraction54(t *testing.T) {
	g, m := bruceGame54(t, 0, 1)
	i := m.objIndex("escape")
	p := m.target(g, m.scn.Objs[i].Args[1])
	hero := g.byLabel("로버트 브루스")
	hero.X, hero.Y = p.X, p.Y
	if m.checkObj(g, i) {
		t.Fatal("hero alone completed evacuation")
	}
	g.spawnGroup(0, 74, 7, int(p.X), int(p.Y))
	if !m.checkObj(g, i) {
		t.Fatal("hero plus seven soldiers did not complete eight-unit evacuation")
	}
	hero.X, hero.Y = 20, 100
	if m.checkObj(g, i) {
		t.Fatal("soldiers alone completed evacuation")
	}
}

func TestBruceRoutesAndResume54(t *testing.T) {
	for mi := 0; mi < 9; mi++ {
		g, m := bruceGame54(t, mi, 1)
		hero := g.byLabel(m.scn.Heroes[0].Name)
		for _, o := range m.scn.Objs {
			if o.Kind != "escort" && o.Kind != "extract" {
				continue
			}
			p := m.target(g, arg(o.Args, 1))
			g.Map.Who = g.Human
			g.Map.FindPath(int(hero.X), int(hero.Y), int(p.X)-4, int(p.Y)-4, int(p.X)+4, int(p.Y)+4, false, false, 50000)
			if !g.Map.LastFound {
				t.Errorf("mission %d: unreachable objective %s at %v", mi+1, o.ID, p)
			}
		}
		g.Update(.1)
		autoSolve(g, m)
		g.rebuildGrid()
		g.Update(.1)
		name, err := SaveGameTo(g)
		if err != nil {
			t.Fatal(err)
		}
		loaded, err := LoadGameFrom(name)
		DeleteSave(name)
		if err != nil {
			t.Fatal(err)
		}
		lm := loaded.Script
		if lm == nil || lm.CI != 84 || lm.MI != mi {
			t.Fatal("campaign identity lost on load")
		}
		for i, o := range m.Obj {
			if o.Done != lm.Obj[i].Done || o.Hidden != lm.Obj[i].Hidden || i < len(m.objT) && m.objT[i] != lm.objT[i] {
				t.Fatalf("mission %d objective %d did not resume", mi+1, i)
			}
		}
		for i, n := range m.fired {
			if lm.fired[i] != n {
				t.Fatal("event firing state lost")
			}
		}
		for i, v := range g.Map.T {
			if v != loaded.Map.T[i] || g.Map.Hgt[i] != loaded.Map.Hgt[i] {
				t.Fatal("terrain did not resume")
			}
		}
		// Already-fired joins and grants must not be issued a second time after loading.
		before := len(loaded.Ents)
		res := loaded.P[0].Res
		scnTick(loaded, lm)
		if len(loaded.Ents) != before || res != loaded.P[0].Res {
			t.Fatalf("mission %d replayed reward after load", mi+1)
		}
	}
}

func TestBruceTransferAndHeroLoss54(t *testing.T) {
	g, m := bruceGame54(t, 6, 1)
	pid := m.facPID("베릭 향토병")
	var ids []int
	for _, e := range g.Ents {
		if !e.Dead && e.Owner == pid {
			ids = append(ids, e.ID)
		}
	}
	i := m.objIndex("city")
	p := m.target(g, "베릭 향토병")
	hero := g.byLabel("월터 스튜어트")
	hero.X, hero.Y = p.X, p.Y
	g.Update(.05)
	if !m.Obj[i].Done || len(ids) < 15 {
		t.Fatal("city has no usable initial economy or failed to join")
	}
	for _, id := range ids {
		if e := g.E(id); e != nil && !e.Dead && e.Owner != 0 {
			t.Fatal("city entity not transferred")
		}
	}
	g.kill(hero, 0)
	g.Time = 4
	g.Update(.05)
	if !g.Over || strings.HasPrefix(g.WinText, "승리") {
		t.Fatal("protected hero death did not lose")
	}
}
