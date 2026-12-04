package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func tacGame(mapType string, size int, seed int64, diff int, civs ...string) *Game {
	s := Settings{Mode: tacMode, MapType: mapType, MapSize: size, Difficulty: diff, Seed: seed}
	for i, c := range civs {
		s.Players = append(s.Players, PlayerSetup{CivKey: c, Color: i})
	}
	return NewGame(s)
}

// 시험은 문명·지도 이름을 직접 쓰지 않는다(판본마다 다르다).
func tcvPick(i int, ancient bool) string {
	var ks []string
	for _, c := range GD.Civs {
		if (c.Ancient == AncientOnly) == ancient {
			ks = append(ks, c.Key)
		}
	}
	return ks[i%len(ks)]
}
func tcv(i int) string  { return tcvPick(i, false) }
func tca(i int) string  { return tcvPick(i, true) }
func tmap(i int) string { ms := tacMaps(); return ms[(i*len(ms)/4)%len(ms)].Key }

// tacQuiet: 컴퓨터 지휘를 끈 두 사람짜리 판(규칙만 시험).
func tacQuiet(t *testing.T) *Game {
	t.Helper()
	g := tacGame(tmap(0), 120, 11, 2, tcv(0), tcv(1))
	for _, p := range g.P {
		p.AI = nil
	}
	if g.Tac == nil || len(g.Tac.Points) == 0 {
		t.Fatal("tactical state missing")
	}
	return g
}

func tacRun(g *Game, secs float64) {
	end := g.Time + secs
	for g.Time < end && !g.Over {
		g.Update(0.05)
	}
}

func tacLine(g *Game) string {
	line := fmt.Sprintf("t=%4.0f", g.Time)
	for _, p := range g.P {
		k, n := g.tacTeamPoints(teamOf(p))
		line += fmt.Sprintf(" | %s d%d tier%d sq%d/%d pts%d(v%d) score%.0f res%.0f/%.0f/%.0f k%d l%d", p.Civ.Key, p.aiDiff(), p.Age, p.Pop, p.PopCap, n, k[tacVictory], g.Tac.Score[teamOf(p)], p.Res[0], p.Res[2], p.Res[3], p.Kills, p.Lost)
	}
	return line
}

func (p *Player) aiDiff() int {
	if p.AI == nil {
		return -1
	}
	return p.AI.Diff
}

// tacFirstSquad: 플레이어의 첫 일반 분대.
func tacFirstSquad(t *testing.T, g *Game, pid int) *TacSquad {
	t.Helper()
	g.tacRefreshSquads()
	for _, sq := range g.tacSquadsOf(pid) {
		if !sq.Hero && sq.Size > 1 {
			return sq
		}
	}
	t.Fatal("no squad")
	return nil
}

func tacTeleport(g *Game, sq *TacSquad, x, y float64) {
	for i, e := range sq.alive() {
		fx, fy, _ := g.Map.FreeNear(int(x)+i%3-1, int(y)+i/3-1, false)
		e.X, e.Y = float64(fx)+0.5, float64(fy)+0.5
		e.Ord, e.Path, e.Tgt = OIdle, nil, 0
	}
	g.rebuildGrid()
}

// 모드 진입: 본부는 문명 기념물, 방어탑 4기, 주민·채집 자원 없음, 지도 제한.
func TestTacticalSetup(t *testing.T) {
	if modeName(tacMode) != "전술 전투" {
		t.Fatal("mode not listed")
	}
	maps := tacMaps()
	if len(maps) < 3 {
		t.Fatalf("too few land maps: %v", maps)
	}
	for _, m := range maps {
		if d := mapDefOf(m.Key); d.Naval || d.Island || d.Nomad || d.Mask != nil {
			t.Errorf("map %s is not a plain land map", m.Key)
		}
	}
	// 물 지도를 고르면 육지 지도로 바뀐다
	var water string
	for _, d := range mapDefs {
		if d.Naval && d.Shape != nil {
			water = d.Key
			break
		}
	}
	if g := tacGame(water, 96, 5, 1, tcv(0), tcv(3)); !tacMapOK(g.Map.Kind) {
		t.Errorf("naval map %q was not replaced: %s", water, g.Map.Kind)
	}
	for _, civs := range [][]string{{tcv(0), tcv(1)}, {tca(0), tca(1)}, {tcv(4), tcv(5), tcv(2)}} {
		s := Settings{Mode: tacMode, MapType: tmap(0), MapSize: 120, Seed: 3, Ancient: GD.CivByKey[civs[0]].Ancient == AncientOnly}
		for i, c := range civs {
			s.Players = append(s.Players, PlayerSetup{CivKey: c, Color: i})
		}
		g := NewGame(s)
		for _, p := range g.P {
			hq := g.tacHQ(p.ID)
			if hq == nil || hq.BK != BWonder || hq.TacRole != tacRoleHQ || !hq.Built {
				t.Fatalf("%s: headquarters is not the civilisation's monument: %+v", p.Civ.Key, hq)
			}
			if hq.Name() != "본부 ("+p.Civ.Wonder.Name+")" || p.Civ.Wonder.Name == "" {
				t.Errorf("%s: headquarters name %q", p.Civ.Key, hq.Name())
			}
			towers := g.count(p.ID, func(e *Ent) bool { return e.T == EBuilding && e.TacRole == tacRoleHQTower })
			if towers != tacHQTowers {
				t.Errorf("%s: %d headquarters towers", p.Civ.Key, towers)
			}
			if n := g.count(p.ID, func(e *Ent) bool { return e.IsVillager() || e.T == EBuilding && e.BK == BTownCenter }); n != 0 {
				t.Errorf("%s: %d settlers/town halls in tactical mode", p.Civ.Key, n)
			}
			if p.Age != 1 || p.Res != [4]float64{tacStartSupply, 0, tacStartStrategic, tacStartCommand} {
				t.Errorf("%s: start age %d res %v", p.Civ.Key, p.Age, p.Res)
			}
			heroes, squads := 0, 0
			for _, sq := range g.tacSquadsOf(p.ID) {
				if sq.Hero {
					heroes++
				} else {
					squads++
				}
				if len(sq.members) != sq.Size {
					t.Errorf("%s: squad %d has %d/%d", p.Civ.Key, sq.ID, len(sq.members), sq.Size)
				}
			}
			if heroes != 1 || squads != tacStartSquads || p.Pop != squads {
				t.Errorf("%s: commander %d squads %d pop %d", p.Civ.Key, heroes, squads, p.Pop)
			}
			if g.Tac.Score[teamOf(p)] != tacScoreStart {
				t.Errorf("score %v", g.Tac.Score)
			}
		}
		for _, e := range g.Ents {
			if e.T == ENature && (e.NK == NGold || e.NK == NStone || e.NK == NBerry || e.NK == NSheep || e.NK == NRelic) {
				t.Fatalf("gatherable resource %v on a tactical map", e.NK)
			}
		}
	}
	// 캠페인은 전술 전투가 될 수 없다
	m := buildMission(0, 0)
	s := m.Settings(1)
	s.Mode = tacMode
	if g := NewGame(s); g.Tac != nil || g.S.Mode == tacMode {
		t.Error("campaign became tactical")
	}
}

