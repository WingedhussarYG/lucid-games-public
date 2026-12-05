package main

import "math"

func v20BDACGet(e *Ent, key string) float64 { return ith17State(e, "_bdac20_"+key) }
func v20BDACSet(g *Game, e *Ent, key string, value float64) {
	ith17St(g, e).Cool["_bdac20_"+key] = value
}

func v20BDACNearbyBuilding(g *Game, e *Ent, kind BKind, distance float64) bool {
	for _, b := range g.Kuli {
		if !b.Dead && b.Owner == e.Owner && b.T == EBuilding && b.Built && b.BK == kind && (distance <= 0 || edgeDist(e, b) <= distance) {
			return true
		}
	}
	return false
}

func v20BDACTarget(g *Game, x, y float64, t *Ent) *Ent {
	if t != nil {
		return t
	}
	var best *Ent
	distance := 1.25
	for _, o := range g.Kuli {
		if o.Dead || o.T != EUnit || o.In != 0 {
			continue
		}
		if d := math.Hypot(o.X-x, o.Y-y); d < distance {
			best, distance = o, d
		}
	}
	if best != nil {
		return best
	}
	return v17OtherBuilding(g, x, y)
}

func v20BDACCast(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	p := g.P[e.Owner]
	switch a.Key {
	case "bdac20_dig_in":
		if !g.Map.Passable(int(x), int(y), false) || !p.CanAfford(Cost{W: 50}) {
			return false
		}
		for _, o := range g.Kuli {
			if !o.Dead && v17OtherKey(o) == "iloin_foxhole" && math.Hypot(o.X-x, o.Y-y) < 1.5 {
				return false
			}
		}
		b := g.SpawnUnit(e.Owner, sfByKey["iloin"].ID("iloin_foxhole"), x, y)
		if b == nil {
			return false
		}
		p.Pay(Cost{W: 50})
		g.CmdGarrison(e, b)
		g.garrisonStep(e, 0)
		return true
	case "bdac20_mines":
		if !v20BDACNearbyBuilding(g, e, BUniversity, 0) {
			return false
		}
		spots := [][2]float64{}
		for _, offset := range [][2]float64{{-.5, 0}, {.5, 0}, {0, .6}} {
			px, py := x+offset[0], y+offset[1]
			if g.Map.Passable(int(px), int(py), false) {
				spots = append(spots, [2]float64{px, py})
			}
		}
		if len(spots) != 3 || !p.Pay(Cost{G: 75}) {
			return false
		}
		for _, pos := range spots {
			m := g.SpawnUnit(e.Owner, sfByKey["iloin"].ID("iloin_minefield"), pos[0], pos[1])
			v20BDACSet(g, m, "mine_arm", g.Time+2)
			m.Expire = g.Time + 180
		}
		return true
	case "bdac20_transport":
		if e.Flies() || e.In != 0 || len(e.Inside) > 0 || !v20BDACNearbyBuilding(g, e, BAirbase, 0) || !p.CanAfford(Cost{G: 50}) {
			return false
		}
		fac, key := "iloin", "iloin_ox_transport"
		if e.U.FacKey == "ibrebel" {
			fac, key = "ibrebel", "ibrebel_netikel_transport"
		}
		ship := g.SpawnUnit(e.Owner, sfByKey[fac].ID(key), e.X, e.Y)
		if ship == nil {
			return false
		}
		if !g.canGarrison(e, ship) {
			g.removeQuiet(ship)
			return false
		}
		p.Pay(Cost{G: 50})
		g.enter(e, ship)
		ship.Sel = e.Owner == g.Human
		return true
	case "bdac20_bombs", "bdac20_missiles":
		mode := 0.0
		if a.Key == "bdac20_missiles" {
			mode = 1
		}
		if v20BDACGet(e, "loadout") == mode || !v20BDACNearbyBuilding(g, e, BAirbase, 5) {
			return false
		}
		v20BDACSet(g, e, "loadout", mode)
		g.v20BDACStats(e)
		e.Ord, e.Tgt, e.Path = OIdle, 0, nil
		return true
	case "bdac20_bizegeg":
		b := v17OtherBuilding(g, x, y)
		if b == nil || (b.Owner >= 0 && !g.VisibleTo(p, b)) || edgeDist(e, b) > a.Range+.5 || !v20BDACTrapStructure(g, b) || v20BDACGet(b, "trap_end") > g.Time || !p.Pay(Cost{G: 30}) {
			return false
		}
		v20BDACSet(g, b, "trap_owner", float64(e.Owner+1))
		v20BDACSet(g, b, "trap_src", float64(e.ID))
		v20BDACSet(g, b, "trap_arm", g.Time+2)
		v20BDACSet(g, b, "trap_end", g.Time+180)
		return true
	case "bdac20_reflect":
		t = v20BDACTarget(g, x, y, t)
		if t == nil || t.Owner < 0 || !p.Enemy(t.Owner) || !g.VisibleTo(p, t) || t.Flies() || v20BDACGet(e, "charge_end") > g.Time {
			return false
		}
		for _, v := range g.Kuli {
			if v.Dead || v.In != 0 || v.Owner < 0 || !g.Allied(e.Owner, v.Owner) || v17OtherKey(v) != "ibrebel_venom" || v.StunT > g.Time || edgeDist(e, v) > 9 || edgeDist(v, t) > 10 {
				continue
			}
			g.abHurt(e.Owner, e.ID, t, 60)
			g.abFXAdd(afxBeam, e.X, e.Y, v.X, v.Y, .3, abcRed, .7)
			g.abFXAdd(afxBeam, v.X, v.Y, t.CX(), t.CY(), .3, abcRed, .7)
			e.Cool = math.Max(e.Cool, e.St.Reload)
			return true
		}
		return false
	case "bdac20_supercharge":
		b := v17OtherBuilding(g, x, y)
		if b == nil || b.Owner != e.Owner || b.BK != BDefVeh || sfOf(p.Civ) == nil || sfOf(p.Civ).Key != "ibrebel" || edgeDist(e, b) > 7 {
			return false
		}
		v20BDACSet(g, e, "charge_target", float64(b.ID))
		v20BDACSet(g, e, "charge_end", g.Time+15)
		e.Ord, e.Tgt, e.Path = OIdle, 0, nil
		return true
	case "bdac20_signature":
		v20BDACSet(g, e, "signature_end", g.Time+30)
		return true
	case "bdac20_attach":
		if t == nil || t.Owner != e.Owner || t.Flies() || t.U == nil || t.U.FacKey != "kabilareap" || abFind(t, "bdac20_detach") == nil || len(t.Inside) > 0 || v20BDACGet(t, "buzzer") != 0 {
			return false
		}
		v20BDACSet(g, t, "buzzer", float64(e.ID))
		v20BDACSet(g, e, "buzzer_host", float64(t.ID))
		g.enter(e, t)
		return true
	case "bdac20_detach":
		b := g.E(int(v20BDACGet(e, "buzzer")))
		if b == nil {
			return false
		}
		return v20BDACDetach(g, e, b)
	case "kabilareap_mc", "bdac20_structure_mc", "cultist_mc", "bdac20_area_mc":
		return v20BDACControl(g, e, a, x, y, t)
	case "bdac20_segment_shard", "bdac20_segment_disc", "bdac20_segment_tibama", "bdac20_segment_toxin":
		if v20BDACSegments(e) >= 8 || !p.Pay(Cost{G: 40}) {
			return false
		}
		v20BDACSet(g, e, a.Key, v20BDACGet(e, a.Key)+1)
		g.v20BDACStats(e)
		e.HP = math.Min(e.St.HP, e.HP+25)
		g.abFXAdd(afxPulse, e.X, e.Y, e.X, e.Y, 1, abcLigi, .6)
		return true
	case "bdac20_agitation":
		t = v20BDACTarget(g, x, y, t)
		if t == nil || t.Owner < 0 || !p.Enemy(t.Owner) || !g.VisibleTo(p, t) || !v20BDACPesoselStorage(g, t) {
			return false
		}
		dmg := 180.0
		if t.T == EBuilding {
			dmg = 350
		}
		g.abHurt(e.Owner, e.ID, t, dmg)
		g.abFXAdd(afxBeve, t.CX(), t.CY(), t.CX(), t.CY(), 1.8, abcLigi, .9)
		return true
	case "bdac20_hex_teleport":
		hasMind := false
		for _, id := range e.Inside {
			if o := g.E(id); o != nil && o.In == e.ID && (v17OtherKey(o) == "khv_bodigek" || v17OtherKey(o) == "khv_zomili") {
				hasMind = true
			}
		}
		if !hasMind || !g.Map.Passable(int(x), int(y), false) || math.Hypot(e.X-x, e.Y-y) > a.Range+.5 {
			return false
		}
		g.abFXAdd(afxBeve, e.X, e.Y, e.X, e.Y, 1.5, abcLigi, .7)
		e.X, e.Y, e.Ord, e.Tgt, e.Path, e.Moving = x, y, OIdle, 0, nil, false
		for _, id := range e.Inside {
			if o := g.E(id); o != nil {
				o.X, o.Y = x, y
			}
		}
		g.abFXAdd(afxBeve, x, y, x, y, 1.5, abcLigi, .7)
		g.dirty = true
		return true
	}
	return false
}

