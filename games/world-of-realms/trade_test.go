package main

import "testing"

func TestTradeCartAndCog(t *testing.T) {
	g := wallTestGame(t)
	p, q := g.P[0], g.P[1]
	_ = q
	p.Age, q.Age = 1, 1
	// 30..41은 땅, 42..65는 바다(아래쪽)
	for y := 54; y < 66; y++ {
		for x := 30; x < 66; x++ {
			g.Map.T[g.Map.I(x, y)] = TWater
		}
	}
	g.rebuildGrid()
	mine := g.PlaceBuilding(0, BMarket, 31, 31, true)
	theirs := g.PlaceBuilding(1, BMarket, 58, 47, true)
	cart := g.SpawnUnit(0, 128, 36.5, 36.5)
	if !cart.IsTrader() || cart.IsMilitary() {
		t.Fatal("trade cart flags")
	}
	// 적과도 교역할 수 있다
	if !g.CmdTrade(cart, theirs) {
		t.Fatal("cannot trade with enemy market")
	}
	if cart.THome != mine.ID {
		t.Errorf("home %d, want own market %d", cart.THome, mine.ID)
	}
	per := g.tradeGold(mine, theirs)
	if per < 5 {
		t.Fatalf("gold per trip %.0f too small", per)
	}
	gold0 := p.Res[RGold]
	runUntil(g, 400, func() bool { return p.Res[RGold] >= gold0+2*per })
	if got := p.Res[RGold] - gold0; got < 2*per {
		t.Fatalf("trade earned %.0f gold, want >= %.0f (ord %d carry %.0f at %.1f,%.1f)", got, 2*per, cart.Ord, cart.Carry, cart.X, cart.Y)
	}
	if p.TradeGold < 2*per {
		t.Errorf("TradeGold %.0f", p.TradeGold)
	}
	if cart.Ord != OTrade {
		t.Errorf("cart stopped trading: ord %d", cart.Ord)
	}
	// 동맹·중립도 교역 가능
	for _, st := range []int{1, 2} {
		p.Diplomacy[1] = st
		if ok, _ := g.CanTradeWith(cart, theirs); !ok {
			t.Errorf("market refused at stance %d", st)
		}
	}
	p.Diplomacy[1] = 0
	// 상대 시장이 무너지면 실은 금을 내리고 멈춘다
	g.removeQuiet(theirs)
	runUntil(g, 120, func() bool { return cart.Ord == OIdle })
	if cart.Ord != OIdle || cart.Carry != 0 {
		t.Errorf("after market lost: ord %d carry %.0f", cart.Ord, cart.Carry)
	}
	theirs = g.PlaceBuilding(1, BMarket, 58, 47, true)
	// 무역 범선(적 선착장)
	d1 := g.PlaceBuilding(0, BDock, 32, 54, true)
	d2 := g.PlaceBuilding(1, BDock, 60, 54, true)
	cog := g.SpawnUnit(0, 17, 36.5, 58.5)
	if !g.CmdTrade(cog, d2) || cog.THome != d1.ID {
		t.Fatal("cog trade setup failed")
	}
	if g.CmdTrade(cog, theirs) {
		t.Error("cog traded with a market")
	}
	g0 := p.Res[RGold]
	per2 := g.tradeGold(d1, d2)
	runUntil(g, 400, func() bool { return p.Res[RGold] >= g0+per2 })
	if p.Res[RGold] < g0+per2 {
		t.Errorf("cog earned %.0f, want %.0f (ord %d at %.1f,%.1f)", p.Res[RGold]-g0, per2, cog.Ord, cog.X, cog.Y)
	}
	// 생산 계열
	found := 0
	for _, l := range LinesFor(p.Civ) {
		if l.Key == "tradecart" && l.Bld == BMarket || l.Key == "tradecog" && l.Bld == BDock {
			found++
		}
	}
	if found != 2 {
		t.Errorf("trade lines found %d, want 2", found)
	}
}
