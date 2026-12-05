package main

import (
	"math"
	"strings"
)

func qfDAb(a SFAbility) *SFAbility {
	a.Key = "wcD_" + a.Key
	if a.Orig == "" {
		a.Orig = "세계관"
	}
	if a.Col == (RGB{}) {
		a.Col = hexc(0x8ac7c9)
	}
	return &a
}
func qfDPassive(key, name, desc string) *SFAbility {
	return qfDAb(SFAbility{Key: key, Name: name, Kind: AbCustom, Tgt: AtSelf, Passive: true, Desc: desc})
}
func qfDFormAb(key, name, target string) *SFAbility {
	age := 0
	switch key {
	case "sacrifice", "stone", "crow":
		age = 1
	case "bear":
		age = 2
	case "destroyer":
		age = 3
	}
	return qfDAb(SFAbility{Key: key, Name: name, Kind: AbCustom, Tgt: AtSelf, Cool: 2, Age: age, Unit: target, Desc: ""})
}
func qfDAbilities(fac, key string) []*SFAbility {
	var out []*SFAbility
	switch key {
	case "acolyte":
		out = append(out, qfDFormAb("sacrifice", "항목", fac+"_shade"))
	case "ravener", "stitchbrute":
		out = append(out, qfDAb(SFAbility{Key: "cannibalize", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 8, Range: 4, Dmg: 100, Desc: ""}))
		if key == "stitchbrute" {
			out = append(out, qfDPassive("disease", "항목", ""))
		} else {
			out = append(out, qfDPassive("ravener_frenzy", "항목", ""))
		}
	case "vault_stalker":
		out = append(out, qfDAb(SFAbility{Key: "web", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 12, Range: 7, Only: OnlyAir, Stun: 5, Desc: ""}))
	case "stonewing":
		out = append(out, qfDFormAb("stone", "항목", fac+"_stonewing_stone"))
	case "stonewing_stone":
		out = append(out, qfDFormAb("zozipa", "항목", fac+"_stonewing"), qfDPassive("stone_regen", "항목", ""))
	case "corpse_cart":
		out = append(out, qfDAb(SFAbility{Key: "exhume", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 18, Desc: ""}), qfDPassive("disease", "항목", ""))
	case "necromancer":
		out = append(out, qfDAb(SFAbility{Key: "raise", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 35, Cool: 8, Range: 7, Radius: 3, Unit: fac + "_skeleton", Desc: ""}), qfDAb(SFAbility{Key: "frenzy", Name: "항목", Kind: AbCustom, Tgt: AtAlly, Energy: 25, Cool: 8, Range: 6, Dur: 20, Mul: 1.6, Age: 1, Desc: ""}), qfDAb(SFAbility{Key: "cripple", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Energy: 50, Cool: 18, Range: 7, Radius: 1, Dur: 12, Spd: .35, Mul: .55, Age: 2}))
	case "dufope":
		out = append(out, qfDAb(SFAbility{Key: "curse", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Energy: 20, Cool: 6, Range: 6, Radius: 1, Dur: 15, Mul: .65}), qfDAb(SFAbility{Key: "sipules", Name: "항목", Kind: AbBuff, Tgt: AtAlly, Energy: 35, Cool: 15, Range: 6, Dur: 15, Taken: .5}), qfDAb(SFAbility{Key: "possess", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Energy: 100, Cool: 10, Range: 4, Age: 2, Desc: ""}))
	case "frost_loni":
		out = append(out, qfDPassive("frost_breath", "항목", ""))
	case "shade":
		out = append(out, qfDAb(SFAbility{Key: "shade_hide", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Passive: true, Desc: ""}))
	case "basalt_idol":
		out = append(out, qfDAb(SFAbility{Key: "essence", Name: "항목", Kind: AbHeal, Tgt: AtSelf, Cool: 8, Radius: 5, Dmg: 45}), qfDAb(SFAbility{Key: "spirit_touch", Name: "항목", Kind: AbHeal, Tgt: AtSelf, Cool: 10, Radius: 5, Drain: 30}), qfDFormAb("destroyer", "항목", fac+"_destroyer"))
	case "destroyer":
		out = append(out, qfDPassive("spell_resist", "항목", ""))
		out = append(out, qfDAb(SFAbility{Key: "drink_magic", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 10, Range: 7, Radius: 3, Dmg: 65, Desc: ""}), qfDAb(SFAbility{Key: "absorb_mana", Name: "항목", Kind: AbCustom, Tgt: AtAlly, Cool: 5, Range: 6, Desc: ""}), qfDAb(SFAbility{Key: "orb", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 25, Cool: 4, Range: 6, Radius: 1.4, Dmg: 70}))
	case "doom_rider":
		out = append(out, qfDAb(SFAbility{Key: "death_coil", Name: "항목", Kind: AbHeal, Tgt: AtAlly, Energy: 35, Cool: 6, Range: 7, Dmg: 130}), qfDAb(SFAbility{Key: "death_coil_harm", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 35, Cool: 6, Range: 7, Dmg: 95, Only: OnlyBio}), qfDAb(SFAbility{Key: "death_pact", Name: "항목", Kind: AbCustom, Tgt: AtAlly, Energy: 20, Cool: 20, Range: 5, Desc: ""}), qfDPassive("unholy_aura", "항목", ""), qfDAb(SFAbility{Key: "animate", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 120, Cool: 90, Range: 7, Radius: 5, Dur: 30, Count: 6, Age: 3, Desc: ""}))
	case "frostwight", "nivipuk":
		out = append(out, qfDAb(SFAbility{Key: "beve", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 45, Cool: 9, Range: 7, Radius: 2, Dmg: 95, Dur: 5, Spd: .5}), qfDAb(SFAbility{Key: "frost_armor", Name: "항목", Kind: AbBuff, Tgt: AtAlly, Energy: 25, Cool: 8, Range: 6, Dur: 18, Taken: .65}), qfDAb(SFAbility{Key: "dark_ritual", Name: "항목", Kind: AbCustom, Tgt: AtAlly, Cool: 20, Range: 5, Desc: ""}), qfDAb(SFAbility{Key: "decay", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 120, Cool: 85, Range: 8, Radius: 3.5, Dmg: 350, Dur: 8, Bld: true, Age: 3}))
	case "danoruk", "bonupef":
		out = append(out, qfDAb(SFAbility{Key: "carrion_swarm", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 40, Cool: 9, Range: 7, Radius: 2.2, Dmg: 100}), qfDAb(SFAbility{Key: "sleep", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 30, Cool: 12, Range: 6, Stun: 6}), qfDPassive("vampiric", "항목", ""), qfDAb(SFAbility{Key: "inferno", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 120, Cool: 90, Range: 8, Radius: 2.5, Dmg: 90, Dur: 45, Unit: fac + "_infernal", Age: 3, Desc: ""}))
	case "vault_lord":
		out = append(out, qfDAb(SFAbility{Key: "impale", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 45, Cool: 10, Range: 6, Radius: 2, Dmg: 85, Stun: 2.5}), qfDPassive("carapace", "항목", ""), qfDAb(SFAbility{Key: "beetles", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 25, Cool: 8, Range: 6, Radius: 3, Unit: fac + "_carrion_beetle", Desc: ""}), qfDAb(SFAbility{Key: "tasizi", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Energy: 120, Cool: 90, Radius: 5, Dur: 12, Age: 3, Desc: ""}))
	case "meko":
		out = append(out, qfDAb(SFAbility{Key: "detonate", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 1, Radius: 3, Desc: ""}))
	case "archer":
		out = append(out, qfDPassive("palegi_grace", "항목", ""))
		out = append(out, qfDAb(SFAbility{Key: "mount", Name: "항목", Kind: AbCustom, Tgt: AtAlly, Cool: 2, Range: 2, Desc: ""}), qfDHide())
	case "vuzipot":
		out = append(out, qfDAb(SFAbility{Key: "sentinel", Name: "항목", Kind: AbReveal, Tgt: AtGround, Energy: 20, Cool: 25, Range: 9, Radius: 6, Dur: 40}), qfDPassive("moon_ferape", "항목", ""), qfDHide())
	case "ferape_thrower":
		out = append(out, qfDPassive("vorpal", "항목", ""))
	case "ratusi":
		out = append(out, qfDAb(SFAbility{Key: "abolish", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 25, Cool: 5, Range: 7, Radius: 2, Dmg: 100, Desc: ""}), qfDPassive("slow_poison", "항목", ""), qfDPassive("spell_resist", "항목", ""))
	case "sovenu_claw", "sovenu_bear":
		out = append(out, qfDAb(SFAbility{Key: "roar", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 25, Cool: 18, Radius: 5, Dur: 15, Mul: 1.25}), qfDAb(SFAbility{Key: "rejuvenate", Name: "항목", Kind: AbCustom, Tgt: AtAlly, Energy: 35, Cool: 8, Range: 6, Dur: 10, Dmg: 150, Desc: ""}))
		if key == "sovenu_claw" {
			out = append(out, qfDFormAb("bear", "항목", fac+"_sovenu_bear"))
		} else {
			out = append(out, qfDFormAb("unbear", "항목", fac+"_sovenu_claw"))
		}
	case "stone_labudur":
		out = append(out, qfDPassive("resistant_skin", "항목", ""))
		out = append(out, qfDAb(SFAbility{Key: "taunt", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 12, Radius: 5, Desc: ""}), qfDAb(SFAbility{Key: "binusa", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 15, Range: 3, Radius: 2, Dur: 30, Desc: ""}), qfDPassive("hardened", "항목", ""))
	case "zasalez_rider":
		out = append(out, qfDAb(SFAbility{Key: "dismount", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 2, Desc: ""}))
	case "sovenu_talon", "sovenu_crow":
		out = append(out, qfDAb(SFAbility{Key: "faponi_fire", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Energy: 15, Cool: 5, Range: 7, Radius: 1, Dur: 15, Taken: 1.25}), qfDAb(SFAbility{Key: "nigoro", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 40, Cool: 14, Range: 7, Stun: 5, Age: 2}))
		if key == "sovenu_talon" {
			out = append(out, qfDFormAb("crow", "항목", fac+"_sovenu_crow"))
		} else {
			out = append(out, qfDFormAb("bolita", "항목", fac+"_sovenu_talon"))
		}
	case "sprite_drake":
		out = append(out, qfDPassive("spell_resist", "항목", ""))
		out = append(out, qfDAb(SFAbility{Key: "phase", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 10, Dur: 2, Taken: .05}), qfDAb(SFAbility{Key: "mana_flare", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 22, Dur: 10, Radius: 5, Desc: ""}))
	case "kudepik":
		out = append(out, qfDAb(SFAbility{Key: "corrosive", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 15, Range: 9, Radius: 1.5, Dmg: 180, Bld: true}))
	case "fiend_bapabi", "fiend_form":
		out = append(out, qfDAb(SFAbility{Key: "mana_burn", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 30, Cool: 8, Range: 6, Drain: 70, PerE: 1}), qfDAb(SFAbility{Key: "immolate", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Energy: 30, Cool: 18, Dur: 12, Radius: 2.5, Desc: ""}), qfDPassive("evasion", "항목", ""))
		if key == "fiend_bapabi" {
			out = append(out, qfDAb(SFAbility{Key: "metamorphosis", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Energy: 100, Cool: 90, Dur: 35, Unit: fac + "_fiend_form", Age: 3, Desc: ""}))
		}
	case "keeper":
		out = append(out, qfDAb(SFAbility{Key: "roots", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 30, Cool: 8, Range: 6, Dmg: 60, Stun: 4}), qfDAb(SFAbility{Key: "force_nature", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 45, Cool: 22, Range: 6, Unit: fac + "_segiku", Count: 3, Dur: 40}), qfDPassive("thorns", "항목", ""), qfDAb(SFAbility{Key: "tranquility", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Energy: 100, Cool: 80, Radius: 6, Dur: 12, Age: 3, Desc: ""}))
	case "pitomun", "vudobo":
		out = append(out, qfDAb(SFAbility{Key: "scout_owl", Name: "항목", Kind: AbSummon, Tgt: AtGround, Cool: 30, Range: 9, Unit: fac + "_owl", Count: 1, Dur: 45}), qfDAb(SFAbility{Key: "searing", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 15, Cool: 3, Range: 7, Dmg: 60}), qfDPassive("keenshot", "항목", ""), qfDAb(SFAbility{Key: "dukegut", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 120, Cool: 90, Range: 6, Radius: 6, Dmg: 300, Dur: 10, Age: 3}))
	case "warden":
		out = append(out, qfDAb(SFAbility{Key: "fan", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Energy: 40, Cool: 9, Radius: 3, Dmg: 90}), qfDAb(SFAbility{Key: "blink", Name: "항목", Kind: AbBlink, Tgt: AtGround, Energy: 20, Cool: 8, Range: 7}), qfDAb(SFAbility{Key: "zununag", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Energy: 35, Cool: 9, Range: 6, Dmg: 70, Dur: 10, Desc: ""}), qfDAb(SFAbility{Key: "vengeance", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 120, Cool: 90, Range: 5, Unit: fac + "_effigy", Count: 1, Dur: 45, Age: 3}), qfDHide())
	case "effigy":
		out = append(out, qfDAb(SFAbility{Key: "vengeance_spirit", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 5, Range: 6, Radius: 3, Unit: fac + "_vengeance", Desc: ""}))
	case "infernal":
		out = append(out, qfDPassive("infernal_fire", "항목", ""), qfDPassive("hardened", "항목", ""))
	case "imp":
		out = append(out, qfDAb(SFAbility{Key: "folinav", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 10, Cool: 5, Range: 6, Dmg: 35}))
	case "nonorak", "ridifob", "nibisi":
		out = append(out, qfDAb(SFAbility{Key: "cleave", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 12, Radius: 2, Dmg: 80}))
	case "sekanog", "somebup":
		out = append(out, qfDAb(SFAbility{Key: "drink_mana", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 10, Range: 4, Drain: 50, PerE: 1.2}))
	case "succubus":
		out = append(out, qfDAb(SFAbility{Key: "seduce", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 35, Cool: 15, Range: 6, Stun: 6}), qfDAb(SFAbility{Key: "lash", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 15, Cool: 5, Range: 4, Dmg: 60}))
	case "satyr":
		out = append(out, qfDHide(), qfDAb(SFAbility{Key: "sepumer", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 20, Cool: 6, Range: 6, Dmg: 65}))
	case "warlock":
		out = append(out, qfDRain(), qfDAb(SFAbility{Key: "summon_imps", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 40, Cool: 25, Range: 5, Unit: fac + "_imp", Count: 3, Dur: 35}), qfDAb(SFAbility{Key: "cripple", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Energy: 50, Cool: 18, Range: 7, Radius: 1, Dur: 12, Spd: .35, Mul: .55}))
	case "bidinet":
		out = append(out, qfDRain(), qfDAb(SFAbility{Key: "stomp", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Energy: 30, Cool: 12, Radius: 2.5, Dmg: 70, Stun: 2}), qfDAb(SFAbility{Key: "abolish", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 25, Cool: 5, Range: 7, Radius: 2, Dmg: 100, Desc: ""}))
	case "tunupop":
		out = append(out, qfDAb(SFAbility{Key: "nukares", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 18, Range: 5, Radius: 3, Dmg: 130, Push: 1.5, Bld: true}))
	case "watcher":
		out = append(out, qfDAb(SFAbility{Key: "drink_magic", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 10, Range: 7, Radius: 3, Dmg: 65, Desc: ""}))
	case "dezamig":
		out = append(out, qfDAb(SFAbility{Key: "futofu", Name: "항목", Kind: AbHeal, Tgt: AtAlly, Energy: 25, Cool: 7, Range: 6, Dmg: 100}))
	case "niririm":
		out = append(out, qfDAb(SFAbility{Key: "papatiz", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Energy: 60, Cool: 15, Range: 8, Dmg: 260}), qfDAb(SFAbility{Key: "doom", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Energy: 60, Cool: 30, Range: 6, Dur: 20, Unit: fac + "_bidinet", Desc: ""}), qfDAb(SFAbility{Key: "rain_kdaux", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 130, Cool: 100, Range: 8, Unit: fac + "_infernal", Count: 3, Dur: 40}))
	case "sibigak":
		out = append(out, qfDRain(), qfDAb(SFAbility{Key: "darkness", Name: "항목", Kind: AbBlast, Tgt: AtGround, Energy: 100, Cool: 45, Range: 8, Radius: 4, Dmg: 220, Spd: .4, Dur: 6}), qfDAb(SFAbility{Key: "tomegob", Name: "항목", Kind: AbSummon, Tgt: AtGround, Energy: 80, Cool: 55, Range: 7, Unit: fac + "_bidinet", Count: 2, Dur: 40}))
	case "gofupun":
		out = append(out, qfDAb(SFAbility{Key: "nukares", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 18, Range: 5, Radius: 3, Dmg: 130, Push: 1.5, Bld: true}), qfDAb(SFAbility{Key: "satode", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Energy: 50, Cool: 35, Radius: 5, Dur: 15, Mul: 1.4, Taken: .8}), qfDAb(SFAbility{Key: "doom", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Energy: 60, Cool: 30, Range: 6, Dur: 20, Unit: fac + "_bidinet", Desc: ""}))
	}
	return out
}
func qfDHide() *SFAbility {
	return qfDAb(SFAbility{Key: "hide", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 20, Dur: 12, Desc: ""})
}
func qfDRain() *SFAbility {
	return qfDAb(SFAbility{Key: "rain", Name: "항목", Kind: AbStorm, Tgt: AtGround, Energy: 50, Cool: 20, Range: 7, Radius: 3, Dmg: 180, Dur: 6, Bld: true})
}

