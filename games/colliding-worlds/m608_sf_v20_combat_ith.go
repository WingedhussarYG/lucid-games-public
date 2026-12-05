package main

import (
	"math"
	"strings"
)

func init() {
	for _, d := range []struct {
		units, key, name               string
		kind, target                   int
		cool, rng, radius, damage, dur float64
	}{
		{"subu_vasalu", "v20_shredder", "부대", AbBlast, AtGround, 20, 7, 2.5, 100, 0},
		{"subu_sam", "v20_demolition", "부대", AbCustom, AtEnemy, 30, 7, 1, 300, 3},
		{"subu_blaze", "v20_oil_spill", "부대", AbStorm, AtGround, 25, 7, 3, 150, 10},
		{"subu_ridu", "v20_ultrasonic", "부대", AbStorm, AtGround, 25, 8, 3, 200, 6},
		{"subu_cannonball", "v20_heavy_impact", "부대", AbCustom, AtGround, 20, 8, 2.5, 70, 3},
		{"subu_rattlesnake", "v20_vurerem", "부대", AbCustom, AtGround, 30, 6, 4, 0, 20},
		{"subu_bemari", "v20_restoration", "부대", AbHeal, AtSelf, 25, 0, 4, 120, 0},
		{"subu_bagurig subu_kopi", "v20_kopi_barrage", "부대", AbBlast, AtGround, 45, 11, 3, 230, 0},
		{"subu_bagurig", "v20_red_button", "부대", AbCustom, AtGround, 100, 12, 5, 450, 4},
		{"subu_vobi subu_votisel subu_pederim", "v20_vobi_barrage", "부대", AbBlast, AtGround, 45, 9, 2.5, 180, 0},
		{"irk_mojo", "v20_suppression", "부대", AbBlast, AtGround, 20, 8, 2.5, 80, 0},
		{"irk_pugazif", "v20_purification_blast", "부대", AbBolt, AtEnemy, 25, 9, 0, 200, 0},
		{"irk_abrogator", "v20_fragment_beve", "부대", AbCustom, AtGround, 24, 9, 2.5, 145, 2},
		{"kvg_primal_bombardwing", "v20_explosive_spore", "부대", AbBlast, AtGround, 20, 9, 2, 100, 0},
		{"kvg_timomik", "v20_spike_barrage", "부대", AbBlast, AtSelf, 25, 0, 3, 100, 0},
		{"kvg_likoge kvg_primal_sune", "v20_acid_stream", "부대", AbStorm, AtGround, 25, 9, 2, 150, 5},
		{"kvg_gifefu kvg_primal_boferi kvg_malopup", "v20_brutal_charge", "부대", AbCustom, AtGround, 25, 8, 2.5, 90, 2},
		{"kvg_finegi", "v20_finegi_pool", "부대", AbStorm, AtGround, 25, 8, 3, 120, 12},
		{"kvg_leviathan", "v20_vamabus", "부대", AbBolt, AtEnemy, 30, 10, 0, 250, 0},
		{"kvg_samulom", "v20_blast_wave", "부대", AbBlast, AtSelf, 20, 0, 2.5, 70, 0},
		{"subu_sitoti", "v20_sitoti_laser", "부대", AbCustom, AtGround, 35, 11, 2, 240, 2},
		{"irk_fused_overseer irk_maar", "v20_fused_storm", "부대", AbStorm, AtGround, 30, 9, 3, 160, 6},
	} {
		a := v20CombatAbility(d.key, d.name, "항목", d.kind, d.target, d.cool, d.rng)
		a.Radius, a.Dmg, a.Dur, a.Bld = d.radius, d.damage, d.dur, d.kind == AbBlast
		if a.Key == "v20_oil_spill" || a.Key == "v20_finegi_pool" {
			a.Spd = .5
			a.Desc = ""
		}
		if a.Key == "v20_suppression" {
			a.Only, a.Stun = OnlyAir, 2
		}
		if a.Key == "v20_brutal_charge" {
			a.Desc = ""
		}
		if a.Key == "v20_vurerem" {
			a.Desc = ""
		}
		if a.Key == "v20_fragment_beve" {
			a.Desc = ""
		}
		v20CombatBind(d.units, a)
	}
	for _, d := range []struct {
		units, key, name, unit string
		n                      int
		dur, cool              float64
	}{
		{"subu_sirius", "v20_vefozaf_turret", "부대", "subu_autoturret", 2, 30, 30},
		{"kvg_finegi", "v20_creeper_spawn", "부대", "kvg_vigaboz", 3, 25, 20},
		{"kvg_limozu kvg_creeper_host2", "v20_primal_creepers", "부대", "kvg_vigaboz", 2, 25, 30},
		{"kvg_madebe", "v20_madebe_revusu", "부대", "kvg_kavilastrider", 3, 35, 20},
		{"kvg_madebe", "v20_madebe_ribike", "부대", "kvg_ribike", 2, 35, 25},
		{"kvg_madebe", "v20_madebe_mafedo", "부대", "kvg_barbstrider", 2, 35, 30},
		{"kvg_vomaze", "v20_hunter_killers", "부대", "kvg_hunter_killer", 2, 30, 40},
		{"kvg_mecha_lamabi", "v20_mecha_brood", "부대", "kvg_gezafom", 3, 15, 20},
		{"subu_sitoti", "v20_sitoti_hangar", "부대", "subu_reromi", 2, 30, 45},
	} {
		a := v20CombatAbility(d.key, d.name, "항목", AbCustom, AtGround, d.cool, 6)
		a.Unit, a.Count, a.Dur = d.unit, d.n, d.dur
		a.Desc = ""
		v20CombatBind(d.units, a)
	}
	for _, d := range []struct {
		units, key, name string
		radius           float64
	}{
		{"subu_cannonball", "v20_critical_response", "부대", 0},
		{"subu_ridu", "v20_outlaw_cooldowns", "부대", 5},
		{"kvg_vuluve kvg_madebe", "v20_regen_aura", "부대", 4},
		{"kvg_rokubog", "v20_primal_leech", "부대", 0},
		{"kvg_primal_buta", "v20_primal_rebirth", "부대", 0},
		{"kvg_timomik", "v20_primal_armor", "부대", 4},
		{"kvg_lobila", "v20_thorn_reflect", "부대", 0},
		{"irk_xn_nubigof", "v20_reflection_aura", "부대", 4.5},
		{"subu_verapov", "v20_defensive_aura", "부대", 4},
		{"subu_sitoti", "v20_sitoti_modules", "부대", 0},
	} {
		a := v20CombatAbility(d.key, d.name, "항목", AbCustom, AtSelf, 0, 0)
		a.Passive, a.Radius = true, d.radius
		switch d.key {
		case "v20_critical_response":
			a.Desc = ""
		case "v20_primal_rebirth":
			a.Desc = ""
		case "v20_regen_aura":
			a.Desc = ""
		case "v20_outlaw_cooldowns":
			a.Desc = ""
		case "v20_reflection_aura":
			a.Desc = ""
		case "v20_thorn_reflect":
			a.Desc = ""
		case "v20_primal_armor":
			a.Desc = ""
		case "v20_defensive_aura":
			a.Desc = ""
		case "v20_sitoti_modules":
			a.Desc = ""
		case "v20_primal_leech":
			a.Desc = ""
		}
		v20CombatBind(d.units, a)
	}

	for _, d := range []struct{ from, to, key string }{
		{"subu_lineman", "subu_kadizak", "zumekef"},
		{"subu_modozof", "subu_disebus subu_aegis", "zumekef"},
		{"subu_kefafo", "subu_sivodan", "zumekef"},
		{"subu_dufope", "subu_bekagem kvg_inf_dufope", "air_cloak"},
		{"subu_buzova", "subu_beme", "personal_cloak"},
		{"subu_buzova", "subu_beme", "ultrasonic_pulse"},
		{"irk_bapabi", "irk_xn_ambusher", "blink"},
		{"irk_bazaler", "irk_xn_nubigof", "shield_recharge"},
		{"irk_shade_luminar", "irk_vulope", "will_seize"},
	} {
		for _, a := range g7Abil[d.from] {
			if a.Key == d.key {
				v17OtherAdd(d.to, a)
			}
		}
	}
	a := v20CombatAbility("v20_nepeve_feedback", "항목", "항목", AbBolt, AtEnemy, 15, 9)
	a.Drain, a.PerE = 200, .5
	v20CombatBind("irk_nepeve", a)
	a = v20CombatAbility("v20_vulope_control", "항목", "항목", AbControl, AtEnemy, 40, 8)
	a.Desc = ""
	v20CombatBind("irk_vulope", a)
	a = v20CombatAbility("v20_maelstrom", "항목", "항목", AbBlast, AtGround, 30, 8)
	a.Radius, a.Stun, a.Only = 3, 5, OnlyBio
	v20CombatBind("irk_vulope", a)
	a = v20CombatAbility("v20_enforcer_barrier", "항목", "항목", AbCustom, AtSelf, 45, 0)
	a.Desc = ""
	v20CombatBind("irk_enforcer", a)
	a = v20CombatAbility("v20_dapina_beam", "항목", "항목", AbCustom, AtAlly, 15, 7)
	a.Bld = true
	a.Desc = ""
	v20CombatBind("irk_energizer", a)
	sfAbCustomAI[a.Key] = v201CombatDapinaAI
	a = v20CombatAbility("v20_prismatic", "항목", "항목", AbBuff, AtSelf, 40, 0)
	a.Dur, a.Mul = 12, 1.5
	a.Desc = ""
	v20CombatBind("irk_null_lance irk_bideki", a)
	a = v20CombatAbility("v20_bemari_shield", "항목", "항목", AbBuff, AtAlly, 25, 6)
	a.Dur, a.Taken = 8, .5
	v20CombatBind("subu_bemari", a)
	a = v20CombatAbility("v20_roar", "항목", "항목", AbDebuff, AtSelf, 30, 0)
	a.Radius, a.Dur, a.Spd, a.Mul = 4, 8, .5, .65
	v20CombatBind("kvg_vuluve", a)
	a = v20CombatAbility("v20_ground_tether", "항목", "항목", AbBolt, AtEnemy, 20, 8)
	a.Only, a.Stun = OnlyAir, 6
	a.Desc = ""
	v20CombatBind("kvg_inf_kilubun", a)
	a = v20CombatAbility("v20_cloud_dispersal", "항목", "항목", AbBuff, AtSelf, 30, 0)
	a.Taken, a.Dur = .1, 8
	v20CombatBind("kvg_inf_semomot", a)
	a = v20CombatAbility("v20_neural_tendril", "항목", "항목", AbControl, AtEnemy, 35, 9)
	a.Only, a.Dur = OnlyAir, 20
	v20CombatBind("kvg_firozan", a)
	a = v20CombatAbility("v20_madebe_growth", "항목", "항목", AbCustom, AtEnemy, 25, 3)
	a.Only = OnlyBio
	a.Desc = ""
	v20CombatBind("kvg_madebe", a)
	a = v20CombatAbility("v20_podevu_eggs", "항목", "항목", AbCustom, AtGround, 30, 6)
	a.Desc = ""
	v20CombatBind("kvg_podevu", a)
	a = v20CombatAbility("v20_sitoti_repair", "항목", "항목", AbHeal, AtSelf, 35, 0)
	a.Dmg = 900
	v20CombatBind("subu_sitoti", a)
	for _, k := range strings.Fields("kvg_podevu kvg_madebe kvg_primal_ribike kvg_igniter") {
		sfAddBurrower(k, SFDig{Move: k == "kvg_podevu", Cast: k == "kvg_madebe", RegenHP: 7, Est: true})
	}
	sfExtraUnits["kabilavanguard"] = append(sfExtraUnits["kabilavanguard"], func(f *SFFaction) {
		f.U(SFUnit{Key: "kvg_v20_primal_egg", Name: "항목", Role: RScout, Bld: NumBKinds, HP: 40, H: .6, Cost: &Cost{}, Tune: ith17Still, Src: "campaign", Note: "", Desc: ""})
		ith17MorphOnly["kvg_v20_primal_egg"] = true
		for _, k := range strings.Fields("kvg_podevu kvg_gifefu kvg_finegi kvg_madebe") {
			if u := f.byKey[k]; u != nil {
				u.Note += ""
				u.Note = strings.ReplaceAll(u.Note, "(알은 게임에 없음)", "(알·부화 구현)")
				u.Note = strings.ReplaceAll(u.Note, "(돌진·갈퀴 추적수은 게임에 없음)", "(돌진·갈퀴 추적수 구현)")
				u.Note = strings.ReplaceAll(u.Note, "(소환·웅덩이는 게임에 없음)", "(소환·웅덩이 구현)")
				u.Note = strings.ReplaceAll(u.Note, "(게임에서는 공격만)", "(생성·흡수·성장·재생·땅속 은신 구현)")
			}
		}
	})
	sfExtraUnits["leonard"] = append(sfExtraUnits["leonard"], func(f *SFFaction) {
		if u := f.byKey["subu_sitoti"]; u != nil {
			u.Note = strings.ReplaceAll(u.Note, "모듈 파괴·수리·변신 열광선은 게임에 없음", "모듈 손상은 체력 구간으로, 수리는 회복으로, 열광선은 충전 포격으로 구현")
		}
	})
	v20CombatEvolutionSetup()
	v20CombatVefeSetup()
}

