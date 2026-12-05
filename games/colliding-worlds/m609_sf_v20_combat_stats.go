package main

import "math"

func v20CombatPermanentStats(p *Player, e *Ent, base *Stats) *Stats {
	if e == nil || e.U == nil || base == nil {
		return base
	}
	hp, atk := 1.0, 1.0
	switch ith17Key(e) {
	case "kvg_madebe":
		hp += .25 * ith17State(e, "_v20_growth")
	case "kvg_vuluve":
		level := math.Min(10, math.Floor(ith17State(e, "_v20_essence")/5))
		hp += .1 * level
		atk += .08 * level
	case "kvg_kese":
		if ith17State(e, "_v20_super_kese") > 0 {
			hp = 1.25
		}
	}
	rank := math.Min(3, math.Floor(ith17State(e, "_v20_royal_xp")/300))
	hp += .15 * rank
	atk += .1 * rank
	weapon := 0
	if ith17Key(e) == "subu_sovepub" {
		weapon = int(ith17State(e, "_v20_memu_weapon"))
	}
	if hp == 1 && atk == 1 && weapon == 0 {
		return base
	}
	s := *base
	s.HP *= hp
	switch weapon {
	case 1:
		atk *= 1.6
		s.Rng += 1
	case 2:
		atk *= 1.45
		s.Rng = 3
		s.Blast = 1
	case 3:
		atk *= 2
		s.Rng = 8
		s.Reload *= 1.5
	}
	s.Atk *= atk
	if atk != 1 {
		s.Attacks = make(map[int]float64, len(base.Attacks))
		for k, v := range base.Attacks {
			s.Attacks[k] = v * atk
		}
	}
	return &s
}
