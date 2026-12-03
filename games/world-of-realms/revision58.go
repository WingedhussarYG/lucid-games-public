package main

import "math"

const (
	barnData58     = 96580
	barnCapacity58 = 15
	barnFoodRate58 = 0.51 // 기본 유물 1개의 금 0.5/초보다 2% 빠르다. 가축 수·문명에 무관.
	tractionTreb58 = 1942
)

func addRevision58() {
	GD.Blds[barnData58] = &BuildingData{ID: barnData58, Name: "축사", Int: "BARN", Cost: Cost{W: 150}, Time: 40, HP: 600, LOS: 4, MA: 1, PA: 7, Garrison: barnCapacity58,
		Desc: "방앗간을 지은 후 건설합니다. 가축을 최대 15마리 수용합니다. 한 마리 이상 있으면 마릿수와 관계없이 분당 식량 30.6을 생산합니다. 가축은 직접 생산하며 자동으로 번식하지 않습니다. 파괴되면 가축이 밖으로 나옵니다."}
	sheep := GD.Units[sheepUnitID]
	sheep.Cost, sheep.Time = Cost{F: 100}, 30
	sheep.Desc = "축사에서 생산하는 가축. 축사에 넣으면 식량을 자동 생산합니다. 밖에서는 주민이 잡아 식량 100을 채집할 수 있습니다. 인구를 차지하지 않습니다."
	for _, c := range GD.Civs {
		describeCiv58(c)
		c.bldSet[barnData58], c.unitSet[sheepUnitID] = true, true
		if c.Ancient != AncientNone {
			c.unitSet[tractionTreb58] = true
		}
		syncCiv57(c)
	}
}

func (g *Game) barnTick58(b *Ent, dt float64) {
	if b.BK != BNursery || !b.Built || !b.Alive() {
		return
	}
	for _, id := range b.Inside {
		u := g.E(id)
		if u != nil && u.IsHerd() && u.In == b.ID && u.Owner == b.Owner {
			g.P[b.Owner].Res[RFood] += barnFoodRate58 * dt
			return // 1마리와 15마리의 생산량은 같다. 증식·가축 소비 없음.
		}
	}
}

// 과거의 영구 HeroMade 플래그 대신 실제 생존 유닛과 모든 생산 예약을 확인한다.
// 사망·삭제·생산 건물 파괴·옛 저장 불러오기 후에도 재생산할 수 있다.
func (g *Game) heroPresent58(owner, uid int) bool {
	for _, e := range g.Ents {
		if !e.Alive() || e.Owner != owner {
			continue
		}
		if e.T == EUnit && e.U != nil && e.U.ID == uid {
			return true
		}
		for _, q := range e.BQueue {
			if q.Unit == uid {
				return true
			}
		}
	}
	return false
}

func (g *Game) canRepairSiege58(worker, target *Ent) bool {
	return worker != nil && target != nil && worker.Alive() && target.Alive() &&
		worker.IsVillager() && worker.In == 0 && target.T == EUnit && target.U != nil &&
		target.U.Cat == "siege" && target.In == 0 && target.Owner >= 0 &&
		(worker.Owner == target.Owner || g.Allied(worker.Owner, target.Owner)) && target.HP < target.St.HP
}

func (g *Game) CmdRepairSiege58(worker, target *Ent) bool {
	if !g.canRepairSiege58(worker, target) {
		return false
	}
	worker.Ord, worker.Tgt, worker.Path = ORepair, target.ID, nil
	return true
}

func (g *Game) repairSiegeStep58(worker *Ent, dt float64) {
	target := g.E(worker.Tgt)
	if !g.canRepairSiege58(worker, target) {
		worker.Ord, worker.Path = OIdle, nil
		return
	}
	if edgeDist(worker, target) > 0.6 {
		g.chase(worker, target, dt)
		return
	}
	worker.Path = nil
	g.face(worker, target)
	p := g.P[worker.Owner]
	heal := math.Min(target.St.HP-target.HP, dt*target.St.HP/math.Max(10, target.U.Time)*0.5*(1+p.Eco.BuildSpeed+p.teamEco58.BuildSpeed))
	// 총 체력만큼 수리할 때 생산 비용의 절반. 자원 부족 시 가능한 분량만 수리한다.
	cost := g.P[target.Owner].UnitCost(target.U).Scale(heal / target.St.HP * 0.5)
	fraction := 1.0
	for r, amount := range cost.Arr() {
		if amount > 0 {
			fraction = math.Min(fraction, p.Res[r]/amount)
		}
	}
	if fraction <= 0 || heal <= 0 {
		worker.Anim = 0
		return
	}
	if !p.Pay(cost.Scale(fraction)) {
		return
	}
	target.HP = math.Min(target.St.HP, target.HP+heal*fraction)
	worker.Anim = 2
	g.sndEvery(worker, sHammer, 0.75)
	if target.HP >= target.St.HP {
		worker.Ord = OIdle
	}
}
