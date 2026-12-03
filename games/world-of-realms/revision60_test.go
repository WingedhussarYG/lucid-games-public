package main

import "testing"

// 건축 견본을 끈 모드에서도 고대 요새 경로가 공용 초가지붕으로 돌아가지 않아야 한다.
func TestGoguryeoFortressRoofs(t *testing.T) {
	civ := playerCiv(GD.CivByKey["goguryeo"], false, true)
	previous := archV2
	defer func() { archV2 = previous }()
	for _, enabled := range []bool{true, false} {
		archV2 = enabled
		for _, age := range []int{2, 3} {
			m := buildingMeshV(BCastle, civ, playerColors[0], age, 0)
			gate, hall := false, false
			for _, part := range m.Parts {
				for _, f := range part.F {
					if f.M != MatTile {
						continue
					}
					p := centroid(f.P)
					gate = gate || (p.Y > 2.7 && p.Z > 1.1)
					hall = hall || (p.Y < 2 && p.Z > 1.5)
				}
			}
			if !gate || !hall {
				t.Fatalf("고구려 요새(시대 %d, 견본 %t): 문루 지붕 %t, 지휘 누각 지붕 %t", age, archV2, gate, hall)
			}
		}
	}
}

func TestThreeKingdomsCivs60(t *testing.T) {
	for _, d := range threeKingdoms60 {
		c := GD.CivByKey[d.key]
		if c == nil || c.Ancient != AncientOnly {
			t.Fatalf("%s: 고대 전용 문명이 아님", d.key)
		}
		n := playerCiv(c, false, true)
		if !n.HasUnit(d.uu.ID) || !n.HasUnit(d.uu.Elite) {
			t.Errorf("%s: 고유 유닛 %d 없음", d.key, d.uu.ID)
		}
		for _, ut := range d.ut {
			if !n.HasTech(ut.ID) || utEffects[ut.ID] == nil {
				t.Errorf("%s: 고유 기술 %s 없음", d.key, ut.Name)
			}
		}
		fort := false
		for _, l := range LinesFor(n) {
			if l.Bld == BCastle && l.Tiers[0][0] == d.uu.ID {
				fort = true
			}
		}
		if !fort {
			t.Errorf("%s: 요새에서 고유 유닛을 만들 수 없음", d.key)
		}
		if _, ok := civBonuses58[d.key]; !ok {
			t.Errorf("%s: 보너스 표 없음", d.key)
		}
	}
	if b, ok := lineAt(playerCiv(GD.CivByKey["baekje"], false, true), "baekjeship"); !ok || b != BDock {
		t.Error("백제 병선이 선착장에서 나오지 않음")
	}
	if b, ok := lineAt(playerCiv(GD.CivByKey["shuhan"], false, true), "armrepeater"); !ok || b != BArchery {
		t.Error("중갑 연발 쇠뇌병이 궁술 훈련장에서 나오지 않음")
	}
}

func TestThreeKingdomsStats60(t *testing.T) {
	bow, nd, rp := GD.Units[aCompBowman], GD.Units[nodangID60], GD.Units[repeaterID60]
	if !(nd.Atk > bow.Atk && nd.Reload < bow.Reload) {
		t.Errorf("노당은 일반 궁병보다 공격력이 높고 빨라야 함: %v/%v vs %v/%v", nd.Atk, nd.Reload, bow.Atk, bow.Reload)
	}
	if nd.HP != bow.HP*.9 {
		t.Errorf("노당 체력은 궁병보다 -10%%: %v", nd.HP)
	}
	if !(rp.HP > bow.HP && rp.PA > bow.PA && rp.Atk < nd.Atk && rp.Acc < 100) {
		t.Error("중갑 연발 쇠뇌병: 한 발은 약하고 빗나갈 수 있으며 궁병보다 튼튼해야 함")
	}
	g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: 3, Ancient: true,
		Players: []PlayerSetup{{CivKey: "silla", Human: true}, {CivKey: "shuhan", Color: 1}}})
	p := g.P[0]
	if s := p.Stats(rp); s == nil || g.P[1].Stats(rp).ExtraProj != 2 {
		t.Error("중갑 연발 쇠뇌병은 한 번에 세 발")
	}
	base := p.Stats(nd)
	utEffects[utCheonbo60](g, p)
	p.cache = map[int]*Stats{}
	up := p.Stats(nd)
	if up.ExtraProj != base.ExtraProj+1 || up.Rng != base.Rng+1 {
		t.Errorf("천보노: 화살 +1·사거리 +1이어야 함 (%d→%d, %v→%v)", base.ExtraProj, up.ExtraProj, base.Rng, up.Rng)
	}
	inf := p.Stats(GD.Units[aLegion])
	utEffects[utHwarang60](g, p)
	p.cache = map[int]*Stats{}
	inf2 := p.Stats(GD.Units[aLegion])
	if inf2.MA != inf.MA+1 || inf2.PA != inf.PA+1 {
		t.Error("화랑도: 보병 근접·원거리 방어 +1")
	}
	if buildMul60(p, BWall) != 1.15 || buildMul60(p, BHouse) != 1 {
		t.Error("신라 성벽 건설 속도")
	}
	// 결사대 최후 항전
	e := &Ent{T: EUnit, U: GD.Units[gyeolsaID60], St: &Stats{HP: 100}, HP: 30}
	if reloadMul60(e) >= 1 {
		t.Error("결사대: 체력 35% 이하에서 공격 간격이 짧아져야 함")
	}
	e.HP = 80
	if reloadMul60(e) != 1 {
		t.Error("결사대: 체력이 많을 때는 그대로")
	}
	// 백제 병선은 땅 유닛 5기를 태운다
	ship := &Ent{T: EUnit, U: GD.Units[baekjeShipID60], Owner: 0}
	if g.garrisonCap(ship) != 5 || !isTransport60(ship) {
		t.Error("백제 병선 수송")
	}
}

