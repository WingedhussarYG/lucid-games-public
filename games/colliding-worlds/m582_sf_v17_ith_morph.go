package main

import (
	"math"
	"strings"
)

func init() {
	for _, d := range []struct {
		fac, base, alt, name string
		still                bool
	}{
		{"leonard", "subu_nukani", "subu_nukani_g", "항목", false},
		{"leonard", "subu_fomapo", "subu_malado", "항목", false},
		{"leonard", "subu_tank", "subu_tank_siege", "항목", true},
		{"leonard", "subu_semomot", "subu_semomot_defender", "항목", true},
		{"irkein", "irk_phase_relay", "irk_phase_relay_phase", "항목", true},
		{"irkein", "irk_watcher", "irk_watcher_siege", "항목", true},
	} {
		d := d
		sfAddUnits(d.fac, func(f *SFFaction) {
			base := f.byKey[d.base]
			if base == nil {
				return
			}
			alt := f.byKey[d.alt]
			if alt == nil {
				clone := *base
				clone.Key, clone.Name, clone.Line = d.alt, d.name, ""
				clone.Size = sfSizeOf(base)
				clone.Abilities = nil
				clone.ID = 0
				clone.U = nil
				alt = f.U(clone)
			}
			alt.Bld = NumBKinds
			ith17MorphOnly[d.alt] = true
			hp := base.HP
			if hp == 0 {
				hp = roleTmpls[base.Role].hp * abOr(base.Pow, 1)
			}
			alt.HP = hp
			tune := alt.Tune
			alt.Tune = func(u *UnitData) {
				if tune != nil {
					tune(u)
				}
				if d.still {
					u.Spd = 0
				}
				if d.alt == "subu_nukani_g" {
					u.Fly = false
					u.AA = 0
				}
				if d.alt == "subu_semomot_defender" {
					u.AA = 0
					u.Rng = 10
					u.MinR = 3
					u.Atk = 75
					u.Attacks = [][2]int{{clsPierce, 75}}
					u.Blast = 0
				}
				if d.alt == "irk_watcher_siege" {
					u.LOS *= 1.5
				}
			}
			if d.base == "subu_semomot" {
				prev := base.Tune
				base.Tune = func(u *UnitData) {
					if prev != nil {
						prev(u)
					}
					u.AA = 2
				}
			}

			for _, pair := range [][2]*SFUnit{{base, alt}, {alt, base}} {
				a := SFAbility{Key: "ith17_mode_" + pair[1].Key, Name: pair[1].Name + " 전환", Kind: AbCustom, Tgt: AtSelf, Cool: 1, Dur: 2, Unit: pair[1].Key, Age: pair[1].Age, Col: abcEMP, Desc: ""}
				ith17Set(pair[0].Key, a)
				sfAbCustom[a.Key] = ith17FreeMorph
				sfAbCustomAI[a.Key] = ith17MorphAI
			}
		})
	}
	sfAddUnits("kabilavanguard", func(f *SFFaction) {
		for _, pair := range [][2]string{{"kvg_kavilastrider", "kvg_vigaboz"}, {"kvg_kavilastrider2", "kvg_vigaboz"}, {"kvg_ribike", "kvg_donoze"}, {"kvg_barbstrider", "kvg_luguri"}, {"kvg_meranez", "kvg_dekudom"}, {"kvg_nabofez", "kvg_tomogeg"}, {"kvg_shalewing", "kvg_bombardwing"}, {"kvg_shalewing", "kvg_seduvag"}} {
			target := f.byKey[pair[1]]
			if target == nil {
				continue
			}
			a := SFAbility{Key: "ith17_evolve_" + pair[1], Name: target.Name + " 변태", Kind: AbCustom, Tgt: AtSelf, Cool: 1, Unit: pair[1], Age: target.Age, Col: abcKabilavanguard, Desc: ""}
			ith17Set(pair[0], a)
			sfAbCustom[a.Key] = ith17PaidMorph
			sfAbCustomAI[a.Key] = ith17MorphAI
			ith17MorphOnly[pair[1]] = true

			ith17MorphBuildings[pair[1]] = target.Bld
			target.Bld = NumBKinds
		}
	})
	for _, d := range []struct{ src, key, target, name string }{
		{"irk_sage_warden irk_shade_warden", "bavoru", "irk_bavoru", "부대"},
		{"irk_shade_warden", "shade_luminar", "irk_shade_luminar", "부대"},
	} {
		a := SFAbility{Key: d.key, Name: d.name, Kind: AbCustom, Tgt: AtSelf, Cool: 1, Dur: 8, Unit: d.target, Count: 2, Col: abcMind, Desc: ""}
		ith17Set(d.src, a)
		sfAbCustom[d.key] = ith17Merge
		sfAbCustomAI[d.key] = ith17MorphAI
	}
	sfAddUnits("irkein", func(f *SFFaction) {
		for _, k := range []string{"irk_bavoru", "irk_shade_luminar"} {
			if su := f.byKey[k]; su != nil {
				ith17MorphOnly[k] = true
				su.Bld = NumBKinds
			}
		}
	})
}

