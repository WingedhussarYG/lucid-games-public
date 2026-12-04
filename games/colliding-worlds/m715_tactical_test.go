package main

import (
	"bytes"
	"compress/gzip"
	"encoding/gob"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 전술 전투 시험. 진영·지도 이름을 직접 쓰지 않는다(판본마다 다르다).

func tacGame(mapType string, size int, seed int64, diff int, civs ...string) *Game {
	s := Settings{Mode: tacMode, MapType: mapType, MapSize: size, Difficulty: diff, Seed: seed}
	for i, c := range civs {
		s.Players = append(s.Players, PlayerSetup{CivKey: c, Color: i})
	}
	return NewGame(s)
}

// tacNeedFiles: 저장소·소스 파일이 없는 환경(브라우저 시험 실행기)에서는 건너뛴다.
func tacNeedFiles(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "js" {
		t.Skip("needs a real file system (run natively)")
	}
}

// tacLoad: 게임 데이터를 한 번만 읽는다(다시 읽으면 진영 병종 목록이 겹쳐 쌓인다).
func tacLoad() {
	if GD == nil || len(GD.Civs) == 0 {
		loadGameData()
	}
}

// tacFamilies: 진영 계열별 진영 목록(계열 구분이 없는 판은 한 묶음).
func tacFamilies() [][]string {
	tacLoad()
	var out [][]string
	for _, f := range []string{v22Science, v22Fantasy} {
		var ks []string
		for _, c := range v22FamilyCivs(f) {
			ks = append(ks, c.Key)
		}
		if len(ks) >= 2 {
			out = append(out, ks)
		}
	}
	return out
}

// tcv: 계열 f 의 i 번째 진영.
func tcv(f, i int) string {
	fs := tacFamilies()
	ks := fs[f%len(fs)]
	return ks[i%len(ks)]
}

func tmap(i int) string { ms := tacMaps(); return ms[(i*len(ms)/4)%len(ms)].Key }

// tacQuiet: 컴퓨터 지휘를 끈 두 사람짜리 판(규칙만 시험).
func tacQuiet(t *testing.T) *Game {
	t.Helper()
	g := tacGame(tmap(0), 120, 11, 2, tcv(0, 0), tcv(0, 1))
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

func (p *Player) aiDiff() int {
	if p.AI == nil {
		return -1
	}
	return p.AI.Diff
}

func tacLine(g *Game) string {
	line := fmt.Sprintf("t=%4.0f", g.Time)
	for _, p := range g.P {
		k, n := g.tacTeamPoints(teamOf(p))
		line += fmt.Sprintf(" | %s d%d tier%d sq%d/%d pts%d(v%d) score%.0f res%.0f/%.0f/%.0f k%d l%d", p.Civ.Key, p.aiDiff(), p.Age, p.Pop, p.PopCap, n, k[tacVictory], g.Tac.Score[teamOf(p)], p.Res[0], p.Res[2], p.Res[3], p.Kills, p.Lost)
	}
	return line
}

// tacFirstSquad: 플레이어의 첫 일반 분대(여러 기짜리 지상 분대).
func tacFirstSquad(t *testing.T, g *Game, pid int) *TacSquad {
	t.Helper()
	g.tacRefreshSquads()
	for _, sq := range g.tacSquadsOf(pid) {
		if !sq.Hero && sq.Size > 1 && !GD.Units[sq.UID].Fly {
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
		e.GoalX, e.GoalY = e.X, e.Y
		e.Ord, e.Path, e.Tgt = OIdle, nil, 0
	}
	g.rebuildGrid()
}

func tacCountBld(g *Game, pid int, f func(e *Ent) bool) int {
	n := 0
	for _, e := range g.Kuli {
		if !e.Dead && e.Owner == pid && e.T == EBuilding && f(e) {
			n++
		}
	}
	return n
}

// 모드 진입: 본부는 진영 기념물, 방어 시설, 일꾼·채집 자원 없음, 지도 제한.
func TestTacticalSetup(t *testing.T) {
	tacLoad()
	if modeName(tacMode) != "전술 전투" {
		t.Fatal("mode not listed")
	}
	maps := tacMaps()
	if len(maps) < 10 {
		t.Fatalf("too few maps: %d", len(maps))
	}
	for _, m := range maps {
		if d := mapDefOf(m.Key); d.Naval || d.Nomad || d.NoLink {
			t.Errorf("map %s needs ships or has no land link", m.Key)
		}
	}
	// 배가 필요한 지도를 고르면 허용 지도로 바뀐다
	var water string
	for _, m := range mapTypes {
		if mapDefOf(m.Key).Naval {
			water = m.Key
			break
		}
	}
	if water == "" {
		t.Fatal("no naval map to test with")
	}
	if g := tacGame(water, 96, 5, 1, tcv(0, 0), tcv(0, 3)); !tacMapOK(g.Map.Kind) {
		t.Errorf("naval map %q was not replaced: %s", water, g.Map.Kind)
	}
	for f := range tacFamilies() {
		g := tacGame(tmap(f), 120, int64(3+f), 2, tcv(f, 0), tcv(f, 1))
		if g.Tac == nil {
			t.Fatal("no tactical state")
		}
		for _, p := range g.P {
			hq := g.tacHQ(p.ID)
			if hq == nil || hq.BK != BWonder || hq.TacRole != tacRoleHQ || !hq.Built {
				t.Fatalf("%s: headquarters is not the faction monument", p.Civ.Key)
			}
			if !strings.Contains(hq.Name(), "본부") || !strings.Contains(hq.Name(), p.Civ.Wonder.Name) {
				t.Errorf("%s: headquarters name %q", p.Civ.Key, hq.Name())
			}
			if n := tacCountBld(g, p.ID, func(e *Ent) bool { return e.TacRole == tacRoleHQTower && e.BK == BTower }); n != tacHQTowers {
				t.Errorf("%s: %d headquarters towers", p.Civ.Key, n)
			}
			if n := tacCountBld(g, p.ID, func(e *Ent) bool { return e.TacRole == tacRoleHQTower && e.BK == BDefAir }); n != tacHQAATowers {
				t.Errorf("%s: %d headquarters anti-air towers", p.Civ.Key, n)
			}
			if n := tacCountBld(g, p.ID, func(e *Ent) bool { return true }); n != 1+tacHQTowers+tacHQAATowers {
				t.Errorf("%s: %d buildings at the start", p.Civ.Key, n)
			}
			if p.Age != 1 || p.Res[0] != tacStartSupply || p.Res[1] != 0 || p.Res[2] != tacStartStrategic || p.Res[3] != tacStartCommand {
				t.Errorf("%s: start state age %d res %v", p.Civ.Key, p.Age, p.Res)
			}
			squads, heroes := 0, 0
			for _, sq := range g.tacSquadsOf(p.ID) {
				if sq.Hero {
					heroes++
				} else {
					squads++
				}
				if len(sq.members) != sq.Size {
					t.Errorf("%s: squad of %d has %d members", p.Civ.Key, sq.Size, len(sq.members))
				}
			}
			if squads != tacStartSquads || heroes != 1 {
				t.Errorf("%s: %d squads and %d commanders at the start", p.Civ.Key, squads, heroes)
			}
		}
		for _, e := range g.Kuli {
			if e.Dead {
				continue
			}
			if e.T == EUnit && (e.IsVillager() || e.Squad == 0) {
				t.Errorf("unit %s outside a squad", e.U.Name)
			}
			if e.T == ENature && e.NK != NTree && e.NK != NMonument {
				t.Errorf("gatherable resource %v on a tactical map", e.NK)
			}
		}
		if g.S.Sandbox || g.S.RandStart || g.S.StartAge != 0 {
			t.Error("settings were not fixed")
		}
	}
	// 캠페인 설정에는 적용하지 않는다
	s := Settings{Mode: tacMode, Campaign: &Mission{}}
	tacFixSettings(&s)
	if s.Mode == tacMode {
		t.Error("tactical mode leaked into a campaign")
	}
}

// 거점: 일반 거점 5~9개(2차: 특수 거점을 더해 많아야 tacMaxPoints), 승리 거점 포함, 모두 걸어서 닿고, 플레이어마다 같은 상대 위치.
func tacCheckPoints(t *testing.T, g *Game, label string) {
	t.Helper()
	pts := g.Tac.Points
	vp, regular := 0, 0
	for _, pt := range pts {
		if pt.Kind == tacVictory {
			vp++
		}
		if pt.Kind < tacWatch {
			regular++
		}
	}
	if regular < tacPointsMin || regular > tacPointsMax || len(pts) > tacMaxPoints || vp == 0 {
		t.Errorf("%s: %d points, %d victory points", label, len(pts), vp)
		return
	}
	reach := g.tacReach(g.tacHQ(0))
	for _, pt := range pts {
		if !reach[g.Map.I(int(pt.X)+1, int(pt.Y))] || !reach[g.Map.I(int(pt.X), int(pt.Y)+2)] || !reach[g.Map.I(int(pt.X)-2, int(pt.Y)-2)] {
			t.Errorf("%s: point at %.0f,%.0f cannot be reached on foot", label, pt.X, pt.Y)
		}
		if e := g.E(pt.EntID); e == nil || e.NK != NMonument {
			t.Errorf("%s: point without a marker", label)
		}
	}
	// 본부끼리 땅으로 이어진다
	for _, p := range g.P[1:] {
		hq := g.tacHQ(p.ID)
		ok := false
		for d := -3; d <= hq.Size+2 && !ok; d++ {
			for _, c := range [][2]int{{int(hq.X) + d, int(hq.Y) - 2}, {int(hq.X) + d, int(hq.Y) + hq.Size + 1}, {int(hq.X) - 2, int(hq.Y) + d}, {int(hq.X) + hq.Size + 1, int(hq.Y) + d}} {
				ok = ok || g.Map.In(c[0], c[1]) && reach[g.Map.I(c[0], c[1])]
			}
		}
		if !ok {
			t.Errorf("%s: headquarters of player %d cannot be reached by land", label, p.ID)
		}
	}
	// 공평함: 각 플레이어에서 가까운 순으로 본 거점 거리가 서로 비슷하다
	var prof [][]float64
	for _, p := range g.P {
		hq := g.tacHQ(p.ID)
		var ds []float64
		for _, pt := range pts {
			ds = append(ds, math.Hypot(pt.X-hq.CX(), pt.Y-hq.CY()))
		}
		sort.Float64s(ds)
		prof = append(prof, ds)
	}
	tol := 0.12*float64(g.Map.W) + 6
	for i := 1; i < len(prof); i++ {
		for k := range prof[0] {
			if d := math.Abs(prof[i][k] - prof[0][k]); d > tol {
				t.Errorf("%s: unfair points: player %d's %d. nearest point is %.0f away, player 0's %.0f", label, i, k+1, prof[i][k], prof[0][k])
				break
			}
		}
	}
}

func TestTacticalPoints(t *testing.T) {
	for f := range tacFamilies() {
		for i, n := range []int{2, 3, 4} {
			var civs []string
			for k := 0; k < n; k++ {
				civs = append(civs, tcv(f, k+i))
			}
			size := []int{96, 144, 168}[i]
			g := tacGame(tmap(i+f), size, int64(21+i), 1, civs...)
			tacCheckPoints(t, g, fmt.Sprintf("%s %dp %d", g.Map.Kind, n, size))
		}
	}
}

// 전술 전투에서 고를 수 있는 모든 지도에 거점이 공평하게 놓인다.
func tacSeeds() []int64 {
	n, _ := strconv.Atoi(os.Getenv("TAC_SEEDS"))
	out := []int64{13, 14}
	for i := 2; i < n; i++ {
		out = append(out, int64(100+i*7))
	}
	return out
}

func TestTacticalMapList(t *testing.T) {
	ms := tacMaps()
	var keys []string
	combos := [][2]int{{2, 96}, {2, 144}, {4, 168}}
	if os.Getenv("TAC_QUICK") != "" {
		combos = combos[:1]
	}
	for _, m := range ms {
		keys = append(keys, m.Key)
		for _, cb := range combos {
			var civs []string
			for i := 0; i < cb[0]; i++ {
				civs = append(civs, tcv(0, i))
			}
			for _, seed := range tacSeeds() {
				g := tacGame(m.Key, cb[1], seed, 1, civs...)
				if g.Map.Kind != m.Key {
					t.Errorf("%s was replaced by %s", m.Key, g.Map.Kind)
					continue
				}
				tacCheckPoints(t, g, fmt.Sprintf("%s %dp %d seed %d", m.Key, cb[0], cb[1], seed))
			}
		}
	}
	denied := 0
	for _, m := range mapTypes {
		if !tacMapOK(m.Key) {
			denied++
		}
	}
	t.Logf("%d tactical maps (%d not offered): %v", len(keys), denied, keys)
}

// 점령: 지상 분대가 서 있으면 점령, 두 편이 있으면 멈춤, 비행 유닛은 점령하지 못한다.
func TestTacticalCapture(t *testing.T) {
	g := tacQuiet(t)
	pt := &g.Tac.Points[0]
	sq := tacFirstSquad(t, g, 0)
	tacTeleport(g, sq, pt.X+1, pt.Y+1)
	tacRun(g, 4)
	if pt.CapBy != 0 || pt.Prog <= 0 || pt.Owner != -1 {
		t.Fatalf("capture did not start: %+v", *pt)
	}
	tacRun(g, tacCaptureSec)
	if pt.Owner != 0 {
		t.Fatalf("point not captured: %+v", *pt)
	}
	// 상대가 오면: 주인이 있을 때는 진행이 쌓이지 않고 다툼 표시
	esq := tacFirstSquad(t, g, 1)
	tacTeleport(g, esq, pt.X-1, pt.Y-1)
	for _, e := range append(sq.alive(), esq.alive()...) {
		e.Stand, e.AutoTgt = true, false
		g.P[e.Owner].Eco.Invincible = true
	}
	tacRun(g, 3)
	if !pt.Fight || pt.Owner != 0 {
		t.Errorf("contested point: %+v", *pt)
	}
	// 주인이 떠나면 중립을 거쳐 넘어간다
	hq := g.tacHQ(0)
	tacTeleport(g, sq, hq.CX(), hq.Y+float64(hq.Size)+3)
	tacRun(g, tacCaptureSec/tacEnemyCapMul*tacNeutralizeFrac+2)
	if pt.Owner != -1 {
		t.Errorf("point was not neutralised first: %+v", *pt)
	}
	tacRun(g, tacCaptureSec/tacEnemyCapMul)
	if pt.Owner != 1 {
		t.Errorf("point did not change hands: %+v", *pt)
	}
	// 비행 유닛
	var fly *UnitData
	for _, o := range g.tacLineOpts(g.P[0]) {
		if u := GD.Units[o.UID]; u.Fly {
			fly = u
		}
	}
	if fly == nil {
		for _, c := range tacFamilies()[0] {
			for _, l := range LinesFor(GD.CivByKey[c]) {
				if tacLineOK(l) && GD.Units[l.Tiers[0][0]].Fly {
					fly = GD.Units[l.Tiers[0][0]]
				}
			}
		}
	}
	if fly == nil {
		t.Skip("no flying unit")
	}
	pt2 := &g.Tac.Points[len(g.Tac.Points)-1]
	if pt2.Owner != -1 {
		t.Fatal("last point already owned")
	}
	fsq := g.tacSpawnSquad(g.P[0], fly.ID, pt2.X+1, pt2.Y, false)
	for _, e := range fsq.members {
		e.X, e.Y = pt2.X+1, pt2.Y
		if tacCaptures(e) {
			t.Fatalf("flying unit %s counts for capture", fly.Name)
		}
	}
	g.rebuildGrid()
	tacRun(g, 5)
	if pt2.CapBy != -1 || pt2.Prog != 0 {
		t.Errorf("flying squad captured: %+v", *pt2)
	}
}

// 수입: 본부 기본량, 거점 종류에 따라 늘어남, 채집 자원(둘째 칸)은 쓰지 않음.
func TestTacticalIncome(t *testing.T) {
	g := tacQuiet(t)
	p := g.P[0]
	s0, r0, c0 := g.tacIncome(p)
	if s0 != tacBaseSupply || r0 != tacBaseStrategic || c0 != tacBaseCommand {
		t.Fatalf("base income %v %v %v", s0, r0, c0)
	}
	for i := range g.Tac.Points {
		g.Tac.Points[i].Owner = 0
	}
	var k [tacKinds]int
	for _, pt := range g.Tac.Points {
		k[pt.Kind]++
	}
	s1, r1, c1 := g.tacIncome(p)
	if math.Abs(s1-(tacBaseSupply+float64(k[tacSupply])*tacPointSupply+float64(k[tacVictory])*tacVPSupply)) > 1e-9 ||
		math.Abs(r1-(tacBaseStrategic+float64(k[tacStrategic])*tacPointStrategic)) > 1e-9 ||
		math.Abs(c1-(tacBaseCommand+float64(len(g.Tac.Points))*tacPointCommand)) > 1e-9 {
		t.Errorf("income with all points %v %v %v (kinds %v)", s1, r1, c1, k)
	}
	if k[tacSupply] == 0 || k[tacStrategic] == 0 || k[tacVictory] == 0 {
		t.Errorf("a point kind is missing: %v", k)
	}
	before := p.Res
	tacRun(g, 10)
	if d := p.Res[0] - before[0]; math.Abs(d-s1*10) > s1 {
		t.Errorf("supply grew by %.1f in 10s, want %.1f", d, s1*10)
	}
	if p.Res[1] != 0 {
		t.Errorf("unused resource is %v", p.Res[1])
	}
	// 컴퓨터 난이도 배율
	g2 := tacGame(tmap(0), 96, 3, 0, tcv(0, 0), tcv(0, 1))
	if s, _, _ := g2.tacIncome(g2.P[0]); math.Abs(s-tacBaseSupply*tacAIIncome[0]) > 1e-9 {
		t.Errorf("easy AI supply %v", s)
	}
}

// 승리 점수와 두 가지 승리 조건.
func TestTacticalScoreAndVictory(t *testing.T) {
	g := tacQuiet(t)
	if g.Tac.Score[teamOf(g.P[0])] != tacScoreStart || g.Tac.Score[teamOf(g.P[1])] != tacScoreStart {
		t.Fatalf("start score %v", g.Tac.Score)
	}
	tacRun(g, 5)
	if g.Tac.Score[teamOf(g.P[1])] != tacScoreStart {
		t.Error("score dropped with no points held")
	}
	for i := range g.Tac.Points {
		if g.Tac.Points[i].Kind == tacVictory {
			g.Tac.Points[i].Owner = 0
		}
	}
	if d := g.tacDrain(teamOf(g.P[1])); d < tacDrainPerVP || g.tacDrain(teamOf(g.P[0])) != 0 {
		t.Fatalf("drain %v / %v", d, g.tacDrain(teamOf(g.P[0])))
	}
	tacRun(g, 10)
	s1 := g.Tac.Score[teamOf(g.P[1])]
	if s1 >= tacScoreStart || g.Tac.Score[teamOf(g.P[0])] != tacScoreStart {
		t.Fatalf("scores after holding the victory points: %v", g.Tac.Score)
	}
	// 1) 점수 0
	g.Tac.Score[teamOf(g.P[1])] = 0.5
	tacRun(g, 5)
	if !g.Over || g.Winner != teamOf(g.P[0]) || !g.P[1].Defeated {
		t.Fatalf("score victory: over=%v winner=%d %q", g.Over, g.Winner, g.WinText)
	}
	if !strings.Contains(g.WinText, "승리 점수") {
		t.Errorf("win text %q", g.WinText)
	}
	// 2) 본부 파괴
	g = tacQuiet(t)
	hq := g.tacHQ(1)
	hq.HP = 1
	g.dealDamage(0, 0, &Stats{Atk: 500, Attacks: map[int]float64{clsMelee: 500}}, hq, 1)
	tacRun(g, 2)
	if !g.Over || g.Winner != teamOf(g.P[0]) || !g.P[1].Defeated {
		t.Fatalf("headquarters victory: over=%v winner=%d %q", g.Over, g.Winner, g.WinText)
	}
	if !strings.Contains(g.WinText, "본부") {
		t.Errorf("win text %q", g.WinText)
	}
	// 휴전 중에는 점수가 줄지 않는다
	g = tacQuiet(t)
	g.S.Treaty = 60
	for i := range g.Tac.Points {
		g.Tac.Points[i].Owner = 0
	}
	tacRun(g, 5)
	if g.Tac.Score[teamOf(g.P[1])] != tacScoreStart {
		t.Error("score dropped during the treaty")
	}
}

// 본부 방어: 매우 튼튼하고, 지상과 공중을 모두 쏘며, 방어 시설이 함께 지킨다.
func TestTacticalHeadquartersDefence(t *testing.T) {
	g := tacQuiet(t)
	p := g.P[0]
	hq := g.tacHQ(0)
	base := buildingStats(p, BWonder)
	if hq.St.HP < base.HP*tacHQHPMul*0.99 || hq.HP != hq.St.HP {
		t.Fatalf("headquarters HP %v/%v, monument %v", hq.HP, hq.St.HP, base.HP)
	}
	if hq.St.Atk != tacHQAtk || hq.St.Rng != tacHQRange || !tacShoots(hq) || tacShots(hq) != tacHQShots {
		t.Errorf("headquarters attack %v range %v", hq.St.Atk, hq.St.Rng)
	}
	tw := buildingStats(p, BTower)
	for _, e := range g.Kuli {
		if e.Owner == 0 && e.TacRole == tacRoleHQTower && e.BK == BTower {
			if e.St.HP < tw.HP*tacTowerHPMul*0.99 || e.St.Rng < tw.Rng+tacTowerRangeAdd {
				t.Errorf("tower HP %v range %v (base %v, %v)", e.St.HP, e.St.Rng, tw.HP, tw.Rng)
			}
		}
	}
	// 피해 경감
	h0 := hq.HP
	g.dealDamage(1, 0, &Stats{Atk: 100, Attacks: map[int]float64{clsMelee: 100}}, hq, 1)
	full := calcDamage(&Stats{Atk: 100, Attacks: map[int]float64{clsMelee: 100}}, hq.St)
	if got := h0 - hq.HP; math.Abs(got-full*tacHQDamageMul) > 0.51 {
		t.Errorf("headquarters took %.1f, want %.1f", got, full*tacHQDamageMul)
	}
	// 공중·지상 모두 사격
	var fly *Ent
	for _, c := range tacFamilies()[0] {
		for _, l := range LinesFor(GD.CivByKey[c]) {
			if u := GD.Units[l.Tiers[0][0]]; fly == nil && tacLineOK(l) && u.Fly {
				fly = &Ent{T: EUnit, U: u, HP: 1}
			}
		}
	}
	if fly != nil && (!fly.Flies() || !canHit(hq, fly)) {
		t.Error("headquarters cannot hit flying units")
	}
	// 적 분대가 본부 옆에 서면 얻어맞는다
	esq := tacFirstSquad(t, g, 1)
	tacTeleport(g, esq, hq.CX(), hq.Y+float64(hq.Size)+2)
	for _, e := range esq.alive() {
		e.Stand, e.AutoTgt = true, false
	}
	f0 := esq.hpFrac()
	tacRun(g, 12)
	if esq.hpFrac() >= f0 && len(g.tacSquadsOf(1)) > 0 && g.Tac.Squads[esq.ID] != nil {
		t.Errorf("enemy squad next to the headquarters was not hurt (%.2f → %.2f)", f0, esq.hpFrac())
	}
	// 본부와 본부 방어 시설은 능력치 새로 고침 뒤에도 그대로
	g.refreshStats(p)
	if hq.St.HP < base.HP*tacHQHPMul*0.99 || hq.St.Atk != tacHQAtk {
		t.Error("headquarters stats lost after refresh")
	}
	// 시작 분대만으로는 본부를 빨리 부술 수 없다(60초 공격에 20% 미만)
	g = tacQuiet(t)
	hq = g.tacHQ(1)
	for _, e := range g.Kuli {
		if e.Owner == 1 && (e.T == EUnit || e.TacRole == tacRoleHQTower) {
			e.Dead = true
		}
	}
	hq.St.Atk = 0
	for _, sq := range g.tacSquadsOf(0) {
		tacTeleport(g, sq, hq.CX(), hq.Y+float64(hq.Size)+3)
		for _, e := range sq.alive() {
			g.CmdAttack(e, hq)
		}
	}
	tacRun(g, 60)
	if lost := 1 - hq.HP/hq.St.HP; lost > 0.2 {
		t.Errorf("starting squads took %.0f%% of an undefended headquarters in 60s", lost*100)
	} else {
		t.Logf("starting squads took %.1f%% of an undefended headquarters in 60s", lost*100)
	}
}

// 분대: 크기는 유닛 데이터에서, 생산은 건물에서 분대 단위로, 한도 적용.
func TestTacticalSquads(t *testing.T) {
	tacLoad()
	sizes := map[int]int{}
	for _, fam := range tacFamilies() {
		for _, c := range fam {
			civ := GD.CivByKey[c]
			for _, l := range LinesFor(civ) {
				if !tacLineOK(l) {
					continue
				}
				for _, tr := range l.Tiers {
					u := GD.Units[tr[0]]
					if u == nil {
						continue
					}
					n := tacSquadSize(u)
					sizes[n]++
					if n < 1 || n > 6 {
						t.Errorf("%s: squad size %d", u.Name, n)
					}
					if (u.HP >= tacHugeHP || u.Radius >= tacHugeRadius) && n != 1 {
						t.Errorf("%s: huge unit in a squad of %d", u.Name, n)
					}
					if u.HP >= tacBigHP && n > 2 {
						t.Errorf("%s: big unit (HP %.0f) in a squad of %d", u.Name, u.HP, n)
					}
					if tacClass(u) == tacClsNone {
						t.Errorf("%s: not a combat unit", u.Name)
					}
				}
			}
		}
	}
	if len(sizes) < 4 {
		t.Errorf("squad sizes are not varied: %v", sizes)
	}
	t.Logf("squad sizes over all producible units: %v", sizes)

	g := tacQuiet(t)
	p := g.P[0]
	hq := g.tacHQ(0)
	// 건물은 본부 둘레에만, 일꾼 없이 올라간다
	if ok, _ := g.CanBuildKind(p, BHouse); ok {
		t.Error("classic building allowed")
	}
	kind := BBarracks
	if !tacUsesProd(p.Civ, kind) {
		kind = BStable
	}
	place := func(k BKind, cx, cy, r0, r1 float64) *Ent {
		sz := bldSize(p.Civ, k)
		for r := r0; r <= r1; r++ {
			for a := 0.0; a < 6.28; a += 0.2 {
				x, y := int(cx+math.Cos(a)*r)-sz/2, int(cy+math.Sin(a)*r)-sz/2
				if g.CanPlace(p, k, x, y) {
					return g.PlaceOrder(p, k, x, y, nil)
				}
			}
		}
		return nil
	}
	far := &g.Tac.Points[0]
	if g.CanPlace(p, kind, int(far.X)+4, int(far.Y)+4) {
		t.Error("production building allowed away from the headquarters")
	}
	res0 := p.Res
	b := place(kind, hq.CX(), hq.CY(), float64(hq.Size)/2+6, tacBuildRadiusHQ-3)
	if b == nil {
		t.Fatal("could not place a production building")
	}
	if c := tacBldCost[kind]; res0[0]-p.Res[0] != c.F || res0[2]-p.Res[2] != c.G {
		t.Errorf("building cost: paid %v/%v", res0[0]-p.Res[0], res0[2]-p.Res[2])
	}
	tacRun(g, tacBuildSec+2)
	if !b.Built || b.HP != b.St.HP {
		t.Fatalf("building did not finish by itself: progress %.2f", b.Progress)
	}
	var opt *tacUnitOpt
	for _, o := range g.tacUnitOptions(p, false) {
		if o.Bld == kind {
			o := o
			opt = &o
			break
		}
	}
	if opt == nil {
		t.Fatal("nothing to produce")
	}
	u := GD.Units[opt.UID]
	cost := p.UnitCost(u)
	p.Res = [4]float64{2000, 0, 2000, 100}
	n0 := g.tacSquadCount(0)
	if !g.CmdTrain(p, b, opt.UID, false) {
		t.Fatal("could not queue a squad")
	}
	if 2000-p.Res[0] != cost.F || 2000-p.Res[2] != cost.G || cost.W != 0 || cost.F <= 0 {
		t.Errorf("squad cost %v, paid %v/%v", cost, 2000-p.Res[0], 2000-p.Res[2])
	}
	tacRun(g, tacTrainSec(u, false)+2)
	g.tacRefreshSquads()
	if g.tacSquadCount(0) != n0+1 {
		t.Fatalf("squad count %d → %d", n0, g.tacSquadCount(0))
	}
	var nsq *TacSquad
	for _, sq := range g.tacSquadsOf(0) {
		if nsq == nil || sq.ID > nsq.ID {
			nsq = sq
		}
	}
	if nsq.UID != opt.UID || len(nsq.members) != tacSquadSize(u) || nsq.Size != tacSquadSize(u) {
		t.Errorf("new squad: %d of %d members", len(nsq.members), tacSquadSize(u))
	}
	// 분대원 하나를 고르면 분대 전체
	nsq.members[0].Sel = true
	if sel := g.tacSelectSquads([]*Ent{nsq.members[0]}, 0); len(sel) != len(nsq.members) {
		t.Errorf("selecting one member selected %d of %d", len(sel), len(nsq.members))
	}
	// 한도
	for i := 0; i < 30; i++ {
		g.CmdTrain(p, b, opt.UID, false)
	}
	if got, lim := g.tacSquadCount(0)+g.tacQueued(0), g.tacSquadCap(p); got != lim {
		t.Errorf("squads + queued = %d, cap %d", got, lim)
	}
	g.updatePop()
	if p.PopCap != g.tacSquadCap(p) {
		t.Errorf("pop cap %d", p.PopCap)
	}
	// 전진기지: 점령한 거점 둘레에만
	if g.CanPlace(p, BTownCenter, int(far.X)+4, int(far.Y)+4) {
		t.Error("forward base allowed at a point we do not hold")
	}
	far.Owner = 0
	p.NoFog = true
	fb := place(BTownCenter, far.X, far.Y, 5, tacBuildRadiusPt-2)
	if fb == nil || fb.TacRole != tacRoleFwd {
		t.Fatal("could not place a forward base")
	}
	if fb.Name() != "전진기지" {
		t.Errorf("forward base name %q", fb.Name())
	}
	// 주둔·연구·초무기는 없다
	if g.canGarrison(nsq.members[0], hq) || len(g.TechOptions(p, hq)) != 0 || len(sfSupers(p)) != 0 {
		t.Error("garrison, research or superweapons available")
	}
}

// 기술 단계: 올리면 병종이 바뀌고 한도가 늘어난다.
func TestTacticalTiers(t *testing.T) {
	g := tacQuiet(t)
	p := g.P[0]
	if ok, _ := g.TacTierUp(p); ok {
		t.Fatal("tier up without resources")
	}
	p.Res = [4]float64{5000, 0, 5000, 500}
	cap0 := g.tacSquadCap(p)
	if ok, why := g.TacTierUp(p); !ok {
		t.Fatal(why)
	}
	if ok, _ := g.TacTierUp(p); ok {
		t.Error("two tier upgrades at once")
	}
	tacRun(g, tacTier2Sec+1)
	if p.Age != 2 || g.tacSquadCap(p) != cap0+tacSquadCapTier {
		t.Fatalf("tier %d cap %d", p.Age, g.tacSquadCap(p))
	}
	g.TacTierUp(p)
	tacRun(g, tacTier3Sec+1)
	if p.Age != 3 {
		t.Fatalf("tier %d", p.Age)
	}
	if ok, _ := g.TacTierUp(p); ok {
		t.Error("tier above 3")
	}
	for _, l := range LinesFor(p.Civ) {
		ti := p.Tier[l.Key]
		if ti+1 < len(l.Tiers) && l.Ages[ti+1] <= p.Age {
			t.Errorf("line %s was not upgraded", l.Key)
		}
	}
	for _, e := range g.Kuli {
		if e.Owner == 0 && e.T == EUnit && !e.Dead && e.HP > e.St.HP+0.01 {
			t.Errorf("%s has more HP than its maximum", e.U.Name)
		}
	}
}

// 퇴각: 가까운 기지로, 더 빠르고 피해를 덜 받으며, 도착하면 풀린다. 비행 분대도 같다.
func TestTacticalRetreat(t *testing.T) {
	g := tacQuiet(t)
	sq := tacFirstSquad(t, g, 0)
	hq := g.tacHQ(0)
	tacTeleport(g, sq, hq.CX(), hq.Y+float64(hq.Size)+1)
	if g.TacRetreat(sq) {
		t.Error("retreat next to the headquarters")
	}
	dx, dy := float64(g.Map.W)/2-hq.CX(), float64(g.Map.H)/2-hq.CY()
	d := math.Hypot(dx, dy)
	tacTeleport(g, sq, hq.CX()+dx/d*24, hq.CY()+dy/d*24)
	lead := sq.alive()[0]
	sp0 := g.unitSpeed(lead)
	if !g.TacRetreat(sq) {
		t.Fatal("retreat refused")
	}
	g.tacRefreshSquads()
	if !lead.tacRet || math.Abs(g.unitSpeed(lead)-sp0*tacRetreatSpeed) > 1e-9 {
		t.Errorf("retreat speed %v, normal %v", g.unitSpeed(lead), sp0)
	}
	if tacCaptures(lead) {
		t.Error("retreating unit counts for capture")
	}
	h0 := lead.HP
	st := &Stats{Atk: 10, Attacks: map[int]float64{clsMelee: 10}}
	g.dealDamage(1, 0, st, lead, 1)
	if got, want := h0-lead.HP, calcDamage(st, lead.St)*tacRetreatDamage; math.Abs(got-want) > 0.51 {
		t.Errorf("retreating unit took %.2f, want %.2f", got, want)
	}
	tacRun(g, 40)
	if sq.Retreat || lead.tacRet {
		t.Fatalf("retreat did not end (distance %.1f)", edgeDist(lead, hq))
	}
	if edgeDist(lead, hq) > 7 {
		t.Errorf("squad stopped %.1f from the headquarters", edgeDist(lead, hq))
	}
	// 비행 분대
	for _, c := range tacFamilies()[0] {
		for _, l := range LinesFor(GD.CivByKey[c]) {
			u := GD.Units[l.Tiers[0][0]]
			if !tacLineOK(l) || !u.Fly {
				continue
			}
			fsq := g.tacSpawnSquad(g.P[0], u.ID, hq.CX()+dx/d*26, hq.CY()+dy/d*26, false)
			if !g.TacRetreat(fsq) {
				t.Fatal("flying squad cannot retreat")
			}
			tacRun(g, 40)
			if fsq.Retreat {
				t.Errorf("flying squad %s never finished its retreat", u.Name)
			}
			return
		}
	}
}

// 보충: 기지 근처에서만, 새 분대보다 싸게, 한 명씩 도착한다.
func TestTacticalReinforce(t *testing.T) {
	g := tacQuiet(t)
	p := g.P[0]
	sq := tacFirstSquad(t, g, 0)
	u := GD.Units[sq.UID]
	if ok, _ := g.TacReinforce(sq); ok {
		t.Error("reinforced a full squad")
	}
	ms := sq.alive()
	lost := len(ms) - 1
	for _, e := range ms[1:] {
		e.Dead = true
	}
	g.tacRefreshSquads()
	hq := g.tacHQ(0)
	keepX, keepY := ms[0].X, ms[0].Y
	dx, dy := float64(g.Map.W)/2-hq.CX(), float64(g.Map.H)/2-hq.CY()
	d := math.Hypot(dx, dy)
	tacTeleport(g, sq, hq.CX()+dx/d*26, hq.CY()+dy/d*26)
	if ok, _ := g.TacReinforce(sq); ok {
		t.Fatal("reinforced far from a base")
	}
	tacTeleport(g, sq, keepX, keepY)
	p.Res = [4]float64{1000, 0, 1000, 0}
	one := tacMemberCost(p, u)
	full := p.UnitCost(u)
	if one.F*float64(sq.Size) >= full.F && full.F > 0 || one.F <= 0 {
		t.Errorf("reinforcing is not cheaper: %v per member, %v per squad of %d", one, full, sq.Size)
	}
	if ok, why := g.TacReinforce(sq); !ok {
		t.Fatal(why)
	}
	if sq.Pending != lost || 1000-p.Res[0] != one.F*float64(lost) {
		t.Errorf("pending %d, paid %v, want %d × %v", sq.Pending, 1000-p.Res[0], lost, one.F)
	}
	tacRun(g, tacReinforceSec*float64(lost)+2)
	g.tacRefreshSquads()
	if len(sq.alive()) != sq.Size || sq.Pending != 0 {
		t.Errorf("squad has %d of %d after reinforcing", len(sq.alive()), sq.Size)
	}
	for _, e := range sq.alive() {
		if e.Squad != sq.ID {
			t.Error("reinforcement outside the squad")
		}
	}
	// 전멸하면 남은 보충 값은 돌려받는다
	ms = sq.alive()
	for _, e := range ms[1:] {
		e.Dead = true
	}
	g.tacRefreshSquads()
	g.TacReinforce(sq)
	r := p.Res[0]
	ms[0].Dead = true
	g.tacRefreshSquads()
	if p.Res[0] <= r || g.Tac.Squads[sq.ID] != nil {
		t.Error("no refund for a wiped squad")
	}
}

// 숙련도: 준 피해가 경험치, 4단계, 단계마다 능력치 상승.
func TestTacticalVeterancy(t *testing.T) {
	g := tacQuiet(t)
	sq := tacFirstSquad(t, g, 0)
	e := sq.alive()[0]
	base := *e.St
	esq := tacFirstSquad(t, g, 1)
	tgt := esq.alive()[0]
	g.dealDamage(0, e.ID, e.St, tgt, 1)
	if sq.XP <= 0 {
		t.Fatal("damage gave no experience")
	}
	x := sq.XP
	g.dealDamage(0, e.ID, e.St, g.tacHQ(1), 1)
	if d := sq.XP - x; d > calcDamage(e.St, g.tacHQ(1).St)*tacXPBldMul+0.01 {
		t.Errorf("building damage gave %.1f experience", d)
	}
	for r := 1; r <= 3; r++ {
		sq.XP = tacVetXP[r-1]
		tacRun(g, 0.5)
		if sq.Rank != r || int(e.Vet) != r {
			t.Fatalf("rank %d after %.0f xp", sq.Rank, sq.XP)
		}
		if math.Abs(e.St.HP-math.Round(base.HP*(1+tacVetHP*float64(r)))) > 0.01 || math.Abs(e.St.Atk-base.Atk*(1+tacVetAtk*float64(r))) > 1e-6 || e.St.Reload >= base.Reload {
			t.Errorf("rank %d stats: HP %v atk %v reload %v (base %v %v %v)", r, e.St.HP, e.St.Atk, e.St.Reload, base.HP, base.Atk, base.Reload)
		}
	}
	sq.XP = 1e6
	tacRun(g, 0.5)
	if sq.Rank != 3 {
		t.Errorf("rank %d", sq.Rank)
	}
	if len(tacVetNames) != 4 {
		t.Error("four ranks expected")
	}
	// 능력치 새로 고침 뒤에도 유지, 보충 인원도 같은 단계
	g.refreshStats(g.P[0])
	if e.St.HP <= base.HP {
		t.Error("veteran stats lost after refresh")
	}
	ms := sq.alive()
	ms[len(ms)-1].Dead = true
	g.tacRefreshSquads()
	g.P[0].Res = [4]float64{1000, 0, 1000, 0}
	if ok, why := g.TacReinforce(sq); !ok {
		t.Fatal(why)
	}
	tacRun(g, tacReinforceSec+1)
	for _, m := range sq.alive() {
		if m.Vet != 3 {
			t.Error("reinforcement is not a veteran")
		}
	}
	// 기존 유닛(분대 아님)은 영향 없음
	if s := tacVetStats(&Ent{}, &base); s != &base {
		t.Error("non-veteran stats were copied")
	}
}

// 지휘관: 진영마다 하나, 동시에 하나만, 쓰러지면 본부에서 다시 부른다.
func TestTacticalCommander(t *testing.T) {
	g := tacQuiet(t)
	p := g.P[0]
	hq := g.tacHQ(0)
	uid := g.tacCommanderUnit(p)
	if uid == 0 {
		t.Fatal("no commander unit")
	}
	var hero *TacSquad
	for _, sq := range g.tacSquadsOf(0) {
		if sq.Hero {
			hero = sq
		}
	}
	if hero == nil || hero.Size != 1 || !hero.members[0].Hero {
		t.Fatal("no commander on the field")
	}
	p.Res = [4]float64{2000, 0, 2000, 500}
	if g.CmdTrain(p, hq, uid, true) {
		t.Fatal("second commander queued")
	}
	if ok, _, why := g.tacTrainOK(p, hq, uid); ok || why == "" {
		t.Error("no reason given for refusing a second commander")
	}
	n0 := g.tacSquadCount(0)
	hero.members[0].Dead = true
	g.tacRefreshSquads()
	if g.tacSquadCount(0) != n0 {
		t.Error("the commander counted against the squad cap")
	}
	if !g.CmdTrain(p, hq, uid, true) {
		t.Fatal("could not call the commander again")
	}
	if c := tacCommanderCost; 2000-p.Res[0] != c.F || 2000-p.Res[2] != c.G || 500-p.Res[3] != c.S {
		t.Errorf("commander cost: %v", p.Res)
	}
	if g.CmdTrain(p, hq, uid, true) {
		t.Error("two commanders queued")
	}
	tacRun(g, tacCommanderSec+2)
	g.tacRefreshSquads()
	n := 0
	for _, sq := range g.tacSquadsOf(0) {
		if sq.Hero {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d commanders after the recall", n)
	}
	// 본부는 다른 것을 생산하지 않는다
	for _, o := range g.tacLineOpts(p) {
		if g.CmdTrain(p, hq, o.UID, false) {
			t.Errorf("headquarters produced %s", GD.Units[o.UID].Name)
		}
	}
}

// 저장·불러오기: 전술 전투 상태가 그대로 돌아온다.
func TestTacticalSaveLoad(t *testing.T) {
	tacNeedFiles(t)
	g := tacGame(tmap(1), 120, 77, 2, tcv(0, 2), tcv(0, 4))
	tacRun(g, 150)
	sq := tacFirstSquad(t, g, 0)
	sq.XP, sq.Rank = tacVetXP[0]+5, 1
	for _, e := range sq.alive() {
		e.Vet = 1
		e.St = entStats(g.P[0], e)
	}
	g.Tac.Points[0].Owner, g.Tac.Points[0].Prog, g.Tac.Points[0].CapBy = 1, 0.3, 0
	g.Tac.Score[teamOf(g.P[1])] = 321
	g.tacRefreshSquads()
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name)
	g2, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	if g2.Tac == nil || !g2.P[0].tac {
		t.Fatal("tactical state not restored")
	}
	if len(g2.Tac.Points) != len(g.Tac.Points) || g2.Tac.Points[0] != g.Tac.Points[0] {
		t.Errorf("points differ: %+v / %+v", g2.Tac.Points[0], g.Tac.Points[0])
	}
	if g2.Tac.Score[teamOf(g2.P[1])] != 321 || g2.Tac.NextSquad != g.Tac.NextSquad {
		t.Errorf("score %v next squad %d/%d", g2.Tac.Score, g2.Tac.NextSquad, g.Tac.NextSquad)
	}
	if len(g2.Tac.Squads) != len(g.Tac.Squads) {
		t.Fatalf("squads %d → %d", len(g.Tac.Squads), len(g2.Tac.Squads))
	}
	for id, a := range g.Tac.Squads {
		b := g2.Tac.Squads[id]
		if b == nil || a.UID != b.UID || a.Size != b.Size || a.Rank != b.Rank || a.XP != b.XP || a.Hero != b.Hero || a.Retreat != b.Retreat || a.Pending != b.Pending || len(a.alive()) != len(b.alive()) {
			t.Errorf("squad %d differs: %+v / %+v", id, a, b)
		}
	}
	sq2 := g2.Tac.Squads[sq.ID]
	if e := sq2.alive()[0]; e.Vet != 1 || e.St.HP <= g2.P[0].Stats(e.U).HP {
		t.Error("veteran stats not restored")
	}
	for pid := range g.P {
		a, b := g.tacHQ(pid), g2.tacHQ(pid)
		if b == nil || a.St.HP != b.St.HP || a.HP != b.HP || b.St.Atk != tacHQAtk || b.Name() != a.Name() {
			t.Errorf("headquarters of %d differs", pid)
		}
		if g.P[pid].Age != g2.P[pid].Age || g.P[pid].Res != g2.P[pid].Res || g2.P[pid].PopCap != g.tacSquadCap(g.P[pid]) {
			t.Errorf("player %d differs", pid)
		}
		if n, m := tacCountBld(g, pid, func(e *Ent) bool { return e.TacRole == tacRoleHQTower }), tacCountBld(g2, pid, func(e *Ent) bool { return e.TacRole == tacRoleHQTower && e.St.HP > buildingStats(g2.P[pid], e.BK).HP }); n != m {
			t.Errorf("player %d: %d headquarters towers, %d restored", pid, n, m)
		}
	}
	// 불러온 판이 이어서 돌아간다
	tacRun(g2, 60)
	if g2.Time < g.Time+59 && !g2.Over {
		t.Error("loaded game does not run")
	}
	for _, p := range g2.P {
		if p.Res[1] != 0 {
			t.Error("loaded game is not running tactical income")
		}
	}
}

// 기존 모드는 그대로: 전술 상태 없음, 분대 번호 0, 비용·승패·저장 형식 변화 없음.
func TestTacticalLeavesClassicAlone(t *testing.T) {
	tacLoad()
	s := Settings{Mode: "random", MapType: tmap(0), MapSize: 96, Seed: 9, Difficulty: 1, Players: []PlayerSetup{{CivKey: tcv(0, 0)}, {CivKey: tcv(0, 1), Color: 1}}}
	g := NewGame(s)
	if g.Tac != nil {
		t.Fatal("classic game has tactical state")
	}
	tacRun(g, 120)
	vils := 0
	for _, e := range g.Kuli {
		if e.Squad != 0 || e.Vet != 0 || e.TacRole != 0 || e.tacRet {
			t.Fatal("classic entity carries tactical data")
		}
		if e.T == EUnit && e.IsVillager() {
			vils++
		}
	}
	if vils == 0 || g.townCenter(0) == nil || g.homeBuilding(0) != g.townCenter(0) {
		t.Error("classic start changed")
	}
	p := g.P[0]
	for _, l := range LinesFor(p.Civ) {
		u := GD.Units[l.Tiers[0][0]]
		if u == nil {
			continue
		}
		c := p.UnitCost(u)
		w := u.Cost
		for _, m := range p.Mods {
			if m.Sel != nil && !m.Sel(u) {
				continue
			}
			switch m.Stat {
			case "cost":
				w = w.Scale(m.Val)
			case "costg":
				w.G *= m.Val
			case "costf":
				w.F *= m.Val
			case "costw":
				w.W *= m.Val
			}
		}
		if c != (Cost{math.Round(w.F), math.Round(w.W), math.Round(w.G), math.Round(w.S)}) {
			t.Errorf("classic cost of %s changed: %v", u.Name, c)
		}
	}
	if p.BldCost(BBarracks) == tacBldCost[BBarracks] && p.bdata(BBarracks).Cost != tacBldCost[BBarracks] {
		t.Error("classic building cost changed")
	}
	if ok, _ := g.CanBuildKind(p, BHouse); !ok {
		t.Error("classic building refused")
	}
	// 저장 파일에 전술 상태가 들어가지 않고, 전술 항목이 없는 옛 저장 형식도 읽힌다
	tacNeedFiles(t)
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name)
	raw, err := storageRead(filepath.Join(saveDir(), name))
	if err != nil {
		t.Fatal(err)
	}
	zr, _ := gzip.NewReader(bytes.NewReader(raw))
	var plain bytes.Buffer
	plain.ReadFrom(zr)
	if _, sg, _, _, err := migDecodeSave(name, raw); err != nil || sg.Tac != nil {
		t.Errorf("classic save carries tactical state (%v)", err)
	}
	for _, se := range func() []SaveEnt { _, sg, _, _, _ := migDecodeSave(name, raw); return sg.Kuli }() {
		if se.E.Squad != 0 || se.E.Vet != 0 || se.E.TacRole != 0 {
			t.Fatal("classic save entity carries tactical data")
		}
	}
	_ = plain
	g2, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	if g2.Tac != nil || g2.P[0].tac || len(g2.Kuli) == 0 {
		t.Error("classic save loaded as tactical")
	}
	tacRun(g2, 20)
	// 옛 형식 흉내: 전술 항목이 없는 구조체로 쓴 것을 지금 구조체로 읽는다
	type oldEnt struct {
		ID, Owner int
		X, Y      float64
	}
	type newEnt struct {
		ID, Owner int
		X, Y      float64
		Squad     int
		Vet       uint8
		TacRole   uint8
		Tac       *TacState
	}
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(oldEnt{ID: 7, Owner: 1, X: 2}); err != nil {
		t.Fatal(err)
	}
	var ne newEnt
	if err := gob.NewDecoder(&buf).Decode(&ne); err != nil || ne.ID != 7 || ne.Squad != 0 || ne.Tac != nil {
		t.Errorf("old format: %v %+v", err, ne)
	}
	// 캠페인·다른 모드의 승패 판정은 그대로 돈다
	for _, e := range g.Kuli {
		if e.Owner == 1 {
			e.Dead = true
		}
	}
	tacRun(g, 2)
	if !g.Over || g.Winner != teamOf(g.P[0]) {
		t.Error("classic conquest victory broken")
	}
}

// 모든 진영이 전술 전투를 시작하고, 지을 수 있는 생산 건물마다 분대를 생산한다.
func TestTacticalEveryFaction(t *testing.T) {
	total, lines := 0, 0
	for f, fam := range tacFamilies() {
		for i, c := range fam {
			g := tacGame(tmap(i), 96, int64(40+i), 1, c, tcv(f, i+1))
			for _, p := range g.P {
				p.AI = nil
			}
			p := g.P[0]
			hq := g.tacHQ(0)
			if hq == nil {
				t.Errorf("%s: no headquarters", c)
				continue
			}
			if g.tacCommanderUnit(p) == 0 || tacCommanderID(p.Civ) == 0 {
				t.Errorf("%s: no commander", c)
			}
			if n := g.tacSquadCount(0); n != tacStartSquads {
				t.Errorf("%s: %d starting squads", c, n)
			}
			if len(g.tacUnitOptions(p, true)) == 0 {
				t.Errorf("%s: nothing to produce at tier 1", c)
			}
			// 3단계까지 올리고 모든 생산 건물을 지어 계열마다 한 분대씩 뽑는다
			p.Eco.Instant = true
			p.Res = [4]float64{1e6, 0, 1e6, 1e6}
			for p.Age < 3 {
				if ok, why := g.TacTierUp(p); !ok {
					t.Fatalf("%s: tier up: %s", c, why)
				}
				tacRun(g, 1.5)
			}
			p.NoFog = true
			blds := map[BKind]*Ent{}
			nProd := 0
			for _, k := range tacBuildMenu {
				ok, why := g.CanBuildKind(p, k)
				if !ok {
					if tacIsProd(k) && tacUsesProd(p.Civ, k) {
						t.Errorf("%s: cannot build %v: %s", c, k, why)
					}
					continue
				}
				if !tacIsProd(k) {
					continue
				}
				nProd++
				sz := bldSize(p.Civ, k)
			search:
				for r := float64(hq.Size)/2 + 5; r <= tacBuildRadiusHQ; r++ {
					for a := 0.0; a < 6.28; a += 0.15 {
						x, y := int(hq.CX()+math.Cos(a)*r)-sz/2, int(hq.CY()+math.Sin(a)*r)-sz/2
						if g.CanPlace(p, k, x, y) && (&AI{}).gapOK(g, x, y, sz) {
							blds[k] = g.PlaceOrder(p, k, x, y, nil)
							break search
						}
					}
				}
				if blds[k] == nil {
					t.Errorf("%s: no room for %v near the headquarters", c, k)
				}
			}
			if nProd == 0 {
				t.Errorf("%s: no production building", c)
			}
			tacRun(g, 2)
			opts := g.tacLineOpts(p)
			if len(opts) < 3 {
				t.Errorf("%s: only %d unit lines", c, len(opts))
			}
			for _, o := range opts {
				b := blds[o.Bld]
				if b == nil || !b.Built {
					t.Errorf("%s: line %s has no building (%v)", c, o.Line, o.Bld)
					continue
				}
				if o.Tier > 3 {
					t.Errorf("%s: line %s needs tier %d", c, o.Line, o.Tier)
				}
				u := GD.Units[o.UID]
				// 한도에 걸리지 않게 앞서 만든 분대를 치운다
				for _, sq := range g.tacSquadsOf(0) {
					if !sq.Hero {
						for _, e := range sq.members {
							e.Dead = true
						}
					}
				}
				g.tacRefreshSquads()
				if !g.CmdTrain(p, b, o.UID, false) {
					_, _, why := g.tacTrainOK(p, b, o.UID)
					t.Errorf("%s: cannot produce %s: %s", c, u.Name, why)
					continue
				}
				tacRun(g, 0.6)
				g.tacRefreshSquads()
				found := false
				for _, sq := range g.tacSquadsOf(0) {
					if sq.UID == o.UID && len(sq.members) == tacSquadSize(u) {
						found = true
					}
				}
				if !found {
					t.Errorf("%s: no squad of %s appeared", c, u.Name)
				}
				if cost := p.UnitCost(u); cost.F < 25 || cost.W != 0 || cost.S != 0 {
					t.Errorf("%s: cost of %s is %v", c, u.Name, cost)
				}
				lines++
			}
			total++
		}
	}
	t.Logf("%d factions, %d unit lines produced", total, lines)
}

// 컴퓨터끼리의 판이 승패에 이른다(두 계열 모두).
func TestTacticalAIGames(t *testing.T) {
	type game struct {
		f, a, b, m, size int
	}
	games := []game{{0, 1, 2, 0, 96}, {1, 0, 3, 1, 120}}
	if os.Getenv("TAC_AI_FULL") != "" {
		games = append(games, game{0, 5, 9, 2, 144}, game{1, 7, 12, 3, 96}, game{0, 20, 31, 1, 120}, game{1, 15, 22, 0, 144})
	}
	if len(tacFamilies()) < 2 {
		t.Log("only one faction family in this edition")
	}
	for gi, gm := range games {
		g := tacGame(tmap(gm.m), gm.size, int64(100+gi*10+gm.size), 2, tcv(gm.f, gm.a), tcv(gm.f, gm.b))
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
		label := fmt.Sprintf("%s %d", g.Map.Kind, gm.size)
		t.Logf("%s: over=%v winner=%d %q %s | max squads %d, top tier %d, retreats %d, reinforcements %d, real %v",
			label, g.Over, g.Winner, g.WinText, tacLine(g), maxSq, tiers, retreats, reinf, time.Since(start).Round(time.Millisecond))
		if !g.Over {
			t.Errorf("%s: no decision after %.0fs", label, g.Time)
			continue
		}
		if g.Winner < 0 {
			t.Errorf("%s: no winner", label)
		}
		if maxSq < 4 || tiers < 2 && g.Time > 900 {
			t.Errorf("%s: the AI did not grow (squads %d, tier %d)", label, maxSq, tiers)
		}
		if retreats == 0 || reinf == 0 {
			t.Errorf("%s: the AI never retreated (%d) or reinforced (%d)", label, retreats, reinf)
		}
	}
}

// 번역: 전술 전투 파일의 모든 한글 문자열이 여섯 언어 목록에 있다.
func TestTacticalTranslations(t *testing.T) {
	tacNeedFiles(t)
	tacLoad()
	files, _ := filepath.Glob("m71[0-47]_tactical*.go")
	if len(files) < 5 {
		t.Fatalf("tactical sources not found: %v", files)
	}
	var keys []string
	seen := map[string]bool{}
	fset := token.NewFileSet()
	for _, f := range files {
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
	last := gameModes[len(gameModes)-1]
	if last.Key != tacMode {
		t.Fatal("tactical mode is not the last mode")
	}
	keys = append(keys, last.Name, last.Desc, "왼쪽 클릭: 선택 · 오른쪽 클릭: 명령 · H: 본부 · T: 퇴각 · G: 보충")
	if len(keys) < 60 {
		t.Fatalf("only %d strings found", len(keys))
	}
	if f := os.Getenv("TAC_DUMPKEYS"); f != "" {
		os.WriteFile(f, []byte(strings.Join(keys, "\x00")), 0o644)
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
			if _, ok := trDict[k]; !ok {
				t.Errorf("%s: no translation for %q", l.Code, k)
			}
		}
		// 조합된 문장도 한글이 남지 않는다
		for _, s := range []string{
			fmt.Sprintf("%s 분대", "병사"), fmt.Sprintf("분대 %d/%d", 3, 8), fmt.Sprintf("기술 %d단계", 2), fmt.Sprintf("기술 %d단계 필요", 3),
			fmt.Sprintf("인원 %d/%d · 숙련도: %s", 2, 5, tacVetNames[2]), fmt.Sprintf("분대 %d개 퇴각", 2), fmt.Sprintf("최대 %d개", 2),
			"본부" + " (" + "병사" + ")", fmt.Sprintf("%s이(가) %s을(를) 점령했습니다.", "병사", tacPointNames[2]),
		} {
			old := trDict["병사"]
			trDict["병사"] = "X"
			trCache = map[string]string{}
			if out := tr(s); hasHangul(out) {
				t.Errorf("%s: %q → %q", l.Code, s, out)
			}
			if old == "" {
				delete(trDict, "병사")
			} else {
				trDict["병사"] = old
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
		for _, e := range g.Kuli {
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
			measure(fmt.Sprintf("tactical %d", size), tacGame(tmap(0), size, 7, 2, tcv(0, 0), tcv(0, 1)), warm)
		}
		for _, warm := range []float64{600, 900} {
			g := NewGame(Settings{Mode: "random", MapType: tmap(0), MapSize: size, Seed: 7, Difficulty: 2, Players: []PlayerSetup{{CivKey: tcv(0, 0)}, {CivKey: tcv(0, 1), Color: 1}}})
			measure(fmt.Sprintf("classic %d", size), g, warm)
		}
	}
}

// 전술 전투가 없던 판으로 만든 저장 파일이 그대로 읽힌다. TAC_OLDSAVE=<파일> 일 때만.
func TestTacticalOldSave(t *testing.T) {
	src := os.Getenv("TAC_OLDSAVE")
	if src == "" {
		t.Skip("set TAC_OLDSAVE to a save file made by an earlier build")
	}
	tacLoad()
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	name := "tac-oldsave-test.rsav"
	if err := storageWrite(filepath.Join(saveDir(), name), data); err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name)
	g, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	if g.Tac != nil || g.S.Mode == tacMode {
		t.Fatal("old save loaded as a tactical game")
	}
	n := 0
	for _, e := range g.Kuli {
		if e.Squad != 0 || e.Vet != 0 || e.TacRole != 0 {
			t.Fatal("old save entity carries tactical data")
		}
		if !e.Dead {
			n++
		}
	}
	t0 := g.Time
	tacRun(g, 60)
	if g.Time < t0+59 && !g.Over {
		t.Error("loaded game does not run")
	}
	t.Logf("old save: mode %s, %d entities, t=%.0f → %.0f", g.S.Mode, n, t0, g.Time)
}