// 거점: 지도 크기에 따라 5~9개에 특수 거점(감시탑·치료소)이 플레이어마다 하나씩, 같은 상대 위치, 모든 본부에서 걸어서 닿음.
func TestTacticalPoints(t *testing.T) {
	want := map[int]int{96: 9, 120: 9, 144: 11, 168: 11, 200: 13}
	for _, m := range []string{tmap(0), tmap(1), tmap(2)} {
		for size, n := range want {
			g := tacGame(m, size, int64(size)+3, 1, tcv(0), tcv(2))
			pts := g.Tac.Points
			if len(pts) != n {
				t.Errorf("%s %d: %d points, want %d", m, size, len(pts), n)
			}
			kinds := [tacKinds]int{}
			for _, pt := range pts {
				kinds[pt.Kind]++
				if e := g.E(pt.EntID); e == nil || e.NK != NMonument || e.Name() != tacPointNames[pt.Kind] {
					t.Errorf("%s %d: point marker missing", m, size)
				}
			}
			if kinds[tacSupply] == 0 || kinds[tacStrategic] == 0 || kinds[tacVictory] == 0 || kinds[tacVictory]%2 != 1 || kinds[tacWatch] != 2 || kinds[tacHospital] != 2 {
				t.Errorf("%s %d: kinds %v", m, size, kinds)
			}
			// 공평: 종류별로 본부에서 거점까지의 거리 목록이 두 플레이어에게 거의 같다
			h0, h1 := g.tacHQ(0), g.tacHQ(1)
			for k := 0; k < tacKinds; k++ {
				var s0, s1 float64
				for _, pt := range pts {
					if pt.Kind == k {
						s0 += math.Hypot(pt.X-h0.CX(), pt.Y-h0.CY())
						s1 += math.Hypot(pt.X-h1.CX(), pt.Y-h1.CY())
					}
				}
				if math.Abs(s0-s1) > math.Max(6*float64(kinds[k]), 0.15*math.Max(s0, s1)) {
					t.Errorf("%s %d kind %d: distance sums %.1f vs %.1f", m, size, k, s0, s1)
				}
			}
			for _, hq := range []*Ent{h0, h1} {
				reach := g.tacReach(hq)
				for _, pt := range pts {
					ok := false
					for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
						ok = ok || reach[g.Map.I(int(pt.X)+d[0], int(pt.Y)+d[1])]
					}
					if !ok {
						t.Errorf("%s %d: point at %.0f,%.0f unreachable from player %d", m, size, pt.X, pt.Y, hq.Owner)
					}
				}
			}
		}
	}
	// 여럿이 할 때도 한도(13개) 안
	for np := 3; np <= 8; np++ {
		civs := []string{tcv(0), tcv(2), tcv(3), tcv(1), tcv(4), tcv(6), tcv(5), tcv(7)}[:np]
		g := tacGame(tmap(0), 168, 21, 1, civs...)
		if n := len(g.Tac.Points); n < 4 || n > tacMaxPoints {
			t.Errorf("%d players: %d points", np, n)
		}
	}
}

// 점령: 한 팀만 있으면 진행, 두 팀이 있으면 멈춤, 주인이 있는 거점은 먼저 중립이 된다.
func TestTacticalCapture(t *testing.T) {
	g := tacQuiet(t)
	pt := &g.Tac.Points[0]
	a, b := tacFirstSquad(t, g, 0), tacFirstSquad(t, g, 1)
	tacTeleport(g, a, pt.X+1.5, pt.Y+1.5)
	for _, e := range a.alive() {
		e.Stand = true
	}
	tacRun(g, 2)
	if pt.Prog <= 0 || pt.CapBy != 0 || pt.Owner != -1 {
		t.Fatalf("capture did not start: %+v", *pt)
	}
	tacRun(g, tacCaptureSec)
	if pt.Owner != 0 {
		t.Fatalf("point not captured: %+v", *pt)
	}
	// 두 팀이 함께 있으면 멈춘다(서로 싸우지 않게 무적으로)
	g.P[0].Eco.Invincible, g.P[1].Eco.Invincible = true, true
	tacTeleport(g, b, pt.X-1.5, pt.Y-1.5)
	tacRun(g, 5)
	if !pt.Fight || pt.Owner != 0 || pt.Prog != 0 {
		t.Fatalf("contested point changed: %+v", *pt)
	}
	// 수비가 떠나면 상대가 먼저 중립으로 만든 뒤 점령한다
	hq := g.tacHQ(0)
	tacTeleport(g, a, hq.CX(), hq.Y-3)
	tacTeleport(g, b, pt.X-1.5, pt.Y-1.5)
	for _, e := range b.alive() {
		e.Stand = true
	}
	sawNeutral := false
	for i := 0; i < 20*90 && pt.Owner != 1; i++ {
		g.Update(0.05)
		if pt.Owner == -1 {
			sawNeutral = true
		}
	}
	if pt.Owner != 1 || !sawNeutral {
		t.Fatalf("enemy capture failed (neutral seen %v): %+v", sawNeutral, *pt)
	}
	// 퇴각 중인 분대는 점령하지 못한다
	g2 := tacQuiet(t)
	p2 := &g2.Tac.Points[1]
	s2 := tacFirstSquad(t, g2, 0)
	tacTeleport(g2, s2, p2.X+1.5, p2.Y+1.5)
	s2.Retreat = true
	g2.tacRefreshSquads()
	for i := 0; i < 8; i++ {
		g2.tacCaptureTick(0.25)
	}
	if p2.Prog != 0 {
		t.Errorf("retreating squad captured: %+v", *p2)
	}
}

// 수입: 주민 없이 자동으로 들어오고, 거점 종류에 따라 늘어난다.
func TestTacticalIncome(t *testing.T) {
	g := tacQuiet(t)
	p := g.P[0]
	before := p.Res
	tacRun(g, 60)
	got := [3]float64{p.Res[0] - before[0], p.Res[2] - before[2], p.Res[3] - before[3]}
	want := [3]float64{tacBaseSupply * 60, tacBaseStrategic * 60, tacBaseCommand * 60}
	for i := range got {
		if math.Abs(got[i]-want[i]) > want[i]*0.03+0.1 {
			t.Errorf("base income %d: got %.1f want %.1f", i, got[i], want[i])
		}
	}
	if p.Res[1] != 0 {
		t.Errorf("unused resource changed: %v", p.Res)
	}
	s0, r0, c0 := g.tacIncome(p)
	for i := range g.Tac.Points {
		g.Tac.Points[i].Owner = 0
	}
	s1, r1, c1 := g.tacIncome(p)
	if !(s1 > s0 && r1 > r0 && c1 > c0) {
		t.Errorf("points did not raise income: %.2f %.2f %.2f -> %.2f %.2f %.2f", s0, r0, c0, s1, r1, c1)
	}
	es, er, _ := g.tacIncome(g.P[1])
	if es != s0 || er != r0 {
		t.Errorf("enemy income changed")
	}
	if g.count(0, func(e *Ent) bool { return e.IsVillager() }) != 0 {
		t.Error("settlers exist")
	}
}

