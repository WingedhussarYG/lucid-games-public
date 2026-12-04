package main

import "math"

func (e *Ent) Flies() bool {
	return e.T == EUnit && e.U != nil && (e.U.Fly && !v18GofegakLanded(e) || v19Gliding(e))
}

func layerOf(e *Ent) int {
	switch {
	case e.Ab != nil && e.Ab.Bur == burDown:
		return 3
	case e.Flies():
		return 2
	case e.IsShip():
		return 1
	}
	return 0
}

func canHit(a, t *Ent) bool {
	if tacHitsAll(a) {
		return true
	}
	if !v20BDACCanHit(a, t) {
		return false
	}
	if v19Gliding(a) || v19RypScout(a) {
		return false
	}
	if v18GofegakLanded(a) && t != nil && t.Flies() {
		return false
	}
	if aa, ok := zraV17BuildingAA(a); ok {
		return t == nil || t.T != EUnit || !t.Flies() && aa != 2 || t.Flies() && aa >= 1
	}
	if a.T == EUnit && a.U != nil && !g9CanAttack(a) {
		return false
	}
	if t == nil || t.T != EUnit || !t.Flies() {

		if a.T == EUnit && a.U != nil && a.U.AA == 2 {
			return false
		}
		if a.T == EBuilding && sfBldAA(a.BK) == 2 {
			return false
		}
		return true
	}

	if a.T == EBuilding {
		return sfBldAA(a.BK) >= 1
	}
	if a.U == nil || a.U.AA == 0 {
		return false
	}
	return true
}

func (g *Game) airStep(e *Ent, dt float64) bool {
	dx, dy := e.GoalX-e.X, e.GoalY-e.Y
	d := math.Hypot(dx, dy)
	if d < 0.1 {
		return true
	}
	step := g.unitSpeed(e) * dt
	if step >= d {
		e.X, e.Y = e.GoalX, e.GoalY
	} else {
		e.X += dx / d * step
		e.Y += dy / d * step
	}

	n := float64(g.Map.W)
	e.X = math.Max(0.3, math.Min(n-0.3, e.X))
	e.Y = math.Max(0.3, math.Min(float64(g.Map.H)-0.3, e.Y))
	e.Dir = math.Atan2(dy, dx)
	e.Moving = step < d
	return step >= d
}

func airAltitude(e *Ent, clock float64) float64 {
	a := e.U.Alt
	if a == 0 {
		a = 1.6
	}
	bob := math.Sin(clock*1.6+float64(e.ID)*0.77) * 0.05
	if e.Moving {
		bob = math.Sin(clock*2.4+float64(e.ID)) * 0.015
	}
	if e.land > 0 {
		l := e.land * e.land * (3 - 2*e.land)
		return (a + bob) * (1 - l)
	}
	return a + bob
}

var sfLandKeys = map[string]bool{"marchleague_tipilo": true, "spc_tipilo": true, "spc_tipilo2": true, "spc_tipilo3": true}

func sfLandsIdle(u *UnitData) bool {
	su := sfUnitByID[u.ID]
	return su != nil && sfLandKeys[su.Key]
}

func sfBldProj(p *Player, k BKind) int {
	f := sfOf(p.Civ)
	if f == nil {
		return 0
	}
	if f.Key == "hellhost" {
		return 11
	}
	if v22FantasyFaction(f) {
		if f.Key == "fva_warlords" || f.Key == "fva_infernal" || f.Key == "fhb_deep" || f.Key == "fhb_cults" {
			return 11
		}
		if k == BDefVeh {
			if f.Key == "fva_valentine" || f.Key == "fhb_romulia" || f.Key == "fhb_seonhwan" || f.Key == "fhb_halfmen" {
				return 2
			}
			return 1
		}
		return 0
	}
	switch k {
	case BDefVeh:
		return 11
	case BDefAir:
		return 7
	}
	return 6
}

func sfBldProjCol(p *Player, k BKind) RGB {
	if f := sfOf(p.Civ); f != nil && f.ProjCol != (RGB{}) {
		return f.ProjCol
	}
	return hexc(0xff5030)
}

func sfLaserSnd(u *UnitData) SndK {
	if u == nil {
		return sLaser
	}
	if u.Proj == 11 {
		return sPlasma
	}
	if u.Cat == "vehicle" || u.Cat == "ship" {
		return sLaserH
	}

	h := u.SFH
	if su := sfUnitByID[u.ID]; su != nil && su.U.SFH > 0 {
		h = su.H * sfSizeOf(su) * (u.SFH / su.U.SFH)
	}
	if h >= 2.5 {
		return sLaserH
	}
	return sLaser
}

func unitZ(e *Ent, clock float64) float64 {
	if e.Flies() {
		return airAltitude(e, clock)
	}
	return 0
}

func sfHovers(e *Ent) bool {
	if e.T != EUnit || e.U == nil {
		return false
	}
	su := sfUnitByID[e.U.ID]
	if su != nil {
		switch su.Key {
		case "cap_nofamuk", "hxf_runtrider":
			return false
		case "hxf_modozof":
			return true
		}
	}
	return su != nil && (su.Hover || su.Role == RTrader && su.Bld == BMarket && !r24tFantasySF(su.f))
}
