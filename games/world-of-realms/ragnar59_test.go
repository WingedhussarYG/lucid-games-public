package main

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func ragnarGame59(t *testing.T, mi, diff int) (*Game, *Mission) {
	t.Helper()
	for ci, c := range campData {
		if c.Name == ragnarCampaign59 {
			m := buildMission(ci, mi)
			return NewGame(m.Settings(diff)), m
		}
	}
	t.Fatal("Ragnar campaign missing")
	return nil, nil
}
func rgKillLabelTest59(g *Game, label string) {
	if b := g.byLabel(label); b != nil {
		g.kill(b, 0)
	}
}
func rgMoveTest59(g *Game, name, at string) {
	if e := g.byLabel(name); e != nil {
		p := regionAt(g.Map.W, at)
		e.X, e.Y = p.X, p.Y
		e.Ord, e.Path = OIdle, nil
		g.rebuildGrid()
	}
}
func rgBoardTest59(g *Game, at string, n int, king bool) {
	var ship *Ent
	p := regionAt(g.Map.W, at)
	for _, e := range g.Ents {
		if !e.Dead && e.Owner == 0 && e.IsShip() {
			e.X, e.Y = p.X, p.Y
			e.Ord, e.Path = OIdle, nil
			if e.U.ID == 545 {
				ship = e
			}
		}
	}
	if ship == nil {
		return
	}
	if king {
		if u := g.byLabel(ragnarCampaign59); u != nil && u.In == 0 {
			u.In = ship.ID
			ship.Inside = append(ship.Inside, u.ID)
			n--
		}
	}
	for _, u := range g.Ents {
		if n <= 0 {
			break
		}
		if !u.Dead && u.Owner == 0 && u.T == EUnit && u.In == 0 && !u.IsShip() && !u.IsHerd() && u.Label != ragnarCampaign59 {
			u.In = ship.ID
			ship.Inside = append(ship.Inside, u.ID)
			n--
		}
	}
}