// 승리 점수와 두 승리 조건.
func TestTacticalScoreAndVictory(t *testing.T) {
	g := tacQuiet(t)
	t0, t1 := teamOf(g.P[0]), teamOf(g.P[1])
	tacRun(g, 5)
	if g.Tac.Score[t0] != tacScoreStart || g.Tac.Score[t1] != tacScoreStart {
		t.Fatalf("score moved without points: %v", g.Tac.Score)
	}
	for i := range g.Tac.Points {
		if g.Tac.Points[i].Kind == tacVictory {
			g.Tac.Points[i].Owner = 0
			break
		}
	}
	if d := g.tacDrain(t1); math.Abs(d-(tacDrainPerVP+tacDrainMajority)) > 1e-9 || g.tacDrain(t0) != 0 {
		t.Fatalf("drain %v / %v", d, g.tacDrain(t0))
	}
	tacRun(g, 20)
	lost := tacScoreStart - g.Tac.Score[t1]
	if math.Abs(lost-20*(tacDrainPerVP+tacDrainMajority)) > 0.6 || g.Tac.Score[t0] != tacScoreStart {
		t.Fatalf("after 20s: %v (lost %.2f)", g.Tac.Score, lost)
	}
	// (a) 점수 0
	g.Tac.Score[t1] = 0.2
	tacRun(g, 3)
	if !g.Over || g.Winner != t0 || !g.P[1].Defeated || g.P[0].Defeated {
		t.Fatalf("score victory: over=%v winner=%d %q", g.Over, g.Winner, g.WinText)
	}
	t.Logf("score victory: %q", g.WinText)
	// (b) 본부 파괴
	g = tacQuiet(t)
	tacRun(g, 2)
	g.kill(g.tacHQ(1), 0)
	tacRun(g, 1)
	if !g.Over || g.Winner != teamOf(g.P[0]) || !g.P[1].Defeated {
		t.Fatalf("headquarters victory: over=%v winner=%d %q", g.Over, g.Winner, g.WinText)
	}
	if g.Tac.Score[teamOf(g.P[1])] <= 0 {
		t.Error("score should not be needed for a headquarters victory")
	}
	t.Logf("headquarters victory: %q", g.WinText)
	// 팀전: 한 명의 본부가 무너져도 팀은 남는다
	s := Settings{Mode: tacMode, MapType: tmap(0), MapSize: 144, Seed: 4}
	for i, c := range []string{tcv(0), tcv(1), tcv(2), tcv(3)} {
		s.Players = append(s.Players, PlayerSetup{CivKey: c, Color: i, Team: 1 + i/2})
	}
	g = NewGame(s)
	for _, p := range g.P {
		p.AI = nil
	}
	tacRun(g, 1)
	g.kill(g.tacHQ(2), 0)
	tacRun(g, 1)
	if g.Over || !g.P[2].Defeated || g.P[3].Defeated {
		t.Fatalf("team game: over=%v defeated=%v/%v", g.Over, g.P[2].Defeated, g.P[3].Defeated)
	}
	g.kill(g.tacHQ(3), 0)
	tacRun(g, 1)
	if !g.Over || g.Winner != 1 {
		t.Fatalf("team game end: over=%v winner=%d", g.Over, g.Winner)
	}
}

// 본부는 튼튼하고, 본부와 방어탑은 다가온 적을 쏜다.
func TestTacticalHeadquartersDefence(t *testing.T) {
	g := tacQuiet(t)
	p0, p1 := g.P[0], g.P[1]
	hq := g.tacHQ(1)
	base := buildingStats(p1, BWonder)
	if hq.St.HP < base.HP*tacHQHPMul-1 || hq.St.Armors[4] < base.Armors[4]+tacHQArmor || hq.St.Armors[3] < base.Armors[3]+tacHQArmor {
		t.Fatalf("headquarters stats: hp %.0f (base %.0f) armour %v", hq.St.HP, base.HP, hq.St.Armors)
	}
	t.Logf("monument base HP %.0f -> headquarters HP %.0f, armour +%.0f, damage x%.2f", base.HP, hq.St.HP, tacHQArmor, tacHQDamageMul)
	var tower *Ent
	for _, e := range g.Ents {
		if e.Owner == 1 && e.TacRole == tacRoleHQTower {
			tower = e
		}
	}
	plain := buildingStats(p1, BTower)
	if tower.St.HP < plain.HP*tacTowerHPMul-1 || tower.St.Atk <= plain.Atk || tower.St.Rng < plain.Rng+tacTowerRangeAdd {
		t.Fatalf("tower stats %+v vs %+v", tower.St, plain)
	}
	// 같은 공격을 일반 기념물과 본부에 가해 본다
	att := g.SpawnUnit(0, 38, hq.X-2, hq.Y-2)
	before := hq.HP
	for i := 0; i < 20; i++ {
		g.dealDamage(0, att.ID, att.St, hq, 1)
	}
	tough := before - hq.HP
	normal := 20 * calcDamage(att.St, base)
	if tough > normal*tacHQDamageMul+1e-6 || tough <= 0 {
		t.Fatalf("headquarters took %.1f, plain monument would take %.1f", tough, normal)
	}
	g.kill(att, -1)
	// 수비 분대를 없애고, 적 분대를 본부 옆에 세운다: 건물만으로 요격해야 한다
	for _, e := range g.Ents {
		if e.Owner == 1 && e.T == EUnit {
			g.kill(e, -1)
		}
	}
	tacRun(g, 3)
	sq := g.tacSpawnSquad(p0, 77, hq.X-3, hq.CY(), false)
	sq2 := g.tacSpawnSquad(p0, 77, hq.CX(), hq.Y-3, false)
	for _, e := range append(sq.alive(), sq2.alive()...) {
		g.CmdAttack(e, hq)
	}
	hp0 := hq.HP
	shotsHQ, shotsTower := 0, 0
	seenProj := map[*Projectile]bool{}
	for i := 0; i < 20*60; i++ {
		g.Update(0.05)
		for _, pr := range g.Proj {
			if src := g.byID[pr.Src]; src != nil && !seenProj[pr] {
				seenProj[pr] = true
				switch src.TacRole {
				case tacRoleHQ:
					shotsHQ++
				case tacRoleHQTower:
					shotsTower++
				}
			}
		}
	}
	g.tacRefreshSquads()
	left := 0
	for _, s := range g.tacSquadsOf(0) {
		if s.ID == sq.ID || s.ID == sq2.ID {
			left += len(s.alive())
		}
	}
	t.Logf("60s assault by 2 squads: headquarters %.0f -> %.0f (%.2f%%), attackers left %d/%d, shots seen hq=%d towers=%d",
		hp0, hq.HP, 100*(hp0-hq.HP)/hq.St.HP, left, sq.Size+sq2.Size, shotsHQ, shotsTower)
	if shotsHQ == 0 || shotsTower == 0 {
		t.Errorf("defences did not fire: hq=%d towers=%d", shotsHQ, shotsTower)
	}
	if left >= sq.Size+sq2.Size {
		t.Error("attackers took no losses")
	}
	if (hp0-hq.HP)/hq.St.HP > 0.05 {
		t.Errorf("headquarters lost %.1f%% to two infantry squads", 100*(hp0-hq.HP)/hq.St.HP)
	}
	if g.Over {
		t.Error("game ended")
	}
}

