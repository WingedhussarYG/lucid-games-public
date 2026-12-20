package main

import (
	"math"
)

// 기본 채집 속도(초당)
var baseGather = map[NatKind]float64{NTree: 0.39, NGold: 0.38, NStone: 0.36, NBerry: 0.31, NSheep: 0.33, NDeer: 0.41, NBoar: 0.41, NFish: 0.43, NCarcass: 0.33}

const farmRate = 0.33

func (g *Game) Update(dt float64) {
	if g.Over || g.Paused {
		return
	}
	g.Time += dt
	if int(g.Time*2) != int((g.Time-dt)*2) {
		g.refreshTeamUnits() // 외교가 바뀌면 팀 보너스 유닛도 따라 바뀐다
		g.kingsHide()
	}
	g.rebuildGrid()
	g.updatePop()
	g.updateCommandAura()
	for _, e := range g.Ents {
		if e.T == EBuilding {
			e.builders = e.Builders
			e.Builders = 0
		}
	}
	g.specB = g.specB[:0]
	for _, b := range g.Ents {
		if b.T == EBuilding && !b.Dead && b.Built && (b.BK == BCaravanserai || b.BK == BMonastery && b.Owner >= 0 && civVariant(g.P[b.Owner].Civ, BMonastery) == bFortChurch) {
			g.specB = append(g.specB, b)
		}
	}
	n := len(g.Ents)
	for i := 0; i < n; i++ {
		e := g.Ents[i]
		if e.Dead {
			continue
		}
		if e.BurnT > 0 {
			if g.burnTick(e, dt); e.Dead {
				continue
			}
		}
		switch e.T {
		case EUnit:
			g.Map.Who, g.Map.Amphib = e.Owner, e.U.Amphib
			g.updateUnit(e, dt)
			g.Map.Who, g.Map.Amphib = -1, false
		case EBuilding:
			g.updateBuilding(e, dt)
		}
	}
	g.resolveOverlaps(dt)
	g.updateRemains(dt)
	g.updateProjectiles(dt)
	for _, f := range g.FX {
		f.T += dt
	}
	k := 0
	for _, f := range g.FX {
		if f.T < f.Dur {
			g.FX[k] = f
			k++
		}
	}
	g.FX = g.FX[:k]
	// 시체 정리
	k = 0
	for _, e := range g.Ents {
		if e.Dead {
			e.DeadT += dt
			if e.DeadT > 2.0 || e.T == ENature {
				g.addRemains(e)
				delete(g.byID, e.ID)
				g.dirty = true
				continue
			}
		}
		g.Ents[k] = e
		k++
	}
	for i := k; i < len(g.Ents); i++ {
		g.Ents[i] = nil
	}
	g.Ents = g.Ents[:k]
	// 통계 표본(20초마다)
	if len(g.P) > 0 && (len(g.P[0].Hist) == 0 || g.Time-g.P[0].Hist[len(g.P[0].Hist)-1].T >= 20) {
		g.recordHistory()
	}
	// 경제 부가 수입
	for _, p := range g.P {
		if p.Eco.FoodPerTick > 0 {
			mil := g.count(p.ID, func(e *Ent) bool { return e.T == EUnit && e.IsMilitary() })
			p.Res[0] += p.Eco.FoodPerTick * float64(mil) * dt
		}
	}
	g.visT += dt
	if g.visT >= 0.25 {
		vt := g.visT
		g.visT = 0
		g.updateVisibility()
		g.updateHerds()
		if g.Tac != nil {
			g.tacTick(vt)
		}
		g.checkModes()
	}
	g.aiT += dt
	if g.aiT >= 0.5 {
		g.aiT = 0
		for _, p := range g.P {
			if !g.S.Sandbox && p.AI != nil && !p.Defeated {
				p.AI.Think(g, p)
			}
		}
	}
	if g.Script != nil {
		g.Script.Tick(g, dt)
	}
}

// ---- 유닛 ----

func (g *Game) unitSpeed(e *Ent) float64 {
	s := e.St.Spd
	if e.IsVillager() && e.Carry > 0 {
		s *= 1
	}
	if e.HasRelic {
		s *= 0.9
	}
	if e.IsTrader() {
		s *= teamMul58(g.P[e.Owner].teamEco58.TradeSpd)
	}
	if e.IsTrader() && g.P[e.Owner].Eco.TradeSpd > 0 {
		s *= g.P[e.Owner].Eco.TradeSpd
	}
	if isRam(e) && len(e.Inside) > 0 {
		s *= 1 + 0.06*float64(len(e.Inside)) // 안에 탄 보병이 밀어 준다
	}
	if isSiegeTower(e) {
		s += 0.05 * float64(len(e.Inside))
	}
	if e.IsTrader() {
		s *= g.caravanBoost(e)
	}
	if e.FormSpd > 0 && e.Ord == OMove && e.FormSpd < s {
		s = e.FormSpd
	}
	if e.ScenarioSlowUntil > g.Time {
		s *= .35
	}
	if e.tacRet {
		s *= tacRetreatSpeed
	}
	if e.tacSq != nil {
		s *= e.tacSq.speedMul() // 전술 전투: 방패벽은 느리다
	}
	return s * gameSpeedFactor * g.krabiDebuff(e) * g.speed57(e)
}

const gameSpeedFactor = 1.0

func (g *Game) updateUnit(e *Ent, dt float64) {
	if e.HP <= 0 {
		g.kill(e, -1)
		return
	}
	if e.In != 0 {
		g.updateInside(e, dt)
		return
	}
	g.tick57(e, dt)
	if e.St.Regen > 0 && e.HP < e.St.HP {
		e.HP = math.Min(e.St.HP, e.HP+e.St.Regen/60*dt)
	}
	if e.Cool > 0 {
		e.Cool -= dt * g.krabiDebuff(e) * g.attackRate57(e)
		if e.tacSq != nil {
			e.Cool += dt * (1 - e.tacSq.rateMul()) // 전술 전투: 사기가 낮으면 공격 대기 시간이 더디게 준다
		}
	}
	if e.NavalChargeT > 0 {
		e.NavalChargeT -= dt
	}
	if e.FaithT > 0 {
		e.FaithT -= dt * ternF(g.P[e.Owner].Techs[233], 2, 1) * ternF(ancT(g.P[e.Owner], 20), 1.5, 1)
	}
	e.Moving = false
	ox, oy := e.X, e.Y
	defer g.unstick(e, ox, oy, dt)
	switch e.Ord {
	case OIdle:
		g.idleUnit(e, dt)
	case OMove:
		if isTreb(e) && !g.trebStep(e, dt, true) {
			break
		}
		px, py := e.X, e.Y
		if g.moveAlong(e, dt) {
			e.Ord = OIdle
			e.Path = nil
			e.Stuck = 0
			break
		}
		// 목표 가까이에서 이웃에 밀려 더 다가가지 못하면 그 자리에서 멈춘다
		if d := math.Hypot(e.GoalX-e.X, e.GoalY-e.Y); d < 1.6 && (e.Path == nil || e.PathI >= len(e.Path)) {
			if math.Hypot(e.X-px, e.Y-py) < g.unitSpeed(e)*dt*0.3 || d < 0.45 {
				e.Stuck += dt
			}
			if e.Stuck > 0.8 {
				e.Ord, e.Path, e.Stuck = OIdle, nil, 0
			}
		} else {
			e.Stuck = 0
		}
	case OAttackMove:
		if isTreb(e) {
			// 사거리 안에 적이 있으면 설치해서 쏘고, 없으면 해체한 채 나아간다
			if t := g.findEnemy(e, e.St.Rng); t != nil {
				e.Tgt = t.ID
				g.attackStep(e, t, dt, true)
			} else if g.trebStep(e, dt, true) && g.moveAlong(e, dt) {
				e.Ord = OIdle
			}
			break
		}
		if t := g.findEnemy(e, e.St.LOS+1); t != nil {
			e.Tgt = t.ID
			g.attackStep(e, t, dt, true)
		} else if g.moveAlong(e, dt) {
			e.Ord = OIdle
		}
	case OAttackGround:
		g.attackGroundStep58(e, dt)
	case OAttack:
		t := g.E(e.Tgt)
		if !g.canAimAt(e.Owner, t) {
			e.Ord = OIdle
			e.Tgt = 0
			return
		}
		g.attackStep(e, t, dt, false)
	case OGather:
		g.gatherStep(e, dt)
	case OReturn:
		g.returnStep(e, dt)
	case ORepair:
		g.repairSiegeStep58(e, dt)
	case OBuild:
		g.buildStep(e, dt)
	case OTrade:
		g.tradeStep(e, dt)
	case OHeal:
		t := g.E(e.Tgt)
		if t == nil || t.HP >= t.St.HP || t.T != EUnit {
			e.Ord = OIdle
			return
		}
		if edgeDist(e, t) > 4 {
			g.chase(e, t, dt)
			return
		}
		e.Anim = 2
		t.HP = math.Min(t.St.HP, t.HP+dt*1.5*ternF(ancT(g.P[e.Owner], 22), 1.3, 1)*ternF(ancT(g.P[e.Owner], 119), 2, 1)*ternF(e.U.ID == sanghaID && g.P[e.Owner].Techs[royalElephantTech], 1.25, 1))
	case OConvert:
		g.convertStep(e, dt)
	case OGarrison:
		g.garrisonStep(e, dt)
	case OUnload:
		if isSiegeTower(e) {
			g.crossWallStep(e, dt)
		} else {
			g.unloadStep(e, dt)
		}
	case OPickRelic:
		t := g.E(e.Tgt)
		if t == nil || t.NK != NRelic {
			e.Ord = OIdle
			return
		}
		if edgeDist(e, t) > 0.6 {
			g.chase(e, t, dt)
			return
		}
		t.Dead = true
		e.HasRelic = true
		g.deliverRelic(e)
	case ODeliverRelic:
		t := g.E(e.Tgt)
		if t == nil || t.BK != BMonastery || !t.Built {
			g.deliverRelic(e)
			if e.Ord != ODeliverRelic {
				return
			}
			t = g.E(e.Tgt)
			if t == nil {
				return
			}
		}
		if edgeDist(e, t) > 0.6 {
			g.chase(e, t, dt)
			return
		}
		e.HasRelic = false
		t.Garrison = append(t.Garrison, -1)
		e.Ord = OIdle
		if e.Owner == g.Human {
			g.msg("유물을 수도원에 보관했습니다. 금이 꾸준히 들어옵니다.", hexc(0xe8d080))
		}
	}
	// 애니메이션
	if e.Moving {
		e.Anim = 1
	} else if e.Ord == OIdle || e.Ord == OMove {
		e.Anim = 0
	}
	e.AnimT += dt
}

