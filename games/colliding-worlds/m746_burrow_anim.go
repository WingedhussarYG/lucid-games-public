package main

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Burrow animation (drawing only; timings stay in g9BurTime and the burrow state machine):
// digging in, the unit shakes and drills straight down, clipped at the ground line inside a widening
// hole, throwing clods and dust; once under, a low mound of disturbed earth marks it for whoever may
// see it; coming up, the mound bursts, the unit springs out of the crater with a spray of dirt, and
// the crater fades over a couple of seconds.

type burSoil struct {
	dark, mid, light RGB
	dust             float64
}

func burSoilAt(g *Game, x, y float64) burSoil {
	t := TDirt
	if g.Map != nil && g.Map.In(int(x), int(y)) {
		t = g.Map.At(int(x), int(y))
	}
	if t == TWater || t == TShallow {
		t = TSand
	}
	base := sfTerrainMini(t)
	brown := hexc(0x6a4c30)
	soil := base.Mix(brown, 0.12)
	if t == TGrass || t == TGrass2 || t == TForest {
		soil = base.Mix(brown, 0.55)
	}
	s := burSoil{dark: soil.Scale(0.36), mid: soil.Scale(0.78), light: soil.Mix(RGB{1, 1, 1}, 0.18)}
	if t == TSnow {
		s.light = base
	}
	l := s.mid.R*0.3 + s.mid.G*0.59 + s.mid.B*0.11
	s.dust = math.Max(0.45, math.Min(0.95, 0.35+l))
	return s
}

// burHash: fixed pseudo-random value in [0,1) for clod i of unit id (no game state is touched).
func burHash(id, i int) float64 {
	x := uint32(id)*2654435761 ^ uint32(i+1)*2246822519
	x ^= x >> 15
	x *= 2246822507
	x ^= x >> 13
	x *= 3266489909
	x ^= x >> 16
	return float64(x%100000) / 100000
}

func burSmooth(x float64) float64 {
	x = clamp01(x)
	return x * x * (3 - 2*x)
}

// burBack: ease-out with a small overshoot (the unit pops slightly above ground and settles).
func burBack(x float64) float64 {
	x = clamp01(x)
	const c = 1.9
	y := x - 1
	return 1 + (c+1)*y*y*y + c*y*y
}

// burPhase: progress (0..1) of digging in or coming up, and how deep the body is (0 standing, 1 under).
func burPhase(g *Game, e *Ent) (p, sink float64) {
	st := e.Ab
	switch st.Bur {
	case burGoing:
		p = 1 - clamp01((st.BurT-g.Time)/g9BurTime(e, true))
		return p, burSmooth((p - 0.1) / 0.78)
	case burRising:
		p = 1 - clamp01((st.BurT-g.Time)/g9BurTime(e, false))
		return p, 1 - burBack(p/0.82)
	case burDown:
		return 1, 1
	}
	return 0, 0
}

// burShadowK: how much of the unit's ground shadow is left while it digs in or comes up.
func burShadowK(g *Game, e *Ent) float64 {
	if e.Ab == nil || e.Ab.Bur == burUp {
		return 1
	}
	_, sink := burPhase(g, e)
	return clamp01(1 - sink*1.15)
}

type burScar struct {
	g          *Game
	x, y, t1   float64
	rad        float64
	soil       burSoil
	rimH, open float64
}

// burScars: craters left behind by units that just came up, by unit id; they fade in game time.
var burScars = map[int]burScar{}

const burScarLife = 2.4

func burCol(c RGB, sh, a float64) color.NRGBA {
	return rgba(c.Scale(sh), uint8(clamp01(a)*255))
}

