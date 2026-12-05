package main

import (
	"math"
	"strings"
)

const (
	v20RypToxic   = "v20_ryp_toxic"
	v20RypBurning = "v20_ryp_burning"
	v20RypWarning = "v20_ryp_worm_warning"
)

func v20RypGround(e *Ent) bool {
	return e != nil && !e.Dead && e.In == 0 && e.Owner >= 0 && e.St != nil && !e.Flies() && !e.IsHerd() && (e.T == EUnit || e.T == EBuilding)
}

func v20RypBio(e *Ent) bool {
	if e == nil || !abOnlyOK(OnlyBio, e) {
		return false
	}
	if su := sfUnitByID[e.U.ID]; su != nil && (e.U.FacKey == "capasia" || e.U.FacKey == "velokia" || e.U.FacKey == "eva") {
		switch su.Role {
		case RLightVeh, RMounted, RHarvester:
			return false
		case RMedic:
			return su.Key == "evx_suk" || su.Key == "vel_drugger"
		case RWorker:
			return !strings.HasSuffix(su.Key, "_loru")
		}
	}
	return true
}

func v20RypOwnField(f *abField) bool {
	return f != nil && strings.HasPrefix(f.Key, "v20_ryp_")
}

func v20RypImpact(g *Game, p *Projectile) {
	if p.Air {
		return
	}
	key := ""
	if u := sfUnitByID[p.SrcUnit]; u != nil {
		key = u.Key
	} else if p.SrcUnit == 0 {

		key = ith17Key(g.byID[p.Src])
	}
	if key == "vel_pebudu" {

		for _, f := range g.ab.fields {
			if f.Key == v20RypToxic && f.Owner == p.Owner && math.Hypot(f.X-p.TX, f.Y-p.TY) < .6 && f.T1 > g.Time {
				f.T1 = g.Time + 15
				return
			}
		}
		g.ab.fields = append(g.ab.fields, &abField{Owner: p.Owner, Caster: p.Src, Key: v20RypToxic, X: p.TX, Y: p.TY, Rad: 1.6, Spd: 1, T0: g.Time, T1: g.Time + 15, Col: hexc(0x82913c)})
	}
	if p.Kind == 10 || p.BurnDPS > 0 {
		v20RypIgnite(g, p.TX, p.TY, math.Max(.5, p.Splash))
	}
	if key == "cap_stp_ranger" && !p.Miss {
		if t := g.E(p.Tgt); t != nil && math.Hypot(t.CX()-p.TX, t.CY()-p.TY) < .8 {
			ith17St(g, t).Cool["_v20_suppressed"] = g.Time + 4
		}
	}
	if key == "cap_sniper" && !p.Miss {
		if t := g.E(p.Tgt); t != nil && v20RypBio(t) && !abBig(t) && math.Hypot(t.CX()-p.TX, t.CY()-p.TY) < .8 {
			g.abHurt(p.Owner, p.Src, t, t.HP+t.Shield+1000)
		}
	}
}

func v20RypIgnite(g *Game, x, y, rad float64) bool {
	changed := false
	for _, f := range g.ab.fields {
		if f.Key == v20RypToxic && f.T1 > g.Time && math.Hypot(x-f.X, y-f.Y) <= rad+f.Rad {
			f.Key, f.T0, f.T1, f.Col = v20RypBurning, g.Time, g.Time+5, hexc(0xf17828)
			g.abFXAdd(afxBeve, f.X, f.Y, f.X, f.Y, f.Rad, f.Col, .6)
			changed = true
		}
	}
	return changed
}