func (g *Game) idleUnit(e *Ent, dt float64) {
	p := g.P[e.Owner]
	if isTreb(e) {
		// 설치·해체 단추로 시작한 작업을 마저 한다. 해체한 트레뷰셋 투석기는 스스로 공격하지 않는다.
		if e.PackDir != 0 {
			g.trebStep(e, dt, e.PackDir < 0)
			return
		}
		if e.Packed {
			return
		}
		if t := g.findEnemy(e, e.St.Rng); t != nil {
			e.Ord = OAttack
			e.Tgt = t.ID
		}
		return
	}
	if e.IsMilitary() && e.St.Atk > 0 {
		r := e.St.LOS
		if e.Hero && e.Owner == g.Human {
			// 영웅은 가까이 온 적만 상대한다(혼자 적진으로 뛰어들지 않게)
			r = math.Max(e.St.Rng, 1) + 3
		}
		if e.Stand {
			// 제자리 지키기: 그 자리에서 닿는 적만
			r = math.Max(e.St.Rng, 0.6) + unitRadius(e) + 0.5
		}
		if t := g.findEnemy(e, r); t != nil {
			e.Ord = OAttack
			e.Tgt = t.ID
			e.AutoTgt = true
		}
		return
	}
	if e.IsMonk() {
		// 주변 부상 아군 치료
		var best *Ent
		g.near(e.X, e.Y, 6, func(o *Ent) bool {
			if o.T == EUnit && o.Owner == e.Owner && o.HP < o.St.HP && o.ID != e.ID && o.U.Cat != "siege" && o.U.Cat != "ship" {
				best = o
				return true
			}
			return false
		})
		if best != nil {
			e.Ord = OHeal
			e.Tgt = best.ID
		}
		return
	}
	if e.IsVillager() && e.Carry > 0 && p.AI == nil {
		// 수동 플레이어 주민은 그대로 둔다
	}
}

func (g *Game) findEnemy(e *Ent, r float64) *Ent {
	p := g.P[e.Owner]
	var best *Ent
	bd := math.Inf(1)
	g.near(e.X, e.Y, r, func(o *Ent) bool {
		if o.Owner < 0 || !p.Enemy(o.Owner) || !o.Alive() || o.IsHerd() || o.In != 0 {
			return false
		}
		if o.T == EBuilding && (isFieldK(o.BK) || wallFam(o.BK) != 0) {
			return false // 밭과 성벽·성문은 스스로 노리지 않는다(명령하거나 길이 막혔을 때만)
		}
		if !g.VisibleTo(p, o) {
			return false
		}
		if e.IsShip() != o.IsShip() && e.St.Rng < 2 && o.T == EUnit {
			return false
		}
		d := edgeDist(e, o)
		// 유닛을 건물보다 먼저
		if o.T == EBuilding {
			d += 4
		}
		if o.IsVillager() {
			d += 0.5
		}
		if d < bd {
			best, bd = o, d
		}
		return false
	})
	return best
}

func isTreb(e *Ent) bool {
	return e.T == EUnit && e.U != nil && (e.U.Int == "counterweight_engine_2" || e.U.Int == "counterweight_engine")
}

// 트레뷰셋 투석기 설치·해체에 걸리는 시간(초)
const trebPackTime = 4.0

// trebStep: 트레뷰셋 투석기를 원하는 형태(packed=이동 형태)로 바꾼다. 이미 그 형태면 true.
func (g *Game) trebStep(e *Ent, dt float64, packed bool) bool {
	if e.Packed == packed {
		e.PackDir, e.PackT = 0, 0
		return true
	}
	dir := int8(1)
	if packed {
		dir = -1
	}
	if e.PackDir != dir {
		e.PackDir, e.PackT = dir, 0
	}
	e.Path = nil
	e.Anim = 0
	e.PackT += dt
	if e.PackT >= trebPackTime {
		e.Packed = packed
		e.PackDir, e.PackT = 0, 0
		return true
	}
	return false
}

// blockingWall: 막힌 유닛 가까이에 있는 적 성벽·성문(없으면 적 건물)
func (g *Game) blockingWall(e *Ent) *Ent {
	p := g.P[e.Owner]
	var best *Ent
	bd := math.Inf(1)
	g.near(e.X, e.Y, 3.5, func(o *Ent) bool {
		if o.T != EBuilding || o.Dead || o.Owner < 0 || !p.Enemy(o.Owner) {
			return false
		}
		d := edgeDist(e, o)
		if wallFam(o.BK) == 0 {
			d += 2
		}
		if d < bd {
			best, bd = o, d
		}
		return false
	})
	return best
}

// moveAlong은 경로를 따라 움직인다. 도착하면 true.
func (g *Game) moveAlong(e *Ent, dt float64) bool {
	if e.Path == nil || e.PathI >= len(e.Path) {
		dx, dy := e.GoalX-e.X, e.GoalY-e.Y
		d := math.Hypot(dx, dy)
		if d < 0.1 {
			return true
		}
		step := g.unitSpeed(e) * dt
		nx, ny := e.GoalX, e.GoalY
		if step < d {
			nx, ny = e.X+dx/d*step, e.Y+dy/d*step
		}
		// 경로 끝에서 목표까지 곧장 갈 때도 지형을 지킨다(배는 땅으로, 땅 유닛은 바다로 못 간다)
		if int(nx) != int(e.X) || int(ny) != int(e.Y) {
			if !g.Map.TerrainOK(int(nx), int(ny), e.IsShip()) {
				return true
			}
			// 성벽·건물로는 들어가지 않는다(이미 막힌 칸에 서 있으면 빠져나오는 것은 허용)
			if !g.Map.Passable(int(nx), int(ny), e.IsShip()) && g.Map.Passable(int(e.X), int(e.Y), e.IsShip()) {
				return true
			}
		}
		e.X, e.Y = nx, ny
		e.Dir = math.Atan2(dy, dx)
		e.Moving = step < d
		return step >= d
	}
	wp := e.Path[e.PathI]
	tx, ty := float64(wp.X)+0.5, float64(wp.Y)+0.5
	if e.PathI == len(e.Path)-1 {
		if g.Map.Passable(int(e.GoalX), int(e.GoalY), e.IsShip()) && int(e.GoalX) == wp.X && int(e.GoalY) == wp.Y {
			tx, ty = e.GoalX, e.GoalY
		}
	}
	if !g.Map.Passable(wp.X, wp.Y, e.IsShip()) {
		// 길이 막혔다(건물이 지어짐 등): 다시 찾는다
		g.pathTo(e, e.GoalX, e.GoalY)
		return false
	}
	dx, dy := tx-e.X, ty-e.Y
	d := math.Hypot(dx, dy)
	step := g.unitSpeed(e) * dt
	// 중간 경유지는 가까이만 가도 다음으로(다른 유닛이 그 칸 가운데에 서 있어도 막히지 않게)
	if e.PathI < len(e.Path)-1 && d < 0.5 && g.Map.Passable(int(e.X), int(e.Y), e.IsShip()) {
		e.PathI++
		return false
	}
	if step >= d {
		e.X, e.Y = tx, ty
		e.PathI++
		if e.PathI >= len(e.Path) {
			e.Path = nil
			return math.Hypot(e.GoalX-e.X, e.GoalY-e.Y) < 0.6 || !g.Map.Passable(int(e.GoalX), int(e.GoalY), e.IsShip())
		}
	} else {
		e.X += dx / d * step
		e.Y += dy / d * step
	}
	e.Dir = math.Atan2(dy, dx)
	e.Moving = true
	return false
}

// unstick: 움직이려 하는데 1.5초 넘게 제자리면 길을 다시 찾고 살짝 비켜 선다.
func (g *Game) unstick(e *Ent, ox, oy, dt float64) {
	if !e.Moving || e.Dead || e.In != 0 {
		e.stuckT = 0
		return
	}
	if math.Hypot(e.X-ox, e.Y-oy) > g.unitSpeed(e)*dt*0.25 {
		e.stuckT = math.Max(0, e.stuckT-dt)
		return
	}
	e.stuckT += dt
	if e.stuckT > 1.5 {
		e.stuckT = 0
		e.Path = nil
		e.RepathT = 0
		e.chaseID = 0
		a := float64(e.ID%8)*math.Pi/4 + g.Time
		g.nudge(e, math.Cos(a)*0.3, math.Sin(a)*0.3)
		if e.Ord == OMove {
			g.pathTo(e, e.GoalX, e.GoalY)
		}
	}
}

// unitRadius: 충돌 반경(칸 단위). 보병·주민은 작고, 기병·코끼리·공성 무기·배는 크다.
func unitRadius(e *Ent) float64 {
	if e.U == nil {
		return 0.2
	}
	switch e.U.Cat {
	case "cavalry", "camel", "horsearcher":
		return 0.36
	case "elephant":
		return 0.7
	case "siege":
		if isTreb(e) {
			return 0.95
		}
		switch e.U.Int {
		case "stone_engine", "heavy_stone_engine", "siege_stone_engine":
			return 0.6 // 모형을 70%로 줄였다
		case "HWACHA", "HHWACHA":
			return 0.45 // 모형을 절반으로 줄였다
		}
		return 0.8
	case "ship":
		// 커진 배 모형에 맞춘 충돌 반경
		switch e.U.Int {
		case "fishing_skiff", "powder_raft":
			return 0.65
		case "merchant_sailer", "troop_ferry":
			return 0.9
		}
		return 1.0
	}
	if e.IsHerd() {
		return 0.22
	}
	switch e.U.Int {
	case "TANK", "BREACH", "ROCKET", "MORTAR":
		return 0.5 // 실제 크기로 키운 자동차
	case "AIRDEF":
		return 0.42
	case "HOVER":
		return 0.9 // 큰 전함만 한 유령 배
	}
	return 0.2
}

