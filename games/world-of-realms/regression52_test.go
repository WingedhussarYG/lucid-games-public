package main

import (
	"math"
	"testing"
)

func TestOrleansTransfer52(t *testing.T) {
	ci := -1
	for i, c := range campData {
		if c.Name == "루아르에서 랭스까지" {
			ci = i
			break
		}
	}
	m := buildScn(ci, 1)
	g := NewGame(m.Settings(1))
	pid := m.facPID("오를레앙")
	old := []int{}
	for _, e := range g.Ents {
		if !e.Dead && e.Owner == pid {
			old = append(old, e.ID)
		}
	}
	tc := g.townCenter(pid)
	if tc == nil {
		t.Fatal("Orleans has no town centre")
	}
	hero := g.byLabel("잔 다르크")
	if hero == nil {
		t.Fatal("Joan missing")
	}
	hero.X, hero.Y = tc.CX(), tc.CY()
	r := g.P[0].Res
	m.Tick(g, .25)
	for _, id := range old {
		if e := g.E(id); e != nil && e.Owner != 0 {
			t.Fatalf("entity %d not transferred", id)
		}
	}
	if tc.Owner != 0 || g.count(0, func(e *Ent) bool { return e.IsVillager() }) < 12 {
		t.Fatal("city economy did not transfer")
	}
	if g.P[0].Res[0] < r[0]+1000 {
		t.Fatal("arrival resources missing")
	}
	g.Time = 5
	m.Tick(g, .25)
	if g.Over {
		t.Fatalf("transfer triggers defeat: %s", g.WinText)
	}
	r = g.P[0].Res
	m.Tick(g, .25)
	if g.P[0].Res != r {
		t.Fatal("arrival grant duplicated")
	}
	g.kill(tc, 2)
	m.Tick(g, .25)
	if !g.Over {
		t.Fatal("losing protected city not detected")
	}
}

func TestTowerWallOnly52(t *testing.T) {
	g := pastureTestGame(t)
	tower := g.SpawnUnit(0, 1105, 45.5, 46.5)
	for i := 0; i < 10; i++ {
		u := g.SpawnUnit(0, 74, 44, 46)
		if !g.canGarrison(u, tower) {
			t.Fatal("infantry rejected")
		}
		g.enter(u, tower)
	}
	if len(tower.Inside) != 10 || g.garrisonCap(tower) != 10 {
		t.Fatal("capacity")
	}
	if g.canGarrison(g.SpawnUnit(0, 74, 44, 46), tower) {
		t.Fatal("11th accepted")
	}
	if math.Abs(g.unitSpeed(tower)-1.3) > 1e-6 {
		t.Fatal("speed", g.unitSpeed(tower))
	}
	wall := g.PlaceBuilding(1, BWall, 46, 46, true)
	house := g.PlaceBuilding(1, BHouse, 50, 46, true)
	if g.CmdCrossWall(tower, house) {
		t.Fatal("can cross a house")
	}
	if !g.CmdCrossWall(tower, wall) {
		t.Fatal("wall rejected")
	}
	g.crossWallStep(tower, .1)
	if len(tower.Inside) != 0 {
		t.Fatal("wall unload failed")
	}
	for _, e := range g.Ents {
		if e.U != nil && e.U.ID == 74 && e.Owner == 0 && e.X >= 46 {
			if int(e.X) != 47 {
				t.Fatal("unloaded beyond adjacent tile")
			}
		}
	}
	for _, id := range []int{4, 83, 125, 38, 440} {
		if g.canGarrison(g.SpawnUnit(0, id, 44, 46), tower) {
			t.Fatalf("non infantry %d accepted", id)
		}
	}
	// A building directly beyond a wall must block crossing; no search past it.
	g.removeQuiet(house)
	g.PlaceBuilding(1, BHouse, 47, 46, true)
	u := g.SpawnUnit(0, 74, 44, 46)
	g.enter(u, tower)
	g.CmdCrossWall(tower, wall)
	g.crossWallStep(tower, .1)
	if u.In != tower.ID {
		t.Fatal("crossed wall plus building")
	}
	if tower.St.Atk != 0 || len(tower.St.Attacks) != 0 {
		t.Fatal("tower attacks")
	}
}

func TestRelicModeOnly52(t *testing.T) {
	g := pastureTestGame(t)
	g.relics = 1
	b := g.PlaceBuilding(0, BMonastery, 44, 44, true)
	b.Garrison = []int{1}
	for _, mode := range gameModes {
		if mode.Key == "relic" {
			continue
		}
		g.S.Mode = mode.Key
		g.P[0].RelicT = 1000
		g.Over = false
		g.updateRelicTimer(1, 1, "test")
		if g.Over || g.P[0].RelicT != 0 {
			t.Fatal("relic victory outside relic mode", mode.Key)
		}
	}
	g.S.Mode = "relic"
	g.updateRelicTimer(4, 1, "test")
	if !g.Over {
		t.Fatal("relic mode cannot win")
	}
}

