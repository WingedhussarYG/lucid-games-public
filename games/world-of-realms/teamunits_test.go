package main

import "testing"

func lineAt(c *CivData, key string) (BKind, bool) {
	for _, l := range LinesFor(c) {
		if l.Key == key {
			return l.Bld, true
		}
	}
	return 0, false
}

func TestRegionalAndTeamUnits(t *testing.T) {
	for _, tc := range []struct {
		civ, key string
		bld      BKind
	}{{"maghreb", "lightjav", BArchery}, {"comuni", "contractfoot", BBarracks}, {"burgundy", "townpike", BBarracks},
		{"roma", "levy", BBarracks}, {"rajput", "camel", BStable}, {"zhongyuan", "firelancer", BBarracks},
		{"tawantin", "starmace", BBarracks}, {"caowei", "blacklacquer", BStable}, {"shuhan", "armrepeater", BArchery}, {"heptarchy", "axeguard", BBarracks}, {"francia", "mountedxbow", BArchery}} {
		b, ok := lineAt(GD.CivByKey[tc.civ], tc.key)
		if !ok || b != tc.bld {
			t.Errorf("%s %s line: ok=%v bld=%d want %d", tc.civ, tc.key, ok, b, tc.bld)
		}
	}
	// 고유 유닛이 성에도 중복으로 나오지 않는다
	for _, l := range LinesFor(GD.CivByKey["maghreb"]) {
		if l.Bld == BCastle && l.Tiers[0][0] == 1010 {
			t.Error("genitour still at castle")
		}
	}
	// 팀 보너스: 베르베르와 동맹인 프랑크는 경장 투창 기병, 적이면 없음
	g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: 5,
		Players: []PlayerSetup{{CivKey: "francia", Human: true, Team: 1}, {CivKey: "maghreb", Team: 1, Color: 1}, {CivKey: "comuni", Team: 2, Color: 2}}})
	fr := g.P[0]
	if _, ok := lineAt(fr.Civ, "lightjav"); !ok {
		t.Error("francia allied with maghreb lack genitour")
	}
	if _, ok := lineAt(fr.Civ, "contractfoot"); ok {
		t.Error("francia got condottiero from an enemy Italian")
	}
	if _, ok := lineAt(GD.CivByKey["francia"], "lightjav"); ok {
		t.Error("shared civ data was modified")
	}
	fr.Diplomacy[1], g.P[1].Diplomacy[0] = 0, 0
	g.refreshTeamUnits()
	if _, ok := lineAt(fr.Civ, "lightjav"); ok {
		t.Error("genitour stays after breaking alliance")
	}
	// 모든 기술
	g2 := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: 5, AllTech: true, Sandbox: true,
		Players: []PlayerSetup{{CivKey: "england", Human: true}, {CivKey: "haedong", Color: 1}}})
	br, ko := g2.P[0].Civ, g2.P[1].Civ
	for _, id := range []int{1132, 751, 329, 1370, 1010, 882, 1155, 588} {
		if !br.HasUnit(id) {
			t.Errorf("all-tech england lack unit %d", id)
		}
	}
	if br.HasUnit(73) || br.HasUnit(hwachaID) {
		t.Error("all-tech england got another civ's unique unit")
	}
	if ko.HasUnit(280) || !ko.HasUnit(hwachaID) {
		t.Error("all-tech haedong should keep hwacha instead of mangonel")
	}
}