// Fixture operations satisfy real objective predicates; no objective is marked complete by this helper.
func autoSolveRagnar59(g *Game, m *Mission, i int) bool {
	o := m.scn.Objs[i]
	if !m.isRagnar59() || o.Kind != "ragnar59" {
		return false
	}
	switch arg(o.Args, 0) {
	case "flag":
		id := arg(o.Args, 1)
		switch id {
		case "village1":
			rgMoveTest59(g, ragnarCampaign59, "0.38,0.50")
			g.P[0].Res[0], g.P[0].Res[2] = 1000, 1000
		case "village2":
			rgMoveTest59(g, ragnarCampaign59, "0.62,0.27")
			g.P[0].Res[0], g.P[0].Res[2] = 1000, 1000
		case "horses":
			rgMoveTest59(g, "할프단", "0.51,0.47")
			g.P[0].Res[0] = 2000
		}
		m.chooseRagnar59(g, id)
	case "owned":
		rgKillLabelTest59(g, arg(o.Args, 1))
	case "harvest":
		g.P[0].Gathered[0], g.P[0].Gathered[1] = 500, 400
	case "muster":
		p := m.humanCenter(g)
		g.spawnGroup(0, 75, 20, int(p.X), int(p.Y))
		g.spawnGroup(0, 250, 3, int(p.X), int(p.Y))
	case "ships":
		p := regionAt(g.Map.W, arg(o.Args, 1))
		for _, e := range g.Ents {
			if !e.Dead && e.Owner == 0 && e.IsShip() {
				e.X, e.Y = p.X, p.Y
			}
		}
	case "forts":
		rgKillLabelTest59(g, "센강 제1요새")
		rgKillLabelTest59(g, "센강 제2요새")
	case "paris":
		for _, l := range []string{"파리 서부 진지", "파리 동부 진지", "파리 보급소"} {
			rgKillLabelTest59(g, l)
		}
	case "seineEscape":
		rgBoardTest59(g, "0.08,0.50", 1, true)
	case "lastEscape":
		rgBoardTest59(g, "0.92,0.86", 5, true)
	case "campBuild":
		for _, k := range []BKind{BBarracks, BTower, BTower, BLumber} {
			rgBuilding59(g, 0, k, "", "0.27,0.50")
		}
	case "march":
		rgMoveTest59(g, "할프단", "0.75,0.15")
		p := regionAt(g.Map.W, "0.75,0.15")
		g.spawnGroup(0, 75, 12, int(p.X), int(p.Y))
	case "yorkHold", "nottingham":
		m.objT[i] = -1000
	case "repton":
		for _, k := range []BKind{BTownCenter, BBarracks, BLumber} {
			rgBuilding59(g, 0, k, "", "0.40,0.40")
		}
	case "reptonWinter":
		m.objT[i] = -1000
		g.P[0].Res[0], g.P[0].Res[1] = 10000, 10000
	case "settlements":
		for _, at := range []string{"0.30,0.16", "0.62,0.16"} {
			rgBuilding59(g, 0, BTownCenter, "", at)
			for j := 0; j < 3; j++ {
				rgBuilding59(g, 0, BFarm, "", at)
			}
			p := regionAt(g.Map.W, at)
			g.spawnGroup(0, 83, 3, int(p.X), int(p.Y))
		}
	case "wessexPosts":
		rgKillLabelTest59(g, "웨식스 전초 진지")
		rgKillLabelTest59(g, "웨식스 보급소")
	case "edington":
		m.objT[i] = -100
		m.tickRagnar59(g)
	}
	return true
}
func TestRagnarDataAndStarts59(t *testing.T) {
	for mi := 0; mi < 8; mi++ {
		for diff := 0; diff < 4; diff++ {
			t.Run(fmt.Sprintf("chapter%d/diff%d", mi+1, diff), func(t *testing.T) {
				g, m := ragnarGame59(t, mi, diff)
				if m.CI != 89 {
					t.Fatalf("appended index changed: %d", m.CI)
				}
				if len(m.scn.Guide) < 2 || m.scn.Ending == "" {
					t.Fatal("missing guide/ending")
				}
				for _, h := range m.scn.Heroes {
					if g.byLabel(h.Name) == nil {
						t.Fatalf("missing hero %s", h.Name)
					}
				}
				for _, e := range g.Ents {
					if e.Dead || e.T != EUnit {
						continue
					}
					if e.IsShip() && !g.Map.At(int(e.X), int(e.Y)).Water() {
						t.Fatalf("ship on land: %d %.1f %.1f", e.U.ID, e.X, e.Y)
					}
				}
				g.Time = 6
				m.Tick(g, .1)
				if g.Over {
					t.Fatalf("startup defeat: %s", g.WinText)
				}
				for _, o := range m.scn.Objs {
					if o.Kind == "ragnar59" && arg(o.Args, 0) == "owned" && g.byLabel(arg(o.Args, 1)) == nil {
						t.Fatalf("capture building absent %v", o.Args)
					}
				}
				for j := 0; j < 50 && !g.Over; j++ {
					autoSolve(g, m)
					g.rebuildGrid()
					g.Time += 20
					m.Tick(g, .1)
				}
				if !g.Over || !strings.HasPrefix(g.WinText, "승리") {
					var left []string
					for i, o := range m.Obj {
						if !o.Done && !o.Optional && !o.Protect {
							left = append(left, m.scn.Objs[i].ID)
						}
					}
					t.Fatalf("not completable: %s %v", g.WinText, left)
				}
			})
		}
	}
}
func TestRagnarChoicesAndProduction59(t *testing.T) {
	g, m := ragnarGame59(t, 0, 1)
	p := g.P[0]
	p.Res = [4]float64{2000, 2000, 2000, 2000}
	if m.chooseRagnar59(g, "village1") {
		t.Fatal("remote agreement")
	}
	rgMoveTest59(g, ragnarCampaign59, "0.38,0.50")
	before := p.Res
	if !m.chooseRagnar59(g, "village1") || !rgOwned59(g, "서쪽 중심 회당") || p.Res[0] != before[0]-150 || p.Res[2] != before[2]-100 {
		t.Fatalf("village payment/ownership: choices=%v res=%v before=%v owned=%v", m.choicesRagnar59(g), p.Res, before, rgOwned59(g, "서쪽 중심 회당"))
	}
	if m.chooseRagnar59(g, "village1") {
		t.Fatal("repeated agreement")
	}
	rgMoveTest59(g, ragnarCampaign59, "0.62,0.27")
	if !m.chooseRagnar59(g, "raidvillage2") {
		t.Fatal("no war choice")
	}
	rgKillLabelTest59(g, "북쪽 중심 회당")
	if !g.Flags[rgFlag59("village2")] {
		t.Fatal("force route failed")
	}
	dock := g.byLabel("북해 선착장")
	if dock == nil || !g.CmdTrain(p, dock, 250, false) {
		t.Fatal("feudal longship not trainable")
	}
	if ok, _ := g.AgeReady(p); ok {
		t.Fatal("age cap not enforced")
	}
	g, m = ragnarGame59(t, 3, 1)
	p = g.P[0]
	p.Res = [4]float64{2000, 2000, 2000, 2000}
	b := rgBuilding59(g, 0, BStable, "", "0.27,0.48")
	if b == nil {
		t.Fatal("stable missing")
	}
	if g.CmdTrain(p, b, 448, false) {
		t.Fatal("cavalry before horses")
	}
	rgMoveTest59(g, "할프단", "0.51,0.47")
	if !m.chooseRagnar59(g, "horses") || !g.CmdTrain(p, b, 448, false) {
		t.Fatal("horse unlock failed")
	}
	for _, mi := range []int{1, 2} {
		g, _ := ragnarGame59(t, mi, 1)
		if ok, _ := g.CanBuildKind(g.P[0], BHouse); ok {
			t.Fatal("construction in escape/raid chapter")
		}
	}
}
func TestRagnarParisNegotiation59(t *testing.T) {
	g, m := ragnarGame59(t, 1, 1)
	if m.chooseRagnar59(g, "tribute") {
		t.Fatal("tribute before pressure")
	}
	for _, id := range []string{"river", "forts", "paris"} {
		i := m.objIndex(id)
		autoSolveRagnar59(g, m, i)
		g.rebuildGrid()
		g.Time += 1
		m.Tick(g, .1)
	}
	if !m.chooseRagnar59(g, "refuse") {
		t.Fatal("refusal unavailable")
	}
	if !m.chooseRagnar59(g, "tribute") || m.chooseRagnar59(g, "tribute") {
		t.Fatal("renegotiation/repeated tribute")
	}
	i := m.objIndex("escape")
	p := regionAt(g.Map.W, "0.08,0.50")
	for _, e := range g.Ents {
		if e.Owner == 0 && e.IsShip() {
			e.X, e.Y = p.X, p.Y
		}
	}
	rgMoveTest59(g, ragnarCampaign59, "0.08,0.50")
	if m.checkObj(g, i) {
		t.Fatal("unboarded hero counted")
	}
	rgBoardTest59(g, "0.08,0.50", 1, true)
	if !m.checkObj(g, i) {
		t.Fatal("boarded hero not counted")
	}
	// Optional warehouses genuinely lower the threshold, not the passenger requirement.
	var ships []*Ent
	for _, e := range g.Ents {
		if !e.Dead && e.Owner == 0 && e.IsShip() {
			ships = append(ships, e)
		}
	}
	hero := g.byLabel(ragnarCampaign59)
	keep := 0
	for _, e := range ships {
		if e.ID == hero.In || keep < 1 {
			if e.ID != hero.In {
				keep++
			}
			continue
		}
		e.X, e.Y = 100, 100
	}
	if m.checkObj(g, i) {
		t.Fatal("two ships accepted without stores")
	}
	rgKillLabelTest59(g, "원정 보급 창고 1")
	rgKillLabelTest59(g, "원정 보급 창고 2")
	j := m.objIndex("stores")
	if !m.checkObj(g, j) {
		t.Fatal("warehouses unavailable")
	}
	m.complete(g, j)
	if !m.checkObj(g, i) {
		t.Fatal("store reward ignored")
	}
}
func TestRagnarBoardingAndNavigation59(t *testing.T) {
	g, m := ragnarGame59(t, 2, 1)
	// Use actual garrison command/update, not just editing passenger counts.
	var ship *Ent
	for _, e := range g.Ents {
		if e.Owner == 0 && !e.Dead && e.U != nil && e.U.ID == 545 {
			ship = e
			break
		}
	}
	if ship == nil {
		t.Fatal("missing escape ship")
	}
	x := int(float64(g.Map.W) * .65)
	y := int(float64(g.Map.H) * .68)
	for yy := y - 3; yy < y+4; yy++ {
		if g.Map.At(x, yy) == TWater {
			y = yy
			break
		}
	}
	ship.X, ship.Y = float64(x)+.5, float64(y)+.5
	n := 0
	for _, u := range g.Ents {
		if u.Owner != 0 || u.Dead || u.T != EUnit || u.IsShip() || u.Hero {
			continue
		}
		u.X, u.Y = ship.X, ship.Y-1.1
		g.rebuildGrid()
		if !g.CmdGarrison(u, ship) {
			t.Fatal("boarding rejected")
		}
		for k := 0; k < 80 && u.In == 0; k++ {
			g.garrisonStep(u, .1)
		}
		if u.In != ship.ID {
			t.Fatalf("boarding failed at %v %v", u.X, u.Y)
		}
		n++
		if n == 5 {
			break
		}
	}
	if n != 5 {
		t.Fatal("passenger fixture")
	}
	if m.checkObj(g, m.objIndex("escape")) {
		t.Fatal("boarded but not escaped counted")
	}
	target := regionAt(g.Map.W, "0.92,0.86")
	g.CmdMove(ship, target.X, target.Y)
	for k := 0; k < 6000 && math.Hypot(ship.X-target.X, ship.Y-target.Y) > 2; k++ {
		g.updateUnit(ship, .05)
	}
	if math.Hypot(ship.X-target.X, ship.Y-target.Y) > 2 {
		t.Fatalf("sea route blocked %.1f %.1f", ship.X, ship.Y)
	}
	if !m.checkObj(g, m.objIndex("escape")) {
		t.Fatal("five boarded survivors not accepted")
	}
	// Ragnar may fall without aborting the survivors' operation.
	rgKillLabelTest59(g, ragnarCampaign59)
	g.Time = 10
	m.tickRagnar59(g)
	if g.Over {
		t.Fatal("Ragnar incorrectly protected in chapter 3")
	}
}
func TestRagnarSaveRewardsAndRename59(t *testing.T) {
	for mi := 0; mi < 8; mi++ {
		g, m := ragnarGame59(t, mi, 1)
		g.Time = 12
		autoSolve(g, m)
		g.rebuildGrid()
		m.Tick(g, .1)
		name, err := SaveGameTo(g)
		if err != nil {
			t.Fatal(err)
		}
		loaded, err := LoadGameFrom(name)
		DeleteSave(name)
		if err != nil {
			t.Fatal(err)
		}
		lm := loaded.S.Campaign
		if !lm.isRagnar59() || lm.MI != mi || loaded.P[0].RagnarChapter59 != mi+1 {
			t.Fatal("campaign not restored")
		}
		for i, o := range m.Obj {
			if o.Done != lm.Obj[i].Done || o.Hidden != lm.Obj[i].Hidden {
				t.Fatal("objective state lost")
			}
		}
		for k, v := range g.Flags {
			if loaded.Flags[k] != v {
				t.Fatal("flag lost")
			}
		}
		for j := 0; j < 50 && !loaded.Over; j++ {
			autoSolve(loaded, lm)
			loaded.rebuildGrid()
			loaded.Time += 20
			lm.Tick(loaded, .1)
		}
		if !strings.HasPrefix(loaded.WinText, "승리") {
			var left []string
			for i, o := range lm.Obj {
				if !o.Done && !o.Optional && !o.Protect {
					left = append(left, lm.scn.Objs[i].ID)
				}
			}
			t.Fatalf("chapter%d after load: %s left=%v choices=%v", mi+1, loaded.WinText, left, lm.choicesRagnar59(loaded))
		}
	}
	g, m := ragnarGame59(t, 0, 1)
	m.Obj[m.objIndex("rival")].Done = true
	m.victory(g, "ok")
	cfg := Config{}
	cfg.recordRagnar59(g)
	if !cfg.CampaignRewards59["ragnar:fleet"] {
		t.Fatal("reward not recorded")
	}
	next := buildMission(89, 1).Settings(1)
	next.CampaignRewards59 = cloneRewards59(cfg.CampaignRewards59)
	ng := NewGame(next)
	if ng.count(0, func(e *Ent) bool { return e.U != nil && e.U.ID == 250 }) != 9 {
		t.Fatal("fleet reward not applied")
	}
}

