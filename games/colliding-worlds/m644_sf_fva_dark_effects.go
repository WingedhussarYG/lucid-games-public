package main

import "math"

func qfDTick(g *Game, e *Ent, dt float64) {
	if !e.Alive() || e.In != 0 || e.Owner < 0 || e.St == nil {
		return
	}
	if e.Ab != nil {
		s := e.Ab
		if s.Cool["qfD:poison"] > g.Time {
			g.abHurt(int(s.Cool["qfD:poisonOwner"]), 0, e, s.Cool["qfD:poisonDPS"]*dt)
		}
		if !e.Alive() {
			return
		}
		if s.Cool["qfD:doom"] > g.Time {
			g.abHurt(int(s.Cool["qfD:doomOwner"]), 0, e, 10*dt)
		}
		if !e.Alive() {
			return
		}
		if s.Cool["qfD:frenzy"] > g.Time {
			g.abHurt(e.Owner, 0, e, 2*dt)
		}
		if !e.Alive() {
			return
		}
		if s.Cool["qfD:rejuvenate"] > g.Time {
			e.HP = math.Min(e.St.HP, e.HP+15*dt)
		}
		if until := s.Cool["qfD:formEnd"]; until > 0 && until <= g.Time {
			if su := sfUnitByID[int(s.Cool["qfD:formUID"])]; su != nil && qfDForm(g, e, su.Key) {
				delete(s.Cool, "qfD:formEnd")
				delete(s.Cool, "qfD:formUID")
			}
		}
	}
	if !v21FantasyUnit(e.U) || len(abList(e)) == 0 || e.Ab != nil && e.Ab.Illu {
		return
	}
	if qfDHas(e, "stone_regen") {
		e.HP = math.Min(e.St.HP, e.HP+e.St.HP*.03*dt)
	}
	if qfDHas(e, "resistant_skin") && e.StunT > g.Time+2 {
		e.StunT = g.Time + 2
	}
	s := ith17St(g, e)
	if s.Cool["qfD:pulse"] > g.Time {
		return
	}
	s.Cool["qfD:pulse"] = g.Time + .5

	taken := 1.0
	if qfDHas(e, "hardened") || qfDHas(e, "palegi_grace") {
		taken = .85
	}
	if qfDHas(e, "evasion") {
		taken = .8
	}
	if qfDHas(e, "spell_resist") {
		taken = .7
	}
	if qfDHas(e, "nature_blessing") && g.P[e.Owner].Age >= 2 {
		taken = math.Min(taken, .85)
		if s.SpdT <= g.Time || s.SpdMul >= 1 && s.SpdMul < 1.25 {
			g.abMods(e, &SFAbility{Spd: 1.25, Dur: .75})
		}
	}
	if taken < 1 && (s.TakenT <= g.Time || s.TakenMul > taken) {
		g.abMods(e, &SFAbility{Taken: taken, Dur: .75})
	}
	if qfDHas(e, "ravener_frenzy") && g.P[e.Owner].Age >= 2 {
		if s.AtkT <= g.Time || s.AtkMul >= 1 && s.AtkMul < 1.2 {
			g.abMods(e, &SFAbility{Mul: 1.2, Dur: .75})
		}
		if s.SpdT <= g.Time || s.SpdMul >= 1 && s.SpdMul < 1.2 {
			g.abMods(e, &SFAbility{Spd: 1.2, Dur: .75})
		}
	}
	unholy, vamp, thorns, shot := qfDHas(e, "unholy_aura"), qfDHas(e, "vampiric"), qfDHas(e, "thorns"), qfDHas(e, "keenshot")
	tranq := s.Cool["qfD:tranquility"] > g.Time
	tasizi, immolate, flare := s.Cool["qfD:tasizi"] > g.Time, s.Cool["qfD:immolate"] > g.Time, s.Cool["qfD:mana_flare"] > g.Time
	disease, fire := qfDHas(e, "disease"), qfDHas(e, "infernal_fire")
	if !unholy && !vamp && !thorns && !shot && !tranq && !tasizi && !immolate && !flare && !disease && !fire {
		return
	}
	for _, o := range g.Kuli {
		if o.Dead || o.Owner < 0 || o.T != EUnit || o.In != 0 || o.St == nil {
			continue
		}
		d := math.Hypot(o.X-e.X, o.Y-e.Y)
		if d > 6 {
			continue
		}
		if g.Allied(e.Owner, o.Owner) {
			if unholy || vamp || thorns || shot {
				os := ith17St(g, o)
				if unholy {
					o.HP = math.Min(o.St.HP, o.HP+.5)
					if os.SpdT <= g.Time || os.SpdMul < 1.15 && os.SpdMul >= 1 {
						g.abMods(o, &SFAbility{Spd: 1.15, Dur: .75})
					}
				}
				if vamp {
					os.Cool["qfD:vampiricAura"] = g.Time + .75
				}
				if thorns {
					os.Cool["qfD:thornsAura"] = g.Time + .75
				}
				if shot && o.St.Rng > 1.5 && (os.AtkT <= g.Time || os.AtkMul >= 1 && os.AtkMul < 1.15) {
					g.abMods(o, &SFAbility{Mul: 1.15, Dur: .75})
				}
			}
			if tranq {
				o.HP = math.Min(o.St.HP, o.HP+7)
			}
			continue
		}
		if !g.P[e.Owner].Enemy(o.Owner) {
			continue
		}
		dmg := 0.0
		if d <= 2.5 && !o.Flies() {
			if disease && !abMech(o) {
				dmg += 2
			}
			if fire || immolate {
				dmg += 4
			}
		}
		if tasizi && d <= 5 {
			dmg += 4.5
		}
		if flare && d <= 5 && o.Ab != nil && o.Ab.Energy > 0 {
			burn := math.Min(4, o.Ab.Energy)
			o.Ab.Energy -= burn
			dmg += burn
		}
		if dmg > 0 {
			before := o.HP
			g.abHurt(e.Owner, 0, o, dmg)
			if tasizi {
				e.HP = math.Min(e.St.HP, e.HP+math.Max(0, before-math.Max(0, o.HP))*.25)
			}
		}
	}
}

