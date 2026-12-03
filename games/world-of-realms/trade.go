package main

import "math"

// 교역: 상단 수레는 시장 사이를, 무역 범선은 선착장 사이를 오가며 금을 나른다.
// 상대(동맹·중립·적 모두) 시장에 닿으면 거리만큼 금을 싣고, 내 시장으로 돌아와 내린다.

func (e *Ent) IsTrader() bool {
	return e.T == EUnit && e.U != nil && (e.U.Int == "trade_wagon" || e.U.Int == "merchant_sailer")
}

// tradeBld: 교역 유닛이 오가는 건물 종류
func tradeBld(e *Ent) BKind {
	if e.IsShip() {
		return BDock
	}
	return BMarket
}

// tradeGold: 두 시장 사이 한 번 교역의 금(거리와 지도 크기에 따라 늘어난다)
func (g *Game) tradeGold(a, b *Ent) float64 {
	d := math.Hypot(a.CX()-b.CX(), a.CY()-b.CY())
	size := float64(max(g.Map.W, g.Map.H))
	return math.Round(0.46 * d * (d/size + 0.3))
}

// CanTradeWith: 상대 시장·선착장이 교역 대상이 될 수 있는지(이유 포함)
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

// CmdTrade: 교역 유닛에게 상대 시장(선착장)과 교역하라고 지시한다.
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
	for _, b := range g.Ents {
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
		// 상대 시장이 없어졌다: 실은 금이 있으면 집으로 가져간다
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
		// 금을 싣고 내 시장으로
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
	// 상대 시장에서 교역: 거리만큼 금을 싣는다
	tp := g.P[e.Owner]
	e.Carry, e.CarryK = math.Round(g.tradeGold(home, away)*(1+tp.Eco.TradeIncome+tp.teamEco58.TradeIncome)), RGold
	e.Tgt, e.Path = home.ID, nil
}