func v20CombatSCCast(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	s := ith17St(g, e)
	if a.Unit != "" {
		return v20CombatSpawn(g, e, a.Unit, a.Count, x, y, a.Dur) > 0
	}
	switch a.Key {
	case "v20_red_button", "v20_fragment_beve":
		b := *a
		b.Key = "v20_flamebird"
		if !v20CombatCast(g, e, &b, x, y, t) {
			return false
		}
		if a.Key == "v20_fragment_beve" {
			s.Cool["_v20_fragment_due"] = g.Time + a.Dur
			s.Cool["_v20_fragment_x"], s.Cool["_v20_fragment_y"] = x, y
		}
	case "v20_heavy_impact", "v20_brutal_charge":
		b := *a
		b.Kind = AbBlink
		if !g.abApply(e, &b, x, y, nil, a.Col) {
			return false
		}
		b.Kind, b.Stun, b.Push = AbBlast, a.Dur, 1.5
		g.abApply(e, &b, e.X, e.Y, nil, a.Col)
		if ith17Key(e) == "kvg_gifefu" {
			v20CombatSpawn(g, e, "kvg_primal_fise", 3, e.X, e.Y, 30)
		}
	case "v20_vurerem":
		s.Cool["_v20_replenish_end"], s.Cool["_v20_replenish_x"], s.Cool["_v20_replenish_y"] = g.Time+a.Dur, x, y
		g.abFXAdd(afxBeve, x, y, x, y, a.Radius, abcHeal, 1)
	case "v20_enforcer_barrier":
		e.HP = e.St.HP
		g.abMods(e, &SFAbility{Dur: 3, Taken: .1})
	case "v20_dapina_beam":
		return v201CombatDapinaCast(g, e, a, t)
	case "v20_madebe_growth":
		if t == nil || abBig(t) || t.HP > t.St.HP*.5 || !abOnlyOK(OnlyBio, t) {
			return false
		}
		g.kill(t, e.Owner)
		s.Cool["_v20_growth"] = math.Min(2, s.Cool["_v20_growth"]+1)
		v20CombatMadebe(g, e)
		e.HP = e.St.HP
	case "v20_podevu_eggs":
		g.updatePop()
		n := 0
		for i := 0; i < 2 && g.P[e.Owner].Pop < g.P[e.Owner].PopCap; i++ {
			px, py, ok := g.Map.FreeNear(int(x)+i, int(y), false)
			if !ok {
				continue
			}
			o := g.SpawnUnit(e.Owner, sfByKey["kabilavanguard"].ID("kvg_v20_primal_egg"), float64(px)+.5, float64(py)+.5)
			if o != nil {
				ith17St(g, o).Cool["_v20_egg_due"] = g.Time + 5
				g.P[e.Owner].Pop++
				n++
			}
		}
		return n > 0
	default:
		return false
	}
	return true
}

