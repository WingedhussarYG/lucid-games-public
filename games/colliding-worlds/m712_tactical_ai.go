package main

import (
	"math"
	"sort"
)

// 전술 전투의 컴퓨터 지휘(진영 계열과 상관없이 같은 규칙). 경제·건설 루틴 대신
// 생산·기술 단계 → 손실 분대 퇴각·보충 → 수비조·공격조 편성 → 거점 선택 순으로 생각한다.
// 난이도: 생각하는 간격, 수입 배율(tacAIIncome), 공격조 크기, 퇴각 판단, 전진기지·방어탑 사용이 다르다.

const (
	tacJobNone = iota
	tacJobCapture
	tacJobDefend
	tacJobRecover
	tacJobAssault
	tacJobHold
)

var tacKindWeight = [3]float64{1.0, 1.25, 2.0}

func (a *AI) tacThink(g *Game, p *Player) {
	hq := g.tacHQ(p.ID)
	if hq == nil {
		return
	}
	t := g.Tac
	if t.ai == nil {
		t.ai = map[int]*tacAIState{}
	}
	if t.ai[p.ID] == nil {
		t.ai[p.ID] = &tacAIState{}
	}
	st := t.ai[p.ID]
	squads := g.tacSquadsOf(p.ID)
	a.tacEconomy(g, p, hq, squads)
	a.tacRecover(g, p, squads)
	if g.Time < st.planT {
		return
	}
	st.planT = g.Time + []float64{3, 2.5, 2, 1.5}[clampi(a.Diff, 0, 3)]
	a.tacOrders(g, p, hq, squads)
}

// ---- 생산·건설·기술 ----

