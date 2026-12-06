package main

import (
	"math"
	"sort"
)

// 전술 전투의 컴퓨터 지휘(진영 계열과 상관없이 같은 규칙). 경제·건설 루틴 대신
// 생산·기술 단계 → 손실 분대 퇴각·보충 → 수비조·공격조 편성 → 거점 선택 순으로 생각한다.
// 난이도: 생각하는 간격, 수입 배율(tacAIIncome), 공격조 크기, 퇴각 판단, 전진기지·방어탑 사용이 다르다.
// 2차: 거점을 지킬 때 엄폐 자리에 서고, 공격조 하나가 옆으로 돌아 들어가고(어려움 이상), 제압이 높은 분대를 미리 물리고,
// 상황에 맞춰 방벽 대열·돌파 쐐기를 고르고, 특수 거점을 값지게 보며, 크게 우세하면 본부를 친다.
// 4차: 본부는 내 편이 지도의 모든 거점(승리·보급·전략·특수)을 가졌을 때만 친다. 치는 중에 거점 하나라도 주인을 잃으면
// (점령 규칙대로 중립이 되거나 상대 편에 넘어가면) 본부 공격을 그만두고 거점을 되찾으러 간다. 따로 버티는 시간은 두지 않는다:
// 점령 자체에 걸리는 시간(중립 16초, 적 거점은 더 느리고 40%에서야 중립이 된다)이 완충 역할을 한다.
// 전개해야 쏘는 포는 적이 가까우면 전개하고, 기술 단계를 올리려고 모으는 자원을 건물이 써 버리지 않는다.

const (
	tacJobNone = iota
	tacJobCapture
	tacJobDefend
	tacJobRecover
	tacJobAssault
	tacJobHold
)