func init() {
	for _, key := range []string{"sacrifice", "cannibalize", "stone", "zozipa", "exhume", "raise", "frenzy", "possess", "destroyer", "drink_magic", "absorb_mana", "death_pact", "animate", "dark_ritual", "inferno", "beetles", "tasizi", "detonate", "mount", "dismount", "abolish", "rejuvenate", "bear", "unbear", "taunt", "binusa", "eat_tree", "crow", "bolita", "mana_flare", "immolate", "metamorphosis", "tranquility", "zununag", "vengeance_spirit", "doom"} {
		sfAbCustom["wcD_"+key] = qfDCast
		sfAbCustomAI["wcD_"+key] = qfDAI
	}
	sfUnitOnDeathHooks = append(sfUnitOnDeathHooks, qfDOnDeath)
	sfUnitAfterWeaponDamageHooks = append(sfUnitAfterWeaponDamageHooks, qfDAfterDamage)
	sfUnitTickHooks = append(sfUnitTickHooks, qfDTick)
	sfTickHooks = append(sfTickHooks, qfDWorldTick)
}
func qfDHas(e *Ent, key string) bool {
	if e == nil || e.U == nil {
		return false
	}
	return abFind(e, "wcD_"+key) != nil
}
func qfDForm(g *Game, e *Ent, key string) bool {
	uid := g.abUnitID(e, key)
	u := GD.Units[uid]
	if u == nil {
		return false
	}
	if !u.Fly && !g.Map.Passable(int(e.X), int(e.Y), u.Cat == "ship") {
		return false
	}
	hp := e.HP / math.Max(1, e.St.HP)
	e.U = u
	e.St = entStats(g.P[e.Owner], e)
	e.HP = math.Max(1, hp*e.St.HP)
	e.Shield = math.Min(e.Shield, e.St.Shield)
	e.Path = nil
	e.Ord = OIdle
	e.Moving = false
	e.FormSpd = 0
	g.dirty = true
	return true
}
func qfDGrave(g *Game, x, y, r float64, owner int) int {
	best := -1
	dist := r
	for i, v := range g.V17Other.Graves {
		if v.Automaton || g.Time-v.T > 90 || owner >= 0 && v.Owner != owner {
			continue
		}
		if d := math.Hypot(v.X-x, v.Y-y); d <= dist {
			best, dist = i, d
		}
	}
	return best
}
func qfDTakeGrave(g *Game, i int) V17OtherGrave {
	v := g.V17Other.Graves[i]
	g.V17Other.Graves = append(g.V17Other.Graves[:i], g.V17Other.Graves[i+1:]...)
	return v
}

