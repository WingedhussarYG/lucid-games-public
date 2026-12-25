package main

import (
	"fmt"
	"math"
)

var baseGather = map[NatKind]float64{NTree: 0.39, NGold: 0.38, NStone: 0.36, NBerry: 0.31, NSheep: 0.33, NDeer: 0.41, NBoar: 0.41, NFish: 0.43, NCarcass: 0.33}

const farmRate = 0.33

var sfTickHooks []func(g *Game, dt float64)

func (g *Game) Update(dt float64) {
	if g.Over || g.Paused {
		return
	}
	g.Time += dt
	if int(g.Time*2) != int((g.Time-dt)*2) {
		g.refreshTeamUnits()
		g.kingsHide()
	}
	g.rebuildGrid()
	g.updatePop()
	for _, e := range g.Kuli {
		if e.T == EBuilding {
			e.builders = e.Builders
			e.Builders = 0
		}
	}
	g.specB = g.specB[:0]
	for _, b := range g.Kuli {
		if b.T == EBuilding && !b.Dead && b.Built && (b.BK == BCaravanserai || b.BK == BMonastery && b.Owner >= 0 && civVariant(g.P[b.Owner].Civ, BMonastery) == bFortChurch) {
			g.specB = append(g.specB, b)
		}
	}
	n := len(g.Kuli)
	for i := 0; i < n; i++ {
		e := g.Kuli[i]
		if e.Dead {
			continue
		}
		if e.BurnT > 0 {
			if g.burnTick(e, dt); e.Dead {
				continue
			}
		}
		if e.T == EUnit {
			if g.v21ExpireUnit(e) {
				continue
			}
			if e.In == 0 {
				v21Tick(g, e, dt)
			}
			if e.Dead {
				continue
			}
		}
		if e.StunT > g.Time {
			if e.HP <= 0 {
				g.kill(e, -1)
			}
			continue
		}
		switch e.T {
		case EUnit:
			g.Map.Who, g.Map.Hover, g.Map.crush = e.Owner, e.hoverMove(), g9Massive(e)
			g.updateUnit(e, dt)
			g.Map.Who, g.Map.Hover, g.Map.crush = -1, false, false
		case EBuilding:
			g.updateBuilding(e, dt)
		}
	}
	g.resolveOverlaps(dt)
	g.updateRemains(dt)
	g.updateProjectiles(dt)
	g.updateScorch(dt)
	g.updateSupers(dt)

	g.updateAbilities(dt)
	g.updateBiomat(dt)
	g.updateG6(dt)

	for _, fn := range sfTickHooks {
		fn(g, dt)
	}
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

	k = 0
	for _, e := range g.Kuli {
		if e.Dead {
			e.DeadT += dt
			if e.DeadT > 2.0 || e.T == ENature {
				g.addRemains(e)
				delete(g.byID, e.ID)
				g.dirty = true
				continue
			}
		}
		g.Kuli[k] = e
		k++
	}
	for i := k; i < len(g.Kuli); i++ {
		g.Kuli[i] = nil
	}
	g.Kuli = g.Kuli[:k]

	if len(g.P) > 0 && (len(g.P[0].Hist) == 0 || g.Time-g.P[0].Hist[len(g.P[0].Hist)-1].T >= 20) {
		g.recordHistory()
	}

	for _, p := range g.P {
		if p.Eco.FoodPerTick > 0 {
			mil := g.count(p.ID, func(e *Ent) bool { return e.T == EUnit && e.IsMilitary() })
			p.Res[0] += p.Eco.FoodPerTick * float64(mil) * dt
		}
	}
	g.visT += dt
	if g.visT >= 0.25 {
		g.visT = 0
		g.updateVisibility()
		g.updateHerds()
		if g.Tac != nil {
			g.tacTick(0.25)
		}
		g.checkModes()
	}
	g.aiT += dt
	if g.aiT >= 0.5 {
		g.aiT = 0
		for _, p := range g.P {
			if p.AI != nil && !p.Defeated {
				p.AI.Think(g, p)
			}
		}
	}
	if g.Script != nil {
		g.Script.Tick(g, dt)
	}
}

func (g *Game) unitSpeed(e *Ent) float64 {
	s := e.St.Spd
	if e.tacRet {
		s *= tacRetreatSpeed
	}
	if e.Squad != 0 && g.Tac != nil {
		s *= g.tacSpeedMul(e)
	}
	if e.BuffT > g.Time {
		s *= 1.2
	}
	if e.IsVillager() && e.Carry > 0 {
		s *= 1
	}
	if e.HasRelic {
		s *= 0.9
	}
	if e.IsTrader() && g.P[e.Owner].Eco.TradeSpd > 0 {
		s *= g.P[e.Owner].Eco.TradeSpd
	}
	if isRam(e) && len(e.Inside) > 0 {
		s *= 1 + 0.06*float64(len(e.Inside))
	}
	if e.IsTrader() {
		s *= g.caravanBoost(e)
	}
	if e.FormSpd > 0 && e.Ord == OMove && e.FormSpd < s {
		s = e.FormSpd
	}
	if e.Ab != nil {
		s *= g.abSpeedMul(e)
	}
	return s * gameSpeedFactor
}

const gameSpeedFactor = 1.0

