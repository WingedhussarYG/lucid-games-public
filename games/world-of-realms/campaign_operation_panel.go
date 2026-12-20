package main

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"math"
)

func (h *HUD) operationRect(u *UI) rect {
	m := h.g.S.Campaign
	if m == nil || m.op == nil || h.g.Over {
		return rect{}
	}
	o := m.op
	if len(o.lines)+len(o.points) == 0 && o.question.key == "" {
		return rect{}
	}
	sc := u.Sc
	if o.minimized {
		return rect{12 * sc, 44 * sc, 147 * sc, 30 * sc}
	}
	w := math.Min(412*sc, float64(u.W)-24*sc)
	if h.objOn {
		w = math.Min(w, h.objRect(u).X-20*sc)
	}
	height := 40 + 21*len(o.lines) + 31*((len(o.points)+2)/3)
	if o.question.key != "" {
		height += 89
	}
	return rect{12 * sc, 44 * sc, w, float64(height) * sc}
}
func (h *HUD) drawOperation(dst *ebiten.Image, u *UI) {
	r := h.operationRect(u)
	if r.W <= 0 {
		return
	}
	o := h.g.S.Campaign.op
	sc := u.Sc
	for i, p := range o.points {
		x, y := h.r.ToScreen(p.pos.X, p.pos.Y, .1)
		if x > 0 && x < float64(u.W) && y > 85*sc && y < h.bottomRect(u).Y {
			label := fmt.Sprintf("%d · %s", i+1, T(p.text))
			w, _ := u.measure(label, 13, true)
			u.inset(dst, rect{x - w*.5 - 6*sc, y - 34*sc, w + 12*sc, 23 * sc})
			u.textB(dst, label, x, y-31*sc, 13, colGold, alignCenter)
		}
	}
	q := o.question
	if o.minimized {
		label := "작전 현황 +"
		if q.key != "" {
			label = "결정 대기 +"
		}
		if u.button(dst, r, label, true) {
			o.minimized = false
		}
		return
	}
	u.panel(dst, r)
	x, y, w := r.X+10*sc, r.Y+6*sc, r.W-20*sc
	title := "작전 현황"
	if q.key != "" {
		title = "지휘관의 결정"
	}
	u.textB(dst, title, x, y+2*sc, 15, colGold, alignLeft)
	if u.button(dst, rect{x + w - 54*sc, y, 54 * sc, 24 * sc}, "접기", true) {
		o.minimized = true
	}
	y += 28 * sc
	if q.key != "" {
		size := u.fitSize(q.prompt, w, 14, true)
		u.textB(dst, u.clip(q.prompt, w, size, true), x, y, size, colText, alignLeft)
		y += 22 * sc
		for i, option := range []string{q.a, q.b} {
			if u.button(dst, rect{x, y, w, 29 * sc}, option, true) {
				o.choose(i + 1)
			}
			y += 33 * sc
		}
	}
	for _, line := range o.lines {
		size := u.fitSize(line, w, 13, false)
		u.text(dst, u.clip(line, w, size, false), x, y, size, colText, alignLeft)
		y += 21 * sc
	}
	for i, p := range o.points {
		n := min(3, len(o.points)-(i/3)*3)
		width := (w + 4*sc) / float64(n)
		if u.button(dst, rect{x + float64(i%3)*width, y + float64(i/3)*31*sc, width - 4*sc, 27 * sc}, fmt.Sprintf("%d  %s", i+1, T(p.text)), true) {
			h.r.CenterOn(p.pos.X, p.pos.Y)
		}
	}
}
