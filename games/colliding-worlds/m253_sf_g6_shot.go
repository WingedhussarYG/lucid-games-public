package main

import (
	"math"
	"os"
	"strconv"
)

var g6ShotGlow bool

func (a *App) shotG6() {
	sc := os.Getenv("SHOT_G6")
	if sc == "" {
		return
	}
	g := a.game
	p := g.P[g.Human]
	tc := g.townCenter(p.ID)
	if tc == nil || p.Civ.SF == nil {
		return
	}
	a.ui.showAllHP = true
	h := &a.ui.hud
	selOnly := func(es ...*Ent) {
		for _, e := range g.Kuli {
			e.Sel = false
		}
		h.sel = nil
		for _, e := range es {
			if e != nil {
				e.Sel = true
				h.sel = append(h.sel, e)
			}
		}
	}

	var kinds []*SFUnit
	for _, su := range p.Civ.SF.Units {
		if su.U != nil && su.U.Atk > 0 && !su.U.Fly && su.Role != RWorker && su.Role != RMedic && su.Role != RFisher &&
			su.Role != RTransport && su.Role != RTrader && su.Role != RLeader && !su.Hero && su.H < 3 && su.Age <= 2 {
			kinds = append(kinds, su)
		}
	}
	if len(kinds) == 0 {
		return
	}
	cx, cy := tc.X+float64(tc.fw())+3, tc.Y+1
	spawn := func(n int, gx, gy float64) []*Ent {
		var out []*Ent
		for i := 0; i < n; i++ {
			su := kinds[(i*3)%len(kinds)]
			x, y, _ := g.Map.FreeNear(int(cx+float64(i%4)*gx), int(cy+float64(i/4)*gy), false)
			e := g.SpawnUnit(p.ID, su.ID, float64(x)+0.5, float64(y)+0.5)
			e.Ord = OIdle
			out = append(out, e)
		}
		return out
	}
	switch sc {
	case "shield":
		g6ShotGlow = true
		us := spawn(8, 1.6, 1.8)
		for i, e := range us {
			switch i % 4 {
			case 0:
				e.HP = e.St.HP - 1
			case 1:
				e.Shield = e.St.Shield * 0.5
				e.HP = e.St.HP - 1
				e.shT = g.Time
			case 2:
				e.Shield = 0
				e.HP = e.St.HP * 0.7
			case 3:
				e.Shield = e.St.Shield * 0.2
				e.HP = e.St.HP - 1
				e.shT = g.Time
			}
			e.HitT = g.Time
		}
		selOnly(us[1])
		a.r.CenterOn(cx+2.5, cy+1.5)
	case "regen":
		us := spawn(6, 1.6, 1.8)
		x, y, _ := g.Map.FreeNear(int(cx+1), int(cy+5), false)
		b := g.PlaceBuilding(p.ID, BBarracks, x, y, true)
		for _, e := range append(us, b) {
			e.HP = e.St.HP * 0.3
		}
		if w, err := strconv.ParseFloat(os.Getenv("SHOT_G6WAIT"), 64); err == nil && w > 0 {
			for t := 0.0; t < w; t += 0.05 {
				g.Update(0.05)
			}
		}
		selOnly(us[0])
		a.r.CenterOn(cx+2.5, cy+2.5)
	case "gen", "power":
		a.shotG6Gen(sc, cx, cy, spawn, selOnly)
	}
	_ = math.Pi
}
