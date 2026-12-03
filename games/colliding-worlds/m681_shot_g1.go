package main

import (
	"math"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

var lastPortrait rect

func shotG1Mode() string { return os.Getenv("SHOT_MODE") }

func shotG1Place(g *Game, pid int, k BKind, ox, oy int) *Ent {
	s := bldSize(g.P[pid].Civ, k)
	for r := 4; r < 30; r++ {
		for _, d := range dirs8 {
			x, y := ox+d[0]*r, oy+d[1]*r
			if g.canPlaceFree(x, y, s) {
				b := g.PlaceBuilding(pid, k, x, y, true)
				g.rebuildGrid()
				return b
			}
		}
	}
	return nil
}

func shotG1Trooper(p *Player) int {
	if p.Civ.SF != nil {
		for _, su := range p.Civ.SF.Units {
			if su.Role == RTrooper && su.U != nil {
				return su.ID
			}
		}
	}
	return 4
}

func (a *App) shotG1() {
	mode := os.Getenv("SHOT_G1")
	if mode == "" {
		return
	}
	g := a.game
	h := &a.ui.hud
	p := g.P[g.Human]
	tc := g.townCenter(p.ID)
	if tc == nil {
		return
	}
	for _, e := range g.Kuli {
		e.Sel = false
	}
	switch mode {
	case "king":
		for _, e := range g.Kuli {
			if e.King && e.Owner == p.ID && !e.Dead {
				h.selectOnly(e)
				a.r.CenterOn(e.X+1, e.Y+1)
			}
		}
	case "garrison":
		c := shotG1Place(g, p.ID, BCastle, int(tc.X)+2, int(tc.Y)+2)
		if c == nil {
			return
		}
		id := shotG1Trooper(p)
		for i := 0; i < 5; i++ {
			u := g.SpawnUnit(p.ID, id, c.X-1, c.Y-1)
			if u != nil && g.canGarrison(u, c) {
				g.enter(u, c)
			}
		}
		h.selectOnly(c)
		a.r.CenterOn(c.CX()+1, c.CY()+1)
	case "relic":
		m := shotG1Place(g, p.ID, BMonastery, int(tc.X)+2, int(tc.Y)+2)
		if m == nil {
			return
		}
		m.Garrison = []int{-1, -1, -1}
		x, y, _ := g.Map.FreeNear(int(m.X)+m.fw()+1, int(m.Y)+m.fh()+1, false)
		u := g.SpawnUnit(p.ID, shotG1Trooper(p), float64(x)+0.5, float64(y)+0.5)
		if u == nil {
			return
		}
		u.HasRelic = true
		u.Dir = math.Pi * 0.75
		x, y, _ = g.Map.FreeNear(x+3, y, false)
		g.AddNature(NRelic, x, y, 0)
		h.selectOnly(u)
		a.r.CenterOn((m.CX()+u.X)/2+1, (m.CY()+u.Y)/2+1)
	case "portrait", "portrait0":

		var far *Ent
		bd := 0.0
		for _, e := range g.Kuli {
			if e.T == EUnit && e.Owner == p.ID && !e.Dead && e.In == 0 {
				if d := math.Hypot(e.X-tc.CX(), e.Y-tc.CY()); d > bd {
					far, bd = e, d
				}
			}
		}
		if far == nil {
			return
		}
		far.Ord, far.Path = OIdle, nil
		h.selectOnly(far)
		a.r.CenterOn(tc.CX()+3, tc.CY()+3)
	}
}

func (a *App) shotG1Frame() {
	if os.Getenv("SHOT_G1") == "portrait" && shotFrames == 20 && lastPortrait.W > 0 {
		u := &a.ui
		u.clk = click{lastPortrait.X + lastPortrait.W/2, lastPortrait.Y + lastPortrait.H/2, ebiten.MouseButtonLeft, true}
		shotInject = true
	}
}