// resolveOverlaps: 겹친 유닛을 반경만큼 서로 밀어낸다(움직이는 쪽보다 서 있는 쪽을 더, 큰 유닛이 작은 유닛을 더 민다).
func (g *Game) resolveOverlaps(dt float64) {
	k := math.Min(1, 10*dt)
	m := g.Map
	for _, e := range g.Ents {
		if e.T != EUnit || e.Dead || e.In != 0 {
			continue
		}
		re := unitRadius(e)
		cx, cy := int(e.X), int(e.Y)
		for ty := cy - 1; ty <= cy+1; ty++ {
			for tx := cx - 1; tx <= cx+1; tx++ {
				if !m.In(tx, ty) {
					continue
				}
				for _, id := range g.grid[m.I(tx, ty)] {
					if int(id) <= e.ID {
						continue
					}
					o := g.byID[int(id)]
					if o == nil || o.T != EUnit || o.Dead || o.In != 0 || o.IsShip() != e.IsShip() {
						continue
					}
					ro := unitRadius(o)
					dx, dy := o.X-e.X, o.Y-e.Y
					d := math.Hypot(dx, dy)
					ov := re + ro - d
					if ov <= 0.01 {
						continue
					}
					if d < 1e-4 {
						a := float64((e.ID*7919+o.ID*104729)%628) / 100
						dx, dy, d = math.Cos(a), math.Sin(a), 1
					}
					nx, ny := dx/d, dy/d
					// 밀리는 몫: 무게(반경²)에 반비례, 서 있으면 더 밀린다
					we, wo := 1/(re*re), 1/(ro*ro)
					if !e.Moving {
						we *= 2
					}
					if !o.Moving {
						wo *= 2
					}
					// 일하는 중(채집·건설·공격)인 유닛은 덜 밀린다
					if e.Anim == 2 {
						we *= 0.3
					}
					if o.Anim == 2 {
						wo *= 0.3
					}
					fe, fo := we/(we+wo), wo/(we+wo)
					push := ov * k
					// 움직이는 유닛이 서 있는 유닛에 부딪히면: 서 있는 쪽은 옆으로 비켜서고, 움직이는 쪽은 돌아간다
					if e.Moving != o.Moving {
						mv, st, sgn := e, o, 1.0
						if o.Moving {
							mv, st, sgn = o, e, -1.0
						}
						hx, hy := math.Cos(mv.Dir), math.Sin(mv.Dir)
						px, py := -hy, hx
						// 서 있는 유닛이 진행 방향의 어느 쪽에 있는가
						side := px*(st.X-mv.X) + py*(st.Y-mv.Y)
						if math.Abs(side) < 1e-3 {
							side = float64((st.ID%2)*2 - 1)
						}
						side = math.Copysign(1, side)
						_ = sgn
						g.nudge(st, px*side*push*0.9, py*side*push*0.9)
						g.nudge(mv, -px*side*push*0.6-hx*push*0.2, -py*side*push*0.6-hy*push*0.2)
						continue
					}
					if e.Moving && o.Moving {
						// 마주 오면 서로 오른쪽으로 비켜 지나간다
						hx, hy := math.Cos(e.Dir), math.Sin(e.Dir)
						gx, gy := math.Cos(o.Dir), math.Sin(o.Dir)
						if hx*gx+hy*gy < 0.3 {
							g.nudge(e, hy*push*0.7, -hx*push*0.7)
							g.nudge(o, gy*push*0.7, -gx*push*0.7)
						}
					}
					g.nudge(e, -nx*push*fe, -ny*push*fe)
					g.nudge(o, nx*push*fo, ny*push*fo)
				}
			}
		}
	}
}

// nudge: 막힌 칸으로는 밀지 않는다.
func (g *Game) nudge(e *Ent, dx, dy float64) {
	nx, ny := e.X+dx, e.Y+dy
	if int(nx) != int(e.X) || int(ny) != int(e.Y) {
		g.Map.Who, g.Map.Amphib = e.Owner, e.U.Amphib
		ok := g.Map.Passable(int(nx), int(ny), e.IsShip())
		g.Map.Who, g.Map.Amphib = -1, false
		if !ok {
			return
		}
	}
	e.X, e.Y = nx, ny
}

// separate는 겹친 유닛을 살짝 밀어낸다.
func (g *Game) separate(e *Ent, dt float64) {
	g.near(e.X, e.Y, 0.6, func(o *Ent) bool {
		if o.ID == e.ID || o.T != EUnit {
			return false
		}
		dx, dy := e.X-o.X, e.Y-o.Y
		d := math.Hypot(dx, dy)
		if d < 0.3 && d > 0.001 {
			push := (0.3 - d) * 2 * dt
			nx, ny := e.X+dx/d*push, e.Y+dy/d*push
			if g.Map.Passable(int(nx), int(ny), e.IsShip()) {
				e.X, e.Y = nx, ny
			}
		}
		return false
	})
}

func (g *Game) pathTo(e *Ent, x, y float64) {
	e.GoalX, e.GoalY = x, y
	gx, gy := int(x), int(y)
	who, amph := g.Map.Who, g.Map.Amphib
	g.Map.Who, g.Map.Amphib = e.Owner, e.U.Amphib
	path := g.Map.FindPath(int(e.X), int(e.Y), gx, gy, gx, gy, e.IsShip(), false, 6000)
	g.Map.Who, g.Map.Amphib = who, amph
	e.noPath = !g.Map.LastFound
	e.Path, e.PathI = path, 0
	e.RepathT = 0
}

// pathNear는 개체(건물·자원 등) 옆까지 길을 찾는다.
func (g *Game) pathNear(e *Ent, t *Ent) {
	x0, y0, x1, y1 := bounds(t)
	gx0, gy0, gx1, gy1 := int(x0), int(y0), int(math.Ceil(x1))-1, int(math.Ceil(y1))-1
	if t.T == EUnit {
		gx0, gy0, gx1, gy1 = int(t.X), int(t.Y), int(t.X), int(t.Y)
	}
	adj := t.T != EUnit
	if t.T == ENature && (t.NK == NSheep || t.NK == NDeer || t.NK == NBoar || t.NK == NRelic || t.NK == NCarcass) {
		adj = false
	}
	if t.T == EBuilding && isFieldK(t.BK) {
		adj = false
	}
	who, amph := g.Map.Who, g.Map.Amphib
	g.Map.Who, g.Map.Amphib = e.Owner, e.U.Amphib
	path := g.Map.FindPath(int(e.X), int(e.Y), gx0, gy0, gx1, gy1, e.IsShip(), adj, 6000)
	g.Map.Who, g.Map.Amphib = who, amph
	e.noPath = !g.Map.LastFound
	e.Path, e.PathI = path, 0
	if len(path) > 0 {
		last := path[len(path)-1]
		e.GoalX, e.GoalY = float64(last.X)+0.5, float64(last.Y)+0.5
	} else {
		e.GoalX, e.GoalY = e.X, e.Y
	}
	if !adj {
		e.GoalX, e.GoalY = t.CX(), t.CY()
	}
	e.RepathT = 0
}

// chase는 대상 쪽으로 다가간다(주기적으로 경로 갱신).
func (g *Game) chase(e *Ent, t *Ent, dt float64) {
	e.RepathT -= dt
	if e.chaseID != t.ID || e.RepathT <= 0 {
		e.chaseID = t.ID
		g.pathNear(e, t)
		e.RepathT = 1.0 + float64(e.ID%7)*0.1
		if !g.Map.LastFound {
			e.RepathT += 2 // 닿을 수 없는 곳: 자주 다시 찾지 않는다
		}
		if t.T == EUnit {
			e.RepathT *= 0.6
		}
	}
	if g.moveAlong(e, dt) {
		e.Path = nil
		// 도착했는데 아직 멀면 대상의 가장 가까운 가장자리 쪽으로 직접 다가간다
		x0, y0, x1, y1 := bounds(t)
		px, py := math.Max(x0, math.Min(x1, e.X)), math.Max(y0, math.Min(y1, e.Y))
		dx, dy := px-e.X, py-e.Y
		d := math.Hypot(dx, dy)
		if d > 0.05 {
			step := g.unitSpeed(e) * dt
			nx, ny := e.X+dx/d*math.Min(step, d), e.Y+dy/d*math.Min(step, d)
			same := int(nx) == int(e.X) && int(ny) == int(e.Y)
			if same || g.Map.Passable(int(nx), int(ny), e.IsShip()) {
				e.X, e.Y = nx, ny
				e.Moving = true
				e.Dir = math.Atan2(dy, dx)
			}
		}
	}
}

func (g *Game) face(e *Ent, t *Ent) {
	e.Dir = math.Atan2(t.CY()-e.Y, t.CX()-e.X)
}

