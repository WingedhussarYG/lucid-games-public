package main

import "math"

func (g *Game) g8MorphCancel(e *Ent, by int) {
	if by >= 0 || e.T != EBuilding || e.Built || e.Progress <= 0 || !g.morphBld(e) {
		return
	}
	p := g.P[e.Owner]
	f := p.Civ.SF
	if f == nil || f.Worker == 0 {
		return
	}
	x, y, ok := g.Map.FreeNear(int(e.CX()), int(e.CY()), false)
	if !ok {
		return
	}
	p.Refund(p.BldCost(e.BK).Scale(0.75))
	if w := g.SpawnUnit(e.Owner, f.Worker, float64(x)+0.5, float64(y)+0.5); w != nil {
		g.FX = append(g.FX, &FX{X: w.X, Y: w.Y, Dur: 0.6, Kind: 5})
		if e.Owner == g.Human {
			g.msg("변태를 취소했습니다: 일꾼이 돌아오고 값의 75%를 돌려받습니다.", hexc(0xc8e0a0))
		}
	}
}

var g8BiomatMiniCol = hexc(0x7a2a6a)

func (g *Game) g8MiniBiomat(i int, c RGB) RGB {
	cr := g.sfx.biomat
	if cr == nil || i < 0 || i >= len(cr.sive) || cr.w != g.Map.W {
		return c
	}
	if v := cr.sive[i]; v >= 0.5 {
		return c.Mix(g8BiomatMiniCol, 0.55+0.25*math.Min(1, float64(v-0.5)*2))
	}
	return c
}

func (g *Game) g8FormSlot(e *Ent, p fpt, tx, ty float64) fpt {
	m := g.Map
	x, y := int(p.X), int(p.Y)
	if e.Flies() {
		if m.In(x, y) {
			return p
		}
		return fpt{tx, ty}
	}
	hover := e.hoverMove()
	old := m.Hover
	m.Hover = hover
	defer func() { m.Hover = old }()
	if m.Passable(x, y, e.IsShip()) {
		return p
	}
	if fx, fy, ok := m.FreeNear(x, y, e.IsShip()); ok {
		return fpt{float64(fx) + 0.5, float64(fy) + 0.5}
	}
	return fpt{tx, ty}
}
