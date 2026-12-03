package main

import "testing"

func TestBarnAllCivs58(t *testing.T) {
	for _, c := range GD.Civs {
		t.Run(c.Key, func(t *testing.T) {
			g := buildGame572(c.Key, 0)
			p := g.P[0]
			if ok, _ := g.CanBuildKind(p, BNursery); ok {
				t.Fatal("barn without mill")
			}
			mill := g.PlaceBuilding(0, BMill, 25, 25, false)
			if ok, _ := g.CanBuildKind(p, BNursery); ok {
				t.Fatal("unfinished mill unlocked barn")
			}
			completeBuilding572(t, g, mill)
			b := g.PlaceOrder(p, BNursery, 35, 35, nil)
			if b == nil || b.fw() != 3 || b.fh() != 3 {
				t.Fatal("3x3 barn unavailable")
			}
			completeBuilding572(t, g, b)
			p.Pop, p.PopCap = 10, 10 // 가축은 인구를 차지하지 않는다.
			before := p.Res[RFood]
			if !g.CmdTrain(p, b, sheepUnitID, false) {
				t.Fatal("manual livestock production unavailable")
			}
			g.updateBuilding(b, 31)
			near57(t, before-p.Res[RFood], 100)
			if len(b.Inside) != 1 {
				t.Fatal("trained livestock not housed")
			}
			before = p.Res[RFood]
			g.barnTick58(b, 60)
			near57(t, p.Res[RFood]-before, 30.6)
			for i := 1; i < 15; i++ {
				u := g.SpawnUnit(0, sheepUnitID, 34.5, 35.5)
				if !g.CmdGarrison(u, b) {
					t.Fatal("barn rejected livestock")
				}
				g.garrisonStep(u, 1)
			}
			if len(b.Inside) != 15 {
				t.Fatalf("garrison path did not fill barn: %d", len(b.Inside))
			}
			extra := g.SpawnUnit(0, sheepUnitID, 34.5, 35.5)
			if g.CmdGarrison(extra, b) {
				t.Fatal("capacity exceeded")
			}
			v := g.SpawnUnit(0, 83, 34, 35)
			if g.CmdGarrison(v, b) {
				t.Fatal("villager accepted by barn")
			}
			before = p.Res[RFood]
			n := len(g.Ents)
			g.barnTick58(b, 600)
			near57(t, p.Res[RFood]-before, 306)
			if len(g.Ents) != n || len(b.Inside) != 15 {
				t.Fatal("automatic breeding")
			}
			ids := append([]int(nil), b.Inside...)
			g.kill(b, -1)
			for _, id := range ids {
				u := g.E(id)
				if u == nil || u.In != 0 {
					t.Fatal("livestock lost on destruction")
				}
			}
			g.removeQuiet(v)
			// 해방된 가축 가까이에 상대만 있으면 정상 포획 규칙이 적용된다.
			u := g.E(ids[0])
			g.SpawnUnit(1, 83, u.X, u.Y)
			g.rebuildGrid()
			g.updateHerds()
			if u.Owner != 1 {
				t.Fatal("released livestock not capturable")
			}
		})
	}
}

func TestSiegeRepair58(t *testing.T) {
	g := buildGame572("england", 3)
	p := g.P[0]
	v := g.SpawnUnit(0, 83, 30, 30)
	for _, id := range []int{1258, 280, 331, 1942, 1004, 1006, 1744, 1746, 1904, 1907} {
		u := GD.Units[id]
		if u == nil || u.Cat != "siege" {
			continue
		}
		s := g.SpawnUnit(0, id, 30.5, 30)
		s.HP = s.St.HP * .5
		before := p.Res
		if !g.CmdRepairSiege58(v, s) {
			t.Fatalf("repair rejected %s", u.Name)
		}
		g.repairSiegeStep58(v, 10000)
		near57(t, s.HP, s.St.HP)
		cost := p.UnitCost(u).Scale(.25).Arr()
		for r := range before {
			near57(t, before[r]-p.Res[r], cost[r])
		}
		if v.Ord != OIdle {
			t.Fatal("repair did not stop at full HP")
		}
		g.removeQuiet(s)
	}
	s := g.SpawnUnit(0, 1258, 30.5, 30)
	s.HP = 1
	p.Res = [4]float64{}
	g.CmdRepairSiege58(v, s)
	g.repairSiegeStep58(v, 10)
	near57(t, s.HP, 1)
	s.Owner = 1
	if g.CmdRepairSiege58(v, s) {
		t.Fatal("enemy repair accepted")
	}
	p.Diplomacy = []int{1, 1}
	if !g.CmdRepairSiege58(v, s) {
		t.Fatal("ally repair rejected")
	}
	p.Diplomacy = []int{1, 0}
	g.repairSiegeStep58(v, 1)
	if v.Ord != OIdle {
		t.Fatal("repair continued after alliance ended")
	}
	if g.CmdRepairSiege58(v, g.SpawnUnit(0, 74, 30.5, 30)) {
		t.Fatal("infantry repair accepted")
	}
}

