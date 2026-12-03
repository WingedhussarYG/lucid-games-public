package main

import (
	"fmt"
	"strconv"
	"testing"
)

// 자원·지형만 시험용으로 준비한다. 기술과 선행 건물은 실제 명령으로 해금한다.
func buildGame572(key string, age int) *Game {
	g := wallGame571(key, age)
	emptyGround551(g)
	g.S.Sandbox = true // 빈 상대 진영 때문에 시험이 승리로 종료되는 것만 방지한다.
	g.PlaceBuilding(0, BTownCenter, 2, 2, true)
	for _, k := range []BKind{BDock, BFishTrap} {
		x, y := buildSpot572(k)
		for dy := 0; dy < 3; dy++ {
			for dx := 0; dx < 3; dx++ {
				g.Map.T[g.Map.I(x+dx, y+dy)] = TWater
			}
		}
	}
	return g
}

func buildSpot572(k BKind) (int, int) { return 8 + int(k)%7*12, 12 + int(k)/7*12 }

func buildingEligible572(p *Player, k BKind) bool {
	if !p.Civ.HasBuilding(bdefs[k].DataID) || p.Age < buildingAge55(p.Civ, k) || k == BHouse && p.Eco.NoHouses {
		return false
	}
	return k != BTownCenter || p.Age >= 2 || p.Civ.Key == "kipchaks" && p.Age == 1
}

func buildCommand572(g *Game, k BKind) *Ent {
	x, y := buildSpot572(k)
	if isGateK(k) {
		return g.PlaceGateOrder(g.P[0], k, x, y, 0, nil)
	}
	if k == BWall || k == BPalisade {
		if g.PlaceWallLine(g.P[0], k, x, y, x, y, nil) == 0 {
			return nil
		}
		return g.byID[int(g.Map.Occ[g.Map.I(x, y)])]
	}
	return g.PlaceOrder(g.P[0], k, x, y, nil)
}

func completeBuilding572(t *testing.T, g *Game, b *Ent) {
	t.Helper()
	uid := 83
	if b.BK == BFishTrap {
		uid = 13
	}
	v := g.SpawnUnit(0, uid, b.X-.2, b.Y+.5)
	g.CmdBuild(v, b)
	g.buildStep(v, 100000) // 건설 완료 경로까지 실행하며 대기 시간만 압축한다.
	if !b.Built {
		t.Fatalf("builder could not finish %s", bldNameFor(g.P[0], b.BK))
	}
	g.removeQuiet(v)
}

// 선행 조건을 미리 true로 조작하지 않고, 건설→연구→건설 순서를 끝까지 따라간다.
func completeBuildOrder572(t *testing.T, g *Game) map[BKind]bool {
	t.Helper()
	p := g.P[0]
	built := map[BKind]bool{}
	for pass := 0; pass < 30; pass++ {
		progress := false
		for k := BKind(0); k < NumBKinds; k++ {
			if built[k] || !buildingEligible572(p, k) {
				continue
			}
			before := p.Res
			if b := buildCommand572(g, k); b != nil {
				completeBuilding572(t, g, b)
				built[k], progress = true, true
			} else if p.Res != before {
				t.Fatalf("rejected construction charged resources: %v", k)
			}
		}
		for _, b := range append([]*Ent(nil), g.Ents...) {
			if !ownsProduction55(p, b) {
				continue
			}
			for _, o := range g.TechOptions(p, b) {
				if !o.OK || o.ID <= 0 || o.ID >= 101 && o.ID <= 103 {
					continue
				}
				if !g.CmdResearch(p, b, o) {
					t.Fatalf("enabled research command rejected: %d", o.ID)
				}
				g.updateBuilding(b, 100000)
				if !p.Techs[o.ID] {
					t.Fatalf("research did not complete: %d", o.ID)
				}
				progress = true
			}
		}
		if !progress {
			return built
		}
	}
	t.Fatal("building/research dependencies did not converge")
	return built
}

