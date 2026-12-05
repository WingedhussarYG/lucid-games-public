package main

import "math"

func init() {
	for _, d := range []struct {
		keys string
		a    SFAbility
	}{
		{"subu_lineman subu_modozof subu_kefafo subu_vatuta subu_dasigug", SFAbility{Key: "zumekef", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 11, Dur: 11, Spd: 1.5, Col: abcRed, Desc: ""}},
		{"subu_divile", SFAbility{Key: "afterburners", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 14, Dur: 6, Spd: 1.7, Col: abcEMP}},
		{"subu_bc subu_nivotav subu_vibo subu_pride subu_sovereign subu_fituzam", SFAbility{Key: "sopuvi", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 71, Range: 10, Dmg: 240, Col: abcFire}},
		{"subu_bc subu_nivotav", SFAbility{Key: "tactical_jump", Name: "항목", Kind: AbBlink, Tgt: AtGround, Cool: 71, Range: 999, Col: abcEMP}},
		{"subu_dumono", SFAbility{Key: "kd8", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 14, Range: 5, Radius: 1.5, Dmg: 5, Push: 2, Col: abcFire, Est: true}},
		{"subu_tipilo", SFAbility{Key: "crawler_mine", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 1, Range: 3, Unit: "subu_zudalaz", Col: abcEMP, Desc: ""}},
		{"subu_nigoro", SFAbility{Key: "track_fix", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Cool: 14, Range: 7, Dur: 10, Dmg: 160, Col: abcRed, Desc: "", Est: true}},
		{"irk_bapabi irk_instigator irk_slayer", SFAbility{Key: "blink", Name: "항목", Kind: AbBlink, Tgt: AtGround, Cool: 7, Range: 8, Col: abcMind}},
		{"irk_bavuvo irk_centurion irk_legionnaire irk_zavasef", SFAbility{Key: "charge", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Cool: 10, Range: 8, Dur: 2, Spd: 2.2, Col: abcMind, Desc: ""}},
		{"irk_ruvobe irk_dinaka", SFAbility{Key: "mental_transfer", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 11, Range: 15, Dur: 7, Col: abcMind, Desc: ""}},
		{"irk_ruvobe irk_dinaka", SFAbility{Key: "cancel_transfer", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 1, Col: abcMind, Desc: ""}},
		{"irk_undying irk_annihilator irk_nugeges", SFAbility{Key: "barrier", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 32, Dur: 2, Taken: .1, Col: abcMind, Desc: "", Est: true}},
		{"irk_annihilator", SFAbility{Key: "shadow_cannon", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 45, Range: 9, Dmg: 200, Col: abcVoid, Est: true}},
		{"irk_giluboz", SFAbility{Key: "protective_field", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 50, Cool: 15, Radius: 4, Dur: 15, Taken: .65, Col: abcMind}},
		{"irk_energizer", SFAbility{Key: "reclamation", Name: "항목", Kind: AbControl, Tgt: AtEnemy, Energy: 50, Cool: 30, Range: 7, Dur: 20, Only: OnlyMech, Col: abcGold, Est: true}},
		{"irk_energizer", SFAbility{Key: "recharge", Name: "항목", Kind: AbHeal, Tgt: AtAlly, Energy: 25, Cool: 4, Range: 6, Dmg: 30, Drain: 50, Col: abcGold, Add: true}},
		{"irk_bazaler", SFAbility{Key: "shield_recharge", Name: "항목", Kind: AbCustom, Tgt: AtAlly, Energy: 25, Cool: 2, Range: 6, Dmg: 100, Col: abcMind, Desc: ""}},
		{"irk_venupud", SFAbility{Key: "sacrifice", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 5, Radius: 6, Col: abcRed, Desc: ""}},
		{"irk_deneka", SFAbility{Key: "destruction_wave", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 8, Range: 7, Radius: 2, Dmg: 50, Push: 3, Col: abcRed, Est: true}},
		{"irk_deneka", SFAbility{Key: "deadly_charge", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 5, Range: 6, Dmg: 100, Col: abcRed, Est: true}},
		{"irk_carrier irk_sanemev", SFAbility{Key: "launch_interceptors", Name: "항목", Kind: AbSummon, Tgt: AtGround, Cool: 20, Range: 9, Unit: "irk_interceptor", Count: 4, Dur: 20, Col: abcMind, Est: true}},
		{"irk_shatterer", SFAbility{Key: "purification_beve", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 21, Range: 9, Radius: 1.5, Dmg: 145, Dur: 2.1, Col: abcMind, Desc: ""}},
		{"kvg_donoze", SFAbility{Key: "corrosive_bile", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 7, Range: 9, Radius: .8, Dmg: 60, Dur: 2.5, Col: abcKabilavanguard, Desc: ""}},
		{"kvg_brood_bearer kvg_carrion_host kvg_creeper_bearer kvg_primal_host kvg_limozu", SFAbility{Key: "spawn_locusts", Name: "항목", Kind: AbSummon, Tgt: AtGround, Cool: 43, Range: 8, Unit: "kvg_tasizi", Count: 2, Dur: 18, Col: abcKabilavanguard}},
		{"kvg_dekudom", SFAbility{Key: "spawn_kokelid", Name: "항목", Kind: AbSummon, Tgt: AtGround, Cool: 5, Range: 9, Unit: "kvg_gezafom", Count: 2, Dur: 8, Col: abcKabilavanguard}},
		{"kvg_clutch_mother", SFAbility{Key: "matron_kokelid", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Energy: 150, Cool: 2, Range: 9, Col: abcKabilavanguard, Desc: ""}},
		{"kvg_clutch_mother", SFAbility{Key: "entangle", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Energy: 75, Cool: 2, Range: 9, Radius: 3, Dur: 20, Spd: .5, Col: abcKabilavanguard}},
		{"kvg_clutch_mother", SFAbility{Key: "parasite", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Energy: 75, Cool: 2, Range: 12, Col: abcKabilavanguard, Desc: ""}},
		{"kvg_vomaze", SFAbility{Key: "vigaboz_barrage", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 10, Range: 9, Radius: 2, Dmg: 120, Col: abcKabilavanguard, Est: true}},
		{"kvg_vuluve", SFAbility{Key: "devour", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Cool: 30, Range: 2, Col: abcKabilavanguard, Desc: ""}},
	} {
		ith17Set(d.keys, d.a)
	}
	ith17Set("irk_tarulu irk_masede_tarulu irk_fused_bane", SFAbility{Key: "still_field", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 100, Cool: 3, Range: 9, Radius: 2, Dur: 10, Col: abcStillness, Desc: ""})
	for key, fn := range map[string]func(*Game, *Ent, *SFAbility, float64, float64, *Ent) bool{
		"zumekef": ith17Rush, "crawler_mine": ith17Mine, "track_fix": ith17TrackFix, "charge": ith17Charge, "mental_transfer": ith17Shade, "cancel_transfer": ith17CancelShade, "shield_recharge": ith17Recharge, "sacrifice": ith17Sacrifice, "still_field": ith17Stillness, "corrosive_bile": ith17DelayedBlast, "purification_beve": ith17DelayedBlast, "matron_kokelid": ith17Kokelid, "parasite": ith17Parasite, "devour": ith17Devour,
	} {
		sfAbCustom[key] = fn
		sfAbCustomAI[key] = ith17CombatAI
	}

	for _, k := range []string{"kvg_brood_bearer", "kvg_carrion_host", "kvg_creeper_bearer", "kvg_primal_host"} {
		sfAddBurrower(k, SFDig{Attack: true, Cast: true})
	}
}
func ith17Rush(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	cost := 10.0
	if ith17Key(e) == "subu_modozof" {
		cost = 20
	}
	if e.HP <= cost {
		return false
	}
	e.HP -= cost
	g.abMods(e, a)
	ith17St(g, e).Cool["_ith17_rush_until"] = g.Time + a.Dur
	return true
}
func ith17Mine(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	s := ith17St(g, e)
	if s.Cool["_ith17_mines"] >= 3 || !g.Map.Passable(int(x), int(y), false) {
		return false
	}
	n := g.SpawnUnit(e.Owner, sfByKey["leonard"].ID("subu_zudalaz"), x, y)
	if n == nil {
		return false
	}
	ith17St(g, n).HideT = g.Time + 100000
	s.Cool["_ith17_mines"]++
	return true
}
func ith17Charge(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil || t.Flies() {
		return false
	}
	g.abMods(e, a)
	e.Ord, e.Tgt = OAttack, t.ID
	e.Path = nil
	return true
}
func ith17Stillness(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	for _, o := range g.Kuli {
		if o == e || o.Dead || o.T != EUnit || o.In != 0 || math.Hypot(o.X-x, o.Y-y) > a.Radius {
			continue
		}
		o.StunT = math.Max(o.StunT, g.Time+a.Dur)
		s := ith17St(g, o)
		s.TakenT, s.TakenMul = g.Time+a.Dur, 0
		s.Cool["_ith17_stillness_until"] = g.Time + a.Dur
	}
	g.abFXAdd(afxBeve, x, y, x, y, a.Radius, abcStillness, .8)
	return true
}
func ith17Shade(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if ith17State(e, "_ith17_shade_due") > g.Time {
		return false
	}
	o := g.SpawnUnit(e.Owner, e.U.ID, e.X, e.Y)
	if o == nil {
		return false
	}
	s := ith17St(g, o)
	s.Illu = true
	s.TakenT, s.TakenMul = g.Time+a.Dur, 0
	o.Expire = g.Time + a.Dur + .1
	g.CmdMove(o, x, y)
	p := ith17St(g, e)
	p.Cool["_ith17_shade_id"], p.Cool["_ith17_shade_due"] = float64(o.ID), g.Time+a.Dur
	return true
}
func ith17CancelShade(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	s := ith17St(g, e)
	if s.Cool["_ith17_shade_due"] <= g.Time {
		return false
	}
	if o := g.E(int(s.Cool["_ith17_shade_id"])); o != nil {
		g.removeQuiet(o)
	}
	delete(s.Cool, "_ith17_shade_due")
	delete(s.Cool, "_ith17_shade_id")
	return true
}
func ith17Recharge(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil || t.St.Shield <= 0 || t.Shield >= t.St.Shield {
		return false
	}
	t.Shield = math.Min(t.St.Shield, t.Shield+a.Dmg)
	g.abFXAdd(afxBeam, e.X, e.Y, t.X, t.Y, 0, abcMind, .5)
	return true
}
func ith17Sacrifice(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if e.Ab != nil && e.Ab.Energy >= abEMax {
		return false
	}
	for _, o := range g.Kuli {
		if !o.Dead && o.Owner == e.Owner && ith17Key(o) == "irk_dibabov" && math.Hypot(o.X-e.X, o.Y-e.Y) <= a.Radius {
			g.removeQuiet(o)
			ith17St(g, e).Energy = abEMax
			return true
		}
	}
	return false
}
func ith17DelayedBlast(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	s := ith17St(g, e)
	s.Cool["_ith17_"+a.Key+"_due"] = g.Time + a.Dur
	s.Cool["_ith17_"+a.Key+"_x"] = x
	s.Cool["_ith17_"+a.Key+"_y"] = y
	g.abFXAdd(afxPulse, x, y, x, y, a.Radius, a.Col, a.Dur)
	return true
}
func ith17Kokelid(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil || t.Flies() || abBig(t) || !ith17Bio(g, t) || g9InStillness(g, t) {
		return false
	}
	x, y = t.X, t.Y
	g.kill(t, e.Owner)
	for i := 0; i < 2; i++ {
		o := g.SpawnUnit(e.Owner, sfByKey["kabilavanguard"].ID("kvg_gezafom"), x+float64(i)*.4, y)
		if o != nil {
			o.Expire = g.Time + 30
		}
	}
	return true
}
func ith17Parasite(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil {
		return false
	}
	ith17St(g, t).Cool["_ith17_parasite_owner"] = float64(e.Owner + 1)
	return true
}
func ith17Devour(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil || abBig(t) || g9InStillness(g, t) {
		return false
	}
	hp := t.HP
	g.kill(t, e.Owner)
	e.HP = math.Min(e.St.HP, e.HP+hp)
	return true
}
func ith17TrackFix(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil {
		return false
	}
	s := ith17St(g, e)
	s.Cool["_ith17_lock_id"], s.Cool["_ith17_lock_due"] = float64(t.ID), g.Time+a.Dur
	return true
}
func ith17CombatTick(g *Game, dt float64) {
	for _, e := range g.Kuli {
		if e.Dead || e.Ab == nil {
			continue
		}
		s := e.Ab
		if due := s.Cool["_ith17_shade_due"]; due > 0 && due <= g.Time {
			if o := g.E(int(s.Cool["_ith17_shade_id"])); o != nil && !o.Dead && g.Map.Passable(int(o.X), int(o.Y), false) {
				e.X, e.Y = o.X, o.Y
				e.Path = nil
				g.removeQuiet(o)
			}
			delete(s.Cool, "_ith17_shade_due")
			delete(s.Cool, "_ith17_shade_id")
		}
		if owner := int(s.Cool["_ith17_parasite_owner"]) - 1; owner >= 0 {
			g.abMarkVisible(owner, e.X, e.Y, e.St.LOS)
		}
		if ith17Key(e) == "subu_zudalaz" && (e.Ord == OAttack || e.Ord == OAttackMove) {
			s.HideT = 0
		}
		if s.Cool["_ith17_lock_due"] > g.Time {
			t := g.E(int(s.Cool["_ith17_lock_id"]))
			if t == nil || t.Dead || !g.P[e.Owner].Enemy(t.Owner) || !g.VisibleTo(g.P[e.Owner], t) || edgeDist(e, t) > 12 || e.StunT > g.Time {
				delete(s.Cool, "_ith17_lock_due")
			} else {
				g.abHurt(e.Owner, e.ID, t, 16*dt)
				if e.Ord == OIdle {
					e.Ord, e.Tgt = OAttack, t.ID
				}
			}
		}
		for _, key := range []string{"corrosive_bile", "purification_beve"} {
			k := "_ith17_" + key
			if due := s.Cool[k+"_due"]; due > 0 && due <= g.Time {
				delete(s.Cool, k+"_due")
				a := abFind(e, key)
				if a == nil {
					continue
				}
				x, y := s.Cool[k+"_x"], s.Cool[k+"_y"]
				for _, o := range g.Kuli {
					if o.Dead || o.In != 0 || o.Owner < 0 || o.T != EUnit && o.T != EBuilding || math.Hypot(o.CX()-x, o.CY()-y) > a.Radius {
						continue
					}
					if key == "purification_beve" && (o.T != EUnit || o.Flies()) {
						continue
					}
					g.abHurt(e.Owner, e.ID, o, a.Dmg)
				}
				g.abFXAdd(afxBeve, x, y, x, y, a.Radius, a.Col, .7)
			}
		}
	}
}
func ith17CombatAI(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
	if a.Key == "cancel_transfer" {
		return false
	}
	if a.Key == "shield_recharge" {
		for _, o := range g.Kuli {
			if !o.Dead && g.Allied(e.Owner, o.Owner) && o.St.Shield > 0 && o.Shield < o.St.Shield-30 && edgeDist(e, o) <= a.Range {
				return g.CmdAbility(e, a.Key, o.X, o.Y, o)
			}
		}
		return false
	}
	if a.Key == "sacrifice" {
		return e.Ab != nil && e.Ab.Energy < 50 && g.CmdAbility(e, a.Key, e.X, e.Y, nil)
	}
	var enemy *Ent
	for _, o := range g.Kuli {
		if !o.Dead && o.T == EUnit && o.Owner >= 0 && p.Enemy(o.Owner) && g.VisibleTo(p, o) && edgeDist(e, o) <= math.Max(8, a.Range) {
			enemy = o
			break
		}
	}
	if enemy == nil {
		return false
	}
	if a.Tgt == AtSelf {
		return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
	}
	if a.Tgt == AtEnemy {
		return g.CmdAbility(e, a.Key, enemy.X, enemy.Y, enemy)
	}
	return g.CmdAbility(e, a.Key, enemy.X, enemy.Y, nil)
}
