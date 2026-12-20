package main

import "testing"

// 고대 문명끼리 컴퓨터 대전: 시대를 올리고 고대 유닛만 만들며, 화약 유닛은 없어야 한다.
func TestAncientSkirmish(t *testing.T) {
	keys := ancientKeys()
	for gi := 0; gi < len(keys); gi += 4 {
		var ps []PlayerSetup
		for k := 0; k < 4 && gi+k < len(keys); k++ {
			ps = append(ps, PlayerSetup{CivKey: keys[gi+k], Team: k + 1, Color: k})
		}
		if len(ps) < 2 {
			ps = append(ps, PlayerSetup{CivKey: keys[0], Team: 9, Color: 5})
		}
		g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 120, Difficulty: 2, Seed: int64(gi + 3), Players: ps, Ancient: true})
		for i := 0; i < 20*60*16; i++ { // 16분
			g.Update(0.05)
		}
		for _, p := range g.P {
			if p.Age < 1 {
				t.Errorf("%s: 16분 동안 농경 정착기에 오르지 못함", p.Civ.Name)
			}
			mil := 0
			for _, e := range g.Ents {
				if e.Dead || e.Owner != p.ID || e.T != EUnit || !e.IsMilitary() {
					continue
				}
				mil++
				if hasArmor(e.U, 23) {
					t.Errorf("%s: 화약 유닛 %s", p.Civ.Name, e.U.Name)
				}
				if p.Civ.Key != "roma" && !isAncientUnit(e.U.ID) && e.U.ID != 1258 && e.U.ID != 422 && e.U.ID != 545 && e.U.ID != 1942 {
					t.Errorf("%s: 고대 문명이 일반 유닛 %s(%d)을 가짐", p.Civ.Name, e.U.Name, e.U.ID)
				}
			}
			t.Logf("%s: 시대 %s, 군사 %d", p.Civ.Name, p.AgeName(p.Age), mil)
		}
	}
}

// 일반 문명은 '모든 기술'이어도 고대 전용 유닛을 갖지 않는다.
func TestStandardNoAncient(t *testing.T) {
	for _, c := range GD.Civs {
		if c.Ancient != AncientNone {
			continue
		}
		pc := playerCiv(c, true, false)
		for id := range pc.unitSet {
			if isAncientUnit(id) {
				t.Errorf("%s: 고대 유닛 %d", c.Name, id)
			}
		}
	}
	// 고대 문명의 계열은 모두 고대 유닛으로 채워진다
	for _, c := range GD.Civs {
		if c.Ancient != AncientOnly {
			continue
		}
		for _, l := range LinesFor(playerCiv(c, false, true)) {
			for _, tier := range l.Tiers {
				id := tier[0]
				assertAncientUnit(t, c.Key, id)
				// Commanders have separate campaign IDs outside the ancient troop range.
				if land, sea := commanderIDs(c); l.Hero && (id == land || id == sea) && c.HasUnit(id) {
					continue
				}
				if allowedLegacyAncient57(c, id) {
					continue
				}
				if !isAncientUnit(id) && id != 83 && id != 13 && id != 17 && id != 128 && id != 545 && id != 1258 && id != 422 && id != 90010 && id != 1942 {
					t.Errorf("%s: 계열 %s에 일반 유닛 %d", c.Name, l.Key, id)
				}
			}
		}
	}
}

// 고대 캠페인: 모든 세력이 고대 시대 이름·병종으로 나오고, 화약·중세 고유 유닛이 없다.
func TestAncientCampaignEra(t *testing.T) {
	for ci, c := range campData {
		if c.Cont != ancientCont {
			continue
		}
		for mi := range c.Ms {
			m := buildMission(ci, mi)
			if !m.Ancient {
				t.Fatalf("%s/%d: 고대 캠페인인데 고대 모드가 아니다", c.Name, mi)
			}
			g := NewGame(m.Settings(1))
			for _, p := range g.P {
				if p.Civ.Ancient == AncientNone {
					t.Errorf("%s/%s: %s 문명이 고대식으로 바뀌지 않았다", c.Name, m.Title, p.Civ.Key)
				}
				if p.AgeName(0) != ancientAges[0] {
					t.Errorf("%s/%s: %s 시대 이름이 고대식이 아니다", c.Name, m.Title, p.Civ.Key)
				}
				for _, e := range g.Ents {
					if e.Owner == p.ID && e.T == EUnit && hasArmor(e.U, 23) {
						t.Errorf("%s/%s: %s에 화약 유닛 %s", c.Name, m.Title, p.Civ.Key, e.U.Name)
					}
				}
			}
		}
	}
}

// 고대 문명 신전(수도원)에서 사제를 뽑을 수 있어야 한다(4.9 이전에는 생산 단추가 없었다).
func TestAncientTempleTrainsPriest(t *testing.T) {
	for _, c := range GD.Civs {
		if c.Ancient == AncientNone {
			continue
		}
		pc := playerCiv(c, false, true)
		ok := false
		for _, l := range LinesFor(pc) {
			if l.Key == "monk" && lineAtB(pc, l, BMonastery) {
				ok = true
			}
		}
		if !ok {
			t.Errorf("%s: 신전에 사제 생산 계열이 없다", c.Key)
		}
	}
}

func allowedLegacyAncient57(c *CivData, id int) bool {
	if !inString57(c.Key, "roma", "caowei", "shuhan", "dongwu") {
		return false
	}
	for _, u := range c.UU {
		if id == u.ID || id == u.Elite {
			return true
		}
	}
	return inInts([]int{1793, 1795, 1942, 1948, 1944, 1946, 2626, 2627, 2628, 546, 441, 1105, 548, 532}, id)
}