func v20RypFire(g *Game, e, t *Ent) bool {
	key := ith17Key(e)
	if ith17State(e, "_v20_march") > g.Time || key == "evx_artillery_drone" && (e.V17Other == nil || !e.V17Other.Deployed) {
		return true
	}
	if key == "cap_nipemu" || key == "vel_gunship" {
		s := ith17St(g, e)
		if s.Cool["_v20_ammo_init"] == 0 {
			s.Cool["_v20_ammo_init"], s.Cool["_v20_ammo"] = 1, 4
		}
		if s.Cool["_v20_ammo"] <= 0 {
			v20RypRearmTick(g, e)
			return true
		}
		s.Cool["_v20_ammo"]--
		if t != nil {
			s.Cool["_v20_ammo_target"] = float64(t.ID)
		}
	}
	if key == v20RypWorm {
		if t == nil || !v20RypGround(t) || t.T != EUnit || !v20RypSand(g, t.X, t.Y) || edgeDist(e, t) > e.St.Rng+.5 {
			return true
		}
		damage := 130.0
		if !abBig(t) {
			damage = t.HP + t.Shield + 1000
		}
		g.abHurt(e.Owner, e.ID, t, damage)
		g.abFXAdd(afxBeve, t.X, t.Y, t.X, t.Y, 1.5, hexc(0xc5a76b), .6)
		return true
	}
	if key == "cap_tenosuv" || key == "vel_missile" {
		n := sfUnitByID[e.U.ID].Volley
		st := *e.St
		st.Atk /= float64(n)
		st.Attacks = make(map[int]float64, len(e.St.Attacks))
		for c, damage := range e.St.Attacks {
			st.Attacks[c] = damage / float64(n)
		}
		for i := 0; i < n; i++ {
			g.launch(e.Owner, e.ID, &st, e.X, e.Y, .8, t, projKind(e.U), e.St.Blast)
			g.Proj[len(g.Proj)-1].Delay = float64(i) * .06
		}
		return true
	}
	if key == "vel_flamer" || key == "vel_mesilib" {
		v20RypFlame(g, e, t)
		return true
	}
	if key == "vel_gosakav" && t != nil && t.Flies() {
		g.launch(e.Owner, e.ID, e.St, e.X, e.Y, 1.5, t, 7, 0)
		return true
	}
	if key == "evx_manisez_elite" && t != nil && abOnlyOK(OnlyBio, t) && edgeDist(e, t) <= .8 {
		damage := e.St.Atk * 1.5
		if !abBig(t) {
			damage = t.HP + t.Shield + 1000
		}
		g.abHurt(e.Owner, e.ID, t, damage)
		g.abFXAdd(afxBeam, e.X, e.Y, t.X, t.Y, .2, hexc(0xe8e4d4), .2)
		return true
	}
	return false
}

func v20RypHealAllowed(e, t *Ent) bool {
	if e == nil || t == nil {
		return false
	}
	if v21SkyframeUnit(e.U) {
		return t.T == EUnit && abMech(t)
	}
	switch ith17Key(e) {
	case "cap_repair":
		return t.T == EUnit && !t.Flies() && !v20RypBio(t)
	case "evx_suk", "vel_drugger":
		return v20RypBio(t)
	}
	return true
}

func v20RypNearby(g *Game, e *Ent, radius float64, fn func(*Ent)) {
	for _, o := range g.Kuli {
		if !o.Dead && o.T == EUnit && o.In == 0 && o.St != nil && o.Owner >= 0 && g.Allied(e.Owner, o.Owner) && math.Hypot(e.X-o.X, e.Y-o.Y) <= radius {
			fn(o)
		}
	}
}

func v20RypHasLeader(g *Game, e *Ent, key string, radius float64) bool {
	found := false
	g.near(e.X, e.Y, radius, func(o *Ent) bool {
		if !o.Dead && o.In == 0 && ith17Key(o) == key && g.Allied(e.Owner, o.Owner) && math.Hypot(e.X-o.X, e.Y-o.Y) <= radius {
			found = true
		}
		return found
	})
	return found
}

func v20RypDamageMul(g *Game, src int, t *Ent) float64 {
	m := 1.0
	e := g.byID[src]
	if e != nil {
		if ith17State(e, "_v20_march") > g.Time {
			return 0
		}
		if ith17State(e, "_v20_suppressed") > g.Time {
			m *= .9
		}
		if ith17State(e, "_v20_drugs") > g.Time {
			m *= 1.5
		}
		key := ith17Key(e)
		if key == "cap_sniper" && !v20RypBio(t) {
			m *= .1
		}
		if key == "cap_suruso" && e.Ab != nil {
			bonus := 0.0
			if e.Ab.AtkT > g.Time && e.Ab.AtkMul > 1 {
				bonus += .1
			}
			if e.Ab.TakenT > g.Time && e.Ab.TakenMul < 1 {
				bonus += .1
			}
			m *= 1 + bonus
		}
		if strings.HasPrefix(key, "evx_repufuf_") && v20RypHasLeader(g, e, "evx_laraneb", 5) {
			m *= 1.15
		}
		if strings.Contains(key, "manisez") && v20RypHasLeader(g, e, "evx_banefep", 5) {
			m *= 1.2
		}
		if e.St != nil && e.St.Rng >= 1.5 && v20RypHasLeader(g, e, "cap_gurney", 5) {
			m *= 1.1
		}
		if ith17Key(t) == "cap_stp_hawk" && !e.Flies() {
			m *= .7
		}
	}
	if ith17Key(t) == "cap_stp_kraken" {
		m *= 1 - .03*math.Min(10, float64(len(t.Inside)))
	}
	if ith17Key(t) == "evx_banefep" {
		shielded := false
		v20RypNearby(g, t, 3, func(o *Ent) {
			shielded = shielded || strings.HasPrefix(ith17Key(o), "evx_repufuf_")
		})
		if shielded {
			m *= .8
		}
	}
	return m
}

