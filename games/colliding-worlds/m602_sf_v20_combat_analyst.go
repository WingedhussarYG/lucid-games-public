package main

import (
	"math"
	"strconv"
	"strings"
)

const v20Vovised = "kvg_v20_vovised"

func v20CombatVefe(e *Ent) bool {
	k := ith17Key(e)
	return strings.HasPrefix(k, "kvg_mecha_") && k != "kvg_mecha_drone" && k != "kvg_mecha_tomogeg"
}

func v20CombatVefeSetup() {
	units := "kvg_mecha_fise kvg_mecha_bane kvg_mecha_mafedo kvg_mecha_luguri kvg_mecha_rumemon kvg_mecha_boferi kvg_mecha_meranez kvg_mecha_lamabi kvg_mecha_ribike_v20 kvg_mecha_fapitil_v20"
	a := v20CombatAbility("v20_fabosin", "항목", "항목", AbCustom, AtSelf, 0, 0)
	a.Passive, a.Energy = true, 1
	a.Desc = ""
	v20CombatBind(units, a)
	for _, d := range []struct{ key, name, desc string }{
		{"v20_stet_speed", "부대", ""},
		{"v20_stet_heal", "부대", ""},
		{"v20_stet_energy", "부대", ""},
		{"v20_stet_deploy", "부대", ""},
	} {
		a := v20CombatAbility(d.key, d.name, "항목", AbCustom, AtSelf, 1, 0)
		if d.key == "v20_stet_deploy" {
			a.Tgt, a.Range, a.Cool = AtGround, 7, 20
		}
		a.Desc = d.desc
		v20CombatBind("kvg_kese "+v20Vovised, a)
		sfAbCustom[a.Key] = v20CombatVefeCast
		if d.key != "v20_stet_deploy" {
			delete(sfAbCustomAI, a.Key)
		}
	}
	for _, d := range []struct {
		units, key, name                       string
		kind, target                           int
		energy, cool, rng, damage, radius, dur float64
	}{
		{"kvg_kese", "v20_bupade", "부대", AbBlast, AtGround, 25, 20, 8, 100, 2.5, 0},
		{"kvg_kese", "v20_stet_overcharge", "부대", AbCustom, AtAlly, 25, 30, 8, 0, 0, 10},
		{"kvg_kese", "v20_stet_transport", "부대", AbCustom, AtAlly, 50, 40, 999, 0, 3, 0},
		{"kvg_kese", "v20_super_kese", "부대", AbCustom, AtSelf, 0, 1, 0, 0, 0, 0},
		{"kvg_mecha_mafedo", "v20_vefe_missiles", "부대", AbBolt, AtEnemy, 15, 5, 8, 70, 0, 0},
		{"kvg_mecha_luguri", "v20_focus_algorithm", "부대", AbBuff, AtSelf, 25, 20, 0, 0, 0, 10},
		{"kvg_mecha_luguri", "v20_terror_tunnel", "부대", AbCustom, AtGround, 25, 20, 6, 70, 1.5, 0},
		{"kvg_mecha_rumemon", "v20_kunefu_away", "부대", AbCustom, AtGround, 50, 20, 6, 0, 0, 30},
		{"kvg_mecha_rumemon", "v20_katu", "부대", AbCustom, AtAlly, 25, 20, 7, 0, 0, 10},
		{"kvg_mecha_rumemon", "v20_ribike_infest", "부대", AbCustom, AtGround, 50, 25, 8, 0, 0, 10},
		{"kvg_mecha_boferi", "v20_mechanical_absorb", "부대", AbCustom, AtSelf, 20, 15, 0, 25, 3, 0},
		{"kvg_mecha_meranez", "v20_zuginib", "부대", AbCustom, AtEnemy, 25, 20, 8, 0, 0, 10},
		{"kvg_mecha_lamabi", "v20_bodamif", "부대", AbBolt, AtEnemy, 50, 25, 10, 300, 0, 0},
		{"kvg_mecha_lamabi", "v20_gavimob", "부대", AbCustom, AtGround, 40, 25, 8, 0, 0, 25},
	} {
		a := v20CombatAbility(d.key, d.name, "항목", d.kind, d.target, d.cool, d.rng)
		a.Energy, a.Dmg, a.Radius, a.Dur = d.energy, d.damage, d.radius, d.dur
		switch d.key {
		case "v20_vefe_missiles":
			a.Only = OnlyAir
		case "v20_focus_algorithm":
			a.Mul = 1.5
		case "v20_super_kese":
			a.Desc = ""
		case "v20_stet_overcharge":
			a.Desc = ""
		case "v20_stet_transport":
			a.Desc = ""
		case "v20_kunefu_away":
			a.Desc = ""
		case "v20_katu":
			a.Desc = ""
		case "v20_ribike_infest":
			a.Desc = ""
		case "v20_mechanical_absorb":
			a.Desc = ""
		case "v20_zuginib":
			a.Desc = ""
		case "v20_gavimob":
			a.Desc = ""
		}
		v20CombatBind(d.units, a)
		if d.kind == AbCustom {
			sfAbCustom[d.key] = v20CombatVefeCast
		}
	}
	for i := range g7Abil["kvg_mecha_lamabi"] {
		if g7Abil["kvg_mecha_lamabi"][i].Key == "v20_mecha_brood" {
			g7Abil["kvg_mecha_lamabi"][i].Energy = 15
		}
	}
	sfAddBurrower("kvg_mecha_luguri", SFDig{MustAttack: true, Cast: true})
	sfExtraUnits["kabilavanguard"] = append(sfExtraUnits["kabilavanguard"], func(f *SFFaction) {
		f.U(SFUnit{Key: v20Vovised, Name: "항목", Role: RScout, Bld: NumBKinds, HP: 150, H: .6, Fly: true, Alt: 1, Tune: ith17Still, Src: "coop", Note: "", Desc: ""})
		publicRegisterUnit(f, 567502500, "kvg_mecha_ribike_v20", "")
		publicRegisterUnit(f, 932875406, "kvg_mecha_fapitil_v20", "")
		ith17MorphOnly[v20Vovised], ith17MorphOnly["kvg_mecha_ribike_v20"] = true, true
		ith17MorphOnly["kvg_mecha_fapitil_v20"] = true
	})
}

