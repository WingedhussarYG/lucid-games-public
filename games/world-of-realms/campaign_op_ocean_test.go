package main

import (
	"fmt"
	"strings"
	"testing"
)

func oceanMove(o *operation, label, at string) {
	if e := o.g.byLabel(label); e != nil {
		p := o.at(at)
		e.X, e.Y = p.X, p.Y
		e.Ord = OIdle
		e.Path = nil
	}
}
func oceanAnswer(o *operation, answer int) {
	o.update()
	if o.question.key != "" {
		o.choose(answer)
		o.update()
	}
}
func solveOcean(o *operation, id string) {
	g := o.g
	switch o.ci*100 + o.ch {
	case 4902:
		oceanMove(o, "타리크 이븐 지야드", oceanPoint(o, "landing", "0.44,0.72", false))
	case 5004:
		oceanMove(o, "나나 트리반", "대장장이 마을")
	case 5402:
		oceanAnswer(o, 1)
	case 5801:
		o.update()
		oceanMove(o, "포로 만키", "마푸체 마을")
	case 5802:
		o.update()
		if !o.done("o3") {
			return
		}
		if o.v["deployed"] == 0 {
			at := oceanPoint(o, "supply", "0.36,0.52", false)
			if o.count(at, 7) < 4 {
				for i := 0; i < 5; i++ {
					o.unit("pike", at, "")
				}
			}
		} else {
			at := oceanPoint(o, "trap", "0.48,0.5", false)
			if o.count(at, 9) < 2 {
				for i := 0; i < 3; i++ {
					o.unit("pike", at, "")
				}
			}
			for i := 0; i < int(o.v["riders"]); i++ {
				if e := g.E(int(o.v["sortie"+itoa(i)])); e != nil {
					e.X, e.Y = o.at(at).X, o.at(at).Y
				}
			}
		}
	case 5805:
		if o.past("detour") > 0 && o.v["pass"] == 0 {
			oceanMove(o, "카우폴리칸의 전령", oceanPoint(o, "pass", "0.3,0.61", false))
		} else {
			oceanMove(o, "카우폴리칸의 전령", "S")
		}
	case 5905:
		oceanAnswer(o, 1)
		for i := 1; i <= 3; i++ {
			if e := g.E(int(o.v["cart"+itoa(i)])); e != nil {
				q := o.at("산속 은신처")
				e.X, e.Y = q.X, q.Y
			}
		}
	case 6104:
		if id == "boats" {
			for _, e := range g.Ents {
				if !e.Dead && e.Owner == g.Human && e.IsShip() && e.U.Int == "troop_ferry" {
					for _, u := range g.Ents {
						if u.Owner == g.Human && !u.Dead && u.IsVillager() && u.In == 0 && g.canGarrison(u, e) {
							g.enter(u, e)
						}
					}
				}
			}
		} else {
			if o.v["cloth"] < 1 {
				oceanAnswer(o, 1)
			} else {
				oceanAnswer(o, 2)
			}
		}
	}
	o.update()
}

