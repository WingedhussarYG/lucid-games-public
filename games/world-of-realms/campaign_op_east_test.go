package main

import (
	"strings"
	"testing"
)

// Drive the operation using legal inputs and actual entities. The caller
// fast-forwards between moves, so no objective flags are set here.
func solveEast(o *operation, id string) {
	g := o.g
	move := func(name, at string) { eastMove(g, g.byLabel(name), o.at(at)) }
	crew := func(n int, at string) {
		p := o.at(at)
		if need := n - o.count(at, 7); need > 0 {
			g.spawnGroup(g.Human, 93, need, int(p.X), int(p.Y))
		}
	}
	answer := func(choice int) {
		if o.question.key != "" {
			o.choose(choice)
		}
	}
	switch o.ci*100 + o.ch {
	case 3001, 3103, 4103:
		answer(1)
	case 3901:
		switch id {
		case "o1":
			crew(12, "샤믈루 부족")
		case "o2":
			crew(8, eastLand(o, "lost", "0.40,0.57"))
			move("우스타질루 척후", "우스타질루 부족")
		case "o3":
			crew(12, "루믈루 부족")
		}
	case 4001:
		move("유비", "home")
		move("장비", eastLand(o, "village", "0.81,0.29"))
		move("관우", eastLand(o, "village", "0.81,0.29"))
	case 4003:
		answer(1)
		move("유비", eastLand(o, "dock", "0.47,0.51"))
		move("조운", eastLand(o, "ford", "0.64,0.45"))
	case 4004:
		if id == "chase" {
			crew(8, eastLand(o, "chase", "0.34,0.32"))
			break
		}
		a, b := eastPorts(o, "home", "조조의 육군 진지")
		for _, e := range g.Ents {
			if eastMine(g, e) && e.U.ID == unitKeys["transport"] {
				pos := o.at(b)
				if o.v["passengers"+itoa(e.ID)] > 0 {
					pos = o.at(a)
				}
				e.X, e.Y, e.Path, e.Ord = pos.X, pos.Y, nil, OIdle
			}
		}
	case 4201:
		crew(2, eastLand(o, "well", "0.55,0.56"))
		crew(2, eastLand(o, "archive", "0.70,0.42"))
		answer(1)
	case 4202:
		answer(1)
		crew(14, eastLand(o, "tax", "0.66,0.47"))
		crew(12, eastLand(o, "haven", "0.87,0.53"))
	case 4307:
		move("이성계", "0.31,0.19")
	case 4403:
		move("닛타 요시사다", eastLand(o, "shore", "0.62,0.6"))
	case 4607:
		if e := g.byLabel("이완"); e != nil {
			if o.v["drumX"] > 0 {
				e.X, e.Y = o.v["drumX"], o.v["drumY"]
			}
			pos := eastPos(o, fpt{e.X, e.Y})
			for i := eastShips(o, pos, 8); i < 4; i++ {
				eastShip(o, "galley", pos, "")
			}
			// Signal time only accrues in formation. Simulate the two minutes
			// in half-second increments, keeping the escorts in sight.
			for i := 0; i < 245 && !o.done("o2"); i++ {
				g.Time += .5
				o.update()
			}
		}
	}
}
func eastTestGame(t *testing.T, ci, ch int) *operation {
	t.Helper()
	m := buildMission(ci, ch-1)
	NewGame(m.Settings(1))
	if m.op == nil {
		t.Fatalf("missing operation for %d.%d", ci, ch)
	}
	return m.op
}
func TestEastCampaignRoutes(t *testing.T) {
	for _, id := range []int{3001, 3103, 3901, 4001, 4003, 4004, 4103, 4201, 4202, 4307, 4403, 4607} {
		o := eastTestGame(t, id/100, id%100)
		g := o.g
		for i := 0; i < 40 && !g.Over; i++ {
			for j := 0; j < 10; j++ {
				g.Update(.05)
			}
			autoSolve(g, o.m)
			g.rebuildGrid()
			g.Time += 20
		}
		if !g.Over || !strings.HasPrefix(g.WinText, "승리") {
			t.Errorf("%d %v %s %+v %+v", id, g.Over, g.WinText, o.m.Obj, o.v)
		}
	}
}
func TestEastPorts(t *testing.T) {
	for _, id := range []int{3103, 3502, 4003, 4004, 4204, 4504, 4803} {
		o := eastTestGame(t, id/100, id%100)
		a, b := eastPorts(o, "home", "0.60,0.25")
		if a == "" {
			t.Fatalf("missing navigable port %d", id)
		}
		t.Log(id, a, b)
	}
}
func TestEastCholaAlternatives(t *testing.T) {
	for _, i := range []int{1, 2} {
		o := eastTestGame(t, 31, 3)
		g := o.g
		start := g.P[0].Res[2]
		eastMove(g, g.byLabel("촐라 사절단"), o.at("남쪽 항구"))
		g.rebuildGrid()
		scnTick(g, o.m)
		o.update()
		if o.question.key != "aid" {
			t.Fatalf("missing Chola choice %+v", o.m.Obj)
		}
		o.choose(i)
		o.update()
		o.update()
		if !o.done("pact") {
			t.Fatalf("no pact")
		}
		if i == 1 {
			if g.P[0].Res[2] != start+600 {
				t.Fatalf("land gold %f", g.P[0].Res[2])
			}
			continue
		}
		if g.P[0].Res[2] != start {
			t.Fatal("naval alliance also paid gold")
		}
		a, b := eastPorts(o, "남쪽 항구", "탐브랄링가")
		for _, e := range g.Ents {
			if eastMine(g, e) && e.IsShip() {
				p := o.at(b)
				e.X, e.Y = p.X, p.Y
			}
		}
		o.update()
		g.Time += 30
		o.update()
		for _, e := range g.Ents {
			if eastMine(g, e) && e.IsShip() {
				p := o.at(a)
				e.X, e.Y = p.X, p.Y
			}
		}
		g.Time++
		o.update()
		g.Time += 16
		o.update()
		if o.done("o2") {
			t.Fatal("disrupted blockade counted")
		}
		for _, e := range g.Ents {
			if eastMine(g, e) && e.IsShip() {
				p := o.at(b)
				e.X, e.Y = p.X, p.Y
			}
		}
		o.update()
		g.Time += 45
		o.update()
		if !o.done("o2") || g.townCenter(2) == nil || !g.Allied(0, 2) {
			t.Fatal("intact town did not surrender")
		}
	}
}
func TestEastNoryangRegroup(t *testing.T) {
	o := eastTestGame(t, 46, 7)
	g := o.g
	for _, e := range g.Ents {
		if e.Owner == 2 && e.T == EBuilding && e.BK == BDock {
			g.kill(e, g.Human)
		}
	}
	scnTick(g, o.m)
	if !o.done("o1") || g.byLabel("이순신") != nil {
		t.Fatal("handover did not start")
	}
	o.update()
	e := g.byLabel("이완")
	a, b := eastPorts(o, "이완", "시마즈 요시히로의 선단")
	for _, s := range g.Ents {
		if eastMine(g, s) && s.IsShip() && s != e {
			p := o.at(b)
			s.X, s.Y = p.X, p.Y
		}
	}
	e.X, e.Y = o.at(a).X, o.at(a).Y
	g.Time += .5
	o.update()
	if o.v["broken"] == 0 {
		t.Fatal("signal remained active without escort")
	}
	g.Time += 10
	o.update()
	if o.v["beats"] > 1 {
		t.Fatal("time credited to broken formation")
	}
}

