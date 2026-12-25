package main

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

var (
	ringImg, sparkImg, scorchImg *ebiten.Image
)

func initSFFX() {
	if ringImg != nil {
		return
	}
	const n = 64
	ring := image.NewRGBA(image.Rect(0, 0, n, n))
	spark := image.NewRGBA(image.Rect(0, 0, 16, 16))
	sc := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx, dy := (float64(x)+0.5)/n*2-1, (float64(y)+0.5)/n*2-1
			d := math.Hypot(dx, dy)

			a := math.Exp(-math.Pow((d-0.8)/0.09, 2)) + 0.12*clamp01(1-d/0.8)
			if d > 1 {
				a = 0
			}
			ring.Set(x, y, color.NRGBA{255, 255, 255, uint8(255 * clamp01(a))})

			ang := math.Atan2(dy, dx)
			edge := 0.75 + 0.12*math.Sin(ang*5) + 0.07*math.Sin(ang*11+1.3) + 0.08*(fxNoise(float64(x), float64(y), 16, 7)-0.5)
			s := clamp01((edge - d) / 0.25)
			sc.Set(x, y, color.NRGBA{0, 0, 0, uint8(255 * s * (0.55 + 0.45*fxNoise(float64(x), float64(y), 8, 3)))})
		}
	}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			d := math.Hypot((float64(x)+0.5)/8-1, (float64(y)+0.5)/8-1)
			a := clamp01(1 - d)
			spark.Set(x, y, color.NRGBA{255, 255, 255, uint8(255 * a * a)})
		}
	}
	ringImg, sparkImg, scorchImg = ebiten.NewImageFromImage(ring), ebiten.NewImageFromImage(spark), ebiten.NewImageFromImage(sc)
}

func (r *Renderer) isoEllipse(cx, cy, R float64) (float64, float64) {
	x0, y0 := r.ToScreen(cx, cy, 0)
	x1, _ := r.ToScreen(cx+R, cy-R, 0)
	_, y2 := r.ToScreen(cx+R, cy+R, 0)
	return math.Abs(x1-x0) / math.Sqrt2 * 1.0, math.Abs(y2-y0) / math.Sqrt2
}

func (r *Renderer) drawTeamRings(dst *ebiten.Image, g *Game, items []drawItem) {
	initSFFX()
	for _, it := range items {
		e := it.e
		if e.T != EUnit || e.Dead || it.dark || e.U == nil || e.Owner < 0 || e.Owner >= len(g.P) || g.P[e.Owner] == nil {
			continue
		}
		rad := e.U.Radius
		if rad <= 0 {
			rad = 0.3
		}
		rad = math.Max(0.22, rad*1.05)
		rx, ry := r.isoEllipse(e.X, e.Y, rad)
		sx, sy := r.ToScreen(e.X, e.Y, 0)
		c := g.P[e.Owner].Color
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Translate(-32, -32)
		op.GeoM.Scale(rx*2/64, ry*2/64)
		op.GeoM.Translate(sx, sy)
		a := float32(0.5)
		if e.Sel {
			a = 0.25
		}
		op.ColorScale.Scale(float32(c.R)*a, float32(c.G)*a, float32(c.B)*a, a)
		dst.DrawImage(ringImg, op)
	}
}

func drawSpark(dst *ebiten.Image, sx, sy, rad float64, c RGB, a float64) {
	initSFFX()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-8, -8)
	op.GeoM.Scale(rad/8, rad/8)
	op.GeoM.Translate(sx, sy)
	op.ColorScale.Scale(float32(c.R*a), float32(c.G*a), float32(c.B*a), float32(a))
	op.Blend = ebiten.BlendLighter
	dst.DrawImage(sparkImg, op)
}

func (r *Renderer) drawExplosion(dst *ebiten.Image, f *FX) {
	t := f.T / f.Dur
	sx, sy := r.ToScreen(f.X, f.Y, f.Z+0.15)
	switch f.Kind {
	case 5:
		c := f.Col
		if c == (RGB{}) {
			c = RGB{1, 0.6, 0.3}
		}
		drawGlow(dst, sx, sy, (5+9*t)*r.S, c, 1-t)
		drawSpark(dst, sx, sy, (3+2*(1-t))*r.S, c.Mix(RGB{1, 1, 1}, 0.6), 1-t)
		return
	}
	big := 1.0
	if f.Kind == 4 {
		big = 2.0
	}

	for i := 0; i < 5; i++ {
		a := float64(i)*1.257 + f.X
		d := (0.15 + 0.35*t) * big
		px, py := r.ToScreen(f.X+math.Cos(a)*d*0.6, f.Y+math.Sin(a)*d*0.6, f.Z+0.2+t*0.9*big)
		drawPuff(dst, px, py, (5+12*t)*big*r.S, 0.22+0.1*float64(i%2), clamp01(t*4)*(1-t)*0.75)
	}

	fire := clamp01(1 - t*1.6)
	if fire > 0 {
		drawGlow(dst, sx, sy, (8+20*t)*big*r.S, RGB{1, 0.55, 0.15}, fire)
		drawGlow(dst, sx, sy, (5+10*t)*big*r.S, RGB{1, 0.9, 0.55}, fire)
	}

	for i := 0; i < 6; i++ {
		a := float64(i)*1.047 + f.Y*3
		d := t * (0.5 + 0.25*float64(i%3)) * big
		h := f.Z + 0.2 + 1.2*t*(1-t)*big*(0.6+0.2*float64(i%2))
		px, py := r.ToScreen(f.X+math.Cos(a)*d, f.Y+math.Sin(a)*d, h)
		drawSpark(dst, px, py, 2.2*r.S, RGB{1, 0.75, 0.35}, clamp01(1-t*1.3))
	}
}

