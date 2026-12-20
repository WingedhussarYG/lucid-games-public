package main

import (
	"strings"
	"testing"
)

func northFixtureAt(o *operation, name, at string) {
	if u := o.g.byLabel(name); u != nil {
		p := o.at(at)
		u.X, u.Y = p.X, p.Y
		u.Ord, u.Path = OIdle, nil
	}
}
func northFixtureParty(o *operation, at string, n int) {
	p := o.at(at)
	for j := 0; j < n; j++ {
		id := 93
		if j == 0 {
			id = 83
		}
		o.g.SpawnUnit(0, id, p.X, p.Y)
	}
}
func northFixtureClear(o *operation) {
	for _, e := range o.g.Ents {
		if !e.Dead && e.T == EUnit && e.Owner > 0 && o.g.P[0].Enemy(e.Owner) {
			o.g.kill(e, 0)
		}
	}
}
func northAdvance(o *operation, d float64) {
	for j := 0; j < int(d*2); j++ {
		o.g.Time += .5
		o.update()
	}
}

// These fixtures drive the same spatial, time and command predicates as live
// play. The common auto-solver takes care of the original destroy/reach goals.
func solveNorth(o *operation, id string) {
	g, v := o.g, o.v
	switch o.ci*100 + o.ch {
	case 1002:
		v["choice:acre"] = 2
	case 1003:
		northFixtureClear(o)
		for _, site := range northWelshSites[:2] {
			northFixtureParty(o, northSite(o, site.key, site.at), 3)
		}
		northAdvance(o, 50)
	case 1004:
		v["choice:keep"] = 2
		o.update()
		pos := northSite(o, "scone", "0.50,0.20")
		northFixtureAt(o, northStoneCart, pos)
		northFixtureParty(o, pos, 2)
		o.update()
	case 1005:
		v["choice:terms"] = 1
	case 1102:
		northFixtureAt(o, "부르고뉴 기수", "0.1,0.08")
		northFixtureParty(o, "0.1,0.08", 3)
		o.update()
	case 1103:
		if id == "o2" {
			for i, w := range northWards[:2] {
				northFixtureParty(o, northSite(o, "ward"+itoa(i), w.at), 4)
			}
			northAdvance(o, 13)
		} else {
			at := northSite(o, "court", "0.84,0.26")
			northFixtureAt(o, "포로 베르나르", at)
			northFixtureParty(o, at, 2)
			o.update()
		}
	case 1210:
		v["choice:pass"] = 1
		g.P[0].Res[2] = 900
		for _, e := range g.Ents {
			if !e.Dead && e.Owner == 0 && e.T == EBuilding && e.BK == BWonder {
				for i, name := range []string{"근위 기사", "시칠리아 석공", "모자이크 장인"} {
					v["choice:contract"+itoa(i)] = 1
					o.update()
					northFixtureAt(o, name, northCoord(g, e.CX(), e.CY()))
					o.update()
				}
				break
			}
		}
	case 1403:
		v["choice:wall"], v["choice:load"] = 2, 1
		o.update()
		northFixtureAt(o, "쿠트나호라 짐수레", "N")
		o.update()
	case 1605:
		v["choice:expedition"] = 1
		for i, at := range []string{"0.68,0.33", "0.77,0.52", "크테시폰"} {
			if int(v["post"]) != i {
				continue
			}
			northFixtureParty(o, northSite(o, "post"+itoa(i), at), 6)
			northAdvance(o, 21)
		}
		northFixtureParty(o, "0.9,0.62", 5)
		northAdvance(o, 13)
	case 1712:
		northFixtureAt(o, "올라프 하랄손", northSite(o, "dock", "리콜의 배"))
		o.update()
	case 2002:
		northFixtureClear(o)
		p := o.at(northSite(o, "mud", "0.60,0.135"))
		for x := int(p.X) - 5; x < int(p.X)+5; x++ {
			if g.canPlaceFree(x, int(p.Y), 1) {
				g.PlaceBuilding(0, BPalisade, x, int(p.Y), true)
			}
		}
		o.update()
	}
}
func northFixture(t *testing.T, ci, ch int) *operation {
	t.Helper()
	m := buildMission(ci, ch-1)
	NewGame(m.Settings(1))
	if m.op == nil {
		t.Fatal("missing operation")
	}
	return m.op
}
func TestNorthRoyalWorks(t *testing.T) {
	o := northFixture(t, 10, 3)
	g := o.g
	p := o.at("home")
	for i := 0; i < 3; i++ {
		g.placeNear(0, BCastle, int(p.X), int(p.Y), 5, 25, true)
	}
	if g.countKind(0, BCastle) < 2 {
		t.Fatal("fixture did not place castles")
	}
	northAdvance(o, 42)
	if o.done("o3") || o.v["forts"] > 0 {
		t.Fatal("unrelated home castles counted")
	}
	northFixtureClear(o)
	at := northSite(o, "port", northWelshSites[0].at)
	northFixtureParty(o, at, 3)
	northAdvance(o, 10)
	if o.v["work/port"] < 8 {
		t.Fatalf("construction did not begin: %v", o.v)
	}
	k := o.v["work/port"]
	u := g.SpawnUnit(1, 38, o.at(at).X, o.at(at).Y)
	northAdvance(o, 45)
	if o.v["work/port"] != k || o.v["cut/port"] != 1 {
		t.Fatal("supply interruption did not stop construction")
	}
	g.kill(u, 0)
	northAdvance(o, 6)
	if o.v["work/port"] != k {
		t.Fatal("supply recovery skipped its timer")
	}
	northAdvance(o, 45)
	if o.v["forts"] != 1 || o.done("o3") {
		t.Fatalf("first contract incomplete %v", o.v)
	}
	northFixtureParty(o, northSite(o, "pass", northWelshSites[1].at), 3)
	northAdvance(o, 45)
	if !o.done("o3") || o.v["carry:welsh/port"] != 1 || o.v["carry:welsh/pass"] != 1 {
		t.Fatalf("no outcome: %v", o.v)
	}
}
func TestNorthScone(t *testing.T) {
	o := northFixture(t, 10, 4)
	g := o.g
	home := o.at("home")
	b := g.placeNear(0, BMonastery, int(home.X), int(home.Y), 4, 50, true)
	if b == nil {
		t.Fatal("no monastery")
	}
	b.Garrison = []int{-1}
	o.complete("o2")
	o.v["choice:keep"], o.v["choice:route"] = 1, 1
	o.update()
	if o.m.checkObj(g, o.m.objIndex("o3")) || o.done("o3") {
		t.Fatal("ordinary relic accepted")
	}
	cart := g.byLabel(northStoneCart)
	if cart == nil {
		t.Fatal("no cart")
	}
	port := northSite(o, "port", "0.73,0.56")
	northFixtureAt(o, northStoneCart, port)
	northFixtureParty(o, port, 2)
	o.update()
	if o.done("o3") {
		t.Fatal("skipped route checkpoint")
	}
	northFixtureAt(o, northStoneCart, northSite(o, "river", "0.71,0.40"))
	o.update()
	northFixtureAt(o, northStoneCart, port)
	o.update()
	if !o.done("o3") || o.v["carry:stone"] != 1 {
		t.Fatalf("stone delivery failed: %v", o.v)
	}
}
func TestNorthParisGuard(t *testing.T) {
	o := northFixture(t, 11, 3)
	o.complete("o1")
	solveNorth(o, "o2")
	if !o.done("o2") {
		t.Fatalf("no prisoner %v", o.v)
	}
	court := northSite(o, "court", "0.84,0.26")
	for _, u := range o.g.Ents {
		if northLive(u, 0) {
			u.X, u.Y = o.at(court).X, o.at(court).Y
		}
	}
	o.update()
	if o.done("o3") {
		t.Fatal("escort without guard")
	}
	northFixtureParty(o, northSite(o, "ward0", northWards[0].at), 2)
	o.update()
	if !o.done("o3") {
		t.Fatalf("no handover: %v", o.v)
	}
}
func TestNorthHastings(t *testing.T) {
	o := northFixture(t, 19, 4)
	p := o.at("퓌르드 민병")
	for _, e := range o.g.Ents {
		if northLive(e, 0) {
			e.X = p.X + 25
		}
	}
	o.v["lure"] = 0
	o.g.SpawnUnit(0, 93, p.X, p.Y)
	o.update()
	if o.v["lure"] > 0 {
		t.Fatal("infantry triggered feint")
	}
	horse := o.g.SpawnUnit(0, 38, p.X, p.Y)
	enemy := o.g.SpawnUnit(2, 93, p.X, p.Y)
	o.update()
	horse.X += 16
	o.update()
	if o.v["distance"] >= 5 {
		t.Fatal("lone horse opened shield wall")
	}
	enemy.X += 10
	o.update()
	if o.v["distance"] < 5 || o.question.key != "breach" {
		t.Fatalf("chase ignored: %v", o.v)
	}
}
func TestNorthAllObjectives(t *testing.T) {
	for ci := 10; ci <= 20; ci++ {
		for mi, sc := range campData[ci].Ms {
			event := false
			for _, goal := range sc.Objs {
				if goal.Kind == "event" && !goal.Optional {
					event = true
				}
			}
			if !event {
				continue
			}
			m := buildMission(ci, mi)
			g := NewGame(m.Settings(1))
			for step := 0; step < 40 && !g.Over; step++ {
				for i := 0; i < 10; i++ {
					g.Update(.05)
				}
				for _, h := range sc.Heroes {
					if u := g.byLabel(h.Name); u != nil {
						u.HP = u.St.HP
					}
				}
				autoSolve(g, m)
				g.rebuildGrid()
				g.Time += 20
			}
			if !g.Over || !strings.HasPrefix(g.WinText, "승리") {
				t.Errorf("%s: %s %+v %v", sc.Title, g.WinText, m.Obj, m.op.v)
			}
		}
	}
}

