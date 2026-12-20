package main

import (
	"math"
	"testing"
)

func TestAncientArmsRedCliffs(t *testing.T) {
	m := buildMission(42, 3)
	g := NewGame(m.Settings(1))
	if m.op == nil {
		t.Fatal("missing Red Cliffs operation")
	}
	o := m.op
	eastFire(o)
	e := g.byLabel("황개의 항복선")
	if e == nil || e.U.ID != aFireGalley || isSuicide(e.U) {
		t.Fatal("Huang Gai's ship")
	}
	// The original dispatch bypassed the civilisation's normal line selection.
	e.U = GD.Units[529]
	e.St = entStats(g.P[e.Owner], e)
	e.HP = e.St.HP / 2
	g = armRoundTrip(t, g)
	o = g.S.Campaign.op
	e = g.byLabel("황개의 항복선")
	if e == nil || e.U.ID != aFireGalley || math.Abs(e.HP/e.St.HP-.5) > 1e-6 {
		t.Fatal("Huang Gai's saved ship")
	}
	_, b := eastPorts(o, "home", "조조 대함대")
	pos := o.at(b)
	e.X, e.Y = pos.X, pos.Y
	for _, ally := range g.Ents {
		if ally != e && eastMine(g, ally) && ally.IsShip() {
			ally.X, ally.Y = pos.X+8, pos.Y
		}
	}
	g.SpawnUnit(g.Human, aTrireme, pos.X+8, pos.Y)
	a := g.SpawnUnit(2, aTrireme, pos.X+3, pos.Y)
	z := g.SpawnUnit(2, aTrireme, pos.X+5, pos.Y)
	o.t = 59
	eastFire(o)
	if a.BurnT > 0 || z.BurnT > 0 || o.v["alarm"] != 0 {
		t.Fatal("lit too soon or escort rejected")
	}
	o.t = 60
	eastFire(o)
	if a.BurnT == 0 || z.BurnT == 0 || !o.done("o1") {
		t.Fatal("chain fire at southeast wind")
	}
}
