package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (r *Renderer) g9Draw(dst *ebiten.Image, g *Game) {
	w := &g.ab.g9
	if len(w.ffs) == 0 && len(w.shrouds) == 0 && len(w.attach) == 0 && len(w.missiles) == 0 && len(w.contam) == 0 && !g9AnyConsume(g) {
		return
	}
	hp := g.P[g.Human]
	seen := func(x, y float64) bool {
		if hp.NoFog || hp.Visible == nil {
			return true
		}
		xi, yi := int(x), int(y)
		return g.Map.In(xi, yi) && hp.Visible[g.Map.I(xi, yi)]
	}
	for _, s := range w.shrouds {
		if !seen(s.X, s.Y) && !g.Allied(s.Owner, g.Human) {
			continue
		}
		fade := math.Min(1, math.Min((g.Time-s.T0)*3, (s.T1-g.Time)*2))
		rx, _ := r.isoEllipse(s.X, s.Y, s.Rad)
		for i := 0; i < 7; i++ {
			ang := float64(i)*0.898 + g.Time*0.35
			d := s.Rad * (0.25 + 0.45*float64(i%3)/2)
			cx, cy := r.ToScreen(s.X+math.Cos(ang)*d, s.Y+math.Sin(ang)*d, 0.5+0.25*float64(i%2))
			drawPuff(dst, cx, cy, rx*0.55, 0.55, 0.28*fade)
		}
		r.drawRingAt(dst, s.X, s.Y, s.Rad, hexc(0x9ab070), 0.45*fade)
	}
	for _, f := range w.ffs {
		if !seen(f.X, f.Y) && !g.Allied(f.Owner, g.Human) {
			continue
		}
		fade := math.Min(1, math.Min((g.Time-f.T0)*5, (f.T1-g.Time)*2))
		pulse := 0.5 + 0.5*math.Sin(g.Time*5+f.X)
		r.drawDome(dst, f.X, f.Y, f.Rad, 0.75, color.NRGBA{120, 190, 255, uint8((60 + 25*pulse) * fade)}, color.NRGBA{170, 220, 255, uint8(220 * fade)}, 1.6)
		r.drawDome(dst, f.X, f.Y, f.Rad*0.7, 0.9, color.NRGBA{200, 235, 255, uint8(30 * fade)}, color.NRGBA{}, 0)

		for i := 0; i < 6; i++ {
			ang := float64(i)*1.047 + g.Time*1.3
			sx, sy := r.ToScreen(f.X+math.Cos(ang)*f.Rad*0.9, f.Y+math.Sin(ang)*f.Rad*0.9, 0.35+0.3*math.Sin(g.Time*3+float64(i)))
			drawSpark(dst, sx, sy, 4*r.S, hexc(0xa8d8ff), 0.7*fade)
		}
	}
	for _, a := range w.attach {
		t := g.E(a.Tgt)
		if t == nil || t.Dead || !seen(t.X, t.Y) && !g.Allied(a.Owner, g.Human) {
			continue
		}
		z := 0.4
		if t.Flies() {
			z = airAltitude(t, r.clock)
		}
		sx, sy := r.ToScreen(t.X, t.Y, z)
		pulse := 0.5 + 0.5*math.Sin(g.Time*6+float64(t.ID))
		rx, _ := r.isoEllipse(t.X, t.Y, a.Rad)
		drawGlow(dst, sx, sy, rx*0.8, a.Col, 0.22+0.1*pulse)
		drawGlow(dst, sx, sy, 10*r.S, a.Col, 0.6)
		if t.Flies() {
			r.drawRingAt(dst, t.X, t.Y, a.Rad, a.Col, 0.25)
		} else {
			r.drawRingAt(dst, t.X, t.Y, a.Rad, a.Col, 0.4)
		}
	}
	for _, m := range w.missiles {
		if !seen(m.X, m.Y) && !g.Allied(m.Owner, g.Human) {
			continue
		}
		sx, sy := r.ToScreen(m.X, m.Y, m.Z)
		if t := g.E(m.Tgt); t != nil {
			dx, dy := t.X-m.X, t.Y-m.Y
			if l := math.Hypot(dx, dy); l > 0.01 {
				bx, by := r.ToScreen(m.X-dx/l*0.5, m.Y-dy/l*0.5, m.Z)
				vector.StrokeLine(dst, float32(bx), float32(by), float32(sx), float32(sy), float32(2.2*r.S), rgba(m.Col, 160), true)
			}
		}
		drawSpark(dst, sx, sy, 7*r.S, m.Col, 0.95)
		drawPuff(dst, sx, sy+2*r.S, 4*r.S, 0.7, 0.25)
	}
	for id, t := range w.contam {
		b := g.E(id)
		if b == nil || b.Dead || g.Time >= t || !seen(b.CX(), b.CY()) {
			continue
		}
		rad := float64(b.fw()) * 0.6
		r.drawRingAt(dst, b.CX(), b.CY(), rad, hexc(0x9ad040), 0.5+0.2*math.Sin(g.Time*4))
		for i := 0; i < 4; i++ {
			ang := float64(i)*1.57 + g.Time*0.8
			sx, sy := r.ToScreen(b.CX()+math.Cos(ang)*rad*0.6, b.CY()+math.Sin(ang)*rad*0.6, 0.6+0.4*float64(i%2))
			drawPuff(dst, sx, sy, 7*r.S, 0.45, 0.35)
		}
	}

	for _, e := range g.Kuli {
		s := e.Ab
		if s == nil || s.ConsT <= g.Time || e.Dead {
			continue
		}
		b := g.E(s.ConsB)
		if b == nil || !seen(e.X, e.Y) && !g.Allied(e.Owner, g.Human) {
			continue
		}
		x0, y0 := r.ToScreen(e.X, e.Y, airAltitude(e, r.clock))
		x1, y1 := r.ToScreen(b.CX(), b.CY(), 0.6)
		a := 0.55 + 0.25*math.Sin(g.Time*9)
		vector.StrokeLine(dst, float32(x0), float32(y0), float32(x1), float32(y1), float32(4*r.S), rgba(hexc(0xb0ff60), uint8(110*a)), true)
		vector.StrokeLine(dst, float32(x0), float32(y0), float32(x1), float32(y1), float32(1.5*r.S), rgba(hexc(0xeaffc0), uint8(230*a)), true)
		k := math.Mod(g.Time*1.5, 1)
		drawSpark(dst, x1+(x0-x1)*k, y1+(y0-y1)*k, 5*r.S, hexc(0xb0ff60), 0.9)
	}
}

