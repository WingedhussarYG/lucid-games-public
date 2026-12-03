package main

import (
	"math"
	"testing"
)

func pastureTestGame(t *testing.T) *Game {
	g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: 3,
		Players: []PlayerSetup{{CivKey: "khitan_liao", Human: true}, {CivKey: "francia", Color: 1}}})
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
	}
	g.rebuildGrid()
	return g
}

// 요나라: 경작지 대신 목장(4칸, 나무 110, 가축 3마리×115, 목동 두 명). 다 먹으면 다시 채운다.
func TestPasture(t *testing.T) {
	g := pastureTestGame(t)
	p := g.P[0]
	if ok, _ := g.CanBuildKind(p, BFarm); ok {
		t.Fatal("khitan_liao can build farms")
	}
	if farmKindOf(p) != BPasture || farmKindOf(g.P[1]) != BFarm {
		t.Fatal("farmKindOf wrong")
	}
	if c := p.BldCost(BPasture); c.W != 110 {
		t.Errorf("pasture cost %+v", c)
	}
	g.PlaceBuilding(0, BMill, 40, 40, true)
	if ok, why := g.CanBuildKind(p, BPasture); !ok {
		t.Fatalf("pasture not buildable: %s", why)
	}
	p.Res = [4]float64{0, 1000, 0, 0}
	pa := g.PlaceBuilding(0, BPasture, 44, 44, true)
	if pa == nil || pa.Size != 4 || pa.St.HP != 560 {
		t.Fatalf("pasture size/hp wrong: %+v", pa)
	}
	if pa.FoodLeft != 3*pastureAnimal {
		t.Errorf("food %.0f, want %.0f", pa.FoodLeft, 3*pastureAnimal)
	}
	if g.CanPlace(p, BPasture, 46, 46) {
		t.Error("overlapping pasture allowed")
	}
	// 목동 둘은 함께, 셋째는 자리가 없다
	v1 := g.SpawnUnit(0, 83, 43.5, 43.5)
	v2 := g.SpawnUnit(0, 83, 43.5, 44.5)
	v3 := g.SpawnUnit(0, 83, 43.5, 45.5)
	g.CmdGather(v1, pa)
	g.CmdGather(v2, pa)
	if g.fieldFree(pa, v3) {
		t.Error("third herder has a free slot")
	}
	food0 := pa.FoodLeft
	runUntil(g, 30, func() bool { return false })
	used := food0 - pa.FoodLeft
	want := herderRate * 2 * 20 // 걷는 시간을 빼고 대략
	if used < want*0.6 {
		t.Errorf("two herders gathered %.0f in 30s, want > %.0f", used, want*0.6)
	}
	if math.Abs(herderRate/farmRate-1.03) > 0.001 {
		t.Error("herder rate")
	}
	// 기술: 가축 +1 +2 +3
	for _, id := range []int{techDomestic, techPastoralism, techTranshum} {
		if !p.Civ.HasTech(id) {
			t.Fatalf("missing tech %d", id)
		}
		techByID[id].Apply(g, p)
	}
	if p.Civ.HasTech(14) {
		t.Error("khitan_liao still have Horse Collar")
	}
	if got := fieldFood(p, BPasture); got != 9*pastureAnimal {
		t.Errorf("full upgraded pasture food %.0f", got)
	}
	// 다 먹으면 나무 110으로 다시 채운다(가축 9마리)
	p.Res[RWood] = 500
	pa.FoodLeft = 0.01
	runUntil(g, 10, func() bool { return pa.FoodLeft > 100 })
	if pa.Dead || pa.FoodLeft < 9*pastureAnimal-50 || p.Res[RWood] > 500-110+1 {
		t.Errorf("reseed: dead=%v food=%.0f wood=%.0f", pa.Dead, pa.FoodLeft, p.Res[RWood])
	}
	if pastureAnimals(pa) != 9 {
		t.Errorf("animals %d", pastureAnimals(pa))
	}
}

// 컴퓨터 요나라는 목장을 짓고 경작지는 짓지 않는다.
func TestPastureAI(t *testing.T) {
	g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 120, Seed: 11, Difficulty: 2,
		Players: []PlayerSetup{{CivKey: "khitan_liao", Color: 0}, {CivKey: "francia", Color: 1}}})
	// 사냥감·열매를 없애 밭을 지을 수밖에 없게 한다
	for _, e := range g.Ents {
		if !e.Dead && e.T == ENature && (e.NK == NBerry || e.NK == NDeer || e.NK == NSheep || e.NK == NBoar) || e.IsHerd() {
			g.removeQuiet(e)
		}
	}
	for pid := 0; pid < 2; pid++ {
		g.P[pid].Res[1] += 400
		tc := g.townCenter(pid)
		g.placeNear(pid, BMill, int(tc.X)+2, int(tc.Y)+2, 5, 9, true)
	}
	runUntil(g, 600, func() bool { return false })
	pastures, farms := 0, 0
	for _, e := range g.Ents {
		if e.Dead || e.T != EBuilding || e.Owner != 0 {
			continue
		}
		switch e.BK {
		case BPasture:
			pastures++
		case BFarm:
			farms++
		}
	}
	frank := 0
	for _, e := range g.Ents {
		if !e.Dead && e.T == EBuilding && e.Owner == 1 && e.BK == BFarm {
			frank++
		}
	}
	if pastures == 0 || farms > 0 || frank == 0 {
		t.Logf("franks farms %d", frank)
		t.Errorf("Khitan AI: %d pastures, %d farms", pastures, farms)
	}
}
