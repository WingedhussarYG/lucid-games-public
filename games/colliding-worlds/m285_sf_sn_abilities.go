package main

import (
	"fmt"
	"math"
)

func qgAbility(key, name, orig string, kind, tgt int) *SFAbility {
	return &SFAbility{Key: key, Name: name, Orig: orig, Kind: kind, Tgt: tgt, Range: 9, Cool: 28, Energy: 40, Col: hexc(0x70e9ed), Add: true}
}
func qgStrike(key, name, orig string, dmg, radius float64) *SFAbility {
	a := qgAbility(key, name, orig, AbBlast, AtGround)
	a.Dmg = dmg
	a.Radius = radius
	a.Bld = true
	return a
}
func qgRay(key, name, orig string, dmg float64) *SFAbility {
	a := qgAbility(key, name, orig, AbBolt, AtEnemy)
	a.Dmg = dmg
	return a
}
func qgBoost(key, name, orig string, mul, spd, taken, dur float64) *SFAbility {
	a := qgAbility(key, name, orig, AbBuff, AtSelf)
	a.Mul = mul
	a.Spd = spd
	a.Taken = taken
	a.Dur = dur
	return a
}
func qgRepair() *SFAbility {
	a := qgAbility("sn_repair", "항목", "", AbHeal, AtAlly)
	a.Dmg = 130
	a.Range = 6
	a.Cool = 18
	a.Only = OnlyMech
	return a
}
func qgNuke() *SFAbility {
	a := qgStrike("sn_atomic_bazooka", "항목", "", 260, 3)
	a.Energy = 150
	a.Cool = 120
	a.Range = 12
	a.Col = hexc(0xffd489)
	return a
}
func qgLockdown() *SFAbility {
	a := qgRay("sn_lockdown", "항목", "", 0)
	a.Only = OnlyMech
	a.Stun = 8
	a.Energy = 70
	return a
}
func qgCloak(key, name string) *SFAbility {
	a := qgAbility(key, name, "", AbCloak, AtSelf)
	a.Energy = 25
	a.Dur = 0
	a.Drain = 2
	a.Cool = 3
	return a
}
func qgMinefield() *SFAbility {
	a := qgAbility("sn_zobe_mines", "항목", "", AbCustom, AtGround)
	a.Range = 3
	a.Cool = 1
	a.Energy = 0
	a.Desc = ""
	sfAbCustom[a.Key] = sc17Mine
	sfAbCustomAI[a.Key] = sc17CombatAI
	return a
}

