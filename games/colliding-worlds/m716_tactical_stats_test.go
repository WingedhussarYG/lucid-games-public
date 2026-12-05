package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 측정용 시험(환경 변수가 있을 때만 돈다). 1차 소스에서도 그대로 돌아가도록 1차에 있던 것만 쓴다.
//
//	TAC_STATS=1  컴퓨터끼리 여러 판(진영 계열 둘 × 지도 넷 × 씨앗 × 두 구성): 판 길이, 끝난 방식, 역전, 본부 피해.
//	             TAC_STATS_SHARD=i/n 으로 나눠 돌리고, TAC_STATS_SEEDS 로 씨앗 수를 바꾼다.
//	TAC_HQ=1     공성 분대가 본부를 부수는 데 걸리는 시간과 점수 소진 시간을 견준다.
//	TAC_HASH=1   기존 모드가 그대로인지: 정해진 시간 뒤의 상태 요약값을 찍는다(고치기 전 소스의 출력과 견준다).

func TestTacticalStats(t *testing.T) {
	if os.Getenv("TAC_STATS") == "" {
		t.Skip("set TAC_STATS=1")
	}
	shard, shards := 0, 1
	fmt.Sscanf(os.Getenv("TAC_STATS_SHARD"), "%d/%d", &shard, &shards)
	seeds := 3
	if v, err := strconv.Atoi(os.Getenv("TAC_STATS_SEEDS")); err == nil {
		seeds = v
	}
	n := 0
	for f := range tacFamilies() {
		for mi := 0; mi < 4; mi++ {
			for si := 0; si < seeds; si++ {
				for _, cfg := range [][3]int{{120, 2, 2}, {144, 3, 3}} {
					n++
					if n%shards != shard {
						continue
					}
					size, d0, d1 := cfg[0], cfg[1], cfg[2]
					seed := int64(1000 + f*5000 + mi*100 + si*7 + size)
					g := tacGame(tmap(mi), size, seed, d0, tcv(f, mi+si), tcv(f, mi+si*3+2))
					g.P[1].AI.Diff = d1
					tacStatGame(t, g, f, mi, size, seed, d0, d1)
				}
			}
		}
	}
}

func tacStatGame(t *testing.T, g *Game, fam, mi, size int, seed int64, d0, d1 int) {
	start := time.Now()
	t0, t1 := teamOf(g.P[0]), teamOf(g.P[1])
	maxLead := [2]float64{}
	leadChanges, leader := 0, -1
	assaultT := 0.0
	hqMin := [2]float64{1, 1}
	towers0 := [2]int{}
	for i := 0; i < 2; i++ {
		towers0[i] = tacCountBld(g, i, func(e *Ent) bool { return e.TacRole == tacRoleHQTower })
	}
	lost := [2]int{}
	last := 0.0
	for g.Time < 5400 && !g.Over {
		g.Update(0.05)
		if g.Time-last < 2 {
			continue
		}
		last = g.Time
		d := g.Tac.Score[t0] - g.Tac.Score[t1]
		maxLead[0] = math.Max(maxLead[0], d)
		maxLead[1] = math.Max(maxLead[1], -d)
		now := leader
		if d > 15 {
			now = 0
		} else if d < -15 {
			now = 1
		}
		if now != leader {
			if leader >= 0 {
				leadChanges++
			}
			leader = now
		}
		for _, sq := range g.Tac.Squads {
			if sq.job == tacJobAssault {
				assaultT += 2
				break
			}
		}
		for i := 0; i < 2; i++ {
			if !g.Over {
				lost[i] = towers0[i] - tacCountBld(g, i, func(e *Ent) bool { return e.TacRole == tacRoleHQTower })
			}
			if hq := g.tacHQ(i); hq != nil {
				hqMin[i] = math.Min(hqMin[i], hq.HP/hq.St.HP)
			} else if !g.Over || g.Tac.Score[teamOf(g.P[i])] > 0 {
				hqMin[i] = 0 // 본부가 무너졌다(점수로 진 편의 본부는 패배와 함께 사라지므로 세지 않는다)
			}
		}
	}
	w := -1
	if g.Over && g.Winner == t0 {
		w = 0
	} else if g.Over && g.Winner == t1 {
		w = 1
	}
	how, behind := "none", 0.0
	if w >= 0 {
		how = "score"
		if g.Tac.Score[teamOf(g.P[1-w])] > 0 {
			how = "hq"
		}
		behind = maxLead[1-w]
	}
	lostTowers := lost // 진 편의 건물은 패배와 함께 사라지므로 끝나기 직전에 센 값
	fmt.Printf("TACSTAT fam=%d map=%s size=%d seed=%d diff=%d/%d time=%.0f winner=%d how=%s behind=%.0f leadchg=%d assault=%.0f hqmin=%.2f/%.2f towerslost=%d/%d tiers=%d/%d score=%.0f/%.0f kills=%d/%d real=%.1f\n",
		fam, tmap(mi), size, seed, d0, d1, g.Time, w, how, behind, leadChanges, assaultT, hqMin[0], hqMin[1], lostTowers[0], lostTowers[1],
		g.P[0].Age, g.P[1].Age, g.Tac.Score[t0], g.Tac.Score[t1], g.P[0].Kills, g.P[1].Kills, time.Since(start).Seconds())
}