func v20CombatPreventDeath(g *Game, e *Ent) bool {
	if e == nil || e.U == nil || e.Ab != nil && e.Ab.Illu {
		return false
	}
	key := ith17Key(e)
	if key != "subu_cannonball" && key != "kvg_primal_buta" {
		return false
	}
	s := ith17St(g, e)
	if s.Cool["_v20_revive_ready"] > g.Time {
		return false
	}
	s.Cool["_v20_revive_ready"] = g.Time + 120
	if key == "subu_cannonball" {
		e.HP = e.St.HP
		return true
	}
	e.HP = 1
	e.Shield = 0
	e.StunT = g.Time + 10
	e.Ord, e.Tgt, e.Path = OIdle, 0, nil
	s.Cool["_ith17_rebirth_due"], s.Cool["_ith17_stillness_until"] = g.Time+10, g.Time+10
	s.TakenT, s.TakenMul = g.Time+10, 0
	return true
}

func v20CombatSCHit(g *Game, e, t *Ent, dmg float64) {
	if t.T != EUnit || t.U == nil || t.HP <= 0 {
		return
	}
	amount := 0.0
	if ith17Key(t) == "kvg_lobila" {
		amount = .3
	}
	if ith17State(t, "_v20_reflect_end") > g.Time && e.St.Rng >= 2 {
		amount = math.Max(amount, .5)
	}
	if amount > 0 && !t.Dead && ith17State(t, "_v20_damage_guard") == 0 {
		ith17St(g, t).Cool["_v20_damage_guard"] = 1
		g.abHurt(t.Owner, t.ID, e, dmg*amount)
		delete(t.Ab.Cool, "_v20_damage_guard")
	}
}

