package main

import (
	"math"
	"strings"
)

func v20RypSand(g *Game, x, y float64) bool {
	return g.Map != nil && g.Map.At(int(x), int(y)) == TSand
}

func v20RypWormTick(g *Game, e *Ent) {
	s := ith17St(g, e)
	if ith17Key(e) == "cap_begomak" {
		due := s.Cool["_v20_sorula"]
		if due == 0 || g.Time < due {
			return
		}
		s.Cool["_v20_sorula"] = 0
		if !v20RypSand(g, e.X, e.Y) || math.Hypot(e.X-s.Cool["_v20_sorula_x"], e.Y-s.Cool["_v20_sorula_y"]) > .75 {
			return
		}
		uid := g.abUnitID(e, v20RypWorm)
		if uid == 0 {
			return
		}
		s.Cool["_v20_rider_uid"], s.Cool["_v20_rider_hp"] = float64(e.U.ID), e.HP
		s.Cool["_v20_ride_end"] = g.Time + 25
		s.Cool["_v20_sand_x"], s.Cool["_v20_sand_y"] = e.X, e.Y
		e.U = GD.Units[uid]
		e.St = entStats(g.P[e.Owner], e)
		e.HP, e.Shield = e.St.HP, 0
		e.Ord, e.Path, e.Moving = OIdle, nil, false
		s.Cloak, s.HideT = false, 0
		g.dirty = true
		return
	}
	if g.Time >= s.Cool["_v20_ride_end"] && s.Cool["_v20_rider_uid"] > 0 {
		v20RypDismount(g, e, false)
		return
	}
	if !v20RypSand(g, e.X, e.Y) {

		e.X, e.Y = s.Cool["_v20_sand_x"], s.Cool["_v20_sand_y"]
		e.Path, e.Moving = nil, false
	} else {
		s.Cool["_v20_sand_x"], s.Cool["_v20_sand_y"] = e.X, e.Y
	}
}

func v20RypDismount(g *Game, e *Ent, drivenAway bool) bool {
	s := ith17St(g, e)
	uid := int(s.Cool["_v20_rider_uid"])
	if ith17Key(e) != v20RypWorm || uid == 0 || GD.Units[uid] == nil {
		return false
	}
	e.U = GD.Units[uid]
	e.St = entStats(g.P[e.Owner], e)
	hp := s.Cool["_v20_rider_hp"]
	if drivenAway {
		hp *= .5
	}
	e.HP, e.Shield = math.Max(1, math.Min(e.St.HP, hp)), 0
	e.Ord, e.Path, e.Moving = OIdle, nil, false
	s.Cool["_v20_rider_uid"], s.Cool["_v20_ride_end"] = 0, 0
	g.dirty = true
	return true
}

func v20RypMove(g *Game, e *Ent, dt float64) (handled, done bool) {
	if ith17Key(e) != v20RypWorm {
		return false, false
	}
	e.Moving = false
	if !v20RypSand(g, e.GoalX, e.GoalY) || !v20RypSand(g, e.X, e.Y) {
		e.Path = nil
		return true, true
	}
	s := ith17St(g, e)
	repath := s.Cool["_v20_path_x"] != e.GoalX || s.Cool["_v20_path_y"] != e.GoalY || e.Path == nil
	if !repath {
		for _, p := range e.Path[e.PathI:] {
			if g.Map.At(p.X, p.Y) != TSand || g.Map.Occ[g.Map.I(p.X, p.Y)] != 0 {
				repath = true
				break
			}
		}
	}
	if repath {
		e.Path = v20RypSandPath(g.Map, int(e.X), int(e.Y), int(e.GoalX), int(e.GoalY))
		e.PathI = 0
		s.Cool["_v20_path_x"], s.Cool["_v20_path_y"] = e.GoalX, e.GoalY
		if len(e.Path) == 0 {
			return true, true
		}
	}
	if e.PathI >= len(e.Path) {
		return true, true
	}
	p := e.Path[e.PathI]
	x, y := float64(p.X)+.5, float64(p.Y)+.5
	if e.PathI == len(e.Path)-1 {
		x, y = e.GoalX, e.GoalY
	}
	dx, dy := x-e.X, y-e.Y
	d := math.Hypot(dx, dy)
	step := g.unitSpeed(e) * dt
	if d <= step {
		e.X, e.Y = x, y
		e.PathI++
	} else {
		e.X += dx / d * step
		e.Y += dy / d * step
	}
	e.Dir, e.Moving = math.Atan2(dy, dx), true
	s.Cool["_v20_sand_x"], s.Cool["_v20_sand_y"] = e.X, e.Y
	return true, e.PathI >= len(e.Path)
}

