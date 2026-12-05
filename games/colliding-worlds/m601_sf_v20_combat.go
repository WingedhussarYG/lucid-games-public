package main

import (
	"math"
	"strings"
)

func v20CombatAbility(key, name, source string, kind, target int, cool, rng float64) SFAbility {
	return SFAbility{Key: key, Name: name, Orig: name + " — " + source, Kind: kind, Tgt: target, Cool: cool, Range: rng, Col: abcGold, Est: true}
}

func v20CombatBind(keys string, a SFAbility) {
	v17OtherAdd(keys, a)
	if a.Kind == AbCustom && !a.Passive {
		sfAbCustom[a.Key] = v20CombatCast
		sfAbCustomAI[a.Key] = v20CombatAI
	}
}

func init() {
	a := v20CombatAbility("v20_flamebird", "항목", "항목", AbCustom, AtGround, 45, 10)
	a.Dmg, a.Radius, a.Dur, a.Bld = 280, 2.5, 1.2, true
	a.Desc = ""
	v20CombatBind("cfw_tipilo", a)
	a = v20CombatAbility("v20_condor_mac", "항목", "항목", AbCustom, AtGround, 60, 11)
	a.Dmg, a.Radius, a.Dur, a.Bld = 420, 1.8, 2, true
	a.Desc = ""
	v20CombatBind("cfw_condor", a)
	a = v20CombatAbility("v20_canister", "항목", "항목", AbBlast, AtGround, 25, 7)
	a.Dmg, a.Radius, a.Only, a.ReqTech = 90, 2, OnlyBio, 79621
	a.Desc = ""
	v20CombatBind("cfw_scorpion", a)
	a = v20CombatAbility("v20_field_repair", "항목", "항목", AbCustom, AtGround, 12, 4)
	a.Dmg = 100
	a.Desc = ""
	v20CombatBind("cfw_cyclops cfw_mileres", a)
	a = v20CombatAbility("v20_elephant_lineman", "항목", "항목", AbCustom, AtSelf, 1, 0)
	a.Desc = ""
	v20CombatBind("cfw_crawlbase", a)
	a = v20CombatAbility("v20_cryo_weapon", "항목", "항목", AbCustom, AtSelf, 0, 0)
	a.Passive = true
	a.Desc = ""
	v20CombatBind("cfw_bison cfw_botitol cfw_tenisun", a)
	a = v20CombatAbility("v20_cryo_burst", "항목", "항목", AbCustom, AtSelf, 30, 0)
	a.Radius = 4
	a.Desc = ""
	v20CombatBind("cfw_bison", a)
	a = v20CombatAbility("v20_seismic", "항목", "항목", AbCustom, AtGround, 30, 8)
	a.Radius, a.Dmg = 2.5, 40
	a.Desc = ""
	v20CombatBind("cfw_tenisun", a)

	a = v20CombatAbility("v20_blightform_infect", "항목", "항목", AbCustom, AtEnemy, 4, 1.5)
	a.Desc = ""
	v20CombatBind("mut_pod_infector mut_infester mut_seeder", a)
	a = v20CombatAbility("spawn_infection", "항목", "항목", AbCustom, AtGround, 25, 6)
	a.Desc = ""
	v20CombatBind("mut_spawner", a)
	a = v20CombatAbility("v20_blightform_burst", "항목", "항목", AbCustom, AtSelf, 0, 0)
	a.Passive = true
	a.Desc = ""
	v20CombatBind("mut_burster", a)
	a = v20CombatAbility("v20_sugasa", "항목", "항목", AbCustom, AtSelf, 0, 0)
	a.Passive, a.Radius = true, 5
	a.Desc = ""
	v20CombatBind("mut_stitchbrute", a)
	a = v20CombatAbility("v20_ffr_infusion", "항목", "항목", AbStorm, AtGround, 30, 6)
	a.Dmg, a.Dur, a.Radius, a.Spd = 120, 15, 3, .65
	a.Desc = ""
	v20CombatBind("hxf_sulimi hxf_nidoson", a)
	a = v20CombatAbility("v20_infusion_weapon", "항목", "항목", AbCustom, AtSelf, 0, 0)
	a.Passive = true
	a.Desc = ""
	v20CombatBind("hxf_grenadier hxf_tizorak", a)
	a = v20CombatAbility("v20_designator", "항목", "항목", AbCustom, AtEnemy, 20, 10)
	a.Dur = 10
	a.Desc = ""
	v20CombatBind("hxf_rulufo", a)
	a = v20CombatAbility("v20_repair_drone", "항목", "항목", AbCustom, AtSelf, 0, 0)
	a.Passive = true
	a.Desc = ""
	v20CombatBind("hxf_rulufo", a)
	a = v20CombatAbility("v20_attach", "항목", "항목", AbCustom, AtAlly, 1, 2)
	a.Desc = ""
	v20CombatBind("hxf_pedotil", a)
	a = v20CombatAbility("v20_taunt", "항목", "항목", AbCustom, AtSelf, 25, 0)
	a.Radius, a.Dur = 5, 5
	a.Desc = ""
	v20CombatBind("hxf_mizilin", a)
	a = v20CombatAbility("v20_siphon", "항목", "항목", AbCustom, AtSelf, 0, 0)
	a.Passive = true
	a.Desc = ""
	v20CombatBind("hxf_mizilin", a)
	a = v20CombatAbility("v20_goblin_heal", "항목", "항목", AbHeal, AtSelf, 30, 0)
	a.Radius, a.Dmg = 4, 90
	v20CombatBind("hxf_goblin", a)
	a = v20CombatAbility("v20_methane", "항목", "항목", AbCustom, AtSelf, 0, 0)
	a.Passive, a.Radius = true, 4
	a.Desc = ""
	v20CombatBind("hxf_vatopap", a)
	for _, fac := range []string{"columbia", "exilefleet", "blightform"} {
		sfExtraUnits[fac] = append(sfExtraUnits[fac], v20CombatFfrSetup)
	}
	sfTickHooks = append(sfTickHooks, v20CombatTick)
}

