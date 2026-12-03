package main

import "strings"

func productionHero(p *Player, uid int) bool {
	if su := sfUnitByID[uid]; su != nil {
		return su.Hero || su.Role == RHero
	}
	for _, u := range p.Civ.UU {
		if (u.ID == uid || u.Elite == uid) && strings.Contains(u.Kind, "영웅") {
			return true
		}
	}
	return false
}

func productionLimited(p *Player, uid int) bool {
	su := sfUnitByID[uid]
	return productionHero(p, uid) || su != nil && (g8SingleKeys[su.Key] || v17LimitedArmour(su))
}

func sameProductionUnit(p *Player, uid, other int) bool {
	if uid == other {
		return true
	}
	a, b := sfUnitByID[uid], sfUnitByID[other]
	if a != nil && b != nil {
		return a.f == b.f && (productionHero(p, uid) && a.Line != "" && a.Line == b.Line || strings.HasPrefix(a.Key, "irk_masede_") && strings.HasPrefix(b.Key, "irk_masede_"))
	}
	if a != nil || b != nil {
		return false
	}
	for _, u := range p.Civ.UU {
		if (u.ID == uid || u.Elite == uid) && (u.ID == other || u.Elite == other) && strings.Contains(u.Kind, "영웅") {
			return true
		}
	}
	return false
}

func (g *Game) productionAvailable(p *Player, uid int, hero, queues bool) (bool, string) {
	if !hero && !productionLimited(p, uid) {
		return true, ""
	}
	for _, e := range g.Kuli {
		if e.Dead || e.Owner != p.ID || e.Ab != nil && e.Ab.Illu {
			continue
		}

		if e.T == EUnit && e.U != nil && sameProductionUnit(p, uid, e.U.ID) {
			return false, "한 번에 하나만: 이미 있음"
		}
		if queues && (e.T == EBuilding || e.MobileBld != nil) {
			for _, q := range e.BQueue {
				if q.Unit != 0 && sameProductionUnit(p, uid, q.Unit) {
					return false, "한 번에 하나만: 생산 중"
				}
			}
		}
	}
	return true, ""
}
