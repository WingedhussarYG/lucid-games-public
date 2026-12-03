package main

import (
	"math"
	"os"
)

var g7Shot struct {
	x, y   float64
	casts  []*Ent
	enemy  []*Ent
	prepOK bool
}

func (a *App) shotG7Frame() {
	sc := os.Getenv("SHOT_G7")
	if sc == "" || a.game == nil {
		return
	}
	g := a.game
	p := g.P[g.Human]
	h := &a.ui.hud
	sel := func(es ...*Ent) {
		for _, e := range g.Kuli {
			e.Sel = false
		}
		h.sel = nil
		for _, e := range es {
			if e != nil && !e.Dead {
				e.Sel = true
				h.sel = append(h.sel, e)
			}
		}
	}
	spawn := func(pid int, fac, key string, x, y, dir float64) *Ent {
		f := sfByKey[fac]
		if f == nil || f.ID(key) == 0 {
			return nil
		}
		e := g.SpawnUnit(pid, f.ID(key), x, y)
		if e != nil {
			e.Dir = dir
			if len(abList(e)) > 0 {
				g.abSt(e).Energy = 180
				g.abSt(e).aiT = 1e9
			}
		}
		return e
	}
	foe := 1
	for _, q := range g.P {
		if q.ID != p.ID && p.Enemy(q.ID) {
			foe = q.ID
			break
		}
	}
	if shotFrames == 3 {
		tc := g.townCenter(p.ID)
		if tc == nil {
			return
		}

		x, y := tc.CX()+9, tc.CY()+3
		for r := 6.0; r < 30; r += 1 {
			ok := false
			for k := 0; k < 16 && !ok; k++ {
				an := float64(k) / 16 * 2 * math.Pi
				cx, cy := int(tc.CX()+math.Cos(an)*r), int(tc.CY()+math.Sin(an)*r)
				free := true
				for dy := -3; dy <= 3 && free; dy++ {
					for dx := -4; dx <= 9 && free; dx++ {
						free = g.Map.Passable(cx+dx, cy+dy, false)
					}
				}
				if free {
					x, y, ok = float64(cx)+0.5, float64(cy)+0.5, true
				}
			}
			if ok {
				break
			}
		}
		g7Shot.x, g7Shot.y = x, y
		g7Shot.casts, g7Shot.enemy = nil, nil
		add := func(es ...*Ent) {
			for _, e := range es {
				if e != nil {
					g7Shot.casts = append(g7Shot.casts, e)
				}
			}
		}
		foes := func(fac, key string, n int, ox float64) {
			for i := 0; i < n; i++ {
				e := spawn(foe, fac, key, x+ox+float64(i%3)*0.7, y-0.7+float64(i/3)*0.7, math.Pi)
				if e != nil {
					e.Ord = OIdle
					g7Shot.enemy = append(g7Shot.enemy, e)
				}
			}
		}
		switch sc {
		case "storm", "aim":
			add(spawn(p.ID, "irkein", "irk_sage_warden", x-1, y-0.6, 0), spawn(p.ID, "irkein", "irk_sage_warden", x-1, y+0.6, 0))
			spawn(p.ID, "irkein", "irk_bavuvo", x+1, y, 0)
			foes("leonard", "subu_lineman", 9, 5)
		case "mc":
			add(spawn(p.ID, "irkein", "irk_shade_luminar", x-1, y, 0))
			foes("leonard", "subu_lineman", 6, 5)
			if e := spawn(foe, "leonard", "subu_tank", x+4, y+2.6, math.Pi); e != nil {
				g7Shot.enemy = append(g7Shot.enemy, e)
			}
		case "force":
			add(spawn(p.ID, "empire", "etr_master", x-1, y-0.5, 0), spawn(p.ID, "empire", "etr_knight", x+1.5, y+1.5, 0))
			foes("rebels", "elb_trooper", 6, 4.5)
		case "cloak":
			add(spawn(p.ID, "leonard", "subu_ghost", x, y-0.8, 0.3), spawn(p.ID, "irkein", "irk_shade_warden", x+1.5, y+0.8, 0.3))
			spawn(p.ID, "leonard", "subu_lineman", x-1.5, y, 0.3)
		}
		for _, e := range g7Shot.enemy {
			e.Stand = true
		}
		sel(g7Shot.casts...)
		a.r.CenterOn(x+2.5, y+1.2)
		g7Shot.prepOK = true
		return
	}
	if !g7Shot.prepOK || len(g7Shot.casts) == 0 {
		return
	}
	cs, x, y := g7Shot.casts, g7Shot.x, g7Shot.y
	center := func() (float64, float64) {
		sx, sy, n := 0.0, 0.0, 0.0
		for _, e := range g7Shot.enemy {
			if !e.Dead && e.T == EUnit && e.Owner != p.ID {
				sx, sy, n = sx+e.X, sy+e.Y, n+1
			}
		}
		if n == 0 {
			return x + 5.7, y
		}
		return sx / n, sy / n
	}
	g.rebuildGrid()
	cast := func(e *Ent, key string, x, y float64, t *Ent) {
		g.abSt(e).Energy, g.abSt(e).Cool = abEMax, nil
		ok := g.CmdAbility(e, key, x, y, t)
		if os.Getenv("G7DEBUG") != "" {
			_, why, _ := g.AbilityState(e, abFind(e, key))
			println("g7shot", shotFrames, key, ok, why, e.X, e.Y, x, y, int(g.abSt(e).Energy))
			if t != nil {
				println("  target", t.Dead, t.In, t.Owner, p.Enemy(t.Owner), g.VisibleTo(p, t), abBig(t), g.abValidTarget(e, abFind(e, key), t), t.X, t.Y)
			}
		}
	}
	switch sc {
	case "storm":
		if shotFrames == 37 {
			cx, cy := center()
			cast(cs[0], "psi_storm", cx, cy, nil)
		}
	case "aim":
		if shotFrames == 6 {
			cx, cy := center()
			h.cmdMode, h.abKey = 5, "psi_storm"
			shotMouse = &[2]float64{cx, cy}
		}
	case "mc":
		if shotFrames == 36 {
			cx, cy := center()
			cast(cs[0], "maelstrom", cx, cy-0.3, nil)
		}
		if shotFrames == 38 {
			for _, e := range g7Shot.enemy {
				if r, ok := sfRoleOf(e.U); ok && r == RArtillery || e.U.Cat == "vehicle" {
					cast(cs[0], "mind_control", 0, 0, e)
				}
			}
		}
	case "force":
		if shotFrames == 39 {
			if len(g7Shot.enemy) > 1 {
				cast(cs[0], "force_lightning", 0, 0, g7Shot.enemy[0])
				if len(cs) > 1 {
					cast(cs[1], "force_choke", 0, 0, g7Shot.enemy[len(g7Shot.enemy)-1])
				}
			}
		}
	case "cloak":
		if shotFrames == 6 {
			cast(cs[0], "personal_cloak", 0, 0, nil)
		}
	}
}
