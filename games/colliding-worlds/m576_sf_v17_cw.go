package main

import "math"

type zraV17State struct {
	DetectorReveals            bool
	DisguiseUID, DisguiseOwner int
	Tree                       bool
	LastBusy, RevealT          float64
	InsideN                    int
	Controller, ControlFrom    int
	KdauxT, KdauxNext          float64
	DroneOwner, DroneUID       int
	DroneDPS                   float64
	Bombs                      []zraV17Bomb
	WeaponMode                 int
}
type zraV17Bomb struct {
	Owner, Caster      int
	At, Damage, Radius float64
	Col                RGB
}

func zraV17St(g *Game, e *Ent) *zraV17State {
	s := g.abSt(e)
	if s.ZRA == nil {
		s.ZRA = &zraV17State{}
	}
	return s.ZRA
}
func zraV17Key(e *Ent) string {
	if e != nil && e.U != nil {
		if u := sfUnitByID[e.U.ID]; u != nil {
			return u.Key
		}
	}
	return ""
}
func zraV17Amphibious(e *Ent) bool {
	switch zraV17Key(e) {
	case "kabu_rulamu", "poza_ruronid", "poza_stingray", "poza_fasane", "poza_kobelo", "sofi_kobelo", "sofi_great_suit", "sofi_sisugos", "sofi_robot", "kabu_sudden", "kabu_vapove", "kabu_collector", "cwv_hover":
		return true
	}
	return false
}
func zraV17MorphOnly(key string) bool {
	if key == publicWingAircraft {
		return true
	}
	switch key {
	case "kabu_pesinu", "kabu_chopper", "kabu_bezaba", "kabu_giga_air", "poza_siege_d", "kabu_vapove":
		return true
	}
	return false
}
func init() {
	sfTickHooks = append(sfTickHooks, zraV17Tick)
	for _, fac := range []string{"cw_allies", "cw_soviets", "cw_panasia", "cw_vampires"} {
		sfAddUnits(fac, zraV17Faction)
	}
	sfAbCustom["sofi_disguise"] = zraV17Disguise
	sfAbCustom["kabu_disguise"] = zraV17Disguise
	sfAbCustom["sofi_vetunoz"] = zraV17Tree
	sfAbCustom["cwv_kdaux_gas"] = zraV17Kdaux
	for _, k := range []string{"poza_precision", "poza_multiwar", "poza_terega"} {
		sfAbCustom[k] = zraV17Weapon
	}
	sfAbCustomDesc["sofi_disguise"] = ""
	sfAbCustomDesc["kabu_disguise"] = ""
	sfAbCustomDesc["sofi_vetunoz"] = ""
	sfAbCustomDesc["cwv_kdaux_gas"] = ""
	sfAbCustomDesc["poza_precision"] = ""
	sfAbCustomDesc["poza_multiwar"] = ""
	sfAbCustomDesc["poza_terega"] = ""
	sfAbCustomAI["poza_ralate"] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
		if g.aiEnemiesNear(p, e.X, e.Y, 5) > 0 || pozaEnemyBld(g, p, e.X, e.Y, 14, true) == nil {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
		return false
	}
	sfAbCustomAI["sofi_disguise"] = zraV17DisguiseAI
	sfAbCustomAI["kabu_disguise"] = zraV17DisguiseAI
	sfAbCustomAI["cwv_kdaux_gas"] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
		if len(g.abEnemiesIn(p, e.X, e.Y, a.Radius, OnlyAll, false)) > 0 {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
		return false
	}
	sfAbCustomAI["poza_multiwar"] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
		if zraV17St(g, e).WeaponMode == 0 && g.aiEnemiesNear(p, e.X, e.Y, 14) > 3 {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
		return false
	}
	sfAbCustomAI["poza_precision"] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
		if zraV17St(g, e).WeaponMode != 0 && g.aiEnemiesNear(p, e.X, e.Y, 14) < 3 {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
		return false
	}
	sfAbCustomAI["poza_terega"] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
		if (g.aiEnemiesNear(p, e.X, e.Y, 4) > 0) != (zraV17St(g, e).WeaponMode != 0) {
			return g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
		return false
	}
}
func zraV17Faction(f *SFFaction) {
	prod := map[string]BKind{"poza_zulekan": BBarracks, "poza_maserar": BStable, "poza_gizatob": BBarracks, "poza_mindcommando": BBarracks, "poza_vampcorps": BBarracks, "poza_dozasa": BBarracks, "poza_lulana": BBarracks, "poza_folule": BStable, "poza_siege": BStable, "sofi_gesupo": BBarracks, "sofi_frogman": BBarracks, "sofi_ccommando": BBarracks, "sofi_mezogi": BBarracks, "cwv_prime": BBarracks, "kabu_mapugu": BBarracks, "poza_mortar": BStable}
	for _, u := range f.Units {
		if b, ok := prod[u.Key]; ok {
			u.Bld = b
			u.Note = ""
		}
		if zraV17MorphOnly(u.Key) {
			u.Note = ""
		}
		if u.Key == "kabu_sudden" {
			u.Role = RTransport
			u.Tune = func(d *UnitData) { d.Cat = "vehicle"; d.Atk = 0; d.Attacks = nil; d.Garrison = 5 }
			u.Note = ""
		}
		for _, a := range u.Abilities {
			switch a.Key {
			case "sofi_disguise", "kabu_disguise":
				a.Kind, a.Tgt, a.Range = AbCustom, AtEnemy, 12
				a.Drain = 0
				a.Est = false
				a.Orig = "세계관"
				a.Desc = ""
			case "sofi_vetunoz":
				a.Kind = AbCustom
				a.Orig = "세계관"
				a.Est = false
				a.Desc = ""
			case "cwv_kdaux_gas":
				a.Kind = AbCustom
				a.Orig = "세계관"
				a.Est = false
				a.Desc = ""
			case "poza_precision", "poza_multiwar", "poza_terega":
				a.Kind, a.Tgt, a.Cool, a.Dur, a.Energy = AbCustom, AtSelf, 1, 0, 0
				a.Range = 0
				a.Est = false
				a.Desc = ""
			}
		}
	}
	if f.Key == "cw_vampires" {
		if f.BldTune == nil {
			f.BldTune = map[BKind]func(*BuildingData){}
		}
		f.BldTune[BDefAir] = func(d *BuildingData) { d.Attacks = append(d.Attacks, [2]int{clsInf, 5}) }
		f.BldTune[BDefVeh] = func(d *BuildingData) { d.Atk, d.Rng, d.Garrison = 0, 0, 1; d.Attacks = nil }
		f.BldDesc[BDefVeh] = ""
		f.BldDesc[BDefAir] = ""
	}
}
func zraV17Disguise(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if t == nil || t.T != EUnit || t.Dead || t.Flies() || t.In != 0 {
		return false
	}
	if (a.Key == "sofi_disguise" && abMech(t)) || (a.Key == "kabu_disguise" && !abMech(t)) {
		return false
	}
	s := zraV17St(g, e)
	s.DisguiseUID, s.DisguiseOwner, s.Tree = t.U.ID, t.Owner, false
	s.InsideN = len(e.Inside)
	s.RevealT = 0
	e.Ab.Cloak, e.Ab.HideT = false, 0
	return true
}
func zraV17Tree(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	if e.Moving {
		return false
	}
	s := zraV17St(g, e)
	s.Tree = true
	s.DisguiseUID = 0
	s.LastBusy = g.Time - 3
	return true
}
func zraV17DisguiseAI(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
	if e.Ab != nil && e.Ab.ZRA != nil && (e.Ab.ZRA.DisguiseUID != 0 || e.Ab.ZRA.RevealT > g.Time) {
		return false
	}
	var best *Ent
	g.near(e.X, e.Y, a.Range, func(o *Ent) bool {
		if o.T == EUnit && !o.Dead && o.Owner >= 0 && p.Enemy(o.Owner) && !o.Flies() && g.VisibleTo(p, o) && ((a.Key == "sofi_disguise" && !abMech(o)) || (a.Key == "kabu_disguise" && abMech(o))) {
			best = o
			return true
		}
		return false
	})
	return best != nil && g.CmdAbility(e, a.Key, best.X, best.Y, best)
}

