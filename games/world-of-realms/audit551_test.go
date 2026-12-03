package main

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func emptyGround551(g *Game) {
	for _, e := range g.Ents {
		g.removeQuiet(e)
	}
	g.Ents = nil
	g.byID = map[int]*Ent{}
	for i := range g.Map.T {
		g.Map.T[i] = TGrass
		g.Map.Occ[i] = 0
		g.Map.Gate[i] = 0
	}
	for _, p := range g.P {
		p.AI = nil
		p.Pop = 0
		p.PopCap = 200
		p.PopMax = 200
		p.Res = [4]float64{1e6, 1e6, 1e6, 1e6}
		for i := range p.Explored {
			p.Explored[i] = true
		}
	}
	g.rebuildGrid()
}

func auditRows551(t *testing.T, name string, rows [][]string) {
	t.Helper()
	if dir := os.Getenv("REALMS_ACCESS_AUDIT"); dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		w := csv.NewWriter(f)
		w.WriteAll(rows)
		if w.Error() != nil {
			t.Fatal(w.Error())
		}
	}
}

// 원본 건설 허용·시대를 자원 지불이 포함된 실제 배치 명령과 대조한다.

func TestCumanWallRunsAndReload551(t *testing.T) {
	for i := 0; i < 55; i++ {
		mode := gameModes[i%len(gameModes)].Key
		sandbox := i%2 == 1
		// A stale AllTech=true in normal settings must not bypass the civilization tree.
		g := NewGame(Settings{Mode: mode, Sandbox: sandbox, AllTech: !sandbox, MapType: "aruen_plain", MapSize: 96, Seed: int64(551 + i), Players: []PlayerSetup{{CivKey: "kipchaks", Human: true}, {CivKey: "england"}}})
		emptyGround551(g)
		p := g.P[0]
		p.Age = 1 + i%3
		v := g.SpawnUnit(0, 83, 39.5, 40.5)
		before := p.Res
		if g.PlaceOrder(p, BWall, 40, 40, []*Ent{v}) != nil || g.PlaceWallLine(p, BWall, 40, 40, 46, 40, []*Ent{v}) != 0 || g.PlaceGateOrder(p, BGate, 40, 40, 0, []*Ent{v}) != nil || p.Res != before {
			t.Fatalf("Cuman stone wall/gate run %d mode%s", i, mode)
		}
		if g.PlaceWallLine(p, BPalisade, 40, 40, 46, 40, []*Ent{v}) != 7 {
			t.Fatal("legal Cuman palisade blocked")
		}
		if g.PlaceGateOrder(p, BPalGate, 42, 40, 0, []*Ent{v}) == nil {
			t.Fatal("legal Cuman palisade gate blocked")
		}
		file, err := SaveGameTo(g)
		if err != nil {
			t.Fatal(err)
		}
		r, err := LoadGameFrom(file)
		os.Remove(filepath.Join(saveDir(), file))
		if err != nil {
			t.Fatal(err)
		}
		if r.S.AllTech {
			t.Fatal("restriction lost on save resume")
		}
		if r.PlaceWallLine(r.P[0], BWall, 50, 50, 56, 50, nil) != 0 || r.PlaceGateOrder(r.P[0], BGate, 50, 50, 0, nil) != nil {
			t.Fatal("Cuman resumed save bypass")
		}
	}
	g := NewGame(Settings{Mode: "random", Sandbox: true, AllTech: true, MapType: "aruen_plain", MapSize: 96, Seed: 551, Players: []PlayerSetup{{CivKey: "kipchaks", Human: true}, {CivKey: "england"}}})
	emptyGround551(g)
	g.P[0].Age = 1
	if g.PlaceWallLine(g.P[0], BWall, 40, 40, 43, 40, nil) != 4 {
		t.Fatal("explicit unrestricted sandbox broken")
	}
	if g.PlaceGateOrder(g.P[0], BGate, 50, 50, 0, nil) == nil {
		t.Fatal("explicit unrestricted sandbox gate broken")
	}
	t.Log("55 independent engine sessions and 55 save resumes: Cuman stone walls/gates denied; palisades/gates accepted. Explicit unrestricted sandbox separately verified.")
}

func TestBuildingPrerequisitesAndHarbor551(t *testing.T) {
	g := accessGame55("sicily")
	emptyGround551(g)
	p := g.P[0]
	p.Age = 1
	g.PlaceBuilding(0, BTower, 30, 30, true)
	for _, k := range []BKind{BArchery, BStable} {
		if ok, why := g.CanBuildKind(p, k); !ok {
			t.Errorf("Donjon should satisfy Barracks: %v %s", k, why)
		}
	}
	g = accessGame55("angkor_realm")
	emptyGround551(g)
	p = g.P[0]
	p.Age = 2
	for _, k := range []BKind{BArchery, BStable, BMarket, BFarm, BSiege} {
		if ok, why := g.CanBuildKind(p, k); !ok {
			t.Errorf("angkor_realm prerequisite %v %s", k, why)
		}
	}
	if ok, _ := g.AgeReady(p); !ok {
		t.Fatal("angkor_realm age advance requires buildings")
	}
	g = accessGame55("england")
	emptyGround551(g)
	p = g.P[0]
	p.Age = 2
	if ok, _ := g.CanBuildKind(p, BUniversity); !ok {
		t.Fatal("University incorrectly requires Blacksmith")
	}
	if ok, _ := g.CanBuildKind(p, BSiege); ok {
		t.Fatal("Siege Workshop must require Blacksmith")
	}
	g = accessGame55("nusantara")
	p = g.P[0]
	if ok, why := g.CanBuildKind(p, BDock); !ok {
		t.Fatalf("nusantara Dark Age Dock unavailable: %s", why)
	}
	if civVariant(p.Civ, BDock) != 0 || buildingStats(p, BDock).Atk > 0 {
		t.Fatal("nusantara Harbor granted before Thalassocracy")
	}
	p.Age = 2
	g.researchDone(p, QItem{Tech: 624})
	if civVariant(p.Civ, BDock) != bHarbor || buildingStats(p, BDock).Atk <= 0 {
		t.Fatal("Thalassocracy failed to unlock Harbor")
	}
}

func TestFreshConfigExplicitOptIn551(t *testing.T) {
	path := configPath()
	old, err := os.ReadFile(path)
	if err == nil {
		defer os.WriteFile(path, old, 0644)
	} else {
		defer os.Remove(path)
	}
	b, _ := json.Marshal(Config{Sandbox: true, AllTech: true})
	if err = os.WriteFile(path, b, 0644); err != nil {
		t.Fatal(err)
	}
	if c := loadConfig(); !c.Sandbox || c.AllTech {
		t.Fatal("fresh launch inherited unrestricted technology setting")
	}
	g := NewGame(Settings{Mode: "random", Sandbox: true, AllTech: true, MapType: "aruen_plain", MapSize: 96, Seed: 551, Players: []PlayerSetup{{CivKey: "kipchaks", Human: true}, {CivKey: "england"}}})
	g.P[0].Age = 2
	file, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	r, err := LoadGameFrom(file)
	os.Remove(filepath.Join(saveDir(), file))
	if err != nil {
		t.Fatal(err)
	}
	if !r.S.AllTech {
		t.Fatal("explicit unrestricted save lost its chosen rules")
	}
	if ok, _ := r.CanBuildKind(r.P[0], BWall); !ok {
		t.Fatal("explicit unrestricted save did not retain wall access")
	}
}