// 분대: 크기는 유닛 데이터에서, 생산은 분대 단위, 인구는 분대 수.
func TestTacticalSquads(t *testing.T) {
	if a, b, c := tacSquadSize(GD.Units[93]), tacSquadSize(GD.Units[38]), tacSquadSize(GD.Units[280]); !(a > b && b > c && c == 1) {
		t.Fatalf("squad sizes spear %d knight %d siege %d", a, b, c)
	}
	g := tacQuiet(t)
	p := g.P[0]
	hq := g.tacHQ(0)
	for _, e := range g.Ents {
		if e.Owner == 0 && e.T == EUnit && e.Squad == 0 {
			t.Fatalf("unit %s outside a squad", e.U.Name)
		}
	}
	// 건설: 일꾼 없이 본부 둘레에만
	if ok, why := g.CanBuildKind(p, BHouse); ok {
		t.Errorf("house allowed: %s", why)
	}
	x, y := int(hq.X)-6, int(hq.Y)+2
	if !g.CanPlace(p, BBarracks, x, y) {
		t.Fatalf("cannot place training hall next to headquarters")
	}
	if g.CanPlace(p, BBarracks, int(g.Tac.Points[0].X)+4, int(g.Tac.Points[0].Y)+4) {
		t.Error("training hall allowed far from headquarters")
	}
	if g.CanPlace(p, BTownCenter, int(g.Tac.Points[0].X)+4, int(g.Tac.Points[0].Y)+3) {
		t.Error("forward base allowed at a point that is not held")
	}
	res := p.Res
	b := g.PlaceOrder(p, BBarracks, x, y, nil)
	if b == nil || b.Built || p.Res[0] != res[0]-tacBldCost[BBarracks].F {
		t.Fatalf("place order failed: %+v res %v", b, p.Res)
	}
	tacRun(g, tacBuildSec+1)
	if !b.Built || b.HP != b.St.HP {
		t.Fatalf("building did not finish on its own: %.2f", b.Progress)
	}
	g.Tac.Points[0].Owner = 0
	for i := range p.Explored {
		p.Explored[i] = true
	}
	fx, fy := -1, -1
	for dy := -12; dy <= 9 && fx < 0; dy++ {
		for dx := -12; dx <= 9; dx++ {
			if x, y := int(g.Tac.Points[0].X)+dx, int(g.Tac.Points[0].Y)+dy; g.CanPlace(p, BTownCenter, x, y) {
				fx, fy = x, y
				break
			}
		}
	}
	if fx < 0 {
		t.Fatal("forward base not allowed at a held point")
	}
	p.Res = [4]float64{2000, 0, 2000, 500}
	fb := g.PlaceOrder(p, BTownCenter, fx, fy, nil)
	if fb == nil || fb.TacRole != tacRoleFwd || fb.Name() != "전진기지" {
		t.Fatalf("forward base: %+v", fb)
	}
	// 생산
	opts := g.tacUnitOptions(p, false)
	if len(opts) == 0 {
		t.Fatal("nothing to train")
	}
	u := GD.Units[opts[0].UID]
	cost := p.UnitCost(u)
	n := tacSquadSize(u)
	if cost.W != 0 || cost.S != 0 || cost.F <= 0 {
		t.Fatalf("squad cost not in tactical resources: %v", cost)
	}
	p.Res = [4]float64{2000, 0, 2000, 500}
	pop := p.Pop
	if !g.CmdTrain(p, b, u.ID, false) {
		t.Fatal("train failed")
	}
	if p.Res[0] != 2000-cost.F || p.Res[2] != 2000-cost.G {
		t.Errorf("paid %v for %v", p.Res, cost)
	}
	units := g.count(0, func(e *Ent) bool { return e.T == EUnit })
	tacRun(g, tacTrainSec(u, false)+1)
	if got := g.count(0, func(e *Ent) bool { return e.T == EUnit }); got != units+n || p.Pop != pop+1 {
		t.Fatalf("squad of %d: units %d -> %d, squads %d -> %d", n, units, got, pop, p.Pop)
	}
	// 분대 한도
	for i := 0; i < 40; i++ {
		g.CmdTrain(p, b, u.ID, false)
		tacRun(g, 0.5)
		if q := g.tacQueued(0); g.tacSquadCount(0)+q > g.tacSquadCap(p) {
			t.Fatalf("over the squad limit: %d+%d > %d", g.tacSquadCount(0), q, g.tacSquadCap(p))
		}
		b.BQueue = nil
		p.Res[0] = 2000
	}
	// 주민과 연구는 없다
	if g.CmdTrain(p, fb, 83, false) || g.CmdTrain(p, hq, 83, false) {
		t.Error("settler trained")
	}
	if len(g.TechOptions(p, b)) != 0 {
		t.Error("research offered")
	}
	// 분대 단위 선택
	var h HUD
	h.g = g
	sq := tacFirstSquad(t, g, 0)
	sq.members[0].Sel = true
	h.refreshSel()
	if len(h.sel) != len(sq.alive()) {
		t.Errorf("selecting one member selected %d of %d", len(h.sel), len(sq.alive()))
	}
	// 전멸
	tacRun(g, 0.5)
	pop = p.Pop
	for _, e := range sq.alive() {
		g.kill(e, 1)
	}
	tacRun(g, 1)
	if g.Tac.Squads[sq.ID] != nil || p.Pop != pop-1 {
		t.Errorf("wiped squad still listed (pop %d -> %d)", pop, p.Pop)
	}
}