func TestNorthAcreTiming(t *testing.T) {
	for _, cut := range []bool{false, true} {
		o := northFixture(t, 10, 2)
		if cut {
			o.complete("o2")
		}
		o.g.Time = 500
		o.update()
		if o.question.key != "acre" {
			t.Fatal("assassin decision missing")
		}
		o.choose(2)
		o.g.Time = 600
		o.update()
		if !o.done("acre") || cut == (o.v["once:wave0"] > 0) {
			t.Fatal("wrong opening attack time", o.v)
		}
		o.g.Time = 720
		o.update()
		if o.v["once:wave0"] == 0 {
			t.Fatal("delayed attack never arrived")
		}
	}
}
func TestNorthBridgeEmbark(t *testing.T) {
	o := northFixture(t, 17, 12)
	at := northSite(o, "bridge", "0.70,0.47")
	northFixtureParty(o, at, 4)
	northAdvance(o, 91)
	if o.v["sailed"] != 2 {
		t.Fatal("bridge protection not rewarded")
	}
	o.complete("o1")
	solveNorth(o, "o2")
	last := o.g.byLabel("리콜의 마지막 배")
	if !o.done("o2") || last == nil || o.g.byLabel("올라프 하랄손").In != last.ID {
		t.Fatalf("no embarkation: %v", o.v)
	}
}
func TestNorthAgincourt(t *testing.T) {
	o := northFixture(t, 20, 2)
	g := o.g
	o.choose(2)
	p := o.at(northSite(o, "mud", "0.60,0.135"))
	var b *Ent
	for x := int(p.X) - 4; x < int(p.X)+5 && b == nil; x++ {
		if g.canPlaceFree(x, int(p.Y), 1) {
			b = g.PlaceBuilding(0, BPalisade, x, int(p.Y), true)
		}
	}
	if b == nil {
		t.Fatal("no palisade site")
	}
	for _, e := range g.Ents {
		if northLive(e, 1) || northLive(e, 0) {
			e.X, e.Y = p.X+25, p.Y+25
		}
	}
	bow := g.SpawnUnit(0, 4, b.CX()-4, b.CY())
	for i := 0; i < 3; i++ {
		g.SpawnUnit(1, 38, b.CX()-2, b.CY())
	}
	o.update()
	if o.v["stops"] != 0 {
		t.Fatal("same side of fence was counted")
	}
	bow.X = b.CX() + 3
	o.update()
	if !o.done("o1") || o.v["stops"] != 3 {
		t.Fatalf("opposing lines not counted: %v", o.v)
	}
}

func TestNorthBurgundianRecord(t *testing.T) {
	o := northFixture(t, 11, 2)
	o.complete("o1")
	o.complete("o2")
	solveNorth(o, "o3")
	if !o.done("o3") || !o.done("houses") || o.v["carry:bowHouse"] != 1 {
		t.Fatal("escape did not record the family before victory")
	}
}
func TestNorthSconeLocalRoute(t *testing.T) {
	o := northFixture(t, 10, 4)
	o.complete("o2")
	solveNorth(o, "o3")
	if !o.done("o3") || o.v["carry:stone"] != 2 || o.g.P[0].Enemy(2) {
		t.Fatal("no local agreement")
	}
}
