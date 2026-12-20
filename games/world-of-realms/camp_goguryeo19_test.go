package main

import "testing"

func TestGoguryeo19Chapters(t *testing.T) {
	want := []string{"GK02", "GK03", "GK04", "GK06", "GK08", "GK09", "GK10", "GK11", "GK12"}
	c := campData[86]
	if c.Name != goguryeoCampaign19 || len(c.Ms) != len(want) {
		t.Fatalf("%s: %d chapters", c.Name, len(c.Ms))
	}
	for i, code := range want {
		if c.Ms[i].Code56 != code {
			t.Errorf("chapter %d: %s, want %s", i+1, c.Ms[i].Code56, code)
		}
	}
	if c.Ms[3].Title != "제국의 마지막 원정" || c.Ms[4].Title != "안시성" || c.Ms[8].CivK != "silla" {
		t.Fatal("wrong merged chapters or final perspective")
	}
	if len(goguryeo56().Ms) != 12 || len(pyongyang56().Tokens56) != 1 {
		t.Fatal("legacy or Silla scenarios changed")
	}
}

func tickGoguryeo19(g *Game, m *Mission, seconds float64) {
	g.Time += seconds
	g.rebuildGrid()
	scnTick(g, m)
}

// Check the leg after the cart appears. The general route test skips tokens
// that have not yet entered the battlefield at initial setup.
func deliverGoguryeo19(t *testing.T, g *Game, m *Mission, obj, name string) {
	t.Helper()
	e := g.byLabel(name)
	i := m.objIndex(obj)
	if e == nil || i < 0 || m.Obj[i].Hidden {
		t.Fatalf("%s or %s unavailable", name, obj)
	}
	p := m.target(g, m.scn.Objs[i].Args[0])
	g.Map.Who = g.Human
	g.Map.FindPath(int(e.X), int(e.Y), int(p.X)-8, int(p.Y)-8, int(p.X)+8, int(p.Y)+8, false, false, 80000)
	if !g.Map.LastFound {
		t.Fatalf("%s route blocked", name)
	}
	e.X, e.Y = p.X, p.Y
	tickGoguryeo19(g, m, 1)
}

func TestGoguryeo19LastExpedition(t *testing.T) {
	g, m := mission56(t, "GK06", 1)
	road, envoy := m.objIndex("road"), m.objIndex("envoy")
	tickGoguryeo19(g, m, 400)
	if g.byLabel("협상 사절") != nil || g.byLabel("곡사정의 호송 수레") != nil || !m.Obj[road].Hidden {
		t.Fatal("diplomatic phase started before reconnaissance")
	}
	hero, p := g.byLabel("고구려 수비대장"), m.target(g, "0.37,0.21")
	hero.X, hero.Y = p.X, p.Y
	tickGoguryeo19(g, m, 1)
	if m.Obj[road].Hidden || m.Obj[road].Done || !m.Obj[envoy].Hidden || g.byLabel("협상 사절") == nil || g.byLabel("곡사정의 호송 수레") == nil {
		t.Fatal("missing 614 phase or diplomacy open too early")
	}
	before := g.P[0].Res
	p = m.target(g, "0.35,0.52")
	hero.X, hero.Y = p.X, p.Y
	tickGoguryeo19(g, m, 1)
	if g.P[0].Res[0]-before[0] != 400 || g.P[0].Res[1]-before[1] != 400 {
		t.Fatal("missing recovered supplies")
	}
	for _, e := range g.Ents {
		if !e.Dead && e.Owner == m.facPID("비사성 상륙군") && e.T == EBuilding && e.BK == BSiege {
			g.kill(e, 0)
		}
	}
	tickGoguryeo19(g, m, 1)
	if m.Obj[envoy].Hidden || !g.Allied(0, m.facPID("수 외교 사절단")) || !g.Flags["supplycut:비사성 상륙군"] {
		t.Fatal("the road should be open")
	}
	deliverGoguryeo19(t, g, m, "envoy", "협상 사절")
	if m.Obj[envoy].Done {
		t.Fatal("envoy succeeded without prisoner")
	}
	deliverGoguryeo19(t, g, m, "envoy", "곡사정의 호송 수레")
	if !m.Obj[envoy].Done || !g.Over {
		t.Fatal("joint arrival failed")
	}
}

