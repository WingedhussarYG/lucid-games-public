package main

import (
	"math"
	"testing"
)

// 전술 전투 5차 시험: 컴퓨터는 자기 시야에 든 적 분대만 위협으로 보고(지도 전체를 보지 않는다), 움직이는 방향으로 노리는 거점을
// 어림한다. 요격은 가까운 빈 분대를 전력이 엇비슷할 만큼 보내고, 모자라면 길목에서는 보내지 않지만 점령당하는 내 거점은 지킨다.

// tacIcptScene: 사람(0)과 컴퓨터(1, 보통 이상)의 판. 거점 하나(target)를 컴퓨터 것으로, 나머지는 사람 것으로 둔다
// (사람 분대가 제 편 거점으로 가는 것은 위협이 아니므로 시험이 target 하나만 본다).
func tacIcptScene(t *testing.T, diff int) (g *Game, ai *Player, target int, uid int) {
	t.Helper()
	g = tacQuiet(t)
	ai = g.P[1]
	ai.AI = newAI(g, ai, diff)
	for _, p := range g.P {
		p.NoFog, p.RevealAll = false, false
	}
	// 시야가 가장 넓은 병종(관찰 분대가 몇 칸 떨어진 적을 볼 수 있게)
	best := 0.0
	for _, o := range g.tacUnitOptions(ai, true) {
		if u := GD.Units[o.UID]; tacSquadSize(u) >= 2 && u.LOS > best {
			uid, best = o.UID, u.LOS
		}
	}
	if best < 6 {
		t.Skipf("no unit sees far enough (best sight %.1f)", best)
	}
	// 지도 가운데에 가장 가까운 거점
	cx, cy := float64(g.Map.W)/2, float64(g.Map.H)/2
	for i := range g.Tac.Points {
		pt, bp := &g.Tac.Points[i], &g.Tac.Points[target]
		if math.Hypot(pt.X-cx, pt.Y-cy) < math.Hypot(bp.X-cx, bp.Y-cy) {
			target = i
		}
	}
	for i := range g.Tac.Points {
		pt := &g.Tac.Points[i]
		pt.Owner, pt.CapBy, pt.Prog = 0, -1, 0
	}
	g.Tac.Points[target].Owner = 1
	// 시험에 쓰지 않는 분대는 치운다
	for _, e := range g.Kuli {
		if e.T == EUnit {
			e.Dead = true
		}
	}
	g.tacRefreshSquads()
	return
}

// tacIcptMove: 분대를 (dx,dy)만큼 옮기고 시간을 dt 흘린 것으로 친다(시야도 다시 계산).
func tacIcptMove(g *Game, sq *TacSquad, dx, dy, dt float64) {
	for _, e := range sq.alive() {
		e.X += dx
		e.Y += dy
	}
	g.Time += dt
	g.rebuildGrid()
	g.updateVisibility()
}

// 거점에서 (ux,uy) 방향으로 d 떨어진 빈 칸
func tacIcptAt(g *Game, target int, ux, uy, d float64) (float64, float64) {
	pt := &g.Tac.Points[target]
	x, y, _ := g.Map.FreeNear(int(pt.X+ux*d), int(pt.Y+uy*d), false)
	return float64(x) + 0.5, float64(y) + 0.5
}

func tacIcptDir(g *Game, target int) (float64, float64) {
	pt := &g.Tac.Points[target]
	dx, dy := float64(g.Map.W)/2-pt.X+7, float64(g.Map.H)/2-pt.Y+3
	d := math.Hypot(dx, dy)
	return dx / d, dy / d
}

