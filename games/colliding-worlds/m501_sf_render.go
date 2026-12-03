package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (r *Renderer) drawSFProjectile(dst *ebiten.Image, p *Projectile, sx, sy float64) {
	if p.Look != 0 {
		r.hwacDrawLook(dst, p, sx, sy)
		return
	}
	r.drawSFProjectileBody(dst, p, sx, sy)
	col := p.Col
	if col == (RGB{}) {
		col = hexc(0xff4030)
	}

	switch p.Kind {
	case 6:
		drawGlow(dst, sx, sy, 7*r.S, col, 0.55)
	case 9:
		drawGlow(dst, sx, sy, 9*r.S, col, 0.7)
	case 11:
		drawGlow(dst, sx, sy, 12*r.S, col, 0.8)
	case 7:
		drawGlow(dst, sx, sy, 6*r.S, RGB{1, 0.6, 0.25}, 0.7)
	case 10:
		drawGlow(dst, sx, sy, 10*r.S, RGB{1, 0.5, 0.15}, 0.5)
	case 12:
		drawGlow(dst, sx, sy, 5*r.S, RGB{1, 0.75, 0.35}, 0.6)
	}
	if p.T < 0.08 && p.Kind != 8 {
		mx, my := r.ToScreen(p.SX, p.SY, p.Z0)
		drawGlow(dst, mx, my, 8*r.S, col.Mix(RGB{1, 0.9, 0.6}, 0.4), 1-p.T/0.08)
	}
}

func (r *Renderer) drawSFProjectileBody(dst *ebiten.Image, p *Projectile, sx, sy float64) {
	col := p.Col
	if col == (RGB{}) {
		col = hexc(0xff4030)
	}
	f := math.Min(1, p.T/p.Dur)
	back := func(dt float64) (float64, float64) {
		g := math.Max(0, f-dt)
		bx := p.SX + (p.TX-p.SX)*g
		by := p.SY + (p.TY-p.SY)*g
		bz := p.Z0*(1-g) + p.TZ*g + 4*p.Arc*g*(1-g)
		return r.ToScreen(bx, by, bz)
	}
	c := rgba(col, 255)
	core := rgba(col.Mix(hexc(0xffffff), 0.65), 255)
	switch p.Kind {
	case 6:
		ex, ey := back(0.1 / math.Max(p.Dur, 0.1) * 0.5)
		dx, dy := sx-ex, sy-ey
		l := math.Hypot(dx, dy)
		if l < 0.01 {
			return
		}
		L := 11 * r.S
		x0, y0 := sx-dx/l*L, sy-dy/l*L
		vector.StrokeLine(dst, float32(x0), float32(y0), float32(sx), float32(sy), float32(3.2*r.S), rgba(col, 110), true)
		vector.StrokeLine(dst, float32(x0), float32(y0), float32(sx), float32(sy), float32(1.4*r.S), core, true)
	case 9:
		ex, ey := back(0.6)
		vector.StrokeLine(dst, float32(ex), float32(ey), float32(sx), float32(sy), float32(4*r.S), rgba(col, 90), true)
		vector.StrokeLine(dst, float32(ex), float32(ey), float32(sx), float32(sy), float32(1.6*r.S), core, true)
	case 7:
		ex, ey := back(0.25)
		vector.StrokeLine(dst, float32(ex), float32(ey), float32(sx), float32(sy), float32(2.4*r.S), color.NRGBA{180, 175, 165, 120}, true)
		vector.FillCircle(dst, float32(sx), float32(sy), float32(2.2*r.S), color.NRGBA{255, 200, 90, 255}, true)
		vector.FillCircle(dst, float32(sx), float32(sy), float32(1.0*r.S), color.NRGBA{255, 250, 220, 255}, true)
	case 8:
		vector.FillCircle(dst, float32(sx), float32(sy), float32(2.6*r.S), color.NRGBA{40, 40, 44, 255}, true)
		vector.FillCircle(dst, float32(sx-0.8*r.S), float32(sy-0.8*r.S), float32(0.9*r.S), color.NRGBA{150, 150, 160, 255}, true)
	case 10:
		for i := 0; i < 4; i++ {
			ex, ey := back(0.05 * float64(i+1))
			a := uint8(200 - i*40)
			vector.FillCircle(dst, float32(ex), float32(ey), float32((2.5+float64(i)*1.6)*r.S), color.NRGBA{255, uint8(170 - i*30), 40, a}, true)
		}
	case 12:

		ex, ey := back(0.08)
		vector.StrokeLine(dst, float32(ex), float32(ey), float32(sx), float32(sy), float32(2.2*r.S), color.NRGBA{255, 170, 60, 200}, true)
		vector.StrokeLine(dst, float32(ex), float32(ey), float32(sx), float32(sy), float32(0.9*r.S), color.NRGBA{255, 245, 200, 255}, true)
		if f < 0.3 {
			mx, my := back(f)
			vector.FillCircle(dst, float32(mx), float32(my), float32((3+10*f)*r.S), color.NRGBA{170, 165, 160, uint8(120 * (1 - f/0.3))}, true)
		}
	case 11:
		vector.FillCircle(dst, float32(sx), float32(sy), float32(5*r.S), rgba(col, 90), true)
		vector.FillCircle(dst, float32(sx), float32(sy), float32(2.6*r.S), c, true)
		vector.FillCircle(dst, float32(sx), float32(sy), float32(1.2*r.S), core, true)
	}
}
