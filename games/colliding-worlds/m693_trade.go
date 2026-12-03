package main

import "math"

func (e *Ent) IsTrader() bool {
	return e.T == EUnit && e.U != nil && (e.U.Int == "h_trade_wagon" || e.U.Int == "h_merchant_sailer")
}

func tradeBld(e *Ent) BKind {
	if e.IsShip() {
		return BDock
	}
	return BMarket
}

func (g *Game) tradeGold(a, b *Ent) float64 {
	d := math.Hypot(a.CX()-b.CX(), a.CY()-b.CY())
	size := float64(max(g.Map.W, g.Map.H))
	return math.Round(0.46 * d * (d/size + 0.3))
}

func (g *Game) CanTradeWith(e *Ent, t *Ent) (bool, string) {
	if t == nil || t.T != EBuilding || t.BK != tradeBld(e) || !t.Built || t.Dead {
		return false, ""
	}
	if t.Owner == e.Owner {
		return false, "내 건물"
	}
	if t.Owner < 0 {
		return false, ""
	}
	return true, ""
}

func (g *Game) CmdTrade(e *Ent, away *Ent) bool {
	if ok, _ := g.CanTradeWith(e, away); !ok {
		return false
	}
	e.TAway = away.ID
	if h := g.E(e.THome); h == nil || h.Owner != e.Owner || h.BK != tradeBld(e) || !h.Built {
		e.THome = 0
		if h := g.nearestOwnBld(e, tradeBld(e)); h != nil {
			e.THome = h.ID
		}
	}
	e.Ord, e.Path = OTrade, nil
	e.Tgt = away.ID
	if e.Carry > 0 && e.CarryK == RGold {
		e.Tgt = e.THome
	}
	return true
}

func (g *Game) nearestOwnBld(e *Ent, k BKind) *Ent {
	var best *Ent
	bd := math.Inf(1)
	for _, b := range g.Kuli {
		if b.Dead || b.T != EBuilding || b.BK != k || !b.Built || b.Owner != e.Owner {
			continue
		}
		if d := math.Hypot(b.CX()-e.X, b.CY()-e.Y); d < bd {
			best, bd = b, d
		}
	}
	return best
}

func (g *Game) tradeStep(e *Ent, dt float64) {
	p := g.P[e.Owner]
	away := g.E(e.TAway)
	if ok, _ := g.CanTradeWith(e, away); !ok {

		e.TAway = 0
		if e.Carry <= 0 {
			e.Ord, e.Path = OIdle, nil
			return
		}
	}
	home := g.E(e.THome)
	if home == nil || home.Owner != e.Owner || home.BK != tradeBld(e) || !home.Built || home.Dead {
		home = g.nearestOwnBld(e, tradeBld(e))
		if home == nil {
			e.Ord, e.Path = OIdle, nil
			return
		}
		e.THome = home.ID
	}
	if e.Carry > 0 && e.CarryK == RGold {

		if edgeDist(e, home) > 0.7 {
			if e.Tgt != home.ID {
				e.Tgt, e.Path = home.ID, nil
			}
			g.chase(e, home, dt)
			return
		}
		p.Res[RGold] += e.Carry
		p.Gathered[RGold] += e.Carry
		p.TradeGold += e.Carry
		if p.ID == g.Human {
			g.snd(sCoins, home.CX(), home.CY(), p.ID)
			g.FX = append(g.FX, &FX{X: home.CX(), Y: home.CY(), Dur: 0.8, Kind: 3})
		}
		e.Carry = 0
		if away == nil {
			e.Ord, e.Path = OIdle, nil
			return
		}
		e.Tgt, e.Path = away.ID, nil
		return
	}
	if away == nil {
		e.Ord, e.Path = OIdle, nil
		return
	}
	if edgeDist(e, away) > 0.7 {
		if e.Tgt != away.ID {
			e.Tgt, e.Path = away.ID, nil
		}
		g.chase(e, away, dt)
		return
	}

	e.Carry, e.CarryK = g.tradeGold(home, away), RGold
	e.Tgt, e.Path = home.ID, nil
}