func qfDAfterDamage(g *Game, src int, target *Ent, damage float64) {
	attacker := g.E(src)
	if attacker == nil || attacker.T != EUnit || attacker.Owner < 0 || target.Owner < 0 || target.St == nil || damage <= 0 || !g.P[attacker.Owner].Enemy(target.Owner) {
		return
	}
	if ith17State(attacker, "qfD:damageBusy") > 0 || ith17State(target, "qfD:damageBusy") > 0 {
		return
	}
	as := ith17St(g, attacker)
	as.Cool["qfD:damageBusy"] = 1
	defer delete(as.Cool, "qfD:damageBusy")
	if !attacker.Dead && attacker.St.Rng <= 1.5 && as.Cool["qfD:vampiricAura"] > g.Time {
		attacker.HP = math.Min(attacker.St.HP, attacker.HP+damage*.2)
	}
	if attacker.St.Rng <= 1.5 && math.Hypot(attacker.X-target.X, attacker.Y-target.Y) <= 3 {
		reflect := 0.0
		if qfDHas(target, "carapace") {
			reflect = .25
		} else if ith17State(target, "qfD:thornsAura") > g.Time {
			reflect = .15
		}
		if reflect > 0 && !attacker.Dead {
			g.abHurt(target.Owner, 0, attacker, damage*reflect)
		}
	}
	if !target.Dead && target.HP > 0 {
		if qfDHas(attacker, "frost_breath") {
			g.abMods(target, &SFAbility{Spd: .6, Dur: 3})
			if target.T == EBuilding {
				target.StunT = math.Max(target.StunT, g.Time+2)
			}
		}
		if qfDHas(attacker, "slow_poison") && target.T == EUnit {
			s := ith17St(g, target)
			s.Cool["qfD:poison"] = g.Time + 4
			s.Cool["qfD:poisonDPS"] = 2
			s.Cool["qfD:poisonOwner"] = float64(attacker.Owner)
			g.abMods(target, &SFAbility{Spd: .65, Dur: 4})
		}
	}
	if qfDHas(attacker, "moon_ferape") {
		n := 0
		for _, o := range g.Kuli {
			if o == target || o.Dead || o.T != EUnit || o.In != 0 || o.Owner < 0 || !g.P[attacker.Owner].Enemy(o.Owner) || math.Hypot(o.X-target.X, o.Y-target.Y) > 2.5 {
				continue
			}
			g.abHurt(attacker.Owner, 0, o, damage*.3)
			n++
			if n >= 2 {
				break
			}
		}
	}
	if qfDHas(attacker, "vorpal") {
		dir := v3(target.X-attacker.X, target.Y-attacker.Y, 0).Norm()
		for _, o := range g.Kuli {
			if o == target || o.Dead || o.T != EUnit || o.In != 0 || o.Flies() || o.Owner < 0 || !g.P[attacker.Owner].Enemy(o.Owner) {
				continue
			}
			rel := v3(o.X-target.X, o.Y-target.Y, 0)
			along := rel.Dot(dir)
			across := math.Abs(rel.X*dir.Y - rel.Y*dir.X)
			if along > 0 && along < 3 && across < .65 {
				g.abHurt(attacker.Owner, 0, o, damage*.5)
			}
		}
	}
}