// TestTacticalHQSiege: 3단계 공성(포병) 분대 n개가 상대 본부를 칠 때 본부가 무너지는 시간.
// 방어탑이 서 있을 때와 없을 때를 재고, 같은 판에서 승리 거점을 모두 잃은 편의 점수가 다 닳는 시간과 견준다.
func TestTacticalHQSiege(t *testing.T) {
	if os.Getenv("TAC_HQ") == "" {
		t.Skip("set TAC_HQ=1")
	}
	for f := range tacFamilies() {
		for mi := 0; mi < 2; mi++ {
			for _, towers := range []bool{true, false} {
				for _, n := range []int{6, 10} {
					tacHQSiegeRun(t, f, mi, towers, n)
				}
			}
		}
	}
}

func tacHQSiegeRun(t *testing.T, f, mi int, towers bool, n int) {
	g := tacGame(tmap(mi), 144, int64(700+f*31+mi), 2, tcv(f, mi+1), tcv(f, mi+4))
	for _, p := range g.P {
		p.AI = nil
	}
	tacRun(g, 1)
	p, q := g.P[0], g.P[1]
	for _, e := range g.Kuli {
		if e.T == EUnit && !e.Dead {
			e.Dead = true
		}
	}
	tacRun(g, 0.5)
	p.Eco.Instant = true
	p.Res = [4]float64{1e6, 0, 1e6, 1e6}
	for p.Age < 3 {
		g.TacTierUp(p)
		tacRun(g, 1)
	}
	ehq := g.tacHQ(1)
	// 본부에 가장 큰 피해를 주는 3단계 기갑·포병 분대(지상)
	best, bestD := 0, 0.0
	for _, o := range g.tacLineOpts(p) {
		u := GD.Units[o.UID]
		if u == nil || u.Fly || o.Tier > 3 || o.Bld != BSiege || tacHuge(u) {
			continue
		}
		st := p.Stats(u)
		d := calcDamage(st, ehq.St) * tacHQDamageMul / math.Max(0.5, st.Reload) * float64(tacSquadSize(u))
		if d > bestD {
			best, bestD = o.UID, d
		}
	}
	if best == 0 {
		t.Logf("fam %d map %d: no siege line", f, mi)
		return
	}
	if !towers {
		for _, e := range g.Kuli {
			if e.Owner == 1 && e.T == EBuilding && e.TacRole == tacRoleHQTower {
				e.HP = 0
				e.Dead = true
			}
		}
	}
	// 본부 정면, 제 사거리 바로 안쪽에 늘어선다(펼쳐야 쏘는 포대는 펼친다)
	cx, cy := float64(g.Map.W)/2, float64(g.Map.H)/2
	dx, dy := cx-ehq.CX(), cy-ehq.CY()
	l := math.Max(1, math.Hypot(dx, dy))
	dx, dy = dx/l, dy/l
	r := float64(ehq.fw())/2 + math.Max(2, math.Min(14, p.Stats(GD.Units[best]).Rng-1))
	var sqs []*TacSquad
	for i := 0; i < n; i++ {
		off := (float64(i) - float64(n-1)/2) * 3
		sq := g.tacSpawnSquad(p, best, ehq.CX()+dx*r-dy*off, ehq.CY()+dy*r+dx*off, false)
		if sq != nil {
			sqs = append(sqs, sq)
		}
	}
	g.tacRefreshSquads()
	deployed := 0
	for _, sq := range sqs {
		for _, e := range sq.alive() {
			if abFind(e, "v17_deploy") != nil && g.CmdAbility(e, "v17_deploy", e.X, e.Y, nil) {
				deployed++
			}
		}
	}
	// 거점: 승리 거점은 모두 공격하는 쪽, 나머지는 반반
	for i := range g.Tac.Points {
		pt := &g.Tac.Points[i]
		pt.Owner = i % 2
		if pt.Kind == tacVictory {
			pt.Owner = 0
		}
	}
	drain := g.tacDrain(teamOf(q))
	drainSec := math.Inf(1)
	if drain > 0 {
		drainSec = tacScoreStart / drain
	}
	hp0 := ehq.HP
	start := g.Time
	for g.Time-start < 1500 && !ehq.Dead && ehq.HP > 0 {
		for _, sq := range sqs {
			for _, e := range sq.alive() {
				if e.Ord != OAttack || e.Tgt != ehq.ID {
					g.CmdAttack(e, ehq)
				}
			}
		}
		for i := 0; i < 20; i++ {
			g.Update(0.05)
		}
		g.Tac.Score[teamOf(q)] = tacScoreStart // 점수로 끝나지 않게
		g.Tac.Score[teamOf(p)] = tacScoreStart
	}
	alive := 0
	for _, sq := range sqs {
		alive += len(sq.alive())
	}
	kill := g.Time - start
	if ehq.HP > 0 && !ehq.Dead {
		kill = math.Inf(1)
	}
	fmt.Printf("TACHQ fam=%d map=%s towers=%v squads=%d unit=%s size=%d hqhp=%.0f dps_est=%.1f kill_s=%.0f hp_left=%.2f drain_s=%.0f units_left=%d deployed=%d\n",
		f, tmap(mi), towers, n, GD.Units[best].Name, tacSquadSize(GD.Units[best]), hp0, bestD*float64(n), kill, math.Max(0, ehq.HP)/hp0, drainSec, alive, deployed)
}

