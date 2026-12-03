package main

import (
	"fmt"
	"math"
	"os"
)

const kabuDomeDur, kabuDomeR = 18.0, 4.5

type kabuDome struct {
	owner    int
	x, y, t1 float64
	key      *SupFX
}

var kabuDomes struct {
	g    *Game
	list []kabuDome
}

func init() {
	sfTickHooks = append(sfTickHooks, kabuTick)
	supSkyMesh["kabu_febukav"] = kabuSwarmSky
}

func kabuTick(g *Game, dt float64) {
	if kabuDomes.g != g {
		kabuDomes.g, kabuDomes.list = g, nil
	}
	for _, f := range g.Sup {
		if f.Kind != SupSky || f.Sky != "kabu_febukav" {
			continue
		}
		known := false
		for _, d := range kabuDomes.list {
			if d.key == f {
				known = true
			}
		}
		if !known {
			kabuDomes.list = append(kabuDomes.list, kabuDome{owner: f.Owner, x: f.X, y: f.Y, t1: f.T0 + kabuDomeDur, key: f})
		}
	}
	k := 0
	for _, d := range kabuDomes.list {
		if g.Time >= d.t1 {
			continue
		}
		kabuDomes.list[k] = d
		k++
		kabuDomeStep(g, &d)
	}
	kabuDomes.list = kabuDomes.list[:k]
	if os.Getenv("KABU_SHOT") != "" {
		kabuShotTick(g)
	}
}

func kabuDomeStep(g *Game, d *kabuDome) {
	if d.owner < 0 || d.owner >= len(g.P) {
		return
	}
	p := g.P[d.owner]
	g.near(d.x, d.y, kabuDomeR+2, func(o *Ent) bool {
		if o.Dead || o.Owner < 0 || o.In != 0 || o.T != EUnit && o.T != EBuilding {
			return false
		}
		dist := math.Hypot(o.CX()-d.x, o.CY()-d.y)
		switch {
		case g.Allied(d.owner, o.Owner) && dist <= kabuDomeR:
			s := g.abSt(o)
			s.TakenT, s.TakenMul = math.Max(s.TakenT, g.Time+0.3), 0.1
		case o.T == EUnit && p.Enemy(o.Owner) && !o.Flies() && dist > kabuDomeR-0.3 && dist < kabuDomeR+0.7 && o.StunT <= g.Time:

			if dist < 0.01 {
				return false
			}
			ux, uy := (o.X-d.x)/dist, (o.Y-d.y)/dist
			nx, ny := d.x+ux*(kabuDomeR+0.75), d.y+uy*(kabuDomeR+0.75)
			if g.Map.In(int(nx), int(ny)) && g.Map.Passable(int(nx), int(ny), o.IsShip()) {
				o.X, o.Y = nx, ny
				o.Path = nil
			}
		}
		return false
	})
}

func kabuSwarmSky() *Mesh {
	m := NewMesh()
	m.ZBuf = true
	for ring := 0; ring < 2; ring++ {
		n := 10 + ring*6
		R := 1.2 + float64(ring)*1.1
		for i := 0; i < n; i++ {
			a := float64(i)/float64(n)*2*math.Pi + float64(ring)*0.2
			c := v3(math.Cos(a)*R, math.Sin(a)*R, 0.2*math.Sin(float64(i)*1.3))
			f := Frame{c, v3(-math.Sin(a), math.Cos(a), 0), v3(math.Cos(a), math.Sin(a), 0).Mul(-1), v3(0, 0, 1)}.Roll(0.5)
			m.SetMat(MatPaint)
			kabuPlan(m, f, kabuHex(0.36, 0.32, 0.5), -0.03, 0.03, kabuSilver, kabuWhite)
			m.SetMat(MatFlat)
			m.GlowDot(kabuGlowC, c.Add(v3(0, 0, -0.05)), 0.08)
		}
	}
	m.SetMat(MatFlat)
	m.GlowDot(kabuGlowC, v3(0, 0, 0), 0.35)
	m.SetMat(MatPaint)
	return m
}

var kabuShot struct {
	g      *Game
	staged bool
	cast   bool
	es     map[string]*Ent
	foe    []*Ent
	x, y   float64
	again  float64
}

