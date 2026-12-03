package main

import (
	"fmt"
	"testing"
)

func wallGame571(key string, age int) *Game {
	ancient := GD.CivByKey[key].Ancient != AncientNone
	opponent := "england"
	if ancient {
		opponent = "ashur"
	}
	return NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96,
		Ancient: ancient, StartAge: age, Seed: 571,
		Players: []PlayerSetup{{CivKey: key, Human: true}, {CivKey: opponent, Team: 2, Color: 1}}})
}

// 새 게임의 실제 배치 명령으로 고대·중세 모든 문명과 네 시작 시대를 검사한다.
func TestWallStartAges571(t *testing.T) {
	checks := 0
	for _, civ := range GD.Civs {
		for age := 0; age < 4; age++ {
			t.Run(fmt.Sprintf("%s/age%d", civ.Key, age), func(t *testing.T) {
				g := wallGame571(civ.Key, age)
				emptyGround551(g)
				p := g.P[0]
				for i, kind := range []BKind{BPalisade, BPalGate, BWall, BGate} {
					want := civ.HasBuilding(bdefs[kind].DataID) && (i < 2 || age >= 1)
					before := p.Res
					x, y := 30+i*8, 40
					placed := false
					if isGateK(kind) {
						placed = g.PlaceGateOrder(p, kind, x, y, 0, nil) != nil
					} else {
						placed = g.PlaceWallLine(p, kind, x, y, x, y, nil) == 1
					}
					if placed != want {
						_, why := g.CanBuildKind(p, kind)
						t.Errorf("kind=%v placed=%v want=%v reason=%s", kind, placed, want, why)
					}
					if !placed && before != p.Res {
						t.Errorf("rejected construction charged resources: %v", kind)
					}
					checks++
				}
				if civ.Ancient != AncientNone && (p.Techs[96013] || p.Techs[96014]) {
					t.Fatal("late start granted a paid wall upgrade")
				}
			})
		}
	}
	t.Logf("%d civilizations, %d construction commands", len(GD.Civs), checks)
}

func TestAncientWallProgression571(t *testing.T) {
	g := wallGame571("kemet", 0)
	emptyGround551(g)
	g.S.Sandbox = true // 빈 시험 맵에서 승패 종료만 막으며 모든 기술은 열지 않는다.
	p := g.P[0]
	if p.Techs[96011] {
		t.Fatal("Stone Age unlocked stone walls")
	}
	g.researchDone(p, QItem{Tech: 101})
	if !p.Techs[96011] {
		t.Fatal("Tool Age did not unlock basic stone walls")
	}
	g.researchDone(p, QItem{Tech: 102})
	g.researchDone(p, QItem{Tech: 103})
	granary := g.PlaceBuilding(0, BMill, 20, 20, true)
	wallBuilder := g.SpawnUnit(0, 83, 39, 40)
	gateBuilder := g.SpawnUnit(0, 83, 49, 40)
	if g.PlaceWallLine(p, BWall, 40, 40, 40, 40, []*Ent{wallBuilder}) != 1 {
		t.Fatal("basic wall construction failed")
	}
	wall := g.byID[int(g.Map.Occ[g.Map.I(40, 40)])]
	gate := g.PlaceGateOrder(p, BGate, 50, 40, 0, []*Ent{gateBuilder})
	if wall == nil || gate == nil {
		t.Fatal("basic wall/gate missing")
	}
	runUntil(g, 180, func() bool { return wall.Built && gate.Built })
	if !wall.Built || !gate.Built {
		t.Fatal("villagers did not complete wall/gate")
	}
	near57(t, wall.St.HP, 200)
	near57(t, gate.St.HP, 200)
	// 이미 지은 방어 시설과 새로 짓는 방어 시설에 같은 강화가 적용돼야 한다.
	for step, id := range []int{96013, 96014} {
		if !g.CmdResearch(p, granary, TechOpt{ID: id}) {
			t.Fatalf("wall upgrade %d rejected", id)
		}
		runUntil(g, 180, func() bool { return p.Techs[id] })
		if !p.Techs[id] {
			t.Fatalf("wall upgrade %d did not complete", id)
		}
		wantHP := float64(300 + step*100)
		near57(t, wall.St.HP, wantHP)
		near57(t, gate.St.HP, wantHP)
		near57(t, buildingStats(p, BWall).HP, wantHP)
		near57(t, buildingStats(p, BGate).HP, wantHP)
	}
	for _, key := range []string{"yamato_court", "carthage"} {
		g = wallGame571(key, 3)
		p = g.P[0]
		granary = g.PlaceBuilding(0, BMill, 30, 30, true)
		if g.CmdResearch(p, granary, TechOpt{ID: 96014}) {
			t.Fatalf("%s gained forbidden large wall upgrade", key)
		}
	}
}