func (a *AI) tacEconomy(g *Game, p *Player, hq *Ent, squads []*TacSquad) {
	t := g.Tac
	st := t.ai[p.ID]
	nSq, hero := 0, false
	for _, sq := range squads {
		if sq.Hero {
			hero = true
		} else {
			nSq++
		}
	}
	// 지휘관 재소환
	if uid := g.tacCommanderUnit(p); !hero && uid != 0 && len(hq.BQueue) == 0 {
		g.tacCmdTrain(p, hq, uid)
	}
	// 적 비행 유닛이 보이면 대공 수단을 챙긴다
	air := 0
	for _, e := range g.Kuli {
		if e.T == EUnit && !e.Dead && e.Owner >= 0 && p.Enemy(e.Owner) && e.Flies() && e.IsMilitary() {
			air++
		}
	}
	have := map[BKind]int{}
	unbuilt := 0
	var prod []*Ent
	for _, e := range g.Kuli {
		if e.Dead || e.Owner != p.ID || e.T != EBuilding || e.TacRole == tacRoleHQTower {
			continue
		}
		have[e.BK]++
		if !e.Built {
			unbuilt++
		} else if e.TacRole == 0 && tacIsProd(e.BK) {
			prod = append(prod, e)
		}
	}
	// 생산 건물
	if unbuilt == 0 {
		for _, w := range []struct {
			k    BKind
			when bool
		}{
			{BBarracks, true},
			{BStable, nSq >= 3 || g.Time > 90},
			{BSiege, p.Age >= tacHeavyTier && nSq >= 4},
			{BAirbase, p.Age >= tacHeavyTier && nSq >= 6},
			{BStable, !tacUsesProd(p.Civ, BBarracks)},
			{BBarracks, len(prod) >= 3 && nSq >= 7 && have[BBarracks] < 2},
		} {
			if !w.when || have[w.k] > 0 && !(w.k == BBarracks && have[w.k] < 2 && len(prod) >= 3 && nSq >= 7) {
				continue
			}
			if ok, _ := g.CanBuildKind(p, w.k); !ok {
				continue
			}
			if p.CanAfford(p.BldCost(w.k)) {
				a.tacPlace(g, p, w.k, hq.CX(), hq.CY(), float64(hq.fw())/2+5, tacBuildRadiusHQ-2)
			}
			break
		}
	}
	// 기술 단계
	var reserve Cost
	if p.Age < 3 && t.TierT[p.ID] == 0 {
		need := []int{4, 6}[clampi(p.Age-1, 0, 1)]
		late := []float64{300, 660}[clampi(p.Age-1, 0, 1)]
		if a.Diff == 0 {
			need, late = need+1, late*1.4
		}
		if nSq >= need || g.Time > late {
			c := tacTierCost[clampi(p.Age-1, 0, 1)]
			if p.CanAfford(c) {
				g.TacTierUp(p)
			} else if p.Res[3] >= c.S*0.8 && nSq >= 3 {
				reserve = Cost{F: c.F, G: c.G} // 지휘력이 모였으면 나머지 자원을 아낀다
			}
		}
	}
	st.saveF = reserve.F
	// 분대 생산
	limit := g.tacSquadCap(p)
	if a.Diff == 0 {
		limit = max(3, limit-2)
	}
	if queued := g.tacQueued(p.ID); nSq+queued < limit && queued < 2 && len(prod) > 0 {
		opts := g.tacUnitOptions(p, false)
		type cand struct {
			o tacUnitOpt
			w float64
		}
		var cs []cand
		sum := 0.0
		for _, o := range opts {
			u := GD.Units[o.UID]
			c := p.UnitCost(u)
			if p.Res[0] < c.F+reserve.F || p.Res[2] < c.G+reserve.G {
				continue
			}
			w := 1.0
			for i, k := range a.prefs {
				if k == o.Line {
					w = math.Max(1.4, 3.2-float64(i)*0.5)
					break
				}
			}
			switch {
			case u.Heal > 0 && u.Atk <= 0:
				continue // 치료 전용 분대는 컴퓨터가 다루지 않는다
			case u.AA == 2:
				if air == 0 {
					continue
				}
				w *= 1.5
			case air >= 3 && u.AA == 1:
				w *= 1.8
			}
			if r, ok := sfRoleOf(u); ok && r == RArtillery {
				if nSq < 4 {
					continue
				}
				w *= 0.4
			}
			if u.Fly && nSq < 3 {
				continue // 거점을 점령할 지상 분대를 먼저 갖춘다
			}
			if u.Fly {
				w *= 0.6
			}
			cs = append(cs, cand{o, w})
			sum += w
		}
		if len(cs) > 0 {
			r := g.rng.Float64() * sum
			pick := cs[len(cs)-1].o
			for _, c := range cs {
				if r -= c.w; r <= 0 {
					pick = c.o
					break
				}
			}
			var best *Ent
			for _, b := range prod {
				if b.BK == pick.Bld && (best == nil || len(b.BQueue) < len(best.BQueue)) {
					best = b
				}
			}
			if best != nil && len(best.BQueue) < 2 {
				// 집결지: 본부 앞
				dx, dy := float64(g.Map.W)/2-hq.CX(), float64(g.Map.H)/2-hq.CY()
				d := math.Max(1, math.Hypot(dx, dy))
				best.Rally, best.RX, best.RY = true, hq.CX()+dx/d*(float64(hq.fw())/2+6), hq.CY()+dy/d*(float64(hq.fh())/2+6)
				g.tacCmdTrain(p, best, pick.UID)
			}
		}
	}
	// 적 항공 전력이 많으면 본부 옆에 대공 방어 시설
	if air >= 4 && unbuilt == 0 && a.tick%8 == 4 && !a.tacHasNear(g, p, BDefAir, hq.CX(), hq.CY(), tacBuildRadiusHQ+4) || air >= 10 && unbuilt == 0 && a.tick%16 == 4 {
		if ok, _ := g.CanBuildKind(p, BDefAir); ok && p.CanAfford(p.BldCost(BDefAir)) {
			a.tacPlace(g, p, BDefAir, hq.CX(), hq.CY(), float64(hq.fw())/2+6, tacBuildRadiusHQ-4)
		}
	}
	// 전진기지와 방어탑(어려움 이상)
	if a.Diff >= 2 && unbuilt == 0 && nSq >= 4 && a.tick%8 == 0 {
		home := math.Hypot(float64(g.Map.W)/2-hq.CX(), float64(g.Map.H)/2-hq.CY())
		for i := range t.Points {
			pt := &t.Points[i]
			if pt.Owner < 0 || teamOf(g.P[pt.Owner]) != teamOf(p) || pt.Fight || pt.CapBy >= 0 {
				continue
			}
			far := math.Hypot(pt.X-hq.CX(), pt.Y-hq.CY()) > home*0.6
			if ok, _ := g.CanBuildKind(p, BTownCenter); ok && far && p.CanAfford(p.BldCost(BTownCenter)) && !a.tacHasNear(g, p, BTownCenter, pt.X, pt.Y, 30) {
				if a.tacPlace(g, p, BTownCenter, pt.X, pt.Y, 4.5, tacBuildRadiusPt-2.5) {
					break
				}
			}
			if ok, _ := g.CanBuildKind(p, BTower); ok && pt.Kind == tacVictory && p.Res[0] > 500 && p.CanAfford(p.BldCost(BTower)) && !a.tacHasNear(g, p, BTower, pt.X, pt.Y, 8) {
				if a.tacPlace(g, p, BTower, pt.X, pt.Y, 3, 6) {
					break
				}
			}
		}
	}
}

