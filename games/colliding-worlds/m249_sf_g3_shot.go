package main

import (
	"math"
	"os"
)

var shotMouse *[2]float64

func (a *App) shotG3() {
	sc := os.Getenv("SHOT_G3")
	if sc == "" {
		return
	}
	g := a.game
	p := g.P[g.Human]
	tc := g.townCenter(p.ID)
	if tc == nil {
		return
	}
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
	worker := func() *Ent {
		for _, e := range g.Kuli {
			if e.Owner == p.ID && !e.Dead && e.IsVillager() {
				return e
			}
		}
		return nil
	}

	ring := func(r0, r1 float64, ok func(x, y int) bool) (int, int, bool) {
		for r := r0; r <= r1; r += 0.5 {
			for k := 0; k < 48; k++ {
				an := float64(k) / 48 * 2 * math.Pi
				x, y := int(tc.CX()+math.Cos(an)*r), int(tc.CY()+math.Sin(an)*r)
				if ok(x, y) {
					return x, y, true
				}
			}
		}
		return 0, 0, false
	}
	placeAt := func(k BKind, x, y int) {
		s := float64(bldSize(p.Civ, k))
		h.placing = k
		shotMouse = &[2]float64{float64(x) + s/2, float64(y) + s/2}
		a.r.CenterOn(float64(x)+s/2, float64(y)+s/2-2)
	}
	switch sc {
	case "biomat":
		a.r.CenterOn(tc.CX(), tc.CY()+1)
		selOnly()
	case "place", "pefegoz":
		selOnly(worker())
		k := BBarracks
		x, y, ok := ring(4, 30, func(x, y int) bool {
			if sc == "place" {
				return g.CanPlace(p, k, x, y)
			}
			s := bldSize(p.Civ, k)
			return !g.CanPlace(p, k, x, y) && g.canPlaceFree(x, y, s) && g.sfPlaceWhy(p, k, x, y) != ""
		})
		if ok {
			placeAt(k, x, y)
		}
	case "sagepe":
		selOnly(worker())
		k := BBarracks
		var x, y int
		ok, bd := false, -1.0
		for _, e := range g.Kuli {
			if e.T != EBuilding || e.BK != BHouse || e.Owner != p.ID || !e.Built {
				continue
			}
			for r := 2.0; r < 6; r += 0.5 {
				for i := 0; i < 24; i++ {
					an := float64(i) / 24 * 2 * math.Pi
					tx, ty := int(e.CX()+math.Cos(an)*r)-1, int(e.CY()+math.Sin(an)*r)-1
					if d := math.Hypot(float64(tx)-tc.CX(), float64(ty)-tc.CY()); d > bd && g.CanPlace(p, k, tx, ty) {
						x, y, ok, bd = tx, ty, true, d
					}
				}
			}
		}
		if ok {
			placeAt(k, x, y)
		}
	case "hover":
		selOnly()
		m := g.Map
		best, bd := Pt{}, math.Inf(1)
		for y := 3; y < m.H-3; y++ {
			for x := 3; x < m.W-3; x++ {
				if m.At(x, y) != TWater || m.At(x+3, y) != TWater || m.At(x-3, y) != TWater {
					continue
				}
				if d := math.Hypot(float64(x)-tc.CX(), float64(y)-tc.CY()); d < bd {
					best, bd = Pt{x, y}, d
				}
			}
		}
		if math.IsInf(bd, 1) {
			return
		}
		for i := 0; i < 4; i++ {
			c := g.SpawnUnit(p.ID, p.Civ.SF.Trader, float64(best.X)-2.5+float64(i)*1.6, float64(best.Y)+0.5+float64(i%2)*1.2)
			g.CmdMove(c, float64(best.X)+30, float64(best.Y)+float64(i)*2)
		}
		for i := 0; i < 10; i++ {
			g.Update(0.05)
		}
		a.r.CenterOn(float64(best.X)+1, float64(best.Y)+1)
	}
}
