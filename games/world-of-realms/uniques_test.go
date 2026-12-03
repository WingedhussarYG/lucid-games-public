package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"math"
	"testing"
)

func uniqTestGame(t *testing.T, civ0, civ1 string) *Game {
	g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: 3,
		Players: []PlayerSetup{{CivKey: civ0, Human: true}, {CivKey: civ1, Color: 1}}})
	g.P[1].AI = nil
	for _, e := range g.Ents {
		if !e.Dead && int(e.X) >= 30 && int(e.X) < 66 && int(e.Y) >= 30 && int(e.Y) < 66 {
			g.removeQuiet(e)
		}
	}
	for y := 30; y < 66; y++ {
		for x := 30; x < 66; x++ {
			g.Map.T[g.Map.I(x, y)] = TGrass
		}
	}
	for _, p := range g.P {
		p.NoFog = true
		p.Age = 3
	}
	g.rebuildGrid()
	return g
}

// 조선: 전투 마차 대신 신기전 궁병. 화살은 반드시 맞고, 방어와 상관없이 3초 동안 탄다.
func TestSingijeon(t *testing.T) {
	g := uniqTestGame(t, "haedong", "reich")
	p := g.P[0]
	if p.Civ.HasUnit(827) || !p.Civ.HasUnit(singiID) {
		t.Fatal("haedong still have War Wagon / lack Singijeon")
	}
	found := false
	for _, l := range LinesFor(p.Civ) {
		if l.Key == "uu:SINGIJEON" && l.Bld == BCastle && len(l.Tiers) == 2 && l.Tiers[1][0] == singiEID {
			found = true
		}
	}
	if !found {
		t.Fatal("no Singijeon line at castle")
	}
	// 빠른 보병: 갈로글러만큼(검병보다 확실히 빠르다)
	if s, w := GD.Units[singiID].Spd, GD.Units[unitID(GD.CivByKey["gaels"], "uu")].Spd; math.Abs(s-w) > 0.1 {
		t.Errorf("Singijeon speed %.2f vs woad %.2f", s, w)
	}
	a := g.SpawnUnit(0, singiID, 40, 40)
	tgt := g.SpawnUnit(1, 77, 44, 40) // 튜턴 검병(방어 높음)
	tgt.Moving = true
	hp0 := tgt.HP
	hits := 0
	for i := 0; i < 10; i++ {
		g.launch(0, a.ID, a.St, a.X, a.Y, 0.5, tgt, projKind(a.U), 0)
	}
	for i := 0; i < 200; i++ {
		g.updateProjectiles(0.05)
	}
	_ = hits
	if tgt.BurnT <= 0 || tgt.BurnDPS != 2 {
		t.Fatalf("not burning: T %.2f dps %.2f", tgt.BurnT, tgt.BurnDPS)
	}
	direct := hp0 - tgt.HP
	if direct < 10 { // 10발 모두 맞아 최소 1씩
		t.Errorf("only %.1f direct damage from 10 rockets (miss?)", direct)
	}
	// 3초 동안 초당 2 — 방어(근접·원거리)와 상관없이
	h1 := tgt.HP
	for i := 0; i < 80; i++ {
		g.burnTick(tgt, 0.05)
	}
	if d := h1 - tgt.HP; math.Abs(d-6) > 0.6 {
		t.Errorf("burn damage %.2f, want ~6", d)
	}
	if tgt.BurnT > 0 {
		t.Error("burn did not end")
	}
}

// 사석포·오르간포 크기 절반, 이름
func TestBombardRename(t *testing.T) {
	if GD.Units[36].Name != "사석포" {
		t.Errorf("bombard name %q", GD.Units[36].Name)
	}
	st := styles["west"]
	if s := sizeScale0(baseLookFor(GD.Units[36], st)); s > 1.8 {
		t.Errorf("bombard scale %.2f", s)
	}
	if s := sizeScale0(baseLookFor(GD.Units[1001], st)); s > 1.6 {
		t.Errorf("organ gun scale %.2f", s)
	}
}

func baseLookFor(u *UnitData, st *ArtStyle) Look { return baseLook(u, st) }