// attackStep: 사거리 안이면 공격, 아니면 추격.
func (g *Game) attackStep(e *Ent, t *Ent, dt float64, amove bool) {
	if unitID57(e, 1751, 1753) && e.ShieldMode57 {
		e.Ord, e.Tgt = OIdle, 0
		return
	}
	if e.St.Atk <= 0 && len(e.St.Attacks) == 0 {
		e.Ord = OIdle
		return
	}
	rng := math.Max(e.St.Rng, 0.15)
	if unitID57(e, 755, 757, 886, 887) && t.T == EBuilding {
		rng = 3
	}
	if e.U.Int == "counterweight_engine_2" || e.U.Int == "counterweight_engine" {
		rng = e.St.Rng
	}
	d := edgeDist(e, t)
	if d > rng+0.05 && e.Stand && e.AutoTgt {
		// 제자리 지키기: 스스로 고른 적이 사거리를 벗어나면 쫓지 않고 멈춘다
		e.Ord, e.Tgt, e.Path, e.AutoTgt = OIdle, 0, nil, false
		return
	}
	if d > rng+0.05 {
		// 트레뷰셋 투석기는 해체해야 움직인다
		if isTreb(e) && !g.trebStep(e, dt, true) {
			return
		}
		g.chase(e, t, dt)
		// 길이 막혔으면(성벽 등) 가로막은 적 건물부터 부순다
		if e.noPath && (e.Path == nil || e.PathI >= len(e.Path)) && !e.IsShip() && t.T == EUnit {
			if w := g.blockingWall(e); w != nil {
				e.Tgt = w.ID
				if e.Ord == OAttackMove {
					e.Ord = OAttack
				}
			}
		}
		return
	}
	// 트레뷰셋 투석기는 설치해야 쏜다
	if isTreb(e) && !g.trebStep(e, dt, false) {
		e.Path = nil
		g.face(e, t)
		return
	}
	e.Path = nil
	g.face(e, t)
	e.Anim = 2
	if e.Cool > 0 {
		return
	}
	e.Cool = e.St.Reload * reloadMul60(e)
	e.AnimT = 0
	if g.S.Treaty > g.Time && t.T != ENature {
		return
	}
	if unitID57(e, 755, 757, 886, 887) && t.T == EBuilding {
		g.launch(e.Owner, e.ID, e.St, e.X, e.Y, .5, t, 1, 0)
	} else if (e.St.Rng >= 1.5 || e.U.Cat == "archer" || e.U.Cat == "gunner") && !(unitID57(e, 282, 556) && d <= 1) {
		g.fire(e, t)
	} else {
		if t.T == EBuilding {
			g.snd(sBldHit, t.CX(), t.CY(), e.Owner)
		} else if t.T == EUnit {
			g.snd(profOf(e.U).melee, t.X, t.Y, e.Owner)
		}
		g.dealDamage(e.Owner, e.ID, e.St, t, 1)
		if isSuicide(e.U) {
			g.snd(sExplode, t.CX(), t.CY(), e.Owner)
			// 화약 공병·화약선: 터지며 주변에도 피해
			g.FX = append(g.FX, &FX{X: t.CX(), Y: t.CY(), Dur: 0.8, Kind: 1})
			g.near(e.X, e.Y, math.Max(e.St.Blast, 1), func(o *Ent) bool {
				if o.ID != t.ID && o.T != ENature && g.P[e.Owner].Enemy(o.Owner) {
					g.dealDamage(e.Owner, e.ID, e.St, o, 0.5)
				}
				return false
			})
			g.kill(e, -1)
			return
		}
		if e.St.Trample > 0 || e.St.Blast > 0 {
			sp := math.Max(e.St.Blast, 0.5)
			frac := e.St.Trample
			if frac == 0 {
				frac = 0.5
			}
			g.near(t.CX(), t.CY(), sp, func(o *Ent) bool {
				if o.ID != t.ID && o.T == EUnit && g.P[e.Owner].Enemy(o.Owner) {
					g.dealDamage(e.Owner, e.ID, e.St, o, frac)
				}
				return false
			})
		}
	}
}

func projKind(u *UnitData) int {
	if u != nil {
		switch uniqueModelCode58(u) {
		case "volley_gun_cart", "UORGAN", "volley_gun_cart_v":
			return 2
		case "bolt_tusker", "UELEBALI", "bolt_tusker_v", "A_great_bolt_bow", "A_rapid_bolt_bow":
			return 3
		case "fire_arrow_cart", "heavy_fire_arrow_cart":
			return 5
		}
	}
	switch {
	case u == nil:
		return 0
	case u.Cat == "other":
		if k, ok := reserveProjectile(u); ok {
			return k
		}
		return 0
	case u.Int == "armoured_tortoise_ship" || u.Int == "armoured_tortoise_ship_v":
		return 6 // 거북선: 쇠 포탄
	case u.ID == elephantGunID || u.ID == elephantGunEliteID:
		return 2
	case u.Cat == "gunner" || u.Int == "matchlock_soldier" || u.Int == "expedition_mounted_gunner" || u.Int == "expedition_mounted_gunner_v":
		return 2
	case u.Cat == "siege" && (u.Int == "stone_shot_gun" || u.Int == "great_siege_gun" || u.Int == "volley_gun_cart" || u.Int == "UORGAN"):
		return 2
	case u.Cat == "siege" && (u.Int == "bolt_engine" || u.Int == "heavy_bolt_engine"):
		return 3
	case u.Int == "HWACHA" || u.Int == "HHWACHA" || u.Int == "SINGIJEON" || u.Int == "ESINGIJEON":
		return 5
	case u.Cat == "siege":
		return 1
	case u.Int == "cannon_sailer" || u.Int == "cannon_sailer_v":
		return 2
	}
	return 0
}

func (g *Game) fire(e *Ent, t *Ent) {
	if fireShip52(e.U) && g.P[e.Owner].Techs[909] && e.NavalChargeT <= 0 {
		g.navalBurst52(e, t.CX(), t.CY(), 20, 1)
		e.NavalChargeT = 20
	}
	n := 1 + e.St.ExtraProj
	k := projKind(e.U)
	visible := serviceShot(g.P[e.Owner].Civ, e.U, k)
	g.snd(shootSnd(e.U, visible), e.X, e.Y, e.Owner)
	if k == 6 {
		// 포구 연기: 배 옆에서 목표 쪽으로 잠깐 피어오른다
		a := math.Atan2(t.CY()-e.Y, t.CX()-e.X)
		g.FX = append(g.FX, &FX{X: e.X + math.Cos(a)*0.7, Y: e.Y + math.Sin(a)*0.7, Z: 0.3, Dur: 0.7, Kind: 4})
	}
	for i := 0; i < n; i++ {
		g.launch(e.Owner, e.ID, e.St, e.X, e.Y, 0.5, t, k, e.St.Blast)
		// Preserve flight time, aim and damage. Only presentation changes.
		g.Proj[len(g.Proj)-1].Kind = visible
		if k == 5 && (e.U.Int == "HWACHA" || e.U.Int == "HHWACHA") {
			// 신기전: 차례로 날아가며 넓게 흩어진다
			p := g.Proj[len(g.Proj)-1]
			p.Delay = float64(i) * (1.0 / 30.0)
			p.TX += (g.rng.Float64() - 0.5) * 1.4
			p.TY += (g.rng.Float64() - 0.5) * 1.4
		}
	}
}

func (g *Game) launch(owner, src int, st *Stats, x, y, z float64, t *Ent, kind int, splash float64) {
	st = g.attackSnapshot(g.byID[src], st)
	shot := *st
	shot.Projectile57 = true
	shot.SourceX57, shot.SourceY57 = x, y
	st = &shot
	tx, ty := t.CX(), t.CY()
	miss := g.rng.Float64()*100 > st.Acc
	if g.Tac != nil {
		miss = g.tacMiss(src, miss) // 전술 전투: 사기가 낮으면 더 자주 빗나간다
	}
	var bdps, bdur float64
	if s := g.byID[src]; s != nil && s.T == EUnit {
		bdps, bdur = burnOf(s.U)
	}
	home := false
	if home {
		miss = false // 신기전 궁병: 반드시 맞는다
	} else if miss {
		tx += (g.rng.Float64() - 0.5) * 1.6
		ty += (g.rng.Float64() - 0.5) * 1.6
	} else if t.T == EUnit && t.Moving {
		// 이동 중인 목표는 탄도학이 없으면 약간 빗나감
		if !g.P[owner].Techs[93] && !ancT(g.P[owner], 106) && !home {
			tx -= math.Cos(t.Dir) * 0.3
			ty -= math.Sin(t.Dir) * 0.3
		}
	}
	d := math.Hypot(tx-x, ty-y)
	speed := 7.0
	arc := 0.35
	switch kind {
	case 1:
		speed, arc = 5, 0.6
	case 2:
		speed, arc = 14, 0.05
	case 5:
		speed, arc = 8, 0.22
		if st.RocketCart {
			speed = 3.75
		}
	case 6:
		speed, arc = 9, 0.12
	case projRocket:
		speed, arc = 10, 0.08
	case projLaser:
		speed, arc = 30, 0
	case projNuke:
		speed, arc = 6, 0.25
	case projBlaster:
		speed, arc = 22, 0
	}
	if source := g.byID[src]; source != nil && source.U != nil && straightArcher(source.U) {
		arc = 0
	}
	g.Proj = append(g.Proj, &Projectile{X: x, Y: y, Z: z, SX: x, SY: y, TX: tx, TY: ty, Dur: math.Max(0.1, d/speed), Tgt: t.ID, Owner: owner, St: st, Src: src, Kind: kind, Miss: miss, Splash: splash, Arc: arc * d,
		Home: home, BurnDPS: bdps, BurnDur: bdur})
}

func (g *Game) updateProjectiles(dt float64) {
	k := 0
	for _, p := range g.Proj {
		if p.Delay > 0 {
			p.Delay -= dt
			g.Proj[k] = p
			k++
			continue
		}
		p.T += dt
		if p.Home {
			if t := g.E(p.Tgt); t != nil {
				p.TX, p.TY = t.CX(), t.CY() // 목표를 따라간다
			}
		}
		f := math.Min(1, p.T/p.Dur)
		p.X = p.SX + (p.TX-p.SX)*f
		p.Y = p.SY + (p.TY-p.SY)*f
		p.Z = 0.5*(1-f) + 4*p.Arc*f*(1-f)
		if p.T >= p.Dur {
			if p.Ground58 {
				g.groundImpact58(p)
				continue
			}
			hit := false
			if t := g.E(p.Tgt); t != nil && !p.Miss && (g.S.Campaign == nil || g.canAimAt(p.Owner, t)) {
				if t.T != EUnit || math.Hypot(t.X-p.TX, t.Y-p.TY) < 0.8 {
					switch {
					case p.Kind == projRocket || p.Kind == projNuke:
						g.snd(sExplode, p.TX, p.TY, p.Owner)
					case p.Kind == 1 || p.Kind == 6 || p.Kind == 2 && t.T == EBuilding:
						g.snd(sImpact, p.TX, p.TY, p.Owner)
					case p.Kind == 0 || p.Kind == 3:
						g.snd(ternSnd(t.T == EBuilding, sArrowWood, sArrowHit), p.TX, p.TY, p.Owner)
					}
					g.dealDamage(p.Owner, p.Src, p.St, t, 1)
					if p.BurnDPS > 0 {
						g.ignite(t, p.Owner, p.BurnDPS, p.BurnDur)
					}
					hit = true
				}
			}
			if p.Splash > 0 {
				if !hit && (p.Kind == 1 || p.Kind == 6) {
					g.snd(sImpact, p.TX, p.TY, p.Owner)
				}
				if p.Kind == projNuke {
					// 핵탄: 섬광 + 버섯구름(그림 몇 개로 흉내)
					if !hit {
						g.snd(sExplode, p.TX, p.TY, p.Owner)
					}
					g.FX = append(g.FX, &FX{X: p.TX, Y: p.TY, Dur: 1.8, Kind: 5})
				} else {
					g.FX = append(g.FX, &FX{X: p.TX, Y: p.TY, Dur: ternF(p.Kind == 5, 0.25, 0.6), Kind: 1})
				}
				g.near(p.TX, p.TY, p.Splash, func(o *Ent) bool {
					if o.ID != p.Tgt && o.T != ENature && o.Owner != p.Owner {
						frac := 0.6
						if p.St.RocketCart {
							frac = math.Max(.05, 1-math.Hypot(o.CX()-p.TX, o.CY()-p.TY)/p.Splash)
						}
						g.dealDamage(p.Owner, p.Src, p.St, o, frac)
					}
					return false
				})
			} else if !hit && p.Kind == 2 {
				g.FX = append(g.FX, &FX{X: p.TX, Y: p.TY, Dur: 0.3, Kind: 3})
			} else if p.Kind == projRocket {
				g.FX = append(g.FX, &FX{X: p.TX, Y: p.TY, Dur: 0.45, Kind: 1})
			} else if p.Kind == projLaser || p.Kind == projBlaster {
				g.FX = append(g.FX, &FX{X: p.TX, Y: p.TY, Z: 0.25, Dur: 0.18, Kind: 6, Col: ternRGB(p.Kind == projLaser, hexc(0xff4030), hexc(0x40e0ff))})
			}
			continue
		}
		g.Proj[k] = p
		k++
	}
	for i := k; i < len(g.Proj); i++ {
		g.Proj[i] = nil
	}
	g.Proj = g.Proj[:k]
}