func g9AnyConsume(g *Game) bool {
	for _, e := range g.Kuli {
		if e.Ab != nil && e.Ab.ConsT > g.Time {
			return true
		}
	}
	return false
}

func (r *Renderer) g9DrawUnit(dst *ebiten.Image, g *Game, e *Ent, s *Sprite, z float64, zb int, alpha float64, mir, dark bool) bool {
	if s == nil {
		return false
	}
	st := e.Ab
	sx, sy := r.ToScreen(e.X, e.Y, z)
	f := r.S / zoomBuckets[zb]
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-s.AX, -s.AY)
	if st.Bur == burUp {
		if !g.Allied(e.Owner, g.Human) {
			return false
		}
		op.GeoM.Scale(ternF(mir, -f, f), f)
		op.GeoM.Translate(sx, sy)
		op.ColorScale.Scale(0.72, 0.86, 1.15, 1)
		op.ColorScale.ScaleAlpha(float32(alpha * 0.62))
		dst.DrawImage(s.Img, op)
		if !dark && e.Flies() {
			r.drawEngineGlow(dst, e, z)
		}
		return true
	}

	k := 1.0
	switch st.Bur {
	case burGoing:
		k = 1 - clamp01((st.BurT-g.Time)/g9BurTime(e, true))
	case burRising:
		k = clamp01((st.BurT - g.Time) / g9BurTime(e, false))
	}

	own := g.Allied(e.Owner, g.Human)
	ma := k
	if dark {
		ma *= 0.6
	}
	rad := math.Max(0.32, unitRadius(e)*1.6)
	rx, ry := r.isoEllipse(e.X, e.Y, rad)
	gx, gy := r.ToScreen(e.X, e.Y, 0)
	g9FillEllipse(dst, gx, gy+ry*0.12, rx, ry*0.85, color.NRGBA{40, 30, 20, uint8(170 * ma)})
	g9FillEllipse(dst, gx, gy-ry*0.08, rx*0.78, ry*0.58, color.NRGBA{96, 74, 50, uint8(190 * ma)})
	g9FillEllipse(dst, gx-rx*0.2, gy-ry*0.22, rx*0.36, ry*0.24, color.NRGBA{130, 104, 74, uint8(150 * ma)})

	op.GeoM.Scale(ternF(mir, -f, f), f*(1-0.7*k))
	op.GeoM.Translate(sx, sy+k*2*r.S)
	sh := float32(1 - 0.38*k)
	if dark {
		sh *= 0.55
	}
	op.ColorScale.Scale(sh, sh*0.95, sh*0.9, 1)
	a := 1 - 0.3*k
	if !own {
		a = 1 - 0.1*k
	}
	if st.Illu && own {
		a *= 0.62
	}
	op.ColorScale.ScaleAlpha(float32(a * math.Min(1, alpha/0.42)))
	dst.DrawImage(s.Img, op)
	return true
}

func g9FillEllipse(dst *ebiten.Image, cx, cy, rx, ry float64, c color.NRGBA) {
	if c.A == 0 || rx <= 0 || ry <= 0 {
		return
	}
	var p vector.Path
	const n = 20
	for i := 0; i < n; i++ {
		t := 2 * math.Pi * float64(i) / n
		x, y := float32(cx+rx*math.Cos(t)), float32(cy+ry*math.Sin(t))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.FillPath(dst, &p, &vector.FillOptions{}, op)
}
