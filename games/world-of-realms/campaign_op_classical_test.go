package main

import "testing"

func classicalTestMove(o *operation, es []*Ent, at string) {
	p := o.at(at)
	for _, e := range es {
		if e != nil {
			e.X, e.Y = p.X, p.Y
			e.Ord = OIdle
			e.Path = nil
			e.Moving = false
		}
	}
}

func solveClassical(o *operation, id string) {
	g := o.g
	switch o.ci*100 + o.ch {
	case 6302:
		o.v["choice:우루크"] = 2
		o.v["choice:우르"] = 2
	case 6402:
		o.v["choice:crossing"] = 2
	case 6701:
		o.v["choice:armor"] = 1
	case 6702:
		classicalTestMove(o, classicalUnits(o, g.Human, "", 0, nil), classicalZone(o, "refuge", "0.15,0.62", false))
	case 6802:
		at := map[string]string{"ford": "0.78,0.22", "rescue": "0.89,0.13", "return": "0.75,0.33"}[id]
		key := map[string]string{"ford": "ford", "rescue": "up", "return": "down"}[id]
		classicalTestMove(o, classicalUnits(o, g.Human, "", 0, nil), classicalZone(o, key, at, false))
	case 6803:
		classicalTestMove(o, classicalUnits(o, g.Human, "", 0, nil), classicalZone(o, "depot", "0.90,0.72", false))
	case 7003:
		if id == "pass" {
			o.v["choice:route"] = 1
		} else {
			classicalTestMove(o, classicalUnits(o, g.Human, "", 0, nil), classicalZone(o, "winter", "0.60,0.22", false))
		}
	case 7401:
		key := map[string]string{"ransom": "ransom", "hostage": "hostage", "capture": "flag", "return": "base"}[id]
		at := map[string]string{"ransom": "0.70,0.535", "hostage": "0.66,0.69", "capture": "0.55,0.57", "return": classicalPos(g, o.v["harborX"], o.v["harborY"])}[id]
		o.v["choice:cargo"] = 2
		classicalTestMove(o, classicalUnits(o, g.Human, "", 0, classicalShip), classicalZone(o, key, at, true))
	case 7404:
		for _, post := range classicalCorridors(o) {
			for i := -2; i <= 2; i++ {
				if g.Map.Passable(post.X+i, post.Y, false) {
					g.PlaceBuilding(g.Human, BWall, post.X+i, post.Y, true)
				}
			}
		}
	}
	o.update()
}

func TestClassicalAlesiaBlockade(t *testing.T) {
	m := buildMission(74, 3)
	g := NewGame(m.Settings(1))
	o := m.op
	o.update()
	roads := classicalCorridors(o)
	for i, a := range roads {
		if a.X < 2 || a.Y < 2 || !g.Map.In(a.X+2, a.Y+2) {
			t.Fatalf("bad post %d at %v", i, a)
		}
		for dx := -2; dx <= 2; dx++ {
			if !g.CanPlace(g.P[0], BWall, a.X+dx, a.Y) {
				t.Fatalf("unbuildable lane %d at %v, dx %d", i, a, dx)
			}
			if dx != 0 {
				g.PlaceBuilding(0, BWall, a.X+dx, a.Y, true)
			}
		}
		if classicalBlocked(g, a) {
			t.Fatalf("gap ignored %d", i)
		}
		b := g.PlaceBuilding(0, BPalisade, a.X, a.Y, false)
		if classicalBlocked(g, a) {
			t.Fatal("unfinished wall sealed the lane")
		}
		b.Built = true
		if !classicalBlocked(g, a) {
			t.Fatal("complete wall failed to seal lane")
		}
	}
	g.Time = 1
	o.update()
	if !o.done("ring") || o.done("surrender") {
		t.Fatal("blockade was not started")
	}
	g.Time = 47
	o.update()
	if o.v["wave"] != 1 || o.v["grain"] != 194 {
		t.Fatalf("bad food clock or relief %v", o.v)
	}
	a := roads[0]
	b := g.E(int(g.Map.Occ[g.Map.I(a.X, a.Y)]))
	g.removeQuiet(b)
	g.Time = 67
	o.update()
	if o.v["grain"] <= 194 {
		t.Fatal("food not resupplied during breach")
	}
	g.PlaceBuilding(0, BWall, a.X, a.Y, true)
	g.Time = 320
	o.update()
	if !o.done("surrender") || g.byLabel("베르킨게토릭스") == nil || g.P[0].Enemy(1) {
		t.Fatal("must have live allied king after surrender")
	}
}