// 라타: 근접·원거리 전환(체력 비율 유지, 정예 업그레이드 함께)
func TestRathaSwitch(t *testing.T) {
	g := uniqTestGame(t, "bengal", "francia")
	e := g.SpawnUnit(0, 1759, 40, 40)
	e.HP = e.St.HP / 2
	if !g.switchRatha(e) || e.U.ID != 1738 {
		t.Fatalf("switch failed: %d", e.U.ID)
	}
	if math.Abs(e.HP/e.St.HP-0.5) > 0.01 {
		t.Errorf("hp ratio %.2f", e.HP/e.St.HP)
	}
	if e.St.Rng > 1 {
		t.Errorf("melee mode range %.1f", e.St.Rng)
	}
	// 정예 업그레이드는 근접 모드 유닛도 바꾼다
	g.researchDone(g.P[0], QItem{Tech: -1761, Line: "uu:RATHA2"})
	if e.U.ID != 1740 {
		t.Errorf("melee ratha not upgraded: %d", e.U.ID)
	}
	g.switchRatha(e)
	if e.U.ID != 1761 {
		t.Errorf("switch back gives %d", e.U.ID)
	}
}

// 차르 기마 근위대: 말이 쓰러지면 도보 차르 근위대로 일어선다
func TestKonnikDismount(t *testing.T) {
	g := uniqTestGame(t, "bulgaria", "francia")
	e := g.SpawnUnit(0, 1225, 40, 40)
	g.kill(e, 1)
	var foot *Ent
	for _, o := range g.Ents {
		if !o.Dead && o.Owner == 0 && o.T == EUnit && o.U.ID == 1252 {
			foot = o
		}
	}
	if foot == nil || math.Hypot(foot.X-40, foot.Y-40) > 1 {
		t.Fatal("no dismounted konnik")
	}
	g.kill(foot, 1)
	n := 0
	for _, o := range g.Ents {
		if !o.Dead && o.Owner == 0 && o.T == EUnit && (o.U.ID == 1252 || o.U.ID == 1225) {
			n++
		}
	}
	if n != 0 {
		t.Error("foot konnik respawned again")
	}
	// 변경 보루에서 차르 기마 근위대
	if ok, why := g.CanBuildKind(g.P[0], BKrepost); !ok {
		t.Fatalf("krepost: %s", why)
	}
	kr := g.PlaceBuilding(0, BKrepost, 50, 50, true)
	ok := false
	for _, l := range LinesFor(g.P[0].Civ) {
		if lineAtB(g.P[0].Civ, l, BKrepost) && l.Key == "uu:KONNIK" {
			ok = true
		}
	}
	if !ok || !shootsArrows(g.P[0], kr) || g.garrisonCap(kr) != 20 {
		t.Error("krepost lacks konnik / arrows / garrison")
	}
	if ok, _ := g.CanBuildKind(g.P[1], BKrepost); ok {
		t.Error("franks can build krepost")
	}
}

// 고유 건물: 문명별로만, 대신하는 건물은 같은 종류로
func TestUniqueBuildings(t *testing.T) {
	cases := []struct {
		civ  string
		k    BKind
		id   int
		name string
	}{
		{"poland", BMill, bFolwark, "장원 농가"}, {"tawantin", BMill, bSettlement, "정착지"}, {"sicily", BTower, bDonjon, "주탑"},
		{"armenia", BMonastery, bFortChurch, "성벽 교회"}, {"georgia", BMonastery, bFortChurch, "성벽 교회"},
		{"nusantara", BDock, bHarbor, "항구"},
	}
	for _, c := range cases {
		civ := GD.CivByKey[c.civ]
		if civVariant(civ, c.k) != c.id || variantName(civ, c.k) != c.name {
			t.Errorf("%s: variant %d %q", c.civ, civVariant(civ, c.k), variantName(civ, c.k))
		}
		if civVariant(GD.CivByKey["francia"], c.k) != 0 {
			t.Errorf("francia get %d", c.id)
		}
	}
	for civ, k := range map[string]BKind{"portugal": BFeitoria, "eranshahr": BCaravanserai, "hindsultan": BCaravanserai, "bulgaria": BKrepost} {
		g := uniqTestGame(t, civ, "francia")
		g.PlaceBuilding(0, BMarket, 34, 34, true)
		g.PlaceBuilding(1, BMarket, 60, 60, true)
		for i := 0; i < 5; i++ {
			g.PlaceBuilding(0, BHouse, 36+i*2, 50, true)
		}
		g.updatePop()
		if ok, why := g.CanBuildKind(g.P[0], k); !ok {
			t.Errorf("%s cannot build %v: %s", civ, k, why)
		}
		if ok, _ := g.CanBuildKind(g.P[1], k); ok {
			t.Errorf("francia can build %v", k)
		}
	}
	// 모든 기술에서도 다른 문명의 고유 건물은 빠진다
	fr := playerCiv(GD.CivByKey["francia"], true, false)
	for id := range uniqueBlds {
		if fr.bldSet[id] {
			t.Errorf("all-tech francia have unique building %d", id)
		}
	}
	if civVariant(fr, BMill) != 0 || fr.HasUnit(muleCartID) {
		t.Error("all-tech francia get variant / mule cart")
	}
	// 시칠리아 주탑: 2칸, 화살, 창병·축성 보병
	g := uniqTestGame(t, "sicily", "francia")
	p := g.P[0]
	d := g.PlaceBuilding(0, BTower, 40, 40, true)
	if d.Size != 2 || d.St.Atk <= 0 || d.Name() != "주탑" {
		t.Errorf("donjon size %d atk %.0f name %s", d.Size, d.St.Atk, d.Name())
	}
	keys := map[string]bool{}
	for _, l := range LinesFor(p.Civ) {
		if lineAtB(p.Civ, l, BTower) {
			keys[l.Key] = true
		}
	}
	if !keys["spear"] || !keys["uu:SERJEANT"] {
		t.Errorf("donjon lines %v", keys)
	}
	if c := p.BldCost(BTower); c.S != 175 || c.W != 50 {
		t.Errorf("donjon cost %+v", c)
	}
}

