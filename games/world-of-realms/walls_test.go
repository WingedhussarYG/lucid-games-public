package main

import (
	"os"
	"path/filepath"
	"testing"
)

// 빈 땅을 만들고 성벽·성문·화포 망루 규칙을 확인한다.
func wallTestGame(t *testing.T) *Game {
	g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: 3,
		Players: []PlayerSetup{{CivKey: "reich", Human: true}, {CivKey: "francia", Color: 1}}})
	g.P[1].AI = nil
	for _, e := range g.Ents {
		if !e.Dead && int(e.X) >= 30 && int(e.X) < 66 && int(e.Y) >= 30 && int(e.Y) < 66 {
			g.removeQuiet(e)
		}
	}
	for y := 30; y < 66; y++ {
		for x := 30; x < 66; x++ {
			g.Map.T[g.Map.I(x, y)] = TGrass
		}
	}
	for _, p := range g.P {
		p.NoFog = true
		for i := range p.Explored {
			p.Explored[i] = true
		}
	}
	g.rebuildGrid()
	return g
}

func runUntil(g *Game, secs float64, done func() bool) {
	for t := 0.0; t < secs && !done(); t += 0.05 {
		g.Update(0.05)
	}
}

func TestWallsGates(t *testing.T) {
	g := wallTestGame(t)
	p0 := g.P[0]
	// 40..52 네모 울타리(목책), 남쪽(y=52) 가운데에 목책문
	ring := func(k BKind) {
		for i := 40; i <= 52; i++ {
			for _, pt := range []Pt{{i, 40}, {i, 52}, {40, i}, {52, i}} {
				if g.Map.Occ[g.Map.I(pt.X, pt.Y)] == 0 {
					g.PlaceBuilding(0, k, pt.X, pt.Y, true)
				}
			}
		}
	}
	ring(BPalisade)
	p0.Age = 1
	if !g.CanPlaceGate(p0, BPalGate, 45, 52, 0) {
		t.Fatal("cannot place gate over own palisade")
	}
	gate := g.PlaceGateOrder(p0, BPalGate, 45, 52, 0, nil)
	if gate == nil {
		t.Fatal("PlaceGateOrder failed")
	}
	gate.Built, gate.HP, gate.Progress = true, gate.St.HP, 1
	g.occupy(gate, true)
	g.rebuildGrid()
	if gate.fw() != 3 || gate.fh() != 1 {
		t.Errorf("gate footprint %dx%d", gate.fw(), gate.fh())
	}
	// 성벽 이음 모양
	var seg *Ent
	for _, e := range g.Ents {
		if !e.Dead && e.BK == BPalisade && int(e.X) == 42 && int(e.Y) == 40 {
			seg = e
		}
	}
	if seg == nil || g.wallMask(seg) != 1|4 {
		t.Errorf("wall mask wrong: %v", seg != nil && true)
	}
	// 1) 우리 편은 성문으로 나간다
	m := g.SpawnUnit(0, 74, 46.5, 46.5)
	g.CmdMove(m, 46.5, 58.5)
	runUntil(g, 40, func() bool { return m.Y > 57 })
	if m.Y < 57 {
		t.Errorf("own militia could not pass own gate (%.1f,%.1f)", m.X, m.Y)
	}
	// 2) 적은 성문으로 못 들어온다
	en := g.SpawnUnit(1, 74, 46.5, 58.5)
	g.Map.Who = 1
	g.CmdMove(en, 46.5, 46.5)
	g.Map.Who = -1
	runUntil(g, 30, func() bool { return false })
	if en.Y < 52 {
		t.Errorf("enemy walked through the gate (%.1f,%.1f)", en.X, en.Y)
	}
	// 3) 잠그면 우리 편도 못 지나간다
	g.ToggleGateLock(gate, true)
	g.CmdMove(m, 46.5, 46.5)
	runUntil(g, 30, func() bool { return m.Y < 52 })
	if m.Y < 52 {
		t.Errorf("own unit passed a locked gate")
	}
	g.ToggleGateLock(gate, false)
	// 4) 안쪽 주민을 노리는 적은 성벽을 부수고 들어온다
	vil := g.SpawnUnit(0, 83, 44.5, 44.5)
	vil.Ord = OIdle
	m.Dead = true
	for i := 0; i < 4; i++ {
		e := g.SpawnUnit(1, 77, 46.5+float64(i), 30.5) // 검병
		g.CmdAttack(e, vil)
	}
	broke := false
	runUntil(g, 180, func() bool {
		for _, e := range g.Ents {
			if e.Dead && e.BK == BPalisade && e.T == EBuilding && e.Owner == 0 && e.DeadT < 1e8 {
				broke = true
			}
		}
		return broke && vil.Dead
	})
	if !broke {
		t.Errorf("blocked attackers never attacked the wall")
	}
	t.Logf("wall breached=%v villager dead=%v", broke, vil.Dead)
}