func v20RypSandPath(m *Map, sx, sy, tx, ty int) []Pt {
	if !m.In(sx, sy) || !m.In(tx, ty) || m.At(tx, ty) != TSand {
		return nil
	}
	start, goal := m.I(sx, sy), m.I(tx, ty)
	parent := make([]int, len(m.T))
	for i := range parent {
		parent[i] = -1
	}
	parent[start] = start
	queue := []int{start}
	for head := 0; head < len(queue) && parent[goal] < 0; head++ {
		i := queue[head]
		for _, d := range []Pt{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			x, y := i%m.W+d.X, i/m.W+d.Y
			if !m.In(x, y) || m.At(x, y) != TSand {
				continue
			}
			j := m.I(x, y)
			if parent[j] >= 0 || m.Occ[j] != 0 || m.ff != nil && m.ff[j] != 0 {
				continue
			}
			parent[j] = i
			queue = append(queue, j)
		}
	}
	if parent[goal] < 0 {
		return nil
	}
	path := []Pt{}
	for i := goal; ; i = parent[i] {
		path = append(path, Pt{i % m.W, i / m.W})
		if i == start {
			break
		}
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

func v20RypHarvesterTick(g *Game, e *Ent, dt float64) {
	key := ith17Key(e)
	if key != "cap_harvester" && key != "vel_harvester" && key != "evx_harvester" {
		return
	}
	s := ith17St(g, e)
	if due := s.Cool["_v20_worm_due"]; due > 0 {
		if g.Time < due {
			return
		}
		s.Cool["_v20_worm_due"] = 0
		x, y := s.Cool["_v20_worm_x"], s.Cool["_v20_worm_y"]
		g.abFXAdd(afxBeve, x, y, x, y, 2, hexc(0xc5a76b), 1)
		for _, o := range g.Kuli {
			if v20RypGround(o) && o.T == EUnit && ith17Key(o) != v20RypWorm && v20RypSand(g, o.X, o.Y) && math.Hypot(o.X-x, o.Y-y) < 1.6 {
				damage := o.HP + o.Shield + 1000
				if abBig(o) {
					damage = o.St.HP * .3
				}
				g.abHurt(e.Owner, e.ID, o, damage)
			}
		}
		return
	}
	if e.Ord != OGather || !v20RypSand(g, e.X, e.Y) {
		s.Cool["_v20_vibration"] = math.Max(0, s.Cool["_v20_vibration"]-dt)
		return
	}
	s.Cool["_v20_vibration"] += dt
	if s.Cool["_v20_vibration"] < 35 {
		return
	}
	s.Cool["_v20_vibration"] = 0
	s.Cool["_v20_worm_due"], s.Cool["_v20_worm_x"], s.Cool["_v20_worm_y"] = g.Time+5, e.X, e.Y
	g.ab.fields = append(g.ab.fields, &abField{Owner: e.Owner, Caster: e.ID, Key: v20RypWarning, X: e.X, Y: e.Y, Rad: 1.6, Spd: 1, T0: g.Time, T1: g.Time + 5.1, Col: hexc(0xd4a763)})
	if e.Owner == g.Human {
		g.msg("사막 거충 접근! 수확기를 모래 진동 지점에서 이동시키세요.", hexc(0xffc060))
	}
	var best *Ent
	distance := 10.0
	for _, c := range g.Kuli {
		if c.Dead || c.Owner != e.Owner || c.In != 0 || !strings.Contains(ith17Key(c), "netikel") || c.StunT > g.Time || len(c.Inside) >= g.garrisonCap(c) || ith17State(c, "_v20_rescue_target") > 0 || c.Ord != OIdle {
			continue
		}
		if d := math.Hypot(c.X-e.X, c.Y-e.Y); d < distance {
			best, distance = c, d
		}
	}
	if best != nil {
		ith17St(g, best).Cool["_v20_rescue_target"] = float64(e.ID)
		g.CmdMove(best, e.X, e.Y)
	}
}

func v20RypNetikelTick(g *Game, e *Ent) {
	if !strings.Contains(ith17Key(e), "netikel") {
		return
	}
	s := ith17St(g, e)
	if id := int(s.Cool["_v20_rescue_target"]); id > 0 {
		t := g.E(id)
		if t == nil || t.In != 0 || t.Owner != e.Owner {
			s.Cool["_v20_rescue_target"] = 0
			return
		}
		if math.Hypot(e.X-t.X, e.Y-t.Y) <= 3 && g.canGarrison(t, e) {
			g.enter(t, e)
			e.Ord, e.Path, e.Moving = OIdle, nil, false
			s.Cool["_v20_rescue_target"] = 0
			s.Cool["_v20_rescue_unload"] = g.Time + 8
			s.Cool["_v20_rescued_id"] = float64(t.ID)

			return
		}
		if e.Ord == OIdle {
			g.CmdMove(e, t.X, t.Y)
		}
	}
	if due := s.Cool["_v20_rescue_unload"]; due > 0 && g.Time >= due {
		id := int(s.Cool["_v20_rescued_id"])
		if t := g.E(id); t == nil || t.In != e.ID || g.eject(e, id) > 0 {
			s.Cool["_v20_rescue_unload"], s.Cool["_v20_rescued_id"] = 0, 0
			if t != nil {
				ith17St(g, t).Cool["_v20_worm_due"] = 0
			}
		}
	}
}