// 기술 단계: 본부에서 올리고, 병종 계열이 따라 오른다.
func TestTacticalTiers(t *testing.T) {
	g := tacQuiet(t)
	p := g.P[0]
	sq := tacFirstSquad(t, g, 0)
	uid0 := sq.UID
	if ok, _ := g.TacTierUp(p); ok {
		t.Fatal("tier up without resources")
	}
	if ok, _ := g.CanBuildKind(p, BSiege); ok {
		t.Error("siege workshop at tier 1")
	}
	n1 := len(g.tacUnitOptions(p, true))
	p.Res = [4]float64{5000, 0, 5000, 500}
	if ok, why := g.TacTierUp(p); !ok {
		t.Fatal(why)
	}
	if p.Res[0] != 5000-tacTierCost[0].F || p.Res[3] != 500-tacTierCost[0].S {
		t.Errorf("tier cost: %v", p.Res)
	}
	capBefore := g.tacSquadCap(p)
	tacRun(g, tacTier2Sec+1)
	if p.Age != 2 || g.tacSquadCap(p) != capBefore+tacSquadCapTier {
		t.Fatalf("tier %d cap %d", p.Age, g.tacSquadCap(p))
	}
	g.tacRefreshSquads()
	if sq.UID == uid0 || len(g.tacUnitOptions(p, true)) <= n1 {
		t.Errorf("lines did not advance: squad unit %d -> %d, options %d -> %d", uid0, sq.UID, n1, len(g.tacUnitOptions(p, true)))
	}
	g.TacTierUp(p)
	tacRun(g, tacTier3Sec+1)
	if p.Age != 3 {
		t.Fatalf("tier %d", p.Age)
	}
	if ok, _ := g.TacTierUp(p); ok {
		t.Error("tier 4")
	}
}

// 퇴각: 빠르게 본부로, 피해 감소, 도착하면 끝.
func TestTacticalRetreat(t *testing.T) {
	g := tacQuiet(t)
	sq := tacFirstSquad(t, g, 0)
	hq := g.tacHQ(0)
	pt := g.Tac.Points[0]
	tacTeleport(g, sq, pt.X+2, pt.Y+2)
	m := sq.alive()[0]
	spd := g.unitSpeed(m)
	enemy := g.SpawnUnit(1, 4, pt.X+4, pt.Y+2)
	hp := m.HP
	g.dealDamage(1, enemy.ID, enemy.St, m, 1)
	full := hp - m.HP
	if !g.TacRetreat(sq) {
		t.Fatal("retreat refused")
	}
	if !m.tacRet || math.Abs(g.unitSpeed(m)-spd*tacRetreatSpeed) > 1e-9 {
		t.Fatalf("retreat speed %.3f, normal %.3f", g.unitSpeed(m), spd)
	}
	hp = m.HP
	g.dealDamage(1, enemy.ID, enemy.St, m, 1)
	if got := hp - m.HP; math.Abs(got-full*tacRetreatDamage) > 1e-9 {
		t.Fatalf("damage while retreating %.2f, normal %.2f", got, full)
	}
	g.kill(enemy, -1)
	if g.TacRetreat(sq) {
		t.Error("retreat ordered twice")
	}
	start := g.Time
	for i := 0; i < 20*120 && sq.Retreat; i++ {
		g.Update(0.05)
	}
	x, y := sq.center()
	if _, d := g.tacNearestBase(0, x, y); sq.Retreat || d > 6 {
		t.Fatalf("retreat not finished: retreat=%v distance %.1f", sq.Retreat, d)
	}
	if m.tacRet || g.unitSpeed(m) > spd+1e-9 {
		t.Error("retreat state left on")
	}
	t.Logf("retreat took %.0fs from %.0f tiles", g.Time-start, math.Hypot(pt.X-hq.CX(), pt.Y-hq.CY()))
}

// 보충: 기지 근처에서만, 새 분대보다 싸게, 정원까지.
func TestTacticalReinforce(t *testing.T) {
	g := tacQuiet(t)
	p := g.P[0]
	sq := tacFirstSquad(t, g, 0)
	pt := g.Tac.Points[0]
	tacTeleport(g, sq, pt.X+2, pt.Y+2)
	ms := sq.alive()
	g.kill(ms[0], 1)
	g.kill(ms[1], 1)
	tacRun(g, 0.5)
	if ok, why := g.TacReinforce(sq); ok || why == "" {
		t.Fatalf("reinforced away from base")
	}
	hq := g.tacHQ(0)
	tacTeleport(g, sq, hq.X-3, hq.CY())
	u := GD.Units[sq.UID]
	one := tacMemberCost(p, u)
	sqCost := p.UnitCost(u)
	if one.F*float64(sq.Size) >= sqCost.F || one.F <= 0 {
		t.Fatalf("reinforcing is not cheaper: member %v, squad %v of %d", one, sqCost, sq.Size)
	}
	res := p.Res
	if ok, why := g.TacReinforce(sq); !ok {
		t.Fatal(why)
	}
	if sq.Pending != 2 || math.Abs(res[0]-p.Res[0]-2*one.F) > 0.5 {
		t.Fatalf("pending %d paid %.0f want %.0f", sq.Pending, res[0]-p.Res[0], 2*one.F)
	}
	if ok, _ := g.TacReinforce(sq); ok {
		t.Error("reinforced twice")
	}
	tacRun(g, 2*tacReinforceSec+2)
	if len(sq.alive()) != sq.Size || sq.Pending != 0 {
		t.Fatalf("squad %d/%d pending %d", len(sq.alive()), sq.Size, sq.Pending)
	}
	for _, e := range sq.alive() {
		if e.Squad != sq.ID {
			t.Error("new member not in squad")
		}
	}
	t.Logf("member %v vs squad %v (%d members): %.0f%% of a new squad's share", one, sqCost, sq.Size, 100*one.F*float64(sq.Size)/sqCost.F)
	// 자원이 없으면 보충하지 못한다
	g.kill(sq.alive()[0], 1)
	tacRun(g, 0.5)
	p.Res = [4]float64{}
	if ok, _ := g.TacReinforce(sq); ok {
		t.Error("reinforced for free")
	}
	// 기지 근처에서는 다친 분대원이 회복한다
	m := sq.alive()[0]
	m.HP = m.St.HP * 0.5
	sq.hurtT = -100
	tacRun(g, 10)
	if m.HP <= m.St.HP*0.5 {
		t.Error("no healing near base")
	}
}