// calcDamage는 공격·방어 분류 공식으로 피해를 계산한다.
func calcDamage(att *Stats, def *Stats) float64 {
	total := 0.0
	for c, a := range att.Attacks {
		if r, ok := def.Armors[c]; ok {
			if att.IgnorePierce && c == 3 {
				r = 0
			}
			if d := a - r; d > 0 {
				total += d
			}
		}
	}
	if total < 1 {
		total = 1
	}
	return total
}

func (g *Game) dealDamage(owner, src int, st *Stats, t *Ent, frac float64) {
	if !t.Alive() {
		return
	}
	if t.T == ENature {
		if t.NK == NPeak || t.NK == NStump {
			return
		}
		// 사냥감
		t.HP -= st.Atk * frac
		if t.HP <= 0 {
			t.Prey = t.NK
			t.NK = NCarcass
		}
		return
	}
	if t.Owner >= 0 && g.P[t.Owner].Eco.Invincible {
		return
	}
	if t.St == nil {
		return
	}
	def := g.defence57(t)
	if !st.DebuffSnapshot {
		st = g.attackSnapshot(g.byID[src], st)
	}
	if st.RocketCart && t.T == EUnit {
		cp := *def
		cp.Armors = map[int]float64{}
		for k, v := range def.Armors {
			cp.Armors[k] = v
		}
		cp.Armors[4] = 0
		def = &cp
	}
	st, def, protection := g.damage57(src, st, def, t)
	dmg := calcDamage(st, def) * frac * g.hgtBonus(src, t) * g.siamProtection(t) * protection
	if g.Tac != nil {
		dmg = g.tacDamage(src, t, dmg, st)
	}
	t.HP -= dmg
	if t.HP <= 0 {
		g.kill(t, owner)
	} else if t.T == EUnit && t.Ord == OIdle && t.IsMilitary() {
		if a := g.E(src); a != nil && a.T == EUnit && (g.S.Campaign == nil || g.P[t.Owner].Enemy(a.Owner)) {
			t.Ord, t.Tgt, t.AutoTgt = OAttack, a.ID, true
		}
	} else if t.T == EUnit && t.IsVillager() && t.Owner >= 0 && g.P[t.Owner].AI != nil {
		g.P[t.Owner].AI.UnderAttack = g.Time
	}
	g.hit57(g.byID[src], t, owner, st.SourceUnit57)
	if t.Owner >= 0 && g.P[t.Owner].AI != nil {
		g.P[t.Owner].AI.notifyAttack(g, t, src)
	}
	if t.Owner == g.Human && g.Time-g.alertT > 20 && g.Time > 5 {
		g.alertT = g.Time
		g.AlertX, g.AlertY = t.CX(), t.CY()
		g.sndAlert(ternSnd(t.T == EUnit && !t.IsVillager(), sHorn, sBell), t.Owner)
		if t.T == EBuilding {
			g.msg("건물이 공격받고 있습니다! (Space: 이동)", hexc(0xff9070))
		} else if t.IsVillager() {
			g.msg("주민이 공격받고 있습니다! (Space: 이동)", hexc(0xff9070))
		} else {
			g.msg("군대가 공격받고 있습니다! (Space: 이동)", hexc(0xff9070))
		}
	}
}

func (g *Game) kill(e *Ent, by int) {
	if e.Dead {
		return
	}
	if g.captureRagnar59(e, by) || g.captureOrRecover56(e) {
		return
	}
	e.Dead = true
	g.commanderFell(e) // 지휘관 전사 벌칙(commander_aura.go)
	if e.U != nil && fireShip52(e.U) && e.Owner >= 0 && g.P[e.Owner].Techs[910] {
		g.navalBurst52(e, e.X, e.Y, 40, 1.5)
	}
	e.HP = 0
	e.Sel = false
	g.dirty = true
	g.containerLost(e)
	if e.In == 0 {
		g.konnikDismount(e)
	}
	if e.In != 0 {
		if b := g.byID[e.In]; b != nil {
			for i, id := range b.Inside {
				if id == e.ID {
					b.Inside = append(b.Inside[:i], b.Inside[i+1:]...)
					break
				}
			}
		}
		e.In = 0
	}
	if e.T == EBuilding {
		if wallFam(e.BK) != 0 || isFieldK(e.BK) {
			g.snd(sBldHit, e.CX(), e.CY(), e.Owner)
		} else {
			g.snd(sCollapse, e.CX(), e.CY(), e.Owner)
		}
	} else if e.T == EUnit && e.U != nil {
		if k := profOf(e.U).death; k != sNone {
			g.snd(k, e.X, e.Y, e.Owner)
		}
	}
	if e.T == EBuilding {
		g.occupy(e, false)
		g.FX = append(g.FX, &FX{X: e.CX(), Y: e.CY(), Dur: 1.5, Kind: 0})
		for _, q := range e.BQueue {
			if q.Unit != 0 || q.Tech != 0 {
				g.P[e.Owner].Refund(q.Cost)
				if q.Tech != 0 {
					delete(g.P[e.Owner].Busy, q.Tech)
				}
			}
		}
		e.BQueue = nil
		// 유물 떨어뜨리기
		for range e.Garrison {
			x, y, _ := g.Map.FreeNear(int(e.CX()), int(e.CY()), false)
			g.AddNature(NRelic, x, y, 0)
		}
		e.Garrison = nil
	}
	if e.T == EUnit {
		if e.HasRelic {
			g.AddNature(NRelic, int(e.X), int(e.Y), 0)
		}
		if e.Owner >= 0 {
			g.P[e.Owner].Lost++
		}
	}
	if e.T == EBuilding && e.Owner >= 0 {
		g.P[e.Owner].BldLost++
	}
	if by >= 0 && e.Owner >= 0 && by != e.Owner {
		var c Cost
		if e.T == EUnit && e.U != nil {
			c = e.U.Cost
		} else if e.T == EBuilding {
			c = e.BK.Data().Cost
			g.P[by].Razed++
		}
		g.P[by].KillValue += c.F + c.W + c.G + c.S
		g.P[by].Kills++
		if g.P[by].Eco.GoldPerKill > 0 && e.T == EUnit && e.IsMilitary() {
			g.P[by].Res[2] += g.P[by].Eco.GoldPerKill
		}
		if g.P[by].Eco.LootPct > 0 && e.T == EBuilding {
			c := e.BK.Data().Cost.Scale(g.P[by].Eco.LootPct)
			g.P[by].Refund(c)
		}
	}
	if e.King && e.Owner >= 0 {
		g.msg(g.P[e.Owner].Name+"의 왕이 쓰러졌습니다!", hexc(0xff8080))
	}
}

// ---- 채집 ----

func dropOK(k BKind, r ResKind) bool { return bdefs[k].Drop[r] }

func (g *Game) nearestDrop(e *Ent, r ResKind) *Ent {
	var best *Ent
	bd := math.Inf(1)
	civ := g.P[e.Owner].Civ
	for _, b := range g.Ents {
		if b.Dead || b.Owner != e.Owner {
			continue
		}
		if b.T == EUnit {
			if e.Fisher() || !isMuleCart(b) || r == RFood || b.In != 0 {
				continue
			}
		} else if b.T != EBuilding || !b.Built {
			continue
		} else if e.Fisher() {
			if b.BK != BDock {
				continue
			}
		} else if !dropOKFor(civ, b.BK, r) || b.BK == BDock {
			continue
		}
		d := math.Hypot(b.CX()-e.X, b.CY()-e.Y)
		if d < bd {
			best, bd = b, d
		}
	}
	return best
}

func (g *Game) nearestRes(x, y float64, kinds []NatKind, maxD float64, exclude int) *Ent {
	var best *Ent
	bd := maxD
	for _, n := range g.Ents {
		if n.T != ENature || n.Dead || n.ID == exclude {
			continue
		}
		ok := false
		for _, k := range kinds {
			if n.NK == k {
				ok = true
			}
		}
		if !ok || (n.Amount <= 0 && n.NK != NSheep && n.NK != NDeer && n.NK != NBoar) {
			continue
		}
		d := math.Hypot(n.X-x, n.Y-y)
		if d < bd && (n.NK == NFish || g.reachableTile(int(n.X), int(n.Y))) {
			best, bd = n, d
		}
	}
	return best
}

// reachableTile: 네 이웃 중 하나라도 빈 땅이면 다가갈 수 있다(숲 안쪽 나무 제외).
func (g *Game) reachableTile(x, y int) bool {
	for _, d := range dirs8[:4] {
		if g.Map.Passable(x+d[0], y+d[1], false) {
			return true
		}
	}
	return false
}

func natKindsFor(k NatKind) []NatKind {
	switch k {
	case NTree:
		return []NatKind{NTree}
	case NGold:
		return []NatKind{NGold}
	case NStone:
		return []NatKind{NStone}
	case NFish:
		return []NatKind{NFish}
	case NBerry:
		return []NatKind{NBerry}
	}
	return []NatKind{NSheep, NCarcass, NDeer, NBerry}
}