func TestArcherAccuracyAndArmor52(t *testing.T) {
	g := pastureTestGame(t)
	p := g.P[0]
	for _, u := range GD.Units {
		if selArcher(u) && p.Stats(u).Acc != 80 {
			t.Fatalf("base accuracy %s", u.Name)
		}
	}
	before := p.Stats(GD.Units[4]).Reload
	g.researchDone(p, QItem{Tech: 437})
	if p.Stats(GD.Units[4]).Acc != 92 || math.Abs(before/p.Stats(GD.Units[4]).Reload-1.10) > 1e-6 {
		t.Fatal("thumb ring effect")
	}
	for _, uid := range []int{singiID, 1800} {
		e := g.SpawnUnit(0, uid, 42, 42)
		target := g.SpawnUnit(1, 38, 47, 42)
		g.launch(0, e.ID, e.St, e.X, e.Y, .5, target, projKind(e.U), 0)
		if g.Proj[len(g.Proj)-1].Arc != 0 || g.Proj[len(g.Proj)-1].Home {
			t.Fatal("not a straight normal projectile")
		}
	}
	e := g.SpawnUnit(0, 1800, 42, 42)
	target := g.SpawnUnit(1, 38, 47, 42)
	target.St = &Stats{HP: 100, Armors: map[int]float64{3: 99, 4: 0}}
	target.HP = 100
	g.dealDamage(0, e.ID, e.St, target, 1)
	if target.HP > 96 {
		t.Fatal("composite armor bypass missing")
	}
}

func TestSandbox52(t *testing.T) {
	g := NewGame(Settings{Mode: "random", MapSize: 96, MapType: "aruen_plain", Sandbox: true, Seed: 11, Players: []PlayerSetup{{CivKey: "francia", Human: true}, {CivKey: "england"}}})
	for _, p := range g.P {
		if !p.Human || !p.NoFog {
			t.Fatal("sandbox faction not controllable/revealed")
		}
	}
	h := HUD{g: g}
	h.switchSandboxFaction()
	if g.Human != 1 {
		t.Fatal("switch failed")
	}
	for _, e := range g.Ents {
		if e.Owner == 0 {
			g.removeQuiet(e)
		}
	}
	g.checkModes()
	if g.Over || g.P[0].Defeated {
		t.Fatal("sandbox auto ends")
	}
}

func TestResearchCoverage52(t *testing.T) {
	missing := []int{}
	for id, d := range GD.Techs {
		if id >= 101 && id <= 103 {
			continue
		}
		if techByID[id] != nil {
			continue
		}
		if _, ok := utEffects[id]; ok {
			continue
		}
		used := false
		for _, c := range GD.Civs {
			if c.HasTech(id) {
				used = true
			}
		}
		if used {
			t.Logf("unhandled research %d %s: %s", id, d.Name, d.Desc)
			missing = append(missing, id)
		}
	}
	t.Logf("unhandled=%d", len(missing))
	if len(missing) != 0 {
		t.Fatalf("research without implementation: %v", missing)
	}
}
func TestAncientResearch52(t *testing.T) {
	g := NewGame(Settings{Mode: "conquest", MapType: "aruen_plain", MapSize: 96, Ancient: true, StartAge: 3, PopLimit: 200, Seed: 52, Players: []PlayerSetup{{CivKey: "kemet", Human: true, Team: 1}, {CivKey: "ashur", Team: 2}}})
	p := g.P[0]
	if p.Civ.HasTech(213) || !p.Civ.HasTech(96028) {
		t.Fatal("ancient tech tree not replaced")
	}
	if ancientUnitReady52(p, aChariotArcher) {
		t.Fatal("chariot available before wheel")
	}
	pre := p.Stats(GD.Units[83]).Spd
	g.researchDone(p, QItem{Tech: 96028})
	if !ancientUnitReady52(p, aChariotArcher) || math.Abs(p.Stats(GD.Units[83]).Spd/pre-1.6) > .0001 {
		t.Fatal("wheel effect")
	}
	if p.TechCost(96028).F != 175 || p.TechCost(96028).W != 75 {
		t.Fatal("wheel cost")
	}
	if p.Civ.HasTech(96111) {
		t.Fatal("kemet should not have Siegecraft in source tree")
	}
}
func TestSiamAura52(t *testing.T) {
	g := NewGame(Settings{Mode: "conquest", MapType: "aruen_plain", MapSize: 96, StartAge: 3, PopLimit: 200, Seed: 52, Players: []PlayerSetup{{CivKey: "siam_realm", Human: true, Team: 1}, {CivKey: "francia", Team: 2}}})
	a := g.SpawnUnit(0, krabiID, 40, 40)
	e := g.SpawnUnit(1, 38, 42, 40)
	g.rebuildGrid()
	if g.krabiDebuff(e) != .9 {
		t.Fatal("aura absent")
	}
	g.SpawnUnit(0, krabiEliteID, 41, 41)
	g.rebuildGrid()
	if g.krabiDebuff(e) != .9 {
		t.Fatal("aura stacked")
	}
	st := g.attackSnapshot(e, e.St)
	if math.Abs(st.Attacks[4]-e.St.Attacks[4]*.9) > .001 {
		t.Fatal("attack not reduced before armor")
	}
	a.X = 70
	a.Y = 70
	if g.P[0].Civ.Key != "siam_realm" || len(LinesFor(g.P[0].Civ)) < 10 {
		t.Fatal("Siam absent")
	}
}