func qgOverdrive() *SFAbility {
	a := qgAbility("sn_overdrive", "항목", "", AbCustom, AtSelf)
	a.Energy = 0
	a.Cool = 18
	a.Dur = 11
	a.Spd = 1.5
	a.Desc = ""
	sfAbCustom[a.Key] = sc17Stim
	sfAbCustomAI[a.Key] = sc17CombatAI
	return a
}
func qgRestore() *SFAbility {
	a := qgAbility("sn_restore", "항목", "", AbCustom, AtAlly)
	a.Only = OnlyMech
	a.Energy = 50
	a.Cool = 10
	a.Range = 6
	a.Desc = ""
	sfAbCustom[a.Key] = sfAbCustom["restoration"]
	sfAbCustomAI[a.Key] = sfAbCustomAI["restoration"]
	return a
}
func qgOpticalFlare() *SFAbility {
	a := qgRay("sn_optical_flare", "항목", "", 0)
	a.Mul = 0.5
	a.Dur = 15
	return a
}
func qgMineStorm() *SFAbility {
	a := qgAbility("sn_chain_barrage", "항목", "", AbStorm, AtGround)
	a.Dmg = 150
	a.Dur = 5
	a.Radius = 2.5
	a.Energy = 75
	return a
}
func qgDecoy() *SFAbility {
	a := qgAbility("sn_decoy", "항목", "", AbCustom, AtAlly)
	a.Energy = 80
	a.Dur = 45
	a.Count = 2
	a.Desc = ""
	sfAbCustom[a.Key] = sfAbCustom["hallucination"]
	sfAbCustomAI[a.Key] = sfAbCustomAI["hallucination"]
	return a
}
func qgFeedback() *SFAbility {
	a := qgRay("sn_feedback", "항목", "", 0)
	a.Drain = 100
	a.PerE = 0.7
	a.Only = OnlyEnergy
	return a
}
func qgReinforcements() *SFAbility {
	a := qgAbility("sn_subu_drop", "항목", "", AbSummon, AtGround)
	a.Unit = "sn_bt_subu"
	a.Count = 2
	a.Dur = 30
	a.Energy = 100
	a.Cool = 55
	return a
}
func qgNanocorrosion() *SFAbility {
	a := qgAbility("sn_particle_erosion", "항목", "", AbStorm, AtGround)
	a.Dmg = 190
	a.Dur = 8
	a.Radius = 3
	a.Energy = 90
	return a
}
func qgRecharge() *SFAbility {
	a := qgAbility("sn_particle_recharge", "항목", "", AbHeal, AtSelf)
	a.Energy = 0
	a.Cool = 70
	a.Drain = 80
	return a
}
func qgGrenade() *SFAbility {
	return qgStrike("sn_ground_grenade", "항목", "", 85, 1.6)
}
func qgBarrier() *SFAbility {
	return qgBoost("sn_sutiku", "항목", "", 1, 1, 0.45, 10)
}
func qgEMP() *SFAbility {
	a := qgStrike("sn_emp", "항목", "", 20, 2.5)
	a.Drain = 120
	a.Stun = 2
	a.Energy = 70
	return a
}
func qgRadiation() *SFAbility {
	a := qgAbility("sn_irradiate", "항목", "", AbStorm, AtGround)
	a.Dmg = 150
	a.Dur = 6
	a.Radius = 2
	a.Only = OnlyBio
	a.Col = hexc(0xa0e45d)
	return a
}
func qgMegaParticle() *SFAbility {
	a := qgRay("sn_mega_particle", "항목", "", 280)
	a.Energy = 100
	a.Cool = 55
	a.Range = 11
	return a
}
func qgBeamSaber() *SFAbility {
	a := qgStrike("sn_beam_blade", "항목", "", 110, 1.6)
	a.Range = 2.5
	a.Cool = 20
	return a
}
func qgBegibo() *SFAbility {
	return qgBoost("sn_lisiga", "항목", "", 1.3, 1.25, 0.65, 12)
}
func qgFlash() *SFAbility {
	a := qgStrike("sn_scattering", "항목", "", 15, 2.3)
	a.Stun = 2
	a.Spd = 0.65
	a.Dur = 6
	a.Range = 6
	return a
}
func qgChainMine() *SFAbility {
	a := qgStrike("sn_chain_mine", "항목", "", 160, 1.8)
	a.Range = 6
	a.Cool = 40
	return a
}
func qgBazooka() *SFAbility {
	return qgStrike("sn_hyper_bazooka", "항목", "", 95, 1.7)
}
func qgHeatRod() *SFAbility {
	a := qgRay("sn_heat_lash", "항목", "", 75)
	a.Stun = 3
	a.Range = 4
	return a
}
func qgBedezak() *SFAbility {
	a := qgAbility("sn_bedezak_jam", "항목", "", AbControl, AtEnemy)
	a.Dur = 12
	a.Only = OnlyMech
	a.Energy = 100
	a.Cool = 60
	return a
}
func qgWiredArm() *SFAbility {
	a := qgRay("sn_wired_arm", "항목", "", 120)
	a.Stun = 2
	a.Push = -2
	return a
}
func qgFleetCloak() *SFAbility {
	a := qgAbility("sn_fleet_cloak", "항목", "", AbCloak, AtSelf)
	a.Radius = 5
	a.Dur = 15
	a.Energy = 80
	a.Cool = 45
	return a
}
func qgStasis() *SFAbility {
	a := qgStrike("sn_stasis", "항목", "", 0, 2)
	a.Stun = 6
	a.Energy = 85
	a.Cool = 40
	return a
}
func qgRecall() *SFAbility {
	a := qgAbility("sn_recall", "항목", "", AbRecall, AtGround)
	a.Range = 30
	a.Radius = 4
	a.Energy = 100
	a.Cool = 60
	return a
}
func qgDisruption() *SFAbility {
	a := qgAbility("sn_disruption", "항목", "", AbDebuff, AtGround)
	a.Radius = 3
	a.Dur = 10
	a.Mul = 0.35
	a.Cool = 35
	return a
}
func qgDikizu(key, name string) *SFAbility {
	a := qgAbility(key, name, "", AbStorm, AtGround)
	a.Dmg = 170
	a.Radius = 2.2
	a.Dur = 5
	a.Col = hexc(0xf78eac)
	return a
}
func qgPobugoField() *SFAbility {
	a := qgBoost("sn_pobugo_field", "항목", "", 1.15, 1, 0.4, 9)
	a.Energy = 80
	a.Cool = 45
	return a
}
func qgTorpedo() *SFAbility {
	a := qgStrike("sn_hand_missile", "항목", "", 100, 1.5)
	a.Range = 7
	return a
}
func qgAmbush() *SFAbility {
	a := qgBoost("sn_claw_ambush", "항목", "", 1.7, 1.4, 0.8, 8)
	return a
}
func qgShieldMissile() *SFAbility {
	return qgStrike("sn_fivo_shield", "항목", "", 100, 1.8)
}
func qgAfterburner() *SFAbility {
	a := qgBoost("sn_afterburner", "항목", "", 1, 1.8, 0.85, 7)
	a.Energy = 25
	a.Cool = 25
	return a
}
func qgParasite() *SFAbility {
	a := qgAbility("sn_tracking", "항목", "", AbReveal, AtGround)
	a.Radius = 7
	a.Dur = 25
	a.Range = 18
	a.Energy = 30
	return a
}
func qgEnsnare() *SFAbility {
	a := qgAbility("sn_thruster_jam", "항목", "", AbDebuff, AtGround)
	a.Radius = 3
	a.Spd = 0.45
	a.Dur = 10
	return a
}
func qgBeamStorm() *SFAbility {
	a := qgAbility("sn_diffuse_beam", "항목", "", AbStorm, AtGround)
	a.Dmg = 190
	a.Dur = 5
	a.Radius = 2.6
	a.Energy = 75
	a.Cool = 40
	return a
}
func qgFELOField() *SFAbility {
	a := qgBoost("sn_felo_field", "항목", "", 1, 1, 0.45, 10)
	a.Radius = 3
	a.Only = OnlyMech
	return a
}
func qgFELOParticle() *SFAbility {
	a := qgAbility("sn_felo_cloud", "항목", "", AbDebuff, AtGround)
	a.Radius = 3
	a.Mul = 0.6
	a.Spd = 0.75
	a.Dur = 10
	return a
}
func qgMace() *SFAbility {
	a := qgRay("sn_mace", "항목", "", 180)
	a.Stun = 2
	a.Range = 3
	return a
}
func qgLimiter() *SFAbility {
	return qgBoost("sn_limiter", "항목", "", 1.6, 1.4, 1.1, 10)
}
func qgFullBurst() *SFAbility {
	a := qgStrike("sn_full_volley", "항목", "", 150, 2.5)
	a.Cool = 40
	return a
}
func qgScythe() *SFAbility {
	a := qgStrike("sn_beam_scythe", "항목", "", 145, 2)
	a.Range = 3
	return a
}
func qgDragonFang() *SFAbility {
	a := qgRay("sn_dragon_fang", "항목", "", 145)
	a.Range = 5
	a.Stun = 1.5
	return a
}
func qgTwinBuster() *SFAbility {
	a := qgStrike("sn_twin_buster", "항목", "", 250, 2.5)
	a.Range = 12
	a.Energy = 100
	a.Cool = 65
	return a
}
func qgSatellite() *SFAbility {
	a := qgStrike("sn_satellite", "항목", "", 300, 3)
	a.Range = 16
	a.Energy = 150
	a.Cool = 100
	return a
}
func qgMoonlight() *SFAbility {
	a := qgAbility("sn_moonlight", "항목", "", AbStorm, AtGround)
	a.Dmg = 300
	a.Dur = 8
	a.Radius = 4
	a.Energy = 150
	a.Cool = 100
	a.Spd = 0.65
	a.Col = hexc(0xb0a5fa)
	return a
}
func qgIFField() *SFAbility {
	a := qgRay("sn_if_bunker", "항목", "", 140)
	a.Stun = 3
	a.Range = 4
	return a
}
func qgHighMAT() *SFAbility { return qgDikizu("sn_highmat", "항목") }
func qgGomiba() *SFAbility {
	a := qgRay("sn_gomiba", "항목", "", 210)
	a.Range = 3
	a.Cool = 40
	return a
}
func qgTransAm() *SFAbility {
	a := qgBoost("sn_trans_am", "항목", "", 1.55, 1.6, 0.85, 10)
	a.Cool = 50
	a.Energy = 60
	a.Col = hexc(0xff627d)
	return a
}
func qgSniperShot() *SFAbility {
	a := qgRay("sn_felo_sniper", "항목", "", 160)
	a.Range = 14
	a.Cool = 30
	return a
}
func qgRaiserSword() *SFAbility {
	a := qgStrike("sn_raiser_sword", "항목", "", 240, 2.4)
	a.Range = 10
	a.Cool = 60
	a.Energy = 100
	return a
}
func qgScissors() *SFAbility {
	a := qgRay("sn_scissor", "항목", "", 170)
	a.Range = 3
	a.Stun = 2
	return a
}
func qgGUND() *SFAbility { return qgDikizu("sn_frame_drones", "항목") }
func qgOverride() *SFAbility {
	a := qgStrike("sn_sandevo", "항목", "", 35, 3)
	a.Only = OnlyMech
	a.Stun = 5
	a.Drain = 100
	a.Energy = 100
	a.Cool = 50
	return a
}
func qgBeamJavelin() *SFAbility {
	a := qgRay("sn_javelin", "항목", "", 145)
	a.Range = 5
	return a
}
func qgVOZO() *SFAbility {
	a := qgBoost("sn_vozo", "항목", "", 1.6, 1.3, 0.7, 12)
	a.Energy = 80
	a.Cool = 60
	return a
}
func qgHighMobility() *SFAbility {
	return qgBoost("sn_tazoru_boost", "항목", "", 1.25, 1.75, 0.7, 9)
}
func qgQuadDikizu() *SFAbility { return qgDikizu("sn_quad_dikizu", "항목") }
func qgDODS() *SFAbility {
	a := qgRay("sn_dods", "항목", "", 110)
	a.Range = 10
	return a
}
func qgPhoton() *SFAbility {
	a := qgStrike("sn_photon", "항목", "", 220, 3)
	a.Energy = 110
	a.Cool = 70
	return a
}
func qgGodFinger() *SFAbility {
	a := qgRay("sn_radiant_palm", "항목", "", 250)
	a.Range = 3
	a.Stun = 2
	a.Cool = 50
	a.Energy = 80
	a.Col = hexc(0xffa046)
	return a
}