func v20CombatFfrSetup(f *SFFaction) {
	for _, u := range f.Units {
		switch u.Key {
		case "cfw_crawlbase":
			u.Note = strings.ReplaceAll(u.Note, "생산 기능 생략", "해병 현장 생산 구현")
		case "cfw_condor":
			u.Desc = ""
		case "hxf_nidoson":
			u.Fly, u.Hover = true, false
		case "hxf_vatopap":
			u.Role, u.Blast = RLightVeh, 0
			u.Desc = ""
			u.Tune = func(d *UnitData) { d.Atk, d.Blast, d.Attacks = 0, 0, nil }
		case "hxf_pedotil":
			u.Desc = ""
		}
	}
}

func v20CombatFieldAccept(key string, e *Ent) bool {
	switch key {
	case "v20_ffr_infusion", "v20_finegi_pool", "v20_oil_spill", "v20_scorching_breath":
		return !e.Flies()
	}
	return true
}

func v20CombatInfectOK(e, t *Ent) bool {
	if t == nil || t.T != EUnit || t.Dead || t.In != 0 || abBig(t) {
		return false
	}
	switch ith17Key(e) {
	case "mut_pod_infector":
		return abOnlyOK(OnlyBio, t)
	case "mut_infester":
		return abMech(t) && !t.Flies() && !t.IsShip()
	case "mut_seeder":
		return t.Flies()
	}
	return false
}