func TestTacticalThreatDetection(t *testing.T) {
	g, ai, target, uid := tacIcptScene(t, 2)
	a := ai.AI
	ux, uy := tacIcptDir(g, target)
	ex, ey := tacIcptAt(g, target, ux, uy, 24)
	foe := g.tacSpawnSquad(g.P[0], uid, ex, ey, false)
	g.tacRefreshSquads()
	g.rebuildGrid()
	g.updateVisibility()
	m := g.tacIcptOf(ai.ID)
	// 시야 밖의 적은 모른다(지도 전체를 보지 않는다)
	if th := a.tacThreats(g, ai, m); len(th) != 0 {
		t.Fatalf("threat seen through fog: %+v", th)
	}
	// 적 곁에 정찰 분대를 두면 보인다. 처음 본 순간은 움직임을 모르므로(서 있음) 멀리 있는 적은 아직 위협이 아니다.
	ox, oy := tacIcptAt(g, target, ux, uy, 27)
	g.tacSpawnSquad(ai, uid, ox, oy, false)
	g.tacRefreshSquads()
	g.updateVisibility()
	if !g.VisibleTo(ai, foe.alive()[0]) {
		t.Fatal("observer does not see the foe")
	}
	for _, x := range a.tacThreats(g, ai, m) {
		if x.pt == target {
			t.Fatalf("standing far foe counted as threat: %+v", x)
		}
	}
	// 거점 쪽으로 2초에 3칸: 그 거점을 노린다
	tacIcptMove(g, foe, -ux*3, -uy*3, 2)
	th := a.tacThreats(g, ai, m)
	if len(th) != 1 || th[0].pt != target || th[0].cap || !th[0].owned || th[0].eta > 30 || th[0].str < 0.3 {
		t.Fatalf("approach not detected: %+v", th)
	}
	// 반대로 걸어가면 위협이 아니다
	tacIcptMove(g, foe, ux*3, uy*3, 2)
	tacIcptMove(g, foe, ux*3, uy*3, 2)
	for _, x := range a.tacThreats(g, ai, m) {
		if x.pt == target {
			t.Fatalf("retreating foe still threatens the point: %+v", x)
		}
	}
	// 점령 반경 안이면(관찰 분대를 함께 옮긴다) 점령 위협
	pt := &g.Tac.Points[target]
	for _, sq := range g.tacSquadsOf(ai.ID) {
		cx, cy := sq.center()
		tacIcptMove(g, sq, pt.X+ux*4-cx, pt.Y+uy*4-cy, 0)
	}
	fx, fy := foe.center()
	tacIcptMove(g, foe, pt.X+ux*2-fx, pt.Y+uy*2-fy, 1)
	th = a.tacThreats(g, ai, m)
	if len(th) != 1 || th[0].pt != target || !th[0].cap {
		t.Fatalf("capture threat not detected: %+v", th)
	}
}

func TestTacticalInterceptAssignment(t *testing.T) {
	g, ai, target, uid := tacIcptScene(t, 2)
	a := ai.AI
	ux, uy := tacIcptDir(g, target)
	ex, ey := tacIcptAt(g, target, ux, uy, 22)
	foe := g.tacSpawnSquad(g.P[0], uid, ex, ey, false)
	// 가까운 분대(길목 옆), 중간 분대, 아주 먼 분대(제때 닿지 못한다)
	nx, ny := tacIcptAt(g, target, ux, uy, 6)
	near := g.tacSpawnSquad(ai, uid, nx, ny, false)
	mx, my := tacIcptAt(g, target, -ux, -uy, 10)
	mid := g.tacSpawnSquad(ai, uid, mx, my, false)
	pt := &g.Tac.Points[target]
	var far *TacSquad
	for _, c := range [][2]float64{{4, 4}, {float64(g.Map.W) - 5, 4}, {4, float64(g.Map.H) - 5}, {float64(g.Map.W) - 5, float64(g.Map.H) - 5}} {
		if far == nil || math.Hypot(c[0]-pt.X, c[1]-pt.Y) > 60 {
			if s := g.tacSpawnSquad(ai, uid, c[0], c[1], false); s != nil {
				if fx, fy := s.center(); math.Hypot(fx-pt.X, fy-pt.Y) > 60 {
					far = s
					break
				}
				for _, e := range s.alive() {
					e.Dead = true
				}
			}
		}
	}
	g.tacRefreshSquads()
	if near == nil || mid == nil || far == nil || foe == nil {
		t.Fatal("spawn failed")
	}
	th := []tacThreat{{foe: foe, pt: target, x: ex, y: ey, str: 1, eta: 22 / tacSqSpeed(foe), owned: true, w: 3}}
	pool := []*TacSquad{far, mid, near}
	plan := a.tacPlanIntercepts(g, th, pool)
	if _, ok := plan[near]; !ok || len(plan) != 1 {
		t.Fatalf("expected the nearest squad alone (parity), got %d squads, near=%v", len(plan), plan[near])
	}
	// 적이 둘 몫이면 가까운 두 분대(먼 분대는 제때 닿지 못해 빠진다)
	th[0].str = 1.6
	plan = a.tacPlanIntercepts(g, th, pool)
	if _, ok := plan[far]; ok || len(plan) != 2 {
		t.Fatalf("expected near+mid, got %d (far=%v)", len(plan), plan[far] != 0 || len(plan) > 2)
	}
	// 내 편이 크게 모자라면(분대마다 3할만 남음) 길목에서는 맞서지 않는다
	for _, sq := range []*TacSquad{near, mid, far} {
		for _, e := range sq.alive() {
			e.HP = e.St.HP * 0.3
		}
	}
	th[0].str = 1
	if plan = a.tacPlanIntercepts(g, th, pool); len(plan) != 0 {
		t.Fatalf("outnumbered squads sent to intercept: %d", len(plan))
	}
	// 그래도 내 거점이 점령당하는 중이면 지킨다(절반 이상이면)
	th[0].cap, th[0].eta = true, 0
	if plan = a.tacPlanIntercepts(g, th, pool); len(plan) < 2 {
		t.Fatalf("point under capture not defended: %d", len(plan))
	}
	// 쉬움: 길목 요격은 하지 않고, 점령당하는 내 거점에만 한 분대
	for _, sq := range []*TacSquad{near, mid, far} {
		for _, e := range sq.alive() {
			e.HP = e.St.HP
		}
	}
	a.Diff = 0
	th[0].cap, th[0].eta = false, 10
	if plan = a.tacPlanIntercepts(g, th, pool); len(plan) != 0 {
		t.Fatalf("easy AI intercepted on the approach: %d", len(plan))
	}
	th[0].cap, th[0].eta = true, 0
	if plan = a.tacPlanIntercepts(g, th, pool); len(plan) != 1 {
		t.Fatalf("easy AI: expected one defender, got %d", len(plan))
	}
	// 실제 편성: 보이는 적이 거점으로 다가오면 요격 분대가 길목으로 나가고 요격 수가 센다(적 곁의 정찰 분대가 본다)
	a.Diff = 2
	sx, sy := tacIcptAt(g, target, ux, uy, 25)
	g.tacSpawnSquad(ai, uid, sx, sy, false)
	g.tacRefreshSquads()
	g.rebuildGrid()
	g.updateVisibility()
	m := g.tacIcptOf(ai.ID)
	m.started = 0
	a.tacIntercept(g, ai, g.tacHQ(ai.ID), pool, false) // 처음 봄(움직임 모름)
	tacIcptMove(g, foe, -ux*3, -uy*3, 2)
	rest := a.tacIntercept(g, ai, g.tacHQ(ai.ID), pool, false)
	if near.job != tacJobIntercept || near.icpt != foe.ID || m.started != 1 {
		t.Fatalf("intercept not ordered: job=%d icpt=%d started=%d", near.job, near.icpt, m.started)
	}
	for _, sq := range rest {
		if sq == near {
			t.Fatal("interceptor left in the pool")
		}
	}
	// 요격 자리는 거점과 적 사이 길목(점령 반경 밖)
	if d := math.Hypot(near.jobX-pt.X, near.jobY-pt.Y); d < tacCaptureRadius+1 || d > 20 {
		t.Fatalf("intercept spot %.1f tiles from the point", d)
	}
	// 적이 사라지면 요격을 그만둔다
	for _, e := range foe.alive() {
		e.Dead = true
	}
	g.tacRefreshSquads()
	a.tacIntercept(g, ai, g.tacHQ(ai.ID), pool, false)
	if near.job == tacJobIntercept {
		t.Fatal("interceptor kept chasing a dead squad")
	}
}

