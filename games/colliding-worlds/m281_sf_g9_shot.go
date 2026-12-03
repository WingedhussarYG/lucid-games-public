package main

import (
	"math"
	"os"
)

var g9Shot struct {
	x, y float64
	es   []*Ent
	ok   bool
}

func g9ShotSite(g *Game, p *Player, w, h int) (float64, float64) {
	tc := g.townCenter(p.ID)
	if tc == nil {
		return 0, 0
	}
	for r := 13.0; r < 40; r++ {
		for k := 0; k < 24; k++ {
			an := float64(k) / 24 * 2 * math.Pi
			cx, cy := int(tc.CX()+math.Cos(an)*r), int(tc.CY()+math.Sin(an)*r)
			free := true
			for dy := -h / 2; dy <= h/2 && free; dy++ {
				for dx := -w / 2; dx <= w/2 && free; dx++ {
					free = g.Map.Passable(cx+dx, cy+dy, false)
				}
			}
			if free {
				return float64(cx) + 0.5, float64(cy) + 0.5
			}
		}
	}
	return tc.CX() + 8, tc.CY() + 3
}

func (a *App) shotG9Frame() {
	sc := os.Getenv("SHOT_G9")
	if sc == "" || a.game == nil {
		return
	}
	g := a.game
	p := g.P[g.Human]
	spawn := func(pid int, fac, key string, x, y, dir float64) *Ent {
		f := sfByKey[fac]
		if f == nil || f.ID(key) == 0 {
			return nil
		}
		e := g.SpawnUnit(pid, f.ID(key), x, y)
		if e != nil {
			e.Dir = dir
			g9Shot.es = append(g9Shot.es, e)
		}
		return e
	}
	if shotFrames == 3 {
		g9Shot.es, g9Shot.ok = nil, true
		switch sc {
		case "collide":
			x, y := g9ShotSite(g, p, 16, 14)
			g9Shot.x, g9Shot.y = x, y
			type uk struct{ fac, key string }
			list := []uk{{"kabilavanguard", "kvg_armourback"}, {"kabilavanguard", "kvg_armourback"}, {"kabilavanguard", "kvg_armourback"}, {"empire", "etr_assault"}, {"empire", "etr_assault"},
				{"guard", "enf_warlord"}, {"columbia", "cfw_fadebe"}, {"leonard", "subu_vobi"}, {"leonard", "subu_tank"}, {"leonard", "subu_tank"}}
			for i, u := range list {
				spawn(p.ID, u.fac, u.key, x-3+float64(i%5)*0.5, y-1+float64(i/5)*0.5, 0.6)
			}
			for i := 0; i < 12; i++ {
				spawn(p.ID, "leonard", "subu_lineman", x-4+float64(i%4)*0.3, y+2+float64(i/4)*0.3, 0.6)
			}
			for _, e := range g9Shot.es {
				g.CmdMove(e, x, y)
			}
			for k := 0; k < 160; k++ {
				g.Update(0.05)
			}
			a.r.CenterOn(x, y-1.5)
			a.ui.hud.zoom = 0.75
		default:
			a.shotG9Abil(sc, spawn)
		}
		return
	}
	if g9Shot.ok && shotFrames == 30 {
		a.shotG9Late(sc)
	}
}

func g9ShotFoe(g *Game) int {
	p := g.P[g.Human]
	for _, q := range g.P {
		if q.ID != p.ID && p.Enemy(q.ID) {
			return q.ID
		}
	}
	return 1
}

