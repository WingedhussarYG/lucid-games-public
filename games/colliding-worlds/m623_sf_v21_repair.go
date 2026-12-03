package main

import (
	"math"
	"strings"
)

const v21UnitRepairRate = 8.0
const v21RepairRange = .6

var v21RepairMachines = map[string]bool{
	"kmf_engine": true, "kmf_gitarod": true, "kmf_scorpion": true,
	"mut_ganimu": true, "mut_ghost": true, "mut_scorpion": true, "mut_reromi": true,
	"irk_probe": true, "irk_sentry": true, "irk_disruptor": true,
	"fva_valentine_mortar": true, "fva_valentine_siege_ram": true, "fva_tribes_demolisher": true,
	"fva_warlords_corpse_cart": true, "fva_warlords_obsidian_statue": true,
	"fva_nightwood_ferape_thrower": true, "fva_infernal_tunupop": true, "fva_infernal_siege_ram": true,
	"fva_warlords_trader": true, "fva_nightwood_trader": true, "fva_infernal_trader": true,
}

func v21MechanicalGround(u *UnitData) bool {
	if u == nil || u.Fly || u.Cat == "air" || u.Cat == "ship" {
		return false
	}
	su := sfUnitByID[u.ID]
	if su == nil {
		return u.Cat == "siege"
	}
	if su.f != nil && su.f.Franchise == "skyframe" {
		return true
	}
	if v21RepairMachines[su.Key] || strings.HasPrefix(su.Key, "kvg_mecha_") || strings.Contains(su.Key, "_loru") || strings.Contains(su.Key, "harvester") {
		return true
	}
	if su.f != nil {
		switch su.f.Key {
		case "kabilavanguard", "kabilafleet", "hellhost", "blightform":
			return false
		}
		if su.f.Franchise == "fhb" || su.f.Franchise == "fwc" {
			return u.Cat == "vehicle" || u.Cat == "siege"
		}
		if su.f.Franchise == "badamaz" {
			return strings.Contains(su.Key, "_tavern_bodeza") || strings.Contains(su.Key, "_tavern_nobubut") || strings.Contains(su.Key, "_tavern_factory") || strings.Contains(su.Key, "_tavern_sokevas")
		}
		if su.f.Key == "kakaruku" {
			return strings.HasPrefix(su.Key, "kkr_catapult") || su.Key == "kkr_decimator" || su.Key == "kkr_cannon"
		}
	}
	if su.Key == "barbarian_kunuban" || su.Key == "barbarian_gofekag" {
		return false
	}
	if su.Role == RBeast {
		return su.f != nil && su.f.Key == "automata"
	}
	if su.Role == RMounted {
		if su.f != nil && su.f.Franchise == "stp" {
			return su.f.Key == "marchleague" || su.f.Key == "bronzex" || su.f.Key == "obsidianguild"
		}
		return su.Key != "pactguard_dopale"
	}
	if su.Role == RScout {
		return su.Bld == BStable && su.f != nil && su.f.Key != "kakaruku"
	}
	return u.Cat == "vehicle" || u.Cat == "siege" || su.Role == RLightVeh || su.Role == RTank || su.Role == RWalker || su.Role == RAssault || su.Role == RSuper || su.Role == RArtillery || su.Role == RMobileAA
}
func (g *Game) v21CanRepair(e, t *Ent) bool {
	return e != nil && t != nil && e != t && !e.Dead && !t.Dead && e.HP > 0 && t.HP > 0 && e.U != nil && e.IsVillager() && e.In == 0 && t.In == 0 &&
		t.T == EUnit && t.U != nil && t.St != nil && t.St.HP > 0 && v21MechanicalGround(t.U) && !t.Flies() &&
		e.Owner >= 0 && t.Owner >= 0 && e.Owner < len(g.P) && t.Owner < len(g.P) && g.Allied(e.Owner, t.Owner) && g.Allied(t.Owner, e.Owner)
}

