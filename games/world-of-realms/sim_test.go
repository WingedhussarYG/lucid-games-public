package main

import (
	"fmt"
	"math"
	"testing"
	"time"
)

func init() { loadGameData() }

func runSim(t *testing.T, mode, mapType string, civs []string, secs float64, diff int) *Game {
	s := Settings{Mode: mode, MapType: mapType, MapSize: 120, Difficulty: diff, Seed: 7}
	for i, c := range civs {
		s.Players = append(s.Players, PlayerSetup{CivKey: c, Team: 0, Color: i})
	}
	g := NewGame(s)
	start := time.Now()
	dt := 1.0 / 20
	last := 0.0
	for g.Time < secs && !g.Over {
		g.Update(dt)
		if g.Time-last >= 300 {
			last = g.Time
			line := fmt.Sprintf("[%s %s t=%4.0f]", mode, mapType, g.Time)
			for _, p := range g.P {
				v := g.count(p.ID, func(e *Ent) bool { return e.IsVillager() })
				m := g.count(p.ID, func(e *Ent) bool { return e.T == EUnit && e.IsMilitary() })
				b := g.count(p.ID, func(e *Ent) bool { return e.T == EBuilding })
				line += fmt.Sprintf(" %s age%d vil%d mil%d bld%d pop%d/%d res%.0f/%.0f/%.0f/%.0f k%d", p.Civ.Key, p.Age, v, m, b, p.Pop, p.PopCap, p.Res[0], p.Res[1], p.Res[2], p.Res[3], p.Kills)
			}
			t.Log(line)
		}
	}
	t.Logf("%s: over=%v winner=%d %q time=%.0f ents=%d real=%v", mode, g.Over, g.Winner, g.WinText, g.Time, len(g.Ents), time.Since(start))
	return g
}

func TestAIGame(t *testing.T) {
	runSim(t, "random", "aruen_plain", []string{"francia", "ulus"}, 2400, 2)
}

func TestModes(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	for _, m := range []string{"regicide", "deathmatch", "empirewars", "sudden", "wonderrace", "defendwonder", "koth", "relic", "turbo", "battleroyale"} {
		runSim(t, m, "aruen_plain", []string{"england", "nihon", "mexica"}, 900, 1)
	}
	for _, mp := range []string{"irmos_grove", "peran_pools", "bashul_bay", "ormit_isles", "karmin_plain", "serban_shelf", "taneb_confluence", "eshren_bay"} {
		runSim(t, "random", mp, []string{"norse", "haedong"}, 600, 1)
	}
}

func TestCampaign(t *testing.T) {
	for ci := range campData {
		for mi := range campData[ci].Ms {
			m := buildMission(ci, mi)
			g := NewGame(m.Settings(1))
			for i := 0; i < 20*30; i++ {
				g.Update(0.05)
			}
			if mi == 0 {
				t.Logf("%s %s: ents=%d over=%v %q", campData[ci].Name, m.Title, len(g.Ents), g.Over, g.WinText)
			}
		}
	}
	for _, m := range []*Mission{} {
		g := NewGame(m.Settings(1))
		for i := 0; i < 20*60; i++ {
			g.Update(0.05)
		}
		t.Logf("%s: ents=%d over=%v %q", m.Title, len(g.Ents), g.Over, g.WinText)
	}
}

func TestAllCivs(t *testing.T) {
	for _, c := range GD.Civs {
		g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: 3, Players: []PlayerSetup{{CivKey: c.Key}, {CivKey: "england", Color: 1}}})
		for i := 0; i < 20*120; i++ {
			g.Update(0.05)
		}
		p := g.P[0]
		g.Cheat(0, "ninjalui")
		g.Cheat(0, "line tank")
		g.Cheat(0, "aegis")
		for i := 0; i < 20*60; i++ {
			g.Update(0.05)
		}
		_ = p
	}
}

