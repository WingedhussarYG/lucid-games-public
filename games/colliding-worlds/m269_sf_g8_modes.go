package main

func g8RelicMode(g *Game) bool {
	return g != nil && g.relics > 0 && (g.S.Mode == "relicwin" || g.S.Mode == "relic")
}

func g8RelicStoreK(p *Player) BKind {
	if p == nil || p.Civ == nil || p.Civ.SF == nil || p.Civ.HasBuilding(bdefs[BMonastery].DataID) {
		return BMonastery
	}
	if p.Civ.HasBuilding(bdefs[BCastle].DataID) {
		return BCastle
	}
	return BTownCenter
}

func (g *Game) g8IsRelicStore(b *Ent) bool {
	if b == nil || b.T != EBuilding || b.Owner < 0 || b.Owner >= len(g.P) {
		return b != nil && b.T == EBuilding && b.BK == BMonastery
	}
	return b.BK == g8RelicStoreK(g.P[b.Owner])
}
