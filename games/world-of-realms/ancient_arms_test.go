package main

import (
	"math"
	"strings"
	"testing"
)

// Keep this list independent of ancientReplacement. Several ships, rockets,
// reserves and fire lances lack the gunpowder armour class.
var bannedAncientIDs = []int{5, 36, 46, 557, 420, 691, 440, 527, 528, 1104, 771, 773, 831, 832, 1001, 1003, 1704, 1706, 1709, 1901, 1903, 1904, 1907, 1911, hwachaID, heavyHwachaID, singiID, singiEID, elephantGunID, elephantGunEliteID, panokseon57, 90001, 90002, 90003, 90004, 90005, 90020, 90021, 90022, 90023, 90024, 90025, 90026}

func assertAncientUnit(t *testing.T, owner string, id int) {
	t.Helper()
	u := GD.Units[id]
	if u == nil {
		t.Fatalf("%s missing unit %d", owner, id)
	}
	k := projKind(u)
	if inInts(bannedAncientIDs, id) || u.Cat == "gunner" || hasArmor(u, 23) || isSuicide(u) || k == 2 || k == 5 || k == 6 {
		t.Fatalf("%s has %d %s, projectile %d", owner, id, u.Name, k)
	}
}

func assertAncientRoster(t *testing.T, c *CivData) {
	t.Helper()
	if !c.ancientArms() || !c.HasTech(techArrowheads) || c.HasTech(47) || c.HasTech(64) || c.techSet[47] || c.techSet[64] || inInts(c.Techs, 47) || inInts(c.Techs, 64) || c.bldSet[236] || c.HasBuilding(236) || inInts(c.Buildings, 236) {
		t.Fatalf("bad research or tower access for %s", c.Key)
	}
	if strings.Contains(c.Type+c.Team+strings.Join(c.Bonuses, ""), "화약") {
		t.Fatalf("gunpowder bonus text retained for %s", c.Key)
	}
	for _, id := range c.Units {
		assertAncientUnit(t, c.Key, id)
	}
	for _, id := range bannedAncientIDs {
		if c.HasUnit(id) || c.unitSet[id] {
			t.Fatalf("%s allows %d", c.Key, id)
		}
	}
	for _, l := range LinesFor(c) {
		if l.Bld == BBombard {
			t.Fatalf("tower production line %s for %s", l.Key, c.Key)
		}
		for _, tier := range l.Tiers {
			for _, id := range tier {
				assertAncientUnit(t, c.Key, id)
			}
		}
	}
	for _, uu := range c.UU {
		assertAncientUnit(t, c.Key, uu.ID)
		if uu.Elite != 0 {
			assertAncientUnit(t, c.Key, uu.Elite)
		}
	}
}

func assertAncientMatch(t *testing.T, g *Game) {
	t.Helper()
	for _, p := range g.P {
		assertAncientRoster(t, p.Civ)
		if p.Techs[47] || p.Techs[64] || p.Busy[47] || p.Busy[64] {
			t.Fatalf("forbidden technology for %s", p.Civ.Key)
		}
	}
	for _, e := range g.Ents {
		if e.Dead {
			continue
		}
		if e.T == EUnit {
			assertAncientUnit(t, e.Label, e.U.ID)
		}
		if e.T == EBuilding && e.BK == BBombard {
			t.Fatalf("tower %d for %d", e.ID, e.Owner)
		}
		for _, q := range e.BQueue {
			if q.Tech == 47 || q.Tech == 64 || inInts(bannedAncientIDs, -q.Tech) || inInts(bannedAncientIDs, q.Unit) {
				t.Fatalf("order %+v", q)
			}
		}
	}
}

func TestAncientArmsAccess(t *testing.T) {
	if a, b := GD.Techs[techArrowheads], GD.Techs[47]; a == nil || b == nil || a.Cost != b.Cost || a.Time != b.Time {
		t.Fatal("research economy changed")
	}
	n := 0
	for _, c := range GD.Civs {
		if c.Ancient == AncientNone {
			for _, all := range []bool{false, true} {
				assertAncientRoster(t, playerCiv(c, all, true))
			}
			if c.HasTech(techArrowheads) {
				t.Fatal("leaked into regular match", c.Key)
			}
			continue
		}
		if c.Ancient == AncientOnly {
			assertAncientRoster(t, c)
		}
		for age := 0; age < 4; age++ {
			for _, all := range []bool{false, true} {
				g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: 47, StartAge: age, AllTech: all, Sandbox: all, Ancient: true, Players: []PlayerSetup{{CivKey: c.Key, Human: true}, {CivKey: "ashur", Color: 1}}})
				assertAncientMatch(t, g)
				emptyGround551(g)
				p := g.P[0]
				b := g.PlaceBuilding(0, BUniversity, 9, 9, true)
				res := p.Res
				if g.CmdResearch(p, b, TechOpt{ID: 47}) || g.CmdResearch(p, b, TechOpt{ID: 64}) || g.PlaceOrder(p, BBombard, 25, 25, nil) != nil || p.Res != res {
					t.Fatal(c.Key, age, all)
				}
				if ok, _ := g.CanBuildKind(p, BBombard); ok {
					t.Fatal("bombard tower", c.Key)
				}
				if got := g.CmdResearch(p, b, TechOpt{ID: techArrowheads}); got != (age == 3) {
					t.Fatalf("%s age %d all %v research %v", c.Key, age, all, got)
				}
				if age == 3 {
					g.updateBuilding(b, 10000)
					if !p.Techs[techArrowheads] {
						t.Fatal("unfinished", c.Key)
					}
					g.researchDone(p, QItem{Tech: 47})
					g.researchDone(p, QItem{Tech: 64})
					assertAncientMatch(t, g)
				}
				n++
			}
		}
	}
	if n < 27*8 {
		t.Fatal("insufficient coverage", n)
	}
	t.Logf("%d games", n)
}