var ith17MorphBuildings = map[string]BKind{}

func ith17MorphTarget(e *Ent, a *SFAbility) *SFUnit {
	if e.U == nil {
		return nil
	}
	f := sfByKey[e.U.FacKey]
	if f == nil {
		return nil
	}
	return f.byKey[a.Unit]
}
func ith17FreeMorph(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	return ith17MorphStart(g, e, a, false)
}
func ith17PaidMorph(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	return ith17MorphStart(g, e, a, true)
}
func ith17MorphStart(g *Game, e *Ent, a *SFAbility, paid bool) bool {
	target := ith17MorphTarget(e, a)
	if target != nil && target.Line != "" {
		for _, l := range LinesFor(g.P[e.Owner].Civ) {
			if l.Key == "sf:"+target.Line {
				target = sfUnitByID[g.P[e.Owner].LineUnit(l)]
				break
			}
		}
	}
	if target == nil || target.U == nil || ith17State(e, ith17MorphDue) > g.Time {
		return false
	}
	if !target.U.Fly && !g.Map.Passable(int(e.X), int(e.Y), target.U.Cat == "ship") {
		return false
	}
	p := g.P[e.Owner]
	if p.Age < target.Age {
		return false
	}
	dur := a.Dur
	if dur <= 0 {
		dur = 2
	}
	if paid {
		bld := target.Bld
		if b, ok := ith17MorphBuildings[a.Unit]; ok {
			bld = b
		}
		if bld < NumBKinds && g.count(p.ID, func(b *Ent) bool { return b.T == EBuilding && b.BK == bld && b.Built }) == 0 {
			return false
		}
		if target.NeedTech && g.count(p.ID, func(b *Ent) bool { return b.T == EBuilding && b.BK == BTech && b.Built }) == 0 {
			return false
		}
		g.updatePop()
		if ith17Key(e) == ith17Grub && sfPopGive(target.U) == 0 && p.Pop >= p.PopCap {
			return false
		}
		cost := p.UnitCost(target.U)
		if ith17Key(e) != ith17Grub {
			c := p.UnitCost(e.U)
			cost = Cost{F: math.Max(0, cost.F-c.F), W: math.Max(0, cost.W-c.W), G: math.Max(0, cost.G-c.G), S: math.Max(0, cost.S-c.S)}
		}
		if !p.Pay(cost) {
			return false
		}
		dur = math.Max(1, p.TrainTime(target.U, bld))
	}
	dur = r24zMorphDur(p, a, target, dur)
	s := ith17St(g, e)
	s.Cool[ith17MorphUID] = float64(target.ID)
	s.Cool[ith17MorphDue] = g.Time + dur
	e.StunT = math.Max(e.StunT, g.Time+dur)
	e.Ord, e.Tgt, e.Path, e.Moving = OIdle, 0, nil, false
	g.abFXAdd(afxPulse, e.X, e.Y, e.X, e.Y, 1, a.Col, dur)
	g.updatePop()
	return true
}
func ith17FinishMorph(g *Game, e *Ent) {
	u := GD.Units[int(ith17State(e, ith17MorphUID))]
	if u == nil {
		return
	}

	hp := e.HP / math.Max(1, e.St.HP)
	sh := 0.0
	if e.St.Shield > 0 {
		sh = e.Shield / e.St.Shield
	}
	e.U = u
	e.St = entStats(g.P[e.Owner], e)
	e.HP = math.Max(1, e.St.HP*hp)
	e.Shield = e.St.Shield * sh
	delete(e.Ab.Cool, ith17MorphDue)
	delete(e.Ab.Cool, ith17MorphUID)
	e.Path = nil
	e.Ord = OIdle
	e.Moving = false

	e.Ab.Bur = burUp
	e.Ab.BurT = 0
	g.dirty = true
	g.ab.detT = 0
	g.updatePop()
}
func ith17Merge(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	var mate *Ent
	dist := 8.0
	for _, o := range g.Kuli {
		if o == e || o.Dead || o.Owner != e.Owner || o.In != 0 || o.StunT > g.Time {
			continue
		}
		k := ith17Key(o)
		if a.Key == "shade_luminar" && k != "irk_shade_warden" {
			continue
		}
		if a.Key == "bavoru" && k != "irk_sage_warden" && k != "irk_shade_warden" {
			continue
		}
		if d := math.Hypot(e.X-o.X, e.Y-o.Y); d < dist {
			mate, dist = o, d
		}
	}
	if mate == nil || !ith17MorphStart(g, e, a, false) {
		return false
	}
	e.HP = e.St.HP * (e.HP/e.St.HP + mate.HP/mate.St.HP) / 2
	e.Sel = e.Sel || mate.Sel
	g.removeQuiet(mate)
	g.updatePop()
	return true
}
func ith17PowerAt(g *Game, owner int, x, y float64) bool {
	for _, e := range g.Kuli {
		if !e.Dead && e.In == 0 && e.Owner == owner && e.StunT <= g.Time && ith17Key(e) == "irk_phase_relay_phase" && math.Hypot(e.X-x, e.Y-y) <= powerR {
			return true
		}
	}
	return false
}
func ith17MorphAI(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
	if a.Count == 2 {
		if e.Ab != nil && e.Ab.Energy > 30 {
			return false
		}
		return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
	}
	if ith17Key(e) == ith17Grub {
		choice := "kvg_kavilastrider"
		workers := g.count(p.ID, func(o *Ent) bool { return o.IsVillager() })
		if p.Pop >= p.PopCap-2 {
			choice = "kvg_nabofez"
		} else if workers < 14 {
			choice = "kvg_drone"
		} else if p.Age >= 1 && e.ID%2 == 0 {
			choice = "kvg_barbstrider"
		}
		if a.Unit != choice {
			return false
		}
		return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
	}
	if strings.HasPrefix(a.Key, "ith17_evolve_") {
		if e.ID%3 != 0 || p.Pop < 10 {
			return false
		}
		return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
	}
	ground, air := false, false
	for _, o := range g.Kuli {
		if !o.Dead && o.Owner >= 0 && p.Enemy(o.Owner) && o.T == EUnit && math.Hypot(e.X-o.X, e.Y-o.Y) < 11 {
			if o.Flies() {
				air = true
			} else {
				ground = true
			}
		}
	}
	want := false
	switch a.Unit {
	case "subu_nukani_g", "subu_semomot_defender", "subu_tank_siege", "subu_malado":
		want = ground && !air
	case "subu_nukani", "subu_semomot":
		want = air || !ground
	case "subu_tank", "subu_fomapo":
		want = !ground
	case "irk_watcher_siege":
		want = e.Stand
	case "irk_watcher":
		want = e.Ord == OMove || e.Ord == OAttackMove
	case "irk_phase_relay_phase":
		for _, b := range g.Kuli {
			if !b.Dead && b.Owner == p.ID && b.T == EBuilding && b.Built && powerNeedK(b.BK) && math.Hypot(b.CX()-e.X, b.CY()-e.Y) < powerR && !g.sfPowered(b) {
				want = true
				break
			}
		}
	case "irk_phase_relay":
		want = e.Ord == OMove || e.Ord == OAttackMove
	}
	return want && g.CmdAbility(e, a.Key, e.X, e.Y, nil)
}