func TestBombardAndUniversity(t *testing.T) {
	g := wallTestGame(t)
	p := g.P[0]
	if ok, why := g.CanBuildKind(p, BBombard); ok {
		t.Errorf("bombard tower buildable without tech (%s)", why)
	}
	g.quietAge(p, 3)
	for _, id := range []int{47, 64, 194, 608, 140, 380, 322} {
		p.Techs[id] = true
	}
	g.refreshStats(p)
	if ok, why := g.CanBuildKind(p, BBombard); !ok {
		t.Fatalf("bombard tower not buildable: %s", why)
	}
	bt := g.PlaceBuilding(0, BBombard, 48, 48, true)
	w := g.PlaceBuilding(0, BWall, 40, 40, true)
	tw := g.PlaceBuilding(0, BTower, 56, 56, true)
	if w.St.HP < 3000 {
		t.Errorf("fortified wall HP %.0f", w.St.HP)
	}
	if tw.St.MinR != 0 {
		t.Errorf("murder holes not applied: minr %.1f", tw.St.MinR)
	}
	base := buildingStats(&Player{Techs: map[int]bool{140: true}, Eco: p.Eco, Civ: p.Civ}, BTower)
	if tw.St.Atk != base.Atk+2 {
		t.Errorf("arrowslits: guard tower atk %.0f vs base %.0f", tw.St.Atk, base.Atk)
	}
	g.rebuildGrid()
	k := g.SpawnUnit(1, 38, 53.5, 49.5)
	k.Ord = OIdle
	hp := k.HP
	runUntil(g, 20, func() bool { return k.Dead })
	if !k.Dead && k.HP >= hp {
		t.Errorf("bombard tower did not hurt the knight (hp %.0f)", k.HP)
	}
	t.Logf("bombard tower atk %.0f, knight hp %.0f→%.0f dead=%v", bt.St.Atk, hp, k.HP, k.Dead)
}

func TestWallSaveLoad(t *testing.T) {
	g := wallTestGame(t)
	n := g.PlaceWallLine(g.P[0], BPalisade, 40, 45, 50, 45, nil)
	if n != 11 {
		t.Errorf("wall line placed %d, want 11", n)
	}
	gate := g.PlaceBuildingA(0, BPalGate, 40, 50, true, 1)
	g.ToggleGateLock(gate, true)
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	g2, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	i := g2.Map.I(40, 51)
	if g2.Map.Gate[i] != -1 || g2.Map.Occ[i] == 0 {
		t.Errorf("locked gate not restored: gate=%d occ=%d", g2.Map.Gate[i], g2.Map.Occ[i])
	}
	var gg *Ent
	for _, e := range g2.Ents {
		if e.BK == BPalGate && !e.Dead {
			gg = e
		}
	}
	if gg == nil || gg.fh() != 3 || !gg.Locked {
		t.Errorf("gate entity not restored")
	}
	os.Remove(filepath.Join(saveDir(), name))
}