func v20CombatMadebe(g *Game, e *Ent) {
	stacks := ith17State(e, "_v20_growth")
	want := v20CombatPermanentStats(g.P[e.Owner], e, entStats(g.P[e.Owner], e)).HP
	if e.St.HP != want {
		copyStats := *e.St
		copyStats.HP = want
		e.St = &copyStats
		e.HP = math.Min(want, e.HP)
	}
	if stacks > 0 {
		g.abMods(e, &SFAbility{Dur: .6, Mul: 1 + .25*stacks})
	}
}

func v20CombatSCTick(g *Game, e *Ent, dt float64) {
	v20CombatArrayTick(g, e, dt)
	v20CombatEvolutionTick(g, e, dt)
	v20CombatVefeTick(g, e, dt)
	v20CombatVellenTick(g, e, dt)
	if ith17State(e, "_v20_avenging_end") > g.Time {
		e.Cool = math.Max(0, e.Cool-dt*.25)
	}
	key := ith17Key(e)
	if key == "kvg_madebe" {
		v20CombatMadebe(g, e)
	}
	v201CombatHasteTick(g, e, dt)
	if ith17State(e, "_v20_revitalized_end") > g.Time {
		e.Cool = math.Max(0, e.Cool-dt*.15)
	}
	if due := ith17State(e, "_v20_fragment_due"); due > 0 && due <= g.Time {
		delete(e.Ab.Cool, "_v20_fragment_due")
		x, y := ith17State(e, "_v20_fragment_x"), ith17State(e, "_v20_fragment_y")
		for i := 0; i < 3; i++ {
			ang := float64(i) * 2 * math.Pi / 3
			b := SFAbility{Kind: AbBlast, Dmg: 50, Radius: 1}
			g.abApply(e, &b, x+math.Cos(ang)*2, y+math.Sin(ang)*2, nil, abcMind)
		}
	}
	if key == "kvg_v20_primal_egg" {
		if due := ith17State(e, "_v20_egg_due"); due > 0 && due <= g.Time {
			g.removeQuiet(e)
			v20CombatSpawn(g, e, "kvg_primal_fise", 2, e.X, e.Y, 30)
		}
		return
	}
	if key == "subu_sitoti" {
		broken := math.Floor((1 - e.HP/math.Max(1, e.St.HP)) * 4)
		if broken > 0 {
			g.abMods(e, &SFAbility{Dur: .6, Mul: 1 - .15*math.Min(3, broken)})
		}
	}

	if key != "kvg_vuluve" && key != "kvg_madebe" && key != "kvg_timomik" && key != "subu_verapov" && key != "irk_xn_nubigof" && key != "subu_ridu" && ith17State(e, "_v20_replenish_end") <= g.Time {
		return
	}
	for _, o := range g.Kuli {
		if o.Dead || o.T != EUnit || o.U == nil || o.In != 0 || !g.Allied(e.Owner, o.Owner) {
			continue
		}
		d := math.Hypot(e.X-o.X, e.Y-o.Y)
		if (key == "kvg_vuluve" || key == "kvg_madebe") && d <= 4 && abOnlyOK(OnlyBio, o) && ith17State(o, "_v20_regen_tick") < g.Time {
			ith17St(g, o).Cool["_v20_regen_tick"] = g.Time
			o.HP = math.Min(o.St.HP, o.HP+3*dt)
		}
		if (key == "kvg_timomik" || key == "subu_verapov") && d <= 4 {
			taken := .85
			if key == "subu_verapov" {
				taken = .75
			}
			v20CombatAura(g, e, o, 0, 0, taken)
		}
		if key == "irk_xn_nubigof" && d <= 4.5 {
			ith17St(g, o).Cool["_v20_reflect_end"] = g.Time + .6
		}
		if key == "subu_ridu" && d <= 5 && strings.Contains(" subu_vasalu subu_sam subu_sirius subu_blaze subu_cannonball subu_rattlesnake subu_ridu subu_bemari subu_paku ", " "+ith17Key(o)+" ") && ith17State(o, "_v20_ridu_tick") < g.Time {
			ith17St(g, o).Cool["_v20_ridu_tick"] = g.Time
			for _, a := range abList(o) {
				if !a.Passive && o.Ab.Cool[a.Key] > g.Time {
					o.Ab.Cool[a.Key] = math.Max(g.Time, o.Ab.Cool[a.Key]-dt*.25)
				}
			}
		}
		if ith17State(e, "_v20_replenish_end") > g.Time && math.Hypot(o.X-ith17State(e, "_v20_replenish_x"), o.Y-ith17State(e, "_v20_replenish_y")) <= 4 && ith17State(o, "_v20_replenish_tick") < g.Time {
			ith17St(g, o).Cool["_v20_replenish_tick"] = g.Time
			o.HP = math.Min(o.St.HP, o.HP+o.St.HP*.02*dt)
			o.Ab.Cool["_v20_revitalized_end"] = g.Time + .6
		}
	}
}
