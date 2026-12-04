package main

import (
	"fmt"
	"math"
	"testing"
)

// 되살린 일반 게임 지도: 지도 × 씨앗 × 크기 × 인원으로 만들어 보고
// 시작 위치가 땅으로 이어지는지, 시작 자원이 고른지 확인한다.
func TestRestoredMapsGeneration(t *testing.T) {
	var civs []string
	for _, c := range GD.Civs {
		if c.Ancient != AncientOnly && len(civs) < 8 {
			civs = append(civs, c.Key)
		}
	}
	type combo struct{ np, size int }
	combos := []combo{{2, 96}, {2, 120}, {3, 120}, {4, 144}, {6, 168}, {8, 200}}
	seeds := []int64{3, 17, 101}
	if testing.Short() {
		combos, seeds = combos[:4], seeds[:1]
	}
	games, maps := 0, 0
	worst := map[string]float64{}
	for _, d := range mapDefs {
		if d.Legacy || d.Mask != nil || d.Key == "randomreal" {
			continue
		}
		maps++
		for _, cb := range combos {
			for _, seed := range seeds {
				s := Settings{Mode: "random", MapType: d.Key, MapSize: cb.size, Difficulty: 1, Seed: seed}
				for i := 0; i < cb.np; i++ {
					s.Players = append(s.Players, PlayerSetup{CivKey: civs[i], Team: 1 + i%2, Color: i})
				}
				g := NewGame(s)
				games++
				def := mapDefOf(g.Map.Kind)
				id := fmt.Sprintf("%s(%s) seed %d size %d players %d", d.Key, def.Key, seed, cb.size, cb.np)
				if def.Legacy || def.Key != g.Map.Kind {
					t.Errorf("%s: resolved to a hidden or unknown map", id)
				}
				tcs := make([]*Ent, cb.np)
				units := make([]int, cb.np)
				for _, e := range g.Ents {
					if e.Owner >= 0 && e.Owner < cb.np {
						if e.T == EBuilding && e.BK == BTownCenter {
							tcs[e.Owner] = e
						}
						if e.T == EUnit && e.IsVillager() {
							units[e.Owner]++
						}
					}
				}
				for i := 0; i < cb.np; i++ {
					if units[i] < 3 {
						t.Errorf("%s: player %d starts with %d settlers", id, i, units[i])
					}
					if !def.Nomad && tcs[i] == nil {
						t.Errorf("%s: player %d has no town hall", id, i)
					}
				}
				if def.Nomad || t.Failed() && tcs[0] == nil {
					continue
				}
				// 시작 위치 사이의 땅길
				if !def.Naval && !def.NoLink {
					reach := landReach(g, int(tcs[0].X)+2, int(tcs[0].Y)+5)
					for _, tc := range tcs[1:] {
						ok := false
						for dy := -2; dy <= 5 && !ok; dy++ {
							for dx := -2; dx <= 5 && !ok; dx++ {
								x, y := int(tc.X)+dx, int(tc.Y)+dy
								ok = g.Map.In(x, y) && reach[g.Map.I(x, y)]
							}
						}
						if !ok {
							t.Errorf("%s: start of player %d is not connected by land", id, tc.Owner)
						}
					}
				}
				// 시작 자원: 중심 회당에서 26칸 안의 금·석재·열매·나무
				type res struct{ gold, stone, food, wood float64 }
				rs := make([]res, cb.np)
				for _, e := range g.Ents {
					if e.T != ENature || e.Dead {
						continue
					}
					for i, tc := range tcs {
						if math.Hypot(e.X-tc.CX(), e.Y-tc.CY()) > 26 {
							continue
						}
						switch e.NK {
						case NGold:
							rs[i].gold += e.Amount
						case NStone:
							rs[i].stone += e.Amount
						case NBerry, NDeer, NBoar, NSheep:
							rs[i].food += e.Amount
						case NTree:
							rs[i].wood += e.Amount
						}
					}
				}
				for _, k := range []struct {
					name string
					get  func(r res) float64
					min  float64
				}{{"gold", func(r res) float64 { return r.gold }, 800}, {"stone", func(r res) float64 { return r.stone }, 350},
					{"food", func(r res) float64 { return r.food }, 500}, {"wood", func(r res) float64 { return r.wood }, 5000}} {
					lo, hi := math.Inf(1), 0.0
					for _, r := range rs {
						lo, hi = math.Min(lo, k.get(r)), math.Max(hi, k.get(r))
					}
					if lo < k.min {
						t.Errorf("%s: a player has only %.0f %s near the start", id, lo, k.name)
					}
					if lo > 0 {
						key := d.Key + " " + k.name
						worst[key] = math.Max(worst[key], hi/lo)
						// 숲은 잡음으로 생겨 양이 크게 다르다: 나무는 넉넉한지만 본다
						if k.name != "wood" && hi/lo > 2.5 {
							t.Errorf("%s: %s near starts ranges %.0f..%.0f", id, k.name, lo, hi)
						}
					}
				}
			}
		}
	}
	top, topK := 0.0, ""
	for k, v := range worst {
		if v > top {
			top, topK = v, k
		}
	}
	t.Logf("%d maps, %d games generated; widest start-resource ratio %.2f (%s)", maps, games, top, topK)
}