func TestEveryCivAsAI(t *testing.T) {
	bad := 0
	for i, c := range GD.Civs {
		g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: int64(i + 1), Difficulty: 1,
			Players: []PlayerSetup{{CivKey: "england", Human: true}, {CivKey: c.Key, Color: 1}}})
		if g.P[1].Civ.Key != c.Key || g.P[1].AI == nil {
			t.Errorf("%s: not assigned to AI (got %s)", c.Key, g.P[1].Civ.Key)
		}
		for g.Time < 360 {
			g.Update(0.05)
		}
		v := g.count(1, func(e *Ent) bool { return e.IsVillager() })
		if v < 8 {
			bad++
			t.Errorf("%s AI stalled: %d villagers at 6min", c.Key, v)
		}
	}
	t.Logf("checked %d civs, %d stalled", len(GD.Civs), bad)
}

func TestGarrisonHerdWater(t *testing.T) {
	g := NewGame(Settings{Mode: "random", MapType: "bashul_bay", MapSize: 120, Seed: 5, Players: []PlayerSetup{{CivKey: "england", Human: true}, {CivKey: "francia", Color: 1}}})
	for i := 0; i < 20; i++ {
		g.Update(0.05)
	}
	sheep := g.count(0, func(e *Ent) bool { return e.IsHerd() })
	t.Logf("player0 sheep after start: %d", sheep)
	if sheep < 4 {
		t.Errorf("sheep near TC not converted: %d", sheep)
	}
	tc := g.townCenter(0)
	m := g.SpawnUnit(0, 74, tc.X+5, tc.Y+5)
	if !g.CmdGarrison(m, tc) {
		t.Fatal("cannot garrison militia into TC")
	}
	for i := 0; i < 200 && m.In == 0; i++ {
		g.Update(0.05)
	}
	if m.In != tc.ID {
		t.Errorf("militia did not enter TC (pos %.1f,%.1f ord %d)", m.X, m.Y, m.Ord)
	}
	if n := g.eject(tc, 0); n != 1 || m.In != 0 {
		t.Errorf("eject failed n=%d", n)
	}
	// 마을 종
	n := g.townBell(tc)
	for i := 0; i < 400; i++ {
		g.Update(0.05)
	}
	in := g.count(0, func(e *Ent) bool { return e.IsVillager() && e.In != 0 })
	t.Logf("town bell: ordered %d, inside %d", n, in)
	if in == 0 {
		t.Errorf("town bell garrisoned nobody")
	}
	g.allClear(0)
	// 땅 유닛을 바다로, 배를 땅으로 보내 본다
	var wx, wy, lx, ly int = -1, -1, -1, -1
	for y := 0; y < g.Map.H && wx < 0; y++ {
		for x := 0; x < g.Map.W; x++ {
			if g.Map.T[g.Map.I(x, y)] == TWater && wx < 0 {
				wx, wy = x, y
			}
		}
	}
	v := g.SpawnUnit(0, 74, tc.X+6, tc.Y+6)
	g.CmdMove(v, float64(wx)+0.5, float64(wy)+0.5)
	ship := g.SpawnUnit(0, 539, float64(wx)+0.5, float64(wy)+0.5)
	lx, ly = int(tc.X)+6, int(tc.Y)+6
	g.CmdMove(ship, float64(lx)+0.5, float64(ly)+0.5)
	for i := 0; i < 20*120; i++ {
		g.Update(0.05)
	}
	if g.Map.T[g.Map.I(int(v.X), int(v.Y))] == TWater {
		t.Errorf("land unit walked into deep water at %.1f,%.1f", v.X, v.Y)
	}
	if tt := g.Map.T[g.Map.I(int(ship.X), int(ship.Y))]; !tt.Water() {
		t.Errorf("ship left water: terrain %d at %.1f,%.1f", tt, ship.X, ship.Y)
	}
	// 수송선 태우고 내리기
	tr := g.SpawnUnit(0, 545, ship.X, ship.Y)
	a1 := g.SpawnUnit(0, 74, v.X, v.Y)
	g.CmdGarrison(a1, tr)
	for i := 0; i < 20*60 && a1.In == 0; i++ {
		g.Update(0.05)
	}
	t.Logf("boarded: %v (in=%d)", a1.In == tr.ID, a1.In)
	if a1.In == tr.ID {
		g.CmdUnload(tr, tc.X, tc.Y)
		for i := 0; i < 20*60 && a1.In != 0; i++ {
			g.Update(0.05)
		}
		t.Logf("unloaded: %v at %.1f,%.1f", a1.In == 0, a1.X, a1.Y)
	}
	// 양 잡기
	var s *Ent
	for _, e := range g.Ents {
		if e.IsHerd() && e.Owner == 0 && !e.Dead {
			s = e
		}
	}
	if s != nil {
		c := g.slaughter(s)
		t.Logf("slaughter -> carcass %v amount %.0f", c != nil, c.Amount)
	}
}