func qgTransform(f *SFFaction, base *SFUnit, key, name, model string, fly, still bool, rng float64) {
	alt := *base
	alt.Key = key
	alt.Name = name
	alt.Bld = NumBKinds
	alt.ID = 0
	alt.U = nil

	alt.Abilities = append([]*SFAbility(nil), base.Abilities...)
	alt.Fly = fly
	alt.Rng = rng
	alt.Spd = 1.8
	if base.Hero {
		alt.Line = base.Line
	} else {
		alt.Line = ""
	}
	prev := base.Tune
	alt.Tune = func(d *UnitData) {
		if prev != nil {
			prev(d)
		}
		d.Fly = fly
		if fly {
			d.Cat = "air"
			d.Alt = 2
			d.AA = 1
		} else {
			d.Cat = "vehicle"
		}
		if still {
			d.Spd = 0
			d.Rng = rng
			d.MinR = 3
			d.Atk = 45
			d.Attacks = [][2]int{{clsPierce, 45}}
			d.Blast = 1.2
		}
	}
	if still {
		alt.Role = RArtillery
		alt.Spd = 0.001
	}
	a := f.U(alt)
	sc17MorphOnly[key] = true
	for _, p := range [][2]*SFUnit{{base, a}, {a, base}} {
		ab := qgAbility("sn_mode_"+p[1].Key, fmt.Sprintf("%s 전환", p[1].Name), "", AbCustom, AtSelf)
		ab.Energy = 0
		ab.Cool = 5
		ab.Dur = 2
		ab.Unit = p[1].Key
		ab.Age = p[1].Age
		ab.Desc = ""
		p[0].Abilities = append(p[0].Abilities, ab)
		sfAbCustom[ab.Key] = qgMorph
		sfAbCustomAI[ab.Key] = qgMorphAI
	}
}
func qgMorph(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	u := sc17MorphTarget(e, a)
	if u == nil || u.U == nil || e.Dead || sc17State(e, sc17MorphDue) > g.Time || g.P[e.Owner].Age < u.Age {
		return false
	}
	if !u.U.Fly && !g.Map.Passable(int(e.X), int(e.Y), false) {
		return false
	}
	s := sc17St(g, e)
	s.Cool[sc17MorphUID] = float64(u.ID)
	s.Cool[sc17MorphDue] = g.Time + 2
	e.StunT = math.Max(e.StunT, g.Time+2)
	e.Ord, e.Tgt, e.Path, e.Moving = OIdle, 0, nil, false
	g.abFXAdd(afxPulse, e.X, e.Y, e.X, e.Y, 1, a.Col, 2)
	return true
}
func qgMorphAI(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
	u := sc17MorphTarget(e, a)
	if u == nil || u.U == nil {
		return false
	}
	use := false
	if u.Key == "sn_fed_arctank_siege" {
		for _, o := range g.Kuli {
			if !o.Dead && o.Owner >= 0 && p.Enemy(o.Owner) && g.VisibleTo(p, o) && !o.Flies() && math.Hypot(o.X-e.X, o.Y-e.Y) > 4 && math.Hypot(o.X-e.X, o.Y-e.Y) < 11 {
				use = true
				break
			}
		}
	} else if sc17Key(e) == "sn_fed_arctank_siege" {
		use = true
		for _, o := range g.Kuli {
			if !o.Dead && o.Owner >= 0 && p.Enemy(o.Owner) && g.VisibleTo(p, o) && !o.Flies() && math.Hypot(o.X-e.X, o.Y-e.Y) > 3 && math.Hypot(o.X-e.X, o.Y-e.Y) < 12 {
				use = false
				break
			}
		}
	} else if u.U.Fly {
		use = e.Ord == OMove || e.HP < e.St.HP*0.35
	} else {
		use = e.Ord == OAttack && e.HP > e.St.HP*0.5
	}
	return use && g.CmdAbility(e, a.Key, e.X, e.Y, nil)
}
