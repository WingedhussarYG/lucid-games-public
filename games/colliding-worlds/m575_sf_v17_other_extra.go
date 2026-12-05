package main

import (
	"math"
	"strings"
)

func init() {
	a := v17OtherAbility("v17_air_stillness", "항목", "", AbBolt, AtEnemy, 30, 8)
	a.Stun, a.Only = 7, OnlyAir
	v17OtherAdd("has_vampire hxf_vampire", a)
	a = v17OtherAbility("v17_ion_storm", "항목", "", AbStorm, AtSelf, 45, 0)
	a.Dur, a.Radius, a.Dmg, a.Bld = 10, 4, 180, true
	a.Desc = ""
	v17OtherAdd("khv_pac", a)
	a = v17OtherAbility("v17_infect", "항목", "", AbCustom, AtEnemy, 4, 1.2)
	a.Only = OnlyBio
	a.Desc = ""
	v17OtherAdd("mut_infection", a)
	sfAbCustom["v17_infect"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		if t == nil || abBig(t) || !abOnlyOK(OnlyBio, t) {
			return false
		}
		g.abSetOwner(t, e.Owner)
		g.removeQuiet(e)
		return true
	}
	sfAbCustomAI["v17_infect"] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
		if t := g.aiAbTarget(p, e, a, 4, func(o *Ent) float64 {
			if abBig(o) {
				return 0
			}
			return o.HP
		}); t != nil {
			return g.CmdAbility(e, a.Key, t.X, t.Y, t)
		}
		return false
	}
	a = v17OtherAbility("v17_execute", "항목", "", AbCustom, AtEnemy, 20, 1.5)
	a.Only = OnlyBio
	a.Desc = ""
	v17OtherAdd("evx_stp_manisez", a)
	sfAbCustom["v17_execute"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		if t == nil || abBig(t) || t.HP > t.St.HP*.25 {
			return false
		}
		g.abHurt(e.Owner, e.ID, t, t.HP*2)
		return true
	}
	sfAbCustomAI["v17_execute"] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
		if t := g.aiAbTarget(p, e, a, 3, func(o *Ent) float64 {
			if abBig(o) || o.HP > o.St.HP*.25 {
				return 0
			}
			return o.HP
		}); t != nil {
			return g.CmdAbility(e, a.Key, t.X, t.Y, t)
		}
		return false
	}
	v17OtherAdd("fhr_shadow", SFAbility{Key: "v17_shadow_field", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Passive: true})
	v17OtherAdd("fhr_pumifok", SFAbility{Key: "v17_mobile_shield", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Passive: true, Desc: ""})
	v17OtherAdd("cap_stp_heavy vel_stp_harpy", SFAbility{Key: "v17_armor_break", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Passive: true, Desc: "", Est: true})
}
func v17OtherExtraSetup(f *SFFaction) {
	for _, su := range f.Units {
		if strings.HasSuffix(su.Key, "_power") || strings.HasSuffix(su.Key, "_power_autom") {
			su.Note = ""
		}
		if strings.HasSuffix(su.Key, "_cannon") && f.Franchise == "stp" {
			a := v17OtherAbility("v17_deploy", "항목", "", AbCustom, AtSelf, 2, 0)
			a.Desc = ""
			v17OtherAdd(su.Key, a)
		}
		if strings.HasSuffix(su.Key, "_decimator") && su.Src == "expansion" {
			su.Note = strings.ReplaceAll(su.Note, "체력 재생은 미구현", "보호막·체력 재생 구현")
		}
		if su.Key == "cfw_cobra" {
			su.Note = strings.ReplaceAll(su.Note, "고정 모드는 생략", "고정 모드 구현")
		}
		if su.Key == "iloin_loru" || su.Key == "ibrebel_loru" || su.Key == "khv_droneship" {
			su.Note = ""
		}
	}
}
func v17OtherNativeShield(e *Ent) float64 {
	if f := v20RosterNativeShield(e); f > 0 {
		return f
	}
	k := v17OtherKey(e)
	if strings.HasSuffix(k, "_decimator") && sfUnitByID[e.U.ID].Src == "expansion" {
		return .4
	}
	switch k {
	case "spc_fanafad", "spc_fanafad2", "khv_annihilator":
		return .5
	case "cap_stp_trooper", "cap_stp_warden", "cap_stp_kraken", "vel_stp_executioner":
		return .3
	}
	return 0
}
func v17OtherCannon(e *Ent) bool {
	return e.U != nil && strings.HasSuffix(v17OtherKey(e), "_cannon") && abFind(e, "v17_deploy") != nil
}
func (g *Game) v17OtherAfterDamage(src int, t *Ent, dmg float64) {
	e := g.byID[src]
	if e == nil || e.Dead || dmg <= 0 {
		return
	}
	if s := e.V17Other; s != nil && s.OriginalUID != 0 && s.MorphEnd > g.Time {
		s.OriginalHP += dmg
	}
	if e.St != nil && e.St.Rng < 2 && abFind(t, "v17_lightning_field") != nil {
		s := v17OtherState(t)
		s.Lightning = math.Min(300, s.Lightning+dmg*.5)
		g.abHurt(t.Owner, t.ID, e, dmg*.3)
	}
	k := v17OtherKey(e)
	if !t.Dead && (k == "cap_stp_heavy" || k == "vel_stp_harpy") {
		s := v17OtherState(t)
		if s.MarkEnd <= g.Time {
			s.MarkStacks = 0
		}
		s.MarkStacks = math.Min(5, s.MarkStacks+1)
		s.MarkEnd = g.Time + 5
	}
}
