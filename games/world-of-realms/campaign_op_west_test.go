package main

import (
	"strings"
	"testing"
)

func westTestMove(o *operation, name, at string) {
	if e := o.g.byLabel(name); e != nil {
		p := o.at(at)
		e.X, e.Y, e.Ord, e.Path = p.X, p.Y, OIdle, nil
	}
}
func westTestHold(o *operation, at string, n int) {
	p := o.at(at)
	if westTroops(o, at, 6) < n {
		o.g.spawnGroup(0, 74, n, int(p.X), int(p.Y))
	}
}
func westTestDestroy(o *operation, fac string, k BKind) {
	for {
		e := westBuilding(o, fac, k)
		if e == nil {
			break
		}
		o.g.kill(e, 0)
	}
}
func westTestStep(o *operation, dt float64) {
	g := o.g
	g.Time += dt
	g.rebuildGrid()
	o.m.Tick(g, dt)
}

// Feed orders and physical locations to the normal scenario logic. Never set
// the operation result or objective completion flags from the solver.
func solveWest(o *operation, id string) {
	switch o.ci*100 + o.ch {
	case 5:
		westTestMove(o, "윌리엄 월리스", westSite(o, "exit0", "0.10,0.10"))
	case 102:
		if id == "route" {
			westTestDestroy(o, "생루 요새", BCastle)
		}
		if id == "bread" {
			westTestMove(o, "오를레앙 밀가루 수레", "오를레앙 중심 회당")
		}
	case 303:
		westTestHold(o, westSite(o, "tribute", "0.34,0.29"), 3)
		o.choose(1)
	case 304:
		hill := westSite(o, "hill", "0.74,0.30")
		westTestHold(o, hill, 8)
		for i := 0; i < 1444 && !o.done("o2") && !o.g.Over; i++ {
			o.choose(1)
			westTestStep(o, .5)
		}
	case 305:
		if id == "o1" {
			at := westSite(o, "envoy", "0.69,0.17")
			westTestHold(o, at, 6)
			westTestMove(o, "아틸라", at)
			o.choose(1)
			if o.v["course"] == 2 {
				westTestDestroy(o, "아퀼레이아", BCastle)
				westTestDestroy(o, "아퀼레이아", BTownCenter)
			}
		} else {
			at := westSite(o, "po", "0.48,0.17")
			westTestMove(o, "아틸라", at)
			westTestMove(o, "풀려난 포로 1", at)
			westTestHold(o, at, 8)
		}
	case 401:
		westTestHold(o, westSite(o, "leon", "0.18,0.21"), 4)
		westTestHold(o, westSite(o, "river", "0.36,0.12"), 4)
		for i := 0; i < 300 && !o.done("o2") && !o.g.Over; i++ {
			westTestStep(o, .5)
		}
	case 502:
		if o.question.key == "ransom" {
			o.choose(1)
		} else {
			o.choose(2)
		}
		westTestMove(o, "알라리크", westSite(o, "pass0", "0.12,0.06"))
	case 605:
		o.choose(1)
		westTestMove(o, "밀라노 빵 수레", westSite(o, "people", "0.26,0.23"))
		if o.v["plan"] == 2 {
			westTestHold(o, westSite(o, "road1", "0.16,0.17"), 5)
			westTestHold(o, westSite(o, "road2", "0.32,0.20"), 5)
			westTestHold(o, "암브로시아 공화국", 8)
		}
		if id == "o3" {
			westTestMove(o, "프란체스코 스포르차", "암브로시아 공화국")
		}
	case 704:
		if e := o.g.byLabel("술탄 막사"); e != nil {
			o.g.kill(e, 0)
		}
	case 805:
		if o.v["pass"] == 0 {
			westTestMove(o, "이바일로의 기수", westSite(o, "north", "0.37,0.22"))
		} else {
			westTestMove(o, "이바일로의 기수", "노가이의 진영")
		}
		if o.v["main"] == 0 {
			westTestMove(o, "이바일로", westSite(o, "south", "0.48,0.39"))
		} else {
			westTestMove(o, "이바일로", "노가이의 진영")
		}
	}
}
func westTestStart(t *testing.T, ci, ch int) *operation {
	t.Helper()
	m := buildMission(ci, ch-1)
	g := NewGame(m.Settings(1))
	if m.op == nil || g.Over {
		t.Fatalf("operation unavailable %d.%d", ci, ch)
	}
	return m.op
}
func TestWestEventMissions(t *testing.T) {
	for _, k := range []int{5, 102, 206, 303, 304, 305, 401, 502, 605, 704, 805} {
		o := westTestStart(t, k/100, k%100)
		g := o.g
		for step := 0; step < 40 && !g.Over; step++ {
			for i := 0; i < 10; i++ {
				g.Update(.05)
			}
			for _, h := range o.m.scn.Heroes {
				if u := g.byLabel(h.Name); u != nil {
					u.HP = u.St.HP
				}
			}
			autoSolve(g, o.m)
			g.rebuildGrid()
			g.Time += 20
		}
		if !g.Over || !strings.HasPrefix(g.WinText, "승리") {
			t.Errorf("%s %s %#v %+v", o.m.Title, g.WinText, o.v, o.m.Obj)
		}
	}
}
func TestWestOrleansRoutes(t *testing.T) {
	for _, fort := range []string{"생루 요새", "투렐 요새"} {
		o := westTestStart(t, 1, 2)
		westTestMove(o, "잔 다르크", "오를레앙")
		westTestStep(o, 1)
		westTestDestroy(o, fort, BCastle)
		westTestStep(o, 1)
		westTestStep(o, 1)
		if !o.done("route") || o.g.Over || o.done("bread") || o.g.byLabel("오를레앙 밀가루 수레") == nil {
			t.Fatalf("%s not opened or already won: %#v %+v", fort, o.v, o.m.Obj)
		}
		if (fort == "생루 요새") != (o.v["east"] == 1) {
			t.Fatal("routes confused")
		}
		o.g.kill(o.g.byLabel("오를레앙 밀가루 수레"), -1)
		westTestStep(o, 1)
		westTestStep(o, 44)
		if o.g.byLabel("오를레앙 밀가루 수레") != nil {
			t.Fatal("cart reappeared early")
		}
		westTestStep(o, 1)
		westTestMove(o, "오를레앙 밀가루 수레", "오를레앙 중심 회당")
		westTestStep(o, 1)
		if !o.done("bread") || !strings.HasPrefix(o.g.WinText, "승리") {
			t.Fatalf("delivery failed %s %+v", o.g.WinText, o.m.Obj)
		}
	}
	o := westTestStart(t, 1, 2)
	westTestMove(o, "잔 다르크", "오를레앙")
	westTestStep(o, 1)
	westTestStep(o, 1)
	westTestStep(o, 1500)
	if !o.g.Over || o.done("bread") || !strings.Contains(o.g.WinText, "밀가루") {
		t.Fatalf("starvation failed: %s", o.g.WinText)
	}
}
func TestWestMilanAlternatives(t *testing.T) {
	for _, mode := range []int{1, 2} {
		o := westTestStart(t, 6, 5)
		o.choose(mode)
		westTestStep(o, 1)
		if mode == 1 {
			westTestMove(o, "밀라노 빵 수레", westSite(o, "people", "0.26,0.23"))
			westTestStep(o, 1)
		} else {
			westTestHold(o, westSite(o, "road1", "0.16,0.17"), 5)
			westTestStep(o, 1)
			westTestStep(o, 65)
			if o.done("o1") {
				t.Fatal("single post opened gates")
			}
			westTestHold(o, westSite(o, "road2", "0.32,0.20"), 5)
			westTestStep(o, 1)
			westTestStep(o, 61)
		}
		if !o.done("o1") {
			t.Fatalf("milan %d failed %+v", mode, o.v)
		}
		westTestMove(o, "프란체스코 스포르차", "암브로시아 공화국")
		westTestStep(o, 1)
		if mode == 2 {
			if o.g.Over {
				t.Fatal("blockade skipped public order")
			}
			westTestHold(o, "암브로시아 공화국", 8)
			westTestStep(o, 1)
			westTestStep(o, 46)
		}
		if !strings.HasPrefix(o.g.WinText, "승리") {
			t.Fatalf("milan %d %s %+v", mode, o.g.WinText, o.v)
		}
	}
}
func TestWestAquileiaConditions(t *testing.T) {
	for _, mode := range []int{1, 2} {
		o := westTestStart(t, 3, 5)
		westTestStep(o, 91)
		if o.question.key != "terms" {
			t.Fatalf("no embassy %v", o.v)
		}
		o.choose(mode)
		if mode == 1 {
			a := westSite(o, "envoy", "0.69,0.17")
			westTestMove(o, "아틸라", a)
			westTestHold(o, a, 5)
			westTestStep(o, 1)
			westTestStep(o, 16)
		} else {
			westTestDestroy(o, "아퀼레이아", BCastle)
			westTestDestroy(o, "아퀼레이아", BTownCenter)
			westTestStep(o, 1)
		}
		a := westSite(o, "po", "0.48,0.17")
		westTestMove(o, "아틸라", a)
		westTestHold(o, a, 8)
		westTestStep(o, 1)
		if mode == 1 {
			if o.g.Over {
				t.Fatal("prisoner missing but game over")
			}
			westTestMove(o, "풀려난 포로 1", a)
			westTestStep(o, 1)
		}
		if !strings.HasPrefix(o.g.WinText, "승리") {
			t.Fatalf("aquileia %d %s %+v", mode, o.g.WinText, o.v)
		}
	}
}

