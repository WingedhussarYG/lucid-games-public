package main

func init() {

	sfDropUnit("synod", "has_cargo")
	sfDropUnit("irkein", "irk_trade_ark")
	sfDropUnit("leonard", "subu_cargoship")
}

func (e *Ent) hoverMove() bool {
	return zraV17Amphibious(e) || e.T == EUnit && (tradeHoverUnit(e.U) || publicSummonHover(e.U))
}

func sfNoSeaTrade(p *Player) bool {
	return p.Civ.SF != nil && p.Civ.SF.TradeSh == 0
}