func (a *AI) tacHasNear(g *Game, p *Player, k BKind, x, y, r float64) bool {
	for _, e := range g.Kuli {
		if !e.Dead && e.Owner == p.ID && e.T == EBuilding && e.BK == k && math.Hypot(e.CX()-x, e.CY()-y) <= r {
			return true
		}
	}
	return false
}

func (a *AI) tacPlace(g *Game, p *Player, k BKind, cx, cy, r0, r1 float64) bool {
	sz := bldSize(p.Civ, k)
	for try := 0; try < 60; try++ {
		ang := g.rng.Float64() * 2 * math.Pi
		d := r0 + g.rng.Float64()*(r1-r0)
		x, y := int(cx+math.Cos(ang)*d)-sz/2, int(cy+math.Sin(ang)*d)-sz/2
		if !g.CanPlace(p, k, x, y) || sz > 1 && !a.gapOK(g, x, y, sz) {
			continue
		}
		if g.PlaceOrder(p, k, x, y, nil) != nil {
			return true
		}
	}
	return false
}

// ---- 퇴각·보충 ----

func (a *AI) tacRecover(g *Game, p *Player, squads []*TacSquad) {
	st := g.Tac.ai[p.ID]
	for _, sq := range squads {
		if sq.Retreat {
			if sq.job != tacJobRecover {
				sq.job, sq.jobT = tacJobRecover, g.Time
			}
			continue
		}
		ms := sq.alive()
		if len(ms) == 0 {
			continue
		}
		hf := sq.hpFrac()
		x, y := sq.center()
		base, bd := g.tacNearestBase(p.ID, x, y)
		hurt := g.Time-sq.hurtT < 3
		if base == nil {
			continue
		}
		if a.Diff >= 1 && hurt && bd > tacBaseRadius {
			weak := sq.Size > 1 && len(ms)*2 <= sq.Size || hf < []float64{0, 0.2, 0.3, 0.34}[clampi(a.Diff, 0, 3)]
			if weak && g.TacRetreat(sq) {
				sq.job, sq.jobT, sq.jobPt = tacJobRecover, g.Time, -1
				continue
			}
		}
		if bd <= tacBaseRadius && len(ms)+sq.Pending < sq.Size { // 쫓기는 중이어도 기지 옆이면 보충한다
			// 기술 단계를 위해 아끼는 중이면 절반 넘게 남은 분대의 보충은 미룬다
			if st.saveF == 0 || len(sq.alive())*2 <= sq.Size || p.Res[0] >= st.saveF {
				g.TacReinforce(sq)
			}
		}
		if sq.job == tacJobRecover {
			full := len(ms)+sq.Pending >= sq.Size
			switch {
			case bd > tacBaseRadius && !hurt:
				// 퇴각이 중간에 끝났으면 마저 걸어 돌아온다
				idle := true
				for _, e := range ms {
					if e.Ord == OMove {
						idle = false
					}
				}
				if idle {
					g.CmdFormationMove(ms, base.CX()+(x-base.CX())/math.Max(1, bd+4)*5, base.CY()+(y-base.CY())/math.Max(1, bd+4)*5, 0)
				}
				if g.Time-sq.jobT > 90 {
					sq.job = tacJobNone
				}
			case full && sq.Pending == 0 && hf > 0.75, g.Time-sq.jobT > 60:
				sq.job = tacJobNone
			}
		}
	}
}

// ---- 편성과 명령 ----

func (a *AI) tacEnemiesNear(g *Game, p *Player, x, y, r float64) (n int, first *Ent) {
	bd := math.Inf(1)
	g.near(x, y, r, func(o *Ent) bool {
		if o.T == EUnit && o.Owner >= 0 && p.Enemy(o.Owner) && o.Alive() && o.In == 0 && o.IsMilitary() {
			n++
			if d := math.Hypot(o.X-x, o.Y-y); d < bd {
				bd, first = d, o
			}
		}
		return false
	})
	return
}