func TestBuildingOrders572(t *testing.T) {
	rows := [][]string{{"civilization", "start_age", "building", "initial_ready", "initial_reason", "eventually_buildable", "built"}}
	checks, researchChecks := 0, 0
	// 건물별 선행 조건의 독립 목록. 기본 망루·성벽은 별도 해금 구매가 없어야 한다.
	prereqs := map[BKind]BKind{BFarm: BMill, BMarket: BMill, BPasture: BMill, BNursery: BMill,
		BArchery: BBarracks, BStable: BBarracks, BSiege: BBlacksmith, BFishTrap: BDock, BCaravanserai: BMarket}
	for _, civ := range GD.Civs {
		for age := 0; age < 4; age++ {
			t.Run(fmt.Sprintf("%s/age%d", civ.Key, age), func(t *testing.T) {
				g := buildGame572(civ.Key, age)
				p := g.P[0]
				initial, reasons := map[BKind]bool{}, map[BKind]string{}
				for k := BKind(0); k < NumBKinds; k++ {
					_, prerequisite := prereqs[k]
					want := buildingEligible572(p, k) && !prerequisite && (k != BBombard || p.Techs[64])
					ok, why := g.CanBuildKind(p, k)
					initial[k], reasons[k] = ok, why
					if ok != want {
						t.Errorf("initial %s ready=%v want=%v: %s", bldNameFor(p, k), ok, want, why)
					}
				}
				built := completeBuildOrder572(t, g)
				for k := BKind(0); k < NumBKinds; k++ {
					want := buildingEligible572(p, k)
					if built[k] != want {
						_, why := g.CanBuildKind(p, k)
						t.Errorf("unreachable %s: built=%v want=%v reason=%s", bldNameFor(p, k), built[k], want, why)
					}
					rows = append(rows, []string{civ.Key, strconv.Itoa(age), bldNameFor(p, k), strconv.FormatBool(initial[k]), reasons[k], strconv.FormatBool(want), strconv.FormatBool(built[k])})
					checks++
				}
				for _, d := range techDefs {
					if p.Civ.HasTech(d.ID) && p.Age >= researchAge55(p, d) {
						researchChecks++
						if !p.Techs[d.ID] {
							t.Errorf("unreachable research %d (%s), building=%v prerequisite=%d", d.ID, techNameFor(p, d.ID), d.Bld, d.Req)
						}
					}
				}
			})
		}
	}
	auditRows551(t, "building-orders572.csv", rows)
	t.Logf("%d civilizations × 4 ages × %d buildings = %d building paths; %d research paths", len(GD.Civs), NumBKinds, checks, researchChecks)
}

func TestBuildingAgeProgression572(t *testing.T) {
	for _, c := range GD.Civs {
		t.Run(c.Key, func(t *testing.T) {
			g := buildGame572(c.Key, 0)
			p := g.P[0]
			for age := 0; age < 3; age++ {
				// 같은 맵에서 이전 시대의 건물·기술을 유지하고 다음 시대의 건설 순서를 잇는다.
				completeBuildOrder572(t, g)
				var tc *Ent
				for _, e := range g.Ents {
					if e.BK == BTownCenter && ownsProduction55(p, e) {
						tc = e
						break
					}
				}
				if !g.CmdResearch(p, tc, TechOpt{ID: ageTechs[age]}) {
					_, why := g.AgeReady(p)
					t.Fatalf("age %d progression blocked: %s", age, why)
				}
				g.updateBuilding(tc, 100000)
				if p.Age != age+1 {
					t.Fatal("age research did not complete")
				}
			}
		})
	}
}

func TestTownCenterRebuild572(t *testing.T) {
	for _, c := range GD.Civs {
		for age := 0; age < 4; age++ {
			g := wallGame571(c.Key, age)
			emptyGround551(g)
			if g.PlaceOrder(g.P[0], BTownCenter, 20, 20, nil) == nil {
				_, why := g.CanBuildKind(g.P[0], BTownCenter)
				t.Errorf("%s age%d cannot rebuild its only town centre: %s", c.Key, age, why)
			}
		}
	}
}