func zraV17Deceived(g *Game, p *Player, e *Ent) bool {
	if e == nil || e.Ab == nil || e.Ab.ZRA == nil || p == nil || !p.Enemy(e.Owner) {
		return false
	}
	s := e.Ab.ZRA
	if s.RevealT > g.Time || (s.DisguiseUID == 0 && !s.Tree) {
		return false
	}
	found := false
	g.near(e.X, e.Y, 16, func(d *Ent) bool {
		if d.Dead || d.In != 0 || d.Owner < 0 || !g.Allied(p.ID, d.Owner) {
			return false
		}
		k := zraV17Key(d)
		dist := math.Hypot(d.CX()-e.X, d.CY()-e.Y)
		if dist <= 7 && (k == "sofi_dog" || k == "poza_dog" || k == "poza_ginoze") || s.DetectorReveals && dist <= abDetectR(d) {
			found = true
			return true
		}
		return false
	})
	return !found
}

func zraV17DisguiseAppearance(g *Game, p *Player, e *Ent) (*UnitData, int, bool) {
	if !zraV17Deceived(g, p, e) {
		return nil, 0, false
	}
	s := e.Ab.ZRA
	return GD.Units[s.DisguiseUID], s.DisguiseOwner, s.Tree
}
func zraV17Kdaux(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	hit := false
	for _, o := range g.abEnemiesIn(g.P[e.Owner], e.X, e.Y, a.Radius, OnlyAll, false) {
		if o.Flies() || abBig(o) {
			continue
		}
		zraV17St(g, o).KdauxT = g.Time + a.Dur
		hit = true
	}
	if hit {
		g.abFXAdd(afxBeve, e.X, e.Y, e.X, e.Y, a.Radius, a.Col, 1)
	}
	return hit
}
func zraV17Weapon(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	s := zraV17St(g, e)
	switch a.Key {
	case "poza_precision":
		s.WeaponMode = 0
	case "poza_multiwar":
		s.WeaponMode = 1
	default:
		s.WeaponMode = 1 - s.WeaponMode
	}
	zraV17WeaponStats(g, e)
	return true
}
func zraV17WeaponStats(g *Game, e *Ent) {
	key := zraV17Key(e)
	if key != "poza_v4" && key != "poza_mortar" {
		return
	}
	base := g.P[e.Owner].Stats(e.U)
	st := *base
	st.Attacks = map[int]float64{}
	for k, v := range base.Attacks {
		st.Attacks[k] = v
	}
	if e.Ab.ZRA.WeaponMode != 0 {
		mul := .6
		if key == "poza_v4" {
			st.Blast = 2.6
			mul = .58
		} else {
			st.Rng, st.Reload, st.Blast = 4.5, 1.2, 1.4
		}
		st.Atk *= mul
		for k, v := range st.Attacks {
			st.Attacks[k] = v * mul
		}
	}
	e.St = &st
}
func zraV17Tick(g *Game, dt float64) {
	for _, e := range g.Kuli {
		if e.Dead {
			if e.Ab != nil && e.Ab.ZRA != nil {
				for _, b := range e.Ab.ZRA.Bombs {
					zraV17Explode(g, e, b)
				}
				e.Ab.ZRA.Bombs = nil
			}
			continue
		}
		if e.Owner < 0 {
			continue
		}
		key := zraV17Key(e)
		if key == "kvg_vegisut" {
			zraV17Vegisut(g, e)
		}
		if key == "sofi_shimmer" {
			s := zraV17St(g, e)
			e.Ab.Cloak, e.Ab.HideT = false, 0
			if e.Moving || e.Ord == OAttack || e.Ord == OAttackMove {
				s.LastBusy = g.Time
				s.Tree = false
			} else if g.Time-s.LastBusy >= 2 {
				s.Tree = true
			}
		}
		if e.Ab == nil || e.Ab.ZRA == nil {
			continue
		}
		s := e.Ab.ZRA
		if s.DisguiseUID != 0 && (e.Ord == OAttack || e.Ord == OConvert || len(e.Inside) < s.InsideN) {
			s.DisguiseUID = 0
			s.Tree = false
		}
		s.InsideN = len(e.Inside)
		if s.Controller != 0 {
			c := g.E(s.Controller)
			if c == nil || c.Dead || c.Owner != e.Owner {
				from := s.ControlFrom
				s.Controller = 0
				if from >= 0 && from < len(g.P) && !g.P[from].Defeated {
					g.abSetOwner(e, from)
				}
			}
		}
		if s.DroneDPS > 0 {
			repaired := false
			g.near(e.X, e.Y, 4, func(b *Ent) bool {
				if b.T == EBuilding && !b.Dead && b.Built && b.BK == BBlacksmith && g.Allied(e.Owner, b.Owner) {
					repaired = true
					return true
				}
				return false
			})
			if repaired {
				s.DroneDPS = 0
			} else {
				g.abHurt(s.DroneOwner, 0, e, s.DroneDPS*dt)
				if e.Dead && s.DroneUID != 0 {
					g.SpawnUnit(s.DroneOwner, s.DroneUID, e.X, e.Y)
					s.DroneUID = 0
				}
			}
		}
		if len(s.Bombs) > 0 {
			keep := s.Bombs[:0]
			for _, b := range s.Bombs {
				if g.Time < b.At && !e.Dead {
					keep = append(keep, b)
				} else {
					zraV17Explode(g, e, b)
				}
			}
			s.Bombs = keep
		}
		if e.Dead {
			continue
		}
		if s.KdauxT > g.Time {
			zraV17KdauxStep(g, e, s, dt)
		}
		if key == "poza_v4" || key == "poza_mortar" {
			zraV17WeaponStats(g, e)
		}
	}
	zraV17Bunkers(g)
}
func zraV17Explode(g *Game, e *Ent, b zraV17Bomb) {
	g.Sup = append(g.Sup, &SupFX{Kind: SupStrike, Owner: b.Owner, X: e.CX(), Y: e.CY(), T0: g.Time, T1: g.Time, Dmg: b.Damage, Rad: b.Radius, Col: b.Col})
}
func zraV17KdauxStep(g *Game, e *Ent, s *zraV17State, dt float64) {
	e.StunT = math.Max(e.StunT, g.Time+dt*2)
	e.Ord, e.Tgt = OIdle, 0
	var tgt *Ent
	dist := math.Inf(1)
	g.near(e.X, e.Y, math.Max(7, e.St.LOS), func(o *Ent) bool {
		if o != e && !o.Dead && o.Owner >= 0 && o.T == EUnit && o.In == 0 && canHit(e, o) {
			d := edgeDist(e, o)
			if g.Allied(e.Owner, o.Owner) {
				d -= 1000
			}
			if d < dist {
				dist, tgt = d, o
			}
		}
		return false
	})
	if tgt == nil {
		return
	}

	if edgeDist(e, tgt) <= math.Max(.6, e.St.Rng) {
		if g.Time >= s.KdauxNext {
			s.KdauxNext = g.Time + math.Max(.3, e.St.Reload)
			g.dealDamage(e.Owner, e.ID, e.St, tgt, 2)
			g.abFXAdd(afxBeam, e.X, e.Y, tgt.X, tgt.Y, 0, rayMind, .15)
		}
		return
	}
	dx, dy := tgt.X-e.X, tgt.Y-e.Y
	d := math.Hypot(dx, dy)
	step := math.Min(d, e.St.Spd*dt)
	nx, ny := e.X+dx/d*step, e.Y+dy/d*step
	old := g.Map.Hover
	g.Map.Hover = e.hoverMove()
	ok := g.Map.Passable(int(nx), int(ny), e.IsShip())
	g.Map.Hover = old
	if ok {
		e.X, e.Y, e.Dir, e.Moving = nx, ny, math.Atan2(dy, dx), true
	}
}
func zraV17Bunkers(g *Game) {
	for _, b := range g.Kuli {
		if b.Dead || b.T != EBuilding || !b.Built || b.BK != BDefVeh || !rayIsMine(g, b.Owner) {
			continue
		}
		st := *buildingStats(g.P[b.Owner], b.BK)
		st.Atk, st.Rng, st.Attacks = 0, 0, nil
		for _, id := range b.Inside {
			if t := g.E(id); t != nil && !t.Dead {
				st.Atk, st.Rng, st.Reload, st.Attacks = t.St.Atk, t.St.Rng+2, t.St.Reload, t.St.Attacks
				break
			}
		}
		b.St = &st
	}
}
func zraV17BuildingAA(a *Ent) (int, bool) {
	if a != nil && a.T == EBuilding && a.St != nil && a.BK == BDefAir && a.St.Attacks[clsInf] > 0 {
		return 1, true
	}
	return 0, false
}