func TestClassicalAlpineRoutes(t *testing.T) {
	for _, route := range []int{1, 2} {
		m := buildMission(70, 2)
		g := NewGame(m.Settings(1))
		o := m.op
		o.choose(route)
		o.update()
		if route == 1 {
			if !o.done("pass") || g.P[0].Res[0] != 450 || g.P[0].Enemy(1) {
				t.Fatal("tribute or truce incorrect")
			}
			g.removeQuiet(g.byLabel("전상병 수루스"))
		} else {
			classicalTestMove(o, []*Ent{g.byLabel("원정 공병 1")}, classicalZone(o, "cliff", "0.24,0.19", false))
			g.Time = 1
			o.update()
			g.Time = 35
			o.update()
			if o.done("pass") {
				t.Fatal("repair completed prematurely")
			}
			g.Time = 36
			o.update()
			if !o.done("pass") || g.P[0].Res[0] != 850 {
				t.Fatal("engineering route failed")
			}
		}
		camp := classicalZone(o, "winter", "0.60,0.22", false)
		classicalTestMove(o, []*Ent{g.byLabel("한니발")}, camp)
		o.update()
		if o.done("camp") {
			t.Fatal("lone general cannot winter")
		}
		classicalTestMove(o, classicalUnits(o, g.Human, "", 0, classicalTroop)[:8], camp)
		o.update()
		if !o.done("camp") || o.done("surus") != (route == 2) {
			t.Fatalf("wrong winter outcome on route %d", route)
		}
		scnTick(g, m)
		if !g.Over || g.Winner != teamOf(g.P[g.Human]) {
			t.Fatal("failed to win after winter muster")
		}
	}
}

func TestClassicalOperationPaths(t *testing.T) {
	for _, pair := range [][2]int{{63, 2}, {64, 2}, {67, 1}, {67, 2}, {68, 2}, {68, 3}, {70, 3}, {74, 1}, {74, 4}} {
		m := buildMission(pair[0], pair[1]-1)
		g := NewGame(m.Settings(1))
		for i := 0; i < 40 && !g.Over; i++ {
			for j := 0; j < 10; j++ {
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
		if !g.Over || g.Winner != teamOf(g.P[g.Human]) {
			t.Errorf("%v incomplete: %+v %s %+v", pair, m.Obj, g.WinText, m.op.v)
		}
	}
}

// Both sides of a branch need to be safe even when no prior chapter has been
// played. Re-entering the same decision tick must not multiply reinforcements.
func TestClassicalDecisions(t *testing.T) {
	for _, pair := range [][2]int{{62, 1}, {62, 4}, {64, 3}, {64, 4}, {65, 2}, {66, 4}, {67, 3}, {67, 6}, {68, 1}, {68, 4}, {68, 5}, {68, 6}, {69, 4}, {69, 5}, {70, 1}, {70, 4}, {70, 6}, {71, 3}, {71, 4}, {72, 3}, {72, 5}, {73, 3}, {73, 4}, {74, 3}, {74, 6}, {75, 1}, {75, 4}} {
		for _, choice := range []int{1, 2} {
			m := buildMission(pair[0], pair[1]-1)
			settings := m.Settings(1)
			settings.Operations = map[string]float64{"69/4/village": float64(choice - 1), "70/3/surus": float64(choice - 1), "71/3/ferry": float64(choice - 1), "73/3/ally": float64(choice), "75/1/sword": float64(choice)}
			g := NewGame(settings)
			o := m.op
			if o == nil {
				t.Fatalf("%v no operation", pair)
			}
			if pair[0] == 64 || pair[0] == 66 {
				o.complete("o1")
			}
			if pair == [2]int{75, 1} {
				o.complete("cargo")
			}
			for _, tm := range []float64{1, 15, 50, 92, 121, 160, 240, 310, 430, 540, 651} {
				if g.Over {
					break
				}
				g.Time = tm
				o.update()
				if o.question.key != "" {
					o.choose(choice)
					o.update()
				}
				n := len(g.Ents)
				o.update()
				if n != len(g.Ents) {
					t.Fatalf("%v repeated effect at %.0f", pair, tm)
				}
			}
			if pair == [2]int{75, 1} && o.v["carry:sword"] != float64(choice) {
				t.Fatal("sword patron not recorded")
			}
			if pair == [2]int{68, 4} && g.countKind(1, BDock) < 2 {
				t.Error("missing second port")
			}
			if pair == [2]int{70, 4} && (g.byLabel("전상병 수루스") != nil) != (choice == 2) {
				t.Error("Surus carryover does not match")
			}
		}
	}
}