// 숙련도 4단계: 준 피해로 오르고, 능력치가 오른다.
func TestTacticalVeterancy(t *testing.T) {
	if len(tacVetNames) != 4 {
		t.Fatal("four ranks expected")
	}
	g := tacQuiet(t)
	sq := tacFirstSquad(t, g, 0)
	m := sq.alive()[0]
	base := *m.St
	// 싸워서 경험치를 얻는다
	dummy := g.SpawnUnit(1, 38, m.X+1, m.Y)
	g.P[1].Eco.Invincible = false
	for i := 0; i < 5; i++ {
		g.dealDamage(0, m.ID, m.St, dummy, 1)
	}
	if sq.XP <= 0 {
		t.Fatal("no experience from damage")
	}
	g.kill(dummy, -1)
	var hp, atk []float64
	for r := 1; r <= 3; r++ {
		sq.XP = tacVetXP[r-1]
		tacRun(g, 0.5)
		if sq.Rank != r || int(m.Vet) != r {
			t.Fatalf("rank %d, member %d, want %d", sq.Rank, m.Vet, r)
		}
		hp, atk = append(hp, m.St.HP), append(atk, m.St.Atk)
		if m.St.HP <= base.HP || m.St.Atk <= base.Atk || m.St.Reload >= base.Reload {
			t.Fatalf("rank %d stats not raised: %+v vs %+v", r, m.St, base)
		}
	}
	if !(hp[0] < hp[1] && hp[1] < hp[2] && atk[0] < atk[1] && atk[1] < atk[2]) {
		t.Errorf("ranks not increasing: hp %v atk %v", hp, atk)
	}
	sq.XP = 1e9
	tacRun(g, 1)
	if sq.Rank != 3 {
		t.Errorf("rank above 3: %d", sq.Rank)
	}
	// 다른 분대·다른 모드의 능력치는 그대로
	other := g.P[0].Stats(m.U)
	if other.HP != base.HP || other.Atk != base.Atk {
		t.Error("base stats were modified")
	}
	// 보충된 인원도 분대 숙련도를 따른다
	hq := g.tacHQ(0)
	tacTeleport(g, sq, hq.X-3, hq.CY())
	g.kill(sq.alive()[1], 1)
	tacRun(g, 0.5)
	g.P[0].Res = [4]float64{999, 0, 999, 0}
	g.TacReinforce(sq)
	tacRun(g, tacReinforceSec+1)
	for _, e := range sq.alive() {
		if e.Vet != 3 {
			t.Errorf("member rank %d", e.Vet)
		}
	}
	t.Logf("ranks %v: hp %.0f -> %v, attack %.1f -> %v", tacVetNames, base.HP, hp, base.Atk, atk)
}

// 지휘관: 시작할 때 한 명, 쓰러지면 본부에서 다시 부른다.
func TestTacticalCommander(t *testing.T) {
	g := tacQuiet(t)
	p := g.P[0]
	hq := g.tacHQ(0)
	uid := tacCommanderID(p.Civ)
	var hero *Ent
	for _, e := range g.Ents {
		if e.Owner == 0 && e.T == EUnit && e.U.ID == uid {
			hero = e
		}
	}
	if hero == nil || !hero.Hero || hero.Squad == 0 {
		t.Fatalf("no commander: %+v", hero)
	}
	p.Res = [4]float64{999, 0, 999, 999}
	if g.CmdTrain(p, hq, uid, true) {
		t.Fatal("second commander")
	}
	g.kill(hero, 1)
	tacRun(g, 3)
	res := p.Res
	if !g.CmdTrain(p, hq, uid, true) {
		t.Fatal("cannot re-summon the commander at headquarters")
	}
	if got := (Cost{F: res[0] - p.Res[0], G: res[2] - p.Res[2], S: res[3] - p.Res[3]}); math.Abs(got.F-tacCommanderCost.F) > 2 || math.Abs(got.S-tacCommanderCost.S) > 1 {
		t.Errorf("commander cost %v", got)
	}
	pop := p.Pop
	tacRun(g, tacCommanderSec+2)
	n := g.count(0, func(e *Ent) bool { return e.T == EUnit && e.U.ID == uid && e.Hero })
	if n != 1 || p.Pop != pop {
		t.Fatalf("commanders %d, squads %d -> %d", n, pop, p.Pop)
	}
}

// 저장·불러오기: 전술 전투 상태가 그대로 돌아온다.
func TestTacticalSaveLoad(t *testing.T) {
	g := tacGame(tmap(1), 120, 5, 2, tcv(0), tcv(2))
	g.P[0].Human = true
	tacRun(g, 240)
	sq := tacFirstSquad(t, g, 0)
	sq.XP = tacVetXP[0] + 1
	tacRun(g, 1)
	g.Tac.TierT[1] = 3
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name)
	l, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	if l.Tac == nil || l.S.Mode != tacMode {
		t.Fatal("tactical state lost")
	}
	cmp := func(what string, a, b interface{}) {
		if fmt.Sprint(a) != fmt.Sprint(b) {
			t.Errorf("%s: %v != %v", what, a, b)
		}
	}
	cmp("points", g.Tac.Points, l.Tac.Points)
	cmp("score", g.Tac.Score, l.Tac.Score)
	cmp("tier timers", g.Tac.TierT, l.Tac.TierT)
	cmp("next squad", g.Tac.NextSquad, l.Tac.NextSquad)
	cmp("squads", len(g.Tac.Squads), len(l.Tac.Squads))
	for id, a := range g.Tac.Squads {
		b := l.Tac.Squads[id]
		if b == nil {
			t.Errorf("squad %d lost", id)
			continue
		}
		cmp("squad", fmt.Sprint(a.Owner, a.UID, a.Size, a.Rank, a.Hero, a.Retreat, a.Pending, len(a.alive())), fmt.Sprint(b.Owner, b.UID, b.Size, b.Rank, b.Hero, b.Retreat, b.Pending, len(b.alive())))
		if math.Abs(a.XP-b.XP) > 1e-9 {
			t.Errorf("squad %d xp", id)
		}
	}
	live := 0
	for _, e := range g.Ents {
		if e.Dead {
			continue
		}
		live++
		r := l.byID[e.ID]
		if r == nil || r.Squad != e.Squad || r.Vet != e.Vet || r.TacRole != e.TacRole || r.HP != e.HP || (e.St != nil && r.St.HP != e.St.HP) {
			t.Fatalf("entity %d (%s) not restored", e.ID, e.Name())
		}
	}
	cmp("live ents", live, len(l.Ents))
	for i := range g.P {
		a, b := g.P[i], l.P[i]
		cmp("res", a.Res, b.Res)
		cmp("tier", a.Age, b.Age)
		cmp("squad count", a.Pop, b.Pop)
		cmp("squad cap", a.PopCap, b.PopCap)
		cmp("tac flag", a.tac, b.tac)
		for k, v := range a.Tier {
			if b.Tier[k] != v {
				t.Errorf("line tier %s: %d != %d", k, v, b.Tier[k])
			}
		}
	}
	lh, gh := l.tacHQ(1), g.tacHQ(1)
	cmp("hq stats", fmt.Sprintf("%.1f %.1f %.1f %v", gh.St.HP, gh.St.Atk, gh.St.Rng, gh.St.Armors), fmt.Sprintf("%.1f %.1f %.1f %v", lh.St.HP, lh.St.Atk, lh.St.Rng, lh.St.Armors))
	if ls := l.Tac.Squads[sq.ID]; ls == nil || ls.Rank != 1 || ls.members[0].St.HP != sq.members[0].St.HP {
		t.Error("veterancy not restored")
	}
	// 이어서 끝까지 갈 수 있다
	for l.Time < 3600 && !l.Over {
		l.Update(0.05)
	}
	t.Logf("saved at %.0f, loaded and ran on: over=%v %q %s", g.Time, l.Over, l.WinText, tacLine(l))
	if !l.Over {
		t.Error("loaded game did not reach a decision")
	}
}