func v20BDACPesoselStorage(g *Game, e *Ent) bool {
	if e.T == EBuilding {
		f := sfOf(g.P[e.Owner].Civ)
		return e.BK == BMining && f != nil && (f.Key == "iloin" || f.Key == "ibrebel" || f.Key == "kabilareap")
	}
	if e.U == nil {
		return false
	}
	role, ok := sfRoleOf(e.U)
	return ok && role == RHarvester && (e.U.FacKey == "iloin" || e.U.FacKey == "ibrebel" || e.U.FacKey == "kabilareap")
}

func v20BDACSegments(e *Ent) float64 {
	n := 0.0
	for _, key := range v20BDACSegmentKeys {
		n += v20BDACGet(e, key)
	}
	return n
}

func (g *Game) v20BDACStats(e *Ent) {
	if e == nil || e.U == nil || e.St == nil || e.Owner < 0 {
		return
	}
	switch v17OtherKey(e) {
	case "iloin_nazegap":
		base := *entStats(g.P[e.Owner], e)
		if v20BDACGet(e, "loadout") == 1 {
			base.Blast = 0
			base.Reload *= .55
		}
		e.St = &base
	case "khv_mechazafo":
		base := *entStats(g.P[e.Owner], e)
		n := v20BDACSegments(e)
		base.HP += 25 * n
		base.Atk, base.Rng, base.MinR, base.Blast = 5+8*n, 6, 0, 0
		e.St = &base
	}
}

