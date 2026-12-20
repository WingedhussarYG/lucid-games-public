package main

import "testing"

// Compare the actual model vertices with pigment and material removed.
// These groups reproduce the land roster collisions, including missions.
func roleShape(t *testing.T, key string, id, anim int) [32]byte {
	t.Helper()
	c := GD.CivByKey[key]
	if c == nil || GD.Units[id] == nil {
		t.Fatalf("missing roster entry %s/%d", key, id)
	}
	m := unitMesh(GD.Units[id], c, playerColors[0], .6, anim, 2)
	checkMesh58(t, key, m)
	for _, p := range m.Parts {
		for i := range p.F {
			p.F[i].C = RGB{}
			p.F[i].M = MatFlat
		}
	}
	return modelDigest58(m)
}

func TestRoleAttireRoster(t *testing.T) {
	groups := []struct {
		civ string
		ids []int
	}{
		{"england", []int{38, 98000}},
		{"eastrome", []int{38, 98001}},
		{"zhongyuan", []int{6, 7}},
		{"zhongyuan", []int{448, 546}},
		{"gothia", []int{38, 98005}},
		{"nihon", []int{6, 7}},
		{"nihon", []int{448, 546}},
		{"nihon", []int{38, 98006}},
		{"ulus", []int{6, 7}},
		{"ulus", []int{11, 39, 9214}},
		{"ulus", []int{448, 546}},
		{"ulus", []int{38, 283, 98007}},
		{"eranshahr", []int{38, 98008}},
		{"reich", []int{38, 98010}},
		{"osman", []int{38, 98011}},
		{"hunnic", []int{38, 98014}},
		{"haedong", []int{6, 7}},
		{"haedong", []int{448, 546}},
		{"castile", []int{38, 98017}},
		{"tawantin", []int{93, 879}},
		{"tawantin", []int{6, 7}},
		{"hindsultan", []int{38, 98019}},
		{"comuni", []int{38, 98020}},
		{"hungary", []int{38, 98021}},
		{"slavia", []int{38, 98022}},
		{"maghreb", []int{38, 98023}},
		{"abyssinia", []int{38, 98024}},
		{"manden", []int{6, 7}},
		{"manden", []int{38, 98025}},
		{"portugal", []int{38, 98026}},
		{"irrawaddy", []int{38, 98027}},
		{"angkor_realm", []int{38, 98028}},
		{"nusantara", []int{6, 7}},
		{"nusantara", []int{38, 98029}},
		{"bulgaria", []int{38, 98031}},
		{"kipchaks", []int{38, 98032}},
		{"lithuania", []int{38, 98033}},
		{"timurid", []int{38, 98034}},
		{"burgundy", []int{38, 98035}},
		{"sicily", []int{38, 98036}},
		{"bohemia", []int{38, 98037}},
		{"poland", []int{38, 98038}},
		{"bengal", []int{6, 7}},
		{"bengal", []int{38, 98039}},
		{"tamil", []int{38, 98040}},
		{"rajput", []int{38, 98041}},
		{"armenia", []int{38, 98043}},
		{"georgia", []int{38, 98044}},
		{"jurchen_jin", []int{6, 7}},
		{"jurchen_jin", []int{448, 546}},
		{"jurchen_jin", []int{38, 283, 98045}},
		{"khitan_liao", []int{6, 7}},
		{"khitan_liao", []int{448, 546}},
		{"khitan_liao", []int{38, 283, 98046}},
		{"shuhan", []int{9206, 9208}},
		{"shuhan", []int{9211, 9212}},
		{"caowei", []int{9211, 9212}},
		{"caowei", []int{9219, 98048}},
		{"caowei", []int{9220, 9221}},
		{"dongwu", []int{1968, 9211, 9212}},
		{"dongwu", []int{9219, 98049}},
		{"arauco", []int{6, 7}},
		{"tupinamba", []int{6, 7}},
		{"denmark", []int{38, 98053}},
		{"heptarchy", []int{38, 98054}},
		{"rusnorse", []int{38, 98055}},
		{"achaemenid", []int{9206, 9250}},
		{"achaemenid", []int{9211, 9212}},
		{"achaemenid", []int{9219, 98056}},
		{"athens", []int{9206, 9252}},
		{"athens", []int{9219, 98057}},
		{"lakedaimon", []int{9219, 98058}},
		{"makedon", []int{9219, 98059}},
		{"thracia", []int{9219, 98060}},
		{"paurava", []int{9211, 9212}},
		{"paurava", []int{9219, 98061}},
		{"paurava", []int{9224, 9225, 9260}},
		{"ashur", []int{9211, 9212}},
		{"ashur", []int{9219, 98062}},
		{"babylon", []int{9211, 9212}},
		{"babylon", []int{9219, 98063}},
		{"babylon", []int{9224, 9225}},
		{"carthage", []int{9219, 98064}},
		{"carthage", []int{9224, 9225}},
		{"carthage", []int{9286, 9287}},
		{"gojoseon", []int{9211, 9212}},
		{"gojoseon", []int{9219, 98065}},
		{"gojoseon", []int{9290, 9291}},
		{"kemet", []int{9211, 9212}},
		{"kemet", []int{9219, 98066}},
		{"kemet", []int{9272, 9273}},
		{"hellas", []int{9219, 98067}},
		{"hatti", []int{9211, 9212}},
		{"hatti", []int{9219, 98068}},
		{"aulac", []int{9211, 9212}},
		{"aulac", []int{9219, 98069}},
		{"aulac", []int{9292, 9293}},
		{"knossos", []int{9211, 9212}},
		{"knossos", []int{9219, 98070}},
		{"palmyra", []int{9219, 98071}},
		{"phoenicia", []int{9211, 9212}},
		{"phoenicia", []int{9219, 98072}},
		{"phoenicia", []int{9224, 9225}},
		{"yinshang", []int{9211, 9212}},
		{"yinshang", []int{9219, 98073}},
		{"sumer", []int{9219, 98074}},
		{"sumer", []int{9278, 9279}},
		{"yamato_court", []int{9219, 98075}},
		{"goguryeo", []int{9211, 9212}},
		{"baekje", []int{9219, 98078}},
		{"silla", []int{9206, 9208}},
		{"silla", []int{9211, 9212}},
		{"silla", []int{9246, 9247}},
		{"gaels", []int{95120, 95123, 95124}},
		{"gaels", []int{95121, 95122}},
		{"zhongyuan", []int{4, 9211}},
		{"zhongyuan", []int{125, 9234}},
		{"zhongyuan", []int{95103, 95105, 95106, 95107, 95116, 95117}},
		{"gothia", []int{125, 9234}},
		{"nihon", []int{4, 9211}},
		{"ulus", []int{4, 9211}},
		{"ulus", []int{125, 9234}},
		{"caliphate", []int{95101, 95102}},
		{"norse", []int{95148, 95150}},
		{"norse", []int{95149, 95151}},
		{"haedong", []int{95111, 95113, 95114, 95115}},
		{"comuni", []int{125, 9234}},
		{"daiviet", []int{95109, 95110}},
		{"roma", []int{95136, 95138}},
		{"shuhan", []int{95139, 95142}},
		{"shuhan", []int{95140, 95146, 95147}},
		{"siam_realm", []int{95118, 95119}},
		{"goguryeo", []int{95125, 95126, 95127, 95129, 95130, 95132, 95143}},
		{"goguryeo", []int{95128, 95131}},
		{"silla", []int{95133, 95134}},
	}
	pairs := 0
	for _, g := range groups {
		pairs += len(g.ids) * (len(g.ids) - 1) / 2
		for anim := 0; anim <= 2; anim++ {
			seen := make(map[[32]byte]int)
			for _, id := range g.ids {
				shape := roleShape(t, g.civ, id, anim)
				if other, ok := seen[shape]; ok {
					t.Errorf("%s animation %d shares geometry %d and %d", g.civ, anim, id, other)
				}
				seen[shape] = id
			}
		}
	}
	t.Logf("checked %d land pairs in 3 poses", pairs)
}