func TestTrebuchet(t *testing.T) {
	g := wallTestGame(t)
	g.quietAge(g.P[0], 3)
	tr := g.SpawnUnit(0, 331, 35.5, 48.5)
	if !tr.Packed {
		t.Fatal("new trebuchet should be packed")
	}
	// 해체 상태로는 스스로 쏘지 않는다
	tgt := g.PlaceBuilding(1, BHouse, 46, 48, true)
	g.rebuildGrid()
	runUntil(g, 10, func() bool { return false })
	if tgt.HP < tgt.St.HP {
		t.Errorf("packed trebuchet attacked on its own")
	}
	// 설치 단추와 같은 동작
	tr.PackDir = 1
	runUntil(g, 3, func() bool { return false })
	if !tr.Packed {
		t.Errorf("unpacked too fast")
	}
	runUntil(g, 2, func() bool { return false })
	if tr.Packed {
		t.Errorf("did not unpack after ~4s")
	}
	// 설치한 채로 이동 명령: 해체 후 이동
	x0 := tr.X
	g.CmdMove(tr, 35.5, 40.5)
	runUntil(g, 2, func() bool { return false })
	if tr.Y != 48.5 || tr.X != x0 {
		t.Errorf("unpacked trebuchet moved before packing (%.1f,%.1f)", tr.X, tr.Y)
	}
	runUntil(g, 20, func() bool { return tr.Ord == OIdle })
	if !tr.Packed || tr.Y > 42 {
		t.Errorf("trebuchet did not pack and move (packed=%v y=%.1f)", tr.Packed, tr.Y)
	}
	// 공격 명령: 사거리 안이면 설치 후 공격
	g.CmdAttack(tr, tgt)
	runUntil(g, 40, func() bool { return tgt.HP < tgt.St.HP })
	if tgt.HP >= tgt.St.HP {
		t.Errorf("trebuchet never fired (packed=%v dir=%d)", tr.Packed, tr.PackDir)
	}
}

func TestRamGarrison(t *testing.T) {
	g := wallTestGame(t)
	g.quietAge(g.P[0], 2)
	ram := g.SpawnUnit(0, 1258, 48.5, 48.5)
	var inf []*Ent
	for i := 0; i < 6; i++ {
		inf = append(inf, g.SpawnUnit(0, 74, 44.5+float64(i), 44.5))
	}
	// 걸어 다니는 유닛(궁병 포함)은 타고, 말 탄 유닛은 못 탄다(4.7)
	arch := g.SpawnUnit(0, 4, 42.5, 42.5)
	if !g.canGarrison(arch, ram) {
		t.Errorf("archer not allowed into ram")
	}
	arch.Dead = true
	if kn := g.SpawnUnit(0, 38, 42.5, 43.5); g.canGarrison(kn, ram) {
		t.Errorf("knight allowed into ram")
	}
	base := g.unitSpeed(ram)
	for _, u := range inf {
		g.CmdGarrison(u, ram)
	}
	runUntil(g, 20, func() bool { return len(ram.Inside) >= 5 })
	if len(ram.Inside) != 5 {
		t.Fatalf("ram holds %d infantry, want 5", len(ram.Inside))
	}
	if sp := g.unitSpeed(ram); sp <= base*1.25 {
		t.Errorf("ram speed %.3f not increased from %.3f", sp, base)
	}
	g.kill(ram, 1)
	alive := 0
	for _, u := range inf[:5] {
		if !u.Dead && u.In == 0 {
			alive++
		}
	}
	t.Logf("ram speed %.2f→%.2f, survivors after ram destroyed %d", base, base*1.3, alive)
	if alive < 5 {
		t.Errorf("infantry died with the ram: %d alive", alive)
	}
}

// 주민이 건설을 끝내면 근처의 미완성 건물로 가서 마저 짓는다(4.9).
func TestVillagerContinuesToNearbyFoundation(t *testing.T) {
	g := wallTestGame(t)
	a := g.PlaceBuilding(0, BHouse, 44, 44, false)
	b := g.PlaceBuilding(0, BHouse, 48, 44, false)
	if a == nil || b == nil || a.Built || b.Built {
		t.Fatal("foundations not placed")
	}
	v := g.SpawnUnit(0, 83, 42.5, 44.5)
	g.CmdBuild(v, a)
	runUntil(g, 120, func() bool { return b.Built })
	if !a.Built || !b.Built {
		t.Fatalf("villager did not continue: a=%v b=%v ord=%d tgt=%d", a.Built, b.Built, v.Ord, v.Tgt)
	}
}