func TestWestPaths(t *testing.T) {
	for _, row := range []struct {
		k      int
		places []string
	}{
		{5, []string{"0.10,0.10", "0.85,0.23", "0.59,0.22"}},
		{102, []string{"0.78,0.40", "0.56,0.61", "0.42,0.38"}},
		{103, []string{"0.56,0.32"}},
		{206, []string{"0.72,0.62"}},
		{303, []string{"0.34,0.29"}},
		{304, []string{"0.94,0.23", "0.74,0.30"}},
		{305, []string{"0.69,0.17", "0.48,0.17"}},
		{401, []string{"0.18,0.21", "0.36,0.12"}},
		{501, []string{"0.23,0.33"}},
		{502, []string{"0.18,0.25", "0.12,0.06", "0.32,0.13"}},
		{605, []string{"0.26,0.23", "0.16,0.17", "0.32,0.20"}},
		{801, []string{"0.20,0.28"}},
		{805, []string{"0.37,0.22", "0.48,0.39"}},
		{901, []string{"0.40,0.44"}},
	} {
		o := westTestStart(t, row.k/100, row.k%100)
		m := o.g.Map
		m.Who = 0
		e := o.g.byLabel(o.m.scn.Heroes[0].Name)
		for _, pos := range row.places {
			p := o.at(westSite(o, "t"+pos, pos))
			x, y := int(p.X), int(p.Y)
			path := m.FindPath(int(e.X), int(e.Y), x, y, x, y, false, false, m.W*m.H*4)
			if !m.LastFound {
				t.Errorf("route %d %v: from %.1f,%.1f to %d,%d stopped %v", row.k, pos, e.X, e.Y, x, y, path[max(len(path)-1, 0):])
			}
		}
	}
}