func TestAncientArmsCampaigns(t *testing.T) {
	missions, slots := 0, 0
	for ci, c := range campData {
		if c.Cont != ancientCont {
			continue
		}
		for mi := range c.Ms {
			missions++
			for d := 0; d < 4; d++ {
				m := buildMission(ci, mi)
				g := NewGame(m.Settings(d))
				slots += len(g.P)
				assertAncientMatch(t, g)
				if e := g.byLabel("황개의 항복선"); e != nil && e.U.ID != aFireGalley {
					t.Fatalf("%s uses %d", m.Title, e.U.ID)
				}
			}
		}
	}
	if missions != 150 {
		t.Fatalf("expected 150 missions, got %d", missions)
	}
	t.Logf("%d missions, %d player slots across four difficulties", missions, slots)
	g := buildGame572("goguryeo", 3)
	m := &Mission{}
	m.run(g, []ScnAct{Build("me", "tower", "0.72,0.47")})
	if g.countKind(0, BTower) != 1 || g.countKind(0, BBombard) != 0 || !bldKinds("tower")[BBombard] {
		t.Fatal("GK12 tower placement or objective changed")
	}
}

func TestAncientArmsOrders(t *testing.T) {
	g := buildGame572("hellas", 3)
	p := g.P[0]
	b := g.PlaceBuilding(0, BUniversity, 9, 9, true)
	atk := map[int]float64{}
	for _, id := range []int{aBowman, aHorseArcher, aEleArcher, aCavalry} {
		atk[id] = p.Stats(GD.Units[id]).Atk
	}
	if !g.CmdResearch(p, b, TechOpt{ID: techArrowheads}) {
		t.Fatal("research")
	}
	g.updateBuilding(b, 10000)
	for id, before := range atk {
		want := 1.0
		if id == aCavalry {
			want = 0
		}
		if got := p.Stats(GD.Units[id]).Atk - before; math.Abs(got-want) > 1e-6 {
			t.Errorf("unit %d got %v instead of %v", id, got, want)
		}
	}
	for i, k := range []BKind{BArchery, BCastle, BStable, BSiege, BDock, BBarracks} {
		b := g.PlaceBuilding(0, k, 10+i*8, 20, true)
		for _, id := range bannedAncientIDs {
			if g.CmdTrain(p, b, id, false) || g.CmdResearch(p, b, TechOpt{ID: -id}) {
				t.Fatalf("barred order %d at %d", id, k)
			}
		}
	}
	for _, id := range bannedAncientIDs {
		if GD.Units[id] == nil {
			continue
		}
		e := g.SpawnUnit(0, id, 40, 40)
		if e == nil || e.U.ID == id {
			t.Fatalf("failed substitution %d", id)
		}
		assertAncientUnit(t, p.Civ.Key, e.U.ID)
	}
	for _, id := range []int{aCatTrireme, aJuggernaut, aFireGalley, aFireGalley2, sheepUnitID} {
		if e := g.SpawnUnit(0, id, 42, 42); e.U.ID != id {
			t.Fatal("allowed unit replaced", id)
		}
	}
	n := len(g.Ents)
	for _, r := range reserveUnits {
		if _, ok := g.Cheat(0, r.code); !ok || len(g.Ents) != n {
			t.Fatal(r.code)
		}
	}
	old := teamUnits
	defer func() { teamUnits = old }()
	teamUnits = map[string][]int{g.P[1].Civ.Key: bannedAncientIDs}
	p.Team = g.P[1].Team
	g.setupDiplomacy()
	g.refreshTeamUnits()
	assertAncientMatch(t, g)
}