func (g *Game) updateUnit(e *Ent, dt float64) {
	if e.HP <= 0 {
		g.kill(e, -1)
		return
	}
	if g.v21ExpireUnit(e) {
		return
	}
	if e.In != 0 {
		g.updateInside(e, dt)
		return
	}
	if e.U.Fly && sfLandsIdle(e.U) {
		if !e.Moving && e.Anim == 0 {
			e.land = math.Min(1, e.land+dt/1.5)
		} else {
			e.land = math.Max(0, e.land-dt/0.5)
		}
	}
	if e.St.Regen > 0 && e.HP < e.St.HP {
		e.HP = math.Min(e.St.HP, e.HP+e.St.Regen/60*dt)
	}
	if e.Cool > 0 {
		if e.Squad != 0 && g.Tac != nil {
			e.Cool -= dt * g.tacRateMul(e)
		} else {
			e.Cool -= dt
		}
	}
	if e.FaithT > 0 {
		e.FaithT -= dt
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
		g.v21GroundStep(e, dt)
	case OAttack:
		t := g.E(e.Tgt)
		if t == nil || !t.Alive() || (t.T != ENature && !g.P[e.Owner].Enemy(t.Owner) && !g.P[e.Owner].Human) {
			e.Ord = OIdle
			e.Tgt = 0
			return
		}
		g.attackStep(e, t, dt, false)
	case OGather:
		g.gatherStep(e, dt)
	case OReturn:
		g.returnStep(e, dt)
	case OBuild:
		g.buildStep(e, dt)
	case OTrade:
		g.tradeStep(e, dt)
	case OHeal:
		t := g.E(e.Tgt)
		if t == nil || t.St == nil || t.HP >= t.St.HP || t.T != EUnit || !v20RypHealAllowed(e, t) {
			e.Ord = OIdle
			return
		}
		reach := 4.0
		if e.IsMedic() {
			reach = 1.2
		}
		if edgeDist(e, t) > reach {
			g.chase(e, t, dt)
			return
		}
		e.Anim = 2
		rate := 1.5
		if e.IsMedic() {
			rate = e.U.Heal * e.St.Work
		}
		t.HP = math.Min(t.St.HP, t.HP+dt*rate)
	case OConvert:
		g.convertStep(e, dt)
	case OGarrison:
		g.garrisonStep(e, dt)
	case OUnload:
		g.unloadStep(e, dt)
	case OPickRelic:
		t := g.E(e.Tgt)
		if t == nil || t.NK != NRelic {
			e.Ord = OIdle
			return
		}
		if e.HasRelic {
			g.deliverRelic(e)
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
		if t == nil || !g.g8IsRelicStore(t) || !t.Built {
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

	if e.Moving {
		e.Anim = 1
	} else if e.Ord == OIdle || e.Ord == OMove {
		e.Anim = 0
		if publicSummonIdle(e.U) {
			e.Anim = 1
		}
	}
	e.AnimT += dt
}

func (g *Game) idleUnit(e *Ent, dt float64) {
	p := g.P[e.Owner]
	if isTreb(e) {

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

			r = math.Max(e.St.Rng, 1) + 3
		}
		if e.Stand {

			r = math.Max(e.St.Rng, 0.6) + unitRadius(e) + 0.5
		}
		if t := g.findEnemy(e, r); t != nil {
			e.Ord = OAttack
			e.Tgt = t.ID
			e.AutoTgt = true
		}
		return
	}
	if e.IsMedic() {

		var best *Ent
		bd := math.Inf(1)
		g.near(e.X, e.Y, 7, func(o *Ent) bool {
			if o.T == EUnit && g.Allied(o.Owner, e.Owner) && o.HP < o.St.HP && o.ID != e.ID && !o.Flies() && o.In == 0 && v20RypHealAllowed(e, o) {
				if d := math.Hypot(o.X-e.X, o.Y-e.Y); d < bd {
					best, bd = o, d
				}
			}
			return false
		})
		if best != nil {
			e.Ord = OHeal
			e.Tgt = best.ID
		}
		return
	}
	if e.IsMonk() {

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
			return false
		}
		if !g.VisibleTo(p, o) || zraV17Deceived(g, p, o) {
			return false
		}
		if e.IsShip() != o.IsShip() && e.St.Rng < 2 && o.T == EUnit {
			return false
		}
		if !canHit(e, o) {
			return false
		}
		d := edgeDist(e, o)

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
	return e.T == EUnit && e.U != nil && (e.U.Int == "h_counterweight_engine_2" || e.U.Int == "h_counterweight_engine")
}

const trebPackTime = 4.0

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

func (g *Game) moveAlong(e *Ent, dt float64) bool {
	if handled, done := v20RypMove(g, e, dt); handled {
		return done
	}
	if e.St.Spd <= 0 {
		e.Moving = false
		return false
	}
	if e.Ab != nil && e.Ab.Bur != burUp && g.g9Rooted(e) {
		return false
	}
	if e.Flies() {
		e.Path = nil
		return g.airStep(e, dt)
	}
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

		if int(nx) != int(e.X) || int(ny) != int(e.Y) {
			if !g.Map.TerrainOK(int(nx), int(ny), e.IsShip()) {
				return true
			}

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

		g.pathTo(e, e.GoalX, e.GoalY)
		return false
	}
	dx, dy := tx-e.X, ty-e.Y
	d := math.Hypot(dx, dy)
	step := g.unitSpeed(e) * dt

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

func (g *Game) unstick(e *Ent, ox, oy, dt float64) {
	if !e.Moving || e.Dead || e.In != 0 || e.St.Spd <= 0 {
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

func unitRadius(e *Ent) float64 {
	if e.U == nil {
		return 0.2
	}
	if r, ok := g9UnitRadius(e); ok {
		return r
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
		case "h_stone_engine", "h_heavy_stone_engine", "h_siege_stone_engine":
			return 0.6
		case "HWACHA", "HHWACHA":
			return 0.45
		}
		return 0.8
	case "ship":

		switch e.U.Int {
		case "h_fishing_skiff", "h_powder_raft":
			return 0.65
		case "h_merchant_sailer", "h_troop_ferry":
			return 0.9
		}
		return 1.0
	}
	if e.IsHerd() {
		return 0.22
	}
	return 0.2
}

func (g *Game) resolveOverlaps(dt float64) {
	k := math.Min(1, 10*dt)
	m := g.Map
	for _, e := range g.Kuli {
		if e.T != EUnit || e.Dead || e.In != 0 {
			continue
		}
		re := unitRadius(e)
		cx, cy := int(e.X), int(e.Y)

		reach := max(1, int(math.Ceil(2*re)))
		for ty := cy - reach; ty <= cy+reach; ty++ {
			for tx := cx - reach; tx <= cx+reach; tx++ {
				if !m.In(tx, ty) {
					continue
				}
				for _, id := range g.grid[m.I(tx, ty)] {
					if int(id) == e.ID {
						continue
					}
					o := g.byID[int(id)]
					if o == nil || o.T != EUnit || o.Dead || o.In != 0 || layerOf(o) != layerOf(e) {
						continue
					}
					ro := unitRadius(o)
					if ro > re || ro == re && int(id) < e.ID {
						continue
					}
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

					we, wo := 1/(re*re), 1/(ro*ro)
					if !e.Moving {
						we *= 2
					}
					if !o.Moving {
						wo *= 2
					}

					if e.Anim == 2 {
						we *= 0.3
					}
					if o.Anim == 2 {
						wo *= 0.3
					}
					fe, fo := we/(we+wo), wo/(we+wo)
					push := ov * k

					if e.Moving != o.Moving {
						mv, st, sgn := e, o, 1.0
						if o.Moving {
							mv, st, sgn = o, e, -1.0
						}
						hx, hy := math.Cos(mv.Dir), math.Sin(mv.Dir)
						px, py := -hy, hx

						side := px*(st.X-mv.X) + py*(st.Y-mv.Y)
						if math.Abs(side) < 1e-3 {
							side = float64((st.ID%2)*2 - 1)
						}
						side = math.Copysign(1, side)
						_ = sgn
						if !g.nudge(st, px*side*push*0.9, py*side*push*0.9) {

							g.nudge(mv, -px*side*push*0.6, -py*side*push*0.6)
							continue
						}
						g.nudge(mv, -px*side*push*0.6-hx*push*0.2, -py*side*push*0.6-hy*push*0.2)
						continue
					}
					if e.Moving && o.Moving {

						hx, hy := math.Cos(e.Dir), math.Sin(e.Dir)
						gx, gy := math.Cos(o.Dir), math.Sin(o.Dir)
						if hx*gx+hy*gy < 0.3 {
							okE := g.nudge(e, hy*push*0.7, -hx*push*0.7)
							okO := g.nudge(o, gy*push*0.7, -gx*push*0.7)
							if !okE && !okO {
								continue
							}
						}
					}
					g.nudge(e, -nx*push*fe, -ny*push*fe)
					g.nudge(o, nx*push*fo, ny*push*fo)
				}
			}
		}
	}
}

func (g *Game) nudge(e *Ent, dx, dy float64) bool {
	nx, ny := e.X+dx, e.Y+dy
	if e.Flies() {
		if g.Map.In(int(nx), int(ny)) {
			e.X, e.Y = nx, ny
			return true
		}
		return false
	}
	if int(nx) != int(e.X) || int(ny) != int(e.Y) {
		g.Map.Who, g.Map.Hover = e.Owner, e.hoverMove()
		ok := g.Map.Passable(int(nx), int(ny), e.IsShip())
		g.Map.Who, g.Map.Hover = -1, false
		if !ok {
			return false
		}
	}
	e.X, e.Y = nx, ny
	return true
}

func (g *Game) pathTo(e *Ent, x, y float64) {
	e.GoalX, e.GoalY = x, y
	if e.Flies() {
		e.Path, e.PathI, e.noPath, e.RepathT = nil, 0, false, 0
		return
	}
	gx, gy := int(x), int(y)
	who, hov, cr := g.Map.Who, g.Map.Hover, g.Map.crush
	g.Map.Who, g.Map.Hover, g.Map.crush = e.Owner, e.hoverMove(), g9Massive(e)
	path := g.Map.FindPath(int(e.X), int(e.Y), gx, gy, gx, gy, e.IsShip(), false, 6000)
	g.Map.Who, g.Map.Hover, g.Map.crush = who, hov, cr
	e.noPath = !g.Map.LastFound
	e.Path, e.PathI = path, 0
	e.RepathT = 0
}

func (g *Game) pathNear(e *Ent, t *Ent) {
	x0, y0, x1, y1 := bounds(t)
	if e.Flies() {

		e.GoalX, e.GoalY = math.Max(x0, math.Min(x1, e.X)), math.Max(y0, math.Min(y1, e.Y))
		e.Path, e.PathI, e.noPath, e.RepathT = nil, 0, false, 0
		g.Map.LastFound = true
		return
	}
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
	who, hov, cr := g.Map.Who, g.Map.Hover, g.Map.crush
	g.Map.Who, g.Map.Hover, g.Map.crush = e.Owner, e.hoverMove(), g9Massive(e)
	path := g.Map.FindPath(int(e.X), int(e.Y), gx0, gy0, gx1, gy1, e.IsShip(), adj, 6000)
	g.Map.Who, g.Map.Hover, g.Map.crush = who, hov, cr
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

func (g *Game) chase(e *Ent, t *Ent, dt float64) {
	e.RepathT -= dt
	if e.chaseID != t.ID || e.RepathT <= 0 {
		e.chaseID = t.ID
		g.pathNear(e, t)
		e.RepathT = 1.0 + float64(e.ID%7)*0.1
		if !g.Map.LastFound {
			e.RepathT += 2
		}
		if t.T == EUnit {
			e.RepathT *= 0.6
		}
	}
	if g.moveAlong(e, dt) {
		e.Path = nil

		x0, y0, x1, y1 := bounds(t)
		px, py := math.Max(x0, math.Min(x1, e.X)), math.Max(y0, math.Min(y1, e.Y))
		dx, dy := px-e.X, py-e.Y
		d := math.Hypot(dx, dy)
		if d > 0.05 {
			step := g.unitSpeed(e) * dt
			nx, ny := e.X+dx/d*math.Min(step, d), e.Y+dy/d*math.Min(step, d)
			same := int(nx) == int(e.X) && int(ny) == int(e.Y)
			if same || e.Flies() || g.Map.Passable(int(nx), int(ny), e.IsShip()) {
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

func (g *Game) attackStep(e *Ent, t *Ent, dt float64, amove bool) {
	if e.St.Atk <= 0 && len(e.St.Attacks) == 0 {
		e.Ord = OIdle
		return
	}
	if !canHit(e, t) {

		e.Ord, e.Tgt = OIdle, 0
		return
	}
	rng := math.Max(e.St.Rng, 0.15)
	if e.U.Int == "h_counterweight_engine_2" || e.U.Int == "h_counterweight_engine" {
		rng = e.St.Rng
	}
	d := edgeDist(e, t)
	if d > rng+0.05 && e.Stand && e.AutoTgt {

		e.Ord, e.Tgt, e.Path, e.AutoTgt = OIdle, 0, nil, false
		return
	}
	if d > rng+0.05 {

		if isTreb(e) && !g.trebStep(e, dt, true) {
			return
		}
		g.chase(e, t, dt)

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
	e.Cool = e.St.Reload
	e.AnimT = 0
	if g.S.Treaty > g.Time && t.T != ENature {
		return
	}
	if e.St.Rng >= 1.5 || e.U.Cat == "archer" || e.U.Cat == "gunner" {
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
	switch {
	case u == nil:
		return 0
	case u.Proj > 0:
		return u.Proj
	case u.Int == "PROTOTANK" || u.Int == "RECONCAR" || u.Int == "HEAVYTANK":
		return 2
	case u.Cat == "gunner" || u.Int == "h_matchlock_soldier" || u.Int == "h_expedition_mounted_gunner" || u.Int == "h_expedition_mounted_gunner_v":
		return 2
	case u.Cat == "siege" && (u.Int == "h_stone_shot_gun" || u.Int == "h_great_siege_gun" || u.Int == "h_volley_gun_cart" || u.Int == "Uh_volley_gun_cart"):
		return 2
	case u.Cat == "siege" && (u.Int == "h_bolt_engine" || u.Int == "h_heavy_bolt_engine"):
		return 3
	case u.Int == "HWACHA" || u.Int == "HHWACHA" || u.Int == "SINGIJEON" || u.Int == "ESINGIJEON":
		return 5
	case u.Cat == "siege":
		return 1
	case u.Int == "h_cannon_sailer" || u.Int == "h_cannon_sailer_v":
		return 2
	}
	return 0
}

func (g *Game) fire(e *Ent, t *Ent) {
	if g.v20BDACFire(e, t) || v20RypFire(g, e, t) {
		return
	}
	if v19SonicFire(g, e, t) {
		return
	}
	if ith17Fire(g, e, t) {
		return
	}
	n := 1 + e.St.ExtraProj
	k := projKind(e.U)
	if v17OtherKey(e) == "cap_kindjal" && (e.V17Other == nil || !e.V17Other.Deployed) {
		k = 12
	}
	if v18GofegakLanded(e) {
		k = 7
	}
	g.snd(shootSnd(e.U, k), e.X, e.Y, e.Owner)
	if k == g8LashKind {
		g.g8LashFire(e, t)
		return
	}
	z := 0.5
	if e.Flies() {
		z = e.U.Alt
	} else if e.U.SFH > 1 {
		z = 0.35 * e.U.SFH * sfH
	}
	su := sfUnitByID[e.U.ID]
	for i := 0; i < n; i++ {
		if su != nil && su.Volley > 1 {

			f := 0.0
			if n > 1 {
				f = float64(i)/float64(n-1)*2 - 1
			}
			along := (su.VolleyAt + f*su.VolleySpread) * sfH * su.H * sfDisplaySize(su) / 8
			side := (g.rng.Float64() - 0.5) * 0.3
			ox := e.X + math.Cos(e.Dir)*along - math.Sin(e.Dir)*side
			oy := e.Y + math.Sin(e.Dir)*along + math.Cos(e.Dir)*side
			g.sfVolleyLaunch(e, su, i, ox, oy, z, t, k)
			g.Proj[len(g.Proj)-1].Delay = float64(i) * 0.06
			continue
		}
		ox, oy, oz := publicSummonGun(e, su, i, z)
		g.launch(e.Owner, e.ID, e.St, ox, oy, oz, t, k, e.St.Blast)
		if k == 5 && (e.U.Int == "HWACHA" || e.U.Int == "HHWACHA") {

			p := g.Proj[len(g.Proj)-1]
			p.Delay = float64(i) * 0.07
			p.TX += (g.rng.Float64() - 0.5) * 1.4
			p.TY += (g.rng.Float64() - 0.5) * 1.4
		}
	}
}

func (g *Game) launch(owner, src int, st *Stats, x, y, z float64, t *Ent, kind int, splash float64) {
	tx, ty := t.CX(), t.CY()
	miss := g.rng.Float64()*100 > st.Acc
	if g.Tac != nil {
		miss = g.tacMiss(src, miss)
	}
	var bdps, bdur float64
	srcUnit := 0
	if s := g.byID[src]; s != nil && s.T == EUnit {
		bdps, bdur = burnOf(s.U)
		srcUnit = s.U.ID
	}
	home := bdps > 0
	if home {
		miss = false
	} else if miss {
		tx += (g.rng.Float64() - 0.5) * 1.6
		ty += (g.rng.Float64() - 0.5) * 1.6
	} else if t.T == EUnit && t.Moving {

		if !g.P[owner].Techs[93] && !home {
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
	case 6, 9:
		speed, arc = 16, 0
	case 7:
		speed, arc = 9, 0.12
	case 8:
		speed, arc = 5, 0
	case 10:
		speed, arc = 6, 0.05
	case 11:
		speed, arc = 8, 0.04
	case 12:
		speed, arc = 13, 0.03
	}
	tz, air := 0.15, false
	if t.Flies() {
		tz, air = t.U.Alt, true
	} else if t.T == EBuilding {
		tz = 0.4
	}
	var col RGB
	if s := g.byID[src]; s != nil && s.T == EUnit && s.U != nil {
		col = s.U.ProjCol
	} else if s != nil && s.T == EBuilding {
		col = sfBldProjCol(g.P[owner], s.BK)
	}
	g.Proj = append(g.Proj, &Projectile{X: x, Y: y, Z: z, SX: x, SY: y, TX: tx, TY: ty, Dur: math.Max(0.1, d/speed), Tgt: t.ID, Owner: owner, St: st, Src: src, Kind: kind, Miss: miss, Splash: splash, Arc: arc * d,
		Home: home, BurnDPS: bdps, BurnDur: bdur, Z0: z, TZ: tz, Col: col, Air: air, SrcUnit: srcUnit})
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
				p.TX, p.TY = t.CX(), t.CY()
			}
		}
		f := math.Min(1, p.T/p.Dur)
		p.X = p.SX + (p.TX-p.SX)*f
		p.Y = p.SY + (p.TY-p.SY)*f
		p.Z = p.Z0*(1-f) + p.TZ*f + 4*p.Arc*f*(1-f)
		if p.T >= p.Dur {
			v20RypImpact(g, p)
			if g.v21GroundImpact(p) {
				continue
			}
			hit := false
			if t := g.E(p.Tgt); t != nil && !p.Miss {
				if t.T != EUnit || math.Hypot(t.X-p.TX, t.Y-p.TY) < 0.8 {
					switch {
					case p.Kind == 1 || p.Kind == 2 && t.T == EBuilding:
						g.snd(sImpact, p.TX, p.TY, p.Owner)
					case p.Kind == 0 || p.Kind == 3:
						g.snd(ternSnd(t.T == EBuilding, sArrowWood, sArrowHit), p.TX, p.TY, p.Owner)
					}
					g.dealDamage(p.Owner, p.Src, p.St, t, 1)
					if p.Kind == 6 || p.Kind == 9 || p.Kind == 11 {
						g.FX = append(g.FX, &FX{X: p.TX, Y: p.TY, Z: p.TZ + 0.25, Dur: 0.22, Kind: 5, Col: p.Col})
					}
					if p.Kind == 12 {
						g.FX = append(g.FX, &FX{X: p.TX, Y: p.TY, Z: p.TZ + 0.2, Dur: 0.5, Kind: 1})
					}
					if p.BurnDPS > 0 {
						g.ignite(t, p.Owner, p.BurnDPS, p.BurnDur)
					}
					hit = true
				}
			}
			if p.Splash > 0 {
				if !hit && p.Kind == 1 {
					g.snd(sImpact, p.TX, p.TY, p.Owner)
				}
				g.FX = append(g.FX, &FX{X: p.TX, Y: p.TY, Z: p.TZ, Dur: ternF(p.Kind == 5, 0.25, 0.6), Kind: 1})
				if !p.Air && p.Kind != 5 {
					g.addScorch(p.TX, p.TY, math.Min(1.2, 0.3+p.Splash*0.5))
				}
				g.near(p.TX, p.TY, p.Splash, func(o *Ent) bool {
					if o.ID != p.Tgt && o.T != ENature && o.Owner != p.Owner && o.Flies() == p.Air && o.In == 0 {
						g.dealDamage(p.Owner, p.Src, p.St, o, 0.6)
					}
					return false
				})
			} else if !hit && p.Kind == 2 {
				g.FX = append(g.FX, &FX{X: p.TX, Y: p.TY, Dur: 0.3, Kind: 3})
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

func calcDamage(att *Stats, def *Stats) float64 {
	total := 0.0
	for c, a := range att.Attacks {
		if r, ok := def.Armors[c]; ok {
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
	dmg := calcDamage(st, t.St) * frac
	if a := g.byID[src]; a != nil && a.BuffT > g.Time && a.BuffMul > 0 {
		dmg *= a.BuffMul
	}
	dmg *= g.abDmgMul(src, t)
	if g.Tac != nil {
		dmg = g.tacDamage(src, t, dmg, st)
	}
	actual := g.shieldAbsorb(t, dmg)
	t.HP -= actual
	g.v17OtherAfterDamage(src, t, actual)
	v20RosterAfterDamage(g, src, t, actual)
	g.v20CombatAfterDamage(src, t, actual)
	v21AfterDamage(g, src, t, actual)
	v21AfterWeaponDamage(g, src, t, actual)
	g.v20CombatWeaponHit(src, t, actual, dmg)
	ith17Hit(g, src, t, dmg)
	if t.HP <= 0 {
		g.kill(t, owner)
	} else if t.T == EUnit && t.Ord == OIdle && t.IsMilitary() {
		if a := g.E(src); a != nil && a.T == EUnit {
			t.Ord, t.Tgt, t.AutoTgt = OAttack, a.ID, true
		}
	} else if t.T == EUnit && t.IsVillager() && t.Owner >= 0 && g.P[t.Owner].AI != nil {
		g.P[t.Owner].AI.UnderAttack = g.Time
	}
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
	if e.Ab != nil && e.Ab.Illu {
		g.g9IlluPop(e)
		return
	}
	if v20RypPreventDeath(g, e) || ith17PreventDeath(g, e) || v20RosterPreventDeath(g, e) || v20CombatPreventDeath(g, e) || v21PreventDeath(g, e) {
		return
	}
	g.v17OtherOnDeath(e)
	g.g8MorphCancel(e, by)
	e.Dead = true
	e.HP = 0
	v21OnDeath(g, e, by)
	g.v21MobileLost(e)
	g.v20BDACOnDeath(e, by)
	v20RosterOnDeath(g, e, by)
	g.v20CombatOnDeath(e)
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
	if e.T == EUnit && e.U != nil && sfMachine(e.U) {
		z := 0.0
		if e.U.Fly {
			z = 1.2
		}
		g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Z: z, Dur: 1.1, Kind: 4})
		if !e.U.Fly {
			g.addScorch(e.X, e.Y, math.Max(0.5, e.U.Radius*1.6))
		}
	}
	if e.T == EBuilding {
		g.occupy(e, false)
		g.FX = append(g.FX, &FX{X: e.CX(), Y: e.CY(), Dur: 1.5, Kind: 0})
		if e.Owner >= 0 && e.Owner < len(g.P) && g.P[e.Owner] != nil && g.P[e.Owner].Civ.SF != nil && !isFieldK(e.BK) && wallFam(e.BK) == 0 {
			g.FX = append(g.FX, &FX{X: e.CX(), Y: e.CY(), Z: 0.3, Dur: 1.4, Kind: 4})
			g.addScorch(e.CX(), e.CY(), 0.6+float64(e.Size)*0.45)
		}
		for _, q := range e.BQueue {
			if q.Unit != 0 || q.Tech != 0 {
				g.P[e.Owner].Refund(q.Cost)
				if q.Tech != 0 {
					delete(g.P[e.Owner].Busy, q.Tech)
				}
			}
		}
		e.BQueue = nil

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

func (g *Game) nearestDrop(e *Ent, r ResKind) *Ent {
	var best *Ent
	bd := math.Inf(1)
	civ := g.P[e.Owner].Civ
	for _, b := range g.Kuli {
		if b.Dead || b.Owner != e.Owner {
			continue
		}
		if b.T == EUnit {
			if e.Fisher() || !isGoliCart(b) || r == RFood || b.In != 0 {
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
		if !e.Fisher() && !g.Map.sameLand(int(e.X), int(e.Y), int(b.CX()), int(b.CY())) {
			d += 1e4
		}
		if d < bd {
			best, bd = b, d
		}
	}
	return best
}

func (g *Game) nearestRes(x, y float64, kinds []NatKind, maxD float64, exclude int) *Ent {
	return g.nearestResF(x, y, kinds, maxD, exclude, nil)
}

func (g *Game) nearestResF(x, y float64, kinds []NatKind, maxD float64, exclude int, okf func(n *Ent) bool) *Ent {
	var best *Ent
	bd := maxD
	for _, n := range g.Kuli {
		if n.T != ENature || n.Dead || n.ID == exclude {
			continue
		}
		ok := false
		for _, k := range kinds {
			if n.NK == k {
				ok = true
			}
		}
		if !ok || (n.Amount <= 0 && n.NK != NSheep && n.NK != NDeer && n.NK != NBoar && n.NK != NRelic) {
			continue
		}
		if n.NK != NFish && !g.Map.sameLand(int(x), int(y), int(n.X), int(n.Y)) {
			continue
		}
		if okf != nil && !okf(n) {
			continue
		}
		d := math.Hypot(n.X-x, n.Y-y)
		if d < bd && (n.NK == NFish || g.reachableTile(int(n.X), int(n.Y))) {
			best, bd = n, d
		}
	}
	return best
}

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
	if e.Carry >= e.St.Carry+p.Eco.CarryBonus {
		e.Ord = OReturn
		e.Path = nil
		return
	}
	reach := 0.55
	if e.Fisher() {
		reach = 1.2
	}
	if t.T == EBuilding {

		hx, hy := herderSpot(t, e)
		d := math.Hypot(hx-e.X, hy-e.Y)
		if d > 1.0 {
			g.chase(e, t, dt)
			return
		}
	} else if edgeDist(e, t) > reach {
		g.chase(e, t, dt)
		return
	}
	e.Path = nil
	g.face(e, t)
	e.Anim = 2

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
	rate *= p.Eco.Gather[rk] * e.St.Work * g.churchWork(e)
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
		t.Amount -= amt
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
		g.msg("어획 장치가 고갈되었습니다. 어선으로 수리(목재 100)하면 다시 쓸 수 있습니다.", hexc(0xe0b060))
	}
}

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
		nm := ternS(f.BK == BPasture, "방목장", "경작지")
		g.msg(ternS(p.NoFarmRe, nm+"이 고갈되었습니다(제분소의 자동 재건설이 꺼져 있음).", nm+"이 고갈되었습니다(다시 채울 나무 부족)."), hexc(0xe0b060))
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
	amt := e.Carry * (1 + p.Eco.DropBonus) * g.powerMul(d)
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

func (g *Game) buildStep(e *Ent, dt float64) {
	if g.v21RepairStep(e, dt) {
		return
	}
	b := g.E(e.Tgt)
	if b == nil || b.T != EBuilding {
		e.Ord = OIdle
		return
	}
	if b.Built {
		if b.HP < b.St.HP {

			if edgeDist(e, b) > 0.6 {
				g.chase(e, b, dt)
				return
			}
			e.Anim = 2
			b.HP = math.Min(b.St.HP, b.HP+dt*b.St.HP/g.P[b.Owner].bdata(b.BK).Time*0.5*g.v21RepairSpeed(e))
			return
		}
		g.afterBuild(e, b)
		return
	}
	if edgeDist(e, b) > 0.6 {
		g.chase(e, b, dt)
		return
	}
	if g.sfMorphArrive(e, b) {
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
	rate *= 1 + p.Eco.BuildSpeed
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
		g.churchRelic(b)
		if isGateK(b.BK) {
			g.occupy(b, true)
		}
		if b.BK == BWonder {
			g.msg(fmt.Sprintf("%s이(가) 기념물 「%s」을(를) 완성했습니다!", p.Name, p.Civ.Wonder.Name), hexc(0xf0d070))
		}
		g.afterBuild(e, b)
	}
}

func (g *Game) afterBuild(e *Ent, b *Ent) {
	e.Ord = OIdle
	var kinds []NatKind
	if wallFam(b.BK) != 0 {

		if n := g.nearestFoundation(e.X, e.Y, e.Owner, 12, 0); n != nil {
			g.CmdBuild(e, n)
		} else {
			g.buildNext(e, b)
		}
		return
	}
	if !isFieldK(b.BK) && g.buildNext(e, b) {
		return
	}
	switch b.BK {
	case BFarm, BFishTrap, BPasture:
		if g.fieldFree(b, e) {
			g.CmdGather(e, b)
		} else if b.BK == BFishTrap {
			e.Ord = OIdle
		} else {
			g.buildNext(e, b)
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

func (g *Game) convertStep(e *Ent, dt float64) {
	t := g.E(e.Tgt)
	if t == nil || t.T != EUnit || !g.P[e.Owner].Enemy(t.Owner) || v20RosterControlImmune(t) {
		e.Ord = OIdle
		return
	}
	rng := 9.0
	if g.P[e.Owner].Techs[230] {
		rng += 3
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
	e.ConvT += dt
	g.sndEvery(e, sChant, 3.2)
	need := 4 + float64(e.ID%7)
	if t.U.Cat == "siege" && !g.P[e.Owner].Techs[316] {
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
		e.Ord = OIdle
		if g.P[t.Owner].Techs[439] {
			g.kill(t, e.Owner)
			return
		}
		old := t.Owner
		g.abSetOwner(t, e.Owner)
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
	for _, b := range g.Kuli {
		if b.T == EBuilding && !b.Dead && b.Built && g.g8IsRelicStore(b) && b.Owner == e.Owner {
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

func (g *Game) updateBuilding(b *Ent, dt float64) {
	if b.HP <= 0 {
		g.kill(b, -1)
		return
	}
	if !b.Built {
		if g.Tac == nil { // 전술 전투의 토대는 tacBuildStep 이 올린다
			g.sfMorphGrow(b, dt)
		}
		return
	}
	p := g.P[b.Owner]

	if len(b.Garrison) > 0 && g.g8IsRelicStore(b) {
		gold := 0.5 * float64(len(b.Garrison)) * dt * (1 + p.Eco.RelicGold)
		p.Res[RGold] += gold
	}
	g.uniqueBuildingTick(b, p, dt)
	if b.BK == BNursery {
		g.nurseryTick(b, p, dt)
	}

	if b.St.Atk > 0 && (shootsArrows(p, b) || tacShoots(b)) && g.sfPowered(b) {
		if b.Cool > 0 {
			b.Cool -= dt * g.powerMul(b)
		} else {
			var tgt *Ent
			bd := math.Inf(1)
			g.near(b.CX(), b.CY(), b.St.Rng+float64(b.fw())/2, func(o *Ent) bool {
				if o.T == EUnit && p.Enemy(o.Owner) && o.Alive() && canHit(b, o) && o.In == 0 && g.VisibleTo(p, o) && !zraV17Deceived(g, p, o) {
					if d := edgeDist(b, o); d <= b.St.Rng && d >= b.St.MinR && d < bd {
						tgt, bd = o, d
					}
				}
				return false
			})
			if tgt != nil && g.S.Treaty <= g.Time {
				b.Cool = b.St.Reload
				n := 1
				switch b.BK {
				case BCastle:
					n = 5 + p.Eco.CastleArrows
				case BTower:
					n = 1 + p.Eco.TowerArrows
				case BTownCenter:
					n = 1 + p.Eco.TCArrows
				}
				if k := tacShots(b); k > 0 {
					n = k
				}
				if b.BK == BBombard {

					g.snd(sCannon, b.CX(), b.CY(), b.Owner)
					g.launch(b.Owner, b.ID, b.St, b.CX(), b.CY(), 1.5, tgt, 2, 0)
				} else {
					n += g.garrisonedArrows(b)
					g.snd(sBow, b.CX(), b.CY(), b.Owner)
					pk := sfBldProj(p, b.BK)
					for i := 0; i < n; i++ {
						g.launch(b.Owner, b.ID, b.St, b.CX(), b.CY(), 1.2, tgt, pk, 0)
					}
				}
			}
		}
	}

	if len(b.BQueue) == 0 {
		return
	}
	if !g.sfPowered(b) {
		return
	}
	if g.ab.g9.contam != nil && g.g9Contaminated(b) {
		return
	}
	q := &b.BQueue[0]
	var total float64
	if q.Unit != 0 {
		u := GD.Units[q.Unit]
		total = p.TrainTime(u, b.BK)
		if g.Tac != nil {
			total = tacTrainSec(u, q.Hero)
		}
		if p.Pop >= p.PopCap && q.Prog == 0 && !q.Hero && sfPopGive(u) == 0 {

			return
		}
	} else {
		total = techTime(p, q.Tech)
		if f := p.Eco.ResearchSpd; f > 0 {
			total /= f
		}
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
	q.Prog += dt * g.powerMul(b) / total
	if q.Prog < 1 {
		return
	}
	item := *q
	b.BQueue = b.BQueue[1:]
	if item.Unit != 0 {
		g.trainDone(b, item)
	} else {
		g.researchDone(p, item)
	}
}

func (g *Game) trainDone(b *Ent, q QItem) {
	if g.Tac != nil {
		g.tacTrainDone(b, q)
		return
	}
	p := g.P[b.Owner]

	if ok, _ := g.productionAvailable(p, q.Unit, q.Hero, false); !ok {
		p.Refund(q.Cost)
		return
	}
	p.Trained++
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
	if e.IsTrader() {

		e.THome = b.ID
		if b.Rally {
			for _, t := range g.Kuli {
				if !t.Dead && t.T == EBuilding && t.BK == tradeBld(e) && b.RX >= t.X && b.RY >= t.Y && b.RX < t.X+float64(t.fw()) && b.RY < t.Y+float64(t.fh()) {
					if g.CmdTrade(e, t) {
						return
					}
				}
			}
		}
	}
	if b.Rally {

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
	for _, n := range g.Kuli {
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

func (g *Game) CanPlace(p *Player, k BKind, x, y int) bool {
	if isGateK(k) {
		return g.CanPlaceGate(p, k, x, y, 0)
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
			if !p.NoFog && p.Explored != nil && !p.Explored[i] {
				return false
			}
			if g.Map.IsIce(i) && bdefs[k].Water {
				return false // 얼어붙은 바다: 항구·어망 자리 아님(땅 건물 규칙은 지형 값 그대로)
			}
			if g.Map.T[i] == TWater {
				water++
			}
		}
	}
	if isFieldK(k) {
		for _, e := range g.Kuli {
			if e.T == EBuilding && isFieldK(e.BK) && !e.Dead && int(e.X) < x+s && x < int(e.X)+e.Size && int(e.Y) < y+s && y < int(e.Y)+e.Size {
				return false
			}
		}
	}
	if bdefs[k].Water {
		if water != s*s || voidMap() {
			return false
		}
		if k == BFishTrap {
			return true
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
	if g.Tac != nil {
		if !g.tacSiteOK(p, k, x, y) {
			return false
		}
	} else if !g.sfPlaceOK(p, k, x, y, s) {
		return false
	}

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
	d := bdefs[k]
	if p.Civ.SF != nil && !p.Civ.HasBuilding(d.DataID) && k != BTownCenter && k != BWonder {

		return false, "이 문명은 지을 수 없음"
	}
	if age := d.Age; p.Age < age && !(civVariant(p.Civ, k) == bDonjon && p.Age >= 0) {
		return false, p.AgeName(age) + " 필요"
	}
	if k == BTower && !p.Civ.HasBuilding(79) {
		return false, ternS(p.Civ.SF != nil, "이 진영은 지을 수 없음", "이 문명은 지을 수 없음")
	}
	if k == BBombard && p.Civ.HasBuilding(236) && !p.Techs[64] {
		return false, "대학에서 포격탑 연구 필요"
	}
	if !p.Civ.HasBuilding(d.DataID) && k != BTower && k != BTownCenter && k != BWonder {
		return false, "이 문명은 지을 수 없음"
	}
	req := d.Req
	if f := p.Civ.SF; f != nil {
		if r, ok := f.BldReq[k]; ok {
			req = r
		}
	}
	if req >= 0 {
		if g.count(p.ID, func(e *Ent) bool { return e.T == EBuilding && e.BK == req && e.Built }) == 0 {
			return false, bldNameFor(p, req) + " 필요"
		}
	}
	hasTC := g.count(p.ID, func(e *Ent) bool { return e.T == EBuilding && e.BK == BTownCenter }) > 0
	if k == BTownCenter && p.Age < 2 && g.S.Mode != "sudden" && hasTC {
		return false, "연맹기 필요"
	}
	if k == BTownCenter && g.S.Mode == "sudden" && hasTC {
		return false, fmt.Sprintf("서든 데스: %s 추가 불가", bldNameFor(p, BTownCenter))
	}
	if k == BHouse && p.Eco.NoHouses {
		return false, "집이 필요 없음"
	}
	if k == BFeitoria && p.Pop+feitoriaPop > min(p.PopCap, p.PopMax) {
		return false, "인구 여유 20 필요"
	}
	return true, ""
}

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
		b.TacRole = tacRoleFwd
	}
	for _, v := range g.sfMorphBuilders(p, k, x, y, builders) {
		g.CmdBuild(v, b)
	}
	return b
}

func (g *Game) idleFisherNear(t *Ent) *Ent {
	var best *Ent
	bd := 30.0
	for _, e := range g.Kuli {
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
