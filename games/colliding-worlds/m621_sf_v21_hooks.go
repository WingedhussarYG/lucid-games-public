package main

var sfUnitPreventDeathHooks []func(*Game, *Ent) bool
var sfUnitOnDeathHooks []func(*Game, *Ent, int)
var sfUnitAfterDamageHooks []func(*Game, int, *Ent, float64)

var sfUnitAfterWeaponDamageHooks []func(*Game, int, *Ent, float64)
var sfUnitTickHooks []func(*Game, *Ent, float64)

func v21PreventDeath(g *Game, e *Ent) bool {
	if e.T != EUnit {
		return false
	}
	for _, f := range sfUnitPreventDeathHooks {
		if f(g, e) {
			return true
		}
	}
	return false
}
func v21OnDeath(g *Game, e *Ent, by int) {
	if e.T == EUnit {
		for _, f := range sfUnitOnDeathHooks {
			f(g, e, by)
		}
	}
}
func v21AfterDamage(g *Game, src int, e *Ent, d float64) {
	if d > 0 {
		for _, f := range sfUnitAfterDamageHooks {
			f(g, src, e, d)
		}
	}
}
func v21Tick(g *Game, e *Ent, dt float64) {
	for _, f := range sfUnitTickHooks {
		f(g, e, dt)
		if !e.Alive() {
			break
		}
	}
}
func v21AfterWeaponDamage(g *Game, src int, e *Ent, d float64) {
	if d > 0 {
		for _, f := range sfUnitAfterWeaponDamageHooks {
			f(g, src, e, d)
		}
	}
}
func v21Franchise(u *UnitData, key string) bool {
	if u == nil {
		return false
	}
	su := sfUnitByID[u.ID]
	return su != nil && su.f != nil && su.f.Franchise == key
}
func v21FantasyUnit(u *UnitData) bool  { return v21Franchise(u, "badamaz") }
func v21SkyframeUnit(u *UnitData) bool { return v21Franchise(u, "skyframe") }
func v21FantasyMachine(u *UnitData) bool {
	return u != nil && (u.Cat == "vehicle" || u.Cat == "siege" || u.Cat == "ship")
}
func v21Summons(p *Player) bool {
	return p != nil && p.Civ.SF != nil && (p.Civ.SF.Key == "irkein" || p.Civ.SF.Key == "fva_warlords")
}
func v21SelfBuildingKind(p *Player, k BKind) bool {
	return v21Summons(p) || (sfMorphs(p) && sfMorphKind(p, k))
}
func (g *Game) v21SelfBuilding(b *Ent) bool {
	if b == nil || b.T != EBuilding || b.Owner < 0 || b.Owner >= len(g.P) {
		return false
	}
	p := g.P[b.Owner]
	return v21SelfBuildingKind(p, b.BK)
}

func (g *Game) v21ExpireUnit(e *Ent) bool {
	if e.Expire <= 0 || g.Time < e.Expire {
		return false
	}
	g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: .6, Kind: 5})
	if e.In != 0 {
		if b := g.byID[e.In]; b != nil {
			for i, id := range b.Inside {
				if id == e.ID {
					b.Inside = append(b.Inside[:i], b.Inside[i+1:]...)
					break
				}
			}
		}
		e.In = 0
	}
	g.containerLost(e)
	g.removeQuiet(e)
	return true
}