func TestBuildMenusCoverAllBuildings572(t *testing.T) {
	for _, c := range GD.Civs {
		g := wallGame571(c.Key, 3)
		p := g.P[0]
		menu := map[BKind]bool{BFishTrap: true} // 어살은 고깃배 명령 메뉴에 있다.
		for _, list := range [][]BKind{ecoBuildMenu, milBuildMenu} {
			for _, k := range list {
				if k == BFarm {
					k = farmKindOf(p)
				}
				menu[k] = true
			}
		}
		for k := BKind(0); k < NumBKinds; k++ {
			if p.Civ.HasBuilding(bdefs[k].DataID) && !menu[k] {
				t.Errorf("%s buildable kind %v missing from command menus", c.Key, k)
			}
		}
	}
}

func TestTowerUpgradeAndSave572(t *testing.T) {
	g := buildGame572("kemet", 3)
	p := g.P[0]
	tower := buildCommand572(g, BTower)
	if tower == nil {
		t.Fatal("late start cannot build its basic tower")
	}
	completeBuilding572(t, g, tower)
	near57(t, tower.St.HP, 125)
	granary := buildCommand572(g, BMill)
	completeBuilding572(t, g, granary)
	for step, id := range []int{96012, 96015} {
		if !g.CmdResearch(p, granary, TechOpt{ID: id}) {
			t.Fatalf("tower upgrade %d unavailable", id)
		}
		g.updateBuilding(granary, 100000)
		near57(t, tower.St.HP, []float64{185, 240}[step])
		near57(t, tower.St.HP, buildingStats(p, BTower).HP)
	}
	before := p.Res
	if g.CmdResearch(p, granary, TechOpt{ID: 96002}) || p.Res != before {
		t.Fatal("ballista tower bypassed Ballistics or charged a rejected order")
	}
	academy := buildCommand572(g, BUniversity)
	completeBuilding572(t, g, academy)
	if !g.CmdResearch(p, academy, TechOpt{ID: 96106}) {
		t.Fatal("Ballistics unavailable")
	}
	g.updateBuilding(academy, 100000)
	if !g.CmdResearch(p, granary, TechOpt{ID: 96002}) {
		t.Fatal("ballista tower still blocked after Ballistics")
	}
	g.updateBuilding(granary, 100000)
	near57(t, tower.St.Atk, 18)
	near57(t, tower.St.Atk, buildingStats(p, BTower).Atk)
	for _, queued := range []bool{false, true} {
		g = buildGame572("kemet", 3)
		p = g.P[0]
		before = p.Res
		granary = buildCommand572(g, BMill)
		completeBuilding572(t, g, granary)
		before = p.Res
		for _, id := range []int{96011, 96016} {
			delete(p.Techs, id)
			if queued {
				cost := Cost{F: 50}
				p.Pay(cost)
				granary.BQueue = append(granary.BQueue, QItem{Tech: id, Cost: cost, Prog: .5})
				p.Busy[id] = true
			}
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
			if !p.Techs[96011] || !p.Techs[96016] || p.Busy[96011] || p.Busy[96016] || p.Res != before || len(g.byID[granary.ID].BQueue) != 0 {
				t.Fatalf("legacy defence unlock repair failed: queued=%v round=%d", queued, round)
			}
		}
	}
}

func TestTownCenterExpansionLimits572(t *testing.T) {
	for _, tc := range []struct {
		key     string
		age     int
		mode    string
		allowed bool
	}{{"kemet", 0, "random", false}, {"kemet", 1, "random", false},
		{"kemet", 2, "random", true}, {"england", 1, "random", false},
		{"kipchaks", 1, "random", true}, {"england", 3, "sudden", false}} {
		g := buildGame572(tc.key, tc.age)
		g.S.Mode = tc.mode
		if (buildCommand572(g, BTownCenter) != nil) != tc.allowed {
			t.Errorf("%s age%d mode=%s expansion limit changed", tc.key, tc.age, tc.mode)
		}
		if tc.key == "kipchaks" && g.PlaceOrder(g.P[0], BTownCenter, 70, 70, nil) != nil {
			t.Error("kipchaks allowed a third Feudal town centre")
		}
	}
}