// 본부 공격조의 jobPt: 집결지로 모이는 중 / 본부 앞 수비 병력을 치는 중(본부 자체는 본부 건물 번호).
const (
	tacPtStage = -2
	tacPtGuard = -3
)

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
	a.tacDeploy(g, squads)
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
	var bldSave Cost // 3차: 공성 분대를 모으는데 공성 공방을 지을 돈이 없으면 분대 생산·보충이 그 값을 남긴다
	if unbuilt == 0 {
		for _, w := range []struct {
			k    BKind
			when bool
		}{
			{BBarracks, true},
			{BSiege, p.Age >= tacHeavyTier && st.siege && have[BSiege] == 0}, // 3차: 본부를 칠 때가 되었으면 공성 공방이 먼저다
			{BStable, nSq >= 3 || g.Time > 90},
			{BSiege, p.Age >= tacHeavyTier && (nSq >= 4 || st.siege)},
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
			} else if w.k == BSiege && st.siege {
				bldSave = p.BldCost(w.k)
			}
			break
		}
	}
	// 기술 단계
	// reserve: 분대 생산이 남겨 둘 몫, hold: 전진기지·방어탑이 남겨 둘 몫.
	// (1차에서는 보급만 아껴서, 단계를 올리려고 모으는 동안에도 전진기지·방어탑이 전략 물자와 지휘력을 써 버려 1단계에 머물 수 있었다.)
	var reserve, hold Cost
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
			} else {
				hold = c // 단계를 올릴 때가 되었으면 방어 건물은 그 값을 남기고만 짓는다
				if p.Res[3] >= c.S*0.8 && nSq >= 3 {
					reserve = Cost{F: c.F, G: c.G} // 지휘력이 모였으면 나머지 자원을 아낀다
				}
			}
		}
	}
	reserve.F, reserve.G = reserve.F+bldSave.F, reserve.G+bldSave.G
	st.saveF, st.save = reserve.F, hold
	spare := func(c Cost) bool { // 아끼는 몫을 남기고도 낼 수 있는지
		return p.Res[0] >= c.F+hold.F && p.Res[2] >= c.G+hold.G && p.Res[3] >= c.S+hold.S
	}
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
		// 3차: 공성 분대를 모으는 중이고 공성 분대를 뽑을 수 있으면, 값싼 분대가 자원을 먼저 써 버리지 않게 한다
		// (공상과학 진영의 포대는 비싸서, 살 수 있을 때만 고르면 늘 다른 분대에 밀려 한 번도 뽑지 못했다).
		siegeOpt := false
		if st.siege && nSq >= 4 {
			for _, o := range opts {
				if u := GD.Units[o.UID]; tacSiegeLine(u) {
					siegeOpt = true
				}
			}
		}
		for _, o := range opts {
			u := GD.Units[o.UID]
			c := p.UnitCost(u)
			rs := reserve
			if siegeOpt && tacSiegeLine(u) {
				rs = Cost{} // 3차: 이긴 판을 끝낼 공성 분대가 기술 단계 저축보다 먼저다
			}
			if p.Res[0] < c.F+rs.F || p.Res[2] < c.G+rs.G {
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
			if tacSiegeLine(u) {
				if nSq < 4 {
					continue
				}
				w *= 0.4
				if st.siege {
					w *= 40 // 본부를 치려면 공성 화력이 있어야 한다
				}
			} else if siegeOpt {
				continue // 3차: 공성 분대를 모으는 중이면 공성 분대 값을 모을 때까지 다른 분대를 뽑지 않는다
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
		if ok, _ := g.CanBuildKind(p, BDefAir); ok && spare(p.BldCost(BDefAir)) {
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
			if ok, _ := g.CanBuildKind(p, BTownCenter); ok && far && spare(p.BldCost(BTownCenter)) && !a.tacHasNear(g, p, BTownCenter, pt.X, pt.Y, 30) {
				if a.tacPlace(g, p, BTownCenter, pt.X, pt.Y, 4.5, tacBuildRadiusPt-2.5) {
					break
				}
			}
			if ok, _ := g.CanBuildKind(p, BTower); ok && pt.Kind == tacVictory && p.Res[0] > 500 && spare(p.BldCost(BTower)) && !a.tacHasNear(g, p, BTower, pt.X, pt.Y, 8) {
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
			weak := sq.Size > 1 && len(ms)*2 <= sq.Size || hf < []float64{0, 0.2, 0.3, 0.34}[clampi(a.Diff, 0, 3)] ||
				sq.sup() >= tacAISupRetreat // 와해되기 전에 물린다
			if sq.job == tacJobAssault && a.attacking && st.diag.finish {
				// 3차: 끝내기에서 본부 공격조(집결지에 모이는 분대 포함)는 덜 물러난다(멀리 본부까지 돌아갔다 오는 사이에 공격이 흩어진다)
				weak = sq.Size > 1 && len(ms)*4 <= sq.Size || hf < tacAIFinishRetreatHP
			}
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
			case full && sq.Pending == 0 && hf > 0.75 && sq.sup() < tacSupPinned, g.Time-sq.jobT > 60:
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
	if sq.job != job || sq.jobPt != pt {
		sq.flank = 0
	}
	sq.job, sq.jobPt = job, pt
	a.tacPickForm(g, sq, job, x, y)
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
	g.tacMove(ms, x, y, 0)
	for _, e := range ms {
		if e.St.Atk > 0 || len(e.St.Attacks) > 0 {
			e.Ord = OAttackMove
		}
	}
}

func (a *AI) tacOrders(g *Game, p *Player, hq *Ent, squads []*TacSquad) {
	t := g.Tac
	st := t.ai[p.ID]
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
	// 5차: 정찰·요격·견제 분대를 먼저 정한다(tactical intercept). 남은 분대로 거점을 고른다.
	att = a.tacIntercept(g, p, hq, att, a.attacking && st.diag.finish && st.launchT > 0)
	if len(att) == 0 {
		return
	}
	// 목표 거점
	type target struct {
		i        int
		w        float64
		assigned int
		mine     bool
		foes     int
	}
	var targets []target
	for i := range t.Points {
		pt := &t.Points[i]
		mine := pt.Owner >= 0 && teamOf(g.P[pt.Owner]) == team
		w := tacKindWeight[pt.Kind]
		ne, _ := a.tacEnemiesNear(g, p, pt.X, pt.Y, tacCaptureRadius+2)
		if mine {
			if pt.CapBy < 0 && ne == 0 {
				continue
			}
			w *= 2.5
		} else if pt.Owner >= 0 {
			w *= 1.2
		}
		w *= a.tacRetakeMul(g, p, i) // 5차: 지키던 적이 떠난 거점은 곧바로 되찾는다
		targets = append(targets, target{i: i, w: w, mine: mine, foes: ne})
	}
	gs := []int{1, 2, 2, 3}[clampi(a.Diff, 0, 3)]
	if len(att) >= 6 {
		gs++
	}
	// 가장 가까운 적 본부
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
	// 본부 공격. 4차: 무엇보다 먼저 내 편이 모든 거점을 가져야 한다(tacHoldsAll). 그다음 칠 만한 때: (가) 더 빼앗을 거점이 없고 충분히 강할 때(1차와 같다),
	// (나) 승리 거점에서 밀리지 않으면서 전력이 크게 앞설 때, (다) 치던 중이거나 상대 본부가 반쯤 부서졌고 전력이 앞설 때.
	// 그리고 실제로 끝낼 수 있을 때만 친다: 지금 병력이 본부를 부수는 데 걸릴 시간이 한도 안이고, 점수로 이기는 것보다 빠를 때.
	// (1차에서는 공성 화력 없이 방어탑에 달려들어 본부에 흠집도 내지 못했다.) 칠 만한데 화력이 모자라면 공성 분대를 모은다.
	assault, wantSiege := false, false
	var towers []*Ent
	isSiege := map[int]bool{}
	if ehq != nil && a.Diff >= 1 {
		need := []int{99, 7, 6, 5}[clampi(a.Diff, 0, 3)]
		mine, foe := a.tacPower(g, p.ID), a.tacPower(g, ehq.Owner)
		foeTeam := teamOf(g.P[ehq.Owner])
		myK, _ := g.tacTeamPoints(team)
		foeK, _ := g.tacTeamPoints(foeTeam)
		ahead := myK[tacVictory] >= foeK[tacVictory]
		lead := t.Score[team] - t.Score[foeTeam]
		// 끝내기(3차): 2단계 이상, 초반이 지났고, 전력이 크게 앞서며, 승리 거점이 더 많거나 점수가 크게 앞선다
		if p.Age >= 2 && g.Time >= tacAIFinishMinSec && len(att) >= need-1 && mine >= tacAIFinishRatio*math.Max(foe, 1) &&
			(myK[tacVictory] > foeK[tacVictory] || lead >= tacAIFinishLead) {
			st.finishT = g.Time + tacAIFinishKeepSec
		}
		finish := g.Time < st.finishT && ahead && len(att) >= 3 && mine >= tacAIAssaultKeep*math.Max(foe, 1)
		worth := len(targets) == 0 && (len(att) >= need || a.attacking && len(att) >= 3) ||
			ahead && len(att) >= need-1 && p.Age >= 2 && mine >= tacAIAssaultRatio*math.Max(foe, 1) ||
			ahead && len(att) >= 3 && mine >= tacAIAssaultKeep*foe && (a.attacking || ehq.HP < ehq.St.HP*tacAIAssaultHQLow) ||
			finish
		// 4차: 거점이 하나라도 내 편 것이 아니면(중립이거나 상대 편 것) 본부를 칠 때가 아니다. 거점부터 모두 차지한다.
		// (상대가 점령을 진행하는 중인 것만으로는 바뀌지 않는다. 주인이 바뀌어야 한다.)
		all := g.tacHoldsAll(team)
		worth = worth && all
		if ehq.Owner < len(t.towers) {
			for _, e := range t.towers[ehq.Owner] {
				if !e.Dead {
					towers = append(towers, e)
				}
			}
		}
		// 공성 분대는 퇴각·보충 중인 것까지 센다(곧 돌아온다). 그래야 몇 분대가 물러날 때마다 본부 공격을 그만두지 않는다.
		dps, nSiege := 0.0, 0
		for _, sq := range squads {
			if ms := sq.alive(); len(ms) > 0 && !sq.Hero {
				// 공성 분대인지는 분대 정원으로 가린다(몇이 쓰러졌다고 공성 분대에서 빠지면 본부 공격이 중간에 끊겼다)
				d1 := a.tacHQDPS(g, ms[0], ehq)
				if d1*float64(max(sq.Size, len(ms))) >= tacAISiegeDPS { // 본부를 부수는 것은 공성 분대다(나머지는 방어탑을 맡는다)
					isSiege[sq.ID] = true
					nSiege++
					dps += d1 * float64(len(ms))
				}
			}
		}
		// 다친 분대가 번갈아 물러났다 돌아오므로 실제 화력은 셈한 것의 일부다
		need2 := ehq.HP / math.Max(dps*tacAIAssaultEff, 0.01)
		limit := tacAIAssaultMaxSec
		if finish {
			limit = tacAIFinishMaxSec // 끝내기: 점수가 먼저 닳더라도 친다
		} else if d := g.tacDrain(foeTeam); d > 0 {
			limit = math.Min(limit, t.Score[foeTeam]/d)
		}
		if a.attacking {
			limit *= 1.3 // 치던 중에는 쉽게 그만두지 않는다
		}
		assault = worth && need2 < limit
		if a.attacking && finish && all && nSiege >= tacAIFinishSiegeMin {
			assault = true // 끝내기에서 한 번 친 본부는 공성 분대가 남아 있는 한 계속 친다(거점을 모두 가진 동안)
		}
		st.diag = tacAIDiag{worth: worth, finish: finish, all: all, mine: mine, foe: foe, siege: nSiege, need: need2, limit: limit, lead: lead}
		// 3차: 앞서 가기 시작하면(승리 거점이 더 많거나 점수가 앞서고 전력이 밀리지 않으면) 끝내기에 앞서 공성 분대 몇 개를 미리 갖춘다.
		// (끝낼 때가 되어서야 공성 공방을 짓고 분대를 뽑으면 점수가 먼저 닳았다.)
		goal := 0
		if worth && p.Age >= tacHeavyTier {
			goal = tacAISiegeGoal
		} else if p.Age >= tacHeavyTier && g.Time >= tacAIFinishMinSec-tacAIPrepLeadSec && mine >= tacAIPrepRatio*math.Max(foe, 1) &&
			(myK[tacVictory] > foeK[tacVictory] || lead >= tacAIFinishLead/2) {
			goal = tacAIPrepSiege
		}
		if goal > 0 && nSiege < goal && g.Time >= st.siegeT {
			st.siegeT = g.Time + tacAISiegeKeepSec
		}
		wantSiege = g.Time < st.siegeT && nSiege < max(goal, st.siegeGoal)
		if goal > 0 {
			st.siegeGoal = goal
		} else if g.Time >= st.siegeT {
			st.siegeGoal = 0
		}
	}
	if !assault || !a.attacking {
		st.launchT, st.stageT = 0, g.Time
	}
	a.attacking, st.siege = assault, wantSiege
	if assault {
		if threat == nil && st.diag.finish {
			att = free // 끝내기에서는 본부가 위협받지 않는 한 수비조도 함께 간다
		}
		// 위협받는 내 거점에는 한 조씩 보내고(끝내기에서 이미 들이쳤으면 보내지 않는다), 나머지는 모두 본부로 간다
		for k := range targets {
			tg := &targets[k]
			if !tg.mine || len(att) <= 3 || st.diag.finish && st.launchT > 0 {
				continue
			}
			pt := &t.Points[tg.i]
			sort.SliceStable(att, func(i, j int) bool { return dist(att[i], pt.X, pt.Y) < dist(att[j], pt.X, pt.Y) })
			n := min(gs, len(att)-3)
			for _, sq := range att[:n] {
				a.tacSendPoint(g, sq, tacJobCapture, tg.i, pt)
			}
			att = att[n:]
		}
		// 3차: 먼저 본부 사거리 밖 집결지에 모였다가 함께 들이친다(하나씩 도착해 차례로 쓰러지지 않게).
		// 대부분이 모였으면(오래 기다릴수록 더 적게 모여도) 출발한다. 들이친 분대가 대부분 쓰러지거나 물러나면 다시 모인다.
		{
			dx, dy := hq.CX()-ehq.CX(), hq.CY()-ehq.CY()
			d := math.Max(1, math.Hypot(dx, dy))
			r := float64(ehq.fw())/2 + tacAIStageDist
			sx, sy := ehq.CX()+dx/d*r, ehq.CY()+dy/d*r
			if x, y, ok := g.Map.FreeNear(int(sx), int(sy), false); ok {
				sx, sy = float64(x)+0.5, float64(y)+0.5
			}
			ready, engaged, near, sAll, sReady := 0, 0, 0, 0, 0
			for _, sq := range att {
				cx, cy := sq.center()
				d := math.Hypot(cx-ehq.CX(), cy-ehq.CY())
				if isSiege[sq.ID] {
					sAll++
				}
				if d < r-2 {
					engaged++
				} else if math.Hypot(cx-sx, cy-sy) <= tacAIStageRadius {
					ready++
					if isSiege[sq.ID] {
						sReady++
					}
				}
				if d < r+tacAIStageRadius {
					near++ // 본부 앞이나 집결지에 있는 분대(들이치는 길에 있는 것까지)
				}
			}
			// 다시 모이는 기준은 출발할 때 함께 간 분대 수다(뒤늦게 기지에서 나온 분대 때문에 다시 모이지 않게).
			// 본부 앞과 집결지에 남은 분대가 모두 줄었을 때만 다시 모인다(느린 공성 분대가 아직 걸어가는 중이면 기다린다).
			if st.launchT > 0 && g.Time-st.launchT > tacAIRegroupSec && float64(near) < tacAIRegroupShare*float64(st.launchN) {
				st.launchT, st.stageT = 0, g.Time // 다시 모인다
			}
			n := float64(len(att))
			// 오래 기다릴수록 적게 모여도 출발한다(뒤늦게 기지에서 나오는 분대와 길에서 싸우는 분대를 끝없이 기다리지 않게)
			wait, got := g.Time-st.stageT, float64(ready+engaged)
			// 공성 분대는 함께 모여야 출발한다(하나씩 도착하면 본부·방어탑 사격에 차례로 무너졌다)
			sOK := sAll == 0 || float64(sReady) >= math.Min(float64(sAll), math.Max(tacAIFinishSiegeMin, tacAIStageShare*float64(sAll))) ||
				wait > 2*tacAIStageMaxSec && sReady >= 2
			if st.launchT == 0 && sOK && (got >= tacAIStageShare*n || wait > tacAIStageMaxSec && got >= math.Max(3, 0.4*n) || wait > 2*tacAIStageMaxSec && got >= 2) {
				st.launchT, st.launchN = g.Time, ready+engaged
			}
			if st.launchT == 0 {
				for _, sq := range att {
					a.tacSend(g, sq, tacJobAssault, tacPtStage, sx, sy, false)
				}
				return
			}
		}
		// 3차: 본부를 지키는 적 분대가 있으면 공성 분대가 아닌 분대는 먼저 그들을 친다(공성 무기는 근접전에 약하다)
		_, guard := a.tacEnemiesNear(g, p, ehq.CX(), ehq.CY(), float64(ehq.fw())/2+tacAIStageDist)
		// 공성 분대는 곧장 본부를 치고, 나머지는 본부 체력이 반 넘게 남은 동안 방어탑(많이 부서진 것부터)을 친다.
		tower := ehq
		if ehq.HP >= ehq.St.HP*tacAIAssaultHQLow {
			for _, e := range towers {
				if tower == ehq || e.HP < tower.HP {
					tower = e
				}
			}
		}
		for _, sq := range att {
			tgt := tower
			if isSiege[sq.ID] {
				tgt = ehq
			} else if guard != nil {
				a.tacSend(g, sq, tacJobAssault, tacPtGuard, guard.X, guard.Y, false)
				continue
			}
			ms := sq.alive()
			if sq.job == tacJobAssault && sq.jobPt == tgt.ID {
				busy := false
				for _, e := range ms {
					if e.Ord == OAttack {
						busy = true
					}
				}
				if busy {
					a.tacPickForm(g, sq, tacJobAssault, tgt.CX(), tgt.CY())
					continue
				}
			}
			sq.job, sq.jobPt, sq.jobT, sq.flank = tacJobAssault, tgt.ID, g.Time, 0
			a.tacPickForm(g, sq, tacJobAssault, tgt.CX(), tgt.CY())
			for _, e := range ms {
				g.CmdAttack(e, tgt)
			}
		}
		return
	}
	// 더 빼앗을 거점이 없고 본부를 칠 만큼 강하지 않으면 가진 거점을 지킨다
	if len(targets) == 0 {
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
		// 이미 지키던 거점은 그대로 지킨다(편성을 다시 할 때마다 자리를 바꾸지 않게). 나머지는 덜 찬 거점으로.
		cnt := map[int]int{}
		owned := map[int]bool{}
		for _, i := range mine {
			owned[i] = true
		}
		var todo []*TacSquad
		for _, sq := range att {
			if sq.job == tacJobHold && owned[sq.jobPt] && cnt[sq.jobPt] < gs {
				cnt[sq.jobPt]++
				a.tacSendPoint(g, sq, tacJobHold, sq.jobPt, &t.Points[sq.jobPt])
			} else {
				todo = append(todo, sq)
			}
		}
		sort.SliceStable(todo, func(i, j int) bool { return todo[i].ID < todo[j].ID })
		for _, sq := range todo {
			best := mine[0]
			for _, i := range mine {
				if cnt[i] < cnt[best] && (cnt[best] >= gs || cnt[i] < gs) {
					best = i
				}
				if cnt[best] < gs {
					break
				}
			}
			cnt[best]++
			a.tacSendPoint(g, sq, tacJobHold, best, &t.Points[best])
		}
		return
	}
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
		// 적이 지키는 거점을 둘 이상이 칠 때(어려움 이상) 한 분대는 옆으로 돌아 들어간다: 이미 돌고 있는 분대, 없으면 가장 빠른 분대
		flanker := -1
		if a.Diff >= 2 && len(grp) >= 2 && tg.foes > 0 && !tg.mine {
			fs := 0.0
			for k, sq := range grp {
				if sq.flank != 0 && sq.job == tacJobCapture && sq.jobPt == tg.i {
					flanker = k
					break
				}
				if ms := sq.alive(); k > 0 && len(ms) > 0 && !sq.Hero && ms[0].St.Spd > fs {
					flanker, fs = k, ms[0].St.Spd
				}
			}
		}
		mx, my := grp[0].center()
		if flanker == 0 {
			mx, my = grp[1].center()
		}
		for k, sq := range grp {
			if k == flanker {
				a.tacFlank(g, sq, tg.i, pt, mx, my)
			} else {
				a.tacSendPoint(g, sq, tacJobCapture, tg.i, pt)
			}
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

// tacSiegeLine: 컴퓨터가 본부를 칠 때 일부러 뽑는 공성 유닛(포대·공성 무기).
func tacSiegeLine(u *UnitData) bool {
	r, ok := sfRoleOf(u)
	return ok && r == RArtillery || !ok && u.Cat == "siege"
}

// tacHQDPS: 유닛 하나가 본부에 주는 초당 피해(전개해야 쏘는 포는 전개했을 때 값).
func (a *AI) tacHQDPS(g *Game, e *Ent, hq *Ent) float64 {
	s := e.St
	if v17OtherCannon(e) && (e.V17Other == nil || !e.V17Other.Deployed) {
		s = entStats(g.P[e.Owner], e)
	}
	if s == nil || s.Atk <= 0 && len(s.Attacks) == 0 {
		return 0
	}
	d := calcDamage(s, hq.St) * g.tacHQMul(hq) / math.Max(0.5, s.Reload)
	if tacSiegeLine(e.U) {
		d *= tacSiegeHQMul
	}
	return d
}

// tacHoldsAll: 4차 — 팀이 지도의 모든 거점(승리·보급·전략·특수 거점)을 가졌는가. 컴퓨터는 이때만 상대 본부를 친다.
// 주인만 본다: 상대가 점령을 진행하는 중이어도 아직 주인이 바뀌지 않았으면 가진 것이다.
func (g *Game) tacHoldsAll(team int) bool {
	for i := range g.Tac.Points {
		if pt := &g.Tac.Points[i]; pt.Owner < 0 || teamOf(g.P[pt.Owner]) != team {
			return false
		}
	}
	return true
}

// tacPower: 플레이어의 전력(분대마다 남은 전력 비율의 합, 지휘관은 1).
func (a *AI) tacPower(g *Game, pid int) float64 {
	v := 0.0
	for _, sq := range g.Tac.order {
		if sq.Owner != pid {
			continue
		}
		if sq.Hero {
			v++
		} else {
			v += sq.hpFrac()
		}
	}
	return v
}

// tacDeploy: 전개해야 쏘는 포(전개 능력이 있는 포 유닛)는 적이 가까우면 전개하고, 적이 없거나 퇴각할 때는 접는다.
// (1차의 컴퓨터는 전개 능력을 쓰지 않아서, 이런 포는 한 발도 쏘지 못했다.)
func (a *AI) tacDeploy(g *Game, squads []*TacSquad) {
	for _, sq := range squads {
		for _, e := range sq.members {
			if !e.Alive() || !v17OtherCannon(e) {
				continue
			}
			deployed := e.V17Other != nil && e.V17Other.Deployed
			want := !sq.Retreat && sq.job != tacJobRecover && a.tacFoeNear(g, e, tacAIDeployRange)
			if want == deployed {
				continue
			}
			if ab := abFind(e, "v17_deploy"); ab != nil {
				if ok, _, _ := g.AbilityState(e, ab); ok {
					g.CmdAbility(e, "v17_deploy", e.X, e.Y, nil)
				}
			}
		}
	}
}

// tacFoeNear: e 에서 r 칸 안에 보이는 적(유닛·건물)이 있는가. 접힌 포는 공격력이 없어 findEnemy 로는 찾지 못한다.
func (a *AI) tacFoeNear(g *Game, e *Ent, r float64) bool {
	p := g.P[e.Owner]
	found := false
	g.near(e.X, e.Y, r+2, func(o *Ent) bool {
		if o.Owner >= 0 && p.Enemy(o.Owner) && o.Alive() && o.In == 0 && (o.T == EUnit || o.T == EBuilding) && edgeDist(e, o) <= r && g.VisibleTo(p, o) {
			found = true
			return true
		}
		return false
	})
	return found
}

// tacFoes: (x,y) 둘레의 적 전투 유닛 수와 그 가운데 원거리 유닛 수.
func (a *AI) tacFoes(g *Game, sq *TacSquad, x, y, r float64) (n, ranged int) {
	p := g.P[sq.Owner]
	g.near(x, y, r, func(o *Ent) bool {
		if o.T == EUnit && o.Owner >= 0 && p.Enemy(o.Owner) && o.Alive() && o.In == 0 && o.IsMilitary() && math.Hypot(o.X-x, o.Y-y) <= r {
			n++
			if o.St != nil && o.St.Rng >= tacCoverRange*2 {
				ranged++
			}
		}
		return false
	})
	return
}

// tacPickForm: 맡은 일에 맞는 대열을 고른다(쉬움은 대열을 쓰지 않는다).
//
//	거점·본부를 지킬 때와 본부를 칠 때: 방벽 대열을 쓸 수 있으면 방벽 대열.
//	거점을 빼앗으러 갈 때: 적이 있으면, 적 원거리가 절반 이상이고 방벽 대열을 쓸 수 있으면 방벽 대열, 아니면 돌파 쐐기.
//	방벽 대열은 느리므로 목표에 가까워졌을 때만 친다. 그 밖에는 대열을 풀고 걷는다.
func (a *AI) tacPickForm(g *Game, sq *TacSquad, job int, x, y float64) {
	if a.Diff == 0 || sq.Hero || sq.Retreat || !sq.canForm(tacFormWall) && !sq.canForm(tacFormWedge) {
		return
	}
	cx, cy := sq.center()
	close := math.Hypot(cx-x, cy-y) <= 12
	want := tacFormNone
	switch job {
	case tacJobHold, tacJobDefend, tacJobAssault:
		if close && sq.canForm(tacFormWall) {
			want = tacFormWall
		}
	case tacJobCapture:
		n, ranged := a.tacFoes(g, sq, x, y, 10)
		switch {
		case n == 0:
		case sq.canForm(tacFormWall) && ranged*2 >= n:
			if close {
				want = tacFormWall
			}
		case sq.canForm(tacFormWedge):
			want = tacFormWedge
		}
	}
	if want != sq.Form {
		g.TacSetForm(sq, want)
	}
}

// tacSendPoint: 거점 표식 바로 옆(분대 쪽)으로 보낸다.
// 2차: 거점을 지키는 분대(보통 이상)는 점령 반경 안에서 엄폐가 좋은 자리를 골라 선다(비행 분대는 엄폐를 얻지 못하므로 그대로).
func (a *AI) tacSendPoint(g *Game, sq *TacSquad, job, i int, pt *TacPoint) {
	cx, cy := sq.center()
	if u := GD.Units[sq.UID]; job == tacJobHold && a.Diff >= 1 && u != nil && !u.Fly && !tacHuge(u) {
		// 이미 고른 엄폐 자리는 아직 엄폐가 되는 동안 그대로 둔다(40초마다 다시 고르며 자리를 옮겨 다니지 않게).
		if sq.job == job && sq.jobPt == i && (g.Time-sq.spotT < 40 || g.tacCoverAt(sq.jobX, sq.jobY) > tacCoverNone) {
			a.tacSend(g, sq, job, i, sq.jobX, sq.jobY, false)
			return
		}
		// 적이 올 쪽(지도 가운데 건너편)에 가까운 엄폐 자리. 방향은 분대의 지금 위치가 아니라 거점으로 정해
		// 같은 거점이면 늘 같은 자리를 고른다.
		tx, ty := float64(g.Map.W)-pt.X, float64(g.Map.H)-pt.Y
		x, y, c := g.tacCoverSpot(pt.X, pt.Y, tacAICoverRadius, tx, ty)
		if c > tacCoverNone {
			sq.spotT = g.Time
			a.tacSend(g, sq, job, i, x, y, false)
			return
		}
	}
	dx, dy := cx-pt.X, cy-pt.Y
	d := math.Max(1, math.Hypot(dx, dy))
	a.tacSend(g, sq, job, i, pt.X+dx/d*1.8, pt.Y+dy/d*1.8, false)
}

// tacFlank: 공격조의 한 분대가 거점 옆으로 돌아 뒤에서 들이친다. 주력이 (mx,my)에서 거점으로 간다고 본다.
// 먼저 거점 옆(주력의 진행 방향에서 비켜난 곳)으로 그냥 걸어가고, 닿으면 거점 뒤쪽으로 공격 이동한다.
func (a *AI) tacFlank(g *Game, sq *TacSquad, i int, pt *TacPoint, mx, my float64) {
	ms := sq.alive()
	if len(ms) == 0 {
		return
	}
	dx, dy := pt.X-mx, pt.Y-my
	d := math.Hypot(dx, dy)
	cx, cy := sq.center()
	if sq.job != tacJobCapture || sq.jobPt != i {
		sq.flank = 0
	}
	if d < 1 || sq.flank == 0 && math.Hypot(cx-pt.X, cy-pt.Y) < 12 {
		a.tacSendPoint(g, sq, tacJobCapture, i, pt)
		return
	}
	dx, dy = dx/d, dy/d
	px, py := -dy, dx
	if (cx-pt.X)*px+(cy-pt.Y)*py < 0 {
		px, py = -px, -py
	}
	fx, fy := pt.X+dx*2.5, pt.Y+dy*2.5 // 거점 뒤
	switch sq.flank {
	case 0:
		wx, wy := pt.X-dx*1.5+px*tacAIFlankSide, pt.Y-dy*1.5+py*tacAIFlankSide
		if x, y, ok := g.Map.FreeNear(int(wx), int(wy), false); ok {
			wx, wy = float64(x)+0.5, float64(y)+0.5
		}
		sq.job, sq.jobPt, sq.flank = tacJobCapture, i, 1
		sq.jobX, sq.jobY, sq.jobT = wx, wy, g.Time
		if sq.canForm(tacFormWedge) {
			g.TacSetForm(sq, tacFormWedge)
		}
		g.tacMove(ms, wx, wy, 0)
	case 1:
		if math.Hypot(cx-sq.jobX, cy-sq.jobY) < 3.5 || g.Time-sq.jobT > 25 || g.Time-sq.hurtT < 2 {
			a.tacSend(g, sq, tacJobCapture, i, fx, fy, true)
			sq.flank = 2
		}
	default:
		a.tacSend(g, sq, tacJobCapture, i, fx, fy, false)
		sq.flank = 2
	}
}