func TestGoguryeo19Ansi(t *testing.T) {
	for _, first := range []int{0, 1} {
		coords := []string{"0.44,0.20", "0.42,0.79"}
		carts := []string{"부상자 수레 1", "부상자 수레 2"}
		g, m := mission56(t, "GK08", 1)
		hold := m.objIndex("hold")
		tickGoguryeo19(g, m, 400)
		if !m.Obj[hold].Hidden || g.byLabel(carts[0]) != nil || g.byLabel(carts[1]) != nil {
			t.Fatal("siege began before the rescue")
		}
		hero := g.byLabel("안시성주")
		unit := func(e *Ent) bool { return e.T == EUnit }
		for _, side := range []int{first, 1 - first} {
			before := g.count(0, unit)
			p := m.target(g, coords[side])
			hero.X, hero.Y = p.X, p.Y
			tickGoguryeo19(g, m, 1)
			if g.count(0, unit)-before != 9 {
				t.Fatal("missing rescue party or cart", side)
			}
			deliverGoguryeo19(t, g, m, "cart"+itoa(side+1), carts[side])
			if m.Obj[hold].Hidden || m.Obj[hold].Done || g.count(0, unit)-before != 14 {
				t.Fatal("rescue did not reinforce the garrison", side)
			}
		}
		tickGoguryeo19(g, m, 358)
		if !m.Obj[hold].Done || m.Obj[m.objIndex("mound")].Hidden {
			t.Fatal("second convoy reset siege timer")
		}
		pid := m.facPID("당 공성 진지")
		before := g.count(pid, unit)
		m.fireObj(g, "mound")
		if g.count(pid, unit)-before != 18 || !g.Flags["supplycut:당 공성 진지"] {
			t.Fatal("mound counterattack suppressed by early supply cut")
		}
	}
}

func TestGoguryeo19Coast(t *testing.T) {
	g, m := mission56(t, "GK09", 1)
	m.run(g, []ScnAct{Complete("beacon1"), Complete("beacon2")})
	tickGoguryeo19(g, m, 1)
	if m.Obj[m.objIndex("fleet")].Hidden || m.Obj[m.objIndex("hold")].Done {
		t.Fatal("beacon state incorrect")
	}
	for _, e := range g.Ents {
		if !e.Dead && e.Owner == m.facPID("당 해안 습격대") && e.T == EBuilding && e.BK == BDock {
			g.kill(e, 0)
		}
	}
	tickGoguryeo19(g, m, 1)
	if !g.Flags["supplycut:당 해안 습격대"] || !m.Obj[m.objIndex("hold")].Done || g.Over {
		t.Fatal("destroying port should end raids but still require supplies")
	}
}

func TestGoguryeo19Refugees(t *testing.T) {
	m := buildMission(86, 8)
	g := NewGame(m.Settings(1))
	if g.byLabel("평양 피란 수레") != nil || !m.Obj[m.objIndex("safe")].Optional {
		t.Fatal("evacuation should be an optional field encounter")
	}
	hero, p := g.byLabel("김인문"), m.target(g, "0.63,0.25")
	hero.X, hero.Y = p.X, p.Y
	tickGoguryeo19(g, m, 1)
	deliverGoguryeo19(t, g, m, "safe", "평양 피란 수레")
	p = m.target(g, "0.77,0.63")
	if !g.Flags["retired56:평양 피란 수레"] || !g.P[0].Explored[g.Map.I(int(p.X), int(p.Y))] || m.Obj[m.objIndex("contact")].Done {
		t.Fatal("evacuation must reveal the gate without skipping contact")
	}
}

func TestGoguryeo19OptionalReinforcements(t *testing.T) {
	for _, tc := range []struct {
		code, id string
		count    int
	}{
		{"GK02", "strays", 6},
		{"GK04", "ambush", 8},
		{"GK11", "rear", 12},
	} {
		t.Run(tc.code, func(t *testing.T) {
			g, m := mission56(t, tc.code, 1)
			i := m.objIndex(tc.id)
			if i < 0 || !m.Obj[i].Optional {
				t.Fatal("optional mission missing", tc.id)
			}
			switch tc.code {
			case "GK04":
				m.run(g, []ScnAct{Complete("grain1"), Complete("grain2")})
			case "GK11":
				m.run(g, []ScnAct{Complete("first")})
			}
			tickGoguryeo19(g, m, 1)
			if m.Obj[i].Hidden || m.Obj[i].Done {
				t.Fatal("bad trigger", tc.id)
			}
			o := m.scn.Objs[i]
			if o.Kind == "hold56" {
				p := m.target(g, o.Args[0])
				for _, e := range g.spawnGroup(0, aLongSword, 6, int(p.X), int(p.Y)) {
					e.X, e.Y = p.X, p.Y
				}
			} else {
				p := m.target(g, o.Args[1])
				h := g.byLabel(m.scn.Heroes[0].Name)
				h.X, h.Y = p.X, p.Y
			}
			unit := func(e *Ent) bool { return e.T == EUnit && e.IsMilitary() }
			before := g.count(0, unit)
			tickGoguryeo19(g, m, 2)
			m.fireObj(g, tc.id)
			if n := g.count(0, unit) - before; !m.Obj[i].Done || n != tc.count {
				t.Fatalf("reinforcements %d, want %d once", n, tc.count)
			}
		})
	}
}