func v20CombatCast(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	s := ith17St(g, e)
	switch a.Key {
	case "v20_flamebird", "v20_condor_mac", "v20_demolition", "v20_sitoti_laser":
		if s.Cool["_v20_cast_due"] > 0 {
			return false
		}
		s.Cool["_v20_cast_due"], s.Cool["_v20_cast_x"], s.Cool["_v20_cast_y"] = g.Time+a.Dur, x, y
		s.Cool["_v20_cast_damage"], s.Cool["_v20_cast_radius"] = a.Dmg, a.Radius
		s.Cool["_v20_cast_target"] = 0
		if t != nil {
			s.Cool["_v20_cast_target"] = float64(t.ID)
		}
		g.abFXAdd(afxPulse, x, y, x, y, a.Radius, a.Col, a.Dur)
	case "v20_field_repair":
		var best *Ent
		bestDist := 2.0
		for _, o := range g.Kuli {
			if o.Dead || o.In != 0 || o.Owner < 0 || o.St == nil || !g.Allied(e.Owner, o.Owner) || o.HP >= o.St.HP || o.T != EBuilding && (o.T != EUnit || !abMech(o)) || edgeDist(e, o) > a.Range+.5 {
				continue
			}
			if d := math.Hypot(o.CX()-x, o.CY()-y); d < bestDist {
				best, bestDist = o, d
			}
		}
		if best == nil {
			return false
		}
		best.HP = math.Min(best.St.HP, best.HP+a.Dmg)
		g.abFXAdd(afxBeam, e.X, e.Y, best.CX(), best.CY(), 0, abcHeal, .6)
	case "v20_elephant_lineman":
		return v20CombatQueue(g, e, "cfw_lineman", BBarracks)
	case "v20_cryo_burst":
		for _, o := range g.abEnemiesIn(g.P[e.Owner], e.X, e.Y, a.Radius, OnlyAll, false) {
			if !o.Flies() {
				v20CombatChill(g, o, 2)
			}
		}
	case "v20_seismic":
		for _, o := range g.abEnemiesIn(g.P[e.Owner], x, y, a.Radius, OnlyAll, false) {
			dmg := a.Dmg
			if end := ith17State(o, "_v20_frozen"); end > g.Time {
				dmg += o.St.HP * .4
				delete(ith17St(g, o).Cool, "_v20_frozen")
				if o.StunT == end {
					o.StunT = g.Time
				}
			}
			g.abHurt(e.Owner, e.ID, o, dmg)
		}
	case "v20_blightform_infect":
		if !v20CombatInfectOK(e, t) {
			return false
		}
		g.abSetOwner(t, e.Owner)
		g.removeQuiet(e)
	case "spawn_infection":
		key, best := "mut_pod_infector", 4.0
		for _, o := range g.Kuli {
			if o.Dead || o.T != EUnit || o.In != 0 || o.Owner < 0 || !g.P[e.Owner].Enemy(o.Owner) || !g.VisibleTo(g.P[e.Owner], o) {
				continue
			}
			if d := math.Hypot(o.X-x, o.Y-y); d < best {
				best, key = d, "mut_pod_infector"
				if o.Flies() {
					key = "mut_seeder"
				} else if abMech(o) {
					key = "mut_infester"
				}
			}
		}
		if v20CombatSpawn(g, e, key, 2, x, y, 35) == 0 {
			return false
		}
	case "v20_designator":
		if t == nil {
			return false
		}
		g.abMods(t, &SFAbility{Dur: a.Dur, Spd: .6, Taken: 1.35})
		v17OtherState(t).RevealUntil = math.Max(v17OtherState(t).RevealUntil, g.Time+a.Dur)
		g.ab.detT = 0
	case "v20_attach":
		if t == nil || t == e || t.Owner != e.Owner || t.In != 0 || t.U == nil || t.IsVillager() || t.IsHerd() || ith17Key(t) == "hxf_pedotil" || !t.IsMilitary() {
			return false
		}
		capN := 2
		if r, ok := sfRoleOf(t.U); ok && (r == RSuper || r == RCapital) {
			capN = 3
		}
		n := 0
		for _, o := range g.Kuli {
			if !o.Dead && o.In == t.ID && ith17State(o, "_v20_attached") > 0 {
				n++
			}
		}
		if n >= capN {
			return false
		}
		s.Cool["_v20_attached"] = float64(t.ID)
		e.In, e.Ord, e.Tgt, e.Path, e.Sel = t.ID, OIdle, 0, nil, false
		t.Inside = append(t.Inside, e.ID)
		g.dirty = true
	case "v20_taunt":
		for _, o := range g.abEnemiesIn(g.P[e.Owner], e.X, e.Y, a.Radius, OnlyAll, false) {
			if o.St.Atk > 0 && canHit(o, e) {
				os := ith17St(g, o)
				os.Cool["_v20_taunt_until"], os.Cool["_v20_taunt_by"] = g.Time+a.Dur, float64(e.ID)
				o.Ord, o.Tgt, o.Path = OAttack, e.ID, nil
			}
		}
	default:
		return v20CombatSCCast(g, e, a, x, y, t)
	}
	return true
}

