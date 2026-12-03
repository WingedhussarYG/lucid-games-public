package main

import "testing"

func TestHwachaAndMangonel(t *testing.T) {
	line := func(civ string) []int {
		for _, l := range LinesFor(GD.CivByKey[civ]) {
			if l.Key == "stonecart" && l.Bld == BSiege {
				var ids []int
				for _, tr := range l.Tiers {
					ids = append(ids, tr[0])
				}
				return ids
			}
		}
		return nil
	}
	for _, c := range GD.Civs {
		if _, era := eraLines60[c.Key]; era {
			continue // 6.0.0: 위·촉·오는 고대 투석기 계열
		}
		ids := line(c.Key)
		if len(ids) == 0 {
			t.Errorf("%s has no mangonel/hwacha line", c.Key)
			continue
		}
		if isEastAsian(c) != (ids[0] == hwachaID) {
			t.Errorf("%s mangonel line %v (east asian=%v)", c.Key, ids, isEastAsian(c))
		}
	}
	if ids := line("haedong"); len(ids) != 2 || ids[1] != heavyHwachaID {
		t.Errorf("haedong line %v", ids)
	}
	if ids := line("england"); ids[0] != 280 || ids[1] != 550 {
		t.Errorf("england line %v", ids)
	}
	// 일제 사격
	g := wallTestGame(t)
	g.P[0].Civ = GD.CivByKey["haedong"]
	h := g.SpawnUnit(0, hwachaID, 40.5, 40.5)
	if h.St.ExtraProj != 7 {
		t.Fatalf("hwacha volley %d", h.St.ExtraProj+1)
	}
	var foes []*Ent
	for i := 0; i < 6; i++ {
		foes = append(foes, g.SpawnUnit(1, 74, 45.5+float64(i%3)*0.4, 40.5+float64(i/3)*0.4))
	}
	for _, f := range foes {
		f.Ord = OIdle
	}
	g.CmdAttack(h, foes[0])
	hp0 := 0.0
	for _, f := range foes {
		hp0 += f.HP
	}
	runUntil(g, 2, func() bool { return len(g.Proj) >= 8 })
	if len(g.Proj) < 8 {
		t.Fatalf("volley launched %d rockets", len(g.Proj))
	}
	runUntil(g, 4, func() bool { return false })
	hp1 := 0.0
	for _, f := range foes {
		if !f.Dead {
			hp1 += f.HP
		}
	}
	if hp1 >= hp0 {
		t.Errorf("rockets did no damage (%.0f -> %.0f)", hp0, hp1)
	}
	if m := unitMesh(GD.Units[heavyHwachaID], GD.CivByKey["haedong"], playerColors[0], 0, 2, 2); len(m.Parts) == 0 {
		t.Error("empty hwacha mesh")
	}
}