func oceanGame(t *testing.T, ci, ch int, past map[string]float64) *operation {
	t.Helper()
	m := buildMission(ci, ch-1)
	s := m.Settings(1)
	s.Operations = past
	g := NewGame(s)
	if m.op == nil || m.op.ch != ch || g.S.Campaign != m {
		t.Fatalf("missing operator %d.%d", ci, ch)
	}
	return m.op
}
func TestOceanRoutes(t *testing.T) {
	o := oceanGame(t, 49, 4, nil)
	g := o.g
	o.complete("o1")
	o.complete("o2")
	before := g.countKind(o.m.facPID("코르도바"), BCastle)
	if before == 0 {
		t.Fatal("missing Cordoba castle")
	}
	fig := oceanPoint(o, "fig", "0.535,0.495", false)
	for i := 0; i < 2; i++ {
		o.unit("pike", fig, "잠입 "+itoa(i))
	}
	o.update()
	g.Time += 11
	o.update()
	if o.v["inside"] == 0 {
		t.Fatal("could not unlock Cordoba postern")
	}
	o.update()
	for _, p := range o.points {
		if p.key == "latch" {
			for i := 0; i < 2; i++ {
				oceanMove(o, "잠입 "+itoa(i), oceanCoord(o, p.pos))
			}
		}
	}
	o.update()
	g.Time += 7
	o.update()
	if !o.done("o3") || o.v["carry:cordoba"] != 1 || before != g.countKind(o.m.facPID("코르도바"), BCastle) {
		t.Fatal("castle-preservation route not achieved")
	}
	o = oceanGame(t, 49, 5, map[string]float64{"49/4/cordoba": 1})
	o.complete("o1")
	oceanAnswer(o, 1)
	at := oceanPoint(o, "parley", "0.52,0.385", false)
	oceanMove(o, "코르도바 협상관", at)
	for i := 0; i < 3; i++ {
		o.unit("pike", at, "")
	}
	o.update()
	o.g.Time += 13
	o.update()
	if !o.done("o2") || !o.g.Allied(o.g.Human, o.m.facPID("톨레도")) {
		t.Fatal("negotiation blocked")
	}
}
func TestOceanTrade(t *testing.T) {
	for _, peace := range []bool{false, true} {
		o := oceanGame(t, 61, 4, nil)
		g := o.g
		o.complete("o1")
		g.P[0].Res[2] = 9000
		o.update()
		if o.done("o2") {
			t.Fatal("mining counted as trade")
		}
		if peace {
			p := o.at("home")
			for i := 0; i < 6; i++ {
				g.PlaceBuilding(0, BPalisade, int(p.X)-7+i, int(p.Y)+10, true)
			}
			if !oceanFence(o) {
				t.Fatal("connected fence not recognized")
			}
		}
		for _, item := range []int{1, 2, 1} {
			oceanAnswer(o, item)
			g.Time += 31
		}
		if !o.done("o2") || o.v["cloth"] != 2 || o.v["milk"] != 1 {
			t.Fatal("trade quantity")
		}
		if g.P[0].Enemy(o.m.facPID("스크렐링 교역지")) == peace {
			t.Fatal("incorrect stance")
		}
		if !peace {
			if o.done("boats") {
				t.Fatal("empty boats credited")
			}
			solveOcean(o, "boats")
		}
		if !o.done("boats") {
			t.Fatal("ferry or truce incomplete")
		}
	}
}
func TestOceanLautaro(t *testing.T) {
	o := oceanGame(t, 58, 3, nil)
	if o.question.key == "" {
		t.Fatal("missing horn")
	}
	oceanAnswer(o, 1)
	o.g.Time = 20
	a := o.unit("pike", oceanPoint(o, "aid", "0.82,0.53", false), "부상 전사")
	a.HP = a.St.HP / 3
	o.update()
	if o.v["ready"] != 35 || a.HP != a.St.HP {
		t.Fatal("casualty evacuation did not advance relief")
	}
	o.g.Time = 34
	o.update()
	if o.question.key != "" {
		t.Fatal("premature rotation")
	}
	o.g.Time = 35
	oceanAnswer(o, 1)
	if o.v["waves"] != 2 {
		t.Fatal("manual rotation lost")
	}
	o.g.Time = 400
	o.update()
	if o.v["waves"] != 2 {
		t.Fatal("automatic reinforcement returned")
	}
}
func TestOceanAllChapters(t *testing.T) {
	for ci := 49; ci <= 61; ci++ {
		for mi := range campData[ci].Ms {
			t.Run(fmt.Sprintf("%d-%d", ci, mi+1), func(t *testing.T) {
				o := oceanGame(t, ci, mi+1, nil)
				m, g := o.m, o.g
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
					t.Errorf("%s %s %s %#v", m.Title, g.WinText, o.question.key, o.v)
				}
			})
		}
	}
}
func TestOceanPaths(t *testing.T) {
	for _, r := range []struct {
		k     int
		water bool
		args  []string
	}{
		{4904, false, []string{"0.535,0.495"}},
		{4905, false, []string{"0.52,0.385"}},
		{5002, false, []string{"0.57,0.18", "메마 왕국"}},
		{5004, false, []string{"0.32,0.40", "0.48,0.48", "대장장이 마을"}},
		{5101, true, []string{"0.49,0.73"}}, {5102, true, []string{"0.68,0.5"}},
		{5104, true, []string{"0.095,0.37", "0.13,0.51", "0.26,0.50"}}, {5105, true, []string{"0.085,0.25"}},
		{5203, false, []string{"0.38,0.24", "0.1,0.36"}},
		{5302, false, []string{"0.17,0.31", "0.29,0.24", "0.34,0.315"}},
		{5304, false, []string{"황후의 진영"}}, {5305, false, []string{"0.22,0.45"}},
		{5404, false, []string{"히스위츠"}},
		{5505, false, []string{"0.44,0.36"}}, {5506, false, []string{"0.44,0.34", "0.44,0.18"}},
		{5601, false, []string{"0.36,0.59"}}, {5605, false, []string{"0.30,0.5"}},
		{5704, true, []string{"0.58,0.27"}}, {5704, false, []string{"0.57,0.42"}},
		{5801, false, []string{"마푸체 마을", "요새 기마 훈련장", "0.39,0.73"}},
		{5802, false, []string{"0.36,0.52", "0.25,0.49", "0.48,0.5"}},
		{5803, false, []string{"0.82,0.53"}}, {5804, false, []string{"0.65,0.48"}},
		{5805, false, []string{"0.47,0.76", "0.3,0.61", "S"}},
		{5905, false, []string{"산속 은신처"}},
		{6102, true, []string{"0.56,0.3", "0.75,0.55"}},
	} {
		o := oceanGame(t, r.k/100, r.k%100, nil)
		m := o.g.Map
		m.Who = 0
		var e *Ent
		for _, u := range o.g.Ents {
			if u.Owner == 0 && !u.Dead && u.T == EUnit && u.IsShip() == r.water {
				e = u
				break
			}
		}
		if e == nil {
			t.Fatalf("%d no matching unit", r.k)
		}
		for _, at := range r.args {
			dst := o.at(oceanPoint(o, "test"+at, at, r.water))
			x, y := int(dst.X), int(dst.Y)
			path := m.FindPath(int(e.X), int(e.Y), x-2, y-2, x+2, y+2, r.water, false, m.W*m.H*4)
			if !m.LastFound {
				t.Errorf("%d %s %.0f %.0f destination %d %d len %d", r.k, at, e.X, e.Y, x, y, len(path))
			}
		}
	}
}
