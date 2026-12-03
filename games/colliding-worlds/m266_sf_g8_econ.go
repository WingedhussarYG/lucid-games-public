package main

import "math"

const (
	g8Starve  = 150.0
	g8Surplus = 400.0
	g8WaitMax = 120.0
)

type g8AIState struct {
	wait0, last, skip [NumBKinds]float64
}

func (a *AI) g8WaitSkip(g *Game, k BKind) bool {
	st, now := &a.g8, g.Time
	if now < st.skip[k] {
		st.last[k] = now
		return true
	}
	if st.wait0[k] == 0 || now-st.last[k] > 10 {
		st.wait0[k] = now
	}
	st.last[k] = now
	if now-st.wait0[k] > g8WaitMax {
		st.skip[k], st.wait0[k] = now+60, now+60
		return true
	}
	return false
}

func (a *AI) g8EconBalance(g *Game, p *Player, s *aiState) {
	if a.tick%20 == 10 && len(s.vils) > 8 {
		a.g8ShiftGatherers(g, p, s)
	}
	if a.tick%25 == 5 {
		a.g8Market(g, p, s)
	}
}

func (a *AI) g8ShiftGatherers(g *Game, p *Player, s *aiState) {
	starve, surplus := -1, -1
	lo, hi := g8Starve, g8Surplus
	for k := 0; k < 4; k++ {
		if p.Res[k] < lo && a.g8Gatherable(g, p, ResKind(k)) {
			starve, lo = k, p.Res[k]
		}
		if p.Res[k] > hi && s.gath[k] > 1 {
			surplus, hi = k, p.Res[k]
		}
	}
	if starve < 0 || surplus < 0 || starve == surplus || hi < 4*lo {
		return
	}
	moved := 0
	for _, v := range s.vils {
		if moved >= 2 {
			break
		}
		if (v.Ord != OGather && v.Ord != OReturn) || int(v.Task) != surplus || v.Carry >= 1 {
			continue
		}
		if t := g.E(v.Tgt); t != nil && t.T == EBuilding && isFarmK(t.BK) {
			if t.Farmer2 == v.ID {
				t.Farmer2 = 0
			} else {
				t.FarmerID = 0
			}
		}
		if a.assign(g, p, s, v, ResKind(starve)) {
			s.gath[surplus]--
			s.gath[starve]++
			moved++
		}
	}
}

func (a *AI) g8Gatherable(g *Game, p *Player, r ResKind) bool {
	if r == RFood {
		return true
	}
	kind := map[ResKind]NatKind{RWood: NTree, RGold: NGold, RStone: NStone}[r]
	tc := g.townCenter(p.ID)
	if tc == nil {
		return false
	}
	return g.nearestRes(tc.CX(), tc.CY(), []NatKind{kind}, 70, 0) != nil
}

func (a *AI) g8Market(g *Game, p *Player, s *aiState) {
	has := false
	for _, b := range s.bld[BMarket] {
		if b.Built {
			has = true
			break
		}
	}
	if !has {
		return
	}
	price := func(r int) float64 {
		if p.Price[r] == 0 {
			return 100
		}
		return p.Price[r]
	}

	for _, r := range []int{int(RWood), int(RFood), int(RStone)} {
		if p.Res[r] < g8Starve {
			for i := 0; i < 2 && p.Res[RGold]-math.Round(price(r)*1.3) >= g8Starve; i++ {
				p.MarketBuy(r)
			}
		}
	}

	need := p.Res[RGold] < g8Starve
	for _, r := range []int{int(RWood), int(RFood), int(RStone)} {
		if p.Res[r] < g8Starve && p.Res[RGold] < g8Starve+price(r)*1.3 {
			need = true
		}
	}
	if !need {
		return
	}
	best, bv := -1, g8Surplus+100
	for _, r := range []int{int(RWood), int(RFood), int(RStone)} {
		if p.Res[r] > bv {
			best, bv = r, p.Res[r]
		}
	}
	if best >= 0 {
		p.MarketSell(best)
		p.MarketSell(best)
	}
}

func (a *AI) g8LumberNear(g *Game, p *Player, s *aiState, tree *Ent, dist float64) {
	lim := 6.0
	if p.Age == 0 {
		lim = 9
	}
	if tree == nil || dist <= lim || len(s.bld[BLumber]) >= 1+p.Age {
		return
	}
	if ok, _ := g.CanBuildKind(p, BLumber); !ok {
		return
	}
	a.dropNear(g, p, s, BLumber, tree)
}