// These five pairs already differed by material in the earlier build.
// Verify their equipment remains legible without faction colours.
func TestRoleAttireArmour(t *testing.T) {
	for _, g := range []struct {
		key  string
		a, b int
	}{
		{"achaemenid", aHorseArcher, aHeavyHorseArcher},
		{"hatti", aHorseArcher, aHeavyHorseArcher},
		{"achaemenid", aCamel, aCamel2},
		{"palmyra", aCamel, aCamel2},
		{"goguryeo", 9242, 9243},
	} {
		for pose := 0; pose < 3; pose++ {
			if roleShape(t, g.key, g.a, pose) == roleShape(t, g.key, g.b, pose) {
				t.Errorf("same armour shape %s %d/%d pose %d", g.key, g.a, g.b, pose)
			}
		}
	}
}

func TestRoleAttireRegional(t *testing.T) {
	distinct := func(id int, keys ...string) {
		seen := map[[32]byte]string{}
		for _, key := range keys {
			sig := roleShape(t, key, id, 1)
			if prev, ok := seen[sig]; ok {
				t.Errorf("identical %d geometry in %s and %s", id, prev, key)
			}
			seen[sig] = key
		}
	}
	for _, id := range []int{751, 752, 753} {
		distinct(id, "tawantin", "zipa")
	}
	for _, id := range []int{aClub, aAxe} {
		distinct(id, "shuhan", "caowei", "dongwu")
	}
	distinct(aPriest, "goguryeo", "baekje", "silla")
	var routes []string
	for _, c := range GD.Civs {
		if _, ok := roleRoutes[c.Key]; !ok {
			t.Errorf("missing cargo for %s", c.Key)
		}
		routes = append(routes, c.Key)
	}
	distinct(128, routes...)
}

