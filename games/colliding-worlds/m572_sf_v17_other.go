package main

import (
	"math"
	"strings"
)

type V17OtherWorld struct {
	Traps         []V17OtherSmoke
	Graves        []V17OtherGrave
	Smoke         []V17OtherSmoke
	BDACBeacons   []V17OtherSmoke
	BDACPods      []V17OtherSmoke
	PogakoHP      map[int]float64
	EtherealShock map[int]float64
	LeaderShock   map[string]float64
	next          float64
}
type V17OtherGrave struct {
	Owner, UID int
	X, Y, T    float64
	Automaton  bool
}
type V17OtherSmoke struct {
	Owner        int
	X, Y, R, End float64
}
type V17OtherEnt struct {
	Lightning                                          float64
	MarkEnd, MarkStacks                                float64
	DeathRecorded                                      bool
	RevealUntil                                        float64
	Deployed                                           bool
	Gliding                                            bool
	CamoReady                                          float64
	Scanner                                            bool
	AdaptiveEnd, ConversionEnd                         float64
	AvatarTech                                         uint8
	Pilot                                              int
	OriginalUID                                        int
	OriginalHP, MorphEnd, RegenEnd, PhaseEnd, SmokeEnd float64
	ShieldInit                                         bool
}

func v17OtherState(e *Ent) *V17OtherEnt {
	if e.V17Other == nil {
		e.V17Other = &V17OtherEnt{}
	}
	return e.V17Other
}
func v17OtherKey(e *Ent) string {
	if e == nil || e.U == nil {
		return ""
	}
	if u := sfUnitByID[e.U.ID]; u != nil {
		return u.Key
	}
	return ""
}
func v17OtherBuilding(g *Game, x, y float64) *Ent {
	var best *Ent
	bd := 2.0
	for _, b := range g.Kuli {
		if b.Dead || b.T != EBuilding || !b.Built {
			continue
		}
		d := math.Hypot(b.CX()-x, b.CY()-y) - float64(b.fw())*.6
		if d < bd {
			best, bd = b, d
		}
	}
	return best
}
func v17OtherCast(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	p := g.P[e.Owner]
	switch a.Key {
	case "v17_etr_coil", "v17_etr_grenade":
		if a.Tgt == AtSelf {
			x, y = e.X, e.Y
		}
		for _, o := range g.abEnemiesIn(p, x, y, a.Radius, OnlyAll, true) {
			if o.T == EBuilding || abMech(o) {
				if o.V17Other != nil && o.V17Other.AdaptiveEnd > g.Time {
					continue
				}
				o.StunT = math.Max(o.StunT, g.Time+a.Dur)
				o.Shield = 0
				if o.Ab != nil {
					o.Ab.Energy = 0
				}
			}
		}
		if a.Key == "v17_etr_coil" {
			e.StunT = g.Time + 2
		}
	case "v17_capture", "v17_demolish":
		b := v17OtherBuilding(g, x, y)
		if b == nil || b.Owner < 0 || !p.Enemy(b.Owner) || !g.VisibleTo(p, b) || edgeDist(e, b) > a.Range+.4 {
			return false
		}
		if a.Key == "v17_demolish" {
			g.abHurt(e.Owner, e.ID, b, a.Dmg)
			break
		}
		if b.BK == BCastle || b.BK == BWonder || b.BK == BShieldGen || b.BK == BWall || b.BK == BGate {
			return false
		}
		if f := sfOf(g.P[b.Owner].Civ); f != nil {
			for _, s := range f.Supers {
				if b.BK == s.Bld {
					return false
				}
			}
		}
		g.eject(b, 0)
		for _, q := range b.BQueue {
			g.P[b.Owner].Refund(q.Cost)
			if q.Tech != 0 {
				delete(g.P[b.Owner].Busy, q.Tech)
			}
		}
		b.BQueue = nil
		ratio := b.HP / math.Max(1, b.St.HP)
		b.Owner = e.Owner
		b.St = buildingStats(p, b.BK)
		b.HP = b.St.HP * ratio
		b.Sel = false
		g.removeQuiet(e)
		g.dirty = true
	case "v17_deploy":
		s := v17OtherState(e)
		if v17OtherKey(e) == "hxf_gofegak" && !s.Deployed && !v18CanLand(g, e) {
			return false
		}
		s.Deployed = !s.Deployed
		e.St = entStats(p, e)
		e.Ord, e.Path, e.Moving = OIdle, nil, false
		g.v17OtherStats(e)
	case "v17_commandeer":
		if t == nil || t.Owner != e.Owner || t == e {
			return false
		}
		bit := map[string]uint8{"ibrebel_beam": 1, "ibrebel_mesilib": 2, "ibrebel_bike": 4, "ibrebel_stealth": 8}[v17OtherKey(t)]
		s := v17OtherState(e)
		if bit == 0 || s.AvatarTech&bit != 0 {
			return false
		}
		s.AvatarTech |= bit
		g.removeQuiet(t)
		g.v17OtherStats(e)
	case "v17_overload":
		if t == nil {
			return false
		}
		for _, o := range g.abEnemiesIn(p, t.X, t.Y, a.Radius, OnlyAll, true) {
			g.abHurt(e.Owner, e.ID, o, a.Dmg)
		}
		e.HP = math.Max(1, e.HP-e.St.HP*.15)
		e.StunT = g.Time + 2
	case "v17_convert_beam":
		var crystal *Ent
		for _, o := range g.Kuli {
			if !o.Dead && o.T == ENature && o.NK == NGold && o.Amount >= 25 && math.Hypot(o.X-x, o.Y-y) < 2 {
				crystal = o
				break
			}
		}
		if crystal == nil {
			return false
		}
		crystal.Amount -= 25
		g.abMods(e, &SFAbility{Dur: a.Dur, Mul: 1.5})
		v17OtherState(e).ConversionEnd = g.Time + a.Dur
		g.v17OtherStats(e)
	case "v17_loru":
		if v21LORUKey(p) != "" {
			return g.v21DeployLORU(e, int(x), int(y), false)
		}
		px, py := int(x), int(y)
		if !g.CanPlace(p, BTownCenter, px, py) {
			return false
		}
		hp := e.HP / math.Max(1, e.St.HP)
		b := g.PlaceBuilding(e.Owner, BTownCenter, px, py, true)
		if b == nil {
			return false
		}
		b.HP = math.Max(1, b.St.HP*hp)
		g.removeQuiet(e)
	case "dfs_orb":
		n := 0
		keep := g.V17Other.Graves[:0]
		g.updatePop()
		for _, v := range g.V17Other.Graves {
			if v.Automaton && v.Owner == e.Owner && g.Time-v.T <= 90 && math.Hypot(v.X-e.X, v.Y-e.Y) <= a.Radius && p.Pop < p.PopCap {
				if o := g.SpawnUnit(e.Owner, v.UID, v.X, v.Y); o != nil {
					o.HP = o.St.HP * .5
					n++
					p.Pop++
					continue
				}
			}
			keep = append(keep, v)
		}
		g.V17Other.Graves = keep
		if n == 0 {
			return false
		}
	case "veil_dark":
		if e.HP < e.St.HP*.5 {
			return false
		}
		b := *a
		b.Kind = AbCloak
		return g.abApply(e, &b, e.X, e.Y, nil, a.Col)
	case "v17_solar_pulse":
		g.ab.reveals = append(g.ab.reveals, abReveal{Owner: e.Owner, X: x, Y: y, Rad: a.Radius, T1: g.Time + a.Dur})
		for _, o := range g.abEnemiesIn(p, x, y, a.Radius, OnlyAll, false) {
			if o.St.Rng >= 2 {
				s := g.abSt(o)
				s.AtkT, s.AtkMul = g.Time+a.Dur, 0
			}
		}
		g.ab.detT = 0
	case "v17_phase":
		for _, o := range g.Kuli {
			if !o.Dead && o.T == EUnit && o.Owner == e.Owner && o.In == 0 && (o == e || a.Radius > 0 && math.Hypot(o.X-e.X, o.Y-e.Y) <= a.Radius) {
				v17OtherState(o).PhaseEnd = g.Time + a.Dur
			}
		}
	case "nightmare":
		for _, o := range g.abEnemiesIn(p, e.X, e.Y, a.Radius, OnlyAll, false) {
			dx, dy := o.X-e.X, o.Y-e.Y
			d := math.Max(.1, math.Hypot(dx, dy))
			g.CmdMove(o, o.X+dx/d*7, o.Y+dy/d*7)
			s := g.abSt(o)
			s.AtkT, s.AtkMul = g.Time+a.Dur, 0
		}
	case "v17_phylactery":
		v17OtherState(e).RegenEnd = g.Time + a.Dur
	case "v17_dikepeb":
		id := g.abUnitID(e, "sac_dikepeb")
		if id == 0 {
			return false
		}
		s := v17OtherState(e)
		if s.OriginalUID != 0 {
			return false
		}
		s.OriginalUID, s.OriginalHP, s.MorphEnd = e.U.ID, e.HP, g.Time+a.Dur
		e.U = GD.Units[id]
		e.St = entStats(p, e)
		e.HP = e.St.HP
	case "lodage_jack", "v17_possess":
		if t == nil || !abMech(t) || abBig(t) || t.IsShip() || t.Flies() && a.Key == "v17_possess" || t.Owner == e.Owner {
			return false
		}
		g.abSetOwner(t, e.Owner)
		g.enter(e, t)
		v17OtherState(t).Pilot = e.ID
		g.v17OtherStats(t)
	case "v17_scarabs":
		if e.HP < e.St.HP*.2 {
			return false
		}
		e.HP -= e.St.HP * .15
		for i := 0; i < 2; i++ {
			g.SpawnUnit(e.Owner, g.abUnitID(e, "sac_bogale"), e.X+float64(i)+1, e.Y+1)
		}
	case "v17_summoning":
		b := v17OtherBuilding(g, x, y)
		if b == nil || b.Owner != e.Owner || b.BK == BTower || b.BK == BDefInf || b.BK == BDefVeh || b.BK == BDefAir {
			return false
		}
		nx, ny, ok := g.Map.FreeNear(int(b.CX())+b.fw(), int(b.CY()), false)
		if !ok {
			return false
		}
		e.X, e.Y = float64(nx)+.5, float64(ny)+.5
		e.Ord, e.Path = OIdle, nil
	case "v17_holo":
		return g.g9Hallucinate(e, a, x, y, t)
	case "v17_feral_leap", "v17_lodage_slam", "v17_ram":
		if t == nil || a.Key == "v17_ram" && t.Flies() {
			return false
		}
		ang := math.Atan2(e.Y-t.Y, e.X-t.X)
		nx, ny := t.X+math.Cos(ang), t.Y+math.Sin(ang)
		if !g.Map.Passable(int(nx), int(ny), false) {
			return false
		}
		e.X, e.Y, e.Path = nx, ny, nil
		b := *a
		b.Kind = AbBolt
		g.abHit(e, &b, t, e.X, e.Y)
		if a.Radius > 0 {
			for _, o := range g.abEnemiesIn(p, t.X, t.Y, a.Radius, OnlyAll, false) {
				if o != t {
					g.abHurt(e.Owner, e.ID, o, a.Dmg*.6)
				}
			}
		}
	case "v17_cannibalise":
		for i, v := range g.V17Other.Graves {
			if !v.Automaton && math.Hypot(v.X-x, v.Y-y) <= 1.5 && math.Hypot(v.X-e.X, v.Y-e.Y) <= 3 {
				g.V17Other.Graves = append(g.V17Other.Graves[:i], g.V17Other.Graves[i+1:]...)
				if g.V17Other.PogakoHP == nil {
					g.V17Other.PogakoHP = map[int]float64{}
				}
				g.V17Other.PogakoHP[e.Owner] = math.Min(.25, g.V17Other.PogakoHP[e.Owner]+.025)
				g.v17OtherStats(e)
				e.HP = math.Min(e.St.HP, e.HP+e.St.HP*.3)
				return true
			}
		}
		return false
	case "v17_smoke":
		g.V17Other.Smoke = append(g.V17Other.Smoke, V17OtherSmoke{e.Owner, x, y, a.Radius, g.Time + a.Dur})
	case "v17_self_destruct":
		for _, o := range g.abEnemiesIn(p, e.X, e.Y, a.Radius, OnlyAll, true) {
			g.abHurt(e.Owner, e.ID, o, a.Dmg)
		}
		g.kill(e, e.Owner)
	default:
		return false
	}
	g.abFXAdd(afxBeve, x, y, x, y, math.Max(.8, a.Radius), a.Col, .7)
	return true
}
func (g *Game) v17OtherHidden(e *Ent) (bool, bool) {
	if e == nil || e.Dead || e.T != EUnit {
		return false, false
	}
	if e.Ab != nil && e.Ab.HideT > g.Time {
		return true, true
	}
	k := v17OtherKey(e)
	if e.V17Other != nil && e.V17Other.SmokeEnd > g.Time {
		return true, true
	}
	switch k {
	case "cap_scout", "vel_scout", "cap_apc":
		return !e.Moving && e.Ord != OAttack && e.V17Other != nil && e.V17Other.CamoReady > 0 && g.Time >= e.V17Other.CamoReady && e.V17Other.RevealUntil <= g.Time, true
	case "khv_pipari":
		return !e.Moving && e.Ord != OAttack && (e.V17Other == nil || e.V17Other.RevealUntil <= g.Time), true
	case "vel_stp_surveyor":
		for _, o := range g.Kuli {
			if !o.Dead && o.Owner >= 0 && g.P[e.Owner].Enemy(o.Owner) && math.Hypot(o.X-e.X, o.Y-e.Y) < 4 {
				return false, true
			}
		}
		return true, true
	case "ibrebel_shadow", "ibrebel_stealth", "ibrebel_specter", "ibrebel_gereka", "ibrebel_harvester", "ibrebel_commando", "cap_muzobi", "cap_begomak":
		return e.V17Other == nil || e.V17Other.RevealUntil <= g.Time, true
	case "ibrebel_effigy":
		if e.V17Other != nil && e.V17Other.AvatarTech&8 != 0 {
			return e.V17Other.RevealUntil <= g.Time, true
		}
	}
	return false, false
}
func v17OtherDetectR(e *Ent) float64 {
	if e != nil && e.V17Other != nil && e.V17Other.Scanner {
		return 8
	}
	if e == nil || e.Dead {
		return 0
	}
	switch v17OtherKey(e) {
	case "iloin_nelazu", "iloin_nelazu2", "ibrebel_bike", "khv_homing", "pactguard_pathfinder", "pactguard_stingwing", "hxf_pefele", "hxf_engineer":
		return 8
	case "iloin_rig":
		if e.V17Other != nil && e.V17Other.Deployed {
			return 8
		}
	case "ibrebel_effigy":
		if e.V17Other != nil && e.V17Other.AvatarTech&4 != 0 {
			return 8
		}
	}
	return 0
}
func v17OtherMobileSource(e *Ent) (bool, bool) {
	if e == nil || e.Dead || e.In != 0 {
		return false, false
	}
	k := v17OtherKey(e)
	return k == "kkr_shield" || k == "kkr_shield2" || k == "fhr_pumifok", strings.HasSuffix(k, "_power") || strings.HasSuffix(k, "_power_autom")
}
func v17OtherAutomatonInfantry(k string) bool {
	switch k {
	case "sac_warrior", "sac_semata", "sac_undying", "sac_pariah", "sac_firekun", "sac_zulusop", "sac_praetorian":
		return true
	}
	return false
}
func (g *Game) v17OtherOnDeath(e *Ent) {
	if e == nil || e.T != EUnit || e.U == nil || e.Owner < 0 || e.Ab != nil && e.Ab.Illu || e.DeadT > 100 {
		return
	}
	s := v17OtherState(e)
	if s.DeathRecorded {
		return
	}
	s.DeathRecorded = true
	k := v17OtherKey(e)
	if s.Pilot != 0 {
		if pilot := g.byID[s.Pilot]; pilot != nil && !pilot.Dead {
			pilot.HP = math.Max(1, pilot.HP*.5)
		}
	}
	if k == "pactguard_envoy" {
		if g.V17Other.EtherealShock == nil {
			g.V17Other.EtherealShock = map[int]float64{}
		}
		g.V17Other.EtherealShock[e.Owner] = g.Time + 20
	} else if fac := r24t2Leaders[k]; fac != "" && !(e.Ab != nil && e.Ab.Illu) {
		if g.V17Other.LeaderShock == nil {
			g.V17Other.LeaderShock = map[string]float64{}
		}
		g.V17Other.LeaderShock[r24t2ShockKey(e.Owner, fac)] = g.Time + 20
	}
	if (!abBig(e) || v21FantasyUnit(e.U)) && !e.IsShip() && !e.Flies() && (v17OtherAutomatonInfantry(k) || !abMech(e)) {
		g.V17Other.Graves = append(g.V17Other.Graves, V17OtherGrave{e.Owner, e.U.ID, e.X, e.Y, g.Time, v17OtherAutomatonInfantry(k)})
	}
	unit, count := "", 0
	if k == "mut_carrier" {
		unit, count = "mut_infection", 3
	}
	if k == "vel_stp_refizop" {
		unit, count = "vel_stp_trooper", 2
	}
	for i := 0; i < count; i++ {
		if o := g.SpawnUnit(e.Owner, g.abUnitID(e, unit), e.X+float64(i)*.5, e.Y+.5); o != nil && k == "vel_stp_refizop" {
			o.HP = o.St.HP * .5
		}
	}
}
func (g *Game) v17OtherStats(e *Ent) {
	if e.U == nil || e.St == nil || e.Owner < 0 {
		return
	}
	defer g.v20BDACStats(e)
	k, s := v17OtherKey(e), e.V17Other
	if k == "iloin_zone" || k == "iloin_pobeta" {
		s = v17OtherState(e)
		s.Scanner = k == "iloin_pobeta" || g.P[e.Owner].Techs[v19ScannerResearch]
	}
	shield := v17OtherNativeShield(e)
	needs := v17OtherCannon(e) || shield > 0 || k == "cap_kindjal" || v19RypScout(e) || s != nil && (s.Scanner || s.AdaptiveEnd != 0 || s.ConversionEnd != 0 || s.Deployed || s.Gliding || s.AvatarTech != 0 || s.Pilot != 0) || k == "pactguard_pogako" && g.V17Other.PogakoHP[e.Owner] > 0
	if !needs {
		return
	}
	base := *entStats(g.P[e.Owner], e)
	e.St = &base
	originalAtk := base.Atk
	defer func() {
		v19SyncAttack(e.St, originalAtk)
		if k == "cap_kindjal" && (s == nil || !s.Deployed) {
			e.St.Attacks = map[int]float64{clsPierce: e.St.Atk}
		}
	}()
	if v19RypScout(e) {
		e.St.Atk = 0
	}
	if k == "cap_kindjal" && (s == nil || !s.Deployed) {
		e.St.Rng, e.St.Blast, e.St.Atk = 3, 0, e.St.Atk*.35
	}
	if shield > 0 {
		e.St.Shield = e.St.HP * shield
		state := v17OtherState(e)
		if !state.ShieldInit {
			e.Shield = e.St.Shield
			state.ShieldInit = true
		}
	}
	if k == "pactguard_pogako" {
		e.St.HP *= 1 + g.V17Other.PogakoHP[e.Owner]
	}
	if v17OtherCannon(e) && (s == nil || !s.Deployed) {
		e.St.Atk = 0
	}
	if s == nil {
		return
	}
	if k == "iloin_zone" && s.Scanner {
		e.St.LOS += 2
	}
	if s.ConversionEnd > g.Time {
		e.St.Rng += 2
	}
	if s.AdaptiveEnd > g.Time {
		e.St.Reload *= 1.5
	}
	if s.Deployed {
		e.St.Spd = 0
		e.St.Rng += 3
		e.St.Atk *= 1.3
		if k == "iloin_rig" {
			e.St.Atk, e.St.Rng = 35, 8
		}
		if k == "hxf_gofegak" {
			e.St.Blast = math.Max(e.St.Blast, 2)
		}
	}
	if s.Gliding {
		e.St.Atk = 0
		e.St.Spd *= 1.4
	}
	if s.AvatarTech&1 != 0 {
		e.St.Atk *= 1.4
	}
	if s.AvatarTech&2 != 0 {
		e.St.Blast = math.Max(e.St.Blast, 1.8)
	}
	if s.Pilot != 0 {
		if pilot := g.E(s.Pilot); pilot != nil && pilot.In == e.ID {
			e.St.Atk *= 1.3
			e.St.Spd *= 1.15
		} else {
			s.Pilot = 0
		}
	}
}
func (g *Game) v17OtherTaken(t *Ent) float64 {
	if t.V17Other != nil && t.V17Other.AdaptiveEnd > g.Time {
		return .6
	}
	if v17OtherKey(t) == "ibrebel_reckoner" && t.V17Other != nil && t.V17Other.Deployed {
		return .65
	}
	if s := t.V17Other; s != nil && (s.PhaseEnd > g.Time || s.OriginalUID != 0 && s.MorphEnd > g.Time) {
		return 0
	}
	if s := t.V17Other; s != nil && s.MarkEnd > g.Time {
		return 1 + s.MarkStacks*.05
	}
	return 1
}
func (g *Game) v17OtherOutgoing(src int) float64 {
	if e := g.byID[src]; e != nil && e.V17Other != nil && (e.V17Other.PhaseEnd > g.Time || e.V17Other.SmokeEnd > g.Time) {
		return 0
	}
	return 1
}
func (g *Game) v17OtherDamageMul(src int, t *Ent) float64 {
	m := g.v17OtherOutgoing(src)
	if a := g.byID[src]; a != nil && a.St != nil && a.St.Rng >= 2 && t.V17Other != nil && t.V17Other.RegenEnd > g.Time {
		m *= .6
	}
	return m
}
func (g *Game) v17OtherUpdate(dt float64) {
	w := &g.V17Other
	if g.Time < w.next {
		return
	}
	dt = .2
	w.next = g.Time + dt
	g.v17OtherTraps()
	n := 0
	for _, v := range w.Graves {
		if g.Time-v.T <= 90 {
			w.Graves[n] = v
			n++
		}
	}
	w.Graves = w.Graves[:n]
	n = 0
	for _, v := range w.Smoke {
		if g.Time < v.End {
			w.Smoke[n] = v
			n++
		}
	}
	w.Smoke = w.Smoke[:n]
	for _, e := range g.Kuli {
		if e.T != EUnit || e.U == nil || e.Owner < 0 {
			continue
		}
		if e.Dead {
			g.v17OtherOnDeath(e)
			continue
		}
		if e.In != 0 {
			continue
		}
		key := v17OtherKey(e)
		if key == "ibrebel_reckoner" && e.HP < e.St.HP*.25 && (e.V17Other == nil || !e.V17Other.Deployed) {
			g.CmdAbility(e, "v17_deploy", e.X, e.Y, nil)
		}
		if v19RypScout(e) || key == "cap_apc" {
			s := v17OtherState(e)
			if e.Moving || e.Ord == OAttack || s.CamoReady == 0 {
				s.CamoReady = g.Time + 3
			}
		}
		if s := e.V17Other; s != nil {
			if s.OriginalUID != 0 && g.Time >= s.MorphEnd {
				e.U = GD.Units[s.OriginalUID]
				e.St = entStats(g.P[e.Owner], e)
				e.HP = math.Min(e.St.HP, math.Max(1, s.OriginalHP))
				s.OriginalUID = 0
			}
			if s.RegenEnd > g.Time {
				e.HP = math.Min(e.St.HP, e.HP+e.St.HP*.02*dt)
			}
		}
		if strings.HasPrefix(key, "ibrebel_") || key == "cap_muzobi" || key == "cap_begomak" || key == "khv_pipari" || key == "cap_apc" {
			if e.Anim == 2 && e.AnimT < .25 {
				v17OtherState(e).RevealUntil = g.Time + 1.5
			}
		}
		g.v17OtherStats(e)
		if key == "vel_stp_nabofez" || strings.HasSuffix(key, "_decimator") && e.St.Shield > 0 {
			e.HP = math.Min(e.St.HP, e.HP+e.St.HP*.005*dt)
		}

		if r24t2Buffed(g.P[e.Owner], e) {
			s := g.abSt(e)
			if s.AtkT <= g.Time+.3 {
				s.AtkT, s.AtkMul = g.Time+.3, r24t2AtkMul
			}
			if s.TakenT <= g.Time+.3 {
				s.TakenT, s.TakenMul = g.Time+.3, r24t2TakenMul
			}
		}
		if w.EtherealShock[e.Owner] > g.Time && e.U.FacKey == "pactguard" {
			s := g.abSt(e)
			s.AtkT, s.AtkMul = w.EtherealShock[e.Owner], .65
		} else if t := w.LeaderShock[r24t2ShockKey(e.Owner, e.U.FacKey)]; t > g.Time && e.U.FacKey != "" {
			s := g.abSt(e)
			s.AtkT, s.AtkMul = t, .65
		}
		for _, v := range w.Smoke {
			if g.Allied(v.Owner, e.Owner) && math.Hypot(e.X-v.X, e.Y-v.Y) <= v.R {
				v17OtherState(e).SmokeEnd = g.Time + .3
				g.abSt(e).HideT = math.Max(g.abSt(e).HideT, g.Time+.3)
			}
		}
		if key == "cap_stp_warden" {
			for _, o := range g.Kuli {
				if !o.Dead && o.T == EUnit && o.Owner == e.Owner && o.In == 0 && math.Hypot(o.X-e.X, o.Y-e.Y) <= 4 {
					s := g.abSt(o)
					if s.TakenT <= g.Time+.3 {
						s.TakenT, s.TakenMul = g.Time+.3, .8
					}
				}
			}
		}
		if key == "evx_repufuf_sword" {
			count := 0
			for _, o := range g.Kuli {
				if !o.Dead && o.T == EUnit && o.Owner == e.Owner && o != e && abOnlyOK(OnlyBio, o) && math.Hypot(o.X-e.X, o.Y-e.Y) <= 3 {
					count++
				}
			}
			s := g.abSt(e)
			if s.AtkT <= g.Time+.3 {
				s.AtkT, s.AtkMul = g.Time+.3, 1+math.Min(.4, float64(count)*.05)
			}
		}
	}
}
func v17OtherAI(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
	switch a.Key {
	case "dfs_orb":
		for _, v := range g.V17Other.Graves {
			if v.Automaton && v.Owner == e.Owner && math.Hypot(v.X-e.X, v.Y-e.Y) <= a.Radius {
				return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
			}
		}
	case "v17_deploy":
		s := v17OtherState(e)
		enemy := g.findEnemy(e, 10)
		if !s.Deployed && enemy != nil || s.Deployed && enemy == nil {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
	case "v17_phylactery":
		if e.HP < e.St.HP*.7 {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
	case "v17_capture", "v17_demolish":
		for _, b := range g.Kuli {
			if b.T == EBuilding && !b.Dead && b.Owner >= 0 && p.Enemy(b.Owner) && g.VisibleTo(p, b) && edgeDist(e, b) <= a.Range+2 {
				return g.CmdAbility(e, a.Key, b.CX(), b.CY(), nil)
			}
		}
	case "v17_cannibalise":
		for _, v := range g.V17Other.Graves {
			if !v.Automaton && math.Hypot(v.X-e.X, v.Y-e.Y) < 3 {
				return g.CmdAbility(e, a.Key, v.X, v.Y, nil)
			}
		}
	case "v17_smoke":
		if e.HP < e.St.HP*.6 {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
	case "v17_possess", "lodage_jack", "v17_ram", "v17_feral_leap", "v17_lodage_slam", "v17_overload":
		if t := g.aiAbTarget(p, e, a, a.Range+2, func(o *Ent) float64 {
			if abBig(o) {
				return 0
			}
			return o.HP
		}); t != nil {
			return g.CmdAbility(e, a.Key, t.X, t.Y, t)
		}
	case "v17_etr_grenade", "v17_solar_pulse":
		x, y, score := g.aiAbCluster(p, e, a, a.Range+2)
		if score >= 2 {
			return g.CmdAbility(e, a.Key, x, y, nil)
		}
	case "v17_etr_coil", "nightmare", "veil_dark", "v17_phase", "v17_dikepeb", "v17_scarabs", "v17_self_destruct":
		if g.findEnemy(e, 5) != nil {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
	}
	return false
}
