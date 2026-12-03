package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestGroundAttack58(t *testing.T) {
	for _, id := range []int{280, 550, 588, aStoneThrower, aCatapult, aHeavyCatapult, 331, 42, 1942} {
		g := buildGame572("england", 3)
		e := g.SpawnUnit(0, id, 23, 30.5)
		if !groundSiege58(e) {
			t.Fatalf("catapult %d not enabled", id)
		}
		// 3x3 나무와 주변 광산/외곽 나무. 착탄 범위 안의 나무만 제거한다.
		var trees []*Ent
		for y := 29; y <= 31; y++ {
			for x := 29; x <= 31; x++ {
				trees = append(trees, g.AddNature(NTree, x, y, 100))
				g.Map.T[g.Map.I(x, y)] = TForest
			}
		}
		outside := g.AddNature(NTree, 33, 30, 100)
		ore := g.AddNature(NGold, 30, 32, 200)
		if !g.CmdAttackGround58(e, 30.5, 30.5) {
			t.Fatal("ground command rejected")
		}
		runUntil(g, 30, func() bool { return len(g.Proj) > 0 })
		if len(g.Proj) != 1 {
			t.Fatalf("no projectile: unit %d", id)
		}
		shot := g.Proj[0]
		if trees[4].NK != NTree {
			t.Fatal("tree removed before impact")
		}
		// 비행 도중 사수가 사망해도 이미 발사한 돌은 정상 착탄한다.
		g.kill(e, -1)
		g.updateProjectiles(100)
		if trees[4].NK != NStump || outside.NK != NTree || ore.NK != NGold {
			t.Fatal("impact did not selectively cut trees")
		}
		for _, tree := range trees {
			if tree.NK == NStump {
				if tree.Amount != 0 || tree.Size != 0 || !g.Map.Passable(int(tree.X), int(tree.Y), false) {
					t.Fatal("stump still blocks movement")
				}
			}
		}
		if shot.Splash >= 1 { // 중심/상하좌우는 한 발의 범위에 포함된다.
			for _, i := range []int{1, 3, 4, 5, 7} {
				if trees[i].NK != NStump {
					t.Fatal("tree inside splash radius survived")
				}
			}
		}
	}
}

func TestGroundClearingBuildAndSave58(t *testing.T) {
	g := buildGame572("england", 3)
	e := g.SpawnUnit(0, 280, 24, 30)
	for y := 30; y < 32; y++ {
		for x := 30; x < 32; x++ {
			g.AddNature(NTree, x, y, 100)
			g.Map.T[g.Map.I(x, y)] = TForest
		}
	}
	if g.CanPlace(g.P[0], BHouse, 30, 30) {
		t.Fatal("uncut forest buildable")
	}
	g.CmdAttackGround58(e, 31, 31)
	runUntil(g, 30, func() bool { return len(g.Proj) > 0 })
	g.updateProjectiles(100)
	if !g.CanPlace(g.P[0], BHouse, 30, 30) {
		t.Fatal("cleared forest not buildable")
	}
	file, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	g, err = LoadGameFrom(file)
	DeleteSave(file)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, n := range g.Ents {
		if n.NK == NStump && n.T == ENature && !n.Dead {
			count++
		}
	}
	if count != 4 || !g.Map.Passable(30, 30, false) {
		t.Fatal("stumps/path lost across save")
	}
	e = g.E(e.ID)
	if e.Ord != OAttackGround || e.TgtX != 31 || e.TgtY != 31 {
		t.Fatal("ground order lost across save")
	}
	b := g.PlaceOrder(g.P[0], BHouse, 30, 30, nil)
	if b == nil {
		t.Fatal("construction rejected")
	}
	for _, n := range g.Ents {
		if n.NK == NStump && n.T == ENature && !n.Dead {
			t.Fatal("stump left inside building footprint")
		}
	}
	if g.CmdAttackGround58(g.SpawnUnit(0, 83, 20, 20), 31, 31) || g.CmdAttackGround58(e, -1, 20) {
		t.Fatal("invalid ground order accepted")
	}
}

func TestGroundAttackDamage58(t *testing.T) {
	g := buildGame572("england", 3)
	e := g.SpawnUnit(0, 280, 24, 30)
	foe := g.SpawnUnit(1, 83, 30.5, 30.5)
	foe.Stand = true
	g.rebuildGrid()
	g.CmdAttackGround58(e, 30.5, 30.5)
	g.attackGroundStep58(e, .1)
	before := foe.HP
	g.updateProjectiles(100)
	if foe.HP >= before {
		t.Fatal("ground shot only decorative, no damage")
	}
	if projKind(GD.Units[1003]) != 2 {
		t.Fatal("elite organ gun fires stone projectiles")
	}
}

func TestStumpMesh58(t *testing.T) {
	for v := 0; v < 3; v++ {
		im := renderModelCPU58(stumpMesh58(v), 120)
		if im.Bounds().Dx() < 10 || im.Bounds().Dy() < 10 {
			t.Fatal("empty stump mesh")
		}
		if dir := os.Getenv("REALMS_STUMP_RENDER58"); dir != "" {
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			f, err := os.Create(filepath.Join(dir, "stump.png"))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, im)
			f.Close()
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}
