package main

import (
	"math"
	"strings"
	"testing"
)

func near57(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-6 {
		t.Fatalf("got %g want %g", got, want)
	}
}

func TestRevision57Combat(t *testing.T) {
	g := wallTestGame(t)
	a := g.SpawnUnit(0, 1701, 40, 40)
	d := g.SpawnUnit(1, 38, 41, 40)
	base := *d.St
	for i := 0; i < 20; i++ {
		g.hit57(a, d, 0, 1701)
	}
	s := g.defence57(d)
	near57(t, s.MA, -1)
	near57(t, s.PA, -1)
	near57(t, d.St.MA, base.MA)
	near57(t, d.St.PA, base.PA)
	g.Time = 31
	near57(t, g.defence57(d).MA, base.MA)

	j := g.SpawnUnit(0, 725, 40, 45)
	j.JaguarKills57 = 100
	near57(t, g.attack57(j, j.St).Atk, j.St.Atk*1.3)
	c := g.SpawnUnit(0, 232, 40, 47)
	near57(t, g.attack57(c, c.St).Atk, c.St.Atk*1.5)
	g.hit57(c, d, 0, 232)
	near57(t, g.attack57(c, c.St).Atk, c.St.Atk)

	pr := g.SpawnUnit(0, 1751, 40, 49)
	g.switchShield57(pr, true)
	near57(t, g.defence57(pr).MA, pr.St.MA+10)
	hp := d.HP
	pr.Tgt = d.ID
	g.attackStep(pr, d, .1, false)
	near57(t, d.HP, hp)
	g.switchShield57(pr, false)
	near57(t, g.defence57(pr).MA, pr.St.MA)

	guard := g.SpawnUnit(0, 2586, 45, 49)
	for i := 0; i < 20; i++ {
		g.hit57(guard, d, 0, 2586)
	}
	near57(t, g.attackRate57(guard), 1.3)
	g.Time += 9
	near57(t, g.attackRate57(guard), 1)

	hun := g.SpawnUnit(0, 755, 55, 55)
	foe := g.SpawnUnit(1, 74, 55.8, 55)
	g.rebuildGrid()
	g.tick57(hun, .1)
	near57(t, g.unitSpeed(foe), 0)
	near57(t, g.attack57(foe, foe.St).Atk, foe.St.Atk*.8)
	g.Time += 5.1
	g.tick57(hun, .1)
	if g.unitSpeed(foe) == 0 {
		t.Fatal("fear never expires")
	}
}

func TestRevision57AurasAndProjectiles(t *testing.T) {
	g := wallTestGame(t)
	soldier := g.SpawnUnit(0, 74, 40, 40)
	g.SpawnUnit(0, 1790, 41, 40)
	g.SpawnUnit(0, 1792, 41, 41)
	g.rebuildGrid()
	near57(t, g.defence57(soldier).MA, soldier.St.MA+5)
	g.SpawnUnit(0, 1811, 39, 40)
	g.SpawnUnit(0, 1811, 39, 41)
	g.rebuildGrid()
	near57(t, g.attack57(soldier, soldier.St).Atk, soldier.St.Atk+soldier.U.Atk*.1)
	near57(t, g.defence57(soldier).PA, soldier.St.PA+5+soldier.U.PA*.1)

	ar := g.SpawnUnit(0, 4, 60, 60)
	shield := g.SpawnUnit(0, 2708, 61, 60)
	shield.Dir = 0
	enemy := g.SpawnUnit(1, 4, 65, 60)
	g.rebuildGrid()
	shot := g.attackSnapshot(enemy, enemy.St)
	shot.Projectile57 = true
	shot.SourceX57, shot.SourceY57 = 65, 60
	_, _, factor := g.damage57(enemy.ID, shot, ar.St, ar)
	near57(t, factor, .5)
	delete(g.byID, enemy.ID)
	_, _, factor = g.damage57(enemy.ID, shot, ar.St, ar)
	near57(t, factor, .5)
	shot.SourceX57 = 55
	_, _, factor = g.damage57(enemy.ID, shot, ar.St, ar)
	near57(t, factor, 1)

	camel := g.SpawnUnit(1, 329, 70, 70)
	m := g.SpawnUnit(0, 282, 71, 70)
	st, def, _ := g.damage57(camel.ID, g.attack57(camel, camel.St), m.St, m)
	if st.Attacks[8] != 0 || st.Attacks[30] != 0 {
		t.Fatal("camel bonus retained")
	}
	if calcDamage(st, def) <= 0 {
		t.Fatal("base attack removed")
	}
	st, _, _ = g.damage57(m.ID, g.attack57(m, m.St), m.St, m)
	if st.Attacks[8] != 0 {
		t.Fatal("Mamluk mirror bonus retained")
	}
}