func TestEastNavigableWater(t *testing.T) {
	for _, id := range []int{3103, 3502, 4003, 4004, 4204, 4504, 4803} {
		o := eastTestGame(t, id/100, id%100)
		pair := map[int][2]string{3103: {"남쪽 항구", "탐브랄링가"}, 3502: {"home", "팔라 왕국"}}[id]
		a, b := eastPorts(o, pair[0], pair[1])
		m := o.g.Map
		start, end := o.at(a), o.at(b)
		m.FindPath(int(start.X), int(start.Y), int(end.X), int(end.Y), int(end.X), int(end.Y), true, false, m.W*m.H)
		if a == "" || !m.LastFound {
			t.Errorf("%d blocked %s → %s", id, a, b)
		}
	}
}
func TestEastTribeScout(t *testing.T) {
	o := eastTestGame(t, 39, 1)
	at := o.at(eastLand(o, "lost", "0.40,0.57"))
	o.g.spawnGroup(0, 93, 12, int(at.X), int(at.Y))
	o.update()
	scout := o.g.byLabel("우스타질루 척후")
	if scout == nil || o.done("o2") {
		t.Fatal("scout should have to return")
	}
	o.g.kill(scout, -1)
	o.update()
	o.update()
	scout = o.g.byLabel("우스타질루 척후")
	if scout == nil {
		t.Fatal("no replacement after ambush")
	}
	eastMove(o.g, scout, o.at("우스타질루 부족"))
	o.update()
	if !o.done("o2") || o.done("o1") || !o.g.Flags["joined:우스타질루 부족"] {
		t.Fatal("rescue order unexpectedly fixed")
	}
}
func TestEastTamar(t *testing.T) {
	o := eastTestGame(t, 37, 2)
	g := o.g
	y := g.byLabel("유리")
	y.HP *= .7
	o.update()
	o.choose(1)
	o.update()
	if !o.done("o1") || o.done("o2") || y.Owner != 0 {
		t.Fatal("missing surrender")
	}
	dest := o.at(eastLand(o, "border", "0.14,0.32"))
	eastMove(g, y, dest)
	o.update()
	if o.done("o2") {
		t.Fatal("unguarded prisoner exited")
	}
	g.spawnGroup(0, 93, 2, int(dest.X), int(dest.Y))
	o.update()
	if !o.done("o2") || g.P[0].Diplomacy[1] != 2 || g.townCenter(1) == nil {
		t.Fatal("settlement should stay intact")
	}
}
func TestEastChaoWagon(t *testing.T) {
	o := eastTestGame(t, 41, 3)
	g := o.g
	for _, e := range g.Ents {
		if e.Owner == 2 && e.T == EBuilding && e.BK == BTower {
			g.kill(e, 0)
		}
	}
	scnTick(g, o.m)
	o.update()
	o.choose(2)
	o.update()
	o.update()
	e := g.byLabel("오소 군량 수레")
	if e == nil || g.count(0, func(q *Ent) bool { return q.Label == e.Label }) != 1 {
		t.Fatal("wagon count")
	}
	before := g.P[0].Res[0]
	e.HP *= .5
	eastMove(g, e, o.at("home"))
	o.update()
	o.update()
	if !o.done("food") || g.P[0].Res[0]-before != 450 {
		t.Fatal("expected half cargo once")
	}
}