// CmdGather: 주민에게 자원(또는 경작지) 채집을 지시한다.
func (g *Game) CmdGather(e *Ent, t *Ent) {
	e.Ord = OGather
	e.Tgt = t.ID
	e.LastRes = t.ID
	e.Path = nil
	if t.T == ENature {
		e.Task = t.ResK
	} else {
		e.Task = RFood
		if isFieldK(t.BK) {
			g.takeField(t, e)
		}
	}
	if e.Carry > 0 && e.CarryK != e.Task {
		e.Carry = 0
	}
}

func (g *Game) gatherStep(e *Ent, dt float64) {
	p := g.P[e.Owner]
	t := g.E(e.Tgt)
	if t != nil && t.T == EBuilding && t.BK == BFishTrap && (t.FoodLeft <= 0 || !t.Built) {
		// 고갈되었거나 수리 중인 어살: 수리 중이면 거든다, 아니면 실은 것을 내리고 쉰다
		if !t.Built {
			g.CmdBuild(e, t)
		} else if e.Carry > 0 {
			e.Ord = OReturn
		} else {
			e.Ord = OIdle
		}
		return
	}
	if t == nil || (t.T == ENature && t.Amount <= 0 && t.NK != NSheep && t.NK != NDeer && t.NK != NBoar) || (t.T == EBuilding && (!isFieldK(t.BK) || t.FoodLeft <= 0 || !t.Built)) {
		// 다음 자원 찾기
		kind := NTree
		if t != nil {
			kind = t.NK
		} else if old := g.byID[e.LastRes]; old != nil {
			kind = old.NK
			if old.T == EBuilding {
				e.Ord = OIdle
				return
			}
		} else {
			e.Ord = OIdle
			return
		}
		nx := g.nearestRes(e.X, e.Y, natKindsFor(kind), 8, e.Tgt)
		if nx == nil && (kind == NCarcass || kind == NSheep) {
			// 고기를 다 먹으면 가까운 자기 양을 잡는다
			if s := g.ownSheepNear(e.Owner, e.X, e.Y, 12); s != nil {
				nx = g.slaughter(s)
			}
		}
		if nx == nil {
			if e.Carry > 0 {
				e.Ord = OReturn
			} else {
				e.Ord = OIdle
			}
			return
		}
		g.CmdGather(e, nx)
		return
	}
	if e.Carry >= ancientCarry52(p, e) {
		e.Ord = OReturn
		e.Path = nil
		return
	}
	reach := 0.55
	if e.Fisher() {
		reach = 1.2
	}
	if t.T == EBuilding {
		// 경작지: 가운데로, 목장: 목동 자리(가축 곁)로 간다
		hx, hy := herderSpot(t, e)
		d := math.Hypot(hx-e.X, hy-e.Y)
		if d > 0.3 {
			// 경작지와 목장 모두 실제 작업 지점까지 이동한다. 건물 중심을 쫓지 않는다.
			if e.Path == nil || math.Hypot(e.GoalX-hx, e.GoalY-hy) > 0.1 {
				g.pathTo(e, hx, hy)
			}
			g.moveAlong(e, dt)
			return
		}
		e.Moving = false
	} else if edgeDist(e, t) > reach {
		g.chase(e, t, dt)
		return
	}
	e.Path = nil
	g.face(e, t)
	e.Anim = 2
	// 사냥감은 먼저 잡는다
	if t.T == ENature && (t.NK == NSheep || t.NK == NDeer || t.NK == NBoar) {
		if e.Cool <= 0 {
			e.Cool = 1.5
			t.HP -= 3
			if t.NK == NBoar {
				e.HP -= 2
			}
			if t.HP <= 0 {
				if t.NK != NSheep {
					t.Amount = map[NatKind]float64{NDeer: 140, NBoar: 340}[t.NK]
				}
				t.Prey = t.NK
				t.NK = NCarcass
			}
		}
		return
	}
	var rate float64
	var rk ResKind
	if t.T == EBuilding {
		rate, rk = farmRate, RFood
		if t.BK == BPasture {
			rate = herderRate
		}
		if t.BK == BFishTrap {
			rate = baseGather[NFish]
			if p.Eco.FishMul > 0 {
				rate *= p.Eco.FishMul
			}
		}
	} else {
		rate, rk = baseGather[t.NK], t.ResK
		if t.NK == NCarcass {
			rate = 0.36
		}
	}
	rate *= p.Eco.Gather[rk] * teamMul58(p.teamEco58.Gather[rk]) * e.St.Work
	if t.T == EBuilding && t.BK == BFishTrap || t.T == ENature && t.NK == NFish {
		rate *= teamMul58(p.Eco.FishMul) * teamMul58(p.teamEco58.FishMul)
	}
	if e.Fisher() && g.siamFishingTeam52(p) {
		rate *= 1.1
	}
	if t.T == ENature {
		switch {
		case t.NK == NCarcass && t.Prey == NSheep && p.Eco.ShepherdMul > 0:
			rate *= p.Eco.ShepherdMul
		case t.NK == NCarcass && t.Prey != NSheep:
			rate *= 1 + p.Eco.HuntBonus
		case t.NK == NFish && p.Eco.FishMul > 0:
			rate *= p.Eco.FishMul
		}
	}
	if p.Eco.Instant {
		rate *= 50
	}
	if g.S.Turbo {
		rate *= 2
	}
	if e.CarryK != rk {
		e.Carry = 0
		e.CarryK = rk
	}
	amt := rate * dt
	g.gatherSnd(e, t)
	if t.T == EBuilding {
		amt = math.Min(amt, t.FoodLeft)
		t.FoodLeft -= amt
		if t.FoodLeft <= 0 {
			if t.BK == BFishTrap {
				g.trapDepleted(t, e)
			} else {
				g.reseedFarm(t)
			}
		}
	} else {
		amt = math.Min(amt, t.Amount)
		t.Amount -= amt / ternF(t.ResK == RGold && ancT(p, 30), 1.25, 1)
		if t.Amount <= 0 && t.NK != NFish {
			t.Dead = true
			if t.Size > 0 {
				i := g.Map.I(int(t.X), int(t.Y))
				if g.Map.Occ[i] == int32(t.ID) {
					g.Map.Occ[i] = 0
				}
			}
			if t.NK == NTree {
				g.Map.T[g.Map.I(int(t.X), int(t.Y))] = TGrass2
			}
			g.dirty = true
		}
	}
	e.Carry += amt
}

// trapDepleted: 어살은 고갈되어도 없어지지 않는다. 자동 수리가 켜져 있고 목재가 있으면 곧바로 고친다.
func (g *Game) trapDepleted(t *Ent, fisher *Ent) {
	t.FoodLeft = 0
	g.dirty = true
	p := g.P[t.Owner]
	if (t.AutoRe || !p.NoTrapRe) && g.RepairTrap(p, t) {
		if fisher != nil {
			g.CmdBuild(fisher, t)
		}
		return
	}
	if p.ID == g.Human {
		g.msg("어살이 고갈되었습니다. 고깃배로 수리(목재 100)하면 다시 쓸 수 있습니다.", hexc(0xe0b060))
	}
}

// RepairTrap: 고갈된 어살을 목재를 들여 다시 짓기 시작한다(고깃배가 마저 짓는다).
func (g *Game) RepairTrap(p *Player, t *Ent) bool {
	if t == nil || t.BK != BFishTrap || !t.Built || t.FoodLeft > 0 || t.Owner != p.ID {
		return false
	}
	if !p.Pay(p.BldCost(BFishTrap)) {
		return false
	}
	t.Built = false
	t.Progress = trapRepairFrom
	g.dirty = true
	return true
}

func (g *Game) reseedFarm(f *Ent) {
	p := g.P[f.Owner]
	cost := ternF(f.BK == BPasture, pastureWood, 60) * ternF(p.Eco.BldCost[f.BK] > 0, p.Eco.BldCost[f.BK], 1)
	if !p.NoFarmRe && p.Res[1] >= cost {
		p.Res[1] -= cost
		f.FoodLeft = fieldFood(p, f.BK)
		f.Age = p.Age
		return
	}
	f.Dead = true
	g.dirty = true
	if p.ID == g.Human {
		nm := ternS(f.BK == BPasture, "목장", "경작지")
		g.msg(ternS(p.NoFarmRe, nm+"이 고갈되었습니다(방앗간의 자동 재건설이 꺼져 있음).", nm+"이 고갈되었습니다(다시 채울 나무 부족)."), hexc(0xe0b060))
	}
}

func (g *Game) returnStep(e *Ent, dt float64) {
	p := g.P[e.Owner]
	d := g.nearestDrop(e, e.CarryK)
	if d == nil {
		e.Ord = OIdle
		return
	}
	if edgeDist(e, d) > 0.7 {
		if e.Tgt != d.ID {
			e.Tgt = d.ID
			e.Path = nil
		}
		g.chase(e, d, dt)
		return
	}
	amt := e.Carry * (1 + p.Eco.DropBonus)
	p.Res[e.CarryK] += amt
	p.Gathered[e.CarryK] += amt
	if e.CarryK == RWood && p.Eco.WoodGold > 0 {
		p.Res[RGold] += amt * p.Eco.WoodGold
	}
	if e.CarryK == RStone && p.Eco.StoneGold > 0 {
		p.Res[RGold] += amt * p.Eco.StoneGold
	}
	if e.CarryK == RFood && p.Eco.FarmGold > 0 {
		p.Res[RGold] += amt * p.Eco.FarmGold
	}
	e.Carry = 0
	if r := g.E(e.LastRes); r != nil {
		g.CmdGather(e, r)
	} else if old := g.byID[e.LastRes]; old != nil && old.T == ENature {
		if nx := g.nearestRes(e.X, e.Y, natKindsFor(old.NK), 10, 0); nx != nil {
			g.CmdGather(e, nx)
		} else {
			e.Ord = OIdle
		}
	} else {
		e.Ord = OIdle
	}
}

// ---- 건설 ----

