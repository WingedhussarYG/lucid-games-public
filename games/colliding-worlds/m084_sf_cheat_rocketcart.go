package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	hwacLookBeam    = 1
	hwacLookMissile = 2
	hwacLookBurst   = 3

	hwacFighterFX = 41
)

func (r *Renderer) hwacDrawFighters(dst *ebiten.Image, f *FX) {
	if f.T < 0 {
		return
	}
	u := f.T / f.Dur
	e := 1 - (1-u)*(1-u)
	a := 1.0
	if u > 0.7 {
		a = (1 - u) / 0.3
	}
	l := math.Hypot(f.DX, f.DY)
	if l < 1e-6 {
		return
	}
	nx, ny := -f.DY/l, f.DX/l
	for j, o := range [][2]float64{{0, 0}, {-0.35, 0.3}, {-0.35, -0.3}} {
		spread := 0.4 + 0.6*e
		bx := f.X + f.DX*e + (f.DX/l*o[0]+nx*o[1])*spread
		by := f.Y + f.DY*e + (f.DY/l*o[0]+ny*o[1])*spread
		bz := f.Z*(1-0.45*e) + 0.15*math.Sin(u*math.Pi*2+float64(j))
		sx, sy := r.ToScreen(bx, by, bz)
		hx, hy := r.ToScreen(bx+f.DX/l*0.2, by+f.DY/l*0.2, bz)
		dx, dy := hx-sx, hy-sy
		dl := math.Hypot(dx, dy)
		if dl < 1e-6 {
			continue
		}
		dx, dy = dx/dl, dy/dl
		px, py := -dy, dx
		L, W := 7*r.S, 5*r.S
		body := color.NRGBA{200, 206, 214, uint8(255 * a)}
		tip := [2]float64{sx + dx*L, sy + dy*L}
		lw := [2]float64{sx - dx*L*0.5 + px*W, sy - dy*L*0.5 + py*W}
		rw := [2]float64{sx - dx*L*0.5 - px*W, sy - dy*L*0.5 - py*W}
		vector.StrokeLine(dst, float32(tip[0]), float32(tip[1]), float32(lw[0]), float32(lw[1]), float32(2*r.S), body, true)
		vector.StrokeLine(dst, float32(tip[0]), float32(tip[1]), float32(rw[0]), float32(rw[1]), float32(2*r.S), body, true)
		vector.StrokeLine(dst, float32(tip[0]), float32(tip[1]), float32(sx-dx*L*0.6), float32(sy-dy*L*0.6), float32(2.4*r.S), body, true)
		drawGlow(dst, sx-dx*L*0.7, sy-dy*L*0.7, 7*r.S, hexc(0x60b8ff), 0.9*a)
	}
}

func (r *Renderer) hwacDrawLook(dst *ebiten.Image, p *Projectile, sx, sy float64) {
	col := p.Col
	if col == (RGB{}) {
		col = hexc(0xffc060)
	}
	f := math.Min(1, p.T/p.Dur)
	at := func(g float64) (float64, float64, float64) {
		g = math.Max(0, math.Min(1, g))
		return p.SX + (p.TX-p.SX)*g, p.SY + (p.TY-p.SY)*g, p.Z0*(1-g) + p.TZ*g + 4*p.Arc*g*(1-g)
	}
	scr := func(g float64) (float64, float64) {
		x, y, z := at(g)
		return r.ToScreen(x, y, z)
	}
	mx, my := r.ToScreen(p.SX, p.SY, p.Z0)
	switch p.Look {
	case hwacLookBeam:

		vector.StrokeLine(dst, float32(mx), float32(my), float32(sx), float32(sy), float32(15*r.S), rgba(col, 70), true)
		vector.StrokeLine(dst, float32(mx), float32(my), float32(sx), float32(sy), float32(8*r.S), rgba(col, 160), true)
		vector.StrokeLine(dst, float32(mx), float32(my), float32(sx), float32(sy), float32(3.2*r.S), rgba(col.Mix(hexc(0xffffff), 0.75), 255), true)
		drawGlow(dst, sx, sy, 18*r.S, col, 1)
		drawGlow(dst, mx, my, 12*r.S, col.Mix(hexc(0xffffff), 0.3), math.Max(0.35, 1-f))
	case hwacLookMissile:

		dx, dy := p.TX-p.SX, p.TY-p.SY
		d := math.Hypot(dx, dy)
		if d < 1e-6 {
			return
		}
		nx, ny := -dy/d, dx/d
		pos := func(j int, g float64) (float64, float64) {
			x, y, z := at(g)
			w := math.Sin(g*math.Pi) * (0.25 + 0.12*float64(j))
			side := float64(j - 1)
			wig := 0.12 * math.Sin(g*math.Pi*4+float64(j)*2)
			x += nx * (side*w + wig)
			y += ny * (side*w + wig)
			z += 0.18 * d * g * (1 - g) * (1 + 0.3*float64(j))
			return r.ToScreen(x, y, z)
		}
		for j := 0; j < 3; j++ {
			g := f - 0.03*float64(j)
			if g <= 0 {
				continue
			}
			hx, hy := pos(j, g)
			px, py := hx, hy
			for k := 1; k <= 4; k++ {
				tx, ty := pos(j, math.Max(0, g-0.05*float64(k)))
				vector.StrokeLine(dst, float32(px), float32(py), float32(tx), float32(ty), float32((2.4+0.8*float64(k))*r.S), color.NRGBA{200, 196, 190, uint8(190 - 35*k)}, true)
				px, py = tx, ty
			}
			vector.FillCircle(dst, float32(hx), float32(hy), float32(2.6*r.S), color.NRGBA{255, 214, 130, 255}, true)
			drawGlow(dst, hx, hy, 10*r.S, hexc(0xff9a40), 0.9)
		}
	case hwacLookBurst:

		d := math.Max(0.5, math.Hypot(p.TX-p.SX, p.TY-p.SY))
		for j := 0; j < 3; j++ {
			g := f - 0.9/d*float64(j)
			if g <= 0 {
				continue
			}
			hx, hy := scr(g)
			tx, ty := scr(g - 0.7/d)
			vector.StrokeLine(dst, float32(tx), float32(ty), float32(hx), float32(hy), float32(4*r.S), rgba(col, 190), true)
			vector.StrokeLine(dst, float32(tx), float32(ty), float32(hx), float32(hy), float32(1.6*r.S), color.NRGBA{255, 250, 225, 255}, true)
			drawGlow(dst, hx, hy, 7*r.S, col, 0.8)
		}
		if f < 0.25 {
			drawGlow(dst, mx, my, 7*r.S, col.Mix(hexc(0xffffff), 0.4), 1-f/0.25)
		}
	default:
		r.drawSFProjectileBody(dst, p, sx, sy)
	}
}