// burRing fills the half ring between two ellipses: front (lower) half when front, else back half.
func burRing(dst *ebiten.Image, cx, cy, rox, roy, rix, riy float64, front bool, c color.NRGBA) {
	if c.A == 0 || rox <= 0 || roy <= 0 {
		return
	}
	const n = 16
	a0 := math.Pi
	if front {
		a0 = 0
	}
	var p vector.Path
	for i := 0; i <= n; i++ {
		t := a0 + math.Pi*float64(i)/n
		x, y := float32(cx+rox*math.Cos(t)), float32(cy+roy*math.Sin(t))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	for i := n; i >= 0; i-- {
		t := a0 + math.Pi*float64(i)/n
		p.LineTo(float32(cx+rix*math.Cos(t)), float32(cy+riy*math.Sin(t)))
	}
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.FillPath(dst, &p, &vector.FillOptions{}, op)
}

// burCraterBack: disturbed ground, the dark hole and the far rim (drawn before the unit).
func burCraterBack(dst *ebiten.Image, gx, gy, rx, ry, open, hole, rimH, sh, a float64, s burSoil) {
	if a <= 0 || open <= 0 {
		return
	}
	ro := 0.62 + 0.38*open
	g9FillEllipse(dst, gx, gy+ry*0.06, rx*ro*1.12, ry*ro*1.05, burCol(s.mid.Mix(s.dark, 0.35), sh, 0.38*a))
	if hole > 0 {
		g9FillEllipse(dst, gx, gy, rx*0.68*hole, ry*0.62*hole, burCol(s.dark.Scale(0.55), sh, 0.95*a))
		g9FillEllipse(dst, gx, gy+ry*0.1*hole, rx*0.5*hole, ry*0.4*hole, burCol(RGB{0.05, 0.035, 0.02}, sh, 0.9*a))
	}
	burRing(dst, gx, gy-rimH, rx*ro, ry*ro, rx*0.68*hole, ry*0.62*hole, false, burCol(s.mid, sh, 0.92*a))
}

// burCraterFront: the near rim, drawn over the unit so the cut at the ground line is hidden.
func burCraterFront(dst *ebiten.Image, gx, gy, rx, ry, open, hole, rimH, sh, a float64, s burSoil) {
	if a <= 0 || open <= 0 {
		return
	}
	ro := 0.62 + 0.38*open
	hi := math.Max(hole, 0.3)
	burRing(dst, gx, gy-rimH, rx*ro, ry*ro, rx*0.68*hi, ry*0.62*hi, true, burCol(s.mid.Mix(s.light, 0.25), sh, 0.97*a))
	burRing(dst, gx, gy-rimH*1.35, rx*ro*0.86, ry*ro*0.8, rx*0.68*hi, ry*0.62*hi, true, burCol(s.light, sh, 0.55*a))
}

// burMound: the low dome of loose earth over a burrowed unit.
func (r *Renderer) burMound(dst *ebiten.Image, g *Game, e *Ent, gx, gy, rx, ry, sh, a float64, s burSoil) {
	if a <= 0 {
		return
	}
	br := 1 + 0.035*math.Sin(g.Time*2.1+float64(e.ID))
	rx, ry = rx*br, ry*br
	rx, ry = rx*0.72, ry*0.72
	h := ry * 0.42
	g9FillEllipse(dst, gx, gy+ry*0.12, rx*1.05, ry*0.85, burCol(s.dark, sh, 0.3*a))
	for i := 0; i < 4; i++ {
		k := float64(i) / 3
		g9FillEllipse(dst, gx, gy-h*k, rx*0.86*(1-0.5*k), ry*0.7*(1-0.5*k), burCol(s.mid.Mix(s.light, 0.6*k), sh, (0.85-0.1*k)*a))
	}
	for i := 0; i < 3; i++ {
		an := burHash(e.ID, 40+i) * 2 * math.Pi
		x0, y0 := gx+math.Cos(an)*rx*0.06, gy-h*0.8+math.Sin(an)*ry*0.05
		x1, y1 := gx+math.Cos(an)*rx*0.38, gy-h*0.35+math.Sin(an)*ry*0.3
		vector.StrokeLine(dst, float32(x0), float32(y0), float32(x1), float32(y1), float32(math.Max(1, 1.2*r.S)), burCol(s.dark, sh, 0.55*a), true)
	}
	for i := 0; i < 7; i++ {
		an := burHash(e.ID, 50+i) * 2 * math.Pi
		d := 0.55 + 0.6*burHash(e.ID, 60+i)
		cx, cy := gx+math.Cos(an)*rx*d, gy+math.Sin(an)*ry*d-h*0.2*(1.1-d)
		c := s.dark.Mix(s.mid, burHash(e.ID, 70+i))
		vector.FillCircle(dst, float32(cx), float32(cy), float32(math.Max(0.8, (1+1.2*burHash(e.ID, 80+i))*r.S)), burCol(c, sh, 0.85*a), true)
	}
}

// burSprite draws the unit sunk by sink (0 standing, 1 fully under, <0 popped above ground),
// cut off at the ground line; the last rows above the cut are darkened like soil-stained.
func (r *Renderer) burSprite(dst *ebiten.Image, s *Sprite, sx, sy, f float64, mir bool, sink, dx, rot, cutPad float64, cs [3]float32, a float64) {
	if s == nil || a <= 0 || sink >= 1 {
		return
	}
	b := s.Img.Bounds()
	h := s.AY
	if h <= 1 {
		return
	}
	d := sink * (h + 2)
	cut := int(math.Ceil(s.AY - d + cutPad))
	if cut <= 0 {
		return
	}
	if cut > b.Dy() {
		cut = b.Dy()
	}
	band := 0
	if sink > 0.02 && sink < 1 {
		band = int(math.Min(float64(cut), math.Max(2, 5/math.Max(f, 0.2))))
	}
	draw := func(y0, y1 int, k float32) {
		if y1 <= y0 {
			return
		}
		sub := s.Img.SubImage(image.Rect(b.Min.X, b.Min.Y+y0, b.Max.X, b.Min.Y+y1)).(*ebiten.Image)
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Translate(-s.AX, -s.AY+float64(y0))
		op.GeoM.Rotate(rot)
		op.GeoM.Scale(ternF(mir, -f, f), f)
		op.GeoM.Translate(sx+dx, sy+d*f)
		op.ColorScale.Scale(cs[0]*k, cs[1]*k, cs[2]*k*0.95, 1)
		op.ColorScale.ScaleAlpha(float32(a))
		dst.DrawImage(sub, op)
	}
	draw(0, cut-band, 1)
	draw(cut-band, cut, 0.5)
}

// burClods: dirt thrown from the hole. t is seconds since the phase began; clods leave between
// t0 and t1 seconds and fly for life seconds.
func (r *Renderer) burClods(dst *ebiten.Image, e *Ent, s burSoil, rad, t, t0, t1, life, speed float64, n, seed int, sh, a float64) {
	for i := 0; i < n; i++ {
		te := t0 + (t1-t0)*(float64(i)+burHash(e.ID, seed+i))/float64(n)
		u := (t - te) / life
		if u < 0 || u > 1 {
			continue
		}
		an := burHash(e.ID, seed+100+i) * 2 * math.Pi
		v := 0.7 + 0.6*burHash(e.ID, seed+200+i)
		dist := rad * (0.55 + speed*v*u)
		z := (0.18 + 0.5*rad) * v * speed * 4 * u * (1 - u)
		wx, wy := e.X+math.Cos(an)*dist, e.Y+math.Sin(an)*dist
		px, py := r.ToScreen(wx, wy, z)
		c := s.dark.Mix(s.mid, burHash(e.ID, seed+300+i))
		rr := (1.1 + 1.6*burHash(e.ID, seed+400+i)) * r.S
		al := a * (1 - u*u)
		if u > 0.85 {
			rr *= 0.8
		}
		vector.FillCircle(dst, float32(px), float32(py), float32(math.Max(0.9, rr)), burCol(c, sh, al), true)
	}
}

// burDraw: the burrow states of a unit (digging in, under, coming up). Called from g9DrawUnit.
func (r *Renderer) burDraw(dst *ebiten.Image, g *Game, e *Ent, s *Sprite, zb int, alpha float64, mir, dark bool) {
	st := e.Ab
	own := g.Allied(e.Owner, g.Human)
	soil := burSoilAt(g, e.X, e.Y)
	sh := 1.0
	if dark {
		sh = 0.55
	}
	rad := math.Max(0.32, unitRadius(e)*1.45)
	rx, ry := r.isoEllipse(e.X, e.Y, rad)
	gx, gy := r.ToScreen(e.X, e.Y, 0)
	sx, sy := gx, gy
	f := r.S / zoomBuckets[zb]
	if s != nil {
		// wide sprites (legs, wings) get a hole as wide as the body they pull down
		if w := float64(s.Img.Bounds().Dx()) * f * 0.36; w > rx {
			k := math.Min(w/rx, 2.2)
			rx, ry, rad = rx*k, ry*k, rad*k
		}
	}
	ua := 1.0
	if st.Illu && own {
		ua = 0.62
	}
	ua *= math.Min(1, alpha/0.42)
	cs := [3]float32{float32(sh), float32(sh), float32(sh)}
	rimMax := ry * 0.3
	cutPad := ry * 0.34 / math.Max(f, 0.05)

	switch st.Bur {
	case burGoing:
		dur := g9BurTime(e, true)
		p, sink := burPhase(g, e)
		t := p * dur
		open := burSmooth(p / 0.3)
		closeK := burSmooth((p - 0.8) / 0.2)
		hole := open * (1 - closeK)
		rimH := rimMax * open
		shake := (1 - closeK) * burSmooth(p/0.12)
		dx := math.Sin(t*57+float64(e.ID)) * 1.3 * r.S * shake
		rot := math.Sin(t*23+float64(e.ID)*0.7) * 0.05 * shake
		burCraterBack(dst, gx, gy, rx, ry, open, hole, rimH, sh, 1-closeK, soil)
		r.burSprite(dst, s, sx, sy, f, mir, sink, dx, rot, cutPad, cs, ua)
		burCraterFront(dst, gx, gy, rx, ry, open, hole, rimH, sh, 1-closeK, soil)
		r.burMound(dst, g, e, gx, gy, rx, ry, sh, closeK*ternF(own, 0.9, 1), soil)
		if !dark {
			r.burClods(dst, e, soil, rad, t, dur*0.04, dur*0.8, 0.42, 1.0, 16, 0, sh, 1)
			for i := 0; i < 5; i++ {
				an := float64(i)*1.257 + float64(e.ID)
				px, py := r.ToScreen(e.X+math.Cos(an)*rad*0.8, e.Y+math.Sin(an)*rad*0.8, 0.05+0.12*p)
				drawPuff(dst, px, py, (5+7*p)*r.S*math.Max(1, rad/0.45), soil.dust*sh, 0.3*open*(1-closeK))
			}
		}
	case burRising:
		dur := g9BurTime(e, false)
		p, sink := burPhase(g, e)
		t := p * dur
		open := 1.0
		hole := 1 - burSmooth((p-0.35)/0.65)
		rimH := rimMax * (1 - 0.4*burSmooth((p-0.5)/0.5))
		burCraterBack(dst, gx, gy, rx, ry, open, hole, rimH, sh, 1, soil)
		r.burMound(dst, g, e, gx, gy, rx, ry, sh, (1-burSmooth(p/0.18))*ternF(own, 0.9, 1), soil)
		r.burSprite(dst, s, sx, sy, f, mir, sink, 0, 0, cutPad, cs, ua)
		burCraterFront(dst, gx, gy, rx, ry, open, hole, rimH, sh, 1, soil)
		if !dark {
			r.burClods(dst, e, soil, rad, t, 0, dur*0.3, 0.5, 1.5, 20, 500, sh, 1)
			for i := 0; i < 7; i++ {
				an := float64(i)*0.898 + float64(e.ID)
				d := rad * (0.7 + 1.3*p)
				px, py := r.ToScreen(e.X+math.Cos(an)*d, e.Y+math.Sin(an)*d, 0.06+0.25*p)
				drawPuff(dst, px, py, (6+10*p)*r.S*math.Max(1, rad/0.45), soil.dust*sh, 0.42*(1-p))
			}
		}
		if len(burScars) > 128 {
			for id, sc := range burScars {
				if sc.g != g || g.Time-sc.t1 > burScarLife {
					delete(burScars, id)
				}
			}
		}
		burScars[e.ID] = burScar{g: g, x: e.X, y: e.Y, t1: st.BurT, rad: rad, soil: soil, rimH: rimH / math.Max(r.S, 0.05), open: hole}
	default:
		ma := ternF(own, 0.9, 1)
		r.burMound(dst, g, e, gx, gy, rx, ry, sh, ma, soil)
		if e.Moving && !dark {
			back := e.Dir + math.Pi
			for i := 0; i < 3; i++ {
				u := math.Mod(g.Time*1.7+float64(i)/3, 1)
				px, py := r.ToScreen(e.X+math.Cos(back)*rad*(0.7+1.1*u), e.Y+math.Sin(back)*rad*(0.7+1.1*u), 0.04+0.1*u)
				drawPuff(dst, px, py, (3+6*u)*r.S, soil.dust*sh, 0.3*(1-u))
			}
		}
	}
}

// burScarDraw: the fading crater a unit left when it came up (drawn under the unit).
func (r *Renderer) burScarDraw(dst *ebiten.Image, g *Game, e *Ent) {
	sc, ok := burScars[e.ID]
	if !ok {
		return
	}
	age := g.Time - sc.t1
	if sc.g != g || age > burScarLife || age < -2 || e.Ab == nil || e.Ab.Bur != burUp {
		if sc.g != g || age > burScarLife || age < -2 {
			delete(burScars, e.ID)
		}
		return
	}
	if age < 0 {
		age = 0
	}
	a := 1 - burSmooth(age/burScarLife)
	rx, ry := r.isoEllipse(sc.x, sc.y, sc.rad)
	gx, gy := r.ToScreen(sc.x, sc.y, 0)
	rimH := sc.rimH * r.S
	burCraterBack(dst, gx, gy, rx, ry, 1, sc.open, rimH, 1, a, sc.soil)
	burCraterFront(dst, gx, gy, rx, ry, 1, sc.open, rimH, 1, a*0.8, sc.soil)
}