func v20RypPreventDeath(g *Game, e *Ent) bool {
	if ith17Key(e) == v20RypWorm {
		return v20RypDismount(g, e, true)
	}
	if e.HP > 0 || !v20RypGround(e) || e.T != EUnit || !v20RypBio(e) || abBig(e) || ith17State(e, "_v20_recovered") > g.Time {
		return false
	}
	for _, drone := range g.Kuli {
		if drone.Dead || drone.In != 0 || drone.StunT > g.Time || ith17Key(drone) != "cap_stp_drone" || drone.Owner != e.Owner || len(drone.Inside) >= 2 || math.Hypot(drone.X-e.X, drone.Y-e.Y) > 3 {
			continue
		}
		e.HP = 1
		ith17St(g, e).Cool["_v20_recovered"] = g.Time + 30
		g.enter(e, drone)
		g.abFXAdd(afxPulse, drone.X, drone.Y, drone.X, drone.Y, 1.2, abcHeal, .6)
		return true
	}
	return false
}

func v20RypCast(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	s := ith17St(g, e)
	switch a.Key {
	case "v20_sufino_cut":
		changed := false
		for _, o := range g.Kuli {
			if !o.Dead && o.T == ENature && o.NK == NGold && math.Hypot(o.X-x, o.Y-y) <= a.Radius && o.Amount > 0 {
				o.Amount = math.Max(0, o.Amount-100)
				if o.Amount == 0 {
					g.removeQuiet(o)
				}
				changed = true
			}
		}
		return changed
	case "v20_lift_vehicle":
		if t == nil || t.T != EUnit || t.Dead || t.In != 0 || t.Flies() || t.IsShip() || v20RypBio(t) || abBig(t) || len(t.Inside) > 0 || len(e.Inside) > 0 {
			return false
		}
		g.enter(t, e)
		return true
	case "v20_ignite_pebudu":
		return v20RypIgnite(g, x, y, .25)
	case "v20_sorula":
		if !v20RypSand(g, e.X, e.Y) || s.Cool["_v20_sorula"] > g.Time {
			return false
		}
		s.Cool["_v20_sorula"], s.Cool["_v20_sorula_x"], s.Cool["_v20_sorula_y"] = g.Time+5, e.X, e.Y
		e.Ord, e.Path, e.Moving = OIdle, nil, false
		e.StunT = math.Max(e.StunT, g.Time+5)
		g.abFXAdd(afxPulse, e.X, e.Y, e.X, e.Y, 2, hexc(0xc5a76b), 5)
		return true
	case "v20_dismount":
		return v20RypDismount(g, e, false)
	case "v20_ryp_deploy":
		state := v17OtherState(e)
		state.Deployed = !state.Deployed
		e.Ord, e.Path, e.Moving = OIdle, nil, false
		v20RypStats(g, e)
		return true
	case "v20_last_stand":
		s.Cool["_v20_last_stand"] = g.Time + 12
		g.abMods(e, &SFAbility{Dur: 12, Spd: 2})
		v20RypStats(g, e)
		return true
	case "v20_forced_march":
		v20RypNearby(g, e, a.Radius, func(o *Ent) {
			if o.Flies() || o.IsShip() {
				return
			}
			ith17St(g, o).Cool["_v20_march"] = g.Time + 8
			g.abMods(o, &SFAbility{Dur: 8, Spd: 1.3, Taken: .8})
		})
		return true
	case "v20_combat_drugs":
		v20RypNearby(g, e, a.Radius, func(o *Ent) {
			if !v20RypBio(o) {
				return
			}
			o.HP = math.Max(1, o.HP-o.St.HP*.15)
			ith17St(g, o).Cool["_v20_drugs"] = g.Time + 10
			g.abMods(o, &SFAbility{Dur: 10, Spd: 1.2})
		})
		return true
	case "v20_reinforcements":
		changed := false
		v20RypNearby(g, e, a.Radius, func(o *Ent) {
			if strings.HasPrefix(ith17Key(o), "evx_repufuf_") && o.HP < o.St.HP {
				o.HP = math.Min(o.St.HP, o.HP+o.St.HP*.5)
				changed = true
			}
		})
		return changed
	case "v20_finishing_move":
		if t == nil || t.Dead || !abOnlyOK(OnlyBio, t) || abBig(t) || t.HP > t.St.HP*.5 {
			return false
		}
		g.abHurt(e.Owner, e.ID, t, t.HP+t.Shield+1000)
		return true
	}
	return false
}