func v20CombatVefeCast(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	s := ith17St(g, e)
	switch a.Key {
	case "v20_stet_speed", "v20_stet_heal", "v20_stet_energy":
		mode := map[string]float64{"v20_stet_speed": 1, "v20_stet_heal": 2, "v20_stet_energy": 3}[a.Key]
		for _, o := range g.Kuli {
			if !o.Dead && o.Owner == e.Owner && (ith17Key(o) == "kvg_kese" || ith17Key(o) == v20Vovised) {
				ith17St(g, o).Cool["_v20_stet_mode"] = mode
			}
		}
	case "v20_stet_deploy":
		g.updatePop()
		p := g.P[e.Owner]
		if v20CombatUnitCount(g, e.Owner, v20Vovised) >= 8 || p.Pop >= p.PopCap || !g.Map.Passable(int(x), int(y), false) || !p.Pay(Cost{W: 75, G: 50}) {
			return false
		}
		o := g.SpawnUnit(e.Owner, sfByKey["kabilavanguard"].ID(v20Vovised), x, y)
		ith17St(g, o).Cool["_v20_stet_mode"] = v20CombatStetMode(e)
		g.updatePop()
	case "v20_stet_overcharge":
		if t == nil || t.Owner != e.Owner || ith17Key(t) != v20Vovised {
			return false
		}
		ith17St(g, t).Cool["_v20_stet_overcharge"] = g.Time + 10
	case "v20_stet_transport":
		if t == nil || t.Owner != e.Owner || ith17Key(t) != v20Vovised || t.StunT > g.Time {
			return false
		}
		ox, oy := e.X, e.Y
		px, py, ok := g.Map.FreeNear(int(t.X), int(t.Y), false)
		if !ok {
			return false
		}
		e.X, e.Y, e.Ord, e.Path = float64(px)+.5, float64(py)+.5, OIdle, nil
		g.abApply(e, &SFAbility{Kind: AbRecall, Radius: 3}, ox, oy, nil, abcMind)
	case "v20_super_kese":
		if s.Cool["_v20_super_kese"] > 0 || !g.P[e.Owner].Pay(Cost{W: 200, G: 200}) {
			return false
		}
		s.Cool["_v20_super_kese"] = 1
	case "v20_kunefu_away":
		return v20CombatSpawn(g, e, "kvg_mecha_ribike_v20", 2, x, y, 30) > 0
	case "v20_gavimob":
		return v20CombatSpawn(g, e, "kvg_mecha_fapitil_v20", 2, x, y, 25) > 0
	case "v20_katu":
		if t == nil || t == e {
			return false
		}
		ith17St(g, t).Cool["_v20_katu_end"] = g.Time + 10
	case "v20_ribike_infest":
		t = ith17FindAt(g, x, y, func(o *Ent) bool { return o.T == EBuilding && o.Owner >= 0 && g.P[e.Owner].Enemy(o.Owner) })
		if t == nil {
			return false
		}
		t.BurnT, t.BurnDPS, t.BurnBy = 10, 8, e.Owner
		v20CombatSpawn(g, e, "kvg_mecha_ribike_v20", 2, x, y, 30)
	case "v20_zuginib":
		if t == nil || t.Flies() {
			return false
		}
		t.BurnT, t.BurnDPS, t.BurnBy = 10, 10, e.Owner
	case "v20_mechanical_absorb":
		for _, o := range g.abEnemiesIn(g.P[e.Owner], e.X, e.Y, 3, OnlyMech, false) {
			before := o.HP
			g.abHurt(e.Owner, e.ID, o, 25)
			e.HP = math.Min(e.St.HP, e.HP+math.Max(0, math.Min(25, before-math.Max(0, o.HP))))
		}
	case "v20_terror_tunnel":
		ox, oy := e.X, e.Y
		b := *a
		b.Kind = AbBlink
		if !g.abApply(e, &b, x, y, nil, abcKabilavanguard) {
			return false
		}
		for _, o := range g.abEnemiesIn(g.P[e.Owner], (ox+e.X)/2, (oy+e.Y)/2, math.Hypot(e.X-ox, e.Y-oy)/2+1.5, OnlyAll, false) {
			if !o.Flies() {
				g.abHurt(e.Owner, e.ID, o, 70)
			}
		}
	default:
		return false
	}
	return true
}