func kabuShotTick(g *Game) {
	sc := os.Getenv("KABU_SHOT")
	if g.Human < 0 || g.Human >= len(g.P) {
		return
	}
	p := g.P[g.Human]
	f := sfOf(p.Civ)
	if f == nil || f.Key != "cw_panasia" {
		return
	}
	if kabuShot.g != g {
		kabuShot.g, kabuShot.staged, kabuShot.cast, kabuShot.es, kabuShot.foe = g, false, false, map[string]*Ent{}, nil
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
	if gf := sfByKey["iloin"]; gf != nil {
		ff = gf
	}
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
	lead := map[string]float64{"abil": -1.0, "swarm": -1.5, "siriuscit": 1.6}[sc]
	if !kabuShot.staged && g.Time >= shotWarm-math.Max(lead, 0)-2 {
		kabuShot.staged = true
		cx, cy := tc.CX()+7, tc.CY()+1
		open := func(x0, y0 int) bool {
			for y := y0 - 4; y < y0+5; y++ {
				for x := x0 - 5; x < x0+7; x++ {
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
		kabuShot.x, kabuShot.y = cx, cy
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
			kabuShot.es[key] = e
			return e
		}
		inf := roleUnit(RTrooper)
		tank := roleUnit(RTank, RLightVeh)
		os.Setenv("SHOT_AT", fmt.Sprintf("%.4f,%.4f", (cx+1.5)/float64(g.Map.W), (cy+0.5)/float64(g.Map.H)))
		switch sc {
		case "abil":
			mine("kabu_mapugu", -1, -2.5)
			mine("kabu_pudi", -4, 1.5)
			mine("kabu_duvinok", -2, 4)
			mine("kabu_nekisu", 1.5, 5)
			mine("kabu_keteki", -4, -3)
			for i := 0; i < 5; i++ {
				kabuShot.foe = append(kabuShot.foe, put(foe, inf, 0.5+float64(i%3)*0.8, -2.8+float64(i/3)*0.8))
			}
			kabuShot.foe = append(kabuShot.foe, put(foe, tank, 3.5, 3.5), put(foe, tank, 1.5, 1.2), put(foe, inf, 2.5, 5), put(foe, inf, 3, 5.6))
		case "swarm":
			x, y, _ := g.Map.FreeNear(int(tc.X)-6, int(tc.Y)+6, false)
			g.PlaceBuilding(p.ID, BUniversity, x, y, true)
			mine("kabu_rulamu", -1.5, 0)
			mine("kabu_warrior", -2.5, 1)
			for i := 0; i < 8; i++ {
				uid := inf
				if i%3 == 0 {
					uid = tank
				}
				kabuShot.foe = append(kabuShot.foe, put(foe, uid, 1+float64(i%4)*0.9, -1+float64(i/4)*1.2))
			}
		case "siriuscit":
			x, y, _ := g.Map.FreeNear(int(tc.X)-7, int(tc.Y)+6, false)
			g.PlaceBuilding(p.ID, BSpecA, x, y, true)
			for i := 0; i < 10; i++ {
				uid := inf
				if i%3 == 0 {
					uid = tank
				}
				kabuShot.foe = append(kabuShot.foe, put(foe, uid, 2+float64(i%4)*0.9, -1+float64(i/4)*0.9))
			}
			x2, y2, _ := g.Map.FreeNear(int(cx)+4, int(cy)+3, false)
			g.PlaceBuilding(foe, BHouse, x2, y2, true)
		}
		for _, q := range g.P {
			q.Eco.Invincible = q.ID != p.ID && sc == "abil"
		}
		for _, e := range kabuShot.foe {
			if e != nil {
				e.Stand = true
			}
		}
	}

	if kabuShot.cast && sc == "abil" && g.Time >= kabuShot.again {
		kabuShot.again = g.Time + 0.4
		for _, k := range [][2]string{{"kabu_mapugu", "kabu_teloned"}, {"kabu_nekisu", "kabu_dasifad"}} {
			if e := kabuShot.es[k[0]]; e != nil && !e.Dead {
				g.abSt(e).Cool = nil
				g.CmdAbility(e, k[1], e.X, e.Y, nil)
			}
		}
		if a := kabuShot.es["kabu_duvinok"]; a != nil && len(kabuShot.foe) > 6 && kabuShot.foe[6] != nil {
			g.abSt(a).Cool = nil
			g.CmdAbility(a, "kabu_kanji", 0, 0, kabuShot.foe[6])
		}
	}
	if kabuShot.staged && !kabuShot.cast && g.Time >= shotWarm-lead {
		kabuShot.cast = true
		kabuShot.again = g.Time + 0.4
		p.Age = 3
		for i := range p.Res {
			p.Res[i] = math.Max(p.Res[i], 3000)
		}
		for k := range p.SupT {
			p.SupT[k] = g.Time
		}
		es := kabuShot.es
		fo := func(i int) *Ent {
			if i < len(kabuShot.foe) {
				return kabuShot.foe[i]
			}
			return nil
		}
		switch sc {
		case "abil":
			if y := es["kabu_mapugu"]; y != nil {
				g.CmdAbility(y, "kabu_teloned", y.X, y.Y, nil)
			}
			if o := es["kabu_pudi"]; o != nil && fo(5) != nil {
				g.CmdAbility(o, "kabu_bullrush", fo(5).X+1, fo(5).Y, nil)
			}
			if a := es["kabu_duvinok"]; a != nil && fo(6) != nil {
				g.CmdAbility(a, "kabu_kanji", 0, 0, fo(6))
			}
			if r := es["kabu_nekisu"]; r != nil {
				g.CmdAbility(r, "kabu_dasifad", r.X, r.Y, nil)
			}
			if t := es["kabu_keteki"]; t != nil {
				g.CmdAbility(t, "kabu_to_jet", t.X, t.Y, nil)
			}
		case "swarm":
			g.FireSuper(p, "kabu_febukav", kabuShot.x+1, kabuShot.y)
		case "siriuscit":
			g.FireSuper(p, "kabu_decimator", kabuShot.x+3.3, kabuShot.y+0.5)
		}
	}
}
