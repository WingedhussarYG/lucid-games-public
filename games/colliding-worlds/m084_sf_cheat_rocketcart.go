package main

import (
	"image/color"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	hwacDesignH   = 10.0
	hwacGroundGap = 0.35

	hwacLookBeam    = 1
	hwacLookMissile = 2
	hwacLookBurst   = 3

	hwacFighterFX = 41
)

var hwacKeys = []string{"whiteaeon", "resonancecit"}

var (
	hwacMuzzleD = map[string]sfXYZs{}
	hwacHangarD = map[string][3]float64{}
)

func hwacSpecRef(su *SFUnit) *SFUnit {
	if su == nil || su.f != sfCheatFac {
		return nil
	}
	for _, k := range hwacKeys {
		if su.Key == k {
			return sfCheatUnits["starking"]
		}
	}
	return nil
}

var (
	hwacLunarOnce sync.Once
	hwacLunarL    float64
)

func hwacLunarLen() float64 {
	hwacLunarOnce.Do(func() {
		m := NewMesh()
		m.Unit = true
		p := sfCheatFac.Pal
		c := &SFCtx{U: sfCheatUnits["starking"], F: sfCheatFac, PC: playerColors[0], Main: p.Main, Sec: p.Sec, Acc: p.Acc, Metal: p.Metal, Glow: p.Glow, Dark: p.Dark}
		publicUnitModel(m, c)
		lo, hi := meshBounds(m)
		hwacLunarL = math.Max(hi.X-lo.X, math.Max(hi.Y-lo.Y, hi.Z-lo.Z))
	})
	return hwacLunarL
}

func hwacScale() float64 { return hwacLunarLen() / hwacDesignH }

func hwacLift(su *SFUnit) float64 {
	sc := sfH * sfDisplaySize(su)
	alt := su.Alt
	if su.U != nil && su.U.Alt > 0 {
		alt = su.U.Alt
	}
	bottom := alt - hwacDesignH/2*hwacScale()*sc
	if bottom >= hwacGroundGap {
		return 0
	}
	return (hwacGroundGap - bottom) / sc
}

func hwacToModel(su *SFUnit, p [3]float64) [3]float64 {
	k := hwacScale()
	return [3]float64{p[0] * k, p[1] * k, p[2]*k + hwacLift(su)}
}

func hwacFitAltitudes() {
	lu := sfCheatUnits["starking"]
	for _, k := range hwacKeys {
		su := sfCheatUnits[k]
		if su == nil {
			continue
		}
		if su.U != nil && lu != nil && lu.U != nil {
			su.U.Alt = lu.U.Alt
		}
		su.VolleyPts = nil
		for _, p := range hwacMuzzleD[k] {
			su.VolleyPts = append(su.VolleyPts, hwacToModel(su, p))
		}
	}
}

func (g *Game) hwacVolleyFX(e *Ent, su *SFUnit, i int, t *Ent) {
	h, ok := hwacHangarD[su.Key]
	if !ok || i != 0 || t == nil {
		return
	}
	p := hwacToModel(su, h)
	sc := sfH * sfDisplaySize(su)
	s, c := math.Sincos(e.Dir)
	x, y := p[0]*sc, p[1]*sc
	ox, oy, oz := e.X+x*c-y*s, e.Y+x*s+y*c, e.U.Alt+p[2]*sc
	dx, dy := t.CX()-ox, t.CY()-oy
	d := math.Hypot(dx, dy)
	if d < 0.01 {
		dx, dy, d = c, s, 1
	}
	L := math.Min(4, d*0.8)
	g.FX = append(g.FX, &FX{X: ox, Y: oy, Z: oz, Dur: 1.4, Kind: hwacFighterFX, DX: dx / d * L, DY: dy / d * L, Col: su.ProjCol})
}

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