func v20CombatStetMode(e *Ent) float64 {
	if mode := ith17State(e, "_v20_stet_mode"); mode > 0 {
		return mode
	}
	return 3
}
func v20CombatUnitCount(g *Game, owner int, key string) int {
	n := 0
	for _, e := range g.Kuli {
		if !e.Dead && e.Owner == owner && ith17Key(e) == key {
			n++
		}
	}
	return n
}

func v20CombatVefeHit(g *Game, e, t *Ent, dmg float64) {
	if (ith17Key(t) == "kvg_mecha_fise" || ith17Key(t) == "kvg_mecha_bane") && t.Ab != nil && t.Ab.Energy >= 2 {
		t.Ab.Energy = math.Max(0, t.Ab.Energy-math.Max(2, dmg*.1))
	}
}

func v20CombatVefeTick(g *Game, e *Ent, dt float64) {
	key := ith17Key(e)
	if v20CombatVefe(e) {
		base := *entStats(g.P[e.Owner], e)
		s := ith17St(g, e)
		if s.Energy >= 2 {
			mul := 1.25
			if key == "kvg_mecha_bane" {
				mul = 1 + s.Energy/200
			}
			base.Atk *= mul
			base.Attacks = map[int]float64{}
			for k, v := range entStats(g.P[e.Owner], e).Attacks {
				base.Attacks[k] = v * mul
			}
			if key == "kvg_mecha_fise" {
				e.Cool = math.Max(0, e.Cool-dt*.5)
				g.abMods(e, &SFAbility{Dur: .2, Taken: .65})
			}
			if key == "kvg_mecha_bane" {
				g.abMods(e, &SFAbility{Dur: .2, Taken: .5})
			}
		}
		e.St = &base
	}
	if ith17State(e, "_v20_katu_end") > g.Time {
		e.HP = math.Min(e.St.HP, e.HP+5*dt)
		s := ith17St(g, e)
		s.Energy = math.Min(abEMax, s.Energy+5*dt)
		for _, a := range abList(e) {
			if !a.Passive && s.Cool[a.Key] > g.Time {
				s.Cool[a.Key] = math.Max(g.Time, s.Cool[a.Key]-.25*dt)
			}
		}
	}
	if key != "kvg_kese" && key != v20Vovised {
		return
	}
	radius := 7.0
	if key == "kvg_kese" && ith17State(e, "_v20_super_kese") > 0 {
		radius = 9
		e.St = v20CombatPermanentStats(g.P[e.Owner], e, entStats(g.P[e.Owner], e))
		e.HP = math.Min(e.St.HP, e.HP+4*dt)
		for _, a := range abList(e) {
			if !a.Passive && e.Ab.Cool[a.Key] > g.Time {
				e.Ab.Cool[a.Key] = math.Max(g.Time, e.Ab.Cool[a.Key]-.25*dt)
			}
		}
	}
	mode, factor := v20CombatStetMode(e), 1.0
	stamp, strength := "_v20_stet_tick_"+strconv.Itoa(int(mode)), "_v20_stet_strength_"+strconv.Itoa(int(mode))
	if ith17State(e, "_v20_stet_overcharge") > g.Time {
		factor = 2
	}
	for _, o := range g.Kuli {
		if o.Dead || o.T != EUnit || o.In != 0 || o.Owner < 0 || !g.Allied(e.Owner, o.Owner) || math.Hypot(e.X-o.X, e.Y-o.Y) > radius {
			continue
		}
		s := ith17St(g, o)
		previous := 0.0
		if s.Cool[stamp] == g.Time {
			previous = s.Cool[strength]
		}
		if factor <= previous {
			continue
		}
		s.Cool[stamp], s.Cool[strength] = g.Time, factor
		delta := factor - previous
		switch mode {
		case 1:
			if s.SpdT <= g.Time || s.SpdMul <= 1+.5*factor {
				g.abMods(o, &SFAbility{Dur: .5, Spd: 1 + .5*factor})
			}
		case 2:
			o.HP = math.Min(o.St.HP, o.HP+4*delta*dt)
		case 3:
			s.Energy = math.Min(abEMax, s.Energy+6*delta*dt)
		}
	}
	for k, count := range e.Ab.Cool {
		if !strings.HasPrefix(k, "_v20_remnant_") || count < 2 {
			continue
		}
		id, err := strconv.Atoi(strings.TrimPrefix(k, "_v20_remnant_"))
		if err != nil || sfUnitByID[id] == nil {
			continue
		}
		if v20CombatSpawn(g, e, sfUnitByID[id].Key, 1, e.X+2, e.Y, 0) > 0 {
			e.Ab.Cool[k] -= 2
		}
	}
}

func v20CombatVefeDeath(g *Game, e *Ent) {
	if !v20CombatVefe(e) || e.Ab != nil && e.Ab.Illu || e.Expire > 0 {
		return
	}
	if ith17Key(e) == "kvg_mecha_rumemon" && e.Ab != nil && e.Ab.Energy >= 50 {
		v20CombatSpawn(g, e, "kvg_mecha_ribike_v20", 2, e.X, e.Y, 30)
	}
	for _, o := range g.Kuli {
		if !o.Dead && o.Owner == e.Owner && (ith17Key(o) == "kvg_kese" || ith17Key(o) == v20Vovised) && math.Hypot(e.X-o.X, e.Y-o.Y) <= 7 {
			ith17St(g, o).Cool["_v20_remnant_"+strconv.Itoa(e.U.ID)]++
			break
		}
	}
}