// 기존 모드는 그대로: 전술 상태 없음, 분대 0, 비용·능력치·이름 불변, 저장 파일에 전술 상태 없음.
func TestTacticalLeavesClassicAlone(t *testing.T) {
	g := NewGame(Settings{Mode: "random", MapType: tmap(0), MapSize: 120, Seed: 9, Difficulty: 2, Players: []PlayerSetup{{CivKey: tcv(0), Human: true}, {CivKey: tcv(1), Color: 1}}})
	if g.Tac != nil {
		t.Fatal("classic game has tactical state")
	}
	p := g.P[0]
	if p.tac {
		t.Fatal("classic player flagged tactical")
	}
	if c := p.UnitCost(GD.Units[38]); c != (Cost{F: math.Round(GD.Units[38].Cost.F), W: 0, G: math.Round(GD.Units[38].Cost.G)}) {
		t.Errorf("classic unit cost changed: %v", c)
	}
	if c := p.BldCost(BBarracks); c.W <= 0 {
		t.Errorf("classic building cost changed: %v", c)
	}
	if g.townCenter(0) == nil || g.count(0, func(e *Ent) bool { return e.IsVillager() }) == 0 {
		t.Error("classic start changed")
	}
	if ok, _ := g.CanBuildKind(p, BHouse); !ok {
		t.Error("classic building rules changed")
	}
	for g.Time < 400 {
		g.Update(0.05)
	}
	for _, e := range g.Ents {
		if e.Squad != 0 || e.Vet != 0 || e.TacRole != 0 || e.tacRet {
			t.Fatalf("classic entity carries tactical data: %+v", e)
		}
	}
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name)
	l, err := LoadGameFrom(name)
	if err != nil || l.Tac != nil || l.P[0].tac {
		t.Fatalf("classic save round trip: %v tac=%v", err, l != nil && l.Tac != nil)
	}
	// 전술 상태 없이 '전술 전투'라고 적힌 저장 파일(있을 수 없지만)도 기존 방식으로 열린다
	if len(l.Ents) == 0 || l.townCenter(0) == nil {
		t.Error("classic save lost content")
	}
}

// 컴퓨터끼리 끝까지: 지도 3종 × 크기 2종.
func TestTacticalAIGames(t *testing.T) {
	type res struct {
		m      string
		size   int
		time   float64
		reason string
	}
	var out []res
	civs := [][]string{{tcv(1), tcv(2)}, {tcv(0), tcv(3)}, {tcv(5), tcv(6)}}
	for mi, m := range []string{tmap(0), tmap(1), tmap(2)} {
		for _, size := range []int{96, 144} {
			g := tacGame(m, size, int64(100+mi*10+size), 2, civs[mi]...)
			start := time.Now()
			maxSq, tiers, retreats, reinf := 0, 0, 0, 0
			seenRet, seenRe := map[int]bool{}, map[int]bool{}
			last := 0.0
			for g.Time < 5400 && !g.Over {
				g.Update(0.05)
				if g.Time-last >= 2 {
					last = g.Time
					for id, sq := range g.Tac.Squads {
						if sq.Retreat && !seenRet[id] {
							seenRet[id] = true
							retreats++
						}
						if sq.Pending > 0 && !seenRe[id] {
							seenRe[id] = true
							reinf++
						}
						if !sq.Retreat {
							delete(seenRet, id)
						}
						if sq.Pending == 0 {
							delete(seenRe, id)
						}
					}
					for _, p := range g.P {
						maxSq = max(maxSq, p.Pop)
						tiers = max(tiers, p.Age)
					}
				}
			}
			t.Logf("%s %d: over=%v winner=%d %q %s | max squads %d, top tier %d, retreats %d, reinforcements %d, real %v",
				m, size, g.Over, g.Winner, g.WinText, tacLine(g), maxSq, tiers, retreats, reinf, time.Since(start).Round(time.Millisecond))
			if !g.Over {
				t.Errorf("%s %d: no decision after %.0fs", m, size, g.Time)
				continue
			}
			if g.Winner < 0 {
				t.Errorf("%s %d: no winner", m, size)
			}
			// 15분 안에 끝난 짧은 판은 기술 단계를 올리기 전에 끝날 수 있다
			if maxSq < 4 || tiers < 2 && g.Time > 900 {
				t.Errorf("%s %d: the AI did not grow (squads %d, tier %d)", m, size, maxSq, tiers)
			}
			if retreats == 0 || reinf == 0 {
				t.Errorf("%s %d: the AI never retreated (%d) or reinforced (%d)", m, size, retreats, reinf)
			}
			out = append(out, res{m, size, g.Time, g.WinText})
		}
	}
	if len(out) != 6 {
		t.Errorf("%d of 6 games reached a decision", len(out))
	}
}

// 난이도가 다르다: 수입 배율과 판단이 달라 높은 난이도가 낮은 난이도를 이긴다.
func TestTacticalDifficulty(t *testing.T) {
	for d := 0; d < 3; d++ {
		if tacAIIncome[d] >= tacAIIncome[d+1] {
			t.Errorf("income multipliers not increasing: %v", tacAIIncome)
		}
	}
	wins := 0
	const games = 4
	for i := 0; i < games; i++ {
		g := tacGame(tmap(0), 120, int64(40+i), 3, tcv(0), tcv(0))
		hard := i % 2 // 자리를 바꿔 가며
		g.P[hard].AI.Diff, g.P[1-hard].AI.Diff = 3, 0
		for g.Time < 5400 && !g.Over {
			g.Update(0.05)
		}
		t.Logf("seat %d hard: over=%v winner=%d %s", hard, g.Over, g.Winner, tacLine(g))
		if g.Over && g.Winner == teamOf(g.P[hard]) {
			wins++
		}
	}
	if wins < games-1 {
		t.Errorf("very hard beat easy only %d/%d times", wins, games)
	}
}

// 여럿이 하는 판과 팀전도 끝까지 간다.
func TestTacticalAIMulti(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	s := Settings{Mode: tacMode, MapType: tmap(3), MapSize: 168, Seed: 77, Difficulty: 2}
	for i, c := range []string{tcv(0), tcv(2), tcv(3), tcv(1)} {
		s.Players = append(s.Players, PlayerSetup{CivKey: c, Color: i, Team: 1 + i%2})
	}
	g := NewGame(s)
	for g.Time < 5400 && !g.Over {
		g.Update(0.05)
	}
	t.Logf("2v2: over=%v winner=%d %q %s", g.Over, g.Winner, g.WinText, tacLine(g))
	if !g.Over {
		t.Error("2v2 undecided")
	}
	g = tacGame(tmap(0), 144, 31, 1, tcv(4), tcv(5), tcv(6))
	for g.Time < 7200 && !g.Over {
		g.Update(0.05)
	}
	t.Logf("3 ffa: over=%v winner=%d %q %s", g.Over, g.Winner, g.WinText, tacLine(g))
	if !g.Over {
		t.Error("free-for-all undecided")
	}
}