func qfDCanAnimate(g *Game, owner int, v V17OtherGrave) bool {
	if v.Automaton || GD.Units[v.UID] == nil || g.Time-v.T > 90 {
		return false
	}
	if su := sfUnitByID[v.UID]; su != nil && (su.Role == RLeader || ith17MorphOnly[su.Key] || strings.HasPrefix(su.Key, "v21_mobile_")) {
		return false
	}

	for _, id := range []int{owner, v.Owner} {
		if id >= 0 && id < len(g.P) && g.P[id] != nil && productionLimited(g.P[id], v.UID) {
			return false
		}
	}
	return true
}
func qfDSpawn(g *Game, e *Ent, key string, n int, x, y, life float64) int {
	uid := g.abUnitID(e, key)
	if uid == 0 {
		return 0
	}
	made := 0
	for i := 0; i < n; i++ {
		sx, sy := x+float64(i%2)*.6, y+float64(i/2)*.6
		if !GD.Units[uid].Fly {
			px, py, ok := g.Map.FreeNear(int(sx), int(sy), false)
			if !ok {
				continue
			}
			sx, sy = float64(px)+.5, float64(py)+.5
		}
		o := g.SpawnUnit(e.Owner, uid, sx, sy)
		if o == nil {
			continue
		}
		if life > 0 {
			o.Expire = g.Time + life
		}
		made++
	}
	return made
}
func qfDDispel(g *Game, e *Ent, x, y, r, dmg float64) int {
	n := 0
	for _, o := range g.Kuli {
		if o.Dead || o.Owner < 0 || o.T != EUnit || o.In != 0 || math.Hypot(o.X-x, o.Y-y) > r {
			continue
		}
		enemy := g.P[e.Owner].Enemy(o.Owner)
		if o.Ab != nil {
			s := o.Ab
			changed := false
			if enemy {
				if s.AtkT > g.Time && s.AtkMul > 1 {
					s.AtkT = 0
					changed = true
				}
				if s.SpdT > g.Time && s.SpdMul > 1 {
					s.SpdT = 0
					changed = true
				}
				if s.TakenT > g.Time && s.TakenMul < 1 {
					s.TakenT = 0
					changed = true
				}
				if s.HideT > g.Time {
					s.HideT = 0
					changed = true
				}
			}
			if !enemy {
				if s.AtkT > g.Time && s.AtkMul < 1 {
					s.AtkT = 0
					changed = true
				}
				if s.SpdT > g.Time && s.SpdMul < 1 {
					s.SpdT = 0
					changed = true
				}
				if s.TakenT > g.Time && s.TakenMul > 1 {
					s.TakenT = 0
					changed = true
				}
				for _, k := range []string{"qfD:poison", "qfD:doom", "qfD:frenzy"} {
					if s.Cool[k] > g.Time {
						delete(s.Cool, k)
						changed = true
					}
				}
			}
			if changed {
				n++
			}
		}
		if enemy && o.Expire > g.Time {
			g.abHurt(e.Owner, e.ID, o, dmg)
			n++
		}
	}
	return n
}
func qfDCast(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	key := strings.TrimPrefix(a.Key, "wcD_")
	s := ith17St(g, e)
	switch key {
	case "sacrifice", "stone", "zozipa", "destroyer", "bear", "unbear", "crow", "bolita":
		return qfDForm(g, e, a.Unit)
	case "cannibalize":
		i := qfDGrave(g, e.X, e.Y, 4, -1)
		if i < 0 || e.HP >= e.St.HP {
			return false
		}
		qfDTakeGrave(g, i)
		e.HP = math.Min(e.St.HP, e.HP+100)
		return true
	case "exhume":
		n := 0
		for _, v := range g.V17Other.Graves {
			if v.Owner == e.Owner && v.UID == sfByKey["fva_warlords"].ID("fva_warlords_ravener") && math.Hypot(v.X-e.X, v.Y-e.Y) < 3 {
				n++
			}
		}
		if n >= 3 {
			return false
		}
		g.V17Other.Graves = append(g.V17Other.Graves, V17OtherGrave{Owner: e.Owner, UID: sfByKey["fva_warlords"].ID("fva_warlords_ravener"), X: e.X, Y: e.Y, T: g.Time})
		return true
	case "raise", "beetles", "vengeance_spirit":
		i := qfDGrave(g, x, y, a.Radius, -1)
		if i < 0 {
			return false
		}
		v := g.V17Other.Graves[i]
		n, life := 2, 40.0
		if key == "vengeance_spirit" {
			n, life = 1, 25
		}
		if key == "beetles" {
			life = 45
		}
		if qfDSpawn(g, e, a.Unit, n, v.X, v.Y, life) == 0 {
			return false
		}
		qfDTakeGrave(g, i)
		if key == "raise" && g.P[e.Owner].Age >= 2 {
			for j := len(g.Kuli) - 1; j >= 0; j-- {
				o := g.Kuli[j]
				if o.Owner == e.Owner && ith17Key(o) == a.Unit && o.Expire == g.Time+life {
					qfDForm(g, o, "fva_warlords_skeletal_mage")
					break
				}
			}
		}
		return true
	case "frenzy":
		if t == nil || t == e || t.Owner < 0 || !g.Allied(e.Owner, t.Owner) || t.T != EUnit {
			return false
		}
		g.abMods(t, a)
		ith17St(g, t).Cool["qfD:frenzy"] = g.Time + a.Dur
		return true
	case "possess":
		if t == nil || t.Owner < 0 || !g.P[e.Owner].Enemy(t.Owner) || t.T != EUnit || abBig(t) || abMech(t) || qfDHas(t, "resistant_skin") || ith17Protected(g, t) || v20RosterControlImmune(t) {
			return false
		}
		old := t.Owner
		g.abTakeOver(e, t, 0, a.Col)
		if t.Owner == old {
			return false
		}
		g.removeQuiet(e)
		return true
	case "drink_magic", "abolish":
		n := qfDDispel(g, e, x, y, a.Radius, a.Dmg)
		if key == "drink_magic" && n > 0 {
			e.HP = math.Min(e.St.HP, e.HP+float64(n)*30)
			s.Energy = math.Min(abEMax, s.Energy+float64(n)*20)
		}
		return n > 0
	case "absorb_mana":
		if t == nil || t == e || !g.Allied(e.Owner, t.Owner) || t.Ab == nil {
			return false
		}
		n := math.Min(50, math.Min(t.Ab.Energy, abEMax-s.Energy))
		if n <= 0 {
			return false
		}
		t.Ab.Energy -= n
		s.Energy += n
		return true
	case "death_pact", "dark_ritual":
		if t == nil || t == e || t.Owner != e.Owner || t.T != EUnit || t.U.FacKey != "fva_warlords" || abBig(t) {
			return false
		}
		hp := t.St.HP
		g.kill(t, -1)
		if key == "death_pact" {
			e.HP = math.Min(e.St.HP, e.HP+.6*hp)
		} else {
			s.Energy = math.Min(abEMax, s.Energy+math.Min(100, .6*hp))
		}
		return true
	case "animate":
		n := 0
		for i := 0; i < len(g.V17Other.Graves) && n < a.Count; {
			v := g.V17Other.Graves[i]
			if !qfDCanAnimate(g, e.Owner, v) || math.Hypot(v.X-x, v.Y-y) > a.Radius {
				i++
				continue
			}
			px, py, ok := g.Map.FreeNear(int(v.X), int(v.Y), false)
			if !ok {
				i++
				continue
			}
			o := g.SpawnUnit(e.Owner, v.UID, float64(px)+.5, float64(py)+.5)
			if o == nil {
				i++
				continue
			}
			o.Expire = g.Time + a.Dur
			g.abMods(o, &SFAbility{Taken: .1, Dur: a.Dur})
			qfDTakeGrave(g, i)
			n++
		}
		return n > 0
	case "inferno":
		if qfDSpawn(g, e, a.Unit, 1, x, y, a.Dur) == 0 {
			return false
		}
		for _, o := range g.abEnemiesIn(g.P[e.Owner], x, y, a.Radius, OnlyAll, false) {
			g.abHurt(e.Owner, e.ID, o, a.Dmg)
			o.StunT = math.Max(o.StunT, g.Time+2)
		}
		return true
	case "tasizi", "immolate", "mana_flare", "tranquility":
		s.Cool["qfD:"+key] = g.Time + a.Dur
		return true
	case "detonate":
		qfDDispel(g, e, e.X, e.Y, a.Radius, 150)
		for _, o := range g.abEnemiesIn(g.P[e.Owner], e.X, e.Y, a.Radius, OnlyAll, false) {
			if o.Ab != nil {
				o.Ab.Energy = math.Max(0, o.Ab.Energy-60)
			}
		}
		g.removeQuiet(e)
		return true
	case "mount":
		if t == nil || t.Owner != e.Owner || ith17Key(t) != "fva_nightwood_zasalez" || e.In != 0 || len(t.Inside) > 0 {
			return false
		}
		if !qfDForm(g, t, "fva_nightwood_zasalez_rider") {
			return false
		}
		e.In = t.ID
		e.Path = nil
		e.Ord = OIdle
		t.Inside = append(t.Inside, e.ID)
		ith17St(g, t).Cool["qfD:rider"] = float64(e.ID)
		return true
	case "dismount":
		id := int(s.Cool["qfD:rider"])
		r := g.E(id)
		if r == nil {
			return false
		}
		px, py, ok := g.Map.FreeNear(int(e.X), int(e.Y), false)
		if !ok {
			return false
		}
		r.In = 0
		r.X, r.Y = float64(px)+.5, float64(py)+.5
		r.Ord = OIdle
		e.Inside = nil
		delete(s.Cool, "qfD:rider")
		return qfDForm(g, e, "fva_nightwood_zasalez")
	case "rejuvenate":
		if t == nil || t.Owner < 0 || !g.Allied(e.Owner, t.Owner) || t.T != EUnit {
			return false
		}
		ith17St(g, t).Cool["qfD:rejuvenate"] = g.Time + a.Dur
		return true
	case "taunt":
		n := 0
		for _, o := range g.abEnemiesIn(g.P[e.Owner], e.X, e.Y, a.Radius, OnlyAll, false) {
			if !o.Flies() && o.St.Atk > 0 {
				o.Ord, o.Tgt, o.AutoTgt = OAttack, e.ID, false
				n++
			}
		}
		return n > 0
	case "binusa", "eat_tree":
		var tree *Ent
		for _, o := range g.Kuli {
			if !o.Dead && o.T == ENature && o.NK == NTree && math.Hypot(o.CX()-x, o.CY()-y) <= 2 {
				tree = o
				break
			}
		}
		if tree == nil {
			return false
		}
		g.removeQuiet(tree)
		if key == "eat_tree" {
			e.HP = math.Min(e.St.HP, e.HP+a.Dmg)
		} else {
			g.abMods(e, &SFAbility{Mul: 1.35, Dur: a.Dur})
		}
		return true
	case "metamorphosis":
		orig := e.U.ID
		if !qfDForm(g, e, a.Unit) {
			return false
		}
		s.Cool["qfD:formEnd"] = g.Time + a.Dur
		s.Cool["qfD:formUID"] = float64(orig)
		return true
	case "zununag":
		if t == nil {
			return false
		}
		g.abHurt(e.Owner, e.ID, t, a.Dmg)
		if !t.Dead {
			ts := ith17St(g, t)
			ts.Cool["qfD:poison"] = g.Time + a.Dur
			ts.Cool["qfD:poisonDPS"] = 4
			ts.Cool["qfD:poisonOwner"] = float64(e.Owner)
			g.abMods(t, &SFAbility{Spd: .6, Dur: a.Dur})
		}
		return true
	case "doom":
		if t == nil || abBig(t) || t.T != EUnit {
			return false
		}
		ts := ith17St(g, t)
		ts.Cool["qfD:doom"] = g.Time + a.Dur
		ts.Cool["qfD:doomOwner"] = float64(e.Owner)
		ts.Cool["qfD:doomCaster"] = float64(e.ID)
		return true
	}
	return false
}
func qfDAI(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
	key := strings.TrimPrefix(a.Key, "wcD_")
	switch key {
	case "sacrifice":
		return false
	case "mount":
		for _, o := range g.Kuli {
			if o.Owner == e.Owner && ith17Key(o) == "fva_nightwood_zasalez" && o.Alive() && math.Hypot(o.X-e.X, o.Y-e.Y) < 2 {
				return g.CmdAbility(e, a.Key, o.X, o.Y, o)
			}
		}
		return false
	case "dismount":
		return false
	case "eat_tree", "binusa":
		if key == "eat_tree" && e.HP > e.St.HP*.8 {
			return false
		}
		for _, o := range g.Kuli {
			if !o.Dead && o.T == ENature && o.NK == NTree && math.Hypot(o.CX()-e.X, o.CY()-e.Y) <= a.Range {
				return g.CmdAbility(e, a.Key, o.CX(), o.CY(), nil)
			}
		}
		return false
	case "tranquility":
		for _, o := range g.Kuli {
			if o.Alive() && o.T == EUnit && o.Owner >= 0 && g.Allied(e.Owner, o.Owner) && o.HP < o.St.HP*.7 && math.Hypot(o.X-e.X, o.Y-e.Y) <= a.Radius {
				return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
			}
		}
		return false
	case "cannibalize":
		return e.HP < e.St.HP*.7 && g.CmdAbility(e, a.Key, e.X, e.Y, nil)
	case "stone":
		return e.HP < e.St.HP*.4 && g.CmdAbility(e, a.Key, e.X, e.Y, nil)
	case "zozipa":
		return e.HP > e.St.HP*.9 && g.CmdAbility(e, a.Key, e.X, e.Y, nil)
	case "unbear", "bolita":
		return false
	case "raise", "beetles", "vengeance_spirit", "animate":
		i := qfDGrave(g, e.X, e.Y, a.Range, -1)
		if key == "animate" {
			i = -1
			near := a.Range
			for j, grave := range g.V17Other.Graves {
				if distance := math.Hypot(grave.X-e.X, grave.Y-e.Y); qfDCanAnimate(g, e.Owner, grave) && distance <= near {
					i, near = j, distance
				}
			}
		}
		if i < 0 {
			return false
		}
		v := g.V17Other.Graves[i]
		return g.CmdAbility(e, a.Key, v.X, v.Y, nil)
	case "frenzy", "rejuvenate", "absorb_mana", "death_pact", "dark_ritual":
		for _, o := range g.Kuli {
			if o != e && o.Alive() && o.Owner == e.Owner && o.T == EUnit && math.Hypot(o.X-e.X, o.Y-e.Y) <= a.Range {
				if key == "rejuvenate" && o.HP >= o.St.HP*.7 {
					continue
				}
				if key == "frenzy" && o.St.Atk < 8 {
					continue
				}
				if (key == "death_pact" || key == "dark_ritual") && (e.HP > e.St.HP*.6 && g.abSt(e).Energy > 40) {
					continue
				}
				if g.CmdAbility(e, a.Key, o.X, o.Y, o) {
					return true
				}
			}
		}
		return false
	case "exhume":
		return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
	}
	enemies := g.abEnemiesIn(p, e.X, e.Y, math.Max(5, a.Range), OnlyAll, false)
	if len(enemies) == 0 {
		return false
	}
	t := enemies[0]
	if a.Tgt == AtSelf {
		return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
	}
	if a.Tgt == AtAlly {
		return false
	}
	return g.CmdAbility(e, a.Key, t.X, t.Y, t)
}