// 기존 저장의 미해금 상태와 유료 연구 예약을 복구하고 중복 환급을 막는다.
func TestAncientWallSaveRepair571(t *testing.T) {
	for _, queued := range []bool{false, true} {
		t.Run(fmt.Sprintf("queued=%v", queued), func(t *testing.T) {
			g := wallGame571("kemet", 3)
			p := g.P[0]
			delete(p.Techs, 96011)
			before := p.Res
			granary := g.PlaceBuilding(0, BMill, 30, 30, true)
			if queued {
				cost := Cost{F: 50}
				if !p.Pay(cost) {
					t.Fatal("cannot prepare legacy paid research")
				}
				granary.BQueue = append(granary.BQueue, QItem{Tech: 96011, Cost: cost})
				p.Busy[96011] = true
			}
			for round := 0; round < 2; round++ {
				file, err := SaveGameTo(g)
				if err != nil {
					t.Fatal(err)
				}
				g, err = LoadGameFrom(file)
				DeleteSave(file)
				if err != nil {
					t.Fatal(err)
				}
				p = g.P[0]
				if !p.Techs[96011] || p.Busy[96011] || p.Res != before || len(g.byID[granary.ID].BQueue) != 0 {
					t.Fatalf("round %d: unlock=%v busy=%v resources=%v want=%v", round, p.Techs[96011], p.Busy[96011], p.Res, before)
				}
				for _, kind := range []BKind{BWall, BGate} {
					if ok, why := g.CanBuildKind(p, kind); !ok {
						t.Fatalf("loaded wall/gate blocked: %s", why)
					}
				}
			}
		})
	}
}

func TestMedievalWallRestrictions571(t *testing.T) {
	for _, key := range []string{"gothia", "kipchaks"} {
		g := wallGame571(key, 3)
		emptyGround551(g)
		for _, kind := range []BKind{BWall, BGate} {
			if ok, _ := g.CanBuildKind(g.P[0], kind); ok {
				t.Fatalf("%s gained forbidden stone defence %v", key, kind)
			}
		}
	}
	g := wallGame571("england", 3)
	emptyGround551(g)
	g.S.Sandbox = true
	p := g.P[0]
	if g.PlaceWallLine(p, BWall, 40, 40, 40, 40, nil) != 1 {
		t.Fatal("medieval wall construction failed")
	}
	gate := g.PlaceGateOrder(p, BGate, 50, 40, 0, nil)
	if gate == nil {
		t.Fatal("medieval gate construction failed")
	}
	baseHP := gate.St.HP
	uni := g.PlaceBuilding(0, BUniversity, 20, 20, true)
	if !g.CmdResearch(p, uni, TechOpt{ID: 194}) {
		t.Fatal("fortified wall upgrade rejected")
	}
	runUntil(g, 180, func() bool { return p.Techs[194] })
	if !p.Techs[194] || gate.St.HP <= baseHP {
		t.Fatal("fortified wall upgrade did not strengthen gate")
	}
	near57(t, gate.St.HP, buildingStats(p, BGate).HP)
}