func TestRoleAttireScale(t *testing.T) {
	for _, c := range GD.Civs {
		st := styleOf(c)
		for _, u := range GD.Units {
			if u == nil {
				continue
			}
			before := baseLook(u, st)
			l := before
			fitRoleAttire(u, st, &l, .5, 1)
			if before.Mount != l.Mount || before.Scale != l.Scale || before.Weapon != l.Weapon || before.WLen != l.WLen || before.Howdah != l.Howdah || sizeScale(l) != sizeScale(before) {
				t.Errorf("changed scale, mount or weapon in %s/%d", c.Key, u.ID)
			}
		}
	}
}

func TestRoleAttireFireArrow(t *testing.T) {
	c := GD.CivByKey["dongwu"]
	for _, id := range []int{aBowman, aImpBowman, 1968} {
		for _, a := range [][2]int{{0, 0}, {1, 2}, {2, 0}, {2, 1}, {2, 2}, {2, 3}} {
			m := unitMesh(GD.Units[id], c, playerColors[0], 0, a[0], a[1])
			glow := false
			for _, p := range m.Parts {
				for _, f := range p.F {
					glow = glow || f.Glow
				}
			}
			if glow != (id == 1968 && a[0] == 2 && a[1] == 2) {
				t.Errorf("wrong glow for %d pose %v", id, a)
			}
		}
	}
}

func TestRoleAttireMissionCargo(t *testing.T) {
	g := &Game{Script: &Mission{}}
	c := GD.CivByKey["goguryeo"]
	e := &Ent{U: GD.Units[128]}
	seen := map[[32]byte]string{}
	for _, it := range []struct {
		name    string
		variant fieldVariant
	}{
		{"", 0}, {"신성 피란 수레", roleRefugees}, {"승상의 운구 수레", roleLitter},
		{"스콘의 대관석 수레", roleStone}, {"철 소재 수레", roleIronLoad},
		{"성안의 사절", roleDispatch}, {"신성 군량 수레", roleProvisions},
	} {
		e.Label = it.name
		v := missionFreightVariant(g, e, 0)
		if v != it.variant {
			t.Fatalf("cargo for %q: got %d, want %d", it.name, v, it.variant)
		}
		sig := modelDigest58(fieldUnitMesh(e.U, c, playerColors[0], 0, 1, 2, v))
		if old, ok := seen[sig]; ok {
			t.Errorf("cargo shared by %q and %q", old, it.name)
		}
		seen[sig] = it.name
	}
	g.Script = nil
	if missionFreightVariant(g, e, 0) != 0 {
		t.Fatal("mission cargo leaked into normal game")
	}
}