// 탈환: 잃은 지 얼마 안 된 거점에 보이는 적이 없으면 값어치를 높이고, 적이 지키면 그대로 둔다.
func TestTacticalRetakeWeight(t *testing.T) {
	g, ai, target, uid := tacIcptScene(t, 2)
	a := ai.AI
	m := g.tacIcptOf(ai.ID)
	a.tacIntercept(g, ai, g.tacHQ(ai.ID), nil, false)
	g.Tac.Points[target].Owner = 0
	g.Time += 3
	a.tacIntercept(g, ai, g.tacHQ(ai.ID), nil, false)
	if m.lostT[target] != g.Time {
		t.Fatal("loss not recorded")
	}
	if v := a.tacRetakeMul(g, ai, target); v <= 1 {
		t.Fatalf("abandoned lost point not boosted: %.2f", v)
	}
	ux, uy := tacIcptDir(g, target)
	x, y := tacIcptAt(g, target, ux, uy, 2)
	g.tacSpawnSquad(g.P[0], uid, x, y, false)
	g.tacSpawnSquad(ai, uid, x+1, y+1, false) // 지키는 적이 보이게
	g.tacRefreshSquads()
	g.rebuildGrid()
	g.updateVisibility()
	if v := a.tacRetakeMul(g, ai, target); v != 1 {
		t.Fatalf("defended lost point boosted: %.2f", v)
	}
	g.Time += tacIcptRetakeSec + 1
	for _, e := range g.Kuli {
		if e.T == EUnit {
			e.Dead = true
		}
	}
	g.tacRefreshSquads()
	// 오래된 손실: 탈환 가산은 끝나고, 적이 비워 둔 적 거점 값어치만 남는다(쉬움은 없음).
	if v := a.tacRetakeMul(g, ai, target); v != tacIcptWeakMul {
		t.Fatalf("old loss: want weak-point weight %.2f, got %.2f", tacIcptWeakMul, v)
	}
	a.Diff = 0
	if v := a.tacRetakeMul(g, ai, target); v != 1 {
		t.Fatalf("easy weights an old enemy point: %.2f", v)
	}
}