func (g *Game) buildStep(e *Ent, dt float64) {
	b := g.E(e.Tgt)
	if b == nil || b.T != EBuilding {
		e.Ord = OIdle
		return
	}
	if b.Built {
		if b.HP < b.St.HP {
			// 수리
			if edgeDist(e, b) > 0.6 {
				g.chase(e, b, dt)
				return
			}
			e.Anim = 2
			b.HP = math.Min(b.St.HP, b.HP+dt*b.St.HP/g.P[b.Owner].bdata(b.BK).Time*0.5)
			return
		}
		g.afterBuild(e, b)
		return
	}
	if edgeDist(e, b) > 0.6 {
		g.chase(e, b, dt)
		return
	}
	e.Path = nil
	g.face(e, b)
	e.Anim = 2
	g.sndEvery(e, sHammer, 0.75)
	b.Builders++
	p := g.P[e.Owner]
	n := float64(b.builders)
	if n < 1 {
		n = 1
	}
	rate := (n + 2) / (3 * n) / p.bdata(b.BK).Time
	rate *= 1 + p.Eco.BuildSpeed + p.teamEco58.BuildSpeed
	rate *= buildMul60(p, b.BK)
	if p.Eco.Instant {
		rate *= 100
	}
	if g.S.Turbo {
		rate *= 2
	}
	b.Progress += rate * dt
	b.HP = math.Max(b.HP, b.St.HP*b.Progress)
	if b.Progress >= 1 {
		b.Progress = 1
		b.Built = true
		p.Built++
		if !isFieldK(b.BK) && wallFam(b.BK) == 0 {
			g.sndAlert(sBuilt, b.Owner)
		}
		b.HP = b.St.HP
		b.Age = p.Age
		g.dirty = true
		if b.BK == BFishTrap {
			b.FoodLeft = trapFood
		}
		g.folwarkBonus(b)
		if isGateK(b.BK) {
			g.occupy(b, true) // 다 지은 성문은 아군이 지나간다
		}
		if b.BK == BWonder {
			g.msg(Tf("%s이(가) 대기념물 「%s」을(를) 완성했습니다!", p.Name, p.Civ.Wonder.Name), hexc(0xf0d070))
		}
		g.afterBuild(e, b)
	}
}

// afterBuild: 건물을 다 지은 주민은 알맞은 일을 이어서 한다.
func (g *Game) afterBuild(e *Ent, b *Ent) {
	e.Ord = OIdle
	var kinds []NatKind
	if wallFam(b.BK) != 0 {
		// 성벽은 이어진 다음 토대로
		if n := g.nearestFoundation(e.X, e.Y, e.Owner, 12, 0); n != nil {
			g.CmdBuild(e, n)
		}
		return
	}
	// 근처에 아직 짓지 않은 건물(토대)이 있으면 그리로 가서 마저 짓는다(밭·성벽 제외)
	if e.IsVillager() && !isFieldK(b.BK) {
		if n := g.nearestUnfinished(b.CX(), b.CY(), e.Owner, 10); n != nil {
			g.CmdBuild(e, n)
			return
		}
	}
	switch b.BK {
	case BFarm, BFishTrap, BPasture:
		if g.fieldFree(b, e) {
			g.CmdGather(e, b)
		} else if b.BK == BFishTrap {
			e.Ord = OIdle
		}
		return
	case BLumber:
		kinds = []NatKind{NTree}
	case BMining:
		kinds = []NatKind{NGold, NStone}
	case BMill:
		kinds = []NatKind{NBerry}
	default:
		return
	}
	if r := g.nearestRes(b.CX(), b.CY(), kinds, 8, 0); r != nil {
		g.CmdGather(e, r)
	}
}

// nearestUnfinished: (x,y)에서 r 안의 가장 가까운 내 미완성 건물(밭·성벽·성문 제외)
func (g *Game) nearestUnfinished(x, y float64, owner int, r float64) *Ent {
	var best *Ent
	bd := r
	for _, o := range g.Ents {
		if o.Dead || o.T != EBuilding || o.Built || o.Owner != owner || isFieldK(o.BK) || wallFam(o.BK) != 0 {
			continue
		}
		if d := math.Hypot(o.CX()-x, o.CY()-y); d < bd {
			best, bd = o, d
		}
	}
	return best
}

// ---- 성직자 ----

func (g *Game) convertStep(e *Ent, dt float64) {
	t := g.E(e.Tgt)
	if t == nil || (t.T != EUnit && t.T != EBuilding) || !g.P[e.Owner].Enemy(t.Owner) {
		e.Ord = OIdle
		return
	}
	if t.T == EBuilding && ((!g.P[e.Owner].Techs[316] && !ancT(g.P[e.Owner], 114)) || t.BK == BTownCenter || t.BK == BCastle || t.BK == BWonder || wallFam(t.BK) != 0) {
		e.Ord = OIdle
		return
	}
	if t.IsMonk() && (!g.P[e.Owner].Techs[319] && !ancT(g.P[e.Owner], 114)) {
		e.Ord = OIdle
		return
	}
	rng := 9.0
	if g.P[e.Owner].Techs[230] || ancT(g.P[e.Owner], 18) {
		rng += 3
	}
	if t.T == EBuilding || isRam(t) || isSiegeTower(t) {
		rng = 0.75
	}
	if edgeDist(e, t) > rng {
		g.chase(e, t, dt)
		e.ConvT = 0
		return
	}
	e.Path = nil
	g.face(e, t)
	if e.FaithT > 0 {
		e.Anim = 0
		return
	}
	e.Anim = 2
	e.ConvT += dt * ternF(ancT(g.P[e.Owner], 22), 1.3, 1)
	g.sndEvery(e, sChant, 3.2)
	need := 4 + float64(e.ID%7)
	if t.U != nil && t.U.Cat == "siege" && (!g.P[e.Owner].Techs[316] && !ancT(g.P[e.Owner], 114)) {
		e.Ord = OIdle
		return
	}
	if t.King || t.Hero || t.CheatUnit != "" {
		e.Ord = OIdle
		return
	}
	need *= 1 + t.St.ConvRes
	if g.P[t.Owner].Techs[45] {
		need *= 1.5
	}
	if e.ConvT >= need {
		e.ConvT = 0
		e.FaithT = 30
		if !g.P[e.Owner].Techs[438] && !ancT(g.P[e.Owner], 120) {
			for _, other := range g.Ents {
				if other != e && !other.Dead && other.Owner == e.Owner && other.IsMonk() && other.Ord == OConvert && other.Tgt == t.ID {
					other.FaithT = 30
					other.ConvT = 0
					other.Ord = OIdle
				}
			}
		}
		e.Ord = OIdle
		if g.P[t.Owner].Techs[439] {
			g.kill(t, e.Owner)
			return
		}
		old := t.Owner
		if t.T == EBuilding || g.P[e.Owner].Civ.ancientArms() {
			g.convertOwner(t, e.Owner)
		} else {
			t.Owner = e.Owner
			t.St = g.P[e.Owner].Stats(t.U)
		}
		t.Ord = OIdle
		t.Sel = false
		g.FX = append(g.FX, &FX{X: t.X, Y: t.Y, Z: 1, Dur: 1.5, Kind: 2, Text: "개종!", Col: g.P[e.Owner].Color})
		g.snd(sConvert, t.X, t.Y, e.Owner)
		if old == g.Human {
			g.msg("유닛이 개종당했습니다!", hexc(0xff8080))
		}
	}
}

func (g *Game) deliverRelic(e *Ent) {
	var best *Ent
	bd := math.Inf(1)
	for _, b := range g.Ents {
		if b.T == EBuilding && !b.Dead && b.Built && b.BK == BMonastery && b.Owner == e.Owner {
			if d := math.Hypot(b.CX()-e.X, b.CY()-e.Y); d < bd {
				best, bd = b, d
			}
		}
	}
	if best == nil {
		e.Ord = OIdle
		return
	}
	e.Ord = ODeliverRelic
	e.Tgt = best.ID
	e.Path = nil
}

// ---- 건물 ----

func (g *Game) updateBuilding(b *Ent, dt float64) {
	if b.HP <= 0 {
		g.kill(b, -1)
		return
	}
	if !b.Built {
		return
	}
	p := g.P[b.Owner]
	g.barnTick58(b, dt)
	// 유물 금
	if b.BK == BMonastery && len(b.Garrison) > 0 {
		gold := 0.5 * float64(len(b.Garrison)) * dt * (1 + p.Eco.RelicGold + p.teamEco58.RelicGold)
		p.Res[RGold] += gold
	}
	g.uniqueBuildingTick(b, p, dt)
	// 공격 건물
	if b.St.Atk > 0 && shootsArrows(p, b) {
		if b.Cool > 0 {
			b.Cool -= dt
		} else {
			var tgt *Ent
			bd := math.Inf(1)
			g.near(b.CX(), b.CY(), b.St.Rng+float64(b.fw())/2, func(o *Ent) bool {
				if o.T == EUnit && p.Enemy(o.Owner) && o.Alive() {
					if d := edgeDist(b, o); d <= b.St.Rng && d >= b.St.MinR && d < bd {
						tgt, bd = o, d
					}
				}
				return false
			})
			if tgt != nil && g.S.Treaty <= g.Time {
				b.Cool = b.St.Reload
				n := g.baseArrows(b)
				if b.BK == BBombard {
					// 화포 망루: 대포알 한 발(주둔해도 늘지 않음)
					g.snd(sCannon, b.CX(), b.CY(), b.Owner)
					g.launch(b.Owner, b.ID, b.St, b.CX(), b.CY(), 1.5, tgt, 2, 0)
				} else {
					n += g.garrisonedArrows(b)
					g.snd(sBow, b.CX(), b.CY(), b.Owner)
					for i := 0; i < n; i++ {
						g.launch(b.Owner, b.ID, b.St, b.CX(), b.CY(), 1.2, tgt, 0, 0)
					}
				}
			}
		}
	}
	// 생산·연구
	if len(b.BQueue) == 0 {
		return
	}
	q := &b.BQueue[0]
	var total float64
	if q.Unit != 0 {
		u := GD.Units[q.Unit]
		total = p.TrainTime(u, b.BK)
		if p.Pop >= p.PopCap && q.Prog == 0 && !q.Hero && u.Cat != "herdable" {
			if p.ID == g.Human && int(g.Time*2)%20 == 0 && b.Sel {
				// 인구 부족 안내는 HUD에서 표시
			}
			return
		}
	} else {
		total = techTime(p, q.Tech) / teamMul58(p.teamEco58.ResearchSpd)
		if f := p.Eco.ResearchSpd; f > 0 {
			total /= f
		}
	}
	if g.Tac != nil && q.Unit != 0 {
		total = tacTrainSec(GD.Units[q.Unit], q.Hero)
	}
	if p.Eco.Instant {
		total = 0.05
	}
	if g.S.Turbo {
		total /= 2
	}
	if total < 0.05 {
		total = 0.05
	}
	q.Prog += dt / total
	if q.Prog < 1 {
		return
	}
	item := *q
	b.BQueue = b.BQueue[1:]
	if item.Unit != 0 {
		if id, ok := trainUnit55(p, b, item.Unit, true); ok {
			item.Unit = id
			g.trainDone(b, item)
		} else {
			p.Refund(item.Cost)
		}
	} else {
		if _, ok := g.researchOption55(p, b, item.Tech, item.Line, true); ok {
			g.researchDone(p, item)
		} else {
			delete(p.Busy, item.Tech)
			p.Refund(item.Cost)
		}
	}
}