func v20CombatSpawn(g *Game, e *Ent, key string, count int, x, y, life float64) int {
	f := sfByKey[e.U.FacKey]
	if f == nil || f.ID(key) == 0 {
		return 0
	}
	uid := f.ID(key)
	g.updatePop()
	n := 0
	for ; n < count && g.P[e.Owner].Pop < g.P[e.Owner].PopCap; n++ {
		px, py, ok := g.Map.FreeNear(int(x), int(y), false)
		if !ok {
			break
		}
		o := g.SpawnUnit(e.Owner, uid, float64(px)+.5, float64(py)+.5)
		if o == nil {
			break
		}
		if life > 0 {
			o.Expire = g.Time + life
		}
		g.P[e.Owner].Pop++
	}
	return n
}

func v20CombatChill(g *Game, t *Ent, amount float64) {
	if t == nil || t.Dead || t.T != EUnit || t.HP <= 0 || ith17Protected(g, t) {
		return
	}
	s := ith17St(g, t)
	if s.Cool["_v20_thaw_immunity"] > g.Time {
		return
	}
	if s.Cool["_v20_chill_until"] <= g.Time {
		s.Cool["_v20_chill_stacks"] = 0
	}
	s.Cool["_v20_chill_until"] = g.Time + 6
	s.Cool["_v20_chill_stacks"] += amount
	g.abMods(t, &SFAbility{Dur: 6, Spd: math.Max(.4, 1-.2*s.Cool["_v20_chill_stacks"])})
	if s.Cool["_v20_chill_stacks"] >= 3 {
		s.Cool["_v20_frozen"], s.Cool["_v20_thaw_immunity"] = g.Time+4, g.Time+8
		s.Cool["_v20_chill_stacks"] = 0
		t.StunT = math.Max(t.StunT, g.Time+4)
	}
}

func (g *Game) v20CombatAfterDamage(src int, t *Ent, dmg float64) {
	e := g.E(src)
	if e == nil || e.Dead || e.U == nil || e.Ab != nil && e.Ab.Illu || dmg <= 0 || t == nil || t.Owner < 0 || !g.P[e.Owner].Enemy(t.Owner) {
		return
	}
	if ith17State(e, "_v20_damage_guard") > 0 {
		return
	}
	if abFind(e, "v20_cryo_weapon") != nil {
		v20CombatChill(g, t, 1)
	}
	if abFind(e, "v20_siphon") != nil || ith17Key(e) == "kvg_rokubog" {
		e.HP = math.Min(e.St.HP, e.HP+dmg*.25)
	}
	if abFind(e, "v20_infusion_weapon") != nil && ith17State(e, "_v20_pool_ready") <= g.Time {
		ith17St(g, e).Cool["_v20_pool_ready"] = g.Time + 3
		g.ab.fields = append(g.ab.fields, &abField{Owner: e.Owner, Caster: 0, Key: "v20_ffr_infusion", X: t.X, Y: t.Y, Rad: 1.5, DPS: 8, Spd: .65, T0: g.Time, T1: g.Time + 6, Col: abcKabilavanguard})
	}
	v20CombatVefeHit(g, e, t, dmg)
	v20CombatVellenHit(g, e, t, dmg)
	v20CombatSCHit(g, e, t, dmg)
}

func (g *Game) v20CombatWeaponHit(src int, t *Ent, dmg, impact float64) {
	e := g.E(src)
	if e == nil || e.Dead || e.U == nil || e.Ab != nil && e.Ab.Illu || impact <= 0 || t == nil || t.Owner < 0 || !g.P[e.Owner].Enemy(t.Owner) || ith17State(e, "_v20_damage_guard") > 0 {
		return
	}
	if dmg > 0 {
		v20CombatEvolutionHit(g, e, t, dmg)
	}
	if v20CombatVefe(e) {
		s := ith17St(g, e)
		if last, seen := s.Cool["_v20_vefe_hit"]; seen && last == g.Time {
			return
		}
		s.Cool["_v20_vefe_hit"] = g.Time
		s.Energy = math.Max(0, s.Energy-2)
	}
}