// TestClassicStateHash: 기존 모드(전술 전투 제외)를 정해진 시간만큼 돌린 뒤의 상태 요약값.
func TestClassicStateHash(t *testing.T) {
	if os.Getenv("TAC_HASH") == "" {
		t.Skip("set TAC_HASH=1")
	}
	sum := func(g *Game) string {
		h := uint64(1469598103934665603)
		add := func(s string) {
			for i := 0; i < len(s); i++ {
				h = (h ^ uint64(s[i])) * 1099511628211
			}
		}
		for _, e := range g.Kuli {
			add(fmt.Sprintf("%d %d %d %.6f %.6f %.6f %.6f %v %d %d|", e.ID, e.T, e.Owner, e.X, e.Y, e.HP, e.Cool, e.Dead, e.Ord, e.Squad))
		}
		for _, p := range g.P {
			add(fmt.Sprintf("%.6f %.6f %.6f %.6f %d %d %d|", p.Res[0], p.Res[1], p.Res[2], p.Res[3], p.Age, p.Kills, p.Lost))
		}
		add(fmt.Sprint(g.rng.Int63()))
		return fmt.Sprintf("%016x ents=%d over=%v", h, len(g.Kuli), g.Over)
	}
	for f := range tacFamilies() {
		// the order of the modes before public.10 (the modes since retired still run for old saves)
		for i, k := range strings.Fields("random culture relicwin regicide deathmatch frontierwars sudden wonderrace defendwonder koth relic turbo battleroyale") {
			m := ModeDef{Key: k}
			g := NewGame(Settings{Mode: m.Key, MapType: tmap(i), MapSize: 120, Seed: int64(500 + i + 50*f), Difficulty: 2,
				Players: []PlayerSetup{{CivKey: tcv(f, i)}, {CivKey: tcv(f, i+3), Color: 1}, {CivKey: tcv(f, i+6), Color: 2}}})
			for g.Time < 360 && !g.Over {
				g.Update(0.05)
			}
			fmt.Printf("CLASSICHASH fam=%d mode=%s t=%.0f %s\n", f, m.Key, g.Time, sum(g))
		}
	}
	for ci := 0; ci < len(campData); ci += 5 {
		g := NewGame(buildMission(ci, 0).Settings(1))
		for i := 0; i < 20*90; i++ {
			g.Update(0.05)
		}
		fmt.Printf("CLASSICHASH campaign=%d t=%.0f %s\n", ci, g.Time, sum(g))
	}
}

