package main

import "math"

func init() {
	for _, d := range []struct{ keys, name, desc string }{
		{"irk_sentinel", "항목", ""},
		{"kvg_kubogem", "항목", ""},
		{"kvg_vile_ribike", "항목", ""},
		{"kvg_dedonu_ribike", "항목", ""},
		{"kvg_splitter", "항목", ""},
		{"kvg_shalewing irk_destroyer", "항목", ""},
		{"subu_dumono", "항목", ""},
	} {
		ith17Set(d.keys, SFAbility{Key: "ith17_passive", Name: d.name, Kind: AbCustom, Tgt: AtSelf, Passive: true, Col: abcKabilavanguard, Desc: d.desc, Est: true})
	}
	ith17Set("irk_seer", SFAbility{Key: "still_totem", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 50, Cool: 3, Range: 6, Radius: 1.5, Dur: 10, Col: abcStillness, Desc: ""})
	sfAbCustom["still_totem"] = ith17Ward
	sfAbCustomAI["still_totem"] = ith17CombatAI
	sfAddUnits("irkein", func(f *SFFaction) {
		f.U(SFUnit{Key: "irk_still_totem", Name: "항목", Role: RScout, Bld: NumBKinds, H: .5, HP: 30, Cost: &Cost{}, Tune: ith17Still, Src: "base", Desc: ""})
		ith17MorphOnly["irk_still_totem"] = true
	})
	ith17Set("irk_still_totem", SFAbility{Key: "perma_cloak", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Passive: true, Col: abcMind})
	sfTickHooks = append(sfTickHooks, ith17PassiveTick)
}
func ith17Ward(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if !g.Map.Passable(int(x), int(y), false) {
		return false
	}
	w := g.SpawnUnit(e.Owner, sfByKey["irkein"].ID("irk_still_totem"), x, y)
	if w == nil {
		return false
	}
	s := ith17St(g, w)
	s.Cool["_ith17_ward_ready"] = g.Time + 3
	w.Expire = g.Time + 120
	return true
}

func ith17Fire(g *Game, e, t *Ent) bool {
	if e == nil || e.U == nil || e.Ab != nil && e.Ab.Illu {
		return false
	}
	key := ith17Key(e)
	unit := ""
	count, capN := 2, 8
	life, cool := 18.0, 5.0
	switch key {
	case "irk_carrier", "irk_sanemev":
		unit = "irk_interceptor"
		count = 2
		life = 30
		cool = 2
	case "kvg_dekudom":
		unit = "kvg_gezafom"
		life = 8
		cool = 2
	case "kvg_brood_bearer", "kvg_carrion_host", "kvg_creeper_bearer", "kvg_primal_host", "kvg_limozu":
		unit = "kvg_tasizi"
		capN = 2
		cool = 43
	default:
		return false
	}
	s := ith17St(g, e)
	if s.Cool["_ith17_spawn_attack"] > g.Time {
		return true
	}
	s.Cool["_ith17_spawn_attack"] = g.Time + cool
	n := 0
	for _, o := range g.Kuli {
		if !o.Dead && int(ith17State(o, "_ith17_spawn_parent")) == e.ID {
			n++
		}
	}
	for i := 0; i < count && n+i < capN; i++ {
		x, y := e.X+.3*float64(i), e.Y+.5
		if unit == "kvg_gezafom" {
			x, y = t.X+.3*float64(i), t.Y+.5
		}
		o := g.SpawnUnit(e.Owner, sfByKey[e.U.FacKey].ID(unit), x, y)
		if o == nil {
			continue
		}
		o.Expire = g.Time + life
		o.Ord, o.Tgt = OAttack, t.ID
		ith17St(g, o).Cool["_ith17_spawn_parent"] = float64(e.ID)
	}
	return true
}
func ith17Hit(g *Game, src int, t *Ent, dmg float64) {
	e := g.E(src)
	if e == nil || e.Dead || e.U == nil || dmg <= 0 || e.Ab != nil && e.Ab.Illu {
		return
	}
	switch ith17Key(e) {
	case "kvg_vile_ribike":
		s := ith17St(g, t)
		s.SpdT, s.SpdMul = g.Time+3, .5
	case "kvg_dedonu_ribike":
		if t.HP <= 0 && t.T == EUnit && !t.Flies() && ith17Bio(g, t) && !g9InStillness(g, t) {
			for i := 0; i < 2; i++ {
				o := g.SpawnUnit(e.Owner, sfByKey["kabilavanguard"].ID("kvg_gezafom"), t.X+.3*float64(i), t.Y)
				if o != nil {
					o.Expire = g.Time + 12
					ith17St(g, o).Cool["_ith17_spawn_parent"] = float64(e.ID)
				}
			}
		}
	case "kvg_shalewing", "irk_destroyer":

		hit := map[int]bool{t.ID: true}
		cx, cy := t.X, t.Y
		for i := 0; i < 2; i++ {
			var best *Ent
			dist := 3.0
			for _, o := range g.Kuli {
				if o.Dead || o.Owner < 0 || o.T != EUnit || o.In != 0 || hit[o.ID] || !g.P[e.Owner].Enemy(o.Owner) {
					continue
				}
				if d := math.Hypot(o.X-cx, o.Y-cy); d < dist {
					best, dist = o, d
				}
			}
			if best == nil {
				break
			}
			hit[best.ID] = true
			dmg /= 3
			g.abHurt(e.Owner, e.ID, best, dmg)
			g.abFXAdd(afxBeam, cx, cy, best.X, best.Y, 0, abcKabilavanguard, .25)
			cx, cy = best.X, best.Y
		}
	}
}