func (a *App) shotG9Abil(sc string, spawn func(pid int, fac, key string, x, y, dir float64) *Ent) {
	g := a.game
	p := g.P[g.Human]
	foe := g9ShotFoe(g)
	x, y := g9ShotSite(g, p, 16, 10)
	g9Shot.x, g9Shot.y = x, y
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
	full := func(e *Ent) *Ent {
		if e != nil && len(abList(e)) > 0 {
			g.abSt(e).Energy = abEMax
			g.abSt(e).aiT = 1e9
		}
		return e
	}
	stand := func(es ...*Ent) {
		for _, e := range es {
			if e != nil {
				e.Stand, e.Ord = true, OIdle
			}
		}
	}
	p.Age = 3
	g.P[foe].Age = 3
	p.AI, g.P[foe].AI = nil, nil
	switch sc {
	case "ff":
		se := full(spawn(p.ID, "irkein", "irk_sentry", x-3.5, y, 0))
		for i := 0; i < 4; i++ {
			stand(spawn(p.ID, "irkein", "irk_bavuvo", x-1.6, y-1.5+float64(i), 0))
		}
		for i := 0; i < 10; i++ {
			stand(spawn(foe, "leonard", "subu_lineman", x+0.2+float64(i%2)*0.7+float64(i/8)*2.6, y-1.6+float64(i/2%4)*0.9, math.Pi))
		}
		sel(se)
		a.r.CenterOn(x+0.5, y+0.5)
		a.ui.hud.zoom = 1.3
	case "zuvere":
		se := full(spawn(p.ID, "irkein", "irk_sentry", x-2, y-1, 0))
		st := spawn(p.ID, "irkein", "irk_bapabi", x, y-1, 0.4)
		ht := full(spawn(p.ID, "irkein", "irk_sage_warden", x-2, y+1.5, 0))
		tk := spawn(foe, "leonard", "subu_tank", x+5, y+1.5, math.Pi)
		stand(st, tk)
		g.rebuildGrid()
		g.CmdAbility(se, "hallucination", st.X, st.Y, st)
		g.CmdAbility(ht, "hallucination", tk.X, tk.Y, tk)
		sel(se)
		a.r.CenterOn(x+1, y+0.5)
		a.ui.hud.zoom = 1.3
	case "burrow":
		p.Techs[g9BurrowTech] = true
		var rs []*Ent
		for i := 0; i < 3; i++ {
			rs = append(rs, full(spawn(p.ID, "kabilavanguard", "kvg_ribike", x-2+float64(i)*0.9, y-1.5, 0.3)))
		}
		lu := full(spawn(p.ID, "kabilavanguard", "kvg_luguri", x-1, y+1.2, 0))
		for i := 0; i < 4; i++ {
			stand(spawn(p.ID, "kabilavanguard", "kvg_kavilastrider", x-3.2+float64(i%2)*0.6, y+0.4+float64(i/2)*0.6, 0))
		}
		for i := 0; i < 5; i++ {
			stand(spawn(foe, "leonard", "subu_lineman", x+3.5+float64(i%2)*0.7, y+0.5+float64(i/2)*0.8, math.Pi))
		}
		g.rebuildGrid()
		for _, e := range append(rs, lu) {
			g.CmdAbility(e, "burrow", e.X, e.Y, nil)
		}
		for k := 0; k < 30; k++ {
			g.Update(0.05)
		}
		sel(rs...)
		a.r.CenterOn(x+1, y)
		a.ui.hud.zoom = 1.3
	case "mine":
		var ws []*Ent
		for i := 0; i < 3; i++ {
			ws = append(ws, spawn(p.ID, "leonard", "subu_roposem", x-2+float64(i)*1.6, y-1+float64(i%2), 0))
		}
		for _, e := range ws {
			g.CmdAbility(e, "burrow", e.X, e.Y, nil)
		}
		for k := 0; k < 25; k++ {
			g.Update(0.05)
		}
		for i := 0; i < 8; i++ {
			e := spawn(foe, "kabilavanguard", "kvg_kavilastrider", x+3.2+float64(i%4)*0.5, y-0.6+float64(i/4)*0.6, math.Pi)
			stand(e)
		}
		sel(ws...)
		a.r.CenterOn(x+0.5, y)
		a.ui.hud.zoom = 1.3
	case "shroud":
		inf := full(spawn(p.ID, "kabilavanguard", "kvg_rumemon", x-3, y, 0))
		for i := 0; i < 6; i++ {
			stand(spawn(p.ID, "kabilavanguard", "kvg_barbstrider", x-0.5+float64(i%3)*0.7, y-0.8+float64(i/3)*0.9, 0.5))
		}
		for i := 0; i < 4; i++ {
			e := spawn(foe, "leonard", "subu_dufope", x+3+float64(i%2)*0.9, y-1+float64(i/2)*1.1, math.Pi)
			if e != nil && len(g9Shot.es) > 6 {
				e.Ord, e.Tgt = OAttack, g9Shot.es[1+i].ID
			}
		}
		g.rebuildGrid()
		g.CmdAbility(inf, "microbial_shroud", x+0.2, y, nil)
		sel(inf)
		a.r.CenterOn(x+0.5, y-0.5)
		a.ui.hud.zoom = 1.2
	case "consume":
		vp := spawn(p.ID, "kabilavanguard", "kvg_viper", x-1, y-2, 0.5)
		if vp != nil {
			g.abSt(vp).Energy, g.abSt(vp).aiT = 30, 1e9
		}
		b := g.PlaceBuilding(p.ID, BMonastery, int(x)+1, int(y)-1, true)
		g.rebuildGrid()
		if vp != nil && b != nil {
			g.CmdAbility(vp, "consume", b.CX(), b.CY(), nil)
		}
		sel(vp)
		a.r.CenterOn(x+1, y-0.5)
		a.ui.hud.zoom = 1.2
	case "more":
		ve := full(spawn(p.ID, "leonard", "subu_vessel", x-3, y-1, 0))
		rv := full(spawn(p.ID, "leonard", "subu_kapide", x-3, y+1.5, 0))
		var zs []*Ent
		for i := 0; i < 6; i++ {
			e := spawn(foe, "kabilavanguard", "kvg_kavilastrider", x+3+float64(i%3)*0.6, y-1+float64(i/3)*0.7, math.Pi)
			stand(e)
			zs = append(zs, e)
		}
		hy := spawn(foe, "kabilavanguard", "kvg_barbstrider", x+5.5, y+2, math.Pi)
		stand(hy)
		_ = rv
		sel(ve)
		a.r.CenterOn(x+1, y)
		a.ui.hud.zoom = 1.2
	}
}

func (a *App) shotG9Late(sc string) {
	g := a.game
	if sc == "more" {
		g.rebuildGrid()
		var zs []*Ent
		for _, e := range g9Shot.es {
			if e.Owner != g.Human && !e.Dead {
				zs = append(zs, e)
			}
		}
		for _, e := range g9Shot.es {
			if e.Owner != g.Human || len(zs) < 2 {
				continue
			}
			if abFind(e, "irradiate") != nil {
				g.CmdAbility(e, "irradiate", zs[1].X, zs[1].Y, zs[1])
			}
			if abFind(e, "seeker_missile") != nil {
				g.CmdAbility(e, "seeker_missile", zs[len(zs)-1].X, zs[len(zs)-1].Y, zs[len(zs)-1])
			}
		}
		return
	}
	if sc != "ff" {
		return
	}
	for _, e := range g9Shot.es {
		if e.Owner == g.Human && e.U != nil && abFind(e, "force_field") != nil {
			g.abSt(e).Energy = abEMax
			g.rebuildGrid()
			g.CmdAbility(e, "force_field", g9Shot.x+1.5, g9Shot.y+0.4, nil)
		}
	}
}
