package main

func applyCivBonuses(g *Game, p *Player) { bonusProfile58(p.Civ).PersonalAdd(p) }
func applyAgeBonuses(g *Game, p *Player) { g.refreshStats(p) }

var utEffects = map[int]func(*Game, *Player){}