// 해외 상관 수입·인구, 대상 숙소 속도, 장원 농가 보너스
func TestUniqueEffects(t *testing.T) {
	g := uniqTestGame(t, "portugal", "francia")
	p := g.P[0]
	p.Res = [4]float64{}
	g.PlaceBuilding(0, BFeitoria, 40, 40, true)
	g.updatePop()
	pop := p.Pop
	for i := 0; i < 100; i++ {
		g.Update(0.1)
	}
	if math.Abs(p.Res[RFood]-10) > 1 || math.Abs(p.Res[RGold]-12) > 1 || p.Res[RStone] > 0.01 {
		t.Errorf("feitoria income %+v", p.Res)
	}
	if pop < feitoriaPop {
		t.Errorf("feitoria pop %d", pop)
	}

	g = uniqTestGame(t, "eranshahr", "francia")
	tr := g.SpawnUnit(0, 128, 45, 45) // 상단 수레
	base := g.unitSpeed(tr)
	g.PlaceBuilding(0, BCaravanserai, 40, 44, true)
	g.Update(0.01)
	if s := g.unitSpeed(tr); math.Abs(s/base-1.3) > 0.01 {
		t.Errorf("caravanserai speed x%.2f", s/base)
	}

	g = uniqTestGame(t, "poland", "francia")
	p = g.P[0]
	g.PlaceBuilding(0, BMill, 40, 40, true)
	f := g.PlaceBuilding(0, BFarm, 43, 40, false)
	v := g.SpawnUnit(0, 83, 42.5, 41)
	g.CmdBuild(v, f)
	for i := 0; i < 600 && !f.Built; i++ {
		g.Update(0.1)
	}
	if want := fieldFood(p, BFarm) * 1.15; !f.Built || math.Abs(f.FoodLeft-want) > 1 {
		t.Errorf("folwark bonus: built %v food %.0f want %.0f", f.Built, f.FoodLeft, want)
	}
	if bldPop(p.Civ, BMill) != 5 || bldPop(GD.CivByKey["tupinamba"], BMill) != 5 || bldPop(GD.CivByKey["arauco"], BMill) != 5 {
		t.Error("folwark/settlement pop")
	}
	// 시칠리아 주탑은 개척기부터
	g = uniqTestGame(t, "sicily", "francia")
	g.P[0].Age = 0
	if ok, why := g.CanBuildKind(g.P[0], BTower); !ok {
		t.Errorf("donjon in dark age: %s", why)
	}
	g.P[1].Age = 0
	if ok, _ := g.CanBuildKind(g.P[1], BTower); ok {
		t.Error("franks tower in dark age")
	}
}

// 정착지·짐수레는 하차 장소
func TestDropSites(t *testing.T) {
	g := uniqTestGame(t, "tawantin", "francia")
	s := g.PlaceBuilding(0, BMill, 40, 40, true)
	v := g.SpawnUnit(0, 83, 42.6, 41)
	for _, r := range []ResKind{RFood, RWood, RGold, RStone} {
		if d := g.nearestDrop(v, r); d != s {
			t.Errorf("settlement not drop for %d", r)
		}
	}
	g = uniqTestGame(t, "armenia", "francia")
	tc := g.townCenter(0)
	cart := g.SpawnUnit(0, muleCartID, tc.X-14, tc.Y)
	v = g.SpawnUnit(0, 83, tc.X-13, tc.Y)
	if d := g.nearestDrop(v, RWood); d != cart {
		t.Error("mule cart not wood drop")
	}
	if d := g.nearestDrop(v, RFood); d == cart {
		t.Error("mule cart takes food")
	}
	if cart.IsMilitary() {
		t.Error("mule cart counted as military")
	}
	if !techAt(g.P[0].Civ, BLumber, BTownCenter) {
		t.Error("lumber techs not at TC for mule-cart civ")
	}
}