func (g *Game) v20CombatOnDeath(e *Ent) {
	if e == nil || ith17State(e, "_v20_death_done") > 0 {
		return
	}
	ith17St(g, e).Cool["_v20_death_done"] = 1
	v20CombatChampionMemory(g, e)
	if e.U == nil {
		return
	}
	v20CombatEssenceDeath(g, e)
	v20CombatChampionDeath(g, e)
	v20CombatVefeDeath(g, e)
	v20CombatVellenDeath(g, e)
	for _, o := range g.Kuli {
		if !o.Dead && o.In == e.ID && ith17State(o, "_v20_attached") > 0 {
			g.removeQuiet(o)
		}
	}
	if ith17Key(e) == "mut_burster" {
		v20CombatSpawn(g, e, "mut_pod_infector", 2, e.X, e.Y, 35)
		v20CombatSpawn(g, e, "mut_infester", 1, e.X, e.Y, 35)
	}
	if ith17Key(e) == "hxf_nidoson" {
		g.ab.fields = append(g.ab.fields, &abField{Owner: e.Owner, Key: "v20_ffr_infusion", X: e.X, Y: e.Y, Rad: 2, DPS: 8, Spd: .65, T0: g.Time, T1: g.Time + 8, Col: abcKabilavanguard})
	}
}

func v20CombatAura(g *Game, source, target *Ent, atk, spd, taken float64) {
	if target == source || target.Dead || target.T != EUnit || target.In != 0 || !g.Allied(source.Owner, target.Owner) {
		return
	}
	s := g.abSt(target)
	if atk > 0 && (s.AtkT <= g.Time || s.AtkMul <= atk) {
		s.AtkT, s.AtkMul = g.Time+.6, atk
	}
	if spd > 0 && (s.SpdT <= g.Time || s.SpdMul <= spd && s.SpdMul >= 1) {
		s.SpdT, s.SpdMul = g.Time+.6, spd
	}
	if taken > 0 && (s.TakenT <= g.Time || s.TakenMul >= taken) {
		s.TakenT, s.TakenMul = g.Time+.6, taken
	}
}