func TestSaveLoad(t *testing.T) {
	g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 120, Seed: 9, Difficulty: 2, Players: []PlayerSetup{{CivKey: "bengal", Human: true}, {CivKey: "francia", Color: 1}}})
	g.P[0].AI = newAI(g, g.P[0], 2)
	for g.Time < 1300 {
		g.Update(0.05)
	}
	tc := g.townCenter(0)
	v := g.SpawnUnit(0, 74, tc.X+5, tc.Y+5)
	g.CmdGarrison(v, tc)
	for i := 0; i < 200; i++ {
		g.Update(0.05)
	}
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name)
	l, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	cmp := func(what string, a, b interface{}) {
		if fmt.Sprint(a) != fmt.Sprint(b) {
			t.Errorf("%s: %v != %v", what, a, b)
		}
	}
	// Dead entities may remain until the next simulation sweep; saves omit them.
	live := 0
	for _, e := range g.Ents {
		if !e.Dead {
			live++
			if restored := l.byID[e.ID]; restored == nil || restored.Owner != e.Owner || restored.HP != e.HP {
				t.Errorf("entity %d not restored faithfully", e.ID)
			}
		}
	}
	cmp("live ents", live, len(l.Ents))
	cmp("time", g.Time, l.Time)
	for i := range g.P {
		a, b := g.P[i], l.P[i]
		cmp("age", a.Age, b.Age)
		cmp("res", a.Res, b.Res)
		cmp("techs", len(a.Techs), len(b.Techs))
		cmp("pop", a.Pop, b.Pop)
		// 유닛 능력치가 같은지(문명·기술 효과 복원)
		for _, uid := range []int{83, 4, 38, 74} {
			sa, sb := a.Stats(GD.Units[uid]), b.Stats(GD.Units[uid])
			if fmt.Sprintf("%.2f %.2f %.2f %.2f", sa.HP, sa.Atk, sa.MA, sa.Spd) != fmt.Sprintf("%.2f %.2f %.2f %.2f", sb.HP, sb.Atk, sb.MA, sb.Spd) {
				t.Errorf("p%d unit %d stats differ: %+v vs %+v", i, uid, *sa, *sb)
			}
		}
	}
	lv := l.byID[v.ID]
	if lv == nil || lv.In != tc.ID {
		t.Errorf("garrison not restored")
	}
	for i := 0; i < 20*120; i++ {
		l.Update(0.05)
	}
	t.Logf("saved %s, loaded and ran 2 more minutes: time %.0f ents %d", name, l.Time, len(l.Ents))
}

// 제자리 지키기: 사거리 밖의 적을 쫓지 않는다.
func TestStandGround(t *testing.T) {
	g := wallTestGame(t)
	a := g.SpawnUnit(0, 74, 40.5, 40.5)
	b := g.SpawnUnit(0, 74, 41.5, 45.5)
	b.Stand = true
	e := g.SpawnUnit(1, 74, 43.5, 42.0)
	e.St.Atk, e.St.Attacks = 0, nil
	for i := 0; i < 60; i++ {
		g.Update(0.05)
	}
	if math.Hypot(b.X-41.5, b.Y-45.5) > 0.6 {
		t.Fatalf("제자리 지키기 유닛이 움직였다 (%.1f,%.1f)", b.X, b.Y)
	}
	if math.Hypot(a.X-40.5, a.Y-40.5) < 1 {
		t.Fatalf("보통 유닛은 적을 쫓아가야 한다")
	}
}