func TestRevision57EconomyAndAncients(t *testing.T) {
	g := wallTestGame(t)
	h := g.SpawnUnit(0, 2711, 40, 40)
	d := g.SpawnUnit(1, 74, 41, 40)
	d.HP = .1
	before := g.P[0].Res
	g.dealDamage(0, h.ID, h.St, d, 1)
	for i := 0; i < 3; i++ {
		near57(t, g.P[0].Res[i]-before[i], 1)
	}
	b := g.PlaceBuilding(1, BHouse, 50, 50, true)
	b.HP = .1
	before = g.P[0].Res
	g.dealDamage(0, h.ID, h.St, b, 1)
	for i := 0; i < 3; i++ {
		near57(t, g.P[0].Res[i]-before[i], 0)
	}
	for _, c := range GD.Civs {
		if c.Key == "AncPersians" {
			t.Fatal("removed civ selectable")
		}
		if c.Ancient != AncientNone && (civAllowed(c, false) || !c.HasBuilding(82)) {
			t.Fatal("ancient selection/fortress", c.Key)
		}
	}
	for _, v := range ancientUniques57 {
		if !GD.CivByKey[v.key].HasUnit(v.id) {
			t.Fatal("new unique missing", v.key)
		}
	}
	for _, key := range []string{"roma", "caowei", "shuhan", "dongwu"} {
		c := playerCiv(GD.CivByKey[key], false, true)
		if c.Name != GD.CivByKey[key].Name || c.Ancient != AncientOnly {
			t.Fatal("ancient identity", key)
		}
	}
	if GD.CivByKey["gothia"].HasUnit(41) || !GD.CivByKey["gothia"].HasUnit(2708) || !GD.CivByKey["rusnorse"].HasUnit(2703) {
		t.Fatal("unique swap")
	}
	for _, l := range LinesFor(GD.CivByKey["armenia"]) {
		if l.Tiers[0][0] == 1811 && (l.Bld != BBarracks || lineAtB(GD.CivByKey["armenia"], l, BMonastery)) {
			t.Fatal("Malkhazyan production")
		}
	}
	for _, l := range LinesFor(GD.CivByKey["yamato_court"]) {
		if l.Key == "knight" && l.Ages[0] != 3 {
			t.Fatal("early yamato_court cavalry")
		}
	}
}

func TestRevision57FormationAndMigration(t *testing.T) {
	g := wallTestGame(t)
	units := []*Ent{g.SpawnUnit(0, 74, 40, 40), g.SpawnUnit(0, 4, 40, 41), g.SpawnUnit(0, 2708, 40, 42), g.SpawnUnit(0, 1751, 40, 43)}
	units[3].ShieldMode57 = true
	for _, kind := range []int{fmLine, fmStagger, fmBox, fmFlank} {
		s := formationSlots(units, 50, 50, 1, 0, kind)
		if s[2].X <= s[0].X || s[3].X <= s[1].X {
			t.Fatal("front placement", kind)
		}
	}
	s := SaveGame{RulesRevision: 56, Players: []SavePlayer{{CivKey: "gothia", Tier: map[string]int{"uu:" + GD.Units[41].Int: 1}, Techs: map[int]bool{-555: true}}, {CivKey: "rusnorse"}, {CivKey: "AncPersians"}, {CivKey: "haedong"}}, Ents: []SaveEnt{{E: Ent{Owner: 0, BQueue: []QItem{{Unit: 41, Tech: -555, Line: "uu:" + GD.Units[41].Int}}}, UID: 555}, {E: Ent{Owner: 1}, UID: 2708}, {E: Ent{Owner: 3}, UID: 442}}}
	migrateSave57(&s)
	if s.Ents[0].UID != 2709 || s.Ents[1].UID != 41 || s.Ents[2].UID != panokseon57 || s.Players[2].CivKey != "achaemenid" || !s.Players[0].Techs[-2709] || s.Ents[0].E.BQueue[0].Unit != 2708 {
		t.Fatal("save migration", s)
	}
	for ci, c := range campData {
		if c.Civ == "yamato_court" {
			for mi, m := range c.Ms {
				if strings.Contains(strings.Join(m.Brief, " "), "임나") {
					t.Fatal("old briefing")
				}
				old := loadCampaign57(SaveGame{CI: ci, MI: mi, RulesRevision: 56})
				if !old.legacyYamato57 {
					t.Fatal("legacy mission lost")
				}
			}
		}
	}
}
