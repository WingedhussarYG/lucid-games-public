package main

import (
	"fmt"
	"math"
	"os"
)

var sofiShot struct {
	g      *Game
	staged bool
	cast   bool
	es     map[string]*Ent
	foe    []*Ent
	x, y   float64
}

func init() {
	sfTickHooks = append(sfTickHooks, sofiShotTick)
}

func sofiShotTick(g *Game, dt float64) {
	sc := os.Getenv("SOFI_SHOT")
	if sc == "" || g.Human < 0 || g.Human >= len(g.P) || g.P[g.Human].Civ == nil || g.P[g.Human].Civ.Key != "sf_cw_allies" {
		return
	}
	if sofiShot.g != g {
		sofiShot.g, sofiShot.staged, sofiShot.cast, sofiShot.es, sofiShot.foe = g, false, false, map[string]*Ent{}, nil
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
	lead := map[string]float64{"abil": 1.0, "super": 2.2}[sc]
	if !sofiShot.staged && g.Time >= shotWarm-lead-2 {
		sofiShot.staged = true
		cx, cy := tc.CX()+7, tc.CY()+4
		open := func(x0, y0 int) bool {
			for y := y0 - 4; y < y0+5; y++ {
				for x := x0 - 5; x < x0+9; x++ {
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
					x, y := int(tc.CX()+8)+dx, int(tc.CY()+2)+dy
					if max(abs(dx), abs(dy)) == r && open(x, y) {
						cx, cy = float64(x)+0.5, float64(y)+0.5
						break find
					}
				}
			}
		}
		sofiShot.x, sofiShot.y = cx, cy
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
			sofiShot.es[key] = e
			return e
		}
		os.Setenv("SHOT_AT", fmt.Sprintf("%.4f,%.4f", (cx+2)/float64(g.Map.W), (cy+1)/float64(g.Map.H)))
		tank, inf := roleUnit(RTank, RLightVeh), roleUnit(RTrooper)
		switch sc {
		case "abil":
			mine("sofi_dapina", -2, -1)
			mine("sofi_gesupo", 1, 3)
			mine("sofi_spy", 3, -3)
			mine("sofi_gi", -3, 2)
			mine("sofi_shimmer", -4, -3)
			mine("sofi_vufa", -1, 4.5)
			mine("sofi_sniper", -1, 5)
			sofiShot.foe = append(sofiShot.foe, put(foe, tank, 2.5, -1), put(foe, inf, 4, 1.5), put(foe, inf, 4.6, 2.2))
			x, y, _ := g.Map.FreeNear(int(cx)+4, int(cy)+3, false)
			sofiShot.es["house"] = g.PlaceBuilding(foe, BHouse, x, y, true)
			x, y, _ = g.Map.FreeNear(int(cx)+5, int(cy)-4, false)
			sofiShot.es["ref"] = g.PlaceBuilding(foe, BMining, x, y, true)
		case "super":
			x, y, _ := g.Map.FreeNear(int(tc.X)-8, int(tc.Y)+6, false)
			g.PlaceBuilding(p.ID, BSpecA, x, y, true)
			x, y, _ = g.Map.FreeNear(int(tc.X)-8, int(tc.Y)-8, false)
			g.PlaceBuilding(p.ID, BSpecB, x, y, true)
			x, y, _ = g.Map.FreeNear(int(tc.X)+6, int(tc.Y)-8, false)
			g.PlaceBuilding(p.ID, BTech, x, y, true)
			for i := 0; i < 9; i++ {
				uid := inf
				if i%3 == 0 {
					uid = tank
				}
				sofiShot.foe = append(sofiShot.foe, put(foe, uid, 4+float64(i%3)*1.0, -2+float64(i/3)*1.0))
			}
			for i := 0; i < 4; i++ {
				e := put(p.ID, f.ID(sofiTernS(i%2 == 0, "sofi_bruin", "sofi_beamtank")), -14+float64(i)*1.2, 6)
				if e != nil {
					e.Sel = true
				}
			}
			mine("sofi_gi", -3, 1)
			mine("sofi_sudaza", -3.5, 2)
		}
		for _, q := range g.P {
			q.Eco.Invincible = q.ID != p.ID && sc == "abil"
		}
		for _, e := range sofiShot.foe {
			if e != nil {
				e.Stand = true
			}
		}
	}
	if sofiShot.staged && !sofiShot.cast && g.Time >= shotWarm-lead {
		sofiShot.cast = true
		p.Age = 3
		for i := range p.Res {
			p.Res[i] = math.Max(p.Res[i], 5000)
		}
		for k := range p.SupT {
			p.SupT[k] = g.Time
		}
		es := sofiShot.es
		fo := func(i int) *Ent {
			if i < len(sofiShot.foe) {
				return sofiShot.foe[i]
			}
			return nil
		}
		switch sc {
		case "abil":
			if c := es["sofi_dapina"]; c != nil && fo(0) != nil {
				g.CmdAbility(c, "sofi_erase", 0, 0, fo(0))
			}
			if t, h := es["sofi_gesupo"], es["house"]; t != nil && h != nil {
				t.X, t.Y = h.CX()-1.6, h.CY()
				g.CmdAbility(t, "sofi_c4", h.CX(), h.CY(), nil)
			}
			if gi := es["sofi_gi"]; gi != nil {
				g.CmdAbility(gi, "sofi_deploy", 0, 0, nil)
			}
			if v, s := es["sofi_vufa"], es["sofi_sniper"]; v != nil && s != nil {
				g.CmdGarrison(s, v)
			}
		case "super":
			x, y := sofiShot.x+5, sofiShot.y-1
			g.FireSuper(p, "sofi_storm", x, y)
			g.FireSuper(p, "sofi_pukuzok", sofiShot.x-1, sofiShot.y-2)
			g.FireSuper(p, "sofi_fidalut", sofiShot.x-3, sofiShot.y+1.5)
		}
	}
}

func sofiTernS(c bool, a, b string) string {
	if c {
		return a
	}
	return b
}
