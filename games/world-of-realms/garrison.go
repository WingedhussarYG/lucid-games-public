package main

import "math"

// 주둔(건물·수송선 안으로 들어가기)과 가축(양) 소유 전환.

const sheepUnitID = 90010

func addHerdUnits() {
	GD.Units[sheepUnitID] = &UnitData{ID: sheepUnitID, Name: "양", Int: "SHEEP", Cat: "herdable", HP: 7, Spd: 0.7, LOS: 2, Reload: 2,
		Armors: [][2]int{{4, 0}, {3, 0}}, Desc: "가축. 가까이 있는 플레이어의 것이 됩니다. 주민이 잡으면 식량 100."}
}

// isRam: 충차(안에 보병을 태울 수 있다)
func isRam(e *Ent) bool {
	return e.T == EUnit && e.U != nil && (e.U.Int == "ram_wagon" || e.U.Int == "plated_ram_wagon" || e.U.Int == "great_ram_wagon")
}

func (e *Ent) IsHerd() bool { return e.T == EUnit && e.U != nil && e.U.Cat == "herdable" }

// ---- 주둔 ----

// garrisonCap: 들어갈 수 있는 수(0이면 주둔 불가)
func (g *Game) garrisonCap(b *Ent) int {
	if b.T == EUnit {
		if isBaekjeShip60(b.U) {
			return 5
		}
		if b.U.Int == "troop_ferry" {
			n := 5
			p := g.P[b.Owner]
			if p.Techs[374] {
				n += 5
			}
			if p.Techs[375] {
				n += 5
			}
			return n
		}
		if isSiegeTower(b) {
			return 10
		}
		if isRam(b) {
			return 5 // 충차: 보병 5기
		}
		return 0
	}
	if b.T != EBuilding || !b.Built {
		return 0
	}
	switch b.BK {
	case BNursery:
		return barnCapacity58
	case BTownCenter:
		return 15
	case BCastle, BKrepost:
		return 20
	case BTower, BBombard:
		if civVariant(g.P[b.Owner].Civ, b.BK) == bDonjon {
			return 10
		}
		return 5
	case BBarracks, BArchery, BStable, BSiege, BMonastery:
		return 10
	case BMill:
		if c := g.P[b.Owner].Civ; c.Key == "tupinamba" && civVariant(c, BMill) == bSettlement {
			return 10 // 투피: 정착지에 주민 주둔
		}
		return 0
	case BDock:
		if civVariant(g.P[b.Owner].Civ, b.BK) == bHarbor {
			return 10
		}
		return 0
	}
	return 0
}

// canGarrison: 유닛 u가 b에 들어갈 수 있는가
func (g *Game) canGarrison(u, b *Ent) bool {
	if u == nil || b == nil || !u.Alive() || !b.Alive() {
		return false
	}
	if g.Tac != nil {
		return false // 전술 전투: 분대는 건물에 들어가지 않는다
	}
	if b.T == EBuilding && b.BK == BNursery {
		return u.IsHerd() && u.In == 0 && u.Owner == b.Owner && b.Built && len(b.Inside) < barnCapacity58
	}
	if u.T != EUnit || u.Owner != b.Owner || u.ID == b.ID || u.IsShip() || u.IsHerd() || u.King && b.T == EUnit {
		if !(u.King && b.T == EBuilding) {
			return false
		}
	}
	if g.garrisonCap(b) <= len(b.Inside) {
		return false
	}
	c := u.U.Cat
	if isSiegeTower(b) {
		return c == "infantry" && !u.King && u.U.Int != "powder_sapper"
	}
	// 걸어 다니는 유닛은 주둔할 수 있는 곳이면 어디든 들어간다(사용자 요청). 말·낙타·코끼리·공성 무기는 들어갈 곳이 정해져 있다.
	if isFoot(u) {
		return true
	}
	if b.T == EUnit {
		return !isRam(b) // 수송선: 땅 유닛 모두, 충차: 걸어 다니는 유닛만
	}
	switch b.BK {
	case BCastle, BKrepost:
		return c != "siege"
	case BArchery:
		return c == "horsearcher"
	case BStable:
		return c == "cavalry" || c == "camel" || c == "elephant" || c == "horsearcher"
	case BSiege:
		return c == "siege"
	}
	return false
}