func v20RypStats(g *Game, e *Ent) {
	key := ith17Key(e)
	if key != "evx_artillery_drone" && key != "cap_suruso" {
		return
	}
	base := *entStats(g.P[e.Owner], e)
	e.St = &base
	if key == "evx_artillery_drone" {
		if e.V17Other != nil && e.V17Other.Deployed {
			g.v17OtherStats(e)
		} else {
			e.St.Atk, e.St.Attacks = 0, nil
		}
	}
	if key == "cap_suruso" && ith17State(e, "_v20_last_stand") > g.Time {
		e.St.Reload *= .5
	}
}

func v20RypTick(g *Game, dt float64) {

	seen := map[int]bool{}
	for _, f := range g.ab.fields {
		if f.T1 <= g.Time || f.Key != v20RypToxic && f.Key != v20RypBurning {
			continue
		}
		for _, o := range g.Kuli {
			if !v20RypGround(o) || seen[o.ID] || math.Hypot(o.CX()-f.X, o.CY()-f.Y) > f.Rad {
				continue
			}
			if f.Key == v20RypToxic && !v20RypBio(o) {
				continue
			}
			seen[o.ID] = true
			dps := 5.0
			if f.Key == v20RypBurning {
				dps = 12
			}
			g.abHurt(f.Owner, f.Caster, o, dps*dt)
		}
	}
	for _, e := range g.Kuli {
		if e.Dead || e.T != EUnit || e.U == nil || e.St == nil || e.Owner < 0 {
			continue
		}
		key := ith17Key(e)
		if e.In != 0 {
			if carrier := g.E(e.In); carrier != nil && ith17Key(carrier) == "cap_stp_drone" {
				e.HP = math.Min(e.St.HP, e.HP+e.St.HP*.05*dt)
			}
			continue
		}
		if key == "cap_begomak" || key == v20RypWorm {
			v20RypWormTick(g, e)
		}
		v20RypStats(g, e)
		if e.StunT > g.Time {
			continue
		}
		if key == "cap_stp_kraken" {
			v20RypNearby(g, e, 4, func(o *Ent) { o.HP = math.Min(o.St.HP, o.HP+2*dt) })
			for _, id := range e.Inside {
				if o := g.E(id); o != nil {
					o.HP = math.Min(o.St.HP, o.HP+2*dt)
				}
			}
		}
		if key == "cap_stp_drone" {
			v20RypNearby(g, e, 3, func(o *Ent) {
				if o != e && v20RypBio(o) {
					o.HP = math.Min(o.St.HP, o.HP+dt)
				}
			})
		}
		if ith17State(e, "_v20_last_stand") > g.Time {
			for _, o := range g.Kuli {
				if v20RypGround(o) && o.T == EUnit && g.P[e.Owner].Enemy(o.Owner) && edgeDist(e, o) <= 2 {
					g.abMods(o, &SFAbility{Dur: .3, Spd: .5})
				}
			}
		}
		v20RypHarvesterTick(g, e, dt)
		v20RypNetikelTick(g, e)
		if key == "cap_nipemu" || key == "vel_gunship" {
			v20RypRearmTick(g, e)
		}
	}

	keep := g.ab.fields[:0]
	for _, f := range g.ab.fields {
		if v20RypOwnField(f) && f.T1 <= g.Time {
			continue
		}
		keep = append(keep, f)
	}
	g.ab.fields = keep
}