func qfDOnDeath(g *Game, e *Ent, by int) {
	if ith17State(e, "qfD:doom") <= g.Time {
		return
	}
	owner := int(ith17State(e, "qfD:doomOwner"))
	delete(e.Ab.Cool, "qfD:doom")
	if owner < 0 || owner >= len(g.P) {
		return
	}
	f := sfByKey["fva_infernal"]
	if f == nil {
		return
	}
	x, y, ok := g.Map.FreeNear(int(e.X), int(e.Y), false)
	if !ok {
		return
	}
	if o := g.SpawnUnit(owner, f.ID("fva_infernal_bidinet"), float64(x)+.5, float64(y)+.5); o != nil {
		o.Expire = g.Time + 35
	}
}

func qfDWorldTick(g *Game, dt float64) {
	for _, b := range g.Kuli {
		if b.Dead || b.T != EBuilding || !b.Built || b.Owner < 0 || g.P[b.Owner].Civ.SF == nil || g.P[b.Owner].Civ.SF.Key != "fva_nightwood" {
			continue
		}
		if b.BK != BHouse {
			if g.P[b.Owner].Age >= 2 {
				for _, k := range v21AncientBuildings {
					if b.BK == k {
						s := ith17St(g, b)
						if s.TakenT <= g.Time || s.TakenMul > .85 {
							g.abMods(b, &SFAbility{Taken: .85, Dur: 1.1})
						}
						break
					}
				}
			}
			continue
		}
		s := ith17St(g, b)
		if s.Cool["qfD:well"] > g.Time {
			continue
		}
		s.Cool["qfD:well"] = g.Time + 1
		s.Energy = math.Min(abEMax, s.Energy+3)
		for _, o := range g.Kuli {
			if o.Dead || o.T != EUnit || o.In != 0 || o.Owner < 0 || !g.Allied(b.Owner, o.Owner) || math.Hypot(o.X-b.CX(), o.Y-b.CY()) > 4 || o.St == nil || s.Energy < 1 {
				continue
			}
			heal := math.Min(8, math.Min(o.St.HP-o.HP, s.Energy*2))
			if heal > 0 {
				o.HP += heal
				s.Energy -= heal / 2
			}
			if o.Ab != nil {
				mana := math.Min(5, math.Min(abEMax-o.Ab.Energy, s.Energy))
				if mana > 0 {
					o.Ab.Energy += mana
					s.Energy -= mana
				}
			}
		}
	}
}
