package main

import (
	"math"
	"testing"
)

// 전술 전투 4차 시험: 컴퓨터는 내 편이 모든 거점(승리·보급·전략·특수)을 가졌을 때만 상대 본부를 치고,
// 치는 중에 거점 하나라도 주인을 잃으면(중립이 되거나 상대 편에 넘어가면) 본부 공격을 그만두고 거점을 되찾으러 간다.
// 상대가 점령을 진행하는 중인 것만으로는 그만두지 않는다. 따로 버티는 시간은 없다.
// 진영·지도·유닛 이름을 직접 쓰지 않는다(판본마다 다르다).
func TestTacticalAIPointsBeforeHQ(t *testing.T) {
	g := tacGame(tmap(1), 120, 23, 2, tcv(0, 0), tcv(0, 1))
	g.P[1].AI = nil
	tacRun(g, 1)
	// 상대는 병력도 본부 방어탑도 없다(5차 요격·정찰과 함께 돌려도 되찾으러 간 분대가 방어탑에 붙들려 멈추지 않게)
	for _, e := range g.Kuli {
		if e.Owner == 1 && (e.T == EUnit || e.TacRole == tacRoleHQTower) {
			e.Dead = true
		}
	}
	tacRun(g, 0.5)
	p := g.P[0]
	a := p.AI
	if a == nil {
		t.Fatal("player 0 has no AI")
	}
	// 공성 분대를 뽑을 수 있게 기술 단계를 올린다
	p.Eco.Instant = true
	p.Res = [4]float64{1e6, 0, 1e6, 1e6}
	for i := 0; p.Age < 3 && i < 10; i++ {
		g.TacTierUp(p)
		tacRun(g, 1)
	}
	p.Eco.Instant = false
	hq, ehq := g.tacHQ(0), g.tacHQ(1)
	inf := tacUnitOf(t, g, p, tacGroundOK)
	siege, bestD := 0, 0.0
	for _, o := range g.tacLineOpts(p) {
		u := GD.Units[o.UID]
		if u == nil || u.Fly || o.Bld != BSiege || tacHuge(u) {
			continue
		}
		st := p.Stats(u)
		if d := calcDamage(st, ehq.St) * tacHQDamageMul / math.Max(0.5, st.Reload) * float64(tacSquadSize(u)); d >= tacAISiegeDPS && d > bestD {
			siege, bestD = o.UID, d
		}
	}
	if siege == 0 {
		t.Skip("no siege squad strong enough for the headquarters")
	}
	// 전력이 크게 앞서고 공성 분대도 넉넉하다: 거점 조건만 빼면 본부를 칠 상황
	for i := 0; i < 17; i++ {
		uid := inf
		if i >= 7 {
			uid = siege
		}
		g.tacSpawnSquad(p, uid, hq.CX()+float64(hq.fw())/2+5+float64(i%4)*2, hq.CY()+float64(i/4)*3-4, false)
	}
	g.tacRefreshSquads()
	team := teamOf(p)
	diag := func() tacAIDiag { return g.Tac.ai[p.ID].diag }
	setAll := func(owner int) {
		for i := range g.Tac.Points {
			pt := &g.Tac.Points[i]
			pt.Owner, pt.CapBy, pt.Prog = owner, -1, 0
		}
	}
	// 상대 본부에서 가장 가까운 거점(되찾으러 가는 길에 상대 본부 곁을 지난다)
	far := 0
	for i := range g.Tac.Points {
		pt, fp := &g.Tac.Points[i], &g.Tac.Points[far]
		if math.Hypot(pt.X-ehq.CX(), pt.Y-ehq.CY()) < math.Hypot(fp.X-ehq.CX(), fp.Y-ehq.CY()) {
			far = i
		}
	}
	kinds := map[int]bool{}
	for _, pt := range g.Tac.Points {
		kinds[pt.Kind] = true
	}
	if !kinds[tacVictory] || !kinds[tacSupply] || !kinds[tacStrategic] {
		t.Fatalf("map lacks a point kind: %v", kinds)
	}
	order := func() {
		g.tacRefreshSquads()
		a.tacOrders(g, p, hq, g.tacSquadsOf(0))
	}
	assaultSquads := func() int {
		n := 0
		for _, sq := range g.tacSquadsOf(0) {
			if sq.job == tacJobAssault {
				n++
			}
		}
		return n
	}
	// (1) 거점 하나라도 중립이거나 상대 편 것이면 치지 않는다: 종류마다 하나씩(승리·보급·전략) 시험한다
	for _, kind := range []int{tacVictory, tacSupply, tacStrategic} {
		for _, owner := range []int{-1, 1} {
			setAll(0)
			idx := -1
			for i := range g.Tac.Points {
				if g.Tac.Points[i].Kind == kind {
					idx = i
					break
				}
			}
			g.Tac.Points[idx].Owner = owner
			a.attacking = false
			order()
			if a.attacking || assaultSquads() > 0 || diag().all {
				t.Errorf("kind %d owner %d: attacking %v, %d assault squads, all %v", kind, owner, a.attacking, assaultSquads(), diag().all)
			}
			sent := 0
			for _, sq := range g.tacSquadsOf(0) {
				if sq.job == tacJobCapture && sq.jobPt == idx {
					sent++
				}
			}
			if sent == 0 {
				t.Errorf("kind %d owner %d: no squad sent to take the point", kind, owner)
			}
		}
	}
	// (2) 모두 가졌으면 기존 공격·끝내기 판단대로 본부를 친다
	setAll(0)
	order()
	if !a.attacking || assaultSquads() < 5 || !diag().all {
		t.Fatalf("holding every point: attacking %v, %d assault squads, diag %+v", a.attacking, assaultSquads(), diag())
	}
	// (3) 상대가 점령을 진행하는 중이지만 주인은 그대로: 계속 친다
	pt := &g.Tac.Points[far]
	pt.CapBy, pt.Prog = 1, tacNeutralizeFrac*0.9
	order()
	if !a.attacking {
		t.Error("enemy capture progress alone stopped the assault")
	}
	// (4) 그 거점이 중립이 되면(점령 규칙대로 주인을 잃으면) 본부 공격을 그만두고 되찾으러 간다
	pt.Owner = -1
	order()
	sent := 0
	for _, sq := range g.tacSquadsOf(0) {
		if sq.job == tacJobCapture && sq.jobPt == far {
			sent++
		}
	}
	if a.attacking || assaultSquads() > 0 || sent == 0 {
		t.Fatalf("point lost: attacking %v, %d assault squads, %d squads sent back", a.attacking, assaultSquads(), sent)
	}
	// (5) 실제로 돌려 본다: 거점을 되찾을 때까지는 본부를 치지 않고, 되찾으면 다시 친다
	pt.CapBy, pt.Prog = -1, 0
	retaken := -1.0
	for g.Time < 900 && !g.Over {
		g.Update(0.05)
		if a.attacking && !g.tacHoldsAll(team) {
			t.Fatalf("t=%.0f: assaulting while a point is not held", g.Time)
		}
		if retaken < 0 {
			if g.tacHoldsAll(team) {
				retaken = g.Time
			} else {
				for _, sq := range g.tacSquadsOf(0) {
					if sq.job == tacJobAssault {
						t.Fatalf("t=%.0f: squad %d on an assault job before the point was retaken", g.Time, sq.ID)
					}
				}
			}
		}
		if retaken >= 0 && a.attacking {
			break
		}
	}
	t.Logf("point retaken at t=%.0f, assault resumed %v at t=%.0f", retaken, a.attacking, g.Time)
	if retaken < 0 || !a.attacking {
		t.Errorf("did not retake the point and resume: retaken %.0f attacking %v", retaken, a.attacking)
	}
}