func (g *Game) trainDone(b *Ent, q QItem) {
	if g.Tac != nil {
		g.tacTrainDone(b, q)
		return
	}
	g.P[b.Owner].Trained++
	u := GD.Units[q.Unit]
	water := u.Cat == "ship"
	x, y, ok := g.Map.FreeNear(int(b.X+float64(b.fw())), int(b.Y+float64(b.fh())), water)
	if !ok {
		x, y = int(b.X)+b.fw(), int(b.Y)+b.fh()
	}
	e := g.SpawnUnit(b.Owner, q.Unit, float64(x)+0.5, float64(y)+0.5)
	if e == nil {
		return
	}
	if b.Owner == g.Human && len(g.Snd) < 160 {
		g.Snd = append(g.Snd, SndEv{K: sVoice, X: e.X, Y: e.Y, Owner: b.Owner, ID: e.ID, Line: 0, Global: true})
	}
	e.Hero = q.Hero
	if e.IsHerd() {
		e.Amount = 100
		if b.BK == BNursery && g.canGarrison(e, b) {
			g.enter(e, b)
			return
		}
	}
	if e.IsTrader() {
		// 교역 유닛: 만든 시장(선착장)이 집. 집결지가 상대 시장(선착장)이면 바로 교역을 시작한다.
		e.THome = b.ID
		if b.Rally {
			for _, t := range g.Ents {
				if !t.Dead && t.T == EBuilding && t.BK == tradeBld(e) && b.RX >= t.X && b.RY >= t.Y && b.RX < t.X+float64(t.fw()) && b.RY < t.Y+float64(t.fh()) {
					if g.CmdTrade(e, t) {
						return
					}
				}
			}
		}
	}
	if b.Rally {
		// 집결지가 자원이면 바로 채집
		if e.IsVillager() || e.Fisher() {
			if r := g.resourceAt(b.RX, b.RY); r != nil {
				g.CmdGather(e, r)
				return
			}
		}
		e.Ord = OMove
		g.pathTo(e, b.RX, b.RY)
	}
	if b.Owner == g.Human && b.BK != BTownCenter {
		g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: 0.6, Kind: 3})
	}
}

func (g *Game) resourceAt(x, y float64) *Ent {
	var best *Ent
	for _, n := range g.Ents {
		if n.Dead || n.T == EUnit {
			continue
		}
		if n.T == ENature && math.Abs(n.X-x) < 0.6 && math.Abs(n.Y-y) < 0.6 {
			best = n
		}
		if n.T == EBuilding && isFieldK(n.BK) && x >= n.X && y >= n.Y && x < n.X+float64(n.Size) && y < n.Y+float64(n.Size) {
			best = n
		}
	}
	return best
}

// ---- 명령(플레이어 공통) ----

func (g *Game) CmdMove(e *Ent, x, y float64) {
	if e.T != EUnit {
		return
	}
	e.FormSpd = 0
	e.Ord = OMove
	e.Tgt = 0
	g.pathTo(e, x, y)
}

func (g *Game) CmdAttackMove(e *Ent, x, y float64) {
	e.Ord = OAttackMove
	g.pathTo(e, x, y)
}

func (g *Game) CmdAttack(e *Ent, t *Ent) {
	if !g.canAimAt(e.Owner, t) {
		return
	}
	e.Ord = OAttack
	e.Tgt = t.ID
	e.AutoTgt = false
	e.Path = nil
}

func (g *Game) CmdBuild(e *Ent, b *Ent) {
	e.Ord = OBuild
	e.Tgt = b.ID
	e.Path = nil
}

// CanPlace: 건물을 놓을 수 있는지 확인한다.
func (g *Game) CanPlace(p *Player, k BKind, x, y int) bool {
	if k == BBombard && p.Civ.ancientArms() {
		return false
	}
	if isGateK(k) {
		return g.CanPlaceGate(p, k, x, y, 0)
	}
	if g.Tac != nil && !g.tacSiteOK(p, k, x, y) {
		return false
	}
	s := bldSize(p.Civ, k)
	water := 0
	landAdj := false
	for ty := y; ty < y+s; ty++ {
		for tx := x; tx < x+s; tx++ {
			if !g.Map.In(tx, ty) {
				return false
			}
			i := g.Map.I(tx, ty)
			if g.Map.Occ[i] != 0 {
				return false
			}
			if p.Explored != nil && !p.Explored[i] {
				return false
			}
			if g.Map.T[i] == TWater {
				water++
			}
		}
	}
	if isFieldK(k) {
		for _, e := range g.Ents {
			if e.T == EBuilding && isFieldK(e.BK) && !e.Dead && int(e.X) < x+s && x < int(e.X)+e.Size && int(e.Y) < y+s && y < int(e.Y)+e.Size {
				return false
			}
		}
	}
	if bdefs[k].Water {
		if water != s*s {
			return false
		}
		if k == BFishTrap {
			return true // 어살은 물가에 붙지 않아도 된다
		}
		for ty := y - 1; ty <= y+s; ty++ {
			for tx := x - 1; tx <= x+s; tx++ {
				if g.Map.In(tx, ty) && g.Map.T[g.Map.I(tx, ty)] != TWater {
					landAdj = true
				}
			}
		}
		return landAdj
	}
	if water > 0 {
		return false
	}
	// 유닛이 서 있으면 안 됨(경작지 제외)
	if !isFarmK(k) {
		blocked := false
		for ty := y; ty < y+s && !blocked; ty++ {
			for tx := x; tx < x+s && !blocked; tx++ {
				for _, id := range g.grid[g.Map.I(tx, ty)] {
					if o := g.byID[int(id)]; o != nil && o.T == EUnit && !o.Dead && o.Owner != p.ID {
						blocked = true
					}
				}
			}
		}
		if blocked {
			return false
		}
	}
	return true
}

func (g *Game) CanBuildKind(p *Player, k BKind) (bool, string) {
	if g.Tac != nil {
		return g.tacCanBuildKind(p, k)
	}
	if p != nil && (p.RagnarChapter59 == 2 || p.RagnarChapter59 == 3) {
		return false, "이 임무에서는 건물을 지을 수 없습니다."
	}
	if p == nil || p.Civ == nil || k < 0 || k >= NumBKinds || !p.Civ.HasBuilding(bdefs[k].DataID) {
		return false, "이 문명은 지을 수 없음"
	}
	if p.Civ.HasTech(96016) && k == BTower && !ancT(p, 16) {
		return false, "망루 필요"
	}
	if p.Civ.HasTech(96011) && (k == BWall || k == BGate) && !ancT(p, 11) {
		return false, "작은 성벽 필요"
	}
	d := bdefs[k]
	hasTC := g.count(p.ID, func(e *Ent) bool { return e.T == EBuilding && e.BK == BTownCenter }) > 0
	// 중심 회당을 모두 잃은 경우의 재건은 추가 회관의 시대 제한과 구분한다.
	if age := buildingAge55(p.Civ, k); p.Age < age && !(k == BTownCenter && !hasTC) {
		return false, p.AgeName(age) + " 필요"
	}
	if k == BBombard && p.Civ.HasBuilding(236) && !p.Techs[64] {
		return false, "대학에서 화포 망루 연구 필요"
	}
	if d.Req >= 0 {
		if g.count(p.ID, func(e *Ent) bool {
			return e.T == EBuilding && e.Built && !e.Dead && (e.BK == d.Req || d.Req == BBarracks && e.BK == BTower && civVariant(p.Civ, BTower) == bDonjon)
		}) == 0 {
			return false, d.Req.Name() + " 필요"
		}
	}
	if k == BTownCenter && p.Age < 2 && g.S.Mode != "sudden" && hasTC {
		return false, "연맹기 필요"
	}
	if k == BTownCenter && g.S.Mode == "sudden" && hasTC {
		return false, "서든 데스: 중심 회당 추가 불가"
	}
	if k == BHouse && p.Eco.NoHouses {
		return false, "집이 필요 없음"
	}
	if k == BFeitoria && p.Pop+feitoriaPop > min(p.PopCap, p.PopMax) {
		return false, "인구 여유 20 필요"
	}
	return true, ""
}

// PlaceOrder: 건설 명령(비용 지불 + 토대 + 주민 배정)
func (g *Game) PlaceOrder(p *Player, k BKind, x, y int, builders []*Ent) *Ent {
	if ok, _ := g.CanBuildKind(p, k); !ok {
		return nil
	}
	if !g.CanPlace(p, k, x, y) {
		return nil
	}
	c := p.BldCost(k)
	if !p.Pay(c) {
		return nil
	}
	b := g.PlaceBuilding(p.ID, k, x, y, false)
	if g.Tac != nil && k == BTownCenter {
		g.tacSetRole(b, tacRoleFwd)
	}
	for _, v := range builders {
		g.CmdBuild(v, b)
	}
	return b
}

// idleFisherNear: 장치 가까이에서 놀고 있는(또는 그 장치를 맡던) 고깃배
func (g *Game) idleFisherNear(t *Ent) *Ent {
	var best *Ent
	bd := 30.0
	for _, e := range g.Ents {
		if e.Dead || e.Owner != t.Owner || !e.Fisher() {
			continue
		}
		if e.Ord != OIdle && e.Tgt != t.ID {
			continue
		}
		if d := math.Hypot(e.X-t.CX(), e.Y-t.CY()); d < bd {
			best, bd = e, d
		}
	}
	return best
}
