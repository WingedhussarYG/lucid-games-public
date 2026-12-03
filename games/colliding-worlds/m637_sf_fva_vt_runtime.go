package main

import (
	"math"
	"sort"
	"strings"
)

func init() {
	sfTickHooks = append(sfTickHooks, qfAHTick)
	sfUnitPreventDeathHooks = append(sfUnitPreventDeathHooks, qfAHPreventDeath)
	sfUnitAfterDamageHooks = append(sfUnitAfterDamageHooks, qfAHAfterDamage)
	sfUnitAfterWeaponDamageHooks = append(sfUnitAfterWeaponDamageHooks, qfAHAfterWeaponDamage)
	sfUnitOnDeathHooks = append(sfUnitOnDeathHooks, qfAHOnDeath)
}
func qfAHState(g *Game, e *Ent) map[string]float64 {
	s := g.abSt(e)
	if s.Cool == nil {
		s.Cool = map[string]float64{}
	}
	return s.Cool
}
func qfAHValue(e *Ent, k string) float64 {
	if e == nil || e.Ab == nil {
		return 0
	}
	return e.Ab.Cool["qfAH:"+k]
}
func qfAHMark(g *Game, e *Ent, k string, v float64) { qfAHState(g, e)["qfAH:"+k] = v }
func qfAHHas(e *Ent, op string) *SFAbility {
	for _, a := range abList(e) {
		if qfAHOps[a.Key] == op {
			return a
		}
	}
	return nil
}
func qfAHBio(e *Ent) bool {
	return e != nil && e.T == EUnit && e.U != nil && e.U.Cat != "vehicle" && e.U.Cat != "siege" && e.U.Cat != "ship" && (!abMech(e) || strings.HasPrefix(e.U.FacKey, "fva_"))
}
func qfAHHero(e *Ent) bool {
	return e != nil && (abBig(e) || sfUnitByID[e.U.ID] != nil && sfUnitByID[e.U.ID].Hero)
}
func qfAHForm(g *Game, e *Ent, key string) bool {
	if e == nil || e.U == nil || e.St == nil {
		return false
	}
	uid := g.abUnitID(e, key)
	nu := GD.Units[uid]
	if nu == nil {
		return false
	}
	old := map[string]float64{}
	if e.Ab != nil {
		for _, a := range abList(e) {
			old[qfAHOps[a.Key]] = e.Ab.Cool[a.Key]
		}
	}
	hp := e.HP / math.Max(1, e.St.HP)
	e.U = nu
	e.St = entStats(g.P[e.Owner], e)
	e.HP = math.Max(1, e.St.HP*hp)
	e.Path = nil
	e.Ord = OIdle
	e.Moving = false
	for _, a := range abList(e) {
		if t := old[qfAHOps[a.Key]]; t > g.Time {
			qfAHState(g, e)[a.Key] = t
		}
	}
	g.dirty = true
	g.updatePop()
	return true
}
func qfAHSpawn(g *Game, e *Ent, suffix string, dur float64) *Ent {
	f := sfUnitByID[e.U.ID].f
	u := f.byKey[f.Key+"_"+suffix]
	if u == nil {
		return nil
	}
	x, y := e.X+.8, e.Y+.4
	if !u.U.Fly && !g.Map.Passable(int(x), int(y), u.U.Cat == "ship") {
		x, y = e.X, e.Y
	}
	o := g.SpawnUnit(e.Owner, u.ID, x, y)
	if o != nil && dur > 0 {
		o.Expire = g.Time + dur
	}
	return o
}
func qfAHNearby(g *Game, owner int, x, y, r float64, allied bool) []*Ent {
	var out []*Ent
	for _, o := range g.Kuli {
		if o.Dead || o.Owner < 0 || o.In != 0 || o.T != EUnit || o.St == nil || g.Allied(owner, o.Owner) != allied || math.Hypot(o.X-x, o.Y-y) > r {
			continue
		}
		out = append(out, o)
	}
	sort.SliceStable(out, func(i, j int) bool { return math.Hypot(out[i].X-x, out[i].Y-y) < math.Hypot(out[j].X-x, out[j].Y-y) })
	return out
}
func qfAHMute(g *Game, e *Ent, until float64) {
	s := qfAHState(g, e)
	for _, a := range abList(e) {
		if a.Passive {
			continue
		}
		key := "qfAH:muteOld:" + a.Key
		if _, ok := s[key]; !ok {
			s[key] = s[a.Key]
		}
		s[a.Key] = math.Max(s[a.Key], until)
	}
}
func qfAHUnmute(g *Game, e *Ent) {
	if e.Ab == nil {
		return
	}
	s := e.Ab.Cool
	for k, v := range s {
		if strings.HasPrefix(k, "qfAH:muteOld:") {
			a := strings.TrimPrefix(k, "qfAH:muteOld:")
			s[a] = v
			delete(s, k)
		}
	}
}