// isFoot: 걸어 다니는 유닛(보병·궁병·투창병·화약 보병·주민·성직자·왕·화약 공병 등).
// 'other' 분류에는 수레·자동차도 섞여 있어 바퀴 달린 것은 뺀다.
func isFoot(u *Ent) bool {
	switch u.U.Cat {
	case "infantry", "archer", "gunner", "villager", "monk":
		return true
	case "other":
		switch u.U.ID {
		case 128, muleCartID, lineTankID, patrolCarrierID: // 상단 수레·짐수레·전열 전차·순찰 장갑차
			return false
		case rocketCarrierID, mortarCarrierID, airDefenceID, strikePlaneID, hoverCarrierID: // 1편 치트: 자동차·로봇·세발자전거·배
			return false
		}
		return true
	}
	return u.King
}

func (g *Game) CmdGarrison(u, b *Ent) bool {
	if !g.canGarrison(u, b) {
		return false
	}
	u.Ord, u.Tgt, u.Path = OGarrison, b.ID, nil
	return true
}

func (g *Game) garrisonStep(e *Ent, dt float64) {
	b := g.E(e.Tgt)
	if b == nil || !g.canGarrison(e, b) {
		e.Ord = OIdle
		return
	}
	reach := 0.6
	if b.T == EUnit {
		reach = 1.3 // 배는 물가에서 탄다
	}
	if edgeDist(e, b) > reach {
		g.chase(e, b, dt)
		if b.T == EUnit && e.Path == nil && edgeDist(e, b) > 2.5 && !e.Moving {
			e.Ord = OIdle // 배에 닿을 수 없다
		}
		return
	}
	g.enter(e, b)
}

func (g *Game) enter(e, b *Ent) {
	e.In = b.ID
	e.Ord, e.Path, e.Tgt = OIdle, nil, 0
	e.Sel = false
	e.X, e.Y = b.CX(), b.CY()
	b.Inside = append(b.Inside, e.ID)
	g.dirty = true
}

// eject: 안의 유닛을 모두(또는 id 하나만) 내보낸다. 땅이 없으면 남겨 둔다.
func (g *Game) eject(b *Ent, only int) int {
	n := 0
	keep := b.Inside[:0]
	for _, id := range b.Inside {
		e := g.byID[id]
		if e == nil || e.Dead {
			continue
		}
		if only != 0 && id != only {
			keep = append(keep, id)
			continue
		}
		cx, cy := int(b.CX()), int(b.CY())
		if b.T == EBuilding {
			cx, cy = int(b.X)+b.fw(), int(b.Y)+b.fh()
		}
		x, y, ok := g.Map.FreeNear(cx, cy, false)
		if !ok {
			keep = append(keep, id)
			continue
		}
		e.In = 0
		e.X, e.Y = float64(x)+0.5, float64(y)+0.5
		e.Ord, e.Path = OIdle, nil
		// 주민은 하던 일로 돌아간다
		if e.IsVillager() {
			if r := g.E(e.LastRes); r != nil {
				g.CmdGather(e, r)
			}
		}
		n++
	}
	b.Inside = keep
	g.dirty = true
	return n
}

// baseArrows: 주둔 없이 한 번에 쏘는 화살 수(성 5, 망루·중심 회당 1 + 기술)
func (g *Game) baseArrows(b *Ent) int {
	p := g.P[b.Owner]
	switch b.TacRole {
	case tacRoleHQ:
		return tacHQArrows
	case tacRoleHQTower:
		return tacTowerArrows + p.Eco.TowerArrows
	}
	switch b.BK {
	case BCastle:
		return 5 + p.Eco.CastleArrows
	case BTower:
		return 1 + p.Eco.TowerArrows
	case BTownCenter:
		return 1 + p.Eco.TCArrows
	}
	return 1
}

// garrisonedArrows: 주둔한 보병·궁수·주민 수만큼 화살이 는다
func (g *Game) garrisonedArrows(b *Ent) int {
	n := 0
	for _, id := range b.Inside {
		if e := g.byID[id]; e != nil && !e.Dead {
			c := e.U.Cat
			if unitID57(e, 9274, 9275) && (b.BK == BTower || b.BK == BCastle) {
				n++
			}
			if c == "infantry" || c == "archer" || c == "gunner" || c == "villager" {
				n++
			}
		}
	}
	return n
}

// updateInside: 안에 있는 유닛은 체력을 회복하고 수송선을 따라 움직인다.
func (g *Game) updateInside(e *Ent, dt float64) {
	b := g.byID[e.In]
	if b == nil || b.Dead {
		e.In = 0
		return
	}
	e.X, e.Y = b.CX(), b.CY()
	if e.HP < e.St.HP && b.T == EBuilding {
		e.HP = math.Min(e.St.HP, e.HP+dt*0.8*ternF(g.P[e.Owner].Techs[441], 6, 1))
	}
}

