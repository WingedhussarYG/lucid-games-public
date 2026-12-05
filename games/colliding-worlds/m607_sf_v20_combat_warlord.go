package main

import "math"

const v20WeaponCrate = "subu_v20_weapon_crate"

func init() {
	for _, d := range []struct {
		key, name string
		choice    int
	}{
		{"v20_memu_rifle", "부대", 1}, {"v20_memu_flame", "부대", 2}, {"v20_memu_rocket", "부대", 3},
	} {
		a := v20CombatAbility(d.key, d.name, "항목", AbCustom, AtSelf, 2, 0)
		a.Count = d.choice
		a.Desc = ""
		v20CombatBind("subu_sovepub", a)
		sfAbCustom[a.Key] = v20CombatVellenCast
		sfAbCustomAI[a.Key] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
			if ith17State(e, "_v20_memu_weapon") > 0 {
				return false
			}
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
	}
	for _, d := range []struct{ from, to, name string }{{"subu_laborer", "subu_sovepub", "항목"}, {"subu_sovepub", "subu_laborer", "항목"}} {
		a := v20CombatAbility("v20_dominion_mode_"+d.to, d.name, "항목", AbCustom, AtSelf, 5, 0)
		a.Unit, a.Dur = d.to, 1
		a.Desc = ""
		v20CombatBind(d.from, a)
		sfAbCustom[a.Key] = ith17FreeMorph
		delete(sfAbCustomAI, a.Key)
	}
	a := v20CombatAbility("v20_royal_rank", "항목", "항목", AbCustom, AtSelf, 0, 0)
	a.Passive = true
	a.Desc = ""
	v20CombatBind("subu_aegis subu_zigopa subu_girulek subu_pederim subu_vonoma subu_pride", a)
	for _, d := range []struct {
		unit, name string
		bld        BKind
	}{
		{"subu_dumono", "항목", BBarracks}, {"subu_fomapo", "항목", BStable}, {"subu_malado", "항목", BStable}, {"subu_roposem", "항목", BStable},
	} {
		a := v20CombatAbility("v20_galleon_"+d.unit, d.name, "항목", AbCustom, AtSelf, 1, 0)
		a.Unit, a.Count = d.unit, int(d.bld)
		a.Desc = ""
		v20CombatBind("subu_galleon", a)
		sfAbCustom[a.Key] = v20CombatVellenCast
		sfAbCustomAI[a.Key] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
	}
	sfExtraUnits["leonard"] = append(sfExtraUnits["leonard"], func(f *SFFaction) {
		f.U(SFUnit{Key: v20WeaponCrate, Name: "항목", Role: RScout, Bld: NumBKinds, HP: 25, H: .35, Tune: ith17Still, Src: "coop", Desc: ""})
		ith17MorphOnly[v20WeaponCrate] = true
		if u := f.byKey["subu_galleon"]; u != nil {
			u.Note = ""
		}
	})
}

func v20CombatVellenCast(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if a.Unit != "" {
		return v20CombatQueue(g, e, a.Unit, BKind(a.Count))
	}
	s := ith17St(g, e)
	if int(s.Cool["_v20_memu_weapon"]) == a.Count || !g.P[e.Owner].Pay(Cost{W: 125}) {
		return false
	}
	s.Cool["_v20_memu_weapon"] = float64(a.Count)
	v20CombatVellenTick(g, e, 0)
	return true
}

func v20CombatQueue(g *Game, e *Ent, key string, bld BKind) bool {
	f := sfByKey[e.U.FacKey]
	if f == nil {
		return false
	}
	u := f.byKey[key]
	p := g.P[e.Owner]
	s := ith17St(g, e)
	g.updatePop()
	if u == nil || p.Age < u.Age || s.Cool["_v20_train_due"] > 0 || p.Pop >= p.PopCap || !p.Pay(p.UnitCost(u.U)) {
		return false
	}
	s.Cool["_v20_train_due"] = g.Time + math.Max(1, p.TrainTime(u.U, bld))
	s.Cool["_v20_train_owner"], s.Cool["_v20_train_uid"] = float64(e.Owner+1), float64(u.ID)
	return true
}

func v20CombatVellenHit(g *Game, e, t *Ent, dmg float64) {
	if abFind(e, "v20_royal_rank") == nil || t.T != EUnit || t.Ab != nil && t.Ab.Illu {
		return
	}
	dmg = math.Min(dmg, math.Max(0, t.HP+dmg))
	s := ith17St(g, e)
	before := e.St.HP
	s.Cool["_v20_royal_xp"] = math.Min(900, s.Cool["_v20_royal_xp"]+dmg)
	e.St = v20CombatPermanentStats(g.P[e.Owner], e, entStats(g.P[e.Owner], e))
	e.HP = math.Min(e.St.HP, e.HP+math.Max(0, e.St.HP-before))
}

func v20CombatVellenDeath(g *Game, e *Ent) {
	weapon := ith17State(e, "_v20_memu_weapon")
	if weapon <= 0 || ith17Key(e) != "subu_sovepub" && ith17Key(e) != "subu_laborer" || e.Ab != nil && e.Ab.Illu {
		return
	}
	u := g.SpawnUnit(e.Owner, sfByKey["leonard"].ID(v20WeaponCrate), e.X, e.Y)
	if u == nil {
		return
	}
	s := ith17St(g, u)
	s.Cool["_v20_memu_weapon"], s.Cool["_v20_weapon_owner"] = weapon, float64(e.Owner+1)
	s.Cool["_ith17_spawn_parent"] = float64(e.ID)
	u.Expire = g.Time + 60
}

func v20CombatVellenTick(g *Game, e *Ent, dt float64) {
	key := ith17Key(e)
	if key == "subu_sovepub" {
		e.St = v20CombatPermanentStats(g.P[e.Owner], e, entStats(g.P[e.Owner], e))
		u := *sfUnitByID[e.U.ID].U
		switch int(ith17State(e, "_v20_memu_weapon")) {
		case 2:
			u.AA, u.Proj = 0, 10
		case 3:
			u.AA, u.Proj = 1, 7
		}
		e.U = &u
	}
	if abFind(e, "v20_royal_rank") != nil {
		e.St = v20CombatPermanentStats(g.P[e.Owner], e, entStats(g.P[e.Owner], e))
		if ith17State(e, "_v20_royal_xp") >= 900 {
			e.Cool = math.Max(0, e.Cool-.25*dt)
		}
	}
	if key != v20WeaponCrate {
		return
	}
	owner := int(ith17State(e, "_v20_weapon_owner")) - 1
	for _, o := range g.Kuli {
		if !o.Dead && o.Owner == owner && o.In == 0 && ith17Key(o) == "subu_sovepub" && ith17State(o, "_v20_memu_weapon") == 0 && math.Hypot(o.X-e.X, o.Y-e.Y) <= 2 {
			ith17St(g, o).Cool["_v20_memu_weapon"] = ith17State(e, "_v20_memu_weapon")
			g.removeQuiet(e)
			v20CombatVellenTick(g, o, 0)
			return
		}
	}
}
