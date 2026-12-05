package main

import (
	"math"
	"strings"
)

var qfAHBusy = map[*Game]bool{}

func qfAHPreventDeath(g *Game, e *Ent) bool {
	if e == nil || e.T != EUnit || e.U == nil || e.St == nil || e.Ab != nil && e.Ab.Illu {
		return false
	}
	if qfAHHas(e, "passive:rebirth") != nil && qfAHValue(e, "reincarnateReady") <= g.Time {
		qfAHMark(g, e, "reincarnateReady", g.Time+120)
		e.HP = e.St.HP
		e.StunT = g.Time + 7
		qfAHInvulnerable(g, e, 7)
		e.Ord = OIdle
		e.Tgt = 0
		return true
	}
	if qfAHHas(e, "passive:flamebird") != nil && qfAHValue(e, "flamebirdEnd") > g.Time {
		f := sfUnitByID[e.U.ID].f
		if qfAHForm(g, e, f.Key+"_flamebird_egg") {
			e.HP = e.St.HP
			qfAHMark(g, e, "hatch", g.Time+8)
			return true
		}
	}
	return false
}
func qfAHAfterDamage(g *Game, src int, t *Ent, damage float64) {
	if damage <= 0 || t == nil || qfAHBusy[g] {
		return
	}
	qfAHBusy[g] = true
	defer delete(qfAHBusy, g)
	if qfAHValue(t, "manaShield") > 0 && t.Ab != nil {
		absorbed := math.Min(damage*.75, t.Ab.Energy*2)
		t.Ab.Energy -= absorbed * .5
		t.HP += absorbed
	}
	if qfAHValue(t, "linkEnd") > g.Time {
		caster := qfAHValue(t, "linkCaster")
		var linked []*Ent
		for _, o := range qfAHNearby(g, t.Owner, t.X, t.Y, 10, true) {
			if o != t && qfAHValue(o, "linkEnd") > g.Time && qfAHValue(o, "linkCaster") == caster {
				linked = append(linked, o)
			}
		}
		if len(linked) > 0 {
			shared := damage * qfAHValue(t, "linkShare")
			t.HP += shared
			attacker := g.byID[src]
			owner := t.Owner
			if attacker != nil {
				owner = attacker.Owner
			}
			for _, o := range linked {
				g.abHurt(owner, src, o, shared/float64(len(linked)))
			}
		}
	}
	if qfAHHas(t, "passive:brawler") != nil {
		t.HP += damage * .2
	}
}
func qfAHAfterWeaponDamage(g *Game, src int, t *Ent, damage float64) {
	if damage <= 0 || t == nil {
		return
	}
	e := g.byID[src]
	if e == nil || e.U == nil || e.Owner < 0 || e.Ab != nil && e.Ab.Illu {
		return
	}
	if t.Owner >= 0 && g.Allied(e.Owner, t.Owner) {
		return
	}
	hits := qfAHValue(e, "hits") + 1
	qfAHMark(g, e, "hits", hits)
	if qfAHValue(e, "windEnd") > g.Time && qfAHValue(e, "windBonus") > 0 {
		bonus := qfAHValue(e, "windBonus")
		qfAHMark(g, e, "windBonus", 0)
		g.abSt(e).HideT = 0
		g.abHurt(e.Owner, e.ID, t, bonus)
	}
	for _, a := range abList(e) {
		op := qfAHOps[a.Key]
		if op == "" {
			continue
		}
		if a.Passive && a.Energy > 0 {
			st := g.abSt(e)
			if st.Energy < a.Energy {
				continue
			}
			st.Energy -= a.Energy
		}
		switch op {
		case "passive:feedback":
			if t.Ab != nil {
				v := math.Min(a.Dmg, t.Ab.Energy)
				t.Ab.Energy -= v
				g.abHurt(e.Owner, e.ID, t, v)
			}
		case "passive:critical", "passive:brawler":
			if int(hits)%4 == 0 {
				g.abHurt(e.Owner, e.ID, t, damage*a.Dmg)
			}
		case "passive:bash":
			if int(hits)%4 == 0 {
				t.StunT = math.Max(t.StunT, g.Time+a.Dur)
				g.abHurt(e.Owner, e.ID, t, a.Dmg)
			}
		case "passive:cleave", "passive:splash", "passive:sifavir":
			for _, o := range qfAHNearby(g, e.Owner, t.X, t.Y, math.Max(2, a.Radius), false) {
				if o != t && (op != "passive:sifavir" || o.Flies()) {
					g.abHurt(e.Owner, e.ID, o, a.Dmg)
				}
			}
		case "passive:poison", "passive:oil":
			qfAHDot(g, e, t, a.Dmg, a.Dur)
		case "passive:frost":
			g.abMods(t, &SFAbility{Spd: a.Dmg, Dur: a.Dur})
		case "passive:pillage":
			if t.T == EBuilding {
				g.P[e.Owner].Res[RGold] += a.Dmg
				g.P[e.Owner].Res[RWood] += a.Dmg
			}
		case "passive:mebotot":
			qfAHMark(g, t, "blackEnd", g.Time+a.Dur)
			qfAHMark(g, t, "blackCaster", float64(e.ID))
			qfAHMark(g, t, "blackUID", float64(e.U.ID))
			qfAHMark(g, t, "blackOwner", float64(e.Owner))
			g.abHurt(e.Owner, e.ID, t, a.Dmg)
		case "passive:incinerate":
			stacks := math.Min(5, qfAHValue(t, "incinerateStacks")+1)
			qfAHMark(g, t, "incinerateStacks", stacks)
			qfAHMark(g, t, "incinerateEnd", g.Time+a.Dur)
			qfAHMark(g, t, "incinerateCaster", float64(e.ID))
			g.abHurt(e.Owner, e.ID, t, a.Dmg*stacks*.35)
		case "passive:burosof":
			if int(hits)%int(a.Dmg) == 0 && qfAHValue(e, "splitGeneration") < 2 {
				o := qfAHSpawn(g, e, "tavern_lava", math.Max(1, e.Expire-g.Time))
				if o != nil {
					qfAHMark(g, o, "splitGeneration", qfAHValue(e, "splitGeneration")+1)
					qfAHMark(g, e, "splitGeneration", qfAHValue(e, "splitGeneration")+1)
				}
			}
		}
	}
}
func qfAHOnDeath(g *Game, e *Ent, by int) {
	if e == nil || e.U == nil {
		return
	}
	for _, d := range []struct{ mark, suffix string }{{"doom", "tavern_bidinet"}, {"black", "tavern_skeleton"}} {
		if qfAHValue(e, d.mark+"End") <= g.Time || !qfAHBio(e) || qfAHHero(e) {
			continue
		}
		source := g.byID[int(qfAHValue(e, d.mark+"Caster"))]
		if source == nil {
			u := GD.Units[int(qfAHValue(e, d.mark+"UID"))]
			if u != nil {
				source = &Ent{U: u, Owner: int(qfAHValue(e, d.mark+"Owner")), X: e.X, Y: e.Y}
			}
		}
		if source != nil {
			o := qfAHSpawn(g, source, d.suffix, 40)
			if o != nil {
				o.X, o.Y = e.X, e.Y
			}
		}
	}
	if a := qfAHHas(e, "passive:kogope"); a != nil {
		for _, o := range qfAHNearby(g, e.Owner, e.X, e.Y, a.Radius, false) {
			g.abHurt(e.Owner, e.ID, o, a.Dmg)
		}
	}
	if qfAHValue(e, "incinerateEnd") > g.Time {
		source := g.byID[int(qfAHValue(e, "incinerateCaster"))]
		if source != nil {
			for _, o := range qfAHNearby(g, source.Owner, e.X, e.Y, 2, false) {
				g.abHurt(source.Owner, source.ID, o, 50)
			}
		}
	}
	if id := int(qfAHValue(e, "devourID")); id != 0 {
		if o := g.byID[id]; o != nil && !o.Dead {
			o.StunT = 0
			qfAHMark(g, o, "devourBy", 0)
		}
	}
}
func qfAHTick(g *Game, dt float64) {

	entities := append([]*Ent(nil), g.Kuli...)
	for _, e := range entities {
		if e.Dead || e.St == nil || e.Owner < 0 {
			continue
		}
		badamaz := e.U != nil && strings.HasPrefix(e.U.FacKey, "fva_")
		if !badamaz {
			has := false
			if e.Ab != nil {
				for k := range e.Ab.Cool {
					if strings.HasPrefix(k, "qfAH:") {
						has = true
						break
					}
				}
			}
			if !has {
				continue
			}
		}
		if qfAHValue(e, "next") > g.Time {
			continue
		}
		last := qfAHValue(e, "last")
		delta := math.Min(.5, math.Max(.01, g.Time-last))
		qfAHMark(g, e, "next", g.Time+.25)
		qfAHMark(g, e, "last", g.Time)
		if end := qfAHValue(e, "militiaEnd"); end > 0 && end <= g.Time {
			f := sfUnitByID[e.U.ID].f
			qfAHForm(g, e, f.Key+"_peasant")
			qfAHMark(g, e, "militiaEnd", 0)
		}
		if end := qfAHValue(e, "hatch"); end > 0 && end <= g.Time {
			f := sfUnitByID[e.U.ID].f
			if qfAHForm(g, e, f.Key+"_flamebird") {
				e.HP = e.St.HP
			}
			qfAHMark(g, e, "hatch", 0)
		}
		if qfAHValue(e, "splitEnd") > 0 {
			qfAHUpdateSplit(g, e)
			continue
		}
		if qfAHValue(e, "dotEnd") > g.Time {
			before := e.HP
			g.abHurt(int(qfAHValue(e, "dotOwner")), int(qfAHValue(e, "dotSource")), e, qfAHValue(e, "dotDPS")*delta)
			if o := g.byID[int(qfAHValue(e, "drainTo"))]; o != nil && !o.Dead && math.Hypot(o.X-e.X, o.Y-e.Y) <= 8 {
				o.HP = math.Min(o.St.HP, o.HP+math.Max(0, before-e.HP))
			}
		}
		if e.Dead {
			continue
		}
		if qfAHValue(e, "silence") > g.Time || qfAHValue(e, "hexEnd") > g.Time {
			until := math.Max(qfAHValue(e, "silence"), qfAHValue(e, "hexEnd"))
			qfAHMute(g, e, until)
		} else {
			qfAHUnmute(g, e)
		}
		if qfAHValue(e, "lightningEnd") > g.Time {
			for _, o := range qfAHNearby(g, e.Owner, e.X, e.Y, 2, false) {
				g.abHurt(e.Owner, int(qfAHValue(e, "lightningSource")), o, qfAHValue(e, "lightningDPS")*delta)
			}
		}
		if qfAHValue(e, "devourEnd") > g.Time {
			if o := g.byID[int(qfAHValue(e, "devourID"))]; o != nil && !o.Dead {
				o.X, o.Y = e.X+.35, e.Y+.35
				o.StunT = g.Time + .5
				g.abHurt(e.Owner, e.ID, o, qfAHValue(e, "devourDPS")*delta)
			}
		}
		if qfAHValue(e, "fieldEnd") > g.Time {
			qfAHField(g, e, delta)
		}
		if qfAHValue(e, "voodooEnd") > g.Time {
			for _, o := range qfAHNearby(g, e.Owner, e.X, e.Y, 5, true) {
				if o != e {
					qfAHInvulnerable(g, o, .4)
				}
			}
		}
		if e.Ab != nil && e.Ab.Illu {
			e.Ab.Energy = 0
			continue
		}
		for _, a := range abList(e) {
			op := qfAHOps[a.Key]
			switch op {
			case "passive:regen":
				e.HP = math.Min(e.St.HP, e.HP+a.Dmg*delta)
			case "passive:engineering":
				g.abMods(e, &SFAbility{Mul: a.Dmg, Spd: a.Dmg, Dur: .4})
			case "passive:resistance":
				if e.Ab == nil || e.Ab.TakenT <= g.Time || e.Ab.TakenMul > a.Dmg {
					g.abMods(e, &SFAbility{Taken: a.Dmg, Dur: .4})
				}
			case "passive:resistant_skin":
				if e.StunT > g.Time+2 {
					e.StunT = g.Time + 2
				}
			case "passive:invisible":
				if e.Ord != OAttack && e.Anim != 2 {
					g.abSt(e).HideT = g.Time + .4
				}
			case "passive:detection":
				if qfAHValue(e, "revealNext") <= g.Time {
					g.ab.reveals = append(g.ab.reveals, abReveal{Owner: e.Owner, X: e.X, Y: e.Y, Rad: a.Dmg, T1: g.Time + 1.2})
					qfAHMark(g, e, "revealNext", g.Time+1)
				}
			case "passive:heal_aura", "passive:mana_aura", "passive:armor_aura", "passive:attack_aura", "passive:endurance_aura":
				for _, o := range qfAHNearby(g, e.Owner, e.X, e.Y, a.Radius, true) {
					switch op {
					case "passive:heal_aura":
						o.HP = math.Min(o.St.HP, o.HP+a.Dmg*delta)
					case "passive:mana_aura":
						if len(abList(o)) > 0 {
							s := g.abSt(o)
							s.Energy = math.Min(abEMax, s.Energy+a.Dmg*delta)
						}
					case "passive:armor_aura":
						if o.Ab == nil || o.Ab.TakenT <= g.Time || o.Ab.TakenMul > a.Dmg {
							g.abMods(o, &SFAbility{Taken: a.Dmg, Dur: .4})
						}
					case "passive:attack_aura":
						if o.Ab == nil || o.Ab.AtkT <= g.Time || o.Ab.AtkMul < a.Dmg {
							g.abMods(o, &SFAbility{Mul: a.Dmg, Dur: .4})
						}
					case "passive:endurance_aura":
						if o.Ab == nil || o.Ab.SpdT <= g.Time || o.Ab.SpdMul < a.Dmg {
							g.abMods(o, &SFAbility{Spd: a.Dmg, Mul: 1.1, Dur: .4})
						}
					}
				}
			case "passive:trap":
				enemies := qfAHNearby(g, e.Owner, e.X, e.Y, a.Radius, false)
				if len(enemies) > 0 {
					for _, o := range enemies {
						o.StunT = math.Max(o.StunT, g.Time+a.Dur)
					}
					g.kill(e, e.Owner)
				}
			case "passive:flamebird", "passive:immolation", "passive:tornado":
				for _, o := range g.abEnemiesIn(g.P[e.Owner], e.X, e.Y, a.Radius, OnlyAll, op == "passive:tornado") {
					g.abHurt(e.Owner, e.ID, o, a.Dmg*delta)
					if op == "passive:tornado" && o.T == EUnit {
						g.abMods(o, &SFAbility{Spd: .4, Dur: .5})
					}
				}
				if op == "passive:flamebird" {
					e.HP -= 2 * delta
					if e.HP <= 0 {
						g.kill(e, e.Owner)
					}
				}
			case "passive:factory":
				if qfAHValue(e, "factoryNext") <= g.Time {
					qfAHSpawn(g, e, "tavern_sokevas", 25)
					qfAHMark(g, e, "factoryNext", g.Time+a.Dur)
				}
			}
		}
	}
}
func qfAHField(g *Game, e *Ent, delta float64) {
	x, y := qfAHValue(e, "fieldX"), qfAHValue(e, "fieldY")
	if qfAHValue(e, "fieldMove") > 0 {
		x, y = e.X, e.Y
	}
	r := qfAHValue(e, "fieldR")
	for _, o := range g.abEnemiesIn(g.P[e.Owner], x, y, r, OnlyAll, true) {
		g.abHurt(e.Owner, e.ID, o, qfAHValue(e, "fieldDPS")*delta)
		if o.T == EUnit {
			if v := qfAHValue(e, "fieldSlow"); v < 1 {
				g.abMods(o, &SFAbility{Spd: v, Dur: .4})
			}
			if v := qfAHValue(e, "fieldStun"); v > 0 {
				o.StunT = math.Max(o.StunT, g.Time+v)
			}
		}
	}
	if qfAHValue(e, "fieldFX") <= g.Time {
		g.abFXAdd(afxBeve, x, y, x, y, r, hexc(0xe5a35b), .5)
		qfAHMark(g, e, "fieldFX", g.Time+.5)
	}
}
func qfAHUpdateSplit(g *Game, e *Ent) {
	alive := []*Ent{}
	for _, key := range []string{"tavern_storm", "tavern_earth", "tavern_fire"} {
		if o := g.byID[int(qfAHValue(e, "split"+key))]; o != nil && !o.Dead {
			alive = append(alive, o)
		}
	}
	if len(alive) == 0 {
		e.In = 0
		qfAHMark(g, e, "splitEnd", 0)
		g.kill(e, e.Owner)
		return
	}
	if qfAHValue(e, "splitEnd") > g.Time {
		return
	}
	e.In = 0
	e.X, e.Y = alive[0].X, alive[0].Y
	sum := 0.0
	for _, o := range alive {
		sum += o.HP / o.St.HP
		g.removeQuiet(o)
	}
	e.HP = math.Max(1, e.St.HP*sum/3)
	qfAHMark(g, e, "splitEnd", 0)
}