// containerLost: 건물이 무너지면 안의 유닛이 밖으로 나오고, 배가 가라앉으면 함께 죽는다.
func (g *Game) containerLost(b *Ent) {
	if len(b.Inside) == 0 {
		return
	}
	if b.T == EUnit && b.IsShip() {
		// 배가 가라앉으면 탄 유닛도 잃는다
		for _, id := range b.Inside {
			if e := g.byID[id]; e != nil && !e.Dead {
				e.In = 0
				g.kill(e, -1)
			}
		}
		b.Inside = nil
		return
	}
	g.eject(b, 0)
	for _, id := range b.Inside {
		if e := g.byID[id]; e != nil && !e.Dead {
			e.In = 0
			x, y, _ := g.Map.FreeNear(int(b.CX()), int(b.CY()), false)
			e.X, e.Y = float64(x)+0.5, float64(y)+0.5
		}
	}
	b.Inside = nil
}

// townBell: 중심 회당 주변 주민을 가장 가까운 주둔 건물로 대피시킨다.
func (g *Game) townBell(tc *Ent) int {
	n := 0
	for _, v := range g.Ents {
		if v.Dead || v.Owner != tc.Owner || !v.IsVillager() || v.In != 0 || math.Hypot(v.X-tc.CX(), v.Y-tc.CY()) > 22 {
			continue
		}
		var best *Ent
		bd := math.Inf(1)
		for _, b := range g.Ents {
			if b.Dead || b.Owner != tc.Owner || b.T != EBuilding || !(b.BK == BTownCenter || b.BK == BCastle || b.BK == BTower || b.BK == BBombard) || !g.canGarrison(v, b) {
				continue
			}
			if d := math.Hypot(b.CX()-v.X, b.CY()-v.Y); d < bd {
				best, bd = b, d
			}
		}
		if best != nil {
			v.LastRes = ternInt(v.Ord == OGather || v.Ord == OReturn, v.LastRes, v.LastRes)
			g.CmdGarrison(v, best)
			n++
		}
	}
	return n
}

func ternInt(c bool, a, b int) int {
	if c {
		return a
	}
	return b
}

// allClear: 마을 종 해제 — 모든 건물에서 주민을 내보낸다.
func (g *Game) allClear(owner int) int {
	n := 0
	for _, b := range g.Ents {
		if b.Dead || b.Owner != owner || b.T != EBuilding || len(b.Inside) == 0 {
			continue
		}
		for _, id := range append([]int(nil), b.Inside...) {
			if e := g.byID[id]; e != nil && e.IsVillager() {
				n += g.eject(b, id)
			}
		}
	}
	return n
}

// unloadAt: 수송선이 (x,y) 근처 물가로 가서 내려 준다.
func (g *Game) CmdUnload(ship *Ent, x, y float64) {
	ship.Ord, ship.Path = OUnload, nil
	ship.TgtX, ship.TgtY = x, y
	// 목표 근처의 물 칸 중 땅과 맞닿은 곳
	// 누른 곳에서 가장 가까운 물가(땅과 맞닿은 깊은 물 칸)를 점점 넓혀 찾는다
	best := Pt{-1, -1}
	bd := math.Inf(1)
	for r := 0; r <= 60 && best.X < 0; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if abs(dx) != r && abs(dy) != r {
					continue
				}
				tx, ty := int(x)+dx, int(y)+dy
				if !g.Map.Passable(tx, ty, true) {
					continue
				}
				shore := false
				for _, d := range dirs8 {
					if g.Map.Passable(tx+d[0], ty+d[1], false) {
						shore = true
					}
				}
				if shore {
					if d := math.Hypot(float64(dx), float64(dy)); d < bd {
						best, bd = Pt{tx, ty}, d
					}
				}
			}
		}
	}
	if best.X < 0 {
		ship.Ord = OIdle
		return
	}
	g.pathTo(ship, float64(best.X)+0.5, float64(best.Y)+0.5)
}

func (g *Game) unloadStep(e *Ent, dt float64) {
	if g.moveAlong(e, dt) || (e.Path == nil && math.Hypot(e.GoalX-e.X, e.GoalY-e.Y) < 1.5) {
		g.eject(e, 0)
		e.Ord = OIdle
	}
}

// ---- 가축 ----