type Scorch struct {
	X, Y, R, T float64
}

const scorchMax, scorchLife = 96, 90.0

func (g *Game) addScorch(x, y, rad float64) {
	if !g.Map.In(int(x), int(y)) || !isLandT(g.Map.T[g.Map.I(int(x), int(y))]) {
		return
	}
	if len(g.Scorch) >= scorchMax {
		g.Scorch = g.Scorch[1:]
	}
	g.Scorch = append(g.Scorch, Scorch{x, y, rad, 0})
}

func (g *Game) updateScorch(dt float64) {
	k := 0
	for _, s := range g.Scorch {
		s.T += dt
		if s.T < scorchLife {
			g.Scorch[k] = s
			k++
		}
	}
	g.Scorch = g.Scorch[:k]
}

func (r *Renderer) drawScorch(dst *ebiten.Image, g *Game, hp *Player) {
	initSFFX()
	for _, s := range g.Scorch {
		if !hp.NoFog && hp.Explored != nil {
			if i := g.Map.I(int(s.X), int(s.Y)); i < 0 || i >= len(hp.Explored) || !hp.Explored[i] {
				continue
			}
		}
		rx, ry := r.isoEllipse(s.X, s.Y, s.R)
		sx, sy := r.ToScreen(s.X, s.Y, 0)
		if sx < float64(r.OX)-rx || sx > float64(r.OX+r.W)+rx || sy < float64(r.OY)-ry || sy > float64(r.OY+r.H)+ry {
			continue
		}
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Translate(-32, -32)
		op.GeoM.Rotate(s.X * 7)
		op.GeoM.Scale(rx*2/64, ry*2/64)
		op.GeoM.Translate(sx, sy)
		op.ColorScale.ScaleAlpha(float32(0.55 * (1 - s.T/scorchLife)))
		dst.DrawImage(scorchImg, op)
	}
}

func sfMachine(u *UnitData) bool {
	su := sfUnitByID[u.ID]
	if su == nil {
		return false
	}
	if v21FantasyUnit(u) {
		return v21FantasyMachine(u)
	}
	if sfOrganic[su.f.Key] {
		return false
	}
	return u.Fly || u.Cat == "vehicle" || u.Cat == "siege" || u.Cat == "ship" || su.H >= 1.6 && u.Cat != "infantry"
}

var sfOrganic = map[string]bool{"kabilavanguard": true, "kabilafleet": true, "hellhost": true}

func (r *Renderer) drawEngineGlow(dst *ebiten.Image, e *Ent, z float64) {
	su := sfUnitByID[e.U.ID]
	if publicSummonSpan(su) > 0 { // the summoned units carry their own lights
		if _, ok := publicSummonAuras[su.Key]; ok {
			r.publicDrawSummonAura(dst, e, su, z)
		}
		return
	}
	if su == nil || sfOrganic[su.f.Key] || (v21FantasyUnit(e.U) && !v21FantasyMachine(e.U)) || r.S < 0.45 {
		return
	}
	c := su.f.Pal.Glow
	if c == (RGB{}) {
		c = RGB{0.55, 0.8, 1}
	}
	rad := math.Max(0.18, e.U.Radius*0.8)
	bx := e.X - math.Cos(e.Dir)*rad
	by := e.Y - math.Sin(e.Dir)*rad
	h := e.U.SFH
	sx, sy := r.ToScreen(bx, by, z+0.12*h*0.5)
	a := 0.35
	if e.Moving {
		a = 0.7
	}
	a *= 0.85 + 0.15*math.Sin(r.clock*31+float64(e.ID))
	drawGlow(dst, sx, sy, (4+3*math.Min(4, h))*r.S, c, a)
}

func (r *Renderer) drawSparks(dst *ebiten.Image, g *Game, e *Ent) {
	if e.St == nil || e.St.HP <= 0 || e.Owner < 0 || e.Owner >= len(g.P) || g.P[e.Owner] == nil || g.P[e.Owner].Civ.SF == nil {
		return
	}
	if sfOrganic[g.P[e.Owner].Civ.SF.Key] || wallFam(e.BK) != 0 {
		return
	}
	dmg := 1 - e.HP/e.St.HP
	if dmg < 0.4 {
		return
	}
	fw, fh := float64(e.fw()), float64(e.fh())
	n := 1 + int(dmg*3)
	for i := 0; i < n; i++ {
		ph := r.clock*7 + float64(i*13+e.ID)
		if math.Sin(ph)*math.Sin(ph*2.3) < 0.55 {
			continue
		}
		h1 := math.Abs(math.Sin(float64(i*91+e.ID) * 1.7))
		h2 := math.Abs(math.Cos(float64(i*57+e.ID) * 2.3))
		sx, sy := r.ToScreen(e.X+fw*(0.15+0.7*h1), e.Y+fh*(0.15+0.7*h2), 0.3+0.5*h2)
		drawSpark(dst, sx, sy, 4*r.S, RGB{0.7, 0.85, 1}, 1)
		drawGlow(dst, sx, sy, 9*r.S, RGB{0.5, 0.7, 1}, 0.5)
	}
}
