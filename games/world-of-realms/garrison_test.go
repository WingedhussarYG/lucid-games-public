package main

import "testing"

// 걸어 다니는 유닛(보병·궁병·투창병·화약 보병·주민·성직자 등)은 모두 중심 회당·탑·성에 들어간다.
func TestGarrisonFootUnits(t *testing.T) {
	g := pastureTestGame(t)
	p := g.P[0]
	g.quietAge(p, 3)
	tc := g.PlaceBuilding(0, BTownCenter, 36, 36, true)
	tw := g.PlaceBuilding(0, BTower, 50, 36, true)
	cs := g.PlaceBuilding(0, BCastle, 36, 50, true)
	ar := g.PlaceBuilding(0, BArchery, 52, 52, true)
	bk := g.PlaceBuilding(0, BBarracks, 44, 58, true)
	st := g.PlaceBuilding(0, BStable, 58, 44, true)
	mo := g.PlaceBuilding(0, BMonastery, 58, 58, true)
	g.rebuildGrid()
	ids := map[string]int{}
	for id, u := range GD.Units {
		switch u.Cat {
		case "infantry", "archer", "gunner", "villager", "monk":
			if _, ok := ids[u.Cat]; !ok || id < ids[u.Cat] {
				ids[u.Cat] = id
			}
		}
	}
	// 이름으로 꼭 볼 것: 궁병·투창병·쇠뇌병·주목 장궁대·물매병·핸드 캐넌
	for id, u := range GD.Units {
		switch u.Name {
		case "궁병", "투창병", "숙련 투창병", "쇠뇌병", "주목 장궁대", "물매병", "화승총병", "창병", "프랑시스카 전사":
			ids[u.Name] = id
		}
	}
	for name, id := range ids {
		for _, b := range []*Ent{tc, tw, cs, ar, bk, st, mo} {
			e := g.SpawnUnit(0, id, b.X-3, b.Y+1)
			if !g.CmdGarrison(e, b) {
				t.Errorf("%s(%d, %s) → %s: 주둔 명령 거부", name, id, GD.Units[id].Cat, b.BK.Data().Name)
				e.Dead = true
				continue
			}
			for i := 0; i < 400 && e.In == 0; i++ {
				g.Update(0.05)
			}
			if e.In != b.ID {
				t.Errorf("%s(%d) → %s: 들어가지 못함(위치 %.1f,%.1f 명령 %d)", name, id, b.BK.Data().Name, e.X, e.Y, e.Ord)
			}
			g.eject(b, 0)
			e.Dead = true
		}
	}
	// 말 탄 유닛은 기본 규칙대로(중심 회당 ×, 기마 훈련장 ○), 수레는 건물에 못 들어간다
	kn := g.SpawnUnit(0, 38, 40, 40)
	if g.canGarrison(kn, tc) || !g.canGarrison(kn, st) {
		t.Errorf("기사 주둔 규칙이 바뀜(중심 회당 %v, 기마 훈련장 %v)", g.canGarrison(kn, tc), g.canGarrison(kn, st))
	}
	if cart := g.SpawnUnit(0, 128, 40, 41); g.canGarrison(cart, tc) {
		t.Error("상단 수레가 중심 회당에 들어감")
	}
	// 충차: 궁병도 탄다
	ram := g.SpawnUnit(0, 1258, 40, 44)
	if a := g.SpawnUnit(0, 4, 40, 45); !g.canGarrison(a, ram) {
		t.Error("궁병이 충차에 못 탐")
	}
}

// 성에 걸어 다니는 유닛을 주둔시키면 화살이 하나씩 는다(기병은 늘지 않는다).
func TestGarrisonAddsArrows(t *testing.T) {
	g := wallTestGame(t)
	c := g.PlaceBuilding(0, BCastle, 44, 44, true)
	base := g.baseArrows(c)
	if base != 5+g.P[0].Eco.CastleArrows {
		t.Fatalf("castle base arrows %d", base)
	}
	for i := 0; i < 3; i++ {
		u := g.SpawnUnit(0, 4, 42, 42) // 궁수
		g.enter(u, c)
	}
	k := g.SpawnUnit(0, 38, 42, 42) // 기사
	g.enter(k, c)
	if n := g.garrisonedArrows(c); n != 3 {
		t.Fatalf("garrisoned arrows = %d, want 3 (cavalry must not count)", n)
	}
}