// updateHerds: 가축은 가까이(4칸) 있는 플레이어의 것이 된다. 주인이 곁에 없으면 다른 플레이어가 데려갈 수 있다.
func (g *Game) updateHerds() {
	const rng = 4.0
	for _, h := range g.Ents {
		if h.Dead {
			continue
		}
		neutral := h.T == ENature && h.NK == NSheep && h.HP > 0
		owned := h.IsHerd() && h.In == 0
		if !neutral && !owned {
			continue
		}
		best, bd := -1, math.Inf(1)
		ownerNear := false
		g.near(h.X, h.Y, rng+2, func(o *Ent) bool {
			if o.Dead || o.Owner < 0 || o.IsHerd() || o.In != 0 || o.T == ENature {
				return false
			}
			d := edgeDist(h, o)
			if d > rng {
				return false
			}
			if owned && o.Owner == h.Owner {
				ownerNear = true
			}
			if d < bd {
				best, bd = o.Owner, d
			}
			return false
		})
		if best < 0 || ownerNear {
			continue
		}
		if neutral {
			s := g.SpawnUnit(best, sheepUnitID, h.X, h.Y)
			if s == nil {
				continue
			}
			s.Amount = 100
			s.HP = h.HP
			h.Dead = true
			g.dirty = true
			continue
		}
		if best != h.Owner {
			h.Owner = best
			h.St = entStats(g.P[best], h)
			h.Ord, h.Path, h.Sel = OIdle, nil, false
			g.dirty = true
		}
	}
}

// slaughter: 주민이 양을 잡으면 그 자리에 고기가 남는다.
func (g *Game) slaughter(s *Ent) *Ent {
	x, y := int(s.X), int(s.Y)
	if !g.Map.In(x, y) || g.Map.Occ[g.Map.I(x, y)] != 0 {
		x, y, _ = g.Map.FreeNear(x, y, false)
	}
	amt := s.Amount
	if amt <= 0 {
		amt = 100
	}
	c := g.AddNature(NCarcass, x, y, amt)
	if c == nil {
		return nil
	}
	c.X, c.Y = s.X, s.Y
	c.Prey = NSheep
	s.Dead = true
	s.Sel = false
	g.dirty = true
	return c
}

// ownSheepNear: 주민 가까이에 있는 자기 양
func (g *Game) ownSheepNear(owner int, x, y, r float64) *Ent {
	var best *Ent
	bd := r
	for _, e := range g.Ents {
		if e.Dead || !e.IsHerd() || e.Owner != owner || e.In != 0 {
			continue
		}
		if d := math.Hypot(e.X-x, e.Y-y); d < bd {
			best, bd = e, d
		}
	}
	return best
}

// kingsHide: 국왕 시해에서 밖에 나와 쉬고 있는 왕은 가장 가까운 숨을 곳(성 → 탑·화포 망루 → 중심 회당 → 그 밖의 건물)으로
// 달아나 들어간다. 근처에 적이 있으면 먼저 적 반대쪽으로 피한다.
func (g *Game) kingsHide() {
	for _, k := range g.Ents {
		if k.Dead || !k.King || k.T != EUnit || k.In != 0 || k.Owner < 0 {
			continue
		}
		if k.Ord == OGarrison {
			if b := g.E(k.Tgt); b != nil && g.canGarrison(k, b) {
				continue
			}
		}
		if k.Ord != OIdle && k.Ord != OGarrison {
			continue // 움직이는 중(사람이 시켰거나 피하는 중)이면 멈춘 뒤에 다시 판단
		}
		var best *Ent
		bs := math.Inf(1)
		for _, b := range g.Ents {
			if b.Dead || b.T != EBuilding || b.Owner != k.Owner || !b.Built || !g.canGarrison(k, b) {
				continue
			}
			rank := map[BKind]float64{BCastle: 0, BTower: 6, BBombard: 6, BTownCenter: 10}[b.BK]
			if _, ok := map[BKind]bool{BCastle: true, BTower: true, BBombard: true, BTownCenter: true}[b.BK]; !ok {
				rank = 16
			}
			if sc := math.Hypot(b.CX()-k.X, b.CY()-k.Y) + rank; sc < bs {
				best, bs = b, sc
			}
		}
		if best != nil {
			if k.Ord != OGarrison || k.Tgt != best.ID {
				g.CmdGarrison(k, best)
			}
			continue
		}
		// 숨을 곳이 없으면 가까운 적에게서 멀어진다
		if f := g.findEnemy(k, 8); f != nil {
			dx, dy := k.X-f.X, k.Y-f.Y
			l := math.Max(0.1, math.Hypot(dx, dy))
			x := math.Max(1, math.Min(float64(g.Map.W-2), k.X+dx/l*6))
			y := math.Max(1, math.Min(float64(g.Map.H-2), k.Y+dy/l*6))
			g.CmdMove(k, x, y)
		}
	}
}