// 중세에서 넘어온 연대기 문명: 중세 기술·병종이 남지 않는다(고유 기술·고유 유닛·영웅·기본 유닛 제외)
func TestChronicleCivsAncient60(t *testing.T) {
	keep := map[int]bool{83: true, 13: true, 17: true, 128: true, 545: true, sheepUnitID: true, tractionTreb58: true}
	for _, id := range ancLineTiers["ram"] {
		keep[id] = true
	}
	for _, id := range []int{1258, 422} {
		keep[id] = true
	}
	// 그 문명 전용 지역 유닛은 남긴다(흑칠갑 기병·다층 누각선·로마 군단 보병·화염 분사선)
	for _, l := range genericLines {
		if inString57(l.Key, keepRegional60...) {
			for _, tier := range l.Tiers {
				for _, id := range tier {
					keep[id] = true
				}
			}
		}
	}
	for _, key := range []string{"caowei", "shuhan", "dongwu", "roma", "achaemenid", "paurava", "athens", "lakedaimon", "thracia"} {
		c := GD.CivByKey[key]
		n := playerCiv(c, false, true)
		uts := map[int]bool{}
		for _, ut := range n.UT {
			uts[ut.ID] = true
		}
		for id := range n.techSet {
			if id < 96000 && !uts[id] {
				t.Errorf("%s: 중세 기술 %d(%s) 남음", key, id, GD.Techs[id].Name)
			}
		}
		uus := map[int]bool{}
		for _, uu := range n.UU {
			uus[uu.ID], uus[uu.Elite] = true, true
		}
		for id, ok := range n.unitSet {
			if ok && !isAncientUnit(id) && !keep[id] && !uus[id] {
				t.Errorf("%s: 중세 유닛 %d(%s) 남음", key, id, GD.Units[id].Name)
			}
		}
	}
	if GD.CivByKey["shuhan"].HasUnit(1962) {
		t.Error("촉 전차는 폐기")
	}
	for _, key := range []string{"caowei", "shuhan", "dongwu"} {
		if _, ok := lineAt(playerCiv(GD.CivByKey[key], false, true), "blacklacquer"); !ok {
			t.Errorf("%s: 흑칠갑 기병(지역 유닛)이 남아야 함", key)
		}
	}
}

// 6.0.0 보너스 감사에서 고친 것들
func TestBonusAudit60(t *testing.T) {
	game := func(civ string, anc bool) (*Game, *Player) {
		g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: 5, Ancient: anc, Reveal: 1,
			Players: []PlayerSetup{{CivKey: civ, Human: true}, {CivKey: ternS(anc, "gojoseon", "francia"), Color: 1}}})
		return g, g.P[0]
	}
	// 이집트 사제: 시야만 +3(전향 사거리는 그대로)
	_, eg := game("kemet", true)
	_, ch := game("gojoseon", true)
	pr := GD.Units[aPriest]
	if a, b := eg.Stats(pr), ch.Stats(pr); a.Rng != b.Rng || a.LOS != b.LOS+3 {
		t.Errorf("이집트 사제 사거리 %v/%v 시야 %v/%v", a.Rng, b.Rng, a.LOS, b.LOS)
	}
	// 오: 전투선만 빨라지고 고깃배는 그대로
	_, wu := game("dongwu", true)
	_, sh := game("yinshang", true)
	for id, u := range GD.Units {
		if !wu.Civ.HasUnit(id) || !sh.Civ.HasUnit(id) || u.Cat != "ship" {
			continue
		}
		a, b := wu.Stats(u).Spd, sh.Stats(u).Spd
		if u.Atk > 0 && a <= b || u.Atk == 0 && a != b {
			t.Errorf("오 배 속도 %s: %v vs %v", u.Name, a, b)
		}
	}
	// 에티오피아: 긴창병 업그레이드 무료
	_, et := game("abyssinia", false)
	if !et.Eco.FreeTechs[-358] {
		t.Error("에티오피아 긴창병 무료 업그레이드")
	}
	// 말리: 공성 공방도 -15%
	_, ml := game("manden", false)
	if ml.Eco.BldCost[BSiege] != .85 {
		t.Error("말리 공성 공방 비용")
	}
	// 베트남: 지도 공개 설정을 덮어쓰지 않는다
	_, vn := game("daiviet", false)
	if !vn.RevealAll {
		t.Error("베트남 지도 공개 설정 유지")
	}
	// 코끼리 등 사수는 궁병 보너스 대상
	if !selArcher(GD.Units[aEleArcher]) {
		t.Error("고대 코끼리 등 사수는 궁병으로 센다")
	}
}