func v20CombatTick(g *Game, dt float64) {
	v20CombatMasedeQueues(g)
	for _, e := range g.Kuli {
		if e.T == EBuilding {
			v201CombatHasteTick(g, e, dt)
			continue
		}
		if e.Dead || e.U == nil || e.Owner < 0 || e.Ab != nil && e.Ab.Illu {
			continue
		}
		s, key := e.Ab, ith17Key(e)
		if s != nil && s.Cool != nil {
			if due := s.Cool["_v20_cast_due"]; due > 0 && due <= g.Time {
				delete(s.Cool, "_v20_cast_due")
				x, y := s.Cool["_v20_cast_x"], s.Cool["_v20_cast_y"]
				targetID := int(s.Cool["_v20_cast_target"])
				valid := e.In == 0 && e.StunT <= g.Time
				if targetID != 0 {
					if o := g.E(targetID); o != nil && !o.Dead && o.Owner >= 0 && g.P[e.Owner].Enemy(o.Owner) {
						x, y = o.X, o.Y
					} else {
						valid = false
					}
				}
				if valid {
					b := SFAbility{Kind: AbBlast, Radius: s.Cool["_v20_cast_radius"], Dmg: s.Cool["_v20_cast_damage"], Bld: true}
					g.abApply(e, &b, x, y, nil, abcFire)
				} else {
					delete(s.Cool, "_v20_fragment_due")
				}
			}
			if due := s.Cool["_v20_train_due"]; due > 0 && due <= g.Time && e.In == 0 && e.StunT <= g.Time {
				unit := "cfw_lineman"
				if u := sfUnitByID[int(s.Cool["_v20_train_uid"])]; u != nil {
					unit = u.Key
				}
				if int(s.Cool["_v20_train_owner"]) != e.Owner+1 {
					delete(s.Cool, "_v20_train_due")
					delete(s.Cool, "_v20_train_uid")
				} else if v20CombatSpawn(g, e, unit, 1, e.X+1, e.Y, 0) > 0 {
					delete(s.Cool, "_v20_train_due")
					delete(s.Cool, "_v20_train_uid")
				}
			}
			if s.Cool["_v20_taunt_until"] > g.Time && e.In == 0 {
				if o := g.E(int(s.Cool["_v20_taunt_by"])); o != nil && !o.Dead && o.Owner >= 0 && g.P[e.Owner].Enemy(o.Owner) && canHit(e, o) && math.Hypot(e.X-o.X, e.Y-o.Y) <= 8 {
					e.Ord, e.Tgt, e.Path = OAttack, o.ID, nil
				}
			}
		}
		if e.In != 0 {
			if ith17State(e, "_v20_attached") > 0 {
				if host := g.E(e.In); host != nil && !host.Dead && host.Owner == e.Owner {
					n := 0
					for _, o := range g.Kuli {
						if !o.Dead && o.In == host.ID && ith17State(o, "_v20_attached") > 0 {
							n++
						}
					}
					v20CombatAura(g, e, host, 1+.2*float64(n), 0, 1/(1+.25*float64(n)))
				}
			}
			continue
		}
		if e.StunT > g.Time {
			continue
		}
		if key == "mut_stitchbrute" || key == "hxf_vatopap" {
			r := 5.0
			if key == "hxf_vatopap" {
				r = 4
			}
			for _, o := range g.Kuli {
				if o.Dead || o.U == nil || math.Hypot(e.X-o.X, e.Y-o.Y) > r {
					continue
				}
				okey := ith17Key(o)
				if key == "mut_stitchbrute" && strings.HasPrefix(okey, "mut_") {
					v20CombatAura(g, e, o, 1.25, 0, .85)
				}
				if key == "hxf_vatopap" && (strings.Contains(okey, "grunt") || okey == "hxf_goblin" || okey == "hxf_depubu") {
					v20CombatAura(g, e, o, 1.2, 1.15, 0)
				}
			}
		}
		if key == "hxf_rulufo" {
			for _, o := range g.Kuli {
				if !o.Dead && o.T == EBuilding && o.Built && g.Allied(e.Owner, o.Owner) && o.HP < o.St.HP && edgeDist(e, o) <= 4 {
					o.HP = math.Min(o.St.HP, o.HP+6*dt)
					break
				}
			}
		}
		v20CombatSCTick(g, e, dt)
	}
}

func v20CombatAI(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
	if a.Key == "v20_elephant_lineman" {
		return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
	}
	if a.Key == "v20_field_repair" {
		for _, o := range g.Kuli {
			if !o.Dead && o.Owner == e.Owner && o.St != nil && o.HP < o.St.HP*.8 && (o.T == EBuilding || o.T == EUnit && abMech(o)) && edgeDist(e, o) <= a.Range {
				return g.CmdAbility(e, a.Key, o.CX(), o.CY(), nil)
			}
		}
		return false
	}
	if a.Tgt == AtAlly {
		for _, o := range g.Kuli {
			if !o.Dead && o.Owner == e.Owner && o != e && o.T == EUnit && o.In == 0 && math.Hypot(e.X-o.X, e.Y-o.Y) <= a.Range && g.CmdAbility(e, a.Key, o.X, o.Y, o) {
				return true
			}
		}
		return false
	}
	t := g.aiAbTarget(p, e, a, math.Max(5, a.Range), func(o *Ent) float64 {
		if o.Owner < 0 || !p.Enemy(o.Owner) {
			return 0
		}
		if a.Key == "v20_blightform_infect" && !v20CombatInfectOK(e, o) {
			return 0
		}
		return o.HP
	})
	if t == nil {
		return false
	}
	if a.Tgt == AtSelf {
		return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
	}
	return g.CmdAbility(e, a.Key, t.X, t.Y, t)
}