// TestTacticalShotSave: 화면 확인용 저장 파일(TAC_SHOTSAVE=<폴더>). 본부 앞 빈터에 방벽 대열(숲 옆)·돌파 쐐기·위축된 분대를 세우고,
// 적 분대를 앞과 뒤에 두어 곧 싸움이 붙게 하며, 특수 거점 둘을 내 것으로, 승리 점수를 크게 뒤지게 해 둔다.
func TestTacticalShotSave(t *testing.T) {
	out := os.Getenv("TAC_SHOTSAVE")
	if out == "" {
		t.Skip("set TAC_SHOTSAVE")
	}
	g := tacGame(tmap(0), 120, 11, 2, tcv(0, 0), tcv(0, 1))
	g.P[1].AI = nil
	g.P[0].AI = nil
	tacRun(g, 3)
	p, q := g.P[0], g.P[1]
	hq := g.tacHQ(0)
	dx, dy := float64(g.Map.W)/2-hq.CX(), float64(g.Map.H)/2-hq.CY()
	l := math.Hypot(dx, dy)
	dx, dy = dx/l, dy/l
	px, py := -dy, dx
	bx, by := hq.CX()+dx*30, hq.CY()+dy*30
	tacField(g, int(bx), int(by), 9)
	for k := -2; k <= 2; k++ {
		fx, fy := bx+px*2.5+dx*float64(k), by+py*2.5+dy*float64(k)
		g.Map.T[g.Map.I(int(fx), int(fy))] = TForest
	}
	g.rebuildGrid()
	inf := tacUnitOf(t, g, p, func(u *UnitData) bool { return tacWallInf(u) && tacWedgeOK(u) && tacGroundOK(u) })
	face := math.Atan2(dy, dx)
	put := func(pl *Player, x, y, dir float64) *TacSquad {
		sq := g.tacSpawnSquad(pl, inf, x, y, false)
		g.tacRefreshSquads()
		ms := sq.alive()
		for i, e := range ms {
			o := float64(i) - float64(len(ms)-1)/2
			e.X, e.Y, e.Dir = x+px*o*0.9, y+py*o*0.9, dir
			e.Ord, e.Path = OIdle, nil
		}
		g.rebuildGrid()
		return sq
	}
	s1 := put(p, bx+px*1.2, by+py*1.2, face)
	g.TacSetForm(s1, tacFormWall)
	s2 := put(p, bx-px*6, by-py*6, face)
	g.TacSetForm(s2, tacFormWedge)
	s3 := put(p, bx+dx*2-px*1.5, by+dy*2-py*1.5, face)
	s3.Sup = 62
	e1 := put(q, bx+dx*10, by+dy*10, face+math.Pi)
	e1.Sup = 72
	put(q, bx-px*6-dx*5, by-py*6-dy*5, face)
	for i := range g.Tac.Points {
		if k := g.Tac.Points[i].Kind; k == tacWatch || k == tacHospital {
			g.Tac.Points[i].Owner = 0
		}
	}
	for i := range g.Tac.Points {
		if g.Tac.Points[i].Kind == tacVictory {
			g.Tac.Points[i].Owner = 1 // 내 본부가 고립된다
			break
		}
	}
	g.Tac.Score[teamOf(p)], g.Tac.Score[teamOf(q)] = 215, 470
	g.tacRefreshSquads()
	for _, e := range s1.alive() {
		e.Sel = true
	}
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name)
	data, err := storageRead(filepath.Join(saveDir(), name))
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(out, 0o755)
	if err := os.WriteFile(filepath.Join(out, "tac-p2-shot.rsav"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("saved %d bytes: base %.0f,%.0f, squads %d, s1 cover %d", len(data), bx, by, len(g.Tac.Squads), g.tacSquadCover(s1))
}
