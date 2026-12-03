package main

import "testing"

// 고깃배가 어살을 짓고, 식량을 다 걷으면 고갈(없어지지 않음), 목재로 수리해 다시 쓴다.
func TestFishTrap(t *testing.T) {
	g := wallTestGame(t)
	p := g.P[0]
	p.Age = 1
	for y := 30; y < 66; y++ {
		for x := 42; x < 66; x++ {
			g.Map.T[g.Map.I(x, y)] = TWater
		}
	}
	g.rebuildGrid()
	p.Res = [4]float64{0, 1000, 0, 0}
	if ok, _ := g.CanBuildKind(p, BFishTrap); ok {
		t.Fatal("fish trap allowed without dock")
	}
	dock := g.PlaceBuilding(0, BDock, 42, 44, true)
	if dock == nil {
		t.Fatal("no dock")
	}
	p.Age = 0
	if ok, _ := g.CanBuildKind(p, BFishTrap); ok {
		t.Fatal("fish trap allowed before Feudal Age")
	}
	p.Age = 1
	if ok, why := g.CanBuildKind(p, BFishTrap); !ok {
		t.Fatalf("fish trap not buildable: %s", why)
	}
	if g.CanPlace(p, BFishTrap, 38, 44) {
		t.Fatal("fish trap allowed on land")
	}
	p.NoTrapRe = true // 이 시험은 손으로 수리하는 흐름을 본다
	ship := g.SpawnUnit(0, 13, 47.5, 47.5)
	trap := g.PlaceOrder(p, BFishTrap, 50, 46, []*Ent{ship})
	if trap == nil {
		t.Fatal("PlaceOrder fish trap failed")
	}
	if p.Res[RWood] != 900 {
		t.Errorf("wood %.0f after trap, want 900", p.Res[RWood])
	}
	if g.Map.Occ[g.Map.I(51, 47)] != 0 {
		t.Error("fish trap blocks water tiles")
	}
	runUntil(g, 120, func() bool { return trap.Built })
	if !trap.Built || trap.FoodLeft != trapFood {
		t.Fatalf("trap built=%v food=%.0f", trap.Built, trap.FoodLeft)
	}
	p.Eco.Instant = true
	food0 := p.Res[RFood]
	runUntil(g, 3000, func() bool { return trap.FoodLeft <= 0 })
	if trap.FoodLeft > 0 {
		t.Fatalf("trap not depleted: %.0f left (ship ord %d)", trap.FoodLeft, ship.Ord)
	}
	if trap.Dead {
		t.Fatal("depleted trap was destroyed")
	}
	runUntil(g, 60, func() bool { return ship.Carry == 0 && ship.Ord == OIdle })
	if got := p.Res[RFood] - food0; got < trapFood*0.95 {
		t.Errorf("food gathered %.0f, want about %.0f", got, trapFood)
	}
	if ship.Ord != OIdle {
		t.Errorf("fisher should rest at depleted trap, ord=%d", ship.Ord)
	}
	p.Eco.Instant = false
	// 수리: 목재 100, 절반부터 다시 짓고 나면 다시 고기를 잡는다
	if !g.RepairTrap(p, trap) {
		t.Fatal("repair failed")
	}
	if p.Res[RWood] != 800 || trap.Built || trap.Progress != trapRepairFrom {
		t.Errorf("after repair wood=%.0f built=%v progress=%.2f", p.Res[RWood], trap.Built, trap.Progress)
	}
	if g.RepairTrap(p, trap) {
		t.Error("double repair allowed")
	}
	g.CmdBuild(ship, trap)
	runUntil(g, 120, func() bool { return trap.Built })
	if !trap.Built || trap.FoodLeft != trapFood {
		t.Fatalf("repaired trap built=%v food=%.0f", trap.Built, trap.FoodLeft)
	}
	runUntil(g, 30, func() bool { return ship.Ord == OGather && ship.Tgt == trap.ID && trap.FoodLeft < trapFood })
	if trap.FoodLeft >= trapFood {
		t.Errorf("fisher did not resume fishing (ord %d tgt %d)", ship.Ord, ship.Tgt)
	}
	// 자동 수리
	trap.AutoRe = true
	p.Eco.Instant = true
	runUntil(g, 3000, func() bool { return !trap.Built })
	if trap.Built || p.Res[RWood] != 700 {
		t.Errorf("auto repair: built=%v wood=%.0f", trap.Built, p.Res[RWood])
	}
	// 무늬(고갈 모형) 그리기
	if m := buildingMeshV(BFishTrap, p.Civ, p.Color, 1, 1); len(m.Parts) == 0 {
		t.Error("empty depleted trap mesh")
	}
}
