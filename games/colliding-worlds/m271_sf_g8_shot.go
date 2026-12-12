package main

import (
	"math"
	"os"
)

var g8Shot struct {
	lev, tgt, tgt2 *Ent
}

func (a *App) shotG8() {
	sc := os.Getenv("SHOT_G8")
	if sc == "" {
		return
	}
	g := a.game
	p := g.P[g.Human]
	tc := g.townCenter(p.ID)
	if tc == nil || p.Civ.SF == nil {
		return
	}
	h := &a.ui.hud
	sel := func(es ...*Ent) {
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
	ring := func(r0, r1 float64, ok func(x, y int) bool) (int, int, bool) {
		for r := r0; r <= r1; r += 0.5 {
			for k := 0; k < 48; k++ {
				an := float64(k)/48*2*math.Pi + 0.3
				x, y := int(tc.CX()+math.Cos(an)*r), int(tc.CY()+math.Sin(an)*r)
				if ok(x, y) {
					return x, y, true
				}
			}
		}
		return 0, 0, false
	}
	switch sc {
	case "colony":
		x, y, ok := ring(15, 26, func(x, y int) bool {
			return g.CanPlace(p, BHouse, x, y) && !g.onBiomat(x, y, 2) && g.canPlaceFree(x-2, y-2, 6)
		})
		if !ok {
			return
		}
		b := g.PlaceBuilding(p.ID, BHouse, x, y, true)
		for i := 0; i < 6; i++ {
			g.Update(0.3)
		}
		if c := g.sfx.biomat; c != nil {
			if s := c.srcs[b.ID]; s != nil {
				s.r = s.max
				c.rebuild(g)
			}
		}
		sel(b)
		a.r.CenterOn((b.CX()*2+tc.CX())/3, (b.CY()*2+tc.CY())/3)
		h.zoom = 0.7
	case "colonybtn":
		for _, e := range g.Kuli {
			if e.Owner == p.ID && !e.Dead && e.IsVillager() {
				sel(e)
				break
			}
		}
		h.page = 1
		if os.Getenv("SHOT_MENU") == "2" {
			h.page = 2
		}
		a.r.CenterOn(tc.CX(), tc.CY()+1)
	case "spear", "zafomef":
		f := sfByKey["irkein"]
		lev := g.SpawnUnit(p.ID, f.ID("irk_lance_of_dawn"), tc.CX()+9, tc.CY()+7)
		if lev == nil {
			return
		}
		lev.Dir, lev.Stand = 0.4, true
		g.abSt(lev).Energy = 200
		if sc == "spear" {
			sel(lev)
			h.zoom = 0.6
			a.r.CenterOn(lev.X+1, lev.Y-3)
		}
	case "pen":
		x, y, ok := ring(6, 14, func(x, y int) bool { return g.CanPlace(p, BNursery, x, y) && g.canPlaceFree(x-1, y-1, 5) })
		if !ok {
			return
		}
		b := g.PlaceBuilding(p.ID, BNursery, x, y, true)
		id := p.Civ.SF.Herd
		if id == 0 {
			id = sfHerdUnit()
		}
		for i := 0; i < g8PenCap; i++ {
			if e := g.SpawnUnit(p.ID, id, b.CX()+2, b.CY()+2); e != nil && g.canGarrison(e, b) {
				g.enter(e, b)
			}
		}
		sel(b)
		a.r.CenterOn(b.CX(), b.CY()+1)
	case "relicwin":
		k := g8RelicStoreK(p)
		var b *Ent
		if k == BTownCenter {
			b = tc
		} else if x, y, ok := ring(6, 14, func(x, y int) bool { return g.CanPlace(p, k, x, y) && g.canPlaceFree(x-1, y-1, 5) }); ok {
			b = g.PlaceBuilding(p.ID, k, x, y, true)
		}
		if b == nil {
			return
		}
		for _, e := range g.Kuli {
			if e.T == ENature && e.NK == NRelic && !e.Dead {
				g.removeQuiet(e)
			}
		}
		b.Garrison = b.Garrison[:0]
		for i := 0; i < g.relics; i++ {
			b.Garrison = append(b.Garrison, -1)
		}
		g.Update(0.05)
		p.RelicT = 57 * yearSec
		sel(b)
		a.r.CenterOn(b.CX(), b.CY()+1)
	case "lash":
		z, te := sfByKey["kabilavanguard"], sfByKey["leonard"]
		foe := 1
		for _, q := range g.P {
			if q.ID != p.ID && p.Enemy(q.ID) {
				foe = q.ID
				break
			}
		}
		x, y := tc.CX()+8, tc.CY()+8
		lev := g.SpawnUnit(p.ID, z.ID("kvg_leviathan"), x, y)
		if lev == nil {
			return
		}
		lev.Dir = 0
		lev.Stand = true
		rng := lev.St.Rng
		bc := g.SpawnUnit(foe, te.ID("subu_bc"), x+rng-0.5, y-1.5)
		for i := 0; i < 4; i++ {
			if m := g.SpawnUnit(foe, te.ID("subu_lineman"), x+rng-1+float64(i%2)*0.6, y+1.5+float64(i/2)*0.6); m != nil {
				m.Stand = true
				g8Shot.tgt2 = m
			}
		}
		if bc != nil {
			bc.Dir, bc.Stand = math.Pi, true
		}
		g8Shot.lev, g8Shot.tgt = lev, bc
		sel(lev)
		h.zoom = 0.55
		a.r.CenterOn(x+rng*0.6, y-4)
	case "herdcap":
		// a map animal captured by a worker (it must stay an animal) next to
		// the faction's own grazing herd unit.
		var w *Ent
		for _, e := range g.Kuli {
			if !e.Dead && e.T == EUnit && e.Owner == p.ID && e.IsVillager() {
				w = e
				break
			}
		}
		if w == nil {
			return
		}
		before := len(g.Kuli)
		for k := 0; k < 3; k++ {
			g.AddNature(NSheep, int(w.X)+1+k, int(w.Y)+1, 100)
		}
		g.updateHerds()
		var caught []*Ent
		for _, e := range g.Kuli[before:] {
			if e.IsHerd() && e.Owner == p.ID && !e.Dead {
				caught = append(caught, e)
			}
		}
		if id := p.Civ.SF.Herd; id != 0 {
			g.SpawnUnit(p.ID, id, w.X-1.5, w.Y+1)
		}
		if len(caught) > 0 {
			sel(caught[0])
		}
		if su := p.Civ.SF.byKey[os.Getenv("SHOT_UNITS")]; su != nil {
			sel(g.SpawnUnit(p.ID, su.ID, w.X+2, w.Y-1))
		}
		h.zoom = 1.6
		a.r.CenterOn(w.X+1, w.Y+1)
	case "navy":
		m := g.Map
		best, bd := Pt{}, math.Inf(1)
		for yy := 6; yy < m.H-6; yy++ {
			for xx := 6; xx < m.W-6; xx++ {
				deep := true
				for dy := -4; dy <= 4 && deep; dy += 2 {
					for dx := -6; dx <= 6 && deep; dx += 2 {
						deep = m.At(xx+dx, yy+dy) == TWater
					}
				}
				if deep {
					if d := math.Hypot(float64(xx)-tc.CX(), float64(yy)-tc.CY()); d < bd {
						best, bd = Pt{xx, yy}, d
					}
				}
			}
		}
		if math.IsInf(bd, 1) {
			return
		}
		i := 0
		for _, su := range p.Civ.SF.Units {
			if su.U == nil || su.U.Cat != "ship" {
				continue
			}
			e := g.SpawnUnit(p.ID, su.ID, float64(best.X)-5+float64(i%4)*3.2, float64(best.Y)-3+float64(i/4)*3)
			if e != nil {
				e.Dir = 0.6
				e.Stand = true
			}
			i++
		}
		a.r.CenterOn(float64(best.X), float64(best.Y))
		h.zoom = 0.7
	}
}

func (a *App) shotG8Frame() {
	if os.Getenv("SHOT_G8") != "lash" || a.game == nil || g8Shot.lev == nil {
		return
	}
	if shotFrames == 38 && g8Shot.tgt != nil && !g8Shot.lev.Dead && !g8Shot.tgt.Dead {
		a.game.g8LashFire(g8Shot.lev, g8Shot.tgt)
	}
	if shotFrames == 39 && g8Shot.tgt2 != nil && !g8Shot.lev.Dead && !g8Shot.tgt2.Dead {
		a.game.g8LashFire(g8Shot.lev, g8Shot.tgt2)
	}
}