func zraV17Morph(g *Game, e *Ent, key string, col RGB) bool {
	nu := GD.Units[g.abUnitID(e, key)]
	if nu == nil {
		return false
	}
	hp, sh := e.HP/math.Max(1, e.St.HP), e.Shield/math.Max(1, e.St.Shield)
	e.U = nu
	e.St = entStats(g.P[e.Owner], e)
	e.HP = math.Max(1, e.St.HP*hp)
	e.Shield = e.St.Shield * sh
	e.Path, e.Ord, e.Tgt = nil, OIdle, 0
	e.Moving = false
	g.abFXAdd(afxBeve, e.X, e.Y, e.X, e.Y, 1.6, col, .9)
	g.dirty = true
	return true
}

func zraV17BunkerTank(e *Ent) bool {
	if e == nil || e.Flies() || e.IsShip() || e.IsVillager() || !abMech(e) || abBig(e) {
		return false
	}
	switch zraV17Key(e) {
	case "cwv_vonumod", "sofi_td", "sofi_fortress", "sofi_robot", "poza_drone":
		return false
	}
	if r, ok := sfRoleOf(e.U); ok {
		switch r {
		case RTank, RAssault, RMobileAA:
			return true
		}
	}
	return false
}

func zraV17Vegisut(g *Game, e *Ent) {
	s := zraV17St(g, e)
	if s.DisguiseUID != 0 {
		return
	}
	var target *Ent
	score := math.Inf(1)
	g.near(e.X, e.Y, 5, func(o *Ent) bool {
		if o == e || o.Dead || o.T != EUnit || o.In != 0 || o.Owner < 0 || !g.P[e.Owner].Enemy(o.Owner) || abMech(o) || !g.VisibleTo(g.P[e.Owner], o) {
			return false
		}
		d := math.Hypot(o.X-e.X, o.Y-e.Y)
		switch zraV17Key(o) {
		case "subu_lineman", "irk_bavuvo", "kvg_kavilastrider":
			d -= 100
		}
		if d < score {
			score, target = d, o
		}
		return false
	})
	if target != nil {
		s.DisguiseUID, s.DisguiseOwner = target.U.ID, target.Owner
		s.DetectorReveals = true
		s.Tree = false
		e.Ab.Cloak, e.Ab.HideT = false, 0
	}
}