func v20BDACCanHit(e, t *Ent) bool {
	if e == nil {
		return false
	}
	if v20BDACGet(e, "charge_target") != 0 {
		return false
	}
	switch v17OtherKey(e) {
	case "iloin_nazegap":
		return t == nil || t.Flies() == (v20BDACGet(e, "loadout") == 1)
	case "khv_mechazafo":
		return t == nil || !t.Flies() || v20BDACGet(e, "bdac20_segment_disc") > 0
	}
	return true
}

func (g *Game) v20BDACFire(e, t *Ent) bool {
	if e == nil || t == nil {
		return false
	}
	if v17OtherKey(e) == "iloin_sniper" {
		v20BDACSet(g, e, "revealed", g.Time+2)
		g.abSt(e).HideT = 0
	}
	if !v20BDACCanHit(e, t) {
		return true
	}
	k := v17OtherKey(e)
	if k != "khv_mechazafo" && k != "iloin_nazegap" {
		return false
	}
	dmg := 0.0
	if k == "iloin_nazegap" {
		dmg = e.St.Atk
		if t.T == EBuilding {
			dmg *= 1.65
		}
	} else if t.Flies() {
		dmg = 12 * v20BDACGet(e, "bdac20_segment_disc")
	} else {
		shard, tibama, toxin := 8.0, 8.0, 6.0
		if t.T == EBuilding {
			toxin = 18
			tibama = 12
		} else if abMech(t) {
			tibama = 16
		} else {
			shard = 16
		}
		dmg = 5 + shard*v20BDACGet(e, "bdac20_segment_shard") + tibama*v20BDACGet(e, "bdac20_segment_tibama") + toxin*v20BDACGet(e, "bdac20_segment_toxin")
	}

	shot := *e.St
	shot.Atk, shot.Blast, shot.Attacks = dmg, 0, map[int]float64{clsPierce: dmg}
	g.dealDamage(e.Owner, e.ID, &shot, t, 1)
	g.abFXAdd(afxBeam, e.X, e.Y, t.CX(), t.CY(), .2, abcLigi, .3)
	return true
}

func v20BDACDetach(g *Game, host, b *Ent) bool {
	if b.In != host.ID {
		v20BDACSet(g, host, "buzzer", 0)
		return false
	}
	if g.eject(host, b.ID) == 0 {
		return false
	}
	v20BDACSet(g, host, "buzzer", 0)
	v20BDACSet(g, b, "buzzer_host", 0)
	return true
}

func (g *Game) v20BDACRadarMarks(viewer *Player) []miniMark {
	var marks []miniMark
	for _, e := range g.Kuli {
		if e.Dead || e.In != 0 || e.Owner < 0 || !viewer.Enemy(e.Owner) || v20BDACGet(e, "signature_end") <= g.Time || e.StunT > g.Time || !g.VisibleTo(viewer, e) {
			continue
		}
		for i := 0; i < 5; i++ {
			a := float64(i) * math.Pi * 2 / 5
			x, y := e.X+math.Cos(a)*3, e.Y+math.Sin(a)*3
			if g.Map.In(int(x), int(y)) {
				marks = append(marks, miniMark{x, y, 0, miniColor(g.P[e.Owner].Color)})
			}
		}
	}
	return marks
}
