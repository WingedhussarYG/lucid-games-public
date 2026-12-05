package main

import "math"

func gaviAbilities(f *SFFaction, key, skill string) []*SFAbility {
	var defs []SFAbility
	add := func(name, original string, kind, target int, energy, cool, reach, radius, dmg, dur float64) *SFAbility {
		defs = append(defs, SFAbility{Key: key + "_" + skill + "_" + string(rune('a'+len(defs))), Name: name, Orig: original, Kind: kind, Tgt: target, Energy: energy, Cool: cool, Range: reach, Radius: radius, Dmg: dmg, Dur: dur, Col: f.Pal.Glow, Add: true})
		return &defs[len(defs)-1]
	}
	switch skill {
	case "heal", "growth":
		add("항목", "", AbHeal, AtAlly, 35, 30, 7, 2.5, 110, 0)
	case "faith", "blessing":
		a := add("항목", "", AbBuff, AtSelf, 30, 40, 0, 3, 0, 12)
		a.Taken = .65
	case "harmony":
		a := add("항목", "", AbBuff, AtSelf, 25, 35, 0, 3.5, 0, 12)
		a.Mul = 1.2
		a.Taken = .85
	case "charge":
		a := add("항목", "Charge", AbBuff, AtSelf, 0, 35, 0, 0, 0, 8)
		a.Mul = 1.35
		a.Spd = 1.4
	case "fire":
		add("항목", "", AbStorm, AtGround, 40, 30, 7, 2.5, 110, 5)
	case "ice", "dadunof":
		a := add("항목", "", AbStorm, AtGround, 45, 35, 8, 3, 100, 6)
		a.Spd = .5
		if skill == "dadunof" {
			a = add("항목", "", AbBuff, AtSelf, 30, 45, 0, 4, 0, 12)
			a.Taken = .5
		}
	case "light":
		add("항목", "", AbBlast, AtGround, 40, 35, 8, 2.5, 90, 0)
	case "metal", "ligakob":
		a := add("항목", "", AbDebuff, AtEnemy, 30, 25, 7, 2.2, 0, 12)
		a.Taken = 1.4
		a.Spd = .8
	case "thunder", "gisokum":
		a := add("항목", "", AbBlast, AtGround, 35, 30, 7, 2, 85, 0)
		a.Stun = 2
	case "comet":
		add("항목", "", AbBlast, AtGround, 60, 55, 10, 3.5, 160, 0).Bld = true
	case "shadow":
		a := add("항목", "", AbDebuff, AtEnemy, 35, 30, 8, 2.8, 0, 12)
		a.Mul = .65
		a.Spd = .65
		add("항목", "", AbBlast, AtGround, 40, 35, 7, 2.8, 90, 0)
	case "frenzy":
		a := add("항목", "Frenzy", AbBuff, AtSelf, 0, 40, 0, 0, 0, 10)
		a.Mul = 1.5
		a.Taken = 1.15
	case "stone", "rune":
		a := add("항목", "", AbBuff, AtSelf, 30, 40, 0, 3, 0, 12)
		a.Taken = .6
		if skill == "rune" {
			a = add("항목", "", AbBlast, AtGround, 35, 35, 6, 2.5, 75, 0)
			a.Stun = 1.5
		}
	case "roots":
		a := add("항목", "", AbBlast, AtGround, 35, 30, 7, 3, 65, 6)
		a.Spd = .2
		a.Stun = 1
	case "stalk":
		add("항목", "Stalk", AbCloak, AtSelf, 25, 45, 0, 0, 0, 20)
	case "blink":
		add("항목", "", AbBlink, AtGround, 25, 35, 6, 0, 0, 0)
	case "reveal":
		add("항목", "", AbReveal, AtGround, 20, 30, 10, 6, 0, 15)
	case "snipe":
		add("항목", "", AbBolt, AtEnemy, 20, 20, 10, 0, 95, 0)
	case "steam":
		add("항목", "", AbBlast, AtSelf, 0, 30, 0, 2.5, 65, 0)
	case "quake":
		a := add("항목", "Fifafek", AbBlast, AtGround, 40, 40, 11, 3, 125, 8)
		a.Spd = .5
		a.Bld = true
	case "repair":
		a := add("항목", "", AbHeal, AtAlly, 25, 25, 4, 0, 100, 0)
		a.Only = OnlyMech
	case "barrage":
		add("항목", "", AbBlast, AtGround, 35, 30, 8, 2.5, 110, 0).Bld = true
	case "emperor":
		a := add("항목", "", AbBuff, AtSelf, 35, 40, 0, 4, 0, 15)
		a.Mul = 1.3
		a.Taken = .8
		add("항목", "", AbBolt, AtEnemy, 25, 25, 2, 0, 150, 0)
	case "lizolim":
		add("항목", "Tempest", AbStorm, AtGround, 55, 45, 9, 3, 150, 6)
		add("항목", "Regrowth", AbHeal, AtAlly, 40, 35, 8, 3, 140, 0)
	case "notuniv":
		add("항목", "Executioner", AbBolt, AtEnemy, 40, 40, 4, 0, 190, 0)
	}
	out := make([]*SFAbility, len(defs))
	for i := range defs {
		out[i] = &defs[i]
	}
	return out
}

