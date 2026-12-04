package main

import "math"

const sheepUnitID = 90010

func addHerdUnits() {
	GD.Units[sheepUnitID] = &UnitData{ID: sheepUnitID, Name: "양", Int: "SHEEP", Cat: "herdable", HP: 7, Spd: 0.7, LOS: 2, Reload: 2,
		Armors: [][2]int{{4, 0}, {3, 0}}, Desc: "가축. 가까이 있는 플레이어의 것이 됩니다. 주민이 잡으면 식량 100."}
}

func isRam(e *Ent) bool {
	return e.T == EUnit && e.U != nil && (e.U.Int == "h_ram_wagon" || e.U.Int == "h_plated_ram_wagon" || e.U.Int == "h_great_ram_wagon")
}

func (e *Ent) IsHerd() bool { return e.T == EUnit && e.U != nil && e.U.Cat == "herdable" }

var sfGarrisonRule = func(g *Game, u, b *Ent) (n int, ok bool) { return 0, false }

func (g *Game) garrisonCap(b *Ent) int {
	if n := v19BDACCapacity(b); n > 0 {
		return n
	}
	if b.T == EUnit {
		if b.U.Garrison > 0 && b.U.FacKey != "" && b.U.Int != "h_troop_ferry" {
			return b.U.Garrison
		}
		if b.U.Int == "h_troop_ferry" {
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
		if isRam(b) {
			return 5
		}
		return 0
	}
	if b.T != EBuilding || !b.Built {
		return 0
	}
	if n, ok := sfGarrisonRule(g, nil, b); ok {
		return n
	}
	switch b.BK {
	case BNursery:
		return g8PenCap
	case BAirbase:
		return 0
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
		if c := g.P[b.Owner].Civ; c.Key == "Tupi" && civVariant(c, BMill) == bSettlement {
			return 10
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

func (g *Game) canGarrison(u, b *Ent) bool {
	if g.Tac != nil {
		return false
	}
	if u == nil || b == nil || u.Dead || b.Dead || u.In != 0 || b.In != 0 || v21IsMobileProxy(u) || v21IsMobileProxy(b) {
		return false
	}
	if len(u.Inside) > 0 && b.T == EUnit {
		return false
	}
	if b.T == EBuilding && b.BK == BNursery {

		return u.T == EUnit && u.IsHerd() && u.Owner == b.Owner && g.garrisonCap(b) > len(b.Inside)
	}
	if b.T == EUnit && u.T == EUnit && u.Flies() {
		return false
	}
	if u.T != EUnit || u.Owner != b.Owner || u.ID == b.ID || u.IsShip() || u.IsHerd() || u.King && b.T == EUnit {
		if !(u.King && b.T == EBuilding) {
			return false
		}
	}
	if g.garrisonCap(b) <= len(b.Inside) {
		return false
	}
	if v19BDACCapacity(b) > 0 && !abOnlyOK(OnlyBio, u) {
		return false
	}
	if n, ok := sfGarrisonRule(g, u, b); ok {
		return n > 0
	}
	c := u.U.Cat
	foot := c == "infantry" || c == "archer" || c == "gunner" || c == "villager" || c == "monk" || c == "other"
	if b.T == EUnit {
		if isRam(b) {
			return c == "infantry"
		}
		return true
	}
	switch b.BK {
	case BTownCenter, BTower, BBombard:
		return foot || u.King
	case BCastle, BKrepost:
		return c != "siege"
	case BDock:
		return foot
	case BMill:
		return c == "villager"
	case BBarracks:
		return c == "infantry"
	case BArchery:
		return c == "archer" || c == "gunner" || c == "horsearcher"
	case BStable:
		return c == "cavalry" || c == "camel" || c == "elephant" || c == "horsearcher"
	case BSiege:
		return c == "siege"
	case BMonastery:
		return c == "monk"
	}
	return false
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
		reach = 1.3
	}
	if edgeDist(e, b) > reach {
		g.chase(e, b, dt)
		if b.T == EUnit && e.Path == nil && edgeDist(e, b) > 2.5 && !e.Moving {
			e.Ord = OIdle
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

func (g *Game) eject(b *Ent, only int) int {
	if v19BDACEpic(b) && !b.Dead {
		return 0
	}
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

func (g *Game) garrisonedArrows(b *Ent) int {
	n := 0
	for _, id := range b.Inside {
		if e := g.byID[id]; e != nil && !e.Dead {
			c := e.U.Cat
			if c == "infantry" || c == "archer" || c == "gunner" || c == "villager" {
				n++
			}
		}
	}
	return n
}

func (g *Game) garrisonBonus(b *Ent) int {
	if b.T != EBuilding || !b.Built || b.Owner < 0 || b.BK == BBombard || !shootsArrows(g.P[b.Owner], b) {
		return 0
	}
	return g.garrisonedArrows(b)
}

func (g *Game) updateInside(e *Ent, dt float64) {
	b := g.byID[e.In]
	if b == nil || b.Dead {
		e.In = 0
		return
	}
	e.X, e.Y = b.CX(), b.CY()
	g.v19PassengerFire(e, b, dt)
	if e.HP < e.St.HP && b.T == EBuilding {
		e.HP = math.Min(e.St.HP, e.HP+dt*0.8)
	}
}

func (g *Game) containerLost(b *Ent) {
	if len(b.Inside) == 0 {
		return
	}
	if b.T == EUnit && (b.IsShip() || v19BDACEpic(b)) {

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

func (g *Game) townBell(tc *Ent) int {
	n := 0
	for _, v := range g.Kuli {
		if v.Dead || v.Owner != tc.Owner || !v.IsVillager() || v.In != 0 || math.Hypot(v.X-tc.CX(), v.Y-tc.CY()) > 22 {
			continue
		}
		var best *Ent
		bd := math.Inf(1)
		for _, b := range g.Kuli {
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

func (g *Game) allClear(owner int) int {
	n := 0
	for _, b := range g.Kuli {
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

func (g *Game) CmdUnload(ship *Ent, x, y float64) {
	if v19BDACEpic(ship) {
		return
	}

	if ship.St != nil && ship.St.Spd <= 0 {
		g.eject(ship, 0)
		ship.Ord, ship.Path = OIdle, nil
		return
	}
	ship.Ord, ship.Path = OUnload, nil
	ship.TgtX, ship.TgtY = x, y
	if !ship.IsShip() {

		tx, ty, ok := g.Map.FreeNear(int(x), int(y), false)
		if !ok {
			ship.Ord = OIdle
			return
		}
		g.pathTo(ship, float64(tx)+0.5, float64(ty)+0.5)
		return
	}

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

func (g *Game) updateHerds() {
	const rng = 4.0
	for _, h := range g.Kuli {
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

func (g *Game) ownSheepNear(owner int, x, y, r float64) *Ent {
	var best *Ent
	bd := r
	for _, e := range g.Kuli {
		if e.Dead || !e.IsHerd() || e.Owner != owner || e.In != 0 {
			continue
		}
		if d := math.Hypot(e.X-x, e.Y-y); d < bd {
			best, bd = e, d
		}
	}
	return best
}

func (g *Game) kingsHide() {
	for _, k := range g.Kuli {
		if k.Dead || !k.King || k.T != EUnit || k.In != 0 || k.Owner < 0 {
			continue
		}
		if g.P[k.Owner].Human {
			continue
		}
		if k.Ord == OGarrison {
			if b := g.E(k.Tgt); b != nil && g.canGarrison(k, b) {
				continue
			}
		}
		if k.Ord != OIdle && k.Ord != OGarrison {
			continue
		}
		var best *Ent
		bs := math.Inf(1)
		for _, b := range g.Kuli {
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

		if f := g.findEnemy(k, 8); f != nil {
			dx, dy := k.X-f.X, k.Y-f.Y
			l := math.Max(0.1, math.Hypot(dx, dy))
			x := math.Max(1, math.Min(float64(g.Map.W-2), k.X+dx/l*6))
			y := math.Max(1, math.Min(float64(g.Map.H-2), k.Y+dy/l*6))
			g.CmdMove(k, x, y)
		}
	}
}