func ith17PreventDeath(g *Game, e *Ent) bool {
	if e.T != EUnit || e.U == nil || e.Ab != nil && e.Ab.Illu {
		return false
	}
	key := ith17Key(e)
	if (key == "kvg_splitter" || key == "kvg_aberration") && ith17State(e, "_ith17_split_done") == 0 {
		ith17St(g, e).Cool["_ith17_split_done"] = 1
		for i := 0; i < 2; i++ {
			o := g.SpawnUnit(e.Owner, sfByKey["kabilavanguard"].ID("kvg_vigaboz"), e.X+float64(i)*.4, e.Y)
			if o != nil {
				o.HP = o.St.HP * .5
				o.Expire = g.Time + 20
				ith17St(g, o).Cool["_ith17_spawn_parent"] = float64(e.ID)
			}
		}
	}
	if key != "irk_sentinel" && key != "kvg_kubogem" {
		return false
	}
	s := ith17St(g, e)
	if s.Cool["_ith17_rebirth_cool"] > g.Time {
		return false
	}
	delay, cool := 10.0, 120.0
	if key == "kvg_kubogem" {
		cool = 60
	}
	s.Cool["_ith17_rebirth_due"], s.Cool["_ith17_rebirth_cool"] = g.Time+delay, g.Time+cool
	e.HP = math.Max(1, e.St.HP*.1)
	e.Shield = 0
	e.Ord, e.Tgt, e.Path, e.Moving = OIdle, 0, nil, false
	e.StunT = g.Time + delay
	s.TakenT, s.TakenMul = g.Time+delay, 0
	g.abFXAdd(afxPulse, e.X, e.Y, e.X, e.Y, 1, abcKabilavanguard, delay)
	return true
}
func ith17PassiveTick(g *Game, dt float64) {
	for _, e := range g.Kuli {
		if e.Dead || e.Ab == nil {
			continue
		}
		s := e.Ab
		if due := s.Cool["_ith17_rebirth_due"]; due > 0 && due <= g.Time {
			delete(s.Cool, "_ith17_rebirth_due")
			e.HP = e.St.HP
			e.Shield = e.St.Shield
		}
		if ith17Key(e) == "irk_still_totem" && s.Cool["_ith17_ward_ready"] <= g.Time {
			trigger := false
			for _, o := range g.Kuli {
				if !o.Dead && o.T == EUnit && o.Owner >= 0 && g.P[e.Owner].Enemy(o.Owner) && !o.Flies() && o.In == 0 && math.Hypot(o.X-e.X, o.Y-e.Y) <= 1.5 {
					trigger = true
					break
				}
			}
			if trigger {
				for _, o := range g.Kuli {
					if o.Dead || o.T != EUnit || o.Owner < 0 || !g.P[e.Owner].Enemy(o.Owner) || o.Flies() || o.In != 0 || math.Hypot(o.X-e.X, o.Y-e.Y) > 2 {
						continue
					}
					o.StunT = g.Time + 10
					os := ith17St(g, o)
					os.TakenT, os.TakenMul = g.Time+10, 0
					os.Cool["_ith17_stillness_until"] = g.Time + 10
				}
				g.abFXAdd(afxBeve, e.X, e.Y, e.X, e.Y, 2, abcStillness, .8)
				g.removeQuiet(e)
			}
		}
	}
}
