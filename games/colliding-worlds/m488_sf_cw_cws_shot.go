package main

import (
	"fmt"
	"math"
	"os"
)

var pozaShot struct {
	g      *Game
	staged bool
	cast   bool
	es     map[string]*Ent
	foe    []*Ent
	x, y   float64
}

func pozaShotTick(g *Game) {
	sc := os.Getenv("POZA_SHOT")
	if sc == "" || g.Human < 0 || g.Human >= len(g.P) {
		return
	}
	p := g.P[g.Human]
	f := sfOf(p.Civ)
	if f == nil || f.Key != "cw_soviets" {
		return
	}
	if pozaShot.g != g {
		pozaShot.g, pozaShot.staged, pozaShot.cast, pozaShot.es, pozaShot.foe = g, false, false, map[string]*Ent{}, nil
	}
	tc := g.townCenter(p.ID)
	if tc == nil {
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
	roleUnit := func(rs ...Role) int {
		if ff == nil {
			return 0
		}
		for _, r := range rs {
			for _, su := range ff.Units {
				if su.Role == r && su.U != nil && !su.Hero && !su.U.Fly {
					return su.ID
				}
			}
		}
		return 0
	}
	lead := map[string]float64{"abil": 1.0, "iron": 1.0, "nuke": 9.4}[sc]
	if !pozaShot.staged && g.Time >= shotWarm-lead-2 {
		pozaShot.staged = true
		cx, cy := tc.CX()+6, tc.CY()+5
		open := func(x0, y0 int) bool {
			for y := y0 - 4; y < y0+6; y++ {
				for x := x0 - 5; x < x0+8; x++ {
					if !g.Map.In(x, y) || g.Map.Occ[g.Map.I(x, y)] != 0 || !g.Map.Passable(x, y, false) {
						return false
					}
				}
			}
			return true
		}
	find:
		for r := 0; r < 16; r++ {
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					x, y := int(tc.CX()+8)+dx, int(tc.CY()+1)+dy
					if max(abs(dx), abs(dy)) == r && open(x, y) {
						cx, cy = float64(x)+0.5, float64(y)+0.5
						break find
					}
				}
			}
		}
		pozaShot.x, pozaShot.y = cx, cy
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
			pozaShot.es[key] = e
			return e
		}
		inf := roleUnit(RTrooper)
		tank := roleUnit(RTank, RLightVeh)
		os.Setenv("SHOT_AT", fmt.Sprintf("%.4f,%.4f", (cx+2)/float64(g.Map.W), (cy+1)/float64(g.Map.H)))
		switch sc {
		case "abil":
			x, y, _ := g.Map.FreeNear(int(cx)-4, int(cy)-3, false)
			pozaShot.es["coil"] = g.PlaceBuilding(p.ID, BDefVeh, x, y, true)
			mine("poza_liposo", -2, -1)
			mine("poza_drone", 1, -2)
			mine("poza_vampcorps", -1, 2)
			mine("poza_zulekan", 2, 3)
			mine("poza_dozasa", -3, 4)
			mine("poza_nido", -4, 0.5)
			pozaShot.foe = append(pozaShot.foe, put(foe, tank, 2.5, -2), put(foe, inf, 1.5, 2.5), put(foe, inf, 3, 3), put(foe, inf, 3.4, 2.4), put(foe, tank, 1, 0.5))
			x, y, _ = g.Map.FreeNear(int(cx)+6, int(cy)+2, false)
			pozaShot.es["house"] = g.PlaceBuilding(foe, BHouse, x, y, true)
		case "iron", "nuke":
			if sc == "iron" {
				for i := 0; i < 3; i++ {
					mine([]string{"poza_neroku", "poza_nido", "poza_kozoman"}[i], -1+float64(i)*1.6, 0)
				}
				for i := 0; i < 6; i++ {
					pozaShot.foe = append(pozaShot.foe, put(foe, inf, -0.5+float64(i%3)*1.2, 1.6+float64(i/3)*0.8))
				}
				for i := 0; i < 5; i++ {
					pozaShot.foe = append(pozaShot.foe, put(foe, ternI(i%2 == 0, tank, inf), 6+float64(i%3)*0.9, -1+float64(i/3)*1.0))
				}
			} else {
				for i := 0; i < 9; i++ {
					pozaShot.foe = append(pozaShot.foe, put(foe, ternI(i%3 == 0, tank, inf), 2+float64(i%3)*1.0, float64(i/3)*1.0))
				}
			}
			x, y, _ := g.Map.FreeNear(int(tc.X)-7, int(tc.Y)+6, false)
			g.PlaceBuilding(p.ID, BSpecA, x, y, true)
			x, y, _ = g.Map.FreeNear(int(tc.X)-7, int(tc.Y)-6, false)
			g.PlaceBuilding(p.ID, BSpecB, x, y, true)
		}
		for _, q := range g.P {
			q.Eco.Invincible = q.ID != p.ID && sc == "abil"
		}
		for _, e := range pozaShot.foe {
			if e != nil {
				e.Stand = true
			}
		}
	}
	if pozaShot.staged && !pozaShot.cast && g.Time >= shotWarm-lead {
		pozaShot.cast = true
		p.Age = 3
		for i := range p.Res {
			p.Res[i] = math.Max(p.Res[i], 3000)
		}
		g.updateSupers(0)
		for k := range p.SupT {
			p.SupT[k] = g.Time
		}
		es := pozaShot.es
		fo := func(i int) *Ent {
			if i < len(pozaShot.foe) {
				return pozaShot.foe[i]
			}
			return nil
		}
		g.rebuildGrid()
		switch sc {
		case "abil":
			if e := es["poza_liposo"]; e != nil {
				g.CmdAbility(e, "poza_buzifal", e.X, e.Y, nil)
			}
			if e := es["poza_drone"]; e != nil && fo(0) != nil {
				e.X, e.Y = fo(0).X-1, fo(0).Y
				g.CmdAbility(e, "poza_sinabul", 0, 0, fo(0))
			}
			if e := es["poza_vampcorps"]; e != nil && fo(1) != nil {
				g.CmdAbility(e, "poza_bezifo", 0, 0, fo(1))
			}
			if e := es["poza_zulekan"]; e != nil {
				g.CmdAbility(e, "poza_tudupag", e.X, e.Y, nil)
			}
			if e, b := es["poza_dozasa"], es["house"]; e != nil && b != nil {
				g.CmdAbility(e, "poza_rakemot", b.CX(), b.CY(), nil)
			}
			if e := es["poza_nido"]; e != nil && fo(4) != nil {
				g.CmdAbility(e, "poza_harpoon", 0, 0, fo(4))
			}
		case "iron":
			g.FireSuper(p, "poza_iron", pozaShot.x+0.6, pozaShot.y+0.6)
			g.FireSuper(p, "poza_vacuum", pozaShot.x+7, pozaShot.y)
		case "nuke":
			g.FireSuper(p, "poza_nuke", pozaShot.x+3, pozaShot.y+1)
		}
	}
}