func TestRagnarFailureBoundaries59(t *testing.T) {
	// Captured buildings can subsequently be destroyed; there is no hidden immortality.
	g, m := ragnarGame59(t, 4, 1)
	rgKillLabelTest59(g, "요크 중심부")
	g.Time = 10
	m.Tick(g, .1)
	if !m.done59("city") || g.P[2].Diplomacy[3] != 1 || g.P[3].Diplomacy[2] != 1 {
		t.Fatal("York capture did not unite kings")
	}
	g.kill(g.byLabel("요크 중심부"), 2)
	m.Tick(g, .1)
	if !g.Over || strings.HasPrefix(g.WinText, "승리") {
		t.Fatal("lost York did not fail")
	}
	g, m = ragnarGame59(t, 3, 1)
	g.kill(g.byLabel("이바르"), 2)
	g.Time = 10
	m.Tick(g, .1)
	if g.Over {
		t.Fatal("one surviving commander must suffice")
	}
	g.kill(g.byLabel("할프단"), 2)
	m.Tick(g, .1)
	if !g.Over {
		t.Fatal("both commanders lost without defeat")
	}
	g, m = ragnarGame59(t, 2, 1)
	for _, e := range g.Ents {
		if !e.Dead && e.Owner == 0 && e.IsShip() {
			g.kill(e, 2)
		}
	}
	g.Time = 10
	m.Tick(g, .1)
	if !g.Over {
		t.Fatal("no escape ships")
	}
	g, m = ragnarGame59(t, 0, 1)
	g.kill(g.byLabel("북해 정착지"), 1)
	g.Time = 10
	m.Tick(g, .1)
	if g.Over {
		t.Fatal("rebuildable town-center loss incorrectly fatal")
	}
	for _, e := range g.Ents {
		if !e.Dead && e.Owner == 0 && e.IsVillager() {
			g.kill(e, 1)
		}
	}
	m.Tick(g, .1)
	if !g.Over {
		t.Fatal("economy annihilation without defeat")
	}
	g, m = ragnarGame59(t, 7, 1)
	rgKillLabelTest59(g, "웨식스 전초 진지")
	rgKillLabelTest59(g, "웨식스 보급소")
	g.Time = 10
	m.Tick(g, .1)
	if g.Over || m.chooseRagnar59(g, "wessexPeace") {
		t.Fatal("finale prematurely won")
	}
	g.Time += 91
	m.Tick(g, .1)
	if !g.Flags[rgFlag59("defeat")] || g.byLabel("에딩턴 전진 캠프") != nil {
		t.Fatal("historical defeat not executed")
	}
	if m.checkObj(g, m.objIndex("withdraw")) {
		t.Fatal("defeat alone completed retreat")
	}
	g.kill(g.byLabel("구스룸"), 2)
	m.Tick(g, .1)
	if !g.Over || strings.HasPrefix(g.WinText, "승리") {
		t.Fatal("dead Guthrum accepted")
	}
}
func TestRagnarRoutes59(t *testing.T) {
	for mi := 0; mi < 8; mi++ {
		g, m := ragnarGame59(t, mi, 1)
		hero := g.byLabel(m.scn.Heroes[0].Name)
		g.Map.Who = 0
		for _, at := range m.ragnarPoints59() {
			p := regionAt(g.Map.W, at)
			water := g.Map.At(int(p.X), int(p.Y)).Water()
			var start *Ent = hero
			if water {
				start = nil
				for _, e := range g.Ents {
					if e.Owner == 0 && !e.Dead && e.IsShip() {
						start = e
						break
					}
				}
				if start == nil {
					continue
				}
			}
			// Mission 2 deliberately has two banks; landings must use transports, so test the water lane separately.
			if mi == 1 && !water && p.Y > float64(g.Map.H)*.57 {
				continue
			}
			g.Map.FindPath(int(start.X), int(start.Y), int(p.X)-7, int(p.Y)-7, int(p.X)+7, int(p.Y)+7, water, false, 80000)
			if !g.Map.LastFound && (mi == 4 || mi == 5) && !water {
				// York and the East Anglian camp are fortifications: a legal siege must open their walls.
				for _, e := range g.Ents {
					if !e.Dead && e.T == EBuilding && e.Owner > 0 && wallFam(e.BK) != 0 {
						g.kill(e, 0)
					}
				}
				g.Map.FindPath(int(start.X), int(start.Y), int(p.X)-7, int(p.Y)-7, int(p.X)+7, int(p.Y)+7, water, false, 80000)
			}
			if !g.Map.LastFound {
				t.Errorf("chapter%d unreachable %s water=%v", mi+1, at, water)
			}
		}
	}
}