func gaviDragonForms(f *SFFaction) {
	for _, d := range []struct{ key, name, skill string }{
		{"nuni_podu", "부대", "gisokum"}, {"suva_panu", "부대", "ligakob"}, {"goge_bo", "부대", "notuniv"},
	} {
		base := f.byKey[f.Key+"_"+d.key]
		key := base.Key + "_dragon"
		ith17MorphOnly[key] = true
		gaviLooks[key] = gaviRow{key: d.key + "_dragon", name: d.name, race: "seonhwan", shape: "ratagal", role: RHero, h: 3.4, skill: d.skill}
		form := *base
		form.Key = key
		form.Name = d.name
		form.Bld = NumBKinds
		form.H = 3.4
		form.HP = 720
		form.Atk = 40
		form.Rng = 4
		form.Fly = true
		form.AA = 1
		form.Proj = 11
		form.Note = ""
		form.Abilities = gaviAbilities(f, key, d.skill)
		form.Tune = func(u *UnitData) {
			u.Cat = "air"
			u.Fly = true
			u.Rng = 4
			u.MinR = 0
			u.Proj = 11
			if len(u.Attacks) > 0 {
				u.Attacks[0] = [2]int{clsPierce, int(u.Atk)}
			}
		}
		base.Abilities = append(base.Abilities, &SFAbility{Key: base.Key + "_shape", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Count: 1, Unit: key, Cool: 25, Add: true, Col: f.Pal.Glow})
		form.Abilities = append(form.Abilities, &SFAbility{Key: base.Key + "_shape", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Count: 1, Unit: base.Key, Cool: 25, Add: true, Col: f.Pal.Glow})
		sfAbCustom[base.Key+"_shape"] = gaviDragonMorph
		sfAbCustomAI[base.Key+"_shape"] = gaviDragonMorphAI
		sfAbCustomDesc[base.Key+"_shape"] = ""
		f.U(form)
	}
}

func gaviDragonMorph(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	u := GD.Units[g.abUnitID(e, a.Unit)]
	if u == nil || (!u.Fly && !g.Map.Passable(int(e.X), int(e.Y), false)) {
		return false
	}
	ratio := e.HP / math.Max(1, e.St.HP)
	e.U = u
	e.St = entStats(g.P[e.Owner], e)
	e.HP = math.Max(1, ratio*e.St.HP)
	e.Shield = math.Min(e.Shield, e.St.Shield)
	e.Path = nil
	e.Ord = OIdle
	e.Moving = false
	e.FormSpd = 0
	g.dirty = true
	return true
}
func gaviDragonMorphAI(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
	enemy := false
	for _, o := range g.Kuli {
		if !o.Dead && o.Owner >= 0 && p.Enemy(o.Owner) && math.Hypot(o.X-e.X, o.Y-e.Y) < 8 {
			enemy = true
			break
		}
	}
	if enemy == e.Flies() {
		return false
	}
	return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
}