func (g *Game) CmdRepair(e, t *Ent) bool {
	if !g.v21CanRepair(e, t) || t.HP >= t.St.HP {
		return false
	}
	e.Ord, e.Tgt, e.Path = OBuild, t.ID, nil
	e.AutoTgt = false
	return true
}
func (g *Game) v21RepairSpeed(e *Ent) float64 {
	if e == nil || e.Owner < 0 || e.Owner >= len(g.P) {
		return 1
	}
	return math.Max(0, 1+g.P[e.Owner].Eco.RepairSpeed)
}
func (g *Game) v21RepairCost(t *Ent, hp float64) Cost {

	return g.P[t.Owner].UnitCost(t.U).Scale(.5 * hp / t.St.HP)
}
func v21AffordableRepair(p *Player, c Cost) float64 {
	fraction := 1.0
	for i, n := range []float64{c.F, c.W, c.G, c.S} {
		if n > 0 {
			fraction = math.Min(fraction, math.Max(0, p.Res[i])/n)
		}
	}
	return fraction
}
func v21StopRepair(e *Ent) { e.Ord, e.Tgt, e.Path, e.Anim = OIdle, 0, nil, 0 }

func (g *Game) v21RepairStep(e *Ent, dt float64) bool {
	t := g.E(e.Tgt)
	if t == nil || t.T != EUnit {
		return false
	}
	if !g.v21CanRepair(e, t) || t.HP >= t.St.HP {
		v21StopRepair(e)
		return true
	}
	if edgeDist(e, t) > v21RepairRange {
		g.chase(e, t, dt)
		return true
	}
	p := g.P[e.Owner]
	rate := v21UnitRepairRate * g.v21RepairSpeed(e)
	if p.Eco.Instant {
		rate *= 50
	}
	if g.S.Turbo {
		rate *= 2
	}
	hp := math.Min(t.St.HP-t.HP, rate*math.Max(0, dt))
	if hp <= 0 {
		return true
	}
	hp *= v21AffordableRepair(p, g.v21RepairCost(t, hp))
	if hp <= 1e-8 {
		v21StopRepair(e)
		return true
	}
	if !p.Pay(g.v21RepairCost(t, hp)) {
		v21StopRepair(e)
		return true
	}
	e.Path = nil
	g.face(e, t)
	e.Anim = 2
	g.sndEvery(e, sHammer, .75)
	t.HP = math.Min(t.St.HP, t.HP+hp)
	if t.HP >= t.St.HP-1e-8 {
		t.HP = t.St.HP
		v21StopRepair(e)
	}
	return true
}
func init() { sfTickHooks = append(sfTickHooks, v21RepairAITick) }

func v21RepairAITick(g *Game, dt float64) {
	if int(g.Time) == int(g.Time-dt) {
		return
	}
	assigned := map[int]int{}
	var targets []*Ent
	for _, e := range g.Kuli {
		if !e.Dead && e.Ord == OBuild {
			assigned[e.Tgt]++
		}
		if !e.Dead && e.T == EUnit && e.St != nil && e.HP < e.St.HP*.95 && v21MechanicalGround(e.U) {
			targets = append(targets, e)
		}
	}
	for _, p := range g.P {
		if p.AI == nil || p.Defeated {
			continue
		}
		for _, e := range g.Kuli {
			if e.Owner != p.ID || e.Dead || e.T != EUnit || e.U == nil || !e.IsVillager() || e.Ord != OIdle || e.In != 0 {
				continue
			}
			var best *Ent
			bestScore := math.Inf(1)
			for _, t := range targets {
				if !g.v21CanRepair(e, t) || t.HP >= t.St.HP*.95 || assigned[t.ID] >= 2 {
					continue
				}
				d := math.Hypot(t.X-e.X, t.Y-e.Y)
				if d > 8 || v21AffordableRepair(p, g.v21RepairCost(t, 1)) <= 0 {
					continue
				}
				score := d + 4*t.HP/t.St.HP
				if score < bestScore {
					best, bestScore = t, score
				}
			}
			if best != nil && g.CmdRepair(e, best) {
				assigned[best.ID]++
			}
		}
	}
}