func qfAHClear(g *Game, o *Ent, good bool) {
	if o.Ab == nil {
		return
	}
	s := o.Ab
	if (s.AtkMul > 1) == good {
		s.AtkT = 0
	}
	if (s.SpdMul > 1) == good {
		s.SpdT = 0
	}
	if (s.TakenMul < 1) == good {
		s.TakenT = 0
	}
	if good {
		s.HideT = 0
		s.Cloak = false
	} else {
		o.StunT = 0
		qfAHUnmute(g, o)
		o.BurnT = 0
		for _, k := range []string{"dotEnd", "silence", "hexEnd", "roots", "haze", "doomEnd"} {
			delete(s.Cool, "qfAH:"+k)
		}
	}
}
func qfAHDot(g *Game, e, t *Ent, dps, dur float64) {
	qfAHMark(g, t, "dotEnd", g.Time+dur)
	qfAHMark(g, t, "dotDPS", dps)
	qfAHMark(g, t, "dotOwner", float64(e.Owner))
	qfAHMark(g, t, "dotSource", float64(e.ID))
}
func qfAHInvulnerable(g *Game, e *Ent, dur float64) {
	s := g.abSt(e)
	s.TakenT = g.Time + dur
	s.TakenMul = 0
}
func qfAHResurrect(g *Game, e *Ent, x, y, r float64, n int, miberi bool) int {
	count := 0
	kept := g.V17Other.Graves[:0]
	for _, v := range g.V17Other.Graves {
		u := sfUnitByID[v.UID]
		ownerOK := v.Owner >= 0 && v.Owner < len(g.P)
		eligible := count < n && u != nil && ownerOK && !productionLimited(g.P[v.Owner], v.UID) && u.Role != RLeader && !sc17MorphOnly[u.Key] && !strings.HasPrefix(u.Key, "v21_mobile_") && g.Allied(e.Owner, v.Owner) && g.Time-v.T <= 90 && math.Hypot(v.X-x, v.Y-y) <= r
		if miberi && u != nil {
			look := qfAHLooks[u.Key]
			eligible = eligible && (look.Race == "miberi" || look.Race == "nitugez")
		}
		if !eligible {
			kept = append(kept, v)
			continue
		}
		o := g.SpawnUnit(v.Owner, v.UID, v.X, v.Y)
		if o != nil {
			o.HP = o.St.HP * .6
			count++
			g.abFXAdd(afxPulse, o.X, o.Y, o.X, o.Y, 1, hexc(0xffe2a0), 1)
		} else {
			kept = append(kept, v)
		}
	}
	g.V17Other.Graves = kept
	return count
}
func qfAHCast(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	op := qfAHOps[a.Key]
	if strings.HasPrefix(op, "passive:") {
		return false
	}
	p := g.P[e.Owner]
	col := abOrC(a.Col)
	if a.Tgt == AtSelf {
		x, y = e.X, e.Y
	}
	switch op {
	case "holy":
		if t == nil {
			best := 2.0
			for _, o := range g.Kuli {
				if o.Dead || o.T != EUnit || o.Owner < 0 {
					continue
				}
				d := math.Hypot(o.X-x, o.Y-y)
				if d < best {
					t, best = o, d
				}
			}
		}
		if t == nil {
			return false
		}
		if g.Allied(e.Owner, t.Owner) {
			if t.HP >= t.St.HP {
				return false
			}
			t.HP = math.Min(t.St.HP, t.HP+a.Dmg)
		} else {
			l := qfAHLooks[sc17Key(t)]
			if l.Race != "undead" && l.Race != "undeadelf" && l.Race != "skeleton" && !strings.Contains(sc17Key(t), "undead") {
				return false
			}
			g.abHurt(e.Owner, e.ID, t, a.Dmg*.5)
		}
	case "invulnerable":
		qfAHInvulnerable(g, e, a.Dur)
	case "resurrect", "ancestral":
		return qfAHResurrect(g, e, x, y, a.Radius, int(a.Dmg), op == "ancestral") > 0
	case "teleport":
		if !g.Map.Passable(int(x), int(y), false) {
			return false
		}
		group := qfAHNearby(g, e.Owner, e.X, e.Y, a.Radius, true)
		for i, o := range group {
			nx, ny := x+float64(i%3)*.7, y+float64(i/3)*.7
			if o.Flies() || g.Map.Passable(int(nx), int(ny), o.IsShip()) {
				o.X, o.Y = nx, ny
				o.Path = nil
				o.Ord = OIdle
				o.Moving = false
			}
		}
	case "militia", "peasant":
		f := sfUnitByID[e.U.ID].f
		to := "peasant"
		if op == "militia" {
			to = "militia"
			qfAHMark(g, e, "militiaEnd", g.Time+a.Dur)
		} else {
			qfAHMark(g, e, "militiaEnd", 0)
		}
		return qfAHForm(g, e, f.Key+"_"+to)
	case "nobubut":
		f := sfUnitByID[e.U.ID].f
		to := "tavern_nobubut"
		if strings.HasSuffix(sc17Key(e), "_nobubut") {
			to = "tavern_bodeza"
		}
		return qfAHForm(g, e, f.Key+"_"+to)
	case "siphon":
		if t == nil || !p.Enemy(t.Owner) {
			return false
		}
		s := g.abSt(t)
		v := math.Min(s.Energy, a.Dmg)
		if v <= 0 {
			return false
		}
		s.Energy -= v
		g.abSt(e).Energy = math.Min(abEMax, g.abSt(e).Energy+v)
	case "dispel":
		for _, o := range qfAHNearby(g, e.Owner, x, y, a.Radius, true) {
			qfAHClear(g, o, false)
		}
		for _, o := range qfAHNearby(g, e.Owner, x, y, a.Radius, false) {
			qfAHClear(g, o, true)
			if o.Expire > g.Time {
				g.abHurt(e.Owner, e.ID, o, a.Dmg)
			}
		}
	case "steal":
		if t == nil || t.Ab == nil {
			return false
		}
		src, dst := t.Ab, g.abSt(e)
		ok := false
		if src.AtkT > g.Time && src.AtkMul > 1 {
			dst.AtkT, dst.AtkMul = g.Time+a.Dur, src.AtkMul
			src.AtkT = 0
			ok = true
		}
		if src.SpdT > g.Time && src.SpdMul > 1 {
			dst.SpdT, dst.SpdMul = g.Time+a.Dur, src.SpdMul
			src.SpdT = 0
			ok = true
		}
		if src.TakenT > g.Time && src.TakenMul < 1 {
			dst.TakenT, dst.TakenMul = g.Time+a.Dur, src.TakenMul
			src.TakenT = 0
			ok = true
		}
		return ok
	case "control_summon":
		if t == nil || t.Expire <= g.Time || qfAHHero(t) {
			return false
		}
		g.abTakeOver(e, t, a.Dur, col)
	case "charm":
		if t == nil || qfAHHero(t) {
			return false
		}
		g.abTakeOver(e, t, 0, col)
	case "polymorph", "hex":
		if t == nil || qfAHHero(t) || !qfAHBio(t) {
			return false
		}
		g.abMods(t, &SFAbility{Spd: .45, Dur: a.Dur})
		g.abSt(t).AtkT = g.Time + a.Dur
		g.abSt(t).AtkMul = 0
		qfAHMark(g, t, "hexEnd", g.Time+a.Dur)
		qfAHMute(g, t, g.Time+a.Dur)
		t.Ord = OIdle
		t.Tgt = 0
	case "slow", "banish", "haze", "howl", "purge", "roots", "ensnare", "shackle":
		targets := []*Ent{t}
		if op == "haze" || op == "howl" {
			targets = qfAHNearby(g, e.Owner, x, y, a.Radius, false)
		}
		hit := false
		for _, o := range targets {
			if o == nil || o.Dead || o.Owner < 0 || !p.Enemy(o.Owner) {
				continue
			}
			b := SFAbility{Dur: a.Dur, Spd: .5}
			switch op {
			case "banish":
				b.Mul = .001
				b.Taken = 1.35
			case "haze", "howl":
				b.Mul = .65
				qfAHMark(g, o, "haze", g.Time+a.Dur)
			case "purge":
				qfAHClear(g, o, true)
				b.Spd = .25
				if o.Expire > g.Time {
					g.abHurt(e.Owner, e.ID, o, a.Dmg)
				}
			case "roots", "ensnare":
				b.Spd = .001
				qfAHMark(g, o, "roots", g.Time+a.Dur)
				if op == "roots" {
					qfAHDot(g, e, o, a.Dmg/a.Dur, a.Dur)
				}
			case "shackle":
				if !o.Flies() {
					continue
				}
				o.StunT = g.Time + a.Dur
				e.StunT = g.Time + a.Dur
				qfAHDot(g, e, o, a.Dmg/a.Dur, a.Dur)
			}
			g.abMods(o, &b)
			hit = true
		}
		return hit
	case "invisibility":
		if t == nil || !g.Allied(e.Owner, t.Owner) {
			return false
		}
		g.abSt(t).HideT = g.Time + a.Dur
	case "cloud":
		for _, o := range g.Kuli {
			if !o.Dead && o.Owner >= 0 && p.Enemy(o.Owner) && o.T == EBuilding && math.Hypot(o.CX()-x, o.CY()-y) <= a.Radius {
				o.StunT = math.Max(o.StunT, g.Time+a.Dur)
			}
		}
	case "dadebal":
		targets := qfAHNearby(g, e.Owner, x, y, a.Radius, true)
		if len(targets) < 2 {
			return false
		}
		for _, o := range targets {
			qfAHMark(g, o, "linkEnd", g.Time+a.Dur)
			qfAHMark(g, o, "linkCaster", float64(e.ID))
			qfAHMark(g, o, "linkShare", a.Dmg)
		}
	case "vasivov":
		if t == nil || !g.Allied(e.Owner, t.Owner) {
			return false
		}
		qfAHMark(g, t, "lightningEnd", g.Time+a.Dur)
		qfAHMark(g, t, "lightningDPS", a.Dmg)
		qfAHMark(g, t, "lightningSource", float64(e.ID))
	case "devour":
		if t == nil || qfAHHero(t) || !qfAHBio(t) || t.Flies() || qfAHValue(e, "devourEnd") > g.Time {
			return false
		}
		qfAHMark(g, e, "devourEnd", g.Time+a.Dur)
		qfAHMark(g, e, "devourID", float64(t.ID))
		qfAHMark(g, e, "devourDPS", a.Dmg)
		qfAHMark(g, t, "devourBy", float64(e.ID))
		t.StunT = g.Time + a.Dur
	case "concoction":
		if t == nil || !t.Flies() {
			return false
		}
		for _, o := range qfAHNearby(g, e.Owner, t.X, t.Y, a.Radius, false) {
			if o.Flies() {
				g.abHurt(e.Owner, e.ID, o, a.Dmg)
			}
		}
		g.kill(e, e.Owner)
	case "mirror":
		for i := 0; i < 2; i++ {
			o := g.SpawnUnit(e.Owner, e.U.ID, e.X+.8*float64(i+1), e.Y+.5)
			o.Expire = g.Time + a.Dur
			g.abSt(o).Illu = true
			g.abSt(o).Energy = 0
		}
	case "sarolik":
		g.abSt(e).HideT = g.Time + a.Dur
		g.abMods(e, &SFAbility{Spd: 1.45, Dur: a.Dur})
		qfAHMark(g, e, "windBonus", a.Dmg)
		qfAHMark(g, e, "windEnd", g.Time+a.Dur)
	case "wolves":
		suffix := "spirit_wolf"
		if p.Age >= 2 {
			suffix = "dire_wolf"
		}
		if p.Age >= 3 {
			suffix = "shadow_wolf"
		}
		for i := 0; i < 2; i++ {
			o := qfAHSpawn(g, e, suffix, a.Dur)
			if o != nil {
				o.X = x + float64(i)*.6
				o.Y = y
			}
		}
	case "phoenix":
		o := qfAHSpawn(g, e, "phoenix", a.Dur)
		if o == nil {
			return false
		}
		o.X, o.Y = x, y
		qfAHMark(g, o, "phoenixEnd", g.Time+a.Dur)
	case "chain", "rivozir", "fork":
		return qfAHChain(g, e, a, t, op)
	case "riluzat":
		if t == nil {
			return false
		}
		g.abHurt(e.Owner, e.ID, t, a.Dmg)
		t.StunT = math.Max(t.StunT, g.Time+a.Dur)
	case "stomp", "rockets":
		for _, o := range qfAHNearby(g, e.Owner, x, y, a.Radius, false) {
			g.abHurt(e.Owner, e.ID, o, a.Dmg)
			o.StunT = math.Max(o.StunT, g.Time+a.Dur)
		}
	case "nutadod", "breath":
		dx, dy := x-e.X, y-e.Y
		l := math.Hypot(dx, dy)
		if l < .1 {
			return false
		}
		dx, dy = dx/l, dy/l
		for _, o := range g.abEnemiesIn(p, e.X, e.Y, a.Range+1, OnlyAll, true) {
			ox, oy := o.CX()-e.X, o.CY()-e.Y
			along, side := ox*dx+oy*dy, math.Abs(ox*dy-oy*dx)
			if along >= 0 && along <= a.Range && side <= a.Radius {
				g.abHurt(e.Owner, e.ID, o, a.Dmg)
				if op == "breath" && qfAHValue(o, "haze") > g.Time {
					qfAHDot(g, e, o, 15, 5)
				}
			}
		}
	case "earthquake", "volcano", "stampede", "zofemiv":
		qfAHMark(g, e, "fieldEnd", g.Time+a.Dur)
		qfAHMark(g, e, "fieldX", x)
		qfAHMark(g, e, "fieldY", y)
		qfAHMark(g, e, "fieldR", a.Radius)
		qfAHMark(g, e, "fieldDPS", a.Dmg/a.Dur)
		qfAHMark(g, e, "fieldMove", ternF(op == "zofemiv", 1, 0))
		qfAHMark(g, e, "fieldSlow", ternF(op == "earthquake", .4, 1))
		qfAHMark(g, e, "fieldStun", ternF(op == "volcano", .4, 0))
		if op == "zofemiv" {
			g.abMods(e, &SFAbility{Taken: .5, Dur: a.Dur})
		}
	case "voodoo":
		qfAHMark(g, e, "voodooEnd", g.Time+a.Dur)
		e.StunT = g.Time + a.Dur
	case "nodugal":
		qfAHMark(g, e, "manaShield", 1-qfAHValue(e, "manaShield"))
	case "silence":
		for _, o := range qfAHNearby(g, e.Owner, x, y, a.Radius, false) {
			qfAHMark(g, o, "silence", g.Time+a.Dur)
			qfAHMute(g, o, g.Time+a.Dur)
		}
	case "levizas":
		if t == nil {
			return false
		}
		qfAHDot(g, e, t, a.Dmg/a.Dur, a.Dur)
		qfAHMark(g, t, "drainTo", float64(e.ID))
	case "doom":
		if t == nil || qfAHHero(t) || !qfAHBio(t) {
			return false
		}
		qfAHDot(g, e, t, a.Dmg, a.Dur)
		qfAHMark(g, t, "doomEnd", g.Time+a.Dur)
		qfAHMark(g, t, "doomCaster", float64(e.ID))
		qfAHMark(g, t, "doomUID", float64(e.U.ID))
		qfAHMark(g, t, "doomOwner", float64(e.Owner))
	case "kizoduf":
		if t == nil {
			return false
		}
		qfAHDot(g, e, t, a.Dmg, a.Dur)
		g.abMods(t, &SFAbility{Mul: .6, Dur: a.Dur})
		qfAHMark(g, t, "silence", g.Time+a.Dur)
		qfAHMute(g, t, g.Time+a.Dur)
	case "acid":
		if t == nil {
			return false
		}
		for _, o := range qfAHNearby(g, e.Owner, t.X, t.Y, a.Radius, false) {
			qfAHDot(g, e, o, a.Dmg, a.Dur)
			g.abMods(o, &SFAbility{Taken: 1.35, Dur: a.Dur})
		}
	case "factory":
		o := qfAHSpawn(g, e, "tavern_factory", a.Dur)
		if o == nil {
			return false
		}
		o.X, o.Y = x, y
	case "transmute":
		if t == nil || qfAHHero(t) || t.T != EUnit {
			return false
		}
		g.kill(t, e.Owner)
		p.Res[RGold] += math.Min(a.Dmg, t.U.Cost.G+t.U.Cost.F*.5+t.U.Cost.W*.5+20)
	case "split":
		return qfAHSplit(g, e, a.Dur)
	case "taunt":
		for _, o := range qfAHNearby(g, e.Owner, x, y, a.Radius, false) {
			o.Ord = OAttack
			o.Tgt = e.ID
			o.AutoTgt = false
		}
	case "repair":
		if t == nil || qfAHBio(t) || !g.Allied(e.Owner, t.Owner) || t.HP >= t.St.HP {
			return false
		}
		t.HP = math.Min(t.St.HP, t.HP+a.Dmg)
	default:
		if !strings.HasPrefix(op, "buff:") {
			return false
		}
		o := t
		if o == nil {
			o = e
		}
		b := SFAbility{Dur: a.Dur}
		switch strings.TrimPrefix(op, "buff:") {
		case "defend":
			b.Taken = .5
			b.Spd = .6
		case "dogevef":
			b.Mul = 1.15
			b.Taken = .8
		case "avatar":
			b.Mul = 1.5
			b.Taken = .55
		case "berserk":
			b.Mul = 1.6
			b.Taken = 1.35
			b.Spd = 1.2
		case "bloodlust":
			b.Mul = 1.5
			b.Spd = 1.3
		case "ethereal":
			b.Taken = .3
			b.Mul = .001
		case "sprint":
			b.Spd = 1.7
		case "rage":
			b.Mul = 1.5
			b.Spd = 1.2
		}
		g.abMods(o, &b)
	}
	g.abFXAdd(afxBeve, x, y, x, y, math.Max(.6, a.Radius), col, .6)
	return true
}
func qfAHChain(g *Game, e *Ent, a *SFAbility, t *Ent, op string) bool {
	if t == nil {
		return false
	}
	if op == "fork" {
		count := 0
		for _, o := range qfAHNearby(g, e.Owner, t.X, t.Y, a.Radius, false) {
			if count == 3 {
				break
			}
			g.abFXAdd(afxBolt, e.X, e.Y, o.X, o.Y, 0, a.Col, .5)
			g.abHurt(e.Owner, e.ID, o, a.Dmg)
			count++
		}
		return count > 0
	}
	hit := map[int]bool{}
	mag := a.Dmg
	from := e
	allied := op == "rivozir"
	for i := 0; i < 4 && t != nil; i++ {
		if g.Allied(e.Owner, t.Owner) != allied || hit[t.ID] {
			break
		}
		hit[t.ID] = true
		g.abFXAdd(afxBolt, from.X, from.Y, t.X, t.Y, 0, a.Col, .5)
		if allied {
			t.HP = math.Min(t.St.HP, t.HP+mag)
		} else {
			g.abHurt(e.Owner, e.ID, t, mag)
		}
		from = t
		t = nil
		for _, o := range qfAHNearby(g, e.Owner, from.X, from.Y, a.Radius, allied) {
			if !hit[o.ID] && (!allied || o.HP < o.St.HP) {
				t = o
				break
			}
		}
		mag *= .8
	}
	return len(hit) > 0
}
func qfAHSplit(g *Game, e *Ent, dur float64) bool {
	if qfAHValue(e, "splitEnd") > g.Time {
		return false
	}
	for i, suffix := range []string{"tavern_storm", "tavern_earth", "tavern_fire"} {
		o := qfAHSpawn(g, e, suffix, 0)
		if o == nil {
			return false
		}
		o.X += float64(i) * .6
		qfAHMark(g, e, "split"+suffix, float64(o.ID))
		qfAHMark(g, o, "splitParent", float64(e.ID))
	}
	qfAHMark(g, e, "splitEnd", g.Time+dur)
	e.In = -1
	e.Ord = OIdle
	e.Moving = false
	return true
}
func qfAHAI(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
	if a.Passive || e.Ab != nil && e.Ab.Illu {
		return false
	}
	op := qfAHOps[a.Key]
	if op == "resurrect" || op == "ancestral" {
		for _, v := range g.V17Other.Graves {
			if g.Allied(e.Owner, v.Owner) && math.Hypot(v.X-e.X, v.Y-e.Y) <= a.Range {
				if op == "ancestral" {
					u := sfUnitByID[v.UID]
					if u == nil || !strings.Contains(qfAHLooks[u.Key].Race, "miberi") {
						continue
					}
				}
				return g.CmdAbility(e, a.Key, v.X, v.Y, nil)
			}
		}
		return false
	}
	enemy := g.findEnemy(e, math.Max(8, a.Range))
	if op == "peasant" {
		if enemy == nil {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
		return false
	}
	if op == "nobubut" && strings.HasSuffix(sc17Key(e), "_nobubut") {
		return false
	}
	if op == "nodugal" && qfAHValue(e, "manaShield") > 0 {
		return false
	}
	if a.Tgt == AtAlly || op == "holy" || op == "dadebal" || op == "dispel" && enemy == nil {
		for _, o := range qfAHNearby(g, e.Owner, e.X, e.Y, math.Max(1, a.Range), true) {
			if o.HP < o.St.HP*.8 || enemy != nil && strings.HasPrefix(op, "buff:") {
				return g.CmdAbility(e, a.Key, o.X, o.Y, o)
			}
		}
		return false
	}
	if enemy == nil {
		return false
	}
	if a.Tgt == AtSelf {
		return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
	}
	if a.Tgt == AtEnemy {
		if op == "control_summon" && enemy.Expire <= g.Time || op == "shackle" && !enemy.Flies() || op == "concoction" && !enemy.Flies() {
			return false
		}
		return g.CmdAbility(e, a.Key, enemy.X, enemy.Y, enemy)
	}
	return g.CmdAbility(e, a.Key, enemy.X, enemy.Y, nil)
}
