package main

import (
	"fmt"
	"math"
	"os"
)

var rayShot struct {
	g      *Game
	staged bool
	cast   bool
	es     map[string]*Ent
	foe    []*Ent
	x, y   float64
}

func rayShotTick(g *Game) {
	sc := os.Getenv("RAY_SHOT")
	if sc == "" || g.Human < 0 || g.Human >= len(g.P) || !rayIsMine(g, g.Human) {
		return
	}
	if rayShot.g != g {
		rayShot.g, rayShot.staged, rayShot.cast, rayShot.es, rayShot.foe = g, false, false, map[string]*Ent{}, nil
	}
	p := g.P[g.Human]
	f := sfOf(p.Civ)
	tc := g.townCenter(p.ID)
	if tc == nil || f == nil {
		return
	}
	foe := -1
	for _, q := range g.P {
		if q.ID != p.ID && p.Enemy(q.ID) {
			foe = q.ID
			break
		}
	}
	if foe < 0 {
		return
	}
	ff := sfOf(g.P[foe].Civ)
	roleUnit := func(r Role) int {
		if ff == nil {
			return 0
		}
		for _, su := range ff.Units {
			if su.Role == r && su.U != nil && !su.Hero {
				return su.ID
			}
		}
		return 0
	}
	lead := map[string]float64{"mc": 1.2, "memu": 5.2, "mut": 3.4, "abil": 0.5}[sc]
	if !rayShot.staged && g.Time >= shotWarm-lead-2 {
		rayShot.staged = true
		cx, cy := tc.CX()+6, tc.CY()+5
		open := func(x0, y0 int) bool {
			for y := y0 - 3; y < y0+5; y++ {
				for x := x0 - 4; x < x0+7; x++ {
					if !g.Map.In(x, y) || g.Map.Occ[g.Map.I(x, y)] != 0 || !g.Map.Passable(x, y, false) {
						return false
					}
				}
			}
			return true
		}
	find:
		for r := 0; r < 14; r++ {
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					x, y := int(tc.CX()+7)+dx, int(tc.CY()+1)+dy
					if max(abs(dx), abs(dy)) == r && open(x, y) {
						cx, cy = float64(x)+0.5, float64(y)+0.5
						break find
					}
				}
			}
		}
		rayShot.x, rayShot.y = cx, cy
		put := func(pid, uid int, dx, dy float64) *Ent {
			x, y, ok := g.Map.FreeNear(int(cx+dx), int(cy+dy), false)
			if !ok || uid == 0 {
				return nil
			}
			e := g.SpawnUnit(pid, uid, float64(x)+0.5, float64(y)+0.5)
			if e != nil && len(abList(e)) > 0 {
				g.abSt(e).Energy = 180
				g.abSt(e).aiT = 1e9
			}
			return e
		}
		mine := func(key string, dx, dy float64) *Ent {
			e := put(p.ID, f.ID(key), dx, dy)
			rayShot.es[key] = e
			return e
		}
		inf := roleUnit(RTrooper)
		tank, th := 0, 99.0
		if ff != nil {
			for _, su := range ff.Units {
				if (su.Role == RTank || su.Role == RLightVeh || su.Role == RScout) && su.U != nil && !su.Hero && su.U.SFH < th && !su.U.Fly {
					tank, th = su.ID, su.U.SFH
				}
			}
		}

		os.Setenv("SHOT_AT", fmt.Sprintf("%.4f,%.4f", (cx+2)/float64(g.Map.W), (cy+1)/float64(g.Map.H)))
		switch sc {
		case "mc":
			mine("cwv_replica", -2, 0)
			mine("cwv_bodigek", -3, 3)
			mine("cwv_kdaux", 1, 5)
			for i := 0; i < 2; i++ {
				rayShot.foe = append(rayShot.foe, put(foe, tank, 3+float64(i)*1.6, -1))
			}
			for i := 0; i < 5; i++ {
				rayShot.foe = append(rayShot.foe, put(foe, inf, 2+float64(i%3)*0.8, 2.5+float64(i/3)*0.8))
			}
			x, y, _ := g.Map.FreeNear(int(cx)+6, int(cy)+3, false)
			g.PlaceBuilding(p.ID, BDefInf, x, y, true)
			for i := 0; i < 2; i++ {
				put(foe, inf, 8+float64(i)*0.6, 3)
			}
		case "memu", "mut":
			if sc == "memu" {
				x, y, _ := g.Map.FreeNear(int(tc.X)-10, int(tc.Y)-10, false)
				g.PlaceBuilding(p.ID, BWonder, x, y, true)
			} else {
				x, y, _ := g.Map.FreeNear(int(tc.X)-6, int(tc.Y)+7, false)
				g.PlaceBuilding(p.ID, BSpecB, x, y, true)
			}
			for i := 0; i < 10; i++ {
				uid := inf
				if sc == "memu" && i%3 == 0 {
					uid = tank
				}
				rayShot.foe = append(rayShot.foe, put(foe, uid, 3+float64(i%4)*0.9, 1+float64(i/4)*0.9))
			}
			mine("cwv_initiate", -2, 0)
			mine("cwv_tusuta", -3, 2)
			g.Update(0.05)
		case "abil":
			mine("cwv_vonumod", -3, -1)
			mine("cwv_virus", -2, 2.5)
			rayShot.foe = append(rayShot.foe, put(foe, tank, 4, -1), put(foe, inf, 3, 3), put(foe, inf, 3.6, 3.4))
			x, y, _ := g.Map.FreeNear(int(cx)+6, int(cy)-2, false)
			b := g.PlaceBuilding(foe, BHouse, x, y, true)
			rayShot.es["house"] = b
			d := put(p.ID, f.ID("cwv_disc"), 6, -2)
			if d != nil && b != nil {
				d.X, d.Y = b.CX(), b.CY()
			}
			rayShot.es["cwv_disc"] = d
		}
		for _, q := range g.P {
			q.Eco.Invincible = q.ID != p.ID && sc != "memu" && sc != "mut"
		}
		for _, e := range rayShot.foe {
			if e != nil {
				e.Stand = true
			}
		}
	}
	if rayShot.staged && !rayShot.cast && g.Time >= shotWarm-lead {
		rayShot.cast = true
		p.Age = 3
		for i := range p.Res {
			p.Res[i] = math.Max(p.Res[i], 2000)
		}
		for k := range p.SupT {
			p.SupT[k] = g.Time
		}
		es := rayShot.es
		fo := func(i int) *Ent {
			if i < len(rayShot.foe) {
				return rayShot.foe[i]
			}
			return nil
		}
		switch sc {
		case "mc":
			if c := es["cwv_replica"]; c != nil && fo(0) != nil {
				g.CmdAbility(c, "cwv_mc", 0, 0, fo(0))
			}
			if m := es["cwv_bodigek"]; m != nil {
				for i := 2; i < 5; i++ {
					if fo(i) != nil {
						g.abSt(m).Cool = nil
						g.CmdAbility(m, "cwv_mm_control", 0, 0, fo(i))
					}
				}
			}
			if d := es["cwv_kdaux"]; d != nil {
				g.CmdAbility(d, "cwv_kdaux_gas", 0, 0, nil)
			}
		case "memu":
			g.FireSuper(p, "cwv_overseer", rayShot.x+4, rayShot.y+2)
		case "mut":
			g.FireSuper(p, "cwv_patote", rayShot.x+4.2, rayShot.y+2)
		case "abil":
			if m := es["cwv_vonumod"]; m != nil && fo(0) != nil {
				g.CmdAbility(m, "cwv_gufobo", 0, 0, fo(0))
			}
			if v := es["cwv_virus"]; v != nil && fo(1) != nil {
				g.CmdAbility(v, "cwv_toxin", 0, 0, fo(1))
			}
			if d, b := es["cwv_disc"], es["house"]; d != nil && b != nil {
				g.CmdAbility(d, "cwv_drain_power", b.CX(), b.CY(), nil)
			}
		}
	}
}