func armRoundTrip(t *testing.T, g *Game) *Game {
	t.Helper()
	file, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(file)
	r, err := LoadGameFrom(file)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestAncientArmsMigration(t *testing.T) {
	g := buildGame572("hellas", 3)
	p := g.P[0]
	b := g.PlaceBuilding(0, BTower, 23, 23, false)
	b.BK = BBombard
	b.St = buildingStats(p, b.BK)
	b.HP, b.Progress = b.St.HP*.25, .4
	in := g.SpawnUnit(0, aBowman, 24, 24)
	in.In = b.ID
	b.Inside = []int{in.ID}
	foe := g.SpawnUnit(1, aBowman, 29, 29)
	foe.Tgt = b.ID
	e := g.SpawnUnit(0, aImpBowman, 40, 40)
	e.U = GD.Units[5]
	e.St = entStats(p, e)
	e.HP = e.St.HP * .5
	q := g.PlaceBuilding(0, BUniversity, 9, 9, true)
	q.BQueue = []QItem{{Tech: 64, Cost: Cost{G: 47}}, {Unit: 527, Cost: Cost{W: 51}}, {Tech: -528, Line: "demo", Cost: Cost{F: 23}}}
	p.Tier["demo"] = 2
	atk := p.Stats(GD.Units[aBowman]).Atk
	p.Techs[47], p.Techs[64], p.Techs[techArrowheads] = true, true, true
	want := p.Res
	want[0] += 23
	want[1] += 51
	want[2] += 47
	for i := 0; i < 2; i++ {
		g = armRoundTrip(t, g)
		assertAncientMatch(t, g)
		p = g.P[0]
		if p.Res != want || len(g.byID[q.ID].BQueue) != 0 || p.Tier["demo"] != 0 {
			t.Fatalf("pass %d, resources %v want %v", i, p.Res, want)
		}
		if !p.Techs[techArrowheads] || math.Abs(p.Stats(GD.Units[aBowman]).Atk-atk-1) > 1e-6 {
			t.Fatal("lost or duplicated research")
		}
		rb := g.byID[b.ID]
		if rb.BK != BTower || rb.Owner != 0 || rb.FW != b.FW || rb.FH != b.FH || rb.Progress != .4 || rb.Built || math.Abs(rb.HP/rb.St.HP-.25) > 1e-6 || len(rb.Inside) != 1 || rb.Inside[0] != in.ID || g.byID[in.ID].In != b.ID || g.byID[foe.ID].Tgt != b.ID {
			t.Fatal("tower links or progress")
		}
		re := g.byID[e.ID]
		if re.U.ID != aImpBowman || math.Abs(re.HP/re.St.HP-.5) > 1e-6 {
			t.Fatal("unit health or type")
		}
	}
	g = buildGame572("hellas", 3)
	b = g.PlaceBuilding(0, BUniversity, 10, 10, true)
	b.BQueue = []QItem{{Tech: 47, Prog: .45, Cost: GD.Techs[47].Cost}}
	g = armRoundTrip(t, g)
	b = g.byID[b.ID]
	if len(b.BQueue) != 1 || b.BQueue[0].Tech != techArrowheads || b.BQueue[0].Prog != .45 || !g.P[0].Busy[techArrowheads] {
		t.Fatal("lost progress")
	}
	g.updateBuilding(b, 10000)
	if !g.P[0].Techs[techArrowheads] {
		t.Fatal("unfinished migrated research")
	}
}

func TestAncientArmsTransfer(t *testing.T) {
	g := buildGame572("hellas", 3)
	e := g.SpawnUnit(1, aImpBowman, 41, 41)
	e.U = GD.Units[5]
	e.St = entStats(g.P[1], e)
	e.HP = e.St.HP / 2
	monk := g.SpawnUnit(0, aPriest, 42, 42)
	monk.Tgt, monk.ConvT = e.ID, 100
	g.convertStep(monk, .1)
	if e.Owner != 0 || e.U.ID != aImpBowman || e.HP != e.St.HP/2 {
		t.Fatal("conversion")
	}
	b := g.PlaceBuilding(1, BTower, 25, 25, true)
	b.BK = BBombard
	b.St = buildingStats(g.P[1], b.BK)
	b.HP = b.St.HP
	b.BQueue = []QItem{{Tech: 64, Cost: Cost{G: 22}}, {Unit: 1104, Cost: Cost{G: 7}}}
	want := g.P[1].Res[2] + 29
	g.convertOwner(b, 0)
	if b.BK != BTower || b.Owner != 0 || len(b.BQueue) != 0 || g.P[1].Res[2] != want {
		t.Fatal("transfer or refund")
	}
}

func TestAncientArmsTactical(t *testing.T) {
	g := NewGame(Settings{Mode: tacMode, Ancient: true, MapType: tmap(0), MapSize: 120, Seed: 47, Players: []PlayerSetup{{CivKey: "hellas", Human: true}, {CivKey: "ashur", Color: 1}}})
	p := g.P[0]
	p.Res = [4]float64{1e6, 1e6, 1e6, 1e6}
	for p.Age < 3 {
		if ok, why := g.TacTierUp(p); !ok {
			t.Fatal(why)
		}
		g.tacTierTick(10000)
	}
	if !p.Techs[techArrowheads] {
		t.Fatal("tactical arrowheads")
	}
	for _, o := range g.tacUnitOptions(p, true) {
		assertAncientUnit(t, p.Civ.Key, o.UID)
	}
	assertAncientMatch(t, g)
	sq := tacFirstSquad(t, g, 0)
	sq.UID, sq.Pending, sq.ReCost = 5, 2, Cost{G: 7}
	want := p.Res[2] + 14
	g = armRoundTrip(t, g)
	if g.P[0].Res[2] != want {
		t.Fatal("reinforcements were not refunded")
	}
	for _, s := range g.Tac.Squads {
		assertAncientUnit(t, "squad", s.UID)
	}
}

func TestAncientArmsRegularAndMods(t *testing.T) {
	g := buildGame572("francia", 3)
	p := g.P[0]
	if p.Civ.HasTech(techArrowheads) || g.PlaceBuilding(0, BBombard, 22, 22, true).BK != BBombard {
		t.Fatal("regular match changed")
	}
	for _, id := range []int{5, 36, 1104, 527, 528, hwachaID, 1901, 420} {
		if e := g.SpawnUnit(0, id, 40, 40); e.U.ID != id {
			t.Fatal("regular unit changed", id)
		}
	}
	old := modRT
	defer func() { modRT = old }()
	modRT = &modRuntime{units: map[int]*modUnitInfo{871001: {root: 527, added: true}, 871002: {root: aFireGalley, added: true}}}
	c := playerCiv(GD.CivByKey["hellas"], false, true)
	c.unitSet[871001], c.unitSet[871002] = true, true
	c.filterAncientArms()
	if c.HasUnit(871001) || !c.HasUnit(871002) {
		t.Fatal("modded ship eligibility")
	}
	modRT.lines = map[int][]Line{c.Index: {
		{Key: "mod:barred-ship", Bld: BDock, Tiers: [][]int{{871001}}, Ages: []int{1}},
		{Key: "mod:barred-building", Bld: BBombard, Tiers: [][]int{{871002}}, Ages: []int{1}},
		{Key: "mod:allowed-ship", Bld: BDock, Tiers: [][]int{{871002}}, Ages: []int{1}},
	}}
	if lines := modLines(c, nil); len(lines) != 1 || lines[0].Key != "mod:allowed-ship" {
		t.Fatalf("mod lines %+v", lines)
	}
	if unitID(c, "871001") != aFireGalley || unitID(c, "demo") != aFireGalley || unitID(c, "siegegun") != aStoneThrower {
		t.Fatal("scenario aliases bypassed restrictions")
	}
}

func TestAncientArmsAI(t *testing.T) {
	g := buildGame572("hellas", 3)
	p := g.P[1]
	ai := newAI(g, p, 3)
	b := g.PlaceBuilding(p.ID, BUniversity, 15, 15, true)
	for i := 0; i < 8; i++ {
		g.SpawnUnit(p.ID, aBowman, 35+float64(i), 35)
	}
	ai.research(g, p, ai.scan(g, p))
	if len(b.BQueue) != 1 || b.BQueue[0].Tech != techArrowheads {
		t.Fatalf("AI chose %+v", b.BQueue)
	}
	g.updateBuilding(b, 10000)
	ai.research(g, p, ai.scan(g, p))
	if !p.Techs[techArrowheads] {
		t.Fatal("AI failed to research arrowheads")
	}
	assertAncientMatch(t, g)
}

func TestAncientArmsWording(t *testing.T) {
	before := curLang
	defer setLang(before)
	p := &Player{Civ: GD.CivByKey["hellas"]}
	for _, lang := range langs {
		setLang(lang.Code)
		help := T(ancientCampaignHelp)
		if !strings.Contains(help, T(bldNameFor(p, BUniversity))) || !strings.Contains(help, T(techNameFor(p, techArrowheads))) {
			t.Fatalf("%s incorrect research or building name in %q", lang.Code, help)
		}
		if lang.Code == "ko" {
			continue
		}
		for _, key := range []string{arrowheadName, arrowheadEffect, ancientReserveMessage, ancientRaiderText, ancientCampaignHelp, ancientRosterTip, regularRosterTip} {
			if s := T(key); s == "" || hasHangul(s) || placeholderRe.MatchString(s) {
				t.Fatalf("%s %q translated to %q", lang.Code, key, s)
			}
		}
	}
}
