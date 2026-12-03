package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type sbMemo struct {
	groups     [10][]int
	camX, camY float64
	ok         bool
}

func (h *HUD) switchFaction(d int) {
	g := h.g
	n := len(g.P)
	if n < 2 {
		return
	}
	if h.sbMemo == nil {
		h.sbMemo = make([]sbMemo, n)
	}
	cur := g.Human
	h.sbMemo[cur] = sbMemo{groups: h.groups, camX: h.r.CamX, camY: h.r.CamY, ok: true}
	next := cur
	for i := 0; i < n; i++ {
		next = ((next+d)%n + n) % n
		if !g.P[next].Defeated {
			break
		}
	}
	if next == cur {
		return
	}
	h.clearSel()
	h.placing = -1
	h.page = 0
	h.cmdMode = 0
	g.Human = next
	if m := h.sbMemo[next]; m.ok {
		h.groups = m.groups
		h.r.CamX, h.r.CamY = m.camX, m.camY
	} else {
		h.groups = [10][]int{}
		if tc := g.townCenter(next); tc != nil {
			h.r.CenterOn(tc.CX(), tc.CY())
		} else {
			for _, e := range g.Kuli {
				if e.Owner == next && !e.Dead {
					h.r.CenterOn(e.CX(), e.CY())
					break
				}
			}
		}
	}
	g.updateVisibility()
	p := g.P[next]
	g.msg("조종 진영: "+p.Name, p.Color.Mix(hexc(0xffffff), 0.4))
	go prewarmVoices(p.Civ.Key)
}

var shotFreeze bool

func (a *App) shotSFBattle() {
	g := a.game
	p := g.P[g.Human]
	tc := g.townCenter(p.ID)
	if tc == nil || len(g.P) < 2 || p.Civ.SF == nil || g.P[1].Civ.SF == nil {
		return
	}
	cx, cy := tc.X+8, tc.Y+2
	if os.Getenv("SHOT_SPIRE") != "" {
		best := math.Inf(1)
		for _, t := range sfSpires(g.Map) {
			if t.fp < 2 {
				continue
			}
			c := float64(t.fp) / 2
			if d := math.Hypot(float64(t.x)+c-tc.X, float64(t.y)+c-tc.Y); d < best {
				best = d
				cx, cy = float64(t.x)-1.5, float64(t.y)-2.5
			}
		}
	}
	pick := func(f *SFFaction) []*SFUnit {
		var out []*SFUnit
		for _, su := range f.Units {
			if su.U != nil && su.U.Atk > 0 && su.Role != RWorker && su.Role != RMedic && su.Role != RFisher && su.Role != RTransport && su.Role != RTrader && su.H < 3.5 {
				out = append(out, su)
			}
		}
		return out
	}
	mine, theirs := pick(p.Civ.SF), pick(g.P[1].Civ.SF)
	if ks := os.Getenv("SHOT_UNITS"); ks != "" {
		mine = mine[:0]
		for _, k := range strings.Split(ks, ",") {
			for _, su := range p.Civ.SF.Units {
				if su.Key == strings.TrimSpace(k) {
					mine = append(mine, su)
				}
			}
		}
	}
	var us, them []*Ent
	gx, gy, ey := 0.7, 0.9, 4.0
	if v, err := strconv.ParseFloat(os.Getenv("SHOT_GAP"), 64); err == nil && v > 0 {
		gx, gy, ey = v, v, 2*v+2
	}
	for i := 0; i < 10 && len(mine) > 0; i++ {
		su := mine[(i*7)%len(mine)]
		us = append(us, g.SpawnUnit(p.ID, su.ID, cx+float64(i%5)*gx, cy+float64(i/5)*gy))
	}
	for i := 0; i < 10 && len(theirs) > 0; i++ {
		su := theirs[(i*5)%len(theirs)]
		them = append(them, g.SpawnUnit(1, su.ID, cx+float64(i%5)*gx+1, cy+ey+float64(i/5)*gy))
	}
	cheatGap, nCheat := 0.0, 0
	if v, err := strconv.ParseFloat(os.Getenv("SHOT_CHEAT_GAP"), 64); err == nil {
		cheatGap = v
	}
	codes := strings.Split(os.Getenv("SHOT_CHEAT"), ",")
	for _, code := range codes {
		if code = strings.TrimSpace(code); code == "" {
			continue
		}
		if _, ok := g.Cheat(p.ID, code); ok {
			e := g.Kuli[len(g.Kuli)-1]
			k := float64(nCheat) - float64(len(codes)-1)/2
			e.X, e.Y = cx-1.5-k*cheatGap*0.7, cy-1+k*cheatGap*0.7
			nCheat++
			us = append(us, e)
		}
	}
	for i, u := range us {
		if len(them) > 0 {
			g.CmdAttack(u, them[i%len(them)])
		}
	}
	for i, u := range them {
		if len(us) > 0 {
			g.CmdAttack(u, us[i%len(us)])
		}
	}
	steps := 60
	if v, err := strconv.Atoi(os.Getenv("SHOT_STEPS")); err == nil && v > 0 {
		steps = v
	}
	for k := 0; k < steps; k++ {
		g.Update(0.05)
	}
	if n, err := strconv.Atoi(os.Getenv("SHOT_CHEAT_FIRE")); err == nil && len(them) > 0 {
		for i, e := range us[len(us)-nCheat:] {
			for j := range them {
				if t := them[(i+j)%len(them)]; !e.Dead && !t.Dead {
					n0 := len(g.Proj)
					g.fire(e, t)
					fmt.Println("SHOT_CHEAT_FIRE", e.U.Name, len(g.Proj)-n0)
					break
				}
			}
		}
		for k := 0; k < n; k++ {
			g.Update(0.05)
		}
		g.Paused, shotFreeze = true, true
	}
	a.r.CenterOn(cx+1.5, cy+2)
	if z, err := strconv.ParseFloat(os.Getenv("SHOT_ZOOM"), 64); err == nil {
		a.ui.hud.zoom = z
		a.r.CenterOn(cx+1.2, cy+0.8)
		if gx > 0.7 {
			a.r.CenterOn(cx+2*gx, cy+ey/2)
		}
	}

	if key := os.Getenv("SHOT_SUPER"); key != "" {
		for i := range sfSupers(p) {
			s := &sfSupers(p)[i]
			if s.Key != key {
				continue
			}
			b := g.supBld(p, s)
			if b == nil {
				b = g.PlaceBuilding(p.ID, s.Bld, int(cx)-6, int(cy)-5, true)
			}
			p.Age = max(p.Age, s.Age)
			g.Update(0.05)
			if p.SupT == nil {
				p.SupT = map[string]float64{}
			}
			p.SupT[key] = g.Time
			tx, ty := cx+3, cy+4
			if len(them) > 0 {
				tx, ty = them[0].X, them[0].Y
			}
			g.FireSuper(p, key, tx, ty)
			for k := 0; k < int((s.Delay+math.Min(3, s.Dur*0.4))*20); k++ {
				g.Update(0.05)
			}
			if b != nil {
				for _, e := range g.Kuli {
					e.Sel = false
				}
				b.Sel = true
				a.ui.hud.sel = []*Ent{b}
			}
			a.r.CenterOn(tx, ty-1)
		}
	}
}