func TestRevisionPersistence52(t *testing.T) {
	g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, StartAge: 3, Sandbox: true, Seed: 521, Players: []PlayerSetup{{CivKey: "siam_realm", Human: true}, {CivKey: "khitan_liao"}}})
	p := g.P[0]
	for _, id := range []int{34, 35, 437, chaturongTech, royalElephantTech} {
		g.researchDone(p, QItem{Tech: id})
	}
	g.researchDone(g.P[1], QItem{Tech: techDomestic})
	g.researchDone(g.P[1], QItem{Tech: techPastoralism})
	h := HUD{g: g}
	h.switchSandboxFaction()
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name)
	l, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	if !l.S.Sandbox || l.Human != 1 {
		t.Fatal("sandbox control not restored")
	}
	for _, p := range l.P {
		if !p.Human || p.AI != nil {
			t.Fatal("AI restored in sandbox")
		}
	}
	for _, uid := range []int{4, 21, 529, krabiEliteID, elephantGunEliteID, sanghaID} {
		a, b := g.P[0].Stats(GD.Units[uid]), l.P[0].Stats(GD.Units[uid])
		if a.HP != b.HP || a.Reload != b.Reload || a.Spd != b.Spd || a.Acc != b.Acc {
			t.Fatalf("research restore differs for %d", uid)
		}
	}
	for _, key := range []string{"galley", "fire", "roundhull"} {
		if g.P[0].Tier[key] != l.P[0].Tier[key] {
			t.Fatal("naval upgrade lost", key)
		}
	}
	if fieldFood(g.P[1], BPasture) != fieldFood(l.P[1], BPasture) {
		t.Fatal("pasture research lost")
	}
}

func TestAncientDefenceResearch52(t *testing.T) {
	for _, key := range []string{"kemet", "gojoseon", "hatti", "ashur", "aulac", "roma"} {
		c := playerCiv(GD.CivByKey[key], false, true)
		if !c.HasTech(96028) || !c.HasTech(96011) || !c.HasTech(96016) {
			t.Fatal("missing original branch", key)
		}
	}
	g := NewGame(Settings{Mode: "conquest", MapType: "aruen_plain", MapSize: 96, Ancient: true, StartAge: 3, Seed: 523, Players: []PlayerSetup{{CivKey: "kemet", Human: true}, {CivKey: "ashur"}}})
	p := g.P[0]
	a := buildingStats(p, BTower)
	for _, id := range []int{96016, 96012, 96015, 96106, 96002} {
		g.researchDone(p, QItem{Tech: id})
	}
	b := buildingStats(p, BTower)
	if b.HP <= a.HP || b.Rng != 8 || b.Atk != 18 {
		t.Fatalf("tower upgrades ineffective: %+v", b)
	}
	migrated := migrateResearch52(p, map[int]bool{213: true, 202: true, 194: true, 9411: true})
	if migrated[213] || !migrated[96028] || !migrated[96107] || !migrated[96011] || !migrated[techDomestic] {
		t.Fatal("legacy identities not migrated", migrated)
	}
}

func TestProjectileTraitsSurviveShooter52(t *testing.T) {
	g := pastureTestGame(t)
	e := g.SpawnUnit(0, 1800, 42, 42)
	target := g.SpawnUnit(1, 38, 47, 42)
	target.St = &Stats{HP: 100, Armors: map[int]float64{3: 99, 4: 0}}
	target.HP = 100
	st := *e.St
	st.Acc = 100
	g.launch(0, e.ID, &st, e.X, e.Y, .5, target, projKind(e.U), 0)
	g.removeQuiet(e)
	for i := 0; i < 100; i++ {
		g.updateProjectiles(.05)
	}
	if target.HP > 96 {
		t.Fatal("composite pierce bypass lost with dead shooter")
	}
	// Singijeon arrow damage respects armour; burn is tracked separately.
	a := g.P[0].Stats(GD.Units[singiID])
	if a.IgnorePierce {
		t.Fatal("singijeon arrow bypasses armour")
	}
	low := calcDamage(a, &Stats{Armors: map[int]float64{3: 0, 4: 0}})
	high := calcDamage(a, &Stats{Armors: map[int]float64{3: 99, 4: 99}})
	if high >= low {
		t.Fatal("singijeon damage does not respect armour")
	}
}
