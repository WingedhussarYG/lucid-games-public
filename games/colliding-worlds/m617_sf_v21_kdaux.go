package main

var v21KdauxNukitel = []struct{ Key, Name, Hellspawn, Summon string }{
	{"kmf_latafi", "항목", "kmf_rotezok", "v21_call_rotezok"},
	{"kmf_lipizod", "항목", "kmf_zuzo", "v21_call_unclean"},
	{"kmf_radafe", "", "kmf_loc", "v21_call_change"},
	{"kmf_zanogi", "항목", "kmf_kos", "v21_call_keeper"},
}

func v21KdauxSummonedKey(base string) string { return "v21_summoned_" + base }

func init() {
	add := v17OtherAdd
	spell := func(key, name, origin string, kind, target int, cool, rng float64, col RGB, desc string) SFAbility {
		return SFAbility{Key: key, Name: name, Orig: origin, Kind: kind, Tgt: target,
			Cool: cool, Range: rng, Col: col, Desc: desc, Est: true, Age: 3}
	}

	a := spell("v21_zuvofi_cleave", "항목", "", AbBlast, AtSelf, 24, 0, abcRed,
		"항목")
	a.Radius, a.Dmg, a.Stun = 3, 160, 1
	add("kmf_rotezok", a)
	a = spell("v21_zuvofi_fury", "항목", "", AbBuff, AtSelf, 42, 0, abcRed,
		"항목")
	a.Dur, a.Mul, a.Spd, a.Taken = 12, 1.4, 1.2, .8
	add("kmf_rotezok", a)
	a = spell("v21_latafi_cleave", "항목", "", AbBlast, AtSelf, 26, 0, abcRed,
		"항목")
	a.Radius, a.Dmg, a.Stun = 4, 300, 2
	add("kmf_latafi", a)
	a = spell("v21_latafi_fury", "항목", "", AbBuff, AtSelf, 48, 0, abcRed,
		"항목")
	a.Radius, a.Dur, a.Mul, a.Spd, a.Taken = 5, 15, 1.5, 1.25, .75
	add("kmf_latafi", a)

	a = spell("v21_salavi_wind", "항목", "", AbStorm, AtGround, 32, 7, abcKabilavanguard,
		"항목")
	a.Radius, a.Dur, a.Dmg, a.Spd = 3, 6, 180, .75
	add("kmf_zuzo", a)
	a = spell("v21_lipizod_rot", "항목", "", AbStorm, AtGround, 34, 9, abcKabilavanguard,
		"항목")
	a.Radius, a.Dur, a.Dmg, a.Spd = 4, 8, 320, .65
	add("kmf_lipizod", a)
	a = spell("v21_lipizod_mend", "항목", "", AbHeal, AtSelf, 50, 0, abcHeal,
		"항목")
	a.Radius, a.Dmg, a.Only = 6, 240, OnlyBio
	add("kmf_lipizod", a)
	a = spell("v21_lipizod_resilience", "항목", "", AbBuff, AtSelf, 48, 0, abcKabilavanguard,
		"항목")
	a.Radius, a.Dur, a.Taken = 5, 16, .65
	add("kmf_lipizod", a)

	a = spell("v21_change_bolt", "항목", "", AbBolt, AtEnemy, 20, 9, abcBuluna,
		"항목")
	a.Dmg, a.Drain = 190, 50
	add("kmf_loc", a)
	a = spell("v21_change_storm", "항목", "", AbStorm, AtGround, 38, 9, abcBuluna,
		"항목")
	a.Radius, a.Dur, a.Dmg = 3, 5, 210
	add("kmf_loc", a)
	a = spell("v21_radafe_gaze", "항목", "", AbBolt, AtEnemy, 24, 11, abcBuluna,
		"항목")
	a.Dmg, a.Drain = 360, 100
	add("kmf_radafe", a)
	a = spell("v21_radafe_storm", "항목", "", AbStorm, AtGround, 42, 11, abcBuluna,
		"항목")
	a.Radius, a.Dur, a.Dmg = 4, 6, 360
	add("kmf_radafe", a)
	a = spell("v21_radafe_flux", "항목", "", AbBuff, AtSelf, 48, 0, abcBuluna,
		"항목")
	a.Radius, a.Dur, a.Spd, a.Taken = 5, 15, 1.35, .7
	add("kmf_radafe", a)

	a = spell("v21_keeper_lash", "항목", "", AbBlast, AtGround, 25, 5, abcRift,
		"항목")
	a.Radius, a.Dmg, a.Dur, a.Mul, a.Spd = 2.5, 140, 7, .75, .6
	add("kmf_kos", a)
	a = spell("v21_keeper_dance", "항목", "", AbBuff, AtSelf, 38, 0, abcRift,
		"항목")
	a.Dur, a.Mul, a.Spd, a.Taken = 12, 1.35, 1.5, .8
	add("kmf_kos", a)
	a = spell("v21_zanogi_lash", "항목", "", AbBlast, AtGround, 28, 7, abcRift,
		"항목")
	a.Radius, a.Dmg, a.Dur, a.Mul, a.Spd = 3.5, 280, 10, .65, .5
	add("kmf_zanogi", a)
	a = spell("v21_zanogi_dance", "항목", "", AbBuff, AtSelf, 45, 0, abcRift,
		"항목")
	a.Radius, a.Dur, a.Mul, a.Spd, a.Taken = 5, 15, 1.45, 1.55, .75
	add("kmf_zanogi", a)

	sfAddUnits("hellhost", func(f *SFFaction) {
		f.byKey["kmf_loc"].Bld = BSiege
		f.BldDesc[BSiege] = ""
		f.BldDesc[BSpecB] = ""
		base := f.byKey["kmf_latafi"]
		base.Rng = .9
		base.Tune = v21KdauxVaziredStats
		base.Desc = ""

		for _, d := range v21KdauxNukitel[1:] {
			u := *base
			u.Key, u.Name, u.Line = d.Key, d.Name, ""
			u.Size = sfSizeOf(base)
			g9FootTab[u.Key] = g9FootTab[base.Key]
			u.Abilities = nil

			u.Note = ""
			switch d.Key {
			case "kmf_lipizod":
				u.HP, u.Atk, u.Spd = 6500, 100, .85
				u.Desc = ""
			case "kmf_radafe":
				u.HP, u.Atk, u.Rng, u.Proj, u.ProjCol = 5500, 95, 7, 10, abcBuluna
				u.Desc = ""
			case "kmf_zanogi":
				u.HP, u.Atk, u.Spd = 5500, 115, 1.15
				u.Desc = ""
			}
			f.U(u)
		}
		for _, d := range v21KdauxNukitel {
			original := f.byKey[d.Hellspawn]
			twin := *original
			twin.Key, twin.Line, twin.Bld = v21KdauxSummonedKey(d.Hellspawn), "", NumBKinds
			twin.Size = sfSizeOf(original)
			g9FootTab[twin.Key] = g9FootTab[original.Key]
			twin.Abilities = append([]*SFAbility(nil), original.Abilities...)

			twin.Note = ""
			g7Abil[twin.Key] = append([]SFAbility(nil), g7Abil[original.Key]...)
			ith17MorphOnly[twin.Key] = true

			f.U(twin)
			a := spell(d.Summon, original.Name+" 소환", "", AbSummon, AtGround, 150, 5, abcRift,
				"항목")
			a.Unit, a.Count, a.Dur = twin.Key, 1, 45
			add(d.Key, a)
		}
	})
}

func v21KdauxVaziredStats(u *UnitData) {
	u.Cat = "infantry"
	armors := make([][2]int, 0, len(u.Armors)+1)
	for _, a := range u.Armors {
		if a[0] != clsHeavy && a[0] != clsSiege {
			armors = append(armors, a)
		}
	}
	u.Armors = append(armors, [2]int{clsInf, 0})
	if u.Rng < 1.5 {
		u.Reload = 2
	}
}
