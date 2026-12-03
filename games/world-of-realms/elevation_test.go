package main

import "testing"

// 높은 산: 봉우리 칸은 아무도 못 지나가고, 높은 곳에서 치면 +25%, 낮은 곳에서 치면 -25%
func TestPeaksAndElevation(t *testing.T) {
	s := Settings{Mode: "random", MapType: "hares_shelf", MapSize: 144, Difficulty: 1, Seed: 7}
	for i := 0; i < 2; i++ {
		s.Players = append(s.Players, PlayerSetup{CivKey: "england", Team: 1 + i, Color: i})
	}
	g := NewGame(s)
	var peak *Ent
	n := 0
	for _, e := range g.Ents {
		if e.T == ENature && e.NK == NPeak {
			n++
			peak = e
		}
	}
	if n < 50 {
		t.Fatalf("산길 지도의 봉우리가 너무 적다: %d", n)
	}
	x, y := int(peak.X), int(peak.Y)
	if g.Map.Passable(x, y, false) || g.Map.Passable(x, y, true) {
		t.Fatal("봉우리 칸을 지나갈 수 있다")
	}
	if g.Map.HgtAt(x, y) < 200 {
		t.Fatalf("봉우리 칸 높이가 낮다: %d", g.Map.HgtAt(x, y))
	}
	// 봉우리는 캐거나 부술 수 없다
	g.dealDamage(0, 0, &Stats{Atk: 999}, peak, 1)
	if peak.NK != NPeak || peak.Dead {
		t.Fatal("봉우리가 부서졌다")
	}
	// 높은 곳 보너스
	var a, b *Ent
	for _, e := range g.Ents {
		if e.T == EUnit && e.Owner == 0 && a == nil {
			a = e
		} else if e.T == EUnit && e.Owner == 1 && b == nil {
			b = e
		}
	}
	ia, ib := g.Map.I(int(a.CX()), int(a.CY())), g.Map.I(int(b.CX()), int(b.CY()))
	g.Map.Hgt[ia], g.Map.Hgt[ib] = 160, 100
	if v := g.hgtBonus(a.ID, b); v != 1.25 {
		t.Fatalf("높은 곳 보너스 %v", v)
	}
	if v := g.hgtBonus(b.ID, a); v != 0.75 {
		t.Fatalf("낮은 곳 벌점 %v", v)
	}
	g.Map.Hgt[ib] = 150
	if v := g.hgtBonus(a.ID, b); v != 1 {
		t.Fatalf("높이 차가 작으면 보너스 없음: %v", v)
	}
}