// tacSend: 분대를 (x,y)로 공격 이동시킨다. 이미 그쪽으로 가고 있거나 싸우는 중이면 그대로 둔다.
func (a *AI) tacSend(g *Game, sq *TacSquad, job, pt int, x, y float64, force bool) {
	ms := sq.alive()
	if len(ms) == 0 {
		return
	}
	same := sq.job == job && sq.jobPt == pt && math.Hypot(sq.jobX-x, sq.jobY-y) < 4.5
	sq.job, sq.jobPt = job, pt
	if same && !force {
		cx, cy := sq.center()
		if math.Hypot(cx-x, cy-y) < 2.5 {
			return
		}
		busy := false
		for _, e := range ms {
			if e.Ord != OIdle {
				busy = true
			}
		}
		if busy {
			return
		}
	}
	sq.jobX, sq.jobY, sq.jobT = x, y, g.Time
	g.CmdFormationMove(ms, x, y, 0)
	for _, e := range ms {
		if e.St.Atk > 0 || len(e.St.Attacks) > 0 {
			e.Ord = OAttackMove
		}
	}
}

func (a *AI) tacOrders(g *Game, p *Player, hq *Ent, squads []*TacSquad) {
	t := g.Tac
	team := teamOf(p)
	var free []*TacSquad
	for _, sq := range squads {
		if sq.Retreat || sq.job == tacJobRecover || len(sq.alive()) == 0 {
			continue
		}
		free = append(free, sq)
	}
	if len(free) == 0 {
		return
	}
	dist := func(sq *TacSquad, x, y float64) float64 {
		cx, cy := sq.center()
		return math.Hypot(cx-x, cy-y)
	}
	// 수비조: 본부에 가까운 분대부터
	nThreat, threat := a.tacEnemiesNear(g, p, hq.CX(), hq.CY(), float64(hq.fw())/2+11)
	nd := 0
	if len(free) >= 3 && a.Diff >= 1 {
		nd = max(1, len(free)/4)
	}
	if threat != nil {
		nd = max(nd, min(len(free), 1+nThreat/3))
		if a.Diff == 0 {
			nd = min(nd, (len(free)+1)/2)
		}
	}
	sort.SliceStable(free, func(i, j int) bool { return dist(free[i], hq.CX(), hq.CY()) < dist(free[j], hq.CX(), hq.CY()) })
	cdx, cdy := float64(g.Map.W)/2-hq.CX(), float64(g.Map.H)/2-hq.CY()
	cd := math.Max(1, math.Hypot(cdx, cdy))
	gx, gy := hq.CX()+cdx/cd*(float64(hq.fw())/2+5), hq.CY()+cdy/cd*(float64(hq.fh())/2+5)
	for _, sq := range free[:nd] {
		if threat != nil {
			a.tacSend(g, sq, tacJobDefend, -1, threat.X, threat.Y, false)
		} else {
			a.tacSend(g, sq, tacJobDefend, -1, gx, gy, false)
		}
	}
	att := free[nd:]
	if len(att) == 0 {
		return
	}
	// 목표 거점
	type target struct {
		i        int
		w        float64
		assigned int
	}
	var targets []target
	owned := 0
	for i := range t.Points {
		pt := &t.Points[i]
		mine := pt.Owner >= 0 && teamOf(g.P[pt.Owner]) == team
		w := tacKindWeight[pt.Kind]
		if mine {
			owned++
			ne, _ := a.tacEnemiesNear(g, p, pt.X, pt.Y, tacCaptureRadius+2)
			if pt.CapBy < 0 && ne == 0 {
				continue
			}
			w *= 2.5
		} else if pt.Owner >= 0 {
			w *= 1.2
		}
		targets = append(targets, target{i: i, w: w})
	}
	gs := []int{1, 2, 2, 3}[clampi(a.Diff, 0, 3)]
	if len(att) >= 6 {
		gs++
	}
	// 더 빼앗을 거점이 없으면: 충분히 강할 때 적 본부를 치고, 아니면 가진 거점을 지킨다
	if len(targets) == 0 {
		var ehq *Ent
		bd := math.Inf(1)
		for _, q := range g.P {
			if q.Defeated || !p.Enemy(q.ID) {
				continue
			}
			if e := g.tacHQ(q.ID); e != nil {
				if d := math.Hypot(e.CX()-hq.CX(), e.CY()-hq.CY()); d < bd {
					ehq, bd = e, d
				}
			}
		}
		strong := len(att) >= []int{99, 7, 6, 5}[clampi(a.Diff, 0, 3)]
		if ehq != nil && (strong || a.attacking && len(att) >= 3) {
			a.attacking = true
			// 방어탑부터
			tgt := ehq
			td := math.Inf(1)
			ax, ay := att[0].center()
			for _, e := range g.Kuli {
				if !e.Dead && e.Owner == ehq.Owner && e.T == EBuilding && e.TacRole == tacRoleHQTower {
					if d := math.Hypot(e.CX()-ax, e.CY()-ay); d < td {
						tgt, td = e, d
					}
				}
			}
			for _, sq := range att {
				ms := sq.alive()
				if sq.job == tacJobAssault && sq.jobPt == tgt.ID {
					busy := false
					for _, e := range ms {
						if e.Ord == OAttack {
							busy = true
						}
					}
					if busy {
						continue
					}
				}
				sq.job, sq.jobPt, sq.jobT = tacJobAssault, tgt.ID, g.Time
				for _, e := range ms {
					g.CmdAttack(e, tgt)
				}
			}
			return
		}
		a.attacking = false
		// 적 본부에 가까운 거점부터 나눠 지킨다
		var mine []int
		for i := range t.Points {
			if pt := &t.Points[i]; pt.Owner >= 0 && teamOf(g.P[pt.Owner]) == team {
				mine = append(mine, i)
			}
		}
		if len(mine) == 0 {
			return
		}
		if ehq != nil {
			sort.SliceStable(mine, func(i, j int) bool {
				a, b := &t.Points[mine[i]], &t.Points[mine[j]]
				return math.Hypot(a.X-ehq.CX(), a.Y-ehq.CY()) < math.Hypot(b.X-ehq.CX(), b.Y-ehq.CY())
			})
		}
		for i, sq := range att {
			pt := &t.Points[mine[(i/gs)%len(mine)]]
			a.tacSendPoint(g, sq, tacJobHold, mine[(i/gs)%len(mine)], pt)
		}
		return
	}
	a.attacking = false
	// 비행 분대는 거점을 점령하지 못하므로 지상 분대가 가는 거점을 엄호한다
	var rest, fly []*TacSquad
	for _, sq := range att {
		if u := GD.Units[sq.UID]; u != nil && u.Fly {
			fly = append(fly, sq)
		} else {
			rest = append(rest, sq)
		}
	}
	sort.SliceStable(rest, func(i, j int) bool { return rest[i].ID < rest[j].ID })
	defer func() {
		for _, sq := range fly {
			best, bw := -1, -1.0
			for k := range targets {
				pt := &t.Points[targets[k].i]
				w := targets[k].w / (dist(sq, pt.X, pt.Y) + 14)
				if targets[k].assigned == 0 {
					w *= 0.2
				}
				if w > bw {
					best, bw = k, w
				}
			}
			a.tacSendPoint(g, sq, tacJobCapture, targets[best].i, &t.Points[targets[best].i])
		}
	}()
	for len(rest) > 0 {
		seed := rest[0]
		best, bw := -1, -1.0
		for k := range targets {
			tg := &targets[k]
			pt := &t.Points[tg.i]
			w := tg.w / (dist(seed, pt.X, pt.Y) + 14)
			if tg.assigned > 0 {
				w *= 0.3
			}
			if seed.job == tacJobCapture && seed.jobPt == tg.i {
				w *= 1.35 // 하던 일을 쉽게 바꾸지 않는다
			}
			if w > bw {
				best, bw = k, w
			}
		}
		tg := &targets[best]
		pt := &t.Points[tg.i]
		sort.SliceStable(rest, func(i, j int) bool { return dist(rest[i], pt.X, pt.Y) < dist(rest[j], pt.X, pt.Y) })
		// seed 를 반드시 포함
		grp := []*TacSquad{seed}
		for _, sq := range rest {
			if len(grp) >= gs {
				break
			}
			if sq != seed {
				grp = append(grp, sq)
			}
		}
		for _, sq := range grp {
			a.tacSendPoint(g, sq, tacJobCapture, tg.i, pt)
			tg.assigned++
			for k, o := range rest {
				if o == sq {
					rest = append(rest[:k], rest[k+1:]...)
					break
				}
			}
		}
	}
}

// tacSendPoint: 거점 표식 바로 옆(분대 쪽)으로 보낸다.
func (a *AI) tacSendPoint(g *Game, sq *TacSquad, job, i int, pt *TacPoint) {
	cx, cy := sq.center()
	dx, dy := cx-pt.X, cy-pt.Y
	d := math.Max(1, math.Hypot(dx, dy))
	a.tacSend(g, sq, job, i, pt.X+dx/d*1.8, pt.Y+dy/d*1.8, false)
}