func v20RypAI(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
	if a.Key == "v20_dismount" {
		return false
	}
	if a.Key == "v20_sufino_cut" {

		if g.findEnemy(e, 5) == nil {
			return false
		}
		for _, o := range g.Kuli {
			if !o.Dead && o.T == ENature && o.NK == NGold && o.Amount > 0 && math.Hypot(e.X-o.X, e.Y-o.Y) <= a.Range {
				return g.CmdAbility(e, a.Key, o.X, o.Y, nil)
			}
		}
		return false
	}
	if a.Key == "v20_ignite_pebudu" {
		for _, f := range g.ab.fields {
			if f.Key == v20RypToxic && f.T1 > g.Time && math.Hypot(e.X-f.X, e.Y-f.Y) <= a.Range {
				for _, o := range g.Kuli {
					if v20RypGround(o) && p.Enemy(o.Owner) && math.Hypot(o.X-f.X, o.Y-f.Y) <= f.Rad {
						return g.CmdAbility(e, a.Key, f.X, f.Y, nil)
					}
				}
			}
		}
		return false
	}
	if a.Key == "v20_reinforcements" {
		for _, o := range g.Kuli {
			if !o.Dead && o.In == 0 && o.Owner == e.Owner && strings.HasPrefix(ith17Key(o), "evx_repufuf_") && o.HP < o.St.HP*.6 && math.Hypot(e.X-o.X, e.Y-o.Y) <= 5 {
				return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
			}
		}
		return false
	}
	if a.Key == "v20_forced_march" {
		return e.Ord == OMove && math.Hypot(e.GoalX-e.X, e.GoalY-e.Y) > 10 && g.CmdAbility(e, a.Key, e.X, e.Y, nil)
	}
	t := g.findEnemy(e, 10)
	if a.Key == "v20_ryp_deploy" {
		deployed := e.V17Other != nil && e.V17Other.Deployed
		if (t != nil) != deployed {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
		return false
	}
	if t == nil {
		return false
	}
	if a.Key == "v20_finishing_move" {
		if !abOnlyOK(OnlyBio, t) || abBig(t) || t.HP > t.St.HP*.5 {
			return false
		}
		return g.CmdAbility(e, a.Key, t.X, t.Y, t)
	}
	if a.Key == "v20_lift_vehicle" {
		return !v20RypBio(t) && !t.Flies() && !abBig(t) && g.CmdAbility(e, a.Key, t.X, t.Y, t)
	}
	return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
}

func v20RypRearmTick(g *Game, e *Ent) {
	s := ith17St(g, e)
	if s.Cool["_v20_ammo_init"] == 0 || s.Cool["_v20_ammo"] > 0 {
		return
	}
	var base *Ent
	distance := math.Inf(1)
	for _, b := range g.Kuli {
		if b.Dead || b.T != EBuilding || b.BK != BAirbase || !b.Built || b.Owner < 0 || !g.Allied(e.Owner, b.Owner) {
			continue
		}
		if d := math.Hypot(e.X-b.CX(), e.Y-b.CY()); d < distance {
			base, distance = b, d
		}
	}
	if base == nil {
		return
	}
	if distance > 3 {
		s.Cool["_v20_rearm_due"] = 0
		if e.Ord != OMove || math.Hypot(e.GoalX-base.CX(), e.GoalY-base.CY()) > 1 {
			g.CmdMove(e, base.CX(), base.CY())
		}
		return
	}
	if s.Cool["_v20_rearm_due"] == 0 {
		s.Cool["_v20_rearm_due"] = g.Time + 4
		e.Ord, e.Path, e.Moving = OIdle, nil, false
	}
	if g.Time >= s.Cool["_v20_rearm_due"] {
		s.Cool["_v20_ammo"], s.Cool["_v20_rearm_due"] = 4, 0
		if target := g.E(int(s.Cool["_v20_ammo_target"])); target != nil && g.P[e.Owner].Enemy(target.Owner) {
			g.CmdAttack(e, target)
		}
	}
}

func v20RypFlame(g *Game, e, t *Ent) {
	if t == nil || t.Flies() {
		return
	}
	n := 1
	if ith17Key(e) == "vel_mesilib" {
		n = 2
	}
	for stream := 0; stream < n; stream++ {
		dx, dy := t.CX()-e.X, t.CY()-e.Y
		d := math.Hypot(dx, dy)
		if d < .01 {
			return
		}
		dx, dy = dx/d, dy/d
		for _, o := range g.Kuli {
			if o == e || !v20RypGround(o) {
				continue
			}
			ox, oy := o.CX()-e.X, o.CY()-e.Y
			along := ox*dx + oy*dy
			if along > 0 && along <= e.St.Rng+unitRadius(o) && math.Abs(ox*dy-oy*dx) <= .3+unitRadius(o)*.5 {
				g.dealDamage(e.Owner, e.ID, e.St, o, 1/float64(n))
			}
		}
		for _, f := range g.ab.fields {
			ox, oy := f.X-e.X, f.Y-e.Y
			if along := ox*dx + oy*dy; along > 0 && along <= e.St.Rng+f.Rad && math.Abs(ox*dy-oy*dx) <= f.Rad+.3 {
				v20RypIgnite(g, f.X, f.Y, 0)
			}
		}
		side := (float64(stream) - float64(n-1)/2) * .25
		g.abFXAdd(afxBeam, e.X-dy*side, e.Y+dx*side, e.X+dx*e.St.Rng, e.Y+dy*e.St.Rng, .35, hexc(0xff8528), .5)
	}
}