// 컴퓨터 잉카(정착지)·아르메니아(짐수레)도 나무·금을 모은다
func TestUniqueAI(t *testing.T) {
	for _, civ := range []string{"tawantin", "armenia", "sicily"} {
		g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 120, Seed: 5, Difficulty: 2,
			Players: []PlayerSetup{{CivKey: civ, Color: 0}, {CivKey: "francia", Color: 1}}})
		runUntil(g, 900, func() bool { return false })
		p, fr := g.P[0], g.P[1]
		if p.Gathered[RWood] < fr.Gathered[RWood]*0.75 || p.Gathered[RGold] < 50 {
			t.Errorf("%s AI gathered %+v (francia %+v)", civ, p.Gathered, fr.Gathered)
		}
		carts := 0
		for _, e := range g.Ents {
			if !e.Dead && e.Owner == 0 && isMuleCart(e) {
				carts++
			}
		}
		if civ == "armenia" && carts == 0 {
			t.Error("Armenian AI made no mule carts")
		}
	}
}

// 아르메니아 성벽 교회: 공개판에서는 유물을 거저 주지 않는다.
func TestArmenianChurchNoFreeRelic(t *testing.T) {
	g := uniqTestGame(t, "armenia", "georgia")
	c1 := g.PlaceBuilding(0, BMonastery, 40, 40, true)
	if len(c1.Garrison) != 0 || !shootsArrows(g.P[0], c1) {
		t.Errorf("relics %d arrows %v", len(c1.Garrison), shootsArrows(g.P[0], c1))
	}
}

// 컴퓨터 벵골: 궁수·건물에는 근접, 보병·기병에는 원거리, 싸움이 끝나면 원거리로
func TestRathaAI(t *testing.T) {
	g := uniqTestGame(t, "bengal", "francia")
	p := g.P[0]
	p.AI = newAI(g, p, 2)
	a := p.AI
	r := g.SpawnUnit(0, 1759, 40, 40)
	arch := g.SpawnUnit(1, 4, 44, 40)
	g.CmdAttack(r, arch)
	a.rathaMicro(g, p)
	if !isRathaMelee(r) {
		t.Fatal("ratha did not switch to melee vs archer")
	}
	// 바로 다시 바꾸지 않는다
	g.kill(arch, 0)
	kn := g.SpawnUnit(1, 38, 44, 40)
	g.CmdAttack(r, kn)
	a.rathaMicro(g, p)
	if !isRathaMelee(r) {
		t.Error("switched again within cooldown")
	}
	g.Time += 7
	r.Cool = 0
	a.rathaMicro(g, p)
	if isRathaMelee(r) {
		t.Error("ratha stayed melee vs knight")
	}
	// 적 건물
	g.Time += 7
	r.Cool = 0
	g.kill(kn, 0)
	tw := g.PlaceBuilding(1, BBarracks, 46, 46, true)
	g.CmdAttack(r, tw)
	a.rathaMicro(g, p)
	if !isRathaMelee(r) {
		t.Error("ratha not melee vs building")
	}
	// 싸움이 끝나면 원거리
	g.Time += 7
	r.Cool = 0
	g.kill(tw, 0)
	r.Ord = OIdle
	a.rathaMicro(g, p)
	if isRathaMelee(r) {
		t.Error("ratha did not return to ranged when idle")
	}
}

// 라타 모드 단추는 제자리 지키기 등 다른 단추와 겹치지 않는다
func TestRathaButtonSlot(t *testing.T) {
	g := uniqTestGame(t, "bengal", "francia")
	for _, id := range []int{1759, 1738} {
		e := g.SpawnUnit(0, id, 40, 40)
		h := &HUD{g: g, sel: []*Ent{e}}
		u := &UI{Sc: 1, icons: map[iconKey]*ebiten.Image{}}
		seen := map[int]string{}
		found := false
		for _, c := range h.commands(u) {
			if o, ok := seen[c.Pos]; ok {
				t.Errorf("slot %d shared by %q and %q", c.Pos, o, c.Name)
			}
			seen[c.Pos] = c.Name
			if c.Name == "근접 모드" || c.Name == "원거리 모드" {
				found = true
			}
		}
		if !found {
			t.Error("no ratha mode button")
		}
	}
}
