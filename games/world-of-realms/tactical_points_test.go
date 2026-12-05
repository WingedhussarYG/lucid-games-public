package main

import (
	"math"
	"testing"
)

// 전술 전투 4차 시험: 컴퓨터는 내 편이 모든 거점(승리·보급·전략·특수)을 가졌을 때만 상대 본부를 치고,
// 치는 중에 거점 하나라도 주인을 잃으면(중립이 되거나 상대 편에 넘어가면) 본부 공격을 그만두고 거점을 되찾으러 간다.
// 상대가 점령을 진행하는 중인 것만으로는 그만두지 않는다. 따로 버티는 시간은 없다.
func TestTacticalAIPointsBeforeHQ(t *testing.T) {
	g := tacGame(tmap(1), 120, 23, 2, tcv(0), tcv(1))
	g.P[1].AI = nil
	tacRun(g, 1)
	for _, e := range g.Ents {
		if e.T == EUnit && e.Owner == 1 {
			e.Dead = true
		}
	}
	tacRun(g, 0.5)
	p, a := g.P[0], g.P[0].AI
	g.quietAge(p, 2)
	hq, ehq := g.tacHQ(0), g.tacHQ(1)
	inf := tacUnitOf(t, g, p, tacMeleeInf)
	siege := 0
	for id, u := range GD.Units {
		if u.Cat == "siege" {
			st := p.Stats(u)
			if d := calcDamage(st, ehq.St) * tacHQDamageMul / math.Max(0.5, st.Reload); d >= tacAISiegeDPS && (siege == 0 || id < siege) {
				siege = id
			}
		}
	}
	if siege == 0 {
		t.Fatal("no siege unit")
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
	setAll := func(owner int) {
		for i := range g.Tac.Points {
			pt := &g.Tac.Points[i]
			pt.Owner, pt.CapBy, pt.Prog = owner, -1, 0
		}
	}
	// 본부에서 가장 먼 거점(돌아가 되찾는 데 시간이 걸린다)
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
	for k := range []int{tacVictory, tacSupply, tacStrategic} {
		kind := []int{tacVictory, tacSupply, tacStrategic}[k]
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
			if a.attacking || assaultSquads() > 0 || a.tac.diag.all {
				t.Errorf("kind %d owner %d: attacking %v, %d assault squads, all %v", kind, owner, a.attacking, assaultSquads(), a.tac.diag.all)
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
	if !a.attacking || assaultSquads() < 5 || !a.tac.diag.all {
		t.Fatalf("holding every point: attacking %v, %d assault squads, diag %+v", a.attacking, assaultSquads(), a.tac.diag)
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
	hp0 := ehq.HP
	retaken := -1.0
	for g.Time < 600 && !g.Over {
		g.Update(0.05)
		if a.attacking && !g.tacHoldsAll(team) {
			t.Fatalf("t=%.0f: assaulting while a point is not held", g.Time)
		}
		if retaken < 0 && g.tacHoldsAll(team) {
			retaken = g.Time
		}
		if retaken < 0 && ehq.HP < hp0 {
			// 공성 분대가 일부러 본부를 치지 않는다(집결지·본부 공격 일이 없다)
			for _, sq := range g.tacSquadsOf(0) {
				if sq.job == tacJobAssault {
					t.Fatalf("t=%.0f: squad %d on an assault job before the point was retaken", g.Time, sq.ID)
				}
			}
		}
		if retaken >= 0 && a.attacking {
			break
		}
	}
	t.Logf("point retaken at t=%.0f, assault resumed %v at t=%.0f, enemy HQ %.0f -> %.0f", retaken, a.attacking, g.Time, hp0, ehq.HP)
	if retaken < 0 || !a.attacking {
		t.Errorf("did not retake the point and resume: retaken %.0f attacking %v", retaken, a.attacking)
	}
}