// 모든 문명이 전술 전투를 시작하고 첫 분대를 생산할 수 있다.
func TestTacticalEveryCiv(t *testing.T) {
	for _, c := range GD.Civs {
		s := Settings{Mode: tacMode, MapType: tmap(0), MapSize: 96, Seed: 2, Difficulty: 1, Ancient: c.Ancient == AncientOnly,
			Players: []PlayerSetup{{CivKey: c.Key}, {CivKey: c.Key, Color: 1}}}
		g := NewGame(s)
		p := g.P[0]
		if g.tacHQ(0) == nil || len(g.tacSquadsOf(0)) < 2 {
			t.Errorf("%s: bad start (squads %d)", c.Key, len(g.tacSquadsOf(0)))
			continue
		}
		if len(g.tacUnitOptions(p, true)) == 0 {
			t.Errorf("%s: nothing to train at tier 1", c.Key)
		}
		for g.Time < 150 {
			g.Update(0.1)
		}
		if p.Trained == 0 {
			t.Errorf("%s: AI trained nothing in 150s (res %v)", c.Key, p.Res)
		}
	}
}

// 번역: 전술 전투 소스의 한국어 문구가 6개 언어 목록에 모두 있다.
func TestTacticalTranslations(t *testing.T) {
	files, _ := filepath.Glob("tactical*.go")
	var keys []string
	seen := map[string]bool{}
	fset := token.NewFileSet()
	for _, f := range files {
		if len(f) > 8 && f[len(f)-8:] == "_test.go" {
			continue
		}
		af, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(af, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				if s, err := strconv.Unquote(lit.Value); err == nil && hasHangul(s) && !seen[s] {
					seen[s] = true
					keys = append(keys, s)
				}
			}
			return true
		})
	}
	keys = append(keys, gameModes[len(gameModes)-1].Desc, "분대 한도에 도달했습니다", "%s 분대 (%d명)", "%s 소환",
		"지휘관은 한 명뿐입니다. 쓰러지면 본부에서 다시 부를 수 있습니다.", "왼쪽 클릭: 분대 선택 · 오른쪽 클릭: 명령 · H: 본부 · T: 퇴각 · G: 보충")
	if len(keys) < 60 {
		t.Fatalf("only %d strings found", len(keys))
	}
	defer setLang("ko")
	for _, l := range langs {
		if l.Code == "ko" {
			continue
		}
		setLang(l.Code)
		if curLang != l.Code {
			t.Fatalf("language %s not loaded", l.Code)
		}
		for _, k := range keys {
			if _, ok := trMap[k]; !ok {
				if r := trComp(k, 0); len(r.miss) > 0 {
					t.Errorf("%s: no translation for %q (missing %q)", l.Code, k, r.miss)
				}
			}
		}
	}
	t.Logf("%d strings checked in %d languages", len(keys), len(langs)-1)
}

// 성능: 중반의 한 틱(g.Update 0.05초) 시간을 전술 전투와 기존 모드에서 잰다. TAC_PERF=1 일 때만.
func TestTacticalPerf(t *testing.T) {
	if os.Getenv("TAC_PERF") == "" {
		t.Skip("set TAC_PERF=1")
	}
	measure := func(name string, g *Game, warm float64) {
		for g.Time < warm && !g.Over {
			g.Update(0.05)
		}
		units, blds, all := 0, 0, 0
		for _, e := range g.Ents {
			if e.Dead {
				continue
			}
			all++
			if e.T == EUnit {
				units++
			} else if e.T == EBuilding {
				blds++
			}
		}
		const n = 1200
		var worst time.Duration
		start := time.Now()
		for i := 0; i < n && !g.Over; i++ {
			s := time.Now()
			g.Update(0.05)
			if d := time.Since(s); d > worst {
				worst = d
			}
		}
		el := time.Since(start)
		t.Logf("%-28s t=%4.0f units %3d buildings %3d ents %4d: %.3f ms/tick avg, %.2f ms worst (over=%v)", name, warm, units, blds, all, float64(el.Microseconds())/n/1000, float64(worst.Microseconds())/1000, g.Over)
	}
	for _, size := range []int{120, 168} {
		for _, warm := range []float64{300, 600} {
			measure(fmt.Sprintf("tactical %d", size), tacGame(tmap(0), size, 7, 2, tcv(0), tcv(1)), warm)
		}
		for _, warm := range []float64{600, 900, 1200} {
			g := NewGame(Settings{Mode: "random", MapType: tmap(0), MapSize: size, Seed: 7, Difficulty: 2, Players: []PlayerSetup{{CivKey: tcv(0)}, {CivKey: tcv(1), Color: 1}}})
			measure(fmt.Sprintf("classic %d", size), g, warm)
		}
	}
}

// 전술 전투에서 고를 수 있는 모든 지도: 본부끼리 땅으로 이어지고, 거점이 충분하다.
func TestTacticalMapList(t *testing.T) {
	ms := tacMaps()
	var keys []string
	for _, m := range ms {
		keys = append(keys, m.Key)
		d := mapDefOf(m.Key)
		if d.Legacy || d.Naval || d.Island || d.Nomad || d.NoLink || d.Mask != nil {
			t.Errorf("%s should not be offered", m.Key)
		}
		for _, cb := range [][2]int{{2, 96}, {2, 144}, {4, 168}} {
			var civs []string
			for i := 0; i < cb[0]; i++ {
				civs = append(civs, tcv(i))
			}
			g := tacGame(m.Key, cb[1], 13, 1, civs...)
			if g.Map.Kind != m.Key {
				t.Errorf("%s was replaced by %s", m.Key, g.Map.Kind)
				continue
			}
			vp := 0
			for _, pt := range g.Tac.Points {
				if pt.Kind == tacVictory {
					vp++
				}
			}
			if len(g.Tac.Points) < 3 || vp == 0 {
				t.Errorf("%s %d players size %d: %d points, %d victory points", m.Key, cb[0], cb[1], len(g.Tac.Points), vp)
			}
			reach := g.tacReach(g.tacHQ(0))
			for _, p := range g.P[1:] {
				hq := g.tacHQ(p.ID)
				ok := false
				for d := -3; d <= hq.Size+2 && !ok; d++ {
					for _, c := range [][2]int{{int(hq.X) + d, int(hq.Y) - 2}, {int(hq.X) + d, int(hq.Y) + hq.Size + 1}, {int(hq.X) - 2, int(hq.Y) + d}, {int(hq.X) + hq.Size + 1, int(hq.Y) + d}} {
						ok = ok || g.Map.In(c[0], c[1]) && reach[g.Map.I(c[0], c[1])]
					}
				}
				if !ok {
					t.Errorf("%s %d players size %d: headquarters of player %d cannot be reached by land", m.Key, cb[0], cb[1], p.ID)
				}
			}
		}
	}
	t.Logf("%d tactical maps: %v", len(keys), keys)
}