func TestAncientFortressTraction58(t *testing.T) {
	n := 0
	for _, c := range GD.Civs {
		if c.Ancient == AncientNone {
			continue
		}
		n++
		g := buildGame572(c.Key, 2)
		p := g.P[0]
		b := g.PlaceBuilding(0, BCastle, 25, 25, true)
		if g.CmdTrain(p, b, tractionTreb58, false) {
			t.Fatal("traction trebuchet unlocked before Iron Age")
		}
		g.researchDone(p, QItem{Tech: 103})
		if !g.CmdTrain(p, b, tractionTreb58, false) {
			t.Fatalf("%s fortress cannot train traction trebuchet", c.Key)
		}
		g.updateBuilding(b, 10000)
		if g.count(0, func(e *Ent) bool { return e.T == EUnit && e.U.ID == tractionTreb58 }) != 1 {
			t.Fatal("traction trebuchet did not spawn")
		}
	}
	if n != 27 { // 6.0.0: 고구려·백제·신라 추가
		t.Fatalf("expected 27 ancient civilizations, got %d", n)
	}
}

func TestThreeKingdomHeroRetraining58(t *testing.T) {
	for _, key := range []string{"caowei", "shuhan", "dongwu"} {
		g := buildGame572(key, 3)
		p := g.P[0]
		b := g.PlaceBuilding(0, BCastle, 20, 20, true)
		b2 := g.PlaceBuilding(0, BCastle, 30, 20, true)
		n := 0
		for _, l := range LinesFor(p.Civ) {
			if !l.Hero {
				continue
			}
			n++
			uid := p.LineUnit(l)
			p.HeroMade[uid] = true // 이전 버전에서 이미 사망한 영웅의 저장 상태.
			if !g.CmdTrain(p, b, uid, false) {
				t.Fatalf("%s hero unavailable: %d", key, uid)
			}
			if g.CmdTrain(p, b2, uid, true) {
				t.Fatal("duplicate queue accepted")
			}
			g.updateBuilding(b, 10000)
			if g.CmdTrain(p, b2, uid, true) {
				t.Fatal("living duplicate accepted")
			}
			for _, e := range g.Ents {
				if e.T == EUnit && e.U.ID == uid && e.Alive() {
					g.kill(e, -1)
				}
			}
			if !g.CmdTrain(p, b2, uid, true) {
				t.Fatal("dead hero cannot be retrained")
			}
			g.CancelQueue(p, b2, 0)
			if !g.CmdTrain(p, b, uid, true) {
				t.Fatal("cancelled hero unavailable")
			}
			g.CancelQueue(p, b, 0)
		}
		if n == 0 {
			t.Fatalf("%s hero not in production lines", key)
		}
	}
}

func TestBarnSave58(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	g := buildGame572("caowei", 3)
	b := g.PlaceBuilding(0, BNursery, 30, 30, true)
	u := g.SpawnUnit(0, sheepUnitID, 29, 30)
	g.enter(u, b)
	if !g.CmdTrain(g.P[0], b, sheepUnitID, false) {
		t.Fatal("queue failed")
	}
	f, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	g, err = LoadGameFrom(f)
	if err != nil {
		t.Fatal(err)
	}
	b = g.E(b.ID)
	if b == nil || len(b.Inside) != 1 || len(b.BQueue) != 1 {
		t.Fatal("barn save lost contents")
	}
	before := g.P[0].Res[RFood]
	g.barnTick58(b, 60)
	near57(t, g.P[0].Res[RFood]-before, 30.6)
}