func TestWestBridgeOptions(t *testing.T) {
	o := westTestStart(t, 1, 1)
	westTestMove(o, "잔 다르크", "시농 성")
	westTestStep(o, 1)
	if !strings.HasPrefix(o.g.WinText, "승리") || o.done("o1") {
		t.Fatal("night route not independent")
	}
	o = westTestStart(t, 1, 2)
	a := westSite(o, "beacon", "0.42,0.38")
	westTestHold(o, a, 3)
	westTestStep(o, 1)
	westTestStep(o, 11)
	if !o.done("fire") {
		t.Fatal("beacon")
	}
	westTestStep(o, 520)
	warned := false
	for _, s := range o.lines {
		warned = warned || strings.Contains(s, "북서쪽")
	}
	if !warned {
		t.Fatal("early raid warning missing")
	}
	o = westTestStart(t, 1, 3)
	westTestDestroy(o, "보장시", BCastle)
	westTestStep(o, 1)
	if !o.m.Obj[o.m.objIndex("o3")].Hidden {
		t.Fatal("Talbot before Jargeau")
	}
	westTestDestroy(o, "자르조", BCastle)
	westTestStep(o, 1)
	westTestStep(o, 1)
	if o.m.Obj[o.m.objIndex("o3")].Hidden || o.g.byLabel("파테의 수사슴") == nil {
		t.Fatal("stag missing")
	}
}
func TestWestTributeAndOutposts(t *testing.T) {
	o := westTestStart(t, 3, 3)
	o.g.P[0].Res[2] = 50000
	o.g.kill(o.g.byLabel("아르네기스클루스"), 0)
	westTestStep(o, 4) // kill objectives are armed after the first three seconds
	a := westSite(o, "tribute", "0.34,0.29")
	westTestHold(o, a, 3)
	westTestStep(o, 1)
	if o.g.Over || o.done("o2") {
		t.Fatal("gold substituted for caravan tribute")
	}
	if o.question.key != "tribute0" {
		t.Fatalf("missing caravan %v", o.v)
	}
	o.choose(2)
	westTestStep(o, 1)
	westTestStep(o, 200)
	if o.v["paid"] != 0 || o.v["raided"] != 1 || o.question.key != "" {
		t.Fatal("caravan survived raid")
	}
	o = westTestStart(t, 7, 4)
	if o.g.byLabel("추격대 마구간") == nil || o.g.byLabel("술탄 막사") == nil {
		t.Fatal("no choice between buildings")
	}
	o.g.kill(o.g.byLabel("추격대 마구간"), 0)
	westTestStep(o, 1)
	if !o.done("o1") || o.v["riders"] != 76 {
		t.Fatal("stable alone should delay pursuit")
	}
}
func TestWestCarry(t *testing.T) {
	o := westTestStart(t, 0, 2)
	westTestDestroy(o, "잉글랜드 보급소", BTower)
	westTestStep(o, 1)
	westTestStep(o, 1)
	if o.v["carry:selkirk"] == 0 {
		t.Fatal("no loot")
	}
	m := buildMission(0, 2)
	s := m.Settings(1)
	s.Operations = map[string]float64{"0/2/selkirk": o.v["carry:selkirk"]}
	g := NewGame(s)
	if m.op.question.key != "loot" {
		t.Fatal("no supplies menu")
	}
	wood := g.P[0].Res[1]
	m.op.choose(2)
	westTestStep(m.op, 1)
	westTestStep(m.op, 1)
	if g.P[0].Res[1] != wood+300 {
		t.Fatal("wrong or duplicated resource transfer")
	}
}