// 이전 공개판 지도는 고르기 목록에서 빠지지만, 저장 파일과 캠페인을 위해 열쇠와 생성기가 남아 있다.
func TestPreviousPublicMapsStillResolve(t *testing.T) {
	pick := map[string]bool{}
	for _, m := range mapPickTypes {
		pick[m.Key] = true
		if mapDefOf(m.Key).Legacy {
			t.Errorf("%s offered in the picker", m.Key)
		}
	}
	std := 0
	for _, d := range mapDefs {
		if !d.Legacy && d.Mask == nil {
			std++
		}
	}
	if std != 48 || len(mapPickTypes) != std+28 {
		t.Errorf("%d generated maps and %d picker entries", std, len(mapPickTypes))
	}
	for _, m := range publicLandforms {
		d := mapDefOf(m.key)
		if d.Key != m.key || !d.Legacy || d.Shape == nil || pick[m.key] || mapName(m.key) != m.name {
			t.Errorf("previous map %s does not resolve as before", m.key)
		}
	}
	// 같은 씨앗이면 이전 지도는 여전히 같은 지형을 만든다(저장된 판의 재현과 캠페인 배치)
	for _, k := range []string{"aruen_plain", "levas_bay", "irmos_grove"} {
		mk := func() *Game {
			return NewGame(Settings{Mode: "random", MapType: k, MapSize: 96, Seed: 5, Players: []PlayerSetup{{CivKey: GD.Civs[0].Key}, {CivKey: GD.Civs[1].Key, Color: 1}}})
		}
		a, b := mk(), mk()
		if a.Map.Kind != k || fmt.Sprint(a.Map.T) != fmt.Sprint(b.Map.T) {
			t.Errorf("%s: generation changed or unstable", k)
		}
	}
	// 캠페인 임무의 지도는 모두 그대로 찾아진다
	n := 0
	for ci, c := range campData {
		for mi := range c.Ms {
			s := buildMission(ci, mi).Settings(1)
			if d := mapDefOf(s.MapType); d.Key != s.MapType {
				t.Errorf("campaign %s mission %d: map %q not found", c.Name, mi, s.MapType)
			}
			n++
		}
	}
	// 이전 지도에서 저장한 판을 불러올 수 있다
	g := NewGame(Settings{Mode: "random", MapType: "karmin_plain", MapSize: 96, Seed: 8, Players: []PlayerSetup{{CivKey: GD.Civs[0].Key, Human: true}, {CivKey: GD.Civs[1].Key, Color: 1}}})
	for g.Time < 30 {
		g.Update(0.05)
	}
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name)
	l, err := LoadGameFrom(name)
	if err != nil || l.Map.Kind != "karmin_plain" || len(l.Ents) == 0 {
		t.Fatalf("save on a previous map did not load: %v", err)
	}
	if resolveMapKey("randommap", l.rng) == "" {
		t.Error("random map")
	}
	for i := 0; i < 200; i++ {
		for _, k := range []string{"randommap", "randomwater", "randomreal"} {
			if d := mapDefOf(resolveMapKey(k, g.rng)); d.Legacy {
				t.Fatalf("%s picked hidden map %s", k, d.Key)
			}
		}
	}
	t.Logf("%d previous maps kept hidden, %d campaign missions resolve, picker has %d entries", len(publicLandforms), n, len(mapPickTypes))
}
